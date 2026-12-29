//go:build !arm64 && !amd64

package p14

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p13"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn33(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, c, g int64
	var d, h, f int32
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	c = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 < uint64(c) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) <= uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(l1))) = g | base.I64_extend_i32_u(f&127)<<(uint(c)%64)
	if f < 0 {
		c = c + 7
		goto b
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ry, s, gM, rz, bB, gN, f, rA, gO, gP, rB, rC, rD, b, A, gQ int32
	var gR, ax, gS, ay, rE, gT, dN, gU, gV, gW, rF, rG, d, dO, bC, rH int32
	var bD, rI, rJ, rK, rL, rM, rN, gX, dP, rO, rP, gY, rQ, rR, rS, B int32
	var rT, gZ, rU, rV, t, bE, rW, rX, az, rY, rZ, r0, r1, g0, C, g1 int32
	var r2, g2, r3, r4, r5, r6, r7, r8, j, dQ, r9, g3, sa, g4, g5, sb int32
	var sc, g6, g7, sd, se, Q, q, sf, sg, g8, ah, sh, si, sj, sk, sl int32
	var sm, g9, sn, so, sp, ha, hb, sq, sr, ss, bF, st, su, sv, ai, bG int32
	var sw, sx, hc, sy, sz, sA, sB, sC, dR, sD, hd, sE, he, hf, dS, aA int32
	var sF, hg, hh, hi, bH, hj, sG, hk, dT, dU, hl, dV, hm, hn, sH, ho int32
	var hp, sI, dW, hq, hr, hs, ht, hu, bI, dX, hv, hw, dY, hx, hy, hz int32
	var dZ, hA, hB, hC, d0, d1, sJ, hD, hE, d2, sK, hF, hG, aj, ak, hH int32
	var sL, hI, bJ, hJ, sM, d3, hK, sN, hL, hM, hN, sO, d4, hO, sP, hP int32
	var hQ, sQ, sR, sS, sT, sU, sV, hR, hS, sW, bK, hT, sX, hU, sY, aB int32
	var hV, sZ, bL, I, bM, hW, d5, s0, s1, s2, s3, s4, s5, s6, s7, s8 int32
	var hX, d6, hY, aC, s9, ta, hZ, tb, h0, h1, h2, d7, tc, bN, h3, td int32
	var h4, h5, h6, te, tf, tg, h7, th, h8, h9, bO, ia, ib, ic, id, k int32
	var ie, ig, ih, bP, ii, ij, ik, u, il, im, aD, in, io, ti, tj, tk int32
	var ip, tl, tm, tn, to, iq, d8, tp, aE, ir, is, bQ, it, bR, d9, iu int32
	var iv, ea, tq, iw, ix, iy, iz, bS, eb, ec, tr, iA, iB, iC, iD, aF int32
	var ed, ts, tt, tu, iE, iF, iG, ee, ef, iH, iI, iJ, iK, eg, eh, iL int32
	var iM, bT, tv, iN, iO, iP, iQ, v, iR, iS, aG, iT, iU, tw, tx, ty int32
	var iV, tz, tA, tB, tC, iW, ei, tD, aH, iX, iY, bU, iZ, bV, ej, i0 int32
	var i1, ek, tE, i2, i3, i4, i5, bW, el, em, tF, i6, i7, i8, i9, aI int32
	var en, tG, tH, eo, bX, bY, ja, tI, jb, jc, tJ, tK, jd, je, tL, ep int32
	var jf, jg, tM, jh, ji, jj, jk, jl, bZ, jm, jn, jo, eq, jp, jq, jr int32
	var er, js, jt, ju, es, jv, tN, tO, tP, tQ, aJ, tR, tS, jw, jx, jy int32
	var jz, jA, b0, jB, jC, jD, et, jE, jF, jG, eu, jH, jI, jJ, ev, jK int32
	var tT, J, R, S, ew, al, am, jL, tU, jM, b1, jN, tV, ex, jO, tW int32
	var jP, jQ, jR, tX, ey, jS, tY, jT, jU, tZ, t0, t1, t2, t3, t4, t5 int32
	var b2, jV, t6, jW, t7, aK, jX, t8, b3, K, b4, jY, ez, t9, ua, ub int32
	var uc, ud, ue, uf, ug, uh, jZ, eA, j0, aL, ui, uj, j1, j2, uk, j3 int32
	var j4, ul, um, j5, un, uo, eB, up, uq, ur, j6, us, ut, uu, uv, uw int32
	var eC, ux, j7, uy, uz, uA, an, uB, uC, uD, b5, eD, uE, uF, j8, b6 int32
	var j9, uG, b7, L, b8, ka, eE, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var kb, eF, kc, aM, uQ, uR, kd, uS, uT, uU, uV, uW, uX, ke, kf, uY int32
	var uZ, kg, ao, b9, ca, kh, u0, aN, ki, cb, u1, eG, eH, kj, aO, kk int32
	var cc, u2, u3, cd, u4, u5, u6, kl, u7, eI, ce, u8, u9, aP, km, va int32
	var kn, vb, vc, vd, cf, cg, ko, ve, aQ, kp, ch, vf, eJ, eK, kq, aR int32
	var kr, ci, vg, vh, cj, vi, vj, vk, ks, vl, eL, ck, vm, vn, aS, kt int32
	var vo, ku, vp, vq, cl, cm, kv, vr, aT, kw, cn, vs, eM, eN, kx, aU int32
	var ky, co, vt, vu, cp, vv, vw, vx, kz, vy, eO, cq, vz, vA, aV, kA int32
	var vB, kB, eP, kC, kD, kE, kF, eQ, eR, kG, vC, kH, kI, kJ, l, eS int32
	var eT, kK, eU, kL, eV, kM, kN, kO, w, kP, kQ, aW, kR, kS, vD, vE int32
	var vF, kT, vG, vH, vI, vJ, kU, eW, vK, aX, kV, kW, cr, kX, cs, eX int32
	var kY, kZ, eY, vL, k0, k1, k2, k3, ct, eZ, e0, vM, k4, k5, k6, k7 int32
	var aY, e1, vN, vO, vP, k8, k9, la, lb, e2, e3, lc, ld, le, e4, e5 int32
	var e6, e7, e8, vQ, lf, lg, lh, li, x, lj, lk, aZ, ll, lm, vR, vS int32
	var vT, ln, vU, vV, vW, vX, lo, e9, vY, a0, lp, lq, cu, lr, cv, fa int32
	var ls, lt, fb, vZ, lu, lv, lw, lx, cw, fc, fd, v0, ly, lz, lA, lB int32
	var a1, fe, v1, v2, ff, fg, fh, v3, a2, a3, v4, v5, lC, lD, fi, fj int32
	var lE, fk, lF, lG, lH, fl, lI, lJ, lK, fm, lL, fn, fo, lM, v6, v7 int32
	var v8, lN, lO, v9, wa, lP, lQ, wb, fp, lR, lS, wc, lT, lU, fq, fr int32
	var lV, fs, lW, lX, lY, ft, lZ, l3, l4, fu, l5, fv, fw, l6, wd, T int32
	var ap, aq, we, wf, wg, wh, cx, cy, l7, wi, a4, l8, cz, wj, fx, fy int32
	var l9, a5, ma, cA, wk, wl, cB, wm, wn, wo, mb, wp, fz, cC, wq, wr int32
	var a6, mc, ws, md, wt, wu, cD, cE, me, wv, a7, mf, cF, ww, fA, fB int32
	var mg, a8, mh, cG, wx, wy, cH, wz, wA, wB, mi, wC, fC, cI, wD, wE int32
	var a9, mj, wF, mk, wG, wH, cJ, cK, ml, wI, ba, mm, cL, wJ, fD, fE int32
	var mn, bb, mo, cM, wK, wL, cN, wM, wN, wO, mp, wP, fF, cO, wQ, wR int32
	var bc, mq, wS, mr, ms, wT, wU, mt, mu, mv, wV, D, wW, bd, wX, wY int32
	var mw, fG, h, cP, cQ, mx, my, mz, wZ, w0, mA, mB, w1, w2, w3, fH int32
	var w4, mC, w5, mD, w6, fI, w7, w8, w9, mE, xa, xb, xc, E, mF, xd int32
	var mG, xe, xf, xg, xh, xi, xj, n, fJ, xk, mH, xl, mI, mJ, xm, xn int32
	var mK, mL, xo, xp, U, F, xq, xr, xs, fK, xt, xu, xv, fL, xw, mM int32
	var xx, mN, xy, fM, xz, mO, xA, mP, xB, fN, xC, xD, xE, xF, fO, xG int32
	var V, mQ, mR, xH, i, mS, be, xI, ar, xJ, xK, xL, xM, xN, mT, o int32
	var xO, xP, xQ, fP, mU, mV, mW, xR, xS, xT, mX, xU, mY, xV, xW, fQ int32
	var xX, xY, xZ, x0, mZ, m0, as, m1, m2, m3, m4, m5, x1, m6, fR, fS int32
	var m7, x2, m8, bf, x3, x4, x5, x6, x7, x8, x9, bg, m9, ya, yb, yc int32
	var yd, na, nb, ye, yf, yg, yh, yi, yj, yk, yl, ym, cR, yn, bh, cS int32
	var cT, yo, fT, fU, nc, bi, cU, yp, W, cV, fV, nd, cW, bj, ne, cX int32
	var cY, yq, nf, ng, nh, cZ, c0, yr, ni, nj, c1, ys, nk, yt, fW, c2 int32
	var yu, yv, nl, c3, nm, yw, c4, nn, no, np, nq, nr, yx, yy, fX, ns int32
	var yz, nt, yA, yB, nu, nv, nw, e, bk, nx, ny, nz, nA, c5, bl, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, c6, nK, nL, c7, nM, fY, yC, nN int32
	var fZ, c8, nO, nP, nQ, yD, nR, nS, nT, X, bm, nU, nV, nW, nX, c9 int32
	var bn, nY, nZ, n0, n1, n2, n3, n4, n5, n6, da, n7, n8, db, n9, f0 int32
	var yE, oa, f1, dc, ob, oc, od, yF, oe, of, og, Y, bo, oh, oi, oj int32
	var ok, dd, bp, ol, om, on, oo, op, oq, or, os, ot, de, ou, ov, df int32
	var ow, f2, yG, ox, f3, dg, oy, oz, oA, yH, oB, g, yI, oC, oD, oE int32
	var oF, Z, oG, f4, yJ, yK, yL, bq, yM, yN, f5, G, oH, yO, oI, yP int32
	var yQ, yR, yS, yT, yU, p, f6, yV, oJ, yW, oK, oL, yX, yY, oM, oN int32
	var yZ, y0, aa, y, y1, y2, f7, N, y3, H, y4, y5, dh, y6, y7, oO int32
	var y8, y9, za, oP, oQ, oR, at, zb, oS, zc, oT, oU, zd, oV, oW, oX int32
	var ab, oY, oZ, o0, o1, di, br, o2, o3, o4, o5, o6, o7, o8, o9, pa int32
	var dj, pb, pc, dk, pd, f8, ze, pe, f9, dl, pf, pg, ph, zf, pi, zg int32
	var r, zh, ga, O, zi, zj, gb, pj, pk, zk, zl, pl, pm, pn, gc, gd int32
	var zm, zn, dm, zo, zp, ge, zq, po, zr, au, zs, zt, gf, zu, pp, zv int32
	var zw, zx, gg, av, gh, bs, aw, zy, pq, dn, pr, zz, zA, zB, zC, zD int32
	var ps, gi, zE, zF, pt, zG, pu, zH, pv, zI, gj, pw, zJ, zK, zL, zM int32
	var bt, ac, ad, px, zN, py, gk, zO, pz, zP, zQ, zR, gl, pA, zS, zT int32
	var zU, zV, pB, zW, ae, bu, pC, pD, pE, pF, do, bv, pG, pH, pI, pJ int32
	var pK, pL, pM, pN, pO, dp, pP, pQ, dq, pR, gm, zX, pS, gn, dr, pT int32
	var pU, pV, zY, pW, pX, zZ, af, bw, pY, pZ, p0, p1, ds, bx, p2, p3 int32
	var p4, p5, p6, p7, p8, p9, qa, dt, qb, qc, du, qd, gp, z0, qe, gq int32
	var dv, qf, qg, qh, z1, qi, qj, z2, ag, by, qk, ql, qm, qn, dw, bz int32
	var qo, qp, qq, qr, qs, qt, qu, qv, qw, dx, qx, qy, dy, qz, gr, z3 int32
	var qA, gs, dz, qB, qC, qD, z4, qE, qF, z5, z6, z7, gt, z8, qG, z9 int32
	var Aa, Ab, gu, Ac, Ad, dA, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An int32
	var Ao, Ap, Aq, Ar, qH, As, qI, At, gv, qJ, Au, qK, qL, qM, Av, qN int32
	var gw, Aw, Ax, qO, qP, qQ, qR, dB, dC, Ay, qS, qT, Az, qU, qV, AA int32
	var AB, qW, AC, qX, AD, gx, qY, gy, dD, qZ, AE, AF, q0, AG, gz, gA int32
	var AH, AI, q1, q2, q3, q4, dE, gB, AJ, q5, q6, AK, AL, AM, AN, AO int32
	var z, AP, AQ, q7, AR, AS, AT, AU, q8, AV, AW, q9, AX, AY, ra, rb int32
	var AZ, A0, rc, A1, P, gC, A2, rd, A3, dF, A4, re, dG, A5 int32
	var rf, gD, gE, gF, gG, rg, A6, A7, A8, rh, A9, ri, Ba, Bb, Bc, gH int64
	var Bd, dH, rj, Be, rk, Bf, Bg, Bh, Bi, dI, Bj, Bk, Bl, rl, Bm, rm int64
	var Bn, Bo, Bp, gI, Bq, dJ, rn, Br, ro, Bs, Bt, Bu, Bv, dK, bA, Bw int64
	var Bx, By, Bz, BA, BB, BC, dL, rp, BD, BE, BF, BG, BH, rq, BI, rr int64
	var rs, BJ, BK, BL, BM, rt, BN, gJ, BO, dM, ru, BP, BQ, BR, BS, BT int64
	var BU, BV, BW, rv int64
	var gK float32
	var gL, rw, rx float64
	_, _, _ = zL, AF, A5
	ry = m.G0
	s = ry - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l2
	m.StepsLeft = c - 1
	gM = Fn1044(m, 25936996)
	a = m.M
	c = m.StepsLeft
	if gM != 0 {
		goto br
	}
	gN = 92
	m.StepsLeft = c - 1
	f = Fn1061(m, gN)
	a = m.M
	c = m.StepsLeft
	if f|0 == 0 {
		goto bs
	}
	rA = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4294967296
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(gO)
	rf = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = rf
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = rf
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = rA
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 17179869186
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = f + 76
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	gP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	rB = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(rB)
	if gP == gO {
		goto bt
	}
bu:
	rD = m.G0
	b = rD - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4
	gQ = 8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 80
	gR = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gR
	ax = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(gS)
	ay = l0 | gS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	gT = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rE
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ay
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gD
	dN = 4
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = 34359738368
	gU = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gQ
	gV = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 228
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25489088
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gD
	gW = b + 396
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = gW
	gE = *(*int64)(unsafe.Add(a, _consts[0]))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 432
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 452
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 292
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25489108
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gE
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(rG)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	d = b | dN
	gF = gE & -4294967296
	if base.B2i32(gF == -532575944704)|base.B2i32(gF == -523986010112) != 0 {
		goto as
	}
	if gF != -498216206336 {
		goto bv
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+608)) = uint32(gE)
	bC = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bC
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 600
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = rH
	bD = b + 608
	m.StepsLeft = c - 1
	rI = Fn1120(m, l0, bD, b+480)
	a = m.M
	c = m.StepsLeft
	if rI == 0 {
		goto u
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if rJ != 1 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	m.StepsLeft = c - 1
	rN = Fn1138(m, l0, bD, b+480)
	a = m.M
	c = m.StepsLeft
	if rN == 0 {
		goto u
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	if 4294967296 <= uint64(gG) {
		goto bx
	}
	gX = b + 460
	dP = base.I32_wrap_i64(gG)
	rO = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if uint32(rO) < uint32(dP) {
		goto by
	}
	if gG != 0 {
		goto at
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b)+600))
	rS = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rS
as:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ke == 5 {
		goto bz
	}
	kf = ke&65535 | 589824
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = base.I64_extend_i32_u(kf) | -4222124650659840
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uY != 0 {
		goto bB
	}
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
br:
	rz = m.G0
	bB = rz - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	m.StepsLeft = c - 1
	Fn624(m, 8627643, bB)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = c - 1
	Fn10870(m, gN)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	rC = 257
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(rC)
	goto bu
bC:
	if z != 0 {
		goto bD
	}
	rv = 0
bE:
	re = s + 8
	dG = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(re))) = 0
	if dG != 0 {
		goto bF
	}
bG:
	m.StepsLeft = c - 1
	A5 = Fn1046(m, 25936996)
	a = m.M
	c = m.StepsLeft
	m.G0 = s + 16
	m.StepsLeft = c
	return rv
C:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8617714
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619816
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
a:
	rd = 0
	A3 = m.G0
	dF = A3 - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = rd
	*(*int32)(unsafe.Add(a, uint32(dF))) = rd
	m.StepsLeft = c - 1
	A4 = Fn10873(m, 8584077, dF)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = A4
	base.Wasm_trap_unreachable()
	for {
	}
D:
	A1 = m.G0
	P = A1 - 1056
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 8524949
	gC = P + 32
	m.StepsLeft = c - 1
	Fn3720(m, gC, 8452071, P+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	A2 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = c - 1
	Fn973(m, A2, 8631474, P)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = gC
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25489108
	AP = *(*int32)(unsafe.Add(a, uint32(b)+452))
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AQ
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if q7 != 4 {
		goto bH
	}
bI:
	AR = *(*int32)(unsafe.Add(a, uint32(b)+432))
	AS = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AS
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25489088
	AT = *(*int32)(unsafe.Add(a, uint32(b)+396))
	AU = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AU
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if q8 != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8637672
	AV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	AW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(AV))) = AW
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if gV != q9 {
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25358724
	AX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	AY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(AX))) = AY
	ra = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gU != ra {
		goto bN
	}
bO:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if rb != 4 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8637672
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A0
	rc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gR != rc {
		goto bR
	}
bS:
	m.StepsLeft = c - 1
	Fn6005(m, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 704
	goto bC
u:
	AN = *(*int32)(unsafe.Add(a, uint32(b)+600))
	AO = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AO
	z = 0
	goto c
bv:
	dO = 0
	m.StepsLeft = c - 1
	Fn6010(m, l0, dO, 1, dO)
	a = m.M
	c = m.StepsLeft
	z = dO
	goto c
bw:
	rK = *(*int32)(unsafe.Add(a, uint32(b)))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, rK, rL, 1, rM)
	a = m.M
	c = m.StepsLeft
	goto u
bx:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto u
at:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = -523986010112
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = B + 52
	rT = *(*int32)(unsafe.Add(a, uint32(B)+52))
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = b + 632
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = rT
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = B + 12
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = gZ
	rU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b + 584
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = b + 480 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 25489148
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = B + 56
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = rV
	t = b + 496
	bE = 0
bT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if rW == 0 {
		goto au
	}
	m.StepsLeft = c - 1
	rX = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if rX != 0 {
		goto au
	}
	an = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 25489148
	uB = *(*int32)(unsafe.Add(a, uint32(b)+484))
	uC = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uC
	uD = m.G0
	b5 = uD - 16
	m.G0 = b5
	eD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eD != 0 {
		goto bU
	}
bV:
	m.G0 = b5 + 16
	uS = *(*int32)(unsafe.Add(a, uint32(b)+584))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+588))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(b)+632))
	uV = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(b)+600))
	uX = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uX
	if an != 0 {
		goto as
	}
	z = 0
	goto c
by:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+468))
	gY = 3
	m.StepsLeft = c - 1
	rQ = Fn11042(m, gX, dP-rP, 2, gY, gY, 268435455, 4, 1)
	a = m.M
	c = m.StepsLeft
	if rQ == 0 {
		goto u
	}
	goto at
d:
	uz = *(*int32)(unsafe.Add(a, uint32(b)+552))
	uA = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uA
	an = az
	goto v
bW:
	uu = *(*int32)(unsafe.Add(a, uint32(b)))
	uv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, uu, uv, 1, uw)
	a = m.M
	c = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ai
	if ai != 0 {
		goto bX
	}
	j7 = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j7
	if eC == 0 {
		goto d
	}
	uy = *(*int32)(unsafe.Add(a, uint32(eC)+792))
	*(*int32)(unsafe.Add(a, uint32(eC)+792)) = uy - 1
	goto d
bZ:
	us = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(us))) = ut
	an = az
	goto v
au:
	az = 0
	m.StepsLeft = c - 1
	rY = Fn5492(m, l0, bD, bE, bD, b+640)
	a = m.M
	c = m.StepsLeft
	if rY == az {
		an = az
		goto v
	}
	rg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	if rg&-4294967296 != -498216206336 {
		goto b0
	}
	g0 = base.I32_wrap_i64(rg)
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = g0
	C = g0
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(C)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+4)))
	if r2&48 != 0 {
		goto b2
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if r3 != 25437567 {
		goto b3
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(C&-1048576)+4))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+672))
	r6 = *(*int32)(unsafe.Add(a, uint32(g1)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	if r5 == r7 {
		goto b4
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+9)))
	if r8 != 0 {
		Q = 0
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if j == 0 {
		Q = j
		goto n
	}
	dQ = j & -1048576
	r9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if r9 != 0 {
		Q = j
		goto n
	}
	g3 = dQ - -64
	sa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g3+int32(uint32(j)>>6)&16380-256)))))
	g4 = int32(uint32(j) >> 3)
	if int32(uint32(sa)>>(uint(g4)%32))&1 != 0 {
		Q = j
		goto n
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	sb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g5)+8))))
	if sb != 0 {
		goto b5
	}
	sc = *(*int32)(unsafe.Add(a, uint32(g5)+12))
	if sc == 1 {
		Q = j
		goto n
	}
	g6 = 1
	g7 = g4&131071 + g6
	sd = 0
	se = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g3+int32(uint32(g7)>>3)&32764-256)))))
	if int32(uint32(se)>>(uint(g7)%32))&g6 == sd {
		Q = j
		goto n
	}
	m.StepsLeft = c - 1
	Fn3593(m, j)
	a = m.M
	c = m.StepsLeft
	Q = j
n:
	q = Q
E:
	if q != 0 {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
	sf = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = b + 552
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = sf
	if q == 0 {
		goto b8
	}
	sg = *(*int32)(unsafe.Add(a, uint32(q)))
	g8 = *(*int32)(unsafe.Add(a, uint32(sg)))
	ah = *(*int32)(unsafe.Add(a, uint32(g8)))
	if base.B2i32(ah != 25489032)&base.B2i32(ah != 25489056) == 0 {
		goto b9
	}
	if ah == 25520320 {
		goto ca
	}
	ha = 0
	if base.B2i32(base.B2i32(ah == 25454080)|base.B2i32(ah == 25454032) == ha)&base.B2i32(ah != 25454056) == ha {
		goto cb
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bF != 0 {
		goto cc
	}
cd:
	su = *(*int32)(unsafe.Add(a, uint32(b)))
	sv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, su, bF, 1, sv)
	a = m.M
	c = m.StepsLeft
	goto d
b0:
	rZ = *(*int32)(unsafe.Add(a, uint32(b)))
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, rZ, r0, 1, r1)
	a = m.M
	c = m.StepsLeft
	an = az
	goto v
b2:
	q = C
	goto E
b3:
	q = C
	goto E
b4:
	q = C
	goto E
b5:
	m.StepsLeft = c - 1
	Fn3537(m, j)
	a = m.M
	c = m.StepsLeft
	q = j
	goto E
b6:
	if q != C {
		C = q
		goto b1
	}
	goto b7
b8:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto d
b9:
	sh = *(*int32)(unsafe.Add(a, uint32(b)))
	si = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, sh, si, 4, sj)
	a = m.M
	c = m.StepsLeft
	goto d
F:
	if bE != 10 {
		goto ab
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if he == 0 {
		goto ab
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+464))
	dS = hf
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(dS)))
	if aA != 0 {
		goto cf
	}
	bH = -2
cg:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+512))
	sG = *(*int32)(unsafe.Add(a, uint32(b)+508))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	dT = 32 - hk
	dU = int32(1) << (uint(dT) % 32)
	hl = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if hl != 0 {
		goto ch
	}
	dV = 0
ci:
	if uint32(int32(uint32(dV*3)>>2)) <= uint32(hj+sG) {
		goto cj
	}
	dW = hl
	hq = hk
	hr = dU
	hs = dT
ck:
	ht = int32(uint32(bH) >> (uint(hq) % 32))
	hu = 2
	bI = dW + ht<<(uint(hu)%32)
	dX = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(dX) < uint32(hu) {
		goto cl
	}
	hw = -1
	dY = 1
	hx = bI
	hy = ht
	hz = dX
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz | dZ
	hA = *(*int32)(unsafe.Add(a, uint32(b)+504))
	hB = (dY + hy) & int32(int64(hw<<(uint(hs)%32))^int64(hw))
	hC = hB << 2
	d0 = hA + hC
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if uint32(dZ) < uint32(d1) {
		dY = dY + dZ
		hx = d0
		hy = hB
		hz = d1
		goto cm
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	hD = d0
	hE = d1
	d2 = hA + int32(1)<<(uint(32-sJ)%32)<<2 + hC
cn:
	if hE == 1 {
		goto co
	}
	hG = bH
cp:
	*(*int32)(unsafe.Add(a, uint32(hD))) = hG
	*(*int32)(unsafe.Add(a, uint32(d2))) = aA
	if aA == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aA&-1048576)))
	if aj == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = d2
	ak = aj + 128
	hH = b + 536
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+273)))
	if sL != 1 {
		goto o
	}
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+256))
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if hJ != 0 {
		goto cq
	}
cr:
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	if hN != 0 {
		goto cs
	}
ct:
	sQ = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if sQ != 0 {
		goto cu
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = 0
	sS = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	sU = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if uint32(sT) < uint32(sU) {
		goto o
	}
	m.StepsLeft = c - 1
	Fn3388(m, aj, 20)
	a = m.M
	c = m.StepsLeft
o:
	sV = *(*int32)(unsafe.Add(a, uint32(b)+508))
	hR = sV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hR
	hS = dS + 4
	if hS != hf+he<<2 {
		dS = hS
		goto ce
	}
	h0 = hR
cw:
	if h0 == 0 {
		goto cx
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if h7 != 0 {
		goto cy
	}
	ib = -2
	ic = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ic == 0 {
		aJ = ib
		goto ac
	}
	id = ic
	k = ib
cz:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	ig = int32(uint32(k) >> (uint(ie) % 32))
	ih = 2
	bP = id + ig<<(uint(ih)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bP
	ii = 32 - ie
	ij = bP + int32(1)<<(uint(ii)%32)<<(uint(ih)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ik == 0 {
		goto cA
	}
	if k == ik&-2 {
		goto cB
	}
	iE = ii
cC:
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+648)) = uint8(iF)
	iG = -1
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ee = bP
	ef = 1
	iH = iF
	iI = ig
	gH = Bc
cD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iJ = b + 648
	if iH != 0 {
		eg = iJ
		dH = gH
		eh = 1
		goto av
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ee)))
	if iK == 1 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iK | 1
	eg = b + 688
	dH = gH
	eh = 0
av:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+504))
	iM = (ef + iI) & int32(int64(iG<<(uint(iE)%32))^int64(iG))
	bT = iL + iM<<2
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bT
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if iL != 0 {
		goto cF
	}
	iN = 0
cG:
	iO = bT + iN<<2
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if iP == 0 {
		eo = eg
		goto ad
	}
	if iP&-2 != k {
		goto ae
	}
	iQ = b + 688
	v = *(*int32)(unsafe.Add(a, uint32(iO)))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if v == iR {
		eo = iQ
		goto ad
	}
	iS = 0
	if base.B2i32(v == iS)|base.B2i32(iR == iS) != 0 {
		goto ae
	}
	aG = 0
	iT = v & -1048576
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	if iU == aG {
		goto cH
	}
	ty = *(*int32)(unsafe.Add(a, uint32(v-8)))
	iV = ty & 3
cI:
	if iV != 0 {
		goto aw
	}
	tz = *(*int32)(unsafe.Add(a, uint32(v)))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(tz)+4)))
	if tA&16 == 0 {
		goto aw
	}
	tB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	rj = *(*int64)(unsafe.Add(a, uint32(tB-8)))
	if 1 < uint64(rj) {
		rk = rj
		goto ax
	}
	en = 0
ay:
	if en == 0 {
		goto ae
	}
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	tG = *(*int32)(unsafe.Add(a, uint32(b)+592))
	m.StepsLeft = c - 1
	tH = Fn1423(m, tG, b+536)
	a = m.M
	c = m.StepsLeft
	if tH == 0 {
		goto D
	}
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if Bf == Bg {
		eo = iQ
		goto ad
	}
ae:
	ee = bT
	ef = ef + 1
	iH = eh
	iI = iM
	gH = dH
	goto cD
ca:
	sk = *(*int32)(unsafe.Add(a, uint32(q+16)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	g9 = *(*int32)(unsafe.Add(a, uint32(sm)))
	if base.B2i32(g9 != 25489032)&base.B2i32(g9 != 25489056) != 0 {
		goto F
	}
	sn = *(*int32)(unsafe.Add(a, uint32(b)))
	so = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, sn, so, 4, sp)
	a = m.M
	c = m.StepsLeft
	goto d
cb:
	hb = *(*int32)(unsafe.Add(a, uint32(q+40)))
	if base.B2i32(hb&7 != 6)&base.B2i32(hb&128 == 0) != 0 {
		goto F
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b)))
	sr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ss = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, sq, sr, 1, ss)
	a = m.M
	c = m.StepsLeft
	goto d
cJ:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(bG)+792))
	*(*int32)(unsafe.Add(a, uint32(bG)+792)) = sw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bG
	sx = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = sx
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+536)) = uint8(hc)
	sy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	sz = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	m.StepsLeft = c - 1
	sA = m.T0[sz].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+560, b+536, sy)
	a = m.M
	c = m.StepsLeft
	if sA == hc {
		goto bW
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	if sB != 1 {
		goto az
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if sC != 5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
az:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ai
	if ai != 0 {
		goto cK
	}
	hd = 0
cL:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hd
	if dR == 0 {
		goto F
	}
	sE = *(*int32)(unsafe.Add(a, uint32(dR)+792))
	*(*int32)(unsafe.Add(a, uint32(dR)+792)) = sE - 1
	goto F
cc:
	st = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if st != 0 {
		goto cJ
	}
	goto cd
cK:
	sD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hd = sD
	goto cL
ab:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+508))
	h0 = tb
	goto cw
cM:
	sW = m.G0
	bK = sW - 16
	m.G0 = bK
	hT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hT != 0 {
		goto cN
	}
cO:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	m.G0 = bK + 16
	goto ab
aA:
	goto cM
cf:
	m.StepsLeft = c - 1
	sF = Fn1423(m, aA, b+536)
	a = m.M
	c = m.StepsLeft
	if sF == 0 {
		goto aA
	}
	hg = -2
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	hh = base.I32_wrap_i64(A6) * -1640531527
	if uint32(hh) <= 1 {
		goto cP
	}
	hi = hh & hg
cQ:
	bH = hi
	goto cg
cP:
	hi = hg
	goto cQ
ch:
	dV = dU
	goto ci
cj:
	hm = 2
	if uint32(hj) < uint32(int32(uint32(dV)>>(uint(hm)%32))) {
		goto cR
	}
	hn = dU
cS:
	m.StepsLeft = c - 1
	sH = Fn1934(m, t, hn)
	a = m.M
	c = m.StepsLeft
	if sH == 2 {
		goto aA
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	hp = 32 - ho
	sI = *(*int32)(unsafe.Add(a, uint32(b)+504))
	dW = sI
	hq = ho
	hr = int32(1) << (uint(hp) % 32)
	hs = hp
	goto ck
cR:
	hn = hm << (uint(dT) % 32)
	goto cS
cl:
	if dW != 0 {
		goto cT
	}
	hv = 0
cU:
	hD = bI
	hE = dX
	d2 = bI + hv<<2
	goto cn
cT:
	hv = hr
	goto cU
co:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+512))
	hF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = sK - hF
	hG = bH | hF
	goto cp
cV:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	sM = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	d3 = sM
	hK = hJ << 2
cW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sN = *(*int32)(unsafe.Add(a, uint32(d3)))
	if uint32(hI-sN) <= 1048575 {
		goto o
	}
	hL = 4
	hM = hK - hL
	if hM != 0 {
		d3 = d3 + hL
		hK = hM
		goto cW
	}
	goto cr
cs:
	sO = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	d4 = sO
	hO = hN << 2
cX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sP = *(*int32)(unsafe.Add(a, uint32(d4)))
	if uint32(hI-sP) <= 1048575 {
		goto o
	}
	hP = 4
	hQ = hO - hP
	if hQ != 0 {
		d4 = d4 + hP
		hO = hQ
		goto cX
	}
	goto ct
cu:
	m.StepsLeft = c - 1
	sR = Fn1535(m, ak, aj+156)
	a = m.M
	c = m.StepsLeft
	if sR == 0 {
		goto cV
	}
	goto cv
cN:
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	hU = int32(1) << (uint(32-sX) % 32)
	sY = m.G1
	aB = hT
	hV = hU
cY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(sZ) < 2 {
		goto h
	}
	bL = aB + hU<<2
	I = *(*int32)(unsafe.Add(a, uint32(bL)))
	if I == 0 {
		goto h
	}
	bM = I & -1048576
	hW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if hW == 0 {
		goto cZ
	}
	aC = hW
c0:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bL
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+273)))
	if s9 != 1 {
		goto h
	}
	ta = *(*int32)(unsafe.Add(a, uint32(aC)+156))
	if ta == bL {
		goto c1
	}
	m.StepsLeft = c - 1
	Fn1413(m, aC+128, bK+12)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	hZ = hV - 1
	if hZ != 0 {
		aB = aB + 4
		hV = hZ
		goto cY
	}
	goto cO
cZ:
	d5 = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	s0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)+8))))
	if s0 == 0 {
		goto h
	}
	s1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(s1)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		d6 = I
		goto aB
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+16)))
	if s2 == 1 {
		goto c2
	}
c3:
	s6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, s6, I, s8)
	a = m.M
	c = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hX == 0 {
		goto h
	}
	d6 = hX
aB:
	hY = *(*int32)(unsafe.Add(a, uint32(d6&-1048576)))
	if hY == 0 {
		goto h
	}
	aC = hY
	goto c0
c2:
	s3 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+68))
	s5 = *(*int32)(unsafe.Add(a, uint32(sY+172)))
	if s4 != s5 {
		d6 = I
		goto aB
	}
	goto c3
c1:
	*(*int32)(unsafe.Add(a, uint32(aC)+156)) = 0
	goto h
G:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	uk = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if j2 == uk {
		goto c4
	}
	j5 = j2
c5:
	un = *(*int32)(unsafe.Add(a, uint32(b)+464))
	uo = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(un+j5<<2))) = uo
	eB = 1
	up = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = up + eB
	uq = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(uq))) = ur
	j6 = bE + eB
	if j6 == dP {
		an = eB
		goto v
	}
	bE = j6
	goto bT
cx:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	h2 = h1 << 2
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if h1 == 0 {
		h6 = d7
		goto aC
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b)+592))
	bN = d7
	h3 = h2
c6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	td = *(*int32)(unsafe.Add(a, uint32(bN)))
	if tc == td {
		h6 = bN
		goto aC
	}
	h4 = 4
	h5 = h3 - h4
	if h5 != 0 {
		bN = bN + h4
		h3 = h5
		goto c6
	}
	goto G
aC:
	if h6 == h2+d7 {
		goto G
	}
	te = *(*int32)(unsafe.Add(a, uint32(b)))
	tf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, te, tf, 2, tg)
	a = m.M
	c = m.StepsLeft
	goto d
p:
	t5 = m.G0
	b2 = t5 - 16
	m.G0 = b2
	jV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if jV != 0 {
		goto c7
	}
c8:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	m.G0 = b2 + 16
	goto G
i:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	ew = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(J))) = ew
	if ew == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(ew&-1048576)))
	if al == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = J
	am = al + 128
	jL = b + 536
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+273)))
	if tU != 1 {
		goto q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	b1 = *(*int32)(unsafe.Add(a, uint32(al)+256))
	jN = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if jN != 0 {
		goto c9
	}
da:
	jR = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	if jR != 0 {
		goto db
	}
dc:
	tZ = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if tZ != 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = 0
	t1 = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	t3 = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(t2) < uint32(t3) {
		goto q
	}
	m.StepsLeft = c - 1
	Fn3388(m, al, 20)
	a = m.M
	c = m.StepsLeft
q:
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = t4 + 1
	goto G
ac:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	m.StepsLeft = c - 1
	tS = Fn1934(m, t, int32(1)<<(uint(32-tR)%32))
	a = m.M
	c = m.StepsLeft
	if tS == 2 {
		goto p
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	jx = 32 - jw
	jy = *(*int32)(unsafe.Add(a, uint32(b)+504))
	jz = int32(uint32(aJ) >> (uint(jw) % 32))
	jA = 2
	b0 = jy + jz<<(uint(jA)%32)
	jB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(jB) < uint32(jA) {
		goto df
	}
	jD = -1
	et = 1
	jE = b0
	jF = jB
	jG = jz
dg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF | eu
	jH = *(*int32)(unsafe.Add(a, uint32(b)+504))
	jI = (et + jG) & int32(int64(jD<<(uint(jx)%32))^int64(jD))
	jJ = jI << 2
	ev = jH + jJ
	jK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if uint32(eu) < uint32(jK) {
		et = et + eu
		jE = ev
		jF = jK
		jG = jI
		goto dg
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	J = jH + int32(1)<<(uint(32-tT)%32)<<2 + jJ
	R = ev
	S = aJ
	goto i
cy:
	m.StepsLeft = c - 1
	th = Fn1423(m, h7, b+536)
	a = m.M
	c = m.StepsLeft
	if th == 0 {
		goto p
	}
	h8 = -2
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	h9 = base.I32_wrap_i64(A7) * -1640531527
	if uint32(h9) <= 1 {
		goto dh
	}
	bO = h9 & h8
di:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ia != 0 {
		id = ia
		k = bO
		goto cz
	}
	if bO == 0 {
		goto p
	}
	aJ = bO
	goto ac
dh:
	bO = h8
	goto di
af:
	bX = base.I32_wrap_i64(dI)
	if bX != 0 {
		goto dj
	}
	if 1 < uint32(k) {
		aJ = k
		goto ac
	}
	goto p
cA:
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	dI = A8
	goto af
aD:
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	dI = Bi
	goto af
cB:
	u = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if u == il {
		goto aD
	}
	im = 0
	if base.B2i32(u == im)|base.B2i32(il == im) != 0 {
		goto aE
	}
	aD = 0
	in = u & -1048576
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	if io == aD {
		goto dk
	}
	tk = *(*int32)(unsafe.Add(a, uint32(u-8)))
	ip = tk & 3
dl:
	if ip != 0 {
		goto aF
	}
	tl = *(*int32)(unsafe.Add(a, uint32(u)))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(tl)+4)))
	if tm&16 == 0 {
		goto aF
	}
	tn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	rh = *(*int64)(unsafe.Add(a, uint32(tn-8)))
	if 1 < uint64(rh) {
		ri = rh
		goto aG
	}
	ed = 0
aH:
	if ed == 0 {
		goto aE
	}
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ts = *(*int32)(unsafe.Add(a, uint32(b)+592))
	m.StepsLeft = c - 1
	tt = Fn1423(m, ts, b+536)
	a = m.M
	c = m.StepsLeft
	if tt == 0 {
		goto D
	}
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if Ba == Bb {
		goto aD
	}
aE:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	iE = 32 - tu
	goto cC
w:
	ed = aF
	goto aH
aG:
	*(*int64)(unsafe.Add(a, uint32(b+520))) = ri
	aF = 1
	goto w
aF:
	if io != 0 {
		goto dm
	}
	iq = in + 32
dn:
	d8 = *(*int32)(unsafe.Add(a, uint32(iq)))
	tp = *(*int32)(unsafe.Add(a, uint32(d8)+1724))
	if tp == 0 {
		goto do
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d8)+1720))
	ir = -2
	is = u * -480352335
	if uint32(is) <= 1 {
		goto dp
	}
	bQ = is & ir
dq:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+1712)))
	bR = int32(uint32(bQ) >> (uint(it) % 32))
	d9 = *(*int32)(unsafe.Add(a, uint32(aE+bR<<2)))
	if d9 == 0 {
		aF = aD
		goto w
	}
	iu = 32 - it
	if aE != 0 {
		goto dr
	}
	iv = 0
ds:
	ea = aE + iv<<2
	if bQ == d9&-2 {
		goto dt
	}
du:
	iw = -1
	ix = int32(int64(iw<<(uint(iu)%32)) ^ int64(iw))
	iy = ix & (bR + 1)
	iz = *(*int32)(unsafe.Add(a, uint32(aE+iy<<2)))
	if iz == 0 {
		aF = aD
		goto w
	}
	bS = iy
	eb = iz
	ec = 2
dv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bQ == eb&-2 {
		goto dw
	}
dx:
	iA = (bS + ec) & ix
	iB = *(*int32)(unsafe.Add(a, uint32(aE+iA<<2)))
	if iB != 0 {
		bS = iA
		eb = iB
		ec = ec + 1
		goto dv
	}
	aF = aD
	goto w
dk:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	tj = *(*int32)(unsafe.Add(a, uint32(ti<<2)+uint32(_consts[4])))
	ip = tj
	goto dl
dm:
	to = *(*int32)(unsafe.Add(a, uint32(u-8)))
	iq = to & -4
	goto dn
do:
	ed = 0
	goto aH
dp:
	bQ = ir
	goto dq
dr:
	iv = int32(1) << (uint(iu) % 32)
	goto ds
aI:
	if uint32(iD) < 2 {
		aF = aD
		goto w
	}
	A9 = *(*int64)(unsafe.Add(a, uint32(ea+iC<<4)+8))
	ri = A9
	goto aG
dt:
	tq = *(*int32)(unsafe.Add(a, uint32(ea+bR<<4)))
	if tq == u {
		iC = bR
		iD = d9
		goto aI
	}
	goto du
dw:
	tr = *(*int32)(unsafe.Add(a, uint32(ea+bS<<4)))
	if tr == u {
		iC = bS
		iD = eb
		goto aI
	}
	goto dx
dy:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dH
	Bh = *(*int64)(unsafe.Add(a, uint32(eo)))
	dI = Bh
	goto af
cE:
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	eg = iJ
	dH = Bd
	eh = 1
	goto av
cF:
	iN = int32(1) << (uint(32-tv) % 32)
	goto cG
ad:
	goto dy
x:
	en = aI
	goto ay
ax:
	*(*int64)(unsafe.Add(a, uint32(b+520))) = rk
	aI = 1
	goto x
aw:
	if iU != 0 {
		goto dz
	}
	iW = iT + 32
dA:
	ei = *(*int32)(unsafe.Add(a, uint32(iW)))
	tD = *(*int32)(unsafe.Add(a, uint32(ei)+1724))
	if tD == 0 {
		goto dB
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ei)+1720))
	iX = -2
	iY = v * -480352335
	if uint32(iY) <= 1 {
		goto dC
	}
	bU = iY & iX
dD:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+1712)))
	bV = int32(uint32(bU) >> (uint(iZ) % 32))
	ej = *(*int32)(unsafe.Add(a, uint32(aH+bV<<2)))
	if ej == 0 {
		aI = aG
		goto x
	}
	i0 = 32 - iZ
	if aH != 0 {
		goto dE
	}
	i1 = 0
dF:
	ek = aH + i1<<2
	if bU == ej&-2 {
		goto dG
	}
dH:
	i2 = -1
	i3 = int32(int64(i2<<(uint(i0)%32)) ^ int64(i2))
	i4 = i3 & (bV + 1)
	i5 = *(*int32)(unsafe.Add(a, uint32(aH+i4<<2)))
	if i5 == 0 {
		aI = aG
		goto x
	}
	bW = i4
	el = i5
	em = 2
dI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bU == el&-2 {
		goto dJ
	}
dK:
	i6 = (bW + em) & i3
	i7 = *(*int32)(unsafe.Add(a, uint32(aH+i6<<2)))
	if i7 != 0 {
		bW = i6
		el = i7
		em = em + 1
		goto dI
	}
	aI = aG
	goto x
cH:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw<<2)+uint32(_consts[4])))
	iV = tx
	goto cI
dz:
	tC = *(*int32)(unsafe.Add(a, uint32(v-8)))
	iW = tC & -4
	goto dA
dB:
	en = 0
	goto ay
dC:
	bU = iX
	goto dD
dE:
	i1 = int32(1) << (uint(i0) % 32)
	goto dF
aJ:
	if uint32(i9) < 2 {
		aI = aG
		goto x
	}
	Be = *(*int64)(unsafe.Add(a, uint32(ek+i8<<4)+8))
	rk = Be
	goto ax
dG:
	tE = *(*int32)(unsafe.Add(a, uint32(ek+bV<<4)))
	if tE == v {
		i8 = bV
		i9 = ej
		goto aJ
	}
	goto dH
dJ:
	tF = *(*int32)(unsafe.Add(a, uint32(ek+bW<<4)))
	if tF == v {
		i8 = bW
		i9 = el
		goto aJ
	}
	goto dK
dL:
	tO = *(*int32)(unsafe.Add(a, uint32(b)))
	tP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, tO, tP, 2, tQ)
	a = m.M
	c = m.StepsLeft
	goto d
dj:
	bY = base.I32_wrap_i64(int64(uint64(dI) >> 32))
	ja = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1 < uint32(ja) {
		goto dL
	}
	if uint32(k) <= 1 {
		goto p
	}
	if ja == 1 {
		goto dM
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+508))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	jd = 32 - tK
	je = int32(1) << (uint(jd) % 32)
	tL = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if tL != 0 {
		goto dN
	}
	ep = 0
dO:
	if uint32(jc+tJ) < uint32(int32(uint32(ep*3)>>2)) {
		J = bX
		R = bY
		S = k
		goto i
	}
	jf = 2
	if uint32(jc) < uint32(int32(uint32(ep)>>(uint(jf)%32))) {
		goto dP
	}
	jg = je
dQ:
	m.StepsLeft = c - 1
	tM = Fn1934(m, t, jg)
	a = m.M
	c = m.StepsLeft
	switch tM - 1 {
	case 0:
		goto dR
	case 1:
		goto p
	default:
		J = bX
		R = bY
		S = k
		goto i
	}
dM:
	tI = *(*int32)(unsafe.Add(a, uint32(b)+512))
	jb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = tI - jb
	J = bX
	R = bY
	S = k | jb
	goto i
dN:
	ep = je
	goto dO
dR:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	ji = 32 - jh
	jj = *(*int32)(unsafe.Add(a, uint32(b)+504))
	jk = int32(uint32(k) >> (uint(jh) % 32))
	jl = 2
	bZ = jj + jk<<(uint(jl)%32)
	jm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(jm) < uint32(jl) {
		goto dS
	}
	jo = -1
	eq = 1
	jp = bZ
	jq = jm
	jr = jk
dT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	er = 1
	*(*int32)(unsafe.Add(a, uint32(jp))) = jq | er
	js = *(*int32)(unsafe.Add(a, uint32(b)+504))
	jt = (eq + jr) & int32(int64(jo<<(uint(ji)%32))^int64(jo))
	ju = jt << 2
	es = js + ju
	jv = *(*int32)(unsafe.Add(a, uint32(es)))
	if uint32(er) < uint32(jv) {
		eq = eq + er
		jp = es
		jq = jv
		jr = jt
		goto dT
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	J = js + int32(1)<<(uint(32-tN)%32)<<2 + ju
	R = es
	S = k
	goto i
dP:
	jg = jf << (uint(jd) % 32)
	goto dQ
dS:
	if jj != 0 {
		goto dU
	}
	jn = 0
dV:
	J = bZ + jn<<2
	R = bZ
	S = k
	goto i
dU:
	jn = int32(1) << (uint(ji) % 32)
	goto dV
df:
	if jy != 0 {
		goto dW
	}
	jC = 0
dX:
	J = b0 + jC<<2
	R = b0
	S = aJ
	goto i
dW:
	jC = int32(1) << (uint(jx) % 32)
	goto dX
dY:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	tV = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ex = tV
	jO = jN << 2
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tW = *(*int32)(unsafe.Add(a, uint32(ex)))
	if uint32(jM-tW) <= 1048575 {
		goto q
	}
	jP = 4
	jQ = jO - jP
	if jQ != 0 {
		ex = ex + jP
		jO = jQ
		goto dZ
	}
	goto da
db:
	tX = *(*int32)(unsafe.Add(a, uint32(b1)+80))
	ey = tX
	jS = jR << 2
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ey)))
	if uint32(jM-tY) <= 1048575 {
		goto q
	}
	jT = 4
	jU = jS - jT
	if jU != 0 {
		ey = ey + jT
		jS = jU
		goto d0
	}
	goto dc
dd:
	m.StepsLeft = c - 1
	t0 = Fn1535(m, am, al+156)
	a = m.M
	c = m.StepsLeft
	if t0 == 0 {
		goto dY
	}
	goto de
c7:
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	jW = int32(1) << (uint(32-t6) % 32)
	t7 = m.G1
	aK = jV
	jX = jW
d1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(t8) < 2 {
		goto j
	}
	b3 = aK + jW<<2
	K = *(*int32)(unsafe.Add(a, uint32(b3)))
	if K == 0 {
		goto j
	}
	b4 = K & -1048576
	jY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jY == 0 {
		goto d2
	}
	aL = jY
d3:
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = b3
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+273)))
	if ui != 1 {
		goto j
	}
	uj = *(*int32)(unsafe.Add(a, uint32(aL)+156))
	if uj == b3 {
		goto d4
	}
	m.StepsLeft = c - 1
	Fn1413(m, aL+128, b2+12)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	j1 = jX - 1
	if j1 != 0 {
		aK = aK + 4
		jX = j1
		goto d1
	}
	goto c8
d2:
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	t9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ez)+8))))
	if t9 == 0 {
		goto j
	}
	ua = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(ua)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		eA = K
		goto aK
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+16)))
	if ub == 1 {
		goto d5
	}
d6:
	uf = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	uh = *(*int32)(unsafe.Add(a, uint32(ug<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, uf, K, uh)
	a = m.M
	c = m.StepsLeft
	jZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if jZ == 0 {
		goto j
	}
	eA = jZ
aK:
	j0 = *(*int32)(unsafe.Add(a, uint32(eA&-1048576)))
	if j0 == 0 {
		goto j
	}
	aL = j0
	goto d3
d5:
	uc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+68))
	ue = *(*int32)(unsafe.Add(a, uint32(t7+172)))
	if ud != ue {
		eA = K
		goto aK
	}
	goto d6
d4:
	*(*int32)(unsafe.Add(a, uint32(aL)+156)) = 0
	goto j
c4:
	j3 = 1
	j4 = 3
	m.StepsLeft = c - 1
	ul = Fn11042(m, gX, j3, 2, j4, j4, 268435455, 4, j3)
	a = m.M
	c = m.StepsLeft
	if ul == 0 {
		goto bZ
	}
	um = *(*int32)(unsafe.Add(a, uint32(b)+468))
	j5 = um
	goto c5
bX:
	ux = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j7 = ux
	goto bY
bU:
	uE = m.G1
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	j8 = int32(1) << (uint(32-uF) % 32)
	b6 = eD
	j9 = j8
d7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(uG) < 2 {
		goto k
	}
	b7 = b6 + j8<<2
	L = *(*int32)(unsafe.Add(a, uint32(b7)))
	if L == 0 {
		goto k
	}
	b8 = L & -1048576
	ka = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ka == 0 {
		goto d8
	}
	aM = ka
d9:
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = b7
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+273)))
	if uQ != 1 {
		goto k
	}
	uR = *(*int32)(unsafe.Add(a, uint32(aM)+156))
	if uR == b7 {
		goto ea
	}
	m.StepsLeft = c - 1
	Fn1413(m, aM+128, b5+12)
	a = m.M
	c = m.StepsLeft
k:
	kd = j9 - 1
	if kd != 0 {
		b6 = b6 + 4
		j9 = kd
		goto d7
	}
	m.StepsLeft = c - 1
	Fn1062(m, eD)
	a = m.M
	c = m.StepsLeft
	goto bV
d8:
	eE = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	uH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE)+8))))
	if uH == 0 {
		goto k
	}
	uI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(uI)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		eF = L
		goto aL
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+16)))
	if uJ == 1 {
		goto eb
	}
ec:
	uN = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	uP = *(*int32)(unsafe.Add(a, uint32(uO<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, uN, L, uP)
	a = m.M
	c = m.StepsLeft
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if kb == 0 {
		goto k
	}
	eF = kb
aL:
	kc = *(*int32)(unsafe.Add(a, uint32(eF&-1048576)))
	if kc == 0 {
		goto k
	}
	aM = kc
	goto d9
eb:
	uK = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+68))
	uM = *(*int32)(unsafe.Add(a, uint32(uE+172)))
	if uL != uM {
		eF = L
		goto aL
	}
	goto ec
ea:
	*(*int32)(unsafe.Add(a, uint32(aM)+156)) = 0
	goto k
bz:
	kf = 589826
	goto bA
l:
	AK = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn6684(m, AK)
	a = m.M
	c = m.StepsLeft
	AL = *(*int32)(unsafe.Add(a, uint32(b)+480))
	AM = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AM
	z = 0
	goto c
H:
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+520))
	Af = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+536))
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+552))
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+572))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Al
	Am = *(*int32)(unsafe.Add(a, uint32(b)+584))
	An = *(*int32)(unsafe.Add(a, uint32(b)+588))
	*(*int32)(unsafe.Add(a, uint32(Am))) = An
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+600))
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+620))
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = Ar
	qH = 0
	if dA == qH {
		z = qH
		goto c
	}
	As = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if As != 1 {
		goto aM
	}
	qI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if qI == 0 {
		goto aM
	}
	At = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = At
	qJ = qI * 12
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Au = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.StepsLeft = c - 1
	Fn1062(m, Au)
	a = m.M
	c = m.StepsLeft
	qK = 12
	qL = qJ - qK
	if qL != 0 {
		gv = gv + qK
		qJ = qL
		goto ed
	}
aM:
	qM = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = qM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = qM
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Av)
	qN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = f + 16
	if qN != gw {
		goto ee
	}
ef:
	Aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Aw
	Ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Ax
	qO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qP = d + 16
	if qO == qP {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = qO
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qP
aN:
	Az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Az
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = qU
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = qU
	BV = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = BW
	qV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if qV != 4 {
		goto eh
	}
ei:
	AA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = AA
	AB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = AB
	qW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if qW == 4 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = qW
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 4
aO:
	gx = *(*int32)(unsafe.Add(a, uint32(f)+64))
	qY = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if qY != 0 {
		goto ek
	}
	gz = gx
el:
	gA = f + 76
	if gA != gz {
		goto em
	}
en:
	AH = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = AH
	AI = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = AI
	q1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	q2 = d + 76
	if q1 == q2 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = q2
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 17179869184
aP:
	z = 1
	goto c
ag:
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ad
	dA = gu
	goto H
I:
	gu = 0
	goto ag
ah:
	gt = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = H
	if H != 0 {
		goto ep
	}
	qG = 0
eq:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = qG
	if gt != 0 {
		goto er
	}
es:
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+648))
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = Ab
	goto I
bB:
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uZ == 0 {
		goto f
	}
	kg = b + 408
	ao = b + 8
	b9 = 0
et:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = 8 - b9
	kh = b + 632
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u0 != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	z7 = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn6684(m, z7)
	a = m.M
	c = m.StepsLeft
	z = 0
	goto c
ew:
	vb = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if vb != 0 {
		goto ex
	}
ey:
	mv = 0
	m.StepsLeft = c - 1
	wV = Fn6009(m, b, l1)
	a = m.M
	c = m.StepsLeft
	if wV == mv {
		z = mv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = D + 12
	wW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b + 620
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = wW
	bd = D + 52
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bd
	bA = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	wX = *(*int32)(unsafe.Add(a, uint32(D)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = wX
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = b + 600
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = D + 48
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 2
	wY = *(*int32)(unsafe.Add(a, uint32(D)+48))
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = b + 572
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = wY
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = b + 584
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b + 552
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = b + 536
	mw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if mw != 0 {
		goto ez
	}
eA:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ns == 0 {
		goto aQ
	}
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	nt = int32(4) << (uint(32-yz) % 32)
	if nt == 0 {
		goto aQ
	}
	base.MemoryFill(m, ns, int32(0), nt)
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = 0
	yA = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if yA == 0 {
		goto eB
	}
	rt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = rt
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = rt
	yB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if yB == 0 {
		goto C
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = nv + nw
	if uint32(nw) <= 7 {
		goto C
	}
	e = b + 484
	bk = 8
	nx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(nx) <= uint32(ny) {
		goto eC
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if aP == 0 {
		goto ev
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if km != 0 {
		goto eD
	}
eE:
	va = *(*int32)(unsafe.Add(a, uint32(b)+632))
	kn = va + b9
	if uint32(kn) < 8 {
		b9 = kn
		goto et
	}
	goto ew
eF:
	m.StepsLeft = c - 1
	Fn1062(m, cd)
	a = m.M
	c = m.StepsLeft
	aP = 0
	goto J
eG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aN == 0 {
		goto eH
	}
	ki = d + 4
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb == 0 {
		goto aR
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(ki)))
	eG = u1 + cb*12
	eH = *(*int32)(unsafe.Add(a, uint32(eG-4)))
	kj = eG - 8
	aO = *(*int32)(unsafe.Add(a, uint32(kj)))
	if uint32(eH) < uint32(aO) {
		goto eG
	}
	if aO == eH {
		goto aR
	}
	kk = eH - aO
	if uint32(kk) < uint32(ca) {
		goto eI
	}
	cc = ca
eJ:
	*(*int32)(unsafe.Add(a, uint32(kj))) = cc + aO
	u2 = *(*int32)(unsafe.Add(a, uint32(eG-12)))
	u3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u3 + cc
	*(*int32)(unsafe.Add(a, uint32(kh))) = cc
	aP = u2 + aO
	goto J
aR:
	m.StepsLeft = c - 1
	cd = Fn1061(m, aN)
	a = m.M
	c = m.StepsLeft
	if cd == 0 {
		goto eK
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u4 == cb {
		goto eL
	}
	kl = cb
eM:
	u7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = u7 + kl*12
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = aN
	if uint32(aN) < uint32(ca) {
		goto eN
	}
	ce = ca
eO:
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(eI))) = cd
	u8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u8 + 1
	u9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u9 + ce
	*(*int32)(unsafe.Add(a, uint32(kh))) = ce
	aP = cd
	goto J
eI:
	cc = kk
	goto eJ
eK:
	aP = 0
	goto J
eL:
	m.StepsLeft = c - 1
	u5 = Fn2399(m, ki)
	a = m.M
	c = m.StepsLeft
	if u5 == 0 {
		goto eF
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kl = u6
	goto eM
eN:
	ce = aN
	goto eO
eD:
	base.MemoryCopy(m, aP, b+480+b9, km)
	goto eE
eP:
	z6 = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn6684(m, z6)
	a = m.M
	c = m.StepsLeft
	z = 0
	goto c
eQ:
	z5 = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn6684(m, z5)
	a = m.M
	c = m.StepsLeft
	z = 0
	goto c
ex:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = -279275953455104
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vc == 0 {
		goto g
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if vd == 0 {
		goto f
	}
	cf = 0
eR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = 8 - cf
	ko = b + 632
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ve != 0 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	Bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+468)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Bj
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vp == 0 {
		goto g
	}
	vq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if vq == 0 {
		goto f
	}
	cl = 0
eU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = 8 - cl
	kv = b + 632
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if vr != 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if aS == 0 {
		goto eP
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if kt != 0 {
		goto eW
	}
eX:
	vo = *(*int32)(unsafe.Add(a, uint32(b)+632))
	ku = vo + cf
	if uint32(ku) < 8 {
		cf = ku
		goto eR
	}
	goto eT
eY:
	m.StepsLeft = c - 1
	Fn1062(m, cj)
	a = m.M
	c = m.StepsLeft
	aS = 0
	goto K
eZ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aQ == 0 {
		goto e0
	}
	kp = d + 4
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ch == 0 {
		goto aS
	}
	vf = *(*int32)(unsafe.Add(a, uint32(kp)))
	eJ = vf + ch*12
	eK = *(*int32)(unsafe.Add(a, uint32(eJ-4)))
	kq = eJ - 8
	aR = *(*int32)(unsafe.Add(a, uint32(kq)))
	if uint32(eK) < uint32(aR) {
		goto eZ
	}
	if aR == eK {
		goto aS
	}
	kr = eK - aR
	if uint32(kr) < uint32(cg) {
		goto e1
	}
	ci = cg
e2:
	*(*int32)(unsafe.Add(a, uint32(kq))) = ci + aR
	vg = *(*int32)(unsafe.Add(a, uint32(eJ-12)))
	vh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = vh + ci
	*(*int32)(unsafe.Add(a, uint32(ko))) = ci
	aS = vg + aR
	goto K
aS:
	m.StepsLeft = c - 1
	cj = Fn1061(m, aQ)
	a = m.M
	c = m.StepsLeft
	if cj == 0 {
		goto e3
	}
	vi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if vi == ch {
		goto e4
	}
	ks = ch
e5:
	vl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eL = vl + ks*12
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = aQ
	if uint32(aQ) < uint32(cg) {
		goto e6
	}
	ck = cg
e7:
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(eL))) = cj
	vm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = vm + 1
	vn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = vn + ck
	*(*int32)(unsafe.Add(a, uint32(ko))) = ck
	aS = cj
	goto K
e1:
	ci = kr
	goto e2
e3:
	aS = 0
	goto K
e4:
	m.StepsLeft = c - 1
	vj = Fn2399(m, kp)
	a = m.M
	c = m.StepsLeft
	if vj == 0 {
		goto eY
	}
	vk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ks = vk
	goto e5
e6:
	ck = aQ
	goto e7
eW:
	base.MemoryCopy(m, aS, b+480+cf, kt)
	goto eX
e8:
	eP = *(*int32)(unsafe.Add(a, uint32(b)))
	kC = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = b + 480
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	kD = eP + 12
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = kC
	kE = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if kE != 0 {
		goto e9
	}
	mt = kC
	mu = kD
fa:
	*(*int32)(unsafe.Add(a, uint32(mu))) = mt
	goto ey
L:
	if aV == 0 {
		goto eQ
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if kA != 0 {
		goto fb
	}
fc:
	vB = *(*int32)(unsafe.Add(a, uint32(b)+632))
	kB = vB + cl
	if uint32(kB) < 8 {
		cl = kB
		goto eU
	}
	goto e8
fd:
	m.StepsLeft = c - 1
	Fn1062(m, cp)
	a = m.M
	c = m.StepsLeft
	aV = 0
	goto L
fe:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aT == 0 {
		goto ff
	}
	kw = d + 4
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn == 0 {
		goto aT
	}
	vs = *(*int32)(unsafe.Add(a, uint32(kw)))
	eM = vs + cn*12
	eN = *(*int32)(unsafe.Add(a, uint32(eM-4)))
	kx = eM - 8
	aU = *(*int32)(unsafe.Add(a, uint32(kx)))
	if uint32(eN) < uint32(aU) {
		goto fe
	}
	if aU == eN {
		goto aT
	}
	ky = eN - aU
	if uint32(ky) < uint32(cm) {
		goto fg
	}
	co = cm
fh:
	*(*int32)(unsafe.Add(a, uint32(kx))) = co + aU
	vt = *(*int32)(unsafe.Add(a, uint32(eM-12)))
	vu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = vu + co
	*(*int32)(unsafe.Add(a, uint32(kv))) = co
	aV = vt + aU
	goto L
aT:
	m.StepsLeft = c - 1
	cp = Fn1061(m, aT)
	a = m.M
	c = m.StepsLeft
	if cp == 0 {
		goto fi
	}
	vv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if vv == cn {
		goto fj
	}
	kz = cn
fk:
	vy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = vy + kz*12
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = aT
	if uint32(aT) < uint32(cm) {
		goto fl
	}
	cq = cm
fm:
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(eO))) = cp
	vz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = vz + 1
	vA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = vA + cq
	*(*int32)(unsafe.Add(a, uint32(kv))) = cq
	aV = cp
	goto L
fg:
	co = ky
	goto fh
fi:
	aV = 0
	goto L
fj:
	m.StepsLeft = c - 1
	vw = Fn2399(m, kw)
	a = m.M
	c = m.StepsLeft
	if vw == 0 {
		goto fd
	}
	vx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kz = vx
	goto fk
fl:
	cq = aT
	goto fm
fb:
	base.MemoryCopy(m, aV, b+480+cl, kA)
	goto fc
e9:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+464))
	eQ = kF
fn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eR
	kG = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if eR != 0 {
		goto fo
	}
	l = -2
fp:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if eT == eS {
		goto fq
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	eU = int32(uint32(l) >> (uint(kK) % 32))
	kL = 2
	eV = eT + eU<<(uint(kL)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = eV
	kM = 32 - kK
	kN = eT + int32(1)<<(uint(kM)%32)<<(uint(kL)%32) + eU<<3
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(eV)))
	if kO == 0 {
		goto fr
	}
	if l == kO&-2 {
		goto fs
	}
	k8 = kM
ft:
	k9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+552)) = uint8(k9)
	la = -1
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	lb = eU
	e2 = eV
	e3 = 1
	lc = k9
	gI = Bp
fu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ld = b + 552
	if lc != 0 {
		e4 = ld
		dJ = gI
		e5 = 1
		goto aU
	}
	le = *(*int32)(unsafe.Add(a, uint32(e2)))
	if le == 1 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = le | 1
	e4 = b + 584
	dJ = gI
	e5 = 0
aU:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	e7 = (lb + e3) & int32(int64(la<<(uint(k8)%32))^int64(la))
	e8 = e6 + e7<<2
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = e8
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	if e6 != 0 {
		goto fw
	}
	lf = 0
fx:
	lg = e6 + lf<<2 + e7<<3
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(e8)))
	if lh == 0 {
		ff = e4
		goto ai
	}
	if lh&-2 != l {
		goto aj
	}
	li = b + 584
	x = *(*int32)(unsafe.Add(a, uint32(lg)))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if x == lj {
		ff = li
		goto ai
	}
	lk = 0
	if base.B2i32(x == lk)|base.B2i32(lj == lk) != 0 {
		goto aj
	}
	aZ = 0
	ll = x & -1048576
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	if lm == aZ {
		goto fy
	}
	vT = *(*int32)(unsafe.Add(a, uint32(x-8)))
	ln = vT & 3
fz:
	if ln != 0 {
		goto aV
	}
	vU = *(*int32)(unsafe.Add(a, uint32(x)))
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(vU)+4)))
	if vV&16 == 0 {
		goto aV
	}
	vW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	rn = *(*int64)(unsafe.Add(a, uint32(vW-8)))
	if 1 < uint64(rn) {
		ro = rn
		goto aW
	}
	fe = 0
aX:
	if fe == 0 {
		goto aj
	}
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	m.StepsLeft = c - 1
	v2 = Fn1423(m, v1, b+632)
	a = m.M
	c = m.StepsLeft
	if v2 == 0 {
		goto D
	}
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if Bs == Bt {
		ff = li
		goto ai
	}
aj:
	lb = e7
	e2 = e8
	e3 = e3 + 1
	lc = e5
	gI = dJ
	goto fu
fA:
	wT = *(*int32)(unsafe.Add(a, uint32(b)+480))
	wU = *(*int32)(unsafe.Add(a, uint32(b)+484))
	mt = wU
	mu = wT
	goto fa
fo:
	m.StepsLeft = c - 1
	vC = Fn1423(m, eR, b+632)
	a = m.M
	c = m.StepsLeft
	if vC == 0 {
		goto l
	}
	kH = -2
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	kI = base.I32_wrap_i64(Bk) * -1640531527
	if uint32(kI) <= 1 {
		goto fB
	}
	kJ = kI & kH
fC:
	l = kJ
	goto fp
fB:
	kJ = kH
	goto fC
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = -279271658487808
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wg == 0 {
		goto g
	}
	wh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if wh == 0 {
		goto f
	}
	cx = 0
fD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cy = 8 - cx
	l7 = b + 600
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if wi != 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = kG
	goto aY
ak:
	if l == 0 {
		goto l
	}
	if a2 == 0 {
		goto fG
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if v7 == 1 {
		goto fH
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+424))
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	lP = 32 - wa
	lQ = int32(1) << (uint(lP) % 32)
	wb = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if wb != 0 {
		goto fI
	}
	fp = 0
fJ:
	if uint32(lO+v9) < uint32(int32(uint32(fp*3)>>2)) {
		T = a2
		ap = a3
		aq = l
		goto y
	}
	lR = 2
	if uint32(lO) < uint32(int32(uint32(fp)>>(uint(lR)%32))) {
		goto fK
	}
	lS = lQ
fL:
	m.StepsLeft = c - 1
	wc = Fn2608(m, kg, lS)
	a = m.M
	c = m.StepsLeft
	if wc == 2 {
		goto l
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	lU = 32 - lT
	fq = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fr = int32(uint32(l) >> (uint(lT) % 32))
	lV = 2
	fs = fq + fr<<(uint(lV)%32)
	lW = *(*int32)(unsafe.Add(a, uint32(fs)))
	if uint32(lW) < uint32(lV) {
		goto fM
	}
	lY = -1
	ft = 1
	lZ = fs
	l3 = fr
	l4 = lW
fN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fu = 1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 | fu
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fv = (ft + l3) & int32(int64(lY<<(uint(lU)%32))^int64(lY))
	fw = l5 + fv<<2
	l6 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if uint32(fu) < uint32(l6) {
		ft = ft + fu
		lZ = fw
		l3 = fv
		l4 = l6
		goto fN
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	T = l5 + int32(1)<<(uint(32-wd)%32)<<2 + fv<<3
	ap = fw
	aq = l
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	we = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(T))) = we
	wf = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = wf + 1
	goto aY
fq:
	a2 = eS
	a3 = 0
	goto ak
al:
	fg = base.I32_wrap_i64(int64(uint64(dK) >> 32))
	fh = base.I32_wrap_i64(dK)
	if fh == 0 {
		a2 = eS
		a3 = fg
		goto ak
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 2 <= uint32(v3) {
		goto fF
	}
	a2 = fh
	a3 = fg
	goto ak
fr:
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	dK = Bl
	goto al
aZ:
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	dK = Bv
	goto al
fs:
	w = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if w == kP {
		goto aZ
	}
	kQ = 0
	if base.B2i32(w == kQ)|base.B2i32(kP == kQ) != 0 {
		goto a0
	}
	aW = 0
	kR = w & -1048576
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	if kS == aW {
		goto fO
	}
	vF = *(*int32)(unsafe.Add(a, uint32(w-8)))
	kT = vF & 3
fP:
	if kT != 0 {
		goto a1
	}
	vG = *(*int32)(unsafe.Add(a, uint32(w)))
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(vG)+4)))
	if vH&16 == 0 {
		goto a1
	}
	vI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	rl = *(*int64)(unsafe.Add(a, uint32(vI-8)))
	if 1 < uint64(rl) {
		rm = rl
		goto a2
	}
	e1 = 0
a3:
	if e1 == 0 {
		goto a0
	}
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	vN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	m.StepsLeft = c - 1
	vO = Fn1423(m, vN, b+632)
	a = m.M
	c = m.StepsLeft
	if vO == 0 {
		goto D
	}
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if Bn == Bo {
		goto aZ
	}
a0:
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	k8 = 32 - vP
	goto ft
z:
	e1 = aY
	goto a3
a2:
	*(*int64)(unsafe.Add(a, uint32(b+600))) = rm
	aY = 1
	goto z
a1:
	if kS != 0 {
		goto fQ
	}
	kU = kR + 32
fR:
	eW = *(*int32)(unsafe.Add(a, uint32(kU)))
	vK = *(*int32)(unsafe.Add(a, uint32(eW)+1724))
	if vK == 0 {
		goto fS
	}
	aX = *(*int32)(unsafe.Add(a, uint32(eW)+1720))
	kV = -2
	kW = w * -480352335
	if uint32(kW) <= 1 {
		goto fT
	}
	cr = kW & kV
fU:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+1712)))
	cs = int32(uint32(cr) >> (uint(kX) % 32))
	eX = *(*int32)(unsafe.Add(a, uint32(aX+cs<<2)))
	if eX == 0 {
		aY = aW
		goto z
	}
	kY = 32 - kX
	if aX != 0 {
		goto fV
	}
	kZ = 0
fW:
	eY = aX + kZ<<2
	if cr == eX&-2 {
		goto fX
	}
fY:
	k0 = -1
	k1 = int32(int64(k0<<(uint(kY)%32)) ^ int64(k0))
	k2 = k1 & (cs + 1)
	k3 = *(*int32)(unsafe.Add(a, uint32(aX+k2<<2)))
	if k3 == 0 {
		aY = aW
		goto z
	}
	ct = k2
	eZ = k3
	e0 = 2
fZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cr == eZ&-2 {
		goto f0
	}
f1:
	k4 = (ct + e0) & k1
	k5 = *(*int32)(unsafe.Add(a, uint32(aX+k4<<2)))
	if k5 != 0 {
		ct = k4
		eZ = k5
		e0 = e0 + 1
		goto fZ
	}
	aY = aW
	goto z
fO:
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD<<2)+uint32(_consts[4])))
	kT = vE
	goto fP
fQ:
	vJ = *(*int32)(unsafe.Add(a, uint32(w-8)))
	kU = vJ & -4
	goto fR
fS:
	e1 = 0
	goto a3
fT:
	cr = kV
	goto fU
fV:
	kZ = int32(1) << (uint(kY) % 32)
	goto fW
a4:
	if uint32(k7) < 2 {
		aY = aW
		goto z
	}
	Bm = *(*int64)(unsafe.Add(a, uint32(eY+k6<<4)+8))
	rm = Bm
	goto a2
fX:
	vL = *(*int32)(unsafe.Add(a, uint32(eY+cs<<4)))
	if vL == w {
		k6 = cs
		k7 = eX
		goto a4
	}
	goto fY
f0:
	vM = *(*int32)(unsafe.Add(a, uint32(eY+ct<<4)))
	if vM == w {
		k6 = ct
		k7 = eZ
		goto a4
	}
	goto f1
f2:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dJ
	Bu = *(*int64)(unsafe.Add(a, uint32(ff)))
	dK = Bu
	goto al
fv:
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	e4 = ld
	dJ = Bq
	e5 = 1
	goto aU
fw:
	lf = int32(1) << (uint(32-vQ) % 32)
	goto fx
ai:
	goto f2
A:
	fe = a1
	goto aX
aW:
	*(*int64)(unsafe.Add(a, uint32(b+600))) = ro
	a1 = 1
	goto A
aV:
	if lm != 0 {
		goto f3
	}
	lo = ll + 32
f4:
	e9 = *(*int32)(unsafe.Add(a, uint32(lo)))
	vY = *(*int32)(unsafe.Add(a, uint32(e9)+1724))
	if vY == 0 {
		goto f5
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e9)+1720))
	lp = -2
	lq = x * -480352335
	if uint32(lq) <= 1 {
		goto f6
	}
	cu = lq & lp
f7:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+1712)))
	cv = int32(uint32(cu) >> (uint(lr) % 32))
	fa = *(*int32)(unsafe.Add(a, uint32(a0+cv<<2)))
	if fa == 0 {
		a1 = aZ
		goto A
	}
	ls = 32 - lr
	if a0 != 0 {
		goto f8
	}
	lt = 0
f9:
	fb = a0 + lt<<2
	if cu == fa&-2 {
		goto ga
	}
gb:
	lu = -1
	lv = int32(int64(lu<<(uint(ls)%32)) ^ int64(lu))
	lw = lv & (cv + 1)
	lx = *(*int32)(unsafe.Add(a, uint32(a0+lw<<2)))
	if lx == 0 {
		a1 = aZ
		goto A
	}
	cw = lw
	fc = lx
	fd = 2
gc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cu == fc&-2 {
		goto gd
	}
ge:
	ly = (cw + fd) & lv
	lz = *(*int32)(unsafe.Add(a, uint32(a0+ly<<2)))
	if lz != 0 {
		cw = ly
		fc = lz
		fd = fd + 1
		goto gc
	}
	a1 = aZ
	goto A
fy:
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	vS = *(*int32)(unsafe.Add(a, uint32(vR<<2)+uint32(_consts[4])))
	ln = vS
	goto fz
f3:
	vX = *(*int32)(unsafe.Add(a, uint32(x-8)))
	lo = vX & -4
	goto f4
f5:
	fe = 0
	goto aX
f6:
	cu = lp
	goto f7
f8:
	lt = int32(1) << (uint(ls) % 32)
	goto f9
a5:
	if uint32(lB) < 2 {
		a1 = aZ
		goto A
	}
	Br = *(*int64)(unsafe.Add(a, uint32(fb+lA<<4)+8))
	ro = Br
	goto aW
ga:
	vZ = *(*int32)(unsafe.Add(a, uint32(fb+cv<<4)))
	if vZ == x {
		lA = cv
		lB = fa
		goto a5
	}
	goto gb
gd:
	v0 = *(*int32)(unsafe.Add(a, uint32(fb+cw<<4)))
	if v0 == x {
		lA = cw
		lB = fc
		goto a5
	}
	goto ge
fG:
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	m.StepsLeft = c - 1
	v5 = Fn2608(m, kg, int32(1)<<(uint(32-v4)%32))
	a = m.M
	c = m.StepsLeft
	if v5 == 2 {
		goto l
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	lD = 32 - lC
	fi = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fj = int32(uint32(l) >> (uint(lC) % 32))
	lE = 2
	fk = fi + fj<<(uint(lE)%32)
	lF = *(*int32)(unsafe.Add(a, uint32(fk)))
	if uint32(lF) < uint32(lE) {
		goto gf
	}
	lH = -1
	fl = 1
	lI = fk
	lJ = fj
	lK = lF
gg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK | fm
	lL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fn = (fl + lJ) & int32(int64(lH<<(uint(lD)%32))^int64(lH))
	fo = lL + fn<<2
	lM = *(*int32)(unsafe.Add(a, uint32(fo)))
	if uint32(fm) < uint32(lM) {
		fl = fl + fm
		lI = fo
		lJ = fn
		lK = lM
		goto gg
	}
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	T = lL + int32(1)<<(uint(32-v6)%32)<<2 + fn<<3
	ap = fo
	aq = l
	goto y
gf:
	if fi != 0 {
		goto gh
	}
	lG = 0
gi:
	T = fi + lG<<2 + fj<<3
	ap = fk
	aq = l
	goto y
gh:
	lG = int32(1) << (uint(lD) % 32)
	goto gi
fH:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	lN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = v8 - lN
	T = a2
	ap = a3
	aq = l | lN
	goto y
fI:
	fp = lQ
	goto fJ
fK:
	lS = lR << (uint(lP) % 32)
	goto fL
fM:
	if fq != 0 {
		goto gj
	}
	lX = 0
gk:
	T = fq + lX<<2 + fr<<3
	ap = fs
	aq = l
	goto y
gj:
	lX = int32(1) << (uint(lU) % 32)
	goto gk
gl:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 0
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wt == 0 {
		goto g
	}
	wu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if wu == 0 {
		goto f
	}
	cD = 0
gm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = 8 - cD
	me = b + 600
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if wv != 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if a6 == 0 {
		goto l
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if mc != 0 {
		goto gp
	}
gq:
	ws = *(*int32)(unsafe.Add(a, uint32(b)+600))
	md = ws + cx
	if uint32(md) < 8 {
		cx = md
		goto fD
	}
	goto gl
gr:
	m.StepsLeft = c - 1
	Fn1062(m, cB)
	a = m.M
	c = m.StepsLeft
	a6 = 0
	goto M
gs:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if a4 == 0 {
		goto gt
	}
	l8 = d + 4
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cz == 0 {
		goto a6
	}
	wj = *(*int32)(unsafe.Add(a, uint32(l8)))
	fx = wj + cz*12
	fy = *(*int32)(unsafe.Add(a, uint32(fx-4)))
	l9 = fx - 8
	a5 = *(*int32)(unsafe.Add(a, uint32(l9)))
	if uint32(fy) < uint32(a5) {
		goto gs
	}
	if a5 == fy {
		goto a6
	}
	ma = fy - a5
	if uint32(ma) < uint32(cy) {
		goto gu
	}
	cA = cy
gv:
	*(*int32)(unsafe.Add(a, uint32(l9))) = cA + a5
	wk = *(*int32)(unsafe.Add(a, uint32(fx-12)))
	wl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = wl + cA
	*(*int32)(unsafe.Add(a, uint32(l7))) = cA
	a6 = wk + a5
	goto M
a6:
	m.StepsLeft = c - 1
	cB = Fn1061(m, a4)
	a = m.M
	c = m.StepsLeft
	if cB == 0 {
		goto gw
	}
	wm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if wm == cz {
		goto gx
	}
	mb = cz
gy:
	wp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = wp + mb*12
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = a4
	if uint32(a4) < uint32(cy) {
		goto gz
	}
	cC = cy
gA:
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(fz))) = cB
	wq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = wq + 1
	wr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = wr + cC
	*(*int32)(unsafe.Add(a, uint32(l7))) = cC
	a6 = cB
	goto M
gu:
	cA = ma
	goto gv
gw:
	a6 = 0
	goto M
gx:
	m.StepsLeft = c - 1
	wn = Fn2399(m, l8)
	a = m.M
	c = m.StepsLeft
	if wn == 0 {
		goto gr
	}
	wo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mb = wo
	goto gy
gz:
	cC = a4
	goto gA
gp:
	base.MemoryCopy(m, a6, b+632+cx, mc)
	goto gq
gB:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 0
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wG == 0 {
		goto g
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if wH == 0 {
		goto f
	}
	cJ = 0
gC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cK = 8 - cJ
	ml = b + 600
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if wI != 0 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if a9 == 0 {
		goto l
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if mj != 0 {
		goto gE
	}
gF:
	wF = *(*int32)(unsafe.Add(a, uint32(b)+600))
	mk = wF + cD
	if uint32(mk) < 8 {
		cD = mk
		goto gm
	}
	goto gB
gG:
	m.StepsLeft = c - 1
	Fn1062(m, cH)
	a = m.M
	c = m.StepsLeft
	a9 = 0
	goto N
gH:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if a7 == 0 {
		goto gI
	}
	mf = d + 4
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 0 {
		goto a7
	}
	ww = *(*int32)(unsafe.Add(a, uint32(mf)))
	fA = ww + cF*12
	fB = *(*int32)(unsafe.Add(a, uint32(fA-4)))
	mg = fA - 8
	a8 = *(*int32)(unsafe.Add(a, uint32(mg)))
	if uint32(fB) < uint32(a8) {
		goto gH
	}
	if a8 == fB {
		goto a7
	}
	mh = fB - a8
	if uint32(mh) < uint32(cE) {
		goto gJ
	}
	cG = cE
gK:
	*(*int32)(unsafe.Add(a, uint32(mg))) = cG + a8
	wx = *(*int32)(unsafe.Add(a, uint32(fA-12)))
	wy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = wy + cG
	*(*int32)(unsafe.Add(a, uint32(me))) = cG
	a9 = wx + a8
	goto N
a7:
	m.StepsLeft = c - 1
	cH = Fn1061(m, a7)
	a = m.M
	c = m.StepsLeft
	if cH == 0 {
		goto gL
	}
	wz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if wz == cF {
		goto gM
	}
	mi = cF
gN:
	wC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fC = wC + mi*12
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = a7
	if uint32(a7) < uint32(cE) {
		goto gO
	}
	cI = cE
gP:
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(fC))) = cH
	wD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = wD + 1
	wE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = wE + cI
	*(*int32)(unsafe.Add(a, uint32(me))) = cI
	a9 = cH
	goto N
gJ:
	cG = mh
	goto gK
gL:
	a9 = 0
	goto N
gM:
	m.StepsLeft = c - 1
	wA = Fn2399(m, mf)
	a = m.M
	c = m.StepsLeft
	if wA == 0 {
		goto gG
	}
	wB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mi = wB
	goto gN
gO:
	cI = a7
	goto gP
gE:
	base.MemoryCopy(m, a9, b+632+cD, mj)
	goto gF
gQ:
	ms = eQ + 4
	if ms != kF+kE<<2 {
		eQ = ms
		goto fn
	}
	goto fA
O:
	if bc == 0 {
		goto l
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if mq != 0 {
		goto gR
	}
gS:
	wS = *(*int32)(unsafe.Add(a, uint32(b)+600))
	mr = wS + cJ
	if uint32(mr) < 8 {
		cJ = mr
		goto gC
	}
	goto gQ
gT:
	m.StepsLeft = c - 1
	Fn1062(m, cN)
	a = m.M
	c = m.StepsLeft
	bc = 0
	goto O
gU:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ba == 0 {
		goto gV
	}
	mm = d + 4
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cL == 0 {
		goto a8
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(mm)))
	fD = wJ + cL*12
	fE = *(*int32)(unsafe.Add(a, uint32(fD-4)))
	mn = fD - 8
	bb = *(*int32)(unsafe.Add(a, uint32(mn)))
	if uint32(fE) < uint32(bb) {
		goto gU
	}
	if bb == fE {
		goto a8
	}
	mo = fE - bb
	if uint32(mo) < uint32(cK) {
		goto gW
	}
	cM = cK
gX:
	*(*int32)(unsafe.Add(a, uint32(mn))) = cM + bb
	wK = *(*int32)(unsafe.Add(a, uint32(fD-12)))
	wL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = wL + cM
	*(*int32)(unsafe.Add(a, uint32(ml))) = cM
	bc = wK + bb
	goto O
a8:
	m.StepsLeft = c - 1
	cN = Fn1061(m, ba)
	a = m.M
	c = m.StepsLeft
	if cN == 0 {
		goto gY
	}
	wM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if wM == cL {
		goto gZ
	}
	mp = cL
g0:
	wP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = wP + mp*12
	*(*int32)(unsafe.Add(a, uint32(fF)+8)) = ba
	if uint32(ba) < uint32(cK) {
		goto g1
	}
	cO = cK
g2:
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(fF))) = cN
	wQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = wQ + 1
	wR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = wR + cO
	*(*int32)(unsafe.Add(a, uint32(ml))) = cO
	bc = cN
	goto O
gW:
	cM = mo
	goto gX
gY:
	bc = 0
	goto O
gZ:
	m.StepsLeft = c - 1
	wN = Fn2399(m, mm)
	a = m.M
	c = m.StepsLeft
	if wN == 0 {
		goto gT
	}
	wO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mp = wO
	goto g0
g1:
	cO = ba
	goto g2
gR:
	base.MemoryCopy(m, bc, b+632+cJ, mq)
	goto gS
ez:
	fG = b + 580
	h = b + 592
	cP = b + 608
	cQ = b + 628
	mx = b + 488
	my = mw
g3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mz != 0 {
		goto g4
	}
	goto a
a9:
	if fX != 0 {
		my = fX
		goto g3
	}
	goto eA
m:
	yy = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fX = yy
	goto a9
g5:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Bw = *(*int64)(unsafe.Add(a, uint32(wZ+mz<<3-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+628)) = uint32(Bw)
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mA = w0 + my<<2 - 4
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	if mB != 0 {
		goto g6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = -281393372332032
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if yl == 0 {
		goto g
	}
	ym = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ym == 0 {
		goto f
	}
	cR = 0
g7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if yn == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bh == 0 {
		goto f
	}
	cS = 8 - cR
	cT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cT != 0 {
		goto g8
	}
g9:
	m.StepsLeft = c - 1
	cU = Fn1061(m, bh)
	a = m.M
	c = m.StepsLeft
	if cU == 0 {
		goto am
	}
	yp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if yp == cT {
		goto ha
	}
	nk = cT
hb:
	yt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fW = yt + nk*12
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = bh
	if uint32(bh) < uint32(cS) {
		goto hc
	}
	c2 = cS
hd:
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(fW))) = cU
	yu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = yu + 1
	yv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = yv + c2
	c4 = c2
	nn = cU
he:
	if c4 != 0 {
		goto hf
	}
hg:
	no = cR + c4
	if uint32(no) < 8 {
		cR = no
		goto g7
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if np == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = np - 1
	nq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if nq == 0 {
		goto a
	}
	nr = nq - 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nr
	fX = nr
	goto a9
g6:
	*(*int32)(unsafe.Add(a, uint32(mA))) = mB - 1
	w1 = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	w2 = Fn1120(m, w1, cQ, b+632)
	a = m.M
	c = m.StepsLeft
	if w2 == 0 {
		goto b
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	switch w3 - 9 {
	case 0:
		goto ba
	case 1:
		goto hh
	default:
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+628))
	xa = *(*int32)(unsafe.Add(a, uint32(mE)))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	if xc == 25488168 {
		goto ba
	}
	E = mE
hi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mF = *(*int32)(unsafe.Add(a, uint32(E)))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+4)))
	if xd&48 != 0 {
		goto hj
	}
	mG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	xe = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	if xe != 25437567 {
		goto hk
	}
	xf = *(*int32)(unsafe.Add(a, uint32(E&-1048576)+4))
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+672))
	xh = *(*int32)(unsafe.Add(a, uint32(mF)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	if xg == xi {
		goto hl
	}
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+9)))
	if xj != 0 {
		U = 0
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if n == 0 {
		U = n
		goto r
	}
	fJ = n & -1048576
	xk = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if xk != 0 {
		U = n
		goto r
	}
	mH = fJ - -64
	xl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mH+int32(uint32(n)>>6)&16380-256)))))
	mI = int32(uint32(n) >> 3)
	if int32(uint32(xl)>>(uint(mI)%32))&1 != 0 {
		U = n
		goto r
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(fJ)+32))
	xm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mJ)+8))))
	if xm != 0 {
		goto hm
	}
	xn = *(*int32)(unsafe.Add(a, uint32(mJ)+12))
	if xn == 1 {
		U = n
		goto r
	}
	mK = 1
	mL = mI&131071 + mK
	xo = 0
	xp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mH+int32(uint32(mL)>>3)&32764-256)))))
	if int32(uint32(xp)>>(uint(mL)%32))&mK == xo {
		U = n
		goto r
	}
	m.StepsLeft = c - 1
	Fn3593(m, n)
	a = m.M
	c = m.StepsLeft
	U = n
r:
	F = U
P:
	if F != 0 {
		goto hn
	}
ho:
	if F == 0 {
		goto bb
	}
	xq = *(*int32)(unsafe.Add(a, uint32(F)))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	if xs != 25488168 {
		goto bb
	}
ba:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if fK == 0 {
		goto a
	}
	xt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Bz = *(*int64)(unsafe.Add(a, uint32(xt+fK<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fK - 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Bz
	m.StepsLeft = c - 1
	xu = Fn6009(m, b, cP)
	a = m.M
	c = m.StepsLeft
	if xu != 0 {
		goto m
	}
b:
	dA = 0
	goto H
bb:
	xv = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if xv == 15 {
		goto hp
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if fO == 0 {
		goto a
	}
	xG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	V = *(*int32)(unsafe.Add(a, uint32(xG+fO<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fO - 1
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = V
	mQ = V & 7
	if mQ == 0 {
		dL = base.I64_extend_i32_u(V) | -489626271744
		goto an
	}
	mR = 1
	if V&mR != 0 {
		dL = base.I64_extend_i32_u(int32(uint32(V)>>(uint(mR)%32))) | -541165879296
		goto an
	}
	if mQ != 4 {
		dL = -523986010112
		goto an
	}
	dL = base.I64_extend_i32_u(V&-8) | -485331304448
an:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dL
	xH = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+628))
	mS = b + 688
	be = 0
	xI = m.G0
	ar = xI - 16
	m.G0 = ar
	*(*uint16)(unsafe.Add(a, uint32(ar)+12)) = uint16(be)
	m.StepsLeft = c - 1
	xJ = Fn6860(m, xH, i, V, ar+8)
	a = m.M
	c = m.StepsLeft
	if xJ == be {
		bf = be
		goto Q
	}
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+12)))
	if xK == 0 {
		goto hq
	}
	xM = 1
	*(*uint8)(unsafe.Add(a, uint32(mS))) = uint8(xM)
	xN = *(*int32)(unsafe.Add(a, uint32(i)))
	mT = *(*int32)(unsafe.Add(a, uint32(xN)+4))
	if mT&16 == 0 {
		bf = be
		goto Q
	}
	rp = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	o = base.I32_wrap_i64(rp)
	switch base.I32_wrap_i64(int64(uint64(rp)>>32))&255 - 3 {
	case 0:
		goto hr
	case 1:
		goto hs
	default:
	}
	if o&24 != 0 {
		bf = be
		goto Q
	}
	fS = int32(uint32(o) >> 8)
	m7 = int32(uint32(mT)>>6) & 31
	if uint32(fS) < uint32(m7) {
		goto ht
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m8 = x2 + (fS-m7)<<3
hu:
	BK = *(*int64)(unsafe.Add(a, uint32(m8)))
	*(*int64)(unsafe.Add(a, uint32(h))) = BK
bc:
	bf = 1
Q:
	m.G0 = ar + 16
	if bf != 0 {
		goto hv
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	x7 = Fn6849(m, x6, cQ, fG, b+688)
	a = m.M
	c = m.StepsLeft
	if x7 == 0 {
		goto b
	}
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+688)))
	if x8 != 1 {
		goto m
	}
	m.StepsLeft = c - 1
	x9 = Fn6011(m, b, cP)
	a = m.M
	c = m.StepsLeft
	if x9 == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bg + 52
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_extend_i32_u(m9) | -498216206336
	ya = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	*(*int32)(unsafe.Add(a, uint32(bg)+52)) = b + 480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ya
	yb = *(*int32)(unsafe.Add(a, uint32(m9)))
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	na = *(*int32)(unsafe.Add(a, uint32(yd)+20))
	if na != 0 {
		goto hw
	}
hx:
	m.StepsLeft = c - 1
	ye = Fn6978(m, bg, cQ, mx, fG, h)
	a = m.M
	c = m.StepsLeft
	yf = *(*int32)(unsafe.Add(a, uint32(b)+480))
	yg = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yg
	if ye != 0 {
		goto bd
	}
	goto b
hh:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if fH == 0 {
		goto a
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Bx = *(*int64)(unsafe.Add(a, uint32(w4+fH<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fH - 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Bx
	mC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if mC == 0 {
		goto a
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mD = w5 + mC<<2 - 4
	w6 = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = w6 - 1
	fI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if fI == 0 {
		goto a
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	By = *(*int64)(unsafe.Add(a, uint32(w7+fI<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fI - 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = By
	m.StepsLeft = c - 1
	w8 = Fn6009(m, b, cP)
	a = m.M
	c = m.StepsLeft
	if w8 == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	w9 = Fn6009(m, b, h)
	a = m.M
	c = m.StepsLeft
	if w9 == 0 {
		goto b
	}
	goto m
hj:
	F = E
	goto P
hk:
	F = E
	goto P
hl:
	F = E
	goto P
hm:
	m.StepsLeft = c - 1
	Fn3537(m, n)
	a = m.M
	c = m.StepsLeft
	F = n
	goto P
hn:
	if F != E {
		E = F
		goto hi
	}
	goto ho
hp:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if fL == 0 {
		goto a
	}
	xw = *(*int32)(unsafe.Add(a, uint32(b)+308))
	BA = *(*int64)(unsafe.Add(a, uint32(xw+fL<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fL - 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = BA
	mM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if mM == 0 {
		goto a
	}
	xx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mN = xx + mM<<2 - 4
	xy = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = xy - 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if fM == 0 {
		goto a
	}
	xz = *(*int32)(unsafe.Add(a, uint32(b)+308))
	BB = *(*int64)(unsafe.Add(a, uint32(xz+fM<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fM - 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = BB
	mO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if mO == 0 {
		goto a
	}
	xA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mP = xA + mO<<2 - 4
	xB = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = xB - 1
	fN = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if fN == 0 {
		goto a
	}
	xC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	BC = *(*int64)(unsafe.Add(a, uint32(xC+fN<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fN - 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = BC
	m.StepsLeft = c - 1
	xD = Fn6009(m, b, b+560)
	a = m.M
	c = m.StepsLeft
	if xD == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	xE = Fn6009(m, b, b+544)
	a = m.M
	c = m.StepsLeft
	if xE == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	xF = Fn6009(m, b, b+528)
	a = m.M
	c = m.StepsLeft
	if xF != 0 {
		goto m
	}
	goto b
hq:
	xL = 0
	*(*uint8)(unsafe.Add(a, uint32(mS))) = uint8(xL)
	*(*int64)(unsafe.Add(a, uint32(h))) = -523986010112
	goto bc
hs:
	xP = *(*int32)(unsafe.Add(a, uint32(i)))
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	fP = *(*int32)(unsafe.Add(a, uint32(xQ)))
	mU = 25494368
	if uint32(fP) < uint32(mU) {
		goto hy
	}
	mV = mU
hz:
	if uint32(fP) < 25494080 {
		goto hA
	}
	mW = mV
hB:
	xR = base.I32_div_s(fP-mW, int32(24))
	switch xR {
	case 0:
		goto hC
	case 1:
		goto hD
	case 2:
		goto hE
	case 3:
		goto hF
	case 4:
		goto hG
	case 5:
		goto hH
	case 6:
		goto hI
	case 7:
		goto hJ
	case 8:
		goto hK
	case 9, 10:
		m6 = 0
		goto be
	case 11:
		goto hL
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	xO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	BD = *(*int64)(unsafe.Add(a, uint32(xO+o<<3)))
	*(*int64)(unsafe.Add(a, uint32(h))) = BD
	goto bc
ao:
	bf = fR
	goto Q
be:
	fR = m6
	goto ao
e:
	m6 = 1
	goto be
hC:
	x1 = *(*int32)(unsafe.Add(a, uint32(i+40)))
	BJ = int64(*(*int8)(unsafe.Add(a, uint32(x1+o))))
	*(*int64)(unsafe.Add(a, uint32(h))) = BJ&4294967295 | -541165879296
	goto e
hL:
	x0 = *(*int32)(unsafe.Add(a, uint32(i+40)))
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(x0+o<<1))))
	m0 = mZ << 16 & -2147483648
	as = mZ & 32767
	if as != 0 {
		goto hM
	}
	m5 = m0
hN:
	rr = base.I64_extend_i32_u(m5) << 32
	rx = base.F64_reinterpret_i64(rr)
	if base.F64_ne(rx, rx) != 0 {
		goto hO
	}
	rs = rr
hP:
	*(*int64)(unsafe.Add(a, uint32(h))) = rs
	goto e
hK:
	xZ = *(*int32)(unsafe.Add(a, uint32(i+40)))
	BI = int64(*(*uint8)(unsafe.Add(a, uint32(xZ+o))))
	*(*int64)(unsafe.Add(a, uint32(h))) = BI | -541165879296
	goto e
hJ:
	xY = *(*int32)(unsafe.Add(a, uint32(i+40)))
	gL = *(*float64)(unsafe.Add(a, uint32(xY+o<<3)))
	if base.F64_ne(gL, gL) != 0 {
		goto hQ
	}
	rw = gL
hR:
	*(*float64)(unsafe.Add(a, uint32(h))) = rw
	goto e
hI:
	xX = *(*int32)(unsafe.Add(a, uint32(i+40)))
	gK = *(*float32)(unsafe.Add(a, uint32(xX+o<<2)))
	if base.F32_eq(gK, gK) != 0 {
		goto hS
	}
	*(*float64)(unsafe.Add(a, uint32(h))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
hH:
	xW = *(*int32)(unsafe.Add(a, uint32(i+40)))
	fQ = *(*int32)(unsafe.Add(a, uint32(xW+o<<2)))
	if fQ < 0 {
		goto hT
	}
	rq = base.I64_extend_i32_u(fQ) | -541165879296
hU:
	*(*int64)(unsafe.Add(a, uint32(h))) = rq
	goto e
hG:
	xV = *(*int32)(unsafe.Add(a, uint32(i+40)))
	BH = int64(*(*uint32)(unsafe.Add(a, uint32(xV+o<<2))))
	*(*int64)(unsafe.Add(a, uint32(h))) = BH | -541165879296
	goto e
hF:
	xU = *(*int32)(unsafe.Add(a, uint32(i+40)))
	mY = 1
	BG = int64(*(*uint16)(unsafe.Add(a, uint32(xU+o<<(uint(mY)%32)))))
	*(*int64)(unsafe.Add(a, uint32(h))) = BG | -541165879296
	fR = mY
	goto ao
hE:
	xT = *(*int32)(unsafe.Add(a, uint32(i+40)))
	mX = 1
	BF = int64(*(*int16)(unsafe.Add(a, uint32(xT+o<<(uint(mX)%32)))))
	*(*int64)(unsafe.Add(a, uint32(h))) = BF&4294967295 | -541165879296
	fR = mX
	goto ao
hD:
	xS = *(*int32)(unsafe.Add(a, uint32(i+40)))
	BE = int64(*(*uint8)(unsafe.Add(a, uint32(xS+o))))
	*(*int64)(unsafe.Add(a, uint32(h))) = BE | -541165879296
	goto e
hy:
	mV = 25494080
	goto hz
hA:
	mW = 25493792
	goto hB
hT:
	rq = base.I64_reinterpret_f64(base.F64_convert_i32_u(fQ))
	goto hU
hS:
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_promote_f32(gK)
	goto e
hQ:
	rw = math.Float64frombits(uint64(0x7ff8000000000000))
	goto hR
hM:
	m1 = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(as)))%32)) | int64(m0))
	if uint32(as) <= 1023 {
		goto hV
	}
	m3 = m1
	m4 = as
hW:
	m5 = m3 + m4<<10
	goto hN
hV:
	m2 = base.I32_clz(as) - 21
	m3 = m1 - m2<<20
	m4 = as << (uint(m2) % 32)
	goto hW
hO:
	rs = 9221120237041090560
	goto hP
ht:
	m8 = i + fS<<3 + 16
	goto hu
hv:
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+688)))
	if x3 != 1 {
		goto m
	}
	m.StepsLeft = c - 1
	x4 = Fn6011(m, b, cP)
	a = m.M
	c = m.StepsLeft
	if x4 == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	x5 = Fn6009(m, b, h)
	a = m.M
	c = m.StepsLeft
	if x5 != 0 {
		goto m
	}
	goto b
bd:
	m.StepsLeft = c - 1
	yk = Fn6009(m, b, h)
	a = m.M
	c = m.StepsLeft
	if yk != 0 {
		goto m
	}
	goto b
hX:
	m.StepsLeft = c - 1
	yh = m.T0[nb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bg, cQ, mx, fG, h)
	a = m.M
	c = m.StepsLeft
	yi = *(*int32)(unsafe.Add(a, uint32(b)+480))
	yj = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yj
	if yh == 0 {
		goto b
	}
	goto bd
hw:
	nb = *(*int32)(unsafe.Add(a, uint32(na)+12))
	if nb != 0 {
		goto hX
	}
	goto hx
am:
	yx = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn6684(m, yx)
	a = m.M
	c = m.StepsLeft
	dA = 0
	goto H
hY:
	m.StepsLeft = c - 1
	Fn1062(m, cU)
	a = m.M
	c = m.StepsLeft
	goto am
hZ:
	nl = fU - bi
	if uint32(nl) < uint32(cS) {
		goto h0
	}
	c3 = cS
h1:
	*(*int32)(unsafe.Add(a, uint32(nc))) = c3 + bi
	nm = *(*int32)(unsafe.Add(a, uint32(fT-12)))
	yw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = yw + c3
	if nm == 0 {
		goto am
	}
	c4 = c3
	nn = nm + bi
	goto he
g8:
	yo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fT = yo + cT*12
	fU = *(*int32)(unsafe.Add(a, uint32(fT-4)))
	nc = fT - 8
	bi = *(*int32)(unsafe.Add(a, uint32(nc)))
	if uint32(fU) < uint32(bi) {
		goto g5
	}
	if bi != fU {
		goto hZ
	}
	goto g9
ha:
	W = *(*int32)(unsafe.Add(a, uint32(ao)))
	if W == b+20 {
		cW = 2
		goto bf
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if cV == 0 {
		cW = 1
		goto bf
	}
	if 89478485 < uint32(cV) {
		goto h2
	}
	fV = 1
	nd = cV * 24
	cW = cV<<(uint(fV)%32) | base.B2i32(11 < uint32(fV<<(uint(0-base.I32_clz(nd-fV))%32)-nd))
bf:
	m.StepsLeft = c - 1
	bj = Fn1061(m, cW*12)
	a = m.M
	c = m.StepsLeft
	if b+20 == W {
		goto h3
	}
	if bj == 0 {
		goto h4
	}
	nh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if nh != 0 {
		goto h5
	}
h6:
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
bg:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(ao))) = bj
	c1 = 1
ap:
	if c1 == 0 {
		goto hY
	}
	ys = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nk = ys
	goto hb
h2:
	c1 = 0
	goto ap
h3:
	if bj == 0 {
		goto h7
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ne == 0 {
		goto bg
	}
	cX = bj
	cY = W
h8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yq = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = yq
	BL = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(cX))) = BL
	nf = 12
	ng = cY + nf
	if uint32(ng) < uint32(W+ne*12) {
		cX = cX + nf
		cY = ng
		goto h8
	}
	goto bg
h7:
	c1 = 0
	goto ap
h4:
	c1 = 0
	goto ap
h5:
	cZ = W
	c0 = bj
h9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yr = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = yr
	BM = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = BM
	ni = 12
	nj = cZ + ni
	if uint32(nj) < uint32(W+nh*12) {
		cZ = nj
		c0 = c0 + ni
		goto h9
	}
	goto h6
hc:
	c2 = bh
	goto hd
h0:
	c3 = nl
	goto h1
hf:
	base.MemoryCopy(m, nn, b+480+cR, c4)
	goto hg
eB:
	dA = 1
	goto H
ia:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+488))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if uint32(nS) <= uint32(nT) {
		goto ib
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ic:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	nz = ny - nx
	if uint32(bk) <= uint32(nz) {
		goto id
	}
	nA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(nA-c5) < uint32(bk) {
		goto R
	}
	bl = bk + c5
	nB = nA - bl
	if uint32(bk-nz) < uint32(nB) {
		goto ie
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c6 = nJ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	nK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(c6) < uint32(nK) {
		goto ig
	}
	nP = nK
	nQ = c6
ih:
	m.StepsLeft = c - 1
	Fn10874(m, nQ, nP)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	goto ia
bh:
	goto R
id:
	m.StepsLeft = c - 1
	Fn2398(m, e, d, bk)
	a = m.M
	c = m.StepsLeft
	goto bh
ie:
	if uint32(bl) <= uint32(c5) {
		goto R
	}
	nC = c5
ii:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(nE) < uint32(nD) {
		goto ic
	}
	nF = nE - nD
	nG = bl - nC
	if uint32(nF) < uint32(nG) {
		goto ij
	}
	nH = nG
ik:
	m.StepsLeft = c - 1
	Fn2398(m, e, d, nH)
	a = m.M
	c = m.StepsLeft
	nI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(nI) < uint32(bl) {
		nC = nI
		goto ii
	}
	goto R
ij:
	nH = nF
	goto ik
il:
	yD = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bl
	nR = yD + fZ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nR
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = nR - c7
	goto bh
ig:
	nL = 12
	c7 = nB
	nM = c6
	fY = nJ*nL - nL
im:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nN = yC + fY
	fZ = *(*int32)(unsafe.Add(a, uint32(nN+4)))
	if uint32(c7) <= uint32(fZ) {
		goto il
	}
	c8 = nM - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	nO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(c8) < uint32(nO) {
		c7 = c7 - fZ
		nM = c8
		fY = fY - 12
		goto im
	}
	nP = nO
	nQ = c8
	goto ih
in:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
io:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ib:
	if uint32(nT-nS) <= 7 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+480))
	bm = 8
	nU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(nU) <= uint32(nV) {
		goto ip
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
iq:
	of = *(*int32)(unsafe.Add(a, uint32(b)+488))
	og = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if uint32(og) < uint32(of) {
		goto io
	}
	if uint32(og-of) <= 7 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+480))
	bo = 8
	oh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(oh) <= uint32(oi) {
		goto ir
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
is:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ip:
	nW = nV - nU
	if uint32(bm) <= uint32(nW) {
		goto it
	}
	nX = *(*int32)(unsafe.Add(a, uint32(X)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(nX-c9) < uint32(bm) {
		goto S
	}
	bn = bm + c9
	nY = nX - bn
	if uint32(bm-nW) < uint32(nY) {
		goto iu
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	da = n6 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = da
	n7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(da) < uint32(n7) {
		goto iv
	}
	oc = n7
	od = da
iw:
	m.StepsLeft = c - 1
	Fn10874(m, od, oc)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	goto iq
bi:
	goto S
it:
	m.StepsLeft = c - 1
	Fn2398(m, e, X, bm)
	a = m.M
	c = m.StepsLeft
	goto bi
iu:
	if uint32(bn) <= uint32(c9) {
		goto S
	}
	nZ = c9
ix:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(n1) < uint32(n0) {
		goto is
	}
	n2 = n1 - n0
	n3 = bn - nZ
	if uint32(n2) < uint32(n3) {
		goto iy
	}
	n4 = n3
iz:
	m.StepsLeft = c - 1
	Fn2398(m, e, X, n4)
	a = m.M
	c = m.StepsLeft
	n5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(n5) < uint32(bn) {
		nZ = n5
		goto ix
	}
	goto S
iy:
	n4 = n2
	goto iz
iA:
	yF = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bn
	oe = yF + f1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = oe
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = oe - db
	goto bi
iv:
	n8 = 12
	db = nY
	n9 = da
	f0 = n6*n8 - n8
iB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	oa = yE + f0
	f1 = *(*int32)(unsafe.Add(a, uint32(oa+4)))
	if uint32(db) <= uint32(f1) {
		goto iA
	}
	dc = n9 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	ob = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dc) < uint32(ob) {
		db = db - f1
		n9 = dc
		f0 = f0 - 12
		goto iB
	}
	oc = ob
	od = dc
	goto iw
iC:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	yI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 688
	oC = g + 12
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = oC
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = yI
	oD = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if oD != 0 {
		goto iD
	}
iE:
	gu = 1
	goto ag
iF:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	oj = oi - oh
	if uint32(bo) <= uint32(oj) {
		goto iG
	}
	ok = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ok-dd) < uint32(bo) {
		goto T
	}
	bp = bo + dd
	ol = ok - bp
	if uint32(bo-oj) < uint32(ol) {
		goto iH
	}
	ot = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	de = ot - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	ou = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(de) < uint32(ou) {
		goto iI
	}
	oz = ou
	oA = de
iJ:
	m.StepsLeft = c - 1
	Fn10874(m, oA, oz)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	goto iC
bj:
	goto T
iG:
	m.StepsLeft = c - 1
	Fn2398(m, e, Y, bo)
	a = m.M
	c = m.StepsLeft
	goto bj
iH:
	if uint32(bp) <= uint32(dd) {
		goto T
	}
	om = dd
iK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	on = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(oo) < uint32(on) {
		goto iF
	}
	op = oo - on
	oq = bp - om
	if uint32(op) < uint32(oq) {
		goto iL
	}
	or = oq
iM:
	m.StepsLeft = c - 1
	Fn2398(m, e, Y, or)
	a = m.M
	c = m.StepsLeft
	os = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(os) < uint32(bp) {
		om = os
		goto iK
	}
	goto T
iL:
	or = op
	goto iM
iN:
	yH = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	oB = yH + f3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = oB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = oB - df
	goto bj
iI:
	ov = 12
	df = ol
	ow = de
	f2 = ot*ov - ov
iO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ox = yG + f2
	f3 = *(*int32)(unsafe.Add(a, uint32(ox+4)))
	if uint32(df) <= uint32(f3) {
		goto iN
	}
	dg = ow - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	oy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dg) < uint32(oy) {
		df = df - f3
		ow = dg
		f2 = f2 - 12
		goto iO
	}
	oz = oy
	oA = dg
	goto iJ
iD:
	oE = *(*int32)(unsafe.Add(a, uint32(b)+464))
	oF = b + 696
	Z = b + 656
	oG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f4 = oE
iP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = yJ
	m.StepsLeft = c - 1
	yK = Fn1120(m, g, oF, b+660)
	a = m.M
	c = m.StepsLeft
	if yK == 0 {
		goto I
	}
	yL = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if yL == 6 {
		goto iQ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if gl != 0 {
		goto iR
	}
iS:
	zS = *(*int32)(unsafe.Add(a, uint32(b)))
	zT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, zS, gl, 1, zT)
	a = m.M
	c = m.StepsLeft
	gu = 0
	goto ag
aq:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+488))
	zW = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if pB == zW {
		goto aa
	}
	BQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	BR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+684)))
	*(*int64)(unsafe.Add(a, uint32(pB))) = BQ | BR<<32
	ae = *(*int32)(unsafe.Add(a, uint32(b)+480))
	bu = 8
	pC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(pC) <= uint32(pD) {
		goto iT
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = -65022
	bq = *(*int32)(unsafe.Add(a, uint32(b)+696))
	yM = *(*int32)(unsafe.Add(a, uint32(bq)))
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	f5 = *(*int32)(unsafe.Add(a, uint32(yN)))
	if f5 == 25454080 {
		goto iU
	}
	if f5 == 25454032 {
		goto iV
	}
	if f5 == 25454056 {
		goto iW
	}
	G = bq
iX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oH = *(*int32)(unsafe.Add(a, uint32(G)))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+4)))
	if yO&48 != 0 {
		goto iY
	}
	oI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	yP = *(*int32)(unsafe.Add(a, uint32(oI)+4))
	if yP != 25437567 {
		goto iZ
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(G&-1048576)+4))
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+672))
	yS = *(*int32)(unsafe.Add(a, uint32(oH)))
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	if yR == yT {
		goto i0
	}
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(oI)+9)))
	if yU != 0 {
		aa = 0
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if p == 0 {
		aa = p
		goto s
	}
	f6 = p & -1048576
	yV = *(*int32)(unsafe.Add(a, uint32(f6)))
	if yV != 0 {
		aa = p
		goto s
	}
	oJ = f6 - -64
	yW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oJ+int32(uint32(p)>>6)&16380-256)))))
	oK = int32(uint32(p) >> 3)
	if int32(uint32(yW)>>(uint(oK)%32))&1 != 0 {
		aa = p
		goto s
	}
	oL = *(*int32)(unsafe.Add(a, uint32(f6)+32))
	yX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oL)+8))))
	if yX != 0 {
		goto i1
	}
	yY = *(*int32)(unsafe.Add(a, uint32(oL)+12))
	if yY == 1 {
		aa = p
		goto s
	}
	oM = 1
	oN = oK&131071 + oM
	yZ = 0
	y0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oJ+int32(uint32(oN)>>3)&32764-256)))))
	if int32(uint32(y0)>>(uint(oN)%32))&oM == yZ {
		aa = p
		goto s
	}
	m.StepsLeft = c - 1
	Fn3593(m, p)
	a = m.M
	c = m.StepsLeft
	aa = p
s:
	y = aa
U:
	if y != 0 {
		goto i2
	}
i3:
	y1 = *(*int32)(unsafe.Add(a, uint32(y)))
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	f7 = *(*int32)(unsafe.Add(a, uint32(y2)))
	if base.B2i32(f7 == 25454080)|base.B2i32(f7 == 25454032) != 0 {
		N = y
		goto V
	}
	if f7 != 25454056 {
		goto in
	}
	N = y
V:
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = oC
	y3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = y3
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 648
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = N
	H = *(*int32)(unsafe.Add(a, uint32(g)+88))
	y4 = *(*int32)(unsafe.Add(a, uint32(N)))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	dh = *(*int32)(unsafe.Add(a, uint32(y5)+4))
	y6 = *(*int32)(unsafe.Add(a, uint32(dh)+792))
	*(*int32)(unsafe.Add(a, uint32(dh)+792)) = y6 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = dh
	y7 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = y7
	oO = *(*int32)(unsafe.Add(a, uint32(N+40)))
	if oO&8 != 0 {
		goto i4
	}
	oP = 1
	if oP<<(uint(oG)%32)&44 != 0 {
		goto i5
	}
	oQ = oP
i6:
	if base.B2i32(oQ == 0)|oO&16 != 0 {
		goto i7
	}
	BO = int64(*(*uint32)(unsafe.Add(a, uint32(N+24))))
	gg = b + 632
	av = 0
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	dM = *(*int64)(unsafe.Add(a, uint32(gh+40)))
	if base.B2i32(dM&64 == 0) == av {
		goto i8
	}
	bs = 1
	ru = dM & 7
	if ru == 6 {
		ac = av
		ad = bs
		goto t
	}
	aw = gh + 16
	zy = *(*int32)(unsafe.Add(a, uint32(aw)))
	pq = base.I32_wrap_i64(dM) & 7
	switch pq - 1 {
	case 0, 6:
		goto i9
	default:
	case 3:
		goto ja
	case 4:
		goto jb
	case 5:
		ac = av
		ad = bs
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	m.StepsLeft = c - 1
	pr = Fn1061(m, dn)
	a = m.M
	c = m.StepsLeft
	if pr == 0 {
		goto jc
	}
	gi = pr
jd:
	if dn != 0 {
		goto je
	}
jf:
	m.StepsLeft = c - 1
	Fn5281(m, g, Z)
	a = m.M
	c = m.StepsLeft
	ac = gi
	ad = bs
t:
	*(*int64)(unsafe.Add(a, uint32(gg)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(gg))) = ac
	px = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if px == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = BO
	zN = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if zN == 5 {
		goto jg
	}
	py = 2
jh:
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = py
	gk = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = H
	if H != 0 {
		goto ji
	}
	pz = 0
jj:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = pz
	if gk != 0 {
		goto jk
	}
jl:
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+648))
	zR = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zR
	goto aq
iU:
	N = bq
	goto V
iV:
	N = bq
	goto V
iW:
	N = bq
	goto V
iY:
	y = G
	goto U
iZ:
	y = G
	goto U
i0:
	y = G
	goto U
i1:
	m.StepsLeft = c - 1
	Fn3537(m, p)
	a = m.M
	c = m.StepsLeft
	y = p
	goto U
i2:
	if G != y {
		G = y
		goto iX
	}
	goto i3
i4:
	y8 = *(*int32)(unsafe.Add(a, uint32(b)))
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	za = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn6010(m, y8, y9, 5, za)
	a = m.M
	c = m.StepsLeft
	goto ah
i5:
	oQ = base.B2i32(5 < uint32(oG))
	goto i6
i7:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = -65021
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = 1
	oR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = oR
	BN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = BN - base.I64_extend_i32_u(at)
	m.StepsLeft = c - 1
	zb = Fn6012(m, b, Z)
	a = m.M
	c = m.StepsLeft
	if zb == oR {
		goto jm
	}
	oS = 0
	zc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if zc != 0 {
		goto jn
	}
	oV = oS
	oW = oS
jo:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oX
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = oW
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = oX
	ab = *(*int32)(unsafe.Add(a, uint32(b)+480))
	oY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(oY) <= uint32(oZ) {
		goto jp
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
jm:
	m.StepsLeft = c - 1
	Fn6684(m, g)
	a = m.M
	c = m.StepsLeft
	goto ah
jn:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	zd = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	oV = oU + zd
	oW = oU
	goto jo
jq:
	zg = m.G0
	r = zg - 16
	m.G0 = r
	zh = *(*int32)(unsafe.Add(a, uint32(Z)))
	ga = zh
jr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	O = Fn5120(m, ga)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		goto js
	}
jt:
	if O != 0 {
		goto ju
	}
	pj = 124
jv:
	pk = 0
	m.StepsLeft = c - 1
	Fn1069(m, g, pj, pk)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g + 12
	zk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = zk
	au = pk
B:
	zs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	zt = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zt
	m.G0 = r + 16
	gf = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = H
	if H != 0 {
		goto jw
	}
	pp = 0
jx:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = pp
	if gf != 0 {
		goto jy
	}
jz:
	zw = *(*int32)(unsafe.Add(a, uint32(b)+648))
	zx = *(*int32)(unsafe.Add(a, uint32(b)+652))
	*(*int32)(unsafe.Add(a, uint32(zw))) = zx
	if au != 0 {
		goto aq
	}
	goto I
jA:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
jp:
	o0 = oZ - oY
	if uint32(at) <= uint32(o0) {
		goto jB
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	di = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(o1-di) < uint32(at) {
		goto W
	}
	br = at + di
	o2 = o1 - br
	if uint32(at-o0) < uint32(o2) {
		goto jC
	}
	pa = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dj = pa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	pb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dj) < uint32(pb) {
		goto jD
	}
	pg = pb
	ph = dj
jE:
	m.StepsLeft = c - 1
	Fn10874(m, ph, pg)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	goto jq
bk:
	goto W
jB:
	m.StepsLeft = c - 1
	Fn2398(m, e, ab, at)
	a = m.M
	c = m.StepsLeft
	goto bk
jC:
	if uint32(br) <= uint32(di) {
		goto W
	}
	o3 = di
jF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(o5) < uint32(o4) {
		goto jA
	}
	o6 = o5 - o4
	o7 = br - o3
	if uint32(o6) < uint32(o7) {
		goto jG
	}
	o8 = o7
jH:
	m.StepsLeft = c - 1
	Fn2398(m, e, ab, o8)
	a = m.M
	c = m.StepsLeft
	o9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(o9) < uint32(br) {
		o3 = o9
		goto jF
	}
	goto W
jG:
	o8 = o6
	goto jH
jI:
	zf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = br
	pi = zf + f9
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pi
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = pi - dk
	goto bk
jD:
	pc = 12
	dk = o2
	pd = dj
	f8 = pa*pc - pc
jJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ze = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	pe = ze + f8
	f9 = *(*int32)(unsafe.Add(a, uint32(pe+4)))
	if uint32(dk) <= uint32(f9) {
		goto jI
	}
	dl = pd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	pf = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dl) < uint32(pf) {
		dk = dk - f9
		pd = dl
		f8 = f8 - 12
		goto jJ
	}
	pg = pf
	ph = dl
	goto jE
js:
	if ga != O {
		ga = O
		goto jr
	}
	goto jt
jK:
	zl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = zl
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	gJ = *(*int64)(unsafe.Add(a, uint32(O+40)))
	if gJ&7 == 4 {
		goto jL
	}
	if base.B2i32(gJ&128 == 0) == 0 {
		goto jM
	}
	if base.B2i32(gJ&64 == 0) == 0 {
		goto jN
	}
	gc = 1
	gd = *(*int32)(unsafe.Add(a, uint32(g)+88))
	zm = *(*int32)(unsafe.Add(a, uint32(O)))
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	dm = *(*int32)(unsafe.Add(a, uint32(zn)+4))
	zo = *(*int32)(unsafe.Add(a, uint32(dm)+792))
	*(*int32)(unsafe.Add(a, uint32(dm)+792)) = zo + gc
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = dm
	zp = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = zp
	m.StepsLeft = c - 1
	Fn5281(m, g, r+12)
	a = m.M
	c = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = gd
	if gd != 0 {
		goto jO
	}
	po = 0
jP:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = po
	if ge == 0 {
		au = gc
		goto B
	}
	zr = *(*int32)(unsafe.Add(a, uint32(ge)+792))
	*(*int32)(unsafe.Add(a, uint32(ge)+792)) = zr - 1
	au = gc
	goto B
ju:
	zi = *(*int32)(unsafe.Add(a, uint32(O)))
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	gb = *(*int32)(unsafe.Add(a, uint32(zj)))
	if base.B2i32(gb == 25454080)|base.B2i32(gb == 25454032)|base.B2i32(gb == 25454056) != 0 {
		goto jK
	}
	pj = 624
	goto jv
jL:
	pl = 0
	m.StepsLeft = c - 1
	Fn1069(m, g, 417, pl)
	a = m.M
	c = m.StepsLeft
	au = pl
	goto B
jM:
	pm = 0
	m.StepsLeft = c - 1
	Fn1069(m, g, 603, pm)
	a = m.M
	c = m.StepsLeft
	au = pm
	goto B
jN:
	pn = 0
	m.StepsLeft = c - 1
	Fn1069(m, g, 604, pn)
	a = m.M
	c = m.StepsLeft
	au = pn
	goto B
jO:
	zq = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	po = zq
	goto jP
jw:
	zu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	pp = zu
	goto jx
jy:
	zv = *(*int32)(unsafe.Add(a, uint32(gf)+792))
	*(*int32)(unsafe.Add(a, uint32(gf)+792)) = zv - 1
	goto jz
i8:
	m.StepsLeft = c - 1
	Fn11038(m, g, 604, 0, 1)
	a = m.M
	c = m.StepsLeft
	ac = av
	ad = 1
	goto t
bl:
	m.StepsLeft = c - 1
	Fn6684(m, g)
	a = m.M
	c = m.StepsLeft
	ac = av
	ad = bs
	goto t
ja:
	m.StepsLeft = c - 1
	Fn11038(m, g, 417, 0, 1)
	a = m.M
	c = m.StepsLeft
	ac = av
	ad = bs
	goto t
ar:
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	BP = *(*int64)(unsafe.Add(a, uint32(bt)+24))
	*(*int64)(unsafe.Add(a, uint32(bt)+24)) = BP&4294967288 | -541165879294
	m.StepsLeft = c - 1
	Fn5281(m, g, Z)
	a = m.M
	c = m.StepsLeft
	ac = zy
	ad = pq
	goto t
bm:
	if gj == 0 {
		bt = aw
		goto ar
	}
	pw = gh & -1048576
	zJ = *(*int32)(unsafe.Add(a, uint32(pw)))
	if zJ != 0 {
		bt = aw
		goto ar
	}
	zK = *(*int32)(unsafe.Add(a, uint32(pw)+32))
	zL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(zK)+48)), base.Ui32(gj)))
	zM = *(*int32)(unsafe.Add(a, uint32(Z)))
	bt = zM + 16
	goto ar
i9:
	if dM&16 == 0 {
		goto jQ
	}
	pv = 32
jR:
	zI = *(*int32)(unsafe.Add(a, uint32(aw+pv)))
	gj = zI
	goto bm
jb:
	if ru == 5 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604311
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	zz = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(zz+172)))
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+112))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)+968))
	if zC != 0 {
		goto bl
	}
	zD = *(*int32)(unsafe.Add(a, uint32(g)+112))
	m.StepsLeft = c - 1
	Fn3511(m, zD+832)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ps = Fn1061(m, dn)
	a = m.M
	c = m.StepsLeft
	if ps == 0 {
		goto bl
	}
	gi = ps
	goto jd
je:
	zE = *(*int32)(unsafe.Add(a, uint32(Z)))
	zF = *(*int32)(unsafe.Add(a, uint32(zE+16)))
	base.MemoryCopy(m, gi, zF, dn)
	goto jf
jS:
	pt = *(*int32)(unsafe.Add(a, _consts[5]))
	zG = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	pu = pt + zG - 1
	zH = base.I32_rem_u_s(pu, pt)
	gj = pu - zH
	goto bm
jQ:
	pv = 8
	goto jR
jg:
	py = 3
	goto jh
ji:
	zO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	pz = zO
	goto jj
jk:
	zP = *(*int32)(unsafe.Add(a, uint32(gk)+792))
	*(*int32)(unsafe.Add(a, uint32(gk)+792)) = zP - 1
	goto jl
jT:
	zU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	zV = m.T0[pA].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, oF, zU, b+684, b+680, b+676, b+664)
	a = m.M
	c = m.StepsLeft
	if zV == 0 {
		goto I
	}
	goto aq
iR:
	pA = *(*int32)(unsafe.Add(a, uint32(gl)+16))
	if pA != 0 {
		goto jT
	}
	goto iS
jU:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+488))
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if pX == zZ {
		goto aa
	}
	BS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+676)))
	*(*int64)(unsafe.Add(a, uint32(pX))) = BS
	af = *(*int32)(unsafe.Add(a, uint32(b)+480))
	bw = 8
	pY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(pY) <= uint32(pZ) {
		goto jV
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
jW:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	pE = pD - pC
	if uint32(bu) <= uint32(pE) {
		goto jX
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	do = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(pF-do) < uint32(bu) {
		goto X
	}
	bv = bu + do
	pG = pF - bv
	if uint32(bu-pE) < uint32(pG) {
		goto jY
	}
	pO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dp = pO - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	pP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dp) < uint32(pP) {
		goto jZ
	}
	pU = pP
	pV = dp
j0:
	m.StepsLeft = c - 1
	Fn10874(m, pV, pU)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto jU
bn:
	goto X
jX:
	m.StepsLeft = c - 1
	Fn2398(m, e, ae, bu)
	a = m.M
	c = m.StepsLeft
	goto bn
jY:
	if uint32(bv) <= uint32(do) {
		goto X
	}
	pH = do
j1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(pJ) < uint32(pI) {
		goto jW
	}
	pK = pJ - pI
	pL = bv - pH
	if uint32(pK) < uint32(pL) {
		goto j2
	}
	pM = pL
j3:
	m.StepsLeft = c - 1
	Fn2398(m, e, ae, pM)
	a = m.M
	c = m.StepsLeft
	pN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(pN) < uint32(bv) {
		pH = pN
		goto j1
	}
	goto X
j2:
	pM = pK
	goto j3
j4:
	zY = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bv
	pW = zY + gn
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pW
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = pW - dq
	goto bn
jZ:
	pQ = 12
	dq = pG
	pR = dp
	gm = pO*pQ - pQ
j5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	pS = zX + gm
	gn = *(*int32)(unsafe.Add(a, uint32(pS+4)))
	if uint32(dq) <= uint32(gn) {
		goto j4
	}
	dr = pR - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	pT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dr) < uint32(pT) {
		dq = dq - gn
		pR = dr
		gm = gm - 12
		goto j5
	}
	pU = pT
	pV = dr
	goto j0
j6:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+488))
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if qj == z2 {
		goto aa
	}
	BT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(qj))) = BT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+480))
	by = 8
	qk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ql = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(qk) <= uint32(ql) {
		goto j7
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
j8:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
jV:
	p0 = pZ - pY
	if uint32(bw) <= uint32(p0) {
		goto j9
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(af)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(p1-ds) < uint32(bw) {
		goto Y
	}
	bx = bw + ds
	p2 = p1 - bx
	if uint32(bw-p0) < uint32(p2) {
		goto ka
	}
	qa = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dt = qa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	qb = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(dt) < uint32(qb) {
		goto kb
	}
	qg = qb
	qh = dt
kc:
	m.StepsLeft = c - 1
	Fn10874(m, qh, qg)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto j6
bo:
	goto Y
j9:
	m.StepsLeft = c - 1
	Fn2398(m, e, af, bw)
	a = m.M
	c = m.StepsLeft
	goto bo
ka:
	if uint32(bx) <= uint32(ds) {
		goto Y
	}
	p3 = ds
kd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(p5) < uint32(p4) {
		goto j8
	}
	p6 = p5 - p4
	p7 = bx - p3
	if uint32(p6) < uint32(p7) {
		goto ke
	}
	p8 = p7
kf:
	m.StepsLeft = c - 1
	Fn2398(m, e, af, p8)
	a = m.M
	c = m.StepsLeft
	p9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(p9) < uint32(bx) {
		p3 = p9
		goto kd
	}
	goto Y
ke:
	p8 = p6
	goto kf
kg:
	z1 = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bx
	qi = z1 + gq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = qi
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = qi - du
	goto bo
kb:
	qc = 12
	du = p2
	qd = dt
	gp = qa*qc - qc
kh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qe = z0 + gp
	gq = *(*int32)(unsafe.Add(a, uint32(qe+4)))
	if uint32(du) <= uint32(gq) {
		goto kg
	}
	dv = qd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	qf = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(dv) < uint32(qf) {
		du = du - gq
		qd = dv
		gp = gp - 12
		goto kh
	}
	qg = qf
	qh = dv
	goto kc
ki:
	qF = f4 + 4
	if qF != oE+oD<<2 {
		f4 = qF
		goto iP
	}
	goto iE
kj:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
j7:
	qm = ql - qk
	if uint32(by) <= uint32(qm) {
		goto kk
	}
	qn = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(qn-dw) < uint32(by) {
		goto Z
	}
	bz = by + dw
	qo = qn - bz
	if uint32(by-qm) < uint32(qo) {
		goto kl
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dx = qw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	qx = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dx) < uint32(qx) {
		goto km
	}
	qC = qx
	qD = dx
kn:
	m.StepsLeft = c - 1
	Fn10874(m, qD, qC)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	goto ki
bp:
	goto Z
kk:
	m.StepsLeft = c - 1
	Fn2398(m, e, ag, by)
	a = m.M
	c = m.StepsLeft
	goto bp
kl:
	if uint32(bz) <= uint32(dw) {
		goto Z
	}
	qp = dw
ko:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(qr) < uint32(qq) {
		goto kj
	}
	qs = qr - qq
	qt = bz - qp
	if uint32(qs) < uint32(qt) {
		goto kp
	}
	qu = qt
kq:
	m.StepsLeft = c - 1
	Fn2398(m, e, ag, qu)
	a = m.M
	c = m.StepsLeft
	qv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(qv) < uint32(bz) {
		qp = qv
		goto ko
	}
	goto Z
kp:
	qu = qs
	goto kq
kr:
	z4 = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bz
	qE = z4 + gs
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = qE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = qE - dy
	goto bp
km:
	qy = 12
	dy = qo
	qz = dx
	gr = qw*qy - qy
ks:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	qA = z3 + gr
	gs = *(*int32)(unsafe.Add(a, uint32(qA+4)))
	if uint32(dy) <= uint32(gs) {
		goto kr
	}
	dz = qz - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dz
	qB = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dz) < uint32(qB) {
		dy = dy - gs
		qz = dz
		gr = gr - 12
		goto ks
	}
	qC = qB
	qD = dz
	goto kn
ep:
	z8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	qG = z8
	goto eq
er:
	z9 = *(*int32)(unsafe.Add(a, uint32(gt)+792))
	*(*int32)(unsafe.Add(a, uint32(gt)+792)) = z9 - 1
	goto es
ee:
	m.StepsLeft = c - 1
	Fn1062(m, qN)
	a = m.M
	c = m.StepsLeft
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gw
	qQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if qQ == 0 {
		goto aN
	}
	qR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dB = gw
	dC = qR
kt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = Ay
	BU = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = BU
	qS = 12
	qT = dC + qS
	if uint32(qT) < uint32(qR+qQ*12) {
		dB = dB + qS
		dC = qT
		goto kt
	}
	goto aN
eh:
	m.StepsLeft = c - 1
	Fn1062(m, qV)
	a = m.M
	c = m.StepsLeft
	goto ei
ej:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 4
	AC = *(*int32)(unsafe.Add(a, uint32(d)+56))
	qX = AC << 2
	if qX == 0 {
		goto aO
	}
	AD = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, int32(4), AD, qX)
	goto aO
ek:
	gy = gx
ku:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(gy)))
	if dD == 0 {
		goto bq
	}
	qZ = 1
	AE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dD))), base.Ui32(qZ)))
	if AE != qZ {
		goto bq
	}
	AF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dD)))))
	m.StepsLeft = c - 1
	Fn1062(m, dD)
	a = m.M
	c = m.StepsLeft
bq:
	q0 = gy + 4
	if uint32(q0) < uint32(gx+qY<<2) {
		gy = q0
		goto ku
	}
	AG = *(*int32)(unsafe.Add(a, uint32(f)+64))
	gz = AG
	goto el
em:
	m.StepsLeft = c - 1
	Fn1062(m, gz)
	a = m.M
	c = m.StepsLeft
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = gA
	q3 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if q3 == 0 {
		goto aP
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dE = q4
	gB = gA
kv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = AJ
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	q5 = 4
	q6 = dE + q5
	if uint32(q6) < uint32(q4+q3<<2) {
		dE = q6
		gB = gB + q5
		goto kv
	}
	goto aP
bH:
	m.StepsLeft = c - 1
	Fn1062(m, q7)
	a = m.M
	c = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = c - 1
	Fn1062(m, q8)
	a = m.M
	c = m.StepsLeft
	goto bK
bL:
	m.StepsLeft = c - 1
	Fn1062(m, q9)
	a = m.M
	c = m.StepsLeft
	goto bM
bN:
	m.StepsLeft = c - 1
	Fn1062(m, ra)
	a = m.M
	c = m.StepsLeft
	goto bO
bP:
	m.StepsLeft = c - 1
	Fn1062(m, rb)
	a = m.M
	c = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = c - 1
	Fn1062(m, rc)
	a = m.M
	c = m.StepsLeft
	goto bS
bD:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	rv = base.I64_extend_i32_u(f)
	goto bE
bF:
	if dG != 0 {
		goto kw
	}
kx:
	m.StepsLeft = c - 1
	Fn1062(m, dG)
	a = m.M
	c = m.StepsLeft
	goto bG
kw:
	m.StepsLeft = c - 1
	Fn6005(m, dG)
	a = m.M
	c = m.StepsLeft
	goto kx
}
func Fn4342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, d, ae, af, C, k, ag, l, D, n, ah, o, E, ai, p, aj int32
	var q, F, r, ak, s, G, t, al, am, H, g, an, I, h, e, c int32
	var J, K, ao, ap, L, N, u, O, v, aq, P, Q, ar, f, R, as int32
	var at, au, av, i, aw, ax, ay, az, S, aA, aB, w, T, x, aC, aD int32
	var aE, y, aF, aG, j, aH, aI, U, aJ, z, aK, V, aL, W, X, aM int32
	var Y, Z, A, aa, B, aN, ab, ac, aO int32
	var aP, aQ, aR int64
	_ = aO
	ad = m.G0
	d = ad - 112
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 80
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 96
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = af
	if 2 <= C {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	p = l0 + 1104
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if p == aj {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	r = l0 + 1128
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if r == ak {
		goto j
	}
k:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = t
	al = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = 2978
	am = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = am + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == t {
		h = t
		goto b
	}
	g = H
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+34)))
	if an != 0 {
		h = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I != 0 {
		g = I
		goto l
	}
	h = 0
b:
	e = d + 36
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = m.G0
	K = J + -64
	m.G0 = K
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao != 7 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(ar)+120))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(R)
	switch R {
	case 0:
		goto a
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = l0 + 1104
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if k == ag {
		goto p
	}
q:
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+1120))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = aP
	n = l0 + 1128
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == ah {
		goto r
	}
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ai
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = l + 3936
	D = *(*int32)(unsafe.Add(a, uint32(l)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+3940)) = k
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = o + 3816
	E = *(*int32)(unsafe.Add(a, uint32(o)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+3820)) = n
	goto s
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = q + 3936
	F = *(*int32)(unsafe.Add(a, uint32(q)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+3940)) = p
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = s + 3816
	G = *(*int32)(unsafe.Add(a, uint32(s)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = G
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+3820)) = r
	goto k
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = au
	av = m.G0
	i = av - 16
	m.G0 = i
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aw == 7 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	S = i + 12
	m.StepsLeft = b - 1
	aA = Fn4930(m, c, S)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	T = w & 3
	if 2 <= uint32(T) {
		goto w
	}
	y = w & -4
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if aF&1 != 0 {
		goto x
	}
	j = y
y:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if aH&1 != 0 {
		goto z
	}
	U = j
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(U+32)))
	z = aJ
c:
	aK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	V = aK&-4 + 28
B:
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aL
C:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = e
	X = m.G0
	m.G0 = X + -64
	m.StepsLeft = b - 1
	aM = Fn4935(m, c)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Y == 0 {
		goto D
	}
	ac = Y
E:
	m.StepsLeft = b - 1
	Fn4487(m, X+-56, aM, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aO = Fn4935(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	ap = Fn4935(m, c)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if L == 0 {
		goto F
	}
	Q = L
G:
	m.StepsLeft = b - 1
	Fn4487(m, J+-56, ap, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	N = Fn4935(m, c)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N)+44))
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(u) < uint32(v) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(v+aq) < uint32(u) {
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn4922(m, N, u-v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	Q = P
	goto G
a:
	m.G0 = K - -64
	goto t
o:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(at)
	aR = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	goto a
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aQ
	goto a
H:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+120))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	W = az
	goto C
v:
	V = S
	goto B
w:
	if T == 3 {
		goto H
	}
	x = w & -4
	aC = 0
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if aD&1 == aC {
		z = x
		goto c
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	z = aE & -8
	goto c
x:
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	j = aG & -8
	goto y
z:
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	U = aI & -8
	goto A
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Z = Fn4935(m, c)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	B = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(A) < uint32(B) {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if uint32(B+aN) < uint32(A) {
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn4922(m, Z, A-B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	ac = ab
	goto E
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, O9, e, ag, Pa, Pb, Pc, mZ, Pd, Pe, Pf, bn, Pg, Ph, Pi, Pj int32
	var Pk, Pl, f3, Z, bo, f4, cP, f5, m0, Pm, f6, Pn, m1, Po, Pp, Pq int32
	var m2, Pr, m3, aU, m4, Ps, cQ, Pt, Pu, Pv, aa, m5, Pw, m6, Px, Py int32
	var Pz, PA, PB, PC, F, f7, PD, m7, PE, m8, m9, PF, PG, na, nb, PH int32
	var PI, aF, R, PJ, PK, PL, cR, f8, nc, nd, PM, PN, PO, PP, ab, C int32
	var PQ, ne, aV, PR, PS, nf, PT, PU, PV, PW, ah, ng, cS, PX, PY, nh int32
	var PZ, P0, P1, P2, P3, P4, P5, P6, P7, bp, ni, nj, nk, f9, P8, nl int32
	var P9, d, f, Qa, Qb, nm, nn, Qc, Qd, no, Qe, np, s, Qf, c, Qg int32
	var Qh, I, Qi, Qj, ga, nq, nr, ns, Qk, nt, nu, Ql, nv, Qm, Qn, Qo int32
	var Qp, Qq, Qr, Qs, cT, gb, ai, nw, nx, ny, gc, nz, nA, nB, nC, nD int32
	var nE, gd, nF, cU, nG, nH, ge, Qt, gf, Qu, cV, nI, Qv, nJ, Qw, Qx int32
	var gg, nK, gh, nL, nM, gi, Qy, nN, Qz, nO, nP, nQ, aG, QA, QB, cW int32
	var nR, nS, nT, nU, QC, nV, gj, nW, QD, gk, QE, nX, QF, nY, nZ, n0 int32
	var gl, QG, n1, gm, gn, gp, cX, n2, n3, n4, cY, gq, n5, n6, n7, n8 int32
	var n9, oa, gr, ob, cZ, oc, od, gs, QH, gt, QI, c0, oe, QJ, of, QK int32
	var QL, gu, og, gv, oh, oi, gw, QM, oj, QN, ok, ol, om, aH, QO, QP int32
	var c1, on, oo, op, oq, QQ, or, gx, os, QR, gy, QS, ot, QT, ou, ov int32
	var ow, gz, QU, ox, gA, gB, gC, c2, oy, oz, oA, oB, QV, oC, QW, QX int32
	var QY, QZ, Q0, Q1, Q2, c3, gD, aj, oD, oE, oF, gE, oG, oH, oI, oJ int32
	var oK, oL, gF, oM, c4, oN, oO, gG, Q3, gH, Q4, c5, oP, Q5, oQ, Q6 int32
	var Q7, gI, oR, gJ, oS, oT, gK, Q8, oU, Q9, oV, oW, oX, aI, Ra, Rb int32
	var c6, oY, oZ, o0, o1, Rc, o2, gL, o3, gM, Rd, o4, Re, o5, o6, o7 int32
	var gN, Rf, o8, o9, c7, gO, c8, pa, pb, pc, c9, gP, pd, pe, pf, pg int32
	var ph, pi, gQ, pj, da, pk, pl, gR, Rg, gS, Rh, db, pm, Ri, pn, Rj int32
	var Rk, gT, po, gU, pp, pq, gV, Rl, pr, Rm, ps, pt, pu, aJ, Rn, Ro int32
	var dc, pv, pw, px, py, Rp, pz, gW, pA, gX, Rq, pB, Rr, pC, pD, pE int32
	var gY, Rs, pF, pG, dd, gZ, de, pH, pI, pJ, pK, pL, Rt, Ru, df, pM int32
	var pN, pO, pP, Rv, g0, g1, pQ, pR, Rw, g2, Rx, pS, pT, Ry, pU, pV int32
	var pW, dg, Rz, pX, g3, g4, g5, bq, br, g6, g7, pY, pZ, p0, dh, aW int32
	var p1, p2, g8, p3, p4, g9, p5, p6, p7, p8, RA, RB, di, p9, qa, qb int32
	var qc, RC, aK, qd, ha, bs, hb, qe, hc, RD, qf, qg, RE, qh, qi, qj int32
	var S, RF, qk, dj, ak, bt, G, hd, he, ql, qm, dk, qn, qo, aX, qp int32
	var hf, qq, qr, bu, hg, hh, qs, qt, qu, dl, qv, qw, aY, hi, qx, qy int32
	var bv, hj, hk, qz, qA, qB, dm, qC, qD, aZ, hl, qE, qF, RG, dn, RH int32
	var aL, qG, qH, qI, qJ, RI, RJ, do, qK, qL, qM, qN, RK, aM, qO, hm int32
	var bw, hn, qP, ho, RL, qQ, qR, RM, qS, qT, qU, T, RN, qV, dp, al int32
	var bx, H, hp, hq, qW, qX, dq, qY, qZ, a0, q0, hr, q1, q2, by, hs int32
	var ht, q3, q4, q5, dr, q6, q7, a1, hu, q8, q9, bz, hv, hw, ra, rb int32
	var rc, ds, rd, re, a2, hx, rf, rg, RO, dt, RP, aN, rh, ri, rj, hy int32
	var hz, ac, rk, rl, rm, bA, bB, RQ, rn, ro, RR, RS, RT, RU, RV, RW int32
	var RX, RY, du, hA, am, an, rp, dv, rq, rr, rs, rt, ru, RZ, rv, rw int32
	var rx, ry, R0, hB, rz, rA, rB, rC, R1, rD, hC, bC, R2, rE, rF, R3 int32
	var rG, rH, R4, rI, rJ, R5, rK, rL, rM, dw, rN, hD, rO, rP, rQ, rR int32
	var rS, hE, rT, rU, rV, rW, rX, hF, rY, hG, rZ, r0, r1, r2, r3, r4 int32
	var r5, hH, bD, hI, r6, R6, r7, r8, r9, sa, hJ, bE, R7, sb, sc, R8 int32
	var sd, se, R9, sf, sg, Sa, sh, si, hK, sj, a3, hL, sk, sl, hM, sm int32
	var j, sn, hN, Sb, Sc, Sd, Se, Sf, Sg, Sh, Si, dx, hO, a4, so, sp int32
	var sq, sr, ss, st, su, sv, bF, bG, Sj, sw, sx, Sk, Sl, Sm, Sn, So int32
	var Sp, Sq, Sr, dy, hP, ad, sy, sz, hQ, Ss, St, Su, Sv, Sw, Sx, Sy int32
	var Sz, dz, hR, J, sA, dA, sB, dB, sC, sD, sE, sF, sG, SA, sH, sI int32
	var sJ, sK, SB, hS, sL, sM, sN, sO, SC, sP, hT, bH, SD, sQ, sR, SE int32
	var sS, sT, SF, sU, sV, SG, sW, sX, sY, dC, sZ, hU, s0, s1, s2, s3 int32
	var s4, hV, s5, s6, s7, s8, s9, hW, ta, hX, tb, tc, td, te, tf, hY int32
	var bI, hZ, tg, SH, th, ti, tj, tk, h0, bJ, SI, tl, tm, SJ, tn, to int32
	var SK, tp, tq, SL, tr, ts, h1, tt, a5, h2, tu, tv, h3, tw, tx, aO int32
	var ty, SM, tz, SN, SO, SP, SQ, SR, SS, ST, dD, h4, ao, tA, tB, tC int32
	var h5, tD, tE, dE, h6, tF, tG, aP, tH, SU, tI, SV, SW, SX, SY, SZ int32
	var S0, S1, dF, h7, ap, tJ, tK, tL, h8, tM, tN, dG, h9, tO, tP, S2 int32
	var tQ, S3, tR, tS, S4, tT, S5, S6, S7, S8, S9, Ta, Tb, dH, ia, a6 int32
	var tU, tV, tW, tX, tY, tZ, t0, t1, t2, ib, t3, dI, t4, t5, ic, Tc int32
	var id, Td, dJ, t6, Te, t7, Tf, Tg, ie, t8, ig, t9, ua, ih, Th, ub int32
	var Ti, uc, ud, ue, aQ, Tj, Tk, dK, uf, ug, uh, ui, Tl, uj, ii, uk int32
	var ij, Tm, ul, Tn, um, un, uo, ik, To, up, uq, dL, il, dM, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, uA, im, uB, dN, uC, uD, in, Tp, io int32
	var Tq, dO, uE, Tr, uF, Ts, Tt, ip, uG, iq, uH, uI, ir, Tu, uJ, Tv int32
	var uK, uL, uM, aR, Tw, Tx, dP, uN, uO, uP, uQ, Ty, uR, is, uS, it int32
	var Tz, uT, TA, uU, uV, uW, iu, TB, uX, uY, dQ, iv, dR, uZ, u0, u1 int32
	var aq, u2, TC, u3, TD, TE, TF, TG, TH, TI, TJ, dS, iw, a7, u4, u5 int32
	var u6, u7, u8, u9, va, TK, vb, TL, vc, ar, vd, ix, TM, TN, TO, TP int32
	var TQ, TR, TS, TT, dT, iy, a8, ve, vf, vg, vh, w, vi, vj, vk, vl int32
	var bK, bL, TU, vm, vn, TV, TW, TX, TY, TZ, T1, T2, T3, dU, iz, x int32
	var vo, vp, iA, T4, T5, T6, T7, T8, T9, Ua, Ub, dV, iB, k, vq, a9 int32
	var iC, ba, dW, vr, vs, vt, vu, Uc, vv, vw, vx, vy, Ud, iD, vz, vA int32
	var vB, vC, Ue, iE, vD, bM, Uf, vE, vF, Ug, vG, vH, Uh, vI, vJ, Ui int32
	var vK, vL, vM, dX, vN, iF, vO, vP, vQ, vR, iG, vS, iH, vT, vU, iI int32
	var vV, iJ, vW, vX, vY, vZ, iK, dY, v0, v1, v2, v3, Uj, v4, v5, v6 int32
	var Uk, iL, v7, v8, v9, wa, Ul, iM, wb, bN, Um, wc, wd, Un, we, wf int32
	var Uo, wg, wh, Up, wi, wj, wk, dZ, wl, iN, wm, wn, wo, iO, wp, wq int32
	var wr, ws, iP, wt, iQ, wu, wv, ww, iR, d0, wx, wy, wz, wA, Uq, wB int32
	var wC, wD, Ur, iS, wE, wF, wG, wH, Us, iT, wI, bO, Ut, wJ, wK, Uu int32
	var wL, wM, Uv, wN, wO, Uw, wP, wQ, wR, d1, wS, iU, wT, wU, wV, iV int32
	var wW, wX, wY, wZ, iW, w0, iX, w1, w2, w3, iY, w4, bP, iZ, w5, Ux int32
	var w6, w7, w8, i0, w9, bQ, Uy, xa, xb, Uz, xc, xd, UA, xe, xf, UB int32
	var xg, xh, i1, xi, bb, i2, xj, xk, xl, xm, xn, xo, xp, L, xq, xr int32
	var xs, xt, bR, bS, UC, xu, xv, UD, UE, UF, UG, UH, UI, UJ, UK, d2 int32
	var i3, A, t, bc, d3, xw, xx, xy, xz, UL, xA, xB, xC, xD, UM, i4 int32
	var xE, xF, xG, xH, UN, i5, xI, bT, UO, xJ, xK, UP, xL, xM, UQ, xN int32
	var xO, UR, xP, xQ, xR, d4, xS, i6, xT, xU, xV, xW, i7, xX, i8, xY int32
	var xZ, i9, x0, ja, x1, x2, x3, x4, x5, d5, jb, d6, x6, x7, x8, x9 int32
	var US, ya, yb, yc, UT, jc, yd, ye, yf, yg, UU, jd, yh, bU, UV, yi int32
	var yj, UW, yk, yl, UX, ym, yn, UY, yo, yp, yq, d7, yr, je, ys, yt int32
	var yu, jf, yv, yw, yx, yy, jg, yz, jh, yA, yB, yC, ji, d8, yD, yE int32
	var yF, yG, UZ, yH, yI, yJ, U0, jj, yK, yL, yM, yN, U1, jk, yO, bV int32
	var U2, yP, yQ, U3, yR, yS, U4, yT, yU, U5, yV, yW, yX, d9, yY, jl int32
	var yZ, y0, y1, jm, y2, y3, y4, y5, jn, y6, jo, y7, y8, y9, jp, za int32
	var bW, jq, zb, U6, zc, zd, ze, jr, zf, bX, U7, zg, zh, U8, zi, zj int32
	var U9, zk, zl, Va, zm, zn, js, zo, bd, jt, zp, zq, zr, zs, zt, aS int32
	var zu, ju, Vb, Vc, Vd, Ve, Vf, Vg, Vh, Vi, ea, jv, as, zv, zw, zx int32
	var jw, zy, y, zz, zA, zB, zC, bY, bZ, Vj, zD, zE, Vk, Vl, Vm, Vn int32
	var Vo, Vp, Vq, Vr, eb, jx, q, zF, zG, jy, Vs, Vt, Vu, Vv, Vw, Vx int32
	var Vy, Vz, ec, jz, h, zH, be, jA, at, ed, zI, VA, jB, zJ, VB, zK int32
	var VC, zL, VD, jC, zM, zN, VE, zO, VF, jD, zP, b0, VG, zQ, zR, VH int32
	var zS, zT, VI, zU, zV, VJ, zW, zX, ee, zY, zZ, z0, b1, z1, z2, z3 int32
	var z4, z5, z6, jE, z7, jF, z8, z9, Aa, jG, ef, Ab, VK, jH, Ac, VL int32
	var Ad, VM, Ae, VN, jI, Af, Ag, VO, Ah, VP, jJ, Ai, b2, VQ, Aj, Ak int32
	var VR, Al, Am, VS, An, Ao, VT, Ap, Aq, eg, Ar, As, At, Au, Av, Aw int32
	var Ax, jK, Ay, Az, AA, jL, AB, AC, AD, AE, AF, jM, eh, AG, VU, jN int32
	var AH, VV, AI, VW, AJ, VX, jO, AK, AL, VY, AM, VZ, jP, AN, b3, V0 int32
	var AO, AP, V1, AQ, AR, V2, AS, AT, V3, AU, AV, ei, AW, AX, AY, AZ int32
	var A0, A1, A2, jQ, A3, A4, A5, jR, A6, A7, A8, A9, Ba, jS, ej, Bb int32
	var V4, jT, Bc, V5, Bd, V6, Be, V7, jU, Bf, Bg, V8, Bh, V9, Bi, jV int32
	var Bj, b4, Wa, Bk, Bl, Wb, Bm, Bn, Wc, Bo, Bp, Wd, Bq, Br, ek, Bs int32
	var Bt, Bu, Bv, Bw, Bx, By, jW, Bz, BA, BB, jX, BC, BD, BE, BF, BG int32
	var BH, el, jY, BI, N, BJ, BK, BL, BM, b5, b6, We, BN, BO, Wf, Wg int32
	var Wh, Wi, Wj, Wk, Wl, Wm, em, jZ, u, o, au, en, BP, Wn, j0, BQ int32
	var Wo, BR, Wp, BS, Wq, j1, BT, BU, Wr, BV, Ws, j2, BW, b7, Wt, BX int32
	var BY, Wu, BZ, B0, Wv, B1, B2, Ww, B3, B4, eo, B5, B6, B7, b8, B8 int32
	var B9, Ca, Cb, Cc, Cd, j3, Ce, j4, Cf, Cg, Ch, Ci, ep, j5, eq, Cj int32
	var Wx, j6, Ck, Wy, Cl, Wz, Cm, WA, j7, Cn, Co, WB, Cp, WC, j8, Cq int32
	var b9, WD, Cr, Cs, WE, Ct, Cu, WF, Cv, Cw, WG, Cx, Cy, er, Cz, CA int32
	var CB, CC, CD, CE, CF, j9, CG, CH, CI, ka, CJ, CK, CL, CM, CN, kb int32
	var es, CO, WH, kc, CP, WI, CQ, WJ, CR, WK, kd, CS, CT, WL, CU, WM int32
	var ke, CV, ca, WN, CW, CX, WO, CY, CZ, WP, C0, C1, WQ, C2, C3, et int32
	var C4, C5, C6, C7, C8, C9, Da, kf, Db, Dc, Dd, kg, De, Df, Dg, Dh int32
	var Di, kh, eu, Dj, WR, ki, Dk, WS, Dl, WT, Dm, WU, kj, Dn, Do, WV int32
	var Dp, WW, Dq, kk, Dr, cb, WX, Ds, Dt, WY, Du, Dv, WZ, Dw, Dx, W0 int32
	var Dy, Dz, ev, DA, DB, DC, DD, DE, DF, DG, kl, DH, DI, DJ, km, DK int32
	var DL, DM, DN, DO, DP, aT, DQ, kn, W1, W2, W3, W4, W5, W6, W7, W8 int32
	var ew, ko, av, DR, DS, DT, kp, DU, z, DV, DW, DX, DY, cc, cd, W9 int32
	var DZ, D0, Xa, Xb, Xc, Xd, Xe, Xf, Xg, Xh, ex, kq, r, D1, D2, kr int32
	var Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp, ey, ks, i, D3, bf, kt, aw, ez int32
	var D4, Xq, ku, D5, Xr, D6, Xs, D7, Xt, kv, D8, D9, Xu, Ea, Xv, kw int32
	var Eb, ce, Xw, Ec, Ed, Xx, Ee, Ef, Xy, Eg, Eh, Xz, Ei, Ej, eA, Ek int32
	var El, Em, cf, En, Eo, Ep, Eq, Er, Es, kx, Et, ky, Eu, Ev, Ew, kz int32
	var eB, Ex, XA, kA, Ey, XB, Ez, XC, EA, XD, kB, EB, EC, XE, ED, XF int32
	var kC, EE, cg, XG, EF, EG, XH, EH, EI, XI, EJ, EK, XJ, EL, EM, eC int32
	var EN, EO, EP, EQ, ER, ES, ET, kD, EU, EV, EW, kE, EX, EY, EZ, E0 int32
	var E1, kF, eD, E2, XK, kG, E3, XL, E4, XM, E5, XN, kH, E6, E7, XO int32
	var E8, XP, kI, E9, ch, XQ, Fa, Fb, XR, Fc, Fd, XS, Fe, Ff, XT, Fg int32
	var Fh, eE, Fi, Fj, Fk, Fl, Fm, Fn, Fo, kJ, Fp, Fq, Fr, kK, Fs, Ft int32
	var Fu, Fv, Fw, kL, eF, Fx, XU, kM, Fy, Fz, XV, FA, XW, FB, XX, kN int32
	var FC, FD, XY, FE, XZ, FF, kO, FG, ci, X0, FH, FI, X1, FJ, FK, X2 int32
	var FL, FM, X3, FN, FO, eG, FP, FQ, FR, FS, FT, FU, FV, FW, kP, FX int32
	var FY, FZ, kQ, F0, F1, F2, F3, F4, F5, eH, kR, F6, O, F7, F8, F9 int32
	var Ga, cj, ck, X4, Gb, Gc, X5, X6, X7, X8, X9, Ya, Yb, Yc, eI, kS int32
	var v, p, ax, eJ, Gd, Yd, kT, Ge, Ye, Gf, Yf, Gg, Yg, kU, Gh, Gi int32
	var Yh, Gj, Yi, kV, Gk, cl, Yj, Gl, Gm, Yk, Gn, Go, Yl, Gp, Gq, Ym int32
	var Gr, Gs, eK, Gt, Gu, Gv, cm, Gw, Gx, Gy, Gz, GA, GB, kW, GC, kX int32
	var GD, GE, GF, GG, eL, kY, eM, GH, Yn, kZ, GI, Yo, GJ, Yp, GK, Yq int32
	var k0, GL, GM, Yr, GN, Ys, k1, GO, cn, Yt, GP, GQ, Yu, GR, GS, Yv int32
	var GT, GU, Yw, GV, GW, eN, GX, GY, GZ, G2, G3, G4, G5, k2, G6, G7 int32
	var G8, k3, G9, Ha, Hb, Hc, Hd, k4, eO, He, Yx, k5, Hf, Yy, Hg, Yz int32
	var Hh, YA, k6, Hi, Hj, YB, Hk, YC, k7, Hl, co, YD, Hm, Hn, YE, Ho int32
	var Hp, YF, Hq, Hr, YG, Hs, Ht, eP, Hu, Hv, Hw, Hx, Hy, Hz, HA, k8 int32
	var HB, HC, HD, k9, HE, HF, HG, HH, HI, la, eQ, HJ, YH, lb, HK, HL int32
	var YI, HM, YJ, HN, YK, lc, HO, HP, YL, HQ, YM, HR, ld, HS, cp, YN int32
	var HT, HU, YO, HV, HW, YP, HX, HY, YQ, HZ, H0, eR, H1, H2, H3, H4 int32
	var H5, H6, H7, H8, le, H9, Ia, Ib, lf, Ic, Id, Ie, If, Ig, YR, Ih int32
	var YS, Ii, Ij, Ik, YT, YU, eS, Il, Im, In, Io, YV, lg, lh, Ip, Iq int32
	var li, YW, Ir, Is, YX, It, Iu, Iv, eT, YY, Iw, Ix, ay, lj, cq, lk int32
	var Iy, ll, Iz, eU, IA, IB, bg, IC, lm, ID, IE, YZ, eV, Y0, ln, IF int32
	var IG, IH, II, Y1, Y2, eW, IJ, IK, IL, IM, Y3, lo, lp, IN, IO, lq int32
	var Y4, IP, IQ, Y5, IR, IS, IT, eX, Y6, IU, IV, az, lr, cr, ls, IW int32
	var lt, IX, eY, IY, IZ, bh, I0, lu, I1, I2, Y7, eZ, Y8, lv, I3, I4 int32
	var e0, lw, lx, ly, ae, I5, I6, I7, cs, ct, Y9, I8, I9, Za, Zb, Zc int32
	var Zd, Ze, Zf, Zg, Zh, e1, lz, U, V, e2, e3, Ja, Zi, e4, Jb, Zj int32
	var Jc, Zk, Jd, Zl, lA, Je, Jf, Zm, Jg, Zn, Jh, lB, cu, Zo, Ji, Jj int32
	var Zp, Jk, Jl, Zq, Jm, Jn, Zr, Jo, Jp, e5, Jq, Jr, Js, e6, Jt, Ju int32
	var e7, Jv, Jw, Jx, lC, Jy, lD, Jz, JA, JB, JC, JD, lE, e8, JE, Zs int32
	var lF, JF, Zt, JG, Zu, JH, Zv, lG, JI, JJ, Zw, JK, Zx, JL, JM, lH int32
	var cv, Zy, JN, JO, Zz, JP, JQ, ZA, JR, JS, ZB, JT, JU, e9, JV, JW int32
	var JX, JY, JZ, J0, fa, J1, J2, J3, J4, lI, J5, lJ, J6, J7, J8, l int32
	var J9, lK, ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, fb, lL, aA, Ka, Kb, Kc int32
	var lM, lN, Kd, Ke, Kf, Kg, cw, cx, ZK, Kh, Ki, ZL, ZM, ZN, ZO, ZP int32
	var ZQ, ZR, ZS, fc, lO, P, Kj, Kk, lP, ZT, ZU, ZV, ZW, ZX, ZY, ZZ int32
	var Z0, fd, lQ, D, Kl, fe, ff, fg, Km, Z1, fh, Kn, Z2, Ko, Z3, Kp int32
	var Z4, lR, Kq, Kr, Z5, Ks, Z6, Kt, lS, cy, Z7, Ku, Kv, Z8, Kw, Kx int32
	var Z9, Ky, Kz, aaa, KA, KB, fi, KC, KD, KE, fj, KF, KG, fk, KH, KI int32
	var KJ, lT, KK, lU, KL, KM, KN, lV, fl, KO, aab, lW, KP, aac, KQ, aad int32
	var KR, aae, lX, KS, KT, aaf, KU, aag, KV, KW, lY, cz, aah, KX, KY, aai int32
	var KZ, K0, aaj, K1, K2, aak, K3, K4, fm, K5, K6, K7, K8, K9, La, fn int32
	var Lb, Lc, Ld, Le, lZ, Lf, l3, Lg, Lh, Li, Lj, Lk, Ll, aal, aam, fo int32
	var Lm, Ln, Lo, Lp, aan, l4, l5, Lq, Lr, aao, l6, aap, Ls, Lt, aaq, Lu int32
	var Lv, Lw, fp, aar, Lx, l7, l8, l9, cA, cB, ma, mb, Ly, Lz, LA, fq int32
	var bi, LB, LC, mc, LD, LE, md, LF, LG, fr, me, mf, mg, af, LH, LI int32
	var LJ, cC, cD, aas, LK, LL, aat, aau, aav, aaw, aax, aay, aaz, aaA, fs, mh int32
	var W, X, ft, fu, LM, aaB, fv, LN, aaC, LO, aaD, LP, aaE, mi, LQ, LR int32
	var aaF, LS, aaG, LT, mj, cE, aaH, LU, LV, aaI, LW, LX, aaJ, LY, LZ, aaK int32
	var L0, L2, fw, L4, L6, Ma, fx, Mb, Mc, fy, Md, Me, Mf, mk, Mg, ml int32
	var Mh, Mi, Mj, Mk, Ml, mm, fz, Mm, aaL, Mn, mn, Mo, aaM, Mp, aaN, Mq int32
	var aaO, mo, Mr, Ms, aaP, Mt, aaQ, Mu, Mv, mp, cF, aaR, Mw, Mx, aaS, My int32
	var Mz, aaT, MA, MB, aaU, MC, MD, fA, ME, MF, MG, MH, MI, MJ, MK, fB int32
	var ML, MM, MN, MO, mq, MP, mr, MQ, MR, MS, n, MT, ms, aaV, aaW, aaX int32
	var aaY, aaZ, aa0, aa1, aa2, fC, mt, aB, MU, MV, MW, mu, mv, MX, MY, MZ int32
	var M0, cG, cH, aa3, M1, M2, aa4, aa5, aa6, aa7, aa8, aa9, aba, abb, fD, mw int32
	var Q, M3, M4, mx, abc, abd, abe, abf, abg, abh, abi, abj, fE, my, E, M5 int32
	var fF, fG, fH, M6, abk, fI, M7, abl, M8, abm, M9, abn, mz, Na, Nb, abo int32
	var Nc, abp, Nd, mA, cI, abq, Ne, Nf, abr, Ng, Nh, abs, Ni, Nj, abt, Nk int32
	var Nl, fJ, Nm, Nn, No, fK, Np, Nq, fL, Nr, Ns, Nt, mB, Nu, mC, Nv int32
	var Nw, Nx, mD, fM, Ny, abu, Nz, mE, NA, abv, NB, abw, NC, abx, mF, ND int32
	var NE, aby, NF, abz, NG, NH, mG, cJ, abA, NI, NJ, abB, NK, NL, abC, NM int32
	var NN, abD, NO, NP, fN, NQ, NR, NS, NT, NU, NV, NW, fO, NX, NY, NZ int32
	var N0, mH, N1, mI, N2, N3, N4, g, bj, bk, abE, fP, abF, fQ, fR, abG int32
	var fS, abH, bl, bm, abI, fT, abJ, abK, abL, abM, N5, abN, abO, abP, abQ, mJ int32
	var aC, fU, abR, abS, abT, N6, N7, N8, N9, mK, Oa, abU, Ob, abV, abW, mL int32
	var cK, Oc, mM, abX, abY, Od, Oe, Of, Og, mN, mO, Oh, Oi, abZ, mP, ab0 int32
	var Oj, Ok, fV, Ol, Om, ab1, ab2, On, Oo, fW, Op, mQ, ab3, ab4, Oq, ab5 int32
	var ab6, cL, Or, ab7, ab8, ab9, Os, Ot, Ou, aca, acb, acc, acd, cM, ace, acf int32
	var mR, acg, ach, aci, acj, mS, ack, acl, Ov, Ow, acm, acn, aco, Ox, Oy, Oz int32
	var acp, OA, acq, acr, acs, act, acu, fX, cN, acv, acw, acx, acy, aD, K, Y int32
	var OB, mT, aE, mU, acz, acA, OC, mV, acB, acC, acD, fY, fZ, acE, f0, acF int32
	var f1, OD, OE, mW, acG, f2, OF, OG, OH, acH, OI, OJ, OK, OL, OM, ON int64
	var OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0, O1, O2, O3 int64
	var O4, O5, acI, acJ, acK, acL, mX, cO, acM, acN, acO, mY, O6, O7, O8, acP int64
	var acQ, acR, acS, acT int64
	_, _, _ = Pe, Ph, acB
	B = 0
	O9 = m.G0
	e = O9 - 336
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = ag
	if ag != 0 {
		goto cp
	}
cq:
	Pl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 32 | 4
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 34359738368
	f1 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = f1
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = f1
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = f1
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f3
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 25358492
	*(*uint8)(unsafe.Add(a, uint32(e)+220)) = uint8(f3)
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = f3
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = l0
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = f1
	Z = e + 96
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = Z
	bo = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Pl
	f4 = l2 + 16
	if l1 != 0 {
		goto cr
	}
	cP = 8637704
cs:
	OD = *(*int64)(unsafe.Add(a, uint32(cP)))
	OE = OD & -4294967296
	if OE == -523986010112 {
		goto s
	}
	if OE != -498216206336 {
		goto x
	}
	f5 = base.I32_wrap_i64(OD)
	m0 = *(*int32)(unsafe.Add(a, uint32(f5)))
	Pm = *(*int32)(unsafe.Add(a, uint32(m0)))
	f6 = *(*int32)(unsafe.Add(a, uint32(Pm)))
	if base.B2i32(f6 == 25515568)|base.B2i32(f6 == 25515592) != 0 {
		goto s
	}
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(m0)+4)))
	if Pn&48 == 0 {
		goto ct
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if m2 == 0 {
		goto x
	}
	Pr = *(*int32)(unsafe.Add(a, uint32(m2)+28))
	if Pr != 0 {
		goto s
	}
x:
	m3 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 8, m3, 1)
	a = m.M
	b = m.StepsLeft
	aD = m3
	K = e
	Y = Z
e:
	*(*int32)(unsafe.Add(a, uint32(K)+84)) = 0
	OB = *(*int32)(unsafe.Add(a, uint32(K)+80))
	if OB == Y {
		mT = aD
		aE = K
		mU = Y
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, OB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 8
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = Y
	mT = aD
	aE = K
	mU = Y
aN:
	*(*int32)(unsafe.Add(a, uint32(aE)+32)) = 25358492
	acz = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	acA = *(*int32)(unsafe.Add(a, uint32(aE)+40))
	*(*int32)(unsafe.Add(a, uint32(acz))) = acA
	OC = *(*int32)(unsafe.Add(a, uint32(aE)+80))
	if mU != OC {
		goto cu
	}
cv:
	mV = *(*int32)(unsafe.Add(a, uint32(aE)+236))
	if mV != 0 {
		goto cw
	}
cx:
	m.G0 = aE + 336
	m.StepsLeft = b
	return mT
cp:
	Pa = 8507046
	Pb = 8408719
	Pc = e + 236
	mZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	Pd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(Pd) <= uint32(mZ) {
		goto cy
	}
cz:
	Pe = 4
	Pf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+4))))
	bn = Pf + mZ*40
	Pg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bn))), uint32(Pa))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bn)+4)), uint32(Pb))
	Ph = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bn)+8)), uint32(Pc))
	Pi = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bn)+32)), uint32(Pi))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bn)+24)), uint32(Pg))
	Pj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	Pk = Pj + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+8)), uint32(Pk))
	goto cq
cy:
	m.StepsLeft = b - 1
	Fn5250(m, ag)
	a = m.M
	b = m.StepsLeft
	goto cz
t:
	acE = m.G0
	f0 = acE - 16
	m.G0 = f0
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(f0))) = fZ
	m.StepsLeft = b - 1
	acF = Fn10873(m, 8584077, f0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = acF
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mW&-4294967296 == -498216206336 {
		goto cA
	}
	f2 = mW
cB:
	nc = 0
	if 18446743528248705024 <= uint64(f2) {
		goto cC
	}
	nd = nc
cD:
	switch nd {
	case 0, 2:
		ab = 8463970
		goto c
	default:
	case 4:
		goto cE
	case 6:
		goto cF
	case 8:
		goto cG
	case 10:
		goto cH
	case 12:
		goto cI
	case 13:
		goto cJ
	case 14:
		goto cK
	case 15:
		goto cL
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	cP = f4
	goto cs
ct:
	m1 = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	Po = *(*int32)(unsafe.Add(a, uint32(m1)))
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+132))
	m.StepsLeft = b - 1
	Pq = m.T0[Pp].(func(*base.Module, int32, int32) int32)(m, m1, f5)
	a = m.M
	b = m.StepsLeft
	if Pq == 0 {
		goto x
	}
	goto s
y:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 25358472
	ab3 = *(*int32)(unsafe.Add(a, uint32(e)+244))
	ab4 = *(*int32)(unsafe.Add(a, uint32(e)+248))
	*(*int32)(unsafe.Add(a, uint32(ab3))) = ab4
	Oq = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if mJ != Oq {
		goto cM
	}
cN:
	ab5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(ab5))) = ab6
	cL = 0
	if mQ == cL {
		aD = cL
		K = e
		Y = Z
		goto e
	}
	Or = e + 48
	ab7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 260
	cO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+296)) = cO
	*(*int64)(unsafe.Add(a, uint32(e)+288)) = cO
	*(*int64)(unsafe.Add(a, uint32(e)+280)) = cO
	*(*int64)(unsafe.Add(a, uint32(e)+272)) = cO
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = bo
	ab8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+248)) = uint8(ab8)
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = ab7
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = e + 288
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cO
	ab9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab9
	if l1 != 0 {
		goto cO
	}
	OA = 1
	m.StepsLeft = b - 1
	acq = Fn6147(m, Or)
	a = m.M
	b = m.StepsLeft
	switch acq - OA {
	case 0:
		goto aO
	case 1, 2:
		goto cP
	default:
		fX = OA
		cN = cL
	}
z:
	acv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	acw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(acv))) = acw
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 25358400
	acx = *(*int32)(unsafe.Add(a, uint32(e)+260))
	acy = *(*int32)(unsafe.Add(a, uint32(e)+264))
	*(*int32)(unsafe.Add(a, uint32(acx))) = acy
	if fX == 0 {
		mT = cN
		aE = e
		mU = Z
		goto aN
	}
	aD = cN
	K = e
	Y = Z
	goto e
cQ:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	mQ = 0
	goto y
cR:
	Op = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, Op, 1)
	a = m.M
	b = m.StepsLeft
	aD = Op
	K = e
	Y = Z
	goto e
aP:
	PQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = PQ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	ne = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if ne != 0 {
		d = ne
		goto u
	}
	aV = 0
	PR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(PR-16))))
	if PS&8 != 0 {
		ah = aV
		goto d
	}
	OF = *(*int64)(unsafe.Add(a, uint32(C+16)))
	if OF&-4294967296 == -515396075520 {
		ah = aV
		goto d
	}
	nf = base.I32_wrap_i64(OF)
	if nf == 0 {
		ah = aV
		goto d
	}
	OG = *(*int64)(unsafe.Add(a, uint32(nf+40)))
	if base.B2i32(OG&8 == 0) == 0 {
		goto cS
	}
	if OG&16 == 0 {
		ah = aV
		goto d
	}
	PT = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if PT != 0 {
		ah = aV
		goto d
	}
	PU = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if PU != 0 {
		ah = aV
		goto d
	}
	PV = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if PV != 0 {
		ah = 1
		goto d
	}
	PW = *(*int32)(unsafe.Add(a, uint32(C - -64)))
	ah = base.B2i32(PW != 0)
d:
	ng = ah
cT:
	if ng != 0 {
		goto cU
	}
	cS = 0
	PX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(PX-16))))
	if PY&8 == cS {
		d = cS
		goto u
	}
	nh = *(*int32)(unsafe.Add(a, uint32(C+16)))
	PZ = *(*int32)(unsafe.Add(a, uint32(nh)))
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)))
	P1 = *(*int32)(unsafe.Add(a, uint32(P0)))
	if P1 != 25489056 {
		d = cS
		goto u
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if P2 == 0 {
		d = cS
		goto u
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(nh+16)))
	P4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P3)+8))))
	P5 = *(*int32)(unsafe.Add(a, uint32(C+32)))
	P6 = *(*int32)(unsafe.Add(a, uint32(C)))
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)))
	bp = *(*int32)(unsafe.Add(a, uint32(P7)))
	if base.B2i32(uint32(bp) < 25493792)|base.B2i32(25494656 <= uint32(bp)) != 0 {
		goto cV
	}
	ni = 25494368
	if uint32(bp) < uint32(ni) {
		goto cW
	}
	nj = ni
cX:
	if uint32(bp) < 25494080 {
		goto cY
	}
	nk = nj
cZ:
	f9 = base.I32_div_s(bp-nk, int32(24))
	if base.B2i32(14 < uint32(f9))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(f9)%32))&1 == 0) != 0 {
		goto c0
	}
	P8 = *(*int32)(unsafe.Add(a, uint32(f9<<2)+uint32(_consts[6])))
	nl = P8
c1:
	P9 = base.I32_div_u_s(P4-P5, nl)
	d = P9
u:
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Qa = *(*int32)(unsafe.Add(a, uint32(f)))
	Qb = *(*int32)(unsafe.Add(a, uint32(Qa)))
	nm = *(*int32)(unsafe.Add(a, uint32(Qb)))
	if base.B2i32(uint32(nm) < 25494080)|base.B2i32(25494368 <= uint32(nm)) != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, 0, 1)
	a = m.M
	b = m.StepsLeft
A:
	abO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	abP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(abO))) = abP
	aD = 0
	K = e
	Y = Z
	goto e
cA:
	aU = base.I32_wrap_i64(mW)
	m4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	Ps = *(*int32)(unsafe.Add(a, uint32(m4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Ps)))
	if base.B2i32(25493792 <= uint32(cQ))&base.B2i32(uint32(cQ) < 25494656) != 0 {
		C = aU
		goto aP
	}
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+4)))
	if Pt&48 != 0 {
		cR = cQ
		f8 = aU
		goto aQ
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)+4))
	if Pv != 25437567 {
		cR = cQ
		f8 = aU
		goto aQ
	}
	aa = aU
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(m5)+4)))
	if Pw&48 != 0 {
		goto c4
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	Px = *(*int32)(unsafe.Add(a, uint32(m6)+4))
	if Px != 25437567 {
		goto c5
	}
	Py = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)+4))
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+672))
	PA = *(*int32)(unsafe.Add(a, uint32(m5)))
	PB = *(*int32)(unsafe.Add(a, uint32(PA)))
	if Pz == PB {
		goto c6
	}
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(m6)+9)))
	if PC != 0 {
		aF = 0
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if F == 0 {
		aF = F
		goto f
	}
	f7 = F & -1048576
	PD = *(*int32)(unsafe.Add(a, uint32(f7)))
	if PD != 0 {
		aF = F
		goto f
	}
	m7 = f7 - -64
	PE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m7+int32(uint32(F)>>6)&16380-256)))))
	m8 = int32(uint32(F) >> 3)
	if int32(uint32(PE)>>(uint(m8)%32))&1 != 0 {
		aF = F
		goto f
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(f7)+32))
	PF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m9)+8))))
	if PF != 0 {
		goto c7
	}
	PG = *(*int32)(unsafe.Add(a, uint32(m9)+12))
	if PG == 1 {
		aF = F
		goto f
	}
	na = 1
	nb = m8&131071 + na
	PH = 0
	PI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m7+int32(uint32(nb)>>3)&32764-256)))))
	if int32(uint32(PI)>>(uint(nb)%32))&na == PH {
		aF = F
		goto f
	}
	m.StepsLeft = b - 1
	Fn3593(m, F)
	a = m.M
	b = m.StepsLeft
	aF = F
f:
	R = aF
v:
	if R != 0 {
		goto c8
	}
c9:
	if R == 0 {
		goto cR
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(R)))
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	PL = *(*int32)(unsafe.Add(a, uint32(PK)))
	cR = PL
	f8 = R
aQ:
	if base.B2i32(uint32(cR) < 25494656)&base.B2i32(25493792 <= uint32(cR)) != 0 {
		C = f8
		goto aP
	}
	acG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f2 = acG
	goto cB
c4:
	R = aa
	goto v
c5:
	R = aa
	goto v
c6:
	R = aa
	goto v
c7:
	m.StepsLeft = b - 1
	Fn3537(m, F)
	a = m.M
	b = m.StepsLeft
	R = F
	goto v
c8:
	if R != aa {
		aa = R
		goto c3
	}
	goto c9
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = 8408719
	m.StepsLeft = b - 1
	Fn11038(m, l0, 46, e, 3)
	a = m.M
	b = m.StepsLeft
	aD = nc
	K = e
	Y = Z
	goto e
cG:
	ab = 8477382
	goto c
cH:
	ab = 8534366
	goto c
cI:
	PM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f2))))
	PN = *(*int32)(unsafe.Add(a, uint32(PM)))
	PO = *(*int32)(unsafe.Add(a, uint32(PN)))
	PP = *(*int32)(unsafe.Add(a, uint32(PO)))
	ab = PP
	goto c
cJ:
	ab = 8411591
	goto c
cL:
	ab = 8479425
	goto c
cK:
	ab = 8493787
	goto c
cE:
	ab = 8480040
	goto c
cF:
	ab = 8529440
	goto c
cC:
	nd = base.I32_wrap_i64(int64(uint64(f2)>>32)) & 15
	goto cD
da:
	abQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = e + 240 | 4
	*(*int64)(unsafe.Add(a, uint32(e)+260)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 25358472
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = bo
	mJ = e + 272
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = mJ
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = abQ
	aC = e + 256
	fU = d << (uint(base.B2i32(8 < uint32(d))) % 32)
	if 9 <= uint32(fU) {
		goto db
	}
	N6 = 0
	N7 = mJ
dc:
	N8 = 3
	N9 = N7 + N6<<(uint(N8)%32)
	mK = N9
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(mK))) = -523986010112
	Oa = mK + 8
	if uint32(Oa) < uint32(N9+fU<<(uint(N8)%32)) {
		mK = Oa
		goto dd
	}
	abU = *(*int32)(unsafe.Add(a, uint32(e)+260))
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = int32(int64(abU) + int64(fU))
	Ob = 0
	abV = *(*int32)(unsafe.Add(a, uint32(e)+256))
	m.StepsLeft = b - 1
	abW = Fn6146(m, l0, e+24, d, abV)
	a = m.M
	b = m.StepsLeft
	if abW == Ob {
		mQ = Ob
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = d
	acK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(e)+172)) = uint32(acK)
	mL = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mL
	cK = e + 80
	Oc = *(*int32)(unsafe.Add(a, uint32(cK)))
	mM = e + 96
	if Oc != mM {
		goto de
	}
df:
	abX = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = abX
	abY = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = abY
	Od = *(*int32)(unsafe.Add(a, uint32(aC)))
	Oe = e + 272
	if Od == Oe {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = Od
	*(*int32)(unsafe.Add(a, uint32(aC))) = Oe
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = 34359738368
aR:
	abZ = *(*int32)(unsafe.Add(a, uint32(e)+168))
	mP = 0
	ab0 = *(*int32)(unsafe.Add(a, uint32(mL)))
	Oj = *(*int32)(unsafe.Add(a, uint32(ab0)))
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)))
	if base.B2i32(Ok != 25515568)&base.B2i32(Ok != 25515592) != 0 {
		fW = mP
		goto B
	}
	mX = *(*int64)(unsafe.Add(a, uint32(mL+16)))
	if base.B2i32(mX&224 == 0)|base.B2i32(mX&7 == 3) != 0 {
		fW = mP
		goto B
	}
	fV = base.I32_wrap_i64(mX)
	if fV&128 != 0 {
		goto dh
	}
	Ol = 0
di:
	if Ol|base.B2i32(24641535 < uint32(fV)) != 0 {
		fW = mP
		goto B
	}
	Om = 1
	ab1 = *(*int32)(unsafe.Add(a, uint32(Oj)+4))
	ab2 = *(*int32)(unsafe.Add(a, uint32(abZ)+88))
	if ab1 == ab2 {
		goto dj
	}
	On = Om
dk:
	if 196608 <= uint32(fV) {
		goto dl
	}
	Oo = On
dm:
	fW = Oo
B:
	*(*uint8)(unsafe.Add(a, uint32(e)+221)) = uint8(fW)
	mQ = 1
	goto y
c2:
	if 2 <= uint32(d) {
		goto dn
	}
do:
	acI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = acI | -498216206336
	abK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	abL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(abK))) = abL
	acJ = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = acJ
	aD = 1
	K = e
	Y = Z
	goto e
cU:
	nn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Qc = *(*int32)(unsafe.Add(a, uint32(nn)+12))
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(Qc-16))))
	if Qd&8 != 0 {
		goto C
	}
	OH = *(*int64)(unsafe.Add(a, uint32(nn+16)))
	if OH&-4294967296 == -515396075520 {
		goto C
	}
	no = base.I32_wrap_i64(OH)
	if no == 0 {
		goto C
	}
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(no+40))))
	if Qe&8 != 0 {
		np = 602
		goto dp
	}
C:
	np = 605
dp:
	m.StepsLeft = b - 1
	Fn11038(m, l0, np, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto A
cS:
	ng = 1
	goto cT
c0:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	nl = 1
	goto c1
cW:
	nj = 25494080
	goto cX
cY:
	nk = 25493792
	goto cZ
dq:
	if 0 <= d {
		goto da
	}
	if l0 != 0 {
		goto dr
	}
ds:
	goto A
dn:
	acH = int64(*(*uint32)(unsafe.Add(a, uint32(cP)+4)))
	if acH<<32 != -523986010112 {
		goto dq
	}
	s = 0
	Qf = m.G0
	c = Qf - 1040
	m.G0 = c
	Qg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg-16)))
	I = Qh & 8
	Qi = *(*int32)(unsafe.Add(a, uint32(f)))
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)))
	ga = *(*int32)(unsafe.Add(a, uint32(Qj)))
	nq = 25494368
	if uint32(ga) < uint32(nq) {
		goto dt
	}
	nr = nq
du:
	if uint32(ga) < 25494080 {
		goto dv
	}
	ns = nr
dw:
	Qk = base.I32_div_s(ga-ns, int32(24))
	switch Qk {
	case 0:
		goto dx
	case 1:
		goto dy
	case 2:
		goto dz
	case 3:
		goto dA
	case 4:
		goto dB
	case 5:
		goto dC
	case 6:
		goto dD
	case 7:
		goto dE
	case 8:
		goto dF
	case 9:
		goto dG
	case 10:
		goto dH
	case 11:
		goto dI
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	if g == 0 {
		goto A
	}
	goto do
g:
	abI = m.G0
	fT = abI - 16
	m.G0 = fT
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(fT))) = bm
	m.StepsLeft = b - 1
	abJ = Fn10873(m, 8584077, fT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = abJ
	base.Wasm_trap_unreachable()
	for {
	}
w:
	abG = m.G0
	fS = abG - 16
	m.G0 = fS
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(fS))) = fR
	m.StepsLeft = b - 1
	abH = Fn10873(m, 8584077, fS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = abH
	base.Wasm_trap_unreachable()
	for {
	}
h:
	abE = m.G0
	fP = abE - 16
	m.G0 = fP
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(fP))) = bk
	m.StepsLeft = b - 1
	abF = Fn10873(m, 8584077, fP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = abF
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 1040
	goto dJ
a:
	g = 1
	goto b
dK:
	n = d << 1
	if uint32(d) <= 64 {
		goto dL
	}
	MX = 1
	MY = 0
	if n == MY {
		cG = MY
		goto aS
	}
	O5 = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(MX)
	MZ = base.I32_wrap_i64(O5)
	if uint32(n|MX) < 65536 {
		cG = MZ
		goto aS
	}
	if base.I32_wrap_i64(int64(uint64(O5)>>32)) != 0 {
		goto dM
	}
	M0 = MZ
dN:
	cG = M0
aS:
	m.StepsLeft = b - 1
	cH = Fn1061(m, cG)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto aT
	}
	aa3 = int32(*(*uint8)(unsafe.Add(a, uint32(cH-4))))
	M1 = 0
	if base.B2i32(aa3&3 == M1)|base.B2i32(cG == M1) != 0 {
		goto aT
	}
	base.MemoryFill(m, cH, int32(0), cG)
aT:
	if cH == 0 {
		goto dO
	}
	Q = cH
dP:
	M3 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	m.StepsLeft = b - 1
	M4 = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if M4 == 0 {
		goto dQ
	}
	E = M4
dR:
	M5 = 0
	fF = base.B2i32(n == M5)
	if fF == M5 {
		goto dS
	}
dT:
	base.MemoryFill(m, c, int32(0), int32(1028))
	fG = d - 1
	if fG != 0 {
		goto dU
	}
	Na = s
dV:
	Nb = 1
	abo = int32(*(*uint8)(unsafe.Add(a, uint32(E+Na<<(uint(Nb)%32)))))
	Nc = c + abo<<2
	abp = *(*int32)(unsafe.Add(a, uint32(Nc)+4))
	*(*int32)(unsafe.Add(a, uint32(Nc)+4)) = abp + Nb
dW:
	Nd = 0
	mA = 4
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = mA + c
	abq = *(*int32)(unsafe.Add(a, uint32(cI)))
	Ne = abq + Nd
	*(*int32)(unsafe.Add(a, uint32(cI))) = Ne
	Nf = cI + 4
	abr = *(*int32)(unsafe.Add(a, uint32(Nf)))
	Ng = abr + Ne
	*(*int32)(unsafe.Add(a, uint32(Nf))) = Ng
	Nh = cI + 8
	abs = *(*int32)(unsafe.Add(a, uint32(Nh)))
	Ni = abs + Ng
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Ni
	Nj = cI + 12
	abt = *(*int32)(unsafe.Add(a, uint32(Nj)))
	Nk = abt + Ni
	*(*int32)(unsafe.Add(a, uint32(Nj))) = Nk
	Nl = mA + 16
	if Nl != 1028 {
		Nd = Nk
		mA = Nl
		goto dX
	}
	if fG == 0 {
		goto dY
	}
	fJ = E
	Nm = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nn = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	No = 255
	fK = 2
	Np = c + Nn&No<<(uint(fK)%32)
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	fL = 1
	*(*uint16)(unsafe.Add(a, uint32(Q+Nq<<(uint(fL)%32)))) = uint16(Nn)
	*(*int32)(unsafe.Add(a, uint32(Np))) = Nq + fL
	Nr = int32(*(*uint16)(unsafe.Add(a, uint32(fJ+fK))))
	Ns = c + Nr&No<<(uint(fK)%32)
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)))
	*(*int32)(unsafe.Add(a, uint32(Ns))) = Nt + fL
	*(*uint16)(unsafe.Add(a, uint32(Q+Nt<<(uint(fL)%32)))) = uint16(Nr)
	mB = Nm + fK
	if d&131070 != mB {
		fJ = fJ + 4
		Nm = mB
		goto dZ
	}
	if d&1 == 0 {
		goto d0
	}
	Nu = mB
d1:
	mC = 1
	Nv = int32(*(*uint16)(unsafe.Add(a, uint32(E+Nu<<(uint(mC)%32)))))
	Nw = c + Nv&255<<2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nw))) = Nx + mC
	*(*uint16)(unsafe.Add(a, uint32(Q+Nx<<(uint(mC)%32)))) = uint16(Nv)
d0:
	if fF == 0 {
		goto d2
	}
d3:
	mD = 0
	base.MemoryFill(m, c, mD, int32(1028))
	if fG != 0 {
		goto d4
	}
	ND = mD
d5:
	NE = 1
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(E+ND<<(uint(NE)%32))+1)))
	NF = c + (aby^128)<<2
	abz = *(*int32)(unsafe.Add(a, uint32(NF)+4))
	*(*int32)(unsafe.Add(a, uint32(NF)+4)) = abz + NE
d6:
	NG = 0
	NH = NG
	mG = NG
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = mG + (c | 4)
	abA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	NI = abA + NH
	*(*int32)(unsafe.Add(a, uint32(cJ))) = NI
	NJ = cJ + 4
	abB = *(*int32)(unsafe.Add(a, uint32(NJ)))
	NK = abB + NI
	*(*int32)(unsafe.Add(a, uint32(NJ))) = NK
	NL = cJ + 8
	abC = *(*int32)(unsafe.Add(a, uint32(NL)))
	NM = abC + NK
	*(*int32)(unsafe.Add(a, uint32(NL))) = NM
	NN = cJ + 12
	abD = *(*int32)(unsafe.Add(a, uint32(NN)))
	NO = abD + NM
	*(*int32)(unsafe.Add(a, uint32(NN))) = NO
	NP = mG + 16
	if NP != 1024 {
		NH = NO
		mG = NP
		goto d7
	}
	if fG == 0 {
		goto d8
	}
	fN = E
	NQ = 0
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NR = int32(*(*uint16)(unsafe.Add(a, uint32(fN))))
	NS = 6
	NT = 1020
	NU = 512
	NV = c + (int32(uint32(NR)>>(uint(NS)%32))&NT ^ NU)
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	fO = 1
	*(*uint16)(unsafe.Add(a, uint32(Q+NW<<(uint(fO)%32)))) = uint16(NR)
	*(*int32)(unsafe.Add(a, uint32(NV))) = NW + fO
	NX = 2
	NY = int32(*(*uint16)(unsafe.Add(a, uint32(fN+NX))))
	NZ = c + (int32(uint32(NY)>>(uint(NS)%32))&NT ^ NU)
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)))
	*(*int32)(unsafe.Add(a, uint32(NZ))) = N0 + fO
	*(*uint16)(unsafe.Add(a, uint32(Q+N0<<(uint(fO)%32)))) = uint16(NY)
	mH = NQ + NX
	if d&131070 != mH {
		fN = fN + 4
		NQ = mH
		goto d9
	}
	if d&1 == 0 {
		goto ea
	}
	N1 = mH
eb:
	mI = 1
	N2 = int32(*(*uint16)(unsafe.Add(a, uint32(E+N1<<(uint(mI)%32)))))
	N3 = c + (int32(uint32(N2)>>6)&1020 ^ 512)
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)))
	*(*int32)(unsafe.Add(a, uint32(N3))) = N4 + mI
	*(*uint16)(unsafe.Add(a, uint32(Q+N4<<(uint(mI)%32)))) = uint16(N2)
ea:
	if fF == 0 {
		goto ec
	}
ed:
	if fF == 0 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto a
eg:
	if 129024 <= uint32(d) {
		goto eh
	}
	if uint32(d) <= 64 {
		goto ei
	}
	mg = 1
	af = d << (uint(mg) % 32)
	LH = 0
	if af == LH {
		cC = LH
		goto aU
	}
	O4 = base.I64_extend_i32_u(af) * base.I64_extend_i32_u(mg)
	LI = base.I32_wrap_i64(O4)
	if uint32(af|mg) < 65536 {
		cC = LI
		goto aU
	}
	if base.I32_wrap_i64(int64(uint64(O4)>>32)) != 0 {
		goto ej
	}
	LJ = LI
ek:
	cC = LJ
aU:
	m.StepsLeft = b - 1
	cD = Fn1061(m, cC)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto aV
	}
	aas = int32(*(*uint8)(unsafe.Add(a, uint32(cD-4))))
	LK = 0
	if base.B2i32(aas&3 == LK)|base.B2i32(cC == LK) != 0 {
		goto aV
	}
	base.MemoryFill(m, cD, int32(0), cC)
aV:
	if cD == 0 {
		goto el
	}
	W = cD
em:
	X = *(*int32)(unsafe.Add(a, uint32(f+40)))
	base.MemoryFill(m, c, int32(0), int32(1028))
	ft = d - 1
	if ft != 0 {
		goto en
	}
	LQ = s
eo:
	LR = 1
	aaF = int32(*(*uint8)(unsafe.Add(a, uint32(X+LQ<<(uint(LR)%32)))))
	LS = c + aaF<<2
	aaG = *(*int32)(unsafe.Add(a, uint32(LS)+4))
	*(*int32)(unsafe.Add(a, uint32(LS)+4)) = aaG + LR
ep:
	LT = 0
	mj = 4
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = mj + c
	aaH = *(*int32)(unsafe.Add(a, uint32(cE)))
	LU = aaH + LT
	*(*int32)(unsafe.Add(a, uint32(cE))) = LU
	LV = cE + 4
	aaI = *(*int32)(unsafe.Add(a, uint32(LV)))
	LW = aaI + LU
	*(*int32)(unsafe.Add(a, uint32(LV))) = LW
	LX = cE + 8
	aaJ = *(*int32)(unsafe.Add(a, uint32(LX)))
	LY = aaJ + LW
	*(*int32)(unsafe.Add(a, uint32(LX))) = LY
	LZ = cE + 12
	aaK = *(*int32)(unsafe.Add(a, uint32(LZ)))
	L0 = aaK + LY
	*(*int32)(unsafe.Add(a, uint32(LZ))) = L0
	L2 = mj + 16
	if L2 != 1028 {
		LT = L0
		mj = L2
		goto eq
	}
	if ft == 0 {
		goto er
	}
	fw = X
	L4 = 0
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L6 = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	Ma = 255
	fx = 2
	Mb = c + L6&Ma<<(uint(fx)%32)
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)))
	fy = 1
	*(*uint16)(unsafe.Add(a, uint32(W+Mc<<(uint(fy)%32)))) = uint16(L6)
	*(*int32)(unsafe.Add(a, uint32(Mb))) = Mc + fy
	Md = int32(*(*uint16)(unsafe.Add(a, uint32(fw+fx))))
	Me = c + Md&Ma<<(uint(fx)%32)
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)))
	*(*int32)(unsafe.Add(a, uint32(Me))) = Mf + fy
	*(*uint16)(unsafe.Add(a, uint32(W+Mf<<(uint(fy)%32)))) = uint16(Md)
	mk = L4 + fx
	if d&131070 != mk {
		fw = fw + 4
		L4 = mk
		goto es
	}
	if d&1 == 0 {
		goto et
	}
	Mg = mk
eu:
	ml = 1
	Mh = int32(*(*uint16)(unsafe.Add(a, uint32(X+Mg<<(uint(ml)%32)))))
	Mi = c + Mh&255<<2
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)))
	*(*int32)(unsafe.Add(a, uint32(Mi))) = Mj + ml
	*(*uint16)(unsafe.Add(a, uint32(W+Mj<<(uint(ml)%32)))) = uint16(Mh)
et:
	Mk = 0
	Ml = base.B2i32(af == Mk)
	if Ml == Mk {
		goto ev
	}
ew:
	mm = 0
	base.MemoryFill(m, c, mm, int32(1028))
	if ft != 0 {
		goto ex
	}
	Mr = mm
ey:
	Ms = 1
	aaP = int32(*(*uint8)(unsafe.Add(a, uint32(X+Mr<<(uint(Ms)%32))+1)))
	Mt = c + (aaP^128)<<2
	aaQ = *(*int32)(unsafe.Add(a, uint32(Mt)+4))
	*(*int32)(unsafe.Add(a, uint32(Mt)+4)) = aaQ + Ms
ez:
	Mu = 0
	Mv = Mu
	mp = Mu
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = mp + (c | 4)
	aaR = *(*int32)(unsafe.Add(a, uint32(cF)))
	Mw = aaR + Mv
	*(*int32)(unsafe.Add(a, uint32(cF))) = Mw
	Mx = cF + 4
	aaS = *(*int32)(unsafe.Add(a, uint32(Mx)))
	My = aaS + Mw
	*(*int32)(unsafe.Add(a, uint32(Mx))) = My
	Mz = cF + 8
	aaT = *(*int32)(unsafe.Add(a, uint32(Mz)))
	MA = aaT + My
	*(*int32)(unsafe.Add(a, uint32(Mz))) = MA
	MB = cF + 12
	aaU = *(*int32)(unsafe.Add(a, uint32(MB)))
	MC = aaU + MA
	*(*int32)(unsafe.Add(a, uint32(MB))) = MC
	MD = mp + 16
	if MD != 1024 {
		Mv = MC
		mp = MD
		goto eA
	}
	if ft == 0 {
		goto eB
	}
	fA = X
	ME = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MF = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	MG = 6
	MH = 1020
	MI = 512
	MJ = c + (int32(uint32(MF)>>(uint(MG)%32))&MH ^ MI)
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)))
	fB = 1
	*(*uint16)(unsafe.Add(a, uint32(W+MK<<(uint(fB)%32)))) = uint16(MF)
	*(*int32)(unsafe.Add(a, uint32(MJ))) = MK + fB
	ML = 2
	MM = int32(*(*uint16)(unsafe.Add(a, uint32(fA+ML))))
	MN = c + (int32(uint32(MM)>>(uint(MG)%32))&MH ^ MI)
	MO = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(MN))) = MO + fB
	*(*uint16)(unsafe.Add(a, uint32(W+MO<<(uint(fB)%32)))) = uint16(MM)
	mq = ME + ML
	if d&131070 != mq {
		fA = fA + 4
		ME = mq
		goto eC
	}
	if d&1 == 0 {
		goto eD
	}
	MP = mq
eE:
	mr = 1
	MQ = int32(*(*uint16)(unsafe.Add(a, uint32(X+MP<<(uint(mr)%32)))))
	MR = c + (int32(uint32(MQ)>>6)&1020 ^ 512)
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MR))) = MS + mr
	*(*uint16)(unsafe.Add(a, uint32(W+MS<<(uint(mr)%32)))) = uint16(MQ)
eD:
	if Ml == 0 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto a
dA:
	if I != 0 {
		goto eH
	}
	if 129024 <= uint32(d) {
		goto eI
	}
	if uint32(d) <= 64 {
		goto eJ
	}
	ly = 1
	ae = d << (uint(ly) % 32)
	I5 = 0
	if ae == I5 {
		cs = I5
		goto aW
	}
	O1 = base.I64_extend_i32_u(ae) * base.I64_extend_i32_u(ly)
	I6 = base.I32_wrap_i64(O1)
	if uint32(ae|ly) < 65536 {
		cs = I6
		goto aW
	}
	if base.I32_wrap_i64(int64(uint64(O1)>>32)) != 0 {
		goto eK
	}
	I7 = I6
eL:
	cs = I7
aW:
	m.StepsLeft = b - 1
	ct = Fn1061(m, cs)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto aX
	}
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct-4))))
	I8 = 0
	if base.B2i32(Y9&3 == I8)|base.B2i32(cs == I8) != 0 {
		goto aX
	}
	base.MemoryFill(m, ct, int32(0), cs)
aX:
	if ct == 0 {
		goto eM
	}
	U = ct
eN:
	V = *(*int32)(unsafe.Add(a, uint32(f+40)))
	base.MemoryFill(m, c, int32(0), int32(1028))
	e2 = d - 1
	if e2 != 0 {
		goto eO
	}
	Je = s
eP:
	Jf = 1
	Zm = int32(*(*uint8)(unsafe.Add(a, uint32(V+Je<<(uint(Jf)%32)))))
	Jg = c + Zm<<2
	Zn = *(*int32)(unsafe.Add(a, uint32(Jg)+4))
	*(*int32)(unsafe.Add(a, uint32(Jg)+4)) = Zn + Jf
eQ:
	Jh = 0
	lB = 4
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = lB + c
	Zo = *(*int32)(unsafe.Add(a, uint32(cu)))
	Ji = Zo + Jh
	*(*int32)(unsafe.Add(a, uint32(cu))) = Ji
	Jj = cu + 4
	Zp = *(*int32)(unsafe.Add(a, uint32(Jj)))
	Jk = Zp + Ji
	*(*int32)(unsafe.Add(a, uint32(Jj))) = Jk
	Jl = cu + 8
	Zq = *(*int32)(unsafe.Add(a, uint32(Jl)))
	Jm = Zq + Jk
	*(*int32)(unsafe.Add(a, uint32(Jl))) = Jm
	Jn = cu + 12
	Zr = *(*int32)(unsafe.Add(a, uint32(Jn)))
	Jo = Zr + Jm
	*(*int32)(unsafe.Add(a, uint32(Jn))) = Jo
	Jp = lB + 16
	if Jp != 1028 {
		Jh = Jo
		lB = Jp
		goto eR
	}
	if e2 == 0 {
		goto eS
	}
	e5 = V
	Jq = 0
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	Js = 255
	e6 = 2
	Jt = c + Jr&Js<<(uint(e6)%32)
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)))
	e7 = 1
	*(*uint16)(unsafe.Add(a, uint32(U+Ju<<(uint(e7)%32)))) = uint16(Jr)
	*(*int32)(unsafe.Add(a, uint32(Jt))) = Ju + e7
	Jv = int32(*(*uint16)(unsafe.Add(a, uint32(e5+e6))))
	Jw = c + Jv&Js<<(uint(e6)%32)
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)))
	*(*int32)(unsafe.Add(a, uint32(Jw))) = Jx + e7
	*(*uint16)(unsafe.Add(a, uint32(U+Jx<<(uint(e7)%32)))) = uint16(Jv)
	lC = Jq + e6
	if d&131070 != lC {
		e5 = e5 + 4
		Jq = lC
		goto eT
	}
	if d&1 == 0 {
		goto eU
	}
	Jy = lC
eV:
	lD = 1
	Jz = int32(*(*uint16)(unsafe.Add(a, uint32(V+Jy<<(uint(lD)%32)))))
	JA = c + Jz&255<<2
	JB = *(*int32)(unsafe.Add(a, uint32(JA)))
	*(*int32)(unsafe.Add(a, uint32(JA))) = JB + lD
	*(*uint16)(unsafe.Add(a, uint32(U+JB<<(uint(lD)%32)))) = uint16(Jz)
eU:
	JC = 0
	JD = base.B2i32(ae == JC)
	if JD == JC {
		goto eW
	}
eX:
	lE = 0
	base.MemoryFill(m, c, lE, int32(1028))
	if e2 != 0 {
		goto eY
	}
	JI = lE
eZ:
	JJ = 1
	Zw = int32(*(*uint8)(unsafe.Add(a, uint32(V+JI<<(uint(JJ)%32))+1)))
	JK = c + Zw<<2
	Zx = *(*int32)(unsafe.Add(a, uint32(JK)+4))
	*(*int32)(unsafe.Add(a, uint32(JK)+4)) = Zx + JJ
e0:
	JL = 0
	JM = JL
	lH = JL
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = lH + (c | 4)
	Zy = *(*int32)(unsafe.Add(a, uint32(cv)))
	JN = Zy + JM
	*(*int32)(unsafe.Add(a, uint32(cv))) = JN
	JO = cv + 4
	Zz = *(*int32)(unsafe.Add(a, uint32(JO)))
	JP = Zz + JN
	*(*int32)(unsafe.Add(a, uint32(JO))) = JP
	JQ = cv + 8
	ZA = *(*int32)(unsafe.Add(a, uint32(JQ)))
	JR = ZA + JP
	*(*int32)(unsafe.Add(a, uint32(JQ))) = JR
	JS = cv + 12
	ZB = *(*int32)(unsafe.Add(a, uint32(JS)))
	JT = ZB + JR
	*(*int32)(unsafe.Add(a, uint32(JS))) = JT
	JU = lH + 16
	if JU != 1024 {
		JM = JT
		lH = JU
		goto e1
	}
	if e2 == 0 {
		goto e2
	}
	e9 = V
	JV = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JW = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	JX = 6
	JY = 1020
	JZ = c + int32(uint32(JW)>>(uint(JX)%32))&JY
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)))
	fa = 1
	*(*uint16)(unsafe.Add(a, uint32(U+J0<<(uint(fa)%32)))) = uint16(JW)
	*(*int32)(unsafe.Add(a, uint32(JZ))) = J0 + fa
	J1 = 2
	J2 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+J1))))
	J3 = c + int32(uint32(J2)>>(uint(JX)%32))&JY
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)))
	*(*int32)(unsafe.Add(a, uint32(J3))) = J4 + fa
	*(*uint16)(unsafe.Add(a, uint32(U+J4<<(uint(fa)%32)))) = uint16(J2)
	lI = JV + J1
	if d&131070 != lI {
		e9 = e9 + 4
		JV = lI
		goto e3
	}
	if d&1 == 0 {
		goto e4
	}
	J5 = lI
e5:
	lJ = 1
	J6 = int32(*(*uint16)(unsafe.Add(a, uint32(V+J5<<(uint(lJ)%32)))))
	J7 = c + int32(uint32(J6)>>6)&1020
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	*(*int32)(unsafe.Add(a, uint32(J7))) = J8 + lJ
	*(*uint16)(unsafe.Add(a, uint32(U+J8<<(uint(lJ)%32)))) = uint16(J6)
e4:
	if JD == 0 {
		goto e6
	}
e7:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	YR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Ih = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = YR + Ih
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	YS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = YS - Ih
	g = 0
	goto b
dB:
	DP = d - 16777216
	if I != 0 {
		goto e8
	}
	if uint32(DP) <= 4278190336 {
		goto e9
	}
	O = d << 2
	F7 = 1
	F8 = 0
	if O == F8 {
		cj = F8
		goto aY
	}
	OZ = base.I64_extend_i32_u(O) * base.I64_extend_i32_u(F7)
	F9 = base.I32_wrap_i64(OZ)
	if uint32(O|F7) < 65536 {
		cj = F9
		goto aY
	}
	if base.I32_wrap_i64(int64(uint64(OZ)>>32)) != 0 {
		goto fa
	}
	Ga = F9
fb:
	cj = Ga
aY:
	m.StepsLeft = b - 1
	ck = Fn1061(m, cj)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto aZ
	}
	X4 = int32(*(*uint8)(unsafe.Add(a, uint32(ck-4))))
	Gb = 0
	if base.B2i32(X4&3 == Gb)|base.B2i32(cj == Gb) != 0 {
		goto aZ
	}
	base.MemoryFill(m, ck, int32(0), cj)
aZ:
	if ck == 0 {
		goto fc
	}
	v = ck
fd:
	p = *(*int32)(unsafe.Add(a, uint32(f+40)))
	base.MemoryFill(m, c, int32(0), int32(1028))
	ax = d - 1
	if ax != 0 {
		goto fe
	}
	Gh = B
ff:
	Gi = 2
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(p+Gh<<(uint(Gi)%32)))))
	Gj = c + Yh<<(uint(Gi)%32)
	Yi = *(*int32)(unsafe.Add(a, uint32(Gj)+4))
	*(*int32)(unsafe.Add(a, uint32(Gj)+4)) = Yi + 1
fg:
	kV = 4
	Gk = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = kV + c
	Yj = *(*int32)(unsafe.Add(a, uint32(cl)))
	Gl = Yj + Gk
	*(*int32)(unsafe.Add(a, uint32(cl))) = Gl
	Gm = cl + 4
	Yk = *(*int32)(unsafe.Add(a, uint32(Gm)))
	Gn = Yk + Gl
	*(*int32)(unsafe.Add(a, uint32(Gm))) = Gn
	Go = cl + 8
	Yl = *(*int32)(unsafe.Add(a, uint32(Go)))
	Gp = Yl + Gn
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gp
	Gq = cl + 12
	Ym = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gr = Ym + Gp
	*(*int32)(unsafe.Add(a, uint32(Gq))) = Gr
	Gs = kV + 16
	if Gs != 1028 {
		kV = Gs
		Gk = Gr
		goto fh
	}
	if ax == 0 {
		goto fi
	}
	eK = p
	Gt = 0
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(eK)))
	Gv = 255
	cm = 2
	Gw = c + Gu&Gv<<(uint(cm)%32)
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	Gy = 1
	*(*int32)(unsafe.Add(a, uint32(Gw))) = Gx + Gy
	*(*int32)(unsafe.Add(a, uint32(v+Gx<<(uint(cm)%32)))) = Gu
	Gz = *(*int32)(unsafe.Add(a, uint32(eK+4)))
	GA = c + Gz&Gv<<(uint(cm)%32)
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(GA))) = GB + Gy
	*(*int32)(unsafe.Add(a, uint32(v+GB<<(uint(cm)%32)))) = Gz
	kW = Gt + cm
	if d&16777214 != kW {
		eK = eK + 8
		Gt = kW
		goto fj
	}
	if d&1 == 0 {
		goto fk
	}
	GC = kW
fl:
	kX = 2
	GD = *(*int32)(unsafe.Add(a, uint32(p+GC<<(uint(kX)%32))))
	GE = c + GD&255<<(uint(kX)%32)
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GE))) = GF + 1
	*(*int32)(unsafe.Add(a, uint32(v+GF<<(uint(kX)%32)))) = GD
fk:
	GG = 0
	eL = base.B2i32(O == GG)
	if eL == GG {
		goto fm
	}
fn:
	kY = 0
	base.MemoryFill(m, c, kY, int32(1028))
	if ax != 0 {
		goto fo
	}
	GL = kY
fp:
	GM = 2
	Yr = int32(*(*uint8)(unsafe.Add(a, uint32(p+GL<<(uint(GM)%32))+1)))
	GN = c + Yr<<(uint(GM)%32)
	Ys = *(*int32)(unsafe.Add(a, uint32(GN)+4))
	*(*int32)(unsafe.Add(a, uint32(GN)+4)) = Ys + 1
fq:
	k1 = 4
	GO = 0
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = k1 + c
	Yt = *(*int32)(unsafe.Add(a, uint32(cn)))
	GP = Yt + GO
	*(*int32)(unsafe.Add(a, uint32(cn))) = GP
	GQ = cn + 4
	Yu = *(*int32)(unsafe.Add(a, uint32(GQ)))
	GR = Yu + GP
	*(*int32)(unsafe.Add(a, uint32(GQ))) = GR
	GS = cn + 8
	Yv = *(*int32)(unsafe.Add(a, uint32(GS)))
	GT = Yv + GR
	*(*int32)(unsafe.Add(a, uint32(GS))) = GT
	GU = cn + 12
	Yw = *(*int32)(unsafe.Add(a, uint32(GU)))
	GV = Yw + GT
	*(*int32)(unsafe.Add(a, uint32(GU))) = GV
	GW = k1 + 16
	if GW != 1028 {
		k1 = GW
		GO = GV
		goto fr
	}
	if ax == 0 {
		goto fs
	}
	eN = p
	GX = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GY = *(*int32)(unsafe.Add(a, uint32(eN)))
	GZ = 6
	G2 = 1020
	G3 = c + int32(uint32(GY)>>(uint(GZ)%32))&G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	G5 = 1
	*(*int32)(unsafe.Add(a, uint32(G3))) = G4 + G5
	k2 = 2
	*(*int32)(unsafe.Add(a, uint32(v+G4<<(uint(k2)%32)))) = GY
	G6 = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	G7 = c + int32(uint32(G6)>>(uint(GZ)%32))&G2
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	*(*int32)(unsafe.Add(a, uint32(G7))) = G8 + G5
	*(*int32)(unsafe.Add(a, uint32(v+G8<<(uint(k2)%32)))) = G6
	k3 = GX + k2
	if d&16777214 != k3 {
		eN = eN + 8
		GX = k3
		goto ft
	}
	if d&1 == 0 {
		goto fu
	}
	G9 = k3
fv:
	Ha = 2
	Hb = *(*int32)(unsafe.Add(a, uint32(p+G9<<(uint(Ha)%32))))
	Hc = c + int32(uint32(Hb)>>6)&1020
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(Hc))) = Hd + 1
	*(*int32)(unsafe.Add(a, uint32(v+Hd<<(uint(Ha)%32)))) = Hb
fu:
	if eL == 0 {
		goto fw
	}
fx:
	k4 = 0
	base.MemoryFill(m, c, k4, int32(1028))
	if ax != 0 {
		goto fy
	}
	Hi = k4
fz:
	Hj = 2
	YB = int32(*(*uint8)(unsafe.Add(a, uint32(p+Hi<<(uint(Hj)%32))+2)))
	Hk = c + YB<<(uint(Hj)%32)
	YC = *(*int32)(unsafe.Add(a, uint32(Hk)+4))
	*(*int32)(unsafe.Add(a, uint32(Hk)+4)) = YC + 1
fA:
	k7 = 4
	Hl = 0
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = k7 + c
	YD = *(*int32)(unsafe.Add(a, uint32(co)))
	Hm = YD + Hl
	*(*int32)(unsafe.Add(a, uint32(co))) = Hm
	Hn = co + 4
	YE = *(*int32)(unsafe.Add(a, uint32(Hn)))
	Ho = YE + Hm
	*(*int32)(unsafe.Add(a, uint32(Hn))) = Ho
	Hp = co + 8
	YF = *(*int32)(unsafe.Add(a, uint32(Hp)))
	Hq = YF + Ho
	*(*int32)(unsafe.Add(a, uint32(Hp))) = Hq
	Hr = co + 12
	YG = *(*int32)(unsafe.Add(a, uint32(Hr)))
	Hs = YG + Hq
	*(*int32)(unsafe.Add(a, uint32(Hr))) = Hs
	Ht = k7 + 16
	if Ht != 1028 {
		k7 = Ht
		Hl = Hs
		goto fB
	}
	if ax == 0 {
		goto fC
	}
	eP = p
	Hu = 0
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(eP)))
	Hw = 14
	Hx = 1020
	Hy = c + int32(uint32(Hv)>>(uint(Hw)%32))&Hx
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)))
	HA = 1
	*(*int32)(unsafe.Add(a, uint32(Hy))) = Hz + HA
	k8 = 2
	*(*int32)(unsafe.Add(a, uint32(v+Hz<<(uint(k8)%32)))) = Hv
	HB = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	HC = c + int32(uint32(HB)>>(uint(Hw)%32))&Hx
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	*(*int32)(unsafe.Add(a, uint32(HC))) = HD + HA
	*(*int32)(unsafe.Add(a, uint32(v+HD<<(uint(k8)%32)))) = HB
	k9 = Hu + k8
	if d&16777214 != k9 {
		eP = eP + 8
		Hu = k9
		goto fD
	}
	if d&1 == 0 {
		goto fE
	}
	HE = k9
fF:
	HF = 2
	HG = *(*int32)(unsafe.Add(a, uint32(p+HE<<(uint(HF)%32))))
	HH = c + int32(uint32(HG)>>14)&1020
	HI = *(*int32)(unsafe.Add(a, uint32(HH)))
	*(*int32)(unsafe.Add(a, uint32(HH))) = HI + 1
	*(*int32)(unsafe.Add(a, uint32(v+HI<<(uint(HF)%32)))) = HG
fE:
	if eL == 0 {
		goto fG
	}
fH:
	la = 0
	base.MemoryFill(m, c, la, int32(1028))
	if ax != 0 {
		goto fI
	}
	HO = la
fJ:
	HP = 2
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(p+HO<<(uint(HP)%32))+3)))
	HQ = c + (YL<<(uint(HP)%32) ^ 512)
	YM = *(*int32)(unsafe.Add(a, uint32(HQ)+4))
	*(*int32)(unsafe.Add(a, uint32(HQ)+4)) = YM + 1
fK:
	HR = 0
	ld = HR
	HS = HR
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = ld + (c | 4)
	YN = *(*int32)(unsafe.Add(a, uint32(cp)))
	HT = YN + HS
	*(*int32)(unsafe.Add(a, uint32(cp))) = HT
	HU = cp + 4
	YO = *(*int32)(unsafe.Add(a, uint32(HU)))
	HV = YO + HT
	*(*int32)(unsafe.Add(a, uint32(HU))) = HV
	HW = cp + 8
	YP = *(*int32)(unsafe.Add(a, uint32(HW)))
	HX = YP + HV
	*(*int32)(unsafe.Add(a, uint32(HW))) = HX
	HY = cp + 12
	YQ = *(*int32)(unsafe.Add(a, uint32(HY)))
	HZ = YQ + HX
	*(*int32)(unsafe.Add(a, uint32(HY))) = HZ
	H0 = ld + 16
	if H0 != 1024 {
		ld = H0
		HS = HZ
		goto fL
	}
	if ax == 0 {
		goto fM
	}
	eR = p
	H1 = 0
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(eR)))
	H3 = 22
	H4 = 1020
	H5 = 512
	H6 = c + (int32(uint32(H2)>>(uint(H3)%32))&H4 ^ H5)
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	H8 = 1
	*(*int32)(unsafe.Add(a, uint32(H6))) = H7 + H8
	le = 2
	*(*int32)(unsafe.Add(a, uint32(v+H7<<(uint(le)%32)))) = H2
	H9 = *(*int32)(unsafe.Add(a, uint32(eR+4)))
	Ia = c + (int32(uint32(H9)>>(uint(H3)%32))&H4 ^ H5)
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	*(*int32)(unsafe.Add(a, uint32(Ia))) = Ib + H8
	*(*int32)(unsafe.Add(a, uint32(v+Ib<<(uint(le)%32)))) = H9
	lf = H1 + le
	if d&16777214 != lf {
		eR = eR + 8
		H1 = lf
		goto fN
	}
	if d&1 == 0 {
		goto fO
	}
	Ic = lf
fP:
	Id = 2
	Ie = *(*int32)(unsafe.Add(a, uint32(p+Ic<<(uint(Id)%32))))
	If = c + (int32(uint32(Ie)>>22)&1020 ^ 512)
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	*(*int32)(unsafe.Add(a, uint32(If))) = Ig + 1
	*(*int32)(unsafe.Add(a, uint32(v+Ig<<(uint(Id)%32)))) = Ie
fO:
	if eL == 0 {
		goto fQ
	}
fR:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto a
dC:
	zt = d - 16777216
	if I != 0 {
		goto fS
	}
	if uint32(zt) <= 4278190336 {
		goto fT
	}
	N = d << 2
	BJ = 1
	BK = 0
	if N == BK {
		b5 = BK
		goto a0
	}
	OW = base.I64_extend_i32_u(N) * base.I64_extend_i32_u(BJ)
	BL = base.I32_wrap_i64(OW)
	if uint32(N|BJ) < 65536 {
		b5 = BL
		goto a0
	}
	if base.I32_wrap_i64(int64(uint64(OW)>>32)) != 0 {
		goto fU
	}
	BM = BL
fV:
	b5 = BM
a0:
	m.StepsLeft = b - 1
	b6 = Fn1061(m, b5)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto a1
	}
	We = int32(*(*uint8)(unsafe.Add(a, uint32(b6-4))))
	BN = 0
	if base.B2i32(We&3 == BN)|base.B2i32(b5 == BN) != 0 {
		goto a1
	}
	base.MemoryFill(m, b6, int32(0), b5)
a1:
	if b6 == 0 {
		goto fW
	}
	u = b6
fX:
	o = *(*int32)(unsafe.Add(a, uint32(f+40)))
	base.MemoryFill(m, c, int32(0), int32(1028))
	au = d - 1
	if au != 0 {
		goto fY
	}
	BT = B
fZ:
	BU = 2
	Wr = int32(*(*uint8)(unsafe.Add(a, uint32(o+BT<<(uint(BU)%32)))))
	BV = c + Wr<<(uint(BU)%32)
	Ws = *(*int32)(unsafe.Add(a, uint32(BV)+4))
	*(*int32)(unsafe.Add(a, uint32(BV)+4)) = Ws + 1
f0:
	j2 = 4
	BW = 0
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = j2 + c
	Wt = *(*int32)(unsafe.Add(a, uint32(b7)))
	BX = Wt + BW
	*(*int32)(unsafe.Add(a, uint32(b7))) = BX
	BY = b7 + 4
	Wu = *(*int32)(unsafe.Add(a, uint32(BY)))
	BZ = Wu + BX
	*(*int32)(unsafe.Add(a, uint32(BY))) = BZ
	B0 = b7 + 8
	Wv = *(*int32)(unsafe.Add(a, uint32(B0)))
	B1 = Wv + BZ
	*(*int32)(unsafe.Add(a, uint32(B0))) = B1
	B2 = b7 + 12
	Ww = *(*int32)(unsafe.Add(a, uint32(B2)))
	B3 = Ww + B1
	*(*int32)(unsafe.Add(a, uint32(B2))) = B3
	B4 = j2 + 16
	if B4 != 1028 {
		j2 = B4
		BW = B3
		goto f1
	}
	if au == 0 {
		goto f2
	}
	eo = o
	B5 = 0
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(eo)))
	B7 = 255
	b8 = 2
	B8 = c + B6&B7<<(uint(b8)%32)
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	Ca = 1
	*(*int32)(unsafe.Add(a, uint32(B8))) = B9 + Ca
	*(*int32)(unsafe.Add(a, uint32(u+B9<<(uint(b8)%32)))) = B6
	Cb = *(*int32)(unsafe.Add(a, uint32(eo+4)))
	Cc = c + Cb&B7<<(uint(b8)%32)
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Cd + Ca
	*(*int32)(unsafe.Add(a, uint32(u+Cd<<(uint(b8)%32)))) = Cb
	j3 = B5 + b8
	if d&16777214 != j3 {
		eo = eo + 8
		B5 = j3
		goto f3
	}
	if d&1 == 0 {
		goto f4
	}
	Ce = j3
f5:
	j4 = 2
	Cf = *(*int32)(unsafe.Add(a, uint32(o+Ce<<(uint(j4)%32))))
	Cg = c + Cf&255<<(uint(j4)%32)
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Ch + 1
	*(*int32)(unsafe.Add(a, uint32(u+Ch<<(uint(j4)%32)))) = Cf
f4:
	Ci = 0
	ep = base.B2i32(N == Ci)
	if ep == Ci {
		goto f6
	}
f7:
	j5 = 0
	base.MemoryFill(m, c, j5, int32(1028))
	if au != 0 {
		goto f8
	}
	Cn = j5
f9:
	Co = 2
	WB = int32(*(*uint8)(unsafe.Add(a, uint32(o+Cn<<(uint(Co)%32))+1)))
	Cp = c + WB<<(uint(Co)%32)
	WC = *(*int32)(unsafe.Add(a, uint32(Cp)+4))
	*(*int32)(unsafe.Add(a, uint32(Cp)+4)) = WC + 1
ga:
	j8 = 4
	Cq = 0
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = j8 + c
	WD = *(*int32)(unsafe.Add(a, uint32(b9)))
	Cr = WD + Cq
	*(*int32)(unsafe.Add(a, uint32(b9))) = Cr
	Cs = b9 + 4
	WE = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Ct = WE + Cr
	*(*int32)(unsafe.Add(a, uint32(Cs))) = Ct
	Cu = b9 + 8
	WF = *(*int32)(unsafe.Add(a, uint32(Cu)))
	Cv = WF + Ct
	*(*int32)(unsafe.Add(a, uint32(Cu))) = Cv
	Cw = b9 + 12
	WG = *(*int32)(unsafe.Add(a, uint32(Cw)))
	Cx = WG + Cv
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cx
	Cy = j8 + 16
	if Cy != 1028 {
		j8 = Cy
		Cq = Cx
		goto gb
	}
	if au == 0 {
		goto gc
	}
	er = o
	Cz = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CA = *(*int32)(unsafe.Add(a, uint32(er)))
	CB = 6
	CC = 1020
	CD = c + int32(uint32(CA)>>(uint(CB)%32))&CC
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	CF = 1
	*(*int32)(unsafe.Add(a, uint32(CD))) = CE + CF
	j9 = 2
	*(*int32)(unsafe.Add(a, uint32(u+CE<<(uint(j9)%32)))) = CA
	CG = *(*int32)(unsafe.Add(a, uint32(er+4)))
	CH = c + int32(uint32(CG)>>(uint(CB)%32))&CC
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	*(*int32)(unsafe.Add(a, uint32(CH))) = CI + CF
	*(*int32)(unsafe.Add(a, uint32(u+CI<<(uint(j9)%32)))) = CG
	ka = Cz + j9
	if d&16777214 != ka {
		er = er + 8
		Cz = ka
		goto gd
	}
	if d&1 == 0 {
		goto ge
	}
	CJ = ka
gf:
	CK = 2
	CL = *(*int32)(unsafe.Add(a, uint32(o+CJ<<(uint(CK)%32))))
	CM = c + int32(uint32(CL)>>6)&1020
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = CN + 1
	*(*int32)(unsafe.Add(a, uint32(u+CN<<(uint(CK)%32)))) = CL
ge:
	if ep == 0 {
		goto gg
	}
gh:
	kb = 0
	base.MemoryFill(m, c, kb, int32(1028))
	if au != 0 {
		goto gi
	}
	CS = kb
gj:
	CT = 2
	WL = int32(*(*uint8)(unsafe.Add(a, uint32(o+CS<<(uint(CT)%32))+2)))
	CU = c + WL<<(uint(CT)%32)
	WM = *(*int32)(unsafe.Add(a, uint32(CU)+4))
	*(*int32)(unsafe.Add(a, uint32(CU)+4)) = WM + 1
gk:
	ke = 4
	CV = 0
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = ke + c
	WN = *(*int32)(unsafe.Add(a, uint32(ca)))
	CW = WN + CV
	*(*int32)(unsafe.Add(a, uint32(ca))) = CW
	CX = ca + 4
	WO = *(*int32)(unsafe.Add(a, uint32(CX)))
	CY = WO + CW
	*(*int32)(unsafe.Add(a, uint32(CX))) = CY
	CZ = ca + 8
	WP = *(*int32)(unsafe.Add(a, uint32(CZ)))
	C0 = WP + CY
	*(*int32)(unsafe.Add(a, uint32(CZ))) = C0
	C1 = ca + 12
	WQ = *(*int32)(unsafe.Add(a, uint32(C1)))
	C2 = WQ + C0
	*(*int32)(unsafe.Add(a, uint32(C1))) = C2
	C3 = ke + 16
	if C3 != 1028 {
		ke = C3
		CV = C2
		goto gl
	}
	if au == 0 {
		goto gm
	}
	et = o
	C4 = 0
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(et)))
	C6 = 14
	C7 = 1020
	C8 = c + int32(uint32(C5)>>(uint(C6)%32))&C7
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	Da = 1
	*(*int32)(unsafe.Add(a, uint32(C8))) = C9 + Da
	kf = 2
	*(*int32)(unsafe.Add(a, uint32(u+C9<<(uint(kf)%32)))) = C5
	Db = *(*int32)(unsafe.Add(a, uint32(et+4)))
	Dc = c + int32(uint32(Db)>>(uint(C6)%32))&C7
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(Dc))) = Dd + Da
	*(*int32)(unsafe.Add(a, uint32(u+Dd<<(uint(kf)%32)))) = Db
	kg = C4 + kf
	if d&16777214 != kg {
		et = et + 8
		C4 = kg
		goto gn
	}
	if d&1 == 0 {
		goto gp
	}
	De = kg
gq:
	Df = 2
	Dg = *(*int32)(unsafe.Add(a, uint32(o+De<<(uint(Df)%32))))
	Dh = c + int32(uint32(Dg)>>14)&1020
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)))
	*(*int32)(unsafe.Add(a, uint32(Dh))) = Di + 1
	*(*int32)(unsafe.Add(a, uint32(u+Di<<(uint(Df)%32)))) = Dg
gp:
	if ep == 0 {
		goto gr
	}
gs:
	kh = 0
	base.MemoryFill(m, c, kh, int32(1028))
	if au != 0 {
		goto gt
	}
	Dn = kh
gu:
	Do = 2
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(o+Dn<<(uint(Do)%32))+3)))
	Dp = c + WV<<(uint(Do)%32)
	WW = *(*int32)(unsafe.Add(a, uint32(Dp)+4))
	*(*int32)(unsafe.Add(a, uint32(Dp)+4)) = WW + 1
gv:
	Dq = 0
	kk = Dq
	Dr = Dq
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = kk + (c | 4)
	WX = *(*int32)(unsafe.Add(a, uint32(cb)))
	Ds = WX + Dr
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ds
	Dt = cb + 4
	WY = *(*int32)(unsafe.Add(a, uint32(Dt)))
	Du = WY + Ds
	*(*int32)(unsafe.Add(a, uint32(Dt))) = Du
	Dv = cb + 8
	WZ = *(*int32)(unsafe.Add(a, uint32(Dv)))
	Dw = WZ + Du
	*(*int32)(unsafe.Add(a, uint32(Dv))) = Dw
	Dx = cb + 12
	W0 = *(*int32)(unsafe.Add(a, uint32(Dx)))
	Dy = W0 + Dw
	*(*int32)(unsafe.Add(a, uint32(Dx))) = Dy
	Dz = kk + 16
	if Dz != 1024 {
		kk = Dz
		Dr = Dy
		goto gw
	}
	if au == 0 {
		goto gx
	}
	ev = o
	DA = 0
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DB = *(*int32)(unsafe.Add(a, uint32(ev)))
	DC = 22
	DD = 1020
	DE = c + int32(uint32(DB)>>(uint(DC)%32))&DD
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	DG = 1
	*(*int32)(unsafe.Add(a, uint32(DE))) = DF + DG
	kl = 2
	*(*int32)(unsafe.Add(a, uint32(u+DF<<(uint(kl)%32)))) = DB
	DH = *(*int32)(unsafe.Add(a, uint32(ev+4)))
	DI = c + int32(uint32(DH)>>(uint(DC)%32))&DD
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	*(*int32)(unsafe.Add(a, uint32(DI))) = DJ + DG
	*(*int32)(unsafe.Add(a, uint32(u+DJ<<(uint(kl)%32)))) = DH
	km = DA + kl
	if d&16777214 != km {
		ev = ev + 8
		DA = km
		goto gy
	}
	if d&1 == 0 {
		goto gz
	}
	DK = km
gA:
	DL = 2
	DM = *(*int32)(unsafe.Add(a, uint32(o+DK<<(uint(DL)%32))))
	DN = c + int32(uint32(DM)>>22)&1020
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(DN))) = DO + 1
	*(*int32)(unsafe.Add(a, uint32(u+DO<<(uint(DL)%32)))) = DM
gz:
	if ep == 0 {
		goto gB
	}
gC:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto a
dD:
	vc = d - 16777216
	if I != 0 {
		goto gD
	}
	if uint32(vc) <= 4278190336 {
		goto gE
	}
	L = d << 2
	xq = 1
	xr = 0
	if L == xr {
		bR = xr
		goto a2
	}
	OT = base.I64_extend_i32_u(L) * base.I64_extend_i32_u(xq)
	xs = base.I32_wrap_i64(OT)
	if uint32(L|xq) < 65536 {
		bR = xs
		goto a2
	}
	if base.I32_wrap_i64(int64(uint64(OT)>>32)) != 0 {
		goto gF
	}
	xt = xs
gG:
	bR = xt
a2:
	m.StepsLeft = b - 1
	bS = Fn1061(m, bR)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto a3
	}
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(bS-4))))
	xu = 0
	if base.B2i32(UC&3 == xu)|base.B2i32(bR == xu) != 0 {
		goto a3
	}
	base.MemoryFill(m, bS, int32(0), bR)
a3:
	if bS == 0 {
		goto gH
	}
	A = bS
gI:
	t = *(*int32)(unsafe.Add(a, uint32(f+40)))
	base.MemoryFill(m, c, int32(0), int32(1028))
	bc = d - 1
	if bc != 0 {
		goto gJ
	}
	xE = B
gK:
	xF = *(*int32)(unsafe.Add(a, uint32(t+xE<<2)))
	if xF < -8388607 {
		goto gL
	}
	xG = 0
gM:
	xH = c + (xF^xG)&255<<2
	UN = *(*int32)(unsafe.Add(a, uint32(xH)+4))
	*(*int32)(unsafe.Add(a, uint32(xH)+4)) = UN + 1
gN:
	i5 = 4
	xI = 0
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = i5 + c
	UO = *(*int32)(unsafe.Add(a, uint32(bT)))
	xJ = UO + xI
	*(*int32)(unsafe.Add(a, uint32(bT))) = xJ
	xK = bT + 4
	UP = *(*int32)(unsafe.Add(a, uint32(xK)))
	xL = UP + xJ
	*(*int32)(unsafe.Add(a, uint32(xK))) = xL
	xM = bT + 8
	UQ = *(*int32)(unsafe.Add(a, uint32(xM)))
	xN = UQ + xL
	*(*int32)(unsafe.Add(a, uint32(xM))) = xN
	xO = bT + 12
	UR = *(*int32)(unsafe.Add(a, uint32(xO)))
	xP = UR + xN
	*(*int32)(unsafe.Add(a, uint32(xO))) = xP
	xQ = i5 + 16
	if xQ != 1028 {
		i5 = xQ
		xI = xP
		goto gO
	}
	xR = 0
	if bc != 0 {
		goto gP
	}
	x0 = xR
gQ:
	ja = *(*int32)(unsafe.Add(a, uint32(t+x0<<2)))
	if ja < -8388607 {
		goto gR
	}
	x1 = 0
gS:
	x2 = 2
	x3 = c + (ja^x1)&255<<(uint(x2)%32)
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x4 + 1
	*(*int32)(unsafe.Add(a, uint32(A+x4<<(uint(x2)%32)))) = ja
gT:
	x5 = 0
	d5 = base.B2i32(L == x5)
	if d5 == x5 {
		goto gU
	}
gV:
	jb = 0
	base.MemoryFill(m, c, jb, int32(1028))
	if bc != 0 {
		goto gW
	}
	yd = jb
gX:
	ye = *(*int32)(unsafe.Add(a, uint32(t+yd<<2)))
	if ye < -8388607 {
		goto gY
	}
	yf = 0
gZ:
	yg = c + int32(uint32(ye^yf)>>6)&1020
	UU = *(*int32)(unsafe.Add(a, uint32(yg)+4))
	*(*int32)(unsafe.Add(a, uint32(yg)+4)) = UU + 1
g0:
	jd = 4
	yh = 0
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = jd + c
	UV = *(*int32)(unsafe.Add(a, uint32(bU)))
	yi = UV + yh
	*(*int32)(unsafe.Add(a, uint32(bU))) = yi
	yj = bU + 4
	UW = *(*int32)(unsafe.Add(a, uint32(yj)))
	yk = UW + yi
	*(*int32)(unsafe.Add(a, uint32(yj))) = yk
	yl = bU + 8
	UX = *(*int32)(unsafe.Add(a, uint32(yl)))
	ym = UX + yk
	*(*int32)(unsafe.Add(a, uint32(yl))) = ym
	yn = bU + 12
	UY = *(*int32)(unsafe.Add(a, uint32(yn)))
	yo = UY + ym
	*(*int32)(unsafe.Add(a, uint32(yn))) = yo
	yp = jd + 16
	if yp != 1028 {
		jd = yp
		yh = yo
		goto g1
	}
	yq = 0
	if bc != 0 {
		goto g2
	}
	yz = yq
g3:
	jh = *(*int32)(unsafe.Add(a, uint32(t+yz<<2)))
	if jh < -8388607 {
		goto g4
	}
	yA = 0
g5:
	yB = c + int32(uint32(jh^yA)>>6)&1020
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yC + 1
	*(*int32)(unsafe.Add(a, uint32(A+yC<<2))) = jh
g6:
	if d5 == 0 {
		goto g7
	}
g8:
	ji = 0
	base.MemoryFill(m, c, ji, int32(1028))
	if bc != 0 {
		goto g9
	}
	yK = ji
ha:
	yL = *(*int32)(unsafe.Add(a, uint32(t+yK<<2)))
	if yL < -8388607 {
		goto hb
	}
	yM = 0
hc:
	yN = c + int32(uint32(yL^yM)>>14)&1020
	U1 = *(*int32)(unsafe.Add(a, uint32(yN)+4))
	*(*int32)(unsafe.Add(a, uint32(yN)+4)) = U1 + 1
hd:
	jk = 4
	yO = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = jk + c
	U2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	yP = U2 + yO
	*(*int32)(unsafe.Add(a, uint32(bV))) = yP
	yQ = bV + 4
	U3 = *(*int32)(unsafe.Add(a, uint32(yQ)))
	yR = U3 + yP
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yR
	yS = bV + 8
	U4 = *(*int32)(unsafe.Add(a, uint32(yS)))
	yT = U4 + yR
	*(*int32)(unsafe.Add(a, uint32(yS))) = yT
	yU = bV + 12
	U5 = *(*int32)(unsafe.Add(a, uint32(yU)))
	yV = U5 + yT
	*(*int32)(unsafe.Add(a, uint32(yU))) = yV
	yW = jk + 16
	if yW != 1028 {
		jk = yW
		yO = yV
		goto he
	}
	yX = 0
	if bc != 0 {
		goto hf
	}
	y6 = yX
hg:
	jo = *(*int32)(unsafe.Add(a, uint32(t+y6<<2)))
	if jo < -8388607 {
		goto hh
	}
	y7 = 0
hi:
	y8 = c + int32(uint32(jo^y7)>>14)&1020
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = y9 + 1
	*(*int32)(unsafe.Add(a, uint32(A+y9<<2))) = jo
hj:
	if d5 == 0 {
		goto hk
	}
hl:
	base.MemoryFill(m, c, int32(0), int32(1028))
	jp = t
	za = d
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 4286578688 < uint32(bW) {
		jq = bW
		goto a4
	}
	if bW < 0 {
		goto hn
	}
	jq = bW | -2147483648
a4:
	zb = c + int32(uint32(jq)>>22)&1020
	U6 = *(*int32)(unsafe.Add(a, uint32(zb)+4))
	zc = 1
	*(*int32)(unsafe.Add(a, uint32(zb)+4)) = U6 + zc
	zd = za - zc
	if zd != 0 {
		jp = jp + 4
		za = zd
		goto hm
	}
	ze = 0
	jr = ze
	zf = ze
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = jr + (c | 4)
	U7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	zg = U7 + zf
	*(*int32)(unsafe.Add(a, uint32(bX))) = zg
	zh = bX + 4
	U8 = *(*int32)(unsafe.Add(a, uint32(zh)))
	zi = U8 + zg
	*(*int32)(unsafe.Add(a, uint32(zh))) = zi
	zj = bX + 8
	U9 = *(*int32)(unsafe.Add(a, uint32(zj)))
	zk = U9 + zi
	*(*int32)(unsafe.Add(a, uint32(zj))) = zk
	zl = bX + 12
	Va = *(*int32)(unsafe.Add(a, uint32(zl)))
	zm = Va + zk
	*(*int32)(unsafe.Add(a, uint32(zl))) = zm
	zn = jr + 16
	if zn != 1024 {
		jr = zn
		zf = zm
		goto ho
	}
	js = t
	zo = d
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(js)))
	if 4286578688 < uint32(bd) {
		jt = bd
		goto a5
	}
	if bd < 0 {
		goto hq
	}
	jt = bd | -2147483648
a5:
	zp = c + int32(uint32(jt)>>22)&1020
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	zr = 1
	*(*int32)(unsafe.Add(a, uint32(zp))) = zq + zr
	*(*int32)(unsafe.Add(a, uint32(A+zq<<2))) = bd
	zs = zo - zr
	if zs != 0 {
		js = js + 4
		zo = zs
		goto hp
	}
	if d5 == 0 {
		goto hr
	}
hs:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto a
dE:
	if I != 0 {
		goto ht
	}
	OQ = *(*int64)(unsafe.Add(a, uint32(f+40)))
	u8 = base.I32_wrap_i64(OQ)
	if OQ&-4294967296 != -523986010112 {
		goto hu
	}
	u9 = 0
hv:
	va = 1
	m.StepsLeft = b - 1
	Fn6384(m, u9, u8+d<<3, base.I32_clz(d)<<(uint(va)%32)^62, va)
	a = m.M
	b = m.StepsLeft
	goto a
dF:
	if I != 0 {
		goto hw
	}
	if uint32(d) <= 64 {
		goto hx
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1082331758592
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | 1
	uw = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 268435199 < uint32(ux) {
		goto a6
	}
	uy = 2
	uz = ux << (uint(uy) % 32)
	uA = (0 - base.I32_clz(uz+1023)) & 31
	if uint32(uA) < uint32(uy) {
		goto a6
	}
	im = int32(1) << (uint(uA) % 32)
	uB = int32(uint32(im) >> 2)
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dN != c+16 {
		goto hy
	}
	uC = im & -4
	m.StepsLeft = b - 1
	uD = Fn1061(m, uC)
	a = m.M
	b = m.StepsLeft
	if uD != 0 {
		ip = uz
		uG = dN
		iq = uD
		goto a7
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in&1 != 0 {
		goto hz
	}
	Tp = 1
	*(*uint8)(unsafe.Add(a, uint32(in)+73)) = uint8(Tp)
	aR = 0
j:
	if aR != 0 {
		goto hA
	}
hB:
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uw != u0 {
		goto hC
	}
hD:
	if aR != 0 {
		goto a
	}
	g = 0
	goto b
a8:
	S2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	tQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = S2 + tQ
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	S3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = S3 - tQ
	g = tP
	goto b
dG:
	if I != 0 {
		goto hE
	}
	OO = *(*int64)(unsafe.Add(a, uint32(f+40)))
	tN = base.I32_wrap_i64(OO)
	if OO&-4294967296 != -523986010112 {
		goto hF
	}
	dG = 0
hG:
	h9 = tN + d<<3
	if dG != h9 {
		goto hH
	}
hI:
	goto a
dH:
	if I != 0 {
		goto hJ
	}
	ON = *(*int64)(unsafe.Add(a, uint32(f+40)))
	tE = base.I32_wrap_i64(ON)
	if ON&-4294967296 != -523986010112 {
		goto hK
	}
	dE = 0
hL:
	h6 = tE + d<<3
	if dE != h6 {
		goto hM
	}
hN:
	goto a
dI:
	if I != 0 {
		goto hO
	}
	if 129024 <= uint32(d) {
		goto hP
	}
	if uint32(d) <= 64 {
		goto hQ
	}
	hz = 1
	ac = d << (uint(hz) % 32)
	rk = 0
	if ac == rk {
		bA = rk
		goto a9
	}
	OL = base.I64_extend_i32_u(ac) * base.I64_extend_i32_u(hz)
	rl = base.I32_wrap_i64(OL)
	if uint32(ac|hz) < 65536 {
		bA = rl
		goto a9
	}
	if base.I32_wrap_i64(int64(uint64(OL)>>32)) != 0 {
		goto hR
	}
	rm = rl
hS:
	bA = rm
a9:
	m.StepsLeft = b - 1
	bB = Fn1061(m, bA)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto ba
	}
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(bB-4))))
	rn = 0
	if base.B2i32(RQ&3 == rn)|base.B2i32(bA == rn) != 0 {
		goto ba
	}
	base.MemoryFill(m, bB, int32(0), bA)
ba:
	if bB == 0 {
		goto hT
	}
	am = bB
hU:
	an = *(*int32)(unsafe.Add(a, uint32(f+40)))
	base.MemoryFill(m, c, int32(0), int32(1028))
	rp = d - 1
	if rp != 0 {
		goto hV
	}
	rz = s
hW:
	rA = int32(*(*int16)(unsafe.Add(a, uint32(an+rz<<1))))
	if rA < -1023 {
		goto hX
	}
	rB = 0
hY:
	rC = c + (rA^rB)&255<<2
	R1 = *(*int32)(unsafe.Add(a, uint32(rC)+4))
	*(*int32)(unsafe.Add(a, uint32(rC)+4)) = R1 + 1
hZ:
	rD = 0
	hC = 4
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = hC + c
	R2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	rE = R2 + rD
	*(*int32)(unsafe.Add(a, uint32(bC))) = rE
	rF = bC + 4
	R3 = *(*int32)(unsafe.Add(a, uint32(rF)))
	rG = R3 + rE
	*(*int32)(unsafe.Add(a, uint32(rF))) = rG
	rH = bC + 8
	R4 = *(*int32)(unsafe.Add(a, uint32(rH)))
	rI = R4 + rG
	*(*int32)(unsafe.Add(a, uint32(rH))) = rI
	rJ = bC + 12
	R5 = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = R5 + rI
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rK
	rL = hC + 16
	if rL != 1028 {
		rD = rK
		hC = rL
		goto h0
	}
	rM = 0
	if rp != 0 {
		goto h1
	}
	rY = rM
h2:
	hG = int32(*(*int16)(unsafe.Add(a, uint32(an+rY<<1))))
	if hG < -1023 {
		goto h3
	}
	rZ = 0
h4:
	r0 = c + (hG^rZ)&255<<2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	r2 = 1
	*(*int32)(unsafe.Add(a, uint32(r0))) = r1 + r2
	*(*uint16)(unsafe.Add(a, uint32(am+r1<<(uint(r2)%32)))) = uint16(hG)
h5:
	r3 = 0
	r4 = base.B2i32(ac == r3)
	if r4 == r3 {
		goto h6
	}
h7:
	base.MemoryFill(m, c, int32(0), int32(1028))
	r5 = d
	hH = an
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
	if 64512 < uint32(bD) {
		hI = bD
		goto bb
	}
	if base.I32_extend16_s(bD) < 0 {
		goto h9
	}
	hI = bD | -32768
bb:
	r6 = c + int32(uint32(hI&65280)>>6)
	R6 = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	r7 = 1
	*(*int32)(unsafe.Add(a, uint32(r6)+4)) = R6 + r7
	r8 = r5 - r7
	if r8 != 0 {
		r5 = r8
		hH = hH + 2
		goto h8
	}
	r9 = 0
	sa = r9
	hJ = r9
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = hJ + (c | 4)
	R7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	sb = R7 + sa
	*(*int32)(unsafe.Add(a, uint32(bE))) = sb
	sc = bE + 4
	R8 = *(*int32)(unsafe.Add(a, uint32(sc)))
	sd = R8 + sb
	*(*int32)(unsafe.Add(a, uint32(sc))) = sd
	se = bE + 8
	R9 = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = R9 + sd
	*(*int32)(unsafe.Add(a, uint32(se))) = sf
	sg = bE + 12
	Sa = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = Sa + sf
	*(*int32)(unsafe.Add(a, uint32(sg))) = sh
	si = hJ + 16
	if si != 1024 {
		sa = sh
		hJ = si
		goto ia
	}
	hK = an
	sj = d
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	if 64512 < uint32(a3) {
		hL = a3
		goto bc
	}
	if base.I32_extend16_s(a3) < 0 {
		goto ic
	}
	hL = a3 | -32768
bc:
	sk = c + int32(uint32(hL&65280)>>6)
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	hM = 1
	*(*int32)(unsafe.Add(a, uint32(sk))) = sl + hM
	*(*uint16)(unsafe.Add(a, uint32(am+sl<<(uint(hM)%32)))) = uint16(a3)
	sm = sj - hM
	if sm != 0 {
		hK = hK + 2
		sj = sm
		goto ib
	}
	if r4 == 0 {
		goto id
	}
ie:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto a
dz:
	if I == 0 {
		goto eg
	}
	if uint32(d) < 129024 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4
	pJ = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | pJ
	pK = 3
	m.StepsLeft = b - 1
	pL = Fn11042(m, c, 65536, 2, pK, pK, 268435455, 4, pJ)
	a = m.M
	b = m.StepsLeft
	if pL != 0 {
		goto ig
	}
ih:
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p5 != 4 {
		goto ii
	}
ij:
	if pL != 0 {
		goto a
	}
	g = 0
	goto b
dy:
	if I != 0 {
		goto ik
	}
	if uint32(d) <= 64 {
		goto il
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1082331758592
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | 1
	pe = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 268435199 < uint32(pf) {
		goto bd
	}
	pg = 2
	ph = pf << (uint(pg) % 32)
	pi = (0 - base.I32_clz(ph+1023)) & 31
	if uint32(pi) < uint32(pg) {
		goto bd
	}
	gQ = int32(1) << (uint(pi) % 32)
	pj = int32(uint32(gQ) >> 2)
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if da != c+16 {
		goto im
	}
	pk = gQ & -4
	m.StepsLeft = b - 1
	pl = Fn1061(m, pk)
	a = m.M
	b = m.StepsLeft
	if pl != 0 {
		gT = ph
		po = da
		gU = pl
		goto be
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if gR&1 != 0 {
		goto in
	}
	Rg = 1
	*(*uint8)(unsafe.Add(a, uint32(gR)+73)) = uint8(Rg)
	aJ = 0
k:
	if aJ != 0 {
		goto io
	}
ip:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if pe != pI {
		goto iq
	}
ir:
	if aJ != 0 {
		goto a
	}
	g = 0
	goto b
dx:
	if I != 0 {
		goto is
	}
	if uint32(d) <= 64 {
		goto it
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1082331758592
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | 1
	n6 = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 268435199 < uint32(n7) {
		goto bf
	}
	n8 = 2
	n9 = n7 << (uint(n8) % 32)
	oa = (0 - base.I32_clz(n9+1023)) & 31
	if uint32(oa) < uint32(n8) {
		goto bf
	}
	gr = int32(1) << (uint(oa) % 32)
	ob = int32(uint32(gr) >> 2)
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cZ != c+16 {
		goto iu
	}
	oc = gr & -4
	m.StepsLeft = b - 1
	od = Fn1061(m, oc)
	a = m.M
	b = m.StepsLeft
	if od != 0 {
		gu = n9
		og = cZ
		gv = od
		goto bg
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if gs&1 != 0 {
		goto iv
	}
	QH = 1
	*(*uint8)(unsafe.Add(a, uint32(gs)+73)) = uint8(QH)
	aH = 0
l:
	if aH != 0 {
		goto iw
	}
ix:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n6 != oz {
		goto iy
	}
iz:
	if aH != 0 {
		goto a
	}
	g = 0
	goto b
dt:
	nr = 25494080
	goto du
dv:
	ns = 25493792
	goto dw
is:
	if uint32(d) <= 64 {
		goto iA
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1082331758592
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | 1
	nA = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 268435199 < uint32(nB) {
		goto bh
	}
	nC = 2
	nD = nB << (uint(nC) % 32)
	nE = (0 - base.I32_clz(nD+1023)) & 31
	if uint32(nE) < uint32(nC) {
		goto bh
	}
	gd = int32(1) << (uint(nE) % 32)
	nF = int32(uint32(gd) >> 2)
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cU != c+16 {
		goto iB
	}
	nG = gd & -4
	m.StepsLeft = b - 1
	nH = Fn1061(m, nG)
	a = m.M
	b = m.StepsLeft
	if nH != 0 {
		gg = nD
		nK = cU
		gh = nH
		goto bi
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if ge&1 != 0 {
		goto iC
	}
	Qt = 1
	*(*uint8)(unsafe.Add(a, uint32(ge)+73)) = uint8(Qt)
	aG = 0
m:
	if aG != 0 {
		goto iD
	}
iE:
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if nA != n3 {
		goto iF
	}
iG:
	if aG != 0 {
		goto a
	}
	g = 0
	goto b
iA:
	nt = 0
	m.StepsLeft = b - 1
	nu = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if nu == nt {
		goto iH
	}
	ai = nu
iI:
	nw = *(*int32)(unsafe.Add(a, uint32(f+40)))
	nx = 0
	ny = base.B2i32(d == nx)
	if ny == nx {
		goto iJ
	}
iK:
	gc = ai + d
	if ai != gc {
		goto iL
	}
iM:
	if ny == 0 {
		goto iN
	}
iO:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto a
iH:
	Ql = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nv = 0
	Qm = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm+172)))
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+112))
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)+968))
	if Qp != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3511(m, Ql+832)
	a = m.M
	b = m.StepsLeft
	switch nv {
	case 0:
		goto iP
	case 1:
		goto iQ
	case 2:
		goto iR
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
iS:
	if gb == 0 {
		g = nt
		goto b
	}
	ai = gb
	goto iI
bj:
	goto iS
E:
	gb = 0
	goto bj
F:
	if cT != 0 {
		gb = cT
		goto bj
	}
	if l0 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto E
iP:
	m.StepsLeft = b - 1
	Qs = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	cT = Qs
	goto F
iR:
	m.StepsLeft = b - 1
	Qr = Fn1064(m, nv, d)
	a = m.M
	b = m.StepsLeft
	cT = Qr
	goto F
iQ:
	m.StepsLeft = b - 1
	Qq = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	cT = Qq
	goto F
iJ:
	base.MemoryCopy(m, ai, nw, d)
	goto iK
iL:
	nz = 1
	m.StepsLeft = b - 1
	Fn582(m, ai, gc, base.I32_clz(gc-ai)<<(uint(nz)%32)^62, nz)
	a = m.M
	b = m.StepsLeft
	goto iM
iN:
	base.MemoryCopy(m, nw, ai, d)
	goto iO
bk:
	aG = nQ
	goto m
bl:
	nQ = 1
	goto bk
iB:
	nL = gd & -4
	m.StepsLeft = b - 1
	nM = Fn1064(m, cU, nL)
	a = m.M
	b = m.StepsLeft
	if nM != 0 {
		nP = nM
		goto bm
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if gi&1 == 0 {
		goto iT
	}
	nN = gi & -2
	Qz = *(*int32)(unsafe.Add(a, uint32(nN)+112))
	m.StepsLeft = b - 1
	nO = Fn5610(m, Qz, 2, nL, cU, nN)
	a = m.M
	b = m.StepsLeft
	if nO != 0 {
		nP = nO
		goto bm
	}
	aG = 0
	goto m
bi:
	if gg != 0 {
		goto iU
	}
iV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gh
	goto bl
iC:
	cV = 0
	nI = ge & -2
	Qv = *(*int32)(unsafe.Add(a, uint32(nI)+112))
	m.StepsLeft = b - 1
	nJ = Fn5610(m, Qv, cV, nG, cV, nI)
	a = m.M
	b = m.StepsLeft
	if nJ == cV {
		nQ = cV
		goto bk
	}
	Qw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Qx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = Qw << 2
	nK = Qx
	gh = nJ
	goto bi
bh:
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if gf&1 == 0 {
		Qu = 1
		*(*uint8)(unsafe.Add(a, uint32(gf)+74)) = uint8(Qu)
		aG = 0
		goto m
	}
	m.StepsLeft = b - 1
	Fn6732(m, gf&-2)
	a = m.M
	b = m.StepsLeft
	aG = 0
	goto m
iU:
	base.MemoryCopy(m, gh, nK, gg)
	goto iV
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nP
	goto bl
iT:
	Qy = 1
	*(*uint8)(unsafe.Add(a, uint32(gi)+73)) = uint8(Qy)
	aG = 0
	goto m
iD:
	QA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = QA + QB<<2
	nR = cW + 1024
	nS = cW + 4
	if uint32(nS) < uint32(nR) {
		goto iW
	}
	nT = nS
iX:
	nU = (nT+(cW^-1))&-4 + 4
	if nU != 0 {
		goto iY
	}
iZ:
	QC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = QC + 256
	nV = *(*int32)(unsafe.Add(a, uint32(f+40)))
	gj = s
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(gj+nV))))
	gk = QD ^ 128
	if uint32(nW) <= uint32(gk) {
		bl = nW
		bm = gk
		goto g
	}
	QE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nX = QE + gk<<2
	QF = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = 1
	*(*int32)(unsafe.Add(a, uint32(nX))) = QF + nY
	nZ = gj + nY
	if d != nZ {
		gj = nZ
		goto i0
	}
	n0 = 255
	gl = B
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gm = n0
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = gm + 1
	gp = gn & 255
	if uint32(n1) <= uint32(gp) {
		fY = n1
		fZ = gp
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(QG+gp<<2)))
	if cX == 0 {
		gm = gn
		goto i2
	}
	if cX != 0 {
		goto i3
	}
i4:
	n2 = cX + gl
	if uint32(n2) < uint32(d) {
		n0 = gn
		gl = n2
		goto i1
	}
	goto iE
iW:
	nT = nR
	goto iX
iY:
	base.MemoryFill(m, cW, int32(0), nU)
	goto iZ
i3:
	base.MemoryFill(m, nV+gl, gm-127, cX)
	goto i4
iF:
	m.StepsLeft = b - 1
	Fn1062(m, n3)
	a = m.M
	b = m.StepsLeft
	goto iG
it:
	OI = *(*int64)(unsafe.Add(a, uint32(f+40)))
	n4 = base.I32_wrap_i64(OI)
	if OI&-4294967296 != -523986010112 {
		goto i5
	}
	cY = 0
i6:
	gq = n4 + d
	if cY != gq {
		goto i7
	}
i8:
	goto a
i5:
	cY = n4
	goto i6
i7:
	n5 = 1
	m.StepsLeft = b - 1
	Fn582(m, cY, gq, base.I32_clz(gq-cY)<<(uint(n5)%32)^62, n5)
	a = m.M
	b = m.StepsLeft
	goto i8
bn:
	aH = om
	goto l
bo:
	om = 1
	goto bn
iu:
	oh = gr & -4
	m.StepsLeft = b - 1
	oi = Fn1064(m, cZ, oh)
	a = m.M
	b = m.StepsLeft
	if oi != 0 {
		ol = oi
		goto bp
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if gw&1 == 0 {
		goto i9
	}
	oj = gw & -2
	QN = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	m.StepsLeft = b - 1
	ok = Fn5610(m, QN, 2, oh, cZ, oj)
	a = m.M
	b = m.StepsLeft
	if ok != 0 {
		ol = ok
		goto bp
	}
	aH = 0
	goto l
bg:
	if gu != 0 {
		goto ja
	}
jb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ob
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gv
	goto bo
iv:
	c0 = 0
	oe = gs & -2
	QJ = *(*int32)(unsafe.Add(a, uint32(oe)+112))
	m.StepsLeft = b - 1
	of = Fn5610(m, QJ, c0, oc, c0, oe)
	a = m.M
	b = m.StepsLeft
	if of == c0 {
		om = c0
		goto bn
	}
	QK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	QL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = QK << 2
	og = QL
	gv = of
	goto bg
bf:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if gt&1 == 0 {
		QI = 1
		*(*uint8)(unsafe.Add(a, uint32(gt)+74)) = uint8(QI)
		aH = 0
		goto l
	}
	m.StepsLeft = b - 1
	Fn6732(m, gt&-2)
	a = m.M
	b = m.StepsLeft
	aH = 0
	goto l
ja:
	base.MemoryCopy(m, gv, og, gu)
	goto jb
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ob
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ol
	goto bo
i9:
	QM = 1
	*(*uint8)(unsafe.Add(a, uint32(gw)+73)) = uint8(QM)
	aH = 0
	goto l
iw:
	QO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c1 = QO + QP<<2
	on = c1 + 1024
	oo = c1 + 4
	if uint32(oo) < uint32(on) {
		goto jc
	}
	op = oo
jd:
	oq = (op+(c1^-1))&-4 + 4
	if oq != 0 {
		goto je
	}
jf:
	QQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = QQ + 256
	or = *(*int32)(unsafe.Add(a, uint32(f+40)))
	gx = s
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+8))
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(gx+or))))
	gy = QR ^ 128
	if uint32(os) <= uint32(gy) {
		bl = os
		bm = gy
		goto g
	}
	QS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ot = QS + gy<<2
	QT = *(*int32)(unsafe.Add(a, uint32(ot)))
	ou = 1
	*(*int32)(unsafe.Add(a, uint32(ot))) = QT + ou
	ov = gx + ou
	if d != ov {
		gx = ov
		goto jg
	}
	ow = 255
	gz = B
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gA = ow
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = gA + 1
	gC = gB & 255
	if uint32(ox) <= uint32(gC) {
		fY = ox
		fZ = gC
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(QU+gC<<2)))
	if c2 == 0 {
		gA = gB
		goto ji
	}
	if c2 != 0 {
		goto jj
	}
jk:
	oy = c2 + gz
	if uint32(oy) < uint32(d) {
		ow = gB
		gz = oy
		goto jh
	}
	goto ix
jc:
	op = on
	goto jd
je:
	base.MemoryFill(m, c1, int32(0), oq)
	goto jf
jj:
	base.MemoryFill(m, or+gz, gA-127, c2)
	goto jk
iy:
	m.StepsLeft = b - 1
	Fn1062(m, oz)
	a = m.M
	b = m.StepsLeft
	goto iz
ik:
	if uint32(d) <= 64 {
		goto jl
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1082331758592
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | 1
	oH = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 268435199 < uint32(oI) {
		goto bq
	}
	oJ = 2
	oK = oI << (uint(oJ) % 32)
	oL = (0 - base.I32_clz(oK+1023)) & 31
	if uint32(oL) < uint32(oJ) {
		goto bq
	}
	gF = int32(1) << (uint(oL) % 32)
	oM = int32(uint32(gF) >> 2)
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c4 != c+16 {
		goto jm
	}
	oN = gF & -4
	m.StepsLeft = b - 1
	oO = Fn1061(m, oN)
	a = m.M
	b = m.StepsLeft
	if oO != 0 {
		gI = oK
		oR = c4
		gJ = oO
		goto br
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	if gG&1 != 0 {
		goto jn
	}
	Q3 = 1
	*(*uint8)(unsafe.Add(a, uint32(gG)+73)) = uint8(Q3)
	aI = 0
n:
	if aI != 0 {
		goto jo
	}
jp:
	pb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oH != pb {
		goto jq
	}
jr:
	if aI != 0 {
		goto a
	}
	g = 0
	goto b
jl:
	oA = 0
	m.StepsLeft = b - 1
	oB = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if oB == oA {
		goto js
	}
	aj = oB
jt:
	oD = *(*int32)(unsafe.Add(a, uint32(f+40)))
	oE = 0
	oF = base.B2i32(d == oE)
	if oF == oE {
		goto ju
	}
jv:
	gE = aj + d
	if aj != gE {
		goto jw
	}
jx:
	if oF == 0 {
		goto jy
	}
jz:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto a
js:
	QV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	oC = 0
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW+172)))
	QY = *(*int32)(unsafe.Add(a, uint32(QX)+112))
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)+968))
	if QZ != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3511(m, QV+832)
	a = m.M
	b = m.StepsLeft
	switch oC {
	case 0:
		goto jA
	case 1:
		goto jB
	case 2:
		goto jC
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
jD:
	if gD == 0 {
		g = oA
		goto b
	}
	aj = gD
	goto jt
bs:
	goto jD
G:
	gD = 0
	goto bs
H:
	if c3 != 0 {
		gD = c3
		goto bs
	}
	if l0 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto G
jA:
	m.StepsLeft = b - 1
	Q2 = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = Q2
	goto H
jC:
	m.StepsLeft = b - 1
	Q1 = Fn1064(m, oC, d)
	a = m.M
	b = m.StepsLeft
	c3 = Q1
	goto H
jB:
	m.StepsLeft = b - 1
	Q0 = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	c3 = Q0
	goto H
ju:
	base.MemoryCopy(m, aj, oD, d)
	goto jv
jw:
	oG = 1
	m.StepsLeft = b - 1
	Fn585(m, aj, gE, base.I32_clz(gE-aj)<<(uint(oG)%32)^62, oG)
	a = m.M
	b = m.StepsLeft
	goto jx
jy:
	base.MemoryCopy(m, oD, aj, d)
	goto jz
bt:
	aI = oX
	goto n
bu:
	oX = 1
	goto bt
jm:
	oS = gF & -4
	m.StepsLeft = b - 1
	oT = Fn1064(m, c4, oS)
	a = m.M
	b = m.StepsLeft
	if oT != 0 {
		oW = oT
		goto bv
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	if gK&1 == 0 {
		goto jE
	}
	oU = gK & -2
	Q9 = *(*int32)(unsafe.Add(a, uint32(oU)+112))
	m.StepsLeft = b - 1
	oV = Fn5610(m, Q9, 2, oS, c4, oU)
	a = m.M
	b = m.StepsLeft
	if oV != 0 {
		oW = oV
		goto bv
	}
	aI = 0
	goto n
br:
	if gI != 0 {
		goto jF
	}
jG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = oM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gJ
	goto bu
jn:
	c5 = 0
	oP = gG & -2
	Q5 = *(*int32)(unsafe.Add(a, uint32(oP)+112))
	m.StepsLeft = b - 1
	oQ = Fn5610(m, Q5, c5, oN, c5, oP)
	a = m.M
	b = m.StepsLeft
	if oQ == c5 {
		oX = c5
		goto bt
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = Q6 << 2
	oR = Q7
	gJ = oQ
	goto br
bq:
	gH = *(*int32)(unsafe.Add(a, uint32(c)))
	if gH&1 == 0 {
		Q4 = 1
		*(*uint8)(unsafe.Add(a, uint32(gH)+74)) = uint8(Q4)
		aI = 0
		goto n
	}
	m.StepsLeft = b - 1
	Fn6732(m, gH&-2)
	a = m.M
	b = m.StepsLeft
	aI = 0
	goto n
jF:
	base.MemoryCopy(m, gJ, oR, gI)
	goto jG
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = oM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oW
	goto bu
jE:
	Q8 = 1
	*(*uint8)(unsafe.Add(a, uint32(gK)+73)) = uint8(Q8)
	aI = 0
	goto n
jo:
	Ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = Ra + Rb<<2
	oY = c6 + 1024
	oZ = c6 + 4
	if uint32(oZ) < uint32(oY) {
		goto jH
	}
	o0 = oZ
jI:
	o1 = (o0+(c6^-1))&-4 + 4
	if o1 != 0 {
		goto jJ
	}
jK:
	Rc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Rc + 256
	o2 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	gL = s
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL+o2))))
	if uint32(o3) <= uint32(gM) {
		bl = o3
		bm = gM
		goto g
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o4 = Rd + gM<<2
	Re = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = 1
	*(*int32)(unsafe.Add(a, uint32(o4))) = Re + o5
	o6 = gL + o5
	if d != o6 {
		gL = o6
		goto jL
	}
	o7 = 255
	gN = B
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o9 = o7
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = o9 + 1
	gO = c7 & 255
	if uint32(o8) <= uint32(gO) {
		fQ = o8
		fR = gO
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Rf+gO<<2)))
	if c8 == 0 {
		o9 = c7
		goto jN
	}
	if c8 != 0 {
		goto jO
	}
jP:
	pa = c8 + gN
	if uint32(pa) < uint32(d) {
		o7 = c7
		gN = pa
		goto jM
	}
	goto jp
jH:
	o0 = oY
	goto jI
jJ:
	base.MemoryFill(m, c6, int32(0), o1)
	goto jK
jO:
	base.MemoryFill(m, gN+o2, c7, c8)
	goto jP
jq:
	m.StepsLeft = b - 1
	Fn1062(m, pb)
	a = m.M
	b = m.StepsLeft
	goto jr
il:
	OJ = *(*int64)(unsafe.Add(a, uint32(f+40)))
	pc = base.I32_wrap_i64(OJ)
	if OJ&-4294967296 != -523986010112 {
		goto jQ
	}
	c9 = 0
jR:
	gP = pc + d
	if c9 != gP {
		goto jS
	}
jT:
	goto a
jQ:
	c9 = pc
	goto jR
jS:
	pd = 1
	m.StepsLeft = b - 1
	Fn585(m, c9, gP, base.I32_clz(gP-c9)<<(uint(pd)%32)^62, pd)
	a = m.M
	b = m.StepsLeft
	goto jT
bw:
	aJ = pu
	goto k
bx:
	pu = 1
	goto bw
im:
	pp = gQ & -4
	m.StepsLeft = b - 1
	pq = Fn1064(m, da, pp)
	a = m.M
	b = m.StepsLeft
	if pq != 0 {
		pt = pq
		goto by
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if gV&1 == 0 {
		goto jU
	}
	pr = gV & -2
	Rm = *(*int32)(unsafe.Add(a, uint32(pr)+112))
	m.StepsLeft = b - 1
	ps = Fn5610(m, Rm, 2, pp, da, pr)
	a = m.M
	b = m.StepsLeft
	if ps != 0 {
		pt = ps
		goto by
	}
	aJ = 0
	goto k
be:
	if gT != 0 {
		goto jV
	}
jW:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = pj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gU
	goto bx
in:
	db = 0
	pm = gR & -2
	Ri = *(*int32)(unsafe.Add(a, uint32(pm)+112))
	m.StepsLeft = b - 1
	pn = Fn5610(m, Ri, db, pk, db, pm)
	a = m.M
	b = m.StepsLeft
	if pn == db {
		pu = db
		goto bw
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Rk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = Rj << 2
	po = Rk
	gU = pn
	goto be
bd:
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if gS&1 == 0 {
		Rh = 1
		*(*uint8)(unsafe.Add(a, uint32(gS)+74)) = uint8(Rh)
		aJ = 0
		goto k
	}
	m.StepsLeft = b - 1
	Fn6732(m, gS&-2)
	a = m.M
	b = m.StepsLeft
	aJ = 0
	goto k
jV:
	base.MemoryCopy(m, gU, po, gT)
	goto jW
by:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = pj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pt
	goto bx
jU:
	Rl = 1
	*(*uint8)(unsafe.Add(a, uint32(gV)+73)) = uint8(Rl)
	aJ = 0
	goto k
io:
	Rn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ro = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dc = Rn + Ro<<2
	pv = dc + 1024
	pw = dc + 4
	if uint32(pw) < uint32(pv) {
		goto jX
	}
	px = pw
jY:
	py = (px+(dc^-1))&-4 + 4
	if py != 0 {
		goto jZ
	}
j0:
	Rp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Rp + 256
	pz = *(*int32)(unsafe.Add(a, uint32(f+40)))
	gW = s
j1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+pz))))
	if uint32(pA) <= uint32(gX) {
		bl = pA
		bm = gX
		goto g
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pB = Rq + gX<<2
	Rr = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = 1
	*(*int32)(unsafe.Add(a, uint32(pB))) = Rr + pC
	pD = gW + pC
	if d != pD {
		gW = pD
		goto j1
	}
	pE = 255
	gY = B
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pG = pE
j3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = pG + 1
	gZ = dd & 255
	if uint32(pF) <= uint32(gZ) {
		fQ = pF
		fR = gZ
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(Rs+gZ<<2)))
	if de == 0 {
		pG = dd
		goto j3
	}
	if de != 0 {
		goto j4
	}
j5:
	pH = de + gY
	if uint32(pH) < uint32(d) {
		pE = dd
		gY = pH
		goto j2
	}
	goto ip
jX:
	px = pv
	goto jY
jZ:
	base.MemoryFill(m, dc, int32(0), py)
	goto j0
j4:
	base.MemoryFill(m, gY+pz, dd, de)
	goto j5
iq:
	m.StepsLeft = b - 1
	Fn1062(m, pI)
	a = m.M
	b = m.StepsLeft
	goto ir
j6:
	bj = pR
	bk = g2
	goto h
ig:
	Rt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ru = *(*int32)(unsafe.Add(a, uint32(c)+8))
	df = Rt + Ru<<2
	pM = df + 262144
	pN = df + 4
	if uint32(pN) < uint32(pM) {
		goto j7
	}
	pO = pN
j8:
	pP = (pO+(df^-1))&-4 + 4
	if pP != 0 {
		goto j9
	}
ka:
	Rv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Rv + 65536
	g0 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	g1 = g0
	pQ = d
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Rw = int32(*(*uint16)(unsafe.Add(a, uint32(g1))))
	g2 = Rw ^ 32768
	if uint32(pR) <= uint32(g2) {
		goto j6
	}
	Rx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pS = 2
	pT = Rx + g2<<(uint(pS)%32)
	Ry = *(*int32)(unsafe.Add(a, uint32(pT)))
	pU = 1
	*(*int32)(unsafe.Add(a, uint32(pT))) = Ry + pU
	pV = pQ - pU
	if pV != 0 {
		g1 = g1 + pS
		pQ = pV
		goto kb
	}
	pW = 65535
	dg = B
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g3 = pW
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = g3 + 1
	g5 = g4 & 65535
	if uint32(pX) <= uint32(g5) {
		fY = pX
		fZ = g5
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Rz+g5<<2)))
	if bq == 0 {
		g3 = g4
		goto kd
	}
	br = g3 - 32767
	g6 = bq & 3
	if g6 == 0 {
		goto ke
	}
	g7 = g0 + dg<<1
	pY = g6
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(g7))) = uint16(br)
	pZ = pY - 1
	if pZ != 0 {
		g7 = g7 + 2
		pY = pZ
		goto kf
	}
	p0 = bq & -4
	dh = g6 + dg
kg:
	if 4 <= uint32(bq) {
		goto kh
	}
	g9 = dh
ki:
	if uint32(g9) < uint32(d) {
		pW = g4
		dg = g9
		goto kc
	}
	goto ih
j7:
	pO = pM
	goto j8
j9:
	base.MemoryFill(m, df, int32(0), pP)
	goto ka
ke:
	p0 = bq
	dh = dg
	goto kg
kh:
	aW = g0 + dh<<1
	p1 = p0
	p2 = dh
kj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(aW+6))) = uint16(br)
	g8 = 4
	*(*uint16)(unsafe.Add(a, uint32(aW+g8))) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(aW+2))) = uint16(br)
	p3 = p2 + g8
	p4 = p1 - g8
	if p4 != 0 {
		aW = aW + 8
		p1 = p4
		p2 = p3
		goto kj
	}
	g9 = p3
	goto ki
ii:
	m.StepsLeft = b - 1
	Fn1062(m, p5)
	a = m.M
	b = m.StepsLeft
	goto ij
kk:
	j = d << 1
	if uint32(d) <= 64 {
		goto kl
	}
	ss = 1
	st = 0
	if j == st {
		bF = st
		goto bz
	}
	OM = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(ss)
	su = base.I32_wrap_i64(OM)
	if uint32(j|ss) < 65536 {
		bF = su
		goto bz
	}
	if base.I32_wrap_i64(int64(uint64(OM)>>32)) != 0 {
		goto km
	}
	sv = su
kn:
	bF = sv
bz:
	m.StepsLeft = b - 1
	bG = Fn1061(m, bF)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto bA
	}
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(bG-4))))
	sw = 0
	if base.B2i32(Sj&3 == sw)|base.B2i32(bF == sw) != 0 {
		goto bA
	}
	base.MemoryFill(m, bG, int32(0), bF)
bA:
	if bG == 0 {
		goto ko
	}
	ad = bG
kp:
	sy = *(*int32)(unsafe.Add(a, uint32(f+40)))
	m.StepsLeft = b - 1
	sz = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if sz == 0 {
		goto kq
	}
	J = sz
kr:
	sA = 0
	dA = base.B2i32(j == sA)
	if dA == sA {
		goto ks
	}
kt:
	base.MemoryFill(m, c, int32(0), int32(1028))
	sB = d - 1
	if sB != 0 {
		goto ku
	}
	sL = s
kv:
	sM = int32(*(*int16)(unsafe.Add(a, uint32(J+sL<<1))))
	if sM < -1023 {
		goto kw
	}
	sN = 0
kx:
	sO = c + (sM^sN)&255<<2
	SC = *(*int32)(unsafe.Add(a, uint32(sO)+4))
	*(*int32)(unsafe.Add(a, uint32(sO)+4)) = SC + 1
ky:
	sP = 0
	hT = 4
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = hT + c
	SD = *(*int32)(unsafe.Add(a, uint32(bH)))
	sQ = SD + sP
	*(*int32)(unsafe.Add(a, uint32(bH))) = sQ
	sR = bH + 4
	SE = *(*int32)(unsafe.Add(a, uint32(sR)))
	sS = SE + sQ
	*(*int32)(unsafe.Add(a, uint32(sR))) = sS
	sT = bH + 8
	SF = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = SF + sS
	*(*int32)(unsafe.Add(a, uint32(sT))) = sU
	sV = bH + 12
	SG = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = SG + sU
	*(*int32)(unsafe.Add(a, uint32(sV))) = sW
	sX = hT + 16
	if sX != 1028 {
		sP = sW
		hT = sX
		goto kz
	}
	sY = 0
	if sB != 0 {
		goto kA
	}
	ta = sY
kB:
	hX = int32(*(*int16)(unsafe.Add(a, uint32(J+ta<<1))))
	if hX < -1023 {
		goto kC
	}
	tb = 0
kD:
	tc = c + (hX^tb)&255<<2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = 1
	*(*int32)(unsafe.Add(a, uint32(tc))) = td + te
	*(*uint16)(unsafe.Add(a, uint32(ad+td<<(uint(te)%32)))) = uint16(hX)
kE:
	if dA == 0 {
		goto kF
	}
kG:
	base.MemoryFill(m, c, int32(0), int32(1028))
	tf = d
	hY = J
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
	if 64512 < uint32(bI) {
		hZ = bI
		goto bB
	}
	if base.I32_extend16_s(bI) < 0 {
		goto kI
	}
	hZ = bI | -32768
bB:
	tg = c + int32(uint32(hZ&65280)>>6)
	SH = *(*int32)(unsafe.Add(a, uint32(tg)+4))
	th = 1
	*(*int32)(unsafe.Add(a, uint32(tg)+4)) = SH + th
	ti = tf - th
	if ti != 0 {
		tf = ti
		hY = hY + 2
		goto kH
	}
	tj = 0
	tk = tj
	h0 = tj
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = h0 + (c | 4)
	SI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	tl = SI + tk
	*(*int32)(unsafe.Add(a, uint32(bJ))) = tl
	tm = bJ + 4
	SJ = *(*int32)(unsafe.Add(a, uint32(tm)))
	tn = SJ + tl
	*(*int32)(unsafe.Add(a, uint32(tm))) = tn
	to = bJ + 8
	SK = *(*int32)(unsafe.Add(a, uint32(to)))
	tp = SK + tn
	*(*int32)(unsafe.Add(a, uint32(to))) = tp
	tq = bJ + 12
	SL = *(*int32)(unsafe.Add(a, uint32(tq)))
	tr = SL + tp
	*(*int32)(unsafe.Add(a, uint32(tq))) = tr
	ts = h0 + 16
	if ts != 1024 {
		tk = tr
		h0 = ts
		goto kJ
	}
	h1 = J
	tt = d
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
	if 64512 < uint32(a5) {
		h2 = a5
		goto bC
	}
	if base.I32_extend16_s(a5) < 0 {
		goto kL
	}
	h2 = a5 | -32768
bC:
	tu = c + int32(uint32(h2&65280)>>6)
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	h3 = 1
	*(*int32)(unsafe.Add(a, uint32(tu))) = tv + h3
	*(*uint16)(unsafe.Add(a, uint32(ad+tv<<(uint(h3)%32)))) = uint16(a5)
	tw = tt - h3
	if tw != 0 {
		h1 = h1 + 2
		tt = tw
		goto kK
	}
	if dA == 0 {
		goto kM
	}
kN:
	if dA == 0 {
		goto kO
	}
kP:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto a
hO:
	if uint32(d) < 129024 {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4
	p6 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | p6
	p7 = 3
	m.StepsLeft = b - 1
	p8 = Fn11042(m, c, 65536, 2, p7, p7, 268435455, 4, p6)
	a = m.M
	b = m.StepsLeft
	if p8 != 0 {
		goto kQ
	}
kR:
	qG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qG != 4 {
		goto kS
	}
kT:
	if p8 != 0 {
		goto a
	}
	g = 0
	goto b
kU:
	bj = qe
	bk = hc
	goto h
kQ:
	RA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = RA + RB<<2
	p9 = di + 262144
	qa = di + 4
	if uint32(qa) < uint32(p9) {
		goto kV
	}
	qb = qa
kW:
	qc = (qb+(di^-1))&-4 + 4
	if qc != 0 {
		goto kX
	}
kY:
	RC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = RC + 65536
	aK = *(*int32)(unsafe.Add(a, uint32(f+40)))
	qd = d
	ha = aK
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ha))))
	if 64512 < uint32(bs) {
		hb = bs
		goto bD
	}
	if base.I32_extend16_s(bs) < 0 {
		goto k0
	}
	hb = bs + 31745
bD:
	qe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hc = hb & 65535
	if uint32(qe) <= uint32(hc) {
		goto kU
	}
	RD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qf = 2
	qg = RD + hc<<(uint(qf)%32)
	RE = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = 1
	*(*int32)(unsafe.Add(a, uint32(qg))) = RE + qh
	qi = qd - qh
	if qi != 0 {
		qd = qi
		ha = ha + qf
		goto kZ
	}
	qj = 65535
	S = 0
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dj = qj
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = dj + 1
	bt = ak & 65535
	if uint32(qk) <= uint32(bt) {
		goto k3
	}
	G = *(*int32)(unsafe.Add(a, uint32(RF+bt<<2)))
	if G == 0 {
		dj = ak
		goto k2
	}
	if 64513 <= uint32(bt) {
		goto k4
	}
	if uint32(bt) <= 31744 {
		goto k5
	}
	bv = dj - 31744
	hj = G & 3
	if hj == 0 {
		goto k6
	}
	hk = aK + S<<1
	qz = hj
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(hk))) = uint16(bv)
	qA = qz - 1
	if qA != 0 {
		hk = hk + 2
		qz = qA
		goto k7
	}
	qB = G & -4
	dm = S + hj
k8:
	if uint32(G) < 4 {
		aL = dm
		goto o
	}
	qC = qB
	qD = dm
	aZ = aK + dm<<1
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(bv)
	*(*uint16)(unsafe.Add(a, uint32(aZ+6))) = uint16(bv)
	hl = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ+hl))) = uint16(bv)
	*(*uint16)(unsafe.Add(a, uint32(aZ+2))) = uint16(bv)
	qE = qD + hl
	qF = qC - hl
	if qF != 0 {
		qC = qF
		qD = qE
		aZ = aZ + 8
		goto k9
	}
	aL = qE
o:
	if uint32(aL) < uint32(d) {
		qj = ak
		S = aL
		goto k1
	}
	goto kR
kV:
	qb = p9
	goto kW
kX:
	base.MemoryFill(m, di, int32(0), qc)
	goto kY
k0:
	hb = -1024 - bs
	goto bD
k3:
	RG = m.G0
	dn = RG - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = qk
	*(*int32)(unsafe.Add(a, uint32(dn))) = bt
	m.StepsLeft = b - 1
	RH = Fn10873(m, 8584077, dn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = RH
	base.Wasm_trap_unreachable()
	for {
	}
k4:
	hd = G & 3
	if hd == 0 {
		goto la
	}
	he = aK + S<<1
	ql = hd
lb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(he))) = uint16(ak)
	qm = ql - 1
	if qm != 0 {
		he = he + 2
		ql = qm
		goto lb
	}
	dk = S + hd
	qn = G & -4
lc:
	if uint32(G) < 4 {
		aL = dk
		goto o
	}
	qo = dk
	aX = aK + dk<<1
	qp = qn
ld:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(aX+6))) = uint16(ak)
	hf = 4
	*(*uint16)(unsafe.Add(a, uint32(aX+hf))) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(aX+2))) = uint16(ak)
	qq = qo + hf
	qr = qp - hf
	if qr != 0 {
		qo = qq
		aX = aX + 8
		qp = qr
		goto ld
	}
	aL = qq
	goto o
la:
	dk = S
	qn = G
	goto lc
k5:
	bu = -1025 - dj
	hg = G & 3
	if hg == 0 {
		goto le
	}
	hh = aK + S<<1
	qs = hg
lf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(hh))) = uint16(bu)
	qt = qs - 1
	if qt != 0 {
		hh = hh + 2
		qs = qt
		goto lf
	}
	qu = G & -4
	dl = S + hg
lg:
	if uint32(G) < 4 {
		aL = dl
		goto o
	}
	qv = qu
	qw = dl
	aY = aK + dl<<1
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(bu)
	*(*uint16)(unsafe.Add(a, uint32(aY+6))) = uint16(bu)
	hi = 4
	*(*uint16)(unsafe.Add(a, uint32(aY+hi))) = uint16(bu)
	*(*uint16)(unsafe.Add(a, uint32(aY+2))) = uint16(bu)
	qx = qw + hi
	qy = qv - hi
	if qy != 0 {
		qv = qy
		qw = qx
		aY = aY + 8
		goto lh
	}
	aL = qx
	goto o
le:
	qu = G
	dl = S
	goto lg
k6:
	qB = G
	dm = S
	goto k8
kS:
	m.StepsLeft = b - 1
	Fn1062(m, qG)
	a = m.M
	b = m.StepsLeft
	goto kT
hP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4
	qH = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | qH
	qI = 3
	m.StepsLeft = b - 1
	qJ = Fn11042(m, c, 65536, 2, qI, qI, 268435455, 4, qH)
	a = m.M
	b = m.StepsLeft
	if qJ != 0 {
		goto li
	}
lj:
	rh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if rh != 4 {
		goto lk
	}
ll:
	if qJ != 0 {
		goto a
	}
	g = 0
	goto b
lm:
	bj = qP
	bk = ho
	goto h
li:
	RI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = RI + RJ<<2
	qK = do + 262144
	qL = do + 4
	if uint32(qL) < uint32(qK) {
		goto ln
	}
	qM = qL
lo:
	qN = (qM+(do^-1))&-4 + 4
	if qN != 0 {
		goto lp
	}
lq:
	RK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = RK + 65536
	aM = *(*int32)(unsafe.Add(a, uint32(f+40)))
	qO = d
	hm = aM
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(hm))))
	if 64512 < uint32(bw) {
		hn = bw
		goto bE
	}
	if base.I32_extend16_s(bw) < 0 {
		goto ls
	}
	hn = bw + 31745
bE:
	qP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ho = hn & 65535
	if uint32(qP) <= uint32(ho) {
		goto lm
	}
	RL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qQ = 2
	qR = RL + ho<<(uint(qQ)%32)
	RM = *(*int32)(unsafe.Add(a, uint32(qR)))
	qS = 1
	*(*int32)(unsafe.Add(a, uint32(qR))) = RM + qS
	qT = qO - qS
	if qT != 0 {
		qO = qT
		hm = hm + qQ
		goto lr
	}
	qU = 65535
	T = 0
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = qU
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = dp + 1
	bx = al & 65535
	if uint32(qV) <= uint32(bx) {
		goto lv
	}
	H = *(*int32)(unsafe.Add(a, uint32(RN+bx<<2)))
	if H == 0 {
		dp = al
		goto lu
	}
	if 64513 <= uint32(bx) {
		goto lw
	}
	if uint32(bx) <= 31744 {
		goto lx
	}
	bz = dp - 31744
	hv = H & 3
	if hv == 0 {
		goto ly
	}
	hw = aM + T<<1
	ra = hv
lz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(hw))) = uint16(bz)
	rb = ra - 1
	if rb != 0 {
		hw = hw + 2
		ra = rb
		goto lz
	}
	rc = H & -4
	ds = T + hv
lA:
	if uint32(H) < 4 {
		aN = ds
		goto p
	}
	rd = rc
	re = ds
	a2 = aM + ds<<1
lB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(bz)
	*(*uint16)(unsafe.Add(a, uint32(a2+6))) = uint16(bz)
	hx = 4
	*(*uint16)(unsafe.Add(a, uint32(a2+hx))) = uint16(bz)
	*(*uint16)(unsafe.Add(a, uint32(a2+2))) = uint16(bz)
	rf = re + hx
	rg = rd - hx
	if rg != 0 {
		rd = rg
		re = rf
		a2 = a2 + 8
		goto lB
	}
	aN = rf
p:
	if uint32(aN) < uint32(d) {
		qU = al
		T = aN
		goto lt
	}
	goto lj
ln:
	qM = qK
	goto lo
lp:
	base.MemoryFill(m, do, int32(0), qN)
	goto lq
ls:
	hn = -1024 - bw
	goto bE
lv:
	RO = m.G0
	dt = RO - 16
	m.G0 = dt
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = qV
	*(*int32)(unsafe.Add(a, uint32(dt))) = bx
	m.StepsLeft = b - 1
	RP = Fn10873(m, 8584077, dt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = RP
	base.Wasm_trap_unreachable()
	for {
	}
lw:
	hp = H & 3
	if hp == 0 {
		goto lC
	}
	hq = aM + T<<1
	qW = hp
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(hq))) = uint16(al)
	qX = qW - 1
	if qX != 0 {
		hq = hq + 2
		qW = qX
		goto lD
	}
	dq = T + hp
	qY = H & -4
lE:
	if uint32(H) < 4 {
		aN = dq
		goto p
	}
	qZ = dq
	a0 = aM + dq<<1
	q0 = qY
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(a0+6))) = uint16(al)
	hr = 4
	*(*uint16)(unsafe.Add(a, uint32(a0+hr))) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(a0+2))) = uint16(al)
	q1 = qZ + hr
	q2 = q0 - hr
	if q2 != 0 {
		qZ = q1
		a0 = a0 + 8
		q0 = q2
		goto lF
	}
	aN = q1
	goto p
lC:
	dq = T
	qY = H
	goto lE
lx:
	by = -1025 - dp
	hs = H & 3
	if hs == 0 {
		goto lG
	}
	ht = aM + T<<1
	q3 = hs
lH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(ht))) = uint16(by)
	q4 = q3 - 1
	if q4 != 0 {
		ht = ht + 2
		q3 = q4
		goto lH
	}
	q5 = H & -4
	dr = T + hs
lI:
	if uint32(H) < 4 {
		aN = dr
		goto p
	}
	q6 = q5
	q7 = dr
	a1 = aM + dr<<1
lJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(by)
	*(*uint16)(unsafe.Add(a, uint32(a1+6))) = uint16(by)
	hu = 4
	*(*uint16)(unsafe.Add(a, uint32(a1+hu))) = uint16(by)
	*(*uint16)(unsafe.Add(a, uint32(a1+2))) = uint16(by)
	q8 = q7 + hu
	q9 = q6 - hu
	if q9 != 0 {
		q6 = q9
		q7 = q8
		a1 = a1 + 8
		goto lJ
	}
	aN = q8
	goto p
lG:
	q5 = H
	dr = T
	goto lI
ly:
	rc = H
	ds = T
	goto lA
lk:
	m.StepsLeft = b - 1
	Fn1062(m, rh)
	a = m.M
	b = m.StepsLeft
	goto ll
hQ:
	OK = *(*int64)(unsafe.Add(a, uint32(f+40)))
	ri = base.I32_wrap_i64(OK)
	if OK&-4294967296 != -523986010112 {
		goto lK
	}
	rj = 0
lL:
	hy = 1
	m.StepsLeft = b - 1
	Fn6382(m, rj, ri+d<<(uint(hy)%32), base.I32_clz(d)<<(uint(hy)%32)^62, hy)
	a = m.M
	b = m.StepsLeft
	goto a
lK:
	rj = ri
	goto lL
hR:
	rm = -1
	goto hS
hT:
	ro = 0
	RR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(RS+172)))
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+112))
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+968))
	if RV != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3511(m, RR+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto lM
	case 1:
		goto lN
	case 2:
		goto lO
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
lP:
	if hA == 0 {
		g = ro
		goto b
	}
	am = hA
	goto hU
bF:
	goto lP
I:
	hA = 0
	goto bF
J:
	if du != 0 {
		hA = du
		goto bF
	}
	if l0 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto I
lM:
	m.StepsLeft = b - 1
	RY = Fn1061(m, ac)
	a = m.M
	b = m.StepsLeft
	du = RY
	goto J
lO:
	m.StepsLeft = b - 1
	RX = Fn1064(m, ro, ac)
	a = m.M
	b = m.StepsLeft
	du = RX
	goto J
lN:
	m.StepsLeft = b - 1
	RW = Fn1063(m, ac, 1)
	a = m.M
	b = m.StepsLeft
	du = RW
	goto J
hV:
	dv = an
	rq = s
lQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rr = int32(*(*int16)(unsafe.Add(a, uint32(dv))))
	if rr < -1023 {
		goto lR
	}
	rs = 0
lS:
	rt = 2
	ru = c + (rr^rs)&255<<(uint(rt)%32)
	RZ = *(*int32)(unsafe.Add(a, uint32(ru)+4))
	*(*int32)(unsafe.Add(a, uint32(ru)+4)) = RZ + 1
	rv = int32(*(*int16)(unsafe.Add(a, uint32(dv+rt))))
	if rv < -1023 {
		goto lT
	}
	rw = 0
lU:
	rx = 2
	ry = c + (rv^rw)&255<<(uint(rx)%32)
	R0 = *(*int32)(unsafe.Add(a, uint32(ry)+4))
	*(*int32)(unsafe.Add(a, uint32(ry)+4)) = R0 + 1
	hB = rq + rx
	if d&131070 != hB {
		dv = dv + 4
		rq = hB
		goto lQ
	}
	if d&1 == 0 {
		goto hZ
	}
	rz = hB
	goto hW
lR:
	rs = -1
	goto lS
lT:
	rw = -1
	goto lU
hX:
	rB = -1
	goto hY
h1:
	dw = an
	rN = rM
lV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*int16)(unsafe.Add(a, uint32(dw))))
	if hD < -1023 {
		goto lW
	}
	rO = 0
lX:
	rP = 2
	rQ = c + (hD^rO)&255<<(uint(rP)%32)
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = 1
	*(*uint16)(unsafe.Add(a, uint32(am+rR<<(uint(rS)%32)))) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rR + rS
	hE = int32(*(*int16)(unsafe.Add(a, uint32(dw+rP))))
	if hE < -1023 {
		goto lY
	}
	rT = 0
lZ:
	rU = 2
	rV = c + (hE^rT)&255<<(uint(rU)%32)
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = 1
	*(*int32)(unsafe.Add(a, uint32(rV))) = rW + rX
	*(*uint16)(unsafe.Add(a, uint32(am+rW<<(uint(rX)%32)))) = uint16(hE)
	hF = rN + rU
	if d&131070 != hF {
		dw = dw + 4
		rN = hF
		goto lV
	}
	if d&1 == 0 {
		goto h5
	}
	rY = hF
	goto h2
lW:
	rO = -1
	goto lX
lY:
	rT = -1
	goto lZ
h3:
	rZ = -1
	goto h4
h6:
	base.MemoryCopy(m, an, am, ac)
	goto h7
h9:
	hI = bD ^ -1
	goto bb
ic:
	hL = a3 ^ -1
	goto bc
id:
	base.MemoryCopy(m, an, am, ac)
	goto ie
kl:
	m.StepsLeft = b - 1
	sn = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if sn == 0 {
		goto l0
	}
	a4 = sn
l1:
	so = *(*int32)(unsafe.Add(a, uint32(f+40)))
	sp = 0
	sq = base.B2i32(j == sp)
	if sq == sp {
		goto l2
	}
l3:
	sr = 1
	m.StepsLeft = b - 1
	Fn6382(m, a4, j+a4, base.I32_clz(d)<<(uint(sr)%32)^62, sr)
	a = m.M
	b = m.StepsLeft
	if sq == 0 {
		goto l4
	}
l5:
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto a
l0:
	hN = 0
	Sb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Sc = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc+172)))
	Se = *(*int32)(unsafe.Add(a, uint32(Sd)+112))
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)+968))
	if Sf != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn3511(m, Sb+832)
	a = m.M
	b = m.StepsLeft
	switch hN {
	case 0:
		goto l6
	case 1:
		goto l7
	case 2:
		goto l8
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
l9:
	if hO == 0 {
		g = hN
		goto b
	}
	a4 = hO
	goto l1
bG:
	goto l9
K:
	hO = 0
	goto bG
L:
	if dx != 0 {
		hO = dx
		goto bG
	}
	if l0 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto K
l6:
	m.StepsLeft = b - 1
	Si = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	dx = Si
	goto L
l8:
	m.StepsLeft = b - 1
	Sh = Fn1064(m, hN, j)
	a = m.M
	b = m.StepsLeft
	dx = Sh
	goto L
l7:
	m.StepsLeft = b - 1
	Sg = Fn1063(m, j, 1)
	a = m.M
	b = m.StepsLeft
	dx = Sg
	goto L
l2:
	base.MemoryCopy(m, a4, so, j)
	goto l3
l4:
	base.MemoryCopy(m, so, a4, j)
	goto l5
km:
	sv = -1
	goto kn
ko:
	sx = 0
	Sk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Sl = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl+172)))
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)+112))
	So = *(*int32)(unsafe.Add(a, uint32(Sn)+968))
	if So != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn3511(m, Sk+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto ma
	case 1:
		goto mb
	case 2:
		goto mc
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
md:
	if hP == 0 {
		g = sx
		goto b
	}
	ad = hP
	goto kp
bH:
	goto md
M:
	hP = 0
	goto bH
N:
	if dy != 0 {
		hP = dy
		goto bH
	}
	if l0 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto M
ma:
	m.StepsLeft = b - 1
	Sr = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	dy = Sr
	goto N
mc:
	m.StepsLeft = b - 1
	Sq = Fn1064(m, sx, j)
	a = m.M
	b = m.StepsLeft
	dy = Sq
	goto N
mb:
	m.StepsLeft = b - 1
	Sp = Fn1063(m, j, 1)
	a = m.M
	b = m.StepsLeft
	dy = Sp
	goto N
me:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	g = hQ
	goto b
kq:
	hQ = 0
	Ss = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	St = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(St+172)))
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)+112))
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+968))
	if Sw != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn3511(m, Ss+832)
	a = m.M
	b = m.StepsLeft
	switch hQ {
	case 0:
		goto mf
	case 1:
		goto mg
	case 2:
		goto mh
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
mi:
	if hR == 0 {
		goto me
	}
	J = hR
	goto kr
bI:
	goto mi
O:
	hR = 0
	goto bI
P:
	if dz != 0 {
		hR = dz
		goto bI
	}
	if l0 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto O
mf:
	m.StepsLeft = b - 1
	Sz = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	dz = Sz
	goto P
mh:
	m.StepsLeft = b - 1
	Sy = Fn1064(m, hQ, j)
	a = m.M
	b = m.StepsLeft
	dz = Sy
	goto P
mg:
	m.StepsLeft = b - 1
	Sx = Fn1063(m, j, 1)
	a = m.M
	b = m.StepsLeft
	dz = Sx
	goto P
ks:
	base.MemoryCopy(m, J, sy, j)
	goto kt
ku:
	dB = J
	sC = s
mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sD = int32(*(*int16)(unsafe.Add(a, uint32(dB))))
	if sD < -1023 {
		goto mk
	}
	sE = 0
ml:
	sF = 2
	sG = c + (sD^sE)&255<<(uint(sF)%32)
	SA = *(*int32)(unsafe.Add(a, uint32(sG)+4))
	*(*int32)(unsafe.Add(a, uint32(sG)+4)) = SA + 1
	sH = int32(*(*int16)(unsafe.Add(a, uint32(dB+sF))))
	if sH < -1023 {
		goto mm
	}
	sI = 0
mn:
	sJ = 2
	sK = c + (sH^sI)&255<<(uint(sJ)%32)
	SB = *(*int32)(unsafe.Add(a, uint32(sK)+4))
	*(*int32)(unsafe.Add(a, uint32(sK)+4)) = SB + 1
	hS = sC + sJ
	if d&131070 != hS {
		dB = dB + 4
		sC = hS
		goto mj
	}
	if d&1 == 0 {
		goto ky
	}
	sL = hS
	goto kv
mk:
	sE = -1
	goto ml
mm:
	sI = -1
	goto mn
kw:
	sN = -1
	goto kx
kA:
	dC = J
	sZ = sY
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*int16)(unsafe.Add(a, uint32(dC))))
	if hU < -1023 {
		goto mp
	}
	s0 = 0
mq:
	s1 = 2
	s2 = c + (hU^s0)&255<<(uint(s1)%32)
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = 1
	*(*uint16)(unsafe.Add(a, uint32(ad+s3<<(uint(s4)%32)))) = uint16(hU)
	*(*int32)(unsafe.Add(a, uint32(s2))) = s3 + s4
	hV = int32(*(*int16)(unsafe.Add(a, uint32(dC+s1))))
	if hV < -1023 {
		goto mr
	}
	s5 = 0
ms:
	s6 = 2
	s7 = c + (hV^s5)&255<<(uint(s6)%32)
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = 1
	*(*int32)(unsafe.Add(a, uint32(s7))) = s8 + s9
	*(*uint16)(unsafe.Add(a, uint32(ad+s8<<(uint(s9)%32)))) = uint16(hV)
	hW = sZ + s6
	if d&131070 != hW {
		dC = dC + 4
		sZ = hW
		goto mo
	}
	if d&1 == 0 {
		goto kE
	}
	ta = hW
	goto kB
mp:
	s0 = -1
	goto mq
mr:
	s5 = -1
	goto ms
kC:
	tb = -1
	goto kD
kF:
	base.MemoryCopy(m, J, ad, j)
	goto kG
kI:
	hZ = bI ^ -1
	goto bB
kL:
	h2 = a5 ^ -1
	goto bC
kM:
	base.MemoryCopy(m, J, ad, j)
	goto kN
kO:
	base.MemoryCopy(m, sy, J, j)
	goto kP
hJ:
	tx = 0
	if 536870911 < uint32(d) {
		tP = tx
		goto a8
	}
	aO = d << 3
	m.StepsLeft = b - 1
	ty = Fn1061(m, aO)
	a = m.M
	b = m.StepsLeft
	if ty == 0 {
		goto mt
	}
	ao = ty
mu:
	tA = *(*int32)(unsafe.Add(a, uint32(f+40)))
	tB = 0
	tC = base.B2i32(aO == tB)
	if tC == tB {
		goto mv
	}
mw:
	h5 = ao + d<<3
	if ao != h5 {
		goto mx
	}
my:
	if tC == 0 {
		goto mz
	}
mA:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto a
mt:
	SM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	tz = 0
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN+172)))
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+112))
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)+968))
	if SQ != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn3511(m, SM+832)
	a = m.M
	b = m.StepsLeft
	switch tz {
	case 0:
		goto mB
	case 1:
		goto mC
	case 2:
		goto mD
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
mE:
	if h4 == 0 {
		g = tx
		goto b
	}
	ao = h4
	goto mu
bJ:
	goto mE
Q:
	h4 = 0
	goto bJ
R:
	if dD != 0 {
		h4 = dD
		goto bJ
	}
	if l0 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto Q
mB:
	m.StepsLeft = b - 1
	ST = Fn1061(m, aO)
	a = m.M
	b = m.StepsLeft
	dD = ST
	goto R
mD:
	m.StepsLeft = b - 1
	SS = Fn1064(m, tz, aO)
	a = m.M
	b = m.StepsLeft
	dD = SS
	goto R
mC:
	m.StepsLeft = b - 1
	SR = Fn1063(m, aO, 1)
	a = m.M
	b = m.StepsLeft
	dD = SR
	goto R
mv:
	base.MemoryCopy(m, ao, tA, aO)
	goto mw
mx:
	tD = 1
	m.StepsLeft = b - 1
	Fn603(m, ao, h5, base.I32_clz((h5-ao)>>3)<<(uint(tD)%32)^62, tD)
	a = m.M
	b = m.StepsLeft
	goto my
mz:
	base.MemoryCopy(m, tA, ao, aO)
	goto mA
hK:
	dE = tE
	goto hL
hM:
	tF = 1
	m.StepsLeft = b - 1
	Fn603(m, dE, h6, base.I32_clz((h6-dE)>>3)<<(uint(tF)%32)^62, tF)
	a = m.M
	b = m.StepsLeft
	goto hN
hE:
	tG = 0
	if 536870911 < uint32(d) {
		tP = tG
		goto a8
	}
	aP = d << 3
	m.StepsLeft = b - 1
	tH = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	if tH == 0 {
		goto mF
	}
	ap = tH
mG:
	tJ = *(*int32)(unsafe.Add(a, uint32(f+40)))
	tK = 0
	tL = base.B2i32(aP == tK)
	if tL == tK {
		goto mH
	}
mI:
	h8 = ap + d<<3
	if ap != h8 {
		goto mJ
	}
mK:
	if tL == 0 {
		goto mL
	}
mM:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto a
mF:
	SU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	tI = 0
	SV = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(SV+172)))
	SX = *(*int32)(unsafe.Add(a, uint32(SW)+112))
	SY = *(*int32)(unsafe.Add(a, uint32(SX)+968))
	if SY != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn3511(m, SU+832)
	a = m.M
	b = m.StepsLeft
	switch tI {
	case 0:
		goto mN
	case 1:
		goto mO
	case 2:
		goto mP
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
mQ:
	if h7 == 0 {
		g = tG
		goto b
	}
	ap = h7
	goto mG
bK:
	goto mQ
S:
	h7 = 0
	goto bK
T:
	if dF != 0 {
		h7 = dF
		goto bK
	}
	if l0 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto S
mN:
	m.StepsLeft = b - 1
	S1 = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	dF = S1
	goto T
mP:
	m.StepsLeft = b - 1
	S0 = Fn1064(m, tI, aP)
	a = m.M
	b = m.StepsLeft
	dF = S0
	goto T
mO:
	m.StepsLeft = b - 1
	SZ = Fn1063(m, aP, 1)
	a = m.M
	b = m.StepsLeft
	dF = SZ
	goto T
mH:
	base.MemoryCopy(m, ap, tJ, aP)
	goto mI
mJ:
	tM = 1
	m.StepsLeft = b - 1
	Fn600(m, ap, h8, base.I32_clz((h8-ap)>>3)<<(uint(tM)%32)^62, tM)
	a = m.M
	b = m.StepsLeft
	goto mK
mL:
	base.MemoryCopy(m, tJ, ap, aP)
	goto mM
hF:
	dG = tN
	goto hG
hH:
	tO = 1
	m.StepsLeft = b - 1
	Fn600(m, dG, h9, base.I32_clz((h9-dG)>>3)<<(uint(tO)%32)^62, tO)
	a = m.M
	b = m.StepsLeft
	goto hI
hw:
	if uint32(d) <= 64 {
		goto mR
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1082331758592
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | 1
	tY = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 268435199 < uint32(tZ) {
		goto bL
	}
	t0 = 2
	t1 = tZ << (uint(t0) % 32)
	t2 = (0 - base.I32_clz(t1+1023)) & 31
	if uint32(t2) < uint32(t0) {
		goto bL
	}
	ib = int32(1) << (uint(t2) % 32)
	t3 = int32(uint32(ib) >> 2)
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dI != c+16 {
		goto mS
	}
	t4 = ib & -4
	m.StepsLeft = b - 1
	t5 = Fn1061(m, t4)
	a = m.M
	b = m.StepsLeft
	if t5 != 0 {
		ie = t1
		t8 = dI
		ig = t5
		goto bM
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic&1 != 0 {
		goto mT
	}
	Tc = 1
	*(*uint8)(unsafe.Add(a, uint32(ic)+73)) = uint8(Tc)
	aQ = 0
q:
	if aQ != 0 {
		goto mU
	}
mV:
	us = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tY != us {
		goto mW
	}
mX:
	if aQ != 0 {
		goto a
	}
	g = 0
	goto b
mR:
	tR = 0
	m.StepsLeft = b - 1
	tS = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if tS == tR {
		goto mY
	}
	a6 = tS
mZ:
	tU = *(*int32)(unsafe.Add(a, uint32(f+40)))
	tV = 0
	tW = base.B2i32(d == tV)
	if tW == tV {
		goto m0
	}
m1:
	tX = 1
	m.StepsLeft = b - 1
	Fn6383(m, a6, a6+d, base.I32_clz(d)<<(uint(tX)%32)^62, tX)
	a = m.M
	b = m.StepsLeft
	if tW == 0 {
		goto m2
	}
m3:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto a
mY:
	S4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	tT = 0
	S5 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(S5+172)))
	S7 = *(*int32)(unsafe.Add(a, uint32(S6)+112))
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+968))
	if S8 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn3511(m, S4+832)
	a = m.M
	b = m.StepsLeft
	switch tT {
	case 0:
		goto m4
	case 1:
		goto m5
	case 2:
		goto m6
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
m7:
	if ia == 0 {
		g = tR
		goto b
	}
	a6 = ia
	goto mZ
bN:
	goto m7
U:
	ia = 0
	goto bN
V:
	if dH != 0 {
		ia = dH
		goto bN
	}
	if l0 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto U
m4:
	m.StepsLeft = b - 1
	Tb = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	dH = Tb
	goto V
m6:
	m.StepsLeft = b - 1
	Ta = Fn1064(m, tT, d)
	a = m.M
	b = m.StepsLeft
	dH = Ta
	goto V
m5:
	m.StepsLeft = b - 1
	S9 = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	dH = S9
	goto V
m0:
	base.MemoryCopy(m, a6, tU, d)
	goto m1
m2:
	base.MemoryCopy(m, tU, a6, d)
	goto m3
bO:
	aQ = ue
	goto q
bP:
	ue = 1
	goto bO
mS:
	t9 = ib & -4
	m.StepsLeft = b - 1
	ua = Fn1064(m, dI, t9)
	a = m.M
	b = m.StepsLeft
	if ua != 0 {
		ud = ua
		goto bQ
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)))
	if ih&1 == 0 {
		goto m8
	}
	ub = ih & -2
	Ti = *(*int32)(unsafe.Add(a, uint32(ub)+112))
	m.StepsLeft = b - 1
	uc = Fn5610(m, Ti, 2, t9, dI, ub)
	a = m.M
	b = m.StepsLeft
	if uc != 0 {
		ud = uc
		goto bQ
	}
	aQ = 0
	goto q
bM:
	if ie != 0 {
		goto m9
	}
na:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ig
	goto bP
mT:
	dJ = 0
	t6 = ic & -2
	Te = *(*int32)(unsafe.Add(a, uint32(t6)+112))
	m.StepsLeft = b - 1
	t7 = Fn5610(m, Te, dJ, t4, dJ, t6)
	a = m.M
	b = m.StepsLeft
	if t7 == dJ {
		ue = dJ
		goto bO
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Tg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = Tf << 2
	t8 = Tg
	ig = t7
	goto bM
bL:
	id = *(*int32)(unsafe.Add(a, uint32(c)))
	if id&1 == 0 {
		Td = 1
		*(*uint8)(unsafe.Add(a, uint32(id)+74)) = uint8(Td)
		aQ = 0
		goto q
	}
	m.StepsLeft = b - 1
	Fn6732(m, id&-2)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	goto q
m9:
	base.MemoryCopy(m, ig, t8, ie)
	goto na
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ud
	goto bP
m8:
	Th = 1
	*(*uint8)(unsafe.Add(a, uint32(ih)+73)) = uint8(Th)
	aQ = 0
	goto q
mU:
	Tj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dK = Tj + Tk<<2
	uf = dK + 1024
	ug = dK + 4
	if uint32(ug) < uint32(uf) {
		goto nb
	}
	uh = ug
nc:
	ui = (uh+(dK^-1))&-4 + 4
	if ui != 0 {
		goto nd
	}
ne:
	Tl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Tl + 256
	uj = *(*int32)(unsafe.Add(a, uint32(f+40)))
	ii = s
nf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii+uj))))
	if uint32(uk) <= uint32(ij) {
		bl = uk
		bm = ij
		goto g
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ul = Tm + ij<<2
	Tn = *(*int32)(unsafe.Add(a, uint32(ul)))
	um = 1
	*(*int32)(unsafe.Add(a, uint32(ul))) = Tn + um
	un = ii + um
	if d != un {
		ii = un
		goto nf
	}
	uo = 255
	ik = B
ng:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	To = *(*int32)(unsafe.Add(a, uint32(c)+4))
	up = *(*int32)(unsafe.Add(a, uint32(c)+8))
	uq = uo
nh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = uq + 1
	il = dL & 255
	if uint32(up) <= uint32(il) {
		fQ = up
		fR = il
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(To+il<<2)))
	if dM == 0 {
		uq = dL
		goto nh
	}
	if dM != 0 {
		goto ni
	}
nj:
	ur = dM + ik
	if uint32(ur) < uint32(d) {
		uo = dL
		ik = ur
		goto ng
	}
	goto mV
nb:
	uh = uf
	goto nc
nd:
	base.MemoryFill(m, dK, int32(0), ui)
	goto ne
ni:
	base.MemoryFill(m, ik+uj, dL, dM)
	goto nj
mW:
	m.StepsLeft = b - 1
	Fn1062(m, us)
	a = m.M
	b = m.StepsLeft
	goto mX
hx:
	OP = *(*int64)(unsafe.Add(a, uint32(f+40)))
	ut = base.I32_wrap_i64(OP)
	if OP&-4294967296 != -523986010112 {
		goto nk
	}
	uu = 0
nl:
	uv = 1
	m.StepsLeft = b - 1
	Fn6383(m, uu, ut+d, base.I32_clz(d)<<(uint(uv)%32)^62, uv)
	a = m.M
	b = m.StepsLeft
	goto a
nk:
	uu = ut
	goto nl
nm:
	fQ = uX
	fR = iv
	goto w
bR:
	aR = uM
	goto j
bS:
	uM = 1
	goto bR
hy:
	uH = im & -4
	m.StepsLeft = b - 1
	uI = Fn1064(m, dN, uH)
	a = m.M
	b = m.StepsLeft
	if uI != 0 {
		uL = uI
		goto bT
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	if ir&1 == 0 {
		goto nn
	}
	uJ = ir & -2
	Tv = *(*int32)(unsafe.Add(a, uint32(uJ)+112))
	m.StepsLeft = b - 1
	uK = Fn5610(m, Tv, 2, uH, dN, uJ)
	a = m.M
	b = m.StepsLeft
	if uK != 0 {
		uL = uK
		goto bT
	}
	aR = 0
	goto j
a7:
	if ip != 0 {
		goto no
	}
np:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = uB
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iq
	goto bS
hz:
	dO = 0
	uE = in & -2
	Tr = *(*int32)(unsafe.Add(a, uint32(uE)+112))
	m.StepsLeft = b - 1
	uF = Fn5610(m, Tr, dO, uC, dO, uE)
	a = m.M
	b = m.StepsLeft
	if uF == dO {
		uM = dO
		goto bR
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Tt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = Ts << 2
	uG = Tt
	iq = uF
	goto a7
a6:
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	if io&1 == 0 {
		Tq = 1
		*(*uint8)(unsafe.Add(a, uint32(io)+74)) = uint8(Tq)
		aR = 0
		goto j
	}
	m.StepsLeft = b - 1
	Fn6732(m, io&-2)
	a = m.M
	b = m.StepsLeft
	aR = 0
	goto j
no:
	base.MemoryCopy(m, iq, uG, ip)
	goto np
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = uB
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = uL
	goto bS
nn:
	Tu = 1
	*(*uint8)(unsafe.Add(a, uint32(ir)+73)) = uint8(Tu)
	aR = 0
	goto j
hA:
	Tw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = Tw + Tx<<2
	uN = dP + 1024
	uO = dP + 4
	if uint32(uO) < uint32(uN) {
		goto nq
	}
	uP = uO
nr:
	uQ = (uP+(dP^-1))&-4 + 4
	if uQ != 0 {
		goto ns
	}
nt:
	Ty = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Ty + 256
	uR = *(*int32)(unsafe.Add(a, uint32(f+40)))
	is = s
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(is+uR))))
	if uint32(uS) <= uint32(it) {
		bl = uS
		bm = it
		goto g
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uT = Tz + it<<2
	TA = *(*int32)(unsafe.Add(a, uint32(uT)))
	uU = 1
	*(*int32)(unsafe.Add(a, uint32(uT))) = TA + uU
	uV = is + uU
	if d != uV {
		is = uV
		goto nu
	}
	uW = 255
	iu = B
nv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	uY = uW
nw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = uY + 1
	iv = dQ & 255
	if uint32(uX) <= uint32(iv) {
		goto nm
	}
	dR = *(*int32)(unsafe.Add(a, uint32(TB+iv<<2)))
	if dR == 0 {
		uY = dQ
		goto nw
	}
	if dR != 0 {
		goto nx
	}
ny:
	uZ = dR + iu
	if uint32(uZ) < uint32(d) {
		uW = dQ
		iu = uZ
		goto nv
	}
	goto hB
nq:
	uP = uN
	goto nr
ns:
	base.MemoryFill(m, dP, int32(0), uQ)
	goto nt
nx:
	base.MemoryFill(m, iu+uR, dQ, dR)
	goto ny
hC:
	m.StepsLeft = b - 1
	Fn1062(m, u0)
	a = m.M
	b = m.StepsLeft
	goto hD
nz:
	TK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	vb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = TK + vb
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	TL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = TL - vb
	g = u1
	goto b
ht:
	u1 = 0
	if 536870911 < uint32(d) {
		goto nz
	}
	aq = d << 3
	m.StepsLeft = b - 1
	u2 = Fn1061(m, aq)
	a = m.M
	b = m.StepsLeft
	if u2 == 0 {
		goto nA
	}
	a7 = u2
nB:
	u4 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	u5 = 0
	u6 = base.B2i32(aq == u5)
	if u6 == u5 {
		goto nC
	}
nD:
	u7 = 1
	m.StepsLeft = b - 1
	Fn6384(m, a7, aq+a7, base.I32_clz(d)<<(uint(u7)%32)^62, u7)
	a = m.M
	b = m.StepsLeft
	if u6 == 0 {
		goto nE
	}
nF:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto a
nA:
	TC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	u3 = 0
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD+172)))
	TF = *(*int32)(unsafe.Add(a, uint32(TE)+112))
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+968))
	if TG != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn3511(m, TC+832)
	a = m.M
	b = m.StepsLeft
	switch u3 {
	case 0:
		goto nG
	case 1:
		goto nH
	case 2:
		goto nI
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
nJ:
	if iw == 0 {
		g = u1
		goto b
	}
	a7 = iw
	goto nB
bU:
	goto nJ
W:
	iw = 0
	goto bU
X:
	if dS != 0 {
		iw = dS
		goto bU
	}
	if l0 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto W
nG:
	m.StepsLeft = b - 1
	TJ = Fn1061(m, aq)
	a = m.M
	b = m.StepsLeft
	dS = TJ
	goto X
nI:
	m.StepsLeft = b - 1
	TI = Fn1064(m, u3, aq)
	a = m.M
	b = m.StepsLeft
	dS = TI
	goto X
nH:
	m.StepsLeft = b - 1
	TH = Fn1063(m, aq, 1)
	a = m.M
	b = m.StepsLeft
	dS = TH
	goto X
nC:
	base.MemoryCopy(m, a7, u4, aq)
	goto nD
nE:
	base.MemoryCopy(m, u4, a7, aq)
	goto nF
hu:
	u9 = u8
	goto hv
gD:
	if uint32(vc) <= 4278190336 {
		goto nK
	}
	w = d << 2
	vi = 1
	vj = 0
	if w == vj {
		bK = vj
		goto bV
	}
	OR = base.I64_extend_i32_u(w) * base.I64_extend_i32_u(vi)
	vk = base.I32_wrap_i64(OR)
	if uint32(w|vi) < 65536 {
		bK = vk
		goto bV
	}
	if base.I32_wrap_i64(int64(uint64(OR)>>32)) != 0 {
		goto nL
	}
	vl = vk
nM:
	bK = vl
bV:
	m.StepsLeft = b - 1
	bL = Fn1061(m, bK)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto bW
	}
	TU = int32(*(*uint8)(unsafe.Add(a, uint32(bL-4))))
	vm = 0
	if base.B2i32(TU&3 == vm)|base.B2i32(bK == vm) != 0 {
		goto bW
	}
	base.MemoryFill(m, bL, int32(0), bK)
bW:
	if bL == 0 {
		goto nN
	}
	x = bL
nO:
	vo = *(*int32)(unsafe.Add(a, uint32(f+40)))
	m.StepsLeft = b - 1
	vp = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if vp == 0 {
		goto nP
	}
	k = vp
nQ:
	vq = 0
	a9 = base.B2i32(w == vq)
	if a9 == vq {
		goto nR
	}
nS:
	iC = 0
	base.MemoryFill(m, c, iC, int32(1028))
	ba = d - 1
	if ba != 0 {
		goto nT
	}
	vz = iC
nU:
	vA = *(*int32)(unsafe.Add(a, uint32(k+vz<<2)))
	if vA < -8388607 {
		goto nV
	}
	vB = 0
nW:
	vC = c + (vA^vB)&255<<2
	Ue = *(*int32)(unsafe.Add(a, uint32(vC)+4))
	*(*int32)(unsafe.Add(a, uint32(vC)+4)) = Ue + 1
nX:
	iE = 4
	vD = 0
nY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = iE + c
	Uf = *(*int32)(unsafe.Add(a, uint32(bM)))
	vE = Uf + vD
	*(*int32)(unsafe.Add(a, uint32(bM))) = vE
	vF = bM + 4
	Ug = *(*int32)(unsafe.Add(a, uint32(vF)))
	vG = Ug + vE
	*(*int32)(unsafe.Add(a, uint32(vF))) = vG
	vH = bM + 8
	Uh = *(*int32)(unsafe.Add(a, uint32(vH)))
	vI = Uh + vG
	*(*int32)(unsafe.Add(a, uint32(vH))) = vI
	vJ = bM + 12
	Ui = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = Ui + vI
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vK
	vL = iE + 16
	if vL != 1028 {
		iE = vL
		vD = vK
		goto nY
	}
	vM = 0
	if ba != 0 {
		goto nZ
	}
	vV = vM
n0:
	iJ = *(*int32)(unsafe.Add(a, uint32(k+vV<<2)))
	if iJ < -8388607 {
		goto n1
	}
	vW = 0
n2:
	vX = 2
	vY = c + (iJ^vW)&255<<(uint(vX)%32)
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = vZ + 1
	*(*int32)(unsafe.Add(a, uint32(x+vZ<<(uint(vX)%32)))) = iJ
n3:
	if a9 == 0 {
		goto n4
	}
n5:
	iK = 0
	base.MemoryFill(m, c, iK, int32(1028))
	if ba != 0 {
		goto n6
	}
	v7 = iK
n7:
	v8 = *(*int32)(unsafe.Add(a, uint32(k+v7<<2)))
	if v8 < -8388607 {
		goto n8
	}
	v9 = 0
n9:
	wa = c + int32(uint32(v8^v9)>>6)&1020
	Ul = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	*(*int32)(unsafe.Add(a, uint32(wa)+4)) = Ul + 1
oa:
	iM = 4
	wb = 0
ob:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = iM + c
	Um = *(*int32)(unsafe.Add(a, uint32(bN)))
	wc = Um + wb
	*(*int32)(unsafe.Add(a, uint32(bN))) = wc
	wd = bN + 4
	Un = *(*int32)(unsafe.Add(a, uint32(wd)))
	we = Un + wc
	*(*int32)(unsafe.Add(a, uint32(wd))) = we
	wf = bN + 8
	Uo = *(*int32)(unsafe.Add(a, uint32(wf)))
	wg = Uo + we
	*(*int32)(unsafe.Add(a, uint32(wf))) = wg
	wh = bN + 12
	Up = *(*int32)(unsafe.Add(a, uint32(wh)))
	wi = Up + wg
	*(*int32)(unsafe.Add(a, uint32(wh))) = wi
	wj = iM + 16
	if wj != 1028 {
		iM = wj
		wb = wi
		goto ob
	}
	wk = 0
	if ba != 0 {
		goto oc
	}
	wt = wk
od:
	iQ = *(*int32)(unsafe.Add(a, uint32(k+wt<<2)))
	if iQ < -8388607 {
		goto oe
	}
	wu = 0
of:
	wv = c + int32(uint32(iQ^wu)>>6)&1020
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = ww + 1
	*(*int32)(unsafe.Add(a, uint32(x+ww<<2))) = iQ
og:
	if a9 == 0 {
		goto oh
	}
oi:
	iR = 0
	base.MemoryFill(m, c, iR, int32(1028))
	if ba != 0 {
		goto oj
	}
	wE = iR
ok:
	wF = *(*int32)(unsafe.Add(a, uint32(k+wE<<2)))
	if wF < -8388607 {
		goto ol
	}
	wG = 0
om:
	wH = c + int32(uint32(wF^wG)>>14)&1020
	Us = *(*int32)(unsafe.Add(a, uint32(wH)+4))
	*(*int32)(unsafe.Add(a, uint32(wH)+4)) = Us + 1
on:
	iT = 4
	wI = 0
oo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = iT + c
	Ut = *(*int32)(unsafe.Add(a, uint32(bO)))
	wJ = Ut + wI
	*(*int32)(unsafe.Add(a, uint32(bO))) = wJ
	wK = bO + 4
	Uu = *(*int32)(unsafe.Add(a, uint32(wK)))
	wL = Uu + wJ
	*(*int32)(unsafe.Add(a, uint32(wK))) = wL
	wM = bO + 8
	Uv = *(*int32)(unsafe.Add(a, uint32(wM)))
	wN = Uv + wL
	*(*int32)(unsafe.Add(a, uint32(wM))) = wN
	wO = bO + 12
	Uw = *(*int32)(unsafe.Add(a, uint32(wO)))
	wP = Uw + wN
	*(*int32)(unsafe.Add(a, uint32(wO))) = wP
	wQ = iT + 16
	if wQ != 1028 {
		iT = wQ
		wI = wP
		goto oo
	}
	wR = 0
	if ba != 0 {
		goto op
	}
	w0 = wR
oq:
	iX = *(*int32)(unsafe.Add(a, uint32(k+w0<<2)))
	if iX < -8388607 {
		goto or
	}
	w1 = 0
os:
	w2 = c + int32(uint32(iX^w1)>>14)&1020
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w3 + 1
	*(*int32)(unsafe.Add(a, uint32(x+w3<<2))) = iX
ot:
	if a9 == 0 {
		goto ou
	}
ov:
	base.MemoryFill(m, c, int32(0), int32(1028))
	iY = k
	w4 = d
ow:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 4286578688 < uint32(bP) {
		iZ = bP
		goto bX
	}
	if bP < 0 {
		goto ox
	}
	iZ = bP | -2147483648
bX:
	w5 = c + int32(uint32(iZ)>>22)&1020
	Ux = *(*int32)(unsafe.Add(a, uint32(w5)+4))
	w6 = 1
	*(*int32)(unsafe.Add(a, uint32(w5)+4)) = Ux + w6
	w7 = w4 - w6
	if w7 != 0 {
		iY = iY + 4
		w4 = w7
		goto ow
	}
	w8 = 0
	i0 = w8
	w9 = w8
oy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = i0 + (c | 4)
	Uy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	xa = Uy + w9
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xa
	xb = bQ + 4
	Uz = *(*int32)(unsafe.Add(a, uint32(xb)))
	xc = Uz + xa
	*(*int32)(unsafe.Add(a, uint32(xb))) = xc
	xd = bQ + 8
	UA = *(*int32)(unsafe.Add(a, uint32(xd)))
	xe = UA + xc
	*(*int32)(unsafe.Add(a, uint32(xd))) = xe
	xf = bQ + 12
	UB = *(*int32)(unsafe.Add(a, uint32(xf)))
	xg = UB + xe
	*(*int32)(unsafe.Add(a, uint32(xf))) = xg
	xh = i0 + 16
	if xh != 1024 {
		i0 = xh
		w9 = xg
		goto oy
	}
	i1 = k
	xi = d
oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 4286578688 < uint32(bb) {
		i2 = bb
		goto bY
	}
	if bb < 0 {
		goto oA
	}
	i2 = bb | -2147483648
bY:
	xj = c + int32(uint32(i2)>>22)&1020
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = 1
	*(*int32)(unsafe.Add(a, uint32(xj))) = xk + xl
	*(*int32)(unsafe.Add(a, uint32(x+xk<<2))) = bb
	xm = xi - xl
	if xm != 0 {
		i1 = i1 + 4
		xi = xm
		goto oz
	}
	if a9 == 0 {
		goto oB
	}
oC:
	if a9 == 0 {
		goto oD
	}
oE:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto a
nK:
	if 1073741823 < uint32(d) {
		goto D
	}
	ar = d << 2
	m.StepsLeft = b - 1
	vd = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	if vd == 0 {
		goto oF
	}
	a8 = vd
oG:
	ve = *(*int32)(unsafe.Add(a, uint32(f+40)))
	vf = 0
	vg = base.B2i32(ar == vf)
	if vg == vf {
		goto oH
	}
oI:
	vh = 1
	m.StepsLeft = b - 1
	Fn6385(m, a8, ar+a8, base.I32_clz(d)<<(uint(vh)%32)^62, vh)
	a = m.M
	b = m.StepsLeft
	if vg == 0 {
		goto oJ
	}
oK:
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto a
oF:
	ix = 0
	TM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	TN = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(TN+172)))
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+112))
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)+968))
	if TQ != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn3511(m, TM+832)
	a = m.M
	b = m.StepsLeft
	switch ix {
	case 0:
		goto oL
	case 1:
		goto oM
	case 2:
		goto oN
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
oO:
	if iy == 0 {
		g = ix
		goto b
	}
	a8 = iy
	goto oG
bZ:
	goto oO
Y:
	iy = 0
	goto bZ
Z:
	if dT != 0 {
		iy = dT
		goto bZ
	}
	if l0 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto Y
oL:
	m.StepsLeft = b - 1
	TT = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	dT = TT
	goto Z
oN:
	m.StepsLeft = b - 1
	TS = Fn1064(m, ix, ar)
	a = m.M
	b = m.StepsLeft
	dT = TS
	goto Z
oM:
	m.StepsLeft = b - 1
	TR = Fn1063(m, ar, 1)
	a = m.M
	b = m.StepsLeft
	dT = TR
	goto Z
oH:
	base.MemoryCopy(m, a8, ve, ar)
	goto oI
oJ:
	base.MemoryCopy(m, ve, a8, ar)
	goto oK
nL:
	vl = -1
	goto nM
nN:
	vn = 0
	TV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	TW = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(TW+172)))
	TY = *(*int32)(unsafe.Add(a, uint32(TX)+112))
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)+968))
	if TZ != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn3511(m, TV+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto oP
	case 1:
		goto oQ
	case 2:
		goto oR
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
oS:
	if iz == 0 {
		g = vn
		goto b
	}
	x = iz
	goto nO
b0:
	goto oS
aa:
	iz = 0
	goto b0
ab:
	if dU != 0 {
		iz = dU
		goto b0
	}
	if l0 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aa
oP:
	m.StepsLeft = b - 1
	T3 = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	dU = T3
	goto ab
oR:
	m.StepsLeft = b - 1
	T2 = Fn1064(m, vn, w)
	a = m.M
	b = m.StepsLeft
	dU = T2
	goto ab
oQ:
	m.StepsLeft = b - 1
	T1 = Fn1063(m, w, 1)
	a = m.M
	b = m.StepsLeft
	dU = T1
	goto ab
oT:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	g = iA
	goto b
nP:
	iA = 0
	T4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T5 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(T5+172)))
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+112))
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+968))
	if T8 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn3511(m, T4+832)
	a = m.M
	b = m.StepsLeft
	switch iA {
	case 0:
		goto oU
	case 1:
		goto oV
	case 2:
		goto oW
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
oX:
	if iB == 0 {
		goto oT
	}
	k = iB
	goto nQ
b1:
	goto oX
ac:
	iB = 0
	goto b1
ad:
	if dV != 0 {
		iB = dV
		goto b1
	}
	if l0 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ac
oU:
	m.StepsLeft = b - 1
	Ub = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	dV = Ub
	goto ad
oW:
	m.StepsLeft = b - 1
	Ua = Fn1064(m, iA, w)
	a = m.M
	b = m.StepsLeft
	dV = Ua
	goto ad
oV:
	m.StepsLeft = b - 1
	T9 = Fn1063(m, w, 1)
	a = m.M
	b = m.StepsLeft
	dV = T9
	goto ad
nR:
	base.MemoryCopy(m, k, vo, w)
	goto nS
nT:
	dW = k
	vr = iC
oY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if vs < -8388607 {
		goto oZ
	}
	vt = 0
o0:
	vu = c + (vs^vt)&255<<2
	Uc = *(*int32)(unsafe.Add(a, uint32(vu)+4))
	*(*int32)(unsafe.Add(a, uint32(vu)+4)) = Uc + 1
	vv = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	if vv < -8388607 {
		goto o1
	}
	vw = 0
o2:
	vx = 2
	vy = c + (vv^vw)&255<<(uint(vx)%32)
	Ud = *(*int32)(unsafe.Add(a, uint32(vy)+4))
	*(*int32)(unsafe.Add(a, uint32(vy)+4)) = Ud + 1
	iD = vr + vx
	if d&16777214 != iD {
		dW = dW + 8
		vr = iD
		goto oY
	}
	if d&1 == 0 {
		goto nX
	}
	vz = iD
	goto nU
oZ:
	vt = -1
	goto o0
o1:
	vw = -1
	goto o2
nV:
	vB = -1
	goto nW
nZ:
	dX = k
	vN = vM
o3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = *(*int32)(unsafe.Add(a, uint32(dX)))
	if iF < -8388607 {
		goto o4
	}
	vO = 0
o5:
	vP = 2
	vQ = c + (iF^vO)&255<<(uint(vP)%32)
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vR + 1
	*(*int32)(unsafe.Add(a, uint32(x+vR<<(uint(vP)%32)))) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	if iG < -8388607 {
		goto o6
	}
	vS = 0
o7:
	iH = 2
	vT = c + (iG^vS)&255<<(uint(iH)%32)
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vU + 1
	*(*int32)(unsafe.Add(a, uint32(x+vU<<(uint(iH)%32)))) = iG
	iI = vN + iH
	if d&16777214 != iI {
		dX = dX + 8
		vN = iI
		goto o3
	}
	if d&1 == 0 {
		goto n3
	}
	vV = iI
	goto n0
o4:
	vO = -1
	goto o5
o6:
	vS = -1
	goto o7
n1:
	vW = -1
	goto n2
n4:
	base.MemoryCopy(m, k, x, w)
	goto n5
n6:
	dY = k
	v0 = iK
o8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if v1 < -8388607 {
		goto o9
	}
	v2 = 0
pa:
	v3 = c + int32(uint32(v1^v2)>>6)&1020
	Uj = *(*int32)(unsafe.Add(a, uint32(v3)+4))
	*(*int32)(unsafe.Add(a, uint32(v3)+4)) = Uj + 1
	v4 = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	if v4 < -8388607 {
		goto pb
	}
	v5 = 0
pc:
	v6 = c + int32(uint32(v4^v5)>>6)&1020
	Uk = *(*int32)(unsafe.Add(a, uint32(v6)+4))
	*(*int32)(unsafe.Add(a, uint32(v6)+4)) = Uk + 1
	iL = v0 + 2
	if d&16777214 != iL {
		dY = dY + 8
		v0 = iL
		goto o8
	}
	if d&1 == 0 {
		goto oa
	}
	v7 = iL
	goto n7
o9:
	v2 = -1
	goto pa
pb:
	v5 = -1
	goto pc
n8:
	v9 = -1
	goto n9
oc:
	dZ = k
	wl = wk
pd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if iN < -8388607 {
		goto pe
	}
	wm = 0
pf:
	wn = c + int32(uint32(iN^wm)>>6)&1020
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wo + 1
	*(*int32)(unsafe.Add(a, uint32(x+wo<<2))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	if iO < -8388607 {
		goto pg
	}
	wp = 0
ph:
	wq = c + int32(uint32(iO^wp)>>6)&1020
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = wr + 1
	ws = 2
	*(*int32)(unsafe.Add(a, uint32(x+wr<<(uint(ws)%32)))) = iO
	iP = wl + ws
	if d&16777214 != iP {
		dZ = dZ + 8
		wl = iP
		goto pd
	}
	if d&1 == 0 {
		goto og
	}
	wt = iP
	goto od
pe:
	wm = -1
	goto pf
pg:
	wp = -1
	goto ph
oe:
	wu = -1
	goto of
oh:
	base.MemoryCopy(m, k, x, w)
	goto oi
oj:
	d0 = k
	wx = iR
pi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wy = *(*int32)(unsafe.Add(a, uint32(d0)))
	if wy < -8388607 {
		goto pj
	}
	wz = 0
pk:
	wA = c + int32(uint32(wy^wz)>>14)&1020
	Uq = *(*int32)(unsafe.Add(a, uint32(wA)+4))
	*(*int32)(unsafe.Add(a, uint32(wA)+4)) = Uq + 1
	wB = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	if wB < -8388607 {
		goto pl
	}
	wC = 0
pm:
	wD = c + int32(uint32(wB^wC)>>14)&1020
	Ur = *(*int32)(unsafe.Add(a, uint32(wD)+4))
	*(*int32)(unsafe.Add(a, uint32(wD)+4)) = Ur + 1
	iS = wx + 2
	if d&16777214 != iS {
		d0 = d0 + 8
		wx = iS
		goto pi
	}
	if d&1 == 0 {
		goto on
	}
	wE = iS
	goto ok
pj:
	wz = -1
	goto pk
pl:
	wC = -1
	goto pm
ol:
	wG = -1
	goto om
op:
	d1 = k
	wS = wR
pn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if iU < -8388607 {
		goto po
	}
	wT = 0
pp:
	wU = c + int32(uint32(iU^wT)>>14)&1020
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wV + 1
	*(*int32)(unsafe.Add(a, uint32(x+wV<<2))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(d1+4)))
	if iV < -8388607 {
		goto pq
	}
	wW = 0
pr:
	wX = c + int32(uint32(iV^wW)>>14)&1020
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wY + 1
	wZ = 2
	*(*int32)(unsafe.Add(a, uint32(x+wY<<(uint(wZ)%32)))) = iV
	iW = wS + wZ
	if d&16777214 != iW {
		d1 = d1 + 8
		wS = iW
		goto pn
	}
	if d&1 == 0 {
		goto ot
	}
	w0 = iW
	goto oq
po:
	wT = -1
	goto pp
pq:
	wW = -1
	goto pr
or:
	w1 = -1
	goto os
ou:
	base.MemoryCopy(m, k, x, w)
	goto ov
ox:
	iZ = bP ^ -1
	goto bX
oA:
	i2 = bb ^ -1
	goto bY
oB:
	base.MemoryCopy(m, k, x, w)
	goto oC
oD:
	base.MemoryCopy(m, vo, k, w)
	goto oE
gE:
	OS = *(*int64)(unsafe.Add(a, uint32(f+40)))
	xn = base.I32_wrap_i64(OS)
	if OS&-4294967296 != -523986010112 {
		goto ps
	}
	xo = 0
pt:
	xp = 1
	m.StepsLeft = b - 1
	Fn6385(m, xo, xn+d<<2, base.I32_clz(d)<<(uint(xp)%32)^62, xp)
	a = m.M
	b = m.StepsLeft
	goto a
ps:
	xo = xn
	goto pt
gF:
	xt = -1
	goto gG
gH:
	xv = 0
	UD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE+172)))
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+112))
	UH = *(*int32)(unsafe.Add(a, uint32(UG)+968))
	if UH != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn3511(m, UD+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto pu
	case 1:
		goto pv
	case 2:
		goto pw
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
px:
	if i3 == 0 {
		g = xv
		goto b
	}
	A = i3
	goto gI
b2:
	goto px
ae:
	i3 = 0
	goto b2
af:
	if d2 != 0 {
		i3 = d2
		goto b2
	}
	if l0 == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ae
pu:
	m.StepsLeft = b - 1
	UK = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	d2 = UK
	goto af
pw:
	m.StepsLeft = b - 1
	UJ = Fn1064(m, xv, L)
	a = m.M
	b = m.StepsLeft
	d2 = UJ
	goto af
pv:
	m.StepsLeft = b - 1
	UI = Fn1063(m, L, 1)
	a = m.M
	b = m.StepsLeft
	d2 = UI
	goto af
gJ:
	d3 = t
	xw = B
py:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xx = *(*int32)(unsafe.Add(a, uint32(d3)))
	if xx < -8388607 {
		goto pz
	}
	xy = 0
pA:
	xz = c + (xx^xy)&255<<2
	UL = *(*int32)(unsafe.Add(a, uint32(xz)+4))
	*(*int32)(unsafe.Add(a, uint32(xz)+4)) = UL + 1
	xA = *(*int32)(unsafe.Add(a, uint32(d3+4)))
	if xA < -8388607 {
		goto pB
	}
	xB = 0
pC:
	xC = 2
	xD = c + (xA^xB)&255<<(uint(xC)%32)
	UM = *(*int32)(unsafe.Add(a, uint32(xD)+4))
	*(*int32)(unsafe.Add(a, uint32(xD)+4)) = UM + 1
	i4 = xw + xC
	if d&16777214 != i4 {
		d3 = d3 + 8
		xw = i4
		goto py
	}
	if d&1 == 0 {
		goto gN
	}
	xE = i4
	goto gK
pz:
	xy = -1
	goto pA
pB:
	xB = -1
	goto pC
gL:
	xG = -1
	goto gM
gP:
	d4 = t
	xS = xR
pD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if i6 < -8388607 {
		goto pE
	}
	xT = 0
pF:
	xU = 2
	xV = c + (i6^xT)&255<<(uint(xU)%32)
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xW + 1
	*(*int32)(unsafe.Add(a, uint32(A+xW<<(uint(xU)%32)))) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d4+4)))
	if i7 < -8388607 {
		goto pG
	}
	xX = 0
pH:
	i8 = 2
	xY = c + (i7^xX)&255<<(uint(i8)%32)
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = xZ + 1
	*(*int32)(unsafe.Add(a, uint32(A+xZ<<(uint(i8)%32)))) = i7
	i9 = xS + i8
	if d&16777214 != i9 {
		d4 = d4 + 8
		xS = i9
		goto pD
	}
	if d&1 == 0 {
		goto gT
	}
	x0 = i9
	goto gQ
pE:
	xT = -1
	goto pF
pG:
	xX = -1
	goto pH
gR:
	x1 = -1
	goto gS
gU:
	base.MemoryCopy(m, t, A, L)
	goto gV
gW:
	d6 = t
	x6 = jb
pI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if x7 < -8388607 {
		goto pJ
	}
	x8 = 0
pK:
	x9 = c + int32(uint32(x7^x8)>>6)&1020
	US = *(*int32)(unsafe.Add(a, uint32(x9)+4))
	*(*int32)(unsafe.Add(a, uint32(x9)+4)) = US + 1
	ya = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	if ya < -8388607 {
		goto pL
	}
	yb = 0
pM:
	yc = c + int32(uint32(ya^yb)>>6)&1020
	UT = *(*int32)(unsafe.Add(a, uint32(yc)+4))
	*(*int32)(unsafe.Add(a, uint32(yc)+4)) = UT + 1
	jc = x6 + 2
	if d&16777214 != jc {
		d6 = d6 + 8
		x6 = jc
		goto pI
	}
	if d&1 == 0 {
		goto g0
	}
	yd = jc
	goto gX
pJ:
	x8 = -1
	goto pK
pL:
	yb = -1
	goto pM
gY:
	yf = -1
	goto gZ
g2:
	d7 = t
	yr = yq
pN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(d7)))
	if je < -8388607 {
		goto pO
	}
	ys = 0
pP:
	yt = c + int32(uint32(je^ys)>>6)&1020
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yu + 1
	*(*int32)(unsafe.Add(a, uint32(A+yu<<2))) = je
	jf = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	if jf < -8388607 {
		goto pQ
	}
	yv = 0
pR:
	yw = c + int32(uint32(jf^yv)>>6)&1020
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yx + 1
	yy = 2
	*(*int32)(unsafe.Add(a, uint32(A+yx<<(uint(yy)%32)))) = jf
	jg = yr + yy
	if d&16777214 != jg {
		d7 = d7 + 8
		yr = jg
		goto pN
	}
	if d&1 == 0 {
		goto g6
	}
	yz = jg
	goto g3
pO:
	ys = -1
	goto pP
pQ:
	yv = -1
	goto pR
g4:
	yA = -1
	goto g5
g7:
	base.MemoryCopy(m, t, A, L)
	goto g8
g9:
	d8 = t
	yD = ji
pS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yE = *(*int32)(unsafe.Add(a, uint32(d8)))
	if yE < -8388607 {
		goto pT
	}
	yF = 0
pU:
	yG = c + int32(uint32(yE^yF)>>14)&1020
	UZ = *(*int32)(unsafe.Add(a, uint32(yG)+4))
	*(*int32)(unsafe.Add(a, uint32(yG)+4)) = UZ + 1
	yH = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	if yH < -8388607 {
		goto pV
	}
	yI = 0
pW:
	yJ = c + int32(uint32(yH^yI)>>14)&1020
	U0 = *(*int32)(unsafe.Add(a, uint32(yJ)+4))
	*(*int32)(unsafe.Add(a, uint32(yJ)+4)) = U0 + 1
	jj = yD + 2
	if d&16777214 != jj {
		d8 = d8 + 8
		yD = jj
		goto pS
	}
	if d&1 == 0 {
		goto hd
	}
	yK = jj
	goto ha
pT:
	yF = -1
	goto pU
pV:
	yI = -1
	goto pW
hb:
	yM = -1
	goto hc
hf:
	d9 = t
	yY = yX
pX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = *(*int32)(unsafe.Add(a, uint32(d9)))
	if jl < -8388607 {
		goto pY
	}
	yZ = 0
pZ:
	y0 = c + int32(uint32(jl^yZ)>>14)&1020
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y1 + 1
	*(*int32)(unsafe.Add(a, uint32(A+y1<<2))) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(d9+4)))
	if jm < -8388607 {
		goto p0
	}
	y2 = 0
p1:
	y3 = c + int32(uint32(jm^y2)>>14)&1020
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y3))) = y4 + 1
	y5 = 2
	*(*int32)(unsafe.Add(a, uint32(A+y4<<(uint(y5)%32)))) = jm
	jn = yY + y5
	if d&16777214 != jn {
		d9 = d9 + 8
		yY = jn
		goto pX
	}
	if d&1 == 0 {
		goto hj
	}
	y6 = jn
	goto hg
pY:
	yZ = -1
	goto pZ
p0:
	y2 = -1
	goto p1
hh:
	y7 = -1
	goto hi
hk:
	base.MemoryCopy(m, t, A, L)
	goto hl
hn:
	jq = bW ^ -1
	goto a4
hq:
	jt = bd ^ -1
	goto a5
hr:
	base.MemoryCopy(m, t, A, L)
	goto hs
fS:
	if uint32(zt) <= 4278190336 {
		goto p2
	}
	y = d << 2
	zz = 1
	zA = 0
	if y == zA {
		bY = zA
		goto b3
	}
	OU = base.I64_extend_i32_u(y) * base.I64_extend_i32_u(zz)
	zB = base.I32_wrap_i64(OU)
	if uint32(y|zz) < 65536 {
		bY = zB
		goto b3
	}
	if base.I32_wrap_i64(int64(uint64(OU)>>32)) != 0 {
		goto p3
	}
	zC = zB
p4:
	bY = zC
b3:
	m.StepsLeft = b - 1
	bZ = Fn1061(m, bY)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto b4
	}
	Vj = int32(*(*uint8)(unsafe.Add(a, uint32(bZ-4))))
	zD = 0
	if base.B2i32(Vj&3 == zD)|base.B2i32(bY == zD) != 0 {
		goto b4
	}
	base.MemoryFill(m, bZ, int32(0), bY)
b4:
	if bZ == 0 {
		goto p5
	}
	q = bZ
p6:
	zF = *(*int32)(unsafe.Add(a, uint32(f+40)))
	m.StepsLeft = b - 1
	zG = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if zG == 0 {
		goto p7
	}
	h = zG
p8:
	zH = 0
	be = base.B2i32(y == zH)
	if be == zH {
		goto p9
	}
qa:
	jA = 0
	base.MemoryFill(m, c, jA, int32(1028))
	at = d - 1
	if at != 0 {
		goto qb
	}
	zM = jA
qc:
	zN = 2
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(h+zM<<(uint(zN)%32)))))
	zO = c + VE<<(uint(zN)%32)
	VF = *(*int32)(unsafe.Add(a, uint32(zO)+4))
	*(*int32)(unsafe.Add(a, uint32(zO)+4)) = VF + 1
qd:
	jD = 4
	zP = 0
qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = jD + c
	VG = *(*int32)(unsafe.Add(a, uint32(b0)))
	zQ = VG + zP
	*(*int32)(unsafe.Add(a, uint32(b0))) = zQ
	zR = b0 + 4
	VH = *(*int32)(unsafe.Add(a, uint32(zR)))
	zS = VH + zQ
	*(*int32)(unsafe.Add(a, uint32(zR))) = zS
	zT = b0 + 8
	VI = *(*int32)(unsafe.Add(a, uint32(zT)))
	zU = VI + zS
	*(*int32)(unsafe.Add(a, uint32(zT))) = zU
	zV = b0 + 12
	VJ = *(*int32)(unsafe.Add(a, uint32(zV)))
	zW = VJ + zU
	*(*int32)(unsafe.Add(a, uint32(zV))) = zW
	zX = jD + 16
	if zX != 1028 {
		jD = zX
		zP = zW
		goto qe
	}
	if at == 0 {
		goto qf
	}
	ee = h
	zY = 0
qg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(ee)))
	z0 = 255
	b1 = 2
	z1 = c + zZ&z0<<(uint(b1)%32)
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	z3 = 1
	*(*int32)(unsafe.Add(a, uint32(z1))) = z2 + z3
	*(*int32)(unsafe.Add(a, uint32(q+z2<<(uint(b1)%32)))) = zZ
	z4 = *(*int32)(unsafe.Add(a, uint32(ee+4)))
	z5 = c + z4&z0<<(uint(b1)%32)
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z5))) = z6 + z3
	*(*int32)(unsafe.Add(a, uint32(q+z6<<(uint(b1)%32)))) = z4
	jE = zY + b1
	if d&16777214 != jE {
		ee = ee + 8
		zY = jE
		goto qg
	}
	if d&1 == 0 {
		goto qh
	}
	z7 = jE
qi:
	jF = 2
	z8 = *(*int32)(unsafe.Add(a, uint32(h+z7<<(uint(jF)%32))))
	z9 = c + z8&255<<(uint(jF)%32)
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = Aa + 1
	*(*int32)(unsafe.Add(a, uint32(q+Aa<<(uint(jF)%32)))) = z8
qh:
	if be == 0 {
		goto qj
	}
qk:
	jG = 0
	base.MemoryFill(m, c, jG, int32(1028))
	if at != 0 {
		goto ql
	}
	Af = jG
qm:
	Ag = 2
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(h+Af<<(uint(Ag)%32))+1)))
	Ah = c + VO<<(uint(Ag)%32)
	VP = *(*int32)(unsafe.Add(a, uint32(Ah)+4))
	*(*int32)(unsafe.Add(a, uint32(Ah)+4)) = VP + 1
qn:
	jJ = 4
	Ai = 0
qo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = jJ + c
	VQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	Aj = VQ + Ai
	*(*int32)(unsafe.Add(a, uint32(b2))) = Aj
	Ak = b2 + 4
	VR = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Al = VR + Aj
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Al
	Am = b2 + 8
	VS = *(*int32)(unsafe.Add(a, uint32(Am)))
	An = VS + Al
	*(*int32)(unsafe.Add(a, uint32(Am))) = An
	Ao = b2 + 12
	VT = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Ap = VT + An
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Ap
	Aq = jJ + 16
	if Aq != 1028 {
		jJ = Aq
		Ai = Ap
		goto qo
	}
	if at == 0 {
		goto qp
	}
	eg = h
	Ar = 0
qq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	As = *(*int32)(unsafe.Add(a, uint32(eg)))
	At = 6
	Au = 1020
	Av = c + int32(uint32(As)>>(uint(At)%32))&Au
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = 1
	*(*int32)(unsafe.Add(a, uint32(Av))) = Aw + Ax
	jK = 2
	*(*int32)(unsafe.Add(a, uint32(q+Aw<<(uint(jK)%32)))) = As
	Ay = *(*int32)(unsafe.Add(a, uint32(eg+4)))
	Az = c + int32(uint32(Ay)>>(uint(At)%32))&Au
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AA + Ax
	*(*int32)(unsafe.Add(a, uint32(q+AA<<(uint(jK)%32)))) = Ay
	jL = Ar + jK
	if d&16777214 != jL {
		eg = eg + 8
		Ar = jL
		goto qq
	}
	if d&1 == 0 {
		goto qr
	}
	AB = jL
qs:
	AC = 2
	AD = *(*int32)(unsafe.Add(a, uint32(h+AB<<(uint(AC)%32))))
	AE = c + int32(uint32(AD)>>6)&1020
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AF + 1
	*(*int32)(unsafe.Add(a, uint32(q+AF<<(uint(AC)%32)))) = AD
qr:
	if be == 0 {
		goto qt
	}
qu:
	jM = 0
	base.MemoryFill(m, c, jM, int32(1028))
	if at != 0 {
		goto qv
	}
	AK = jM
qw:
	AL = 2
	VY = int32(*(*uint8)(unsafe.Add(a, uint32(h+AK<<(uint(AL)%32))+2)))
	AM = c + VY<<(uint(AL)%32)
	VZ = *(*int32)(unsafe.Add(a, uint32(AM)+4))
	*(*int32)(unsafe.Add(a, uint32(AM)+4)) = VZ + 1
qx:
	jP = 4
	AN = 0
qy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = jP + c
	V0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	AO = V0 + AN
	*(*int32)(unsafe.Add(a, uint32(b3))) = AO
	AP = b3 + 4
	V1 = *(*int32)(unsafe.Add(a, uint32(AP)))
	AQ = V1 + AO
	*(*int32)(unsafe.Add(a, uint32(AP))) = AQ
	AR = b3 + 8
	V2 = *(*int32)(unsafe.Add(a, uint32(AR)))
	AS = V2 + AQ
	*(*int32)(unsafe.Add(a, uint32(AR))) = AS
	AT = b3 + 12
	V3 = *(*int32)(unsafe.Add(a, uint32(AT)))
	AU = V3 + AS
	*(*int32)(unsafe.Add(a, uint32(AT))) = AU
	AV = jP + 16
	if AV != 1028 {
		jP = AV
		AN = AU
		goto qy
	}
	if at == 0 {
		goto qz
	}
	ei = h
	AW = 0
qA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AX = *(*int32)(unsafe.Add(a, uint32(ei)))
	AY = 14
	AZ = 1020
	A0 = c + int32(uint32(AX)>>(uint(AY)%32))&AZ
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	A2 = 1
	*(*int32)(unsafe.Add(a, uint32(A0))) = A1 + A2
	jQ = 2
	*(*int32)(unsafe.Add(a, uint32(q+A1<<(uint(jQ)%32)))) = AX
	A3 = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	A4 = c + int32(uint32(A3)>>(uint(AY)%32))&AZ
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A5 + A2
	*(*int32)(unsafe.Add(a, uint32(q+A5<<(uint(jQ)%32)))) = A3
	jR = AW + jQ
	if d&16777214 != jR {
		ei = ei + 8
		AW = jR
		goto qA
	}
	if d&1 == 0 {
		goto qB
	}
	A6 = jR
qC:
	A7 = 2
	A8 = *(*int32)(unsafe.Add(a, uint32(h+A6<<(uint(A7)%32))))
	A9 = c + int32(uint32(A8)>>14)&1020
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = Ba + 1
	*(*int32)(unsafe.Add(a, uint32(q+Ba<<(uint(A7)%32)))) = A8
qB:
	if be == 0 {
		goto qD
	}
qE:
	jS = 0
	base.MemoryFill(m, c, jS, int32(1028))
	if at != 0 {
		goto qF
	}
	Bf = jS
qG:
	Bg = 2
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+Bf<<(uint(Bg)%32))+3)))
	Bh = c + V8<<(uint(Bg)%32)
	V9 = *(*int32)(unsafe.Add(a, uint32(Bh)+4))
	*(*int32)(unsafe.Add(a, uint32(Bh)+4)) = V9 + 1
qH:
	Bi = 0
	jV = Bi
	Bj = Bi
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = jV + (c | 4)
	Wa = *(*int32)(unsafe.Add(a, uint32(b4)))
	Bk = Wa + Bj
	*(*int32)(unsafe.Add(a, uint32(b4))) = Bk
	Bl = b4 + 4
	Wb = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bm = Wb + Bk
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bm
	Bn = b4 + 8
	Wc = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bo = Wc + Bm
	*(*int32)(unsafe.Add(a, uint32(Bn))) = Bo
	Bp = b4 + 12
	Wd = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Bq = Wd + Bo
	*(*int32)(unsafe.Add(a, uint32(Bp))) = Bq
	Br = jV + 16
	if Br != 1024 {
		jV = Br
		Bj = Bq
		goto qI
	}
	if at == 0 {
		goto qJ
	}
	ek = h
	Bs = 0
qK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(ek)))
	Bu = 22
	Bv = 1020
	Bw = c + int32(uint32(Bt)>>(uint(Bu)%32))&Bv
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	By = 1
	*(*int32)(unsafe.Add(a, uint32(Bw))) = Bx + By
	jW = 2
	*(*int32)(unsafe.Add(a, uint32(q+Bx<<(uint(jW)%32)))) = Bt
	Bz = *(*int32)(unsafe.Add(a, uint32(ek+4)))
	BA = c + int32(uint32(Bz)>>(uint(Bu)%32))&Bv
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	*(*int32)(unsafe.Add(a, uint32(BA))) = BB + By
	*(*int32)(unsafe.Add(a, uint32(q+BB<<(uint(jW)%32)))) = Bz
	jX = Bs + jW
	if d&16777214 != jX {
		ek = ek + 8
		Bs = jX
		goto qK
	}
	if d&1 == 0 {
		goto qL
	}
	BC = jX
qM:
	BD = 2
	BE = *(*int32)(unsafe.Add(a, uint32(h+BC<<(uint(BD)%32))))
	BF = c + int32(uint32(BE)>>22)&1020
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BG + 1
	*(*int32)(unsafe.Add(a, uint32(q+BG<<(uint(BD)%32)))) = BE
qL:
	if be == 0 {
		goto qN
	}
qO:
	if be == 0 {
		goto qP
	}
qQ:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto a
p2:
	if 1073741823 < uint32(d) {
		goto D
	}
	aS = d << 2
	m.StepsLeft = b - 1
	zu = Fn1061(m, aS)
	a = m.M
	b = m.StepsLeft
	if zu == 0 {
		goto qR
	}
	as = zu
qS:
	zv = *(*int32)(unsafe.Add(a, uint32(f+40)))
	zw = 0
	zx = base.B2i32(aS == zw)
	if zx == zw {
		goto qT
	}
qU:
	jw = as + d<<2
	if as != jw {
		goto qV
	}
qW:
	if zx == 0 {
		goto qX
	}
qY:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto a
qR:
	ju = 0
	Vb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Vc = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc+172)))
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)+112))
	Vf = *(*int32)(unsafe.Add(a, uint32(Ve)+968))
	if Vf != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn3511(m, Vb+832)
	a = m.M
	b = m.StepsLeft
	switch ju {
	case 0:
		goto qZ
	case 1:
		goto q0
	case 2:
		goto q1
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
q2:
	if jv == 0 {
		g = ju
		goto b
	}
	as = jv
	goto qS
b5:
	goto q2
ag:
	jv = 0
	goto b5
ah:
	if ea != 0 {
		jv = ea
		goto b5
	}
	if l0 == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ag
qZ:
	m.StepsLeft = b - 1
	Vi = Fn1061(m, aS)
	a = m.M
	b = m.StepsLeft
	ea = Vi
	goto ah
q1:
	m.StepsLeft = b - 1
	Vh = Fn1064(m, ju, aS)
	a = m.M
	b = m.StepsLeft
	ea = Vh
	goto ah
q0:
	m.StepsLeft = b - 1
	Vg = Fn1063(m, aS, 1)
	a = m.M
	b = m.StepsLeft
	ea = Vg
	goto ah
qT:
	base.MemoryCopy(m, as, zv, aS)
	goto qU
qV:
	zy = 1
	m.StepsLeft = b - 1
	Fn597(m, as, jw, base.I32_clz((jw-as)>>2)<<(uint(zy)%32)^62, zy)
	a = m.M
	b = m.StepsLeft
	goto qW
qX:
	base.MemoryCopy(m, zv, as, aS)
	goto qY
p3:
	zC = -1
	goto p4
p5:
	zE = 0
	Vk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Vl = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(Vl+172)))
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm)+112))
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+968))
	if Vo != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn3511(m, Vk+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto q3
	case 1:
		goto q4
	case 2:
		goto q5
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
q6:
	if jx == 0 {
		g = zE
		goto b
	}
	q = jx
	goto p6
b6:
	goto q6
ai:
	jx = 0
	goto b6
aj:
	if eb != 0 {
		jx = eb
		goto b6
	}
	if l0 == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ai
q3:
	m.StepsLeft = b - 1
	Vr = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	eb = Vr
	goto aj
q5:
	m.StepsLeft = b - 1
	Vq = Fn1064(m, zE, y)
	a = m.M
	b = m.StepsLeft
	eb = Vq
	goto aj
q4:
	m.StepsLeft = b - 1
	Vp = Fn1063(m, y, 1)
	a = m.M
	b = m.StepsLeft
	eb = Vp
	goto aj
q7:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	g = jy
	goto b
p7:
	jy = 0
	Vs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Vt = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(Vt+172)))
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+112))
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)+968))
	if Vw != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn3511(m, Vs+832)
	a = m.M
	b = m.StepsLeft
	switch jy {
	case 0:
		goto q8
	case 1:
		goto q9
	case 2:
		goto ra
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
rb:
	if jz == 0 {
		goto q7
	}
	h = jz
	goto p8
b7:
	goto rb
ak:
	jz = 0
	goto b7
al:
	if ec != 0 {
		jz = ec
		goto b7
	}
	if l0 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ak
q8:
	m.StepsLeft = b - 1
	Vz = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	ec = Vz
	goto al
ra:
	m.StepsLeft = b - 1
	Vy = Fn1064(m, jy, y)
	a = m.M
	b = m.StepsLeft
	ec = Vy
	goto al
q9:
	m.StepsLeft = b - 1
	Vx = Fn1063(m, y, 1)
	a = m.M
	b = m.StepsLeft
	ec = Vx
	goto al
p9:
	base.MemoryCopy(m, h, zF, y)
	goto qa
qb:
	ed = h
	zI = jA
rc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	jB = 2
	zJ = c + VA<<(uint(jB)%32)
	VB = *(*int32)(unsafe.Add(a, uint32(zJ)+4))
	zK = 1
	*(*int32)(unsafe.Add(a, uint32(zJ)+4)) = VB + zK
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(ed+4))))
	zL = c + VC<<(uint(jB)%32)
	VD = *(*int32)(unsafe.Add(a, uint32(zL)+4))
	*(*int32)(unsafe.Add(a, uint32(zL)+4)) = VD + zK
	jC = zI + jB
	if d&16777214 != jC {
		ed = ed + 8
		zI = jC
		goto rc
	}
	if d&1 == 0 {
		goto qd
	}
	zM = jC
	goto qc
qf:
	z7 = 0
	goto qi
qj:
	base.MemoryCopy(m, h, q, y)
	goto qk
ql:
	ef = h
	Ab = jG
rd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+1)))
	jH = 2
	Ac = c + VK<<(uint(jH)%32)
	VL = *(*int32)(unsafe.Add(a, uint32(Ac)+4))
	Ad = 1
	*(*int32)(unsafe.Add(a, uint32(Ac)+4)) = VL + Ad
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(ef+5))))
	Ae = c + VM<<(uint(jH)%32)
	VN = *(*int32)(unsafe.Add(a, uint32(Ae)+4))
	*(*int32)(unsafe.Add(a, uint32(Ae)+4)) = VN + Ad
	jI = Ab + jH
	if d&16777214 != jI {
		ef = ef + 8
		Ab = jI
		goto rd
	}
	if d&1 == 0 {
		goto qn
	}
	Af = jI
	goto qm
qp:
	AB = 0
	goto qs
qt:
	base.MemoryCopy(m, h, q, y)
	goto qu
qv:
	eh = h
	AG = jM
re:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VU = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+2)))
	jN = 2
	AH = c + VU<<(uint(jN)%32)
	VV = *(*int32)(unsafe.Add(a, uint32(AH)+4))
	AI = 1
	*(*int32)(unsafe.Add(a, uint32(AH)+4)) = VV + AI
	VW = int32(*(*uint8)(unsafe.Add(a, uint32(eh+6))))
	AJ = c + VW<<(uint(jN)%32)
	VX = *(*int32)(unsafe.Add(a, uint32(AJ)+4))
	*(*int32)(unsafe.Add(a, uint32(AJ)+4)) = VX + AI
	jO = AG + jN
	if d&16777214 != jO {
		eh = eh + 8
		AG = jO
		goto re
	}
	if d&1 == 0 {
		goto qx
	}
	AK = jO
	goto qw
qz:
	A6 = 0
	goto qC
qD:
	base.MemoryCopy(m, h, q, y)
	goto qE
qF:
	ej = h
	Bb = jS
rf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V4 = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+3)))
	jT = 2
	Bc = c + V4<<(uint(jT)%32)
	V5 = *(*int32)(unsafe.Add(a, uint32(Bc)+4))
	Bd = 1
	*(*int32)(unsafe.Add(a, uint32(Bc)+4)) = V5 + Bd
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(ej+7))))
	Be = c + V6<<(uint(jT)%32)
	V7 = *(*int32)(unsafe.Add(a, uint32(Be)+4))
	*(*int32)(unsafe.Add(a, uint32(Be)+4)) = V7 + Bd
	jU = Bb + jT
	if d&16777214 != jU {
		ej = ej + 8
		Bb = jU
		goto rf
	}
	if d&1 == 0 {
		goto qH
	}
	Bf = jU
	goto qG
qJ:
	BC = 0
	goto qM
qN:
	base.MemoryCopy(m, h, q, y)
	goto qO
qP:
	base.MemoryCopy(m, zF, h, y)
	goto qQ
fT:
	OV = *(*int64)(unsafe.Add(a, uint32(f+40)))
	BH = base.I32_wrap_i64(OV)
	if OV&-4294967296 != -523986010112 {
		goto rg
	}
	el = 0
rh:
	jY = BH + d<<2
	if el != jY {
		goto ri
	}
rj:
	goto a
rg:
	el = BH
	goto rh
ri:
	BI = 1
	m.StepsLeft = b - 1
	Fn597(m, el, jY, base.I32_clz((jY-el)>>2)<<(uint(BI)%32)^62, BI)
	a = m.M
	b = m.StepsLeft
	goto rj
fU:
	BM = -1
	goto fV
fW:
	BO = 0
	Wf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Wg = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(Wg+172)))
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+112))
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)+968))
	if Wj != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn3511(m, Wf+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto rk
	case 1:
		goto rl
	case 2:
		goto rm
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
rn:
	if jZ == 0 {
		g = BO
		goto b
	}
	u = jZ
	goto fX
b8:
	goto rn
am:
	jZ = 0
	goto b8
an:
	if em != 0 {
		jZ = em
		goto b8
	}
	if l0 == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto am
rk:
	m.StepsLeft = b - 1
	Wm = Fn1061(m, N)
	a = m.M
	b = m.StepsLeft
	em = Wm
	goto an
rm:
	m.StepsLeft = b - 1
	Wl = Fn1064(m, BO, N)
	a = m.M
	b = m.StepsLeft
	em = Wl
	goto an
rl:
	m.StepsLeft = b - 1
	Wk = Fn1063(m, N, 1)
	a = m.M
	b = m.StepsLeft
	em = Wk
	goto an
fY:
	en = o
	BP = B
ro:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	j0 = 2
	BQ = c + Wn<<(uint(j0)%32)
	Wo = *(*int32)(unsafe.Add(a, uint32(BQ)+4))
	BR = 1
	*(*int32)(unsafe.Add(a, uint32(BQ)+4)) = Wo + BR
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(en+4))))
	BS = c + Wp<<(uint(j0)%32)
	Wq = *(*int32)(unsafe.Add(a, uint32(BS)+4))
	*(*int32)(unsafe.Add(a, uint32(BS)+4)) = Wq + BR
	j1 = BP + j0
	if d&16777214 != j1 {
		en = en + 8
		BP = j1
		goto ro
	}
	if d&1 == 0 {
		goto f0
	}
	BT = j1
	goto fZ
f2:
	Ce = 0
	goto f5
f6:
	base.MemoryCopy(m, o, u, N)
	goto f7
f8:
	eq = o
	Cj = j5
rp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wx = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+1)))
	j6 = 2
	Ck = c + Wx<<(uint(j6)%32)
	Wy = *(*int32)(unsafe.Add(a, uint32(Ck)+4))
	Cl = 1
	*(*int32)(unsafe.Add(a, uint32(Ck)+4)) = Wy + Cl
	Wz = int32(*(*uint8)(unsafe.Add(a, uint32(eq+5))))
	Cm = c + Wz<<(uint(j6)%32)
	WA = *(*int32)(unsafe.Add(a, uint32(Cm)+4))
	*(*int32)(unsafe.Add(a, uint32(Cm)+4)) = WA + Cl
	j7 = Cj + j6
	if d&16777214 != j7 {
		eq = eq + 8
		Cj = j7
		goto rp
	}
	if d&1 == 0 {
		goto ga
	}
	Cn = j7
	goto f9
gc:
	CJ = 0
	goto gf
gg:
	base.MemoryCopy(m, o, u, N)
	goto gh
gi:
	es = o
	CO = kb
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WH = int32(*(*uint8)(unsafe.Add(a, uint32(es)+2)))
	kc = 2
	CP = c + WH<<(uint(kc)%32)
	WI = *(*int32)(unsafe.Add(a, uint32(CP)+4))
	CQ = 1
	*(*int32)(unsafe.Add(a, uint32(CP)+4)) = WI + CQ
	WJ = int32(*(*uint8)(unsafe.Add(a, uint32(es+6))))
	CR = c + WJ<<(uint(kc)%32)
	WK = *(*int32)(unsafe.Add(a, uint32(CR)+4))
	*(*int32)(unsafe.Add(a, uint32(CR)+4)) = WK + CQ
	kd = CO + kc
	if d&16777214 != kd {
		es = es + 8
		CO = kd
		goto rq
	}
	if d&1 == 0 {
		goto gk
	}
	CS = kd
	goto gj
gm:
	De = 0
	goto gq
gr:
	base.MemoryCopy(m, o, u, N)
	goto gs
gt:
	eu = o
	Dj = kh
rr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WR = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+3)))
	ki = 2
	Dk = c + WR<<(uint(ki)%32)
	WS = *(*int32)(unsafe.Add(a, uint32(Dk)+4))
	Dl = 1
	*(*int32)(unsafe.Add(a, uint32(Dk)+4)) = WS + Dl
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(eu+7))))
	Dm = c + WT<<(uint(ki)%32)
	WU = *(*int32)(unsafe.Add(a, uint32(Dm)+4))
	*(*int32)(unsafe.Add(a, uint32(Dm)+4)) = WU + Dl
	kj = Dj + ki
	if d&16777214 != kj {
		eu = eu + 8
		Dj = kj
		goto rr
	}
	if d&1 == 0 {
		goto gv
	}
	Dn = kj
	goto gu
gx:
	DK = 0
	goto gA
gB:
	base.MemoryCopy(m, o, u, N)
	goto gC
e8:
	if uint32(DP) <= 4278190336 {
		goto rs
	}
	z = d << 2
	DV = 1
	DW = 0
	if z == DW {
		cc = DW
		goto b9
	}
	OX = base.I64_extend_i32_u(z) * base.I64_extend_i32_u(DV)
	DX = base.I32_wrap_i64(OX)
	if uint32(z|DV) < 65536 {
		cc = DX
		goto b9
	}
	if base.I32_wrap_i64(int64(uint64(OX)>>32)) != 0 {
		goto rt
	}
	DY = DX
ru:
	cc = DY
b9:
	m.StepsLeft = b - 1
	cd = Fn1061(m, cc)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		goto ca
	}
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd-4))))
	DZ = 0
	if base.B2i32(W9&3 == DZ)|base.B2i32(cc == DZ) != 0 {
		goto ca
	}
	base.MemoryFill(m, cd, int32(0), cc)
ca:
	if cd == 0 {
		goto rv
	}
	r = cd
rw:
	D1 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	m.StepsLeft = b - 1
	D2 = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if D2 == 0 {
		goto rx
	}
	i = D2
ry:
	D3 = 0
	bf = base.B2i32(z == D3)
	if bf == D3 {
		goto rz
	}
rA:
	kt = 0
	base.MemoryFill(m, c, kt, int32(1028))
	aw = d - 1
	if aw != 0 {
		goto rB
	}
	D8 = kt
rC:
	D9 = 2
	Xu = int32(*(*uint8)(unsafe.Add(a, uint32(i+D8<<(uint(D9)%32)))))
	Ea = c + Xu<<(uint(D9)%32)
	Xv = *(*int32)(unsafe.Add(a, uint32(Ea)+4))
	*(*int32)(unsafe.Add(a, uint32(Ea)+4)) = Xv + 1
rD:
	kw = 4
	Eb = 0
rE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = kw + c
	Xw = *(*int32)(unsafe.Add(a, uint32(ce)))
	Ec = Xw + Eb
	*(*int32)(unsafe.Add(a, uint32(ce))) = Ec
	Ed = ce + 4
	Xx = *(*int32)(unsafe.Add(a, uint32(Ed)))
	Ee = Xx + Ec
	*(*int32)(unsafe.Add(a, uint32(Ed))) = Ee
	Ef = ce + 8
	Xy = *(*int32)(unsafe.Add(a, uint32(Ef)))
	Eg = Xy + Ee
	*(*int32)(unsafe.Add(a, uint32(Ef))) = Eg
	Eh = ce + 12
	Xz = *(*int32)(unsafe.Add(a, uint32(Eh)))
	Ei = Xz + Eg
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ei
	Ej = kw + 16
	if Ej != 1028 {
		kw = Ej
		Eb = Ei
		goto rE
	}
	if aw == 0 {
		goto rF
	}
	eA = i
	Ek = 0
rG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	El = *(*int32)(unsafe.Add(a, uint32(eA)))
	Em = 255
	cf = 2
	En = c + El&Em<<(uint(cf)%32)
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	Ep = 1
	*(*int32)(unsafe.Add(a, uint32(En))) = Eo + Ep
	*(*int32)(unsafe.Add(a, uint32(r+Eo<<(uint(cf)%32)))) = El
	Eq = *(*int32)(unsafe.Add(a, uint32(eA+4)))
	Er = c + Eq&Em<<(uint(cf)%32)
	Es = *(*int32)(unsafe.Add(a, uint32(Er)))
	*(*int32)(unsafe.Add(a, uint32(Er))) = Es + Ep
	*(*int32)(unsafe.Add(a, uint32(r+Es<<(uint(cf)%32)))) = Eq
	kx = Ek + cf
	if d&16777214 != kx {
		eA = eA + 8
		Ek = kx
		goto rG
	}
	if d&1 == 0 {
		goto rH
	}
	Et = kx
rI:
	ky = 2
	Eu = *(*int32)(unsafe.Add(a, uint32(i+Et<<(uint(ky)%32))))
	Ev = c + Eu&255<<(uint(ky)%32)
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = Ew + 1
	*(*int32)(unsafe.Add(a, uint32(r+Ew<<(uint(ky)%32)))) = Eu
rH:
	if bf == 0 {
		goto rJ
	}
rK:
	kz = 0
	base.MemoryFill(m, c, kz, int32(1028))
	if aw != 0 {
		goto rL
	}
	EB = kz
rM:
	EC = 2
	XE = int32(*(*uint8)(unsafe.Add(a, uint32(i+EB<<(uint(EC)%32))+1)))
	ED = c + XE<<(uint(EC)%32)
	XF = *(*int32)(unsafe.Add(a, uint32(ED)+4))
	*(*int32)(unsafe.Add(a, uint32(ED)+4)) = XF + 1
rN:
	kC = 4
	EE = 0
rO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = kC + c
	XG = *(*int32)(unsafe.Add(a, uint32(cg)))
	EF = XG + EE
	*(*int32)(unsafe.Add(a, uint32(cg))) = EF
	EG = cg + 4
	XH = *(*int32)(unsafe.Add(a, uint32(EG)))
	EH = XH + EF
	*(*int32)(unsafe.Add(a, uint32(EG))) = EH
	EI = cg + 8
	XI = *(*int32)(unsafe.Add(a, uint32(EI)))
	EJ = XI + EH
	*(*int32)(unsafe.Add(a, uint32(EI))) = EJ
	EK = cg + 12
	XJ = *(*int32)(unsafe.Add(a, uint32(EK)))
	EL = XJ + EJ
	*(*int32)(unsafe.Add(a, uint32(EK))) = EL
	EM = kC + 16
	if EM != 1028 {
		kC = EM
		EE = EL
		goto rO
	}
	if aw == 0 {
		goto rP
	}
	eC = i
	EN = 0
rQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EO = *(*int32)(unsafe.Add(a, uint32(eC)))
	EP = 6
	EQ = 1020
	ER = c + int32(uint32(EO)>>(uint(EP)%32))&EQ
	ES = *(*int32)(unsafe.Add(a, uint32(ER)))
	ET = 1
	*(*int32)(unsafe.Add(a, uint32(ER))) = ES + ET
	kD = 2
	*(*int32)(unsafe.Add(a, uint32(r+ES<<(uint(kD)%32)))) = EO
	EU = *(*int32)(unsafe.Add(a, uint32(eC+4)))
	EV = c + int32(uint32(EU)>>(uint(EP)%32))&EQ
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	*(*int32)(unsafe.Add(a, uint32(EV))) = EW + ET
	*(*int32)(unsafe.Add(a, uint32(r+EW<<(uint(kD)%32)))) = EU
	kE = EN + kD
	if d&16777214 != kE {
		eC = eC + 8
		EN = kE
		goto rQ
	}
	if d&1 == 0 {
		goto rR
	}
	EX = kE
rS:
	EY = 2
	EZ = *(*int32)(unsafe.Add(a, uint32(i+EX<<(uint(EY)%32))))
	E0 = c + int32(uint32(EZ)>>6)&1020
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(E0))) = E1 + 1
	*(*int32)(unsafe.Add(a, uint32(r+E1<<(uint(EY)%32)))) = EZ
rR:
	if bf == 0 {
		goto rT
	}
rU:
	kF = 0
	base.MemoryFill(m, c, kF, int32(1028))
	if aw != 0 {
		goto rV
	}
	E6 = kF
rW:
	E7 = 2
	XO = int32(*(*uint8)(unsafe.Add(a, uint32(i+E6<<(uint(E7)%32))+2)))
	E8 = c + XO<<(uint(E7)%32)
	XP = *(*int32)(unsafe.Add(a, uint32(E8)+4))
	*(*int32)(unsafe.Add(a, uint32(E8)+4)) = XP + 1
rX:
	kI = 4
	E9 = 0
rY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = kI + c
	XQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	Fa = XQ + E9
	*(*int32)(unsafe.Add(a, uint32(ch))) = Fa
	Fb = ch + 4
	XR = *(*int32)(unsafe.Add(a, uint32(Fb)))
	Fc = XR + Fa
	*(*int32)(unsafe.Add(a, uint32(Fb))) = Fc
	Fd = ch + 8
	XS = *(*int32)(unsafe.Add(a, uint32(Fd)))
	Fe = XS + Fc
	*(*int32)(unsafe.Add(a, uint32(Fd))) = Fe
	Ff = ch + 12
	XT = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fg = XT + Fe
	*(*int32)(unsafe.Add(a, uint32(Ff))) = Fg
	Fh = kI + 16
	if Fh != 1028 {
		kI = Fh
		E9 = Fg
		goto rY
	}
	if aw == 0 {
		goto rZ
	}
	eE = i
	Fi = 0
r0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(eE)))
	Fk = 14
	Fl = 1020
	Fm = c + int32(uint32(Fj)>>(uint(Fk)%32))&Fl
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	Fo = 1
	*(*int32)(unsafe.Add(a, uint32(Fm))) = Fn + Fo
	kJ = 2
	*(*int32)(unsafe.Add(a, uint32(r+Fn<<(uint(kJ)%32)))) = Fj
	Fp = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	Fq = c + int32(uint32(Fp)>>(uint(Fk)%32))&Fl
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)))
	*(*int32)(unsafe.Add(a, uint32(Fq))) = Fr + Fo
	*(*int32)(unsafe.Add(a, uint32(r+Fr<<(uint(kJ)%32)))) = Fp
	kK = Fi + kJ
	if d&16777214 != kK {
		eE = eE + 8
		Fi = kK
		goto r0
	}
	if d&1 == 0 {
		goto r1
	}
	Fs = kK
r2:
	Ft = 2
	Fu = *(*int32)(unsafe.Add(a, uint32(i+Fs<<(uint(Ft)%32))))
	Fv = c + int32(uint32(Fu)>>14)&1020
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)))
	*(*int32)(unsafe.Add(a, uint32(Fv))) = Fw + 1
	*(*int32)(unsafe.Add(a, uint32(r+Fw<<(uint(Ft)%32)))) = Fu
r1:
	if bf == 0 {
		goto r3
	}
r4:
	kL = 0
	base.MemoryFill(m, c, kL, int32(1028))
	if aw != 0 {
		goto r5
	}
	FC = kL
r6:
	FD = 2
	XY = int32(*(*uint8)(unsafe.Add(a, uint32(i+FC<<(uint(FD)%32))+3)))
	FE = c + (XY<<(uint(FD)%32) ^ 512)
	XZ = *(*int32)(unsafe.Add(a, uint32(FE)+4))
	*(*int32)(unsafe.Add(a, uint32(FE)+4)) = XZ + 1
r7:
	FF = 0
	kO = FF
	FG = FF
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = kO + (c | 4)
	X0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	FH = X0 + FG
	*(*int32)(unsafe.Add(a, uint32(ci))) = FH
	FI = ci + 4
	X1 = *(*int32)(unsafe.Add(a, uint32(FI)))
	FJ = X1 + FH
	*(*int32)(unsafe.Add(a, uint32(FI))) = FJ
	FK = ci + 8
	X2 = *(*int32)(unsafe.Add(a, uint32(FK)))
	FL = X2 + FJ
	*(*int32)(unsafe.Add(a, uint32(FK))) = FL
	FM = ci + 12
	X3 = *(*int32)(unsafe.Add(a, uint32(FM)))
	FN = X3 + FL
	*(*int32)(unsafe.Add(a, uint32(FM))) = FN
	FO = kO + 16
	if FO != 1024 {
		kO = FO
		FG = FN
		goto r8
	}
	if aw == 0 {
		goto r9
	}
	eG = i
	FP = 0
sa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	FR = 22
	FS = 1020
	FT = 512
	FU = c + (int32(uint32(FQ)>>(uint(FR)%32))&FS ^ FT)
	FV = *(*int32)(unsafe.Add(a, uint32(FU)))
	FW = 1
	*(*int32)(unsafe.Add(a, uint32(FU))) = FV + FW
	kP = 2
	*(*int32)(unsafe.Add(a, uint32(r+FV<<(uint(kP)%32)))) = FQ
	FX = *(*int32)(unsafe.Add(a, uint32(eG+4)))
	FY = c + (int32(uint32(FX)>>(uint(FR)%32))&FS ^ FT)
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = FZ + FW
	*(*int32)(unsafe.Add(a, uint32(r+FZ<<(uint(kP)%32)))) = FX
	kQ = FP + kP
	if d&16777214 != kQ {
		eG = eG + 8
		FP = kQ
		goto sa
	}
	if d&1 == 0 {
		goto sb
	}
	F0 = kQ
sc:
	F1 = 2
	F2 = *(*int32)(unsafe.Add(a, uint32(i+F0<<(uint(F1)%32))))
	F3 = c + (int32(uint32(F2)>>22)&1020 ^ 512)
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	*(*int32)(unsafe.Add(a, uint32(F3))) = F4 + 1
	*(*int32)(unsafe.Add(a, uint32(r+F4<<(uint(F1)%32)))) = F2
sb:
	if bf == 0 {
		goto sd
	}
se:
	if bf == 0 {
		goto sf
	}
sg:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto a
rs:
	if 1073741823 < uint32(d) {
		goto D
	}
	aT = d << 2
	m.StepsLeft = b - 1
	DQ = Fn1061(m, aT)
	a = m.M
	b = m.StepsLeft
	if DQ == 0 {
		goto sh
	}
	av = DQ
si:
	DR = *(*int32)(unsafe.Add(a, uint32(f+40)))
	DS = 0
	DT = base.B2i32(aT == DS)
	if DT == DS {
		goto sj
	}
sk:
	kp = av + d<<2
	if av != kp {
		goto sl
	}
sm:
	if DT == 0 {
		goto sn
	}
so:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto a
sh:
	kn = 0
	W1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	W2 = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(W2+172)))
	W4 = *(*int32)(unsafe.Add(a, uint32(W3)+112))
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+968))
	if W5 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn3511(m, W1+832)
	a = m.M
	b = m.StepsLeft
	switch kn {
	case 0:
		goto sp
	case 1:
		goto sq
	case 2:
		goto sr
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ss:
	if ko == 0 {
		g = kn
		goto b
	}
	av = ko
	goto si
cb:
	goto ss
ao:
	ko = 0
	goto cb
ap:
	if ew != 0 {
		ko = ew
		goto cb
	}
	if l0 == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ao
sp:
	m.StepsLeft = b - 1
	W8 = Fn1061(m, aT)
	a = m.M
	b = m.StepsLeft
	ew = W8
	goto ap
sr:
	m.StepsLeft = b - 1
	W7 = Fn1064(m, kn, aT)
	a = m.M
	b = m.StepsLeft
	ew = W7
	goto ap
sq:
	m.StepsLeft = b - 1
	W6 = Fn1063(m, aT, 1)
	a = m.M
	b = m.StepsLeft
	ew = W6
	goto ap
sj:
	base.MemoryCopy(m, av, DR, aT)
	goto sk
sl:
	DU = 1
	m.StepsLeft = b - 1
	Fn594(m, av, kp, base.I32_clz((kp-av)>>2)<<(uint(DU)%32)^62, DU)
	a = m.M
	b = m.StepsLeft
	goto sm
sn:
	base.MemoryCopy(m, DR, av, aT)
	goto so
rt:
	DY = -1
	goto ru
rv:
	D0 = 0
	Xa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb+172)))
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+112))
	Xe = *(*int32)(unsafe.Add(a, uint32(Xd)+968))
	if Xe != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn3511(m, Xa+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto st
	case 1:
		goto su
	case 2:
		goto sv
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
sw:
	if kq == 0 {
		g = D0
		goto b
	}
	r = kq
	goto rw
cc:
	goto sw
aq:
	kq = 0
	goto cc
ar:
	if ex != 0 {
		kq = ex
		goto cc
	}
	if l0 == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aq
st:
	m.StepsLeft = b - 1
	Xh = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	ex = Xh
	goto ar
sv:
	m.StepsLeft = b - 1
	Xg = Fn1064(m, D0, z)
	a = m.M
	b = m.StepsLeft
	ex = Xg
	goto ar
su:
	m.StepsLeft = b - 1
	Xf = Fn1063(m, z, 1)
	a = m.M
	b = m.StepsLeft
	ex = Xf
	goto ar
sx:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	g = kr
	goto b
rx:
	kr = 0
	Xi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj+172)))
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+112))
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)+968))
	if Xm != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn3511(m, Xi+832)
	a = m.M
	b = m.StepsLeft
	switch kr {
	case 0:
		goto sy
	case 1:
		goto sz
	case 2:
		goto sA
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
sB:
	if ks == 0 {
		goto sx
	}
	i = ks
	goto ry
cd:
	goto sB
as:
	ks = 0
	goto cd
at:
	if ey != 0 {
		ks = ey
		goto cd
	}
	if l0 == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto as
sy:
	m.StepsLeft = b - 1
	Xp = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	ey = Xp
	goto at
sA:
	m.StepsLeft = b - 1
	Xo = Fn1064(m, kr, z)
	a = m.M
	b = m.StepsLeft
	ey = Xo
	goto at
sz:
	m.StepsLeft = b - 1
	Xn = Fn1063(m, z, 1)
	a = m.M
	b = m.StepsLeft
	ey = Xn
	goto at
rz:
	base.MemoryCopy(m, i, D1, z)
	goto rA
rB:
	ez = i
	D4 = kt
sC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xq = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	ku = 2
	D5 = c + Xq<<(uint(ku)%32)
	Xr = *(*int32)(unsafe.Add(a, uint32(D5)+4))
	D6 = 1
	*(*int32)(unsafe.Add(a, uint32(D5)+4)) = Xr + D6
	Xs = int32(*(*uint8)(unsafe.Add(a, uint32(ez+4))))
	D7 = c + Xs<<(uint(ku)%32)
	Xt = *(*int32)(unsafe.Add(a, uint32(D7)+4))
	*(*int32)(unsafe.Add(a, uint32(D7)+4)) = Xt + D6
	kv = D4 + ku
	if d&16777214 != kv {
		ez = ez + 8
		D4 = kv
		goto sC
	}
	if d&1 == 0 {
		goto rD
	}
	D8 = kv
	goto rC
rF:
	Et = 0
	goto rI
rJ:
	base.MemoryCopy(m, i, r, z)
	goto rK
rL:
	eB = i
	Ex = kz
sD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XA = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+1)))
	kA = 2
	Ey = c + XA<<(uint(kA)%32)
	XB = *(*int32)(unsafe.Add(a, uint32(Ey)+4))
	Ez = 1
	*(*int32)(unsafe.Add(a, uint32(Ey)+4)) = XB + Ez
	XC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+5))))
	EA = c + XC<<(uint(kA)%32)
	XD = *(*int32)(unsafe.Add(a, uint32(EA)+4))
	*(*int32)(unsafe.Add(a, uint32(EA)+4)) = XD + Ez
	kB = Ex + kA
	if d&16777214 != kB {
		eB = eB + 8
		Ex = kB
		goto sD
	}
	if d&1 == 0 {
		goto rN
	}
	EB = kB
	goto rM
rP:
	EX = 0
	goto rS
rT:
	base.MemoryCopy(m, i, r, z)
	goto rU
rV:
	eD = i
	E2 = kF
sE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+2)))
	kG = 2
	E3 = c + XK<<(uint(kG)%32)
	XL = *(*int32)(unsafe.Add(a, uint32(E3)+4))
	E4 = 1
	*(*int32)(unsafe.Add(a, uint32(E3)+4)) = XL + E4
	XM = int32(*(*uint8)(unsafe.Add(a, uint32(eD+6))))
	E5 = c + XM<<(uint(kG)%32)
	XN = *(*int32)(unsafe.Add(a, uint32(E5)+4))
	*(*int32)(unsafe.Add(a, uint32(E5)+4)) = XN + E4
	kH = E2 + kG
	if d&16777214 != kH {
		eD = eD + 8
		E2 = kH
		goto sE
	}
	if d&1 == 0 {
		goto rX
	}
	E6 = kH
	goto rW
rZ:
	Fs = 0
	goto r2
r3:
	base.MemoryCopy(m, i, r, z)
	goto r4
r5:
	eF = i
	Fx = kL
sF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XU = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+3)))
	kM = 2
	Fy = 512
	Fz = c + (XU<<(uint(kM)%32) ^ Fy)
	XV = *(*int32)(unsafe.Add(a, uint32(Fz)+4))
	FA = 1
	*(*int32)(unsafe.Add(a, uint32(Fz)+4)) = XV + FA
	XW = int32(*(*uint8)(unsafe.Add(a, uint32(eF+7))))
	FB = c + (XW<<(uint(kM)%32) ^ Fy)
	XX = *(*int32)(unsafe.Add(a, uint32(FB)+4))
	*(*int32)(unsafe.Add(a, uint32(FB)+4)) = XX + FA
	kN = Fx + kM
	if d&16777214 != kN {
		eF = eF + 8
		Fx = kN
		goto sF
	}
	if d&1 == 0 {
		goto r7
	}
	FC = kN
	goto r6
r9:
	F0 = 0
	goto sc
sd:
	base.MemoryCopy(m, i, r, z)
	goto se
sf:
	base.MemoryCopy(m, D1, i, z)
	goto sg
e9:
	OY = *(*int64)(unsafe.Add(a, uint32(f+40)))
	F5 = base.I32_wrap_i64(OY)
	if OY&-4294967296 != -523986010112 {
		goto sG
	}
	eH = 0
sH:
	kR = F5 + d<<2
	if eH != kR {
		goto sI
	}
sJ:
	goto a
sG:
	eH = F5
	goto sH
sI:
	F6 = 1
	m.StepsLeft = b - 1
	Fn594(m, eH, kR, base.I32_clz((kR-eH)>>2)<<(uint(F6)%32)^62, F6)
	a = m.M
	b = m.StepsLeft
	goto sJ
fa:
	Ga = -1
	goto fb
fc:
	Gc = 0
	X5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	X6 = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(X6+172)))
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)+112))
	X9 = *(*int32)(unsafe.Add(a, uint32(X8)+968))
	if X9 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn3511(m, X5+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto sK
	case 1:
		goto sL
	case 2:
		goto sM
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
sN:
	if kS == 0 {
		g = Gc
		goto b
	}
	v = kS
	goto fd
ce:
	goto sN
au:
	kS = 0
	goto ce
av:
	if eI != 0 {
		kS = eI
		goto ce
	}
	if l0 == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto au
sK:
	m.StepsLeft = b - 1
	Yc = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	eI = Yc
	goto av
sM:
	m.StepsLeft = b - 1
	Yb = Fn1064(m, Gc, O)
	a = m.M
	b = m.StepsLeft
	eI = Yb
	goto av
sL:
	m.StepsLeft = b - 1
	Ya = Fn1063(m, O, 1)
	a = m.M
	b = m.StepsLeft
	eI = Ya
	goto av
fe:
	eJ = p
	Gd = B
sO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yd = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	kT = 2
	Ge = c + Yd<<(uint(kT)%32)
	Ye = *(*int32)(unsafe.Add(a, uint32(Ge)+4))
	Gf = 1
	*(*int32)(unsafe.Add(a, uint32(Ge)+4)) = Ye + Gf
	Yf = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+4))))
	Gg = c + Yf<<(uint(kT)%32)
	Yg = *(*int32)(unsafe.Add(a, uint32(Gg)+4))
	*(*int32)(unsafe.Add(a, uint32(Gg)+4)) = Yg + Gf
	kU = Gd + kT
	if d&16777214 != kU {
		eJ = eJ + 8
		Gd = kU
		goto sO
	}
	if d&1 == 0 {
		goto fg
	}
	Gh = kU
	goto ff
fi:
	GC = 0
	goto fl
fm:
	base.MemoryCopy(m, p, v, O)
	goto fn
fo:
	eM = p
	GH = kY
sP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yn = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+1)))
	kZ = 2
	GI = c + Yn<<(uint(kZ)%32)
	Yo = *(*int32)(unsafe.Add(a, uint32(GI)+4))
	GJ = 1
	*(*int32)(unsafe.Add(a, uint32(GI)+4)) = Yo + GJ
	Yp = int32(*(*uint8)(unsafe.Add(a, uint32(eM+5))))
	GK = c + Yp<<(uint(kZ)%32)
	Yq = *(*int32)(unsafe.Add(a, uint32(GK)+4))
	*(*int32)(unsafe.Add(a, uint32(GK)+4)) = Yq + GJ
	k0 = GH + kZ
	if d&16777214 != k0 {
		eM = eM + 8
		GH = k0
		goto sP
	}
	if d&1 == 0 {
		goto fq
	}
	GL = k0
	goto fp
fs:
	G9 = 0
	goto fv
fw:
	base.MemoryCopy(m, p, v, O)
	goto fx
fy:
	eO = p
	He = k4
sQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+2)))
	k5 = 2
	Hf = c + Yx<<(uint(k5)%32)
	Yy = *(*int32)(unsafe.Add(a, uint32(Hf)+4))
	Hg = 1
	*(*int32)(unsafe.Add(a, uint32(Hf)+4)) = Yy + Hg
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(eO+6))))
	Hh = c + Yz<<(uint(k5)%32)
	YA = *(*int32)(unsafe.Add(a, uint32(Hh)+4))
	*(*int32)(unsafe.Add(a, uint32(Hh)+4)) = YA + Hg
	k6 = He + k5
	if d&16777214 != k6 {
		eO = eO + 8
		He = k6
		goto sQ
	}
	if d&1 == 0 {
		goto fA
	}
	Hi = k6
	goto fz
fC:
	HE = 0
	goto fF
fG:
	base.MemoryCopy(m, p, v, O)
	goto fH
fI:
	eQ = p
	HJ = la
sR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YH = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+3)))
	lb = 2
	HK = 512
	HL = c + (YH<<(uint(lb)%32) ^ HK)
	YI = *(*int32)(unsafe.Add(a, uint32(HL)+4))
	HM = 1
	*(*int32)(unsafe.Add(a, uint32(HL)+4)) = YI + HM
	YJ = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+7))))
	HN = c + (YJ<<(uint(lb)%32) ^ HK)
	YK = *(*int32)(unsafe.Add(a, uint32(HN)+4))
	*(*int32)(unsafe.Add(a, uint32(HN)+4)) = YK + HM
	lc = HJ + lb
	if d&16777214 != lc {
		eQ = eQ + 8
		HJ = lc
		goto sR
	}
	if d&1 == 0 {
		goto fK
	}
	HO = lc
	goto fJ
fM:
	Ic = 0
	goto fP
fQ:
	base.MemoryCopy(m, p, v, O)
	goto fR
sS:
	l = d << 1
	if uint32(d) <= 64 {
		goto sT
	}
	Kd = 1
	Ke = 0
	if l == Ke {
		cw = Ke
		goto cf
	}
	O2 = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(Kd)
	Kf = base.I32_wrap_i64(O2)
	if uint32(l|Kd) < 65536 {
		cw = Kf
		goto cf
	}
	if base.I32_wrap_i64(int64(uint64(O2)>>32)) != 0 {
		goto sU
	}
	Kg = Kf
sV:
	cw = Kg
cf:
	m.StepsLeft = b - 1
	cx = Fn1061(m, cw)
	a = m.M
	b = m.StepsLeft
	if cx == 0 {
		goto cg
	}
	ZK = int32(*(*uint8)(unsafe.Add(a, uint32(cx-4))))
	Kh = 0
	if base.B2i32(ZK&3 == Kh)|base.B2i32(cw == Kh) != 0 {
		goto cg
	}
	base.MemoryFill(m, cx, int32(0), cw)
cg:
	if cx == 0 {
		goto sW
	}
	P = cx
sX:
	Kj = *(*int32)(unsafe.Add(a, uint32(f+40)))
	m.StepsLeft = b - 1
	Kk = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if Kk == 0 {
		goto sY
	}
	D = Kk
sZ:
	Kl = 0
	fe = base.B2i32(l == Kl)
	if fe == Kl {
		goto s0
	}
s1:
	base.MemoryFill(m, c, int32(0), int32(1028))
	ff = d - 1
	if ff != 0 {
		goto s2
	}
	Kq = s
s3:
	Kr = 1
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(D+Kq<<(uint(Kr)%32)))))
	Ks = c + Z5<<2
	Z6 = *(*int32)(unsafe.Add(a, uint32(Ks)+4))
	*(*int32)(unsafe.Add(a, uint32(Ks)+4)) = Z6 + Kr
s4:
	Kt = 0
	lS = 4
s5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = lS + c
	Z7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	Ku = Z7 + Kt
	*(*int32)(unsafe.Add(a, uint32(cy))) = Ku
	Kv = cy + 4
	Z8 = *(*int32)(unsafe.Add(a, uint32(Kv)))
	Kw = Z8 + Ku
	*(*int32)(unsafe.Add(a, uint32(Kv))) = Kw
	Kx = cy + 8
	Z9 = *(*int32)(unsafe.Add(a, uint32(Kx)))
	Ky = Z9 + Kw
	*(*int32)(unsafe.Add(a, uint32(Kx))) = Ky
	Kz = cy + 12
	aaa = *(*int32)(unsafe.Add(a, uint32(Kz)))
	KA = aaa + Ky
	*(*int32)(unsafe.Add(a, uint32(Kz))) = KA
	KB = lS + 16
	if KB != 1028 {
		Kt = KA
		lS = KB
		goto s5
	}
	if ff == 0 {
		goto s6
	}
	fi = D
	KC = 0
s7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KD = int32(*(*uint16)(unsafe.Add(a, uint32(fi))))
	KE = 255
	fj = 2
	KF = c + KD&KE<<(uint(fj)%32)
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	fk = 1
	*(*uint16)(unsafe.Add(a, uint32(P+KG<<(uint(fk)%32)))) = uint16(KD)
	*(*int32)(unsafe.Add(a, uint32(KF))) = KG + fk
	KH = int32(*(*uint16)(unsafe.Add(a, uint32(fi+fj))))
	KI = c + KH&KE<<(uint(fj)%32)
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KI))) = KJ + fk
	*(*uint16)(unsafe.Add(a, uint32(P+KJ<<(uint(fk)%32)))) = uint16(KH)
	lT = KC + fj
	if d&131070 != lT {
		fi = fi + 4
		KC = lT
		goto s7
	}
	if d&1 == 0 {
		goto s8
	}
	KK = lT
s9:
	lU = 1
	KL = int32(*(*uint16)(unsafe.Add(a, uint32(D+KK<<(uint(lU)%32)))))
	KM = c + KL&255<<2
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	*(*int32)(unsafe.Add(a, uint32(KM))) = KN + lU
	*(*uint16)(unsafe.Add(a, uint32(P+KN<<(uint(lU)%32)))) = uint16(KL)
s8:
	if fe == 0 {
		goto ta
	}
tb:
	lV = 0
	base.MemoryFill(m, c, lV, int32(1028))
	if ff != 0 {
		goto tc
	}
	KS = lV
td:
	KT = 1
	aaf = int32(*(*uint8)(unsafe.Add(a, uint32(D+KS<<(uint(KT)%32))+1)))
	KU = c + aaf<<2
	aag = *(*int32)(unsafe.Add(a, uint32(KU)+4))
	*(*int32)(unsafe.Add(a, uint32(KU)+4)) = aag + KT
te:
	KV = 0
	KW = KV
	lY = KV
tf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = lY + (c | 4)
	aah = *(*int32)(unsafe.Add(a, uint32(cz)))
	KX = aah + KW
	*(*int32)(unsafe.Add(a, uint32(cz))) = KX
	KY = cz + 4
	aai = *(*int32)(unsafe.Add(a, uint32(KY)))
	KZ = aai + KX
	*(*int32)(unsafe.Add(a, uint32(KY))) = KZ
	K0 = cz + 8
	aaj = *(*int32)(unsafe.Add(a, uint32(K0)))
	K1 = aaj + KZ
	*(*int32)(unsafe.Add(a, uint32(K0))) = K1
	K2 = cz + 12
	aak = *(*int32)(unsafe.Add(a, uint32(K2)))
	K3 = aak + K1
	*(*int32)(unsafe.Add(a, uint32(K2))) = K3
	K4 = lY + 16
	if K4 != 1024 {
		KW = K3
		lY = K4
		goto tf
	}
	if ff == 0 {
		goto tg
	}
	fm = D
	K5 = 0
th:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K6 = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	K7 = 6
	K8 = 1020
	K9 = c + int32(uint32(K6)>>(uint(K7)%32))&K8
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	fn = 1
	*(*uint16)(unsafe.Add(a, uint32(P+La<<(uint(fn)%32)))) = uint16(K6)
	*(*int32)(unsafe.Add(a, uint32(K9))) = La + fn
	Lb = 2
	Lc = int32(*(*uint16)(unsafe.Add(a, uint32(fm+Lb))))
	Ld = c + int32(uint32(Lc)>>(uint(K7)%32))&K8
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)))
	*(*int32)(unsafe.Add(a, uint32(Ld))) = Le + fn
	*(*uint16)(unsafe.Add(a, uint32(P+Le<<(uint(fn)%32)))) = uint16(Lc)
	lZ = K5 + Lb
	if d&131070 != lZ {
		fm = fm + 4
		K5 = lZ
		goto th
	}
	if d&1 == 0 {
		goto ti
	}
	Lf = lZ
tj:
	l3 = 1
	Lg = int32(*(*uint16)(unsafe.Add(a, uint32(D+Lf<<(uint(l3)%32)))))
	Lh = c + int32(uint32(Lg)>>6)&1020
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)))
	*(*int32)(unsafe.Add(a, uint32(Lh))) = Li + l3
	*(*uint16)(unsafe.Add(a, uint32(P+Li<<(uint(l3)%32)))) = uint16(Lg)
ti:
	if fe == 0 {
		goto tk
	}
tl:
	if fe == 0 {
		goto tm
	}
tn:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
eH:
	if uint32(d) < 129024 {
		goto sS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4
	Ii = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | Ii
	Ij = 3
	m.StepsLeft = b - 1
	Ik = Fn11042(m, c, 65536, 2, Ij, Ij, 268435455, 4, Ii)
	a = m.M
	b = m.StepsLeft
	if Ik != 0 {
		goto to
	}
tp:
	IF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if IF != 4 {
		goto tq
	}
tr:
	if Ik != 0 {
		goto a
	}
	g = 0
	goto b
ts:
	bj = Iq
	bk = li
	goto h
to:
	YT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	YU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = YT + YU<<2
	Il = eS + 262144
	Im = eS + 4
	if uint32(Im) < uint32(Il) {
		goto tt
	}
	In = Im
tu:
	Io = (In+(eS^-1))&-4 + 4
	if Io != 0 {
		goto tv
	}
tw:
	YV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = YV + 65536
	lg = *(*int32)(unsafe.Add(a, uint32(f+40)))
	lh = lg
	Ip = d
tx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	li = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	if uint32(Iq) <= uint32(li) {
		goto ts
	}
	YW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ir = 2
	Is = YW + li<<(uint(Ir)%32)
	YX = *(*int32)(unsafe.Add(a, uint32(Is)))
	It = 1
	*(*int32)(unsafe.Add(a, uint32(Is))) = YX + It
	Iu = Ip - It
	if Iu != 0 {
		lh = lh + Ir
		Ip = Iu
		goto tx
	}
	Iv = 65535
	eT = 0
ty:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Iw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ix = Iv
tz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = Ix + 1
	lj = ay & 65535
	if uint32(Iw) <= uint32(lj) {
		goto tA
	}
	cq = *(*int32)(unsafe.Add(a, uint32(YY+lj<<2)))
	if cq == 0 {
		Ix = ay
		goto tz
	}
	lk = cq & 3
	if lk == 0 {
		goto tB
	}
	Iy = lk
	ll = lg + eT<<1
tC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(ll))) = uint16(ay)
	Iz = Iy - 1
	if Iz != 0 {
		Iy = Iz
		ll = ll + 2
		goto tC
	}
	eU = lk + eT
	IA = cq & -4
tD:
	if uint32(cq) < 4 {
		ln = eU
		goto tE
	}
	IB = eU
	bg = lg + eU<<1
	IC = IA
tF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(bg+6))) = uint16(ay)
	lm = 4
	*(*uint16)(unsafe.Add(a, uint32(bg+lm))) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(bg+2))) = uint16(ay)
	ID = IB + lm
	IE = IC - lm
	if IE != 0 {
		IB = ID
		bg = bg + 8
		IC = IE
		goto tF
	}
	ln = ID
tE:
	if uint32(ln) < uint32(d) {
		Iv = ay
		eT = ln
		goto ty
	}
	goto tp
tt:
	In = Il
	goto tu
tv:
	base.MemoryFill(m, eS, int32(0), Io)
	goto tw
tA:
	YZ = m.G0
	eV = YZ - 16
	m.G0 = eV
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = Iw
	*(*int32)(unsafe.Add(a, uint32(eV))) = lj
	m.StepsLeft = b - 1
	Y0 = Fn10873(m, 8584077, eV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Y0
	base.Wasm_trap_unreachable()
	for {
	}
tB:
	eU = eT
	IA = cq
	goto tD
tq:
	m.StepsLeft = b - 1
	Fn1062(m, IF)
	a = m.M
	b = m.StepsLeft
	goto tr
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4
	IG = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | IG
	IH = 3
	m.StepsLeft = b - 1
	II = Fn11042(m, c, 65536, 2, IH, IH, 268435455, 4, IG)
	a = m.M
	b = m.StepsLeft
	if II != 0 {
		goto tG
	}
tH:
	I3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I3 != 4 {
		goto tI
	}
tJ:
	if II != 0 {
		goto a
	}
	g = 0
	goto b
tK:
	bj = IO
	bk = lq
	goto h
tG:
	Y1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eW = Y1 + Y2<<2
	IJ = eW + 262144
	IK = eW + 4
	if uint32(IK) < uint32(IJ) {
		goto tL
	}
	IL = IK
tM:
	IM = (IL+(eW^-1))&-4 + 4
	if IM != 0 {
		goto tN
	}
tO:
	Y3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y3 + 65536
	lo = *(*int32)(unsafe.Add(a, uint32(f+40)))
	lp = lo
	IN = d
tP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(lp))))
	if uint32(IO) <= uint32(lq) {
		goto tK
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	IP = 2
	IQ = Y4 + lq<<(uint(IP)%32)
	Y5 = *(*int32)(unsafe.Add(a, uint32(IQ)))
	IR = 1
	*(*int32)(unsafe.Add(a, uint32(IQ))) = Y5 + IR
	IS = IN - IR
	if IS != 0 {
		lp = lp + IP
		IN = IS
		goto tP
	}
	IT = 65535
	eX = 0
tQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	IU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	IV = IT
tR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = IV + 1
	lr = az & 65535
	if uint32(IU) <= uint32(lr) {
		goto tS
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y6+lr<<2)))
	if cr == 0 {
		IV = az
		goto tR
	}
	ls = cr & 3
	if ls == 0 {
		goto tT
	}
	IW = ls
	lt = lo + eX<<1
tU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(lt))) = uint16(az)
	IX = IW - 1
	if IX != 0 {
		IW = IX
		lt = lt + 2
		goto tU
	}
	eY = ls + eX
	IY = cr & -4
tV:
	if uint32(cr) < 4 {
		lv = eY
		goto tW
	}
	IZ = eY
	bh = lo + eY<<1
	I0 = IY
tX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(az)
	*(*uint16)(unsafe.Add(a, uint32(bh+6))) = uint16(az)
	lu = 4
	*(*uint16)(unsafe.Add(a, uint32(bh+lu))) = uint16(az)
	*(*uint16)(unsafe.Add(a, uint32(bh+2))) = uint16(az)
	I1 = IZ + lu
	I2 = I0 - lu
	if I2 != 0 {
		IZ = I1
		bh = bh + 8
		I0 = I2
		goto tX
	}
	lv = I1
tW:
	if uint32(lv) < uint32(d) {
		IT = az
		eX = lv
		goto tQ
	}
	goto tH
tL:
	IL = IJ
	goto tM
tN:
	base.MemoryFill(m, eW, int32(0), IM)
	goto tO
tS:
	Y7 = m.G0
	eZ = Y7 - 16
	m.G0 = eZ
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = IU
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lr
	m.StepsLeft = b - 1
	Y8 = Fn10873(m, 8584077, eZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Y8
	base.Wasm_trap_unreachable()
	for {
	}
tT:
	eY = eX
	IY = cr
	goto tV
tI:
	m.StepsLeft = b - 1
	Fn1062(m, I3)
	a = m.M
	b = m.StepsLeft
	goto tJ
eJ:
	O0 = *(*int64)(unsafe.Add(a, uint32(f+40)))
	I4 = base.I32_wrap_i64(O0)
	if O0&-4294967296 != -523986010112 {
		goto tY
	}
	e0 = 0
tZ:
	lw = I4 + d<<1
	if e0 != lw {
		goto t0
	}
t1:
	goto a
tY:
	e0 = I4
	goto tZ
t0:
	lx = 1
	m.StepsLeft = b - 1
	Fn591(m, e0, lw, base.I32_clz((lw-e0)>>(uint(lx)%32))<<(uint(lx)%32)^62, lx)
	a = m.M
	b = m.StepsLeft
	goto t1
eK:
	I7 = -1
	goto eL
eM:
	I9 = 0
	Za = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Zb = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Zb+172)))
	Zd = *(*int32)(unsafe.Add(a, uint32(Zc)+112))
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)+968))
	if Ze != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn3511(m, Za+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto t2
	case 1:
		goto t3
	case 2:
		goto t4
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
t5:
	if lz == 0 {
		g = I9
		goto b
	}
	U = lz
	goto eN
ch:
	goto t5
aw:
	lz = 0
	goto ch
ax:
	if e1 != 0 {
		lz = e1
		goto ch
	}
	if l0 == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aw
t2:
	m.StepsLeft = b - 1
	Zh = Fn1061(m, ae)
	a = m.M
	b = m.StepsLeft
	e1 = Zh
	goto ax
t4:
	m.StepsLeft = b - 1
	Zg = Fn1064(m, I9, ae)
	a = m.M
	b = m.StepsLeft
	e1 = Zg
	goto ax
t3:
	m.StepsLeft = b - 1
	Zf = Fn1063(m, ae, 1)
	a = m.M
	b = m.StepsLeft
	e1 = Zf
	goto ax
eO:
	e3 = V
	Ja = s
t6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zi = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	e4 = 2
	Jb = c + Zi<<(uint(e4)%32)
	Zj = *(*int32)(unsafe.Add(a, uint32(Jb)+4))
	Jc = 1
	*(*int32)(unsafe.Add(a, uint32(Jb)+4)) = Zj + Jc
	Zk = int32(*(*uint8)(unsafe.Add(a, uint32(e3+e4))))
	Jd = c + Zk<<(uint(e4)%32)
	Zl = *(*int32)(unsafe.Add(a, uint32(Jd)+4))
	*(*int32)(unsafe.Add(a, uint32(Jd)+4)) = Zl + Jc
	lA = Ja + e4
	if d&131070 != lA {
		e3 = e3 + 4
		Ja = lA
		goto t6
	}
	if d&1 == 0 {
		goto eQ
	}
	Je = lA
	goto eP
eS:
	Jy = 0
	goto eV
eW:
	base.MemoryCopy(m, V, U, ae)
	goto eX
eY:
	e8 = V
	JE = lE
t7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zs = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+1)))
	lF = 2
	JF = c + Zs<<(uint(lF)%32)
	Zt = *(*int32)(unsafe.Add(a, uint32(JF)+4))
	JG = 1
	*(*int32)(unsafe.Add(a, uint32(JF)+4)) = Zt + JG
	Zu = int32(*(*uint8)(unsafe.Add(a, uint32(e8+3))))
	JH = c + Zu<<(uint(lF)%32)
	Zv = *(*int32)(unsafe.Add(a, uint32(JH)+4))
	*(*int32)(unsafe.Add(a, uint32(JH)+4)) = Zv + JG
	lG = JE + lF
	if d&131070 != lG {
		e8 = e8 + 4
		JE = lG
		goto t7
	}
	if d&1 == 0 {
		goto e0
	}
	JI = lG
	goto eZ
e2:
	J5 = 0
	goto e5
e6:
	base.MemoryCopy(m, V, U, ae)
	goto e7
sT:
	m.StepsLeft = b - 1
	J9 = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if J9 == 0 {
		goto t8
	}
	aA = J9
t9:
	Ka = *(*int32)(unsafe.Add(a, uint32(f+40)))
	Kb = 0
	Kc = base.B2i32(l == Kb)
	if Kc == Kb {
		goto ua
	}
ub:
	lM = aA + d<<1
	if aA != lM {
		goto uc
	}
ud:
	if Kc == 0 {
		goto ue
	}
uf:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto a
t8:
	lK = 0
	ZC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD+172)))
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)+112))
	ZG = *(*int32)(unsafe.Add(a, uint32(ZF)+968))
	if ZG != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn3511(m, ZC+832)
	a = m.M
	b = m.StepsLeft
	switch lK {
	case 0:
		goto ug
	case 1:
		goto uh
	case 2:
		goto ui
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
uj:
	if lL == 0 {
		g = lK
		goto b
	}
	aA = lL
	goto t9
ci:
	goto uj
ay:
	lL = 0
	goto ci
az:
	if fb != 0 {
		lL = fb
		goto ci
	}
	if l0 == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ay
ug:
	m.StepsLeft = b - 1
	ZJ = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	fb = ZJ
	goto az
ui:
	m.StepsLeft = b - 1
	ZI = Fn1064(m, lK, l)
	a = m.M
	b = m.StepsLeft
	fb = ZI
	goto az
uh:
	m.StepsLeft = b - 1
	ZH = Fn1063(m, l, 1)
	a = m.M
	b = m.StepsLeft
	fb = ZH
	goto az
ua:
	base.MemoryCopy(m, aA, Ka, l)
	goto ub
uc:
	lN = 1
	m.StepsLeft = b - 1
	Fn591(m, aA, lM, base.I32_clz((lM-aA)>>(uint(lN)%32))<<(uint(lN)%32)^62, lN)
	a = m.M
	b = m.StepsLeft
	goto ud
ue:
	base.MemoryCopy(m, Ka, aA, l)
	goto uf
sU:
	Kg = -1
	goto sV
sW:
	Ki = 0
	ZL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ZM = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(ZM+172)))
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+112))
	ZP = *(*int32)(unsafe.Add(a, uint32(ZO)+968))
	if ZP != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn3511(m, ZL+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto uk
	case 1:
		goto ul
	case 2:
		goto um
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
un:
	if lO == 0 {
		g = Ki
		goto b
	}
	P = lO
	goto sX
cj:
	goto un
aA:
	lO = 0
	goto cj
aB:
	if fc != 0 {
		lO = fc
		goto cj
	}
	if l0 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aA
uk:
	m.StepsLeft = b - 1
	ZS = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	fc = ZS
	goto aB
um:
	m.StepsLeft = b - 1
	ZR = Fn1064(m, Ki, l)
	a = m.M
	b = m.StepsLeft
	fc = ZR
	goto aB
ul:
	m.StepsLeft = b - 1
	ZQ = Fn1063(m, l, 1)
	a = m.M
	b = m.StepsLeft
	fc = ZQ
	goto aB
uo:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	g = lP
	goto b
sY:
	lP = 0
	ZT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ZU = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU+172)))
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)+112))
	ZX = *(*int32)(unsafe.Add(a, uint32(ZW)+968))
	if ZX != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn3511(m, ZT+832)
	a = m.M
	b = m.StepsLeft
	switch lP {
	case 0:
		goto up
	case 1:
		goto uq
	case 2:
		goto ur
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
us:
	if lQ == 0 {
		goto uo
	}
	D = lQ
	goto sZ
ck:
	goto us
aC:
	lQ = 0
	goto ck
aD:
	if fd != 0 {
		lQ = fd
		goto ck
	}
	if l0 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aC
up:
	m.StepsLeft = b - 1
	Z0 = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	fd = Z0
	goto aD
ur:
	m.StepsLeft = b - 1
	ZZ = Fn1064(m, lP, l)
	a = m.M
	b = m.StepsLeft
	fd = ZZ
	goto aD
uq:
	m.StepsLeft = b - 1
	ZY = Fn1063(m, l, 1)
	a = m.M
	b = m.StepsLeft
	fd = ZY
	goto aD
s0:
	base.MemoryCopy(m, D, Kj, l)
	goto s1
s2:
	fg = D
	Km = s
ut:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z1 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	fh = 2
	Kn = c + Z1<<(uint(fh)%32)
	Z2 = *(*int32)(unsafe.Add(a, uint32(Kn)+4))
	Ko = 1
	*(*int32)(unsafe.Add(a, uint32(Kn)+4)) = Z2 + Ko
	Z3 = int32(*(*uint8)(unsafe.Add(a, uint32(fg+fh))))
	Kp = c + Z3<<(uint(fh)%32)
	Z4 = *(*int32)(unsafe.Add(a, uint32(Kp)+4))
	*(*int32)(unsafe.Add(a, uint32(Kp)+4)) = Z4 + Ko
	lR = Km + fh
	if d&131070 != lR {
		fg = fg + 4
		Km = lR
		goto ut
	}
	if d&1 == 0 {
		goto s4
	}
	Kq = lR
	goto s3
s6:
	KK = 0
	goto s9
ta:
	base.MemoryCopy(m, D, P, l)
	goto tb
tc:
	fl = D
	KO = lV
uu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aab = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+1)))
	lW = 2
	KP = c + aab<<(uint(lW)%32)
	aac = *(*int32)(unsafe.Add(a, uint32(KP)+4))
	KQ = 1
	*(*int32)(unsafe.Add(a, uint32(KP)+4)) = aac + KQ
	aad = int32(*(*uint8)(unsafe.Add(a, uint32(fl+3))))
	KR = c + aad<<(uint(lW)%32)
	aae = *(*int32)(unsafe.Add(a, uint32(KR)+4))
	*(*int32)(unsafe.Add(a, uint32(KR)+4)) = aae + KQ
	lX = KO + lW
	if d&131070 != lX {
		fl = fl + 4
		KO = lX
		goto uu
	}
	if d&1 == 0 {
		goto te
	}
	KS = lX
	goto td
tg:
	Lf = 0
	goto tj
tk:
	base.MemoryCopy(m, D, P, l)
	goto tl
tm:
	base.MemoryCopy(m, Kj, D, l)
	goto tn
eh:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4
	Lj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | Lj
	Lk = 3
	m.StepsLeft = b - 1
	Ll = Fn11042(m, c, 65536, 2, Lk, Lk, 268435455, 4, Lj)
	a = m.M
	b = m.StepsLeft
	if Ll != 0 {
		goto uv
	}
uw:
	LF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if LF != 4 {
		goto ux
	}
uy:
	if Ll != 0 {
		goto a
	}
	g = 0
	goto b
uz:
	bj = Lr
	bk = l6
	goto h
uv:
	aal = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aam = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fo = aal + aam<<2
	Lm = fo + 262144
	Ln = fo + 4
	if uint32(Ln) < uint32(Lm) {
		goto uA
	}
	Lo = Ln
uB:
	Lp = (Lo+(fo^-1))&-4 + 4
	if Lp != 0 {
		goto uC
	}
uD:
	aan = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aan + 65536
	l4 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	l5 = l4
	Lq = d
uE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aao = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	l6 = aao ^ 32768
	if uint32(Lr) <= uint32(l6) {
		goto uz
	}
	aap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ls = 2
	Lt = aap + l6<<(uint(Ls)%32)
	aaq = *(*int32)(unsafe.Add(a, uint32(Lt)))
	Lu = 1
	*(*int32)(unsafe.Add(a, uint32(Lt))) = aaq + Lu
	Lv = Lq - Lu
	if Lv != 0 {
		l5 = l5 + Ls
		Lq = Lv
		goto uE
	}
	Lw = 65535
	fp = B
uF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Lx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l7 = Lw
uG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = l7 + 1
	l9 = l8 & 65535
	if uint32(Lx) <= uint32(l9) {
		fY = Lx
		fZ = l9
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aar+l9<<2)))
	if cA == 0 {
		l7 = l8
		goto uG
	}
	cB = l7 - 32767
	ma = cA & 3
	if ma == 0 {
		goto uH
	}
	mb = l4 + fp<<1
	Ly = ma
uI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(mb))) = uint16(cB)
	Lz = Ly - 1
	if Lz != 0 {
		mb = mb + 2
		Ly = Lz
		goto uI
	}
	LA = cA & -4
	fq = ma + fp
uJ:
	if 4 <= uint32(cA) {
		goto uK
	}
	md = fq
uL:
	if uint32(md) < uint32(d) {
		Lw = l8
		fp = md
		goto uF
	}
	goto uw
uA:
	Lo = Lm
	goto uB
uC:
	base.MemoryFill(m, fo, int32(0), Lp)
	goto uD
uH:
	LA = cA
	fq = fp
	goto uJ
uK:
	bi = l4 + fq<<1
	LB = LA
	LC = fq
uM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(cB)
	*(*uint16)(unsafe.Add(a, uint32(bi+6))) = uint16(cB)
	mc = 4
	*(*uint16)(unsafe.Add(a, uint32(bi+mc))) = uint16(cB)
	*(*uint16)(unsafe.Add(a, uint32(bi+2))) = uint16(cB)
	LD = LC + mc
	LE = LB - mc
	if LE != 0 {
		bi = bi + 8
		LB = LE
		LC = LD
		goto uM
	}
	md = LD
	goto uL
ux:
	m.StepsLeft = b - 1
	Fn1062(m, LF)
	a = m.M
	b = m.StepsLeft
	goto uy
ei:
	O3 = *(*int64)(unsafe.Add(a, uint32(f+40)))
	LG = base.I32_wrap_i64(O3)
	if O3&-4294967296 != -523986010112 {
		goto uN
	}
	fr = 0
uO:
	me = LG + d<<1
	if fr != me {
		goto uP
	}
uQ:
	goto a
uN:
	fr = LG
	goto uO
uP:
	mf = 1
	m.StepsLeft = b - 1
	Fn588(m, fr, me, base.I32_clz((me-fr)>>(uint(mf)%32))<<(uint(mf)%32)^62, mf)
	a = m.M
	b = m.StepsLeft
	goto uQ
ej:
	LJ = -1
	goto ek
el:
	LL = 0
	aat = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aau = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(aau+172)))
	aaw = *(*int32)(unsafe.Add(a, uint32(aav)+112))
	aax = *(*int32)(unsafe.Add(a, uint32(aaw)+968))
	if aax != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn3511(m, aat+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto uR
	case 1:
		goto uS
	case 2:
		goto uT
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
uU:
	if mh == 0 {
		g = LL
		goto b
	}
	W = mh
	goto em
cl:
	goto uU
aE:
	mh = 0
	goto cl
aF:
	if fs != 0 {
		mh = fs
		goto cl
	}
	if l0 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aE
uR:
	m.StepsLeft = b - 1
	aaA = Fn1061(m, af)
	a = m.M
	b = m.StepsLeft
	fs = aaA
	goto aF
uT:
	m.StepsLeft = b - 1
	aaz = Fn1064(m, LL, af)
	a = m.M
	b = m.StepsLeft
	fs = aaz
	goto aF
uS:
	m.StepsLeft = b - 1
	aay = Fn1063(m, af, 1)
	a = m.M
	b = m.StepsLeft
	fs = aay
	goto aF
en:
	fu = X
	LM = s
uV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaB = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	fv = 2
	LN = c + aaB<<(uint(fv)%32)
	aaC = *(*int32)(unsafe.Add(a, uint32(LN)+4))
	LO = 1
	*(*int32)(unsafe.Add(a, uint32(LN)+4)) = aaC + LO
	aaD = int32(*(*uint8)(unsafe.Add(a, uint32(fu+fv))))
	LP = c + aaD<<(uint(fv)%32)
	aaE = *(*int32)(unsafe.Add(a, uint32(LP)+4))
	*(*int32)(unsafe.Add(a, uint32(LP)+4)) = aaE + LO
	mi = LM + fv
	if d&131070 != mi {
		fu = fu + 4
		LM = mi
		goto uV
	}
	if d&1 == 0 {
		goto ep
	}
	LQ = mi
	goto eo
er:
	Mg = 0
	goto eu
ev:
	base.MemoryCopy(m, X, W, af)
	goto ew
ex:
	fz = X
	Mm = mm
uW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaL = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+1)))
	Mn = 128
	mn = 2
	Mo = c + (aaL^Mn)<<(uint(mn)%32)
	aaM = *(*int32)(unsafe.Add(a, uint32(Mo)+4))
	Mp = 1
	*(*int32)(unsafe.Add(a, uint32(Mo)+4)) = aaM + Mp
	aaN = int32(*(*uint8)(unsafe.Add(a, uint32(fz+3))))
	Mq = c + (aaN^Mn)<<(uint(mn)%32)
	aaO = *(*int32)(unsafe.Add(a, uint32(Mq)+4))
	*(*int32)(unsafe.Add(a, uint32(Mq)+4)) = aaO + Mp
	mo = Mm + mn
	if d&131070 != mo {
		fz = fz + 4
		Mm = mo
		goto uW
	}
	if d&1 == 0 {
		goto ez
	}
	Mr = mo
	goto ey
eB:
	MP = 0
	goto eE
eF:
	base.MemoryCopy(m, X, W, af)
	goto eG
dL:
	m.StepsLeft = b - 1
	MT = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if MT == 0 {
		goto uX
	}
	aB = MT
uY:
	MU = *(*int32)(unsafe.Add(a, uint32(f+40)))
	MV = 0
	MW = base.B2i32(n == MV)
	if MW == MV {
		goto uZ
	}
u0:
	mu = aB + d<<1
	if aB != mu {
		goto u1
	}
u2:
	if MW == 0 {
		goto u3
	}
u4:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto a
uX:
	ms = 0
	aaV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW+172)))
	aaY = *(*int32)(unsafe.Add(a, uint32(aaX)+112))
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+968))
	if aaZ != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn3511(m, aaV+832)
	a = m.M
	b = m.StepsLeft
	switch ms {
	case 0:
		goto u5
	case 1:
		goto u6
	case 2:
		goto u7
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u8:
	if mt == 0 {
		g = ms
		goto b
	}
	aB = mt
	goto uY
cm:
	goto u8
aG:
	mt = 0
	goto cm
aH:
	if fC != 0 {
		mt = fC
		goto cm
	}
	if l0 == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aG
u5:
	m.StepsLeft = b - 1
	aa2 = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	fC = aa2
	goto aH
u7:
	m.StepsLeft = b - 1
	aa1 = Fn1064(m, ms, n)
	a = m.M
	b = m.StepsLeft
	fC = aa1
	goto aH
u6:
	m.StepsLeft = b - 1
	aa0 = Fn1063(m, n, 1)
	a = m.M
	b = m.StepsLeft
	fC = aa0
	goto aH
uZ:
	base.MemoryCopy(m, aB, MU, n)
	goto u0
u1:
	mv = 1
	m.StepsLeft = b - 1
	Fn588(m, aB, mu, base.I32_clz((mu-aB)>>(uint(mv)%32))<<(uint(mv)%32)^62, mv)
	a = m.M
	b = m.StepsLeft
	goto u2
u3:
	base.MemoryCopy(m, MU, aB, n)
	goto u4
dM:
	M0 = -1
	goto dN
dO:
	M2 = 0
	aa4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aa5 = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(aa5+172)))
	aa7 = *(*int32)(unsafe.Add(a, uint32(aa6)+112))
	aa8 = *(*int32)(unsafe.Add(a, uint32(aa7)+968))
	if aa8 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn3511(m, aa4+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto u9
	case 1:
		goto va
	case 2:
		goto vb
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
vc:
	if mw == 0 {
		g = M2
		goto b
	}
	Q = mw
	goto dP
cn:
	goto vc
aI:
	mw = 0
	goto cn
aJ:
	if fD != 0 {
		mw = fD
		goto cn
	}
	if l0 == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aI
u9:
	m.StepsLeft = b - 1
	abb = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	fD = abb
	goto aJ
vb:
	m.StepsLeft = b - 1
	aba = Fn1064(m, M2, n)
	a = m.M
	b = m.StepsLeft
	fD = aba
	goto aJ
va:
	m.StepsLeft = b - 1
	aa9 = Fn1063(m, n, 1)
	a = m.M
	b = m.StepsLeft
	fD = aa9
	goto aJ
vd:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	g = mx
	goto b
dQ:
	mx = 0
	abc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	abd = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(abd+172)))
	abf = *(*int32)(unsafe.Add(a, uint32(abe)+112))
	abg = *(*int32)(unsafe.Add(a, uint32(abf)+968))
	if abg != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn3511(m, abc+832)
	a = m.M
	b = m.StepsLeft
	switch mx {
	case 0:
		goto ve
	case 1:
		goto vf
	case 2:
		goto vg
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
vh:
	if my == 0 {
		goto vd
	}
	E = my
	goto dR
co:
	goto vh
aK:
	my = 0
	goto co
aL:
	if fE != 0 {
		my = fE
		goto co
	}
	if l0 == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aK
ve:
	m.StepsLeft = b - 1
	abj = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	fE = abj
	goto aL
vg:
	m.StepsLeft = b - 1
	abi = Fn1064(m, mx, n)
	a = m.M
	b = m.StepsLeft
	fE = abi
	goto aL
vf:
	m.StepsLeft = b - 1
	abh = Fn1063(m, n, 1)
	a = m.M
	b = m.StepsLeft
	fE = abh
	goto aL
dS:
	base.MemoryCopy(m, E, M3, n)
	goto dT
dU:
	fH = E
	M6 = s
vi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	fI = 2
	M7 = c + abk<<(uint(fI)%32)
	abl = *(*int32)(unsafe.Add(a, uint32(M7)+4))
	M8 = 1
	*(*int32)(unsafe.Add(a, uint32(M7)+4)) = abl + M8
	abm = int32(*(*uint8)(unsafe.Add(a, uint32(fH+fI))))
	M9 = c + abm<<(uint(fI)%32)
	abn = *(*int32)(unsafe.Add(a, uint32(M9)+4))
	*(*int32)(unsafe.Add(a, uint32(M9)+4)) = abn + M8
	mz = M6 + fI
	if d&131070 != mz {
		fH = fH + 4
		M6 = mz
		goto vi
	}
	if d&1 == 0 {
		goto dW
	}
	Na = mz
	goto dV
dY:
	Nu = 0
	goto d1
d2:
	base.MemoryCopy(m, E, Q, n)
	goto d3
d4:
	fM = E
	Ny = mD
vj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+1)))
	Nz = 128
	mE = 2
	NA = c + (abu^Nz)<<(uint(mE)%32)
	abv = *(*int32)(unsafe.Add(a, uint32(NA)+4))
	NB = 1
	*(*int32)(unsafe.Add(a, uint32(NA)+4)) = abv + NB
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(fM+3))))
	NC = c + (abw^Nz)<<(uint(mE)%32)
	abx = *(*int32)(unsafe.Add(a, uint32(NC)+4))
	*(*int32)(unsafe.Add(a, uint32(NC)+4)) = abx + NB
	mF = Ny + mE
	if d&131070 != mF {
		fM = fM + 4
		Ny = mF
		goto vj
	}
	if d&1 == 0 {
		goto d6
	}
	ND = mF
	goto d5
d8:
	N1 = 0
	goto eb
ec:
	base.MemoryCopy(m, E, Q, n)
	goto ed
ee:
	base.MemoryCopy(m, M3, E, n)
	goto ef
dr:
	abM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	N5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = abM + N5
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	abN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = abN - N5
	goto ds
db:
	m.StepsLeft = b - 1
	abR = Fn11044(m, aC, fU, 16)
	a = m.M
	b = m.StepsLeft
	if abR == 0 {
		goto cQ
	}
	abS = *(*int32)(unsafe.Add(a, uint32(e)+256))
	abT = *(*int32)(unsafe.Add(a, uint32(e)+260))
	N6 = abT
	N7 = abS
	goto dc
de:
	m.StepsLeft = b - 1
	Fn1062(m, Oc)
	a = m.M
	b = m.StepsLeft
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(cK))) = mM
	Of = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if Of == 0 {
		goto aR
	}
	Og = *(*int32)(unsafe.Add(a, uint32(aC)))
	mN = mM
	mO = Og
vk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acL = *(*int64)(unsafe.Add(a, uint32(mO)))
	*(*int64)(unsafe.Add(a, uint32(mN))) = acL
	Oh = 8
	Oi = mO + Oh
	if uint32(Oi) < uint32(Og+Of<<3) {
		mN = mN + Oh
		mO = Oi
		goto vk
	}
	goto aR
dh:
	Ol = base.B2i32(fV&7 != 6)
	goto di
dj:
	On = 2
	goto dk
dl:
	Oo = Om
	goto dm
cM:
	m.StepsLeft = b - 1
	Fn1062(m, Oq)
	a = m.M
	b = m.StepsLeft
	goto cN
aO:
	acT = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = acT
	fX = 0
	cN = 1
	goto z
cO:
	Os = 1
vl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Ot = Fn6147(m, Or)
	a = m.M
	b = m.StepsLeft
	Ou = 2
	if uint32(Ou) <= uint32(Ot-Ou) {
		goto vm
	}
	aca = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if aca == 0 {
		goto i
	}
	acb = *(*int32)(unsafe.Add(a, uint32(e)+240))
	acM = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(acb))) = acM
	acc = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if uint32(acc) <= 1 {
		goto i
	}
	acd = *(*int32)(unsafe.Add(a, uint32(e)+240))
	acN = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(acd)+8)) = acN
	cM = e + 240
	ace = *(*int32)(unsafe.Add(a, uint32(cM)))
	acO = *(*int64)(unsafe.Add(a, uint32(f4)))
	*(*int64)(unsafe.Add(a, uint32(ace-16))) = acO
	acf = *(*int32)(unsafe.Add(a, uint32(cM)))
	mY = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(acf-8))) = mY
	if mY&-4294967296 != -498216206336 {
		goto aM
	}
	mR = base.I32_wrap_i64(mY)
	acg = *(*int32)(unsafe.Add(a, uint32(mR)))
	ach = *(*int32)(unsafe.Add(a, uint32(acg)))
	aci = *(*int32)(unsafe.Add(a, uint32(ach)))
	acj = int32(*(*uint8)(unsafe.Add(a, uint32(aci)+6)))
	if acj&2 == 0 {
		goto aM
	}
	O6 = *(*int64)(unsafe.Add(a, uint32(f4)))
	if O6&-4294967296 != -498216206336 {
		goto r
	}
	mS = base.I32_wrap_i64(O6)
	ack = *(*int32)(unsafe.Add(a, uint32(mS)))
	acl = *(*int32)(unsafe.Add(a, uint32(ack)))
	Ov = *(*int32)(unsafe.Add(a, uint32(acl)))
	if base.B2i32(Ov != 25515568)&base.B2i32(Ov != 25515592) != 0 {
		goto r
	}
	O7 = *(*int64)(unsafe.Add(a, uint32(mS+16)))
	if O7&96 != 0 {
		goto r
	}
	Ow = base.I32_wrap_i64(O7)
	if Ow&128|base.B2i32(Ow&7 == 6) != 0 {
		goto r
	}
	O8 = int64(*(*uint32)(unsafe.Add(a, uint32(mS+32))))
	if O8 == 0 {
		goto r
	}
	acm = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O8))+8)))
	if acm&14 == 0 {
		goto aM
	}
r:
	acn = *(*int32)(unsafe.Add(a, uint32(cM)))
	aco = *(*int32)(unsafe.Add(a, uint32(mR+56)))
	Ox = *(*int32)(unsafe.Add(a, uint32(aco)+840))
	if Ox != 0 {
		goto vn
	}
	Oy = mR
vo:
	*(*int64)(unsafe.Add(a, uint32(acn-8))) = base.I64_extend_i32_u(Oy) | -498216206336
aM:
	m.StepsLeft = b - 1
	Oz = Fn5155(m, l0, cM, 0, 0)
	a = m.M
	b = m.StepsLeft
	if Oz != 0 {
		goto vp
	}
vq:
	if Oz == 0 {
		fX = Os
		cN = cL
		goto z
	}
	acQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = acQ
	goto vl
vm:
	if Ot-1 != 0 {
		fX = Os
		cN = cL
		goto z
	}
	goto aO
vn:
	Oy = Ox
	goto vo
vp:
	acp = *(*int32)(unsafe.Add(a, uint32(cM)))
	acP = *(*int64)(unsafe.Add(a, uint32(acp-16)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = acP
	goto vq
cP:
	acr = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if acr == 0 {
		goto i
	}
	acs = *(*int32)(unsafe.Add(a, uint32(e)+240))
	acR = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(acs))) = acR
	act = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if uint32(act) < 2 {
		goto i
	}
	acu = *(*int32)(unsafe.Add(a, uint32(e)+240))
	acS = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(acu)+8)) = acS
	goto i
cu:
	m.StepsLeft = b - 1
	Fn1062(m, OC)
	a = m.M
	b = m.StepsLeft
	goto cv
cw:
	acB = 8
	acC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mV)+8))))
	acD = acC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mV)+8)), uint32(acD))
	goto cx
}
