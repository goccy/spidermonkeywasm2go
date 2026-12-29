//go:build !arm64 && !amd64

package p22

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p21"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn909(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, h, k, i, c, l, n int32
	_, _ = l, n
	d = 1
	if uint32(l0) <= uint32(d) {
		e = d
	} else {
		e = l0
	}
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		m.StepsLeft = a - 1
		f = Fn1061(m, e)
		b = m.M
		a = m.StepsLeft
		if f == 0 {
			j = 0
			g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[0]))))
			if g == j {
				h = 0
				k = m.G0
				i = k - 16
				m.G0 = i
				c = *(*int32)(unsafe.Add(b, _consts[1]))
				m.StepsLeft = a - 1
				l = Fn985(m, 8628985, 11, 1, c)
				b = m.M
				a = m.StepsLeft
				*(*int32)(unsafe.Add(b, uint32(i)+12)) = h
				m.StepsLeft = a - 1
				n = Fn1052(m, c, 8518526, h)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn976(m, 10, c)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn10872(m)
				b = m.M
				a = m.StepsLeft
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.StepsLeft = a - 1
				m.T0[g].(func(*base.Module))(m)
				b = m.M
				a = m.StepsLeft
				continue
			}
		} else {
			break
		}
	}
	m.StepsLeft = a
	return f
}
func Fn1378(m *base.Module, l0 int32, l1 int32) float64 {
	var q4 uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q5, aP, q6, jw, q7, q8, q9, jx, d, c, dM, jy, ra, jz, rb int32
	var jA, rc, jB, rd, jC, re, jD, rf, jE, c1, c2, jF, jG, rg, jH, rh int32
	var jI, ri, jJ, fk, fl, jK, jL, cb, jM, jN, c3, rj, dN, rk, jO, rl int32
	var jP, jQ, rm, jR, rn, jS, ro, jT, c4, jU, jV, jW, jX, jY, jZ, j0 int32
	var cc, c5, j1, j2, j3, j4, dO, fm, j5, j6, bS, j7, j8, j9, c6, rp int32
	var dP, ka, kb, kc, kd, rq, ke, kf, kg, kh, c7, aQ, c8, bu, rr, fn int32
	var ki, kj, rs, c9, kk, kl, km, rt, da, kn, ko, kp, fo, ru, kq, dQ int32
	var dR, kr, fp, ks, fq, fr, kt, bo, bT, ku, fs, dS, rv, kv, ft, fu int32
	var a9, bF, bG, dT, kw, dU, dV, dW, kx, fv, ky, kz, db, kA, kB, rw int32
	var kC, fw, kD, kE, kF, kG, dX, kH, fx, fy, fz, fA, fB, fC, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, dc, fD, fE, dY, dZ, d0, dd, fF, de int32
	var kR, cd, kS, kT, kU, kV, kW, kX, rx, fG, ry, rz, kY, rA, rB, kZ int32
	var rC, rD, fH, g, k0, bH, ce, k1, X, fI, fJ, fK, d1, d2, fL, Y int32
	var rE, rF, rG, k2, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int32
	var rT, rU, rV, rW, rX, aX, I, k3, df, cf, fM, aY, d3, fN, k4, fO int32
	var cg, k5, k6, fP, k7, ch, k8, fQ, fR, k9, fS, fT, la, fU, fV, lb int32
	var fW, fX, lc, ba, bb, dg, fY, ld, rY, le, ci, lf, fZ, f0, lg, lh int32
	var li, dh, f1, J, aB, rZ, r0, r1, lj, r2, r3, r4, r5, r6, r7, r8 int32
	var r9, sa, sb, sc, sd, se, sf, sg, sh, si, aZ, K, sj, di, f2, lk int32
	var f3, cj, ll, lm, f4, ln, ck, lo, f5, f6, lp, f7, f8, lq, f9, ga int32
	var lr, gb, gc, ls, bc, bd, cl, gd, sk, ge, gf, gg, gh, lt, cm, lu int32
	var sl, lv, lw, lx, gi, ly, gj, cn, lz, lA, gk, lB, co, lC, gl, gm int32
	var lD, gn, gp, lE, gq, gr, lF, gs, gt, lG, be, bf, d4, gu, sm, d5 int32
	var gv, lH, lI, gw, lJ, lK, lL, d6, gx, gy, sn, d7, gz, lM, gA, cp int32
	var lN, lO, gB, lP, cq, lQ, gC, gD, lR, gE, gF, lS, gG, gH, lT, gI int32
	var gJ, lU, bg, bh, d8, dj, lV, bU, so, gK, lW, gL, cr, lX, lY, bV int32
	var dk, dl, dm, lZ, l2, d9, gM, dn, ea, gN, l3, l4, l5, l6, l7, Z int32
	var G, l8, l9, C, ma, L, mb, N, O, q, bI, r, z, bv, j, bJ int32
	var s, bW, gO, l, eb, mc, sp, aK, bK, md, gP, gQ, do, sq, gR, me int32
	var gS, gT, gU, gV, gW, gX, mf, mg, mh, dp, D, B, ec, ed, gY, mi int32
	var mj, mk, gZ, ml, mm, g0, g1, sr, mn, g2, ee, t, aa, ss, st, su int32
	var mo, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ int32
	var sK, sL, a0, P, g3, g4, sM, sN, sO, mp, sP, mq, mr, sQ, g5, g6 int32
	var sR, sS, sT, ms, g7, g8, sU, sV, sW, mt, g9, ha, sX, sY, sZ, mu int32
	var hb, hc, s0, s1, s2, mv, hd, he, s3, s4, s5, mw, hf, hg, s6, s7 int32
	var s8, mx, hh, hi, s9, ta, tb, my, hj, hk, tc, td, te, mz, hl, hm int32
	var tf, tg, th, mA, hn, ho, ti, tj, tk, mB, hp, hq, tl, tm, tn, mC int32
	var hr, hs, to, tp, tq, mD, ht, hu, tr, ts, tt, mE, tu, aL, dq, mF int32
	var mG, mH, mI, mJ, mK, cs, ct, dr, cu, cv, cw, cx, aM, ef, hv, hw int32
	var hx, mL, mM, mN, mO, tv, bL, hy, eg, ds, mP, hz, mQ, mR, mS, hA int32
	var mT, mU, mV, bp, bX, mW, hB, eh, tw, mX, hC, hD, mY, tx, mZ, ei int32
	var aC, ab, ac, ad, ae, af, ag, ah, ai, aj, aD, ak, al, aR, dt, du int32
	var dv, cy, cz, cA, bY, ej, ek, el, hE, m0, m1, m2, m3, bw, a1, bx int32
	var m4, m5, m6, m7, hF, m8, hG, bZ, hH, m9, hI, na, nb, nc, nd, ne int32
	var nf, ng, nh, ni, nj, ty, aS, em, en, bq, tz, hJ, tA, nk, tB, nl int32
	var tC, dw, tD, nm, tE, nn, no, tF, dx, tG, np, tH, nq, hK, tI, nr int32
	var ns, eo, tJ, nt, hL, hM, tK, nu, hN, hO, tL, nv, b0, by, nw, dy int32
	var tM, nx, hP, hQ, bi, bM, bN, ny, ep, eq, er, hR, nz, nA, dz, tN int32
	var nB, tO, nC, tP, nD, hS, nE, nF, tQ, nG, tR, nH, nI, nJ, hT, hU int32
	var hV, hW, hX, hY, nK, nL, nM, nN, nO, nP, nQ, nR, nS, es, hZ, et int32
	var h0, eu, ev, ew, h1, dA, nT, nU, nV, nW, nX, cB, nY, nZ, n0, n1 int32
	var n2, n3, tS, h2, tT, tU, n4, tV, tW, n5, tX, tY, h3, h, n6, bO int32
	var cC, am, h4, ex, h5, ey, ez, an, tZ, t0, t1, n7, t2, t3, t4, t5 int32
	var t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, a2, Q, n8 int32
	var dB, cD, h6, br, eA, n9, bj, uj, b1, oa, ob, bk, uk, oc, h7, h8 int32
	var ul, od, h9, ia, um, oe, ib, ic, un, of, id, ie, uo, og, a3, aT int32
	var ig, up, cE, oh, eB, oi, oj, ok, dC, ih, R, aE, uq, ur, us, ol int32
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI int32
	var uJ, a4, S, uK, dD, cF, uL, eC, cG, om, cH, uM, on, ii, ij, uN int32
	var oo, ik, il, uO, op, im, in, dE, uP, oq, io, ip, uQ, or, bl, aU int32
	var a5, iq, uR, ir, is, os, cI, ot, uS, ou, it, uT, ov, iu, iv, uU int32
	var ow, iw, ix, uV, ox, iy, iz, uW, oy, iA, iB, uX, oz, bm, aN, iC int32
	var uY, eD, oA, uZ, eE, oB, oC, oD, u0, oE, eF, iD, iE, u1, eG, cJ int32
	var u2, eH, oF, oG, cK, u3, oH, iF, iG, u4, oI, iH, iI, u5, oJ, iJ int32
	var iK, u6, oK, iL, iM, u7, oL, a6, bn, oM, cL, u8, iN, iO, cM, oN int32
	var oO, cN, eI, eJ, iP, oP, oQ, b2, b3, b4, cO, oR, iQ, oS, oT, iR int32
	var eK, oU, oV, oW, oX, oY, oZ, o0, H, T, ao, E, o1, o2, U, V int32
	var cP, A, u, v, k, bP, bz, w, b5, n, bA, o3, u9, aJ, eL, dF int32
	var va, iS, o4, iT, eM, iU, iV, iW, o5, o6, o7, y, F, aI, eN, eO int32
	var eP, o8, o9, pa, iX, pb, pc, eQ, vb, pd, iY, eR, x, ap, vc, vd int32
	var ve, pe, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs int32
	var vt, vu, vv, a7, W, eS, vw, vx, vy, pf, vz, pg, ph, vA, eT, vB int32
	var vC, vD, pi, eU, vE, vF, vG, pj, eV, vH, vI, vJ, pk, eW, vK, vL int32
	var vM, pl, eX, vN, vO, vP, pm, eY, vQ, vR, vS, pn, eZ, vT, vU, vV int32
	var po, e0, vW, vX, vY, pp, e1, vZ, v0, v1, pq, e2, v2, v3, v4, pr int32
	var e3, v5, v6, v7, ps, e4, v8, v9, wa, pt, e5, wb, wc, wd, pu, we int32
	var aO, dG, pv, pw, px, py, pz, pA, cQ, cR, cS, dH, cT, cU, cV, e6 int32
	var iZ, i0, i1, pB, pC, pD, pE, wf, bQ, i2, pF, i3, wg, pG, i4, pH int32
	var pI, wh, pJ, i5, pK, pL, wi, pM, bB, b6, pN, dI, wj, pO, i6, i7 int32
	var pP, wk, pQ, e7, aq, aF, ar, as, at, au, av, aG, aw, ax, ay, az int32
	var aA, dJ, aV, dK, cW, cX, dL, cY, cZ, e8, e9, fa, i8, pR, pS, pT int32
	var pU, bC, bD, a8, pV, pW, pX, pY, pZ, i9, p0, ja, b7, jb, p1, jc int32
	var p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, fb, bs, b8, aH, fc, b9 int32
	var bt, qc, wl, wm, qd, qe, wn, wo, qf, qg, wp, wq, wr, fd, ws, qh int32
	var wt, wu, qi, qj, wv, ww, qk, fe, wx, ca, wy, aW, ql, qm, wz, wA int32
	var jd, ff, qn, wB, qo, qp, fg, wC, qq, qr, qs, qt, je, jf, jg, jh int32
	var ji, wD, jj, fh, wE, jk, jl, qu, c0, e, wF, qv, qw, wG, wH, qx int32
	var wI, wJ, qy, wK, wL, wM, wN, jm, wO, wP, qz, wQ, wR, qA, qB, wS int32
	var wT, qC, wU, wV, qD, wW, wX, wY, wZ, jn, w0, w1, qE, w2 int32
	var fi, fj, o, qF, qG, qH, qI, qJ, qK, jo, jp, p, qL, qM, qN, qO float64
	var qP, qQ, jq, jr, qR, f float64
	var qS, js, qT, jt, bE, qU, w3, qV, qW, ju, qX, qY, w4, w5, qZ, q0 int64
	var jv, q1, q2, bR, q3 int64
	_, _, _, _, _, _, _, _ = so, ty, u8, wE, wO, wQ, w0, w2
	i = 0
	q5 = m.G0
	aP = q5 - 32
	m.G0 = aP
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jw = *(*int32)(unsafe.Add(a, uint32(q6)+84))
	if jw != 0 {
		goto a4
	}
a5:
	q9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jx&64 != 0 {
		goto a6
	}
	d = q9
a7:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if jx&1024 != 0 {
		goto a8
	}
	fj = math.Float64frombits(uint64(0xffffffffffffffff))
	if c == 0 {
		e = aP
		f = fj
		goto a
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if c4 == 43 {
		goto a9
	}
	if c4 != 45 {
		goto ba
	}
	jU = -1
bb:
	if uint32(c) < 7 {
		goto c
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if 9 < uint32((jV-48)&65535) {
		goto c
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if 9 < uint32((jW-48)&65535) {
		goto c
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	if 9 < uint32((jX-48)&65535) {
		goto c
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	if 9 < uint32((jY-48)&65535) {
		goto c
	}
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	if 9 < uint32((jZ-48)&65535) {
		goto c
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	if 9 < uint32((j0-48)&65535) {
		goto c
	}
	cc = 15
	c5 = 10
	j1 = ((((jV&cc*c5+jW&cc)*c5+jX&cc)*c5+jY&cc)*c5+jZ&cc)*c5 + j0&cc
	if j1|base.B2i32(c4 == 43) != 0 {
		j5 = jU
		j6 = j1
		bS = 7
		goto ah
	}
c:
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kZ = *(*int32)(unsafe.Add(a, uint32(rB)+84))
	if kZ == 0 {
		fH = l0
		g = aP
		o = fj
		goto ai
	}
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+72))
	m.StepsLeft = b - 1
	m.T0[kZ].(func(*base.Module, int32, int32))(m, rD, 8)
	a = m.M
	b = m.StepsLeft
	fH = l0
	g = aP
	o = fj
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	k0 = 0
	bH = k0
	ce = k0
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = bH << 1
	X = d + k1
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32(fI-44) < 4 {
		goto bd
	}
	if fI == 32 {
		goto be
	}
	if 25 < uint32((fI&65503-65)&65535) {
		aY = bH
		d3 = ce
		goto aj
	}
	fJ = 0
	fK = k1 + (d + 2)
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(fJ+bH+1) {
		e = g
		f = o
		goto a
	}
	d1 = fJ + 1
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	if uint32((d2&65503-65)&65535) < 26 {
		fJ = d1
		fK = fK + 2
		goto bf
	}
	fL = d1 + bH
	Y = 0
	if uint32(d1) < 3 {
		I = Y
		goto d
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(rE)+uint32(_consts[2]))))
	switch rF - 97 {
	case 0:
		goto bg
	default:
		I = Y
	case 3:
		goto bh
	case 5:
		goto bi
	case 9:
		goto bj
	case 12:
		goto bk
	case 13:
		goto bl
	case 14:
		goto bm
	case 18:
		goto bn
	}
d:
	if I != 0 {
		goto bo
	}
	if uint32(d2-44) < 4 {
		df = fL
		cf = ce
		goto N
	}
	if d2 != 32 {
		e = g
		f = o
		goto a
	}
	df = fL
	cf = ce
N:
	fM = df + 1
	if uint32(fM) < uint32(c) {
		bH = fM
		ce = cf
		goto bc
	}
	aY = fM
	d3 = cf
aj:
	fN = g + 24
	if uint32(c) <= uint32(aY) {
		goto bp
	}
	fO = 1
	cg = d + aY<<(uint(fO)%32)
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if 9 < uint32((k5-48)&65535) {
		goto bq
	}
	fP = k5 & 15
	k7 = c - aY
	if uint32(k7) <= uint32(c) {
		goto br
	}
	ch = 0
bs:
	if ch == 1 {
		ba = fP
		bb = fO
		goto v
	}
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+2)))
	if 9 < uint32((k8-48)&65535) {
		ba = fP
		bb = fO
		goto v
	}
	fQ = fP*10 + k8&15
	fR = 2
	if ch == fR {
		ba = fQ
		bb = fR
		goto v
	}
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+4)))
	if 9 < uint32((k9-48)&65535) {
		ba = fQ
		bb = fR
		goto v
	}
	fS = fQ*10 + k9&15
	fT = 3
	if ch == fT {
		ba = fS
		bb = fT
		goto v
	}
	la = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+6)))
	if 9 < uint32((la-48)&65535) {
		ba = fS
		bb = fT
		goto v
	}
	fU = fS*10 + la&15
	fV = 4
	if ch == fV {
		ba = fU
		bb = fV
		goto v
	}
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+8)))
	if 9 < uint32((lb-48)&65535) {
		ba = fU
		bb = fV
		goto v
	}
	fW = fU*10 + lb&15
	fX = 5
	if ch == fX {
		ba = fW
		bb = fX
		goto v
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+10)))
	if 9 < uint32((lc-48)&65535) {
		ba = fW
		bb = fX
		goto v
	}
	ba = fW*10 + lc&15
	bb = 6
v:
	*(*int32)(unsafe.Add(a, uint32(fN))) = ba
	dg = bb
ak:
	if dg == 0 {
		goto F
	}
	fY = aY + dg
	if uint32(c) <= uint32(fY) {
		goto F
	}
	ld = fY << 1
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(d+ld))))
	if rY != 45 {
		goto F
	}
	le = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = le
	ci = fY + 1
	lf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if lf == -1 {
		goto bt
	}
	di = ci
bu:
	f2 = g + 16
	if uint32(c) <= uint32(di) {
		goto bv
	}
	f3 = 1
	cj = d + di<<(uint(f3)%32)
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	if 9 < uint32((ll-48)&65535) {
		goto bw
	}
	f4 = ll & 15
	ln = c - di
	if uint32(ln) <= uint32(c) {
		goto bx
	}
	ck = 0
by:
	if ck == 1 {
		bc = f4
		bd = f3
		goto w
	}
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+2)))
	if 9 < uint32((lo-48)&65535) {
		bc = f4
		bd = f3
		goto w
	}
	f5 = f4*10 + lo&15
	f6 = 2
	if ck == f6 {
		bc = f5
		bd = f6
		goto w
	}
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+4)))
	if 9 < uint32((lp-48)&65535) {
		bc = f5
		bd = f6
		goto w
	}
	f7 = f5*10 + lp&15
	f8 = 3
	if ck == f8 {
		bc = f7
		bd = f8
		goto w
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+6)))
	if 9 < uint32((lq-48)&65535) {
		bc = f7
		bd = f8
		goto w
	}
	f9 = f7*10 + lq&15
	ga = 4
	if ck == ga {
		bc = f9
		bd = ga
		goto w
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+8)))
	if 9 < uint32((lr-48)&65535) {
		bc = f9
		bd = ga
		goto w
	}
	gb = f9*10 + lr&15
	gc = 5
	if ck == gc {
		bc = gb
		bd = gc
		goto w
	}
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+10)))
	if 9 < uint32((ls-48)&65535) {
		bc = gb
		bd = gc
		goto w
	}
	bc = gb*10 + ls&15
	bd = 6
w:
	*(*int32)(unsafe.Add(a, uint32(f2))) = bc
	cl = bd
al:
	if cl == 0 {
		goto F
	}
	gd = di + cl
	if uint32(gd) < uint32(c) {
		goto bz
	}
bA:
	ge = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gg = base.B2i32(ge < 32) & base.B2i32(31 < gf) & base.B2i32(uint32(cl) < 4)
	if gg != 0 {
		goto bB
	}
	gh = gf
bC:
	if gg != 0 {
		goto bD
	}
	lt = dg
bE:
	if base.B2i32(31 < gh)|base.B2i32(2 < uint32(lt)) != 0 {
		goto F
	}
	if gg != 0 {
		goto bF
	}
	cm = ge
bG:
	if uint32(cm) < 100 {
		goto bH
	}
	lu = cm
bI:
	if lf == -1 {
		goto bJ
	}
bK:
	if cm < 50 {
		goto bL
	}
	lv = lu
bM:
	bV = gd
	dk = gh
	dl = 1
	dm = lv
W:
	if base.B2i32(dl == 0)|base.B2i32(uint32(c) <= uint32(bV)) != 0 {
		goto am
	}
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+bV<<1))))
	switch lZ - 43 {
	case 0, 15:
		e = g
		f = o
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto am
	default:
	}
	if lZ == 84 {
		e = g
		f = o
		goto a
	}
am:
	l2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(c) <= uint32(bV) {
		goto bN
	}
	gM = c - 1
	dn = d + 2
	ea = -1
	gN = 0
	l3 = gN
	l4 = l2
	l5 = bV
	l6 = dk
	l7 = dm
	Z = gN
	G = ea
	l8 = gN
	l9 = ea
	C = ea
	ma = ea
	L = i
	mb = d3
	N = i
	O = i
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = l4
	bI = l5
	r = l6
	z = l7
	bv = l8
	j = l9
	bJ = l3
	s = ma
	bW = mb
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = bI << 1
	l = d + gO
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	switch eb - 43 {
	case 0, 2:
		goto bQ
	default:
	}
an:
	aK = bI + 1
	if eb == 8239 {
		goto bR
	}
	bK = eb
bS:
	if base.B2i32(uint32(bK) < 33)|base.B2i32(bK&65533 == 44) != 0 {
		ei = aK
		goto O
	}
	switch eb - 40 {
	case 0:
		goto bT
	default:
	case 3, 7, 18:
		aC = bK
		ab = q
		ac = aK
		ad = r
		ae = z
		af = Z
		ag = G
		ah = j
		ai = C
		aj = s
		aD = L
		ak = N
		al = O
		goto j
	case 5:
		goto bU
	}
	gS = bK - 48
	if uint32(gS) <= 9 {
		goto bV
	}
	if 25 < uint32(bK&65503-65) {
		e = g
		f = o
		goto a
	}
	if uint32(aK) < uint32(c) {
		goto bW
	}
	ee = aK
bX:
	t = ee - bI
	aa = 0
	if uint32(t) < 3 {
		P = aa
		goto e
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+uint32(_consts[2]))))
	switch st - 97 {
	case 0:
		goto bY
	default:
		P = aa
	case 3:
		goto bZ
	case 5:
		goto b0
	case 9:
		goto b1
	case 12:
		goto b2
	case 13:
		goto b3
	case 14:
		goto b4
	case 18:
		goto b5
	}
e:
	if P == 0 {
		goto b6
	}
	if bW&1|base.B2i32(q < 0) != 0 {
		goto b7
	}
	if r < 0 {
		goto b8
	}
	if 0 <= z {
		e = g
		f = o
		goto a
	}
	if r != 0 {
		goto b9
	}
	mq = q
ca:
	if r != 0 {
		goto cb
	}
	mr = 0
cc:
	sQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = mr
	ct = mq
	dr = bv
	cu = j
	cv = s
	cw = 1
	cx = sQ
P:
	if uint32(ee) < uint32(c) {
		q = cx
		bI = ee
		r = cs
		z = ct
		bv = dr
		j = cu
		bJ = 0
		s = cv
		bW = cw
		goto bP
	}
	aR = cx
	dt = cs
	du = ct
	dv = Z
	cy = G
	cz = cu
	cA = C
	bY = cv
	ej = cw
	ek = N
	el = O
X:
	hE = 0
	if base.B2i32(aR == -1)|base.B2i32(hE <= du)|base.B2i32(hE <= dt) == hE {
		goto cd
	}
	bw = aR
	a1 = dt
	bx = du
ce:
	if a1|(bw|bx) < 0 {
		e = g
		f = o
		goto a
	}
	if dl != 0 {
		goto cf
	}
	if ej&1 != 0 {
		goto cg
	}
	m8 = 1
	if base.B2i32(11 < uint32(bw-m8))|base.B2i32(31 <= uint32(a1-m8)) == 0 {
		goto ch
	}
	if dv|(base.B2i32(12 < uint32(a1))|base.B2i32(31 < uint32(bx))|base.B2i32(uint32(bw) < 32)) != 0 {
		e = g
		f = o
		goto a
	}
	hG = a1
	bZ = bw
	hH = bx
ao:
	if uint32(bZ) < 100 {
		goto ci
	}
	m9 = bZ
cj:
	if uint32(bZ) < 50 {
		goto ck
	}
	hI = m9
cl:
	if el != 0 {
		goto cm
	}
	na = hI
cn:
	nb = hG
	nc = hH
	nd = na
co:
	ne = 0
	if ne < cy {
		goto cp
	}
	nf = ne
cq:
	if cy <= 0 {
		goto cr
	}
	qF = base.F64_mul(base.F64_convert_i32_u(nf), float64(1000))
cs:
	ng = 0
	if ng < cA {
		goto ct
	}
	nh = ng
cu:
	if cA <= 0 {
		goto cv
	}
	qG = base.F64_mul(base.F64_convert_i32_u(nh), float64(60000))
cw:
	ni = 0
	if ni < cz {
		goto cx
	}
	nj = ni
cy:
	if cz <= 0 {
		goto cz
	}
	qH = base.F64_mul(base.F64_convert_i32_u(nj), float64(3.6e+06))
cA:
	qI = base.F64_add(base.F64_add(qF, base.F64_add(qG, qH)), base.F64_convert_i32_u(ek))
	m.StepsLeft = b - 1
	qJ = Fn1377(m, base.F64_convert_i32_s(nd), base.F64_convert_i32_s(nb-1), base.F64_convert_i32_u(nc))
	a = m.M
	b = m.StepsLeft
	if uint64(base.I64_reinterpret_f64(qJ)&9223372036854775807) < 9218868437227405312 {
		goto cB
	}
	qK = math.Float64frombits(uint64(0x7ff8000000000000))
cC:
	if uint64(base.I64_reinterpret_f64(qI)&9223372036854775807) < 9218868437227405312 {
		goto cD
	}
	jo = math.Float64frombits(uint64(0x7ff8000000000000))
cE:
	ty = base.B2i32(bY == -1)
	if bY == -1 {
		goto cF
	}
	jp = base.F64_add(jo, base.F64_mul(base.F64_convert_i32_s(bY), float64(60000)))
cG:
	if base.F64_gt(base.F64_abs(jp), float64(9.223372036854776e+18)) != 0 {
		goto cH
	}
	js = base.I64_trunc_sat_f64_s(jp)
cI:
	if bY == -1 {
		fb = fH
		bs = g
		bE = js
		goto Q
	}
	c0 = g
	bR = js
L:
	q3 = bR >> 63
	if 8640000000000000 < uint64(bR^q3-q3) {
		goto cJ
	}
	qR = base.F64_convert_i64_s(bR)
cK:
	e = c0
	f = qR
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
a4:
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+72))
	m.StepsLeft = b - 1
	m.T0[jw].(func(*base.Module, int32, int32))(m, q8, 7)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	d = l1 + 8
	goto a7
cL:
	wR = m.G1
	qA = 40
	*(*int32)(unsafe.Add(a, uint32(wR+qA))) = jl
	qB = 8530192
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS+qA)))
	m.StepsLeft = b - 1
	qC = Fn927(m, wT)
	a = m.M
	b = m.StepsLeft
	wU = *(*int32)(unsafe.Add(a, _consts[3]))
	if wU < 0 {
		goto cM
	}
	m.StepsLeft = b - 1
	wV = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	qD = wV
cN:
	wW = *(*int32)(unsafe.Add(a, _consts[4]))
	wX = *(*int32)(unsafe.Add(a, _consts[5]))
	wY = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if wY == 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	wZ = Fn1018(m, qB)
	a = m.M
	b = m.StepsLeft
	jn = 25925896
	m.StepsLeft = b - 1
	w0 = Fn985(m, qB, wZ, 1, jn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, jn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, jn)
	a = m.M
	b = m.StepsLeft
cO:
	m.StepsLeft = b - 1
	w1 = Fn1018(m, qC)
	a = m.M
	b = m.StepsLeft
	qE = 25925896
	m.StepsLeft = b - 1
	w2 = Fn985(m, qC, w1, 1, qE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, qE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = wX
	*(*int32)(unsafe.Add(a, _consts[4])) = wW
	if base.B2i32(qD == 0) == 0 {
		goto cP
	}
cQ:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	wF = m.G1
	qv = 40
	*(*int32)(unsafe.Add(a, uint32(wF+qv))) = ql
	qw = 8530256
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG+qv)))
	m.StepsLeft = b - 1
	qx = Fn927(m, wH)
	a = m.M
	b = m.StepsLeft
	wI = *(*int32)(unsafe.Add(a, _consts[3]))
	if wI < 0 {
		goto cS
	}
	m.StepsLeft = b - 1
	wJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	qy = wJ
cT:
	wK = *(*int32)(unsafe.Add(a, _consts[4]))
	wL = *(*int32)(unsafe.Add(a, _consts[5]))
	wM = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if wM == 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	wN = Fn1018(m, qw)
	a = m.M
	b = m.StepsLeft
	jm = 25925896
	m.StepsLeft = b - 1
	wO = Fn985(m, qw, wN, 1, jm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, jm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, jm)
	a = m.M
	b = m.StepsLeft
cU:
	m.StepsLeft = b - 1
	wP = Fn1018(m, qx)
	a = m.M
	b = m.StepsLeft
	qz = 25925896
	m.StepsLeft = b - 1
	wQ = Fn985(m, qx, wP, 1, qz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, qz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = wL
	*(*int32)(unsafe.Add(a, _consts[4])) = wK
	if base.B2i32(qy == 0) == 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(fb)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(b8)+60))
	if aH == 0 {
		goto cX
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = fc + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+788))
	if b9 == 0 {
		goto cY
	}
	qf = fc + 2
	*(*int32)(unsafe.Add(a, uint32(aH))) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if qg == 0 {
		goto cZ
	}
	wp = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	wq = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	wr = Fn1015(m, wp, wq)
	a = m.M
	b = m.StepsLeft
	if wr != 0 {
		goto c0
	}
	qi = qf
c1:
	qj = qi - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qj
	if qj != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
Y:
	wv = *(*int32)(unsafe.Add(a, uint32(b8)+788))
	ww = *(*int32)(unsafe.Add(a, uint32(aH)))
	qk = ww - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qk
	if qk == 0 {
		goto c2
	}
c3:
	fe = wv
c4:
	if 17280000172799998 < uint64(bE+8640000086399999) {
		c0 = bs
		bR = int64(-9223372036854775807 - 1)
		goto L
	}
	if fe != 0 {
		goto c5
	}
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ql = Fn1044(m, aW)
	a = m.M
	b = m.StepsLeft
	if ql != 0 {
		goto cR
	}
	qm = aW + 24
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+24)))
	if wz != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(bs)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = 657
	w5 = *(*int64)(unsafe.Add(a, uint32(bs)+24))
	*(*int64)(unsafe.Add(a, uint32(bs))) = w5
	qZ = 1000
	q0 = base.I64_div_s(bE, qZ)
	jv = (bE-q0*qZ)>>63 + q0
	if jv < -8640000000000 {
		goto c8
	}
	q1 = jv
c9:
	if 8640000000000 < jv {
		goto da
	}
	q2 = q1
db:
	m.StepsLeft = b - 1
	wA = Fn6465(m, qm, aW+72, q2, bs)
	a = m.M
	b = m.StepsLeft
	jd = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	qn = ff & 128
	wB = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	qo = ff & 15
	if qo == jd {
		jf = jd
		jg = jd
		goto Z
	}
	qp = m.G1
	fg = qp + 52
	wC = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	qq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if wC != qq&1073741823 {
		jk = 63
		goto aa
	}
	if ff&3 != 1 {
		goto ap
	}
	qr = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if qr == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = qr - 1
	jl = 0
dc:
	if jl != 0 {
		goto cL
	}
	qu = wA
dd:
	c0 = bs
	bR = bE - base.I64_extend_i32_s(qu)
	goto L
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = -1
	n6 = 0
	bO = n6
	cC = n6
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = bO + d
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(h4-44) < 4 {
		goto df
	}
	if h4 == 32 {
		goto dg
	}
	if 25 < uint32((h4&223-65)&255) {
		br = bO
		eA = cC
		goto aq
	}
	ex = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(ex+bO+1) {
		e = h
		f = p
		goto a
	}
	h5 = ex + 1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+(d+1+bO)))))
	if uint32((ey&223-65)&255) < 26 {
		ex = h5
		goto dh
	}
	ez = bO + h5
	an = 0
	if uint32(h5) < 3 {
		Q = an
		goto f
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(tZ)+uint32(_consts[2]))))
	switch t0 - 97 {
	case 0:
		goto di
	default:
		Q = an
	case 3:
		goto dj
	case 5:
		goto dk
	case 9:
		goto dl
	case 12:
		goto dm
	case 13:
		goto dn
	case 14:
		goto do
	case 18:
		goto dp
	}
f:
	if Q != 0 {
		goto dq
	}
	if uint32(ey-44) < 4 {
		dB = ez
		cD = cC
		goto R
	}
	if ey != 32 {
		e = h
		f = p
		goto a
	}
	dB = ez
	cD = cC
R:
	h6 = dB + 1
	if uint32(h6) < uint32(c) {
		bO = h6
		cC = cD
		goto de
	}
	br = h6
	eA = cD
aq:
	n9 = -1
	if uint32(c) <= uint32(br) {
		goto x
	}
	bj = br + d
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	b1 = (uj - 48) & 255
	if 9 < uint32(b1) {
		goto x
	}
	oa = 1
	ob = c - br
	if uint32(ob) <= uint32(c) {
		goto dr
	}
	bk = 0
ds:
	if bk == 1 {
		goto dt
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	oc = (uk - 48) & 255
	if 9 < uint32(oc) {
		a3 = oa
		aT = b1
		goto y
	}
	h7 = b1*10 + oc
	h8 = 2
	if bk == h8 {
		a3 = h8
		aT = h7
		goto y
	}
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+2)))
	od = (ul - 48) & 255
	if 9 < uint32(od) {
		a3 = h8
		aT = h7
		goto y
	}
	h9 = h7*10 + od
	ia = 3
	if bk == ia {
		a3 = ia
		aT = h9
		goto y
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+3)))
	oe = (um - 48) & 255
	if 9 < uint32(oe) {
		a3 = ia
		aT = h9
		goto y
	}
	ib = h9*10 + oe
	ic = 4
	if bk == ic {
		a3 = ic
		aT = ib
		goto y
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	of = (un - 48) & 255
	if 9 < uint32(of) {
		a3 = ic
		aT = ib
		goto y
	}
	id = ib*10 + of
	ie = 5
	if bk == ie {
		a3 = ie
		aT = id
		goto y
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+5)))
	og = (uo - 48) & 255
	if 9 < uint32(og) {
		a3 = ie
		aT = id
		goto y
	}
	a3 = 6
	aT = id*10 + og
y:
	ig = a3 + br
	if uint32(c) <= uint32(ig) {
		goto G
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(ig+d))))
	if up != 45 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	cE = ig + 1
	oh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if oh == -1 {
		goto du
	}
	dD = cE
dv:
	if uint32(c) <= uint32(dD) {
		goto G
	}
	cF = d + dD
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	eC = (uL - 48) & 255
	if 9 < uint32(eC) {
		goto G
	}
	cG = 1
	om = c - dD
	if uint32(om) <= uint32(c) {
		goto dw
	}
	cH = 0
dx:
	if cH == 1 {
		goto dy
	}
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	on = (uM - 48) & 255
	if 9 < uint32(on) {
		goto dz
	}
	ii = eC*10 + on
	ij = 2
	if cH == ij {
		bl = cG
		aU = ii
		a5 = ij
		goto z
	}
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+2)))
	oo = (uN - 48) & 255
	if 9 < uint32(oo) {
		bl = cG
		aU = ii
		a5 = ij
		goto z
	}
	ik = ii*10 + oo
	il = 3
	if cH == il {
		bl = cG
		aU = ik
		a5 = il
		goto z
	}
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+3)))
	op = (uO - 48) & 255
	if 9 < uint32(op) {
		bl = cG
		aU = ik
		a5 = il
		goto z
	}
	im = ik*10 + op
	in = 4
	dE = 0
	if cH == in {
		bl = dE
		aU = im
		a5 = in
		goto z
	}
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+4)))
	oq = (uP - 48) & 255
	if 9 < uint32(oq) {
		bl = dE
		aU = im
		a5 = in
		goto z
	}
	io = im*10 + oq
	ip = 5
	if cH == ip {
		bl = dE
		aU = io
		a5 = ip
		goto z
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+5)))
	or = (uQ - 48) & 255
	if 9 < uint32(or) {
		bl = dE
		aU = io
		a5 = ip
		goto z
	}
	bl = dE
	aU = io*10 + or
	a5 = 6
z:
	iq = dD + a5
	if uint32(iq) < uint32(c) {
		goto dA
	}
dB:
	ir = bl & (base.B2i32(uint32(aU) < 32) & base.B2i32(31 < aT))
	if ir != 0 {
		goto dC
	}
	is = aT
dD:
	if ir != 0 {
		goto dE
	}
	os = a3
dF:
	if base.B2i32(31 < is)|base.B2i32(2 < uint32(os)) != 0 {
		goto G
	}
	if ir != 0 {
		goto dG
	}
	cI = aU
dH:
	if uint32(cI) < 100 {
		goto dI
	}
	ot = cI
dJ:
	if oh == -1 {
		goto dK
	}
dL:
	if uint32(cI) < 50 {
		goto dM
	}
	ou = ot
dN:
	cN = iq
	eI = is
	eJ = ou
dO:
	iP = 1
	if uint32(c) <= uint32(cN) {
		b2 = cN
		b3 = eJ
		b4 = eI
		cO = iP
		goto M
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(cN+d))))
	switch oP - 43 {
	case 0, 15:
		e = h
		f = p
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		b2 = cN
		b3 = eJ
		b4 = eI
		cO = iP
		goto M
	default:
	}
	if oP == 84 {
		e = h
		f = p
		goto a
	}
	b2 = cN
	b3 = eJ
	b4 = eI
	cO = iP
M:
	oR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(c) <= uint32(b2) {
		goto dP
	}
	oS = 1
	oT = c - oS
	iR = -1
	eK = 0
	oU = b2
	oV = eK
	oW = b3
	oX = oR
	oY = b4
	oZ = iR
	o0 = eK
	H = n9
	T = eK
	ao = eK
	E = iR
	o1 = iR
	o2 = eA
	U = i
	V = i
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = oU
	A = oW
	u = oX
	v = oY
	k = oZ
	bP = oV
	bz = o0
	w = o1
	b5 = o2
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = d + cP
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch bA - 43 {
	case 0, 2:
		goto dS
	default:
	}
ar:
	aJ = cP + 1
	if base.B2i32(bA&253 == 44)|base.B2i32(uint32(bA) < 33) != 0 {
		e7 = aJ
		goto S
	}
	switch bA - 40 {
	case 0:
		goto dT
	default:
	case 3, 7, 18:
		aq = aJ
		aF = bA
		ar = A
		as = u
		at = v
		au = k
		av = H
		aG = T
		aw = ao
		ax = E
		ay = w
		az = U
		aA = V
		goto k
	case 5:
		goto dU
	}
	iT = bA - 48
	if uint32(iT) <= 9 {
		goto dV
	}
	if 25 < uint32(bA&223-65) {
		e = h
		f = p
		goto a
	}
	if uint32(aJ) < uint32(c) {
		goto dW
	}
	eR = aJ
dX:
	x = eR - cP
	ap = 0
	if uint32(x) < 3 {
		W = ap
		goto g
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(vc)+uint32(_consts[2]))))
	switch vd - 97 {
	case 0:
		goto dY
	default:
		W = ap
	case 3:
		goto dZ
	case 5:
		goto d0
	case 9:
		goto d1
	case 12:
		goto d2
	case 13:
		goto d3
	case 14:
		goto d4
	case 18:
		goto d5
	}
g:
	if W == 0 {
		goto d6
	}
	if b5&1|base.B2i32(u < 0) != 0 {
		goto d7
	}
	if v < 0 {
		goto d8
	}
	if 0 <= A {
		e = h
		f = p
		goto a
	}
	if v != 0 {
		goto d9
	}
	pg = u
ea:
	if v != 0 {
		goto eb
	}
	ph = 0
ec:
	vA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cQ = pg
	cR = ph
	cS = k
	dH = bz
	cT = w
	cU = 1
	cV = vA
T:
	if uint32(eR) < uint32(c) {
		cP = eR
		A = cQ
		u = cV
		v = cR
		k = cS
		bP = 0
		bz = dH
		w = cT
		b5 = cU
		goto dR
	}
	dJ = cQ
	aV = cV
	dK = cR
	cW = cS
	cX = H
	dL = ao
	cY = E
	cZ = cT
	e8 = cU
	e9 = U
	fa = V
ac:
	i8 = 0
	if base.B2i32(aV == -1)|base.B2i32(i8 <= dJ)|base.B2i32(i8 <= dK) == i8 {
		goto ed
	}
	bC = dJ
	bD = aV
	a8 = dK
ee:
	if a8|(bC|bD) < 0 {
		e = h
		f = p
		goto a
	}
	if cO != 0 {
		goto ef
	}
	if e8&1 != 0 {
		goto eg
	}
	p0 = 1
	if base.B2i32(11 < uint32(bD-p0))|base.B2i32(31 <= uint32(a8-p0)) == 0 {
		goto eh
	}
	if (base.B2i32(12 < uint32(a8))|base.B2i32(31 < uint32(bC))|base.B2i32(uint32(bD) < 32)|dL)&1 != 0 {
		e = h
		f = p
		goto a
	}
	ja = a8
	b7 = bD
	jb = bC
as:
	if uint32(b7) < 100 {
		goto ei
	}
	p1 = b7
ej:
	if uint32(b7) < 50 {
		goto ek
	}
	jc = p1
el:
	if fa&1 != 0 {
		goto em
	}
	p2 = jc
en:
	p3 = ja
	p4 = p2
	p5 = jb
eo:
	p6 = 0
	if p6 < cX {
		goto ep
	}
	p7 = p6
eq:
	if cX <= 0 {
		goto er
	}
	qL = base.F64_mul(base.F64_convert_i32_u(p7), float64(1000))
es:
	p8 = 0
	if p8 < cY {
		goto et
	}
	p9 = p8
eu:
	if cY <= 0 {
		goto ev
	}
	qM = base.F64_mul(base.F64_convert_i32_u(p9), float64(60000))
ew:
	qa = 0
	if qa < cW {
		goto ex
	}
	qb = qa
ey:
	if cW <= 0 {
		goto ez
	}
	qN = base.F64_mul(base.F64_convert_i32_u(qb), float64(3.6e+06))
eA:
	qO = base.F64_add(base.F64_add(qL, base.F64_add(qM, qN)), base.F64_convert_i32_u(e9))
	m.StepsLeft = b - 1
	qP = Fn1377(m, base.F64_convert_i32_s(p4), base.F64_convert_i32_s(p3-1), base.F64_convert_i32_u(p5))
	a = m.M
	b = m.StepsLeft
	if uint64(base.I64_reinterpret_f64(qP)&9223372036854775807) < 9218868437227405312 {
		goto eB
	}
	qQ = math.Float64frombits(uint64(0x7ff8000000000000))
eC:
	if uint64(base.I64_reinterpret_f64(qO)&9223372036854775807) < 9218868437227405312 {
		goto eD
	}
	jq = math.Float64frombits(uint64(0x7ff8000000000000))
eE:
	if cZ == -1 {
		goto eF
	}
	jr = base.F64_add(jq, base.F64_mul(base.F64_convert_i32_s(cZ), float64(60000)))
eG:
	if base.F64_gt(base.F64_abs(jr), float64(9.223372036854776e+18)) != 0 {
		goto eH
	}
	jt = base.I64_trunc_sat_f64_s(jr)
eI:
	if cZ != -1 {
		c0 = h
		bR = jt
		goto L
	}
	fb = h3
	bs = h
	bE = jt
	goto Q
b:
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n5 = *(*int32)(unsafe.Add(a, uint32(tW)+84))
	if n5 == 0 {
		h3 = l0
		h = aP
		p = fi
		goto ab
	}
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	m.StepsLeft = b - 1
	m.T0[n5].(func(*base.Module, int32, int32))(m, tY, 8)
	a = m.M
	b = m.StepsLeft
	h3 = l0
	h = aP
	p = fi
	goto ab
ad:
	if uint32(c) <= uint32(aS) {
		hT = jM
		hU = aS
		hV = jN
		hW = i
		hX = i
		hY = i
		goto at
	}
	bq = aS + d
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if tz != 84 {
		hT = jM
		hU = aS
		hV = jN
		hW = i
		hX = i
		hY = i
		goto at
	}
	hJ = aS + 3
	if uint32(c) < uint32(hJ) {
		goto b
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	nk = tA - 48
	if 9 < uint32(nk&255) {
		goto b
	}
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(bq+2))))
	nl = tB - 48
	if base.B2i32(9 < uint32(nl&255))|base.B2i32(uint32(c) <= uint32(hJ)) != 0 {
		goto b
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(hJ+d))))
	if tC != 58 {
		goto b
	}
	dw = aS + 6
	if uint32(c) < uint32(dw) {
		goto b
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(bq+4))))
	nm = tD - 48
	if 9 < uint32(nm&255) {
		goto b
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(bq+5))))
	nn = tE - 48
	if 9 < uint32(nn&255) {
		goto b
	}
	no = 0
	if uint32(c) <= uint32(dw) {
		goto eJ
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(dw+d))))
	if tF != 58 {
		goto eK
	}
	dx = aS + 9
	if uint32(c) < uint32(dx) {
		goto b
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(bq+7))))
	np = tG - 48
	if 9 < uint32(np&255) {
		goto b
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(bq+8))))
	nq = tH - 48
	if 9 < uint32(nq&255) {
		goto b
	}
	hK = nq + np*10
	if uint32(c) <= uint32(dx) {
		goto eL
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(dx+d))))
	if tI != 46 {
		goto eM
	}
	nr = 10
	ns = aS + nr
	eo = c - aS - nr
	if eo == 0 {
		b0 = i
		by = i
		goto H
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(ns+d))))
	nt = (tJ - 48) & 255
	if 9 < uint32(nt) {
		b0 = i
		by = i
		goto H
	}
	hL = nt * 100
	hM = 1
	if eo == hM {
		b0 = hL
		by = hM
		goto H
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+11)))
	nu = tK - 48
	if 9 < uint32(nu&255) {
		b0 = hL
		by = hM
		goto H
	}
	hN = hL + nu*10&254
	hO = 2
	if eo == hO {
		b0 = hN
		by = hO
		goto H
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+12)))
	nv = (tL - 48) & 255
	if 9 < uint32(nv) {
		b0 = hN
		by = hO
		goto H
	}
	b0 = nv + hN
	by = 3
H:
	nw = ns + by
	if uint32(c) <= uint32(nw) {
		goto eN
	}
	dy = by + 10
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(dy+bq))))
	if 9 < uint32((tM-48)&255) {
		goto eP
	}
	nx = dy + 1
	if uint32(aS+nx) < uint32(c) {
		dy = nx
		goto eO
	}
	hP = eo
	hQ = c
au:
	if hP == 0 {
		goto n
	}
	bi = hQ
	bM = b0
	bN = hK
U:
	ny = 10
	ep = nl + nk*ny
	eq = nn + nm*ny
	er = 1
	if uint32(c) <= uint32(bi) {
		goto av
	}
	hR = bi + d
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	switch nz - 43 {
	case 0:
		nA = er
		goto aw
	case 1:
		es = ep
		hZ = bi
		et = 0
		h0 = er
		eu = no
		ev = bM
		ew = bN
		h1 = 1
		dA = eq
		goto ax
	case 2:
		goto eQ
	default:
	}
	if nz != 90 {
		goto av
	}
	hT = ep
	hU = bi + 1
	hV = er
	hW = bM
	hX = bN
	hY = eq
at:
	nK = 0
	nL = hT
	nM = hU
	nN = hV
	nO = nK
	nP = hW
	nQ = hX
	nR = hY
	nS = nK
eR:
	es = nL
	hZ = nM
	et = nS
	h0 = nN
	eu = nO
	ev = nP
	ew = nQ
	h1 = 0
	dA = nR
ax:
	if base.B2i32(uint32((em-13)&255) < 244)|base.B2i32(30 < uint32(en)) != 0 {
		goto n
	}
	nT = es & 255
	if 24 < uint32(nT) {
		goto n
	}
	if nT == 24 {
		goto eS
	}
	if 59 < uint32(dA&255) {
		goto n
	}
eT:
	nV = ew & 255
	nW = 59
	if base.B2i32(uint32(nW) < uint32(nV))|base.B2i32(23 < uint32(eu))|(base.B2i32(hZ != c)|base.B2i32(uint32(nW) < uint32(et))) != 0 {
		goto n
	}
	nX = 255
	cB = jK * jL
	nY = cB - 1969
	nZ = base.I32_div_s(nY, int32(4))
	n0 = cB - 1601
	n1 = 400
	n2 = base.I32_div_s(n0, n1)
	n3 = cB - 1901
	tS = base.I32_div_s(n3, int32(-100))
	h2 = 31
	tT = base.I32_rem_s(n3, int32(100))
	tU = base.I32_rem_s(cB, int32(100))
	if tU != 0 {
		goto eU
	}
	n4 = 15
eV:
	tV = *(*int32)(unsafe.Add(a, uint32(base.B2i32(n4&cB == 0)*52+em&255<<2)+uint32(_consts[10])))
	qT = base.I64_extend_i32_u(dA&nX*60000+es&nX*3600000+ev+nV*1000) + base.I64_extend_i32_s(nZ+(n2+cB*365+tS)+(n0-n2*n1)>>(uint(h2)%32)+int32(uint32(tT)>>(uint(h2)%32))+(nY-nZ<<2)>>(uint(h2)%32)-719050+en+tV)*86400000
	if h1 != 0 {
		fb = l0
		bs = aP
		bE = qT
		goto Q
	}
	c0 = aP
	bR = qT - base.I64_extend_i32_s((et*60000+eu*3600000)*h0)
	goto L
ay:
	aS = cb
	em = 1
	en = 0
	goto ad
az:
	aS = dN
	em = jQ
	en = 0
	goto ad
a8:
	fi = math.Float64frombits(uint64(0xffffffffffffffff))
	if c == 0 {
		e = aP
		f = fi
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dM == 43 {
		goto eW
	}
	if dM != 45 {
		goto eX
	}
	jy = -1
eY:
	if uint32(c) < 7 {
		goto b
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	jz = ra - 48
	if 9 < uint32(jz&255) {
		goto b
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	jA = rb - 48
	if 9 < uint32(jA&255) {
		goto b
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	jB = rc - 48
	if 9 < uint32(jB&255) {
		goto b
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	jC = rd - 48
	if 9 < uint32(jC&255) {
		goto b
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	jD = re - 48
	if 9 < uint32(jD&255) {
		goto b
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	jE = rf - 48
	if 9 < uint32(jE&255) {
		goto b
	}
	c1 = 10
	c2 = 255
	jF = ((((jA+jz*c1)&c2*c1+jB&c2)*c1+jC&c2)*c1+jD&c2)*c1 + jE&c2
	if jF|base.B2i32(dM == 43) != 0 {
		jK = jF
		jL = jy
		cb = 7
		goto aA
	}
	goto b
aA:
	jM = 0
	jN = 1
	if uint32(c) <= uint32(cb) {
		goto ay
	}
	c3 = cb + d
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if rj != 45 {
		goto ay
	}
	dN = cb + 3
	if uint32(c) < uint32(dN) {
		goto b
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(c3+1))))
	jO = rk - 48
	if 9 < uint32(jO&255) {
		goto b
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(c3+2))))
	jP = rl - 48
	if 9 < uint32(jP&255) {
		goto b
	}
	jQ = jP + jO*10
	if uint32(c) <= uint32(dN) {
		goto az
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(dN+d))))
	if rm != 45 {
		goto az
	}
	jR = cb + 6
	if uint32(c) < uint32(jR) {
		goto b
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(c3+4))))
	jS = rn - 48
	if 9 < uint32(jS&255) {
		goto b
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(c3+5))))
	jT = ro - 48
	if 9 < uint32(jT&255) {
		goto b
	}
	aS = jR
	em = jQ
	en = (jT+jS*10)&255 - 1
	goto ad
eX:
	if uint32(c) < 4 {
		goto b
	}
	jG = dM - 48
	if 9 < uint32(jG&255) {
		goto b
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	jH = rg - 48
	if 9 < uint32(jH&255) {
		goto b
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	jI = rh - 48
	if 9 < uint32(jI&255) {
		goto b
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	jJ = ri - 48
	if 9 < uint32(jJ&255) {
		goto b
	}
	fk = 10
	fl = 255
	jK = ((jH+jG*fk)&fl*fk+jI&fl)*fk + jJ&fl
	jL = 1
	cb = 4
	goto aA
eW:
	jy = 1
	goto eY
ah:
	j7 = 0
	j8 = 1
	if uint32(c) <= uint32(bS) {
		goto eZ
	}
	j9 = 1
	c6 = d + bS<<(uint(j9)%32)
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	if rp != 45 {
		c7 = j9
		aQ = bS
		c8 = 0
		goto ae
	}
	dP = bS + 3
	if uint32(c) < uint32(dP) {
		goto c
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(c6+2))))
	if 9 < uint32((ka-48)&65535) {
		goto c
	}
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(c6+4))))
	if 9 < uint32((kb-48)&65535) {
		goto c
	}
	kc = 15
	kd = ka&kc*10 + kb&kc
	if uint32(c) <= uint32(dP) {
		goto aB
	}
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(d+dP<<1))))
	if rq != 45 {
		goto aB
	}
	ke = bS + 6
	if uint32(c) < uint32(ke) {
		goto c
	}
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(c6+8))))
	if 9 < uint32((kf-48)&65535) {
		goto c
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(c6+10))))
	if 9 < uint32((kg-48)&65535) {
		goto c
	}
	kh = 15
	c7 = kd
	aQ = ke
	c8 = kf&kh*10 + kg&kh - 1
ae:
	if uint32(c) <= uint32(aQ) {
		fx = j7
		fy = aQ
		fz = j8
		fA = i
		fB = i
		fC = i
		goto aC
	}
	bu = d + aQ<<1
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if rr != 84 {
		fx = j7
		fy = aQ
		fz = j8
		fA = i
		fB = i
		fC = i
		goto aC
	}
	fn = aQ + 3
	if uint32(c) < uint32(fn) {
		goto c
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(bu+2))))
	if 9 < uint32((ki-48)&65535) {
		goto c
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(bu+4))))
	if base.B2i32(9 < uint32((kj-48)&65535))|base.B2i32(uint32(c) <= uint32(fn)) != 0 {
		goto c
	}
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(d+fn<<1))))
	if rs != 58 {
		goto c
	}
	c9 = aQ + 6
	if uint32(c) < uint32(c9) {
		goto c
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(bu+8))))
	if 9 < uint32((kk-48)&65535) {
		goto c
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(bu+10))))
	if 9 < uint32((kl-48)&65535) {
		goto c
	}
	km = 0
	if uint32(c) <= uint32(c9) {
		goto e0
	}
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(d+c9<<1))))
	if rt != 58 {
		goto e1
	}
	da = aQ + 9
	if uint32(c) < uint32(da) {
		goto c
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(bu+14))))
	if 9 < uint32((kn-48)&65535) {
		goto c
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(bu+16))))
	if 9 < uint32((ko-48)&65535) {
		goto c
	}
	kp = 15
	fo = kn&kp*10 + ko&kp
	if uint32(c) <= uint32(da) {
		goto e2
	}
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(d+da<<1))))
	if ru != 46 {
		goto e3
	}
	kq = 10
	dQ = aQ + kq
	dR = c - aQ - kq
	if dR == 0 {
		goto e4
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(d+dQ<<1))))
	if 9 < uint32((kr-48)&65535) {
		bo = 0
		bT = i
		goto I
	}
	fp = kr & 15 * 100
	if dR == 1 {
		goto e5
	}
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+22)))
	if 9 < uint32((ks-48)&65535) {
		goto e6
	}
	fq = ks&15*10 + fp
	fr = 2
	if dR == fr {
		bo = fr
		bT = fq
		goto I
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+24)))
	if 9 < uint32((kt-48)&65535) {
		bo = fr
		bT = fq
		goto I
	}
	bo = 3
	bT = kt&15 + fq
I:
	ku = bo + dQ
	if uint32(c) <= uint32(ku) {
		goto e7
	}
	fs = (aQ+bo)<<1 + d + 20
	dS = bo
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(fs))))
	if 9 < uint32((rv-48)&65535) {
		goto e9
	}
	kv = dS + 1
	if uint32(dQ+kv) < uint32(c) {
		fs = fs + 2
		dS = kv
		goto e8
	}
	ft = dR
	fu = c
aD:
	if ft == 0 {
		goto o
	}
	a9 = fu
	bF = bT
	bG = fo
V:
	dT = 15
	kw = 10
	dU = ki&dT*kw + kj&dT
	dV = kk&dT*kw + kl&dT
	dW = 1
	if uint32(c) <= uint32(a9) {
		goto aE
	}
	kx = 1
	fv = d + a9<<(uint(kx)%32)
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(fv))))
	switch ky - 43 {
	case 0:
		kz = dW
		goto aF
	case 1:
		dc = dU
		fD = a9
		fE = dW
		dY = 0
		dZ = km
		d0 = bF
		dd = bG
		fF = kx
		de = dV
		goto aG
	case 2:
		goto fa
	default:
	}
	if ky != 90 {
		goto aE
	}
	fx = dU
	fy = a9 + 1
	fz = dW
	fA = bF
	fB = bG
	fC = dV
aC:
	kI = 0
	kJ = fx
	kK = fy
	kL = fz
	kM = kI
	kN = fA
	kO = fB
	kP = fC
	kQ = kI
fb:
	dc = kJ
	fD = kK
	fE = kL
	dY = kQ
	dZ = kM
	d0 = kN
	dd = kO
	fF = 0
	de = kP
aG:
	if base.B2i32(uint32(c7-13) < 4294967284)|base.B2i32(30 < uint32(c8))|base.B2i32(24 < uint32(dc)) != 0 {
		goto o
	}
	if dc == 24 {
		goto fc
	}
	if 59 < uint32(de) {
		goto o
	}
fd:
	kR = 59
	if base.B2i32(uint32(kR) < uint32(dd))|base.B2i32(23 < uint32(dZ))|(base.B2i32(fD != c)|base.B2i32(uint32(kR) < uint32(dY))) != 0 {
		goto o
	}
	cd = j5 * j6
	kS = cd - 1969
	kT = base.I32_div_s(kS, int32(4))
	kU = cd - 1601
	kV = 400
	kW = base.I32_div_s(kU, kV)
	kX = cd - 1901
	rx = base.I32_div_s(kX, int32(-100))
	fG = 31
	ry = base.I32_rem_s(kX, int32(100))
	rz = base.I32_rem_s(cd, int32(100))
	if rz != 0 {
		goto fe
	}
	kY = 15
ff:
	rA = *(*int32)(unsafe.Add(a, uint32(base.B2i32(kY&cd == 0)*52+c7<<2)+uint32(_consts[10])))
	qS = base.I64_extend_i32_u(de*60000+dc*3600000+d0+dd*1000&65528) + base.I64_extend_i32_s(kT+(kW+cd*365+rx)+(kU-kW*kV)>>(uint(fG)%32)+int32(uint32(ry)>>(uint(fG)%32))+(kS-kT<<2)>>(uint(fG)%32)-719050+c8+rA)*86400000
	if fF != 0 {
		fb = l0
		bs = aP
		bE = qS
		goto Q
	}
	c0 = aP
	bR = qS - base.I64_extend_i32_s((dY*60000+dZ*3600000)*fE)
	goto L
ba:
	if base.B2i32(uint32(c) < 4)|base.B2i32(9 < uint32((c4-48)&65535)) != 0 {
		goto c
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if 9 < uint32((j2-48)&65535) {
		goto c
	}
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if 9 < uint32((j3-48)&65535) {
		goto c
	}
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	if 9 < uint32((j4-48)&65535) {
		goto c
	}
	dO = 15
	fm = 10
	j5 = 1
	j6 = ((c4&dO*fm+j2&dO)*fm+j3&dO)*fm + j4&dO
	bS = 4
	goto ah
a9:
	jU = 1
	goto bb
eZ:
	c7 = 1
	aQ = bS
	c8 = 0
	goto ae
aB:
	c7 = kd
	aQ = dP
	c8 = 0
	goto ae
o:
	if l0 == 0 {
		fH = l0
		g = aP
		o = fj
		goto ai
	}
	goto c
e0:
	a9 = c9
	bF = i
	bG = i
	goto V
e1:
	a9 = c9
	bF = i
	bG = i
	goto V
e2:
	a9 = da
	bF = i
	bG = fo
	goto V
e3:
	a9 = da
	bF = i
	bG = fo
	goto V
e4:
	bo = 0
	bT = i
	goto I
e5:
	bo = 1
	bT = fp
	goto I
e6:
	bo = 1
	bT = fp
	goto I
e7:
	ft = bo
	fu = ku
	goto aD
e9:
	ft = dS
	fu = dS + dQ
	goto aD
aE:
	dc = dU
	fD = a9
	fE = dW
	dY = 0
	dZ = km
	d0 = bF
	dd = bG
	fF = 1
	de = dV
	goto aG
aF:
	db = a9 + 3
	if uint32(c) < uint32(db) {
		goto o
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(fv+2))))
	if 9 < uint32((kA-48)&65535) {
		goto o
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(fv+4))))
	if 9 < uint32((kB-48)&65535) {
		goto o
	}
	if uint32(db) < uint32(c) {
		goto fg
	}
	fw = db
fh:
	kD = fw + 2
	if uint32(c) < uint32(kD) {
		goto o
	}
	kE = d + fw<<1
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(kE))))
	if 9 < uint32((kF-48)&65535) {
		goto o
	}
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(kE+2))))
	if 9 < uint32((kG-48)&65535) {
		goto o
	}
	dX = 15
	kH = 10
	kJ = dU
	kK = kD
	kL = kz
	kM = kA&dX*kH + kB&dX
	kN = bF
	kO = bG
	kP = dV
	kQ = kF&dX*kH + kG&dX
	goto fb
fa:
	kz = -1
	goto aF
fg:
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(d+db<<1))))
	if rw == 58 {
		goto fi
	}
	kC = db
fj:
	fw = kC
	goto fh
fi:
	kC = a9 + 4
	goto fj
fc:
	if dd|de != 0 {
		goto o
	}
	if d0 <= 0 {
		goto fd
	}
	goto o
fe:
	kY = 3
	goto ff
bd:
	df = bH
	cf = ce
	goto N
be:
	df = bH
	cf = ce
	goto N
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aX
	I = 1
	goto d
fk:
	aX = 5
	goto p
fl:
	aX = 7
	goto p
bh:
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if rW&223 != 69 {
		I = Y
		goto d
	}
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rX&223 != 67 {
		I = Y
		goto d
	}
	aX = 12
	goto p
bl:
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if rU&223 != 79 {
		I = Y
		goto d
	}
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rV&223 != 86 {
		I = Y
		goto d
	}
	aX = 11
	goto p
bm:
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if rS&223 != 67 {
		I = Y
		goto d
	}
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rT&223 != 84 {
		I = Y
		goto d
	}
	aX = 10
	goto p
bn:
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if rQ&223 != 69 {
		I = Y
		goto d
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rR&223 != 80 {
		I = Y
		goto d
	}
	aX = 9
	goto p
fm:
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rP&223 != 71 {
		I = Y
		goto d
	}
	aX = 8
	goto p
fn:
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	switch rO&223 - 76 {
	case 0:
		goto fl
	default:
		I = Y
		goto d
	case 2:
		aX = 6
		goto p
	}
bg:
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	switch rM&223 - 80 {
	case 0:
		goto fo
	default:
		I = Y
		goto d
	case 5:
		goto fm
	}
bk:
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if rK&223 != 65 {
		I = Y
		goto d
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	switch rL&223 - 82 {
	case 0:
		aX = 3
		goto p
	default:
		I = Y
		goto d
	case 7:
		goto fk
	}
bi:
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if rI&223 != 69 {
		I = Y
		goto d
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rJ&223 != 66 {
		I = Y
		goto d
	}
	aX = 2
	goto p
bj:
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	k2 = rG & 223
	if k2 == 85 {
		goto fn
	}
	if k2 != 65 {
		I = Y
		goto d
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rH&223 != 78 {
		I = Y
		goto d
	}
	aX = 1
	goto p
fo:
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rN&223 != 82 {
		I = Y
		goto d
	}
	aX = 4
	goto p
bo:
	k3 = 1
	if 9 < uint32((d2-48)&65535) {
		df = fL
		cf = k3
		goto N
	}
	aY = d1 + bH
	d3 = k3
	goto aj
F:
	lw = 0
	lx = -1
	gi = g + 24
	if uint32(c) <= uint32(aY) {
		goto fp
	}
	gj = 1
	cn = d + aY<<(uint(gj)%32)
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if 9 < uint32((lz-48)&65535) {
		goto fq
	}
	gk = lz & 15
	lB = c - aY
	if uint32(lB) <= uint32(c) {
		goto fr
	}
	co = 0
fs:
	if co == 1 {
		be = gk
		bf = gj
		goto A
	}
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+2)))
	if 9 < uint32((lC-48)&65535) {
		be = gk
		bf = gj
		goto A
	}
	gl = gk*10 + lC&15
	gm = 2
	if co == gm {
		be = gl
		bf = gm
		goto A
	}
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+4)))
	if 9 < uint32((lD-48)&65535) {
		be = gl
		bf = gm
		goto A
	}
	gn = gl*10 + lD&15
	gp = 3
	if co == gp {
		be = gn
		bf = gp
		goto A
	}
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+6)))
	if 9 < uint32((lE-48)&65535) {
		be = gn
		bf = gp
		goto A
	}
	gq = gn*10 + lE&15
	gr = 4
	if co == gr {
		be = gq
		bf = gr
		goto A
	}
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+8)))
	if 9 < uint32((lF-48)&65535) {
		be = gq
		bf = gr
		goto A
	}
	gs = gq*10 + lF&15
	gt = 5
	if co == gt {
		be = gs
		bf = gt
		goto A
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+10)))
	if 9 < uint32((lG-48)&65535) {
		be = gs
		bf = gt
		goto A
	}
	be = gs*10 + lG&15
	bf = 6
A:
	*(*int32)(unsafe.Add(a, uint32(gi))) = be
	d4 = bf
aH:
	if d4 == 0 {
		goto B
	}
	gu = d4 + aY
	if uint32(c) <= uint32(gu) {
		goto B
	}
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(d+gu<<1))))
	if sm != 45 {
		goto B
	}
	d5 = gu + 1
	if uint32(c) <= uint32(d5) {
		goto B
	}
	gv = 1
	lH = d + d5<<(uint(gv)%32)
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(lH))))
	if 9 < uint32((lI-48)&65535) {
		goto B
	}
	gw = lI & 15
	lJ = c - d5
	if uint32(lJ) <= uint32(c) {
		goto ft
	}
	lK = 0
fu:
	if lK == 1 {
		d6 = gw
		gx = gv
		goto aI
	}
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(lH)+2)))
	if 9 < uint32((lL-48)&65535) {
		d6 = gw
		gx = gv
		goto aI
	}
	d6 = gw*10 + lL&15
	gx = 2
aI:
	gy = gx + d5
	if uint32(c) <= uint32(gy) {
		goto B
	}
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(d+gy<<1))))
	if sn != 45 {
		goto B
	}
	d7 = gy + 1
	gz = g + 20
	if uint32(c) <= uint32(d7) {
		goto fv
	}
	gA = 1
	cp = d + d7<<(uint(gA)%32)
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if 9 < uint32((lN-48)&65535) {
		goto fw
	}
	gB = lN & 15
	lP = c - d7
	if uint32(lP) <= uint32(c) {
		goto fx
	}
	cq = 0
fy:
	if cq == 1 {
		bg = gB
		bh = gA
		goto C
	}
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+2)))
	if 9 < uint32((lQ-48)&65535) {
		bg = gB
		bh = gA
		goto C
	}
	gC = gB*10 + lQ&15
	gD = 2
	if cq == gD {
		bg = gC
		bh = gD
		goto C
	}
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+4)))
	if 9 < uint32((lR-48)&65535) {
		bg = gC
		bh = gD
		goto C
	}
	gE = gC*10 + lR&15
	gF = 3
	if cq == gF {
		bg = gE
		bh = gF
		goto C
	}
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+6)))
	if 9 < uint32((lS-48)&65535) {
		bg = gE
		bh = gF
		goto C
	}
	gG = gE*10 + lS&15
	gH = 4
	if cq == gH {
		bg = gG
		bh = gH
		goto C
	}
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+8)))
	if 9 < uint32((lT-48)&65535) {
		bg = gG
		bh = gH
		goto C
	}
	gI = gG*10 + lT&15
	gJ = 5
	if cq == gJ {
		bg = gI
		bh = gJ
		goto C
	}
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+10)))
	if 9 < uint32((lU-48)&65535) {
		bg = gI
		bh = gJ
		goto C
	}
	bg = gI*10 + lU&15
	bh = 6
C:
	*(*int32)(unsafe.Add(a, uint32(gz))) = bg
	d8 = bh
aJ:
	if d8 == 0 {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(dj-1) < 12 {
		bU = dj
		goto aK
	}
	lV = -1
	if dj == 0 {
		bU = lV
		goto aK
	}
	if dj < 32 {
		goto B
	}
	bU = lV
aK:
	so = base.B2i32(bU < 0)
	if bU < 0 {
		goto fz
	}
	gK = bU
fA:
	if uint32(gK-13) < 4294967284 {
		goto B
	}
	lW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bU < 0 {
		goto fB
	}
	gL = d6
fC:
	if uint32(gL-32) < 4294967265 {
		bV = aY
		dk = lx
		dl = lw
		dm = -1
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gK
	if bU < 0 {
		goto fD
	}
	cr = lW
fE:
	if uint32(cr) < 100 {
		goto fF
	}
	lX = cr
fG:
	if cr < 50 {
		goto fH
	}
	lY = lX
fI:
	bV = d8 + d7
	dk = gL
	dl = 1
	dm = lY
	goto W
bp:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(fN))) = k4
	dg = k4
	goto ak
bq:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(fN))) = k6
	dg = k6
	goto ak
br:
	ch = k7
	goto bs
bt:
	if uint32(c) <= uint32(ci) {
		dh = ci
		f1 = le
		goto aL
	}
	fZ = ci
	f0 = ld + d + 2
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(f0))))
	lh = base.B2i32(uint32((lg&65503-91)&65535) < 65510)
	if uint32((lg&65503-91)&65535) < 65510 {
		dh = fZ
		f1 = lh
		goto aL
	}
	li = fZ + 1
	if uint32(li) < uint32(c) {
		fZ = li
		f0 = f0 + 2
		goto fJ
	}
	dh = c
	f1 = lh
aL:
	J = 0
	aB = d + ci<<1
	if uint32(dh-ci) < 3 {
		K = J
		goto h
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(rZ)+uint32(_consts[2]))))
	switch r0 - 97 {
	case 0:
		goto fK
	default:
		K = J
	case 3:
		goto fL
	case 5:
		goto fM
	case 9:
		goto fN
	case 12:
		goto fO
	case 13:
		goto fP
	case 14:
		goto fQ
	case 18:
		goto fR
	}
h:
	if base.B2i32(f1 == J)|base.B2i32(K == 0) != 0 {
		goto F
	}
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(d+dh<<1))))
	if sj != 45 {
		goto F
	}
	di = dh + 1
	goto bu
q:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = aZ
	K = 1
	goto h
fS:
	aZ = 5
	goto q
fT:
	aZ = 7
	goto q
fL:
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	if sh&223 != 69 {
		K = J
		goto h
	}
	si = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if si&223 != 67 {
		K = J
		goto h
	}
	aZ = 12
	goto q
fP:
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	if sf&223 != 79 {
		K = J
		goto h
	}
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if sg&223 != 86 {
		K = J
		goto h
	}
	aZ = 11
	goto q
fQ:
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	if sd&223 != 67 {
		K = J
		goto h
	}
	se = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if se&223 != 84 {
		K = J
		goto h
	}
	aZ = 10
	goto q
fR:
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	if sb&223 != 69 {
		K = J
		goto h
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if sc&223 != 80 {
		K = J
		goto h
	}
	aZ = 9
	goto q
fU:
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if sa&223 != 71 {
		K = J
		goto h
	}
	aZ = 8
	goto q
fV:
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	switch r9&223 - 76 {
	case 0:
		goto fT
	default:
		K = J
		goto h
	case 2:
		aZ = 6
		goto q
	}
fK:
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	switch r7&223 - 80 {
	case 0:
		goto fW
	default:
		K = J
		goto h
	case 5:
		goto fU
	}
fO:
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	if r5&223 != 65 {
		K = J
		goto h
	}
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	switch r6&223 - 82 {
	case 0:
		aZ = 3
		goto q
	default:
		K = J
		goto h
	case 7:
		goto fS
	}
fM:
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	if r3&223 != 69 {
		K = J
		goto h
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if r4&223 != 66 {
		K = J
		goto h
	}
	aZ = 2
	goto q
fN:
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	lj = r1 & 223
	if lj == 85 {
		goto fV
	}
	if lj != 65 {
		K = J
		goto h
	}
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if r2&223 != 78 {
		K = J
		goto h
	}
	aZ = 1
	goto q
fW:
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if r8&223 != 82 {
		K = J
		goto h
	}
	aZ = 4
	goto q
bv:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(f2))) = lk
	cl = lk
	goto al
bw:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(f2))) = lm
	cl = lm
	goto al
bx:
	ck = ln
	goto by
bz:
	sk = int32(*(*uint16)(unsafe.Add(a, uint32(d+gd<<1))))
	if uint32((sk-48)&65535) < 10 {
		goto F
	}
	goto bA
bB:
	gh = ge
	goto bC
bD:
	lt = cl
	goto bE
bF:
	cm = gf
	goto bG
bH:
	lu = cm + 1900
	goto bI
bJ:
	sl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = sl
	goto bK
bL:
	lv = cm + 2000
	goto bM
B:
	bV = aY
	dk = lx
	dl = lw
	dm = -1
	goto W
fp:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(gi))) = ly
	d4 = ly
	goto aH
fq:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(gi))) = lA
	d4 = lA
	goto aH
fr:
	co = lB
	goto fs
ft:
	lK = lJ
	goto fu
fv:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(gz))) = lM
	d8 = lM
	goto aJ
fw:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(gz))) = lO
	d8 = lO
	goto aJ
fx:
	cq = lP
	goto fy
fz:
	gK = d6
	goto fA
fB:
	gL = lW
	goto fC
fD:
	cr = dj
	goto fE
fF:
	lX = cr + 1900
	goto fG
fH:
	lY = cr + 2000
	goto fI
bN:
	d9 = -1
	aR = l2
	dt = dk
	du = dm
	dv = 0
	cy = d9
	cz = d9
	cA = d9
	bY = d9
	ej = d3
	ek = i
	el = i
	goto X
fX:
	aR = ab
	dt = ad
	du = ae
	dv = af
	cy = ag
	cz = ah
	cA = ai
	bY = aj
	ej = bW
	ek = ak
	el = al
	goto X
j:
	if uint32(ac) < uint32(c) {
		l3 = aC
		l4 = ab
		l5 = ac
		l6 = ad
		l7 = ae
		Z = af
		G = ag
		l8 = bv
		l9 = ah
		C = ai
		ma = aj
		L = aD
		mb = bW
		N = ak
		O = al
		goto bO
	}
	goto fX
O:
	aC = bJ
	ab = q
	ac = ei
	ad = r
	ae = z
	af = Z
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
bU:
	if uint32(c) <= uint32(aK) {
		ei = aK
		goto O
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(d+aK<<1))))
	if uint32((tx-48)&65535) < 10 {
		goto fY
	}
	mZ = bJ
fZ:
	aC = mZ
	ab = q
	ac = aK
	ad = r
	ae = z
	af = Z
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
af:
	if dp == 8239 {
		goto f0
	}
	aM = dp
f1:
	ef = 0
	if base.B2i32(bJ != 47)|base.B2i32(q < ef)|(base.B2i32(r < ef)|base.B2i32(ef <= z)) == ef {
		goto f2
	}
	switch dp - 47 {
	case 0:
		goto f3
	default:
	case 11:
		goto f4
	}
	mL = -1
	mM = 46
	if (base.B2i32(aM == 43)|base.B2i32(aM == 90)|base.B2i32(aM == 122))&base.B2i32(j != mL)|(base.B2i32(ec&(base.B2i32(uint32(aM-mM) < 4294967294)&base.B2i32(32 < uint32(aM))&base.B2i32(aM != 40)) == 0)|base.B2i32(aM == mM)&base.B2i32(G == mL)) != 0 {
		goto aM
	}
	if 25 < uint32(aM&65503-65) {
		e = g
		f = o
		goto a
	}
	if q == -1 {
		goto aM
	}
	switch aM - 65 {
	case 0, 15:
		goto f5
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		e = g
		f = o
		goto a
	default:
	}
	mN = aM - 97
	if mN != 15 {
		goto f6
	}
	mO = 0
f7:
	if mO != 0 {
		e = g
		f = o
		goto a
	}
f5:
	if uint32(gM) <= uint32(B) {
		e = g
		f = o
		goto a
	}
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(dn+B<<1))))
	if tv|32 != 109 {
		e = g
		f = o
		goto a
	}
aM:
	if base.B2i32(D < 60)&L != 0 {
		goto f8
	}
	bL = 0
	if base.B2i32(j < bL)|base.B2i32(bL <= C) == bL {
		goto f9
	}
	hy = 0
	if base.B2i32(bJ != 58)|base.B2i32(C < hy)|base.B2i32(hy <= G) == hy {
		goto ga
	}
	if q < 0 {
		goto gb
	}
	if r < 0 {
		goto gc
	}
	if 0 <= z {
		e = g
		f = o
		goto a
	}
	aC = bL
	ab = q
	ac = B
	ad = r
	ae = D
	af = base.B2i32(3 < uint32(ed))
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
bQ:
	if L&base.B2i32(z != -1) != 0 {
		e = g
		f = o
		goto a
	}
	mc = -1
	if (base.B2i32(z == mc)|base.B2i32(j != mc)|bv)&1 != 0 {
		goto an
	}
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(l-2))))
	if 9 < uint32((sp-48)&65535) {
		e = g
		f = o
		goto a
	}
	goto an
bR:
	bK = 32
	goto bS
l:
	dq = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	mF = base.B2i32(dq == 10000) | bv
	if dq < 0 {
		goto gd
	}
	mJ = j
	mK = dq - 10000
ge:
	cs = r
	ct = z
	dr = mF
	cu = mJ
	cv = mK
	cw = bW
	cx = q
	goto P
b7:
	tu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = r
	ct = z
	dr = bv
	cu = j
	cv = s
	cw = 1
	cx = tu
	goto P
gf:
	ei = gQ + 2
	goto O
bT:
	if uint32(c) <= uint32(aK) {
		ei = aK
		goto O
	}
	md = 1
	gP = dn + bI<<(uint(md)%32)
	gQ = bI
	do = md
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(gP))))
	switch sq - 40 {
	case 0:
		goto gh
	case 1:
		goto gi
	default:
		gR = do
	}
aN:
	me = gQ + 1
	if gM != me {
		gP = gP + 2
		gQ = me
		do = gR
		goto gg
	}
	aR = q
	dt = r
	du = z
	dv = Z
	cy = G
	cz = j
	cA = C
	bY = s
	ej = bW
	ek = N
	el = O
	goto X
gi:
	if do < 2 {
		goto gf
	}
	gR = do - 1
	goto aN
gh:
	gR = do + 1
	goto aN
bV:
	if uint32(c) <= uint32(aK) {
		dp = bK
		D = gS
		B = aK
		ec = 0
		goto aO
	}
	gT = gS
	gU = aK
	gV = gO + dn
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	gX = gW - 48
	mf = base.B2i32(9 < uint32(gX))
	if 9 < uint32(gX) {
		dp = gW
		D = gT
		B = gU
		ec = mf
		goto aO
	}
	mg = gX + gT*10
	mh = gU + 1
	if c != mh {
		gT = mg
		gU = mh
		gV = gV + 2
		goto gj
	}
	dp = gW
	D = mg
	B = c
	ec = mf
aO:
	ed = B - bI
	if 9 < uint32(ed) {
		e = g
		f = o
		goto a
	}
	if bJ == 45 {
		goto gk
	}
	if bJ != 43 {
		goto af
	}
	if (bv|base.B2i32(j != -1))&1 == 0 {
		goto af
	}
gl:
	if base.B2i32(23 < D)|base.B2i32(2 < uint32(ed)) != 0 {
		goto gm
	}
	gZ = D * 60
gn:
	if uint32(s-1) < 4294967294 {
		e = g
		f = o
		goto a
	}
	ml = 0
	if bJ == 45 {
		goto gp
	}
	mm = ml - gZ
gq:
	aC = ml
	ab = q
	ac = B
	ad = r
	ae = z
	af = Z
	ag = G
	ah = j
	ai = C
	aj = mm
	aD = 1
	ak = N
	al = O
	goto j
gr:
	if (bv|base.B2i32(j != -1))&1 == 0 {
		goto af
	}
	goto gl
gk:
	gY = 0
	if base.B2i32((base.B2i32(s != gY)|L)&1 == gY)|base.B2i32(uint32(ed) < 4)|base.B2i32(gY <= z) != 0 {
		goto gr
	}
	mi = 1
	aC = 0
	ab = q
	ac = B
	ad = r
	ae = D
	af = mi
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = mi
	goto j
gm:
	mj = 100
	mk = base.I32_div_s(D, mj)
	gZ = mk*60 + (D - mk*mj)
	goto gn
gp:
	mm = gZ
	goto gq
bW:
	g0 = gO + dn
	g1 = aK
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(g0))))
	if 25 < uint32((sr&65503-65)&65535) {
		g2 = g1
		goto gt
	}
	mn = g1 + 1
	if c != mn {
		g0 = g0 + 2
		g1 = mn
		goto gs
	}
	g2 = c
gt:
	if bI == g2 {
		e = g
		f = o
		goto a
	}
	ee = g2
	goto bX
aP:
	g5 = l
	g6 = 0
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(sR)+uint32(_consts[2]))))
	sT = int32(*(*int8)(unsafe.Add(a, uint32(g6)+uint32(_consts[11]))))
	if sS != sT {
		goto aQ
	}
	ms = g6 + 1
	if t != ms {
		g5 = g5 + 2
		g6 = ms
		goto gu
	}
	if t != 3 {
		goto aQ
	}
	aL = 25359856
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(g+24))) = a0
	P = 1
	goto e
gv:
	a0 = 5
	goto r
gw:
	a0 = 7
	goto r
bZ:
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if sK&223 != 69 {
		P = aa
		goto e
	}
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sL&223 != 67 {
		P = aa
		goto e
	}
	a0 = 12
	goto r
b3:
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if sI&223 != 79 {
		P = aa
		goto e
	}
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sJ&223 != 86 {
		P = aa
		goto e
	}
	a0 = 11
	goto r
b4:
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if sG&223 != 67 {
		P = aa
		goto e
	}
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sH&223 != 84 {
		P = aa
		goto e
	}
	a0 = 10
	goto r
b5:
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if sE&223 != 69 {
		P = aa
		goto e
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sF&223 != 80 {
		P = aa
		goto e
	}
	a0 = 9
	goto r
gx:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sD&223 != 71 {
		P = aa
		goto e
	}
	a0 = 8
	goto r
gy:
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	switch sC&223 - 76 {
	case 0:
		goto gw
	default:
		P = aa
		goto e
	case 2:
		a0 = 6
		goto r
	}
bY:
	sA = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	switch sA&223 - 80 {
	case 0:
		goto gz
	default:
		P = aa
		goto e
	case 5:
		goto gx
	}
b2:
	sy = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if sy&223 != 65 {
		P = aa
		goto e
	}
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	switch sz&223 - 82 {
	case 0:
		a0 = 3
		goto r
	default:
		P = aa
		goto e
	case 7:
		goto gv
	}
b0:
	sw = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if sw&223 != 69 {
		P = aa
		goto e
	}
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sx&223 != 66 {
		P = aa
		goto e
	}
	a0 = 2
	goto r
b1:
	su = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	mo = su & 223
	if mo == 85 {
		goto gy
	}
	if mo != 65 {
		P = aa
		goto e
	}
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sv&223 != 78 {
		P = aa
		goto e
	}
	a0 = 1
	goto r
gz:
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sB&223 != 82 {
		P = aa
		goto e
	}
	a0 = 4
	goto r
b6:
	g3 = l
	g4 = 0
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(sM)+uint32(_consts[2]))))
	sO = int32(*(*int8)(unsafe.Add(a, uint32(g4)+uint32(_consts[12]))))
	if sN != sO {
		goto aP
	}
	mp = g4 + 1
	if t != mp {
		g3 = g3 + 2
		g4 = mp
		goto gA
	}
	if t != 3 {
		goto aP
	}
	aL = 25359864
	goto l
b8:
	sP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = q
	ct = z
	dr = bv
	cu = j
	cv = s
	cw = 1
	cx = sP
	goto P
b9:
	mq = r
	goto ca
cb:
	mr = q
	goto cc
aQ:
	g7 = l
	g8 = 0
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(sU)+uint32(_consts[2]))))
	sW = int32(*(*int8)(unsafe.Add(a, uint32(g8)+uint32(_consts[13]))))
	if sV != sW {
		goto gC
	}
	mt = g8 + 1
	if t != mt {
		g7 = g7 + 2
		g8 = mt
		goto gB
	}
	if t == 3 {
		aL = 25359848
		goto l
	}
gC:
	g9 = l
	ha = 0
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(sX)+uint32(_consts[2]))))
	sZ = int32(*(*int8)(unsafe.Add(a, uint32(ha)+uint32(_consts[14]))))
	if sY != sZ {
		goto gE
	}
	mu = ha + 1
	if t != mu {
		g9 = g9 + 2
		ha = mu
		goto gD
	}
	if t == 3 {
		aL = 25359840
		goto l
	}
gE:
	hb = l
	hc = 0
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(s0)+uint32(_consts[2]))))
	s2 = int32(*(*int8)(unsafe.Add(a, uint32(hc)+uint32(_consts[15]))))
	if s1 != s2 {
		goto gG
	}
	mv = hc + 1
	if t != mv {
		hb = hb + 2
		hc = mv
		goto gF
	}
	if t == 3 {
		aL = 25359832
		goto l
	}
gG:
	hd = l
	he = 0
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(s3)+uint32(_consts[2]))))
	s5 = int32(*(*int8)(unsafe.Add(a, uint32(he)+uint32(_consts[16]))))
	if s4 != s5 {
		goto gI
	}
	mw = he + 1
	if t != mw {
		hd = hd + 2
		he = mw
		goto gH
	}
	if t == 3 {
		aL = 25359824
		goto l
	}
gI:
	hf = l
	hg = 0
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(s6)+uint32(_consts[2]))))
	s8 = int32(*(*int8)(unsafe.Add(a, uint32(hg)+uint32(_consts[17]))))
	if s7 != s8 {
		goto gK
	}
	mx = hg + 1
	if t != mx {
		hf = hf + 2
		hg = mx
		goto gJ
	}
	if t == 3 {
		aL = 25359816
		goto l
	}
gK:
	hh = l
	hi = 0
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(s9)+uint32(_consts[2]))))
	tb = int32(*(*int8)(unsafe.Add(a, uint32(hi)+uint32(_consts[18]))))
	if ta != tb {
		goto gM
	}
	my = hi + 1
	if t != my {
		hh = hh + 2
		hi = my
		goto gL
	}
	if t == 3 {
		aL = 25359808
		goto l
	}
gM:
	hj = l
	hk = 0
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(tc)+uint32(_consts[2]))))
	te = int32(*(*int8)(unsafe.Add(a, uint32(hk)+uint32(_consts[19]))))
	if td != te {
		goto gO
	}
	mz = hk + 1
	if t != mz {
		hj = hj + 2
		hk = mz
		goto gN
	}
	if t == 3 {
		aL = 25359800
		goto l
	}
gO:
	hl = l
	hm = 0
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(tf)+uint32(_consts[2]))))
	th = int32(*(*int8)(unsafe.Add(a, uint32(hm)+uint32(_consts[20]))))
	if tg != th {
		goto gQ
	}
	mA = hm + 1
	if t != mA {
		hl = hl + 2
		hm = mA
		goto gP
	}
	if t == 2 {
		aL = 25359792
		goto l
	}
gQ:
	hn = l
	ho = 0
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ti)+uint32(_consts[2]))))
	tk = int32(*(*int8)(unsafe.Add(a, uint32(ho)+uint32(_consts[21]))))
	if tj != tk {
		goto gS
	}
	mB = ho + 1
	if t != mB {
		hn = hn + 2
		ho = mB
		goto gR
	}
	if t == 1 {
		aL = 25359784
		goto l
	}
gS:
	hp = l
	hq = 0
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(tl)+uint32(_consts[2]))))
	tn = int32(*(*int8)(unsafe.Add(a, uint32(hq)+uint32(_consts[22]))))
	if tm != tn {
		goto gU
	}
	mC = hq + 1
	if t != mC {
		hp = hp + 2
		hq = mC
		goto gT
	}
	if t == 3 {
		aL = 25359776
		goto l
	}
gU:
	hr = l
	hs = 0
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(to)+uint32(_consts[2]))))
	tq = int32(*(*int8)(unsafe.Add(a, uint32(hs)+uint32(_consts[23]))))
	if tp != tq {
		goto gW
	}
	mD = hs + 1
	if t != mD {
		hr = hr + 2
		hs = mD
		goto gV
	}
	if t == 2 {
		aL = 25359768
		goto l
	}
gW:
	ht = 0
	hu = l
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(tr)+uint32(_consts[2]))))
	tt = int32(*(*int8)(unsafe.Add(a, uint32(ht)+uint32(_consts[24]))))
	if ts != tt {
		e = g
		f = o
		goto a
	}
	mE = ht + 1
	if t != mE {
		ht = mE
		hu = hu + 2
		goto gX
	}
	if t != 2 {
		e = g
		f = o
		goto a
	}
	aL = 25359760
	goto l
gY:
	mG = 12
	if j != mG {
		goto gZ
	}
	mH = j
g0:
	if dq == -2 {
		goto g1
	}
	mI = j
g2:
	mJ = mI
	mK = s
	goto ge
gd:
	if 12 < uint32(j) {
		e = g
		f = o
		goto a
	}
	if base.B2i32(dq != -1)|base.B2i32(j != 12) != 0 {
		goto gY
	}
	cs = r
	ct = z
	dr = mF
	cu = 0
	cv = s
	cw = bW
	cx = q
	goto P
gZ:
	mH = j + mG
	goto g0
g1:
	mI = mH
	goto g2
f0:
	aM = 32
	goto f1
aR:
	aC = 0
	ab = q
	ac = B
	ad = r
	ae = z
	af = Z
	ag = G
	ah = j
	ai = C
	aj = mY
	aD = 1
	ak = N
	al = O
	goto j
g3:
	if ec == 0 {
		aC = hv
		ab = q
		ac = B
		ad = r
		ae = D
		af = Z
		ag = G
		ah = j
		ai = C
		aj = s
		aD = L
		ak = N
		al = O
		goto j
	}
	e = g
	f = o
	goto a
f2:
	hv = 0
	if uint32(aM) < 33 {
		goto g4
	}
	switch aM - 44 {
	case 0, 3:
		aC = hv
		ab = q
		ac = B
		ad = r
		ae = D
		af = Z
		ag = G
		ah = j
		ai = C
		aj = s
		aD = L
		ak = N
		al = O
		goto j
	default:
		goto g3
	}
g4:
	aC = hv
	ab = q
	ac = B
	ad = r
	ae = D
	af = Z
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
f3:
	hx = 0
	if q < hx {
		goto g5
	}
	if r < 0 {
		aC = hx
		ab = q
		ac = B
		ad = D
		ae = z
		af = Z
		ag = G
		ah = j
		ai = C
		aj = s
		aD = L
		ak = N
		al = O
		goto j
	}
	e = g
	f = o
	goto a
f4:
	hw = 0
	if j < hw {
		goto g6
	}
	if C < 0 {
		aC = hw
		ab = q
		ac = B
		ad = r
		ae = z
		af = Z
		ag = G
		ah = j
		ai = D
		aj = s
		aD = L
		ak = N
		al = O
		goto j
	}
	e = g
	f = o
	goto a
g6:
	aC = hw
	ab = q
	ac = B
	ad = r
	ae = z
	af = Z
	ag = G
	ah = D
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
g5:
	aC = hx
	ab = D
	ac = B
	ad = r
	ae = z
	af = Z
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
f6:
	mO = mN
	goto f7
f8:
	if !(s < 0) {
		mY = D + s
		goto aR
	}
	mY = s - D
	goto aR
f9:
	aC = bL
	ab = q
	ac = B
	ad = r
	ae = z
	af = Z
	ag = G
	ah = j
	ai = D
	aj = s
	aD = L
	ak = N
	al = O
	goto j
ga:
	if aM != 46 {
		goto g7
	}
	eg = 0
	ds = B + 1
	if uint32(c) <= uint32(ds) {
		bp = eg
		bX = eg
		goto J
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(d+ds<<1))))
	if 9 < uint32((mP-48)&65535) {
		bp = eg
		bX = eg
		goto J
	}
	hz = mP & 15 * 100
	mQ = 1
	mR = B + 2
	if uint32(c) <= uint32(mR) {
		bp = mQ
		bX = hz
		goto J
	}
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(d+mR<<1))))
	if 9 < uint32((mS-48)&65535) {
		bp = mQ
		bX = hz
		goto J
	}
	hA = mS&15*10 + hz
	mT = 2
	mU = B + 3
	if uint32(c) <= uint32(mU) {
		bp = mT
		bX = hA
		goto J
	}
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(d+mU<<1))))
	if 9 < uint32((mV-48)&65535) {
		bp = mT
		bX = hA
		goto J
	}
	bp = 3
	bX = mV&15 + hA
J:
	mW = bp + ds
	if uint32(c) <= uint32(mW) {
		goto g8
	}
	hB = dn + (bp+B)<<1
	eh = bp
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(hB))))
	if 9 < uint32((tw-48)&65535) {
		goto ha
	}
	mX = eh + 1
	if uint32(ds+mX) < uint32(c) {
		hB = hB + 2
		eh = mX
		goto g9
	}
	hC = gM - B
	hD = c
aS:
	if hC == 0 {
		e = g
		f = o
		goto a
	}
	aC = 0
	ab = q
	ac = hD
	ad = r
	ae = z
	af = Z
	ag = D
	ah = j
	ai = C
	aj = s
	aD = L
	ak = bX
	al = O
	goto j
g7:
	aC = bL
	ab = q
	ac = B
	ad = r
	ae = z
	af = Z
	ag = D
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
g8:
	hC = bp
	hD = mW
	goto aS
ha:
	hC = eh
	hD = eh + ds
	goto aS
gb:
	aC = bL
	ab = D
	ac = B
	ad = r
	ae = z
	af = Z
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
gc:
	aC = bL
	ab = q
	ac = B
	ad = D
	ae = z
	af = Z
	ag = G
	ah = j
	ai = C
	aj = s
	aD = L
	ak = N
	al = O
	goto j
fY:
	mZ = bK
	goto fZ
cd:
	if uint32(aR-13) < 19 {
		e = g
		f = o
		goto a
	}
	if uint32(aR-1) < 12 {
		goto hb
	}
	if uint32(aR) < 100 {
		goto hc
	}
	m0 = aR
hd:
	if aR < 50 {
		goto he
	}
	m1 = m0
hf:
	m2 = 1
	m3 = m1
hg:
	bw = m2
	a1 = 1
	bx = m3
	goto ce
hb:
	m2 = aR
	m3 = 2001
	goto hg
hc:
	m0 = aR + 1900
	goto hd
he:
	m1 = aR + 2000
	goto hf
cf:
	nb = bw
	nc = a1
	nd = bx
	goto co
cg:
	if base.B2i32(99 < uint32(bw))&base.B2i32(100 <= uint32(a1)) != 0 {
		e = g
		f = o
		goto a
	}
	if bx == 0 {
		goto hh
	}
	m4 = dv | base.B2i32(uint32(a1-1) < 31)
	if m4 != 0 {
		goto hi
	}
	m5 = a1
hj:
	if m4 != 0 {
		goto hk
	}
	m6 = bx
hl:
	m7 = m5
	hF = m6
hm:
	if 4294967265 <= uint32(hF-32) {
		hG = bw
		bZ = m7
		hH = hF
		goto ao
	}
	e = g
	f = o
	goto a
hh:
	m7 = 0
	hF = a1
	goto hm
hi:
	m5 = bx
	goto hj
hk:
	m6 = a1
	goto hl
ch:
	hG = bw
	bZ = bx
	hH = a1
	goto ao
ci:
	m9 = bZ + 1900
	goto cj
ck:
	hI = bZ + 2000
	goto cl
cm:
	na = 0 - hI
	goto cn
cp:
	nf = cy
	goto cq
cr:
	qF = float64(0)
	goto cs
ct:
	nh = cA
	goto cu
cv:
	qG = float64(0)
	goto cw
cx:
	nj = cz
	goto cy
cz:
	qH = float64(0)
	goto cA
cB:
	qK = base.F64_add(qI, base.F64_mul(qJ, float64(8.64e+07)))
	goto cC
cD:
	jo = qK
	goto cE
cF:
	jp = jo
	goto cG
cH:
	js = int64(-9223372036854775807 - 1)
	goto cI
n:
	if l0 == 0 {
		h3 = l0
		h = aP
		p = fi
		goto ab
	}
	goto b
eJ:
	bi = dw
	bM = i
	bN = i
	goto U
eK:
	bi = dw
	bM = i
	bN = i
	goto U
eL:
	bi = dx
	bM = i
	bN = hK
	goto U
eM:
	bi = dx
	bM = i
	bN = hK
	goto U
eN:
	hP = by
	hQ = nw
	goto au
eP:
	hP = dy - 10
	hQ = aS + dy
	goto au
av:
	es = ep
	hZ = bi
	et = 0
	h0 = er
	eu = no
	ev = bM
	ew = bN
	h1 = 1
	dA = eq
	goto ax
aw:
	dz = bi + 3
	if uint32(c) < uint32(dz) {
		goto n
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(hR+1))))
	nB = tN - 48
	if 9 < uint32(nB&255) {
		goto n
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(hR+2))))
	nC = tO - 48
	if 9 < uint32(nC&255) {
		goto n
	}
	if uint32(dz) < uint32(c) {
		goto hn
	}
	hS = dz
ho:
	nE = hS + 2
	if uint32(c) < uint32(nE) {
		goto n
	}
	nF = hS + d
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	nG = tQ - 48
	if 9 < uint32(nG&255) {
		goto n
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(nF+1))))
	nH = tR - 48
	if 9 < uint32(nH&255) {
		goto n
	}
	nI = 10
	nJ = 255
	nL = ep
	nM = nE
	nN = nA
	nO = (nC + nB*nI) & nJ
	nP = bM
	nQ = bN
	nR = eq
	nS = (nH + nG*nI) & nJ
	goto eR
eQ:
	nA = -1
	goto aw
hn:
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(dz+d))))
	if tP == 58 {
		goto hp
	}
	nD = dz
hq:
	hS = nD
	goto ho
hp:
	nD = bi + 4
	goto hq
eS:
	nU = 255
	if dA&nU|ew&nU != 0 {
		goto n
	}
	if ev <= 0 {
		goto eT
	}
	goto n
eU:
	n4 = 3
	goto eV
df:
	dB = bO
	cD = cC
	goto R
dg:
	dB = bO
	cD = cC
	goto R
s:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = a2
	Q = 1
	goto f
hr:
	a2 = 5
	goto s
hs:
	a2 = 7
	goto s
dj:
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if uh&223 != 69 {
		Q = an
		goto f
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if ui&223 != 67 {
		Q = an
		goto f
	}
	a2 = 12
	goto s
dn:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if uf&223 != 79 {
		Q = an
		goto f
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if ug&223 != 86 {
		Q = an
		goto f
	}
	a2 = 11
	goto s
do:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if ud&223 != 67 {
		Q = an
		goto f
	}
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if ue&223 != 84 {
		Q = an
		goto f
	}
	a2 = 10
	goto s
dp:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if ub&223 != 69 {
		Q = an
		goto f
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if uc&223 != 80 {
		Q = an
		goto f
	}
	a2 = 9
	goto s
ht:
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if ua&223 != 71 {
		Q = an
		goto f
	}
	a2 = 8
	goto s
hu:
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	switch t9&223 - 76 {
	case 0:
		goto hs
	default:
		Q = an
		goto f
	case 2:
		a2 = 6
		goto s
	}
di:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	switch t7&223 - 80 {
	case 0:
		goto hv
	default:
		Q = an
		goto f
	case 5:
		goto ht
	}
dm:
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if t5&223 != 65 {
		Q = an
		goto f
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	switch t6&223 - 82 {
	case 0:
		a2 = 3
		goto s
	default:
		Q = an
		goto f
	case 7:
		goto hr
	}
dk:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if t3&223 != 69 {
		Q = an
		goto f
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if t4&223 != 66 {
		Q = an
		goto f
	}
	a2 = 2
	goto s
dl:
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	n7 = t1 & 223
	if n7 == 85 {
		goto hu
	}
	if n7 != 65 {
		Q = an
		goto f
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if t2&223 != 78 {
		Q = an
		goto f
	}
	a2 = 1
	goto s
hv:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if t8&223 != 82 {
		Q = an
		goto f
	}
	a2 = 4
	goto s
dq:
	n8 = 1
	if 9 < uint32((ey-48)&255) {
		dB = ez
		cD = n8
		goto R
	}
	br = ez
	eA = n8
	goto aq
x:
	oQ = -1
	b2 = br
	b3 = oQ
	b4 = oQ
	cO = i
	goto M
dr:
	bk = ob
	goto ds
dt:
	a3 = oa
	aT = b1
	goto y
G:
	it = 1
	if bk == it {
		bm = it
		aN = b1
		goto D
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	ov = (uT - 48) & 255
	if 9 < uint32(ov) {
		bm = it
		aN = b1
		goto D
	}
	iu = b1*10 + ov
	iv = 2
	if bk == iv {
		bm = iv
		aN = iu
		goto D
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+2)))
	ow = (uU - 48) & 255
	if 9 < uint32(ow) {
		bm = iv
		aN = iu
		goto D
	}
	iw = iu*10 + ow
	ix = 3
	if bk == ix {
		bm = ix
		aN = iw
		goto D
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+3)))
	ox = (uV - 48) & 255
	if 9 < uint32(ox) {
		bm = ix
		aN = iw
		goto D
	}
	iy = iw*10 + ox
	iz = 4
	if bk == iz {
		bm = iz
		aN = iy
		goto D
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	oy = (uW - 48) & 255
	if 9 < uint32(oy) {
		bm = iz
		aN = iy
		goto D
	}
	iA = iy*10 + oy
	iB = 5
	if bk == iB {
		bm = iB
		aN = iA
		goto D
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+5)))
	oz = (uX - 48) & 255
	if 9 < uint32(oz) {
		bm = iB
		aN = iA
		goto D
	}
	bm = 6
	aN = iA*10 + oz
D:
	iC = bm + br
	if uint32(c) <= uint32(iC) {
		goto x
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(iC+d))))
	if uY != 45 {
		goto x
	}
	eD = iC + 1
	if uint32(c) <= uint32(eD) {
		goto x
	}
	oA = eD + d
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(oA))))
	eE = (uZ - 48) & 255
	if 9 < uint32(eE) {
		goto x
	}
	oB = 1
	oC = c - eD
	if uint32(oC) <= uint32(c) {
		goto hw
	}
	oD = 0
hx:
	if oD == 1 {
		eF = eE
		iD = oB
		goto aT
	}
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(oA)+1)))
	oE = (u0 - 48) & 255
	if 9 < uint32(oE) {
		eF = eE
		iD = oB
		goto aT
	}
	eF = eE*10 + oE
	iD = 2
aT:
	iE = iD + eD
	if uint32(c) <= uint32(iE) {
		goto x
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(iE+d))))
	if u1 != 45 {
		goto x
	}
	eG = iE + 1
	if uint32(c) <= uint32(eG) {
		goto x
	}
	cJ = d + eG
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	eH = (u2 - 48) & 255
	if 9 < uint32(eH) {
		goto x
	}
	oF = 1
	oG = c - eG
	if uint32(oG) <= uint32(c) {
		goto hy
	}
	cK = 0
hz:
	if cK == 1 {
		a6 = eH
		bn = oF
		goto E
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+1)))
	oH = (u3 - 48) & 255
	if 9 < uint32(oH) {
		a6 = eH
		bn = oF
		goto E
	}
	iF = eH*10 + oH
	iG = 2
	if cK == iG {
		a6 = iF
		bn = iG
		goto E
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+2)))
	oI = (u4 - 48) & 255
	if 9 < uint32(oI) {
		a6 = iF
		bn = iG
		goto E
	}
	iH = iF*10 + oI
	iI = 3
	if cK == iI {
		a6 = iH
		bn = iI
		goto E
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+3)))
	oJ = (u5 - 48) & 255
	if 9 < uint32(oJ) {
		a6 = iH
		bn = iI
		goto E
	}
	iJ = iH*10 + oJ
	iK = 4
	if cK == iK {
		a6 = iJ
		bn = iK
		goto E
	}
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+4)))
	oK = (u6 - 48) & 255
	if 9 < uint32(oK) {
		a6 = iJ
		bn = iK
		goto E
	}
	iL = iJ*10 + oK
	iM = 5
	if cK == iM {
		a6 = iL
		bn = iM
		goto E
	}
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+5)))
	oL = (u7 - 48) & 255
	if 9 < uint32(oL) {
		a6 = iL
		bn = iM
		goto E
	}
	a6 = iL*10 + oL
	bn = 6
E:
	oM = -1
	if 12 <= uint32(aN-1) {
		goto hA
	}
	cL = aN
hB:
	u8 = base.B2i32(cL < 0)
	if cL < 0 {
		goto hC
	}
	iN = cL
hD:
	if 4294967284 <= uint32(iN-13) {
		goto hE
	}
hF:
	b2 = br
	b3 = oM
	b4 = -1
	cO = i
	goto M
du:
	if uint32(c) <= uint32(cE) {
		dC = cE
		ih = 0
		goto aU
	}
	eB = cE
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(eB+d))))
	oj = base.B2i32(uint32((oi&223-91)&255) < 230)
	if uint32((oi&223-91)&255) < 230 {
		dC = eB
		ih = oj
		goto aU
	}
	ok = eB + 1
	if uint32(ok) < uint32(c) {
		eB = ok
		goto hG
	}
	dC = c
	ih = oj
aU:
	R = 0
	aE = d + cE
	if uint32(dC-cE) < 3 {
		S = R
		goto i
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(uq)+uint32(_consts[2]))))
	switch ur - 97 {
	case 0:
		goto hH
	default:
		S = R
	case 3:
		goto hI
	case 5:
		goto hJ
	case 9:
		goto hK
	case 12:
		goto hL
	case 13:
		goto hM
	case 14:
		goto hN
	case 18:
		goto hO
	}
i:
	if base.B2i32(ih == R)|base.B2i32(S == 0) != 0 {
		goto G
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(dC+d))))
	if uK != 45 {
		goto G
	}
	dD = dC + 1
	goto dv
t:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = a4
	S = 1
	goto i
hP:
	a4 = 5
	goto t
hQ:
	a4 = 7
	goto t
hI:
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uI&223 != 69 {
		S = R
		goto i
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if uJ&223 != 67 {
		S = R
		goto i
	}
	a4 = 12
	goto t
hM:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uG&223 != 79 {
		S = R
		goto i
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if uH&223 != 86 {
		S = R
		goto i
	}
	a4 = 11
	goto t
hN:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uE&223 != 67 {
		S = R
		goto i
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if uF&223 != 84 {
		S = R
		goto i
	}
	a4 = 10
	goto t
hO:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uC&223 != 69 {
		S = R
		goto i
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if uD&223 != 80 {
		S = R
		goto i
	}
	a4 = 9
	goto t
hR:
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if uB&223 != 71 {
		S = R
		goto i
	}
	a4 = 8
	goto t
hS:
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	switch uA&223 - 76 {
	case 0:
		goto hQ
	default:
		S = R
		goto i
	case 2:
		a4 = 6
		goto t
	}
hH:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	switch uy&223 - 80 {
	case 0:
		goto hT
	default:
		S = R
		goto i
	case 5:
		goto hR
	}
hL:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uw&223 != 65 {
		S = R
		goto i
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	switch ux&223 - 82 {
	case 0:
		a4 = 3
		goto t
	default:
		S = R
		goto i
	case 7:
		goto hP
	}
hJ:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uu&223 != 69 {
		S = R
		goto i
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if uv&223 != 66 {
		S = R
		goto i
	}
	a4 = 2
	goto t
hK:
	us = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	ol = us & 223
	if ol == 85 {
		goto hS
	}
	if ol != 65 {
		S = R
		goto i
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if ut&223 != 78 {
		S = R
		goto i
	}
	a4 = 1
	goto t
hT:
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if uz&223 != 82 {
		S = R
		goto i
	}
	a4 = 4
	goto t
dw:
	cH = om
	goto dx
dy:
	bl = cG
	aU = eC
	a5 = 1
	goto z
dz:
	bl = cG
	aU = eC
	a5 = 1
	goto z
dA:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(iq+d))))
	if uint32((uR-48)&255) < 10 {
		goto G
	}
	goto dB
dC:
	is = aU
	goto dD
dE:
	os = a5
	goto dF
dG:
	cI = aT
	goto dH
dI:
	ot = cI + 1900
	goto dJ
dK:
	uS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = uS
	goto dL
dM:
	ou = cI + 2000
	goto dN
hw:
	oD = oC
	goto hx
hy:
	cK = oG
	goto hz
hE:
	if cL < 0 {
		goto hU
	}
	iO = eF
hV:
	if uint32(iO-32) < 4294967265 {
		b2 = br
		b3 = oM
		b4 = -1
		cO = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = iN
	if cL < 0 {
		goto hW
	}
	cM = a6
hX:
	if uint32(cM) < 100 {
		goto hY
	}
	oN = cM
hZ:
	if uint32(cM) < 50 {
		goto h0
	}
	oO = oN
h1:
	cN = eG + bn
	eI = iO
	eJ = oO
	goto dO
hA:
	if 4294967264 < uint32(aN-32) {
		goto hF
	}
	cL = -1
	goto hB
hC:
	iN = eF
	goto hD
hU:
	iO = a6
	goto hV
hW:
	cM = aN
	goto hX
hY:
	oN = cM + 1900
	goto hZ
h0:
	oO = cM + 2000
	goto h1
dP:
	iQ = -1
	dJ = b3
	aV = oR
	dK = b4
	cW = iQ
	cX = n9
	dL = 0
	cY = iQ
	cZ = iQ
	e8 = eA
	e9 = i
	fa = i
	goto ac
h2:
	dJ = ar
	aV = as
	dK = at
	cW = au
	cX = av
	dL = aw
	cY = ax
	cZ = ay
	e8 = b5
	e9 = az
	fa = aA
	goto ac
k:
	if uint32(aq) < uint32(c) {
		oU = aq
		oV = aF
		oW = ar
		oX = as
		oY = at
		oZ = au
		o0 = bz
		H = av
		T = aG
		ao = aw
		E = ax
		o1 = ay
		o2 = b5
		U = az
		V = aA
		goto dQ
	}
	goto h2
S:
	aq = e7
	aF = bP
	ar = A
	as = u
	at = v
	au = k
	av = H
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
dU:
	if uint32(c) <= uint32(aJ) {
		e7 = aJ
		goto S
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+d))))
	if uint32((wk-48)&255) < 10 {
		goto h3
	}
	pQ = bP
h4:
	aq = aJ
	aF = pQ
	ar = A
	as = u
	at = v
	au = k
	av = H
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
ag:
	e6 = 0
	if base.B2i32(bP != 47)|base.B2i32(u < e6)|(base.B2i32(v < e6)|base.B2i32(e6 <= A)) == e6 {
		goto h5
	}
	switch aI - 47 {
	case 0:
		goto h6
	default:
	case 11:
		goto h7
	}
	pB = -1
	pC = 46
	if (base.B2i32(aI == 43)|base.B2i32(aI == 90)|base.B2i32(aI == 122))&base.B2i32(k != pB)|(base.B2i32(eN&(base.B2i32(uint32(aI-pC) < 4294967294)&base.B2i32(32 < uint32(aI))&base.B2i32(aI != 40)) == 0)|base.B2i32(aI == pC)&base.B2i32(H == pB)) != 0 {
		goto aV
	}
	if 25 < uint32(aI&223-65) {
		e = h
		f = p
		goto a
	}
	if u == -1 {
		goto aV
	}
	switch aI - 65 {
	case 0, 15:
		goto h8
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		e = h
		f = p
		goto a
	default:
	}
	pD = aI - 97
	if pD != 15 {
		goto h9
	}
	pE = 0
ia:
	if pE != 0 {
		e = h
		f = p
		goto a
	}
h8:
	if uint32(oT) <= uint32(y) {
		e = h
		f = p
		goto a
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(y+(d+oS)))))
	if wf|32 != 109 {
		e = h
		f = p
		goto a
	}
aV:
	if base.B2i32(F < 60)&T != 0 {
		goto ib
	}
	bQ = 0
	if base.B2i32(k < bQ)|base.B2i32(bQ <= E) == bQ {
		goto ic
	}
	i2 = 0
	if base.B2i32(bP != 58)|base.B2i32(E < i2)|base.B2i32(i2 <= H) == i2 {
		goto id
	}
	if u < 0 {
		goto ie
	}
	if v < 0 {
		goto ig
	}
	if 0 <= A {
		e = h
		f = p
		goto a
	}
	aq = y
	aF = bQ
	ar = F
	as = u
	at = v
	au = k
	av = H
	aG = T
	aw = base.B2i32(3 < uint32(eO))
	ax = E
	ay = w
	az = U
	aA = V
	goto k
dS:
	if T&base.B2i32(A != -1) != 0 {
		e = h
		f = p
		goto a
	}
	o3 = -1
	if (base.B2i32(A == o3)|base.B2i32(k != o3)|bz)&1 != 0 {
		goto ar
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	if 9 < uint32((u9-48)&255) {
		e = h
		f = p
		goto a
	}
	goto ar
m:
	dG = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pv = base.B2i32(dG == 10000) | bz
	if dG < 0 {
		goto ih
	}
	pz = k
	pA = dG - 10000
ii:
	cQ = A
	cR = v
	cS = pz
	dH = pv
	cT = pA
	cU = b5
	cV = u
	goto T
d7:
	we = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cQ = A
	cR = v
	cS = k
	dH = bz
	cT = w
	cU = 1
	cV = we
	goto T
ij:
	e7 = eL + 1
	goto S
dT:
	if uint32(c) <= uint32(aJ) {
		e7 = aJ
		goto S
	}
	eL = aJ
	dF = 1
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	va = int32(*(*uint8)(unsafe.Add(a, uint32(eL+d))))
	switch va - 40 {
	case 0:
		goto il
	case 1:
		goto im
	default:
		iS = dF
	}
aW:
	o4 = eL + 1
	if c != o4 {
		eL = o4
		dF = iS
		goto ik
	}
	dJ = A
	aV = u
	dK = v
	cW = k
	cX = H
	dL = ao
	cY = E
	cZ = w
	e8 = b5
	e9 = U
	fa = V
	goto ac
im:
	if dF < 2 {
		goto ij
	}
	iS = dF - 1
	goto aW
il:
	iS = dF + 1
	goto aW
dV:
	if uint32(c) <= uint32(aJ) {
		goto in
	}
	eM = aJ
	iU = iT
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eM+d))))
	iW = iV - 48
	o5 = base.B2i32(9 < uint32(iW))
	if 9 < uint32(iW) {
		y = eM
		F = iU
		aI = iV
		eN = o5
		goto aX
	}
	o6 = iW + iU*10
	o7 = eM + 1
	if c != o7 {
		eM = o7
		iU = o6
		goto io
	}
	y = c
	F = o6
	aI = iV
	eN = o5
aX:
	eO = y - cP
	if 9 < uint32(eO) {
		e = h
		f = p
		goto a
	}
	if bP == 45 {
		goto ip
	}
	if bP != 43 {
		goto ag
	}
	if (bz|base.B2i32(k != -1))&1 != 0 {
		goto aY
	}
	goto ag
in:
	y = aJ
	F = iT
	aI = bA
	eN = 0
	goto aX
aY:
	if base.B2i32(23 < F)|base.B2i32(2 < uint32(eO)) != 0 {
		goto iq
	}
	iX = F * 60
ir:
	if uint32(w-1) < 4294967294 {
		e = h
		f = p
		goto a
	}
	pb = 0
	if bP == 45 {
		goto is
	}
	pc = pb - iX
it:
	aq = y
	aF = pb
	ar = A
	as = u
	at = v
	au = k
	av = H
	aG = 1
	aw = ao
	ax = E
	ay = pc
	az = U
	aA = V
	goto k
iu:
	if (bz|base.B2i32(k != -1))&1 == 0 {
		goto ag
	}
	goto aY
ip:
	eP = 0
	if base.B2i32((base.B2i32(w != eP)|T)&1 == eP)|base.B2i32(uint32(eO) < 4)|base.B2i32(eP <= A) != 0 {
		goto iu
	}
	o8 = 1
	aq = y
	aF = eP
	ar = F
	as = u
	at = v
	au = k
	av = H
	aG = T
	aw = o8
	ax = E
	ay = w
	az = U
	aA = o8
	goto k
iq:
	o9 = 100
	pa = base.I32_div_s(F, o9)
	iX = pa*60 + (F - pa*o9)
	goto ir
is:
	pc = iX
	goto it
dW:
	eQ = aJ
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+d))))
	if 25 < uint32((vb&223-65)&255) {
		iY = eQ
		goto iw
	}
	pd = eQ + 1
	if c != pd {
		eQ = pd
		goto iv
	}
	iY = c
iw:
	if iY == cP {
		e = h
		f = p
		goto a
	}
	eR = iY
	goto dX
aZ:
	eT = 0
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(eT+n))))
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(vB)+uint32(_consts[2]))))
	vD = int32(*(*int8)(unsafe.Add(a, uint32(eT)+uint32(_consts[11]))))
	if vC != vD {
		goto a0
	}
	pi = eT + 1
	if x != pi {
		eT = pi
		goto ix
	}
	if x != 3 {
		goto a0
	}
	aO = 25359856
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = a7
	W = 1
	goto g
iy:
	a7 = 5
	goto u
iz:
	a7 = 7
	goto u
dZ:
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if vu&223 != 69 {
		W = ap
		goto g
	}
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vv&223 != 67 {
		W = ap
		goto g
	}
	a7 = 12
	goto u
d3:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if vs&223 != 79 {
		W = ap
		goto g
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vt&223 != 86 {
		W = ap
		goto g
	}
	a7 = 11
	goto u
d4:
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if vq&223 != 67 {
		W = ap
		goto g
	}
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vr&223 != 84 {
		W = ap
		goto g
	}
	a7 = 10
	goto u
d5:
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if vo&223 != 69 {
		W = ap
		goto g
	}
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vp&223 != 80 {
		W = ap
		goto g
	}
	a7 = 9
	goto u
iA:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vn&223 != 71 {
		W = ap
		goto g
	}
	a7 = 8
	goto u
iB:
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	switch vm&223 - 76 {
	case 0:
		goto iz
	default:
		W = ap
		goto g
	case 2:
		a7 = 6
		goto u
	}
dY:
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch vk&223 - 80 {
	case 0:
		goto iC
	default:
		W = ap
		goto g
	case 5:
		goto iA
	}
d2:
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if vi&223 != 65 {
		W = ap
		goto g
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	switch vj&223 - 82 {
	case 0:
		a7 = 3
		goto u
	default:
		W = ap
		goto g
	case 7:
		goto iy
	}
d0:
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if vg&223 != 69 {
		W = ap
		goto g
	}
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vh&223 != 66 {
		W = ap
		goto g
	}
	a7 = 2
	goto u
d1:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	pe = ve & 223
	if pe == 85 {
		goto iB
	}
	if pe != 65 {
		W = ap
		goto g
	}
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vf&223 != 78 {
		W = ap
		goto g
	}
	a7 = 1
	goto u
iC:
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if vl&223 != 82 {
		W = ap
		goto g
	}
	a7 = 4
	goto u
d6:
	eS = 0
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(eS+n))))
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(vw)+uint32(_consts[2]))))
	vy = int32(*(*int8)(unsafe.Add(a, uint32(eS)+uint32(_consts[12]))))
	if vx != vy {
		goto aZ
	}
	pf = eS + 1
	if x != pf {
		eS = pf
		goto iD
	}
	if x != 3 {
		goto aZ
	}
	aO = 25359864
	goto m
d8:
	vz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cQ = A
	cR = u
	cS = k
	dH = bz
	cT = w
	cU = 1
	cV = vz
	goto T
d9:
	pg = v
	goto ea
eb:
	ph = u
	goto ec
a0:
	eU = 0
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(eU+n))))
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(vE)+uint32(_consts[2]))))
	vG = int32(*(*int8)(unsafe.Add(a, uint32(eU)+uint32(_consts[13]))))
	if vF != vG {
		goto iF
	}
	pj = eU + 1
	if x != pj {
		eU = pj
		goto iE
	}
	if x == 3 {
		aO = 25359848
		goto m
	}
iF:
	eV = 0
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(eV+n))))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+uint32(_consts[2]))))
	vJ = int32(*(*int8)(unsafe.Add(a, uint32(eV)+uint32(_consts[14]))))
	if vI != vJ {
		goto iH
	}
	pk = eV + 1
	if x != pk {
		eV = pk
		goto iG
	}
	if x == 3 {
		aO = 25359840
		goto m
	}
iH:
	eW = 0
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(eW+n))))
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(vK)+uint32(_consts[2]))))
	vM = int32(*(*int8)(unsafe.Add(a, uint32(eW)+uint32(_consts[15]))))
	if vL != vM {
		goto iJ
	}
	pl = eW + 1
	if x != pl {
		eW = pl
		goto iI
	}
	if x == 3 {
		aO = 25359832
		goto m
	}
iJ:
	eX = 0
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(eX+n))))
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(vN)+uint32(_consts[2]))))
	vP = int32(*(*int8)(unsafe.Add(a, uint32(eX)+uint32(_consts[16]))))
	if vO != vP {
		goto iL
	}
	pm = eX + 1
	if x != pm {
		eX = pm
		goto iK
	}
	if x == 3 {
		aO = 25359824
		goto m
	}
iL:
	eY = 0
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+n))))
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(vQ)+uint32(_consts[2]))))
	vS = int32(*(*int8)(unsafe.Add(a, uint32(eY)+uint32(_consts[17]))))
	if vR != vS {
		goto iN
	}
	pn = eY + 1
	if x != pn {
		eY = pn
		goto iM
	}
	if x == 3 {
		aO = 25359816
		goto m
	}
iN:
	eZ = 0
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+n))))
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(vT)+uint32(_consts[2]))))
	vV = int32(*(*int8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[18]))))
	if vU != vV {
		goto iP
	}
	po = eZ + 1
	if x != po {
		eZ = po
		goto iO
	}
	if x == 3 {
		aO = 25359808
		goto m
	}
iP:
	e0 = 0
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(e0+n))))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(vW)+uint32(_consts[2]))))
	vY = int32(*(*int8)(unsafe.Add(a, uint32(e0)+uint32(_consts[19]))))
	if vX != vY {
		goto iR
	}
	pp = e0 + 1
	if x != pp {
		e0 = pp
		goto iQ
	}
	if x == 3 {
		aO = 25359800
		goto m
	}
iR:
	e1 = 0
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(e1+n))))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(vZ)+uint32(_consts[2]))))
	v1 = int32(*(*int8)(unsafe.Add(a, uint32(e1)+uint32(_consts[20]))))
	if v0 != v1 {
		goto iT
	}
	pq = e1 + 1
	if x != pq {
		e1 = pq
		goto iS
	}
	if x == 2 {
		aO = 25359792
		goto m
	}
iT:
	e2 = 0
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+n))))
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(v2)+uint32(_consts[2]))))
	v4 = int32(*(*int8)(unsafe.Add(a, uint32(e2)+uint32(_consts[21]))))
	if v3 != v4 {
		goto iV
	}
	pr = e2 + 1
	if x != pr {
		e2 = pr
		goto iU
	}
	if x == 1 {
		aO = 25359784
		goto m
	}
iV:
	e3 = 0
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+n))))
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(v5)+uint32(_consts[2]))))
	v7 = int32(*(*int8)(unsafe.Add(a, uint32(e3)+uint32(_consts[22]))))
	if v6 != v7 {
		goto iX
	}
	ps = e3 + 1
	if x != ps {
		e3 = ps
		goto iW
	}
	if x == 3 {
		aO = 25359776
		goto m
	}
iX:
	e4 = 0
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+n))))
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(v8)+uint32(_consts[2]))))
	wa = int32(*(*int8)(unsafe.Add(a, uint32(e4)+uint32(_consts[23]))))
	if v9 != wa {
		goto iZ
	}
	pt = e4 + 1
	if x != pt {
		e4 = pt
		goto iY
	}
	if x == 2 {
		aO = 25359768
		goto m
	}
iZ:
	e5 = 0
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(e5+n))))
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(wb)+uint32(_consts[2]))))
	wd = int32(*(*int8)(unsafe.Add(a, uint32(e5)+uint32(_consts[24]))))
	if wc != wd {
		e = h
		f = p
		goto a
	}
	pu = e5 + 1
	if x != pu {
		e5 = pu
		goto i0
	}
	if x != 2 {
		e = h
		f = p
		goto a
	}
	aO = 25359760
	goto m
i1:
	pw = 12
	if k != pw {
		goto i2
	}
	px = k
i3:
	if dG == -2 {
		goto i4
	}
	py = k
i5:
	pz = py
	pA = w
	goto ii
ih:
	if 12 < uint32(k) {
		e = h
		f = p
		goto a
	}
	if base.B2i32(dG != -1)|base.B2i32(k != 12) != 0 {
		goto i1
	}
	cQ = A
	cR = v
	cS = 0
	dH = pv
	cT = w
	cU = b5
	cV = u
	goto T
i2:
	px = k + pw
	goto i3
i4:
	py = px
	goto i5
a1:
	aq = y
	aF = 0
	ar = A
	as = u
	at = v
	au = k
	av = H
	aG = 1
	aw = ao
	ax = E
	ay = pP
	az = U
	aA = V
	goto k
i6:
	if eN == 0 {
		aq = y
		aF = iZ
		ar = F
		as = u
		at = v
		au = k
		av = H
		aG = T
		aw = ao
		ax = E
		ay = w
		az = U
		aA = V
		goto k
	}
	e = h
	f = p
	goto a
h5:
	iZ = 0
	if uint32(aI) < 33 {
		goto i7
	}
	switch aI - 44 {
	case 0, 3:
		aq = y
		aF = iZ
		ar = F
		as = u
		at = v
		au = k
		av = H
		aG = T
		aw = ao
		ax = E
		ay = w
		az = U
		aA = V
		goto k
	default:
		goto i6
	}
i7:
	aq = y
	aF = iZ
	ar = F
	as = u
	at = v
	au = k
	av = H
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
h6:
	i1 = 0
	if u < i1 {
		goto i8
	}
	if v < 0 {
		aq = y
		aF = i1
		ar = A
		as = u
		at = F
		au = k
		av = H
		aG = T
		aw = ao
		ax = E
		ay = w
		az = U
		aA = V
		goto k
	}
	e = h
	f = p
	goto a
h7:
	i0 = 0
	if k < i0 {
		goto i9
	}
	if E < 0 {
		aq = y
		aF = i0
		ar = A
		as = u
		at = v
		au = k
		av = H
		aG = T
		aw = ao
		ax = F
		ay = w
		az = U
		aA = V
		goto k
	}
	e = h
	f = p
	goto a
i9:
	aq = y
	aF = i0
	ar = A
	as = u
	at = v
	au = F
	av = H
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
i8:
	aq = y
	aF = i1
	ar = A
	as = F
	at = v
	au = k
	av = H
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
h9:
	pE = pD
	goto ia
ib:
	if !(w < 0) {
		pP = F + w
		goto a1
	}
	pP = w - F
	goto a1
ic:
	aq = y
	aF = bQ
	ar = A
	as = u
	at = v
	au = k
	av = H
	aG = T
	aw = ao
	ax = F
	ay = w
	az = U
	aA = V
	goto k
id:
	if aI != 46 {
		goto ja
	}
	pF = 0
	i3 = y + 1
	if uint32(c) <= uint32(i3) {
		goto jb
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(i3+d))))
	pG = (wg - 48) & 255
	if 9 < uint32(pG) {
		bB = 0
		b6 = pF
		goto K
	}
	i4 = pG * 100
	pH = 1
	pI = y + 2
	if uint32(c) <= uint32(pI) {
		bB = pH
		b6 = i4
		goto K
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(pI+d))))
	pJ = wh - 48
	if 9 < uint32(pJ&255) {
		bB = pH
		b6 = i4
		goto K
	}
	i5 = i4 + pJ*10&254
	pK = 2
	pL = y + 3
	if uint32(c) <= uint32(pL) {
		bB = pK
		b6 = i5
		goto K
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(pL+d))))
	pM = (wi - 48) & 255
	if 9 < uint32(pM) {
		bB = pK
		b6 = i5
		goto K
	}
	bB = 3
	b6 = pM + i5
K:
	pN = bB + i3
	if uint32(c) <= uint32(pN) {
		goto jc
	}
	dI = bB + 1
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(y+d+dI))))
	if 9 < uint32((wj-48)&255) {
		goto je
	}
	pO = dI + 1
	if uint32(y+pO) < uint32(c) {
		dI = pO
		goto jd
	}
	i6 = oT - y
	i7 = c
a2:
	if i6 == 0 {
		e = h
		f = p
		goto a
	}
	aq = i7
	aF = 0
	ar = A
	as = u
	at = v
	au = k
	av = F
	aG = T
	aw = ao
	ax = E
	ay = w
	az = b6
	aA = V
	goto k
ja:
	aq = y
	aF = bQ
	ar = A
	as = u
	at = v
	au = k
	av = F
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
jb:
	bB = 0
	b6 = pF
	goto K
jc:
	i6 = bB
	i7 = pN
	goto a2
je:
	i6 = dI - 1
	i7 = y + dI
	goto a2
ie:
	aq = y
	aF = bQ
	ar = A
	as = F
	at = v
	au = k
	av = H
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
ig:
	aq = y
	aF = bQ
	ar = A
	as = u
	at = F
	au = k
	av = H
	aG = T
	aw = ao
	ax = E
	ay = w
	az = U
	aA = V
	goto k
h3:
	pQ = bA
	goto h4
ed:
	if uint32(aV-13) < 19 {
		e = h
		f = p
		goto a
	}
	if uint32(aV-1) < 12 {
		goto jf
	}
	if uint32(aV) < 100 {
		goto jg
	}
	pR = aV
jh:
	if aV < 50 {
		goto ji
	}
	pS = pR
jj:
	pT = pS
	pU = 1
jk:
	bC = pT
	bD = pU
	a8 = 1
	goto ee
jf:
	pT = 2001
	pU = aV
	goto jk
jg:
	pR = aV + 1900
	goto jh
ji:
	pS = aV + 2000
	goto jj
ef:
	p3 = bD
	p4 = bC
	p5 = a8
	goto eo
eg:
	if base.B2i32(99 < uint32(bD))&base.B2i32(100 <= uint32(a8)) != 0 {
		e = h
		f = p
		goto a
	}
	if bC == 0 {
		goto jl
	}
	pV = 1
	pW = (base.B2i32(uint32(a8-pV) < 31) | dL) & pV
	if pW != 0 {
		goto jm
	}
	pX = a8
jn:
	if pW != 0 {
		goto jo
	}
	pY = bC
jp:
	pZ = pX
	i9 = pY
jq:
	if 4294967265 <= uint32(i9-32) {
		ja = bD
		b7 = pZ
		jb = i9
		goto as
	}
	e = h
	f = p
	goto a
jl:
	pZ = 0
	i9 = a8
	goto jq
jm:
	pX = bC
	goto jn
jo:
	pY = a8
	goto jp
eh:
	ja = bD
	b7 = bC
	jb = a8
	goto as
ei:
	p1 = b7 + 1900
	goto ej
ek:
	jc = b7 + 2000
	goto el
em:
	p2 = 0 - jc
	goto en
ep:
	p7 = cX
	goto eq
er:
	qL = float64(0)
	goto es
et:
	p9 = cY
	goto eu
ev:
	qM = float64(0)
	goto ew
ex:
	qb = cW
	goto ey
ez:
	qN = float64(0)
	goto eA
eB:
	qQ = base.F64_add(qO, base.F64_mul(qP, float64(8.64e+07)))
	goto eC
eD:
	jq = qQ
	goto eE
eF:
	jr = jq
	goto eG
eH:
	jt = int64(-9223372036854775807 - 1)
	goto eI
cX:
	fe = 0
	goto c4
cZ:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	bt = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+128)) = aH
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 86400
	qc = 1
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(qc)
	*(*int32)(unsafe.Add(a, uint32(aH))) = fc + 3
	qU = 0
	*(*int64)(unsafe.Add(a, uint32(bt)+132)) = qU
	w3 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(bt)+140)) = w3
	wl = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(bt)+148)) = uint16(wl)
	*(*int64)(unsafe.Add(a, uint32(bt)+152)) = qU
	m.StepsLeft = b - 1
	Fn6460(m, bt)
	a = m.M
	b = m.StepsLeft
	wm = *(*int32)(unsafe.Add(a, uint32(aH)))
	qd = wm - qc
	*(*int32)(unsafe.Add(a, uint32(aH))) = qd
	if qd == 0 {
		goto js
	}
jt:
	qe = *(*int32)(unsafe.Add(a, uint32(b8)+788))
	*(*int32)(unsafe.Add(a, uint32(b8)+788)) = bt
	if qe == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	wn = Fn6462(m, qe)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, wn)
	a = m.M
	b = m.StepsLeft
	wo = *(*int32)(unsafe.Add(a, uint32(b8)+788))
	if wo != 0 {
		goto Y
	}
ju:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jr:
	*(*int32)(unsafe.Add(a, uint32(b8)+788)) = 0
	goto ju
js:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto jt
c0:
	*(*int32)(unsafe.Add(a, uint32(aH))) = fc + 3
	fd = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	*(*int32)(unsafe.Add(a, uint32(b9)+128)) = aH
	if fd == 0 {
		goto a3
	}
	ws = *(*int32)(unsafe.Add(a, uint32(fd)))
	qh = ws - 1
	*(*int32)(unsafe.Add(a, uint32(fd))) = qh
	if qh != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
a3:
	wt = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = wt + 1
	m.StepsLeft = b - 1
	Fn6460(m, b9)
	a = m.M
	b = m.StepsLeft
	wu = *(*int32)(unsafe.Add(a, uint32(aH)))
	qi = wu
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto c3
c5:
	wx = m.G0
	ca = wx - 32
	m.G0 = ca
	qV = 1000
	qW = base.I64_div_s(bE, qV)
	ju = (bE-qW*qV)>>63 + qW
	if ju < -8640000000000 {
		goto jv
	}
	qX = ju
jw:
	if 8640000000000 < ju {
		goto jx
	}
	qY = qX
jy:
	*(*int32)(unsafe.Add(a, uint32(ca)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+24)) = 657
	w4 = *(*int64)(unsafe.Add(a, uint32(ca)+24))
	*(*int64)(unsafe.Add(a, uint32(ca)+16)) = w4
	m.StepsLeft = b - 1
	wy = Fn6465(m, fe, fe+48, qY, ca+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = ca + 32
	qu = wy
	goto dd
jv:
	qX = -8639999913600
	goto jw
jx:
	qY = 8640000000000
	goto jy
c6:
	m.StepsLeft = b - 1
	Fn6461(m, qm)
	a = m.M
	b = m.StepsLeft
	goto c7
c8:
	q1 = -8639999913600
	goto c9
da:
	q2 = 8640000000000
	goto db
aa:
	jl = jk
	goto dc
Z:
	jh = aW + 4
jz:
	q4++
	if q4&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	wD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(jh))), base.Ui32(ji), base.Ui32(jf)))
	if ji != wD {
		goto jz
	}
	jj = 0
	if base.B2i32(qo == jj)|base.B2i32(qn == jj) == jj {
		goto jA
	}
jB:
	fh = 0
	if base.B2i32(wB == fh)&base.B2i32(fh <= ji) != 0 {
		jk = fh
		goto aa
	}
	wE = base.AtomicNotify(m, jh, int32(0), int32(1))
	jk = fh
	goto aa
ap:
	if qn != 0 {
		goto jC
	}
jD:
	qs = qq << 1 & (ff << 29) >> 31 & 2147483647
	qt = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	je = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	*(*int32)(unsafe.Add(a, uint32(qt))) = je
	if je == qp+124 {
		jf = qs
		jg = fg
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(je-4))) = qt
	jf = qs
	jg = fg
	goto Z
jC:
	*(*int32)(unsafe.Add(a, uint32(fg)+80)) = aW + 16
	goto jD
jA:
	*(*int32)(unsafe.Add(a, uint32(jg)+80)) = 0
	goto jB
cJ:
	qR = math.Float64frombits(uint64(0xffffffffffffffff))
	goto cK
cS:
	qy = 0
	goto cT
cV:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto cW
cM:
	qD = 0
	goto cN
cP:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto cQ
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, Ac, d, Ad, gv, gw, gx, gy, Ae, Af, Ag, Ah, gz, Ai, gA, Aj int32
	var mZ, gB, gC, Ak, m0, dJ, gD, Al, dK, Am, An, m1, m2, m3, gE, m4 int32
	var m5, m6, Ao, I, A, J, x, gF, e, m7, T, U, V, gG, l, W int32
	var X, B, Y, K, Z, aa, C, L, D, ab, ac, ad, ae, af, ao, m8 int32
	var gH, Ap, Aq, Ar, As, gI, gJ, At, Au, m9, a5, dL, Av, cy, na, nb int32
	var dM, nc, gK, gL, nd, ne, nf, ng, Aw, nh, ni, nj, nk, gM, gN, gO int32
	var nl, Ax, nm, nn, no, gP, Ay, Az, AA, a6, gQ, AB, dN, bV, AC, AD int32
	var AE, AF, AG, cz, dO, AH, np, dP, AI, dQ, gR, cA, bz, dR, AJ, AK int32
	var gS, gT, AL, AM, dS, AN, dT, AO, dU, gU, bW, dV, AP, gV, gW, AQ int32
	var bA, AR, AS, AT, AU, AV, AW, AX, gX, AY, AZ, nq, a7, dW, A0, cB int32
	var nr, ns, dX, nt, gY, gZ, nu, nv, nw, nx, A1, ny, nz, nA, nB, g0 int32
	var g1, g2, nC, A2, nD, nE, nF, g3, A3, A4, A5, aP, nG, bB, nH, nI int32
	var aD, bX, t, A6, A7, A8, A9, Ba, g4, Bb, Bc, nJ, a8, dY, Bd, cC int32
	var nK, nL, dZ, nM, g5, g6, nN, nO, nP, nQ, Be, nR, nS, nT, nU, g7 int32
	var g8, g9, nV, Bf, nW, nX, nY, ha, Bg, Bh, Bi, a9, hb, Bj, d0, bY int32
	var Bk, Bl, Bm, Bn, Bo, cD, d1, Bp, nZ, d2, Bq, d3, hc, cE, bC, d4 int32
	var Br, Bs, hd, he, Bt, Bu, d5, Bv, d6, Bw, d7, hf, bZ, d8, Bx, hg int32
	var hh, By, bD, Bz, BA, BB, BC, BD, BE, BF, hi, BG, BH, n0, ba, d9 int32
	var BI, cF, n1, n2, ea, n3, hj, hk, n4, n5, n6, n7, BJ, n8, n9, oa int32
	var ob, hl, hm, hn, oc, BK, od, oe, of, ho, BL, BM, BN, aQ, og, cG int32
	var b0, cH, oh, eb, hp, oi, BO, oj, b1, ok, hq, ec, ol, hr, om, BP int32
	var BQ, ed, ee, cI, on, hs, BR, BS, oo, op, BT, ap, ef, oq, eg, ht int32
	var or, os, eh, bE, ei, hu, BU, hv, b2, BV, ot, BW, BX, hw, hx, BY int32
	var BZ, B0, B1, B2, B3, B4, B5, ej, hy, B6, ek, hz, ou, hA, hB, B7 int32
	var ov, ow, hC, B8, hD, hE, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, el, hF int32
	var Ch, hG, hH, Ci, hI, hJ, Cj, ox, oy, oz, Ck, oA, hK, hL, cJ, Cl int32
	var oB, Cm, Cn, Co, Cp, Cq, Cr, Cs, oC, cK, cL, hM, oD, oE, oF, Ct int32
	var Cu, Cv, Cw, Cx, Cy, em, en, hN, eo, Cz, CA, oG, hO, b3, hP, b4 int32
	var oH, hQ, CB, CC, CD, CE, CF, CG, CH, CI, CJ, oI, hR, oJ, cM, CK int32
	var CL, aE, CM, cN, oK, hS, oL, ep, oM, oN, oO, oP, hT, oQ, oR, oS int32
	var CN, oT, oU, oV, oW, oX, hU, hV, hW, oY, CO, oZ, o0, o1, hX, hY int32
	var o2, CP, CQ, o3, o4, CR, CS, eq, CT, CU, o5, o6, CV, o7, hZ, b5 int32
	var h0, b6, o8, h1, CW, CX, CY, CZ, C0, C1, C2, C3, C4, o9, h2, pa int32
	var cO, C5, C6, aF, C7, cP, pb, h3, pc, er, pd, pe, pf, pg, h4, ph int32
	var pi, pj, C8, pk, pl, pm, pn, po, h5, h6, h7, pp, C9, pq, pr, ps int32
	var h8, h9, pt, Da, Db, pu, pv, Dc, Dd, es, De, Df, pw, Dg, px, bb int32
	var b7, b8, py, ia, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, pz, ib, pA int32
	var cQ, Dq, Dr, aG, Ds, cR, pB, ic, pC, et, pD, pE, pF, pG, id, pH int32
	var pI, pJ, Dt, pK, pL, pM, pN, pO, ie, ig, ih, pP, Du, pQ, pR, pS int32
	var ii, ij, pT, Dv, Dw, pU, pV, Dx, Dy, eu, Dz, DA, DB, DC, DD, DE int32
	var DF, q, g, r, h, c, E, u, G, F, N, H, aq, ag, v, O int32
	var P, j, w, k, Q, ah, ai, aj, ak, ev, pW, pX, pY, pZ, DG, DH int32
	var DI, DJ, DK, ik, p0, il, DL, DM, DN, im, DO, DP, ew, DQ, DR, p1 int32
	var DS, cS, DT, DU, DV, DW, p2, in, n, DX, p3, DY, al, io, p4, DZ int32
	var D0, D1, D2, D3, D4, D5, D6, D7, D8, ip, p5, iq, D9, Ea, Eb, ir int32
	var Ec, Ed, ex, Ee, Ef, p6, Eg, cT, Eh, p7, Ei, is, it, p8, Ej, Ek int32
	var El, Em, En, Eo, Ep, Eq, Er, Es, iu, p9, iv, Et, Eu, Ev, iw, Ew int32
	var Ex, ey, Ey, Ez, qa, EA, cU, EB, qb, EC, ix, iy, ED, av, iz, ez int32
	var EE, qc, EF, EG, EH, EI, EJ, qd, EK, qe, qf, qg, EL, EM, qh, EN int32
	var qi, qj, iA, iB, EO, aR, EP, qk, iC, ql, qm, qn, iD, EQ, ER, qo int32
	var ES, ET, qp, EU, EV, EW, EX, qq, iE, EY, EZ, E0, qr, E1, eA, aS int32
	var eB, E2, cV, iF, E3, E4, E5, qs, E6, E7, E8, E9, Fa, iG, qt, iH int32
	var Fb, Fc, Fd, iI, Fe, Ff, eC, Fg, Fh, qu, Fi, bF, qv, Fj, Fk, Fl int32
	var eD, qw, qx, qy, qz, Fm, Fn, qA, Fo, iJ, Fp, iK, Fq, Fr, Fs, Ft int32
	var Fu, Fv, iL, qB, iM, Fw, Fx, Fy, iN, Fz, FA, eE, FB, FC, qC, FD int32
	var o, FE, cW, cX, FF, FG, qD, FH, FI, FJ, FK, FL, FM, FN, qE, FO int32
	var qF, qG, qH, FP, FQ, qI, FR, qJ, qK, iO, iP, FS, aT, FT, qL, iQ int32
	var qM, qN, qO, iR, FU, FV, qP, FW, FX, qQ, FY, FZ, F0, F1, qR, iS int32
	var F2, F3, F4, qS, b9, bG, qT, qU, qV, ar, iT, qW, qX, iU, qY, iV int32
	var qZ, eF, q0, iW, aw, cY, F5, F6, q1, F7, F8, F9, Ga, Gb, Gc, Gd int32
	var q2, Ge, q3, q4, q5, Gf, Gg, q6, Gh, q7, q8, ax, cZ, Gi, Gj, q9 int32
	var Gk, Gl, Gm, Gn, Go, Gp, Gq, ra, Gr, rb, rc, rd, Gs, Gt, re, Gu int32
	var rf, rg, Gv, Gw, Gx, Gy, Gz, rh, ri, rj, rk, iX, iY, rl, rm, rn int32
	var iZ, i0, i1, i2, i3, GA, ro, eG, rp, i4, ay, c0, GB, GC, rq, GD int32
	var GE, GF, GG, GH, GI, GJ, rr, GK, rs, rt, ru, GL, GM, rv, GN, rw int32
	var rx, az, c1, GO, GP, ry, GQ, GR, GS, GT, GU, GV, GW, rz, GX, rA int32
	var rB, rC, GY, GZ, rD, G2, rE, rF, G3, G4, G5, G6, rG, i5, i6, G7 int32
	var c2, c3, i7, G8, ca, i8, rH, G9, Ha, Hb, Hc, Hd, He, i9, rI, ja int32
	var Hf, Hg, Hh, jb, Hi, Hj, eH, Hk, Hl, rJ, Hm, c4, Hn, rK, Ho, bH int32
	var Hp, Hq, jc, rL, rM, Hr, Hs, Ht, Hu, rN, rO, rP, jd, Hv, Hw, c5 int32
	var c6, Hx, Hy, rQ, eI, rR, Hz, eJ, rS, rT, rU, je, HA, HB, rV, rW int32
	var c7, s, bI, rX, cb, HC, rY, rZ, eK, jf, HD, HE, HF, r0, jg, HG int32
	var HH, HI, r1, r2, r3, eL, jh, HJ, HK, HL, r4, r5, ji, HM, HN, HO int32
	var jj, HP, HQ, HR, r6, r7, aU, aV, r8, jk, r9, sa, eM, jl, sb, sc int32
	var sd, se, HS, sf, sg, sh, jm, si, jn, sj, HT, sk, sl, HU, sm, sn int32
	var HV, so, sp, HW, sq, sr, ss, eN, eO, eP, HX, HY, HZ, st, su, sv int32
	var sw, H0, H1, sx, sy, jo, jp, sz, jq, sA, sB, sC, sD, sE, jr, sF int32
	var js, sG, jt, ju, sH, H2, H3, H4, sI, sJ, H5, H6, sK, sL, H7, jv int32
	var sM, sN, H8, sO, sP, jw, jx, sQ, jy, sR, sS, sT, sU, sV, jz, sW int32
	var jA, sX, jB, jC, sY, H9, cc, at, cd, Ia, Ib, Ic, eQ, Id, Ie, If int32
	var Ig, sZ, Ih, Ii, eR, jD, Ij, s0, Ik, c8, am, s1, s2, Il, s3, Im int32
	var bc, c9, In, Io, Ip, s4, Iq, Ir, Is, It, Iu, Iv, Iw, jE, s5, R int32
	var jF, Ix, jG, s6, jH, Iy, jI, s7, Iz, IA, IB, IC, s8, s9, ID, IE int32
	var IF, IG, ta, jJ, IH, II, eS, IJ, IK, tb, tc, jK, IL, IM, td, IN int32
	var te, jL, tf, IO, IP, IQ, jM, tg, jN, IR, IS, IT, jO, IU, IV, eT int32
	var IW, IX, th, IY, IZ, eU, I0, I1, I2, I3, jP, jQ, I4, I5, I6, I7 int32
	var I8, I9, Ja, Jb, jR, ti, tj, tk, tl, Jc, Jd, Je, Jf, Jg, Jh, jS int32
	var tm, jT, Ji, Jj, Jk, jU, Jl, Jm, eV, Jn, Jo, tn, Jp, da, Jq, Jr int32
	var Js, Jt, to, Ju, tp, aH, eW, Jv, tq, Jw, Jx, Jy, Jz, JA, tr, JB int32
	var ts, tt, tu, JC, JD, tv, JE, tw, tx, jV, jW, JF, aW, JG, ty, jX int32
	var tz, tA, tB, jY, JH, JI, tC, JJ, JK, tD, JL, JM, JN, JO, tE, jZ int32
	var JP, JQ, JR, tF, JS, JT, JU, JV, ce, j0, tG, JW, JX, JY, JZ, J0 int32
	var J1, j1, tH, j2, J2, J3, J4, j3, J5, J6, eX, J7, J8, tI, J9, db int32
	var Ka, Kb, tJ, Kc, Kd, tK, Ke, Kf, Kg, tL, j4, Kh, Ki, tM, as, j5 int32
	var tN, Kj, tO, aI, eY, Kk, tP, Kl, Km, Kn, Ko, Kp, tQ, Kq, tR, tS int32
	var tT, Kr, Ks, tU, Kt, tV, tW, j6, j7, Ku, aX, Kv, tX, j8, tY, tZ int32
	var t0, j9, Kw, Kx, t1, Ky, Kz, t2, KA, KB, KC, KD, t3, ka, KE, KF int32
	var KG, t4, KH, KI, KJ, KK, t5, KL, KM, KN, KO, KP, KQ, KR, eZ, kb int32
	var kc, y, KS, KT, KU, KV, t6, kd, KW, KX, e0, KY, KZ, t7, t8, ke int32
	var K0, K1, t9, K2, ua, kf, ub, K3, K4, K5, kg, uc, kh, K6, K7, K8 int32
	var ki, K9, La, e1, Lb, Lc, ud, Ld, Le, e2, Lf, Lg, Lh, Li, kj, kk int32
	var ue, Lj, bJ, uf, Lk, Ll, Lm, Ln, Lo, Lp, Lq, e3, dc, ug, uh, Lr int32
	var Ls, Lt, Lu, Lv, ui, Lw, Lx, Ly, Lz, LA, LB, LC, e4, e5, kl, e6 int32
	var km, LD, kn, uj, ko, LE, kp, LF, e7, cf, LG, LH, LI, LJ, LK, dd int32
	var e8, LL, uk, e9, LM, fa, kq, de, bK, fb, LN, LO, kr, ks, LP, LQ int32
	var fc, LR, fd, LS, fe, kt, cg, ff, LT, ku, kv, LU, bL, LV, LW, kw int32
	var LX, kx, LY, LZ, ul, bd, fg, L0, df, um, un, fh, uo, ky, kz, up int32
	var uq, ur, us, L1, ut, uu, uv, uw, kA, kB, kC, ux, L2, uy, uz, uA int32
	var kD, L3, L4, L5, be, L6, L7, L8, L9, Ma, Mb, kE, Mc, Md, uB, bf int32
	var fi, Me, dg, uC, uD, fj, uE, kF, kG, uF, uG, uH, uI, Mf, uJ, uK int32
	var uL, uM, kH, kI, kJ, uN, Mg, uO, uP, uQ, kK, Mh, Mi, Mj, aY, uR int32
	var kL, kM, Mk, Ml, fk, fl, uS, uT, Mm, bg, bh, fm, uU, kN, Mn, Mo int32
	var Mp, Mq, Mr, Ms, Mt, Mu, Mv, uV, kO, uW, dh, Mw, Mx, aJ, My, di int32
	var uX, kP, uY, fn, uZ, u0, u1, u2, kQ, u3, u4, u5, Mz, u6, u7, u8 int32
	var u9, va, kR, kS, kT, vb, MA, vc, vd, ve, kU, kV, vf, MB, MC, vg int32
	var vh, MD, ME, fo, MF, MG, MH, kW, MI, kX, MJ, MK, ML, MM, MN, vi int32
	var MO, vj, kY, vk, MP, MQ, vl, vm, aZ, fp, MR, MS, MT, vn, kZ, MU int32
	var vo, aK, vp, vq, vr, vs, vt, vu, vv, vw, k0, MV, vx, MW, k1, MX int32
	var vy, vz, MY, MZ, M0, M1, vA, vB, vC, M2, k2, vD, fq, M3, M4, vE int32
	var vF, fr, vG, vH, vI, M5, vJ, dj, dk, M6, M7, M8, vK, M9, Na, Nb int32
	var Nc, vL, vM, vN, Nd, vO, Ne, Nf, Ng, Nh, Ni, Nj, vP, Nk, Nl, Nm int32
	var Nn, fs, No, Np, ft, vQ, fu, Nq, Nr, vR, vS, vT, Ns, Nt, Nu, Nv int32
	var Nw, fv, Nx, k3, Ny, vU, bi, bj, a0, bk, p, bl, a1, bm, a2, Nz int32
	var vV, NA, bn, k4, vW, f, vX, k5, k6, fw, k7, bo, vY, vZ, k8, k9 int32
	var NB, NC, fx, dl, ND, dm, dn, v0, NE, S, NF, NG, NH, NI, v1, la int32
	var NJ, NK, NL, bp, NM, NN, NO, NP, v2, lb, NQ, v3, lc, v4, NR, NS int32
	var NT, ld, NU, NV, v5, bq, fy, NW, do, v6, v7, fz, v8, le, lf, v9 int32
	var wa, wb, wc, NX, wd, we, wf, wg, lg, lh, li, wh, NY, wi, wj, wk int32
	var lj, NZ, N0, N1, br, lk, N2, fA, ch, N3, N4, N5, N6, N7, dp, fB int32
	var N8, wl, fC, N9, fD, ll, dq, bM, fE, Oa, Ob, lm, ln, Oc, Od, fF int32
	var Oe, fG, Of, fH, lo, ci, fI, Og, lp, lq, Oh, bN, Oi, Oj, Ok, Ol int32
	var Om, On, Oo, lr, Op, Oq, wm, bs, fJ, Or, dr, wn, wo, fK, wp, ls int32
	var lt, wq, wr, ws, wt, Os, wu, wv, ww, wx, lu, lv, lw, wy, Ot, wz int32
	var wA, wB, lx, Ou, Ov, Ow, a3, wC, fL, Ox, Oy, ly, wD, lz, Oz, OA int32
	var OB, OC, lA, OD, lB, OE, OF, wE, bt, fM, OG, ds, wF, wG, fN, wH int32
	var lC, lD, wI, wJ, wK, wL, OH, wM, wN, wO, wP, lE, lF, lG, wQ, OI int32
	var wR, wS, wT, lH, OJ, OK, OL, bu, lI, OM, fO, cj, ON, OO, OP, OQ int32
	var OR, dt, fP, OS, wU, fQ, OT, fR, lJ, du, bO, fS, OU, OV, lK, lL int32
	var OW, OX, fT, OY, fU, OZ, fV, lM, ck, fW, O0, lN, lO, O1, bP, O2 int32
	var O3, O4, O5, O6, O7, O8, lP, O9, Pa, wV, bv, fX, Pb, dv, wW, wX int32
	var fY, wY, lQ, lR, wZ, w0, w1, w2, Pc, w3, w4, w5, w6, lS, lT, lU int32
	var w7, Pd, w8, w9, xa, lV, Pe, Pf, Pg, a4, xb, bQ, fZ, f0, xc, xd int32
	var dw, xe, dx, lW, xf, Ph, dy, xg, Pi, Pj, xh, xi, lX, xj, xk, Pk int32
	var f1, Pl, xl, Pm, Pn, xm, xn, xo, Po, Pp, Pq, xp, f2, Pr, Ps, xq int32
	var lY, xr, dz, Pt, xs, z, lZ, Pu, bw, xt, Pv, dA, Pw, xu, an, f3 int32
	var f4, l5, xv, bR, f5, xw, xx, xy, Px, Py, f6, l6, xz, l7, xA, dB int32
	var Pz, PA, aL, PB, dC, xB, l8, xC, f7, xD, xE, xF, xG, l9, xH, xI int32
	var xJ, PC, xK, xL, xM, xN, xO, ma, mb, mc, xP, PD, xQ, xR, xS, md int32
	var me, xT, PE, PF, xU, xV, PG, PH, f8, PI, cl, cm, xW, PJ, xX, f9 int32
	var xY, PK, mf, xZ, PL, x0, x1, x2, PM, mg, x3, PN, x4, x5, PO, PP int32
	var PQ, PR, PS, x6, x7, PT, bx, cn, co, x8, mh, PU, PV, PW, PX, PY int32
	var PZ, P0, P1, P2, x9, mi, ya, dD, P3, P4, aM, P5, dE, yb, mj, yc int32
	var ga, yd, ye, yf, yg, mk, yh, yi, yj, P6, yk, yl, ym, yn, yo, ml int32
	var mm, mn, yp, P7, yq, yr, ys, mo, mp, yt, P8, P9, yu, yv, Qa, Qb int32
	var gb, Qc, Qd, yw, mq, yx, yy, mr, gc, gd, ge, ms, gf, yz, Qe, yA int32
	var Qf, yB, gg, mt, yC, mu, yD, dF, Qg, Qh, aN, Qi, dG, yE, mv, yF int32
	var gh, yG, yH, yI, yJ, mw, yK, yL, yM, Qj, yN, yO, yP, yQ, yR, mx int32
	var my, mz, yS, Qk, yT, yU, yV, mA, mB, yW, Ql, Qm, yX, yY, Qn, Qo int32
	var gi, Qp, cp, cq, yZ, Qq, y0, gj, y1, Qr, mC, y2, Qs, y3, y4, y5 int32
	var Qt, mD, y6, Qu, y7, y8, Qv, Qw, Qx, Qy, Qz, mE, y9, za, zb, QA int32
	var by, cr, cs, zc, mF, QB, QC, QD, QE, QF, QG, QH, QI, QJ, zd, mG int32
	var ze, dH, QK, QL, aO, QM, dI, zf, mH, zg, gk, zh, zi, zj, zk, mI int32
	var zl, zm, zn, QN, zo, zp, zq, zr, zs, mJ, mK, mL, zt, QO, zu, zv int32
	var zw, mM, mN, zx, QP, QQ, zy, zz, QR, QS, gl, QT, QU, QV, zA, mO int32
	var mP, mQ, ct, QW, zB, mR, QX, zC, gm, zD, mS, cu, cv, zE, QY, zF int32
	var gn, zG, QZ, mT, zH, Q0, zI, zJ, zK, Q1, mU, zL, Q2, zM, zN, Q3 int32
	var Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, mV, mW, mX, i, aA, aB, aC int32
	var Rd, Re, zO, Rf, Rg, Rh, Ri, Rj, Rk, Rl, gp, zP, gq, Rm, Rn, zQ int32
	var zR, Ro, gr, Rp int32
	var bS, cw, bT, zS, zT, zU, Rq, Rr, mY, Rs, gs, Rt, Ru, gt, zV, zW int64
	var zX, Rv, zY, zZ, z0, z1, z2, Rw, Rx, Ry, Rz, z3, z4, z5, z6, z7 int64
	var z8, z9, Aa, Ab, RA, RB, RC, RD, RE, bU, cx, gu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AH, AL, AM, AP, Bp, Bt, Bu, Bx, CT, De, Dz, EY, F2, HC, JP, KE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LD, LL, LP, LQ, LT, MF, N8, Oc, Od, Og, Oy, OS, OW, OX, O0, PI
	_, _, _ = Qc, Qp, QT
	au = 0
	bS = 0
	Ac = m.G0
	d = Ac - 2656
	m.G0 = d
	Ad = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 496
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = 77309411328
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = 25487744
	gv = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = gv
	gw = d + 520
	*(*int32)(unsafe.Add(a, uint32(d)+508)) = gw
	gx = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = gx
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = Ad
	gy = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = gy
	*(*int32)(unsafe.Add(a, uint32(d)+488)) = au
	Ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 480
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = Ae
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	Ag = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = d + 212
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = bS
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = au
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = au
	Ah = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+220)) = uint8(Ah)
	gz = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = gz
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 25432296
	Ai = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = Ai
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Ag
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = base.B2i32(Af == au)
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = bS
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = bS
	gA = d + 272
	Aj = m.G0
	mZ = Aj - 16
	m.G0 = mZ
	*(*int64)(unsafe.Add(a, uint32(gA))) = bS
	*(*int32)(unsafe.Add(a, uint32(gA)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(gA)+8)) = bS
	m.G0 = mZ + 16
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+316)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+308)) = cw
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = gB
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = gB
	gC = d + 368
	Ak = m.G0
	m0 = Ak - 16
	m.G0 = m0
	*(*int64)(unsafe.Add(a, uint32(gC))) = cw
	*(*int32)(unsafe.Add(a, uint32(gC)+32)) = gB
	*(*int64)(unsafe.Add(a, uint32(gC)+8)) = cw
	m.G0 = m0 + 16
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+412)) = bT
	*(*int64)(unsafe.Add(a, uint32(d)+404)) = bT
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+476)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = bT
	*(*int64)(unsafe.Add(a, uint32(d)+448)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = dJ
	m.StepsLeft = b - 1
	Fn4940(m, d+208, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6591(m, d+88)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gv
	gD = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gD
	Al = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 16
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25487544
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bT
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gx
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Al
	dK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dK != 0 {
		goto b7
	}
	gE = dJ
b8:
	zS = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = zS
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = zS
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = m4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gE
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if m5 == m4 {
		bi = l0
		bj = l1
		a0 = l2
		bk = l3
		p = d
		bl = gy
		a1 = gw
		bm = gz
		a2 = gD
		goto m
	}
	m6 = 24
	Ao = m.G1
	I = l0
	A = l1
	J = l2
	x = l3
	gF = m5
	e = d
	m7 = au
	T = gx
	U = d + 1556
	V = l1 + m6
	gG = base.B2i32(gE == 0)
	l = d + 132
	W = d + 1592
	X = l1 + 16
	B = Ao + 172
	Y = gv
	K = gy
	Z = d + 32
	aa = d + 1644
	C = gw
	L = gz
	D = gD
	ab = d + m6
	ac = d + 504
	ad = d + 1548
	ae = d + 1620
	af = d + 1628
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+124))
	m8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if base.B2i32(gF != 2)|base.B2i32(m8 != 1) == 0 {
		goto ca
	}
	switch gF - 1 {
	case 0:
		goto U
	case 1:
		goto cb
	default:
	}
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Am = *(*int32)(unsafe.Add(a, uint32(dK)))
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	m1 = *(*int32)(unsafe.Add(a, uint32(An)))
	if m1 == 25515592 {
		goto cc
	}
	m2 = 0
cd:
	if m1 == 25515568 {
		goto ce
	}
	m3 = m2
cf:
	gE = m3
	goto b8
cc:
	m2 = dK
	goto cd
ce:
	m3 = dK
	goto cf
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
n:
	zR = 0
	Ro = m.G0
	gr = Ro - 16
	m.G0 = gr
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = zR
	*(*int32)(unsafe.Add(a, uint32(gr))) = zR
	m.StepsLeft = b - 1
	Rp = Fn10873(m, 8584077, gr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = Rp
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599721
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25487544
	Rd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Re = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(Rd))) = Re
	zO = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if aC != zO {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = 25432296
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+476)))
	if 3 <= uint32(Rf) {
		goto a
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(i)+216))
	Rh = *(*int32)(unsafe.Add(a, uint32(i)+212))
	*(*int32)(unsafe.Add(a, uint32(Rg))) = Rh
	Ri = *(*int32)(unsafe.Add(a, uint32(i)+480))
	Rj = *(*int32)(unsafe.Add(a, uint32(i)+484))
	*(*int32)(unsafe.Add(a, uint32(Ri))) = Rj
	*(*int32)(unsafe.Add(a, uint32(i)+492)) = 25487744
	Rk = *(*int32)(unsafe.Add(a, uint32(i)+496))
	Rl = *(*int32)(unsafe.Add(a, uint32(i)+500))
	*(*int32)(unsafe.Add(a, uint32(Rk))) = Rl
	gp = *(*int32)(unsafe.Add(a, uint32(i)+508))
	zP = *(*int32)(unsafe.Add(a, uint32(i)+512))
	if zP == 0 {
		goto ci
	}
	gq = gp
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(gq+44))))
	if Rm != 0 {
		goto ck
	}
cl:
	zQ = gq + 56
	if uint32(zQ) < uint32(gp+zP*56) {
		gq = zQ
		goto cj
	}
ci:
	if gp != aB {
		goto cm
	}
cn:
	m.G0 = i + 2656
	m.StepsLeft = b
	return aA
av:
	i = mV
	aA = 1
	aB = mW
	aC = mX
	goto j
m:
	Nz = *(*int32)(unsafe.Add(a, uint32(p)+488))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Nz
	vV = *(*int32)(unsafe.Add(a, uint32(p)+512))
	if vV == 0 {
		mV = p
		mW = a1
		mX = a2
		goto av
	}
	NA = bi
	bn = bj
	k4 = a0
	vW = bk
	f = p
	vX = vV
	k5 = p + 1856
	k6 = p + 1760
	fw = p + 1624
	k7 = p + 1968
	bo = p + 1660
	vY = p + 1932
	vZ = p + 1836
	k8 = p + 1896
	k9 = p + 1800
	NB = p + 1740
	NC = p + 1736
	fx = bl
	dl = a1
	ND = bm
	dm = a2
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = vX - 1
	v0 = *(*int32)(unsafe.Add(a, uint32(f)+512))
	if uint32(dn) < uint32(v0) {
		goto cp
	}
	Pk = m.G0
	f1 = Pk - 16
	m.G0 = f1
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = v0
	*(*int32)(unsafe.Add(a, uint32(f1))) = dn
	m.StepsLeft = b - 1
	Pl = Fn10873(m, 8584077, f1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = Pl
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	bi = q
	bj = g
	a0 = r
	bk = h
	p = c
	bl = v
	a1 = j
	bm = w
	a2 = k
	goto m
L:
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	if A6 != 0 {
		goto M
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	switch A7 {
	case 0:
		goto M
	case 1:
		goto bb
	case 2:
		goto cr
	default:
		goto b
	}
bc:
	nI = 0
	aD = nI
	bX = 1
	t = nI
	goto L
U:
	AR = *(*int32)(unsafe.Add(a, uint32(e)+100))
	switch AR - 1 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
		goto b
	}
cu:
	gQ = 0
	AB = m.G0
	dN = AB - 32
	m.G0 = dN
	bV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	AC = *(*int32)(unsafe.Add(a, uint32(bV)+292))
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(AC)+12)))
	if AD != 1 {
		bA = gQ
		goto A
	}
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	if AE&1 != 0 {
		bA = gQ
		goto A
	}
	AF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	AG = *(*int32)(unsafe.Add(a, uint32(bV)+320))
	if uint32(AF) < uint32(AG) {
		bA = gQ
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dO = 1
	AH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bV)+280)), base.Ui32(dO)))
	np = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)+276))))
	dP = *(*int32)(unsafe.Add(a, uint32(np)+4))
	if dP != 0 {
		goto cv
	}
cw:
	AL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bV)+280)), base.Ui32(int32(1))))
	bA = dO
A:
	m.G0 = dN + 32
	if bA == 0 {
		goto bc
	}
	goto U
aw:
	if gI == 1 {
		goto U
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+132))
	At = *(*int32)(unsafe.Add(a, uint32(e)+428))
	Au = *(*int32)(unsafe.Add(a, uint32(e)+424))
	m9 = At - Au
	a5 = 0
	dL = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if dL == a5 {
		a6 = a5
		goto o
	}
	Av = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if Av == 0 {
		a6 = a5
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	na = -2
	nb = gJ * -480352335
	if uint32(nb) <= 1 {
		goto cx
	}
	dM = nb & na
cy:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+8)))
	gK = int32(uint32(dM) >> (uint(nc) % 32))
	gL = *(*int32)(unsafe.Add(a, uint32(cy+gK<<2)))
	if gL == 0 {
		a6 = a5
		goto o
	}
	nd = 32 - nc
	if cy != 0 {
		goto cz
	}
	ne = 0
cA:
	nf = cy + ne<<2
	if dM == gL&-2 {
		goto cB
	}
cC:
	nh = -1
	ni = int32(int64(nh<<(uint(nd)%32)) ^ int64(nh))
	nj = ni & (gK + 1)
	nk = *(*int32)(unsafe.Add(a, uint32(cy+nj<<2)))
	if nk == 0 {
		a6 = a5
		goto o
	}
	gM = 2
	gN = nk
	gO = nj
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == gN&-2 {
		goto cE
	}
cF:
	nm = (gM + gO) & ni
	nn = *(*int32)(unsafe.Add(a, uint32(cy+nm<<2)))
	if nn != 0 {
		gM = gM + 1
		gN = nn
		gO = nm
		goto cD
	}
	a6 = a5
o:
	if a6 != 0 {
		goto U
	}
	goto bc
ca:
	gH = *(*int32)(unsafe.Add(a, uint32(e)+136))
	switch gH {
	case 0, 7:
		goto cG
	case 1:
	default:
		gI = gH
		goto aw
	}
cH:
	Ar = *(*int32)(unsafe.Add(a, uint32(e)+132))
	aD = 1
	bX = 0
	t = Ar
	goto L
cG:
	Ap = *(*int32)(unsafe.Add(a, uint32(e)+428))
	Aq = *(*int32)(unsafe.Add(a, uint32(e)+424))
	if Ap != Aq {
		gI = gH
		goto aw
	}
	goto cH
cb:
	if m8 != 1 {
		goto cu
	}
	As = *(*int32)(unsafe.Add(a, uint32(e)+136))
	gI = As
	goto aw
cx:
	dM = na
	goto cy
cz:
	ne = int32(1) << (uint(nd) % 32)
	goto cA
bd:
	if uint32(no) < 2 {
		a6 = a5
		goto o
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	if uint32(Ay) <= uint32(m9) {
		a6 = a5
		goto o
	}
	Az = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	AA = *(*int32)(unsafe.Add(a, uint32(Az+m9<<2)))
	a6 = AA
	goto o
cB:
	ng = nf + gK*20
	Aw = *(*int32)(unsafe.Add(a, uint32(ng)))
	if Aw == gJ {
		no = gL
		gP = ng
		goto bd
	}
	goto cC
cE:
	nl = nf + gO*20
	Ax = *(*int32)(unsafe.Add(a, uint32(nl)))
	if Ax == gJ {
		no = gN
		gP = nl
		goto bd
	}
	goto cF
cI:
	m.StepsLeft = b - 1
	Fn10874(m, bW, dS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m.StepsLeft = b - 1
	Fn10874(m, cA, dP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	AM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bV)+280)), base.Ui32(int32(1))))
	dS = *(*int32)(unsafe.Add(a, uint32(bz)+132))
	if dS == 0 {
		bA = dO
		goto A
	}
	AN = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	dT = cz - AN
	AO = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	dU = 0
	gU = dS
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(uint32(gU-dU)>>1) + dU
	if uint32(dS) <= uint32(bW) {
		goto cI
	}
	dV = *(*int32)(unsafe.Add(a, uint32(AO+bW<<2)))
	if dV != dT {
		goto cM
	}
	m.StepsLeft = b - 1
	Fn7090(m, dN+12, bz+104, bW, bz+84)
	a = m.M
	b = m.StepsLeft
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+20)))
	bA = base.B2i32(AQ != 7)
	goto A
cv:
	AI = *(*int32)(unsafe.Add(a, uint32(np)))
	dQ = 0
	gR = dP
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(uint32(gR-dQ)>>1) + dQ
	if uint32(dP) <= uint32(cA) {
		goto cJ
	}
	bz = *(*int32)(unsafe.Add(a, uint32(AI+cA<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	AJ = base.B2i32(uint32(cz) < uint32(dR))
	if AJ == 0 {
		goto cO
	}
cP:
	if uint32(cz) < uint32(dR) {
		goto cQ
	}
	gS = gR
cR:
	if uint32(cz) < uint32(dR) {
		goto cS
	}
	gT = cA + 1
cT:
	if gS != gT {
		dQ = gT
		gR = gS
		goto cN
	}
	goto cw
cO:
	AK = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	if uint32(cz) < uint32(dR+AK) {
		goto cK
	}
	goto cP
cQ:
	gS = cA
	goto cR
cS:
	gT = dQ
	goto cT
cM:
	AP = base.B2i32(uint32(dT) < uint32(dV))
	if uint32(dT) < uint32(dV) {
		goto cU
	}
	gV = gU
cV:
	if uint32(dT) < uint32(dV) {
		goto cW
	}
	gW = bW + 1
cX:
	if gV != gW {
		dU = gW
		gU = gV
		goto cL
	}
	bA = dO
	goto A
cU:
	gV = bW
	goto cV
cW:
	gW = dU
	goto cX
cY:
	nH = 0
	aD = nH
	bX = nH
	t = bB & -4
	goto L
cZ:
	aD = 2
	bX = 0
	t = bB & -4
	goto L
c0:
	aD = 3
	bX = 0
	t = bB & -4
	goto L
W:
	switch bB&3 - 1 {
	case 0:
		goto au
	case 1:
		goto cZ
	case 2:
		goto c0
	default:
		goto cY
	}
c1:
	AX = *(*int32)(unsafe.Add(a, uint32(e)+124))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+132))
	AY = *(*int32)(unsafe.Add(a, uint32(e)+428))
	AZ = *(*int32)(unsafe.Add(a, uint32(e)+424))
	nq = AY - AZ
	a7 = 0
	dW = *(*int32)(unsafe.Add(a, uint32(AX)+48))
	if dW == a7 {
		aP = a7
		goto p
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	if A0 == 0 {
		aP = a7
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	nr = -2
	ns = gX * -480352335
	if uint32(ns) <= 1 {
		goto c2
	}
	dX = ns & nr
c3:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+8)))
	gY = int32(uint32(dX) >> (uint(nt) % 32))
	gZ = *(*int32)(unsafe.Add(a, uint32(cB+gY<<2)))
	if gZ == 0 {
		aP = a7
		goto p
	}
	nu = 32 - nt
	if cB != 0 {
		goto c4
	}
	nv = 0
c5:
	nw = cB + nv<<2
	if dX == gZ&-2 {
		goto c6
	}
c7:
	ny = -1
	nz = int32(int64(ny<<(uint(nu)%32)) ^ int64(ny))
	nA = nz & (gY + 1)
	nB = *(*int32)(unsafe.Add(a, uint32(cB+nA<<2)))
	if nB == 0 {
		aP = a7
		goto p
	}
	g0 = 2
	g1 = nB
	g2 = nA
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dX == g1&-2 {
		goto c9
	}
da:
	nD = (g0 + g2) & nz
	nE = *(*int32)(unsafe.Add(a, uint32(cB+nD<<2)))
	if nE != 0 {
		g0 = g0 + 1
		g1 = nE
		g2 = nD
		goto c8
	}
	aP = a7
p:
	if aP != 0 {
		goto db
	}
	nG = 0
dc:
	bB = nG
	goto W
cs:
	AW = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bB = AW
	goto W
ct:
	AS = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if AS != 1 {
		AV = *(*int32)(unsafe.Add(a, uint32(e)+168))
		bB = AV - 32 | 3
		goto W
	}
	AT = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if AT != 1 {
		goto c1
	}
	AU = *(*int32)(unsafe.Add(a, uint32(e)+132))
	bB = AU - 48 | 1
	goto W
c2:
	dX = nr
	goto c3
c4:
	nv = int32(1) << (uint(nu) % 32)
	goto c5
be:
	if uint32(nF) < 2 {
		aP = a7
		goto p
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	if uint32(A3) <= uint32(nq) {
		aP = a7
		goto p
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4+nq<<2)))
	aP = A5
	goto p
c6:
	nx = nw + gY*20
	A1 = *(*int32)(unsafe.Add(a, uint32(nx)))
	if A1 == gX {
		nF = gZ
		g3 = nx
		goto be
	}
	goto c7
c9:
	nC = nw + g2*20
	A2 = *(*int32)(unsafe.Add(a, uint32(nC)))
	if A2 == gX {
		nF = g1
		g3 = nC
		goto be
	}
	goto da
db:
	nG = aP | 2
	goto dc
M:
	if bX != 0 {
		q = I
		g = A
		r = J
		h = x
		c = e
		E = T
		u = U
		G = V
		F = l
		N = W
		H = X
		aq = B
		ag = Y
		v = K
		O = Z
		P = aa
		j = C
		w = L
		k = D
		Q = ab
		ah = ac
		ai = ad
		aj = ae
		ak = af
		goto c
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	switch aD - 1 {
	case 0, 2:
		goto dd
	case 1:
		goto de
	default:
	}
	if hs != 0 {
		q = I
		g = A
		r = J
		h = x
		c = e
		E = T
		u = U
		G = V
		F = l
		N = W
		H = X
		aq = B
		ag = Y
		v = K
		O = Z
		P = aa
		j = C
		w = L
		k = D
		Q = ab
		ah = ac
		ai = ad
		aj = ae
		ak = af
		goto c
	}
	BR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(BR)+40)))
	if BS&1 == 0 {
		goto bf
	}
	oo = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if oo == 0 {
		goto bf
	}
	op = *(*int32)(unsafe.Add(a, uint32(e)+64))
	BT = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if op == BT {
		goto df
	}
	oB = op
dg:
	Cm = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(Cm+oB<<2))) = oo
	Cn = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Cn + 1
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	if Co != 0 {
		q = I
		g = A
		r = J
		h = x
		c = e
		E = T
		u = U
		G = V
		F = l
		N = W
		H = X
		aq = B
		ag = Y
		v = K
		O = Z
		P = aa
		j = C
		w = L
		k = D
		Q = ab
		ah = ac
		ai = ad
		aj = ae
		ak = af
		goto c
	}
bf:
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Cp&2 != 0 {
		goto X
	}
	q = I
	g = A
	r = J
	h = x
	c = e
	E = T
	u = U
	G = V
	F = l
	N = W
	H = X
	aq = B
	ag = Y
	v = K
	O = Z
	P = aa
	j = C
	w = L
	k = D
	Q = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
c:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+100))
	pW = 2
	pX = base.B2i32(ev != pW)
	pY = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if base.B2i32(pX == pY)&base.B2i32(pZ == pW) == pY {
		goto dh
	}
	DW = *(*int32)(unsafe.Add(a, uint32(c)+172))
	p2 = DW + 12
di:
	in = *(*int32)(unsafe.Add(a, uint32(g)+88))
	n = *(*int32)(unsafe.Add(a, uint32(p2)))
	DX = *(*int32)(unsafe.Add(a, uint32(n)+792))
	p3 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+792)) = DX + p3
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = n
	DY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = DY
	if uint32(ev-p3) < 2 {
		goto dj
	}
	goto b
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+64))
	oh = cH << 2
	eb = b0 + oh
	if cH == 0 {
		b1 = b0
		goto bg
	}
	hp = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = hp + b0
	BO = *(*int32)(unsafe.Add(a, uint32(oi)))
	if BO == cG {
		b1 = oi
		goto bg
	}
	oj = hp + 4
	if oh != oj {
		hp = oj
		goto dk
	}
	ed = eb
	ee = b0
	cI = cH
ax:
	on = 2
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cI - (ee+cI<<(uint(on)%32)-ed)>>(uint(on)%32)
	goto M
dl:
	BF = *(*int32)(unsafe.Add(a, uint32(e)+124))
	hi = *(*int32)(unsafe.Add(a, uint32(e)+132))
	BG = *(*int32)(unsafe.Add(a, uint32(e)+428))
	BH = *(*int32)(unsafe.Add(a, uint32(e)+424))
	n0 = BG - BH
	ba = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(BF)+48))
	if d9 == ba {
		aQ = ba
		goto q
	}
	BI = *(*int32)(unsafe.Add(a, uint32(d9)+20))
	if BI == 0 {
		aQ = ba
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	n1 = -2
	n2 = hi * -480352335
	if uint32(n2) <= 1 {
		goto dm
	}
	ea = n2 & n1
dn:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+8)))
	hj = int32(uint32(ea) >> (uint(n3) % 32))
	hk = *(*int32)(unsafe.Add(a, uint32(cF+hj<<2)))
	if hk == 0 {
		aQ = ba
		goto q
	}
	n4 = 32 - n3
	if cF != 0 {
		goto do
	}
	n5 = 0
dp:
	n6 = cF + n5<<2
	if ea == hk&-2 {
		goto dq
	}
dr:
	n8 = -1
	n9 = int32(int64(n8<<(uint(n4)%32)) ^ int64(n8))
	oa = n9 & (hj + 1)
	ob = *(*int32)(unsafe.Add(a, uint32(cF+oa<<2)))
	if ob == 0 {
		aQ = ba
		goto q
	}
	hl = 2
	hm = ob
	hn = oa
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ea == hm&-2 {
		goto dt
	}
du:
	od = (hl + hn) & n9
	oe = *(*int32)(unsafe.Add(a, uint32(cF+od<<2)))
	if oe != 0 {
		hl = hl + 1
		hm = oe
		hn = od
		goto ds
	}
	aQ = ba
q:
	if aQ != 0 {
		goto dv
	}
	og = 0
dw:
	cG = og
	goto Y
bb:
	BE = *(*int32)(unsafe.Add(a, uint32(e)+112))
	cG = BE
	goto Y
cr:
	A8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if A8 == 1 {
		goto dx
	}
	hb = 0
	Bj = m.G0
	d0 = Bj - 32
	m.G0 = d0
	bY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Bk = *(*int32)(unsafe.Add(a, uint32(bY)+292))
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(Bk)+12)))
	if Bl != 1 {
		bD = hb
		goto B
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	if Bm&1 != 0 {
		bD = hb
		goto B
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Bo = *(*int32)(unsafe.Add(a, uint32(bY)+320))
	if uint32(Bn) < uint32(Bo) {
		bD = hb
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)+44))
	d1 = 1
	Bp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bY)+280)), base.Ui32(d1)))
	nZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)+276))))
	d2 = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	if d2 != 0 {
		goto dy
	}
dz:
	Bt = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bY)+280)), base.Ui32(int32(1))))
	bD = d1
B:
	m.G0 = d0 + 32
	if bD == 0 {
		goto M
	}
bh:
	Bz = *(*int32)(unsafe.Add(a, uint32(e)+100))
	switch Bz - 1 {
	case 0:
		goto bb
	case 1:
		goto dA
	default:
		goto b
	}
dx:
	A9 = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if A9 == 1 {
		goto bh
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(e)+124))
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+132))
	Bb = *(*int32)(unsafe.Add(a, uint32(e)+428))
	Bc = *(*int32)(unsafe.Add(a, uint32(e)+424))
	nJ = Bb - Bc
	a8 = 0
	dY = *(*int32)(unsafe.Add(a, uint32(Ba)+48))
	if dY == a8 {
		a9 = a8
		goto r
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	if Bd == 0 {
		a9 = a8
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	nK = -2
	nL = g4 * -480352335
	if uint32(nL) <= 1 {
		goto dB
	}
	dZ = nL & nK
dC:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+8)))
	g5 = int32(uint32(dZ) >> (uint(nM) % 32))
	g6 = *(*int32)(unsafe.Add(a, uint32(cC+g5<<2)))
	if g6 == 0 {
		a9 = a8
		goto r
	}
	nN = 32 - nM
	if cC != 0 {
		goto dD
	}
	nO = 0
dE:
	nP = cC + nO<<2
	if dZ == g6&-2 {
		goto dF
	}
dG:
	nR = -1
	nS = int32(int64(nR<<(uint(nN)%32)) ^ int64(nR))
	nT = nS & (g5 + 1)
	nU = *(*int32)(unsafe.Add(a, uint32(cC+nT<<2)))
	if nU == 0 {
		a9 = a8
		goto r
	}
	g7 = 2
	g8 = nU
	g9 = nT
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dZ == g8&-2 {
		goto dI
	}
dJ:
	nW = (g7 + g9) & nS
	nX = *(*int32)(unsafe.Add(a, uint32(cC+nW<<2)))
	if nX != 0 {
		g7 = g7 + 1
		g8 = nX
		g9 = nW
		goto dH
	}
	a9 = a8
r:
	if a9 != 0 {
		goto bh
	}
	goto M
dB:
	dZ = nK
	goto dC
dD:
	nO = int32(1) << (uint(nN) % 32)
	goto dE
bi:
	if uint32(nY) < 2 {
		a9 = a8
		goto r
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	if uint32(Bg) <= uint32(nJ) {
		a9 = a8
		goto r
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh+nJ<<2)))
	a9 = Bi
	goto r
dF:
	nQ = nP + g5*20
	Be = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if Be == g4 {
		nY = g6
		ha = nQ
		goto bi
	}
	goto dG
dI:
	nV = nP + g9*20
	Bf = *(*int32)(unsafe.Add(a, uint32(nV)))
	if Bf == g4 {
		nY = g8
		ha = nV
		goto bi
	}
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, d5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	Fn10874(m, cE, d2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Bu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bY)+280)), base.Ui32(int32(1))))
	d5 = *(*int32)(unsafe.Add(a, uint32(bC)+132))
	if d5 == 0 {
		bD = d1
		goto B
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	d6 = cD - Bv
	Bw = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	d7 = 0
	hf = d5
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(uint32(hf-d7)>>1) + d7
	if uint32(d5) <= uint32(bZ) {
		goto dK
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Bw+bZ<<2)))
	if d8 != d6 {
		goto dO
	}
	m.StepsLeft = b - 1
	Fn7090(m, d0+12, bC+104, bZ, bC+84)
	a = m.M
	b = m.StepsLeft
	By = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+20)))
	bD = base.B2i32(By != 7)
	goto B
dy:
	Bq = *(*int32)(unsafe.Add(a, uint32(nZ)))
	d3 = 0
	hc = d2
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(uint32(hc-d3)>>1) + d3
	if uint32(d2) <= uint32(cE) {
		goto dL
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Bq+cE<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	Br = base.B2i32(uint32(cD) < uint32(d4))
	if Br == 0 {
		goto dQ
	}
dR:
	if uint32(cD) < uint32(d4) {
		goto dS
	}
	hd = hc
dT:
	if uint32(cD) < uint32(d4) {
		goto dU
	}
	he = cE + 1
dV:
	if hd != he {
		d3 = he
		hc = hd
		goto dP
	}
	goto dz
dQ:
	Bs = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if uint32(cD) < uint32(d4+Bs) {
		goto dM
	}
	goto dR
dS:
	hd = cE
	goto dT
dU:
	he = d3
	goto dV
dO:
	Bx = base.B2i32(uint32(d6) < uint32(d8))
	if uint32(d6) < uint32(d8) {
		goto dW
	}
	hg = hf
dX:
	if uint32(d6) < uint32(d8) {
		goto dY
	}
	hh = bZ + 1
dZ:
	if hg != hh {
		d7 = hh
		hf = hg
		goto dN
	}
	bD = d1
	goto B
dW:
	hg = bZ
	goto dX
dY:
	hh = d7
	goto dZ
dA:
	BA = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if BA != 1 {
		BD = *(*int32)(unsafe.Add(a, uint32(e)+168))
		cG = BD - 32 | 3
		goto Y
	}
	BB = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if BB != 1 {
		goto dl
	}
	BC = *(*int32)(unsafe.Add(a, uint32(e)+132))
	cG = BC - 48 | 1
	goto Y
dm:
	ea = n1
	goto dn
do:
	n5 = int32(1) << (uint(n4) % 32)
	goto dp
bj:
	if uint32(of) < 2 {
		aQ = ba
		goto q
	}
	BL = *(*int32)(unsafe.Add(a, uint32(ho)+12))
	if uint32(BL) <= uint32(n0) {
		aQ = ba
		goto q
	}
	BM = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	BN = *(*int32)(unsafe.Add(a, uint32(BM+n0<<2)))
	aQ = BN
	goto q
dq:
	n7 = n6 + hj*20
	BJ = *(*int32)(unsafe.Add(a, uint32(n7)))
	if BJ == hi {
		of = hk
		ho = n7
		goto bj
	}
	goto dr
dt:
	oc = n6 + hn*20
	BK = *(*int32)(unsafe.Add(a, uint32(oc)))
	if BK == hi {
		of = hm
		ho = oc
		goto bj
	}
	goto du
dv:
	og = aQ | 2
	goto dw
bg:
	if b1 == eb {
		ed = b1
		ee = b0
		cI = cH
		goto ax
	}
	ok = b1 + 4
	if ok == eb {
		ed = b1
		ee = b0
		cI = cH
		goto ax
	}
	hq = ok
	ec = b1
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = *(*int32)(unsafe.Add(a, uint32(hq)))
	if cG != ol {
		goto d1
	}
	hr = ec
d2:
	om = hq + 4
	if om != eb {
		hq = om
		ec = hr
		goto d0
	}
	BP = *(*int32)(unsafe.Add(a, uint32(e)+64))
	BQ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ed = hr
	ee = BQ
	cI = BP
	goto ax
d1:
	*(*int32)(unsafe.Add(a, uint32(ec))) = ol
	hr = ec + 4
	goto d2
X:
	oC = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if oC == 0 {
		goto d3
	}
	cL = oC
d4:
	hM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if hM == 0 {
		goto ay
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cL)))
	oE = 4
	oF = oD + hM<<(uint(oE)%32)
	Ct = *(*int32)(unsafe.Add(a, uint32(oF-oE)))
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+4))
	Cx = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if Cw != Cx {
		goto d5
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(e)+104))
	em = hM
	en = cL
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = hN + em<<4
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(eo-12))))
	if aD == Cz {
		goto d7
	}
d8:
	oG = em - 1
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = oG
	hO = hN + oG<<4
	b3 = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	if b3 == 0 {
		goto d
	}
	hP = hO + 12
	b4 = b3 & -1048576
	oH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if oH == 0 {
		goto d9
	}
	cM = oH
ea:
	*(*int32)(unsafe.Add(a, uint32(e)+1616)) = hP
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+273)))
	if CK != 1 {
		goto d
	}
	CL = *(*int32)(unsafe.Add(a, uint32(cM)+156))
	if hP == CL {
		goto eb
	}
	aE = cM + 128
	CM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if CM == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	oK = -2
	hS = *(*int32)(unsafe.Add(a, uint32(e+1616)))
	oL = hS * -480352335
	if uint32(oL) <= 1 {
		goto ec
	}
	ep = oL & oK
ed:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	oN = int32(uint32(ep) >> (uint(oM) % 32))
	oO = oN << 2
	oP = cN + oO
	hT = *(*int32)(unsafe.Add(a, uint32(oP)))
	if hT == 0 {
		goto d
	}
	oQ = 32 - oM
	if cN != 0 {
		goto ee
	}
	oR = 0
ef:
	oS = cN + oR<<2
	if ep == hT&-2 {
		goto eg
	}
eh:
	oT = -1
	oU = int32(int64(oT<<(uint(oQ)%32)) ^ int64(oT))
	oV = oU & (oN + 1)
	oW = cN + oV<<2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	if oX == 0 {
		goto d
	}
	hU = 2
	hV = oX
	hW = oV
	oY = oW
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep == hV&-2 {
		goto ej
	}
ek:
	oZ = (hU + hW) & oU
	o0 = cN + oZ<<2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	if o1 != 0 {
		hU = hU + 1
		hV = o1
		hW = oZ
		oY = o0
		goto ei
	}
d:
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+4)))
	if 4 <= uint32(CU) {
		goto a
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+4))
	if o6 != 0 {
		em = o6
		en = o5
		goto d6
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8615237
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if Cs&8 == 0 {
		q = I
		g = A
		r = J
		h = x
		c = e
		E = T
		u = U
		G = V
		F = l
		N = W
		H = X
		aq = B
		ag = Y
		v = K
		O = Z
		P = aa
		j = C
		w = L
		k = D
		Q = ab
		ah = ac
		ai = ad
		aj = ae
		ak = af
		goto c
	}
	goto X
bk:
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if Cr != 0 {
		goto X
	}
	q = I
	g = A
	r = J
	h = x
	c = e
	E = T
	u = U
	G = V
	F = l
	N = W
	H = X
	aq = B
	ag = Y
	v = K
	O = Z
	P = aa
	j = C
	w = L
	k = D
	Q = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
	goto c
de:
	if hs != 0 {
		q = I
		g = A
		r = J
		h = x
		c = e
		E = T
		u = U
		G = V
		F = l
		N = W
		H = X
		aq = B
		ag = Y
		v = K
		O = Z
		P = aa
		j = C
		w = L
		k = D
		Q = ab
		ah = ac
		ai = ad
		aj = ae
		ak = af
		goto c
	}
	goto bk
dd:
	if hs != 0 {
		q = I
		g = A
		r = J
		h = x
		c = e
		E = T
		u = U
		G = V
		F = l
		N = W
		H = X
		aq = B
		ag = Y
		v = K
		O = Z
		P = aa
		j = C
		w = L
		k = D
		Q = ab
		ah = ac
		ai = ad
		aj = ae
		ak = af
		goto c
	}
	if aD != 1 {
		goto em
	}
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if Cq&16 != 0 {
		goto X
	}
	q = I
	g = A
	r = J
	h = x
	c = e
	E = T
	u = U
	G = V
	F = l
	N = W
	H = X
	aq = B
	ag = Y
	v = K
	O = Z
	P = aa
	j = C
	w = L
	k = D
	Q = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
	goto c
df:
	ap = e + 56
	ef = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	oq = e + 72
	if ef == oq {
		eh = 8
		goto bl
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if eg == 0 {
		eh = 1
		goto bl
	}
	if 268435455 < uint32(eg) {
		goto en
	}
	ht = 1
	or = 3
	os = eg << (uint(or) % 32)
	eh = eg<<(uint(ht)%32) | base.B2i32(uint32(or) < uint32(ht<<(uint(0-base.I32_clz(os-ht))%32)-os))
bl:
	bE = eh << 2
	m.StepsLeft = b - 1
	ei = Fn1061(m, bE)
	a = m.M
	b = m.StepsLeft
	if ef != oq {
		goto eo
	}
	if ei != 0 {
		ek = ei
		hz = ef
		goto bm
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hu&1 != 0 {
		goto ep
	}
	BU = 1
	*(*uint8)(unsafe.Add(a, uint32(hu)+73)) = uint8(BU)
	cJ = 0
Z:
	if cJ == 0 {
		goto eq
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(e)+64))
	oB = Cl
	goto dg
az:
	cJ = hL
	goto Z
aA:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = hK
	hL = 1
	goto az
eo:
	if ei == 0 {
		goto er
	}
	hG = ei
	hH = ef
es:
	Ci = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if Ci == 0 {
		goto et
	}
	hI = hG
	hJ = hH
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = Cj
	ox = 4
	oy = hJ + ox
	oz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Ck = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(oy) < uint32(oz+Ck<<2) {
		hI = hI + ox
		hJ = oy
		goto eu
	}
	oA = oz
ev:
	m.StepsLeft = b - 1
	Fn1062(m, oA)
	a = m.M
	b = m.StepsLeft
	hK = hG
	goto aA
bm:
	ou = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if ou == 0 {
		hK = ek
		goto aA
	}
	hA = ek
	hB = hz
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = B7
	ov = 4
	ow = hB + ov
	if uint32(ow) < uint32(hz+ou<<2) {
		hA = hA + ov
		hB = ow
		goto ew
	}
	hK = ek
	goto aA
ep:
	hw = 0
	hx = hu & -2
	BY = *(*int32)(unsafe.Add(a, uint32(hx)+112))
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ+172)))
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+112))
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+968))
	if B2 != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn3511(m, BY+832)
	a = m.M
	b = m.StepsLeft
	switch hw {
	case 0:
		goto ex
	case 1:
		goto ey
	case 2:
		goto ez
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
en:
	hv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hv&1 == 0 {
		BX = 1
		*(*uint8)(unsafe.Add(a, uint32(hv)+74)) = uint8(BX)
		cJ = 0
		goto Z
	}
	b2 = hv & -2
	if b2 != 0 {
		goto eA
	}
eB:
	cJ = 0
	goto Z
eA:
	BV = *(*int32)(unsafe.Add(a, uint32(b2)+160))
	ot = 1
	*(*int32)(unsafe.Add(a, uint32(b2)+160)) = BV + ot
	m.StepsLeft = b - 1
	Fn1069(m, b2, 129, 0)
	a = m.M
	b = m.StepsLeft
	BW = *(*int32)(unsafe.Add(a, uint32(b2)+160))
	*(*int32)(unsafe.Add(a, uint32(b2)+160)) = BW - ot
	goto eB
eC:
	if hy == 0 {
		hL = hw
		goto az
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ek = hy
	hz = B6
	goto bm
bn:
	goto eC
aB:
	hy = 0
	goto bn
aC:
	if ej != 0 {
		hy = ej
		goto bn
	}
	if hx == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn6684(m, hx)
	a = m.M
	b = m.StepsLeft
	goto aB
ex:
	m.StepsLeft = b - 1
	B5 = Fn1061(m, bE)
	a = m.M
	b = m.StepsLeft
	ej = B5
	goto aC
ez:
	m.StepsLeft = b - 1
	B4 = Fn1064(m, hw, bE)
	a = m.M
	b = m.StepsLeft
	ej = B4
	goto aC
ey:
	m.StepsLeft = b - 1
	B3 = Fn1063(m, bE, 1)
	a = m.M
	b = m.StepsLeft
	ej = B3
	goto aC
er:
	hC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hC&1 == 0 {
		goto eD
	}
	hD = 0
	hE = hC & -2
	B9 = *(*int32)(unsafe.Add(a, uint32(hE)+112))
	Ca = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca+172)))
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+112))
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+968))
	if Cd != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn3511(m, B9+832)
	a = m.M
	b = m.StepsLeft
	switch hD {
	case 0:
		goto eE
	case 1:
		goto eF
	case 2:
		goto eG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	B8 = 1
	*(*uint8)(unsafe.Add(a, uint32(hC)+73)) = uint8(B8)
	cJ = 0
	goto Z
eH:
	if hF == 0 {
		hL = hD
		goto az
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hG = hF
	hH = Ch
	goto es
bo:
	goto eH
aD:
	hF = 0
	goto bo
aE:
	if el != 0 {
		hF = el
		goto bo
	}
	if hE == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn6684(m, hE)
	a = m.M
	b = m.StepsLeft
	goto aD
eE:
	m.StepsLeft = b - 1
	Cg = Fn1061(m, bE)
	a = m.M
	b = m.StepsLeft
	el = Cg
	goto aE
eG:
	m.StepsLeft = b - 1
	Cf = Fn1064(m, hD, bE)
	a = m.M
	b = m.StepsLeft
	el = Cf
	goto aE
eF:
	m.StepsLeft = b - 1
	Ce = Fn1063(m, bE, 1)
	a = m.M
	b = m.StepsLeft
	el = Ce
	goto aE
et:
	oA = hH
	goto ev
eq:
	i = e
	aA = 0
	aB = C
	aC = D
	goto j
em:
	if aD-3 != 0 {
		goto bk
	}
	goto el
aF:
	switch aD - 1 {
	case 0:
		goto eI
	case 1:
		goto eJ
	case 2:
		goto eK
	default:
	}
	DB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = DB & -513
	q = I
	g = A
	r = J
	h = x
	c = e
	E = T
	u = U
	G = V
	F = l
	N = W
	H = X
	aq = B
	ag = Y
	v = K
	O = Z
	P = aa
	j = C
	w = L
	k = D
	Q = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+488)) = 0
	goto aF
d5:
	bb = oD + 12
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if b7 == 0 {
		goto e
	}
	b8 = b7 & -1048576
	py = *(*int32)(unsafe.Add(a, uint32(b8)))
	if py == 0 {
		goto eM
	}
	cQ = py
eN:
	*(*int32)(unsafe.Add(a, uint32(e)+1616)) = bb
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+273)))
	if Dq != 1 {
		goto e
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(cQ)+156))
	if Dr == bb {
		goto eO
	}
	aG = cQ + 128
	Ds = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if Ds == 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	pB = -2
	ic = *(*int32)(unsafe.Add(a, uint32(e+1616)))
	pC = ic * -480352335
	if uint32(pC) <= 1 {
		goto eP
	}
	et = pC & pB
eQ:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	pE = int32(uint32(et) >> (uint(pD) % 32))
	pF = pE << 2
	pG = cR + pF
	id = *(*int32)(unsafe.Add(a, uint32(pG)))
	if id == 0 {
		goto e
	}
	pH = 32 - pD
	if cR != 0 {
		goto eR
	}
	pI = 0
eS:
	pJ = cR + pI<<2
	if et == id&-2 {
		goto eT
	}
eU:
	pK = -1
	pL = int32(int64(pK<<(uint(pH)%32)) ^ int64(pK))
	pM = pL & (pE + 1)
	pN = cR + pM<<2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	if pO == 0 {
		goto e
	}
	ie = 2
	ig = pO
	ih = pM
	pP = pN
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et == ig&-2 {
		goto eW
	}
eX:
	pQ = (ie + ih) & pL
	pR = cR + pQ<<2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	if pS != 0 {
		ie = ie + 1
		ig = pS
		ih = pQ
		pP = pR
		goto eV
	}
e:
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(bb-8))))
	if uint32(DA) < 4 {
		goto eY
	}
	goto a
eZ:
	px = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = px
	m.StepsLeft = b - 1
	Fn6684(m, A)
	a = m.M
	b = m.StepsLeft
	i = e
	aA = px
	aB = C
	aC = D
	goto j
d3:
	m.StepsLeft = b - 1
	cK = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cK))) = 16
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = cK
	cL = cK
	goto d4
e0:
	CV = *(*int32)(unsafe.Add(a, uint32(eo-8)))
	if CV != Cy {
		goto e1
	}
	pw = *(*int32)(unsafe.Add(a, uint32(eo-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+488)) = pw
	if pw == 0 {
		goto aF
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if Dg == 0 {
		bi = I
		bj = A
		a0 = J
		bk = x
		p = e
		bl = K
		a1 = C
		bm = L
		a2 = D
		goto m
	}
	goto aF
d7:
	CA = *(*int32)(unsafe.Add(a, uint32(eo-16)))
	if CA == t {
		goto e0
	}
	goto d8
d9:
	hQ = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	CB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hQ)+8))))
	if CB == 0 {
		goto d
	}
	CC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4+int32(uint32(b3)>>6)&16380-192)))))
	if int32(uint32(CC)>>(uint(int32(uint32(b3)>>3))%32))&1 != 0 {
		hR = b4
		goto bp
	}
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+16)))
	if CD == 1 {
		goto e2
	}
e3:
	CH = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(b3&-4096)+4)))
	CJ = *(*int32)(unsafe.Add(a, uint32(CI<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, CH, b3, CJ)
	a = m.M
	b = m.StepsLeft
	oI = *(*int32)(unsafe.Add(a, uint32(hP)))
	if oI == 0 {
		goto d
	}
	hR = oI & -1048576
bp:
	oJ = *(*int32)(unsafe.Add(a, uint32(hR)))
	if oJ == 0 {
		goto d
	}
	cM = oJ
	goto ea
e2:
	CE = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+68))
	CG = *(*int32)(unsafe.Add(a, uint32(B)))
	if CF != CG {
		hR = b4
		goto bp
	}
	goto e3
eb:
	*(*int32)(unsafe.Add(a, uint32(cM)+156)) = 0
	goto d
ec:
	ep = oK
	goto ed
ee:
	oR = int32(1) << (uint(oQ) % 32)
	goto ef
bq:
	if uint32(hX) < 2 {
		goto d
	}
	if hX&1 != 0 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
e5:
	CQ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	o3 = 1
	o4 = CQ - o3
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = o4
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	CS = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if CS != 0 {
		goto e6
	}
	eq = 0
e7:
	if base.B2i32(uint32(eq) < 5)|base.B2i32(uint32(int32(uint32(eq)>>2)) < uint32(o4)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	CT = Fn1135(m, aE, int32(uint32(eq)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
eg:
	CN = *(*int32)(unsafe.Add(a, uint32(oO+oS)))
	if CN == hS {
		hX = hT
		hY = oP
		goto bq
	}
	goto eh
ej:
	CO = *(*int32)(unsafe.Add(a, uint32(oS+hW<<2)))
	if CO == hS {
		hX = hV
		hY = oY
		goto bq
	}
	goto ek
e4:
	o2 = 1
	*(*int32)(unsafe.Add(a, uint32(hY))) = o2
	CP = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = CP + o2
	goto e5
e6:
	eq = o3 << (uint(32-CR) % 32)
	goto e7
e1:
	o7 = em - 1
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = o7
	hZ = hN + o7<<4
	b5 = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	if b5 == 0 {
		goto f
	}
	h0 = hZ + 12
	b6 = b5 & -1048576
	o8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if o8 == 0 {
		goto e8
	}
	cO = o8
e9:
	*(*int32)(unsafe.Add(a, uint32(e)+1616)) = h0
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+273)))
	if C5 != 1 {
		goto f
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(cO)+156))
	if h0 == C6 {
		goto fa
	}
	aF = cO + 128
	C7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if C7 == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	pb = -2
	h3 = *(*int32)(unsafe.Add(a, uint32(e+1616)))
	pc = h3 * -480352335
	if uint32(pc) <= 1 {
		goto fb
	}
	er = pc & pb
fc:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	pe = int32(uint32(er) >> (uint(pd) % 32))
	pf = pe << 2
	pg = cP + pf
	h4 = *(*int32)(unsafe.Add(a, uint32(pg)))
	if h4 == 0 {
		goto f
	}
	ph = 32 - pd
	if cP != 0 {
		goto fd
	}
	pi = 0
fe:
	pj = cP + pi<<2
	if er == h4&-2 {
		goto ff
	}
fg:
	pk = -1
	pl = int32(int64(pk<<(uint(ph)%32)) ^ int64(pk))
	pm = pl & (pe + 1)
	pn = cP + pm<<2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	if po == 0 {
		goto f
	}
	h5 = 2
	h6 = po
	h7 = pm
	pp = pn
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er == h6&-2 {
		goto fi
	}
fj:
	pq = (h5 + h7) & pl
	pr = cP + pq<<2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	if ps != 0 {
		h5 = h5 + 1
		h6 = ps
		h7 = pq
		pp = pr
		goto fh
	}
f:
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+4)))
	if uint32(Df) < 4 {
		goto ay
	}
	goto a
e8:
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	CW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h1)+8))))
	if CW == 0 {
		goto f
	}
	CX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6+int32(uint32(b5)>>6)&16380-192)))))
	if int32(uint32(CX)>>(uint(int32(uint32(b5)>>3))%32))&1 != 0 {
		h2 = b6
		goto br
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+16)))
	if CY == 1 {
		goto fk
	}
fl:
	C2 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(b5&-4096)+4)))
	C4 = *(*int32)(unsafe.Add(a, uint32(C3<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, C2, b5, C4)
	a = m.M
	b = m.StepsLeft
	o9 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if o9 == 0 {
		goto f
	}
	h2 = o9 & -1048576
br:
	pa = *(*int32)(unsafe.Add(a, uint32(h2)))
	if pa == 0 {
		goto f
	}
	cO = pa
	goto e9
fk:
	CZ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+68))
	C1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if C0 != C1 {
		h2 = b6
		goto br
	}
	goto fl
fa:
	*(*int32)(unsafe.Add(a, uint32(cO)+156)) = 0
	goto f
fb:
	er = pb
	goto fc
fd:
	pi = int32(1) << (uint(ph) % 32)
	goto fe
bs:
	if uint32(h8) < 2 {
		goto f
	}
	if h8&1 != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = 0
fn:
	Db = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	pu = 1
	pv = Db - pu
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = pv
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	Dd = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if Dd != 0 {
		goto fo
	}
	es = 0
fp:
	if base.B2i32(uint32(es) < 5)|base.B2i32(uint32(int32(uint32(es)>>2)) < uint32(pv)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	De = Fn1135(m, aF, int32(uint32(es)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
ff:
	C8 = *(*int32)(unsafe.Add(a, uint32(pf+pj)))
	if C8 == h3 {
		h8 = h4
		h9 = pg
		goto bs
	}
	goto fg
fi:
	C9 = *(*int32)(unsafe.Add(a, uint32(pj+h7<<2)))
	if C9 == h3 {
		h8 = h6
		h9 = pp
		goto bs
	}
	goto fj
fm:
	pt = 1
	*(*int32)(unsafe.Add(a, uint32(h9))) = pt
	Da = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = Da + pt
	goto fn
fo:
	es = pu << (uint(32-Dc) % 32)
	goto fp
fq:
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 0
	goto ay
eM:
	ia = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	Dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ia)+8))))
	if Dh == 0 {
		goto e
	}
	Di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8+int32(uint32(b7)>>6)&16380-192)))))
	if int32(uint32(Di)>>(uint(int32(uint32(b7)>>3))%32))&1 != 0 {
		ib = b8
		goto bt
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+16)))
	if Dj == 1 {
		goto fr
	}
fs:
	Dn = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(b7&-4096)+4)))
	Dp = *(*int32)(unsafe.Add(a, uint32(Do<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, Dn, b7, Dp)
	a = m.M
	b = m.StepsLeft
	pz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if pz == 0 {
		goto e
	}
	ib = pz & -1048576
bt:
	pA = *(*int32)(unsafe.Add(a, uint32(ib)))
	if pA == 0 {
		goto e
	}
	cQ = pA
	goto eN
fr:
	Dk = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+68))
	Dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if Dl != Dm {
		ib = b8
		goto bt
	}
	goto fs
eO:
	*(*int32)(unsafe.Add(a, uint32(cQ)+156)) = 0
	goto e
eP:
	et = pB
	goto eQ
eR:
	pI = int32(1) << (uint(pH) % 32)
	goto eS
bu:
	if uint32(ii) < 2 {
		goto e
	}
	if ii&1 != 0 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
fu:
	Dw = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	pU = 1
	pV = Dw - pU
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = pV
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	Dy = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if Dy != 0 {
		goto fv
	}
	eu = 0
fw:
	if base.B2i32(uint32(eu) < 5)|base.B2i32(uint32(int32(uint32(eu)>>2)) < uint32(pV)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Dz = Fn1135(m, aG, int32(uint32(eu)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
eT:
	Dt = *(*int32)(unsafe.Add(a, uint32(pF+pJ)))
	if Dt == ic {
		ii = id
		ij = pG
		goto bu
	}
	goto eU
eW:
	Du = *(*int32)(unsafe.Add(a, uint32(pJ+ih<<2)))
	if Du == ic {
		ii = ig
		ij = pP
		goto bu
	}
	goto eX
ft:
	pT = 1
	*(*int32)(unsafe.Add(a, uint32(ij))) = pT
	Dv = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = Dv + pT
	goto fu
fv:
	eu = pU << (uint(32-Dx) % 32)
	goto fw
eY:
	if uint32(oF) <= uint32(bb+4) {
		goto fq
	}
	bb = bb + 16
	goto eL
eK:
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	DF = DE & 247
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(DF)
	q = I
	g = A
	r = J
	h = x
	c = e
	E = T
	u = U
	G = V
	F = l
	N = W
	H = X
	aq = B
	ag = Y
	v = K
	O = Z
	P = aa
	j = C
	w = L
	k = D
	Q = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
	goto c
eJ:
	DD = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(DD)
	q = I
	g = A
	r = J
	h = x
	c = e
	E = T
	u = U
	G = V
	F = l
	N = W
	H = X
	aq = B
	ag = Y
	v = K
	O = Z
	P = aa
	j = C
	w = L
	k = D
	Q = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
	goto c
eI:
	DC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = DC & -17
	q = I
	g = A
	r = J
	h = x
	c = e
	E = T
	u = U
	G = V
	F = l
	N = W
	H = X
	aq = B
	ag = Y
	v = K
	O = Z
	P = aa
	j = C
	w = L
	k = D
	Q = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
	goto c
aa:
	jD = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = in
	if in != 0 {
		goto fx
	}
	s0 = 0
fy:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = s0
	if jD != 0 {
		goto fz
	}
fA:
	c8 = 0
	if eR == c8 {
		i = c
		aA = c8
		aB = j
		aC = k
		goto j
	}
	am = c + 88
	s1 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	s2 = 1
	if uint32(s1-s2) <= uint32(s2) {
		goto fB
	}
	goto b
bv:
	Ih = *(*int32)(unsafe.Add(a, uint32(c)+1616))
	Ii = *(*int32)(unsafe.Add(a, uint32(c)+1620))
	*(*int32)(unsafe.Add(a, uint32(Ih))) = Ii
	eR = sZ
	goto aa
dh:
	if ev == 1 {
		goto fC
	}
	DI = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if DI == 0 {
		goto fD
	}
	DK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ik = *(*int32)(unsafe.Add(a, uint32(DK)+12))
	p0 = ik & 3
	if 2 <= uint32(p0) {
		goto fE
	}
	im = ik & -4
	DO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(im)))))
	if DO&1 != 0 {
		goto fF
	}
	ew = im
fG:
	DQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ew)))))
	if DQ&1 != 0 {
		goto fH
	}
	p1 = ew
fI:
	DS = *(*int32)(unsafe.Add(a, uint32(p1+32)))
	cS = DS
ab:
	DT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	p2 = DV + 4
	goto di
fC:
	DG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	DH = *(*int32)(unsafe.Add(a, uint32(DG)+8))
	cS = DH
	goto ab
fD:
	DJ = *(*int32)(unsafe.Add(a, uint32(c)+448))
	cS = DJ
	goto ab
fE:
	if p0 == 3 {
		goto at
	}
	il = ik & -4
	DL = 0
	DM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(il)))))
	if DM&1 == DL {
		cS = il
		goto ab
	}
	DN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(il)))))
	cS = DN & -8
	goto ab
fF:
	DP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(im)))))
	ew = DP & -8
	goto fG
fH:
	DR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ew)))))
	p1 = DR & -8
	goto fI
bw:
	If = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	Ig = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	*(*int32)(unsafe.Add(a, uint32(If))) = Ig
	sZ = 0
	goto bv
aG:
	m.StepsLeft = b - 1
	Fn6684(m, g)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	Id = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Id
	Rv = *(*int64)(unsafe.Add(a, uint32(eQ)+12))
	*(*int64)(unsafe.Add(a, uint32(O))) = Rv
	Ie = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = Ie
	sZ = 1
	goto bv
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = G
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1552)) = i7
	G8 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 1544
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = G8
	ca = c + 88
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	rH = 1
	if uint32(i8-rH) <= uint32(rH) {
		goto fJ
	}
	goto b
aI:
	i5 = base.I32_wrap_i64(int64(uint64(gt) >> 32))
	i6 = base.I32_wrap_i64(gt)
	if i6 == 0 {
		goto fK
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 2 <= uint32(G7) {
		eQ = i6
		goto bx
	}
	c2 = i5
	c3 = i6
	goto aH
dj:
	if pX|base.B2i32(pZ != 2) == 0 {
		goto fL
	}
	if ev == 1 {
		goto fM
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if Ft == 0 {
		goto fN
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(c)+132))
	iL = *(*int32)(unsafe.Add(a, uint32(Fv)+12))
	qB = iL & 3
	if 2 <= uint32(qB) {
		goto fO
	}
	iN = iL & -4
	Fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iN)))))
	if Fz&1 != 0 {
		goto fP
	}
	eE = iN
fQ:
	FB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE)))))
	if FB&1 != 0 {
		goto fR
	}
	qC = eE
fS:
	FD = *(*int32)(unsafe.Add(a, uint32(qC+32)))
	o = FD
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = o
	FE = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c + 1616
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = FE
	cW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+1532)) = cW
	*(*int32)(unsafe.Add(a, uint32(c)+1528)) = o
	if o == 0 {
		goto fT
	}
	cX = o & -1048576
	FF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if FF == 0 {
		goto fU
	}
	FG = *(*int32)(unsafe.Add(a, uint32(o-8)))
	qD = FG & -4
fV:
	FH = *(*int32)(unsafe.Add(a, uint32(qD)))
	FI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(FH)+8))))
	if FI != 0 {
		goto fW
	}
	qE = cX - -64
	FO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qE+int32(uint32(o)>>6)&16380-256)))))
	qF = int32(uint32(o) >> 3)
	if int32(uint32(FO)>>(uint(qF)%32))&1 != 0 {
		b9 = o
		goto N
	}
	qG = 1
	qH = qF&131071 + qG
	FP = 0
	FQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qE+int32(uint32(qH)>>3)&32764-256)))))
	if int32(uint32(FQ)>>(uint(qH)%32))&qG == FP {
		b9 = o
		goto N
	}
	qI = 7
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	qJ = *(*int32)(unsafe.Add(a, uint32(FR<<2)+uint32(_consts[27])))
	if uint32(qI) <= uint32(qJ) {
		goto fX
	}
	qK = qJ
fY:
	iO = qK | o
	iP = 0
	FS = m.G0
	aT = FS - 16
	m.G0 = aT
	*(*uint8)(unsafe.Add(a, uint32(aT)+12)) = uint8(iP)
	*(*uint8)(unsafe.Add(a, uint32(aT)+8)) = uint8(iP)
	FT = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(FT+172)))
	if qL != 0 {
		goto fZ
	}
	qO = iP
f0:
	iR = iO & -1048576
	FU = *(*int32)(unsafe.Add(a, uint32(iR)))
	if FU == 0 {
		goto f1
	}
	FV = *(*int32)(unsafe.Add(a, uint32(iO&-8-8)))
	qP = FV & -4
f2:
	FW = *(*int32)(unsafe.Add(a, uint32(qP)))
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+12))
	if FX != 1 {
		goto f3
	}
	qR = qO
f4:
	if qR == 0 {
		goto by
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if iS == 0 {
		goto by
	}
	F2 = 8
	F3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iS)+8))))
	F4 = F3 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iS)+8)), uint32(F4))
by:
	m.G0 = aT + 16
	b9 = o
N:
	bG = n + 744
	qT = -2
	qU = -1640531527
	qV = (cW*qU ^ base.I32_rotl(b9*qU, int32(5))) * -480352335
	if uint32(qV) <= 1 {
		goto f5
	}
	ar = qV & qT
f6:
	iT = *(*int32)(unsafe.Add(a, uint32(n)+752))
	if iT == 0 {
		goto f7
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	iU = int32(uint32(ar) >> (uint(qX) % 32))
	qY = 2
	iV = iT + iU<<(uint(qY)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = iV
	qZ = 32 - qX
	eF = iT + int32(1)<<(uint(qZ)%32)<<(uint(qY)%32) + iU*24
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = eF
	q0 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if q0 == 0 {
		goto f8
	}
	if ar == q0&-2 {
		goto f9
	}
	rh = qZ
ga:
	ri = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1536)) = uint8(ri)
	rj = -1
	Rr = *(*int64)(unsafe.Add(a, uint32(c)+1536))
	rk = iU
	iX = 1
	iY = iV
	rl = ri
	mY = Rr
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rm = c + 1536
	if rl != 0 {
		iZ = rm
		gs = mY
		i0 = 1
		goto bz
	}
	rn = *(*int32)(unsafe.Add(a, uint32(iY)))
	if rn == 1 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = rn | 1
	iZ = c + 1544
	gs = mY
	i0 = 0
bz:
	i1 = *(*int32)(unsafe.Add(a, uint32(n)+752))
	i2 = (rk + iX) & int32(int64(rj<<(uint(rh)%32))^int64(rj))
	i3 = i1 + i2<<2
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = i3
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+744)))
	if i1 != 0 {
		goto gd
	}
	ro = 0
ge:
	eG = i1 + ro<<2 + i2*24
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = eG
	rp = *(*int32)(unsafe.Add(a, uint32(i3)))
	if rp != 0 {
		goto gf
	}
	rG = iZ
gg:
	*(*int64)(unsafe.Add(a, uint32(c)+1536)) = gs
	Rt = *(*int64)(unsafe.Add(a, uint32(rG)))
	gt = Rt
	goto aI
fL:
	al = c + 88
	io = *(*int32)(unsafe.Add(a, uint32(al)+12))
	p4 = 1
	if uint32(io-p4) <= uint32(p4) {
		goto gh
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if is != 0 {
		goto gi
	}
	iy = 8637602
gj:
	m.StepsLeft = b - 1
	ED = Fn1018(m, iy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	av = Fn6724(m, g, iy, ED)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	iz = 0
	if av == iz {
		eR = iz
		goto aa
	}
	ez = av & -1048576
	EE = *(*int32)(unsafe.Add(a, uint32(ez)))
	if EE != 0 {
		goto O
	}
	qc = *(*int32)(unsafe.Add(a, uint32(ez)+32))
	EF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qc)+8))))
	if EF != 0 {
		goto gk
	}
	qd = ez - -64
	EK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qd+int32(uint32(av)>>6)&16380-256)))))
	qe = int32(uint32(av) >> 3)
	if int32(uint32(EK)>>(uint(qe)%32))&1 != 0 {
		goto O
	}
	qf = 1
	qg = qe&131071 + qf
	EL = 0
	EM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qd+int32(uint32(qg)>>3)&32764-256)))))
	if int32(uint32(EM)>>(uint(qg)%32))&qf == EL {
		goto O
	}
	qh = 7
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(av&-4096)+4)))
	qi = *(*int32)(unsafe.Add(a, uint32(EN<<2)+uint32(_consts[27])))
	if uint32(qh) <= uint32(qi) {
		goto gl
	}
	qj = qi
gm:
	iA = av | qj
	iB = 0
	EO = m.G0
	aR = EO - 16
	m.G0 = aR
	*(*uint8)(unsafe.Add(a, uint32(aR)+12)) = uint8(iB)
	*(*uint8)(unsafe.Add(a, uint32(aR)+8)) = uint8(iB)
	EP = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(EP+172)))
	if qk != 0 {
		goto gn
	}
	qn = iB
gp:
	iD = iA & -1048576
	EQ = *(*int32)(unsafe.Add(a, uint32(iD)))
	if EQ == 0 {
		goto gq
	}
	ER = *(*int32)(unsafe.Add(a, uint32(iA&-8-8)))
	qo = ER & -4
gr:
	ES = *(*int32)(unsafe.Add(a, uint32(qo)))
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+12))
	if ET != 1 {
		goto gs
	}
	qq = qn
gt:
	if qq == 0 {
		goto bA
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if iE == 0 {
		goto bA
	}
	EY = 8
	EZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iE)+8))))
	E0 = EZ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iE)+8)), uint32(E0))
bA:
	m.G0 = aR + 16
O:
	E1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if E1 == 0 {
		eR = iz
		goto aa
	}
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = eA
	aS = c + 88
	eB = c + 1616
	E2 = m.G0
	cV = E2 - 16
	m.G0 = cV
	iF = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if uint32(iF-eA) <= uint32(eA) {
		goto gu
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	Ei = *(*int32)(unsafe.Add(a, uint32(p7)))
	is = Ei
	goto aJ
gh:
	if io != 2 {
		goto gy
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(al)+108))
	if DZ == 2 {
		D0 = *(*int32)(unsafe.Add(a, uint32(al)+60))
		D1 = *(*int32)(unsafe.Add(a, uint32(D0)+288))
		D2 = *(*int32)(unsafe.Add(a, uint32(D1)+4))
		D3 = *(*int32)(unsafe.Add(a, uint32(D2)+8))
		is = D3
		goto aJ
	}
gy:
	if io == 1 {
		goto gz
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(al)+48))
	if D6 == 0 {
		goto gA
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(al)+44))
	ip = *(*int32)(unsafe.Add(a, uint32(D8)+12))
	p5 = ip & 3
	if 2 <= uint32(p5) {
		goto gB
	}
	ir = ip & -4
	Ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ir)))))
	if Ec&1 != 0 {
		goto gC
	}
	ex = ir
gD:
	Ee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ex)))))
	if Ee&1 != 0 {
		goto gE
	}
	p6 = ex
gF:
	Eg = *(*int32)(unsafe.Add(a, uint32(p6+32)))
	cT = Eg
ad:
	Eh = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	zT = *(*int64)(unsafe.Add(a, uint32(Eh+24)))
	if zT&-4294967296 == -523986010112 {
		goto gv
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(zT))+60))
	if p7 != 0 {
		goto gx
	}
	is = 0
	goto aJ
gz:
	D4 = *(*int32)(unsafe.Add(a, uint32(al)+24))
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+8))
	cT = D5
	goto ad
gA:
	D7 = *(*int32)(unsafe.Add(a, uint32(al)+360))
	cT = D7
	goto ad
gB:
	if p5 == 3 {
		goto gw
	}
	iq = ip & -4
	D9 = 0
	Ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iq)))))
	if Ea&1 == D9 {
		cT = iq
		goto ad
	}
	Eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iq)))))
	cT = Eb & -8
	goto ad
gC:
	Ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ir)))))
	ex = Ed & -8
	goto gD
gE:
	Ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ex)))))
	p6 = Ef & -8
	goto gF
gi:
	it = *(*int32)(unsafe.Add(a, uint32(al)+12))
	p8 = 1
	if uint32(it-p8) <= uint32(p8) {
		goto gG
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	iy = ix
	goto gj
gH:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	EC = *(*int32)(unsafe.Add(a, uint32(qb)))
	ix = EC
	goto aK
gG:
	if it != 2 {
		goto gK
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(al)+108))
	if Ej == 2 {
		Ek = *(*int32)(unsafe.Add(a, uint32(al)+60))
		El = *(*int32)(unsafe.Add(a, uint32(Ek)+288))
		Em = *(*int32)(unsafe.Add(a, uint32(El)+4))
		En = *(*int32)(unsafe.Add(a, uint32(Em)+8))
		ix = En
		goto aK
	}
gK:
	if it == 1 {
		goto gL
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(al)+48))
	if Eq == 0 {
		goto gM
	}
	Es = *(*int32)(unsafe.Add(a, uint32(al)+44))
	iu = *(*int32)(unsafe.Add(a, uint32(Es)+12))
	p9 = iu & 3
	if 2 <= uint32(p9) {
		goto gN
	}
	iw = iu & -4
	Ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iw)))))
	if Ew&1 != 0 {
		goto gO
	}
	ey = iw
gP:
	Ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ey)))))
	if Ey&1 != 0 {
		goto gQ
	}
	qa = ey
gR:
	EA = *(*int32)(unsafe.Add(a, uint32(qa+32)))
	cU = EA
ae:
	EB = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	zU = *(*int64)(unsafe.Add(a, uint32(EB+24)))
	if zU&-4294967296 == -523986010112 {
		goto gH
	}
	qb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(zU))+60))
	if qb != 0 {
		goto gJ
	}
	ix = 0
	goto aK
gL:
	Eo = *(*int32)(unsafe.Add(a, uint32(al)+24))
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+8))
	cU = Ep
	goto ae
gM:
	Er = *(*int32)(unsafe.Add(a, uint32(al)+360))
	cU = Er
	goto ae
gN:
	if p9 == 3 {
		goto gI
	}
	iv = iu & -4
	Et = 0
	Eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iv)))))
	if Eu&1 == Et {
		cU = iv
		goto ae
	}
	Ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iv)))))
	cU = Ev & -8
	goto ae
gO:
	Ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iw)))))
	ey = Ex & -8
	goto gP
gQ:
	Ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ey)))))
	qa = Ez & -8
	goto gR
gk:
	EG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ez+int32(uint32(av)>>6)&16380-192)))))
	if int32(uint32(EG)>>(uint(int32(uint32(av)>>3))%32))&1 != 0 {
		goto O
	}
	EH = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(av&-4096)+4)))
	EJ = *(*int32)(unsafe.Add(a, uint32(EI<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, EH, av, EJ)
	a = m.M
	b = m.StepsLeft
	goto O
gl:
	qj = qh
	goto gm
gn:
	iC = *(*int32)(unsafe.Add(a, uint32(qk)+76))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = iC
	if iC != 0 {
		goto gS
	}
gT:
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+12)) = uint8(qm)
	qn = qm
	goto gp
gS:
	ql = 0
	m.StepsLeft = b - 1
	Fn1154(m, iC, 8495374, ql, aR+8, 31, ql)
	a = m.M
	b = m.StepsLeft
	goto gT
gU:
	qr = 0
	m.StepsLeft = b - 1
	Fn10874(m, qr, qr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	qo = iD + 32
	goto gr
gs:
	qp = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	EU = *(*int32)(unsafe.Add(a, uint32(qp)+3444))
	if EU == 0 {
		goto gU
	}
	EV = *(*int32)(unsafe.Add(a, uint32(qp)+3440))
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	m.StepsLeft = b - 1
	Fn3524(m, EW, iA)
	a = m.M
	b = m.StepsLeft
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+12)))
	qq = EX
	goto gt
gV:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iK
	Fq = *(*int32)(unsafe.Add(a, uint32(c)+1616))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Fq
	eR = eA
	goto aa
gu:
	if iF != 2 {
		goto bB
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(aS)+108))
	if E3 != 2 {
		goto bB
	}
	if eB != 0 {
		goto gW
	}
gX:
	E5 = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	iK = E5
bC:
	m.G0 = cV + 16
	goto gV
gY:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	qs = 1
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = qs
	if iF == qs {
		goto gZ
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	if E8 == 0 {
		goto g0
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(aS)+44))
	iG = *(*int32)(unsafe.Add(a, uint32(Fa)+12))
	qt = iG & 3
	if 2 <= uint32(qt) {
		goto g1
	}
	iI = iG & -4
	Fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iI)))))
	if Fe&1 != 0 {
		goto g2
	}
	eC = iI
g3:
	Fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eC)))))
	if Fg&1 != 0 {
		goto g4
	}
	qu = eC
g5:
	Fi = *(*int32)(unsafe.Add(a, uint32(qu+32)))
	bF = Fi
af:
	qv = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if qv != 0 {
		goto g6
	}
	iJ = 0
g7:
	if eB == 0 {
		iK = iJ
		goto bC
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(eB))) = Fp
	iK = iJ
	goto bC
gW:
	E4 = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	*(*int32)(unsafe.Add(a, uint32(eB))) = E4 | -2147483648
	goto gX
gZ:
	E6 = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+8))
	bF = E7
	goto af
g0:
	E9 = *(*int32)(unsafe.Add(a, uint32(aS)+360))
	bF = E9
	goto af
g1:
	if qt == 3 {
		goto gY
	}
	iH = iG & -4
	Fb = 0
	Fc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iH)))))
	if Fc&1 == Fb {
		bF = iH
		goto af
	}
	Fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iH)))))
	bF = Fd & -8
	goto af
g2:
	Ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iI)))))
	eC = Ff & -8
	goto g3
g4:
	Fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eC)))))
	qu = Fh & -8
	goto g5
g6:
	Fj = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	Fk = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	Fl = *(*int32)(unsafe.Add(a, uint32(bF)+52))
	eD = *(*int32)(unsafe.Add(a, uint32(Fl)+8))
	qw = 33
	qx = eD + qw
	qy = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	qz = qx + qy
	Fm = *(*int32)(unsafe.Add(a, uint32(eD)))
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(eD+32))))
	qA = 12
	m.StepsLeft = b - 1
	Fo = Fn6877(m, Fj, Fk, qz, qz+(Fm-(qy+int32(uint32(Fn)>>2)&qA))-qw, qx, qv, cV+qA)
	a = m.M
	b = m.StepsLeft
	iJ = Fo
	goto g7
fM:
	Fr = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+8))
	o = Fs
	goto ac
fN:
	Fu = *(*int32)(unsafe.Add(a, uint32(c)+448))
	o = Fu
	goto ac
fO:
	if qB == 3 {
		goto at
	}
	iM = iL & -4
	Fw = 0
	Fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iM)))))
	if Fx&1 == Fw {
		o = iM
		goto ac
	}
	Fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iM)))))
	o = Fy & -8
	goto ac
fP:
	FA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iN)))))
	eE = FA & -8
	goto fQ
fR:
	FC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE)))))
	qC = FC & -8
	goto fS
fT:
	b9 = 0
	goto N
fU:
	qD = cX + 32
	goto fV
fW:
	FJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cX+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(FJ)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		b9 = o
		goto N
	}
	FK = *(*int32)(unsafe.Add(a, uint32(cX)+32))
	FL = *(*int32)(unsafe.Add(a, uint32(FK)+4))
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	FN = *(*int32)(unsafe.Add(a, uint32(FM<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, FL, o, FN)
	a = m.M
	b = m.StepsLeft
	b9 = o
	goto N
fX:
	qK = qI
	goto fY
fZ:
	iQ = *(*int32)(unsafe.Add(a, uint32(qL)+76))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = iQ
	if iQ != 0 {
		goto g8
	}
g9:
	qN = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+12)) = uint8(qN)
	qO = qN
	goto f0
g8:
	qM = 0
	m.StepsLeft = b - 1
	Fn1154(m, iQ, 8495374, qM, aT+8, 31, qM)
	a = m.M
	b = m.StepsLeft
	goto g9
ha:
	qS = 0
	m.StepsLeft = b - 1
	Fn10874(m, qS, qS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	qP = iR + 32
	goto f2
f3:
	qQ = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	FY = *(*int32)(unsafe.Add(a, uint32(qQ)+3444))
	if FY == 0 {
		goto ha
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(qQ)+3440))
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	m.StepsLeft = b - 1
	Fn3524(m, F0, iO)
	a = m.M
	b = m.StepsLeft
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+12)))
	qR = F1
	goto f4
f5:
	ar = qT
	goto f6
f7:
	qW = 0
	c2 = qW
	c3 = qW
	goto aH
f8:
	Rq = *(*int64)(unsafe.Add(a, uint32(c)+1544))
	gt = Rq
	goto aI
hb:
	Ru = *(*int64)(unsafe.Add(a, uint32(c)+1544))
	gt = Ru
	goto aI
f9:
	iW = c + 1528
	aw = *(*int32)(unsafe.Add(a, uint32(eF)))
	if aw == 0 {
		goto P
	}
	cY = aw & -1048576
	F5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if F5 == 0 {
		goto hc
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(aw-8)))
	q1 = F6 & -4
hd:
	F7 = *(*int32)(unsafe.Add(a, uint32(q1)))
	F8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F7)+8))))
	if F8 != 0 {
		goto he
	}
	q2 = cY - -64
	Ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q2+int32(uint32(aw)>>6)&16380-256)))))
	q3 = int32(uint32(aw) >> 3)
	if int32(uint32(Ge)>>(uint(q3)%32))&1 != 0 {
		goto P
	}
	q4 = 1
	q5 = q3&131071 + q4
	Gf = 0
	Gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q2+int32(uint32(q5)>>3)&32764-256)))))
	if int32(uint32(Gg)>>(uint(q5)%32))&q4 == Gf {
		goto P
	}
	q6 = 7
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(aw&-4096)+4)))
	q7 = *(*int32)(unsafe.Add(a, uint32(Gh<<2)+uint32(_consts[27])))
	if uint32(q6) <= uint32(q7) {
		goto hf
	}
	q8 = q7
hg:
	m.StepsLeft = b - 1
	Fn3593(m, aw|q8)
	a = m.M
	b = m.StepsLeft
P:
	ax = *(*int32)(unsafe.Add(a, uint32(iW)))
	if ax == 0 {
		goto Q
	}
	cZ = ax & -1048576
	Gi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if Gi == 0 {
		goto hh
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	q9 = Gj & -4
hi:
	Gk = *(*int32)(unsafe.Add(a, uint32(q9)))
	Gl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Gk)+8))))
	if Gl != 0 {
		goto hj
	}
	ra = cZ - -64
	Gr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ra+int32(uint32(ax)>>6)&16380-256)))))
	rb = int32(uint32(ax) >> 3)
	if int32(uint32(Gr)>>(uint(rb)%32))&1 != 0 {
		goto Q
	}
	rc = 1
	rd = rb&131071 + rc
	Gs = 0
	Gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ra+int32(uint32(rd)>>3)&32764-256)))))
	if int32(uint32(Gt)>>(uint(rd)%32))&rc == Gs {
		goto Q
	}
	re = 7
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(ax&-4096)+4)))
	rf = *(*int32)(unsafe.Add(a, uint32(Gu<<2)+uint32(_consts[27])))
	if uint32(re) <= uint32(rf) {
		goto hk
	}
	rg = rf
hl:
	m.StepsLeft = b - 1
	Fn3593(m, ax|rg)
	a = m.M
	b = m.StepsLeft
Q:
	Gv = *(*int32)(unsafe.Add(a, uint32(eF)))
	Gw = *(*int32)(unsafe.Add(a, uint32(iW)))
	Gx = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	Gy = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	if base.B2i32(Gv == Gw)&base.B2i32(Gx == Gy) != 0 {
		goto hb
	}
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	rh = 32 - Gz
	goto ga
hc:
	q1 = cY + 32
	goto hd
he:
	F9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY+int32(uint32(aw)>>6)&16380-192)))))
	if int32(uint32(F9)>>(uint(int32(uint32(aw)>>3))%32))&1 != 0 {
		goto P
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(cY)+32))
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+4))
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(aw&-4096)+4)))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, Gb, aw, Gd)
	a = m.M
	b = m.StepsLeft
	goto P
hf:
	q8 = q6
	goto hg
hh:
	q9 = cZ + 32
	goto hi
hj:
	Gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ+int32(uint32(ax)>>6)&16380-192)))))
	if int32(uint32(Gm)>>(uint(int32(uint32(ax)>>3))%32))&1 != 0 {
		goto Q
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(cZ)+32))
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+4))
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(ax&-4096)+4)))
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, Go, ax, Gq)
	a = m.M
	b = m.StepsLeft
	goto Q
hk:
	rg = re
	goto hl
gc:
	Rs = *(*int64)(unsafe.Add(a, uint32(c)+1544))
	iZ = rm
	gs = Rs
	i0 = 1
	goto bz
gd:
	ro = int32(1) << (uint(32-GA) % 32)
	goto ge
bD:
	rk = i2
	iX = iX + 1
	iY = i3
	rl = i0
	mY = gs
	goto gb
gf:
	if rp&-2 != ar {
		goto bD
	}
	i4 = c + 1528
	ay = *(*int32)(unsafe.Add(a, uint32(eG)))
	if ay == 0 {
		goto R
	}
	c0 = ay & -1048576
	GB = *(*int32)(unsafe.Add(a, uint32(c0)))
	if GB == 0 {
		goto hm
	}
	GC = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	rq = GC & -4
hn:
	GD = *(*int32)(unsafe.Add(a, uint32(rq)))
	GE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(GD)+8))))
	if GE != 0 {
		goto ho
	}
	rr = c0 - -64
	GK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rr+int32(uint32(ay)>>6)&16380-256)))))
	rs = int32(uint32(ay) >> 3)
	if int32(uint32(GK)>>(uint(rs)%32))&1 != 0 {
		goto R
	}
	rt = 1
	ru = rs&131071 + rt
	GL = 0
	GM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rr+int32(uint32(ru)>>3)&32764-256)))))
	if int32(uint32(GM)>>(uint(ru)%32))&rt == GL {
		goto R
	}
	rv = 7
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(ay&-4096)+4)))
	rw = *(*int32)(unsafe.Add(a, uint32(GN<<2)+uint32(_consts[27])))
	if uint32(rv) <= uint32(rw) {
		goto hp
	}
	rx = rw
hq:
	m.StepsLeft = b - 1
	Fn3593(m, ay|rx)
	a = m.M
	b = m.StepsLeft
R:
	az = *(*int32)(unsafe.Add(a, uint32(i4)))
	if az == 0 {
		goto S
	}
	c1 = az & -1048576
	GO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if GO == 0 {
		goto hr
	}
	GP = *(*int32)(unsafe.Add(a, uint32(az-8)))
	ry = GP & -4
hs:
	GQ = *(*int32)(unsafe.Add(a, uint32(ry)))
	GR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(GQ)+8))))
	if GR != 0 {
		goto ht
	}
	rz = c1 - -64
	GX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rz+int32(uint32(az)>>6)&16380-256)))))
	rA = int32(uint32(az) >> 3)
	if int32(uint32(GX)>>(uint(rA)%32))&1 != 0 {
		goto S
	}
	rB = 1
	rC = rA&131071 + rB
	GY = 0
	GZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rz+int32(uint32(rC)>>3)&32764-256)))))
	if int32(uint32(GZ)>>(uint(rC)%32))&rB == GY {
		goto S
	}
	rD = 7
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(az&-4096)+4)))
	rE = *(*int32)(unsafe.Add(a, uint32(G2<<2)+uint32(_consts[27])))
	if uint32(rD) <= uint32(rE) {
		goto hu
	}
	rF = rE
hv:
	m.StepsLeft = b - 1
	Fn3593(m, az|rF)
	a = m.M
	b = m.StepsLeft
S:
	G3 = *(*int32)(unsafe.Add(a, uint32(eG)))
	G4 = *(*int32)(unsafe.Add(a, uint32(i4)))
	G5 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	G6 = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	if base.B2i32(G3 == G4)&base.B2i32(G5 == G6) == 0 {
		goto bD
	}
	rG = c + 1544
	goto gg
hm:
	rq = c0 + 32
	goto hn
ho:
	GF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0+int32(uint32(ay)>>6)&16380-192)))))
	if int32(uint32(GF)>>(uint(int32(uint32(ay)>>3))%32))&1 != 0 {
		goto R
	}
	GG = *(*int32)(unsafe.Add(a, uint32(c0)+32))
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+4))
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(ay&-4096)+4)))
	GJ = *(*int32)(unsafe.Add(a, uint32(GI<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, GH, ay, GJ)
	a = m.M
	b = m.StepsLeft
	goto R
hp:
	rx = rv
	goto hq
hr:
	ry = c1 + 32
	goto hs
ht:
	GS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c1+int32(uint32(az)>>6)&16380-192)))))
	if int32(uint32(GS)>>(uint(int32(uint32(az)>>3))%32))&1 != 0 {
		goto S
	}
	GT = *(*int32)(unsafe.Add(a, uint32(c1)+32))
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+4))
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(az&-4096)+4)))
	GW = *(*int32)(unsafe.Add(a, uint32(GV<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, GU, az, GW)
	a = m.M
	b = m.StepsLeft
	goto S
hu:
	rF = rD
	goto hv
fK:
	c2 = i5
	c3 = 0
	goto aH
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+1552)) = c5
	if c5 == 0 {
		goto bw
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+1624))
	Hx = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	zX = *(*int64)(unsafe.Add(a, uint32(Hx+24)))
	if zX&-4294967296 == -523986010112 {
		goto as
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(zX))+4))
	rQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1536)) = rQ
	if cW == 0 {
		goto hw
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c6)+32))
	rR = *(*int32)(unsafe.Add(a, uint32(c6)+36))
	Hz = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	eJ = *(*int32)(unsafe.Add(a, uint32(Hz)+8))
	rS = 33
	rT = eJ + rS
	rU = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	je = rT + rU
	HA = *(*int32)(unsafe.Add(a, uint32(eJ)))
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+32))))
	rV = je + (HA - (rU + int32(uint32(HB)>>2)&12)) - rS
	rW = c + 1536
	if je == rV {
		goto hx
	}
	c7 = rR
	s = je
	bI = eI
	rX = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if cb == -128 {
		eO = c7
		eP = bI
		goto aM
	}
	HC = base.B2i32(cb < 0)
	if cb < 0 {
		goto hz
	}
	rY = 15
hA:
	rZ = rX + rY&cb
	if cW-rT < rZ {
		eO = c7
		eP = bI
		goto aM
	}
	if cb < 0 {
		goto hB
	}
	eK = int32(uint32(cb&240) >> 4)
hC:
	switch eK {
	case 0:
		goto hD
	case 1:
		goto hE
	case 2:
		goto hF
	case 3:
		goto hG
	case 4:
		goto hH
	default:
		aU = c7
		aV = bI
	}
s:
	r8 = 1
	jk = s + r8
	if r8<<(uint(eK)%32)&482 != 0 {
		eN = jk
		goto bE
	}
	r9 = 3
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(eK<<(uint(r9)%32))+uint32(_consts[28]))))
	eM = base.I32_extend8_s(sa)
	if sa&r9 != 0 {
		goto hI
	}
	jm = jk
	si = eM
hJ:
	if uint32(eM-1) < 3 {
		eN = jm
		goto bE
	}
	jn = jm
	sj = si
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HT = int32(*(*int8)(unsafe.Add(a, uint32(jn))))
	if HT < 0 {
		goto hL
	}
	sk = 1
hM:
	sl = jn + sk
	HU = int32(*(*int8)(unsafe.Add(a, uint32(sl))))
	if HU < 0 {
		goto hN
	}
	sm = 1
hO:
	sn = sl + sm
	HV = int32(*(*int8)(unsafe.Add(a, uint32(sn))))
	if HV < 0 {
		goto hP
	}
	so = 1
hQ:
	sp = sn + so
	HW = int32(*(*int8)(unsafe.Add(a, uint32(sp))))
	if HW < 0 {
		goto hR
	}
	sq = 1
hS:
	sr = sp + sq
	ss = sj - 4
	if ss != 0 {
		jn = sr
		sj = ss
		goto hK
	}
	eN = sr
bE:
	if eN != rV {
		c7 = aU
		s = eN
		bI = aV
		rX = rZ
		goto hy
	}
	eO = aU
	eP = aV
aM:
	if rW != 0 {
		goto hT
	}
hU:
	HX = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	HY = *(*int32)(unsafe.Add(a, uint32(c)+1552))
	HZ = *(*int32)(unsafe.Add(a, uint32(c)+1624))
	st = HY
	su = HZ
	sv = HX
	sw = eP
hV:
	if ar == 0 {
		goto aG
	}
	if c3 == 0 {
		goto hW
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if H3 == 1 {
		goto hX
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(n)+760))
	H5 = *(*int32)(unsafe.Add(a, uint32(n)+756))
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+744)))
	sK = 32 - H6
	sL = int32(1) << (uint(sK) % 32)
	H7 = *(*int32)(unsafe.Add(a, uint32(n)+752))
	if H7 != 0 {
		goto hY
	}
	jv = 0
hZ:
	if uint32(sJ+H5) < uint32(int32(uint32(jv*3)>>2)) {
		cc = c2
		at = c3
		cd = ar
		goto T
	}
	sM = 2
	if uint32(sJ) < uint32(int32(uint32(jv)>>(uint(sM)%32))) {
		goto h0
	}
	sN = sL
h1:
	m.StepsLeft = b - 1
	H8 = Fn5650(m, bG, sN)
	a = m.M
	b = m.StepsLeft
	if H8 == 2 {
		goto aG
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+744)))
	sP = 32 - sO
	jw = *(*int32)(unsafe.Add(a, uint32(n)+752))
	jx = int32(uint32(ar) >> (uint(sO) % 32))
	sQ = 2
	jy = jw + jx<<(uint(sQ)%32)
	sR = *(*int32)(unsafe.Add(a, uint32(jy)))
	if uint32(sR) < uint32(sQ) {
		goto h2
	}
	sT = -1
	sU = jx
	sV = jy
	jz = 1
	sW = sR
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = 1
	*(*int32)(unsafe.Add(a, uint32(sV))) = sW | jA
	sX = *(*int32)(unsafe.Add(a, uint32(n)+752))
	jB = (sU + jz) & int32(int64(sT<<(uint(sP)%32))^int64(sT))
	jC = sX + jB<<2
	sY = *(*int32)(unsafe.Add(a, uint32(jC)))
	if uint32(jA) < uint32(sY) {
		sU = jB
		sV = jC
		jz = jz + jA
		sW = sY
		goto h3
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	cc = jC
	at = sX + int32(1)<<(uint(32-H9)%32)<<2 + jB*24
	cd = ar
T:
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = sv
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = sw
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = Hy
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = st
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(at))) = su
	Ia = *(*int32)(unsafe.Add(a, uint32(n)+756))
	*(*int32)(unsafe.Add(a, uint32(n)+756)) = Ia + 1
	Ib = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	Ic = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	*(*int32)(unsafe.Add(a, uint32(Ib))) = Ic
	eQ = at
	goto bx
h4:
	if bH != 0 {
		goto h5
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(c)+1624))
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+12))
	zW = *(*int64)(unsafe.Add(a, uint32(Hu+24)))
	if zW&-4294967296 == -523986010112 {
		goto as
	}
	rN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(zW))+60))
	if rN != 0 {
		goto h6
	}
	jd = 8637602
h7:
	m.StepsLeft = b - 1
	Hv = Fn1018(m, jd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Hw = Fn6724(m, g, jd, Hv)
	a = m.M
	b = m.StepsLeft
	c5 = Hw
	goto aL
fJ:
	if i8 == 2 {
		goto h8
	}
h9:
	if i8 == 1 {
		goto ia
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(ca)+48))
	if Hc == 0 {
		goto ib
	}
	He = *(*int32)(unsafe.Add(a, uint32(ca)+44))
	i9 = *(*int32)(unsafe.Add(a, uint32(He)+12))
	rI = i9 & 3
	if 2 <= uint32(rI) {
		goto ic
	}
	jb = i9 & -4
	Hi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jb)))))
	if Hi&1 != 0 {
		goto id
	}
	eH = jb
ie:
	Hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eH)))))
	if Hk&1 != 0 {
		goto ig
	}
	rJ = eH
ih:
	Hm = *(*int32)(unsafe.Add(a, uint32(rJ+32)))
	c4 = Hm
ag:
	Hn = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	zV = *(*int64)(unsafe.Add(a, uint32(Hn+24)))
	if zV&-4294967296 == -523986010112 {
		goto as
	}
	rK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(zV))+72))
	if rK == 0 {
		bH = i7
		goto bF
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(rK)))
	bH = Ho
bF:
	goto h4
ii:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
h8:
	G9 = *(*int32)(unsafe.Add(a, uint32(ca)+108))
	if G9 == 2 {
		bH = i7
		goto bF
	}
	goto h9
ia:
	Ha = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+8))
	c4 = Hb
	goto ag
ib:
	Hd = *(*int32)(unsafe.Add(a, uint32(ca)+360))
	c4 = Hd
	goto ag
ic:
	if rI == 3 {
		goto ii
	}
	ja = i9 & -4
	Hf = 0
	Hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ja)))))
	if Hg&1 == Hf {
		c4 = ja
		goto ag
	}
	Hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ja)))))
	c4 = Hh & -8
	goto ag
id:
	Hj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jb)))))
	eH = Hj & -8
	goto ie
ig:
	Hl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eH)))))
	rJ = Hl & -8
	goto ih
h5:
	Hp = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if Hp == 0 {
		goto ij
	}
	jc = bH + 2
	rL = 0
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rM = rL + 1
	Hr = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	if Hr != 0 {
		jc = jc + 2
		rL = rM
		goto ik
	}
	m.StepsLeft = b - 1
	Hs = Fn6721(m, g, bH, rM)
	a = m.M
	b = m.StepsLeft
	c5 = Hs
	goto aL
ij:
	m.StepsLeft = b - 1
	Hq = Fn6721(m, g, bH, 0)
	a = m.M
	b = m.StepsLeft
	c5 = Hq
	goto aL
h6:
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	if rO != 0 {
		goto il
	}
	rP = 8637602
im:
	jd = rP
	goto h7
il:
	rP = rO
	goto im
hw:
	st = c5
	su = c6
	sv = rQ
	sw = 0
	goto hV
hx:
	eO = rR
	eP = eI
	goto aM
hz:
	rY = 127
	goto hA
hD:
	jj = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if jj < 0 {
		goto in
	}
	r6 = jj
io:
	r7 = 1073741824
	aU = c7 + (r6 ^ r7) - r7
	aV = bI
	goto s
hF:
	r5 = bI + 1
	ji = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if 0 <= ji {
		aU = ji
		aV = r5
		goto s
	}
	HM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	HO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	aU = HM | (HN<<16 | ji&127<<24 | HO<<8)
	aV = r5
	goto s
hE:
	r4 = 1
	aU = r4
	aV = bI + r4
	goto s
hH:
	jg = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if jg < 0 {
		goto ip
	}
	r1 = jg
	r2 = 1
iq:
	r3 = eI + r1
	eL = s + 1 + r2
	jh = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	if 0 <= jh {
		aU = jh
		aV = r3
		goto s
	}
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+3)))
	HK = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+1)))
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+2)))
	aU = HJ | (HK<<16 | jh&127<<24 | HL<<8)
	aV = r3
	goto s
hG:
	jf = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if jf < 0 {
		goto ir
	}
	r0 = jf
is:
	aU = 1
	aV = r0 + eI
	goto s
hB:
	eK = 8
	goto hC
ir:
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	r0 = HD | (HE<<16 | jf&127<<24 | HF<<8)
	goto is
ip:
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	r1 = HG | (HH<<16 | jg&127<<24 | HI<<8)
	r2 = 4
	goto iq
in:
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	r6 = HP | (HQ<<16 | jj&127<<24 | HR<<8)
	goto io
hI:
	jl = jk
	sb = eM
	sc = eM & 3
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sd = 1
	se = sb - sd
	HS = int32(*(*int8)(unsafe.Add(a, uint32(jl))))
	if HS < 0 {
		goto iu
	}
	sf = sd
iv:
	sg = jl + sf
	sh = sc - 1
	if sh != 0 {
		jl = sg
		sb = se
		sc = sh
		goto it
	}
	jm = sg
	si = se
	goto hJ
iu:
	sf = 4
	goto iv
hL:
	sk = 4
	goto hM
hN:
	sm = 4
	goto hO
hP:
	so = 4
	goto hQ
hR:
	sq = 4
	goto hS
hT:
	*(*int32)(unsafe.Add(a, uint32(rW))) = eO
	goto hU
hW:
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	m.StepsLeft = b - 1
	H1 = Fn5650(m, bG, int32(1)<<(uint(32-H0)%32))
	a = m.M
	b = m.StepsLeft
	if H1 == 2 {
		goto aG
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+744)))
	sy = 32 - sx
	jo = *(*int32)(unsafe.Add(a, uint32(n)+752))
	jp = int32(uint32(ar) >> (uint(sx) % 32))
	sz = 2
	jq = jo + jp<<(uint(sz)%32)
	sA = *(*int32)(unsafe.Add(a, uint32(jq)))
	if uint32(sA) < uint32(sz) {
		goto iw
	}
	sC = -1
	sD = jp
	sE = jq
	jr = 1
	sF = sA
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = 1
	*(*int32)(unsafe.Add(a, uint32(sE))) = sF | js
	sG = *(*int32)(unsafe.Add(a, uint32(n)+752))
	jt = (sD + jr) & int32(int64(sC<<(uint(sy)%32))^int64(sC))
	ju = sG + jt<<2
	sH = *(*int32)(unsafe.Add(a, uint32(ju)))
	if uint32(js) < uint32(sH) {
		sD = jt
		sE = ju
		jr = jr + js
		sF = sH
		goto ix
	}
	H2 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	cc = ju
	at = sG + int32(1)<<(uint(32-H2)%32)<<2 + jt*24
	cd = ar
	goto T
iw:
	if jo != 0 {
		goto iy
	}
	sB = 0
iz:
	cc = jq
	at = jo + sB<<2 + jp*24
	cd = ar
	goto T
iy:
	sB = int32(1) << (uint(sy) % 32)
	goto iz
hX:
	H4 = *(*int32)(unsafe.Add(a, uint32(n)+760))
	sI = 1
	*(*int32)(unsafe.Add(a, uint32(n)+760)) = H4 - sI
	cc = c2
	at = c3
	cd = ar | sI
	goto T
hY:
	jv = sL
	goto hZ
h0:
	sN = sM << (uint(sK) % 32)
	goto h1
h2:
	if jw != 0 {
		goto iA
	}
	sS = 0
iB:
	cc = jy
	at = jw + sS<<2 + jx*24
	cd = ar
	goto T
iA:
	sS = int32(1) << (uint(sP) % 32)
	goto iB
fx:
	Ij = *(*int32)(unsafe.Add(a, uint32(in)+4))
	s0 = Ij
	goto fy
fz:
	Ik = *(*int32)(unsafe.Add(a, uint32(jD)+792))
	*(*int32)(unsafe.Add(a, uint32(jD)+792)) = Ik - 1
	goto fA
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if tl == 2 {
		goto iC
	}
iD:
	if tl == 1 {
		goto iE
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if Jf == 0 {
		goto iF
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(c)+132))
	jS = *(*int32)(unsafe.Add(a, uint32(Jh)+12))
	tm = jS & 3
	if 2 <= uint32(tm) {
		goto iG
	}
	jU = jS & -4
	Jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jU)))))
	if Jl&1 != 0 {
		goto iH
	}
	eV = jU
iI:
	Jn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eV)))))
	if Jn&1 != 0 {
		goto iJ
	}
	tn = eV
iK:
	Jp = *(*int32)(unsafe.Add(a, uint32(tn+32)))
	da = Jp
ah:
	Jq = *(*int32)(unsafe.Add(a, uint32(da)+12))
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)))
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	to = Js + 4
iL:
	Ju = *(*int32)(unsafe.Add(a, uint32(to)))
	tp = *(*int32)(unsafe.Add(a, uint32(Ju)+296))
	if gG&1 != 0 {
		goto iM
	}
	tO = 0
	if m7 == tO {
		kb = tO
		goto bH
	}
iN:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aI == 0 {
		goto C
	}
	eY = aI & -1048576
	Kk = *(*int32)(unsafe.Add(a, uint32(eY)))
	if Kk != 0 {
		goto C
	}
	tP = *(*int32)(unsafe.Add(a, uint32(eY)+32))
	Kl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tP)+8))))
	if Kl != 0 {
		goto iO
	}
	tQ = eY - -64
	Kq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tQ+int32(uint32(aI)>>6)&16380-256)))))
	tR = int32(uint32(aI) >> 3)
	if int32(uint32(Kq)>>(uint(tR)%32))&1 != 0 {
		goto C
	}
	tS = 1
	tT = tR&131071 + tS
	Kr = 0
	Ks = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tQ+int32(uint32(tT)>>3)&32764-256)))))
	if int32(uint32(Ks)>>(uint(tT)%32))&tS == Kr {
		goto C
	}
	tU = 7
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(aI&-4096)+4)))
	tV = *(*int32)(unsafe.Add(a, uint32(Kt<<2)+uint32(_consts[27])))
	if uint32(tU) <= uint32(tV) {
		goto iP
	}
	tW = tV
iQ:
	j6 = aI | tW
	j7 = 0
	Ku = m.G0
	aX = Ku - 16
	m.G0 = aX
	*(*uint8)(unsafe.Add(a, uint32(aX)+12)) = uint8(j7)
	*(*uint8)(unsafe.Add(a, uint32(aX)+8)) = uint8(j7)
	Kv = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(Kv+172)))
	if tX != 0 {
		goto iR
	}
	t0 = j7
iS:
	j9 = j6 & -1048576
	Kw = *(*int32)(unsafe.Add(a, uint32(j9)))
	if Kw == 0 {
		goto iT
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(j6&-8-8)))
	t1 = Kx & -4
iU:
	Ky = *(*int32)(unsafe.Add(a, uint32(t1)))
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+12))
	if Kz != 1 {
		goto iV
	}
	t3 = t0
iW:
	if t3 == 0 {
		goto bI
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if ka == 0 {
		goto bI
	}
	KE = 8
	KF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ka)+8))))
	KG = KF - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ka)+8)), uint32(KG))
bI:
	m.G0 = aX + 16
C:
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	switch KH {
	case 0:
		goto ai
	case 1:
		goto iX
	case 2:
		goto iY
	default:
		goto a
	}
fB:
	if s1 != 2 {
		goto bJ
	}
	Il = *(*int32)(unsafe.Add(a, uint32(am)+108))
	if Il != 2 {
		goto bJ
	}
	s3 = 0
	Im = m.G0
	bc = Im - 16
	m.G0 = bc
	c9 = c + 132
	In = *(*int32)(unsafe.Add(a, uint32(c9)))
	Io = *(*int32)(unsafe.Add(a, uint32(c9)+20))
	Ip = *(*int32)(unsafe.Add(a, uint32(c9)+40))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = s3
	*(*int64)(unsafe.Add(a, uint32(bc)+4)) = 1
	s4 = *(*int32)(unsafe.Add(a, uint32(Ip)+96))
	Iq = *(*int32)(unsafe.Add(a, uint32(s4)+288))
	Ir = *(*int32)(unsafe.Add(a, uint32(s4)+292))
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+148))
	m.StepsLeft = b - 1
	It = Fn7340(m, Iq, 1, Io, Is, bc+4)
	a = m.M
	b = m.StepsLeft
	if It != 0 {
		goto iZ
	}
	jE = s3
i0:
	s5 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if s5 != 1 {
		goto i1
	}
i2:
	if jE == 0 {
		goto i3
	}
	s8 = jE
i4:
	m.G0 = bc + 16
	tk = s8
	goto bG
bJ:
	s9 = 0
	ID = *(*int32)(unsafe.Add(a, uint32(am)+12))
	switch ID - 1 {
	case 0:
		goto i5
	case 1:
		goto i6
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
iZ:
	Iu = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Iv = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	Iw = Fn6724(m, In, Iu, Iv)
	a = m.M
	b = m.StepsLeft
	jE = Iw
	goto i0
i1:
	m.StepsLeft = b - 1
	Fn1062(m, s5)
	a = m.M
	b = m.StepsLeft
	goto i2
i3:
	R = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(R)+1100)) = 0
	jF = R + 1104
	Ix = *(*int32)(unsafe.Add(a, uint32(R)+1104))
	if jF == Ix {
		goto i7
	}
i8:
	*(*int64)(unsafe.Add(a, uint32(R)+1120)) = -523986010112
	jH = R + 1128
	Iy = *(*int32)(unsafe.Add(a, uint32(R)+1128))
	if jH == Iy {
		goto i9
	}
ja:
	*(*int32)(unsafe.Add(a, uint32(R)+1140)) = 0
	Iz = *(*int32)(unsafe.Add(a, uint32(c9)))
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)+112))
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[29])))
	IC = *(*int32)(unsafe.Add(a, uint32(IB)+448))
	s8 = IC
	goto i4
i7:
	*(*int64)(unsafe.Add(a, uint32(R)+1120)) = -523986010112
	jG = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(R)+1104)) = jG + 3936
	s6 = *(*int32)(unsafe.Add(a, uint32(jG)+3940))
	*(*int32)(unsafe.Add(a, uint32(R)+1108)) = s6
	*(*int32)(unsafe.Add(a, uint32(s6))) = jF
	*(*int32)(unsafe.Add(a, uint32(jG)+3940)) = jF
	goto i8
i9:
	*(*int32)(unsafe.Add(a, uint32(R)+1140)) = 0
	jI = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(R)+1128)) = jI + 3816
	s7 = *(*int32)(unsafe.Add(a, uint32(jI)+3820))
	*(*int32)(unsafe.Add(a, uint32(R)+1132)) = s7
	*(*int32)(unsafe.Add(a, uint32(s7))) = jH
	*(*int32)(unsafe.Add(a, uint32(jI)+3820)) = jH
	goto ja
aN:
	if jQ != 0 {
		goto jb
	}
	tj = 0
jc:
	tk = tj
	goto bG
bK:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	jQ = jP
	goto aN
i5:
	I1 = *(*int32)(unsafe.Add(a, uint32(am)+24))
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+8))
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(I2)+40)))
	jP = int32(uint32(I3&4) >> 2)
	goto aO
i6:
	IE = *(*int32)(unsafe.Add(a, uint32(am)+108))
	if IE != 1 {
		jP = s9
		goto aO
	}
	IF = *(*int32)(unsafe.Add(a, uint32(am)+48))
	switch IF {
	case 0:
		goto jd
	case 1:
		goto je
	default:
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(am)+44))
	jM = *(*int32)(unsafe.Add(a, uint32(IQ)+12))
	tg = jM & 3
	if 2 <= uint32(tg) {
		goto jf
	}
	jO = jM & -4
	IU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jO)))))
	if IU&1 != 0 {
		goto jg
	}
	eT = jO
jh:
	IW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT)))))
	if IW&1 != 0 {
		goto ji
	}
	th = eT
jj:
	IY = *(*int32)(unsafe.Add(a, uint32(th+32)))
	eU = IY
aP:
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+40)))
	jQ = int32(uint32(I0&4) >> 2)
	goto aN
jd:
	IZ = *(*int32)(unsafe.Add(a, uint32(am)+360))
	eU = IZ
	goto aP
je:
	IG = *(*int32)(unsafe.Add(a, uint32(am)+44))
	ta = *(*int32)(unsafe.Add(a, uint32(IG)+12))
	if ta&2 != 0 {
		jP = s9
		goto aO
	}
	jJ = ta & -4
	IH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jJ)))))
	if IH&1 != 0 {
		goto jk
	}
	eS = jJ
jl:
	IJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eS)))))
	if IJ&1 != 0 {
		goto jm
	}
	tb = eS
jn:
	tc = *(*int32)(unsafe.Add(a, uint32(tb+32)))
	jK = *(*int32)(unsafe.Add(a, uint32(tc)+48))
	if jK == 0 {
		goto bK
	}
	IL = *(*int32)(unsafe.Add(a, uint32(tc)+52))
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+8))
	td = *(*int32)(unsafe.Add(a, uint32(IM)+20))
	IN = *(*int32)(unsafe.Add(a, uint32(jK)))
	if uint32(IN) <= uint32(td) {
		goto bK
	}
	te = jK + 8
	if te != 0 {
		goto jo
	}
	jL = 4
jp:
	if jL != 0 {
		goto jq
	}
	tf = 4
jr:
	IO = *(*int32)(unsafe.Add(a, uint32(td<<2+tf)))
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(IO&-8)+4)))
	jQ = base.B2i32(IP != 14)
	goto aN
jk:
	II = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jJ)))))
	eS = II & -8
	goto jl
jm:
	IK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eS)))))
	tb = IK & -8
	goto jn
jo:
	jL = te
	goto jp
jq:
	tf = jL
	goto jr
js:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
jf:
	if tg == 3 {
		goto js
	}
	jN = jM & -4
	IR = 0
	IS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jN)))))
	if IS&1 == IR {
		eU = jN
		goto aP
	}
	IT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jN)))))
	eU = IT & -8
	goto aP
jg:
	IV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jO)))))
	eT = IV & -8
	goto jh
ji:
	IX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT)))))
	th = IX & -8
	goto jj
jb:
	I4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	switch I4 - 1 {
	case 0:
		goto jt
	case 1:
		goto ju
	default:
		goto b
	}
aQ:
	zY = *(*int64)(unsafe.Add(a, uint32(jR+40)))
	if zY&-4294967296 != -523986010112 {
		goto jv
	}
	ti = 0
jw:
	tj = ti
	goto jc
jt:
	I9 = *(*int32)(unsafe.Add(a, uint32(am)+24))
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+44))
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja-16)))
	jR = Jb
	goto aQ
ju:
	I5 = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if I5 != 1 {
		I8 = *(*int32)(unsafe.Add(a, uint32(am)+344))
		jR = I8
		goto aQ
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(am)+44))
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)+12))
	jR = I7 & -4
	goto aQ
jv:
	ti = base.I32_wrap_i64(zY)
	goto jw
jx:
	Jt = *(*int32)(unsafe.Add(a, uint32(c)+172))
	to = Jt + 12
	goto iL
iC:
	Jc = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if Jc == 2 {
		goto jx
	}
	goto iD
iE:
	Jd = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+8))
	da = Je
	goto ah
iF:
	Jg = *(*int32)(unsafe.Add(a, uint32(c)+448))
	da = Jg
	goto ah
iG:
	if tm == 3 {
		goto at
	}
	jT = jS & -4
	Ji = 0
	Jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jT)))))
	if Jj&1 == Ji {
		da = jT
		goto ah
	}
	Jk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jT)))))
	da = Jk & -8
	goto ah
iH:
	Jm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jU)))))
	eV = Jm & -8
	goto iI
iJ:
	Jo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eV)))))
	tn = Jo & -8
	goto iK
aR:
	m.StepsLeft = b - 1
	LD = Fn6593(m, c+88)
	a = m.M
	b = m.StepsLeft
	kn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if kn == 0 {
		goto t
	}
	uj = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if base.B2i32(kn != 2)|base.B2i32(uj != 1) == 0 {
		goto jy
	}
	switch kn - 1 {
	case 0:
		goto aj
	case 1:
		goto jz
	default:
		goto b
	}
bH:
	kc = 0
	y = c + 88
	KS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	switch KS - 1 {
	case 0:
		goto jA
	case 1:
		goto jB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aH == 0 {
		goto D
	}
	eW = aH & -1048576
	Jv = *(*int32)(unsafe.Add(a, uint32(eW)))
	if Jv != 0 {
		goto D
	}
	tq = *(*int32)(unsafe.Add(a, uint32(eW)+32))
	Jw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tq)+8))))
	if Jw != 0 {
		goto jC
	}
	tr = eW - -64
	JB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tr+int32(uint32(aH)>>6)&16380-256)))))
	ts = int32(uint32(aH) >> 3)
	if int32(uint32(JB)>>(uint(ts)%32))&1 != 0 {
		goto D
	}
	tt = 1
	tu = ts&131071 + tt
	JC = 0
	JD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tr+int32(uint32(tu)>>3)&32764-256)))))
	if int32(uint32(JD)>>(uint(tu)%32))&tt == JC {
		goto D
	}
	tv = 7
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(aH&-4096)+4)))
	tw = *(*int32)(unsafe.Add(a, uint32(JE<<2)+uint32(_consts[27])))
	if uint32(tv) <= uint32(tw) {
		goto jD
	}
	tx = tw
jE:
	jV = aH | tx
	jW = 0
	JF = m.G0
	aW = JF - 16
	m.G0 = aW
	*(*uint8)(unsafe.Add(a, uint32(aW)+12)) = uint8(jW)
	*(*uint8)(unsafe.Add(a, uint32(aW)+8)) = uint8(jW)
	JG = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(JG+172)))
	if ty != 0 {
		goto jF
	}
	tB = jW
jG:
	jY = jV & -1048576
	JH = *(*int32)(unsafe.Add(a, uint32(jY)))
	if JH == 0 {
		goto jH
	}
	JI = *(*int32)(unsafe.Add(a, uint32(jV&-8-8)))
	tC = JI & -4
jI:
	JJ = *(*int32)(unsafe.Add(a, uint32(tC)))
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+12))
	if JK != 1 {
		goto jJ
	}
	tE = tB
jK:
	if tE == 0 {
		goto bL
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if jZ == 0 {
		goto bL
	}
	JP = 8
	JQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jZ)+8))))
	JR = JQ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(jZ)+8)), uint32(JR))
bL:
	m.G0 = aW + 16
D:
	JS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	JT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	JU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	JV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ce = c + 88
	j0 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	tG = 1
	if uint32(j0-tG) <= uint32(tG) {
		goto jL
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	Jx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW+int32(uint32(aH)>>6)&16380-192)))))
	if int32(uint32(Jx)>>(uint(int32(uint32(aH)>>3))%32))&1 != 0 {
		goto D
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(tq)+4))
	Jz = int32(*(*uint8)(unsafe.Add(a, uint32(aH&-4096)+4)))
	JA = *(*int32)(unsafe.Add(a, uint32(Jz<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, Jy, aH, JA)
	a = m.M
	b = m.StepsLeft
	goto D
jD:
	tx = tv
	goto jE
jF:
	jX = *(*int32)(unsafe.Add(a, uint32(ty)+76))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = jX
	if jX != 0 {
		goto jM
	}
jN:
	tA = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+12)) = uint8(tA)
	tB = tA
	goto jG
jM:
	tz = 0
	m.StepsLeft = b - 1
	Fn1154(m, jX, 8495374, tz, aW+8, 31, tz)
	a = m.M
	b = m.StepsLeft
	goto jN
jO:
	tF = 0
	m.StepsLeft = b - 1
	Fn10874(m, tF, tF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jH:
	tC = jY + 32
	goto jI
jJ:
	tD = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	JL = *(*int32)(unsafe.Add(a, uint32(tD)+3444))
	if JL == 0 {
		goto jO
	}
	JM = *(*int32)(unsafe.Add(a, uint32(tD)+3440))
	JN = *(*int32)(unsafe.Add(a, uint32(JM)))
	m.StepsLeft = b - 1
	Fn3524(m, JN, jV)
	a = m.M
	b = m.StepsLeft
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+12)))
	tE = JO
	goto jK
jP:
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	tK = *(*int32)(unsafe.Add(a, uint32(c)+512))
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+516))
	if tK == Ke {
		goto jQ
	}
	tL = tK
jR:
	j4 = tL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = j4
	if j4 == 0 {
		goto n
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Ki = *(*int32)(unsafe.Add(a, uint32(c)+508))
	tM = 56
	as = Ki + j4*tM
	j5 = as - 20
	z0 = 0
	*(*int64)(unsafe.Add(a, uint32(j5))) = z0
	*(*uint8)(unsafe.Add(a, uint32(as-24))) = uint8(Kc)
	*(*int32)(unsafe.Add(a, uint32(as-28))) = tp
	*(*int64)(unsafe.Add(a, uint32(as-36))) = z0
	*(*int32)(unsafe.Add(a, uint32(as-40))) = Kh
	*(*int32)(unsafe.Add(a, uint32(as-44))) = JS
	*(*int32)(unsafe.Add(a, uint32(as-48))) = JT
	*(*int32)(unsafe.Add(a, uint32(as-52))) = JU
	*(*int32)(unsafe.Add(a, uint32(as-tM))) = JV
	tN = 0
	*(*uint8)(unsafe.Add(a, uint32(j5)+8)) = uint8(tN)
	if bX == tN {
		goto jS
	}
jT:
	*(*int32)(unsafe.Add(a, uint32(as-4))) = ao
	*(*int32)(unsafe.Add(a, uint32(as-8))) = Kd
	goto iN
jL:
	if j0 == 2 {
		goto jU
	}
jV:
	if j0 == 1 {
		goto jW
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(ce)+48))
	if JZ == 0 {
		goto jX
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(ce)+44))
	j1 = *(*int32)(unsafe.Add(a, uint32(J1)+12))
	tH = j1 & 3
	if 2 <= uint32(tH) {
		goto jY
	}
	j3 = j1 & -4
	J5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j3)))))
	if J5&1 != 0 {
		goto jZ
	}
	eX = j3
j0:
	J7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eX)))))
	if J7&1 != 0 {
		goto j1
	}
	tI = eX
j2:
	J9 = *(*int32)(unsafe.Add(a, uint32(tI+32)))
	db = J9
ak:
	Ka = *(*int32)(unsafe.Add(a, uint32(db)+12))
	zZ = *(*int64)(unsafe.Add(a, uint32(Ka+24)))
	if zZ&-4294967296 == -523986010112 {
		goto j3
	}
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(zZ))+104)))
	tJ = Kb
j4:
	Kc = tJ & 1
	goto jP
j3:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
j5:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
jU:
	JW = *(*int32)(unsafe.Add(a, uint32(ce)+108))
	if JW == 2 {
		tJ = 0
		goto j4
	}
	goto jV
jW:
	JX = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+8))
	db = JY
	goto ak
jX:
	J0 = *(*int32)(unsafe.Add(a, uint32(ce)+360))
	db = J0
	goto ak
jY:
	if tH == 3 {
		goto j5
	}
	j2 = j1 & -4
	J2 = 0
	J3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j2)))))
	if J3&1 == J2 {
		db = j2
		goto ak
	}
	J4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j2)))))
	db = J4 & -8
	goto ak
jZ:
	J6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j3)))))
	eX = J6 & -8
	goto j0
j1:
	J8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eX)))))
	tI = J8 & -8
	goto j2
jQ:
	m.StepsLeft = b - 1
	Kf = Fn5651(m, ah)
	a = m.M
	b = m.StepsLeft
	if Kf == 0 {
		i = c
		aA = c8
		aB = j
		aC = k
		goto j
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+512))
	tL = Kg
	goto jR
jS:
	*(*int32)(unsafe.Add(a, uint32(j5))) = t
	*(*uint8)(unsafe.Add(a, uint32(as-16))) = uint8(aD)
	Kj = 1
	*(*uint8)(unsafe.Add(a, uint32(as-12))) = uint8(Kj)
	goto jT
iO:
	Km = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eY+int32(uint32(aI)>>6)&16380-192)))))
	if int32(uint32(Km)>>(uint(int32(uint32(aI)>>3))%32))&1 != 0 {
		goto C
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(tP)+4))
	Ko = int32(*(*uint8)(unsafe.Add(a, uint32(aI&-4096)+4)))
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, Kn, aI, Kp)
	a = m.M
	b = m.StepsLeft
	goto C
iP:
	tW = tU
	goto iQ
iR:
	j8 = *(*int32)(unsafe.Add(a, uint32(tX)+76))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = j8
	if j8 != 0 {
		goto j6
	}
j7:
	tZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+12)) = uint8(tZ)
	t0 = tZ
	goto iS
j6:
	tY = 0
	m.StepsLeft = b - 1
	Fn1154(m, j8, 8495374, tY, aX+8, 31, tY)
	a = m.M
	b = m.StepsLeft
	goto j7
j8:
	t4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, t4, t4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	t1 = j9 + 32
	goto iU
iV:
	t2 = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	KA = *(*int32)(unsafe.Add(a, uint32(t2)+3444))
	if KA == 0 {
		goto j8
	}
	KB = *(*int32)(unsafe.Add(a, uint32(t2)+3440))
	KC = *(*int32)(unsafe.Add(a, uint32(KB)))
	m.StepsLeft = b - 1
	Fn3524(m, KC, j6)
	a = m.M
	b = m.StepsLeft
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+12)))
	t3 = KD
	goto iW
ai:
	eZ = 1
	if gG&eZ != 0 {
		e6 = eZ
		km = eZ
		goto aR
	}
	kb = eZ
	goto bH
iX:
	KR = *(*int32)(unsafe.Add(a, uint32(h)))
	if KR != 1 {
		goto ai
	}
	bi = q
	bj = g
	a0 = r
	bk = h
	p = c
	bl = v
	a1 = j
	bm = w
	a2 = k
	goto m
iY:
	KI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	KJ = *(*int32)(unsafe.Add(a, uint32(g)+112))
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+340))
	t5 = *(*int32)(unsafe.Add(a, uint32(KK)+8))
	if t5 != 0 {
		goto j9
	}
ka:
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if KN != 1 {
		bi = q
		bj = g
		a0 = r
		bk = h
		p = c
		bl = v
		a1 = j
		bm = w
		a2 = k
		goto m
	}
	KO = *(*int32)(unsafe.Add(a, uint32(g)+112))
	KP = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[29])))
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+1628))
	if KI != KQ {
		bi = q
		bj = g
		a0 = r
		bk = h
		p = c
		bl = v
		a1 = j
		bm = w
		a2 = k
		goto m
	}
	goto ai
j9:
	KL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	KM = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, KL, tp)
	a = m.M
	b = m.StepsLeft
	if KM == 0 {
		goto ai
	}
	goto ka
aS:
	if kk == 0 {
		e6 = kb
		km = kc
		goto aR
	}
	ue = 0
	Lj = m.G0
	bJ = Lj - 16
	m.G0 = bJ
	uf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	switch uf - 1 {
	case 0:
		goto kb
	case 1:
		goto kc
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	kk = kj
	goto aS
jA:
	Lg = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)+8))
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(Lh)+40)))
	kj = int32(uint32(Li&4) >> 2)
	goto aT
jB:
	KT = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if KT != 1 {
		kj = kc
		goto aT
	}
	KU = *(*int32)(unsafe.Add(a, uint32(y)+48))
	switch KU {
	case 0:
		goto kd
	case 1:
		goto ke
	default:
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(y)+44))
	kg = *(*int32)(unsafe.Add(a, uint32(K5)+12))
	uc = kg & 3
	if 2 <= uint32(uc) {
		goto kf
	}
	ki = kg & -4
	K9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ki)))))
	if K9&1 != 0 {
		goto kg
	}
	e1 = ki
kh:
	Lb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e1)))))
	if Lb&1 != 0 {
		goto ki
	}
	ud = e1
kj:
	Ld = *(*int32)(unsafe.Add(a, uint32(ud+32)))
	e2 = Ld
aU:
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+40)))
	kk = int32(uint32(Lf&4) >> 2)
	goto aS
kd:
	Le = *(*int32)(unsafe.Add(a, uint32(y)+360))
	e2 = Le
	goto aU
ke:
	KV = *(*int32)(unsafe.Add(a, uint32(y)+44))
	t6 = *(*int32)(unsafe.Add(a, uint32(KV)+12))
	if t6&2 != 0 {
		kj = kc
		goto aT
	}
	kd = t6 & -4
	KW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kd)))))
	if KW&1 != 0 {
		goto kk
	}
	e0 = kd
kl:
	KY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e0)))))
	if KY&1 != 0 {
		goto km
	}
	t7 = e0
kn:
	t8 = *(*int32)(unsafe.Add(a, uint32(t7+32)))
	ke = *(*int32)(unsafe.Add(a, uint32(t8)+48))
	if ke == 0 {
		goto bM
	}
	K0 = *(*int32)(unsafe.Add(a, uint32(t8)+52))
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(K1)+20))
	K2 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if uint32(K2) <= uint32(t9) {
		goto bM
	}
	ua = ke + 8
	if ua != 0 {
		goto ko
	}
	kf = 4
kp:
	if kf != 0 {
		goto kq
	}
	ub = 4
kr:
	K3 = *(*int32)(unsafe.Add(a, uint32(t9<<2+ub)))
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(K3&-8)+4)))
	kk = base.B2i32(K4 != 14)
	goto aS
kk:
	KX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kd)))))
	e0 = KX & -8
	goto kl
km:
	KZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e0)))))
	t7 = KZ & -8
	goto kn
ko:
	kf = ua
	goto kp
kq:
	ub = kf
	goto kr
ks:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
kf:
	if uc == 3 {
		goto ks
	}
	kh = kg & -4
	K6 = 0
	K7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kh)))))
	if K7&1 == K6 {
		e2 = kh
		goto aU
	}
	K8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kh)))))
	e2 = K8 & -8
	goto aU
kg:
	La = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ki)))))
	e1 = La & -8
	goto kh
ki:
	Lc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e1)))))
	ud = Lc & -8
	goto kj
kt:
	e6 = kb
	km = kl
	goto aR
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	ug = 16
	z1 = *(*int64)(unsafe.Add(a, uint32(dc+ug)))
	z2 = *(*int64)(unsafe.Add(a, uint32(e3+ug)))
	if (z1^z2)&4294935319 != 0 {
		kl = ue
		goto bN
	}
	if base.B2i32(z1&z2&32 == 0) == 0 {
		goto ku
	}
kv:
	if uf != 2 {
		goto kw
	}
	ui = *(*int32)(unsafe.Add(a, uint32(y)+48))
	Lw = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if Lw == 1 {
		goto kx
	}
	if ui != 1 {
		goto bO
	}
ky:
	LA = *(*int32)(unsafe.Add(a, uint32(y)+44))
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+12))
	e4 = LB & -4
	e5 = dc
aW:
	kl = base.B2i32(e4 == e5)
bN:
	m.G0 = bJ + 16
	goto kt
kb:
	Lo = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)+44))
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp-16)))
	e3 = Lq
	goto aV
kc:
	Lk = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if Lk != 1 {
		Ln = *(*int32)(unsafe.Add(a, uint32(y)+344))
		e3 = Ln
		goto aV
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(y)+44))
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+12))
	e3 = Lm & -4
	goto aV
ku:
	uh = 32
	Lr = *(*int32)(unsafe.Add(a, uint32(e3+uh)))
	Ls = *(*int32)(unsafe.Add(a, uint32(dc+uh)))
	if Lr != Ls {
		kl = ue
		goto bN
	}
	goto kv
kw:
	Lt = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)+44))
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu-16)))
	e4 = Lv
	e5 = dc
	goto aW
bO:
	LC = *(*int32)(unsafe.Add(a, uint32(y)+344))
	e4 = LC
	e5 = dc
	goto aW
kx:
	switch ui {
	case 0, 7:
	case 1:
		goto ky
	default:
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = c + 132
	Lx = *(*int32)(unsafe.Add(a, uint32(y)+36))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = Lx
	m.StepsLeft = b - 1
	Ly = Fn4959(m, c+208, bJ)
	a = m.M
	b = m.StepsLeft
	Lz = *(*int32)(unsafe.Add(a, uint32(Q)))
	e4 = Ly
	e5 = Lz
	goto aW
t:
	kM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if kM == ao {
		kW = kM
		goto bP
	}
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if Mk != 0 {
		kW = kM
		goto bP
	}
	Ml = m.G0
	fk = Ml - 16
	m.G0 = fk
	fl = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	if fl != 0 {
		goto kz
	}
kA:
	m.G0 = fk + 16
	MH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kW = MH
bP:
	if kW == ao {
		goto kB
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	MJ = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if MJ == 0 {
		k3 = kX
		goto aX
	}
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+32)))
	ML = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if (MK^-1)&base.B2i32(ML != 0)|base.B2i32(kX&255 == 2) != 0 {
		k3 = kX
		goto aX
	}
	MM = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if MM == 0 {
		goto kC
	}
	vi = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	m.StepsLeft = b - 1
	MO = Fn1018(m, vi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vj = Fn6724(m, g, vi, MO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vj
	if vj == 0 {
		i = c
		aA = c8
		aB = j
		aC = k
		goto j
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kY
	vk = *(*int32)(unsafe.Add(a, uint32(h)))
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	MQ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+1636)) = 77309411328
	*(*int32)(unsafe.Add(a, uint32(c)+1628)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = 25487744
	*(*int32)(unsafe.Add(a, uint32(c)+1632)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = MQ
	if kY == 0 {
		goto n
	}
	vl = base.B2i32(vk == 0) | base.B2i32(MP != 1)
	if vl != 0 {
		goto kD
	}
	vm = vk
kE:
	aZ = kY
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	if uint32(vm) <= uint32(fp) {
		goto kG
	}
	MR = *(*int32)(unsafe.Add(a, uint32(c)+1640))
	if fp == MR {
		goto kH
	}
	vn = fp
kI:
	kZ = vn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1636)) = kZ
	if kZ == 0 {
		goto n
	}
	MU = *(*int32)(unsafe.Add(a, uint32(c)+1632))
	vo = 56
	aK = MU + kZ*vo
	Rw = *(*int64)(unsafe.Add(a, uint32(aZ+16)))
	*(*uint32)(unsafe.Add(a, uint32(aK-vo))) = uint32(Rw)
	Rx = *(*int64)(unsafe.Add(a, uint32(aZ+24)))
	*(*uint32)(unsafe.Add(a, uint32(aK-52))) = uint32(Rx)
	vp = 48
	Ry = *(*int64)(unsafe.Add(a, uint32(aZ+32)))
	*(*uint32)(unsafe.Add(a, uint32(aK-vp))) = uint32(Ry)
	vq = 40
	Rz = *(*int64)(unsafe.Add(a, uint32(aZ+vq)))
	*(*uint32)(unsafe.Add(a, uint32(aK-44))) = uint32(Rz)
	z3 = *(*int64)(unsafe.Add(a, uint32(aZ+vp)))
	if z3&-4294967296 != -532575944704 {
		goto kJ
	}
	vr = 0
kK:
	*(*int32)(unsafe.Add(a, uint32(aK-vq))) = vr
	z4 = *(*int64)(unsafe.Add(a, uint32(aZ+56)))
	if z4&-4294967296 != -532575944704 {
		goto kL
	}
	vs = 0
kM:
	*(*int32)(unsafe.Add(a, uint32(aK-36))) = vs
	vt = aZ - -64
	z5 = *(*int64)(unsafe.Add(a, uint32(vt)))
	if z5&-4294967296 == -498216206336 {
		goto kN
	}
	vu = 0
kO:
	*(*int32)(unsafe.Add(a, uint32(aK-32))) = vu
	vv = aZ + 72
	z6 = *(*int64)(unsafe.Add(a, uint32(vv)))
	if z6&-4294967296 != -523986010112 {
		goto kP
	}
	vw = 0
kQ:
	*(*int32)(unsafe.Add(a, uint32(aK-28))) = vw
	z7 = *(*int64)(unsafe.Add(a, uint32(vv)))
	k0 = aK - 20
	z8 = 0
	*(*int64)(unsafe.Add(a, uint32(k0))) = z8
	*(*int64)(unsafe.Add(a, uint32(k0)+8)) = z8
	*(*int32)(unsafe.Add(a, uint32(k0)+16)) = 0
	z9 = -4294967296
	MV = (base.I32_wrap_i64(z7) | base.B2i32(z7&z9 == -523986010112)) & 1
	*(*uint8)(unsafe.Add(a, uint32(aK-24))) = uint8(MV)
	Aa = *(*int64)(unsafe.Add(a, uint32(vt)))
	if Aa&z9 == -498216206336 {
		goto kR
	}
kS:
	MW = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	if MW == 0 {
		goto n
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+1632))
	MX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(k1)+20)) = MX
	vy = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	vz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	MY = *(*int32)(unsafe.Add(a, uint32(vz)))
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)))
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ)+4))
	M1 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if M0 != M1 {
		fr = vy
		goto aY
	}
	if vy == 0 {
		goto n
	}
	Ab = *(*int64)(unsafe.Add(a, uint32(vz - -64)))
	if Ab&-4294967296 == -498216206336 {
		goto kT
	}
	vA = 0
kU:
	*(*int32)(unsafe.Add(a, uint32(k1)+24)) = vA
	m.StepsLeft = b - 1
	vB = Fn5652(m, q, g, k1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = vB
	fs = base.B2i32(vB != 0)
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = 25487744
	No = *(*int32)(unsafe.Add(a, uint32(c)+1620))
	Np = *(*int32)(unsafe.Add(a, uint32(c)+1624))
	*(*int32)(unsafe.Add(a, uint32(No))) = Np
	ft = *(*int32)(unsafe.Add(a, uint32(c)+1632))
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	if vQ == 0 {
		goto kV
	}
	fu = ft
kW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(fu+44))))
	if Nq != 0 {
		goto kX
	}
kY:
	vR = fu + 56
	if uint32(vR) < uint32(ft+vQ*56) {
		fu = vR
		goto kW
	}
kV:
	if ft != P {
		goto kZ
	}
k0:
	if fs == 0 {
		i = c
		aA = c8
		aB = j
		aC = k
		goto j
	}
	vS = *(*int32)(unsafe.Add(a, uint32(c)+512))
	vT = vS - 1
	if vS != 0 {
		goto k1
	}
	Nw = m.G0
	fv = Nw - 16
	m.G0 = fv
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(fv))) = vT
	m.StepsLeft = b - 1
	Nx = Fn10873(m, 8584077, fv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = Nx
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	switch L6 - 1 {
	case 0:
		goto k2
	case 1:
		goto k3
	default:
		goto b
	}
a0:
	if kw == 1 {
		goto aj
	}
	LX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+132))
	LY = *(*int32)(unsafe.Add(a, uint32(c)+428))
	LZ = *(*int32)(unsafe.Add(a, uint32(c)+424))
	ul = LY - LZ
	bd = 0
	fg = *(*int32)(unsafe.Add(a, uint32(LX)+48))
	if fg == bd {
		be = bd
		goto u
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	if L0 == 0 {
		be = bd
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(fg)+16))
	um = -2
	un = kx * -480352335
	if uint32(un) <= 1 {
		goto k4
	}
	fh = un & um
k5:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+8)))
	ky = int32(uint32(fh) >> (uint(uo) % 32))
	kz = *(*int32)(unsafe.Add(a, uint32(df+ky<<2)))
	if kz == 0 {
		be = bd
		goto u
	}
	up = 32 - uo
	if df != 0 {
		goto k6
	}
	uq = 0
k7:
	ur = df + uq<<2
	if fh == kz&-2 {
		goto k8
	}
k9:
	ut = -1
	uu = int32(int64(ut<<(uint(up)%32)) ^ int64(ut))
	uv = uu & (ky + 1)
	uw = *(*int32)(unsafe.Add(a, uint32(df+uv<<2)))
	if uw == 0 {
		be = bd
		goto u
	}
	kA = 2
	kB = uw
	kC = uv
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fh == kB&-2 {
		goto lb
	}
lc:
	uy = (kA + kC) & uu
	uz = *(*int32)(unsafe.Add(a, uint32(df+uy<<2)))
	if uz != 0 {
		kA = kA + 1
		kB = uz
		kC = uy
		goto la
	}
	be = bd
u:
	if be == 0 {
		goto t
	}
	goto aj
ld:
	LV = *(*int32)(unsafe.Add(a, uint32(c)+428))
	LW = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if LV == LW {
		goto t
	}
	kw = ko
	goto a0
jy:
	ko = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch ko {
	case 0, 7:
		goto ld
	case 1:
		goto t
	default:
		kw = ko
		goto a0
	}
jz:
	if uj == 1 {
		goto le
	}
	kp = 0
	LF = m.G0
	e7 = LF - 32
	m.G0 = e7
	cf = *(*int32)(unsafe.Add(a, uint32(F)+16))
	LG = *(*int32)(unsafe.Add(a, uint32(cf)+292))
	LH = int32(*(*uint8)(unsafe.Add(a, uint32(LG)+12)))
	if LH != 1 {
		bL = kp
		goto E
	}
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(F)+48)))
	if LI&1 != 0 {
		bL = kp
		goto E
	}
	LJ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	LK = *(*int32)(unsafe.Add(a, uint32(cf)+320))
	if uint32(LJ) < uint32(LK) {
		bL = kp
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F)+44))
	e8 = 1
	LL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cf)+280)), base.Ui32(e8)))
	uk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)+276))))
	e9 = *(*int32)(unsafe.Add(a, uint32(uk)+4))
	if e9 != 0 {
		goto lf
	}
lg:
	LP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cf)+280)), base.Ui32(int32(1))))
	bL = e8
E:
	m.G0 = e7 + 32
	if bL == 0 {
		goto t
	}
	goto aj
le:
	LE = *(*int32)(unsafe.Add(a, uint32(c)+136))
	kw = LE
	goto a0
lh:
	m.StepsLeft = b - 1
	Fn10874(m, cg, fc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
li:
	m.StepsLeft = b - 1
	Fn10874(m, de, e9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lj:
	LQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cf)+280)), base.Ui32(int32(1))))
	fc = *(*int32)(unsafe.Add(a, uint32(bK)+132))
	if fc == 0 {
		bL = e8
		goto E
	}
	LR = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	fd = dd - LR
	LS = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	fe = 0
	kt = fc
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(uint32(kt-fe)>>1) + fe
	if uint32(fc) <= uint32(cg) {
		goto lh
	}
	ff = *(*int32)(unsafe.Add(a, uint32(LS+cg<<2)))
	if ff != fd {
		goto ll
	}
	m.StepsLeft = b - 1
	Fn7090(m, e7+12, bK+104, cg, bK+84)
	a = m.M
	b = m.StepsLeft
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+20)))
	bL = base.B2i32(LU != 7)
	goto E
lf:
	LM = *(*int32)(unsafe.Add(a, uint32(uk)))
	fa = 0
	kq = e9
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(uint32(kq-fa)>>1) + fa
	if uint32(e9) <= uint32(de) {
		goto li
	}
	bK = *(*int32)(unsafe.Add(a, uint32(LM+de<<2)))
	fb = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	LN = base.B2i32(uint32(dd) < uint32(fb))
	if LN == 0 {
		goto ln
	}
lo:
	if uint32(dd) < uint32(fb) {
		goto lp
	}
	kr = kq
lq:
	if uint32(dd) < uint32(fb) {
		goto lr
	}
	ks = de + 1
ls:
	if kr != ks {
		fa = ks
		kq = kr
		goto lm
	}
	goto lg
ln:
	LO = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if uint32(dd) < uint32(fb+LO) {
		goto lj
	}
	goto lo
lp:
	kr = de
	goto lq
lr:
	ks = fa
	goto ls
ll:
	LT = base.B2i32(uint32(fd) < uint32(ff))
	if uint32(fd) < uint32(ff) {
		goto lt
	}
	ku = kt
lu:
	if uint32(fd) < uint32(ff) {
		goto lv
	}
	kv = cg + 1
lw:
	if ku != kv {
		fe = kv
		kt = ku
		goto lk
	}
	bL = e8
	goto E
lt:
	ku = cg
	goto lu
lv:
	kv = fe
	goto lw
k4:
	fh = um
	goto k5
k6:
	uq = int32(1) << (uint(up) % 32)
	goto k7
bQ:
	if uint32(uA) < 2 {
		be = bd
		goto u
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(kD)+12))
	if uint32(L3) <= uint32(ul) {
		be = bd
		goto u
	}
	L4 = *(*int32)(unsafe.Add(a, uint32(kD)+8))
	L5 = *(*int32)(unsafe.Add(a, uint32(L4+ul<<2)))
	be = L5
	goto u
k8:
	us = ur + ky*20
	L1 = *(*int32)(unsafe.Add(a, uint32(us)))
	if L1 == kx {
		uA = kz
		kD = us
		goto bQ
	}
	goto k9
lb:
	ux = ur + kC*20
	L2 = *(*int32)(unsafe.Add(a, uint32(ux)))
	if L2 == kx {
		uA = kB
		kD = ux
		goto bQ
	}
	goto lc
a1:
	if kL&3 != 1 {
		goto t
	}
	goto au
lx:
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Mc = *(*int32)(unsafe.Add(a, uint32(c)+428))
	Md = *(*int32)(unsafe.Add(a, uint32(c)+424))
	uB = Mc - Md
	bf = 0
	fi = *(*int32)(unsafe.Add(a, uint32(Mb)+48))
	if fi == bf {
		aY = bf
		goto v
	}
	Me = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	if Me == 0 {
		aY = bf
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	uC = -2
	uD = kE * -480352335
	if uint32(uD) <= 1 {
		goto ly
	}
	fj = uD & uC
lz:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+8)))
	kF = int32(uint32(fj) >> (uint(uE) % 32))
	kG = *(*int32)(unsafe.Add(a, uint32(dg+kF<<2)))
	if kG == 0 {
		aY = bf
		goto v
	}
	uF = 32 - uE
	if dg != 0 {
		goto lA
	}
	uG = 0
lB:
	uH = dg + uG<<2
	if fj == kG&-2 {
		goto lC
	}
lD:
	uJ = -1
	uK = int32(int64(uJ<<(uint(uF)%32)) ^ int64(uJ))
	uL = uK & (kF + 1)
	uM = *(*int32)(unsafe.Add(a, uint32(dg+uL<<2)))
	if uM == 0 {
		aY = bf
		goto v
	}
	kH = 2
	kI = uM
	kJ = uL
lE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fj == kI&-2 {
		goto lF
	}
lG:
	uO = (kH + kJ) & uK
	uP = *(*int32)(unsafe.Add(a, uint32(dg+uO<<2)))
	if uP != 0 {
		kH = kH + 1
		kI = uP
		kJ = uO
		goto lE
	}
	aY = bf
v:
	if aY != 0 {
		goto lH
	}
	uR = 0
lI:
	kL = uR
	goto a1
k2:
	Ma = *(*int32)(unsafe.Add(a, uint32(c)+112))
	kL = Ma
	goto a1
k3:
	L7 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if L7 != 1 {
		goto t
	}
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if L8 != 1 {
		goto lx
	}
	L9 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	kL = L9 - 48 | 1
	goto a1
ly:
	fj = uC
	goto lz
lA:
	uG = int32(1) << (uint(uF) % 32)
	goto lB
bR:
	if uint32(uQ) < 2 {
		aY = bf
		goto v
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	if uint32(Mh) <= uint32(uB) {
		aY = bf
		goto v
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(kK)+8))
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi+uB<<2)))
	aY = Mj
	goto v
lC:
	uI = uH + kF*20
	Mf = *(*int32)(unsafe.Add(a, uint32(uI)))
	if Mf == kE {
		uQ = kG
		kK = uI
		goto bR
	}
	goto lD
lF:
	uN = uH + kJ*20
	Mg = *(*int32)(unsafe.Add(a, uint32(uN)))
	if Mg == kE {
		uQ = kI
		kK = uN
		goto bR
	}
	goto lG
lH:
	uR = aY | 2
	goto lI
kz:
	uS = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	if uS == 0 {
		goto bS
	}
	uT = *(*int32)(unsafe.Add(a, uint32(fl)))
	Mm = m.G1
	bg = uT + 12
lJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		goto g
	}
	fm = bh & -1048576
	uU = *(*int32)(unsafe.Add(a, uint32(fm)))
	if uU == 0 {
		goto lK
	}
	dh = uU
lL:
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = bg
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+273)))
	if Mw != 1 {
		goto g
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(dh)+156))
	if Mx == bg {
		goto lM
	}
	aJ = dh + 128
	My = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if My == 0 {
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	uX = -2
	kP = *(*int32)(unsafe.Add(a, uint32(fk+12)))
	uY = kP * -480352335
	if uint32(uY) <= 1 {
		goto lN
	}
	fn = uY & uX
lO:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	u0 = int32(uint32(fn) >> (uint(uZ) % 32))
	u1 = u0 << 2
	u2 = di + u1
	kQ = *(*int32)(unsafe.Add(a, uint32(u2)))
	if kQ == 0 {
		goto g
	}
	u3 = 32 - uZ
	if di != 0 {
		goto lP
	}
	u4 = 0
lQ:
	u5 = di + u4<<2
	if fn == kQ&-2 {
		goto lR
	}
lS:
	u6 = -1
	u7 = int32(int64(u6<<(uint(u3)%32)) ^ int64(u6))
	u8 = u7 & (u0 + 1)
	u9 = di + u8<<2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	if va == 0 {
		goto g
	}
	kR = 2
	kS = va
	kT = u8
	vb = u9
lT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fn == kS&-2 {
		goto lU
	}
lV:
	vc = (kR + kT) & u7
	vd = di + vc<<2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	if ve != 0 {
		kR = kR + 1
		kS = ve
		kT = vc
		vb = vd
		goto lT
	}
g:
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(bg-8))))
	if uint32(MG) < 4 {
		goto lW
	}
	goto a
bS:
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = 0
	goto kA
lK:
	kN = *(*int32)(unsafe.Add(a, uint32(fm)+32))
	Mn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kN)+8))))
	if Mn == 0 {
		goto g
	}
	Mo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fm+int32(uint32(bh)>>6)&16380-192)))))
	if int32(uint32(Mo)>>(uint(int32(uint32(bh)>>3))%32))&1 != 0 {
		kO = bh
		goto bT
	}
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+16)))
	if Mp == 1 {
		goto lX
	}
lY:
	Mt = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(bh&-4096)+4)))
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, Mt, bh, Mv)
	a = m.M
	b = m.StepsLeft
	uV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uV == 0 {
		goto g
	}
	kO = uV
bT:
	uW = *(*int32)(unsafe.Add(a, uint32(kO&-1048576)))
	if uW == 0 {
		goto g
	}
	dh = uW
	goto lL
lX:
	Mq = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+68))
	Ms = *(*int32)(unsafe.Add(a, uint32(Mm+172)))
	if Mr != Ms {
		kO = bh
		goto bT
	}
	goto lY
lM:
	*(*int32)(unsafe.Add(a, uint32(dh)+156)) = 0
	goto g
lN:
	fn = uX
	goto lO
lP:
	u4 = int32(1) << (uint(u3) % 32)
	goto lQ
bU:
	if uint32(kU) < 2 {
		goto g
	}
	if kU&1 != 0 {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
l0:
	MC = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	vg = 1
	vh = MC - vg
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = vh
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	ME = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ME != 0 {
		goto l1
	}
	fo = 0
l2:
	if base.B2i32(uint32(fo) < 5)|base.B2i32(uint32(int32(uint32(fo)>>2)) < uint32(vh)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	MF = Fn1135(m, aJ, int32(uint32(fo)>>1))
	a = m.M
	b = m.StepsLeft
	goto g
lR:
	Mz = *(*int32)(unsafe.Add(a, uint32(u1+u5)))
	if Mz == kP {
		kU = kQ
		kV = u2
		goto bU
	}
	goto lS
lU:
	MA = *(*int32)(unsafe.Add(a, uint32(u5+kT<<2)))
	if MA == kP {
		kU = kS
		kV = vb
		goto bU
	}
	goto lV
lZ:
	vf = 1
	*(*int32)(unsafe.Add(a, uint32(kV))) = vf
	MB = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = MB + vf
	goto l0
l1:
	fo = vg << (uint(32-MD) % 32)
	goto l2
lW:
	if uint32(uT+uS<<4) <= uint32(bg+4) {
		goto bS
	}
	bg = bg + 16
	goto lJ
a2:
	vU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if vU != 0 {
		I = q
		A = g
		J = r
		x = h
		gF = vU
		e = c
		m7 = e6
		T = E
		U = u
		V = G
		gG = km
		l = F
		W = N
		X = H
		B = aq
		Y = ag
		K = v
		Z = O
		aa = P
		C = j
		L = w
		D = k
		ab = Q
		ac = ah
		ad = ai
		ae = aj
		af = ak
		goto b9
	}
	goto cq
aX:
	if e6&base.B2i32(k3&255 == 1) == 0 {
		goto a2
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Ny - 1
	goto a2
kB:
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	k3 = MI
	goto aX
kC:
	MN = *(*int32)(unsafe.Add(a, uint32(c)+488))
	*(*int32)(unsafe.Add(a, uint32(r))) = MN
	mV = c
	mW = j
	mX = k
	goto av
kD:
	vm = 60
	goto kE
a3:
	fs = 0
	goto aZ
l3:
	m.StepsLeft = b - 1
	Fn6684(m, g)
	a = m.M
	b = m.StepsLeft
	goto a3
aY:
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = vG
	vH = 1
	if fr == vG {
		fs = vH
		goto aZ
	}
	vI = fr
l4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = 25487764
	M5 = *(*int32)(unsafe.Add(a, uint32(c)+1632))
	vJ = 56
	dj = M5 + vI*vJ
	dk = dj - vJ
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+32)))
	RA = *(*int64)(unsafe.Add(a, uint32(dk)+24))
	RB = *(*int64)(unsafe.Add(a, uint32(dk)+16))
	RC = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	RD = *(*int64)(unsafe.Add(a, uint32(dk)))
	M7 = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(M7)
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = RD
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = RC
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = RB
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = RA
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(M6)
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(dj-12))))
	if M8 != 0 {
		goto l5
	}
l6:
	RE = *(*int64)(unsafe.Add(a, uint32(dj-8)))
	Nb = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+1604)) = RE
	*(*int32)(unsafe.Add(a, uint32(c)+1552)) = Nb
	Nc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+1580)) = Nc
	m.StepsLeft = b - 1
	vL = Fn5652(m, q, g, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = vL
	if vL != 0 {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = 25487764
	Nk = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	Nl = *(*int32)(unsafe.Add(a, uint32(c)+1552))
	*(*int32)(unsafe.Add(a, uint32(Nk))) = Nl
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1600)))
	if Nm == 0 {
		goto a3
	}
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1596)))
	if uint32(Nn) < 4 {
		goto a3
	}
	goto a
kG:
	if fp == 0 {
		goto n
	}
	vC = *(*int32)(unsafe.Add(a, uint32(c)+1632))
	M2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(vC)+20)) = M2
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	if vl == 0 {
		fr = k2
		goto aY
	}
	vD = vC + k2*56
	fq = vD - 1680
l8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(fq+44))))
	if M3 != 0 {
		goto l9
	}
ma:
	vE = fq + 56
	if uint32(vE) < uint32(vD) {
		fq = vE
		goto l8
	}
	vF = k2 - 30
	*(*int32)(unsafe.Add(a, uint32(c)+1636)) = vF
	fr = vF
	goto aY
kH:
	m.StepsLeft = b - 1
	MS = Fn5651(m, ak)
	a = m.M
	b = m.StepsLeft
	if MS == 0 {
		goto l3
	}
	MT = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	vn = MT
	goto kI
kJ:
	vr = base.I32_wrap_i64(z3)
	goto kK
kL:
	vs = base.I32_wrap_i64(z4)
	goto kM
kN:
	vu = base.I32_wrap_i64(z5)
	goto kO
kP:
	vw = base.I32_wrap_i64(z6) & -2
	goto kQ
kR:
	vx = base.I32_wrap_i64(Aa)
	if vx != 0 {
		aZ = vx
		goto kF
	}
	goto kS
kT:
	vA = base.I32_wrap_i64(Ab)
	goto kU
l9:
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(fq+40))))
	if 4 <= uint32(M4) {
		goto a
	}
	goto ma
l5:
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(dj-16))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1596)) = uint8(vK)
	if 4 <= uint32(vK) {
		goto a
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(dj-20)))
	Na = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1600)) = uint8(Na)
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = M9
	goto l6
l7:
	vM = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	if vM == 0 {
		goto n
	}
	vN = vM - 1
	*(*int32)(unsafe.Add(a, uint32(c)+1636)) = vN
	Nd = *(*int32)(unsafe.Add(a, uint32(c)+1632))
	vO = Nd + vN*56
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(vO)+44)))
	if Ne != 0 {
		goto mb
	}
mc:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = 25487764
	Ng = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+1552))
	*(*int32)(unsafe.Add(a, uint32(Ng))) = Nh
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1600)))
	if Ni != 0 {
		goto md
	}
me:
	vP = *(*int32)(unsafe.Add(a, uint32(c)+1636))
	if vP != 0 {
		vI = vP
		goto l4
	}
	fs = vH
	goto aZ
mb:
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(vO)+40)))
	if 4 <= uint32(Nf) {
		goto a
	}
	goto mc
md:
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1596)))
	if 4 <= uint32(Nj) {
		goto a
	}
	goto me
kX:
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(fu+40))))
	if 4 <= uint32(Nr) {
		goto a
	}
	goto kY
kZ:
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
	goto k0
k1:
	Ns = *(*int32)(unsafe.Add(a, uint32(c)+508))
	Nt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(Ns+vT*56)+24)) = Nt
	Nu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if Nu != 0 {
		bi = q
		bj = g
		a0 = r
		bk = h
		p = c
		bl = v
		a1 = j
		bm = w
		a2 = k
		goto m
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if Nv == 0 {
		bi = q
		bj = g
		a0 = r
		bk = h
		p = c
		bl = v
		a1 = j
		bm = w
		a2 = k
		goto m
	}
	goto a2
mf:
	mV = f
	mW = dl
	mX = dm
	goto av
F:
	m.StepsLeft = b - 1
	xp = Fn5652(m, NA, bn, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k4))) = xp
	f2 = 0
	if xp == f2 {
		i = f
		aA = f2
		aB = dl
		aC = dm
		goto j
	}
	Pr = int32(*(*uint8)(unsafe.Add(a, uint32(vW)+12)))
	if Pr != 0 {
		goto G
	}
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(S)+44)))
	if Ps == 0 {
		goto G
	}
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(S)+40)))
	if 4 <= uint32(xq) {
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(S)+52))
	xr = *(*int32)(unsafe.Add(a, uint32(lY)+20))
	if xr != 0 {
		z = xr
		lZ = xq
		goto bV
	}
	m.StepsLeft = b - 1
	dz = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(dz))) = 16
	*(*int32)(unsafe.Add(a, uint32(lY)+20)) = dz
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+44)))
	if Pt != 0 {
		goto mh
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(xo))) = xn
	*(*int32)(unsafe.Add(a, uint32(f)+1736)) = 25432296
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2004)))
	if 3 <= uint32(Po) {
		goto a
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(f)+1744))
	Pq = *(*int32)(unsafe.Add(a, uint32(f)+1740))
	*(*int32)(unsafe.Add(a, uint32(Pp))) = Pq
	if xm != 0 {
		goto F
	}
	i = f
	aA = 0
	aB = dl
	aC = dm
	goto j
mi:
	xl = 0
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = xl
	m.StepsLeft = b - 1
	Fn6684(m, bn)
	a = m.M
	b = m.StepsLeft
	Pm = *(*int32)(unsafe.Add(a, uint32(f)+1548))
	Pn = *(*int32)(unsafe.Add(a, uint32(f)+1544))
	xm = xl
	xn = Pm
	xo = Pn
	goto bW
cp:
	NE = *(*int32)(unsafe.Add(a, uint32(f)+508))
	S = NE + dn*56
	NF = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if NF == 0 {
		goto mj
	}
mk:
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(vW)+12)))
	if NH != 0 {
		goto F
	}
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+44)))
	if NI == 0 {
		goto F
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+40)))
	if 4 <= uint32(v1) {
		goto a
	}
	if v1 != 0 {
		goto F
	}
	la = *(*int32)(unsafe.Add(a, uint32(S)+36))
	NJ = *(*int32)(unsafe.Add(a, uint32(la)+8))
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(NJ)+40)))
	if NK&1 == 0 {
		goto F
	}
	NL = *(*int32)(unsafe.Add(a, uint32(la)+40))
	if NL == 0 {
		goto F
	}
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(fw))) = bU
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(fw)+16)) = bU
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(fw)+24)) = bp
	NM = *(*int32)(unsafe.Add(a, uint32(bn)+68))
	*(*int32)(unsafe.Add(a, uint32(bn)+68)) = NB
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+1732)) = bp
	*(*uint8)(unsafe.Add(a, uint32(f)+1728)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(f)+1724)) = bp
	*(*int32)(unsafe.Add(a, uint32(f)+1656)) = bp
	NN = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+1748)) = uint8(NN)
	*(*int32)(unsafe.Add(a, uint32(f)+1744)) = ND
	*(*int32)(unsafe.Add(a, uint32(f)+1784)) = bp
	*(*int32)(unsafe.Add(a, uint32(f)+1736)) = 25432296
	NO = *(*int32)(unsafe.Add(a, uint32(bn)+132))
	*(*int32)(unsafe.Add(a, uint32(f)+1652)) = NO
	*(*int32)(unsafe.Add(a, uint32(f)+1740)) = NM
	*(*int32)(unsafe.Add(a, uint32(k6)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(k6)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(k6))) = bU
	NP = m.G0
	v2 = NP - 16
	m.G0 = v2
	*(*int64)(unsafe.Add(a, uint32(k9))) = bU
	*(*int32)(unsafe.Add(a, uint32(k9)+32)) = bp
	*(*int64)(unsafe.Add(a, uint32(k9)+8)) = bU
	m.G0 = v2 + 16
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(vZ)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(vZ))) = cx
	*(*int64)(unsafe.Add(a, uint32(k5))) = cx
	*(*int64)(unsafe.Add(a, uint32(k5)+8)) = cx
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(k5)+16)) = lb
	*(*int32)(unsafe.Add(a, uint32(f)+1880)) = lb
	NQ = m.G0
	v3 = NQ - 16
	m.G0 = v3
	*(*int64)(unsafe.Add(a, uint32(k8))) = cx
	*(*int32)(unsafe.Add(a, uint32(k8)+32)) = lb
	*(*int64)(unsafe.Add(a, uint32(k8)+8)) = cx
	m.G0 = v3 + 16
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(vY)+8)) = gu
	*(*int64)(unsafe.Add(a, uint32(vY))) = gu
	*(*int64)(unsafe.Add(a, uint32(k7))) = gu
	*(*int64)(unsafe.Add(a, uint32(k7)+8)) = gu
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(k7)+16)) = lc
	*(*uint8)(unsafe.Add(a, uint32(f)+2004)) = uint8(lc)
	*(*int64)(unsafe.Add(a, uint32(f)+1960)) = 1099511627776
	m.StepsLeft = b - 1
	Fn4940(m, NC, lc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6591(m, f+1616)
	a = m.M
	b = m.StepsLeft
ml:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(f)+1628))
	if v4 == 0 {
		goto V
	}
	switch v4 - 1 {
	case 0:
		goto al
	case 1:
		goto mm
	default:
		goto b
	}
mj:
	NG = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = NG
	goto mk
mn:
	ly = *(*int32)(unsafe.Add(a, uint32(f)+1628))
	if ly == 0 {
		goto V
	}
	wD = *(*int32)(unsafe.Add(a, uint32(f)+1724))
	if base.B2i32(ly != 2)|base.B2i32(wD != 1) == 0 {
		goto mo
	}
	switch ly - 1 {
	case 0:
		goto am
	case 1:
		goto mp
	default:
		goto b
	}
mq:
	goto mn
a4:
	m.StepsLeft = b - 1
	Oy = Fn6593(m, f+1616)
	a = m.M
	b = m.StepsLeft
	goto ml
al:
	Oi = *(*int32)(unsafe.Add(a, uint32(f)+1628))
	switch Oi - 1 {
	case 0:
		goto mr
	case 1:
		goto ms
	default:
		goto b
	}
mm:
	NR = *(*int32)(unsafe.Add(a, uint32(f)+1724))
	if NR == 1 {
		goto mt
	}
	lk = 0
	N2 = m.G0
	fA = N2 - 32
	m.G0 = fA
	ch = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	N3 = *(*int32)(unsafe.Add(a, uint32(ch)+292))
	N4 = int32(*(*uint8)(unsafe.Add(a, uint32(N3)+12)))
	if N4 != 1 {
		bN = lk
		goto H
	}
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+48)))
	if N5&1 != 0 {
		bN = lk
		goto H
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	N7 = *(*int32)(unsafe.Add(a, uint32(ch)+320))
	if uint32(N6) < uint32(N7) {
		bN = lk
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bo)+44))
	fB = 1
	N8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ch)+280)), base.Ui32(fB)))
	wl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch)+276))))
	fC = *(*int32)(unsafe.Add(a, uint32(wl)+4))
	if fC != 0 {
		goto mu
	}
mv:
	Oc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ch)+280)), base.Ui32(int32(1))))
	bN = fB
H:
	m.G0 = fA + 32
	if bN == 0 {
		goto a4
	}
	goto al
mt:
	NS = *(*int32)(unsafe.Add(a, uint32(f)+1664))
	if NS == 1 {
		goto al
	}
	NT = *(*int32)(unsafe.Add(a, uint32(f)+1652))
	ld = *(*int32)(unsafe.Add(a, uint32(f)+1660))
	NU = *(*int32)(unsafe.Add(a, uint32(f)+1956))
	NV = *(*int32)(unsafe.Add(a, uint32(f)+1952))
	v5 = NU - NV
	bq = 0
	fy = *(*int32)(unsafe.Add(a, uint32(NT)+48))
	if fy == bq {
		br = bq
		goto w
	}
	NW = *(*int32)(unsafe.Add(a, uint32(fy)+20))
	if NW == 0 {
		br = bq
		goto w
	}
	do = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	v6 = -2
	v7 = ld * -480352335
	if uint32(v7) <= 1 {
		goto mw
	}
	fz = v7 & v6
mx:
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+8)))
	le = int32(uint32(fz) >> (uint(v8) % 32))
	lf = *(*int32)(unsafe.Add(a, uint32(do+le<<2)))
	if lf == 0 {
		br = bq
		goto w
	}
	v9 = 32 - v8
	if do != 0 {
		goto my
	}
	wa = 0
mz:
	wb = do + wa<<2
	if fz == lf&-2 {
		goto mA
	}
mB:
	wd = -1
	we = int32(int64(wd<<(uint(v9)%32)) ^ int64(wd))
	wf = we & (le + 1)
	wg = *(*int32)(unsafe.Add(a, uint32(do+wf<<2)))
	if wg == 0 {
		br = bq
		goto w
	}
	lg = 2
	lh = wg
	li = wf
mC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fz == lh&-2 {
		goto mD
	}
mE:
	wi = (lg + li) & we
	wj = *(*int32)(unsafe.Add(a, uint32(do+wi<<2)))
	if wj != 0 {
		lg = lg + 1
		lh = wj
		li = wi
		goto mC
	}
	br = bq
w:
	if br != 0 {
		goto al
	}
	goto a4
mw:
	fz = v6
	goto mx
my:
	wa = int32(1) << (uint(v9) % 32)
	goto mz
bX:
	if uint32(wk) < 2 {
		br = bq
		goto w
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	if uint32(NZ) <= uint32(v5) {
		br = bq
		goto w
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	N1 = *(*int32)(unsafe.Add(a, uint32(N0+v5<<2)))
	br = N1
	goto w
mA:
	wc = wb + le*20
	NX = *(*int32)(unsafe.Add(a, uint32(wc)))
	if NX == ld {
		wk = lf
		lj = wc
		goto bX
	}
	goto mB
mD:
	wh = wb + li*20
	NY = *(*int32)(unsafe.Add(a, uint32(wh)))
	if NY == ld {
		wk = lh
		lj = wh
		goto bX
	}
	goto mE
mF:
	m.StepsLeft = b - 1
	Fn10874(m, ci, fF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mG:
	m.StepsLeft = b - 1
	Fn10874(m, dq, fC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mH:
	Od = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ch)+280)), base.Ui32(int32(1))))
	fF = *(*int32)(unsafe.Add(a, uint32(bM)+132))
	if fF == 0 {
		bN = fB
		goto H
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	fG = dp - Oe
	Of = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	fH = 0
	lo = fF
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(uint32(lo-fH)>>1) + fH
	if uint32(fF) <= uint32(ci) {
		goto mF
	}
	fI = *(*int32)(unsafe.Add(a, uint32(Of+ci<<2)))
	if fI != fG {
		goto mJ
	}
	m.StepsLeft = b - 1
	Fn7090(m, fA+12, bM+104, ci, bM+84)
	a = m.M
	b = m.StepsLeft
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+20)))
	bN = base.B2i32(Oh != 7)
	goto H
mu:
	N9 = *(*int32)(unsafe.Add(a, uint32(wl)))
	fD = 0
	ll = fC
mK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(uint32(ll-fD)>>1) + fD
	if uint32(fC) <= uint32(dq) {
		goto mG
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N9+dq<<2)))
	fE = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	Oa = base.B2i32(uint32(dp) < uint32(fE))
	if Oa == 0 {
		goto mL
	}
mM:
	if uint32(dp) < uint32(fE) {
		goto mN
	}
	lm = ll
mO:
	if uint32(dp) < uint32(fE) {
		goto mP
	}
	ln = dq + 1
mQ:
	if lm != ln {
		fD = ln
		ll = lm
		goto mK
	}
	goto mv
mL:
	Ob = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	if uint32(dp) < uint32(fE+Ob) {
		goto mH
	}
	goto mM
mN:
	lm = dq
	goto mO
mP:
	ln = fD
	goto mQ
mJ:
	Og = base.B2i32(uint32(fG) < uint32(fI))
	if uint32(fG) < uint32(fI) {
		goto mR
	}
	lp = lo
mS:
	if uint32(fG) < uint32(fI) {
		goto mT
	}
	lq = ci + 1
mU:
	if lp != lq {
		fH = lq
		lo = lp
		goto mI
	}
	bN = fB
	goto H
mR:
	lp = ci
	goto mS
mT:
	lq = fH
	goto mU
an:
	Ox = *(*int32)(unsafe.Add(a, uint32(la)+40))
	if fL == Ox {
		goto mq
	}
	goto a4
mV:
	Oo = *(*int32)(unsafe.Add(a, uint32(f)+1652))
	lr = *(*int32)(unsafe.Add(a, uint32(f)+1660))
	Op = *(*int32)(unsafe.Add(a, uint32(f)+1956))
	Oq = *(*int32)(unsafe.Add(a, uint32(f)+1952))
	wm = Op - Oq
	bs = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(Oo)+48))
	if fJ == bs {
		a3 = bs
		goto x
	}
	Or = *(*int32)(unsafe.Add(a, uint32(fJ)+20))
	if Or == 0 {
		a3 = bs
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	wn = -2
	wo = lr * -480352335
	if uint32(wo) <= 1 {
		goto mW
	}
	fK = wo & wn
mX:
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+8)))
	ls = int32(uint32(fK) >> (uint(wp) % 32))
	lt = *(*int32)(unsafe.Add(a, uint32(dr+ls<<2)))
	if lt == 0 {
		a3 = bs
		goto x
	}
	wq = 32 - wp
	if dr != 0 {
		goto mY
	}
	wr = 0
mZ:
	ws = dr + wr<<2
	if fK == lt&-2 {
		goto m0
	}
m1:
	wu = -1
	wv = int32(int64(wu<<(uint(wq)%32)) ^ int64(wu))
	ww = wv & (ls + 1)
	wx = *(*int32)(unsafe.Add(a, uint32(dr+ww<<2)))
	if wx == 0 {
		a3 = bs
		goto x
	}
	lu = 2
	lv = wx
	lw = ww
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fK == lv&-2 {
		goto m3
	}
m4:
	wz = (lu + lw) & wv
	wA = *(*int32)(unsafe.Add(a, uint32(dr+wz<<2)))
	if wA != 0 {
		lu = lu + 1
		lv = wA
		lw = wz
		goto m2
	}
	a3 = bs
x:
	if a3 != 0 {
		goto m5
	}
	wC = 0
m6:
	fL = wC
	goto an
mr:
	On = *(*int32)(unsafe.Add(a, uint32(f)+1640))
	fL = On
	goto an
ms:
	Oj = *(*int32)(unsafe.Add(a, uint32(f)+1724))
	if Oj != 1 {
		Om = *(*int32)(unsafe.Add(a, uint32(f)+1696))
		fL = Om - 32 | 3
		goto an
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(f)+1664))
	if Ok != 1 {
		goto mV
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(f)+1660))
	fL = Ol - 48 | 1
	goto an
mW:
	fK = wn
	goto mX
mY:
	wr = int32(1) << (uint(wq) % 32)
	goto mZ
bY:
	if uint32(wB) < 2 {
		a3 = bs
		goto x
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(lx)+12))
	if uint32(Ou) <= uint32(wm) {
		a3 = bs
		goto x
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(lx)+8))
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov+wm<<2)))
	a3 = Ow
	goto x
m0:
	wt = ws + ls*20
	Os = *(*int32)(unsafe.Add(a, uint32(wt)))
	if Os == lr {
		wB = lt
		lx = wt
		goto bY
	}
	goto m1
m3:
	wy = ws + lw*20
	Ot = *(*int32)(unsafe.Add(a, uint32(wy)))
	if Ot == lr {
		wB = lv
		lx = wy
		goto bY
	}
	goto m4
m5:
	wC = a3 | 2
	goto m6
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+1544)) = fx
	*(*int32)(unsafe.Add(a, uint32(f)+1552)) = 0
	xc = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = f + 1544
	*(*int32)(unsafe.Add(a, uint32(f)+1548)) = xc
	xd = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if xd != 0 {
		goto m7
	}
m8:
	xk = 0
m9:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = xk
	xm = 1
	xn = xc
	xo = fx
	goto bW
am:
	O2 = *(*int32)(unsafe.Add(a, uint32(f)+1628))
	switch O2 - 1 {
	case 0:
		goto na
	case 1:
		goto nb
	default:
		goto b
	}
nc:
	lI = 0
	OM = m.G0
	fO = OM - 32
	m.G0 = fO
	cj = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	ON = *(*int32)(unsafe.Add(a, uint32(cj)+292))
	OO = int32(*(*uint8)(unsafe.Add(a, uint32(ON)+12)))
	if OO != 1 {
		bP = lI
		goto I
	}
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+48)))
	if OP&1 != 0 {
		bP = lI
		goto I
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	OR = *(*int32)(unsafe.Add(a, uint32(cj)+320))
	if uint32(OQ) < uint32(OR) {
		bP = lI
		goto I
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+44))
	fP = 1
	OS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cj)+280)), base.Ui32(fP)))
	wU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cj)+276))))
	fQ = *(*int32)(unsafe.Add(a, uint32(wU)+4))
	if fQ != 0 {
		goto nd
	}
ne:
	OW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cj)+280)), base.Ui32(int32(1))))
	bP = fP
I:
	m.G0 = fO + 32
	if bP == 0 {
		goto V
	}
	goto am
a5:
	if lA == 1 {
		goto am
	}
	OD = *(*int32)(unsafe.Add(a, uint32(f)+1652))
	lB = *(*int32)(unsafe.Add(a, uint32(f)+1660))
	OE = *(*int32)(unsafe.Add(a, uint32(f)+1956))
	OF = *(*int32)(unsafe.Add(a, uint32(f)+1952))
	wE = OE - OF
	bt = 0
	fM = *(*int32)(unsafe.Add(a, uint32(OD)+48))
	if fM == bt {
		bu = bt
		goto y
	}
	OG = *(*int32)(unsafe.Add(a, uint32(fM)+20))
	if OG == 0 {
		bu = bt
		goto y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	wF = -2
	wG = lB * -480352335
	if uint32(wG) <= 1 {
		goto nf
	}
	fN = wG & wF
ng:
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+8)))
	lC = int32(uint32(fN) >> (uint(wH) % 32))
	lD = *(*int32)(unsafe.Add(a, uint32(ds+lC<<2)))
	if lD == 0 {
		bu = bt
		goto y
	}
	wI = 32 - wH
	if ds != 0 {
		goto nh
	}
	wJ = 0
ni:
	wK = ds + wJ<<2
	if fN == lD&-2 {
		goto nj
	}
nk:
	wM = -1
	wN = int32(int64(wM<<(uint(wI)%32)) ^ int64(wM))
	wO = wN & (lC + 1)
	wP = *(*int32)(unsafe.Add(a, uint32(ds+wO<<2)))
	if wP == 0 {
		bu = bt
		goto y
	}
	lE = 2
	lF = wP
	lG = wO
nl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fN == lF&-2 {
		goto nm
	}
nn:
	wR = (lE + lG) & wN
	wS = *(*int32)(unsafe.Add(a, uint32(ds+wR<<2)))
	if wS != 0 {
		lE = lE + 1
		lF = wS
		lG = wR
		goto nl
	}
	bu = bt
y:
	if bu != 0 {
		goto am
	}
	goto V
mo:
	lz = *(*int32)(unsafe.Add(a, uint32(f)+1664))
	switch lz {
	case 0, 7:
		goto no
	case 1:
	default:
		lA = lz
		goto a5
	}
np:
	OB = *(*int32)(unsafe.Add(a, uint32(f)+1660))
	fZ = 1
	f0 = OB
	goto ao
no:
	Oz = *(*int32)(unsafe.Add(a, uint32(f)+1956))
	OA = *(*int32)(unsafe.Add(a, uint32(f)+1952))
	if Oz != OA {
		lA = lz
		goto a5
	}
	goto np
mp:
	if wD != 1 {
		goto nc
	}
	OC = *(*int32)(unsafe.Add(a, uint32(f)+1664))
	lA = OC
	goto a5
nf:
	fN = wF
	goto ng
nh:
	wJ = int32(1) << (uint(wI) % 32)
	goto ni
bZ:
	if uint32(wT) < 2 {
		bu = bt
		goto y
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(lH)+12))
	if uint32(OJ) <= uint32(wE) {
		bu = bt
		goto y
	}
	OK = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	OL = *(*int32)(unsafe.Add(a, uint32(OK+wE<<2)))
	bu = OL
	goto y
nj:
	wL = wK + lC*20
	OH = *(*int32)(unsafe.Add(a, uint32(wL)))
	if OH == lB {
		wT = lD
		lH = wL
		goto bZ
	}
	goto nk
nm:
	wQ = wK + lG*20
	OI = *(*int32)(unsafe.Add(a, uint32(wQ)))
	if OI == lB {
		wT = lF
		lH = wQ
		goto bZ
	}
	goto nn
nq:
	m.StepsLeft = b - 1
	Fn10874(m, ck, fT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nr:
	m.StepsLeft = b - 1
	Fn10874(m, du, fQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ns:
	OX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cj)+280)), base.Ui32(int32(1))))
	fT = *(*int32)(unsafe.Add(a, uint32(bO)+132))
	if fT == 0 {
		bP = fP
		goto I
	}
	OY = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	fU = dt - OY
	OZ = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	fV = 0
	lM = fT
nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(uint32(lM-fV)>>1) + fV
	if uint32(fT) <= uint32(ck) {
		goto nq
	}
	fW = *(*int32)(unsafe.Add(a, uint32(OZ+ck<<2)))
	if fW != fU {
		goto nu
	}
	m.StepsLeft = b - 1
	Fn7090(m, fO+12, bO+104, ck, bO+84)
	a = m.M
	b = m.StepsLeft
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+20)))
	bP = base.B2i32(O1 != 7)
	goto I
nd:
	OT = *(*int32)(unsafe.Add(a, uint32(wU)))
	fR = 0
	lJ = fQ
nv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(uint32(lJ-fR)>>1) + fR
	if uint32(fQ) <= uint32(du) {
		goto nr
	}
	bO = *(*int32)(unsafe.Add(a, uint32(OT+du<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	OU = base.B2i32(uint32(dt) < uint32(fS))
	if OU == 0 {
		goto nw
	}
nx:
	if uint32(dt) < uint32(fS) {
		goto ny
	}
	lK = lJ
nz:
	if uint32(dt) < uint32(fS) {
		goto nA
	}
	lL = du + 1
nB:
	if lK != lL {
		fR = lL
		lJ = lK
		goto nv
	}
	goto ne
nw:
	OV = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if uint32(dt) < uint32(fS+OV) {
		goto ns
	}
	goto nx
ny:
	lK = du
	goto nz
nA:
	lL = fR
	goto nB
nu:
	O0 = base.B2i32(uint32(fU) < uint32(fW))
	if uint32(fU) < uint32(fW) {
		goto nC
	}
	lN = lM
nD:
	if uint32(fU) < uint32(fW) {
		goto nE
	}
	lO = ck + 1
nF:
	if lN != lO {
		fV = lO
		lM = lN
		goto nt
	}
	bP = fP
	goto I
nC:
	lN = ck
	goto nD
nE:
	lO = fV
	goto nF
nG:
	fZ = 0
	f0 = bQ & -4
	goto ao
nH:
	fZ = 2
	f0 = bQ & -4
	goto ao
nI:
	fZ = 3
	f0 = bQ & -4
	goto ao
ap:
	switch bQ&3 - 1 {
	case 0:
		goto au
	case 1:
		goto nH
	case 2:
		goto nI
	default:
		goto nG
	}
nJ:
	O8 = *(*int32)(unsafe.Add(a, uint32(f)+1652))
	lP = *(*int32)(unsafe.Add(a, uint32(f)+1660))
	O9 = *(*int32)(unsafe.Add(a, uint32(f)+1956))
	Pa = *(*int32)(unsafe.Add(a, uint32(f)+1952))
	wV = O9 - Pa
	bv = 0
	fX = *(*int32)(unsafe.Add(a, uint32(O8)+48))
	if fX == bv {
		a4 = bv
		goto z
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(fX)+20))
	if Pb == 0 {
		a4 = bv
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(fX)+16))
	wW = -2
	wX = lP * -480352335
	if uint32(wX) <= 1 {
		goto nK
	}
	fY = wX & wW
nL:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+8)))
	lQ = int32(uint32(fY) >> (uint(wY) % 32))
	lR = *(*int32)(unsafe.Add(a, uint32(dv+lQ<<2)))
	if lR == 0 {
		a4 = bv
		goto z
	}
	wZ = 32 - wY
	if dv != 0 {
		goto nM
	}
	w0 = 0
nN:
	w1 = dv + w0<<2
	if fY == lR&-2 {
		goto nO
	}
nP:
	w3 = -1
	w4 = int32(int64(w3<<(uint(wZ)%32)) ^ int64(w3))
	w5 = w4 & (lQ + 1)
	w6 = *(*int32)(unsafe.Add(a, uint32(dv+w5<<2)))
	if w6 == 0 {
		a4 = bv
		goto z
	}
	lS = 2
	lT = w6
	lU = w5
nQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fY == lT&-2 {
		goto nR
	}
nS:
	w8 = (lS + lU) & w4
	w9 = *(*int32)(unsafe.Add(a, uint32(dv+w8<<2)))
	if w9 != 0 {
		lS = lS + 1
		lT = w9
		lU = w8
		goto nQ
	}
	a4 = bv
z:
	if a4 != 0 {
		goto nT
	}
	xb = 0
nU:
	bQ = xb
	goto ap
na:
	O7 = *(*int32)(unsafe.Add(a, uint32(f)+1640))
	bQ = O7
	goto ap
nb:
	O3 = *(*int32)(unsafe.Add(a, uint32(f)+1724))
	if O3 != 1 {
		O6 = *(*int32)(unsafe.Add(a, uint32(f)+1696))
		bQ = O6 - 32 | 3
		goto ap
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(f)+1664))
	if O4 != 1 {
		goto nJ
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(f)+1660))
	bQ = O5 - 48 | 1
	goto ap
nK:
	fY = wW
	goto nL
nM:
	w0 = int32(1) << (uint(wZ) % 32)
	goto nN
b0:
	if uint32(xa) < 2 {
		a4 = bv
		goto z
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(lV)+12))
	if uint32(Pe) <= uint32(wV) {
		a4 = bv
		goto z
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(lV)+8))
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf+wV<<2)))
	a4 = Pg
	goto z
nO:
	w2 = w1 + lQ*20
	Pc = *(*int32)(unsafe.Add(a, uint32(w2)))
	if Pc == lP {
		xa = lR
		lV = w2
		goto b0
	}
	goto nP
nR:
	w7 = w1 + lU*20
	Pd = *(*int32)(unsafe.Add(a, uint32(w7)))
	if Pd == lP {
		xa = lT
		lV = w7
		goto b0
	}
	goto nS
nT:
	xb = a4 | 2
	goto nU
m7:
	dw = xd
nV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xe = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if xe == 0 {
		goto nW
	}
	lW = xe
nX:
	xf = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	if xf != 0 {
		goto nY
	}
nZ:
	*(*int32)(unsafe.Add(a, uint32(f)+1552)) = 0
n0:
	xj = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if xj != 0 {
		dw = xj
		goto nV
	}
	goto m8
nW:
	m.StepsLeft = b - 1
	dx = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(dx))) = 16
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = dx
	lW = dx
	goto nX
n1:
	lX = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+1552)) = lX
	if lX != 0 {
		xk = lX
		goto m9
	}
	goto n0
nY:
	Ph = *(*int32)(unsafe.Add(a, uint32(lW)))
	dy = Ph
	xg = xf << 4
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(dy+4))))
	if fZ == Pi {
		goto n3
	}
n4:
	xh = 16
	xi = xg - xh
	if xi != 0 {
		dy = dy + xh
		xg = xi
		goto n2
	}
	goto nZ
n3:
	Pj = *(*int32)(unsafe.Add(a, uint32(dy)))
	if Pj == f0 {
		goto n1
	}
	goto n4
G:
	if dn != 0 {
		vX = dn
		goto co
	}
	goto mf
bV:
	Pu = *(*int32)(unsafe.Add(a, uint32(S)+48))
	bw = *(*int32)(unsafe.Add(a, uint32(S)+36))
	xt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Pv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if xt == Pv {
		goto n5
	}
	zB = xt
n6:
	mR = zB + 1
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = mR
	if mR == 0 {
		goto n
	}
	QX = *(*int32)(unsafe.Add(a, uint32(z)))
	zC = 4
	gm = QX + mR<<(uint(zC)%32)
	zD = gm - zC
	mS = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = mS
	*(*int32)(unsafe.Add(a, uint32(gm-8))) = Pu
	*(*int32)(unsafe.Add(a, uint32(gm-16))) = bw
	*(*uint8)(unsafe.Add(a, uint32(gm-12))) = uint8(lZ)
	if mS == 0 {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(mS&-1048576)))
	if cu == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = zD
	cv = cu + 128
	zE = f + 1616
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+273)))
	if QY != 1 {
		goto J
	}
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	gn = *(*int32)(unsafe.Add(a, uint32(cu)+256))
	zG = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	if zG != 0 {
		goto n7
	}
n8:
	zK = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if zK != 0 {
		goto n9
	}
oa:
	Q3 = *(*int32)(unsafe.Add(a, uint32(cv)+28))
	if Q3 != 0 {
		goto ob
	}
oc:
	*(*int32)(unsafe.Add(a, uint32(cv)+28)) = 0
	Q5 = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(cv)+28)) = Q5
	Q6 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Q7 = *(*int32)(unsafe.Add(a, uint32(cv)+24))
	if uint32(Q6) < uint32(Q7) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3388(m, cu, 20)
	a = m.M
	b = m.StepsLeft
J:
	switch lZ - 1 {
	case 0:
		goto od
	case 1:
		goto oe
	case 2:
		goto of
	default:
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = Rc | 512
	goto G
mg:
	*(*int32)(unsafe.Add(a, uint32(lY)+20)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, bn)
	a = m.M
	b = m.StepsLeft
	i = f
	aA = f2
	aB = dl
	aC = dm
	goto j
mh:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+40)))
	if uint32(xs) < 4 {
		z = dz
		lZ = xs
		goto bV
	}
	goto a
og:
	m.StepsLeft = b - 1
	Fn6684(m, bn)
	a = m.M
	b = m.StepsLeft
	i = f
	aA = f2
	aB = dl
	aC = dm
	goto j
n5:
	dA = 0
	Pw = m.G0
	xu = 16
	an = Pw - xu
	m.G0 = an
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if f3 != xu {
		goto oh
	}
	m.StepsLeft = b - 1
	l5 = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if l5 == 0 {
		ct = dA
		goto K
	}
	xv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if xv == 0 {
		goto a6
	}
	bR = 0
oi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = l5 + bR
	xw = 4
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(bR+20))))
	*(*uint8)(unsafe.Add(a, uint32(f5+xw))) = uint8(xx)
	if uint32(xx) < uint32(xw) {
		goto oj
	}
a7:
	goto a
ok:
	if ct == 0 {
		goto og
	}
	QW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	zB = QW
	goto n6
K:
	m.G0 = an + 16
	goto ok
a8:
	m.StepsLeft = b - 1
	Fn1062(m, mO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = mQ
	*(*int32)(unsafe.Add(a, uint32(z))) = mP
	ct = 1
	goto K
ol:
	m.StepsLeft = b - 1
	zA = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if zA != 0 {
		mO = f3
		mP = zA
		mQ = 1
		goto a8
	}
	ct = dA
	goto K
om:
	mq = 1
	yx = 0
	yy = f4 << 5
	mr = f4<<(uint(mq)%32) | base.B2i32(15 < uint32(mq<<(uint(yx-base.I32_clz(yy-mq))%32)-yy))
	m.StepsLeft = b - 1
	gc = Fn1061(m, mr<<4)
	a = m.M
	b = m.StepsLeft
	if gc == yx {
		ct = dA
		goto K
	}
	gd = dA
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = gd + gc
	ms = 4
	gf = f3 + gd
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(gf+ms))))
	*(*uint8)(unsafe.Add(a, uint32(ge+ms))) = uint8(yz)
	if uint32(yz) < uint32(ms) {
		goto oo
	}
	goto a7
oh:
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if f4 == 0 {
		goto ol
	}
	if uint32(f4) < 67108864 {
		goto om
	}
	ct = dA
	goto K
a6:
	yw = 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = yw
	*(*int32)(unsafe.Add(a, uint32(z))) = l5
	ct = yw
	goto K
op:
	x6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if x6 == 0 {
		goto a6
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(z)))
	PT = m.G1
	bx = x7 + 12
oq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if cn == 0 {
		goto h
	}
	co = cn & -1048576
	x8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if x8 == 0 {
		goto or
	}
	dD = x8
os:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bx
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+273)))
	if P3 != 1 {
		goto h
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(dD)+156))
	if P4 == bx {
		goto ot
	}
	aM = dD + 128
	P5 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if P5 == 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	yb = -2
	mj = *(*int32)(unsafe.Add(a, uint32(an+12)))
	yc = mj * -480352335
	if uint32(yc) <= 1 {
		goto ou
	}
	ga = yc & yb
ov:
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ye = int32(uint32(ga) >> (uint(yd) % 32))
	yf = ye << 2
	yg = dE + yf
	mk = *(*int32)(unsafe.Add(a, uint32(yg)))
	if mk == 0 {
		goto h
	}
	yh = 32 - yd
	if dE != 0 {
		goto ow
	}
	yi = 0
ox:
	yj = dE + yi<<2
	if ga == mk&-2 {
		goto oy
	}
oz:
	yk = -1
	yl = int32(int64(yk<<(uint(yh)%32)) ^ int64(yk))
	ym = yl & (ye + 1)
	yn = dE + ym<<2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	if yo == 0 {
		goto h
	}
	ml = 2
	mm = yo
	mn = ym
	yp = yn
oA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga == mm&-2 {
		goto oB
	}
oC:
	yq = (ml + mn) & yl
	yr = dE + yq<<2
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	if ys != 0 {
		ml = ml + 1
		mm = ys
		mn = yq
		yp = yr
		goto oA
	}
h:
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(bx-8))))
	if uint32(Qd) < 4 {
		goto oD
	}
	goto a7
a9:
	if uint32(bR+32) < uint32(xv<<4+16) {
		bR = xy
		goto oi
	}
	goto op
oE:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	goto a9
oj:
	xy = bR + 16
	Px = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = Px
	Py = *(*int32)(unsafe.Add(a, uint32(bR+24)))
	*(*int32)(unsafe.Add(a, uint32(f5+8))) = Py
	f6 = bR + 28
	l6 = *(*int32)(unsafe.Add(a, uint32(f6)))
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(f6))) = xz
	l7 = f5 + 12
	if l6 == xz {
		goto oE
	}
	xA = l6 & -1048576
	dB = *(*int32)(unsafe.Add(a, uint32(xA)))
	if dB == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = f6
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+273)))
	if Pz != 1 {
		goto k
	}
	PA = *(*int32)(unsafe.Add(a, uint32(dB)+156))
	if PA == f6 {
		goto oF
	}
	aL = dB + 128
	PB = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if PB == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	xB = -2
	l8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	xC = l8 * -480352335
	if uint32(xC) <= 1 {
		goto oG
	}
	f7 = xC & xB
oH:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	xE = int32(uint32(f7) >> (uint(xD) % 32))
	xF = xE << 2
	xG = dC + xF
	l9 = *(*int32)(unsafe.Add(a, uint32(xG)))
	if l9 == 0 {
		goto k
	}
	xH = 32 - xD
	if dC != 0 {
		goto oI
	}
	xI = 0
oJ:
	xJ = dC + xI<<2
	if f7 == l9&-2 {
		goto oK
	}
oL:
	xK = -1
	xL = int32(int64(xK<<(uint(xH)%32)) ^ int64(xK))
	xM = xL & (xE + 1)
	xN = dC + xM<<2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	if xO == 0 {
		goto k
	}
	ma = 2
	mb = xO
	mc = xM
	xP = xN
oM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f7 == mb&-2 {
		goto oN
	}
oO:
	xQ = (ma + mc) & xL
	xR = dC + xQ<<2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	if xS != 0 {
		ma = ma + 1
		mb = xS
		mc = xQ
		xP = xR
		goto oM
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l7))) = l6
	cl = *(*int32)(unsafe.Add(a, uint32(xA)))
	if cl == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = l7
	cm = cl + 128
	xW = an + 12
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+273)))
	if PJ != 1 {
		goto aq
	}
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cl)+256))
	xY = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	if xY != 0 {
		goto oP
	}
oQ:
	x2 = *(*int32)(unsafe.Add(a, uint32(f9)+84))
	if x2 != 0 {
		goto oR
	}
oS:
	PO = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	if PO != 0 {
		goto oT
	}
oU:
	*(*int32)(unsafe.Add(a, uint32(cm)+28)) = 0
	PQ = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(cm)+28)) = PQ
	PR = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	PS = *(*int32)(unsafe.Add(a, uint32(cm)+24))
	if uint32(PR) < uint32(PS) {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn3388(m, cl, 20)
	a = m.M
	b = m.StepsLeft
aq:
	goto a9
oF:
	*(*int32)(unsafe.Add(a, uint32(dB)+156)) = 0
	goto k
oG:
	f7 = xB
	goto oH
oI:
	xI = int32(1) << (uint(xH) % 32)
	goto oJ
b1:
	if uint32(md) < 2 {
		goto k
	}
	if md&1 != 0 {
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
oW:
	PF = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	xU = 1
	xV = PF - xU
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = xV
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	PH = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if PH != 0 {
		goto oX
	}
	f8 = 0
oY:
	if base.B2i32(uint32(f8) < 5)|base.B2i32(uint32(int32(uint32(f8)>>2)) < uint32(xV)) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	PI = Fn1135(m, aL, int32(uint32(f8)>>1))
	a = m.M
	b = m.StepsLeft
	goto k
oK:
	PC = *(*int32)(unsafe.Add(a, uint32(xF+xJ)))
	if PC == l8 {
		md = l9
		me = xG
		goto b1
	}
	goto oL
oN:
	PD = *(*int32)(unsafe.Add(a, uint32(xJ+mc<<2)))
	if PD == l8 {
		md = mb
		me = xP
		goto b1
	}
	goto oO
oV:
	xT = 1
	*(*int32)(unsafe.Add(a, uint32(me))) = xT
	PE = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = PE + xT
	goto oW
oX:
	f8 = xU << (uint(32-PG) % 32)
	goto oY
oZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oP:
	PK = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	mf = PK
	xZ = xY << 2
o0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PL = *(*int32)(unsafe.Add(a, uint32(mf)))
	if uint32(xX-PL) <= 1048575 {
		goto aq
	}
	x0 = 4
	x1 = xZ - x0
	if x1 != 0 {
		mf = mf + x0
		xZ = x1
		goto o0
	}
	goto oQ
oR:
	PM = *(*int32)(unsafe.Add(a, uint32(f9)+80))
	mg = PM
	x3 = x2 << 2
o1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PN = *(*int32)(unsafe.Add(a, uint32(mg)))
	if uint32(xX-PN) <= 1048575 {
		goto aq
	}
	x4 = 4
	x5 = x3 - x4
	if x5 != 0 {
		mg = mg + x4
		x3 = x5
		goto o1
	}
	goto oS
oT:
	m.StepsLeft = b - 1
	PP = Fn1535(m, cm, cl+156)
	a = m.M
	b = m.StepsLeft
	if PP == 0 {
		goto oZ
	}
	goto oU
or:
	mh = *(*int32)(unsafe.Add(a, uint32(co)+32))
	PU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mh)+8))))
	if PU == 0 {
		goto h
	}
	PV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(co+int32(uint32(cn)>>6)&16380-192)))))
	if int32(uint32(PV)>>(uint(int32(uint32(cn)>>3))%32))&1 != 0 {
		mi = co
		goto b2
	}
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+16)))
	if PW == 1 {
		goto o2
	}
o3:
	P0 = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(cn&-4096)+4)))
	P2 = *(*int32)(unsafe.Add(a, uint32(P1<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, P0, cn, P2)
	a = m.M
	b = m.StepsLeft
	x9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if x9 == 0 {
		goto h
	}
	mi = x9 & -1048576
b2:
	ya = *(*int32)(unsafe.Add(a, uint32(mi)))
	if ya == 0 {
		goto h
	}
	dD = ya
	goto os
o2:
	PX = *(*int32)(unsafe.Add(a, uint32(co)+4))
	PY = *(*int32)(unsafe.Add(a, uint32(PX)+68))
	PZ = *(*int32)(unsafe.Add(a, uint32(PT+172)))
	if PY != PZ {
		mi = co
		goto b2
	}
	goto o3
ot:
	*(*int32)(unsafe.Add(a, uint32(dD)+156)) = 0
	goto h
ou:
	ga = yb
	goto ov
ow:
	yi = int32(1) << (uint(yh) % 32)
	goto ox
b3:
	if uint32(mo) < 2 {
		goto h
	}
	if mo&1 != 0 {
		goto o4
	}
	*(*int32)(unsafe.Add(a, uint32(mp))) = 0
o5:
	P9 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	yu = 1
	yv = P9 - yu
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = yv
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	Qb = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if Qb != 0 {
		goto o6
	}
	gb = 0
o7:
	if base.B2i32(uint32(gb) < 5)|base.B2i32(uint32(int32(uint32(gb)>>2)) < uint32(yv)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Qc = Fn1135(m, aM, int32(uint32(gb)>>1))
	a = m.M
	b = m.StepsLeft
	goto h
oy:
	P6 = *(*int32)(unsafe.Add(a, uint32(yf+yj)))
	if P6 == mj {
		mo = mk
		mp = yg
		goto b3
	}
	goto oz
oB:
	P7 = *(*int32)(unsafe.Add(a, uint32(yj+mn<<2)))
	if P7 == mj {
		mo = mm
		mp = yp
		goto b3
	}
	goto oC
o4:
	yt = 1
	*(*int32)(unsafe.Add(a, uint32(mp))) = yt
	P8 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = P8 + yt
	goto o5
o6:
	gb = yu << (uint(32-Qa) % 32)
	goto o7
oD:
	if uint32(x7+x6<<4) <= uint32(bx+4) {
		goto a6
	}
	bx = bx + 16
	goto oq
o8:
	if y9 == 0 {
		goto o9
	}
	QA = m.G1
	by = mE + 12
pa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(by)))
	if cr == 0 {
		goto i
	}
	cs = cr & -1048576
	zc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if zc == 0 {
		goto pb
	}
	dH = zc
pc:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = by
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+273)))
	if QK != 1 {
		goto i
	}
	QL = *(*int32)(unsafe.Add(a, uint32(dH)+156))
	if QL == by {
		goto pd
	}
	aO = dH + 128
	QM = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if QM == 0 {
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	zf = -2
	mH = *(*int32)(unsafe.Add(a, uint32(an+12)))
	zg = mH * -480352335
	if uint32(zg) <= 1 {
		goto pe
	}
	gk = zg & zf
pf:
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	zi = int32(uint32(gk) >> (uint(zh) % 32))
	zj = zi << 2
	zk = dI + zj
	mI = *(*int32)(unsafe.Add(a, uint32(zk)))
	if mI == 0 {
		goto i
	}
	zl = 32 - zh
	if dI != 0 {
		goto pg
	}
	zm = 0
ph:
	zn = dI + zm<<2
	if gk == mI&-2 {
		goto pi
	}
pj:
	zo = -1
	zp = int32(int64(zo<<(uint(zl)%32)) ^ int64(zo))
	zq = zp & (zi + 1)
	zr = dI + zq<<2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	if zs == 0 {
		goto i
	}
	mJ = 2
	mK = zs
	mL = zq
	zt = zr
pk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gk == mK&-2 {
		goto pl
	}
pm:
	zu = (mJ + mL) & zp
	zv = dI + zu<<2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	if zw != 0 {
		mJ = mJ + 1
		mK = zw
		mL = zu
		zt = zv
		goto pk
	}
i:
	QU = int32(*(*uint8)(unsafe.Add(a, uint32(by-8))))
	if uint32(QU) < 4 {
		goto pn
	}
	goto a7
ba:
	mE = *(*int32)(unsafe.Add(a, uint32(z)))
	y9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	za = mE + y9<<4
	zb = gd + 16
	if uint32(f3+zb) < uint32(za) {
		gd = zb
		goto on
	}
	goto o8
po:
	*(*int32)(unsafe.Add(a, uint32(mu))) = 0
	goto ba
oo:
	Qe = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = Qe
	yA = 8
	Qf = *(*int32)(unsafe.Add(a, uint32(gf+yA)))
	*(*int32)(unsafe.Add(a, uint32(ge+yA))) = Qf
	yB = 12
	gg = gf + yB
	mt = *(*int32)(unsafe.Add(a, uint32(gg)))
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(gg))) = yC
	mu = ge + yB
	if mt == yC {
		goto po
	}
	yD = mt & -1048576
	dF = *(*int32)(unsafe.Add(a, uint32(yD)))
	if dF == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = gg
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+273)))
	if Qg != 1 {
		goto l
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(dF)+156))
	if Qh == gg {
		goto pp
	}
	aN = dF + 128
	Qi = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if Qi == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	yE = -2
	mv = *(*int32)(unsafe.Add(a, uint32(an+12)))
	yF = mv * -480352335
	if uint32(yF) <= 1 {
		goto pq
	}
	gh = yF & yE
pr:
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	yH = int32(uint32(gh) >> (uint(yG) % 32))
	yI = yH << 2
	yJ = dG + yI
	mw = *(*int32)(unsafe.Add(a, uint32(yJ)))
	if mw == 0 {
		goto l
	}
	yK = 32 - yG
	if dG != 0 {
		goto ps
	}
	yL = 0
pt:
	yM = dG + yL<<2
	if gh == mw&-2 {
		goto pu
	}
pv:
	yN = -1
	yO = int32(int64(yN<<(uint(yK)%32)) ^ int64(yN))
	yP = yO & (yH + 1)
	yQ = dG + yP<<2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	if yR == 0 {
		goto l
	}
	mx = 2
	my = yR
	mz = yP
	yS = yQ
pw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gh == my&-2 {
		goto px
	}
py:
	yT = (mx + mz) & yO
	yU = dG + yT<<2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	if yV != 0 {
		mx = mx + 1
		my = yV
		mz = yT
		yS = yU
		goto pw
	}
l:
	*(*int32)(unsafe.Add(a, uint32(mu))) = mt
	cp = *(*int32)(unsafe.Add(a, uint32(yD)))
	if cp == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = mu
	cq = cp + 128
	yZ = an + 12
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+273)))
	if Qq != 1 {
		goto ar
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	gj = *(*int32)(unsafe.Add(a, uint32(cp)+256))
	y1 = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	if y1 != 0 {
		goto pz
	}
pA:
	y5 = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if y5 != 0 {
		goto pB
	}
pC:
	Qv = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	if Qv != 0 {
		goto pD
	}
pE:
	*(*int32)(unsafe.Add(a, uint32(cq)+28)) = 0
	Qx = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(cq)+28)) = Qx
	Qy = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	Qz = *(*int32)(unsafe.Add(a, uint32(cq)+24))
	if uint32(Qy) < uint32(Qz) {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn3388(m, cp, 20)
	a = m.M
	b = m.StepsLeft
ar:
	goto ba
pp:
	*(*int32)(unsafe.Add(a, uint32(dF)+156)) = 0
	goto l
pq:
	gh = yE
	goto pr
ps:
	yL = int32(1) << (uint(yK) % 32)
	goto pt
b4:
	if uint32(mA) < 2 {
		goto l
	}
	if mA&1 != 0 {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = 0
pG:
	Qm = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	yX = 1
	yY = Qm - yX
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = yY
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	Qo = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if Qo != 0 {
		goto pH
	}
	gi = 0
pI:
	if base.B2i32(uint32(gi) < 5)|base.B2i32(uint32(int32(uint32(gi)>>2)) < uint32(yY)) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Qp = Fn1135(m, aN, int32(uint32(gi)>>1))
	a = m.M
	b = m.StepsLeft
	goto l
pu:
	Qj = *(*int32)(unsafe.Add(a, uint32(yI+yM)))
	if Qj == mv {
		mA = mw
		mB = yJ
		goto b4
	}
	goto pv
px:
	Qk = *(*int32)(unsafe.Add(a, uint32(yM+mz<<2)))
	if Qk == mv {
		mA = my
		mB = yS
		goto b4
	}
	goto py
pF:
	yW = 1
	*(*int32)(unsafe.Add(a, uint32(mB))) = yW
	Ql = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = Ql + yW
	goto pG
pH:
	gi = yX << (uint(32-Qn) % 32)
	goto pI
pJ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pz:
	Qr = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	mC = Qr
	y2 = y1 << 2
pK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(mC)))
	if uint32(y0-Qs) <= 1048575 {
		goto ar
	}
	y3 = 4
	y4 = y2 - y3
	if y4 != 0 {
		mC = mC + y3
		y2 = y4
		goto pK
	}
	goto pA
pB:
	Qt = *(*int32)(unsafe.Add(a, uint32(gj)+80))
	mD = Qt
	y6 = y5 << 2
pL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(mD)))
	if uint32(y0-Qu) <= 1048575 {
		goto ar
	}
	y7 = 4
	y8 = y6 - y7
	if y8 != 0 {
		mD = mD + y7
		y6 = y8
		goto pL
	}
	goto pC
pD:
	m.StepsLeft = b - 1
	Qw = Fn1535(m, cq, cp+156)
	a = m.M
	b = m.StepsLeft
	if Qw == 0 {
		goto pJ
	}
	goto pE
o9:
	mO = mE
	mP = gc
	mQ = mr
	goto a8
pM:
	QV = *(*int32)(unsafe.Add(a, uint32(z)))
	mO = QV
	mP = gc
	mQ = mr
	goto a8
pb:
	mF = *(*int32)(unsafe.Add(a, uint32(cs)+32))
	QB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mF)+8))))
	if QB == 0 {
		goto i
	}
	QC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs+int32(uint32(cr)>>6)&16380-192)))))
	if int32(uint32(QC)>>(uint(int32(uint32(cr)>>3))%32))&1 != 0 {
		mG = cs
		goto b5
	}
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+16)))
	if QD == 1 {
		goto pN
	}
pO:
	QH = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(cr&-4096)+4)))
	QJ = *(*int32)(unsafe.Add(a, uint32(QI<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, QH, cr, QJ)
	a = m.M
	b = m.StepsLeft
	zd = *(*int32)(unsafe.Add(a, uint32(by)))
	if zd == 0 {
		goto i
	}
	mG = zd & -1048576
b5:
	ze = *(*int32)(unsafe.Add(a, uint32(mG)))
	if ze == 0 {
		goto i
	}
	dH = ze
	goto pc
pN:
	QE = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	QF = *(*int32)(unsafe.Add(a, uint32(QE)+68))
	QG = *(*int32)(unsafe.Add(a, uint32(QA+172)))
	if QF != QG {
		mG = cs
		goto b5
	}
	goto pO
pd:
	*(*int32)(unsafe.Add(a, uint32(dH)+156)) = 0
	goto i
pe:
	gk = zf
	goto pf
pg:
	zm = int32(1) << (uint(zl) % 32)
	goto ph
b6:
	if uint32(mM) < 2 {
		goto i
	}
	if mM&1 != 0 {
		goto pP
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = 0
pQ:
	QQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	zy = 1
	zz = QQ - zy
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = zz
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	QS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if QS != 0 {
		goto pR
	}
	gl = 0
pS:
	if base.B2i32(uint32(gl) < 5)|base.B2i32(uint32(int32(uint32(gl)>>2)) < uint32(zz)) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	QT = Fn1135(m, aO, int32(uint32(gl)>>1))
	a = m.M
	b = m.StepsLeft
	goto i
pi:
	QN = *(*int32)(unsafe.Add(a, uint32(zj+zn)))
	if QN == mH {
		mM = mI
		mN = zk
		goto b6
	}
	goto pj
pl:
	QO = *(*int32)(unsafe.Add(a, uint32(zn+mL<<2)))
	if QO == mH {
		mM = mK
		mN = zt
		goto b6
	}
	goto pm
pP:
	zx = 1
	*(*int32)(unsafe.Add(a, uint32(mN))) = zx
	QP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = QP + zx
	goto pQ
pR:
	gl = zy << (uint(32-QR) % 32)
	goto pS
pn:
	if uint32(za) <= uint32(by+4) {
		goto pM
	}
	by = by + 16
	goto pa
pT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n7:
	QZ = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	mT = QZ
	zH = zG << 2
pU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q0 = *(*int32)(unsafe.Add(a, uint32(mT)))
	if uint32(zF-Q0) <= 1048575 {
		goto J
	}
	zI = 4
	zJ = zH - zI
	if zJ != 0 {
		mT = mT + zI
		zH = zJ
		goto pU
	}
	goto n8
n9:
	Q1 = *(*int32)(unsafe.Add(a, uint32(gn)+80))
	mU = Q1
	zL = zK << 2
pV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(mU)))
	if uint32(zF-Q2) <= 1048575 {
		goto J
	}
	zM = 4
	zN = zL - zM
	if zN != 0 {
		mU = mU + zM
		zL = zN
		goto pV
	}
	goto oa
ob:
	m.StepsLeft = b - 1
	Q4 = Fn1535(m, cv, cu+156)
	a = m.M
	b = m.StepsLeft
	if Q4 == 0 {
		goto pT
	}
	goto oc
of:
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+24)))
	Rb = Ra | 8
	*(*uint8)(unsafe.Add(a, uint32(bw)+24)) = uint8(Rb)
	goto G
oe:
	Q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+4)) = uint8(Q9)
	goto G
od:
	Q8 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = Q8 | 16
	goto G
cg:
	m.StepsLeft = b - 1
	Fn1062(m, zO)
	a = m.M
	b = m.StepsLeft
	goto ch
ck:
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(gq+40))))
	if 4 <= uint32(Rn) {
		goto a
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn1062(m, gp)
	a = m.M
	b = m.StepsLeft
	goto cn
}
func Fn6130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, vH, n, vI, hL, aM, vJ, vK, vL, hM, vM, hN, hO, vN, X, hP int32
	var bD, vO, vP, hQ, vQ, vR, vS, vT, aN, hR, db, vU, vV, hS, vW, vX int32
	var vY, vZ, v0, v1, v2, v3, v4, b7, hT, hU, hV, ev, v5, hW, v6, aO int32
	var v7, v8, ew, hX, v9, wa, hY, wb, hZ, h0, h1, wc, wd, dc, h2, o int32
	var c, aF, h3, we, h4, wf, wg, wh, wi, wj, wk, N, ex, wl, h5, wm int32
	var h6, h7, wn, wo, h8, h9, wp, wq, a9, ai, wr, ws, ia, ib, ic, O int32
	var id, bE, wt, wu, ie, wv, ww, wx, wy, aP, ig, dd, wz, wA, ih, wB int32
	var wC, wD, wE, wF, wG, wH, wI, wJ, b8, ii, ij, ik, ey, wK, il, wL int32
	var z, im, in, wM, wN, io, wO, ip, I, iq, p, wP, wQ, de, ir, is int32
	var it, df, q, wR, wS, dg, iu, iv, iw, ix, iy, iz, wT, wU, wV, l int32
	var iA, wW, wX, wY, ez, iB, iC, iD, wZ, ba, w0, d, P, w1, w2, w3 int32
	var w4, w5, iE, al, w6, w7, iF, w8, w9, xa, xb, aQ, iG, xc, xd, iH int32
	var xe, xf, xg, xh, xi, xj, xk, xl, xm, b9, iI, iJ, iK, eA, xn, iL int32
	var xo, bb, xp, iM, eB, eC, xq, xr, dh, eD, iN, ca, eE, iO, iP, iQ int32
	var iR, eF, iS, bF, iT, di, iU, xs, xt, iV, xu, eG, dj, dk, eH, iW int32
	var iX, iY, A, eI, xv, xw, r, xx, xy, iZ, eJ, xz, xA, xB, i0, xC int32
	var xD, eK, xE, i1, i2, i3, i4, xF, xG, eL, xH, i5, i6, i7, i8, xI int32
	var xJ, eM, xK, i9, ja, jb, eN, xL, jc, jd, je, jf, xM, xN, dl, xO int32
	var jg, jh, ji, xP, jj, jk, jl, jm, xQ, xR, eO, xS, jn, jo, jp, dm int32
	var xT, jq, jr, js, xU, jt, ju, jv, jw, xV, xW, cb, xX, jx, jy, jz int32
	var xY, jA, jB, jC, xZ, jD, jE, jF, jG, x0, x1, am, jH, x2, x3, x4 int32
	var x5, jI, jJ, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, jK, cc, eP int32
	var jL, jM, jN, jO, eQ, jP, eR, jQ, eS, yg, dn, cd, yh, eT, jR, jS int32
	var yi, yj, bc, Y, jT, bG, yk, yl, jU, ym, yn, yo, yp, aR, jV, yq int32
	var yr, jW, ys, yt, yu, yv, yw, yx, yy, yz, yA, ce, jX, jY, jZ, eU int32
	var yB, j0, yC, j1, yD, yE, j2, j3, yF, yG, yH, yI, bH, yJ, yK, eV int32
	var bd, yL, e, Q, yM, yN, yO, yP, yQ, j4, an, yR, yS, j5, yT, yU int32
	var yV, yW, aS, j6, yX, yY, j7, yZ, y0, y1, y2, y3, y4, y5, y6, y7 int32
	var cf, j8, j9, ka, eW, y8, kb, y9, be, za, kc, eX, eY, zb, zc, eZ int32
	var e0, e1, kd, cg, e2, ke, kf, kg, kh, e3, ki, bI, kj, do, kk, zd int32
	var ze, kl, zf, dp, e4, dq, km, e5, kn, ko, D, dr, zg, zh, s, zi int32
	var zj, kp, e6, zk, zl, zm, kq, zn, zo, e7, zp, kr, ks, kt, ku, zq int32
	var zr, e8, zs, kv, kw, kx, ky, zt, zu, e9, zv, kz, kA, kB, fa, zw int32
	var kC, kD, kE, kF, zx, zy, ds, zz, kG, kH, kI, zA, kJ, kK, kL, kM int32
	var zB, zC, fb, zD, kN, kO, kP, dt, zE, kQ, kR, kS, zF, kT, kU, kV int32
	var kW, zG, zH, ch, zI, kX, kY, kZ, zJ, k0, k1, k2, zK, k3, k4, k5 int32
	var k6, zL, zM, ao, k7, zN, zO, zP, zQ, k8, k9, zR, zS, zT, zU, zV int32
	var zW, zX, zY, zZ, z0, la, ci, fc, lb, lc, ld, le, fd, lf, fe, lg int32
	var ff, z1, du, cj, z2, fg, lh, li, z3, ck, fh, lj, lk, ll, lm, fi int32
	var ln, lo, bf, Z, lp, bJ, z4, z5, lq, z6, z7, z8, z9, aT, lr, Aa int32
	var Ab, ls, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, cl, lt, lu, lv, fj int32
	var Al, lw, Am, lx, An, Ao, ly, lz, Ap, Aq, Ar, As, bK, At, Au, fk int32
	var bg, Av, f, R, Aw, Ax, Ay, Az, AA, lA, ap, AB, AC, lB, AD, AE int32
	var AF, AG, aU, lC, AH, AI, lD, AJ, AK, AL, AM, AN, AO, AP, AQ, AR int32
	var cm, lE, lF, lG, fl, AS, lH, AT, bh, AU, lI, fm, fn, AV, AW, fo int32
	var fp, fq, lJ, cn, fr, lK, lL, lM, lN, fs, lO, bL, lP, dv, lQ, AX int32
	var AY, lR, AZ, dw, ft, dx, lS, fu, lT, lU, E, dy, A0, A1, t, A2 int32
	var A3, lV, fv, A4, A5, A6, lW, A7, A8, fw, A9, lX, lY, lZ, l2, Ba int32
	var Bb, fx, Bc, l3, l4, l5, l6, Bd, Be, fy, Bf, l7, l8, l9, fz, Bg int32
	var ma, mb, mc, md, Bh, Bi, dz, Bj, me, mf, mg, Bk, mh, mi, mj, mk int32
	var Bl, Bm, fA, Bn, ml, mm, mn, dA, Bo, mo, mp, mq, Bp, mr, ms, mt int32
	var mu, Bq, Br, co, Bs, mv, mw, mx, Bt, my, mz, mA, Bu, mB, mC, mD int32
	var mE, Bv, Bw, aq, mF, Bx, By, Bz, BA, mG, mH, BB, BC, BD, BE, BF int32
	var BG, BH, BI, BJ, BK, mI, cp, fB, mJ, mK, mL, mM, fC, mN, fD, mO int32
	var fE, BL, dB, cq, BM, fF, mP, mQ, BN, BO, bi, aa, mR, bM, BP, BQ int32
	var mS, BR, BS, BT, BU, aV, mT, BV, BW, mU, BX, BY, BZ, B0, B1, B2 int32
	var B3, B4, B5, cr, mV, mW, mX, fG, B6, mY, B7, mZ, B8, B9, m0, m1 int32
	var Ca, Cb, Cc, Cd, bN, Ce, Cf, fH, Cg, Ch, bj, m2, Ci, j, S, Cj int32
	var Ck, Cl, Cm, Cn, m3, ar, Co, Cp, m4, Cq, Cr, Cs, Ct, aW, m5, Cu int32
	var Cv, m6, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, cs, m7, m8, m9, fI int32
	var CF, na, CG, bk, CH, nb, fJ, fK, CI, CJ, nc, ct, fL, dC, dD, cu int32
	var nd, dE, ne, nf, CK, ng, CL, CM, dF, dG, fM, nh, fN, ni, nj, nk int32
	var fO, fP, F, CN, CO, u, CP, CQ, nl, fQ, CR, CS, CT, nm, CU, CV int32
	var fR, CW, nn, no, np, nq, CX, CY, fS, CZ, nr, ns, nt, nu, C0, C1 int32
	var fT, C2, nv, nw, nx, fU, C3, ny, nz, nA, nB, C4, C5, dH, C6, nC int32
	var nD, nE, C7, nF, nG, nH, nI, C8, C9, fV, Da, nJ, nK, nL, dI, Db int32
	var nM, nN, nO, Dc, nP, nQ, nR, nS, Dd, De, cv, Df, nT, nU, nV, Dg int32
	var nW, nX, nY, Dh, nZ, n0, n1, n2, Di, Dj, as, n3, Dk, Dl, Dm, Dn int32
	var n4, n5, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, fW, n6, fX, Dy int32
	var dJ, cw, Dz, fY, n7, n8, DA, ab, n9, bO, DB, DC, oa, DD, DE, DF int32
	var DG, aX, ob, DH, DI, oc, DJ, DK, DL, DM, DN, DO, DP, DQ, DR, cx int32
	var od, oe, of, fZ, DS, og, DT, oh, DU, DV, oi, oj, DW, DX, DY, DZ int32
	var bP, D0, D1, f0, bl, ok, D2, k, T, D3, D4, D5, D6, D7, ol, at int32
	var D8, D9, om, Ea, Eb, Ec, Ed, aY, on, Ee, Ef, oo, Eg, Eh, Ei, Ej int32
	var Ek, El, Em, En, Eo, cy, op, oq, or, f1, Ep, os, Eq, bm, Er, ot int32
	var f2, f3, Es, Et, ou, cz, f4, dK, dL, cA, ov, ow, dM, ox, oy, Eu int32
	var oz, Ev, Ew, dN, dO, f5, oA, f6, oB, oC, oD, f7, f8, G, Ex, Ey int32
	var v, Ez, EA, oE, f9, EB, EC, ED, oF, EE, EF, ga, EG, oG, oH, oI int32
	var oJ, EH, EI, gb, EJ, oK, oL, oM, oN, EK, EL, gc, EM, oO, oP, oQ int32
	var gd, EN, oR, oS, oT, oU, EO, EP, dP, EQ, oV, oW, oX, ER, oY, oZ int32
	var o0, o1, ES, ET, ge, EU, o2, o3, o4, dQ, EV, o5, o6, o7, EW, o8 int32
	var o9, pa, pb, EX, EY, cB, EZ, pc, pd, pe, E0, pf, pg, ph, E1, pi int32
	var pj, pk, pl, E2, E3, au, pm, E4, E5, E6, E7, pn, po, E8, E9, Fa int32
	var Fb, Fc, Fd, Fe, Ff, Fg, Fh, gf, pp, gg, Fi, dR, cC, Fj, gh, pq int32
	var pr, Fk, ac, ps, bQ, Fl, Fm, pt, Fn, Fo, Fp, Fq, aZ, pu, Fr, Fs int32
	var pv, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, cD, pw, px, py, gi, FC int32
	var pz, FD, pA, FE, FF, pB, pC, FG, FH, FI, FJ, bR, FK, FL, gj, bn int32
	var FM, g, U, FN, FO, FP, FQ, FR, pD, av, FS, FT, pE, FU, FV, FW int32
	var FX, a0, pF, FY, FZ, pG, F0, F1, F2, F3, F4, F5, F6, F7, F8, cE int32
	var pH, pI, pJ, gk, F9, pK, Ga, bo, Gb, pL, gl, gm, Gc, Gd, dS, gn int32
	var pM, pN, gp, pO, pP, dT, a1, pQ, dU, pR, Ge, Gf, pS, Gg, gq, dV int32
	var dW, gr, pT, pU, pV, B, gs, Gh, Gi, w, Gj, Gk, pW, gt, Gl, Gm int32
	var Gn, pX, Go, Gp, gu, Gq, pY, pZ, p0, p1, Gr, Gs, gv, Gt, p2, p3 int32
	var p4, p5, Gu, Gv, gw, Gw, p6, p7, p8, gx, Gx, p9, qa, qb, qc, Gy int32
	var Gz, dX, GA, qd, qe, qf, GB, qg, qh, qi, qj, GC, GD, gy, GE, qk int32
	var ql, qm, dY, GF, qn, qo, qp, GG, qq, qr, qs, qt, GH, GI, cF, GJ int32
	var qu, qv, qw, GK, qx, qy, qz, GL, qA, qB, qC, qD, GM, GN, aw, qE int32
	var GO, GP, GQ, GR, qF, qG, GS, GT, GU, GV, GW, GX, GY, GZ, G1, G2 int32
	var qH, qI, gz, qJ, qK, dZ, gA, qL, gB, G3, d0, cG, G4, gC, qM, qN int32
	var G5, d1, d2, aG, ad, qO, bS, G6, G7, qP, G8, G9, Ha, Hb, a2, qQ int32
	var Hc, Hd, qR, He, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, cH, qS, qT, qU int32
	var gD, Hn, qV, Ho, qW, Hp, Hq, qX, qY, Hr, Hs, Ht, Hu, bT, Hv, Hw int32
	var gE, Hx, Hy, bp, Hz, h, V, HA, HB, HC, HD, HE, qZ, ax, HF, HG int32
	var q0, HH, HI, HJ, HK, a3, q1, HL, HM, q2, HN, HO, HP, HQ, HR, HS int32
	var HT, HU, HV, cI, q3, q4, q5, gF, HW, q6, HX, bq, HY, q7, gG, gH int32
	var HZ, H0, gI, gJ, d3, q8, cJ, aj, q9, ra, gK, rb, rc, rd, re, cK int32
	var bU, cL, rf, rg, rh, gL, ri, rj, rk, rl, ae, rm, rn, gM, ro, rp int32
	var rq, rr, gN, J, rs, d4, rt, H1, H2, ru, H3, gO, d5, cM, rv, gP int32
	var rw, rx, H, d6, H4, H5, x, H6, H7, ry, gQ, H8, H9, Ia, rz, Ib int32
	var Ic, gR, Id, rA, rB, rC, rD, Ie, If, gS, Ig, rE, rF, rG, rH, Ih int32
	var Ii, gT, Ij, rI, rJ, rK, gU, Ik, rL, rM, rN, rO, Il, Im, d7, In int32
	var rP, rQ, rR, Io, rS, rT, rU, rV, Ip, Iq, gV, Ir, rW, rX, rY, d8 int32
	var Is, rZ, r0, r1, It, r2, r3, r4, r5, Iu, Iv, cN, Iw, r6, r7, r8 int32
	var Ix, r9, sa, sb, Iy, sc, sd, se, sf, Iz, IA, ay, sg, IB, IC, ID int32
	var IE, sh, si, IF, IG, IH, II, IJ, IK, IL, IM, IN, IO, sj, cO, ak int32
	var sk, sl, gW, sm, sn, so, sp, cP, bV, cQ, sq, sr, ss, gX, st, su int32
	var sv, sw, af, sx, sy, gY, sz, sA, sB, sC, gZ, K, g0, sD, g1, IP int32
	var d9, cR, IQ, g2, sE, sF, IR, cS, bW, cT, sG, sH, sI, g3, sJ, sK int32
	var sL, sM, sN, ea, sO, ag, sP, bX, IS, IT, sQ, IU, IV, IW, IX, a4 int32
	var sR, IY, IZ, sS, I0, I1, I2, I3, I4, I5, I6, I7, I8, cU, sT, sU int32
	var sV, g4, I9, sW, Ja, sX, Jb, Jc, sY, sZ, Jd, Je, Jf, Jg, bY, Jh int32
	var Ji, g5, br, Jj, i, W, Jk, Jl, Jm, Jn, Jo, s0, az, Jp, Jq, s1 int32
	var Jr, Js, Jt, Ju, a5, s2, Jv, Jw, s3, Jx, Jy, Jz, JA, JB, JC, JD int32
	var JE, JF, cV, s4, s5, s6, g6, JG, s7, JH, bs, JI, s8, g7, g8, JJ int32
	var JK, eb, g9, s9, cW, ha, ta, tb, tc, td, hb, te, bZ, tf, ec, tg int32
	var JL, JM, th, JN, hc, ed, ee, hd, ti, tj, tk, C, he, JO, JP, y int32
	var JQ, JR, tl, hf, JS, JT, JU, tm, JV, JW, hg, JX, tn, to, tp, tq int32
	var JY, JZ, hh, J0, tr, ts, tt, tu, J1, J2, hi, J3, tv, tw, tx, hj int32
	var J4, ty, tz, tA, tB, J5, J6, ef, J7, tC, tD, tE, J8, tF, tG, tH int32
	var tI, J9, Ka, hk, Kb, tJ, tK, tL, eg, Kc, tM, tN, tO, Kd, tP, tQ int32
	var tR, tS, Ke, Kf, cX, Kg, tT, tU, tV, Kh, tW, tX, tY, Ki, tZ, t0 int32
	var t1, t2, Kj, Kk, aA, t3, Kl, Km, Kn, Ko, t4, t5, Kp, Kq, Kr, Ks int32
	var Kt, Ku, Kv, Kw, Kx, Ky, t6, cY, hl, t7, t8, t9, ua, hm, ub, hn int32
	var uc, ho, Kz, eh, cZ, KA, hp, ud, ue, KB, c0, hq, uf, ug, uh, ui int32
	var hr, uj, uk, bt, ah, ul, b0, KC, KD, um, KE, KF, KG, KH, a6, un int32
	var KI, KJ, uo, KK, KL, KM, KN, KO, KP, KQ, KR, KS, c1, up, uq, ur int32
	var hs, KT, us, KU, ut, KV, KW, uu, uv, KX, KY, KZ, K0, b1, K1, K2 int32
	var ht, K3, K4, K5, K6, K7, K8, uw, K9, La, Lb, Lc, Ld, Le, ux, Lf int32
	var Lg, Lh, Li, Lj, Lk, uy, Ll, Lm, Ln, Lo, Lp, Lq, uz, Lr, Ls, Lt int32
	var Lu, Lv, Lw, uA, Lx, Ly, Lz, LA, LB, LC, uB, LD, LE, LF, LG, LH int32
	var LI, uC, LJ, LK, LL, LM, LN, LO, uD, LP, LQ, LR, LS, LT, LU, uE int32
	var LV, LW, LX, LY, LZ, L0, uF, L3, L4, L5, L7, Ma, Mb, uG, Mc, Md int32
	var Me, Mf, Mg, Mh, uH, Mi, aH, Mj, Mk, Ml, Mm, hu, hv, hw, c2, Mn int32
	var Mo int32
	var uI, Mp, bu, hx, ei, uJ, uK, Mq, Mr, hy, Ms, Mt, Mu, hz, Mv, Mw float64
	var Mx, hA, My, Mz, MA, hB, MB, uL, c3, MC, MD, hC, uM, ME, bv, ej float64
	var uN, ek, uO, MF, MG, hD, el, uP, MH, MI, hE, MJ, MK, ML, hF, MM float64
	var c4, uQ, uR, uS, hG, uT, uU, uV, uW, uX, L, uY, uZ, aI, em, u0 int64
	var MN, aB, c5, u1, u2, u3, u4, u5, aJ, en, u6, MO, aC, c6, u7, eo int64
	var u8, u9, va, vb, vc, aK, ep, vd, MP, aD, c7, ve, vf, vg, vh, vi int64
	var b2, b3, MQ, bw, bx, vj, vk, vl, vm, b4, b5, MR, by, bz, vn, vo int64
	var vp, vq, b6, eq, MS, bA, c8, vr, vs, vt, vu, vv, hH, a7, hI, MT int64
	var hJ, er, a8, hK, es, vw, vx, vy, vz, aL, et, vA, MU, aE, c9, vB int64
	var eu, vC, vD, vE int64
	var vF, da, vG, bB float32
	bC = 0
	uI = float64(0)
	vH = m.G0
	n = vH - 80
	m.G0 = n
	vI = *(*int32)(unsafe.Add(a, uint32(l1)))
	hL = *(*int32)(unsafe.Add(a, uint32(vI-8)))
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = hL
	aM = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aM
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 60
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = vJ
	vK = *(*int32)(unsafe.Add(a, uint32(hL)))
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	hM = *(*int32)(unsafe.Add(a, uint32(vL)))
	if base.B2i32(uint32(hM) < 25494080)|base.B2i32(25494368 <= uint32(hM)) == bC {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 0
	vM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(vM) < 2 {
		goto aK
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(hN)+8))
	uQ = c4 & -4294967296
	if uQ == -541165879296 {
		goto bH
	}
	if uint64(c4) < 18446743528248705024 {
		goto bI
	}
	if uQ != -489626271744 {
		goto aL
	}
	hO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c4))))
	if hO&2048 == 0 {
		goto aL
	}
	hx = base.F64_convert_i32_u(int32(uint32(hO) >> 16))
aM:
	*(*float64)(unsafe.Add(a, uint32(n)+48)) = hx
aK:
	X = *(*int32)(unsafe.Add(a, uint32(n)+68))
	hP = *(*int32)(unsafe.Add(a, uint32(X+24)))
	if hP != 0 {
		aO = hP
		goto ar
	}
	bD = 0
	vO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(vO-16))))
	if vP&8 != 0 {
		aN = bD
		goto p
	}
	uR = *(*int64)(unsafe.Add(a, uint32(X+16)))
	if uR&-4294967296 == -515396075520 {
		aN = bD
		goto p
	}
	hQ = base.I32_wrap_i64(uR)
	if hQ == 0 {
		aN = bD
		goto p
	}
	uS = *(*int64)(unsafe.Add(a, uint32(hQ+40)))
	if base.B2i32(uS&8 == 0) == 0 {
		goto bJ
	}
	if uS&16 == 0 {
		aN = bD
		goto p
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(X+24)))
	if vQ != 0 {
		aN = bD
		goto p
	}
	vR = *(*int32)(unsafe.Add(a, uint32(X+32)))
	if vR != 0 {
		aN = bD
		goto p
	}
	vS = *(*int32)(unsafe.Add(a, uint32(X+56)))
	if vS != 0 {
		aN = 1
		goto p
	}
	vT = *(*int32)(unsafe.Add(a, uint32(X - -64)))
	aN = base.B2i32(vT != 0)
p:
	hR = aN
bK:
	if hR != 0 {
		goto bL
	}
	db = 0
	vU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(vU-16))))
	if vV&8 == db {
		aO = db
		goto ar
	}
	hS = *(*int32)(unsafe.Add(a, uint32(X+16)))
	vW = *(*int32)(unsafe.Add(a, uint32(hS)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	if vY != 25489056 {
		aO = db
		goto ar
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if vZ == 0 {
		aO = db
		goto ar
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(hS+16)))
	v1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v0)+8))))
	v2 = *(*int32)(unsafe.Add(a, uint32(X+32)))
	v3 = *(*int32)(unsafe.Add(a, uint32(X)))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v4)))
	if base.B2i32(uint32(b7) < 25493792)|base.B2i32(25494656 <= uint32(b7)) != 0 {
		goto bM
	}
	hT = 25494368
	if uint32(b7) < uint32(hT) {
		goto bN
	}
	hU = hT
bO:
	if uint32(b7) < 25494080 {
		goto bP
	}
	hV = hU
bQ:
	ev = base.I32_div_s(b7-hV, int32(24))
	if base.B2i32(14 < uint32(ev))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ev)%32))&1 == 0) != 0 {
		goto bR
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[30])))
	hW = v5
bS:
	v6 = base.I32_div_u_s(v1-v2, hW)
	aO = v6
ar:
	v7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	v8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v8 != 0 {
		goto bT
	}
	ew = 8637704
bU:
	hG = *(*int64)(unsafe.Add(a, uint32(ew)))
	uT = hG & -4294967296
	if uT != -498216206336 {
		goto bV
	}
	dc = base.I32_wrap_i64(hG)
bW:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = dc
	h2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = n + 36
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = h2
	if dc == 0 {
		goto bX
	}
	o = n + 68
	c = n + 44
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = n + 24
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = n + 36
	aF = dc
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+4)))
	if we&48 != 0 {
		goto bZ
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	wf = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	if wf != 25437567 {
		goto b0
	}
	wg = *(*int32)(unsafe.Add(a, uint32(aF&-1048576)+4))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+672))
	wi = *(*int32)(unsafe.Add(a, uint32(h3)))
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	if wh == wj {
		goto b1
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+9)))
	if wk != 0 {
		a9 = 0
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	if N == 0 {
		a9 = N
		goto I
	}
	ex = N & -1048576
	wl = *(*int32)(unsafe.Add(a, uint32(ex)))
	if wl != 0 {
		a9 = N
		goto I
	}
	h5 = ex - -64
	wm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h5+int32(uint32(N)>>6)&16380-256)))))
	h6 = int32(uint32(N) >> 3)
	if int32(uint32(wm)>>(uint(h6)%32))&1 != 0 {
		a9 = N
		goto I
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ex)+32))
	wn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h7)+8))))
	if wn != 0 {
		goto b2
	}
	wo = *(*int32)(unsafe.Add(a, uint32(h7)+12))
	if wo == 1 {
		a9 = N
		goto I
	}
	h8 = 1
	h9 = h6&131071 + h8
	wp = 0
	wq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h5+int32(uint32(h9)>>3)&32764-256)))))
	if int32(uint32(wq)>>(uint(h9)%32))&h8 == wp {
		a9 = N
		goto I
	}
	m.StepsLeft = b - 1
	Fn3593(m, N)
	a = m.M
	b = m.StepsLeft
	a9 = N
I:
	ai = a9
as:
	if ai != 0 {
		goto b3
	}
b4:
	if ai != 0 {
		goto b5
	}
	ib = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, ib, 1)
	a = m.M
	b = m.StepsLeft
	aH = ib
n:
	Mj = *(*int32)(unsafe.Add(a, uint32(n)+24))
	Mk = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(Mj))) = Mk
	Ml = *(*int32)(unsafe.Add(a, uint32(n)+36))
	Mm = *(*int32)(unsafe.Add(a, uint32(n)+40))
	hu = Mm
	hv = Ml
	hw = aH
aN:
	*(*int32)(unsafe.Add(a, uint32(hv))) = hu
	c2 = hw
at:
	Mn = *(*int32)(unsafe.Add(a, uint32(n)+60))
	Mo = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(Mn))) = Mo
	m.G0 = n + 80
	m.StepsLeft = b
	return c2
bG:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, 0, 1)
	a = m.M
	b = m.StepsLeft
	c2 = bC
	goto at
ax:
	*(*float64)(unsafe.Add(a, uint32(n)+48)) = ei
	if base.F64_lt(ei, float64(0)) == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
	c2 = bC
	goto at
bH:
	ei = base.F64_convert_i32_s(base.I32_wrap_i64(c4))
	goto ax
b6:
	ei = base.F64_add(base.F64_trunc(bu), float64(0))
	goto ax
bI:
	bu = base.F64_reinterpret_i64(c4)
b7:
	if base.F64_eq(bu, float64(0)) != 0 {
		hx = uI
		goto aM
	}
	if uint64(base.I64_reinterpret_f64(bu)&9223372036854775807) < 9218868437227405312 {
		goto b6
	}
	if base.F64_eq(bu, bu) != 0 {
		ei = bu
		goto ax
	}
	hx = uI
	goto aM
aL:
	m.StepsLeft = b - 1
	vN = Fn1672(m, l0, hN+8, n+48)
	a = m.M
	b = m.StepsLeft
	if vN == 0 {
		c2 = bC
		goto at
	}
	Mp = *(*float64)(unsafe.Add(a, uint32(n)+48))
	bu = Mp
	goto b7
bV:
	if hG&-17179869184 == -532575944704 {
		goto b8
	}
	m.StepsLeft = b - 1
	wd = Fn6871(m, l0, ew)
	a = m.M
	b = m.StepsLeft
	dc = wd
	goto bW
bL:
	hX = *(*int32)(unsafe.Add(a, uint32(n)+68))
	v9 = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(v9-16))))
	if wa&8 != 0 {
		goto ay
	}
	uU = *(*int64)(unsafe.Add(a, uint32(hX+16)))
	if uU&-4294967296 == -515396075520 {
		goto ay
	}
	hY = base.I32_wrap_i64(uU)
	if hY == 0 {
		goto ay
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(hY+40))))
	if wb&8 != 0 {
		hZ = 602
		goto b9
	}
ay:
	hZ = 605
b9:
	m.StepsLeft = b - 1
	Fn11038(m, l0, hZ, 0, 1)
	a = m.M
	b = m.StepsLeft
	c2 = bC
	goto at
bJ:
	hR = 1
	goto bK
bR:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	hW = 1
	goto bS
bN:
	hU = 25494080
	goto bO
bP:
	hV = 25493792
	goto bQ
bT:
	ew = v7
	goto bU
b8:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 8428180
	if uT == -532575944704 {
		goto ca
	}
	h0 = 8529440
cb:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = h0
	h1 = 16
	m.StepsLeft = b - 1
	Fn11038(m, l0, h1, n+h1, 1)
	a = m.M
	b = m.StepsLeft
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 36
	hu = wc
	hv = aM
	hw = bC
	goto aN
ca:
	h0 = 8480040
	goto cb
bX:
	hu = h2
	hv = aM
	hw = 0
	goto aN
bZ:
	ai = aF
	goto as
b0:
	ai = aF
	goto as
b1:
	ai = aF
	goto as
b2:
	m.StepsLeft = b - 1
	Fn3537(m, N)
	a = m.M
	b = m.StepsLeft
	ai = N
	goto as
b3:
	if ai != aF {
		aF = ai
		goto bY
	}
	goto b4
e:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = 0
	goto n
a:
	Mi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Mi-16))) = -523986010112
	aH = 1
	goto n
aO:
	switch df {
	case 0:
		goto cc
	case 1:
		goto cd
	case 2:
		goto ce
	case 3:
		goto cf
	case 4:
		goto cg
	case 5:
		goto ch
	case 6:
		goto ci
	case 7:
		goto cj
	case 8:
		goto ck
	case 9:
		goto cl
	case 10:
		goto cm
	case 11:
		goto cn
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 0
	goto n
aP:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
co:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	uK = *(*float64)(unsafe.Add(a, uint32(n)+48))
	m.StepsLeft = b - 1
	wV = Fn1138(m, l0, c, n+72)
	a = m.M
	b = m.StepsLeft
	if wV == 0 {
		goto d
	}
	if base.F64_lt(base.F64_convert_i32_u(aO), uK) != 0 {
		goto cq
	}
	L = *(*int64)(unsafe.Add(a, uint32(n)+72))
	l = base.I32_trunc_sat_f64_u(uK)
	if uint64(L) <= uint64(base.I64_extend_i32_u(aO-l)) {
		goto cr
	}
	iA = 34
cs:
	m.StepsLeft = b - 1
	Fn11038(m, l0, iA, 0, 1)
	a = m.M
	b = m.StepsLeft
	aH = 0
	goto n
aQ:
	uJ = *(*float64)(unsafe.Add(a, uint32(n)+48))
	id = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if id != 0 {
		z = id
		goto au
	}
	bE = 0
	wt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(wt-16))))
	if wu&8 != 0 {
		aP = bE
		goto q
	}
	uV = *(*int64)(unsafe.Add(a, uint32(O+16)))
	if uV&-4294967296 == -515396075520 {
		aP = bE
		goto q
	}
	ie = base.I32_wrap_i64(uV)
	if ie == 0 {
		aP = bE
		goto q
	}
	uW = *(*int64)(unsafe.Add(a, uint32(ie+40)))
	if base.B2i32(uW&8 == 0) == 0 {
		goto ct
	}
	if uW&16 == 0 {
		aP = bE
		goto q
	}
	wv = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if wv != 0 {
		aP = bE
		goto q
	}
	ww = *(*int32)(unsafe.Add(a, uint32(O+32)))
	if ww != 0 {
		aP = bE
		goto q
	}
	wx = *(*int32)(unsafe.Add(a, uint32(O+56)))
	if wx != 0 {
		aP = 1
		goto q
	}
	wy = *(*int32)(unsafe.Add(a, uint32(O - -64)))
	aP = base.B2i32(wy != 0)
q:
	ig = aP
cu:
	if ig != 0 {
		goto cv
	}
	dd = 0
	wz = *(*int32)(unsafe.Add(a, uint32(O)+12))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(wz-16))))
	if wA&8 == dd {
		z = dd
		goto au
	}
	ih = *(*int32)(unsafe.Add(a, uint32(O+16)))
	wB = *(*int32)(unsafe.Add(a, uint32(ih)))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	if wD != 25489056 {
		z = dd
		goto au
	}
	wE = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if wE == 0 {
		z = dd
		goto au
	}
	wF = *(*int32)(unsafe.Add(a, uint32(ih+16)))
	wG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wF)+8))))
	wH = *(*int32)(unsafe.Add(a, uint32(O+32)))
	wI = *(*int32)(unsafe.Add(a, uint32(O)))
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	b8 = *(*int32)(unsafe.Add(a, uint32(wJ)))
	if base.B2i32(uint32(b8) < 25493792)|base.B2i32(25494656 <= uint32(b8)) != 0 {
		goto cw
	}
	ii = 25494368
	if uint32(b8) < uint32(ii) {
		goto cx
	}
	ij = ii
cy:
	if uint32(b8) < 25494080 {
		goto cz
	}
	ik = ij
cA:
	ey = base.I32_div_s(b8-ik, int32(24))
	if base.B2i32(14 < uint32(ey))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ey)%32))&1 == 0) != 0 {
		goto cB
	}
	wK = *(*int32)(unsafe.Add(a, uint32(ey<<2)+uint32(_consts[30])))
	il = wK
cC:
	wL = base.I32_div_u_s(wG-wH, il)
	z = wL
au:
	if base.F64_gt(uJ, base.F64_convert_i32_u(aO)) == 0 {
		goto cD
	}
	im = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, im, 1)
	a = m.M
	b = m.StepsLeft
	aH = im
	goto n
cE:
	ic = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if ic == 0 {
		goto cp
	}
	O = ic
	goto aQ
b5:
	wr = *(*int32)(unsafe.Add(a, uint32(ai)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	ia = *(*int32)(unsafe.Add(a, uint32(ws)))
	if base.B2i32(uint32(ia) < 25493792)|base.B2i32(25494656 <= uint32(ia)) != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ai
	O = ai
	goto aQ
cD:
	I = base.I32_trunc_sat_f64_u(uJ)
	if uint32(aO-I) < uint32(z) {
		goto cF
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+68))
	wP = *(*int32)(unsafe.Add(a, uint32(p)))
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	de = *(*int32)(unsafe.Add(a, uint32(wQ)))
	ir = 25494368
	if uint32(de) < uint32(ir) {
		goto cG
	}
	is = ir
cH:
	if uint32(de) < 25494080 {
		goto cI
	}
	it = is
cJ:
	df = base.I32_div_s(de-it, int32(24))
	if base.B2i32(14 < uint32(df))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(df)%32))&1 == 0) != 0 {
		goto co
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+32))
	wR = *(*int32)(unsafe.Add(a, uint32(q)))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	dg = *(*int32)(unsafe.Add(a, uint32(wS)))
	iu = 25494368
	if uint32(dg) < uint32(iu) {
		goto cK
	}
	iv = iu
cL:
	if uint32(dg) < 25494080 {
		goto cM
	}
	iw = iv
cN:
	ix = base.I32_div_s(dg-iw, int32(24))
	if 14 < uint32(ix) {
		goto aP
	}
	iy = int32(base.Ui32(int32(1536)) >> (uint(df) % 32))
	iz = int32(1) << (uint(ix) % 32)
	if iz&27135 == 0 {
		goto cO
	}
	if iy&1 == 0 {
		goto aO
	}
cP:
	wT = *(*int32)(unsafe.Add(a, uint32(dg)))
	wU = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = wU
	*(*int32)(unsafe.Add(a, uint32(n))) = wT
	m.StepsLeft = b - 1
	Fn11038(m, l0, 623, n, 1)
	a = m.M
	b = m.StepsLeft
	aH = 0
	goto n
cv:
	in = *(*int32)(unsafe.Add(a, uint32(n)+32))
	wM = *(*int32)(unsafe.Add(a, uint32(in)+12))
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(wM-16))))
	if wN&8 != 0 {
		goto az
	}
	uX = *(*int64)(unsafe.Add(a, uint32(in+16)))
	if uX&-4294967296 == -515396075520 {
		goto az
	}
	io = base.I32_wrap_i64(uX)
	if io == 0 {
		goto az
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(io+40))))
	if wO&8 != 0 {
		ip = 602
		goto cQ
	}
az:
	ip = 605
cQ:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ip, 0, 1)
	a = m.M
	b = m.StepsLeft
	aH = 0
	goto n
ct:
	ig = 1
	goto cu
cB:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	il = 1
	goto cC
cx:
	ij = 25494080
	goto cy
cz:
	ik = 25493792
	goto cA
cF:
	iq = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 34, iq, 1)
	a = m.M
	b = m.StepsLeft
	aH = iq
	goto n
cG:
	is = 25494080
	goto cH
cI:
	it = 25493792
	goto cJ
cK:
	iv = 25494080
	goto cL
cM:
	iw = 25493792
	goto cN
cO:
	if iz&1536 == 0 {
		goto aP
	}
	if iy&1 == 0 {
		goto cP
	}
	goto aO
cr:
	if L == 0 {
		goto a
	}
	wW = *(*int32)(unsafe.Add(a, uint32(n)+68))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	ez = *(*int32)(unsafe.Add(a, uint32(wY)))
	iB = 25494368
	if uint32(ez) < uint32(iB) {
		goto cR
	}
	iC = iB
cS:
	if uint32(ez) < 25494080 {
		goto cT
	}
	iD = iC
cU:
	wZ = base.I32_div_s(ez-iD, int32(24))
	switch wZ {
	case 0:
		goto cV
	case 1:
		goto cW
	case 2:
		goto cX
	case 3:
		goto cY
	case 4:
		goto cZ
	case 5:
		goto c0
	case 6:
		goto c1
	case 7:
		goto c2
	case 8:
		goto c3
	case 9:
		goto c4
	case 10:
		goto c5
	case 11:
		goto c6
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	iA = 596
	goto cs
cV:
	br = base.I32_wrap_i64(L)
	Jj = m.G0
	i = Jj - 80
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	Jk = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(Jk-16))))
	if Jl&8 != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	JM = Fn6199(m, l0, o, c, br, l)
	a = m.M
	b = m.StepsLeft
	ht = JM
aR:
	m.G0 = i + 80
	if ht == 0 {
		goto d
	}
	goto a
c6:
	bp = base.I32_wrap_i64(L)
	Hz = m.G0
	h = Hz - 80
	m.G0 = h
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	HA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(HA-16))))
	if HB&8 != 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	H2 = Fn6219(m, l0, o, c, bp, l)
	a = m.M
	b = m.StepsLeft
	g5 = H2
aS:
	m.G0 = h + 80
	if g5 != 0 {
		goto a
	}
	goto d
c5:
	m.StepsLeft = b - 1
	Hy = Fn6304(m, l0, o, c, base.I32_wrap_i64(L), l)
	a = m.M
	b = m.StepsLeft
	if Hy == 0 {
		goto d
	}
	goto a
c4:
	m.StepsLeft = b - 1
	Hx = Fn6304(m, l0, o, c, base.I32_wrap_i64(L), l)
	a = m.M
	b = m.StepsLeft
	if Hx == 0 {
		goto d
	}
	goto a
c3:
	bn = base.I32_wrap_i64(L)
	FM = m.G0
	g = FM - 80
	m.G0 = g
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	FN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(FN-16))))
	if FO&8 != 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	Gf = Fn6214(m, l0, o, c, bn, l)
	a = m.M
	b = m.StepsLeft
	gE = Gf
aT:
	m.G0 = g + 80
	if gE == 0 {
		goto d
	}
	goto a
c2:
	bl = base.I32_wrap_i64(L)
	ok = 0
	D2 = m.G0
	k = D2 - 80
	m.G0 = k
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	D3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(D3-16))))
	if D4&8 != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	Ew = Fn6212(m, l0, o, c, bl, l)
	a = m.M
	b = m.StepsLeft
	gj = Ew
aU:
	m.G0 = k + 80
	if gj == 0 {
		goto d
	}
	goto a
c1:
	bj = base.I32_wrap_i64(L)
	m2 = 0
	Ci = m.G0
	j = Ci - 80
	m.G0 = j
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	Cj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(Cj-16))))
	if Ck&8 != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	CM = Fn6210(m, l0, o, c, bj, l)
	a = m.M
	b = m.StepsLeft
	f0 = CM
aV:
	m.G0 = j + 80
	if f0 == 0 {
		goto d
	}
	goto a
c0:
	m.StepsLeft = b - 1
	Ch = Fn6303(m, l0, o, c, base.I32_wrap_i64(L), l)
	a = m.M
	b = m.StepsLeft
	if Ch == 0 {
		goto d
	}
	goto a
cZ:
	m.StepsLeft = b - 1
	Cg = Fn6303(m, l0, o, c, base.I32_wrap_i64(L), l)
	a = m.M
	b = m.StepsLeft
	if Cg == 0 {
		goto d
	}
	goto a
cY:
	bg = base.I32_wrap_i64(L)
	Av = m.G0
	f = Av - 80
	m.G0 = f
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	Aw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(Aw-16))))
	if Ax&8 != 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	AY = Fn6205(m, l0, o, c, bg, l)
	a = m.M
	b = m.StepsLeft
	fH = AY
aW:
	m.G0 = f + 80
	if fH == 0 {
		goto d
	}
	goto a
cX:
	bd = base.I32_wrap_i64(L)
	yL = m.G0
	e = yL - 80
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	yM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(yM-16))))
	if yN&8 != 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	ze = Fn6203(m, l0, o, c, bd, l)
	a = m.M
	b = m.StepsLeft
	fk = ze
aX:
	m.G0 = e + 80
	if fk == 0 {
		goto d
	}
	goto a
cW:
	ba = base.I32_wrap_i64(L)
	w0 = m.G0
	d = w0 - 80
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	w1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(w1-16))))
	if w2&8 != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	xt = Fn6201(m, l0, o, c, ba, l)
	a = m.M
	b = m.StepsLeft
	eV = xt
aY:
	m.G0 = d + 80
	if eV == 0 {
		goto d
	}
	goto a
cR:
	iC = 25494080
	goto cS
cT:
	iD = 25493792
	goto cU
J:
	yJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	yK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yK
	eV = bH
	goto aY
aZ:
	eH = l0 + 48
	iW = 1
	iX = d + 52
	iY = d + 32
	A = eG
	eI = eG<<(uint(iW)%32) | iW
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dj
	MN = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	xv = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = xv
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = MN | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eH
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 2
	xw = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = xw
	if 0 <= A {
		goto dg
	}
	r = d + 70
	if uint32(A) <= 999999 {
		goto dh
	}
	if uint32(A) <= 99999999 {
		goto di
	}
	eO = base.I32_div_u_s(A, int32(100000000))
	if uint32(A) <= 999999999 {
		goto dj
	}
	cb = 1
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(eO<<(uint(cb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(xX)
	jx = A - eO*100000000
	jy = 1000000
	jz = base.I32_div_u_s(jx, jy)
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(jz<<(uint(cb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(xY)
	jA = jx - jz*jy
	jB = 10000
	jC = base.I32_div_u_s(jA, jB)
	xZ = int32(*(*uint16)(unsafe.Add(a, uint32(jC<<(uint(cb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(xZ)
	jD = jA - jC*jB
	jE = 65535
	jF = 100
	jG = base.I32_div_u_s(jD&jE, jF)
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<(uint(cb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(x0)
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32((jD-jG*jF)&jE<<(uint(cb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(x1)
	am = d + 80
f:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	m.StepsLeft = b - 1
	jH = Fn6707(m, l0, r, am-r, d+56)
	a = m.M
	b = m.StepsLeft
	if jH == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jH
dl:
	x2 = *(*int32)(unsafe.Add(a, uint32(c)))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	jI = *(*int32)(unsafe.Add(a, uint32(x5)+20))
	if jI != 0 {
		goto dm
	}
dn:
	m.StepsLeft = b - 1
	x6 = Fn6978(m, l0, c, iY, iX, dk)
	a = m.M
	b = m.StepsLeft
	x7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(x7))) = x8
	x9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ya = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(x9))) = ya
	if x6 != 0 {
		goto a0
	}
	bH = 0
	goto J
aA:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	iV = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iV
	xu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = xu
	eG = 0
	dj = iV
	dk = d + 16
	goto aZ
de:
	w3 = *(*int32)(unsafe.Add(a, uint32(c)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(w4)+4)))
	if w5&16 == 0 {
		goto aA
	}
	iE = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if iE != 0 {
		bb = iE
		goto X
	}
	al = 0
	w6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(w6-16))))
	if w7&8 != 0 {
		aQ = al
		goto r
	}
	uY = *(*int64)(unsafe.Add(a, uint32(P+16)))
	if uY&-4294967296 == -515396075520 {
		aQ = al
		goto r
	}
	iF = base.I32_wrap_i64(uY)
	if iF == 0 {
		aQ = al
		goto r
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(iF+40)))
	if base.B2i32(uZ&8 == 0) == 0 {
		goto do
	}
	if uZ&16 == 0 {
		aQ = al
		goto r
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if w8 != 0 {
		aQ = al
		goto r
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if w9 != 0 {
		aQ = al
		goto r
	}
	xa = *(*int32)(unsafe.Add(a, uint32(P+56)))
	if xa != 0 {
		aQ = 1
		goto r
	}
	xb = *(*int32)(unsafe.Add(a, uint32(P - -64)))
	aQ = base.B2i32(xb != 0)
r:
	iG = aQ
dp:
	if iG != 0 {
		bb = al
		goto X
	}
	xc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(xc-16))))
	if xd&8 == 0 {
		bb = al
		goto X
	}
	iH = *(*int32)(unsafe.Add(a, uint32(P+16)))
	xe = *(*int32)(unsafe.Add(a, uint32(iH)))
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	if xg != 25489056 {
		bb = al
		goto X
	}
	xh = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if xh == 0 {
		bb = al
		goto X
	}
	xi = *(*int32)(unsafe.Add(a, uint32(iH+16)))
	xj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xi)+8))))
	xk = *(*int32)(unsafe.Add(a, uint32(P+32)))
	xl = *(*int32)(unsafe.Add(a, uint32(P)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	b9 = *(*int32)(unsafe.Add(a, uint32(xm)))
	if base.B2i32(uint32(b9) < 25493792)|base.B2i32(25494656 <= uint32(b9)) != 0 {
		goto dq
	}
	iI = 25494368
	if uint32(b9) < uint32(iI) {
		goto dr
	}
	iJ = iI
ds:
	if uint32(b9) < 25494080 {
		goto dt
	}
	iK = iJ
du:
	eA = base.I32_div_s(b9-iK, int32(24))
	if base.B2i32(14 < uint32(eA))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(eA)%32))&1 == 0) != 0 {
		goto dv
	}
	xn = *(*int32)(unsafe.Add(a, uint32(eA<<2)+uint32(_consts[30])))
	iL = xn
dw:
	xo = base.I32_div_u_s(xj-xk, iL)
	bb = xo
X:
	if base.B2i32(uint32(bb) < uint32(l))|base.B2i32(uint32(bb-l) < uint32(ba)) != 0 {
		goto aA
	}
	xp = *(*int32)(unsafe.Add(a, uint32(c)))
	iM = *(*int32)(unsafe.Add(a, uint32(xp)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(iM-12)))
	if eB == 0 {
		goto aA
	}
	if uint32(ba) < uint32(eB) {
		goto dx
	}
	eC = eB
dy:
	xq = *(*int32)(unsafe.Add(a, uint32(o)))
	xr = *(*int32)(unsafe.Add(a, uint32(xq+40)))
	dh = 0
	eD = iM
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int64)(unsafe.Add(a, uint32(eD)))
	em = aI & -4294967296
	if 18446743536838639616 <= uint64(aI) {
		goto dA
	}
	if em == -541165879296 {
		goto dB
	}
	iN = 0
	if 18446743528248705023 < uint64(aI) {
		bF = iN
		goto Y
	}
	ca = base.I32_wrap_i64(int64(uint64(aI)>>52)) & 2047
	if base.B2i32(uint32(ca) < 1023)|base.B2i32(1082 < uint32(ca)) != 0 {
		bF = iN
		goto Y
	}
	eE = (ca - 1023) & 65535
	iO = 52
	if 1076 <= uint32(ca) {
		goto dC
	}
	u0 = int64(uint64(aI) >> (uint(base.I64_extend_i32_u(iO-eE)) % 64))
dD:
	iP = base.I32_wrap_i64(u0)
	iQ = 1
	iR = iQ << (uint(eE) % 32)
	if uint32(ca) < 1031 {
		goto dE
	}
	eF = iP
dF:
	if aI < 0 {
		goto dG
	}
	iS = eF
dH:
	bF = iS
Y:
	*(*uint8)(unsafe.Add(a, uint32(dh+(xr+l)))) = uint8(bF)
	iT = dh + 1
	if eC != iT {
		dh = iT
		eD = eD + 8
		goto dz
	}
	di = eC
dI:
	if di == ba {
		eV = 1
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	iU = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iU
	xs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = xs
	if uint32(ba) <= uint32(di) {
		goto dJ
	}
	eG = di
	dj = iU
	dk = d + 16
	goto aZ
do:
	iG = 1
	goto dp
dv:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	iL = 1
	goto dw
dr:
	iJ = 25494080
	goto ds
dt:
	iK = 25493792
	goto du
dx:
	eC = ba
	goto dy
dA:
	if base.B2i32(em == -532575944704)|base.B2i32(em == -523986010112) != 0 {
		bF = 0
		goto Y
	}
	if em != -515396075520 {
		di = dh
		goto dI
	}
	bF = base.B2i32(base.I32_wrap_i64(aI) != 0)
	goto Y
dB:
	bF = base.I32_wrap_i64(aI)
	goto Y
dC:
	u0 = aI << (uint(base.I64_extend_i32_u(eE-iO)) % 64)
	goto dD
dE:
	eF = int32(int64(iP&(iR-iQ)) + int64(iR))
	goto dF
dG:
	iS = 0 - eF
	goto dH
dJ:
	bH = 1
	goto J
a1:
	bH = 0
	goto J
dk:
	yF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	yG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(yF))) = yG
	yH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	yI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yI
	bH = 0
	goto J
dg:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eI
	goto dl
dh:
	if uint32(A) <= 9999 {
		goto dK
	}
	eK = base.I32_div_u_s(A, int32(10000))
	if uint32(A) <= 99999 {
		goto dL
	}
	eL = 1
	xH = int32(*(*uint16)(unsafe.Add(a, uint32(eK<<(uint(eL)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(xH)
	i5 = A - eK*10000
	i6 = 65535
	i7 = 100
	i8 = base.I32_div_u_s(i5&i6, i7)
	xI = int32(*(*uint16)(unsafe.Add(a, uint32(i8<<(uint(eL)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(xI)
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32((i5-i8*i7)&i6<<(uint(eL)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(xJ)
	am = d + 76
	goto f
dK:
	if uint32(A) <= 99 {
		goto dM
	}
	iZ = A & 65535
	eJ = base.I32_div_u_s(iZ, int32(100))
	if uint32(A) <= 999 {
		goto dN
	}
	i0 = 1
	xC = int32(*(*uint16)(unsafe.Add(a, uint32(eJ<<(uint(i0)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(xC)
	xD = int32(*(*uint16)(unsafe.Add(a, uint32((A-eJ*100)&65535<<(uint(i0)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(xD)
	am = d + 74
	goto f
dM:
	if !(uint32(A) <= 9) {
		xy = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(xy)
		am = d + 72
		goto f
	}
	xx = A | 48
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(xx)
	am = d + 71
	goto f
dN:
	xz = eJ | 48
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(xz)
	xA = base.I32_rem_u_s(iZ, int32(100))
	xB = int32(*(*uint16)(unsafe.Add(a, uint32(xA<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+1)) = uint16(xB)
	am = d + 73
	goto f
dL:
	xE = eK | 48
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(xE)
	i1 = base.I32_rem_u_s(A, int32(10000))
	i2 = 100
	i3 = base.I32_div_u_s(i1, i2)
	i4 = 1
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(i3<<(uint(i4)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+1)) = uint16(xF)
	xG = int32(*(*uint16)(unsafe.Add(a, uint32((i1-i3*i2)&65535<<(uint(i4)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+3)) = uint16(xG)
	am = d + 75
	goto f
di:
	eM = base.I32_div_u_s(A, int32(1000000))
	if !(uint32(A) <= 9999999) {
		dl = 1
		xO = int32(*(*uint16)(unsafe.Add(a, uint32(eM<<(uint(dl)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(xO)
		jg = A - eM*1000000
		jh = 10000
		ji = base.I32_div_u_s(jg, jh)
		xP = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<(uint(dl)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(xP)
		jj = jg - ji*jh
		jk = 65535
		jl = 100
		jm = base.I32_div_u_s(jj&jk, jl)
		xQ = int32(*(*uint16)(unsafe.Add(a, uint32(jm<<(uint(dl)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(xQ)
		xR = int32(*(*uint16)(unsafe.Add(a, uint32((jj-jm*jl)&jk<<(uint(dl)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(xR)
		am = d + 78
		goto f
	}
	xK = eM + 48
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(xK)
	i9 = base.I32_rem_u_s(A, int32(1000000))
	ja = 10000
	jb = base.I32_div_u_s(i9, ja)
	eN = 1
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(jb<<(uint(eN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+1)) = uint16(xL)
	jc = i9 - jb*ja
	jd = 65535
	je = 100
	jf = base.I32_div_u_s(jc&jd, je)
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(jf<<(uint(eN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+3)) = uint16(xM)
	xN = int32(*(*uint16)(unsafe.Add(a, uint32((jc-jf*je)&jd<<(uint(eN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+5)) = uint16(xN)
	am = d + 77
	goto f
dj:
	xS = eO | 48
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(xS)
	jn = base.I32_rem_u_s(A, int32(100000000))
	jo = 1000000
	jp = base.I32_div_u_s(jn, jo)
	dm = 1
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(jp<<(uint(dm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+1)) = uint16(xT)
	jq = jn - jp*jo
	jr = 10000
	js = base.I32_div_u_s(jq, jr)
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(js<<(uint(dm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+3)) = uint16(xU)
	jt = jq - js*jr
	ju = 65535
	jv = 100
	jw = base.I32_div_u_s(jt&ju, jv)
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(jw<<(uint(dm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+5)) = uint16(xV)
	xW = int32(*(*uint16)(unsafe.Add(a, uint32((jt-jw*jv)&ju<<(uint(dm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+7)) = uint16(xW)
	am = d + 79
	goto f
a0:
	aB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	c5 = aB & -4294967296
	if 18446743536838639616 <= uint64(aB) {
		goto dO
	}
	if c5 == -541165879296 {
		goto dP
	}
	jK = 0
	if 18446743528248705023 < uint64(aB) {
		bc = jK
		goto K
	}
	cc = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(cc) < 1023)|base.B2i32(1082 < uint32(cc)) != 0 {
		bc = jK
		goto K
	}
	eP = (cc - 1023) & 65535
	jL = 52
	if 1076 <= uint32(cc) {
		goto dQ
	}
	u1 = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(jL-eP)) % 64))
dR:
	jM = base.I32_wrap_i64(u1)
	jN = 1
	jO = jN << (uint(eP) % 32)
	if uint32(cc) < 1031 {
		goto dS
	}
	eQ = jM
dT:
	if aB < 0 {
		goto dU
	}
	jP = eQ
dV:
	bc = jP
K:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	jT = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	if jT != 0 {
		goto dW
	}
	bG = 0
	yk = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(yk-16))))
	if yl&8 != 0 {
		aR = bG
		goto s
	}
	u2 = *(*int64)(unsafe.Add(a, uint32(Y+16)))
	if u2&-4294967296 == -515396075520 {
		aR = bG
		goto s
	}
	jU = base.I32_wrap_i64(u2)
	if jU == 0 {
		aR = bG
		goto s
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(jU+40)))
	if base.B2i32(u3&8 == 0) == 0 {
		goto dX
	}
	if u3&16 == 0 {
		aR = bG
		goto s
	}
	ym = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	if ym != 0 {
		aR = bG
		goto s
	}
	yn = *(*int32)(unsafe.Add(a, uint32(Y+32)))
	if yn != 0 {
		aR = bG
		goto s
	}
	yo = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	if yo != 0 {
		aR = 1
		goto s
	}
	yp = *(*int32)(unsafe.Add(a, uint32(Y - -64)))
	aR = base.B2i32(yp != 0)
s:
	jV = aR
dY:
	if jV != 0 {
		goto Z
	}
	yq = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(yq-16))))
	if yr&8 == 0 {
		goto Z
	}
	jW = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	ys = *(*int32)(unsafe.Add(a, uint32(jW)))
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	if yu != 25489056 {
		goto Z
	}
	yv = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	if yv == 0 {
		goto Z
	}
	yw = *(*int32)(unsafe.Add(a, uint32(jW+16)))
	yx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yw)+8))))
	yy = *(*int32)(unsafe.Add(a, uint32(Y+32)))
	yz = *(*int32)(unsafe.Add(a, uint32(Y)))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	ce = *(*int32)(unsafe.Add(a, uint32(yA)))
	if base.B2i32(uint32(ce) < 25493792)|base.B2i32(25494656 <= uint32(ce)) != 0 {
		goto dZ
	}
	jX = 25494368
	if uint32(ce) < uint32(jX) {
		goto d0
	}
	jY = jX
d1:
	if uint32(ce) < 25494080 {
		goto d2
	}
	jZ = jY
d3:
	eU = base.I32_div_s(ce-jZ, int32(24))
	if base.B2i32(14 < uint32(eU))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(eU)%32))&1 == 0) != 0 {
		goto d4
	}
	yB = *(*int32)(unsafe.Add(a, uint32(eU<<2)+uint32(_consts[30])))
	j0 = yB
d5:
	yC = base.I32_div_u_s(yx-yy, j0)
	j1 = yC
d6:
	if uint32(j1) <= uint32(A+l) {
		goto Z
	}
	yD = *(*int32)(unsafe.Add(a, uint32(o)))
	yE = *(*int32)(unsafe.Add(a, uint32(yD+40)))
	*(*uint8)(unsafe.Add(a, uint32(yE+l+A))) = uint8(bc)
Z:
	j2 = 1
	j3 = A + j2
	if ba != j3 {
		A = j3
		eI = eI + 2
		goto df
	}
	bH = j2
	goto J
d7:
	m.StepsLeft = b - 1
	yb = m.T0[jJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, iY, iX, dk)
	a = m.M
	b = m.StepsLeft
	yc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	yd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(yc))) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(d)+24))
	yf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(ye))) = yf
	if yb != 0 {
		goto a0
	}
	bH = 0
	goto J
dm:
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+12))
	if jJ != 0 {
		goto d7
	}
	goto dn
d8:
	if c5 == -489626271744 {
		goto d9
	}
	m.StepsLeft = b - 1
	yi = Fn1672(m, l0, dk, d+24)
	a = m.M
	b = m.StepsLeft
	if yi == 0 {
		goto a1
	}
ea:
	Ms = *(*float64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	yj = Fn11201(m, Ms, 255, 1031, 1082)
	a = m.M
	b = m.StepsLeft
	bc = yj
	goto K
dO:
	if base.B2i32(c5 == -532575944704)|base.B2i32(c5 == -523986010112) != 0 {
		bc = 0
		goto K
	}
	if c5 != -515396075520 {
		goto d8
	}
	bc = base.B2i32(base.I32_wrap_i64(aB) != 0)
	goto K
dP:
	bc = base.I32_wrap_i64(aB)
	goto K
dQ:
	u1 = aB << (uint(base.I64_extend_i32_u(eP-jL)) % 64)
	goto dR
dS:
	eQ = int32(int64(jM&(jO-jN)) + int64(jO))
	goto dT
dU:
	jP = 0 - eQ
	goto dV
d9:
	eR = base.I32_wrap_i64(aB)
	jQ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if jQ&16 == 0 {
		goto eb
	}
	dn = eR
	cd = jQ
ec:
	if cd&2048 != 0 {
		hy = base.F64_convert_i32_u(int32(uint32(cd) >> 16))
		goto a2
	}
	yh = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if cd&64 != 0 {
		goto ed
	}
	eT = yh
ee:
	jR = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if cd&1024 != 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	Mr = Fn1803(m, eT, jR)
	a = m.M
	b = m.StepsLeft
	hy = Mr
a2:
	*(*float64)(unsafe.Add(a, uint32(d+24))) = hy
	jS = 1
eg:
	if jS != 0 {
		goto ea
	}
	goto a1
eb:
	m.StepsLeft = b - 1
	eS = Fn5955(m, eR, l0)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		yg = *(*int32)(unsafe.Add(a, uint32(eS)))
		dn = eS
		cd = yg
		goto ec
	}
	jS = 0
	goto eg
ed:
	eT = dn + 8
	goto ee
ef:
	m.StepsLeft = b - 1
	Mq = Fn1801(m, eT, jR)
	a = m.M
	b = m.StepsLeft
	hy = Mq
	goto a2
dW:
	j1 = jT
	goto d6
dX:
	jV = 1
	goto dY
d4:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	j0 = 1
	goto d5
d0:
	jY = 25494080
	goto d1
d2:
	jZ = 25493792
	goto d3
L:
	At = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(At))) = Au
	fk = bK
	goto aX
a3:
	km = 1
	e5 = l0 + 48
	kn = e + 52
	ko = e + 32
	D = e4
	dr = e4 << (uint(km) % 32)
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dp
	MO = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	zg = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = zg
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = MO | -498216206336
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = e5
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 2
	zh = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e + 44
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = zh
	if 0 <= D {
		goto ei
	}
	s = e + 70
	if uint32(D) <= 999999 {
		goto ej
	}
	if uint32(D) <= 99999999 {
		goto ek
	}
	fb = base.I32_div_u_s(D, int32(100000000))
	if uint32(D) <= 999999999 {
		goto el
	}
	ch = 1
	zI = int32(*(*uint16)(unsafe.Add(a, uint32(fb<<(uint(ch)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(zI)
	kX = D - fb*100000000
	kY = 1000000
	kZ = base.I32_div_u_s(kX, kY)
	zJ = int32(*(*uint16)(unsafe.Add(a, uint32(kZ<<(uint(ch)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(zJ)
	k0 = kX - kZ*kY
	k1 = 10000
	k2 = base.I32_div_u_s(k0, k1)
	zK = int32(*(*uint16)(unsafe.Add(a, uint32(k2<<(uint(ch)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(zK)
	k3 = k0 - k2*k1
	k4 = 65535
	k5 = 100
	k6 = base.I32_div_u_s(k3&k4, k5)
	zL = int32(*(*uint16)(unsafe.Add(a, uint32(k6<<(uint(ch)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(zL)
	zM = int32(*(*uint16)(unsafe.Add(a, uint32((k3-k6*k5)&k4<<(uint(ch)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(zM)
	ao = e + 80
g:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	m.StepsLeft = b - 1
	k7 = Fn6707(m, l0, s, ao-s, e+56)
	a = m.M
	b = m.StepsLeft
	if k7 == 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = k7
en:
	zN = *(*int32)(unsafe.Add(a, uint32(c)))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	k8 = *(*int32)(unsafe.Add(a, uint32(zQ)+20))
	if k8 != 0 {
		goto eo
	}
ep:
	m.StepsLeft = b - 1
	zR = Fn6978(m, l0, c, ko, kn, dq)
	a = m.M
	b = m.StepsLeft
	zS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	zT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(zS))) = zT
	zU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	zV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zV
	if zR != 0 {
		goto a4
	}
	bK = 0
	goto L
aB:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -523986010112
	kl = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = kl
	zf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = zf
	dp = kl
	e4 = 0
	dq = e + 16
	goto a3
dd:
	yO = *(*int32)(unsafe.Add(a, uint32(c)))
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(yP)+4)))
	if yQ&16 == 0 {
		goto aB
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if j4 != 0 {
		be = j4
		goto aa
	}
	an = 0
	yR = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(yR-16))))
	if yS&8 != 0 {
		aS = an
		goto t
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	if u4&-4294967296 == -515396075520 {
		aS = an
		goto t
	}
	j5 = base.I32_wrap_i64(u4)
	if j5 == 0 {
		aS = an
		goto t
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(j5+40)))
	if base.B2i32(u5&8 == 0) == 0 {
		goto eq
	}
	if u5&16 == 0 {
		aS = an
		goto t
	}
	yT = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if yT != 0 {
		aS = an
		goto t
	}
	yU = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	if yU != 0 {
		aS = an
		goto t
	}
	yV = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	if yV != 0 {
		aS = 1
		goto t
	}
	yW = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	aS = base.B2i32(yW != 0)
t:
	j6 = aS
er:
	if j6 != 0 {
		be = an
		goto aa
	}
	yX = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(yX-16))))
	if yY&8 == 0 {
		be = an
		goto aa
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	yZ = *(*int32)(unsafe.Add(a, uint32(j7)))
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	if y1 != 25489056 {
		be = an
		goto aa
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(Q+48)))
	if y2 == 0 {
		be = an
		goto aa
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(j7+16)))
	y4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y3)+8))))
	y5 = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	y6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	cf = *(*int32)(unsafe.Add(a, uint32(y7)))
	if base.B2i32(uint32(cf) < 25493792)|base.B2i32(25494656 <= uint32(cf)) != 0 {
		goto es
	}
	j8 = 25494368
	if uint32(cf) < uint32(j8) {
		goto et
	}
	j9 = j8
eu:
	if uint32(cf) < 25494080 {
		goto ev
	}
	ka = j9
ew:
	eW = base.I32_div_s(cf-ka, int32(24))
	if base.B2i32(14 < uint32(eW))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(eW)%32))&1 == 0) != 0 {
		goto ex
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(eW<<2)+uint32(_consts[30])))
	kb = y8
ey:
	y9 = base.I32_div_u_s(y4-y5, kb)
	be = y9
aa:
	if base.B2i32(uint32(be) < uint32(l))|base.B2i32(uint32(be-l) < uint32(bd)) != 0 {
		goto aB
	}
	za = *(*int32)(unsafe.Add(a, uint32(c)))
	kc = *(*int32)(unsafe.Add(a, uint32(za)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(kc-12)))
	if eX == 0 {
		goto aB
	}
	if uint32(bd) < uint32(eX) {
		goto ez
	}
	eY = eX
eA:
	zb = *(*int32)(unsafe.Add(a, uint32(o)))
	zc = *(*int32)(unsafe.Add(a, uint32(zb+40)))
	eZ = zc + l<<1
	e0 = 0
	e1 = kc
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(e1)))
	en = aJ & -4294967296
	if 18446743536838639616 <= uint64(aJ) {
		goto eC
	}
	if en == -541165879296 {
		goto eD
	}
	kd = 0
	if 18446743528248705023 < uint64(aJ) {
		bI = kd
		goto ab
	}
	cg = base.I32_wrap_i64(int64(uint64(aJ)>>52)) & 2047
	if base.B2i32(uint32(cg) < 1023)|base.B2i32(1090 < uint32(cg)) != 0 {
		bI = kd
		goto ab
	}
	e2 = (cg - 1023) & 65535
	ke = 52
	if 1076 <= uint32(cg) {
		goto eE
	}
	u6 = int64(uint64(aJ) >> (uint(base.I64_extend_i32_u(ke-e2)) % 64))
eF:
	kf = base.I32_wrap_i64(u6)
	kg = 1
	kh = kg << (uint(e2) % 32)
	if uint32(cg) < 1039 {
		goto eG
	}
	e3 = kf
eH:
	if aJ < 0 {
		goto eI
	}
	ki = e3
eJ:
	bI = ki
ab:
	*(*uint16)(unsafe.Add(a, uint32(eZ))) = uint16(bI)
	kj = e0 + 1
	if eY != kj {
		eZ = eZ + 2
		e0 = kj
		e1 = e1 + 8
		goto eB
	}
	do = eY
eK:
	if do == bd {
		fk = 1
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -523986010112
	kk = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = kk
	zd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = zd
	if uint32(bd) <= uint32(do) {
		goto eL
	}
	dp = kk
	e4 = do
	dq = e + 16
	goto a3
eq:
	j6 = 1
	goto er
ex:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
es:
	kb = 1
	goto ey
et:
	j9 = 25494080
	goto eu
ev:
	ka = 25493792
	goto ew
ez:
	eY = bd
	goto eA
eC:
	if base.B2i32(en == -532575944704)|base.B2i32(en == -523986010112) != 0 {
		bI = 0
		goto ab
	}
	if en != -515396075520 {
		do = e0
		goto eK
	}
	bI = base.B2i32(base.I32_wrap_i64(aJ) != 0)
	goto ab
eD:
	bI = base.I32_wrap_i64(aJ)
	goto ab
eE:
	u6 = aJ << (uint(base.I64_extend_i32_u(e2-ke)) % 64)
	goto eF
eG:
	e3 = int32(int64(kf&(kh-kg)) + int64(kh))
	goto eH
eI:
	ki = 0 - e3
	goto eJ
eL:
	bK = 1
	goto L
a5:
	bK = 0
	goto L
em:
	Ap = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Aq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(Ap))) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	As = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = As
	bK = 0
	goto L
ei:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dr + 1
	goto en
ej:
	if uint32(D) <= 9999 {
		goto eM
	}
	e7 = base.I32_div_u_s(D, int32(10000))
	if uint32(D) <= 99999 {
		goto eN
	}
	e8 = 1
	zs = int32(*(*uint16)(unsafe.Add(a, uint32(e7<<(uint(e8)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(zs)
	kv = D - e7*10000
	kw = 65535
	kx = 100
	ky = base.I32_div_u_s(kv&kw, kx)
	zt = int32(*(*uint16)(unsafe.Add(a, uint32(ky<<(uint(e8)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(zt)
	zu = int32(*(*uint16)(unsafe.Add(a, uint32((kv-ky*kx)&kw<<(uint(e8)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(zu)
	ao = e + 76
	goto g
eM:
	if uint32(D) <= 99 {
		goto eO
	}
	kp = D & 65535
	e6 = base.I32_div_u_s(kp, int32(100))
	if uint32(D) <= 999 {
		goto eP
	}
	kq = 1
	zn = int32(*(*uint16)(unsafe.Add(a, uint32(e6<<(uint(kq)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(zn)
	zo = int32(*(*uint16)(unsafe.Add(a, uint32((D-e6*100)&65535<<(uint(kq)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(zo)
	ao = e + 74
	goto g
eO:
	if !(uint32(D) <= 9) {
		zj = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(zj)
		ao = e + 72
		goto g
	}
	zi = D | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(zi)
	ao = e + 71
	goto g
eP:
	zk = e6 | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(zk)
	zl = base.I32_rem_u_s(kp, int32(100))
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(zl<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+1)) = uint16(zm)
	ao = e + 73
	goto g
eN:
	zp = e7 | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(zp)
	kr = base.I32_rem_u_s(D, int32(10000))
	ks = 100
	kt = base.I32_div_u_s(kr, ks)
	ku = 1
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(kt<<(uint(ku)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+1)) = uint16(zq)
	zr = int32(*(*uint16)(unsafe.Add(a, uint32((kr-kt*ks)&65535<<(uint(ku)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+3)) = uint16(zr)
	ao = e + 75
	goto g
ek:
	e9 = base.I32_div_u_s(D, int32(1000000))
	if !(uint32(D) <= 9999999) {
		ds = 1
		zz = int32(*(*uint16)(unsafe.Add(a, uint32(e9<<(uint(ds)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(zz)
		kG = D - e9*1000000
		kH = 10000
		kI = base.I32_div_u_s(kG, kH)
		zA = int32(*(*uint16)(unsafe.Add(a, uint32(kI<<(uint(ds)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(zA)
		kJ = kG - kI*kH
		kK = 65535
		kL = 100
		kM = base.I32_div_u_s(kJ&kK, kL)
		zB = int32(*(*uint16)(unsafe.Add(a, uint32(kM<<(uint(ds)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(zB)
		zC = int32(*(*uint16)(unsafe.Add(a, uint32((kJ-kM*kL)&kK<<(uint(ds)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(zC)
		ao = e + 78
		goto g
	}
	zv = e9 + 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(zv)
	kz = base.I32_rem_u_s(D, int32(1000000))
	kA = 10000
	kB = base.I32_div_u_s(kz, kA)
	fa = 1
	zw = int32(*(*uint16)(unsafe.Add(a, uint32(kB<<(uint(fa)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+1)) = uint16(zw)
	kC = kz - kB*kA
	kD = 65535
	kE = 100
	kF = base.I32_div_u_s(kC&kD, kE)
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(kF<<(uint(fa)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+3)) = uint16(zx)
	zy = int32(*(*uint16)(unsafe.Add(a, uint32((kC-kF*kE)&kD<<(uint(fa)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+5)) = uint16(zy)
	ao = e + 77
	goto g
el:
	zD = fb | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(zD)
	kN = base.I32_rem_u_s(D, int32(100000000))
	kO = 1000000
	kP = base.I32_div_u_s(kN, kO)
	dt = 1
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(kP<<(uint(dt)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+1)) = uint16(zE)
	kQ = kN - kP*kO
	kR = 10000
	kS = base.I32_div_u_s(kQ, kR)
	zF = int32(*(*uint16)(unsafe.Add(a, uint32(kS<<(uint(dt)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+3)) = uint16(zF)
	kT = kQ - kS*kR
	kU = 65535
	kV = 100
	kW = base.I32_div_u_s(kT&kU, kV)
	zG = int32(*(*uint16)(unsafe.Add(a, uint32(kW<<(uint(dt)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+5)) = uint16(zG)
	zH = int32(*(*uint16)(unsafe.Add(a, uint32((kT-kW*kV)&kU<<(uint(dt)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+7)) = uint16(zH)
	ao = e + 79
	goto g
a4:
	aC = *(*int64)(unsafe.Add(a, uint32(e)+16))
	c6 = aC & -4294967296
	if 18446743536838639616 <= uint64(aC) {
		goto eQ
	}
	if c6 == -541165879296 {
		goto eR
	}
	la = 0
	if 18446743528248705023 < uint64(aC) {
		bf = la
		goto M
	}
	ci = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(ci) < 1023)|base.B2i32(1090 < uint32(ci)) != 0 {
		bf = la
		goto M
	}
	fc = (ci - 1023) & 65535
	lb = 52
	if 1076 <= uint32(ci) {
		goto eS
	}
	u7 = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(lb-fc)) % 64))
eT:
	lc = base.I32_wrap_i64(u7)
	ld = 1
	le = ld << (uint(fc) % 32)
	if uint32(ci) < 1039 {
		goto eU
	}
	fd = lc
eV:
	if aC < 0 {
		goto eW
	}
	lf = fd
eX:
	bf = lf
M:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	lp = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if lp != 0 {
		goto eY
	}
	bJ = 0
	z4 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(z4-16))))
	if z5&8 != 0 {
		aT = bJ
		goto u
	}
	u9 = *(*int64)(unsafe.Add(a, uint32(Z+16)))
	if u9&-4294967296 == -515396075520 {
		aT = bJ
		goto u
	}
	lq = base.I32_wrap_i64(u9)
	if lq == 0 {
		aT = bJ
		goto u
	}
	va = *(*int64)(unsafe.Add(a, uint32(lq+40)))
	if base.B2i32(va&8 == 0) == 0 {
		goto eZ
	}
	if va&16 == 0 {
		aT = bJ
		goto u
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if z6 != 0 {
		aT = bJ
		goto u
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	if z7 != 0 {
		aT = bJ
		goto u
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(Z+56)))
	if z8 != 0 {
		aT = 1
		goto u
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	aT = base.B2i32(z9 != 0)
u:
	lr = aT
e0:
	if lr != 0 {
		goto ac
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(Aa-16))))
	if Ab&8 == 0 {
		goto ac
	}
	ls = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	Ac = *(*int32)(unsafe.Add(a, uint32(ls)))
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	if Ae != 25489056 {
		goto ac
	}
	Af = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	if Af == 0 {
		goto ac
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(ls+16)))
	Ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ag)+8))))
	Ai = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	Aj = *(*int32)(unsafe.Add(a, uint32(Z)))
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	cl = *(*int32)(unsafe.Add(a, uint32(Ak)))
	if base.B2i32(uint32(cl) < 25493792)|base.B2i32(25494656 <= uint32(cl)) != 0 {
		goto e1
	}
	lt = 25494368
	if uint32(cl) < uint32(lt) {
		goto e2
	}
	lu = lt
e3:
	if uint32(cl) < 25494080 {
		goto e4
	}
	lv = lu
e5:
	fj = base.I32_div_s(cl-lv, int32(24))
	if base.B2i32(14 < uint32(fj))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(fj)%32))&1 == 0) != 0 {
		goto e6
	}
	Al = *(*int32)(unsafe.Add(a, uint32(fj<<2)+uint32(_consts[30])))
	lw = Al
e7:
	Am = base.I32_div_u_s(Ah-Ai, lw)
	lx = Am
e8:
	if uint32(lx) <= uint32(D+l) {
		goto ac
	}
	An = *(*int32)(unsafe.Add(a, uint32(o)))
	Ao = *(*int32)(unsafe.Add(a, uint32(An+40)))
	*(*uint16)(unsafe.Add(a, uint32(Ao+l<<(uint(km)%32)+dr))) = uint16(bf)
ac:
	ly = 1
	lz = D + ly
	if bd != lz {
		D = lz
		dr = dr + 2
		goto eh
	}
	bK = ly
	goto L
e9:
	m.StepsLeft = b - 1
	zW = m.T0[k9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, ko, kn, dq)
	a = m.M
	b = m.StepsLeft
	zX = *(*int32)(unsafe.Add(a, uint32(e)+44))
	zY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zY
	zZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	z0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z0
	if zW != 0 {
		goto a4
	}
	bK = 0
	goto L
eo:
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+12))
	if k9 != 0 {
		goto e9
	}
	goto ep
fa:
	if c6 == -489626271744 {
		goto fb
	}
	m.StepsLeft = b - 1
	z3 = Fn1672(m, l0, dq, e+24)
	a = m.M
	b = m.StepsLeft
	if z3 == 0 {
		goto a5
	}
fc:
	Mv = *(*float64)(unsafe.Add(a, uint32(e)+24))
	eo = base.I64_reinterpret_f64(Mv)
	ck = base.I32_wrap_i64(int64(uint64(eo)>>52)) & 2047
	if base.B2i32(uint32(ck) < 1023)|base.B2i32(1090 < uint32(ck)) != 0 {
		goto fd
	}
	fh = (ck - 1023) & 65535
	lj = 52
	if 1076 <= uint32(ck) {
		goto fe
	}
	u8 = int64(uint64(eo) >> (uint(base.I64_extend_i32_u(lj-fh)) % 64))
ff:
	lk = base.I32_wrap_i64(u8)
	ll = 1
	lm = ll << (uint(fh) % 32)
	if uint32(ck) < 1039 {
		goto fg
	}
	fi = lk
fh:
	if eo < 0 {
		goto fi
	}
	ln = fi
fj:
	lo = ln
fk:
	bf = base.I32_extend16_s(lo)
	goto M
eQ:
	if base.B2i32(c6 == -532575944704)|base.B2i32(c6 == -523986010112) != 0 {
		bf = 0
		goto M
	}
	if c6 != -515396075520 {
		goto fa
	}
	bf = base.B2i32(base.I32_wrap_i64(aC) != 0)
	goto M
eR:
	bf = base.I32_wrap_i64(aC)
	goto M
eS:
	u7 = aC << (uint(base.I64_extend_i32_u(fc-lb)) % 64)
	goto eT
eU:
	fd = int32(int64(lc&(le-ld)) + int64(le))
	goto eV
eW:
	lf = 0 - fd
	goto eX
fb:
	fe = base.I32_wrap_i64(aC)
	lg = *(*int32)(unsafe.Add(a, uint32(fe)))
	if lg&16 == 0 {
		goto fl
	}
	du = fe
	cj = lg
fm:
	if cj&2048 != 0 {
		hz = base.F64_convert_i32_u(int32(uint32(cj) >> 16))
		goto a6
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if cj&64 != 0 {
		goto fn
	}
	fg = z2
fo:
	lh = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if cj&1024 != 0 {
		goto fp
	}
	m.StepsLeft = b - 1
	Mu = Fn1803(m, fg, lh)
	a = m.M
	b = m.StepsLeft
	hz = Mu
a6:
	*(*float64)(unsafe.Add(a, uint32(e+24))) = hz
	li = 1
fq:
	if li != 0 {
		goto fc
	}
	goto a5
fl:
	m.StepsLeft = b - 1
	ff = Fn5955(m, fe, l0)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		z1 = *(*int32)(unsafe.Add(a, uint32(ff)))
		du = ff
		cj = z1
		goto fm
	}
	li = 0
	goto fq
fn:
	fg = du + 8
	goto fo
fp:
	m.StepsLeft = b - 1
	Mt = Fn1801(m, fg, lh)
	a = m.M
	b = m.StepsLeft
	hz = Mt
	goto a6
fd:
	lo = 0
	goto fk
fe:
	u8 = eo << (uint(base.I64_extend_i32_u(fh-lj)) % 64)
	goto ff
fg:
	fi = int32(int64(lk&(lm-ll)) + int64(lm))
	goto fh
fi:
	ln = 0 - fi
	goto fj
eY:
	lx = lp
	goto e8
eZ:
	lr = 1
	goto e0
e6:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	lw = 1
	goto e7
e2:
	lu = 25494080
	goto e3
e4:
	lv = 25493792
	goto e5
N:
	Ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = Cf
	fH = bN
	goto aW
a7:
	lS = 1
	fu = l0 + 48
	lT = f + 52
	lU = f + 32
	E = ft
	dy = ft << (uint(lS) % 32)
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dw
	MP = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	A0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = MP | -498216206336
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = fu
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 2
	A1 = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = f + 44
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = A1
	if 0 <= E {
		goto fs
	}
	t = f + 70
	if uint32(E) <= 999999 {
		goto ft
	}
	if uint32(E) <= 99999999 {
		goto fu
	}
	fA = base.I32_div_u_s(E, int32(100000000))
	if uint32(E) <= 999999999 {
		goto fv
	}
	co = 1
	Bs = int32(*(*uint16)(unsafe.Add(a, uint32(fA<<(uint(co)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(Bs)
	mv = E - fA*100000000
	mw = 1000000
	mx = base.I32_div_u_s(mv, mw)
	Bt = int32(*(*uint16)(unsafe.Add(a, uint32(mx<<(uint(co)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(Bt)
	my = mv - mx*mw
	mz = 10000
	mA = base.I32_div_u_s(my, mz)
	Bu = int32(*(*uint16)(unsafe.Add(a, uint32(mA<<(uint(co)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Bu)
	mB = my - mA*mz
	mC = 65535
	mD = 100
	mE = base.I32_div_u_s(mB&mC, mD)
	Bv = int32(*(*uint16)(unsafe.Add(a, uint32(mE<<(uint(co)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(Bv)
	Bw = int32(*(*uint16)(unsafe.Add(a, uint32((mB-mE*mD)&mC<<(uint(co)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(Bw)
	aq = f + 80
h:
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	m.StepsLeft = b - 1
	mF = Fn6707(m, l0, t, aq-t, f+56)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = mF
fx:
	Bx = *(*int32)(unsafe.Add(a, uint32(c)))
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	mG = *(*int32)(unsafe.Add(a, uint32(BA)+20))
	if mG != 0 {
		goto fy
	}
fz:
	m.StepsLeft = b - 1
	BB = Fn6978(m, l0, c, lU, lT, dx)
	a = m.M
	b = m.StepsLeft
	BC = *(*int32)(unsafe.Add(a, uint32(f)+44))
	BD = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(BC))) = BD
	BE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	BF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(BE))) = BF
	if BB != 0 {
		goto a8
	}
	bN = 0
	goto N
aC:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -523986010112
	lR = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = lR
	AZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = AZ
	dw = lR
	ft = 0
	dx = f + 16
	goto a7
dc:
	Ay = *(*int32)(unsafe.Add(a, uint32(c)))
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(Az)+4)))
	if AA&16 == 0 {
		goto aC
	}
	lA = *(*int32)(unsafe.Add(a, uint32(R+24)))
	if lA != 0 {
		bh = lA
		goto ad
	}
	ap = 0
	AB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(AB-16))))
	if AC&8 != 0 {
		aU = ap
		goto v
	}
	vb = *(*int64)(unsafe.Add(a, uint32(R+16)))
	if vb&-4294967296 == -515396075520 {
		aU = ap
		goto v
	}
	lB = base.I32_wrap_i64(vb)
	if lB == 0 {
		aU = ap
		goto v
	}
	vc = *(*int64)(unsafe.Add(a, uint32(lB+40)))
	if base.B2i32(vc&8 == 0) == 0 {
		goto fA
	}
	if vc&16 == 0 {
		aU = ap
		goto v
	}
	AD = *(*int32)(unsafe.Add(a, uint32(R+24)))
	if AD != 0 {
		aU = ap
		goto v
	}
	AE = *(*int32)(unsafe.Add(a, uint32(R+32)))
	if AE != 0 {
		aU = ap
		goto v
	}
	AF = *(*int32)(unsafe.Add(a, uint32(R+56)))
	if AF != 0 {
		aU = 1
		goto v
	}
	AG = *(*int32)(unsafe.Add(a, uint32(R - -64)))
	aU = base.B2i32(AG != 0)
v:
	lC = aU
fB:
	if lC != 0 {
		bh = ap
		goto ad
	}
	AH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(AH-16))))
	if AI&8 == 0 {
		bh = ap
		goto ad
	}
	lD = *(*int32)(unsafe.Add(a, uint32(R+16)))
	AJ = *(*int32)(unsafe.Add(a, uint32(lD)))
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	if AL != 25489056 {
		bh = ap
		goto ad
	}
	AM = *(*int32)(unsafe.Add(a, uint32(R+48)))
	if AM == 0 {
		bh = ap
		goto ad
	}
	AN = *(*int32)(unsafe.Add(a, uint32(lD+16)))
	AO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(AN)+8))))
	AP = *(*int32)(unsafe.Add(a, uint32(R+32)))
	AQ = *(*int32)(unsafe.Add(a, uint32(R)))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	cm = *(*int32)(unsafe.Add(a, uint32(AR)))
	if base.B2i32(uint32(cm) < 25493792)|base.B2i32(25494656 <= uint32(cm)) != 0 {
		goto fC
	}
	lE = 25494368
	if uint32(cm) < uint32(lE) {
		goto fD
	}
	lF = lE
fE:
	if uint32(cm) < 25494080 {
		goto fF
	}
	lG = lF
fG:
	fl = base.I32_div_s(cm-lG, int32(24))
	if base.B2i32(14 < uint32(fl))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(fl)%32))&1 == 0) != 0 {
		goto fH
	}
	AS = *(*int32)(unsafe.Add(a, uint32(fl<<2)+uint32(_consts[30])))
	lH = AS
fI:
	AT = base.I32_div_u_s(AO-AP, lH)
	bh = AT
ad:
	if base.B2i32(uint32(bh) < uint32(l))|base.B2i32(uint32(bh-l) < uint32(bg)) != 0 {
		goto aC
	}
	AU = *(*int32)(unsafe.Add(a, uint32(c)))
	lI = *(*int32)(unsafe.Add(a, uint32(AU)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(lI-12)))
	if fm == 0 {
		goto aC
	}
	if uint32(bg) < uint32(fm) {
		goto fJ
	}
	fn = fm
fK:
	AV = *(*int32)(unsafe.Add(a, uint32(o)))
	AW = *(*int32)(unsafe.Add(a, uint32(AV+40)))
	fo = AW + l<<1
	fp = 0
	fq = lI
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int64)(unsafe.Add(a, uint32(fq)))
	ep = aK & -4294967296
	if 18446743536838639616 <= uint64(aK) {
		goto fM
	}
	if ep == -541165879296 {
		goto fN
	}
	lJ = 0
	if 18446743528248705023 < uint64(aK) {
		bL = lJ
		goto ae
	}
	cn = base.I32_wrap_i64(int64(uint64(aK)>>52)) & 2047
	if base.B2i32(uint32(cn) < 1023)|base.B2i32(1090 < uint32(cn)) != 0 {
		bL = lJ
		goto ae
	}
	fr = (cn - 1023) & 65535
	lK = 52
	if 1076 <= uint32(cn) {
		goto fO
	}
	vd = int64(uint64(aK) >> (uint(base.I64_extend_i32_u(lK-fr)) % 64))
fP:
	lL = base.I32_wrap_i64(vd)
	lM = 1
	lN = lM << (uint(fr) % 32)
	if uint32(cn) < 1039 {
		goto fQ
	}
	fs = lL
fR:
	if aK < 0 {
		goto fS
	}
	lO = fs
fT:
	bL = lO
ae:
	*(*uint16)(unsafe.Add(a, uint32(fo))) = uint16(bL)
	lP = fp + 1
	if fn != lP {
		fo = fo + 2
		fp = lP
		fq = fq + 8
		goto fL
	}
	dv = fn
fU:
	if dv == bg {
		fH = 1
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -523986010112
	lQ = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = lQ
	AX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = AX
	if uint32(bg) <= uint32(dv) {
		goto fV
	}
	dw = lQ
	ft = dv
	dx = f + 16
	goto a7
fA:
	lC = 1
	goto fB
fH:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	lH = 1
	goto fI
fD:
	lF = 25494080
	goto fE
fF:
	lG = 25493792
	goto fG
fJ:
	fn = bg
	goto fK
fM:
	if base.B2i32(ep == -532575944704)|base.B2i32(ep == -523986010112) != 0 {
		bL = 0
		goto ae
	}
	if ep != -515396075520 {
		dv = fp
		goto fU
	}
	bL = base.B2i32(base.I32_wrap_i64(aK) != 0)
	goto ae
fN:
	bL = base.I32_wrap_i64(aK)
	goto ae
fO:
	vd = aK << (uint(base.I64_extend_i32_u(fr-lK)) % 64)
	goto fP
fQ:
	fs = int32(int64(lL&(lN-lM)) + int64(lN))
	goto fR
fS:
	lO = 0 - fs
	goto fT
fV:
	bN = 1
	goto N
a9:
	bN = 0
	goto N
fw:
	Ca = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Cb = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cb
	Cc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Cd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Cd
	bN = 0
	goto N
fs:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dy + 1
	goto fx
ft:
	if uint32(E) <= 9999 {
		goto fW
	}
	fw = base.I32_div_u_s(E, int32(10000))
	if uint32(E) <= 99999 {
		goto fX
	}
	fx = 1
	Bc = int32(*(*uint16)(unsafe.Add(a, uint32(fw<<(uint(fx)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(Bc)
	l3 = E - fw*10000
	l4 = 65535
	l5 = 100
	l6 = base.I32_div_u_s(l3&l4, l5)
	Bd = int32(*(*uint16)(unsafe.Add(a, uint32(l6<<(uint(fx)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(Bd)
	Be = int32(*(*uint16)(unsafe.Add(a, uint32((l3-l6*l5)&l4<<(uint(fx)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Be)
	aq = f + 76
	goto h
fW:
	if uint32(E) <= 99 {
		goto fY
	}
	lV = E & 65535
	fv = base.I32_div_u_s(lV, int32(100))
	if uint32(E) <= 999 {
		goto fZ
	}
	lW = 1
	A7 = int32(*(*uint16)(unsafe.Add(a, uint32(fv<<(uint(lW)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(A7)
	A8 = int32(*(*uint16)(unsafe.Add(a, uint32((E-fv*100)&65535<<(uint(lW)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(A8)
	aq = f + 74
	goto h
fY:
	if !(uint32(E) <= 9) {
		A3 = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(A3)
		aq = f + 72
		goto h
	}
	A2 = E | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(A2)
	aq = f + 71
	goto h
fZ:
	A4 = fv | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(A4)
	A5 = base.I32_rem_u_s(lV, int32(100))
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(A5<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+1)) = uint16(A6)
	aq = f + 73
	goto h
fX:
	A9 = fw | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(A9)
	lX = base.I32_rem_u_s(E, int32(10000))
	lY = 100
	lZ = base.I32_div_u_s(lX, lY)
	l2 = 1
	Ba = int32(*(*uint16)(unsafe.Add(a, uint32(lZ<<(uint(l2)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+1)) = uint16(Ba)
	Bb = int32(*(*uint16)(unsafe.Add(a, uint32((lX-lZ*lY)&65535<<(uint(l2)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+3)) = uint16(Bb)
	aq = f + 75
	goto h
fu:
	fy = base.I32_div_u_s(E, int32(1000000))
	if !(uint32(E) <= 9999999) {
		dz = 1
		Bj = int32(*(*uint16)(unsafe.Add(a, uint32(fy<<(uint(dz)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(Bj)
		me = E - fy*1000000
		mf = 10000
		mg = base.I32_div_u_s(me, mf)
		Bk = int32(*(*uint16)(unsafe.Add(a, uint32(mg<<(uint(dz)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(Bk)
		mh = me - mg*mf
		mi = 65535
		mj = 100
		mk = base.I32_div_u_s(mh&mi, mj)
		Bl = int32(*(*uint16)(unsafe.Add(a, uint32(mk<<(uint(dz)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Bl)
		Bm = int32(*(*uint16)(unsafe.Add(a, uint32((mh-mk*mj)&mi<<(uint(dz)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(Bm)
		aq = f + 78
		goto h
	}
	Bf = fy + 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(Bf)
	l7 = base.I32_rem_u_s(E, int32(1000000))
	l8 = 10000
	l9 = base.I32_div_u_s(l7, l8)
	fz = 1
	Bg = int32(*(*uint16)(unsafe.Add(a, uint32(l9<<(uint(fz)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+1)) = uint16(Bg)
	ma = l7 - l9*l8
	mb = 65535
	mc = 100
	md = base.I32_div_u_s(ma&mb, mc)
	Bh = int32(*(*uint16)(unsafe.Add(a, uint32(md<<(uint(fz)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+3)) = uint16(Bh)
	Bi = int32(*(*uint16)(unsafe.Add(a, uint32((ma-md*mc)&mb<<(uint(fz)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+5)) = uint16(Bi)
	aq = f + 77
	goto h
fv:
	Bn = fA | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(Bn)
	ml = base.I32_rem_u_s(E, int32(100000000))
	mm = 1000000
	mn = base.I32_div_u_s(ml, mm)
	dA = 1
	Bo = int32(*(*uint16)(unsafe.Add(a, uint32(mn<<(uint(dA)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+1)) = uint16(Bo)
	mo = ml - mn*mm
	mp = 10000
	mq = base.I32_div_u_s(mo, mp)
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(mq<<(uint(dA)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+3)) = uint16(Bp)
	mr = mo - mq*mp
	ms = 65535
	mt = 100
	mu = base.I32_div_u_s(mr&ms, mt)
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(mu<<(uint(dA)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+5)) = uint16(Bq)
	Br = int32(*(*uint16)(unsafe.Add(a, uint32((mr-mu*mt)&ms<<(uint(dA)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+7)) = uint16(Br)
	aq = f + 79
	goto h
a8:
	aD = *(*int64)(unsafe.Add(a, uint32(f)+16))
	c7 = aD & -4294967296
	if 18446743536838639616 <= uint64(aD) {
		goto f0
	}
	if c7 == -541165879296 {
		goto f1
	}
	mI = 0
	if 18446743528248705023 < uint64(aD) {
		bi = mI
		goto O
	}
	cp = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(cp) < 1023)|base.B2i32(1090 < uint32(cp)) != 0 {
		bi = mI
		goto O
	}
	fB = (cp - 1023) & 65535
	mJ = 52
	if 1076 <= uint32(cp) {
		goto f2
	}
	ve = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(mJ-fB)) % 64))
f3:
	mK = base.I32_wrap_i64(ve)
	mL = 1
	mM = mL << (uint(fB) % 32)
	if uint32(cp) < 1039 {
		goto f4
	}
	fC = mK
f5:
	if aD < 0 {
		goto f6
	}
	mN = fC
f7:
	bi = mN
O:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	mR = *(*int32)(unsafe.Add(a, uint32(aa+24)))
	if mR != 0 {
		goto f8
	}
	bM = 0
	BP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP-16))))
	if BQ&8 != 0 {
		aV = bM
		goto w
	}
	vf = *(*int64)(unsafe.Add(a, uint32(aa+16)))
	if vf&-4294967296 == -515396075520 {
		aV = bM
		goto w
	}
	mS = base.I32_wrap_i64(vf)
	if mS == 0 {
		aV = bM
		goto w
	}
	vg = *(*int64)(unsafe.Add(a, uint32(mS+40)))
	if base.B2i32(vg&8 == 0) == 0 {
		goto f9
	}
	if vg&16 == 0 {
		aV = bM
		goto w
	}
	BR = *(*int32)(unsafe.Add(a, uint32(aa+24)))
	if BR != 0 {
		aV = bM
		goto w
	}
	BS = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	if BS != 0 {
		aV = bM
		goto w
	}
	BT = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	if BT != 0 {
		aV = 1
		goto w
	}
	BU = *(*int32)(unsafe.Add(a, uint32(aa - -64)))
	aV = base.B2i32(BU != 0)
w:
	mT = aV
ga:
	if mT != 0 {
		goto af
	}
	BV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(BV-16))))
	if BW&8 == 0 {
		goto af
	}
	mU = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	BX = *(*int32)(unsafe.Add(a, uint32(mU)))
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	if BZ != 25489056 {
		goto af
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if B0 == 0 {
		goto af
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(mU+16)))
	B2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B1)+8))))
	B3 = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	B4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	cr = *(*int32)(unsafe.Add(a, uint32(B5)))
	if base.B2i32(uint32(cr) < 25493792)|base.B2i32(25494656 <= uint32(cr)) != 0 {
		goto gb
	}
	mV = 25494368
	if uint32(cr) < uint32(mV) {
		goto gc
	}
	mW = mV
gd:
	if uint32(cr) < 25494080 {
		goto ge
	}
	mX = mW
gf:
	fG = base.I32_div_s(cr-mX, int32(24))
	if base.B2i32(14 < uint32(fG))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(fG)%32))&1 == 0) != 0 {
		goto gg
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(fG<<2)+uint32(_consts[30])))
	mY = B6
gh:
	B7 = base.I32_div_u_s(B2-B3, mY)
	mZ = B7
gi:
	if uint32(mZ) <= uint32(E+l) {
		goto af
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(o)))
	B9 = *(*int32)(unsafe.Add(a, uint32(B8+40)))
	*(*uint16)(unsafe.Add(a, uint32(B9+l<<(uint(lS)%32)+dy))) = uint16(bi)
af:
	m0 = 1
	m1 = E + m0
	if bg != m1 {
		E = m1
		dy = dy + 2
		goto fr
	}
	bN = m0
	goto N
gj:
	m.StepsLeft = b - 1
	BG = m.T0[mH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, lU, lT, dx)
	a = m.M
	b = m.StepsLeft
	BH = *(*int32)(unsafe.Add(a, uint32(f)+44))
	BI = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(BH))) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	BK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BK
	if BG != 0 {
		goto a8
	}
	bN = 0
	goto N
fy:
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+12))
	if mH != 0 {
		goto gj
	}
	goto fz
gk:
	if c7 == -489626271744 {
		goto gl
	}
	m.StepsLeft = b - 1
	BN = Fn1672(m, l0, dx, f+24)
	a = m.M
	b = m.StepsLeft
	if BN == 0 {
		goto a9
	}
gm:
	My = *(*float64)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	BO = Fn11201(m, My, 65535, 1039, 1090)
	a = m.M
	b = m.StepsLeft
	bi = BO
	goto O
f0:
	if base.B2i32(c7 == -532575944704)|base.B2i32(c7 == -523986010112) != 0 {
		bi = 0
		goto O
	}
	if c7 != -515396075520 {
		goto gk
	}
	bi = base.B2i32(base.I32_wrap_i64(aD) != 0)
	goto O
f1:
	bi = base.I32_wrap_i64(aD)
	goto O
f2:
	ve = aD << (uint(base.I64_extend_i32_u(fB-mJ)) % 64)
	goto f3
f4:
	fC = int32(int64(mK&(mM-mL)) + int64(mM))
	goto f5
f6:
	mN = 0 - fC
	goto f7
gl:
	fD = base.I32_wrap_i64(aD)
	mO = *(*int32)(unsafe.Add(a, uint32(fD)))
	if mO&16 == 0 {
		goto gn
	}
	dB = fD
	cq = mO
gp:
	if cq&2048 != 0 {
		hA = base.F64_convert_i32_u(int32(uint32(cq) >> 16))
		goto ba
	}
	BM = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if cq&64 != 0 {
		goto gq
	}
	fF = BM
gr:
	mP = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if cq&1024 != 0 {
		goto gs
	}
	m.StepsLeft = b - 1
	Mx = Fn1803(m, fF, mP)
	a = m.M
	b = m.StepsLeft
	hA = Mx
ba:
	*(*float64)(unsafe.Add(a, uint32(f+24))) = hA
	mQ = 1
gt:
	if mQ != 0 {
		goto gm
	}
	goto a9
gn:
	m.StepsLeft = b - 1
	fE = Fn5955(m, fD, l0)
	a = m.M
	b = m.StepsLeft
	if fE != 0 {
		BL = *(*int32)(unsafe.Add(a, uint32(fE)))
		dB = fE
		cq = BL
		goto gp
	}
	mQ = 0
	goto gt
gq:
	fF = dB + 8
	goto gr
gs:
	m.StepsLeft = b - 1
	Mw = Fn1801(m, fF, mP)
	a = m.M
	b = m.StepsLeft
	hA = Mw
	goto ba
f8:
	mZ = mR
	goto gi
f9:
	mT = 1
	goto ga
gg:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	mY = 1
	goto gh
gc:
	mW = 25494080
	goto gd
ge:
	mX = 25493792
	goto gf
P:
	D0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(D0))) = D1
	f0 = bP
	goto aV
bb:
	fM = j + 16
	nh = 2
	fN = l0 + 48
	ni = 1
	nj = j + 52
	nk = j + 32
	fO = dG<<(uint(ni)%32) | ni
	fP = dG<<(uint(nh)%32) + l<<(uint(nh)%32)
	F = dG
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = dF
	MQ = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	CN = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = j + 24
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = CN
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = MQ | -498216206336
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = fN
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = 2
	CO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = j + 44
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = CO
	if 0 <= F {
		goto gv
	}
	u = j + 70
	if uint32(F) <= 999999 {
		goto gw
	}
	if uint32(F) <= 99999999 {
		goto gx
	}
	fV = base.I32_div_u_s(F, int32(100000000))
	if uint32(F) <= 999999999 {
		goto gy
	}
	cv = 1
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<(uint(cv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(Df)
	nT = F - fV*100000000
	nU = 1000000
	nV = base.I32_div_u_s(nT, nU)
	Dg = int32(*(*uint16)(unsafe.Add(a, uint32(nV<<(uint(cv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(Dg)
	nW = nT - nV*nU
	nX = 10000
	nY = base.I32_div_u_s(nW, nX)
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(nY<<(uint(cv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(Dh)
	nZ = nW - nY*nX
	n0 = 65535
	n1 = 100
	n2 = base.I32_div_u_s(nZ&n0, n1)
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(n2<<(uint(cv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(Di)
	Dj = int32(*(*uint16)(unsafe.Add(a, uint32((nZ-n2*n1)&n0<<(uint(cv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(Dj)
	as = j + 80
i:
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = 0
	m.StepsLeft = b - 1
	n3 = Fn6707(m, l0, u, as-u, j+56)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = n3
gA:
	Dk = *(*int32)(unsafe.Add(a, uint32(c)))
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	n4 = *(*int32)(unsafe.Add(a, uint32(Dn)+20))
	if n4 != 0 {
		goto gB
	}
gC:
	m.StepsLeft = b - 1
	Do = Fn6978(m, l0, c, nk, nj, fM)
	a = m.M
	b = m.StepsLeft
	Dp = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Dq = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dq
	Dr = *(*int32)(unsafe.Add(a, uint32(j)+24))
	Ds = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = Ds
	if Do != 0 {
		goto bc
	}
	bP = 0
	goto P
db:
	Cl = *(*int32)(unsafe.Add(a, uint32(c)))
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(Cm)+4)))
	if Cn&16 == 0 {
		goto aD
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if m3 != 0 {
		bk = m3
		goto ag
	}
	ar = 0
	Co = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(Co-16))))
	if Cp&8 != 0 {
		aW = ar
		goto x
	}
	vh = *(*int64)(unsafe.Add(a, uint32(S+16)))
	if vh&-4294967296 == -515396075520 {
		aW = ar
		goto x
	}
	m4 = base.I32_wrap_i64(vh)
	if m4 == 0 {
		aW = ar
		goto x
	}
	vi = *(*int64)(unsafe.Add(a, uint32(m4+40)))
	if base.B2i32(vi&8 == 0) == 0 {
		goto gD
	}
	if vi&16 == 0 {
		aW = ar
		goto x
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if Cq != 0 {
		aW = ar
		goto x
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(S+32)))
	if Cr != 0 {
		aW = ar
		goto x
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(S+56)))
	if Cs != 0 {
		aW = 1
		goto x
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(S - -64)))
	aW = base.B2i32(Ct != 0)
x:
	m5 = aW
gE:
	if m5 != 0 {
		bk = ar
		goto ag
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(Cu-16))))
	if Cv&8 == 0 {
		bk = ar
		goto ag
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	Cw = *(*int32)(unsafe.Add(a, uint32(m6)))
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	if Cy != 25489056 {
		bk = ar
		goto ag
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(S+48)))
	if Cz == 0 {
		bk = ar
		goto ag
	}
	CA = *(*int32)(unsafe.Add(a, uint32(m6+16)))
	CB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(CA)+8))))
	CC = *(*int32)(unsafe.Add(a, uint32(S+32)))
	CD = *(*int32)(unsafe.Add(a, uint32(S)))
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	cs = *(*int32)(unsafe.Add(a, uint32(CE)))
	if base.B2i32(uint32(cs) < 25493792)|base.B2i32(25494656 <= uint32(cs)) != 0 {
		goto gF
	}
	m7 = 25494368
	if uint32(cs) < uint32(m7) {
		goto gG
	}
	m8 = m7
gH:
	if uint32(cs) < 25494080 {
		goto gI
	}
	m9 = m8
gJ:
	fI = base.I32_div_s(cs-m9, int32(24))
	if base.B2i32(14 < uint32(fI))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(fI)%32))&1 == 0) != 0 {
		goto gK
	}
	CF = *(*int32)(unsafe.Add(a, uint32(fI<<2)+uint32(_consts[30])))
	na = CF
gL:
	CG = base.I32_div_u_s(CB-CC, na)
	bk = CG
ag:
	if base.B2i32(uint32(bk) < uint32(l))|base.B2i32(uint32(bk-l) < uint32(bj)) != 0 {
		goto aD
	}
	CH = *(*int32)(unsafe.Add(a, uint32(c)))
	nb = *(*int32)(unsafe.Add(a, uint32(CH)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(nb-12)))
	if fJ == 0 {
		goto aD
	}
	if uint32(bj) < uint32(fJ) {
		goto gM
	}
	fK = fJ
gN:
	CI = *(*int32)(unsafe.Add(a, uint32(o)))
	CJ = *(*int32)(unsafe.Add(a, uint32(CI+40)))
	nc = CJ + l<<2
	ct = nc
	fL = nb
	dC = m2
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(fL)))
	b3 = b2 & -4294967296
	if 18446743536838639616 <= uint64(b2) {
		goto gP
	}
	if b3 == -541165879296 {
		goto gQ
	}
	if 18446743528248705023 < uint64(b2) {
		dD = ct
		goto bd
	}
	cu = ct
	da = base.F32_demote_f64(base.F64_reinterpret_i64(b2))
av:
	*(*float32)(unsafe.Add(a, uint32(cu))) = da
	nd = dC + 1
	if fK != nd {
		ct = ct + 4
		fL = fL + 8
		dC = nd
		goto gO
	}
	dE = fK
gR:
	ne = 1
	if dE == bj {
		f0 = ne
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -523986010112
	nf = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = nf
	CK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = CK
	if uint32(bj) <= uint32(dE) {
		bP = ne
		goto P
	}
	dF = nf
	dG = dE
	goto bb
aD:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -523986010112
	ng = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ng
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = CL
	dF = ng
	dG = m2
	goto bb
gD:
	m5 = 1
	goto gE
gK:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	na = 1
	goto gL
gG:
	m8 = 25494080
	goto gH
gI:
	m9 = 25493792
	goto gJ
gM:
	fK = bj
	goto gN
bd:
	if b3 == -532575944704 {
		cu = dD
		da = float32(0)
		goto av
	}
	if base.I32_wrap_i64(b2) != 0 {
		goto gS
	}
	vF = float32(0)
gT:
	if b3 == -515396075520 {
		cu = dD
		da = vF
		goto av
	}
	cu = dD
	da = math.Float32frombits(uint32(0x7fc00000))
	goto av
gP:
	if base.B2i32(base.B2i32(b3 == -532575944704)|base.B2i32(b3 == -515396075520) == 0)&base.B2i32(b3 != -523986010112) != 0 {
		dE = dC
		goto gR
	}
	dD = nc + dC<<2
	goto bd
gQ:
	cu = ct
	da = base.F32_convert_i32_s(base.I32_wrap_i64(b2))
	goto av
gS:
	vF = float32(1)
	goto gT
be:
	bP = 0
	goto P
gz:
	DW = *(*int32)(unsafe.Add(a, uint32(j)+44))
	DX = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(DW))) = DX
	DY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	DZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(DY))) = DZ
	bP = 0
	goto P
gv:
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = fO
	goto gA
gw:
	if uint32(F) <= 9999 {
		goto gU
	}
	fR = base.I32_div_u_s(F, int32(10000))
	if uint32(F) <= 99999 {
		goto gV
	}
	fS = 1
	CZ = int32(*(*uint16)(unsafe.Add(a, uint32(fR<<(uint(fS)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(CZ)
	nr = F - fR*10000
	ns = 65535
	nt = 100
	nu = base.I32_div_u_s(nr&ns, nt)
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(nu<<(uint(fS)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(C0)
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32((nr-nu*nt)&ns<<(uint(fS)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(C1)
	as = j + 76
	goto i
gU:
	if uint32(F) <= 99 {
		goto gW
	}
	nl = F & 65535
	fQ = base.I32_div_u_s(nl, int32(100))
	if uint32(F) <= 999 {
		goto gX
	}
	nm = 1
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(fQ<<(uint(nm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(CU)
	CV = int32(*(*uint16)(unsafe.Add(a, uint32((F-fQ*100)&65535<<(uint(nm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(CV)
	as = j + 74
	goto i
gW:
	if !(uint32(F) <= 9) {
		CQ = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(CQ)
		as = j + 72
		goto i
	}
	CP = F | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(CP)
	as = j + 71
	goto i
gX:
	CR = fQ | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(CR)
	CS = base.I32_rem_u_s(nl, int32(100))
	CT = int32(*(*uint16)(unsafe.Add(a, uint32(CS<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(CT)
	as = j + 73
	goto i
gV:
	CW = fR | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(CW)
	nn = base.I32_rem_u_s(F, int32(10000))
	no = 100
	np = base.I32_div_u_s(nn, no)
	nq = 1
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(np<<(uint(nq)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(CX)
	CY = int32(*(*uint16)(unsafe.Add(a, uint32((nn-np*no)&65535<<(uint(nq)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+3)) = uint16(CY)
	as = j + 75
	goto i
gx:
	fT = base.I32_div_u_s(F, int32(1000000))
	if !(uint32(F) <= 9999999) {
		dH = 1
		C6 = int32(*(*uint16)(unsafe.Add(a, uint32(fT<<(uint(dH)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(C6)
		nC = F - fT*1000000
		nD = 10000
		nE = base.I32_div_u_s(nC, nD)
		C7 = int32(*(*uint16)(unsafe.Add(a, uint32(nE<<(uint(dH)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(C7)
		nF = nC - nE*nD
		nG = 65535
		nH = 100
		nI = base.I32_div_u_s(nF&nG, nH)
		C8 = int32(*(*uint16)(unsafe.Add(a, uint32(nI<<(uint(dH)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(C8)
		C9 = int32(*(*uint16)(unsafe.Add(a, uint32((nF-nI*nH)&nG<<(uint(dH)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(C9)
		as = j + 78
		goto i
	}
	C2 = fT + 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(C2)
	nv = base.I32_rem_u_s(F, int32(1000000))
	nw = 10000
	nx = base.I32_div_u_s(nv, nw)
	fU = 1
	C3 = int32(*(*uint16)(unsafe.Add(a, uint32(nx<<(uint(fU)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(C3)
	ny = nv - nx*nw
	nz = 65535
	nA = 100
	nB = base.I32_div_u_s(ny&nz, nA)
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(nB<<(uint(fU)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+3)) = uint16(C4)
	C5 = int32(*(*uint16)(unsafe.Add(a, uint32((ny-nB*nA)&nz<<(uint(fU)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+5)) = uint16(C5)
	as = j + 77
	goto i
gy:
	Da = fV | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(Da)
	nJ = base.I32_rem_u_s(F, int32(100000000))
	nK = 1000000
	nL = base.I32_div_u_s(nJ, nK)
	dI = 1
	Db = int32(*(*uint16)(unsafe.Add(a, uint32(nL<<(uint(dI)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(Db)
	nM = nJ - nL*nK
	nN = 10000
	nO = base.I32_div_u_s(nM, nN)
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(nO<<(uint(dI)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+3)) = uint16(Dc)
	nP = nM - nO*nN
	nQ = 65535
	nR = 100
	nS = base.I32_div_u_s(nP&nQ, nR)
	Dd = int32(*(*uint16)(unsafe.Add(a, uint32(nS<<(uint(dI)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+5)) = uint16(Dd)
	De = int32(*(*uint16)(unsafe.Add(a, uint32((nP-nS*nR)&nQ<<(uint(dI)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+7)) = uint16(De)
	as = j + 79
	goto i
bc:
	bw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bx = bw & -4294967296
	if 18446743536838639616 <= uint64(bw) {
		goto gY
	}
	if bx == -541165879296 {
		bB = base.F32_convert_i32_s(base.I32_wrap_i64(bw))
		goto Q
	}
	if uint64(bw) <= 18446743528248705023 {
		bB = base.F32_demote_f64(base.F64_reinterpret_i64(bw))
		goto Q
	}
	if bx == -532575944704 {
		bB = float32(0)
		goto Q
	}
	if bx != -515396075520 {
		goto bf
	}
gZ:
	if base.I32_wrap_i64(bw) != 0 {
		goto g0
	}
	vG = float32(0)
g1:
	bB = vG
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	n9 = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	if n9 != 0 {
		goto g2
	}
	bO = 0
	DB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(DB-16))))
	if DC&8 != 0 {
		aX = bO
		goto y
	}
	vj = *(*int64)(unsafe.Add(a, uint32(ab+16)))
	if vj&-4294967296 == -515396075520 {
		aX = bO
		goto y
	}
	oa = base.I32_wrap_i64(vj)
	if oa == 0 {
		aX = bO
		goto y
	}
	vk = *(*int64)(unsafe.Add(a, uint32(oa+40)))
	if base.B2i32(vk&8 == 0) == 0 {
		goto g3
	}
	if vk&16 == 0 {
		aX = bO
		goto y
	}
	DD = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	if DD != 0 {
		aX = bO
		goto y
	}
	DE = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	if DE != 0 {
		aX = bO
		goto y
	}
	DF = *(*int32)(unsafe.Add(a, uint32(ab+56)))
	if DF != 0 {
		aX = 1
		goto y
	}
	DG = *(*int32)(unsafe.Add(a, uint32(ab - -64)))
	aX = base.B2i32(DG != 0)
y:
	ob = aX
g4:
	if ob != 0 {
		goto ah
	}
	DH = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(DH-16))))
	if DI&8 == 0 {
		goto ah
	}
	oc = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	DJ = *(*int32)(unsafe.Add(a, uint32(oc)))
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	if DL != 25489056 {
		goto ah
	}
	DM = *(*int32)(unsafe.Add(a, uint32(ab+48)))
	if DM == 0 {
		goto ah
	}
	DN = *(*int32)(unsafe.Add(a, uint32(oc+16)))
	DO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(DN)+8))))
	DP = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	DQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	cx = *(*int32)(unsafe.Add(a, uint32(DR)))
	if base.B2i32(uint32(cx) < 25493792)|base.B2i32(25494656 <= uint32(cx)) != 0 {
		goto g5
	}
	od = 25494368
	if uint32(cx) < uint32(od) {
		goto g6
	}
	oe = od
g7:
	if uint32(cx) < 25494080 {
		goto g8
	}
	of = oe
g9:
	fZ = base.I32_div_s(cx-of, int32(24))
	if base.B2i32(14 < uint32(fZ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(fZ)%32))&1 == 0) != 0 {
		goto ha
	}
	DS = *(*int32)(unsafe.Add(a, uint32(fZ<<2)+uint32(_consts[30])))
	og = DS
hb:
	DT = base.I32_div_u_s(DO-DP, og)
	oh = DT
hc:
	if uint32(oh) <= uint32(l+F) {
		goto ah
	}
	DU = *(*int32)(unsafe.Add(a, uint32(o)))
	DV = *(*int32)(unsafe.Add(a, uint32(DU+40)))
	*(*float32)(unsafe.Add(a, uint32(DV+fP))) = bB
ah:
	oi = 1
	oj = F + oi
	if bj != oj {
		fO = fO + 2
		fP = fP + 4
		F = oj
		goto gu
	}
	bP = oi
	goto P
hd:
	m.StepsLeft = b - 1
	Dt = m.T0[n5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, nk, nj, fM)
	a = m.M
	b = m.StepsLeft
	Du = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Dv = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(Du))) = Dv
	Dw = *(*int32)(unsafe.Add(a, uint32(j)+24))
	Dx = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dx
	if Dt != 0 {
		goto bc
	}
	bP = 0
	goto P
gB:
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+12))
	if n5 != 0 {
		goto hd
	}
	goto gC
bg:
	MB = *(*float64)(unsafe.Add(a, uint32(j)+24))
	bB = base.F32_demote_f64(MB)
	goto Q
he:
	m.StepsLeft = b - 1
	DA = Fn1672(m, l0, fM, j+24)
	a = m.M
	b = m.StepsLeft
	if DA == 0 {
		goto be
	}
	goto bg
bf:
	bB = math.Float32frombits(uint32(0x7fc00000))
	goto Q
gY:
	if bx == -532575944704 {
		bB = float32(0)
		goto Q
	}
	if bx == -523986010112 {
		goto bf
	}
	if bx == -515396075520 {
		goto gZ
	}
	if bx != -489626271744 {
		goto he
	}
	fW = base.I32_wrap_i64(bw)
	n6 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if n6&16 == 0 {
		goto hf
	}
	dJ = fW
	cw = n6
hg:
	if cw&2048 != 0 {
		hB = base.F64_convert_i32_u(int32(uint32(cw) >> 16))
		goto bh
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	if cw&64 != 0 {
		goto hh
	}
	fY = Dz
hi:
	n7 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if cw&1024 != 0 {
		goto hj
	}
	m.StepsLeft = b - 1
	MA = Fn1803(m, fY, n7)
	a = m.M
	b = m.StepsLeft
	hB = MA
bh:
	*(*float64)(unsafe.Add(a, uint32(j+24))) = hB
	n8 = 1
hk:
	if n8 != 0 {
		goto bg
	}
	goto be
hf:
	m.StepsLeft = b - 1
	fX = Fn5955(m, fW, l0)
	a = m.M
	b = m.StepsLeft
	if fX != 0 {
		Dy = *(*int32)(unsafe.Add(a, uint32(fX)))
		dJ = fX
		cw = Dy
		goto hg
	}
	n8 = 0
	goto hk
hh:
	fY = dJ + 8
	goto hi
hj:
	m.StepsLeft = b - 1
	Mz = Fn1801(m, fY, n7)
	a = m.M
	b = m.StepsLeft
	hB = Mz
	goto bh
g0:
	vG = float32(1)
	goto g1
g2:
	oh = n9
	goto hc
g3:
	ob = 1
	goto g4
ha:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	og = 1
	goto hb
g6:
	oe = 25494080
	goto g7
g8:
	of = 25493792
	goto g9
R:
	FK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	FL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(FK))) = FL
	gj = bR
	goto aU
bi:
	f5 = k + 16
	oA = 3
	f6 = l0 + 48
	oB = 1
	oC = k + 52
	oD = k + 32
	f7 = dO<<(uint(oB)%32) | oB
	f8 = dO<<(uint(oA)%32) + l<<(uint(oA)%32)
	G = dO
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = dN
	MR = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	Ex = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = k + 24
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Ex
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = MR | -498216206336
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = f6
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = 2
	Ey = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = k + 44
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = Ey
	if 0 <= G {
		goto hm
	}
	v = k + 70
	if uint32(G) <= 999999 {
		goto hn
	}
	if uint32(G) <= 99999999 {
		goto ho
	}
	ge = base.I32_div_u_s(G, int32(100000000))
	if uint32(G) <= 999999999 {
		goto hp
	}
	cB = 1
	EZ = int32(*(*uint16)(unsafe.Add(a, uint32(ge<<(uint(cB)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(EZ)
	pc = G - ge*100000000
	pd = 1000000
	pe = base.I32_div_u_s(pc, pd)
	E0 = int32(*(*uint16)(unsafe.Add(a, uint32(pe<<(uint(cB)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(E0)
	pf = pc - pe*pd
	pg = 10000
	ph = base.I32_div_u_s(pf, pg)
	E1 = int32(*(*uint16)(unsafe.Add(a, uint32(ph<<(uint(cB)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(E1)
	pi = pf - ph*pg
	pj = 65535
	pk = 100
	pl = base.I32_div_u_s(pi&pj, pk)
	E2 = int32(*(*uint16)(unsafe.Add(a, uint32(pl<<(uint(cB)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(E2)
	E3 = int32(*(*uint16)(unsafe.Add(a, uint32((pi-pl*pk)&pj<<(uint(cB)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(E3)
	au = k + 80
j:
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = 0
	m.StepsLeft = b - 1
	pm = Fn6707(m, l0, v, au-v, k+56)
	a = m.M
	b = m.StepsLeft
	if pm == 0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = pm
hr:
	E4 = *(*int32)(unsafe.Add(a, uint32(c)))
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	pn = *(*int32)(unsafe.Add(a, uint32(E7)+20))
	if pn != 0 {
		goto hs
	}
ht:
	m.StepsLeft = b - 1
	E8 = Fn6978(m, l0, c, oD, oC, f5)
	a = m.M
	b = m.StepsLeft
	E9 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fa = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(E9))) = Fa
	Fb = *(*int32)(unsafe.Add(a, uint32(k)+24))
	Fc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(Fb))) = Fc
	if E8 != 0 {
		goto bj
	}
	bR = 0
	goto R
da:
	D5 = *(*int32)(unsafe.Add(a, uint32(c)))
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(D6)+4)))
	if D7&16 == 0 {
		goto aE
	}
	ol = *(*int32)(unsafe.Add(a, uint32(T+24)))
	if ol != 0 {
		bm = ol
		goto ai
	}
	at = 0
	D8 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(D8-16))))
	if D9&8 != 0 {
		aY = at
		goto z
	}
	vl = *(*int64)(unsafe.Add(a, uint32(T+16)))
	if vl&-4294967296 == -515396075520 {
		aY = at
		goto z
	}
	om = base.I32_wrap_i64(vl)
	if om == 0 {
		aY = at
		goto z
	}
	vm = *(*int64)(unsafe.Add(a, uint32(om+40)))
	if base.B2i32(vm&8 == 0) == 0 {
		goto hu
	}
	if vm&16 == 0 {
		aY = at
		goto z
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(T+24)))
	if Ea != 0 {
		aY = at
		goto z
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(T+32)))
	if Eb != 0 {
		aY = at
		goto z
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(T+56)))
	if Ec != 0 {
		aY = 1
		goto z
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(T - -64)))
	aY = base.B2i32(Ed != 0)
z:
	on = aY
hv:
	if on != 0 {
		bm = at
		goto ai
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(Ee-16))))
	if Ef&8 == 0 {
		bm = at
		goto ai
	}
	oo = *(*int32)(unsafe.Add(a, uint32(T+16)))
	Eg = *(*int32)(unsafe.Add(a, uint32(oo)))
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	if Ei != 25489056 {
		bm = at
		goto ai
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(T+48)))
	if Ej == 0 {
		bm = at
		goto ai
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(oo+16)))
	El = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ek)+8))))
	Em = *(*int32)(unsafe.Add(a, uint32(T+32)))
	En = *(*int32)(unsafe.Add(a, uint32(T)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	cy = *(*int32)(unsafe.Add(a, uint32(Eo)))
	if base.B2i32(uint32(cy) < 25493792)|base.B2i32(25494656 <= uint32(cy)) != 0 {
		goto hw
	}
	op = 25494368
	if uint32(cy) < uint32(op) {
		goto hx
	}
	oq = op
hy:
	if uint32(cy) < 25494080 {
		goto hz
	}
	or = oq
hA:
	f1 = base.I32_div_s(cy-or, int32(24))
	if base.B2i32(14 < uint32(f1))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(f1)%32))&1 == 0) != 0 {
		goto hB
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(f1<<2)+uint32(_consts[30])))
	os = Ep
hC:
	Eq = base.I32_div_u_s(El-Em, os)
	bm = Eq
ai:
	if base.B2i32(uint32(bm) < uint32(l))|base.B2i32(uint32(bm-l) < uint32(bl)) != 0 {
		goto aE
	}
	Er = *(*int32)(unsafe.Add(a, uint32(c)))
	ot = *(*int32)(unsafe.Add(a, uint32(Er)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ot-12)))
	if f2 == 0 {
		goto aE
	}
	if uint32(bl) < uint32(f2) {
		goto hD
	}
	f3 = f2
hE:
	Es = *(*int32)(unsafe.Add(a, uint32(o)))
	Et = *(*int32)(unsafe.Add(a, uint32(Es+40)))
	ou = Et + l<<3
	cz = ou
	f4 = ot
	dK = ok
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(f4)))
	b5 = b4 & -4294967296
	if 18446743536838639616 <= uint64(b4) {
		goto hG
	}
	if b5 == -541165879296 {
		goto hH
	}
	if 18446743528248705024 <= uint64(b4) {
		dL = cz
		goto bk
	}
	cA = cz
	c3 = base.F64_reinterpret_i64(b4)
aw:
	*(*float64)(unsafe.Add(a, uint32(cA))) = c3
	ov = 8
	ow = dK + 1
	if f3 != ow {
		cz = cz + ov
		f4 = f4 + ov
		dK = ow
		goto hF
	}
	dM = f3
hI:
	ox = 1
	if dM == bl {
		gj = ox
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -523986010112
	oy = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = oy
	Eu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + 8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Eu
	if uint32(bl) <= uint32(dM) {
		bR = ox
		goto R
	}
	dN = oy
	dO = dM
	goto bi
aE:
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -523986010112
	oz = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = oz
	Ev = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + 8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Ev
	dN = oz
	dO = ok
	goto bi
hu:
	on = 1
	goto hv
hB:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	os = 1
	goto hC
hx:
	oq = 25494080
	goto hy
hz:
	or = 25493792
	goto hA
hD:
	f3 = bl
	goto hE
bk:
	if b5 == -532575944704 {
		cA = dL
		c3 = float64(0)
		goto aw
	}
	if base.I32_wrap_i64(b4) != 0 {
		goto hJ
	}
	uL = float64(0)
hK:
	if b5 == -515396075520 {
		cA = dL
		c3 = uL
		goto aw
	}
	cA = dL
	c3 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aw
hG:
	if base.B2i32(base.B2i32(b5 == -532575944704)|base.B2i32(b5 == -515396075520) == 0)&base.B2i32(b5 != -523986010112) != 0 {
		dM = dK
		goto hI
	}
	dL = ou + dK<<3
	goto bk
hH:
	cA = cz
	c3 = base.F64_convert_i32_s(base.I32_wrap_i64(b4))
	goto aw
hJ:
	uL = float64(1)
	goto hK
bl:
	bR = 0
	goto R
hq:
	FG = *(*int32)(unsafe.Add(a, uint32(k)+44))
	FH = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(FG))) = FH
	FI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	FJ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(FI))) = FJ
	bR = 0
	goto R
hm:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = f7
	goto hr
hn:
	if uint32(G) <= 9999 {
		goto hL
	}
	ga = base.I32_div_u_s(G, int32(10000))
	if uint32(G) <= 99999 {
		goto hM
	}
	gb = 1
	EJ = int32(*(*uint16)(unsafe.Add(a, uint32(ga<<(uint(gb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(EJ)
	oK = G - ga*10000
	oL = 65535
	oM = 100
	oN = base.I32_div_u_s(oK&oL, oM)
	EK = int32(*(*uint16)(unsafe.Add(a, uint32(oN<<(uint(gb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(EK)
	EL = int32(*(*uint16)(unsafe.Add(a, uint32((oK-oN*oM)&oL<<(uint(gb)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(EL)
	au = k + 76
	goto j
hL:
	if uint32(G) <= 99 {
		goto hN
	}
	oE = G & 65535
	f9 = base.I32_div_u_s(oE, int32(100))
	if uint32(G) <= 999 {
		goto hO
	}
	oF = 1
	EE = int32(*(*uint16)(unsafe.Add(a, uint32(f9<<(uint(oF)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(EE)
	EF = int32(*(*uint16)(unsafe.Add(a, uint32((G-f9*100)&65535<<(uint(oF)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(EF)
	au = k + 74
	goto j
hN:
	if !(uint32(G) <= 9) {
		EA = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(EA)
		au = k + 72
		goto j
	}
	Ez = G | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Ez)
	au = k + 71
	goto j
hO:
	EB = f9 | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(EB)
	EC = base.I32_rem_u_s(oE, int32(100))
	ED = int32(*(*uint16)(unsafe.Add(a, uint32(EC<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+1)) = uint16(ED)
	au = k + 73
	goto j
hM:
	EG = ga | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(EG)
	oG = base.I32_rem_u_s(G, int32(10000))
	oH = 100
	oI = base.I32_div_u_s(oG, oH)
	oJ = 1
	EH = int32(*(*uint16)(unsafe.Add(a, uint32(oI<<(uint(oJ)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+1)) = uint16(EH)
	EI = int32(*(*uint16)(unsafe.Add(a, uint32((oG-oI*oH)&65535<<(uint(oJ)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+3)) = uint16(EI)
	au = k + 75
	goto j
ho:
	gc = base.I32_div_u_s(G, int32(1000000))
	if !(uint32(G) <= 9999999) {
		dP = 1
		EQ = int32(*(*uint16)(unsafe.Add(a, uint32(gc<<(uint(dP)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(EQ)
		oV = G - gc*1000000
		oW = 10000
		oX = base.I32_div_u_s(oV, oW)
		ER = int32(*(*uint16)(unsafe.Add(a, uint32(oX<<(uint(dP)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(ER)
		oY = oV - oX*oW
		oZ = 65535
		o0 = 100
		o1 = base.I32_div_u_s(oY&oZ, o0)
		ES = int32(*(*uint16)(unsafe.Add(a, uint32(o1<<(uint(dP)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(ES)
		ET = int32(*(*uint16)(unsafe.Add(a, uint32((oY-o1*o0)&oZ<<(uint(dP)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(ET)
		au = k + 78
		goto j
	}
	EM = gc + 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(EM)
	oO = base.I32_rem_u_s(G, int32(1000000))
	oP = 10000
	oQ = base.I32_div_u_s(oO, oP)
	gd = 1
	EN = int32(*(*uint16)(unsafe.Add(a, uint32(oQ<<(uint(gd)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+1)) = uint16(EN)
	oR = oO - oQ*oP
	oS = 65535
	oT = 100
	oU = base.I32_div_u_s(oR&oS, oT)
	EO = int32(*(*uint16)(unsafe.Add(a, uint32(oU<<(uint(gd)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+3)) = uint16(EO)
	EP = int32(*(*uint16)(unsafe.Add(a, uint32((oR-oU*oT)&oS<<(uint(gd)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+5)) = uint16(EP)
	au = k + 77
	goto j
hp:
	EU = ge | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(EU)
	o2 = base.I32_rem_u_s(G, int32(100000000))
	o3 = 1000000
	o4 = base.I32_div_u_s(o2, o3)
	dQ = 1
	EV = int32(*(*uint16)(unsafe.Add(a, uint32(o4<<(uint(dQ)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+1)) = uint16(EV)
	o5 = o2 - o4*o3
	o6 = 10000
	o7 = base.I32_div_u_s(o5, o6)
	EW = int32(*(*uint16)(unsafe.Add(a, uint32(o7<<(uint(dQ)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+3)) = uint16(EW)
	o8 = o5 - o7*o6
	o9 = 65535
	pa = 100
	pb = base.I32_div_u_s(o8&o9, pa)
	EX = int32(*(*uint16)(unsafe.Add(a, uint32(pb<<(uint(dQ)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+5)) = uint16(EX)
	EY = int32(*(*uint16)(unsafe.Add(a, uint32((o8-pb*pa)&o9<<(uint(dQ)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+7)) = uint16(EY)
	au = k + 79
	goto j
bj:
	by = *(*int64)(unsafe.Add(a, uint32(k)+16))
	bz = by & -4294967296
	if 18446743536838639616 <= uint64(by) {
		goto hP
	}
	if bz == -541165879296 {
		bv = base.F64_convert_i32_s(base.I32_wrap_i64(by))
		goto S
	}
	if uint64(by) < 18446743528248705024 {
		bv = base.F64_reinterpret_i64(by)
		goto S
	}
	if bz == -532575944704 {
		bv = float64(0)
		goto S
	}
	if bz != -515396075520 {
		goto bm
	}
hQ:
	if base.I32_wrap_i64(by) != 0 {
		goto hR
	}
	uM = float64(0)
hS:
	bv = uM
S:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ps = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	if ps != 0 {
		goto hT
	}
	bQ = 0
	Fl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(Fl-16))))
	if Fm&8 != 0 {
		aZ = bQ
		goto A
	}
	vn = *(*int64)(unsafe.Add(a, uint32(ac+16)))
	if vn&-4294967296 == -515396075520 {
		aZ = bQ
		goto A
	}
	pt = base.I32_wrap_i64(vn)
	if pt == 0 {
		aZ = bQ
		goto A
	}
	vo = *(*int64)(unsafe.Add(a, uint32(pt+40)))
	if base.B2i32(vo&8 == 0) == 0 {
		goto hU
	}
	if vo&16 == 0 {
		aZ = bQ
		goto A
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	if Fn != 0 {
		aZ = bQ
		goto A
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	if Fo != 0 {
		aZ = bQ
		goto A
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	if Fp != 0 {
		aZ = 1
		goto A
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(ac - -64)))
	aZ = base.B2i32(Fq != 0)
A:
	pu = aZ
hV:
	if pu != 0 {
		goto aj
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(Fr-16))))
	if Fs&8 == 0 {
		goto aj
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	Ft = *(*int32)(unsafe.Add(a, uint32(pv)))
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)))
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	if Fv != 25489056 {
		goto aj
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(ac+48)))
	if Fw == 0 {
		goto aj
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(pv+16)))
	Fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Fx)+8))))
	Fz = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	FA = *(*int32)(unsafe.Add(a, uint32(ac)))
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	cD = *(*int32)(unsafe.Add(a, uint32(FB)))
	if base.B2i32(uint32(cD) < 25493792)|base.B2i32(25494656 <= uint32(cD)) != 0 {
		goto hW
	}
	pw = 25494368
	if uint32(cD) < uint32(pw) {
		goto hX
	}
	px = pw
hY:
	if uint32(cD) < 25494080 {
		goto hZ
	}
	py = px
h0:
	gi = base.I32_div_s(cD-py, int32(24))
	if base.B2i32(14 < uint32(gi))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(gi)%32))&1 == 0) != 0 {
		goto h1
	}
	FC = *(*int32)(unsafe.Add(a, uint32(gi<<2)+uint32(_consts[30])))
	pz = FC
h2:
	FD = base.I32_div_u_s(Fy-Fz, pz)
	pA = FD
h3:
	if uint32(pA) <= uint32(l+G) {
		goto aj
	}
	FE = *(*int32)(unsafe.Add(a, uint32(o)))
	FF = *(*int32)(unsafe.Add(a, uint32(FE+40)))
	*(*float64)(unsafe.Add(a, uint32(FF+f8))) = bv
aj:
	pB = 1
	pC = G + pB
	if bl != pC {
		f7 = f7 + 2
		f8 = f8 + 8
		G = pC
		goto hl
	}
	bR = pB
	goto R
h4:
	m.StepsLeft = b - 1
	Fd = m.T0[po].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, oD, oC, f5)
	a = m.M
	b = m.StepsLeft
	Fe = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Ff = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(Fe))) = Ff
	Fg = *(*int32)(unsafe.Add(a, uint32(k)+24))
	Fh = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(Fg))) = Fh
	if Fd != 0 {
		goto bj
	}
	bR = 0
	goto R
hs:
	po = *(*int32)(unsafe.Add(a, uint32(pn)+12))
	if po != 0 {
		goto h4
	}
	goto ht
bn:
	ME = *(*float64)(unsafe.Add(a, uint32(k)+24))
	bv = ME
	goto S
h5:
	m.StepsLeft = b - 1
	Fk = Fn1672(m, l0, f5, k+24)
	a = m.M
	b = m.StepsLeft
	if Fk == 0 {
		goto bl
	}
	goto bn
bm:
	bv = math.Float64frombits(uint64(0x7ff8000000000000))
	goto S
hP:
	if bz == -532575944704 {
		bv = float64(0)
		goto S
	}
	if bz == -523986010112 {
		goto bm
	}
	if bz == -515396075520 {
		goto hQ
	}
	if bz != -489626271744 {
		goto h5
	}
	gf = base.I32_wrap_i64(by)
	pp = *(*int32)(unsafe.Add(a, uint32(gf)))
	if pp&16 == 0 {
		goto h6
	}
	dR = gf
	cC = pp
h7:
	if cC&2048 != 0 {
		hC = base.F64_convert_i32_u(int32(uint32(cC) >> 16))
		goto bo
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if cC&64 != 0 {
		goto h8
	}
	gh = Fj
h9:
	pq = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if cC&1024 != 0 {
		goto ia
	}
	m.StepsLeft = b - 1
	MD = Fn1803(m, gh, pq)
	a = m.M
	b = m.StepsLeft
	hC = MD
bo:
	*(*float64)(unsafe.Add(a, uint32(k+24))) = hC
	pr = 1
ib:
	if pr != 0 {
		goto bn
	}
	goto bl
h6:
	m.StepsLeft = b - 1
	gg = Fn5955(m, gf, l0)
	a = m.M
	b = m.StepsLeft
	if gg != 0 {
		Fi = *(*int32)(unsafe.Add(a, uint32(gg)))
		dR = gg
		cC = Fi
		goto h7
	}
	pr = 0
	goto ib
h8:
	gh = dR + 8
	goto h9
ia:
	m.StepsLeft = b - 1
	MC = Fn1801(m, gh, pq)
	a = m.M
	b = m.StepsLeft
	hC = MC
	goto bo
hR:
	uM = float64(1)
	goto hS
hT:
	pA = ps
	goto h3
hU:
	pu = 1
	goto hV
h1:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	pz = 1
	goto h2
hX:
	px = 25494080
	goto hY
hZ:
	py = 25493792
	goto h0
T:
	Hv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Hw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(Hv))) = Hw
	gE = bT
	goto aT
bp:
	gr = l0 + 48
	pT = 1
	pU = g + 52
	pV = g + 32
	B = gq
	gs = gq<<(uint(pT)%32) | pT
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dV
	MS = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	Gh = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = g + 24
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Gh
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = MS | -498216206336
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = gr
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 2
	Gi = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = g + 44
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Gi
	if 0 <= B {
		goto id
	}
	w = g + 70
	if uint32(B) <= 999999 {
		goto ie
	}
	if uint32(B) <= 99999999 {
		goto ig
	}
	gy = base.I32_div_u_s(B, int32(100000000))
	if uint32(B) <= 999999999 {
		goto ih
	}
	cF = 1
	GJ = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<(uint(cF)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(GJ)
	qu = B - gy*100000000
	qv = 1000000
	qw = base.I32_div_u_s(qu, qv)
	GK = int32(*(*uint16)(unsafe.Add(a, uint32(qw<<(uint(cF)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(GK)
	qx = qu - qw*qv
	qy = 10000
	qz = base.I32_div_u_s(qx, qy)
	GL = int32(*(*uint16)(unsafe.Add(a, uint32(qz<<(uint(cF)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(GL)
	qA = qx - qz*qy
	qB = 65535
	qC = 100
	qD = base.I32_div_u_s(qA&qB, qC)
	GM = int32(*(*uint16)(unsafe.Add(a, uint32(qD<<(uint(cF)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(GM)
	GN = int32(*(*uint16)(unsafe.Add(a, uint32((qA-qD*qC)&qB<<(uint(cF)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(GN)
	aw = g + 80
k:
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 0
	m.StepsLeft = b - 1
	qE = Fn6707(m, l0, w, aw-w, g+56)
	a = m.M
	b = m.StepsLeft
	if qE == 0 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = qE
ij:
	GO = *(*int32)(unsafe.Add(a, uint32(c)))
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)))
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	qF = *(*int32)(unsafe.Add(a, uint32(GR)+20))
	if qF != 0 {
		goto ik
	}
il:
	m.StepsLeft = b - 1
	GS = Fn6978(m, l0, c, pV, pU, dW)
	a = m.M
	b = m.StepsLeft
	GT = *(*int32)(unsafe.Add(a, uint32(g)+44))
	GU = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(GT))) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	GW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(GV))) = GW
	if GS != 0 {
		goto bq
	}
	bT = 0
	goto T
aF:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -523986010112
	pS = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = pS
	Gg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Gg
	gq = 0
	dV = pS
	dW = g + 16
	goto bp
c9:
	FP = *(*int32)(unsafe.Add(a, uint32(c)))
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(FQ)+4)))
	if FR&16 == 0 {
		goto aF
	}
	pD = *(*int32)(unsafe.Add(a, uint32(U+24)))
	if pD != 0 {
		bo = pD
		goto ak
	}
	av = 0
	FS = *(*int32)(unsafe.Add(a, uint32(U)+12))
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(FS-16))))
	if FT&8 != 0 {
		a0 = av
		goto B
	}
	vp = *(*int64)(unsafe.Add(a, uint32(U+16)))
	if vp&-4294967296 == -515396075520 {
		a0 = av
		goto B
	}
	pE = base.I32_wrap_i64(vp)
	if pE == 0 {
		a0 = av
		goto B
	}
	vq = *(*int64)(unsafe.Add(a, uint32(pE+40)))
	if base.B2i32(vq&8 == 0) == 0 {
		goto im
	}
	if vq&16 == 0 {
		a0 = av
		goto B
	}
	FU = *(*int32)(unsafe.Add(a, uint32(U+24)))
	if FU != 0 {
		a0 = av
		goto B
	}
	FV = *(*int32)(unsafe.Add(a, uint32(U+32)))
	if FV != 0 {
		a0 = av
		goto B
	}
	FW = *(*int32)(unsafe.Add(a, uint32(U+56)))
	if FW != 0 {
		a0 = 1
		goto B
	}
	FX = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	a0 = base.B2i32(FX != 0)
B:
	pF = a0
in:
	if pF != 0 {
		bo = av
		goto ak
	}
	FY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(FY-16))))
	if FZ&8 == 0 {
		bo = av
		goto ak
	}
	pG = *(*int32)(unsafe.Add(a, uint32(U+16)))
	F0 = *(*int32)(unsafe.Add(a, uint32(pG)))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)))
	if F2 != 25489056 {
		bo = av
		goto ak
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(U+48)))
	if F3 == 0 {
		bo = av
		goto ak
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(pG+16)))
	F5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F4)+8))))
	F6 = *(*int32)(unsafe.Add(a, uint32(U+32)))
	F7 = *(*int32)(unsafe.Add(a, uint32(U)))
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	cE = *(*int32)(unsafe.Add(a, uint32(F8)))
	if base.B2i32(uint32(cE) < 25493792)|base.B2i32(25494656 <= uint32(cE)) != 0 {
		goto io
	}
	pH = 25494368
	if uint32(cE) < uint32(pH) {
		goto ip
	}
	pI = pH
iq:
	if uint32(cE) < 25494080 {
		goto ir
	}
	pJ = pI
is:
	gk = base.I32_div_s(cE-pJ, int32(24))
	if base.B2i32(14 < uint32(gk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(gk)%32))&1 == 0) != 0 {
		goto it
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(gk<<2)+uint32(_consts[30])))
	pK = F9
iu:
	Ga = base.I32_div_u_s(F5-F6, pK)
	bo = Ga
ak:
	if base.B2i32(uint32(bo) < uint32(l))|base.B2i32(uint32(bo-l) < uint32(bn)) != 0 {
		goto aF
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(c)))
	pL = *(*int32)(unsafe.Add(a, uint32(Gb)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(pL-12)))
	if gl == 0 {
		goto aF
	}
	if uint32(bn) < uint32(gl) {
		goto iv
	}
	gm = gl
iw:
	Gc = *(*int32)(unsafe.Add(a, uint32(o)))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc+40)))
	dS = 0
	gn = pL
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(gn)))
	eq = b6 & -4294967296
	if 18446743536838639616 <= uint64(b6) {
		goto iy
	}
	if eq == -541165879296 {
		goto iz
	}
	pP = 0
	if 18446743528248705023 < uint64(b6) {
		a1 = pP
		goto C
	}
	ej = base.F64_reinterpret_i64(b6)
	if base.F64_gt(ej, float64(0)) == 0 {
		a1 = pP
		goto C
	}
	if base.F64_ge(ej, float64(255)) != 0 {
		a1 = 255
		goto C
	}
	dT = base.I32_trunc_sat_f64_u(ej)
	uN = base.F64_sub(ej, base.F64_convert_i32_u(dT))
	if base.F64_eq(uN, float64(0.5)) != 0 {
		goto iA
	}
	a1 = base.F64_gt(uN, float64(0.5)) + dT
C:
	*(*uint8)(unsafe.Add(a, uint32(dS+(Gd+l)))) = uint8(a1)
	pQ = dS + 1
	if gm != pQ {
		dS = pQ
		gn = gn + 8
		goto ix
	}
	dU = gm
iB:
	if dU == bn {
		gE = 1
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -523986010112
	pR = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = pR
	Ge = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Ge
	if uint32(bn) <= uint32(dU) {
		goto iC
	}
	gq = dU
	dV = pR
	dW = g + 16
	goto bp
im:
	pF = 1
	goto in
it:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
io:
	pK = 1
	goto iu
ip:
	pI = 25494080
	goto iq
ir:
	pJ = 25493792
	goto is
iv:
	gm = bn
	goto iw
iy:
	if base.B2i32(eq == -532575944704)|base.B2i32(eq == -523986010112) != 0 {
		a1 = 0
		goto C
	}
	if eq != -515396075520 {
		dU = dS
		goto iB
	}
	a1 = base.B2i32(base.I32_wrap_i64(b6) != 0)
	goto C
iz:
	pM = base.I32_wrap_i64(b6)
	pN = 0
	if pN < pM {
		goto iD
	}
	gp = pN
iE:
	if 255 <= gp {
		goto iF
	}
	pO = gp
iG:
	a1 = pO
	goto C
iD:
	gp = pM
	goto iE
iF:
	pO = 255
	goto iG
iA:
	a1 = dT&1 + dT
	goto C
iC:
	bT = 1
	goto T
br:
	bT = 0
	goto T
ii:
	Hr = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Hs = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(Hr))) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Hu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(Ht))) = Hu
	bT = 0
	goto T
id:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gs
	goto ij
ie:
	if uint32(B) <= 9999 {
		goto iH
	}
	gu = base.I32_div_u_s(B, int32(10000))
	if uint32(B) <= 99999 {
		goto iI
	}
	gv = 1
	Gt = int32(*(*uint16)(unsafe.Add(a, uint32(gu<<(uint(gv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(Gt)
	p2 = B - gu*10000
	p3 = 65535
	p4 = 100
	p5 = base.I32_div_u_s(p2&p3, p4)
	Gu = int32(*(*uint16)(unsafe.Add(a, uint32(p5<<(uint(gv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(Gu)
	Gv = int32(*(*uint16)(unsafe.Add(a, uint32((p2-p5*p4)&p3<<(uint(gv)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(Gv)
	aw = g + 76
	goto k
iH:
	if uint32(B) <= 99 {
		goto iJ
	}
	pW = B & 65535
	gt = base.I32_div_u_s(pW, int32(100))
	if uint32(B) <= 999 {
		goto iK
	}
	pX = 1
	Go = int32(*(*uint16)(unsafe.Add(a, uint32(gt<<(uint(pX)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(Go)
	Gp = int32(*(*uint16)(unsafe.Add(a, uint32((B-gt*100)&65535<<(uint(pX)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(Gp)
	aw = g + 74
	goto k
iJ:
	if !(uint32(B) <= 9) {
		Gk = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(Gk)
		aw = g + 72
		goto k
	}
	Gj = B | 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Gj)
	aw = g + 71
	goto k
iK:
	Gl = gt | 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Gl)
	Gm = base.I32_rem_u_s(pW, int32(100))
	Gn = int32(*(*uint16)(unsafe.Add(a, uint32(Gm<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+1)) = uint16(Gn)
	aw = g + 73
	goto k
iI:
	Gq = gu | 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Gq)
	pY = base.I32_rem_u_s(B, int32(10000))
	pZ = 100
	p0 = base.I32_div_u_s(pY, pZ)
	p1 = 1
	Gr = int32(*(*uint16)(unsafe.Add(a, uint32(p0<<(uint(p1)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+1)) = uint16(Gr)
	Gs = int32(*(*uint16)(unsafe.Add(a, uint32((pY-p0*pZ)&65535<<(uint(p1)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+3)) = uint16(Gs)
	aw = g + 75
	goto k
ig:
	gw = base.I32_div_u_s(B, int32(1000000))
	if !(uint32(B) <= 9999999) {
		dX = 1
		GA = int32(*(*uint16)(unsafe.Add(a, uint32(gw<<(uint(dX)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(GA)
		qd = B - gw*1000000
		qe = 10000
		qf = base.I32_div_u_s(qd, qe)
		GB = int32(*(*uint16)(unsafe.Add(a, uint32(qf<<(uint(dX)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(GB)
		qg = qd - qf*qe
		qh = 65535
		qi = 100
		qj = base.I32_div_u_s(qg&qh, qi)
		GC = int32(*(*uint16)(unsafe.Add(a, uint32(qj<<(uint(dX)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(GC)
		GD = int32(*(*uint16)(unsafe.Add(a, uint32((qg-qj*qi)&qh<<(uint(dX)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(GD)
		aw = g + 78
		goto k
	}
	Gw = gw + 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Gw)
	p6 = base.I32_rem_u_s(B, int32(1000000))
	p7 = 10000
	p8 = base.I32_div_u_s(p6, p7)
	gx = 1
	Gx = int32(*(*uint16)(unsafe.Add(a, uint32(p8<<(uint(gx)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+1)) = uint16(Gx)
	p9 = p6 - p8*p7
	qa = 65535
	qb = 100
	qc = base.I32_div_u_s(p9&qa, qb)
	Gy = int32(*(*uint16)(unsafe.Add(a, uint32(qc<<(uint(gx)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+3)) = uint16(Gy)
	Gz = int32(*(*uint16)(unsafe.Add(a, uint32((p9-qc*qb)&qa<<(uint(gx)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+5)) = uint16(Gz)
	aw = g + 77
	goto k
ih:
	GE = gy | 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(GE)
	qk = base.I32_rem_u_s(B, int32(100000000))
	ql = 1000000
	qm = base.I32_div_u_s(qk, ql)
	dY = 1
	GF = int32(*(*uint16)(unsafe.Add(a, uint32(qm<<(uint(dY)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+1)) = uint16(GF)
	qn = qk - qm*ql
	qo = 10000
	qp = base.I32_div_u_s(qn, qo)
	GG = int32(*(*uint16)(unsafe.Add(a, uint32(qp<<(uint(dY)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+3)) = uint16(GG)
	qq = qn - qp*qo
	qr = 65535
	qs = 100
	qt = base.I32_div_u_s(qq&qr, qs)
	GH = int32(*(*uint16)(unsafe.Add(a, uint32(qt<<(uint(dY)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+5)) = uint16(GH)
	GI = int32(*(*uint16)(unsafe.Add(a, uint32((qq-qt*qs)&qr<<(uint(dY)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+7)) = uint16(GI)
	aw = g + 79
	goto k
bq:
	bA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	c8 = bA & -4294967296
	if 18446743536838639616 <= uint64(bA) {
		goto iL
	}
	if c8 == -541165879296 {
		goto iM
	}
	qK = 0
	if 18446743528248705023 < uint64(bA) {
		aG = qK
		goto o
	}
	ek = base.F64_reinterpret_i64(bA)
	if base.F64_gt(ek, float64(0)) == 0 {
		aG = qK
		goto o
	}
	if base.F64_ge(ek, float64(255)) != 0 {
		aG = 255
		goto o
	}
	dZ = base.I32_trunc_sat_f64_u(ek)
	uO = base.F64_sub(ek, base.F64_convert_i32_u(dZ))
	if base.F64_eq(uO, float64(0.5)) != 0 {
		goto iN
	}
	aG = base.F64_gt(uO, float64(0.5)) + dZ
o:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	qO = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	if qO != 0 {
		goto iO
	}
	bS = 0
	G6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(G6-16))))
	if G7&8 != 0 {
		a2 = bS
		goto D
	}
	vr = *(*int64)(unsafe.Add(a, uint32(ad+16)))
	if vr&-4294967296 == -515396075520 {
		a2 = bS
		goto D
	}
	qP = base.I32_wrap_i64(vr)
	if qP == 0 {
		a2 = bS
		goto D
	}
	vs = *(*int64)(unsafe.Add(a, uint32(qP+40)))
	if base.B2i32(vs&8 == 0) == 0 {
		goto iP
	}
	if vs&16 == 0 {
		a2 = bS
		goto D
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	if G8 != 0 {
		a2 = bS
		goto D
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	if G9 != 0 {
		a2 = bS
		goto D
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(ad+56)))
	if Ha != 0 {
		a2 = 1
		goto D
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(ad - -64)))
	a2 = base.B2i32(Hb != 0)
D:
	qQ = a2
iQ:
	if qQ != 0 {
		goto al
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(Hc-16))))
	if Hd&8 == 0 {
		goto al
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	He = *(*int32)(unsafe.Add(a, uint32(qR)))
	Hf = *(*int32)(unsafe.Add(a, uint32(He)))
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)))
	if Hg != 25489056 {
		goto al
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	if Hh == 0 {
		goto al
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(qR+16)))
	Hj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Hi)+8))))
	Hk = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	Hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	cH = *(*int32)(unsafe.Add(a, uint32(Hm)))
	if base.B2i32(uint32(cH) < 25493792)|base.B2i32(25494656 <= uint32(cH)) != 0 {
		goto iR
	}
	qS = 25494368
	if uint32(cH) < uint32(qS) {
		goto iS
	}
	qT = qS
iT:
	if uint32(cH) < 25494080 {
		goto iU
	}
	qU = qT
iV:
	gD = base.I32_div_s(cH-qU, int32(24))
	if base.B2i32(14 < uint32(gD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(gD)%32))&1 == 0) != 0 {
		goto iW
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(gD<<2)+uint32(_consts[30])))
	qV = Hn
iX:
	Ho = base.I32_div_u_s(Hj-Hk, qV)
	qW = Ho
iY:
	if uint32(qW) <= uint32(B+l) {
		goto al
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(o)))
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp+40)))
	*(*uint8)(unsafe.Add(a, uint32(Hq+l+B))) = uint8(aG)
al:
	qX = 1
	qY = B + qX
	if bn != qY {
		B = qY
		gs = gs + 2
		goto ic
	}
	bT = qX
	goto T
iZ:
	m.StepsLeft = b - 1
	GX = m.T0[qG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, pV, pU, dW)
	a = m.M
	b = m.StepsLeft
	GY = *(*int32)(unsafe.Add(a, uint32(g)+44))
	GZ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(GY))) = GZ
	G1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	G2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(G1))) = G2
	if GX != 0 {
		goto bq
	}
	bT = 0
	goto T
ik:
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+12))
	if qG != 0 {
		goto iZ
	}
	goto il
i0:
	if c8 == -489626271744 {
		goto i1
	}
	m.StepsLeft = b - 1
	G5 = Fn1672(m, l0, dW, g+24)
	a = m.M
	b = m.StepsLeft
	if G5 == 0 {
		goto br
	}
i2:
	el = *(*float64)(unsafe.Add(a, uint32(g)+24))
	if base.F64_gt(el, float64(0)) == 0 {
		goto i3
	}
	if base.F64_ge(el, float64(255)) != 0 {
		goto i4
	}
	d1 = base.I32_trunc_sat_f64_u(el)
	uP = base.F64_sub(el, base.F64_convert_i32_u(d1))
	if base.F64_eq(uP, float64(0.5)) != 0 {
		goto i5
	}
	d2 = base.F64_gt(uP, float64(0.5)) + d1
aG:
	aG = d2
	goto o
iL:
	if base.B2i32(c8 == -532575944704)|base.B2i32(c8 == -523986010112) != 0 {
		aG = 0
		goto o
	}
	if c8 != -515396075520 {
		goto i0
	}
	aG = base.B2i32(base.I32_wrap_i64(bA) != 0)
	goto o
iM:
	qH = base.I32_wrap_i64(bA)
	qI = 0
	if qI < qH {
		goto i6
	}
	gz = qI
i7:
	if 255 <= gz {
		goto i8
	}
	qJ = gz
i9:
	aG = qJ
	goto o
i6:
	gz = qH
	goto i7
i8:
	qJ = 255
	goto i9
iN:
	aG = dZ&1 + dZ
	goto o
i1:
	gA = base.I32_wrap_i64(bA)
	qL = *(*int32)(unsafe.Add(a, uint32(gA)))
	if qL&16 == 0 {
		goto ja
	}
	d0 = gA
	cG = qL
jb:
	if cG&2048 != 0 {
		hD = base.F64_convert_i32_u(int32(uint32(cG) >> 16))
		goto bs
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if cG&64 != 0 {
		goto jc
	}
	gC = G4
jd:
	qM = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if cG&1024 != 0 {
		goto je
	}
	m.StepsLeft = b - 1
	MG = Fn1803(m, gC, qM)
	a = m.M
	b = m.StepsLeft
	hD = MG
bs:
	*(*float64)(unsafe.Add(a, uint32(g+24))) = hD
	qN = 1
jf:
	if qN != 0 {
		goto i2
	}
	goto br
ja:
	m.StepsLeft = b - 1
	gB = Fn5955(m, gA, l0)
	a = m.M
	b = m.StepsLeft
	if gB != 0 {
		G3 = *(*int32)(unsafe.Add(a, uint32(gB)))
		d0 = gB
		cG = G3
		goto jb
	}
	qN = 0
	goto jf
jc:
	gC = d0 + 8
	goto jd
je:
	m.StepsLeft = b - 1
	MF = Fn1801(m, gC, qM)
	a = m.M
	b = m.StepsLeft
	hD = MF
	goto bs
i3:
	d2 = 0
	goto aG
i4:
	d2 = 255
	goto aG
i5:
	d2 = d1&1 + d1
	goto aG
iO:
	qW = qO
	goto iY
iP:
	qQ = 1
	goto iQ
iW:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
iR:
	qV = 1
	goto iX
iS:
	qT = 25494080
	goto iT
iU:
	qU = 25493792
	goto iV
U:
	Jh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Ji = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(Jh))) = Ji
	g5 = bY
	goto aS
bt:
	rv = 1
	gP = l0 + 48
	rw = h + 52
	rx = h + 32
	H = gO
	d6 = gO << (uint(rv) % 32)
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d5
	MT = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	H4 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = h + 24
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = H4
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = MT | -498216206336
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = gP
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 2
	H5 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = h + 44
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = H5
	if 0 <= H {
		goto jh
	}
	x = h + 70
	if uint32(H) <= 999999 {
		goto ji
	}
	if uint32(H) <= 99999999 {
		goto jj
	}
	gV = base.I32_div_u_s(H, int32(100000000))
	if uint32(H) <= 999999999 {
		goto jk
	}
	cN = 1
	Iw = int32(*(*uint16)(unsafe.Add(a, uint32(gV<<(uint(cN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(Iw)
	r6 = H - gV*100000000
	r7 = 1000000
	r8 = base.I32_div_u_s(r6, r7)
	Ix = int32(*(*uint16)(unsafe.Add(a, uint32(r8<<(uint(cN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(Ix)
	r9 = r6 - r8*r7
	sa = 10000
	sb = base.I32_div_u_s(r9, sa)
	Iy = int32(*(*uint16)(unsafe.Add(a, uint32(sb<<(uint(cN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(Iy)
	sc = r9 - sb*sa
	sd = 65535
	se = 100
	sf = base.I32_div_u_s(sc&sd, se)
	Iz = int32(*(*uint16)(unsafe.Add(a, uint32(sf<<(uint(cN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(Iz)
	IA = int32(*(*uint16)(unsafe.Add(a, uint32((sc-sf*se)&sd<<(uint(cN)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(IA)
	ay = h + 80
l:
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 0
	m.StepsLeft = b - 1
	sg = Fn6707(m, l0, x, ay-x, h+56)
	a = m.M
	b = m.StepsLeft
	if sg == 0 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = sg
jm:
	IB = *(*int32)(unsafe.Add(a, uint32(c)))
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	IE = *(*int32)(unsafe.Add(a, uint32(ID)))
	sh = *(*int32)(unsafe.Add(a, uint32(IE)+20))
	if sh != 0 {
		goto jn
	}
jo:
	m.StepsLeft = b - 1
	IF = Fn6978(m, l0, c, rx, rw, cM)
	a = m.M
	b = m.StepsLeft
	IG = *(*int32)(unsafe.Add(a, uint32(h)+44))
	IH = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(IG))) = IH
	II = *(*int32)(unsafe.Add(a, uint32(h)+24))
	IJ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(II))) = IJ
	if IF != 0 {
		goto bu
	}
	bY = 0
	goto U
aH:
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -523986010112
	ru = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ru
	H3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H3
	gO = 0
	d5 = ru
	cM = h + 16
	goto bt
c8:
	HC = *(*int32)(unsafe.Add(a, uint32(c)))
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(HD)+4)))
	if HE&16 == 0 {
		goto aH
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(V+24)))
	if qZ != 0 {
		bq = qZ
		goto am
	}
	ax = 0
	HF = *(*int32)(unsafe.Add(a, uint32(V)+12))
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(HF-16))))
	if HG&8 != 0 {
		a3 = ax
		goto E
	}
	vt = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if vt&-4294967296 == -515396075520 {
		a3 = ax
		goto E
	}
	q0 = base.I32_wrap_i64(vt)
	if q0 == 0 {
		a3 = ax
		goto E
	}
	vu = *(*int64)(unsafe.Add(a, uint32(q0+40)))
	if base.B2i32(vu&8 == 0) == 0 {
		goto jp
	}
	if vu&16 == 0 {
		a3 = ax
		goto E
	}
	HH = *(*int32)(unsafe.Add(a, uint32(V+24)))
	if HH != 0 {
		a3 = ax
		goto E
	}
	HI = *(*int32)(unsafe.Add(a, uint32(V+32)))
	if HI != 0 {
		a3 = ax
		goto E
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(V+56)))
	if HJ != 0 {
		a3 = 1
		goto E
	}
	HK = *(*int32)(unsafe.Add(a, uint32(V - -64)))
	a3 = base.B2i32(HK != 0)
E:
	q1 = a3
jq:
	if q1 != 0 {
		bq = ax
		goto am
	}
	HL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	HM = int32(*(*uint8)(unsafe.Add(a, uint32(HL-16))))
	if HM&8 == 0 {
		bq = ax
		goto am
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	HN = *(*int32)(unsafe.Add(a, uint32(q2)))
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	if HP != 25489056 {
		bq = ax
		goto am
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(V+48)))
	if HQ == 0 {
		bq = ax
		goto am
	}
	HR = *(*int32)(unsafe.Add(a, uint32(q2+16)))
	HS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(HR)+8))))
	HT = *(*int32)(unsafe.Add(a, uint32(V+32)))
	HU = *(*int32)(unsafe.Add(a, uint32(V)))
	HV = *(*int32)(unsafe.Add(a, uint32(HU)))
	cI = *(*int32)(unsafe.Add(a, uint32(HV)))
	if base.B2i32(uint32(cI) < 25493792)|base.B2i32(25494656 <= uint32(cI)) != 0 {
		goto jr
	}
	q3 = 25494368
	if uint32(cI) < uint32(q3) {
		goto js
	}
	q4 = q3
jt:
	if uint32(cI) < 25494080 {
		goto ju
	}
	q5 = q4
jv:
	gF = base.I32_div_s(cI-q5, int32(24))
	if base.B2i32(14 < uint32(gF))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(gF)%32))&1 == 0) != 0 {
		goto jw
	}
	HW = *(*int32)(unsafe.Add(a, uint32(gF<<2)+uint32(_consts[30])))
	q6 = HW
jx:
	HX = base.I32_div_u_s(HS-HT, q6)
	bq = HX
am:
	if base.B2i32(uint32(bq) < uint32(l))|base.B2i32(uint32(bq-l) < uint32(bp)) != 0 {
		goto aH
	}
	HY = *(*int32)(unsafe.Add(a, uint32(c)))
	q7 = *(*int32)(unsafe.Add(a, uint32(HY)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(q7-12)))
	if gG == 0 {
		goto aH
	}
	if uint32(bp) < uint32(gG) {
		goto jy
	}
	gH = gG
jz:
	HZ = *(*int32)(unsafe.Add(a, uint32(o)))
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ+40)))
	gI = 0
	gJ = H0 + l<<1
	d3 = q7
jA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vv = *(*int64)(unsafe.Add(a, uint32(d3)))
	if uint64(vv) < 18446743536838639616 {
		goto bv
	}
	hH = vv & -4294967296
	if base.B2i32(hH == -532575944704)|base.B2i32(hH == -515396075520) != 0 {
		goto bv
	}
	if hH != -523986010112 {
		d4 = gI
		goto jB
	}
bv:
	a7 = *(*int64)(unsafe.Add(a, uint32(d3)))
	hI = a7 & -4294967296
	if hI == -541165879296 {
		goto jC
	}
	if uint64(a7) <= 18446743528248705023 {
		goto jD
	}
	if hI == -532575944704 {
		goto jE
	}
	if hI == -515396075520 {
		goto jF
	}
	gN = 32256
bw:
	J = gN
b:
	*(*uint16)(unsafe.Add(a, uint32(gJ))) = uint16(J)
	rs = gI + 1
	if gH != rs {
		gI = rs
		gJ = gJ + 2
		d3 = d3 + 8
		goto jA
	}
	d4 = gH
jB:
	if bp == d4 {
		g5 = 1
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -523986010112
	rt = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = rt
	H1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H1
	if uint32(bp) <= uint32(d4) {
		goto jG
	}
	gO = d4
	d5 = rt
	cM = h + 16
	goto bt
jp:
	q1 = 1
	goto jq
jw:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
jr:
	q6 = 1
	goto jx
js:
	q4 = 25494080
	goto jt
ju:
	q5 = 25493792
	goto jv
jy:
	gH = bp
	goto jz
jC:
	q8 = base.I32_reinterpret_f32(base.F32_convert_i32_s(base.I32_wrap_i64(a7)))
	cJ = int32(uint32(q8)>>16) & 32768
	aj = q8 & 2147483647
	if 2139095040 <= uint32(aj) {
		goto jH
	}
	if 1199570944 <= uint32(aj) {
		goto jI
	}
	if 947912704 <= uint32(aj) {
		goto jJ
	}
	if uint32(aj) < 855638016 {
		gN = cJ
		goto bw
	}
	gK = aj&8388607 | 8388608
	rb = int32(uint32(aj) >> 23)
	rc = 125 - rb
	rd = int32(uint32(gK) >> (uint(126-rb) % 32))
	re = -1
	J = int32(uint32(gK)>>(uint(rc)%32))&(rd|base.B2i32(gK&int32(int64(re<<(uint(rc)%32))^int64(re)) != 0))&1 + (cJ | rd)
	goto b
jH:
	if aj != 2139095040 {
		goto jK
	}
	q9 = 0
jL:
	J = cJ | q9 | 31744
	goto b
jK:
	q9 = int32(uint32(aj)>>13)&511 | 512
	goto jL
jI:
	J = cJ | 31744
	goto b
jJ:
	ra = int32(uint32(aj) >> 13)
	J = (ra|base.B2i32(aj&4095 != 0))&int32(uint32(aj)>>12)&1 + (ra - 114688 | cJ)
	goto b
jD:
	cK = base.I32_wrap_i64(int64(uint64(a7)>>48)) & 32768
	bU = base.I32_wrap_i64(int64(uint64(a7) >> 32))
	cL = bU & 2147483647
	if 2146435072 <= uint32(cL) {
		goto jM
	}
	if 1089470464 <= uint32(cL) {
		goto jN
	}
	rg = base.I32_wrap_i64(a7)
	if 1058013184 <= uint32(cL) {
		goto jO
	}
	if uint32(cL) < 1046478848 {
		gN = cK
		goto bw
	}
	gL = bU&1048575 | 1048576
	ri = int32(uint32(cL) >> 20)
	rj = 1018 - ri
	rk = int32(uint32(gL) >> (uint(1019-ri) % 32))
	rl = -1
	J = int32(uint32(gL)>>(uint(rj)%32))&(rk|base.B2i32(gL&int32(int64(rl<<(uint(rj)%32))^int64(rl))|rg != 0))&1 + (cK | rk)
	goto b
jM:
	if a7&4503599627370495 == 0 {
		goto jP
	}
	rf = int32(uint32(bU)>>10)&511 | 512
jQ:
	J = cK | rf | 31744
	goto b
jP:
	rf = 0
	goto jQ
jN:
	J = cK | 31744
	goto b
jO:
	rh = int32(uint32(bU) >> 10)
	J = (rh|base.B2i32(bU&511|rg != 0))&int32(uint32(bU)>>9)&1 + (rh&2097151 - 1032192 | cK)
	goto b
jE:
	J = 0
	goto b
jF:
	if base.I32_wrap_i64(a7) != 0 {
		goto jR
	}
	ae = 0
jS:
	if 2139095040 <= uint32(ae) {
		goto jT
	}
	if 1199570943 < uint32(ae) {
		goto jU
	}
	if 947912704 <= uint32(ae) {
		goto jV
	}
	if uint32(ae) < 855638016 {
		goto jW
	}
	gM = ae&8388607 | 8388608
	ro = int32(uint32(ae) >> 23)
	rp = 125 - ro
	rq = int32(uint32(gM) >> (uint(126-ro) % 32))
	rr = -1
	J = int32(uint32(gM)>>(uint(rp)%32))&(rq|base.B2i32(gM&int32(int64(rr<<(uint(rp)%32))^int64(rr)) != 0))&1 + rq
	goto b
jR:
	ae = 1065353216
	goto jS
jT:
	if ae == 2139095040 {
		goto jX
	}
	rm = int32(uint32(ae)>>13)&511 | 32256
jY:
	J = rm
	goto b
jX:
	rm = 31744
	goto jY
jU:
	J = 31744
	goto b
jV:
	rn = int32(uint32(ae) >> 13)
	J = rn + (rn|base.B2i32(ae&4095 != 0))&int32(uint32(ae)>>12)&1 - 114688
	goto b
jW:
	J = 0
	goto b
jG:
	bY = 1
	goto U
bx:
	bY = 0
	goto U
jl:
	Jd = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Je = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(Jd))) = Je
	Jf = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Jg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(Jf))) = Jg
	bY = 0
	goto U
jh:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = d6 + 1
	goto jm
ji:
	if uint32(H) <= 9999 {
		goto jZ
	}
	gR = base.I32_div_u_s(H, int32(10000))
	if uint32(H) <= 99999 {
		goto j0
	}
	gS = 1
	Ig = int32(*(*uint16)(unsafe.Add(a, uint32(gR<<(uint(gS)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(Ig)
	rE = H - gR*10000
	rF = 65535
	rG = 100
	rH = base.I32_div_u_s(rE&rF, rG)
	Ih = int32(*(*uint16)(unsafe.Add(a, uint32(rH<<(uint(gS)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(Ih)
	Ii = int32(*(*uint16)(unsafe.Add(a, uint32((rE-rH*rG)&rF<<(uint(gS)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(Ii)
	ay = h + 76
	goto l
jZ:
	if uint32(H) <= 99 {
		goto j1
	}
	ry = H & 65535
	gQ = base.I32_div_u_s(ry, int32(100))
	if uint32(H) <= 999 {
		goto j2
	}
	rz = 1
	Ib = int32(*(*uint16)(unsafe.Add(a, uint32(gQ<<(uint(rz)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(Ib)
	Ic = int32(*(*uint16)(unsafe.Add(a, uint32((H-gQ*100)&65535<<(uint(rz)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(Ic)
	ay = h + 74
	goto l
j1:
	if !(uint32(H) <= 9) {
		H7 = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(H7)
		ay = h + 72
		goto l
	}
	H6 = H | 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(H6)
	ay = h + 71
	goto l
j2:
	H8 = gQ | 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(H8)
	H9 = base.I32_rem_u_s(ry, int32(100))
	Ia = int32(*(*uint16)(unsafe.Add(a, uint32(H9<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+1)) = uint16(Ia)
	ay = h + 73
	goto l
j0:
	Id = gR | 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Id)
	rA = base.I32_rem_u_s(H, int32(10000))
	rB = 100
	rC = base.I32_div_u_s(rA, rB)
	rD = 1
	Ie = int32(*(*uint16)(unsafe.Add(a, uint32(rC<<(uint(rD)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+1)) = uint16(Ie)
	If = int32(*(*uint16)(unsafe.Add(a, uint32((rA-rC*rB)&65535<<(uint(rD)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+3)) = uint16(If)
	ay = h + 75
	goto l
jj:
	gT = base.I32_div_u_s(H, int32(1000000))
	if !(uint32(H) <= 9999999) {
		d7 = 1
		In = int32(*(*uint16)(unsafe.Add(a, uint32(gT<<(uint(d7)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(In)
		rP = H - gT*1000000
		rQ = 10000
		rR = base.I32_div_u_s(rP, rQ)
		Io = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<(uint(d7)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(Io)
		rS = rP - rR*rQ
		rT = 65535
		rU = 100
		rV = base.I32_div_u_s(rS&rT, rU)
		Ip = int32(*(*uint16)(unsafe.Add(a, uint32(rV<<(uint(d7)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(Ip)
		Iq = int32(*(*uint16)(unsafe.Add(a, uint32((rS-rV*rU)&rT<<(uint(d7)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(Iq)
		ay = h + 78
		goto l
	}
	Ij = gT + 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Ij)
	rI = base.I32_rem_u_s(H, int32(1000000))
	rJ = 10000
	rK = base.I32_div_u_s(rI, rJ)
	gU = 1
	Ik = int32(*(*uint16)(unsafe.Add(a, uint32(rK<<(uint(gU)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+1)) = uint16(Ik)
	rL = rI - rK*rJ
	rM = 65535
	rN = 100
	rO = base.I32_div_u_s(rL&rM, rN)
	Il = int32(*(*uint16)(unsafe.Add(a, uint32(rO<<(uint(gU)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+3)) = uint16(Il)
	Im = int32(*(*uint16)(unsafe.Add(a, uint32((rL-rO*rN)&rM<<(uint(gU)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+5)) = uint16(Im)
	ay = h + 77
	goto l
jk:
	Ir = gV | 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Ir)
	rW = base.I32_rem_u_s(H, int32(100000000))
	rX = 1000000
	rY = base.I32_div_u_s(rW, rX)
	d8 = 1
	Is = int32(*(*uint16)(unsafe.Add(a, uint32(rY<<(uint(d8)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+1)) = uint16(Is)
	rZ = rW - rY*rX
	r0 = 10000
	r1 = base.I32_div_u_s(rZ, r0)
	It = int32(*(*uint16)(unsafe.Add(a, uint32(r1<<(uint(d8)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+3)) = uint16(It)
	r2 = rZ - r1*r0
	r3 = 65535
	r4 = 100
	r5 = base.I32_div_u_s(r2&r3, r4)
	Iu = int32(*(*uint16)(unsafe.Add(a, uint32(r5<<(uint(d8)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+5)) = uint16(Iu)
	Iv = int32(*(*uint16)(unsafe.Add(a, uint32((r2-r5*r4)&r3<<(uint(d8)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(x)+7)) = uint16(Iv)
	ay = h + 79
	goto l
bu:
	hJ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if uint64(hJ) < 18446743536838639616 {
		goto by
	}
	er = hJ & -4294967296
	if base.B2i32(er == -532575944704)|base.B2i32(er == -515396075520) != 0 {
		goto by
	}
	if er != -523986010112 {
		goto j3
	}
by:
	a8 = *(*int64)(unsafe.Add(a, uint32(cM)))
	hK = a8 & -4294967296
	if hK == -541165879296 {
		goto j4
	}
	if uint64(a8) <= 18446743528248705023 {
		goto j5
	}
	if hK == -532575944704 {
		goto j6
	}
	if hK == -515396075520 {
		goto j7
	}
	gZ = 32256
bz:
	K = gZ
c:
	sO = K
j8:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	sP = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	if sP != 0 {
		goto j9
	}
	bX = 0
	IS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(IS-16))))
	if IT&8 != 0 {
		a4 = bX
		goto F
	}
	vw = *(*int64)(unsafe.Add(a, uint32(ag+16)))
	if vw&-4294967296 == -515396075520 {
		a4 = bX
		goto F
	}
	sQ = base.I32_wrap_i64(vw)
	if sQ == 0 {
		a4 = bX
		goto F
	}
	vx = *(*int64)(unsafe.Add(a, uint32(sQ+40)))
	if base.B2i32(vx&8 == 0) == 0 {
		goto ka
	}
	if vx&16 == 0 {
		a4 = bX
		goto F
	}
	IU = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	if IU != 0 {
		a4 = bX
		goto F
	}
	IV = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	if IV != 0 {
		a4 = bX
		goto F
	}
	IW = *(*int32)(unsafe.Add(a, uint32(ag+56)))
	if IW != 0 {
		a4 = 1
		goto F
	}
	IX = *(*int32)(unsafe.Add(a, uint32(ag - -64)))
	a4 = base.B2i32(IX != 0)
F:
	sR = a4
kb:
	if sR != 0 {
		goto an
	}
	IY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	IZ = int32(*(*uint8)(unsafe.Add(a, uint32(IY-16))))
	if IZ&8 == 0 {
		goto an
	}
	sS = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	I0 = *(*int32)(unsafe.Add(a, uint32(sS)))
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)))
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)))
	if I2 != 25489056 {
		goto an
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(ag+48)))
	if I3 == 0 {
		goto an
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(sS+16)))
	I5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I4)+8))))
	I6 = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	I7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	cU = *(*int32)(unsafe.Add(a, uint32(I8)))
	if base.B2i32(uint32(cU) < 25493792)|base.B2i32(25494656 <= uint32(cU)) != 0 {
		goto kc
	}
	sT = 25494368
	if uint32(cU) < uint32(sT) {
		goto kd
	}
	sU = sT
ke:
	if uint32(cU) < 25494080 {
		goto kf
	}
	sV = sU
kg:
	g4 = base.I32_div_s(cU-sV, int32(24))
	if base.B2i32(14 < uint32(g4))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(g4)%32))&1 == 0) != 0 {
		goto kh
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(g4<<2)+uint32(_consts[30])))
	sW = I9
ki:
	Ja = base.I32_div_u_s(I5-I6, sW)
	sX = Ja
kj:
	if uint32(sX) <= uint32(H+l) {
		goto an
	}
	Jb = *(*int32)(unsafe.Add(a, uint32(o)))
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb+40)))
	*(*uint16)(unsafe.Add(a, uint32(Jc+l<<(uint(rv)%32)+d6))) = uint16(sO)
an:
	sY = 1
	sZ = H + sY
	if bp != sZ {
		H = sZ
		d6 = d6 + 2
		goto jg
	}
	bY = sY
	goto U
kk:
	m.StepsLeft = b - 1
	IK = m.T0[si].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, rx, rw, cM)
	a = m.M
	b = m.StepsLeft
	IL = *(*int32)(unsafe.Add(a, uint32(h)+44))
	IM = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(IL))) = IM
	IN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	IO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(IN))) = IO
	if IK != 0 {
		goto bu
	}
	bY = 0
	goto U
jn:
	si = *(*int32)(unsafe.Add(a, uint32(sh)+12))
	if si != 0 {
		goto kk
	}
	goto jo
j3:
	if er == -489626271744 {
		goto kl
	}
	m.StepsLeft = b - 1
	IR = Fn1672(m, l0, cM, h+24)
	a = m.M
	b = m.StepsLeft
	if IR == 0 {
		goto bx
	}
km:
	MJ = *(*float64)(unsafe.Add(a, uint32(h)+24))
	es = base.I64_reinterpret_f64(MJ)
	cS = base.I32_wrap_i64(int64(uint64(es)>>48)) & 32768
	bW = base.I32_wrap_i64(int64(uint64(es) >> 32))
	cT = bW & 2147483647
	if 2146435072 <= uint32(cT) {
		goto kn
	}
	if 1089470464 <= uint32(cT) {
		goto ko
	}
	sH = base.I32_wrap_i64(es)
	if 1058013184 <= uint32(cT) {
		goto kp
	}
	if 1046478848 <= uint32(cT) {
		goto kq
	}
	sN = cS
kr:
	ea = sN
aI:
	sO = ea
	goto j8
j4:
	sj = base.I32_reinterpret_f32(base.F32_convert_i32_s(base.I32_wrap_i64(a8)))
	cO = int32(uint32(sj)>>16) & 32768
	ak = sj & 2147483647
	if 2139095040 <= uint32(ak) {
		goto ks
	}
	if 1199570944 <= uint32(ak) {
		goto kt
	}
	if 947912704 <= uint32(ak) {
		goto ku
	}
	if uint32(ak) < 855638016 {
		gZ = cO
		goto bz
	}
	gW = ak&8388607 | 8388608
	sm = int32(uint32(ak) >> 23)
	sn = 125 - sm
	so = int32(uint32(gW) >> (uint(126-sm) % 32))
	sp = -1
	K = int32(uint32(gW)>>(uint(sn)%32))&(so|base.B2i32(gW&int32(int64(sp<<(uint(sn)%32))^int64(sp)) != 0))&1 + (cO | so)
	goto c
ks:
	if ak != 2139095040 {
		goto kv
	}
	sk = 0
kw:
	K = cO | sk | 31744
	goto c
kv:
	sk = int32(uint32(ak)>>13)&511 | 512
	goto kw
kt:
	K = cO | 31744
	goto c
ku:
	sl = int32(uint32(ak) >> 13)
	K = (sl|base.B2i32(ak&4095 != 0))&int32(uint32(ak)>>12)&1 + (sl - 114688 | cO)
	goto c
j5:
	cP = base.I32_wrap_i64(int64(uint64(a8)>>48)) & 32768
	bV = base.I32_wrap_i64(int64(uint64(a8) >> 32))
	cQ = bV & 2147483647
	if 2146435072 <= uint32(cQ) {
		goto kx
	}
	if 1089470464 <= uint32(cQ) {
		goto ky
	}
	sr = base.I32_wrap_i64(a8)
	if 1058013184 <= uint32(cQ) {
		goto kz
	}
	if uint32(cQ) < 1046478848 {
		gZ = cP
		goto bz
	}
	gX = bV&1048575 | 1048576
	st = int32(uint32(cQ) >> 20)
	su = 1018 - st
	sv = int32(uint32(gX) >> (uint(1019-st) % 32))
	sw = -1
	K = int32(uint32(gX)>>(uint(su)%32))&(sv|base.B2i32(gX&int32(int64(sw<<(uint(su)%32))^int64(sw))|sr != 0))&1 + (cP | sv)
	goto c
kx:
	if a8&4503599627370495 == 0 {
		goto kA
	}
	sq = int32(uint32(bV)>>10)&511 | 512
kB:
	K = cP | sq | 31744
	goto c
kA:
	sq = 0
	goto kB
ky:
	K = cP | 31744
	goto c
kz:
	ss = int32(uint32(bV) >> 10)
	K = (ss|base.B2i32(bV&511|sr != 0))&int32(uint32(bV)>>9)&1 + (ss&2097151 - 1032192 | cP)
	goto c
j6:
	K = 0
	goto c
j7:
	if base.I32_wrap_i64(a8) != 0 {
		goto kC
	}
	af = 0
kD:
	if 2139095040 <= uint32(af) {
		goto kE
	}
	if 1199570943 < uint32(af) {
		goto kF
	}
	if 947912704 <= uint32(af) {
		goto kG
	}
	if uint32(af) < 855638016 {
		goto kH
	}
	gY = af&8388607 | 8388608
	sz = int32(uint32(af) >> 23)
	sA = 125 - sz
	sB = int32(uint32(gY) >> (uint(126-sz) % 32))
	sC = -1
	K = int32(uint32(gY)>>(uint(sA)%32))&(sB|base.B2i32(gY&int32(int64(sC<<(uint(sA)%32))^int64(sC)) != 0))&1 + sB
	goto c
kC:
	af = 1065353216
	goto kD
kE:
	if af == 2139095040 {
		goto kI
	}
	sx = int32(uint32(af)>>13)&511 | 32256
kJ:
	K = sx
	goto c
kI:
	sx = 31744
	goto kJ
kF:
	K = 31744
	goto c
kG:
	sy = int32(uint32(af) >> 13)
	K = sy + (sy|base.B2i32(af&4095 != 0))&int32(uint32(af)>>12)&1 - 114688
	goto c
kH:
	K = 0
	goto c
kl:
	g0 = base.I32_wrap_i64(hJ)
	sD = *(*int32)(unsafe.Add(a, uint32(g0)))
	if sD&16 == 0 {
		goto kK
	}
	d9 = g0
	cR = sD
kL:
	if cR&2048 != 0 {
		hE = base.F64_convert_i32_u(int32(uint32(cR) >> 16))
		goto bA
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if cR&64 != 0 {
		goto kM
	}
	g2 = IQ
kN:
	sE = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if cR&1024 != 0 {
		goto kO
	}
	m.StepsLeft = b - 1
	MI = Fn1803(m, g2, sE)
	a = m.M
	b = m.StepsLeft
	hE = MI
bA:
	*(*float64)(unsafe.Add(a, uint32(h+24))) = hE
	sF = 1
kP:
	if sF != 0 {
		goto km
	}
	goto bx
kK:
	m.StepsLeft = b - 1
	g1 = Fn5955(m, g0, l0)
	a = m.M
	b = m.StepsLeft
	if g1 != 0 {
		IP = *(*int32)(unsafe.Add(a, uint32(g1)))
		d9 = g1
		cR = IP
		goto kL
	}
	sF = 0
	goto kP
kM:
	g2 = d9 + 8
	goto kN
kO:
	m.StepsLeft = b - 1
	MH = Fn1801(m, g2, sE)
	a = m.M
	b = m.StepsLeft
	hE = MH
	goto bA
kn:
	if es&4503599627370495 == 0 {
		goto kQ
	}
	sG = int32(uint32(bW)>>10)&511 | 512
kR:
	ea = cS | sG | 31744
	goto aI
kQ:
	sG = 0
	goto kR
ko:
	ea = cS | 31744
	goto aI
kp:
	sI = int32(uint32(bW) >> 10)
	ea = (sI|base.B2i32(bW&511|sH != 0))&int32(uint32(bW)>>9)&1 + (sI&2097151 - 1032192 | cS)
	goto aI
kq:
	g3 = bW&1048575 | 1048576
	sJ = int32(uint32(cT) >> 20)
	sK = 1018 - sJ
	sL = int32(uint32(g3) >> (uint(1019-sJ) % 32))
	sM = -1
	sN = int32(uint32(g3)>>(uint(sK)%32))&(sL|base.B2i32(g3&int32(int64(sM<<(uint(sK)%32))^int64(sM))|sH != 0))&1 + (sL | cS)
	goto kr
j9:
	sX = sP
	goto kj
ka:
	sR = 1
	goto kb
kh:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
kc:
	sW = 1
	goto ki
kd:
	sU = 25494080
	goto ke
kf:
	sV = 25493792
	goto kg
V:
	K1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(K1))) = K2
	ht = b1
	goto aR
bB:
	hd = l0 + 48
	ti = 1
	tj = i + 52
	tk = i + 32
	C = hc
	he = hc<<(uint(ti)%32) | ti
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ed
	MU = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	JO = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = i + 24
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = JO
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = MU | -498216206336
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = hd
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 2
	JP = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = i + 44
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = JP
	if 0 <= C {
		goto kT
	}
	y = i + 70
	if uint32(C) <= 999999 {
		goto kU
	}
	if uint32(C) <= 99999999 {
		goto kV
	}
	hk = base.I32_div_u_s(C, int32(100000000))
	if uint32(C) <= 999999999 {
		goto kW
	}
	cX = 1
	Kg = int32(*(*uint16)(unsafe.Add(a, uint32(hk<<(uint(cX)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(Kg)
	tT = C - hk*100000000
	tU = 1000000
	tV = base.I32_div_u_s(tT, tU)
	Kh = int32(*(*uint16)(unsafe.Add(a, uint32(tV<<(uint(cX)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(Kh)
	tW = tT - tV*tU
	tX = 10000
	tY = base.I32_div_u_s(tW, tX)
	Ki = int32(*(*uint16)(unsafe.Add(a, uint32(tY<<(uint(cX)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(Ki)
	tZ = tW - tY*tX
	t0 = 65535
	t1 = 100
	t2 = base.I32_div_u_s(tZ&t0, t1)
	Kj = int32(*(*uint16)(unsafe.Add(a, uint32(t2<<(uint(cX)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(Kj)
	Kk = int32(*(*uint16)(unsafe.Add(a, uint32((tZ-t2*t1)&t0<<(uint(cX)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(Kk)
	aA = i + 80
m:
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = 0
	m.StepsLeft = b - 1
	t3 = Fn6707(m, l0, y, aA-y, i+56)
	a = m.M
	b = m.StepsLeft
	if t3 == 0 {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = t3
kY:
	Kl = *(*int32)(unsafe.Add(a, uint32(c)))
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)))
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)))
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	t4 = *(*int32)(unsafe.Add(a, uint32(Ko)+20))
	if t4 != 0 {
		goto kZ
	}
k0:
	m.StepsLeft = b - 1
	Kp = Fn6978(m, l0, c, tk, tj, ee)
	a = m.M
	b = m.StepsLeft
	Kq = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Kr = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(Kq))) = Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Kt = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(Ks))) = Kt
	if Kp != 0 {
		goto bC
	}
	b1 = 0
	goto V
aJ:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = -523986010112
	th = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = th
	JN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = JN
	hc = 0
	ed = th
	ee = i + 16
	goto bB
c7:
	Jm = *(*int32)(unsafe.Add(a, uint32(c)))
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(Jn)+4)))
	if Jo&16 == 0 {
		goto aJ
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(W+24)))
	if s0 != 0 {
		bs = s0
		goto ao
	}
	az = 0
	Jp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(Jp-16))))
	if Jq&8 != 0 {
		a5 = az
		goto G
	}
	vy = *(*int64)(unsafe.Add(a, uint32(W+16)))
	if vy&-4294967296 == -515396075520 {
		a5 = az
		goto G
	}
	s1 = base.I32_wrap_i64(vy)
	if s1 == 0 {
		a5 = az
		goto G
	}
	vz = *(*int64)(unsafe.Add(a, uint32(s1+40)))
	if base.B2i32(vz&8 == 0) == 0 {
		goto k1
	}
	if vz&16 == 0 {
		a5 = az
		goto G
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(W+24)))
	if Jr != 0 {
		a5 = az
		goto G
	}
	Js = *(*int32)(unsafe.Add(a, uint32(W+32)))
	if Js != 0 {
		a5 = az
		goto G
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(W+56)))
	if Jt != 0 {
		a5 = 1
		goto G
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(W - -64)))
	a5 = base.B2i32(Ju != 0)
G:
	s2 = a5
k2:
	if s2 != 0 {
		bs = az
		goto ao
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(Jv-16))))
	if Jw&8 == 0 {
		bs = az
		goto ao
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(W+16)))
	Jx = *(*int32)(unsafe.Add(a, uint32(s3)))
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)))
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	if Jz != 25489056 {
		bs = az
		goto ao
	}
	JA = *(*int32)(unsafe.Add(a, uint32(W+48)))
	if JA == 0 {
		bs = az
		goto ao
	}
	JB = *(*int32)(unsafe.Add(a, uint32(s3+16)))
	JC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(JB)+8))))
	JD = *(*int32)(unsafe.Add(a, uint32(W+32)))
	JE = *(*int32)(unsafe.Add(a, uint32(W)))
	JF = *(*int32)(unsafe.Add(a, uint32(JE)))
	cV = *(*int32)(unsafe.Add(a, uint32(JF)))
	if base.B2i32(uint32(cV) < 25493792)|base.B2i32(25494656 <= uint32(cV)) != 0 {
		goto k3
	}
	s4 = 25494368
	if uint32(cV) < uint32(s4) {
		goto k4
	}
	s5 = s4
k5:
	if uint32(cV) < 25494080 {
		goto k6
	}
	s6 = s5
k7:
	g6 = base.I32_div_s(cV-s6, int32(24))
	if base.B2i32(14 < uint32(g6))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(g6)%32))&1 == 0) != 0 {
		goto k8
	}
	JG = *(*int32)(unsafe.Add(a, uint32(g6<<2)+uint32(_consts[30])))
	s7 = JG
k9:
	JH = base.I32_div_u_s(JC-JD, s7)
	bs = JH
ao:
	if base.B2i32(uint32(bs) < uint32(l))|base.B2i32(uint32(bs-l) < uint32(br)) != 0 {
		goto aJ
	}
	JI = *(*int32)(unsafe.Add(a, uint32(c)))
	s8 = *(*int32)(unsafe.Add(a, uint32(JI)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(s8-12)))
	if g7 == 0 {
		goto aJ
	}
	if uint32(br) < uint32(g7) {
		goto la
	}
	g8 = g7
lb:
	JJ = *(*int32)(unsafe.Add(a, uint32(o)))
	JK = *(*int32)(unsafe.Add(a, uint32(JJ+40)))
	eb = 0
	g9 = s8
lc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int64)(unsafe.Add(a, uint32(g9)))
	et = aL & -4294967296
	if 18446743536838639616 <= uint64(aL) {
		goto ld
	}
	if et == -541165879296 {
		goto le
	}
	s9 = 0
	if 18446743528248705023 < uint64(aL) {
		bZ = s9
		goto ap
	}
	cW = base.I32_wrap_i64(int64(uint64(aL)>>52)) & 2047
	if base.B2i32(uint32(cW) < 1023)|base.B2i32(1082 < uint32(cW)) != 0 {
		bZ = s9
		goto ap
	}
	ha = (cW - 1023) & 65535
	ta = 52
	if 1076 <= uint32(cW) {
		goto lf
	}
	vA = int64(uint64(aL) >> (uint(base.I64_extend_i32_u(ta-ha)) % 64))
lg:
	tb = base.I32_wrap_i64(vA)
	tc = 1
	td = tc << (uint(ha) % 32)
	if uint32(cW) < 1031 {
		goto lh
	}
	hb = tb
li:
	if aL < 0 {
		goto lj
	}
	te = hb
lk:
	bZ = te
ap:
	*(*uint8)(unsafe.Add(a, uint32(eb+(JK+l)))) = uint8(bZ)
	tf = eb + 1
	if g8 != tf {
		eb = tf
		g9 = g9 + 8
		goto lc
	}
	ec = g8
ll:
	if ec == br {
		ht = 1
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = -523986010112
	tg = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = tg
	JL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = JL
	if uint32(br) <= uint32(ec) {
		goto lm
	}
	hc = ec
	ed = tg
	ee = i + 16
	goto bB
k1:
	s2 = 1
	goto k2
k8:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	s7 = 1
	goto k9
k4:
	s5 = 25494080
	goto k5
k6:
	s6 = 25493792
	goto k7
la:
	g8 = br
	goto lb
ld:
	if base.B2i32(et == -532575944704)|base.B2i32(et == -523986010112) != 0 {
		bZ = 0
		goto ap
	}
	if et != -515396075520 {
		ec = eb
		goto ll
	}
	bZ = base.B2i32(base.I32_wrap_i64(aL) != 0)
	goto ap
le:
	bZ = base.I32_wrap_i64(aL)
	goto ap
lf:
	vA = aL << (uint(base.I64_extend_i32_u(ha-ta)) % 64)
	goto lg
lh:
	hb = int32(int64(tb&(td-tc)) + int64(td))
	goto li
lj:
	te = 0 - hb
	goto lk
lm:
	b1 = 1
	goto V
bD:
	b1 = 0
	goto V
kX:
	KX = *(*int32)(unsafe.Add(a, uint32(i)+44))
	KY = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(KX))) = KY
	KZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	K0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(KZ))) = K0
	b1 = 0
	goto V
kT:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = he
	goto kY
kU:
	if uint32(C) <= 9999 {
		goto ln
	}
	hg = base.I32_div_u_s(C, int32(10000))
	if uint32(C) <= 99999 {
		goto lo
	}
	hh = 1
	J0 = int32(*(*uint16)(unsafe.Add(a, uint32(hg<<(uint(hh)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(J0)
	tr = C - hg*10000
	ts = 65535
	tt = 100
	tu = base.I32_div_u_s(tr&ts, tt)
	J1 = int32(*(*uint16)(unsafe.Add(a, uint32(tu<<(uint(hh)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(J1)
	J2 = int32(*(*uint16)(unsafe.Add(a, uint32((tr-tu*tt)&ts<<(uint(hh)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(J2)
	aA = i + 76
	goto m
ln:
	if uint32(C) <= 99 {
		goto lp
	}
	tl = C & 65535
	hf = base.I32_div_u_s(tl, int32(100))
	if uint32(C) <= 999 {
		goto lq
	}
	tm = 1
	JV = int32(*(*uint16)(unsafe.Add(a, uint32(hf<<(uint(tm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(JV)
	JW = int32(*(*uint16)(unsafe.Add(a, uint32((C-hf*100)&65535<<(uint(tm)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(JW)
	aA = i + 74
	goto m
lp:
	if !(uint32(C) <= 9) {
		JR = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(JR)
		aA = i + 72
		goto m
	}
	JQ = C | 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(JQ)
	aA = i + 71
	goto m
lq:
	JS = hf | 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(JS)
	JT = base.I32_rem_u_s(tl, int32(100))
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(JT<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+1)) = uint16(JU)
	aA = i + 73
	goto m
lo:
	JX = hg | 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(JX)
	tn = base.I32_rem_u_s(C, int32(10000))
	to = 100
	tp = base.I32_div_u_s(tn, to)
	tq = 1
	JY = int32(*(*uint16)(unsafe.Add(a, uint32(tp<<(uint(tq)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+1)) = uint16(JY)
	JZ = int32(*(*uint16)(unsafe.Add(a, uint32((tn-tp*to)&65535<<(uint(tq)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+3)) = uint16(JZ)
	aA = i + 75
	goto m
kV:
	hi = base.I32_div_u_s(C, int32(1000000))
	if !(uint32(C) <= 9999999) {
		ef = 1
		J7 = int32(*(*uint16)(unsafe.Add(a, uint32(hi<<(uint(ef)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(J7)
		tC = C - hi*1000000
		tD = 10000
		tE = base.I32_div_u_s(tC, tD)
		J8 = int32(*(*uint16)(unsafe.Add(a, uint32(tE<<(uint(ef)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(J8)
		tF = tC - tE*tD
		tG = 65535
		tH = 100
		tI = base.I32_div_u_s(tF&tG, tH)
		J9 = int32(*(*uint16)(unsafe.Add(a, uint32(tI<<(uint(ef)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(J9)
		Ka = int32(*(*uint16)(unsafe.Add(a, uint32((tF-tI*tH)&tG<<(uint(ef)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(Ka)
		aA = i + 78
		goto m
	}
	J3 = hi + 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(J3)
	tv = base.I32_rem_u_s(C, int32(1000000))
	tw = 10000
	tx = base.I32_div_u_s(tv, tw)
	hj = 1
	J4 = int32(*(*uint16)(unsafe.Add(a, uint32(tx<<(uint(hj)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+1)) = uint16(J4)
	ty = tv - tx*tw
	tz = 65535
	tA = 100
	tB = base.I32_div_u_s(ty&tz, tA)
	J5 = int32(*(*uint16)(unsafe.Add(a, uint32(tB<<(uint(hj)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+3)) = uint16(J5)
	J6 = int32(*(*uint16)(unsafe.Add(a, uint32((ty-tB*tA)&tz<<(uint(hj)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+5)) = uint16(J6)
	aA = i + 77
	goto m
kW:
	Kb = hk | 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Kb)
	tJ = base.I32_rem_u_s(C, int32(100000000))
	tK = 1000000
	tL = base.I32_div_u_s(tJ, tK)
	eg = 1
	Kc = int32(*(*uint16)(unsafe.Add(a, uint32(tL<<(uint(eg)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+1)) = uint16(Kc)
	tM = tJ - tL*tK
	tN = 10000
	tO = base.I32_div_u_s(tM, tN)
	Kd = int32(*(*uint16)(unsafe.Add(a, uint32(tO<<(uint(eg)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+3)) = uint16(Kd)
	tP = tM - tO*tN
	tQ = 65535
	tR = 100
	tS = base.I32_div_u_s(tP&tQ, tR)
	Ke = int32(*(*uint16)(unsafe.Add(a, uint32(tS<<(uint(eg)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+5)) = uint16(Ke)
	Kf = int32(*(*uint16)(unsafe.Add(a, uint32((tP-tS*tR)&tQ<<(uint(eg)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(y)+7)) = uint16(Kf)
	aA = i + 79
	goto m
bC:
	aE = *(*int64)(unsafe.Add(a, uint32(i)+16))
	c9 = aE & -4294967296
	if 18446743536838639616 <= uint64(aE) {
		goto lr
	}
	if c9 == -541165879296 {
		goto ls
	}
	t6 = 0
	if 18446743528248705023 < uint64(aE) {
		bt = t6
		goto W
	}
	cY = base.I32_wrap_i64(int64(uint64(aE)>>52)) & 2047
	if base.B2i32(uint32(cY) < 1023)|base.B2i32(1082 < uint32(cY)) != 0 {
		bt = t6
		goto W
	}
	hl = (cY - 1023) & 65535
	t7 = 52
	if 1076 <= uint32(cY) {
		goto lt
	}
	vB = int64(uint64(aE) >> (uint(base.I64_extend_i32_u(t7-hl)) % 64))
lu:
	t8 = base.I32_wrap_i64(vB)
	t9 = 1
	ua = t9 << (uint(hl) % 32)
	if uint32(cY) < 1031 {
		goto lv
	}
	hm = t8
lw:
	if aE < 0 {
		goto lx
	}
	ub = hm
ly:
	bt = ub
W:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ul = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	if ul != 0 {
		goto lz
	}
	b0 = 0
	KC = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(KC-16))))
	if KD&8 != 0 {
		a6 = b0
		goto H
	}
	vD = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if vD&-4294967296 == -515396075520 {
		a6 = b0
		goto H
	}
	um = base.I32_wrap_i64(vD)
	if um == 0 {
		a6 = b0
		goto H
	}
	vE = *(*int64)(unsafe.Add(a, uint32(um+40)))
	if base.B2i32(vE&8 == 0) == 0 {
		goto lA
	}
	if vE&16 == 0 {
		a6 = b0
		goto H
	}
	KE = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	if KE != 0 {
		a6 = b0
		goto H
	}
	KF = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	if KF != 0 {
		a6 = b0
		goto H
	}
	KG = *(*int32)(unsafe.Add(a, uint32(ah+56)))
	if KG != 0 {
		a6 = 1
		goto H
	}
	KH = *(*int32)(unsafe.Add(a, uint32(ah - -64)))
	a6 = base.B2i32(KH != 0)
H:
	un = a6
lB:
	if un != 0 {
		goto aq
	}
	KI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(KI-16))))
	if KJ&8 == 0 {
		goto aq
	}
	uo = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	KK = *(*int32)(unsafe.Add(a, uint32(uo)))
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	KM = *(*int32)(unsafe.Add(a, uint32(KL)))
	if KM != 25489056 {
		goto aq
	}
	KN = *(*int32)(unsafe.Add(a, uint32(ah+48)))
	if KN == 0 {
		goto aq
	}
	KO = *(*int32)(unsafe.Add(a, uint32(uo+16)))
	KP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(KO)+8))))
	KQ = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	KR = *(*int32)(unsafe.Add(a, uint32(ah)))
	KS = *(*int32)(unsafe.Add(a, uint32(KR)))
	c1 = *(*int32)(unsafe.Add(a, uint32(KS)))
	if base.B2i32(uint32(c1) < 25493792)|base.B2i32(25494656 <= uint32(c1)) != 0 {
		goto lC
	}
	up = 25494368
	if uint32(c1) < uint32(up) {
		goto lD
	}
	uq = up
lE:
	if uint32(c1) < 25494080 {
		goto lF
	}
	ur = uq
lG:
	hs = base.I32_div_s(c1-ur, int32(24))
	if base.B2i32(14 < uint32(hs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(hs)%32))&1 == 0) != 0 {
		goto lH
	}
	KT = *(*int32)(unsafe.Add(a, uint32(hs<<2)+uint32(_consts[30])))
	us = KT
lI:
	KU = base.I32_div_u_s(KP-KQ, us)
	ut = KU
lJ:
	if uint32(ut) <= uint32(C+l) {
		goto aq
	}
	KV = *(*int32)(unsafe.Add(a, uint32(o)))
	KW = *(*int32)(unsafe.Add(a, uint32(KV+40)))
	*(*uint8)(unsafe.Add(a, uint32(KW+l+C))) = uint8(bt)
aq:
	uu = 1
	uv = C + uu
	if br != uv {
		C = uv
		he = he + 2
		goto kS
	}
	b1 = uu
	goto V
lK:
	m.StepsLeft = b - 1
	Ku = m.T0[t5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, tk, tj, ee)
	a = m.M
	b = m.StepsLeft
	Kv = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Kw = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(Kv))) = Kw
	Kx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Ky = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(Kx))) = Ky
	if Ku != 0 {
		goto bC
	}
	b1 = 0
	goto V
kZ:
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+12))
	if t5 != 0 {
		goto lK
	}
	goto k0
lL:
	if c9 == -489626271744 {
		goto lM
	}
	m.StepsLeft = b - 1
	KB = Fn1672(m, l0, ee, i+24)
	a = m.M
	b = m.StepsLeft
	if KB == 0 {
		goto bD
	}
lN:
	MM = *(*float64)(unsafe.Add(a, uint32(i)+24))
	eu = base.I64_reinterpret_f64(MM)
	c0 = base.I32_wrap_i64(int64(uint64(eu)>>52)) & 2047
	if base.B2i32(uint32(c0) < 1023)|base.B2i32(1082 < uint32(c0)) != 0 {
		goto lO
	}
	hq = (c0 - 1023) & 65535
	uf = 52
	if 1076 <= uint32(c0) {
		goto lP
	}
	vC = int64(uint64(eu) >> (uint(base.I64_extend_i32_u(uf-hq)) % 64))
lQ:
	ug = base.I32_wrap_i64(vC)
	uh = 1
	ui = uh << (uint(hq) % 32)
	if uint32(c0) < 1031 {
		goto lR
	}
	hr = ug
lS:
	if eu < 0 {
		goto lT
	}
	uj = hr
lU:
	uk = uj
lV:
	bt = base.I32_extend8_s(uk)
	goto W
lr:
	if base.B2i32(c9 == -532575944704)|base.B2i32(c9 == -523986010112) != 0 {
		bt = 0
		goto W
	}
	if c9 != -515396075520 {
		goto lL
	}
	bt = base.B2i32(base.I32_wrap_i64(aE) != 0)
	goto W
ls:
	bt = base.I32_wrap_i64(aE)
	goto W
lt:
	vB = aE << (uint(base.I64_extend_i32_u(hl-t7)) % 64)
	goto lu
lv:
	hm = int32(int64(t8&(ua-t9)) + int64(ua))
	goto lw
lx:
	ub = 0 - hm
	goto ly
lM:
	hn = base.I32_wrap_i64(aE)
	uc = *(*int32)(unsafe.Add(a, uint32(hn)))
	if uc&16 == 0 {
		goto lW
	}
	eh = hn
	cZ = uc
lX:
	if cZ&2048 != 0 {
		hF = base.F64_convert_i32_u(int32(uint32(cZ) >> 16))
		goto bE
	}
	KA = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if cZ&64 != 0 {
		goto lY
	}
	hp = KA
lZ:
	ud = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if cZ&1024 != 0 {
		goto l0
	}
	m.StepsLeft = b - 1
	ML = Fn1803(m, hp, ud)
	a = m.M
	b = m.StepsLeft
	hF = ML
bE:
	*(*float64)(unsafe.Add(a, uint32(i+24))) = hF
	ue = 1
l1:
	if ue != 0 {
		goto lN
	}
	goto bD
lW:
	m.StepsLeft = b - 1
	ho = Fn5955(m, hn, l0)
	a = m.M
	b = m.StepsLeft
	if ho != 0 {
		Kz = *(*int32)(unsafe.Add(a, uint32(ho)))
		eh = ho
		cZ = Kz
		goto lX
	}
	ue = 0
	goto l1
lY:
	hp = eh + 8
	goto lZ
l0:
	m.StepsLeft = b - 1
	MK = Fn1801(m, hp, ud)
	a = m.M
	b = m.StepsLeft
	hF = MK
	goto bE
lO:
	uk = 0
	goto lV
lP:
	vC = eu << (uint(base.I64_extend_i32_u(hq-uf)) % 64)
	goto lQ
lR:
	hr = int32(int64(ug&(ui-uh)) + int64(ui))
	goto lS
lT:
	uj = 0 - hr
	goto lU
lz:
	ut = ul
	goto lJ
lA:
	un = 1
	goto lB
lH:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
lC:
	us = 1
	goto lI
lD:
	uq = 25494080
	goto lE
lF:
	ur = 25493792
	goto lG
cn:
	Mc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(Mc-16))))
	if Md&8 == 0 {
		goto l2
	}
bF:
	m.StepsLeft = b - 1
	Mg = Fn6256(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uH = Mg
l3:
	if uH == 0 {
		goto e
	}
	goto a
cm:
	L3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	L4 = int32(*(*uint8)(unsafe.Add(a, uint32(L3-16))))
	if L4&8 == 0 {
		goto l4
	}
l5:
	m.StepsLeft = b - 1
	Ma = Fn6254(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uG = Ma
l6:
	if uG == 0 {
		goto e
	}
	goto a
cl:
	LV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(LV-16))))
	if LW&8 == 0 {
		goto l7
	}
l8:
	m.StepsLeft = b - 1
	LZ = Fn6254(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uF = LZ
l9:
	if uF == 0 {
		goto e
	}
	goto a
ck:
	LP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(LP-16))))
	if LQ&8 == 0 {
		goto ma
	}
mb:
	m.StepsLeft = b - 1
	LT = Fn6251(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uE = LT
mc:
	if uE == 0 {
		goto e
	}
	goto a
cj:
	LJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(LJ-16))))
	if LK&8 == 0 {
		goto md
	}
me:
	m.StepsLeft = b - 1
	LN = Fn6249(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uD = LN
mf:
	if uD == 0 {
		goto e
	}
	goto a
ci:
	LD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(LD-16))))
	if LE&8 == 0 {
		goto mg
	}
mh:
	m.StepsLeft = b - 1
	LH = Fn6247(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uC = LH
mi:
	if uC == 0 {
		goto e
	}
	goto a
ch:
	Lx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(Lx-16))))
	if Ly&8 == 0 {
		goto mj
	}
mk:
	m.StepsLeft = b - 1
	LB = Fn6245(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uB = LB
ml:
	if uB == 0 {
		goto e
	}
	goto a
cg:
	Lr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(Lr-16))))
	if Ls&8 == 0 {
		goto mm
	}
mn:
	m.StepsLeft = b - 1
	Lv = Fn6245(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uA = Lv
mo:
	if uA == 0 {
		goto e
	}
	goto a
cf:
	Ll = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(Ll-16))))
	if Lm&8 == 0 {
		goto mp
	}
mq:
	m.StepsLeft = b - 1
	Lp = Fn6242(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uz = Lp
mr:
	if uz == 0 {
		goto e
	}
	goto a
ce:
	Lf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(Lf-16))))
	if Lg&8 == 0 {
		goto ms
	}
mt:
	m.StepsLeft = b - 1
	Lj = Fn6242(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uy = Lj
mu:
	if uy == 0 {
		goto e
	}
	goto a
cd:
	K9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	La = int32(*(*uint8)(unsafe.Add(a, uint32(K9-16))))
	if La&8 == 0 {
		goto mv
	}
mw:
	m.StepsLeft = b - 1
	Ld = Fn6239(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	ux = Ld
mx:
	if ux == 0 {
		goto e
	}
	goto a
cc:
	K3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(K3-16))))
	if K4&8 == 0 {
		goto my
	}
mz:
	m.StepsLeft = b - 1
	K7 = Fn6239(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uw = K7
mA:
	if uw != 0 {
		goto a
	}
	goto e
mB:
	m.StepsLeft = b - 1
	K8 = Fn6240(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uw = K8
	goto mA
my:
	K5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(K5-16))))
	if K6&8 == 0 {
		goto mB
	}
	goto mz
mC:
	m.StepsLeft = b - 1
	Le = Fn6240(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	ux = Le
	goto mx
mv:
	Lb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(Lb-16))))
	if Lc&8 == 0 {
		goto mC
	}
	goto mw
mD:
	m.StepsLeft = b - 1
	Lk = Fn6243(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uy = Lk
	goto mu
ms:
	Lh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(Lh-16))))
	if Li&8 == 0 {
		goto mD
	}
	goto mt
mE:
	m.StepsLeft = b - 1
	Lq = Fn6243(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uz = Lq
	goto mr
mp:
	Ln = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(Ln-16))))
	if Lo&8 == 0 {
		goto mE
	}
	goto mq
mF:
	m.StepsLeft = b - 1
	Lw = Fn6246(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uA = Lw
	goto mo
mm:
	Lt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(Lt-16))))
	if Lu&8 == 0 {
		goto mF
	}
	goto mn
mG:
	m.StepsLeft = b - 1
	LC = Fn6246(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uB = LC
	goto ml
mj:
	Lz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	LA = int32(*(*uint8)(unsafe.Add(a, uint32(Lz-16))))
	if LA&8 == 0 {
		goto mG
	}
	goto mk
mH:
	m.StepsLeft = b - 1
	LI = Fn6248(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uC = LI
	goto mi
mg:
	LF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	LG = int32(*(*uint8)(unsafe.Add(a, uint32(LF-16))))
	if LG&8 == 0 {
		goto mH
	}
	goto mh
mI:
	m.StepsLeft = b - 1
	LO = Fn6250(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uD = LO
	goto mf
md:
	LL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(LL-16))))
	if LM&8 == 0 {
		goto mI
	}
	goto me
mJ:
	m.StepsLeft = b - 1
	LU = Fn6252(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uE = LU
	goto mc
ma:
	LR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(LR-16))))
	if LS&8 == 0 {
		goto mJ
	}
	goto mb
mK:
	m.StepsLeft = b - 1
	L0 = Fn6255(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uF = L0
	goto l9
l7:
	LX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(LX-16))))
	if LY&8 == 0 {
		goto mK
	}
	goto l8
mL:
	m.StepsLeft = b - 1
	Mb = Fn6255(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uG = Mb
	goto l6
l4:
	L5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(L5-16))))
	if L7&8 == 0 {
		goto mL
	}
	goto l5
mM:
	m.StepsLeft = b - 1
	Mh = Fn6257(m, p, q, z, I)
	a = m.M
	b = m.StepsLeft
	uH = Mh
	goto l3
l2:
	Me = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(Me-16))))
	if Mf&8 == 0 {
		goto mM
	}
	goto bF
	goto bF
}
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var et, oG, e, gW, oH, oI, gX, oJ, oK, gY, gZ, g0, oL, P, eu, ev int32
	var f, i, C, aX, c, g1, p, j, n, aY, Z, ew, y, z, Q, aZ int32
	var aa, R, a0, a1, a2, I, a3, a4, a5, S, T, U, a6, a7, ab, ac int32
	var a8, av, aw, ax, ad, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, V, ct, D, g2, ex, oM, oN, oO, g3, oP, cu, ey, g4 int32
	var ez, cv, g5, oQ, J, g6, g7, g8, g9, oR, ha, ay, oS, oT, hb, oU int32
	var ae, oV, oW, oX, oY, hc, hd, oZ, he, hf, eA, bn, o0, hg, o1, o2 int32
	var o3, hh, hi, o4, hj, az, eB, o5, o6, eC, hk, eD, hl, eE, hm, o7 int32
	var o8, hn, o9, ho, pa, hp, hq, hr, cw, pb, eF, hs, eG, ht, pc, pd int32
	var hu, pe, pf, h, pg, ph, pi, bR, hv, pj, hw, pk, eH, pl, pm, pn int32
	var po, cx, pp, pq, pr, cy, hx, ps, pt, hy, pu, pv, af, pw, px, hz int32
	var py, W, pz, pA, pB, pC, hA, hB, pD, hC, hD, eI, X, pE, pF, eJ int32
	var pG, pH, pI, hE, hF, pJ, eK, pK, pL, pM, hG, cz, pN, hH, eL, hI int32
	var eM, hJ, eN, hK, pO, hL, hM, hN, hO, K, pP, ag, pQ, pR, pS, pT int32
	var pU, pV, pW, hP, pX, pY, pZ, p0, p1, eO, p2, p3, bo, p4, p5, p6 int32
	var p7, hQ, p8, L, hR, hS, hT, hU, p9, hV, aA, qa, qb, hW, qc, ah int32
	var qd, qe, qf, qg, hX, hY, qh, hZ, h0, eP, bp, qi, h1, qj, qk, ql int32
	var eQ, h2, qm, h3, qn, A, h4, h5, h6, h7, qo, h8, qp, h9, aB, qq int32
	var qr, ia, qs, ai, qt, qu, qv, qw, ib, ic, qx, id, ie, eR, bq, qy int32
	var ig, qz, qA, qB, ih, qC, eS, qD, qE, ii, qF, qG, ij, eT, qH, ik int32
	var bS, eU, qI, il, aC, im, eV, qJ, aD, cA, qK, eW, qL, qM, cB, in int32
	var io, qN, eX, ip, qO, cC, iq, qP, ir, qQ, aE, is, it, eY, qR, qS int32
	var qT, iu, bT, qU, l, qV, iv, bU, iw, ix, iy, qW, iz, eZ, cD, bV int32
	var iA, bW, cE, qX, e0, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q int32
	var iB, br, iC, q8, q9, iD, e1, e2, e3, iE, ra, rb, rc, rd, re, iF int32
	var rf, cF, rg, iG, bX, e4, rh, iH, aF, iI, e5, ri, aG, cG, rj, e6 int32
	var rk, rl, cH, iJ, iK, rm, e7, iL, rn, cI, iM, ro, iN, rp, aH, rq int32
	var rr, iO, o, rs, B, rt, iP, iQ, e8, iR, iS, iT, iU, ru, cJ, cK int32
	var cL, iV, e9, rv, aI, aJ, iW, iX, fa, rw, iY, rx, fb, iZ, ry, i0 int32
	var fc, rz, i1, i2, i3, i4, fd, rA, i5, rB, i6, i7, i8, aK, i9, ja int32
	var jb, jc, aL, jd, rC, cM, rD, rE, je, rF, rG, fe, rH, rI, jf, rJ int32
	var ff, jg, cN, jh, rK, rL, ji, aj, bs, cO, jj, bt, jk, jl, rM, jm int32
	var rN, rO, rP, fg, fh, jn, jo, fi, jp, jq, rQ, jr, js, jt, cP, rR int32
	var ju, jv, jw, jx, jy, jz, rS, rT, jA, rU, jB, rV, rW, bY, cQ, bZ int32
	var jC, b0, cR, rX, fj, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r int32
	var jD, bu, jE, r8, r9, jF, fk, fl, fm, jG, sa, sb, sc, sd, se, jH int32
	var fn, jI, b1, fo, sf, cS, b2, jJ, cT, jK, bv, jL, jM, sg, sh, b3 int32
	var si, sj, sk, sl, sm, sn, so, sp, sq, sr, fp, fq, jN, jO, fr, jP int32
	var jQ, ss, st, su, jR, jS, jT, jU, cU, jV, cV, jW, jX, jY, fs, jZ int32
	var j0, sv, j1, b4, bw, sw, j2, sx, ft, sy, sz, sA, fu, sB, sC, j3 int32
	var j4, j5, sD, j6, s, cW, aM, j7, fv, bx, j8, sE, sF, j9, fw, fx int32
	var fy, ka, sG, sH, sI, sJ, sK, by, fz, sL, kb, kc, sM, kd, cX, fA int32
	var ke, kf, kg, sN, t, cY, aN, kh, fB, bz, ki, sO, sP, kj, fC, fD int32
	var fE, kk, sQ, sR, sS, sT, sU, fF, kl, sV, sW, sX, sY, cZ, sZ, s0 int32
	var km, kn, ko, s1, s2, kp, s3, kq, kr, c0, fG, ks, kt, s4, fH, ku int32
	var s5, s6, s7, kv, kw, kx, s8, s9, ta, tb, tc, td, aO, te, tf, bA int32
	var tg, th, ky, ti, tj, kz, tk, tl, tm, b5, b6, b7, b8, b9, c1, ca int32
	var c2, c3, c4, c5, c6, c7, cb, c8, cc, cd, c9, da, db, ce, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, cf, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, kA, g, bB, dE, fI int32
	var d, ak, cg, bC, dF, kB, w, tn, kC, dG, to, kD, kE, fJ, tp, kF int32
	var ch, fK, tq, kG, aP, kH, fL, tr, aQ, dH, ts, fM, tt, tu, dI, kI int32
	var kJ, tv, fN, kK, tw, dJ, kL, tx, kM, ty, Y, kN, fO, kO, fP, fQ int32
	var fR, dK, kP, fS, fT, kQ, kR, tz, tA, tB, ci, tC, tD, kS, tE, al int32
	var tF, tG, tH, tI, tJ, kT, kU, tK, kV, tL, kW, fU, cj, kX, kY, dL int32
	var tM, tN, tO, tP, kZ, k0, k1, k2, bD, tQ, dM, tR, k3, k4, tS, k5 int32
	var fV, k6, k7, k8, tT, tU, tV, tW, tX, tY, tZ, t0, k9, la, t1, t2 int32
	var t3, t4, t5, t6, t7, t8, t9, ua, lb, fW, lc, ub, ld, uc, ck, ud int32
	var le, bE, dN, dO, lf, fX, ue, uf, ug, uh, ui, uj, uk, ul, dP, fY int32
	var um, aR, bF, un, lg, dQ, lh, dR, fZ, f0, uo, li, lj, up, uq, ur int32
	var lk, us, ut, f1, uu, ll, lm, uv, bG, aS, dS, f2, ln, dT, cl, lo int32
	var f3, f4, lp, lq, lr, f5, f6, ls, lt, dU, uw, lu, f7, ux, lv, lw int32
	var lx, uy, ly, lz, uz, lA, lB, f8, am, an, f9, lC, lD, uA, dV, ga int32
	var lE, lF, uB, lG, uC, uD, uE, lH, uF, uG, gb, lI, uH, uI, uJ, lJ int32
	var uK, uL, lK, lL, lM, gc, lN, lO, lP, uM, gd, ge, lQ, gf, dW, uN int32
	var lR, lS, lT, gg, lU, dX, uO, lV, aT, ao, uP, ap, uQ, uR, uS, uT int32
	var uU, uV, uW, uX, uY, dY, lW, uZ, u0, u1, u2, u3, u4, u5, u6, u7 int32
	var u8, u9, va, vb, gh, lX, dZ, d0, lY, lZ, d1, l5, vc, l6, vd, aq int32
	var bH, E, d2, l7, bI, l8, l9, ve, ma, vf, vg, vh, gi, gj, mb, mc int32
	var gk, md, me, vi, mf, mg, mh, d3, vj, mi, mj, mk, ml, mm, mn, vk int32
	var vl, mo, vm, mp, vn, vo, cm, gl, d4, mq, d5, mr, ms, bJ, mt, vp int32
	var vq, cn, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, gm, gn, mu, mv int32
	var mw, gp, mx, vB, vC, vD, my, mz, co, mA, gq, mB, gr, mC, mD, mE int32
	var gs, mF, mG, vE, mH, mI, mJ, gt, mK, mL, bK, vF, d6, vG, vH, vI int32
	var mM, mN, bL, d7, d8, vJ, mO, mP, gu, mQ, mR, mS, mT, mU, gv, ar int32
	var gw, cp, bM, vK, mV, vL, mW, mX, vM, mY, d9, gx, mZ, m0, m1, vN int32
	var u, ea, aU, m2, gy, bN, m3, vO, vP, m4, gz, gA, gB, m5, vQ, vR int32
	var vS, vT, vU, gC, m6, vV, m7, eb, vW, vX, m8, vY, m9, vZ, gD, v0 int32
	var v1, v2, gE, v3, v4, na, nb, nc, v5, v, ec, aV, nd, gF, bO, ne int32
	var v6, v7, nf, gG, gH, gI, ng, v8, v9, wa, wb, wc, nh, ni, wd, nj int32
	var ed, we, wf, wg, wh, wi, nk, wj, wk, ee, wl, wm, ef, wn, wo, eg int32
	var wp, gJ, gK, gL, cq, nl, nm, k, F, G, wq, wr, ws, wt, wu, wv int32
	var ww, wx, wy, wz, nn, gM, no, eh, np, nq, wA, gN, x, as, at, wB int32
	var wC, nr, wD, wE, ns, nt, nu, wF, ei, wG int32
	var wH, N, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, bP, bQ, wR, nv, O float64
	var nw, nx, ny, nz, nA, nB, nC, nD, nE, wS, nF, H, nG, nH, nI, nJ float64
	var nK, nL, nM, nN, nO, wT, nP, nQ, wU, wV, wW, wX, nR, nS, nT, nU float64
	var nV, nW, nX, nY, nZ, wY, n0, n1, n2, n3, n4, n5, n6, n7, n8 float64
	var cr, ej, n9, oa, au, ek, ob, oc, el, wZ, od, w0, w1, w2, w3, w4 int64
	var w5, w6, w7, em, en, cs, w8, w9, xa, xb, xc, eo, oe, xd, xe, xf int64
	var xg, ep, xh, xi, xj, xk, xl, xm, xn, xo, of, aW, og, gO, xp, xq int64
	var oh, oi, xr, xs, eq, xt, xu, xv, xw, oj, ok, xx, ol, xy, xz, xA int64
	var xB, er, xC, xD, xE, xF, xG, xH, xI, xJ, om, gP, on, oo, gQ, xK int64
	var xL, op, oq, or, xM, xN, os, ot, gR, ou, gS, ov, ow, ox, gT, xO int64
	var oy, xP, gU, xQ, xR, oz, oA, oB, oC, oD, xS, xT, xU, oE, es, gV int64
	var oF, xV, xW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oL, oV, oW, oX, o6, pb, pz, pA, pB, pN, pX, p2, qd, qe, qf, qt
	_, _, _, _, _, _, _ = qu, qv, tF, tG, tH, uN, va
	et = 0
	oG = m.G0
	e = oG - 848
	m.G0 = e
	gW = e + 160
	base.MemoryFill(m, gW, et, int32(80))
	m.StepsLeft = b - 1
	oH = Fn7833(m, l0, l2, gW)
	a = m.M
	b = m.StepsLeft
	if oH != 0 {
		goto aS
	}
	ns = e
	nt = et
aT:
	m.G0 = ns + 848
	m.StepsLeft = b
	return nt
A:
	nu = 0
	wF = m.G0
	ei = wF - 16
	m.G0 = ei
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = nu
	*(*int32)(unsafe.Add(a, uint32(ei))) = nu
	m.StepsLeft = b - 1
	wG = Fn10873(m, 8584077, ei)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = wG
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	wH = *(*float64)(unsafe.Add(a, uint32(e)+160))
	N = float64(0)
	*(*float64)(unsafe.Add(a, uint32(e)+160)) = base.F64_add(wH, N)
	wI = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(e)+168)) = base.F64_add(wI, N)
	wJ = *(*float64)(unsafe.Add(a, uint32(e)+176))
	*(*float64)(unsafe.Add(a, uint32(e)+176)) = base.F64_add(wJ, N)
	wK = *(*float64)(unsafe.Add(a, uint32(e)+184))
	*(*float64)(unsafe.Add(a, uint32(e)+184)) = base.F64_add(wK, N)
	wL = *(*float64)(unsafe.Add(a, uint32(e)+192))
	*(*float64)(unsafe.Add(a, uint32(e)+192)) = base.F64_add(wL, N)
	wM = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(e)+200)) = base.F64_add(wM, N)
	wN = *(*float64)(unsafe.Add(a, uint32(e)+208))
	*(*float64)(unsafe.Add(a, uint32(e)+208)) = base.F64_add(wN, N)
	wO = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(e)+216)) = base.F64_add(wO, N)
	wP = *(*float64)(unsafe.Add(a, uint32(e)+224))
	*(*float64)(unsafe.Add(a, uint32(e)+224)) = base.F64_add(wP, N)
	wQ = *(*float64)(unsafe.Add(a, uint32(e)+232))
	*(*float64)(unsafe.Add(a, uint32(e)+232)) = base.F64_add(wQ, N)
	oI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(oI+120)))
	gX = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = gX
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 144
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = oJ
	ej = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = ej
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	gY = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = gY
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25524768
	gZ = e - -64
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = gZ
	g0 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oK
	oL = base.B2i32(cr&-4294967296 == ej)
	if cr&-4294967296 == ej {
		goto aU
	}
	P = base.I32_wrap_i64(cr)
aV:
	if cr&-4294967296 == ej {
		goto aW
	}
	eu = base.I32_wrap_i64(int64(uint64(cr) >> 32))
aX:
	ev = 4
	f = l0
	i = l1
	C = l3
	aX = l4
	c = e
	g1 = 0
	p = l0 + 24
	j = e + 344
	n = e + 264
	aY = P
	Z = 1
	ew = et
	y = e + 576
	z = e + 496
	Q = gX
	aZ = int32(uint32(P) >> 28)
	aa = l0 + 12
	R = gY
	a0 = int32(uint32(P) >> 8)
	a1 = int32(uint32(P) >> 12)
	a2 = int32(uint32(P) >> 16)
	I = g0
	a3 = int32(uint32(P&240) >> 4)
	a4 = eu
	a5 = int32(uint32(eu&240) >> (uint(ev) % 32))
	S = e + 577
	T = e + 265
	U = e + 345
	a6 = int32(uint32(P) >> 20)
	a7 = int32(uint32(P) >> 24)
	ab = e + 696
	ac = e + 624
	a8 = e + 232
	av = e + 720
	aw = e + 688
	ax = e + 376
	ad = gZ
	a9 = e + 680 | ev
	ba = e + 640
	bb = e + 424
	bc = e + 336 | ev
	bd = e + 684
	be = e + 152
	bf = e + 224
	bg = e + 216
	bh = e + 208
	bi = e + 200
	bj = e + 192
	bk = e + 184
	bl = e + 176
	bm = e + 168
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g1&1 == 0 {
		goto aZ
	}
	g = f
	bB = i
	dE = C
	fI = aX
	d = c
	ak = p
	cg = Q
	bC = aa
	dF = R
	kB = I
	w = ad
a0:
	tn = *(*int32)(unsafe.Add(a, uint32(bB)))
	oA = *(*int64)(unsafe.Add(a, uint32(tn+112)))
	if oA&-4294967296 != -523986010112 {
		goto a1
	}
a2:
	dG = 0
	m.StepsLeft = b - 1
	to = Fn10925(m, g, bB, 3, 25524808, 25524800)
	a = m.M
	b = m.StepsLeft
	if to == 0 {
		x = d
		as = dG
		at = w
		goto k
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bB)))
	oB = *(*int64)(unsafe.Add(a, uint32(kD+120)))
	kE = 16
	fJ = *(*int32)(unsafe.Add(a, uint32(kD+kE)))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	if tp&kE == 0 {
		goto a3
	}
	ch = fJ
a4:
	fK = 0
	tq = m.G0
	kG = 16
	aP = tq - kG
	m.G0 = aP
	kH = *(*int32)(unsafe.Add(a, uint32(ch)))
	if kH&kG == fK {
		goto a5
	}
	aQ = ch
	dH = kH
a6:
	if dH&1024 == 0 {
		goto a7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	kI = dI + 1
	m.StepsLeft = b - 1
	kJ = Fn1061(m, kI)
	a = m.M
	b = m.StepsLeft
	if kJ == 0 {
		goto a8
	}
	dJ = kJ
	kL = dH
a9:
	if dI != 0 {
		goto ba
	}
bb:
	ty = 0
	*(*uint8)(unsafe.Add(a, uint32(dJ+dI))) = uint8(ty)
	Y = dJ
B:
	m.G0 = aP + 16
	if Y == 0 {
		x = d
		as = dG
		at = w
		goto k
	}
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+680)) = kN
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	kO = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if base.B2i32(fO == kN)|base.B2i32(fO != kO) != 0 {
		fS = fO
		fT = kO
		goto ai
	}
	fP = Y + 1
	fQ = 8522473
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if dK == 0 {
		fS = dK
		fT = fR
		goto ai
	}
	kP = 1
	if dK == fR {
		fP = fP + kP
		fQ = fQ + kP
		goto bc
	}
	fS = dK
	fT = fR
ai:
	if fS-fT != 0 {
		goto bd
	}
	kQ = 8637602
be:
	if oB&-4294967296 == -523986010112 {
		goto bf
	}
	kR = base.I32_wrap_i64(int64(uint64(oB)>>40)) & 3
bg:
	tz = *(*int32)(unsafe.Add(a, uint32(kR<<2)+uint32(_consts[33])))
	m.StepsLeft = b - 1
	tA = Fn10790(m, kQ, 2, tz, d+680)
	a = m.M
	b = m.StepsLeft
	tB = *(*int32)(unsafe.Add(a, uint32(d)+680))
	if 0 < tB {
		goto bh
	}
	m.StepsLeft = b - 1
	ci = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci))) = tA
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	tC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(tC+112))) = base.I64_extend_i32_u(ci)
	tD = *(*int32)(unsafe.Add(a, uint32(bB)))
	kS = tD & -1048576
	tE = *(*int32)(unsafe.Add(a, uint32(kS)))
	if tE != 0 {
		cj = ci
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(kS)+32))
	tF = 48
	tG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+48))))
	tH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(al)+48)), base.Ui32(int32(24))))
	tI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+48))))
	tJ = *(*int32)(unsafe.Add(a, uint32(al)+60))
	if uint32(tI) < uint32(tJ) {
		cj = ci
		goto C
	}
	kT = *(*int32)(unsafe.Add(a, uint32(al)))
	kU = al + 60
	tK = *(*int32)(unsafe.Add(a, uint32(kT)+968))
	if tK != 0 {
		goto aj
	}
	kV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+48)))))
	tL = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	if kW == -1 {
		goto bi
	}
	fU = kW
bj:
	if uint32(kV) < uint32(fU) {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn3485(m, kT+832, al, 5, kV, fU)
	a = m.M
	b = m.StepsLeft
aj:
	cj = ci
C:
	oC = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+576)) = oC
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = dF
	kX = d + 584
	*(*int32)(unsafe.Add(a, uint32(d)+572)) = kX
	kY = d + 500
	*(*int32)(unsafe.Add(a, uint32(d)+488)) = kY
	*(*int64)(unsafe.Add(a, uint32(d)+492)) = oC
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = ak
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = dL
	tM = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = tM
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = dL
	*(*int32)(unsafe.Add(a, uint32(ak))) = d + 456
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = d + 472
	*(*int32)(unsafe.Add(a, uint32(d)+444)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = dL
	tN = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = tN
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = dL
	*(*int32)(unsafe.Add(a, uint32(bC))) = d + 432
	*(*int32)(unsafe.Add(a, uint32(d)+436)) = d + 444
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = cg
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = -523986010112
	tO = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = d + 416
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if tP != 0 {
		goto bk
	}
bl:
	*(*int64)(unsafe.Add(a, uint32(d)+344)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = dF
	ly = d + 352
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = ly
	lz = d + 268
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = lz
	*(*int64)(unsafe.Add(a, uint32(d)+260)) = 34359738368
	if dE != 0 {
		goto bm
	}
	oE = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+684)) = oE
	lA = d + 692
	*(*int32)(unsafe.Add(a, uint32(d)+680)) = lA
	lB = d + 644
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = lB
	*(*int64)(unsafe.Add(a, uint32(d)+636)) = oE
	f8 = d + 488
	am = d + 680
	an = d + 632
	f9 = 0
	lC = 1
	lD = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	if lD != 0 {
		goto bn
	}
	gd = f9
	ge = f9
	lQ = lC
bo:
	gf = 7
	es = base.I64_extend_i32_s(gd) * 100
	dW = base.I32_wrap_i64(es)
	uN = base.B2i32(base.I32_wrap_i64(int64(uint64(es)>>32)) != dW>>31)
	if base.I32_wrap_i64(int64(uint64(es)>>32)) != dW>>31 {
		goto bp
	}
	lR = 0
bq:
	if gd < 0 {
		goto br
	}
	lS = lR
bs:
	if lQ != 0 {
		goto bt
	}
	lT = 7
bu:
	if base.I32_wrap_i64(int64(uint64(es)>>32)) != dW>>31 {
		goto bv
	}
	gg = dW
bw:
	if base.B2i32(gg < 0)^base.B2i32(gg+ge < ge) != 0 {
		goto bx
	}
	lU = lT
by:
	dX = lU
ak:
	if dX&1 != 0 {
		d0 = dX
		goto al
	}
	uO = *(*int32)(unsafe.Add(a, uint32(d)+492))
	*(*int32)(unsafe.Add(a, uint32(d)+628)) = uO
	*(*int32)(unsafe.Add(a, uint32(d)+616)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+624)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+620)) = am
	lV = 0
	aT = d + 336
	ao = d + 616
	uP = m.G0
	ap = uP - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = lV
	uQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	uX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	uY = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	m.StepsLeft = b - 1
	dY = Fn10791(m, uR, uT, uV, uW, uX, uY, ap+12)
	a = m.M
	b = m.StepsLeft
	lW = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if lW == 15 {
		goto bz
	}
	gh = lW
bA:
	if gh == 7 {
		goto bB
	}
	lX = 5
bC:
	if 0 < gh {
		dZ = lX
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dY
	dZ = 0
am:
	m.G0 = ap + 16
	if dZ&1 == 0 {
		d0 = lV
		goto al
	}
	d0 = dZ
al:
	lY = *(*int32)(unsafe.Add(a, uint32(d)+632))
	if lB != lY {
		goto bD
	}
bE:
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+680))
	if lZ == lA {
		d1 = d0
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, lZ)
	a = m.M
	b = m.StepsLeft
	d1 = d0
an:
	if d1&1 != 0 {
		goto bF
	}
	aq = 0
	bH = *(*int32)(unsafe.Add(a, uint32(d)+340))
	E = *(*int32)(unsafe.Add(a, uint32(d)+344))
	if bH != 0 {
		goto bG
	}
	d2 = 2
bH:
	if uint32(E) <= 15 {
		goto bI
	}
	m.StepsLeft = b - 1
	vk = Fn330(m, d2, E)
	a = m.M
	b = m.StepsLeft
	if vk != 0 {
		goto D
	}
	if uint32(E) < 1073741823 {
		goto i
	}
	vl = *(*int32)(unsafe.Add(a, uint32(g)+160))
	mo = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = vl + mo
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	vm = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = vm - mo
	mp = aq
bJ:
	cm = mp
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+616)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+624)) = cm
	gl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d + 616
	*(*int32)(unsafe.Add(a, uint32(d)+620)) = gl
	if cm == 0 {
		gJ = gl
		gK = aq
		gL = ak
		goto ap
	}
	if dE == 0 {
		goto bK
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if d4 == 0 {
		goto bL
	}
	mq = d4 & 3
	d5 = 0
	mr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if 4 <= uint32(d4) {
		goto bM
	}
	mu = d5
	mv = d5
bN:
	mw = mu
	gp = mr + mv<<3
	mx = mq
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = *(*int32)(unsafe.Add(a, uint32(gp)))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(vC-4)))
	my = vD + mw
	mz = mx - 1
	if mz != 0 {
		mw = my
		gp = gp + 8
		mx = mz
		goto bO
	}
	co = my
aq:
	mA = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if mA == 0 {
		bL = co
		goto ar
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+256))
	mB = mA << 3
	gr = mB - 8
	mC = 24
	if gr&mC == mC {
		goto bP
	}
	mD = 3
	mE = co
	gs = gq
	mF = 0 - (int32(uint32(gr)>>(uint(mD)%32))+1)&mD
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = gs + 8
	vE = *(*int32)(unsafe.Add(a, uint32(gs)))
	mH = 1
	mI = mE + base.B2i32(vE == mH)
	mJ = mF + mH
	if mJ != 0 {
		mE = mI
		gs = mG
		mF = mJ
		goto bQ
	}
	gt = mI
	mK = mG
bR:
	if uint32(gr) < 24 {
		bL = gt
		goto ar
	}
	mL = gt
	bK = mK
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vF = *(*int32)(unsafe.Add(a, uint32(bK)))
	d6 = 1
	vG = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	vH = *(*int32)(unsafe.Add(a, uint32(bK+16)))
	vI = *(*int32)(unsafe.Add(a, uint32(bK+24)))
	mM = mL + base.B2i32(vF == d6) + base.B2i32(vG == d6) + base.B2i32(vH == d6) + base.B2i32(vI == d6)
	mN = bK + 32
	if mN != gq+mB {
		mL = mM
		bK = mN
		goto bS
	}
	bL = mM
ar:
	d7 = 0
	m.StepsLeft = b - 1
	d8 = Fn1181(m, g, bL, d7, d7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = d8
	vJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + 244
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = vJ
	if d8 == d7 {
		ed = d7
		goto E
	}
	mO = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(mO-12)))
	if uint32(mP) < uint32(bL) {
		goto bT
	}
bU:
	mS = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if mS != 0 {
		goto bV
	}
bW:
	xW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+252)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = xW | -498216206336
	ed = 1
E:
	we = *(*int32)(unsafe.Add(a, uint32(d)+244))
	wf = *(*int32)(unsafe.Add(a, uint32(d)+248))
	*(*int32)(unsafe.Add(a, uint32(we))) = wf
	wg = *(*int32)(unsafe.Add(a, uint32(d)+616))
	wh = *(*int32)(unsafe.Add(a, uint32(d)+620))
	gJ = wh
	gK = ed
	gL = wg
ap:
	*(*int32)(unsafe.Add(a, uint32(gL))) = gJ
	cq = gK
F:
	nl = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if lz != nl {
		goto bX
	}
bY:
	nm = *(*int32)(unsafe.Add(a, uint32(d)+340))
	if nm == ly {
		k = d
		F = cq
		G = w
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, nm)
	a = m.M
	b = m.StepsLeft
	k = d
	F = cq
	G = w
f:
	wq = *(*int32)(unsafe.Add(a, uint32(k)+416))
	wr = *(*int32)(unsafe.Add(a, uint32(k)+420))
	*(*int32)(unsafe.Add(a, uint32(wq))) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(k)+432))
	wt = *(*int32)(unsafe.Add(a, uint32(k)+436))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wt
	wu = *(*int32)(unsafe.Add(a, uint32(k)+444))
	wv = *(*int32)(unsafe.Add(a, uint32(k)+448))
	*(*int32)(unsafe.Add(a, uint32(wu))) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(k)+456))
	wx = *(*int32)(unsafe.Add(a, uint32(k)+460))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(k)+472))
	wz = *(*int32)(unsafe.Add(a, uint32(k)+476))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wz
	nn = *(*int32)(unsafe.Add(a, uint32(k)+488))
	if kY != nn {
		goto bZ
	}
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(k)+572))
	no = *(*int32)(unsafe.Add(a, uint32(k)+576))
	if no != 0 {
		goto b1
	}
	gN = gM
b2:
	if gN == kX {
		x = k
		as = F
		at = G
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, gN)
	a = m.M
	b = m.StepsLeft
	x = k
	as = F
	at = G
k:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 25524768
	wB = *(*int32)(unsafe.Add(a, uint32(x)+28))
	wC = *(*int32)(unsafe.Add(a, uint32(x)+32))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wC
	nr = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if at != nr {
		goto b3
	}
b4:
	wD = *(*int32)(unsafe.Add(a, uint32(x)+144))
	wE = *(*int32)(unsafe.Add(a, uint32(x)+148))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wE
	ns = x
	nt = as
	goto aT
aU:
	P = 572662306
	goto aV
aW:
	eu = 34
	goto aX
b5:
	wo = m.G0
	eg = wo - 16
	m.G0 = eg
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(eg))) = c0
	m.StepsLeft = b - 1
	wp = Fn10873(m, 8584077, eg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = wp
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	V = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[34])))
	ct = V - 2
	switch ct {
	case 0:
		D = aY
		goto d
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	case 5:
		goto ca
	case 6:
		goto cb
	case 7:
		goto cc
	case 8:
		goto cd
	case 9:
		goto ce
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8585902
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g2 = 1
	ex = int32(uint32(D)>>(uint(g2)%32)) & 7
	if uint32(ex-3) <= uint32(g2) {
		goto cf
	}
	hj = 1
	switch ct - hj {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	case 4:
		goto ck
	case 5:
		eB = bh
		goto G
	case 6:
		goto cl
	case 7:
		goto cm
	case 8:
		goto cn
	default:
		az = c + 160
	}
l:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = em
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = em
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = em
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = em
	wU = *(*float64)(unsafe.Add(a, uint32(az)))
	*(*float64)(unsafe.Add(a, uint32(c)+336)) = wU
	eE = 0
	hm = base.B2i32(uint32(V-8) < 3)
co:
	if D&hj != 0 {
		goto as
	}
	wW = *(*float64)(unsafe.Add(a, uint32(c)+336))
	if base.F64_ne(wW, float64(0)) != 0 {
		goto as
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if o7 == 0 {
		b5 = f
		b6 = i
		b7 = C
		b8 = aX
		b9 = c
		c1 = eE
		ca = p
		c2 = j
		c3 = n
		c4 = aY
		c5 = Z
		c6 = y
		c7 = z
		cb = Q
		c8 = aZ
		cc = aa
		cd = R
		c9 = a0
		da = a1
		db = a2
		ce = I
		dc = a3
		dd = a4
		de = a5
		df = S
		dg = T
		dh = U
		di = a6
		dj = a7
		dk = ab
		dl = ac
		dm = a8
		dn = av
		do = aw
		dp = ax
		cf = ad
		dq = a9
		dr = ba
		ds = bb
		dt = bc
		du = bd
		dv = be
		dw = bf
		dx = bg
		dy = bh
		dz = bi
		dA = bj
		dB = bk
		dC = bl
		dD = bm
		goto H
	}
as:
	if Z != 0 {
		goto cp
	}
	oe = *(*int64)(unsafe.Add(a, uint32(c)+336))
	n0 = base.F64_reinterpret_i64(oe)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if base.B2i32(hn == 45)|base.B2i32(oe < 0) == 0 {
		goto cq
	}
	if hn == 0 {
		goto cr
	}
	xh = *(*int64)(unsafe.Add(a, uint32(U)+23))
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = xk
	n1 = float64(0)
cs:
	n2 = n1
	ho = 0
ct:
	xl = *(*int64)(unsafe.Add(a, uint32(c)+680))
	*(*int64)(unsafe.Add(a, uint32(j))) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(c)+703))
	*(*int64)(unsafe.Add(a, uint32(j)+23)) = xo
	*(*float64)(unsafe.Add(a, uint32(c)+336)) = n2
	*(*uint8)(unsafe.Add(a, uint32(c)+375)) = uint8(ho)
a:
	pa = *(*int32)(unsafe.Add(a, uint32(i)))
	hp = pa + 16
	hq = V << 3
	of = *(*int64)(unsafe.Add(a, uint32(hp+hq)))
	if of&-4294967296 != -523986010112 {
		goto cu
	}
cv:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = cw
	*(*int64)(unsafe.Add(a, uint32(c)+756)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 3
	base.MemoryFill(m, bd, cw, int32(69))
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = cw
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = 25769803777
	if hm == cw {
		goto at
	}
	aW = *(*int64)(unsafe.Add(a, uint32(hp)+104))
	pb = base.B2i32(aW&-4294967296 == -523986010112)
	if aW&-4294967296 == -523986010112 {
		goto cw
	}
	eF = base.I32_wrap_i64(int64(uint64(aW) >> 32))
cx:
	if aW&-4294967296 == -523986010112 {
		goto cy
	}
	hs = int32(uint32(base.I32_wrap_i64(aW)) >> 28)
cz:
	switch V - 9 {
	case 0:
		goto cA
	case 1:
		goto cB
	default:
		eG = hs
	}
au:
	if eG&14 != 6 {
		goto at
	}
	og = 38654705664
	if aW&-4294967296 == -523986010112 {
		gO = og
		goto av
	}
	ht = base.I32_wrap_i64(int64(uint64(aW)>>42)) & 15
	if ht == 0 {
		gO = og
		goto av
	}
	gO = base.I64_extend_i32_u(ht-1) & 255 * 4294967297
av:
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = 3
	pc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+712)) = uint8(pc)
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = gO
at:
	if 3 <= uint32(ex) {
		goto cC
	}
	pd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+748)) = uint8(pd)
	hu = 2
	pe = *(*int32)(unsafe.Add(a, uint32(ex<<(uint(hu)%32))+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = pe
	xp = *(*int64)(unsafe.Add(a, uint32(ct<<3)+uint32(_consts[36])))
	xq = int64(*(*uint32)(unsafe.Add(a, uint32(ct<<(uint(hu)%32))+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = xp | xq
	pf = m.G0
	h = pf - 128
	m.G0 = h
	m.StepsLeft = b - 1
	pg = Fn7478(m, f, i)
	a = m.M
	b = m.StepsLeft
	if pg != 0 {
		goto cD
	}
	af = 0
cE:
	m.G0 = h + 128
	if af == 0 {
		goto aw
	}
	pw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(pw+hq+16))) = base.I64_extend_i32_u(af)
	px = *(*int32)(unsafe.Add(a, uint32(i)))
	hz = px & -1048576
	py = *(*int32)(unsafe.Add(a, uint32(hz)))
	if py != 0 {
		bo = af
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(hz)+32))
	pz = 48
	pA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+48))))
	pB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(W)+48)), base.Ui32(int32(972))))
	pC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+48))))
	hA = *(*int32)(unsafe.Add(a, uint32(W)+60))
	if uint32(pC) < uint32(hA) {
		bo = af
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(W)))
	pD = *(*int32)(unsafe.Add(a, uint32(hB)+968))
	if pD != 0 {
		bo = af
		goto r
	}
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+48))))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+68))
	if hD == -1 {
		goto cF
	}
	eI = hD
cG:
	if uint32(hC) < uint32(eI) {
		bo = af
		goto r
	}
	X = hB + 832
	pE = 5
	pF = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(pF+172)))
	pG = *(*int32)(unsafe.Add(a, uint32(eJ)+112))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+968))
	if pH != 0 {
		goto I
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	hE = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+2349)) = uint16(hE)
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+2348)) = uint8(hF)
	*(*uint8)(unsafe.Add(a, uint32(X)+2351)) = uint8(hE)
	*(*int64)(unsafe.Add(a, uint32(X)+2340)) = base.I64_extend_i32_u(hC) | base.I64_extend_i32_u(eI)<<32
	if pI == hF {
		goto cH
	}
	pZ = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+2316)) = uint8(pZ)
	p0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+3196))))
	if p0 != 99 {
		goto I
	}
cI:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X)+3196)), uint32(pE))
	p1 = *(*int32)(unsafe.Add(a, uint32(X)))
	eO = *(*int32)(unsafe.Add(a, uint32(p1)+68))
	p2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eO)+1260)), base.Ui32(int32(2))))
	p3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eO)+1276)), uint32(p3))
	m.StepsLeft = b - 1
	Fn7353(m, eO)
	a = m.M
	b = m.StepsLeft
I:
	bo = af
r:
	m.StepsLeft = b - 1
	p4 = Fn7477(m, f, bo, V, c+336, C, be)
	a = m.M
	b = m.StepsLeft
	if p4 == 0 {
		goto aw
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	xs = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(p5+p6<<3))) = xs
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p7 + 1
	b5 = f
	b6 = i
	b7 = C
	b8 = aX
	b9 = c
	c1 = eE
	ca = p
	c2 = j
	c3 = n
	c4 = aY
	c5 = 0
	c6 = y
	c7 = z
	cb = Q
	c8 = aZ
	cc = aa
	cd = R
	c9 = a0
	da = a1
	db = a2
	ce = I
	dc = a3
	dd = a4
	de = a5
	df = S
	dg = T
	dh = U
	di = a6
	dj = a7
	dk = ab
	dl = ac
	dm = a8
	dn = av
	do = aw
	dp = ax
	cf = ad
	dq = a9
	dr = ba
	ds = bb
	dt = bc
	du = bd
	dv = be
	dw = bf
	dx = bg
	dy = bh
	dz = bi
	dA = bj
	dB = bk
	dC = bl
	dD = bm
H:
	kA = ew + 4
	if kA != 40 {
		f = b5
		i = b6
		C = b7
		aX = b8
		c = b9
		g1 = c1
		p = ca
		j = c2
		n = c3
		aY = c4
		Z = c5
		ew = kA
		y = c6
		z = c7
		Q = cb
		aZ = c8
		aa = cc
		R = cd
		a0 = c9
		a1 = da
		a2 = db
		I = ce
		a3 = dc
		a4 = dd
		a5 = de
		S = df
		T = dg
		U = dh
		a6 = di
		a7 = dj
		ab = dk
		ac = dl
		a8 = dm
		av = dn
		aw = do
		ax = dp
		ad = cf
		a9 = dq
		ba = dr
		bb = ds
		bc = dt
		bd = du
		be = dv
		bf = dw
		bg = dx
		bh = dy
		bi = dz
		bj = dA
		bk = dB
		bl = dC
		bm = dD
		goto aY
	}
	g = b5
	bB = b6
	dE = b7
	fI = b8
	d = b9
	ak = ca
	cg = cb
	bC = cc
	dF = cd
	kB = ce
	w = cf
	goto a0
b6:
	D = a3
	goto d
ce:
	D = a5
	goto d
cd:
	D = a4
	goto d
cc:
	D = aZ
	goto d
cb:
	D = a7
	goto d
ca:
	D = a6
	goto d
b9:
	D = a2
	goto d
b8:
	D = a1
	goto d
b7:
	D = a0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25524788
	tg = *(*int32)(unsafe.Add(a, uint32(c)+340))
	th = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(tg))) = th
	ky = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if ax != ky {
		goto cJ
	}
cK:
	ti = *(*int32)(unsafe.Add(a, uint32(c)+616))
	tj = *(*int32)(unsafe.Add(a, uint32(c)+620))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tj
	if bA == 0 {
		goto cL
	}
	kz = 1
	oz = *(*int64)(unsafe.Add(a, uint32(c)+152))
	if oz&-4294967296 == -523986010112 {
		b5 = f
		b6 = i
		b7 = C
		b8 = aX
		b9 = c
		c1 = kz
		ca = p
		c2 = j
		c3 = n
		c4 = aY
		c5 = Z
		c6 = y
		c7 = z
		cb = Q
		c8 = aZ
		cc = aa
		cd = R
		c9 = a0
		da = a1
		db = a2
		ce = I
		dc = a3
		dd = a4
		de = a5
		df = S
		dg = T
		dh = U
		di = a6
		dj = a7
		dk = ab
		dl = ac
		dm = a8
		dn = av
		do = aw
		dp = ax
		cf = ad
		dq = a9
		dr = ba
		ds = bb
		dt = bc
		du = bd
		dv = be
		dw = bf
		dx = bg
		dy = bh
		dz = bi
		dA = bj
		dB = bk
		dC = bl
		dD = bm
		goto H
	}
	tk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(tk+tl<<3))) = oz
	tm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = tm + 1
	b5 = f
	b6 = i
	b7 = C
	b8 = aX
	b9 = c
	c1 = kz
	ca = p
	c2 = j
	c3 = n
	c4 = aY
	c5 = Z
	c6 = y
	c7 = z
	cb = Q
	c8 = aZ
	cc = aa
	cd = R
	c9 = a0
	da = a1
	db = a2
	ce = I
	dc = a3
	dd = a4
	de = a5
	df = S
	dg = T
	dh = U
	di = a6
	dj = a7
	dk = ab
	dl = ac
	dm = a8
	dn = av
	do = aw
	dp = ax
	cf = ad
	dq = a9
	dr = ba
	ds = bb
	dt = bc
	du = bd
	dv = be
	dw = bf
	dx = bg
	dy = bh
	dz = bi
	dA = bj
	dB = bk
	dC = bl
	dD = bm
	goto H
J:
	if ey != 0 {
		goto cM
	}
	qC = *(*int32)(unsafe.Add(a, uint32(c)+360))
	eS = qC
cN:
	if uint32(eS) <= 1 {
		goto cO
	}
	qE = *(*int32)(unsafe.Add(a, uint32(i)))
	op = *(*int64)(unsafe.Add(a, uint32(qE+128)))
	if op&-4294967296 != -523986010112 {
		goto cP
	}
cQ:
	m.StepsLeft = b - 1
	qF = Fn10925(m, f, i, 3, 25524808, 25524800)
	a = m.M
	b = m.StepsLeft
	if qF == 0 {
		goto K
	}
	qG = *(*int32)(unsafe.Add(a, uint32(i)))
	ij = 16
	eT = *(*int32)(unsafe.Add(a, uint32(qG+ij)))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if qH&ij == 0 {
		goto cR
	}
	bS = eT
cS:
	eU = 0
	qI = m.G0
	il = 16
	aC = qI - il
	m.G0 = aC
	im = *(*int32)(unsafe.Add(a, uint32(bS)))
	if im&il == eU {
		goto cT
	}
	aD = bS
	cA = im
cU:
	if cA&1024 == 0 {
		goto cV
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	in = cB + 1
	m.StepsLeft = b - 1
	io = Fn1061(m, in)
	a = m.M
	b = m.StepsLeft
	if io == 0 {
		goto cW
	}
	cC = io
	iq = cA
cX:
	if cB != 0 {
		goto cY
	}
cZ:
	qQ = 0
	*(*uint8)(unsafe.Add(a, uint32(cC+cB))) = uint8(qQ)
	aE = cC
L:
	m.G0 = aC + 16
	if aE == 0 {
		goto K
	}
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	oq = *(*int64)(unsafe.Add(a, uint32(is+24)))
	it = base.I32_wrap_i64(oq)
	if oq&-4294967296 != -523986010112 {
		goto c0
	}
	eY = 0
c1:
	qR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[29])))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+316))
	if eY == qT {
		goto c2
	}
	if eY != 0 {
		cF = it
		goto ax
	}
	b1 = 0
x:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	fo = b1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = fo
	sf = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = sf
	cS = 0
	if fo == cS {
		aO = cS
		goto n
	}
	if C != 0 {
		goto c4
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if kp == 0 {
		goto A
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	kq = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = kq
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 632
	kr = c + 680
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = kr
	if kp != 1 {
		goto c5
	}
	kv = p
	kw = kq
	kx = kr
c6:
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = base.I64_extend_i32_u(kw) | -489626271744
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+680))
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+684))
	*(*int32)(unsafe.Add(a, uint32(s8))) = s9
	aO = 1
n:
	te = *(*int32)(unsafe.Add(a, uint32(c)+416))
	tf = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(te))) = tf
	bA = aO
	goto m
b:
	p8 = m.G0
	L = p8 - 112
	m.G0 = L
	hR = *(*int32)(unsafe.Add(a, uint32(i)))
	oj = *(*int64)(unsafe.Add(a, uint32(hR+72)))
	if oj&-4294967296 != -523986010112 {
		goto c7
	}
c8:
	ok = *(*int64)(unsafe.Add(a, uint32(hR+16)+104))
	*(*int64)(unsafe.Add(a, uint32(L)+92)) = 0
	hT = 0
	base.MemoryFill(m, L+12, hT, int32(73))
	*(*int32)(unsafe.Add(a, uint32(L)+108)) = hT
	*(*int64)(unsafe.Add(a, uint32(L)+100)) = 25769803777
	if ok&-4294967296 == -523986010112 {
		goto c9
	}
	hU = base.I32_wrap_i64(ok)
da:
	if int32(uint32(hU)>>20)&14 == 8 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = 3
	hV = 0
	m.StepsLeft = b - 1
	aA = Fn7476(m, f, i, L+12)
	a = m.M
	b = m.StepsLeft
	if aA == hV {
		h1 = hV
		goto dd
	}
	qa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(qa+72))) = base.I64_extend_i32_u(aA)
	qb = *(*int32)(unsafe.Add(a, uint32(i)))
	hW = qb & -1048576
	qc = *(*int32)(unsafe.Add(a, uint32(hW)))
	if qc != 0 {
		bp = aA
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(hW)+32))
	qd = 48
	qe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+48))))
	qf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ah)+48)), base.Ui32(int32(972))))
	qg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+48))))
	hX = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	if uint32(qg) < uint32(hX) {
		bp = aA
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ah)))
	qh = *(*int32)(unsafe.Add(a, uint32(hY)+968))
	if qh != 0 {
		bp = aA
		goto s
	}
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+48))))
	h0 = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	if h0 == -1 {
		goto de
	}
	eP = h0
df:
	if uint32(hZ) < uint32(eP) {
		bp = aA
		goto s
	}
	m.StepsLeft = b - 1
	Fn3485(m, hY+832, ah, 5, hZ, eP)
	a = m.M
	b = m.StepsLeft
	bp = aA
s:
	m.StepsLeft = b - 1
	qi = Fn7477(m, f, bp, 7, c+256, C, ac)
	a = m.M
	b = m.StepsLeft
	h1 = qi
dd:
	m.G0 = L + 112
	if h1 == 0 {
		goto dg
	}
	qj = *(*int32)(unsafe.Add(a, uint32(c)+356))
	qk = *(*int32)(unsafe.Add(a, uint32(c)+360))
	xx = *(*int64)(unsafe.Add(a, uint32(c)+624))
	*(*int64)(unsafe.Add(a, uint32(qj+qk<<3))) = xx
	ql = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ql + 1
	eQ = 0
	goto J
ay:
	xt = *(*int64)(unsafe.Add(a, uint32(c)+680))
	*(*int64)(unsafe.Add(a, uint32(n))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(c)+703))
	*(*int64)(unsafe.Add(a, uint32(n)+23)) = xw
	*(*float64)(unsafe.Add(a, uint32(c)+256)) = n5
	*(*uint8)(unsafe.Add(a, uint32(c)+295)) = uint8(hQ)
	goto b
az:
	n5 = n4
	hQ = 0
	goto ay
aA:
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = eq
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = eq
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = eq
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = eq
	n4 = base.F64_abs(n3)
	goto az
cf:
	oM = *(*int32)(unsafe.Add(a, uint32(i)))
	n9 = *(*int64)(unsafe.Add(a, uint32(oM+120)))
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = Q
	oN = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c + 616
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = oN
	oa = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = oa
	oO = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 3
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = g3
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25524788
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = oO
	au = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = au
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = au
	bP = *(*float64)(unsafe.Add(a, uint32(c)+192))
	*(*float64)(unsafe.Add(a, uint32(c)+488)) = bP
	*(*int64)(unsafe.Add(a, uint32(n))) = au
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = au
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(c)+256)) = bQ
	m.StepsLeft = b - 1
	Fn7474(m, c+568, c+160, 8)
	a = m.M
	b = m.StepsLeft
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if n9&-4294967296 == oa {
		goto dh
	}
	cu = base.I32_wrap_i64(n9)
di:
	wR = *(*float64)(unsafe.Add(a, uint32(c)+568))
	nv = float64(0)
	ey = base.B2i32(oP|cu&16777216 != 0) | base.F64_ne(wR, nv)
	g4 = 6
	ez = (int32(uint32(cu&65536)>>16) | base.F64_ne(bP, nv)) & base.B2i32(V == g4)
	if V&-2 == g4 {
		goto dj
	}
	cv = g3
dk:
	if (ey|(ez|cv))&1 == 0 {
		goto dl
	}
	if ez == 0 {
		goto dm
	}
	g5 = cv
dn:
	if Z != 0 {
		goto do
	}
	if base.I64_reinterpret_f64(bP) < 0 {
		goto dp
	}
	nF = bP
dq:
	H = nF
e:
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ek
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ek
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ek
	*(*int64)(unsafe.Add(a, uint32(z))) = ek
	*(*float64)(unsafe.Add(a, uint32(c)+488)) = H
c:
	oQ = m.G0
	J = oQ - 112
	m.G0 = J
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	ob = *(*int64)(unsafe.Add(a, uint32(g6+64)))
	if ob&-4294967296 != -523986010112 {
		goto dr
	}
ds:
	oc = *(*int64)(unsafe.Add(a, uint32(g6+16)+104))
	*(*int64)(unsafe.Add(a, uint32(J)+92)) = 0
	g8 = 0
	base.MemoryFill(m, J+12, g8, int32(73))
	*(*int32)(unsafe.Add(a, uint32(J)+108)) = g8
	*(*int64)(unsafe.Add(a, uint32(J)+100)) = 25769803777
	if oc&-4294967296 == -523986010112 {
		goto dt
	}
	g9 = base.I32_wrap_i64(oc)
du:
	if int32(uint32(g9)>>16)&14 == 8 {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = 3
	ha = 0
	m.StepsLeft = b - 1
	ay = Fn7476(m, f, i, J+12)
	a = m.M
	b = m.StepsLeft
	if ay == ha {
		hg = ha
		goto dx
	}
	oS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(oS+64))) = base.I64_extend_i32_u(ay)
	oT = *(*int32)(unsafe.Add(a, uint32(i)))
	hb = oT & -1048576
	oU = *(*int32)(unsafe.Add(a, uint32(hb)))
	if oU != 0 {
		bn = ay
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(hb)+32))
	oV = 48
	oW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+48))))
	oX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ae)+48)), base.Ui32(int32(972))))
	oY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+48))))
	hc = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	if uint32(oY) < uint32(hc) {
		bn = ay
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ae)))
	oZ = *(*int32)(unsafe.Add(a, uint32(hd)+968))
	if oZ != 0 {
		bn = ay
		goto t
	}
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+48))))
	hf = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	if hf == -1 {
		goto dy
	}
	eA = hf
dz:
	if uint32(he) < uint32(eA) {
		bn = ay
		goto t
	}
	m.StepsLeft = b - 1
	Fn3485(m, hd+832, ae, 5, he, eA)
	a = m.M
	b = m.StepsLeft
	bn = ay
t:
	m.StepsLeft = b - 1
	o0 = Fn7477(m, f, bn, 6, c+488, C, ac)
	a = m.M
	b = m.StepsLeft
	hg = o0
dx:
	m.G0 = J + 112
	if hg != 0 {
		goto dA
	}
	bA = 0
	goto m
dB:
	w4 = *(*int64)(unsafe.Add(a, uint32(T)+23))
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = w7
	n4 = float64(0)
	goto az
aB:
	w0 = *(*int64)(unsafe.Add(a, uint32(n)+23))
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = w3
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+295)))
	n5 = nQ
	hQ = o4
	goto ay
dC:
	if base.I64_reinterpret_f64(bQ) < 0 {
		n3 = bQ
		goto aA
	}
	nQ = bQ
	goto aB
dA:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	wZ = *(*int64)(unsafe.Add(a, uint32(c)+624))
	*(*int64)(unsafe.Add(a, uint32(o1+o2<<3))) = wZ
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = o3 + 1
	hh = 0
	if g5 == hh {
		eQ = hh
		goto J
	}
	od = *(*int64)(unsafe.Add(a, uint32(c)+256))
	nP = base.F64_reinterpret_i64(od)
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+264)))
	if base.B2i32(hi != 45)&base.B2i32(0 <= od) != 0 {
		nQ = nP
		goto aB
	}
	if hi != 0 {
		goto dB
	}
	n3 = nP
	goto aA
dm:
	if cv == 0 {
		eQ = Z
		goto J
	}
	if Z == 0 {
		goto dC
	}
	if base.F64_ne(bQ, float64(0)) != 0 {
		goto b
	}
	nG = *(*float64)(unsafe.Add(a, uint32(c)+160))
	if base.F64_lt(nG, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nG, float64(0)) != 0 {
		goto b
	}
	nH = *(*float64)(unsafe.Add(a, uint32(c)+168))
	if base.F64_lt(nH, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nH, float64(0)) != 0 {
		goto b
	}
	nI = *(*float64)(unsafe.Add(a, uint32(c)+176))
	if base.F64_lt(nI, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nI, float64(0)) != 0 {
		goto b
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(c)+184))
	if base.F64_lt(nJ, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nJ, float64(0)) != 0 {
		goto b
	}
	nK = *(*float64)(unsafe.Add(a, uint32(c)+192))
	if base.F64_lt(nK, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nK, float64(0)) != 0 {
		goto b
	}
	nL = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_lt(nL, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nL, float64(0)) != 0 {
		goto b
	}
	nM = *(*float64)(unsafe.Add(a, uint32(c)+208))
	if base.F64_lt(nM, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nM, float64(0)) != 0 {
		goto b
	}
	nN = *(*float64)(unsafe.Add(a, uint32(c)+216))
	if base.F64_lt(nN, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nN, float64(0)) != 0 {
		goto b
	}
	nO = *(*float64)(unsafe.Add(a, uint32(c)+224))
	if base.F64_lt(nO, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(nO, float64(0)) != 0 {
		goto b
	}
	wT = *(*float64)(unsafe.Add(a, uint32(c)+232))
	if base.F64_lt(wT, float64(0)) == 0 {
		goto b
	}
g:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = el
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = el
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = el
	*(*int64)(unsafe.Add(a, uint32(n))) = el
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = int64(-9223372036854775807 - 1)
	goto b
dh:
	cu = 572662306
	goto di
dj:
	if ey&ez != 0 {
		g5 = 1
		goto dn
	}
	cv = int32(uint32(cu&1048576)>>20) | base.F64_ne(bQ, float64(0))
	goto dk
dl:
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = -523986010112
	bA = 1
	goto m
do:
	if base.F64_ne(bP, float64(0)) != 0 {
		goto c
	}
	O = math.Float64frombits(uint64(0x8000000000000000))
	nw = *(*float64)(unsafe.Add(a, uint32(c)+160))
	if base.F64_lt(nw, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nw, float64(0)) != 0 {
		goto c
	}
	nx = *(*float64)(unsafe.Add(a, uint32(c)+168))
	if base.F64_lt(nx, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nx, float64(0)) != 0 {
		goto c
	}
	ny = *(*float64)(unsafe.Add(a, uint32(c)+176))
	if base.F64_lt(ny, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(ny, float64(0)) != 0 {
		goto c
	}
	nz = *(*float64)(unsafe.Add(a, uint32(c)+184))
	if base.F64_lt(nz, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nz, float64(0)) != 0 {
		goto c
	}
	nA = *(*float64)(unsafe.Add(a, uint32(c)+192))
	if base.F64_lt(nA, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nA, float64(0)) != 0 {
		goto c
	}
	nB = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_lt(nB, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nB, float64(0)) != 0 {
		goto c
	}
	nC = *(*float64)(unsafe.Add(a, uint32(c)+208))
	if base.F64_lt(nC, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nC, float64(0)) != 0 {
		goto c
	}
	nD = *(*float64)(unsafe.Add(a, uint32(c)+216))
	if base.F64_lt(nD, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nD, float64(0)) != 0 {
		goto c
	}
	nE = *(*float64)(unsafe.Add(a, uint32(c)+224))
	if base.F64_lt(nE, float64(0)) != 0 {
		H = O
		goto e
	}
	if base.F64_gt(nE, float64(0)) != 0 {
		goto c
	}
	wS = *(*float64)(unsafe.Add(a, uint32(c)+232))
	if base.F64_lt(wS, float64(0)) != 0 {
		H = O
		goto e
	}
	goto c
dp:
	nF = base.F64_abs(bP)
	goto dq
dr:
	g7 = base.I32_wrap_i64(ob)
	if g7 != 0 {
		bn = g7
		goto t
	}
	goto ds
dt:
	g9 = 572662306
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = 2
	oR = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+52)) = uint8(oR)
	goto dw
dy:
	eA = hc
	goto dz
G:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = en
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = en
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = en
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = en
	wV = *(*float64)(unsafe.Add(a, uint32(eB)))
	*(*float64)(unsafe.Add(a, uint32(c)+336)) = wV
	o5 = *(*int32)(unsafe.Add(a, uint32(i)))
	cs = *(*int64)(unsafe.Add(a, uint32(o5+120)))
	o6 = base.B2i32(cs&-4294967296 == -523986010112)
	if cs&-4294967296 == -523986010112 {
		goto dD
	}
	eC = base.I32_wrap_i64(int64(uint64(cs) >> 32))
dE:
	if cs&-4294967296 == -523986010112 {
		goto dF
	}
	hk = int32(uint32(base.I32_wrap_i64(cs)) >> 28)
dG:
	switch V - 9 {
	case 0:
		goto dH
	case 1:
		goto dI
	default:
		eD = hk
	}
aC:
	if eD&14 != 6 {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn7474(m, c+680, c+160, V)
	a = m.M
	b = m.StepsLeft
	w8 = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(c)+680))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = xc
	hl = 1
dK:
	eE = hl
	hm = 1
	goto co
cl:
	eB = bg
	goto G
cn:
	az = a8
	goto l
cm:
	eB = bf
	goto G
ck:
	az = bi
	goto l
cj:
	az = bj
	goto l
ci:
	az = bk
	goto l
ch:
	az = bl
	goto l
cg:
	az = bm
	goto l
dD:
	eC = 34
	goto dE
dF:
	hk = 2
	goto dG
dI:
	eD = int32(uint32(eC&240) >> 4)
	goto aC
dH:
	eD = eC
	goto aC
dJ:
	hl = 0
	goto dK
cp:
	wX = *(*float64)(unsafe.Add(a, uint32(c)+336))
	if base.F64_ne(wX, float64(0)) != 0 {
		goto a
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if o8 != 0 {
		goto a
	}
	nR = *(*float64)(unsafe.Add(a, uint32(c)+160))
	if base.F64_lt(nR, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nR, float64(0)) != 0 {
		goto a
	}
	nS = *(*float64)(unsafe.Add(a, uint32(c)+168))
	if base.F64_lt(nS, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nS, float64(0)) != 0 {
		goto a
	}
	nT = *(*float64)(unsafe.Add(a, uint32(c)+176))
	if base.F64_lt(nT, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nT, float64(0)) != 0 {
		goto a
	}
	nU = *(*float64)(unsafe.Add(a, uint32(c)+184))
	if base.F64_lt(nU, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nU, float64(0)) != 0 {
		goto a
	}
	nV = *(*float64)(unsafe.Add(a, uint32(c)+192))
	if base.F64_lt(nV, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nV, float64(0)) != 0 {
		goto a
	}
	nW = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_lt(nW, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nW, float64(0)) != 0 {
		goto a
	}
	nX = *(*float64)(unsafe.Add(a, uint32(c)+208))
	if base.F64_lt(nX, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nX, float64(0)) != 0 {
		goto a
	}
	nY = *(*float64)(unsafe.Add(a, uint32(c)+216))
	if base.F64_lt(nY, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nY, float64(0)) != 0 {
		goto a
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(c)+224))
	if base.F64_lt(nZ, float64(0)) != 0 {
		goto h
	}
	if base.F64_gt(nZ, float64(0)) != 0 {
		goto a
	}
	wY = *(*float64)(unsafe.Add(a, uint32(c)+232))
	if base.F64_lt(wY, float64(0)) == 0 {
		goto a
	}
h:
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eo
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eo
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = eo
	*(*int64)(unsafe.Add(a, uint32(j))) = eo
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = int64(-9223372036854775807 - 1)
	goto a
cq:
	xd = *(*int64)(unsafe.Add(a, uint32(j)+23))
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = xg
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+375)))
	n2 = n0
	ho = o9
	goto ct
cr:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = ep
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = ep
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = ep
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = ep
	n1 = base.F64_abs(n0)
	goto cs
aw:
	x = c
	as = 0
	at = ad
	goto k
cC:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601231
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	hr = base.I32_wrap_i64(of)
	if hr != 0 {
		bo = hr
		goto r
	}
	goto cv
cw:
	eF = 34
	goto cx
cy:
	hs = 2
	goto cz
cB:
	eG = int32(uint32(eF&240) >> 4)
	goto au
cA:
	eG = eF
	goto au
cD:
	ph = *(*int32)(unsafe.Add(a, uint32(i)))
	oh = *(*int64)(unsafe.Add(a, uint32(ph+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = f + 24
	pi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h + 116
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = pi
	bR = 0
	if oh&-4294967296 != -523986010112 {
		goto dL
	}
	hv = bR
dM:
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = hv
	pj = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = h + 28
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = f | 1
	hw = h + 52
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = hw
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = pj
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = f + 56
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25524884
	pk = *(*int32)(unsafe.Add(a, uint32(i)))
	oi = *(*int64)(unsafe.Add(a, uint32(pk+24)))
	if oi&-4294967296 != -523986010112 {
		goto dN
	}
	eH = 0
dO:
	pl = *(*int32)(unsafe.Add(a, uint32(f)+112))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[29])))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+316))
	if eH != pn {
		goto dP
	}
dQ:
	m.StepsLeft = b - 1
	cx = Fn7574(m, f, h+124, h+36)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto dR
	}
	hx = bR
dS:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25524904
	ps = *(*int32)(unsafe.Add(a, uint32(h)+28))
	pt = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pt
	hy = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if hw != hy {
		goto dT
	}
dU:
	pu = *(*int32)(unsafe.Add(a, uint32(h)+116))
	pv = *(*int32)(unsafe.Add(a, uint32(h)+120))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pv
	af = hx
	goto cE
dL:
	hv = base.I32_wrap_i64(oh)
	goto dM
dN:
	eH = base.I32_wrap_i64(oi)
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = eH
	po = 30062
	*(*uint16)(unsafe.Add(a, uint32(h)+52)) = uint16(po)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 1
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx
	m.StepsLeft = b - 1
	pp = Fn1018(m, cx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = pp
	xr = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = xr
	m.StepsLeft = b - 1
	Fn2209(m, h+16, h, c+680)
	a = m.M
	b = m.StepsLeft
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	switch pq {
	case 0:
		goto dV
	default:
	case 2:
		goto dW
	case 4:
		goto dX
	case 6:
		goto dY
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	hx = cy
	goto dS
dV:
	pr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cy = pr
	goto y
dY:
	m.StepsLeft = b - 1
	Fn6732(m, f)
	a = m.M
	b = m.StepsLeft
	cy = bR
	goto y
dX:
	m.StepsLeft = b - 1
	Fn1069(m, f, 532, 0)
	a = m.M
	b = m.StepsLeft
	cy = bR
	goto y
dW:
	m.StepsLeft = b - 1
	Fn6684(m, f)
	a = m.M
	b = m.StepsLeft
	cy = bR
	goto y
dT:
	m.StepsLeft = b - 1
	Fn1062(m, hy)
	a = m.M
	b = m.StepsLeft
	goto dU
cF:
	eI = hA
	goto cG
cH:
	pJ = *(*int32)(unsafe.Add(a, uint32(X)))
	eK = *(*int32)(unsafe.Add(a, uint32(pJ)+68))
	if eK != eJ {
		goto aD
	}
	pK = *(*int32)(unsafe.Add(a, uint32(eJ)+112))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+968))
	if pL&-2 == 2 {
		goto aD
	}
	pM = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(pM)+3668)) = uint8(hG)
	cz = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	pN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cz)+4020)), base.Ui32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(cz)+944))
	if hH == 0 {
		goto aE
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cz)+940))
	hI = hH << 2
	eM = hI - 4
	hJ = 28
	if eM&hJ != hJ {
		goto dZ
	}
	hO = eL
d0:
	if uint32(eM) < 28 {
		goto aE
	}
	K = hO
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pP = *(*int32)(unsafe.Add(a, uint32(K)))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(pP)+2316)) = uint8(ag)
	pQ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*uint8)(unsafe.Add(a, uint32(pQ)+2316)) = uint8(ag)
	pR = *(*int32)(unsafe.Add(a, uint32(K+8)))
	*(*uint8)(unsafe.Add(a, uint32(pR)+2316)) = uint8(ag)
	pS = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*uint8)(unsafe.Add(a, uint32(pS)+2316)) = uint8(ag)
	pT = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*uint8)(unsafe.Add(a, uint32(pT)+2316)) = uint8(ag)
	pU = *(*int32)(unsafe.Add(a, uint32(K+20)))
	*(*uint8)(unsafe.Add(a, uint32(pU)+2316)) = uint8(ag)
	pV = *(*int32)(unsafe.Add(a, uint32(K+24)))
	*(*uint8)(unsafe.Add(a, uint32(pV)+2316)) = uint8(ag)
	pW = *(*int32)(unsafe.Add(a, uint32(K+28)))
	*(*uint8)(unsafe.Add(a, uint32(pW)+2316)) = uint8(ag)
	hP = K + 32
	if hP != eL+hI {
		K = hP
		goto d1
	}
aE:
	pX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cz)+4020)), base.Ui32(int32(1))))
	pY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+3196))))
	if pY == 99 {
		goto cI
	}
	goto I
aD:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	eN = eL
	hK = 0 - (int32(uint32(eM)>>2)+1)&7
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(eN)))
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(pO)+2316)) = uint8(hL)
	hM = eN + 4
	hN = hK + hL
	if hN != 0 {
		eN = hM
		hK = hN
		goto d2
	}
	hO = hM
	goto d0
c7:
	hS = base.I32_wrap_i64(oj)
	if hS != 0 {
		bp = hS
		goto s
	}
	goto c8
c9:
	hU = 572662306
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = 2
	p9 = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+52)) = uint8(p9)
	goto dc
de:
	eP = hX
	goto df
dg:
	bA = 0
	goto m
cM:
	if eQ&1 == 0 {
		goto d3
	}
d4:
	qn = m.G0
	A = qn - 112
	m.G0 = A
	h4 = *(*int32)(unsafe.Add(a, uint32(i)))
	om = *(*int64)(unsafe.Add(a, uint32(h4+80)))
	if om&-4294967296 != -523986010112 {
		goto d5
	}
d6:
	gP = *(*int64)(unsafe.Add(a, uint32(h4+16)+104))
	*(*int64)(unsafe.Add(a, uint32(A)+92)) = 0
	h6 = 0
	base.MemoryFill(m, A+12, h6, int32(73))
	*(*int32)(unsafe.Add(a, uint32(A)+108)) = h6
	*(*int64)(unsafe.Add(a, uint32(A)+100)) = 25769803777
	on = gP & -4294967296
	if on == -523986010112 {
		goto d7
	}
	h7 = base.I32_wrap_i64(gP)
d8:
	if int32(uint32(h7)>>24)&14 == 8 {
		goto d9
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 3
	oo = 38654705664
	if on == -523986010112 {
		gQ = oo
		goto aF
	}
	h8 = base.I32_wrap_i64(int64(uint64(gP)>>42)) & 15
	if h8 == 0 {
		gQ = oo
		goto aF
	}
	gQ = base.I64_extend_i32_u(h8-1) & 255 * 4294967297
aF:
	*(*int32)(unsafe.Add(a, uint32(A)+104)) = 3
	qp = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+44)) = uint8(qp)
	*(*int64)(unsafe.Add(a, uint32(A)+36)) = gQ
	h9 = 0
	m.StepsLeft = b - 1
	aB = Fn7476(m, f, i, A+12)
	a = m.M
	b = m.StepsLeft
	if aB == h9 {
		ig = h9
		goto eb
	}
	qq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(qq+80))) = base.I64_extend_i32_u(aB)
	qr = *(*int32)(unsafe.Add(a, uint32(i)))
	ia = qr & -1048576
	qs = *(*int32)(unsafe.Add(a, uint32(ia)))
	if qs != 0 {
		bq = aB
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ia)+32))
	qt = 48
	qu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+48))))
	qv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ai)+48)), base.Ui32(int32(972))))
	qw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+48))))
	ib = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	if uint32(qw) < uint32(ib) {
		bq = aB
		goto u
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ai)))
	qx = *(*int32)(unsafe.Add(a, uint32(ic)+968))
	if qx != 0 {
		bq = aB
		goto u
	}
	id = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+48))))
	ie = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if ie == -1 {
		goto ec
	}
	eR = ie
ed:
	if uint32(id) < uint32(eR) {
		bq = aB
		goto u
	}
	m.StepsLeft = b - 1
	Fn3485(m, ic+832, ai, 5, id, eR)
	a = m.M
	b = m.StepsLeft
	bq = aB
u:
	m.StepsLeft = b - 1
	qy = Fn7477(m, f, bq, 8, c+568, C, ac)
	a = m.M
	b = m.StepsLeft
	ig = qy
eb:
	m.G0 = A + 112
	if ig == 0 {
		goto ee
	}
	qz = *(*int32)(unsafe.Add(a, uint32(c)+356))
	qA = *(*int32)(unsafe.Add(a, uint32(c)+360))
	xK = *(*int64)(unsafe.Add(a, uint32(c)+624))
	*(*int64)(unsafe.Add(a, uint32(qz+qA<<3))) = xK
	qB = *(*int32)(unsafe.Add(a, uint32(c)+360))
	ih = qB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ih
	eS = ih
	goto cN
d3:
	ol = *(*int64)(unsafe.Add(a, uint32(c)+568))
	n6 = base.F64_reinterpret_i64(ol)
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if base.B2i32(h2 == 45)|base.B2i32(ol < 0) == 0 {
		goto ef
	}
	if h2 == 0 {
		goto eg
	}
	xC = *(*int64)(unsafe.Add(a, uint32(S)+23))
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = xF
	n7 = float64(0)
eh:
	n8 = n7
	h3 = 0
ei:
	xG = *(*int64)(unsafe.Add(a, uint32(c)+680))
	*(*int64)(unsafe.Add(a, uint32(y))) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(c)+703))
	*(*int64)(unsafe.Add(a, uint32(y)+23)) = xJ
	*(*float64)(unsafe.Add(a, uint32(c)+568)) = n8
	*(*uint8)(unsafe.Add(a, uint32(c)+607)) = uint8(h3)
	goto d4
ef:
	xy = *(*int64)(unsafe.Add(a, uint32(y)+23))
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = xB
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	n8 = n6
	h3 = qm
	goto ei
eg:
	er = 0
	*(*int64)(unsafe.Add(a, uint32(c)+703)) = er
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = er
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = er
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = er
	n7 = base.F64_abs(n6)
	goto eh
d5:
	h5 = base.I32_wrap_i64(om)
	if h5 != 0 {
		bq = h5
		goto u
	}
	goto d6
d7:
	h7 = 572662306
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = 2
	qo = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+52)) = uint8(qo)
	goto ea
ec:
	eR = ib
	goto ed
ee:
	bA = 0
	goto m
cO:
	if eS != 1 {
		goto A
	}
	qD = *(*int32)(unsafe.Add(a, uint32(c)+356))
	xL = *(*int64)(unsafe.Add(a, uint32(qD)))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = xL
	bA = 1
	goto m
cP:
	ii = base.I32_wrap_i64(op)
	if ii != 0 {
		fo = ii
		goto c3
	}
	goto cQ
ax:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if rg&16 != 0 {
		bX = cF
		goto aG
	}
	m.StepsLeft = b - 1
	iG = Fn5955(m, cF, f)
	a = m.M
	b = m.StepsLeft
	if iG != 0 {
		bX = iG
		goto aG
	}
	b1 = 0
	goto x
K:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = p
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = iF
	rf = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = rf
	aO = iF
	goto n
cR:
	m.StepsLeft = b - 1
	ik = Fn5955(m, eT, f)
	a = m.M
	b = m.StepsLeft
	if ik == 0 {
		goto K
	}
	bS = ik
	goto cS
cT:
	m.StepsLeft = b - 1
	eV = Fn5955(m, bS, f)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		aE = eU
		goto L
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(eV)))
	aD = eV
	cA = qJ
	goto cU
cV:
	qK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if cA&64 != 0 {
		goto ej
	}
	eW = qK
ek:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = eW
	qL = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = eW + qL<<1
	m.StepsLeft = b - 1
	Fn6423(m, aC+12, f, aC+4)
	a = m.M
	b = m.StepsLeft
	qM = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = qM
	goto L
ej:
	eW = aD + 8
	goto ek
cW:
	qN = *(*int32)(unsafe.Add(a, uint32(f)+112))
	eX = 0
	m.StepsLeft = b - 1
	ip = Fn5610(m, qN, eX, in, eX, f)
	a = m.M
	b = m.StepsLeft
	if ip == eX {
		aE = eU
		goto L
	}
	qO = *(*int32)(unsafe.Add(a, uint32(aD)))
	cC = ip
	iq = qO
	goto cX
cY:
	qP = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if iq&64 != 0 {
		goto el
	}
	ir = qP
em:
	base.MemoryCopy(m, cC, ir, cB)
	goto cZ
el:
	ir = aD + 8
	goto em
c0:
	eY = it
	goto c1
c2:
	iu = 0
	or = *(*int64)(unsafe.Add(a, uint32(is+16)))
	if or&-4294967296 != -523986010112 {
		goto en
	}
	bT = iu
eo:
	qU = m.G0
	l = qU - 80
	m.G0 = l
	qV = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if iv&64 != 0 {
		goto ep
	}
	bU = qV
eq:
	iw = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if iv&1024 != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = iw
	if bU != 0 {
		goto es
	}
	iy = 2
et:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = iy
	xN = *(*int64)(unsafe.Add(a, uint32(l)+72))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = xN
	m.StepsLeft = b - 1
	Fn7590(m, l+52, l+24)
	a = m.M
	b = m.StepsLeft
eu:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+68)))
	if qW == 0 {
		goto ev
	}
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(l)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l)+48)) = uint16(iz)
	os = *(*int64)(unsafe.Add(a, uint32(l)+52))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = os
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = os
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(iz)
	m.StepsLeft = b - 1
	eZ = Fn7591(m, f, l+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + 80
	if eZ == 0 {
		b1 = iu
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = base.I64_extend_i32_u(eZ) | -489626271744
	bV = 1
	iA = cD + 24
	ot = *(*int64)(unsafe.Add(a, uint32(iA)))
	if uint64(ot) < 18446743571198377984 {
		goto v
	}
	bW = base.I32_wrap_i64(ot)
	cE = bW & -1048576
	qX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if qX != 0 {
		goto v
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cE)+32))
	qY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e0)+8))))
	if qY == 0 {
		goto v
	}
	qZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cE+int32(uint32(bW)>>6)&16380-192)))))
	if int32(uint32(qZ)>>(uint(int32(uint32(bW)>>3))%32))&1 != 0 {
		goto v
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+16)))
	if q0 == 1 {
		goto ew
	}
ex:
	q5 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(bW&-4096)+4)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, q5, bW, q7)
	a = m.M
	b = m.StepsLeft
v:
	gR = *(*int64)(unsafe.Add(a, uint32(c+680)))
	*(*int64)(unsafe.Add(a, uint32(iA))) = gR
	if uint64(gR) < 18446743571198377984 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gR)&-1048576)))
	if q == 0 {
		goto o
	}
	iB = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if iB != cD {
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if uint32(bV) < uint32(br) {
		goto ey
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(q)+196))
	iD = q9 + br
	if uint32(iD) < uint32(bV) {
		goto M
	}
	e1 = 2
	e2 = iD
ez:
	if uint32(bV) < uint32(br) {
		goto eA
	}
	e3 = br
eB:
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = e3
	if uint32(e1) < uint32(e2) {
		goto eC
	}
	iE = e1
eD:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = iE - e3
eE:
	cF = eZ
	goto ax
en:
	bT = base.I32_wrap_i64(or)
	goto eo
ep:
	bU = bT + 8
	goto eq
er:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = iw
	if bU != 0 {
		goto eF
	}
	ix = 1
eG:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = ix
	xM = *(*int64)(unsafe.Add(a, uint32(l)+72))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = xM
	m.StepsLeft = b - 1
	Fn5128(m, l+52, l+32)
	a = m.M
	b = m.StepsLeft
	goto eu
eF:
	ix = bU
	goto eG
es:
	iy = bU
	goto et
ev:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601833
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	q1 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+68))
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3+172)))
	if q2 != q4 {
		goto v
	}
	goto ex
eH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto eE
M:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if ra != 1 {
		goto o
	}
	rb = *(*int32)(unsafe.Add(a, uint32(cD&-1048576)))
	if rb != 0 {
		goto o
	}
	if iB != 0 {
		goto eI
	}
eJ:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = bV
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = cD
	rd = *(*int32)(unsafe.Add(a, uint32(q)+172))
	re = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(rd) < uint32(re) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 21)
	a = m.M
	b = m.StepsLeft
	goto o
ey:
	iC = 2
	if uint32(iC) < uint32(br) {
		goto M
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(q)+196))
	e1 = iC
	e2 = q8 + br
	goto ez
eA:
	e3 = bV
	goto eB
eC:
	iE = e2
	goto eD
eI:
	m.StepsLeft = b - 1
	rc = Fn1126(m, q+160, q+188)
	a = m.M
	b = m.StepsLeft
	if rc == 0 {
		goto eH
	}
	goto eJ
aG:
	e4 = 0
	rh = m.G0
	iH = 16
	aF = rh - iH
	m.G0 = aF
	iI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if iI&iH == e4 {
		goto eK
	}
	aG = bX
	cG = iI
eL:
	if cG&1024 == 0 {
		goto eM
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	iJ = cH + 1
	m.StepsLeft = b - 1
	iK = Fn1061(m, iJ)
	a = m.M
	b = m.StepsLeft
	if iK == 0 {
		goto eN
	}
	cI = iK
	iM = cG
eO:
	if cH != 0 {
		goto eP
	}
eQ:
	rp = 0
	*(*uint8)(unsafe.Add(a, uint32(cI+cH))) = uint8(rp)
	aH = cI
N:
	m.G0 = aF + 16
	if aH == 0 {
		goto eR
	}
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = ab
	m.StepsLeft = b - 1
	rq = Fn1018(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rr = Fn1018(m, aH)
	a = m.M
	b = m.StepsLeft
	ou = 32
	gS = base.I64_extend_i32_u(rq) | base.I64_extend_i32_u(aE)<<(uint(ou)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gS
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = gS
	ov = base.I64_extend_i32_u(rr) | base.I64_extend_i32_u(aH)<<(uint(ou)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ov
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = ov
	m.StepsLeft = b - 1
	Fn7566(m, c+632, gS, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	if iO == 0 {
		goto eS
	}
	jH = iO & 254
eT:
	switch jH - 2 {
	case 0:
		goto eU
	default:
	case 2:
		goto eV
	case 4:
		goto eW
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	e5 = Fn5955(m, bX, f)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		aH = e4
		goto N
	}
	ri = *(*int32)(unsafe.Add(a, uint32(e5)))
	aG = e5
	cG = ri
	goto eL
eM:
	rj = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if cG&64 != 0 {
		goto eX
	}
	e6 = rj
eY:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = e6
	rk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = e6 + rk<<1
	m.StepsLeft = b - 1
	Fn6423(m, aF+12, f, aF+4)
	a = m.M
	b = m.StepsLeft
	rl = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = rl
	goto N
eX:
	e6 = aG + 8
	goto eY
eN:
	rm = *(*int32)(unsafe.Add(a, uint32(f)+112))
	e7 = 0
	m.StepsLeft = b - 1
	iL = Fn5610(m, rm, e7, iJ, e7, f)
	a = m.M
	b = m.StepsLeft
	if iL == e7 {
		aH = e4
		goto N
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aG)))
	cI = iL
	iM = rn
	goto eO
eP:
	ro = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if iM&64 != 0 {
		goto eZ
	}
	iN = ro
e0:
	base.MemoryCopy(m, cI, iN, cH)
	goto eQ
eZ:
	iN = aG + 8
	goto e0
eR:
	b1 = 0
	goto x
O:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if ab != jI {
		goto e1
	}
e2:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	b1 = fn
	goto x
eS:
	ow = *(*int64)(unsafe.Add(a, uint32(c)+632))
	o = base.I32_wrap_i64(ow)
	rs = *(*int32)(unsafe.Add(a, uint32(c)+692))
	if uint32(rs) < uint32(o) {
		goto e3
	}
	if o == 0 {
		goto aH
	}
e4:
	i9 = base.I32_wrap_i64(int64(uint64(ow) >> 32))
	ja = 3
	jb = o & ja
	jc = 0
	if uint32(ja) <= uint32(o-1) {
		goto e5
	}
	jg = jc
e6:
	cN = jg << 1
	jh = jb
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = *(*int32)(unsafe.Add(a, uint32(c)+684))
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(cN+i9))))
	*(*uint16)(unsafe.Add(a, uint32(rK+cN))) = uint16(rL)
	ji = jh - 1
	if ji != 0 {
		cN = cN + 2
		jh = ji
		goto e7
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = o
	aj = 0
	bs = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if bs != 0 {
		goto e8
	}
	cO = 2
e9:
	if uint32(o) <= 15 {
		goto fa
	}
	m.StepsLeft = b - 1
	rS = Fn330(m, cO, o)
	a = m.M
	b = m.StepsLeft
	if rS != 0 {
		goto P
	}
	if uint32(o) < 1073741823 {
		goto j
	}
	rT = *(*int32)(unsafe.Add(a, uint32(f)+160))
	jA = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = rT + jA
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	rU = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = rU - jA
	jB = aj
fb:
	bY = jB
aI:
	if bY == 0 {
		fn = aj
		goto O
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = base.I64_extend_i32_u(bY) | -489626271744
	bZ = 14
	jC = cQ + 128
	ox = *(*int64)(unsafe.Add(a, uint32(jC)))
	if uint64(ox) < 18446743571198377984 {
		goto w
	}
	b0 = base.I32_wrap_i64(ox)
	cR = b0 & -1048576
	rX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if rX != 0 {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	rY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fj)+8))))
	if rY == 0 {
		goto w
	}
	rZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cR+int32(uint32(b0)>>6)&16380-192)))))
	if int32(uint32(rZ)>>(uint(int32(uint32(b0)>>3))%32))&1 != 0 {
		goto w
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+16)))
	if r0 == 1 {
		goto fc
	}
fd:
	r5 = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(b0&-4096)+4)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, r5, b0, r7)
	a = m.M
	b = m.StepsLeft
w:
	gT = *(*int64)(unsafe.Add(a, uint32(c+632)))
	*(*int64)(unsafe.Add(a, uint32(jC))) = gT
	if uint64(gT) < 18446743571198377984 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gT)&-1048576)))
	if r == 0 {
		goto p
	}
	jD = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if jD != cQ {
		goto Q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if uint32(bZ) < uint32(bu) {
		goto fe
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(r)+196))
	jF = r9 + bu
	if uint32(jF) < uint32(bZ) {
		goto Q
	}
	fk = 15
	fl = jF
ff:
	if uint32(bZ) < uint32(bu) {
		goto fg
	}
	fm = bu
fh:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = fm
	if uint32(fk) < uint32(fl) {
		goto fi
	}
	jG = fk
fj:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = jG - fm
fk:
	fn = bY
	goto O
e3:
	B = c + 680
	rt = *(*int32)(unsafe.Add(a, uint32(c)+688))
	iP = o - rt
	if iP != 1 {
		goto fl
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cJ == c+696 {
		goto fm
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cK == 0 {
		goto fn
	}
	if 536870911 < uint32(cK) {
		goto R
	}
	cL = 1
	iV = cK << 2
	aI = cK<<(uint(cL)%32) | base.B2i32(uint32(cL) < uint32(cL<<(uint(0-base.I32_clz(iV-cL))%32)-iV))
	aJ = cJ
S:
	if c+696 == aJ {
		goto fo
	}
	i2 = 1
	i3 = aI << (uint(i2) % 32)
	m.StepsLeft = b - 1
	i4 = Fn1064(m, aJ, i3)
	a = m.M
	b = m.StepsLeft
	if i4 != 0 {
		i7 = i4
		goto aJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(B)))
	if fd&1 == 0 {
		goto fp
	}
	i5 = fd & -2
	rB = *(*int32)(unsafe.Add(a, uint32(i5)+112))
	m.StepsLeft = b - 1
	i6 = Fn5610(m, rB, 2, i3, aJ, i5)
	a = m.M
	b = m.StepsLeft
	if i6 != 0 {
		i7 = i6
		goto aJ
	}
	aK = 0
q:
	if aK != 0 {
		goto e4
	}
	jH = 2
	goto eT
R:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e9&1 != 0 {
		goto fq
	}
	rv = 1
	*(*uint8)(unsafe.Add(a, uint32(e9)+74)) = uint8(rv)
	aK = 0
	goto q
fl:
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e8 = iQ + iP
	if base.B2i32(uint32(e8) < uint32(iQ))|base.B2i32(536870911 < uint32(e8)) != 0 {
		goto R
	}
	iR = 0
	iS = 1
	iT = (iR - base.I32_clz(e8<<(uint(iS)%32)-iS)) & 31
	if iT == iR {
		goto R
	}
	iU = 1
	ru = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aI = int32(uint32(iU<<(uint(iT)%32)) >> (uint(iU) % 32))
	aJ = ru
	goto S
fm:
	aI = 64
	aJ = cJ
	goto S
fn:
	aI = 1
	aJ = cJ
	goto S
fq:
	m.StepsLeft = b - 1
	Fn6732(m, e9&-2)
	a = m.M
	b = m.StepsLeft
	aK = 0
	goto q
aK:
	aK = i8
	goto q
fo:
	iW = aI << 1
	m.StepsLeft = b - 1
	iX = Fn1061(m, iW)
	a = m.M
	b = m.StepsLeft
	if iX == 0 {
		goto fr
	}
	i0 = aJ
	fc = iX
fs:
	rz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i1 = rz << 1
	if i1 != 0 {
		goto ft
	}
fu:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = fc
	aK = 1
	goto q
fr:
	fa = *(*int32)(unsafe.Add(a, uint32(B)))
	if fa&1 == 0 {
		goto fv
	}
	iY = fa & -2
	rx = *(*int32)(unsafe.Add(a, uint32(iY)+112))
	fb = 0
	m.StepsLeft = b - 1
	iZ = Fn5610(m, rx, fb, iW, fb, iY)
	a = m.M
	b = m.StepsLeft
	if iZ == fb {
		i8 = 0
		goto aK
	}
	ry = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i0 = ry
	fc = iZ
	goto fs
fv:
	rw = 1
	*(*uint8)(unsafe.Add(a, uint32(fa)+73)) = uint8(rw)
	aK = 0
	goto q
ft:
	base.MemoryCopy(m, fc, i0, i1)
	goto fu
aJ:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i7
	i8 = i2
	goto aK
fp:
	rA = 1
	*(*uint8)(unsafe.Add(a, uint32(fd)+73)) = uint8(rA)
	aK = 0
	goto q
e5:
	aL = 0
	jd = jc
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+684))
	cM = aL + i9
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	*(*uint16)(unsafe.Add(a, uint32(rC+aL))) = uint16(rD)
	rE = *(*int32)(unsafe.Add(a, uint32(c)+684))
	je = 2
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(cM+je))))
	*(*uint16)(unsafe.Add(a, uint32(rE+aL+je))) = uint16(rF)
	rG = *(*int32)(unsafe.Add(a, uint32(c)+684))
	fe = 4
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(cM+fe))))
	*(*uint16)(unsafe.Add(a, uint32(rG+aL+fe))) = uint16(rH)
	rI = *(*int32)(unsafe.Add(a, uint32(c)+684))
	jf = 6
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(cM+jf))))
	*(*uint16)(unsafe.Add(a, uint32(rI+aL+jf))) = uint16(rJ)
	ff = jd + fe
	if o&-4 != ff {
		aL = aL + 8
		jd = ff
		goto fw
	}
	if jb == 0 {
		goto aH
	}
	jg = ff
	goto e6
e8:
	cO = bs
	goto e9
P:
	m.StepsLeft = b - 1
	rW = Fn5975(m, f, bs, o, aj)
	a = m.M
	b = m.StepsLeft
	bY = rW
	goto aI
j:
	m.StepsLeft = b - 1
	rV = Fn5976(m, f, bs, o, aj)
	a = m.M
	b = m.StepsLeft
	bY = rV
	goto aI
fa:
	if o == 0 {
		goto P
	}
	jj = o & 3
	if 4 <= uint32(o) {
		goto fx
	}
	jn = aj
	jo = aj
fy:
	fi = cO + jo<<1
	jp = jn
	jq = jj
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(fi))))
	jr = rQ | jp
	js = jq - 1
	if js != 0 {
		fi = fi + 2
		jp = jr
		jq = js
		goto fz
	}
	jt = jr
fA:
	if uint32(jt&65535) <= 255 {
		goto P
	}
	if 2 < uint32(o) {
		goto j
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	rR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	ju = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[38])))
	if o == 1 {
		goto fB
	}
	if 127 < uint32(cP) {
		goto j
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[39]))))
	if jv == 255 {
		goto j
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+2)))
	if 127 < uint32(jw) {
		goto j
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+uint32(_consts[39]))))
	if jx == 255 {
		goto j
	}
	jy = ju + jv<<8 + jx<<2
fC:
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	if jz != 0 {
		jB = jz
		goto fb
	}
	goto j
fx:
	bt = cO
	jk = aj
	jl = aj
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(bt+6))))
	jm = 4
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(bt+jm))))
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(bt+2))))
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	fg = rM | (rN | (rO | (rP | jk)))
	fh = jl + jm
	if o&12 != fh {
		bt = bt + 8
		jk = fg
		jl = fh
		goto fD
	}
	if jj == 0 {
		jt = fg
		goto fA
	}
	jn = fg
	jo = fh
	goto fy
fB:
	if 255 < uint32(cP) {
		goto j
	}
	jy = ju + cP<<2 + 16384
	goto fC
fc:
	r1 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+68))
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3+172)))
	if r2 != r4 {
		goto w
	}
	goto fd
fE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto fk
Q:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if sa != 1 {
		goto p
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cQ&-1048576)))
	if sb != 0 {
		goto p
	}
	if jD != 0 {
		goto fF
	}
fG:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = bZ
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = cQ
	sd = *(*int32)(unsafe.Add(a, uint32(r)+172))
	se = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if uint32(sd) < uint32(se) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 21)
	a = m.M
	b = m.StepsLeft
	goto p
fe:
	jE = 15
	if uint32(jE) < uint32(bu) {
		goto Q
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(r)+196))
	fk = jE
	fl = r8 + bu
	goto ff
fg:
	fm = bZ
	goto fh
fi:
	jG = fl
	goto fj
fF:
	m.StepsLeft = b - 1
	sc = Fn1126(m, r+160, r+188)
	a = m.M
	b = m.StepsLeft
	if sc == 0 {
		goto fE
	}
	goto fG
T:
	fn = 0
	goto O
eU:
	m.StepsLeft = b - 1
	Fn6684(m, f)
	a = m.M
	b = m.StepsLeft
	goto T
eW:
	m.StepsLeft = b - 1
	Fn6732(m, f)
	a = m.M
	b = m.StepsLeft
	goto T
eV:
	m.StepsLeft = b - 1
	Fn1069(m, f, 532, 0)
	a = m.M
	b = m.StepsLeft
	goto T
e1:
	m.StepsLeft = b - 1
	Fn1062(m, jI)
	a = m.M
	b = m.StepsLeft
	goto e2
c4:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if b2 != 0 {
		goto fH
	}
	jU = -1
fI:
	cU = jU + b2
	jV = 0
	m.StepsLeft = b - 1
	cV = Fn1181(m, f, cU, jV, jV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = cV
	jW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c + 472
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = jW
	if cV != 0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = jW
	aO = cS
	goto n
fH:
	jJ = b2 & 3
	cT = 0
	jK = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if 4 <= uint32(b2) {
		goto fK
	}
	jN = cT
	jO = cT
fL:
	fr = jK + jN<<3
	jP = jJ
	jQ = jO
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ss = *(*int32)(unsafe.Add(a, uint32(fr)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)+12))
	su = *(*int32)(unsafe.Add(a, uint32(st-4)))
	jR = su + jQ
	jS = jP - 1
	if jS != 0 {
		fr = fr + 8
		jP = jS
		jQ = jR
		goto fM
	}
	jT = jR
fN:
	jU = jT - 1
	goto fI
fK:
	bv = jK
	jL = cT
	jM = cT
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = *(*int32)(unsafe.Add(a, uint32(bv+24)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+12))
	b3 = 4
	si = *(*int32)(unsafe.Add(a, uint32(sh-b3)))
	sj = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+12))
	sl = *(*int32)(unsafe.Add(a, uint32(sk-b3)))
	sm = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+12))
	so = *(*int32)(unsafe.Add(a, uint32(sn-b3)))
	sp = *(*int32)(unsafe.Add(a, uint32(bv)))
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+12))
	sr = *(*int32)(unsafe.Add(a, uint32(sq-b3)))
	fp = si + (sl + (so + (sr + jM)))
	fq = jL + b3
	if b2&-4 != fq {
		bv = bv + 32
		jL = fq
		jM = fp
		goto fO
	}
	if jJ == 0 {
		jT = fp
		goto fN
	}
	jN = fq
	jO = fp
	goto fL
fJ:
	jX = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(jX-12)))
	if uint32(jY) < uint32(cU) {
		goto fP
	}
fQ:
	sv = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if sv != 0 {
		goto fR
	}
fS:
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = xQ | -498216206336
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+472))
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+476))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s2
	aO = 1
	goto n
fP:
	fs = jX + jY<<3
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(fs))) = -506806140927
	jZ = fs + 8
	j0 = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if jZ != j0+cU<<3 {
		fs = jZ
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(j0-12))) = cU
	goto fQ
fR:
	j1 = 0
	b4 = j1
	bw = j1
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 0 {
		goto fV
	}
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+424)))
	sw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = R
	j2 = 25362088
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = j2
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = I
	oy = -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = xO | oy
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(f)+112))
	ft = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[29])))
	sy = *(*int32)(unsafe.Add(a, uint32(ft)+1888))
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(ft)+1976))
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = sz
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(ft)+1020)))
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = xP | oy
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = 0
	sA = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(sA)
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = 0
	m.StepsLeft = b - 1
	fu = Fn5438(m, f, ab, c+632)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = j2
	sB = *(*int32)(unsafe.Add(a, uint32(c)+684))
	sC = *(*int32)(unsafe.Add(a, uint32(c)+688))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sC
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if av != j3 {
		goto fW
	}
fX:
	if fu == 0 {
		goto fY
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	sD = *(*int32)(unsafe.Add(a, uint32(j5-16)))
	*(*int64)(unsafe.Add(a, uint32(j5+b4<<3))) = base.I64_extend_i32_u(fu) | -498216206336
	j6 = b4 + 1
	s = *(*int32)(unsafe.Add(a, uint32(fu&-1048576)))
	if s == 0 {
		by = j6
		goto aL
	}
	cW = 1
	aM = int32(uint32(sD)>>21) + b4
	j7 = *(*int32)(unsafe.Add(a, uint32(s)+188))
	fv = j4 | cW
	if j7 != fv {
		goto U
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if uint32(aM) < uint32(bx) {
		goto fZ
	}
	sF = *(*int32)(unsafe.Add(a, uint32(s)+196))
	j9 = sF + bx
	if uint32(j9) < uint32(aM) {
		goto U
	}
	fw = aM + cW
	fx = j9
f0:
	if uint32(aM) < uint32(bx) {
		goto f1
	}
	fy = bx
f2:
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = fy
	if uint32(fw) < uint32(fx) {
		goto f3
	}
	ka = fw
f4:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = ka - fy
f5:
	by = j6
aL:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(fz) <= uint32(bw) {
		goto f6
	}
	sL = *(*int32)(unsafe.Add(a, uint32(c)+356))
	kb = *(*int32)(unsafe.Add(a, uint32(sL+bw<<3)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	sM = *(*int32)(unsafe.Add(a, uint32(kc-4)))
	if sM == 0 {
		goto f7
	}
	kd = 0
	cX = kd
	fA = kd
	ke = kc
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+480))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	sN = *(*int32)(unsafe.Add(a, uint32(kg-16)))
	gU = *(*int64)(unsafe.Add(a, uint32(cX+ke)))
	*(*int64)(unsafe.Add(a, uint32(by<<3+kg+cX))) = gU
	if uint64(gU) < 18446743571198377984 {
		goto V
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gU)&-1048576)))
	if t == 0 {
		goto V
	}
	cY = 1
	aN = fA + by + int32(uint32(sN)>>21)
	kh = *(*int32)(unsafe.Add(a, uint32(t)+188))
	fB = kf | cY
	if kh != fB {
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if uint32(aN) < uint32(bz) {
		goto f9
	}
	sP = *(*int32)(unsafe.Add(a, uint32(t)+196))
	kj = sP + bz
	if uint32(kj) < uint32(aN) {
		goto W
	}
	fC = aN + cY
	fD = kj
ga:
	if uint32(aN) < uint32(bz) {
		goto gb
	}
	fE = bz
gc:
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = fE
	if uint32(fC) < uint32(fD) {
		goto gd
	}
	kk = fC
ge:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = kk - fE
V:
	fF = fA + 1
	kl = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	sV = *(*int32)(unsafe.Add(a, uint32(kl-4)))
	if uint32(fF) < uint32(sV) {
		cX = cX + 8
		fA = fF
		ke = kl
		goto f8
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	km = fF + by
	kn = s0
gf:
	ko = bw + 1
	if uint32(ko) < uint32(kn) {
		b4 = km
		bw = ko
		goto fU
	}
	goto fS
f6:
	sY = m.G0
	cZ = sY - 16
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bw
	m.StepsLeft = b - 1
	sZ = Fn10873(m, 8584077, cZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = sZ
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	sW = *(*int32)(unsafe.Add(a, uint32(c)+472))
	sX = *(*int32)(unsafe.Add(a, uint32(c)+476))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sX
	aO = 0
	goto n
fV:
	by = b4
	goto aL
fW:
	m.StepsLeft = b - 1
	Fn1062(m, j3)
	a = m.M
	b = m.StepsLeft
	goto fX
U:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if sG != 1 {
		goto X
	}
	sH = *(*int32)(unsafe.Add(a, uint32(fv&-1048576)))
	if sH != 0 {
		goto X
	}
	if j7 != 0 {
		goto gg
	}
gh:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = cW
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = aM
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = fv
	sJ = *(*int32)(unsafe.Add(a, uint32(s)+172))
	sK = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if uint32(sJ) < uint32(sK) {
		goto X
	}
	m.StepsLeft = b - 1
	Fn3388(m, s, 21)
	a = m.M
	b = m.StepsLeft
X:
	goto f5
fZ:
	j8 = aM + cW
	if uint32(j8) < uint32(bx) {
		goto U
	}
	sE = *(*int32)(unsafe.Add(a, uint32(s)+196))
	fw = j8
	fx = sE + bx
	goto f0
f1:
	fy = aM
	goto f2
f3:
	ka = fx
	goto f4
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
	sI = Fn1126(m, s+160, s+188)
	a = m.M
	b = m.StepsLeft
	if sI == 0 {
		goto gi
	}
	goto gh
f7:
	km = by
	kn = fz
	goto gf
W:
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if sQ != 1 {
		goto Y
	}
	sR = *(*int32)(unsafe.Add(a, uint32(fB&-1048576)))
	if sR != 0 {
		goto Y
	}
	if kh != 0 {
		goto gj
	}
gk:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = cY
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = aN
	*(*int32)(unsafe.Add(a, uint32(t)+188)) = fB
	sT = *(*int32)(unsafe.Add(a, uint32(t)+172))
	sU = *(*int32)(unsafe.Add(a, uint32(t)+184))
	if uint32(sT) < uint32(sU) {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn3388(m, t, 21)
	a = m.M
	b = m.StepsLeft
Y:
	goto V
f9:
	ki = aN + cY
	if uint32(ki) < uint32(bz) {
		goto W
	}
	sO = *(*int32)(unsafe.Add(a, uint32(t)+196))
	fC = ki
	fD = sO + bz
	goto ga
gb:
	fE = aN
	goto gc
gd:
	kk = fD
	goto ge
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
	sS = Fn1126(m, t+160, t+188)
	a = m.M
	b = m.StepsLeft
	if sS == 0 {
		goto gl
	}
	goto gk
aM:
	ta = *(*int32)(unsafe.Add(a, uint32(c)+632))
	tb = *(*int32)(unsafe.Add(a, uint32(c)+636))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(c)+680))
	td = *(*int32)(unsafe.Add(a, uint32(c)+684))
	*(*int32)(unsafe.Add(a, uint32(tc))) = td
	aO = cS
	goto n
c5:
	c0 = 1
	fG = 8
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ks = Fn5956(m, f, aw, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = ks
	if ks == 0 {
		goto aM
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(kt) <= uint32(c0) {
		goto b5
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	xR = *(*int64)(unsafe.Add(a, uint32(s4+fG)))
	*(*uint32)(unsafe.Add(a, uint32(c)+640)) = uint32(xR)
	m.StepsLeft = b - 1
	fH = Fn5956(m, f, aw, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = fH
	if fH == 0 {
		goto aM
	}
	ku = c0 + 1
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(ku) < uint32(s5) {
		c0 = ku
		fG = fG + 8
		goto gm
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+636))
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+632))
	kv = s7
	kw = fH
	kx = s6
	goto c6
cJ:
	m.StepsLeft = b - 1
	Fn1062(m, ky)
	a = m.M
	b = m.StepsLeft
	goto cK
cL:
	x = c
	as = 0
	at = ad
	goto k
a1:
	kC = base.I32_wrap_i64(oA)
	if kC != 0 {
		cj = kC
		goto C
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	kF = Fn5955(m, fJ, g)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		x = d
		as = dG
		at = w
		goto k
	}
	ch = kF
	goto a4
a5:
	m.StepsLeft = b - 1
	fL = Fn5955(m, ch, g)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		Y = fK
		goto B
	}
	tr = *(*int32)(unsafe.Add(a, uint32(fL)))
	aQ = fL
	dH = tr
	goto a6
a7:
	ts = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if dH&64 != 0 {
		goto gn
	}
	fM = ts
gp:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = fM
	tt = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = fM + tt<<1
	m.StepsLeft = b - 1
	Fn6423(m, aP+12, g, aP+4)
	a = m.M
	b = m.StepsLeft
	tu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Y = tu
	goto B
gn:
	fM = aQ + 8
	goto gp
a8:
	tv = *(*int32)(unsafe.Add(a, uint32(g)+112))
	fN = 0
	m.StepsLeft = b - 1
	kK = Fn5610(m, tv, fN, kI, fN, g)
	a = m.M
	b = m.StepsLeft
	if kK == fN {
		Y = fK
		goto B
	}
	tw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dJ = kK
	kL = tw
	goto a9
ba:
	tx = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if kL&64 != 0 {
		goto gq
	}
	kM = tx
gr:
	base.MemoryCopy(m, dJ, kM, dI)
	goto bb
gq:
	kM = aQ + 8
	goto gr
bd:
	kQ = Y
	goto be
bf:
	kR = 1
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn11038(m, g, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	x = d
	as = dG
	at = w
	goto k
bi:
	fU = tL
	goto bj
bK:
	*(*int64)(unsafe.Add(a, uint32(fI))) = base.I64_extend_i32_u(cm) | -489626271744
	gJ = gl
	gK = 1
	gL = ak
	goto ap
gs:
	wm = m.G0
	ef = wm - 16
	m.G0 = ef
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = mV
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	m.StepsLeft = b - 1
	wn = Fn10873(m, 8584077, ef)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = wn
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	k = d
	F = 0
	G = w
	goto f
gu:
	wk = m.G0
	ee = wk - 16
	m.G0 = ee
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(ee))) = bD
	m.StepsLeft = b - 1
	wl = Fn10873(m, 8584077, ee)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = wl
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	wi = *(*int32)(unsafe.Add(a, uint32(g)+160))
	nk = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = wi + nk
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	wj = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = wj - nk
	k = d
	F = 0
	G = w
	goto f
bk:
	kZ = d + 424
	k0 = d + 440
	k1 = d + 344
	k2 = d + 688
	bD = 0
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dM = *(*int32)(unsafe.Add(a, uint32(tQ+bD<<3)))
	if dE == 0 {
		goto gx
	}
	tR = *(*int32)(unsafe.Add(a, uint32(g)+112))
	k3 = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = k3
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = dM
	k4 = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	tS = *(*int32)(unsafe.Add(a, uint32(k4-4)))
	if tS == 0 {
		ck = k3
		goto Z
	}
	k5 = 0
	fV = k5
	k6 = k4
	k7 = k5
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int64)(unsafe.Add(a, uint32(fV+k6)))
	k8 = base.I32_wrap_i64(oD)
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = k8
	tT = *(*int32)(unsafe.Add(a, uint32(g)+112))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[29])))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+1976))
	*(*int32)(unsafe.Add(a, uint32(d)+680)) = cg
	*(*int64)(unsafe.Add(a, uint32(d)+688)) = oD&4294967295 | -498216206336
	tW = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = d + 680
	*(*int32)(unsafe.Add(a, uint32(d)+684)) = tW
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = g + 48
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = tV
	tX = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = tX
	tY = *(*int32)(unsafe.Add(a, uint32(k8)))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	k9 = *(*int32)(unsafe.Add(a, uint32(t0)+20))
	if k9 != 0 {
		goto gz
	}
gA:
	m.StepsLeft = b - 1
	t1 = Fn6978(m, g, k0, k2, k1, kZ)
	a = m.M
	b = m.StepsLeft
	t2 = *(*int32)(unsafe.Add(a, uint32(d)+336))
	t3 = *(*int32)(unsafe.Add(a, uint32(d)+340))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(d)+680))
	t5 = *(*int32)(unsafe.Add(a, uint32(d)+684))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t5
	if t1 != 0 {
		goto aN
	}
	k = d
	F = 0
	G = w
	goto f
Z:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if ud&16 != 0 {
		bE = ck
		goto aO
	}
	m.StepsLeft = b - 1
	le = Fn5955(m, ck, g)
	a = m.M
	b = m.StepsLeft
	if le != 0 {
		bE = le
		goto aO
	}
	k = d
	F = 0
	G = w
	goto f
gx:
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = dM
	ck = dM
	goto Z
gB:
	k = d
	F = 0
	G = w
	goto f
aN:
	xS = *(*int64)(unsafe.Add(a, uint32(d)+424))
	*(*uint32)(unsafe.Add(a, uint32(d)+464)) = uint32(xS)
	lb = 0
	m.StepsLeft = b - 1
	fW = Fn5956(m, g, d+480, d+464)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = fW
	if fW == lb {
		k = d
		F = lb
		G = w
		goto f
	}
	lc = k7 + 1
	ub = *(*int32)(unsafe.Add(a, uint32(d)+452))
	ld = *(*int32)(unsafe.Add(a, uint32(ub)+12))
	uc = *(*int32)(unsafe.Add(a, uint32(ld-4)))
	if uint32(lc) < uint32(uc) {
		fV = fV + 8
		k6 = ld
		k7 = lc
		goto gy
	}
	ck = fW
	goto Z
gC:
	m.StepsLeft = b - 1
	t6 = m.T0[la].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, k0, k2, k1, kZ)
	a = m.M
	b = m.StepsLeft
	t7 = *(*int32)(unsafe.Add(a, uint32(d)+336))
	t8 = *(*int32)(unsafe.Add(a, uint32(d)+340))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(d)+680))
	ua = *(*int32)(unsafe.Add(a, uint32(d)+684))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ua
	if t6 == 0 {
		goto gB
	}
	goto aN
gz:
	la = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	if la != 0 {
		goto gC
	}
	goto gA
aO:
	dN = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if dN < 0 {
		goto gv
	}
	dO = dN << 1
	m.StepsLeft = b - 1
	lf = Fn1061(m, dO)
	a = m.M
	b = m.StepsLeft
	if lf == 0 {
		goto gD
	}
	aR = dN
	bF = lf
gE:
	un = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if lg&64 != 0 {
		goto gF
	}
	dQ = un
gG:
	if lg&1024 == 0 {
		goto gH
	}
	if dQ != 0 {
		goto gI
	}
	dR = 1
gJ:
	if uint32(aR) <= 15 {
		goto gK
	}
	m.StepsLeft = b - 1
	Fn316(m, dR, aR, bF, aR)
	a = m.M
	b = m.StepsLeft
z:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+576))
	up = *(*int32)(unsafe.Add(a, uint32(d)+580))
	if lj == up {
		goto gL
	}
	lk = lj
gM:
	us = *(*int32)(unsafe.Add(a, uint32(d)+572))
	*(*int32)(unsafe.Add(a, uint32(us+lk<<2))) = bF
	ut = *(*int32)(unsafe.Add(a, uint32(d)+576))
	f1 = ut + 1
	*(*int32)(unsafe.Add(a, uint32(d)+576)) = f1
	if uint32(f1) <= uint32(bD) {
		goto gu
	}
	uu = *(*int32)(unsafe.Add(a, uint32(d)+572))
	ll = *(*int32)(unsafe.Add(a, uint32(uu+bD<<2)))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+492))
	uv = *(*int32)(unsafe.Add(a, uint32(d)+496))
	if lm == uv {
		goto gN
	}
	lu = lm
gO:
	f7 = lu + 1
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = f7
	if f7 == 0 {
		goto A
	}
	ux = *(*int32)(unsafe.Add(a, uint32(d)+488))
	lv = ux + f7<<3
	if ll != 0 {
		goto gP
	}
	lw = 2
gQ:
	*(*int32)(unsafe.Add(a, uint32(lv-4))) = lw
	*(*int32)(unsafe.Add(a, uint32(lv-8))) = dN
	lx = bD + 1
	uy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(lx) < uint32(uy) {
		bD = lx
		goto gw
	}
	goto bl
gD:
	fX = 0
	ue = *(*int32)(unsafe.Add(a, uint32(g)+112))
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf+172)))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+112))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+968))
	if ui != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn3511(m, ue+832)
	a = m.M
	b = m.StepsLeft
	switch fX {
	case 0:
		goto gR
	case 1:
		goto gS
	case 2:
		goto gT
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	if fY == 0 {
		k = d
		F = fX
		G = w
		goto f
	}
	um = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	aR = um
	bF = fY
	goto gE
aP:
	goto gU
aa:
	fY = 0
	goto aP
ab:
	if dP != 0 {
		fY = dP
		goto aP
	}
	if g == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6684(m, g)
	a = m.M
	b = m.StepsLeft
	goto aa
gR:
	m.StepsLeft = b - 1
	ul = Fn1061(m, dO)
	a = m.M
	b = m.StepsLeft
	dP = ul
	goto ab
gT:
	m.StepsLeft = b - 1
	uk = Fn1064(m, fX, dO)
	a = m.M
	b = m.StepsLeft
	dP = uk
	goto ab
gS:
	m.StepsLeft = b - 1
	uj = Fn1063(m, dO, 1)
	a = m.M
	b = m.StepsLeft
	dP = uj
	goto ab
gF:
	dQ = bE + 8
	goto gG
gH:
	lh = aR << 1
	if lh == 0 {
		goto z
	}
	base.MemoryCopy(m, bF, dQ, lh)
	goto z
gI:
	dR = dQ
	goto gJ
gK:
	if aR == 0 {
		goto z
	}
	fZ = dR
	f0 = bF
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	*(*uint16)(unsafe.Add(a, uint32(f0))) = uint16(uo)
	li = fZ + 1
	if uint32(li) < uint32(dR+aR) {
		fZ = li
		f0 = f0 + 2
		goto gV
	}
	goto z
gL:
	m.StepsLeft = b - 1
	uq = Fn7479(m, d+568)
	a = m.M
	b = m.StepsLeft
	if uq == 0 {
		goto gt
	}
	ur = *(*int32)(unsafe.Add(a, uint32(d)+576))
	lk = ur
	goto gM
gN:
	bG = d + 488
	aS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if aS == d+500 {
		dT = 16
		goto aQ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if dS == 0 {
		dT = 1
		goto aQ
	}
	if 134217727 < uint32(dS) {
		goto gW
	}
	f2 = 1
	ln = dS << 4
	dT = dS<<(uint(f2)%32) | base.B2i32(7 < uint32(f2<<(uint(0-base.I32_clz(ln-f2))%32)-ln))
aQ:
	m.StepsLeft = b - 1
	cl = Fn1061(m, dT<<3)
	a = m.M
	b = m.StepsLeft
	if d+500 == aS {
		goto gX
	}
	if cl == 0 {
		goto gY
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if lr != 0 {
		goto gZ
	}
g0:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
aR:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(bG))) = cl
	dU = 1
ac:
	if dU == 0 {
		goto g1
	}
	uw = *(*int32)(unsafe.Add(a, uint32(d)+492))
	lu = uw
	goto gO
gW:
	dU = 0
	goto ac
gX:
	if cl == 0 {
		goto g2
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if lo == 0 {
		goto aR
	}
	f3 = cl
	f4 = aS
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xT = *(*int64)(unsafe.Add(a, uint32(f4)))
	*(*int64)(unsafe.Add(a, uint32(f3))) = xT
	lp = 8
	lq = f4 + lp
	if uint32(lq) < uint32(aS+lo<<3) {
		f3 = f3 + lp
		f4 = lq
		goto g3
	}
	goto aR
g2:
	dU = 0
	goto ac
gY:
	dU = 0
	goto ac
gZ:
	f5 = cl
	f6 = aS
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xU = *(*int64)(unsafe.Add(a, uint32(f6)))
	*(*int64)(unsafe.Add(a, uint32(f5))) = xU
	ls = 8
	lt = f6 + ls
	if uint32(lt) < uint32(aS+lr<<3) {
		f5 = f5 + ls
		f6 = lt
		goto g4
	}
	goto g0
g1:
	k = d
	F = 0
	G = w
	goto f
gP:
	lw = ll
	goto gQ
bm:
	m.StepsLeft = b - 1
	uz = Fn7480(m, cj, d+488, d+336, d+256)
	a = m.M
	b = m.StepsLeft
	d1 = uz
	goto an
bn:
	uA = *(*int32)(unsafe.Add(a, uint32(f8)))
	dV = uA
	ga = f9
	lE = lC
	lF = lD << 3
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uB = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	lG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if lG == uC {
		goto g6
	}
	lH = lG
g7:
	uF = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(uF+lH<<2))) = uB
	uG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = uG + 1
	gb = *(*int32)(unsafe.Add(a, uint32(dV)))
	lI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if lI == uH {
		goto g8
	}
	lJ = lI
g9:
	uK = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(uK+lJ<<2))) = gb
	uL = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = uL + 1
	lK = 0
	lL = gb + ga
	lM = base.B2i32(gb < lK) ^ base.B2i32(lL < ga)
	if lM != 0 {
		goto ha
	}
	gc = lL
hb:
	lN = base.B2i32(lM == 0) & lE
	lO = 8
	lP = lF - lO
	if lP != 0 {
		dV = dV + lO
		ga = gc
		lE = lN
		lF = lP
		goto g5
	}
	uM = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	gd = uM
	ge = gc
	lQ = lN
	goto bo
g6:
	m.StepsLeft = b - 1
	uD = Fn3515(m, am, 1)
	a = m.M
	b = m.StepsLeft
	if uD != 0 {
		uE = *(*int32)(unsafe.Add(a, uint32(am)+4))
		lH = uE
		goto g7
	}
	dX = 5
	goto ak
g8:
	m.StepsLeft = b - 1
	uI = Fn3515(m, an, 1)
	a = m.M
	b = m.StepsLeft
	if uI != 0 {
		uJ = *(*int32)(unsafe.Add(a, uint32(an)+4))
		lJ = uJ
		goto g9
	}
	dX = 5
	goto ak
ha:
	gc = lK
	goto hb
bp:
	lR = gf
	goto bq
br:
	lS = gf
	goto bs
bt:
	lT = lS
	goto bu
bv:
	gg = 0
	goto bw
bx:
	lU = gf
	goto by
bz:
	uZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if uint32(dY) <= uint32(uZ) {
		goto hc
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	m.StepsLeft = b - 1
	u1 = Fn2167(m, aT, dY-u0)
	a = m.M
	b = m.StepsLeft
	if u1 == 0 {
		dZ = 3
		goto am
	}
hc:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	u2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	u8 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	u9 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	va = Fn10791(m, u3, u5, u7, u8, u9, dY, ap+12)
	a = m.M
	b = m.StepsLeft
	vb = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	gh = vb
	goto bA
bB:
	lX = 3
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1062(m, lY)
	a = m.M
	b = m.StepsLeft
	goto bE
bF:
	switch d1&254 - 2 {
	case 0:
		goto hd
	default:
	case 2:
		goto he
	case 4:
		goto hf
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	if g != 0 {
		goto hg
	}
hh:
	cq = 0
	goto F
he:
	l5 = 0
	m.StepsLeft = b - 1
	Fn11038(m, g, 532, l5, 1)
	a = m.M
	b = m.StepsLeft
	cq = l5
	goto F
hd:
	m.StepsLeft = b - 1
	Fn6684(m, g)
	a = m.M
	b = m.StepsLeft
	cq = 0
	goto F
hg:
	vc = *(*int32)(unsafe.Add(a, uint32(g)+160))
	l6 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = vc + l6
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	vd = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = vd - l6
	goto hh
bG:
	d2 = bH
	goto bH
D:
	m.StepsLeft = b - 1
	vo = Fn5975(m, g, bH, E, aq)
	a = m.M
	b = m.StepsLeft
	cm = vo
	goto ao
i:
	m.StepsLeft = b - 1
	vn = Fn5976(m, g, bH, E, aq)
	a = m.M
	b = m.StepsLeft
	cm = vn
	goto ao
bI:
	if E == 0 {
		goto D
	}
	l7 = E & 3
	if 4 <= uint32(E) {
		goto hi
	}
	mb = aq
	mc = aq
hj:
	gk = d2 + mc<<1
	md = mb
	me = l7
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(gk))))
	mf = vi | md
	mg = me - 1
	if mg != 0 {
		gk = gk + 2
		md = mf
		me = mg
		goto hk
	}
	mh = mf
hl:
	if uint32(mh&65535) <= 255 {
		goto D
	}
	if 2 < uint32(E) {
		goto i
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	vj = *(*int32)(unsafe.Add(a, uint32(g)+112))
	mi = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[38])))
	if E == 1 {
		goto hm
	}
	if 127 < uint32(d3) {
		goto i
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[39]))))
	if mj == 255 {
		goto i
	}
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(bH)+2)))
	if 127 < uint32(mk) {
		goto i
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(mk)+uint32(_consts[39]))))
	if ml == 255 {
		goto i
	}
	mm = mi + mj<<8 + ml<<2
hn:
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	if mn != 0 {
		mp = mn
		goto bJ
	}
	goto i
hi:
	bI = d2
	l8 = aq
	l9 = aq
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(bI+6))))
	ma = 4
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(bI+ma))))
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(bI+2))))
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	gi = ve | (vf | (vg | (vh | l8)))
	gj = l9 + ma
	if E&12 != gj {
		bI = bI + 8
		l8 = gi
		l9 = gj
		goto ho
	}
	if l7 == 0 {
		mh = gi
		goto hl
	}
	mb = gi
	mc = gj
	goto hj
hm:
	if 255 < uint32(d3) {
		goto i
	}
	mm = mi + d3<<2 + 16384
	goto hn
bL:
	co = 0
	goto aq
bM:
	ms = d5
	bJ = mr
	mt = d5
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vp = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+12))
	cn = 4
	vr = *(*int32)(unsafe.Add(a, uint32(vq-cn)))
	vs = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+12))
	vu = *(*int32)(unsafe.Add(a, uint32(vt-cn)))
	vv = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+12))
	vx = *(*int32)(unsafe.Add(a, uint32(vw-cn)))
	vy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+12))
	vA = *(*int32)(unsafe.Add(a, uint32(vz-cn)))
	gm = vr + (vu + (vx + (vA + ms)))
	gn = mt + cn
	if d4&-4 != gn {
		ms = gm
		bJ = bJ + 32
		mt = gn
		goto hp
	}
	if mq == 0 {
		co = gm
		goto aq
	}
	mu = gm
	mv = gn
	goto bN
bP:
	gt = co
	mK = gq
	goto bR
bT:
	gu = mO + mP<<3
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(gu))) = -506806140927
	mQ = gu + 8
	mR = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if mQ != mR+bL<<3 {
		gu = mQ
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(mR-12))) = bL
	goto bU
bV:
	mT = *(*int32)(unsafe.Add(a, uint32(d)+256))
	mU = d + 720
	gv = 0
	ar = gv
	gw = gv
	cp = mT
	bM = gv
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if vK == 0 {
		goto hs
	}
	eb = 0
	vW = *(*int32)(unsafe.Add(a, uint32(d)+624))
	vX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	m.StepsLeft = b - 1
	m8 = Fn5972(m, g, vW, gw, vX-gw, eb)
	a = m.M
	b = m.StepsLeft
	if m8 == eb {
		ed = eb
		goto E
	}
	vY = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = d + 680 | 4
	*(*int32)(unsafe.Add(a, uint32(d)+712)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+696)) = dF
	m9 = 25362088
	*(*int32)(unsafe.Add(a, uint32(d)+680)) = m9
	*(*int32)(unsafe.Add(a, uint32(d)+684)) = kB
	*(*int32)(unsafe.Add(a, uint32(d)+704)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+688)) = vY
	oF = -489626271744
	*(*int64)(unsafe.Add(a, uint32(d)+736)) = base.I64_extend_i32_u(m8) | oF
	vZ = *(*int32)(unsafe.Add(a, uint32(g)+112))
	gD = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[29])))
	v0 = *(*int32)(unsafe.Add(a, uint32(gD)+1888))
	*(*int32)(unsafe.Add(a, uint32(d)+728)) = v0
	v1 = *(*int32)(unsafe.Add(a, uint32(gD)+1976))
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = v1
	xV = int64(*(*uint32)(unsafe.Add(a, uint32(gD)+1020)))
	*(*int64)(unsafe.Add(a, uint32(d)+720)) = xV | oF
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = mU
	*(*int32)(unsafe.Add(a, uint32(d)+644)) = 0
	v2 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+640)) = uint8(v2)
	*(*int64)(unsafe.Add(a, uint32(d)+632)) = 0
	m.StepsLeft = b - 1
	gE = Fn5438(m, g, d+696, d+632)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+680)) = m9
	v3 = *(*int32)(unsafe.Add(a, uint32(d)+684))
	v4 = *(*int32)(unsafe.Add(a, uint32(d)+688))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v4
	na = *(*int32)(unsafe.Add(a, uint32(d)+700))
	if mU != na {
		goto ht
	}
hu:
	if gE == 0 {
		ed = eb
		goto E
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d)+252))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+12))
	v5 = *(*int32)(unsafe.Add(a, uint32(nc-16)))
	*(*int64)(unsafe.Add(a, uint32(nc+ar<<3))) = base.I64_extend_i32_u(gE) | -498216206336
	v = *(*int32)(unsafe.Add(a, uint32(gE&-1048576)))
	if v != 0 {
		goto hv
	}
hw:
	nh = ar + 1
	ni = bM
hx:
	wd = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	nj = cp + 8
	if nj != mT+mS<<3 {
		ar = nh
		gw = wd
		cp = nj
		bM = ni
		goto hr
	}
	goto bW
hs:
	mV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(mV) <= uint32(bM) {
		goto gs
	}
	vL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	mW = *(*int32)(unsafe.Add(a, uint32(vL+bM<<3)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+12))
	vM = *(*int32)(unsafe.Add(a, uint32(mX-4)))
	if vM != 0 {
		goto hy
	}
	m7 = ar
hz:
	nh = m7
	ni = bM + 1
	goto hx
hy:
	mY = 0
	d9 = mY
	gx = mY
	mZ = mX
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+12))
	vN = *(*int32)(unsafe.Add(a, uint32(m1-16)))
	gV = *(*int64)(unsafe.Add(a, uint32(d9+mZ)))
	*(*int64)(unsafe.Add(a, uint32(ar<<3+m1+d9))) = gV
	if uint64(gV) < 18446743571198377984 {
		goto ad
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gV)&-1048576)))
	if u == 0 {
		goto ad
	}
	ea = 1
	aU = ar + gx + int32(uint32(vN)>>21)
	m2 = *(*int32)(unsafe.Add(a, uint32(u)+188))
	gy = m0 | ea
	if m2 != gy {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)+192))
	if uint32(aU) < uint32(bN) {
		goto hB
	}
	vP = *(*int32)(unsafe.Add(a, uint32(u)+196))
	m4 = vP + bN
	if uint32(m4) < uint32(aU) {
		goto ae
	}
	gz = aU + ea
	gA = m4
hC:
	if uint32(aU) < uint32(bN) {
		goto hD
	}
	gB = bN
hE:
	*(*int32)(unsafe.Add(a, uint32(u)+192)) = gB
	if uint32(gz) < uint32(gA) {
		goto hF
	}
	m5 = gz
hG:
	*(*int32)(unsafe.Add(a, uint32(u)+196)) = m5 - gB
ad:
	gC = gx + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(mW)+12))
	vV = *(*int32)(unsafe.Add(a, uint32(m6-4)))
	if uint32(gC) < uint32(vV) {
		d9 = d9 + 8
		gx = gC
		mZ = m6
		goto hA
	}
	m7 = ar + gC
	goto hz
ae:
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if vQ != 1 {
		goto af
	}
	vR = *(*int32)(unsafe.Add(a, uint32(gy&-1048576)))
	if vR != 0 {
		goto af
	}
	if m2 != 0 {
		goto hH
	}
hI:
	*(*int32)(unsafe.Add(a, uint32(u)+196)) = ea
	*(*int32)(unsafe.Add(a, uint32(u)+192)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+188)) = gy
	vT = *(*int32)(unsafe.Add(a, uint32(u)+172))
	vU = *(*int32)(unsafe.Add(a, uint32(u)+184))
	if uint32(vT) < uint32(vU) {
		goto af
	}
	m.StepsLeft = b - 1
	Fn3388(m, u, 21)
	a = m.M
	b = m.StepsLeft
af:
	goto ad
hB:
	m3 = aU + ea
	if uint32(m3) < uint32(bN) {
		goto ae
	}
	vO = *(*int32)(unsafe.Add(a, uint32(u)+196))
	gz = m3
	gA = vO + bN
	goto hC
hD:
	gB = aU
	goto hE
hF:
	m5 = gA
	goto hG
hJ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	m.StepsLeft = b - 1
	vS = Fn1126(m, u+160, u+188)
	a = m.M
	b = m.StepsLeft
	if vS == 0 {
		goto hJ
	}
	goto hI
ht:
	m.StepsLeft = b - 1
	Fn1062(m, na)
	a = m.M
	b = m.StepsLeft
	goto hu
hv:
	ec = 1
	aV = int32(uint32(v5)>>21) + ar
	nd = *(*int32)(unsafe.Add(a, uint32(v)+188))
	gF = nb | ec
	if nd != gF {
		goto ag
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)+192))
	if uint32(aV) < uint32(bO) {
		goto hK
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(v)+196))
	nf = v7 + bO
	if uint32(nf) < uint32(aV) {
		goto ag
	}
	gG = aV + ec
	gH = nf
hL:
	if uint32(aV) < uint32(bO) {
		goto hM
	}
	gI = bO
hN:
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = gI
	if uint32(gG) < uint32(gH) {
		goto hO
	}
	ng = gG
hP:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = ng - gI
hQ:
	goto hw
ag:
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if v8 != 1 {
		goto ah
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(gF&-1048576)))
	if v9 != 0 {
		goto ah
	}
	if nd != 0 {
		goto hR
	}
hS:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = ec
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = aV
	*(*int32)(unsafe.Add(a, uint32(v)+188)) = gF
	wb = *(*int32)(unsafe.Add(a, uint32(v)+172))
	wc = *(*int32)(unsafe.Add(a, uint32(v)+184))
	if uint32(wb) < uint32(wc) {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn3388(m, v, 21)
	a = m.M
	b = m.StepsLeft
ah:
	goto hQ
hK:
	ne = aV + ec
	if uint32(ne) < uint32(bO) {
		goto ag
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(v)+196))
	gG = ne
	gH = v6 + bO
	goto hL
hM:
	gI = aV
	goto hN
hO:
	ng = gH
	goto hP
hT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	m.StepsLeft = b - 1
	wa = Fn1126(m, v+160, v+188)
	a = m.M
	b = m.StepsLeft
	if wa == 0 {
		goto hT
	}
	goto hS
bX:
	m.StepsLeft = b - 1
	Fn1062(m, nl)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, nn)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	eh = gM
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	if np != 0 {
		goto hV
	}
hW:
	nq = eh + 4
	if uint32(nq) < uint32(gM+no<<2) {
		eh = nq
		goto hU
	}
	wA = *(*int32)(unsafe.Add(a, uint32(k)+572))
	gN = wA
	goto b2
hV:
	m.StepsLeft = b - 1
	Fn1062(m, np)
	a = m.M
	b = m.StepsLeft
	goto hW
b3:
	m.StepsLeft = b - 1
	Fn1062(m, nr)
	a = m.M
	b = m.StepsLeft
	goto b4
}
func Fn7539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, IC, c, ID, IE, IF, IG, gI, IH, u, II, IJ, IK, IL, IM, IN int32
	var IO, IP, o4, IQ, o5, IR, IS, IT, IU, IV, IW, IX, IY, IZ, I0, I1 int32
	var I2, aq, cy, I3, I4, o6, o7, o8, au, I5, gJ, o9, dB, I6, pa, pb int32
	var gK, I7, pc, cz, gL, I8, pd, aI, pe, gM, I9, aJ, dC, Ja, gN, Jb int32
	var Jc, dD, pf, pg, Jd, gO, ph, Je, dE, pi, Jf, pj, Jg, av, pk, Jh int32
	var gP, pl, pm, gQ, pn, gR, gS, gT, dF, po, gU, gV, cA, gW, Ji, cB int32
	var Jj, pp, Jk, dG, Jl, Jm, pq, pr, dH, gX, dI, g, bZ, Jn, ps, Jo int32
	var dJ, pt, Jp, gY, gZ, Jq, cC, g0, pu, g1, pv, Jr, dK, pw, px, dL int32
	var aK, g2, cD, cE, cF, b0, b1, dM, py, cG, cH, pz, pA, Js, cI, g3 int32
	var pB, g4, pC, cJ, dN, ab, dO, dP, g5, pD, aw, g6, Jt, Ju, g7, pE int32
	var dQ, pF, pG, Jv, g8, pH, cK, pI, pJ, Jw, ax, Jx, Jy, Jz, JA, JB int32
	var pK, pL, JC, pM, JD, pN, g9, pO, dR, n, cL, pP, pQ, ha, o, pR int32
	var b2, O, pS, pT, JE, hb, JF, pU, JG, JH, pV, hc, hd, he, pW, pX int32
	var pY, hf, hg, pZ, JI, hh, JJ, p0, JK, JL, p1, hi, hj, hk, p2, p3 int32
	var p4, hl, JM, cM, JN, JO, hm, p5, p6, dS, JP, p7, p8, JQ, cN, JR int32
	var JS, ac, p9, JT, qa, q, qb, hn, qc, JU, qd, qe, aL, JV, JW, qf int32
	var qg, ho, qh, qi, qj, qk, JX, dT, dU, dV, ql, hp, JY, aM, aN, qm int32
	var qn, hq, JZ, qo, J0, hr, qp, J1, qq, hs, J2, qr, qs, qt, qu, ht int32
	var J3, qv, J4, qw, qx, qy, aO, hu, qz, qA, qB, aP, qC, J5, dW, J6 int32
	var J7, qD, J8, J9, hv, Ka, Kb, qE, Kc, hw, qF, qG, dX, Kd, Ke, qH int32
	var hx, dY, dZ, Kf, hy, qI, d0, d1, Kg, aQ, qJ, hz, Kh, d2, hA, qK int32
	var qL, qM, Ki, Kj, qN, Kk, Kl, Km, Kn, Ko, Kp, Kq, qO, Kr, d3, Ks int32
	var qP, qQ, Kt, cO, Ku, Kv, ad, qR, Kw, qS, r, qT, d4, qU, Kx, qV int32
	var qW, aR, Ky, Kz, qX, qY, hB, qZ, q0, q1, q2, KA, d5, d6, d7, q3 int32
	var hC, KB, aS, aT, q4, q5, hD, KC, q6, KD, hE, q7, KE, q8, hF, KF int32
	var q9, ra, rb, rc, hG, KG, rd, KH, re, rf, rg, aU, hH, rh, ri, rj int32
	var aV, rk, KI, d8, KJ, KK, rl, KL, KM, hI, KN, KO, rm, KP, hJ, rn int32
	var ro, d9, KQ, KR, rp, hK, ea, eb, KS, hL, rq, ec, ed, KT, aW, rr int32
	var hM, KU, ee, hN, rs, rt, ru, KV, KW, rv, KX, KY, KZ, K0, K1, K2 int32
	var K3, rw, K4, ef, K5, rx, ry, K6, cP, K7, K8, ae, rz, K9, rA, j int32
	var rB, rC, eg, rD, La, rE, rF, aX, hO, Lb, rG, rH, hP, rI, rJ, rK int32
	var rL, Lc, eh, ei, ej, rM, hQ, Ld, aY, aZ, rN, rO, hR, Le, rP, Lf int32
	var hS, rQ, Lg, rR, hT, Lh, rS, rT, rU, rV, hU, Li, rW, Lj, rX, rY int32
	var rZ, a0, hV, r0, r1, r2, a1, r3, Lk, ek, Ll, Lm, r4, Ln, Lo, hW int32
	var Lp, Lq, r5, Lr, hX, r6, el, r7, Ls, Lt, r8, em, r9, sa, Lu, Lv int32
	var sb, en, sc, sd, se, hY, sf, sg, sh, si, Lw, eo, ep, eq, sj, hZ int32
	var Lx, a2, a3, sk, sl, h0, Ly, sm, Lz, h1, sn, LA, so, h2, LB, sp int32
	var sq, sr, ss, h3, LC, st, LD, su, sv, sw, a4, LE, sx, sy, sz, LF int32
	var b3, LG, er, LH, es, et, LI, h4, sA, eu, ev, LJ, a5, sB, h5, LK int32
	var ew, h6, sC, sD, sE, LL, LM, sF, LN, LO, LP, LQ, LR, LS, LT, ex int32
	var sG, sH, h7, LU, LV, LW, sI, h8, ey, cQ, sJ, cR, ez, LX, h9, LY int32
	var LZ, L0, L6, L9, Ma, Mb, Mc, Md, Me, y, sK, b4, sL, Mf, Mg, sM int32
	var ia, ib, ic, sN, Mh, Mi, Mj, Mk, Ml, eA, Mm, sO, sP, Mn, cS, Mo int32
	var Mp, af, sQ, Mq, sR, s, sS, eB, sT, Mr, sU, sV, a6, Ms, Mt, sW int32
	var sX, id, sY, sZ, s0, s1, Mu, eC, eD, eE, s2, ie, Mv, a7, a8, s3 int32
	var s4, ig, Mw, s5, Mx, ih, s6, My, s7, ii, Mz, s8, s9, ta, tb, ij int32
	var MA, tc, MB, td, te, tf, a9, ik, tg, th, ti, ba, tj, MC, eF, MD int32
	var ME, tk, MF, MG, il, MH, MI, tl, MJ, im, tm, tn, eG, MK, ML, to int32
	var in, e, tp, tq, MM, io, MN, tr, MO, MP, ts, ip, iq, ir, tt, tu int32
	var tv, is, tw, tx, MQ, it, MR, ty, MS, MT, tz, iu, iv, iw, tA, tB int32
	var tC, ix, tD, tE, MU, iy, MV, tF, MW, MX, tG, iz, iA, iB, tH, tI int32
	var tJ, iC, iD, tK, MY, iE, MZ, tL, M0, M1, tM, iF, iG, iH, tN, tO int32
	var tP, iI, tQ, tR, M2, iJ, M3, tS, M4, M5, tT, iK, iL, iM, tU, tV int32
	var tW, iN, iO, tX, M6, iP, M7, tY, M8, M9, tZ, iQ, iR, iS, t0, t1 int32
	var t2, iT, t3, t4, Na, iU, Nb, t5, Nc, Nd, t6, iV, iW, iX, t7, t8 int32
	var t9, iY, iZ, ua, Ne, i0, Nf, ub, Ng, Nh, uc, i1, i2, i3, ud, ue int32
	var uf, i4, ug, uh, Ni, i5, Nj, ui, Nk, Nl, uj, i6, i7, i8, uk, ul int32
	var um, i9, un, uo, Nm, ja, Nn, up, No, Np, uq, jb, jc, jd, ur, us int32
	var ut, je, uu, uv, Nq, jf, Nr, uw, Ns, Nt, ux, jg, jh, ji, uy, uz int32
	var uA, jj, jk, uB, Nu, jl, Nv, uC, Nw, Nx, uD, jm, jn, jo, uE, uF int32
	var uG, jp, Ny, cT, Nz, NA, jq, P, jr, eH, NB, uH, uI, NC, cU, ND int32
	var js, NE, ay, eI, uJ, NF, cV, uK, uL, v, cW, cX, b5, NG, D, uM int32
	var NH, NI, uN, NJ, NK, jt, uO, NL, uP, ju, NM, eJ, ar, jv, uQ, NN int32
	var jw, uR, NO, jx, uS, uT, NP, uU, jy, NQ, uV, cY, NR, uW, NS, uX int32
	var NT, uY, H, uZ, NU, NV, u0, u1, jz, u2, u3, u4, u5, NW, eK, eL int32
	var eM, u6, jA, NX, bb, bc, u7, u8, jB, NY, u9, NZ, jC, va, N0, vb int32
	var jD, N1, vc, vd, ve, vf, jE, N2, vg, N3, vh, vi, vj, bd, vk, vl int32
	var cZ, b6, N4, E, N5, N6, N7, N8, N9, vm, jF, Oa, eN, az, jG, vn int32
	var Ob, jH, vo, Oc, jI, vp, vq, Od, vr, jJ, Oe, vs, Of, vt, Og, vu int32
	var Oh, vv, Oi, jK, vw, vx, jL, c0, vy, vz, Oj, vA, c1, Q, vB, eO int32
	var vC, eP, vD, jM, eQ, Ok, Ol, Om, On, jN, jO, vE, vF, vG, jP, vH int32
	var Oo, vI, vJ, vK, vL, Op, eR, vM, vN, b7, vO, vP, Oq, vQ, Or, Os int32
	var Ot, jQ, jR, vR, vS, jS, vT, vU, Ou, vV, vW, vX, Ov, vY, c2, jT int32
	var be, jU, vZ, Ow, v0, Ox, jV, eS, jW, c3, jX, jY, Oy, v1, Oz, OA int32
	var v2, ag, jZ, v3, v4, j0, OB, b8, j1, v5, v6, OC, j2, OD, v7, OE int32
	var j3, OF, v8, v9, OG, j4, wa, OH, j5, j6, OI, j7, wb, k, j8, OJ int32
	var i, eT, wc, OK, b9, as, wd, j9, we, eU, OL, OM, ON, OO, ka, kb int32
	var wf, wg, kc, wh, wi, OP, wj, wk, wl, wm, eV, wn, kd, OQ, wo, wp int32
	var eW, wq, ke, wr, ws, wt, wu, kf, wv, eX, ww, OR, OS, OT, OU, kg int32
	var kh, wx, wy, wz, ki, wA, OV, wB, wC, wD, kj, kk, kl, aA, wE, ca int32
	var km, kn, wF, wG, wH, wI, wJ, wK, wL, bf, wM, wN, c4, ko, kp, wO int32
	var wP, wQ, wR, kq, wS, wT, OW, wU, OX, wV, kr, ks, kt, wW, ku, OY int32
	var OZ, O0, wX, O1, wY, O2, kv, eY, wZ, O3, O4, O5, kw, O6, O7, kx int32
	var w0, ky, ah, w1, Z, O8, eZ, O9, Pa, Pb, Pc, Pd, Pe, Pf, w2, Pg int32
	var Ph, Pi, kz, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, e0, w3, e1, kA, e2 int32
	var w4, Pr, kB, w5, kC, w6, w7, kD, w8, cb, e3, w9, xa, e4, Ps, Pt int32
	var xb, Pu, Pv, xc, xd, Pw, Px, xe, kE, Py, e5, xf, e6, kF, e7, xg int32
	var Pz, kG, xh, kH, xi, xj, kI, xk, cc, e8, xl, xm, e9, PA, PB, xn int32
	var PC, PD, xo, xp, PE, PF, xq, kJ, aa, PG, at, fa, fb, PH, t, PI int32
	var PJ, xr, PK, kK, c5, PL, PM, kL, PN, xs, fc, PO, PP, PQ, xt, PR int32
	var kM, kN, xu, xv, xw, kO, xx, xy, c6, kP, PS, PT, xz, kQ, PU, xA int32
	var PV, xB, xC, xD, fd, c7, fe, xE, xF, xG, xH, xI, PW, xJ, bg, kR int32
	var PX, PY, PZ, c8, xK, xL, P0, P1, xM, xN, kS, xO, xP, xQ, xR, P2 int32
	var ff, fg, fh, xS, kT, P3, bh, bi, xT, xU, kU, P4, xV, P5, kV, xW int32
	var P6, xX, kW, P7, xY, xZ, x0, x1, kX, P8, x2, P9, x3, x4, x5, bj int32
	var Qa, Qb, Qc, x6, kY, fi, x7, x8, fj, kZ, x9, ya, k0, yb, yc, yd int32
	var ye, Qd, fk, fl, fm, yf, k1, Qe, bk, bl, yg, yh, k2, Qf, yi, Qg int32
	var k3, yj, Qh, yk, k4, Qi, yl, ym, yn, yo, k5, Qj, yp, Qk, yq, yr int32
	var ys, bm, Ql, yt, yu, yv, Qm, aB, yw, bn, yx, yy, c9, yz, yA, Qn int32
	var yB, da, R, yC, fn, yD, fo, yE, k6, fp, Qo, Qp, Qq, Qr, k7, k8 int32
	var yF, yG, yH, k9, yI, Qs, yJ, yK, yL, yM, Qt, fq, yN, yO, cd, yP int32
	var yQ, Qu, yR, Qv, Qw, Qx, la, lb, yS, yT, lc, yU, yV, Qy, yW, yX int32
	var yY, Qz, yZ, db, ld, bo, le, y0, QA, y1, QB, lf, fr, lg, dc, lh int32
	var li, QC, y2, QD, QE, y3, ai, lj, y4, y5, lk, QF, ce, ll, y6, y7 int32
	var QG, lm, QH, y8, QI, ln, QJ, y9, za, QK, lo, zb, QL, lp, lq, QM int32
	var zc, p, QN, z, fs, zd, QO, lr, ls, lt, lu, QP, ze, zf, zg, zh int32
	var zi, zj, zk, zl, zm, zn, zo, QQ, zp, zq, zr, ft, lv, zs, lw, lx int32
	var ly, fu, zt, lz, lA, zu, dd, zv, aC, QR, QS, QT, QU, QV, QW, QX int32
	var zw, QY, QZ, zx, zy, lB, zz, zA, zB, zC, Q0, fv, fw, fx, zD, lC int32
	var Q1, bp, bq, zE, zF, lD, Q2, zG, Q3, lE, zH, Q4, zI, lF, Q5, zJ int32
	var zK, zL, zM, lG, Q6, zN, Q7, zO, zP, zQ, br, lH, zR, zS, zT, zU int32
	var bs, Q8, fy, Q9, Ra, zV, Rb, Rc, lI, Rd, Re, zW, Rf, lJ, zX, zY int32
	var fz, Rg, Rh, zZ, aD, z0, de, z1, z2, Ri, z3, df, S, z4, fA, z5 int32
	var fB, z6, lK, fC, Rj, Rk, Rl, Rm, lL, lM, z7, z8, z9, lN, Aa, Rn int32
	var Ab, Ac, Ad, Ae, Ro, fD, Af, Ag, cf, Ah, Ai, Rp, Aj, Rq, Rr, Rs int32
	var lO, lP, Ak, Al, lQ, Am, An, Rt, Ao, Ap, Aq, Ru, Ar, dg, lR, bt int32
	var lS, As, Rv, At, Rw, lT, fE, lU, dh, lV, lW, Rx, Au, Ry, Rz, Av int32
	var aj, lX, Aw, Ax, lY, RA, cg, lZ, Ay, Az, RB, l2, RC, AA, RD, l3 int32
	var RE, AB, AC, RF, l4, AD, RG, l5, l6, RH, AE, f, RI, d, di, dj int32
	var RJ, RK, RL, RM, AF, AG, AH, AI, RN, AJ, RO, RP, RQ, AK, AL, AM int32
	var l7, RR, RS, AN, AO, AP, AQ, fF, AR, AS, l8, AT, RT, AU, AV, ak int32
	var AW, AX, RU, RV, RW, RX, RY, RZ, R0, R1, AY, l9, AZ, A0, A1, A2 int32
	var ma, A3, A4, R2, A5, A6, A7, mb, A8, R3, mc, A9, Ba, R4, R5, Bb int32
	var Bc, Bd, Be, Bf, Bg, R6, md, R7, R8, Bh, me, fG, mf, R9, Sa, Bi int32
	var Bj, mg, mh, Sb, Sc, Sd, Bk, mi, Se, Sf, Bl, Sg, Bm, fH, mj, Bn int32
	var mk, ml, mm, fI, Bo, mn, mo, Bp, Sh, Si, ch, mp, Sj, Sk, Bq, Br int32
	var mq, Bs, Bt, Bu, Bv, Sl, fJ, fK, fL, Bw, mr, Sm, bu, bv, Bx, By int32
	var ms, Sn, Bz, So, mt, BA, Sp, BB, mu, Sq, BC, BD, BE, BF, mv, Sr int32
	var BG, Ss, BH, BI, BJ, bw, St, BK, fM, mw, BL, mx, my, mz, fN, BM int32
	var mA, mB, BN, Su, Sv, BO, mC, mD, BP, dk, BQ, BR, Sw, Sx, Sy, ci int32
	var BS, BT, Sz, SA, BU, BV, mE, BW, BX, BY, BZ, SB, fO, fP, fQ, B0 int32
	var mF, SC, bx, by, B1, B2, mG, SD, B3, SE, mH, B4, SF, B5, mI, SG int32
	var B6, B7, B8, B9, mJ, SH, Ca, SI, Cb, Cc, Cd, bz, SJ, SK, SL, Ce int32
	var mK, mL, Cf, SM, dl, mM, mN, Cg, mO, Ch, mP, Ci, mQ, Cj, Ck, mR int32
	var Cl, Cm, Cn, mS, Co, Cp, Cq, Cr, SN, fR, fS, fT, Cs, mT, SO, bA int32
	var bB, Ct, Cu, mU, SP, Cv, SQ, mV, Cw, SR, Cx, mW, SS, Cy, Cz, CA int32
	var CB, mX, ST, CC, SU, CD, CE, CF, bC, SV, CG, CH, CI, SW, al, CJ int32
	var fU, CK, mY, CL, fV, CM, CN, SX, mZ, CO, bD, CP, dm, CQ, CR, SY int32
	var CS, dn, T, CT, fW, CU, fX, CV, m0, fY, SZ, S0, S1, S2, m1, m2 int32
	var CW, CX, CY, m3, CZ, S3, C0, C1, C2, C3, S4, fZ, C4, C5, cj, C6 int32
	var C7, S5, C8, S6, S7, S8, m4, m5, C9, Da, m6, Db, Dc, S9, Dd, De int32
	var Df, Ta, Dg, do, m7, bE, m8, Dh, Tb, Di, Tc, m9, f0, na, dp, nb int32
	var nc, Td, Dj, Te, Tf, Dk, am, nd, Dl, Dm, ne, Tg, ck, nf, Dn, Do int32
	var Th, ng, Ti, Dp, Tj, nh, Tk, Dq, Dr, Tl, ni, Ds, Tm, nj, nk, Tn int32
	var Dt, l, To, h, cl, cm, an, Tp, Tq, Tr, Ts, Tt, nl, nm, Du, Dv int32
	var nn, Dw, Tu, Tv, Tw, Tx, Dx, Dy, Dz, f1, DA, DB, DC, Ty, Tz, TA int32
	var dq, DD, DE, TB, TC, DF, DG, no, DH, DI, DJ, DK, TD, f2, f3, f4 int32
	var DL, np, TE, bF, bG, DM, DN, nq, TF, DO, TG, nr, DP, TH, DQ, ns int32
	var TI, DR, DS, DT, DU, nt, TJ, DV, TK, DW, DX, DY, bH, TL, TM, TN int32
	var DZ, nu, f5, nv, nw, D0, nx, D1, ny, D2, D3, D4, D5, D6, nz, D7 int32
	var D8, D9, Ea, TO, f6, f7, f8, Eb, nA, TP, bI, bJ, Ec, Ed, nB, TQ int32
	var Ee, TR, nC, Ef, TS, Eg, nD, TT, Eh, Ei, Ej, Ek, nE, TU, El, TV int32
	var Em, En, Eo, bK, TW, Ep, Eq, Er, TX, Es, bL, Et, nF, Eu, f9, Ev int32
	var Ew, TY, nG, Ex, aE, Ey, Ez, ga, gb, x, TZ, EA, dr, cn, EB, EC int32
	var ED, nH, gc, T1, T2, T3, T4, nI, nJ, EE, EF, EG, EH, nK, T5, EI int32
	var EJ, EK, EL, bM, EM, EN, co, EO, EP, T6, EQ, T7, T8, T9, nL, nM int32
	var ER, ES, nN, ET, EU, Ua, EV, EW, EX, gd, EY, nO, Ub, EZ, E0, ge int32
	var E1, nP, E2, E3, E4, E5, nQ, E6, gf, E7, Uc, Ud, Ue, Uf, nR, nS int32
	var E8, E9, Fa, nT, Fb, Ug, Fc, Fd, Fe, nU, nV, nW, Ff, Fg, nX, Fh int32
	var Uh, Fi, Fj, nY, nZ, Fk, n0, Fl, Fm, cp, Fn, Fo, Ui, Uj, Fp, Uk int32
	var Ul, n1, n2, Fq, Fr, Fs, n3, Ft, Fu, Um, Fv, Fw, n4, Fx, Fy, Un int32
	var Fz, ao, n5, FA, FB, n6, Uo, cq, n7, FC, FD, Up, n8, Uq, FE, Ur int32
	var n9, Us, FF, FG, Ut, oa, FH, Uu, ob, cr, U, V, cs, bN, oc, FI int32
	var Uv, FJ, Uw, Ux, od, bO, I, oe, of, Uy, FK, FL, gg, gh, FM, FN int32
	var FO, FP, FQ, FR, og, FS, FT, ct, oh, gi, Uz, FU, UA, FV, UB, UC int32
	var oi, oj, FW, ok, ol, FX, UD, FY, FZ, UE, gj, ds, om, F0, F1, on int32
	var F2, F3, cu, oo, op, F4, UF, F5, F6, F7, gk, oq, F8, F9, Ga, UG int32
	var UH, UI, Gb, Gc, Gd, or, os, UJ, Ge, Gf, Gg, Gh, gl, Gi, Gj, ot int32
	var Gk, UK, Gl, Gm, ap, Gn, Go, UL, UM, UN, UO, UP, UQ, UR, US, Gp int32
	var ou, Gq, Gr, Gs, Gt, ov, Gu, Gv, UT, Gw, Gx, Gy, ow, Gz, UU, ox int32
	var GA, GB, UV, UW, GC, GD, GE, GF, GG, GH, UX, oy, UY, UZ, GI, oz int32
	var gm, oA, U0, U1, GJ, GK, oB, oC, U2, U3, U4, GL, cv, U5, U6, GM int32
	var U7, U8, U9, Va, dt, GN, GO, Vb, J, Vc, GP, GQ, oD, GR, GS, GT int32
	var GU, Vd, gn, gp, gq, GV, oE, Ve, bP, bQ, GW, GX, oF, Vf, GY, Vg int32
	var oG, GZ, Vh, G2, oH, Vi, G3, G4, G5, G6, oI, Vj, G7, Vk, G8, G9 int32
	var Ha, bR, Vl, Vm, Vn, Vo, Hb, oJ, gr, Hc, gs, Hd, K, He, oK, Hf int32
	var Hg, Hh, Hi, Vp, gt, gu, gv, Hj, oL, Vq, bS, bT, Hk, Hl, oM, Vr int32
	var Hm, Vs, oN, Hn, Vt, Ho, oO, Vu, Hp, Hq, Hr, Hs, oP, Vv, Ht, Vw int32
	var Hu, Hv, Hw, bU, Vx, Hx, Hy, Hz, HA, Vy, HB, aF, HC, cw, HD, oQ int32
	var HE, gw, HF, HG, Vz, oR, HH, HI, gx, L, W, w, VA, VB, gy, gz int32
	var X, bV, aG, gA, HJ, cx, HK, HL, VC, HM, VD, VE, VF, oS, oT, HN int32
	var HO, oU, HP, HQ, VG, HR, HS, HT, gB, VH, HU, HV, HW, HX, HY, HZ int32
	var VI, VJ, H0, VK, H1, VL, VM, du, H2, VN, bW, VO, VP, oV, N, G int32
	var Y, H3, dv, bX, VQ, VR, H4, H5, H6, H7, H8, gC, VS, VT, oW, oX int32
	var VU, gD, VV int32
	var VW, H9, oY, VX, aH, bY, Ia, oZ, Ib, Ic, VY, Id, VZ, gE, Ie, V0 int64
	var If, V1, gF, Ig, V2, Ih, V3, gG, Ii, Ij, Ik, o0, V4, Il, V5, Im int64
	var dw, V6, gH, In, V7, V8, V9, Wa, Wb, Wc, Wd, We, Io, Ip, Iq, Wf int64
	var Wg, Wh, dx, Wi, dy, Wj, Ir, Is, It, dz, Wk, Iu, Iv, Iw, dA, Ix int64
	var Iy int64
	var Wl, Wm, A, o1, Iz, Wn, Wo, B, o2, IA, Wp, Wq, C, o3, IB float64
	_, _, _, _, _, _, _, _, _ = Jx, Jy, Jz, N7, Qc, Sv, SL, TN, Vo
	F = 0
	IC = m.G0
	c = IC - 400
	m.G0 = c
	ID = *(*int32)(unsafe.Add(a, uint32(l1)))
	VW = *(*int64)(unsafe.Add(a, uint32(ID-8)))
	IE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 124
	*(*uint32)(unsafe.Add(a, uint32(c)+132)) = uint32(VW)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = IE
	IF = *(*int32)(unsafe.Add(a, uint32(l1)))
	IG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if IG != 0 {
		goto c8
	}
	gI = 8637704
c9:
	H9 = *(*int64)(unsafe.Add(a, uint32(gI)))
	if H9&-4294967296 == -489626271744 {
		goto da
	}
	IH = m.G0
	u = IH - 16
	m.G0 = u
	oY = *(*int64)(unsafe.Add(a, uint32(gI)))
	if oY&-4294967296 == -498216206336 {
		goto db
	}
	aH = oY
dc:
	bY = aH & -4294967296
	if bY != -541165879296 {
		goto dd
	}
	m.StepsLeft = b - 1
	IM = Fn1778(m, l0, base.I32_wrap_i64(aH), 0)
	a = m.M
	b = m.StepsLeft
	aq = IM
g:
	m.G0 = u + 16
	cy = aq
de:
	if cy == 0 {
		goto df
	}
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if I3&16 != 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	o6 = Fn5955(m, cy, l0)
	a = m.M
	b = m.StepsLeft
	o7 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = o7
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = o6
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = o8
	if o6 == 0 {
		goto dh
	}
	au = c + 120
di:
	I5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Ia = *(*int64)(unsafe.Add(a, uint32(gJ+40)))
	if Ia&-4294967296 != -523986010112 {
		goto dj
	}
dk:
	dB = 0
	m.StepsLeft = b - 1
	I6 = Fn7544(m, l0, c+132)
	a = m.M
	b = m.StepsLeft
	if I6 == dB {
		dv = dB
		bX = c
		goto I
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+132))
	oZ = *(*int64)(unsafe.Add(a, uint32(pa+32)))
	pb = 16
	gK = *(*int32)(unsafe.Add(a, uint32(pa+pb)))
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if I7&pb == 0 {
		goto dl
	}
	cz = gK
dm:
	gL = 0
	I8 = m.G0
	pd = 16
	aI = I8 - pd
	m.G0 = aI
	pe = *(*int32)(unsafe.Add(a, uint32(cz)))
	if pe&pd == gL {
		goto dn
	}
	aJ = cz
	dC = pe
do:
	if dC&1024 == 0 {
		goto dp
	}
	dD = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	pf = dD + 1
	m.StepsLeft = b - 1
	pg = Fn1061(m, pf)
	a = m.M
	b = m.StepsLeft
	if pg == 0 {
		goto dq
	}
	dE = pg
	pi = dC
dr:
	if dD != 0 {
		goto ds
	}
dt:
	Jg = 0
	*(*uint8)(unsafe.Add(a, uint32(dE+dD))) = uint8(Jg)
	av = dE
an:
	m.G0 = aI + 16
	if av == 0 {
		dv = dB
		bX = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 769
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 260
	pk = base.I32_wrap_i64(oZ)
	Jh = base.B2i32(oZ&-4294967296 == -523986010112)
	if oZ&-4294967296 == -523986010112 {
		goto du
	}
	gP = pk & 3
dv:
	if gP == 2 {
		goto dw
	}
	pl = 513
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = pl
	pm = int32(uint32(pk)>>7)&1 | Jh
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = pm
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	pn = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if base.B2i32(gQ == 0)|base.B2i32(gQ != pn) != 0 {
		gU = gQ
		gV = pn
		goto a6
	}
	gR = av + 1
	gS = 8522473
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if dF == 0 {
		gU = dF
		gV = gT
		goto a6
	}
	po = 1
	if dF == gT {
		gR = gR + po
		gS = gS + po
		goto dy
	}
	gU = dF
	gV = gT
a6:
	if gU-gV != 0 {
		goto dz
	}
	cA = 8637602
dA:
	gW = c + 176
	Ji = m.G0
	cB = Ji - 48
	m.G0 = cB
	Jj = *(*int32)(unsafe.Add(a, uint32(c+304)))
	if 0 < Jj {
		cJ = F
		goto J
	}
	if cA != 0 {
		dH = cA
		goto T
	}
	pp = *(*int32)(unsafe.Add(a, _consts[41]))
	if pp == 0 {
		goto dB
	}
	dG = pp
dC:
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+4)))
	switch Jl {
	case 0:
		dH = 8637602
		goto T
	case 1:
		goto dD
	case 2:
		goto dE
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8610663
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	VU = m.G0
	gD = VU - 16
	m.G0 = gD
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = oW
	*(*int32)(unsafe.Add(a, uint32(gD))) = oX
	m.StepsLeft = b - 1
	VV = Fn10873(m, 8584077, gD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = VV
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	VS = *(*int32)(unsafe.Add(a, uint32(gC)+124))
	VT = *(*int32)(unsafe.Add(a, uint32(gC)+128))
	*(*int32)(unsafe.Add(a, uint32(VS))) = VT
	m.G0 = gC + 400
	m.StepsLeft = b
	return H8
c8:
	gI = IF
	goto c9
da:
	cy = base.I32_wrap_i64(H9)
	goto de
dF:
	I0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[29])))
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+1300))
	aq = I2
	goto g
dG:
	IY = *(*int32)(unsafe.Add(a, uint32(u)))
	IZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(IY))) = IZ
	aq = 0
	goto g
db:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = oY
	*(*int32)(unsafe.Add(a, uint32(u))) = l0 + 52
	II = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = II
	m.StepsLeft = b - 1
	IJ = Fn6869(m, l0, 3, u+8)
	a = m.M
	b = m.StepsLeft
	if IJ == 0 {
		goto dG
	}
	VX = *(*int64)(unsafe.Add(a, uint32(u)+8))
	IK = *(*int32)(unsafe.Add(a, uint32(u)))
	IL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(IK))) = IL
	aH = VX
	goto dc
dH:
	if uint64(aH) <= 18446743528248705023 {
		goto dI
	}
	if bY <= -493921239041 {
		goto dJ
	}
	if bY != -493921239040 {
		goto dK
	}
	*(*uint32)(unsafe.Add(a, uint32(u)+8)) = uint32(aH)
	*(*int32)(unsafe.Add(a, uint32(u))) = l0 + 32
	IR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = IR
	m.StepsLeft = b - 1
	IS = Fn5390(m, l0, u+8, 10)
	a = m.M
	b = m.StepsLeft
	IT = *(*int32)(unsafe.Add(a, uint32(u)))
	IU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(IT))) = IU
	aq = IS
	goto g
dd:
	if bY != -489626271744 {
		goto dH
	}
	aq = base.I32_wrap_i64(aH)
	goto g
dI:
	m.StepsLeft = b - 1
	IN = Fn1790(m, l0, base.F64_reinterpret_i64(aH), 10)
	a = m.M
	b = m.StepsLeft
	aq = IN
	goto g
a8:
	IV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[29])))
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+2112))
	aq = IX
	goto g
dJ:
	if bY == -532575944704 {
		goto dF
	}
	if bY != -515396075520 {
		goto a8
	}
	IO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	IP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[29])))
	if base.I32_wrap_i64(aH) != 0 {
		goto dL
	}
	o4 = 544
dM:
	IQ = *(*int32)(unsafe.Add(a, uint32(IP+o4)))
	aq = IQ
	goto g
dL:
	o4 = 1876
	goto dM
dK:
	if bY != -485331304448 {
		goto a8
	}
	o5 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, o5)
	a = m.M
	b = m.StepsLeft
	aq = o5
	goto g
df:
	H8 = 0
	gC = c
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(H6))) = H7
	H8 = H4
	gC = H5
	goto a7
I:
	VQ = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	VR = *(*int32)(unsafe.Add(a, uint32(bX)+116))
	H4 = dv
	H5 = bX
	H6 = VQ
	H7 = VR
	goto a9
a:
	H3 = *(*int32)(unsafe.Add(a, uint32(G)+180))
	if H3 == Y {
		dv = N
		bX = G
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, H3)
	a = m.M
	b = m.StepsLeft
	dv = N
	bX = G
	goto I
dN:
	*(*int64)(unsafe.Add(a, uint32(H2))) = base.I64_extend_i32_u(du) | -489626271744
	N = 1
	G = gy
	Y = gz
	goto a
dO:
	bW = 0
	switch L&-2 - 2 {
	case 0:
		goto dP
	default:
		N = bW
		G = c
		Y = w
		goto a
	case 2:
		goto dQ
	case 4:
		goto dR
	case 6:
		goto dS
	case 8:
		goto dT
	}
ba:
	aG = 0
	if bV != 0 {
		goto dU
	}
	gA = 2
dV:
	if uint32(X) <= 15 {
		goto dW
	}
	m.StepsLeft = b - 1
	VI = Fn330(m, gA, X)
	a = m.M
	b = m.StepsLeft
	if VI != 0 {
		goto aq
	}
	if uint32(X) < 1073741823 {
		goto h
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	H0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = VJ + H0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	VK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = VK - H0
	H1 = aG
dX:
	du = H1
bb:
	if du == 0 {
		N = aG
		G = gy
		Y = gz
		goto a
	}
	H2 = I5 - 16
	VN = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if VN != 0 {
		goto dN
	}
	*(*int64)(unsafe.Add(a, uint32(H2))) = -523986010112
	N = 1
	G = gy
	Y = gz
	goto a
b:
	if L&1 != 0 {
		goto dO
	}
	VA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	VB = *(*int32)(unsafe.Add(a, uint32(c)+180))
	gy = c
	gz = w
	X = VA
	bV = VB
	goto ba
ar:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+136))
	Ix = 0
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = Ix
	Iy = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = Iy
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = Ix
	om = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(om)
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = Iy
	F0 = c + 336
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = F0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = om
	F1 = c + 368
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = F1
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = om
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = ds
	if gj != 0 {
		goto dY
	}
	on = c + 136 | 4
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = on
	if ds == 0 {
		goto d0
	}
	F3 = 0
	cu = F3
	oo = F3
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(cu+on))))
	if uint32((op&223-65)&255) < 26 {
		F5 = 1
		goto bc
	}
	if uint32((op-48)&255) < 10 {
		F5 = 2
		goto bc
	}
	F4 = 0
	if base.B2i32(base.B2i32(cu == F4)|base.B2i32(op != 45) == F4)&base.B2i32(uint32(cu+1) < uint32(ds)) != 0 {
		gk = cu
		oq = oo
		goto as
	}
	UF = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+396)) = uint8(UF)
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = 0
d2:
	F8 = c + 260
	F9 = c + 304
	m.StepsLeft = b - 1
	Fn2198(m, c+385, F8, F9, c+388)
	a = m.M
	b = m.StepsLeft
	Ga = 7
	UG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+387)))
	if UG&1 == 0 {
		cw = Ga
		goto U
	}
	UH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+396)))
	if UH != 0 {
		cw = Ga
		goto U
	}
	m.StepsLeft = b - 1
	Fn2187(m, F8, F9)
	a = m.M
	b = m.StepsLeft
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+262)))
	if UI == 0 {
		goto d3
	}
	or = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = or
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 137438953472
	os = 0
	UJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(c)+313)))
	if Ge != 0 {
		goto d4
	}
	Gf = os
d5:
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+318)))
	if Gg != 0 {
		goto d6
	}
	Gh = 0
d7:
	gl = 0
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if Gi == gl {
		ow = gl
		goto bd
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(c)+324))
	ot = 9
	Gk = Gi*ot - ot
	UK = base.I32_div_u_s(Gk, ot)
	Gl = UK + 1
	Gm = Gl & 7
	if 63 <= uint32(Gk) {
		goto d8
	}
	Gs = Gj
	Gt = gl
d9:
	ov = Gs
	Gu = Gm * 9
	Gv = Gt
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UT = int32(*(*uint8)(unsafe.Add(a, uint32(ov))))
	Gw = Gv + UT + 1
	Gx = 9
	Gy = Gu - Gx
	if Gy != 0 {
		ov = ov + Gx
		Gu = Gy
		Gv = Gw
		goto ea
	}
	ow = Gw
bd:
	Gz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if Gz != 0 {
		goto eb
	}
	GF = os
ec:
	GG = ow + (UJ + Gf + Gh) + GF
	GH = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if GH != 0 {
		goto ed
	}
	oy = GG
ee:
	if 33 <= uint32(oy) {
		goto ef
	}
	GI = or
eg:
	m.StepsLeft = b - 1
	oz = Fn2205(m, c+304, GI)
	a = m.M
	b = m.StepsLeft
	gm = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if uint32(oz) <= uint32(gm) {
		goto eh
	}
	oA = oz - gm
	U0 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(U0-gm) < uint32(oA) {
		goto ei
	}
	GK = gm
ej:
	oB = GK + oA
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = oB
	oC = oB
el:
	U2 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if U2 == oC {
		goto em
	}
	GL = oC
en:
	cv = 0
	U5 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*uint8)(unsafe.Add(a, uint32(U5+GL))) = uint8(cv)
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	GM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = U6 + GM
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cv
	U7 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	U8 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	U9 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	Va = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	dt = Fn8463(m, U7, U8, U9, Va, c+388)
	a = m.M
	b = m.StepsLeft
	GN = *(*int32)(unsafe.Add(a, uint32(c)+388))
	GO = GN - GM
	if GO == cv {
		gr = cv
		goto at
	}
	if GO != 14 {
		oJ = GN
		goto be
	}
	Vb = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if uint32(dt) <= uint32(Vb) {
		goto bf
	}
	J = c + 176
	Vc = *(*int32)(unsafe.Add(a, uint32(c)+184))
	GP = dt - Vc
	if GP != 1 {
		goto eo
	}
	gn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if gn == c+192 {
		goto ep
	}
	gp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if gp == 0 {
		goto eq
	}
	if 536870911 < uint32(gp) {
		goto au
	}
	gq = 1
	GV = gp << 2
	bP = gp<<(uint(gq)%32) | base.B2i32(uint32(gq) < uint32(gq<<(uint(0-base.I32_clz(GV-gq))%32)-GV))
	bQ = gn
av:
	if c+192 == bQ {
		goto er
	}
	G4 = 1
	G5 = bP << (uint(G4) % 32)
	m.StepsLeft = b - 1
	G6 = Fn1064(m, bQ, G5)
	a = m.M
	b = m.StepsLeft
	if G6 != 0 {
		G9 = G6
		goto bg
	}
	oI = *(*int32)(unsafe.Add(a, uint32(J)))
	if oI&1 == 0 {
		goto es
	}
	G7 = oI & -2
	Vk = *(*int32)(unsafe.Add(a, uint32(G7)+112))
	m.StepsLeft = b - 1
	G8 = Fn5610(m, Vk, 2, G5, bQ, G7)
	a = m.M
	b = m.StepsLeft
	if G8 != 0 {
		G9 = G8
		goto bg
	}
	bR = 0
m:
	if bR != 0 {
		goto bf
	}
	aF = 5
n:
	HC = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if HC == or {
		cw = aF
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, HC)
	a = m.M
	b = m.StepsLeft
	cw = aF
U:
	HD = *(*int32)(unsafe.Add(a, uint32(c)+376))
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 0
	if HD != 0 {
		goto et
	}
eu:
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+356))
	HE = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if HE != 0 {
		goto ev
	}
	oR = oQ
ew:
	if oR != F1 {
		goto ex
	}
ey:
	HH = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if F0 != HH {
		goto ez
	}
eA:
	HI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = gx
	if HI == gx {
		L = cw
		W = gx
		w = ga
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, HI)
	a = m.M
	b = m.StepsLeft
	L = cw
	W = gx
	w = ga
	goto b
o:
	cs = c + 136 | 4
	bN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	oc = *(*int32)(unsafe.Add(a, uint32(bN)))
	if oc&1024 != 0 {
		goto eB
	}
	Ux = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if oc&64 != 0 {
		goto eC
	}
	od = Ux
eD:
	if od != 0 {
		goto eE
	}
	bO = 2
eF:
	I = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if uint32(I) <= 15 {
		goto eG
	}
	if uint32(I) <= uint32(I) {
		goto eH
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = U
	G = c
	Y = V
	goto a
p:
	U = 0
	V = cr
	goto c
bh:
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = dA
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dA
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dA
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dA
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = dA
	gb = *(*int32)(unsafe.Add(a, uint32(c)+120))
	x = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = x
	if 31 < uint32(x) {
		goto K
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	EA = *(*int32)(unsafe.Add(a, uint32(gb)))
	if EA&64 != 0 {
		goto eI
	}
	dr = TZ
eJ:
	if EA&1024 != 0 {
		goto eK
	}
	if dr != 0 {
		goto eL
	}
	bM = 2
eM:
	if 15 < uint32(x) {
		goto eN
	}
	if x == 0 {
		goto o
	}
	EM = x & 3
	EN = 0
	if 4 <= uint32(x) {
		goto eO
	}
	ER = F
	ES = EN
eP:
	nN = bM + ER<<1
	ET = EM
	EU = ES
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ua = int32(*(*uint16)(unsafe.Add(a, uint32(nN))))
	EV = Ua | EU
	EW = ET - 1
	if EW != 0 {
		nN = nN + 2
		ET = EW
		EU = EV
		goto eQ
	}
	EX = EV
eR:
	if 127 < uint32(EX&65535) {
		goto K
	}
	goto o
eS:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 137438953472
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l0 | ha
	o = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = o
	pR = base.I32_wrap_i64(Ib)
	b2 = int32(uint32(pR)>>6) & ha
	switch int32(uint32(pR)>>2) & 15 {
	case 0:
		Ez = b2
		ga = o
		goto bh
	case 1:
		goto eT
	case 2:
		goto eU
	case 3:
		goto eV
	case 4:
		goto eW
	case 5:
		goto eX
	case 6:
		goto eY
	case 7:
		goto eZ
	case 8:
		goto e0
	case 9:
		goto e1
	default:
		gy = c
		gz = o
		X = F
		bV = o
		goto ba
	}
dh:
	H4 = 0
	H5 = c
	H6 = o7
	H7 = o8
	goto a9
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0 + 24
	I4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = I4
	au = c + 120
	goto di
V:
	Ib = *(*int64)(unsafe.Add(a, uint32(dR)+16))
	if Ib&-4294967296 != -523986010112 {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 137438953472
	pP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l0 | pP
	pQ = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = pQ
	Ez = pP
	ga = pQ
	goto bh
e2:
	dR = gJ + 16
	n = o9
	cL = gJ
	goto V
dj:
	o9 = base.I32_wrap_i64(Ia)
	if o9 != 0 {
		goto e2
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	pc = Fn5955(m, gK, l0)
	a = m.M
	b = m.StepsLeft
	if pc == 0 {
		dv = dB
		bX = c
		goto I
	}
	cz = pc
	goto dm
dn:
	m.StepsLeft = b - 1
	gM = Fn5955(m, cz, l0)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		av = gL
		goto an
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(gM)))
	aJ = gM
	dC = I9
	goto do
dp:
	Ja = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if dC&64 != 0 {
		goto e3
	}
	gN = Ja
e4:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gN
	Jb = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = gN + Jb<<1
	m.StepsLeft = b - 1
	Fn6423(m, aI+12, l0, aI+4)
	a = m.M
	b = m.StepsLeft
	Jc = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	av = Jc
	goto an
e3:
	gN = aJ + 8
	goto e4
dq:
	Jd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gO = 0
	m.StepsLeft = b - 1
	ph = Fn5610(m, Jd, gO, pf, gO, l0)
	a = m.M
	b = m.StepsLeft
	if ph == gO {
		av = gL
		goto an
	}
	Je = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dE = ph
	pi = Je
	goto dr
ds:
	Jf = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if pi&64 != 0 {
		goto e5
	}
	pj = Jf
e6:
	base.MemoryCopy(m, dE, pj, dD)
	goto dt
e5:
	pj = aJ + 8
	goto e6
du:
	gP = 2
	goto dv
dw:
	pl = 512
	goto dx
dz:
	cA = av
	goto dA
J:
	m.G0 = cB + 48
	m.StepsLeft = b - 1
	dN = Fn1018(m, cA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn909(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_extend_i32_u(gP) | base.I64_extend_i32_u(pm)<<32
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = cJ
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = 8
	dO = dN + 1
	m.StepsLeft = b - 1
	dP = Fn909(m, dO)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		goto e7
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dP
	if dN != 0 {
		goto e9
	}
fa:
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(dN+dP))) = uint8(g5)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = g5
	pD = c + 260
	aw = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = g5
	if aw != 0 {
		goto fb
	}
fc:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int64)(unsafe.Add(a, uint32(cK+40))) = base.I64_extend_i32_u(ab)
	pI = cK + 16
	pJ = cK & -1048576
	Jw = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if Jw != 0 {
		dR = pI
		n = ab
		cL = cK
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(pJ)+32))
	Jx = 48
	Jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+48))))
	Jz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ax)+48)), base.Ui32(int32(1238))))
	JA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+48))))
	JB = *(*int32)(unsafe.Add(a, uint32(ax)+60))
	if uint32(JA) < uint32(JB) {
		dR = pI
		n = ab
		cL = cK
		goto V
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ax)))
	pL = ax + 60
	JC = *(*int32)(unsafe.Add(a, uint32(pK)+968))
	if JC != 0 {
		goto bi
	}
	pM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+48)))))
	JD = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pL)+8))
	if pN == -1 {
		goto fd
	}
	g9 = pN
fe:
	if uint32(pM) < uint32(g9) {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn3485(m, pK+832, ax, 5, pM, g9)
	a = m.M
	b = m.StepsLeft
bi:
	pO = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dR = pO + 16
	n = ab
	cL = pO
	goto V
T:
	gX = 0
	m.StepsLeft = b - 1
	dI = Fn8485(m, cB+12, dH, gX, gX, gX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn1061(m, 608)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto ff
	}
fg:
	*(*int32)(unsafe.Add(a, uint32(dI))) = 25543456
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+4)))
	if Js != 2 {
		cJ = g
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(dI)+28))
	if cI == 0 {
		cJ = g
		goto J
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	pB = 0
	if base.B2i32(g3 == pB)|base.B2i32(g3 == 25542640) == pB {
		goto fh
	}
fi:
	g4 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	pC = 0
	if base.B2i32(g4 == pC)|base.B2i32(g4 == 25542640) == pC {
		goto fj
	}
fk:
	if cI == 25542640 {
		cJ = g
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	cJ = g
	goto J
dB:
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = 0
	m.StepsLeft = b - 1
	Jk = Fn8475(m, cB+12)
	a = m.M
	b = m.StepsLeft
	dG = Jk
	goto dC
dD:
	dH = dG + 19
	goto T
dE:
	Jm = *(*int32)(unsafe.Add(a, uint32(dG)+28))
	pq = *(*int32)(unsafe.Add(a, uint32(Jm)+4))
	if pq != 0 {
		goto fl
	}
	pr = 8637602
fm:
	dH = pr
	goto T
fl:
	pr = pq
	goto fm
ff:
	if gW != 0 {
		goto fn
	}
	bZ = 0
fo:
	Jn = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(Jn)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(g))) = 25543032
	ps = g + 4
	Jo = m.G0
	dJ = Jo - 32
	m.G0 = dJ
	pt = *(*int32)(unsafe.Add(a, _consts[41]))
	if pt == 0 {
		goto fp
	}
	gY = pt
fq:
	if ps == gY {
		goto fr
	}
	gZ = g + 8
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if Jq != 2 {
		goto aw
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ps)+28))
	if cC == 0 {
		goto aw
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	pu = 0
	if base.B2i32(g0 == pu)|base.B2i32(g0 == 25542640) == pu {
		goto fs
	}
ft:
	g1 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	pv = 0
	if base.B2i32(g1 == pv)|base.B2i32(g1 == 25542640) == pv {
		goto fu
	}
fv:
	if cC == 25542640 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
aw:
	Jr = 0
	*(*uint8)(unsafe.Add(a, uint32(gZ))) = uint8(Jr)
	m.StepsLeft = b - 1
	Fn8478(m, gZ, gY+4)
	a = m.M
	b = m.StepsLeft
fr:
	m.G0 = dJ + 32
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+52)) = uint8(dK)
	pw = 25543456
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = pw
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 8496161
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = dK
	px = dI + 4
	m.StepsLeft = b - 1
	Fn8478(m, g+52, px)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = pw
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = 8475698
	m.StepsLeft = b - 1
	Fn8478(m, g+92, px)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+592)) = 3298534883840
	dL = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+532)) = uint16(dL)
	aK = 25837860
	*(*int32)(unsafe.Add(a, uint32(g)+528)) = aK
	*(*uint16)(unsafe.Add(a, uint32(g)+468)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(g)+464)) = aK
	*(*uint16)(unsafe.Add(a, uint32(g)+404)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(g)+400)) = aK
	*(*uint16)(unsafe.Add(a, uint32(g)+340)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = aK
	*(*int64)(unsafe.Add(a, uint32(g)+328)) = 256
	g2 = 34
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = g2
	*(*int32)(unsafe.Add(a, uint32(g)+264)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = g2
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+132)) = g2
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = aK
	if bZ <= dK {
		goto bj
	}
	if bZ&1 == 0 {
		goto fw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(gW)))
	cE = c + 180
	cF = bZ - 1
	switch int32(uint32(cD) >> 8) {
	case 0:
		goto fx
	case 1:
		goto fy
	case 2:
		goto fz
	case 3:
		goto fA
	default:
		b0 = cE
		b1 = cF
	}
L:
	if bZ == 1 {
		goto bj
	}
	dM = b0
	py = b1 + 2
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(dM)))
	switch int32(uint32(cG) >> 8) {
	case 0:
		goto fC
	case 1:
		goto fD
	case 2:
		goto fE
	case 3:
		goto fF
	default:
	}
W:
	cH = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	switch int32(uint32(cH) >> 8) {
	case 0:
		goto fG
	case 1:
		goto fH
	case 2:
		goto fI
	case 3:
		goto fJ
	default:
	}
X:
	pz = 2
	pA = py - pz
	if pz < pA {
		dM = dM + 8
		py = pA
		goto fB
	}
bj:
	m.StepsLeft = b - 1
	Fn8447(m, g)
	a = m.M
	b = m.StepsLeft
	goto fg
fn:
	bZ = 4
	goto fo
fp:
	*(*int32)(unsafe.Add(a, uint32(dJ)+28)) = 0
	m.StepsLeft = b - 1
	Jp = Fn8475(m, dJ+28)
	a = m.M
	b = m.StepsLeft
	gY = Jp
	goto fq
fs:
	m.StepsLeft = b - 1
	Fn1062(m, g0)
	a = m.M
	b = m.StepsLeft
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn1062(m, g1)
	a = m.M
	b = m.StepsLeft
	goto fv
fw:
	b0 = gW
	b1 = bZ
	goto L
fx:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cD
	b0 = cE
	b1 = cF
	goto L
fy:
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = cD
	b0 = cE
	b1 = cF
	goto L
fz:
	*(*int32)(unsafe.Add(a, uint32(g)+592)) = cD
	b0 = cE
	b1 = cF
	goto L
fA:
	*(*int32)(unsafe.Add(a, uint32(g)+596)) = cD
	b0 = cE
	b1 = cF
	goto L
fF:
	*(*int32)(unsafe.Add(a, uint32(g)+596)) = cG
	goto W
fE:
	*(*int32)(unsafe.Add(a, uint32(g)+592)) = cG
	goto W
fD:
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = cG
	goto W
fC:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cG
	goto W
fG:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cH
	goto X
fH:
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = cH
	goto X
fI:
	*(*int32)(unsafe.Add(a, uint32(g)+592)) = cH
	goto X
fJ:
	*(*int32)(unsafe.Add(a, uint32(g)+596)) = cH
	goto X
fh:
	m.StepsLeft = b - 1
	Fn1062(m, g3)
	a = m.M
	b = m.StepsLeft
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn1062(m, g4)
	a = m.M
	b = m.StepsLeft
	goto fk
e7:
	base.MemoryFill(m, dP, int32(0), dO)
	goto e8
e9:
	base.MemoryCopy(m, dP, cA, dN)
	goto fa
fb:
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if g6 != 0 {
		goto fK
	}
fL:
	g7 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	pE = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if pE != 0 {
		goto fM
	}
	g8 = g7
fN:
	if g8 != 8 {
		goto fO
	}
fP:
	pH = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	if pH != 0 {
		goto fQ
	}
fR:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto fc
fK:
	Jt = *(*int32)(unsafe.Add(a, uint32(g6)))
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+4))
	m.StepsLeft = b - 1
	m.T0[Ju].(func(*base.Module, int32))(m, g6)
	a = m.M
	b = m.StepsLeft
	goto fL
fM:
	dQ = g7
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	if pF != 0 {
		goto fT
	}
fU:
	pG = dQ + 8
	if uint32(pG) < uint32(g7+pE<<3) {
		dQ = pG
		goto fS
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	g8 = Jv
	goto fN
fT:
	m.StepsLeft = b - 1
	Fn1062(m, pF)
	a = m.M
	b = m.StepsLeft
	goto fU
fO:
	m.StepsLeft = b - 1
	Fn1062(m, g8)
	a = m.M
	b = m.StepsLeft
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn1062(m, pH)
	a = m.M
	b = m.StepsLeft
	goto fR
fd:
	g9 = JD
	goto fe
eT:
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dz
	dm = *(*int32)(unsafe.Add(a, uint32(c)+120))
	CQ = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = CQ
	if 31 < uint32(CQ) {
		goto bk
	}
	CR = 0
	SY = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	CS = *(*int32)(unsafe.Add(a, uint32(dm)))
	if CS&64 != 0 {
		goto fV
	}
	dn = SY
fW:
	T = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if CS&1024 != 0 {
		goto fX
	}
	if dn != 0 {
		goto fY
	}
	fZ = 2
fZ:
	if uint32(T) <= 15 {
		goto f0
	}
	m.StepsLeft = b - 1
	Ta = Fn329(m, fZ, T)
	a = m.M
	b = m.StepsLeft
	Dg = Ta
f1:
	do = Dg
Y:
	if do == 0 {
		goto bk
	}
	m7 = c + 304 | 4
	bE = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if m8&1024 != 0 {
		goto f2
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if m8&64 != 0 {
		goto f3
	}
	m9 = Tc
f4:
	if m9 != 0 {
		goto f5
	}
	f0 = 2
f6:
	if m7 != 0 {
		goto f7
	}
	na = 1
f8:
	dp = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if uint32(dp) <= 15 {
		goto f9
	}
	m.StepsLeft = b - 1
	Fn320(m, f0, dp, na, dp)
	a = m.M
	b = m.StepsLeft
Z:
	Te = *(*int32)(unsafe.Add(a, uint32(c)+340))
	nk = Te
ga:
	Tn = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = Tn
	if nk != 0 {
		goto gb
	}
	Dt = c + 304 | 4
gc:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = Dt
	Wk = *(*int64)(unsafe.Add(a, uint32(c)+260))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Wk
	l = c + 176
	To = m.G0
	h = To - 96
	m.G0 = h
	Iu = *(*int64)(unsafe.Add(a, uint32(c+16)))
	cl = base.I32_wrap_i64(int64(uint64(Iu) >> 32))
	cm = 7
	an = base.I32_wrap_i64(Iu)
	switch an - 2 {
	case 0:
		goto gd
	case 1:
		goto ge
	default:
		aE = cm
	}
k:
	m.G0 = h + 96
	Ey = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 0
	if Ey != 0 {
		goto gf
	}
gg:
	L = aE
	W = 1
	w = o
	goto b
eU:
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dy
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dy
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dy
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dy
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dy
	de = *(*int32)(unsafe.Add(a, uint32(c)+120))
	z1 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = z1
	if 31 < uint32(z1) {
		goto bl
	}
	z2 = 0
	Ri = *(*int32)(unsafe.Add(a, uint32(de)+8))
	z3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if z3&64 != 0 {
		goto gh
	}
	df = Ri
gi:
	S = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if z3&1024 != 0 {
		goto gj
	}
	if df != 0 {
		goto gk
	}
	fD = 2
gl:
	if uint32(S) <= 15 {
		goto gm
	}
	m.StepsLeft = b - 1
	Ru = Fn329(m, fD, S)
	a = m.M
	b = m.StepsLeft
	Ar = Ru
gn:
	dg = Ar
aa:
	if dg == 0 {
		goto bl
	}
	lR = c + 304 | 4
	bt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	lS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if lS&1024 != 0 {
		goto gp
	}
	Rw = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if lS&64 != 0 {
		goto gq
	}
	lT = Rw
gr:
	if lT != 0 {
		goto gs
	}
	fE = 2
gt:
	if lR != 0 {
		goto gu
	}
	lU = 1
gv:
	dh = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if uint32(dh) <= 15 {
		goto gw
	}
	m.StepsLeft = b - 1
	Fn320(m, fE, dh, lU, dh)
	a = m.M
	b = m.StepsLeft
ab:
	Ry = *(*int32)(unsafe.Add(a, uint32(c)+340))
	l6 = Ry
gx:
	RH = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = RH
	if l6 != 0 {
		goto gy
	}
	AE = c + 304 | 4
gz:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = AE
	Wj = *(*int64)(unsafe.Add(a, uint32(c)+260))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Wj
	f = c + 176
	RI = m.G0
	d = RI - 144
	m.G0 = d
	di = 7
	Ir = *(*int64)(unsafe.Add(a, uint32(c+24)))
	if base.I32_wrap_i64(Ir) != 4 {
		bD = di
		goto q
	}
	dj = base.I32_wrap_i64(int64(uint64(Ir) >> 32))
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if 25 < uint32((RJ&223-65)&255) {
		bD = di
		goto q
	}
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	if 25 < uint32((RK&223-65)&255) {
		bD = di
		goto q
	}
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+2)))
	if 25 < uint32((RL&223-65)&255) {
		bD = di
		goto q
	}
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+3)))
	if 25 < uint32((RM&223-65)&255) {
		bD = di
		goto q
	}
	AF = *(*int32)(unsafe.Add(a, uint32(dj)))
	AG = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+135)) = uint8(AG)
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = AF
	Is = 0
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = Is
	*(*int64)(unsafe.Add(a, uint32(d)+66)) = Is
	It = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = It
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = It
	AH = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = AH
	AI = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = AI
	RN = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(RN)
	*(*int32)(unsafe.Add(a, uint32(d)+66)) = AF
	*(*uint8)(unsafe.Add(a, uint32(d)+65)) = uint8(AG)
	AJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = AJ
	RO = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(d)+57)) = uint16(RO)
	RP = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(d)+59)) = uint8(RP)
	m.StepsLeft = b - 1
	Fn2187(m, d+12, d+56)
	a = m.M
	b = m.StepsLeft
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if RQ == AJ {
		goto gA
	}
	l7 = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l7
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 137438953472
	RR = *(*int32)(unsafe.Add(a, uint32(n)))
	switch RR {
	case 0, 1, 3:
		goto gB
	case 2:
		goto gC
	default:
	}
	SM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dl = SM
ac:
	mM = 0
	if base.B2i32(b2 == mM)|dl != 0 {
		al = mM
		goto i
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if uint32((mN-97)&255) < 26 {
		goto gD
	}
	Cg = mN
gE:
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(Cg)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+137)))
	if uint32((mO-65)&255) < 26 {
		goto gF
	}
	Ch = mO
gG:
	*(*uint8)(unsafe.Add(a, uint32(d)+137)) = uint8(Ch)
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+138)))
	if uint32((mP-65)&255) < 26 {
		goto gH
	}
	Ci = mP
gI:
	*(*uint8)(unsafe.Add(a, uint32(d)+138)) = uint8(Ci)
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+139)))
	if uint32((mQ-65)&255) < 26 {
		goto gJ
	}
	Cj = mQ
gK:
	*(*uint8)(unsafe.Add(a, uint32(d)+139)) = uint8(Cj)
	Ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+135)))
	if uint32(Ck) <= uint32(mR) {
		goto gL
	}
	CG = Ck
gM:
	CH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if CH != 0 {
		goto gN
	}
	CI = 2
gO:
	m.StepsLeft = b - 1
	SW = Fn325(m, d+136, mR, CI, CG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = SW
	al = mM
i:
	CJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if CJ == l7 {
		fU = al
		goto bm
	}
	m.StepsLeft = b - 1
	Fn1062(m, CJ)
	a = m.M
	b = m.StepsLeft
	fU = al
bm:
	CK = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	if CK != 0 {
		goto gP
	}
gQ:
	mY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	CL = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if CL != 0 {
		goto gR
	}
	mZ = mY
gS:
	if mZ != AI {
		goto gT
	}
gU:
	CO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if CO == AH {
		bD = fU
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, CO)
	a = m.M
	b = m.StepsLeft
	bD = fU
q:
	m.G0 = d + 144
	CP = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 0
	if CP != 0 {
		goto gV
	}
gW:
	L = bD
	W = 2
	w = o
	goto b
eV:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dx
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	yz = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = yz
	if 31 < uint32(yz) {
		goto bn
	}
	yA = 0
	Qn = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	yB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if yB&64 != 0 {
		goto gX
	}
	da = Qn
gY:
	R = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if yB&1024 != 0 {
		goto gZ
	}
	if da != 0 {
		goto g0
	}
	fq = 2
g1:
	if uint32(R) <= 15 {
		goto g2
	}
	m.StepsLeft = b - 1
	Qz = Fn329(m, fq, R)
	a = m.M
	b = m.StepsLeft
	yZ = Qz
g3:
	db = yZ
ad:
	if db == 0 {
		goto bn
	}
	ld = c + 304 | 4
	bo = *(*int32)(unsafe.Add(a, uint32(c)+120))
	le = *(*int32)(unsafe.Add(a, uint32(bo)))
	if le&1024 != 0 {
		goto g4
	}
	QB = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if le&64 != 0 {
		goto g5
	}
	lf = QB
g6:
	if lf != 0 {
		goto g7
	}
	fr = 2
g8:
	if ld != 0 {
		goto g9
	}
	lg = 1
ha:
	dc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if uint32(dc) <= 15 {
		goto hb
	}
	m.StepsLeft = b - 1
	Fn320(m, fr, dc, lg, dc)
	a = m.M
	b = m.StepsLeft
ae:
	QD = *(*int32)(unsafe.Add(a, uint32(c)+340))
	lq = QD
hc:
	QM = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = QM
	if lq != 0 {
		goto hd
	}
	zc = c + 304 | 4
he:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = zc
	Wi = *(*int64)(unsafe.Add(a, uint32(c)+260))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Wi
	p = c + 176
	QN = m.G0
	z = QN - 16
	m.G0 = z
	fs = 7
	zd = c + 32
	QO = *(*int32)(unsafe.Add(a, uint32(zd)))
	if QO != 3 {
		aD = fs
		goto l
	}
	lr = *(*int32)(unsafe.Add(a, uint32(zd)+4))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr))))
	if 25 < uint32((ls&223-65)&255) {
		aD = fs
		goto l
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+1)))
	if 25 < uint32((lt&223-65)&255) {
		aD = fs
		goto l
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+2)))
	if 25 < uint32((lu&223-65)&255) {
		aD = fs
		goto l
	}
	QP = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+14)) = uint16(QP)
	ze = 8
	zf = base.I32_extend8_s(lu)
	if uint32(zf-97) < 26 {
		goto hf
	}
	zg = zf
hg:
	*(*uint16)(unsafe.Add(a, uint32(z)+12)) = uint16(zg)
	zh = 8
	zi = base.I32_extend8_s(lt)
	if uint32(zi-97) < 26 {
		goto hh
	}
	zj = zi
hi:
	*(*uint16)(unsafe.Add(a, uint32(z)+10)) = uint16(zj)
	zk = 8
	zl = base.I32_extend8_s(ls)
	if uint32(zl-97) < 26 {
		goto hj
	}
	zm = zl
hk:
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(zm)
	zn = 3
	zo = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(zo) <= uint32(zn) {
		goto hl
	}
	zp = 1
hm:
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = zq
	*(*int32)(unsafe.Add(a, uint32(z))) = zq
	zr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if zr != 0 {
		goto hn
	}
	ft = 1
ho:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	zs = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if base.B2i32(lv == 0)|base.B2i32(lv != zs) != 0 {
		lz = lv
		lA = zs
		goto bo
	}
	lw = ft + 1
	lx = 8522473
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	if fu == 0 {
		lz = fu
		lA = ly
		goto bo
	}
	zt = 1
	if fu == ly {
		lw = lw + zt
		lx = lx + zt
		goto hp
	}
	lz = fu
	lA = ly
bo:
	if lz-lA != 0 {
		goto hq
	}
	zu = 8637602
hr:
	m.StepsLeft = b - 1
	dd = Fn8566(m, z+8, zu, zp, z+4, z)
	a = m.M
	b = m.StepsLeft
	zv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < zv {
		aD = zn
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if b2|base.B2i32(zv != -127)|base.B2i32(aC != 3) != 0 {
		goto af
	}
	QR = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	QS = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if QR != QS {
		goto af
	}
	QT = int32(*(*uint16)(unsafe.Add(a, uint32(z)+10)))
	QU = int32(*(*uint16)(unsafe.Add(a, uint32(dd)+2)))
	if QT != QU {
		goto af
	}
	QV = int32(*(*uint16)(unsafe.Add(a, uint32(z)+12)))
	QW = int32(*(*uint16)(unsafe.Add(a, uint32(dd)+4)))
	if QV != QW {
		goto af
	}
	QX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if QX == 0 {
		goto bp
	}
	zw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = zw
	aD = zw
l:
	m.G0 = z + 16
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 0
	if z0 != 0 {
		goto hs
	}
ht:
	L = aD
	W = 3
	w = o
	goto b
eW:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dw
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	vy = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = vy
	if 31 < uint32(vy) {
		goto bq
	}
	vz = 0
	Oj = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	vA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if vA&64 != 0 {
		goto hu
	}
	c1 = Oj
hv:
	Q = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if vA&1024 != 0 {
		goto hw
	}
	if c1 != 0 {
		goto hx
	}
	eR = 2
hy:
	if uint32(Q) <= 15 {
		goto hz
	}
	m.StepsLeft = b - 1
	Ov = Fn329(m, eR, Q)
	a = m.M
	b = m.StepsLeft
	vY = Ov
hA:
	c2 = vY
ag:
	if c2 == 0 {
		goto bq
	}
	jT = c + 304 | 4
	be = *(*int32)(unsafe.Add(a, uint32(c)+120))
	jU = *(*int32)(unsafe.Add(a, uint32(be)))
	if jU&1024 != 0 {
		goto hB
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if jU&64 != 0 {
		goto hC
	}
	jV = Ox
hD:
	if jV != 0 {
		goto hE
	}
	eS = 2
hF:
	if jT != 0 {
		goto hG
	}
	jW = 1
hH:
	c3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if uint32(c3) <= 15 {
		goto hI
	}
	m.StepsLeft = b - 1
	Fn320(m, eS, c3, jW, c3)
	a = m.M
	b = m.StepsLeft
ah:
	Oz = *(*int32)(unsafe.Add(a, uint32(c)+340))
	j6 = Oz
hJ:
	OI = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = OI
	j7 = 4
	if j6 != 0 {
		goto hK
	}
	wb = c + 304 | j7
hL:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = wb
	V6 = *(*int64)(unsafe.Add(a, uint32(c)+260))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V6
	k = c + 176
	j8 = 0
	OJ = m.G0
	i = OJ - 112
	m.G0 = i
	eT = 7
	wc = c + 40
	OK = *(*int32)(unsafe.Add(a, uint32(wc)))
	if OK == j8 {
		bn = eT
		goto M
	}
	gH = *(*int64)(unsafe.Add(a, uint32(wc)))
	b9 = base.I32_wrap_i64(int64(uint64(gH) >> 32))
	as = base.I32_wrap_i64(gH)
	if uint32(as) <= 15 {
		goto hM
	}
	eV = as & 2147483632
	if eV == 0 {
		goto br
	}
	wn = eV
	kd = b9
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	OQ = Fn311(m, kd)
	a = m.M
	b = m.StepsLeft
	if OQ != 0 {
		goto hO
	}
	kk = 0
bs:
	if kk == 0 {
		bn = eT
		goto M
	}
bt:
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = gH
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gH
	kl = i + 52
	In = *(*int64)(unsafe.Add(a, uint32(i+24)))
	aA = base.I32_wrap_i64(In)
	if aA != 0 {
		goto hP
	}
hQ:
	OW = 1
	*(*uint8)(unsafe.Add(a, uint32(kl)+2)) = uint8(OW)
hR:
	OX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	if OX != 1 {
		bn = eT
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = 137438953472
	wV = i - -64
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = wV
	kr = 0
	if as == kr {
		kw = kr
		goto bu
	}
	ks = kr
	kt = b9
	wW = as
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	OY = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if OY == ks {
		goto hT
	}
	wX = ks
hU:
	O1 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if uint32((ku-65)&255) < 26 {
		goto hV
	}
	wY = ku
hW:
	*(*uint8)(unsafe.Add(a, uint32(wX+O1))) = uint8(wY)
	O2 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	kv = 1
	eY = O2 + kv
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = eY
	wZ = wW - kv
	if wZ != 0 {
		ks = eY
		kt = kt + kv
		wW = wZ
		goto hS
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if eY != O3 {
		kw = eY
		goto bu
	}
	m.StepsLeft = b - 1
	O4 = Fn11088(m, i+52, 1, 64)
	a = m.M
	b = m.StepsLeft
	if O4 == 0 {
		goto hX
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	kw = O5
bu:
	O6 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	O7 = 0
	*(*uint8)(unsafe.Add(a, uint32(O6+kw))) = uint8(O7)
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 8537536
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 2
	kx = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = kx
	w0 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if w0 != 0 {
		goto hY
	}
	ky = 1
hZ:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ky
	V7 = *(*int64)(unsafe.Add(a, uint32(i)+44))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = V7
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = kx + 1
	V8 = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V8
	ah = i + 8
	w1 = 0
	Z = *(*int32)(unsafe.Add(a, uint32(i+16)+4))
	O8 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if O8 == 24931 {
		goto h0
	}
	Pa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pa == 25195 {
		goto ai
	}
	Pb = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pb == 25451 {
		goto ai
	}
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pc == 26731 {
		goto ai
	}
	Pd = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pd == 27499 {
		goto ai
	}
	Pe = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pe != 28267 {
		goto h1
	}
ai:
	Pf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if Pf != 3 {
		goto e
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Pg = int32(*(*uint16)(unsafe.Add(a, uint32(w2))))
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(w2+2))))
	if Pg^25977|(Ph^115) != 0 {
		goto e
	}
	aa = 8500503
j:
	if aa != 0 {
		goto h2
	}
	at = ky
	fa = kx
h3:
	if uint32(fa) <= 100 {
		goto h4
	}
h5:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	x8 = 1
h6:
	fj = 0
	if base.B2i32(b2 == fj)|base.B2i32(x8 == fj) != 0 {
		aB = fj
		goto r
	}
	kZ = fa + 1
	x9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(x9) < uint32(kZ) {
		goto h7
	}
	yt = x9
h8:
	yu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if yu != 0 {
		goto h9
	}
	yv = 2
ia:
	m.StepsLeft = b - 1
	Qm = Fn325(m, at, fa, yv, yt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Qm
	aB = fj
r:
	yw = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if yw == wV {
		bn = aB
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, yw)
	a = m.M
	b = m.StepsLeft
	bn = aB
M:
	m.G0 = i + 112
	yx = *(*int32)(unsafe.Add(a, uint32(c)+340))
	yy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = yy
	if yx == yy {
		L = bn
		W = j7
		w = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, yx)
	a = m.M
	b = m.StepsLeft
	L = bn
	W = j7
	w = o
	goto b
eX:
	e = *(*int32)(unsafe.Add(a, uint32(c)+120))
	tp = 8536996
	tq = 3
	MM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if MM != tq {
		goto ib
	}
	io = *(*int32)(unsafe.Add(a, uint32(e)))
	if io&1024 != 0 {
		goto ic
	}
	MP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if io&64 != 0 {
		goto id
	}
	ts = MP
ie:
	ip = ts
	iq = tp
	ir = 2
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(ip))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if tt != tu {
		goto ih
	}
	tv = 1
	if ir != 0 {
		ip = ip + 2
		iq = iq + tv
		ir = ir - tv
		goto ig
	}
ih:
	is = base.B2i32(tt == tu)
bv:
	if is != 0 {
		goto ii
	}
	tw = 8464644
	tx = 4
	MQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if MQ != tx {
		goto ij
	}
	it = *(*int32)(unsafe.Add(a, uint32(e)))
	if it&1024 != 0 {
		goto ik
	}
	MT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if it&64 != 0 {
		goto il
	}
	tz = MT
im:
	iu = tz
	iv = tw
	iw = 3
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(iu))))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	if tA != tB {
		goto io
	}
	tC = 1
	if iw != 0 {
		iu = iu + 2
		iv = iv + tC
		iw = iw - tC
		goto in
	}
io:
	ix = base.B2i32(tA == tB)
bw:
	if ix != 0 {
		goto ip
	}
	tD = 8458726
	tE = 7
	MU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if MU != tE {
		goto iq
	}
	iy = *(*int32)(unsafe.Add(a, uint32(e)))
	if iy&1024 != 0 {
		goto ir
	}
	MX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iy&64 != 0 {
		goto is
	}
	tG = MX
it:
	iz = tG
	iA = tD
	iB = 6
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(iz))))
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(iA))))
	if tH != tI {
		goto iv
	}
	tJ = 1
	if iB != 0 {
		iz = iz + 2
		iA = iA + tJ
		iB = iB - tJ
		goto iu
	}
iv:
	iC = base.B2i32(tH == tI)
bx:
	if iC != 0 {
		goto iw
	}
	iD = 5
	tK = 8488334
	MY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if MY != iD {
		goto ix
	}
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	if iE&1024 != 0 {
		goto iy
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iE&64 != 0 {
		goto iz
	}
	tM = M1
iA:
	iF = tM
	iG = tK
	iH = 4
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(iF))))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if tN != tO {
		goto iC
	}
	tP = 1
	if iH != 0 {
		iF = iF + 2
		iG = iG + tP
		iH = iH - tP
		goto iB
	}
iC:
	iI = base.B2i32(tN == tO)
by:
	if iI != 0 {
		goto iD
	}
	tQ = 8464897
	tR = 10
	M2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if M2 != tR {
		goto iE
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if iJ&1024 != 0 {
		goto iF
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iJ&64 != 0 {
		goto iG
	}
	tT = M5
iH:
	iK = tT
	iL = tQ
	iM = 9
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(iK))))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	if tU != tV {
		goto iJ
	}
	tW = 1
	if iM != 0 {
		iK = iK + 2
		iL = iL + tW
		iM = iM - tW
		goto iI
	}
iJ:
	iN = base.B2i32(tU == tV)
bz:
	if iN != 0 {
		P = iD
		goto d
	}
	iO = 7
	tX = 8399200
	M6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if M6 != iO {
		goto iK
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if iP&1024 != 0 {
		goto iL
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iP&64 != 0 {
		goto iM
	}
	tZ = M9
iN:
	iQ = tZ
	iR = tX
	iS = 6
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if t0 != t1 {
		goto iP
	}
	t2 = 1
	if iS != 0 {
		iQ = iQ + 2
		iR = iR + t2
		iS = iS - t2
		goto iO
	}
iP:
	iT = base.B2i32(t0 == t1)
bA:
	if iT != 0 {
		goto iQ
	}
	t3 = 8399302
	t4 = 3
	Na = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Na != t4 {
		goto iR
	}
	iU = *(*int32)(unsafe.Add(a, uint32(e)))
	if iU&1024 != 0 {
		goto iS
	}
	Nd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iU&64 != 0 {
		goto iT
	}
	t6 = Nd
iU:
	iV = t6
	iW = t3
	iX = 2
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(iV))))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	if t7 != t8 {
		goto iW
	}
	t9 = 1
	if iX != 0 {
		iV = iV + 2
		iW = iW + t9
		iX = iX - t9
		goto iV
	}
iW:
	iY = base.B2i32(t7 == t8)
bB:
	if iY != 0 {
		P = iO
		goto d
	}
	iZ = 9
	ua = 8521915
	Ne = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Ne != iZ {
		goto iX
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if i0&1024 != 0 {
		goto iY
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i0&64 != 0 {
		goto iZ
	}
	uc = Nh
i0:
	i1 = uc
	i2 = ua
	i3 = 8
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(i1))))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	if ud != ue {
		goto i2
	}
	uf = 1
	if i3 != 0 {
		i1 = i1 + 2
		i2 = i2 + uf
		i3 = i3 - uf
		goto i1
	}
i2:
	i4 = base.B2i32(ud == ue)
bC:
	if i4 != 0 {
		goto i3
	}
	ug = 8452592
	uh = 4
	Ni = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Ni != uh {
		goto i4
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if i5&1024 != 0 {
		goto i5
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i5&64 != 0 {
		goto i6
	}
	uj = Nl
i7:
	i6 = uj
	i7 = ug
	i8 = 3
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(i6))))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if uk != ul {
		goto i9
	}
	um = 1
	if i8 != 0 {
		i6 = i6 + 2
		i7 = i7 + um
		i8 = i8 - um
		goto i8
	}
i9:
	i9 = base.B2i32(uk == ul)
bD:
	if i9 != 0 {
		P = iZ
		goto d
	}
	un = 8502130
	uo = 6
	Nm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Nm != uo {
		goto ja
	}
	ja = *(*int32)(unsafe.Add(a, uint32(e)))
	if ja&1024 != 0 {
		goto jb
	}
	Np = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ja&64 != 0 {
		goto jc
	}
	uq = Np
jd:
	jb = uq
	jc = un
	jd = 5
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ur = int32(*(*uint16)(unsafe.Add(a, uint32(jb))))
	us = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	if ur != us {
		goto jf
	}
	ut = 1
	if jd != 0 {
		jb = jb + 2
		jc = jc + ut
		jd = jd - ut
		goto je
	}
jf:
	je = base.B2i32(ur == us)
bE:
	if je != 0 {
		goto jg
	}
	uu = 8522771
	uv = 6
	Nq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Nq != uv {
		goto jh
	}
	jf = *(*int32)(unsafe.Add(a, uint32(e)))
	if jf&1024 != 0 {
		goto ji
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jf&64 != 0 {
		goto jj
	}
	ux = Nt
jk:
	jg = ux
	jh = uu
	ji = 5
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = int32(*(*uint16)(unsafe.Add(a, uint32(jg))))
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if uy != uz {
		goto jm
	}
	uA = 1
	if ji != 0 {
		jg = jg + 2
		jh = jh + uA
		ji = ji - uA
		goto jl
	}
jm:
	jj = base.B2i32(uy == uz)
bF:
	if jj != 0 {
		goto jn
	}
	jk = 12
	uB = 8512009
	Nu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Nu != jk {
		goto jo
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e)))
	if jl&1024 != 0 {
		goto jp
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jl&64 != 0 {
		goto jq
	}
	uD = Nx
jr:
	jm = uD
	jn = uB
	jo = 11
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(jm))))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	if uE != uF {
		goto jt
	}
	uG = 1
	if jo != 0 {
		jm = jm + 2
		jn = jn + uG
		jo = jo - uG
		goto js
	}
jt:
	jp = base.B2i32(uE == uF)
bG:
	if jp != 0 {
		P = jk
		goto d
	}
	Ny = m.G0
	cT = Ny - 16
	m.G0 = cT
	Nz = *(*int32)(unsafe.Add(a, _consts[43]))
	NA = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	jq = Fn5450(m, l0, NA, 34)
	a = m.M
	b = m.StepsLeft
	if jq != 0 {
		goto ju
	}
jv:
	m.G0 = cT + 16
	U = 0
	V = o
	goto c
eY:
	es = *(*int32)(unsafe.Add(a, uint32(c)+120))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if et&2048 != 0 {
		goto jw
	}
	LI = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if et&64 != 0 {
		goto jx
	}
	h4 = LI
jy:
	sA = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if et&1024 != 0 {
		goto jz
	}
	m.StepsLeft = b - 1
	Wq = Fn1803(m, h4, sA)
	a = m.M
	b = m.StepsLeft
	C = Wq
bH:
	o3 = float64(0)
	if base.F64_eq(C, o3) != 0 {
		goto jA
	}
	IB = base.F64_add(base.F64_trunc(C), o3)
jB:
	if base.B2i32(base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(C)&9223372036854775807))|base.F64_gt(C, float64(7))|base.F64_lt(C, float64(1)) == 0)&base.F64_eq(IB, C) == 0 {
		goto jC
	}
	ex = 0
	sG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Ii = *(*int64)(unsafe.Add(a, uint32(sG+24)))
	sH = base.I32_wrap_i64(Ii)
	if Ii&-4294967296 != -523986010112 {
		goto jD
	}
	h7 = ex
jE:
	LU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	LV = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[29])))
	LW = *(*int32)(unsafe.Add(a, uint32(LV)+316))
	if h7 == LW {
		goto jF
	}
	if h7 != 0 {
		eA = sH
		goto bI
	}
	U = ex
	V = o
	goto c
eZ:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+120))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb&2048 != 0 {
		goto jG
	}
	KS = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if eb&64 != 0 {
		goto jH
	}
	hL = KS
jI:
	rq = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if eb&1024 != 0 {
		goto jJ
	}
	m.StepsLeft = b - 1
	Wo = Fn1803(m, hL, rq)
	a = m.M
	b = m.StepsLeft
	B = Wo
bJ:
	o2 = float64(0)
	if base.F64_eq(B, o2) != 0 {
		goto jK
	}
	IA = base.F64_add(base.F64_trunc(B), o2)
jL:
	if base.B2i32(base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807))|base.F64_gt(B, float64(13))|base.F64_lt(B, float64(1)) == 0)&base.F64_eq(IA, B) == 0 {
		goto jM
	}
	rw = 0
	K4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Ig = *(*int64)(unsafe.Add(a, uint32(K4+24)))
	if Ig&-4294967296 != -523986010112 {
		goto jN
	}
	ef = rw
jO:
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if K5&16 != 0 {
		ry = ef
		goto bK
	}
	m.StepsLeft = b - 1
	rx = Fn5955(m, ef, l0)
	a = m.M
	b = m.StepsLeft
	if rx != 0 {
		ry = rx
		goto bK
	}
	cP = 0
jP:
	if cP == 0 {
		U = rw
		V = o
		goto c
	}
	m.StepsLeft = b - 1
	K7 = Fn1018(m, cP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = K7
	V2 = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = V2
	K8 = m.G0
	ae = K8 - 32
	m.G0 = ae
	rz = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(rz) <= 3 {
		goto jQ
	}
	rA = 10
jR:
	j = c + 176
	rB = base.I32_trunc_sat_f64_u(B)
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 25524256
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 13
	Ih = *(*int64)(unsafe.Add(a, uint32(c+72)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = Ih
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = Ih
	V3 = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = V3
	m.StepsLeft = b - 1
	rC = Fn2231(m, n, rA, ae+8, ae)
	a = m.M
	b = m.StepsLeft
	if rC&1 != 0 {
		b3 = rC
		goto N
	}
	eg = rB - 1
	if 13 <= uint32(eg) {
		goto ao
	}
	rD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(rD) <= uint32(eg) {
		goto jS
	}
	La = *(*int32)(unsafe.Add(a, uint32(n)+16))
	rE = La + eg<<3
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	aX = *(*int32)(unsafe.Add(a, uint32(rE)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(hO) < uint32(aX) {
		goto jT
	}
	if aX == 0 {
		goto jU
	}
jV:
	if rF != 0 {
		goto jW
	}
	hV = 2
jX:
	r0 = 3
	r1 = aX & r0
	r2 = 0
	if uint32(r0) <= uint32(aX-1) {
		goto jY
	}
	r6 = r2
jZ:
	el = r6 << 1
	r7 = r1
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Lt = int32(*(*uint16)(unsafe.Add(a, uint32(el+hV))))
	*(*uint16)(unsafe.Add(a, uint32(Ls+el))) = uint16(Lt)
	r8 = r7 - 1
	if r8 != 0 {
		el = el + 2
		r7 = r8
		goto j0
	}
j1:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aX
	b3 = 0
N:
	m.G0 = ae + 32
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	L = b3
	W = 7
	w = o
	goto b
e0:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ&2048 != 0 {
		goto j2
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	if dZ&64 != 0 {
		goto j3
	}
	hy = Kf
j4:
	qI = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ&1024 != 0 {
		goto j5
	}
	m.StepsLeft = b - 1
	Wm = Fn1803(m, hy, qI)
	a = m.M
	b = m.StepsLeft
	A = Wm
bL:
	o1 = float64(0)
	if base.F64_eq(A, o1) != 0 {
		goto j6
	}
	Iz = base.F64_add(base.F64_trunc(A), o1)
j7:
	if base.B2i32(base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(A)&9223372036854775807))|base.F64_gt(A, float64(4))|base.F64_lt(A, float64(1)) == 0)&base.F64_eq(Iz, A) == 0 {
		goto j8
	}
	qO = 0
	Kr = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Ie = *(*int64)(unsafe.Add(a, uint32(Kr+24)))
	if Ie&-4294967296 != -523986010112 {
		goto j9
	}
	d3 = qO
ka:
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if Ks&16 != 0 {
		qQ = d3
		goto bM
	}
	m.StepsLeft = b - 1
	qP = Fn5955(m, d3, l0)
	a = m.M
	b = m.StepsLeft
	if qP != 0 {
		qQ = qP
		goto bM
	}
	cO = 0
kb:
	if cO == 0 {
		U = qO
		V = o
		goto c
	}
	m.StepsLeft = b - 1
	Ku = Fn1018(m, cO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = Ku
	V0 = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = V0
	Kv = m.G0
	ad = Kv - 32
	m.G0 = ad
	qR = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(qR) <= 3 {
		goto kc
	}
	qS = 18
kd:
	r = c + 176
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = 25524320
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = 4
	If = *(*int64)(unsafe.Add(a, uint32(c+96)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = If
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = If
	V1 = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = V1
	m.StepsLeft = b - 1
	qT = Fn2231(m, n, qS, ad+8, ad)
	a = m.M
	b = m.StepsLeft
	if qT&1 != 0 {
		hK = qT
		goto bN
	}
	d4 = base.I32_trunc_sat_f64_u(A) - 1
	if 4 <= uint32(d4) {
		goto ao
	}
	qU = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(qU) <= uint32(d4) {
		goto ke
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	qV = Kx + d4<<3
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	aR = *(*int32)(unsafe.Add(a, uint32(qV)+4))
	Ky = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(Ky) < uint32(aR) {
		goto kf
	}
	if aR == 0 {
		goto bO
	}
kg:
	if qW != 0 {
		goto kh
	}
	hH = 2
ki:
	rh = 3
	ri = aR & rh
	rj = 0
	if uint32(rh) <= uint32(aR-1) {
		goto kj
	}
	rn = rj
kk:
	ro = ri
	d9 = rn << 1
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	KR = int32(*(*uint16)(unsafe.Add(a, uint32(d9+hH))))
	*(*uint16)(unsafe.Add(a, uint32(KQ+d9))) = uint16(KR)
	rp = ro - 1
	if rp != 0 {
		ro = rp
		d9 = d9 + 2
		goto kl
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aR
	hK = 0
bN:
	m.G0 = ad + 32
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	L = hK
	W = 8
	w = o
	goto b
e1:
	O = *(*int32)(unsafe.Add(a, uint32(c)+120))
	pS = 8478639
	pT = 2
	JE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if JE != pT {
		goto km
	}
	hb = *(*int32)(unsafe.Add(a, uint32(O)))
	if hb&1024 != 0 {
		goto kn
	}
	JH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hb&64 != 0 {
		goto ko
	}
	pV = JH
kp:
	hc = pV
	hd = pS
	he = 1
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if pW != pX {
		goto kr
	}
	pY = 1
	if he != 0 {
		hc = hc + 2
		hd = hd + pY
		he = he - pY
		goto kq
	}
kr:
	hf = base.B2i32(pW == pX)
bP:
	if hf != 0 {
		p5 = ha
		goto bQ
	}
	hg = 2
	pZ = 8477781
	JI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if JI != hg {
		goto ks
	}
	hh = *(*int32)(unsafe.Add(a, uint32(O)))
	if hh&1024 != 0 {
		goto kt
	}
	JL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hh&64 != 0 {
		goto ku
	}
	p1 = JL
kv:
	hi = p1
	hj = pZ
	hk = 1
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	if p2 != p3 {
		goto kx
	}
	p4 = 1
	if hk != 0 {
		hi = hi + 2
		hj = hj + p4
		hk = hk - p4
		goto kw
	}
kx:
	hl = base.B2i32(p2 == p3)
bR:
	if hl != 0 {
		p5 = hg
		goto bQ
	}
	JM = m.G0
	cM = JM - 16
	m.G0 = cM
	JN = *(*int32)(unsafe.Add(a, _consts[44]))
	JO = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	hm = Fn5450(m, l0, JO, 34)
	a = m.M
	b = m.StepsLeft
	if hm != 0 {
		goto ky
	}
kz:
	m.G0 = cM + 16
	cr = o
	goto p
bQ:
	p6 = 0
	Ic = *(*int64)(unsafe.Add(a, uint32(cL+24)))
	if Ic&-4294967296 != -523986010112 {
		goto kA
	}
	dS = p6
kB:
	JP = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if JP&16 != 0 {
		p8 = dS
		goto bS
	}
	m.StepsLeft = b - 1
	p7 = Fn5955(m, dS, l0)
	a = m.M
	b = m.StepsLeft
	if p7 != 0 {
		p8 = p7
		goto bS
	}
	cN = 0
kC:
	if cN == 0 {
		U = p6
		V = o
		goto c
	}
	m.StepsLeft = b - 1
	JR = Fn1018(m, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = JR
	VY = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = VY
	JS = m.G0
	ac = JS - 32
	m.G0 = ac
	p9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(p9) <= 3 {
		goto kD
	}
	qa = 31
kE:
	q = c + 176
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = 25524336
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 2
	Id = *(*int64)(unsafe.Add(a, uint32(c+104)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = Id
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = Id
	VZ = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = VZ
	m.StepsLeft = b - 1
	qb = Fn2231(m, n, qa, ac+8, ac)
	a = m.M
	b = m.StepsLeft
	if qb&1 != 0 {
		hx = qb
		goto bT
	}
	hn = p5 - 1
	qc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(qc) <= uint32(hn) {
		goto kF
	}
	JU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	qd = JU + hn<<3
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	aL = *(*int32)(unsafe.Add(a, uint32(qd)+4))
	JV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(JV) < uint32(aL) {
		goto kG
	}
	if aL == 0 {
		goto bU
	}
kH:
	if qe != 0 {
		goto kI
	}
	hu = 2
kJ:
	qz = 3
	qA = aL & qz
	qB = 0
	if uint32(qz) <= uint32(aL-1) {
		goto kK
	}
	qF = qB
kL:
	qG = qA
	dX = qF << 1
kM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Ke = int32(*(*uint16)(unsafe.Add(a, uint32(hu+dX))))
	*(*uint16)(unsafe.Add(a, uint32(Kd+dX))) = uint16(Ke)
	qH = qG - 1
	if qH != 0 {
		qG = qH
		dX = dX + 2
		goto kM
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aL
	hx = 0
bT:
	m.G0 = ac + 32
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	L = hx
	W = 9
	w = o
	goto b
km:
	hf = 0
	goto bP
kn:
	JF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hb&64 != 0 {
		goto kN
	}
	pU = JF
kO:
	m.StepsLeft = b - 1
	JG = Fn1011(m, pS, pU, pT)
	a = m.M
	b = m.StepsLeft
	hf = base.B2i32(JG == 0)
	goto bP
kN:
	pU = O + 8
	goto kO
ko:
	pV = O + 8
	goto kp
ks:
	hl = 0
	goto bR
kt:
	JJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hh&64 != 0 {
		goto kP
	}
	p0 = JJ
kQ:
	m.StepsLeft = b - 1
	JK = Fn1011(m, pZ, p0, hg)
	a = m.M
	b = m.StepsLeft
	hl = base.B2i32(JK == 0)
	goto bR
kP:
	p0 = O + 8
	goto kQ
ku:
	p1 = O + 8
	goto kv
ky:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(cM))) = JN
	m.StepsLeft = b - 1
	Fn1069(m, l0, 540, cM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, hm)
	a = m.M
	b = m.StepsLeft
	goto kz
kA:
	dS = base.I32_wrap_i64(Ic)
	goto kB
bS:
	m.StepsLeft = b - 1
	JQ = Fn5993(m, l0, p8)
	a = m.M
	b = m.StepsLeft
	cN = JQ
	goto kC
kD:
	JT = *(*int32)(unsafe.Add(a, uint32(p9<<2)+uint32(_consts[45])))
	qa = JT
	goto kE
kF:
	oW = qc
	oX = hn
	goto ap
kG:
	JW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	qf = aL - JW
	if qf != 1 {
		goto kR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dT == c+192 {
		goto kS
	}
	dU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dU == 0 {
		goto kT
	}
	if 536870911 < uint32(dU) {
		goto ax
	}
	dV = 1
	ql = dU << 2
	aM = dU<<(uint(dV)%32) | base.B2i32(uint32(dV) < uint32(dV<<(uint(0-base.I32_clz(ql-dV))%32)-ql))
	aN = dT
ay:
	if c+192 == aN {
		goto kU
	}
	qs = 1
	qt = aM << (uint(qs) % 32)
	m.StepsLeft = b - 1
	qu = Fn1064(m, aN, qt)
	a = m.M
	b = m.StepsLeft
	if qu != 0 {
		qx = qu
		goto bV
	}
	ht = *(*int32)(unsafe.Add(a, uint32(q)))
	if ht&1 == 0 {
		goto kV
	}
	qv = ht & -2
	J4 = *(*int32)(unsafe.Add(a, uint32(qv)+112))
	m.StepsLeft = b - 1
	qw = Fn5610(m, J4, 2, qt, aN, qv)
	a = m.M
	b = m.StepsLeft
	if qw != 0 {
		qx = qw
		goto bV
	}
	aO = 0
s:
	if aO != 0 {
		goto kH
	}
	hx = 5
	goto bT
ax:
	hp = *(*int32)(unsafe.Add(a, uint32(q)))
	if hp&1 != 0 {
		goto kW
	}
	JY = 1
	*(*uint8)(unsafe.Add(a, uint32(hp)+74)) = uint8(JY)
	aO = 0
	goto s
kR:
	qg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ho = qg + qf
	if base.B2i32(uint32(ho) < uint32(qg))|base.B2i32(536870911 < uint32(ho)) != 0 {
		goto ax
	}
	qh = 0
	qi = 1
	qj = (qh - base.I32_clz(ho<<(uint(qi)%32)-qi)) & 31
	if qj == qh {
		goto ax
	}
	qk = 1
	JX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aM = int32(uint32(qk<<(uint(qj)%32)) >> (uint(qk) % 32))
	aN = JX
	goto ay
kS:
	aM = 64
	aN = dT
	goto ay
kT:
	aM = 1
	aN = dT
	goto ay
kW:
	m.StepsLeft = b - 1
	Fn6732(m, hp&-2)
	a = m.M
	b = m.StepsLeft
	aO = 0
	goto s
bW:
	aO = qy
	goto s
kU:
	qm = aM << 1
	m.StepsLeft = b - 1
	qn = Fn1061(m, qm)
	a = m.M
	b = m.StepsLeft
	if qn == 0 {
		goto kX
	}
	qq = aN
	hs = qn
kY:
	J2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	qr = J2 << 1
	if qr != 0 {
		goto kZ
	}
k0:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = hs
	aO = 1
	goto s
kX:
	hq = *(*int32)(unsafe.Add(a, uint32(q)))
	if hq&1 == 0 {
		goto k1
	}
	qo = hq & -2
	J0 = *(*int32)(unsafe.Add(a, uint32(qo)+112))
	hr = 0
	m.StepsLeft = b - 1
	qp = Fn5610(m, J0, hr, qm, hr, qo)
	a = m.M
	b = m.StepsLeft
	if qp == hr {
		qy = 0
		goto bW
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qq = J1
	hs = qp
	goto kY
k1:
	JZ = 1
	*(*uint8)(unsafe.Add(a, uint32(hq)+73)) = uint8(JZ)
	aO = 0
	goto s
kZ:
	base.MemoryCopy(m, hs, qq, qr)
	goto k0
bV:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = qx
	qy = qs
	goto bW
kV:
	J3 = 1
	*(*uint8)(unsafe.Add(a, uint32(ht)+73)) = uint8(J3)
	aO = 0
	goto s
kI:
	hu = qe
	goto kJ
kK:
	aP = F
	qC = qB
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dW = hu + aP
	J6 = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	*(*uint16)(unsafe.Add(a, uint32(J5+aP))) = uint16(J6)
	J7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qD = 2
	J8 = int32(*(*uint16)(unsafe.Add(a, uint32(dW+qD))))
	*(*uint16)(unsafe.Add(a, uint32(J7+aP+qD))) = uint16(J8)
	J9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hv = 4
	Ka = int32(*(*uint16)(unsafe.Add(a, uint32(dW+hv))))
	*(*uint16)(unsafe.Add(a, uint32(J9+aP+hv))) = uint16(Ka)
	Kb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qE = 6
	Kc = int32(*(*uint16)(unsafe.Add(a, uint32(dW+qE))))
	*(*uint16)(unsafe.Add(a, uint32(Kb+aP+qE))) = uint16(Kc)
	hw = qC + hv
	if aL&-4 != hw {
		aP = aP + 8
		qC = hw
		goto k2
	}
	if qA == 0 {
		goto bU
	}
	qF = hw
	goto kL
j2:
	A = base.F64_convert_i32_u(int32(uint32(dZ) >> 16))
	goto bL
j3:
	hy = dY + 8
	goto j4
j5:
	m.StepsLeft = b - 1
	Wl = Fn1801(m, hy, qI)
	a = m.M
	b = m.StepsLeft
	A = Wl
	goto bL
j6:
	Iz = o1
	goto j7
j8:
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = gE
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = gE
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = gE
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = gE
	d0 = 0
	d1 = c + 304
	Kg = m.G0
	aQ = Kg - 16
	m.G0 = aQ
	if base.B2i32(base.F64_ge(A, float64(-2.147483648e+09)) == d0)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(A)&9223372036854775807))|(base.B2i32(base.F64_le(A, float64(2.147483647e+09)) == d0)|base.F64_ne(A, base.F64_trunc(A))) == d0 {
		goto k3
	}
	Kl = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if Kl&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	Km = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if Km == 0 {
		goto bX
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 6
	*(*int64)(unsafe.Add(a, _consts[47])) = 94489280506
	Kn = 101
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(Kn)
	*(*int32)(unsafe.Add(a, _consts[49])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[50])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[51])) = 9
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bX:
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = d1
	m.StepsLeft = b - 1
	Fn10886(m, A, aQ+4)
	a = m.M
	b = m.StepsLeft
	Ko = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Kp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Kq = 0
	*(*uint8)(unsafe.Add(a, uint32(Ko+Kp))) = uint8(Kq)
k4:
	m.G0 = aQ + 16
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d1
	m.StepsLeft = b - 1
	Fn11038(m, l0, 535, c+80, 1)
	a = m.M
	b = m.StepsLeft
	U = d0
	V = o
	goto c
k3:
	qJ = c + 335
	hz = base.I32_trunc_sat_f64_s(A)
	if 0 <= hz {
		goto k5
	}
	Kh = 45
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(Kh)
	d2 = 0 - hz
	hA = c + 305
k6:
	qK = qJ - hA
	if qK <= 9 {
		goto k7
	}
k8:
	m.StepsLeft = b - 1
	Kj = Fn622(m, hA, d2)
	a = m.M
	b = m.StepsLeft
	qN = Kj
k9:
	Kk = 0
	*(*uint8)(unsafe.Add(a, uint32(qN))) = uint8(Kk)
	goto k4
k5:
	d2 = hz
	hA = d1
	goto k6
k7:
	qL = 1
	qM = int32(uint32((32-base.I32_clz(d2|qL))*1233) >> 12)
	Ki = *(*int32)(unsafe.Add(a, uint32(qM<<2)+uint32(_consts[53])))
	if qK < qM-base.B2i32(uint32(d2) < uint32(Ki))+qL {
		qN = qJ
		goto k9
	}
	goto k8
j9:
	d3 = base.I32_wrap_i64(Ie)
	goto ka
bM:
	m.StepsLeft = b - 1
	Kt = Fn5993(m, l0, qQ)
	a = m.M
	b = m.StepsLeft
	cO = Kt
	goto kb
kc:
	Kw = *(*int32)(unsafe.Add(a, uint32(qR<<2)+uint32(_consts[54])))
	qS = Kw
	goto kd
ke:
	oW = qU
	oX = d4
	goto ap
kf:
	Kz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	qX = aR - Kz
	if qX != 1 {
		goto la
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d5 == c+192 {
		goto lb
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d6 == 0 {
		goto lc
	}
	if 536870911 < uint32(d6) {
		goto az
	}
	d7 = 1
	q3 = d6 << 2
	aS = d6<<(uint(d7)%32) | base.B2i32(uint32(d7) < uint32(d7<<(uint(0-base.I32_clz(q3-d7))%32)-q3))
	aT = d5
aA:
	if c+192 == aT {
		goto ld
	}
	ra = 1
	rb = aS << (uint(ra) % 32)
	m.StepsLeft = b - 1
	rc = Fn1064(m, aT, rb)
	a = m.M
	b = m.StepsLeft
	if rc != 0 {
		rf = rc
		goto bY
	}
	hG = *(*int32)(unsafe.Add(a, uint32(r)))
	if hG&1 == 0 {
		goto le
	}
	rd = hG & -2
	KH = *(*int32)(unsafe.Add(a, uint32(rd)+112))
	m.StepsLeft = b - 1
	re = Fn5610(m, KH, 2, rb, aT, rd)
	a = m.M
	b = m.StepsLeft
	if re != 0 {
		rf = re
		goto bY
	}
	aU = 0
t:
	if aU != 0 {
		goto kg
	}
	hK = 5
	goto bN
az:
	hC = *(*int32)(unsafe.Add(a, uint32(r)))
	if hC&1 != 0 {
		goto lf
	}
	KB = 1
	*(*uint8)(unsafe.Add(a, uint32(hC)+74)) = uint8(KB)
	aU = 0
	goto t
la:
	qY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hB = qY + qX
	if base.B2i32(uint32(hB) < uint32(qY))|base.B2i32(536870911 < uint32(hB)) != 0 {
		goto az
	}
	qZ = 0
	q0 = 1
	q1 = (qZ - base.I32_clz(hB<<(uint(q0)%32)-q0)) & 31
	if q1 == qZ {
		goto az
	}
	q2 = 1
	KA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = int32(uint32(q2<<(uint(q1)%32)) >> (uint(q2) % 32))
	aT = KA
	goto aA
lb:
	aS = 64
	aT = d5
	goto aA
lc:
	aS = 1
	aT = d5
	goto aA
lf:
	m.StepsLeft = b - 1
	Fn6732(m, hC&-2)
	a = m.M
	b = m.StepsLeft
	aU = 0
	goto t
bZ:
	aU = rg
	goto t
ld:
	q4 = aS << 1
	m.StepsLeft = b - 1
	q5 = Fn1061(m, q4)
	a = m.M
	b = m.StepsLeft
	if q5 == 0 {
		goto lg
	}
	q8 = aT
	hF = q5
lh:
	KF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	q9 = KF << 1
	if q9 != 0 {
		goto li
	}
lj:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = hF
	aU = 1
	goto t
lg:
	hD = *(*int32)(unsafe.Add(a, uint32(r)))
	if hD&1 == 0 {
		goto lk
	}
	q6 = hD & -2
	KD = *(*int32)(unsafe.Add(a, uint32(q6)+112))
	hE = 0
	m.StepsLeft = b - 1
	q7 = Fn5610(m, KD, hE, q4, hE, q6)
	a = m.M
	b = m.StepsLeft
	if q7 == hE {
		rg = 0
		goto bZ
	}
	KE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q8 = KE
	hF = q7
	goto lh
lk:
	KC = 1
	*(*uint8)(unsafe.Add(a, uint32(hD)+73)) = uint8(KC)
	aU = 0
	goto t
li:
	base.MemoryCopy(m, hF, q8, q9)
	goto lj
bY:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = rf
	rg = ra
	goto bZ
le:
	KG = 1
	*(*uint8)(unsafe.Add(a, uint32(hG)+73)) = uint8(KG)
	aU = 0
	goto t
kh:
	hH = qW
	goto ki
kj:
	aV = F
	rk = rj
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d8 = aV + hH
	KJ = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	*(*uint16)(unsafe.Add(a, uint32(KI+aV))) = uint16(KJ)
	KK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rl = 2
	KL = int32(*(*uint16)(unsafe.Add(a, uint32(d8+rl))))
	*(*uint16)(unsafe.Add(a, uint32(KK+aV+rl))) = uint16(KL)
	KM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hI = 4
	KN = int32(*(*uint16)(unsafe.Add(a, uint32(d8+hI))))
	*(*uint16)(unsafe.Add(a, uint32(KM+aV+hI))) = uint16(KN)
	KO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rm = 6
	KP = int32(*(*uint16)(unsafe.Add(a, uint32(d8+rm))))
	*(*uint16)(unsafe.Add(a, uint32(KO+aV+rm))) = uint16(KP)
	hJ = rk + hI
	if aR&-4 != hJ {
		aV = aV + 8
		rk = hJ
		goto ll
	}
	if ri == 0 {
		goto bO
	}
	rn = hJ
	goto kk
jG:
	B = base.F64_convert_i32_u(int32(uint32(eb) >> 16))
	goto bJ
jH:
	hL = ea + 8
	goto jI
jJ:
	m.StepsLeft = b - 1
	Wn = Fn1801(m, hL, rq)
	a = m.M
	b = m.StepsLeft
	B = Wn
	goto bJ
jK:
	IA = o2
	goto jL
jM:
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = gF
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = gF
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = gF
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = gF
	ec = 0
	ed = c + 304
	KT = m.G0
	aW = KT - 16
	m.G0 = aW
	if base.B2i32(base.F64_ge(B, float64(-2.147483648e+09)) == ec)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807))|(base.B2i32(base.F64_le(B, float64(2.147483647e+09)) == ec)|base.F64_ne(B, base.F64_trunc(B))) == ec {
		goto lm
	}
	KY = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if KY&1 != 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	KZ = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if KZ == 0 {
		goto b0
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 6
	*(*int64)(unsafe.Add(a, _consts[47])) = 94489280506
	K0 = 101
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(K0)
	*(*int32)(unsafe.Add(a, _consts[49])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[50])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[51])) = 9
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
b0:
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ed
	m.StepsLeft = b - 1
	Fn10886(m, B, aW+4)
	a = m.M
	b = m.StepsLeft
	K1 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	K2 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	K3 = 0
	*(*uint8)(unsafe.Add(a, uint32(K1+K2))) = uint8(K3)
ln:
	m.G0 = aW + 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ed
	m.StepsLeft = b - 1
	Fn11038(m, l0, 535, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	U = ec
	V = o
	goto c
lm:
	rr = c + 335
	hM = base.I32_trunc_sat_f64_s(B)
	if 0 <= hM {
		goto lo
	}
	KU = 45
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(KU)
	ee = 0 - hM
	hN = c + 305
lp:
	rs = rr - hN
	if rs <= 9 {
		goto lq
	}
lr:
	m.StepsLeft = b - 1
	KW = Fn622(m, hN, ee)
	a = m.M
	b = m.StepsLeft
	rv = KW
ls:
	KX = 0
	*(*uint8)(unsafe.Add(a, uint32(rv))) = uint8(KX)
	goto ln
lo:
	ee = hM
	hN = ed
	goto lp
lq:
	rt = 1
	ru = int32(uint32((32-base.I32_clz(ee|rt))*1233) >> 12)
	KV = *(*int32)(unsafe.Add(a, uint32(ru<<2)+uint32(_consts[53])))
	if rs < ru-base.B2i32(uint32(ee) < uint32(KV))+rt {
		rv = rr
		goto ls
	}
	goto lr
jN:
	ef = base.I32_wrap_i64(Ig)
	goto jO
bK:
	m.StepsLeft = b - 1
	K6 = Fn5993(m, l0, ry)
	a = m.M
	b = m.StepsLeft
	cP = K6
	goto jP
jQ:
	K9 = *(*int32)(unsafe.Add(a, uint32(rz<<2)+uint32(_consts[55])))
	rA = K9
	goto jR
jS:
	LG = m.G0
	er = LG - 16
	m.G0 = er
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = rD
	*(*int32)(unsafe.Add(a, uint32(er))) = eg
	m.StepsLeft = b - 1
	LH = Fn10873(m, 8584077, er)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = LH
	base.Wasm_trap_unreachable()
	for {
	}
jU:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = em
	if b2 == em {
		b3 = em
		goto N
	}
	r9 = (rB - 2) & 255
	if 11 < uint32(r9) {
		goto lt
	}
	sa = r9 << 2
	Lu = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[56])))
	Lv = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[57])))
	sb = Lu
	en = Lv
lu:
	if uint32(hO) <= uint32(en) {
		goto lv
	}
	sx = hO
lw:
	sy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if sy != 0 {
		goto lx
	}
	sz = 2
ly:
	m.StepsLeft = b - 1
	LF = Fn325(m, sb, en, sz, sx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = LF
	b3 = em
	goto N
jT:
	Lb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	rG = aX - Lb
	if rG != 1 {
		goto lz
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eh == c+192 {
		goto lA
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ei == 0 {
		goto lB
	}
	if 536870911 < uint32(ei) {
		goto aB
	}
	ej = 1
	rM = ei << 2
	aY = ei<<(uint(ej)%32) | base.B2i32(uint32(ej) < uint32(ej<<(uint(0-base.I32_clz(rM-ej))%32)-rM))
	aZ = eh
aC:
	if c+192 == aZ {
		goto lC
	}
	rT = 1
	rU = aY << (uint(rT) % 32)
	m.StepsLeft = b - 1
	rV = Fn1064(m, aZ, rU)
	a = m.M
	b = m.StepsLeft
	if rV != 0 {
		rY = rV
		goto b1
	}
	hU = *(*int32)(unsafe.Add(a, uint32(j)))
	if hU&1 == 0 {
		goto lD
	}
	rW = hU & -2
	Lj = *(*int32)(unsafe.Add(a, uint32(rW)+112))
	m.StepsLeft = b - 1
	rX = Fn5610(m, Lj, 2, rU, aZ, rW)
	a = m.M
	b = m.StepsLeft
	if rX != 0 {
		rY = rX
		goto b1
	}
	a0 = 0
u:
	if a0 != 0 {
		goto jV
	}
	b3 = 5
	goto N
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if hQ&1 != 0 {
		goto lE
	}
	Ld = 1
	*(*uint8)(unsafe.Add(a, uint32(hQ)+74)) = uint8(Ld)
	a0 = 0
	goto u
lz:
	rH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hP = rH + rG
	if base.B2i32(uint32(hP) < uint32(rH))|base.B2i32(536870911 < uint32(hP)) != 0 {
		goto aB
	}
	rI = 0
	rJ = 1
	rK = (rI - base.I32_clz(hP<<(uint(rJ)%32)-rJ)) & 31
	if rK == rI {
		goto aB
	}
	rL = 1
	Lc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = int32(uint32(rL<<(uint(rK)%32)) >> (uint(rL) % 32))
	aZ = Lc
	goto aC
lA:
	aY = 64
	aZ = eh
	goto aC
lB:
	aY = 1
	aZ = eh
	goto aC
lE:
	m.StepsLeft = b - 1
	Fn6732(m, hQ&-2)
	a = m.M
	b = m.StepsLeft
	a0 = 0
	goto u
b2:
	a0 = rZ
	goto u
lC:
	rN = aY << 1
	m.StepsLeft = b - 1
	rO = Fn1061(m, rN)
	a = m.M
	b = m.StepsLeft
	if rO == 0 {
		goto lF
	}
	rR = aZ
	hT = rO
lG:
	Lh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	rS = Lh << 1
	if rS != 0 {
		goto lH
	}
lI:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = hT
	a0 = 1
	goto u
lF:
	hR = *(*int32)(unsafe.Add(a, uint32(j)))
	if hR&1 == 0 {
		goto lJ
	}
	rP = hR & -2
	Lf = *(*int32)(unsafe.Add(a, uint32(rP)+112))
	hS = 0
	m.StepsLeft = b - 1
	rQ = Fn5610(m, Lf, hS, rN, hS, rP)
	a = m.M
	b = m.StepsLeft
	if rQ == hS {
		rZ = 0
		goto b2
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rR = Lg
	hT = rQ
	goto lG
lJ:
	Le = 1
	*(*uint8)(unsafe.Add(a, uint32(hR)+73)) = uint8(Le)
	a0 = 0
	goto u
lH:
	base.MemoryCopy(m, hT, rR, rS)
	goto lI
b1:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = rY
	rZ = rT
	goto b2
lD:
	Li = 1
	*(*uint8)(unsafe.Add(a, uint32(hU)+73)) = uint8(Li)
	a0 = 0
	goto u
jW:
	hV = rF
	goto jX
jY:
	a1 = 0
	r3 = r2
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = a1 + hV
	Ll = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	*(*uint16)(unsafe.Add(a, uint32(Lk+a1))) = uint16(Ll)
	Lm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r4 = 2
	Ln = int32(*(*uint16)(unsafe.Add(a, uint32(ek+r4))))
	*(*uint16)(unsafe.Add(a, uint32(Lm+a1+r4))) = uint16(Ln)
	Lo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hW = 4
	Lp = int32(*(*uint16)(unsafe.Add(a, uint32(ek+hW))))
	*(*uint16)(unsafe.Add(a, uint32(Lo+a1+hW))) = uint16(Lp)
	Lq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r5 = 6
	Lr = int32(*(*uint16)(unsafe.Add(a, uint32(ek+r5))))
	*(*uint16)(unsafe.Add(a, uint32(Lq+a1+r5))) = uint16(Lr)
	hX = r3 + hW
	if aX&-4 != hX {
		a1 = a1 + 8
		r3 = hX
		goto lK
	}
	if r1 == 0 {
		goto j1
	}
	r6 = hX
	goto jZ
lt:
	sb = 8578743
	en = 1
	goto lu
lv:
	sc = 1
	sd = en + sc
	if sd != sc {
		goto lL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eo == c+192 {
		goto lM
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep == 0 {
		goto lN
	}
	if 536870911 < uint32(ep) {
		goto aD
	}
	eq = 1
	sj = ep << 2
	a2 = ep<<(uint(eq)%32) | base.B2i32(uint32(eq) < uint32(eq<<(uint(0-base.I32_clz(sj-eq))%32)-sj))
	a3 = eo
aE:
	if c+192 == a3 {
		goto lO
	}
	sq = 1
	sr = a2 << (uint(sq) % 32)
	m.StepsLeft = b - 1
	ss = Fn1064(m, a3, sr)
	a = m.M
	b = m.StepsLeft
	if ss != 0 {
		sv = ss
		goto b3
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if h3&1 == 0 {
		goto lP
	}
	st = h3 & -2
	LD = *(*int32)(unsafe.Add(a, uint32(st)+112))
	m.StepsLeft = b - 1
	su = Fn5610(m, LD, 2, sr, a3, st)
	a = m.M
	b = m.StepsLeft
	if su != 0 {
		sv = su
		goto b3
	}
	a4 = 0
v:
	if a4 == 0 {
		goto lQ
	}
	LE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	sx = LE
	goto lw
aD:
	hZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if hZ&1 != 0 {
		goto lR
	}
	Lx = 1
	*(*uint8)(unsafe.Add(a, uint32(hZ)+74)) = uint8(Lx)
	a4 = 0
	goto v
lL:
	se = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hY = se + sd
	if base.B2i32(uint32(hY) < uint32(se))|base.B2i32(536870911 < uint32(hY)) != 0 {
		goto aD
	}
	sf = 0
	sg = 1
	sh = (sf - base.I32_clz(hY<<(uint(sg)%32)-sg)) & 31
	if sh == sf {
		goto aD
	}
	si = 1
	Lw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = int32(uint32(si<<(uint(sh)%32)) >> (uint(si) % 32))
	a3 = Lw
	goto aE
lM:
	a2 = 64
	a3 = eo
	goto aE
lN:
	a2 = 1
	a3 = eo
	goto aE
lR:
	m.StepsLeft = b - 1
	Fn6732(m, hZ&-2)
	a = m.M
	b = m.StepsLeft
	a4 = 0
	goto v
b4:
	a4 = sw
	goto v
lO:
	sk = a2 << 1
	m.StepsLeft = b - 1
	sl = Fn1061(m, sk)
	a = m.M
	b = m.StepsLeft
	if sl == 0 {
		goto lS
	}
	so = a3
	h2 = sl
lT:
	LB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	sp = LB << 1
	if sp != 0 {
		goto lU
	}
lV:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h2
	a4 = 1
	goto v
lS:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if h0&1 == 0 {
		goto lW
	}
	sm = h0 & -2
	Lz = *(*int32)(unsafe.Add(a, uint32(sm)+112))
	h1 = 0
	m.StepsLeft = b - 1
	sn = Fn5610(m, Lz, h1, sk, h1, sm)
	a = m.M
	b = m.StepsLeft
	if sn == h1 {
		sw = 0
		goto b4
	}
	LA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	so = LA
	h2 = sn
	goto lT
lW:
	Ly = 1
	*(*uint8)(unsafe.Add(a, uint32(h0)+73)) = uint8(Ly)
	a4 = 0
	goto v
lU:
	base.MemoryCopy(m, h2, so, sp)
	goto lV
b3:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = sv
	sw = sq
	goto b4
lP:
	LC = 1
	*(*uint8)(unsafe.Add(a, uint32(h3)+73)) = uint8(LC)
	a4 = 0
	goto v
lQ:
	b3 = 5
	goto N
lx:
	sz = sy
	goto ly
jw:
	C = base.F64_convert_i32_u(int32(uint32(et) >> 16))
	goto bH
jx:
	h4 = es + 8
	goto jy
jz:
	m.StepsLeft = b - 1
	Wp = Fn1801(m, h4, sA)
	a = m.M
	b = m.StepsLeft
	C = Wp
	goto bH
jA:
	IB = o3
	goto jB
jC:
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = gG
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = gG
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = gG
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = gG
	eu = 0
	ev = c + 304
	LJ = m.G0
	a5 = LJ - 16
	m.G0 = a5
	if base.B2i32(base.F64_ge(C, float64(-2.147483648e+09)) == eu)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(C)&9223372036854775807))|(base.B2i32(base.F64_le(C, float64(2.147483647e+09)) == eu)|base.F64_ne(C, base.F64_trunc(C))) == eu {
		goto lX
	}
	LO = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if LO&1 != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	LP = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if LP == 0 {
		goto b5
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 6
	*(*int64)(unsafe.Add(a, _consts[47])) = 94489280506
	LQ = 101
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(LQ)
	*(*int32)(unsafe.Add(a, _consts[49])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[50])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[51])) = 9
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
b5:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ev
	m.StepsLeft = b - 1
	Fn10886(m, C, a5+4)
	a = m.M
	b = m.StepsLeft
	LR = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	LS = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	LT = 0
	*(*uint8)(unsafe.Add(a, uint32(LR+LS))) = uint8(LT)
lY:
	m.G0 = a5 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ev
	m.StepsLeft = b - 1
	Fn11038(m, l0, 535, c+48, 1)
	a = m.M
	b = m.StepsLeft
	U = eu
	V = o
	goto c
lX:
	sB = c + 335
	h5 = base.I32_trunc_sat_f64_s(C)
	if 0 <= h5 {
		goto lZ
	}
	LK = 45
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(LK)
	ew = 0 - h5
	h6 = c + 305
l0:
	sC = sB - h6
	if sC <= 9 {
		goto l1
	}
l2:
	m.StepsLeft = b - 1
	LM = Fn622(m, h6, ew)
	a = m.M
	b = m.StepsLeft
	sF = LM
l3:
	LN = 0
	*(*uint8)(unsafe.Add(a, uint32(sF))) = uint8(LN)
	goto lY
lZ:
	ew = h5
	h6 = ev
	goto l0
l1:
	sD = 1
	sE = int32(uint32((32-base.I32_clz(ew|sD))*1233) >> 12)
	LL = *(*int32)(unsafe.Add(a, uint32(sE<<2)+uint32(_consts[53])))
	if sC < sE-base.B2i32(uint32(ew) < uint32(LL))+sD {
		sF = sB
		goto l3
	}
	goto l2
bI:
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if Mm&16 != 0 {
		sP = eA
		goto b6
	}
	m.StepsLeft = b - 1
	sO = Fn5955(m, eA, l0)
	a = m.M
	b = m.StepsLeft
	if sO != 0 {
		sP = sO
		goto b6
	}
	cS = 0
l4:
	if cS == 0 {
		U = ex
		V = o
		goto c
	}
	m.StepsLeft = b - 1
	Mo = Fn1018(m, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = Mo
	V4 = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = V4
	Mp = m.G0
	af = Mp - 32
	m.G0 = af
	sQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(sQ) <= 3 {
		goto l5
	}
	sR = 13
l6:
	s = c + 176
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = 25524224
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 7
	Il = *(*int64)(unsafe.Add(a, uint32(c+56)))
	*(*int64)(unsafe.Add(a, uint32(af))) = Il
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = Il
	V5 = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = V5
	m.StepsLeft = b - 1
	sS = Fn2231(m, n, sR, af+8, af)
	a = m.M
	b = m.StepsLeft
	if sS&1 != 0 {
		in = sS
		goto b7
	}
	eB = base.I32_trunc_sat_f64_u(C) - 1
	if 7 <= uint32(eB) {
		goto ao
	}
	sT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(sT) <= uint32(eB) {
		goto l7
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	sU = Mr + eB<<3
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	a6 = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	Ms = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(Ms) < uint32(a6) {
		goto l8
	}
	if a6 == 0 {
		goto b8
	}
l9:
	if sV != 0 {
		goto ma
	}
	ik = 2
mb:
	tg = 3
	th = a6 & tg
	ti = 0
	if uint32(tg) <= uint32(a6-1) {
		goto mc
	}
	tm = ti
md:
	tn = th
	eG = tm << 1
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ML = int32(*(*uint16)(unsafe.Add(a, uint32(eG+ik))))
	*(*uint16)(unsafe.Add(a, uint32(MK+eG))) = uint16(ML)
	to = tn - 1
	if to != 0 {
		tn = to
		eG = eG + 2
		goto me
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a6
	in = 0
b7:
	m.G0 = af + 32
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	L = in
	W = 6
	w = o
	goto b
mf:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = base.I64_extend_i32_u(h8) | -489626271744
	cQ = 1
	sJ = ey + 24
	Ik = *(*int64)(unsafe.Add(a, uint32(sJ)))
	if uint64(Ik) < 18446743571198377984 {
		goto O
	}
	cR = base.I32_wrap_i64(Ik)
	ez = cR & -1048576
	LX = *(*int32)(unsafe.Add(a, uint32(ez)))
	if LX != 0 {
		goto O
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ez)+32))
	LY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h9)+8))))
	if LY == 0 {
		goto O
	}
	LZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ez+int32(uint32(cR)>>6)&16380-192)))))
	if int32(uint32(LZ)>>(uint(int32(uint32(cR)>>3))%32))&1 != 0 {
		goto O
	}
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+16)))
	if L0 == 1 {
		goto mg
	}
mh:
	Mc = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(cR&-4096)+4)))
	Me = *(*int32)(unsafe.Add(a, uint32(Md<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, Mc, cR, Me)
	a = m.M
	b = m.StepsLeft
O:
	o0 = *(*int64)(unsafe.Add(a, uint32(c+304)))
	*(*int64)(unsafe.Add(a, uint32(sJ))) = o0
	if uint64(o0) < 18446743571198377984 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o0)&-1048576)))
	if y == 0 {
		goto w
	}
	sK = *(*int32)(unsafe.Add(a, uint32(y)+188))
	if sK != ey {
		goto aF
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if uint32(cQ) < uint32(b4) {
		goto mi
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(y)+196))
	sM = Mg + b4
	if uint32(sM) < uint32(cQ) {
		goto aF
	}
	ia = 2
	ib = sM
mj:
	if uint32(cQ) < uint32(b4) {
		goto mk
	}
	ic = b4
ml:
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = ic
	if uint32(ia) < uint32(ib) {
		goto mm
	}
	sN = ia
mn:
	*(*int32)(unsafe.Add(a, uint32(y)+196)) = sN - ic
mo:
	eA = h8
	goto bI
jD:
	h7 = sH
	goto jE
jF:
	Ij = *(*int64)(unsafe.Add(a, uint32(sG+16)))
	if Ij&-4294967296 != -523986010112 {
		goto mp
	}
	sI = 0
mq:
	m.StepsLeft = b - 1
	h8 = Fn7589(m, l0, sI)
	a = m.M
	b = m.StepsLeft
	if h8 != 0 {
		goto mf
	}
	N = ex
	G = c
	Y = o
	goto a
mp:
	sI = base.I32_wrap_i64(Ij)
	goto mq
mg:
	L6 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	L9 = *(*int32)(unsafe.Add(a, uint32(L6)+68))
	Ma = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma+172)))
	if L9 != Mb {
		goto O
	}
	goto mh
mr:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto mo
aF:
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if Mh != 1 {
		goto w
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(ey&-1048576)))
	if Mi != 0 {
		goto w
	}
	if sK != 0 {
		goto ms
	}
mt:
	*(*int32)(unsafe.Add(a, uint32(y)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = cQ
	*(*int32)(unsafe.Add(a, uint32(y)+188)) = ey
	Mk = *(*int32)(unsafe.Add(a, uint32(y)+172))
	Ml = *(*int32)(unsafe.Add(a, uint32(y)+184))
	if uint32(Mk) < uint32(Ml) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, 21)
	a = m.M
	b = m.StepsLeft
	goto w
mi:
	sL = 2
	if uint32(sL) < uint32(b4) {
		goto aF
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(y)+196))
	ia = sL
	ib = Mf + b4
	goto mj
mk:
	ic = cQ
	goto ml
mm:
	sN = ib
	goto mn
ms:
	m.StepsLeft = b - 1
	Mj = Fn1126(m, y+160, y+188)
	a = m.M
	b = m.StepsLeft
	if Mj == 0 {
		goto mr
	}
	goto mt
b6:
	m.StepsLeft = b - 1
	Mn = Fn5993(m, l0, sP)
	a = m.M
	b = m.StepsLeft
	cS = Mn
	goto l4
l5:
	Mq = *(*int32)(unsafe.Add(a, uint32(sQ<<2)+uint32(_consts[58])))
	sR = Mq
	goto l6
l7:
	oW = sT
	oX = eB
	goto ap
l8:
	Mt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	sW = a6 - Mt
	if sW != 1 {
		goto mu
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if eC == c+192 {
		goto mv
	}
	eD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eD == 0 {
		goto mw
	}
	if 536870911 < uint32(eD) {
		goto aG
	}
	eE = 1
	s2 = eD << 2
	a7 = eD<<(uint(eE)%32) | base.B2i32(uint32(eE) < uint32(eE<<(uint(0-base.I32_clz(s2-eE))%32)-s2))
	a8 = eC
aH:
	if c+192 == a8 {
		goto mx
	}
	s9 = 1
	ta = a7 << (uint(s9) % 32)
	m.StepsLeft = b - 1
	tb = Fn1064(m, a8, ta)
	a = m.M
	b = m.StepsLeft
	if tb != 0 {
		te = tb
		goto b9
	}
	ij = *(*int32)(unsafe.Add(a, uint32(s)))
	if ij&1 == 0 {
		goto my
	}
	tc = ij & -2
	MB = *(*int32)(unsafe.Add(a, uint32(tc)+112))
	m.StepsLeft = b - 1
	td = Fn5610(m, MB, 2, ta, a8, tc)
	a = m.M
	b = m.StepsLeft
	if td != 0 {
		te = td
		goto b9
	}
	a9 = 0
x:
	if a9 != 0 {
		goto l9
	}
	in = 5
	goto b7
aG:
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if ie&1 != 0 {
		goto mz
	}
	Mv = 1
	*(*uint8)(unsafe.Add(a, uint32(ie)+74)) = uint8(Mv)
	a9 = 0
	goto x
mu:
	sX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	id = sX + sW
	if base.B2i32(uint32(id) < uint32(sX))|base.B2i32(536870911 < uint32(id)) != 0 {
		goto aG
	}
	sY = 0
	sZ = 1
	s0 = (sY - base.I32_clz(id<<(uint(sZ)%32)-sZ)) & 31
	if s0 == sY {
		goto aG
	}
	s1 = 1
	Mu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = int32(uint32(s1<<(uint(s0)%32)) >> (uint(s1) % 32))
	a8 = Mu
	goto aH
mv:
	a7 = 64
	a8 = eC
	goto aH
mw:
	a7 = 1
	a8 = eC
	goto aH
mz:
	m.StepsLeft = b - 1
	Fn6732(m, ie&-2)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	goto x
ca:
	a9 = tf
	goto x
mx:
	s3 = a7 << 1
	m.StepsLeft = b - 1
	s4 = Fn1061(m, s3)
	a = m.M
	b = m.StepsLeft
	if s4 == 0 {
		goto mA
	}
	s7 = a8
	ii = s4
mB:
	Mz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	s8 = Mz << 1
	if s8 != 0 {
		goto mC
	}
mD:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ii
	a9 = 1
	goto x
mA:
	ig = *(*int32)(unsafe.Add(a, uint32(s)))
	if ig&1 == 0 {
		goto mE
	}
	s5 = ig & -2
	Mx = *(*int32)(unsafe.Add(a, uint32(s5)+112))
	ih = 0
	m.StepsLeft = b - 1
	s6 = Fn5610(m, Mx, ih, s3, ih, s5)
	a = m.M
	b = m.StepsLeft
	if s6 == ih {
		tf = 0
		goto ca
	}
	My = *(*int32)(unsafe.Add(a, uint32(s)+4))
	s7 = My
	ii = s6
	goto mB
mE:
	Mw = 1
	*(*uint8)(unsafe.Add(a, uint32(ig)+73)) = uint8(Mw)
	a9 = 0
	goto x
mC:
	base.MemoryCopy(m, ii, s7, s8)
	goto mD
b9:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = te
	tf = s9
	goto ca
my:
	MA = 1
	*(*uint8)(unsafe.Add(a, uint32(ij)+73)) = uint8(MA)
	a9 = 0
	goto x
ma:
	ik = sV
	goto mb
mc:
	ba = F
	tj = ti
mF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eF = ba + ik
	MD = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	*(*uint16)(unsafe.Add(a, uint32(MC+ba))) = uint16(MD)
	ME = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tk = 2
	MF = int32(*(*uint16)(unsafe.Add(a, uint32(eF+tk))))
	*(*uint16)(unsafe.Add(a, uint32(ME+ba+tk))) = uint16(MF)
	MG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	il = 4
	MH = int32(*(*uint16)(unsafe.Add(a, uint32(eF+il))))
	*(*uint16)(unsafe.Add(a, uint32(MG+ba+il))) = uint16(MH)
	MI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tl = 6
	MJ = int32(*(*uint16)(unsafe.Add(a, uint32(eF+tl))))
	*(*uint16)(unsafe.Add(a, uint32(MI+ba+tl))) = uint16(MJ)
	im = tj + il
	if a6&-4 != im {
		ba = ba + 8
		tj = im
		goto mF
	}
	if th == 0 {
		goto b8
	}
	tm = im
	goto md
d:
	jr = 0
	Im = *(*int64)(unsafe.Add(a, uint32(cL+16)))
	if Im&-4294967296 != -523986010112 {
		goto mG
	}
	eH = jr
mH:
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if NB&16 != 0 {
		uI = eH
		goto cb
	}
	m.StepsLeft = b - 1
	uH = Fn5955(m, eH, l0)
	a = m.M
	b = m.StepsLeft
	if uH != 0 {
		uI = uH
		goto cb
	}
	cU = 0
mI:
	if cU == 0 {
		U = jr
		V = o
		goto c
	}
	ND = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	js = Fn7727(m, ND+7312, l0, cU)
	a = m.M
	b = m.StepsLeft
	if js != 0 {
		goto mJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	U = jr
	V = o
	goto c
ib:
	is = 0
	goto bv
ic:
	MN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if io&64 != 0 {
		goto mK
	}
	tr = MN
mL:
	m.StepsLeft = b - 1
	MO = Fn1011(m, tp, tr, tq)
	a = m.M
	b = m.StepsLeft
	is = base.B2i32(MO == 0)
	goto bv
mK:
	tr = e + 8
	goto mL
id:
	ts = e + 8
	goto ie
ii:
	P = 1
	goto d
ij:
	ix = 0
	goto bw
ik:
	MR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if it&64 != 0 {
		goto mM
	}
	ty = MR
mN:
	m.StepsLeft = b - 1
	MS = Fn1011(m, tw, ty, tx)
	a = m.M
	b = m.StepsLeft
	ix = base.B2i32(MS == 0)
	goto bw
mM:
	ty = e + 8
	goto mN
il:
	tz = e + 8
	goto im
ip:
	P = 2
	goto d
iq:
	iC = 0
	goto bx
ir:
	MV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iy&64 != 0 {
		goto mO
	}
	tF = MV
mP:
	m.StepsLeft = b - 1
	MW = Fn1011(m, tD, tF, tE)
	a = m.M
	b = m.StepsLeft
	iC = base.B2i32(MW == 0)
	goto bx
mO:
	tF = e + 8
	goto mP
is:
	tG = e + 8
	goto it
iw:
	P = 3
	goto d
ix:
	iI = 0
	goto by
iy:
	MZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iE&64 != 0 {
		goto mQ
	}
	tL = MZ
mR:
	m.StepsLeft = b - 1
	M0 = Fn1011(m, tK, tL, iD)
	a = m.M
	b = m.StepsLeft
	iI = base.B2i32(M0 == 0)
	goto by
mQ:
	tL = e + 8
	goto mR
iz:
	tM = e + 8
	goto iA
iD:
	P = 4
	goto d
iE:
	iN = 0
	goto bz
iF:
	M3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iJ&64 != 0 {
		goto mS
	}
	tS = M3
mT:
	m.StepsLeft = b - 1
	M4 = Fn1011(m, tQ, tS, tR)
	a = m.M
	b = m.StepsLeft
	iN = base.B2i32(M4 == 0)
	goto bz
mS:
	tS = e + 8
	goto mT
iG:
	tT = e + 8
	goto iH
iK:
	iT = 0
	goto bA
iL:
	M7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iP&64 != 0 {
		goto mU
	}
	tY = M7
mV:
	m.StepsLeft = b - 1
	M8 = Fn1011(m, tX, tY, iO)
	a = m.M
	b = m.StepsLeft
	iT = base.B2i32(M8 == 0)
	goto bA
mU:
	tY = e + 8
	goto mV
iM:
	tZ = e + 8
	goto iN
iQ:
	P = 6
	goto d
iR:
	iY = 0
	goto bB
iS:
	Nb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iU&64 != 0 {
		goto mW
	}
	t5 = Nb
mX:
	m.StepsLeft = b - 1
	Nc = Fn1011(m, t3, t5, t4)
	a = m.M
	b = m.StepsLeft
	iY = base.B2i32(Nc == 0)
	goto bB
mW:
	t5 = e + 8
	goto mX
iT:
	t6 = e + 8
	goto iU
iX:
	i4 = 0
	goto bC
iY:
	Nf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i0&64 != 0 {
		goto mY
	}
	ub = Nf
mZ:
	m.StepsLeft = b - 1
	Ng = Fn1011(m, ua, ub, iZ)
	a = m.M
	b = m.StepsLeft
	i4 = base.B2i32(Ng == 0)
	goto bC
mY:
	ub = e + 8
	goto mZ
iZ:
	uc = e + 8
	goto i0
i3:
	P = 8
	goto d
i4:
	i9 = 0
	goto bD
i5:
	Nj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i5&64 != 0 {
		goto m0
	}
	ui = Nj
m1:
	m.StepsLeft = b - 1
	Nk = Fn1011(m, ug, ui, uh)
	a = m.M
	b = m.StepsLeft
	i9 = base.B2i32(Nk == 0)
	goto bD
m0:
	ui = e + 8
	goto m1
i6:
	uj = e + 8
	goto i7
ja:
	je = 0
	goto bE
jb:
	Nn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ja&64 != 0 {
		goto m2
	}
	up = Nn
m3:
	m.StepsLeft = b - 1
	No = Fn1011(m, un, up, uo)
	a = m.M
	b = m.StepsLeft
	je = base.B2i32(No == 0)
	goto bE
m2:
	up = e + 8
	goto m3
jc:
	uq = e + 8
	goto jd
jg:
	P = 10
	goto d
jh:
	jj = 0
	goto bF
ji:
	Nr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jf&64 != 0 {
		goto m4
	}
	uw = Nr
m5:
	m.StepsLeft = b - 1
	Ns = Fn1011(m, uu, uw, uv)
	a = m.M
	b = m.StepsLeft
	jj = base.B2i32(Ns == 0)
	goto bF
m4:
	uw = e + 8
	goto m5
jj:
	ux = e + 8
	goto jk
jn:
	P = 11
	goto d
jo:
	jp = 0
	goto bG
jp:
	Nv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jl&64 != 0 {
		goto m6
	}
	uC = Nv
m7:
	m.StepsLeft = b - 1
	Nw = Fn1011(m, uB, uC, jk)
	a = m.M
	b = m.StepsLeft
	jp = base.B2i32(Nw == 0)
	goto bG
m6:
	uC = e + 8
	goto m7
jq:
	uD = e + 8
	goto jr
ju:
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = jq
	*(*int32)(unsafe.Add(a, uint32(cT))) = Nz
	m.StepsLeft = b - 1
	Fn1069(m, l0, 540, cT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, jq)
	a = m.M
	b = m.StepsLeft
	goto jv
mG:
	eH = base.I32_wrap_i64(Im)
	goto mH
cb:
	m.StepsLeft = b - 1
	NC = Fn5993(m, l0, uI)
	a = m.M
	b = m.StepsLeft
	cU = NC
	goto mI
mJ:
	NE = m.G0
	ay = NE - 16
	m.G0 = ay
	eI = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[44])))
	uJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(uJ) <= 3 {
		goto m8
	}
	cV = F
m9:
	uK = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(js)))
	v = c + 176
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = ay + 12
	NG = m.G0
	D = NG - 80
	m.G0 = D
	uM = -1
	NH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uK < NH {
		H = uM
		goto P
	}
	if cW == 0 {
		goto na
	}
	if 0 <= cX {
		goto nb
	}
nc:
	*(*int32)(unsafe.Add(a, uint32(b5))) = 1
	H = uM
P:
	m.G0 = D + 80
	uZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if uZ == 15 {
		goto nd
	}
	jK = uZ
ne:
	vw = 0
	if jK <= vw {
		goto nf
	}
	if jK == 7 {
		goto ng
	}
	vx = 3
nh:
	jL = vx
cc:
	m.G0 = ay + 16
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	L = jL
	W = 5
	w = o
	goto b
m8:
	NF = *(*int32)(unsafe.Add(a, uint32(uJ<<2)+uint32(_consts[59])))
	cV = NF
	goto m9
cd:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 25837860
	if uV&4 == 0 {
		H = cY
		goto P
	}
	NR = *(*int32)(unsafe.Add(a, uint32(D)+32))
	uW = NR - 4
	NS = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = NS - 1
	*(*int32)(unsafe.Add(a, uint32(uW))) = uX
	if uX != 0 {
		H = cY
		goto P
	}
	NT = *(*int32)(unsafe.Add(a, uint32(D)+32))
	uY = NT - 4
	if uY == 25542640 {
		H = cY
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, uY)
	a = m.M
	b = m.StepsLeft
	H = cY
	goto P
nb:
	NL = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+20)) = uint16(NL)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 25837860
	uP = 0
	m.StepsLeft = b - 1
	ju = Fn8750(m, D+16, uL+eI*192+cV<<6+1080, uP)
	a = m.M
	b = m.StepsLeft
	NM = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	eJ = int32(*(*int16)(unsafe.Add(a, uint32(D)+20)))
	if eJ < uP {
		goto ni
	}
	ar = eJ >> 5
nj:
	jv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 0 < jv {
		goto aI
	}
	uQ = 1
	if eJ&uQ != 0 {
		jy = uQ
		goto ce
	}
	if base.B2i32(cX < ar)|base.B2i32(ar <= 0) != 0 {
		jx = jv
		goto cf
	}
	NN = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	if eJ&2 != 0 {
		goto nk
	}
	jw = NN
nl:
	if jw == cW {
		jx = jv
		goto cf
	}
	uR = ar << 1
	if uR != 0 {
		goto nm
	}
nn:
	NO = *(*int32)(unsafe.Add(a, uint32(b5)))
	jx = NO
cf:
	uS = 0
	if base.B2i32(ar < uS)|base.B2i32(uS < jx) != 0 {
		goto aI
	}
	if uint32(ar) < uint32(cX) {
		goto no
	}
	if cX == ar {
		goto np
	}
	uU = 15
nq:
	jy = uU
ce:
	*(*int32)(unsafe.Add(a, uint32(b5))) = jy
aI:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cW
	NQ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+20)))
	uV = NQ
	cY = ar
	goto cd
na:
	if cX != 0 {
		goto nc
	}
	NI = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+20)) = uint16(NI)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 25837860
	uN = 0
	m.StepsLeft = b - 1
	NJ = Fn8750(m, D+16, uL+eI*192+cV<<6+1080, uN)
	a = m.M
	b = m.StepsLeft
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)+8))
	jt = int32(*(*int16)(unsafe.Add(a, uint32(D)+20)))
	if jt < uN {
		goto nr
	}
	uO = jt >> 5
ns:
	uV = jt
	cY = uO
	goto cd
nr:
	uO = NK
	goto ns
ni:
	ar = NM
	goto nj
nk:
	jw = ju + 6
	goto nl
nm:
	base.MemoryCopy(m, cW, jw, uR)
	goto nn
no:
	uT = 0
	*(*uint16)(unsafe.Add(a, uint32(cW+ar<<1))) = uint16(uT)
	NP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if NP == -124 {
		jy = uT
		goto ce
	}
	goto aI
np:
	uU = -124
	goto nq
nd:
	NU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(H) <= uint32(NU) {
		goto nt
	}
	NV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	u0 = H - NV
	if u0 != 1 {
		goto nu
	}
	eK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eK == c+192 {
		goto nv
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eL == 0 {
		goto nw
	}
	if 536870911 < uint32(eL) {
		goto aJ
	}
	eM = 1
	u6 = eL << 2
	bb = eL<<(uint(eM)%32) | base.B2i32(uint32(eM) < uint32(eM<<(uint(0-base.I32_clz(u6-eM))%32)-u6))
	bc = eK
aK:
	if c+192 == bc {
		goto nx
	}
	vd = 1
	ve = bb << (uint(vd) % 32)
	m.StepsLeft = b - 1
	vf = Fn1064(m, bc, ve)
	a = m.M
	b = m.StepsLeft
	if vf != 0 {
		vi = vf
		goto cg
	}
	jE = *(*int32)(unsafe.Add(a, uint32(v)))
	if jE&1 == 0 {
		goto ny
	}
	vg = jE & -2
	N3 = *(*int32)(unsafe.Add(a, uint32(vg)+112))
	m.StepsLeft = b - 1
	vh = Fn5610(m, N3, 2, ve, bc, vg)
	a = m.M
	b = m.StepsLeft
	if vh != 0 {
		vi = vh
		goto cg
	}
	bd = 0
y:
	if bd == 0 {
		jL = 5
		goto cc
	}
nt:
	vk = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(js)))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b6 = ay + 12
	N4 = m.G0
	E = N4 - 80
	m.G0 = E
	N5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if vk < N5 {
		goto Q
	}
	if cZ == 0 {
		goto nz
	}
	if 0 <= H {
		goto nA
	}
nB:
	*(*int32)(unsafe.Add(a, uint32(b6))) = 1
Q:
	m.G0 = E + 80
	Oi = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	jK = Oi
	goto ne
aJ:
	jA = *(*int32)(unsafe.Add(a, uint32(v)))
	if jA&1 != 0 {
		goto nC
	}
	NX = 1
	*(*uint8)(unsafe.Add(a, uint32(jA)+74)) = uint8(NX)
	bd = 0
	goto y
nu:
	u1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jz = u1 + u0
	if base.B2i32(uint32(jz) < uint32(u1))|base.B2i32(536870911 < uint32(jz)) != 0 {
		goto aJ
	}
	u2 = 0
	u3 = 1
	u4 = (u2 - base.I32_clz(jz<<(uint(u3)%32)-u3)) & 31
	if u4 == u2 {
		goto aJ
	}
	u5 = 1
	NW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = int32(uint32(u5<<(uint(u4)%32)) >> (uint(u5) % 32))
	bc = NW
	goto aK
nv:
	bb = 64
	bc = eK
	goto aK
nw:
	bb = 1
	bc = eK
	goto aK
nC:
	m.StepsLeft = b - 1
	Fn6732(m, jA&-2)
	a = m.M
	b = m.StepsLeft
	bd = 0
	goto y
ch:
	bd = vj
	goto y
nx:
	u7 = bb << 1
	m.StepsLeft = b - 1
	u8 = Fn1061(m, u7)
	a = m.M
	b = m.StepsLeft
	if u8 == 0 {
		goto nD
	}
	vb = bc
	jD = u8
nE:
	N1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	vc = N1 << 1
	if vc != 0 {
		goto nF
	}
nG:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = jD
	bd = 1
	goto y
nD:
	jB = *(*int32)(unsafe.Add(a, uint32(v)))
	if jB&1 == 0 {
		goto nH
	}
	u9 = jB & -2
	NZ = *(*int32)(unsafe.Add(a, uint32(u9)+112))
	jC = 0
	m.StepsLeft = b - 1
	va = Fn5610(m, NZ, jC, u7, jC, u9)
	a = m.M
	b = m.StepsLeft
	if va == jC {
		vj = 0
		goto ch
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	vb = N0
	jD = va
	goto nE
nH:
	NY = 1
	*(*uint8)(unsafe.Add(a, uint32(jB)+73)) = uint8(NY)
	bd = 0
	goto y
nF:
	base.MemoryCopy(m, jD, vb, vc)
	goto nG
cg:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = vi
	vj = vd
	goto ch
ny:
	N2 = 1
	*(*uint8)(unsafe.Add(a, uint32(jE)+73)) = uint8(N2)
	bd = 0
	goto y
ci:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 25837860
	if vs&4 == 0 {
		goto Q
	}
	Of = *(*int32)(unsafe.Add(a, uint32(E)+32))
	vt = Of - 4
	Og = *(*int32)(unsafe.Add(a, uint32(vt)))
	vu = Og - 1
	*(*int32)(unsafe.Add(a, uint32(vt))) = vu
	if vu != 0 {
		goto Q
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(E)+32))
	vv = Oh - 4
	if vv == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, vv)
	a = m.M
	b = m.StepsLeft
	goto Q
nA:
	N9 = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+20)) = uint16(N9)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 25837860
	vm = 0
	m.StepsLeft = b - 1
	jF = Fn8750(m, E+16, vl+eI*192+cV<<6+1080, vm)
	a = m.M
	b = m.StepsLeft
	Oa = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	eN = int32(*(*int16)(unsafe.Add(a, uint32(E)+20)))
	if eN < vm {
		goto nI
	}
	az = eN >> 5
nJ:
	jG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 0 < jG {
		goto aL
	}
	vn = 1
	if eN&vn != 0 {
		jJ = vn
		goto cj
	}
	if base.B2i32(H < az)|base.B2i32(az <= 0) != 0 {
		jI = jG
		goto ck
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(jF)+16))
	if eN&2 != 0 {
		goto nK
	}
	jH = Ob
nL:
	if jH == cZ {
		jI = jG
		goto ck
	}
	vo = az << 1
	if vo != 0 {
		goto nM
	}
nN:
	Oc = *(*int32)(unsafe.Add(a, uint32(b6)))
	jI = Oc
ck:
	vp = 0
	if base.B2i32(az < vp)|base.B2i32(vp < jI) != 0 {
		goto aL
	}
	if uint32(az) < uint32(H) {
		goto nO
	}
	if H == az {
		goto nP
	}
	vr = 15
nQ:
	jJ = vr
cj:
	*(*int32)(unsafe.Add(a, uint32(b6))) = jJ
aL:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cZ
	Oe = int32(*(*uint16)(unsafe.Add(a, uint32(E)+20)))
	vs = Oe
	goto ci
nz:
	if H != 0 {
		goto nB
	}
	N6 = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+20)) = uint16(N6)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 25837860
	m.StepsLeft = b - 1
	N7 = Fn8750(m, E+16, vl+eI*192+cV<<6+1080, 0)
	a = m.M
	b = m.StepsLeft
	N8 = int32(*(*int16)(unsafe.Add(a, uint32(E)+20)))
	vs = N8
	goto ci
nI:
	az = Oa
	goto nJ
nK:
	jH = jF + 6
	goto nL
nM:
	base.MemoryCopy(m, cZ, jH, vo)
	goto nN
nO:
	vq = 0
	*(*uint16)(unsafe.Add(a, uint32(cZ+az<<1))) = uint16(vq)
	Od = *(*int32)(unsafe.Add(a, uint32(b6)))
	if Od == -124 {
		jJ = vq
		goto cj
	}
	goto aL
nP:
	vr = -124
	goto nQ
nf:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	jL = vw
	goto cc
ng:
	vx = 5
	goto nh
bq:
	OA = m.G0
	v2 = 16
	ag = OA - v2
	m.G0 = ag
	jZ = *(*int32)(unsafe.Add(a, uint32(au)))
	v3 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if v3&v2 == 0 {
		goto nR
	}
	b8 = jZ
	j1 = v3
nS:
	v5 = b8 + 8
	v6 = j1 & 64
	if j1&1024 != 0 {
		goto nT
	}
	OE = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if v6 != 0 {
		goto nU
	}
	j3 = OE
nV:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = j3
	OF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = j3 + OF<<1
	v8 = ag + 12
	m.StepsLeft = b - 1
	Fn6418(m, v8, l0, ag+4)
	a = m.M
	b = m.StepsLeft
	v9 = v8
nW:
	OG = *(*int32)(unsafe.Add(a, uint32(v9)))
	j4 = OG
nX:
	m.G0 = ag + 16
	wa = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = j4
	if wa != 0 {
		goto nY
	}
	j5 = j4
nZ:
	if j5 == 0 {
		cr = o
		goto p
	}
	j6 = j5
	goto hJ
hu:
	c1 = c0 + 8
	goto hv
hw:
	vB = 1
	if c1 != 0 {
		goto n0
	}
	eO = vB
n1:
	if uint32(Q) <= 15 {
		goto n2
	}
	m.StepsLeft = b - 1
	Op = Fn328(m, eO, Q)
	a = m.M
	b = m.StepsLeft
	c2 = Op
	goto ag
n0:
	eO = c1
	goto n1
n2:
	if Q == 0 {
		vY = vB
		goto hA
	}
	vC = Q & 3
	eP = 0
	if 4 <= uint32(Q) {
		goto n3
	}
	vE = eP
	vF = eP
n4:
	vG = vE
	jP = eO + vF
	vH = vC
n5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	vI = Oo | vG
	vJ = 1
	vK = vH - vJ
	if vK != 0 {
		vG = vI
		jP = jP + vJ
		vH = vK
		goto n5
	}
	vL = vI
n6:
	c2 = base.B2i32(0 <= base.I32_extend8_s(vL))
	goto ag
n3:
	vD = eP
	jM = eP
n7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = eO + jM
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+3))))
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+2))))
	Om = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+1))))
	On = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	jN = Ok | (Ol | (Om | (On | vD)))
	jO = jM + 4
	if Q&12 != jO {
		vD = jN
		jM = jO
		goto n7
	}
	if vC == 0 {
		vL = jN
		goto n6
	}
	vE = jN
	vF = jO
	goto n4
hx:
	eR = c1
	goto hy
hz:
	if Q == 0 {
		goto n8
	}
	vM = Q & 3
	vN = 0
	if 4 <= uint32(Q) {
		goto n9
	}
	vR = vN
	vS = vz
oa:
	jS = eR + vR<<1
	vT = vS
	vU = vM
ob:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ou = int32(*(*uint16)(unsafe.Add(a, uint32(jS))))
	vV = Ou | vT
	vW = vU - 1
	if vW != 0 {
		jS = jS + 2
		vT = vV
		vU = vW
		goto ob
	}
	vX = vV
oc:
	c2 = base.B2i32(uint32(vX&65535) < 128)
	goto ag
n8:
	c2 = 1
	goto ag
n9:
	b7 = eR
	vO = vN
	vP = vz
od:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oq = int32(*(*uint16)(unsafe.Add(a, uint32(b7+6))))
	vQ = 4
	Or = int32(*(*uint16)(unsafe.Add(a, uint32(b7+vQ))))
	Os = int32(*(*uint16)(unsafe.Add(a, uint32(b7+2))))
	Ot = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	jQ = Oq | (Or | (Os | (Ot | vP)))
	jR = vO + vQ
	if Q&12 != jR {
		b7 = b7 + 8
		vO = jR
		vP = jQ
		goto od
	}
	if vM == 0 {
		vX = jQ
		goto oc
	}
	vR = jR
	vS = jQ
	goto oa
hB:
	vZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if vZ == 0 {
		goto ah
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if jU&64 != 0 {
		goto oe
	}
	v0 = Ow
of:
	base.MemoryCopy(m, jT, v0, vZ)
	goto ah
oe:
	v0 = be + 8
	goto of
hC:
	jV = be + 8
	goto hD
hE:
	eS = jV
	goto hF
hG:
	jW = jT
	goto hH
hI:
	if c3 == 0 {
		goto ah
	}
	jX = jW
	jY = eS
og:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	*(*uint8)(unsafe.Add(a, uint32(jX))) = uint8(Oy)
	v1 = jY + 2
	if uint32(v1) < uint32(eS+c3<<1) {
		jX = jX + 1
		jY = v1
		goto og
	}
	goto ah
nR:
	v4 = 0
	m.StepsLeft = b - 1
	j0 = Fn5955(m, jZ, l0)
	a = m.M
	b = m.StepsLeft
	if j0 == v4 {
		j4 = v4
		goto nX
	}
	OB = *(*int32)(unsafe.Add(a, uint32(j0)))
	b8 = j0
	j1 = OB
	goto nS
nT:
	OC = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if v6 != 0 {
		goto oh
	}
	j2 = OC
oi:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = j2
	OD = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = j2 + OD
	v7 = ag + 12
	m.StepsLeft = b - 1
	Fn6424(m, v7, l0, ag+4)
	a = m.M
	b = m.StepsLeft
	v9 = v7
	goto nW
oh:
	j2 = v5
	goto oi
nU:
	j3 = v5
	goto nV
nY:
	m.StepsLeft = b - 1
	Fn1062(m, wa)
	a = m.M
	b = m.StepsLeft
	OH = *(*int32)(unsafe.Add(a, uint32(c)+340))
	j5 = OH
	goto nZ
hK:
	wb = j6
	goto hL
hM:
	if as == 0 {
		goto bt
	}
	wd = as & 3
	if 4 <= uint32(as) {
		goto oj
	}
	wf = j8
	wg = F
ok:
	kc = wf + b9
	wh = wd
	wi = wg
ol:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	wj = OP | wi
	wk = 1
	wl = wh - wk
	if wl != 0 {
		kc = kc + wk
		wh = wl
		wi = wj
		goto ol
	}
	wm = wj
om:
	if 0 <= base.I32_extend8_s(wm) {
		goto bt
	}
	bn = eT
	goto M
oj:
	j9 = j8
	we = F
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = j9 + b9
	OL = int32(*(*uint8)(unsafe.Add(a, uint32(eU+3))))
	OM = int32(*(*uint8)(unsafe.Add(a, uint32(eU+2))))
	ON = int32(*(*uint8)(unsafe.Add(a, uint32(eU+1))))
	OO = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	ka = OL | (OM | (ON | (OO | we)))
	kb = j9 + 4
	if as&12 != kb {
		j9 = kb
		we = ka
		goto on
	}
	if wd == 0 {
		wm = ka
		goto om
	}
	wf = kb
	wg = ka
	goto ok
br:
	eW = as & 15
	if eW == 0 {
		goto oo
	}
	wq = b9 + eV
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(wq))))
	if eW == 1 {
		kj = ke
		goto cl
	}
	wr = eW - 1
	ws = 3
	wt = wr & ws
	wu = 0
	if uint32(ws) <= uint32(eW-2) {
		goto op
	}
	wx = wu
	wy = ke
oq:
	wz = wt
	ki = wx + eV + b9 + 1
	wA = wy
or:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OV = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	wB = OV | wA
	wC = 1
	wD = wz - wC
	if wD != 0 {
		wz = wD
		ki = ki + wC
		wA = wB
		goto or
	}
	kj = wB
cl:
	kk = base.B2i32(0 <= base.I32_extend8_s(kj))
	goto bs
hO:
	wo = 16
	wp = wn - wo
	if wp != 0 {
		wn = wp
		kd = kd + wo
		goto hN
	}
	goto br
oo:
	kk = 1
	goto bs
op:
	kf = wu
	wv = ke
os:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = kf + wq
	ww = 4
	OR = int32(*(*uint8)(unsafe.Add(a, uint32(eX+ww))))
	OS = int32(*(*uint8)(unsafe.Add(a, uint32(eX+3))))
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(eX+2))))
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(eX+1))))
	kg = OR | (OS | (OT | (OU | wv)))
	kh = kf + ww
	if wr&-4 != kh {
		kf = kh
		wv = kg
		goto os
	}
	if wt == 0 {
		kj = kg
		goto cl
	}
	wx = kh
	wy = kg
	goto oq
aj:
	wU = 0
	*(*uint8)(unsafe.Add(a, uint32(kl)+1)) = uint8(wU)
	*(*uint8)(unsafe.Add(a, uint32(kl)+2)) = uint8(wU)
	goto hR
hP:
	wE = base.I32_wrap_i64(int64(uint64(In) >> 32))
	ca = 0
	km = 0
ot:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ca+wE))))
	if uint32((kn&223-65)&255) < 26 {
		wG = 1
		goto cm
	}
	if uint32((kn-48)&255) < 10 {
		wG = 2
		goto cm
	}
	if base.B2i32(ca == 0)|base.B2i32(kn != 45) != 0 {
		goto aj
	}
	wF = ca + 1
	if uint32(wF) < uint32(aA) {
		wJ = ca
		wK = wF
		wL = km
		goto cn
	}
	goto aj
co:
	goto hQ
cn:
	if uint32(wJ-3) <= 5 {
		goto ou
	}
	wT = wL
ov:
	if wT&255 != 0 {
		goto aj
	}
	goto co
ow:
	wJ = aA
	wK = aA + 1
	wL = wH
	goto cn
cm:
	wH = wG | km
	wI = ca + 1
	if aA != wI {
		ca = wI
		km = wH
		goto ot
	}
	goto ow
ou:
	bf = wK
ox:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA) <= uint32(bf) {
		goto co
	}
	wM = aA - bf
	wN = 0
	c4 = wN
	ko = wN
oy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c4+(bf+wE)))))
	if uint32((kp&223-65)&255) < 26 {
		goto oz
	}
	if 10 <= uint32((kp-48)&255) {
		goto oA
	}
	wO = 2
oB:
	wP = wO | ko
	wQ = c4 + 1
	if wM != wQ {
		c4 = wQ
		ko = wP
		goto oy
	}
	kq = wM
	wS = wP
oC:
	if uint32(kq-3) < 6 {
		bf = kq + bf + 1
		goto ox
	}
	wT = wS
	goto ov
oA:
	wR = c4 + bf
	if base.B2i32(kp != 45)|base.B2i32(uint32(wR) <= uint32(bf))|base.B2i32(uint32(aA) <= uint32(wR+1)) != 0 {
		goto aj
	}
	kq = c4
	wS = ko
	goto oC
oz:
	wO = 1
	goto oB
hT:
	m.StepsLeft = b - 1
	OZ = Fn11088(m, i+52, 1, 64)
	a = m.M
	b = m.StepsLeft
	if OZ != 0 {
		O0 = *(*int32)(unsafe.Add(a, uint32(i)+56))
		wX = O0
		goto hU
	}
	aB = 5
	goto r
hV:
	wY = ku + 32
	goto hW
hX:
	aB = 5
	goto r
hY:
	ky = w0
	goto hZ
e:
	aa = 0
	goto j
h0:
	eZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	O9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	switch O9 - 8 {
	case 0:
	default:
		goto e
	case 11:
		goto oD
	}
	Wc = *(*int64)(unsafe.Add(a, uint32(eZ)))
	if Wc != 7161683750956069737 {
		goto e
	}
	aa = 8481493
	goto j
oD:
	V9 = *(*int64)(unsafe.Add(a, uint32(eZ)))
	Wa = *(*int64)(unsafe.Add(a, uint32(eZ+8)))
	Wb = *(*int64)(unsafe.Add(a, uint32(eZ+11)))
	if base.B2i32(V9^7163380306121618533|(Wa^7002364546223268141)|(Wb^7882825887411172453) == 0) == 0 {
		goto e
	}
	aa = 8537609
	goto j
h1:
	Pi = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pi == 29547 {
		goto oE
	}
	Pm = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pm == 29549 {
		goto oF
	}
	Pp = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pp != 26482 {
		goto oG
	}
oH:
	Io = *(*int64)(unsafe.Add(a, uint32(ah)))
	e0 = base.I32_wrap_i64(Io)
	if e0 != 0 {
		goto oI
	}
	Pu = 25926336
	Pv = *(*int32)(unsafe.Add(a, _consts[60]))
	xc = Pv
	xd = Pu
oJ:
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(xc+e0))))
	if Pw != 0 {
		kE = 0
		goto cp
	}
	Px = *(*int32)(unsafe.Add(a, uint32(xd-538896)))
	xe = Px
oK:
	kE = xe
cp:
	aa = kE
	goto j
oE:
	kz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Pj = *(*int32)(unsafe.Add(a, uint32(ah)))
	switch Pj - 7 {
	case 0:
		goto oL
	case 1:
	default:
		goto e
	}
	Wd = *(*int64)(unsafe.Add(a, uint32(kz)))
	if Wd != 8751164131487409524 {
		goto e
	}
	aa = 8576630
	goto j
oL:
	Pk = *(*int32)(unsafe.Add(a, uint32(kz)))
	Pl = *(*int32)(unsafe.Add(a, uint32(kz+3)))
	if Pk^1835627120|(Pl^2037539181) != 0 {
		goto e
	}
	aa = 8578260
	goto j
oF:
	Pn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if Pn != 8 {
		goto e
	}
	Po = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	We = *(*int64)(unsafe.Add(a, uint32(Po)))
	if We != 7809639168886205801 {
		goto e
	}
	aa = 8478183
	goto j
oM:
	Py = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Py != 31348 {
		goto e
	}
	Ip = *(*int64)(unsafe.Add(a, uint32(ah)))
	e5 = base.I32_wrap_i64(Ip)
	if e5 != 0 {
		goto oN
	}
	PC = 25926928
	PD = *(*int32)(unsafe.Add(a, _consts[61]))
	xo = PD
	xp = PC
oO:
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(xo+e5))))
	if PE != 0 {
		kJ = 0
		goto cq
	}
	PF = *(*int32)(unsafe.Add(a, uint32(xp-538896)))
	xq = PF
oP:
	kJ = xq
cq:
	aa = kJ
	goto j
oG:
	Pq = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if Pq != 25715 {
		goto oM
	}
	goto oH
oI:
	w3 = base.I32_wrap_i64(int64(uint64(Io) >> 32))
	e1 = w1
	kA = 147
oQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(uint32(kA) >> 1)
	w4 = e2<<2 + e1
	Pr = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[60])))
	kB = w3
	w5 = e0
	kC = Pr
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	if w6 != w7 {
		goto oS
	}
	kD = 1
	w8 = w5 - kD
	if w8 != 0 {
		kB = kB + kD
		w5 = w8
		kC = kC + kD
		goto oR
	}
	cb = e1
	e3 = e2
cr:
	if e3 != 0 {
		e1 = cb
		kA = e3
		goto oQ
	}
	if cb == 588 {
		kE = 0
		goto cp
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[60])))
	xa = 0
	e4 = xa
oT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(w9+e4))))
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(e4+w3))))
	if Ps != Pt {
		xe = xa
		goto oK
	}
	xb = e4 + 1
	if e0 != xb {
		e4 = xb
		goto oT
	}
	xc = w9
	xd = cb + 25926336
	goto oJ
oS:
	if uint32(w7) <= uint32(w6) {
		cb = e1
		e3 = e2
		goto cr
	}
	cb = w4 + 4
	e3 = kA + (e2 ^ -1)
	goto cr
oN:
	xf = base.I32_wrap_i64(int64(uint64(Ip) >> 32))
	e6 = w1
	kF = 50
oU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(uint32(kF) >> 1)
	xg = e7<<2 + e6
	Pz = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[61])))
	kG = xf
	xh = e5
	kH = Pz
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	if xi != xj {
		goto oW
	}
	kI = 1
	xk = xh - kI
	if xk != 0 {
		kG = kG + kI
		xh = xk
		kH = kH + kI
		goto oV
	}
	cc = e6
	e8 = e7
cs:
	if e8 != 0 {
		e6 = cc
		kF = e8
		goto oU
	}
	if cc == 200 {
		kJ = 0
		goto cq
	}
	xl = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[61])))
	xm = 0
	e9 = xm
oX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(xl+e9))))
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(e9+xf))))
	if PA != PB {
		xq = xm
		goto oP
	}
	xn = e9 + 1
	if e5 != xn {
		e9 = xn
		goto oX
	}
	xo = xl
	xp = cc + 25926928
	goto oO
oW:
	if uint32(xj) <= uint32(xi) {
		cc = e6
		e8 = e7
		goto cs
	}
	cc = xg + 4
	e8 = kF + (e7 ^ -1)
	goto cs
h2:
	m.StepsLeft = b - 1
	PG = Fn1018(m, aa)
	a = m.M
	b = m.StepsLeft
	at = aa
	fa = PG
	goto h3
h4:
	fb = 0
	PH = m.G0
	t = PH - 48
	m.G0 = t
	if at == fb {
		bg = fb
		goto ak
	}
	PI = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if PI == 0 {
		bg = fb
		goto ak
	}
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if PJ == 0 {
		bg = fb
		goto ak
	}
	xr = 8465092
	m.StepsLeft = b - 1
	PK = Fn1018(m, xr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kK = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = PK
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = xr
	Iq = base.I64_extend_i32_u(at) | base.I64_extend_i32_u(kK)<<32
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = Iq
	Wf = *(*int64)(unsafe.Add(a, uint32(t)+28))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = Wf
	*(*int64)(unsafe.Add(a, uint32(t))) = Iq
	c5 = t + 36
	m.StepsLeft = b - 1
	PL = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if PL == 0 {
		goto f
	}
	PM = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	kL = Fn8593(m, PM, t+8)
	a = m.M
	b = m.StepsLeft
	if kL == 0 {
		goto f
	}
	PN = *(*int32)(unsafe.Add(a, uint32(kL)+16))
	m.StepsLeft = b - 1
	xs = Fn8593(m, PN, t)
	a = m.M
	b = m.StepsLeft
	if xs != 0 {
		goto oY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(kL)+20))
	if fc == 0 {
		goto f
	}
	if fc&1 != 0 {
		goto oZ
	}
o0:
	if fc&2 == 0 {
		goto al
	}
	xt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if xt == 0 {
		goto al
	}
	PR = *(*int32)(unsafe.Add(a, uint32(t)))
	kM = PR
	kN = 0
	xu = xt
o1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	if xv != 45 {
		goto o2
	}
	if 5 < uint32(kN-3) {
		goto al
	}
	kO = 0
o3:
	xx = 1
	xy = xu - xx
	if xy != 0 {
		kM = kM + xx
		kN = kO
		xu = xy
		goto o1
	}
	if uint32(kO-3) < 6 {
		goto ct
	}
al:
	if fc&4 == 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if c6 == 0 {
		goto f
	}
	kP = *(*int32)(unsafe.Add(a, uint32(t)))
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	if base.B2i32(c6 == 1)|base.B2i32(uint32((PS&223-91)&255) < 230) != 0 {
		goto f
	}
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+1)))
	if uint32((PT&223-91)&255) < 230 {
		goto f
	}
	xz = 2
	if c6 == xz {
		goto f
	}
	kQ = xz
o4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(kQ+kP))))
	if PU&223 != 90 {
		goto f
	}
	xA = kQ + 1
	if c6 != xA {
		kQ = xA
		goto o4
	}
	if c6 != 6 {
		goto f
	}
ct:
	Wh = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = Wh
o5:
	PV = 1
	*(*uint8)(unsafe.Add(a, uint32(c5)+8)) = uint8(PV)
o6:
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+44)))
	if xC|base.B2i32(kK == 0) != 0 {
		goto R
	}
	xD = kK + at
	fd = 0
	c7 = at
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	switch fe - 45 {
	case 0, 2:
		goto cv
	case 1:
		goto o7
	default:
	}
	if fe == 95 {
		goto cv
	}
o7:
	xE = 255
	if base.B2i32(10 <= uint32((fe-48)&xE))&base.B2i32(26 <= uint32((fe&223-65)&xE)) != 0 {
		goto R
	}
	xF = 1
	xG = fd + xF
	xH = c7 + xF
	if xH != xD {
		fd = xG
		c7 = xH
		goto cu
	}
	if xG == 0 {
		goto R
	}
	bg = at
ak:
	m.G0 = t + 48
	if bg != 0 {
		goto o8
	}
	goto h5
f:
	xB = 0
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(xB)
	*(*uint8)(unsafe.Add(a, uint32(c5)+8)) = uint8(xB)
	goto o6
oY:
	Wg = *(*int64)(unsafe.Add(a, uint32(xs)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = Wg
	goto o5
oZ:
	PO = *(*int32)(unsafe.Add(a, uint32(t)))
	PP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	PQ = Fn8651(m, PO, PP)
	a = m.M
	b = m.StepsLeft
	if PQ != 0 {
		goto ct
	}
	goto o0
o2:
	xw = base.B2i32(uint32((xv&223-65)&255) < 26)
	if xw == 0 {
		goto al
	}
	kO = kN + xw
	goto o3
R:
	PW = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if xC != 0 {
		goto o9
	}
	xJ = 0
pa:
	bg = xJ
	goto ak
cv:
	if fd == 0 {
		goto R
	}
	xI = c7 + 1
	if xI != xD {
		fd = 0
		c7 = xI
		goto cu
	}
	goto R
o9:
	xJ = PW
	goto pa
o8:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = kR
	PX = *(*int32)(unsafe.Add(a, uint32(n)+28))
	PY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	PZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	c8 = Fn8466(m, PX, bg, PY, PZ, i+108)
	a = m.M
	b = m.StepsLeft
	xK = *(*int32)(unsafe.Add(a, uint32(i)+108))
	xL = xK - 1
	if xL == kR {
		fi = kR
		goto aM
	}
	if xL != 14 {
		kY = xK
		goto cw
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(c8) <= uint32(P0) {
		goto cx
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	xM = c8 - P1
	if xM != 1 {
		goto pb
	}
	ff = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ff == c+192 {
		goto pc
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fg == 0 {
		goto pd
	}
	if 536870911 < uint32(fg) {
		goto aN
	}
	fh = 1
	xS = fg << 2
	bh = fg<<(uint(fh)%32) | base.B2i32(uint32(fh) < uint32(fh<<(uint(0-base.I32_clz(xS-fh))%32)-xS))
	bi = ff
aO:
	if c+192 == bi {
		goto pe
	}
	xZ = 1
	x0 = bh << (uint(xZ) % 32)
	m.StepsLeft = b - 1
	x1 = Fn1064(m, bi, x0)
	a = m.M
	b = m.StepsLeft
	if x1 != 0 {
		x4 = x1
		goto cy
	}
	kX = *(*int32)(unsafe.Add(a, uint32(k)))
	if kX&1 == 0 {
		goto pf
	}
	x2 = kX & -2
	P9 = *(*int32)(unsafe.Add(a, uint32(x2)+112))
	m.StepsLeft = b - 1
	x3 = Fn5610(m, P9, 2, x0, bi, x2)
	a = m.M
	b = m.StepsLeft
	if x3 != 0 {
		x4 = x3
		goto cy
	}
	bj = 0
z:
	if bj != 0 {
		goto cx
	}
	aB = 5
	goto r
pg:
	if kY == 7 {
		goto ph
	}
	x7 = 3
pi:
	aB = x7
	goto r
aM:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fi
	x8 = base.B2i32(fi == 0)
	goto h6
cw:
	if 0 < kY {
		goto pg
	}
	fi = c8
	goto aM
cx:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	Qa = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Qb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Qc = Fn8466(m, Qa, bg, Qb, c8, i+108)
	a = m.M
	b = m.StepsLeft
	x6 = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if x6 != 1 {
		kY = x6
		goto cw
	}
	fi = c8
	goto aM
aN:
	kT = *(*int32)(unsafe.Add(a, uint32(k)))
	if kT&1 != 0 {
		goto pj
	}
	P3 = 1
	*(*uint8)(unsafe.Add(a, uint32(kT)+74)) = uint8(P3)
	bj = 0
	goto z
pb:
	xN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	kS = xN + xM
	if base.B2i32(uint32(kS) < uint32(xN))|base.B2i32(536870911 < uint32(kS)) != 0 {
		goto aN
	}
	xO = 0
	xP = 1
	xQ = (xO - base.I32_clz(kS<<(uint(xP)%32)-xP)) & 31
	if xQ == xO {
		goto aN
	}
	xR = 1
	P2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = int32(uint32(xR<<(uint(xQ)%32)) >> (uint(xR) % 32))
	bi = P2
	goto aO
pc:
	bh = 64
	bi = ff
	goto aO
pd:
	bh = 1
	bi = ff
	goto aO
pj:
	m.StepsLeft = b - 1
	Fn6732(m, kT&-2)
	a = m.M
	b = m.StepsLeft
	bj = 0
	goto z
cz:
	bj = x5
	goto z
pe:
	xT = bh << 1
	m.StepsLeft = b - 1
	xU = Fn1061(m, xT)
	a = m.M
	b = m.StepsLeft
	if xU == 0 {
		goto pk
	}
	xX = bi
	kW = xU
pl:
	P7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	xY = P7 << 1
	if xY != 0 {
		goto pm
	}
pn:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = kW
	bj = 1
	goto z
pk:
	kU = *(*int32)(unsafe.Add(a, uint32(k)))
	if kU&1 == 0 {
		goto po
	}
	xV = kU & -2
	P5 = *(*int32)(unsafe.Add(a, uint32(xV)+112))
	kV = 0
	m.StepsLeft = b - 1
	xW = Fn5610(m, P5, kV, xT, kV, xV)
	a = m.M
	b = m.StepsLeft
	if xW == kV {
		x5 = 0
		goto cz
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xX = P6
	kW = xW
	goto pl
po:
	P4 = 1
	*(*uint8)(unsafe.Add(a, uint32(kU)+73)) = uint8(P4)
	bj = 0
	goto z
pm:
	base.MemoryCopy(m, kW, xX, xY)
	goto pn
cy:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x4
	x5 = xZ
	goto cz
pf:
	P8 = 1
	*(*uint8)(unsafe.Add(a, uint32(kX)+73)) = uint8(P8)
	bj = 0
	goto z
ph:
	x7 = 5
	goto pi
h7:
	if kZ != 1 {
		goto pp
	}
	fk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fk == c+192 {
		goto pq
	}
	fl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl == 0 {
		goto pr
	}
	if 536870911 < uint32(fl) {
		goto aP
	}
	fm = 1
	yf = fl << 2
	bk = fl<<(uint(fm)%32) | base.B2i32(uint32(fm) < uint32(fm<<(uint(0-base.I32_clz(yf-fm))%32)-yf))
	bl = fk
aQ:
	if c+192 == bl {
		goto ps
	}
	ym = 1
	yn = bk << (uint(ym) % 32)
	m.StepsLeft = b - 1
	yo = Fn1064(m, bl, yn)
	a = m.M
	b = m.StepsLeft
	if yo != 0 {
		yr = yo
		goto cA
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if k5&1 == 0 {
		goto pt
	}
	yp = k5 & -2
	Qk = *(*int32)(unsafe.Add(a, uint32(yp)+112))
	m.StepsLeft = b - 1
	yq = Fn5610(m, Qk, 2, yn, bl, yp)
	a = m.M
	b = m.StepsLeft
	if yq != 0 {
		yr = yq
		goto cA
	}
	bm = 0
A:
	if bm == 0 {
		goto pu
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(k)+12))
	yt = Ql
	goto h8
aP:
	k1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if k1&1 != 0 {
		goto pv
	}
	Qe = 1
	*(*uint8)(unsafe.Add(a, uint32(k1)+74)) = uint8(Qe)
	bm = 0
	goto A
pp:
	ya = *(*int32)(unsafe.Add(a, uint32(k)+8))
	k0 = ya + kZ
	if base.B2i32(uint32(k0) < uint32(ya))|base.B2i32(536870911 < uint32(k0)) != 0 {
		goto aP
	}
	yb = 0
	yc = 1
	yd = (yb - base.I32_clz(k0<<(uint(yc)%32)-yc)) & 31
	if yd == yb {
		goto aP
	}
	ye = 1
	Qd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = int32(uint32(ye<<(uint(yd)%32)) >> (uint(ye) % 32))
	bl = Qd
	goto aQ
pq:
	bk = 64
	bl = fk
	goto aQ
pr:
	bk = 1
	bl = fk
	goto aQ
pv:
	m.StepsLeft = b - 1
	Fn6732(m, k1&-2)
	a = m.M
	b = m.StepsLeft
	bm = 0
	goto A
cB:
	bm = ys
	goto A
ps:
	yg = bk << 1
	m.StepsLeft = b - 1
	yh = Fn1061(m, yg)
	a = m.M
	b = m.StepsLeft
	if yh == 0 {
		goto pw
	}
	yk = bl
	k4 = yh
px:
	Qi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	yl = Qi << 1
	if yl != 0 {
		goto py
	}
pz:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k4
	bm = 1
	goto A
pw:
	k2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if k2&1 == 0 {
		goto pA
	}
	yi = k2 & -2
	Qg = *(*int32)(unsafe.Add(a, uint32(yi)+112))
	k3 = 0
	m.StepsLeft = b - 1
	yj = Fn5610(m, Qg, k3, yg, k3, yi)
	a = m.M
	b = m.StepsLeft
	if yj == k3 {
		ys = 0
		goto cB
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	yk = Qh
	k4 = yj
	goto px
pA:
	Qf = 1
	*(*uint8)(unsafe.Add(a, uint32(k2)+73)) = uint8(Qf)
	bm = 0
	goto A
py:
	base.MemoryCopy(m, k4, yk, yl)
	goto pz
cA:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = yr
	ys = ym
	goto cB
pt:
	Qj = 1
	*(*uint8)(unsafe.Add(a, uint32(k5)+73)) = uint8(Qj)
	bm = 0
	goto A
pu:
	aB = 5
	goto r
h9:
	yv = yu
	goto ia
bn:
	QE = m.G0
	y3 = 16
	ai = QE - y3
	m.G0 = ai
	lj = *(*int32)(unsafe.Add(a, uint32(au)))
	y4 = *(*int32)(unsafe.Add(a, uint32(lj)))
	if y4&y3 == 0 {
		goto pB
	}
	ce = lj
	ll = y4
pC:
	y6 = ce + 8
	y7 = ll & 64
	if ll&1024 != 0 {
		goto pD
	}
	QI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if y7 != 0 {
		goto pE
	}
	ln = QI
pF:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ln
	QJ = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ln + QJ<<1
	y9 = ai + 12
	m.StepsLeft = b - 1
	Fn6418(m, y9, l0, ai+4)
	a = m.M
	b = m.StepsLeft
	za = y9
pG:
	QK = *(*int32)(unsafe.Add(a, uint32(za)))
	lo = QK
pH:
	m.G0 = ai + 16
	zb = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = lo
	if zb != 0 {
		goto pI
	}
	lp = lo
pJ:
	if lp == 0 {
		cr = o
		goto p
	}
	lq = lp
	goto hc
gX:
	da = c9 + 8
	goto gY
gZ:
	yC = 1
	if da != 0 {
		goto pK
	}
	fn = yC
pL:
	if uint32(R) <= 15 {
		goto pM
	}
	m.StepsLeft = b - 1
	Qt = Fn328(m, fn, R)
	a = m.M
	b = m.StepsLeft
	db = Qt
	goto ad
pK:
	fn = da
	goto pL
pM:
	if R == 0 {
		yZ = yC
		goto g3
	}
	yD = R & 3
	fo = 0
	if 4 <= uint32(R) {
		goto pN
	}
	yF = fo
	yG = fo
pO:
	yH = yF
	k9 = fn + yG
	yI = yD
pP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(k9))))
	yJ = Qs | yH
	yK = 1
	yL = yI - yK
	if yL != 0 {
		yH = yJ
		k9 = k9 + yK
		yI = yL
		goto pP
	}
	yM = yJ
pQ:
	db = base.B2i32(0 <= base.I32_extend8_s(yM))
	goto ad
pN:
	yE = fo
	k6 = fo
pR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = fn + k6
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(fp+3))))
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(fp+2))))
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+1))))
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	k7 = Qo | (Qp | (Qq | (Qr | yE)))
	k8 = k6 + 4
	if R&12 != k8 {
		yE = k7
		k6 = k8
		goto pR
	}
	if yD == 0 {
		yM = k7
		goto pQ
	}
	yF = k7
	yG = k8
	goto pO
g0:
	fq = da
	goto g1
g2:
	if R == 0 {
		goto pS
	}
	yN = R & 3
	yO = 0
	if 4 <= uint32(R) {
		goto pT
	}
	yS = yO
	yT = yA
pU:
	lc = fq + yS<<1
	yU = yT
	yV = yN
pV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qy = int32(*(*uint16)(unsafe.Add(a, uint32(lc))))
	yW = Qy | yU
	yX = yV - 1
	if yX != 0 {
		lc = lc + 2
		yU = yW
		yV = yX
		goto pV
	}
	yY = yW
pW:
	db = base.B2i32(uint32(yY&65535) < 128)
	goto ad
pS:
	db = 1
	goto ad
pT:
	cd = fq
	yP = yO
	yQ = yA
pX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qu = int32(*(*uint16)(unsafe.Add(a, uint32(cd+6))))
	yR = 4
	Qv = int32(*(*uint16)(unsafe.Add(a, uint32(cd+yR))))
	Qw = int32(*(*uint16)(unsafe.Add(a, uint32(cd+2))))
	Qx = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	la = Qu | (Qv | (Qw | (Qx | yQ)))
	lb = yP + yR
	if R&12 != lb {
		cd = cd + 8
		yP = lb
		yQ = la
		goto pX
	}
	if yN == 0 {
		yY = la
		goto pW
	}
	yS = lb
	yT = la
	goto pU
g4:
	y0 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if y0 == 0 {
		goto ae
	}
	QA = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if le&64 != 0 {
		goto pY
	}
	y1 = QA
pZ:
	base.MemoryCopy(m, ld, y1, y0)
	goto ae
pY:
	y1 = bo + 8
	goto pZ
g5:
	lf = bo + 8
	goto g6
g7:
	fr = lf
	goto g8
g9:
	lg = ld
	goto ha
hb:
	if dc == 0 {
		goto ae
	}
	lh = lg
	li = fr
p0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(QC)
	y2 = li + 2
	if uint32(y2) < uint32(fr+dc<<1) {
		lh = lh + 1
		li = y2
		goto p0
	}
	goto ae
pB:
	y5 = 0
	m.StepsLeft = b - 1
	lk = Fn5955(m, lj, l0)
	a = m.M
	b = m.StepsLeft
	if lk == y5 {
		lo = y5
		goto pH
	}
	QF = *(*int32)(unsafe.Add(a, uint32(lk)))
	ce = lk
	ll = QF
	goto pC
pD:
	QG = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if y7 != 0 {
		goto p1
	}
	lm = QG
p2:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = lm
	QH = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = lm + QH
	y8 = ai + 12
	m.StepsLeft = b - 1
	Fn6424(m, y8, l0, ai+4)
	a = m.M
	b = m.StepsLeft
	za = y8
	goto pG
p1:
	lm = y6
	goto p2
pE:
	ln = y6
	goto pF
pI:
	m.StepsLeft = b - 1
	Fn1062(m, zb)
	a = m.M
	b = m.StepsLeft
	QL = *(*int32)(unsafe.Add(a, uint32(c)+340))
	lp = QL
	goto pJ
hd:
	zc = lq
	goto he
hf:
	zg = int32(uint32(base.I32_extend16_s(lu<<(uint(ze)%32)+-8192)) >> (uint(ze) % 32))
	goto hg
hh:
	zj = int32(uint32(base.I32_extend16_s(lt<<(uint(zh)%32)+-8192)) >> (uint(zh) % 32))
	goto hi
hj:
	zm = int32(uint32(base.I32_extend16_s(ls<<(uint(zk)%32)+-8192)) >> (uint(zk) % 32))
	goto hk
hl:
	QQ = *(*int32)(unsafe.Add(a, uint32(zo<<2)+uint32(_consts[64])))
	zp = QQ
	goto hm
hn:
	ft = zr
	goto ho
hq:
	zu = ft
	goto hr
bp:
	aD = 0
	goto l
af:
	QY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(QY) < uint32(aC) {
		goto p3
	}
	if aC == 0 {
		goto cC
	}
p4:
	if dd != 0 {
		goto p5
	}
	lH = 2
p6:
	zR = 3
	zS = aC & zR
	zT = 0
	if uint32(zR) <= uint32(aC-1) {
		goto p7
	}
	zX = zT
p8:
	zY = zS
	fz = zX << 1
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Rh = int32(*(*uint16)(unsafe.Add(a, uint32(lH+fz))))
	*(*uint16)(unsafe.Add(a, uint32(Rg+fz))) = uint16(Rh)
	zZ = zY - 1
	if zZ != 0 {
		zY = zZ
		fz = fz + 2
		goto p9
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aC
	goto bp
p3:
	QZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	zx = aC - QZ
	if zx != 1 {
		goto qa
	}
	fv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fv == c+192 {
		goto qb
	}
	fw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fw == 0 {
		goto qc
	}
	if 536870911 < uint32(fw) {
		goto aR
	}
	fx = 1
	zD = fw << 2
	bp = fw<<(uint(fx)%32) | base.B2i32(uint32(fx) < uint32(fx<<(uint(0-base.I32_clz(zD-fx))%32)-zD))
	bq = fv
aS:
	if c+192 == bq {
		goto qd
	}
	zK = 1
	zL = bp << (uint(zK) % 32)
	m.StepsLeft = b - 1
	zM = Fn1064(m, bq, zL)
	a = m.M
	b = m.StepsLeft
	if zM != 0 {
		zP = zM
		goto cD
	}
	lG = *(*int32)(unsafe.Add(a, uint32(p)))
	if lG&1 == 0 {
		goto qe
	}
	zN = lG & -2
	Q7 = *(*int32)(unsafe.Add(a, uint32(zN)+112))
	m.StepsLeft = b - 1
	zO = Fn5610(m, Q7, 2, zL, bq, zN)
	a = m.M
	b = m.StepsLeft
	if zO != 0 {
		zP = zO
		goto cD
	}
	br = 0
B:
	if br != 0 {
		goto p4
	}
	aD = 5
	goto l
aR:
	lC = *(*int32)(unsafe.Add(a, uint32(p)))
	if lC&1 != 0 {
		goto qf
	}
	Q1 = 1
	*(*uint8)(unsafe.Add(a, uint32(lC)+74)) = uint8(Q1)
	br = 0
	goto B
qa:
	zy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	lB = zy + zx
	if base.B2i32(uint32(lB) < uint32(zy))|base.B2i32(536870911 < uint32(lB)) != 0 {
		goto aR
	}
	zz = 0
	zA = 1
	zB = (zz - base.I32_clz(lB<<(uint(zA)%32)-zA)) & 31
	if zB == zz {
		goto aR
	}
	zC = 1
	Q0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = int32(uint32(zC<<(uint(zB)%32)) >> (uint(zC) % 32))
	bq = Q0
	goto aS
qb:
	bp = 64
	bq = fv
	goto aS
qc:
	bp = 1
	bq = fv
	goto aS
qf:
	m.StepsLeft = b - 1
	Fn6732(m, lC&-2)
	a = m.M
	b = m.StepsLeft
	br = 0
	goto B
cE:
	br = zQ
	goto B
qd:
	zE = bp << 1
	m.StepsLeft = b - 1
	zF = Fn1061(m, zE)
	a = m.M
	b = m.StepsLeft
	if zF == 0 {
		goto qg
	}
	zI = bq
	lF = zF
qh:
	Q5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	zJ = Q5 << 1
	if zJ != 0 {
		goto qi
	}
qj:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = lF
	br = 1
	goto B
qg:
	lD = *(*int32)(unsafe.Add(a, uint32(p)))
	if lD&1 == 0 {
		goto qk
	}
	zG = lD & -2
	Q3 = *(*int32)(unsafe.Add(a, uint32(zG)+112))
	lE = 0
	m.StepsLeft = b - 1
	zH = Fn5610(m, Q3, lE, zE, lE, zG)
	a = m.M
	b = m.StepsLeft
	if zH == lE {
		zQ = 0
		goto cE
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	zI = Q4
	lF = zH
	goto qh
qk:
	Q2 = 1
	*(*uint8)(unsafe.Add(a, uint32(lD)+73)) = uint8(Q2)
	br = 0
	goto B
qi:
	base.MemoryCopy(m, lF, zI, zJ)
	goto qj
cD:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = zP
	zQ = zK
	goto cE
qe:
	Q6 = 1
	*(*uint8)(unsafe.Add(a, uint32(lG)+73)) = uint8(Q6)
	br = 0
	goto B
p5:
	lH = dd
	goto p6
p7:
	zU = zT
	bs = 0
ql:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fy = lH + bs
	Q9 = int32(*(*uint16)(unsafe.Add(a, uint32(fy))))
	*(*uint16)(unsafe.Add(a, uint32(Q8+bs))) = uint16(Q9)
	Ra = *(*int32)(unsafe.Add(a, uint32(p)+4))
	zV = 2
	Rb = int32(*(*uint16)(unsafe.Add(a, uint32(fy+zV))))
	*(*uint16)(unsafe.Add(a, uint32(Ra+bs+zV))) = uint16(Rb)
	Rc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lI = 4
	Rd = int32(*(*uint16)(unsafe.Add(a, uint32(fy+lI))))
	*(*uint16)(unsafe.Add(a, uint32(Rc+bs+lI))) = uint16(Rd)
	Re = *(*int32)(unsafe.Add(a, uint32(p)+4))
	zW = 6
	Rf = int32(*(*uint16)(unsafe.Add(a, uint32(fy+zW))))
	*(*uint16)(unsafe.Add(a, uint32(Re+bs+zW))) = uint16(Rf)
	lJ = zU + lI
	if aC&-4 != lJ {
		zU = lJ
		bs = bs + 8
		goto ql
	}
	if zS == 0 {
		goto cC
	}
	zX = lJ
	goto p8
hs:
	m.StepsLeft = b - 1
	Fn1062(m, z0)
	a = m.M
	b = m.StepsLeft
	goto ht
bl:
	Rz = m.G0
	Av = 16
	aj = Rz - Av
	m.G0 = aj
	lX = *(*int32)(unsafe.Add(a, uint32(au)))
	Aw = *(*int32)(unsafe.Add(a, uint32(lX)))
	if Aw&Av == 0 {
		goto qm
	}
	cg = lX
	lZ = Aw
qn:
	Ay = cg + 8
	Az = lZ & 64
	if lZ&1024 != 0 {
		goto qo
	}
	RD = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if Az != 0 {
		goto qp
	}
	l3 = RD
qq:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = l3
	RE = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l3 + RE<<1
	AB = aj + 12
	m.StepsLeft = b - 1
	Fn6418(m, AB, l0, aj+4)
	a = m.M
	b = m.StepsLeft
	AC = AB
qr:
	RF = *(*int32)(unsafe.Add(a, uint32(AC)))
	l4 = RF
qs:
	m.G0 = aj + 16
	AD = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = l4
	if AD != 0 {
		goto qt
	}
	l5 = l4
qu:
	if l5 == 0 {
		cr = o
		goto p
	}
	l6 = l5
	goto gx
gh:
	df = de + 8
	goto gi
gj:
	z4 = 1
	if df != 0 {
		goto qv
	}
	fA = z4
qw:
	if uint32(S) <= 15 {
		goto qx
	}
	m.StepsLeft = b - 1
	Ro = Fn328(m, fA, S)
	a = m.M
	b = m.StepsLeft
	dg = Ro
	goto aa
qv:
	fA = df
	goto qw
qx:
	if S == 0 {
		Ar = z4
		goto gn
	}
	z5 = S & 3
	fB = 0
	if 4 <= uint32(S) {
		goto qy
	}
	z7 = fB
	z8 = fB
qz:
	z9 = z7
	lN = fA + z8
	Aa = z5
qA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	Ab = Rn | z9
	Ac = 1
	Ad = Aa - Ac
	if Ad != 0 {
		z9 = Ab
		lN = lN + Ac
		Aa = Ad
		goto qA
	}
	Ae = Ab
qB:
	dg = base.B2i32(0 <= base.I32_extend8_s(Ae))
	goto aa
qy:
	z6 = fB
	lK = fB
qC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = fA + lK
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(fC+3))))
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(fC+2))))
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(fC+1))))
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	lL = Rj | (Rk | (Rl | (Rm | z6)))
	lM = lK + 4
	if S&12 != lM {
		z6 = lL
		lK = lM
		goto qC
	}
	if z5 == 0 {
		Ae = lL
		goto qB
	}
	z7 = lL
	z8 = lM
	goto qz
gk:
	fD = df
	goto gl
gm:
	if S == 0 {
		goto qD
	}
	Af = S & 3
	Ag = 0
	if 4 <= uint32(S) {
		goto qE
	}
	Ak = Ag
	Al = z2
qF:
	lQ = fD + Ak<<1
	Am = Al
	An = Af
qG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rt = int32(*(*uint16)(unsafe.Add(a, uint32(lQ))))
	Ao = Rt | Am
	Ap = An - 1
	if Ap != 0 {
		lQ = lQ + 2
		Am = Ao
		An = Ap
		goto qG
	}
	Aq = Ao
qH:
	dg = base.B2i32(uint32(Aq&65535) < 128)
	goto aa
qD:
	dg = 1
	goto aa
qE:
	cf = fD
	Ah = Ag
	Ai = z2
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rp = int32(*(*uint16)(unsafe.Add(a, uint32(cf+6))))
	Aj = 4
	Rq = int32(*(*uint16)(unsafe.Add(a, uint32(cf+Aj))))
	Rr = int32(*(*uint16)(unsafe.Add(a, uint32(cf+2))))
	Rs = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	lO = Rp | (Rq | (Rr | (Rs | Ai)))
	lP = Ah + Aj
	if S&12 != lP {
		cf = cf + 8
		Ah = lP
		Ai = lO
		goto qI
	}
	if Af == 0 {
		Aq = lO
		goto qH
	}
	Ak = lP
	Al = lO
	goto qF
gp:
	As = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if As == 0 {
		goto ab
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if lS&64 != 0 {
		goto qJ
	}
	At = Rv
qK:
	base.MemoryCopy(m, lR, At, As)
	goto ab
qJ:
	At = bt + 8
	goto qK
gq:
	lT = bt + 8
	goto gr
gs:
	fE = lT
	goto gt
gu:
	lU = lR
	goto gv
gw:
	if dh == 0 {
		goto ab
	}
	lV = lU
	lW = fE
qL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	*(*uint8)(unsafe.Add(a, uint32(lV))) = uint8(Rx)
	Au = lW + 2
	if uint32(Au) < uint32(fE+dh<<1) {
		lV = lV + 1
		lW = Au
		goto qL
	}
	goto ab
qm:
	Ax = 0
	m.StepsLeft = b - 1
	lY = Fn5955(m, lX, l0)
	a = m.M
	b = m.StepsLeft
	if lY == Ax {
		l4 = Ax
		goto qs
	}
	RA = *(*int32)(unsafe.Add(a, uint32(lY)))
	cg = lY
	lZ = RA
	goto qn
qo:
	RB = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if Az != 0 {
		goto qM
	}
	l2 = RB
qN:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = l2
	RC = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l2 + RC
	AA = aj + 12
	m.StepsLeft = b - 1
	Fn6424(m, AA, l0, aj+4)
	a = m.M
	b = m.StepsLeft
	AC = AA
	goto qr
qM:
	l2 = Ay
	goto qN
qp:
	l3 = Ay
	goto qq
qt:
	m.StepsLeft = b - 1
	Fn1062(m, AD)
	a = m.M
	b = m.StepsLeft
	RG = *(*int32)(unsafe.Add(a, uint32(c)+340))
	l5 = RG
	goto qu
gy:
	AE = l6
	goto gz
gA:
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if AK == 2 {
		goto qO
	}
	AL = 3
qP:
	if AK != 0 {
		goto qQ
	}
	AM = 9
qR:
	fU = AM
	goto bm
qO:
	AL = 5
	goto qP
qQ:
	AM = AL
	goto qR
gB:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dk
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	BR = base.B2i32(BQ == dk)
	if BR|BR == dk {
		goto qS
	}
qT:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	Sw = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Sx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	ci = Fn8464(m, Sw, d+4, Sx, Sy, d+140)
	a = m.M
	b = m.StepsLeft
	BS = *(*int32)(unsafe.Add(a, uint32(d)+140))
	BT = BS - 1
	if BT != 0 {
		goto qU
	}
	mL = dk
qV:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mL
	dl = mL
	goto ac
gC:
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	if AN != 0 {
		goto qW
	}
	AO = 0
qX:
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+70)))
	if AP != 0 {
		goto qY
	}
	AQ = 0
qZ:
	fF = 0
	AR = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if AR == fF {
		mb = fF
		goto cF
	}
	AS = *(*int32)(unsafe.Add(a, uint32(d)+76))
	l8 = 9
	AT = AR*l8 - l8
	RT = base.I32_div_u_s(AT, l8)
	AU = RT + 1
	AV = AU & 7
	if 63 <= uint32(AT) {
		goto q0
	}
	A1 = AS
	A2 = fF
q1:
	ma = A1
	A3 = AV * 9
	A4 = A2
q2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	A5 = A4 + R2 + 1
	A6 = 9
	A7 = A3 - A6
	if A7 != 0 {
		ma = ma + A6
		A3 = A7
		A4 = A5
		goto q2
	}
	mb = A5
cF:
	A8 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if A8 != 0 {
		goto q3
	}
	Be = F
q4:
	Bf = mb + (RS + AO + AQ) + Be
	Bg = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if Bg != 0 {
		goto q5
	}
	md = Bf
q6:
	if 33 <= uint32(md) {
		goto q7
	}
	Bh = l7
q8:
	m.StepsLeft = b - 1
	me = Fn2205(m, d+56, Bh)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(me) <= uint32(fG) {
		goto q9
	}
	mf = me - fG
	R9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(R9-fG) < uint32(mf) {
		goto ra
	}
	Bj = fG
rb:
	mg = mf + Bj
rc:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = mg
	mh = mg
rd:
	Sb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Sb == mh {
		goto re
	}
	Bk = mh
rf:
	mi = 0
	Se = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(Se+Bk))) = uint8(mi)
	Sf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Bl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Sf + Bl
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = mi
	Sg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Bm != 0 {
		goto rg
	}
	fH = Bl
rh:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	Bn = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if base.B2i32(mj == 0)|base.B2i32(mj != Bn) != 0 {
		mn = mj
		mo = Bn
		goto cG
	}
	mk = fH + 1
	ml = 8522473
ri:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	if fI == 0 {
		mn = fI
		mo = mm
		goto cG
	}
	Bo = 1
	if fI == mm {
		mk = mk + Bo
		ml = ml + Bo
		goto ri
	}
	mn = fI
	mo = mm
cG:
	if mn-mo != 0 {
		goto rj
	}
	Bp = 8637602
rk:
	Sh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Si = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	ch = Fn8433(m, Sg, Bp, Sh, Si, d+4)
	a = m.M
	b = m.StepsLeft
	mp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if mp != -127 {
		goto rl
	}
	mD = mi
rm:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mD
	dl = mD
	goto ac
qW:
	AO = AN + 1
	goto qX
qY:
	AQ = AP + 1
	goto qZ
q0:
	ak = AS
	AW = AU & 1073741816
	AX = fF
rn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(ak+63))))
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(ak+54))))
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(ak+45))))
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(ak+36))))
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(ak+27))))
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+18))))
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+9))))
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	AY = 8
	l9 = RU + (RV + (RW + (RX + (RY + (RZ + (R0 + (AX + R1))))))) + AY
	AZ = ak + 72
	A0 = AW - AY
	if A0 != 0 {
		ak = AZ
		AW = A0
		AX = l9
		goto rn
	}
	if AV == 0 {
		mb = l9
		goto cF
	}
	A1 = AZ
	A2 = l9
	goto q1
q3:
	R3 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mc = R3
	A9 = A8 << 2
	Ba = F
ro:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R4 = *(*int32)(unsafe.Add(a, uint32(mc)))
	m.StepsLeft = b - 1
	R5 = Fn1018(m, R4)
	a = m.M
	b = m.StepsLeft
	Bb = R5 + Ba + 1
	Bc = 4
	Bd = A9 - Bc
	if Bd != 0 {
		mc = mc + Bc
		A9 = Bd
		Ba = Bb
		goto ro
	}
	Be = Bb
	goto q4
q5:
	m.StepsLeft = b - 1
	R6 = Fn1018(m, Bg)
	a = m.M
	b = m.StepsLeft
	md = R6 + Bf + 1
	goto q6
q7:
	m.StepsLeft = b - 1
	R7 = Fn11088(m, d+12, md, 64)
	a = m.M
	b = m.StepsLeft
	if R7 != 0 {
		R8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		Bh = R8
		goto q8
	}
	al = 5
	goto i
q9:
	mg = me
	goto rc
ra:
	m.StepsLeft = b - 1
	Sa = Fn11088(m, d+12, mf, 64)
	a = m.M
	b = m.StepsLeft
	Bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Sa == 0 {
		mh = Bi
		goto rd
	}
	Bj = Bi
	goto rb
re:
	m.StepsLeft = b - 1
	Sc = Fn11088(m, d+12, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Sc != 0 {
		Sd = *(*int32)(unsafe.Add(a, uint32(d)+16))
		Bk = Sd
		goto rf
	}
	al = 5
	goto i
rg:
	fH = Bm
	goto rh
rj:
	Bp = fH
	goto rk
rp:
	if mC == 7 {
		goto rq
	}
	BP = 3
rr:
	al = BP
	goto i
rl:
	if mp != 15 {
		mC = mp
		goto cH
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ch) <= uint32(Sj) {
		goto cI
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Bq = ch - Sk
	if Bq != 1 {
		goto rs
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fJ == c+192 {
		goto rt
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fK == 0 {
		goto ru
	}
	if 536870911 < uint32(fK) {
		goto aT
	}
	fL = 1
	Bw = fK << 2
	bu = fK<<(uint(fL)%32) | base.B2i32(uint32(fL) < uint32(fL<<(uint(0-base.I32_clz(Bw-fL))%32)-Bw))
	bv = fJ
aU:
	if c+192 == bv {
		goto rv
	}
	BD = 1
	BE = bu << (uint(BD) % 32)
	m.StepsLeft = b - 1
	BF = Fn1064(m, bv, BE)
	a = m.M
	b = m.StepsLeft
	if BF != 0 {
		BI = BF
		goto cJ
	}
	mv = *(*int32)(unsafe.Add(a, uint32(f)))
	if mv&1 == 0 {
		goto rw
	}
	BG = mv & -2
	Ss = *(*int32)(unsafe.Add(a, uint32(BG)+112))
	m.StepsLeft = b - 1
	BH = Fn5610(m, Ss, 2, BE, bv, BG)
	a = m.M
	b = m.StepsLeft
	if BH != 0 {
		BI = BH
		goto cJ
	}
	bw = 0
C:
	if bw != 0 {
		goto cI
	}
	al = 5
	goto i
cH:
	if 0 < mC {
		goto rp
	}
	mD = ch
	goto rm
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	St = *(*int32)(unsafe.Add(a, uint32(d)+12))
	BK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if BK != 0 {
		goto rx
	}
	fM = 1
ry:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	BL = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if base.B2i32(mw == 0)|base.B2i32(mw != BL) != 0 {
		mA = mw
		mB = BL
		goto cK
	}
	mx = fM + 1
	my = 8522473
rz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	if fN == 0 {
		mA = fN
		mB = mz
		goto cK
	}
	BM = 1
	if fN == mz {
		mx = mx + BM
		my = my + BM
		goto rz
	}
	mA = fN
	mB = mz
cK:
	if mA-mB != 0 {
		goto rA
	}
	BN = 8637602
rB:
	Su = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Sv = Fn8433(m, St, BN, Su, ch, d+4)
	a = m.M
	b = m.StepsLeft
	BO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if BO != -127 {
		mC = BO
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ch
	dl = ch
	goto ac
aT:
	mr = *(*int32)(unsafe.Add(a, uint32(f)))
	if mr&1 != 0 {
		goto rC
	}
	Sm = 1
	*(*uint8)(unsafe.Add(a, uint32(mr)+74)) = uint8(Sm)
	bw = 0
	goto C
rs:
	Br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mq = Br + Bq
	if base.B2i32(uint32(mq) < uint32(Br))|base.B2i32(536870911 < uint32(mq)) != 0 {
		goto aT
	}
	Bs = 0
	Bt = 1
	Bu = (Bs - base.I32_clz(mq<<(uint(Bt)%32)-Bt)) & 31
	if Bu == Bs {
		goto aT
	}
	Bv = 1
	Sl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = int32(uint32(Bv<<(uint(Bu)%32)) >> (uint(Bv) % 32))
	bv = Sl
	goto aU
rt:
	bu = 64
	bv = fJ
	goto aU
ru:
	bu = 1
	bv = fJ
	goto aU
rC:
	m.StepsLeft = b - 1
	Fn6732(m, mr&-2)
	a = m.M
	b = m.StepsLeft
	bw = 0
	goto C
cL:
	bw = BJ
	goto C
rv:
	Bx = bu << 1
	m.StepsLeft = b - 1
	By = Fn1061(m, Bx)
	a = m.M
	b = m.StepsLeft
	if By == 0 {
		goto rD
	}
	BB = bv
	mu = By
rE:
	Sq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	BC = Sq << 1
	if BC != 0 {
		goto rF
	}
rG:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mu
	bw = 1
	goto C
rD:
	ms = *(*int32)(unsafe.Add(a, uint32(f)))
	if ms&1 == 0 {
		goto rH
	}
	Bz = ms & -2
	So = *(*int32)(unsafe.Add(a, uint32(Bz)+112))
	mt = 0
	m.StepsLeft = b - 1
	BA = Fn5610(m, So, mt, Bx, mt, Bz)
	a = m.M
	b = m.StepsLeft
	if BA == mt {
		BJ = 0
		goto cL
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BB = Sp
	mu = BA
	goto rE
rH:
	Sn = 1
	*(*uint8)(unsafe.Add(a, uint32(ms)+73)) = uint8(Sn)
	bw = 0
	goto C
rF:
	base.MemoryCopy(m, mu, BB, BC)
	goto rG
cJ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = BI
	BJ = BD
	goto cL
rw:
	Sr = 1
	*(*uint8)(unsafe.Add(a, uint32(mv)+73)) = uint8(Sr)
	bw = 0
	goto C
rx:
	fM = BK
	goto ry
rA:
	BN = fM
	goto rB
rq:
	BP = 5
	goto rr
qS:
	base.MemoryCopy(m, d+4, d+66, BQ)
	goto qT
rI:
	if mK == 7 {
		goto rJ
	}
	Cf = 3
rK:
	al = Cf
	goto i
qU:
	if BT != 14 {
		mK = BS
		goto cM
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ci) <= uint32(Sz) {
		goto cN
	}
	SA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	BU = ci - SA
	if BU != 1 {
		goto rL
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fO == c+192 {
		goto rM
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fP == 0 {
		goto rN
	}
	if 536870911 < uint32(fP) {
		goto aV
	}
	fQ = 1
	B0 = fP << 2
	bx = fP<<(uint(fQ)%32) | base.B2i32(uint32(fQ) < uint32(fQ<<(uint(0-base.I32_clz(B0-fQ))%32)-B0))
	by = fO
aW:
	if c+192 == by {
		goto rO
	}
	B7 = 1
	B8 = bx << (uint(B7) % 32)
	m.StepsLeft = b - 1
	B9 = Fn1064(m, by, B8)
	a = m.M
	b = m.StepsLeft
	if B9 != 0 {
		Cc = B9
		goto cO
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if mJ&1 == 0 {
		goto rP
	}
	Ca = mJ & -2
	SI = *(*int32)(unsafe.Add(a, uint32(Ca)+112))
	m.StepsLeft = b - 1
	Cb = Fn5610(m, SI, 2, B8, by, Ca)
	a = m.M
	b = m.StepsLeft
	if Cb != 0 {
		Cc = Cb
		goto cO
	}
	bz = 0
D:
	if bz != 0 {
		goto cN
	}
	al = 5
	goto i
cM:
	if 0 < mK {
		goto rI
	}
	mL = ci
	goto qV
cN:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	SJ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	SK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	SL = Fn8464(m, SJ, d+4, SK, ci, d+140)
	a = m.M
	b = m.StepsLeft
	Ce = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if Ce != 1 {
		mK = Ce
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ci
	dl = ci
	goto ac
aV:
	mF = *(*int32)(unsafe.Add(a, uint32(f)))
	if mF&1 != 0 {
		goto rQ
	}
	SC = 1
	*(*uint8)(unsafe.Add(a, uint32(mF)+74)) = uint8(SC)
	bz = 0
	goto D
rL:
	BV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mE = BV + BU
	if base.B2i32(uint32(mE) < uint32(BV))|base.B2i32(536870911 < uint32(mE)) != 0 {
		goto aV
	}
	BW = 0
	BX = 1
	BY = (BW - base.I32_clz(mE<<(uint(BX)%32)-BX)) & 31
	if BY == BW {
		goto aV
	}
	BZ = 1
	SB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = int32(uint32(BZ<<(uint(BY)%32)) >> (uint(BZ) % 32))
	by = SB
	goto aW
rM:
	bx = 64
	by = fO
	goto aW
rN:
	bx = 1
	by = fO
	goto aW
rQ:
	m.StepsLeft = b - 1
	Fn6732(m, mF&-2)
	a = m.M
	b = m.StepsLeft
	bz = 0
	goto D
cP:
	bz = Cd
	goto D
rO:
	B1 = bx << 1
	m.StepsLeft = b - 1
	B2 = Fn1061(m, B1)
	a = m.M
	b = m.StepsLeft
	if B2 == 0 {
		goto rR
	}
	B5 = by
	mI = B2
rS:
	SG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B6 = SG << 1
	if B6 != 0 {
		goto rT
	}
rU:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mI
	bz = 1
	goto D
rR:
	mG = *(*int32)(unsafe.Add(a, uint32(f)))
	if mG&1 == 0 {
		goto rV
	}
	B3 = mG & -2
	SE = *(*int32)(unsafe.Add(a, uint32(B3)+112))
	mH = 0
	m.StepsLeft = b - 1
	B4 = Fn5610(m, SE, mH, B1, mH, B3)
	a = m.M
	b = m.StepsLeft
	if B4 == mH {
		Cd = 0
		goto cP
	}
	SF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B5 = SF
	mI = B4
	goto rS
rV:
	SD = 1
	*(*uint8)(unsafe.Add(a, uint32(mG)+73)) = uint8(SD)
	bz = 0
	goto D
rT:
	base.MemoryCopy(m, mI, B5, B6)
	goto rU
cO:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Cc
	Cd = B7
	goto cP
rP:
	SH = 1
	*(*uint8)(unsafe.Add(a, uint32(mJ)+73)) = uint8(SH)
	bz = 0
	goto D
rJ:
	Cf = 5
	goto rK
gD:
	Cg = mN - 32
	goto gE
gF:
	Ch = mO + 32
	goto gG
gH:
	Ci = mP + 32
	goto gI
gJ:
	Cj = mQ + 32
	goto gK
gL:
	Cl = 1
	Cm = mR + Cl
	if Cm != Cl {
		goto rW
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fR == c+192 {
		goto rX
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fS == 0 {
		goto rY
	}
	if 536870911 < uint32(fS) {
		goto aX
	}
	fT = 1
	Cs = fS << 2
	bA = fS<<(uint(fT)%32) | base.B2i32(uint32(fT) < uint32(fT<<(uint(0-base.I32_clz(Cs-fT))%32)-Cs))
	bB = fR
aY:
	if c+192 == bB {
		goto rZ
	}
	Cz = 1
	CA = bA << (uint(Cz) % 32)
	m.StepsLeft = b - 1
	CB = Fn1064(m, bB, CA)
	a = m.M
	b = m.StepsLeft
	if CB != 0 {
		CE = CB
		goto cQ
	}
	mX = *(*int32)(unsafe.Add(a, uint32(f)))
	if mX&1 == 0 {
		goto r0
	}
	CC = mX & -2
	SU = *(*int32)(unsafe.Add(a, uint32(CC)+112))
	m.StepsLeft = b - 1
	CD = Fn5610(m, SU, 2, CA, bB, CC)
	a = m.M
	b = m.StepsLeft
	if CD != 0 {
		CE = CD
		goto cQ
	}
	bC = 0
E:
	if bC == 0 {
		goto r1
	}
	SV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	CG = SV
	goto gM
aX:
	mT = *(*int32)(unsafe.Add(a, uint32(f)))
	if mT&1 != 0 {
		goto r2
	}
	SO = 1
	*(*uint8)(unsafe.Add(a, uint32(mT)+74)) = uint8(SO)
	bC = 0
	goto E
rW:
	Cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mS = Cn + Cm
	if base.B2i32(uint32(mS) < uint32(Cn))|base.B2i32(536870911 < uint32(mS)) != 0 {
		goto aX
	}
	Co = 0
	Cp = 1
	Cq = (Co - base.I32_clz(mS<<(uint(Cp)%32)-Cp)) & 31
	if Cq == Co {
		goto aX
	}
	Cr = 1
	SN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = int32(uint32(Cr<<(uint(Cq)%32)) >> (uint(Cr) % 32))
	bB = SN
	goto aY
rX:
	bA = 64
	bB = fR
	goto aY
rY:
	bA = 1
	bB = fR
	goto aY
r2:
	m.StepsLeft = b - 1
	Fn6732(m, mT&-2)
	a = m.M
	b = m.StepsLeft
	bC = 0
	goto E
cR:
	bC = CF
	goto E
rZ:
	Ct = bA << 1
	m.StepsLeft = b - 1
	Cu = Fn1061(m, Ct)
	a = m.M
	b = m.StepsLeft
	if Cu == 0 {
		goto r3
	}
	Cx = bB
	mW = Cu
r4:
	SS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Cy = SS << 1
	if Cy != 0 {
		goto r5
	}
r6:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mW
	bC = 1
	goto E
r3:
	mU = *(*int32)(unsafe.Add(a, uint32(f)))
	if mU&1 == 0 {
		goto r7
	}
	Cv = mU & -2
	SQ = *(*int32)(unsafe.Add(a, uint32(Cv)+112))
	mV = 0
	m.StepsLeft = b - 1
	Cw = Fn5610(m, SQ, mV, Ct, mV, Cv)
	a = m.M
	b = m.StepsLeft
	if Cw == mV {
		CF = 0
		goto cR
	}
	SR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Cx = SR
	mW = Cw
	goto r4
r7:
	SP = 1
	*(*uint8)(unsafe.Add(a, uint32(mU)+73)) = uint8(SP)
	bC = 0
	goto E
r5:
	base.MemoryCopy(m, mW, Cx, Cy)
	goto r6
cQ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = CE
	CF = Cz
	goto cR
r0:
	ST = 1
	*(*uint8)(unsafe.Add(a, uint32(mX)+73)) = uint8(ST)
	bC = 0
	goto E
r1:
	al = 5
	goto i
gN:
	CI = CH
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn1062(m, CK)
	a = m.M
	b = m.StepsLeft
	goto gQ
gR:
	fV = mY
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CM = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	if CM != 0 {
		goto r9
	}
sa:
	CN = fV + 4
	if uint32(CN) < uint32(mY+CL<<2) {
		fV = CN
		goto r8
	}
	SX = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mZ = SX
	goto gS
r9:
	m.StepsLeft = b - 1
	Fn1062(m, CM)
	a = m.M
	b = m.StepsLeft
	goto sa
gT:
	m.StepsLeft = b - 1
	Fn1062(m, mZ)
	a = m.M
	b = m.StepsLeft
	goto gU
gV:
	m.StepsLeft = b - 1
	Fn1062(m, CP)
	a = m.M
	b = m.StepsLeft
	goto gW
bk:
	Tf = m.G0
	Dk = 16
	am = Tf - Dk
	m.G0 = am
	nd = *(*int32)(unsafe.Add(a, uint32(au)))
	Dl = *(*int32)(unsafe.Add(a, uint32(nd)))
	if Dl&Dk == 0 {
		goto sb
	}
	ck = nd
	nf = Dl
sc:
	Dn = ck + 8
	Do = nf & 64
	if nf&1024 != 0 {
		goto sd
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if Do != 0 {
		goto se
	}
	nh = Tj
sf:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = nh
	Tk = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = nh + Tk<<1
	Dq = am + 12
	m.StepsLeft = b - 1
	Fn6418(m, Dq, l0, am+4)
	a = m.M
	b = m.StepsLeft
	Dr = Dq
sg:
	Tl = *(*int32)(unsafe.Add(a, uint32(Dr)))
	ni = Tl
sh:
	m.G0 = am + 16
	Ds = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ni
	if Ds != 0 {
		goto si
	}
	nj = ni
sj:
	if nj == 0 {
		cr = o
		goto p
	}
	nk = nj
	goto ga
fV:
	dn = dm + 8
	goto fW
fX:
	CT = 1
	if dn != 0 {
		goto sk
	}
	fW = CT
sl:
	if uint32(T) <= 15 {
		goto sm
	}
	m.StepsLeft = b - 1
	S4 = Fn328(m, fW, T)
	a = m.M
	b = m.StepsLeft
	do = S4
	goto Y
sk:
	fW = dn
	goto sl
sm:
	if T == 0 {
		Dg = CT
		goto f1
	}
	CU = T & 3
	fX = 0
	if 4 <= uint32(T) {
		goto sn
	}
	CW = fX
	CX = fX
so:
	CY = CW
	m3 = fW + CX
	CZ = CU
sp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	C0 = S3 | CY
	C1 = 1
	C2 = CZ - C1
	if C2 != 0 {
		CY = C0
		m3 = m3 + C1
		CZ = C2
		goto sp
	}
	C3 = C0
sq:
	do = base.B2i32(0 <= base.I32_extend8_s(C3))
	goto Y
sn:
	CV = fX
	m0 = fX
sr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = fW + m0
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+3))))
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(fY+2))))
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(fY+1))))
	S2 = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	m1 = SZ | (S0 | (S1 | (S2 | CV)))
	m2 = m0 + 4
	if T&12 != m2 {
		CV = m1
		m0 = m2
		goto sr
	}
	if CU == 0 {
		C3 = m1
		goto sq
	}
	CW = m1
	CX = m2
	goto so
fY:
	fZ = dn
	goto fZ
f0:
	if T == 0 {
		goto ss
	}
	C4 = T & 3
	C5 = 0
	if 4 <= uint32(T) {
		goto st
	}
	C9 = C5
	Da = CR
su:
	m6 = fZ + C9<<1
	Db = Da
	Dc = C4
sv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S9 = int32(*(*uint16)(unsafe.Add(a, uint32(m6))))
	Dd = S9 | Db
	De = Dc - 1
	if De != 0 {
		m6 = m6 + 2
		Db = Dd
		Dc = De
		goto sv
	}
	Df = Dd
sw:
	do = base.B2i32(uint32(Df&65535) < 128)
	goto Y
ss:
	do = 1
	goto Y
st:
	cj = fZ
	C6 = C5
	C7 = CR
sx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S5 = int32(*(*uint16)(unsafe.Add(a, uint32(cj+6))))
	C8 = 4
	S6 = int32(*(*uint16)(unsafe.Add(a, uint32(cj+C8))))
	S7 = int32(*(*uint16)(unsafe.Add(a, uint32(cj+2))))
	S8 = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	m4 = S5 | (S6 | (S7 | (S8 | C7)))
	m5 = C6 + C8
	if T&12 != m5 {
		cj = cj + 8
		C6 = m5
		C7 = m4
		goto sx
	}
	if C4 == 0 {
		Df = m4
		goto sw
	}
	C9 = m5
	Da = m4
	goto su
f2:
	Dh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if Dh == 0 {
		goto Z
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if m8&64 != 0 {
		goto sy
	}
	Di = Tb
sz:
	base.MemoryCopy(m, m7, Di, Dh)
	goto Z
sy:
	Di = bE + 8
	goto sz
f3:
	m9 = bE + 8
	goto f4
f5:
	f0 = m9
	goto f6
f7:
	na = m7
	goto f8
f9:
	if dp == 0 {
		goto Z
	}
	nb = na
	nc = f0
sA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	*(*uint8)(unsafe.Add(a, uint32(nb))) = uint8(Td)
	Dj = nc + 2
	if uint32(Dj) < uint32(f0+dp<<1) {
		nb = nb + 1
		nc = Dj
		goto sA
	}
	goto Z
sb:
	Dm = 0
	m.StepsLeft = b - 1
	ne = Fn5955(m, nd, l0)
	a = m.M
	b = m.StepsLeft
	if ne == Dm {
		ni = Dm
		goto sh
	}
	Tg = *(*int32)(unsafe.Add(a, uint32(ne)))
	ck = ne
	nf = Tg
	goto sc
sd:
	Th = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if Do != 0 {
		goto sB
	}
	ng = Th
sC:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ng
	Ti = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ng + Ti
	Dp = am + 12
	m.StepsLeft = b - 1
	Fn6424(m, Dp, l0, am+4)
	a = m.M
	b = m.StepsLeft
	Dr = Dp
	goto sg
sB:
	ng = Dn
	goto sC
se:
	nh = Dn
	goto sf
si:
	m.StepsLeft = b - 1
	Fn1062(m, Ds)
	a = m.M
	b = m.StepsLeft
	Tm = *(*int32)(unsafe.Add(a, uint32(c)+340))
	nj = Tm
	goto sj
gb:
	Dt = nk
	goto gc
cS:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = nl
	nm = h + 88 | 1
	Du = base.B2i32(an == nl)
	if Du == nl {
		goto sD
	}
sE:
	*(*uint8)(unsafe.Add(a, uint32(h)+88)) = uint8(an)
	Iv = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Iv
	Iw = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = Iw
	*(*int64)(unsafe.Add(a, uint32(h)+22)) = Iv
	*(*int64)(unsafe.Add(a, uint32(h)+68)) = Iw
	Dv = h + 44
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Dv
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = nn
	Dw = h + 76
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = Dw
	Tu = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(h)+13)) = uint16(Tu)
	Tv = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(Tv)
	Tw = 3
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(Tw)
	if base.B2i32(an&255 == nn)|Du == nn {
		goto sF
	}
sG:
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(an)
	m.StepsLeft = b - 1
	Fn2187(m, h+92, h+12)
	a = m.M
	b = m.StepsLeft
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+94)))
	if Tx == 0 {
		goto sH
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f1
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	DB = base.B2i32(DA == f1)
	if DB|DB == f1 {
		goto sI
	}
sJ:
	DC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = DC
	Ty = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Tz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	TA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	dq = Fn8465(m, Ty, h+8, Tz, TA, h+92)
	a = m.M
	b = m.StepsLeft
	DD = *(*int32)(unsafe.Add(a, uint32(h)+92))
	DE = DD - 1
	if DE == DC {
		f5 = f1
		goto aZ
	}
	if DE != 14 {
		nu = DD
		goto cT
	}
	TB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(dq) <= uint32(TB) {
		goto cU
	}
	TC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	DF = dq - TC
	if DF != 1 {
		goto sK
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f2 == c+192 {
		goto sL
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if f3 == 0 {
		goto sM
	}
	if 536870911 < uint32(f3) {
		goto a0
	}
	f4 = 1
	DL = f3 << 2
	bF = f3<<(uint(f4)%32) | base.B2i32(uint32(f4) < uint32(f4<<(uint(0-base.I32_clz(DL-f4))%32)-DL))
	bG = f2
a1:
	if c+192 == bG {
		goto sN
	}
	DS = 1
	DT = bF << (uint(DS) % 32)
	m.StepsLeft = b - 1
	DU = Fn1064(m, bG, DT)
	a = m.M
	b = m.StepsLeft
	if DU != 0 {
		DX = DU
		goto cV
	}
	nt = *(*int32)(unsafe.Add(a, uint32(l)))
	if nt&1 == 0 {
		goto sO
	}
	DV = nt & -2
	TK = *(*int32)(unsafe.Add(a, uint32(DV)+112))
	m.StepsLeft = b - 1
	DW = Fn5610(m, TK, 2, DT, bG, DV)
	a = m.M
	b = m.StepsLeft
	if DW != 0 {
		DX = DW
		goto cV
	}
	bH = 0
F:
	if bH != 0 {
		goto cU
	}
	bL = 5
S:
	Et = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = 0
	if Et != 0 {
		goto sP
	}
sQ:
	nF = *(*int32)(unsafe.Add(a, uint32(h)+64))
	Eu = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if Eu != 0 {
		goto sR
	}
	nG = nF
sS:
	if nG != Dw {
		goto sT
	}
sU:
	Ex = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if Ex == Dv {
		aE = bL
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ex)
	a = m.M
	b = m.StepsLeft
	aE = bL
	goto k
gd:
	Ts = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if 25 < uint32((Ts&223-65)&255) {
		aE = cm
		goto k
	}
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	if 26 <= uint32((Tt&223-65)&255) {
		aE = cm
		goto k
	}
	goto cS
ge:
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if 10 <= uint32((Tp-48)&255) {
		aE = cm
		goto k
	}
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	if 9 < uint32((Tq-48)&255) {
		aE = cm
		goto k
	}
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+2)))
	if uint32((Tr-48)&255) <= 9 {
		goto cS
	}
	aE = cm
	goto k
sD:
	base.MemoryCopy(m, nm, cl, an)
	goto sE
sF:
	base.MemoryCopy(m, h+27, nm, an)
	goto sG
sH:
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+93)))
	if Dx == 2 {
		goto sV
	}
	Dy = 3
sW:
	if Dx != 0 {
		goto sX
	}
	Dz = 9
sY:
	bL = Dz
	goto S
sV:
	Dy = 5
	goto sW
sX:
	Dz = Dy
	goto sY
sI:
	base.MemoryCopy(m, h+8, h+27, DA)
	goto sJ
sZ:
	if nu == 7 {
		goto s0
	}
	Es = 3
s1:
	bL = Es
	goto S
aZ:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f5
	nv = 0
	if base.B2i32(b2 == nv)|f5 != 0 {
		bL = nv
		goto S
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+89)))
	if uint32((nw-97)&255) < 26 {
		goto s2
	}
	D0 = nw
s3:
	*(*uint8)(unsafe.Add(a, uint32(h)+89)) = uint8(D0)
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+90)))
	if uint32((nx-97)&255) < 26 {
		goto s4
	}
	D1 = nx
s5:
	*(*uint8)(unsafe.Add(a, uint32(h)+90)) = uint8(D1)
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(h)+91)))
	if uint32((ny-97)&255) < 26 {
		goto s6
	}
	D2 = ny
s7:
	*(*uint8)(unsafe.Add(a, uint32(h)+91)) = uint8(D2)
	D3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(D3) <= uint32(an) {
		goto s8
	}
	Ep = D3
s9:
	Eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Eq != 0 {
		goto ta
	}
	Er = 2
tb:
	m.StepsLeft = b - 1
	TX = Fn325(m, nm, an, Er, Ep)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = TX
	bL = nv
	goto S
cT:
	if 0 < nu {
		goto sZ
	}
	f5 = dq
	goto aZ
cU:
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = 0
	TL = *(*int32)(unsafe.Add(a, uint32(n)+28))
	TM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	TN = Fn8465(m, TL, h+8, TM, dq, h+92)
	a = m.M
	b = m.StepsLeft
	DZ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if DZ != 1 {
		nu = DZ
		goto cT
	}
	f5 = dq
	goto aZ
a0:
	np = *(*int32)(unsafe.Add(a, uint32(l)))
	if np&1 != 0 {
		goto tc
	}
	TE = 1
	*(*uint8)(unsafe.Add(a, uint32(np)+74)) = uint8(TE)
	bH = 0
	goto F
sK:
	DG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	no = DG + DF
	if base.B2i32(uint32(no) < uint32(DG))|base.B2i32(536870911 < uint32(no)) != 0 {
		goto a0
	}
	DH = 0
	DI = 1
	DJ = (DH - base.I32_clz(no<<(uint(DI)%32)-DI)) & 31
	if DJ == DH {
		goto a0
	}
	DK = 1
	TD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bF = int32(uint32(DK<<(uint(DJ)%32)) >> (uint(DK) % 32))
	bG = TD
	goto a1
sL:
	bF = 64
	bG = f2
	goto a1
sM:
	bF = 1
	bG = f2
	goto a1
tc:
	m.StepsLeft = b - 1
	Fn6732(m, np&-2)
	a = m.M
	b = m.StepsLeft
	bH = 0
	goto F
cW:
	bH = DY
	goto F
sN:
	DM = bF << 1
	m.StepsLeft = b - 1
	DN = Fn1061(m, DM)
	a = m.M
	b = m.StepsLeft
	if DN == 0 {
		goto td
	}
	DQ = bG
	ns = DN
te:
	TI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	DR = TI << 1
	if DR != 0 {
		goto tf
	}
tg:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ns
	bH = 1
	goto F
td:
	nq = *(*int32)(unsafe.Add(a, uint32(l)))
	if nq&1 == 0 {
		goto th
	}
	DO = nq & -2
	TG = *(*int32)(unsafe.Add(a, uint32(DO)+112))
	nr = 0
	m.StepsLeft = b - 1
	DP = Fn5610(m, TG, nr, DM, nr, DO)
	a = m.M
	b = m.StepsLeft
	if DP == nr {
		DY = 0
		goto cW
	}
	TH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	DQ = TH
	ns = DP
	goto te
th:
	TF = 1
	*(*uint8)(unsafe.Add(a, uint32(nq)+73)) = uint8(TF)
	bH = 0
	goto F
tf:
	base.MemoryCopy(m, ns, DQ, DR)
	goto tg
cV:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = DX
	DY = DS
	goto cW
sO:
	TJ = 1
	*(*uint8)(unsafe.Add(a, uint32(nt)+73)) = uint8(TJ)
	bH = 0
	goto F
s2:
	D0 = nw - 32
	goto s3
s4:
	D1 = nx - 32
	goto s5
s6:
	D2 = ny - 32
	goto s7
s8:
	D4 = 1
	D5 = an + D4
	if D5 != D4 {
		goto ti
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f6 == c+192 {
		goto tj
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if f7 == 0 {
		goto tk
	}
	if 536870911 < uint32(f7) {
		goto a2
	}
	f8 = 1
	Eb = f7 << 2
	bI = f7<<(uint(f8)%32) | base.B2i32(uint32(f8) < uint32(f8<<(uint(0-base.I32_clz(Eb-f8))%32)-Eb))
	bJ = f6
a3:
	if c+192 == bJ {
		goto tl
	}
	Ei = 1
	Ej = bI << (uint(Ei) % 32)
	m.StepsLeft = b - 1
	Ek = Fn1064(m, bJ, Ej)
	a = m.M
	b = m.StepsLeft
	if Ek != 0 {
		En = Ek
		goto cX
	}
	nE = *(*int32)(unsafe.Add(a, uint32(l)))
	if nE&1 == 0 {
		goto tm
	}
	El = nE & -2
	TV = *(*int32)(unsafe.Add(a, uint32(El)+112))
	m.StepsLeft = b - 1
	Em = Fn5610(m, TV, 2, Ej, bJ, El)
	a = m.M
	b = m.StepsLeft
	if Em != 0 {
		En = Em
		goto cX
	}
	bK = 0
G:
	if bK == 0 {
		goto tn
	}
	TW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Ep = TW
	goto s9
a2:
	nA = *(*int32)(unsafe.Add(a, uint32(l)))
	if nA&1 != 0 {
		goto to
	}
	TP = 1
	*(*uint8)(unsafe.Add(a, uint32(nA)+74)) = uint8(TP)
	bK = 0
	goto G
ti:
	D6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	nz = D6 + D5
	if base.B2i32(uint32(nz) < uint32(D6))|base.B2i32(536870911 < uint32(nz)) != 0 {
		goto a2
	}
	D7 = 0
	D8 = 1
	D9 = (D7 - base.I32_clz(nz<<(uint(D8)%32)-D8)) & 31
	if D9 == D7 {
		goto a2
	}
	Ea = 1
	TO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bI = int32(uint32(Ea<<(uint(D9)%32)) >> (uint(Ea) % 32))
	bJ = TO
	goto a3
tj:
	bI = 64
	bJ = f6
	goto a3
tk:
	bI = 1
	bJ = f6
	goto a3
to:
	m.StepsLeft = b - 1
	Fn6732(m, nA&-2)
	a = m.M
	b = m.StepsLeft
	bK = 0
	goto G
cY:
	bK = Eo
	goto G
tl:
	Ec = bI << 1
	m.StepsLeft = b - 1
	Ed = Fn1061(m, Ec)
	a = m.M
	b = m.StepsLeft
	if Ed == 0 {
		goto tp
	}
	Eg = bJ
	nD = Ed
tq:
	TT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Eh = TT << 1
	if Eh != 0 {
		goto tr
	}
ts:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = nD
	bK = 1
	goto G
tp:
	nB = *(*int32)(unsafe.Add(a, uint32(l)))
	if nB&1 == 0 {
		goto tt
	}
	Ee = nB & -2
	TR = *(*int32)(unsafe.Add(a, uint32(Ee)+112))
	nC = 0
	m.StepsLeft = b - 1
	Ef = Fn5610(m, TR, nC, Ec, nC, Ee)
	a = m.M
	b = m.StepsLeft
	if Ef == nC {
		Eo = 0
		goto cY
	}
	TS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Eg = TS
	nD = Ef
	goto tq
tt:
	TQ = 1
	*(*uint8)(unsafe.Add(a, uint32(nB)+73)) = uint8(TQ)
	bK = 0
	goto G
tr:
	base.MemoryCopy(m, nD, Eg, Eh)
	goto ts
cX:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = En
	Eo = Ei
	goto cY
tm:
	TU = 1
	*(*uint8)(unsafe.Add(a, uint32(nE)+73)) = uint8(TU)
	bK = 0
	goto G
tn:
	bL = 5
	goto S
ta:
	Er = Eq
	goto tb
s0:
	Es = 5
	goto s1
sP:
	m.StepsLeft = b - 1
	Fn1062(m, Et)
	a = m.M
	b = m.StepsLeft
	goto sQ
sR:
	f9 = nF
tu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	if Ev != 0 {
		goto tv
	}
tw:
	Ew = f9 + 4
	if uint32(Ew) < uint32(nF+Eu<<2) {
		f9 = Ew
		goto tu
	}
	TY = *(*int32)(unsafe.Add(a, uint32(h)+64))
	nG = TY
	goto sS
tv:
	m.StepsLeft = b - 1
	Fn1062(m, Ev)
	a = m.M
	b = m.StepsLeft
	goto tw
sT:
	m.StepsLeft = b - 1
	Fn1062(m, nG)
	a = m.M
	b = m.StepsLeft
	goto sU
gf:
	m.StepsLeft = b - 1
	Fn1062(m, Ey)
	a = m.M
	b = m.StepsLeft
	goto gg
K:
	Un = m.G0
	Fz = 16
	ao = Un - Fz
	m.G0 = ao
	n5 = *(*int32)(unsafe.Add(a, uint32(au)))
	FA = *(*int32)(unsafe.Add(a, uint32(n5)))
	if FA&Fz == 0 {
		goto tx
	}
	cq = n5
	n7 = FA
ty:
	FC = cq + 8
	FD = n7 & 64
	if n7&1024 != 0 {
		goto tz
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if FD != 0 {
		goto tA
	}
	n9 = Ur
tB:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = n9
	Us = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = n9 + Us<<1
	FF = ao + 12
	m.StepsLeft = b - 1
	Fn6418(m, FF, l0, ao+4)
	a = m.M
	b = m.StepsLeft
	FG = FF
tC:
	Ut = *(*int32)(unsafe.Add(a, uint32(FG)))
	oa = Ut
tD:
	m.G0 = ao + 16
	FH = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = oa
	if FH != 0 {
		goto tE
	}
	ob = oa
tF:
	if ob != 0 {
		gj = ob
		goto ar
	}
	cr = ga
	goto p
eI:
	dr = gb + 8
	goto eJ
eN:
	nW = 0
	Ff = x << 1
	Fg = Ff & 2147483616
	if Fg == nW {
		goto cZ
	}
	nX = bM
	Fh = Fg
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Uh = Fn326(m, nX)
	a = m.M
	b = m.StepsLeft
	if Uh != 0 {
		goto tH
	}
	Fy = 0
tI:
	if Fy != 0 {
		goto o
	}
	goto K
tJ:
	gd = x & 2147483632
	if gd == 0 {
		goto c0
	}
	EY = gd
	nO = cn
tK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Ub = Fn311(m, nO)
	a = m.M
	b = m.StepsLeft
	if Ub != 0 {
		goto tL
	}
	nV = 0
c1:
	if nV != 0 {
		goto o
	}
	goto K
eK:
	if dr != 0 {
		goto tM
	}
	cn = 1
tN:
	if 15 < uint32(x) {
		goto tJ
	}
	if x == 0 {
		goto o
	}
	EB = x & 3
	EC = 0
	if 4 <= uint32(x) {
		goto tO
	}
	EE = EC
	EF = F
tP:
	EG = EE
	EH = EB
	nK = cn + EF
tQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(nK))))
	EI = T5 | EG
	EJ = 1
	EK = EH - EJ
	if EK != 0 {
		EG = EI
		EH = EK
		nK = nK + EJ
		goto tQ
	}
	EL = EI
tR:
	if 0 <= base.I32_extend8_s(EL) {
		goto o
	}
	goto K
tM:
	cn = dr
	goto tN
tO:
	ED = EC
	nH = F
tS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = cn + nH
	T1 = int32(*(*uint8)(unsafe.Add(a, uint32(gc+3))))
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(gc+2))))
	T3 = int32(*(*uint8)(unsafe.Add(a, uint32(gc+1))))
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	nI = T1 | (T2 | (T3 | (T4 | ED)))
	nJ = nH + 4
	if x&12 != nJ {
		ED = nI
		nH = nJ
		goto tS
	}
	if EB == 0 {
		EL = nI
		goto tR
	}
	EE = nI
	EF = nJ
	goto tP
eL:
	bM = dr
	goto eM
eO:
	co = bM
	EO = F
	EP = EN
tT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T6 = int32(*(*uint16)(unsafe.Add(a, uint32(co+6))))
	EQ = 4
	T7 = int32(*(*uint16)(unsafe.Add(a, uint32(co+EQ))))
	T8 = int32(*(*uint16)(unsafe.Add(a, uint32(co+2))))
	T9 = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	nL = T6 | (T7 | (T8 | (T9 | EP)))
	nM = EO + EQ
	if x&12 != nM {
		co = co + 8
		EO = nM
		EP = nL
		goto tT
	}
	if EM == 0 {
		EX = nL
		goto eR
	}
	ER = nM
	ES = nL
	goto eP
c0:
	ge = x & 15
	if ge == 0 {
		goto tU
	}
	E1 = cn + gd
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(E1))))
	if ge == 1 {
		nU = nP
		goto c2
	}
	E2 = ge - 1
	E3 = 3
	E4 = E2 & E3
	E5 = 0
	if uint32(E3) <= uint32(ge-2) {
		goto tV
	}
	E8 = E5
	E9 = nP
tW:
	Fa = E4
	nT = E8 + gd + cn + 1
	Fb = E9
tX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(nT))))
	Fc = Ug | Fb
	Fd = 1
	Fe = Fa - Fd
	if Fe != 0 {
		Fa = Fe
		nT = nT + Fd
		Fb = Fc
		goto tX
	}
	nU = Fc
c2:
	nV = base.B2i32(0 <= base.I32_extend8_s(nU))
	goto c1
tL:
	EZ = 16
	E0 = EY - EZ
	if E0 != 0 {
		EY = E0
		nO = nO + EZ
		goto tK
	}
	goto c0
tU:
	nV = 1
	goto c1
tV:
	nQ = E5
	E6 = nP
tY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = nQ + E1
	E7 = 4
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(gf+E7))))
	Ud = int32(*(*uint8)(unsafe.Add(a, uint32(gf+3))))
	Ue = int32(*(*uint8)(unsafe.Add(a, uint32(gf+2))))
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(gf+1))))
	nR = Uc | (Ud | (Ue | (Uf | E6)))
	nS = nQ + E7
	if E2&-4 != nS {
		nQ = nS
		E6 = nR
		goto tY
	}
	if E4 == 0 {
		nU = nR
		goto c2
	}
	E8 = nS
	E9 = nR
	goto tW
cZ:
	nY = Ff & 30
	if nY != 0 {
		goto tZ
	}
	Fx = 1
t0:
	Fy = Fx
	goto tI
tH:
	Fi = 32
	Fj = Fh - Fi
	if Fj != 0 {
		nX = nX + Fi
		Fh = Fj
		goto tG
	}
	goto cZ
tZ:
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(bM+x&1073741808<<1))))
	if nY == 2 {
		n4 = nZ
		goto c3
	}
	Fk = 1
	n0 = int32(uint32(nY-2) >> (uint(Fk) % 32))
	Fl = 3
	Fm = n0 & Fl
	if uint32(Fl) <= uint32(n0-Fk) {
		goto t1
	}
	Fq = nZ
	Fr = nW
t2:
	Fs = 1
	n3 = x<<(uint(Fs)%32)&2147483616 + Fr<<(uint(Fs)%32) + bM + 2
	Ft = Fq
	Fu = Fm
t3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Um = int32(*(*uint16)(unsafe.Add(a, uint32(n3))))
	Fv = Um | Ft
	Fw = Fu - 1
	if Fw != 0 {
		n3 = n3 + 2
		Ft = Fv
		Fu = Fw
		goto t3
	}
	n4 = Fv
c3:
	Fx = base.B2i32(uint32(n4&65535) < 128)
	goto t0
t1:
	cp = x<<1&2147483616 + bM + 8
	Fn = nZ
	Fo = nW
t4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ui = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	Uj = int32(*(*uint16)(unsafe.Add(a, uint32(cp-2))))
	Fp = 4
	Uk = int32(*(*uint16)(unsafe.Add(a, uint32(cp-Fp))))
	Ul = int32(*(*uint16)(unsafe.Add(a, uint32(cp-6))))
	n1 = Ui | (Uj | (Uk | (Ul | Fn)))
	n2 = Fo + Fp
	if n0&2147483644 != n2 {
		cp = cp + 8
		Fn = n1
		Fo = n2
		goto t4
	}
	if Fm == 0 {
		n4 = n1
		goto c3
	}
	Fq = n1
	Fr = n2
	goto t2
tx:
	FB = 0
	m.StepsLeft = b - 1
	n6 = Fn5955(m, n5, l0)
	a = m.M
	b = m.StepsLeft
	if n6 == FB {
		oa = FB
		goto tD
	}
	Uo = *(*int32)(unsafe.Add(a, uint32(n6)))
	cq = n6
	n7 = Uo
	goto ty
tz:
	Up = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if FD != 0 {
		goto t5
	}
	n8 = Up
t6:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = n8
	Uq = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = n8 + Uq
	FE = ao + 12
	m.StepsLeft = b - 1
	Fn6424(m, FE, l0, ao+4)
	a = m.M
	b = m.StepsLeft
	FG = FE
	goto tC
t5:
	n8 = FC
	goto t6
tA:
	n9 = FC
	goto tB
tE:
	m.StepsLeft = b - 1
	Fn1062(m, FH)
	a = m.M
	b = m.StepsLeft
	Uu = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ob = Uu
	goto tF
am:
	UE = *(*int32)(unsafe.Add(a, uint32(c)+172))
	gj = UE
	goto ar
eB:
	FI = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if FI == 0 {
		goto am
	}
	Uv = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if oc&64 != 0 {
		goto t7
	}
	FJ = Uv
t8:
	base.MemoryCopy(m, cs, FJ, FI)
	Uw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	gj = Uw
	goto ar
t7:
	FJ = bN + 8
	goto t8
eC:
	od = bN + 8
	goto eD
eE:
	bO = od
	goto eF
eG:
	if I == 0 {
		goto am
	}
	oe = cs
	of = bO
t9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uy = int32(*(*uint8)(unsafe.Add(a, uint32(of))))
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(Uy)
	FK = of + 2
	if uint32(FK) < uint32(bO+I<<1) {
		oe = oe + 1
		of = FK
		goto t9
	}
	goto am
eH:
	FL = int32(uint32(I) >> 5)
	if FL != 0 {
		goto ua
	}
ub:
	if I&16 != 0 {
		goto uc
	}
ud:
	FR = I & 15
	if FR == 0 {
		goto c4
	}
	og = I & 1073741808
	FS = I & 3
	FT = 0
	if 4 <= uint32(FR) {
		goto ue
	}
	oj = FT
uf:
	FW = 1
	ok = bO + (I<<(uint(FW)%32)&2147483616 + oj<<(uint(FW)%32))
	ol = cs + (oj + og)
	FX = FS
ug:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(ok))))
	*(*uint8)(unsafe.Add(a, uint32(ol))) = uint8(UD)
	FY = 1
	FZ = FX - FY
	if FZ != 0 {
		ok = ok + 2
		ol = ol + FY
		FX = FZ
		goto ug
	}
c4:
	goto am
ua:
	gg = bO
	gh = cs
	FM = FL
uh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, gg, gh)
	a = m.M
	b = m.StepsLeft
	FN = 32
	m.StepsLeft = b - 1
	Fn321(m, gg+FN, gh+16)
	a = m.M
	b = m.StepsLeft
	FO = FM - 1
	if FO != 0 {
		gg = gg - -64
		gh = gh + FN
		FM = FO
		goto uh
	}
	goto ub
uc:
	FP = 4
	FQ = int32(uint32(I)>>(uint(FP)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, bO+FQ<<5, cs+FQ<<(uint(FP)%32))
	a = m.M
	b = m.StepsLeft
	goto ud
ue:
	ct = bO + og<<1
	oh = FT
ui:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = oh + (cs + og)
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	*(*uint8)(unsafe.Add(a, uint32(gi))) = uint8(Uz)
	FU = 2
	UA = int32(*(*uint8)(unsafe.Add(a, uint32(ct+FU))))
	*(*uint8)(unsafe.Add(a, uint32(gi+1))) = uint8(UA)
	FV = 4
	UB = int32(*(*uint8)(unsafe.Add(a, uint32(ct+FV))))
	*(*uint8)(unsafe.Add(a, uint32(gi+FU))) = uint8(UB)
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(ct+6))))
	*(*uint8)(unsafe.Add(a, uint32(gi+3))) = uint8(UC)
	oi = oh + FV
	if I&12 != oi {
		ct = ct + 8
		oh = oi
		goto ui
	}
	if FS == 0 {
		goto c4
	}
	oj = oi
	goto uf
dY:
	on = gj
	goto dZ
as:
	*(*uint8)(unsafe.Add(a, uint32(c)+396)) = uint8(oq)
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = gk + 1
	goto d2
d0:
	F2 = 0
	gk = F2
	oq = F2
	goto as
uj:
	gk = ds
	oq = F6
	goto as
bc:
	F6 = oo | F5
	F7 = cu + 1
	if ds != F7 {
		cu = F7
		oo = F6
		goto d1
	}
	goto uj
d3:
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+261)))
	if Gb == 2 {
		goto uk
	}
	Gc = 3
ul:
	if Gb != 0 {
		goto um
	}
	Gd = 9
un:
	cw = Gd
	goto U
uk:
	Gc = 5
	goto ul
um:
	Gd = Gc
	goto un
d4:
	Gf = Ge + 1
	goto d5
d6:
	Gh = Gg + 1
	goto d7
d8:
	ap = Gj
	Gn = Gl & 1073741816
	Go = gl
uo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UL = int32(*(*uint8)(unsafe.Add(a, uint32(ap+63))))
	UM = int32(*(*uint8)(unsafe.Add(a, uint32(ap+54))))
	UN = int32(*(*uint8)(unsafe.Add(a, uint32(ap+45))))
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(ap+36))))
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(ap+27))))
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap+18))))
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(ap+9))))
	US = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	Gp = 8
	ou = UL + (UM + (UN + (UO + (UP + (UQ + (UR + (Go + US))))))) + Gp
	Gq = ap + 72
	Gr = Gn - Gp
	if Gr != 0 {
		ap = Gq
		Gn = Gr
		Go = ou
		goto uo
	}
	if Gm == 0 {
		ow = ou
		goto bd
	}
	Gs = Gq
	Gt = ou
	goto d9
eb:
	UU = *(*int32)(unsafe.Add(a, uint32(c)+356))
	ox = UU
	GA = os
	GB = Gz << 2
up:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UV = *(*int32)(unsafe.Add(a, uint32(ox)))
	m.StepsLeft = b - 1
	UW = Fn1018(m, UV)
	a = m.M
	b = m.StepsLeft
	GC = UW + GA + 1
	GD = 4
	GE = GB - GD
	if GE != 0 {
		ox = ox + GD
		GA = GC
		GB = GE
		goto up
	}
	GF = GC
	goto ec
ed:
	m.StepsLeft = b - 1
	UX = Fn1018(m, GH)
	a = m.M
	b = m.StepsLeft
	oy = UX + GG + 1
	goto ee
ef:
	m.StepsLeft = b - 1
	UY = Fn11088(m, c+260, oy, 64)
	a = m.M
	b = m.StepsLeft
	if UY != 0 {
		UZ = *(*int32)(unsafe.Add(a, uint32(c)+260))
		GI = UZ
		goto eg
	}
	aF = 5
	goto n
eh:
	oB = oz
	goto ek
ei:
	m.StepsLeft = b - 1
	U1 = Fn11088(m, c+260, oA, 64)
	a = m.M
	b = m.StepsLeft
	GJ = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if U1 == 0 {
		oC = GJ
		goto el
	}
	GK = GJ
	goto ej
em:
	m.StepsLeft = b - 1
	U3 = Fn11088(m, c+260, 1, 64)
	a = m.M
	b = m.StepsLeft
	if U3 != 0 {
		U4 = *(*int32)(unsafe.Add(a, uint32(c)+264))
		GL = U4
		goto en
	}
	aF = 5
	goto n
uq:
	if oJ == 7 {
		goto ur
	}
	HB = 3
us:
	aF = HB
	goto n
at:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = gr
	if base.B2i32(Ez == 0)|gr != 0 {
		aF = cv
		goto n
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(c)+260))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+264))
	Hd = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if uint32(Hd) < uint32(gs) {
		goto ut
	}
	Hx = Hd
uu:
	if Hc != 0 {
		goto uv
	}
	Hy = 1
uw:
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if Hz != 0 {
		goto ux
	}
	HA = 2
uy:
	m.StepsLeft = b - 1
	Vy = Fn325(m, Hy, gs-1, HA, Hx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Vy
	aF = cv
	goto n
be:
	if 0 < oJ {
		goto uq
	}
	gr = dt
	goto at
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 0
	Vl = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Vm = *(*int32)(unsafe.Add(a, uint32(c)+260))
	Vn = *(*int32)(unsafe.Add(a, uint32(c)+180))
	m.StepsLeft = b - 1
	Vo = Fn8463(m, Vl, Vm, Vn, dt, c+388)
	a = m.M
	b = m.StepsLeft
	Hb = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if Hb != 1 {
		oJ = Hb
		goto be
	}
	gr = dt
	goto at
au:
	oE = *(*int32)(unsafe.Add(a, uint32(J)))
	if oE&1 != 0 {
		goto uz
	}
	Ve = 1
	*(*uint8)(unsafe.Add(a, uint32(oE)+74)) = uint8(Ve)
	bR = 0
	goto m
eo:
	GQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	oD = GQ + GP
	if base.B2i32(uint32(oD) < uint32(GQ))|base.B2i32(536870911 < uint32(oD)) != 0 {
		goto au
	}
	GR = 0
	GS = 1
	GT = (GR - base.I32_clz(oD<<(uint(GS)%32)-GS)) & 31
	if GT == GR {
		goto au
	}
	GU = 1
	Vd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = int32(uint32(GU<<(uint(GT)%32)) >> (uint(GU) % 32))
	bQ = Vd
	goto av
ep:
	bP = 64
	bQ = gn
	goto av
eq:
	bP = 1
	bQ = gn
	goto av
uz:
	m.StepsLeft = b - 1
	Fn6732(m, oE&-2)
	a = m.M
	b = m.StepsLeft
	bR = 0
	goto m
c5:
	bR = Ha
	goto m
er:
	GW = bP << 1
	m.StepsLeft = b - 1
	GX = Fn1061(m, GW)
	a = m.M
	b = m.StepsLeft
	if GX == 0 {
		goto uA
	}
	G2 = bQ
	oH = GX
uB:
	Vi = *(*int32)(unsafe.Add(a, uint32(J)+8))
	G3 = Vi << 1
	if G3 != 0 {
		goto uC
	}
uD:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = oH
	bR = 1
	goto m
uA:
	oF = *(*int32)(unsafe.Add(a, uint32(J)))
	if oF&1 == 0 {
		goto uE
	}
	GY = oF & -2
	Vg = *(*int32)(unsafe.Add(a, uint32(GY)+112))
	oG = 0
	m.StepsLeft = b - 1
	GZ = Fn5610(m, Vg, oG, GW, oG, GY)
	a = m.M
	b = m.StepsLeft
	if GZ == oG {
		Ha = 0
		goto c5
	}
	Vh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	G2 = Vh
	oH = GZ
	goto uB
uE:
	Vf = 1
	*(*uint8)(unsafe.Add(a, uint32(oF)+73)) = uint8(Vf)
	bR = 0
	goto m
uC:
	base.MemoryCopy(m, oH, G2, G3)
	goto uD
bg:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G9
	Ha = G4
	goto c5
es:
	Vj = 1
	*(*uint8)(unsafe.Add(a, uint32(oI)+73)) = uint8(Vj)
	bR = 0
	goto m
ut:
	K = c + 176
	if gs != 1 {
		goto uF
	}
	gt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gt == c+192 {
		goto uG
	}
	gu = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if gu == 0 {
		goto uH
	}
	if 536870911 < uint32(gu) {
		goto a4
	}
	gv = 1
	Hj = gu << 2
	bS = gu<<(uint(gv)%32) | base.B2i32(uint32(gv) < uint32(gv<<(uint(0-base.I32_clz(Hj-gv))%32)-Hj))
	bT = gt
a5:
	if c+192 == bT {
		goto uI
	}
	Hq = 1
	Hr = bS << (uint(Hq) % 32)
	m.StepsLeft = b - 1
	Hs = Fn1064(m, bT, Hr)
	a = m.M
	b = m.StepsLeft
	if Hs != 0 {
		Hv = Hs
		goto c6
	}
	oP = *(*int32)(unsafe.Add(a, uint32(K)))
	if oP&1 == 0 {
		goto uJ
	}
	Ht = oP & -2
	Vw = *(*int32)(unsafe.Add(a, uint32(Ht)+112))
	m.StepsLeft = b - 1
	Hu = Fn5610(m, Vw, 2, Hr, bT, Ht)
	a = m.M
	b = m.StepsLeft
	if Hu != 0 {
		Hv = Hu
		goto c6
	}
	bU = 0
H:
	if bU == 0 {
		goto uK
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(c)+188))
	Hx = Vx
	goto uu
a4:
	oL = *(*int32)(unsafe.Add(a, uint32(K)))
	if oL&1 != 0 {
		goto uL
	}
	Vq = 1
	*(*uint8)(unsafe.Add(a, uint32(oL)+74)) = uint8(Vq)
	bU = 0
	goto H
uF:
	He = *(*int32)(unsafe.Add(a, uint32(K)+8))
	oK = He + gs
	if base.B2i32(uint32(oK) < uint32(He))|base.B2i32(536870911 < uint32(oK)) != 0 {
		goto a4
	}
	Hf = 0
	Hg = 1
	Hh = (Hf - base.I32_clz(oK<<(uint(Hg)%32)-Hg)) & 31
	if Hh == Hf {
		goto a4
	}
	Hi = 1
	Vp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bS = int32(uint32(Hi<<(uint(Hh)%32)) >> (uint(Hi) % 32))
	bT = Vp
	goto a5
uG:
	bS = 64
	bT = gt
	goto a5
uH:
	bS = 1
	bT = gt
	goto a5
uL:
	m.StepsLeft = b - 1
	Fn6732(m, oL&-2)
	a = m.M
	b = m.StepsLeft
	bU = 0
	goto H
c7:
	bU = Hw
	goto H
uI:
	Hk = bS << 1
	m.StepsLeft = b - 1
	Hl = Fn1061(m, Hk)
	a = m.M
	b = m.StepsLeft
	if Hl == 0 {
		goto uM
	}
	Ho = bT
	oO = Hl
uN:
	Vu = *(*int32)(unsafe.Add(a, uint32(K)+8))
	Hp = Vu << 1
	if Hp != 0 {
		goto uO
	}
uP:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = oO
	bU = 1
	goto H
uM:
	oM = *(*int32)(unsafe.Add(a, uint32(K)))
	if oM&1 == 0 {
		goto uQ
	}
	Hm = oM & -2
	Vs = *(*int32)(unsafe.Add(a, uint32(Hm)+112))
	oN = 0
	m.StepsLeft = b - 1
	Hn = Fn5610(m, Vs, oN, Hk, oN, Hm)
	a = m.M
	b = m.StepsLeft
	if Hn == oN {
		Hw = 0
		goto c7
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Ho = Vt
	oO = Hn
	goto uN
uQ:
	Vr = 1
	*(*uint8)(unsafe.Add(a, uint32(oM)+73)) = uint8(Vr)
	bU = 0
	goto H
uO:
	base.MemoryCopy(m, oO, Ho, Hp)
	goto uP
c6:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Hv
	Hw = Hq
	goto c7
uJ:
	Vv = 1
	*(*uint8)(unsafe.Add(a, uint32(oP)+73)) = uint8(Vv)
	bU = 0
	goto H
uK:
	aF = 5
	goto n
uv:
	Hy = Hc
	goto uw
ux:
	HA = Hz
	goto uy
ur:
	HB = 5
	goto us
et:
	m.StepsLeft = b - 1
	Fn1062(m, HD)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	gw = oQ
uR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HF = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	if HF != 0 {
		goto uS
	}
uT:
	HG = gw + 4
	if uint32(HG) < uint32(oQ+HE<<2) {
		gw = HG
		goto uR
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(c)+356))
	oR = Vz
	goto ew
uS:
	m.StepsLeft = b - 1
	Fn1062(m, HF)
	a = m.M
	b = m.StepsLeft
	goto uT
ex:
	m.StepsLeft = b - 1
	Fn1062(m, oR)
	a = m.M
	b = m.StepsLeft
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn1062(m, HH)
	a = m.M
	b = m.StepsLeft
	goto eA
dU:
	gA = bV
	goto dV
aq:
	m.StepsLeft = b - 1
	VM = Fn5975(m, l0, bV, X, aG)
	a = m.M
	b = m.StepsLeft
	du = VM
	goto bb
h:
	m.StepsLeft = b - 1
	VL = Fn5976(m, l0, bV, X, aG)
	a = m.M
	b = m.StepsLeft
	du = VL
	goto bb
dW:
	if X == 0 {
		goto aq
	}
	HJ = X & 3
	if 4 <= uint32(X) {
		goto uU
	}
	HN = aG
	HO = aG
uV:
	oU = gA + HO<<1
	HP = HN
	HQ = HJ
uW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VG = int32(*(*uint16)(unsafe.Add(a, uint32(oU))))
	HR = VG | HP
	HS = HQ - 1
	if HS != 0 {
		oU = oU + 2
		HP = HR
		HQ = HS
		goto uW
	}
	HT = HR
uX:
	if uint32(HT&65535) <= 255 {
		goto aq
	}
	if 2 < uint32(X) {
		goto h
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	VH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	HU = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[38])))
	if X == 1 {
		goto uY
	}
	if 127 < uint32(gB) {
		goto h
	}
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[39]))))
	if HV == 255 {
		goto h
	}
	HW = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+2)))
	if 127 < uint32(HW) {
		goto h
	}
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(HW)+uint32(_consts[39]))))
	if HX == 255 {
		goto h
	}
	HY = HU + HV<<8 + HX<<2
uZ:
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	if HZ != 0 {
		H1 = HZ
		goto dX
	}
	goto h
uU:
	cx = gA
	HK = aG
	HL = aG
u0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VC = int32(*(*uint16)(unsafe.Add(a, uint32(cx+6))))
	HM = 4
	VD = int32(*(*uint16)(unsafe.Add(a, uint32(cx+HM))))
	VE = int32(*(*uint16)(unsafe.Add(a, uint32(cx+2))))
	VF = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	oS = VC | (VD | (VE | (VF | HK)))
	oT = HL + HM
	if X&12 != oT {
		cx = cx + 8
		HK = oS
		HL = oT
		goto u0
	}
	if HJ == 0 {
		HT = oS
		goto uX
	}
	HN = oS
	HO = oT
	goto uV
uY:
	if 255 < uint32(gB) {
		goto h
	}
	HY = HU + gB<<2 + 16384
	goto uZ
dT:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 537, 0, 1)
	a = m.M
	b = m.StepsLeft
	N = bW
	G = c
	Y = w
	goto a
dS:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 531, 0, 1)
	a = m.M
	b = m.StepsLeft
	N = bW
	G = c
	Y = w
	goto a
dR:
	VO = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[65])))
	VP = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	oV = Fn5450(m, l0, VP, 34)
	a = m.M
	b = m.StepsLeft
	if oV == 0 {
		N = bW
		G = c
		Y = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oV
	*(*int32)(unsafe.Add(a, uint32(c))) = VO
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oV)
	a = m.M
	b = m.StepsLeft
	N = bW
	G = c
	Y = w
	goto a
dQ:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	N = bW
	G = c
	Y = w
	goto a
dP:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	N = bW
	G = c
	Y = w
	goto a
}
