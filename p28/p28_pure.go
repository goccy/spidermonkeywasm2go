//go:build !arm64 && !amd64

package p28

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p27"
	"sync/atomic"
	"unsafe"
)

func Fn1063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i := m.M
	var d, e, f, b, c, j, g int32
	var h int64
	d = 0
	if l0 == d {
		b = d
	} else {
		h = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		e = base.I32_wrap_i64(h)
		if uint32(l0|l1) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(h)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	}
	m.StepsLeft = a - 1
	c = Fn1061(m, b)
	i = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(i, uint32(c-4))))
		g = 0
		if base.B2i32(j&3 == g)|base.B2i32(b == g) != 0 {
		} else {
			base.MemoryFill(m, c, int32(0), b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aQ, kX, c, ap, bK, kY, kZ, aR, db, bL, k0, k1, aS, F, dc int32
	var k2, aT, k3, dd, de, df, k4, dg, dh, k5, k6, di, dj, dk, k7, dl int32
	var dm, dn, k8, k9, do, bM, la, dp, aq, lb, lc, dq, dr, ld, le, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, ds, aU, lq, dt, du, lr int32
	var dv, dw, bN, ls, dx, lt, dy, dz, dA, dB, dC, dD, bO, dE, lu, dF int32
	var lv, lw, dG, lx, dH, ly, dI, aV, dJ, lz, lA, lB, lC, lD, lE, lF int32
	var lG, lH, lI, dK, lJ, u, dL, dM, lK, dN, dO, dP, lL, lM, bP, dQ int32
	var dR, lN, dS, dT, dU, lO, lP, dV, lQ, lR, lS, lT, lU, dW, lV, lW int32
	var lX, lY, lZ, l6, l7, l8, bQ, l9, ma, dX, bR, dY, dZ, mb, d0, d1 int32
	var d2, mc, md, aW, bS, d3, bT, me, d4, d5, d6, mf, mg, d7, d8, mh int32
	var d9, mi, ea, bU, eb, ec, ed, ee, ef, mj, eg, bV, eh, mk, ei, ej int32
	var ml, bW, mm, ek, mn, mo, el, mp, mq, em, bX, mr, en, Q, ms, mt int32
	var eo, mu, mv, mw, bY, mx, ep, eq, my, mz, bZ, z, er, es, mA, et int32
	var eu, mB, ev, mC, mD, ew, mE, ex, ey, mF, ez, eA, mG, mH, eB, eC int32
	var mI, eD, b0, mJ, aX, eE, b1, mK, mL, b2, b3, eF, mM, b4, mN, mO int32
	var eG, mP, G, eH, eI, mQ, eJ, eK, eL, mR, eM, eN, eO, mS, mT, ar int32
	var eP, eQ, mU, eR, eS, b5, mV, mW, aY, eT, eU, eV, mX, eW, mY, eX int32
	var b6, mZ, aZ, m0, m1, m2, q, g, eY, m3, H, eZ, e0, m4, e1, e2 int32
	var m5, m6, e3, e4, m7, e5, m8, e6, as, e7, e8, e9, fa, m9, na, fb int32
	var fc, nb, fd, nc, R, at, fe, ff, fg, fh, nd, fi, ne, nf, fj, ng int32
	var fk, fl, fm, fn, nh, fo, b7, fp, ni, fq, fr, nj, b8, nk, nl, nm int32
	var fs, nn, ft, fu, a0, o, ah, fv, no, fw, np, nq, fx, nr, ns, nt int32
	var nu, fy, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, fz int32
	var nI, nJ, fA, fB, fC, nK, fD, a1, nL, nM, fE, nN, fF, fG, a2, S int32
	var nO, nP, nQ, nR, nS, nT, nU, nV, r, nW, fH, nX, nY, fI, nZ, n0 int32
	var n1, n2, fJ, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of int32
	var fK, og, oh, fL, fM, fN, oi, fO, a3, fP, fQ, oj, fR, fS, ok, fT int32
	var ol, om, fU, fV, on, fW, b9, fX, fY, fZ, f0, oo, op, oq, f1, f2 int32
	var or, os, f3, au, ot, d, x, ou, f4, f5, I, T, k, j, f6, f7 int32
	var f8, f9, ov, ow, ga, gb, ox, gc, oy, ca, a4, gd, ge, gf, gg, gh int32
	var gi, oz, gj, cb, gk, oA, gl, gm, oB, cc, oC, oD, oE, gn, oF, gp int32
	var gq, a5, p, ai, cd, oG, gr, oH, oI, gs, oJ, oK, oL, oM, gt, oN int32
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, gu, o0, o1, gv int32
	var gw, gx, gy, o2, o3, gz, av, o4, aw, gA, o5, U, o6, o7, o8, o9 int32
	var gB, pa, gC, gD, a6, V, pb, pc, pd, pe, gE, pf, pg, ph, pi, gF int32
	var s, pj, gG, pk, pl, gH, pm, pn, po, pp, gI, pq, pr, ps, pt, pu int32
	var pv, pw, px, py, pz, pA, pB, pC, gJ, pD, pE, gK, gL, gM, pF, gN int32
	var a7, pG, gO, gP, ce, pH, gQ, gR, a8, a9, pI, pJ, ba, cf, gS, gT int32
	var pK, pL, pM, cg, pN, ax, gU, gV, pO, gW, gX, pP, gY, gZ, g0, ch int32
	var pQ, pR, W, pS, g1, g2, g3, bb, bc, pT, pU, bd, ci, g4, g5, pV int32
	var pW, pX, cj, pY, ay, g6, g7, pZ, g8, g9, p0, ha, hb, hc, ck, p1 int32
	var p2, X, p3, hd, he, p4, p5, cl, az, p6, h, p7, cm, p8, p9, qa int32
	var qb, hf, be, hg, qc, hh, hi, hj, qd, qe, qf, hk, qg, aj, qh, hl int32
	var hm, hn, bf, ho, cn, hp, qi, qj, qk, bg, ql, hq, qm, qn, bh, qo int32
	var hr, qp, bi, bj, hs, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA int32
	var ht, qB, hu, hv, qC, hw, hx, hy, qD, hz, qE, qF, hA, qG, qH, qI int32
	var hB, co, qJ, qK, J, qL, qM, hC, cp, qN, cq, bk, hD, qO, qP, qQ int32
	var qR, qS, qT, qU, qV, qW, qX, qY, hE, qZ, q0, q1, hF, q2, q3, hG int32
	var l, n, hH, hI, q4, hJ, hK, q5, hL, q6, q7, hM, hN, q8, hO, hP int32
	var cr, hQ, hR, hS, q9, ra, rb, rc, rd, hT, ak, aA, re, rf, hU, hV int32
	var rg, rh, hW, ri, rj, hX, hY, hZ, rk, cs, A, h0, h1, rl, h2, h3 int32
	var rm, h4, rn, ro, h5, rp, h6, Y, rq, rr, h7, rs, rt, ru, ct, rv int32
	var h8, h9, rw, rx, aB, cu, ia, ry, aC, ib, ic, rz, id, ie, rA, rB int32
	var ig, ih, cv, ii, bl, ij, al, rC, bm, K, rD, ik, il, rE, im, in int32
	var rF, rG, io, rH, rI, rJ, ip, rK, rL, iq, rM, rN, ir, cw, rO, is int32
	var aD, rP, it, cx, iu, rQ, iv, rR, bn, iw, cy, ix, rS, rT, iy, iz int32
	var iA, rU, iB, rV, rW, rX, iC, iD, aE, iE, cz, rY, iF, rZ, r0, iG int32
	var r1, iH, iI, t, Z, aa, v, aF, r2, aG, r3, aH, r4, bo, r5, bp int32
	var iJ, bq, cA, iK, iL, br, cB, r6, cC, bs, cD, cE, iM, iN, ab, ac int32
	var w, aI, r7, aJ, r8, aK, r9, bt, sa, bu, iO, bv, cF, iP, iQ, bw int32
	var cG, sb, cH, bx, cI, cJ, iR, sc, iS, sd, se, sf, cK, B, iT, iU int32
	var sg, iV, iW, sh, iX, si, sj, iY, sk, iZ, sl, L, i0, i1, sm, i2 int32
	var i3, i4, sn, i5, i6, i7, so, sp, aL, i8, i9, sq, ja, jb, cL, sr int32
	var ss, by, jc, jd, je, st, jf, su, jg, cM, sv, bz, sw, sx, jh, ji int32
	var jj, bA, bB, sy, sz, bC, cN, jk, jl, sA, sB, sC, cO, sD, aM, jm int32
	var jn, sE, sF, jo, jp, cP, sG, sH, ad, sI, C, jq, sJ, sK, jr, cQ int32
	var bD, js, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, jt, sW, ju int32
	var sX, jv, sY, sZ, jw, bE, cR, s0, s1, jx, s2, s3, s4, s5, s6, s7 int32
	var s8, s9, jy, ta, D, bF, jz, tb, tc, td, te, tf, tg, th, ti, tj int32
	var tk, tl, jA, tm, jB, tn, N, jC, O, jD, aN, jE, cS, to, jF, tp int32
	var tq, jG, ae, tr, jH, jI, ts, tt, jJ, jK, aO, jL, cT, tu, jM, tv int32
	var tw, jN, cU, tx, jO, jP, af, ty, tz, jQ, tA, tB, tC, cV, tD, jR int32
	var jS, jT, tE, cW, E, jU, jV, tF, jW, jX, tG, jY, tH, tI, jZ, tJ int32
	var j0, tK, j1, cX, tL, tM, e, cY, tN, bG, bH, j2, j3, i, j4, j5 int32
	var tO, j6, j7, cZ, tP, tQ, c0, c1, j8, j9, tR, ka, kb, c2, tS, tT int32
	var am, kc, kd, ke, c3, tU, kf, kg, tV, kh, tW, ki, bI, kj, tX, tY int32
	var tZ, kk, t0, t1, c4, c5, kl, km, t2, t3, t4, kn, ko, kp, t5, kq int32
	var t6, kr, ks, kt, c6, ku, t7, t8, kv, t9, ua, ub, uc, ud, kw, P int32
	var ue, ag, uf, kx, ky, ug, kz, kA, uh, ui, kB, kC, uj, uk, ul, an int32
	var kD, um, un, uo, kE, kF, kG, up, aP, kH, uq, ur, us, ut, uu, uv int32
	var uw, ux, uy, uz, uA, kI, uB, uC, ao, c7, uD, uE, uF, uG, uH, uI int32
	var uJ, uK, uL, uM, uN, c8, uO, kJ, uP, c9, bJ, uQ, uR, uS, uT, uU int32
	var uV, uW, uX, uY, uZ, u0, kK, u1, kL, u2, kM, u3, u4, kN, u5, kO int32
	var f, da, u6 int32
	var u7, u8, u9, kP, kQ, va, vb, vc, vd, kR, kS, ve, vf, kT, kU, vg int64
	var vh, vi, vj, vk, kV, vl, vm, vn, vo, kW, vp, vq, vr int64
	_, _ = r6, sb
	y = l3
	aQ = 0
	kX = m.G0
	c = kX - 304
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(y)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	if bK == aQ {
		goto aQ
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bK)+104))
	*(*int32)(unsafe.Add(a, uint32(bK)+104)) = kZ + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	if bL == 0 {
		aS = db
		F = aR
		goto P
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bL)+104))
	k1 = *(*int32)(unsafe.Add(a, uint32(bL)+108))
	if uint32(k1) <= uint32(k0) {
		dc = aR
		goto aR
	}
	aS = db
	F = aR
P:
	if uint32(aS) < uint32(c) {
		goto aS
	}
	dc = F
aR:
	k2 = 1
	*(*uint8)(unsafe.Add(a, uint32(dc)+72)) = uint8(k2)
	f = 0
b:
	da = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	if da != 0 {
		goto aT
	}
aU:
	m.G0 = c + 304
	m.StepsLeft = b
	return f
aS:
	switch y - 44 {
	case 0:
		goto aV
	default:
	case 8:
		goto aW
	case 11:
		goto aX
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+100))
	if b0 == 0 {
		b2 = aS
		b3 = F
		goto Q
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b0)+104))
	*(*int32)(unsafe.Add(a, uint32(b0)+104)) = mJ + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)+100))
	if b1 == 0 {
		b2 = eE
		b3 = aX
		goto Q
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	mL = *(*int32)(unsafe.Add(a, uint32(b1)+108))
	if uint32(mL) <= uint32(mK) {
		eF = aX
		goto aY
	}
	b2 = eE
	b3 = aX
Q:
	if uint32(b2) < uint32(c) {
		goto aZ
	}
	eF = b3
aY:
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(eF)+72)) = uint8(mM)
	e = 0
a:
	cY = *(*int32)(unsafe.Add(a, uint32(F)+100))
	if cY != 0 {
		goto a0
	}
a1:
	if e != 0 {
		bG = e
		goto o
	}
	f = 0
	goto b
aQ:
	kY = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	aS = kY
	F = ap
	goto P
o:
	bH = l0 + 624
	j2 = l0 + 936
	j3 = c + 297
	i = bG
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if j4 != 0 {
		goto a2
	}
	cZ = 0
	m.StepsLeft = b - 1
	tP = Fn3341(m, j2, c+263, cZ)
	a = m.M
	b = m.StepsLeft
	if tP == cZ {
		f = cZ
		goto b
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+263)))
	c0 = tQ
a3:
	c1 = c0 & 255
	switch c1 {
	case 0:
		goto a4
	default:
	case 8:
		goto a5
	case 11:
		goto a6
	}
	kD = base.B2i32(c1 == 15)
	if base.B2i32(l4&kD == 0)&base.B2i32(c0&254 != 22) != 0 {
		goto a7
	}
	if i == 35 {
		goto a8
	}
	m.StepsLeft = b - 1
	kL = Fn2828(m, l0, c1, i, l1, l5)
	a = m.M
	b = m.StepsLeft
	if kL != 0 {
		i = kL
		goto g
	}
	f = 0
	goto b
i:
	bG = 1
	goto o
aW:
	u = l0 + 936
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dL != 0 {
		goto a9
	}
	dP = 0
	m.StepsLeft = b - 1
	lL = Fn3341(m, u, c+272, dP)
	a = m.M
	b = m.StepsLeft
	if lL == dP {
		goto e
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	bP = lM
ba:
	if bP&255 != 8 {
		aW = bP
		bS = 1
		goto A
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dQ != 0 {
		goto bb
	}
	dU = 0
	m.StepsLeft = b - 1
	lO = Fn3341(m, u, c+272, dU)
	a = m.M
	b = m.StepsLeft
	if lO == dU {
		goto e
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	dV = lP
bc:
	if dV&255 == 64 {
		goto bd
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+4))
	m.StepsLeft = b - 1
	lX = m.T0[lW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(lX)+29)))
	if lY&2 != 0 {
		goto be
	}
bf:
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	m.StepsLeft = b - 1
	l8 = m.T0[l7].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+29)))
	if l9&4 != 0 {
		goto bg
	}
bh:
	if uint32(bQ) <= 125 {
		goto bi
	}
	dX = 8573029
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dX
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+256, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = dI
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	lz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz)+4)))
	if lA&7 != 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aV)+96))
	if dJ != lB {
		goto B
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+460))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+32))
	if lE != 0 {
		goto B
	}
	bG = 35
	goto o
aV:
	aT = l0 + 936
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+k3<<5+628)))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if de != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	k5 = Fn3341(m, aT, c+272, 1)
	a = m.M
	b = m.StepsLeft
	if k5 == 0 {
		goto R
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	di = k6
bl:
	if di&255 != 8 {
		goto bm
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dj != 0 {
		goto bn
	}
	dn = 0
	m.StepsLeft = b - 1
	k8 = Fn3341(m, aT, c+272, dn)
	a = m.M
	b = m.StepsLeft
	if k8 == dn {
		goto R
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	do = k9
bo:
	bM = do & 255
	if bM != 69 {
		goto bp
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(lb)+33)))
	if lc&1 == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871017
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	ld = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ld)+4)))
	if le&7 != 0 {
		goto S
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aq)+96))
	if dr != lf {
		goto S
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+460))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+32))
	if li == 0 {
		goto i
	}
S:
	lj = *(*int32)(unsafe.Add(a, uint32(dr)+24))
	lk = *(*int32)(unsafe.Add(a, uint32(aq)+160))
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ln
	u7 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = u7
	m.StepsLeft = b - 1
	lo = Fn3150(m, lm, ll, 536871017, 0, lk, lj, c+192)
	a = m.M
	b = m.StepsLeft
	if lo != 0 {
		goto i
	}
R:
	f = 0
	goto b
bm:
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0+lp<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(ds)
	aU = 0
	m.StepsLeft = b - 1
	lq = Fn2825(m, l0, l1, 1, ds, aU, aU)
	a = m.M
	b = m.StepsLeft
	if lq == aU {
		f = aU
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dt != 0 {
		goto br
	}
	dw = c + 288
	bN = 0
	m.StepsLeft = b - 1
	ls = Fn3341(m, aT, dw, bN)
	a = m.M
	b = m.StepsLeft
	if ls == bN {
		f = bN
		goto b
	}
	dx = dw
bs:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if lt == 10 {
		goto bt
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dA = 1
	dB = dz + dA
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dC - dA) & 3
	if dB != 0 {
		goto bu
	}
	bO = 0
	dE = c + 288
	m.StepsLeft = b - 1
	lu = Fn3341(m, aT, dE, bO)
	a = m.M
	b = m.StepsLeft
	if lu == bO {
		f = bO
		goto b
	}
	dF = dE
bv:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if lv != 15 {
		goto bw
	}
	dH = 0
	m.StepsLeft = b - 1
	ly = Fn2827(m, l0, l1, c+288, dH)
	a = m.M
	b = m.StepsLeft
	if ly != 0 {
		goto i
	}
	f = dH
	goto b
bk:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = de - df
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dg = (k4 + df) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dg
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dg<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(dh)
	di = dh
	goto bl
bn:
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dj - dk
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dl = (k7 + dk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dl<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(dm)
	do = dm
	goto bo
bp:
	if uint32(bM) <= 125 {
		goto bx
	}
	dp = 8573029
by:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = dp
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8424571
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+208, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
bx:
	la = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[0])))
	dp = la
	goto by
bq:
	dq = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, dd, 314, dq)
	a = m.M
	b = m.StepsLeft
	f = dq
	goto b
br:
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dt - du
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dv = (lr + du) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dv
	dx = l0 + dv<<5 + 624
	goto bs
bt:
	dy = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, dd, 315, dy)
	a = m.M
	b = m.StepsLeft
	f = dy
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dz
	dD = dC & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dD
	dF = l0 + dD<<5 + 624
	goto bv
bw:
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lw + dG
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (lx - dG) & 3
	goto i
B:
	lF = *(*int32)(unsafe.Add(a, uint32(dJ)+24))
	lG = *(*int32)(unsafe.Add(a, uint32(aV)+160))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = lI
	u8 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = u8
	dK = 0
	m.StepsLeft = b - 1
	lJ = Fn3150(m, lH, F, 536871021, dK, lG, lF, c+224)
	a = m.M
	b = m.StepsLeft
	if lJ == dK {
		f = dI
		goto b
	}
	bG = 35
	goto o
e:
	f = 0
	goto b
a9:
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dL - dM
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dN = (lK + dM) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dN<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(dO)
	bP = dO
	goto ba
A:
	d3 = 0
	if base.B2i32(l4 == d3)|base.B2i32(aW&255 != 15) == d3 {
		goto bz
	}
	eC = aW & 255
	if uint32(eC) <= 125 {
		goto bA
	}
	eD = 8573029
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = eD
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+240, 1)
	a = m.M
	b = m.StepsLeft
	goto e
bb:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dQ - dR
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dS = (lN + dR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dS<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(dT)
	dV = dT
	goto bc
bd:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+5)))
	if lS&2 != 0 {
		goto i
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lU = *(*int32)(unsafe.Add(a, uint32(l0+628+lT<<5)))
	dW = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, lU, 231, dW)
	a = m.M
	b = m.StepsLeft
	f = dW
	goto b
T:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dY != 0 {
		goto bC
	}
	d2 = 0
	m.StepsLeft = b - 1
	mc = Fn3341(m, u, c+272, d2)
	a = m.M
	b = m.StepsLeft
	if mc == d2 {
		goto e
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	aW = md
	bS = bR
	goto A
be:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if lZ == 68 {
		bR = 0
		goto T
	}
	goto bf
bg:
	if bQ == 60 {
		bR = 2
		goto T
	}
	goto bh
bi:
	ma = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[0])))
	dX = ma
	goto bj
bC:
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dY - dZ
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d0 = (mb + dZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d0
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(d1)
	aW = d1
	bS = bR
	goto A
bz:
	bT = 0
	m.StepsLeft = b - 1
	me = Fn2781(m, l0, bT, l1, 1, bT)
	a = m.M
	b = m.StepsLeft
	if me == bT {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d4 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	mf = Fn3341(m, u, c+272, 1)
	a = m.M
	b = m.StepsLeft
	if mf == 0 {
		goto e
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	d7 = 1
	d8 = mg + d7
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d8
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d9 = (mh - d7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d9
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	ea = d9
	bU = d8
	eb = mi
bE:
	if base.B2i32(bS == 0)|base.B2i32(eb&255 != 3) != 0 {
		goto C
	}
	if bU != 0 {
		goto bF
	}
	ef = c + 288
	m.StepsLeft = b - 1
	mj = Fn3341(m, u, ef, 1)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if mj == 0 {
		bW = eg
		goto U
	}
	bV = eg
	eh = ef
bG:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if mk == 3 {
		bW = bV
		goto U
	}
	ei = 1
	ej = bV + ei
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ej
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ml - ei) & 3
	bW = ej
U:
	if bW != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	mn = Fn3341(m, u, c+272, 1)
	a = m.M
	b = m.StepsLeft
	if mn == 0 {
		goto e
	}
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	el = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mo + el
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mp - el) & 3
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	em = mq
bI:
	if em&255 == 16 {
		goto C
	}
	bX = 0
	m.StepsLeft = b - 1
	mr = Fn2781(m, l0, bX, l1, 1, bX)
	a = m.M
	b = m.StepsLeft
	if mr == bX {
		goto e
	}
	en = c + 272
	Q = u - 936
	ms = *(*int32)(unsafe.Add(a, uint32(Q)+756))
	if ms != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	mv = Fn3341(m, u, en, 1)
	a = m.M
	b = m.StepsLeft
	if mv != 0 {
		goto bK
	}
	ep = 0
bL:
	eq = ep
bM:
	if eq == 0 {
		goto e
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if my != 3 {
		goto C
	}
	mz = m.G0
	bZ = mz - 16
	m.G0 = bZ
	z = u - 936
	er = *(*int32)(unsafe.Add(a, uint32(z)+756))
	if er != 0 {
		goto bN
	}
	eu = bZ + 15
	m.StepsLeft = b - 1
	mB = Fn3341(m, u, eu, 1)
	a = m.M
	b = m.StepsLeft
	if mB == 0 {
		goto V
	}
	ev = eu
bO:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if mC == 3 {
		goto V
	}
	mD = *(*int32)(unsafe.Add(a, uint32(z)+756))
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(z)+756)) = mD + ew
	mE = *(*int32)(unsafe.Add(a, uint32(z)+752))
	*(*int32)(unsafe.Add(a, uint32(z)+752)) = (mE - ew) & 3
V:
	m.G0 = bZ + 16
C:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ex != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	mG = Fn3341(m, u, c+288, 2)
	a = m.M
	b = m.StepsLeft
	if mG == 0 {
		goto e
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	eB = mH
bQ:
	if eB&255 == 16 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
bD:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(d5+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(d6)
	ea = d5
	bU = d4
	eb = d6
	goto bE
bF:
	ec = 1
	ed = bU - ec
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ed
	ee = (ea + ec) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ee
	bV = ed
	eh = l0 + ee<<5 + 624
	goto bG
bH:
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(mm+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(ek)
	em = ek
	goto bI
bJ:
	mt = *(*int32)(unsafe.Add(a, uint32(Q)+752))
	eo = 1
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+(mt+eo)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(mu)
	eq = eo
	goto bM
bK:
	mw = *(*int32)(unsafe.Add(a, uint32(Q)+756))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+756)) = mw + bY
	mx = *(*int32)(unsafe.Add(a, uint32(Q)+752))
	*(*int32)(unsafe.Add(a, uint32(Q)+752)) = (mx - bY) & 3
	ep = bY
	goto bL
bN:
	es = 1
	*(*int32)(unsafe.Add(a, uint32(z)+756)) = er - es
	mA = *(*int32)(unsafe.Add(a, uint32(z)+752))
	et = (mA + es) & 3
	*(*int32)(unsafe.Add(a, uint32(z)+752)) = et
	ev = z + et<<5 + 624
	goto bO
bP:
	ey = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ex - ey
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ez = (mF + ey) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ez<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(eA)
	eB = eA
	goto bQ
bA:
	mI = *(*int32)(unsafe.Add(a, uint32(eC<<2)+uint32(_consts[0])))
	eD = mI
	goto bB
aZ:
	b4 = 1
	switch y - 9 {
	case 0:
		goto bR
	default:
	case 2:
		goto bS
	case 4:
		goto bT
	case 6:
		goto bU
	case 10, 12, 16, 17, 18:
		e = b4
		goto a
	case 11:
		goto bV
	case 13:
		goto bW
	case 14:
		goto bX
	case 15:
		goto bY
	case 19:
		goto bZ
	case 20:
		goto b0
	case 44:
		goto b1
	}
	if base.B2i32(y == 17)|base.B2i32(uint32((y-56)&255) < 16) == 0 {
		goto b2
	}
	if y != 57 {
		goto p
	}
	cw = l0 + 624
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	is = cw + rO<<5
	aD = l0 + 936
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if rP == 0 {
		goto W
	}
	it = c + 288
	cx = l0 + 88
	iu = *(*int32)(unsafe.Add(a, uint32(is)+8))
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	iv = 0
	rR = *(*int32)(unsafe.Add(a, uint32(cx)+528))
	bn = rQ - rR
	iw = bn + 1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(iw) < uint32(cy) {
		goto b3
	}
	iz = iv
	iA = iv
b4:
	*(*uint8)(unsafe.Add(a, uint32(it)+1)) = uint8(iA)
	*(*uint8)(unsafe.Add(a, uint32(it))) = uint8(iz)
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+289)))
	if rU == 0 {
		goto b5
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if rV == 0 {
		goto W
	}
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(cw+(rW+1)&3<<5))))
	iS = rX
b6:
	if iS&255 != 29 {
		goto p
	}
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	se = *(*int32)(unsafe.Add(a, uint32(l0+sd<<5+628)))
	sf = m.G0
	cK = sf - 16
	m.G0 = cK
	B = aD - 936
	iT = *(*int32)(unsafe.Add(a, uint32(B)+756))
	if iT != 0 {
		goto b7
	}
	iW = cK + 15
	m.StepsLeft = b - 1
	sh = Fn3341(m, aD, iW, 0)
	a = m.M
	b = m.StepsLeft
	if sh == 0 {
		goto X
	}
	iX = iW
b8:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	if si == 29 {
		goto X
	}
	sj = *(*int32)(unsafe.Add(a, uint32(B)+756))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(B)+756)) = sj + iY
	sk = *(*int32)(unsafe.Add(a, uint32(B)+752))
	*(*int32)(unsafe.Add(a, uint32(B)+752)) = (sk - iY) & 3
X:
	m.G0 = cK + 16
	iZ = 1
	sl = m.G0
	L = sl - 16
	m.G0 = L
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	i1 = int32(uint32(i0)>>(uint(iZ)%32)) & 3
	if i1 != 2 {
		goto b9
	}
ca:
	i2 = l0 + 936
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if i3 != 0 {
		goto cb
	}
	i7 = 0
	m.StepsLeft = b - 1
	so = Fn3341(m, i2, L+15, i7)
	a = m.M
	b = m.StepsLeft
	if so == i7 {
		bz = 0
		goto D
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+15)))
	aL = sp
cc:
	if aL != 101 {
		by = aL
		goto Y
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if i8 != 0 {
		goto cd
	}
	cL = 0
	m.StepsLeft = b - 1
	sr = Fn3341(m, i2, L+15, cL)
	a = m.M
	b = m.StepsLeft
	if sr == cL {
		bz = cL
		goto D
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(L)+15)))
	by = ss
Y:
	jc = base.B2i32(aL == 101)
	if uint32((by-56)&255) < 16 {
		goto Z
	}
	jd = by & 255
	if uint32(jd-73) < 6 {
		goto Z
	}
	if jd != 17 {
		goto ce
	}
Z:
	m.StepsLeft = b - 1
	je = Fn2681(m, l0, jc)
	a = m.M
	b = m.StepsLeft
	if je != 0 {
		jg = je
		goto aa
	}
	bz = 0
D:
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	sx = sw&249 | i1<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(sx)
	m.G0 = L + 16
	e = bz
	goto a
bR:
	if l2 != 0 {
		goto cf
	}
	N = 0
	jC = 936
	O = l0 + jC
	jD = c + 288
	aN = O - jC
	jE = *(*int32)(unsafe.Add(a, uint32(aN)+756))
	if jE != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	tq = Fn3341(m, O, jD, N)
	a = m.M
	b = m.StepsLeft
	jG = tq
ch:
	if jG == 0 {
		e = N
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	switch ae - 11 {
	case 0, 2:
		goto ci
	default:
	}
	if base.B2i32(uint32((ae-56)&255) < 16)|base.B2i32(uint32(ae-73) < 6)|base.B2i32(ae == 17) != 0 {
		goto ab
	}
	if uint32(ae) <= 125 {
		goto cj
	}
	jH = 8573029
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = jH
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8511477
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+160, 1)
	a = m.M
	b = m.StepsLeft
	e = N
	goto a
bZ:
	s7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+8))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8)+32)))
	if s9&254 != 2 {
		e = b4
		goto a
	}
	jy = 0
	ta = m.G0
	D = ta - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = jy
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	tb = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(tb)+4)))
	if tc&7 != 0 {
		goto ac
	}
	td = *(*int32)(unsafe.Add(a, uint32(bF)+96))
	if jz != td {
		goto ac
	}
	te = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tf = *(*int32)(unsafe.Add(a, uint32(te)+460))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+32))
	if tg == 0 {
		goto cl
	}
ac:
	th = *(*int32)(unsafe.Add(a, uint32(jz)+24))
	ti = *(*int32)(unsafe.Add(a, uint32(bF)+160))
	tj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tl = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = tl
	vo = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = vo
	jA = 0
	m.StepsLeft = b - 1
	tm = Fn3150(m, tk, tj, 536871021, jA, ti, th, D)
	a = m.M
	b = m.StepsLeft
	if tm == jA {
		jB = jy
		goto cm
	}
cl:
	jB = 15
cm:
	m.G0 = D + 32
	if jB != 0 {
		e = b4
		goto a
	}
	e = 0
	goto a
bY:
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jv = l0 + sX<<5
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+640)))
	sZ = *(*int32)(unsafe.Add(a, uint32(jv)+628))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 1
	jw = 940
	m.StepsLeft = b - 1
	Fn11130(m, l0+jw, sZ, c+284, c+280, jw, 852)
	a = m.M
	b = m.StepsLeft
	bE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+277)) = uint16(bE)
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+276)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(c)+279)) = uint8(bE)
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = s0
	*(*uint16)(unsafe.Add(a, uint32(c)+269)) = uint16(bE)
	*(*uint8)(unsafe.Add(a, uint32(c)+268)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(bE)
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = s1
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = jx
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = jx + s2<<(uint(cR)%32)
	s3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+92))
	vm = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = vn
	m.StepsLeft = b - 1
	s6 = Fn3873(m, s3, s5, l0+24, c+288, sY, c+120, c+112)
	a = m.M
	b = m.StepsLeft
	e = s6
	goto a
bV:
	rL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iq = l0 + rL<<5
	rM = *(*int32)(unsafe.Add(a, uint32(iq+640)))
	vk = *(*int64)(unsafe.Add(a, uint32(iq+628)))
	*(*int64)(unsafe.Add(a, uint32(l0)+924)) = vk
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = rM
	e = 32
	goto a
bX:
	ip = 936
	m.StepsLeft = b - 1
	rK = Fn11115(m, l0+ip, ip)
	a = m.M
	b = m.StepsLeft
	e = rK
	goto a
bW:
	ij = 936
	al = l0 + ij
	m.StepsLeft = b - 1
	rC = Fn11115(m, al, ij)
	a = m.M
	b = m.StepsLeft
	if rC == 0 {
		goto cn
	}
	bm = al - 936
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	m.StepsLeft = b - 1
	rD = Fn2780(m, l0, K, l1, 1, K)
	a = m.M
	b = m.StepsLeft
	if rD == K {
		e = K
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bm)+756))
	if ik != 0 {
		goto cp
	}
	m.StepsLeft = b - 1
	rF = Fn3341(m, al, c+288, 1)
	a = m.M
	b = m.StepsLeft
	if rF == 0 {
		e = K
		goto a
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	io = rG
cq:
	if io&255 != 14 {
		goto cr
	}
	m.StepsLeft = b - 1
	rH = Fn3343(m, al, 96, c+272)
	a = m.M
	b = m.StepsLeft
	if rH == 0 {
		e = K
		goto a
	}
	m.StepsLeft = b - 1
	rI = Fn11115(m, al, 936)
	a = m.M
	b = m.StepsLeft
	if rI == 0 {
		e = K
		goto a
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if rJ == 22 {
		goto co
	}
	e = 1
	goto a
bU:
	aA = l0 + 936
	re = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if re != 0 {
		goto cs
	}
	hV = 0
	m.StepsLeft = b - 1
	rg = Fn3341(m, aA, c+288, 1)
	a = m.M
	b = m.StepsLeft
	if rg == hV {
		e = hV
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = rh + hW
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ri - hW) & 3
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	hX = rj
ct:
	if hX&255 == 16 {
		goto cu
	}
	aB = 0
	m.StepsLeft = b - 1
	cu = Fn2780(m, l0, aB, l1, aB, l5)
	a = m.M
	b = m.StepsLeft
	if cu == aB {
		e = aB
		goto a
	}
	ia = 16
	ry = m.G0
	aC = ry - ia
	m.G0 = aC
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ib != 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	rA = Fn3341(m, l0+936, aC+15, 2)
	a = m.M
	b = m.StepsLeft
	if rA == 0 {
		goto cw
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+15)))
	ig = rB
cx:
	if ia == ig {
		goto cy
	}
	ih = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 272, ih)
	a = m.M
	b = m.StepsLeft
	cv = ih
ad:
	m.G0 = aC + 16
	if cv == 0 {
		e = aB
		goto a
	}
	switch cu - 19 {
	case 0:
		goto cz
	default:
	case 11:
		ii = 28
		goto ae
	case 12:
		goto cA
	case 13, 14, 15:
		goto cB
	}
	bl = cu
E:
	e = bl
	goto a
bT:
	ot = m.G0
	d = ot - 128
	m.G0 = d
	x = l0 + 628
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	vd = *(*int64)(unsafe.Add(a, uint32(x+ou<<5)))
	f4 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+118)) = uint16(f4)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = f4
	f5 = l0 + 640
	I = l0 + 624
	T = l0 + 936
	k = aQ
	j = aQ
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if f6 != 0 {
		goto cC
	}
	f9 = 0
	m.StepsLeft = b - 1
	ov = Fn3341(m, T, d+111, f9)
	a = m.M
	b = m.StepsLeft
	if ov == f9 {
		goto c
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ga = 1
	gb = ow + ga
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gb
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gc = (ox - ga) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gc
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	ca = gc
	a4 = gb
	gd = oy
cD:
	switch gd&255 - 9 {
	case 0:
		goto cE
	default:
	case 5:
		hP = ca
		cr = a4
		goto cF
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aw = *(*int32)(unsafe.Add(a, uint32(x+(o4<<5+32)&96)))
	gA = 0
	m.StepsLeft = b - 1
	o5 = Fn2812(m, l0, l1, gA, d+118, d+68, d+112)
	a = m.M
	b = m.StepsLeft
	if o5 == gA {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch U {
	case 0:
		goto cG
	case 1:
		goto cH
	case 2:
		goto cI
	default:
	}
	he = 0
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(I+p4<<5))))
	if p5 == 12 {
		bf = he
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if cl == 0 {
		bf = he
		goto F
	}
	if 1 < uint32(U-3) {
		goto cJ
	}
	az = 0
	p6 = m.G0
	h = p6 - 128
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = az
	*(*uint8)(unsafe.Add(a, uint32(h)+124)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(h)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 25954156
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p7
	cm = h + 36
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cm
	if U == 4 {
		goto cK
	}
	m.StepsLeft = b - 1
	p9 = Fn1158(m, h+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if p9 == 0 {
		aj = az
		goto r
	}
cL:
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	qb = Fn3185(m, qa+240, h+12, cl)
	a = m.M
	b = m.StepsLeft
	if qb == 0 {
		aj = az
		goto r
	}
	hf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+124)))
	if hf == be {
		aj = 536871024
		goto r
	}
	hg = hf - be
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hh = qc + 240
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	qd = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if qd == 1 {
		goto cM
	}
	m.StepsLeft = b - 1
	qf = Fn3179(m, hh, hi, hj+be<<1, hg)
	a = m.M
	b = m.StepsLeft
	hk = qf
cN:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+124)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = qg
	aj = hk
r:
	qh = *(*int32)(unsafe.Add(a, uint32(h)+116))
	switch qh - 1 {
	case 0:
		goto cO
	case 1:
		goto cP
	default:
	}
G:
	m.G0 = h + 128
	if aj == 0 {
		goto c
	}
	bf = aj
F:
	ho = U - 3
	if 8 <= uint32(ho) {
		goto cQ
	}
	cn = 0
	hp = base.B2i32(U == 6) | base.B2i32(U == 8)
	m.StepsLeft = b - 1
	qi = Fn2807(m, l0, 10, aw, cn, hp, bf, base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272))>>(uint(base.I64_extend_i32_u(ho<<3))%64)))&15, hp, base.B2i32(uint32(U-7) < 2), cn)
	a = m.M
	b = m.StepsLeft
	if qi == cn {
		goto c
	}
	if l5 == 0 {
		l = k
		n = j
		goto d
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if qj == 1 {
		l = k
		n = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
cR:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	l = k
	n = j
d:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hH != 0 {
		goto cS
	}
	hK = d + 80
	m.StepsLeft = b - 1
	q5 = Fn3341(m, T, hK, 2)
	a = m.M
	b = m.StepsLeft
	if q5 == 0 {
		goto c
	}
	hL = hK
cT:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	if q6 == 3 {
		goto cU
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hM = 1
	hN = q7 + hM
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hN
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hO = (q8 - hM) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hO
	hP = hO
	cr = hN
cF:
	if cr == 0 {
		goto cV
	}
	hQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cr - hQ
	hR = (hP + hQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hR
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(I+hR<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(hS)
	hT = hS
cW:
	if hT == 14 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 195, 192, base.I32_wrap_i64(vd), 1028)
	a = m.M
	b = m.StepsLeft
cY:
	ak = 0
j:
	m.G0 = d + 128
	e = ak
	goto a
bS:
	q = m.G0
	g = q + -64
	m.G0 = g
	eY = l0 + 628
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	u9 = *(*int64)(unsafe.Add(a, uint32(eY+m3<<5)))
	H = l0 + 936
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eZ != 0 {
		goto cZ
	}
	m.StepsLeft = b - 1
	m5 = Fn3341(m, H, q+-9, 1)
	a = m.M
	b = m.StepsLeft
	if m5 == 0 {
		au = aQ
		goto s
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+55)))
	e3 = m6
c0:
	e4 = 30
	if e3&255 == 12 {
		au = e4
		goto s
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = m7 + e5
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (m8 - e5) & 3
	e6 = l0 + 628
	as = l0 + 624
	e7 = 268435453
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e8 != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	m9 = Fn3341(m, H, q+-10, 1)
	a = m.M
	b = m.StepsLeft
	if m9 == 0 {
		goto f
	}
	na = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fb = 1
	fc = na + fb
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fc
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fd = (nb - fb) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fd
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	R = fc
	at = fd
	fe = nc
c3:
	switch fe&255 - 3 {
	case 0:
		goto c4
	default:
	case 6:
		goto c5
	case 9:
		b9 = R
		fX = at
		goto c6
	}
	if R == 0 {
		goto c7
	}
	fG = at
c8:
	kQ = *(*int64)(unsafe.Add(a, uint32(e6+(fG<<5+32)&96)))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l0
	m.StepsLeft = b - 1
	S = Fn2781(m, l0, a2, l1, 1, q+-40)
	a = m.M
	b = m.StepsLeft
	if S == a2 {
		goto f
	}
	if S == 33 {
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = kQ
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = kQ
	r = q + -40
	if S == 27 {
		goto da
	}
db:
	if (S-21)&-7 != 0 {
		goto dc
	}
	fI = 0
dd:
	if fI == 0 {
		goto de
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if n3 != 1 {
		goto af
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if n4 == 1 {
		goto af
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = n7
af:
	n8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if n8 != 1 {
		goto ag
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if n9 == 1 {
		goto ag
	}
	oa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = oc
ag:
	od = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if od == 1 {
		goto k
	}
	if uint32(S-15) <= 4 {
		goto df
	}
	fN = S & -2
	if fN == 30 {
		goto k
	}
	oi = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = oi
	if base.B2i32(fN != 28)|0 == 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
k:
	a3 = 1
H:
	if a3 == 0 {
		goto f
	}
l:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fP != 0 {
		goto dh
	}
	fS = q + -40
	m.StepsLeft = b - 1
	ok = Fn3341(m, H, fS, 1)
	a = m.M
	b = m.StepsLeft
	if ok == 0 {
		goto f
	}
	fT = fS
di:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if ol == 3 {
		goto dj
	}
	om = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fU = 1
	fV = om + fU
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fV
	on = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fW = (on - fU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fW
	b9 = fV
	fX = fW
c6:
	if b9 == 0 {
		goto dk
	}
	fY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b9 - fY
	fZ = (fX + fY) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fZ
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(as+fZ<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(f0)
	f3 = f0
dl:
	if f3&255 == 12 {
		au = e4
		goto s
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 180, 182, base.I32_wrap_i64(u9), 1028)
	a = m.M
	b = m.StepsLeft
f:
	au = 0
s:
	m.G0 = g - -64
	e = au
	goto a
b1:
	m.StepsLeft = b - 1
	m2 = Fn2802(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	e = m2
	goto a
b0:
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mO = *(*int32)(unsafe.Add(a, uint32(l0+mN<<5+628)))
	eG = 0
	mP = m.G0
	G = mP - 16
	m.G0 = G
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	eI = int32(uint32(eH)>>1) & 3
	if eI != 2 {
		goto dm
	}
dn:
	eJ = l0 + 936
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eK != 0 {
		goto do
	}
	eO = 0
	m.StepsLeft = b - 1
	mS = Fn3341(m, eJ, G+15, eO)
	a = m.M
	b = m.StepsLeft
	if mS == eO {
		aZ = eG
		goto I
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	ar = mT
dp:
	if ar != 101 {
		aY = ar
		goto ah
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eP != 0 {
		goto dq
	}
	b5 = 0
	m.StepsLeft = b - 1
	mV = Fn3341(m, eJ, G+15, b5)
	a = m.M
	b = m.StepsLeft
	if mV == b5 {
		aZ = b5
		goto I
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	aY = mW
ah:
	eT = base.B2i32(ar == 101)
	if uint32((aY-56)&255) < 16 {
		goto ai
	}
	eU = aY & 255
	if uint32(eU-73) < 6 {
		goto ai
	}
	if eU != 17 {
		goto dr
	}
ai:
	m.StepsLeft = b - 1
	eV = Fn2681(m, l0, eT)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		eX = eV
		goto aj
	}
	aZ = 0
I:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	m1 = m0&249 | eI<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(m1)
	m.G0 = G + 16
	e = aZ
	goto a
dm:
	mQ = eH&249 | 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(mQ)
	goto dn
do:
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eK - eL
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eM = (mR + eL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eM
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eM<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(eN)
	ar = eN
	goto dp
dq:
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eP - eQ
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eR = (mU + eQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eR
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eR<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(eS)
	aY = eS
	goto ah
aj:
	b6 = 0
	m.StepsLeft = b - 1
	mZ = Fn2807(m, l0, 10, mO, b6, eT, eX, b6, base.B2i32(ar == 101), eG, b6)
	a = m.M
	b = m.StepsLeft
	aZ = mZ
	goto I
dr:
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mX + eW
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mY - eW) & 3
	eX = 0
	goto aj
cZ:
	e0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eZ - e0
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e1 = (m4 + e0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e1<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+55)) = uint8(e2)
	e3 = e2
	goto c0
dk:
	m.StepsLeft = b - 1
	or = Fn3341(m, H, q+-40, 2)
	a = m.M
	b = m.StepsLeft
	if or == 0 {
		goto f
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	f3 = os
	goto dl
ds:
	f2 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, f2, 1)
	a = m.M
	b = m.StepsLeft
	au = f2
	goto s
c2:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(as+(e9+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+54)) = uint8(fa)
	R = e8
	at = e9
	fe = fa
	goto c3
h:
	f1 = e7 - 1
	if f1 != 0 {
		e7 = f1
		goto c1
	}
	goto ds
dj:
	if l5 == 0 {
		goto h
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	if oo != 9 {
		goto h
	}
	op = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if op == 1 {
		goto h
	}
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	vc = *(*int64)(unsafe.Add(a, uint32(eY+oq<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(vc)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	goto h
c5:
	if R != 0 {
		goto dt
	}
	fn = q + -40
	m.StepsLeft = b - 1
	nh = Fn3341(m, H, fn, 1)
	a = m.M
	b = m.StepsLeft
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if nh == 0 {
		b8 = fo
		goto ak
	}
	b7 = fo
	fp = fn
du:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if ni == 9 {
		b8 = b7
		goto ak
	}
	fq = 1
	fr = b7 + fq
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fr
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (nj - fq) & 3
	b8 = fr
ak:
	if b8 != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	nl = Fn3341(m, H, q+-40, 1)
	a = m.M
	b = m.StepsLeft
	if nl == 0 {
		goto f
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nm + fs
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ft = (nn - fs) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ft
	fu = ft
dw:
	kP = *(*int64)(unsafe.Add(a, uint32(e6+(fu<<5+32)&96)))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l0
	o = q + -40
	m.StepsLeft = b - 1
	ah = Fn2781(m, l0, a0, l1, 1, o)
	a = m.M
	b = m.StepsLeft
	if ah == a0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kP
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = kP
	fv = q + -56
	if ah == 27 {
		goto dx
	}
dy:
	if (ah-21)&-7 != 0 {
		goto dz
	}
	fx = 0
dA:
	if fx == 0 {
		goto dB
	}
	nv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if nv != 1 {
		goto al
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if nw == 1 {
		goto al
	}
	nx = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = nz
al:
	nA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if nA != 1 {
		goto am
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if nB == 1 {
		goto am
	}
	nC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = nE
am:
	nF = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if nF == 1 {
		goto m
	}
	if uint32(ah-15) <= 4 {
		goto dC
	}
	fC = ah & -2
	if fC == 30 {
		goto m
	}
	nK = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = nK
	if base.B2i32(fC != 28)|0 == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
m:
	a1 = 1
J:
	if a1 != 0 {
		goto l
	}
	goto f
c4:
	if R != 0 {
		goto dE
	}
	fh = q + -40
	m.StepsLeft = b - 1
	nd = Fn3341(m, H, fh, 1)
	a = m.M
	b = m.StepsLeft
	if nd == 0 {
		goto h
	}
	fi = fh
dF:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if ne == 3 {
		goto h
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nf + fj
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ng - fj) & 3
	goto h
dE:
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = R - ff
	fg = (at + ff) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fg
	fi = as + fg<<5
	goto dF
dt:
	fk = 1
	fl = R - fk
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fl
	fm = (at + fk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fm
	b7 = fl
	fp = as + fm<<5
	goto du
dv:
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fu = nk
	goto dw
dx:
	no = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(no)+8))
	np = int32(*(*uint16)(unsafe.Add(a, uint32(fw)+33)))
	nq = np & 65023
	*(*uint16)(unsafe.Add(a, uint32(fw)+33)) = uint16(nq)
	goto dy
dz:
	fx = l5
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	nr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if nr != 1 {
		goto m
	}
	ns = *(*int32)(unsafe.Add(a, uint32(o)))
	nt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fy = 0
	m.StepsLeft = b - 1
	Fn2623(m, ns, nt, nu, fy)
	a = m.M
	b = m.StepsLeft
	a1 = fy
	goto J
dC:
	nG = *(*int32)(unsafe.Add(a, uint32(fv)))
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+5)))
	if nI&1 == 0 {
		goto dG
	}
dH:
	switch ah - 16 {
	case 0:
		fA = 172
		goto an
	default:
		goto m
	case 2:
		goto dI
	}
dG:
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(fz)+33)))
	if nJ&64 == 0 {
		goto m
	}
	goto dH
an:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = fA
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = nG
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = fB
	a1 = fB
	goto J
dI:
	fA = 173
	goto an
dD:
	fD = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = fD
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	a1 = fD
	goto J
c7:
	m.StepsLeft = b - 1
	nL = Fn3341(m, H, q+-40, 1)
	a = m.M
	b = m.StepsLeft
	if nL == 0 {
		goto f
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nM + fE
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fF = (nN - fE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fF
	fG = fF
	goto c8
c9:
	if l5 == 0 {
		goto dJ
	}
	nS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if nS != 1 {
		goto ao
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if nT == 1 {
		goto ao
	}
	va = *(*int64)(unsafe.Add(a, uint32(g)+44))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = va
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
ao:
	nU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if nU != 1 {
		goto l
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if nV == 1 {
		goto l
	}
	vb = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = vb
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
	goto l
dJ:
	nO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if nO != 1 {
		goto l
	}
	nP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	nQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	nR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	Fn2623(m, nP, nQ, nR, 0)
	a = m.M
	b = m.StepsLeft
	goto f
da:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(nW)+8))
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(fH)+33)))
	nY = nX & 65023
	*(*uint16)(unsafe.Add(a, uint32(fH)+33)) = uint16(nY)
	goto db
dc:
	fI = l5
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if nZ != 1 {
		goto k
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(r)))
	n1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fJ = 0
	m.StepsLeft = b - 1
	Fn2623(m, n0, n1, n2, fJ)
	a = m.M
	b = m.StepsLeft
	a3 = fJ
	goto H
df:
	oe = *(*int32)(unsafe.Add(a, uint32(g)))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(of)+8))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+5)))
	if og&1 == 0 {
		goto dK
	}
dL:
	switch S - 16 {
	case 0:
		fL = 172
		goto ap
	default:
		goto k
	case 2:
		goto dM
	}
dK:
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(fK)+33)))
	if oh&64 == 0 {
		goto k
	}
	goto dL
ap:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = fL
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = oe
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = fM
	a3 = fM
	goto H
dM:
	fL = 173
	goto ap
dg:
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	a3 = fO
	goto H
dh:
	fQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fP - fQ
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fR = (oj + fQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fR
	fT = as + fR<<5
	goto di
c:
	ak = 0
	goto j
cX:
	ak = 31
	goto j
cV:
	m.StepsLeft = b - 1
	rc = Fn3341(m, T, d+80, 2)
	a = m.M
	b = m.StepsLeft
	if rc == 0 {
		goto cY
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	hT = rd
	goto cW
cC:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+(f7+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+111)) = uint8(f8)
	ca = f7
	a4 = f6
	gd = f8
	goto cD
cU:
	if l5 == 0 {
		k = l
		j = n
		goto q
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	if q9 != 9 {
		k = l
		j = n
		goto q
	}
	ra = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if ra == 1 {
		k = l
		j = n
		goto q
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	vj = *(*int64)(unsafe.Add(a, uint32(x+rb<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(vj)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	k = l
	j = n
	goto q
cE:
	if a4 != 0 {
		goto dN
	}
	gh = d + 80
	gi = 0
	m.StepsLeft = b - 1
	oz = Fn3341(m, T, gh, gi)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if oz == gi {
		cc = gj
		goto aq
	}
	cb = gj
	gk = gh
dO:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if oA == 9 {
		cc = cb
		goto aq
	}
	gl = 1
	gm = cb + gl
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gm
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (oB - gl) & 3
	cc = gm
aq:
	if cc != 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	oD = Fn3341(m, T, d+80, 1)
	a = m.M
	b = m.StepsLeft
	if oD == 0 {
		goto c
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oE + gn
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gp = (oF - gn) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gp
	gq = gp
dQ:
	kR = *(*int64)(unsafe.Add(a, uint32(x+(gq<<5+32)&96)))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0
	p = d + 80
	m.StepsLeft = b - 1
	ai = Fn2781(m, l0, a5, l1, 1, p)
	a = m.M
	b = m.StepsLeft
	if ai == a5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = kR
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = kR
	cd = d + 56
	if ai == 27 {
		goto dR
	}
dS:
	if (ai-21)&-7 != 0 {
		goto dT
	}
	gs = 0
dU:
	if gs == 0 {
		goto dV
	}
	oN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if oN != 1 {
		goto ar
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if oO == 1 {
		goto ar
	}
	oP = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = oR
ar:
	oS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if oS != 1 {
		goto as
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if oT == 1 {
		goto as
	}
	oU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = oW
as:
	oX = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if oX == 1 {
		goto t
	}
	if uint32(ai-15) <= 4 {
		goto dW
	}
	gx = ai & -2
	if gx == 30 {
		goto dX
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = o3
	if base.B2i32(gx != 28)|1 == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
t:
	av = 1
u:
	if av != 0 {
		l = k
		n = j
		goto d
	}
	goto c
dN:
	ge = 1
	gf = a4 - ge
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gf
	gg = (ca + ge) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gg
	cb = gf
	gk = I + gg<<5
	goto dO
dP:
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gq = oC
	goto dQ
dR:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(oG)+8))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+33)))
	oI = oH & 65023
	*(*uint16)(unsafe.Add(a, uint32(gr)+33)) = uint16(oI)
	goto dS
dT:
	gs = l5
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if oJ != 1 {
		goto t
	}
	oK = *(*int32)(unsafe.Add(a, uint32(p)))
	oL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gt = 0
	m.StepsLeft = b - 1
	Fn2623(m, oK, oL, oM, gt)
	a = m.M
	b = m.StepsLeft
	av = gt
	goto u
dW:
	oY = *(*int32)(unsafe.Add(a, uint32(cd)))
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(oZ)+8))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+5)))
	if o0&1 == 0 {
		goto dZ
	}
d0:
	switch ai - 16 {
	case 0:
		gv = 172
		goto at
	default:
		goto t
	case 2:
		goto d1
	}
dZ:
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(gu)+33)))
	if o1&64 == 0 {
		goto t
	}
	goto d0
at:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = gv
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = oY
	gw = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gw
	av = gw
	goto u
d1:
	gv = 173
	goto at
dX:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	gy = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gy
	o2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = o2
	av = gy
	goto u
dY:
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gz
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	av = gz
	goto u
K:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(qO)+4)))
	if qP&7 != 0 {
		goto au
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(bk)+96))
	if hD != qQ {
		goto au
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+460))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+32))
	if qT == 0 {
		goto d2
	}
au:
	qU = *(*int32)(unsafe.Add(a, uint32(hD)+24))
	qV = *(*int32)(unsafe.Add(a, uint32(bk)+160))
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qY = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = qY
	vi = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = vi
	hE = 0
	m.StepsLeft = b - 1
	qZ = Fn3150(m, qX, qW, W, hE, qV, qU, d+16)
	a = m.M
	b = m.StepsLeft
	if qZ == hE {
		goto c
	}
d2:
	if l5 == 0 {
		l = k
		n = j
		goto d
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if q0 == 1 {
		l = k
		n = j
		goto d
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(q1)+8))
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+5)))
	if q2&1 == 0 {
		goto d3
	}
d4:
	switch cq - 16 {
	case 0:
		hG = 172
		goto av
	default:
		l = k
		n = j
		goto d
	case 2:
		goto d5
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hs = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	qq = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq)+4)))
	if qr&7 != 0 {
		goto aw
	}
	qs = *(*int32)(unsafe.Add(a, uint32(bj)+96))
	if hs != qs {
		goto aw
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+460))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+32))
	if qv == 0 {
		goto d6
	}
aw:
	qw = *(*int32)(unsafe.Add(a, uint32(hs)+24))
	qx = *(*int32)(unsafe.Add(a, uint32(bj)+160))
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qA = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = qA
	vg = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = vg
	ht = 0
	m.StepsLeft = b - 1
	qB = Fn3150(m, qz, qy, X, ht, qx, qw, d+40)
	a = m.M
	b = m.StepsLeft
	if qB == ht {
		goto c
	}
d6:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hu != 0 {
		goto d7
	}
	hx = d + 80
	hy = 0
	m.StepsLeft = b - 1
	qD = Fn3341(m, T, hx, hy)
	a = m.M
	b = m.StepsLeft
	if qD == hy {
		goto ax
	}
	hz = hx
d8:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if qE == 110 {
		goto ax
	}
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qF + hA
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (qG - hA) & 3
ax:
	if j != 0 {
		goto ay
	}
	if l5 == 0 {
		goto d9
	}
	qH = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if qH == 1 {
		goto ay
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	vh = *(*int64)(unsafe.Add(a, uint32(x+qI<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 188
	*(*uint32)(unsafe.Add(a, uint32(l5)+8)) = uint32(vh)
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
ay:
	if bi == 16 {
		goto ea
	}
	hB = 0
eb:
	if bi == 18 {
		goto ec
	}
	co = hB
ed:
	if co != 0 {
		goto ee
	}
ef:
	hC = 1
	cp = 0
	m.StepsLeft = b - 1
	qN = Fn2781(m, l0, cp, l1, hC, cp)
	a = m.M
	b = m.StepsLeft
	if qN == cp {
		goto c
	}
	l = k
	n = hC
	goto d
cQ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(hr)+168))
	*(*int32)(unsafe.Add(a, uint32(hr)+168)) = qp + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	bi = 16
	goto L
eh:
	qn = m.G0
	bh = qn - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci
	m.StepsLeft = b - 1
	qo = Fn10873(m, 8584077, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = qo
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qm = *(*int32)(unsafe.Add(a, uint32(hq)+168))
	*(*int32)(unsafe.Add(a, uint32(hq)+168)) = qm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	cq = 16
	goto K
ej:
	qk = m.G0
	bg = qk - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(bg))) = cf
	m.StepsLeft = b - 1
	ql = Fn10873(m, 8584077, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ql
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g3 = g2 << 5
	bb = I + g3
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-17)&255) <= 1 {
		goto ek
	}
	g8 = 255
	g9 = (bc&g8 - 25) & g8
	if uint32(g9) <= 81 {
		goto el
	}
	ha = 0
em:
	hb = bc
	hc = g3
	ck = ha
en:
	p1 = *(*int32)(unsafe.Add(a, uint32(x+hc)))
	m.StepsLeft = b - 1
	p2 = Fn2679(m, l0, ck, p1, l1, hb&255)
	a = m.M
	b = m.StepsLeft
	if p2 != 0 {
		goto eo
	}
	X = 0
ep:
	if X == 536870925 {
		goto eg
	}
	if X == 0 {
		goto c
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kU = *(*int64)(unsafe.Add(a, uint32(x+p3<<5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = X
	if X == 536870934 {
		goto eq
	}
er:
	if X == 536871040 {
		goto es
	}
	hd = 15
et:
	bi = hd
	goto L
cH:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gR = gQ << 5
	a8 = I + gR
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if uint32((a9-17)&255) <= 1 {
		goto eu
	}
	gW = 255
	gX = (a9&gW - 25) & gW
	if uint32(gX) <= 81 {
		goto ev
	}
	gY = 0
ew:
	gZ = a9
	g0 = gR
	ch = gY
ex:
	pQ = *(*int32)(unsafe.Add(a, uint32(x+g0)))
	m.StepsLeft = b - 1
	pR = Fn2679(m, l0, ch, pQ, l1, gZ&255)
	a = m.M
	b = m.StepsLeft
	if pR != 0 {
		goto ey
	}
	W = 0
ez:
	if W == 536870925 {
		goto ei
	}
	if W == 0 {
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kT = *(*int64)(unsafe.Add(a, uint32(x+pS<<5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = W
	if W == 536870934 {
		goto eA
	}
eB:
	if W == 536871040 {
		goto eC
	}
	g1 = 15
eD:
	cq = g1
	goto K
cG:
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if o6 != 0 {
		goto eE
	}
	m.StepsLeft = b - 1
	o8 = Fn3341(m, T, d+80, 1)
	a = m.M
	b = m.StepsLeft
	if o8 == 0 {
		goto c
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o9 + gB
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gC = (pa - gB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gC
	gD = gC
eF:
	kS = *(*int64)(unsafe.Add(a, uint32(x+(gD<<5+32)&96)))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0
	m.StepsLeft = b - 1
	V = Fn2781(m, l0, a6, l1, 1, d+80)
	a = m.M
	b = m.StepsLeft
	if V == a6 {
		goto c
	}
	if V == 33 {
		goto eG
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kS
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = kS
	gF = d + 8
	s = d + 80
	if V == 27 {
		goto eH
	}
eI:
	if (V-21)&-7 != 0 {
		goto eJ
	}
	gH = 0
eK:
	if gH == 0 {
		goto eL
	}
	pq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if pq != 1 {
		goto az
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if pr == 1 {
		goto az
	}
	ps = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = pu
az:
	pv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pv != 1 {
		goto aA
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if pw == 1 {
		goto aA
	}
	px = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = px
	py = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = pz
aA:
	pA = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if pA == 1 {
		goto n
	}
	if uint32(V-15) <= 4 {
		goto eM
	}
	gM = V & -2
	if gM == 30 {
		goto n
	}
	pF = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = pF
	if base.B2i32(gM != 28)|0 == 0 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
n:
	a7 = 1
M:
	if a7 == 0 {
		goto c
	}
v:
	pG = *(*int32)(unsafe.Add(a, uint32(d)+112))
	gO = base.B2i32(pG == 536871281)
	if k&gO == 0 {
		goto eO
	}
	if l5 == 0 {
		goto eP
	}
	ce = 1
	pH = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if pH == ce {
		l = ce
		n = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 216
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
	l = ce
	n = j
	goto d
eE:
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gD = o7
	goto eF
eG:
	if l5 == 0 {
		goto eQ
	}
	pf = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if pf != 1 {
		goto aB
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if pg == 1 {
		goto aB
	}
	ve = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = ve
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
aB:
	ph = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ph != 1 {
		goto v
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if pi == 1 {
		goto v
	}
	vf = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = vf
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
	goto v
eQ:
	pb = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if pb != 1 {
		goto v
	}
	pc = *(*int32)(unsafe.Add(a, uint32(d)+80))
	pd = *(*int32)(unsafe.Add(a, uint32(d)+88))
	pe = *(*int32)(unsafe.Add(a, uint32(d)+92))
	gE = 0
	m.StepsLeft = b - 1
	Fn2623(m, pc, pd, pe, gE)
	a = m.M
	b = m.StepsLeft
	ak = gE
	goto j
eH:
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(gG)+33)))
	pl = pk & 65023
	*(*uint16)(unsafe.Add(a, uint32(gG)+33)) = uint16(pl)
	goto eI
eJ:
	gH = l5
	goto eK
eL:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	pm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pm != 1 {
		goto n
	}
	pn = *(*int32)(unsafe.Add(a, uint32(s)))
	po = *(*int32)(unsafe.Add(a, uint32(s)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gI = 0
	m.StepsLeft = b - 1
	Fn2623(m, pn, po, pp, gI)
	a = m.M
	b = m.StepsLeft
	a7 = gI
	goto M
eM:
	pB = *(*int32)(unsafe.Add(a, uint32(gF)))
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(pC)+8))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+5)))
	if pD&1 == 0 {
		goto eR
	}
eS:
	switch V - 16 {
	case 0:
		gK = 172
		goto aC
	default:
		goto n
	case 2:
		goto eT
	}
eR:
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(gJ)+33)))
	if pE&64 == 0 {
		goto n
	}
	goto eS
aC:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = gK
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = pB
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gL
	a7 = gL
	goto M
eT:
	gK = 173
	goto aC
eN:
	gN = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gN
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	a7 = gN
	goto M
eO:
	l = gO | k
	n = j
	goto d
eP:
	gP = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, aw, 216, gP)
	a = m.M
	b = m.StepsLeft
	ak = gP
	goto j
eu:
	pI = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if ba&-268435456 == 268435456 {
		goto eU
	}
	cg = ba & -268238848
	if cg != 537001984 {
		goto eV
	}
	ax = 2
w:
	if ax != pJ-pI {
		goto eW
	}
	gU = a9
eX:
	gV = gQ << 5
	pO = *(*int32)(unsafe.Add(a, uint32(f5+gV)))
	gZ = gU
	g0 = gV
	ch = pO
	goto ex
eU:
	cf = ba & 268435455
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+276))
	if uint32(gT) <= uint32(cf) {
		goto ej
	}
	pK = *(*int32)(unsafe.Add(a, uint32(gS)+272))
	pL = *(*int32)(unsafe.Add(a, uint32(pK+cf<<2)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+4))
	ax = pM
	goto w
eY:
	ax = 3
	goto w
eV:
	if cg == 536936448 {
		ax = 1
		goto w
	}
	if cg != 536870912 {
		goto eY
	}
	pN = *(*int32)(unsafe.Add(a, uint32(ba&65535*12)+uint32(_consts[2])))
	ax = pN
	goto w
eW:
	gU = 126
	goto eX
ev:
	pP = *(*int32)(unsafe.Add(a, uint32(gX<<2)+uint32(_consts[3])))
	gY = pP
	goto ew
ey:
	W = ch
	goto ez
eA:
	if base.I32_wrap_i64(int64(uint64(kT)>>32)) == base.I32_wrap_i64(kT)+5 {
		cq = 19
		goto K
	}
	goto eB
eC:
	g1 = 18
	goto eD
ek:
	pT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if bd&-268435456 == 268435456 {
		goto eZ
	}
	cj = bd & -268238848
	if cj != 537001984 {
		goto e0
	}
	ay = 2
x:
	if ay != pU-pT {
		goto e1
	}
	g6 = bc
e2:
	g7 = g2 << 5
	pZ = *(*int32)(unsafe.Add(a, uint32(f5+g7)))
	hb = g6
	hc = g7
	ck = pZ
	goto en
eZ:
	ci = bd & 268435455
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+276))
	if uint32(g5) <= uint32(ci) {
		goto eh
	}
	pV = *(*int32)(unsafe.Add(a, uint32(g4)+272))
	pW = *(*int32)(unsafe.Add(a, uint32(pV+ci<<2)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	ay = pX
	goto x
e3:
	ay = 3
	goto x
e0:
	if cj == 536936448 {
		ay = 1
		goto x
	}
	if cj != 536870912 {
		goto e3
	}
	pY = *(*int32)(unsafe.Add(a, uint32(bd&65535*12)+uint32(_consts[2])))
	ay = pY
	goto x
e1:
	g6 = 126
	goto e2
el:
	p0 = *(*int32)(unsafe.Add(a, uint32(g9<<2)+uint32(_consts[3])))
	ha = p0
	goto em
eo:
	X = ck
	goto ep
eq:
	if base.I32_wrap_i64(int64(uint64(kU)>>32)) == base.I32_wrap_i64(kU)+5 {
		bi = 19
		goto L
	}
	goto er
es:
	hd = 18
	goto et
cJ:
	bf = cl
	goto F
cK:
	m.StepsLeft = b - 1
	p8 = Fn1158(m, h+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if p8 != 0 {
		goto cL
	}
	aj = az
	goto r
cM:
	m.StepsLeft = b - 1
	qe = Fn3173(m, hh, hi, be+hj, hg)
	a = m.M
	b = m.StepsLeft
	hk = qe
	goto cN
aD:
	m.StepsLeft = b - 1
	Fn1062(m, hn)
	a = m.M
	b = m.StepsLeft
	goto G
cP:
	hm = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if hm == cm {
		goto G
	}
	hn = hm
	goto aD
cO:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if hl != cm {
		hn = hl
		goto aD
	}
	goto G
d7:
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hu - hv
	qC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hw = (qC + hv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hw
	hz = I + hw<<5
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, 0, 1)
	a = m.M
	b = m.StepsLeft
	ak = 0
	goto j
ea:
	hB = 8432773
	goto eb
ec:
	co = 8482065
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = co
	qJ = 0
	qK = m.G0
	J = qK - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aw
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(qJ)
	m.StepsLeft = b - 1
	qL = Fn2739(m, l0, J+4, 171, J+12)
	a = m.M
	b = m.StepsLeft
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if 3 <= uint32(qM) {
		goto e4
	}
	m.G0 = J + 16
	if qL == 0 {
		goto c
	}
	goto ef
e4:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(hF)+33)))
	if q3&64 == 0 {
		l = k
		n = j
		goto d
	}
	goto d4
av:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = hG
	goto cR
d5:
	hG = 173
	goto av
cS:
	hI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hH - hI
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hJ = (q4 + hI) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hJ
	hL = I + hJ<<5
	goto cT
cs:
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(rf+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(hU)
	hX = hU
	goto ct
cu:
	hY = 1
	hZ = 16
	rk = m.G0
	cs = rk - hZ
	m.G0 = cs
	A = aA - 936
	h0 = *(*int32)(unsafe.Add(a, uint32(A)+756))
	if h0 != 0 {
		goto e5
	}
	h3 = cs + 15
	m.StepsLeft = b - 1
	rm = Fn3341(m, aA, h3, hY)
	a = m.M
	b = m.StepsLeft
	if rm == 0 {
		goto aE
	}
	h4 = h3
e6:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if rn == hZ {
		goto aE
	}
	ro = *(*int32)(unsafe.Add(a, uint32(A)+756))
	h5 = 1
	*(*int32)(unsafe.Add(a, uint32(A)+756)) = ro + h5
	rp = *(*int32)(unsafe.Add(a, uint32(A)+752))
	*(*int32)(unsafe.Add(a, uint32(A)+752)) = (rp - h5) & 3
aE:
	m.G0 = cs + 16
	h6 = c + 288
	Y = aA - 936
	rq = *(*int32)(unsafe.Add(a, uint32(Y)+756))
	if rq != 0 {
		goto e7
	}
	m.StepsLeft = b - 1
	rt = Fn3341(m, aA, h6, 0)
	a = m.M
	b = m.StepsLeft
	if rt != 0 {
		goto e8
	}
	h8 = 0
e9:
	h9 = h8
fa:
	if h9 == 0 {
		goto fb
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if rw == 109 {
		e = hY
		goto a
	}
	rx = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = rx
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+96, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
e5:
	h1 = 1
	*(*int32)(unsafe.Add(a, uint32(A)+756)) = h0 - h1
	rl = *(*int32)(unsafe.Add(a, uint32(A)+752))
	h2 = (rl + h1) & 3
	*(*int32)(unsafe.Add(a, uint32(A)+752)) = h2
	h4 = A + h2<<5 + 624
	goto e6
e7:
	rr = *(*int32)(unsafe.Add(a, uint32(Y)+752))
	h7 = 1
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(rr+h7)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h6))) = uint8(rs)
	h9 = h7
	goto fa
e8:
	ru = *(*int32)(unsafe.Add(a, uint32(Y)+756))
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+756)) = ru + ct
	rv = *(*int32)(unsafe.Add(a, uint32(Y)+752))
	*(*int32)(unsafe.Add(a, uint32(Y)+752)) = (rv - ct) & 3
	h8 = ct
	goto e9
fb:
	e = 0
	goto a
cv:
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ib - ic
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	id = (rz + ic) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = id
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(l0+id<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aC)+15)) = uint8(ie)
	ig = ie
	goto cx
cw:
	cv = 0
	goto ad
cy:
	cv = 1
	goto ad
ae:
	bl = ii
	goto E
cB:
	ii = 1
	goto ae
cz:
	bl = 15
	goto E
cA:
	bl = 29
	goto E
cn:
	e = 0
	goto a
cp:
	il = 1
	*(*int32)(unsafe.Add(a, uint32(bm)+756)) = ik - il
	rE = *(*int32)(unsafe.Add(a, uint32(bm)+752))
	im = (rE + il) & 3
	*(*int32)(unsafe.Add(a, uint32(bm)+752)) = im
	in = int32(*(*uint8)(unsafe.Add(a, uint32(al-312+im<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(in)
	io = in
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 288, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = K
	goto a
p:
	jh = l0 + 624
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jj = ji << 5
	bA = jh + jj
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if uint32((bB-17)&255) <= 1 {
		goto fc
	}
	m.StepsLeft = b - 1
	sF = Fn3364(m, bB&255)
	a = m.M
	b = m.StepsLeft
	jo = bB
	jp = jj
	cP = sF
fd:
	sG = *(*int32)(unsafe.Add(a, uint32(l0+jp+628)))
	m.StepsLeft = b - 1
	sH = Fn2679(m, l0, cP, sG, l1, jo&255)
	a = m.M
	b = m.StepsLeft
	if sH != 0 {
		goto fe
	}
	ad = 0
ff:
	if ad == 0 {
		goto fg
	}
	sI = m.G0
	C = sI - 32
	m.G0 = C
	if ad == 536870925 {
		goto fh
	}
	sK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kV = *(*int64)(unsafe.Add(a, uint32(l0+sK<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = ad
	if ad == 536870934 {
		goto fi
	}
fj:
	if ad == 536871040 {
		goto fk
	}
	jr = 15
fl:
	cQ = jr
aF:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	js = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	sL = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(sL)+4)))
	if sM&7 != 0 {
		goto aG
	}
	sN = *(*int32)(unsafe.Add(a, uint32(bD)+96))
	if js != sN {
		goto aG
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+460))
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+32))
	if sQ == 0 {
		goto fm
	}
aG:
	sR = *(*int32)(unsafe.Add(a, uint32(js)+24))
	sS = *(*int32)(unsafe.Add(a, uint32(bD)+160))
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sV = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = sV
	vl = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = vl
	jt = 0
	m.StepsLeft = b - 1
	sW = Fn3150(m, sU, sT, ad, jt, sS, sR, C)
	a = m.M
	b = m.StepsLeft
	if sW == jt {
		ju = 0
		goto fn
	}
fm:
	ju = cQ
fn:
	m.G0 = C + 32
	e = ju
	goto a
b2:
	if uint32((y-73)&255) < 6 {
		goto p
	}
	if uint32(y) <= 125 {
		goto fo
	}
	ir = 8573029
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ir
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+80, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
fo:
	rN = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[0])))
	ir = rN
	goto fp
W:
	iC = 0
	iD = c + 288
	aE = aD - 936
	iE = *(*int32)(unsafe.Add(a, uint32(aE)+756))
	if iE != 0 {
		goto fq
	}
	m.StepsLeft = b - 1
	r0 = Fn3341(m, aD, iD, iC)
	a = m.M
	b = m.StepsLeft
	iG = r0
fr:
	if iG == 0 {
		e = iC
		goto a
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = r1 + iH
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iI - iH) & 3
	t = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(is)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+532))
	v = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aa) < uint32(v) {
		goto fs
	}
	m.StepsLeft = b - 1
	Fn10874(m, aa, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	m.StepsLeft = b - 1
	Fn10874(m, bn, cy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	if uint32(cy) <= uint32(bn) {
		goto ft
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(ix+bn<<2)))
	if uint32(rS) <= uint32(iu) {
		goto fu
	}
	iy = 0
fv:
	iz = iy
	iA = 1
	goto b4
fu:
	rT = *(*int32)(unsafe.Add(a, uint32(ix+iw<<2)))
	iy = base.B2i32(uint32(iu) < uint32(rT))
	goto fv
b5:
	iB = 0
	m.StepsLeft = b - 1
	Fn11114(m, aD, 134, iB, 1)
	a = m.M
	b = m.StepsLeft
	e = iB
	goto a
fq:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(aE)+756)) = iE - cz
	rY = *(*int32)(unsafe.Add(a, uint32(aE)+752))
	iF = (rY + cz) & 3
	*(*int32)(unsafe.Add(a, uint32(aE)+752)) = iF
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE+iF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(rZ)
	iG = cz
	goto fr
aH:
	iN = cw + iI<<5
	ab = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+532))
	w = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ac) < uint32(w) {
		goto fw
	}
	m.StepsLeft = b - 1
	Fn10874(m, ac, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	m.StepsLeft = b - 1
	Fn10874(m, br, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	m.StepsLeft = b - 1
	Fn10874(m, bo, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	m.StepsLeft = b - 1
	Fn10874(m, aH, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	m.StepsLeft = b - 1
	Fn10874(m, aG, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(aF+aa<<2)))
	if uint32(r2) <= uint32(Z) {
		goto fB
	}
	bp = 0
fC:
	iJ = v - 2
	if uint32(iJ) <= uint32(bp) {
		goto fD
	}
	bq = bp
	cA = iJ
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = 1
	iL = int32(uint32(cA-bq)>>(uint(iK)%32)) + bq
	br = iL + iK
	if uint32(v) <= uint32(br) {
		goto fx
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aF+br<<2)))
	r6 = base.B2i32(uint32(Z) < uint32(cB))
	if uint32(Z) < uint32(cB) {
		goto fF
	}
	cC = cA
fG:
	if uint32(Z) < uint32(cB) {
		goto fH
	}
	bs = br
fI:
	if uint32(bs) < uint32(cC) {
		bq = bs
		cA = cC
		goto fE
	}
	cD = bs
fJ:
	*(*int32)(unsafe.Add(a, uint32(t)+532)) = cD
	cE = cD
aI:
	iM = cE
	goto aH
fB:
	aG = aa + 1
	if uint32(v) <= uint32(aG) {
		goto fA
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(aF+aG<<2)))
	if uint32(Z) < uint32(r3) {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(t)+532)) = aG
	aH = aa + 2
	if uint32(v) <= uint32(aH) {
		goto fz
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(aF+aH<<2)))
	if uint32(Z) < uint32(r4) {
		cE = aG
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t)+532)) = aH
	bo = aa + 3
	if uint32(v) <= uint32(bo) {
		goto fy
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(aF+bo<<2)))
	if uint32(Z) < uint32(r5) {
		cE = aH
		goto aI
	}
	bp = bo
	goto fC
fK:
	iM = aa
	goto aH
fD:
	cD = bp
	goto fJ
fF:
	cC = iL
	goto fG
fH:
	bs = bq
	goto fI
aJ:
	if iM != iR {
		goto p
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	iS = sc
	goto b6
fL:
	m.StepsLeft = b - 1
	Fn10874(m, bw, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	m.StepsLeft = b - 1
	Fn10874(m, bt, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fN:
	m.StepsLeft = b - 1
	Fn10874(m, aK, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	m.StepsLeft = b - 1
	Fn10874(m, aJ, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r7 = *(*int32)(unsafe.Add(a, uint32(aI+ac<<2)))
	if uint32(r7) <= uint32(ab) {
		goto fP
	}
	bu = 0
fQ:
	iO = w - 2
	if uint32(iO) <= uint32(bu) {
		goto fR
	}
	bv = bu
	cF = iO
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = 1
	iQ = int32(uint32(cF-bv)>>(uint(iP)%32)) + bv
	bw = iQ + iP
	if uint32(w) <= uint32(bw) {
		goto fL
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aI+bw<<2)))
	sb = base.B2i32(uint32(ab) < uint32(cG))
	if uint32(ab) < uint32(cG) {
		goto fT
	}
	cH = cF
fU:
	if uint32(ab) < uint32(cG) {
		goto fV
	}
	bx = bw
fW:
	if uint32(bx) < uint32(cH) {
		bv = bx
		cF = cH
		goto fS
	}
	cI = bx
fX:
	*(*int32)(unsafe.Add(a, uint32(t)+532)) = cI
	cJ = cI
aK:
	iR = cJ
	goto aJ
fP:
	aJ = ac + 1
	if uint32(w) <= uint32(aJ) {
		goto fO
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<2)))
	if uint32(ab) < uint32(r8) {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(t)+532)) = aJ
	aK = ac + 2
	if uint32(w) <= uint32(aK) {
		goto fN
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(aI+aK<<2)))
	if uint32(ab) < uint32(r9) {
		cJ = aJ
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t)+532)) = aK
	bt = ac + 3
	if uint32(w) <= uint32(bt) {
		goto fM
	}
	sa = *(*int32)(unsafe.Add(a, uint32(aI+bt<<2)))
	if uint32(ab) < uint32(sa) {
		cJ = aK
		goto aK
	}
	bu = bt
	goto fQ
fY:
	iR = ac
	goto aJ
fR:
	cI = bu
	goto fX
fT:
	cH = iQ
	goto fU
fV:
	bx = bv
	goto fW
b7:
	iU = 1
	*(*int32)(unsafe.Add(a, uint32(B)+756)) = iT - iU
	sg = *(*int32)(unsafe.Add(a, uint32(B)+752))
	iV = (sg + iU) & 3
	*(*int32)(unsafe.Add(a, uint32(B)+752)) = iV
	iX = B + iV<<5 + 624
	goto b8
b9:
	sm = i0&249 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(sm)
	goto ca
cb:
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i3 - i4
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i5 = (sn + i4) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = i5
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i5<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(i6)
	aL = i6
	goto cc
cd:
	i9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i8 - i9
	sq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ja = (sq + i9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ja
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ja<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(jb)
	by = jb
	goto Y
aa:
	cM = 0
	m.StepsLeft = b - 1
	sv = Fn2807(m, l0, 10, se, cM, jc, jg, cM, base.B2i32(aL == 101), iZ, cM)
	a = m.M
	b = m.StepsLeft
	bz = sv
	goto D
ce:
	st = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = st + jf
	su = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (su - jf) & 3
	jg = 0
	goto aa
fZ:
	m.StepsLeft = b - 1
	Fn10874(m, cN, jl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	sy = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if bC&-268435456 == 268435456 {
		goto f0
	}
	cO = bC & -268238848
	if cO != 537001984 {
		goto f1
	}
	aM = 2
y:
	if aM != sz-sy {
		goto f2
	}
	jm = bB
f3:
	jn = ji << 5
	sE = *(*int32)(unsafe.Add(a, uint32(jh+jn)+16))
	jo = jm
	jp = jn
	cP = sE
	goto fd
f0:
	cN = bC & 268435455
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+276))
	if uint32(jl) <= uint32(cN) {
		goto fZ
	}
	sA = *(*int32)(unsafe.Add(a, uint32(jk)+272))
	sB = *(*int32)(unsafe.Add(a, uint32(sA+cN<<2)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+4))
	aM = sC
	goto y
f4:
	aM = 3
	goto y
f1:
	if cO == 536936448 {
		aM = 1
		goto y
	}
	if cO != 536870912 {
		goto f4
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bC&65535*12)+uint32(_consts[2])))
	aM = sD
	goto y
f2:
	jm = 126
	goto f3
fe:
	ad = cP
	goto ff
fg:
	e = 0
	goto a
fh:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sJ = *(*int32)(unsafe.Add(a, uint32(jq)+168))
	*(*int32)(unsafe.Add(a, uint32(jq)+168)) = sJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	cQ = 16
	goto aF
fi:
	if base.I32_wrap_i64(int64(uint64(kV)>>32)) == base.I32_wrap_i64(kV)+5 {
		cQ = 19
		goto aF
	}
	goto fj
fk:
	jr = 18
	goto fl
cf:
	tn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = tn
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+176, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
cg:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(aN)+756)) = jE - cS
	to = *(*int32)(unsafe.Add(a, uint32(aN)+752))
	jF = (to + cS) & 3
	*(*int32)(unsafe.Add(a, uint32(aN)+752)) = jF
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(aN+jF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(jD))) = uint8(tp)
	jG = cS
	goto ch
ab:
	jK = c + 288
	aO = O - 936
	jL = *(*int32)(unsafe.Add(a, uint32(aO)+756))
	if jL != 0 {
		goto f5
	}
	m.StepsLeft = b - 1
	tw = Fn3341(m, O, jK, 0)
	a = m.M
	b = m.StepsLeft
	jN = tw
f6:
	if jN == 0 {
		e = N
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if cU != 16 {
		goto f7
	}
	jP = c + 288
	af = O - 936
	ty = *(*int32)(unsafe.Add(a, uint32(af)+756))
	if ty != 0 {
		goto f8
	}
	m.StepsLeft = b - 1
	tB = Fn3341(m, O, jP, 0)
	a = m.M
	b = m.StepsLeft
	if tB != 0 {
		goto f9
	}
	jR = 0
ga:
	jS = jR
gb:
	if jS == 0 {
		e = N
		goto a
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if jT != 109 {
		goto gc
	}
	cX = 1
	tL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = tL + cX
	tM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (tM - cX) & 3
	e = cX
	goto a
ci:
	jI = 2
	if ae == 11 {
		goto gd
	}
	m.StepsLeft = b - 1
	tt = Fn2816(m, l0, jI, l1)
	a = m.M
	b = m.StepsLeft
	jJ = tt
ge:
	if jJ == 0 {
		e = N
		goto a
	}
	goto ab
cj:
	tr = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[0])))
	jH = tr
	goto ck
gd:
	m.StepsLeft = b - 1
	ts = Fn2815(m, l0, jI, l1)
	a = m.M
	b = m.StepsLeft
	jJ = ts
	goto ge
f5:
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(aO)+756)) = jL - cT
	tu = *(*int32)(unsafe.Add(a, uint32(aO)+752))
	jM = (tu + cT) & 3
	*(*int32)(unsafe.Add(a, uint32(aO)+752)) = jM
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(aO+jM<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(jK))) = uint8(tv)
	jN = cT
	goto f6
f7:
	if uint32(cU) <= 125 {
		goto gf
	}
	jO = 8573029
gg:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jO
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8442937
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+144, 1)
	a = m.M
	b = m.StepsLeft
	e = N
	goto a
gf:
	tx = *(*int32)(unsafe.Add(a, uint32(cU<<2)+uint32(_consts[0])))
	jO = tx
	goto gg
f8:
	tz = *(*int32)(unsafe.Add(a, uint32(af)+752))
	jQ = 1
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(af+(tz+jQ)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(tA)
	jS = jQ
	goto gb
f9:
	tC = *(*int32)(unsafe.Add(a, uint32(af)+756))
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(af)+756)) = tC + cV
	tD = *(*int32)(unsafe.Add(a, uint32(af)+752))
	*(*int32)(unsafe.Add(a, uint32(af)+752)) = (tD - cV) & 3
	jR = cV
	goto ga
gc:
	tE = m.G0
	cW = tE - 16
	m.G0 = cW
	E = O - 936
	jU = *(*int32)(unsafe.Add(a, uint32(E)+756))
	if jU != 0 {
		goto gh
	}
	jX = cW + 15
	m.StepsLeft = b - 1
	tG = Fn3341(m, O, jX, 0)
	a = m.M
	b = m.StepsLeft
	if tG == 0 {
		goto aL
	}
	jY = jX
gi:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	if tH == jT {
		goto aL
	}
	tI = *(*int32)(unsafe.Add(a, uint32(E)+756))
	jZ = 1
	*(*int32)(unsafe.Add(a, uint32(E)+756)) = tI + jZ
	tJ = *(*int32)(unsafe.Add(a, uint32(E)+752))
	*(*int32)(unsafe.Add(a, uint32(E)+752)) = (tJ - jZ) & 3
aL:
	m.G0 = cW + 16
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if uint32(j0) <= 125 {
		goto gj
	}
	j1 = 8573029
gk:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = j1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8407902
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+128, 1)
	a = m.M
	b = m.StepsLeft
	e = N
	goto a
gh:
	jV = 1
	*(*int32)(unsafe.Add(a, uint32(E)+756)) = jU - jV
	tF = *(*int32)(unsafe.Add(a, uint32(E)+752))
	jW = (tF + jV) & 3
	*(*int32)(unsafe.Add(a, uint32(E)+752)) = jW
	jY = E + jW<<5 + 624
	goto gi
gj:
	tK = *(*int32)(unsafe.Add(a, uint32(j0<<2)+uint32(_consts[0])))
	j1 = tK
	goto gk
a0:
	tN = *(*int32)(unsafe.Add(a, uint32(cY)+104))
	*(*int32)(unsafe.Add(a, uint32(cY)+104)) = tN - 1
	goto a1
aM:
	f = 0
	goto b
aN:
	kO = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, kO, 1)
	a = m.M
	b = m.StepsLeft
	f = kO
	goto b
a4:
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = u4 + kN
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (u5 - kN) & 3
	if i != 35 {
		f = i
		goto b
	}
	goto aN
a7:
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = u2 + kM
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (u3 - kM) & 3
	if i == 35 {
		goto aN
	}
	f = i
	goto b
a2:
	j5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = j4 - j5
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j6 = (tO + j5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = j6
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bH+j6<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(j7)
	c0 = j7
	goto a3
a6:
	P = 0
	ue = m.G0
	ag = ue - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	uf = Fn2780(m, l0, P, l1, 1, P)
	a = m.M
	b = m.StepsLeft
	if uf == P {
		an = P
		goto z
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kx != 0 {
		goto gl
	}
	m.StepsLeft = b - 1
	uh = Fn3341(m, l0+936, ag+15, 2)
	a = m.M
	b = m.StepsLeft
	if uh == 0 {
		an = P
		goto z
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+15)))
	kB = ui
gm:
	if kB&255 != 12 {
		goto gn
	}
	if i == 35 {
		goto gp
	}
gq:
	an = 23
z:
	m.G0 = ag + 16
	if an != 0 {
		i = an
		goto g
	}
	f = P
	goto b
a5:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if j8 != 0 {
		goto gr
	}
	c2 = 0
	m.StepsLeft = b - 1
	tS = Fn3341(m, j2, c+263, c2)
	a = m.M
	b = m.StepsLeft
	if tS == c2 {
		f = c2
		goto b
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+263)))
	am = tT
gs:
	kc = 28
	kd = 255
	if base.B2i32(uint32((am-kc)&kd) < uint32(kc))|base.B2i32(uint32((am-73)&kd) < 6) != 0 {
		goto N
	}
	ke = 255
	c3 = am & ke
	if base.B2i32(c3 == 17)|base.B2i32(uint32((am-56)&ke) < 16) != 0 {
		goto N
	}
	switch c3 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto N
	default:
	}
	if 2 < uint32((am-25)&255) {
		goto gt
	}
N:
	tU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kf = bH + tU<<5
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	if uint32((kg-17)&255) <= 1 {
		goto gu
	}
	kh = (kg - 25) & 255
	if uint32(kh) <= 81 {
		goto gv
	}
	ki = 0
gw:
	bI = ki
gx:
	if i == 35 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = bI
	if base.B2i32(i != 16)|base.B2i32(bI != 536871163) != 0 {
		i = 21
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t0 = *(*int32)(unsafe.Add(a, uint32(kk)+168))
	*(*int32)(unsafe.Add(a, uint32(kk)+168)) = t0 - 1
	t1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(t1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	kl = 32772
	if c5&kl != kl {
		goto gz
	}
gA:
	t2 = int32(*(*uint16)(unsafe.Add(a, uint32(c4)+33)))
	t3 = t2 & 65023
	*(*uint16)(unsafe.Add(a, uint32(c4)+33)) = uint16(t3)
	i = 27
	goto g
gr:
	j9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = j8 - j9
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ka = (tR + j9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ka
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(bH+ka<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(kb)
	am = kb
	goto gs
gt:
	if c3 == 18 {
		goto gB
	}
	kw = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, kw, 1)
	a = m.M
	b = m.StepsLeft
	f = kw
	goto b
gu:
	tV = *(*int32)(unsafe.Add(a, uint32(kf)+16))
	bI = tV
	goto gx
gv:
	tW = *(*int32)(unsafe.Add(a, uint32(kh<<2)+uint32(_consts[3])))
	ki = tW
	goto gw
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8395006
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, c+48, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
gy:
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tX = *(*int32)(unsafe.Add(a, uint32(kj)+8))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(tX)+33)))
	if tY&2 == 0 {
		goto gC
	}
	tZ = 1
	*(*uint8)(unsafe.Add(a, uint32(kj)+164)) = uint8(tZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = bI
	i = 21
	goto g
gz:
	km = 0
	if base.B2i32(c5&6 == km)|base.B2i32(c5&16384 == km) != 0 {
		i = 27
		goto g
	}
	goto gA
gB:
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kn = t4 << 5
	ko = bH + kn
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	if uint32((kp-17)&255) <= 1 {
		goto gD
	}
	kq = (kp - 25) & 255
	if uint32(kq) <= 81 {
		goto gE
	}
	kr = 0
gF:
	ks = kr
gG:
	if i == 35 {
		goto gH
	}
	kW = *(*int64)(unsafe.Add(a, uint32(kn+(l0+628))))
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j3)+2)) = uint8(c6)
	*(*uint16)(unsafe.Add(a, uint32(j3))) = uint16(c6)
	ku = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(ku)
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = kW
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t9 = *(*int32)(unsafe.Add(a, uint32(kv)+160))
	ua = *(*int32)(unsafe.Add(a, uint32(kv)+20))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+24))
	uc = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = uc
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = kW
	m.StepsLeft = b - 1
	ud = Fn3150(m, t7, t8, ks, ku, t9, ub, c - -64)
	a = m.M
	b = m.StepsLeft
	if ud != 0 {
		i = 25
		goto g
	}
	f = c6
	goto b
gD:
	t5 = *(*int32)(unsafe.Add(a, uint32(ko)+16))
	ks = t5
	goto gG
gE:
	t6 = *(*int32)(unsafe.Add(a, uint32(kq<<2)+uint32(_consts[3])))
	kr = t6
	goto gF
gH:
	kt = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 177, kt, 1)
	a = m.M
	b = m.StepsLeft
	f = kt
	goto b
gl:
	ky = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kx - ky
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kz = (ug + ky) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kz
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kz<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ag)+15)) = uint8(kA)
	kB = kA
	goto gm
gn:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	an = P
	goto z
gI:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, ag)
	a = m.M
	b = m.StepsLeft
	an = P
	goto z
gp:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uj = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(uj)+33)))
	if uk&2 == 0 {
		goto gI
	}
	ul = 1
	*(*uint8)(unsafe.Add(a, uint32(kC)+164)) = uint8(ul)
	goto gq
a8:
	um = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	un = *(*int32)(unsafe.Add(a, uint32(um)+8))
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(un)+33)))
	if uo&4 == 0 {
		goto gJ
	}
	if kD == 0 {
		goto gK
	}
	kG = 0
	m.StepsLeft = b - 1
	up = Fn2827(m, l0, l1, c+272, kG)
	a = m.M
	b = m.StepsLeft
	if up == kG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	uq = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(uq)+4)))
	if ur&7 != 0 {
		goto aO
	}
	us = *(*int32)(unsafe.Add(a, uint32(aP)+96))
	if kH != us {
		goto aO
	}
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+460))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+32))
	if uv == 0 {
		ao = aP
		goto gL
	}
aO:
	uw = *(*int32)(unsafe.Add(a, uint32(kH)+24))
	ux = *(*int32)(unsafe.Add(a, uint32(aP)+160))
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	uA = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = uA
	vp = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = vp
	kI = 0
	m.StepsLeft = b - 1
	uB = Fn3150(m, uz, uy, 536871017, kI, ux, uw, c+32)
	a = m.M
	b = m.StepsLeft
	if uB == kI {
		goto aM
	}
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = uC
gL:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	uD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(uD)+4)))
	if uE&7 != 0 {
		goto aP
	}
	uF = *(*int32)(unsafe.Add(a, uint32(ao)+96))
	if c7 != uF {
		goto aP
	}
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+460))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+32))
	if uI == 0 {
		c9 = c7
		bJ = ao
		goto gM
	}
aP:
	uJ = *(*int32)(unsafe.Add(a, uint32(c7)+24))
	uK = *(*int32)(unsafe.Add(a, uint32(ao)+160))
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	uN = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = uN
	vq = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = vq
	c8 = 0
	m.StepsLeft = b - 1
	uO = Fn3150(m, uM, uL, 536871021, c8, uK, uJ, c+16)
	a = m.M
	b = m.StepsLeft
	if uO == c8 {
		f = c8
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uP = *(*int32)(unsafe.Add(a, uint32(kJ)+20))
	c9 = uP
	bJ = kJ
gM:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	uQ = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(uQ)+4)))
	if uR&7 != 0 {
		goto O
	}
	uS = *(*int32)(unsafe.Add(a, uint32(bJ)+96))
	if c9 != uS {
		goto O
	}
	uT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+460))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+32))
	if uV != 0 {
		goto O
	}
	i = 1
	goto g
gJ:
	kE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 178, kE, 1)
	a = m.M
	b = m.StepsLeft
	f = kE
	goto b
gK:
	kF = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, kF, 1)
	a = m.M
	b = m.StepsLeft
	f = kF
	goto b
O:
	uW = *(*int32)(unsafe.Add(a, uint32(c9)+24))
	uX = *(*int32)(unsafe.Add(a, uint32(bJ)+160))
	uY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u0
	vr = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c))) = vr
	kK = 0
	m.StepsLeft = b - 1
	u1 = Fn3150(m, uZ, uY, 536871016, kK, uX, uW, c)
	a = m.M
	b = m.StepsLeft
	if u1 != 0 {
		i = 1
		goto g
	}
	f = kK
	goto b
aT:
	u6 = *(*int32)(unsafe.Add(a, uint32(da)+104))
	*(*int32)(unsafe.Add(a, uint32(da)+104)) = u6 - 1
	goto aU
}
func Fn2967(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, uV, c, b8, uW, uX, uY, uZ, V, u0, u1, A, k6, b9, u2, G int32
	var k7, u3, f, H, u4, fa, u5, fb, u6, u7, u8, u9, va, ca, vb, vc int32
	var vd, ve, vf, cb, vg, k8, cc, vh, vi, cd, vj, vk, vl, k9, fc, fd int32
	var vm, vn, vo, vp, ce, w, vq, bo, vr, P, la, fe, lb, lc, ff, ld int32
	var vs, le, vt, lf, lg, vu, vv, cf, fg, fh, fi, vw, vx, fj, vy, cg int32
	var fk, bp, ch, vz, vA, vB, vC, lh, fl, li, vD, vE, vF, vG, aA, fm int32
	var vH, lj, lk, ll, lm, ln, vI, lo, vJ, vK, vL, lp, vM, vN, lq, lr int32
	var ls, lt, ci, lu, vO, cj, vP, vQ, ck, lv, lw, vR, lx, ly, lz, vS int32
	var lA, fn, vT, vU, vV, lB, fo, vW, vX, vY, vZ, lC, lD, bq, cl, br int32
	var k, bs, W, aN, bt, lE, fp, v0, fq, lF, cm, lG, fr, fs, cn, ft int32
	var fu, lH, lI, v1, lJ, lK, lL, lM, fv, lN, fw, fx, lO, lP, lQ, fy int32
	var lR, fz, co, cp, cq, cr, lS, cs, lT, lU, lV, lW, lX, lY, fA, fB int32
	var fC, fD, fE, fF, ct, cu, lZ, l2, l3, fG, fH, fI, l4, v2, aB, X int32
	var v3, v4, v5, l5, v6, v7, v8, v9, l6, wa, wb, l7, au, fJ, wc, wd int32
	var we, wf, wg, l8, wh, wi, aO, aC, wj, wk, wl, cv, wm, l9, aP, ma int32
	var wn, wo, wp, mb, wq, fK, wr, cw, l, bu, Y, aQ, bv, mc, fL, ws int32
	var fM, md, cx, me, fN, fO, cy, fP, fQ, mf, mg, wt, mh, mi, mj, mk int32
	var fR, ml, fS, fT, mm, mn, mo, fU, mp, fV, cz, cA, cB, cC, mq, cD int32
	var mr, ms, mt, mu, mv, mw, fW, fX, fY, fZ, f0, f1, cE, cF, mx, my int32
	var mz, f2, f3, f4, mA, wu, cG, wv, mB, mC, mD, mE, mF, ww, cH, wx int32
	var aq, wy, mG, e, n, I, wz, f5, wA, f6, wB, wC, wD, wE, wF, cI int32
	var wG, wH, wI, wJ, wK, cJ, wL, mH, cK, wM, wN, mI, bw, x, cL, mJ int32
	var f7, mK, f8, mL, f9, mM, wO, mN, mO, wP, bx, wQ, Q, mP, mQ, ga int32
	var mR, gb, mS, mT, gc, mU, wR, mV, wS, mW, mX, wT, wU, cM, gd, ge int32
	var gf, wV, wW, gg, wX, gh, aR, gi, gj, g, cN, wY, aS, o, by, Z int32
	var aT, bz, mY, gk, wZ, gl, mZ, cO, m0, gm, gn, cP, gp, gq, m1, m2 int32
	var w0, m3, m4, m5, m6, gr, m7, gs, gt, m8, m9, na, gu, nb, gv, cQ int32
	var cR, cS, cT, nc, cU, nd, ne, nf, ng, nh, ni, gw, gx, gy, gz, gA int32
	var gB, cV, cW, nj, nk, nl, gC, gD, gE, nm, w1, bA, cX, nn, no, w2 int32
	var w3, w4, np, w5, gF, w6, p, bB, aa, aU, bC, nq, gG, w7, gH, nr int32
	var cY, ns, gI, gJ, cZ, gK, gL, nt, nu, w8, nv, nw, nx, ny, gM, nz int32
	var gN, gO, nA, nB, nC, gP, nD, gQ, c0, c1, c2, c3, nE, c4, nF, nG int32
	var nH, nI, nJ, nK, gR, gS, gT, gU, gV, gW, c5, c6, nL, nM, nN, gX int32
	var gY, gZ, nO, w9, xa, xb, nP, nQ, xc, xd, c7, xe, xf, xg, xh, nR int32
	var g0, nS, xi, xj, xk, xl, aD, g1, xm, nT, nU, nV, nW, nX, xn, nY int32
	var xo, xp, xq, nZ, xr, xs, n0, n1, n2, n3, c8, n4, xt, c9, xu, xv int32
	var da, n5, n6, xw, n7, n8, n9, xx, oa, g2, xy, xz, xA, ob, g3, xB int32
	var xC, xD, xE, oc, od, xF, xG, db, aV, dc, xH, q, bD, ab, aW, bE int32
	var oe, g4, xI, g5, of, dd, og, g6, g7, de, g8, g9, oh, oi, xJ, oj int32
	var ok, ol, om, ha, on, hb, hc, oo, op, oq, hd, or, he, df, dg, dh int32
	var di, os, dj, ot, ou, ov, ow, ox, oy, hf, hg, hh, hi, hj, hk, dk int32
	var dl, oz, oA, oB, hl, hm, hn, oC, xK, ac, bF, oD, oE, oF, xL, xM int32
	var xN, oG, xO, xP, xQ, xR, oH, xS, xT, oI, av, ho, xU, xV, hp, xW int32
	var xX, oJ, xY, aE, aX, xZ, x0, x1, dm, x2, oK, aY, oL, x3, x4, x5 int32
	var oM, x6, hq, x7, dn, r, bG, ad, aZ, bH, oN, hr, x8, hs, oO, do int32
	var oP, ht, hu, dp, hv, hw, oQ, oR, x9, oS, oT, oU, oV, hx, oW, hy int32
	var hz, oX, oY, oZ, hA, o0, hB, dq, dr, ds, dt, o1, du, o2, o3, o4 int32
	var o5, o6, o7, hC, hD, hE, hF, hG, hH, dv, dw, o8, o9, pa, hI, hJ int32
	var hK, pb, ya, hL, yb, pc, yc, dx, yd, ye, dy, pd, yf, yg, yh, yi int32
	var yj, pe, yk, yl, ym, yn, pf, pg, yo, yp, ph, yq, yr, hM, ys, hN int32
	var pi, yt, pj, dz, hO, dA, pk, pl, yu, dB, pm, pn, po, pp, yv, pq int32
	var dC, pr, ps, pt, yw, hP, pu, hQ, yx, yy, yz, yA, pv, hR, pw, yB int32
	var dD, yC, px, py, yD, hS, a0, yE, d, i, J, yF, hT, yG, hU, yH int32
	var yI, yJ, yK, yL, dE, yM, yN, yO, yP, yQ, dF, yR, pz, dG, aF, yS int32
	var hV, yT, yU, yV, hW, hX, yW, s, bI, ae, a1, bJ, pA, hY, yX, hZ int32
	var pB, dH, pC, h0, h1, dI, h2, h3, pD, pE, yY, pF, pG, pH, pI, h4 int32
	var pJ, h5, h6, pK, pL, pM, h7, pN, h8, dJ, dK, dL, dM, pO, dN, pP int32
	var pQ, pR, pS, pT, pU, h9, ia, ib, ic, id, ie, dO, dP, pV, pW, pX int32
	var ig, ih, ii, pY, yZ, pZ, af, bK, a2, bL, bM, p0, p1, p2, y0, y1 int32
	var y2, p3, y3, y4, y5, y6, p4, y7, y8, p5, aw, ij, y9, za, ik, zb int32
	var zc, p6, zd, p7, dQ, dR, a3, il, im, ze, zf, zg, dS, ag, dT, zh int32
	var p8, zi, zj, zk, zl, p9, zm, zn, qa, in, zo, zp, zq, io, qb, qc int32
	var qd, zr, zs, zt, K, dU, bN, dV, bO, bP, zu, zv, zw, zx, zy, zz int32
	var qe, dW, qf, qg, zA, zB, zC, qh, zD, ip, zE, t, bQ, ah, a4, bR int32
	var qi, iq, zF, ir, qj, dX, qk, is, it, dY, iu, iv, ql, qm, zG, qn int32
	var qo, qp, qq, iw, qr, ix, iy, qs, qt, qu, iz, qv, iA, dZ, d0, d1 int32
	var d2, qw, d3, qx, qy, qz, qA, qB, qC, iB, iC, iD, iE, iF, iG, d4 int32
	var d5, qD, qE, qF, iH, iI, iJ, qG, zH, qH, d6, qI, iK, zI, qJ, zJ int32
	var iL, iM, qK, zK, zL, iN, zM, zN, zO, qL, zP, zQ, zR, iO, zS, d7 int32
	var d8, qM, zT, zU, zV, zW, zX, qN, zY, zZ, qO, z0, z1, qP, z2, qQ int32
	var iP, qR, z3, z4, z5, z6, z7, qS, z8, z9, Aa, iQ, Ab, iR, Ac, qT int32
	var bS, y, d9, qU, iS, qV, iT, qW, iU, qX, Ad, qY, qZ, Ae, q0, Af int32
	var R, Ag, q1, iV, q2, q3, iW, q4, Ah, q5, Ai, q6, q7, Aj, Ak, ea int32
	var iX, iY, iZ, Al, Am, i0, An, bT, ar, a5, i1, h, Ao, i2, Ap, i3 int32
	var u, bU, ai, a6, bV, q8, i4, Aq, i5, q9, eb, ra, i6, i7, ec, i8 int32
	var i9, rb, rc, Ar, rd, re, rf, rg, ja, rh, jb, jc, ri, rj, rk, jd int32
	var rl, je, ed, ee, ef, eg, rm, eh, rn, ro, rp, rq, rr, rs, jf, jg int32
	var jh, ji, jj, jk, ei, ej, rt, ru, rv, jl, jm, jn, rw, As, bW, ek int32
	var rx, ry, At, Au, Av, rz, Aw, jo, Ax, v, bX, aj, a7, bY, rA, jp int32
	var Ay, jq, rB, el, rC, jr, js, em, jt, ju, rD, rE, Az, rF, rG, rH int32
	var rI, jv, rJ, jw, jx, rK, rL, rM, jy, rN, jz, en, eo, ep, eq, rO int32
	var er, rP, rQ, rR, rS, rT, rU, jA, jB, jC, jD, jE, jF, es, et, rV int32
	var rW, rX, jG, jH, jI, rY, AA, AB, AC, rZ, r0, r1, r2, AD, eu, AE int32
	var AF, AG, AH, r3, jJ, r4, AI, AJ, AK, AL, aG, jK, AM, r5, r6, r7 int32
	var r8, r9, AN, sa, AO, AP, AQ, sb, AR, AS, sc, sd, se, sf, ev, sg int32
	var AT, ew, AU, AV, ex, sh, si, AW, sj, sk, sl, AX, sm, jL, AY, AZ int32
	var A0, sn, jM, A1, A2, A3, A4, so, sp, sq, ey, sr, ss, st, A5, jN int32
	var su, jO, A6, A7, A8, A9, sv, jP, sw, Ba, ez, Bb, sx, sy, Bc, S int32
	var Bd, Be, Bf, jQ, bZ, B, sz, sA, Bg, Bh, Bi, Bj, ax, sB, Bk, Bl int32
	var Bm, Bn, jR, jS, jT, eA, Bo, Bp, Bq, Br, eB, sC, sD, aH, eC, sE int32
	var Bs, Bt, sF, jU, sG, b0, eD, Bu, eE, Bv, sH, Bw, jV, sI, Bx, By int32
	var Bz, BA, BB, BC, sJ, BD, sK, BE, sL, BF, b1, jW, BG, BH, BI, a8 int32
	var BJ, sM, sN, aI, eF, sO, BK, BL, sP, jX, sQ, b2, eG, BM, eH, BN int32
	var sR, sS, BO, sT, BP, BQ, eI, BR, BS, eJ, sU, a9, sV, BT, BU, sW int32
	var eK, BV, BW, BX, BY, BZ, ba, jY, jZ, eL, B0, B1, B2, B3, eM, sX int32
	var sY, aJ, eN, sZ, B4, B5, s0, j0, s1, b3, eO, B6, eP, B7, s2, B8 int32
	var j1, s3, B9, Ca, Cb, Cc, Cd, Ce, s4, Cf, s5, Cg, s6, Ch, b4, j2 int32
	var s7, j, ay, b5, j3, bb, Ci, Cj, b6, j4, s8, j5, j6, s9, ta, tb int32
	var tc, Ck, td, te, tf, tg, j7, j8, j9, th, Cl, ti, tj, tk, eQ, tl int32
	var Cm, tm, tn, to, tp, tq, ka, tr, Cn, ts, Co, tt, Cp, Cq, Cr, kb int32
	var tu, tv, Cs, Ct, Cu, tw, Cv, Cw, Cx, kc, Cy, Cz, kd, tx, CA, CB int32
	var CC, ty, CD, CE, CF, ke, CG, CH, CI, CJ, CK, CL, tz, CM, az, CN int32
	var CO, eR, bc, tA, CP, CQ, CR, kf, kg, CS, kh, CT, CU, F, CV, CW int32
	var b7, CX, D, CY, CZ, C0, tB, C1, ki, bd, tC, C2, C3, C4, kj, tD int32
	var tE, kk, tF, tG, tH, tI, tJ, C5, tK, C6, T, eS, tL, C7, C8, C9 int32
	var Da, Db, tM, Dc, Dd, tN, De, eT, kl, Df, Dg, Dh, aK, Di, Dj, L int32
	var Dk, C, Dl, Dm, Dn, Do, Dp, tO, Dq, Dr, Ds, Dt, tP, Du, eU, Dv int32
	var Dw, ak, km, tQ, Dx, Dy, Dz, DA, DB, tR, DC, DD, DE, kn, DF, DG int32
	var tS, DH, DI, DJ, DK, tT, tU, DL, tV, DM, DN, DO, DP, tW, DQ, DR int32
	var DS, DT, DU, DV, U, DW, tX, eV, DX, DY, DZ, D0, D1, eW, D2, aL int32
	var al, ko, tY, D3, D4, D5, tZ, be, D6, D7, kp, D8, as, bf, D9, N int32
	var Ea, Eb, kq, kr, ks, Ec, t0, kt, t1, ku, t2, Ed, t3, Ee, t4, kv int32
	var t5, Ef, kw, kx, ky, Eg, t6, kz, t7, kA, t8, Eh, t9, Ei, ua, kB int32
	var ub, Ej, uc, Ek, am, kC, ud, El, Em, En, ue, Eo, Ep, Eq, kD, Er int32
	var an, kE, uf, Es, Et, Eu, ug, Ev, Ew, Ex, kF, Ey, at, bg, Ez, O int32
	var EA, EB, kG, kH, kI, EC, uh, kJ, ui, kK, uj, ED, uk, EE, ul, kL int32
	var um, EF, kM, kN, kO, EG, un, kP, uo, kQ, up, EH, uq, EI, ur, kR int32
	var us, EJ, ut, EK, ao, kS, uu, EL, EM, EN, EO, EP, uv, EQ, ER, ES int32
	var kT, kU, ET, aM, kV, EU, EV, eX, EW, uw, EX, EY, EZ, E0, E1, E2 int32
	var kW, E3, eY, kX, ux, E4, E5, E6, E7, E8, uy, E9, Fa, uz, Fb, kY int32
	var uA, Fc, kZ, Fd, uB, Fe, z, k0, Ff, Fg, uC, uD, uE, Fh, Fi, eZ int32
	var uF, bh, uG, Fj, Fk, uH, e0, Fl, Fm, Fn, Fo, Fp, Fq, Fr, E, Fs int32
	var Ft, bi, uI, uJ, Fu, Fv, Fw, e1, uK, bj, uL, Fx, Fy, uM, e2, Fz int32
	var FA, FB, FC, FD, uN, e3, FE, FF, FG, FH, FI, uO, k1, k2, FJ, e4 int32
	var FK int32
	var FL, uP, e5, FM, bk, bl, uQ, FN, uR, e6, bm, bn, uS, e7, e8, k3 int64
	var k4, uT, FO, k5, FP, uU, e9, FQ, FR, FS, FT, FU, FV int64
	_, _, _, _ = vH, xm, yk, AM
	ap = 0
	uV = m.G0
	c = uV - 208
	m.G0 = c
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)+96))))
	if uW != 0 {
		goto bP
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+444)))
	if uY == 0 {
		goto bQ
	}
bR:
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = c + 176
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l0 + 424
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = uZ
	u0 = *(*int32)(unsafe.Add(a, uint32(b8)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	A = c + 112
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = A
	k6 = l0 + 420
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k6
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(c)+162)) = uint16(V)
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = V
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = u1
	u2 = *(*int32)(unsafe.Add(a, uint32(b8)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = u2
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(V)
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if k7&7 == V {
		goto bS
	}
	if k7&1 != 0 {
		goto bT
	}
	yE = m.G0
	d = yE - 96
	m.G0 = d
	i = c + 112
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = i
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	yF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if hT == 0 {
		goto bU
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(J)+140))
	dF = *(*int32)(unsafe.Add(a, uint32(yQ+hT<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = hT - 1
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+392)))
	if yR == 0 {
		goto an
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	if pz == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, pz)
	a = m.M
	b = m.StepsLeft
an:
	base.MemoryFill(m, dF, int32(0), int32(393))
	dG = dF
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dG
	if dG == 0 {
		goto bV
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if aF != 0 {
		goto bW
	}
	iR = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+25)) = uint16(iR)
	Ac = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(Ac)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 4294902273
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = iR
	*(*uint8)(unsafe.Add(a, uint32(i)+27)) = uint8(iR)
y:
	qT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = qT
	bS = *(*int32)(unsafe.Add(a, uint32(G)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if qU == qT {
		goto bX
	}
	iT = l0
	qW = qU
bY:
	iU = *(*int32)(unsafe.Add(a, uint32(qW)+56))
	qX = *(*int32)(unsafe.Add(a, uint32(iT)+320))
	if uint32(qX) <= uint32(iU) {
		goto bZ
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(iT)+316))
	qY = *(*int32)(unsafe.Add(a, uint32(Ad+iU<<2)))
	if qY <= -1879048193 {
		goto b0
	}
	qZ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+29)) = uint16(qZ)
	Ae = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(Ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(qZ)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = qY & 268435455
ap:
	FO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = FO
	q0 = 0
	Af = m.G0
	R = Af - 16
	m.G0 = R
	Ag = 14
	*(*uint8)(unsafe.Add(a, uint32(R)+15)) = uint8(Ag)
	if bS != 0 {
		goto b1
	}
	q7 = y + 8
	Aj = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if uint32(Aj) <= 23 {
		goto b2
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ea == 0 {
		goto aq
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	iY = (0-iX)&7 + iX
	iZ = iY + 24
	Al = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if base.B2i32(uint32(Al) < uint32(iZ))|base.B2i32(uint32(iZ) < uint32(iX)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = iZ
	if iY != 0 {
		bT = iY
		goto ar
	}
aq:
	m.StepsLeft = b - 1
	Am = Fn2611(m, q7, 24)
	a = m.M
	b = m.StepsLeft
	i0 = Am
b3:
	if i0 != 0 {
		bT = i0
		goto ar
	}
	An = 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+73)) = uint8(An)
	sg = 0
b4:
	m.G0 = R + 16
	if sg == 0 {
		S = q0
		goto b
	}
	AV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = AV
	ex = *(*int32)(unsafe.Add(a, uint32(d)+40))
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	si = *(*int32)(unsafe.Add(a, uint32(sh)+156))
	if uint32(ex) < uint32(si) {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn10874(m, ex, si)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	FJ = m.G0
	e4 = FJ - 16
	m.G0 = e4
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = k1
	*(*int32)(unsafe.Add(a, uint32(e4))) = k2
	m.StepsLeft = b - 1
	FK = Fn10873(m, 8584077, e4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = FK
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.G0 = c + 208
	m.StepsLeft = b
	return uO
bP:
	uX = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+76)) = uint8(uX)
	uO = ap
	goto as
bQ:
	FL = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = FL | 4294967296
	goto bR
a:
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if Fs == 0 {
		goto K
	}
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if Ft == 0 {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	uI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = uI
	if bi == uI {
		goto K
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	if uJ != bi+44 {
		goto b6
	}
b7:
	Fu = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fv = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(Fu))) = Fv
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
K:
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if Fw == 0 {
		goto at
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	uK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = uK
	if e1 == uK {
		goto at
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = 0
	if bj != 0 {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
at:
	uM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uM != 0 {
		goto ca
	}
cb:
	FC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	FD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(FC))) = FD
	uN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if uN != 0 {
		goto cc
	}
cd:
	FH = *(*int32)(unsafe.Add(a, uint32(c)+176))
	FI = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(FH))) = FI
	uO = E
	goto as
n:
	E = 0
	goto a
A:
	B = c + 144
	FQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = FQ | 4294967296
	sz = *(*int32)(unsafe.Add(a, uint32(l0)))
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+4))
	if base.B2i32(sA&1 == 0)|sA&256 != 0 {
		goto B
	}
	Bg = int32(*(*uint16)(unsafe.Add(a, uint32(sz)+33)))
	if Bg&64 != 0 {
		goto B
	}
	Bh = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if Bh != 1077 {
		goto B
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Bi == 0 {
		goto B
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = k6
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = -4294967296
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(ax)
	sB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(sB)
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Bj
	Bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Bn = Fn3100(m, c, l0, 2, Bm, sB)
	a = m.M
	b = m.StepsLeft
	if Bn == ax {
		goto C
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jS = *(*int32)(unsafe.Add(a, uint32(l0)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	if jT&2 != 0 {
		goto L
	}
	eA = 1
	if jT&eA != 0 {
		goto ce
	}
cf:
	Bp = *(*int32)(unsafe.Add(a, uint32(jS)+36))
	if Bp == 0 {
		b1 = eA
		goto D
	}
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(jR))))
	if Bq == 1077 {
		goto cg
	}
	eB = jR
ch:
	sC = *(*int32)(unsafe.Add(a, uint32(eB)+28))
	if sC&5 != 1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(eB)+28)) = sC | 4
	sD = *(*int32)(unsafe.Add(a, uint32(eB)+16))
	if sD == 0 {
		goto au
	}
	aH = sD
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	sE = *(*int32)(unsafe.Add(a, uint32(l0)))
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(sE)+5)))
	if Bs&1 != 0 {
		goto cj
	}
	Bt = int32(*(*uint16)(unsafe.Add(a, uint32(sE)+33)))
	if Bt&64 != 0 {
		goto ck
	}
	if eC != 1026 {
		b0 = aH
		eD = eC
		goto M
	}
	sF = aH
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(sF)+24))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	if sG == 1026 {
		sF = jU
		goto cl
	}
	b0 = jU
	eD = sG
M:
	if eD != 1047 {
		goto av
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+24)))
	if Bu != 1 {
		goto av
	}
	eE = 0
	m.StepsLeft = b - 1
	Bv = Fn3021(m, l0, b0, eE, eE)
	a = m.M
	b = m.StepsLeft
	if Bv == eE {
		b1 = eE
		goto D
	}
av:
	sH = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if sH != 0 {
		aH = sH
		goto ci
	}
au:
	Bw = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if Bw != 0 {
		goto L
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sI = jV + 5
	if sI < 0 {
		goto cm
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(BA-jV) <= 4 {
		goto cn
	}
	sJ = sI
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = sJ
	BD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sK = BD + jV
	*(*int32)(unsafe.Add(a, uint32(sK)+1)) = Bz - 1
	BE = 221
	*(*uint8)(unsafe.Add(a, uint32(sK))) = uint8(BE)
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(sL) <= uint32(BF) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = sL
L:
	b1 = 1
D:
	jW = b1
aw:
	if jW == 0 {
		goto C
	}
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if BG != 0 {
		goto z
	}
	BH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+380)) = uint8(BH)
	BI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = BI
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	BJ = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if BJ != 1025 {
		goto N
	}
	sM = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if sM&5 != 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+28)) = sM | 4
	sN = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if sN == 0 {
		goto N
	}
	aI = sN
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	sO = *(*int32)(unsafe.Add(a, uint32(l0)))
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(sO)+5)))
	if BK&1 != 0 {
		goto cq
	}
	BL = int32(*(*uint16)(unsafe.Add(a, uint32(sO)+33)))
	if BL&64 != 0 {
		goto cr
	}
	if eF&65535 != 1026 {
		b2 = aI
		eG = eF
		goto O
	}
	sP = aI
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(sP)+24))
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(jX))))
	if sQ == 1026 {
		sP = jX
		goto cs
	}
	b2 = jX
	eG = sQ
O:
	if eG&65535 != 1047 {
		goto ax
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+24)))
	if BM != 1 {
		goto ax
	}
	eH = 0
	m.StepsLeft = b - 1
	BN = Fn3021(m, l0, b2, eH, eH)
	a = m.M
	b = m.StepsLeft
	if BN == eH {
		sT = eH
		goto ct
	}
ax:
	sR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if sR != 0 {
		aI = sR
		goto cp
	}
N:
	sS = 0
	m.StepsLeft = b - 1
	BO = Fn3021(m, l0, a8, sS, sS)
	a = m.M
	b = m.StepsLeft
	sT = BO
ct:
	if sT == 0 {
		goto C
	}
	BP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	m.StepsLeft = b - 1
	BQ = Fn2985(m, l0, BP)
	a = m.M
	b = m.StepsLeft
	if BQ == 0 {
		goto C
	}
	eI = 0
	m.StepsLeft = b - 1
	BR = Fn3103(m, c, l0, eI)
	a = m.M
	b = m.StepsLeft
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if BS == eI {
		goto ay
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sU
	if eJ == sU {
		goto ay
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = 0
	if a9 != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
ay:
	sW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if sW != 0 {
		goto cw
	}
cx:
	BY = *(*int32)(unsafe.Add(a, uint32(c)))
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(BY))) = BZ
	if BR != 0 {
		aK = eI
		goto az
	}
	E = eI
	goto a
bS:
	u3 = m.G0
	f = u3 - 80
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = A
	H = *(*int32)(unsafe.Add(a, uint32(A)+8))
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(H)+144))
	if fa == 0 {
		goto cy
	}
	vf = *(*int32)(unsafe.Add(a, uint32(H)+140))
	cb = *(*int32)(unsafe.Add(a, uint32(vf+fa<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = fa - 1
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+392)))
	if vg == 0 {
		goto aA
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if k8 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, k8)
	a = m.M
	b = m.StepsLeft
aA:
	base.MemoryFill(m, cb, int32(0), int32(393))
	cc = cb
aB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cc
	if cc == 0 {
		aq = ap
		goto o
	}
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if vh == 1 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+35)))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+36))
	vr = m.G0
	P = vr - 32
	m.G0 = P
	*(*uint8)(unsafe.Add(a, uint32(P)+31)) = uint8(vq)
	if bo != 0 {
		goto cA
	}
	lg = w + 8
	vu = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if uint32(vu) <= 11 {
		goto cB
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cf == 0 {
		goto aC
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fh = (0-fg)&7 + fg
	fi = fh + 12
	vw = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if base.B2i32(uint32(vw) < uint32(fi))|base.B2i32(uint32(fi) < uint32(fg)) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = fi
	if fh != 0 {
		cg = fh
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	vx = Fn2611(m, lg, 12)
	a = m.M
	b = m.StepsLeft
	fj = vx
cC:
	if fj != 0 {
		cg = fj
		goto aD
	}
	vy = 1
	*(*uint8)(unsafe.Add(a, uint32(ce)+73)) = uint8(vy)
	lu = 0
cD:
	m.G0 = P + 32
	if lu == 0 {
		aq = ap
		goto o
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = vQ
	ck = *(*int32)(unsafe.Add(a, uint32(f)+76))
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+156))
	if uint32(ck) < uint32(lw) {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn10874(m, ck, lw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	u5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fb = u5 + 1
	u6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(u6) < uint32(fb) {
		goto cF
	}
cG:
	u8 = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if uint32(u8) < uint32(fb) {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	ca = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		base.MemoryFill(m, ca, int32(0), int32(400))
		vb = *(*int32)(unsafe.Add(a, uint32(H)))
		vc = *(*int32)(unsafe.Add(a, uint32(H)+4))
		*(*int32)(unsafe.Add(a, uint32(vb+vc<<2))) = ca
		vd = *(*int32)(unsafe.Add(a, uint32(H)+4))
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = vd + 1
		cc = ca
		goto aB
	}
aE:
	ve = 1
	*(*uint8)(unsafe.Add(a, uint32(u4)+73)) = uint8(ve)
	cc = 0
	goto aB
cF:
	m.StepsLeft = b - 1
	u7 = Fn2953(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if u7 == 0 {
		goto aE
	}
	goto cG
cH:
	u9 = *(*int32)(unsafe.Add(a, uint32(H)+144))
	m.StepsLeft = b - 1
	va = Fn2953(m, H+140, fb-u9)
	a = m.M
	b = m.StepsLeft
	if va == 0 {
		goto aE
	}
	goto cI
o:
	m.G0 = f + 80
	if aq != 0 {
		bZ = b9
		goto A
	}
	E = ap
	goto a
cJ:
	mF = 0
	ww = m.G0
	cH = ww - 16
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = mF
	*(*int32)(unsafe.Add(a, uint32(cH))) = mF
	m.StepsLeft = b - 1
	wx = Fn10873(m, 8584077, cH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = wx
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	vi = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+24)) = uint8(vi)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 4294902274
	*(*int32)(unsafe.Add(a, uint32(A)+25)) = 16777216
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = cd
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = cd
	vj = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if vj == cd {
		goto cK
	}
	k9 = cd
cL:
	fc = 1
	fd = k9 + fc
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = fd
	if fd == 0 {
		goto cJ
	}
	vm = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(vm+fd<<2-4))) = -2147483648
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+364)))
	if vn != 0 {
		aq = fc
		goto o
	}
	vo = *(*int32)(unsafe.Add(a, uint32(A)+56))
	vp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(vp)
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = vo
	aq = fc
	goto o
cK:
	m.StepsLeft = b - 1
	vk = Fn1084(m, l0+312, 1)
	a = m.M
	b = m.StepsLeft
	if vk == 0 {
		aq = ap
		goto o
	}
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	k9 = vl
	goto cL
cM:
	vO = m.G0
	cj = vO - 16
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ld
	*(*int32)(unsafe.Add(a, uint32(cj))) = ff
	m.StepsLeft = b - 1
	vP = Fn10873(m, 8584077, cj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = vP
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bp
	*(*uint8)(unsafe.Add(a, uint32(P)+16)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bp
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(bp)
	ch = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(f+76))) = ch
	if 268435456 <= uint32(ch) {
		goto cN
	}
	vA = *(*int32)(unsafe.Add(a, uint32(w)+160))
	if ch == vA {
		goto cO
	}
	lh = ch
cP:
	fl = lh + 1
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = fl
	if fl != 0 {
		goto cQ
	}
	li = 0
	m.StepsLeft = b - 1
	Fn10874(m, li, li)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	la = *(*int32)(unsafe.Add(a, uint32(bo)))
	if la == 0 {
		fk = bo
		goto P
	}
	fe = bo + 12
	lb = la
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fe)))
	if lc&805306368 == 268435456 {
		goto cS
	}
cT:
	lf = lb - 1
	if lf != 0 {
		fe = fe + 4
		lb = lf
		goto cR
	}
	fk = bo
	goto P
cS:
	ff = lc & 268435455
	ld = *(*int32)(unsafe.Add(a, uint32(w)+276))
	if uint32(ld) <= uint32(ff) {
		goto cM
	}
	vs = *(*int32)(unsafe.Add(a, uint32(w)+272))
	le = *(*int32)(unsafe.Add(a, uint32(vs+ff<<2)))
	vt = *(*int32)(unsafe.Add(a, uint32(le)+8))
	*(*int32)(unsafe.Add(a, uint32(le)+8)) = vt | 6
	goto cT
aD:
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cg))) = 0
	fk = cg
	goto P
cB:
	m.StepsLeft = b - 1
	vv = Fn2612(m, lg, 12)
	a = m.M
	b = m.StepsLeft
	fj = vv
	goto cC
E:
	lu = ci
	goto cD
cN:
	vz = 1
	*(*uint8)(unsafe.Add(a, uint32(ce)+74)) = uint8(vz)
	ci = 0
	goto E
cQ:
	uP = *(*int64)(unsafe.Add(a, uint32(P+8)))
	e5 = *(*int64)(unsafe.Add(a, uint32(P+16)))
	vE = *(*int32)(unsafe.Add(a, uint32(P+24)))
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(P+31))))
	vG = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aA = vG + fl*20
	fm = 0
	*(*uint16)(unsafe.Add(a, uint32(aA-2))) = uint16(fm)
	*(*uint8)(unsafe.Add(a, uint32(aA-4))) = uint8(vF)
	*(*int32)(unsafe.Add(a, uint32(aA-8))) = fm
	*(*int32)(unsafe.Add(a, uint32(aA-16))) = vE
	vH = base.B2i32(e5&1095216660480 == 0)
	if e5&1095216660480 == 0 {
		goto cU
	}
	lj = base.I32_wrap_i64(e5)
cV:
	*(*int32)(unsafe.Add(a, uint32(aA-12))) = lj
	lk = base.I32_wrap_i64(int64(uint64(uP)>>32)) & 255
	if lk != 0 {
		goto cW
	}
	ll = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(aA-20))) = ll
	lm = 0
	if e5&1095216660480 == 0 {
		goto cY
	}
	ln = 2
cZ:
	vI = base.B2i32(lk != lm) | ln
	*(*uint8)(unsafe.Add(a, uint32(aA-3))) = uint8(vI)
	lo = *(*int32)(unsafe.Add(a, uint32(w)+188))
	vJ = *(*int32)(unsafe.Add(a, uint32(w)+192))
	if lo == vJ {
		goto c0
	}
	lp = lo
c1:
	vM = *(*int32)(unsafe.Add(a, uint32(w)+184))
	*(*int32)(unsafe.Add(a, uint32(vM+lp<<2))) = fk
	vN = *(*int32)(unsafe.Add(a, uint32(w)+188))
	lq = 1
	*(*int32)(unsafe.Add(a, uint32(w)+188)) = vN + lq
	ci = lq
	goto E
c2:
	vD = 1
	*(*uint8)(unsafe.Add(a, uint32(ce)+73)) = uint8(vD)
	ci = 0
	goto E
cO:
	m.StepsLeft = b - 1
	vB = Fn3253(m, w+152)
	a = m.M
	b = m.StepsLeft
	if vB == 0 {
		goto c2
	}
	vC = *(*int32)(unsafe.Add(a, uint32(w)+156))
	lh = vC
	goto cP
cU:
	lj = fm
	goto cV
cW:
	ll = base.I32_wrap_i64(uP)
	goto cX
cY:
	ln = lm
	goto cZ
c3:
	lr = *(*int32)(unsafe.Add(a, uint32(w)+156))
	if lr != 0 {
		goto c4
	}
	lt = 0
	m.StepsLeft = b - 1
	Fn10874(m, lt, lt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.StepsLeft = b - 1
	vK = Fn3372(m, w+184)
	a = m.M
	b = m.StepsLeft
	if vK == 0 {
		goto c3
	}
	vL = *(*int32)(unsafe.Add(a, uint32(w)+188))
	lp = vL
	goto c1
c4:
	ls = 1
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = lr - ls
	*(*uint8)(unsafe.Add(a, uint32(ce)+73)) = uint8(ls)
	ci = 0
	goto E
aF:
	if lD == 0 {
		aq = ap
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if bq == 0 {
		goto aG
	}
	FM = *(*int64)(unsafe.Add(a, uint32(bq)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bq + 12
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = -1
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+62)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = cl
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = FM
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = br
	k = f + 20
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if bs&16 == br {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if W == aN {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if bs&7 == 0 {
		goto c5
	}
	lF = bs & 1
	cm = *(*int32)(unsafe.Add(a, uint32(k)+48))
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(k)+42)))
	fr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bs&2 == 0 {
		goto c6
	}
	lR = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if lF != 0 {
		goto c7
	}
	fE = W
	fF = bt + W<<2
	ct = cm
	cu = lR
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if lZ&1073741823 != 0 {
		goto c
	}
	if lZ&1073741824 != 0 {
		goto c9
	}
	if uint32(fE) < uint32(fr) {
		fG = ct
		fH = cu
		goto aH
	}
	l3 = cu + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = l3
	fG = ct
	fH = l3
aH:
	fI = fE + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = fI
	if fI != aN {
		fE = fI
		fF = fF + 4
		ct = fG
		cu = fH
		goto c8
	}
c:
	l4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	v2 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if l4 == v2 {
		goto aG
	}
	aB = bq
	X = l4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(v3) <= uint32(X) {
		goto db
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if wg&7 != 0 {
		goto dc
	}
	l8 = 0
dd:
	aO = l8
	bk = 4294901760
	bl = 1
	aC = aB & -16777216
t:
	uQ = base.I64_extend_i32_u(aC)<<32 | bk | base.I64_extend_i32_u(aO)<<8 | bl
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = uQ
	wj = *(*int32)(unsafe.Add(a, uint32(f)+72))
	wk = *(*int32)(unsafe.Add(a, uint32(wj+X<<2)))
	*(*int64)(unsafe.Add(a, uint32(f))) = uQ
	m.StepsLeft = b - 1
	wl = Fn3096(m, A, l0, wk&1073741823, f)
	a = m.M
	b = m.StepsLeft
	if wl == 0 {
		goto de
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if cv&7 == 0 {
		goto df
	}
	l9 = 0
	aP = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ma = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if base.B2i32(cv&1 == l9)|base.B2i32(uint32(ma) <= uint32(aP)) == l9 {
		goto dg
	}
dh:
	wp = *(*int32)(unsafe.Add(a, uint32(f)+72))
	mb = *(*int32)(unsafe.Add(a, uint32(wp+aP<<2)))
	if mb&1073741824 != 0 {
		goto di
	}
	fK = 0
	if base.B2i32(cv&2 == fK)|(base.B2i32(cv&8 == fK)|base.B2i32(mb&1073741823 == fK))&base.B2i32(uint32(aP) < uint32(ma)) != 0 {
		cw = aP
		goto Q
	}
	wr = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = wr + 1
	cw = aP
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cw + 1
	l = f + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if bu&16 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if Y == aQ {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if bu&7 == 0 {
		goto dj
	}
	md = bu & 1
	cx = *(*int32)(unsafe.Add(a, uint32(l)+48))
	me = int32(*(*uint16)(unsafe.Add(a, uint32(l)+42)))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bu&2 == 0 {
		goto dk
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if md != 0 {
		goto dl
	}
	f0 = Y
	f1 = bv + Y<<2
	cE = cx
	cF = mp
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(f1)))
	if mx&1073741823 != 0 {
		goto d
	}
	if mx&1073741824 != 0 {
		goto dn
	}
	if uint32(f0) < uint32(fN) {
		f2 = cE
		f3 = cF
		goto aI
	}
	mz = cF + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = mz
	f2 = cE
	f3 = mz
aI:
	f4 = f0 + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = f4
	if f4 != aQ {
		f0 = f4
		f1 = f1 + 4
		cE = f2
		cF = f3
		goto dm
	}
d:
	mA = *(*int32)(unsafe.Add(a, uint32(f)+56))
	wu = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if mA != wu {
		aB = aC
		X = mA
		goto da
	}
aG:
	cG = c + 137
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+35)))
	if wv == 12 {
		goto do
	}
	mD = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+24)) = uint8(mD)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 4294901760
	mE = 0
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(mE)
	*(*uint8)(unsafe.Add(a, uint32(cG)+2)) = uint8(mE)
	aq = mD
	goto o
dp:
	lC = 0
	m.StepsLeft = b - 1
	Fn10874(m, lC, lC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	vR = *(*int32)(unsafe.Add(a, uint32(lv)+152))
	lx = vR + ck*20
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+16)))
	if uint32(ly) <= 13 {
		goto dq
	}
dr:
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+17)))
	lA = int32(uint32(vS&2) >> 1)
ds:
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(lA)
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = fn
	vT = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if vT == fn {
		goto dt
	}
	lB = fn
du:
	fo = lB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = fo
	if fo == 0 {
		goto dp
	}
	vW = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(vW+fo<<2-4))) = ck | 1610612736
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+364)))
	if vX == 0 {
		goto dv
	}
dw:
	lD = 1
	goto aF
dq:
	lz = 1
	if lz<<(uint(ly)%32)&12800 != 0 {
		lA = lz
		goto ds
	}
	goto dr
dt:
	m.StepsLeft = b - 1
	vU = Fn1084(m, l0+312, 1)
	a = m.M
	b = m.StepsLeft
	if vU != 0 {
		vV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
		lB = vV
		goto du
	}
	lD = 0
	goto aF
dv:
	vY = *(*int32)(unsafe.Add(a, uint32(A)+56))
	vZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(vZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = vY
	goto dw
de:
	aq = 0
	goto o
c5:
	lE = W
	fp = bt + W<<2
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if v0&1073741823 != 0 {
		goto c
	}
	fq = lE + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = fq
	if fq != aN {
		lE = fq
		fp = fp + 4
		goto dx
	}
	goto c
c6:
	if lF != 0 {
		goto dy
	}
	lN = W
	fw = bt + W<<2
	fx = cm
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = *(*int32)(unsafe.Add(a, uint32(fw)))
	if lO&1073741823 != 0 {
		goto c
	}
	if lO&1073741824 != 0 {
		goto dA
	}
	lQ = fx
dB:
	fy = lN + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = fy
	if fy != aN {
		lN = fy
		fw = fw + 4
		fx = lQ
		goto dz
	}
	goto c
dy:
	fs = W
	cn = bt + W<<2
	ft = cm
	fu = lG
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if lH&1073741823 != 0 {
		goto c
	}
	if uint32(fs) < uint32(fr) {
		goto dD
	}
	lJ = fu
	lK = lH
dE:
	if lK&1073741824 != 0 {
		goto dF
	}
	lM = ft
dG:
	fv = fs + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = fv
	if fv != aN {
		fs = fv
		cn = cn + 4
		ft = lM
		fu = lJ
		goto dC
	}
	goto c
dD:
	lI = fu + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(lI)
	v1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	lJ = lI
	lK = v1
	goto dE
dF:
	lL = ft + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = lL
	lM = lL
	goto dG
dA:
	lP = fx + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = lP
	lQ = lP
	goto dB
c7:
	fz = W
	co = bt + W<<2
	cp = cm
	cq = lG
	cr = lR
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = *(*int32)(unsafe.Add(a, uint32(co)))
	if lS&1073741823 != 0 {
		goto c
	}
	if uint32(fz) < uint32(fr) {
		goto dI
	}
	if lS&1073741824 == 0 {
		lX = cq
		goto aJ
	}
	lV = cq
dJ:
	lW = cp + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = lW
	fA = lW
	fB = lV
	fC = cr
aK:
	fD = fz + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = fD
	if fD != aN {
		fz = fD
		co = co + 4
		cp = fA
		cq = fB
		cr = fC
		goto dH
	}
	goto c
aJ:
	lY = cr + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = lY
	fA = cp
	fB = lX
	fC = lY
	goto aK
dI:
	cs = cq + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(cs)
	lT = *(*int32)(unsafe.Add(a, uint32(co)))
	if lT&1073741824 != 0 {
		lV = cs
		goto dJ
	}
	lU = 0
	if base.B2i32(bs&8 == lU)|base.B2i32(lT&1073741823 == lU) != 0 {
		fA = cp
		fB = cs
		fC = cr
		goto aK
	}
	lX = cs
	goto aJ
c9:
	l2 = ct + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = l2
	fG = l2
	fH = cu
	goto aH
dK:
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+62)))
	aO = 1
	bk = 0
	bl = 4
	aC = wi | aB&-16777216
	goto t
dL:
	aO = 6
	bk = 4294901760
	bl = 3
	aC = aB & -16777216
	goto t
dc:
	aO = 0
	bk = 4294901760
	bl = 8
	aC = aB & -16777216
	goto t
dM:
	wh = *(*int32)(unsafe.Add(a, uint32(f)+68))
	aO = au
	bk = 0
	bl = 6
	aC = wh&16777215 | aB&-16777216
	goto t
db:
	v4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(X) < uint32(v4) {
		goto dN
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(X) < uint32(v6) {
		au = 2
		goto u
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if uint32(X) < uint32(v7) {
		au = 3
		goto u
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(X) < uint32(v8) {
		goto dO
	}
	wa = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if uint32(X) < uint32(wa) {
		au = 5
		goto u
	}
	wb = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if uint32(X) < uint32(wb) {
		goto dP
	}
	l7 = 8
dQ:
	au = l7
u:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if fJ&7 == 0 {
		l8 = au
		goto dd
	}
	wc = *(*int32)(unsafe.Add(a, uint32(f)+72))
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(wc+X<<2)+3)))
	if wd&64 != 0 {
		goto dM
	}
	if fJ&1 != 0 {
		goto dR
	}
dS:
	if fJ&2 == 0 {
		goto dL
	}
	wf = *(*int32)(unsafe.Add(a, uint32(f)+64))
	aO = au
	bk = 0
	bl = 5
	aC = wf&16777215 | aB&-16777216
	goto t
dN:
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if v5&8 != 0 {
		goto dT
	}
	l5 = 1
dU:
	au = l5
	goto u
dT:
	l5 = 3
	goto dU
dO:
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if v9&32 != 0 {
		goto dV
	}
	l6 = 4
dW:
	au = l6
	goto u
dV:
	l6 = 6
	goto dW
dP:
	l7 = 7
	goto dQ
dR:
	we = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(X) < uint32(we) {
		goto dK
	}
	goto dS
df:
	wm = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cw = wm
	goto Q
dg:
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(f)+62)))
	wo = wn + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+62)) = uint16(wo)
	goto dh
di:
	wq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = wq + 1
	cw = aP
	goto Q
dj:
	mc = Y
	fL = bv + Y<<2
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ws = *(*int32)(unsafe.Add(a, uint32(fL)))
	if ws&1073741823 != 0 {
		goto d
	}
	fM = mc + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = fM
	if fM != aQ {
		mc = fM
		fL = fL + 4
		goto dX
	}
	goto d
dk:
	if md != 0 {
		goto dY
	}
	ml = Y
	fS = bv + Y<<2
	fT = cx
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(fS)))
	if mm&1073741823 != 0 {
		goto d
	}
	if mm&1073741824 != 0 {
		goto d0
	}
	mo = fT
d1:
	fU = ml + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = fU
	if fU != aQ {
		ml = fU
		fS = fS + 4
		fT = mo
		goto dZ
	}
	goto d
dY:
	fO = Y
	cy = bv + Y<<2
	fP = cx
	fQ = me
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if mf&1073741823 != 0 {
		goto d
	}
	if uint32(fO) < uint32(fN) {
		goto d3
	}
	mh = fQ
	mi = mf
d4:
	if mi&1073741824 != 0 {
		goto d5
	}
	mk = fP
d6:
	fR = fO + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = fR
	if fR != aQ {
		fO = fR
		cy = cy + 4
		fP = mk
		fQ = mh
		goto d2
	}
	goto d
d3:
	mg = fQ + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+42)) = uint16(mg)
	wt = *(*int32)(unsafe.Add(a, uint32(cy)))
	mh = mg
	mi = wt
	goto d4
d5:
	mj = fP + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = mj
	mk = mj
	goto d6
d0:
	mn = fT + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = mn
	mo = mn
	goto d1
dl:
	fV = Y
	cz = bv + Y<<2
	cA = cx
	cB = me
	cC = mp
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if mq&1073741823 != 0 {
		goto d
	}
	if uint32(fV) < uint32(fN) {
		goto d8
	}
	if mq&1073741824 == 0 {
		mv = cB
		goto aL
	}
	mt = cB
d9:
	mu = cA + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = mu
	fW = mu
	fX = mt
	fY = cC
aM:
	fZ = fV + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = fZ
	if fZ != aQ {
		fV = fZ
		cz = cz + 4
		cA = fW
		cB = fX
		cC = fY
		goto d7
	}
	goto d
aL:
	mw = cC + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = mw
	fW = cA
	fX = mv
	fY = mw
	goto aM
d8:
	cD = cB + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+42)) = uint16(cD)
	mr = *(*int32)(unsafe.Add(a, uint32(cz)))
	if mr&1073741824 != 0 {
		mt = cD
		goto d9
	}
	ms = 0
	if base.B2i32(bu&8 == ms)|base.B2i32(mr&1073741823 == ms) != 0 {
		fW = cA
		fX = cD
		fY = cC
		goto aM
	}
	mv = cD
	goto aL
dn:
	my = cE + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = my
	f2 = my
	f3 = cF
	goto aI
do:
	mB = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+24)) = uint8(mB)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 4294902273
	mC = 0
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(mC)
	*(*uint8)(unsafe.Add(a, uint32(cG)+2)) = uint8(mC)
	aq = mB
	goto o
bT:
	wy = m.G0
	mG = 112
	e = wy - mG
	m.G0 = e
	n = c + mG
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+144))
	if f5 == 0 {
		goto ea
	}
	wK = *(*int32)(unsafe.Add(a, uint32(I)+140))
	cJ = *(*int32)(unsafe.Add(a, uint32(wK+f5<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(I)+144)) = f5 - 1
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+392)))
	if wL == 0 {
		goto aN
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if mH == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, mH)
	a = m.M
	b = m.StepsLeft
aN:
	base.MemoryFill(m, cJ, int32(0), int32(393))
	cK = cJ
aO:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cK
	if cK == 0 {
		goto eb
	}
	wM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(G)+33)))
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = mI
	bw = *(*int32)(unsafe.Add(a, uint32(G)+36))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if mJ == mI {
		goto ec
	}
	f8 = l0
	mL = mJ
ed:
	f9 = *(*int32)(unsafe.Add(a, uint32(mL)+56))
	mM = *(*int32)(unsafe.Add(a, uint32(f8)+320))
	if uint32(mM) <= uint32(f9) {
		goto ee
	}
	wO = *(*int32)(unsafe.Add(a, uint32(f8)+316))
	mN = *(*int32)(unsafe.Add(a, uint32(wO+f9<<2)))
	if mN <= -1879048193 {
		goto ef
	}
	mO = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+101)) = uint16(mO)
	wP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(wP)
	*(*uint8)(unsafe.Add(a, uint32(e)+103)) = uint8(mO)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = mN & 268435455
aP:
	FN = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = FN
	bx = 0
	wQ = m.G0
	Q = wQ - 16
	m.G0 = Q
	mP = 11
	if int32(uint32(wN&64)>>6) != 0 {
		goto eg
	}
	mQ = 10
eh:
	if int32(uint32(wM&256)>>8) != 0 {
		goto ei
	}
	ga = mQ
ej:
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(ga)
	if bw != 0 {
		goto ek
	}
	mX = x + 8
	wT = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if uint32(wT) <= 7 {
		goto el
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cM == 0 {
		goto aQ
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	ge = (0-gd)&7 + gd
	gf = ge + 8
	wV = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if base.B2i32(uint32(wV) < uint32(gf))|base.B2i32(uint32(gf) < uint32(gd)) != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = gf
	if ge != 0 {
		gh = ge
		goto aR
	}
aQ:
	m.StepsLeft = b - 1
	wW = Fn2611(m, mX, 8)
	a = m.M
	b = m.StepsLeft
	gg = wW
em:
	if gg != 0 {
		gh = gg
		goto aR
	}
	wX = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+73)) = uint8(wX)
	n4 = 0
en:
	m.G0 = Q + 16
	if n4 == 0 {
		a0 = bx
		goto q
	}
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = xv
	da = *(*int32)(unsafe.Add(a, uint32(e)+108))
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+156))
	if uint32(da) < uint32(n6) {
		goto eo
	}
	m.StepsLeft = b - 1
	Fn10874(m, da, n6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	wA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f6 = wA + 1
	wB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(wB) < uint32(f6) {
		goto ep
	}
eq:
	wD = *(*int32)(unsafe.Add(a, uint32(I)+148))
	if uint32(wD) < uint32(f6) {
		goto er
	}
es:
	m.StepsLeft = b - 1
	cI = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		base.MemoryFill(m, cI, int32(0), int32(400))
		wG = *(*int32)(unsafe.Add(a, uint32(I)))
		wH = *(*int32)(unsafe.Add(a, uint32(I)+4))
		*(*int32)(unsafe.Add(a, uint32(wG+wH<<2))) = cI
		wI = *(*int32)(unsafe.Add(a, uint32(I)+4))
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = wI + 1
		cK = cI
		goto aO
	}
aS:
	wJ = 1
	*(*uint8)(unsafe.Add(a, uint32(wz)+73)) = uint8(wJ)
	cK = 0
	goto aO
ep:
	m.StepsLeft = b - 1
	wC = Fn2953(m, I, 1)
	a = m.M
	b = m.StepsLeft
	if wC == 0 {
		goto aS
	}
	goto eq
er:
	wE = *(*int32)(unsafe.Add(a, uint32(I)+144))
	m.StepsLeft = b - 1
	wF = Fn2953(m, I+140, f6-wE)
	a = m.M
	b = m.StepsLeft
	if wF == 0 {
		goto aS
	}
	goto es
q:
	m.G0 = e + 112
	if a0 == 0 {
		goto n
	}
	bZ = b9
	goto A
eb:
	a0 = 0
	goto q
R:
	a0 = hS
	goto q
aT:
	py = 1
	yD = px + py
	*(*uint16)(unsafe.Add(a, uint32(n)+50)) = uint16(yD)
	hS = py
	goto R
aU:
	px = 1
	goto aT
ee:
	yB = m.G0
	dD = yB - 16
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = mM
	*(*int32)(unsafe.Add(a, uint32(dD))) = f9
	m.StepsLeft = b - 1
	yC = Fn10873(m, 8584077, dD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = yC
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = 0
	goto aP
ec:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f7 == 0 {
		goto aV
	}
	mK = *(*int32)(unsafe.Add(a, uint32(f7)+420))
	if mK == 0 {
		goto aV
	}
	f8 = f7
	mL = mK
	goto ed
ef:
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = 0
	goto aP
eg:
	mQ = mP
	goto eh
ei:
	ga = mP
	goto ej
et:
	xt = m.G0
	c9 = xt - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = mU
	*(*int32)(unsafe.Add(a, uint32(c9))) = gc
	m.StepsLeft = b - 1
	xu = Fn10873(m, 8584077, c9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = xu
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = gi
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(gi)
	gj = m.G0
	g = gj + -64
	m.G0 = g
	if ga != 11 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = 8589934592
	cN = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+50)) = uint16(cN)
	wY = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(wY)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cN
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cN
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aR + 8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aS
	o = gj + -56
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if by&16 == cN {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if Z == aT {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if by&7 == 0 {
		goto eu
	}
	mZ = by & 1
	cO = *(*int32)(unsafe.Add(a, uint32(o)+48))
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+42)))
	gm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if by&2 == 0 {
		goto ev
	}
	nb = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if mZ != 0 {
		goto ew
	}
	gA = Z
	gB = bz + Z<<2
	cV = cO
	cW = nb
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = *(*int32)(unsafe.Add(a, uint32(gB)))
	if nj&1073741823 != 0 {
		goto e
	}
	if nj&1073741824 != 0 {
		goto ey
	}
	if uint32(gA) < uint32(gm) {
		gC = cV
		gD = cW
		goto aX
	}
	nl = cW + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = nl
	gC = cV
	gD = nl
aX:
	gE = gA + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = gE
	if gE != aT {
		gA = gE
		gB = gB + 4
		cV = gC
		cW = gD
		goto ex
	}
e:
	nm = *(*int32)(unsafe.Add(a, uint32(g)+44))
	w1 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if nm != w1 {
		goto ez
	}
eA:
	xa = *(*int32)(unsafe.Add(a, uint32(g)+52))
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	if xb&2 != 0 {
		goto eB
	}
	nP = 16777216
eC:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if nQ == 2 {
		goto aW
	}
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if xc != 0 {
		goto z
	}
	xd = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(xd)
	*(*int32)(unsafe.Add(a, uint32(Q))) = nQ
aW:
	m.G0 = g - -64
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(e+108))) = c7
	if 268435456 <= uint32(c7) {
		goto eD
	}
	xf = *(*int32)(unsafe.Add(a, uint32(x)+160))
	if c7 == xf {
		goto eE
	}
	nR = c7
eF:
	g0 = nR + 1
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = g0
	if g0 != 0 {
		goto eG
	}
	nS = 0
	m.StepsLeft = b - 1
	Fn10874(m, nS, nS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	mR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if mR == 0 {
		aR = bw
		goto S
	}
	gb = bw + 8
	mS = mR
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(gb)))
	if mT&805306368 == 268435456 {
		goto eI
	}
eJ:
	mW = mS - 1
	if mW != 0 {
		gb = gb + 4
		mS = mW
		goto eH
	}
	aR = bw
	goto S
eI:
	gc = mT & 268435455
	mU = *(*int32)(unsafe.Add(a, uint32(x)+276))
	if uint32(mU) <= uint32(gc) {
		goto et
	}
	wR = *(*int32)(unsafe.Add(a, uint32(x)+272))
	mV = *(*int32)(unsafe.Add(a, uint32(wR+gc<<2)))
	wS = *(*int32)(unsafe.Add(a, uint32(mV)+8))
	*(*int32)(unsafe.Add(a, uint32(mV)+8)) = wS | 6
	goto eJ
aR:
	*(*int64)(unsafe.Add(a, uint32(gh))) = 0
	aR = gh
	goto S
el:
	m.StepsLeft = b - 1
	wU = Fn2612(m, mX, 8)
	a = m.M
	b = m.StepsLeft
	gg = wU
	goto em
eu:
	mY = Z
	gk = bz + Z<<2
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if wZ&1073741823 != 0 {
		goto e
	}
	gl = mY + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = gl
	if gl != aT {
		mY = gl
		gk = gk + 4
		goto eK
	}
	goto e
ev:
	if mZ != 0 {
		goto eL
	}
	m7 = Z
	gs = bz + Z<<2
	gt = cO
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if m8&1073741823 != 0 {
		goto e
	}
	if m8&1073741824 != 0 {
		goto eN
	}
	na = gt
eO:
	gu = m7 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = gu
	if gu != aT {
		m7 = gu
		gs = gs + 4
		gt = na
		goto eM
	}
	goto e
eL:
	gn = Z
	cP = bz + Z<<2
	gp = cO
	gq = m0
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if m1&1073741823 != 0 {
		goto e
	}
	if uint32(gn) < uint32(gm) {
		goto eQ
	}
	m3 = gq
	m4 = m1
eR:
	if m4&1073741824 != 0 {
		goto eS
	}
	m6 = gp
eT:
	gr = gn + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = gr
	if gr != aT {
		gn = gr
		cP = cP + 4
		gp = m6
		gq = m3
		goto eP
	}
	goto e
eQ:
	m2 = gq + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(m2)
	w0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	m3 = m2
	m4 = w0
	goto eR
eS:
	m5 = gp + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = m5
	m6 = m5
	goto eT
eN:
	m9 = gt + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = m9
	na = m9
	goto eO
ew:
	gv = Z
	cQ = bz + Z<<2
	cR = cO
	cS = m0
	cT = nb
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if nc&1073741823 != 0 {
		goto e
	}
	if uint32(gv) < uint32(gm) {
		goto eV
	}
	if nc&1073741824 == 0 {
		nh = cS
		goto aY
	}
	nf = cS
eW:
	ng = cR + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ng
	gw = ng
	gx = nf
	gy = cT
aZ:
	gz = gv + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = gz
	if gz != aT {
		gv = gz
		cQ = cQ + 4
		cR = gw
		cS = gx
		cT = gy
		goto eU
	}
	goto e
aY:
	ni = cT + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = ni
	gw = cR
	gx = nh
	gy = ni
	goto aZ
eV:
	cU = cS + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(cU)
	nd = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if nd&1073741824 != 0 {
		nf = cU
		goto eW
	}
	ne = 0
	if base.B2i32(by&8 == ne)|base.B2i32(nd&1073741823 == ne) != 0 {
		gw = cR
		gx = cU
		gy = cT
		goto aZ
	}
	nh = cU
	goto aY
ey:
	nk = cV + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = nk
	gC = nk
	gD = cW
	goto aX
ez:
	bA = nm
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	if cX&7 == 0 {
		goto T
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.B2i32(cX&1 == nn)|base.B2i32(uint32(no) <= uint32(bA)) == nn {
		goto eY
	}
eZ:
	w4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	np = *(*int32)(unsafe.Add(a, uint32(w4+bA<<2)))
	if np&1073741824 != 0 {
		goto e0
	}
	gF = 0
	if base.B2i32(cX&2 == gF)|(base.B2i32(cX&8 == gF)|base.B2i32(np&1073741823 == gF))&base.B2i32(uint32(bA) < uint32(no)) != 0 {
		goto T
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = w6 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bA + 1
	p = gj + -56
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if bB&16 == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if aa == aU {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if bB&7 == 0 {
		goto e1
	}
	nr = bB & 1
	cY = *(*int32)(unsafe.Add(a, uint32(p)+48))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(p)+42)))
	gI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bB&2 == 0 {
		goto e2
	}
	nD = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if nr != 0 {
		goto e3
	}
	gV = aa
	gW = bC + aa<<2
	c5 = cY
	c6 = nD
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(gW)))
	if nL&1073741823 != 0 {
		goto f
	}
	if nL&1073741824 != 0 {
		goto e5
	}
	if uint32(gV) < uint32(gI) {
		gX = c5
		gY = c6
		goto a0
	}
	nN = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = nN
	gX = c5
	gY = nN
a0:
	gZ = gV + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = gZ
	if gZ != aU {
		gV = gZ
		gW = gW + 4
		c5 = gX
		c6 = gY
		goto e4
	}
f:
	nO = *(*int32)(unsafe.Add(a, uint32(g)+44))
	w9 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if nO != w9 {
		bA = nO
		goto eX
	}
	goto eA
eY:
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+50)))
	w3 = w2 + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+50)) = uint16(w3)
	goto eZ
e0:
	w5 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = w5 + 1
	goto T
e1:
	nq = aa
	gG = bC + aa<<2
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if w7&1073741823 != 0 {
		goto f
	}
	gH = nq + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = gH
	if gH != aU {
		nq = gH
		gG = gG + 4
		goto e6
	}
	goto f
e2:
	if nr != 0 {
		goto e7
	}
	nz = aa
	gN = bC + aa<<2
	gO = cY
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = *(*int32)(unsafe.Add(a, uint32(gN)))
	if nA&1073741823 != 0 {
		goto f
	}
	if nA&1073741824 != 0 {
		goto e9
	}
	nC = gO
fa:
	gP = nz + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = gP
	if gP != aU {
		nz = gP
		gN = gN + 4
		gO = nC
		goto e8
	}
	goto f
e7:
	gJ = aa
	cZ = bC + aa<<2
	gK = cY
	gL = ns
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if nt&1073741823 != 0 {
		goto f
	}
	if uint32(gJ) < uint32(gI) {
		goto fc
	}
	nv = gL
	nw = nt
fd:
	if nw&1073741824 != 0 {
		goto fe
	}
	ny = gK
ff:
	gM = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = gM
	if gM != aU {
		gJ = gM
		cZ = cZ + 4
		gK = ny
		gL = nv
		goto fb
	}
	goto f
fc:
	nu = gL + 1
	*(*uint16)(unsafe.Add(a, uint32(p)+42)) = uint16(nu)
	w8 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	nv = nu
	nw = w8
	goto fd
fe:
	nx = gK + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nx
	ny = nx
	goto ff
e9:
	nB = gO + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nB
	nC = nB
	goto fa
e3:
	gQ = aa
	c0 = bC + aa<<2
	c1 = cY
	c2 = ns
	c3 = nD
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c0)))
	if nE&1073741823 != 0 {
		goto f
	}
	if uint32(gQ) < uint32(gI) {
		goto fh
	}
	if nE&1073741824 == 0 {
		nJ = c2
		goto a1
	}
	nH = c2
fi:
	nI = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nI
	gR = nI
	gS = nH
	gT = c3
a2:
	gU = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = gU
	if gU != aU {
		gQ = gU
		c0 = c0 + 4
		c1 = gR
		c2 = gS
		c3 = gT
		goto fg
	}
	goto f
a1:
	nK = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = nK
	gR = c1
	gS = nJ
	gT = nK
	goto a2
fh:
	c4 = c2 + 1
	*(*uint16)(unsafe.Add(a, uint32(p)+42)) = uint16(c4)
	nF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if nF&1073741824 != 0 {
		nH = c4
		goto fi
	}
	nG = 0
	if base.B2i32(bB&8 == nG)|base.B2i32(nF&1073741823 == nG) != 0 {
		gR = c1
		gS = c4
		gT = c3
		goto a2
	}
	nJ = c4
	goto a1
e5:
	nM = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nM
	gX = nM
	gY = c6
	goto a0
eB:
	nP = xa
	goto eC
F:
	n4 = c8
	goto en
eD:
	xe = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+74)) = uint8(xe)
	c8 = 0
	goto F
eG:
	uR = *(*int64)(unsafe.Add(a, uint32(e+24)))
	e6 = *(*int64)(unsafe.Add(a, uint32(Q)))
	xj = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(Q+15))))
	xl = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aD = xl + g0*20
	g1 = 0
	*(*uint16)(unsafe.Add(a, uint32(aD-2))) = uint16(g1)
	*(*uint8)(unsafe.Add(a, uint32(aD-4))) = uint8(xk)
	*(*int32)(unsafe.Add(a, uint32(aD-8))) = g1
	*(*int32)(unsafe.Add(a, uint32(aD-16))) = xj
	xm = base.B2i32(e6&1095216660480 == 0)
	if e6&1095216660480 == 0 {
		goto fj
	}
	nT = base.I32_wrap_i64(e6)
fk:
	*(*int32)(unsafe.Add(a, uint32(aD-12))) = nT
	nU = base.I32_wrap_i64(int64(uint64(uR)>>32)) & 255
	if nU != 0 {
		goto fl
	}
	nV = 0
fm:
	*(*int32)(unsafe.Add(a, uint32(aD-20))) = nV
	nW = 0
	if e6&1095216660480 == 0 {
		goto fn
	}
	nX = 2
fo:
	xn = base.B2i32(nU != nW) | nX
	*(*uint8)(unsafe.Add(a, uint32(aD-3))) = uint8(xn)
	nY = *(*int32)(unsafe.Add(a, uint32(x)+188))
	xo = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if nY == xo {
		goto fp
	}
	nZ = nY
fq:
	xr = *(*int32)(unsafe.Add(a, uint32(x)+184))
	*(*int32)(unsafe.Add(a, uint32(xr+nZ<<2))) = aR
	xs = *(*int32)(unsafe.Add(a, uint32(x)+188))
	n0 = 1
	*(*int32)(unsafe.Add(a, uint32(x)+188)) = xs + n0
	c8 = n0
	goto F
fr:
	xi = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+73)) = uint8(xi)
	c8 = 0
	goto F
eE:
	m.StepsLeft = b - 1
	xg = Fn3253(m, x+152)
	a = m.M
	b = m.StepsLeft
	if xg == 0 {
		goto fr
	}
	xh = *(*int32)(unsafe.Add(a, uint32(x)+156))
	nR = xh
	goto eF
fj:
	nT = g1
	goto fk
fl:
	nV = base.I32_wrap_i64(uR)
	goto fm
fn:
	nX = nW
	goto fo
fs:
	n1 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if n1 != 0 {
		goto ft
	}
	n3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, n3, n3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	m.StepsLeft = b - 1
	xp = Fn3372(m, x+184)
	a = m.M
	b = m.StepsLeft
	if xp == 0 {
		goto fs
	}
	xq = *(*int32)(unsafe.Add(a, uint32(x)+188))
	nZ = xq
	goto fq
ft:
	n2 = 1
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = n1 - n2
	*(*uint8)(unsafe.Add(a, uint32(cL)+73)) = uint8(n2)
	c8 = 0
	goto F
a3:
	if od == 0 {
		a0 = bx
		goto q
	}
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if xF&1 == 0 {
		goto fu
	}
fv:
	db = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if db == 0 {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = db + 8
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 8589934592
	dc = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+82)) = uint16(dc)
	xH = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(xH)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = dc
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dc
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	q = e + 40
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if bD&16 == dc {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ab == aW {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if bD&7 == 0 {
		goto fw
	}
	of = bD & 1
	dd = *(*int32)(unsafe.Add(a, uint32(q)+48))
	og = int32(*(*uint16)(unsafe.Add(a, uint32(q)+42)))
	g6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bD&2 == 0 {
		goto fx
	}
	or = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if of != 0 {
		goto fy
	}
	hj = ab
	hk = bE + ab<<2
	dk = dd
	dl = or
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = *(*int32)(unsafe.Add(a, uint32(hk)))
	if oz&1073741823 != 0 {
		goto g
	}
	if oz&1073741824 != 0 {
		goto fA
	}
	if uint32(hj) < uint32(g6) {
		hl = dk
		hm = dl
		goto a4
	}
	oB = dl + 1
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = oB
	hl = dk
	hm = oB
a4:
	hn = hj + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = hn
	if hn != aW {
		hj = hn
		hk = hk + 4
		dk = hl
		dl = hm
		goto fz
	}
g:
	oC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	xK = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if oC != xK {
		goto fB
	}
fC:
	hL = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = hL
	yb = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if uint32(hL) <= uint32(yb) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = hL
U:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+56))
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if yd == 1 {
		goto fD
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(pi) <= uint32(dx) {
		k1 = pi
		k2 = dx
		goto J
	}
	yt = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	pj = *(*int32)(unsafe.Add(a, uint32(yt+dx<<2)))
	if pj < -1879048192 {
		goto fE
	}
	dz = pj & 268435455
fF:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	dA = *(*int32)(unsafe.Add(a, uint32(hO)+156))
	if uint32(dA) <= uint32(dz) {
		k1 = dA
		k2 = dz
		goto J
	}
	pk = *(*int32)(unsafe.Add(a, uint32(hO)+152))
	pl = pk + dz*20
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(pl)+17)))
	if yu&1 == 0 {
		goto a5
	}
	dB = *(*int32)(unsafe.Add(a, uint32(pl)))
	if dB == -1 {
		goto a5
	}
	if uint32(dB) < uint32(dA) {
		goto fG
	}
	k1 = dA
	k2 = dB
	goto J
fH:
	oc = 0
	m.StepsLeft = b - 1
	Fn10874(m, oc, oc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	xw = *(*int32)(unsafe.Add(a, uint32(n5)+152))
	n7 = xw + da*20
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+16)))
	if uint32(n8) <= 13 {
		goto fI
	}
fJ:
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+17)))
	oa = int32(uint32(xx&2) >> 1)
fK:
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(oa)
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = g2
	xy = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if xy == g2 {
		goto fL
	}
	ob = g2
fM:
	g3 = ob + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = g3
	if g3 == 0 {
		goto fH
	}
	xB = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(xB+g3<<2-4))) = da | 1610612736
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+364)))
	if xC == 0 {
		goto fN
	}
fO:
	od = 1
	goto a3
fI:
	n9 = 1
	if n9<<(uint(n8)%32)&12800 != 0 {
		oa = n9
		goto fK
	}
	goto fJ
fL:
	m.StepsLeft = b - 1
	xz = Fn1084(m, l0+312, 1)
	a = m.M
	b = m.StepsLeft
	if xz != 0 {
		xA = *(*int32)(unsafe.Add(a, uint32(l0)+320))
		ob = xA
		goto fM
	}
	od = 0
	goto a3
fN:
	xD = *(*int32)(unsafe.Add(a, uint32(n)+56))
	xE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(xE)
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = xD
	goto fO
fP:
	pc = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+25)) = uint16(pc)
	yc = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(yc)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 4294901760
	*(*uint8)(unsafe.Add(a, uint32(n)+27)) = uint8(pc)
	goto U
fu:
	xG = int32(*(*uint16)(unsafe.Add(a, uint32(G)+33)))
	if xG&64 == 0 {
		goto fP
	}
	goto fv
fw:
	oe = ab
	g4 = bE + ab<<2
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xI = *(*int32)(unsafe.Add(a, uint32(g4)))
	if xI&1073741823 != 0 {
		goto g
	}
	g5 = oe + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = g5
	if g5 != aW {
		oe = g5
		g4 = g4 + 4
		goto fQ
	}
	goto g
fx:
	if of != 0 {
		goto fR
	}
	on = ab
	hb = bE + ab<<2
	hc = dd
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(hb)))
	if oo&1073741823 != 0 {
		goto g
	}
	if oo&1073741824 != 0 {
		goto fT
	}
	oq = hc
fU:
	hd = on + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = hd
	if hd != aW {
		on = hd
		hb = hb + 4
		hc = oq
		goto fS
	}
	goto g
fR:
	g7 = ab
	de = bE + ab<<2
	g8 = dd
	g9 = og
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = *(*int32)(unsafe.Add(a, uint32(de)))
	if oh&1073741823 != 0 {
		goto g
	}
	if uint32(g7) < uint32(g6) {
		goto fW
	}
	oj = g9
	ok = oh
fX:
	if ok&1073741824 != 0 {
		goto fY
	}
	om = g8
fZ:
	ha = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = ha
	if ha != aW {
		g7 = ha
		de = de + 4
		g8 = om
		g9 = oj
		goto fV
	}
	goto g
fW:
	oi = g9 + 1
	*(*uint16)(unsafe.Add(a, uint32(q)+42)) = uint16(oi)
	xJ = *(*int32)(unsafe.Add(a, uint32(de)))
	oj = oi
	ok = xJ
	goto fX
fY:
	ol = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = ol
	om = ol
	goto fZ
fT:
	op = hc + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = op
	oq = op
	goto fU
fy:
	he = ab
	df = bE + ab<<2
	dg = dd
	dh = og
	di = or
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = *(*int32)(unsafe.Add(a, uint32(df)))
	if os&1073741823 != 0 {
		goto g
	}
	if uint32(he) < uint32(g6) {
		goto f1
	}
	if os&1073741824 == 0 {
		ox = dh
		goto a6
	}
	ov = dh
f2:
	ow = dg + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = ow
	hf = ow
	hg = ov
	hh = di
a7:
	hi = he + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = hi
	if hi != aW {
		he = hi
		df = df + 4
		dg = hf
		dh = hg
		di = hh
		goto f0
	}
	goto g
a6:
	oy = di + 1
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = oy
	hf = dg
	hg = ox
	hh = oy
	goto a7
f1:
	dj = dh + 1
	*(*uint16)(unsafe.Add(a, uint32(q)+42)) = uint16(dj)
	ot = *(*int32)(unsafe.Add(a, uint32(df)))
	if ot&1073741824 != 0 {
		ov = dj
		goto f2
	}
	ou = 0
	if base.B2i32(bD&8 == ou)|base.B2i32(ot&1073741823 == ou) != 0 {
		hf = dg
		hg = dj
		hh = di
		goto a7
	}
	ox = dj
	goto a6
fA:
	oA = dk + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = oA
	hl = oA
	hm = dl
	goto a4
fB:
	ac = oC
	bF = db
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if uint32(oD) <= 16777215 {
		goto f4
	}
f5:
	oF = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, oF, 293, oF)
	a = m.M
	b = m.StepsLeft
	hS = bx
	goto R
f6:
	xL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if uint32(xL) <= uint32(ac) {
		goto f7
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if xX&7 != 0 {
		goto f8
	}
	oJ = 0
f9:
	aE = bF & -16777216
	aX = oJ
	bm = 1
	bn = 4294901760
v:
	uS = base.I64_extend_i32_u(aE)<<32 | bn | base.I64_extend_i32_u(aX)<<8 | bm
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = uS
	xZ = *(*int32)(unsafe.Add(a, uint32(e)+92))
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ+ac<<2)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = uS
	m.StepsLeft = b - 1
	x1 = Fn3096(m, n, l0, x0&1073741823, e+16)
	a = m.M
	b = m.StepsLeft
	if x1 == 0 {
		hS = bx
		goto R
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if dm&7 == 0 {
		goto ga
	}
	oK = 0
	aY = *(*int32)(unsafe.Add(a, uint32(e)+76))
	oL = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if base.B2i32(dm&1 == oK)|base.B2i32(uint32(oL) <= uint32(aY)) == oK {
		goto gb
	}
gc:
	x5 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	oM = *(*int32)(unsafe.Add(a, uint32(x5+aY<<2)))
	if oM&1073741824 != 0 {
		goto gd
	}
	hq = 0
	if base.B2i32(dm&2 == hq)|(base.B2i32(dm&8 == hq)|base.B2i32(oM&1073741823 == hq))&base.B2i32(uint32(aY) < uint32(oL)) != 0 {
		dn = aY
		goto V
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = x7 + 1
	dn = aY
V:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = dn + 1
	r = e + 40
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+40)))
	if bG&16 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if ad == aZ {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if bG&7 == 0 {
		goto ge
	}
	oO = bG & 1
	do = *(*int32)(unsafe.Add(a, uint32(r)+48))
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(r)+42)))
	ht = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bG&2 == 0 {
		goto gf
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if oO != 0 {
		goto gg
	}
	hG = ad
	hH = bH + ad<<2
	dv = do
	dw = o0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if o8&1073741823 != 0 {
		goto h
	}
	if o8&1073741824 != 0 {
		goto gi
	}
	if uint32(hG) < uint32(ht) {
		hI = dv
		hJ = dw
		goto a8
	}
	pa = dw + 1
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = pa
	hI = dv
	hJ = pa
a8:
	hK = hG + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hK
	if hK != aZ {
		hG = hK
		hH = hH + 4
		dv = hI
		dw = hJ
		goto gh
	}
h:
	pb = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ya = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if pb != ya {
		ac = pb
		bF = aE
		goto f3
	}
	goto fC
f4:
	oE = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if uint32(oE) < 16777216 {
		goto f6
	}
	goto f5
f8:
	aE = bF & -16777216
	aX = 0
	bm = 8
	bn = 4294901760
	goto v
gj:
	aE = oE | bF&-16777216
	aX = av
	bm = 6
	bn = 0
	goto v
gk:
	aE = oD | hp
	aX = av
	bm = 5
	bn = 0
	goto v
gl:
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+82)))
	aE = hp | xY
	aX = 1
	bm = 4
	bn = 0
	goto v
f7:
	xM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if uint32(ac) < uint32(xM) {
		goto gm
	}
	xO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if uint32(ac) < uint32(xO) {
		av = 2
		goto w
	}
	xP = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if uint32(ac) < uint32(xP) {
		av = 3
		goto w
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(ac) < uint32(xQ) {
		goto gn
	}
	xS = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if uint32(ac) < uint32(xS) {
		av = 5
		goto w
	}
	xT = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if uint32(ac) < uint32(xT) {
		goto gp
	}
	oI = 8
gq:
	av = oI
w:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if ho&7 == 0 {
		oJ = av
		goto f9
	}
	xU = *(*int32)(unsafe.Add(a, uint32(e)+92))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(xU+ac<<2)+3)))
	if xV&64 != 0 {
		goto gj
	}
	hp = bF & -16777216
	if ho&1 != 0 {
		goto gr
	}
gs:
	if ho&2 != 0 {
		goto gk
	}
	aE = hp
	aX = 6
	bm = 3
	bn = 4294901760
	goto v
gm:
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if xN&8 != 0 {
		goto gt
	}
	oG = 1
gu:
	av = oG
	goto w
gt:
	oG = 3
	goto gu
gn:
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if xR&32 != 0 {
		goto gv
	}
	oH = 4
gw:
	av = oH
	goto w
gv:
	oH = 6
	goto gw
gp:
	oI = 7
	goto gq
gr:
	xW = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if uint32(ac) < uint32(xW) {
		goto gl
	}
	goto gs
ga:
	x2 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	dn = x2
	goto V
gb:
	x3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+82)))
	x4 = x3 + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+82)) = uint16(x4)
	goto gc
gd:
	x6 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = x6 + 1
	dn = aY
	goto V
ge:
	oN = ad
	hr = bH + ad<<2
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if x8&1073741823 != 0 {
		goto h
	}
	hs = oN + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hs
	if hs != aZ {
		oN = hs
		hr = hr + 4
		goto gx
	}
	goto h
gf:
	if oO != 0 {
		goto gy
	}
	oW = ad
	hy = bH + ad<<2
	hz = do
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oX = *(*int32)(unsafe.Add(a, uint32(hy)))
	if oX&1073741823 != 0 {
		goto h
	}
	if oX&1073741824 != 0 {
		goto gA
	}
	oZ = hz
gB:
	hA = oW + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hA
	if hA != aZ {
		oW = hA
		hy = hy + 4
		hz = oZ
		goto gz
	}
	goto h
gy:
	hu = ad
	dp = bH + ad<<2
	hv = do
	hw = oP
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if oQ&1073741823 != 0 {
		goto h
	}
	if uint32(hu) < uint32(ht) {
		goto gD
	}
	oS = hw
	oT = oQ
gE:
	if oT&1073741824 != 0 {
		goto gF
	}
	oV = hv
gG:
	hx = hu + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hx
	if hx != aZ {
		hu = hx
		dp = dp + 4
		hv = oV
		hw = oS
		goto gC
	}
	goto h
gD:
	oR = hw + 1
	*(*uint16)(unsafe.Add(a, uint32(r)+42)) = uint16(oR)
	x9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	oS = oR
	oT = x9
	goto gE
gF:
	oU = hv + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = oU
	oV = oU
	goto gG
gA:
	oY = hz + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = oY
	oZ = oY
	goto gB
gg:
	hB = ad
	dq = bH + ad<<2
	dr = do
	ds = oP
	dt = o0
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if o1&1073741823 != 0 {
		goto h
	}
	if uint32(hB) < uint32(ht) {
		goto gI
	}
	if o1&1073741824 == 0 {
		o6 = ds
		goto a9
	}
	o4 = ds
gJ:
	o5 = dr + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = o5
	hC = o5
	hD = o4
	hE = dt
ba:
	hF = hB + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hF
	if hF != aZ {
		hB = hF
		dq = dq + 4
		dr = hC
		ds = hD
		dt = hE
		goto gH
	}
	goto h
a9:
	o7 = dt + 1
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = o7
	hC = dr
	hD = o6
	hE = o7
	goto ba
gI:
	du = ds + 1
	*(*uint16)(unsafe.Add(a, uint32(r)+42)) = uint16(du)
	o2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if o2&1073741824 != 0 {
		o4 = du
		goto gJ
	}
	o3 = 0
	if base.B2i32(bG&8 == o3)|base.B2i32(o2&1073741823 == o3) != 0 {
		hC = dr
		hD = du
		hE = dt
		goto ba
	}
	o6 = du
	goto a9
gi:
	o9 = dv + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = o9
	hI = o9
	hJ = dw
	goto a8
W:
	pq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if pq != 0 {
		goto gK
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dC == 0 {
		hP = l0
		goto bb
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dC)+420))
	if pr == 0 {
		hP = dC
		goto bb
	}
	ps = dC
	pt = pr
gL:
	yw = int32(*(*uint16)(unsafe.Add(a, uint32(pt)+50)))
	pv = ps
	hR = yw
gM:
	if uint32(hR) < 65535 {
		px = hR
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8471142
	pw = 0
	m.StepsLeft = b - 1
	Fn2962(m, pv, pw, 136, e)
	a = m.M
	b = m.StepsLeft
	a0 = pw
	goto q
fD:
	ye = 215
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pd = dy + 5
	if pd < 0 {
		goto gN
	}
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(yh-dy) <= 4 {
		goto gO
	}
	pe = pd
gP:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pe
	yk = 25498680
	yl = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if yl&1 != 0 {
		goto gQ
	}
gR:
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pf = yn + dy
	*(*int32)(unsafe.Add(a, uint32(pf)+1)) = dx
	*(*uint8)(unsafe.Add(a, uint32(pf))) = uint8(ye)
	pg = int32(*(*int8)(unsafe.Add(a, _consts[7])))
	if 0 <= pg {
		ph = pg
		goto gS
	}
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(yo+dy)+1)))
	ph = yp + 2
gS:
	yq = int32(*(*int8)(unsafe.Add(a, _consts[8])))
	yr = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hM = yq + (yr - ph)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hM
	ys = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ys) < uint32(hM) {
		goto gT
	}
gU:
	hN = 1
bc:
	if hN != 0 {
		goto W
	}
	a0 = bx
	goto q
gN:
	yf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yg = 1
	*(*uint8)(unsafe.Add(a, uint32(yf)+74)) = uint8(yg)
	hN = 0
	goto bc
gO:
	m.StepsLeft = b - 1
	yi = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if yi != 0 {
		yj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		pe = yj + 5
		goto gP
	}
	hN = 0
	goto bc
gQ:
	ym = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ym + 1
	goto gR
gT:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hM
	goto gU
fE:
	dz = -1
	goto fF
X:
	pp = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+25)) = uint16(pp)
	yv = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(yv)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 4294902273
	*(*uint8)(unsafe.Add(a, uint32(n)+27)) = uint8(pp)
	goto W
bd:
	if po != 13 {
		goto W
	}
	goto X
fG:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pk+dB*20)+16)))
	if pn == 12 {
		goto X
	}
	po = pn
	goto bd
a5:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+396)))
	if pm != 12 {
		po = pm
		goto bd
	}
	goto X
bb:
	pu = *(*int32)(unsafe.Add(a, uint32(hP)+400))
	hQ = *(*int32)(unsafe.Add(a, uint32(pu)+460))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+52)))
	switch yx {
	case 0:
		goto gV
	case 1:
		goto gW
	case 2:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	ps = l0
	pt = pq
	goto gL
Y:
	yA = *(*int32)(unsafe.Add(a, uint32(pu)+388))
	pv = hP
	hR = yA
	goto gM
gW:
	yz = *(*int32)(unsafe.Add(a, uint32(hQ)+48))
	if yz == -1 {
		goto aU
	}
	goto Y
gV:
	yy = *(*int32)(unsafe.Add(a, uint32(hQ)+40))
	if yy != 0 {
		goto Y
	}
	goto aU
bU:
	yG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hU = yG + 1
	yH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(yH) < uint32(hU) {
		goto gX
	}
gY:
	yJ = *(*int32)(unsafe.Add(a, uint32(J)+148))
	if uint32(yJ) < uint32(hU) {
		goto gZ
	}
g0:
	m.StepsLeft = b - 1
	dE = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		base.MemoryFill(m, dE, int32(0), int32(400))
		yM = *(*int32)(unsafe.Add(a, uint32(J)))
		yN = *(*int32)(unsafe.Add(a, uint32(J)+4))
		*(*int32)(unsafe.Add(a, uint32(yM+yN<<2))) = dE
		yO = *(*int32)(unsafe.Add(a, uint32(J)+4))
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = yO + 1
		dG = dE
		goto ao
	}
be:
	yP = 1
	*(*uint8)(unsafe.Add(a, uint32(yF)+73)) = uint8(yP)
	dG = 0
	goto ao
gX:
	m.StepsLeft = b - 1
	yI = Fn2953(m, J, 1)
	a = m.M
	b = m.StepsLeft
	if yI == 0 {
		goto be
	}
	goto gY
gZ:
	yK = *(*int32)(unsafe.Add(a, uint32(J)+144))
	m.StepsLeft = b - 1
	yL = Fn2953(m, J+140, hU-yK)
	a = m.M
	b = m.StepsLeft
	if yL == 0 {
		goto be
	}
	goto g0
b:
	m.G0 = d + 96
	if S == 0 {
		goto n
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(Bd)+5)))
	if Be&64 == 0 {
		bZ = b9
		goto A
	}
	Bf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(Bf)
	jQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(jQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(jQ)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0
	bZ = jQ
	goto A
bV:
	S = 0
	goto b
Z:
	S = 0
	goto b
bW:
	yS = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	hV = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	yT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	yU = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	yV = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	hW = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aF + 24
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 21474836480
	hX = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(hX)
	yW = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(yW)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = hX
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = hW
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = hW
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hW
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = yV
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = yU
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = yT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hV
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hV
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hV
	s = d + 40
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if bI&16 == hX {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if ae == a1 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if bI&7 == 0 {
		goto g1
	}
	pB = bI & 1
	dH = *(*int32)(unsafe.Add(a, uint32(s)+48))
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(s)+42)))
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bI&2 == 0 {
		goto g2
	}
	pN = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if pB != 0 {
		goto g3
	}
	id = ae
	ie = bJ + ae<<2
	dO = dH
	dP = pN
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ie)))
	if pV&1073741823 != 0 {
		goto i
	}
	if pV&1073741824 != 0 {
		goto g5
	}
	if uint32(id) < uint32(h0) {
		ig = dO
		ih = dP
		goto bf
	}
	pX = dP + 1
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = pX
	ig = dO
	ih = pX
bf:
	ii = id + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = ii
	if ii != a1 {
		id = ii
		ie = ie + 4
		dO = ig
		dP = ih
		goto g4
	}
i:
	pY = *(*int32)(unsafe.Add(a, uint32(d)+76))
	yZ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if pY != yZ {
		goto g6
	}
	d6 = ap
	qI = 1
g7:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = iK
	zI = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if uint32(zI) < uint32(iK) {
		goto g8
	}
g9:
	qJ = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+25)) = uint16(qJ)
	zJ = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(zJ)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 4294902273
	*(*uint8)(unsafe.Add(a, uint32(i)+27)) = uint8(qJ)
	if qI != 0 {
		goto y
	}
	iL = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if d6 == iL {
		goto y
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qK = iM + 1
	if qK < 0 {
		goto ha
	}
	iN = l0 + 12
	zM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if iM == zM {
		goto hb
	}
	qL = qK
hc:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qL
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zQ = 177
	*(*uint8)(unsafe.Add(a, uint32(zP+iM))) = uint8(zQ)
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	iO = zR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = iO
	zS = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(zS) < uint32(iO) {
		goto hd
	}
he:
	if uint32(d6) < uint32(iL) {
		goto hf
	}
hg:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qR = iP + 1
	if qR < 0 {
		goto hh
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if iP == z5 {
		goto hi
	}
	qS = qR
hj:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qS
	z8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z9 = 226
	*(*uint8)(unsafe.Add(a, uint32(z8+iP))) = uint8(z9)
	Aa = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	iQ = Aa - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = iQ
	Ab = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(iQ) <= uint32(Ab) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = iQ
	goto y
g1:
	pA = ae
	hY = bJ + ae<<2
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yX = *(*int32)(unsafe.Add(a, uint32(hY)))
	if yX&1073741823 != 0 {
		goto i
	}
	hZ = pA + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = hZ
	if hZ != a1 {
		pA = hZ
		hY = hY + 4
		goto hk
	}
	goto i
g2:
	if pB != 0 {
		goto hl
	}
	pJ = ae
	h5 = bJ + ae<<2
	h6 = dH
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(h5)))
	if pK&1073741823 != 0 {
		goto i
	}
	if pK&1073741824 != 0 {
		goto hn
	}
	pM = h6
ho:
	h7 = pJ + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = h7
	if h7 != a1 {
		pJ = h7
		h5 = h5 + 4
		h6 = pM
		goto hm
	}
	goto i
hl:
	h1 = ae
	dI = bJ + ae<<2
	h2 = dH
	h3 = pC
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if pD&1073741823 != 0 {
		goto i
	}
	if uint32(h1) < uint32(h0) {
		goto hq
	}
	pF = h3
	pG = pD
hr:
	if pG&1073741824 != 0 {
		goto hs
	}
	pI = h2
ht:
	h4 = h1 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = h4
	if h4 != a1 {
		h1 = h4
		dI = dI + 4
		h2 = pI
		h3 = pF
		goto hp
	}
	goto i
hq:
	pE = h3 + 1
	*(*uint16)(unsafe.Add(a, uint32(s)+42)) = uint16(pE)
	yY = *(*int32)(unsafe.Add(a, uint32(dI)))
	pF = pE
	pG = yY
	goto hr
hs:
	pH = h2 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = pH
	pI = pH
	goto ht
hn:
	pL = h6 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = pL
	pM = pL
	goto ho
g3:
	h8 = ae
	dJ = bJ + ae<<2
	dK = dH
	dL = pC
	dM = pN
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if pO&1073741823 != 0 {
		goto i
	}
	if uint32(h8) < uint32(h0) {
		goto hv
	}
	if pO&1073741824 == 0 {
		pT = dL
		goto bg
	}
	pR = dL
hw:
	pS = dK + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = pS
	h9 = pS
	ia = pR
	ib = dM
bh:
	ic = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = ic
	if ic != a1 {
		h8 = ic
		dJ = dJ + 4
		dK = h9
		dL = ia
		dM = ib
		goto hu
	}
	goto i
bg:
	pU = dM + 1
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = pU
	h9 = dK
	ia = pT
	ib = pU
	goto bh
hv:
	dN = dL + 1
	*(*uint16)(unsafe.Add(a, uint32(s)+42)) = uint16(dN)
	pP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if pP&1073741824 != 0 {
		pR = dN
		goto hw
	}
	pQ = 0
	if base.B2i32(bI&8 == pQ)|base.B2i32(pP&1073741823 == pQ) != 0 {
		h9 = dK
		ia = dN
		ib = dM
		goto bh
	}
	pT = dN
	goto bg
g5:
	pW = dO + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = pW
	ig = pW
	ih = dP
	goto bf
g6:
	pZ = 0
	af = pY
	bK = ap
	a2 = pZ
	bL = pZ
	bM = ap
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if uint32(p0) <= 16777215 {
		goto hy
	}
hz:
	p2 = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, p2, 293, p2)
	a = m.M
	b = m.StepsLeft
	goto Z
hA:
	qH = 255
	d6 = bO&qH | bP<<8
	qI = base.B2i32(bN&qH == 0)
	goto g7
hB:
	y0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(y0) <= uint32(af) {
		goto hC
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if zc&7 != 0 {
		goto hD
	}
	p6 = 0
hE:
	dQ = bK & -16777216
	dR = p6
	e7 = 1
	e8 = 4294901760
aa:
	a3 = dQ
	il = dR
	k3 = e7
	k4 = e8
	im = 1
bi:
	uT = base.I64_extend_i32_u(a3)<<32 | k4 | base.I64_extend_i32_u(il)<<8 | k3
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = uT
	ze = *(*int32)(unsafe.Add(a, uint32(d)+92))
	zf = *(*int32)(unsafe.Add(a, uint32(ze+af<<2)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = uT
	m.StepsLeft = b - 1
	zg = Fn3096(m, i, l0, zf&1073741823, d+16)
	a = m.M
	b = m.StepsLeft
	if zg == 0 {
		goto Z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(ag) < uint32(dT) {
		K = ag
		dU = dT
		bN = a2
		dV = dS
		bO = bL
		bP = bM
		goto ab
	}
	if uint32(ag) < uint32(dS) {
		goto hF
	}
	zi = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(ag) < uint32(zi) {
		K = ag
		dU = dT
		bN = a2
		dV = dS
		bO = bL
		bP = bM
		goto ab
	}
	zj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(ag) < uint32(zj) {
		goto bj
	}
	zk = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(ag) < uint32(zk) {
		goto hG
	}
	zm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if uint32(ag) < uint32(zm) {
		goto bj
	}
	zn = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(ag) < uint32(zn) {
		goto hH
	}
	qa = 8
hI:
	in = qa
bk:
	if 2 < uint32(in-3) {
		K = ag
		dU = dT
		bN = a2
		dV = dS
		bO = bL
		bP = bM
		goto ab
	}
bj:
	zo = *(*int32)(unsafe.Add(a, uint32(d)+92))
	zp = *(*int32)(unsafe.Add(a, uint32(zo+ag<<2)))
	m.StepsLeft = b - 1
	zq = Fn3262(m, yS, l0, zp&1073741823, 1)
	a = m.M
	b = m.StepsLeft
	if zq == 0 {
		goto Z
	}
	io = im | base.B2i32(a2&255 != 0)
	if io != 0 {
		goto hJ
	}
	qb = int32(uint32(a3&16776960) >> 8)
hK:
	if io != 0 {
		goto hL
	}
	qc = 1
hM:
	if io != 0 {
		goto hN
	}
	qd = a3
hO:
	zr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	zs = *(*int32)(unsafe.Add(a, uint32(d)+40))
	zt = *(*int32)(unsafe.Add(a, uint32(d)+76))
	K = zt
	dU = zs
	bN = qc
	dV = zr
	bO = qd
	bP = qb
ab:
	if base.B2i32(uint32(K) < uint32(dU))|base.B2i32(uint32(K) < uint32(dV)) != 0 {
		goto r
	}
	zu = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(K) < uint32(zu) {
		goto r
	}
	zv = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(K) < uint32(zv) {
		goto r
	}
	zw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(K) < uint32(zw) {
		goto r
	}
	zx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if uint32(zx) <= uint32(K) {
		goto r
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if zy != 0 {
		goto r
	}
	zz = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(zz)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l0
	qe = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(qe)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = qe
r:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if dW&7 == 0 {
		goto ac
	}
	qf = 0
	qg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.B2i32(dW&1 == qf)|base.B2i32(uint32(qg) <= uint32(K)) == qf {
		goto hP
	}
hQ:
	zC = *(*int32)(unsafe.Add(a, uint32(d)+92))
	qh = *(*int32)(unsafe.Add(a, uint32(zC+K<<2)))
	if qh&1073741824 != 0 {
		goto hR
	}
	ip = 0
	if base.B2i32(dW&2 == ip)|(base.B2i32(dW&8 == ip)|base.B2i32(qh&1073741823 == ip))&base.B2i32(uint32(K) < uint32(qg)) != 0 {
		goto ac
	}
	zE = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = zE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K + 1
	t = d + 40
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	if bQ&16 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if ah == a4 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if bQ&7 == 0 {
		goto hS
	}
	qj = bQ & 1
	dX = *(*int32)(unsafe.Add(a, uint32(t)+48))
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(t)+42)))
	is = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bQ&2 == 0 {
		goto hT
	}
	qv = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if qj != 0 {
		goto hU
	}
	iF = ah
	iG = bR + ah<<2
	d4 = dX
	d5 = qv
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = *(*int32)(unsafe.Add(a, uint32(iG)))
	if qD&1073741823 != 0 {
		goto j
	}
	if qD&1073741824 != 0 {
		goto hW
	}
	if uint32(iF) < uint32(is) {
		iH = d4
		iI = d5
		goto bl
	}
	qF = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = qF
	iH = d4
	iI = qF
bl:
	iJ = iF + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = iJ
	if iJ != a4 {
		iF = iJ
		iG = iG + 4
		d4 = iH
		d5 = iI
		goto hV
	}
j:
	qG = *(*int32)(unsafe.Add(a, uint32(d)+76))
	zH = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if qG != zH {
		af = qG
		bK = a3
		a2 = bN
		bL = bO
		bM = bP
		goto hx
	}
	goto hA
hy:
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if uint32(p1) < 16777216 {
		goto hB
	}
	goto hz
hD:
	dQ = bK & -16777216
	dR = 0
	e7 = 8
	e8 = 4294901760
	goto aa
hX:
	dQ = p1 | bK&-16777216
	dR = aw
	e7 = 6
	e8 = 0
	goto aa
hY:
	a3 = ik | p0
	il = aw
	k3 = 5
	k4 = 0
	im = 0
	goto bi
hZ:
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+82)))
	p7 = 1
	a3 = ik | zd
	il = p7
	k3 = 4
	k4 = 0
	im = p7
	goto bi
hC:
	y1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(af) < uint32(y1) {
		goto h0
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(af) < uint32(y3) {
		aw = 2
		goto x
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(af) < uint32(y4) {
		aw = 3
		goto x
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(af) < uint32(y5) {
		goto h1
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if uint32(af) < uint32(y7) {
		aw = 5
		goto x
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(af) < uint32(y8) {
		goto h2
	}
	p5 = 8
h3:
	aw = p5
x:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if ij&7 == 0 {
		p6 = aw
		goto hE
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(y9+af<<2)+3)))
	if za&64 != 0 {
		goto hX
	}
	ik = bK & -16777216
	if ij&1 != 0 {
		goto h4
	}
h5:
	if ij&2 != 0 {
		goto hY
	}
	dQ = ik
	dR = 6
	e7 = 3
	e8 = 4294901760
	goto aa
h0:
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if y2&8 != 0 {
		goto h6
	}
	p3 = 1
h7:
	aw = p3
	goto x
h6:
	p3 = 3
	goto h7
h1:
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if y6&32 != 0 {
		goto h8
	}
	p4 = 4
h9:
	aw = p4
	goto x
h8:
	p4 = 6
	goto h9
h2:
	p5 = 7
	goto h3
h4:
	zb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(af) < uint32(zb) {
		goto hZ
	}
	goto h5
hF:
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if zh&8 != 0 {
		goto ia
	}
	p8 = 1
ib:
	in = p8
	goto bk
ia:
	p8 = 3
	goto ib
hG:
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if zl&32 != 0 {
		goto ic
	}
	p9 = 4
id:
	in = p9
	goto bk
ic:
	p9 = 6
	goto id
hH:
	qa = 7
	goto hI
hJ:
	qb = bM
	goto hK
hL:
	qc = a2
	goto hM
hN:
	qd = bL
	goto hO
hP:
	zA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+82)))
	zB = zA + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(zB)
	goto hQ
hR:
	zD = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = zD + 1
	goto ac
hS:
	qi = ah
	iq = bR + ah<<2
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zF = *(*int32)(unsafe.Add(a, uint32(iq)))
	if zF&1073741823 != 0 {
		goto j
	}
	ir = qi + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ir
	if ir != a4 {
		qi = ir
		iq = iq + 4
		goto ie
	}
	goto j
hT:
	if qj != 0 {
		goto ig
	}
	qr = ah
	ix = bR + ah<<2
	iy = dX
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qs = *(*int32)(unsafe.Add(a, uint32(ix)))
	if qs&1073741823 != 0 {
		goto j
	}
	if qs&1073741824 != 0 {
		goto ii
	}
	qu = iy
ij:
	iz = qr + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = iz
	if iz != a4 {
		qr = iz
		ix = ix + 4
		iy = qu
		goto ih
	}
	goto j
ig:
	it = ah
	dY = bR + ah<<2
	iu = dX
	iv = qk
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dY)))
	if ql&1073741823 != 0 {
		goto j
	}
	if uint32(it) < uint32(is) {
		goto il
	}
	qn = iv
	qo = ql
im:
	if qo&1073741824 != 0 {
		goto in
	}
	qq = iu
io:
	iw = it + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = iw
	if iw != a4 {
		it = iw
		dY = dY + 4
		iu = qq
		iv = qn
		goto ik
	}
	goto j
il:
	qm = iv + 1
	*(*uint16)(unsafe.Add(a, uint32(t)+42)) = uint16(qm)
	zG = *(*int32)(unsafe.Add(a, uint32(dY)))
	qn = qm
	qo = zG
	goto im
in:
	qp = iu + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = qp
	qq = qp
	goto io
ii:
	qt = iy + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = qt
	qu = qt
	goto ij
hU:
	iA = ah
	dZ = bR + ah<<2
	d0 = dX
	d1 = qk
	d2 = qv
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qw = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if qw&1073741823 != 0 {
		goto j
	}
	if uint32(iA) < uint32(is) {
		goto iq
	}
	if qw&1073741824 == 0 {
		qB = d1
		goto bm
	}
	qz = d1
ir:
	qA = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = qA
	iB = qA
	iC = qz
	iD = d2
bn:
	iE = iA + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = iE
	if iE != a4 {
		iA = iE
		dZ = dZ + 4
		d0 = iB
		d1 = iC
		d2 = iD
		goto ip
	}
	goto j
bm:
	qC = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = qC
	iB = d0
	iC = qB
	iD = qC
	goto bn
iq:
	d3 = d1 + 1
	*(*uint16)(unsafe.Add(a, uint32(t)+42)) = uint16(d3)
	qx = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if qx&1073741824 != 0 {
		qz = d3
		goto ir
	}
	qy = 0
	if base.B2i32(bQ&8 == qy)|base.B2i32(qx&1073741823 == qy) != 0 {
		iB = d0
		iC = d3
		iD = d2
		goto bn
	}
	qB = d3
	goto bm
hW:
	qE = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = qE
	iH = qE
	iI = d5
	goto bl
g8:
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = iK
	goto g9
ha:
	zK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zL = 1
	*(*uint8)(unsafe.Add(a, uint32(zK)+74)) = uint8(zL)
	S = 0
	goto b
hb:
	m.StepsLeft = b - 1
	zN = Fn11124(m, iN, 1, 128)
	a = m.M
	b = m.StepsLeft
	if zN != 0 {
		zO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		qL = zO + 1
		goto hc
	}
	S = 0
	goto b
hd:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = iO
	goto he
hf:
	d7 = d6
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qM = d8 + 4
	if qM < 0 {
		goto it
	}
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(zV-d8) <= 3 {
		goto iu
	}
	qN = qM
iv:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qN
	zY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zZ = 178
	*(*uint8)(unsafe.Add(a, uint32(zY+d8))) = uint8(zZ)
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	z0 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(z0) < uint32(qO) {
		goto iw
	}
ix:
	z1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qP = z1 + d8
	*(*uint16)(unsafe.Add(a, uint32(qP)+1)) = uint16(d7)
	z2 = int32(uint32(d7) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(qP+3))) = uint8(z2)
	qQ = d7 + 1
	if iL != qQ {
		d7 = qQ
		goto is
	}
	goto hg
it:
	zT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zU = 1
	*(*uint8)(unsafe.Add(a, uint32(zT)+74)) = uint8(zU)
	S = 0
	goto b
iu:
	m.StepsLeft = b - 1
	zW = Fn11124(m, iN, 4, 128)
	a = m.M
	b = m.StepsLeft
	if zW != 0 {
		zX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		qN = zX + 4
		goto iv
	}
	S = 0
	goto b
iw:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = qO
	goto ix
hh:
	z3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z4 = 1
	*(*uint8)(unsafe.Add(a, uint32(z3)+74)) = uint8(z4)
	S = 0
	goto b
hi:
	m.StepsLeft = b - 1
	z6 = Fn11124(m, iN, 1, 128)
	a = m.M
	b = m.StepsLeft
	if z6 != 0 {
		z7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		qS = z7 + 1
		goto hj
	}
	S = 0
	goto b
bo:
	sy = 1
	Bc = sx + sy
	*(*uint16)(unsafe.Add(a, uint32(i)+50)) = uint16(Bc)
	S = sy
	goto b
bp:
	sx = 1
	goto bo
bZ:
	Ba = m.G0
	ez = Ba - 16
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = qX
	*(*int32)(unsafe.Add(a, uint32(ez))) = iU
	m.StepsLeft = b - 1
	Bb = Fn10873(m, 8584077, ez)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Bb
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	goto ap
bX:
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iS == 0 {
		goto bq
	}
	qV = *(*int32)(unsafe.Add(a, uint32(iS)+420))
	if qV == 0 {
		goto bq
	}
	iT = iS
	qW = qV
	goto bY
b0:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	goto ap
iy:
	AT = m.G0
	ew = AT - 16
	m.G0 = ew
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = q4
	*(*int32)(unsafe.Add(a, uint32(ew))) = iW
	m.StepsLeft = b - 1
	AU = Fn10873(m, 8584077, ew)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = AU
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a5
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a5)
	i1 = m.G0
	h = i1 + -64
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = 21474836480
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(a5)
	Ao = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(Ao)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ar + 24
	i2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = i2
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = i2
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = i2
	Ap = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Ap
	FP = *(*int64)(unsafe.Add(a, uint32(ar)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = FP
	i3 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i3
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i3
	u = i1 + -56
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+40)))
	if bU&16 == a5 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if ai == a6 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if bU&7 == 0 {
		goto iz
	}
	q9 = bU & 1
	eb = *(*int32)(unsafe.Add(a, uint32(u)+48))
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	i6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bU&2 == 0 {
		goto iA
	}
	rl = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if q9 != 0 {
		goto iB
	}
	jj = ai
	jk = bV + ai<<2
	ei = eb
	ej = rl
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = *(*int32)(unsafe.Add(a, uint32(jk)))
	if rt&1073741823 != 0 {
		goto k
	}
	if rt&1073741824 != 0 {
		goto iD
	}
	if uint32(jj) < uint32(i6) {
		jl = ei
		jm = ej
		goto br
	}
	rv = ej + 1
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = rv
	jl = ei
	jm = rv
br:
	jn = jj + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = jn
	if jn != a6 {
		jj = jn
		jk = jk + 4
		ei = jl
		ej = jm
		goto iC
	}
k:
	rw = *(*int32)(unsafe.Add(a, uint32(h)+44))
	As = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if rw != As {
		goto iE
	}
iF:
	AB = *(*int32)(unsafe.Add(a, uint32(h)+52))
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	if AC&2 != 0 {
		goto iG
	}
	rZ = 16777216
iH:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = rZ
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	r1 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if r1 != 5 {
		goto iI
	}
	if r0 != 0 {
		goto iJ
	}
	r2 = 0
iK:
	AD = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(AD)
	*(*int32)(unsafe.Add(a, uint32(R))) = r2
iJ:
	m.G0 = h - -64
	eu = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = eu
	if 268435456 <= uint32(eu) {
		goto iL
	}
	AF = *(*int32)(unsafe.Add(a, uint32(y)+160))
	if eu == AF {
		goto iM
	}
	r3 = eu
iN:
	jJ = r3 + 1
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = jJ
	if jJ != 0 {
		goto iO
	}
	r4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, r4, r4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	q1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if q1 == 0 {
		ar = bS
		goto ad
	}
	iV = bS + 24
	q2 = q1
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if q3&805306368 == 268435456 {
		goto iQ
	}
iR:
	q6 = q2 - 1
	if q6 != 0 {
		iV = iV + 4
		q2 = q6
		goto iP
	}
	ar = bS
	goto ad
iQ:
	iW = q3 & 268435455
	q4 = *(*int32)(unsafe.Add(a, uint32(y)+276))
	if uint32(q4) <= uint32(iW) {
		goto iy
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(y)+272))
	q5 = *(*int32)(unsafe.Add(a, uint32(Ah+iW<<2)))
	Ai = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	*(*int32)(unsafe.Add(a, uint32(q5)+8)) = Ai | 6
	goto iR
ar:
	k5 = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+16)) = k5
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = k5
	*(*int64)(unsafe.Add(a, uint32(bT))) = k5
	ar = bT
	goto ad
b2:
	m.StepsLeft = b - 1
	Ak = Fn2612(m, q7, 24)
	a = m.M
	b = m.StepsLeft
	i0 = Ak
	goto b3
iz:
	q8 = ai
	i4 = bV + ai<<2
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(i4)))
	if Aq&1073741823 != 0 {
		goto k
	}
	i5 = q8 + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = i5
	if i5 != a6 {
		q8 = i5
		i4 = i4 + 4
		goto iS
	}
	goto k
iA:
	if q9 != 0 {
		goto iT
	}
	rh = ai
	jb = bV + ai<<2
	jc = eb
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ri = *(*int32)(unsafe.Add(a, uint32(jb)))
	if ri&1073741823 != 0 {
		goto k
	}
	if ri&1073741824 != 0 {
		goto iV
	}
	rk = jc
iW:
	jd = rh + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = jd
	if jd != a6 {
		rh = jd
		jb = jb + 4
		jc = rk
		goto iU
	}
	goto k
iT:
	i7 = ai
	ec = bV + ai<<2
	i8 = eb
	i9 = ra
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rb = *(*int32)(unsafe.Add(a, uint32(ec)))
	if rb&1073741823 != 0 {
		goto k
	}
	if uint32(i7) < uint32(i6) {
		goto iY
	}
	rd = i9
	re = rb
iZ:
	if re&1073741824 != 0 {
		goto i0
	}
	rg = i8
i1:
	ja = i7 + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = ja
	if ja != a6 {
		i7 = ja
		ec = ec + 4
		i8 = rg
		i9 = rd
		goto iX
	}
	goto k
iY:
	rc = i9 + 1
	*(*uint16)(unsafe.Add(a, uint32(u)+42)) = uint16(rc)
	Ar = *(*int32)(unsafe.Add(a, uint32(ec)))
	rd = rc
	re = Ar
	goto iZ
i0:
	rf = i8 + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = rf
	rg = rf
	goto i1
iV:
	rj = jc + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = rj
	rk = rj
	goto iW
iB:
	je = ai
	ed = bV + ai<<2
	ee = eb
	ef = ra
	eg = rl
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rm = *(*int32)(unsafe.Add(a, uint32(ed)))
	if rm&1073741823 != 0 {
		goto k
	}
	if uint32(je) < uint32(i6) {
		goto i3
	}
	if rm&1073741824 == 0 {
		rr = ef
		goto bs
	}
	rp = ef
i4:
	rq = ee + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = rq
	jf = rq
	jg = rp
	jh = eg
bt:
	ji = je + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = ji
	if ji != a6 {
		je = ji
		ed = ed + 4
		ee = jf
		ef = jg
		eg = jh
		goto i2
	}
	goto k
bs:
	rs = eg + 1
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = rs
	jf = ee
	jg = rr
	jh = rs
	goto bt
i3:
	eh = ef + 1
	*(*uint16)(unsafe.Add(a, uint32(u)+42)) = uint16(eh)
	rn = *(*int32)(unsafe.Add(a, uint32(ed)))
	if rn&1073741824 != 0 {
		rp = eh
		goto i4
	}
	ro = 0
	if base.B2i32(bU&8 == ro)|base.B2i32(rn&1073741823 == ro) != 0 {
		jf = ee
		jg = eh
		jh = eg
		goto bt
	}
	rr = eh
	goto bs
iD:
	ru = ei + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = ru
	jl = ru
	jm = ej
	goto br
iE:
	bW = rw
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	if ek&7 == 0 {
		goto ae
	}
	rx = 0
	ry = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.B2i32(ek&1 == rx)|base.B2i32(uint32(ry) <= uint32(bW)) == rx {
		goto i6
	}
i7:
	Av = *(*int32)(unsafe.Add(a, uint32(h)+60))
	rz = *(*int32)(unsafe.Add(a, uint32(Av+bW<<2)))
	if rz&1073741824 != 0 {
		goto i8
	}
	jo = 0
	if base.B2i32(ek&2 == jo)|(base.B2i32(ek&8 == jo)|base.B2i32(rz&1073741823 == jo))&base.B2i32(uint32(bW) < uint32(ry)) != 0 {
		goto ae
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = Ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bW + 1
	v = i1 + -56
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	if bX&16 == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if aj == a7 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if bX&7 == 0 {
		goto i9
	}
	rB = bX & 1
	el = *(*int32)(unsafe.Add(a, uint32(v)+48))
	rC = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	jr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bX&2 == 0 {
		goto ja
	}
	rN = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if rB != 0 {
		goto jb
	}
	jE = aj
	jF = bY + aj<<2
	es = el
	et = rN
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rV = *(*int32)(unsafe.Add(a, uint32(jF)))
	if rV&1073741823 != 0 {
		goto l
	}
	if rV&1073741824 != 0 {
		goto jd
	}
	if uint32(jE) < uint32(jr) {
		jG = es
		jH = et
		goto bu
	}
	rX = et + 1
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = rX
	jG = es
	jH = rX
bu:
	jI = jE + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = jI
	if jI != a7 {
		jE = jI
		jF = jF + 4
		es = jG
		et = jH
		goto jc
	}
l:
	rY = *(*int32)(unsafe.Add(a, uint32(h)+44))
	AA = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if rY != AA {
		bW = rY
		goto i5
	}
	goto iF
i6:
	At = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	Au = At + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(Au)
	goto i7
i8:
	Aw = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = Aw + 1
	goto ae
i9:
	rA = aj
	jp = bY + aj<<2
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(jp)))
	if Ay&1073741823 != 0 {
		goto l
	}
	jq = rA + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = jq
	if jq != a7 {
		rA = jq
		jp = jp + 4
		goto je
	}
	goto l
ja:
	if rB != 0 {
		goto jf
	}
	rJ = aj
	jw = bY + aj<<2
	jx = el
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = *(*int32)(unsafe.Add(a, uint32(jw)))
	if rK&1073741823 != 0 {
		goto l
	}
	if rK&1073741824 != 0 {
		goto jh
	}
	rM = jx
ji:
	jy = rJ + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = jy
	if jy != a7 {
		rJ = jy
		jw = jw + 4
		jx = rM
		goto jg
	}
	goto l
jf:
	js = aj
	em = bY + aj<<2
	jt = el
	ju = rC
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = *(*int32)(unsafe.Add(a, uint32(em)))
	if rD&1073741823 != 0 {
		goto l
	}
	if uint32(js) < uint32(jr) {
		goto jk
	}
	rF = ju
	rG = rD
jl:
	if rG&1073741824 != 0 {
		goto jm
	}
	rI = jt
jn:
	jv = js + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = jv
	if jv != a7 {
		js = jv
		em = em + 4
		jt = rI
		ju = rF
		goto jj
	}
	goto l
jk:
	rE = ju + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+42)) = uint16(rE)
	Az = *(*int32)(unsafe.Add(a, uint32(em)))
	rF = rE
	rG = Az
	goto jl
jm:
	rH = jt + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rH
	rI = rH
	goto jn
jh:
	rL = jx + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rL
	rM = rL
	goto ji
jb:
	jz = aj
	en = bY + aj<<2
	eo = el
	ep = rC
	eq = rN
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = *(*int32)(unsafe.Add(a, uint32(en)))
	if rO&1073741823 != 0 {
		goto l
	}
	if uint32(jz) < uint32(jr) {
		goto jp
	}
	if rO&1073741824 == 0 {
		rT = ep
		goto bv
	}
	rR = ep
jq:
	rS = eo + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rS
	jA = rS
	jB = rR
	jC = eq
bw:
	jD = jz + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = jD
	if jD != a7 {
		jz = jD
		en = en + 4
		eo = jA
		ep = jB
		eq = jC
		goto jo
	}
	goto l
bv:
	rU = eq + 1
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = rU
	jA = eo
	jB = rT
	jC = rU
	goto bw
jp:
	er = ep + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+42)) = uint16(er)
	rP = *(*int32)(unsafe.Add(a, uint32(en)))
	if rP&1073741824 != 0 {
		rR = er
		goto jq
	}
	rQ = 0
	if base.B2i32(bX&8 == rQ)|base.B2i32(rP&1073741823 == rQ) != 0 {
		jA = eo
		jB = er
		jC = eq
		goto bw
	}
	rT = er
	goto bv
jd:
	rW = es + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rW
	jG = rW
	jH = et
	goto bu
iG:
	rZ = AB
	goto iH
iI:
	if r0 == 0 {
		r2 = r1
		goto iK
	}
	goto z
G:
	sg = ev
	goto b4
iL:
	AE = 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+74)) = uint8(AE)
	ev = 0
	goto G
iO:
	uU = *(*int64)(unsafe.Add(a, uint32(d+8)))
	e9 = *(*int64)(unsafe.Add(a, uint32(R)))
	AJ = *(*int32)(unsafe.Add(a, uint32(R+8)))
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(R+15))))
	AL = *(*int32)(unsafe.Add(a, uint32(y)+152))
	aG = AL + jJ*20
	jK = 0
	*(*uint16)(unsafe.Add(a, uint32(aG-2))) = uint16(jK)
	*(*uint8)(unsafe.Add(a, uint32(aG-4))) = uint8(AK)
	*(*int32)(unsafe.Add(a, uint32(aG-8))) = jK
	*(*int32)(unsafe.Add(a, uint32(aG-16))) = AJ
	AM = base.B2i32(e9&1095216660480 == 0)
	if e9&1095216660480 == 0 {
		goto jr
	}
	r5 = base.I32_wrap_i64(e9)
js:
	*(*int32)(unsafe.Add(a, uint32(aG-12))) = r5
	r6 = base.I32_wrap_i64(int64(uint64(uU)>>32)) & 255
	if r6 != 0 {
		goto jt
	}
	r7 = 0
ju:
	*(*int32)(unsafe.Add(a, uint32(aG-20))) = r7
	r8 = 0
	if e9&1095216660480 == 0 {
		goto jv
	}
	r9 = 2
jw:
	AN = base.B2i32(r6 != r8) | r9
	*(*uint8)(unsafe.Add(a, uint32(aG-3))) = uint8(AN)
	sa = *(*int32)(unsafe.Add(a, uint32(y)+188))
	AO = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if sa == AO {
		goto jx
	}
	sb = sa
jy:
	AR = *(*int32)(unsafe.Add(a, uint32(y)+184))
	*(*int32)(unsafe.Add(a, uint32(AR+sb<<2))) = ar
	AS = *(*int32)(unsafe.Add(a, uint32(y)+188))
	sc = 1
	*(*int32)(unsafe.Add(a, uint32(y)+188)) = AS + sc
	ev = sc
	goto G
jz:
	AI = 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+73)) = uint8(AI)
	ev = 0
	goto G
iM:
	m.StepsLeft = b - 1
	AG = Fn3253(m, y+152)
	a = m.M
	b = m.StepsLeft
	if AG == 0 {
		goto jz
	}
	AH = *(*int32)(unsafe.Add(a, uint32(y)+156))
	r3 = AH
	goto iN
jr:
	r5 = jK
	goto js
jt:
	r7 = base.I32_wrap_i64(uU)
	goto ju
jv:
	r9 = r8
	goto jw
jA:
	sd = *(*int32)(unsafe.Add(a, uint32(y)+156))
	if sd != 0 {
		goto jB
	}
	sf = 0
	m.StepsLeft = b - 1
	Fn10874(m, sf, sf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	m.StepsLeft = b - 1
	AP = Fn3372(m, y+184)
	a = m.M
	b = m.StepsLeft
	if AP == 0 {
		goto jA
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(y)+188))
	sb = AQ
	goto jy
jB:
	se = 1
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = sd - se
	*(*uint8)(unsafe.Add(a, uint32(d9)+73)) = uint8(se)
	ev = 0
	goto G
bx:
	if sp == 0 {
		S = q0
		goto b
	}
	sq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if sq != 0 {
		goto jC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ey == 0 {
		jN = l0
		goto by
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ey)+420))
	if sr == 0 {
		jN = ey
		goto by
	}
	ss = ey
	st = sr
jD:
	A5 = int32(*(*uint16)(unsafe.Add(a, uint32(st)+50)))
	sv = ss
	jP = A5
jE:
	if uint32(jP) < 65535 {
		sx = jP
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8471142
	sw = 0
	m.StepsLeft = b - 1
	Fn2962(m, sv, sw, 136, d)
	a = m.M
	b = m.StepsLeft
	S = sw
	goto b
jF:
	so = 0
	m.StepsLeft = b - 1
	Fn10874(m, so, so)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	AW = *(*int32)(unsafe.Add(a, uint32(sh)+152))
	sj = AW + ex*20
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+16)))
	if uint32(sk) <= 13 {
		goto jG
	}
jH:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+17)))
	sm = int32(uint32(AX&2) >> 1)
jI:
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(sm)
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = jL
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if AY == jL {
		goto jJ
	}
	sn = jL
jK:
	jM = sn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = jM
	if jM == 0 {
		goto jF
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(A1+jM<<2-4))) = ex | 1610612736
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+364)))
	if A2 == 0 {
		goto jL
	}
jM:
	sp = 1
	goto bx
jG:
	sl = 1
	if sl<<(uint(sk)%32)&12800 != 0 {
		sm = sl
		goto jI
	}
	goto jH
jJ:
	m.StepsLeft = b - 1
	AZ = Fn1084(m, l0+312, 1)
	a = m.M
	b = m.StepsLeft
	if AZ != 0 {
		A0 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
		sn = A0
		goto jK
	}
	sp = 0
	goto bx
jL:
	A3 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	A4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(A4)
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = A3
	goto jM
by:
	su = *(*int32)(unsafe.Add(a, uint32(jN)+400))
	jO = *(*int32)(unsafe.Add(a, uint32(su)+460))
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+52)))
	switch A6 {
	case 0:
		goto jN
	case 1:
		goto jO
	case 2:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	ss = l0
	st = sq
	goto jD
af:
	A9 = *(*int32)(unsafe.Add(a, uint32(su)+388))
	sv = jN
	jP = A9
	goto jE
jO:
	A8 = *(*int32)(unsafe.Add(a, uint32(jO)+48))
	if A8 == -1 {
		goto bp
	}
	goto af
jN:
	A7 = *(*int32)(unsafe.Add(a, uint32(jO)+40))
	if A7 != 0 {
		goto af
	}
	goto bp
bz:
	Fq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fr = 1
	*(*uint8)(unsafe.Add(a, uint32(Fq)+74)) = uint8(Fr)
	goto n
C:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if Fi == 0 {
		goto bA
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	uF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = uF
	if eZ == uF {
		goto bA
	}
	bh = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = 0
	if bh != 0 {
		goto jP
	}
jQ:
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
bA:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uH != 0 {
		goto jR
	}
jS:
	Fo = *(*int32)(unsafe.Add(a, uint32(c)))
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = Fp
	goto n
az:
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if Di == 0 {
		goto bB
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if Dj == 0 {
		goto bB
	}
	L = 0
	Dk = m.G0
	C = Dk - 48
	m.G0 = C
	Dl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+420))
	Dn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	m.StepsLeft = b - 1
	Do = Fn3369(m, Dn, C+8)
	a = m.M
	b = m.StepsLeft
	if Do == L {
		eW = L
		goto ag
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	tO = *(*int32)(unsafe.Add(a, uint32(B)))
	Dq = *(*int32)(unsafe.Add(a, uint32(tO)+8))
	if Dq&-3 != 0 {
		goto jT
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(tO)))
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+4))
	tP = int32(uint32(Dt^-1)>>6) & 1
jU:
	m.StepsLeft = b - 1
	Du = Fn3006(m, Dp, tP, 1)
	a = m.M
	b = m.StepsLeft
	if Du == 0 {
		eW = L
		goto ag
	}
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+44)) = uint8(eU)
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(eU)
	*(*int64)(unsafe.Add(a, uint32(C)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = -1
	Dv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Dv
	m.StepsLeft = b - 1
	Dw = Fn3129(m, C+8, eU)
	a = m.M
	b = m.StepsLeft
	if Dw == eU {
		U = L
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B)+8))
	km = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	tQ = km + 1
	if tQ < 0 {
		goto jV
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if km == Dz {
		goto jW
	}
	tR = tQ
jX:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = tR
	DC = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	DD = 3
	*(*uint8)(unsafe.Add(a, uint32(DC+km))) = uint8(DD)
	DE = *(*int32)(unsafe.Add(a, uint32(ak)+184))
	kn = DE + 1
	*(*int32)(unsafe.Add(a, uint32(ak)+184)) = kn
	DF = *(*int32)(unsafe.Add(a, uint32(ak)+180))
	if uint32(DF) < uint32(kn) {
		goto jY
	}
jZ:
	DG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(B)))
	DH = *(*int32)(unsafe.Add(a, uint32(tS)+8))
	if DH&-3 != 0 {
		goto j0
	}
	DI = *(*int32)(unsafe.Add(a, uint32(tS)))
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)+4))
	if DK&64 != 0 {
		goto j1
	}
	tT = 4
j2:
	tU = tT
j3:
	m.StepsLeft = b - 1
	DL = Fn3006(m, DG, tU, 1)
	a = m.M
	b = m.StepsLeft
	if DL == 0 {
		U = L
		goto m
	}
	tV = C + 8
	m.StepsLeft = b - 1
	DM = Fn3130(m, tV)
	a = m.M
	b = m.StepsLeft
	if DM == 0 {
		U = L
		goto m
	}
	DN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	DO = Fn2960(m, DN, 2)
	a = m.M
	b = m.StepsLeft
	if DO == 0 {
		U = L
		goto m
	}
	DP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	tW = 0
	m.StepsLeft = b - 1
	DQ = Fn2960(m, DP, tW)
	a = m.M
	b = m.StepsLeft
	if DQ == tW {
		U = L
		goto m
	}
	m.StepsLeft = b - 1
	DR = Fn3128(m, tV)
	a = m.M
	b = m.StepsLeft
	if DR == 0 {
		U = L
		goto m
	}
	m.StepsLeft = b - 1
	DS = Fn3380(m, B, Dm)
	a = m.M
	b = m.StepsLeft
	if DS == 0 {
		U = L
		goto m
	}
	m.StepsLeft = b - 1
	DT = Fn3376(m, B)
	a = m.M
	b = m.StepsLeft
	if DT == 0 {
		U = L
		goto m
	}
	DU = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	DV = Fn3370(m, DU)
	a = m.M
	b = m.StepsLeft
	U = DV
m:
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+44)))
	if DW == 0 {
		eW = U
		goto ag
	}
	tX = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if tX != 0 {
		goto j4
	}
j5:
	D0 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	D1 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(D0))) = D1
	eW = U
ag:
	m.G0 = C + 48
	if eW == 0 {
		goto n
	}
bB:
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if D2 != 0 {
		goto j6
	}
j7:
	uw = 1
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if EX == 0 {
		eY = uw
		goto ah
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if EY&1 != 0 {
		eY = uw
		goto ah
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	E0 = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if EZ == E0 {
		goto j8
	}
j9:
	kW = 0
	m.StepsLeft = b - 1
	E3 = Fn2988(m, l0, 5, kW)
	a = m.M
	b = m.StepsLeft
	if E3 == kW {
		eY = kW
		goto ah
	}
ka:
	eY = 1
ah:
	if eY == 0 {
		E = aK
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ux = kX + 1
	if ux < 0 {
		goto kb
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kX == E6 {
		goto kc
	}
	uy = ux
kd:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = uy
	E9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fa = 165
	*(*uint8)(unsafe.Add(a, uint32(E9+kX))) = uint8(Fa)
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fb = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Fb) < uint32(uz) {
		goto ke
	}
kf:
	kY = 1
bC:
	if kY == 0 {
		E = aK
		goto a
	}
	uA = 0
	m.StepsLeft = b - 1
	Fc = Fn3103(m, c+112, l0, uA)
	a = m.M
	b = m.StepsLeft
	if Fc == uA {
		E = aK
		goto a
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fd = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	uB = 0
	Fe = m.G0
	z = Fe - 544
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+428)) = uB
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Fd + 240
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kZ
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = kZ
	*(*uint8)(unsafe.Add(a, uint32(z)+540)) = uint8(uB)
	*(*int64)(unsafe.Add(a, uint32(z)+532)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+444)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(z)+436)) = 25954156
	*(*int32)(unsafe.Add(a, uint32(z)+432)) = kZ
	k0 = z + 452
	*(*int32)(unsafe.Add(a, uint32(z)+440)) = k0
	m.StepsLeft = b - 1
	Ff = Fn3133(m, z+8, l1)
	a = m.M
	b = m.StepsLeft
	Fg = *(*int32)(unsafe.Add(a, uint32(z)+532))
	switch Fg - 1 {
	case 0:
		goto kg
	case 1:
		goto kh
	default:
	}
ai:
	m.G0 = z + 544
	if Ff == 0 {
		E = aK
		goto a
	}
	m.StepsLeft = b - 1
	Fh = Fn3041(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	E = Fh
	goto a
B:
	ba = 0
	jY = *(*int32)(unsafe.Add(a, uint32(l0)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	if jZ&2 != 0 {
		goto aj
	}
	eL = 1
	if jZ&eL != 0 {
		goto ki
	}
kj:
	B1 = *(*int32)(unsafe.Add(a, uint32(jY)+36))
	if B1 == 0 {
		b4 = eL
		goto H
	}
	B2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if B2 == 1077 {
		goto kk
	}
	eM = l1
kl:
	sX = *(*int32)(unsafe.Add(a, uint32(eM)+28))
	if sX&5 != 1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+28)) = sX | 4
	sY = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	if sY == 0 {
		goto bD
	}
	aJ = sY
km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(sZ)+5)))
	if B4&1 != 0 {
		goto kn
	}
	B5 = int32(*(*uint16)(unsafe.Add(a, uint32(sZ)+33)))
	if B5&64 != 0 {
		goto ko
	}
	if eN != 1026 {
		b3 = aJ
		eO = eN
		goto ak
	}
	s0 = aJ
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(s0)+24))
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(j0))))
	if s1 == 1026 {
		s0 = j0
		goto kp
	}
	b3 = j0
	eO = s1
ak:
	if eO != 1047 {
		goto bE
	}
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+24)))
	if B6 != 1 {
		goto bE
	}
	eP = 0
	m.StepsLeft = b - 1
	B7 = Fn3021(m, l0, b3, eP, eP)
	a = m.M
	b = m.StepsLeft
	if B7 == eP {
		b4 = eP
		goto H
	}
bE:
	s2 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if s2 != 0 {
		aJ = s2
		goto km
	}
bD:
	B8 = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if B8 != 0 {
		goto aj
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s3 = j1 + 5
	if s3 < 0 {
		goto kq
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	Cc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Cc-j1) <= 4 {
		goto kr
	}
	s4 = s3
ks:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s4
	Cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s5 = Cf + j1
	*(*int32)(unsafe.Add(a, uint32(s5)+1)) = Cb - 1
	Cg = 221
	*(*uint8)(unsafe.Add(a, uint32(s5))) = uint8(Cg)
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Ch = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(s6) <= uint32(Ch) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = s6
aj:
	b4 = 1
H:
	j2 = b4
bF:
	if j2 == 0 {
		E = ba
		goto a
	}
	if bZ != 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 536871015
	s7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s7)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	ay = c + 192
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+420))
	j3 = 536871015
	bb = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+392)))
	if Ci != 0 {
		goto kt
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if tk == 0 {
		goto s
	}
	eQ = bb + 8
	tl = tk << 4
ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if Cm == j3 {
		tq = eQ
		ka = s7
		goto bH
	}
	tm = 16
	tn = tl - tm
	if tn != 0 {
		eQ = eQ + tm
		tl = tn
		goto ku
	}
s:
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+24)))
	tt = 0
	if base.B2i32(Co == tt)|1 == tt {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
bI:
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if Cq != 0 {
		goto kw
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+20, b5, j, 536871015)
	a = m.M
	b = m.StepsLeft
kx:
	m.StepsLeft = b - 1
	Cr = Fn3142(m, c)
	a = m.M
	b = m.StepsLeft
	if Cr == 0 {
		goto n
	}
	kb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	tu = kb + 1
	if tu < 0 {
		goto bz
	}
	tv = j + 12
	Cs = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if kb == Cs {
		goto ky
	}
	tw = tu
kz:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = tw
	Cv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Cw = 138
	*(*uint8)(unsafe.Add(a, uint32(Cv+kb))) = uint8(Cw)
	Cx = *(*int32)(unsafe.Add(a, uint32(j)+184))
	kc = Cx + 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = kc
	Cy = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(Cy) < uint32(kc) {
		goto kA
	}
kB:
	m.StepsLeft = b - 1
	Cz = Fn3143(m, c)
	a = m.M
	b = m.StepsLeft
	if Cz == 0 {
		goto n
	}
	kd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	tx = kd + 1
	if tx < 0 {
		goto bz
	}
	CA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if kd == CA {
		goto kC
	}
	ty = tx
kD:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ty
	CD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	CE = 226
	*(*uint8)(unsafe.Add(a, uint32(CD+kd))) = uint8(CE)
	CF = *(*int32)(unsafe.Add(a, uint32(j)+184))
	ke = CF - 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = ke
	CG = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(ke) <= uint32(CG) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = ke
bG:
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if CH != 0 {
		goto z
	}
	CI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+380)) = uint8(CI)
	CJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = CJ
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if CK != 0 {
		goto kE
	}
kF:
	if bZ == 0 {
		goto kG
	}
kH:
	kl = 0
	m.StepsLeft = b - 1
	Df = Fn3021(m, l0, l1, kl, kl)
	a = m.M
	b = m.StepsLeft
	if Df == kl {
		E = ba
		goto a
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Dh = Fn2985(m, l0, Dg)
	a = m.M
	b = m.StepsLeft
	if Dh == 0 {
		E = ba
		goto a
	}
	aK = ba
	goto az
ce:
	if jT&256 != 0 {
		b1 = eA
		goto D
	}
	Bo = int32(*(*uint16)(unsafe.Add(a, uint32(jS)+33)))
	if Bo&64 != 0 {
		b1 = eA
		goto D
	}
	goto cf
cg:
	Br = *(*int32)(unsafe.Add(a, uint32(jR)+20))
	eB = Br
	goto ch
cj:
	b0 = aH
	eD = eC
	goto M
ck:
	b0 = aH
	eD = eC
	goto M
cm:
	Bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	By = 1
	*(*uint8)(unsafe.Add(a, uint32(Bx)+74)) = uint8(By)
	jW = 0
	goto aw
cn:
	m.StepsLeft = b - 1
	BB = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if BB != 0 {
		BC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		sJ = BC + 5
		goto co
	}
	jW = 0
	goto aw
cq:
	b2 = aI
	eG = eF
	goto O
cr:
	b2 = aI
	eG = eF
	goto O
cu:
	sV = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if sV != a9+44 {
		goto kI
	}
kJ:
	BT = *(*int32)(unsafe.Add(a, uint32(a9)))
	BU = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BU
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	goto cv
kI:
	m.StepsLeft = b - 1
	Fn1062(m, sV)
	a = m.M
	b = m.StepsLeft
	goto kJ
cw:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	BV = *(*int32)(unsafe.Add(a, uint32(eK)+140))
	BW = *(*int32)(unsafe.Add(a, uint32(eK)+144))
	*(*int32)(unsafe.Add(a, uint32(BV+BW<<2))) = sW
	BX = *(*int32)(unsafe.Add(a, uint32(eK)+144))
	*(*int32)(unsafe.Add(a, uint32(eK)+144)) = BX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto cx
ki:
	if jZ&256 != 0 {
		b4 = eL
		goto H
	}
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(jY)+33)))
	if B0&64 != 0 {
		b4 = eL
		goto H
	}
	goto kj
kk:
	B3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eM = B3
	goto kl
kn:
	b3 = aJ
	eO = eN
	goto ak
ko:
	b3 = aJ
	eO = eN
	goto ak
kq:
	B9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ca = 1
	*(*uint8)(unsafe.Add(a, uint32(B9)+74)) = uint8(Ca)
	j2 = 0
	goto bF
kr:
	m.StepsLeft = b - 1
	Cd = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if Cd != 0 {
		Ce = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		s4 = Ce + 5
		goto ks
	}
	j2 = 0
	goto bF
bH:
	tr = 0
	*(*uint16)(unsafe.Add(a, uint32(ay)+9)) = uint16(tr)
	Cn = 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+8)) = uint8(Cn)
	*(*uint8)(unsafe.Add(a, uint32(ay)+11)) = uint8(tr)
	if ka != 0 {
		goto kK
	}
	ts = tq
kL:
	FR = *(*int64)(unsafe.Add(a, uint32(ts)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = FR
	goto bI
bJ:
	if uint32(to) < 2 {
		goto s
	}
	tq = 0
	ka = tp
	goto bH
kt:
	Cj = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if Cj == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	j4 = -934151826
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	j5 = int32(uint32(j4) >> (uint(s8) % 32))
	j6 = *(*int32)(unsafe.Add(a, uint32(b6+j5<<2)))
	if j6 == 0 {
		goto s
	}
	s9 = 32 - s8
	if b6 != 0 {
		goto kM
	}
	ta = 0
kN:
	tb = b6 + ta<<2
	if j4 == j6&-2 {
		goto kO
	}
kP:
	td = -1
	te = int32(int64(td<<(uint(s9)%32)) ^ int64(td))
	tf = te & (j5 + 1)
	tg = *(*int32)(unsafe.Add(a, uint32(b6+tf<<2)))
	if tg == 0 {
		goto s
	}
	j7 = 2
	j8 = tf
	j9 = tg
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j4 == j9&-2 {
		goto kR
	}
kS:
	ti = (j7 + j8) & te
	tj = *(*int32)(unsafe.Add(a, uint32(b6+ti<<2)))
	if tj != 0 {
		j7 = j7 + 1
		j8 = ti
		j9 = tj
		goto kQ
	}
	goto s
kM:
	ta = int32(1) << (uint(s9) % 32)
	goto kN
kO:
	tc = tb + j5<<4
	Ck = *(*int32)(unsafe.Add(a, uint32(tc)))
	if j3 == Ck {
		to = j6
		tp = tc
		goto bJ
	}
	goto kP
kR:
	th = tb + j8<<4
	Cl = *(*int32)(unsafe.Add(a, uint32(th)))
	if j3 == Cl {
		to = j9
		tp = th
		goto bJ
	}
	goto kS
kK:
	ts = ka
	goto kL
kv:
	Cp = *(*int32)(unsafe.Add(a, uint32(b5)+24))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = Cp
	FS = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	*(*int64)(unsafe.Add(a, uint32(ay))) = FS
	goto bI
kw:
	FT = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = FT
	goto kx
ky:
	m.StepsLeft = b - 1
	Ct = Fn11124(m, tv, 1, 128)
	a = m.M
	b = m.StepsLeft
	if Ct == 0 {
		goto n
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	tw = Cu + 1
	goto kz
kA:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = kc
	goto kB
kC:
	m.StepsLeft = b - 1
	CB = Fn11124(m, tv, 1, 128)
	a = m.M
	b = m.StepsLeft
	if CB == 0 {
		goto n
	}
	CC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ty = CC + 1
	goto kD
kE:
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if CL != 0 {
		goto kT
	}
kU:
	kh = 1
bK:
	if kh == 0 {
		E = ba
		goto a
	}
	goto kF
kT:
	tz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	CM = *(*int32)(unsafe.Add(a, uint32(tz)+4))
	m.StepsLeft = b - 1
	az = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto kV
	}
	*(*int64)(unsafe.Add(a, uint32(az)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(az)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(az)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(az))) = tz
kW:
	eR = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if eR != 0 {
		goto kX
	}
	kf = az
kY:
	kg = 0
	if kf == kg {
		kh = kg
		goto bK
	}
	m.StepsLeft = b - 1
	CS = Fn3367(m, kf)
	a = m.M
	b = m.StepsLeft
	if CS == 0 {
		kh = kg
		goto bK
	}
	goto kU
kV:
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	CO = 1
	*(*uint8)(unsafe.Add(a, uint32(CN)+73)) = uint8(CO)
	goto kW
kX:
	bc = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = 0
	if bc != 0 {
		goto kZ
	}
k0:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	CR = *(*int32)(unsafe.Add(a, uint32(B)))
	kf = CR
	goto kY
kZ:
	tA = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	if tA != bc+44 {
		goto k1
	}
k2:
	CP = *(*int32)(unsafe.Add(a, uint32(bc)))
	CQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(CP))) = CQ
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto k0
k1:
	m.StepsLeft = b - 1
	Fn1062(m, tA)
	a = m.M
	b = m.StepsLeft
	goto k2
kG:
	CT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(CT)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4294967296
	CU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = CU
	F = c + 68
	CV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if CV&-3 == 0 {
		goto k3
	}
	kk = *(*int32)(unsafe.Add(a, uint32(F)))
	tF = *(*int32)(unsafe.Add(a, uint32(kk)+184))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = tF
	tG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if tG == 0 {
		T = kk
		goto bL
	}
	tH = kk
	tI = tG
	tJ = tF
k4:
	C5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	tK = 1
	if uint32(tK) < uint32(C5-tK) {
		T = tH
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(tI)+16)) = base.I64_extend_i32_u(tJ) | 4294967296
	C6 = *(*int32)(unsafe.Add(a, uint32(F)))
	T = C6
bL:
	eS = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = eS
	tL = eS + 1
	if tL < 0 {
		goto k5
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if eS == C9 {
		goto k6
	}
	tM = tL
k7:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = tM
	Dc = *(*int32)(unsafe.Add(a, uint32(T)+16))
	Dd = 172
	*(*uint8)(unsafe.Add(a, uint32(Dc+eS))) = uint8(Dd)
	tN = *(*int32)(unsafe.Add(a, uint32(T)+184))
	De = *(*int32)(unsafe.Add(a, uint32(T)+180))
	if uint32(De) < uint32(tN) {
		goto k8
	}
k9:
	eT = 1
al:
	if eT == 0 {
		E = ba
		goto a
	}
	goto kH
k3:
	CW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	CX = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	m.StepsLeft = b - 1
	D = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b7 + 416
	C0 = *(*int32)(unsafe.Add(a, uint32(b7)+416))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C0
	*(*int32)(unsafe.Add(a, uint32(b7)+416)) = D
	if uint32(CW-1) < 2 {
		goto lb
	}
	tB = 6
lc:
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(tB)
	C1 = *(*int32)(unsafe.Add(a, uint32(b7)+420))
	*(*int64)(unsafe.Add(a, uint32(D)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = -1
	ki = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(ki)
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ki
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ki)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C1
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = D + 44
ld:
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	if bd != 0 {
		goto le
	}
	kj = D
lf:
	if kj == 0 {
		goto lg
	}
	tD = *(*int32)(unsafe.Add(a, uint32(F)))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+184))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = tE
	tH = tD
	tI = kj
	tJ = tE
	goto k4
la:
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	CZ = 1
	*(*uint8)(unsafe.Add(a, uint32(CY)+73)) = uint8(CZ)
	goto ld
lb:
	tB = 7
	goto lc
le:
	tC = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	if tC != bd+44 {
		goto lh
	}
li:
	C2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	C3 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(C2))) = C3
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	C4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	kj = C4
	goto lf
lh:
	m.StepsLeft = b - 1
	Fn1062(m, tC)
	a = m.M
	b = m.StepsLeft
	goto li
lg:
	eT = 0
	goto al
k5:
	C7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C8 = 1
	*(*uint8)(unsafe.Add(a, uint32(C7)+74)) = uint8(C8)
	eT = 0
	goto al
k6:
	m.StepsLeft = b - 1
	Da = Fn2959(m, T+12, 1)
	a = m.M
	b = m.StepsLeft
	if Da != 0 {
		Db = *(*int32)(unsafe.Add(a, uint32(T)+20))
		tM = Db + 1
		goto k7
	}
	eT = 0
	goto al
k8:
	*(*int32)(unsafe.Add(a, uint32(T)+180)) = tN
	goto k9
jT:
	tP = 0
	goto jU
jV:
	Dx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Dy = 1
	*(*uint8)(unsafe.Add(a, uint32(Dx)+74)) = uint8(Dy)
	U = L
	goto m
jW:
	m.StepsLeft = b - 1
	DA = Fn2959(m, ak+12, 1)
	a = m.M
	b = m.StepsLeft
	if DA == 0 {
		U = L
		goto m
	}
	DB = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	tR = DB + 1
	goto jX
jY:
	*(*int32)(unsafe.Add(a, uint32(ak)+180)) = kn
	goto jZ
j0:
	tU = 3
	goto j3
j1:
	tT = 3
	goto j2
j4:
	eV = *(*int32)(unsafe.Add(a, uint32(C)+36))
	DX = *(*int32)(unsafe.Add(a, uint32(eV)+140))
	DY = *(*int32)(unsafe.Add(a, uint32(eV)+144))
	*(*int32)(unsafe.Add(a, uint32(DX+DY<<2))) = tX
	DZ = *(*int32)(unsafe.Add(a, uint32(eV)+144))
	*(*int32)(unsafe.Add(a, uint32(eV)+144)) = DZ + 1
	goto j5
j6:
	aL = c - -64
	al = *(*int32)(unsafe.Add(a, uint32(aL)))
	ko = *(*int32)(unsafe.Add(a, uint32(al)+20))
	tY = ko + 1
	if tY < 0 {
		kV = al
		goto am
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if ko == D3 {
		goto lj
	}
	tZ = tY
lk:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = tZ
	be = 0
	D6 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	*(*uint8)(unsafe.Add(a, uint32(D6+ko))) = uint8(be)
	D7 = *(*int32)(unsafe.Add(a, uint32(al)+184))
	kp = D7 + 1
	*(*int32)(unsafe.Add(a, uint32(al)+184)) = kp
	D8 = *(*int32)(unsafe.Add(a, uint32(al)+180))
	if uint32(D8) < uint32(kp) {
		goto ll
	}
lm:
	as = *(*int32)(unsafe.Add(a, uint32(aL)))
	bf = *(*int32)(unsafe.Add(a, uint32(as)+420))
	D9 = m.G0
	N = D9 - 32
	m.G0 = N
	Ea = *(*int32)(unsafe.Add(a, uint32(as)))
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+4))
	if Eb&16390 == 16386 {
		goto ln
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	kx = *(*int32)(unsafe.Add(a, uint32(as)+320))
	if uint32(kw) < uint32(kx) {
		goto lo
	}
	ub = kw
lp:
	m.StepsLeft = b - 1
	Fn10874(m, ub, kx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if eX == 0 {
		E = aK
		goto a
	}
	m.StepsLeft = b - 1
	EW = Fn2957(m, aL)
	a = m.M
	b = m.StepsLeft
	if EW == 0 {
		E = aK
		goto a
	}
	goto j7
am:
	EU = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	EV = 1
	*(*uint8)(unsafe.Add(a, uint32(EU)+74)) = uint8(EV)
	eX = 0
	goto I
lj:
	m.StepsLeft = b - 1
	D4 = Fn11124(m, al+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if D4 == 0 {
		eX = 0
		goto I
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	tZ = D5 + 1
	goto lk
ll:
	*(*int32)(unsafe.Add(a, uint32(al)+180)) = kp
	goto lm
p:
	eX = aM
	goto I
lq:
	if Ek == 0 {
		aM = be
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(aL)))
	kC = *(*int32)(unsafe.Add(a, uint32(am)+20))
	ud = kC + 1
	if ud < 0 {
		kV = am
		goto am
	}
	El = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if kC == El {
		goto lr
	}
	ue = ud
ls:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = ue
	Eo = *(*int32)(unsafe.Add(a, uint32(am)+16))
	Ep = 144
	*(*uint8)(unsafe.Add(a, uint32(Eo+kC))) = uint8(Ep)
	Eq = *(*int32)(unsafe.Add(a, uint32(am)+184))
	kD = Eq - 1
	*(*int32)(unsafe.Add(a, uint32(am)+184)) = kD
	Er = *(*int32)(unsafe.Add(a, uint32(am)+180))
	if uint32(Er) < uint32(kD) {
		goto lt
	}
lu:
	an = *(*int32)(unsafe.Add(a, uint32(aL)))
	kE = *(*int32)(unsafe.Add(a, uint32(an)+20))
	uf = kE + 1
	if uf < 0 {
		kV = an
		goto am
	}
	Es = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if kE == Es {
		goto lv
	}
	ug = uf
lw:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = ug
	Ev = *(*int32)(unsafe.Add(a, uint32(an)+16))
	Ew = 164
	*(*uint8)(unsafe.Add(a, uint32(Ev+kE))) = uint8(Ew)
	Ex = *(*int32)(unsafe.Add(a, uint32(an)+184))
	kF = Ex - 1
	*(*int32)(unsafe.Add(a, uint32(an)+184)) = kF
	Ey = *(*int32)(unsafe.Add(a, uint32(an)+180))
	if uint32(Ey) < uint32(kF) {
		goto lx
	}
ly:
	at = *(*int32)(unsafe.Add(a, uint32(aL)))
	bg = *(*int32)(unsafe.Add(a, uint32(at)+420))
	Ez = m.G0
	O = Ez - 32
	m.G0 = O
	EA = *(*int32)(unsafe.Add(a, uint32(at)))
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+4))
	if EB&16390 == 16386 {
		goto lz
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	kN = *(*int32)(unsafe.Add(a, uint32(at)+320))
	if uint32(kM) < uint32(kN) {
		goto lA
	}
	us = kM
lB:
	m.StepsLeft = b - 1
	Fn10874(m, us, kN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lC:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
lD:
	m.StepsLeft = b - 1
	Fn10874(m, kA, t8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lE:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
lF:
	m.StepsLeft = b - 1
	Fn10874(m, ku, t2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	FU = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N)+20)) = FU
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 536871015
	uc = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(uc)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = uc
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	m.StepsLeft = b - 1
	Ek = Fn3141(m, N)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + 32
	goto lq
ln:
	kq = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(as)+320))
	if uint32(kq) < uint32(kr) {
		goto lG
	}
	t5 = kq
lH:
	m.StepsLeft = b - 1
	Fn10874(m, t5, kr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lI:
	m.StepsLeft = b - 1
	Fn3104(m, N, bf, 536871015, kt)
	a = m.M
	b = m.StepsLeft
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if Ef == 0 {
		goto lE
	}
	goto bM
lG:
	ks = *(*int32)(unsafe.Add(a, uint32(as)+308))
	Ec = *(*int32)(unsafe.Add(a, uint32(as)+316))
	t0 = kq
	kt = bf
lJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(Ec+t0<<2)))
	if -1879048192 <= t1 {
		goto lK
	}
	t3 = ks + 396
lL:
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(t3))))
	if Ee == 14 {
		goto lI
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(t4)+56))
	if uint32(kv) < uint32(kr) {
		t0 = kv
		kt = t4
		goto lJ
	}
	t5 = kv
	goto lH
lK:
	ku = t1 & 268435455
	t2 = *(*int32)(unsafe.Add(a, uint32(ks)+156))
	if uint32(t2) <= uint32(ku) {
		goto lF
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(ks)+152))
	t3 = Ed + ku*20 + 16
	goto lL
lM:
	m.StepsLeft = b - 1
	Fn3104(m, N, bf, 536871015, kz)
	a = m.M
	b = m.StepsLeft
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if Ej == 0 {
		goto lC
	}
	goto bM
lo:
	ky = *(*int32)(unsafe.Add(a, uint32(as)+308))
	Eg = *(*int32)(unsafe.Add(a, uint32(as)+316))
	t6 = kw
	kz = bf
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(Eg+t6<<2)))
	if -1879048192 <= t7 {
		goto lO
	}
	t9 = ky + 396
lP:
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(t9))))
	if Ei == 0 {
		goto lM
	}
	ua = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(ua)+56))
	if uint32(kB) < uint32(kx) {
		t6 = kB
		kz = ua
		goto lN
	}
	ub = kB
	goto lp
lO:
	kA = t7 & 268435455
	t8 = *(*int32)(unsafe.Add(a, uint32(ky)+156))
	if uint32(t8) <= uint32(kA) {
		goto lD
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(ky)+152))
	t9 = Eh + kA*20 + 16
	goto lP
lr:
	m.StepsLeft = b - 1
	Em = Fn11124(m, am+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if Em == 0 {
		aM = be
		goto p
	}
	En = *(*int32)(unsafe.Add(a, uint32(am)+20))
	ue = En + 1
	goto ls
lt:
	*(*int32)(unsafe.Add(a, uint32(am)+180)) = kD
	goto lu
lv:
	m.StepsLeft = b - 1
	Et = Fn11124(m, an+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if Et == 0 {
		aM = be
		goto p
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ug = Eu + 1
	goto lw
lx:
	*(*int32)(unsafe.Add(a, uint32(an)+180)) = kF
	goto ly
lQ:
	if EK == 0 {
		aM = be
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aL)))
	kS = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	uu = kS + 1
	if uu < 0 {
		goto lR
	}
	EN = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if kS == EN {
		goto lS
	}
	uv = uu
lT:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = uv
	EQ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ER = 141
	*(*uint8)(unsafe.Add(a, uint32(EQ+kS))) = uint8(ER)
	ES = *(*int32)(unsafe.Add(a, uint32(ao)+184))
	kT = 1
	kU = ES - kT
	*(*int32)(unsafe.Add(a, uint32(ao)+184)) = kU
	ET = *(*int32)(unsafe.Add(a, uint32(ao)+180))
	if uint32(kU) <= uint32(ET) {
		aM = kT
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+180)) = kU
	aM = kT
	goto p
lU:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
lV:
	m.StepsLeft = b - 1
	Fn10874(m, kQ, up)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lW:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
lX:
	m.StepsLeft = b - 1
	Fn10874(m, kK, uj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	FV = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O)+20)) = FV
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 536871015
	ut = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(ut)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ut
	*(*int32)(unsafe.Add(a, uint32(O))) = at
	m.StepsLeft = b - 1
	EK = Fn3141(m, O)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + 32
	goto lQ
lz:
	kG = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	kH = *(*int32)(unsafe.Add(a, uint32(at)+320))
	if uint32(kG) < uint32(kH) {
		goto lY
	}
	um = kG
lZ:
	m.StepsLeft = b - 1
	Fn10874(m, um, kH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l0:
	m.StepsLeft = b - 1
	Fn3104(m, O, bg, 536871015, kJ)
	a = m.M
	b = m.StepsLeft
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if EF == 0 {
		goto lW
	}
	goto bN
lY:
	kI = *(*int32)(unsafe.Add(a, uint32(at)+308))
	EC = *(*int32)(unsafe.Add(a, uint32(at)+316))
	uh = kG
	kJ = bg
l1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ui = *(*int32)(unsafe.Add(a, uint32(EC+uh<<2)))
	if -1879048192 <= ui {
		goto l2
	}
	uk = kI + 396
l3:
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(uk))))
	if EE == 14 {
		goto l0
	}
	ul = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(ul)+56))
	if uint32(kL) < uint32(kH) {
		uh = kL
		kJ = ul
		goto l1
	}
	um = kL
	goto lZ
l2:
	kK = ui & 268435455
	uj = *(*int32)(unsafe.Add(a, uint32(kI)+156))
	if uint32(uj) <= uint32(kK) {
		goto lX
	}
	ED = *(*int32)(unsafe.Add(a, uint32(kI)+152))
	uk = ED + kK*20 + 16
	goto l3
l4:
	m.StepsLeft = b - 1
	Fn3104(m, O, bg, 536871015, kP)
	a = m.M
	b = m.StepsLeft
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if EJ == 0 {
		goto lU
	}
	goto bN
lA:
	kO = *(*int32)(unsafe.Add(a, uint32(at)+308))
	EG = *(*int32)(unsafe.Add(a, uint32(at)+316))
	un = kM
	kP = bg
l5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uo = *(*int32)(unsafe.Add(a, uint32(EG+un<<2)))
	if -1879048192 <= uo {
		goto l6
	}
	uq = kO + 396
l7:
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(uq))))
	if EI == 0 {
		goto l4
	}
	ur = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(ur)+56))
	if uint32(kR) < uint32(kN) {
		un = kR
		kP = ur
		goto l5
	}
	us = kR
	goto lB
l6:
	kQ = uo & 268435455
	up = *(*int32)(unsafe.Add(a, uint32(kO)+156))
	if uint32(up) <= uint32(kQ) {
		goto lV
	}
	EH = *(*int32)(unsafe.Add(a, uint32(kO)+152))
	uq = EH + kQ*20 + 16
	goto l7
lR:
	EL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	EM = 1
	*(*uint8)(unsafe.Add(a, uint32(EL)+74)) = uint8(EM)
	eX = 0
	goto I
lS:
	m.StepsLeft = b - 1
	EO = Fn11124(m, ao+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if EO == 0 {
		aM = be
		goto p
	}
	EP = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	uv = EP + 1
	goto lT
j8:
	E1 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	E2 = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if E1 == E2 {
		goto ka
	}
	goto j9
kb:
	E4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E5 = 1
	*(*uint8)(unsafe.Add(a, uint32(E4)+74)) = uint8(E5)
	kY = 0
	goto bC
kc:
	m.StepsLeft = b - 1
	E7 = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if E7 == 0 {
		kY = 0
		goto bC
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	uy = E8 + 1
	goto kd
ke:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = uz
	goto kf
bO:
	m.StepsLeft = b - 1
	Fn1062(m, uE)
	a = m.M
	b = m.StepsLeft
	goto ai
kh:
	uD = *(*int32)(unsafe.Add(a, uint32(z)+440))
	if uD == k0 {
		goto ai
	}
	uE = uD
	goto bO
kg:
	uC = *(*int32)(unsafe.Add(a, uint32(z)+440))
	if uC != k0 {
		uE = uC
		goto bO
	}
	goto ai
jP:
	uG = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	if uG != bh+44 {
		goto l8
	}
l9:
	Fj = *(*int32)(unsafe.Add(a, uint32(bh)))
	Fk = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(Fj))) = Fk
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto jQ
l8:
	m.StepsLeft = b - 1
	Fn1062(m, uG)
	a = m.M
	b = m.StepsLeft
	goto l9
jR:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fl = *(*int32)(unsafe.Add(a, uint32(e0)+140))
	Fm = *(*int32)(unsafe.Add(a, uint32(e0)+144))
	*(*int32)(unsafe.Add(a, uint32(Fl+Fm<<2))) = uH
	Fn = *(*int32)(unsafe.Add(a, uint32(e0)+144))
	*(*int32)(unsafe.Add(a, uint32(e0)+144)) = Fn + 1
	goto jS
b6:
	m.StepsLeft = b - 1
	Fn1062(m, uJ)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	uL = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	if uL != bj+44 {
		goto ma
	}
mb:
	Fx = *(*int32)(unsafe.Add(a, uint32(bj)))
	Fy = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(Fx))) = Fy
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto b9
ma:
	m.StepsLeft = b - 1
	Fn1062(m, uL)
	a = m.M
	b = m.StepsLeft
	goto mb
ca:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Fz = *(*int32)(unsafe.Add(a, uint32(e2)+140))
	FA = *(*int32)(unsafe.Add(a, uint32(e2)+144))
	*(*int32)(unsafe.Add(a, uint32(Fz+FA<<2))) = uM
	FB = *(*int32)(unsafe.Add(a, uint32(e2)+144))
	*(*int32)(unsafe.Add(a, uint32(e2)+144)) = FB + 1
	goto cb
cc:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	FE = *(*int32)(unsafe.Add(a, uint32(e3)+140))
	FF = *(*int32)(unsafe.Add(a, uint32(e3)+144))
	*(*int32)(unsafe.Add(a, uint32(FE+FF<<2))) = uN
	FG = *(*int32)(unsafe.Add(a, uint32(e3)+144))
	*(*int32)(unsafe.Add(a, uint32(e3)+144)) = FG + 1
	goto cd
}
func Fn5241(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var az, aA, aB, cg, e, ch, ht, ci, cj, Q, ck, hu, cl, hv, u, cm int32
	var cn, hw, hx, d, hy, co, hz, aC, cp, aD, hA, hB, hC, aE, hD, hE int32
	var R, hF, hG, cq, hH, hI, hJ, S, hK, cr, aF, hL, hM, aG, cs, aH int32
	var hN, hO, hP, aI, hQ, hR, T, hS, hT, ct, hU, aJ, cu, hV, hW, hX int32
	var aK, hY, cv, hZ, cw, q, r, n, h0, h1, h2, h3, h4, h5, D, v int32
	var cx, h6, h7, cy, h8, cz, cA, h9, cB, cC, ia, E, F, cD, w, ib int32
	var ic, id, ie, ig, aL, cE, ih, aM, cF, aN, aO, aP, cG, cH, cI, cJ int32
	var f, aQ, G, x, cK, ii, ij, cL, ik, cM, cN, il, cO, cP, im, H int32
	var I, cQ, y, in, io, ip, iq, ir, aR, cR, is, aS, cS, aT, aU, aV int32
	var cT, cU, cV, cW, g, aW, it, iu, cX, iv, iw, aX, cY, aY, ix, iy int32
	var iz, aZ, iA, iB, U, iC, iD, cZ, iE, V, iF, iG, c0, iH, c1, iI int32
	var c2, iJ, iK, b, a0, iL, J, c3, c4, iM, iN, c5, c6, c7, iO, iP int32
	var c8, c9, iQ, iR, W, da, iS, iT, iU, db, iV, iW, iX, dc, iY, iZ int32
	var a1, i0, i1, i2, dd, i3, i4, i5, i6, i7, de, i8, i9, ja, df, jb int32
	var jc, jd, dg, je, jf, a2, jg, jh, ji, dh, jj, jk, jl, jm, X, jn int32
	var jo, jp, Y, di, jq, jr, js, dj, jt, ju, jv, dk, jw, jx, a3, jy int32
	var jz, jA, dl, jB, jC, jD, jE, jF, dm, jG, jH, jI, dn, jJ, jK, jL int32
	var do, jM, jN, a4, jO, jP, jQ, dp, jR, jS, jT, jU, Z, jV, jW, jX int32
	var aa, dq, ab, jY, jZ, dr, j0, j1, j2, ds, j3, j4, a5, j5, j6, j7 int32
	var dt, j8, j9, ka, kb, a6, kc, kd, a7, ac, du, ke, kf, kg, dv, kh int32
	var ki, kj, dw, kk, kl, a8, km, kn, ko, dx, kp, dy, kq, dz, kr, ks int32
	var a9, kt, ku, kv, kw, dA, kx, ky, dB, kz, kA, ba, kB, kC, kD, dC int32
	var kE, kF, kG, kH, kI, dD, kJ, kK, kL, dE, kM, kN, bb, kO, kP, kQ int32
	var dF, kR, kS, kT, kU, ad, kV, kW, dG, ae, dH, kX, kY, kZ, dI, k0 int32
	var k1, k2, dJ, k3, k4, bc, k5, k6, k7, dK, k8, dL, k9, dM, la, lb int32
	var bd, lc, ld, le, lf, dN, lg, lh, dO, li, lj, be, lk, ll, lm, dP int32
	var ln, lo, lp, dQ, lq, lr, ls, af, dR, lt, lu, lv, dS, lw, dT, lx int32
	var dU, ly, lz, bf, lA, lB, lC, dV, lD, lE, lF, lG, lH, dW, lI, lJ int32
	var lK, dX, lL, dY, lM, dZ, lN, lO, bg, lP, lQ, lR, d0, lS, lT, lU int32
	var lV, lW, s, d1, ag, lX, lY, d2, lZ, l4, l5, d3, l6, l7, bh, l8 int32
	var l9, ma, d4, mb, mc, md, me, mf, mg, d5, mh, mi, mj, d6, mk, ml int32
	var bi, mm, mn, mo, d7, mp, mq, mr, ms, mt, d8, ah, mu, mv, mw, d9 int32
	var mx, my, mz, ea, mA, mB, bj, mC, mD, mE, eb, mF, mG, mH, mI, mJ int32
	var mK, ec, mL, mM, mN, ed, mO, mP, bk, mQ, mR, mS, ee, mT, mU, mV int32
	var mW, mX, ef, eg, bl, mY, bm, mZ, m0, eh, ei, m1, m2, m3, ej, m4 int32
	var m5, m6, ek, m7, m8, bn, m9, na, nb, el, nc, nd, ne, nf, ng, em int32
	var nh, en, eo, ni, nj, nk, ep, nl, nm, nn, eq, no, np, bo, nq, nr int32
	var ns, er, nt, nu, nv, nw, nx, es, et, bp, ny, nz, ai, eu, ev, nA int32
	var nB, nC, ew, nD, nE, nF, ex, nG, nH, bq, nI, nJ, nK, ey, nL, nM int32
	var nN, nO, nP, ez, eA, nQ, nR, nS, eB, nT, nU, nV, eC, nW, nX, br int32
	var nY, nZ, n0, eD, n1, n2, n3, n4, n5, n6, n7, bs, K, n8, eE, eF int32
	var n9, oa, ob, eG, oc, od, oe, eH, of, og, bt, oh, oi, oj, eI, ok int32
	var ol, om, on, oo, eJ, eK, op, oq, or, eL, os, ot, ou, eM, ov, ow int32
	var bu, ox, oy, oz, eN, oA, oB, oC, oD, oE, oF, oG, bv, oH, eO, oI int32
	var oJ, eP, oK, oL, oM, oN, aj, eQ, oO, oP, oQ, eR, oR, oS, oT, eS int32
	var oU, oV, bw, oW, oX, oY, eT, oZ, o0, o1, o2, o3, eU, o4, o5, o6 int32
	var eV, o7, o8, o9, eW, pa, pb, bx, pc, pd, pe, eX, pf, pg, ph, pi int32
	var ak, pj, pk, pl, al, eY, pm, pn, po, eZ, pp, pq, pr, e0, ps, pt int32
	var by, pu, pv, pw, e1, px, py, pz, pA, pB, e2, pC, pD, pE, e3, pF int32
	var pG, pH, e4, pI, pJ, bz, pK, pL, pM, e5, pN, pO, pP, pQ, am, pR int32
	var pS, bA, pT, bB, e6, bC, e7, e8, pU, pV, pW, e9, pX, pY, pZ, fa int32
	var p0, p1, bD, p2, p3, p4, fb, p5, p6, p7, p8, p9, bE, qa, qb, fc int32
	var fd, qc, fe, ff, qd, qe, qf, fg, qg, qh, qi, fh, qj, qk, bF, ql int32
	var qm, qn, fi, qo, qp, qq, qr, qs, bG, qt, qu, fj, qv, bH, fk, qw int32
	var qx, fl, fm, an, fn, fo, qy, qz, qA, fp, qB, qC, qD, fq, qE, qF int32
	var bI, qG, qH, qI, fr, qJ, qK, qL, qM, qN, fs, ft, qO, qP, qQ, fu int32
	var qR, qS, qT, fv, qU, qV, bJ, qW, qX, qY, fw, qZ, q0, q1, q2, q3 int32
	var q4, q5, bK, fx, q6, q7, q8, fy, q9, ra, rb, fz, rc, rd, bL, re int32
	var rf, rg, fA, rh, ri, rj, rk, rl, bM, rm, fB, fC, fD, rn, fE, fF int32
	var ro, rp, rq, fG, rr, rs, rt, fH, ru, rv, bN, rw, rx, ry, fI, rz int32
	var rA, rB, rC, rD, L, rE, fJ, fK, rF, rG, rH, fL, rI, rJ, rK, fM int32
	var rL, rM, bO, rN, rO, rP, fN, rQ, rR, rS, rT, rU, fO, fP, rV, rW int32
	var rX, fQ, rY, rZ, r0, fR, r1, r2, bP, r3, r4, r5, fS, r6, r7, r8 int32
	var r9, sa, sb, sc, bQ, sd, bR, bS, se, sf, fT, fU, fV, sg, sh, si int32
	var fW, sj, sk, sl, fX, sm, sn, bT, so, sp, sq, fY, sr, ss, st, su int32
	var sv, fZ, f0, sw, sx, sy, f1, sz, f2, sA, sB, sC, f3, sD, sE, sF int32
	var f4, sG, sH, bU, sI, sJ, sK, f5, sL, sM, sN, sO, sP, bV, sQ, f6 int32
	var f7, sR, f8, sS, sT, ao, f9, sU, sV, sW, ga, sX, sY, sZ, gb, ap int32
	var gc, s0, s1, s2, gd, s3, s4, s5, ge, s6, s7, bW, s8, s9, ta, gf int32
	var tb, tc, td, te, tf, gg, tg, th, ti, gh, tj, tk, tl, gi, tm, tn int32
	var bX, to, tp, tq, gj, tr, ts, tt, tu, tv, bY, tw, tx, ty, bZ, tz int32
	var tA, tB, gk, tC, tD, tE, tF, tG, gl, tH, tI, tJ, gm, tK, tL, tM int32
	var gn, tN, tO, b0, tP, tQ, tR, gp, tS, tT, tU, tV, tW, b1, tX, gq int32
	var gr, tY, b2, aq, gs, ar, tZ, t0, gt, t1, t2, t3, gu, t4, t5, b3 int32
	var t6, t7, t8, gv, t9, ua, ub, uc, as, ud, gw, ue, at, gx, uf, ug int32
	var uh, gy, ui, uj, uk, gz, ul, um, b4, un, uo, up, gA, uq, gB, ur int32
	var gC, us, ut, b5, uu, uv, uw, ux, gD, uy, uz, gE, uA, uB, b6, uC int32
	var uD, uE, gF, uF, uG, uH, uI, uJ, gG, uK, uL, uM, gH, uN, uO, b7 int32
	var uP, uQ, uR, gI, uS, uT, uU, uV, N, uW, uX, au, gJ, uY, uZ, u0 int32
	var gK, u1, u2, u3, gL, u4, u5, b8, u6, u7, u8, gM, u9, gN, va, gO int32
	var vb, vc, b9, vd, ve, vf, vg, gP, vh, vi, gQ, vj, vk, ca, vl, vm int32
	var vn, gR, vo, vp, vq, h, i, O, vr, vs, vt, vu, vv, vw, gS, gT int32
	var gU, vx, vy, vz, vA, j, vB, vC, vD, vE, vF, vG, gV int32
	var vH, vI, o, k, gW, gX, gY, p, l, gZ, g0, g1, vJ, g2, g3, t int64
	var g4, vK, g5, vL, z, g6, cb, g7, g8, vM, g9, ha, av, cc, P, vN int64
	var A, B, vO, cd, hb, vP, hc, hd, vQ, vR, aw, vS, he, hf, vT, C int64
	var hg, ax, hh, vU, hi, ce, ay, cf, vV, vW, hj, hk, vX, hl, hm, vY int64
	var hn, ho, hp, hq, hr, hs float64
	_, _ = ig, ir
	az = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = l0
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = l1
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = cg
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	ht = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ci = 8
	*(*int64)(unsafe.Add(a, uint32(az-ci))) = 4294967296
	cj = 12
	Q = az - cj
	*(*int32)(unsafe.Add(a, uint32(Q))) = ht + 48
	*(*int32)(unsafe.Add(a, uint32(ch))) = Q
	ck = az - 16
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj
	hu = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(hu)+36)) = Q
	cl = *(*int32)(unsafe.Add(a, uint32(e)+112))
	hv = *(*int32)(unsafe.Add(a, uint32(cl)+60))
	*(*int32)(unsafe.Add(a, uint32(cl)+60)) = ck
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	cm = aA + ci
	cn = aB + 24
	hw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hx = m.G0
	d = hx - 400
	m.G0 = d
	hy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = hy + cg
	co = *(*int32)(unsafe.Add(a, uint32(u)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(co)+92))
	if hz == 0 {
		goto R
	}
	hI = *(*int32)(unsafe.Add(a, uint32(co)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	S = hJ
h:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if hK&32 == 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if cr&3 != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	if aF == 0 {
		goto f
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+68)))
	if hL != 1 {
		goto f
	}
	hM = 2
	*(*uint8)(unsafe.Add(a, uint32(aF)+68)) = uint8(hM)
f:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+60))
	cs = aG & 3
	if 2 <= uint32(cs) {
		goto S
	}
	aI = aG & -4
	hQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	if hQ&1 != 0 {
		goto T
	}
	T = aI
U:
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if hS&1 != 0 {
		goto V
	}
	ct = T
W:
	hU = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	aJ = hU
n:
	cu = 52
	hV = *(*int32)(unsafe.Add(a, uint32(aJ+cu)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(hW+hX+33))))
	hY = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hY
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8590616, d+16)
	a = m.M
	c = m.StepsLeft
	cv = e + cu
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cv
	vH = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = vH
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cw = d + 40
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hZ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cv
	vI = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = vI
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cw
	q = d + 32
	r = d + 48
	n = 0
	switch aK - 25 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
		j = n
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	}
d:
	vB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	vC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	vE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vE
	m.G0 = d + 400
	vF = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = vF
	vG = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(vG)+60)) = hv
	hm = -523986010112
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = hm
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = hm
	if j != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8592009
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aC = *(*int32)(unsafe.Add(a, uint32(u)+60))
	cp = aC & 3
	if 2 <= uint32(cp) {
		goto ag
	}
	aE = aC & -4
	hD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	if hD&1 != 0 {
		goto ah
	}
	R = aE
ai:
	hF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if hF&1 != 0 {
		goto aj
	}
	cq = R
ak:
	hH = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	S = hH
	goto h
ag:
	if cp == 3 {
		goto o
	}
	aD = aC & -4
	hA = 0
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	if hB&1 == hA {
		S = aD
		goto h
	}
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	S = hC & -8
	goto h
ah:
	hE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	R = hE & -8
	goto ai
aj:
	hG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	cq = hG & -8
	goto ak
p:
	goto o
S:
	if cs == 3 {
		goto p
	}
	aH = aG & -4
	hN = 0
	hO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	if hO&1 == hN {
		aJ = aH
		goto n
	}
	hP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	aJ = hP & -8
	goto n
T:
	hR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	T = hR & -8
	goto U
V:
	hT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	ct = hT & -8
	goto W
e:
	vJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	*(*int64)(unsafe.Add(a, uint32(hw+72))) = vJ | -515396075520
	m.StepsLeft = c - 1
	Fn4323(m, e, u, l2)
	a = m.M
	c = m.StepsLeft
	cX = 1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if iv&3 == 2 {
		j = cX
		goto d
	}
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if iw&1 != 0 {
		j = cX
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+60))
	cY = aX & 3
	if 2 <= uint32(cY) {
		goto al
	}
	aZ = aX & -4
	iA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)))))
	if iA&1 != 0 {
		goto am
	}
	U = aZ
an:
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if iC&1 != 0 {
		goto ao
	}
	cZ = U
ap:
	iE = *(*int32)(unsafe.Add(a, uint32(cZ+32)))
	V = iE
q:
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = e + 16
	iF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + 384
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = iF
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = V
	iG = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	c0 = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if c0 != 0 {
		goto aq
	}
	c1 = 0
ar:
	iI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	iK = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = d + 56
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25412100
	g2 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = g2
	iL = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+132)) = uint8(iL)
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = J
	g3 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = g3
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = g2
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = iK
	c3 = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c3
	c4 = d + 152
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = c4
	iM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+116)) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = cn
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = cm
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = J
	iN = 21
	*(*uint8)(unsafe.Add(a, uint32(d)+360)) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = iG + c1
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = d + 392
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+332)) = g3
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = -64512
	c5 = d + 296
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = c5
	c6 = 3
	c7 = iJ & c6
	*(*uint8)(unsafe.Add(a, uint32(d)+361)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(d)+363)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(d)+362)) = uint8(base.B2i32(c2|c7 == J))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iO + a0
	iP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iP + a0
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	c9 = c8 - 25
	if uint32(c9&255) <= uint32(c6) {
		goto as
	}
at:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+316))
	A = *(*int64)(unsafe.Add(a, uint32(ny)))
	B = A & -4294967296
	if base.B2i32(base.B2i32(B == -541165879296)|base.B2i32(B == -515396075520) == 0)&base.B2i32(B != -532575944704) != 0 {
		goto r
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vO = int64(*(*uint32)(unsafe.Add(a, uint32(nz)+4)))
	cd = vO << 32
	if base.B2i32(base.B2i32(cd == -541165879296)|base.B2i32(cd == -515396075520) == 0)&base.B2i32(cd != -532575944704) != 0 {
		goto r
	}
	ai = 0
	hb = A & -4294967296
	if hb != -532575944704 {
		goto au
	}
	ez = d + 72
	eA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eA == nQ {
		goto av
	}
	eB = eA
aw:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nU = 2
	*(*uint8)(unsafe.Add(a, uint32(eB+nT))) = uint8(nU)
	nV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eC = nV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	br = eC
ax:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nY == br {
		goto ay
	}
	eD = br
az:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n2 = 0
	*(*uint8)(unsafe.Add(a, uint32(eD+n1))) = uint8(n2)
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n3 + 1
aA:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n5 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	n6 = Fn4818(m, b)
	a = m.M
	c = m.StepsLeft
	bs = n6
s:
	K = 1
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vP = *(*int64)(unsafe.Add(a, uint32(n8)))
	hc = vP & -4294967296
	if hc != -532575944704 {
		goto aB
	}
	eJ = d + 72
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	op = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eK == op {
		goto aC
	}
	eL = eK
aD:
	os = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ot = 2
	*(*uint8)(unsafe.Add(a, uint32(eL+os))) = uint8(ot)
	ou = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eM = ou + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	bu = eM
aE:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ox == bu {
		goto aF
	}
	eN = bu
aG:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oB = 0
	*(*uint8)(unsafe.Add(a, uint32(eN+oA))) = uint8(oB)
	oC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oC + 1
aH:
	oE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oE + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	oF = Fn4818(m, b)
	a = m.M
	c = m.StepsLeft
	bv = oF
t:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, oH, bs, bv, 150)
	a = m.M
	c = m.StepsLeft
	h = K
	i = 8577720
a:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = i
	O = h
g:
	if O != 1 {
		goto u
	}
	vr = *(*int32)(unsafe.Add(a, uint32(d)+392))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+360)))
	vt = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+398)) = uint16(vt)
	m.StepsLeft = c - 1
	vu = Fn4344(m, e, b, vs, vr, iI, l2, 1, d+398)
	a = m.M
	c = m.StepsLeft
	if vu != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8506087
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25412100
	gS = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if c5 != gS {
		goto aJ
	}
aK:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if c4 != gT {
		goto aL
	}
aM:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if c3 != gU {
		goto aN
	}
aO:
	vx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	vy = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vy
	vz = *(*int32)(unsafe.Add(a, uint32(d)+384))
	vA = *(*int32)(unsafe.Add(a, uint32(d)+388))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vA
	j = 1
	goto d
v:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	iu = it ^ 1
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(iu)
	goto e
aa:
	p = *(*int64)(unsafe.Add(a, uint32(q)))
	hq = base.F64_reinterpret_i64(p)
	l = *(*int64)(unsafe.Add(a, uint32(r)))
	gZ = -549755813889
	if base.B2i32(4294967296 <= uint64(p^l))&(base.B2i32(uint64(gZ) < uint64(l))|base.B2i32(uint64(gZ) < uint64(p))) == 0 {
		goto aP
	}
	g1 = -536870912001
	if base.B2i32(uint64(g1) < uint64(l))|base.B2i32(uint64(g1) < uint64(p)) != 0 {
		g = 0
		goto b
	}
	if uint64(l) < 18446743528248705024 {
		goto aQ
	}
	hr = base.F64_convert_i32_s(base.I32_wrap_i64(l))
aR:
	if uint64(p) < 18446743528248705024 {
		goto aS
	}
	hs = base.F64_convert_i32_s(base.I32_wrap_i64(p))
aT:
	g = base.F64_eq(hr, hs)
b:
	*(*uint8)(unsafe.Add(a, uint32(d+23))) = uint8(g)
	aW = 1
w:
	if aW == 0 {
		j = n
		goto d
	}
	goto v
Z:
	o = *(*int64)(unsafe.Add(a, uint32(q)))
	hn = base.F64_reinterpret_i64(o)
	k = *(*int64)(unsafe.Add(a, uint32(r)))
	gW = -549755813889
	if base.B2i32(4294967296 <= uint64(o^k))&(base.B2i32(uint64(gW) < uint64(k))|base.B2i32(uint64(gW) < uint64(o))) == 0 {
		goto aU
	}
	gY = -536870912001
	if base.B2i32(uint64(gY) < uint64(k))|base.B2i32(uint64(gY) < uint64(o)) != 0 {
		f = 0
		goto c
	}
	if uint64(k) < 18446743528248705024 {
		goto aV
	}
	ho = base.F64_convert_i32_s(base.I32_wrap_i64(k))
aW:
	if uint64(o) < 18446743528248705024 {
		goto aX
	}
	hp = base.F64_convert_i32_s(base.I32_wrap_i64(o))
aY:
	f = base.F64_eq(ho, hp)
c:
	*(*uint8)(unsafe.Add(a, uint32(d+23))) = uint8(f)
	aQ = 1
x:
	if aQ != 0 {
		goto e
	}
	j = n
	goto d
Y:
	m.StepsLeft = c - 1
	h5 = Fn6521(m, e, r, q, d+23)
	a = m.M
	c = m.StepsLeft
	if h5 != 0 {
		goto v
	}
	j = n
	goto d
X:
	m.StepsLeft = c - 1
	h4 = Fn6521(m, e, r, q, d+23)
	a = m.M
	c = m.StepsLeft
	if h4 != 0 {
		goto e
	}
	j = n
	goto d
ae:
	m.StepsLeft = c - 1
	h3 = Fn5205(m, e, r, q, d+23)
	a = m.M
	c = m.StepsLeft
	if h3 != 0 {
		goto e
	}
	j = n
	goto d
ac:
	m.StepsLeft = c - 1
	h2 = Fn5204(m, e, r, q, d+23)
	a = m.M
	c = m.StepsLeft
	if h2 != 0 {
		goto e
	}
	j = n
	goto d
ad:
	m.StepsLeft = c - 1
	h1 = Fn5203(m, e, r, q, d+23)
	a = m.M
	c = m.StepsLeft
	if h1 != 0 {
		goto e
	}
	j = n
	goto d
ab:
	m.StepsLeft = c - 1
	h0 = Fn5202(m, e, r, q, d+23)
	a = m.M
	c = m.StepsLeft
	if h0 != 0 {
		goto e
	}
	j = n
	goto d
aU:
	gX = k & -4294967296
	if gX == -489626271744 {
		goto aZ
	}
	if uint64(k) <= 18446743528248705023 {
		goto a0
	}
	if gX == -493921239040 {
		goto a1
	}
	f = base.B2i32(k == o)
	goto c
aZ:
	D = base.I32_wrap_i64(k)
	v = base.I32_wrap_i64(o)
	if D == v {
		f = 1
		goto c
	}
	cx = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if h6 != h7 {
		f = cx
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if cy&8 != 0 {
		goto a2
	}
a3:
	if cy&16 != 0 {
		cA = D
		goto y
	}
	m.StepsLeft = c - 1
	cz = Fn5955(m, D, e)
	a = m.M
	c = m.StepsLeft
	if cz != 0 {
		cA = cz
		goto y
	}
	aQ = 0
	goto x
a2:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if h8&8 != 0 {
		f = cx
		goto c
	}
	goto a3
y:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if h9&16 != 0 {
		cC = v
		goto z
	}
	m.StepsLeft = c - 1
	cB = Fn5955(m, v, e)
	a = m.M
	c = m.StepsLeft
	if cB != 0 {
		cC = cB
		goto z
	}
	aQ = 0
	goto x
z:
	m.StepsLeft = c - 1
	ia = Fn5958(m, cA, cC)
	a = m.M
	c = m.StepsLeft
	f = ia
	goto c
a0:
	f = base.F64_eq(hn, base.F64_reinterpret_i64(k))
	goto c
a1:
	E = base.I32_wrap_i64(k)
	F = base.I32_wrap_i64(o)
	if E == F {
		f = 1
		goto c
	}
	cD = 0
	w = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if w != ib {
		f = cD
		goto c
	}
	ic = *(*int32)(unsafe.Add(a, uint32(F)))
	id = *(*int32)(unsafe.Add(a, uint32(E)))
	if (ic^id)&8 != 0 {
		f = cD
		goto c
	}
	if w == 0 {
		f = 1
		goto c
	}
	ie = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ig = base.B2i32(uint32(w) < 3)
	if uint32(w) < 3 {
		goto a4
	}
	aL = ie
a5:
	if aL != 0 {
		goto a6
	}
	cE = 4
a7:
	ih = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(w) < 3 {
		goto a8
	}
	aM = ih
a9:
	if aM != 0 {
		goto ba
	}
	cF = 4
bb:
	aN = cF
	aO = cE
	aP = w - 1
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	cH = *(*int32)(unsafe.Add(a, uint32(aO)))
	cI = base.B2i32(cG == cH)
	if cG != cH {
		f = cI
		goto c
	}
	cJ = 4
	if aP != 0 {
		aN = aN + cJ
		aO = aO + cJ
		aP = aP - 1
		goto bc
	}
	f = cI
	goto c
a4:
	aL = F + 8
	goto a5
a6:
	cE = aL
	goto a7
a8:
	aM = E + 8
	goto a9
ba:
	cF = aM
	goto bb
aV:
	ho = base.F64_reinterpret_i64(k)
	goto aW
aX:
	hp = hn
	goto aY
aP:
	g0 = l & -4294967296
	if g0 == -489626271744 {
		goto bd
	}
	if uint64(l) <= 18446743528248705023 {
		goto be
	}
	if g0 == -493921239040 {
		goto bf
	}
	g = base.B2i32(l == p)
	goto b
bd:
	G = base.I32_wrap_i64(l)
	x = base.I32_wrap_i64(p)
	if G == x {
		g = 1
		goto b
	}
	cK = 0
	ii = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ii != ij {
		g = cK
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if cL&8 != 0 {
		goto bg
	}
bh:
	if cL&16 != 0 {
		cN = G
		goto A
	}
	m.StepsLeft = c - 1
	cM = Fn5955(m, G, e)
	a = m.M
	c = m.StepsLeft
	if cM != 0 {
		cN = cM
		goto A
	}
	aW = 0
	goto w
bg:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ik&8 != 0 {
		g = cK
		goto b
	}
	goto bh
A:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if il&16 != 0 {
		cP = x
		goto B
	}
	m.StepsLeft = c - 1
	cO = Fn5955(m, x, e)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		cP = cO
		goto B
	}
	aW = 0
	goto w
B:
	m.StepsLeft = c - 1
	im = Fn5958(m, cN, cP)
	a = m.M
	c = m.StepsLeft
	g = im
	goto b
be:
	g = base.F64_eq(hq, base.F64_reinterpret_i64(l))
	goto b
bf:
	H = base.I32_wrap_i64(l)
	I = base.I32_wrap_i64(p)
	if H == I {
		g = 1
		goto b
	}
	cQ = 0
	y = *(*int32)(unsafe.Add(a, uint32(H)+4))
	in = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if y != in {
		g = cQ
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(I)))
	ip = *(*int32)(unsafe.Add(a, uint32(H)))
	if (io^ip)&8 != 0 {
		g = cQ
		goto b
	}
	if y == 0 {
		g = 1
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ir = base.B2i32(uint32(y) < 3)
	if uint32(y) < 3 {
		goto bi
	}
	aR = iq
bj:
	if aR != 0 {
		goto bk
	}
	cR = 4
bl:
	is = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(y) < 3 {
		goto bm
	}
	aS = is
bn:
	if aS != 0 {
		goto bo
	}
	cS = 4
bp:
	aT = cS
	aU = cR
	aV = y - 1
bq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aU)))
	cV = base.B2i32(cT == cU)
	if cT != cU {
		g = cV
		goto b
	}
	cW = 4
	if aV != 0 {
		aT = aT + cW
		aU = aU + cW
		aV = aV - 1
		goto bq
	}
	g = cV
	goto b
bi:
	aR = I + 8
	goto bj
bk:
	cR = aR
	goto bl
bm:
	aS = H + 8
	goto bn
bo:
	cS = aS
	goto bp
aQ:
	hr = base.F64_reinterpret_i64(l)
	goto aR
aS:
	hs = hq
	goto aT
al:
	if cY == 3 {
		goto p
	}
	aY = aX & -4
	ix = 0
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	if iy&1 == ix {
		V = aY
		goto q
	}
	iz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	V = iz & -8
	goto q
am:
	iB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)))))
	U = iB & -8
	goto an
ao:
	iD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	cZ = iD & -8
	goto ap
aq:
	iH = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	c1 = iH + 33
	goto ar
br:
	aq = d + 72
	gs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t&-519691042816 == -532575944704 {
		goto bs
	}
	if ar == gs {
		goto bt
	}
	gG = ar
bu:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uL = 3
	*(*uint8)(unsafe.Add(a, uint32(gG+uK))) = uint8(uL)
	uM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gH = uM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH
	b7 = gH
bv:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uP == b7 {
		goto bw
	}
	gI = b7
bx:
	uS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uT = 0
	*(*uint8)(unsafe.Add(a, uint32(gI+uS))) = uint8(uT)
	uU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uU + 1
by:
	N = 1
	uW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uW + N
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	au = d + 72
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	uY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gJ == uY {
		goto bz
	}
	gK = gJ
bA:
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u2 = 156
	*(*uint8)(unsafe.Add(a, uint32(gK+u1))) = uint8(u2)
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gL = u3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gL
	b8 = gL
bB:
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u6 == b8 {
		goto bC
	}
	gM = b8
bD:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(gM+u9))) = uint8(gN)
	va = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gO = va + gN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gO
	b9 = gO
bE:
	vd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vd + 1
	ve = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ve == b9 {
		goto bF
	}
	gP = b9
bG:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gP+vh))) = uint8(uX)
	vi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gQ = vi + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gQ
	ca = gQ
bH:
	vl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if vl == ca {
		goto bI
	}
	gR = ca
bJ:
	vo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gR+vo))) = uint8(N)
	vp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vp + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, N)
	a = m.M
	c = m.StepsLeft
bK:
	h = N
	i = 8396738
	goto a
as:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	t = *(*int64)(unsafe.Add(a, uint32(iQ)))
	g4 = t & -4294967296
	if g4 != -485331304448 {
		goto bL
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+320))
	g5 = *(*int64)(unsafe.Add(a, uint32(jp)))
	if g5&-4294967296 != -485331304448 {
		z = g5
		goto C
	}
	Y = d + 72
	di = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if di == jq {
		goto bM
	}
	dj = di
bN:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ju = 8
	*(*uint8)(unsafe.Add(a, uint32(dj+jt))) = uint8(ju)
	jv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dk = jv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dk
	a3 = dk
bO:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jy == a3 {
		goto bP
	}
	dl = a3
bQ:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(dl+jB))) = uint8(jC)
	jD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jD + 1
bR:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jF + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dm == jG {
		goto bS
	}
	dn = dm
bT:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jK = 8
	*(*uint8)(unsafe.Add(a, uint32(dn+jJ))) = uint8(jK)
	jL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	do = jL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do
	a4 = do
bU:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jO == a4 {
		goto bV
	}
	dp = a4
bW:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(dp+jR))) = uint8(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jT + 1
bX:
	Z = 1
	jV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jV + Z
	m.StepsLeft = c - 1
	Fn4706(m, b, Z)
	a = m.M
	c = m.StepsLeft
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, jW, 0, Z, 149)
	a = m.M
	c = m.StepsLeft
	h = Z
	i = 8479613
	goto a
C:
	g6 = -17179869184
	cb = z & g6
	g7 = t & g6
	if g7 != -532575944704 {
		goto bY
	}
	if cb != -532575944704 {
		goto br
	}
bZ:
	if base.B2i32(uint64(z) < 18446743536838639616)&base.B2i32(uint64(t) <= 18446743536838639615)|(base.B2i32(uint64(z) < 18446743523953737728)&base.B2i32(uint64(t) <= 18446743523953737727)|(base.B2i32(uint32((c8-29)&255) < 254)|base.B2i32(uint64(z^t) < 4294967296))) == 0 {
		goto b0
	}
	g8 = -532575944704
	if base.B2i32(g7 != g8)|base.B2i32(cb != g8) == 0 {
		goto b1
	}
	bm = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	g9 = *(*int64)(unsafe.Add(a, uint32(mZ)))
	ha = -4294967296
	av = g9 & ha
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cc = *(*int64)(unsafe.Add(a, uint32(m0)))
	P = cc & ha
	if (base.B2i32(av == -515396075520)|base.B2i32(av == -489626271744)|(base.B2i32(av == -493921239040)|base.B2i32(uint64(g9) < 18446743536838639616)))&base.B2i32(P == -485331304448) == bm {
		goto b2
	}
b3:
	eh = d + 72
	ei = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ei == m1 {
		goto b4
	}
	ej = ei
b5:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m5 = 8
	*(*uint8)(unsafe.Add(a, uint32(ej+m4))) = uint8(m5)
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ek = m6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ek
	bn = ek
b6:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if m9 == bn {
		goto b7
	}
	el = bn
b8:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nd = 0
	*(*uint8)(unsafe.Add(a, uint32(el+nc))) = uint8(nd)
	ne = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ne + 1
b9:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+68))
	em = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ng + em
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	nh = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vN = *(*int64)(unsafe.Add(a, uint32(nh)))
	m.StepsLeft = c - 1
	Fn4885(m, b, vN, em)
	a = m.M
	c = m.StepsLeft
ca:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11172(m, b, base.B2i32(et == 26)|base.B2i32(et == 28), 1, 63)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8479506
	bp = 1
D:
	if bp != 0 {
		O = 1
		goto g
	}
	goto at
E:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vL = *(*int64)(unsafe.Add(a, uint32(jX)))
	z = vL
	goto C
bL:
	if g4 != -498216206336 {
		goto E
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vK = int64(*(*uint32)(unsafe.Add(a, uint32(iR)+4)))
	if vK<<32 != -498216206336 {
		goto E
	}
	W = d + 72
	da = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if da == iS {
		goto cb
	}
	db = da
cc:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iW = 0
	*(*uint8)(unsafe.Add(a, uint32(db+iV))) = uint8(iW)
	iX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dc = iX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dc
	a1 = dc
cd:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i0 == a1 {
		goto ce
	}
	dd = a1
cf:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i4 = 0
	*(*uint8)(unsafe.Add(a, uint32(dd+i3))) = uint8(i4)
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i5 + 1
cg:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i7 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if de == i8 {
		goto ch
	}
	df = de
ci:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(df+jb))) = uint8(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = jd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg
	a2 = dg
cj:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jg == a2 {
		goto ck
	}
	dh = a2
cl:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jk = 0
	*(*uint8)(unsafe.Add(a, uint32(dh+jj))) = uint8(jk)
	jl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jl + 1
cm:
	X = 1
	jn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jn + X
	m.StepsLeft = c - 1
	Fn4706(m, b, X)
	a = m.M
	c = m.StepsLeft
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, jo, 0, X, 148)
	a = m.M
	c = m.StepsLeft
	h = X
	i = 8429836
	goto a
cn:
	iY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(iY)
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = iZ
	goto cd
cb:
	m.StepsLeft = c - 1
	iT = Fn11088(m, W, 1, 64)
	a = m.M
	c = m.StepsLeft
	if iT == 0 {
		goto cn
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	db = iU
	goto cc
co:
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(i6)
	goto cg
ce:
	m.StepsLeft = c - 1
	i1 = Fn11088(m, W, 1, 64)
	a = m.M
	c = m.StepsLeft
	if i1 == 0 {
		goto co
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dd = i2
	goto cf
cp:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a2 = jf
	goto cj
ch:
	m.StepsLeft = c - 1
	i9 = Fn11088(m, W, 1, 64)
	a = m.M
	c = m.StepsLeft
	if i9 == 0 {
		goto cp
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+20))
	df = ja
	goto ci
cq:
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jm)
	goto cm
ck:
	m.StepsLeft = c - 1
	jh = Fn11088(m, W, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jh == 0 {
		goto cq
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dh = ji
	goto cl
cr:
	jw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jw)
	jx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = jx
	goto bO
bM:
	m.StepsLeft = c - 1
	jr = Fn11088(m, Y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jr == 0 {
		goto cr
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dj = js
	goto bN
cs:
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jE)
	goto bR
bP:
	m.StepsLeft = c - 1
	jz = Fn11088(m, Y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jz == 0 {
		goto cs
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dl = jA
	goto bQ
ct:
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jM)
	jN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = jN
	goto bU
bS:
	m.StepsLeft = c - 1
	jH = Fn11088(m, Y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jH == 0 {
		goto ct
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dn = jI
	goto bT
cu:
	jU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jU)
	goto bX
bV:
	m.StepsLeft = c - 1
	jP = Fn11088(m, Y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jP == 0 {
		goto cu
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dp = jQ
	goto bW
bY:
	if cb != -532575944704 {
		goto bZ
	}
	aa = d + 72
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z&-519691042816 == -532575944704 {
		goto cv
	}
	if ab == dq {
		goto cw
	}
	dD = ab
cx:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kK = 3
	*(*uint8)(unsafe.Add(a, uint32(dD+kJ))) = uint8(kK)
	kL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dE = kL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE
	bb = dE
cy:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kO == bb {
		goto cz
	}
	dF = bb
cA:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(dF+kR))) = uint8(kS)
	kT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kT + 1
cB:
	ad = 1
	kV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kV + ad
	m.StepsLeft = c - 1
	Fn4706(m, b, ad)
	a = m.M
	c = m.StepsLeft
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	dG = 0
	ae = d + 72
	dH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dH == kX {
		goto cC
	}
	dI = dH
cD:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k1 = 156
	*(*uint8)(unsafe.Add(a, uint32(dI+k0))) = uint8(k1)
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dJ = k2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ
	bc = dJ
cE:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k5 == bc {
		goto cF
	}
	dK = bc
cG:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(dK+k8))) = uint8(dL)
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = k9 + dL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dM
	bd = dM
cH:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lc + 1
	ld = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ld == bd {
		goto cI
	}
	dN = bd
cJ:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(dN+lg))) = uint8(kW)
	lh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dO = lh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO
	be = dO
cK:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lk == be {
		goto cL
	}
	dP = be
cM:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(dP+ln))) = uint8(ad)
	lo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lo + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, dG)
	a = m.M
	c = m.StepsLeft
cN:
	h = ad
	i = 8529450
	goto a
cv:
	if ab == dq {
		goto cO
	}
	dr = ab
cP:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j1 = 2
	*(*uint8)(unsafe.Add(a, uint32(dr+j0))) = uint8(j1)
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ds = j2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	a5 = ds
cQ:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j5 == a5 {
		goto cR
	}
	dt = a5
cS:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(dt+j8))) = uint8(j9)
	ka = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ka + 1
cT:
	a6 = 1
	kc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kc + a6
	m.StepsLeft = c - 1
	Fn4706(m, b, a6)
	a = m.M
	c = m.StepsLeft
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	a7 = 0
	ac = d + 72
	du = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if du == ke {
		goto cU
	}
	dv = du
cV:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ki = 156
	*(*uint8)(unsafe.Add(a, uint32(dv+kh))) = uint8(ki)
	kj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dw = kj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw
	a8 = dw
cW:
	km = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if km == a8 {
		goto cX
	}
	dx = a8
cY:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(dx+kp))) = uint8(dy)
	kq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dz = kq + dy
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	a9 = dz
cZ:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kt + 1
	ku = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ku == a9 {
		goto c0
	}
	dA = a9
c1:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(dA+kx))) = uint8(kd)
	ky = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dB = ky + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dB
	ba = dB
c2:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kB == ba {
		goto c3
	}
	dC = ba
c4:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(dC+kE))) = uint8(a7)
	kF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kF + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, a7)
	a = m.M
	c = m.StepsLeft
c5:
	h = a6
	i = 8480050
	goto a
c6:
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(j3)
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = j4
	goto cQ
cO:
	m.StepsLeft = c - 1
	jY = Fn11088(m, aa, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jY == 0 {
		goto c6
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dr = jZ
	goto cP
c7:
	kb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kb)
	goto cT
cR:
	m.StepsLeft = c - 1
	j6 = Fn11088(m, aa, 1, 64)
	a = m.M
	c = m.StepsLeft
	if j6 == 0 {
		goto c7
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dt = j7
	goto cS
c8:
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kk)
	kl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = kl
	goto cW
cU:
	m.StepsLeft = c - 1
	kf = Fn1773(m, ac, 1)
	a = m.M
	c = m.StepsLeft
	if kf == 0 {
		goto c8
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dv = kg
	goto cV
c9:
	kr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = ks
	goto cZ
cX:
	m.StepsLeft = c - 1
	kn = Fn1773(m, ac, 1)
	a = m.M
	c = m.StepsLeft
	if kn == 0 {
		goto c9
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dx = ko
	goto cY
da:
	kz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kz)
	kA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = kA
	goto c2
c0:
	m.StepsLeft = c - 1
	kv = Fn1773(m, ac, 1)
	a = m.M
	c = m.StepsLeft
	if kv == 0 {
		goto da
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dA = kw
	goto c1
db:
	kG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kG)
	m.StepsLeft = c - 1
	Fn4706(m, b, a7)
	a = m.M
	c = m.StepsLeft
	goto c5
c3:
	m.StepsLeft = c - 1
	kC = Fn1773(m, ac, 1)
	a = m.M
	c = m.StepsLeft
	if kC == 0 {
		goto db
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dC = kD
	goto c4
dc:
	kM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kM)
	kN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = kN
	goto cy
cw:
	m.StepsLeft = c - 1
	kH = Fn11088(m, aa, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kH == 0 {
		goto dc
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dD = kI
	goto cx
dd:
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kU)
	goto cB
cz:
	m.StepsLeft = c - 1
	kP = Fn11088(m, aa, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kP == 0 {
		goto dd
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dF = kQ
	goto cA
de:
	k3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(k3)
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = k4
	goto cE
cC:
	m.StepsLeft = c - 1
	kY = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if kY == 0 {
		goto de
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dI = kZ
	goto cD
df:
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(la)
	lb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = lb
	goto cH
cF:
	m.StepsLeft = c - 1
	k6 = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if k6 == 0 {
		goto df
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = k7
	goto cG
dg:
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(li)
	lj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = lj
	goto cK
cI:
	m.StepsLeft = c - 1
	le = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if le == 0 {
		goto dg
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dN = lf
	goto cJ
dh:
	lp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lp)
	m.StepsLeft = c - 1
	Fn4706(m, b, dG)
	a = m.M
	c = m.StepsLeft
	goto cN
cL:
	m.StepsLeft = c - 1
	ll = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if ll == 0 {
		goto dh
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dP = lm
	goto cM
b0:
	dQ = 0
	m.StepsLeft = c - 1
	lq = Fn11177(m, b, dQ, dQ, 106)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	lr = Fn11177(m, b, 1, 0, 106)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11180(m, b, lq, lr, 0, 76)
	a = m.M
	c = m.StepsLeft
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11172(m, b, base.B2i32(ls == 28), 1, 63)
	a = m.M
	c = m.StepsLeft
	h = 1
	i = 8445608
	goto a
b1:
	if uint32(c9&255) <= 1 {
		goto di
	}
	s = d + 72
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t&-519691042816 == -532575944704 {
		goto dj
	}
	if ag == d1 {
		goto dk
	}
	d5 = ag
dl:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mi = 3
	*(*uint8)(unsafe.Add(a, uint32(d5+mh))) = uint8(mi)
	mj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d6 = mj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d6
	bi = d6
dm:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mm == bi {
		goto dn
	}
	d7 = bi
do:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mq = 0
	*(*uint8)(unsafe.Add(a, uint32(d7+mp))) = uint8(mq)
	mr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mr + 1
j:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mt + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vM = int64(*(*uint32)(unsafe.Add(a, uint32(mu)+4)))
	if vM<<32 == -532575944704 {
		goto dp
	}
	if ah == d8 {
		goto dq
	}
	ec = ah
dr:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mM = 3
	*(*uint8)(unsafe.Add(a, uint32(ec+mL))) = uint8(mM)
	mN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ed = mN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	bk = ed
ds:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mQ == bk {
		goto dt
	}
	ee = bk
du:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mU = 0
	*(*uint8)(unsafe.Add(a, uint32(ee+mT))) = uint8(mU)
	mV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mV + 1
k:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mX + 1
	ef = 27
	eg = 8395659
dv:
	bl = 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bl)
	a = m.M
	c = m.StepsLeft
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11172(m, b, base.B2i32(mY == ef), bl, 63)
	a = m.M
	c = m.StepsLeft
	h = bl
	i = eg
	goto a
di:
	af = d + 72
	dR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR == lt {
		goto dw
	}
	dS = dR
dx:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(dS+lw))) = uint8(dT)
	lx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dU = lx + dT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dU
	bf = dU
dy:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lA == bf {
		goto dz
	}
	dV = bf
dA:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lE = 0
	*(*uint8)(unsafe.Add(a, uint32(dV+lD))) = uint8(lE)
	lF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lF + 1
dB:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lH + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dW == lI {
		goto dC
	}
	dX = dW
dD:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(dX+lL))) = uint8(dY)
	lM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dZ = lM + dY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dZ
	bg = dZ
dE:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lP == bg {
		goto dF
	}
	d0 = bg
dG:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lT = 0
	*(*uint8)(unsafe.Add(a, uint32(d0+lS))) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lU + 1
dH:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lW + 1
	ef = 25
	eg = 8529637
	goto dv
dI:
	ly = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ly)
	lz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = lz
	goto dy
dw:
	m.StepsLeft = c - 1
	lu = Fn11088(m, af, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lu == 0 {
		goto dI
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dS = lv
	goto dx
dJ:
	lG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lG)
	goto dB
dz:
	m.StepsLeft = c - 1
	lB = Fn11088(m, af, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lB == 0 {
		goto dJ
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dV = lC
	goto dA
dK:
	lN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lN)
	lO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = lO
	goto dE
dC:
	m.StepsLeft = c - 1
	lJ = Fn11088(m, af, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lJ == 0 {
		goto dK
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dX = lK
	goto dD
dL:
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lV)
	goto dH
dF:
	m.StepsLeft = c - 1
	lQ = Fn11088(m, af, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lQ == 0 {
		goto dL
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d0 = lR
	goto dG
dj:
	if ag == d1 {
		goto dM
	}
	d2 = ag
dN:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l4 = 2
	*(*uint8)(unsafe.Add(a, uint32(d2+lZ))) = uint8(l4)
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d3 = l5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d3
	bh = d3
dO:
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l8 == bh {
		goto dP
	}
	d4 = bh
dQ:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mc = 0
	*(*uint8)(unsafe.Add(a, uint32(d4+mb))) = uint8(mc)
	md = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = md + 1
	goto j
dR:
	l6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(l6)
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = l7
	goto dO
dM:
	m.StepsLeft = c - 1
	lX = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lX == 0 {
		goto dR
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d2 = lY
	goto dN
dS:
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(me)
	goto j
dP:
	m.StepsLeft = c - 1
	l9 = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if l9 == 0 {
		goto dS
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = ma
	goto dQ
dT:
	mk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mk)
	ml = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = ml
	goto dm
dk:
	m.StepsLeft = c - 1
	mf = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mf == 0 {
		goto dT
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d5 = mg
	goto dl
dU:
	ms = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ms)
	goto j
dn:
	m.StepsLeft = c - 1
	mn = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mn == 0 {
		goto dU
	}
	mo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d7 = mo
	goto do
dp:
	if ah == d8 {
		goto dV
	}
	d9 = ah
dW:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	my = 2
	*(*uint8)(unsafe.Add(a, uint32(d9+mx))) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ea = mz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ea
	bj = ea
dX:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mC == bj {
		goto dY
	}
	eb = bj
dZ:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mG = 0
	*(*uint8)(unsafe.Add(a, uint32(eb+mF))) = uint8(mG)
	mH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mH + 1
	goto k
d0:
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mA)
	mB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bj = mB
	goto dX
dV:
	m.StepsLeft = c - 1
	mv = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mv == 0 {
		goto d0
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d9 = mw
	goto dW
d1:
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mI)
	goto k
dY:
	m.StepsLeft = c - 1
	mD = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mD == 0 {
		goto d1
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eb = mE
	goto dZ
d2:
	mO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mO)
	mP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = mP
	goto ds
dq:
	m.StepsLeft = c - 1
	mJ = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mJ == 0 {
		goto d2
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ec = mK
	goto dr
d3:
	mW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mW)
	goto k
dt:
	m.StepsLeft = c - 1
	mR = Fn11088(m, s, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mR == 0 {
		goto d3
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ee = mS
	goto du
F:
	m.StepsLeft = c - 1
	Fn4885(m, b, cc, 0)
	a = m.M
	c = m.StepsLeft
	en = d + 72
	eo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eo == ni {
		goto d4
	}
	ep = eo
d5:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nm = 8
	*(*uint8)(unsafe.Add(a, uint32(ep+nl))) = uint8(nm)
	nn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eq = nn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	bo = eq
d6:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nq == bo {
		goto d7
	}
	er = bo
d8:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nu = 0
	*(*uint8)(unsafe.Add(a, uint32(er+nt))) = uint8(nu)
	nv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nv + 1
d9:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	es = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nx + es
	m.StepsLeft = c - 1
	Fn4706(m, b, es)
	a = m.M
	c = m.StepsLeft
	goto ca
b2:
	if av != -485331304448 {
		bp = bm
		goto D
	}
	if base.B2i32(P == -515396075520)|base.B2i32(P == -489626271744) != 0 {
		goto F
	}
	if base.B2i32(P != -493921239040)&base.B2i32(18446743536838639616 <= uint64(cc)) != 0 {
		bp = bm
		goto D
	}
	if P != -485331304448 {
		goto F
	}
	goto b3
ea:
	m7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(m7)
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = m8
	goto b6
b4:
	m.StepsLeft = c - 1
	m2 = Fn11088(m, eh, 1, 64)
	a = m.M
	c = m.StepsLeft
	if m2 == 0 {
		goto ea
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ej = m3
	goto b5
eb:
	nf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nf)
	goto b9
b7:
	m.StepsLeft = c - 1
	na = Fn11088(m, eh, 1, 64)
	a = m.M
	c = m.StepsLeft
	if na == 0 {
		goto eb
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	el = nb
	goto b8
ec:
	no = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(no)
	np = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = np
	goto d6
d4:
	m.StepsLeft = c - 1
	nj = Fn11088(m, en, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nj == 0 {
		goto ec
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ep = nk
	goto d5
ed:
	nw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nw)
	goto d9
d7:
	m.StepsLeft = c - 1
	nr = Fn11088(m, en, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nr == 0 {
		goto ed
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b)+20))
	er = ns
	goto d8
r:
	eO = base.B2i32(B != -515396075520) & base.B2i32(A&-17179869184 != -532575944704) & base.B2i32(18446743536838639615 < uint64(A))
	if eO != 0 {
		goto G
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+320))
	hd = *(*int64)(unsafe.Add(a, uint32(oI)))
	if base.B2i32(18446743536838639616 <= uint64(hd))&base.B2i32(21474836479 < uint64(hd+532575944704)) != 0 {
		goto G
	}
	m.StepsLeft = c - 1
	oJ = Fn4882(m, b, 0, A)
	a = m.M
	c = m.StepsLeft
	eP = 1
	oK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vQ = *(*int64)(unsafe.Add(a, uint32(oK)))
	m.StepsLeft = c - 1
	oL = Fn4882(m, b, eP, vQ)
	a = m.M
	c = m.StepsLeft
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, oM, oJ, oL, 151)
	a = m.M
	c = m.StepsLeft
	h = eP
	i = 8464142
	goto a
ee:
	m.StepsLeft = c - 1
	n7 = Fn4812(m, b, ai)
	a = m.M
	c = m.StepsLeft
	bs = n7
	goto s
au:
	if hb != -541165879296 {
		goto ee
	}
	eu = d + 72
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ev == nA {
		goto ef
	}
	ew = ev
eg:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nE = 11
	*(*uint8)(unsafe.Add(a, uint32(ew+nD))) = uint8(nE)
	nF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ex = nF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex
	bq = ex
eh:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nI == bq {
		goto ei
	}
	ey = bq
ej:
	nL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nM = 0
	*(*uint8)(unsafe.Add(a, uint32(ey+nL))) = uint8(nM)
	nN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nN + 1
ek:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nP + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	bs = ai
	goto s
el:
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nG)
	nH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = nH
	goto eh
ef:
	m.StepsLeft = c - 1
	nB = Fn1773(m, eu, 1)
	a = m.M
	c = m.StepsLeft
	if nB == 0 {
		goto el
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = nC
	goto eg
em:
	nO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nO)
	goto ek
ei:
	m.StepsLeft = c - 1
	nJ = Fn1773(m, eu, 1)
	a = m.M
	c = m.StepsLeft
	if nJ == 0 {
		goto em
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ey = nK
	goto ej
en:
	nW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nW)
	nX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = nX
	goto ax
av:
	m.StepsLeft = c - 1
	nR = Fn1773(m, ez, 1)
	a = m.M
	c = m.StepsLeft
	if nR == 0 {
		goto en
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eB = nS
	goto aw
eo:
	n4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n4)
	goto aA
ay:
	m.StepsLeft = c - 1
	nZ = Fn1773(m, ez, 1)
	a = m.M
	c = m.StepsLeft
	if nZ == 0 {
		goto eo
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eD = n0
	goto az
ep:
	m.StepsLeft = c - 1
	oG = Fn4812(m, b, K)
	a = m.M
	c = m.StepsLeft
	bv = oG
	goto t
aB:
	if hc != -541165879296 {
		goto ep
	}
	eE = d + 72
	eF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eF == n9 {
		goto eq
	}
	eG = eF
er:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	od = 11
	*(*uint8)(unsafe.Add(a, uint32(eG+oc))) = uint8(od)
	oe = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eH = oe + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eH
	bt = eH
es:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if oh == bt {
		goto et
	}
	eI = bt
eu:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ol = 0
	*(*uint8)(unsafe.Add(a, uint32(eI+ok))) = uint8(ol)
	om = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = om + 1
ev:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oo + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	bv = K
	goto t
ew:
	of = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(of)
	og = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = og
	goto es
eq:
	m.StepsLeft = c - 1
	oa = Fn1773(m, eE, 1)
	a = m.M
	c = m.StepsLeft
	if oa == 0 {
		goto ew
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eG = ob
	goto er
ex:
	on = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(on)
	goto ev
et:
	m.StepsLeft = c - 1
	oi = Fn1773(m, eE, 1)
	a = m.M
	c = m.StepsLeft
	if oi == 0 {
		goto ex
	}
	oj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eI = oj
	goto eu
ey:
	ov = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ov)
	ow = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bu = ow
	goto aE
aC:
	m.StepsLeft = c - 1
	oq = Fn1773(m, eJ, 1)
	a = m.M
	c = m.StepsLeft
	if oq == 0 {
		goto ey
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eL = or
	goto aD
ez:
	oD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oD)
	goto aH
aF:
	m.StepsLeft = c - 1
	oy = Fn1773(m, eJ, 1)
	a = m.M
	c = m.StepsLeft
	if oy == 0 {
		goto ez
	}
	oz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eN = oz
	goto aG
G:
	if B != -489626271744 {
		goto eA
	}
	pl = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aw = *(*int64)(unsafe.Add(a, uint32(pl)))
	if aw&-4294967296 == -489626271744 {
		goto eB
	}
	bA = d + 376
	if uint64(aw) < 18446743536838639616 {
		bC = bA
		goto H
	}
	if 21474836480 <= uint64(aw+532575944704) {
		he = aw
		bB = bA
		e6 = 1
		goto I
	}
	bC = bA
H:
	e7 = d + 72
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e8 == pU {
		goto eC
	}
	e9 = e8
eD:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pY = 7
	*(*uint8)(unsafe.Add(a, uint32(e9+pX))) = uint8(pY)
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fa = pZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fa
	bD = fa
eE:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p2 == bD {
		goto eF
	}
	fb = bD
eG:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p6 = 0
	*(*uint8)(unsafe.Add(a, uint32(fb+p5))) = uint8(p6)
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p7 + 1
eH:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p9 + 1
	bE = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, bE)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	qa = Fn11177(m, b, bE, bE, 67)
	a = m.M
	c = m.StepsLeft
	fc = bC
	fd = qa
eI:
	qc = *(*int32)(unsafe.Add(a, uint32(fc)))
	hf = *(*int64)(unsafe.Add(a, uint32(qc)))
	if hf&-4294967296 == -489626271744 {
		goto eJ
	}
	m.StepsLeft = c - 1
	qu = Fn4882(m, b, 1, hf)
	a = m.M
	c = m.StepsLeft
	fj = qu
eK:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, qv, fd, fj, 151)
	a = m.M
	c = m.StepsLeft
	h = 1
	i = 8464061
	goto a
eL:
	bH = 1
	fk = 0
	qw = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vT = int64(*(*uint32)(unsafe.Add(a, uint32(qw)+4)))
	C = vT << 32
	qx = *(*int32)(unsafe.Add(a, uint32(b)+316))
	hg = *(*int64)(unsafe.Add(a, uint32(qx)))
	ax = hg & -4294967296
	if ax == -493921239040 {
		goto eM
	}
	if C == -493921239040 {
		goto J
	}
	bS = 0
K:
	if bS != 0 {
		O = bH
		goto g
	}
	se = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ce = *(*int64)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ay = *(*int64)(unsafe.Add(a, uint32(sf)))
	cf = ay & -4294967296
	if (base.B2i32(uint64(ce) < 18446743536838639616)|base.B2i32(uint64(ce+532575944704) < 21474836480))&base.B2i32(cf == -493921239040) == 0 {
		goto eN
	}
eO:
	fU = d + 72
	fV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fV == sg {
		goto eP
	}
	fW = fV
eQ:
	sj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sk = 9
	*(*uint8)(unsafe.Add(a, uint32(fW+sj))) = uint8(sk)
	sl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fX = sl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fX
	bT = fX
eR:
	so = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if so == bT {
		goto eS
	}
	fY = bT
eT:
	sr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ss = 0
	*(*uint8)(unsafe.Add(a, uint32(fY+sr))) = uint8(ss)
	st = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = st + 1
eU:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sv + fZ
	f0 = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, f0)
	a = m.M
	c = m.StepsLeft
	sw = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vV = *(*int64)(unsafe.Add(a, uint32(sw)))
	m.StepsLeft = c - 1
	sx = Fn4882(m, b, fZ, vV)
	a = m.M
	c = m.StepsLeft
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, sy, f0, sx, 154)
	a = m.M
	c = m.StepsLeft
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8463977
	f8 = 1
eW:
	if f8 != 0 {
		O = bH
		goto g
	}
	sS = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vW = int64(*(*uint32)(unsafe.Add(a, uint32(sS)+4)))
	hj = 32
	hk = vW << (uint(hj) % 64)
	sT = *(*int32)(unsafe.Add(a, uint32(b)+316))
	vX = int64(*(*uint32)(unsafe.Add(a, uint32(sT)+4)))
	hl = vX << (uint(hj) % 64)
	if hl == -493921239040 {
		goto eX
	}
	if base.B2i32(hl != -489626271744)|base.B2i32(hk != -493921239040) != 0 {
		b2 = 0
		goto L
	}
	ap = d + 72
	gc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gc == s0 {
		goto eY
	}
	gd = gc
eZ:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s4 = 7
	*(*uint8)(unsafe.Add(a, uint32(gd+s3))) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ge = s5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ge
	bZ = ge
e0:
	tz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if tz == bZ {
		goto e1
	}
	gk = bZ
e2:
	tC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tD = 0
	*(*uint8)(unsafe.Add(a, uint32(gk+tC))) = uint8(tD)
	tE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tE + 1
e3:
	tG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tG + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gl == tH {
		goto e4
	}
	gm = gl
e5:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tL = 9
	*(*uint8)(unsafe.Add(a, uint32(gm+tK))) = uint8(tL)
	tM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gn = tM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gn
	b0 = gn
e6:
	tP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if tP == b0 {
		goto e7
	}
	gp = b0
e8:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tT = 0
	*(*uint8)(unsafe.Add(a, uint32(gp+tS))) = uint8(tT)
	tU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tU + 1
e9:
	tW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tW + b1
	m.StepsLeft = c - 1
	Fn4706(m, b, b1)
	a = m.M
	c = m.StepsLeft
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	gq = tX - 25
	gr = gq & 255
	if base.B2i32(10 <= uint32(gr))|base.B2i32(int32(base.Ui32(int32(975))>>(uint(gr)%32))&b1 == 0) != 0 {
		goto i
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(gq&255)+uint32(_consts[11]))))
	m.StepsLeft = c - 1
	Fn11181(m, b, tY, 1, 0, 155)
	a = m.M
	c = m.StepsLeft
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8493849
	b2 = 1
L:
	if b2 != 0 {
		O = bH
		goto g
	}
	h = 0
	i = 8531279
	goto a
fb:
	m.StepsLeft = c - 1
	qb = Fn4882(m, b, 0, A)
	a = m.M
	c = m.StepsLeft
	fc = bB
	fd = qb
	goto eI
I:
	if base.B2i32(he&-4294967296 != -489626271744)|eO != 0 {
		goto eL
	}
	if e6 == 0 {
		goto fb
	}
	bC = bB
	goto H
M:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vS = *(*int64)(unsafe.Add(a, uint32(pT)))
	he = vS
	bB = d + 376
	e6 = 0
	goto I
eA:
	if B != -493921239040 {
		goto M
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vR = int64(*(*uint32)(unsafe.Add(a, uint32(oN)+4)))
	if vR<<32 != -493921239040 {
		goto M
	}
	aj = d + 72
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eQ == oO {
		goto fc
	}
	eR = eQ
fd:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oS = 9
	*(*uint8)(unsafe.Add(a, uint32(eR+oR))) = uint8(oS)
	oT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eS = oT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	bw = eS
fe:
	oW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if oW == bw {
		goto ff
	}
	eT = bw
fg:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o0 = 0
	*(*uint8)(unsafe.Add(a, uint32(eT+oZ))) = uint8(o0)
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o1 + 1
fh:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o3 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	eU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eU == o4 {
		goto fi
	}
	eV = eU
fj:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o8 = 9
	*(*uint8)(unsafe.Add(a, uint32(eV+o7))) = uint8(o8)
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eW = o9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	bx = eW
fk:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pc == bx {
		goto fl
	}
	eX = bx
fm:
	pf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(eX+pf))) = uint8(pg)
	ph = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ph + 1
fn:
	ak = 1
	pj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pj + ak
	m.StepsLeft = c - 1
	Fn4706(m, b, ak)
	a = m.M
	c = m.StepsLeft
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, pk, 0, ak, 152)
	a = m.M
	c = m.StepsLeft
	h = ak
	i = 8414935
	goto a
fo:
	oU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oU)
	oV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bw = oV
	goto fe
fc:
	m.StepsLeft = c - 1
	oP = Fn11088(m, aj, 1, 64)
	a = m.M
	c = m.StepsLeft
	if oP == 0 {
		goto fo
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eR = oQ
	goto fd
fp:
	o2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(o2)
	goto fh
ff:
	m.StepsLeft = c - 1
	oX = Fn11088(m, aj, 1, 64)
	a = m.M
	c = m.StepsLeft
	if oX == 0 {
		goto fp
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eT = oY
	goto fg
fq:
	pa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pa)
	pb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = pb
	goto fk
fi:
	m.StepsLeft = c - 1
	o5 = Fn11088(m, aj, 1, 64)
	a = m.M
	c = m.StepsLeft
	if o5 == 0 {
		goto fq
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eV = o6
	goto fj
fr:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pi)
	goto fn
fl:
	m.StepsLeft = c - 1
	pd = Fn11088(m, aj, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pd == 0 {
		goto fr
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eX = pe
	goto fm
eB:
	al = d + 72
	eY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eY == pm {
		goto fs
	}
	eZ = eY
ft:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pq = 7
	*(*uint8)(unsafe.Add(a, uint32(eZ+pp))) = uint8(pq)
	pr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e0 = pr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	by = e0
fu:
	pu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pu == by {
		goto fv
	}
	e1 = by
fw:
	px = *(*int32)(unsafe.Add(a, uint32(b)+16))
	py = 0
	*(*uint8)(unsafe.Add(a, uint32(e1+px))) = uint8(py)
	pz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pz + 1
fx:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pB + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e2 == pC {
		goto fy
	}
	e3 = e2
fz:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pG = 7
	*(*uint8)(unsafe.Add(a, uint32(e3+pF))) = uint8(pG)
	pH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e4 = pH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e4
	bz = e4
fA:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pK == bz {
		goto fB
	}
	e5 = bz
fC:
	pN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pO = 0
	*(*uint8)(unsafe.Add(a, uint32(e5+pN))) = uint8(pO)
	pP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pP + 1
fD:
	am = 1
	pR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pR + am
	m.StepsLeft = c - 1
	Fn4706(m, b, am)
	a = m.M
	c = m.StepsLeft
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, pS, 0, am, 147)
	a = m.M
	c = m.StepsLeft
	h = am
	i = 8494602
	goto a
fE:
	ps = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ps)
	pt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = pt
	goto fu
fs:
	m.StepsLeft = c - 1
	pn = Fn11088(m, al, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pn == 0 {
		goto fE
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eZ = po
	goto ft
fF:
	pA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pA)
	goto fx
fv:
	m.StepsLeft = c - 1
	pv = Fn11088(m, al, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pv == 0 {
		goto fF
	}
	pw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = pw
	goto fw
fG:
	pI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pI)
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = pJ
	goto fA
fy:
	m.StepsLeft = c - 1
	pD = Fn11088(m, al, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pD == 0 {
		goto fG
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e3 = pE
	goto fz
fH:
	pQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pQ)
	goto fD
fB:
	m.StepsLeft = c - 1
	pL = Fn11088(m, al, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pL == 0 {
		goto fH
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e5 = pM
	goto fC
fI:
	p0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(p0)
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bD = p1
	goto eE
eC:
	m.StepsLeft = c - 1
	pV = Fn11088(m, e7, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pV == 0 {
		goto fI
	}
	pW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e9 = pW
	goto eD
fJ:
	p8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(p8)
	goto eH
eF:
	m.StepsLeft = c - 1
	p3 = Fn11088(m, e7, 1, 64)
	a = m.M
	c = m.StepsLeft
	if p3 == 0 {
		goto fJ
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fb = p4
	goto eG
eJ:
	fe = d + 72
	ff = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ff == qd {
		goto fK
	}
	fg = ff
fL:
	qg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qh = 7
	*(*uint8)(unsafe.Add(a, uint32(fg+qg))) = uint8(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fh = qi + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh
	bF = fh
fM:
	ql = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ql == bF {
		goto fN
	}
	fi = bF
fO:
	qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qp = 0
	*(*uint8)(unsafe.Add(a, uint32(fi+qo))) = uint8(qp)
	qq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qq + 1
fP:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qs + bG
	m.StepsLeft = c - 1
	Fn4706(m, b, bG)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	qt = Fn11177(m, b, bG, 0, 67)
	a = m.M
	c = m.StepsLeft
	fj = qt
	goto eK
fQ:
	qj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qj)
	qk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bF = qk
	goto fM
fK:
	m.StepsLeft = c - 1
	qe = Fn11088(m, fe, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qe == 0 {
		goto fQ
	}
	qf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fg = qf
	goto fL
fR:
	qr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qr)
	goto fP
fN:
	m.StepsLeft = c - 1
	qm = Fn11088(m, fe, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qm == 0 {
		goto fR
	}
	qn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fi = qn
	goto fO
l:
	bS = bR
	goto K
N:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8577269
	bR = 1
	goto l
m:
	fE = d + 72
	fF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ro = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fF == ro {
		goto fS
	}
	fG = fF
fT:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rs = 9
	*(*uint8)(unsafe.Add(a, uint32(fG+rr))) = uint8(rs)
	rt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fH = rt + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fH
	bN = fH
fU:
	rw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rw == bN {
		goto fV
	}
	fI = bN
fW:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rA = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+rz))) = uint8(rA)
	rB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rB + 1
fX:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rD + L
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	rE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	vU = *(*int64)(unsafe.Add(a, uint32(rE)))
	hi = vU & -4294967296
	if hi != -532575944704 {
		goto fY
	}
	fO = d + 72
	fP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fP == rV {
		goto fZ
	}
	fQ = fP
f0:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rZ = 2
	*(*uint8)(unsafe.Add(a, uint32(fQ+rY))) = uint8(rZ)
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fR = r0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fR
	bP = fR
f1:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r3 == bP {
		goto f2
	}
	fS = bP
f3:
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r7 = 0
	*(*uint8)(unsafe.Add(a, uint32(fS+r6))) = uint8(r7)
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r8 + 1
f4:
	sa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sa + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, L)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	sb = Fn4818(m, b)
	a = m.M
	c = m.StepsLeft
	bQ = sb
O:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, sd, 0, bQ, 153)
	a = m.M
	c = m.StepsLeft
	goto N
J:
	fl = 0
	if base.B2i32(ax == -541165879296)|base.B2i32(ax == -532575944704)|base.B2i32(ax == -515396075520) == fl {
		bS = fl
		goto K
	}
	fm = d + 72
	an = 0
	hh = hg & -4294967296
	if hh != -532575944704 {
		goto f5
	}
	fs = d + 72
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ft == qO {
		goto f6
	}
	fu = ft
f7:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qS = 2
	*(*uint8)(unsafe.Add(a, uint32(fu+qR))) = uint8(qS)
	qT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fv = qT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	bJ = fv
f8:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qW == bJ {
		goto f9
	}
	fw = bJ
ga:
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fw+qZ))) = uint8(q0)
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q1 + 1
gb:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q3 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, an)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	q4 = Fn4818(m, b)
	a = m.M
	c = m.StepsLeft
	bK = q4
P:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fx == q6 {
		goto gc
	}
	fy = fx
gd:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ra = 9
	*(*uint8)(unsafe.Add(a, uint32(fy+q9))) = uint8(ra)
	rb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fz = rb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fz
	bL = fz
ge:
	re = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if re == bL {
		goto gf
	}
	fA = bL
gg:
	rh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ri = 0
	*(*uint8)(unsafe.Add(a, uint32(fA+rh))) = uint8(ri)
	rj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rj + 1
gh:
	rl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rl + bM
	m.StepsLeft = c - 1
	Fn4706(m, b, bM)
	a = m.M
	c = m.StepsLeft
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	fB = rm - 25
	fC = fB & 255
	fD = 0
	if base.B2i32(10 <= uint32(fC))|base.B2i32(int32(base.Ui32(int32(975))>>(uint(fC)%32))&bM == fD) == fD {
		goto gi
	}
	goto i
eM:
	if C <= -515396075521 {
		goto gj
	}
	if C == -515396075520 {
		goto m
	}
	if C != -493921239040 {
		bR = fk
		goto l
	}
	goto J
gj:
	if C == -541165879296 {
		goto m
	}
	if C != -532575944704 {
		bR = fk
		goto l
	}
	goto m
gk:
	m.StepsLeft = c - 1
	q5 = Fn4812(m, b, an)
	a = m.M
	c = m.StepsLeft
	bK = q5
	goto P
f5:
	if hh != -541165879296 {
		goto gk
	}
	fn = d + 72
	fo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fo == qy {
		goto gl
	}
	fp = fo
gm:
	qB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qC = 11
	*(*uint8)(unsafe.Add(a, uint32(fp+qB))) = uint8(qC)
	qD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fq = qD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fq
	bI = fq
gn:
	qG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qG == bI {
		goto gp
	}
	fr = bI
gq:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qK = 0
	*(*uint8)(unsafe.Add(a, uint32(fr+qJ))) = uint8(qK)
	qL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qL + 1
gr:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qN + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, an)
	a = m.M
	c = m.StepsLeft
	bK = an
	goto P
gs:
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qE)
	qF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = qF
	goto gn
gl:
	m.StepsLeft = c - 1
	qz = Fn1773(m, fn, 1)
	a = m.M
	c = m.StepsLeft
	if qz == 0 {
		goto gs
	}
	qA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fp = qA
	goto gm
gt:
	qM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qM)
	goto gr
gp:
	m.StepsLeft = c - 1
	qH = Fn1773(m, fn, 1)
	a = m.M
	c = m.StepsLeft
	if qH == 0 {
		goto gt
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fr = qI
	goto gq
gu:
	qU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qU)
	qV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bJ = qV
	goto f8
f6:
	m.StepsLeft = c - 1
	qP = Fn1773(m, fs, 1)
	a = m.M
	c = m.StepsLeft
	if qP == 0 {
		goto gu
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fu = qQ
	goto f7
gv:
	q2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(q2)
	goto gb
f9:
	m.StepsLeft = c - 1
	qX = Fn1773(m, fs, 1)
	a = m.M
	c = m.StepsLeft
	if qX == 0 {
		goto gv
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fw = qY
	goto ga
gw:
	rc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rc)
	rd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = rd
	goto ge
gc:
	m.StepsLeft = c - 1
	q7 = Fn11088(m, fm, 1, 64)
	a = m.M
	c = m.StepsLeft
	if q7 == 0 {
		goto gw
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fy = q8
	goto gd
gx:
	rk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rk)
	goto gh
gf:
	m.StepsLeft = c - 1
	rf = Fn11088(m, fm, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rf == 0 {
		goto gx
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fA = rg
	goto gg
gi:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(fB&255)+uint32(_consts[11]))))
	m.StepsLeft = c - 1
	Fn11181(m, b, rn, 1, bK, 153)
	a = m.M
	c = m.StepsLeft
	goto N
gy:
	ru = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ru)
	rv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = rv
	goto fU
fS:
	m.StepsLeft = c - 1
	rp = Fn11088(m, fE, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rp == 0 {
		goto gy
	}
	rq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fG = rq
	goto fT
gz:
	rC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rC)
	goto fX
fV:
	m.StepsLeft = c - 1
	rx = Fn11088(m, fE, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rx == 0 {
		goto gz
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fI = ry
	goto fW
gA:
	m.StepsLeft = c - 1
	sc = Fn4812(m, b, L)
	a = m.M
	c = m.StepsLeft
	bQ = sc
	goto O
fY:
	if hi != -541165879296 {
		goto gA
	}
	fJ = d + 72
	fK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fK == rF {
		goto gB
	}
	fL = fK
gC:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rJ = 11
	*(*uint8)(unsafe.Add(a, uint32(fL+rI))) = uint8(rJ)
	rK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fM = rK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM
	bO = fM
gD:
	rN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rN == bO {
		goto gE
	}
	fN = bO
gF:
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rR = 0
	*(*uint8)(unsafe.Add(a, uint32(fN+rQ))) = uint8(rR)
	rS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rS + 1
gG:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rU + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, L)
	a = m.M
	c = m.StepsLeft
	bQ = L
	goto O
gH:
	rL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rL)
	rM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = rM
	goto gD
gB:
	m.StepsLeft = c - 1
	rG = Fn1773(m, fJ, 1)
	a = m.M
	c = m.StepsLeft
	if rG == 0 {
		goto gH
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fL = rH
	goto gC
gI:
	rT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rT)
	goto gG
gE:
	m.StepsLeft = c - 1
	rO = Fn1773(m, fJ, 1)
	a = m.M
	c = m.StepsLeft
	if rO == 0 {
		goto gI
	}
	rP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fN = rP
	goto gF
gJ:
	r1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(r1)
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bP = r2
	goto f1
fZ:
	m.StepsLeft = c - 1
	rW = Fn1773(m, fO, 1)
	a = m.M
	c = m.StepsLeft
	if rW == 0 {
		goto gJ
	}
	rX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fQ = rX
	goto f0
gK:
	r9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(r9)
	goto f4
f2:
	m.StepsLeft = c - 1
	r4 = Fn1773(m, fO, 1)
	a = m.M
	c = m.StepsLeft
	if r4 == 0 {
		goto gK
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fS = r5
	goto f3
gL:
	f1 = d + 72
	m.StepsLeft = c - 1
	sz = Fn4882(m, b, 0, ay)
	a = m.M
	c = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f2 == sA {
		goto gM
	}
	f3 = f2
gN:
	sD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sE = 9
	*(*uint8)(unsafe.Add(a, uint32(f3+sD))) = uint8(sE)
	sF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f4 = sF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f4
	bU = f4
gO:
	sI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if sI == bU {
		goto gP
	}
	f5 = bU
gQ:
	sL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sM = 0
	*(*uint8)(unsafe.Add(a, uint32(f5+sL))) = uint8(sM)
	sN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sN + 1
gR:
	sP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sP + bV
	m.StepsLeft = c - 1
	Fn4706(m, b, bV)
	a = m.M
	c = m.StepsLeft
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	f6 = sQ - 25
	f7 = f6 & 255
	if base.B2i32(10 <= uint32(f7))|base.B2i32(int32(base.Ui32(int32(975))>>(uint(f7)%32))&bV == 0) != 0 {
		goto i
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(f6&255)+uint32(_consts[11]))))
	m.StepsLeft = c - 1
	Fn11181(m, b, sR, 1, sz, 154)
	a = m.M
	c = m.StepsLeft
	goto eV
eN:
	fT = 0
	if base.B2i32(base.B2i32(ay&-17179869184 == -532575944704)|base.B2i32(uint64(ay) < 18446743536838639616) == fT)&base.B2i32(cf != -515396075520)|base.B2i32(ce&-4294967296 != -493921239040) != 0 {
		f8 = fT
		goto eW
	}
	if cf != -493921239040 {
		goto gL
	}
	goto eO
gS:
	sm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sm)
	sn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bT = sn
	goto eR
eP:
	m.StepsLeft = c - 1
	sh = Fn11088(m, fU, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sh == 0 {
		goto gS
	}
	si = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fW = si
	goto eQ
gT:
	su = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(su)
	goto eU
eS:
	m.StepsLeft = c - 1
	sp = Fn11088(m, fU, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sp == 0 {
		goto gT
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fY = sq
	goto eT
gU:
	sG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sG)
	sH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = sH
	goto gO
gM:
	m.StepsLeft = c - 1
	sB = Fn11088(m, f1, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sB == 0 {
		goto gU
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f3 = sC
	goto gN
gV:
	sO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sO)
	goto gR
gP:
	m.StepsLeft = c - 1
	sJ = Fn11088(m, f1, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sJ == 0 {
		goto gV
	}
	sK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f5 = sK
	goto gQ
gW:
	tx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tx)
	ty = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bZ = ty
	goto e0
Q:
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s8 == bW {
		goto gX
	}
	gf = bW
gY:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tc = 0
	*(*uint8)(unsafe.Add(a, uint32(gf+tb))) = uint8(tc)
	td = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = td + 1
gZ:
	tf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tf + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	gg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gg == tg {
		goto g0
	}
	gh = gg
g1:
	tj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tk = 7
	*(*uint8)(unsafe.Add(a, uint32(gh+tj))) = uint8(tk)
	tl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gi = tl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gi
	bX = gi
g2:
	to = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if to == bX {
		goto g3
	}
	gj = bX
g4:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ts = 0
	*(*uint8)(unsafe.Add(a, uint32(gj+tr))) = uint8(ts)
	tt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tt + 1
g5:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tv + bY
	m.StepsLeft = c - 1
	Fn4706(m, b, bY)
	a = m.M
	c = m.StepsLeft
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	m.StepsLeft = c - 1
	Fn11181(m, b, tw, 0, bY, 155)
	a = m.M
	c = m.StepsLeft
	goto fa
g6:
	s6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s6)
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bW = s7
	goto Q
eX:
	if hk != -489626271744 {
		b2 = 0
		goto L
	}
	ao = d + 72
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f9 == sU {
		goto g7
	}
	ga = f9
g8:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sY = 9
	*(*uint8)(unsafe.Add(a, uint32(ga+sX))) = uint8(sY)
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gb = sZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	bW = gb
	goto Q
g7:
	m.StepsLeft = c - 1
	sV = Fn11088(m, ao, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sV == 0 {
		goto g6
	}
	sW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ga = sW
	goto g8
eY:
	m.StepsLeft = c - 1
	s1 = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if s1 == 0 {
		goto gW
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gd = s2
	goto eZ
g9:
	te = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(te)
	goto gZ
gX:
	m.StepsLeft = c - 1
	s9 = Fn11088(m, ao, 1, 64)
	a = m.M
	c = m.StepsLeft
	if s9 == 0 {
		goto g9
	}
	ta = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gf = ta
	goto gY
ha:
	tm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tm)
	tn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = tn
	goto g2
g0:
	m.StepsLeft = c - 1
	th = Fn11088(m, ao, 1, 64)
	a = m.M
	c = m.StepsLeft
	if th == 0 {
		goto ha
	}
	ti = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gh = ti
	goto g1
hb:
	tu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tu)
	goto g5
g3:
	m.StepsLeft = c - 1
	tp = Fn11088(m, ao, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tp == 0 {
		goto hb
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gj = tq
	goto g4
hc:
	tF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tF)
	goto e3
e1:
	m.StepsLeft = c - 1
	tA = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tA == 0 {
		goto hc
	}
	tB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gk = tB
	goto e2
hd:
	tN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tN)
	tO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b0 = tO
	goto e6
e4:
	m.StepsLeft = c - 1
	tI = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tI == 0 {
		goto hd
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gm = tJ
	goto e5
he:
	tV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tV)
	goto e9
e7:
	m.StepsLeft = c - 1
	tQ = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tQ == 0 {
		goto he
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gp = tR
	goto e8
bs:
	if ar == gs {
		goto hf
	}
	gt = ar
hg:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t2 = 2
	*(*uint8)(unsafe.Add(a, uint32(gt+t1))) = uint8(t2)
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gu = t3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gu
	b3 = gu
hh:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t6 == b3 {
		goto hi
	}
	gv = b3
hj:
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ua = 0
	*(*uint8)(unsafe.Add(a, uint32(gv+t9))) = uint8(ua)
	ub = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ub + 1
hk:
	as = 1
	ud = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ud + as
	gw = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, gw)
	a = m.M
	c = m.StepsLeft
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	at = d + 72
	gx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gx == uf {
		goto hl
	}
	gy = gx
hm:
	ui = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uj = 156
	*(*uint8)(unsafe.Add(a, uint32(gy+ui))) = uint8(uj)
	uk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gz = uk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gz
	b4 = gz
hn:
	un = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if un == b4 {
		goto ho
	}
	gA = b4
hp:
	uq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(gA+uq))) = uint8(gB)
	ur = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gC = ur + gB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gC
	b5 = gC
hq:
	uu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uu + 1
	uv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uv == b5 {
		goto hr
	}
	gD = b5
hs:
	uy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gD+uy))) = uint8(ue)
	uz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gE = uz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gE
	b6 = gE
ht:
	uC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uC == b6 {
		goto hu
	}
	gF = b6
hv:
	uF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gF+uF))) = uint8(gw)
	uG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uG + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, as)
	a = m.M
	c = m.StepsLeft
hw:
	h = as
	i = 8396722
	goto a
hx:
	t4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(t4)
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b3 = t5
	goto hh
hf:
	m.StepsLeft = c - 1
	tZ = Fn11088(m, aq, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tZ == 0 {
		goto hx
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gt = t0
	goto hg
hy:
	uc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uc)
	goto hk
hi:
	m.StepsLeft = c - 1
	t7 = Fn11088(m, aq, 1, 64)
	a = m.M
	c = m.StepsLeft
	if t7 == 0 {
		goto hy
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gv = t8
	goto hj
hz:
	ul = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ul)
	um = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b4 = um
	goto hn
hl:
	m.StepsLeft = c - 1
	ug = Fn1773(m, at, 1)
	a = m.M
	c = m.StepsLeft
	if ug == 0 {
		goto hz
	}
	uh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gy = uh
	goto hm
hA:
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(us)
	ut = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = ut
	goto hq
ho:
	m.StepsLeft = c - 1
	uo = Fn1773(m, at, 1)
	a = m.M
	c = m.StepsLeft
	if uo == 0 {
		goto hA
	}
	up = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gA = up
	goto hp
hB:
	uA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uA)
	uB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = uB
	goto ht
hr:
	m.StepsLeft = c - 1
	uw = Fn1773(m, at, 1)
	a = m.M
	c = m.StepsLeft
	if uw == 0 {
		goto hB
	}
	ux = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gD = ux
	goto hs
hC:
	uH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uH)
	m.StepsLeft = c - 1
	Fn4706(m, b, as)
	a = m.M
	c = m.StepsLeft
	goto hw
hu:
	m.StepsLeft = c - 1
	uD = Fn1773(m, at, 1)
	a = m.M
	c = m.StepsLeft
	if uD == 0 {
		goto hC
	}
	uE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gF = uE
	goto hv
hD:
	uN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uN)
	uO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b7 = uO
	goto bv
bt:
	m.StepsLeft = c - 1
	uI = Fn11088(m, aq, 1, 64)
	a = m.M
	c = m.StepsLeft
	if uI == 0 {
		goto hD
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gG = uJ
	goto bu
hE:
	uV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uV)
	goto by
bw:
	m.StepsLeft = c - 1
	uQ = Fn11088(m, aq, 1, 64)
	a = m.M
	c = m.StepsLeft
	if uQ == 0 {
		goto hE
	}
	uR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gI = uR
	goto bx
hF:
	u4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(u4)
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b8 = u5
	goto bB
bz:
	m.StepsLeft = c - 1
	uZ = Fn1773(m, au, 1)
	a = m.M
	c = m.StepsLeft
	if uZ == 0 {
		goto hF
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gK = u0
	goto bA
hG:
	vb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vb)
	vc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b9 = vc
	goto bE
bC:
	m.StepsLeft = c - 1
	u7 = Fn1773(m, au, 1)
	a = m.M
	c = m.StepsLeft
	if u7 == 0 {
		goto hG
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gM = u8
	goto bD
hH:
	vj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vj)
	vk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = vk
	goto bH
bF:
	m.StepsLeft = c - 1
	vf = Fn1773(m, au, 1)
	a = m.M
	c = m.StepsLeft
	if vf == 0 {
		goto hH
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gP = vg
	goto bG
hI:
	vq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vq)
	m.StepsLeft = c - 1
	Fn4706(m, b, N)
	a = m.M
	c = m.StepsLeft
	goto bK
bI:
	m.StepsLeft = c - 1
	vm = Fn1773(m, au, 1)
	a = m.M
	c = m.StepsLeft
	if vm == 0 {
		goto hI
	}
	vn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gR = vn
	goto bJ
u:
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	vw = vv + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(vw)
	goto aI
aJ:
	m.StepsLeft = c - 1
	Fn1062(m, gS)
	a = m.M
	c = m.StepsLeft
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn1062(m, gT)
	a = m.M
	c = m.StepsLeft
	goto aM
aN:
	m.StepsLeft = c - 1
	Fn1062(m, gU)
	a = m.M
	c = m.StepsLeft
	goto aO
af:
	gV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	vY = *(*int64)(unsafe.Add(a, uint32(gV)+72))
	*(*int64)(unsafe.Add(a, uint32(gV)+72)) = -523986010112
	m.StepsLeft = c
	return vY
}
func Fn6954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, nt, l, nu, fZ, f0, f1, f2, nv, dh, nw, nx, c, aV, aG, ny int32
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, f3, nM, z int32
	var n, u, nN, nO, nP, f4, nQ, nR, f5, di, nS, dj, f6, nT, nU, nV int32
	var dk, nW, nX, nY, f7, aW, v, nZ, dl, n0, dm, n1, k, f8, dn, n2 int32
	var n3, n4, n5, n6, f9, do, n7, ga, n8, n9, w, oa, ob, gb, oc, aX int32
	var od, gc, oe, of, og, oh, oi, gd, aH, j, oj, ge, ok, ar, gf, ol int32
	var gg, gh, om, on, G, gi, oo, op, oq, or, os, ot, af, bM, ou, h int32
	var dp, ov, ow, N, ox, oy, gj, dq, gk, dr, gl, oz, gm, aY, gn, oA int32
	var ds, dt, gp, oB, gq, O, gr, gs, gt, gu, gv, gw, du, gx, dv, gy int32
	var gz, gA, oC, dw, ag, aB, oD, f, aI, as, dx, U, oE, oF, oG, oH int32
	var gB, dy, oI, oJ, oK, oL, dz, oM, oN, dA, oO, gC, gD, oP, dB, oQ int32
	var oR, dC, oS, gE, gF, bN, aJ, oT, oU, bO, dD, oV, oW, oX, oY, oZ int32
	var o0, o1, gG, o2, gH, gI, gJ, gK, o3, o4, gL, o5, gM, o6, o7, gN int32
	var gO, o8, o9, pa, pb, pc, pd, pe, gP, dE, pf, gQ, pg, gR, at, dF int32
	var ph, gS, pi, B, gT, gU, gV, pj, bP, gW, pk, pl, pm, dG, pn, dH int32
	var po, pp, pq, pr, ps, bQ, pt, pu, pv, pw, px, bR, py, gX, bS, gY int32
	var pz, bT, pA, pB, bU, dI, dJ, dK, pC, pD, dL, pE, pF, au, pG, pH int32
	var pI, gZ, g0, pJ, dM, pK, pL, g1, dN, pM, pN, g2, dO, g3, g4, pO int32
	var aZ, g5, pP, bV, g6, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0 int32
	var p1, dP, g7, p2, av, x, g8, dQ, dR, p3, E, aw, p4, bW, g9, bX int32
	var ha, dS, hb, dT, hc, hd, dU, p5, p6, he, dV, hf, dW, dX, hg, hh int32
	var p7, aK, dY, dZ, d0, d1, hi, hj, d2, p8, hk, hl, hm, hn, a0, p9 int32
	var qa, ho, hp, hq, qb, hr, hs, d3, d4, ht, qc, hu, d5, d6, d7, hv int32
	var d8, qd, qe, qf, qg, qh, qi, d9, a1, hw, hx, qj, hy, hz, qk, ql int32
	var hA, ea, qm, hB, qn, qo, hC, eb, qp, qq, qr, ah, q, qs, i, ec int32
	var hD, ed, hE, hF, hG, qt, ee, qu, qv, hH, hI, hJ, hK, ai, J, qw int32
	var qx, qy, qz, hL, hM, hN, ef, eg, hO, hP, qA, hQ, hR, hS, qB, qC int32
	var hT, hU, hV, hW, aj, ak, qD, hX, qE, hY, qF, hZ, qG, h0, qH, h1 int32
	var qI, h2, qJ, h3, h4, h5, qK, qL, qM, h6, aC, qN, bY, eh, bZ, qO int32
	var a2, a3, qP, b0, a4, qQ, h7, aL, h8, qR, b1, qS, qT, h9, b2, a5 int32
	var qU, ia, ib, ic, id, p, qV, qW, a6, ie, ei, ig, b3, ih, ej, ek int32
	var ii, ij, ik, il, qX, im, in, io, ip, el, em, en, iq, qY, ir, is int32
	var it, b4, iu, qZ, q0, q1, iv, q2, b5, q3, q4, b6, iw, q5, q6, ix int32
	var q7, q8, q9, iy, ra, b7, rb, rc, rd, re, rf, rg, rh, iz, ri, rj int32
	var rk, iA, rl, aD, rm, rn, iB, ro, rp, rq, iC, rr, b8, rs, rt, iD int32
	var ru, rv, rw, iE, rx, b9, ry, rz, iF, rA, rB, rC, ca, rD, eo, rE int32
	var iG, iH, rF, ep, iI, F, rG, a7, aM, aN, rH, rI, a8, iJ, iK, iL int32
	var eq, iM, iN, cb, er, es, et, eu, rJ, iO, iP, ev, iQ, ew, iR, iS int32
	var ex, ey, ez, iT, rK, eA, iU, eB, iV, eC, iW, iX, iY, a9, ba, bb int32
	var iZ, i0, bc, i1, rL, rM, i2, i3, rN, rO, rP, rQ, rR, rS, rT, eD int32
	var rU, rV, i4, rW, i5, rX, i6, i7, i8, eE, rY, rZ, aE, r0, r1, i9 int32
	var r2, r3, r4, cc, r5, e, cd, eF, aO, ja, jb, jc, jd, je, jf, eG int32
	var r6, eH, r7, d, r8, r9, eI, bd, jg, aF, sa, ce, cf, jh, ji, sb int32
	var be, bf, sc, cg, ch, sd, se, jj, sf, ci, sg, sh, si, sj, sk, sl int32
	var cj, sm, sn, so, sp, sq, ck, cl, sr, jk, ss, aP, st, eJ, jl, su int32
	var aQ, sv, sw, sx, sy, sz, sA, eK, eL, cm, sB, sC, cn, eM, eN, eO int32
	var sD, sE, eP, sF, P, ax, jm, eQ, jn, eR, jo, eS, eT, jp, sG, jq int32
	var jr, js, jt, ju, eU, V, W, sH, jv, sI, jw, sJ, jx, sK, jy, sL int32
	var jz, sM, jA, sN, jB, sO, jC, jD, jE, aR, jF, jG, eV, jH, eW, jI int32
	var eX, eY, jJ, sP, jK, jL, jM, jN, jO, eZ, X, Y, sQ, jP, sR, jQ int32
	var sS, jR, sT, jS, sU, jT, sV, jU, sW, jV, sX, jW, jX, jY, e0, e1 int32
	var co, jZ, e2, j0, e3, j1, e4, e5, j2, sY, j3, j4, j5, j6, j7, e6 int32
	var Z, aa, sZ, j8, s0, j9, s1, ka, s2, kb, s3, kc, s4, kd, s5, ke int32
	var s6, kf, kg, kh, e7, e8, cp, ki, e9, kj, fa, kk, fb, fc, kl, s7 int32
	var km, kn, ko, kp, kq, fd, ab, ac, s8, kr, s9, ks, ta, kt, tb, ku int32
	var tc, kv, td, kw, te, kx, tf, ky, kz, kA, fe, ff, kB, kC, fg, kD int32
	var fh, kE, fi, fj, kF, tg, kG, kH, kI, kJ, kK, kL, ad, ae, th, kM int32
	var ti, kN, tj, kO, tk, kP, tl, kQ, tm, kR, tn, kS, to, kT, kU, kV int32
	var kW, tp, fk, fl, tq, bg, cq, bh, kX, kY, fm, tr, ts, tt, bi, cr int32
	var ay, kZ, tu, k0, tv, tw, tx, k1, ty, tz, k2, k3, tA, tB, tC, tD int32
	var tE, cs, ct, tF, tG, cu, tH, tI, tJ, tK, tL, tM, cv, tN, tO, tP int32
	var tQ, tR, cw, cx, tS, k4, tT, tU, tV, k5, tW, tX, k6, k7, tY, tZ int32
	var t0, t1, t2, cy, cz, t3, t4, cA, t5, t6, t7, t8, t9, ua, cB, ub int32
	var uc, ud, ue, uf, cC, cD, ug, k8, uh, ui, uj, k9, uk, ul, la, lb int32
	var um, un, uo, up, uq, cE, cF, ur, us, cG, ut, uu, uv, uw, ux, uy int32
	var cH, uz, uA, uB, uC, uD, cI, cJ, uE, lc, uF, uG, uH, ld, uI, uJ int32
	var le, lf, uK, uL, uM, uN, uO, cK, cL, uP, uQ, cM, uR, uS, uT, uU int32
	var uV, uW, cN, uX, uY, uZ, u0, u1, cO, cP, u2, lg, u3, u4, u5, lh int32
	var u6, u7, li, lj, u8, u9, va, vb, vc, cQ, cR, vd, ve, cS, vf, vg int32
	var vh, vi, vj, vk, cT, vl, vm, vn, vo, vp, cU, cV, vq, lk, ll, lm int32
	var ln, lo, vr, vs, A, lp, vt, vu, fn, vv, vw, bj, bk, Q, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, lq, cW, vx, vy, vz, lr, cX, vA int32
	var vB, vC, vD, vE, ls, lt, lu, lv, lw, r, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, cY, vF, vG, vH, lG, cZ, vI, vJ, vK, vL, lH, c0, vM int32
	var vN, vO, lI, c1, vP, vQ, vR, vS, vT, vU, lJ, c2, vV, vW, vX, lK int32
	var c3, vY, vZ, v0, v1, v2, v3, v4, al, g, fo, fp, bv, c4, fq, c5 int32
	var c6, bw, bx, H, lL, lM, lN, lO, lP, lQ, c7, v5, lR, fr, fs, lS int32
	var v6, lT, lU, ft, lV, fu, lW, lX, lY, v7, fv, fw, v8, v9, wa, fx int32
	var lZ, wb, wc, wd, we, by, l3, wf, wg, l4, l5, l6, l7, fy, fz, wh int32
	var l8, l9, bz, wi, R, ma, c8, wj, wk, wl, mb, mc, md, me, mf, mg int32
	var mh, mi, S, mj, mk, ml, mm, mn, mo, c9, wm, mp, fA, fB, mq, wn int32
	var mr, ms, fC, mt, fD, mu, mv, mw, wo, fE, mx, my, mz, wp, fF, t int32
	var mA, wq, bA, wr, fG, mB, mC, mD, ws, mE, wt, wu, bB, fH, mF, mG int32
	var mH, wv, mI, ww, wx, bC, fI, mJ, mK, mL, wy, mM, wz, fJ, wA, T int32
	var wB, K, fK, mN, wC, fL, wD, wE, wF, fM, wG, wH, mO, wI, mP, mQ int32
	var wJ, wK, wL, wM, mR, mS, fN, fO, mT, wN, wO, fP, mU, wP, wQ, fQ int32
	var mV, mW, mX, mY, wR, C, am, an, az, ao, wS, o, wT, wU, wV, bD int32
	var wW, bE, mZ, m0, m1, wX, m2, wY, wZ, w0, w1, bF, bG, m3, m4, m5 int32
	var w2, m6, w3, w4, w5, w6, bH, bI, m7, m8, m9, w7, na, w8, w9, xa int32
	var y, L, da, db, xb, xc, xd, nb, nc, xe, xf, xg, I, nd, xh, xi int32
	var xj, xk, xl, ne, xm, nf, ng, xn, xo, nh, ni, nj, xp, aS, xq, ap int32
	var nk, nl, fR, nm, fS, xr, nn, xs, fT, xt, xu, xv, xw, xx int32
	var D, xy, xz, xA, aT, no, fU, fV, bJ, aq, dc, xB, aU, dd, xC, np int64
	var xD, nq, xE, xF, xG, fW, fX, xH, xI, de, df, xJ, dg, xK, xL, xM int64
	var xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, nr, bK, ns int64
	var fY, bL, aA, x0, x1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ny, nS, n7, oA, r7, wA, wD, xi, xj, xk, xl, xm, xn, xu
	s = 0
	nt = m.G0
	l = nt - 128
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+116)) = l0 + 12
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 116
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = nu
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = 52
	*(*uint8)(unsafe.Add(a, uint32(l)+80)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = s
	*(*uint8)(unsafe.Add(a, uint32(l)+88)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = l0 + 184
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = fZ + 7456
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 4
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f0 != 0 {
		goto aH
	}
aI:
	dh = 1
O:
	nw = *(*int32)(unsafe.Add(a, uint32(l0+dh<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = nw
	nx = m.G0
	c = nx - 3632
	m.G0 = c
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+198)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = D
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+173)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(c)+170)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(c)+167)) = uint8(aV)
	aG = 0
	ny = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[12]))))
	nz = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = nz
	xy = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = xy
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	*(*uint8)(unsafe.Add(a, uint32(c)+205)) = uint8(nA)
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(nB)
	nC = *(*int32)(unsafe.Add(a, uint32(l1)+14))
	*(*int32)(unsafe.Add(a, uint32(c)+158)) = nC
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(c)+162)) = uint8(nD)
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(nE)
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(c)+166)) = uint8(nF)
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(nG)
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(c)+157)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(c)+167)) = uint8(aG)
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	*(*uint8)(unsafe.Add(a, uint32(c)+169)) = uint8(nH)
	nI = *(*int32)(unsafe.Add(a, uint32(l1)+26))
	*(*int32)(unsafe.Add(a, uint32(c)+170)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = nJ
	xz = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = xz
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(nK)
	nL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = nL
	xA = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = xA
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25380828
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aG
	f3 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f3
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = nM
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25396552
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25398364
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 5
	z = c + 88
	n = l + 4
	m.StepsLeft = b - 1
	u = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if u == aG {
		goto aJ
	}
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = nP
	f4 = 1
	nQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[13])), base.Ui32(f4)))
	nR = 10
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(nR)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = nQ + f4
	m.StepsLeft = b - 1
	f5 = Fn933(m, u+20)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		goto aK
	}
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(u)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(u)+44)) = aT
	*(*int64)(unsafe.Add(a, uint32(u)+52)) = aT
	*(*int64)(unsafe.Add(a, uint32(u)+60)) = aT
	*(*int64)(unsafe.Add(a, uint32(u)+68)) = aT
	*(*int64)(unsafe.Add(a, uint32(u)+76)) = aT
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+84)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(u)+106)) = uint8(di)
	*(*uint16)(unsafe.Add(a, uint32(u)+104)) = uint16(di)
	*(*int64)(unsafe.Add(a, uint32(u)+96)) = 4294967296
	nS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(int32(1))))
aL:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = u
	if dj != 0 {
		goto aM
	}
	dk = u
aN:
	if dk == 0 {
		goto aO
	}
	nW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	nX = Fn6907(m, dk, n, nW)
	a = m.M
	b = m.StepsLeft
	f7 = nX
aP:
	if f7 == 0 {
		y = c
		L = l
		da = s
		db = n
		goto v
	}
	aW = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+2888)) = aW
	v = c + 2892
	no = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = no
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = no
	nZ = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = nZ + 1
	dl = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if dl != 0 {
		goto aQ
	}
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if dm != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l2
	k = c + 216
	f8 = 0
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+21)))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+22)))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+18)))
	n5 = (n2 | n3 ^ -1) & base.B2i32(n4 != 4)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(n5)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = f8
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fU
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fU
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fU
	n6 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = n6
	f9 = c + 224
	m.StepsLeft = b - 1
	Fn2609(m, f9, 512)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = do
	if do != 0 {
		goto aU
	}
aV:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = ga
	fV = 4294967296
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = fV
	*(*int64)(unsafe.Add(a, uint32(k)+112)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(k)+96)) = 36
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = fV
	*(*int64)(unsafe.Add(a, uint32(k)+188)) = fV
	*(*int64)(unsafe.Add(a, uint32(k)+208)) = 68719476736
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(k)+216)) = bJ
	*(*int64)(unsafe.Add(a, uint32(k)+200)) = 8
	*(*int64)(unsafe.Add(a, uint32(k)+228)) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+224)) = 16
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = f9
	*(*int64)(unsafe.Add(a, uint32(k)+248)) = 27
	*(*int32)(unsafe.Add(a, uint32(k)+264)) = ga
	*(*int64)(unsafe.Add(a, uint32(k)+256)) = bJ
	*(*int64)(unsafe.Add(a, uint32(k)+276)) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = c + 292
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = c + 336
	*(*int32)(unsafe.Add(a, uint32(k)+152)) = c + 380
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = c + 412
	*(*int64)(unsafe.Add(a, uint32(k)+288)) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+272)) = 4
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n8)+13)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = w
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = aq
	*(*uint8)(unsafe.Add(a, uint32(c)+592)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(n9)
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = aq
	*(*uint8)(unsafe.Add(a, uint32(c)+536)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+618)) = w
	oa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+617)) = uint8(oa)
	*(*int32)(unsafe.Add(a, uint32(c)+613)) = w
	ob = 12
	*(*uint8)(unsafe.Add(a, uint32(c)+612)) = uint8(ob)
	*(*uint8)(unsafe.Add(a, uint32(c)+664)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = z
	dc = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = dc
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = dc
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = dc
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = dc
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+2880)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(c)+2872)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+1816)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+760)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = c + 2888
	gb = c + 456
	m.StepsLeft = b - 1
	oc = Fn3218(m, c+520, n, z, gb, c+16, w, w)
	a = m.M
	b = m.StepsLeft
	if oc == w {
		C = c
		am = l
		an = s
		az = v
		ao = n
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+676))
	od = *(*int32)(unsafe.Add(a, uint32(aX)))
	if od == 6 {
		goto aW
	}
aX:
	m.StepsLeft = b - 1
	og = Fn2965(m, c+208, n)
	a = m.M
	b = m.StepsLeft
	if og == 0 {
		C = c
		am = l
		an = s
		az = v
		ao = n
		goto c
	}
	m.StepsLeft = b - 1
	oh = Fn3252(m, k, n)
	a = m.M
	b = m.StepsLeft
	if oh == 0 {
		C = c
		am = l
		an = s
		az = v
		ao = n
		goto c
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2872)))
	if oi == 0 {
		goto w
	}
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3440)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(c)+3432)) = n
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3452)) = aH
	j = c + 1816
	*(*int32)(unsafe.Add(a, uint32(c)+3436)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+3520)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+3504)) = aH
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3496)) = aU
	dd = 27
	*(*int64)(unsafe.Add(a, uint32(c)+3488)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+3480)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+3472)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+3464)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+3456)) = dd
	*(*int64)(unsafe.Add(a, uint32(c)+3444)) = 24
	*(*int64)(unsafe.Add(a, uint32(c)+3568)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+3560)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+3552)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+3544)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+3536)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+3528)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+3512)) = 28
	*(*int64)(unsafe.Add(a, uint32(c)+3612)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+3600)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+3592)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+3584)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+3576)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+3564)) = 28
	*(*int32)(unsafe.Add(a, uint32(c)+3608)) = 4
	oj = *(*int32)(unsafe.Add(a, uint32(c)+208))
	ge = *(*int32)(unsafe.Add(a, uint32(oj)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(c)+676))
	ar = *(*int32)(unsafe.Add(a, uint32(ok)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	ol = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	*(*uint8)(unsafe.Add(a, uint32(c)+3624)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(c)+3412)) = ol
	gg = 1073741823
	if uint32(gg) <= uint32(gf) {
		goto aY
	}
	gh = gf
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+3416)) = gh
	om = int32(*(*uint16)(unsafe.Add(a, uint32(c)+3421)))
	on = om&64512 | 520
	*(*uint16)(unsafe.Add(a, uint32(c)+3421)) = uint16(on)
	*(*int32)(unsafe.Add(a, uint32(c)+3408)) = ge
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3404)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+3400)) = ge
	*(*int32)(unsafe.Add(a, uint32(c)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+3388)) = n
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(gi)
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+25)))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+24)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+20)))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+13)))
	*(*int32)(unsafe.Add(a, uint32(c)+3424)) = G
	*(*uint8)(unsafe.Add(a, uint32(c)+3420)) = uint8(gi)
	os = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+60)))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+61)))
	af = c + 3432
	*(*int32)(unsafe.Add(a, uint32(c)+3428)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+3392)) = (oq<<3|or<<4|op<<5|os<<7|ot<<6|2)&250 | oo<<31 | 768
	bM = c + 3388
	ou = m.G0
	h = ou - 304
	m.G0 = h
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ov = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dp)+96))))
	if ov != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, 92)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto a1
	}
	gm = 0
	base.MemoryFill(m, N, gm, int32(92))
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = 4
	aY = 28
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 24
	gn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	oA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(int32(1))))
	ds = *(*int32)(unsafe.Add(a, uint32(gn)+292))
	*(*int32)(unsafe.Add(a, uint32(gn)+292)) = N
	dt = c + 1828
	if ds == gm {
		ag = dt
		goto g
	}
	gp = 1
	oB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ds))), base.Ui32(gp)))
	if oB != gp {
		ag = dt
		goto g
	}
	gq = dt
	O = ds
a2:
	gr = *(*int32)(unsafe.Add(a, uint32(O)+76))
	if gr != 4 {
		goto a3
	}
a4:
	gs = *(*int32)(unsafe.Add(a, uint32(O)+64))
	if gs != 28 {
		goto a5
	}
a6:
	gt = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if gt != 28 {
		goto a7
	}
a8:
	gu = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if gu != 28 {
		goto a9
	}
ba:
	gv = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if gv != 28 {
		goto bb
	}
bc:
	gw = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if gw != 28 {
		goto bd
	}
be:
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if gx != 0 {
		goto bf
	}
	dw = du
bg:
	if dw != 24 {
		goto bh
	}
bi:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	ag = gq
g:
	aB = *(*int32)(unsafe.Add(a, uint32(ag)))
	oD = *(*int32)(unsafe.Add(a, uint32(aB)+292))
	if oD == 0 {
		al = l0
		g = c
		fo = h
		fp = j
		bv = l
		c4 = G
		fq = s
		c5 = z
		c6 = k
		bw = v
		bx = n
		H = af
		goto P
	}
	f = h + 132
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = c + 1832
	dx = c + 2764
	U = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	oE = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = oE
	*(*int32)(unsafe.Add(a, uint32(as))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = U
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(U)
	oF = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(f)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = oH
	*(*int64)(unsafe.Add(a, uint32(f)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = h + 264
	gB = *(*int32)(unsafe.Add(a, uint32(aB)+440))
	*(*int32)(unsafe.Add(a, uint32(aB)+440)) = gB + 1
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = U
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = gB
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+4)))
	if oI&4 != 0 {
		goto bj
	}
bk:
	bN = m.G0
	aJ = bN + -64
	m.G0 = aJ
	oT = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if oT == -1 {
		goto bl
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(bO)))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	if oV&4 != 0 {
		goto bm
	}
bn:
	pg = *(*int32)(unsafe.Add(a, uint32(f)+108))
	m.StepsLeft = b - 1
	gR = Fn3154(m, pg+280, dD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = gR
	at = base.B2i32(gR != 0)
b:
	m.G0 = aJ - -64
	if at != 0 {
		goto bo
	}
	ls = l0
	lt = c
	lu = h
	lv = j
	lw = l
	r = f
	lx = G
	ly = s
	lz = z
	lA = k
	lB = v
	lC = n
	lD = af
bp:
	lE = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if lE != r+132 {
		goto bq
	}
br:
	lF = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if lF != 0 {
		goto bs
	}
bt:
	lG = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if lG != 0 {
		goto bu
	}
bv:
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+92)))
	if vL != 0 {
		goto bw
	}
bx:
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+56)))
	if vU != 0 {
		goto by
	}
bz:
	v3 = *(*int32)(unsafe.Add(a, uint32(r)))
	v4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v4
	al = ls
	g = lt
	fo = lu
	fp = lv
	bv = lw
	c4 = lx
	fq = ly
	c5 = lz
	c6 = lA
	bw = lB
	bx = lC
	H = lD
P:
	m.G0 = fo + 304
	if c4 == 0 {
		goto bA
	}
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+3380)) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(g)+2912)) = uint8(fw)
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2872)))
	if v8 == fw {
		goto w
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(g)+2880))
	*(*int32)(unsafe.Add(a, uint32(g)+3624)) = fp
	wa = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+3628)) = uint8(wa)
	fx = 0
	lZ = g + 2912
	m.StepsLeft = b - 1
	wb = Fn2966(m, c6, lZ, v9, g+3624, g+3388)
	a = m.M
	b = m.StepsLeft
	if wb == fx {
		bz = fx
		goto h
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3380)))
	if wc == 0 {
		goto w
	}
	wd = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	m.StepsLeft = b - 1
	we = Fn2967(m, lZ, wd)
	a = m.M
	b = m.StepsLeft
	if we == 0 {
		bz = fx
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+508))
	l3 = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if l3 != 4 {
		goto bB
	}
bC:
	wf = *(*int32)(unsafe.Add(a, uint32(g)+3612))
	*(*int32)(unsafe.Add(a, uint32(by)+80)) = wf
	wg = *(*int32)(unsafe.Add(a, uint32(g)+3616))
	*(*int32)(unsafe.Add(a, uint32(by)+84)) = wg
	l4 = *(*int32)(unsafe.Add(a, uint32(g)+3608))
	if l4 == 4 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+3616)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+3608)) = 4
	bz = 1
h:
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3380)))
	if wi != 0 {
		goto bE
	}
bF:
	S = g + 3432
	mj = *(*int32)(unsafe.Add(a, uint32(S)+176))
	if mj != 4 {
		goto bG
	}
bH:
	mk = *(*int32)(unsafe.Add(a, uint32(S)+160))
	if mk != 0 {
		goto bI
	}
bJ:
	ml = *(*int32)(unsafe.Add(a, uint32(S)+132))
	if ml != 28 {
		goto bK
	}
bL:
	mm = *(*int32)(unsafe.Add(a, uint32(S)+112))
	if mm != 0 {
		goto bM
	}
bN:
	mn = *(*int32)(unsafe.Add(a, uint32(S)+80))
	if mn != 28 {
		goto bO
	}
bP:
	mo = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if mo != 0 {
		goto bQ
	}
bR:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if c9 != 0 {
		goto bS
	}
bT:
	fC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if mt != 0 {
		goto bU
	}
	fE = fC
bV:
	if fE != 24 {
		goto bW
	}
bX:
	mx = 0
	if bz == mx {
		C = g
		am = bv
		an = mx
		az = bw
		ao = bx
		goto c
	}
	my = g + 32
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(g)+2928)) = mz
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+2912)) = bL
	*(*int64)(unsafe.Add(a, uint32(g)+2917)) = bL
	*(*int32)(unsafe.Add(a, uint32(g)+2972)) = mz
	*(*int64)(unsafe.Add(a, uint32(g)+2932)) = bL
	*(*int64)(unsafe.Add(a, uint32(g)+2940)) = bL
	*(*int64)(unsafe.Add(a, uint32(g)+2948)) = bL
	wp = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(g)+2980)) = wp
	fF = *(*int32)(unsafe.Add(a, uint32(g)+276))
	t = g + 2932
	mA = 512
	wq = m.G0
	bA = wq - 16
	m.G0 = bA
	wr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if wr != 0 {
		goto Q
	}
bY:
	wu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if wu != 0 {
		goto bZ
	}
b0:
	wx = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if wx != 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = mA
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = mA
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = fJ
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = fJ
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = fJ
	m.G0 = bA + 16
	*(*int32)(unsafe.Add(a, uint32(g)+2984)) = fF
	if fF != 0 {
		goto b3
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(g)+3060)) = 0
	aA = 17179869184
	*(*int64)(unsafe.Add(a, uint32(g)+3052)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+3044)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+3036)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(g)+3028)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+3020)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+3012)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+3004)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+2996)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+2988)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+2920)) = 1
	T = g + 2912
	m.StepsLeft = b - 1
	Fn3234(m, T, c6)
	a = m.M
	b = m.StepsLeft
	wB = m.G0
	K = wB - 16
	m.G0 = K
	fK = *(*int32)(unsafe.Add(a, uint32(al)+76))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = fK
	if fK != 0 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	wC = Fn3236(m, al, c5, T, my)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if fL != 0 {
		goto b7
	}
b8:
	fM = 0
	if wC == fM {
		fN = fM
		goto R
	}
	wG = *(*int32)(unsafe.Add(a, uint32(T)+72))
	m.StepsLeft = b - 1
	wH = Fn6904(m, wG, al)
	a = m.M
	b = m.StepsLeft
	if wH == 0 {
		fN = fM
		goto R
	}
	mO = *(*int32)(unsafe.Add(a, uint32(al)+16))
	wI = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = K + 4
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = wI
	mP = al + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = mP
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = mO
	mQ = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(mQ)+17)))
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(mQ)+16)))
	if wJ|wK == 0 {
		goto b9
	}
	mR = mO
	mS = mP
ca:
	*(*int32)(unsafe.Add(a, uint32(mS))) = mR
	fN = 1
R:
	m.G0 = K + 16
	fO = *(*int32)(unsafe.Add(a, uint32(T)+152))
	if fO == 0 {
		goto S
	}
	mT = 1
	wN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fO))), base.Ui32(mT)))
	if wN != mT {
		goto S
	}
	m.StepsLeft = b - 1
	wO = Fn2132(m, fO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, wO)
	a = m.M
	b = m.StepsLeft
S:
	m.StepsLeft = b - 1
	Fn3245(m, g+3060)
	a = m.M
	b = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if fP == 0 {
		goto T
	}
	mU = 1
	wP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fP))), base.Ui32(mU)))
	if wP != mU {
		goto T
	}
	m.StepsLeft = b - 1
	wQ = Fn1119(m, fP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, wQ)
	a = m.M
	b = m.StepsLeft
T:
	fQ = g + 2932
	m.StepsLeft = b - 1
	Fn2610(m, fQ)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(T)+36))
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = 0
	if mV != 0 {
		goto cb
	}
cc:
	mW = *(*int32)(unsafe.Add(a, uint32(T)+28))
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = 0
	if mW != 0 {
		goto cd
	}
ce:
	mX = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	if mX != 0 {
		goto cf
	}
cg:
	mY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 0
	if mY != 0 {
		goto ch
	}
ci:
	C = g
	am = bv
	an = fN
	az = bw
	ao = bx
c:
	m.StepsLeft = b - 1
	Fn11125(m, C+208, 25396152, 25396128)
	a = m.M
	b = m.StepsLeft
	x0 = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(C))) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = x1
	wS = *(*int32)(unsafe.Add(a, uint32(C)+2888))
	m.StepsLeft = b - 1
	Fn2614(m, wS, C)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(C)+2888))
	wT = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if wT != 0 {
		y = C
		L = am
		da = an
		db = ao
		goto v
	}
	wU = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if uint32(wU) < 52428801 {
		y = C
		L = am
		da = an
		db = ao
		goto v
	}
	wV = m.G0
	bD = wV - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	wW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if wW != 0 {
		goto U
	}
cj:
	w1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if w1 != 0 {
		goto ck
	}
cl:
	w6 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if w6 != 0 {
		goto cm
	}
cn:
	m.G0 = bD + 16
	y = C
	L = am
	da = an
	db = ao
v:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 25396552
	xb = *(*int32)(unsafe.Add(a, uint32(y)+36))
	xc = *(*int32)(unsafe.Add(a, uint32(y)+24))
	xd = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xd
	nb = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if nb != 0 {
		goto co
	}
cp:
	nc = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if nc != 0 {
		goto cq
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = 25380828
	xe = *(*int32)(unsafe.Add(a, uint32(y)+80))
	xf = *(*int32)(unsafe.Add(a, uint32(y)+84))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xf
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+140)))
	if uint32(xg) < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	f1 = 2
	f2 = *(*int32)(unsafe.Add(a, uint32(fZ)+568))
	if f2 == 0 {
		dh = f1
		goto O
	}
	nv = *(*int32)(unsafe.Add(a, uint32(f0)+296))
	if nv != f2 {
		dh = f1
		goto O
	}
	goto aI
x:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(l)+124)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(L)+108))
	if nj != 0 {
		goto cu
	}
cv:
	aS = L + 4
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+84)))
	if xq != 1 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	if ap == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn3108(m, ap+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, ap+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, ap)
	a = m.M
	b = m.StepsLeft
	nk = *(*int32)(unsafe.Add(a, uint32(ap)+140))
	if nk != ap+152 {
		goto cw
	}
cx:
	nl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if nl != ap+12 {
		goto cy
	}
cz:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
V:
	fR = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	nm = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if nm != 0 {
		goto cA
	}
	fT = fR
cB:
	if fT != 52 {
		goto cC
	}
cD:
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+56)))
	if xt != 0 {
		goto cE
	}
cF:
	xv = *(*int32)(unsafe.Add(a, uint32(L)+124))
	xw = *(*int32)(unsafe.Add(a, uint32(L)+116))
	xx = *(*int32)(unsafe.Add(a, uint32(L)+120))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xx
	m.G0 = L + 128
	m.StepsLeft = b
	return xv
w:
	goto x
aK:
	nY = m.G1
	*(*int32)(unsafe.Add(a, uint32(nY+40))) = f5
	m.StepsLeft = b - 1
	Fn990(m, 8530056)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605919
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	nN = *(*int32)(unsafe.Add(a, uint32(n)))
	nO = 1
	*(*uint8)(unsafe.Add(a, uint32(nN)+73)) = uint8(nO)
	goto aL
aM:
	f6 = 1
	nT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dj))), base.Ui32(f6)))
	if nT == f6 {
		goto cG
	}
cH:
	nV = *(*int32)(unsafe.Add(a, uint32(z)+36))
	dk = nV
	goto aN
cG:
	m.StepsLeft = b - 1
	nU = Fn1119(m, dj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, nU)
	a = m.M
	b = m.StepsLeft
	goto cH
aO:
	f7 = 0
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(v))) = dl
	n0 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n0
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dm
	n1 = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n1
	goto aT
aU:
	n7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(do))), base.Ui32(int32(1))))
	goto aV
aW:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2920)) = uint8(gc)
	if gc == 0 {
		goto cI
	}
	xB = *(*int64)(unsafe.Add(a, uint32(aX)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+2912)) = xB
cJ:
	m.StepsLeft = b - 1
	of = Fn3229(m, c+680, n, c+224, gb, aX+8, c+2912)
	a = m.M
	b = m.StepsLeft
	if of == 0 {
		C = c
		am = l
		an = s
		az = v
		ao = n
		goto c
	}
	goto aX
cI:
	oe = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+2912)) = oe
	goto cJ
aY:
	gh = gg
	goto aZ
a0:
	ow = 1
	*(*uint8)(unsafe.Add(a, uint32(dp)+76)) = uint8(ow)
	al = l0
	g = c
	fo = h
	fp = j
	bv = l
	c4 = G
	fq = s
	c5 = z
	c6 = k
	bw = v
	bx = n
	H = af
	goto P
a1:
	ox = *(*int32)(unsafe.Add(a, uint32(dp)))
	oy = 1
	*(*uint8)(unsafe.Add(a, uint32(ox)+73)) = uint8(oy)
	gj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(gj)+292))
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(gj)+292)) = gk
	dr = c + 1828
	if dq == gk {
		ag = dr
		goto g
	}
	gl = 1
	oz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dq))), base.Ui32(gl)))
	if oz == gl {
		gq = dr
		O = dq
		goto a2
	}
	ag = dr
	goto g
a3:
	m.StepsLeft = b - 1
	Fn1062(m, gr)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, gs)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1062(m, gt)
	a = m.M
	b = m.StepsLeft
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1062(m, gv)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn1062(m, gw)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	dv = du
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = 8
	gz = *(*int32)(unsafe.Add(a, uint32(dv+gy)))
	if gz != gy {
		goto cL
	}
cM:
	gA = dv + 24
	if uint32(gA) < uint32(du+gx*24) {
		dv = gA
		goto cK
	}
	oC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dw = oC
	goto bg
cL:
	m.StepsLeft = b - 1
	Fn1062(m, gz)
	a = m.M
	b = m.StepsLeft
	goto cM
bh:
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
	goto bi
cN:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(dy)+68)))
	if oJ&6656 != 512 {
		goto W
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dy)+60))
	if oK == 0 {
		goto W
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if oL != 0 {
		goto cO
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dz + 20
	oM = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = oM
	*(*int32)(unsafe.Add(a, uint32(dz)+20)) = h + 156
	oN = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dA
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dA
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = oO
	gC = *(*int32)(unsafe.Add(a, uint32(aB)+444))
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+444)) = gC + gD
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(gD)
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dA
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = gC
W:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if oP != 0 {
		goto cN
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = dB + 20
	oQ = *(*int32)(unsafe.Add(a, uint32(dB)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = oQ
	*(*int32)(unsafe.Add(a, uint32(dB)+20)) = h + 192
	oR = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dC
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = dC
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = oS
	gE = *(*int32)(unsafe.Add(a, uint32(aB)+444))
	gF = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+444)) = gE + gF
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(gF)
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = dC
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = gE
	goto bk
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	oU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, oU, 133, aJ)
	a = m.M
	b = m.StepsLeft
	at = 0
	goto b
bm:
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+68)))
	if oW&6656 != 512 {
		goto X
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bO)+60))
	if oX == 0 {
		goto X
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if oY == 0 {
		goto i
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if oZ == -1 {
		goto cP
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	gG = Fn2640(m, o1, dD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = gG
	if gG == 0 {
		goto cQ
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if o2 == 0 {
		goto i
	}
	gH = 0
	gI = bN + -28
	gJ = h + 156
	gK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(gK)+60))
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(gK)+68)))
	if o4&6144 != 0 {
		goto cR
	}
	gL = o3
cS:
	m.StepsLeft = b - 1
	Fn2725(m, gI, gJ, gL)
	a = m.M
	b = m.StepsLeft
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if o5 == 0 {
		goto i
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o6 = *(*int32)(unsafe.Add(a, uint32(gM)+60))
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(gM)+68)))
	if o7&6144 != 0 {
		goto cT
	}
	gN = o6
cU:
	gO = 0
	m.StepsLeft = b - 1
	o8 = Fn2726(m, gJ, f, gI, gN, 5, -1, gO)
	a = m.M
	b = m.StepsLeft
	if o8 == gO {
		at = gH
		goto b
	}
X:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if o9 == 0 {
		goto i
	}
	pa = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if pa == -1 {
		goto cV
	}
	pc = *(*int32)(unsafe.Add(a, uint32(f)+68))
	pd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	m.StepsLeft = b - 1
	gP = Fn2640(m, pc, pe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = gP
	dE = 0
	if gP == dE {
		at = dE
		goto b
	}
	pf = *(*int32)(unsafe.Add(a, uint32(f)+100))
	m.StepsLeft = b - 1
	gQ = Fn3154(m, pf+280, dD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = gQ
	if gQ == 0 {
		at = dE
		goto b
	}
	goto bn
cP:
	o0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, o0, 133, bN+-48)
	a = m.M
	b = m.StepsLeft
	at = 0
	goto b
cQ:
	at = 0
	goto b
cR:
	gL = gH
	goto cS
cT:
	gN = 0
	goto cU
cV:
	pb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, pb, 133, bN+-32)
	a = m.M
	b = m.StepsLeft
	at = 0
	goto b
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ph = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	gS = h + 100
	*(*int32)(unsafe.Add(a, uint32(dF)+20)) = gS
	pi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = *(*int32)(unsafe.Add(a, uint32(pi)+80))
	gT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+36))
	gV = gU + 1
	*(*int32)(unsafe.Add(a, uint32(gT)+36)) = gV
	pj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(pj)+96)) = gS
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = bP
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = dF + 20
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = ph
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = bP
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = bP
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = gU
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = B
	gW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if gV == bP {
		goto cW
	}
	pl = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	dG = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if dG == 0 {
		goto cX
	}
	px = *(*int32)(unsafe.Add(a, uint32(B)+140))
	bR = *(*int32)(unsafe.Add(a, uint32(px+dG<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = dG - 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+392)))
	if py == 0 {
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if gX == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, gX)
	a = m.M
	b = m.StepsLeft
Y:
	base.MemoryFill(m, bR, int32(0), int32(393))
	bS = bR
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = bS
	if bS == 0 {
		bj = l0
		bk = c
		Q = h
		bl = j
		bm = l
		bn = f
		bo = G
		bp = s
		bq = z
		br = k
		bs = v
		bt = n
		bu = af
		goto j
	}
	gY = c + 2736
	pz = *(*int32)(unsafe.Add(a, uint32(j)+752))
	xC = *(*int64)(unsafe.Add(a, uint32(j+pz<<5+628)))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+924))
	pA = *(*int32)(unsafe.Add(a, uint32(bT)+32))
	if uint32(pA) <= 19 {
		goto cY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto aa
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dJ = (0-dI)&7 + dI
	dK = dJ + 20
	pC = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if base.B2i32(uint32(pC) < uint32(dK))|base.B2i32(uint32(dK) < uint32(dI)) != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dK
	if dJ != 0 {
		au = dJ
		goto ab
	}
aa:
	m.StepsLeft = b - 1
	pD = Fn2611(m, bT, 20)
	a = m.M
	b = m.StepsLeft
	dL = pD
cZ:
	if dL != 0 {
		au = dL
		goto ab
	}
	pE = *(*int32)(unsafe.Add(a, uint32(gY)))
	pF = 1
	*(*uint8)(unsafe.Add(a, uint32(pE)+73)) = uint8(pF)
	bj = l0
	bk = c
	Q = h
	bl = j
	bm = l
	bn = f
	bo = G
	bp = s
	bq = z
	br = k
	bs = v
	bt = n
	bu = af
j:
	lq = *(*int32)(unsafe.Add(a, uint32(Q)+120))
	if lq != 0 {
		goto c0
	}
c1:
	lr = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	if lr != 0 {
		goto c2
	}
c3:
	vD = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	vE = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vE
	ls = bj
	lt = bk
	lu = Q
	lv = bl
	lw = bm
	r = bn
	lx = bo
	ly = bp
	lz = bq
	lA = br
	lB = bs
	lC = bt
	lD = bu
	goto bp
cW:
	pk = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, pk, 133, h, 2)
	a = m.M
	b = m.StepsLeft
	bj = l0
	bk = c
	Q = h
	bl = j
	bm = l
	bn = f
	bo = G
	bp = s
	bq = z
	br = k
	bs = v
	bt = n
	bu = af
	goto j
cX:
	pn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dH = pn + 1
	po = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(po) < uint32(dH) {
		goto c4
	}
c5:
	pq = *(*int32)(unsafe.Add(a, uint32(B)+148))
	if uint32(pq) < uint32(dH) {
		goto c6
	}
c7:
	m.StepsLeft = b - 1
	bQ = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		base.MemoryFill(m, bQ, int32(0), int32(400))
		pt = *(*int32)(unsafe.Add(a, uint32(B)))
		pu = *(*int32)(unsafe.Add(a, uint32(B)+4))
		*(*int32)(unsafe.Add(a, uint32(pt+pu<<2))) = bQ
		pv = *(*int32)(unsafe.Add(a, uint32(B)+4))
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = pv + 1
		bS = bQ
		goto Z
	}
ac:
	pw = 1
	*(*uint8)(unsafe.Add(a, uint32(pm)+73)) = uint8(pw)
	bS = 0
	goto Z
c4:
	m.StepsLeft = b - 1
	pp = Fn2953(m, B, 1)
	a = m.M
	b = m.StepsLeft
	if pp == 0 {
		goto ac
	}
	goto c5
c6:
	pr = *(*int32)(unsafe.Add(a, uint32(B)+144))
	m.StepsLeft = b - 1
	ps = Fn2953(m, B+140, dH-pr)
	a = m.M
	b = m.StepsLeft
	if ps == 0 {
		goto ac
	}
	goto c7
ab:
	pG = 1048
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(pG)
	*(*int64)(unsafe.Add(a, uint32(au)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = xC
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	pI = pH & 248
	*(*uint8)(unsafe.Add(a, uint32(au)+2)) = uint8(pI)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+916)))
	g0 = int32(uint32(gZ)>>1) & 3
	if g0 == 2 {
		goto ad
	}
	pJ = gZ&249 | 4
	*(*uint8)(unsafe.Add(a, uint32(j)+916)) = uint8(pJ)
	dM = *(*int32)(unsafe.Add(a, uint32(j)+944))
	if dM == 0 {
		goto ad
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+916)))
	pL = pK&249 | 4
	*(*uint8)(unsafe.Add(a, uint32(dM)+916)) = uint8(pL)
ad:
	g1 = 0
	m.StepsLeft = b - 1
	dN = Fn2641(m, j, g1)
	a = m.M
	b = m.StepsLeft
	if dN == g1 {
		A = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = dN
	pM = *(*int32)(unsafe.Add(a, uint32(as)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	dO = 0
	if base.B2i32(g2&6 == dO)|base.B2i32(g2&16384 == dO) == dO {
		goto c8
	}
c9:
	a1 = dx - 948
	hw = *(*int32)(unsafe.Add(a, uint32(a1)+756))
	if hw != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	qk = Fn3324(m, dx, h+87, 1)
	a = m.M
	b = m.StepsLeft
	if qk == 0 {
		A = G
		goto a
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	hA = ql
db:
	ea = hA & 255
	if ea != 0 {
		goto dc
	}
	qn = *(*int32)(unsafe.Add(a, uint32(as)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	eb = 0
	if base.B2i32(hC&6 == eb)|base.B2i32(hC&16384 == eb) == eb {
		goto dd
	}
de:
	ah = 0
	q = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	qs = *(*int32)(unsafe.Add(a, uint32(ag)))
	i = *(*int32)(unsafe.Add(a, uint32(qs)+292))
	ec = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hD != 0 {
		goto df
	}
	ee = ec
dg:
	if ee != 24 {
		goto dh
	}
di:
	qu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = qv
	hH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if hH == 24 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 24
ae:
	hS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if hS != 28 {
		goto dk
	}
dl:
	qB = *(*int32)(unsafe.Add(a, uint32(q)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = qC
	hT = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if hT == 28 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hT
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = 28
af:
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+116))
	qK = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if uint32(qK) < uint32(h5) {
		goto dn
	}
do:
	h6 = 0
	aC = *(*int32)(unsafe.Add(a, uint32(q)+112))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+104)))
	if aC != 0 {
		goto dp
	}
	bY = h6
dq:
	eh = aC + bY<<2
	bZ = eh + bY<<5
	if aC == 0 {
		b0 = h6
		a4 = eh
		goto y
	}
	qO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1 < uint32(qO) {
		goto dr
	}
	a2 = bY<<2 + aC + 32
	a3 = aC + 4
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bZ) <= uint32(a2) {
		b0 = a3
		a4 = a2
		goto y
	}
	qP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(qP) < 2 {
		a2 = a2 + 32
		a3 = a3 + 4
		goto ds
	}
	b0 = a3
	a4 = a2
y:
	if a4 != bZ {
		goto dt
	}
du:
	ia = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if ia == 0 {
		eo = 1
		goto ag
	}
	ib = *(*int32)(unsafe.Add(a, uint32(q)+132))
	ic = i + 40
	id = i + 52
	p = ib
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = *(*int32)(unsafe.Add(a, uint32(p)))
	if qV == -1 {
		goto dw
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if rn == 3 {
		goto dx
	}
	iD = *(*int32)(unsafe.Add(a, uint32(i)+56))
	ru = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if iD == ru {
		goto dy
	}
	iE = iD
dz:
	rx = *(*int32)(unsafe.Add(a, uint32(i)+52))
	b9 = rx + iE*28
	ry = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b9)+24)) = ry
	xX = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b9)+16)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = xZ
	rz = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = rz + 1
k:
	iF = p + 28
	if iF != ib+ia*28 {
		p = iF
		goto dv
	}
	eo = 1
ag:
	if eo == 0 {
		A = ah
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(ag)))
	iG = *(*int32)(unsafe.Add(a, uint32(rE)+292))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+44))
	if iH != 0 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = dN
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE)+96))))
	if rY != 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = gY
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = eE
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = i8 + 212
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = i8 + 240
	aE = h + 60
	m.StepsLeft = b - 1
	r0 = Fn3105(m, aE, h+56)
	a = m.M
	b = m.StepsLeft
	if r0 == 0 {
		A = ah
		goto a
	}
	m.StepsLeft = b - 1
	r1 = Fn2949(m, j)
	a = m.M
	b = m.StepsLeft
	if r1 == 0 {
		A = ah
		goto a
	}
	i9 = 0
	m.StepsLeft = b - 1
	r2 = Fn2622(m, j, i9)
	a = m.M
	b = m.StepsLeft
	if r2 == i9 {
		A = ah
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	m.StepsLeft = b - 1
	r4 = Fn2617(m, j, r3)
	a = m.M
	b = m.StepsLeft
	if r4 == 0 {
		A = ah
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+96))
	r5 = m.G0
	e = r5 - 240
	m.G0 = e
	cd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bK = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e)+208)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = aO
	ja = e + 216
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = ja
	*(*int64)(unsafe.Add(a, uint32(e)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = aO
	jb = e + 176
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = jb
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aO
	jc = e + 136
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = jc
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aO
	jd = e + 96
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = jd
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bK
	je = e + 56
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = je
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aO
	jf = eF + 8
	eG = *(*int32)(unsafe.Add(a, uint32(cc)+28))
	r6 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	r7 = base.B2i32(eG|eH&4096 != 0)
	d = e + 4
	r8 = *(*int32)(unsafe.Add(a, uint32(cd)+96))
	if cc != r8 {
		goto dD
	}
	eI = 1
dE:
	bd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+392)))
	if jg != 0 {
		goto dF
	}
	ns = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = ns
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ns
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	se = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(se)
	jj = bd + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jj
	sf = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jj + sf<<4
dG:
	*(*uint8)(unsafe.Add(a, uint32(d)+33)) = uint8(eI)
	if eI != 0 {
		goto l
	}
	ci = base.B2i32(jg == 0)
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci&1 != 0 {
		goto dH
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if si == 0 {
		goto dI
	}
	sj = *(*int32)(unsafe.Add(a, uint32(d)))
	sk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sj == sk {
		goto l
	}
dJ:
	m.StepsLeft = b - 1
	sl = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if sl != 0 {
		goto l
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if cj == 1 {
		goto dK
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if sn == 0 {
		goto dL
	}
	so = *(*int32)(unsafe.Add(a, uint32(d)))
	sp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ck = so + 16
	cl = sp + 4
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if uint32(sq) <= uint32(ck) {
		ci = cj
		goto z
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(sr) <= 1 {
		ck = ck + 16
		cl = cl + 4
		goto dM
	}
	ci = cj
	goto z
cY:
	m.StepsLeft = b - 1
	pB = Fn2612(m, bT, 20)
	a = m.M
	b = m.StepsLeft
	dL = pB
	goto cZ
a:
	lp = g0 << 1
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+916)))
	vu = lp | vt&249
	*(*uint8)(unsafe.Add(a, uint32(j)+916)) = uint8(vu)
	fn = *(*int32)(unsafe.Add(a, uint32(j)+944))
	if fn == 0 {
		bj = l0
		bk = c
		Q = h
		bl = j
		bm = l
		bn = f
		bo = A
		bp = s
		bq = z
		br = k
		bs = v
		bt = n
		bu = af
		goto j
	}
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+916)))
	vw = vv&249 | lp
	*(*uint8)(unsafe.Add(a, uint32(fn)+916)) = uint8(vw)
	bj = l0
	bk = c
	Q = h
	bl = j
	bm = l
	bn = f
	bo = A
	bp = s
	bq = z
	br = k
	bs = v
	bt = n
	bu = af
	goto j
c8:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = g3
	np = 0
	*(*int64)(unsafe.Add(a, uint32(h)+88)) = np
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = np
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = g3
	g4 = h + 40
	pO = m.G0
	aZ = pO - 16
	m.G0 = aZ
	g5 = 1
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+940)))
	if pP != 0 {
		dP = g5
		goto ah
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	pQ = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(pQ)+4)))
	if pR&7 != 0 {
		goto ai
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bV)+96))
	if g6 != pS {
		goto ai
	}
	pT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+460))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+32))
	if pV == 0 {
		dP = g5
		goto ah
	}
ai:
	pW = *(*int32)(unsafe.Add(a, uint32(g6)+24))
	pX = *(*int32)(unsafe.Add(a, uint32(bV)+160))
	pY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p0 = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = p0
	xD = *(*int64)(unsafe.Add(a, uint32(g4)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = xD
	m.StepsLeft = b - 1
	p1 = Fn3150(m, pZ, pY, 536871015, 0, pX, pW, aZ)
	a = m.M
	b = m.StepsLeft
	dP = p1
ah:
	m.G0 = aZ + 16
	if dP == 0 {
		A = G
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(as)))
	p2 = m.G0
	av = p2 - 32
	m.G0 = av
	x = av + 4
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+96))
	dQ = 536871015
	dR = 0
	p3 = m.G0
	E = p3 - 16
	aw = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+392)))
	if p4 != 0 {
		goto dN
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aw)))
	hm = hl << 4
	if hl != 0 {
		goto dO
	}
dP:
	qb = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(qb)
	hr = hm + aw + 8
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = hr
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = hs
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(x))) = hs
aj:
	d8 = 1
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(av)+28)))
	if qd == d8 {
		goto dQ
	}
	qf = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if qf == 0 {
		goto ak
	}
	qg = *(*int32)(unsafe.Add(a, uint32(av)+16))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1 < uint32(qh) {
		d9 = d8
		goto al
	}
ak:
	m.StepsLeft = b - 1
	qi = Fn2726(m, g8, g7, av+4, 536871015, 3, -1, 1)
	a = m.M
	b = m.StepsLeft
	d9 = qi
al:
	m.G0 = av + 32
	if d9 == 0 {
		A = G
		goto a
	}
	goto c9
A:
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+24)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	goto aj
B:
	d3 = base.I32_wrap_i64(int64(uint64(dg) >> 32))
	d4 = base.I32_wrap_i64(dg)
	if d4 == 0 {
		goto dR
	}
	qc = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1 < uint32(qc) {
		goto dS
	}
	hu = 0
dT:
	d5 = d4
	d6 = d3
	d7 = hu
	goto A
dN:
	bW = -934151826
	g9 = 0
	bX = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bX == g9 {
		d5 = dR
		d6 = dR
		d7 = g9
		goto A
	}
	nq = *(*int64)(unsafe.Add(a, uint32(aw)))
	ha = base.I32_wrap_i64(nq) & 255
	dS = int32(uint32(bW) >> (uint(ha) % 32))
	hb = 2
	dT = bX + dS<<(uint(hb)%32)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dT
	hc = 32 - ha
	hd = bX + int32(1)<<(uint(hc)%32)<<(uint(hb)%32) + dS<<4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = hd
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU == 0 {
		goto dU
	}
	if dU&-2 != bW {
		goto am
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if dQ != p5 {
		goto am
	}
	xF = *(*int64)(unsafe.Add(a, uint32(E)+8))
	dg = xF
	goto B
dU:
	xE = *(*int64)(unsafe.Add(a, uint32(E)+8))
	dg = xE
	goto B
am:
	p6 = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(p6)
	he = -1
	xG = *(*int64)(unsafe.Add(a, uint32(E)))
	dV = bX
	hf = dS
	dW = 1
	dX = dU
	hg = dT
	hh = dR
	fW = nq
	fX = xG
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hh != 0 {
		aK = dV
		dY = E
		de = fW
		df = fX
		dZ = 1
		goto an
	}
	if dX == 1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = dX | 1
	xI = *(*int64)(unsafe.Add(a, uint32(aw)))
	p7 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aK = p7
	dY = E + 8
	de = xI
	df = fX
	dZ = 0
an:
	d0 = (hf + dW) & int32(int64(he<<(uint(hc)%32))^int64(he))
	d1 = aK + d0<<2
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d1
	if aK != 0 {
		goto dX
	}
	hi = 0
dY:
	hj = aK + hi<<2 + d0<<4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = hj
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 != 0 {
		goto dZ
	}
	hk = dY
d0:
	*(*int64)(unsafe.Add(a, uint32(E))) = df
	xJ = *(*int64)(unsafe.Add(a, uint32(hk)))
	dg = xJ
	goto B
dW:
	xH = *(*int64)(unsafe.Add(a, uint32(E)+8))
	aK = dV
	dY = E
	de = fW
	df = xH
	dZ = 1
	goto an
dX:
	hi = int32(1) << (uint(32-base.I32_wrap_i64(de)&255) % 32)
	goto dY
ao:
	dV = aK
	hf = d0
	dW = dW + 1
	dX = d2
	hg = d1
	hh = dZ
	fW = de
	fX = df
	goto dV
dZ:
	if d2&-2 != bW {
		goto ao
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if dQ != p8 {
		goto ao
	}
	hk = E + 8
	goto d0
dO:
	hn = hm
	a0 = aw + 8
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if p9 == dQ {
		goto d2
	}
	hp = 16
	hq = hn - hp
	if hq != 0 {
		hn = hq
		a0 = a0 + hp
		goto d1
	}
	goto dP
d2:
	qa = 257
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(qa)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a0
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ho
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(x))) = ho
	goto aj
dR:
	ht = 0
	d5 = ht
	d6 = d3
	d7 = ht
	goto A
dS:
	hu = d4
	goto dT
dQ:
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(av)+29)))
	if qe == 0 {
		goto ak
	}
	d9 = d8
	goto al
da:
	hx = 1
	*(*int32)(unsafe.Add(a, uint32(a1)+756)) = hw - hx
	qj = *(*int32)(unsafe.Add(a, uint32(a1)+752))
	hy = (qj + hx) & 3
	*(*int32)(unsafe.Add(a, uint32(a1)+752)) = hy
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(a1+hy<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+87)) = uint8(hz)
	hA = hz
	goto db
dc:
	if uint32(ea) <= 125 {
		goto d3
	}
	hB = 8573029
d4:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = hB
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8512641
	m.StepsLeft = b - 1
	Fn11114(m, j, 224, h+32, 1)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto a
d3:
	qm = *(*int32)(unsafe.Add(a, uint32(ea<<2)+uint32(_consts[0])))
	hB = qm
	goto d4
dd:
	qp = *(*int32)(unsafe.Add(a, uint32(ag)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+292))
	qr = 1
	*(*uint8)(unsafe.Add(a, uint32(qq)+88)) = uint8(qr)
	goto de
df:
	ed = ec
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = 8
	hF = *(*int32)(unsafe.Add(a, uint32(ed+hE)))
	if hF != hE {
		goto d6
	}
d7:
	hG = ed + 24
	if uint32(hG) < uint32(ec+hD*24) {
		ed = hG
		goto d5
	}
	qt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ee = qt
	goto dg
d6:
	m.StepsLeft = b - 1
	Fn1062(m, hF)
	a = m.M
	b = m.StepsLeft
	goto d7
dh:
	m.StepsLeft = b - 1
	Fn1062(m, ee)
	a = m.M
	b = m.StepsLeft
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 24
	hI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if hI == 0 {
		goto ae
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hK = 24
	ai = hK
	J = hJ
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qw = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = qx
	qy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = qy
	qz = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = qz
	hL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hL == 8 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 8
ap:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+20)))
	*(*uint8)(unsafe.Add(a, uint32(ai)+20)) = uint8(qA)
	hQ = 24
	hR = J + hQ
	if uint32(hR) < uint32(hJ+hI*hK) {
		ai = ai + hQ
		J = hR
		goto d8
	}
	goto ae
d9:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 8
	hM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if hM == 0 {
		goto ap
	}
	hN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ef = hN
	eg = 8
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xK = *(*int64)(unsafe.Add(a, uint32(ef)))
	*(*int64)(unsafe.Add(a, uint32(eg))) = xK
	hO = 8
	hP = ef + hO
	if uint32(hP) < uint32(hN+hM<<3) {
		ef = hP
		eg = eg + hO
		goto ea
	}
	goto ap
dk:
	m.StepsLeft = b - 1
	Fn1062(m, hS)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 28
	hU = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if hU == 0 {
		goto af
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)+80))
	hW = 28
	aj = hV
	ak = hW
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = qD
	hX = 4
	qE = *(*int32)(unsafe.Add(a, uint32(aj+hX)))
	*(*int32)(unsafe.Add(a, uint32(ak+hX))) = qE
	hY = 8
	qF = *(*int32)(unsafe.Add(a, uint32(aj+hY)))
	*(*int32)(unsafe.Add(a, uint32(ak+hY))) = qF
	hZ = 12
	qG = *(*int32)(unsafe.Add(a, uint32(aj+hZ)))
	*(*int32)(unsafe.Add(a, uint32(ak+hZ))) = qG
	h0 = 16
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(aj+h0))))
	*(*uint8)(unsafe.Add(a, uint32(ak+h0))) = uint8(qH)
	h1 = 20
	qI = *(*int32)(unsafe.Add(a, uint32(aj+h1)))
	*(*int32)(unsafe.Add(a, uint32(ak+h1))) = qI
	h2 = 24
	qJ = *(*int32)(unsafe.Add(a, uint32(aj+h2)))
	*(*int32)(unsafe.Add(a, uint32(ak+h2))) = qJ
	h3 = 28
	h4 = aj + h3
	if uint32(h4) < uint32(hV+hU*hW) {
		aj = h4
		ak = ak + h3
		goto eb
	}
	goto af
ec:
	rC = m.G0
	ca = rC - 16
	m.G0 = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(ca))) = b6
	m.StepsLeft = b - 1
	rD = Fn10873(m, 8584077, ca)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = rD
	base.Wasm_trap_unreachable()
	for {
	}
d:
	rA = *(*int32)(unsafe.Add(a, uint32(q)))
	rB = 1
	*(*uint8)(unsafe.Add(a, uint32(rA)+73)) = uint8(rB)
	eo = 0
	goto ag
dn:
	qL = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	qM = Fn1745(m, i+28, h5-qL)
	a = m.M
	b = m.StepsLeft
	if qM == 0 {
		goto d
	}
	goto do
dp:
	bY = int32(1) << (uint(32-qN) % 32)
	goto dq
dr:
	b0 = aC
	a4 = eh
	goto y
dt:
	qQ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	h7 = b0
	aL = a4
	h8 = qQ
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b1 = qR + h8*28
	qS = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	*(*int32)(unsafe.Add(a, uint32(b1)+24)) = qS
	xL = *(*int64)(unsafe.Add(a, uint32(aL)+20))
	*(*int64)(unsafe.Add(a, uint32(b1)+16)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(aL)+12))
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(aL)+4))
	*(*int64)(unsafe.Add(a, uint32(b1))) = xN
	qT = *(*int32)(unsafe.Add(a, uint32(i)+32))
	h9 = qT + 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = h9
	b2 = h7 + 4
	a5 = aL + 32
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bZ) <= uint32(a5) {
		goto ef
	}
	qU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(qU) < 2 {
		b2 = b2 + 4
		a5 = a5 + 32
		goto ee
	}
ef:
	if a5 != bZ {
		h7 = b2
		aL = a5
		h8 = h9
		goto ed
	}
	goto du
dw:
	qW = *(*int32)(unsafe.Add(a, uint32(q)+116))
	if qW == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+112))
	ie = -2
	ei = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ig = ei * -1640531527
	if uint32(ig) <= 1 {
		goto eg
	}
	b3 = ig & ie
eh:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(q)+104)))
	ej = int32(uint32(b3) >> (uint(ih) % 32))
	ek = *(*int32)(unsafe.Add(a, uint32(a6+ej<<2)))
	if ek == 0 {
		goto m
	}
	ii = 32 - ih
	if a6 != 0 {
		goto ei
	}
	ij = 0
ej:
	ik = a6 + ij<<2
	if b3 == ek&-2 {
		goto ek
	}
el:
	im = -1
	in = int32(int64(im<<(uint(ii)%32)) ^ int64(im))
	io = in & (ej + 1)
	ip = *(*int32)(unsafe.Add(a, uint32(a6+io<<2)))
	if ip == 0 {
		goto m
	}
	el = 2
	em = ip
	en = io
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == em&-2 {
		goto en
	}
eo:
	ir = (el + en) & in
	is = *(*int32)(unsafe.Add(a, uint32(a6+ir<<2)))
	if is != 0 {
		el = el + 1
		em = is
		en = ir
		goto em
	}
m:
	iu = *(*int32)(unsafe.Add(a, uint32(i)+44))
	qZ = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if iu == qZ {
		goto ep
	}
	iv = iu
eq:
	q2 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	b5 = q2 + iv*28
	q3 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b5)+24)) = q3
	xO = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b5)+16)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = xQ
	q4 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = q4 + 1
	goto k
er:
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(iw) <= uint32(b6) {
		goto ec
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(q5+b6*24)+20)))
	if q6 == 0 {
		goto es
	}
	rd = *(*int32)(unsafe.Add(a, uint32(p)+24))
	re = *(*int32)(unsafe.Add(a, uint32(p)+20))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+20)))
	rg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	rh = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(i)+56))
	ri = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if iz == ri {
		goto et
	}
	iA = iz
eu:
	rl = *(*int32)(unsafe.Add(a, uint32(i)+52))
	aD = rl + iA*28
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = rd
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = re
	*(*uint8)(unsafe.Add(a, uint32(aD)+16)) = uint8(rf)
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = rg
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = rh
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = b6
	rm = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = rm + 1
	goto k
eg:
	b3 = ie
	goto eh
ei:
	ij = int32(1) << (uint(ii) % 32)
	goto ej
aq:
	if 1 < uint32(it) {
		goto er
	}
	goto m
ek:
	il = ik + ej<<5
	qX = *(*int32)(unsafe.Add(a, uint32(il)))
	if ei == qX {
		it = ek
		b4 = il
		goto aq
	}
	goto el
en:
	iq = ik + en<<5
	qY = *(*int32)(unsafe.Add(a, uint32(iq)))
	if ei == qY {
		it = em
		b4 = iq
		goto aq
	}
	goto eo
ep:
	m.StepsLeft = b - 1
	q0 = Fn1745(m, ic, 1)
	a = m.M
	b = m.StepsLeft
	if q0 == 0 {
		goto d
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	iv = q1
	goto eq
es:
	ix = *(*int32)(unsafe.Add(a, uint32(i)+44))
	q7 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if ix == q7 {
		goto ev
	}
	iy = ix
ew:
	ra = *(*int32)(unsafe.Add(a, uint32(i)+40))
	b7 = ra + iy*28
	rb = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = rb
	xR = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = xT
	rc = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = rc + 1
	goto k
ev:
	m.StepsLeft = b - 1
	q8 = Fn1745(m, ic, 1)
	a = m.M
	b = m.StepsLeft
	if q8 == 0 {
		goto d
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	iy = q9
	goto ew
et:
	m.StepsLeft = b - 1
	rj = Fn1745(m, id, 1)
	a = m.M
	b = m.StepsLeft
	if rj == 0 {
		goto d
	}
	rk = *(*int32)(unsafe.Add(a, uint32(i)+56))
	iA = rk
	goto eu
dx:
	iB = *(*int32)(unsafe.Add(a, uint32(i)+68))
	ro = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if iB == ro {
		goto ex
	}
	iC = iB
ey:
	rr = *(*int32)(unsafe.Add(a, uint32(i)+64))
	b8 = rr + iC*28
	rs = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b8)+24)) = rs
	xU = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b8)+16)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = xW
	rt = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = rt + 1
	goto k
ex:
	m.StepsLeft = b - 1
	rp = Fn1745(m, i - -64, 1)
	a = m.M
	b = m.StepsLeft
	if rp == 0 {
		goto d
	}
	rq = *(*int32)(unsafe.Add(a, uint32(i)+68))
	iC = rq
	goto ey
dy:
	m.StepsLeft = b - 1
	rv = Fn1745(m, id, 1)
	a = m.M
	b = m.StepsLeft
	if rv == 0 {
		goto d
	}
	rw = *(*int32)(unsafe.Add(a, uint32(i)+56))
	iE = rw
	goto dz
dA:
	rF = *(*int32)(unsafe.Add(a, uint32(iG)+40))
	ep = rF + 4
	iI = iH * 28
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = h + 60
	rG = *(*int32)(unsafe.Add(a, uint32(f)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(ep)))
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(rG)+12))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+392)))
	if rH != 0 {
		goto eA
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if i0 != 0 {
		goto eB
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	nr = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = nr
	*(*int64)(unsafe.Add(a, uint32(F))) = nr
	rN = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(rN)
ar:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+80)))
	if rO == 1 {
		goto eD
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if rQ == 0 {
		goto as
	}
	rR = *(*int32)(unsafe.Add(a, uint32(h)+72))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	if 1 < uint32(rS) {
		goto at
	}
as:
	rT = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	eD = Fn3183(m, rT+240, a7)
	a = m.M
	b = m.StepsLeft
	if eD == 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eD
	m.StepsLeft = b - 1
	Fn11114(m, j, 654, h+16, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	A = ah
	goto a
eA:
	rI = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if rI == 0 {
		a9 = aM
		ba = aM
		bb = aM
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	iK = 32 - iJ
	if a8 != 0 {
		goto eF
	}
	iL = 0
eG:
	eq = a8 + iL<<2
	iM = -2
	iN = a7 * -1640531527
	if uint32(iN) <= 1 {
		goto eH
	}
	cb = iN & iM
eI:
	er = int32(uint32(cb) >> (uint(iJ) % 32))
	es = eq + er<<4
	et = a8 + er<<2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if eu == 0 {
		a9 = es
		ba = et
		bb = aM
		goto n
	}
	if cb == eu&-2 {
		goto eJ
	}
eK:
	iO = -1
	iP = int32(int64(iO<<(uint(iK)%32)) ^ int64(iO))
	ev = iP & (er + 1)
	iQ = eq + ev<<4
	ew = a8 + ev<<2
	iR = *(*int32)(unsafe.Add(a, uint32(ew)))
	if iR == 0 {
		a9 = iQ
		ba = ew
		bb = aM
		goto n
	}
	iS = ev
	ex = iQ
	ey = 2
	ez = iR
	iT = ew
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb == ez&-2 {
		goto eM
	}
eN:
	eA = (iS + ey) & iP
	iU = eq + eA<<4
	eB = a8 + eA<<2
	iV = *(*int32)(unsafe.Add(a, uint32(eB)))
	if iV != 0 {
		iS = eA
		ex = iU
		ey = ey + 1
		ez = iV
		iT = eB
		goto eL
	}
	a9 = iU
	ba = eB
	bb = aM
n:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	goto ar
eF:
	iL = int32(1) << (uint(iK) % 32)
	goto eG
eH:
	cb = iM
	goto eI
au:
	if 1 < uint32(iW) {
		goto eO
	}
	iY = 0
eP:
	a9 = eC
	ba = iX
	bb = iY
	goto n
eJ:
	rJ = *(*int32)(unsafe.Add(a, uint32(es)))
	if a7 == rJ {
		eC = es
		iW = eu
		iX = et
		goto au
	}
	goto eK
eM:
	rK = *(*int32)(unsafe.Add(a, uint32(ex)))
	if a7 == rK {
		eC = ex
		iW = ez
		iX = iT
		goto au
	}
	goto eN
eO:
	iY = eC
	goto eP
eB:
	bc = aN + 8
	i1 = i0 << 4
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if rL == a7 {
		goto eR
	}
	i2 = 16
	i3 = i1 - i2
	if i3 != 0 {
		bc = bc + i2
		i1 = i3
		goto eQ
	}
	goto eC
eR:
	rM = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(rM)
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto ar
at:
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	rW = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if i4 != 0 {
		goto eS
	}
	i5 = rW
eT:
	rX = 1
	*(*uint8)(unsafe.Add(a, uint32(i5)+13)) = uint8(rX)
	i6 = 28
	i7 = iI - i6
	if i7 != 0 {
		ep = ep + i6
		iI = i7
		goto ez
	}
	goto dB
eD:
	rP = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if rP == 0 {
		goto as
	}
	goto at
eE:
	rU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rV = 1
	*(*uint8)(unsafe.Add(a, uint32(rU)+73)) = uint8(rV)
	A = ah
	goto a
eS:
	i5 = i4
	goto eT
dC:
	rZ = 1
	*(*uint8)(unsafe.Add(a, uint32(eE)+76)) = uint8(rZ)
	A = ah
	goto a
dD:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+92)))
	eI = base.B2i32(cd+60 == cc) & base.B2i32(r9 != 0)
	goto dE
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if jk == 0 {
		goto eU
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	sv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aQ != sv {
		goto eV
	}
eW:
	sw = *(*int32)(unsafe.Add(a, uint32(e)+48))
	sx = *(*int32)(unsafe.Add(a, uint32(e)+88))
	sy = *(*int32)(unsafe.Add(a, uint32(e)+128))
	sz = *(*int32)(unsafe.Add(a, uint32(e)+168))
	sA = *(*int32)(unsafe.Add(a, uint32(e)+208))
	eK = sw + (sx + (sy + (sz + sA)))
	if eK != 0 {
		goto eX
	}
	kV = 0
eY:
	kW = 0
	*(*uint16)(unsafe.Add(a, uint32(aE)+5)) = uint16(kW)
	tp = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+4)) = uint8(tp)
	*(*int32)(unsafe.Add(a, uint32(aE))) = kV
	*(*uint8)(unsafe.Add(a, uint32(aE)+7)) = uint8(kW)
av:
	lk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if je != lk {
		goto eZ
	}
e0:
	ll = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if jd != ll {
		goto e1
	}
e2:
	lm = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if jc != lm {
		goto e3
	}
e4:
	ln = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if jb != ln {
		goto e5
	}
e6:
	lo = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if ja != lo {
		goto e7
	}
e8:
	m.G0 = e + 240
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	if vr == 0 {
		A = ah
		goto a
	}
	vs = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(bM)+36)) = vs
	A = au
	goto a
dF:
	aF = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if aF != 0 {
		goto e9
	}
	ce = 0
fa:
	cf = aF + ce<<2
	jh = cf + ce<<4
	ji = 0
	if aF == ji {
		cg = ji
		ch = cf
		goto C
	}
	sb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1 < uint32(sb) {
		goto fb
	}
	be = ce<<2 + aF + 16
	bf = aF + 4
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(jh) <= uint32(be) {
		cg = bf
		ch = be
		goto C
	}
	sc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(sc) < 2 {
		be = be + 16
		bf = bf + 4
		goto fc
	}
	cg = bf
	ch = be
C:
	*(*int64)(unsafe.Add(a, uint32(d)+17)) = 0
	sd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(sd)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jh
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+25)) = 0
	goto dG
e9:
	ce = int32(1) << (uint(32-sa) % 32)
	goto fa
fb:
	cg = aF
	ch = cf
	goto C
l:
	goto e
dL:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	goto fd
dH:
	sg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	sh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if sg != sh {
		goto dJ
	}
	goto l
dK:
	sm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = sm + 16
	ci = cj
	goto z
fe:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605124
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	goto av
o:
	if bi != 0 {
		goto fh
	}
	kZ = cr
fi:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+12)))
	switch tu {
	case 0, 1, 2, 17, 18, 19:
		goto fe
	case 3, 10, 11, 14:
		goto fj
	case 4, 8, 12, 13, 15, 16:
		goto fk
	case 5:
		goto fl
	case 6, 7:
		goto fm
	case 9:
		goto fn
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if bg != 0 {
		goto fo
	}
	kX = cq
fp:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+12)))
	if 19 < uint32(kY) {
		goto ff
	}
	if kY != 9 {
		goto fq
	}
	fm = bh
fr:
	if jk != 0 {
		goto fs
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ts != 0 {
		goto ft
	}
	goto x
eV:
	fk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eG|eH&4096 != 0 {
		goto fu
	}
	fl = 0
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+13)))
	if tq == fl {
		bi = fl
		cr = aQ
		ay = fk
		goto o
	}
	bg = fl
	cq = aQ
	bh = fk
	goto p
eU:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ss == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	st = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == st {
		goto eW
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eG|eH&4096 != 0 {
		goto fv
	}
	jl = 0
	su = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+13)))
	if su != 1 {
		bi = aP
		cr = jl
		ay = eJ
		goto o
	}
	bg = aP
	cq = jl
	bh = eJ
	goto p
fv:
	bg = aP
	cq = 0
	bh = eJ
	goto p
eX:
	eL = eK << 2
	cm = eL + 24
	sB = *(*int32)(unsafe.Add(a, uint32(eF)+40))
	if uint32(sB) < uint32(cm) {
		goto fw
	}
	cn = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if cn == 0 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	eN = (0-eM)&7 + eM
	eO = eN + cm
	sD = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if base.B2i32(uint32(sD) < uint32(eO))|base.B2i32(uint32(eO) < uint32(eM)) != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = eO
	if eN != 0 {
		P = eN
		goto ax
	}
aw:
	m.StepsLeft = b - 1
	sE = Fn2611(m, jf, cm)
	a = m.M
	b = m.StepsLeft
	eP = sE
fx:
	if eP != 0 {
		P = eP
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	sF = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+73)) = uint8(sF)
	goto av
ax:
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = fY
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = fY
	*(*int64)(unsafe.Add(a, uint32(P))) = fY
	ax = P + 24
	if eL != 0 {
		goto fy
	}
fz:
	jm = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if jm == 0 {
		aR = ax
		goto ay
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+204))
	jn = jm << 2
	eR = jn - 4
	jo = 28
	if eR&jo != jo {
		goto fA
	}
	ju = eQ
	eU = ax
fB:
	if uint32(eR) < 28 {
		aR = eU
		goto ay
	}
	V = ju
	W = eU
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = sH
	jv = 4
	sI = *(*int32)(unsafe.Add(a, uint32(V+jv)))
	*(*int32)(unsafe.Add(a, uint32(W+jv))) = sI
	jw = 8
	sJ = *(*int32)(unsafe.Add(a, uint32(V+jw)))
	*(*int32)(unsafe.Add(a, uint32(W+jw))) = sJ
	jx = 12
	sK = *(*int32)(unsafe.Add(a, uint32(V+jx)))
	*(*int32)(unsafe.Add(a, uint32(W+jx))) = sK
	jy = 16
	sL = *(*int32)(unsafe.Add(a, uint32(V+jy)))
	*(*int32)(unsafe.Add(a, uint32(W+jy))) = sL
	jz = 20
	sM = *(*int32)(unsafe.Add(a, uint32(V+jz)))
	*(*int32)(unsafe.Add(a, uint32(W+jz))) = sM
	jA = 24
	sN = *(*int32)(unsafe.Add(a, uint32(V+jA)))
	*(*int32)(unsafe.Add(a, uint32(W+jA))) = sN
	jB = 28
	sO = *(*int32)(unsafe.Add(a, uint32(V+jB)))
	*(*int32)(unsafe.Add(a, uint32(W+jB))) = sO
	jC = 32
	jD = W + jC
	jE = V + jC
	if jE != eQ+jn {
		V = jE
		W = jD
		goto fC
	}
	aR = jD
ay:
	jF = int32(uint32(aR-ax) >> 2)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if jG != 0 {
		goto fD
	}
	e1 = jF
	co = aR
fE:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = e1
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if jZ != 0 {
		goto fF
	}
	e8 = e1
	cp = co
fG:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = e8
	ki = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ki != 0 {
		goto fH
	}
	ff = cp
	kB = e8
fI:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if kC == 0 {
		goto az
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	kD = kC << 2
	fh = kD - 4
	kE = 28
	if fh&kE == kE {
		goto fJ
	}
	fi = fg
	fj = ff
	kF = 0 - (int32(uint32(fh)>>2)+1)&7
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tg = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = tg
	kG = 4
	kH = fj + kG
	kI = fi + kG
	kJ = kF + 1
	if kJ != 0 {
		fi = kI
		fj = kH
		kF = kJ
		goto fK
	}
	kK = kI
	kL = kH
fL:
	if uint32(fh) < 28 {
		goto az
	}
	ad = kK
	ae = kL
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	th = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = th
	kM = 4
	ti = *(*int32)(unsafe.Add(a, uint32(ad+kM)))
	*(*int32)(unsafe.Add(a, uint32(ae+kM))) = ti
	kN = 8
	tj = *(*int32)(unsafe.Add(a, uint32(ad+kN)))
	*(*int32)(unsafe.Add(a, uint32(ae+kN))) = tj
	kO = 12
	tk = *(*int32)(unsafe.Add(a, uint32(ad+kO)))
	*(*int32)(unsafe.Add(a, uint32(ae+kO))) = tk
	kP = 16
	tl = *(*int32)(unsafe.Add(a, uint32(ad+kP)))
	*(*int32)(unsafe.Add(a, uint32(ae+kP))) = tl
	kQ = 20
	tm = *(*int32)(unsafe.Add(a, uint32(ad+kQ)))
	*(*int32)(unsafe.Add(a, uint32(ae+kQ))) = tm
	kR = 24
	tn = *(*int32)(unsafe.Add(a, uint32(ad+kR)))
	*(*int32)(unsafe.Add(a, uint32(ae+kR))) = tn
	kS = 28
	to = *(*int32)(unsafe.Add(a, uint32(ad+kS)))
	*(*int32)(unsafe.Add(a, uint32(ae+kS))) = to
	kT = 32
	kU = ad + kT
	if kU != fg+kD {
		ad = kU
		ae = ae + kT
		goto fM
	}
az:
	*(*int32)(unsafe.Add(a, uint32(P))) = eK
	kV = P
	goto eY
fw:
	m.StepsLeft = b - 1
	sC = Fn2612(m, jf, cm)
	a = m.M
	b = m.StepsLeft
	eP = sC
	goto fx
fy:
	base.MemoryFill(m, ax, int32(0), eL)
	goto fz
fA:
	eS = eQ
	eT = ax
	jp = 0 - (int32(uint32(eR)>>2)+1)&7
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = sG
	jq = 4
	jr = eT + jq
	js = eS + jq
	jt = jp + 1
	if jt != 0 {
		eS = js
		eT = jr
		jp = jt
		goto fN
	}
	ju = js
	eU = jr
	goto fB
fD:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+164))
	jH = jG << 2
	eW = jH - 4
	jI = 28
	if eW&jI == jI {
		goto fO
	}
	eX = eV
	eY = aR
	jJ = 0 - (int32(uint32(eW)>>2)+1)&7
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = sP
	jK = 4
	jL = eY + jK
	jM = eX + jK
	jN = jJ + 1
	if jN != 0 {
		eX = jM
		eY = jL
		jJ = jN
		goto fP
	}
	jO = jM
	eZ = jL
fQ:
	if 28 <= uint32(eW) {
		goto fR
	}
	e0 = eZ
fS:
	e1 = int32(uint32(e0-ax) >> 2)
	co = e0
	goto fE
fO:
	jO = eV
	eZ = aR
	goto fQ
fR:
	X = jO
	Y = eZ
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = sQ
	jP = 4
	sR = *(*int32)(unsafe.Add(a, uint32(X+jP)))
	*(*int32)(unsafe.Add(a, uint32(Y+jP))) = sR
	jQ = 8
	sS = *(*int32)(unsafe.Add(a, uint32(X+jQ)))
	*(*int32)(unsafe.Add(a, uint32(Y+jQ))) = sS
	jR = 12
	sT = *(*int32)(unsafe.Add(a, uint32(X+jR)))
	*(*int32)(unsafe.Add(a, uint32(Y+jR))) = sT
	jS = 16
	sU = *(*int32)(unsafe.Add(a, uint32(X+jS)))
	*(*int32)(unsafe.Add(a, uint32(Y+jS))) = sU
	jT = 20
	sV = *(*int32)(unsafe.Add(a, uint32(X+jT)))
	*(*int32)(unsafe.Add(a, uint32(Y+jT))) = sV
	jU = 24
	sW = *(*int32)(unsafe.Add(a, uint32(X+jU)))
	*(*int32)(unsafe.Add(a, uint32(Y+jU))) = sW
	jV = 28
	sX = *(*int32)(unsafe.Add(a, uint32(X+jV)))
	*(*int32)(unsafe.Add(a, uint32(Y+jV))) = sX
	jW = 32
	jX = Y + jW
	jY = X + jW
	if jY != eV+jH {
		X = jY
		Y = jX
		goto fT
	}
	e0 = jX
	goto fS
fF:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+124))
	j0 = jZ << 2
	e3 = j0 - 4
	j1 = 28
	if e3&j1 == j1 {
		goto fU
	}
	e4 = e2
	e5 = co
	j2 = 0 - (int32(uint32(e3)>>2)+1)&7
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sY = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = sY
	j3 = 4
	j4 = e5 + j3
	j5 = e4 + j3
	j6 = j2 + 1
	if j6 != 0 {
		e4 = j5
		e5 = j4
		j2 = j6
		goto fV
	}
	j7 = j5
	e6 = j4
fW:
	if 28 <= uint32(e3) {
		goto fX
	}
	e7 = e6
fY:
	e8 = int32(uint32(e7-ax) >> 2)
	cp = e7
	goto fG
fU:
	j7 = e2
	e6 = co
	goto fW
fX:
	Z = j7
	aa = e6
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = sZ
	j8 = 4
	s0 = *(*int32)(unsafe.Add(a, uint32(Z+j8)))
	*(*int32)(unsafe.Add(a, uint32(aa+j8))) = s0
	j9 = 8
	s1 = *(*int32)(unsafe.Add(a, uint32(Z+j9)))
	*(*int32)(unsafe.Add(a, uint32(aa+j9))) = s1
	ka = 12
	s2 = *(*int32)(unsafe.Add(a, uint32(Z+ka)))
	*(*int32)(unsafe.Add(a, uint32(aa+ka))) = s2
	kb = 16
	s3 = *(*int32)(unsafe.Add(a, uint32(Z+kb)))
	*(*int32)(unsafe.Add(a, uint32(aa+kb))) = s3
	kc = 20
	s4 = *(*int32)(unsafe.Add(a, uint32(Z+kc)))
	*(*int32)(unsafe.Add(a, uint32(aa+kc))) = s4
	kd = 24
	s5 = *(*int32)(unsafe.Add(a, uint32(Z+kd)))
	*(*int32)(unsafe.Add(a, uint32(aa+kd))) = s5
	ke = 28
	s6 = *(*int32)(unsafe.Add(a, uint32(Z+ke)))
	*(*int32)(unsafe.Add(a, uint32(aa+ke))) = s6
	kf = 32
	kg = aa + kf
	kh = Z + kf
	if kh != e2+j0 {
		Z = kh
		aa = kg
		goto fZ
	}
	e7 = kg
	goto fY
fH:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	kj = ki << 2
	fa = kj - 4
	kk = 28
	if fa&kk == kk {
		goto f0
	}
	fb = e9
	fc = cp
	kl = 0 - (int32(uint32(fa)>>2)+1)&7
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = s7
	km = 4
	kn = fc + km
	ko = fb + km
	kp = kl + 1
	if kp != 0 {
		fb = ko
		fc = kn
		kl = kp
		goto f1
	}
	kq = ko
	fd = kn
f2:
	if 28 <= uint32(fa) {
		goto f3
	}
	fe = fd
f4:
	ff = fe
	kB = int32(uint32(fe-ax) >> 2)
	goto fI
f0:
	kq = e9
	fd = cp
	goto f2
f3:
	ab = kq
	ac = fd
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = s8
	kr = 4
	s9 = *(*int32)(unsafe.Add(a, uint32(ab+kr)))
	*(*int32)(unsafe.Add(a, uint32(ac+kr))) = s9
	ks = 8
	ta = *(*int32)(unsafe.Add(a, uint32(ab+ks)))
	*(*int32)(unsafe.Add(a, uint32(ac+ks))) = ta
	kt = 12
	tb = *(*int32)(unsafe.Add(a, uint32(ab+kt)))
	*(*int32)(unsafe.Add(a, uint32(ac+kt))) = tb
	ku = 16
	tc = *(*int32)(unsafe.Add(a, uint32(ab+ku)))
	*(*int32)(unsafe.Add(a, uint32(ac+ku))) = tc
	kv = 20
	td = *(*int32)(unsafe.Add(a, uint32(ab+kv)))
	*(*int32)(unsafe.Add(a, uint32(ac+kv))) = td
	kw = 24
	te = *(*int32)(unsafe.Add(a, uint32(ab+kw)))
	*(*int32)(unsafe.Add(a, uint32(ac+kw))) = te
	kx = 28
	tf = *(*int32)(unsafe.Add(a, uint32(ab+kx)))
	*(*int32)(unsafe.Add(a, uint32(ac+kx))) = tf
	ky = 32
	kz = ac + ky
	kA = ab + ky
	if kA != e9+kj {
		ab = kA
		ac = kz
		goto f5
	}
	fe = kz
	goto f4
fJ:
	kK = fg
	kL = ff
	goto fL
fu:
	bg = 0
	cq = aQ
	bh = fk
	goto p
fo:
	kX = bg
	goto fp
fq:
	fm = bh | 1073741824
	goto fr
fs:
	tr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = 0
	cr = tr
	ay = fm
	goto o
ft:
	tt = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = tt
	cr = 0
	ay = fm
	goto o
f:
	goto fg
fm:
	lg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	u3 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if lg == u3 {
		goto f6
	}
	lh = lg
f7:
	u6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(u6+lh<<2))) = ay
	u7 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	li = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u7 + li
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if lj == li {
		goto f8
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if u9 == 0 {
		goto D
	}
	va = *(*int32)(unsafe.Add(a, uint32(d)))
	vb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cQ = va + 16
	cR = vb + 4
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if uint32(vc) <= uint32(cQ) {
		goto aA
	}
	vd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if uint32(vd) < 2 {
		cQ = cQ + 16
		cR = cR + 4
		goto f9
	}
aA:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if ve != 0 {
		goto q
	}
	cS = lj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cS&1 != 0 {
		goto ga
	}
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if vh == 0 {
		goto D
	}
	vi = *(*int32)(unsafe.Add(a, uint32(d)))
	vj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if vi == vj {
		goto q
	}
gb:
	m.StepsLeft = b - 1
	vk = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if vk != 0 {
		goto q
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if cT == 1 {
		goto gc
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if vm == 0 {
		goto D
	}
	vn = *(*int32)(unsafe.Add(a, uint32(d)))
	vo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cU = vn + 16
	cV = vo + 4
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if uint32(vp) <= uint32(cU) {
		cS = cT
		goto E
	}
	vq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if uint32(vq) <= 1 {
		cU = cU + 16
		cV = cV + 4
		goto gd
	}
	cS = cT
	goto E
fl:
	lc = *(*int32)(unsafe.Add(a, uint32(e)+88))
	uF = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if lc == uF {
		goto ge
	}
	ld = lc
gf:
	uI = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(uI+ld<<2))) = ay
	uJ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	le = 1
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = uJ + le
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if lf == le {
		goto gg
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uL == 0 {
		goto F
	}
	uM = *(*int32)(unsafe.Add(a, uint32(d)))
	uN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = uM + 16
	cL = uN + 4
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if uint32(uO) <= uint32(cK) {
		goto aB
	}
	uP = *(*int32)(unsafe.Add(a, uint32(cL)))
	if uint32(uP) < 2 {
		cK = cK + 16
		cL = cL + 4
		goto gh
	}
aB:
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if uQ != 0 {
		goto r
	}
	cM = lf
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM&1 != 0 {
		goto gi
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uT == 0 {
		goto F
	}
	uU = *(*int32)(unsafe.Add(a, uint32(d)))
	uV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uU == uV {
		goto r
	}
gj:
	m.StepsLeft = b - 1
	uW = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if uW != 0 {
		goto r
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if cN == 1 {
		goto gk
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uY == 0 {
		goto F
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(d)))
	u0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cO = uZ + 16
	cP = u0 + 4
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if uint32(u1) <= uint32(cO) {
		cM = cN
		goto G
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if uint32(u2) <= 1 {
		cO = cO + 16
		cP = cP + 4
		goto gl
	}
	cM = cN
	goto G
fk:
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	uh = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if k8 == uh {
		goto gm
	}
	k9 = k8
gn:
	uk = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(uk+k9<<2))) = ay
	ul = *(*int32)(unsafe.Add(a, uint32(e)+128))
	la = 1
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ul + la
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if lb == la {
		goto gp
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if un == 0 {
		goto H
	}
	uo = *(*int32)(unsafe.Add(a, uint32(d)))
	up = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cE = uo + 16
	cF = up + 4
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	if uint32(uq) <= uint32(cE) {
		goto aC
	}
	ur = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(ur) < 2 {
		cE = cE + 16
		cF = cF + 4
		goto gq
	}
aC:
	us = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if us != 0 {
		goto s
	}
	cG = lb
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG&1 != 0 {
		goto gr
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uv == 0 {
		goto H
	}
	uw = *(*int32)(unsafe.Add(a, uint32(d)))
	ux = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uw == ux {
		goto s
	}
gs:
	m.StepsLeft = b - 1
	uy = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if uy != 0 {
		goto s
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if cH == 1 {
		goto gt
	}
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uA == 0 {
		goto H
	}
	uB = *(*int32)(unsafe.Add(a, uint32(d)))
	uC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cI = uB + 16
	cJ = uC + 4
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if uint32(uD) <= uint32(cI) {
		cG = cH
		goto I
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if uint32(uE) <= 1 {
		cI = cI + 16
		cJ = cJ + 4
		goto gu
	}
	cG = cH
	goto I
fj:
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+168))
	tT = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if k4 == tT {
		goto gv
	}
	k5 = k4
gw:
	tW = *(*int32)(unsafe.Add(a, uint32(e)+164))
	*(*int32)(unsafe.Add(a, uint32(tW+k5<<2))) = ay
	tX = *(*int32)(unsafe.Add(a, uint32(e)+168))
	k6 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = tX + k6
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if k7 == k6 {
		goto gx
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if tZ == 0 {
		goto J
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(d)))
	t1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = t0 + 16
	cz = t1 + 4
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if uint32(t2) <= uint32(cy) {
		goto aD
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if uint32(t3) < 2 {
		cy = cy + 16
		cz = cz + 4
		goto gy
	}
aD:
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if t4 != 0 {
		goto t
	}
	cA = k7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cA&1 != 0 {
		goto gz
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if t7 == 0 {
		goto J
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(d)))
	t9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t8 == t9 {
		goto t
	}
gA:
	m.StepsLeft = b - 1
	ua = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if ua != 0 {
		goto t
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if cB == 1 {
		goto gB
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uc == 0 {
		goto J
	}
	ud = *(*int32)(unsafe.Add(a, uint32(d)))
	ue = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cC = ud + 16
	cD = ue + 4
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if uint32(uf) <= uint32(cC) {
		cA = cB
		goto K
	}
	ug = *(*int32)(unsafe.Add(a, uint32(cD)))
	if uint32(ug) <= 1 {
		cC = cC + 16
		cD = cD + 4
		goto gC
	}
	cA = cB
	goto K
fn:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+208))
	tv = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if k0 == tv {
		goto gD
	}
	k1 = k0
gE:
	ty = *(*int32)(unsafe.Add(a, uint32(e)+204))
	*(*int32)(unsafe.Add(a, uint32(ty+k1<<2))) = ay
	tz = *(*int32)(unsafe.Add(a, uint32(e)+208))
	k2 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = tz + k2
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if k3 == k2 {
		goto gF
	}
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if tB == 0 {
		goto L
	}
	tC = *(*int32)(unsafe.Add(a, uint32(d)))
	tD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cs = tC + 16
	ct = tD + 4
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if uint32(tE) <= uint32(cs) {
		goto aE
	}
	tF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if uint32(tF) < 2 {
		cs = cs + 16
		ct = ct + 4
		goto gG
	}
aE:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if tG != 0 {
		goto u
	}
	cu = k3
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu&1 != 0 {
		goto gH
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if tJ == 0 {
		goto L
	}
	tK = *(*int32)(unsafe.Add(a, uint32(d)))
	tL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tK == tL {
		goto u
	}
gI:
	m.StepsLeft = b - 1
	tM = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if tM != 0 {
		goto u
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if cv == 1 {
		goto gJ
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if tO == 0 {
		goto L
	}
	tP = *(*int32)(unsafe.Add(a, uint32(d)))
	tQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cw = tP + 16
	cx = tQ + 4
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if uint32(tR) <= uint32(cw) {
		cu = cv
		goto M
	}
	tS = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(tS) <= 1 {
		cw = cw + 16
		cx = cx + 4
		goto gK
	}
	cu = cv
	goto M
fh:
	kZ = bi
	goto fi
gD:
	m.StepsLeft = b - 1
	tw = Fn2730(m, e+200, 1)
	a = m.M
	b = m.StepsLeft
	if tw == 0 {
		goto f
	}
	tx = *(*int32)(unsafe.Add(a, uint32(e)+208))
	k1 = tx
	goto gE
L:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	tA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = tA + 16
	goto aE
u:
	goto e
gH:
	tH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	tI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if tH != tI {
		goto gI
	}
	goto u
gJ:
	tN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = tN + 16
	cu = cv
	goto M
gv:
	m.StepsLeft = b - 1
	tU = Fn2730(m, e+160, 1)
	a = m.M
	b = m.StepsLeft
	if tU == 0 {
		goto f
	}
	tV = *(*int32)(unsafe.Add(a, uint32(e)+168))
	k5 = tV
	goto gw
J:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	tY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = tY + 16
	goto aD
t:
	goto e
gz:
	t5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t5 != t6 {
		goto gA
	}
	goto t
gB:
	ub = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ub + 16
	cA = cB
	goto K
gm:
	m.StepsLeft = b - 1
	ui = Fn2730(m, e+120, 1)
	a = m.M
	b = m.StepsLeft
	if ui == 0 {
		goto f
	}
	uj = *(*int32)(unsafe.Add(a, uint32(e)+128))
	k9 = uj
	goto gn
H:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	um = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = um + 16
	goto aC
s:
	goto e
gr:
	ut = *(*int32)(unsafe.Add(a, uint32(d)+20))
	uu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ut != uu {
		goto gs
	}
	goto s
gt:
	uz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = uz + 16
	cG = cH
	goto I
ge:
	m.StepsLeft = b - 1
	uG = Fn2730(m, e+80, 1)
	a = m.M
	b = m.StepsLeft
	if uG == 0 {
		goto f
	}
	uH = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ld = uH
	goto gf
F:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	uK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = uK + 16
	goto aB
r:
	goto e
gi:
	uR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	uS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uR != uS {
		goto gj
	}
	goto r
gk:
	uX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = uX + 16
	cM = cN
	goto G
f6:
	m.StepsLeft = b - 1
	u4 = Fn2730(m, e+40, 1)
	a = m.M
	b = m.StepsLeft
	if u4 == 0 {
		goto f
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	lh = u5
	goto f7
D:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	u8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u8 + 16
	goto aA
q:
	goto e
ga:
	vf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	vg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if vf != vg {
		goto gb
	}
	goto q
gc:
	vl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = vl + 16
	cS = cT
	goto E
eZ:
	m.StepsLeft = b - 1
	Fn1062(m, lk)
	a = m.M
	b = m.StepsLeft
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn1062(m, ll)
	a = m.M
	b = m.StepsLeft
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn1062(m, lm)
	a = m.M
	b = m.StepsLeft
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn1062(m, ln)
	a = m.M
	b = m.StepsLeft
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn1062(m, lo)
	a = m.M
	b = m.StepsLeft
	goto e8
c0:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+116))
	vx = *(*int32)(unsafe.Add(a, uint32(cW)+700))
	vy = *(*int32)(unsafe.Add(a, uint32(cW)+704))
	*(*int32)(unsafe.Add(a, uint32(vx+vy<<2))) = lq
	vz = *(*int32)(unsafe.Add(a, uint32(cW)+704))
	*(*int32)(unsafe.Add(a, uint32(cW)+704)) = vz + 1
	goto c1
c2:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	vA = *(*int32)(unsafe.Add(a, uint32(cX)+140))
	vB = *(*int32)(unsafe.Add(a, uint32(cX)+144))
	*(*int32)(unsafe.Add(a, uint32(vA+vB<<2))) = lr
	vC = *(*int32)(unsafe.Add(a, uint32(cX)+144))
	*(*int32)(unsafe.Add(a, uint32(cX)+144)) = vC + 1
	goto c3
bq:
	m.StepsLeft = b - 1
	Fn1062(m, lE)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	cY = *(*int32)(unsafe.Add(a, uint32(r)+108))
	vF = *(*int32)(unsafe.Add(a, uint32(cY)+420))
	vG = *(*int32)(unsafe.Add(a, uint32(cY)+424))
	*(*int32)(unsafe.Add(a, uint32(vF+vG<<2))) = lF
	vH = *(*int32)(unsafe.Add(a, uint32(cY)+424))
	*(*int32)(unsafe.Add(a, uint32(cY)+424)) = vH + 1
	goto bt
bu:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+100))
	vI = *(*int32)(unsafe.Add(a, uint32(cZ)+420))
	vJ = *(*int32)(unsafe.Add(a, uint32(cZ)+424))
	*(*int32)(unsafe.Add(a, uint32(vI+vJ<<2))) = lG
	vK = *(*int32)(unsafe.Add(a, uint32(cZ)+424))
	*(*int32)(unsafe.Add(a, uint32(cZ)+424)) = vK + 1
	goto bv
bw:
	lH = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if lH != 0 {
		goto gL
	}
gM:
	lI = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if lI != 0 {
		goto gN
	}
gO:
	vS = *(*int32)(unsafe.Add(a, uint32(r)+60))
	vT = *(*int32)(unsafe.Add(a, uint32(r)+64))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vT
	goto bx
gL:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+76))
	vM = *(*int32)(unsafe.Add(a, uint32(c0)+700))
	vN = *(*int32)(unsafe.Add(a, uint32(c0)+704))
	*(*int32)(unsafe.Add(a, uint32(vM+vN<<2))) = lH
	vO = *(*int32)(unsafe.Add(a, uint32(c0)+704))
	*(*int32)(unsafe.Add(a, uint32(c0)+704)) = vO + 1
	goto gM
gN:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+68))
	vP = *(*int32)(unsafe.Add(a, uint32(c1)+140))
	vQ = *(*int32)(unsafe.Add(a, uint32(c1)+144))
	*(*int32)(unsafe.Add(a, uint32(vP+vQ<<2))) = lI
	vR = *(*int32)(unsafe.Add(a, uint32(c1)+144))
	*(*int32)(unsafe.Add(a, uint32(c1)+144)) = vR + 1
	goto gO
by:
	lJ = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if lJ != 0 {
		goto gP
	}
gQ:
	lK = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if lK != 0 {
		goto gR
	}
gS:
	v1 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	v2 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(v1))) = v2
	goto bz
gP:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	vV = *(*int32)(unsafe.Add(a, uint32(c2)+700))
	vW = *(*int32)(unsafe.Add(a, uint32(c2)+704))
	*(*int32)(unsafe.Add(a, uint32(vV+vW<<2))) = lJ
	vX = *(*int32)(unsafe.Add(a, uint32(c2)+704))
	*(*int32)(unsafe.Add(a, uint32(c2)+704)) = vX + 1
	goto gQ
gR:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	vY = *(*int32)(unsafe.Add(a, uint32(c3)+140))
	vZ = *(*int32)(unsafe.Add(a, uint32(c3)+144))
	*(*int32)(unsafe.Add(a, uint32(vY+vZ<<2))) = lK
	v0 = *(*int32)(unsafe.Add(a, uint32(c3)+144))
	*(*int32)(unsafe.Add(a, uint32(c3)+144)) = v0 + 1
	goto gS
bA:
	lL = *(*int32)(unsafe.Add(a, uint32(H)+176))
	if lL != 4 {
		goto gT
	}
gU:
	lM = *(*int32)(unsafe.Add(a, uint32(H)+160))
	if lM != 0 {
		goto gV
	}
gW:
	lN = *(*int32)(unsafe.Add(a, uint32(H)+132))
	if lN != 28 {
		goto gX
	}
gY:
	lO = *(*int32)(unsafe.Add(a, uint32(H)+112))
	if lO != 0 {
		goto gZ
	}
g0:
	lP = *(*int32)(unsafe.Add(a, uint32(H)+80))
	if lP != 28 {
		goto g1
	}
g2:
	lQ = *(*int32)(unsafe.Add(a, uint32(H)+64))
	if lQ != 0 {
		goto g3
	}
g4:
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if c7 != 0 {
		goto g5
	}
g6:
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if lV != 0 {
		goto g7
	}
	fv = ft
g8:
	if fv != 24 {
		goto g9
	}
ha:
	C = g
	am = bv
	an = fq
	az = bw
	ao = bx
	goto c
gT:
	m.StepsLeft = b - 1
	Fn1062(m, lL)
	a = m.M
	b = m.StepsLeft
	goto gU
gV:
	m.StepsLeft = b - 1
	Fn1062(m, lM)
	a = m.M
	b = m.StepsLeft
	goto gW
gX:
	m.StepsLeft = b - 1
	Fn1062(m, lN)
	a = m.M
	b = m.StepsLeft
	goto gY
gZ:
	m.StepsLeft = b - 1
	Fn1062(m, lO)
	a = m.M
	b = m.StepsLeft
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn1062(m, lP)
	a = m.M
	b = m.StepsLeft
	goto g2
g3:
	m.StepsLeft = b - 1
	Fn1062(m, lQ)
	a = m.M
	b = m.StepsLeft
	goto g4
g5:
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	lR = int32(1) << (uint(32-v5) % 32)
	fr = c7
	fs = lR<<2 + c7 + 8
	lS = lR
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if uint32(v6) < 2 {
		goto aF
	}
	lT = *(*int32)(unsafe.Add(a, uint32(fs)))
	if lT == 8 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, lT)
	a = m.M
	b = m.StepsLeft
aF:
	lU = lS - 1
	if lU != 0 {
		fr = fr + 4
		fs = fs + 28
		lS = lU
		goto hb
	}
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	goto g6
g7:
	fu = ft
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = 8
	lX = *(*int32)(unsafe.Add(a, uint32(fu+lW)))
	if lX != lW {
		goto hd
	}
he:
	lY = fu + 24
	if uint32(lY) < uint32(ft+lV*24) {
		fu = lY
		goto hc
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fv = v7
	goto g8
hd:
	m.StepsLeft = b - 1
	Fn1062(m, lX)
	a = m.M
	b = m.StepsLeft
	goto he
g9:
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	goto ha
bB:
	m.StepsLeft = b - 1
	Fn1062(m, l3)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = 4
	l5 = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(g)+3612))
	if l6 == 0 {
		bz = l5
		goto h
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(g)+3608))
	fy = l7
	fz = 4
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wh = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = wh
	l8 = 4
	l9 = fy + l8
	if uint32(l9) < uint32(l7+l6<<2) {
		fy = l9
		fz = fz + l8
		goto hf
	}
	bz = l5
	goto h
bE:
	R = g + 2912
	ma = *(*int32)(unsafe.Add(a, uint32(R)+372))
	if ma != 0 {
		goto hg
	}
hh:
	mb = *(*int32)(unsafe.Add(a, uint32(R)+316))
	if mb != g+3240 {
		goto hi
	}
hj:
	mc = *(*int32)(unsafe.Add(a, uint32(R)+256))
	if mc != 4 {
		goto hk
	}
hl:
	md = *(*int32)(unsafe.Add(a, uint32(R)+240))
	if md != 4 {
		goto hm
	}
hn:
	me = *(*int32)(unsafe.Add(a, uint32(R)+224))
	if me != 4 {
		goto ho
	}
hp:
	mf = *(*int32)(unsafe.Add(a, uint32(R)+208))
	if mf != 16 {
		goto hq
	}
hr:
	mg = *(*int32)(unsafe.Add(a, uint32(R)+192))
	if mg != 16 {
		goto hs
	}
ht:
	mh = *(*int32)(unsafe.Add(a, uint32(R)+96))
	if mh != g+3020 {
		goto hu
	}
hv:
	mi = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if mi != g+2940 {
		goto hw
	}
hx:
	goto bF
hg:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+368))
	wj = *(*int32)(unsafe.Add(a, uint32(c8)+140))
	wk = *(*int32)(unsafe.Add(a, uint32(c8)+144))
	*(*int32)(unsafe.Add(a, uint32(wj+wk<<2))) = ma
	wl = *(*int32)(unsafe.Add(a, uint32(c8)+144))
	*(*int32)(unsafe.Add(a, uint32(c8)+144)) = wl + 1
	*(*int32)(unsafe.Add(a, uint32(R)+372)) = 0
	goto hh
hi:
	m.StepsLeft = b - 1
	Fn1062(m, mb)
	a = m.M
	b = m.StepsLeft
	goto hj
hk:
	m.StepsLeft = b - 1
	Fn1062(m, mc)
	a = m.M
	b = m.StepsLeft
	goto hl
hm:
	m.StepsLeft = b - 1
	Fn1062(m, md)
	a = m.M
	b = m.StepsLeft
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn1062(m, me)
	a = m.M
	b = m.StepsLeft
	goto hp
hq:
	m.StepsLeft = b - 1
	Fn1062(m, mf)
	a = m.M
	b = m.StepsLeft
	goto hr
hs:
	m.StepsLeft = b - 1
	Fn1062(m, mg)
	a = m.M
	b = m.StepsLeft
	goto ht
hu:
	m.StepsLeft = b - 1
	Fn1062(m, mh)
	a = m.M
	b = m.StepsLeft
	goto hv
hw:
	m.StepsLeft = b - 1
	Fn1062(m, mi)
	a = m.M
	b = m.StepsLeft
	goto hx
bG:
	m.StepsLeft = b - 1
	Fn1062(m, mj)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1062(m, mk)
	a = m.M
	b = m.StepsLeft
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1062(m, ml)
	a = m.M
	b = m.StepsLeft
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, mm)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, mn)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, mo)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+24)))
	mp = int32(1) << (uint(32-wm) % 32)
	fA = c9
	fB = mp<<2 + c9 + 8
	mq = mp
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wn = *(*int32)(unsafe.Add(a, uint32(fA)))
	if uint32(wn) < 2 {
		goto aG
	}
	mr = *(*int32)(unsafe.Add(a, uint32(fB)))
	if mr == 8 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, mr)
	a = m.M
	b = m.StepsLeft
aG:
	ms = mq - 1
	if ms != 0 {
		fA = fA + 4
		fB = fB + 28
		mq = ms
		goto hy
	}
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	fD = fC
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = 8
	mv = *(*int32)(unsafe.Add(a, uint32(fD+mu)))
	if mv != mu {
		goto hA
	}
hB:
	mw = fD + 24
	if uint32(mw) < uint32(fC+mt*24) {
		fD = mw
		goto hz
	}
	wo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fE = wo
	goto bV
hA:
	m.StepsLeft = b - 1
	Fn1062(m, mv)
	a = m.M
	b = m.StepsLeft
	goto hB
bW:
	m.StepsLeft = b - 1
	Fn1062(m, fE)
	a = m.M
	b = m.StepsLeft
	goto bX
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = mB
	mD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = mC
	if mD != 0 {
		goto hC
	}
	mE = mC
hD:
	if mE == 0 {
		goto hE
	}
hF:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fG)
	a = m.M
	b = m.StepsLeft
	wt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if wt != 0 {
		goto Q
	}
	goto bY
hC:
	m.StepsLeft = b - 1
	Fn2133(m, mD)
	a = m.M
	b = m.StepsLeft
	ws = *(*int32)(unsafe.Add(a, uint32(t)))
	mE = ws
	goto hD
hE:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	goto hF
bZ:
	bB = g + 2940
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bB)))
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = mF
	mH = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = mG
	if mH != 0 {
		goto hH
	}
	mI = mG
hI:
	if mI == 0 {
		goto hJ
	}
hK:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fH)
	a = m.M
	b = m.StepsLeft
	ww = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ww != 0 {
		goto hG
	}
	goto b0
hH:
	m.StepsLeft = b - 1
	Fn2133(m, mH)
	a = m.M
	b = m.StepsLeft
	wv = *(*int32)(unsafe.Add(a, uint32(bB)))
	mI = wv
	goto hI
hJ:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	goto hK
b1:
	bC = g + 2948
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bC)))
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = mJ
	mL = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = mK
	if mL != 0 {
		goto hM
	}
	mM = mK
hN:
	if mM == 0 {
		goto hO
	}
hP:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fI)
	a = m.M
	b = m.StepsLeft
	wz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if wz != 0 {
		goto hL
	}
	goto b2
hM:
	m.StepsLeft = b - 1
	Fn2133(m, mL)
	a = m.M
	b = m.StepsLeft
	wy = *(*int32)(unsafe.Add(a, uint32(bC)))
	mM = wy
	goto hN
hO:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 0
	goto hP
b3:
	wA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fF))), base.Ui32(int32(1))))
	goto b4
b5:
	mN = 0
	m.StepsLeft = b - 1
	Fn1154(m, fK, 8502797, mN, K+4, 14, mN)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	wD = 8
	wE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fL)+8))))
	wF = wE - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fL)+8)), uint32(wF))
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2504(m, al, K+12)
	a = m.M
	b = m.StepsLeft
	wL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	mR = wM
	mS = wL
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2133(m, mV)
	a = m.M
	b = m.StepsLeft
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn2133(m, mW)
	a = m.M
	b = m.StepsLeft
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2133(m, mX)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	m.StepsLeft = b - 1
	wR = Fn2131(m, mY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, wR)
	a = m.M
	b = m.StepsLeft
	goto ci
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = mZ
	m1 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = m0
	if m1 != 0 {
		goto hQ
	}
	m2 = m0
hR:
	if m2 == 0 {
		goto hS
	}
hT:
	wY = *(*int32)(unsafe.Add(a, uint32(o)+36))
	wZ = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = wY + (bE - wZ)
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bE)
	a = m.M
	b = m.StepsLeft
	w0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if w0 != 0 {
		goto U
	}
	goto cj
hQ:
	m.StepsLeft = b - 1
	Fn2133(m, m1)
	a = m.M
	b = m.StepsLeft
	wX = *(*int32)(unsafe.Add(a, uint32(o)))
	m2 = wX
	goto hR
hS:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto hT
ck:
	bF = o + 8
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(bF))) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = m3
	m5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = m4
	if m5 != 0 {
		goto hV
	}
	m6 = m4
hW:
	if m6 == 0 {
		goto hX
	}
hY:
	w3 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	w4 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = w3 + (bG - w4)
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bG)
	a = m.M
	b = m.StepsLeft
	w5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if w5 != 0 {
		goto hU
	}
	goto cl
hV:
	m.StepsLeft = b - 1
	Fn2133(m, m5)
	a = m.M
	b = m.StepsLeft
	w2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	m6 = w2
	goto hW
hX:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	goto hY
cm:
	bH = o + 16
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = m7
	m9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = m8
	if m9 != 0 {
		goto h0
	}
	na = m8
h1:
	if na == 0 {
		goto h2
	}
h3:
	w8 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	w9 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = w8 + (bI - w9)
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bI)
	a = m.M
	b = m.StepsLeft
	xa = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if xa != 0 {
		goto hZ
	}
	goto cn
h0:
	m.StepsLeft = b - 1
	Fn2133(m, m9)
	a = m.M
	b = m.StepsLeft
	w7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	na = w7
	goto h1
h2:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	goto h3
co:
	m.StepsLeft = b - 1
	Fn1062(m, nb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = 0
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn1062(m, nc)
	a = m.M
	b = m.StepsLeft
	goto cr
cs:
	I = *(*int32)(unsafe.Add(a, uint32(y)+124))
	if I == 0 {
		goto N
	}
	nd = 1
	xh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(nd)))
	if xh != nd {
		goto N
	}
	m.StepsLeft = b - 1
	xi = Fn5928(m, I+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xj = Fn5928(m, I+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xk = Fn5928(m, I+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xl = Fn5928(m, I+60)
	a = m.M
	b = m.StepsLeft
	ne = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if ne != 0 {
		goto h4
	}
h5:
	m.StepsLeft = b - 1
	nf = Fn932(m, I+20)
	a = m.M
	b = m.StepsLeft
	if nf == 0 {
		goto h6
	}
	xo = m.G1
	*(*int32)(unsafe.Add(a, uint32(xo+40))) = nf
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
N:
	nh = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if nh != 4 {
		goto h7
	}
h8:
	m.G0 = y + 3632
	if da != 0 {
		goto h9
	}
	ni = 0
ia:
	goto ct
ib:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto N
h4:
	if uint32(ne) <= 2 {
		goto ic
	}
id:
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = 0
	goto h5
ic:
	m.StepsLeft = b - 1
	xm = Fn5928(m, I+48)
	a = m.M
	b = m.StepsLeft
	goto id
h6:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if 8 <= uint32(ng) {
		goto ie
	}
	m.StepsLeft = b - 1
	xn = Fn5928(m, I+8)
	a = m.M
	b = m.StepsLeft
ig:
	goto ib
ie:
	if uint32(ng) < 11 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	m.StepsLeft = b - 1
	Fn1062(m, nh)
	a = m.M
	b = m.StepsLeft
	goto h8
h9:
	ni = xb
	goto ia
cu:
	xp = *(*int32)(unsafe.Add(a, uint32(L)+112))
	m.StepsLeft = b - 1
	Fn3111(m, db, nj, xp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+108)) = 0
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn1062(m, nk)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn1062(m, nl)
	a = m.M
	b = m.StepsLeft
	goto cz
cA:
	fS = fR
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	xr = Fn3110(m, fS)
	a = m.M
	b = m.StepsLeft
	nn = 52
	if uint32(xr+nn) < uint32(fR+nm*52) {
		fS = fS + nn
		goto ih
	}
	xs = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	fT = xs
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn1062(m, fT)
	a = m.M
	b = m.StepsLeft
	goto cD
cE:
	m.StepsLeft = b - 1
	xu = Fn3110(m, L+8)
	a = m.M
	b = m.StepsLeft
	goto cF
}
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var lN, c, bk, lO, lP, ar, X, lQ, lR, lS, lT, lU, aX, lV, ah, bl int32
	var lW, eU, eV, cb, lX, eW, eX, lY, eY, eZ, cc, lZ, e0, e1, as, l5 int32
	var e2, l6, l7, ai, cd, l8, e3, aj, e4, l9, ma, ce, e5, mb, mc, r int32
	var B, e6, at, md, me, e7, mf, mg, mh, mi, Y, e8, mj, bm, mk, ml int32
	var e9, mm, mn, mo, mp, mq, mr, ms, mt, mu, aY, fa, fb, fc, cf, mv int32
	var fd, mw, aZ, fe, cg, mx, my, ff, mz, ak, fg, fh, mA, mB, fi, ch int32
	var fj, mC, mD, mE, ci, mF, mG, mH, fk, cj, mI, mJ, bn, mK, mL, mM int32
	var mN, mO, bo, mP, a0, mQ, fl, fm, mR, fn, mS, mT, fo, mU, fp, fq int32
	var mV, s, mW, mX, fr, mY, mZ, m0, m1, m2, fs, m3, ft, m4, m5, m6 int32
	var m7, m8, m9, na, nb, nc, nd, f, ne, nf, ng, nh, ni, nj, nk, nl int32
	var fu, nm, nn, fv, fw, fx, no, np, nq, nr, ns, nt, fy, fz, nu, nv int32
	var nw, nx, fA, ny, nz, d, nA, nB, fB, fC, nC, nD, nE, fD, nF, fE int32
	var nG, nH, fF, bp, nI, nJ, nK, nL, nM, nN, fG, fH, fI, nO, nP, nQ int32
	var nR, nS, nT, fJ, bq, nU, nV, nW, nX, fK, fL, fM, nY, l, e, br int32
	var fN, nZ, n0, fO, fP, n1, fQ, fR, n2, fS, ck, n3, fT, al, fU, n4 int32
	var n5, bs, n6, fV, au, n7, n8, fW, n9, oa, ob, oc, Z, fX, bt, od int32
	var oe, fY, of, og, oh, oi, oj, ok, ol, om, on, a1, fZ, f0, f1, cl int32
	var oo, f2, op, a2, f3, oq, bu, or, P, g, os, f4, ot, f5, A, ou int32
	var ov, f6, f7, cm, ow, a3, f8, f9, ga, cn, gb, ox, oy, gc, gd, oz int32
	var co, ge, bv, gf, gg, cp, cq, gh, gi, oA, gj, gk, gl, gm, gn, cr int32
	var gp, cs, ct, gq, gr, gs, gt, oB, gu, gv, gw, cu, gx, a4, a5, cv int32
	var gy, oC, oD, gz, oE, oF, cw, cx, gA, oG, cy, oH, cz, gB, cA, oI int32
	var cB, gC, gD, oJ, oK, oL, oM, oN, oO, oP, oQ, cC, oR, k, oS, oT int32
	var oU, oV, oW, oX, oY, oZ, o0, gE, o1, o2, gF, gG, gH, aa, ab, gI int32
	var ac, am, o3, o4, o5, gJ, gK, Q, o6, h, o7, o8, gL, o9, ad, gM int32
	var gN, bw, gO, bx, cD, av, gP, gQ, by, gR, gS, cE, aw, cF, cG, gT int32
	var gU, cH, C, gV, bz, pa, cI, pb, pc, gW, a6, ax, gX, gY, gZ, cJ int32
	var g0, g1, cK, cL, pd, g2, cM, cN, g3, g4, g5, pe, bA, pf, bB, pg int32
	var ph, pi, pj, cO, pk, pl, an, g6, cP, cQ, pm, pn, g7, cR, g8, cS int32
	var g9, ha, hb, hc, po, hd, a7, bC, pp, cT, pq, pr, ps, pt, pu, pv int32
	var pw, px, py, pz, he, hf, cU, pA, pB, pC, pD, hg, pE, hh, pF, pG int32
	var hi, cV, bD, hj, hk, pH, pI, pJ, pK, pL, bE, pM, pN, pO, pP, hl int32
	var hm, pQ, pR, hn, pS, ho, pT, pU, hp, a8, bF, pV, cW, pW, pX, pY int32
	var pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, hq, qb, qc, qd int32
	var ay, a9, qe, cX, ba, qf, cY, hr, qg, hs, ht, qh, qi, qj, v, qk int32
	var ql, cZ, qm, qn, c0, c1, c2, qo, hu, qp, qq, hv, hw, hx, qr, qs int32
	var hy, hz, c3, qt, c4, hA, qu, qv, hB, hC, qw, hD, qx, hE, I, bG int32
	var qy, qz, hF, qA, hG, n, c5, hH, c6, az, hI, qB, qC, hJ, c7, c8 int32
	var c9, hK, qD, qE, qF, qG, qH, qI, qJ, qK, J, bH, qL, qM, hL, qN int32
	var hM, o, da, hN, db, aA, hO, qO, qP, hP, dc, dd, de, hQ, qQ, qR int32
	var qS, qT, qU, t, hR, qV, df, qW, qX, qY, qZ, q0, dg, q1, hS, ao int32
	var bI, q2, hT, hU, dh, q3, hV, hW, q4, hX, hY, di, q5, hZ, h0, bJ int32
	var bK, h1, dj, bL, h2, h3, q6, q7, q8, q9, ra, bM, rb, rc, rd, re int32
	var h4, h5, rf, rg, dk, rh, ri, rj, rk, rl, dl, rm, h6, ap, bN, rn int32
	var h7, h8, dm, ro, h9, ia, rp, ib, ic, dn, rq, id, ie, bO, bP, ig int32
	var do, bQ, ih, ii, rr, rs, rt, ru, rv, bR, rw, rx, ry, rz, ij, ik int32
	var rA, rB, E, F, rC, il, im, in, io, rD, rE, ip, iq, ir, is, it int32
	var G, dp, iu, iv, iw, rF, aB, rG, rH, dq, dr, rI, rJ, ix, rK, iy int32
	var iz, rL, rM, ds, rN, dt, rO, rP, rQ, rR, aC, rS, rT, rU, iA, rV int32
	var rW, du, rX, rY, iB, rZ, iC, r0, r1, r2, dv, r3, r4, iD, r5, iE int32
	var r6, r7, r8, r9, sa, sb, R, iF, iG, iH, iI, aD, iJ, iK, sc, ae int32
	var sd, se, dw, dx, sf, sg, iL, sh, iM, iN, si, sj, dy, sk, dz, sl int32
	var sm, sn, so, aE, sp, sq, iO, dA, sr, ss, bS, st, su, sv, sw, sx int32
	var iP, iQ, bT, iR, iS, w, iT, iU, aF, iV, sy, aG, sz, sA, dB, dC int32
	var sB, sC, iW, sD, iX, iY, sE, sF, dD, sG, dE, sH, sI, sJ, sK, aH int32
	var sL, sM, sN, sO, sP, bU, iZ, i0, bV, S, i1, dF, i2, i3, dG, dH int32
	var sQ, sR, i4, sS, i5, sT, sU, i6, bW, dI, dJ, sV, sW, i7, sX, i8 int32
	var sY, sZ, i9, bX, ja, s0, aI, s1, s2, dK, dL, s3, s4, jb, s5, jc int32
	var jd, s6, s7, dM, s8, dN, s9, ta, tb, tc, aJ, td, je, te, tf, tg int32
	var th, ti, tj, aK, aL, tk, tl, jf, tm, jg, tn, to, tp, tq, tr, jh int32
	var ts, ji, tt, tu, aM, H, jj, dO, jk, jl, bb, tv, T, D, jm, bY int32
	var tw, dP, tx, ty, jn, bc, aN, jo, jp, jq, dQ, jr, js, dR, dS, tz int32
	var jt, dT, dU, ju, jv, jw, tA, bZ, tB, b0, tC, tD, tE, tF, dV, tG int32
	var tH, aq, jx, dW, dX, tI, tJ, jy, dY, jz, dZ, jA, jB, jC, jD, tK int32
	var jE, bd, b1, tL, d0, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, jF int32
	var jG, tW, d1, tX, tY, tZ, aO, jH, t0, d2, t1, t2, jI, t3, jJ, d3 int32
	var t4, t5, t6, t7, t8, jK, jL, t9, d4, ua, x, ub, jM, uc, ud, ue int32
	var jN, uf, ug, jO, b2, jP, d5, uh, jQ, ui, jR, jS, uj, uk, ul, um int32
	var jT, be, jU, jV, un, uo, up, uq, jW, ur, jX, b3, K, us, jY, ut int32
	var d6, bf, b4, uu, d7, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, p int32
	var d8, jZ, d9, aP, j0, uF, uG, j1, ea, eb, ec, j2, uH, uI, uJ, uK int32
	var uL, uM, L, b5, uN, uO, j3, uP, j4, q, ed, j5, ee, aQ, j6, uQ int32
	var uR, j7, ef, eg, eh, j8, uS, uT, uU, uV, uW, uX, uY, b6, uZ, u0 int32
	var aR, bg, u1, ei, bh, u2, ej, j9, u3, ka, kb, u4, u5, u6, y, u7 int32
	var u8, ek, u9, va, el, em, en, kc, vb, vc, kd, ke, kf, vd, ve, kg int32
	var kh, eo, vf, ep, ki, vg, vh, kj, kk, vi, kl, vj, vk, vl, km, kn int32
	var vm, eq, vn, z, vo, ko, vp, vq, vr, kp, vs, vt, kq, b7, kr, er int32
	var vu, ks, vv, kt, ku, vw, vx, vy, vz, kv, bi, kw, kx, vA, vB, vC int32
	var vD, ky, vE, kz, aS, N, vF, kA, vG, es, aT, kB, vH, vI, vJ, et int32
	var vK, kC, vL, vM, vN, vO, vP, vQ, vR, vS, i, kD, aU, kE, vT, vU int32
	var kF, eu, ev, ew, kG, vV, vW, vX, vY, vZ, v0, kH, v1, v2, U, kI int32
	var v3, v4, v5, v6, v7, ex, kJ, v8, v9, wa, ey, wb, wc, wd, kK, O int32
	var aV, we, wf, kL, wg, kM, j, kN, aW, kO, wh, wi, kP, ez, eA, eB int32
	var kQ, wj, wk, wl, wm, wn, wo, kR, wp, wq, V, kS, wr, ws, wt, wu int32
	var wv, eC, kT, ww, wx, wy, eD, wz, wA, wB, wC, wD, wE, wF, wG, wH int32
	var af, eE, wI, wJ, ag, eF, wK, wL, wM, wN, wO, kU, kV, kW, kX, eG int32
	var wP, kY, wQ, wR, wS, kZ, bj, b8, wT, eH, wU, wV, wW, wX, wY, wZ int32
	var w0, w1, w2, w3, w4, w5, k0, k1, k2, k3, w6, w7, k4, k5, w8, k6 int32
	var k7, w9, k8, k9, xa, eI, eJ, xb, xc, xd, la, lb, lc, ld, xe, xf int32
	var le, lf, xg, lg, lh, xh, u, xi, xj, W int32
	var li, lj, eK, lk, ll, lm, ln, xk, xl, xm, xn, xo, lo, xp, xq, xr int64
	var xs, eL, lp, lq, lr, ls, lt, xt, lu, xu, xv, xw, lv, lw, lx, eM int64
	var ly, lz, eN, lA, lB, eO, xx, lC, xy, xz, xA, xB, lD, xC, lE, xD int64
	var xE, lF, xF, xG, xH, lG, xI, xJ, lH, lI, lJ, eP, xK, xL, b9, lK int64
	var eQ, eR, xM, xN, xO, ca, lL, eS, eT, lM int64
	_, _, _, _, _, _, _, _, _ = m2, ns, nS, rg, rB, v2, wb, wq, wz
	lN = m.G0
	c = lN - 96
	m.G0 = c
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	lO = *(*int32)(unsafe.Add(a, uint32(bk)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	ar = *(*int32)(unsafe.Add(a, uint32(lP)))
	if ar == 25358736 {
		goto bh
	}
	if base.B2i32(uint32(ar) < 25493792)|base.B2i32(25494656 <= uint32(ar)) == 0 {
		goto bi
	}
	if base.B2i32(ar != 25454128)&base.B2i32(ar != 25454104) != 0 {
		goto c
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if mP&2 != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fl = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[15])))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+1004))
	if a0 == fm {
		goto bj
	}
	if ar != 25454128 {
		goto aJ
	}
	nc = *(*int32)(unsafe.Add(a, uint32(fl)+148))
	if a0 != nc {
		goto aJ
	}
	nd = m.G0
	f = nd - 80
	m.G0 = f
	ne = *(*int32)(unsafe.Add(a, uint32(l1)))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ne+16))))
	if nf&8 == 0 {
		goto bk
	}
	fA = 1
bl:
	m.G0 = f + 80
	if fA != 0 {
		goto c
	}
	W = 0
f:
	m.G0 = c + 96
	m.StepsLeft = b
	return W
c:
	fM = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(fM)
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if nY&2 != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	o1 = Fn6997(m, l0, l1, l2, c+48)
	a = m.M
	b = m.StepsLeft
	if o1 == 0 {
		W = fM
		goto f
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	Q = o2
G:
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	xu = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	xv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	xw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25358768
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = xw
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = xv
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = xu
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o6
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q&255 == 0 {
		goto bn
	}
	eO = *(*int64)(unsafe.Add(a, uint32(c)+48))
	E = base.I32_wrap_i64(eO)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	switch base.I32_wrap_i64(int64(uint64(eO)>>32))&255 - 3 {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
	is = E & 3
	if eO&12 == 4 {
		goto bq
	}
	it = is
br:
	G = it
aK:
	dp = 1
	if int32(uint32(G&2)>>(uint(dp)%32)) != int32(uint32(F&8)>>3) {
		goto bs
	}
	iu = 0
bt:
	if F&1&((G^int32(uint32(F)>>(uint(dp)%32)))&dp)|iu != 0 {
		goto e
	}
	if F&80 != 0 {
		goto bu
	}
	if F&384 == 0 {
		goto H
	}
	if Q&255 != 1 {
		goto e
	}
	if F&128 != 0 {
		goto bv
	}
bw:
	if F&256 == 0 {
		goto H
	}
	if E&8 == 0 {
		goto e
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dv = int32(uint32(E) >> 8)
	r3 = *(*int32)(unsafe.Add(a, uint32(h)))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	iD = int32(uint32(r4)>>6) & 31
	if uint32(dv) < uint32(iD) {
		goto bx
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iE = r5 + (dv-iD)<<3
by:
	r6 = *(*int32)(unsafe.Add(a, uint32(iE)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	if r2 != r7 {
		goto e
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	u = 1
b:
	xi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(xi))) = xj
	W = u
	goto f
bh:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[15])))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+1004))
	if X == lS {
		goto bz
	}
	if X&1 != 0 {
		goto bA
	}
	if X&6 != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if aX&512 == 0 {
		goto c
	}
	if aX&2048 != 0 {
		goto bB
	}
	lV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aX&64 != 0 {
		goto bC
	}
	ah = lV
bD:
	bl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aX&1024 != 0 {
		goto bE
	}
	lY = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	eY = (lY + 208) & 255
	if uint32(bl) < 2 {
		as = eY
		goto s
	}
	eZ = eY
	cc = ah + 2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	e0 = eZ*10 + (lZ+208)&255
	e1 = cc + 2
	if uint32(e1) < uint32(ah+bl<<1) {
		eZ = e0
		cc = e1
		goto bF
	}
	as = e0
s:
	l5 = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	e2 = l5 - 16
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if l6&2 == 0 {
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	if uint32(as) < uint32(l7) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 66
	W = 1
	goto f
bz:
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if lT&384 == 0 {
		m.StepsLeft = b - 1
		lU = Fn1148(m, l0, l1, l3, l4)
		a = m.M
		b = m.StepsLeft
		W = lU
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	W = 1
	goto f
bA:
	as = int32(uint32(X) >> 1)
	goto s
bB:
	as = int32(uint32(aX) >> 16)
	goto s
bC:
	ah = X + 8
	goto bD
bE:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	eU = (lW - 48) & 255
	if uint32(bl) < 2 {
		as = eU
		goto s
	}
	eV = eU
	cb = ah + 1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	eW = eV*10 + (lX-48)&255
	eX = cb + 1
	if uint32(eX) < uint32(ah+bl) {
		eV = eW
		cb = eX
		goto bG
	}
	as = eW
	goto s
bi:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai&1 != 0 {
		goto bH
	}
	if ai&6 != 0 {
		goto bI
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if cd == 0 {
		goto aL
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e3&64 != 0 {
		goto bJ
	}
	aj = l8
bK:
	e4 = e3 & 1024
	if e4 != 0 {
		goto bL
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	ce = ma
bM:
	if uint32((ce-48)&65535) < 10 {
		goto U
	}
	e5 = ce & 65535
	switch e5 - 73 {
	case 0, 5:
		goto U
	case 1, 2, 3, 4:
		goto aL
	default:
	}
	if e5 == 45 {
		goto U
	}
aL:
	lj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lj
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = lj
I:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if mb == 0 {
		goto c
	}
	eK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	mc = m.G0
	r = mc - 32
	m.G0 = r
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	e6 = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if e6 != 0 {
		aZ = e6
		goto J
	}
	at = 0
	md = *(*int32)(unsafe.Add(a, uint32(B)+12))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md-16))))
	if me&8 != 0 {
		Y = at
		goto l
	}
	lk = *(*int64)(unsafe.Add(a, uint32(B+16)))
	if lk&-4294967296 == -515396075520 {
		Y = at
		goto l
	}
	e7 = base.I32_wrap_i64(lk)
	if e7 == 0 {
		Y = at
		goto l
	}
	ll = *(*int64)(unsafe.Add(a, uint32(e7+40)))
	if base.B2i32(ll&8 == 0) == 0 {
		goto bN
	}
	if ll&16 == 0 {
		Y = at
		goto l
	}
	mf = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if mf != 0 {
		Y = at
		goto l
	}
	mg = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if mg != 0 {
		Y = at
		goto l
	}
	mh = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if mh != 0 {
		Y = 1
		goto l
	}
	mi = *(*int32)(unsafe.Add(a, uint32(B - -64)))
	Y = base.B2i32(mi != 0)
l:
	e8 = Y
bO:
	if e8 != 0 {
		goto bP
	}
	bm = 0
	mk = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(mk-16))))
	if ml&8 == bm {
		aZ = bm
		goto J
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	mm = *(*int32)(unsafe.Add(a, uint32(e9)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	if mo != 25489056 {
		aZ = bm
		goto J
	}
	mp = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if mp == 0 {
		aZ = bm
		goto J
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e9+16)))
	mr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mq)+8))))
	ms = *(*int32)(unsafe.Add(a, uint32(B+32)))
	mt = *(*int32)(unsafe.Add(a, uint32(B)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	aY = *(*int32)(unsafe.Add(a, uint32(mu)))
	if base.B2i32(uint32(aY) < 25493792)|base.B2i32(25494656 <= uint32(aY)) != 0 {
		goto bQ
	}
	fa = 25494368
	if uint32(aY) < uint32(fa) {
		goto bR
	}
	fb = fa
bS:
	if uint32(aY) < 25494080 {
		goto bT
	}
	fc = fb
bU:
	cf = base.I32_div_s(aY-fc, int32(24))
	if base.B2i32(14 < uint32(cf))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cf)%32))&1 == 0) != 0 {
		goto bV
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[16])))
	fd = mv
bW:
	mw = base.I32_div_u_s(mr-ms, fd)
	aZ = mw
J:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint64(eK) < uint64(base.I64_extend_i32_u(aZ)) {
		goto bX
	}
	cg = fe
bY:
	mx = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(mx-16))))
	if my&8 != 0 {
		goto K
	}
	lm = *(*int64)(unsafe.Add(a, uint32(cg+16)))
	if lm&-4294967296 == -515396075520 {
		goto K
	}
	ff = base.I32_wrap_i64(lm)
	if ff == 0 {
		goto K
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ff+40))))
	if mz&8 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 602
o:
	bo = 1
V:
	m.G0 = r + 32
	W = bo
	goto f
bH:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(uint32(ai) >> 1))
	goto I
bI:
	li = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = li
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = li
	goto I
U:
	if e4 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj + cd<<1
	m.StepsLeft = b - 1
	Fn6193(m, c+8, c - -64)
	a = m.M
	b = m.StepsLeft
	goto I
bJ:
	aj = ai + 8
	goto bK
bL:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ce = l9
	goto bM
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj + cd
	m.StepsLeft = b - 1
	Fn6195(m, c+8, c - -64)
	a = m.M
	b = m.StepsLeft
	goto I
bX:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	fg = 1
	fh = 0
	mA = *(*int32)(unsafe.Add(a, uint32(fe)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	fi = *(*int32)(unsafe.Add(a, uint32(mB)))
	ch = base.B2i32(25494080 <= uint32(fi)) & base.B2i32(uint32(fi) < 25494368)
	if base.B2i32(ak&fg == fh)|base.B2i32(ch != int32(uint32(ak&2)>>(uint(fg)%32))) == fh {
		goto b0
	}
	if ak&12 == 4 {
		goto b1
	}
	if ak&384 != 0 {
		goto b2
	}
	fj = 0
	if base.B2i32(ak&16 == fj)|base.B2i32(ch != int32(uint32(ak&32)>>5)) == fj {
		goto b3
	}
	if ak&64 != 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto o
bN:
	e8 = 1
	goto bO
bP:
	mj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = mj
	goto bY
bV:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	fd = 1
	goto bW
bR:
	fb = 25494080
	goto bS
bT:
	fc = 25493792
	goto bU
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 597
	goto o
b0:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	goto o
b1:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	goto o
b2:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	goto o
b3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	goto o
b4:
	if ch == 0 {
		goto b6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r + 16
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = r + 24
	m.StepsLeft = b - 1
	mF = Fn6154(m, mE, l0, base.I32_wrap_i64(eK), ci)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		goto b7
	}
	fk = l3 + 16
	cj = r + 15
	ln = *(*int64)(unsafe.Add(a, uint32(ci)))
	xk = *(*int64)(unsafe.Add(a, uint32(fk)))
	if xk == int64(-9223372036854775807-1) {
		goto b8
	}
	if ln == int64(-9223372036854775807-1) {
		goto b9
	}
	m.StepsLeft = b - 1
	mJ = Fn6525(m, l0, fk, ci, cj)
	a = m.M
	b = m.StepsLeft
	bn = mJ
aM:
	if bn != 0 {
		goto ca
	}
cb:
	mL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mM
	bo = bn
	goto V
b6:
	m.StepsLeft = b - 1
	mC = Fn6197(m, l0, l1, eK, l3+16, l4)
	a = m.M
	b = m.StepsLeft
	bo = mC
	goto V
b7:
	mG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mH
	bo = 0
	goto V
cc:
	mN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	mO = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mO
	goto b5
b8:
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(base.B2i32(ln == int64(-9223372036854775807-1)))
	bn = 1
	goto aM
b9:
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(mI)
	bn = 1
	goto aM
ca:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	if mK != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	goto cb
bj:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(bk+16))))
	if mR&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fm
	fn = 48
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + fn
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(l1)))
	fo = 16
	xl = *(*int64)(unsafe.Add(a, uint32(mT+fo)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fp = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + fp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mU
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = int64(uint64(xl)>>5)&134217727 | -541165879296
	fq = c + 72
	mV = m.G0
	s = mV - fn
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = -1
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	xm = *(*int64)(unsafe.Add(a, uint32(c+fo)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = s + fp | 4
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = xm
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = mW
	mX = 631
	*(*uint16)(unsafe.Add(a, uint32(s)+24)) = uint16(mX)
	fr = s + 4
	m.StepsLeft = b - 1
	mY = Fn7000(m, l0, l1, fq, s+24, fr)
	a = m.M
	b = m.StepsLeft
	mZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m0
	if mY != 0 {
		goto cd
	}
ce:
	fs = 0
cf:
	m.G0 = s + 48
	if fs != 0 {
		goto cg
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(m8))) = m9
	na = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(na))) = nb
	W = 0
	goto f
cd:
	m1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if m1 == 0 {
		fs = 1
		goto cf
	}
	m.StepsLeft = b - 1
	m2 = Fn1070(m, fr, l0, l1, fq)
	a = m.M
	b = m.StepsLeft
	goto ce
cg:
	m3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ft = m3 + 16
	xn = *(*int64)(unsafe.Add(a, uint32(ft)))
	*(*int64)(unsafe.Add(a, uint32(ft))) = xn&4294967294 | -541165879295
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m7
	goto c
aJ:
	if a0&7 != 4 {
		goto aN
	}
	ny = *(*int32)(unsafe.Add(a, uint32(a0&-8)+4))
	if ny != 1 {
		goto aN
	}
	nz = m.G0
	d = nz - 80
	m.G0 = d
	nA = *(*int32)(unsafe.Add(a, uint32(l1)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA+16))))
	if nB&2 == 0 {
		goto ch
	}
	fK = 1
ci:
	m.G0 = d + 80
	if fK != 0 {
		goto c
	}
	W = 0
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l0 + 48
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[15])))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+148))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = nj
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 52
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fu = 40
	xo = int64(*(*uint32)(unsafe.Add(a, uint32(nl+fu))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	lo = xo | -498216206336
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lo
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = -1
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + fu | 4
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = lo
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = 0
	nn = 631
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(nn)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 25358768
	fv = 56
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = l0 + fv
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = nm
	fw = f + 32
	fx = f + 36
	m.StepsLeft = b - 1
	no = Fn7000(m, l0, l1, fw, f+fv, fx)
	a = m.M
	b = m.StepsLeft
	np = *(*int32)(unsafe.Add(a, uint32(f)+44))
	nq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(np))) = nq
	if no != 0 {
		goto cj
	}
ck:
	fz = 0
cl:
	nu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	nx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(nw))) = nx
	fA = fz
	goto bl
cm:
	nt = *(*int32)(unsafe.Add(a, uint32(l1)))
	fy = nt + 16
	xp = *(*int64)(unsafe.Add(a, uint32(fy)))
	*(*int64)(unsafe.Add(a, uint32(fy))) = xp&4294967287 | -541165879288
	fz = 1
	goto cl
cj:
	nr = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if nr == 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	ns = Fn1070(m, fx, l0, l1, fw)
	a = m.M
	b = m.StepsLeft
	goto ck
aN:
	if a0&1 == 0 {
		goto c
	}
	fL = bk + 16
	xs = *(*int64)(unsafe.Add(a, uint32(fL)))
	*(*int64)(unsafe.Add(a, uint32(fL))) = xs&4294967291 | -541165879292
	goto c
ch:
	fB = 48
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + fB
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nC = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[17])))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fD = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + fD
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = nE
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = nD | 4
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = nF
	fE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0 + fD
	nG = *(*int32)(unsafe.Add(a, uint32(fE)+1984))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fF = d + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fF
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nH
	bp = 0
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	nJ = Fn6638(m, l0, nI+72, fE+372, d+fB, d+16)
	a = m.M
	b = m.StepsLeft
	nK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	nL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nL
	if nJ == bp {
		bq = bp
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = -1
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fF | 4
	xq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = xq
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	nN = 631
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(nN)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25358768
	fG = 56
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + fG
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nM
	fH = d + 32
	fI = d + 36
	m.StepsLeft = b - 1
	nO = Fn7000(m, l0, l1, fH, d+fG, fI)
	a = m.M
	b = m.StepsLeft
	nP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nQ
	if nO == 0 {
		bq = bp
		goto W
	}
	nR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if nR != 0 {
		goto cn
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l1)))
	fJ = nT + 16
	xr = *(*int64)(unsafe.Add(a, uint32(fJ)))
	*(*int64)(unsafe.Add(a, uint32(fJ))) = xr&4294967293 | -541165879294
	bq = 1
W:
	nU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	nX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nX
	fK = bq
	goto ci
cn:
	m.StepsLeft = b - 1
	nS = Fn1070(m, fI, l0, l1, fH)
	a = m.M
	b = m.StepsLeft
	bq = bp
	goto W
p:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if o3&8 != 0 {
		goto co
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ac+am<<2)+44))
	gJ = o5
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gJ
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(gK)
	Q = gK
	goto G
aO:
	ac = gI
	am = 1
	goto p
g:
	ac = aa
	am = ab
	goto p
aP:
	aa = gH
	ab = 2
	goto g
aQ:
	aa = gG
	ab = 4
	goto g
aR:
	aa = gF
	ab = 6
	goto g
cq:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e&1 != 0 {
		goto cr
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)))
	n2 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(n2)))
	if base.B2i32(uint32(fS) < 25493792)|base.B2i32(25494656 <= uint32(fS)) != 0 {
		bu = fR
		goto aS
	}
	if e&6 != 0 {
		goto cs
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ck == 0 {
		goto aT
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if fT&64 != 0 {
		goto ct
	}
	al = n3
cu:
	fU = fT & 1024
	if fU != 0 {
		goto cv
	}
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bs = n5
cw:
	if uint32((bs-48)&65535) < 10 {
		goto X
	}
	switch bs - 73 {
	case 0, 5:
		goto X
	case 1, 2, 3, 4:
		goto aT
	default:
	}
	if bs == 45 {
		goto X
	}
aT:
	lq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lq
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = lq
L:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if n6 != 0 {
		goto cx
	}
	oq = *(*int32)(unsafe.Add(a, uint32(l)))
	bu = oq
aS:
	or = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	P = or & 15
	if P == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if os&64 != 0 {
		goto cy
	}
cz:
	gD = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if oJ == e {
		aa = g
		ab = gD
		goto g
	}
	if P == 1 {
		goto i
	}
	oK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if oK == e {
		gI = g
		goto aO
	}
	if uint32(P) < 3 {
		goto i
	}
	oL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if oL == e {
		gH = g
		goto aP
	}
	if P == 3 {
		goto i
	}
	oM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if e == oM {
		goto cA
	}
	if uint32(P) < 5 {
		goto i
	}
	oN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if oN == e {
		gG = g
		goto aQ
	}
	if P == 5 {
		goto i
	}
	oO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if e == oO {
		goto cB
	}
	if uint32(P) < 7 {
		goto i
	}
	oP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if oP == e {
		gF = g
		goto aR
	}
	if P == 7 {
		goto i
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if oQ != e {
		goto i
	}
	ac = g
	am = 7
	goto p
h:
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(gE)
	Q = gE
	goto G
aU:
	o0 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(o0)
	goto h
cr:
	br = int32(uint32(e) >> 1)
	fN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(fN-12)))
	if uint32(nZ) <= uint32(br) {
		goto cC
	}
	eL = *(*int64)(unsafe.Add(a, uint32(fN+br<<3)))
	n0 = base.B2i32(eL&-4294967296 == -506806140928)
	if n0&base.B2i32(base.I32_wrap_i64(eL) != 1) != 0 {
		goto cq
	}
	if eL&-4294967296 != -506806140928 {
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = br
		fO = 3
		*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(fO)
		Q = fO
		goto G
	}
cC:
	fP = *(*int32)(unsafe.Add(a, uint32(l)))
	n1 = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(n1)))
	if base.B2i32(uint32(fQ) < 25493792)|base.B2i32(25494656 <= uint32(fQ)) != 0 {
		bu = fP
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(br)
	goto L
cs:
	lp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lp
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = lp
	goto L
X:
	if fU != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = al + ck<<1
	m.StepsLeft = b - 1
	Fn6193(m, c+8, c+80)
	a = m.M
	b = m.StepsLeft
	goto L
ct:
	al = e + 8
	goto cu
cv:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bs = n4
	goto cw
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = al + ck
	m.StepsLeft = b - 1
	Fn6195(m, c+8, c - -64)
	a = m.M
	b = m.StepsLeft
	goto L
cx:
	lr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if fV != 0 {
		a2 = fV
		goto M
	}
	au = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7-16))))
	if n8&8 != 0 {
		Z = au
		goto m
	}
	ls = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if ls&-4294967296 == -515396075520 {
		Z = au
		goto m
	}
	fW = base.I32_wrap_i64(ls)
	if fW == 0 {
		Z = au
		goto m
	}
	lt = *(*int64)(unsafe.Add(a, uint32(fW+40)))
	if base.B2i32(lt&8 == 0) == 0 {
		goto cE
	}
	if lt&16 == 0 {
		Z = au
		goto m
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if n9 != 0 {
		Z = au
		goto m
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if oa != 0 {
		Z = au
		goto m
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if ob != 0 {
		Z = 1
		goto m
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	Z = base.B2i32(oc != 0)
m:
	fX = Z
cF:
	if fX != 0 {
		goto aU
	}
	bt = 0
	od = *(*int32)(unsafe.Add(a, uint32(l)+12))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(od-16))))
	if oe&8 == bt {
		a2 = bt
		goto M
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l+16)))
	of = *(*int32)(unsafe.Add(a, uint32(fY)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	if oh != 25489056 {
		a2 = bt
		goto M
	}
	oi = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if oi == 0 {
		a2 = bt
		goto M
	}
	oj = *(*int32)(unsafe.Add(a, uint32(fY+16)))
	ok = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oj)+8))))
	ol = *(*int32)(unsafe.Add(a, uint32(l+32)))
	om = *(*int32)(unsafe.Add(a, uint32(l)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	a1 = *(*int32)(unsafe.Add(a, uint32(on)))
	if base.B2i32(uint32(a1) < 25493792)|base.B2i32(25494656 <= uint32(a1)) != 0 {
		goto cG
	}
	fZ = 25494368
	if uint32(a1) < uint32(fZ) {
		goto cH
	}
	f0 = fZ
cI:
	if uint32(a1) < 25494080 {
		goto cJ
	}
	f1 = f0
cK:
	cl = base.I32_div_s(a1-f1, int32(24))
	if base.B2i32(14 < uint32(cl))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cl)%32))&1 == 0) != 0 {
		goto cL
	}
	oo = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[16])))
	f2 = oo
cM:
	op = base.I32_div_u_s(ok-ol, f2)
	a2 = op
M:
	if uint64(base.I64_extend_i32_u(a2)) <= uint64(lr) {
		goto aU
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(lr)
	f3 = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(f3)
	Q = f3
	goto G
cE:
	fX = 1
	goto cF
cL:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	f2 = 1
	goto cM
cH:
	f0 = 25494080
	goto cI
cJ:
	f1 = 25493792
	goto cK
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if f4 == 0 {
		goto cN
	}
	A = f4
cO:
	ou = *(*int32)(unsafe.Add(a, uint32(A)))
	if e != ou {
		goto cP
	}
	f6 = A
cQ:
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if f7 != 0 {
		cw = f7
		goto aV
	}
	goto h
aW:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= oG {
		goto cR
	}
cS:
	goto cz
cN:
	m.StepsLeft = b - 1
	ot = Fn5470(m, g, l0)
	a = m.M
	b = m.StepsLeft
	if ot == 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if f5 == 0 {
		goto aW
	}
	A = f5
	goto cO
cT:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	goto h
aV:
	cx = cw & -8
	if cx == 0 {
		goto h
	}
	gA = cw & 7
	if base.B2i32(cx == g)&base.B2i32(uint32(P) <= uint32(gA)) == 0 {
		ac = cx
		am = gA
		goto p
	}
	goto h
cU:
	cm = c + 8
	ow = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if ow == 0 {
		goto cV
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	f9 = 32 - f8
	if a3 != 0 {
		goto cW
	}
	ga = 0
cX:
	cn = a3 + ga<<2
	gb = e & 7
	if gb != 0 {
		goto cY
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)))
	gc = 192
	if oy&gc == gc {
		goto cZ
	}
	gd = 20
c0:
	oz = *(*int32)(unsafe.Add(a, uint32(e+gd)))
	co = oz
aX:
	ge = co * -1640531527
	if uint32(ge) <= 1 {
		goto c1
	}
	bv = ge & -2
c2:
	gf = int32(uint32(bv) >> (uint(f8) % 32))
	gg = gf << 2
	cp = cn + gg
	cq = gg + a3
	gh = *(*int32)(unsafe.Add(a, uint32(cq)))
	if gh == 0 {
		a4 = cp
		a5 = cq
		goto N
	}
	if bv == gh&-2 {
		goto c3
	}
c4:
	gj = -1
	gk = int32(int64(gj<<(uint(f9)%32)) ^ int64(gj))
	gl = gk & (gf + 1)
	gm = gl << 2
	gn = cn + gm
	cr = gm + a3
	gp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if gp == 0 {
		a4 = gn
		a5 = cr
		goto N
	}
	cs = 2
	ct = gn
	gq = gp
	gr = cr
	gs = gl
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == gq&-2 {
		goto c6
	}
c7:
	gu = (cs + gs) & gk
	gv = gu << 2
	gw = cn + gv
	cu = gv + a3
	gx = *(*int32)(unsafe.Add(a, uint32(cu)))
	if gx != 0 {
		cs = cs + 1
		ct = gw
		gq = gx
		gr = cu
		gs = gu
		goto c5
	}
	a4 = gw
	a5 = cu
N:
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(cm))) = a4
c8:
	xt = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = xt
	lu = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	cv = base.I32_wrap_i64(lu)
	if cv == 0 {
		goto cT
	}
	gy = base.I32_wrap_i64(int64(uint64(lu) >> 32))
	oC = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 2 <= uint32(oC) {
		goto c9
	}
	gz = 0
da:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = gz
	oE = *(*int32)(unsafe.Add(a, uint32(gy)))
	if uint32(oE) < 2 {
		goto h
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = oF
	goto aV
cP:
	ov = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ov != e {
		goto cU
	}
	f6 = A + 8
	goto cQ
cV:
	*(*int64)(unsafe.Add(a, uint32(cm))) = 0
	goto c8
cW:
	ga = int32(1) << (uint(f9) % 32)
	goto cX
cY:
	if gb != 4 {
		co = e * -1640531527
		goto aX
	}
	ox = *(*int32)(unsafe.Add(a, uint32(e^4)+8))
	co = ox
	goto aX
cZ:
	gd = 28
	goto c0
c1:
	bv = -2
	goto c2
c3:
	gi = *(*int32)(unsafe.Add(a, uint32(cp)))
	oA = *(*int32)(unsafe.Add(a, uint32(gi&-8+gi&7<<2)+4))
	if oA == e {
		a4 = cp
		a5 = cq
		goto N
	}
	goto c4
c6:
	gt = *(*int32)(unsafe.Add(a, uint32(ct)))
	oB = *(*int32)(unsafe.Add(a, uint32(gt&-8+gt&7<<2)+4))
	if oB == e {
		a4 = ct
		a5 = gr
		goto N
	}
	goto c7
c9:
	oD = *(*int32)(unsafe.Add(a, uint32(cv)))
	gz = oD
	goto da
cR:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	cy = l0 + 1104
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if cy == oH {
		goto db
	}
dc:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cA = l0 + 1128
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if cA == oI {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto cS
db:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = cz + 3936
	gB = *(*int32)(unsafe.Add(a, uint32(cz)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = gB
	*(*int32)(unsafe.Add(a, uint32(gB))) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+3940)) = cy
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = cB + 3816
	gC = *(*int32)(unsafe.Add(a, uint32(cB)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = gC
	*(*int32)(unsafe.Add(a, uint32(gC))) = cA
	*(*int32)(unsafe.Add(a, uint32(cB)+3820)) = cA
	goto de
i:
	cC = g
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if oR&16 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	oS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if oS == e {
		aa = k
		ab = gD
		goto g
	}
	oT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oT == e {
		gI = k
		goto aO
	}
	oU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if oU == e {
		gH = k
		goto aP
	}
	oV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if e == oV {
		goto dg
	}
	oW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if oW == e {
		gG = k
		goto aQ
	}
	oX = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if e == oX {
		goto dh
	}
	oY = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if oY == e {
		gF = k
		goto aR
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if oZ != e {
		cC = k
		goto df
	}
	aa = k
	ab = 7
	goto g
cA:
	ac = g
	am = 3
	goto p
cB:
	ac = g
	am = 5
	goto p
dg:
	aa = k
	ab = 3
	goto g
dh:
	aa = k
	ab = 5
	goto g
co:
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(ac+am<<1)+36)))
	gJ = o4
	goto cp
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	u = 1
	goto b
a:
	u = 0
	goto b
d:
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if xc&1 == 0 {
		goto j
	}
	xd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	la = *(*int32)(unsafe.Add(a, uint32(l1)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	ld = 48
	if lc&ld == ld {
		goto di
	}
	le = 1023
	lf = int32(uint32(lc)>>11) & le
	if lf == le {
		goto dj
	}
	lg = lf
dk:
	lh = lg
dl:
	if xd != lh-1 {
		goto j
	}
	m.StepsLeft = b - 1
	xh = Fn6993(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if xh != 0 {
		goto j
	}
	goto a
Y:
	xb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(xb-4))) = eI
	goto d
aY:
	xa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, xa+24248, l0)
	a = m.M
	b = m.StepsLeft
	eI = k8
	eJ = k9
	goto Y
e:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	iF = G & 1
	if iF != 0 {
		goto aZ
	}
	iG = 3
	if R&iG == iG {
		goto dm
	}
	if R&4 == 0 {
		goto a0
	}
	iH = 1
	if int32(uint32(G&2)>>(uint(iH)%32)) == int32(uint32(R&8)>>3) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	u = iH
	goto b
dn:
	sa = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sb
	goto a
Z:
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(r8))) = r9
	goto a
bn:
	o7 = *(*int32)(unsafe.Add(a, uint32(h)))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7)+8)))
	if o8&2 == 0 {
		goto a1
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gL&7 == 4 {
		goto do
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 63
	u = 1
	goto b
a1:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if ad&80 != 0 {
		goto dq
	}
	gM = ad & 464
dr:
	if gM == 0 {
		goto ds
	}
	if ad&128 == 0 {
		goto dt
	}
	bx = ad
du:
	if bx&256 != 0 {
		av = bx
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cD = bx | 256
dv:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cD)
	av = cD
a2:
	gP = 4
	gQ = av & gP
	if int32(uint32(gQ)>>2) != 0 {
		goto dw
	}
	by = av&65523 | gP
dx:
	gR = by & 1
	if gR != 0 {
		goto dy
	}
	gS = 0
dz:
	if gS == 0 {
		goto dA
	}
	aw = av
dB:
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	cG = 1
	gT = 2
	if aw&80 != 0 {
		goto dC
	}
	gU = 8
dD:
	cH = int32(uint32(aw)>>(uint(cG)%32))&cG | int32(uint32(aw)>>(uint(gT)%32))&gT | gU
	if base.B2i32(cF&cG == 0)|base.B2i32(cH != 7) != 0 {
		goto dE
	}
	C = int32(uint32(cF) >> 1)
	gV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = gV - 16
	pa = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if uint32(C) < uint32(pa) {
		goto dF
	}
	a6 = C + 1
	ax = 2
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if gY&4 != 0 {
		an = ax
		goto q
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cJ = gZ - 16
	g0 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(a6) < 1001 {
		goto aa
	}
	if 268435453 < uint32(a6) {
		an = ax
		goto q
	}
	g1 = int32(uint32(a6) >> 3)
	if uint32(g1) <= 1 {
		goto aa
	}
	cK = g1 - 1
	if uint32(g0) < uint32(cK) {
		an = ax
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if pd&128 != 0 {
		goto dG
	}
	if uint32(cL) < uint32(cK) {
		an = ax
		goto q
	}
aa:
	if base.B2i32(gY&16384 == 0)|g0 != 0 {
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(gX)))
	bA = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(pf+56)))
	pg = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if pg != h {
		goto dH
	}
	cO = bA + 1140
a3:
	pk = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if pk != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, h)
	a = m.M
	b = m.StepsLeft
ab:
	m.StepsLeft = b - 1
	pl = Fn6989(m, h, l0, a6)
	a = m.M
	b = m.StepsLeft
	an = pl
q:
	switch an {
	case 0:
		u = 0
		goto b
	case 1:
		goto dI
	default:
	}
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	hq = qa
dJ:
	if hq&384 != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	qK = Fn5893(m, l0, l1, l2, cH, c+60)
	a = m.M
	b = m.StepsLeft
	if qK == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	qL = *(*int32)(unsafe.Add(a, uint32(bH)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	hL = int32(uint32(qM)>>6) & 31
	if uint32(J) < uint32(hL) {
		goto dL
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	hM = qN + (J-hL)<<3
dM:
	eN = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(hM))) = eN
	if uint64(eN) < 18446743571198377984 {
		goto O
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eN)&-1048576)))
	if o == 0 {
		goto O
	}
	da = 1
	hN = *(*int32)(unsafe.Add(a, uint32(o)+188))
	db = bH | 0
	if hN != db {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if uint32(J) < uint32(aA) {
		goto dN
	}
	qP = *(*int32)(unsafe.Add(a, uint32(o)+196))
	hP = qP + aA
	if uint32(hP) < uint32(J) {
		goto ac
	}
	dc = J + da
	dd = hP
dO:
	if uint32(J) < uint32(aA) {
		goto dP
	}
	de = aA
dQ:
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = de
	if uint32(dc) < uint32(dd) {
		goto dR
	}
	hQ = dc
dS:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = hQ - de
O:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	hR = t & 1
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if qV&80 != 0 {
		goto dT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	rh = *(*int32)(unsafe.Add(a, uint32(dk)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	if rj == 25358736 {
		goto dU
	}
	bQ = 1
	ih = *(*int32)(unsafe.Add(a, uint32(l1)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	rr = *(*int32)(unsafe.Add(a, uint32(ii)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(rs)+4)))
	if rt&bQ == 0 {
		bR = bQ
		goto ad
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+10)))
	if ru&1 != 0 {
		bR = bQ
		goto ad
	}
	lB = *(*int64)(unsafe.Add(a, uint32(ih+16)))
	if base.B2i32(lB&-4294967296 == -523986010112)|base.B2i32(lB&4294967295 == 0) != 0 {
		bR = bQ
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rv = Fn5902(m, l0, l1, 65536)
	a = m.M
	b = m.StepsLeft
	bR = rv
ad:
	if bR == 0 {
		goto a
	}
	rw = *(*int32)(unsafe.Add(a, uint32(l1)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	ij = *(*int32)(unsafe.Add(a, uint32(rz)+8))
	if ij == 0 {
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	rA = Fn7003(m, l0, ik, l1, l2, 8637704)
	a = m.M
	b = m.StepsLeft
	if rA != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	rB = Fn5900(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	goto a
do:
	o9 = *(*int32)(unsafe.Add(a, uint32(gL&-8)+4))
	if o9 == -3 {
		goto a1
	}
	goto dp
dq:
	gM = 0
	goto dr
ds:
	if ad&64 == 0 {
		goto dV
	}
	bw = ad
dW:
	if bw&16 != 0 {
		av = bw
		goto a2
	}
	cD = bw&65487 | 16
	goto dv
dV:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	gN = ad | 64
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gN)
	bw = gN
	goto dW
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	gO = ad | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gO)
	bx = gO
	goto du
dw:
	by = av
	goto dx
dy:
	gS = gQ
	goto dz
dA:
	if gR != 0 {
		goto dX
	}
	cE = by&65532 | 1
dY:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cE)
	aw = cE
	goto dB
dX:
	cE = by
	goto dY
dC:
	gU = int32(uint32(aw)>>3) & 4
	goto dD
dE:
	hq = aw
	goto dJ
ae:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	po = *(*int32)(unsafe.Add(a, uint32(hc-16)))
	hd = hc + C<<3
	lx = *(*int64)(unsafe.Add(a, uint32(hd)))
	if uint64(lx) < 18446743571198377984 {
		goto t
	}
	a7 = base.I32_wrap_i64(lx)
	bC = a7 & -1048576
	pp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if pp != 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bC)+32))
	pq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)+8))))
	if pq == 0 {
		goto t
	}
	pr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC+int32(uint32(a7)>>6)&16380-192)))))
	if int32(uint32(pr)>>(uint(int32(uint32(a7)>>3))%32))&1 != 0 {
		goto t
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+16)))
	if ps == 1 {
		goto dZ
	}
d0:
	px = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	py = int32(*(*uint8)(unsafe.Add(a, uint32(a7&-4096)+4)))
	pz = *(*int32)(unsafe.Add(a, uint32(py<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, px, a7, pz)
	a = m.M
	b = m.StepsLeft
t:
	eM = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(hd))) = eM
	if uint64(eM) < 18446743571198377984 {
		goto a4
	}
	he = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eM)&-1048576)))
	if he == 0 {
		goto a4
	}
	hf = 1
	m.StepsLeft = b - 1
	Fn1174(m, he, hb, hf, int32(uint32(po)>>21)+C, hf)
	a = m.M
	b = m.StepsLeft
a4:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	pA = *(*int32)(unsafe.Add(a, uint32(cU)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	if pC == 25358736 {
		goto d1
	}
	cV = 0
	bD = 1
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	pH = *(*int32)(unsafe.Add(a, uint32(hk)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI)+4)))
	if pJ&bD == cV {
		bE = bD
		goto af
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+10)))
	if pK&1 != 0 {
		bE = bD
		goto af
	}
	ly = *(*int64)(unsafe.Add(a, uint32(hj+16)))
	if base.B2i32(ly&-4294967296 == -523986010112)|base.B2i32(ly&4294967295 == 0) != 0 {
		bE = bD
		goto af
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pL = Fn5902(m, l0, l1, 65536)
	a = m.M
	b = m.StepsLeft
	bE = pL
af:
	if bE == 0 {
		u = cV
		goto b
	}
	pM = *(*int32)(unsafe.Add(a, uint32(l1)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	hl = *(*int32)(unsafe.Add(a, uint32(pP)+8))
	if hl == 0 {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if hm == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 48
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pQ
	m.StepsLeft = b - 1
	pR = Fn7003(m, l0, hm, l1, c+72, c+40)
	a = m.M
	b = m.StepsLeft
	if pR == 0 {
		goto d2
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(p8))) = p9
	goto j
a5:
	cS = g8
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cS))) = -506806140927
	g9 = cS + 8
	ha = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g9 != ha+cR<<3 {
		cS = g9
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ha-12))) = cR
	goto ae
dF:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if uint32(C) < uint32(cI) {
		goto ae
	}
	if uint32(cI) < uint32(C) {
		goto d4
	}
	gW = gV
d5:
	cR = C + 1
	g8 = gW + cI<<3
	goto a5
d4:
	pb = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = pb | 128
	pc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gW = pc
	goto d5
dI:
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cP = g6 - 16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if uint32(C) < uint32(cQ) {
		goto ae
	}
	if uint32(cQ) < uint32(C) {
		goto d6
	}
	g7 = g6
d7:
	cR = a6
	g8 = g7 + cQ<<3
	goto a5
d8:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	if cL == 0 {
		an = ax
		goto q
	}
	g2 = cL
	cM = gZ
	cN = cK
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = *(*int64)(unsafe.Add(a, uint32(cM)))
	lw = lv & -4294967296
	if base.B2i32(base.I32_wrap_i64(lv) != 1)&base.B2i32(lw == -506806140928) != 0 {
		goto d8
	}
	if lw != -506806140928 {
		goto ea
	}
	g4 = cN
eb:
	g5 = g2 - 1
	if g5 != 0 {
		g2 = g5
		cM = cM + 8
		cN = g4
		goto d9
	}
	an = ax
	goto q
ea:
	g3 = cN - 1
	if g3 == 0 {
		goto aa
	}
	g4 = g3
	goto eb
ec:
	cO = bA + 1148
	goto a3
dH:
	ph = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	if ph != 0 {
		goto ed
	}
ee:
	pj = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	if h != pj {
		goto ab
	}
	cO = bA + 1156
	goto a3
ed:
	pi = *(*int32)(unsafe.Add(a, uint32(bB)+36))
	if h == pi {
		goto ec
	}
	goto ee
d6:
	pm = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = pm | 128
	pn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g7 = pn
	goto d7
dZ:
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+68))
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv+172)))
	if pu != pw {
		goto t
	}
	goto d0
d1:
	pD = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	hg = pD - 16
	pE = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	if uint32(C) < uint32(pE) {
		goto j
	}
	hh = C + 1
	if hh < 0 {
		goto ef
	}
	hi = hg
eg:
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = hh
	goto j
ef:
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, pF+24248, l0)
	a = m.M
	b = m.StepsLeft
	pG = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	hi = pG - 16
	goto eg
d2:
	hn = *(*int32)(unsafe.Add(a, uint32(l1)))
	pS = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	ho = pS - 16
	pT = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = pT | 128
	pU = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	hp = pU + C<<3
	lz = *(*int64)(unsafe.Add(a, uint32(hp)))
	if uint64(lz) < 18446743571198377984 {
		goto u
	}
	a8 = base.I32_wrap_i64(lz)
	bF = a8 & -1048576
	pV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if pV != 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	pW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)+8))))
	if pW == 0 {
		goto u
	}
	pX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF+int32(uint32(a8)>>6)&16380-192)))))
	if int32(uint32(pX)>>(uint(int32(uint32(a8)>>3))%32))&1 != 0 {
		goto u
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	if pY == 1 {
		goto eh
	}
ei:
	p3 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8&-4096)+4)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, p3, a8, p5)
	a = m.M
	b = m.StepsLeft
u:
	*(*int64)(unsafe.Add(a, uint32(hp))) = -506806140927
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p7
	u = cV
	goto b
eh:
	pZ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+68))
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1+172)))
	if p0 != p2 {
		goto u
	}
	goto ei
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 32
	qb = *(*int32)(unsafe.Add(a, uint32(l1)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb&-1048576)))
	qd = m.G0
	ay = qd - 16
	m.G0 = ay
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1314)))
	if uint32(base.B2i32(qc == 0)) < uint32(qe) {
		goto ej
	}
	m.StepsLeft = b - 1
	qj = Fn3396(m, l0, 31)
	a = m.M
	b = m.StepsLeft
	v = qj
ag:
	if v != 0 {
		goto ek
	}
el:
	m.G0 = ay + 16
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 40
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = qo
	if v == 0 {
		goto Z
	}
	hu = *(*int32)(unsafe.Add(a, uint32(v)))
	if hu != 0 {
		goto em
	}
	hw = 0
en:
	hx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if hx != 0 {
		goto eo
	}
	hz = 0
ep:
	if hw|hz == 1 {
		goto eq
	}
er:
	m.StepsLeft = b - 1
	qx = Fn5893(m, l0, l1, l2, cH, c+60)
	a = m.M
	b = m.StepsLeft
	if qx == 0 {
		goto Z
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	qy = *(*int32)(unsafe.Add(a, uint32(bG)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+4))
	hF = int32(uint32(qz)>>6) & 31
	if uint32(I) < uint32(hF) {
		goto es
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hG = qA + (I-hF)<<3
et:
	*(*int64)(unsafe.Add(a, uint32(hG))) = base.I64_extend_i32_u(hE) | -502511173632
	n = *(*int32)(unsafe.Add(a, uint32(hE&-1048576)))
	if n != 0 {
		goto eu
	}
ev:
	qI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qJ
	goto O
ej:
	cX = a9 + 1472
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	qf = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)))
	hr = cY + 24
	if !(uint32(hr) <= uint32(qf)) {
		m.StepsLeft = b - 1
		qi = Fn3395(m, l0, 3, 31, 16, cX)
		a = m.M
		b = m.StepsLeft
		v = qi
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hr
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX | 3
	qg = *(*int32)(unsafe.Add(a, uint32(a9)+1488))
	hs = qg + 1
	*(*int32)(unsafe.Add(a, uint32(a9)+1488)) = hs
	ht = cY + 8
	if hs != 200 {
		v = ht
		goto ag
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ba)+156))
	*(*int32)(unsafe.Add(a, uint32(a9)+1480)) = qh
	*(*int32)(unsafe.Add(a, uint32(ba)+156)) = cX
	v = ht
	goto ag
ek:
	qk = *(*int32)(unsafe.Add(a, uint32(c+92)))
	ql = *(*int32)(unsafe.Add(a, uint32(c+80)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(cZ))
	if cZ == qm {
		goto ah
	}
	qn = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if qn != 0 {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ&-1048576)))
	if c0 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = v
	m.StepsLeft = b - 1
	Fn1422(m, c0, c0+128, ay+12, 20)
	a = m.M
	b = m.StepsLeft
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c1
	if c1 == 0 {
		goto a6
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1&-1048576)))
	if c2 == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = v + 4
	m.StepsLeft = b - 1
	Fn1422(m, c2, c2+128, ay+8, 20)
	a = m.M
	b = m.StepsLeft
a6:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	goto el
em:
	qp = *(*int32)(unsafe.Add(a, uint32(hu)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	hv = *(*int32)(unsafe.Add(a, uint32(qq)))
	hw = base.B2i32(hv != 25515568) & base.B2i32(hv != 25515592)
	goto en
eo:
	qr = *(*int32)(unsafe.Add(a, uint32(hx)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	hy = *(*int32)(unsafe.Add(a, uint32(qs)))
	hz = base.B2i32(hy != 25515568) & base.B2i32(hy != 25515592)
	goto ep
eq:
	c3 = 131072
	qt = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(qt)))
	hA = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if c3 != hA&c3 {
		goto ew
	}
	hD = 1
ex:
	if hD == 0 {
		goto Z
	}
	goto er
ew:
	qu = *(*int32)(unsafe.Add(a, uint32(c4)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	hC = 31
	m.StepsLeft = b - 1
	qw = Fn5878(m, l0, l1, c3|hA, qv, int32(uint32(hB)>>6)&(hB<<27>>(uint(hC)%32))&hC)
	a = m.M
	b = m.StepsLeft
	hD = qw
	goto ex
es:
	hG = bG + I<<3 + 16
	goto et
eu:
	c5 = 1
	hH = *(*int32)(unsafe.Add(a, uint32(n)+188))
	c6 = bG | 0
	if hH != c6 {
		goto ai
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(I) < uint32(az) {
		goto ey
	}
	qC = *(*int32)(unsafe.Add(a, uint32(n)+196))
	hJ = qC + az
	if uint32(hJ) < uint32(I) {
		goto ai
	}
	c7 = I + c5
	c8 = hJ
ez:
	if uint32(I) < uint32(az) {
		goto eA
	}
	c9 = az
eB:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = c9
	if uint32(c7) < uint32(c8) {
		goto eC
	}
	hK = c7
eD:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = hK - c9
eE:
	goto ev
ai:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if qD != 1 {
		goto aj
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c6&-1048576)))
	if qE != 0 {
		goto aj
	}
	if hH != 0 {
		goto eF
	}
eG:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = c5
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = c6
	qG = *(*int32)(unsafe.Add(a, uint32(n)+172))
	qH = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(qG) < uint32(qH) {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 21)
	a = m.M
	b = m.StepsLeft
aj:
	goto eE
ey:
	hI = I + c5
	if uint32(hI) < uint32(az) {
		goto ai
	}
	qB = *(*int32)(unsafe.Add(a, uint32(n)+196))
	c7 = hI
	c8 = qB + az
	goto ez
eA:
	c9 = I
	goto eB
eC:
	hK = c8
	goto eD
eH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	m.StepsLeft = b - 1
	qF = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if qF == 0 {
		goto eH
	}
	goto eG
dL:
	hM = bH + J<<3 + 16
	goto dM
ac:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if qQ != 1 {
		goto ak
	}
	qR = *(*int32)(unsafe.Add(a, uint32(db&-1048576)))
	if qR != 0 {
		goto ak
	}
	if hN != 0 {
		goto eI
	}
eJ:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = da
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = db
	qT = *(*int32)(unsafe.Add(a, uint32(o)+172))
	qU = *(*int32)(unsafe.Add(a, uint32(o)+184))
	if uint32(qT) < uint32(qU) {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 21)
	a = m.M
	b = m.StepsLeft
ak:
	goto O
dN:
	hO = J + da
	if uint32(hO) < uint32(aA) {
		goto ac
	}
	qO = *(*int32)(unsafe.Add(a, uint32(o)+196))
	dc = hO
	dd = qO + aA
	goto dO
dP:
	de = J
	goto dQ
dR:
	hQ = dd
	goto dS
eK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	m.StepsLeft = b - 1
	qS = Fn1126(m, o+160, o+188)
	a = m.M
	b = m.StepsLeft
	if qS == 0 {
		goto eK
	}
	goto eJ
dT:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	qW = *(*int32)(unsafe.Add(a, uint32(df)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	if qY == 25358736 {
		goto eL
	}
	bL = 1
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	q6 = *(*int32)(unsafe.Add(a, uint32(h3)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(q7)+4)))
	if q8&bL == 0 {
		bM = bL
		goto al
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+10)))
	if q9&1 != 0 {
		bM = bL
		goto al
	}
	lA = *(*int64)(unsafe.Add(a, uint32(h2+16)))
	if base.B2i32(lA&-4294967296 == -523986010112)|base.B2i32(lA&4294967295 == 0) != 0 {
		bM = bL
		goto al
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ra = Fn5902(m, l0, l1, 65536)
	a = m.M
	b = m.StepsLeft
	bM = ra
al:
	if bM == 0 {
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l1)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	h4 = *(*int32)(unsafe.Add(a, uint32(re)+8))
	if h4 == 0 {
		goto d
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if h5 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	rf = Fn7003(m, l0, h5, l1, l2, c+40)
	a = m.M
	b = m.StepsLeft
	if rf != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	rg = Fn5900(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	goto a
eL:
	qZ = *(*int32)(unsafe.Add(a, uint32(df)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ-4)))
	if hR != 0 {
		bK = int32(uint32(t) >> 1)
		goto a7
	}
	if t&6 != 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if dg&512 == 0 {
		goto d
	}
	if dg&2048 != 0 {
		bK = int32(uint32(dg) >> 16)
		goto a7
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(t)))
	if hS&64 != 0 {
		goto eM
	}
	ao = q1
eN:
	bI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hS&1024 != 0 {
		goto eO
	}
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	hX = (q4 + 208) & 255
	if uint32(bI) < 2 {
		bJ = hX
		goto am
	}
	hY = hX
	di = ao + 2
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	hZ = hY*10 + (q5+208)&255
	h0 = di + 2
	if uint32(h0) < uint32(ao+bI<<1) {
		hY = hZ
		di = h0
		goto eP
	}
	bJ = hZ
am:
	bK = bJ
a7:
	if uint32(bK) < uint32(q0) {
		goto d
	}
	h1 = df + 12
	dj = bK + 1
	if 0 <= dj {
		eI = dj
		eJ = h1
		goto Y
	}
	k8 = dj
	k9 = h1
	goto aY
eM:
	ao = t + 8
	goto eN
eO:
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	hT = (q2 - 48) & 255
	if uint32(bI) < 2 {
		bJ = hT
		goto am
	}
	hU = hT
	dh = ao + 1
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	hV = hU*10 + (q3-48)&255
	hW = dh + 1
	if uint32(hW) < uint32(ao+bI) {
		hU = hV
		dh = hW
		goto eQ
	}
	bJ = hV
	goto am
dU:
	rk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	rl = *(*int32)(unsafe.Add(a, uint32(rk-4)))
	if hR != 0 {
		bP = int32(uint32(t) >> 1)
		goto a8
	}
	if t&6 != 0 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if dl&512 == 0 {
		goto d
	}
	if dl&2048 != 0 {
		bP = int32(uint32(dl) >> 16)
		goto a8
	}
	rm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if h6&64 != 0 {
		goto eR
	}
	ap = rm
eS:
	bN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if h6&1024 != 0 {
		goto eT
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	ib = (rp + 208) & 255
	if uint32(bN) < 2 {
		bO = ib
		goto an
	}
	ic = ib
	dn = ap + 2
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(dn))))
	id = ic*10 + (rq+208)&255
	ie = dn + 2
	if uint32(ie) < uint32(ap+bN<<1) {
		ic = id
		dn = ie
		goto eU
	}
	bO = id
an:
	bP = bO
a8:
	if uint32(bP) < uint32(rl) {
		goto d
	}
	ig = dk + 12
	do = bP + 1
	if do < 0 {
		k8 = do
		k9 = ig
		goto aY
	}
	eI = do
	eJ = ig
	goto Y
eR:
	ap = t + 8
	goto eS
eT:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	h7 = (rn - 48) & 255
	if uint32(bN) < 2 {
		bO = h7
		goto an
	}
	h8 = h7
	dm = ap + 1
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	h9 = h8*10 + (ro-48)&255
	ia = dm + 1
	if uint32(ia) < uint32(ap+bN) {
		h8 = h9
		dm = ia
		goto eV
	}
	bO = h9
	goto an
bp:
	io = 7
	rD = *(*int32)(unsafe.Add(a, uint32(h)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	ip = *(*int32)(unsafe.Add(a, uint32(rE)))
	if uint32(ip) < 25494368 {
		goto eW
	}
	iq = io
eX:
	if uint32(ip) < 25494080 {
		goto eY
	}
	ir = iq
eZ:
	G = ir
	goto aK
bo:
	rC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	il = *(*int32)(unsafe.Add(a, uint32(rC-16)))
	if il&32 != 0 {
		goto e0
	}
	im = 7
e1:
	if il&64 != 0 {
		goto e2
	}
	in = im
e3:
	G = in
	goto aK
e0:
	im = 6
	goto e1
e2:
	in = 2
	goto e3
eW:
	iq = 2
	goto eX
eY:
	ir = io
	goto eZ
bq:
	it = is | 4
	goto br
bs:
	iu = F & 4
	goto bt
bu:
	if E&8 != 0 {
		goto e4
	}
	iv = 0
e5:
	if int32(uint32(G)>>2) != int32(uint32(F&32)>>5) {
		goto e6
	}
	iw = 0
e7:
	if iv|iw != 0 {
		goto e
	}
	if F&64 != 0 {
		goto e8
	}
	iA = Q
e9:
	if iA&255 != 1 {
		goto H
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if rV&16 == 0 {
		goto H
	}
	goto e
e4:
	iv = base.B2i32(Q&255 == 1)
	goto e5
e6:
	iw = F & 16
	goto e7
e8:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = rF
	aB = c + 72
	switch Q&255 - 3 {
	case 0:
		goto fa
	case 1:
		goto fb
	default:
	}
	if E&24 == 0 {
		goto fc
	}
	if E&16 == 0 {
		goto fd
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l1)))
	rL = *(*int32)(unsafe.Add(a, uint32(iz)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	ds = *(*int32)(unsafe.Add(a, uint32(rM)))
	if ds == 25358736 {
		goto fe
	}
	if ds == 25454128 {
		goto ff
	}
	if ds != 25454104 {
		goto fg
	}
	m.StepsLeft = b - 1
	rP = Fn5265(m, l1, l2, aB)
	a = m.M
	b = m.StepsLeft
	if rP != 0 {
		goto ao
	}
	aC = 0
v:
	if aC == 0 {
		goto dn
	}
	xz = *(*int64)(unsafe.Add(a, uint32(c)+72))
	xA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rT
	if xz != xA {
		goto e
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	iA = rU
	goto e9
fg:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8615185
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aC = 1
	goto v
fa:
	rQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+12))
	xy = *(*int64)(unsafe.Add(a, uint32(rR+E<<3)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = xy
	goto ao
fb:
	rG = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	rH = Fn6154(m, rG, l0, E, aB)
	a = m.M
	b = m.StepsLeft
	aC = rH
	goto v
fc:
	dq = int32(uint32(E) >> 8)
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	rI = *(*int32)(unsafe.Add(a, uint32(dr)))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	ix = int32(uint32(rJ)>>6) & 31
	if uint32(dq) < uint32(ix) {
		goto fh
	}
	rK = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	iy = rK + (dq-ix)<<3
fi:
	xx = *(*int64)(unsafe.Add(a, uint32(iy)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = xx
	aC = 1
	goto v
fh:
	iy = dr + dq<<3 + 16
	goto fi
fe:
	rN = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(rN-4)))
	if dt < 0 {
		goto fj
	}
	lC = base.I64_extend_i32_u(dt) | -541165879296
fk:
	*(*int64)(unsafe.Add(a, uint32(aB))) = lC
	aC = 1
	goto v
fj:
	lC = base.I64_reinterpret_f64(base.F64_convert_i32_u(dt))
	goto fk
ff:
	m.StepsLeft = b - 1
	rO = Fn5259(m, l0, l1, l2, aB)
	a = m.M
	b = m.StepsLeft
	if rO != 0 {
		goto ao
	}
	aC = 0
	goto v
bv:
	if E&8 == 0 {
		goto e
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = int32(uint32(E) >> 8)
	rX = *(*int32)(unsafe.Add(a, uint32(h)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	iB = int32(uint32(rY)>>6) & 31
	if uint32(du) < uint32(iB) {
		goto fl
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iC = rZ + (du-iB)<<3
fm:
	r0 = *(*int32)(unsafe.Add(a, uint32(iC)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	if rW != r1 {
		goto e
	}
	goto bw
fl:
	iC = h + du<<3 + 16
	goto fm
bx:
	iE = h + dv<<3 + 16
	goto by
aZ:
	if R&1 == 0 {
		goto fn
	}
	bT = R
fo:
	if bT&4 == 0 {
		goto fp
	}
	w = bT
fq:
	if w&80 != 0 {
		goto fr
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i1 = S & 8
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if w&384 != 0 {
		goto fs
	}
	if i1 != 0 {
		goto ft
	}
	ja = 0
fu:
	if ja == 0 {
		goto fv
	}
	aK = int32(uint32(S) >> 8)
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	tk = *(*int32)(unsafe.Add(a, uint32(aL)))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+4))
	jf = int32(uint32(tl)>>6) & 31
	if uint32(aK) < uint32(jf) {
		goto fw
	}
	tm = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	jg = tm + (aK-jf)<<3
fx:
	tn = *(*int32)(unsafe.Add(a, uint32(jg)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = to
	tp = w | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(tp)
	tq = *(*int32)(unsafe.Add(a, uint32(aL)))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+4))
	jh = int32(uint32(tr)>>6) & 31
	if uint32(aK) < uint32(jh) {
		goto fy
	}
	ts = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ji = ts + (aK-jh)<<3
fz:
	tt = *(*int32)(unsafe.Add(a, uint32(ji)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = tu
	aM = w | 384
P:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aM)
	H = aM
w:
	jj = *(*int32)(unsafe.Add(a, uint32(l2)))
	dO = 1
	jk = 2
	if H&80 != 0 {
		goto fA
	}
	jl = 8
fB:
	bb = int32(uint32(H)>>(uint(dO)%32))&dO | int32(uint32(H)>>(uint(jk)%32))&jk | jl
	if base.B2i32(jj&dO == 0)|base.B2i32(bb != 7) != 0 {
		d1 = H
		goto a9
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if tv != 3 {
		d1 = H
		goto a9
	}
	T = int32(uint32(jj) >> 1)
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	jm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bY = jm - 16
	tw = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if uint32(T) < uint32(tw) {
		goto fC
	}
	bc = T + 1
	aN = 2
	jo = *(*int32)(unsafe.Add(a, uint32(D)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	if jp&4 != 0 {
		aq = aN
		goto r
	}
	jq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dQ = jq - 16
	jr = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	if uint32(bc) < 1001 {
		goto ap
	}
	if 268435453 < uint32(bc) {
		aq = aN
		goto r
	}
	js = int32(uint32(bc) >> 3)
	if uint32(js) <= 1 {
		goto ap
	}
	dR = js - 1
	if uint32(jr) < uint32(dR) {
		aq = aN
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if tz&128 != 0 {
		goto fD
	}
	if uint32(dS) < uint32(dR) {
		aq = aN
		goto r
	}
ap:
	if base.B2i32(jp&16384 == 0)|jr != 0 {
		goto aq
	}
	tA = *(*int32)(unsafe.Add(a, uint32(jo)))
	bZ = *(*int32)(unsafe.Add(a, uint32(tA)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(tB+56)))
	tC = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if tC != D {
		goto fE
	}
	dV = bZ + 1140
ba:
	tG = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if tG != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, D)
	a = m.M
	b = m.StepsLeft
aq:
	m.StepsLeft = b - 1
	tH = Fn6989(m, D, l0, bc)
	a = m.M
	b = m.StepsLeft
	aq = tH
r:
	switch aq {
	case 0:
		u = 0
		goto b
	case 1:
		goto fF
	default:
	}
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	d1 = tW
a9:
	if d1&384 != 0 {
		goto fG
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if t7 == 1 {
		goto fH
	}
	m.StepsLeft = b - 1
	uM = Fn5893(m, l0, l1, l2, bb, c+60)
	a = m.M
	b = m.StepsLeft
	if uM == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	uN = *(*int32)(unsafe.Add(a, uint32(b5)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+4))
	j3 = int32(uint32(uO)>>6) & 31
	if uint32(L) < uint32(j3) {
		goto fI
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	j4 = uP + (L-j3)<<3
fJ:
	eR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j4))) = eR
	if uint64(eR) < 18446743571198377984 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eR)&-1048576)))
	if q == 0 {
		goto k
	}
	ed = 1
	j5 = *(*int32)(unsafe.Add(a, uint32(q)+188))
	ee = b5 | 0
	if j5 != ee {
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if uint32(L) < uint32(aQ) {
		goto fK
	}
	uR = *(*int32)(unsafe.Add(a, uint32(q)+196))
	j7 = uR + aQ
	if uint32(j7) < uint32(L) {
		goto ar
	}
	ef = L + ed
	eg = j7
fL:
	if uint32(L) < uint32(aQ) {
		goto fM
	}
	eh = aQ
fN:
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = eh
	if uint32(ef) < uint32(eg) {
		goto fO
	}
	j8 = ef
fP:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = j8 - eh
k:
	kU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if kU&1 == 0 {
		goto x
	}
	kV = int32(uint32(kU) >> 1)
	kW = *(*int32)(unsafe.Add(a, uint32(l1)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	eG = kX - 16
	wP = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if uint32(wP) <= uint32(kV) {
		goto as
	}
	kY = kV << 3
	eT = *(*int64)(unsafe.Add(a, uint32(kX+kY)))
	wQ = base.B2i32(eT&-4294967296 == -506806140928)
	if wQ&base.B2i32(base.I32_wrap_i64(eT) != 1) == 0 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	u = 1
	goto b
a0:
	iI = 1
	if R&384 == 0 {
		goto fR
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	u = iI
	goto b
fT:
	if G&4 != 0 {
		goto aZ
	}
	iK = 48
	if R&iK == iK {
		goto fU
	}
	if R&64 != 0 {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	u = 1
	goto b
fR:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if int32(uint32(aD&8)>>3)&base.B2i32(iJ == 1) == 0 {
		goto fT
	}
	goto fS
fU:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	u = iI
	goto b
fV:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = sc
	ae = c + 72
	switch iJ&255 - 3 {
	case 0:
		goto fX
	case 1:
		goto fY
	default:
	}
	if aD&24 == 0 {
		goto fZ
	}
	if aD&16 == 0 {
		goto f0
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l1)))
	si = *(*int32)(unsafe.Add(a, uint32(iN)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	dy = *(*int32)(unsafe.Add(a, uint32(sj)))
	if dy == 25358736 {
		goto f1
	}
	if dy == 25454128 {
		goto f2
	}
	if dy != 25454104 {
		goto f3
	}
	m.StepsLeft = b - 1
	sm = Fn5265(m, l1, l2, ae)
	a = m.M
	b = m.StepsLeft
	if sm != 0 {
		goto at
	}
	aE = 0
y:
	if aE == 0 {
		goto f4
	}
	iO = c + 40
	dA = c + 80
	lE = *(*int64)(unsafe.Add(a, uint32(ae)))
	xD = *(*int64)(unsafe.Add(a, uint32(iO)))
	if xD == int64(-9223372036854775807-1) {
		goto f5
	}
	if lE == int64(-9223372036854775807-1) {
		goto f6
	}
	m.StepsLeft = b - 1
	ss = Fn6525(m, l0, iO, ae, dA)
	a = m.M
	b = m.StepsLeft
	bS = ss
bb:
	if bS != 0 {
		goto f7
	}
f8:
	su = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(su))) = sv
	u = bS
	goto b
f3:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8615185
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aE = 1
	goto y
fX:
	sn = *(*int32)(unsafe.Add(a, uint32(l1)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)+12))
	xC = *(*int64)(unsafe.Add(a, uint32(so+aD<<3)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = xC
	goto at
fY:
	sd = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	se = Fn6154(m, sd, l0, aD, ae)
	a = m.M
	b = m.StepsLeft
	aE = se
	goto y
fZ:
	dw = int32(uint32(aD) >> 8)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	sf = *(*int32)(unsafe.Add(a, uint32(dx)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+4))
	iL = int32(uint32(sg)>>6) & 31
	if uint32(dw) < uint32(iL) {
		goto f9
	}
	sh = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	iM = sh + (dw-iL)<<3
ga:
	xB = *(*int64)(unsafe.Add(a, uint32(iM)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = xB
	aE = 1
	goto y
f9:
	iM = dx + dw<<3 + 16
	goto ga
f1:
	sk = *(*int32)(unsafe.Add(a, uint32(iN)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(sk-4)))
	if dz < 0 {
		goto gb
	}
	lD = base.I64_extend_i32_u(dz) | -541165879296
gc:
	*(*int64)(unsafe.Add(a, uint32(ae))) = lD
	aE = 1
	goto y
gb:
	lD = base.I64_reinterpret_f64(base.F64_convert_i32_u(dz))
	goto gc
f2:
	m.StepsLeft = b - 1
	sl = Fn5259(m, l0, l1, l2, ae)
	a = m.M
	b = m.StepsLeft
	if sl != 0 {
		goto at
	}
	aE = 0
	goto y
f4:
	sp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sq
	goto a
gd:
	sw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sx = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sx
	goto fW
f5:
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(base.B2i32(lE == int64(-9223372036854775807-1)))
	bS = 1
	goto bb
f6:
	sr = 0
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(sr)
	bS = 1
	goto bb
f7:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if st != 0 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 64
	goto f8
fn:
	if iF != 0 {
		goto ge
	}
	iP = 1
gf:
	iQ = R&-4 | iP
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(iQ)
	bT = iQ
	goto fo
ge:
	iP = 3
	goto gf
fp:
	if G&2 != 0 {
		goto gg
	}
	iR = 4
gh:
	iS = bT&-13 | iR
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(iS)
	w = iS
	goto fq
gg:
	iR = 12
	goto gh
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	u = 1
	goto b
n:
	wL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	wM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	wO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(wN))) = wO
	goto k
gi:
	wJ = m.G0
	ag = wJ - 1056
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 8579281
	eF = ag + 32
	m.StepsLeft = b - 1
	Fn3720(m, eF, 8452071, ag+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	wK = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, wK, 8631474, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = eF
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	wH = m.G0
	af = wH - 1056
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 8579281
	eE = af + 32
	m.StepsLeft = b - 1
	Fn3720(m, eE, 8452071, af+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(af))) = eE
	wI = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, wI, 8631474, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = eE
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	wF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	wG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wG
	goto a
au:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if vj == 1 {
		goto gk
	}
	m.StepsLeft = b - 1
	wd = Fn5893(m, l0, l1, l2, bb, c+60)
	a = m.M
	b = m.StepsLeft
	if wd == 0 {
		goto Q
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	we = *(*int32)(unsafe.Add(a, uint32(aV)))
	wf = *(*int32)(unsafe.Add(a, uint32(we)+4))
	kL = int32(uint32(wf)>>6) & 31
	if uint32(O) < uint32(kL) {
		goto gl
	}
	wg = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	kM = wg + (O-kL)<<3
gm:
	*(*int64)(unsafe.Add(a, uint32(kM))) = base.I64_extend_i32_u(kK) | -502511173632
	j = *(*int32)(unsafe.Add(a, uint32(kK&-1048576)))
	if j == 0 {
		goto z
	}
	kN = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if kN != aV {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(O) < uint32(aW) {
		goto gn
	}
	wi = *(*int32)(unsafe.Add(a, uint32(j)+196))
	kP = wi + aW
	if uint32(kP) < uint32(O) {
		goto av
	}
	ez = O + 1
	eA = kP
gp:
	if uint32(O) < uint32(aW) {
		goto gq
	}
	eB = aW
gr:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = eB
	if uint32(ez) < uint32(eA) {
		goto gs
	}
	kQ = ez
gt:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = kQ - eB
z:
	wB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	wC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wC
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 32
	uZ = *(*int32)(unsafe.Add(a, uint32(b6&-1048576)))
	u0 = m.G0
	aR = u0 - 16
	m.G0 = aR
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1314)))
	if uint32(base.B2i32(uZ == 0)) < uint32(u1) {
		goto gu
	}
	m.StepsLeft = b - 1
	u6 = Fn3396(m, l0, 31)
	a = m.M
	b = m.StepsLeft
	y = u6
aw:
	if y != 0 {
		goto gv
	}
gw:
	m.G0 = aR + 16
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = y
	if y == 0 {
		goto Q
	}
	kc = *(*int32)(unsafe.Add(a, uint32(y)))
	if kc != 0 {
		goto gx
	}
	ke = 0
gy:
	kf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if kf != 0 {
		goto gz
	}
	kh = 0
gA:
	if ke|kh != 1 {
		goto au
	}
	eo = 131072
	vf = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(vf)))
	ki = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	if eo != ki&eo {
		goto gB
	}
	kl = 1
gC:
	if kl == 0 {
		goto Q
	}
	goto au
gD:
	uX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	uY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uY
	goto a
fr:
	iT = w & 64
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aF&8 != 0 {
		goto gE
	}
	iV = 0
gF:
	if iV == 0 {
		goto gG
	}
	if iT == 0 {
		goto gH
	}
	bV = w
gI:
	if bV&16 != 0 {
		H = bV
		goto w
	}
	aM = bV&-49 | 16
	goto P
gE:
	iV = base.B2i32(iU == 1)
	goto gF
gG:
	if iT == 0 {
		goto gJ
	}
	bU = w
gK:
	if bU&16 != 0 {
		H = bU
		goto w
	}
	if G&4 != 0 {
		goto gL
	}
	iZ = 16
gM:
	aM = bU&-49 | iZ
	goto P
gJ:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = sy
	aG = c + 72
	switch iU&255 - 3 {
	case 0:
		goto gN
	case 1:
		goto gO
	default:
	}
	if aF&24 == 0 {
		goto gP
	}
	if aF&16 == 0 {
		goto gQ
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l1)))
	sE = *(*int32)(unsafe.Add(a, uint32(iY)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	dD = *(*int32)(unsafe.Add(a, uint32(sF)))
	if dD == 25358736 {
		goto gR
	}
	if dD == 25454128 {
		goto gS
	}
	if dD != 25454104 {
		goto gT
	}
	m.StepsLeft = b - 1
	sI = Fn5265(m, l1, l2, aG)
	a = m.M
	b = m.StepsLeft
	if sI != 0 {
		goto ax
	}
	aH = 0
A:
	if aH == 0 {
		goto gD
	}
	xG = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = xG
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	sM = sL | 64
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(sM)
	sN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sO
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	bU = sP
	goto gK
gT:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8615185
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aH = 1
	goto A
gN:
	sJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+12))
	xF = *(*int64)(unsafe.Add(a, uint32(sK+aF<<3)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = xF
	goto ax
gO:
	sz = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	sA = Fn6154(m, sz, l0, aF, aG)
	a = m.M
	b = m.StepsLeft
	aH = sA
	goto A
gP:
	dB = int32(uint32(aF) >> 8)
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	sB = *(*int32)(unsafe.Add(a, uint32(dC)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+4))
	iW = int32(uint32(sC)>>6) & 31
	if uint32(dB) < uint32(iW) {
		goto gU
	}
	sD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	iX = sD + (dB-iW)<<3
gV:
	xE = *(*int64)(unsafe.Add(a, uint32(iX)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = xE
	aH = 1
	goto A
gU:
	iX = dC + dB<<3 + 16
	goto gV
gR:
	sG = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(sG-4)))
	if dE < 0 {
		goto gW
	}
	lF = base.I64_extend_i32_u(dE) | -541165879296
gX:
	*(*int64)(unsafe.Add(a, uint32(aG))) = lF
	aH = 1
	goto A
gW:
	lF = base.I64_reinterpret_f64(base.F64_convert_i32_u(dE))
	goto gX
gS:
	m.StepsLeft = b - 1
	sH = Fn5259(m, l0, l1, l2, aG)
	a = m.M
	b = m.StepsLeft
	if sH != 0 {
		goto ax
	}
	aH = 0
	goto A
gL:
	iZ = 48
	goto gM
gH:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	i0 = w | 64
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(i0)
	bV = i0
	goto gI
fs:
	i2 = w & 128
	i3 = 0
	if base.B2i32(i1 == i3)|base.B2i32(dF != 1) == i3 {
		goto gY
	}
	if i2 == 0 {
		goto gZ
	}
	bX = w
g0:
	if bX&256 != 0 {
		H = bX
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aM = bX | 256
	goto P
gY:
	if i2 == 0 {
		goto g1
	}
	bW = w
g2:
	if bW&256 != 0 {
		H = bW
		goto w
	}
	dI = int32(uint32(S) >> 8)
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	sV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+4))
	i7 = int32(uint32(sW)>>6) & 31
	if uint32(dI) < uint32(i7) {
		goto g3
	}
	sX = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	i8 = sX + (dI-i7)<<3
g4:
	sY = *(*int32)(unsafe.Add(a, uint32(i8)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sZ
	aM = bW | 256
	goto P
g1:
	dG = int32(uint32(S) >> 8)
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	sQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+4))
	i4 = int32(uint32(sR)>>6) & 31
	if uint32(dG) < uint32(i4) {
		goto g5
	}
	sS = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	i5 = sS + (dG-i4)<<3
g6:
	sT = *(*int32)(unsafe.Add(a, uint32(i5)))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = sU
	i6 = w | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(i6)
	bW = i6
	goto g2
g5:
	i5 = dH + dG<<3 + 16
	goto g6
g3:
	i8 = dJ + dI<<3 + 16
	goto g4
gZ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i9 = w | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(i9)
	bX = i9
	goto g0
ft:
	ja = base.B2i32(dF == 1)
	goto fu
fv:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s0
	aI = c + 72
	switch dF&255 - 3 {
	case 0:
		goto g7
	case 1:
		goto g8
	default:
	}
	if S&24 == 0 {
		goto g9
	}
	if S&16 == 0 {
		goto ha
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l1)))
	s6 = *(*int32)(unsafe.Add(a, uint32(jd)))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	dM = *(*int32)(unsafe.Add(a, uint32(s7)))
	if dM == 25358736 {
		goto hb
	}
	if dM == 25454128 {
		goto hc
	}
	if dM != 25454104 {
		goto hd
	}
	m.StepsLeft = b - 1
	ta = Fn5265(m, l1, l2, aI)
	a = m.M
	b = m.StepsLeft
	if ta != 0 {
		goto ay
	}
	aJ = 0
B:
	if aJ != 0 {
		goto he
	}
	ti = *(*int32)(unsafe.Add(a, uint32(c)+64))
	tj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tj
	goto a
hd:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8615185
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aJ = 1
	goto B
g7:
	tb = *(*int32)(unsafe.Add(a, uint32(l1)))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+12))
	xI = *(*int64)(unsafe.Add(a, uint32(tc+S<<3)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = xI
	goto ay
g8:
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s2 = Fn6154(m, s1, l0, S, aI)
	a = m.M
	b = m.StepsLeft
	aJ = s2
	goto B
g9:
	dK = int32(uint32(S) >> 8)
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	s3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	jb = int32(uint32(s4)>>6) & 31
	if uint32(dK) < uint32(jb) {
		goto hf
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	jc = s5 + (dK-jb)<<3
hg:
	xH = *(*int64)(unsafe.Add(a, uint32(jc)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = xH
	aJ = 1
	goto B
hf:
	jc = dL + dK<<3 + 16
	goto hg
hb:
	s8 = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(s8-4)))
	if dN < 0 {
		goto hh
	}
	lG = base.I64_extend_i32_u(dN) | -541165879296
hi:
	*(*int64)(unsafe.Add(a, uint32(aI))) = lG
	aJ = 1
	goto B
hh:
	lG = base.I64_reinterpret_f64(base.F64_convert_i32_u(dN))
	goto hi
hc:
	m.StepsLeft = b - 1
	s9 = Fn5259(m, l0, l1, l2, aI)
	a = m.M
	b = m.StepsLeft
	if s9 != 0 {
		goto ay
	}
	aJ = 0
	goto B
he:
	xJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = xJ
	td = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if G&4 != 0 {
		goto hj
	}
	je = 80
hk:
	te = td&65423 | je
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(te)
	tf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	tg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(tf))) = tg
	th = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	H = th
	goto w
hj:
	je = 112
	goto hk
fw:
	jg = aL + aK<<3 + 16
	goto fx
fy:
	ji = aL + aK<<3 + 16
	goto fz
fA:
	jl = int32(uint32(H)>>3) & 4
	goto fB
az:
	jC = *(*int32)(unsafe.Add(a, uint32(l1)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(jD-16)))
	jE = jD + T<<3
	lJ = *(*int64)(unsafe.Add(a, uint32(jE)))
	if uint64(lJ) < 18446743571198377984 {
		goto C
	}
	bd = base.I32_wrap_i64(lJ)
	b1 = bd & -1048576
	tL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if tL != 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	tM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d0)+8))))
	if tM == 0 {
		goto C
	}
	tN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1+int32(uint32(bd)>>6)&16380-192)))))
	if int32(uint32(tN)>>(uint(int32(uint32(bd)>>3))%32))&1 != 0 {
		goto C
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+16)))
	if tO == 1 {
		goto hl
	}
hm:
	tT = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(bd&-4096)+4)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, tT, bd, tV)
	a = m.M
	b = m.StepsLeft
C:
	eP = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(jE))) = eP
	if uint64(eP) < 18446743571198377984 {
		goto bc
	}
	jF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eP)&-1048576)))
	if jF == 0 {
		goto bc
	}
	jG = 1
	m.StepsLeft = b - 1
	Fn1174(m, jF, jC, jG, int32(uint32(tK)>>21)+T, jG)
	a = m.M
	b = m.StepsLeft
bc:
	goto x
bd:
	dZ = jz
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(dZ))) = -506806140927
	jA = dZ + 8
	jB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if jA != jB+dY<<3 {
		dZ = jA
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(jB-12))) = dY
	goto az
fC:
	dP = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if uint32(T) < uint32(dP) {
		goto az
	}
	if uint32(dP) < uint32(T) {
		goto ho
	}
	jn = jm
hp:
	dY = T + 1
	jz = jn + dP<<3
	goto bd
ho:
	tx = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = tx | 128
	ty = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jn = ty
	goto hp
fF:
	jx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dW = jx - 16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if uint32(T) < uint32(dX) {
		goto az
	}
	if uint32(dX) < uint32(T) {
		goto hq
	}
	jy = jx
hr:
	dY = bc
	jz = jy + dX<<3
	goto bd
hs:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	if dS == 0 {
		aq = aN
		goto r
	}
	jt = dS
	dT = jq
	dU = dR
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = *(*int64)(unsafe.Add(a, uint32(dT)))
	lI = lH & -4294967296
	if base.B2i32(base.I32_wrap_i64(lH) != 1)&base.B2i32(lI == -506806140928) != 0 {
		goto hs
	}
	if lI != -506806140928 {
		goto hu
	}
	jv = dU
hv:
	jw = jt - 1
	if jw != 0 {
		jt = jw
		dT = dT + 8
		dU = jv
		goto ht
	}
	aq = aN
	goto r
hu:
	ju = dU - 1
	if ju == 0 {
		goto ap
	}
	jv = ju
	goto hv
hw:
	dV = bZ + 1148
	goto ba
fE:
	tD = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	if tD != 0 {
		goto hx
	}
hy:
	tF = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if D != tF {
		goto aq
	}
	dV = bZ + 1156
	goto ba
hx:
	tE = *(*int32)(unsafe.Add(a, uint32(b0)+36))
	if D == tE {
		goto hw
	}
	goto hy
hq:
	tI = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = tI | 128
	tJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jy = tJ
	goto hr
hl:
	tP = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+68))
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR+172)))
	if tQ != tS {
		goto C
	}
	goto hm
fG:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 40
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = tX
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if tY != 1 {
		goto hz
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if jH&8 == 0 {
		b6 = aO
		goto R
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = int32(uint32(jH) >> 8)
	t1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+4))
	jI = int32(uint32(t2)>>6) & 31
	if uint32(d2) < uint32(jI) {
		goto hA
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	jJ = t3 + (d2-jI)<<3
hB:
	d3 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	t4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if t0 != t4 {
		b6 = aO
		goto R
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	t6 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if t5 != t6 {
		b6 = aO
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d3
	goto au
hz:
	tZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = tZ
	goto R
hA:
	jJ = aO + d2<<3 + 16
	goto hB
fH:
	m.StepsLeft = b - 1
	t8 = Fn5897(m, l0, l1, l2, bb, c+60)
	a = m.M
	b = m.StepsLeft
	if t8 == 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l1)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+9)))
	if t9&200 != 0 {
		goto hC
	}
	jX = jL
	b3 = jK
hD:
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	us = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	jY = int32(uint32(us)>>6) & 31
	if uint32(K) < uint32(jY) {
		goto hE
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	d6 = ut + (K-jY)<<3
hF:
	lK = *(*int64)(unsafe.Add(a, uint32(d6)))
	if uint64(lK) < 18446743571198377984 {
		goto D
	}
	bf = base.I32_wrap_i64(lK)
	b4 = bf & -1048576
	uu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uu != 0 {
		goto D
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	uv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d7)+8))))
	if uv == 0 {
		goto D
	}
	uw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4+int32(uint32(bf)>>6)&16380-192)))))
	if int32(uint32(uw)>>(uint(int32(uint32(bf)>>3))%32))&1 != 0 {
		goto D
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+16)))
	if ux == 1 {
		goto hG
	}
hH:
	uC = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(bf&-4096)+4)))
	uE = *(*int32)(unsafe.Add(a, uint32(uD<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, uC, bf, uE)
	a = m.M
	b = m.StepsLeft
D:
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d6))) = eQ
	if uint64(eQ) < 18446743571198377984 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eQ)&-1048576)))
	if p == 0 {
		goto k
	}
	d8 = 1
	jZ = *(*int32)(unsafe.Add(a, uint32(p)+188))
	d9 = b3 | 0
	if jZ != d9 {
		goto aA
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(K) < uint32(aP) {
		goto hI
	}
	uG = *(*int32)(unsafe.Add(a, uint32(p)+196))
	j1 = uG + aP
	if uint32(j1) < uint32(K) {
		goto aA
	}
	ea = K + d8
	eb = j1
hJ:
	if uint32(K) < uint32(aP) {
		goto hK
	}
	ec = aP
hL:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = ec
	if uint32(ea) < uint32(eb) {
		goto hM
	}
	j2 = ea
hN:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = j2 - ec
hO:
	goto k
hC:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ua = m.G0
	x = ua - 32
	m.G0 = x
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ub&1 != 0 {
		goto aB
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l1)))
	uc = *(*int32)(unsafe.Add(a, uint32(jM)))
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(uc)+9)))
	if ud&128 == 0 {
		goto S
	}
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = jM
	m.StepsLeft = b - 1
	Fn7027(m, x+8, ue+2448, x+28)
	a = m.M
	b = m.StepsLeft
	jN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jN == 0 {
		goto S
	}
	uf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	if uint32(ug) <= 1 {
		goto S
	}
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	if jO == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7023(m, jO, l0, d4)
	a = m.M
	b = m.StepsLeft
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	jP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if d4&16 == 0 {
		goto hP
	}
hQ:
	jS = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	if jS&16384 != 0 {
		goto hR
	}
	jT = jS
hS:
	if jT&2048 == 0 {
		goto aB
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	jU = be & 7
	if jU == 0 {
		goto hT
	}
	jV = 1
	if be&jV != 0 {
		b9 = base.I64_extend_i32_u(int32(uint32(be)>>(uint(jV)%32))) | -541165879296
		goto aC
	}
	if jU != 4 {
		b9 = -523986010112
		goto aC
	}
	b9 = base.I64_extend_i32_u(be&-8) | -485331304448
aC:
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l0 + 52
	un = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x + 8
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = un
	m.StepsLeft = b - 1
	uo = Fn6408(m, l0, 8500780, l1, x+16)
	a = m.M
	b = m.StepsLeft
	if uo == 0 {
		goto hU
	}
hV:
	up = *(*int32)(unsafe.Add(a, uint32(x)+8))
	uq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(up))) = uq
aB:
	m.G0 = x + 32
	jW = *(*int32)(unsafe.Add(a, uint32(l1)))
	ur = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = ur
	b3 = jW
	goto hD
hP:
	xK = *(*int64)(unsafe.Add(a, uint32(c+40)))
	d5 = int32(uint32(d4) >> 8)
	uh = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	jQ = int32(uint32(uh)>>6) & 31
	if uint32(d5) < uint32(jQ) {
		goto hW
	}
	ui = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	jR = ui + (d5-jQ)<<3
hX:
	xL = *(*int64)(unsafe.Add(a, uint32(jR)))
	if xK == xL {
		goto aB
	}
	goto hQ
hW:
	jR = b2 + d5<<3 + 16
	goto hX
hR:
	uj = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6409(m, l0, b2, uj)
	a = m.M
	b = m.StepsLeft
	uk = *(*int32)(unsafe.Add(a, uint32(l1)))
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = *(*int32)(unsafe.Add(a, uint32(ul)+8))
	jT = um
	goto hS
hT:
	b9 = base.I64_extend_i32_u(be) | -489626271744
	goto aC
hU:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	goto hV
hE:
	d6 = b3 + K<<3 + 16
	goto hF
hG:
	uy = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+68))
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA+172)))
	if uz != uB {
		goto D
	}
	goto hH
aA:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if uH != 1 {
		goto aD
	}
	uI = *(*int32)(unsafe.Add(a, uint32(d9&-1048576)))
	if uI != 0 {
		goto aD
	}
	if jZ != 0 {
		goto hY
	}
hZ:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = d8
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = d9
	uK = *(*int32)(unsafe.Add(a, uint32(p)+172))
	uL = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(uK) < uint32(uL) {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
aD:
	goto hO
hI:
	j0 = K + d8
	if uint32(j0) < uint32(aP) {
		goto aA
	}
	uF = *(*int32)(unsafe.Add(a, uint32(p)+196))
	ea = j0
	eb = uF + aP
	goto hJ
hK:
	ec = K
	goto hL
hM:
	j2 = eb
	goto hN
h0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	m.StepsLeft = b - 1
	uJ = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if uJ == 0 {
		goto h0
	}
	goto hZ
fI:
	j4 = b5 + L<<3 + 16
	goto fJ
ar:
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if uS != 1 {
		goto aE
	}
	uT = *(*int32)(unsafe.Add(a, uint32(ee&-1048576)))
	if uT != 0 {
		goto aE
	}
	if j5 != 0 {
		goto h1
	}
h2:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = ed
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = ee
	uV = *(*int32)(unsafe.Add(a, uint32(q)+172))
	uW = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(uV) < uint32(uW) {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 21)
	a = m.M
	b = m.StepsLeft
aE:
	goto k
fK:
	j6 = L + ed
	if uint32(j6) < uint32(aQ) {
		goto ar
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(q)+196))
	ef = j6
	eg = uQ + aQ
	goto fL
fM:
	eh = L
	goto fN
fO:
	j8 = eg
	goto fP
h3:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h1:
	m.StepsLeft = b - 1
	uU = Fn1126(m, q+160, q+188)
	a = m.M
	b = m.StepsLeft
	if uU == 0 {
		goto h3
	}
	goto h2
gu:
	ei = bg + 1472
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	u2 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(bh)))
	j9 = ej + 24
	if !(uint32(j9) <= uint32(u2)) {
		m.StepsLeft = b - 1
		u5 = Fn3395(m, l0, 3, 31, 16, ei)
		a = m.M
		b = m.StepsLeft
		y = u5
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = j9
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei | 3
	u3 = *(*int32)(unsafe.Add(a, uint32(bg)+1488))
	ka = u3 + 1
	*(*int32)(unsafe.Add(a, uint32(bg)+1488)) = ka
	kb = ej + 8
	if ka != 200 {
		y = kb
		goto aw
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(bh)+156))
	*(*int32)(unsafe.Add(a, uint32(bg)+1480)) = u4
	*(*int32)(unsafe.Add(a, uint32(bh)+156)) = ei
	y = kb
	goto aw
gv:
	u7 = *(*int32)(unsafe.Add(a, uint32(c+92)))
	u8 = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	ek = *(*int32)(unsafe.Add(a, uint32(u8)))
	u9 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(ek))
	if ek == u9 {
		goto aF
	}
	va = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if va != 0 {
		goto aF
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek&-1048576)))
	if el == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = y
	m.StepsLeft = b - 1
	Fn1422(m, el, el+128, aR+12, 20)
	a = m.M
	b = m.StepsLeft
aF:
	em = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = em
	if em == 0 {
		goto be
	}
	en = *(*int32)(unsafe.Add(a, uint32(em&-1048576)))
	if en == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = y + 4
	m.StepsLeft = b - 1
	Fn1422(m, en, en+128, aR+8, 20)
	a = m.M
	b = m.StepsLeft
be:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	goto gw
gx:
	vb = *(*int32)(unsafe.Add(a, uint32(kc)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	kd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ke = base.B2i32(kd != 25515568) & base.B2i32(kd != 25515592)
	goto gy
gz:
	vd = *(*int32)(unsafe.Add(a, uint32(kf)))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	kg = *(*int32)(unsafe.Add(a, uint32(ve)))
	kh = base.B2i32(kg != 25515568) & base.B2i32(kg != 25515592)
	goto gA
gB:
	vg = *(*int32)(unsafe.Add(a, uint32(ep)))
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	kk = 31
	m.StepsLeft = b - 1
	vi = Fn5878(m, l0, l1, eo|ki, vh, int32(uint32(kj)>>6)&(kj<<27>>(uint(kk)%32))&kk)
	a = m.M
	b = m.StepsLeft
	kl = vi
	goto gC
h4:
	wD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	wE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wE
	goto Q
gk:
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+88)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = xM | -502511173632
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = vk
	m.StepsLeft = b - 1
	vl = Fn5897(m, l0, l1, l2, bb, c+60)
	a = m.M
	b = m.StepsLeft
	if vl == 0 {
		goto h4
	}
	km = *(*int32)(unsafe.Add(a, uint32(l1)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+9)))
	if vm&200 != 0 {
		goto h5
	}
	kz = kn
	aS = km
h6:
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vF = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	kA = int32(uint32(vF)>>6) & 31
	if uint32(N) < uint32(kA) {
		goto h7
	}
	vG = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	es = vG + (N-kA)<<3
h8:
	lL = *(*int64)(unsafe.Add(a, uint32(es)))
	if uint64(lL) < 18446743571198377984 {
		goto E
	}
	aT = base.I32_wrap_i64(lL)
	kB = aT & -1048576
	vH = *(*int32)(unsafe.Add(a, uint32(kB)))
	if vH != 0 {
		goto E
	}
	vI = *(*int32)(unsafe.Add(a, uint32(kB)+32))
	vJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vI)+8))))
	if vJ == 0 {
		goto E
	}
	et = aT & -1048576
	vK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(et|int32(uint32(aT)>>6)&16380-192)))))
	if int32(uint32(vK)>>(uint(int32(uint32(aT)>>3))%32))&1 != 0 {
		goto E
	}
	kC = *(*int32)(unsafe.Add(a, uint32(et)+32))
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(kC)+16)))
	if vL == 1 {
		goto h9
	}
ia:
	vQ = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(aT&-4096)+4)))
	vS = *(*int32)(unsafe.Add(a, uint32(vR<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, vQ, aT, vS)
	a = m.M
	b = m.StepsLeft
E:
	eS = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(es))) = eS
	if uint64(eS) < 18446743571198377984 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eS)&-1048576)))
	if i == 0 {
		goto n
	}
	kD = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if kD != aS {
		goto aG
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(N) < uint32(aU) {
		goto ib
	}
	vU = *(*int32)(unsafe.Add(a, uint32(i)+196))
	kF = vU + aU
	if uint32(kF) < uint32(N) {
		goto aG
	}
	eu = N + 1
	ev = kF
ic:
	if uint32(N) < uint32(aU) {
		goto id
	}
	ew = aU
ie:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = ew
	if uint32(eu) < uint32(ev) {
		goto ig
	}
	kG = eu
ih:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = kG - ew
	goto n
h5:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vn = m.G0
	z = vn - 32
	m.G0 = z
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if vo&1 != 0 {
		goto aH
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l1)))
	vp = *(*int32)(unsafe.Add(a, uint32(ko)))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(vp)+9)))
	if vq&128 == 0 {
		goto T
	}
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = ko
	m.StepsLeft = b - 1
	Fn7027(m, z+8, vr+2448, z+28)
	a = m.M
	b = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if kp == 0 {
		goto T
	}
	vs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	if uint32(vt) <= 1 {
		goto T
	}
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	if kq == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn7023(m, kq, l0, eq)
	a = m.M
	b = m.StepsLeft
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	kr = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eq&16 == 0 {
		goto ii
	}
ij:
	ku = *(*int32)(unsafe.Add(a, uint32(kr)+8))
	if ku&16384 != 0 {
		goto ik
	}
	kv = ku
il:
	if kv&2048 == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	kw = bi & 7
	if kw == 0 {
		goto im
	}
	kx = 1
	if bi&kx != 0 {
		ca = base.I64_extend_i32_u(int32(uint32(bi)>>(uint(kx)%32))) | -541165879296
		goto aI
	}
	if kw != 4 {
		ca = -523986010112
		goto aI
	}
	ca = base.I64_extend_i32_u(bi&-8) | -485331304448
aI:
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l0 + 52
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = z + 8
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = vA
	m.StepsLeft = b - 1
	vB = Fn6408(m, l0, 8500780, l1, z+16)
	a = m.M
	b = m.StepsLeft
	if vB == 0 {
		goto in
	}
io:
	vC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	vD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vD
aH:
	m.G0 = z + 32
	ky = *(*int32)(unsafe.Add(a, uint32(l1)))
	vE = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = vE
	aS = ky
	goto h6
ii:
	xN = *(*int64)(unsafe.Add(a, uint32(c+72)))
	er = int32(uint32(eq) >> 8)
	vu = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	ks = int32(uint32(vu)>>6) & 31
	if uint32(er) < uint32(ks) {
		goto ip
	}
	vv = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	kt = vv + (er-ks)<<3
iq:
	xO = *(*int64)(unsafe.Add(a, uint32(kt)))
	if xN == xO {
		goto aH
	}
	goto ij
ip:
	kt = b7 + er<<3 + 16
	goto iq
ik:
	vw = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6409(m, l0, b7, vw)
	a = m.M
	b = m.StepsLeft
	vx = *(*int32)(unsafe.Add(a, uint32(l1)))
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+8))
	kv = vz
	goto il
im:
	ca = base.I64_extend_i32_u(bi) | -489626271744
	goto aI
in:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	goto io
h7:
	es = aS + N<<3 + 16
	goto h8
h9:
	vM = *(*int32)(unsafe.Add(a, uint32(et)+4))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+68))
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO+172)))
	if vN != vP {
		goto E
	}
	goto ia
aG:
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if vV != 1 {
		goto n
	}
	vW = *(*int32)(unsafe.Add(a, uint32(aS&-1048576)))
	if vW != 0 {
		goto n
	}
	if kD != 0 {
		goto ir
	}
is:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aS
	vY = *(*int32)(unsafe.Add(a, uint32(i)+172))
	vZ = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(vY) < uint32(vZ) {
		goto n
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	if v0 == 0 {
		goto it
	}
iu:
	U = *(*int32)(unsafe.Add(a, uint32(i)+256))
	kI = *(*int32)(unsafe.Add(a, uint32(U)+144))
	v3 = *(*int32)(unsafe.Add(a, uint32(kI)))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+968))
	if v4 == 3 {
		goto bf
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(U)+204))
	if v5 != 99 {
		goto bf
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U)+208)) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	ex = v7 - 1
	kJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if uint32(kJ) <= uint32(ex) {
		goto iv
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8+ex<<2)))
	*(*int32)(unsafe.Add(a, uint32(U)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(U))) = v9 - -1048576
	wa = *(*int32)(unsafe.Add(a, uint32(kI)))
	ey = *(*int32)(unsafe.Add(a, uint32(wa)+68))
	wb = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ey)+1260)), base.Ui32(int32(1))))
	wc = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ey)+1276)), uint32(wc))
	m.StepsLeft = b - 1
	Fn7353(m, ey)
	a = m.M
	b = m.StepsLeft
bf:
	goto n
ib:
	kE = N + 1
	if uint32(kE) < uint32(aU) {
		goto aG
	}
	vT = *(*int32)(unsafe.Add(a, uint32(i)+196))
	eu = kE
	ev = vT + aU
	goto ic
id:
	ew = N
	goto ie
ig:
	kG = ev
	goto ih
ir:
	m.StepsLeft = b - 1
	vX = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if vX == 0 {
		goto gj
	}
	goto is
it:
	kH = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(kH)
	v1 = *(*int32)(unsafe.Add(a, uint32(i)+252))
	v2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v1)+2284)), base.Ui32(kH)))
	goto iu
iv:
	m.StepsLeft = b - 1
	Fn10874(m, ex, kJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	kM = aV + O<<3 + 16
	goto gm
av:
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if wj != 1 {
		goto z
	}
	wk = *(*int32)(unsafe.Add(a, uint32(aV&-1048576)))
	if wk != 0 {
		goto z
	}
	if kN != 0 {
		goto iw
	}
ix:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = aV
	wm = *(*int32)(unsafe.Add(a, uint32(j)+172))
	wn = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(wm) < uint32(wn) {
		goto z
	}
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+272)))
	if wo == 0 {
		goto iy
	}
iz:
	V = *(*int32)(unsafe.Add(a, uint32(j)+256))
	kS = *(*int32)(unsafe.Add(a, uint32(V)+144))
	wr = *(*int32)(unsafe.Add(a, uint32(kS)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+968))
	if ws == 3 {
		goto bg
	}
	wt = *(*int32)(unsafe.Add(a, uint32(V)+204))
	if wt != 99 {
		goto bg
	}
	wu = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V)+208)) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(V)+20))
	eC = wv - 1
	kT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if uint32(kT) <= uint32(eC) {
		goto iA
	}
	ww = *(*int32)(unsafe.Add(a, uint32(V)+8))
	wx = *(*int32)(unsafe.Add(a, uint32(ww+eC<<2)))
	*(*int32)(unsafe.Add(a, uint32(V)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(V))) = wx - -1048576
	wy = *(*int32)(unsafe.Add(a, uint32(kS)))
	eD = *(*int32)(unsafe.Add(a, uint32(wy)+68))
	wz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eD)+1260)), base.Ui32(int32(1))))
	wA = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eD)+1276)), uint32(wA))
	m.StepsLeft = b - 1
	Fn7353(m, eD)
	a = m.M
	b = m.StepsLeft
bg:
	goto z
gn:
	kO = O + 1
	if uint32(kO) < uint32(aW) {
		goto av
	}
	wh = *(*int32)(unsafe.Add(a, uint32(j)+196))
	ez = kO
	eA = wh + aW
	goto gp
gq:
	eB = O
	goto gr
gs:
	kQ = eA
	goto gt
iw:
	m.StepsLeft = b - 1
	wl = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if wl == 0 {
		goto gi
	}
	goto ix
iy:
	kR = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+272)) = uint8(kR)
	wp = *(*int32)(unsafe.Add(a, uint32(j)+252))
	wq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(wp)+2284)), base.Ui32(kR)))
	goto iz
iA:
	m.StepsLeft = b - 1
	Fn10874(m, eC, kT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if w4&1 == 0 {
		goto x
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	k3 = 48
	if k2&k3 == k3 {
		goto iB
	}
	k4 = 1023
	k5 = int32(uint32(k2)>>11) & k4
	if k5 == k4 {
		goto iC
	}
	k6 = k5
iD:
	k7 = k6
iE:
	if w5 != k7-1 {
		goto x
	}
	m.StepsLeft = b - 1
	w9 = Fn6993(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if w9 == 0 {
		goto a
	}
	goto x
fQ:
	if eT&-4294967296 == -506806140928 {
		goto as
	}
	wR = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = wR | 128
	wS = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	kZ = kY + wS
	lM = *(*int64)(unsafe.Add(a, uint32(kZ)))
	if uint64(lM) < 18446743571198377984 {
		goto F
	}
	bj = base.I32_wrap_i64(lM)
	b8 = bj & -1048576
	wT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if wT != 0 {
		goto F
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	wU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eH)+8))))
	if wU == 0 {
		goto F
	}
	wV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8+int32(uint32(bj)>>6)&16380-192)))))
	if int32(uint32(wV)>>(uint(int32(uint32(bj)>>3))%32))&1 != 0 {
		goto F
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+16)))
	if wW == 1 {
		goto iF
	}
iG:
	w1 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(bj&-4096)+4)))
	w3 = *(*int32)(unsafe.Add(a, uint32(w2<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, w1, bj, w3)
	a = m.M
	b = m.StepsLeft
F:
	*(*int64)(unsafe.Add(a, uint32(kZ))) = -506806140927
	goto as
iF:
	wX = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+68))
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ+172)))
	if wY != w0 {
		goto F
	}
	goto iG
iB:
	w6 = *(*int32)(unsafe.Add(a, uint32(k0)+8))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6-12)))
	k7 = w7
	goto iE
iC:
	m.StepsLeft = b - 1
	w8 = Fn1125(m, k1)
	a = m.M
	b = m.StepsLeft
	k6 = w8
	goto iD
di:
	xe = *(*int32)(unsafe.Add(a, uint32(la)+8))
	xf = *(*int32)(unsafe.Add(a, uint32(xe-12)))
	lh = xf
	goto dl
dj:
	m.StepsLeft = b - 1
	xg = Fn1125(m, lb)
	a = m.M
	b = m.StepsLeft
	lg = xg
	goto dk
}
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var rG, c, rH, rI, rJ, rK, aq, rL, rM, dB, rN, rO, rP, rQ, gN, bL int32
	var j, rR, rS, rT, rU, dC, rV, gO, rW, d, gP, E, dD, dE, ar, n int32
	var gQ, gR, gS, as, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, bM, bN, bO, g6, ah, g7, rX, g8, dF, x, o, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, ai, rY int32
	var rZ, r0, hr, dG, hs, ht, hu, I, at, p, hv, hw, bP, hx, hy, hz int32
	var hA, hB, dH, hC, hD, hE, hF, hG, dI, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, bQ, bR, bS, bT, bU, hS, hT, K, hU, r1, r2, r3 int32
	var dJ, hV, r4, dK, hW, hX, hY, r5, hZ, r6, h0, L, au, dL, h1, av int32
	var aw, h2, h3, h4, dM, h5, h6, h7, dN, bV, dO, dP, h8, h9, ia, ib int32
	var bW, r7, ic, r8, bX, r9, sa, sb, sc, q, y, f, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, dQ, iF, iG, F, k, iH, sd, se, sf int32
	var iI, sg, iJ, dR, iK, iL, iM, iN, sh, iO, N, ax, dS, iP, ay, az int32
	var iQ, iR, iS, dT, iT, iU, iV, dU, bY, dV, dW, iW, iX, iY, iZ, bZ int32
	var si, i0, sj, dX, sk, sl, sm, sn, so, b0, sp, sq, i1, sr, i2, dY int32
	var i3, i4, i5, i6, ss, i7, O, aA, dZ, i8, aB, aC, i9, ja, jb, d0 int32
	var jc, jd, je, d1, b1, d2, d3, jf, jg, jh, ji, b2, st, jj, su, b3 int32
	var sv, sw, b4, sx, sy, jk, sz, jl, d4, jm, jn, jo, jp, sA, jq, P int32
	var aD, d5, jr, aE, aF, js, jt, ju, d6, jv, jw, jx, d7, b5, d8, d9 int32
	var jy, jz, jA, jB, b6, sB, jC, sC, ea, sD, z, r, jD, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, aj, sE int32
	var sF, jV, sG, jW, eb, jX, jY, jZ, j0, b7, b8, sH, h, b9, sI, sJ int32
	var sK, ca, j1, j2, j3, aG, j4, j5, cb, j6, sL, sM, cc, j7, j8, j9 int32
	var sN, ec, ka, sO, aH, sP, sQ, sR, kb, kc, kd, sS, i, ke, sT, kf int32
	var Q, aI, ed, kg, aJ, aK, kh, ki, kj, ee, kk, kl, km, ef, cd, eg int32
	var eh, kn, ko, kp, kq, ce, sU, kr, sV, ei, sW, sX, sY, sZ, cf, ej int32
	var s0, ek, s1, el, s2, ks, R, aL, em, kt, aM, aN, ku, kv, kw, en int32
	var kx, ky, kz, eo, cg, ep, eq, kA, kB, kC, kD, ch, s3, s4, kE, kF int32
	var ci, s5, s6, s7, s8, cj, er, s9, es, ta, et, tb, kG, S, aO, eu int32
	var kH, aP, aQ, kI, kJ, kK, ev, kL, kM, kN, ew, ck, ex, ey, kO, kP int32
	var kQ, kR, cl, tc, td, kS, kT, cm, te, tf, tg, th, cn, ez, ti, eA int32
	var tj, eB, tk, kU, T, aR, eC, kV, aS, aT, kW, kX, kY, eD, kZ, k0 int32
	var k1, eE, co, eF, eG, k2, k3, k4, k5, cp, tl, tm, k6, k7, cq, tn int32
	var to, tp, tq, cr, eH, eI, eJ, tr, k8, U, aU, eK, k9, aV, aW, la int32
	var lb, lc, eL, ld, le, lf, eM, cs, eN, eO, lg, lh, li, lj, ct, ts int32
	var tt, lk, ll, eP, tu, tv, tw, tx, cu, eQ, eR, eS, ty, lm, V, aX int32
	var eT, ln, aY, aZ, lo, lp, lq, eU, lr, ls, lt, eV, cv, eW, eX, lu int32
	var lv, lw, lx, cw, tz, tA, ly, lz, eY, tB, tC, tD, tE, cx, eZ, e0 int32
	var e1, tF, lA, W, a0, e2, lB, a1, a2, lC, lD, lE, e3, lF, lG, lH int32
	var e4, cy, e5, e6, lI, lJ, lK, lL, cz, tG, tH, lM, lN, e7, tI, tJ int32
	var tK, tL, e8, tM, lO, lP, tN, tO, tP, tQ, tR, tS, tT, A, s, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, l8, l9, ma, mb int32
	var mc, ak, tU, tV, md, tW, me, e9, mf, mg, mh, B, t, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, al int32
	var tX, tY, mA, tZ, mB, fa, mC, mD, mE, C, u, mF, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, am, t0, t1 int32
	var mX, t2, mY, fb, mZ, m0, m1, g, v, m2, fc, m3, m4, m5, m6, fd int32
	var m7, m8, m9, fe, na, nb, nc, ff, nd, ne, fg, an, t3, t4, nf, t5 int32
	var ng, fh, nh, ni, nj, D, w, nk, nl, nm, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, ao, t6, t7, nC, t8, nD, fi int32
	var nE, nF, nG, fj, nH, t9, fk, ua, nI, X, a3, fl, nJ, a4, a5, nK int32
	var nL, nM, fm, nN, nO, nP, fn, cA, fo, fp, nQ, nR, nS, nT, cB, ub int32
	var uc, nU, nV, cC, fq, ud, ue, uf, ug, fr, nW, uh, fs, ui, nX, Y int32
	var a6, ft, nY, a7, a8, nZ, n0, n1, fu, n2, n3, n4, fv, cD, fw, fx int32
	var n5, n6, n7, n8, cE, uj, uk, n9, oa, cF, ul, um, un, uo, fy, ob int32
	var up, fz, uq, oc, Z, a9, fA, od, ba, bb, oe, of, og, fB, oh, oi int32
	var oj, fC, cG, fD, fE, ok, ol, om, on, cH, ur, us, oo, op, cI, ut int32
	var uu, uv, uw, cJ, cK, cL, bc, fF, ux, oq, uy, uz, uA, fG, or, uB int32
	var uC, uD, uE, os, ot, uF, ou, uG, ov, aa, bd, fH, ow, be, bf, ox int32
	var oy, oz, fI, oA, oB, oC, fJ, cM, fK, fL, oD, oE, oF, oG, cN, uH int32
	var oH, uI, cO, uJ, uK, uL, uM, uN, uO, uP, uQ, oI, oJ, cP, cQ, cR int32
	var cS, l, bg, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW int32
	var oX, oY, oZ, o0, cT, cU, cV, cW, uR, uS, o1, o2, uT, fM, fN, fO int32
	var uU, o3, uV, uW, o4, o5, o6, o7, uX, o8, uY, o9, pa, pb, pc, uZ int32
	var u0, u1, u2, pd, pe, u3, u4, pf, u5, pg, ab, bh, fP, ph, bi, bj int32
	var pi, pj, pk, fQ, pl, pm, pn, fR, cX, fS, fT, po, pp, pq, pr, cY int32
	var u6, ps, u7, cZ, u8, u9, va, vb, vc, vd, ve, vf, pt, pu, vg, c0 int32
	var vh, c1, c2, c3, bk, fU, vi, pv, fV, vj, vk, bl, pw, fW, vl, fX int32
	var vm, px, py, pz, vn, pA, vo, pB, vp, pC, fY, pD, pE, pF, fZ, vq int32
	var vr, vs, vt, pG, pH, vu, vv, vw, pI, ac, bm, f0, pJ, bn, bo, pK int32
	var pL, pM, f1, pN, pO, pP, f2, c4, f3, f4, pQ, pR, pS, pT, c5, vx int32
	var pU, vy, c6, vz, vA, vB, vC, vD, vE, vF, vG, pV, pW, vH, c7, vI int32
	var c8, c9, da, bp, vJ, vK, f5, pX, vL, vM, vN, vO, pY, pZ, vP, p0 int32
	var vQ, p1, ad, bq, f6, p2, br, bs, p3, p4, p5, f7, p6, p7, p8, f8 int32
	var db, f9, ga, p9, qa, qb, qc, dc, vR, qd, vS, dd, vT, vU, vV, vW int32
	var vX, vY, vZ, v0, qe, qf, de, df, dg, bt, v1, qg, v2, v3, qh, qi int32
	var v4, qj, gb, v5, gc, qk, ql, dh, qm, bu, gd, ge, gf, gg, v6, bv int32
	var v7, qn, v8, v9, gh, qo, wa, qp, wb, wc, qq, qr, qs, gi, qt, wd int32
	var qu, gj, we, qv, ae, bw, gk, qw, bx, by, qx, qy, qz, gl, qA, qB int32
	var qC, gm, di, gn, gp, qD, qE, qF, qG, dj, wf, qH, wg, dk, wh, wi int32
	var wj, wk, wl, wm, wn, wo, qI, qJ, wp, dl, wq, dm, dn, do, bz, wr int32
	var ws, wt, wu, wv, ww, wx, gq, qK, wy, wz, gr, qL, qM, wA, wB, qN int32
	var wC, qO, af, bA, gs, qP, bB, bC, qQ, qR, qS, gt, qT, qU, qV, gu int32
	var dp, gv, gw, qW, qX, qY, qZ, dq, wD, q0, wE, dr, wF, wG, wH, wI int32
	var wJ, wK, wL, wM, wN, ds, wO, wP, dt, wQ, du, dv, dw, bD, wR, wS int32
	var gx, wT, wU, q1, q2, wV, J, q3, q4, wW, gy, wX, wY, wZ, gz, q5 int32
	var q6, q7, w0, gA, q8, w1, q9, ag, bE, gB, ra, bF, bG, rb, rc, rd int32
	var gC, re, rf, rg, gD, dx, gE, gF, rh, ri, rj, rk, dy, w2, rl, w3 int32
	var gG, w4, w5, w6, rm, w7, w8, w9, xa, xb, xc, e, gH, rn, xd, xe int32
	var xf, xg, xh, xi, ro, bH, rp, xj, rq, rr, xk, dz, xl, gI, gJ, xm int32
	var dA, xn int32
	var xo, xp, xq, xr, xs, xt, xu, xv, rs, rt, ru, rv, rw, rx, ry, rz int64
	var rA, G, H, rB, rC, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG int64
	var xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW int64
	var rD, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb int64
	var yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr int64
	var ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH int64
	var yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX int64
	var yY, yZ, y0, y1, y2, y3, y4, gK, y5, y6, y7, y8, y9, za, zb, rE int64
	var zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr int64
	var zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, ap, bI, gL int64
	var zF, bJ, bK, gM, rF, zG, zH, zI, zJ, zK, zL, zM, zN, zO int64
	var zP float32
	var zQ float64
	_, _ = rN, rV
	rG = m.G0
	c = rG - 1328
	m.G0 = c
	rH = *(*int32)(unsafe.Add(a, uint32(l1)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH+16)))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+96))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+288))
	aq = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	xo = *(*int64)(unsafe.Add(a, uint32(aq)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(aq)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = xp
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+44)))
	*(*uint16)(unsafe.Add(a, uint32(c)+208)) = uint16(rL)
	rM = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = rM
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = dB
	if dB != 0 {
		goto aE
	}
aF:
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 228
	rP = *(*int32)(unsafe.Add(a, uint32(l1)))
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1264
	*(*int64)(unsafe.Add(a, uint32(c)+244)) = 180388626432
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25519664
	gN = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = gN
	bL = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = rO
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1268)) = rQ
	*(*int32)(unsafe.Add(a, uint32(c)+1272)) = rP
	rR = *(*int32)(unsafe.Add(a, uint32(l1)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR+16)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+96))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+288))
	dC = *(*int32)(unsafe.Add(a, uint32(rU)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+1276)) = dC
	if dC != 0 {
		goto aG
	}
aH:
	gO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	rW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gO == rW {
		goto a
	}
	d = c + 240
	gP = c + 1312
	E = c + 1304
	dD = gO
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dD + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1280)) = uint16(dE)
	if 250 <= uint32(dE) {
		goto aJ
	}
	g8 = dE
aK:
	dF = g8 & 65535
	switch dF - 11 {
	case 0:
		goto aL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112:
		goto X
	case 24:
		goto aM
	case 54:
		goto aN
	case 55:
		goto aO
	case 56:
		goto aP
	case 57:
		goto aQ
	case 95:
		goto aR
	case 96:
		goto aS
	case 97:
		goto aT
	case 113:
		goto aU
	case 114:
		goto aV
	case 115:
		goto aW
	default:
	}
	switch dF - 208 {
	case 0:
		goto aX
	case 1:
		goto X
	case 2:
		goto aY
	default:
	}
	if dF == 251 {
		goto aZ
	}
X:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	rN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dB))), base.Ui32(int32(1))))
	goto aF
aG:
	rV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dC))), base.Ui32(int32(1))))
	goto aH
B:
	xm = m.G0
	dA = xm - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(dA))) = gI
	m.StepsLeft = b - 1
	xn = Fn10873(m, 8584077, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = xn
	base.Wasm_trap_unreachable()
	for {
	}
c:
	rr = 0
	xk = m.G0
	dz = xk - 16
	m.G0 = dz
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = rr
	*(*int32)(unsafe.Add(a, uint32(dz))) = rr
	m.StepsLeft = b - 1
	xl = Fn10873(m, 8584077, dz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = xl
	base.Wasm_trap_unreachable()
	for {
	}
b:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+1276))
	if gH == 0 {
		goto Y
	}
	rn = 1
	xd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(gH))), base.Ui32(rn)))
	if xd != rn {
		goto Y
	}
	m.StepsLeft = b - 1
	xe = Fn7358(m, gH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, xe)
	a = m.M
	b = m.StepsLeft
Y:
	xf = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	xg = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xg
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25519664
	xh = *(*int32)(unsafe.Add(a, uint32(c)+228))
	xi = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xi
	ro = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if gN != ro {
		goto a0
	}
a1:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if bH == 0 {
		goto Z
	}
	rp = 1
	xj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bH))), base.Ui32(rp)))
	if xj != rp {
		goto Z
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = 0
	if rq != 0 {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
Z:
	m.G0 = c + 1328
	m.StepsLeft = b
	return e
a4:
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	w9 = *(*int32)(unsafe.Add(a, uint32(w8+16)))
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+16))
	m.StepsLeft = b - 1
	Fn6684(m, xa)
	a = m.M
	b = m.StepsLeft
	xb = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	xc = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xc
	e = 0
	goto b
a:
	e = 0
	goto b
d:
	rm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if rm != w7 {
		dD = rm
		goto aI
	}
	goto a
aa:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(gP))) = ap
	*(*int64)(unsafe.Add(a, uint32(gP)+8)) = ap
	wR = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c + 1288 | 4
	*(*int64)(unsafe.Add(a, uint32(c)+1304)) = 510
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = 25394872
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	gx = *(*int32)(unsafe.Add(a, uint32(wS+16)))
	wT = *(*int32)(unsafe.Add(a, uint32(gx)+148))
	if uint32(bD) < uint32(wT) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607545
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bD = int32(int64(du<<(uint(dv)%32)) | int64(dw))
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = 0
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1288
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	wt = *(*int32)(unsafe.Add(a, uint32(ws+16)))
	m.StepsLeft = b - 1
	wu = Fn7166(m, wt, l0, bz, c+1296)
	a = m.M
	b = m.StepsLeft
	if wu != 0 {
		goto a6
	}
a7:
	wL = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	wM = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wM
	e = 0
	goto b
s:
	bz = int32(int64(dm<<(uint(dn)%32)) | int64(do))
	goto ab
aZ:
	tT = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	switch tT {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	case 6:
		goto ba
	case 7:
		goto bb
	case 8:
		goto bc
	case 26:
		goto bd
	case 27:
		goto be
	case 28:
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ+16)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+16))
	m.StepsLeft = b - 1
	Fn6684(m, tS)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bh:
	tN = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	tO = *(*int32)(unsafe.Add(a, uint32(tN+16)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+16))
	m.StepsLeft = b - 1
	Fn6684(m, tP)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
aL:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if e8 == 0 {
		goto c
	}
	tM = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lO = tM + e8*24 - 16
	yD = *(*int64)(unsafe.Add(a, uint32(lO)+8))
	yE = *(*int64)(unsafe.Add(a, uint32(lO)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = yF
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = yD
	lP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = e8 - lP
	e = lP
	goto b
aW:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if cx == 0 {
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+240))
	yv = *(*int64)(unsafe.Add(a, uint32(eZ+cx*24-16)))
	e0 = cx - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = e0
	if e0 == 0 {
		goto c
	}
	yw = *(*int64)(unsafe.Add(a, uint32(eZ+e0*24-16)))
	e1 = cx - 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = e1
	tF = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if tF == e1 {
		goto bi
	}
	lM = eZ
	lN = e1
bj:
	e7 = lM + lN*24
	*(*int64)(unsafe.Add(a, uint32(e7)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = yv * yw
	*(*int64)(unsafe.Add(a, uint32(e7))) = 252
	tI = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = tI + 1
	goto d
aV:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if cu == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+240))
	yn = *(*int64)(unsafe.Add(a, uint32(eQ+cu*24-16)))
	eR = cu - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eR
	if eR == 0 {
		goto c
	}
	yo = *(*int64)(unsafe.Add(a, uint32(eQ+eR*24-16)))
	eS = cu - 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eS
	ty = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if ty == eS {
		goto bk
	}
	ly = eQ
	lz = eS
bl:
	eY = ly + lz*24
	*(*int64)(unsafe.Add(a, uint32(eY)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(eY)+8)) = yo - yn
	*(*int64)(unsafe.Add(a, uint32(eY))) = 252
	tB = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = tB + 1
	goto d
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if cr == 0 {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+240))
	yf = *(*int64)(unsafe.Add(a, uint32(eH+cr*24-16)))
	eI = cr - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eI
	if eI == 0 {
		goto c
	}
	yg = *(*int64)(unsafe.Add(a, uint32(eH+eI*24-16)))
	eJ = cr - 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eJ
	tr = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if tr == eJ {
		goto bm
	}
	lk = eH
	ll = eJ
bn:
	eP = lk + ll*24
	*(*int64)(unsafe.Add(a, uint32(eP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = yf + yg
	*(*int64)(unsafe.Add(a, uint32(eP))) = 252
	tu = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = tu + 1
	goto d
aT:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if cn == 0 {
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ti = *(*int32)(unsafe.Add(a, uint32(ez+cn*24-16)))
	eA = cn - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eA
	if eA == 0 {
		goto c
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ez+eA*24-16)))
	eB = cn - 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eB
	tk = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if tk == eB {
		goto bo
	}
	k6 = ez
	k7 = eB
bp:
	cq = k6 + k7*24
	*(*int64)(unsafe.Add(a, uint32(cq)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = tj * ti
	*(*int64)(unsafe.Add(a, uint32(cq))) = 254
	*(*int32)(unsafe.Add(a, uint32(cq)+20)) = 0
	tn = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = tn + 1
	goto d
aS:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if cj == 0 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+240))
	s9 = *(*int32)(unsafe.Add(a, uint32(er+cj*24-16)))
	es = cj - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = es
	if es == 0 {
		goto c
	}
	ta = *(*int32)(unsafe.Add(a, uint32(er+es*24-16)))
	et = cj - 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = et
	tb = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if tb == et {
		goto bq
	}
	kS = er
	kT = et
br:
	cm = kS + kT*24
	*(*int64)(unsafe.Add(a, uint32(cm)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = ta - s9
	*(*int64)(unsafe.Add(a, uint32(cm))) = 254
	*(*int32)(unsafe.Add(a, uint32(cm)+20)) = 0
	te = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = te + 1
	goto d
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if cf == 0 {
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+240))
	s0 = *(*int32)(unsafe.Add(a, uint32(ej+cf*24-16)))
	ek = cf - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = ek
	if ek == 0 {
		goto c
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(ej+ek*24-16)))
	el = cf - 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = el
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if s2 == el {
		goto bs
	}
	kE = ej
	kF = el
bt:
	ci = kE + kF*24
	*(*int64)(unsafe.Add(a, uint32(ci)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = s1 + s0
	*(*int64)(unsafe.Add(a, uint32(ci))) = 254
	*(*int32)(unsafe.Add(a, uint32(ci)+20)) = 0
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = s5 + 1
	goto d
aX:
	*(*int64)(unsafe.Add(a, uint32(c)+1288)) = 510
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+1276))
	b7 = 1
	b8 = c + 1288
	sH = m.G0
	h = sH - 48
	m.G0 = h
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	sI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b9 == sI {
		goto bu
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if aG&192 == 64 {
		goto bv
	}
	m.StepsLeft = b - 1
	sN = Fn7081(m, l2, h+44)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ka = 0
	sO = *(*int32)(unsafe.Add(a, uint32(j0)+24))
	aH = sN & base.B2i32(ka <= ec) & base.B2i32(uint32(ec) < uint32(sO))
	if aH == ka {
		goto bw
	}
	sS = *(*int32)(unsafe.Add(a, uint32(j0)+20))
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(sS+ec<<2))))
	*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_extend_i32_u(b7) | xP<<9 | 200
	i = aH
e:
	m.G0 = h + 48
	if i == 0 {
		goto a
	}
	xQ = *(*int64)(unsafe.Add(a, uint32(c)+1288))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+244))
	sT = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if ke == sT {
		goto bx
	}
	kr = ke
by:
	sV = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ei = sV + kr*24
	rD = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = rD
	*(*int64)(unsafe.Add(a, uint32(ei))) = xQ
	*(*int64)(unsafe.Add(a, uint32(ei)+16)) = rD
	sW = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = sW + 1
	goto d
aY:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == r {
		aj = z
		goto i
	}
	jD = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	jE = r + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = jE
	jF = jD & 255
	jG = 0
	if jG <= jD {
		goto bz
	}
	if jE == z {
		aj = z
		goto i
	}
	jH = jF & 127
	jI = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	jJ = r + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = jJ
	jK = jI & 255
	if 0 <= jI {
		goto bA
	}
	if jJ == z {
		aj = z
		goto i
	}
	jL = jK<<7&16256 | jH
	jM = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	jN = r + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = jN
	jO = jM & 255
	if 0 <= jM {
		goto bB
	}
	if jN == z {
		aj = z
		goto i
	}
	jP = jO<<14&2080768 | jL
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	jR = r + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = jR
	jS = jQ & 255
	if 0 <= jQ {
		goto bC
	}
	if jR == z {
		aj = z
		goto i
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	jU = r + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = jU
	if uint32(jT) <= 15 {
		bz = jS<<21&266338304 | jT<<28 | jP
		goto ab
	}
	aj = jU
i:
	sE = *(*int32)(unsafe.Add(a, uint32(l2)))
	sF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8400252
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = sF + aj - sE
	jV = c + 80
	sG = m.G0
	jW = 16
	eb = sG - jW
	m.G0 = eb
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = jV
	m.StepsLeft = b - 1
	jX = Fn5133(m, 8452102, jV)
	a = m.M
	b = m.StepsLeft
	m.G0 = eb + jW
	if jX == 0 {
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = jX
	if jZ == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, jZ)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
aQ:
	sw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(sw-b4) <= 7 {
		goto bD
	}
	zQ = *(*float64)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b4 + 8
	jp = *(*int32)(unsafe.Add(a, uint32(c)+244))
	sA = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if jp == sA {
		goto bE
	}
	jC = jp
bF:
	sC = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ea = sC + jC*24
	*(*int64)(unsafe.Add(a, uint32(ea)+16)) = 0
	*(*float64)(unsafe.Add(a, uint32(ea)+8)) = zQ
	*(*int64)(unsafe.Add(a, uint32(ea))) = 248
	sD = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = sD + 1
	goto d
aP:
	so = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(so-b0) <= 3 {
		goto bG
	}
	zP = *(*float32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b0 + 4
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ss = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if i6 == ss {
		goto bH
	}
	jj = i6
bI:
	su = *(*int32)(unsafe.Add(a, uint32(c)+240))
	b3 = su + jj*24
	*(*int64)(unsafe.Add(a, uint32(b3)+12)) = 0
	*(*float32)(unsafe.Add(a, uint32(b3)+8)) = zP
	*(*int64)(unsafe.Add(a, uint32(b3))) = 250
	*(*int32)(unsafe.Add(a, uint32(b3)+20)) = 0
	sv = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = sv + 1
	goto d
aO:
	q = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == f {
		goto bJ
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ie = f + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ie
	rs = base.I64_extend_i32_u(id & 127)
	ig = base.I32_extend8_s(id)
	if 0 <= ig {
		goto bK
	}
	if y == ie {
		k = q
		goto f
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ii = f + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ii
	rt = base.I64_extend_i32_u(ih&127)<<7 | rs
	ij = base.I32_extend8_s(ih)
	if 0 <= ij {
		goto bL
	}
	if ii == y {
		k = q
		goto f
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	il = f + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = il
	ru = base.I64_extend_i32_u(ik&127)<<14 | rt
	im = base.I32_extend8_s(ik)
	if 0 <= im {
		goto bM
	}
	if il == y {
		k = q
		goto f
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	io = f + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = io
	rv = base.I64_extend_i32_u(in&127)<<21 | ru
	ip = base.I32_extend8_s(in)
	if 0 <= ip {
		goto bN
	}
	if io == y {
		k = q
		goto f
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ir = f + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ir
	rw = base.I64_extend_i32_u(iq&127)<<28 | rv
	is = base.I32_extend8_s(iq)
	if 0 <= is {
		goto bO
	}
	if ir == y {
		k = q
		goto f
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	iu = f + 6
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = iu
	rx = base.I64_extend_i32_u(it&127)<<35 | rw
	iv = base.I32_extend8_s(it)
	if 0 <= iv {
		goto bP
	}
	if iu == y {
		k = q
		goto f
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ix = f + 7
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ix
	ry = base.I64_extend_i32_u(iw&127)<<42 | rx
	iy = base.I32_extend8_s(iw)
	if 0 <= iy {
		goto bQ
	}
	if ix == y {
		k = q
		goto f
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	iA = f + 8
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = iA
	rz = base.I64_extend_i32_u(iz&127)<<49 | ry
	iB = base.I32_extend8_s(iz)
	if 0 <= iB {
		goto bR
	}
	if iA == y {
		k = q
		goto f
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	iD = f + 9
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = iD
	rA = base.I64_extend_i32_u(iC&127)<<56 | rz
	iE = base.I32_extend8_s(iC)
	if 0 <= iE {
		goto bS
	}
	if iD == y {
		k = q
		goto f
	}
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f + 10
	if dQ < 0 {
		k = q
		goto f
	}
	iF = dQ & 255
	iG = 126
	if iF&iG != (0-iF&1)&iG {
		k = q
		goto f
	}
	rC = base.I64_extend_i32_u(dQ)&255<<63 | rA
bT:
	*(*int64)(unsafe.Add(a, uint32(c+1288))) = rC
	k = 1
f:
	iH = k
bU:
	if iH == 0 {
		goto bV
	}
	xw = *(*int64)(unsafe.Add(a, uint32(c)+1288))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+244))
	sh = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if iN == sh {
		goto bW
	}
	i0 = iN
bX:
	sj = *(*int32)(unsafe.Add(a, uint32(c)+240))
	dX = sj + i0*24
	*(*int64)(unsafe.Add(a, uint32(dX)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = xw
	*(*int64)(unsafe.Add(a, uint32(dX))) = 252
	sk = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = sk + 1
	goto d
aN:
	I = 0
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == p {
		goto bY
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	hw = p + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hw
	bP = hv & 127
	hx = base.I32_extend8_s(hv)
	if 0 <= hx {
		goto bZ
	}
	if hw == at {
		K = I
		goto h
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	hz = p + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hz
	hA = 7
	hB = hy & 127
	dH = hB<<(uint(hA)%32) | bP
	hC = base.I32_extend8_s(hy)
	if 0 <= hC {
		goto b0
	}
	if hz == at {
		K = I
		goto h
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	hE = p + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hE
	hF = 14
	hG = hD & 127
	dI = hG<<(uint(hF)%32) | dH
	hH = base.I32_extend8_s(hD)
	if 0 <= hH {
		goto b1
	}
	if hE == at {
		K = I
		goto h
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	hJ = p + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hJ
	hK = 21
	hL = hI & 127
	hM = hL<<(uint(hK)%32) | dI
	hN = base.I32_extend8_s(hI)
	if 0 <= hN {
		goto b2
	}
	if hJ == at {
		K = I
		goto h
	}
	hO = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + 5
	if hO < 0 {
		K = I
		goto h
	}
	hP = hO & 255
	hQ = 112
	hR = hP << 28
	if hP&hQ != hR>>31&hQ {
		K = I
		goto h
	}
	hT = hR | hM
b3:
	*(*int32)(unsafe.Add(a, uint32(c+1288))) = hT
	K = 1
h:
	hU = K
b4:
	if hU == 0 {
		goto b5
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if hZ == r6 {
		goto b6
	}
	ic = hZ
b7:
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	bX = r8 + ic*24
	*(*int64)(unsafe.Add(a, uint32(bX)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = r5
	*(*int64)(unsafe.Add(a, uint32(bX))) = 254
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = 0
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = r9 + 1
	goto d
aM:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == o {
		ai = x
		goto j
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	ha = o + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ha
	hb = g9 & 255
	hc = 0
	if hc <= g9 {
		goto b8
	}
	if ha == x {
		ai = x
		goto j
	}
	hd = hb & 127
	he = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	hf = o + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hf
	hg = he & 255
	if 0 <= he {
		goto b9
	}
	if hf == x {
		ai = x
		goto j
	}
	hh = hg<<7&16256 | hd
	hi = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	hj = o + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hj
	hk = hi & 255
	if 0 <= hi {
		goto ca
	}
	if hj == x {
		ai = x
		goto j
	}
	hl = hk<<14&2080768 | hh
	hm = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	hn = o + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hn
	ho = hm & 255
	if 0 <= hm {
		goto cb
	}
	if hn == x {
		ai = x
		goto j
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hq = o + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = hq
	if uint32(hp) <= 15 {
		bD = ho<<21&266338304 | hp<<28 | hl
		goto aa
	}
	ai = hq
j:
	rY = *(*int32)(unsafe.Add(a, uint32(l2)))
	rZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8400361
	*(*int32)(unsafe.Add(a, uint32(c))) = rZ + ai - rY
	r0 = m.G0
	hr = 16
	dG = r0 - hr
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = c
	m.StepsLeft = b - 1
	hs = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = dG + hr
	if hs == 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hs
	if hu == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, hu)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
aJ:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == n {
		goto cc
	}
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	gR = n + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = gR
	gS = gQ & 255
	if 0 <= gQ {
		goto cd
	}
	as = 0
	if ar == gR {
		ah = as
		goto k
	}
	gT = gS & 127
	gU = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	gV = n + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = gV
	gW = gU & 255
	if 0 <= gU {
		goto ce
	}
	if ar == gV {
		ah = as
		goto k
	}
	gX = gW<<7&16256 | gT
	gY = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	gZ = n + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = gZ
	g0 = gY & 255
	if 0 <= gY {
		goto cf
	}
	if ar == gZ {
		ah = as
		goto k
	}
	g1 = g0<<14&2080768 | gX
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	g3 = n + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g3
	g4 = g2 & 255
	if 0 <= g2 {
		goto cg
	}
	if ar == g3 {
		ah = as
		goto k
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 5
	if 15 < uint32(g5) {
		ah = as
		goto k
	}
	g6 = g4<<21&266338304 | g5<<28 | g1
ch:
	*(*int32)(unsafe.Add(a, uint32(c+1284))) = g6
	ah = 1
k:
	g7 = ah
ci:
	if g7 == 0 {
		goto a
	}
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1280)))
	g8 = rX
	goto aK
cc:
	g7 = 0
	goto ci
t:
	g6 = int32(int64(bN<<(uint(bM)%32)) | int64(bO))
	goto ch
cd:
	bM = 0
	bN = gS
	bO = 0
	goto t
ce:
	bM = 7
	bN = gW
	bO = gT
	goto t
cf:
	bM = 14
	bN = g0
	bO = gX
	goto t
cg:
	bM = 21
	bN = g4
	bO = g1
	goto t
b8:
	du = hb
	dv = 0
	dw = hc
	goto r
b9:
	du = hg
	dv = 7
	dw = hd
	goto r
ca:
	du = hk
	dv = 14
	dw = hh
	goto r
cb:
	du = ho
	dv = 21
	dw = hl
	goto r
bY:
	hU = 0
	goto b4
u:
	if uint32(bQ) < 64 {
		goto cj
	}
	hS = int32(int64((bS|-128)<<(uint(bU)%32)) | int64(bT))
ck:
	hT = hS
	goto b3
bZ:
	bQ = hx
	bR = bP
	bS = bP
	bT = I
	bU = I
	goto u
b0:
	bQ = hC
	bR = dH
	bS = hB
	bT = bP
	bU = hA
	goto u
b1:
	bQ = hH
	bR = dI
	bS = hG
	bT = dH
	bU = hF
	goto u
b2:
	bQ = hN
	bR = hM
	bS = hL
	bT = dI
	bU = hK
	goto u
cj:
	hS = bR
	goto ck
b5:
	r1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8414370
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r2 + r3 - r1
	dJ = 16
	hV = c + dJ
	r4 = m.G0
	dK = r4 - dJ
	m.G0 = dK
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = hV
	m.StepsLeft = b - 1
	hW = Fn5133(m, 8452102, hV)
	a = m.M
	b = m.StepsLeft
	m.G0 = dK + dJ
	if hW == 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hW
	if hY == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, hY)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
cl:
	sa = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	sb = *(*int32)(unsafe.Add(a, uint32(sa+16)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+16))
	m.StepsLeft = b - 1
	Fn6684(m, sc)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
b6:
	h0 = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != c+256 {
		goto cm
	}
	m.StepsLeft = b - 1
	dL = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		goto cn
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h1 != 0 {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
cq:
	ib = 1
cr:
	bW = ib
C:
	if bW == 0 {
		goto cl
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ic = r7
	goto b7
ac:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(d))) = h9
	goto cq
cs:
	dM = 1
	h5 = 0
	h6 = au * 48
	h7 = au<<(uint(dM)%32) | base.B2i32(23 < uint32(dM<<(uint(h5-base.I32_clz(h6-dM))%32)-h6))
	m.StepsLeft = b - 1
	dN = Fn1061(m, h7*24)
	a = m.M
	b = m.StepsLeft
	if dN == h5 {
		ib = h0
		goto cr
	}
	bV = h0
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = bV + dN
	dP = bV + L
	xt = *(*int64)(unsafe.Add(a, uint32(dP)+16))
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(dO))) = xv
	h8 = bV + 24
	if uint32(L+h8) < uint32(L+au*24) {
		bV = h8
		goto ct
	}
	h9 = dN
	ia = h7
	goto ac
cu:
	m.StepsLeft = b - 1
	h4 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if h4 != 0 {
		h9 = h4
		ia = 1
		goto ac
	}
	bW = 0
	goto C
cm:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au == 0 {
		goto cu
	}
	if uint32(au) < 44739243 {
		goto cs
	}
	bW = 0
	goto C
cn:
	bW = 0
	goto C
co:
	av = dL
	aw = L
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xq = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = xs
	h2 = 24
	h3 = aw + h2
	if uint32(h3) < uint32(L+h1*24) {
		av = av + h2
		aw = h3
		goto cv
	}
	goto cp
bJ:
	iH = 0
	goto bU
g:
	if 64 <= uint32(F) {
		goto cw
	}
	rB = 0
cx:
	rC = rB | G
	goto bT
bK:
	F = ig
	G = rs
	H = 7
	goto g
bL:
	F = ij
	G = rt
	H = 14
	goto g
bM:
	F = im
	G = ru
	H = 21
	goto g
bN:
	F = ip
	G = rv
	H = 28
	goto g
bO:
	F = is
	G = rw
	H = 35
	goto g
bP:
	F = iv
	G = rx
	H = 42
	goto g
bQ:
	F = iy
	G = ry
	H = 49
	goto g
bR:
	F = iB
	G = rz
	H = 56
	goto g
bS:
	F = iE
	G = rA
	H = 63
	goto g
cw:
	rB = int64(-1) << (uint(H) % 64)
	goto cx
bV:
	sd = *(*int32)(unsafe.Add(a, uint32(l2)))
	se = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	sf = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8414314
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = se + sf - sd
	iI = c + 32
	sg = m.G0
	iJ = 16
	dR = sg - iJ
	m.G0 = dR
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = iI
	m.StepsLeft = b - 1
	iK = Fn5133(m, 8452102, iI)
	a = m.M
	b = m.StepsLeft
	m.G0 = dR + iJ
	if iK == 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iK
	if iM == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, iM)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
cy:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	sm = *(*int32)(unsafe.Add(a, uint32(sl+16)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+16))
	m.StepsLeft = b - 1
	Fn6684(m, sn)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bW:
	iO = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != c+256 {
		goto cz
	}
	m.StepsLeft = b - 1
	dS = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto cA
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iP != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
cD:
	iZ = 1
cE:
	bZ = iZ
D:
	if bZ == 0 {
		goto cy
	}
	si = *(*int32)(unsafe.Add(a, uint32(c)+244))
	i0 = si
	goto bX
ad:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iY
	*(*int32)(unsafe.Add(a, uint32(d))) = iX
	goto cD
cF:
	dT = 1
	iT = 0
	iU = ax * 48
	iV = ax<<(uint(dT)%32) | base.B2i32(23 < uint32(dT<<(uint(iT-base.I32_clz(iU-dT))%32)-iU))
	m.StepsLeft = b - 1
	dU = Fn1061(m, iV*24)
	a = m.M
	b = m.StepsLeft
	if dU == iT {
		iZ = iO
		goto cE
	}
	bY = iO
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = bY + dU
	dW = bY + N
	xA = *(*int64)(unsafe.Add(a, uint32(dW)+16))
	*(*int64)(unsafe.Add(a, uint32(dV)+16)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(dW)+8))
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(dV))) = xC
	iW = bY + 24
	if uint32(N+iW) < uint32(N+ax*24) {
		bY = iW
		goto cG
	}
	iX = dU
	iY = iV
	goto ad
cH:
	m.StepsLeft = b - 1
	iS = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if iS != 0 {
		iX = iS
		iY = 1
		goto ad
	}
	bZ = 0
	goto D
cz:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax == 0 {
		goto cH
	}
	if uint32(ax) < 44739243 {
		goto cF
	}
	bZ = 0
	goto D
cA:
	bZ = 0
	goto D
cB:
	ay = dS
	az = N
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xx = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = xz
	iQ = 24
	iR = az + iQ
	if uint32(iR) < uint32(N+iP*24) {
		ay = ay + iQ
		az = iR
		goto cI
	}
	goto cC
bG:
	sp = *(*int32)(unsafe.Add(a, uint32(l2)))
	sq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8414398
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b0 + sq - sp
	i1 = c + 48
	sr = m.G0
	i2 = 16
	dY = sr - i2
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = i1
	m.StepsLeft = b - 1
	i3 = Fn5133(m, 8452102, i1)
	a = m.M
	b = m.StepsLeft
	m.G0 = dY + i2
	if i3 == 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i3
	if i5 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, i5)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bH:
	i7 = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != c+256 {
		goto cJ
	}
	m.StepsLeft = b - 1
	dZ = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto cK
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i8 != 0 {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
cN:
	ji = 1
cO:
	b2 = ji
E:
	if b2 == 0 {
		goto bh
	}
	st = *(*int32)(unsafe.Add(a, uint32(c)+244))
	jj = st
	goto bI
ae:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jh
	*(*int32)(unsafe.Add(a, uint32(d))) = jg
	goto cN
cP:
	d0 = 1
	jc = 0
	jd = aA * 48
	je = aA<<(uint(d0)%32) | base.B2i32(23 < uint32(d0<<(uint(jc-base.I32_clz(jd-d0))%32)-jd))
	m.StepsLeft = b - 1
	d1 = Fn1061(m, je*24)
	a = m.M
	b = m.StepsLeft
	if d1 == jc {
		ji = i7
		goto cO
	}
	b1 = i7
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = b1 + d1
	d3 = b1 + O
	xG = *(*int64)(unsafe.Add(a, uint32(d3)+16))
	*(*int64)(unsafe.Add(a, uint32(d2)+16)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	*(*int64)(unsafe.Add(a, uint32(d2)+8)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = xI
	jf = b1 + 24
	if uint32(O+jf) < uint32(O+aA*24) {
		b1 = jf
		goto cQ
	}
	jg = d1
	jh = je
	goto ae
cR:
	m.StepsLeft = b - 1
	jb = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if jb != 0 {
		jg = jb
		jh = 1
		goto ae
	}
	b2 = 0
	goto E
cJ:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA == 0 {
		goto cR
	}
	if uint32(aA) < 44739243 {
		goto cP
	}
	b2 = 0
	goto E
cK:
	b2 = 0
	goto E
cL:
	aB = dZ
	aC = O
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xD = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = xF
	i9 = 24
	ja = aC + i9
	if uint32(ja) < uint32(O+i8*24) {
		aB = aB + i9
		aC = ja
		goto cS
	}
	goto cM
bD:
	sx = *(*int32)(unsafe.Add(a, uint32(l2)))
	sy = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8414342
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b4 + sy - sx
	jk = c - -64
	sz = m.G0
	jl = 16
	d4 = sz - jl
	m.G0 = d4
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = jk
	m.StepsLeft = b - 1
	jm = Fn5133(m, 8452102, jk)
	a = m.M
	b = m.StepsLeft
	m.G0 = d4 + jl
	if jm == 0 {
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jm
	if jo == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, jo)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bE:
	jq = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != c+256 {
		goto cT
	}
	m.StepsLeft = b - 1
	d5 = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if d5 == 0 {
		goto cU
	}
	jr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jr != 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
cX:
	jB = 1
cY:
	b6 = jB
F:
	if b6 == 0 {
		goto bg
	}
	sB = *(*int32)(unsafe.Add(a, uint32(c)+244))
	jC = sB
	goto bF
af:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jA
	*(*int32)(unsafe.Add(a, uint32(d))) = jz
	goto cX
cZ:
	d6 = 1
	jv = 0
	jw = aD * 48
	jx = aD<<(uint(d6)%32) | base.B2i32(23 < uint32(d6<<(uint(jv-base.I32_clz(jw-d6))%32)-jw))
	m.StepsLeft = b - 1
	d7 = Fn1061(m, jx*24)
	a = m.M
	b = m.StepsLeft
	if d7 == jv {
		jB = jq
		goto cY
	}
	b5 = jq
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = b5 + d7
	d9 = b5 + P
	xM = *(*int64)(unsafe.Add(a, uint32(d9)+16))
	*(*int64)(unsafe.Add(a, uint32(d8)+16)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(d9)+8))
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(d8))) = xO
	jy = b5 + 24
	if uint32(P+jy) < uint32(P+aD*24) {
		b5 = jy
		goto c0
	}
	jz = d7
	jA = jx
	goto af
c1:
	m.StepsLeft = b - 1
	ju = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ju != 0 {
		jz = ju
		jA = 1
		goto af
	}
	b6 = 0
	goto F
cT:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD == 0 {
		goto c1
	}
	if uint32(aD) < 44739243 {
		goto cZ
	}
	b6 = 0
	goto F
cU:
	b6 = 0
	goto F
cV:
	aE = d5
	aF = P
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = xL
	js = 24
	jt = aF + js
	if uint32(jt) < uint32(P+jr*24) {
		aE = aE + js
		aF = jt
		goto c2
	}
	goto cW
bz:
	dm = jF
	dn = 0
	do = jG
	goto s
bA:
	dm = jK
	dn = 7
	do = jH
	goto s
bB:
	dm = jO
	dn = 14
	do = jL
	goto s
bC:
	dm = jS
	dn = 21
	do = jP
	goto s
bu:
	sJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	sK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8518933
	*(*int32)(unsafe.Add(a, uint32(h))) = sK + b9 - sJ
	ca = 0
	m.StepsLeft = b - 1
	j1 = Fn5132(m, 8452102, h)
	a = m.M
	b = m.StepsLeft
	if j1 == ca {
		i = ca
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j1
	if j3 == 0 {
		i = ca
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, j3)
	a = m.M
	b = m.StepsLeft
	i = ca
	goto e
bv:
	j4 = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = j4
	j5 = aG - 105
	if uint32(j5) <= 11 {
		goto c3
	}
	sL = *(*int32)(unsafe.Add(a, uint32(l2)))
	sM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 8507669
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j4 + sM - sL
	cc = 0
	m.StepsLeft = b - 1
	j7 = Fn5132(m, 8452102, h+16)
	a = m.M
	b = m.StepsLeft
	if j7 == cc {
		i = cc
		goto e
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = j7
	if j9 == 0 {
		i = cc
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, j9)
	a = m.M
	b = m.StepsLeft
	i = cc
	goto e
c3:
	cb = 1
	j6 = cb << (uint(j5) % 32)
	if j6&1854 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_extend_i32_u(aG<<1|b7) & 255
		i = cb
		goto e
	}
	if j6&192 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_extend_i32_u(aG<<1|b7) & 255
		i = cb
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_extend_i32_u(aG<<1|b7) & 255
	i = cb
	goto e
bw:
	sP = *(*int32)(unsafe.Add(a, uint32(l2)))
	sQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 8400594
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = sQ + sR - sP
	m.StepsLeft = b - 1
	kb = Fn5132(m, 8452102, h+32)
	a = m.M
	b = m.StepsLeft
	if kb == 0 {
		i = aH
		goto e
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = kb
	if kd == 0 {
		i = aH
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, kd)
	a = m.M
	b = m.StepsLeft
	i = aH
	goto e
c4:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	sY = *(*int32)(unsafe.Add(a, uint32(sX+16)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+16))
	m.StepsLeft = b - 1
	Fn6684(m, sZ)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bx:
	kf = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q != c+256 {
		goto c5
	}
	m.StepsLeft = b - 1
	ed = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto c6
	}
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kg != 0 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
c9:
	kq = 1
da:
	ce = kq
G:
	if ce == 0 {
		goto c4
	}
	sU = *(*int32)(unsafe.Add(a, uint32(c)+244))
	kr = sU
	goto by
ag:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kp
	*(*int32)(unsafe.Add(a, uint32(d))) = ko
	goto c9
db:
	ee = 1
	kk = 0
	kl = aI * 48
	km = aI<<(uint(ee)%32) | base.B2i32(23 < uint32(ee<<(uint(kk-base.I32_clz(kl-ee))%32)-kl))
	m.StepsLeft = b - 1
	ef = Fn1061(m, km*24)
	a = m.M
	b = m.StepsLeft
	if ef == kk {
		kq = kf
		goto da
	}
	cd = kf
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = cd + ef
	eh = cd + Q
	xU = *(*int64)(unsafe.Add(a, uint32(eh)+16))
	*(*int64)(unsafe.Add(a, uint32(eg)+16)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(eh)+8))
	*(*int64)(unsafe.Add(a, uint32(eg)+8)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(eh)))
	*(*int64)(unsafe.Add(a, uint32(eg))) = xW
	kn = cd + 24
	if uint32(Q+kn) < uint32(Q+aI*24) {
		cd = kn
		goto dc
	}
	ko = ef
	kp = km
	goto ag
dd:
	m.StepsLeft = b - 1
	kj = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if kj != 0 {
		ko = kj
		kp = 1
		goto ag
	}
	ce = 0
	goto G
c5:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI == 0 {
		goto dd
	}
	if uint32(aI) < 44739243 {
		goto db
	}
	ce = 0
	goto G
c6:
	ce = 0
	goto G
c7:
	aJ = ed
	aK = Q
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xR = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = xT
	kh = 24
	ki = aK + kh
	if uint32(ki) < uint32(Q+kg*24) {
		aJ = aJ + kh
		aK = ki
		goto de
	}
	goto c8
df:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6+16)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+16))
	m.StepsLeft = b - 1
	Fn6684(m, s8)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bs:
	ks = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != c+256 {
		goto dg
	}
	m.StepsLeft = b - 1
	em = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto dh
	}
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kt != 0 {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = em
dk:
	kD = 1
dl:
	ch = kD
H:
	if ch == 0 {
		goto df
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	kE = s4
	kF = s3
	goto bt
ah:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kC
	*(*int32)(unsafe.Add(a, uint32(d))) = kB
	goto dk
dm:
	en = 1
	kx = 0
	ky = aL * 48
	kz = aL<<(uint(en)%32) | base.B2i32(23 < uint32(en<<(uint(kx-base.I32_clz(ky-en))%32)-ky))
	m.StepsLeft = b - 1
	eo = Fn1061(m, kz*24)
	a = m.M
	b = m.StepsLeft
	if eo == kx {
		kD = ks
		goto dl
	}
	cg = ks
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = cg + eo
	eq = cg + R
	x0 = *(*int64)(unsafe.Add(a, uint32(eq)+16))
	*(*int64)(unsafe.Add(a, uint32(ep)+16)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(eq)+8))
	*(*int64)(unsafe.Add(a, uint32(ep)+8)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(eq)))
	*(*int64)(unsafe.Add(a, uint32(ep))) = x2
	kA = cg + 24
	if uint32(R+kA) < uint32(R+aL*24) {
		cg = kA
		goto dn
	}
	kB = eo
	kC = kz
	goto ah
do:
	m.StepsLeft = b - 1
	kw = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if kw != 0 {
		kB = kw
		kC = 1
		goto ah
	}
	ch = 0
	goto H
dg:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL == 0 {
		goto do
	}
	if uint32(aL) < 44739243 {
		goto dm
	}
	ch = 0
	goto H
dh:
	ch = 0
	goto H
di:
	aM = em
	aN = R
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = xZ
	ku = 24
	kv = aN + ku
	if uint32(kv) < uint32(R+kt*24) {
		aM = aM + ku
		aN = kv
		goto dp
	}
	goto dj
dq:
	tf = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	tg = *(*int32)(unsafe.Add(a, uint32(tf+16)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)+16))
	m.StepsLeft = b - 1
	Fn6684(m, th)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bq:
	kG = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != c+256 {
		goto dr
	}
	m.StepsLeft = b - 1
	eu = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto ds
	}
	kH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kH != 0 {
		goto dt
	}
du:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
dv:
	kR = 1
dw:
	cl = kR
I:
	if cl == 0 {
		goto dq
	}
	tc = *(*int32)(unsafe.Add(a, uint32(c)+244))
	td = *(*int32)(unsafe.Add(a, uint32(c)+240))
	kS = td
	kT = tc
	goto br
ai:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kQ
	*(*int32)(unsafe.Add(a, uint32(d))) = kP
	goto dv
dx:
	ev = 1
	kL = 0
	kM = aO * 48
	kN = aO<<(uint(ev)%32) | base.B2i32(23 < uint32(ev<<(uint(kL-base.I32_clz(kM-ev))%32)-kM))
	m.StepsLeft = b - 1
	ew = Fn1061(m, kN*24)
	a = m.M
	b = m.StepsLeft
	if ew == kL {
		kR = kG
		goto dw
	}
	ck = kG
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = ck + ew
	ey = ck + S
	x6 = *(*int64)(unsafe.Add(a, uint32(ey)+16))
	*(*int64)(unsafe.Add(a, uint32(ex)+16)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(ey)+8))
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(ex))) = x8
	kO = ck + 24
	if uint32(S+kO) < uint32(S+aO*24) {
		ck = kO
		goto dy
	}
	kP = ew
	kQ = kN
	goto ai
dz:
	m.StepsLeft = b - 1
	kK = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if kK != 0 {
		kP = kK
		kQ = 1
		goto ai
	}
	cl = 0
	goto I
dr:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == 0 {
		goto dz
	}
	if uint32(aO) < 44739243 {
		goto dx
	}
	cl = 0
	goto I
ds:
	cl = 0
	goto I
dt:
	aP = eu
	aQ = S
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = x5
	kI = 24
	kJ = aQ + kI
	if uint32(kJ) < uint32(S+kH*24) {
		aP = aP + kI
		aQ = kJ
		goto dA
	}
	goto du
dB:
	to = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	tp = *(*int32)(unsafe.Add(a, uint32(to+16)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+16))
	m.StepsLeft = b - 1
	Fn6684(m, tq)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bo:
	kU = 0
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != c+256 {
		goto dC
	}
	m.StepsLeft = b - 1
	eC = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto dD
	}
	kV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kV != 0 {
		goto dE
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
dG:
	k5 = 1
dH:
	cp = k5
J:
	if cp == 0 {
		goto dB
	}
	tl = *(*int32)(unsafe.Add(a, uint32(c)+244))
	tm = *(*int32)(unsafe.Add(a, uint32(c)+240))
	k6 = tm
	k7 = tl
	goto bp
aj:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k4
	*(*int32)(unsafe.Add(a, uint32(d))) = k3
	goto dG
dI:
	eD = 1
	kZ = 0
	k0 = aR * 48
	k1 = aR<<(uint(eD)%32) | base.B2i32(23 < uint32(eD<<(uint(kZ-base.I32_clz(k0-eD))%32)-k0))
	m.StepsLeft = b - 1
	eE = Fn1061(m, k1*24)
	a = m.M
	b = m.StepsLeft
	if eE == kZ {
		k5 = kU
		goto dH
	}
	co = kU
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = co + eE
	eG = co + T
	yc = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	*(*int64)(unsafe.Add(a, uint32(eF)+16)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(eG)+8))
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(eF))) = ye
	k2 = co + 24
	if uint32(T+k2) < uint32(T+aR*24) {
		co = k2
		goto dJ
	}
	k3 = eE
	k4 = k1
	goto aj
dK:
	m.StepsLeft = b - 1
	kY = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if kY != 0 {
		k3 = kY
		k4 = 1
		goto aj
	}
	cp = 0
	goto J
dC:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aR == 0 {
		goto dK
	}
	if uint32(aR) < 44739243 {
		goto dI
	}
	cp = 0
	goto J
dD:
	cp = 0
	goto J
dE:
	aS = eC
	aT = T
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = yb
	kW = 24
	kX = aT + kW
	if uint32(kX) < uint32(T+kV*24) {
		aS = aS + kW
		aT = kX
		goto dL
	}
	goto dF
dM:
	tv = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	tw = *(*int32)(unsafe.Add(a, uint32(tv+16)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+16))
	m.StepsLeft = b - 1
	Fn6684(m, tx)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bm:
	k8 = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != c+256 {
		goto dN
	}
	m.StepsLeft = b - 1
	eK = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		goto dO
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k9 != 0 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
dR:
	lj = 1
dS:
	ct = lj
K:
	if ct == 0 {
		goto dM
	}
	ts = *(*int32)(unsafe.Add(a, uint32(c)+244))
	tt = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lk = tt
	ll = ts
	goto bn
ak:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = li
	*(*int32)(unsafe.Add(a, uint32(d))) = lh
	goto dR
dT:
	eL = 1
	ld = 0
	le = aU * 48
	lf = aU<<(uint(eL)%32) | base.B2i32(23 < uint32(eL<<(uint(ld-base.I32_clz(le-eL))%32)-le))
	m.StepsLeft = b - 1
	eM = Fn1061(m, lf*24)
	a = m.M
	b = m.StepsLeft
	if eM == ld {
		lj = k8
		goto dS
	}
	cs = k8
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = cs + eM
	eO = cs + U
	yk = *(*int64)(unsafe.Add(a, uint32(eO)+16))
	*(*int64)(unsafe.Add(a, uint32(eN)+16)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(eO)+8))
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(eO)))
	*(*int64)(unsafe.Add(a, uint32(eN))) = ym
	lg = cs + 24
	if uint32(U+lg) < uint32(U+aU*24) {
		cs = lg
		goto dU
	}
	lh = eM
	li = lf
	goto ak
dV:
	m.StepsLeft = b - 1
	lc = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if lc != 0 {
		lh = lc
		li = 1
		goto ak
	}
	ct = 0
	goto K
dN:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU == 0 {
		goto dV
	}
	if uint32(aU) < 44739243 {
		goto dT
	}
	ct = 0
	goto K
dO:
	ct = 0
	goto K
dP:
	aV = eK
	aW = U
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = yj
	la = 24
	lb = aW + la
	if uint32(lb) < uint32(U+k9*24) {
		aV = aV + la
		aW = lb
		goto dW
	}
	goto dQ
dX:
	tC = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	tD = *(*int32)(unsafe.Add(a, uint32(tC+16)))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+16))
	m.StepsLeft = b - 1
	Fn6684(m, tE)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bk:
	lm = 0
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V != c+256 {
		goto dY
	}
	m.StepsLeft = b - 1
	eT = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if eT == 0 {
		goto dZ
	}
	ln = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ln != 0 {
		goto d0
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
d2:
	lx = 1
d3:
	cw = lx
L:
	if cw == 0 {
		goto dX
	}
	tz = *(*int32)(unsafe.Add(a, uint32(c)+244))
	tA = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ly = tA
	lz = tz
	goto bl
al:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lw
	*(*int32)(unsafe.Add(a, uint32(d))) = lv
	goto d2
d4:
	eU = 1
	lr = 0
	ls = aX * 48
	lt = aX<<(uint(eU)%32) | base.B2i32(23 < uint32(eU<<(uint(lr-base.I32_clz(ls-eU))%32)-ls))
	m.StepsLeft = b - 1
	eV = Fn1061(m, lt*24)
	a = m.M
	b = m.StepsLeft
	if eV == lr {
		lx = lm
		goto d3
	}
	cv = lm
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = cv + eV
	eX = cv + V
	ys = *(*int64)(unsafe.Add(a, uint32(eX)+16))
	*(*int64)(unsafe.Add(a, uint32(eW)+16)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(eX)+8))
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(eW))) = yu
	lu = cv + 24
	if uint32(V+lu) < uint32(V+aX*24) {
		cv = lu
		goto d5
	}
	lv = eV
	lw = lt
	goto al
d6:
	m.StepsLeft = b - 1
	lq = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if lq != 0 {
		lv = lq
		lw = 1
		goto al
	}
	cw = 0
	goto L
dY:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX == 0 {
		goto d6
	}
	if uint32(aX) < 44739243 {
		goto d4
	}
	cw = 0
	goto L
dZ:
	cw = 0
	goto L
d0:
	aY = eT
	aZ = V
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yp = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = yr
	lo = 24
	lp = aZ + lo
	if uint32(lp) < uint32(V+ln*24) {
		aY = aY + lo
		aZ = lp
		goto d7
	}
	goto d1
d8:
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ+16)))
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+16))
	m.StepsLeft = b - 1
	Fn6684(m, tL)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bi:
	lA = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W != c+256 {
		goto d9
	}
	m.StepsLeft = b - 1
	e2 = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if e2 == 0 {
		goto ea
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lB != 0 {
		goto eb
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
ed:
	lL = 1
ee:
	cz = lL
M:
	if cz == 0 {
		goto d8
	}
	tG = *(*int32)(unsafe.Add(a, uint32(c)+244))
	tH = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lM = tH
	lN = tG
	goto bj
am:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(d))) = lJ
	goto ed
ef:
	e3 = 1
	lF = 0
	lG = a0 * 48
	lH = a0<<(uint(e3)%32) | base.B2i32(23 < uint32(e3<<(uint(lF-base.I32_clz(lG-e3))%32)-lG))
	m.StepsLeft = b - 1
	e4 = Fn1061(m, lH*24)
	a = m.M
	b = m.StepsLeft
	if e4 == lF {
		lL = lA
		goto ee
	}
	cy = lA
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = cy + e4
	e6 = cy + W
	yA = *(*int64)(unsafe.Add(a, uint32(e6)+16))
	*(*int64)(unsafe.Add(a, uint32(e5)+16)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(e6)+8))
	*(*int64)(unsafe.Add(a, uint32(e5)+8)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(e5))) = yC
	lI = cy + 24
	if uint32(W+lI) < uint32(W+a0*24) {
		cy = lI
		goto eg
	}
	lJ = e4
	lK = lH
	goto am
eh:
	m.StepsLeft = b - 1
	lE = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if lE != 0 {
		lJ = lE
		lK = 1
		goto am
	}
	cz = 0
	goto M
d9:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a0 == 0 {
		goto eh
	}
	if uint32(a0) < 44739243 {
		goto ef
	}
	cz = 0
	goto M
ea:
	cz = 0
	goto M
eb:
	a1 = e2
	a2 = W
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yx = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = yz
	lC = 24
	lD = a2 + lC
	if uint32(lD) < uint32(W+lB*24) {
		a1 = a1 + lC
		a2 = lD
		goto ei
	}
	goto ec
ej:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8618263
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	wp = m.G0
	dl = wp - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = qn
	*(*int32)(unsafe.Add(a, uint32(dl))) = bu
	m.StepsLeft = b - 1
	wq = Fn10873(m, 8584077, dl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = wq
	base.Wasm_trap_unreachable()
	for {
	}
el:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
em:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
an:
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	qg = *(*int32)(unsafe.Add(a, uint32(v1+16)))
	v2 = *(*int32)(unsafe.Add(a, uint32(qg)+96))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+288))
	qh = *(*int32)(unsafe.Add(a, uint32(v3)+32))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+24))
	if uint32(bt) < uint32(qi) {
		goto en
	}
	gI = bt
	gJ = qi
	goto B
v:
	bt = int32(int64(de<<(uint(df)%32)) | int64(dg))
	goto an
ao:
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ+16)))
	m.StepsLeft = b - 1
	f5 = Fn7165(m, vK, l0, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = f5
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1288
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = pX
	if f5 != 0 {
		goto eo
	}
	qe = pX
	qf = j
ep:
	*(*int32)(unsafe.Add(a, uint32(qf))) = qe
	e = 0
	goto b
w:
	bp = int32(int64(c8<<(uint(c9)%32)) | int64(da))
	goto ao
ap:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if fU != 0 {
		goto eq
	}
	goto c
x:
	bk = int32(int64(c1<<(uint(c2)%32)) | int64(c3))
	goto ap
aq:
	if l == g {
		goto a
	}
	oK = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	oL = l + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = oL
	oM = oK & 255
	oN = 0
	if oN <= oK {
		goto er
	}
	if g == oL {
		goto a
	}
	oO = oM & 127
	oP = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	oQ = l + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = oQ
	oR = oP & 255
	if 0 <= oP {
		goto es
	}
	if g == oQ {
		goto a
	}
	oS = oR<<7&16256 | oO
	oT = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	oU = l + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = oU
	oV = oT & 255
	if 0 <= oT {
		goto et
	}
	if g == oU {
		goto a
	}
	oW = oV<<14&2080768 | oS
	oX = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	oY = l + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = oY
	oZ = oX & 255
	if 0 <= oX {
		goto eu
	}
	if g == oY {
		goto a
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l + 5
	if 15 < uint32(o0) {
		goto a
	}
	cW = oZ<<21&266338304 | o0<<28 | oW
ev:
	uR = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	uS = *(*int32)(unsafe.Add(a, uint32(uR+16)))
	m.StepsLeft = b - 1
	o1 = Fn7164(m, uS, l0, bg, cW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1288
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = o2
	if o1 != 0 {
		goto ew
	}
	pt = o2
	pu = j
ex:
	*(*int32)(unsafe.Add(a, uint32(pu))) = pt
	e = 0
	goto b
y:
	l = cQ
	bg = int32(int64(cS<<(uint(cP)%32)) | int64(cR))
	goto aq
ar:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if fF != 0 {
		goto ey
	}
	goto c
z:
	bc = int32(int64(cJ<<(uint(cK)%32)) | int64(cL))
	goto ar
be:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if fy == 0 {
		goto c
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)+240))
	up = *(*int32)(unsafe.Add(a, uint32(ob+fy*24-16)))
	fz = fy - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = fz
	uq = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if uq == fz {
		goto ez
	}
	oo = ob
	op = fz
eA:
	cI = oo + op*24
	*(*int64)(unsafe.Add(a, uint32(cI)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(cI))) = 221
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = 0
	ut = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = ut + 1
	goto d
bd:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if fr == 0 {
		goto c
	}
	nW = *(*int32)(unsafe.Add(a, uint32(c)+240))
	uh = *(*int32)(unsafe.Add(a, uint32(nW+fr*24-16)))
	fs = fr - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = fs
	ui = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if ui == fs {
		goto eB
	}
	n9 = nW
	oa = fs
eC:
	cF = n9 + oa*24
	*(*int64)(unsafe.Add(a, uint32(cF)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = uh
	*(*int64)(unsafe.Add(a, uint32(cF))) = 223
	*(*int32)(unsafe.Add(a, uint32(cF)+20)) = 0
	ul = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = ul + 1
	goto d
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if fj == 0 {
		goto c
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+240))
	t9 = *(*int32)(unsafe.Add(a, uint32(nH+fj*24-16)))
	fk = fj - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = fk
	ua = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if ua == fk {
		goto eD
	}
	nU = nH
	nV = fk
eE:
	cC = nU + nV*24
	*(*int64)(unsafe.Add(a, uint32(cC)+12)) = 0
	fq = 1
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = t9<<(uint(fq)%32) | fq
	*(*int64)(unsafe.Add(a, uint32(cC))) = 216
	*(*int32)(unsafe.Add(a, uint32(cC)+20)) = 0
	ud = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = ud + fq
	goto d
bb:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == w {
		ao = D
		goto l
	}
	nk = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	nl = w + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = nl
	nm = nk & 255
	nn = 0
	if nn <= nk {
		goto eF
	}
	if nl == D {
		ao = D
		goto l
	}
	no = nm & 127
	np = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	nq = w + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = nq
	nr = np & 255
	if 0 <= np {
		goto eG
	}
	if nq == D {
		ao = D
		goto l
	}
	ns = nr<<7&16256 | no
	nt = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	nu = w + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = nu
	nv = nt & 255
	if 0 <= nt {
		goto eH
	}
	if nu == D {
		ao = D
		goto l
	}
	nw = nv<<14&2080768 | ns
	nx = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	ny = w + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ny
	nz = nx & 255
	if 0 <= nx {
		goto eI
	}
	if ny == D {
		ao = D
		goto l
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	nB = w + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = nB
	if uint32(nA) <= 15 {
		bc = nz<<21&266338304 | nA<<28 | nw
		goto ar
	}
	ao = nB
l:
	t6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	t7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 8400648
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = t7 + ao - t6
	nC = c + 160
	t8 = m.G0
	nD = 16
	fi = t8 - nD
	m.G0 = fi
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = nC
	m.StepsLeft = b - 1
	nE = Fn5133(m, 8452102, nC)
	a = m.M
	b = m.StepsLeft
	m.G0 = fi + nD
	if nE == 0 {
		goto a
	}
	nF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nE
	if nG == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, nG)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
bc:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == v {
		an = g
		goto m
	}
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	fc = v + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fc
	m3 = m2 & 255
	m4 = 0
	if m4 <= m2 {
		goto eJ
	}
	if fc == g {
		an = g
		goto m
	}
	m5 = m3 & 127
	m6 = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	fd = v + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fd
	m7 = m6 & 255
	if 0 <= m6 {
		goto eK
	}
	if fd == g {
		an = g
		goto m
	}
	m8 = m7<<7&16256 | m5
	m9 = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	fe = v + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fe
	na = m9 & 255
	if 0 <= m9 {
		goto eL
	}
	if fe == g {
		an = g
		goto m
	}
	nb = na<<14&2080768 | m8
	nc = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	ff = v + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ff
	nd = nc & 255
	if 0 <= nc {
		goto eM
	}
	if ff == g {
		an = g
		goto m
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	fg = v + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = fg
	if uint32(ne) <= 15 {
		goto eN
	}
	an = fg
m:
	t3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	t4 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 8400648
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = t4 + an - t3
	nf = c + 144
	t5 = m.G0
	ng = 16
	fh = t5 - ng
	m.G0 = fh
	*(*int32)(unsafe.Add(a, uint32(fh)+12)) = nf
	m.StepsLeft = b - 1
	nh = Fn5133(m, 8452102, nf)
	a = m.M
	b = m.StepsLeft
	m.G0 = fh + ng
	if nh == 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nh
	if nj == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, nj)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
ba:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == u {
		am = C
		goto n
	}
	mF = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	mG = u + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mG
	mH = mF & 255
	mI = 0
	if mI <= mF {
		goto eO
	}
	if mG == C {
		am = C
		goto n
	}
	mJ = mH & 127
	mK = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	mL = u + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mL
	mM = mK & 255
	if 0 <= mK {
		goto eP
	}
	if mL == C {
		am = C
		goto n
	}
	mN = mM<<7&16256 | mJ
	mO = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	mP = u + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mP
	mQ = mO & 255
	if 0 <= mO {
		goto eQ
	}
	if mP == C {
		am = C
		goto n
	}
	mR = mQ<<14&2080768 | mN
	mS = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	mT = u + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mT
	mU = mS & 255
	if 0 <= mS {
		goto eR
	}
	if mT == C {
		am = C
		goto n
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	mW = u + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mW
	if uint32(mV) <= 15 {
		bk = mU<<21&266338304 | mV<<28 | mR
		goto ap
	}
	am = mW
n:
	t0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	t1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 8400648
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = t1 + am - t0
	mX = c + 128
	t2 = m.G0
	mY = 16
	fb = t2 - mY
	m.G0 = fb
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = mX
	m.StepsLeft = b - 1
	mZ = Fn5133(m, 8452102, mX)
	a = m.M
	b = m.StepsLeft
	m.G0 = fb + mY
	if mZ == 0 {
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = mZ
	if m1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, m1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
a9:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == t {
		al = B
		goto o
	}
	mi = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	mj = t + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mj
	mk = mi & 255
	ml = 0
	if ml <= mi {
		goto eS
	}
	if mj == B {
		al = B
		goto o
	}
	mm = mk & 127
	mn = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	mo = t + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mo
	mp = mn & 255
	if 0 <= mn {
		goto eT
	}
	if mo == B {
		al = B
		goto o
	}
	mq = mp<<7&16256 | mm
	mr = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	ms = t + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ms
	mt = mr & 255
	if 0 <= mr {
		goto eU
	}
	if ms == B {
		al = B
		goto o
	}
	mu = mt<<14&2080768 | mq
	mv = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	mw = t + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mw
	mx = mv & 255
	if 0 <= mv {
		goto eV
	}
	if mw == B {
		al = B
		goto o
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	mz = t + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mz
	if uint32(my) <= 15 {
		bp = mx<<21&266338304 | my<<28 | mu
		goto ao
	}
	al = mz
o:
	tX = *(*int32)(unsafe.Add(a, uint32(l2)))
	tY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8400648
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = tY + al - tX
	mA = c + 112
	tZ = m.G0
	mB = 16
	fa = tZ - mB
	m.G0 = fa
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = mA
	m.StepsLeft = b - 1
	mC = Fn5133(m, 8452102, mA)
	a = m.M
	b = m.StepsLeft
	m.G0 = fa + mB
	if mC == 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mC
	if mE == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, mE)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
a8:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == s {
		ak = A
		goto p
	}
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	lR = s + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = lR
	lS = lQ & 255
	lT = 0
	if lT <= lQ {
		goto eW
	}
	if lR == A {
		ak = A
		goto p
	}
	lU = lS & 127
	lV = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	lW = s + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = lW
	lX = lV & 255
	if 0 <= lV {
		goto eX
	}
	if lW == A {
		ak = A
		goto p
	}
	lY = lX<<7&16256 | lU
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	l5 = s + 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l5
	l6 = lZ & 255
	if 0 <= lZ {
		goto eY
	}
	if l5 == A {
		ak = A
		goto p
	}
	l7 = l6<<14&2080768 | lY
	l8 = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	l9 = s + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l9
	ma = l8 & 255
	if 0 <= l8 {
		goto eZ
	}
	if l9 == A {
		ak = A
		goto p
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	mc = s + 5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = mc
	if uint32(mb) <= 15 {
		bt = ma<<21&266338304 | mb<<28 | l7
		goto an
	}
	ak = mc
p:
	tU = *(*int32)(unsafe.Add(a, uint32(l2)))
	tV = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8400648
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = tV + ak - tU
	md = c + 96
	tW = m.G0
	me = 16
	e9 = tW - me
	m.G0 = e9
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = md
	m.StepsLeft = b - 1
	mf = Fn5133(m, 8452102, md)
	a = m.M
	b = m.StepsLeft
	m.G0 = e9 + me
	if mf == 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mf
	if mh == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, mh)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
eW:
	de = lS
	df = 0
	dg = lT
	goto v
eX:
	de = lX
	df = 7
	dg = lU
	goto v
eY:
	de = l6
	df = 14
	dg = lY
	goto v
eZ:
	de = ma
	df = 21
	dg = l7
	goto v
eS:
	c8 = mk
	c9 = 0
	da = ml
	goto w
eT:
	c8 = mp
	c9 = 7
	da = mm
	goto w
eU:
	c8 = mt
	c9 = 14
	da = mq
	goto w
eV:
	c8 = mx
	c9 = 21
	da = mu
	goto w
eO:
	c1 = mH
	c2 = 0
	c3 = mI
	goto x
eP:
	c1 = mM
	c2 = 7
	c3 = mJ
	goto x
eQ:
	c1 = mQ
	c2 = 14
	c3 = mN
	goto x
eR:
	c1 = mU
	c2 = 21
	c3 = mR
	goto x
eN:
	l = fg
	bg = nd<<21&266338304 | ne<<28 | nb
	goto aq
eJ:
	cP = 0
	cQ = fc
	cR = m4
	cS = m3
	goto y
eK:
	cP = 7
	cQ = fd
	cR = m5
	cS = m7
	goto y
eL:
	cP = 14
	cQ = fe
	cR = m8
	cS = na
	goto y
eM:
	cP = 21
	cQ = ff
	cR = nb
	cS = nd
	goto y
eF:
	cJ = nm
	cK = 0
	cL = nn
	goto z
eG:
	cJ = nr
	cK = 7
	cL = no
	goto z
eH:
	cJ = nv
	cK = 14
	cL = ns
	goto z
eI:
	cJ = nz
	cK = 21
	cL = nw
	goto z
e0:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	uf = *(*int32)(unsafe.Add(a, uint32(ue+16)))
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+16))
	m.StepsLeft = b - 1
	Fn6684(m, ug)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
eD:
	nI = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X != c+256 {
		goto e1
	}
	m.StepsLeft = b - 1
	fl = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if fl == 0 {
		goto e2
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nJ != 0 {
		goto e3
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = fl
e5:
	nT = 1
e6:
	cB = nT
N:
	if cB == 0 {
		goto e0
	}
	ub = *(*int32)(unsafe.Add(a, uint32(c)+244))
	uc = *(*int32)(unsafe.Add(a, uint32(c)+240))
	nU = uc
	nV = ub
	goto eE
as:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nS
	*(*int32)(unsafe.Add(a, uint32(d))) = nR
	goto e5
e7:
	fm = 1
	nN = 0
	nO = a3 * 48
	nP = a3<<(uint(fm)%32) | base.B2i32(23 < uint32(fm<<(uint(nN-base.I32_clz(nO-fm))%32)-nO))
	m.StepsLeft = b - 1
	fn = Fn1061(m, nP*24)
	a = m.M
	b = m.StepsLeft
	if fn == nN {
		nT = nI
		goto e6
	}
	cA = nI
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = cA + fn
	fp = cA + X
	yJ = *(*int64)(unsafe.Add(a, uint32(fp)+16))
	*(*int64)(unsafe.Add(a, uint32(fo)+16)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	*(*int64)(unsafe.Add(a, uint32(fo)+8)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(fo))) = yL
	nQ = cA + 24
	if uint32(X+nQ) < uint32(X+a3*24) {
		cA = nQ
		goto e8
	}
	nR = fn
	nS = nP
	goto as
e9:
	m.StepsLeft = b - 1
	nM = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if nM != 0 {
		nR = nM
		nS = 1
		goto as
	}
	cB = 0
	goto N
e1:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a3 == 0 {
		goto e9
	}
	if uint32(a3) < 44739243 {
		goto e7
	}
	cB = 0
	goto N
e2:
	cB = 0
	goto N
e3:
	a4 = fl
	a5 = X
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yG = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = yI
	nK = 24
	nL = a5 + nK
	if uint32(nL) < uint32(X+nJ*24) {
		a4 = a4 + nK
		a5 = nL
		goto fa
	}
	goto e4
fb:
	um = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	un = *(*int32)(unsafe.Add(a, uint32(um+16)))
	uo = *(*int32)(unsafe.Add(a, uint32(un)+16))
	m.StepsLeft = b - 1
	Fn6684(m, uo)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
eB:
	nX = 0
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != c+256 {
		goto fc
	}
	m.StepsLeft = b - 1
	ft = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if ft == 0 {
		goto fd
	}
	nY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nY != 0 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
fg:
	n8 = 1
fh:
	cE = n8
O:
	if cE == 0 {
		goto fb
	}
	uj = *(*int32)(unsafe.Add(a, uint32(c)+244))
	uk = *(*int32)(unsafe.Add(a, uint32(c)+240))
	n9 = uk
	oa = uj
	goto eC
at:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n7
	*(*int32)(unsafe.Add(a, uint32(d))) = n6
	goto fg
fi:
	fu = 1
	n2 = 0
	n3 = a6 * 48
	n4 = a6<<(uint(fu)%32) | base.B2i32(23 < uint32(fu<<(uint(n2-base.I32_clz(n3-fu))%32)-n3))
	m.StepsLeft = b - 1
	fv = Fn1061(m, n4*24)
	a = m.M
	b = m.StepsLeft
	if fv == n2 {
		n8 = nX
		goto fh
	}
	cD = nX
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = cD + fv
	fx = cD + Y
	yP = *(*int64)(unsafe.Add(a, uint32(fx)+16))
	*(*int64)(unsafe.Add(a, uint32(fw)+16)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(fx)+8))
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(fw))) = yR
	n5 = cD + 24
	if uint32(Y+n5) < uint32(Y+a6*24) {
		cD = n5
		goto fj
	}
	n6 = fv
	n7 = n4
	goto at
fk:
	m.StepsLeft = b - 1
	n1 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if n1 != 0 {
		n6 = n1
		n7 = 1
		goto at
	}
	cE = 0
	goto O
fc:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a6 == 0 {
		goto fk
	}
	if uint32(a6) < 44739243 {
		goto fi
	}
	cE = 0
	goto O
fd:
	cE = 0
	goto O
fe:
	a7 = ft
	a8 = Y
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yM = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = yO
	nZ = 24
	n0 = a8 + nZ
	if uint32(n0) < uint32(Y+nY*24) {
		a7 = a7 + nZ
		a8 = n0
		goto fl
	}
	goto ff
fm:
	uu = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	uv = *(*int32)(unsafe.Add(a, uint32(uu+16)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+16))
	m.StepsLeft = b - 1
	Fn6684(m, uw)
	a = m.M
	b = m.StepsLeft
	goto a
ez:
	oc = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != c+256 {
		goto fn
	}
	m.StepsLeft = b - 1
	fA = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		goto fo
	}
	od = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if od != 0 {
		goto fp
	}
fq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = fA
fr:
	on = 1
fs:
	cH = on
P:
	if cH == 0 {
		goto fm
	}
	ur = *(*int32)(unsafe.Add(a, uint32(c)+244))
	us = *(*int32)(unsafe.Add(a, uint32(c)+240))
	oo = us
	op = ur
	goto eA
au:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = om
	*(*int32)(unsafe.Add(a, uint32(d))) = ol
	goto fr
ft:
	fB = 1
	oh = 0
	oi = a9 * 48
	oj = a9<<(uint(fB)%32) | base.B2i32(23 < uint32(fB<<(uint(oh-base.I32_clz(oi-fB))%32)-oi))
	m.StepsLeft = b - 1
	fC = Fn1061(m, oj*24)
	a = m.M
	b = m.StepsLeft
	if fC == oh {
		on = oc
		goto fs
	}
	cG = oc
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = cG + fC
	fE = cG + Z
	yV = *(*int64)(unsafe.Add(a, uint32(fE)+16))
	*(*int64)(unsafe.Add(a, uint32(fD)+16)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(fD))) = yX
	ok = cG + 24
	if uint32(Z+ok) < uint32(Z+a9*24) {
		cG = ok
		goto fu
	}
	ol = fC
	om = oj
	goto au
fv:
	m.StepsLeft = b - 1
	og = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if og != 0 {
		ol = og
		om = 1
		goto au
	}
	cH = 0
	goto P
fn:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a9 == 0 {
		goto fv
	}
	if uint32(a9) < 44739243 {
		goto ft
	}
	cH = 0
	goto P
fo:
	cH = 0
	goto P
fp:
	ba = fA
	bb = Z
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yS = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = yU
	oe = 24
	of = bb + oe
	if uint32(of) < uint32(Z+od*24) {
		ba = ba + oe
		bb = of
		goto fw
	}
	goto fq
fx:
	gI = bc
	gJ = ot
	goto B
ey:
	ux = *(*int32)(unsafe.Add(a, uint32(c)+240))
	oq = 16
	uy = *(*int32)(unsafe.Add(a, uint32(ux+fF*24-oq)))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = fF - 1
	uz = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	uA = *(*int32)(unsafe.Add(a, uint32(uz+oq)))
	m.StepsLeft = b - 1
	fG = Fn7164(m, uA, l0, bc, uy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = fG
	or = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1288
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = or
	if fG != 0 {
		goto fy
	}
	oI = or
	oJ = j
fz:
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oI
	e = 0
	goto b
fy:
	uB = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	uC = *(*int32)(unsafe.Add(a, uint32(uB+16)))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+96))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+288))
	os = *(*int32)(unsafe.Add(a, uint32(uE)+32))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+24))
	if uint32(ot) <= uint32(bc) {
		goto fx
	}
	uF = *(*int32)(unsafe.Add(a, uint32(os)+20))
	yY = int64(*(*uint32)(unsafe.Add(a, uint32(uF+bc<<2))))
	ou = *(*int32)(unsafe.Add(a, uint32(c)+244))
	uG = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if ou == uG {
		goto fA
	}
	oH = ou
fB:
	uI = *(*int32)(unsafe.Add(a, uint32(c)+240))
	cO = uI + oH*24
	*(*int64)(unsafe.Add(a, uint32(cO)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = fG
	*(*int64)(unsafe.Add(a, uint32(cO))) = yY<<9 | 200
	*(*int32)(unsafe.Add(a, uint32(cO)+20)) = 0
	uJ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = uJ + 1
	uK = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	uL = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uL
	goto d
fC:
	uM = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	uN = *(*int32)(unsafe.Add(a, uint32(uM+16)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+16))
	m.StepsLeft = b - 1
	Fn6684(m, uO)
	a = m.M
	b = m.StepsLeft
	uP = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	oI = uQ
	oJ = uP
	goto fz
fA:
	ov = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != c+256 {
		goto fD
	}
	m.StepsLeft = b - 1
	fH = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		goto fE
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ow != 0 {
		goto fF
	}
fG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = fH
fH:
	oG = 1
fI:
	cN = oG
Q:
	if cN == 0 {
		goto fC
	}
	uH = *(*int32)(unsafe.Add(a, uint32(c)+244))
	oH = uH
	goto fB
av:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oF
	*(*int32)(unsafe.Add(a, uint32(d))) = oE
	goto fH
fJ:
	fI = 1
	oA = 0
	oB = bd * 48
	oC = bd<<(uint(fI)%32) | base.B2i32(23 < uint32(fI<<(uint(oA-base.I32_clz(oB-fI))%32)-oB))
	m.StepsLeft = b - 1
	fJ = Fn1061(m, oC*24)
	a = m.M
	b = m.StepsLeft
	if fJ == oA {
		oG = ov
		goto fI
	}
	cM = ov
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = cM + fJ
	fL = cM + aa
	y2 = *(*int64)(unsafe.Add(a, uint32(fL)+16))
	*(*int64)(unsafe.Add(a, uint32(fK)+16)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(fL)+8))
	*(*int64)(unsafe.Add(a, uint32(fK)+8)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(fL)))
	*(*int64)(unsafe.Add(a, uint32(fK))) = y4
	oD = cM + 24
	if uint32(aa+oD) < uint32(aa+bd*24) {
		cM = oD
		goto fK
	}
	oE = fJ
	oF = oC
	goto av
fL:
	m.StepsLeft = b - 1
	oz = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if oz != 0 {
		oE = oz
		oF = 1
		goto av
	}
	cN = 0
	goto Q
fD:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bd == 0 {
		goto fL
	}
	if uint32(bd) < 44739243 {
		goto fJ
	}
	cN = 0
	goto Q
fE:
	cN = 0
	goto Q
fF:
	be = fH
	bf = aa
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yZ = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(be))) = y1
	ox = 24
	oy = bf + ox
	if uint32(oy) < uint32(aa+ow*24) {
		be = be + ox
		bf = oy
		goto fM
	}
	goto fG
A:
	cW = int32(int64(cT<<(uint(cU)%32)) | int64(cV))
	goto ev
er:
	cT = oM
	cU = 0
	cV = oN
	goto A
es:
	cT = oR
	cU = 7
	cV = oO
	goto A
et:
	cT = oV
	cU = 14
	cV = oS
	goto A
eu:
	cT = oZ
	cU = 21
	cV = oW
	goto A
fN:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	vg = m.G0
	c0 = vg - 16
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = pe
	*(*int32)(unsafe.Add(a, uint32(c0))) = bg
	m.StepsLeft = b - 1
	vh = Fn10873(m, 8584077, c0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = vh
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	if cW != 0 {
		goto fP
	}
fQ:
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ+16)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+96))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+288))
	pd = *(*int32)(unsafe.Add(a, uint32(u2)+32))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+24))
	if uint32(pe) <= uint32(bg) {
		goto fO
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(pd)+20))
	y5 = int64(*(*uint32)(unsafe.Add(a, uint32(u3+bg<<2))))
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	pf = *(*int32)(unsafe.Add(a, uint32(c)+244))
	u5 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if pf == u5 {
		goto fR
	}
	ps = pf
fS:
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	cZ = u7 + ps*24
	*(*int64)(unsafe.Add(a, uint32(cZ)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(cZ))) = y5<<9 | 200
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = 0
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = u8 + 1
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	va = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	*(*int32)(unsafe.Add(a, uint32(u9))) = va
	goto d
fP:
	uT = *(*int32)(unsafe.Add(a, uint32(c)+244))
	fM = uT
	fN = cW - 1
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fM == 0 {
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	uU = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(uU)))
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(o3)+15)))
	if uV != 3 {
		goto fN
	}
	uW = *(*int32)(unsafe.Add(a, uint32(c)+240))
	o4 = 24
	o5 = 0
	gK = *(*int64)(unsafe.Add(a, uint32(o3)+16))
	if 238 <= uint64(gK&510) {
		goto fU
	}
	o6 = o5
fV:
	o7 = o6 & 255
	if uint32(o7) <= 16 {
		goto fW
	}
	o8 = o5
fX:
	uY = *(*int32)(unsafe.Add(a, uint32(fO)+20))
	m.StepsLeft = b - 1
	Fn7134(m, fO, uW+fM*o4-o4, gK, uY+o8)
	a = m.M
	b = m.StepsLeft
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if o9 == 0 {
		goto c
	}
	pa = 1
	pb = o9 - pa
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = pb
	pc = fN - pa
	if pc != -1 {
		fM = pb
		fN = pc
		goto fT
	}
	goto fQ
fU:
	o6 = base.I32_wrap_i64(int64(uint64(gK)>>1)) - 111
	goto fV
fW:
	uX = *(*int32)(unsafe.Add(a, uint32(o7<<2)+uint32(_consts[20])))
	o8 = uX * fN
	goto fX
fY:
	vb = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	vc = *(*int32)(unsafe.Add(a, uint32(vb+16)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+16))
	m.StepsLeft = b - 1
	Fn6684(m, vd)
	a = m.M
	b = m.StepsLeft
	ve = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	vf = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	pt = vf
	pu = ve
	goto ex
fR:
	pg = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab != c+256 {
		goto fZ
	}
	m.StepsLeft = b - 1
	fP = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if fP == 0 {
		goto f0
	}
	ph = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ph != 0 {
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = fP
f3:
	pr = 1
f4:
	cY = pr
R:
	if cY == 0 {
		goto fY
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ps = u6
	goto fS
aw:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pq
	*(*int32)(unsafe.Add(a, uint32(d))) = pp
	goto f3
f5:
	fQ = 1
	pl = 0
	pm = bh * 48
	pn = bh<<(uint(fQ)%32) | base.B2i32(23 < uint32(fQ<<(uint(pl-base.I32_clz(pm-fQ))%32)-pm))
	m.StepsLeft = b - 1
	fR = Fn1061(m, pn*24)
	a = m.M
	b = m.StepsLeft
	if fR == pl {
		pr = pg
		goto f4
	}
	cX = pg
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = cX + fR
	fT = cX + ab
	y9 = *(*int64)(unsafe.Add(a, uint32(fT)+16))
	*(*int64)(unsafe.Add(a, uint32(fS)+16)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(fT)+8))
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(fT)))
	*(*int64)(unsafe.Add(a, uint32(fS))) = zb
	po = cX + 24
	if uint32(ab+po) < uint32(ab+bh*24) {
		cX = po
		goto f6
	}
	pp = fR
	pq = pn
	goto aw
f7:
	m.StepsLeft = b - 1
	pk = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if pk != 0 {
		pp = pk
		pq = 1
		goto aw
	}
	cY = 0
	goto R
fZ:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh == 0 {
		goto f7
	}
	if uint32(bh) < 44739243 {
		goto f5
	}
	cY = 0
	goto R
f0:
	cY = 0
	goto R
f1:
	bi = fP
	bj = ab
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y6 = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = y8
	pi = 24
	pj = bj + pi
	if uint32(pj) < uint32(ab+ph*24) {
		bi = bi + pi
		bj = pj
		goto f8
	}
	goto f2
f9:
	vH = m.G0
	c7 = vH - 16
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = pH
	*(*int32)(unsafe.Add(a, uint32(c7))) = bk
	m.StepsLeft = b - 1
	vI = Fn10873(m, 8584077, c7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = vI
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	vi = *(*int32)(unsafe.Add(a, uint32(c)+240))
	pv = 16
	fV = *(*int32)(unsafe.Add(a, uint32(vi+fU*24-pv)))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = fU - 1
	vj = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	vk = *(*int32)(unsafe.Add(a, uint32(vj+pv)))
	m.StepsLeft = b - 1
	bl = Fn7164(m, vk, l0, bk, fV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = bl
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1288
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = pw
	if bl != 0 {
		goto gb
	}
	pV = pw
	pW = j
gc:
	*(*int32)(unsafe.Add(a, uint32(pW))) = pV
	e = 0
	goto b
gb:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if fW == 0 {
		goto c
	}
	vl = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(vl)))
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+15)))
	if vm != 3 {
		goto ga
	}
	px = 0
	rE = *(*int64)(unsafe.Add(a, uint32(fX)+16))
	if 238 <= uint64(rE&510) {
		goto gd
	}
	py = px
ge:
	pz = py & 255
	if uint32(pz) <= 16 {
		goto gf
	}
	pA = px
gg:
	if fV != 0 {
		goto gh
	}
	pF = fW
gi:
	fZ = pF - 1
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = fZ
	vq = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	vr = *(*int32)(unsafe.Add(a, uint32(vq+16)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+96))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+288))
	pG = *(*int32)(unsafe.Add(a, uint32(vt)+32))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+24))
	if uint32(pH) <= uint32(bk) {
		goto f9
	}
	vu = *(*int32)(unsafe.Add(a, uint32(pG)+20))
	zd = int64(*(*uint32)(unsafe.Add(a, uint32(vu+bk<<2))))
	vv = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	vw = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if vw == fZ {
		goto gj
	}
	pU = fZ
gk:
	vy = *(*int32)(unsafe.Add(a, uint32(c)+240))
	c6 = vy + pU*24
	*(*int64)(unsafe.Add(a, uint32(c6)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = vv
	*(*int64)(unsafe.Add(a, uint32(c6))) = zd<<9 | 200
	*(*int32)(unsafe.Add(a, uint32(c6)+20)) = 0
	vz = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vz + 1
	vA = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	vB = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vB
	goto d
gd:
	py = base.I32_wrap_i64(int64(uint64(rE)>>1)) - 111
	goto ge
gf:
	vn = *(*int32)(unsafe.Add(a, uint32(pz<<2)+uint32(_consts[20])))
	pA = vn
	goto gg
gh:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+240))
	pB = 24
	vp = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	pC = fV
	fY = vp
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zc = *(*int64)(unsafe.Add(a, uint32(fX)+16))
	m.StepsLeft = b - 1
	Fn7134(m, bl, vo+fW*pB-pB, zc, fY)
	a = m.M
	b = m.StepsLeft
	pD = pC - 1
	if pD != 0 {
		pC = pD
		fY = fY + pA
		goto gl
	}
	pE = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if pE == 0 {
		goto c
	}
	pF = pE
	goto gi
gm:
	vC = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	vD = *(*int32)(unsafe.Add(a, uint32(vC+16)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+16))
	m.StepsLeft = b - 1
	Fn6684(m, vE)
	a = m.M
	b = m.StepsLeft
	vF = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	vG = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	pV = vG
	pW = vF
	goto gc
gj:
	pI = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != c+256 {
		goto gn
	}
	m.StepsLeft = b - 1
	f0 = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if f0 == 0 {
		goto gp
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if pJ != 0 {
		goto gq
	}
gr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
gs:
	pT = 1
gt:
	c5 = pT
S:
	if c5 == 0 {
		goto gm
	}
	vx = *(*int32)(unsafe.Add(a, uint32(c)+244))
	pU = vx
	goto gk
ax:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pS
	*(*int32)(unsafe.Add(a, uint32(d))) = pR
	goto gs
gu:
	f1 = 1
	pN = 0
	pO = bm * 48
	pP = bm<<(uint(f1)%32) | base.B2i32(23 < uint32(f1<<(uint(pN-base.I32_clz(pO-f1))%32)-pO))
	m.StepsLeft = b - 1
	f2 = Fn1061(m, pP*24)
	a = m.M
	b = m.StepsLeft
	if f2 == pN {
		pT = pI
		goto gt
	}
	c4 = pI
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = c4 + f2
	f4 = c4 + ac
	zh = *(*int64)(unsafe.Add(a, uint32(f4)+16))
	*(*int64)(unsafe.Add(a, uint32(f3)+16)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(f4)+8))
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(f4)))
	*(*int64)(unsafe.Add(a, uint32(f3))) = zj
	pQ = c4 + 24
	if uint32(ac+pQ) < uint32(ac+bm*24) {
		c4 = pQ
		goto gv
	}
	pR = f2
	pS = pP
	goto ax
gw:
	m.StepsLeft = b - 1
	pM = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if pM != 0 {
		pR = pM
		pS = 1
		goto ax
	}
	c5 = 0
	goto S
gn:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bm == 0 {
		goto gw
	}
	if uint32(bm) < 44739243 {
		goto gu
	}
	c5 = 0
	goto S
gp:
	c5 = 0
	goto S
gq:
	bn = f0
	bo = ac
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ze = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(bn))) = zg
	pK = 24
	pL = bo + pK
	if uint32(pL) < uint32(ac+pJ*24) {
		bn = bn + pK
		bo = pL
		goto gx
	}
	goto gr
gy:
	gI = bp
	gJ = pZ
	goto B
eo:
	vL = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	vM = *(*int32)(unsafe.Add(a, uint32(vL+16)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+96))
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+288))
	pY = *(*int32)(unsafe.Add(a, uint32(vO)+32))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+24))
	if uint32(pZ) <= uint32(bp) {
		goto gy
	}
	vP = *(*int32)(unsafe.Add(a, uint32(pY)+20))
	zk = int64(*(*uint32)(unsafe.Add(a, uint32(vP+bp<<2))))
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if p0 == vQ {
		goto gz
	}
	qd = p0
gA:
	vS = *(*int32)(unsafe.Add(a, uint32(c)+240))
	dd = vS + qd*24
	*(*int64)(unsafe.Add(a, uint32(dd)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(dd))) = zk<<9 | 200
	*(*int32)(unsafe.Add(a, uint32(dd)+20)) = 0
	vT = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vT + 1
	vU = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	vV = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vV
	goto d
gB:
	vW = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	vX = *(*int32)(unsafe.Add(a, uint32(vW+16)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+16))
	m.StepsLeft = b - 1
	Fn6684(m, vY)
	a = m.M
	b = m.StepsLeft
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	qe = v0
	qf = vZ
	goto ep
gz:
	p1 = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad != c+256 {
		goto gC
	}
	m.StepsLeft = b - 1
	f6 = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto gD
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p2 != 0 {
		goto gE
	}
gF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = f6
gG:
	qc = 1
gH:
	dc = qc
T:
	if dc == 0 {
		goto gB
	}
	vR = *(*int32)(unsafe.Add(a, uint32(c)+244))
	qd = vR
	goto gA
ay:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = qb
	*(*int32)(unsafe.Add(a, uint32(d))) = qa
	goto gG
gI:
	f7 = 1
	p6 = 0
	p7 = bq * 48
	p8 = bq<<(uint(f7)%32) | base.B2i32(23 < uint32(f7<<(uint(p6-base.I32_clz(p7-f7))%32)-p7))
	m.StepsLeft = b - 1
	f8 = Fn1061(m, p8*24)
	a = m.M
	b = m.StepsLeft
	if f8 == p6 {
		qc = p1
		goto gH
	}
	db = p1
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = db + f8
	ga = db + ad
	zo = *(*int64)(unsafe.Add(a, uint32(ga)+16))
	*(*int64)(unsafe.Add(a, uint32(f9)+16)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(ga)+8))
	*(*int64)(unsafe.Add(a, uint32(f9)+8)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(ga)))
	*(*int64)(unsafe.Add(a, uint32(f9))) = zq
	p9 = db + 24
	if uint32(ad+p9) < uint32(ad+bq*24) {
		db = p9
		goto gJ
	}
	qa = f8
	qb = p8
	goto ay
gK:
	m.StepsLeft = b - 1
	p5 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p5 != 0 {
		qa = p5
		qb = 1
		goto ay
	}
	dc = 0
	goto T
gC:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bq == 0 {
		goto gK
	}
	if uint32(bq) < 44739243 {
		goto gI
	}
	dc = 0
	goto T
gD:
	dc = 0
	goto T
gE:
	br = f6
	bs = ad
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zl = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(br))) = zn
	p3 = 24
	p4 = bs + p3
	if uint32(p4) < uint32(ad+p2*24) {
		br = br + p3
		bs = p4
		goto gL
	}
	goto gF
en:
	v4 = *(*int32)(unsafe.Add(a, uint32(qh)+20))
	qj = 2
	gb = *(*int32)(unsafe.Add(a, uint32(v4+bt<<(uint(qj)%32))))
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+15)))
	if v5 != qj {
		goto em
	}
	m.StepsLeft = b - 1
	gc = Fn7165(m, qg, l0, bt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = gc
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1288
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = qk
	if gc != 0 {
		goto gM
	}
	qI = qk
	qJ = j
gN:
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qI
	e = 0
	goto b
gM:
	ql = *(*int32)(unsafe.Add(a, uint32(c)+244))
	dh = *(*int32)(unsafe.Add(a, uint32(gb)+20))
	if dh != 0 {
		goto gO
	}
	qu = gc
	gj = ql
gP:
	we = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if we == gj {
		goto gQ
	}
	qH = gj
gR:
	wg = *(*int32)(unsafe.Add(a, uint32(c)+240))
	dk = wg + qH*24
	*(*int64)(unsafe.Add(a, uint32(dk)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = qu
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(gb)<<9 | 200
	*(*int32)(unsafe.Add(a, uint32(dk)+20)) = 0
	wh = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = wh + 1
	wi = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	wj = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	*(*int32)(unsafe.Add(a, uint32(wi))) = wj
	goto d
gO:
	qm = 4
	bu = dh - 1
	gd = ql
	ge = dh<<2 - qm
	gf = dh<<(uint(qm)%32) - 16
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gd == 0 {
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	v6 = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v6)))
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+15)))
	if v7 != 2 {
		goto el
	}
	qn = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if uint32(qn) <= uint32(bu) {
		goto ek
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(bv)+32))
	if uint32(v8) <= uint32(bu) {
		goto ej
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	gh = *(*int32)(unsafe.Add(a, uint32(v9+ge)))
	qo = gg + gh&511
	wa = *(*int32)(unsafe.Add(a, uint32(c)+240))
	qp = 24
	wb = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	zr = *(*int64)(unsafe.Add(a, uint32(wb+gf)))
	if uint32(gh) <= 4294966783 {
		goto gT
	}
	qq = qo
gU:
	m.StepsLeft = b - 1
	Fn7134(m, gg, wa+gd*qp-qp, zr, qq)
	a = m.M
	b = m.StepsLeft
	qr = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if qr == 0 {
		goto c
	}
	qs = 1
	gi = qr - qs
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = gi
	qt = bu - qs
	if qt != -1 {
		bu = qt
		gd = gi
		ge = ge - 4
		gf = gf - 16
		goto gS
	}
	wd = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	qu = wd
	gj = gi
	goto gP
gT:
	wc = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = wc + int32(uint32(gh)>>9)
	goto gU
gV:
	wk = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	wl = *(*int32)(unsafe.Add(a, uint32(wk+16)))
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+16))
	m.StepsLeft = b - 1
	Fn6684(m, wm)
	a = m.M
	b = m.StepsLeft
	wn = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	wo = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	qI = wo
	qJ = wn
	goto gN
gQ:
	qv = 0
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae != c+256 {
		goto gW
	}
	m.StepsLeft = b - 1
	gk = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if gk == 0 {
		goto gX
	}
	qw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if qw != 0 {
		goto gY
	}
gZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = gk
g0:
	qG = 1
g1:
	dj = qG
U:
	if dj == 0 {
		goto gV
	}
	wf = *(*int32)(unsafe.Add(a, uint32(c)+244))
	qH = wf
	goto gR
az:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = qF
	*(*int32)(unsafe.Add(a, uint32(d))) = qE
	goto g0
g2:
	gl = 1
	qA = 0
	qB = bw * 48
	qC = bw<<(uint(gl)%32) | base.B2i32(23 < uint32(gl<<(uint(qA-base.I32_clz(qB-gl))%32)-qB))
	m.StepsLeft = b - 1
	gm = Fn1061(m, qC*24)
	a = m.M
	b = m.StepsLeft
	if gm == qA {
		qG = qv
		goto g1
	}
	di = qv
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = di + gm
	gp = di + ae
	zv = *(*int64)(unsafe.Add(a, uint32(gp)+16))
	*(*int64)(unsafe.Add(a, uint32(gn)+16)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(gp)+8))
	*(*int64)(unsafe.Add(a, uint32(gn)+8)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(gp)))
	*(*int64)(unsafe.Add(a, uint32(gn))) = zx
	qD = di + 24
	if uint32(ae+qD) < uint32(ae+bw*24) {
		di = qD
		goto g3
	}
	qE = gm
	qF = qC
	goto az
g4:
	m.StepsLeft = b - 1
	qz = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if qz != 0 {
		qE = qz
		qF = 1
		goto az
	}
	dj = 0
	goto U
gW:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bw == 0 {
		goto g4
	}
	if uint32(bw) < 44739243 {
		goto g2
	}
	dj = 0
	goto U
gX:
	dj = 0
	goto U
gY:
	bx = gk
	by = ae
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zs = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = zu
	qx = 24
	qy = by + qx
	if uint32(qy) < uint32(ae+qw*24) {
		bx = bx + qx
		by = qy
		goto g5
	}
	goto gZ
g6:
	wP = m.G0
	dt = wP - 16
	m.G0 = dt
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = qM
	*(*int32)(unsafe.Add(a, uint32(dt))) = gr
	m.StepsLeft = b - 1
	wQ = Fn10873(m, 8584077, dt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = wQ
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	wN = m.G0
	ds = wN - 16
	m.G0 = ds
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = qK
	*(*int32)(unsafe.Add(a, uint32(ds))) = bz
	m.StepsLeft = b - 1
	wO = Fn10873(m, 8584077, ds)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = wO
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	wv = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	ww = *(*int32)(unsafe.Add(a, uint32(wv+16)))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+96))
	gq = *(*int32)(unsafe.Add(a, uint32(wx)+288))
	qK = *(*int32)(unsafe.Add(a, uint32(gq)+40))
	if uint32(qK) <= uint32(bz) {
		goto g7
	}
	wy = *(*int32)(unsafe.Add(a, uint32(gq)+36))
	wz = *(*int32)(unsafe.Add(a, uint32(wy+bz<<2)))
	gr = wz & 16777215
	qL = *(*int32)(unsafe.Add(a, uint32(gq)+32))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+24))
	if uint32(qM) <= uint32(gr) {
		goto g6
	}
	wA = *(*int32)(unsafe.Add(a, uint32(qL)+20))
	zy = int64(*(*uint32)(unsafe.Add(a, uint32(wA+gr<<2))))
	wB = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	qN = *(*int32)(unsafe.Add(a, uint32(c)+244))
	wC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if qN == wC {
		goto g8
	}
	q0 = qN
g9:
	wE = *(*int32)(unsafe.Add(a, uint32(c)+240))
	dr = wE + q0*24
	*(*int64)(unsafe.Add(a, uint32(dr)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = wB
	*(*int64)(unsafe.Add(a, uint32(dr))) = zy<<9 | 200
	*(*int32)(unsafe.Add(a, uint32(dr)+20)) = 0
	wF = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = wF + 1
	wG = *(*int32)(unsafe.Add(a, uint32(c)+1288))
	wH = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	*(*int32)(unsafe.Add(a, uint32(wG))) = wH
	goto d
ha:
	wI = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	wJ = *(*int32)(unsafe.Add(a, uint32(wI+16)))
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+16))
	m.StepsLeft = b - 1
	Fn6684(m, wK)
	a = m.M
	b = m.StepsLeft
	goto a7
g8:
	qO = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af != c+256 {
		goto hb
	}
	m.StepsLeft = b - 1
	gs = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		goto hc
	}
	qP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if qP != 0 {
		goto hd
	}
he:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
hf:
	qZ = 1
hg:
	dq = qZ
V:
	if dq == 0 {
		goto ha
	}
	wD = *(*int32)(unsafe.Add(a, uint32(c)+244))
	q0 = wD
	goto g9
aA:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = qY
	*(*int32)(unsafe.Add(a, uint32(d))) = qX
	goto hf
hh:
	gt = 1
	qT = 0
	qU = bA * 48
	qV = bA<<(uint(gt)%32) | base.B2i32(23 < uint32(gt<<(uint(qT-base.I32_clz(qU-gt))%32)-qU))
	m.StepsLeft = b - 1
	gu = Fn1061(m, qV*24)
	a = m.M
	b = m.StepsLeft
	if gu == qT {
		qZ = qO
		goto hg
	}
	dp = qO
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = dp + gu
	gw = dp + af
	zC = *(*int64)(unsafe.Add(a, uint32(gw)+16))
	*(*int64)(unsafe.Add(a, uint32(gv)+16)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(gw)+8))
	*(*int64)(unsafe.Add(a, uint32(gv)+8)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(gw)))
	*(*int64)(unsafe.Add(a, uint32(gv))) = zE
	qW = dp + 24
	if uint32(af+qW) < uint32(af+bA*24) {
		dp = qW
		goto hi
	}
	qX = gu
	qY = qV
	goto aA
hj:
	m.StepsLeft = b - 1
	qS = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if qS != 0 {
		qX = qS
		qY = 1
		goto aA
	}
	dq = 0
	goto V
hb:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bA == 0 {
		goto hj
	}
	if uint32(bA) < 44739243 {
		goto hh
	}
	dq = 0
	goto V
hc:
	dq = 0
	goto V
hd:
	bB = gs
	bC = af
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zz = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	*(*int64)(unsafe.Add(a, uint32(bB)+16)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = zB
	qQ = 24
	qR = bC + qQ
	if uint32(qR) < uint32(af+qP*24) {
		bB = bB + qQ
		bC = qR
		goto hk
	}
	goto he
aB:
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if q8 == w1 {
		goto hl
	}
	rl = q8
hm:
	w3 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	gG = w3 + rl*24
	zM = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(gG)+16)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(gG)+8)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(gG))) = zO
	w4 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = w4 + 1
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+1296))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w6
	goto d
hn:
	m.StepsLeft = b - 1
	Fn10874(m, bD, q2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	wU = *(*int32)(unsafe.Add(a, uint32(gx)+96))
	q1 = *(*int32)(unsafe.Add(a, uint32(wU)+288))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+144))
	if uint32(q2) <= uint32(bD) {
		goto hn
	}
	wV = *(*int32)(unsafe.Add(a, uint32(q1)+140))
	J = wV + bD*72
	q3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if q3 == 1 {
		goto ho
	}
	wW = *(*int32)(unsafe.Add(a, uint32(J)+56))
	gy = gx + wW + 176
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+60)))
	if wX != 1 {
		gz = gy
		goto aC
	}
	if q3 != 0 {
		goto hp
	}
hq:
	wZ = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = wZ
aC:
	gM = *(*int64)(unsafe.Add(a, uint32(J)+48))
	rF = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = rF
	*(*int64)(unsafe.Add(a, uint32(E))) = gM
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = rF
	q5 = 0
	if 238 <= uint64(gM&510) {
		goto hr
	}
	q6 = q5
hs:
	q7 = q6 & 255
	if uint32(q7) <= 16 {
		goto ht
	}
	gA = q5
hu:
	if gA != 0 {
		goto hv
	}
hw:
	goto aB
ho:
	bI = *(*int64)(unsafe.Add(a, uint32(J)+32))
	gL = *(*int64)(unsafe.Add(a, uint32(J)+24))
	if uint64(gL&510) < 238 {
		goto hx
	}
	q4 = int32(uint32(base.I32_wrap_i64(gL)) >> 1)
hy:
	switch q4&255 - 111 {
	case 0:
		goto hz
	default:
	case 12:
		goto hA
	case 13, 15:
		bJ = bI
		bK = ap
		goto q
	case 14:
		goto hB
	case 16:
		goto hC
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(E))) = gL
	goto aB
hC:
	bJ = bI & 4294967295
	bK = ap
	goto q
hz:
	bJ = bI & 4294967295
	bK = ap
	goto q
hA:
	zF = *(*int64)(unsafe.Add(a, uint32(J)+40))
	bJ = bI
	bK = zF
	goto q
hB:
	bJ = bI & 4294967295
	bK = ap
	goto q
hx:
	q4 = 111
	goto hy
hp:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+61)))
	if wY&1 == 0 {
		gz = gy
		goto aC
	}
	goto hq
hr:
	q6 = base.I32_wrap_i64(int64(uint64(gM)>>1)) - 111
	goto hs
ht:
	w0 = *(*int32)(unsafe.Add(a, uint32(q7<<2)+uint32(_consts[20])))
	gA = w0
	goto hu
hv:
	base.MemoryCopy(m, c+1312, gz, gA)
	goto hw
hl:
	q9 = 0
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag != c+256 {
		goto hD
	}
	m.StepsLeft = b - 1
	gB = Fn1061(m, 2040)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		goto hE
	}
	ra = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ra != 0 {
		goto hF
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 85
	*(*int32)(unsafe.Add(a, uint32(d))) = gB
hH:
	rk = 1
hI:
	dy = rk
W:
	if dy == 0 {
		goto a4
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	rl = w2
	goto hm
aD:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = rj
	*(*int32)(unsafe.Add(a, uint32(d))) = ri
	goto hH
hJ:
	gC = 1
	re = 0
	rf = bE * 48
	rg = bE<<(uint(gC)%32) | base.B2i32(23 < uint32(gC<<(uint(re-base.I32_clz(rf-gC))%32)-rf))
	m.StepsLeft = b - 1
	gD = Fn1061(m, rg*24)
	a = m.M
	b = m.StepsLeft
	if gD == re {
		rk = q9
		goto hI
	}
	dx = q9
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = dx + gD
	gF = dx + ag
	zJ = *(*int64)(unsafe.Add(a, uint32(gF)+16))
	*(*int64)(unsafe.Add(a, uint32(gE)+16)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(gF)+8))
	*(*int64)(unsafe.Add(a, uint32(gE)+8)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(gF)))
	*(*int64)(unsafe.Add(a, uint32(gE))) = zL
	rh = dx + 24
	if uint32(ag+rh) < uint32(ag+bE*24) {
		dx = rh
		goto hK
	}
	ri = gD
	rj = rg
	goto aD
hL:
	m.StepsLeft = b - 1
	rd = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if rd != 0 {
		ri = rd
		rj = 1
		goto aD
	}
	dy = 0
	goto W
hD:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bE == 0 {
		goto hL
	}
	if uint32(bE) < 44739243 {
		goto hJ
	}
	dy = 0
	goto W
hE:
	dy = 0
	goto W
hF:
	bF = gB
	bG = ag
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zG = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = zI
	rb = 24
	rc = bG + rb
	if uint32(rc) < uint32(ag+ra*24) {
		bF = bF + rb
		bG = rc
		goto hM
	}
	goto hG
a0:
	m.StepsLeft = b - 1
	Fn1062(m, ro)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, rq)
	a = m.M
	b = m.StepsLeft
	goto a3
}
func Fn10875(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, vf, c, b8, d1, jy, jz, jA, jB, vg, jC, jD, n, jE, d, vh int32
	var d2, w, F, aR, d3, d4, b9, jF, jG, d5, d6, jH, jI, jJ, jK, jL int32
	var ca, d7, jM, aS, jN, jO, jP, jQ, jR, jS, d8, d9, jT, jU, jV, jW int32
	var ea, jX, vi, f, V, jY, vj, aT, jZ, cb, eb, vk, j0, ec, ed, cc int32
	var j1, ee, ef, j2, cd, j3, eg, an, aU, j4, j5, j6, eh, j7, j8, j9 int32
	var ka, aV, aW, ei, ao, ce, aX, kb, o, W, ej, kc, cf, cg, kd, ch int32
	var vl, ke, vm, kf, vn, ek, vo, kg, kh, ki, ci, kj, vp, kk, el, kl int32
	var cj, em, ap, ck, cl, km, kn, ko, cm, kp, kq, kr, ks, kt, en, cn int32
	var co, ku, kv, eo, ep, kw, kx, ky, kz, vq, kA, eq, aY, vr, kB, er int32
	var kC, kD, x, cp, es, et, aZ, kE, kF, kG, eu, kH, kI, kJ, aq, kK int32
	var a0, kL, kM, kN, vs, cq, kO, cr, ev, kP, cs, a1, kQ, kR, kS, kT int32
	var kU, kV, ew, ex, kW, kX, kY, kZ, ey, k0, s, k1, ct, a2, k2, k3 int32
	var k4, k5, k6, k7, ez, k8, eA, eB, k9, la, lb, eC, lc, ld, le, cu int32
	var G, lf, cv, a3, lg, lh, li, lj, lk, ll, eD, lm, eE, eF, ln, lo int32
	var lp, eG, lq, lr, vt, cw, ls, cx, lt, lu, eH, lv, lw, g, X, lx int32
	var vu, a4, ly, cy, eI, vv, lz, eJ, eK, cz, lA, eL, eM, lB, cA, lC int32
	var eN, ar, a5, lD, lE, lF, eO, lG, lH, lI, lJ, a6, a7, eP, as, cB int32
	var a8, lK, p, Y, eQ, lL, cC, cD, lM, cE, vw, lN, vx, lO, vy, eR int32
	var vz, lP, lQ, lR, cF, lS, vA, lT, eS, lU, cG, eT, at, cH, cI, lV int32
	var lW, lX, cJ, lY, lZ, l6, l7, l8, eU, cK, cL, l9, ma, eV, eW, mb int32
	var mc, md, me, vB, mf, eX, a9, vC, mg, eY, mh, mi, y, cM, eZ, e0 int32
	var ba, mj, mk, ml, e1, mm, mn, mo, au, mp, bb, mq, mr, ms, vD, cN int32
	var mt, cO, e2, mu, cP, bc, mv, mw, mx, my, mz, mA, e3, e4, mB, mC int32
	var mD, mE, e5, mF, t, mG, mH, vE, vF, mI, cQ, e6, mJ, mK, bd, mL int32
	var mM, mN, mO, mP, mQ, e7, e8, mR, mS, mT, mU, e9, mV, H, cR, mW int32
	var cS, be, mX, mY, mZ, m0, m1, m2, fa, m3, fb, fc, m4, m5, m6, fd int32
	var m7, m8, m9, h, I, Z, na, vG, bf, nb, cT, fe, vH, nc, ff, fg int32
	var cU, nd, fh, fi, ne, cV, nf, fj, av, bg, ng, nh, ni, fk, nj, nk int32
	var nl, nm, bh, bi, fl, aw, cW, bj, nn, q, aa, fm, no, cX, cY, np int32
	var cZ, vI, nq, vJ, nr, vK, fn, vL, ns, nt, nu, c0, nv, vM, nw, fo int32
	var nx, c1, fp, ax, c2, c3, ny, nz, nA, c4, nB, nC, nD, nE, nF, fq int32
	var c5, c6, nG, nH, fr, fs, nI, nJ, nK, nL, vN, nM, ft, bk, vO, nN int32
	var fu, nO, nP, z, c7, fv, fw, bl, nQ, nR, nS, fx, nT, nU, nV, ay int32
	var nW, bm, nX, nY, nZ, vP, c8, n0, c9, fy, n1, da, bn, n2, n3, n4 int32
	var n5, n6, n7, fz, fA, n8, n9, oa, ob, fB, oc, db, k, od, dc, fC int32
	var vQ, oe, of, bo, og, oh, oi, fD, az, oj, ok, bp, ol, om, on, fE int32
	var dd, oo, op, oq, or, vR, os, fF, vS, fG, vT, ot, ou, ov, ow, vU int32
	var fH, A, vV, vW, vX, ox, de, oy, df, bq, oz, oA, oB, oC, oD, oE int32
	var fI, oF, fJ, fK, oG, oH, oI, fL, oJ, oK, vY, oL, fM, vZ, dg, J int32
	var oM, dh, br, oN, oO, oP, oQ, oR, oS, fN, oT, fO, fP, oU, oV, oW int32
	var fQ, oX, oY, v0, K, l, ab, oZ, di, o0, dj, bs, o1, o2, o3, o4 int32
	var o5, o6, fR, o7, fS, fT, o8, o9, pa, fU, pb, pc, v1, L, pd, dk int32
	var bt, pe, pf, pg, ph, pi, pj, fV, pk, fW, fX, pl, pm, pn, fY, po int32
	var pp, v2, pq, dl, bu, pr, ps, pt, pu, pv, pw, fZ, px, f0, f1, py int32
	var pz, pA, f2, pB, pC, pD, f3, B, e, i, f4, f5, v3, v4, dm, f6 int32
	var bv, f7, pE, f8, pF, f9, bw, aA, bx, pG, ga, pH, dn, pI, ac, v5 int32
	var pJ, pK, gb, do, pL, N, gc, gd, ge, pM, v6, gf, v7, gg, v8, pN int32
	var gh, gi, pO, gj, pP, pQ, gk, aB, pR, pS, O, pT, pU, by, pV, pW int32
	var pX, gl, pY, pZ, v9, dp, p0, p1, p2, dq, gm, wa, wb, p3, bz, p4 int32
	var p5, p6, gn, bA, p7, p8, p9, gp, qa, qb, qc, bB, bC, qd, qe, qf int32
	var gq, qg, qh, qi, qj, qk, ql, dr, qm, bD, ad, aC, aD, qn, qo, qp int32
	var qq, ds, gr, wc, wd, qr, P, bE, gs, qs, gt, qt, qu, bF, we, qv int32
	var wf, dt, C, aE, ae, u, v, qw, qx, gu, af, gv, qy, wg, gw, wh int32
	var du, qz, qA, qB, gx, ag, gy, qC, wi, gz, wj, dv, qD, gA, gB, wk int32
	var wl, dw, gC, bG, gD, qE, gE, qF, gF, bH, aF, bI, qG, gG, qH, dx int32
	var qI, ah, wm, qJ, qK, gH, dy, qL, Q, gI, gJ, gK, qM, wn, gL, wo int32
	var gM, wp, qN, gN, gO, qO, gP, qP, qQ, gQ, bJ, bK, qR, qS, qT, gR int32
	var wq, qU, qV, wr, ws, gS, gT, wt, wu, dz, gU, bL, gV, qW, gW, qX int32
	var gX, bM, aG, bN, qY, gY, qZ, dA, q0, ai, wv, q1, q2, gZ, dB, q3 int32
	var R, g0, g1, g2, q4, ww, g3, wx, g4, wy, q5, g5, g6, q6, g7, q7 int32
	var q8, g8, bO, q9, ra, wz, rb, bP, rc, rd, re, g9, rf, rg, wA, aH int32
	var ha, bQ, rh, ri, rj, hb, rk, rl, wB, wC, wD, D, bR, aI, rm, hc int32
	var rn, hd, wE, wF, aJ, he, bS, ro, rp, rq, hf, rr, rs, wG, rt, wH int32
	var wI, ru, hg, rv, rw, dC, wJ, rx, wK, ry, rz, wL, wM, wN, wO, wP int32
	var wQ, rA, rB, aj, aK, hh, rC, bT, rD, rE, rF, hi, bU, E, bV, rG int32
	var hj, rH, hk, wR, wS, aL, hl, bW, rI, rJ, rK, hm, rL, rM, wT, rN int32
	var wU, wV, rO, hn, rP, rQ, dD, wW, rR, wX, rS, rT, wY, wZ, w0, w1 int32
	var w2, w3, rU, rV, w4, dE, ho, w5, w6, dF, hp, bX, hq, rW, hr, rX int32
	var hs, bY, aM, bZ, rY, ht, rZ, dG, r0, ak, w7, r1, r2, hu, dH, r3 int32
	var S, hv, hw, hx, r4, w8, hy, w9, hz, xa, r5, hA, hB, r6, hC, r7 int32
	var r8, hD, b0, xb, r9, xc, sa, hE, hF, xd, xe, dI, hG, b1, hH, sb int32
	var hI, sc, hJ, b2, aN, b3, sd, hK, se, dJ, sf, al, xf, sg, sh, hL int32
	var dK, si, T, hM, hN, hO, sj, xg, hP, xh, hQ, xi, sk, hR, hS, sl int32
	var hT, sm, sn, hU, b4, dL, hV, xj, xk, dM, hW, b5, hX, so, hY, sp int32
	var hZ, b6, aO, b7, sq, h0, sr, dN, ss, am, xl, st, su, h1, dO, sv int32
	var U, h2, h3, h4, sw, xm, h5, xn, h6, xo, sx, h7, h8, sy, h9, sz int32
	var sA, ia, aP, xp, ib, ic, xq, xr, xs, xt, xu int32
	var aQ, id, sB, sC, j, dP, sD, dQ, ie, sE, sF, ig, sG, dR, sH, xv int64
	var sI, sJ, xw, sK, ih, ii, sL, xx, ij, sM, sN, ik, sO, xy, xz, xA int64
	var xB, il, sP, xC, xD, im, sQ, sR, in, sS, xE, xF, sT, io, sU, xG int64
	var sV, sW, xH, sX, ip, iq, sY, xI, ir, sZ, s0, dS, s1, dT, is, s2 int64
	var s3, it, s4, dU, s5, xJ, s6, s7, xK, s8, iu, iv, s9, xL, iw, ta int64
	var tb, ix, tc, xM, xN, xO, xP, iy, td, xQ, xR, iz, te, tf, iA, tg int64
	var xS, xT, th, iB, ti, xU, tj, tk, xV, tl, iC, iD, tm, xW, iE, tn int64
	var to, tp, dV, iF, tq, tr, iG, ts, dW, tt, xX, tu, tv, xY, tw, iH int64
	var iI, tx, xZ, iJ, ty, tz, iK, tA, x0, x1, x2, x3, iL, tB, x4, x5 int64
	var iM, tC, tD, iN, tE, x6, x7, tF, iO, tG, x8, tH, tI, x9, tJ, iP int64
	var iQ, tK, ya, iR, tL, tM, iS, iT, iU, tN, tO, tP, tQ, dX, tR, tS int64
	var iV, iW, iX, iY, tT, tU, tV, tW, dY, tX, tY, iZ, i0, tZ, t0, t1 int64
	var i1, dZ, i2, t2, t3, t4, i3, d0, t5, t6, t7, yb, t8, t9, yc, ua int64
	var i4, i5, ub, yd, i6, uc, ud, ue, ye, uf, ug, yf, uh, i7, i8, ui int64
	var yg, uj, uk, yh, ul, i9, ja, um, yi, jb, un, uo, up, yj, uq, ur int64
	var yk, us, jc, jd, ut, yl, je, uu, uv, uw, ym, jf, ux, uy, uz, yn int64
	var uA, uB, yo, uC, jg, jh, uD, yp, ji, uE, uF, uG, yq, uH, uI, yr int64
	var uJ, jj, jk, uK, ys, jl, uL, uM, uN, yt, uO, uP, yu, uQ, jm, jn int64
	var uR, yv, jo, uS, uT, uU, yw, uV, uW, yx, uX, jp, jq, uY, yy, jr int64
	var uZ, u0, u1, yz, u2, u3, yA, u4, js, jt, u5, yB, u6, u7, yC, u8 int64
	var ju, jv, u9, yD, jw, va, vb, vc, yE, jx, vd, ve int64
	_ = vg
	r = 0
	vf = m.G0
	c = vf - 2064
	m.G0 = c
	if l1 == 1 {
		goto aW
	}
	aQ = base.I64_reinterpret_f64(l0)
	id = aQ & 4503599627370495
	vg = base.B2i32(aQ&9218868437227405312 == 0)
	if aQ&9218868437227405312 == 0 {
		goto aX
	}
	sB = id | 4503599627370496
aY:
	sC = 0
	if aQ&9218868437227405312 == 0 {
		goto aZ
	}
	jC = base.I32_wrap_i64(int64(uint64(aQ)>>52))&2047 - 1075
a0:
	jD = base.B2i32(id == sC) & base.B2i32(aQ&9214364837600034816 != sC)
	j = sB
	n = jC
a1:
	if j&4503599627370496 == 0 {
		goto a2
	}
	jE = n
a3:
	d = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_add(base.F64_mul(base.F64_convert_i32_s(jE+52), float64(0.30102999566398114)), float64(-1e-10))))
	if base.B2i32(l1 != 2)|base.B2i32(d^-1 <= l2) == 0 {
		goto a4
	}
	w = c + 520
	F = c + 4
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = aR
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR <= n {
		goto a5
	}
	if 0 <= d {
		goto a6
	}
	h = c + 1548
	I = 0
	Z = I - d
	if Z == I {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if Z <= 1185 {
		goto a8
	}
h:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = c + 2064
	m.StepsLeft = b
	return
aW:
	b8 = base.I32_reinterpret_f32(base.F32_demote_f64(l0))
	d1 = b8 & 8388607
	jy = b8 & 2139095040
	if jy != 0 {
		goto a9
	}
	jz = d1
ba:
	jA = 0
	if jy != 0 {
		goto bb
	}
	jB = -149
bc:
	jD = base.B2i32(d1 == jA) & base.B2i32(b8&2130706432 != jA)
	j = base.I64_extend_i32_u(jz)
	n = jB
	goto a1
a9:
	jz = d1 | 8388608
	goto ba
bb:
	jB = int32(uint32(b8)>>23)&255 - 150
	goto bc
aX:
	sB = id
	goto aY
aZ:
	jC = -1074
	goto a0
a2:
	jE = n - base.I32_wrap_i64(base.I64_clz(j&4503599627370495)) + 11
	goto a3
a4:
	vh = *(*int32)(unsafe.Add(a, uint32(l3)))
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(vh))) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(l4))) = d2
	*(*int32)(unsafe.Add(a, uint32(l5))) = d2 - l2
	goto P
d:
	f4 = c + 1548
	f5 = c + 1032
	v3 = int32(*(*uint16)(unsafe.Add(a, uint32(f4)+2)))
	v4 = int32(*(*uint16)(unsafe.Add(a, uint32(f4))))
	f6 = f4
	f7 = c
	f8 = v3
	f9 = v4
	dm = f6
	bv = f7
	pE = f8
	pF = f9
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = base.I32_extend16_s(pE)
	aA = int32(*(*int16)(unsafe.Add(a, uint32(bv)+2)))
	bx = base.I32_extend16_s(pF) + bw
	pG = int32(*(*int16)(unsafe.Add(a, uint32(bv))))
	ga = pG + aA
	if bx < ga {
		f6 = bv
		f7 = dm
		f8 = aA
		f9 = pG
		dm = f6
		bv = f7
		pE = f8
		pF = f9
		goto bd
	}
	pH = 1
	dn = int32(*(*int16)(unsafe.Add(a, uint32(f5)+2)))
	pI = int32(*(*int16)(unsafe.Add(a, uint32(f5))))
	ac = dn + pI
	if bx+pH < ac {
		goto be
	}
	if ac < bx {
		gk = pH
		goto Q
	}
	if ga <= bw {
		goto bf
	}
bg:
	v5 = int32(*(*uint16)(unsafe.Add(a, uint32(dm)+2)))
	if aA < bw {
		goto bh
	}
	pJ = v5
bi:
	pK = base.I32_extend16_s(pJ)
	if dn < pK {
		goto bj
	}
	gb = pK
bk:
	if ac <= gb {
		goto bl
	}
	do = 2
	pL = ac << (uint(do) % 32)
	N = ac
	gc = dm + pL - bw<<(uint(do)%32)
	gd = f5 + pI<<(uint(do)%32)
	ge = bv + pL - aA<<(uint(do)%32)
	pM = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N <= bw {
		gf = 0
		goto R
	}
	if bx < N {
		gf = 0
		goto R
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(gc)))
	gf = v6
R:
	if N <= aA {
		gg = 0
		goto S
	}
	if ga < N {
		gg = 0
		goto S
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = v7
S:
	if base.B2i32(N <= dn)|base.B2i32(ac < N) != 0 {
		goto bn
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(gd)))
	pN = v8
bo:
	gh = pN + pM
	gi = gf + gg
	if uint32(gh) < uint32(gi) {
		goto bp
	}
	pO = gh - gi
	if 1 < uint32(pO) {
		goto bq
	}
	gj = 4
	pP = N - 1
	if gb < pP {
		N = pP
		gc = gc - gj
		gd = gd - gj
		ge = ge - gj
		pM = pO << 28
		goto bm
	}
	if gh != gi {
		goto br
	}
	pQ = 0
bs:
	gk = pQ
Q:
	aB = gk
i:
	t6 = j & 1
	pR = base.I32_wrap_i64(t6)
	if pR == 0 {
		goto bt
	}
	if aB <= 0 {
		goto T
	}
bu:
	pS = d + 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = pS
	ad = e
	aC = i
	aD = pS
j:
	switch l1 {
	case 0, 1:
		goto bv
	case 2:
		goto bw
	case 3:
		goto bx
	default:
		goto a
	}
U:
	f3 = 0
	B = f3
	e = f3
	i = f3
	goto d
e:
	if base.B2i32(jD == 0)|base.B2i32(1 < uint32(l1)) != 0 {
		goto D
	}
	oZ = K & 65535
	if oZ == 0 {
		goto E
	}
	di = base.I32_extend16_s(K)
	if 128 <= di {
		goto a
	}
	if di <= 0 {
		goto E
	}
	o0 = c + 1036
	dj = 0
	if oZ != 1 {
		goto by
	}
	o8 = dj
	o9 = dj
bz:
	pa = o0 + o9<<2
	fU = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = (fU<<1 + o8) & 268435455
	pb = int32(uint32(fU) >> 27)
	pc = fU
bA:
	if uint32(pc) < 134217728 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o0+di<<2))) = pb
	v1 = K + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(v1)
E:
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+1548)))
	if L == 0 {
		goto F
	}
	if 128 <= L {
		goto a
	}
	if L <= 0 {
		goto F
	}
	pd = c + 1552
	dk = 0
	if L != 1 {
		goto bB
	}
	pl = dk
	pm = dk
bC:
	pn = pd + pm<<2
	fY = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = (fY<<1 + pl) & 268435455
	po = int32(uint32(fY) >> 27)
	pp = fY
bD:
	if uint32(pp) < 134217728 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(pd+L<<2))) = po
	v2 = L + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(v2)
F:
	if l == 0 {
		goto bE
	}
	if 128 <= l {
		goto a
	}
	if l <= 0 {
		goto D
	}
	dl = 0
	if l != 1 {
		goto bF
	}
	py = dl
	pz = dl
bG:
	pA = F + pz<<2
	f2 = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = (f2<<1 + py) & 268435455
	pB = int32(uint32(f2) >> 27)
	pC = f2
bH:
	if uint32(pC) < 134217728 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = pB
	pD = l + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(pD)
	B = ab
	e = l
	i = pD
	goto d
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = 0
	if j == 0 {
		goto V
	}
	d3 = c + 1552
	d4 = d3
	b9 = r
	jF = r
	dP = j
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = base.I32_wrap_i64(dP) & 268435455
	jG = 1
	d5 = jF + jG
	d6 = b9 + jG
	if 268435455 < uint64(dP) {
		d4 = d4 + 4
		b9 = d6
		jF = d5
		dP = int64(uint64(dP) >> 28)
		goto bI
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(d6)
	jH = 65535
	jI = base.I32_div_u_s(n&jH, int32(28))
	*(*uint16)(unsafe.Add(a, uint32(c)+1550)) = uint16(jI)
	if 127 <= uint32(b9&jH) {
		goto a
	}
	jJ = 65535
	jK = d6 & jJ
	jL = 28
	ca = (n - jI*jL) & jJ
	d7 = jL - ca
	jM = 0
	if d5 != 1 {
		goto bJ
	}
	jT = jM
	jU = r
bK:
	jV = d3 + jU<<2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = int32(int64(jW<<(uint(ca)%32))+int64(jT)) & 268435455
	ea = int32(uint32(jW) >> (uint(d7) % 32))
bL:
	if ea == 0 {
		goto V
	}
	jX = 2
	*(*int32)(unsafe.Add(a, uint32(d3+jK<<(uint(jX)%32)))) = ea
	vi = b9 + jX
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(vi)
V:
	f = c + 1032
	V = 0
	if d == V {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if d <= 1185 {
		goto bN
	}
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	aS = c + 1556
	jN = jM
	jO = r
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = aS - 4
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = 268435455
	*(*int32)(unsafe.Add(a, uint32(jP))) = int32(int64(jN)+int64(jQ<<(uint(ca)%32))) & jR
	jS = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = int32(int64(jS<<(uint(ca)%32))+int64(int32(uint32(jQ)>>(uint(d7)%32)))) & jR
	d8 = int32(uint32(jS) >> (uint(d7) % 32))
	d9 = jO + 2
	if d5&-2 != d9 {
		aS = aS + 8
		jN = d8
		jO = d9
		goto bO
	}
	if jK&1 == 0 {
		ea = d8
		goto bL
	}
	jT = d8
	jU = d9
	goto bK
bP:
	if 1 < uint32(l1) {
		goto U
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+1032)))
	if s == 0 {
		goto bQ
	}
	if 128 <= s {
		goto a
	}
	if s <= 0 {
		cu = s
		goto G
	}
	k1 = c + 1036
	ct = 0
	if s != 1 {
		goto bR
	}
	k9 = ct
	la = ct
bS:
	lb = k1 + la<<2
	eC = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = (eC<<1 + k9) & 268435455
	lc = int32(uint32(eC) >> 27)
	ld = eC
bT:
	if uint32(ld) < 134217728 {
		cu = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k1+s<<2))) = lc
	le = s + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(le)
	cu = le
G:
	G = int32(*(*int16)(unsafe.Add(a, uint32(c)+1548)))
	if G == 0 {
		goto H
	}
	if 128 <= G {
		goto a
	}
	if G <= 0 {
		goto H
	}
	lf = c + 1552
	cv = 0
	if G != 1 {
		goto bU
	}
	ln = cv
	lo = cv
bV:
	lp = lf + lo<<2
	eG = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = (eG<<1 + ln) & 268435455
	lq = int32(uint32(eG) >> 27)
	lr = eG
bW:
	if uint32(lr) < 134217728 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(lf+G<<2))) = lq
	vt = G + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(vt)
H:
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cw)
	*(*uint16)(unsafe.Add(a, uint32(c)+516)) = uint16(cw)
	ls = 28
	cx = base.I32_div_u_s(n&65535, ls)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cx)
	*(*uint16)(unsafe.Add(a, uint32(c)+518)) = uint16(cx)
	lt = cw << (uint(n-cx*ls) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lt
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = lt
	K = cu
	l = cw
	ab = cx
	goto e
l:
	goto bP
W:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(k0)
	goto l
bM:
	jY = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jY
	vj = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(vj)
	k0 = jY
	goto W
m:
	if aV != 0 {
		goto bX
	}
	a0 = aW
	kL = V
bY:
	kM = a0 & 65535
	if kM == 0 {
		goto l
	}
	kN = base.I32_div_s(d, int32(28))
	vs = kL + kN
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(vs)
	cq = base.I32_extend16_s(a0)
	if 128 <= cq {
		goto k
	}
	if cq <= 0 {
		goto l
	}
	kO = 28
	cr = d - kN*kO
	ev = kO - cr
	kP = c + 1036
	cs = 0
	if kM != 1 {
		goto bZ
	}
	kW = cs
	kX = cs
b0:
	kY = kP + kX<<2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = int32(int64(kZ<<(uint(cr)%32))+int64(kW)) & 268435455
	ey = int32(uint32(kZ) >> (uint(ev) % 32))
b1:
	if ey == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(kP+cq<<2))) = ey
	k0 = a0 + 1
	goto W
X:
	ee = c + 1036
	ef = ee
	j2 = 0
	cd = V
	dR = sG
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = base.I32_wrap_i64(dR) & 268435455
	j3 = 1
	eg = j2 + j3
	an = cd + j3
	if base.B2i32(uint64(dR) < 268435456) == 0 {
		ef = ef + 4
		j2 = eg
		cd = an
		dR = int64(uint64(dR) >> 28)
		goto b2
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(an)
	if j1&1 == 0 {
		aV = cc
		aW = an
		goto m
	}
	if eg == 1 {
		goto b3
	}
	aU = c + 1040
	j4 = 0
	sH = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = aU - 4
	xv = int64(*(*uint32)(unsafe.Add(a, uint32(j5))))
	sI = 5
	sJ = xv*sI + sH
	j6 = 268435455
	*(*int32)(unsafe.Add(a, uint32(j5))) = base.I32_wrap_i64(sJ) & j6
	xw = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	sK = 28
	ih = xw*sI + int64(uint64(sJ)>>(uint(sK)%64))
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.I32_wrap_i64(ih) & j6
	ii = int64(uint64(ih) >> (uint(sK) % 64))
	eh = j4 + 2
	if eg&-2 != eh {
		aU = aU + 8
		j4 = eh
		sH = ii
		goto b4
	}
	if an&1 == 0 {
		sM = ii
		sN = ih
		goto b5
	}
	j7 = eh
	sL = ii
b6:
	j8 = ee + j7<<2
	xx = int64(*(*uint32)(unsafe.Add(a, uint32(j8))))
	ij = xx*5 + sL
	*(*int32)(unsafe.Add(a, uint32(j8))) = base.I32_wrap_i64(ij) & 268435455
	sM = int64(uint64(ij) >> 28)
	sN = ij
b5:
	if uint64(sN) < 268435456 {
		aV = cc
		aW = an
		goto m
	}
	if 127 <= uint32(cd&65535) {
		goto k
	}
	j9 = 2
	ka = cd + j9
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ka)
	*(*uint32)(unsafe.Add(a, uint32(ee+an&65535<<(uint(j9)%32)))) = uint32(sM)
	aV = cc
	aW = ka
	goto m
bN:
	aT = 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT <= d {
		aT = aT << 1
		goto b7
	}
	jZ = aT >> 2
	sD = 5
	if uint32(aT) < 4 {
		goto b8
	}
	cb = jZ
	eb = V
	dQ = sD
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = dQ * dQ
	vk = base.B2i32(2305843009213693951 < uint64(ie))
	j0 = d & cb
	if j0 != 0 {
		goto ca
	}
	ec = eb
cb:
	if 2305843009213693951 < uint64(ie) {
		goto cc
	}
	sE = 5
cd:
	if j0 != 0 {
		goto ce
	}
	sF = 1
cf:
	ig = sF * ie
	ed = cb >> 1
	if uint32(cb) < 2 {
		goto cg
	}
	if uint64(ig) < 4294967296 {
		cb = ed
		eb = ec
		dQ = ig
		goto b9
	}
cg:
	if base.B2i32(dQ == 0) == 0 {
		cc = ed
		j1 = ec
		sG = ig
		goto X
	}
	aV = ed
	aW = V
	goto m
b8:
	cc = jZ
	j1 = V
	sG = sD
	goto X
ca:
	ec = vk | eb
	goto cb
cc:
	sE = 1
	goto cd
ce:
	sF = sE
	goto cf
b3:
	j7 = 0
	sL = 0
	goto b6
bX:
	ei = c + 1040
	ao = c + 1036
	ce = aV
	aX = aW
	kb = V
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = base.I32_extend16_s(aX)
	if o <= 64 {
		goto ci
	}
	goto k
cj:
	a0 = aq
	kL = cp
	goto bY
Y:
	if o < W {
		goto ck
	}
	kA = kb
cl:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(W)
	eq = kA << 1
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(eq)
	if 0 < base.I32_extend16_s(W) {
		goto cm
	}
	if W&65535 != 0 {
		x = W
		cp = eq
		goto Z
	}
	kC = 0
cn:
	kD = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(kD)
	x = kC
	cp = kD
Z:
	if d&ce == 0 {
		goto co
	}
	es = x & 65535
	if es == 0 {
		goto cp
	}
	et = base.I32_extend16_s(x)
	if et <= 0 {
		goto cq
	}
	if es == 1 {
		goto cr
	}
	aZ = ei
	kE = 0
	sU = 0
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = aZ - 4
	xG = int64(*(*uint32)(unsafe.Add(a, uint32(kF))))
	sV = 5
	sW = xG*sV + sU
	kG = 268435455
	*(*int32)(unsafe.Add(a, uint32(kF))) = base.I32_wrap_i64(sW) & kG
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(aZ))))
	sX = 28
	ip = xH*sV + int64(uint64(sW)>>(uint(sX)%64))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.I32_wrap_i64(ip) & kG
	iq = int64(uint64(ip) >> (uint(sX) % 64))
	eu = kE + 2
	if et&32766 != eu {
		aZ = aZ + 8
		kE = eu
		sU = iq
		goto cs
	}
	if x&1 == 0 {
		sZ = iq
		s0 = ip
		goto ct
	}
	kH = eu
	sY = iq
cu:
	kI = ao + kH<<2
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(kI))))
	ir = xI*5 + sY
	*(*int32)(unsafe.Add(a, uint32(kI))) = base.I32_wrap_i64(ir) & 268435455
	sZ = int64(uint64(ir) >> 28)
	s0 = ir
ct:
	if uint64(s0) < 268435456 {
		goto cv
	}
	if 128 <= uint32(es) {
		goto k
	}
	kJ = x + 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(kJ)
	*(*uint32)(unsafe.Add(a, uint32(ao+et<<2))) = uint32(sZ)
	aq = kJ
n:
	kK = 1
	if uint32(kK) < uint32(ce) {
		ce = ce >> (uint(kK) % 32)
		aX = aq
		kb = cp
		goto ch
	}
	goto cj
ci:
	W = o << 1
	if base.I32_extend16_s(aX) <= 0 {
		goto cw
	}
	if 4 <= uint32(aX&65535) {
		goto cx
	}
	kh = 0
cy:
	ki = 2
	ci = ao + kh<<(uint(ki)%32)
	kj = o & 3
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vp = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci+o<<(uint(ki)%32)))) = vp
	kk = kj - 1
	if kk != 0 {
		ci = ci + 4
		kj = kk
		goto cz
	}
cA:
	el = o << 2
	kl = el + ao
	cj = 1
	em = f + el
	ap = 0
	ik = 0
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 0 {
		goto cC
	}
	ck = ei + el
	cl = em
	km = 0
	sO = ik
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = 4
	xy = int64(*(*uint32)(unsafe.Add(a, uint32(ck-kn))))
	xz = int64(*(*uint32)(unsafe.Add(a, uint32(cl+kn))))
	xA = int64(*(*uint32)(unsafe.Add(a, uint32(ck))))
	xB = int64(*(*uint32)(unsafe.Add(a, uint32(cl))))
	il = xy*xz + sO + xA*xB
	ko = 8
	cm = km + 2
	if cj&-2 != cm {
		ck = ck + ko
		cl = cl - ko
		km = cm
		sO = il
		goto cD
	}
	if cj&1 == 0 {
		im = il
		goto cE
	}
	kp = cm
	sP = il
	kq = ap - cm
cF:
	kr = 2
	xC = int64(*(*uint32)(unsafe.Add(a, uint32(kl+kp<<(uint(kr)%32)))))
	xD = int64(*(*uint32)(unsafe.Add(a, uint32(kl+kq<<(uint(kr)%32)))))
	im = xC*xD + sP
cE:
	*(*int32)(unsafe.Add(a, uint32(ao+ap<<2))) = base.I32_wrap_i64(im) & 268435455
	ks = 1
	sQ = int64(uint64(im) >> 28)
	kt = ap + ks
	if o != kt {
		cj = cj + ks
		em = em + 4
		ap = kt
		ik = sQ
		goto cB
	}
	sR = sQ
	goto Y
cw:
	sR = 0
	goto Y
cx:
	ej = 2
	kc = int32(uint32(o)>>(uint(ej)%32)) & 8191
	cf = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = cf + (f + o<<(uint(ej)%32))
	kd = 4
	ch = f + cf
	vl = *(*int32)(unsafe.Add(a, uint32(ch+kd)))
	*(*int32)(unsafe.Add(a, uint32(cg+kd))) = vl
	ke = 8
	vm = *(*int32)(unsafe.Add(a, uint32(ch+ke)))
	*(*int32)(unsafe.Add(a, uint32(cg+ke))) = vm
	kf = 12
	vn = *(*int32)(unsafe.Add(a, uint32(ch+kf)))
	*(*int32)(unsafe.Add(a, uint32(cg+kf))) = vn
	ek = 16
	vo = *(*int32)(unsafe.Add(a, uint32(ch+ek)))
	*(*int32)(unsafe.Add(a, uint32(cg+ek))) = vo
	kg = cf + ek
	if kc<<4 != kg {
		cf = kg
		goto cG
	}
	if aX&3 == 0 {
		goto cA
	}
	kh = kc << (uint(ej) % 32)
	goto cy
cC:
	kp = 0
	sP = ik
	kq = ap
	goto cF
ck:
	en = ei + o<<3
	cn = o
	in = sR
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	ku = cn - co + 1
	if ku < co {
		goto cI
	}
	io = in
cJ:
	*(*int32)(unsafe.Add(a, uint32(ao+cn<<2))) = base.I32_wrap_i64(io) & 268435455
	kz = cn + 1
	if kz != W {
		en = en + 4
		cn = kz
		in = int64(uint64(io) >> 28)
		goto cH
	}
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	kA = vq
	goto cl
cI:
	kv = co << 2
	eo = f + o<<2 + kv
	ep = en - kv
	kw = ku
	sS = in
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xE = int64(*(*uint32)(unsafe.Add(a, uint32(ep))))
	xF = int64(*(*uint32)(unsafe.Add(a, uint32(eo))))
	sT = xE*xF + sS
	kx = 4
	ky = kw + 1
	if ky < co {
		eo = eo - kx
		ep = ep + kx
		kw = ky
		sS = sT
		goto cK
	}
	io = sT
	goto cJ
cm:
	aY = W
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vr = *(*int32)(unsafe.Add(a, uint32(f+aY&65535<<2)))
	if vr != 0 {
		goto cM
	}
	kB = 1
	er = aY - kB
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(er)
	if kB < base.I32_extend16_s(aY) {
		aY = er
		goto cL
	}
	kC = er
	goto cn
cM:
	x = aY
	cp = eq
	goto Z
co:
	aq = x
	goto n
cp:
	aq = 0
	goto n
cq:
	aq = x
	goto n
cr:
	kH = 0
	sY = 0
	goto cu
cv:
	aq = x
	goto n
bZ:
	a1 = c + 1040
	kQ = cs
	kR = cs
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = a1 - 4
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = 268435455
	*(*int32)(unsafe.Add(a, uint32(kS))) = int32(int64(kQ)+int64(kT<<(uint(cr)%32))) & kU
	kV = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(kV<<(uint(cr)%32))+int64(int32(uint32(kT)>>(uint(ev)%32)))) & kU
	ew = int32(uint32(kV) >> (uint(ev) % 32))
	ex = kR + 2
	if cq&32766 != ex {
		a1 = a1 + 8
		kQ = ew
		kR = ex
		goto cN
	}
	if a0&1 == 0 {
		ey = ew
		goto b1
	}
	kW = ew
	kX = ex
	goto b0
bQ:
	cu = 0
	goto G
bR:
	a2 = c + 1040
	k2 = ct
	k3 = ct
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = a2 - 4
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = 1
	k7 = 268435455
	*(*int32)(unsafe.Add(a, uint32(k4))) = (k2 + k5<<(uint(k6)%32)) & k7
	ez = *(*int32)(unsafe.Add(a, uint32(a2)))
	k8 = 27
	*(*int32)(unsafe.Add(a, uint32(a2))) = (ez<<(uint(k6)%32) + int32(uint32(k5)>>(uint(k8)%32))) & k7
	eA = int32(uint32(ez) >> (uint(k8) % 32))
	eB = k3 + 2
	if s&32766 != eB {
		a2 = a2 + 8
		k2 = eA
		k3 = eB
		goto cO
	}
	if s&1 == 0 {
		lc = eA
		ld = ez
		goto bT
	}
	k9 = eA
	la = eB
	goto bS
bU:
	a3 = c + 1556
	lg = cv
	lh = cv
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = a3 - 4
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = 1
	ll = 268435455
	*(*int32)(unsafe.Add(a, uint32(li))) = (lg + lj<<(uint(lk)%32)) & ll
	eD = *(*int32)(unsafe.Add(a, uint32(a3)))
	lm = 27
	*(*int32)(unsafe.Add(a, uint32(a3))) = (eD<<(uint(lk)%32) + int32(uint32(lj)>>(uint(lm)%32))) & ll
	eE = int32(uint32(eD) >> (uint(lm) % 32))
	eF = lh + 2
	if G&32766 != eF {
		a3 = a3 + 8
		lg = eE
		lh = eF
		goto cP
	}
	if G&1 == 0 {
		lq = eE
		lr = eD
		goto bW
	}
	ln = eE
	lo = eF
	goto bV
o:
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+1548)))
	if J == 0 {
		goto I
	}
	if 128 <= J {
		goto a
	}
	if J <= 0 {
		goto I
	}
	oM = c + 1552
	dh = 0
	if J != 1 {
		goto cQ
	}
	oU = dh
	oV = dh
cR:
	oW = oM + oV<<2
	fQ = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = (fQ<<1 + oU) & 268435455
	oX = int32(uint32(fQ) >> 27)
	oY = fQ
cS:
	if uint32(oY) < 134217728 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(oM+J<<2))) = oX
	v0 = J + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(v0)
I:
	t5 = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c))) = t5
	*(*int64)(unsafe.Add(a, uint32(c)+516)) = t5
	K = dg
	l = 1
	ab = 0
	goto e
c:
	vV = base.I32_div_s(n, int32(-28))
	*(*uint16)(unsafe.Add(a, uint32(c)+1034)) = uint16(vV)
	vW = base.I32_rem_s(n, int32(28))
	vX = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(vX)
	ox = A & 65535
	if ox == 0 {
		goto J
	}
	de = base.I32_extend16_s(A)
	if 128 <= de {
		goto a
	}
	if de <= 0 {
		goto J
	}
	oy = c + 1552
	df = 0
	if ox != 1 {
		goto cT
	}
	oG = df
	oH = df
cU:
	oI = oy + oH<<2
	fL = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = (fL<<1 + oG) & 268435455
	oJ = int32(uint32(fL) >> 27)
	oK = fL
cV:
	if uint32(oK) < 134217728 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(oy+de<<2))) = oJ
	vY = A + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(vY)
J:
	oL = 2
	fM = 0 - vW
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = oL << (uint(fM) % 32) & 268435454
	if uint32(fM) < 27 {
		goto cW
	}
	vZ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(vZ)
	*(*int32)(unsafe.Add(a, uint32(c)+1040)) = int32(uint32(int32(1)<<(uint(fM)%32)) >> 27)
	K = oL
	l = k
	ab = db
	goto e
aa:
	if i3 == 0 {
		A = k
		goto c
	}
	ov = k
	d0 = i3
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = base.I32_extend16_s(ov)
	if ow < 128 {
		goto cY
	}
	goto a
ab:
	ou = of + ot<<2
	t2 = int64(*(*uint32)(unsafe.Add(a, uint32(ou))))
	t3 = iS*t2 + i2&268435455
	*(*int32)(unsafe.Add(a, uint32(ou))) = base.I32_wrap_i64(t3) & 268435455
	t4 = 28
	i3 = t2*iT + int64(uint64(i2)>>(uint(t4)%64)) + int64(uint64(t3)>>(uint(t4)%64))
	goto aa
cZ:
	if k&1 == 0 {
		i3 = iV
		goto aa
	}
	ot = fD
	i2 = iV
	goto ab
f:
	fF = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(fF)
	vS = base.I32_div_s(n, int32(-28))
	*(*uint16)(unsafe.Add(a, uint32(c)+1034)) = uint16(vS)
	fG = 0
	vT = base.I32_rem_s(n, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = fF << (uint(fG-vT) % 32)
	K = fF
	l = fG
	ab = fG
	goto e
ac:
	if i1 == 0 {
		goto f
	}
	oq = az
	dZ = i1
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = base.I32_extend16_s(oq)
	if or < 128 {
		goto c1
	}
	goto a
ad:
	op = ok + oo<<2
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(op))))
	t0 = iW*tZ + i0&268435455
	*(*int32)(unsafe.Add(a, uint32(op))) = base.I32_wrap_i64(t0) & 268435455
	t1 = 28
	i1 = tZ*iX + int64(uint64(i0)>>(uint(t1)%64)) + int64(uint64(t0)>>(uint(t1)%64))
	goto ac
c2:
	if az&1 == 0 {
		i1 = iZ
		goto ac
	}
	oo = fE
	i0 = iZ
	goto ad
c3:
	dd = 0
	if uint32(l1) < 2 {
		dg = dd
		goto o
	}
	B = dd
	e = dd
	i = dd
	goto d
a6:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = lu
	if base.B2i32(j == 0) == lu {
		goto c4
	}
c5:
	g = c + 1032
	X = 0
	if d == X {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if d <= 1185 {
		goto c7
	}
p:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	eH = c + 1552
	lv = r
	dS = j
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = base.I32_wrap_i64(dS) & 268435455
	lw = lv + 1
	if base.B2i32(uint64(dS) < 268435456) == 0 {
		eH = eH + 4
		lv = lw
		dS = int64(uint64(dS) >> 28)
		goto c8
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(lw)
	goto c5
c9:
	t = int32(*(*int16)(unsafe.Add(a, uint32(c)+1032)))
	if t == 0 {
		goto c3
	}
	mG = 0 - n
	mH = base.I32_div_u_s(mG&65535, int32(28))
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1034)))
	vF = mH + vE
	*(*uint16)(unsafe.Add(a, uint32(c)+1034)) = uint16(vF)
	if 128 <= t {
		goto a
	}
	if t <= 0 {
		H = t
		goto ae
	}
	mI = 28
	cQ = (mG - mH*mI) & 65535
	e6 = mI - cQ
	mJ = c + 1036
	mK = 0
	if t != 1 {
		goto da
	}
	mR = mK
	mS = r
db:
	mT = mJ + mS<<2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = int32(int64(mU<<(uint(cQ)%32))+int64(mR)) & 268435455
	e9 = int32(uint32(mU) >> (uint(e6) % 32))
dc:
	if e9 == 0 {
		H = t
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(mJ+t<<2))) = e9
	mV = t + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(mV)
	H = mV
ae:
	if 2 <= uint32(l1) {
		goto U
	}
	cR = base.I32_extend16_s(H)
	if 128 <= cR {
		goto a
	}
	if cR <= 0 {
		dg = H
		goto o
	}
	mW = c + 1036
	cS = 0
	if H&65535 != 1 {
		goto dd
	}
	m4 = cS
	m5 = cS
de:
	m6 = mW + m5<<2
	fd = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = (fd<<1 + m4) & 268435455
	m7 = int32(uint32(fd) >> 27)
	m8 = fd
df:
	if uint32(m8) < 134217728 {
		dg = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(mW+cR<<2))) = m7
	m9 = H + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(m9)
	dg = m9
	goto o
q:
	goto c9
af:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(mF)
	goto q
c6:
	lx = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = lx
	vu = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(vu)
	mF = lx
	goto af
r:
	if a6 != 0 {
		goto dg
	}
	bb = a7
	mq = X
dh:
	mr = bb & 65535
	if mr == 0 {
		goto q
	}
	ms = base.I32_div_s(d, int32(28))
	vD = mq + ms
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(vD)
	cN = base.I32_extend16_s(bb)
	if 128 <= cN {
		goto p
	}
	if cN <= 0 {
		goto q
	}
	mt = 28
	cO = d - ms*mt
	e2 = mt - cO
	mu = c + 1036
	cP = 0
	if mr != 1 {
		goto di
	}
	mB = cP
	mC = cP
dj:
	mD = mu + mC<<2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = int32(int64(mE<<(uint(cO)%32))+int64(mB)) & 268435455
	e5 = int32(uint32(mE) >> (uint(e2) % 32))
dk:
	if e5 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(mu+cN<<2))) = e5
	mF = bb + 1
	goto af
ag:
	eL = c + 1036
	eM = eL
	lB = 0
	cA = X
	dU = s4
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.I32_wrap_i64(dU) & 268435455
	lC = 1
	eN = lB + lC
	ar = cA + lC
	if base.B2i32(uint64(dU) < 268435456) == 0 {
		eM = eM + 4
		lB = eN
		cA = ar
		dU = int64(uint64(dU) >> 28)
		goto dl
	}
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ar)
	if lA&1 == 0 {
		a6 = cz
		a7 = ar
		goto r
	}
	if eN == 1 {
		goto dm
	}
	a5 = c + 1040
	lD = 0
	s5 = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = a5 - 4
	xJ = int64(*(*uint32)(unsafe.Add(a, uint32(lE))))
	s6 = 5
	s7 = xJ*s6 + s5
	lF = 268435455
	*(*int32)(unsafe.Add(a, uint32(lE))) = base.I32_wrap_i64(s7) & lF
	xK = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	s8 = 28
	iu = xK*s6 + int64(uint64(s7)>>(uint(s8)%64))
	*(*int32)(unsafe.Add(a, uint32(a5))) = base.I32_wrap_i64(iu) & lF
	iv = int64(uint64(iu) >> (uint(s8) % 64))
	eO = lD + 2
	if eN&-2 != eO {
		a5 = a5 + 8
		lD = eO
		s5 = iv
		goto dn
	}
	if ar&1 == 0 {
		ta = iv
		tb = iu
		goto do
	}
	lG = eO
	s9 = iv
dp:
	lH = eL + lG<<2
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(lH))))
	iw = xL*5 + s9
	*(*int32)(unsafe.Add(a, uint32(lH))) = base.I32_wrap_i64(iw) & 268435455
	ta = int64(uint64(iw) >> 28)
	tb = iw
do:
	if uint64(tb) < 268435456 {
		a6 = cz
		a7 = ar
		goto r
	}
	if 127 <= uint32(cA&65535) {
		goto p
	}
	lI = 2
	lJ = cA + lI
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(lJ)
	*(*uint32)(unsafe.Add(a, uint32(eL+ar&65535<<(uint(lI)%32)))) = uint32(ta)
	a6 = cz
	a7 = lJ
	goto r
c7:
	a4 = 1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 <= d {
		a4 = a4 << 1
		goto dq
	}
	ly = a4 >> 2
	s1 = 5
	if uint32(a4) < 4 {
		goto dr
	}
	cy = ly
	eI = X
	dT = s1
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = dT * dT
	vv = base.B2i32(2305843009213693951 < uint64(is))
	lz = d & cy
	if lz != 0 {
		goto dt
	}
	eJ = eI
du:
	if 2305843009213693951 < uint64(is) {
		goto dv
	}
	s2 = 5
dw:
	if lz != 0 {
		goto dx
	}
	s3 = 1
dy:
	it = s3 * is
	eK = cy >> 1
	if uint32(cy) < 2 {
		goto dz
	}
	if uint64(it) < 4294967296 {
		cy = eK
		eI = eJ
		dT = it
		goto ds
	}
dz:
	if base.B2i32(dT == 0) == 0 {
		cz = eK
		lA = eJ
		s4 = it
		goto ag
	}
	a6 = eK
	a7 = X
	goto r
dr:
	cz = ly
	lA = X
	s4 = s1
	goto ag
dt:
	eJ = vv | eI
	goto du
dv:
	s2 = 1
	goto dw
dx:
	s3 = s2
	goto dy
dm:
	lG = 0
	s9 = 0
	goto dp
dg:
	eP = c + 1040
	as = c + 1036
	cB = a6
	a8 = a7
	lK = X
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = base.I32_extend16_s(a8)
	if p <= 64 {
		goto dB
	}
	goto p
dC:
	bb = au
	mq = cM
	goto dh
ah:
	if p < Y {
		goto dD
	}
	mf = lK
dE:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	eX = mf << 1
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(eX)
	if 0 < base.I32_extend16_s(Y) {
		goto dF
	}
	if Y&65535 != 0 {
		y = Y
		cM = eX
		goto ai
	}
	mh = 0
dG:
	mi = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(mi)
	y = mh
	cM = mi
ai:
	if d&cB == 0 {
		goto dH
	}
	eZ = y & 65535
	if eZ == 0 {
		goto dI
	}
	e0 = base.I32_extend16_s(y)
	if e0 <= 0 {
		goto dJ
	}
	if eZ == 1 {
		goto dK
	}
	ba = eP
	mj = 0
	ti = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mk = ba - 4
	xU = int64(*(*uint32)(unsafe.Add(a, uint32(mk))))
	tj = 5
	tk = xU*tj + ti
	ml = 268435455
	*(*int32)(unsafe.Add(a, uint32(mk))) = base.I32_wrap_i64(tk) & ml
	xV = int64(*(*uint32)(unsafe.Add(a, uint32(ba))))
	tl = 28
	iC = xV*tj + int64(uint64(tk)>>(uint(tl)%64))
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.I32_wrap_i64(iC) & ml
	iD = int64(uint64(iC) >> (uint(tl) % 64))
	e1 = mj + 2
	if e0&32766 != e1 {
		ba = ba + 8
		mj = e1
		ti = iD
		goto dL
	}
	if y&1 == 0 {
		tn = iD
		to = iC
		goto dM
	}
	mm = e1
	tm = iD
dN:
	mn = as + mm<<2
	xW = int64(*(*uint32)(unsafe.Add(a, uint32(mn))))
	iE = xW*5 + tm
	*(*int32)(unsafe.Add(a, uint32(mn))) = base.I32_wrap_i64(iE) & 268435455
	tn = int64(uint64(iE) >> 28)
	to = iE
dM:
	if uint64(to) < 268435456 {
		goto dO
	}
	if 128 <= uint32(eZ) {
		goto p
	}
	mo = y + 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(mo)
	*(*uint32)(unsafe.Add(a, uint32(as+e0<<2))) = uint32(tn)
	au = mo
s:
	mp = 1
	if uint32(mp) < uint32(cB) {
		cB = cB >> (uint(mp) % 32)
		a8 = au
		lK = cM
		goto dA
	}
	goto dC
dB:
	Y = p << 1
	if base.I32_extend16_s(a8) <= 0 {
		goto dP
	}
	if 4 <= uint32(a8&65535) {
		goto dQ
	}
	lQ = 0
dR:
	lR = 2
	cF = as + lQ<<(uint(lR)%32)
	lS = p & 3
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vA = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF+p<<(uint(lR)%32)))) = vA
	lT = lS - 1
	if lT != 0 {
		cF = cF + 4
		lS = lT
		goto dS
	}
dT:
	eS = p << 2
	lU = eS + as
	cG = 1
	eT = g + eS
	at = 0
	ix = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		goto dV
	}
	cH = eP + eS
	cI = eT
	lV = 0
	tc = ix
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = 4
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(cH-lW))))
	xN = int64(*(*uint32)(unsafe.Add(a, uint32(cI+lW))))
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(cH))))
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(cI))))
	iy = xM*xN + tc + xO*xP
	lX = 8
	cJ = lV + 2
	if cG&-2 != cJ {
		cH = cH + lX
		cI = cI - lX
		lV = cJ
		tc = iy
		goto dW
	}
	if cG&1 == 0 {
		iz = iy
		goto dX
	}
	lY = cJ
	td = iy
	lZ = at - cJ
dY:
	l6 = 2
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(lU+lY<<(uint(l6)%32)))))
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(lU+lZ<<(uint(l6)%32)))))
	iz = xQ*xR + td
dX:
	*(*int32)(unsafe.Add(a, uint32(as+at<<2))) = base.I32_wrap_i64(iz) & 268435455
	l7 = 1
	te = int64(uint64(iz) >> 28)
	l8 = at + l7
	if p != l8 {
		cG = cG + l7
		eT = eT + 4
		at = l8
		ix = te
		goto dU
	}
	tf = te
	goto ah
dP:
	tf = 0
	goto ah
dQ:
	eQ = 2
	lL = int32(uint32(p)>>(uint(eQ)%32)) & 8191
	cC = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = cC + (g + p<<(uint(eQ)%32))
	lM = 4
	cE = g + cC
	vw = *(*int32)(unsafe.Add(a, uint32(cE+lM)))
	*(*int32)(unsafe.Add(a, uint32(cD+lM))) = vw
	lN = 8
	vx = *(*int32)(unsafe.Add(a, uint32(cE+lN)))
	*(*int32)(unsafe.Add(a, uint32(cD+lN))) = vx
	lO = 12
	vy = *(*int32)(unsafe.Add(a, uint32(cE+lO)))
	*(*int32)(unsafe.Add(a, uint32(cD+lO))) = vy
	eR = 16
	vz = *(*int32)(unsafe.Add(a, uint32(cE+eR)))
	*(*int32)(unsafe.Add(a, uint32(cD+eR))) = vz
	lP = cC + eR
	if lL<<4 != lP {
		cC = lP
		goto dZ
	}
	if a8&3 == 0 {
		goto dT
	}
	lQ = lL << (uint(eQ) % 32)
	goto dR
dV:
	lY = 0
	td = ix
	lZ = at
	goto dY
dD:
	eU = eP + p<<3
	cK = p
	iA = tf
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	l9 = cK - cL + 1
	if l9 < cL {
		goto d1
	}
	iB = iA
d2:
	*(*int32)(unsafe.Add(a, uint32(as+cK<<2))) = base.I32_wrap_i64(iB) & 268435455
	me = cK + 1
	if me != Y {
		eU = eU + 4
		cK = me
		iA = int64(uint64(iB) >> 28)
		goto d0
	}
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	mf = vB
	goto dE
d1:
	ma = cL << 2
	eV = g + p<<2 + ma
	eW = eU - ma
	mb = l9
	tg = iA
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xS = int64(*(*uint32)(unsafe.Add(a, uint32(eW))))
	xT = int64(*(*uint32)(unsafe.Add(a, uint32(eV))))
	th = xS*xT + tg
	mc = 4
	md = mb + 1
	if md < cL {
		eV = eV - mc
		eW = eW + mc
		mb = md
		tg = th
		goto d3
	}
	iB = th
	goto d2
dF:
	a9 = Y
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = *(*int32)(unsafe.Add(a, uint32(g+a9&65535<<2)))
	if vC != 0 {
		goto d5
	}
	mg = 1
	eY = a9 - mg
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(eY)
	if mg < base.I32_extend16_s(a9) {
		a9 = eY
		goto d4
	}
	mh = eY
	goto dG
d5:
	y = a9
	cM = eX
	goto ai
dH:
	au = y
	goto s
dI:
	au = 0
	goto s
dJ:
	au = y
	goto s
dK:
	mm = 0
	tm = 0
	goto dN
dO:
	au = y
	goto s
di:
	bc = c + 1040
	mv = cP
	mw = cP
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = bc - 4
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = 268435455
	*(*int32)(unsafe.Add(a, uint32(mx))) = int32(int64(mv)+int64(my<<(uint(cO)%32))) & mz
	mA = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = int32(int64(mA<<(uint(cO)%32))+int64(int32(uint32(my)>>(uint(e2)%32)))) & mz
	e3 = int32(uint32(mA) >> (uint(e2) % 32))
	e4 = mw + 2
	if cN&32766 != e4 {
		bc = bc + 8
		mv = e3
		mw = e4
		goto d6
	}
	if bb&1 == 0 {
		e5 = e3
		goto dk
	}
	mB = e3
	mC = e4
	goto dj
da:
	bd = c + 1040
	mL = mK
	mM = r
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = bd - 4
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = 268435455
	*(*int32)(unsafe.Add(a, uint32(mN))) = int32(int64(mL)+int64(mO<<(uint(cQ)%32))) & mP
	mQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = int32(int64(mQ<<(uint(cQ)%32))+int64(int32(uint32(mO)>>(uint(e6)%32)))) & mP
	e7 = int32(uint32(mQ) >> (uint(e6) % 32))
	e8 = mM + 2
	if t&32766 != e8 {
		bd = bd + 8
		mL = e7
		mM = e8
		goto d7
	}
	if t&1 == 0 {
		e9 = e7
		goto dc
	}
	mR = e7
	mS = e8
	goto db
dd:
	be = c + 1040
	mX = cS
	mY = cS
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = be - 4
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = 1
	m2 = 268435455
	*(*int32)(unsafe.Add(a, uint32(mZ))) = (mX + m0<<(uint(m1)%32)) & m2
	fa = *(*int32)(unsafe.Add(a, uint32(be)))
	m3 = 27
	*(*int32)(unsafe.Add(a, uint32(be))) = (fa<<(uint(m1)%32) + int32(uint32(m0)>>(uint(m3)%32))) & m2
	fb = int32(uint32(fa) >> (uint(m3) % 32))
	fc = mY + 2
	if cR&32766 != fc {
		be = be + 8
		mX = fb
		mY = fc
		goto d8
	}
	if H&1 == 0 {
		m7 = fb
		m8 = fa
		goto df
	}
	m4 = fb
	m5 = fc
	goto de
d9:
	if uint32(l1) <= 1 {
		goto ea
	}
	if uint64(j) <= 1 {
		goto eb
	}
	az = int32(*(*int16)(unsafe.Add(a, uint32(c)+1548)))
	oj = 0
	if base.B2i32(az == oj)|base.B2i32(az <= oj) != 0 {
		goto f
	}
	iW = j & 4294967295
	iX = int64(uint64(j)>>28) & 33554416
	ok = c + 1552
	if az == 1 {
		goto ec
	}
	bp = c + 1556
	ol = r
	iY = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = bp - 4
	tT = int64(*(*uint32)(unsafe.Add(a, uint32(om))))
	tU = 268435455
	tV = iW*tT + iY&tU
	on = 268435455
	*(*int32)(unsafe.Add(a, uint32(om))) = base.I32_wrap_i64(tV) & on
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(bp))))
	dY = 28
	tX = tT*iX + int64(uint64(iY)>>(uint(dY)%64)) + int64(uint64(tV)>>(uint(dY)%64))
	tY = iW*tW + tX&tU
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.I32_wrap_i64(tY) & on
	iZ = iX*tW + int64(uint64(tX)>>(uint(dY)%64)) + int64(uint64(tY)>>(uint(dY)%64))
	fE = ol + 2
	if az&32766 != fE {
		bp = bp + 8
		ol = fE
		iY = iZ
		goto ed
	}
	goto c2
t:
	goto d9
aj:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(oc)
	goto t
a7:
	na = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = na
	vG = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(vG)
	oc = na
	goto aj
u:
	if bh != 0 {
		goto ee
	}
	bm = bi
	nX = I
ef:
	nY = bm & 65535
	if nY == 0 {
		goto t
	}
	nZ = base.I32_div_s(Z, int32(28))
	vP = nX + nZ
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(vP)
	c8 = base.I32_extend16_s(bm)
	if 128 <= c8 {
		goto h
	}
	if c8 <= 0 {
		goto t
	}
	n0 = 28
	c9 = Z - nZ*n0
	fy = n0 - c9
	n1 = c + 1552
	da = 0
	if nY != 1 {
		goto eg
	}
	n8 = da
	n9 = da
eh:
	oa = n1 + n9<<2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = int32(int64(ob<<(uint(c9)%32))+int64(n8)) & 268435455
	fB = int32(uint32(ob) >> (uint(fy) % 32))
ei:
	if fB == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n1+c8<<2))) = fB
	oc = bm + 1
	goto aj
ak:
	fh = c + 1552
	fi = fh
	ne = 0
	cV = I
	dW = ts
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = base.I32_wrap_i64(dW) & 268435455
	nf = 1
	fj = ne + nf
	av = cV + nf
	if base.B2i32(uint64(dW) < 268435456) == 0 {
		fi = fi + 4
		ne = fj
		cV = av
		dW = int64(uint64(dW) >> 28)
		goto ej
	}
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(av)
	if nd&1 == 0 {
		bh = cU
		bi = av
		goto u
	}
	if fj == 1 {
		goto ek
	}
	bg = c + 1556
	ng = 0
	tt = 0
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = bg - 4
	xX = int64(*(*uint32)(unsafe.Add(a, uint32(nh))))
	tu = 5
	tv = xX*tu + tt
	ni = 268435455
	*(*int32)(unsafe.Add(a, uint32(nh))) = base.I32_wrap_i64(tv) & ni
	xY = int64(*(*uint32)(unsafe.Add(a, uint32(bg))))
	tw = 28
	iH = xY*tu + int64(uint64(tv)>>(uint(tw)%64))
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.I32_wrap_i64(iH) & ni
	iI = int64(uint64(iH) >> (uint(tw) % 64))
	fk = ng + 2
	if fj&-2 != fk {
		bg = bg + 8
		ng = fk
		tt = iI
		goto el
	}
	if av&1 == 0 {
		ty = iI
		tz = iH
		goto em
	}
	nj = fk
	tx = iI
en:
	nk = fh + nj<<2
	xZ = int64(*(*uint32)(unsafe.Add(a, uint32(nk))))
	iJ = xZ*5 + tx
	*(*int32)(unsafe.Add(a, uint32(nk))) = base.I32_wrap_i64(iJ) & 268435455
	ty = int64(uint64(iJ) >> 28)
	tz = iJ
em:
	if uint64(tz) < 268435456 {
		bh = cU
		bi = av
		goto u
	}
	if 127 <= uint32(cV&65535) {
		goto h
	}
	nl = 2
	nm = cV + nl
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(nm)
	*(*uint32)(unsafe.Add(a, uint32(fh+av&65535<<(uint(nl)%32)))) = uint32(ty)
	bh = cU
	bi = nm
	goto u
a8:
	bf = 1
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf <= Z {
		bf = bf << 1
		goto eo
	}
	nb = bf >> 2
	tp = 5
	if uint32(bf) < 4 {
		goto ep
	}
	cT = nb
	fe = I
	dV = tp
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = dV * dV
	vH = base.B2i32(2305843009213693951 < uint64(iF))
	nc = Z & cT
	if nc != 0 {
		goto er
	}
	ff = fe
es:
	if 2305843009213693951 < uint64(iF) {
		goto et
	}
	tq = 5
eu:
	if nc != 0 {
		goto ev
	}
	tr = 1
ew:
	iG = tr * iF
	fg = cT >> 1
	if uint32(cT) < 2 {
		goto ex
	}
	if uint64(iG) < 4294967296 {
		cT = fg
		fe = ff
		dV = iG
		goto eq
	}
ex:
	if base.B2i32(dV == 0) == 0 {
		cU = fg
		nd = ff
		ts = iG
		goto ak
	}
	bh = fg
	bi = I
	goto u
ep:
	cU = nb
	nd = I
	ts = tp
	goto ak
er:
	ff = vH | fe
	goto es
et:
	tq = 1
	goto eu
ev:
	tr = tq
	goto ew
ek:
	nj = 0
	tx = 0
	goto en
ee:
	fl = c + 1556
	aw = c + 1552
	cW = bh
	bj = bi
	nn = I
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = base.I32_extend16_s(bj)
	if q <= 64 {
		goto ez
	}
	goto h
eA:
	bm = ay
	nX = c7
	goto ef
al:
	if q < aa {
		goto eB
	}
	nM = nn
eC:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aa)
	ft = nM << 1
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ft)
	if 0 < base.I32_extend16_s(aa) {
		goto eD
	}
	if aa&65535 != 0 {
		z = aa
		c7 = ft
		goto am
	}
	nO = 0
eE:
	nP = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(nP)
	z = nO
	c7 = nP
am:
	if Z&cW == 0 {
		goto eF
	}
	fv = z & 65535
	if fv == 0 {
		goto eG
	}
	fw = base.I32_extend16_s(z)
	if fw <= 0 {
		goto eH
	}
	if fv == 1 {
		goto eI
	}
	bl = fl
	nQ = 0
	tG = 0
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = bl - 4
	x8 = int64(*(*uint32)(unsafe.Add(a, uint32(nR))))
	tH = 5
	tI = x8*tH + tG
	nS = 268435455
	*(*int32)(unsafe.Add(a, uint32(nR))) = base.I32_wrap_i64(tI) & nS
	x9 = int64(*(*uint32)(unsafe.Add(a, uint32(bl))))
	tJ = 28
	iP = x9*tH + int64(uint64(tI)>>(uint(tJ)%64))
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.I32_wrap_i64(iP) & nS
	iQ = int64(uint64(iP) >> (uint(tJ) % 64))
	fx = nQ + 2
	if fw&32766 != fx {
		bl = bl + 8
		nQ = fx
		tG = iQ
		goto eJ
	}
	if z&1 == 0 {
		tL = iQ
		tM = iP
		goto eK
	}
	nT = fx
	tK = iQ
eL:
	nU = aw + nT<<2
	ya = int64(*(*uint32)(unsafe.Add(a, uint32(nU))))
	iR = ya*5 + tK
	*(*int32)(unsafe.Add(a, uint32(nU))) = base.I32_wrap_i64(iR) & 268435455
	tL = int64(uint64(iR) >> 28)
	tM = iR
eK:
	if uint64(tM) < 268435456 {
		goto eM
	}
	if 128 <= uint32(fv) {
		goto h
	}
	nV = z + 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(nV)
	*(*uint32)(unsafe.Add(a, uint32(aw+fw<<2))) = uint32(tL)
	ay = nV
v:
	nW = 1
	if uint32(nW) < uint32(cW) {
		cW = cW >> (uint(nW) % 32)
		bj = ay
		nn = c7
		goto ey
	}
	goto eA
ez:
	aa = q << 1
	if base.I32_extend16_s(bj) <= 0 {
		goto eN
	}
	if 4 <= uint32(bj&65535) {
		goto eO
	}
	nt = 0
eP:
	nu = 2
	c0 = aw + nt<<(uint(nu)%32)
	nv = q & 3
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vM = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0+q<<(uint(nu)%32)))) = vM
	nw = nv - 1
	if nw != 0 {
		c0 = c0 + 4
		nv = nw
		goto eQ
	}
eR:
	fo = q << 2
	nx = fo + aw
	c1 = 1
	fp = h + fo
	ax = 0
	iK = 0
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto eT
	}
	c2 = fl + fo
	c3 = fp
	ny = 0
	tA = iK
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = 4
	x0 = int64(*(*uint32)(unsafe.Add(a, uint32(c2-nz))))
	x1 = int64(*(*uint32)(unsafe.Add(a, uint32(c3+nz))))
	x2 = int64(*(*uint32)(unsafe.Add(a, uint32(c2))))
	x3 = int64(*(*uint32)(unsafe.Add(a, uint32(c3))))
	iL = x0*x1 + tA + x2*x3
	nA = 8
	c4 = ny + 2
	if c1&-2 != c4 {
		c2 = c2 + nA
		c3 = c3 - nA
		ny = c4
		tA = iL
		goto eU
	}
	if c1&1 == 0 {
		iM = iL
		goto eV
	}
	nB = c4
	tB = iL
	nC = ax - c4
eW:
	nD = 2
	x4 = int64(*(*uint32)(unsafe.Add(a, uint32(nx+nB<<(uint(nD)%32)))))
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(nx+nC<<(uint(nD)%32)))))
	iM = x4*x5 + tB
eV:
	*(*int32)(unsafe.Add(a, uint32(aw+ax<<2))) = base.I32_wrap_i64(iM) & 268435455
	nE = 1
	tC = int64(uint64(iM) >> 28)
	nF = ax + nE
	if q != nF {
		c1 = c1 + nE
		fp = fp + 4
		ax = nF
		iK = tC
		goto eS
	}
	tD = tC
	goto al
eN:
	tD = 0
	goto al
eO:
	fm = 2
	no = int32(uint32(q)>>(uint(fm)%32)) & 8191
	cX = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = cX + (h + q<<(uint(fm)%32))
	np = 4
	cZ = h + cX
	vI = *(*int32)(unsafe.Add(a, uint32(cZ+np)))
	*(*int32)(unsafe.Add(a, uint32(cY+np))) = vI
	nq = 8
	vJ = *(*int32)(unsafe.Add(a, uint32(cZ+nq)))
	*(*int32)(unsafe.Add(a, uint32(cY+nq))) = vJ
	nr = 12
	vK = *(*int32)(unsafe.Add(a, uint32(cZ+nr)))
	*(*int32)(unsafe.Add(a, uint32(cY+nr))) = vK
	fn = 16
	vL = *(*int32)(unsafe.Add(a, uint32(cZ+fn)))
	*(*int32)(unsafe.Add(a, uint32(cY+fn))) = vL
	ns = cX + fn
	if no<<4 != ns {
		cX = ns
		goto eX
	}
	if bj&3 == 0 {
		goto eR
	}
	nt = no << (uint(fm) % 32)
	goto eP
eT:
	nB = 0
	tB = iK
	nC = ax
	goto eW
eB:
	fq = fl + q<<3
	c5 = q
	iN = tD
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	nG = c5 - c6 + 1
	if nG < c6 {
		goto eZ
	}
	iO = iN
e0:
	*(*int32)(unsafe.Add(a, uint32(aw+c5<<2))) = base.I32_wrap_i64(iO) & 268435455
	nL = c5 + 1
	if nL != aa {
		fq = fq + 4
		c5 = nL
		iN = int64(uint64(iO) >> 28)
		goto eY
	}
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	nM = vN
	goto eC
eZ:
	nH = c6 << 2
	fr = h + q<<2 + nH
	fs = fq - nH
	nI = nG
	tE = iN
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x6 = int64(*(*uint32)(unsafe.Add(a, uint32(fs))))
	x7 = int64(*(*uint32)(unsafe.Add(a, uint32(fr))))
	tF = x6*x7 + tE
	nJ = 4
	nK = nI + 1
	if nK < c6 {
		fr = fr - nJ
		fs = fs + nJ
		nI = nK
		tE = tF
		goto e1
	}
	iO = tF
	goto e0
eD:
	bk = aa
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vO = *(*int32)(unsafe.Add(a, uint32(h+bk&65535<<2)))
	if vO != 0 {
		goto e3
	}
	nN = 1
	fu = bk - nN
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(fu)
	if nN < base.I32_extend16_s(bk) {
		bk = fu
		goto e2
	}
	nO = fu
	goto eE
e3:
	z = bk
	c7 = ft
	goto am
eF:
	ay = z
	goto v
eG:
	ay = 0
	goto v
eH:
	ay = z
	goto v
eI:
	nT = 0
	tK = 0
	goto eL
eM:
	ay = z
	goto v
eg:
	bn = c + 1556
	n2 = da
	n3 = da
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = bn - 4
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = 268435455
	*(*int32)(unsafe.Add(a, uint32(n4))) = int32(int64(n2)+int64(n5<<(uint(c9)%32))) & n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = int32(int64(n7<<(uint(c9)%32))+int64(int32(uint32(n5)>>(uint(fy)%32)))) & n6
	fz = int32(uint32(n7) >> (uint(fy) % 32))
	fA = n3 + 2
	if c8&32766 != fA {
		bn = bn + 8
		n2 = fz
		n3 = fA
		goto e4
	}
	if bm&1 == 0 {
		fB = fz
		goto ei
	}
	n8 = fz
	n9 = fA
	goto eh
ea:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1550)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(db)
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+1548)))
	if k <= 0 {
		goto an
	}
	od = c + 1552
	dc = k << 2
	fC = 0
	vQ = base.B2i32(dc == fC)
	if vQ == fC {
		goto e5
	}
e6:
	if dc == fC {
		goto an
	}
	base.MemoryCopy(m, w, od, dc)
an:
	*(*uint16)(unsafe.Add(a, uint32(c)+518)) = uint16(db)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+516)) = uint16(k)
	if uint64(j) <= 1 {
		goto e7
	}
	if k == 0 {
		goto e8
	}
	if k <= 0 {
		A = k
		goto c
	}
	iS = j & 4294967295
	iT = int64(uint64(j)>>28) & 33554416
	of = c + 1552
	if k == 1 {
		goto e9
	}
	bo = c + 1556
	og = r
	iU = 0
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = bo - 4
	tN = int64(*(*uint32)(unsafe.Add(a, uint32(oh))))
	tO = 268435455
	tP = iS*tN + iU&tO
	oi = 268435455
	*(*int32)(unsafe.Add(a, uint32(oh))) = base.I32_wrap_i64(tP) & oi
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(bo))))
	dX = 28
	tR = tN*iT + int64(uint64(iU)>>(uint(dX)%64)) + int64(uint64(tP)>>(uint(dX)%64))
	tS = iS*tQ + tR&tO
	*(*int32)(unsafe.Add(a, uint32(bo))) = base.I32_wrap_i64(tS) & oi
	iV = iT*tQ + int64(uint64(tR)>>(uint(dX)%64)) + int64(uint64(tS)>>(uint(dX)%64))
	fD = og + 2
	if k&32766 != fD {
		bo = bo + 8
		og = fD
		iU = iV
		goto fa
	}
	goto cZ
e5:
	base.MemoryCopy(m, F, od, dc)
	goto e6
e7:
	if base.I32_wrap_i64(j) == 1 {
		A = k
		goto c
	}
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = oe
	A = oe
	goto c
e8:
	A = 0
	goto c
e9:
	ot = r
	i2 = 0
	goto ab
eb:
	if base.I32_wrap_i64(j) == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = 0
	goto f
ec:
	oo = r
	i0 = 0
	goto ad
c1:
	*(*int32)(unsafe.Add(a, uint32(ok+or<<2))) = base.I32_wrap_i64(dZ) & 268435455
	vR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1548)))
	os = vR + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(os)
	if 268435455 < uint64(dZ) {
		oq = os
		dZ = int64(uint64(dZ) >> 28)
		goto c0
	}
	goto f
cY:
	*(*int32)(unsafe.Add(a, uint32(of+ow<<2))) = base.I32_wrap_i64(d0) & 268435455
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1548)))
	fH = vU + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(fH)
	if 268435455 < uint64(d0) {
		ov = fH
		d0 = int64(uint64(d0) >> 28)
		goto cX
	}
	A = fH
	goto c
cT:
	bq = c + 1556
	oz = df
	oA = df
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = bq - 4
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = 1
	oE = 268435455
	*(*int32)(unsafe.Add(a, uint32(oB))) = (oz + oC<<(uint(oD)%32)) & oE
	fI = *(*int32)(unsafe.Add(a, uint32(bq)))
	oF = 27
	*(*int32)(unsafe.Add(a, uint32(bq))) = (fI<<(uint(oD)%32) + int32(uint32(oC)>>(uint(oF)%32))) & oE
	fJ = int32(uint32(fI) >> (uint(oF) % 32))
	fK = oA + 2
	if de&32766 != fK {
		bq = bq + 8
		oz = fJ
		oA = fK
		goto fb
	}
	if A&1 == 0 {
		oJ = fJ
		oK = fI
		goto cV
	}
	oG = fJ
	oH = fK
	goto cU
cW:
	K = 1
	l = k
	ab = db
	goto e
cQ:
	br = c + 1556
	oN = dh
	oO = dh
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = br - 4
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = 1
	oS = 268435455
	*(*int32)(unsafe.Add(a, uint32(oP))) = (oN + oQ<<(uint(oR)%32)) & oS
	fN = *(*int32)(unsafe.Add(a, uint32(br)))
	oT = 27
	*(*int32)(unsafe.Add(a, uint32(br))) = (fN<<(uint(oR)%32) + int32(uint32(oQ)>>(uint(oT)%32))) & oS
	fO = int32(uint32(fN) >> (uint(oT) % 32))
	fP = oO + 2
	if J&32766 != fP {
		br = br + 8
		oN = fO
		oO = fP
		goto fc
	}
	if J&1 == 0 {
		oX = fO
		oY = fN
		goto cS
	}
	oU = fO
	oV = fP
	goto cR
D:
	B = ab
	e = l
	i = l
	goto d
by:
	bs = c + 1040
	o1 = dj
	o2 = dj
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = bs - 4
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = 1
	o6 = 268435455
	*(*int32)(unsafe.Add(a, uint32(o3))) = (o1 + o4<<(uint(o5)%32)) & o6
	fR = *(*int32)(unsafe.Add(a, uint32(bs)))
	o7 = 27
	*(*int32)(unsafe.Add(a, uint32(bs))) = (fR<<(uint(o5)%32) + int32(uint32(o4)>>(uint(o7)%32))) & o6
	fS = int32(uint32(fR) >> (uint(o7) % 32))
	fT = o2 + 2
	if di&32766 != fT {
		bs = bs + 8
		o1 = fS
		o2 = fT
		goto fd
	}
	if K&1 == 0 {
		pb = fS
		pc = fR
		goto bA
	}
	o8 = fS
	o9 = fT
	goto bz
bB:
	bt = c + 1556
	pe = dk
	pf = dk
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pg = bt - 4
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = 1
	pj = 268435455
	*(*int32)(unsafe.Add(a, uint32(pg))) = (pe + ph<<(uint(pi)%32)) & pj
	fV = *(*int32)(unsafe.Add(a, uint32(bt)))
	pk = 27
	*(*int32)(unsafe.Add(a, uint32(bt))) = (fV<<(uint(pi)%32) + int32(uint32(ph)>>(uint(pk)%32))) & pj
	fW = int32(uint32(fV) >> (uint(pk) % 32))
	fX = pf + 2
	if L&32766 != fX {
		bt = bt + 8
		pe = fW
		pf = fX
		goto fe
	}
	if L&1 == 0 {
		po = fW
		pp = fV
		goto bD
	}
	pl = fW
	pm = fX
	goto bC
bE:
	pq = 0
	B = ab
	e = pq
	i = pq
	goto d
bF:
	bu = c + 8
	pr = dl
	ps = dl
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = bu - 4
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = 1
	pw = 268435455
	*(*int32)(unsafe.Add(a, uint32(pt))) = (pr + pu<<(uint(pv)%32)) & pw
	fZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	px = 27
	*(*int32)(unsafe.Add(a, uint32(bu))) = (fZ<<(uint(pv)%32) + int32(uint32(pu)>>(uint(px)%32))) & pw
	f0 = int32(uint32(fZ) >> (uint(px) % 32))
	f1 = ps + 2
	if l&32766 != f1 {
		bu = bu + 8
		pr = f0
		ps = f1
		goto ff
	}
	if l&1 == 0 {
		pB = f0
		pC = fZ
		goto bH
	}
	py = f0
	pz = f1
	goto bG
be:
	aB = -1
	goto i
bf:
	if bx < ac {
		gk = -1
		goto Q
	}
	goto bg
bh:
	pJ = aA
	goto bi
bj:
	gb = dn
	goto bk
bl:
	aB = 0
	goto i
bn:
	pN = 0
	goto bo
bp:
	aB = 1
	goto i
bq:
	aB = -1
	goto i
br:
	pQ = -1
	goto bs
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	O = int32(*(*int16)(unsafe.Add(a, uint32(c)+1548)))
	pT = 0
	if base.B2i32(O&65535 == pT)|base.B2i32(O <= pT) != 0 {
		goto ao
	}
	pU = c + 1552
	if O == 1 {
		goto fg
	}
	by = c + 1556
	pV = 0
	t7 = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = by - 4
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(pW))))
	t8 = 10
	t9 = yb*t8 + t7
	pX = 268435455
	*(*int32)(unsafe.Add(a, uint32(pW))) = base.I32_wrap_i64(t9) & pX
	yc = int64(*(*uint32)(unsafe.Add(a, uint32(by))))
	ua = 28
	i4 = yc*t8 + int64(uint64(t9)>>(uint(ua)%64))
	*(*int32)(unsafe.Add(a, uint32(by))) = base.I32_wrap_i64(i4) & pX
	i5 = int64(uint64(i4) >> (uint(ua) % 64))
	gl = pV + 2
	if O&32766 != gl {
		by = by + 8
		pV = gl
		t7 = i5
		goto fh
	}
	if O&1 == 0 {
		uc = i5
		ud = i4
		goto fi
	}
	pY = gl
	ub = i5
fj:
	pZ = pU + pY<<2
	yd = int64(*(*uint32)(unsafe.Add(a, uint32(pZ))))
	i6 = yd*10 + ub
	*(*int32)(unsafe.Add(a, uint32(pZ))) = base.I32_wrap_i64(i6) & 268435455
	uc = int64(uint64(i6) >> 28)
	ud = i6
fi:
	if uint64(ud) < 268435456 {
		goto ao
	}
	if 128 <= uint32(O) {
		goto a
	}
	*(*uint32)(unsafe.Add(a, uint32(pU+O<<2))) = uint32(uc)
	v9 = O + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(v9)
ao:
	dp = base.I32_extend16_s(i)
	p0 = 65535
	if e&p0 != i&p0 {
		goto ap
	}
	if dp <= 0 {
		goto fk
	}
	p1 = base.I32_extend16_s(B)
	p2 = e + p1
	dq = e << 2
	gm = p2
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gm <= p2 {
		goto fm
	}
fn:
	p3 = gm - 1
	if p1 < p3 {
		dq = dq - 4
		gm = p3
		goto fl
	}
	if e == 1 {
		goto fo
	}
	bz = c + 524
	p4 = 0
	ue = 0
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = bz - 4
	ye = int64(*(*uint32)(unsafe.Add(a, uint32(p5))))
	uf = 10
	ug = ye*uf + ue
	p6 = 268435455
	*(*int32)(unsafe.Add(a, uint32(p5))) = base.I32_wrap_i64(ug) & p6
	yf = int64(*(*uint32)(unsafe.Add(a, uint32(bz))))
	uh = 28
	i7 = yf*uf + int64(uint64(ug)>>(uint(uh)%64))
	*(*int32)(unsafe.Add(a, uint32(bz))) = base.I32_wrap_i64(i7) & p6
	i8 = int64(uint64(i7) >> (uint(uh) % 64))
	gn = p4 + 2
	if e&-2 != gn {
		bz = bz + 8
		p4 = gn
		ue = i8
		goto fp
	}
	if e&1 == 0 {
		ux = i8
		uy = i7
		goto fq
	}
	qj = gn
	uw = i8
fr:
	qk = w + qj<<2
	ym = int64(*(*uint32)(unsafe.Add(a, uint32(qk))))
	jf = ym*10 + uw
	*(*int32)(unsafe.Add(a, uint32(qk))) = base.I32_wrap_i64(jf) & 268435455
	ux = int64(uint64(jf) >> 28)
	uy = jf
fq:
	if 268435456 <= uint64(uy) {
		goto fs
	}
	dr = i
ft:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(B)
	qm = dr & 65535 << 2
	if qm == 0 {
		bD = dr
		goto aq
	}
	base.MemoryCopy(m, F, w, qm)
	bD = dr
aq:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bD)
	ad = bD
	aC = bD
	aD = d
	goto j
bt:
	if 0 <= aB {
		goto bu
	}
	goto T
fg:
	pY = 0
	ub = 0
	goto fj
K:
	if dp <= 0 {
		ad = bB
		aC = i
		aD = d
		goto j
	}
	if i&65535 == 1 {
		goto fu
	}
	bC = c + 8
	qd = 0
	up = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qe = bC - 4
	yj = int64(*(*uint32)(unsafe.Add(a, uint32(qe))))
	uq = 10
	ur = yj*uq + up
	qf = 268435455
	*(*int32)(unsafe.Add(a, uint32(qe))) = base.I32_wrap_i64(ur) & qf
	yk = int64(*(*uint32)(unsafe.Add(a, uint32(bC))))
	us = 28
	jc = yk*uq + int64(uint64(ur)>>(uint(us)%64))
	*(*int32)(unsafe.Add(a, uint32(bC))) = base.I32_wrap_i64(jc) & qf
	jd = int64(uint64(jc) >> (uint(us) % 64))
	gq = qd + 2
	if dp&32766 != gq {
		bC = bC + 8
		qd = gq
		up = jd
		goto fv
	}
	if i&1 == 0 {
		uu = jd
		uv = jc
		goto fw
	}
	qg = gq
	ut = jd
fx:
	qh = F + qg<<2
	yl = int64(*(*uint32)(unsafe.Add(a, uint32(qh))))
	je = yl*10 + ut
	*(*int32)(unsafe.Add(a, uint32(qh))) = base.I32_wrap_i64(je) & 268435455
	uu = int64(uint64(je) >> 28)
	uv = je
fw:
	if uint64(uv) < 268435456 {
		ad = bB
		aC = i
		aD = d
		goto j
	}
	if uint32(i&65535) < 128 {
		goto fy
	}
	goto a
ar:
	if uint64(uo) < 268435456 {
		bB = e
		goto K
	}
	if 128 <= uint32(e) {
		goto a
	}
	*(*uint32)(unsafe.Add(a, uint32(w+e<<2))) = uint32(un)
	qc = e + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+516)) = uint16(qc)
	bB = qc
	goto K
as:
	qb = w + qa<<2
	yi = int64(*(*uint32)(unsafe.Add(a, uint32(qb))))
	jb = yi*10 + um
	*(*int32)(unsafe.Add(a, uint32(qb))) = base.I32_wrap_i64(jb) & 268435455
	un = int64(uint64(jb) >> 28)
	uo = jb
	goto ar
fz:
	if e&1 == 0 {
		un = ja
		uo = i9
		goto ar
	}
	qa = gp
	um = ja
	goto as
fk:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(B)
	bD = i
	goto aq
ap:
	if e <= 0 {
		bB = e
		goto K
	}
	if e == 1 {
		goto fA
	}
	bA = c + 524
	p7 = 0
	ui = 0
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = bA - 4
	yg = int64(*(*uint32)(unsafe.Add(a, uint32(p8))))
	uj = 10
	uk = yg*uj + ui
	p9 = 268435455
	*(*int32)(unsafe.Add(a, uint32(p8))) = base.I32_wrap_i64(uk) & p9
	yh = int64(*(*uint32)(unsafe.Add(a, uint32(bA))))
	ul = 28
	i9 = yh*uj + int64(uint64(uk)>>(uint(ul)%64))
	*(*int32)(unsafe.Add(a, uint32(bA))) = base.I32_wrap_i64(i9) & p9
	ja = int64(uint64(i9) >> (uint(ul) % 64))
	gp = p7 + 2
	if e&32766 != gp {
		bA = bA + 8
		p7 = gp
		ui = ja
		goto fB
	}
	goto fz
fm:
	wa = *(*int32)(unsafe.Add(a, uint32(c+516+dq)))
	wb = *(*int32)(unsafe.Add(a, uint32(dq+c)))
	if wa != wb {
		goto ap
	}
	goto fn
fo:
	qj = 0
	uw = 0
	goto fr
fA:
	qa = 0
	um = 0
	goto as
fu:
	qg = 0
	ut = 0
	goto fx
fy:
	*(*uint32)(unsafe.Add(a, uint32(F+dp<<2))) = uint32(uu)
	qi = i + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(qi)
	ad = bB
	aC = qi
	aD = d
	goto j
fs:
	if 128 <= uint32(i&65535) {
		goto a
	}
	*(*uint32)(unsafe.Add(a, uint32(w+e<<2))) = uint32(ux)
	ql = i + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+516)) = uint16(ql)
	dr = ql
	goto ft
b:
	xs = *(*int32)(unsafe.Add(a, uint32(l3)))
	xt = *(*int32)(unsafe.Add(a, uint32(l4)))
	xu = 0
	*(*uint8)(unsafe.Add(a, uint32(xs+xt))) = uint8(xu)
	goto P
at:
	dL = c + 1548
	hV = c + 1032
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+2)))
	xk = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	hW = dL
	hX = dL
	hY = xj
	hZ = xk
	dM = hW
	b5 = hX
	so = hY
	sp = hZ
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = base.I32_extend16_s(so)
	aO = int32(*(*int16)(unsafe.Add(a, uint32(b5)+2)))
	b7 = base.I32_extend16_s(sp) + b6
	sq = int32(*(*int16)(unsafe.Add(a, uint32(b5))))
	h0 = sq + aO
	if b7 < h0 {
		hW = b5
		hX = dM
		hY = aO
		hZ = sq
		dM = hW
		b5 = hX
		so = hY
		sp = hZ
		goto fC
	}
	sr = 1
	dN = int32(*(*int16)(unsafe.Add(a, uint32(hV)+2)))
	ss = int32(*(*int16)(unsafe.Add(a, uint32(hV))))
	am = dN + ss
	if b7+sr < am {
		goto fD
	}
	if am < b7 {
		ia = sr
		goto au
	}
	if h0 <= b6 {
		goto fE
	}
fF:
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+2)))
	if aO < b6 {
		goto fG
	}
	st = xl
fH:
	su = base.I32_extend16_s(st)
	if dN < su {
		goto fI
	}
	h1 = su
fJ:
	if am <= h1 {
		goto fK
	}
	dO = 2
	sv = am << (uint(dO) % 32)
	U = am
	h2 = dM + sv - b6<<(uint(dO)%32)
	h3 = hV + ss<<(uint(dO)%32)
	h4 = b5 + sv - aO<<(uint(dO)%32)
	sw = 0
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U <= b6 {
		h5 = 0
		goto av
	}
	if b7 < U {
		h5 = 0
		goto av
	}
	xm = *(*int32)(unsafe.Add(a, uint32(h2)))
	h5 = xm
av:
	if U <= aO {
		h6 = 0
		goto aw
	}
	if h0 < U {
		h6 = 0
		goto aw
	}
	xn = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = xn
aw:
	if base.B2i32(U <= dN)|base.B2i32(am < U) != 0 {
		goto fM
	}
	xo = *(*int32)(unsafe.Add(a, uint32(h3)))
	sx = xo
fN:
	h7 = sx + sw
	h8 = h5 + h6
	if uint32(h7) < uint32(h8) {
		goto fO
	}
	sy = h7 - h8
	if 1 < uint32(sy) {
		goto fP
	}
	h9 = 4
	sz = U - 1
	if h1 < sz {
		U = sz
		h2 = h2 - h9
		h3 = h3 - h9
		h4 = h4 - h9
		sw = sy << 28
		goto fL
	}
	if h7 != h8 {
		goto fQ
	}
	sA = 0
fR:
	ia = sA
au:
	aP = ia
w:
	if aP < 0 {
		goto b
	}
	xp = *(*int32)(unsafe.Add(a, uint32(l4)))
	ib = gs + xp - 1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if aP != 0 {
		goto fS
	}
	if ic&1 == 0 {
		goto b
	}
	xr = ic + 1
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(xr)
	goto b
ax:
	hE = c + 1548
	hF = c + 1032
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(hE)+2)))
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(hE))))
	hG = hE
	hH = P
	hI = xd
	hJ = xe
	dI = hG
	b1 = hH
	sb = hI
	sc = hJ
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = base.I32_extend16_s(sb)
	aN = int32(*(*int16)(unsafe.Add(a, uint32(b1)+2)))
	b3 = base.I32_extend16_s(sc) + b2
	sd = int32(*(*int16)(unsafe.Add(a, uint32(b1))))
	hK = sd + aN
	if b3 < hK {
		hG = b1
		hH = dI
		hI = aN
		hJ = sd
		dI = hG
		b1 = hH
		sb = hI
		sc = hJ
		goto fT
	}
	se = 1
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(hF)+2)))
	sf = int32(*(*int16)(unsafe.Add(a, uint32(hF))))
	al = dJ + sf
	if b3+se < al {
		goto fU
	}
	if al < b3 {
		hU = se
		goto ay
	}
	if hK <= b2 {
		goto fV
	}
fW:
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+2)))
	if aN < b2 {
		goto fX
	}
	sg = xf
fY:
	sh = base.I32_extend16_s(sg)
	if dJ < sh {
		goto fZ
	}
	hL = sh
f0:
	if al <= hL {
		goto f1
	}
	dK = 2
	si = al << (uint(dK) % 32)
	T = al
	hM = dI + si - b2<<(uint(dK)%32)
	hN = hF + sf<<(uint(dK)%32)
	hO = b1 + si - aN<<(uint(dK)%32)
	sj = 0
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T <= b2 {
		hP = 0
		goto az
	}
	if b3 < T {
		hP = 0
		goto az
	}
	xg = *(*int32)(unsafe.Add(a, uint32(hM)))
	hP = xg
az:
	if T <= aN {
		hQ = 0
		goto aA
	}
	if hK < T {
		hQ = 0
		goto aA
	}
	xh = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = xh
aA:
	if base.B2i32(T <= dJ)|base.B2i32(al < T) != 0 {
		goto f3
	}
	xi = *(*int32)(unsafe.Add(a, uint32(hN)))
	sk = xi
f4:
	hR = sk + sj
	hS = hP + hQ
	if uint32(hR) < uint32(hS) {
		goto f5
	}
	sl = hR - hS
	if 1 < uint32(sl) {
		goto f6
	}
	hT = 4
	sm = T - 1
	if hL < sm {
		T = sm
		hM = hM - hT
		hN = hN - hT
		hO = hO - hT
		sj = sl << 28
		goto f2
	}
	if hR != hS {
		goto f7
	}
	sn = 0
f8:
	hU = sn
ay:
	b4 = hU
x:
	if b4 <= sa {
		goto b
	}
	goto at
bw:
	rA = 0 - aD
	if l2 < rA {
		goto f9
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if rA == l2 {
		goto ga
	}
	bU = l2 + aD
	E = c + 1548
	bV = c + 1032
	rG = 0
	if bU == rG {
		goto aB
	}
	hj = bU - 1
	if 2 <= bU {
		goto gb
	}
	m.StepsLeft = b - 1
	wY = Fn10878(m, E, bV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wZ = Fn10877(m, E, E, bV)
	a = m.M
	b = m.StepsLeft
	w0 = wY + base.B2i32(0 <= wZ) + 48
	*(*uint8)(unsafe.Add(a, uint32(aj+hj))) = uint8(w0)
aC:
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if w1 != 58 {
		goto aB
	}
	w2 = 49
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(w2)
	w3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w3 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bU
	goto b
bx:
	D = c + 1548
	bR = c + 1032
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	rm = 0
	if l2 == rm {
		goto aD
	}
	hc = l2 - 1
	if 2 <= l2 {
		goto gc
	}
	m.StepsLeft = b - 1
	wL = Fn10878(m, D, bR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wM = Fn10877(m, D, D, bR)
	a = m.M
	b = m.StepsLeft
	wN = wL + base.B2i32(0 <= wM) + 48
	*(*uint8)(unsafe.Add(a, uint32(aI+hc))) = uint8(wN)
aE:
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if wO != 58 {
		goto aD
	}
	wP = 49
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(wP)
	wQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = wQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l2
	goto b
bv:
	qn = 65535
	if ad&qn != aC&qn {
		P = c
		bE = F
		goto aF
	}
	if 0 < base.I32_extend16_s(aC) {
		goto gd
	}
ge:
	P = c + 516
	bE = w
aF:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)))
	qs = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = qs
	if t6 == 0 {
		goto gf
	}
	gt = qs
gg:
	qt = c + 1552
	qu = B
	bF = ad
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	we = Fn10878(m, c+1548, c+1032)
	a = m.M
	b = m.StepsLeft
	qv = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = qv + 1
	wf = we + 48
	*(*uint8)(unsafe.Add(a, uint32(qv+gs))) = uint8(wf)
	dt = base.I32_extend16_s(bF)
	C = base.I32_extend16_s(qu)
	aE = dt + C
	ae = int32(*(*int16)(unsafe.Add(a, uint32(c)+1550)))
	u = int32(*(*int16)(unsafe.Add(a, uint32(c)+1548)))
	v = ae + u
	if pR == 0 {
		goto gi
	}
	if v < aE {
		goto gj
	}
	if aE < v {
		goto y
	}
	qA = 2
	if C < ae {
		goto gk
	}
	qB = ae
gl:
	gx = c + 1548 + u<<2
	ag = v
	gy = c + 516 + (v<<(uint(qA)%32) - C<<(uint(qA)%32))
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag <= qB {
		goto y
	}
	qC = 0
	if base.B2i32(ag <= C)|base.B2i32(aE < ag) == qC {
		goto gn
	}
	gz = qC
gp:
	if ag <= ae {
		dv = 0
		goto aG
	}
	if v < ag {
		dv = 0
		goto aG
	}
	wj = *(*int32)(unsafe.Add(a, uint32(gx)))
	dv = wj
aG:
	if uint32(dv) < uint32(gz) {
		goto L
	}
	qD = 4
	if uint32(dv) <= uint32(gz) {
		gx = gx - qD
		ag = ag - 1
		gy = gy - qD
		goto gm
	}
y:
	gA = c + 1548
	gB = c + 1032
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(gA)+2)))
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(gA))))
	gC = gA
	gD = P
	gE = wk
	gF = wl
	dw = gC
	bG = gD
	qE = gE
	qF = gF
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = base.I32_extend16_s(qE)
	aF = int32(*(*int16)(unsafe.Add(a, uint32(bG)+2)))
	bI = base.I32_extend16_s(qF) + bH
	qG = int32(*(*int16)(unsafe.Add(a, uint32(bG))))
	gG = qG + aF
	if bI < gG {
		gC = bG
		gD = dw
		gE = aF
		gF = qG
		dw = gC
		bG = gD
		qE = gE
		qF = gF
		goto gq
	}
	qH = 1
	dx = int32(*(*int16)(unsafe.Add(a, uint32(gB)+2)))
	qI = int32(*(*int16)(unsafe.Add(a, uint32(gB))))
	ah = dx + qI
	if bI+qH < ah {
		goto gr
	}
	if ah < bI {
		gQ = qH
		goto aH
	}
	if gG <= bH {
		goto gs
	}
gt:
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(dw)+2)))
	if aF < bH {
		goto gu
	}
	qJ = wm
gv:
	qK = base.I32_extend16_s(qJ)
	if dx < qK {
		goto gw
	}
	gH = qK
gx:
	if ah <= gH {
		goto gy
	}
	dy = 2
	qL = ah << (uint(dy) % 32)
	Q = ah
	gI = dw + qL - bH<<(uint(dy)%32)
	gJ = gB + qI<<(uint(dy)%32)
	gK = bG + qL - aF<<(uint(dy)%32)
	qM = 0
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q <= bH {
		gL = 0
		goto aI
	}
	if bI < Q {
		gL = 0
		goto aI
	}
	wn = *(*int32)(unsafe.Add(a, uint32(gI)))
	gL = wn
aI:
	if Q <= aF {
		gM = 0
		goto aJ
	}
	if gG < Q {
		gM = 0
		goto aJ
	}
	wo = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = wo
aJ:
	if base.B2i32(Q <= dx)|base.B2i32(ah < Q) != 0 {
		goto gA
	}
	wp = *(*int32)(unsafe.Add(a, uint32(gJ)))
	qN = wp
gB:
	gN = qN + qM
	gO = gL + gM
	if uint32(gN) < uint32(gO) {
		goto gC
	}
	qO = gN - gO
	if 1 < uint32(qO) {
		goto gD
	}
	gP = 4
	qP = Q - 1
	if gH < qP {
		Q = qP
		gI = gI - gP
		gJ = gJ - gP
		gK = gK - gP
		qM = qO << 28
		goto gz
	}
	if gN != gO {
		goto gE
	}
	qQ = 0
gF:
	gQ = qQ
aH:
	bJ = gQ
z:
	if bJ <= gt {
		goto gG
	}
	wq = *(*int32)(unsafe.Add(a, uint32(l4)))
	qU = 1
	qV = gs + wq - qU
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(qV))))
	ws = wr + qU
	*(*uint8)(unsafe.Add(a, uint32(qV))) = uint8(ws)
	goto b
gd:
	qo = base.I32_extend16_s(ad)
	qp = base.I32_extend16_s(B)
	qq = qo + qp
	ds = qo << 2
	gr = qq
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gr <= qq {
		goto gI
	}
gJ:
	qr = gr - 1
	if qp < qr {
		ds = ds - 4
		gr = qr
		goto gH
	}
	goto ge
gI:
	wc = *(*int32)(unsafe.Add(a, uint32(c+516+ds)))
	wd = *(*int32)(unsafe.Add(a, uint32(ds+c)))
	if wc != wd {
		P = c
		bE = F
		goto aF
	}
	goto gJ
gf:
	gt = -1
	goto gg
M:
	if dt <= 0 {
		goto aK
	}
	rb = bF & 65535
	if rb == 1 {
		goto gK
	}
	bP = c + 524
	rc = 0
	uG = 0
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rd = bP - 4
	yq = int64(*(*uint32)(unsafe.Add(a, uint32(rd))))
	uH = 10
	uI = yq*uH + uG
	re = 268435455
	*(*int32)(unsafe.Add(a, uint32(rd))) = base.I32_wrap_i64(uI) & re
	yr = int64(*(*uint32)(unsafe.Add(a, uint32(bP))))
	uJ = 28
	jj = yr*uH + int64(uint64(uI)>>(uint(uJ)%64))
	*(*int32)(unsafe.Add(a, uint32(bP))) = base.I32_wrap_i64(jj) & re
	jk = int64(uint64(jj) >> (uint(uJ) % 64))
	g9 = rc + 2
	if dt&32766 != g9 {
		bP = bP + 8
		rc = g9
		uG = jk
		goto gL
	}
	if bF&1 == 0 {
		uL = jk
		uM = jj
		goto gM
	}
	rf = g9
	uK = jk
gN:
	rg = w + rf<<2
	ys = int64(*(*uint32)(unsafe.Add(a, uint32(rg))))
	jl = ys*10 + uK
	*(*int32)(unsafe.Add(a, uint32(rg))) = base.I32_wrap_i64(jl) & 268435455
	uL = int64(uint64(jl) >> 28)
	uM = jl
gM:
	if uint64(uM) < 268435456 {
		goto aK
	}
	if 128 <= uint32(rb) {
		goto a
	}
	*(*uint32)(unsafe.Add(a, uint32(w+dt<<2))) = uint32(uL)
	wA = bF + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+516)) = uint16(wA)
aK:
	if c+516 == P {
		goto g
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aH == 0 {
		goto g
	}
	ha = base.I32_extend16_s(aH)
	if ha <= 0 {
		goto g
	}
	if aH == 1 {
		goto gO
	}
	bQ = bE
	rh = 0
	uN = 0
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yt = int64(*(*uint32)(unsafe.Add(a, uint32(bQ))))
	uO = 10
	uP = yt*uO + uN
	ri = 268435455
	*(*int32)(unsafe.Add(a, uint32(bQ))) = base.I32_wrap_i64(uP) & ri
	rj = bQ + 4
	yu = int64(*(*uint32)(unsafe.Add(a, uint32(rj))))
	uQ = 28
	jm = yu*uO + int64(uint64(uP)>>(uint(uQ)%64))
	*(*int32)(unsafe.Add(a, uint32(rj))) = base.I32_wrap_i64(jm) & ri
	jn = int64(uint64(jm) >> (uint(uQ) % 64))
	hb = rh + 2
	if ha&32766 != hb {
		bQ = bQ + 8
		rh = hb
		uN = jn
		goto gP
	}
	if aH&1 == 0 {
		uS = jn
		uT = jm
		goto gQ
	}
	rk = hb
	uR = jn
gR:
	rl = bE + rk<<2
	yv = int64(*(*uint32)(unsafe.Add(a, uint32(rl))))
	jo = yv*10 + uR
	*(*int32)(unsafe.Add(a, uint32(rl))) = base.I32_wrap_i64(jo) & 268435455
	uS = int64(uint64(jo) >> 28)
	uT = jo
gQ:
	if uint64(uT) < 268435456 {
		goto g
	}
	if uint32(aH) < 128 {
		goto gS
	}
	goto a
aL:
	if uint64(uF) < 268435456 {
		goto M
	}
	if 128 <= uint32(u) {
		goto a
	}
	*(*uint32)(unsafe.Add(a, uint32(qt+u<<2))) = uint32(uE)
	wz = u + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1548)) = uint16(wz)
	goto M
aM:
	ra = qt + q9<<2
	yp = int64(*(*uint32)(unsafe.Add(a, uint32(ra))))
	ji = yp*10 + uD
	*(*int32)(unsafe.Add(a, uint32(ra))) = base.I32_wrap_i64(ji) & 268435455
	uE = int64(uint64(ji) >> 28)
	uF = ji
	goto aL
gT:
	if u&1 == 0 {
		uE = jh
		uF = jg
		goto aL
	}
	q9 = gR
	uD = jh
	goto aM
L:
	gS = c + 1548
	gT = c + 1032
	wt = int32(*(*uint16)(unsafe.Add(a, uint32(gS)+2)))
	wu = int32(*(*uint16)(unsafe.Add(a, uint32(gS))))
	gU = gS
	gV = P
	gW = wt
	gX = wu
	dz = gU
	bL = gV
	qW = gW
	qX = gX
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = base.I32_extend16_s(qW)
	aG = int32(*(*int16)(unsafe.Add(a, uint32(bL)+2)))
	bN = base.I32_extend16_s(qX) + bM
	qY = int32(*(*int16)(unsafe.Add(a, uint32(bL))))
	gY = qY + aG
	if bN < gY {
		gU = bL
		gV = dz
		gW = aG
		gX = qY
		dz = gU
		bL = gV
		qW = gW
		qX = gX
		goto gU
	}
	qZ = 1
	dA = int32(*(*int16)(unsafe.Add(a, uint32(gT)+2)))
	q0 = int32(*(*int16)(unsafe.Add(a, uint32(gT))))
	ai = dA + q0
	if bN+qZ < ai {
		goto gV
	}
	if ai < bN {
		g8 = qZ
		goto aN
	}
	if gY <= bM {
		goto gW
	}
gX:
	wv = int32(*(*uint16)(unsafe.Add(a, uint32(dz)+2)))
	if aG < bM {
		goto gY
	}
	q1 = wv
gZ:
	q2 = base.I32_extend16_s(q1)
	if dA < q2 {
		goto g0
	}
	gZ = q2
g1:
	if ai <= gZ {
		goto g2
	}
	dB = 2
	q3 = ai << (uint(dB) % 32)
	R = ai
	g0 = dz + q3 - bM<<(uint(dB)%32)
	g1 = gT + q0<<(uint(dB)%32)
	g2 = bL + q3 - aG<<(uint(dB)%32)
	q4 = 0
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R <= bM {
		g3 = 0
		goto aO
	}
	if bN < R {
		g3 = 0
		goto aO
	}
	ww = *(*int32)(unsafe.Add(a, uint32(g0)))
	g3 = ww
aO:
	if R <= aG {
		g4 = 0
		goto aP
	}
	if gY < R {
		g4 = 0
		goto aP
	}
	wx = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = wx
aP:
	if base.B2i32(R <= dA)|base.B2i32(ai < R) != 0 {
		goto g4
	}
	wy = *(*int32)(unsafe.Add(a, uint32(g1)))
	q5 = wy
g5:
	g5 = q5 + q4
	g6 = g3 + g4
	if uint32(g5) < uint32(g6) {
		goto g6
	}
	q6 = g5 - g6
	if 1 < uint32(q6) {
		goto g7
	}
	g7 = 4
	q7 = R - 1
	if gZ < q7 {
		R = q7
		g0 = g0 - g7
		g1 = g1 - g7
		g2 = g2 - g7
		q4 = q6 << 28
		goto g3
	}
	if g5 != g6 {
		goto g8
	}
	q8 = 0
g9:
	g8 = q8
aN:
	bO = g8
A:
	if gt < bO {
		goto at
	}
	goto b
gi:
	if v < aE {
		goto ha
	}
	if aE < v {
		goto y
	}
	qw = 2
	if C < ae {
		goto hb
	}
	qx = ae
hc:
	gu = c + 1548 + u<<2
	af = v
	gv = c + 516 + (v<<(uint(qw)%32) - C<<(uint(qw)%32))
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af <= qx {
		goto L
	}
	qy = 0
	if base.B2i32(af <= C)|base.B2i32(aE < af) == qy {
		goto he
	}
	gw = qy
hf:
	if af <= ae {
		du = 0
		goto aQ
	}
	if v < af {
		du = 0
		goto aQ
	}
	wh = *(*int32)(unsafe.Add(a, uint32(gu)))
	du = wh
aQ:
	if uint32(du) < uint32(gw) {
		goto L
	}
	qz = 4
	if uint32(du) <= uint32(gw) {
		gu = gu - qz
		af = af - 1
		gv = gv - qz
		goto hd
	}
	goto y
ha:
	sa = -1
	goto ax
hb:
	qx = C
	goto hc
he:
	wg = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = wg
	goto hf
gj:
	sa = 0
	goto ax
gk:
	qB = C
	goto gl
gn:
	wi = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = wi
	goto gp
gr:
	bJ = -1
	goto z
gs:
	if bI < ah {
		gQ = -1
		goto aH
	}
	goto gt
gu:
	qJ = aF
	goto gv
gw:
	gH = dx
	goto gx
gy:
	bJ = 0
	goto z
gA:
	qN = 0
	goto gB
gC:
	bJ = 1
	goto z
gD:
	bJ = -1
	goto z
gE:
	qQ = -1
	goto gF
gG:
	if u <= 0 {
		goto M
	}
	if u == 1 {
		goto hg
	}
	bK = c + 1556
	qR = 0
	uz = 0
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qS = bK - 4
	yn = int64(*(*uint32)(unsafe.Add(a, uint32(qS))))
	uA = 10
	uB = yn*uA + uz
	qT = 268435455
	*(*int32)(unsafe.Add(a, uint32(qS))) = base.I32_wrap_i64(uB) & qT
	yo = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	uC = 28
	jg = yo*uA + int64(uint64(uB)>>(uint(uC)%64))
	*(*int32)(unsafe.Add(a, uint32(bK))) = base.I32_wrap_i64(jg) & qT
	jh = int64(uint64(jg) >> (uint(uC) % 64))
	gR = qR + 2
	if u&32766 != gR {
		bK = bK + 8
		qR = gR
		uz = jh
		goto hh
	}
	goto gT
hg:
	q9 = 0
	uD = 0
	goto aM
gV:
	bO = -1
	goto A
gW:
	if bN < ai {
		g8 = -1
		goto aN
	}
	goto gX
gY:
	q1 = aG
	goto gZ
g0:
	gZ = dA
	goto g1
g2:
	bO = 0
	goto A
g4:
	q5 = 0
	goto g5
g6:
	bO = 1
	goto A
g7:
	bO = -1
	goto A
g8:
	q8 = -1
	goto g9
gK:
	rf = 0
	uK = 0
	goto gN
g:
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+518)))
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+516)))
	qu = wC
	bF = wD
	goto gh
gO:
	rk = 0
	uR = 0
	goto gR
gS:
	*(*uint32)(unsafe.Add(a, uint32(bE+ha<<2))) = uint32(uS)
	wB = aH + 1
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(wB)
	goto g
gc:
	rn = c + 1552
	hd = rm
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	wE = Fn10878(m, D, bR)
	a = m.M
	b = m.StepsLeft
	wF = wE + 48
	*(*uint8)(unsafe.Add(a, uint32(aI+hd))) = uint8(wF)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aJ == 0 {
		goto N
	}
	he = base.I32_extend16_s(aJ)
	if he <= 0 {
		goto N
	}
	if aJ == 1 {
		goto hj
	}
	bS = c + 1556
	ro = 0
	uU = 0
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = bS - 4
	yw = int64(*(*uint32)(unsafe.Add(a, uint32(rp))))
	uV = 10
	uW = yw*uV + uU
	rq = 268435455
	*(*int32)(unsafe.Add(a, uint32(rp))) = base.I32_wrap_i64(uW) & rq
	yx = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	uX = 28
	jp = yx*uV + int64(uint64(uW)>>(uint(uX)%64))
	*(*int32)(unsafe.Add(a, uint32(bS))) = base.I32_wrap_i64(jp) & rq
	jq = int64(uint64(jp) >> (uint(uX) % 64))
	hf = ro + 2
	if he&32766 != hf {
		bS = bS + 8
		ro = hf
		uU = jq
		goto hk
	}
	if aJ&1 == 0 {
		uZ = jq
		u0 = jp
		goto hl
	}
	rr = hf
	uY = jq
hm:
	rs = rn + rr<<2
	yy = int64(*(*uint32)(unsafe.Add(a, uint32(rs))))
	jr = yy*10 + uY
	*(*int32)(unsafe.Add(a, uint32(rs))) = base.I32_wrap_i64(jr) & 268435455
	uZ = int64(uint64(jr) >> 28)
	u0 = jr
hl:
	if uint64(u0) < 268435456 {
		goto N
	}
	if 128 <= uint32(aJ) {
		goto hn
	}
	wG = aJ + 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(wG)
	*(*uint32)(unsafe.Add(a, uint32(rn+he<<2))) = uint32(uZ)
N:
	rt = hd + 1
	if rt != hc {
		hd = rt
		goto hi
	}
	m.StepsLeft = b - 1
	wH = Fn10878(m, D, bR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wI = Fn10877(m, D, D, bR)
	a = m.M
	b = m.StepsLeft
	ru = wH + base.B2i32(0 <= wI) + 48
	*(*uint8)(unsafe.Add(a, uint32(aI+hc))) = uint8(ru)
	hg = l2
	rv = ru
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rv&255 != 58 {
		goto aE
	}
	rw = aI + hg
	dC = 1
	wJ = 48
	*(*uint8)(unsafe.Add(a, uint32(rw-dC))) = uint8(wJ)
	rx = rw - 2
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(rx))))
	ry = wK + dC
	*(*uint8)(unsafe.Add(a, uint32(rx))) = uint8(ry)
	rz = hg - dC
	if dC < rz {
		hg = rz
		rv = ry
		goto ho
	}
	goto aE
hn:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	rr = 0
	uY = 0
	goto hm
f9:
	rB = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = rB - l2
	*(*int32)(unsafe.Add(a, uint32(l4))) = rB
	goto b
B:
	dE = c + 1548
	ho = c + 1032
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+2)))
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	hp = dE
	hq = dE
	hr = w5
	hs = w6
	dF = hp
	bX = hq
	rW = hr
	rX = hs
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = base.I32_extend16_s(rW)
	aM = int32(*(*int16)(unsafe.Add(a, uint32(bX)+2)))
	bZ = base.I32_extend16_s(rX) + bY
	rY = int32(*(*int16)(unsafe.Add(a, uint32(bX))))
	ht = rY + aM
	if bZ < ht {
		hp = bX
		hq = dF
		hr = aM
		hs = rY
		dF = hp
		bX = hq
		rW = hr
		rX = hs
		goto hp
	}
	rZ = 1
	dG = int32(*(*int16)(unsafe.Add(a, uint32(ho)+2)))
	r0 = int32(*(*int16)(unsafe.Add(a, uint32(ho))))
	ak = dG + r0
	if bZ+rZ < ak {
		goto hq
	}
	if ak < bZ {
		hD = rZ
		goto aR
	}
	if ht <= bY {
		goto hr
	}
hs:
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(dF)+2)))
	if aM < bY {
		goto ht
	}
	r1 = w7
hu:
	r2 = base.I32_extend16_s(r1)
	if dG < r2 {
		goto hv
	}
	hu = r2
hw:
	if ak <= hu {
		goto hx
	}
	dH = 2
	r3 = ak << (uint(dH) % 32)
	S = ak
	hv = dF + r3 - bY<<(uint(dH)%32)
	hw = ho + r0<<(uint(dH)%32)
	hx = bX + r3 - aM<<(uint(dH)%32)
	r4 = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S <= bY {
		hy = 0
		goto aS
	}
	if bZ < S {
		hy = 0
		goto aS
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(hv)))
	hy = w8
aS:
	if S <= aM {
		hz = 0
		goto aT
	}
	if ht < S {
		hz = 0
		goto aT
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = w9
aT:
	if base.B2i32(S <= dG)|base.B2i32(ak < S) != 0 {
		goto hz
	}
	xa = *(*int32)(unsafe.Add(a, uint32(hw)))
	r5 = xa
hA:
	hA = r5 + r4
	hB = hy + hz
	if uint32(hA) < uint32(hB) {
		goto hB
	}
	r6 = hA - hB
	if 1 < uint32(r6) {
		goto hC
	}
	hC = 4
	r7 = S - 1
	if hu < r7 {
		S = r7
		hv = hv - hC
		hw = hw - hC
		hx = hx - hC
		r4 = r6 << 28
		goto hy
	}
	if hA != hB {
		goto hD
	}
	r8 = 0
hE:
	hD = r8
aR:
	b0 = hD
C:
	if 0 <= b0 {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto b
aU:
	if uint64(ve) < 268435456 {
		goto B
	}
	if 128 <= uint32(aK) {
		goto a
	}
	*(*uint32)(unsafe.Add(a, uint32(rC+hh<<2))) = uint32(vd)
	w4 = aK + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(w4)
	goto B
aV:
	rV = rC + rU<<2
	yE = int64(*(*uint32)(unsafe.Add(a, uint32(rV))))
	jx = yE*10 + vc
	*(*int32)(unsafe.Add(a, uint32(rV))) = base.I32_wrap_i64(jx) & 268435455
	vd = int64(uint64(jx) >> 28)
	ve = jx
	goto aU
hG:
	if aK&1 == 0 {
		vd = jt
		ve = js
		goto aU
	}
	rU = hi
	vc = jt
	goto aV
ga:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1032)))
	if aK == 0 {
		goto B
	}
	hh = base.I32_extend16_s(aK)
	if hh <= 0 {
		goto B
	}
	rC = c + 1036
	if aK == 1 {
		goto hH
	}
	bT = c + 1040
	rD = 0
	u1 = 0
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rE = bT - 4
	yz = int64(*(*uint32)(unsafe.Add(a, uint32(rE))))
	u2 = 10
	u3 = yz*u2 + u1
	rF = 268435455
	*(*int32)(unsafe.Add(a, uint32(rE))) = base.I32_wrap_i64(u3) & rF
	yA = int64(*(*uint32)(unsafe.Add(a, uint32(bT))))
	u4 = 28
	js = yA*u2 + int64(uint64(u3)>>(uint(u4)%64))
	*(*int32)(unsafe.Add(a, uint32(bT))) = base.I32_wrap_i64(js) & rF
	jt = int64(uint64(js) >> (uint(u4) % 64))
	hi = rD + 2
	if hh&32766 != hi {
		bT = bT + 8
		rD = hi
		u1 = jt
		goto hI
	}
	goto hG
hH:
	rU = 0
	vc = 0
	goto aV
gb:
	rH = c + 1552
	hk = rG
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	wR = Fn10878(m, E, bV)
	a = m.M
	b = m.StepsLeft
	wS = wR + 48
	*(*uint8)(unsafe.Add(a, uint32(aj+hk))) = uint8(wS)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aL == 0 {
		goto O
	}
	hl = base.I32_extend16_s(aL)
	if hl <= 0 {
		goto O
	}
	if aL == 1 {
		goto hK
	}
	bW = c + 1556
	rI = 0
	u5 = 0
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = bW - 4
	yB = int64(*(*uint32)(unsafe.Add(a, uint32(rJ))))
	u6 = 10
	u7 = yB*u6 + u5
	rK = 268435455
	*(*int32)(unsafe.Add(a, uint32(rJ))) = base.I32_wrap_i64(u7) & rK
	yC = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	u8 = 28
	ju = yC*u6 + int64(uint64(u7)>>(uint(u8)%64))
	*(*int32)(unsafe.Add(a, uint32(bW))) = base.I32_wrap_i64(ju) & rK
	jv = int64(uint64(ju) >> (uint(u8) % 64))
	hm = rI + 2
	if hl&32766 != hm {
		bW = bW + 8
		rI = hm
		u5 = jv
		goto hL
	}
	if aL&1 == 0 {
		va = jv
		vb = ju
		goto hM
	}
	rL = hm
	u9 = jv
hN:
	rM = rH + rL<<2
	yD = int64(*(*uint32)(unsafe.Add(a, uint32(rM))))
	jw = yD*10 + u9
	*(*int32)(unsafe.Add(a, uint32(rM))) = base.I32_wrap_i64(jw) & 268435455
	va = int64(uint64(jw) >> 28)
	vb = jw
hM:
	if uint64(vb) < 268435456 {
		goto O
	}
	if 128 <= uint32(aL) {
		goto hO
	}
	wT = aL + 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(wT)
	*(*uint32)(unsafe.Add(a, uint32(rH+hl<<2))) = uint32(va)
O:
	rN = hk + 1
	if rN != hj {
		hk = rN
		goto hJ
	}
	m.StepsLeft = b - 1
	wU = Fn10878(m, E, bV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wV = Fn10877(m, E, E, bV)
	a = m.M
	b = m.StepsLeft
	rO = wU + base.B2i32(0 <= wV) + 48
	*(*uint8)(unsafe.Add(a, uint32(aj+hj))) = uint8(rO)
	hn = bU
	rP = rO
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rP&255 != 58 {
		goto aC
	}
	rQ = aj + hn
	dD = 1
	wW = 48
	*(*uint8)(unsafe.Add(a, uint32(rQ-dD))) = uint8(wW)
	rR = rQ - 2
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(rR))))
	rS = wX + dD
	*(*uint8)(unsafe.Add(a, uint32(rR))) = uint8(rS)
	rT = hn - dD
	if dD < rT {
		hn = rT
		rP = rS
		goto hP
	}
	goto aC
hO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	rL = 0
	u9 = 0
	goto hN
hq:
	b0 = -1
	goto C
hr:
	if bZ < ak {
		hD = -1
		goto aR
	}
	goto hs
ht:
	r1 = aM
	goto hu
hv:
	hu = dG
	goto hw
hx:
	b0 = 0
	goto C
hz:
	r5 = 0
	goto hA
hB:
	b0 = 1
	goto C
hC:
	b0 = -1
	goto C
hD:
	r8 = -1
	goto hE
hF:
	xb = 49
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(xb)
	r9 = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = r9
	xc = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = xc + r9
	goto b
fU:
	b4 = -1
	goto x
fV:
	if b3 < al {
		hU = -1
		goto ay
	}
	goto fW
fX:
	sg = aN
	goto fY
fZ:
	hL = dJ
	goto f0
f1:
	b4 = 0
	goto x
f3:
	sk = 0
	goto f4
f5:
	b4 = 1
	goto x
f6:
	b4 = -1
	goto x
f7:
	sn = -1
	goto f8
fD:
	aP = -1
	goto w
fE:
	if b7 < am {
		ia = -1
		goto au
	}
	goto fF
fG:
	st = aO
	goto fH
fI:
	h1 = dN
	goto fJ
fK:
	aP = 0
	goto w
fM:
	sx = 0
	goto fN
fO:
	aP = 1
	goto w
fP:
	aP = -1
	goto w
fQ:
	sA = -1
	goto fR
fS:
	xq = ic + 1
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(xq)
	goto b
}
