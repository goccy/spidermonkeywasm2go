//go:build !arm64 && !amd64

package p25

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p24"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn94(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c != 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if b == l0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(d))) = b
			e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0))) = l0
		}
	}
	return
}
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var am uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var sP, E, sQ, c, sR, sS, B, sT, sU, sV, iG, sW, sX, iH, el, sY int32
	var em, iI, sZ, s0, s1, en, s2, s3, s4, iJ, iK, C, s5, s6, s7, iL int32
	var s8, s9, iM, eo, ta, ep, iN, tb, tc, td, eq, te, tf, tg, iO, y int32
	var th, er, ti, es, tj, k, iP, et, tk, tl, tm, tn, to, iQ, eu, tp int32
	var iR, tq, tr, D, ts, tt, ev, tu, br, tv, iS, tw, tx, ty, iT, ax int32
	var iU, tz, tA, ew, tB, iV, iW, tC, tD, ex, tE, tF, tG, tH, tI, tJ int32
	var tK, tL, iX, ay, tM, tN, tO, iY, tP, tQ, tR, bs, tS, tT, tU, tV int32
	var tW, tX, g, iZ, tY, aa, tZ, f, d, a1, a2, ce, ey, a3, t0, t1 int32
	var t2, t3, i0, ez, t4, t5, t6, t7, eA, t8, t9, eB, ua, i1, i2, ub int32
	var eC, uc, ud, eD, ue, i3, i4, cf, a4, uf, ug, cg, eE, uh, ui, uj int32
	var uk, ul, um, un, i5, uo, i6, i7, i8, i9, up, uq, ja, ur, jb, us int32
	var ut, jc, jd, uu, uv, uw, ux, uy, uz, uA, je, eF, uB, jf, uC, jg int32
	var az, eG, uD, jh, uE, H, ji, jj, jk, uF, a5, jl, uG, uH, uI, eH int32
	var uJ, eI, uK, uL, uM, uN, uO, ch, uP, uQ, uR, uS, uT, ci, uU, jm int32
	var cj, eJ, uV, uW, I, jn, jo, jp, ck, jq, uX, uY, uZ, eK, u0, eL int32
	var u1, u2, u3, u4, u5, cl, u6, u7, u8, u9, va, cm, vb, jr, cn, js int32
	var eM, aO, vc, vd, jt, ve, vf, ju, vg, vh, jv, eN, vi, jw, vj, ag int32
	var vk, eO, vl, bt, vm, vn, vo, co, vp, vq, cp, eP, eQ, eR, vr, vs int32
	var eS, vt, vu, ah, vv, vw, vx, bu, jx, cq, vy, vz, vA, jy, cr, vB int32
	var vC, vD, vE, vF, jz, eT, vG, vH, a6, vI, vJ, vK, aA, jA, vL, vM int32
	var vN, eU, vO, an, bv, jB, vP, vQ, cs, eV, vR, vS, vT, eW, jC, bw int32
	var vU, vV, vW, jD, jE, vX, vY, vZ, jF, jG, v0, jH, eX, jI, v1, eY int32
	var jJ, v2, v3, v4, eZ, aB, jK, v5, v6, v7, jL, v8, v9, jM, jN, wa int32
	var wb, wc, aP, wd, we, wf, wg, jO, ct, wh, wi, wj, jP, cu, wk, wl int32
	var wm, wn, wo, ai, jQ, cv, wp, wq, wr, jR, cw, ws, wt, wu, wv, ww int32
	var jS, jT, jU, cx, wx, wy, wz, jV, cy, wA, wB, wC, wD, jW, cz, wE int32
	var wF, wG, jX, cA, wH, wI, wJ, wK, wL, wM, jY, cB, wN, wO, wP, jZ int32
	var cC, wQ, wR, wS, wT, wU, wV, wW, ab, wX, i, e, a7, bx, e0, e1 int32
	var a8, wY, wZ, w0, w1, j0, e2, w2, w3, w4, w5, e3, w6, w7, e4, w8 int32
	var j1, j2, w9, e5, xa, xb, e6, xc, j3, j4, cD, a9, xd, xe, cE, e7 int32
	var xf, xg, xh, xi, xj, xk, xl, j5, xm, j6, j7, j8, j9, xn, xo, ka int32
	var xp, kb, xq, xr, kc, kd, xs, xt, xu, xv, xw, xx, xy, ke, e8, xz int32
	var kf, xA, kg, aC, e9, xB, kh, xC, J, ki, kj, kk, xD, aj, kl, xE int32
	var xF, xG, fa, xH, fb, xI, xJ, xK, xL, xM, cF, xN, xO, xP, xQ, xR int32
	var cG, xS, km, cH, kn, ko, aQ, xT, xU, kp, xV, xW, kq, xX, xY, cI int32
	var xZ, kr, ks, x0, kt, fc, x1, x2, ku, by, kv, x3, x4, x5, fd, aR int32
	var x6, ao, bz, kw, x7, x8, cJ, fe, x9, ya, yb, ff, kx, bA, yc, yd int32
	var ye, ky, kz, yf, yg, yh, kA, kB, yi, kC, fg, kD, yj, fh, kE, yk int32
	var yl, ym, fi, aD, kF, yn, yo, yp, kG, yq, yr, kH, kI, ys, yt, yu int32
	var aS, yv, yw, yx, yy, T, kJ, cK, yz, yA, yB, kK, cL, yC, yD, yE int32
	var yF, yG, kL, kM, kN, cM, yH, yI, yJ, kO, cN, yK, yL, yM, yN, kP int32
	var cO, yO, yP, yQ, kQ, cP, yR, yS, yT, yU, yV, yW, kR, cQ, yX, yY int32
	var yZ, kS, cR, y0, y1, y2, y3, y4, y5, y6, fj, y7, fk, y8, y9, za int32
	var zb, zc, fl, kT, zd, ze, bB, kU, zf, kV, zg, kW, kX, kY, zh, kZ int32
	var k0, k1, bC, fm, zi, cS, cT, ba, v, bD, ac, bb, bE, k2, fn, zj int32
	var fo, k3, cU, k4, fp, fq, cV, fr, fs, k5, k6, zk, k7, k8, k9, la int32
	var ft, lb, fu, fv, lc, ld, le, fw, lf, fx, cW, cX, cY, cZ, lg, c0 int32
	var lh, li, lj, lk, ll, lm, fy, fz, fA, fB, fC, fD, c1, c2, ln, lo int32
	var lp, fE, fF, fG, lq, aE, lr, bF, bG, ls, lt, fH, lu, bH, bI, zl int32
	var bc, lv, lw, lx, zm, zn, zo, fI, zp, fJ, zq, aF, fK, fL, zr, fM int32
	var c3, ly, c4, fN, c5, fO, lz, lA, zs, lB, lC, lD, lE, fP, fQ, fR int32
	var fS, lF, lG, lH, fT, lI, c6, c7, c8, c9, da, lJ, db, lK, lL, lM int32
	var lN, lO, lP, fU, fV, fW, fX, dc, dd, fY, de, lQ, lR, lS, fZ, f0 int32
	var f1, aT, f2, f3, f4, lT, zt, zu, zv, lU, lV, lW, bd, lX, zw, f5 int32
	var f6, lY, df, dg, zx, zy, bJ, bK, zz, f7, dh, zA, lZ, di, zB, zC int32
	var bL, dj, zD, l9, zE, zF, ma, aG, zG, zH, zI, mb, zJ, zK, zL, bM int32
	var zM, zN, zO, zP, zQ, zR, f8, zS, zT, zU, mc, zV, zW, zX, md, zY int32
	var ad, me, dk, zZ, z0, z1, mf, mg, mh, mi, mj, mk, ml, mm, z2, f9 int32
	var z3, z4, z5, mn, z6, z7, mo, z8, z9, t, o, mp, dl, Aa, mq, mr int32
	var Ab, Ac, ms, Ad, Ae, u, ga, mt, Af, Ag, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, mD, gb, mE, Ah, Ai, gc, mF, mG, mH, Aj, Ak, aH, mI int32
	var q, Al, Am, gd, An, be, mJ, Ao, dm, mK, Ap, Aq, mL, Ar, As, At int32
	var dn, Au, Av, mM, Aw, U, ge, mN, Ax, Ay, gf, mO, Az, AA, gg, mP int32
	var mQ, mR, mS, AB, gh, AC, gi, do, bN, AD, ap, mT, mU, gj, gk, mV int32
	var mW, mX, mY, mZ, gl, dp, dq, m0, m1, gm, dr, ds, gn, gp, gq, AE int32
	var m2, m3, m4, AF, m5, gr, m6, gs, m7, m8, gt, gu, AG, m9, na, nb int32
	var nc, gv, dt, AH, nd, AI, ne, du, nf, ng, nh, ni, AJ, AK, gw, nj int32
	var nk, r, nl, nm, AL, bf, dv, nn, no, np, AM, gx, AN, AO, AP, dw int32
	var gy, AQ, AR, AS, nq, nr, dx, AT, F, ns, gz, nt, nu, N, bg, nv int32
	var gA, nw, gB, nx, ny, gC, AU, nz, nA, nB, gD, gE, gF, nC, nD, AV int32
	var gG, aU, gH, gI, gJ, nE, nF, gK, AW, AX, nG, dy, gL, gM, AY, AZ int32
	var nH, nI, bO, bP, nJ, A0, A1, nK, nL, gN, gO, nM, gP, nN, nO, nP int32
	var nQ, nR, nS, gQ, gR, nT, gS, gT, nU, A2, A3, A4, nV, nW, A5, A6 int32
	var nX, nY, gU, nZ, n0, A7, n1, n2, gV, gW, n3, gX, n4, n5, n6, n7 int32
	var n8, n9, gY, gZ, oa, g0, g1, ob, A8, aV, aI, aW, A9, Ba, oc, Bb int32
	var bQ, Bc, od, oe, Bd, dz, of, Be, og, Q, oh, dA, oi, dB, g2, oj int32
	var dC, ok, Bf, ol, Bg, om, Bh, g3, on, Bi, oo, dD, Bj, Bk, op, Bl int32
	var Bm, oq, Bn, or, os, ot, ou, dE, Bo, Bp, ov, Bq, Br, Bs, p, h int32
	var ak, bh, al, j, g4, ow, bi, dF, Bt, ox, Bu, R, Bv, Bw, Bx, By int32
	var Bz, BA, BB, oy, n, O, bj, BC, BD, BE, G, BF, V, oz, BG, oA int32
	var W, BH, oB, BI, oC, BJ, g5, oD, BK, oE, dG, BL, BM, oF, BN, BO int32
	var oG, BP, oH, oI, oJ, oK, dH, BQ, BR, oL, BS, BT, BU, w, oM, BV int32
	var oN, g6, dI, aJ, oO, oP, oQ, BW, ae, oR, BX, g7, dJ, bR, BY, g8 int32
	var g9, ha, oS, oT, oU, oV, oW, hb, bS, hc, oX, dK, bT, dL, hd, he int32
	var hf, oY, oZ, hg, hh, o0, o1, hi, hj, o2, o3, hk, dM, BZ, o4, B0 int32
	var o5, dN, o6, o7, o8, o9, B1, B2, hl, pa, B3, dO, bk, B4, dP, pb int32
	var pc, pd, hm, dQ, B5, pe, bU, pf, hn, B6, ho, pg, ph, pi, hp, pj int32
	var B7, pk, pl, hq, pm, pn, hr, po, B8, pp, hs, pq, pr, B9, Ca, ps int32
	var Cb, Cc, ht, dR, pt, Cd, pu, pv, dS, Ce, pw, px, py, pz, hu, hv int32
	var hw, hx, hy, Cf, hz, dT, Cg, hA, hB, Ch, dU, Ci, Cj, dV, Ck, pA int32
	var Cl, Cm, Cn, bV, Co, Cp, pB, bW, Cq, Cr, pC, dW, Cs, Ct, Cu, pD int32
	var Cv, Cw, bl, aK, pE, pF, Cx, pG, pH, pI, Cy, Cz, X, pJ, CA, pK int32
	var CB, pL, CC, hC, pM, CD, pN, dX, CE, CF, pO, CG, CH, pP, CI, pQ int32
	var pR, pS, pT, dY, CJ, CK, pU, CL, CM, CN, Y, CO, pV, CP, pW, CQ int32
	var hD, pX, CR, pY, dZ, CS, CT, pZ, CU, CV, p0, CW, p1, p2, p3, p4 int32
	var d0, CX, CY, p5, CZ, C0, C1, aX, hE, C2, C3, C4, p6, p7, p8, C5 int32
	var d1, p9, aq, hF, d2, qa, C6, qb, qc, d3, C7, qd, qe, qf, qg, hG int32
	var hH, hI, hJ, hK, C8, hL, d4, C9, hM, hN, Da, qh, hO, qi, Db, Dc int32
	var Dd, De, qj, Df, qk, Dg, Dh, Di, Dj, Dk, ql, Dl, K, qm, qn, qo int32
	var qp, Dm, bm, qq, qr, hP, qs, qt, Dn, hQ, qu, hR, Do, Dp, Dq, qv int32
	var qw, qx, Dr, hS, qy, qz, Ds, ar, Dt, Du, qA, hT, hU, Dv, qB, Dw int32
	var as, hV, d5, qC, Dx, qD, qE, d6, Dy, qF, qG, qH, qI, hW, hX, hY int32
	var hZ, h0, Dz, h1, d7, DA, h2, h3, DB, qJ, h4, qK, DC, DD, DE, DF int32
	var qL, DG, qM, aL, DH, DI, DJ, qN, DK, DL, DM, bX, DN, DO, DP, DQ int32
	var DR, DS, l, DT, DU, DV, DW, DX, DY, DZ, qO, bY, d8, D0, h5, D1 int32
	var D2, D3, D4, D5, D6, D7, D8, D9, Ea, qP, qQ, h6, d9, ea, eb, aY int32
	var qR, qS, ec, ed, qT, Eb, qU, Ec, Ed, Ee, Ef, qV, qW, qX, qY, Eg int32
	var Eh, Ei, Ej, aZ, Ek, El, qZ, Em, En, Eo, Ep, Eq, Er, q0, q1, Es int32
	var Et, Eu, S, q2, Ev, Ew, Ex, Ey, Ez, q3, EA, q4, q5, EB, EC, q6 int32
	var ED, EE, EF, ee, EG, q7, q8, h7, h8, EH, EI, EJ, EK, EL, EM, q9 int32
	var EN, ra, rb, EO, EP, EQ, ER, rc, rd, re, ES, h9, A, rf, ET, bZ int32
	var EU, ia, rg, rh, ri, EV, rj, EW, EX, b0, ib, rk, rl, rm, EY, rn int32
	var EZ, E0, b1, ic, ro, rp, rq, E1, rr, E2, id, E3, rs, af, E4, Z int32
	var ie, rt, E5, ig, E6, E7, E8, ih, E9, Fa, ru, Fb, rv, rw, Fc, Fd int32
	var Fe, Ff, rx, ry, ii, ij, rz, Fg, Fh, ik, rA, Fi, Fj, il, rB, rC int32
	var rD, rE, Fk, rF, rG, rH, rI, b2, Fl, rJ, Fm, rK, Fn, im, rL, Fo int32
	var rM, ef, Fp, Fq, rN, Fr, Fs, rO, Ft, rP, rQ, rR, rS, eg, Fu, Fv int32
	var rT, Fw, Fx, Fy, z, at, au, av, Fz, FA, rU, FB, in, rV, FC, FD int32
	var io, rW, FE, FF, ip, rX, rY, rZ, r0, FG, FH, FI, iq, r1, FJ, FK int32
	var r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, ir, sc, FL, FM, is, sd int32
	var se, sf, x, L, P, FN, s, FO, FP, FQ, b3, FR, b4, sg, sh, si int32
	var FS, sj, FT, FU, FV, FW, b5, b6, sk, sl, sm, FX, sn, FY, FZ, F0 int32
	var F1, b7, b8, so, sp, sq, F2, sr, F3, F4, F5, b9, ca, it, F6, ss int32
	var st, F7, F8, su, F9, Ga, sv, Gb, Gc, Gd, Ge, iu, Gf, Gg, sw, Gh int32
	var iv, Gi, sx, sy, Gj, Gk, sz, Gl, Gm, sA, Gn, Go, Gp, Gq, iw, Gr int32
	var Gs, sB, Gt, sC int32
	var bn, bo, sD, ix, iy, cb, aw, eh, Gu, Gv, Gw, bp, aM, iz, Gx, Gy int64
	var Gz, sE, GA, GB, GC, iA, iB, GD, GE, ei, ej, GF, ek, iC, bq, GG int64
	var GH, sF, iD, sG, sH, GI, sI, sJ, cc, iE, sK, sL, sM, sN, a0, cd int64
	var aN, GJ, GK int64
	var sO, iF float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sY, ta, tp, tQ, tT, y8, zK, zN, z3, Ad, Ae, Ao, At, BG, BW, Cb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cg, Cu, C9, Di, DA, DL, DO, DX, Ew, Ex, Ey, Ez, EA, EB, EH, E3
	_, _, _, _, _ = E6, Gf, Gh, Gr, Gt
	sP = l6
	E = 0
	sQ = m.G0
	c = sQ - 3248
	m.G0 = c
	sR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(sR)+20)))
	if sS == 1 {
		goto bm
	}
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = iK
	m.StepsLeft = b - 1
	C = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if C == iK {
		goto bn
	}
	s7 = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = s7
	iL = 1
	s8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[0])), base.Ui32(iL)))
	s9 = 10
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(s9)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s8 + iL
	m.StepsLeft = b - 1
	iM = Fn933(m, C+20)
	a = m.M
	b = m.StepsLeft
	if iM != 0 {
		goto bo
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(C)+88)) = bo
	*(*int64)(unsafe.Add(a, uint32(C)+44)) = bo
	*(*int64)(unsafe.Add(a, uint32(C)+52)) = bo
	*(*int64)(unsafe.Add(a, uint32(C)+60)) = bo
	*(*int64)(unsafe.Add(a, uint32(C)+68)) = bo
	*(*int64)(unsafe.Add(a, uint32(C)+76)) = bo
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+84)) = uint8(eo)
	*(*uint8)(unsafe.Add(a, uint32(C)+106)) = uint8(eo)
	*(*uint16)(unsafe.Add(a, uint32(C)+104)) = uint16(eo)
	*(*int64)(unsafe.Add(a, uint32(C)+96)) = 4294967296
	ta = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(int32(1))))
bp:
	ep = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = C
	if ep != 0 {
		goto bq
	}
	eq = C
br:
	if eq == 0 {
		goto bs
	}
	te = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	tf = Fn6907(m, eq, l1, te)
	a = m.M
	b = m.StepsLeft
	iO = tf
bt:
	if iO == 0 {
		b9 = c
		ca = E
		goto p
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+2736)) = l2
	y = c + 2740
	sD = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = sD
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = sD
	th = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = th + 1
	er = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if er != 0 {
		goto bv
	}
bw:
	es = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if es != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l5
	k = c - -64
	iP = 0
	et = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(et)+21)))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(et)+22)))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(et)+18)))
	tn = (tk | tl ^ -1) & base.B2i32(tm != 4)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(tn)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = iP
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iP
	ix = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ix
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ix
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ix
	to = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = to
	iQ = k + 8
	m.StepsLeft = b - 1
	Fn2609(m, iQ, 512)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = eu
	if eu != 0 {
		goto bz
	}
bA:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = iR
	iy = 4294967296
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = iy
	*(*int64)(unsafe.Add(a, uint32(k)+112)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(k)+96)) = 36
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = iy
	*(*int64)(unsafe.Add(a, uint32(k)+188)) = iy
	*(*int64)(unsafe.Add(a, uint32(k)+208)) = 68719476736
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(k)+216)) = cb
	*(*int64)(unsafe.Add(a, uint32(k)+200)) = 8
	*(*int64)(unsafe.Add(a, uint32(k)+228)) = cb
	*(*int32)(unsafe.Add(a, uint32(k)+224)) = 16
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = iQ
	*(*int64)(unsafe.Add(a, uint32(k)+248)) = 27
	*(*int32)(unsafe.Add(a, uint32(k)+264)) = iR
	*(*int64)(unsafe.Add(a, uint32(k)+256)) = cb
	*(*int64)(unsafe.Add(a, uint32(k)+276)) = cb
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = k + 76
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = k + 120
	*(*int32)(unsafe.Add(a, uint32(k)+152)) = k + 164
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = k + 196
	*(*int64)(unsafe.Add(a, uint32(k)+288)) = cb
	*(*int32)(unsafe.Add(a, uint32(k)+272)) = 4
	tq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(tq)+13)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = D
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = aw
	*(*uint8)(unsafe.Add(a, uint32(c)+440)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+360)) = uint8(tr)
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aw
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+466)) = D
	ts = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+465)) = uint8(ts)
	*(*int32)(unsafe.Add(a, uint32(c)+461)) = D
	tt = 12
	*(*uint8)(unsafe.Add(a, uint32(c)+460)) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = l3
	eh = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = eh
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = eh
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eh
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = eh
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+2728)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(c)+2720)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+1664)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+1656)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+608)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = c + 2736
	ev = c + 304
	m.StepsLeft = b - 1
	tu = Fn3218(m, c+368, l1, l3, ev, l4, D, D)
	a = m.M
	b = m.StepsLeft
	if tu == D {
		x = c
		L = E
		P = y
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+524))
	tv = *(*int32)(unsafe.Add(a, uint32(br)))
	if tv == 6 {
		goto bB
	}
bC:
	m.StepsLeft = b - 1
	ty = Fn2965(m, c+56, l1)
	a = m.M
	b = m.StepsLeft
	if ty == 0 {
		x = c
		L = E
		P = y
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	tz = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+360)))
	ew = tA & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3240)) = uint8(ew)
	tB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(tB)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = tz
	iV = 1073741823
	if uint32(iV) <= uint32(iU) {
		goto bD
	}
	iW = iU
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iW
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+49)))
	tD = tC&64512 | 520
	*(*uint16)(unsafe.Add(a, uint32(c)+49)) = uint16(tD)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iT
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iT
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+2760)) = uint8(ew)
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+13)))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+20)))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+24)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+60)))
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+61)))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+25)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = (tE<<4|tF<<3|tG<<5|tH<<7|tI<<6)&248 | (tJ<<31 | ew<<8)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ex
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(sP)
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	if tK != 0 {
		goto bF
	}
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Gi = m.G1
	sx = 40
	*(*int32)(unsafe.Add(a, uint32(Gi+sx))) = iv
	sy = 8530192
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj+sx)))
	m.StepsLeft = b - 1
	sz = Fn927(m, Gk)
	a = m.M
	b = m.StepsLeft
	Gl = *(*int32)(unsafe.Add(a, _consts[3]))
	if Gl < 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	Gm = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	sA = Gm
bH:
	Gn = *(*int32)(unsafe.Add(a, _consts[4]))
	Go = *(*int32)(unsafe.Add(a, _consts[5]))
	Gp = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if Gp == 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Gq = Fn1018(m, sy)
	a = m.M
	b = m.StepsLeft
	iw = 25925896
	m.StepsLeft = b - 1
	Gr = Fn985(m, sy, Gq, 1, iw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, iw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, iw)
	a = m.M
	b = m.StepsLeft
bI:
	m.StepsLeft = b - 1
	Gs = Fn1018(m, sz)
	a = m.M
	b = m.StepsLeft
	sB = 25925896
	m.StepsLeft = b - 1
	Gt = Fn985(m, sz, Gs, 1, sB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, sB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = Go
	*(*int32)(unsafe.Add(a, _consts[4])) = Gn
	if base.B2i32(sA == 0) == 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
E:
	F6 = m.G1
	ss = 40
	*(*int32)(unsafe.Add(a, uint32(F6+ss))) = it
	st = 8530256
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7+ss)))
	m.StepsLeft = b - 1
	su = Fn927(m, F8)
	a = m.M
	b = m.StepsLeft
	F9 = *(*int32)(unsafe.Add(a, _consts[3]))
	if F9 < 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Ga = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	sv = Ga
bM:
	Gb = *(*int32)(unsafe.Add(a, _consts[4]))
	Gc = *(*int32)(unsafe.Add(a, _consts[5]))
	Gd = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if Gd == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Ge = Fn1018(m, st)
	a = m.M
	b = m.StepsLeft
	iu = 25925896
	m.StepsLeft = b - 1
	Gf = Fn985(m, st, Ge, 1, iu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, iu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, iu)
	a = m.M
	b = m.StepsLeft
bN:
	m.StepsLeft = b - 1
	Gg = Fn1018(m, su)
	a = m.M
	b = m.StepsLeft
	sw = 25925896
	m.StepsLeft = b - 1
	Gh = Fn985(m, su, Gg, 1, sw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, sw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = Gc
	*(*int32)(unsafe.Add(a, _consts[4])) = Gb
	if base.B2i32(sv == 0) == 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b9 + 3248
	m.StepsLeft = b
	return ca
bm:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	B = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto bQ
	}
	sV = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = sV
	iG = 1
	sW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[0])), base.Ui32(iG)))
	sX = 10
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(sX)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = sW + iG
	m.StepsLeft = b - 1
	iH = Fn933(m, B+20)
	a = m.M
	b = m.StepsLeft
	if iH != 0 {
		goto bR
	}
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(B)+88)) = bn
	*(*int64)(unsafe.Add(a, uint32(B)+44)) = bn
	*(*int64)(unsafe.Add(a, uint32(B)+52)) = bn
	*(*int64)(unsafe.Add(a, uint32(B)+60)) = bn
	*(*int64)(unsafe.Add(a, uint32(B)+68)) = bn
	*(*int64)(unsafe.Add(a, uint32(B)+76)) = bn
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+84)) = uint8(el)
	*(*uint8)(unsafe.Add(a, uint32(B)+106)) = uint8(el)
	*(*uint16)(unsafe.Add(a, uint32(B)+104)) = uint16(el)
	*(*int64)(unsafe.Add(a, uint32(B)+96)) = 4294967296
	sY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(int32(1))))
bS:
	em = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = B
	if em != 0 {
		goto bT
	}
	en = B
bU:
	if en == 0 {
		goto bV
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	s3 = Fn6907(m, en, l1, s2)
	a = m.M
	b = m.StepsLeft
	iJ = s3
bW:
	if iJ != 0 {
		goto bu
	}
	b9 = c
	ca = E
	goto p
bR:
	s4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(s4+40))) = iH
	m.StepsLeft = b - 1
	Fn990(m, 8530056)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605919
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	sT = *(*int32)(unsafe.Add(a, uint32(l1)))
	sU = 1
	*(*uint8)(unsafe.Add(a, uint32(sT)+73)) = uint8(sU)
	goto bS
bT:
	iI = 1
	sZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(em))), base.Ui32(iI)))
	if sZ == iI {
		goto bX
	}
bY:
	s1 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	en = s1
	goto bU
bX:
	m.StepsLeft = b - 1
	s0 = Fn1119(m, em)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, s0)
	a = m.M
	b = m.StepsLeft
	goto bY
bV:
	iJ = 0
	goto bW
bo:
	tg = m.G1
	*(*int32)(unsafe.Add(a, uint32(tg+40))) = iM
	m.StepsLeft = b - 1
	Fn990(m, 8530056)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605919
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	s6 = 1
	*(*uint8)(unsafe.Add(a, uint32(s5)+73)) = uint8(s6)
	goto bp
bq:
	iN = 1
	tb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ep))), base.Ui32(iN)))
	if tb == iN {
		goto bZ
	}
b0:
	td = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	eq = td
	goto br
bZ:
	m.StepsLeft = b - 1
	tc = Fn1119(m, ep)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, tc)
	a = m.M
	b = m.StepsLeft
	goto b0
bs:
	iO = 0
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(y))) = er
	ti = *(*int32)(unsafe.Add(a, uint32(er)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ti
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = es
	tj = *(*int32)(unsafe.Add(a, uint32(es)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = tj
	goto by
bz:
	tp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eu))), base.Ui32(int32(1))))
	goto bA
a:
	m.StepsLeft = b - 1
	Fn11125(m, x+56, 25396152, 25396128)
	a = m.M
	b = m.StepsLeft
	GJ = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(x))) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = GK
	FN = *(*int32)(unsafe.Add(a, uint32(x)+2736))
	m.StepsLeft = b - 1
	Fn2614(m, FN, x)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(x)+2736))
	FO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if FO != 0 {
		b9 = x
		ca = L
		goto p
	}
	FP = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if uint32(FP) < 52428801 {
		b9 = x
		ca = L
		goto p
	}
	FQ = m.G0
	b3 = FQ - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = 0
	FR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if FR != 0 {
		goto Z
	}
b1:
	FW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if FW != 0 {
		goto b2
	}
b3:
	F1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if F1 != 0 {
		goto b4
	}
b5:
	m.G0 = b3 + 16
	b9 = x
	ca = L
	goto p
bB:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(br)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2768)) = uint8(iS)
	if iS == 0 {
		goto b6
	}
	Gu = *(*int64)(unsafe.Add(a, uint32(br)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+2760)) = Gu
b7:
	m.StepsLeft = b - 1
	tx = Fn3229(m, c+528, l1, c+72, ev, br+8, c+2760)
	a = m.M
	b = m.StepsLeft
	if tx == 0 {
		x = c
		L = E
		P = y
		goto a
	}
	goto bC
b6:
	tw = *(*int32)(unsafe.Add(a, uint32(br)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+2760)) = tw
	goto b7
bD:
	iW = iV
	goto bE
bF:
	m.StepsLeft = b - 1
	tL = Fn3252(m, k, l1)
	a = m.M
	b = m.StepsLeft
	if tL == 0 {
		x = c
		L = E
		P = y
		goto a
	}
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2764)) = uint8(iX)
	*(*uint8)(unsafe.Add(a, uint32(c)+2760)) = uint8(iX)
	if l0 != 0 {
		goto b8
	}
b9:
	g = c + 1664
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if tY&1 != 0 {
		goto ca
	}
	if iZ == 0 {
		goto q
	}
	ab = 0
	wX = m.G0
	i = wX - 256
	m.G0 = i
	e = i + 68
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bx = c + 1680
	e0 = c + 16
	e1 = c + 2612
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	wY = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = wY
	*(*int32)(unsafe.Add(a, uint32(bx))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = ab
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(ab)
	wZ = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = wZ
	w0 = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = w0
	w1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = w1
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = i + 200
	j0 = *(*int32)(unsafe.Add(a, uint32(a8)+440))
	*(*int32)(unsafe.Add(a, uint32(a8)+440)) = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = ab
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = j0
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+4)))
	if w2&4 != 0 {
		goto cb
	}
cc:
	cD = m.G0
	a9 = cD + -64
	m.G0 = a9
	xd = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if xd == -1 {
		goto cd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+4)))
	if xf&4 != 0 {
		goto ce
	}
cf:
	xA = *(*int32)(unsafe.Add(a, uint32(e)+108))
	m.StepsLeft = b - 1
	kg = Fn3154(m, xA+280, e7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = kg
	aC = base.B2i32(kg != 0)
f:
	m.G0 = a9 - -64
	if aC != 0 {
		goto cg
	}
	kL = ab
ch:
	kM = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if kM != i+200 {
		goto ci
	}
cj:
	kN = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if kN != 0 {
		goto ck
	}
cl:
	kO = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if kO != 0 {
		goto cm
	}
cn:
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if yN != 0 {
		goto co
	}
cp:
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if yW != 0 {
		goto cq
	}
cr:
	y5 = *(*int32)(unsafe.Add(a, uint32(e)))
	y6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y6
	m.G0 = i + 256
	fj = kL
cs:
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2764)))
	if y7 == 0 {
		goto aa
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+2760))
	if fk == 0 {
		goto aa
	}
	y8 = 8
	y9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fk)+8))))
	za = y9 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fk)+8)), uint32(za))
aa:
	if fj == 0 {
		x = c
		L = E
		P = y
		goto a
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if zb&7 != 0 {
		goto v
	}
	zc = *(*int32)(unsafe.Add(a, uint32(c)+524))
	fl = *(*int32)(unsafe.Add(a, uint32(zc)+32))
	if fl == 0 {
		goto v
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	if kT == 0 {
		goto s
	}
	zd = *(*int32)(unsafe.Add(a, uint32(fl)))
	ze = *(*int32)(unsafe.Add(a, uint32(c)+2728))
	bB = zd
	kU = kT * 12
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(bB+8))))
	if zf == 0 {
		goto cu
	}
cv:
	kX = 12
	kY = kU - kX
	if kY != 0 {
		bB = bB + kX
		kU = kY
		goto ct
	}
	zh = *(*int32)(unsafe.Add(a, uint32(c)+524))
	kZ = *(*int32)(unsafe.Add(a, uint32(zh)+32))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	if k0 == 0 {
		goto s
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	bC = k1
	fm = E
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+8)))
	if zi == 0 {
		goto cx
	}
	f4 = fm
cy:
	lT = bC + 12
	if lT != k1+k0*12 {
		bC = lT
		fm = f4
		goto cw
	}
	if f4 == 0 {
		goto s
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if zt&8 != 0 {
		goto v
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	if zu == 0 {
		goto q
	}
	zv = *(*int32)(unsafe.Add(a, uint32(c)+524))
	lU = *(*int32)(unsafe.Add(a, uint32(zv)+32))
	lV = *(*int32)(unsafe.Add(a, uint32(lU+4)))
	if lV == 0 {
		goto s
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+1684))
	bd = *(*int32)(unsafe.Add(a, uint32(lW+16)))
	if bd == 0 {
		goto s
	}
	lX = *(*int32)(unsafe.Add(a, uint32(lU)))
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(lW+8))))
	if bd != 0 {
		goto cz
	}
	f5 = 0
cA:
	f6 = bd + f5<<2
	lY = 84
	df = f6 + f5*lY
	dg = lX
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+8)))
	if zx != 0 {
		goto ab
	}
	zy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1 < uint32(zy) {
		f7 = bd
		dh = f6
		goto ac
	}
	bJ = f6 + lY
	bK = bd + 4
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(df) <= uint32(bJ) {
		f7 = bK
		dh = bJ
		goto ac
	}
	zz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(zz) < 2 {
		bJ = bJ + 84
		bK = bK + 4
		goto cC
	}
	f7 = bK
	dh = bJ
ac:
	if dh == df {
		goto ab
	}
	zA = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	lZ = f7
	di = dh
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zB = *(*int32)(unsafe.Add(a, uint32(di)))
	if zB == zA {
		goto cE
	}
cF:
	bL = di + 84
	dj = lZ + 4
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(df) <= uint32(bL) {
		goto cH
	}
	zD = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(zD) < 2 {
		bL = bL + 84
		dj = dj + 4
		goto cG
	}
cH:
	if bL != df {
		lZ = dj
		di = bL
		goto cD
	}
ab:
	l9 = dg + 12
	if l9 != lX+lV*12 {
		dg = l9
		goto cB
	}
s:
	zE = *(*int32)(unsafe.Add(a, uint32(c)+2728))
	zF = 1
	*(*uint8)(unsafe.Add(a, uint32(zE)+75)) = uint8(zF)
	x = c
	L = E
	P = y
	goto a
b8:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+2760)) = ay
	if ay != 0 {
		goto cI
	}
cJ:
	tX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2764)) = uint8(tX)
	goto b9
cI:
	tM = 8493010
	tN = 0
	tO = c + 2760
	iY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	tP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(tP) <= uint32(iY) {
		goto cK
	}
cL:
	tQ = 4
	tR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+4))))
	bs = tR + iY*40
	tS = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bs))), uint32(tM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bs)+4)), uint32(tN))
	tT = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bs)+8)), uint32(tO))
	tU = 917505
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bs)+32)), uint32(tU))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bs)+24)), uint32(tS))
	tV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	tW = tV + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay)+8)), uint32(tW))
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5250(m, ay)
	a = m.M
	b = m.StepsLeft
	goto cL
ca:
	if iZ == 0 {
		goto q
	}
	aa = 0
	tZ = m.G0
	f = tZ - 288
	m.G0 = f
	d = f + 116
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = c + 1680
	ce = c + 16
	ey = c + 2612
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	t0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t0
	*(*int32)(unsafe.Add(a, uint32(a2))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aa
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aa)
	t1 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = t2
	t3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = t3
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f + 248
	i0 = *(*int32)(unsafe.Add(a, uint32(a3)+440))
	*(*int32)(unsafe.Add(a, uint32(a3)+440)) = i0 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aa
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = i0
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+4)))
	if t4&4 != 0 {
		goto cM
	}
cN:
	cf = m.G0
	a4 = cf + -64
	m.G0 = a4
	uf = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if uf == -1 {
		goto cO
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(cg)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+4)))
	if uh&4 != 0 {
		goto cP
	}
cQ:
	uC = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	jg = Fn3154(m, uC+280, eE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = jg
	az = base.B2i32(jg != 0)
g:
	m.G0 = a4 - -64
	if az != 0 {
		goto cR
	}
	jS = aa
cS:
	jT = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if jT != f+248 {
		goto cT
	}
cU:
	jU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jU != 0 {
		goto cV
	}
cW:
	jV = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if jV != 0 {
		goto cX
	}
cY:
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if wD != 0 {
		goto cZ
	}
c0:
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if wM != 0 {
		goto c1
	}
c2:
	wV = *(*int32)(unsafe.Add(a, uint32(d)))
	wW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wW
	m.G0 = f + 288
	fj = jS
	goto cs
c3:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	t5 = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+68)))
	if t5&6656 != 512 {
		goto ad
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(ez)+60))
	if t6 == 0 {
		goto ad
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if t7 != 0 {
		goto c4
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eA + 20
	t8 = *(*int32)(unsafe.Add(a, uint32(eA)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t8
	*(*int32)(unsafe.Add(a, uint32(eA)+20)) = f + 140
	t9 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eB
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ua
	i1 = *(*int32)(unsafe.Add(a, uint32(a3)+444))
	i2 = 1
	*(*int32)(unsafe.Add(a, uint32(a3)+444)) = i1 + i2
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(i2)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eB
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i1
ad:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if ub != 0 {
		goto c3
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = eC + 20
	uc = *(*int32)(unsafe.Add(a, uint32(eC)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = uc
	*(*int32)(unsafe.Add(a, uint32(eC)+20)) = f + 176
	ud = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eD
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eD
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ue
	i3 = *(*int32)(unsafe.Add(a, uint32(a3)+444))
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(a3)+444)) = i3 + i4
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(i4)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eD
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = i3
	goto cN
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	ug = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, ug, 133, a4)
	a = m.M
	b = m.StepsLeft
	az = 0
	goto g
cP:
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+68)))
	if ui&6656 != 512 {
		goto ae
	}
	uj = *(*int32)(unsafe.Add(a, uint32(cg)+60))
	if uj == 0 {
		goto ae
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if uk == 0 {
		goto w
	}
	ul = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ul == -1 {
		goto c5
	}
	un = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	i5 = Fn2640(m, un, eE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i5
	if i5 == 0 {
		goto c6
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if uo == 0 {
		goto w
	}
	i6 = 0
	i7 = cf + -28
	i8 = f + 140
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	up = *(*int32)(unsafe.Add(a, uint32(i9)+60))
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(i9)+68)))
	if uq&6144 != 0 {
		goto c7
	}
	ja = up
c8:
	m.StepsLeft = b - 1
	Fn2725(m, i7, i8, ja)
	a = m.M
	b = m.StepsLeft
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if ur == 0 {
		goto w
	}
	jb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	us = *(*int32)(unsafe.Add(a, uint32(jb)+60))
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(jb)+68)))
	if ut&6144 != 0 {
		goto c9
	}
	jc = us
da:
	jd = 0
	m.StepsLeft = b - 1
	uu = Fn2726(m, i8, d, i7, jc, 5, -1, jd)
	a = m.M
	b = m.StepsLeft
	if uu == jd {
		az = i6
		goto g
	}
ae:
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if uv == 0 {
		goto w
	}
	uw = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if uw == -1 {
		goto db
	}
	uy = *(*int32)(unsafe.Add(a, uint32(d)+68))
	uz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	m.StepsLeft = b - 1
	je = Fn2640(m, uy, uA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = je
	eF = 0
	if je == eF {
		az = eF
		goto g
	}
	uB = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	jf = Fn3154(m, uB+280, eE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = jf
	if jf == 0 {
		az = eF
		goto g
	}
	goto cQ
c5:
	um = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, um, 133, cf+-48)
	a = m.M
	b = m.StepsLeft
	az = 0
	goto g
c6:
	az = 0
	goto g
c7:
	ja = i6
	goto c8
c9:
	jc = 0
	goto da
db:
	ux = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a4)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, ux, 133, cf+-32)
	a = m.M
	b = m.StepsLeft
	az = 0
	goto g
cR:
	eG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	uD = *(*int32)(unsafe.Add(a, uint32(eG)+20))
	jh = f + 84
	*(*int32)(unsafe.Add(a, uint32(eG)+20)) = jh
	uE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(uE)+80))
	ji = *(*int32)(unsafe.Add(a, uint32(g)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+36))
	jk = jj + 1
	*(*int32)(unsafe.Add(a, uint32(ji)+36)) = jk
	uF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(uF)+96)) = jh
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = eG + 20
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = uD
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = jj
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = H
	jl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if jk == a5 {
		goto dc
	}
	uH = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	eH = *(*int32)(unsafe.Add(a, uint32(H)+144))
	if eH == 0 {
		goto dd
	}
	uT = *(*int32)(unsafe.Add(a, uint32(H)+140))
	ci = *(*int32)(unsafe.Add(a, uint32(uT+eH<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = eH - 1
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+392)))
	if uU == 0 {
		goto af
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if jm == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, jm)
	a = m.M
	b = m.StepsLeft
af:
	base.MemoryFill(m, ci, int32(0), int32(393))
	cj = ci
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = cj
	if cj == 0 {
		ai = a5
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	uV = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	*(*int32)(unsafe.Add(a, uint32(eJ)+20)) = f + 52
	uW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(uW)+80))
	jn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+36))
	jp = jo + 1
	*(*int32)(unsafe.Add(a, uint32(jn)+36)) = jp
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = ck
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = eJ + 20
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = uV
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ck
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = ck
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = jo
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = I
	jq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if jp == ck {
		goto de
	}
	uY = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+144))
	if eK == 0 {
		goto df
	}
	va = *(*int32)(unsafe.Add(a, uint32(I)+140))
	cm = *(*int32)(unsafe.Add(a, uint32(va+eK<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(I)+144)) = eK - 1
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+392)))
	if vb == 0 {
		goto ah
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if jr == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, jr)
	a = m.M
	b = m.StepsLeft
ah:
	base.MemoryFill(m, cm, int32(0), int32(393))
	cn = cm
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = cn
	if cn == 0 {
		goto h
	}
	js = 0
	m.StepsLeft = b - 1
	eM = Fn2641(m, g, js)
	a = m.M
	b = m.StepsLeft
	if eM == js {
		goto h
	}
	aO = ey - 948
	vc = *(*int32)(unsafe.Add(a, uint32(aO)+756))
	if vc != 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	ve = Fn3324(m, ey, f+48, 1)
	a = m.M
	b = m.StepsLeft
	if ve == 0 {
		goto h
	}
	vf = *(*int32)(unsafe.Add(a, uint32(aO)+756))
	ju = 1
	*(*int32)(unsafe.Add(a, uint32(aO)+756)) = vf + ju
	vg = *(*int32)(unsafe.Add(a, uint32(aO)+752))
	*(*int32)(unsafe.Add(a, uint32(aO)+752)) = (vg - ju) & 3
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	jv = vh
dh:
	eN = jv & 255
	if eN != 0 {
		goto di
	}
	m.StepsLeft = b - 1
	vj = Fn2622(m, g, ce)
	a = m.M
	b = m.StepsLeft
	if vj == 0 {
		goto h
	}
	ag = f + 52
	vk = 2
	eO = 0
	vl = m.G0
	bt = vl - 16
	m.G0 = bt
	m.StepsLeft = b - 1
	vm = Fn2617(m, g, ag)
	a = m.M
	b = m.StepsLeft
	if vm == eO {
		bu = eO
		goto F
	}
	m.StepsLeft = b - 1
	Fn2678(m, bt+8, g, ag)
	a = m.M
	b = m.StepsLeft
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+12)))
	if vn == 0 {
		bu = eO
		goto F
	}
	vo = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+924))
	vp = *(*int32)(unsafe.Add(a, uint32(co)+32))
	if uint32(vp) <= 27 {
		goto dj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto aj
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	eQ = (0-eP)&7 + eP
	eR = eQ + 28
	vr = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if base.B2i32(uint32(vr) < uint32(eR))|base.B2i32(uint32(eR) < uint32(eP)) != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = eR
	if eQ != 0 {
		ah = eQ
		goto ak
	}
aj:
	m.StepsLeft = b - 1
	vs = Fn2611(m, co, 28)
	a = m.M
	b = m.StepsLeft
	eS = vs
dk:
	if eS != 0 {
		ah = eS
		goto ak
	}
	vt = *(*int32)(unsafe.Add(a, uint32(g)+920))
	vu = 1
	*(*uint8)(unsafe.Add(a, uint32(vt)+73)) = uint8(vu)
	bu = 0
F:
	m.G0 = bt + 16
	if bu == 0 {
		goto h
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if jx != 0 {
		goto dl
	}
dm:
	jy = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if jy != 0 {
		goto dn
	}
do:
	vE = *(*int32)(unsafe.Add(a, uint32(ag)))
	vF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vF
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bu
	jz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT)+96))))
	if vG != 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = eT
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = c + 2584
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = jz + 212
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = jz + 240
	a6 = 0
	m.StepsLeft = b - 1
	vI = Fn3105(m, f+52, f+48)
	a = m.M
	b = m.StepsLeft
	if vI == a6 {
		ai = a6
		goto d
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = b - 1
	vK = Fn2949(m, g)
	a = m.M
	b = m.StepsLeft
	if vK == 0 {
		ai = a6
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(a2)))
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+5)))
	if vL&1 == 0 {
		goto dq
	}
dr:
	m.StepsLeft = b - 1
	vN = Fn2617(m, g, f+84)
	a = m.M
	b = m.StepsLeft
	if vN != 0 {
		goto al
	}
	ai = a6
d:
	jQ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if jQ != 0 {
		goto ds
	}
dt:
	jR = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if jR != 0 {
		goto du
	}
dv:
	wv = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ww = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(wv))) = ww
	jS = ai
	goto cS
dc:
	uG = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, uG, 133, f, 2)
	a = m.M
	b = m.StepsLeft
	ai = a5
	goto d
dd:
	uJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eI = uJ + 1
	uK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(uK) < uint32(eI) {
		goto dw
	}
dx:
	uM = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if uint32(uM) < uint32(eI) {
		goto dy
	}
dz:
	m.StepsLeft = b - 1
	ch = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		base.MemoryFill(m, ch, int32(0), int32(400))
		uP = *(*int32)(unsafe.Add(a, uint32(H)))
		uQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
		*(*int32)(unsafe.Add(a, uint32(uP+uQ<<2))) = ch
		uR = *(*int32)(unsafe.Add(a, uint32(H)+4))
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = uR + 1
		cj = ch
		goto ag
	}
am:
	uS = 1
	*(*uint8)(unsafe.Add(a, uint32(uI)+73)) = uint8(uS)
	cj = 0
	goto ag
dw:
	m.StepsLeft = b - 1
	uL = Fn2953(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if uL == 0 {
		goto am
	}
	goto dx
dy:
	uN = *(*int32)(unsafe.Add(a, uint32(H)+144))
	m.StepsLeft = b - 1
	uO = Fn2953(m, H+140, eI-uN)
	a = m.M
	b = m.StepsLeft
	if uO == 0 {
		goto am
	}
	goto dz
h:
	jO = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if jO != 0 {
		goto dA
	}
dB:
	jP = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if jP != 0 {
		goto dC
	}
dD:
	wn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	wo = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wo
	ai = 0
	goto d
de:
	uX = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, uX, 133, f+16, 2)
	a = m.M
	b = m.StepsLeft
	goto h
df:
	u0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = u0 + 1
	u1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(u1) < uint32(eL) {
		goto dE
	}
dF:
	u3 = *(*int32)(unsafe.Add(a, uint32(I)+148))
	if uint32(u3) < uint32(eL) {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	cl = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		base.MemoryFill(m, cl, int32(0), int32(400))
		u6 = *(*int32)(unsafe.Add(a, uint32(I)))
		u7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
		*(*int32)(unsafe.Add(a, uint32(u6+u7<<2))) = cl
		u8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = u8 + 1
		cn = cl
		goto ai
	}
an:
	u9 = 1
	*(*uint8)(unsafe.Add(a, uint32(uZ)+73)) = uint8(u9)
	cn = 0
	goto ai
dE:
	m.StepsLeft = b - 1
	u2 = Fn2953(m, I, 1)
	a = m.M
	b = m.StepsLeft
	if u2 == 0 {
		goto an
	}
	goto dF
dG:
	u4 = *(*int32)(unsafe.Add(a, uint32(I)+144))
	m.StepsLeft = b - 1
	u5 = Fn2953(m, I+140, eL-u4)
	a = m.M
	b = m.StepsLeft
	if u5 == 0 {
		goto an
	}
	goto dH
dg:
	vd = *(*int32)(unsafe.Add(a, uint32(aO)+752))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(aO+(vd+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(jt)
	jv = jt
	goto dh
di:
	if uint32(eN) <= 125 {
		goto dI
	}
	jw = 8573029
dJ:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jw
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, g, 296, f+32, 1)
	a = m.M
	b = m.StepsLeft
	goto h
dI:
	vi = *(*int32)(unsafe.Add(a, uint32(eN<<2)+uint32(_consts[8])))
	jw = vi
	goto dJ
ak:
	vv = 1077
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(vv)
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	vx = vw & 248
	*(*uint8)(unsafe.Add(a, uint32(ah)+2)) = uint8(vx)
	Gv = *(*int64)(unsafe.Add(a, uint32(eM)+4))
	*(*uint8)(unsafe.Add(a, uint32(ah)+24)) = uint8(vk)
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = vo
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = Gv
	bu = ah
	goto F
dj:
	m.StepsLeft = b - 1
	vq = Fn2612(m, co, 28)
	a = m.M
	b = m.StepsLeft
	eS = vq
	goto dk
dl:
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	vy = *(*int32)(unsafe.Add(a, uint32(cq)+700))
	vz = *(*int32)(unsafe.Add(a, uint32(cq)+704))
	*(*int32)(unsafe.Add(a, uint32(vy+vz<<2))) = jx
	vA = *(*int32)(unsafe.Add(a, uint32(cq)+704))
	*(*int32)(unsafe.Add(a, uint32(cq)+704)) = vA + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = 0
	goto dm
dn:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	vB = *(*int32)(unsafe.Add(a, uint32(cr)+140))
	vC = *(*int32)(unsafe.Add(a, uint32(cr)+144))
	*(*int32)(unsafe.Add(a, uint32(vB+vC<<2))) = jy
	vD = *(*int32)(unsafe.Add(a, uint32(cr)+144))
	*(*int32)(unsafe.Add(a, uint32(cr)+144)) = vD + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	goto do
dp:
	vH = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+76)) = uint8(vH)
	ai = 0
	goto d
al:
	wd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	we = *(*int32)(unsafe.Add(a, uint32(wd)+96))
	m.StepsLeft = b - 1
	Fn2950(m, f+52, g, we)
	a = m.M
	b = m.StepsLeft
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if wf == 0 {
		ai = a6
		goto d
	}
	wg = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(ce)+36)) = wg
	ai = vJ
	goto d
dK:
	eU = f + 84
	vO = m.G0
	an = vO - 16
	m.G0 = an
	bv = 1
	jB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+5)))
	if vP&bv != 0 {
		aP = bv
		goto k
	}
	vQ = int32(*(*uint16)(unsafe.Add(a, uint32(jB)+33)))
	if vQ&64 != 0 {
		aP = bv
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(eU)+20))
	if cs == 0 {
		aP = bv
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if eV == 0 {
		aP = bv
		goto k
	}
	vR = *(*int32)(unsafe.Add(a, uint32(aA)+96))
	if vR == eU {
		goto dL
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(cs)))
	jH = eV << 2
	eX = v0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.StepsLeft = b - 1
	Fn3157(m, aA, jI, g, an+6)
	a = m.M
	b = m.StepsLeft
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+6)))
	if v1 == 1 {
		goto dN
	}
dO:
	jM = 4
	jN = jH - jM
	if jN != 0 {
		jH = jN
		eX = eX + jM
		goto dM
	}
	aP = 1
k:
	m.G0 = an + 16
	if aP == 0 {
		ai = a6
		goto d
	}
	goto al
dq:
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(jA)+33)))
	if vM&64 == 0 {
		goto dK
	}
	goto dr
G:
	aP = 0
	goto k
dL:
	vS = 0
	*(*uint16)(unsafe.Add(a, uint32(an)+14)) = uint16(vS)
	vT = *(*int32)(unsafe.Add(a, uint32(cs)))
	eW = vT
	jC = eV << 2
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.StepsLeft = b - 1
	Fn3157(m, aA, bw, g, an+7)
	a = m.M
	b = m.StepsLeft
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+7)))
	if vU == 1 {
		goto dQ
	}
dR:
	jF = 4
	jG = jC - jF
	if jG != 0 {
		eW = eW + jF
		jC = jG
		goto dP
	}
	aP = 1
	goto k
dQ:
	vV = *(*int32)(unsafe.Add(a, uint32(bw)+60))
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(bw)+68)))
	if vW&6144 != 0 {
		goto dS
	}
	jD = vV
dT:
	jE = 14
	m.StepsLeft = b - 1
	vX = Fn3158(m, aA, jD, g, jE, -1, an+jE, an+8)
	a = m.M
	b = m.StepsLeft
	if vX == 0 {
		goto G
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(bw)+88)))
	vZ = vY | 4
	*(*uint16)(unsafe.Add(a, uint32(bw)+88)) = uint16(vZ)
	goto dR
dS:
	jD = 0
	goto dT
dU:
	wa = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = 1
	*(*uint8)(unsafe.Add(a, uint32(wb)+73)) = uint8(wc)
	goto G
dN:
	eY = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(eY)+20))
	if jJ == 0 {
		goto dV
	}
	aB = jJ
dW:
	jK = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	v5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if jK == v5 {
		goto dX
	}
	jL = jK
dY:
	v8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(v8+jL<<2))) = jI
	v9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = v9 + 1
	goto dO
dV:
	v2 = *(*int32)(unsafe.Add(a, uint32(eY)+16))
	v3 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	m.StepsLeft = b - 1
	eZ = Fn3154(m, v2+560, v4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eY)+20)) = eZ
	if eZ == 0 {
		goto G
	}
	aB = eZ
	goto dW
dX:
	m.StepsLeft = b - 1
	v6 = Fn3155(m, aB, 1)
	a = m.M
	b = m.StepsLeft
	if v6 == 0 {
		goto dU
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jL = v7
	goto dY
dA:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+68))
	wh = *(*int32)(unsafe.Add(a, uint32(ct)+700))
	wi = *(*int32)(unsafe.Add(a, uint32(ct)+704))
	*(*int32)(unsafe.Add(a, uint32(wh+wi<<2))) = jO
	wj = *(*int32)(unsafe.Add(a, uint32(ct)+704))
	*(*int32)(unsafe.Add(a, uint32(ct)+704)) = wj + 1
	goto dB
dC:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+60))
	wk = *(*int32)(unsafe.Add(a, uint32(cu)+140))
	wl = *(*int32)(unsafe.Add(a, uint32(cu)+144))
	*(*int32)(unsafe.Add(a, uint32(wk+wl<<2))) = jP
	wm = *(*int32)(unsafe.Add(a, uint32(cu)+144))
	*(*int32)(unsafe.Add(a, uint32(cu)+144)) = wm + 1
	goto dD
ds:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+100))
	wp = *(*int32)(unsafe.Add(a, uint32(cv)+700))
	wq = *(*int32)(unsafe.Add(a, uint32(cv)+704))
	*(*int32)(unsafe.Add(a, uint32(wp+wq<<2))) = jQ
	wr = *(*int32)(unsafe.Add(a, uint32(cv)+704))
	*(*int32)(unsafe.Add(a, uint32(cv)+704)) = wr + 1
	goto dt
du:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+92))
	ws = *(*int32)(unsafe.Add(a, uint32(cw)+140))
	wt = *(*int32)(unsafe.Add(a, uint32(cw)+144))
	*(*int32)(unsafe.Add(a, uint32(ws+wt<<2))) = jR
	wu = *(*int32)(unsafe.Add(a, uint32(cw)+144))
	*(*int32)(unsafe.Add(a, uint32(cw)+144)) = wu + 1
	goto dv
cT:
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	goto cU
cV:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+108))
	wx = *(*int32)(unsafe.Add(a, uint32(cx)+420))
	wy = *(*int32)(unsafe.Add(a, uint32(cx)+424))
	*(*int32)(unsafe.Add(a, uint32(wx+wy<<2))) = jU
	wz = *(*int32)(unsafe.Add(a, uint32(cx)+424))
	*(*int32)(unsafe.Add(a, uint32(cx)+424)) = wz + 1
	goto cW
cX:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+100))
	wA = *(*int32)(unsafe.Add(a, uint32(cy)+420))
	wB = *(*int32)(unsafe.Add(a, uint32(cy)+424))
	*(*int32)(unsafe.Add(a, uint32(wA+wB<<2))) = jV
	wC = *(*int32)(unsafe.Add(a, uint32(cy)+424))
	*(*int32)(unsafe.Add(a, uint32(cy)+424)) = wC + 1
	goto cY
cZ:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if jW != 0 {
		goto dZ
	}
d0:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if jX != 0 {
		goto d1
	}
d2:
	wK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	wL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(wK))) = wL
	goto c0
dZ:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	wE = *(*int32)(unsafe.Add(a, uint32(cz)+700))
	wF = *(*int32)(unsafe.Add(a, uint32(cz)+704))
	*(*int32)(unsafe.Add(a, uint32(wE+wF<<2))) = jW
	wG = *(*int32)(unsafe.Add(a, uint32(cz)+704))
	*(*int32)(unsafe.Add(a, uint32(cz)+704)) = wG + 1
	goto d0
d1:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	wH = *(*int32)(unsafe.Add(a, uint32(cA)+140))
	wI = *(*int32)(unsafe.Add(a, uint32(cA)+144))
	*(*int32)(unsafe.Add(a, uint32(wH+wI<<2))) = jX
	wJ = *(*int32)(unsafe.Add(a, uint32(cA)+144))
	*(*int32)(unsafe.Add(a, uint32(cA)+144)) = wJ + 1
	goto d2
c1:
	jY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if jY != 0 {
		goto d3
	}
d4:
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if jZ != 0 {
		goto d5
	}
d6:
	wT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	wU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wU
	goto c2
d3:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	wN = *(*int32)(unsafe.Add(a, uint32(cB)+700))
	wO = *(*int32)(unsafe.Add(a, uint32(cB)+704))
	*(*int32)(unsafe.Add(a, uint32(wN+wO<<2))) = jY
	wP = *(*int32)(unsafe.Add(a, uint32(cB)+704))
	*(*int32)(unsafe.Add(a, uint32(cB)+704)) = wP + 1
	goto d4
d5:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	wQ = *(*int32)(unsafe.Add(a, uint32(cC)+140))
	wR = *(*int32)(unsafe.Add(a, uint32(cC)+144))
	*(*int32)(unsafe.Add(a, uint32(wQ+wR<<2))) = jZ
	wS = *(*int32)(unsafe.Add(a, uint32(cC)+144))
	*(*int32)(unsafe.Add(a, uint32(cC)+144)) = wS + 1
	goto d6
d7:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(e2)+68)))
	if w3&6656 != 512 {
		goto ao
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(e2)+60))
	if w4 == 0 {
		goto ao
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if w5 != 0 {
		goto d8
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e3 + 20
	w6 = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w6
	*(*int32)(unsafe.Add(a, uint32(e3)+20)) = i + 92
	w7 = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w7
	w8 = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = e4
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = w8
	j1 = *(*int32)(unsafe.Add(a, uint32(a8)+444))
	j2 = 1
	*(*int32)(unsafe.Add(a, uint32(a8)+444)) = j1 + j2
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(j2)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = e4
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j1
ao:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if w9 != 0 {
		goto d7
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = e5 + 20
	xa = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = xa
	*(*int32)(unsafe.Add(a, uint32(e5)+20)) = i + 128
	xb = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = e6
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = xb
	xc = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = e6
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = xc
	j3 = *(*int32)(unsafe.Add(a, uint32(a8)+444))
	j4 = 1
	*(*int32)(unsafe.Add(a, uint32(a8)+444)) = j3 + j4
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(j4)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e6
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = j3
	goto cc
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	xe = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, xe, 133, a9)
	a = m.M
	b = m.StepsLeft
	aC = 0
	goto f
ce:
	xg = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+68)))
	if xg&6656 != 512 {
		goto ap
	}
	xh = *(*int32)(unsafe.Add(a, uint32(cE)+60))
	if xh == 0 {
		goto ap
	}
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if xi == 0 {
		goto x
	}
	xj = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if xj == -1 {
		goto d9
	}
	xl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	j5 = Fn2640(m, xl, e7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j5
	if j5 == 0 {
		goto ea
	}
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if xm == 0 {
		goto x
	}
	j6 = 0
	j7 = cD + -28
	j8 = i + 92
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	xn = *(*int32)(unsafe.Add(a, uint32(j9)+60))
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(j9)+68)))
	if xo&6144 != 0 {
		goto eb
	}
	ka = xn
ec:
	m.StepsLeft = b - 1
	Fn2725(m, j7, j8, ka)
	a = m.M
	b = m.StepsLeft
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if xp == 0 {
		goto x
	}
	kb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	xq = *(*int32)(unsafe.Add(a, uint32(kb)+60))
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(kb)+68)))
	if xr&6144 != 0 {
		goto ed
	}
	kc = xq
ee:
	kd = 0
	m.StepsLeft = b - 1
	xs = Fn2726(m, j8, e, j7, kc, 5, -1, kd)
	a = m.M
	b = m.StepsLeft
	if xs == kd {
		aC = j6
		goto f
	}
ap:
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if xt == 0 {
		goto x
	}
	xu = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if xu == -1 {
		goto ef
	}
	xw = *(*int32)(unsafe.Add(a, uint32(e)+68))
	xx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	m.StepsLeft = b - 1
	ke = Fn2640(m, xw, xy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ke
	e8 = 0
	if ke == e8 {
		aC = e8
		goto f
	}
	xz = *(*int32)(unsafe.Add(a, uint32(e)+100))
	m.StepsLeft = b - 1
	kf = Fn3154(m, xz+280, e7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = kf
	if kf == 0 {
		aC = e8
		goto f
	}
	goto cf
d9:
	xk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, xk, 133, cD+-48)
	a = m.M
	b = m.StepsLeft
	aC = 0
	goto f
ea:
	aC = 0
	goto f
eb:
	ka = j6
	goto ec
ed:
	kc = 0
	goto ee
ef:
	xv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, xv, 133, cD+-32)
	a = m.M
	b = m.StepsLeft
	aC = 0
	goto f
cg:
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	xB = *(*int32)(unsafe.Add(a, uint32(e9)+20))
	kh = i + 36
	*(*int32)(unsafe.Add(a, uint32(e9)+20)) = kh
	xC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, uint32(xC)+80))
	ki = *(*int32)(unsafe.Add(a, uint32(g)+20))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+36))
	kk = kj + 1
	*(*int32)(unsafe.Add(a, uint32(ki)+36)) = kk
	xD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(xD)+96)) = kh
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = e9 + 20
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = xB
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = kj
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = J
	kl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kk == aj {
		goto eg
	}
	xF = *(*int32)(unsafe.Add(a, uint32(kl)+8))
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	fa = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if fa == 0 {
		goto eh
	}
	xR = *(*int32)(unsafe.Add(a, uint32(J)+140))
	cG = *(*int32)(unsafe.Add(a, uint32(xR+fa<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = fa - 1
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+392)))
	if xS == 0 {
		goto aq
	}
	km = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if km == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, km)
	a = m.M
	b = m.StepsLeft
aq:
	base.MemoryFill(m, cG, int32(0), int32(393))
	cH = cG
ar:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = cH
	if cH == 0 {
		T = aj
		goto b
	}
	kn = 0
	m.StepsLeft = b - 1
	ko = Fn2641(m, g, kn)
	a = m.M
	b = m.StepsLeft
	if ko == kn {
		T = aj
		goto b
	}
	aQ = e1 - 948
	xT = *(*int32)(unsafe.Add(a, uint32(aQ)+756))
	if xT != 0 {
		goto ei
	}
	m.StepsLeft = b - 1
	xV = Fn3324(m, e1, i+240, 1)
	a = m.M
	b = m.StepsLeft
	if xV == 0 {
		T = aj
		goto b
	}
	xW = *(*int32)(unsafe.Add(a, uint32(aQ)+756))
	kq = 1
	*(*int32)(unsafe.Add(a, uint32(aQ)+756)) = xW + kq
	xX = *(*int32)(unsafe.Add(a, uint32(aQ)+752))
	*(*int32)(unsafe.Add(a, uint32(aQ)+752)) = (xX - kq) & 3
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+240)))
	cI = xY
ej:
	if cI != 0 {
		goto ek
	}
	ks = 0
	m.StepsLeft = b - 1
	x0 = Fn2622(m, g, ks)
	a = m.M
	b = m.StepsLeft
	if x0 == ks {
		T = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ko
	kt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fc)+96))))
	if x1 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(i)+240)) = fc
	*(*int32)(unsafe.Add(a, uint32(i)+252)) = c + 2584
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = kt + 212
	ku = 240
	*(*int32)(unsafe.Add(a, uint32(i)+244)) = kt + ku
	by = 0
	kv = i + ku
	m.StepsLeft = b - 1
	x3 = Fn3105(m, kv, i+32)
	a = m.M
	b = m.StepsLeft
	if x3 == by {
		T = by
		goto b
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	x5 = Fn2949(m, g)
	a = m.M
	b = m.StepsLeft
	if x5 == 0 {
		T = by
		goto b
	}
	fd = i + 36
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x6 = m.G0
	ao = x6 - 16
	m.G0 = ao
	bz = 1
	kw = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+5)))
	if x7&bz != 0 {
		aS = bz
		goto l
	}
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(kw)+33)))
	if x8&64 != 0 {
		aS = bz
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	if cJ == 0 {
		aS = bz
		goto l
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if fe == 0 {
		aS = bz
		goto l
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(aR)+96))
	if x9 == fd {
		goto em
	}
	yi = *(*int32)(unsafe.Add(a, uint32(cJ)))
	kC = fe << 2
	fg = yi
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.StepsLeft = b - 1
	Fn3157(m, aR, kD, g, ao+6)
	a = m.M
	b = m.StepsLeft
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+6)))
	if yj == 1 {
		goto eo
	}
ep:
	kH = 4
	kI = kC - kH
	if kI != 0 {
		kC = kI
		fg = fg + kH
		goto en
	}
	aS = 1
l:
	m.G0 = ao + 16
	if aS == 0 {
		T = by
		goto b
	}
	yv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+96))
	m.StepsLeft = b - 1
	Fn2951(m, kv, g, yw)
	a = m.M
	b = m.StepsLeft
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+244)))
	if yx == 0 {
		T = by
		goto b
	}
	yy = *(*int32)(unsafe.Add(a, uint32(i)+240))
	*(*int32)(unsafe.Add(a, uint32(e0)+36)) = yy
	T = x4
b:
	kJ = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if kJ != 0 {
		goto eq
	}
er:
	kK = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if kK != 0 {
		goto es
	}
et:
	yF = *(*int32)(unsafe.Add(a, uint32(i)+36))
	yG = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(yF))) = yG
	kL = T
	goto ch
eg:
	xE = *(*int32)(unsafe.Add(a, uint32(kl)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, xE, 133, i, 2)
	a = m.M
	b = m.StepsLeft
	T = aj
	goto b
eh:
	xH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fb = xH + 1
	xI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(xI) < uint32(fb) {
		goto eu
	}
ev:
	xK = *(*int32)(unsafe.Add(a, uint32(J)+148))
	if uint32(xK) < uint32(fb) {
		goto ew
	}
ex:
	m.StepsLeft = b - 1
	cF = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if cF != 0 {
		base.MemoryFill(m, cF, int32(0), int32(400))
		xN = *(*int32)(unsafe.Add(a, uint32(J)))
		xO = *(*int32)(unsafe.Add(a, uint32(J)+4))
		*(*int32)(unsafe.Add(a, uint32(xN+xO<<2))) = cF
		xP = *(*int32)(unsafe.Add(a, uint32(J)+4))
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = xP + 1
		cH = cF
		goto ar
	}
as:
	xQ = 1
	*(*uint8)(unsafe.Add(a, uint32(xG)+73)) = uint8(xQ)
	cH = 0
	goto ar
eu:
	m.StepsLeft = b - 1
	xJ = Fn2953(m, J, 1)
	a = m.M
	b = m.StepsLeft
	if xJ == 0 {
		goto as
	}
	goto ev
ew:
	xL = *(*int32)(unsafe.Add(a, uint32(J)+144))
	m.StepsLeft = b - 1
	xM = Fn2953(m, J+140, fb-xL)
	a = m.M
	b = m.StepsLeft
	if xM == 0 {
		goto as
	}
	goto ex
ei:
	xU = *(*int32)(unsafe.Add(a, uint32(aQ)+752))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+(xU+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(i)+240)) = uint8(kp)
	cI = kp
	goto ej
ek:
	if uint32(cI) <= 125 {
		goto ey
	}
	kr = 8573029
ez:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = kr
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, g, 296, i+16, 1)
	a = m.M
	b = m.StepsLeft
	T = aj
	goto b
ey:
	xZ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[8])))
	kr = xZ
	goto ez
el:
	x2 = 1
	*(*uint8)(unsafe.Add(a, uint32(fc)+76)) = uint8(x2)
	T = 0
	goto b
H:
	aS = 0
	goto l
em:
	ya = 0
	*(*uint16)(unsafe.Add(a, uint32(ao)+14)) = uint16(ya)
	yb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ff = yb
	kx = fe << 2
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.StepsLeft = b - 1
	Fn3157(m, aR, bA, g, ao+7)
	a = m.M
	b = m.StepsLeft
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+7)))
	if yc == 1 {
		goto eB
	}
eC:
	kA = 4
	kB = kx - kA
	if kB != 0 {
		ff = ff + kA
		kx = kB
		goto eA
	}
	aS = 1
	goto l
eB:
	yd = *(*int32)(unsafe.Add(a, uint32(bA)+60))
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+68)))
	if ye&6144 != 0 {
		goto eD
	}
	ky = yd
eE:
	kz = 14
	m.StepsLeft = b - 1
	yf = Fn3158(m, aR, ky, g, kz, -1, ao+kz, ao+8)
	a = m.M
	b = m.StepsLeft
	if yf == 0 {
		goto H
	}
	yg = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+88)))
	yh = yg | 4
	*(*uint16)(unsafe.Add(a, uint32(bA)+88)) = uint16(yh)
	goto eC
eD:
	ky = 0
	goto eE
eF:
	ys = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = 1
	*(*uint8)(unsafe.Add(a, uint32(yt)+73)) = uint8(yu)
	goto H
eo:
	fh = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if kE == 0 {
		goto eG
	}
	aD = kE
eH:
	kF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if kF == yn {
		goto eI
	}
	kG = kF
eJ:
	yq = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(yq+kG<<2))) = kD
	yr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = yr + 1
	goto ep
eG:
	yk = *(*int32)(unsafe.Add(a, uint32(fh)+16))
	yl = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	m.StepsLeft = b - 1
	fi = Fn3154(m, yk+560, ym)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fh)+20)) = fi
	if fi == 0 {
		goto H
	}
	aD = fi
	goto eH
eI:
	m.StepsLeft = b - 1
	yo = Fn3155(m, aD, 1)
	a = m.M
	b = m.StepsLeft
	if yo == 0 {
		goto eF
	}
	yp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kG = yp
	goto eJ
eq:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+52))
	yz = *(*int32)(unsafe.Add(a, uint32(cK)+700))
	yA = *(*int32)(unsafe.Add(a, uint32(cK)+704))
	*(*int32)(unsafe.Add(a, uint32(yz+yA<<2))) = kJ
	yB = *(*int32)(unsafe.Add(a, uint32(cK)+704))
	*(*int32)(unsafe.Add(a, uint32(cK)+704)) = yB + 1
	goto er
es:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+44))
	yC = *(*int32)(unsafe.Add(a, uint32(cL)+140))
	yD = *(*int32)(unsafe.Add(a, uint32(cL)+144))
	*(*int32)(unsafe.Add(a, uint32(yC+yD<<2))) = kK
	yE = *(*int32)(unsafe.Add(a, uint32(cL)+144))
	*(*int32)(unsafe.Add(a, uint32(cL)+144)) = yE + 1
	goto et
ci:
	m.StepsLeft = b - 1
	Fn1062(m, kM)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+108))
	yH = *(*int32)(unsafe.Add(a, uint32(cM)+420))
	yI = *(*int32)(unsafe.Add(a, uint32(cM)+424))
	*(*int32)(unsafe.Add(a, uint32(yH+yI<<2))) = kN
	yJ = *(*int32)(unsafe.Add(a, uint32(cM)+424))
	*(*int32)(unsafe.Add(a, uint32(cM)+424)) = yJ + 1
	goto cl
cm:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+100))
	yK = *(*int32)(unsafe.Add(a, uint32(cN)+420))
	yL = *(*int32)(unsafe.Add(a, uint32(cN)+424))
	*(*int32)(unsafe.Add(a, uint32(yK+yL<<2))) = kO
	yM = *(*int32)(unsafe.Add(a, uint32(cN)+424))
	*(*int32)(unsafe.Add(a, uint32(cN)+424)) = yM + 1
	goto cn
co:
	kP = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if kP != 0 {
		goto eK
	}
eL:
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if kQ != 0 {
		goto eM
	}
eN:
	yU = *(*int32)(unsafe.Add(a, uint32(e)+60))
	yV = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yV
	goto cp
eK:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+76))
	yO = *(*int32)(unsafe.Add(a, uint32(cO)+700))
	yP = *(*int32)(unsafe.Add(a, uint32(cO)+704))
	*(*int32)(unsafe.Add(a, uint32(yO+yP<<2))) = kP
	yQ = *(*int32)(unsafe.Add(a, uint32(cO)+704))
	*(*int32)(unsafe.Add(a, uint32(cO)+704)) = yQ + 1
	goto eL
eM:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+68))
	yR = *(*int32)(unsafe.Add(a, uint32(cP)+140))
	yS = *(*int32)(unsafe.Add(a, uint32(cP)+144))
	*(*int32)(unsafe.Add(a, uint32(yR+yS<<2))) = kQ
	yT = *(*int32)(unsafe.Add(a, uint32(cP)+144))
	*(*int32)(unsafe.Add(a, uint32(cP)+144)) = yT + 1
	goto eN
cq:
	kR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if kR != 0 {
		goto eO
	}
eP:
	kS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if kS != 0 {
		goto eQ
	}
eR:
	y3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(y3))) = y4
	goto cr
eO:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	yX = *(*int32)(unsafe.Add(a, uint32(cQ)+700))
	yY = *(*int32)(unsafe.Add(a, uint32(cQ)+704))
	*(*int32)(unsafe.Add(a, uint32(yX+yY<<2))) = kR
	yZ = *(*int32)(unsafe.Add(a, uint32(cQ)+704))
	*(*int32)(unsafe.Add(a, uint32(cQ)+704)) = yZ + 1
	goto eP
eQ:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	y0 = *(*int32)(unsafe.Add(a, uint32(cR)+140))
	y1 = *(*int32)(unsafe.Add(a, uint32(cR)+144))
	*(*int32)(unsafe.Add(a, uint32(y0+y1<<2))) = kS
	y2 = *(*int32)(unsafe.Add(a, uint32(cR)+144))
	*(*int32)(unsafe.Add(a, uint32(cR)+144)) = y2 + 1
	goto eR
v:
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3236)) = uint8(ma)
	*(*uint8)(unsafe.Add(a, uint32(c)+3232)) = uint8(ma)
	if l0 != 0 {
		goto eS
	}
eT:
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3228)) = uint8(f8)
	*(*uint8)(unsafe.Add(a, uint32(c)+2760)) = uint8(f8)
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	if zS == f8 {
		goto q
	}
	zT = *(*int32)(unsafe.Add(a, uint32(c)+2728))
	*(*int32)(unsafe.Add(a, uint32(c)+3240)) = g
	zU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3244)) = uint8(zU)
	mc = c + 2760
	m.StepsLeft = b - 1
	zV = Fn2966(m, k, mc, zT, c+3240, c+16)
	a = m.M
	b = m.StepsLeft
	if zV != 0 {
		goto eU
	}
	md = 0
eV:
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3228)))
	if zY != 0 {
		goto eW
	}
eX:
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3236)))
	if z2 == 0 {
		goto at
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+3232))
	if f9 == 0 {
		goto at
	}
	z3 = 8
	z4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f9)+8))))
	z5 = z4 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f9)+8)), uint32(z5))
at:
	if md == 0 {
		x = c
		L = E
		P = y
		goto a
	}
	if l7 == 0 {
		goto eY
	}
eZ:
	m.StepsLeft = b - 1
	mo = Fn1061(m, 296)
	a = m.M
	b = m.StepsLeft
	if mo == 0 {
		goto e0
	}
	m.StepsLeft = b - 1
	t = Fn2969(m, mo, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+2760)) = t
	m.StepsLeft = b - 1
	o = Fn1061(m, 156)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto e1
	}
	mp = c + 2760
	dl = 0
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = bp
	*(*int64)(unsafe.Add(a, uint32(o)+5)) = bp
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = dl
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = bp
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = bp
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = bp
	Aa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = Aa
	m.StepsLeft = b - 1
	Fn2609(m, o+20, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+152)) = dl
	aM = 4
	*(*int64)(unsafe.Add(a, uint32(o)+144)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+136)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+128)) = 8
	*(*int64)(unsafe.Add(a, uint32(o)+120)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+112)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+96)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+88)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = bp
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = dl
	mr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = mq
	if mr != 0 {
		goto e2
	}
	ms = mq
e3:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	m.StepsLeft = b - 1
	Fn3234(m, o, ms)
	a = m.M
	b = m.StepsLeft
	Ad = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(int32(1))))
	if l7 != 0 {
		goto e4
	}
e5:
	u = *(*int32)(unsafe.Add(a, uint32(c)+2760))
	if u != 0 {
		goto e6
	}
e7:
	Aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(Aj)+18)))
	aH = o
	mI = base.B2i32(uint32((Ak-1)&255) < 3)
e8:
	if mI != 0 {
		goto e9
	}
	p = l0
	h = 0
	ak = l3
	bh = aH
	al = l8
	j = c
	g4 = E
	ow = k
	bi = y
fa:
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+18)))
	if 2 < uint32((Bt-1)&255) {
		goto y
	}
	ox = 0
	Bu = m.G0
	R = Bu - 32
	m.G0 = R
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+18)))
	if Bv&251 == ox {
		goto e
	}
	if p != 0 {
		goto fb
	}
	BB = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if BB == 0 {
		goto e
	}
	oy = ox
fc:
	m.StepsLeft = b - 1
	n = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto e
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = oy
	*(*int32)(unsafe.Add(a, uint32(n))) = 25513628
	bj = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bj
	BC = *(*int32)(unsafe.Add(a, _consts[10]))
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(O)
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+29)))
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(BE)
	iC = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iC
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(n)+108)) = iC
	*(*uint8)(unsafe.Add(a, uint32(n)+96)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(n)+44)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = n + 40
	*(*int64)(unsafe.Add(a, uint32(n)+100)) = 52
	*(*uint8)(unsafe.Add(a, uint32(n)+116)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(n)+120)) = O
	*(*uint8)(unsafe.Add(a, uint32(n)+124)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = 25954248
	*(*int32)(unsafe.Add(a, uint32(n)+140)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = BD
	*(*uint8)(unsafe.Add(a, uint32(n)+148)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(n)+132)) = iC
	G = n + 20
	BF = m.G0
	V = BF - 16
	m.G0 = V
	if h == O {
		goto fd
	}
	BG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+80)), base.Ui32(int32(1))))
	oA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	if oA == 0 {
		goto z
	}
	W = oA
fe:
	BH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+80))))
	if BH == 0 {
		goto I
	}
	oB = 1
	BI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W)+80)), base.Ui32(oB)))
	if BI != oB {
		goto z
	}
	oC = 0
	BJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if BJ != 0 {
		goto ff
	}
fg:
	oH = *(*int32)(unsafe.Add(a, uint32(W)+68))
	if oH != 8 {
		goto fh
	}
fi:
	m.StepsLeft = b - 1
	oI = Fn932(m, W+40)
	a = m.M
	b = m.StepsLeft
	if oI == 0 {
		goto fj
	}
	BU = m.G1
	*(*int32)(unsafe.Add(a, uint32(BU+40))) = oI
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	kV = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.StepsLeft = b - 1
	zg = Fn1018(m, kV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kW = Fn3177(m, ev, ze, kV, zg)
	a = m.M
	b = m.StepsLeft
	if kW == 0 {
		x = c
		L = E
		P = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bB+4))) = kW
	goto cv
cx:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cS == 0 {
		goto fk
	}
	Gw = *(*int64)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(c)+2812)) = cS + 12
	*(*int64)(unsafe.Add(a, uint32(c)+2804)) = -1
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2802)) = uint16(ba)
	*(*uint8)(unsafe.Add(a, uint32(c)+2800)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(c)+2796)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+2792)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+2788)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+2784)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+2780)) = cT
	*(*int64)(unsafe.Add(a, uint32(c)+2772)) = Gw
	*(*int64)(unsafe.Add(a, uint32(c)+2764)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2760)) = ba
	v = c + 2760
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	if bD&16 == ba {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if ac == bb {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if bD&7 == 0 {
		goto fl
	}
	k3 = bD & 1
	cU = *(*int32)(unsafe.Add(a, uint32(v)+48))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	fp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bD&2 == 0 {
		goto fm
	}
	lf = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if k3 != 0 {
		goto fn
	}
	fC = ac
	fD = bE + ac<<2
	c1 = cU
	c2 = lf
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = *(*int32)(unsafe.Add(a, uint32(fD)))
	if ln&1073741823 != 0 {
		goto c
	}
	if ln&1073741824 != 0 {
		goto fp
	}
	if uint32(fC) < uint32(fp) {
		fE = c1
		fF = c2
		goto au
	}
	lp = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = lp
	fE = c1
	fF = lp
au:
	fG = fC + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = fG
	if fG != bb {
		fC = fG
		fD = fD + 4
		c1 = fE
		c2 = fF
		goto fo
	}
c:
	lq = *(*int32)(unsafe.Add(a, uint32(c)+2796))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+2792))
	if lq == aE {
		goto m
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+2812))
	bF = lr + 4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2800)))
	ls = bG & 8
	lt = bG & 2
	fH = bG & 1
	lu = bG & 7
	bH = *(*int32)(unsafe.Add(a, uint32(c)+2764))
	bI = lq
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zl = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bc = bI << 2
	lv = lr + bc
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	if zl == lw&1073741823 {
		goto fr
	}
	if lu == 0 {
		goto J
	}
	lx = 0
	if base.B2i32(fH == lx)|base.B2i32(uint32(bH) <= uint32(bI)) == lx {
		goto fs
	}
	fI = lw
ft:
	if fI&1073741824 != 0 {
		goto fu
	}
	fJ = 0
	if base.B2i32(lt == fJ)|(base.B2i32(ls == fJ)|base.B2i32(fI&1073741823 == fJ))&base.B2i32(uint32(bI) < uint32(bH)) != 0 {
		goto J
	}
	zq = *(*int32)(unsafe.Add(a, uint32(c)+2804))
	*(*int32)(unsafe.Add(a, uint32(c)+2804)) = zq + 1
J:
	aF = bI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2796)) = aF
	if base.B2i32(bG&16 == 0)|base.B2i32(aF == aE) != 0 {
		aT = aF
		goto n
	}
	if lu == 0 {
		goto fv
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+2808))
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2802)))
	if lt == 0 {
		goto fw
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c)+2804))
	if fH != 0 {
		goto fx
	}
	dc = aF
	dd = c3
	fY = bc + bF
	de = lI
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if lQ&1073741823 != 0 {
		aT = dc
		goto n
	}
	if lQ&1073741824 != 0 {
		goto fz
	}
	if uint32(dc) < uint32(bH) {
		fZ = dd
		f0 = de
		goto av
	}
	lS = de + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2804)) = lS
	fZ = dd
	f0 = lS
av:
	f1 = dc + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2796)) = f1
	if f1 != aE {
		dc = f1
		dd = fZ
		fY = fY + 4
		de = f0
		goto fy
	}
m:
	f2 = ba
	f3 = 1
aw:
	*(*uint8)(unsafe.Add(a, uint32(bC)+8)) = uint8(f2)
	f4 = f3
	goto cy
fk:
	f2 = 0
	f3 = 1
	goto aw
fl:
	k2 = ac
	fn = bE + ac<<2
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zj = *(*int32)(unsafe.Add(a, uint32(fn)))
	if zj&1073741823 != 0 {
		goto c
	}
	fo = k2 + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = fo
	if fo != bb {
		k2 = fo
		fn = fn + 4
		goto fA
	}
	goto c
fm:
	if k3 != 0 {
		goto fB
	}
	lb = ac
	fu = bE + ac<<2
	fv = cU
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fu)))
	if lc&1073741823 != 0 {
		goto c
	}
	if lc&1073741824 != 0 {
		goto fD
	}
	le = fv
fE:
	fw = lb + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = fw
	if fw != bb {
		lb = fw
		fu = fu + 4
		fv = le
		goto fC
	}
	goto c
fB:
	fq = ac
	cV = bE + ac<<2
	fr = cU
	fs = k4
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if k5&1073741823 != 0 {
		goto c
	}
	if uint32(fq) < uint32(fp) {
		goto fG
	}
	k7 = fs
	k8 = k5
fH:
	if k8&1073741824 != 0 {
		goto fI
	}
	la = fr
fJ:
	ft = fq + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = ft
	if ft != bb {
		fq = ft
		cV = cV + 4
		fr = la
		fs = k7
		goto fF
	}
	goto c
fG:
	k6 = fs + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+42)) = uint16(k6)
	zk = *(*int32)(unsafe.Add(a, uint32(cV)))
	k7 = k6
	k8 = zk
	goto fH
fI:
	k9 = fr + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = k9
	la = k9
	goto fJ
fD:
	ld = fv + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = ld
	le = ld
	goto fE
fn:
	fx = ac
	cW = bE + ac<<2
	cX = cU
	cY = k4
	cZ = lf
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if lg&1073741823 != 0 {
		goto c
	}
	if uint32(fx) < uint32(fp) {
		goto fL
	}
	if lg&1073741824 == 0 {
		ll = cY
		goto ax
	}
	lj = cY
fM:
	lk = cX + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = lk
	fy = lk
	fz = lj
	fA = cZ
ay:
	fB = fx + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = fB
	if fB != bb {
		fx = fB
		cW = cW + 4
		cX = fy
		cY = fz
		cZ = fA
		goto fK
	}
	goto c
ax:
	lm = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = lm
	fy = cX
	fz = ll
	fA = lm
	goto ay
fL:
	c0 = cY + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+42)) = uint16(c0)
	lh = *(*int32)(unsafe.Add(a, uint32(cW)))
	if lh&1073741824 != 0 {
		lj = c0
		goto fM
	}
	li = 0
	if base.B2i32(bD&8 == li)|base.B2i32(lh&1073741823 == li) != 0 {
		fy = cX
		fz = c0
		fA = cZ
		goto ay
	}
	ll = c0
	goto ax
fp:
	lo = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = lo
	fE = lo
	fF = c2
	goto au
fr:
	f2 = 1
	f3 = fm
	goto aw
fs:
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2802)))
	zn = zm + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2802)) = uint16(zn)
	zo = *(*int32)(unsafe.Add(a, uint32(lv)))
	fI = zo
	goto ft
fu:
	zp = *(*int32)(unsafe.Add(a, uint32(c)+2808))
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = zp + 1
	goto J
n:
	if aT != aE {
		bI = aT
		goto fq
	}
	goto m
fv:
	fK = aF
	fL = bc + bF
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zr = *(*int32)(unsafe.Add(a, uint32(fL)))
	if zr&1073741823 != 0 {
		aT = fK
		goto n
	}
	fM = fK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2796)) = fM
	if fM != aE {
		fK = fM
		fL = fL + 4
		goto fN
	}
	goto m
fw:
	if fH != 0 {
		goto fO
	}
	fQ = aF
	fR = c3
	fS = bc + bF
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = *(*int32)(unsafe.Add(a, uint32(fS)))
	if lF&1073741823 != 0 {
		aT = fQ
		goto n
	}
	if lF&1073741824 != 0 {
		goto fQ
	}
	lH = fR
fR:
	fT = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2796)) = fT
	if fT != aE {
		fQ = fT
		fR = lH
		fS = fS + 4
		goto fP
	}
	goto m
fO:
	c4 = aF
	fN = c3
	c5 = bc + bF
	fO = ly
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c5)))
	if lz&1073741823 != 0 {
		aT = c4
		goto n
	}
	if uint32(c4) < uint32(bH) {
		goto fT
	}
	lB = fO
	lC = lz
fU:
	if lC&1073741824 != 0 {
		goto fV
	}
	lE = fN
fW:
	fP = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2796)) = fP
	if fP != aE {
		c4 = fP
		fN = lE
		c5 = c5 + 4
		fO = lB
		goto fS
	}
	goto m
fT:
	lA = fO + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2802)) = uint16(lA)
	zs = *(*int32)(unsafe.Add(a, uint32(c5)))
	lB = lA
	lC = zs
	goto fU
fV:
	lD = fN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = lD
	lE = lD
	goto fW
fQ:
	lG = fR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = lG
	lH = lG
	goto fR
fx:
	c6 = aF
	c7 = c3
	c8 = bc + bF
	c9 = ly
	da = lI
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if lJ&1073741823 != 0 {
		aT = c6
		goto n
	}
	if uint32(c6) < uint32(bH) {
		goto fY
	}
	if lJ&1073741824 == 0 {
		lO = c9
		goto az
	}
	lM = c9
fZ:
	lN = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = lN
	fU = lN
	fV = lM
	fW = da
aA:
	fX = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2796)) = fX
	if fX != aE {
		c6 = fX
		c7 = fU
		c8 = c8 + 4
		c9 = fV
		da = fW
		goto fX
	}
	goto m
az:
	lP = da + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2804)) = lP
	fU = c7
	fV = lO
	fW = lP
	goto aA
fY:
	db = c9 + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2802)) = uint16(db)
	lK = *(*int32)(unsafe.Add(a, uint32(c8)))
	if lK&1073741824 != 0 {
		lM = db
		goto fZ
	}
	lL = 0
	if base.B2i32(ls == lL)|base.B2i32(lK&1073741823 == lL) != 0 {
		fU = c7
		fV = db
		fW = da
		goto aA
	}
	lO = db
	goto az
fz:
	lR = dd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = lR
	fZ = lR
	f0 = de
	goto av
cz:
	f5 = int32(1) << (uint(32-zw) % 32)
	goto cA
cE:
	zC = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if zC != 0 {
		goto v
	}
	goto cF
eS:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+3232)) = aG
	if aG != 0 {
		goto f0
	}
f1:
	zR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3236)) = uint8(zR)
	goto eT
f0:
	zG = 8422534
	zH = 0
	zI = c + 3232
	mb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	zJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(zJ) <= uint32(mb) {
		goto f2
	}
f3:
	zK = 4
	zL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+4))))
	bM = zL + mb*40
	zM = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bM))), uint32(zG))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bM)+4)), uint32(zH))
	zN = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bM)+8)), uint32(zI))
	zO = 917505
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bM)+32)), uint32(zO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bM)+24)), uint32(zM))
	zP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	zQ = zP + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aG)+8)), uint32(zQ))
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn5250(m, aG)
	a = m.M
	b = m.StepsLeft
	goto f3
eU:
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3228)))
	if zW == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	zX = Fn2967(m, mc, fj)
	a = m.M
	b = m.StepsLeft
	md = zX
	goto eV
eW:
	ad = c + 2760
	me = *(*int32)(unsafe.Add(a, uint32(ad)+372))
	if me != 0 {
		goto f4
	}
f5:
	mf = *(*int32)(unsafe.Add(a, uint32(ad)+316))
	if mf != c+3088 {
		goto f6
	}
f7:
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+256))
	if mg != 4 {
		goto f8
	}
f9:
	mh = *(*int32)(unsafe.Add(a, uint32(ad)+240))
	if mh != 4 {
		goto ga
	}
gb:
	mi = *(*int32)(unsafe.Add(a, uint32(ad)+224))
	if mi != 4 {
		goto gc
	}
gd:
	mj = *(*int32)(unsafe.Add(a, uint32(ad)+208))
	if mj != 16 {
		goto ge
	}
gf:
	mk = *(*int32)(unsafe.Add(a, uint32(ad)+192))
	if mk != 16 {
		goto gg
	}
gh:
	ml = *(*int32)(unsafe.Add(a, uint32(ad)+96))
	if ml != c+2868 {
		goto gi
	}
gj:
	mm = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if mm != c+2788 {
		goto gk
	}
gl:
	goto eX
f4:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)+368))
	zZ = *(*int32)(unsafe.Add(a, uint32(dk)+140))
	z0 = *(*int32)(unsafe.Add(a, uint32(dk)+144))
	*(*int32)(unsafe.Add(a, uint32(zZ+z0<<2))) = me
	z1 = *(*int32)(unsafe.Add(a, uint32(dk)+144))
	*(*int32)(unsafe.Add(a, uint32(dk)+144)) = z1 + 1
	*(*int32)(unsafe.Add(a, uint32(ad)+372)) = 0
	goto f5
f6:
	m.StepsLeft = b - 1
	Fn1062(m, mf)
	a = m.M
	b = m.StepsLeft
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn1062(m, mg)
	a = m.M
	b = m.StepsLeft
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn1062(m, mh)
	a = m.M
	b = m.StepsLeft
	goto gb
gc:
	m.StepsLeft = b - 1
	Fn1062(m, mi)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn1062(m, mj)
	a = m.M
	b = m.StepsLeft
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn1062(m, mk)
	a = m.M
	b = m.StepsLeft
	goto gh
gi:
	m.StepsLeft = b - 1
	Fn1062(m, ml)
	a = m.M
	b = m.StepsLeft
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn1062(m, mm)
	a = m.M
	b = m.StepsLeft
	goto gl
e1:
	FH = *(*int32)(unsafe.Add(a, uint32(l1)))
	FI = 1
	*(*uint8)(unsafe.Add(a, uint32(FH)+73)) = uint8(FI)
	iq = *(*int32)(unsafe.Add(a, uint32(t)+292))
	if iq == 0 {
		goto aB
	}
	r1 = 1
	FJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(iq))), base.Ui32(r1)))
	if FJ != r1 {
		goto aB
	}
	m.StepsLeft = b - 1
	FK = Fn2132(m, iq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, FK)
	a = m.M
	b = m.StepsLeft
aB:
	m.StepsLeft = b - 1
	Fn3245(m, t+288)
	a = m.M
	b = m.StepsLeft
	r2 = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if r2 != 4 {
		goto gm
	}
gn:
	r3 = *(*int32)(unsafe.Add(a, uint32(t)+256))
	if r3 != 0 {
		goto gp
	}
gq:
	r4 = *(*int32)(unsafe.Add(a, uint32(t)+224))
	if r4 != 16 {
		goto gr
	}
gs:
	r5 = *(*int32)(unsafe.Add(a, uint32(t)+212))
	if r5 != 16 {
		goto gt
	}
gu:
	r6 = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if r6 != 8 {
		goto gv
	}
gw:
	r7 = *(*int32)(unsafe.Add(a, uint32(t)+184))
	if r7 != t+196 {
		goto gx
	}
gy:
	r8 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if r8 != t+164 {
		goto gz
	}
gA:
	r9 = *(*int32)(unsafe.Add(a, uint32(t)+108))
	if r9 != t+120 {
		goto gB
	}
gC:
	sa = *(*int32)(unsafe.Add(a, uint32(t)+96))
	if sa != 36 {
		goto gD
	}
gE:
	sb = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if sb != t+76 {
		goto gF
	}
gG:
	ir = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if ir == 0 {
		goto aC
	}
	sc = 1
	FL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ir))), base.Ui32(sc)))
	if FL != sc {
		goto aC
	}
	m.StepsLeft = b - 1
	FM = Fn1119(m, ir)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, FM)
	a = m.M
	b = m.StepsLeft
aC:
	is = t + 8
	m.StepsLeft = b - 1
	Fn2610(m, is)
	a = m.M
	b = m.StepsLeft
	sd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	if sd != 0 {
		goto gH
	}
gI:
	se = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	if se != 0 {
		goto gJ
	}
gK:
	sf = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(is))) = 0
	if sf != 0 {
		goto gL
	}
gM:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	x = c
	L = E
	P = y
	goto a
eY:
	mn = 0
	z6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(z6)+18)))
	if 2 < uint32((z7-1)&255) {
		aH = mn
		mI = mn
		goto e8
	}
	goto eZ
e0:
	z8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	z9 = 1
	*(*uint8)(unsafe.Add(a, uint32(z8)+73)) = uint8(z9)
	x = c
	L = E
	P = y
	goto a
e2:
	m.StepsLeft = b - 1
	Ab = Fn2131(m, mr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Ab)
	a = m.M
	b = m.StepsLeft
	Ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ms = Ac
	goto e3
e4:
	*(*int32)(unsafe.Add(a, uint32(l7))) = o
	Ae = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(int32(1))))
	goto e5
e6:
	ga = *(*int32)(unsafe.Add(a, uint32(u)+292))
	if ga == 0 {
		goto aD
	}
	mt = 1
	Af = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ga))), base.Ui32(mt)))
	if Af != mt {
		goto aD
	}
	m.StepsLeft = b - 1
	Ag = Fn2132(m, ga)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Ag)
	a = m.M
	b = m.StepsLeft
aD:
	m.StepsLeft = b - 1
	Fn3245(m, u+288)
	a = m.M
	b = m.StepsLeft
	mu = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if mu != 4 {
		goto gN
	}
gO:
	mv = *(*int32)(unsafe.Add(a, uint32(u)+256))
	if mv != 0 {
		goto gP
	}
gQ:
	mw = *(*int32)(unsafe.Add(a, uint32(u)+224))
	if mw != 16 {
		goto gR
	}
gS:
	mx = *(*int32)(unsafe.Add(a, uint32(u)+212))
	if mx != 16 {
		goto gT
	}
gU:
	my = *(*int32)(unsafe.Add(a, uint32(u)+200))
	if my != 8 {
		goto gV
	}
gW:
	mz = *(*int32)(unsafe.Add(a, uint32(u)+184))
	if mz != u+196 {
		goto gX
	}
gY:
	mA = *(*int32)(unsafe.Add(a, uint32(u)+152))
	if mA != u+164 {
		goto gZ
	}
g0:
	mB = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if mB != u+120 {
		goto g1
	}
g2:
	mC = *(*int32)(unsafe.Add(a, uint32(u)+96))
	if mC != 36 {
		goto g3
	}
g4:
	mD = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if mD != u+76 {
		goto g5
	}
g6:
	gb = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if gb == 0 {
		goto aE
	}
	mE = 1
	Ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(gb))), base.Ui32(mE)))
	if Ah != mE {
		goto aE
	}
	m.StepsLeft = b - 1
	Ai = Fn1119(m, gb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Ai)
	a = m.M
	b = m.StepsLeft
aE:
	gc = u + 8
	m.StepsLeft = b - 1
	Fn2610(m, gc)
	a = m.M
	b = m.StepsLeft
	mF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	if mF != 0 {
		goto g7
	}
g8:
	mG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	if mG != 0 {
		goto g9
	}
ha:
	mH = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	if mH != 0 {
		goto hb
	}
hc:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto e7
gN:
	m.StepsLeft = b - 1
	Fn1062(m, mu)
	a = m.M
	b = m.StepsLeft
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn1062(m, mv)
	a = m.M
	b = m.StepsLeft
	goto gQ
gR:
	m.StepsLeft = b - 1
	Fn1062(m, mw)
	a = m.M
	b = m.StepsLeft
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn1062(m, mx)
	a = m.M
	b = m.StepsLeft
	goto gU
gV:
	m.StepsLeft = b - 1
	Fn1062(m, my)
	a = m.M
	b = m.StepsLeft
	goto gW
gX:
	m.StepsLeft = b - 1
	Fn1062(m, mz)
	a = m.M
	b = m.StepsLeft
	goto gY
gZ:
	m.StepsLeft = b - 1
	Fn1062(m, mA)
	a = m.M
	b = m.StepsLeft
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn1062(m, mB)
	a = m.M
	b = m.StepsLeft
	goto g2
g3:
	m.StepsLeft = b - 1
	Fn1062(m, mC)
	a = m.M
	b = m.StepsLeft
	goto g4
g5:
	m.StepsLeft = b - 1
	Fn1062(m, mD)
	a = m.M
	b = m.StepsLeft
	goto g6
g7:
	m.StepsLeft = b - 1
	Fn2133(m, mF)
	a = m.M
	b = m.StepsLeft
	goto g8
g9:
	m.StepsLeft = b - 1
	Fn2133(m, mG)
	a = m.M
	b = m.StepsLeft
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn2133(m, mH)
	a = m.M
	b = m.StepsLeft
	goto hc
i:
	if z == 0 {
		x = at
		L = au
		P = av
		goto a
	}
	Fz = 0
	FA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if FA == Fz {
		goto r
	}
	rU = 1
	FB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(rU)))
	if FB != rU {
		x = at
		L = au
		P = av
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(z)+152))
	if in == 0 {
		goto aF
	}
	rV = 1
	FC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(in))), base.Ui32(rV)))
	if FC != rV {
		goto aF
	}
	m.StepsLeft = b - 1
	FD = Fn2132(m, in)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, FD)
	a = m.M
	b = m.StepsLeft
aF:
	m.StepsLeft = b - 1
	Fn3245(m, z+148)
	a = m.M
	b = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if io == 0 {
		goto aG
	}
	rW = 1
	FE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(io))), base.Ui32(rW)))
	if FE != rW {
		goto aG
	}
	m.StepsLeft = b - 1
	FF = Fn1119(m, io)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, FF)
	a = m.M
	b = m.StepsLeft
aG:
	ip = z + 20
	m.StepsLeft = b - 1
	Fn2610(m, ip)
	a = m.M
	b = m.StepsLeft
	rX = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = 0
	if rX != 0 {
		goto hd
	}
he:
	rY = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	if rY != 0 {
		goto hf
	}
hg:
	rZ = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = 0
	if rZ != 0 {
		goto hh
	}
hi:
	r0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	if r0 != 0 {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	x = at
	L = au
	P = av
	goto a
A:
	Fl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+80))))
	if Fl == 0 {
		goto r
	}
	rJ = 1
	Fm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h)+80)), base.Ui32(rJ)))
	if Fm != rJ {
		z = bh
		at = j
		au = b2
		av = bi
		goto i
	}
	rK = 0
	Fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Fn != 0 {
		goto hl
	}
hm:
	rP = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if rP != 8 {
		goto hn
	}
ho:
	m.StepsLeft = b - 1
	rQ = Fn932(m, h+40)
	a = m.M
	b = m.StepsLeft
	if rQ == 0 {
		goto hp
	}
	Fy = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fy+40))) = rQ
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	rI = 1
	if h == 0 {
		z = bh
		at = j
		au = rI
		av = bi
		goto i
	}
	b2 = rI
	goto A
aH:
	z = rF
	at = rG
	au = 0
	av = rH
	goto i
e9:
	m.StepsLeft = b - 1
	q = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto hr
	}
	base.MemoryFill(m, q, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 27
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 4
	gd = q + 40
	An = m.G0
	be = An - 32
	iz = 0
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = iz
	Gx = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(gd))) = Gx
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = iz
	Gy = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(gd)+8)) = Gy
	*(*int64)(unsafe.Add(a, uint32(be)+24)) = iz
	Gz = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(gd)+16)) = Gz
	*(*int64)(unsafe.Add(a, uint32(q)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+64)) = 34359738368
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = mJ
	Ao = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q)+80)), base.Ui32(int32(1))))
	if aH == mJ {
		goto hs
	}
	As = 0
	At = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aH))), base.Ui32(int32(1))))
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if dn == As {
		goto B
	}
	Au = 0
	Av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dn)))))
	if Av == Au {
		goto r
	}
	mM = 1
	Aw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dn))), base.Ui32(mM)))
	if Aw != mM {
		goto B
	}
	U = dn
ht:
	ge = *(*int32)(unsafe.Add(a, uint32(U)+152))
	if ge == 0 {
		goto aI
	}
	mN = 1
	Ax = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ge))), base.Ui32(mN)))
	if Ax != mN {
		goto aI
	}
	m.StepsLeft = b - 1
	Ay = Fn2132(m, ge)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Ay)
	a = m.M
	b = m.StepsLeft
aI:
	m.StepsLeft = b - 1
	Fn3245(m, U+148)
	a = m.M
	b = m.StepsLeft
	gf = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if gf == 0 {
		goto aJ
	}
	mO = 1
	Az = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(gf))), base.Ui32(mO)))
	if Az != mO {
		goto aJ
	}
	m.StepsLeft = b - 1
	AA = Fn1119(m, gf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, AA)
	a = m.M
	b = m.StepsLeft
aJ:
	gg = U + 20
	m.StepsLeft = b - 1
	Fn2610(m, gg)
	a = m.M
	b = m.StepsLeft
	mP = *(*int32)(unsafe.Add(a, uint32(U)+36))
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = 0
	if mP != 0 {
		goto hu
	}
hv:
	mQ = *(*int32)(unsafe.Add(a, uint32(U)+28))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = 0
	if mQ != 0 {
		goto hw
	}
hx:
	mR = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	if mR != 0 {
		goto hy
	}
hz:
	mS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	if mS != 0 {
		goto hA
	}
hB:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
B:
	gh = *(*int32)(unsafe.Add(a, uint32(q)))
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+12)))
	if AC == 1 {
		goto hC
	}
	of = 1
hD:
	og = l0
	Q = q
	oh = l3
	dA = aH
	oi = l8
	dB = c
	g2 = E
	oj = k
	dC = y
	ok = of
hE:
	if ok == 0 {
		goto hF
	}
	p = og
	h = Q
	ak = oh
	bh = dA
	al = oi
	j = dB
	g4 = g2
	ow = oj
	bi = dC
	goto fa
hr:
	Al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Am = 1
	*(*uint8)(unsafe.Add(a, uint32(Al)+73)) = uint8(Am)
	z = aH
	at = c
	au = E
	av = y
	goto i
hs:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = mK
	if dm == mK {
		goto B
	}
	Ap = 0
	Aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dm)))))
	if Aq == Ap {
		goto r
	}
	mL = 1
	Ar = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dm))), base.Ui32(mL)))
	if Ar == mL {
		U = dm
		goto ht
	}
	goto B
hu:
	m.StepsLeft = b - 1
	Fn2133(m, mP)
	a = m.M
	b = m.StepsLeft
	goto hv
hw:
	m.StepsLeft = b - 1
	Fn2133(m, mQ)
	a = m.M
	b = m.StepsLeft
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn2133(m, mR)
	a = m.M
	b = m.StepsLeft
	goto hz
hA:
	m.StepsLeft = b - 1
	AB = Fn2131(m, mS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, AB)
	a = m.M
	b = m.StepsLeft
	goto hB
hG:
	Be = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(Be)
	og = l0
	Q = q
	oh = l3
	dA = aH
	oi = l8
	dB = c
	g2 = E
	oj = k
	dC = y
	ok = 0
	goto hE
hC:
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+76))
	do = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(do) < uint32(gi) {
		goto hH
	}
	gw = gh
	nj = gi
hI:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = nj
	nk = 16
	r = q + nk
	nl = gw + 84
	nm = *(*int32)(unsafe.Add(a, uint32(gw)+84))
	AL = m.G0
	bf = AL - nk
	m.G0 = bf
	dv = nm - 1
	if dv == 0 {
		goto hJ
	}
	if 536870912 < uint32(dv) {
		goto aK
	}
	nn = 1
	no = 2
	np = 3
	AM = base.I32_div_u_s(dv<<(uint(no)%32)|no, np)
	if uint32(dv) < uint32(np) {
		goto hK
	}
	gx = nn << (uint(0-base.I32_clz(AM-nn)) % 32)
hL:
	AN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if AN != 0 {
		goto hM
	}
hN:
	m.StepsLeft = b - 1
	AP = Fn2608(m, r, gx)
	a = m.M
	b = m.StepsLeft
	if AP == 2 {
		goto aK
	}
hO:
	dw = 1
	gy = 40
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(nl)))
	if uint32(AQ) <= uint32(dw) {
		goto hQ
	}
	AR = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	AS = *(*int32)(unsafe.Add(a, uint32(AR+gy)))
	nq = 1
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = AS + nq
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dw
	nr = bf + 8
	dx = 0
	AT = m.G0
	F = AT - 16
	m.G0 = F
	ns = -2
	gz = bf + 12
	nt = *(*int32)(unsafe.Add(a, uint32(gz)))
	nu = nt * -1640531527
	if uint32(nu) <= uint32(nq) {
		goto hR
	}
	N = nu & ns
hS:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bg == 0 {
		goto hT
	}
	sE = *(*int64)(unsafe.Add(a, uint32(r)))
	nv = base.I32_wrap_i64(sE) & 255
	gA = int32(uint32(N) >> (uint(nv) % 32))
	nw = 2
	gB = bg + gA<<(uint(nw)%32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = gB
	nx = 32 - nv
	ny = bg + int32(1)<<(uint(nx)%32)<<(uint(nw)%32) + gA<<3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ny
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if gC == 0 {
		goto hU
	}
	if gC&-2 != N {
		goto aL
	}
	AU = *(*int32)(unsafe.Add(a, uint32(ny)))
	if AU != nt {
		goto aL
	}
	GB = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dy = bg
	ek = GB
aM:
	gL = base.I32_wrap_i64(int64(uint64(ek) >> 32))
	gM = base.I32_wrap_i64(ek)
	if gM == 0 {
		nH = gL
		nI = dy
		goto aN
	}
	AY = *(*int32)(unsafe.Add(a, uint32(gL)))
	if uint32(AY) < 2 {
		bO = gL
		bP = gM
		nJ = dy
		goto aO
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = AZ
	bQ = 1
C:
	m.G0 = F + 16
	if bQ == 0 {
		goto hV
	}
	od = 1
	oe = dw + od
	if nm != oe {
		dw = oe
		gy = gy + 36
		goto hP
	}
	dz = od
K:
	m.G0 = bf + 16
	of = dz
	goto hD
hH:
	bN = gi - do
	AD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(AD-do) < uint32(bN) {
		goto hW
	}
	nd = do
hX:
	AI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ne = 2
	du = AI + nd<<(uint(ne)%32)
	nf = du + bN<<(uint(ne)%32)
	ng = du + 4
	if uint32(ng) < uint32(nf) {
		goto hY
	}
	nh = ng
hZ:
	ni = (nh+(du^-1))&-4 + 4
	if ni != 0 {
		goto h0
	}
h1:
	AJ = *(*int32)(unsafe.Add(a, uint32(q)))
	AK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gw = AJ
	nj = AK + bN
	goto hI
hW:
	ap = q + 4
	mT = 0
	mU = 1
	if bN != mU {
		goto h2
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gl == 4 {
		gr = mU
		goto aP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if dp == 0 {
		gm = mT
		dr = gl
		ds = 1
		goto aQ
	}
	if 268435455 < uint32(dp) {
		dt = 0
		goto L
	}
	dq = 1
	m0 = 3
	m1 = dp << (uint(m0) % 32)
	gm = dq
	dr = gl
	ds = dp<<(uint(dq)%32) | base.B2i32(uint32(m0) < uint32(dq<<(uint(0-base.I32_clz(m1-dq))%32)-m1))
aQ:
	m.StepsLeft = b - 1
	gn = Fn1061(m, ds<<2)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		dt = mT
		goto L
	}
	if gm == 0 {
		goto h3
	}
	gp = gn
	gq = dr
h4:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gq)))))
	*(*int32)(unsafe.Add(a, uint32(gp))) = AE
	m2 = 4
	m3 = gq + m2
	m4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	AF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if uint32(m3) < uint32(m4+AF<<2) {
		gp = gp + m2
		gq = m3
		goto h4
	}
	m5 = m4
h5:
	m.StepsLeft = b - 1
	Fn1062(m, m5)
	a = m.M
	b = m.StepsLeft
	nb = gn
	nc = ds
h6:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = nc
	*(*int32)(unsafe.Add(a, uint32(ap))) = nb
	gv = 1
aR:
	dt = gv
L:
	if dt == 0 {
		goto hG
	}
	AH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	nd = AH
	goto hX
aP:
	m6 = 0
	m.StepsLeft = b - 1
	gs = Fn1061(m, gr<<2)
	a = m.M
	b = m.StepsLeft
	if gs == m6 {
		dt = m6
		goto L
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if m7 != 0 {
		goto h7
	}
h8:
	nb = gs
	nc = gr
	goto h6
h2:
	gj = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gk = gj + bN
	if base.B2i32(uint32(gk) < uint32(gj))|base.B2i32(268435455 < uint32(gk)) != 0 {
		gv = 0
		goto aR
	}
	mV = 0
	mW = 2
	mX = (mV - base.I32_clz(gk<<(uint(mW)%32)-1)) & 31
	if uint32(mX) < uint32(mW) {
		gv = mV
		goto aR
	}
	mY = int32(uint32(int32(1)<<(uint(mX)%32)) >> 2)
	mZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if mZ != 4 {
		gm = gj
		dr = mZ
		ds = mY
		goto aQ
	}
	gr = mY
	goto aP
h3:
	m5 = dr
	goto h5
h7:
	m8 = 4
	gt = gs
	gu = m8
h9:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gu)))))
	*(*int32)(unsafe.Add(a, uint32(gt))) = AG
	m9 = 4
	na = gu + m9
	if uint32(na) < uint32(m7<<2+m8) {
		gt = gt + m9
		gu = na
		goto h9
	}
	goto h8
hY:
	nh = nf
	goto hZ
h0:
	base.MemoryFill(m, du, int32(0), ni)
	goto h1
hJ:
	dz = 1
	goto K
hQ:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(Bd)
	dz = 0
	goto K
hK:
	gx = 4
	goto hL
hM:
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(gx) <= uint32(int32(1)<<(uint(32-AO)%32)) {
		goto hO
	}
	goto hN
hR:
	N = ns
	goto hS
aO:
	if N == 0 {
		bQ = dx
		goto C
	}
	if bP == 0 {
		goto ia
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if A3 == 1 {
		goto ib
	}
	nW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	A5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	nX = 32 - A6
	nY = int32(1) << (uint(nX) % 32)
	if nJ != 0 {
		goto ic
	}
	gU = 0
id:
	if uint32(nW+A5) < uint32(int32(uint32(gU*3)>>2)) {
		aV = bO
		aI = bP
		aW = N
		goto o
	}
	nZ = 2
	if uint32(nW) < uint32(int32(uint32(gU)>>(uint(nZ)%32))) {
		goto ie
	}
	n0 = nY
ig:
	m.StepsLeft = b - 1
	A7 = Fn2608(m, r, n0)
	a = m.M
	b = m.StepsLeft
	switch A7 - 1 {
	case 0:
		goto ih
	case 1:
		bQ = dx
		goto C
	default:
		aV = bO
		aI = bP
		aW = N
	}
o:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	A9 = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = A9
	Ba = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Ba
	oc = 1
	Bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Bb + oc
	bQ = oc
	goto C
aN:
	bO = nH
	bP = 0
	nJ = nI
	goto aO
hT:
	nH = dx
	nI = 0
	goto aN
hU:
	GA = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dy = bg
	ek = GA
	goto aM
aL:
	nz = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(nz)
	nA = -1
	GC = *(*int64)(unsafe.Add(a, uint32(F)))
	nB = gA
	gD = 1
	gE = gC
	gF = bg
	nC = gB
	nD = nz
	iA = sE
	iB = GC
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nD != 0 {
		gG = F
		aU = gF
		ei = iA
		ej = iB
		gH = 1
		goto aS
	}
	if gE == 1 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(nC))) = gE | 1
	GE = *(*int64)(unsafe.Add(a, uint32(r)))
	AV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gG = F + 8
	aU = AV
	ei = GE
	ej = iB
	gH = 0
aS:
	gI = (nB + gD) & int32(int64(nA<<(uint(nx)%32))^int64(nA))
	gJ = aU + gI<<2
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = gJ
	if aU != 0 {
		goto ik
	}
	nE = 0
il:
	nF = aU + nE<<2 + gI<<3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = nF
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if gK != 0 {
		goto im
	}
	nG = gG
in:
	*(*int64)(unsafe.Add(a, uint32(F))) = ej
	GF = *(*int64)(unsafe.Add(a, uint32(nG)))
	dy = aU
	ek = GF
	goto aM
ij:
	GD = *(*int64)(unsafe.Add(a, uint32(F)+8))
	gG = F
	aU = gF
	ei = iA
	ej = GD
	gH = 1
	goto aS
ik:
	nE = int32(1) << (uint(32-base.I32_wrap_i64(ei)&255) % 32)
	goto il
aT:
	nB = gI
	gD = gD + 1
	gE = gK
	gF = aU
	nC = gJ
	nD = gH
	iA = ei
	iB = ej
	goto ii
im:
	if gK&-2 != N {
		goto aT
	}
	AW = *(*int32)(unsafe.Add(a, uint32(nF)))
	AX = *(*int32)(unsafe.Add(a, uint32(gz)))
	if AW != AX {
		goto aT
	}
	nG = F + 8
	goto in
ia:
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	A1 = Fn2608(m, r, int32(1)<<(uint(32-A0)%32))
	a = m.M
	b = m.StepsLeft
	if A1 == 2 {
		bQ = dx
		goto C
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	nL = 32 - nK
	gN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gO = int32(uint32(N) >> (uint(nK) % 32))
	nM = 2
	gP = gN + gO<<(uint(nM)%32)
	nN = *(*int32)(unsafe.Add(a, uint32(gP)))
	if uint32(nN) < uint32(nM) {
		goto io
	}
	nP = -1
	nQ = gP
	nR = gO
	nS = nN
	gQ = 1
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = 1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS | gR
	nT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gS = int32(int64(nP<<(uint(nL)%32))^int64(nP)) & (nR + gQ)
	gT = nT + gS<<2
	nU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if uint32(gR) < uint32(nU) {
		nQ = gT
		nR = gS
		nS = nU
		gQ = gQ + gR
		goto ip
	}
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aV = gT
	aI = nT + int32(1)<<(uint(32-A2)%32)<<2 + gS<<3
	aW = N
	goto o
io:
	if gN != 0 {
		goto iq
	}
	nO = 0
ir:
	aV = gP
	aI = gN + nO<<2 + gO<<3
	aW = N
	goto o
iq:
	nO = int32(1) << (uint(nL) % 32)
	goto ir
ib:
	A4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	nV = 1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A4 - nV
	aV = bO
	aI = bP
	aW = N | nV
	goto o
ic:
	gU = nY
	goto id
ih:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n2 = 32 - n1
	gV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gW = int32(uint32(N) >> (uint(n1) % 32))
	n3 = 2
	gX = gV + gW<<(uint(n3)%32)
	n4 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if uint32(n4) < uint32(n3) {
		goto is
	}
	n6 = -1
	n7 = gX
	n8 = gW
	n9 = n4
	gY = 1
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = 1
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 | gZ
	oa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g0 = int32(int64(n6<<(uint(n2)%32))^int64(n6)) & (n8 + gY)
	g1 = oa + g0<<2
	ob = *(*int32)(unsafe.Add(a, uint32(g1)))
	if uint32(gZ) < uint32(ob) {
		n7 = g1
		n8 = g0
		n9 = ob
		gY = gY + gZ
		goto it
	}
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aV = g1
	aI = oa + int32(1)<<(uint(32-A8)%32)<<2 + g0<<3
	aW = N
	goto o
ie:
	n0 = nZ << (uint(nX) % 32)
	goto ig
is:
	if gV != 0 {
		goto iu
	}
	n5 = 0
iv:
	aV = gX
	aI = gV + n5<<2 + gW<<3
	aW = N
	goto o
iu:
	n5 = int32(1) << (uint(n2) % 32)
	goto iv
hV:
	Bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(Bc)
	dz = 0
	goto K
hF:
	Bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+80))))
	if Bf == 0 {
		goto r
	}
	ol = 1
	Bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q)+80)), base.Ui32(ol)))
	if Bg != ol {
		rF = dA
		rG = dB
		rH = dC
		goto aH
	}
	om = 0
	Bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if Bh != 0 {
		goto iw
	}
ix:
	or = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	if or != 8 {
		goto iy
	}
iz:
	m.StepsLeft = b - 1
	os = Fn932(m, Q+40)
	a = m.M
	b = m.StepsLeft
	if os == 0 {
		goto iA
	}
	Bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(Bs+40))) = os
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
iB:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	z = dA
	at = dB
	au = g2
	av = dC
	goto i
iC:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
iw:
	g3 = om
	on = om
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	oo = 0
	dD = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(Bi+g3))), base.Ui32(oo)))
	if dD == oo {
		goto aU
	}
	Bj = 0
	Bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dD)))))
	if Bk == Bj {
		goto iC
	}
	op = 1
	Bl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dD))), base.Ui32(op)))
	if Bl != op {
		goto aU
	}
	m.StepsLeft = b - 1
	Bm = Fn2964(m, dD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Bm)
	a = m.M
	b = m.StepsLeft
aU:
	oq = on + 1
	Bn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(oq) < uint32(Bn) {
		g3 = g3 + 4
		on = oq
		goto iD
	}
	goto ix
iy:
	m.StepsLeft = b - 1
	Fn1062(m, or)
	a = m.M
	b = m.StepsLeft
	goto iz
iE:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	ot = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if ot != 0 {
		goto iF
	}
iG:
	ou = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ou != 4 {
		goto iH
	}
iI:
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dE == 0 {
		goto aV
	}
	Bo = 0
	Bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dE)))))
	if Bp == Bo {
		goto iE
	}
	ov = 1
	Bq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dE))), base.Ui32(ov)))
	if Bq != ov {
		goto aV
	}
	m.StepsLeft = b - 1
	Br = Fn2964(m, dE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Br)
	a = m.M
	b = m.StepsLeft
aV:
	goto iB
iF:
	m.StepsLeft = b - 1
	Fn1062(m, ot)
	a = m.M
	b = m.StepsLeft
	goto iG
iH:
	m.StepsLeft = b - 1
	Fn1062(m, ou)
	a = m.M
	b = m.StepsLeft
	goto iI
y:
	if al == 0 {
		goto hq
	}
	if h != 0 {
		goto iJ
	}
	re = 0
	*(*int32)(unsafe.Add(a, uint32(j)+2776)) = re
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(j)+2760)) = cd
	*(*int64)(unsafe.Add(a, uint32(j)+2765)) = cd
	*(*int32)(unsafe.Add(a, uint32(j)+2820)) = re
	*(*int64)(unsafe.Add(a, uint32(j)+2780)) = cd
	*(*int64)(unsafe.Add(a, uint32(j)+2788)) = cd
	*(*int64)(unsafe.Add(a, uint32(j)+2796)) = cd
	ES = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(j)+2828)) = ES
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+124))
	A = j + 2780
	rf = 512
	ET = m.G0
	bZ = ET - 16
	m.G0 = bZ
	EU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if EU != 0 {
		goto aW
	}
iK:
	EX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if EX != 0 {
		goto iL
	}
iM:
	E0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if E0 != 0 {
		goto iN
	}
iO:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = rf
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = rf
	id = 0
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = id
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = id
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = id
	m.G0 = bZ + 16
	*(*int32)(unsafe.Add(a, uint32(j)+2832)) = h9
	if h9 != 0 {
		goto iP
	}
iQ:
	*(*int64)(unsafe.Add(a, uint32(j)+2908)) = 0
	aN = 17179869184
	*(*int64)(unsafe.Add(a, uint32(j)+2900)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+2892)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+2884)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(j)+2876)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+2868)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+2860)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+2852)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+2844)) = aN
	*(*int64)(unsafe.Add(a, uint32(j)+2836)) = aN
	rs = 1
	*(*int32)(unsafe.Add(a, uint32(j)+2768)) = rs
	af = j + 2760
	m.StepsLeft = b - 1
	Fn3234(m, af, ow)
	a = m.M
	b = m.StepsLeft
	E4 = m.G0
	Z = E4 - 16
	m.G0 = Z
	ie = *(*int32)(unsafe.Add(a, uint32(p)+76))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ie
	if ie != 0 {
		goto iR
	}
iS:
	m.StepsLeft = b - 1
	E5 = Fn3236(m, p, ak, af, al)
	a = m.M
	b = m.StepsLeft
	ig = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ig != 0 {
		goto iT
	}
iU:
	ih = 0
	if E5 == ih {
		ii = ih
		goto aX
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(af)+72))
	m.StepsLeft = b - 1
	Fa = Fn6904(m, E9, p)
	a = m.M
	b = m.StepsLeft
	if Fa == 0 {
		ii = ih
		goto aX
	}
	ru = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fb = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z + 4
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Fb
	rv = p + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = rv
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ru
	rw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(rw)+17)))
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(rw)+16)))
	if Fc|Fd == 0 {
		goto iV
	}
	rx = ru
	ry = rv
iW:
	*(*int32)(unsafe.Add(a, uint32(ry))) = rx
	ii = 1
aX:
	m.G0 = Z + 16
	ij = *(*int32)(unsafe.Add(a, uint32(af)+152))
	if ij == 0 {
		goto aY
	}
	rz = 1
	Fg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ij))), base.Ui32(rz)))
	if Fg != rz {
		goto aY
	}
	m.StepsLeft = b - 1
	Fh = Fn2132(m, ij)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Fh)
	a = m.M
	b = m.StepsLeft
aY:
	m.StepsLeft = b - 1
	Fn3245(m, j+2908)
	a = m.M
	b = m.StepsLeft
	ik = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if ik == 0 {
		goto aZ
	}
	rA = 1
	Fi = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ik))), base.Ui32(rA)))
	if Fi != rA {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fj = Fn1119(m, ik)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Fj)
	a = m.M
	b = m.StepsLeft
aZ:
	il = j + 2780
	m.StepsLeft = b - 1
	Fn2610(m, il)
	a = m.M
	b = m.StepsLeft
	rB = *(*int32)(unsafe.Add(a, uint32(af)+36))
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = 0
	if rB != 0 {
		goto iX
	}
iY:
	rC = *(*int32)(unsafe.Add(a, uint32(af)+28))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = 0
	if rC != 0 {
		goto iZ
	}
i0:
	rD = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	if rD != 0 {
		goto i1
	}
i2:
	rE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 0
	if rE != 0 {
		goto i3
	}
i4:
	if ii != 0 {
		z = bh
		at = j
		au = rs
		av = bi
		goto i
	}
	rF = bh
	rG = j
	rH = bi
	goto aH
i5:
	if p == 0 {
		goto y
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(Dj)+18)))
	if Dk != 1 {
		goto y
	}
	ql = *(*int32)(unsafe.Add(a, uint32(p)+112))
	Dl = m.G0
	K = Dl - 32
	m.G0 = K
	qm = 25954296
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = qm
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4294967296
	qn = K + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = qn
	m.StepsLeft = b - 1
	qo = Fn1044(m, qm)
	a = m.M
	b = m.StepsLeft
	if qo == 0 {
		goto i6
	}
	it = qo
	goto E
i7:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = R + 32
	goto i5
fb:
	Bw = *(*int32)(unsafe.Add(a, uint32(p)+88))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(Bw)+832)))
	if Bx&4 != 0 {
		goto e
	}
	By = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if By&1 != 0 {
		goto e
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if Bz&1 == 0 {
		goto e
	}
	BA = *(*int32)(unsafe.Add(a, uint32(p)+112))
	oy = BA
	goto fc
i8:
	if aX != 0 {
		goto i9
	}
ja:
	Dg = *(*int32)(unsafe.Add(a, uint32(n)))
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+8))
	m.StepsLeft = b - 1
	Di = m.T0[Dh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	w = Fn1061(m, 844)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto jb
	}
	bq = 137438953472
	*(*int64)(unsafe.Add(a, uint32(w)+144)) = bq
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = bq
	*(*int64)(unsafe.Add(a, uint32(w)+284)) = bq
	*(*int64)(unsafe.Add(a, uint32(w)+424)) = bq
	*(*int64)(unsafe.Add(a, uint32(w)+564)) = bq
	*(*int64)(unsafe.Add(a, uint32(w)+704)) = bq
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(w)+840)) = oM
	BV = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+104)) = uint8(BV)
	*(*int32)(unsafe.Add(a, uint32(G)+100)) = w
	oN = 12
	*(*int32)(unsafe.Add(a, uint32(w))) = w + oN
	*(*int32)(unsafe.Add(a, uint32(w)+140)) = w + 152
	*(*int32)(unsafe.Add(a, uint32(w)+280)) = w + 292
	*(*int32)(unsafe.Add(a, uint32(w)+420)) = w + 432
	*(*int32)(unsafe.Add(a, uint32(w)+560)) = w + 572
	*(*int32)(unsafe.Add(a, uint32(w)+700)) = w + 712
	g6 = V + oN
	sC = 40
	dI = n + sC
	aJ = h + sC
	m.StepsLeft = b - 1
	oO = Fn1044(m, aJ)
	a = m.M
	b = m.StepsLeft
	if oO == oM {
		goto jc
	}
	it = oO
	goto E
fd:
	oz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	if oz != 0 {
		W = oz
		goto fe
	}
	goto z
jd:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto z
je:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	g5 = oC
	oD = oC
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	oE = 0
	dG = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(BK+g5))), base.Ui32(oE)))
	if dG == oE {
		goto a0
	}
	BL = 0
	BM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dG)))))
	if BM == BL {
		goto je
	}
	oF = 1
	BN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dG))), base.Ui32(oF)))
	if BN != oF {
		goto a0
	}
	m.StepsLeft = b - 1
	BO = Fn2964(m, dG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, BO)
	a = m.M
	b = m.StepsLeft
a0:
	oG = oD + 1
	BP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(oG) < uint32(BP) {
		g5 = g5 + 4
		oD = oG
		goto jf
	}
	goto fg
fh:
	m.StepsLeft = b - 1
	Fn1062(m, oH)
	a = m.M
	b = m.StepsLeft
	goto fi
jg:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	oJ = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if oJ != 0 {
		goto jh
	}
ji:
	oK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if oK != 4 {
		goto jj
	}
jk:
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	if dH == 0 {
		goto a1
	}
	BQ = 0
	BR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dH)))))
	if BR == BQ {
		goto jg
	}
	oL = 1
	BS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dH))), base.Ui32(oL)))
	if BS != oL {
		goto a1
	}
	m.StepsLeft = b - 1
	BT = Fn2964(m, dH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, BT)
	a = m.M
	b = m.StepsLeft
a1:
	goto jd
jh:
	m.StepsLeft = b - 1
	Fn1062(m, oJ)
	a = m.M
	b = m.StepsLeft
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn1062(m, oK)
	a = m.M
	b = m.StepsLeft
	goto jk
jl:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8584759
	base.Wasm_trap_unreachable()
	for {
	}
jm:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = V + 16
	goto i8
jb:
	*(*int32)(unsafe.Add(a, uint32(G)+100)) = 0
	aX = O
	goto j
jn:
	pA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if pA == 0 {
		aX = O
		goto j
	}
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if Cl != 0 {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = pA
	Cm = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(Cm)
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 0
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+18)))
	switch Cn {
	case 0:
		goto jo
	case 1, 2:
		goto jp
	case 3:
		goto jq
	case 4:
		goto jl
	default:
	}
M:
	pD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if pD != 0 {
		goto jr
	}
	bl = O
js:
	aK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aK == 0 {
		aX = bl
		goto j
	}
	pE = aK + 40
	m.StepsLeft = b - 1
	pF = Fn1044(m, pE)
	a = m.M
	b = m.StepsLeft
	if pF == 0 {
		goto jt
	}
	Cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(Cy+40))) = pF
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ju:
	Cj = m.G0
	dV = Cj - 16
	m.G0 = dV
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = po
	*(*int32)(unsafe.Add(a, uint32(dV))) = hr
	m.StepsLeft = b - 1
	Ck = Fn10873(m, 8584077, dV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = Ck
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	Ch = m.G0
	dU = Ch - 16
	m.G0 = dU
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = pj
	*(*int32)(unsafe.Add(a, uint32(dU))) = hp
	m.StepsLeft = b - 1
	Ci = Fn10873(m, 8584077, dU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = Ci
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	oP = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if oP != 0 {
		goto jw
	}
	ae = h + 68
	oR = *(*int32)(unsafe.Add(a, uint32(h)))
	BX = *(*int32)(unsafe.Add(a, uint32(oR)+76))
	g7 = BX - 1
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if uint32(dJ) < uint32(g7) {
		goto jx
	}
	hl = oR
	pa = g7
jy:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = pa
	B3 = *(*int32)(unsafe.Add(a, uint32(hl)+76))
	if B3 != 0 {
		goto jz
	}
jA:
	*(*int32)(unsafe.Add(a, uint32(g6))) = h
	Ca = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ps = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = Ca + ps
	Cb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+80)), base.Ui32(ps)))
a3:
	ht = 0
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	pt = dR & 128
	Cd = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	pu = dR & 15
	if pu == ht {
		hv = ht
		hw = ht
		goto N
	}
	pv = m.G1
	dS = pv + 52
	Ce = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	pw = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if Ce != pw&1073741823 {
		hA = 63
		goto O
	}
	if dR&3 != 1 {
		goto a4
	}
	px = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if px == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = px - 1
	hB = 0
jB:
	if hB != 0 {
		iv = hB
		goto D
	}
	goto jn
jw:
	*(*int32)(unsafe.Add(a, uint32(g6))) = h
	oQ = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = oP + oQ
	BW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+80)), base.Ui32(oQ)))
	goto a3
jC:
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	Cc = 1
	*(*uint8)(unsafe.Add(a, uint32(dI)+73)) = uint8(Cc)
	goto a3
jx:
	bR = g7 - dJ
	BY = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if uint32(BY-dJ) < uint32(bR) {
		goto jD
	}
	o4 = dJ
jE:
	B0 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	o5 = 3
	dN = B0 + o4<<(uint(o5)%32)
	o6 = dN + bR<<(uint(o5)%32)
	o7 = dN + 8
	if uint32(o7) < uint32(o6) {
		goto jF
	}
	o8 = o7
jG:
	o9 = (o8+(dN^-1))&-8 + 8
	if o9 != 0 {
		goto jH
	}
jI:
	B1 = *(*int32)(unsafe.Add(a, uint32(h)))
	B2 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	hl = B1
	pa = B2 + bR
	goto jy
jD:
	g8 = 1
	if bR != g8 {
		goto jJ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hb == 8 {
		hg = g8
		goto a5
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bS == 0 {
		goto jK
	}
	if 134217727 < uint32(bS) {
		goto jL
	}
	hc = 1
	oX = bS << 4
	dK = bS
	bT = hb
	dL = bS<<(uint(hc)%32) | base.B2i32(7 < uint32(hc<<(uint(0-base.I32_clz(oX-hc))%32)-oX))
a6:
	m.StepsLeft = b - 1
	hd = Fn1061(m, dL<<3)
	a = m.M
	b = m.StepsLeft
	if hd == 0 {
		goto jM
	}
	if dK != 0 {
		goto jN
	}
jO:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(ae))) = hd
jP:
	hk = 1
a7:
	dM = hk
P:
	if dM == 0 {
		goto jC
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(h)+72))
	o4 = BZ
	goto jE
a5:
	m.StepsLeft = b - 1
	hh = Fn1061(m, hg<<3)
	a = m.M
	b = m.StepsLeft
	if hh == 0 {
		goto jQ
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if o0 != 0 {
		goto jR
	}
jS:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(ae))) = hh
	goto jP
jJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ha = bR + g9
	if base.B2i32(uint32(ha) < uint32(g9))|base.B2i32(134217727 < uint32(ha)) != 0 {
		hk = 0
		goto a7
	}
	oS = 0
	oT = 3
	oU = (oS - base.I32_clz(ha<<(uint(oT)%32)-1)) & 31
	if uint32(oU) < uint32(oT) {
		hk = oS
		goto a7
	}
	oV = int32(uint32(int32(1)<<(uint(oU)%32)) >> 3)
	oW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if oW != 8 {
		dK = g9
		bT = oW
		dL = oV
		goto a6
	}
	hg = oV
	goto a5
jK:
	dK = 0
	bT = hb
	dL = g8
	goto a6
jL:
	dM = 0
	goto P
jM:
	dM = 0
	goto P
jN:
	he = bT
	hf = hd
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GG = *(*int64)(unsafe.Add(a, uint32(he)))
	*(*int64)(unsafe.Add(a, uint32(hf))) = GG
	oY = 8
	oZ = he + oY
	if uint32(oZ) < uint32(bT+dK<<3) {
		he = oZ
		hf = hf + oY
		goto jT
	}
	goto jO
jQ:
	dM = 0
	goto P
jR:
	o1 = 8
	hi = o1
	hj = hh
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GH = *(*int64)(unsafe.Add(a, uint32(hi)))
	*(*int64)(unsafe.Add(a, uint32(hj))) = GH
	o2 = 8
	o3 = hi + o2
	if uint32(o3) < uint32(o0<<3+o1) {
		hi = o3
		hj = hj + o2
		goto jU
	}
	goto jS
jF:
	o8 = o6
	goto jG
jH:
	base.MemoryFill(m, dN, int32(0), o9)
	goto jI
jz:
	dO = hl
	bk = 0
jV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(dO)+80))
	dP = B4 + bk*20
	if bk != 0 {
		goto jW
	}
jX:
	pd = *(*int32)(unsafe.Add(a, uint32(dO)+92))
	hm = *(*int32)(unsafe.Add(a, uint32(dP)))
	if uint32(pd) < uint32(hm) {
		goto a2
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	B5 = base.B2i32(dQ == -1)
	pe = pd - hm
	if base.B2i32(B5 == 0)&base.B2i32(uint32(pe) < uint32(dQ)) != 0 {
		goto a2
	}
	if dQ == -1 {
		goto jY
	}
	bU = dQ
jZ:
	pf = *(*int32)(unsafe.Add(a, uint32(dO)+96))
	if pf != 0 {
		goto j0
	}
	hn = 4
j1:
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+18)))
	if B6&4 != 0 {
		goto j2
	}
	if bU == 0 {
		goto t
	}
	hq = hn
	pm = 0
j3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = *(*int32)(unsafe.Add(a, uint32(hq)))
	if pn&-268435456 != 1879048192 {
		goto t
	}
	hr = pn&268435455 - 1
	po = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if uint32(po) <= uint32(hr) {
		goto ju
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	pp = B8 + hr<<3
	hs = pm + 1
	*(*int32)(unsafe.Add(a, uint32(pp)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(pp))) = bk
	if hs != bU {
		hq = hq + 4
		pm = hs
		goto j3
	}
t:
	pq = bk + 1
	pr = *(*int32)(unsafe.Add(a, uint32(h)))
	B9 = *(*int32)(unsafe.Add(a, uint32(pr)+76))
	if uint32(pq) < uint32(B9) {
		dO = pr
		bk = pq
		goto jV
	}
	goto jA
jW:
	pb = int32(*(*int16)(unsafe.Add(a, uint32(dP)+16)))
	pc = 0
	if base.B2i32(pb < pc)|base.B2i32(pb&96 == pc) != 0 {
		goto t
	}
	goto jX
jY:
	bU = pe
	goto jZ
j0:
	hn = pf + hm<<2
	goto j1
j2:
	if bU == 0 {
		goto t
	}
	ho = hn
	pg = bU
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = *(*int32)(unsafe.Add(a, uint32(ho)))
	if ph&-268435456 == 1879048192 {
		goto j5
	}
j6:
	pl = pg - 1
	if pl != 0 {
		ho = ho + 4
		pg = pl
		goto j4
	}
	goto t
j5:
	pi = ph & 268435455
	hp = pi - 1
	pj = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if uint32(pj) <= uint32(hp) {
		goto jv
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	pk = B7 + hp<<3
	*(*int32)(unsafe.Add(a, uint32(pk)+4)) = pi
	*(*int32)(unsafe.Add(a, uint32(pk))) = bk
	goto j6
O:
	hB = hA
	goto jB
N:
	hx = h + 44
j7:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	Cf = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(hx))), base.Ui32(hy), base.Ui32(hv)))
	if hy != Cf {
		goto j7
	}
	hz = 0
	if base.B2i32(pu == hz)|base.B2i32(pt == hz) == hz {
		goto j8
	}
j9:
	dT = 0
	if base.B2i32(Cd == dT)&base.B2i32(dT <= hy) != 0 {
		hA = dT
		goto O
	}
	Cg = base.AtomicNotify(m, hx, int32(0), int32(1))
	hA = dT
	goto O
a4:
	if pt != 0 {
		goto ka
	}
kb:
	py = pw << 1 & (dR << 29) >> 31 & 2147483647
	pz = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(pz))) = hu
	if hu == pv+124 {
		hv = py
		hw = dS
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(hu-4))) = pz
	hv = py
	hw = dS
	goto N
ka:
	*(*int32)(unsafe.Add(a, uint32(dS)+80)) = h + 56
	goto kb
j8:
	*(*int32)(unsafe.Add(a, uint32(hw)+80)) = 0
	goto j9
a8:
	Cs = *(*int32)(unsafe.Add(a, uint32(dW)))
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	m.StepsLeft = b - 1
	Cu = m.T0[Ct].(func(*base.Module, int32) int32)(m, dW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto M
jq:
	m.StepsLeft = b - 1
	bW = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(bW))) = 25498912
	*(*int64)(unsafe.Add(a, uint32(bW)+4)) = 12
kd:
	pC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bW
	if pC == 0 {
		goto M
	}
	dW = pC
	goto a8
jp:
	m.StepsLeft = b - 1
	bV = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = 25498968
	*(*int64)(unsafe.Add(a, uint32(bV)+4)) = 8
kf:
	pB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bV
	if pB != 0 {
		dW = pB
		goto a8
	}
	goto M
jo:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8610596
	base.Wasm_trap_unreachable()
	for {
	}
ke:
	Co = *(*int32)(unsafe.Add(a, uint32(dI)))
	Cp = 1
	*(*uint8)(unsafe.Add(a, uint32(Co)+73)) = uint8(Cp)
	goto kf
kc:
	Cq = *(*int32)(unsafe.Add(a, uint32(dI)))
	Cr = 1
	*(*uint8)(unsafe.Add(a, uint32(Cq)+73)) = uint8(Cr)
	goto kd
jr:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	Cv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Cv
	m.StepsLeft = b - 1
	Cw = Fn6457(m, pD, dI, V+4)
	a = m.M
	b = m.StepsLeft
	bl = Cw
	goto js
kg:
	X = *(*int32)(unsafe.Add(a, uint32(V)+12))
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = pJ
	if X == pJ {
		aX = bl
		goto j
	}
	CA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+80))))
	if CA == 0 {
		goto I
	}
	pK = 1
	CB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(X)+80)), base.Ui32(pK)))
	if CB == pK {
		goto kh
	}
ki:
	Y = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if Y == 0 {
		aX = bl
		goto j
	}
	CO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+80))))
	if CO == 0 {
		goto I
	}
	pV = 1
	CP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Y)+80)), base.Ui32(pV)))
	if CP != pV {
		aX = bl
		goto j
	}
	pW = 0
	CQ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if CQ != 0 {
		goto kj
	}
kk:
	p1 = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if p1 != 8 {
		goto kl
	}
km:
	m.StepsLeft = b - 1
	p2 = Fn932(m, Y+40)
	a = m.M
	b = m.StepsLeft
	if p2 == 0 {
		goto kn
	}
	C1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(C1+40))) = p2
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
ko:
	Cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(Cz+40))) = pI
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
jt:
	Cx = *(*int32)(unsafe.Add(a, uint32(aK)+64))
	pG = Cx - 1
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = pG
	if pG != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+72)) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	if pH == 8 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1062(m, pH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+68)) = 8
a9:
	m.StepsLeft = b - 1
	pI = Fn1046(m, pE)
	a = m.M
	b = m.StepsLeft
	if pI != 0 {
		goto ko
	}
	goto kg
kh:
	pL = 0
	CC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if CC != 0 {
		goto kp
	}
kq:
	pQ = *(*int32)(unsafe.Add(a, uint32(X)+68))
	if pQ != 8 {
		goto kr
	}
ks:
	m.StepsLeft = b - 1
	pR = Fn932(m, X+40)
	a = m.M
	b = m.StepsLeft
	if pR == 0 {
		goto kt
	}
	CN = m.G1
	*(*int32)(unsafe.Add(a, uint32(CN+40))) = pR
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
ku:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto ki
kv:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
kp:
	hC = pL
	pM = pL
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pN = 0
	dX = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(CD+hC))), base.Ui32(pN)))
	if dX == pN {
		goto ba
	}
	CE = 0
	CF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dX)))))
	if CF == CE {
		goto kv
	}
	pO = 1
	CG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dX))), base.Ui32(pO)))
	if CG != pO {
		goto ba
	}
	m.StepsLeft = b - 1
	CH = Fn2964(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, CH)
	a = m.M
	b = m.StepsLeft
ba:
	pP = pM + 1
	CI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(pP) < uint32(CI) {
		hC = hC + 4
		pM = pP
		goto kw
	}
	goto kq
kr:
	m.StepsLeft = b - 1
	Fn1062(m, pQ)
	a = m.M
	b = m.StepsLeft
	goto ks
kx:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	pS = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if pS != 0 {
		goto ky
	}
kz:
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if pT != 4 {
		goto kA
	}
kB:
	dY = *(*int32)(unsafe.Add(a, uint32(X)))
	if dY == 0 {
		goto bb
	}
	CJ = 0
	CK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY)))))
	if CK == CJ {
		goto kx
	}
	pU = 1
	CL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dY))), base.Ui32(pU)))
	if CL != pU {
		goto bb
	}
	m.StepsLeft = b - 1
	CM = Fn2964(m, dY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, CM)
	a = m.M
	b = m.StepsLeft
bb:
	goto ku
ky:
	m.StepsLeft = b - 1
	Fn1062(m, pS)
	a = m.M
	b = m.StepsLeft
	goto kz
kA:
	m.StepsLeft = b - 1
	Fn1062(m, pT)
	a = m.M
	b = m.StepsLeft
	goto kB
kC:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	aX = bl
	goto j
kD:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
kj:
	hD = pW
	pX = pW
kE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pY = 0
	dZ = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(CR+hD))), base.Ui32(pY)))
	if dZ == pY {
		goto bc
	}
	CS = 0
	CT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dZ)))))
	if CT == CS {
		goto kD
	}
	pZ = 1
	CU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dZ))), base.Ui32(pZ)))
	if CU != pZ {
		goto bc
	}
	m.StepsLeft = b - 1
	CV = Fn2964(m, dZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, CV)
	a = m.M
	b = m.StepsLeft
bc:
	p0 = pX + 1
	CW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(p0) < uint32(CW) {
		hD = hD + 4
		pX = p0
		goto kE
	}
	goto kk
kl:
	m.StepsLeft = b - 1
	Fn1062(m, p1)
	a = m.M
	b = m.StepsLeft
	goto km
kF:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
kn:
	p3 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if p3 != 0 {
		goto kG
	}
kH:
	p4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if p4 != 4 {
		goto kI
	}
kJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if d0 == 0 {
		goto bd
	}
	CX = 0
	CY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d0)))))
	if CY == CX {
		goto kF
	}
	p5 = 1
	CZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d0))), base.Ui32(p5)))
	if CZ != p5 {
		goto bd
	}
	m.StepsLeft = b - 1
	C0 = Fn2964(m, d0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, C0)
	a = m.M
	b = m.StepsLeft
bd:
	goto kC
kG:
	m.StepsLeft = b - 1
	Fn1062(m, p3)
	a = m.M
	b = m.StepsLeft
	goto kH
kI:
	m.StepsLeft = b - 1
	Fn1062(m, p4)
	a = m.M
	b = m.StepsLeft
	goto kJ
i9:
	hE = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if hE == 0 {
		goto be
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(hE)))
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+8))
	m.StepsLeft = b - 1
	C4 = m.T0[C3].(func(*base.Module, int32) int32)(m, hE)
	a = m.M
	b = m.StepsLeft
	if C4 != 0 {
		goto be
	}
	p6 = 25954296
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p6
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = 4294967296
	p7 = R + 24
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = p7
	m.StepsLeft = b - 1
	p8 = Fn1044(m, p6)
	a = m.M
	b = m.StepsLeft
	if p8 != 0 {
		it = p8
		goto E
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if C5 != bj {
		goto i7
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d1 + 248
	p9 = *(*int32)(unsafe.Add(a, uint32(d1)+252))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p9
	*(*int32)(unsafe.Add(a, uint32(p9))) = bj
	*(*int32)(unsafe.Add(a, uint32(d1)+252)) = bj
	m.StepsLeft = b - 1
	Fn6647(m, d1, R+12)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hF = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	qa = d2 & 128
	C6 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	qb = d2 & 15
	if qb == hF {
		hH = hF
		hI = hF
		goto Q
	}
	qc = m.G1
	d3 = qc + 52
	C7 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	qd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if C7 != qd&1073741823 {
		hM = 63
		goto R
	}
	if d2&3 != 1 {
		goto bf
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if qe == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = qe - 1
	hN = 0
kK:
	if hN != 0 {
		iv = hN
		goto D
	}
	Da = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if Da != 0 {
		goto kL
	}
kM:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	qk = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if qk == p7 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, qk)
	a = m.M
	b = m.StepsLeft
	goto e
be:
	goto ja
R:
	hN = hM
	goto kK
Q:
	hJ = aq + 4
kN:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	C8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(hJ))), base.Ui32(hK), base.Ui32(hH)))
	if hK != C8 {
		goto kN
	}
	hL = 0
	if base.B2i32(qb == hL)|base.B2i32(qa == hL) == hL {
		goto kO
	}
kP:
	d4 = 0
	if base.B2i32(C6 == d4)&base.B2i32(d4 <= hK) != 0 {
		hM = d4
		goto R
	}
	C9 = base.AtomicNotify(m, hJ, int32(0), int32(1))
	hM = d4
	goto R
bf:
	if qa != 0 {
		goto kQ
	}
kR:
	qf = qd << 1 & (d2 << 29) >> 31 & 2147483647
	qg = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	*(*int32)(unsafe.Add(a, uint32(qg))) = hG
	if hG == qc+124 {
		hH = qf
		hI = d3
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(hG-4))) = qg
	hH = qf
	hI = d3
	goto Q
kQ:
	*(*int32)(unsafe.Add(a, uint32(d3)+80)) = aq + 16
	goto kR
kO:
	*(*int32)(unsafe.Add(a, uint32(hI)+80)) = 0
	goto kP
kL:
	qh = 0
	hO = qh
	qi = qh
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Db = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Dc = *(*int32)(unsafe.Add(a, uint32(Db+hO)))
	Dd = *(*int32)(unsafe.Add(a, _consts[10]))
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+324))
	m.StepsLeft = b - 1
	m.T0[De].(func(*base.Module, int32))(m, Dc)
	a = m.M
	b = m.StepsLeft
	qj = qi + 1
	Df = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uint32(qj) < uint32(Df) {
		hO = hO + 4
		qi = qj
		goto kS
	}
	goto kM
S:
	as = *(*int32)(unsafe.Add(a, uint32(K)+20))
	hV = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(as)))
	qC = d5 & 128
	Dx = *(*int32)(unsafe.Add(a, uint32(as)+8))
	qD = d5 & 15
	if qD == hV {
		hX = hV
		hY = hV
		goto T
	}
	qE = m.G1
	d6 = qE + 52
	Dy = *(*int32)(unsafe.Add(a, uint32(d6)+20))
	qF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if Dy != qF&1073741823 {
		h2 = 63
		goto U
	}
	if d5&3 != 1 {
		goto bg
	}
	qG = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if qG == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = qG - 1
	h3 = 0
kT:
	if h3 == 0 {
		goto kU
	}
	iv = h3
	goto D
i6:
	qp = *(*int32)(unsafe.Add(a, _consts[10]))
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+376)))
	if Dm != 1 {
		goto S
	}
	bm = qp
kV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = bm + 248
	qr = qq
kW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(qr)))
	if qq != hP {
		goto kX
	}
	qt = *(*int32)(unsafe.Add(a, uint32(bm)+316))
	if qt == 0 {
		goto S
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(bm)+312))
	hQ = Dn
	qu = qt << 2
kY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	Do = *(*int32)(unsafe.Add(a, uint32(hR)))
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+4))
	m.StepsLeft = b - 1
	Dq = m.T0[Dp].(func(*base.Module, int32) int32)(m, hR)
	a = m.M
	b = m.StepsLeft
	if Dq == 13 {
		goto kZ
	}
k0:
	qw = 4
	qx = qu - qw
	if qx != 0 {
		hQ = hQ + qw
		qu = qx
		goto kY
	}
	goto S
V:
	sF = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = sF
	qy = hS + 328
	qz = *(*int32)(unsafe.Add(a, uint32(K)+20))
	Ds = m.G0
	ar = Ds - 32
	m.G0 = ar
	iD = *(*int64)(unsafe.Add(a, uint32(K+24)))
	if iD == sF {
		goto k1
	}
	sG = 0
	if sG < iD {
		goto k2
	}
	sH = sG
k3:
	sO = base.F64_div(base.F64_convert_i64_u(sH), float64(1e+09))
	iF = float64(1000)
	GI = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(sO, iF), iF), iF)), int64(1000000000))
	m.StepsLeft = b - 1
	Du = Fn914(m, 25349928, ar+16)
	a = m.M
	b = m.StepsLeft
	if Du != 0 {
		goto k4
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if 1000000000 <= qA {
		goto k5
	}
	hT = qA + base.I32_wrap_i64(GI)
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = hT
	sI = base.I64_trunc_sat_f64_s(sO)
	sJ = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	cc = sJ + sI
	hU = base.B2i32(sI < 0) ^ base.B2i32(cc < sJ)
	if 1000000000 <= hT {
		goto k6
	}
	if hU != 0 {
		goto bh
	}
	sM = cc
k7:
	*(*int64)(unsafe.Add(a, uint32(ar))) = sM
	m.StepsLeft = b - 1
	qB = Fn1039(m, qy, qz, ar)
	a = m.M
	b = m.StepsLeft
	if qB == 0 {
		goto bi
	}
	if qB != 73 {
		goto k8
	}
bi:
	m.G0 = ar + 32
	Dw = *(*int32)(unsafe.Add(a, _consts[10]))
	bm = Dw
	goto kV
kX:
	qs = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	if qs == 0 {
		hS = bm
		goto V
	}
	if ql != qs {
		qr = hP
		goto kW
	}
	hS = bm
	goto V
k9:
	Dr = *(*int32)(unsafe.Add(a, _consts[10]))
	hS = Dr
	goto V
kZ:
	qv = *(*int32)(unsafe.Add(a, uint32(hR)+16))
	if base.B2i32(qv == 0)|base.B2i32(qv == ql) != 0 {
		goto k9
	}
	goto k0
k8:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
k5:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
k4:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
k1:
	m.StepsLeft = b - 1
	Dt = Fn1040(m, qy, qz)
	a = m.M
	b = m.StepsLeft
	if Dt == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
k2:
	sH = iD
	goto k3
k6:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = hT - 1000000000
	iE = cc + 1
	Dv = base.B2i32(iE < cc)
	if hU|Dv != 0 {
		goto bh
	}
	if iE < cc {
		goto la
	}
	sK = iE
lb:
	if hU != 0 {
		goto lc
	}
	sL = sK
ld:
	sM = sL
	goto k7
la:
	sK = 0
	goto lb
lc:
	sL = 1
	goto ld
U:
	h3 = h2
	goto kT
T:
	hZ = as + 4
le:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	Dz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(hZ))), base.Ui32(h0), base.Ui32(hX)))
	if h0 != Dz {
		goto le
	}
	h1 = 0
	if base.B2i32(qD == h1)|base.B2i32(qC == h1) == h1 {
		goto lf
	}
lg:
	d7 = 0
	if base.B2i32(Dx == d7)&base.B2i32(d7 <= h0) != 0 {
		h2 = d7
		goto U
	}
	DA = base.AtomicNotify(m, hZ, int32(0), int32(1))
	h2 = d7
	goto U
bg:
	if qC != 0 {
		goto lh
	}
li:
	qH = qF << 1 & (d5 << 29) >> 31 & 2147483647
	qI = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(qI))) = hW
	if hW == qE+124 {
		hX = qH
		hY = d6
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(hW-4))) = qI
	hX = qH
	hY = d6
	goto T
lh:
	*(*int32)(unsafe.Add(a, uint32(d6)+80)) = as + 16
	goto li
lf:
	*(*int32)(unsafe.Add(a, uint32(hY)+80)) = 0
	goto lg
kU:
	DB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if DB != 0 {
		goto lj
	}
lk:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	qM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if qn != qM {
		goto ll
	}
lm:
	m.G0 = K + 32
	goto y
lj:
	qJ = 0
	h4 = qJ
	qK = qJ
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	DD = *(*int32)(unsafe.Add(a, uint32(DC+h4)))
	DE = *(*int32)(unsafe.Add(a, _consts[10]))
	DF = *(*int32)(unsafe.Add(a, uint32(DE)+324))
	m.StepsLeft = b - 1
	m.T0[DF].(func(*base.Module, int32))(m, DD)
	a = m.M
	b = m.StepsLeft
	qL = qK + 1
	DG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(qL) < uint32(DG) {
		h4 = h4 + 4
		qK = qL
		goto ln
	}
	goto lk
ll:
	m.StepsLeft = b - 1
	Fn1062(m, qM)
	a = m.M
	b = m.StepsLeft
	goto lm
iJ:
	aL = *(*int32)(unsafe.Add(a, uint32(p)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+2760)) = aL
	if aL != 0 {
		goto lo
	}
lp:
	DS = m.G0
	l = DS - 144
	m.G0 = l
	DT = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	DU = Fn3236(m, p, ak, DT, al)
	a = m.M
	b = m.StepsLeft
	if DU == 0 {
		goto bj
	}
	DV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(DV)+18)))
	if uint32((DW-1)&255) <= 2 {
		goto lq
	}
lr:
	qP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if qP == 0 {
		goto ls
	}
	qQ = p + 56
	h6 = 12
	d9 = p + h6
	ea = l + 40
	eb = l + 28
	aY = l + 20
	qR = l + 76
	qS = 0
	ec = qS
	ed = qS
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ed) < uint32(qT) {
		goto lu
	}
	EF = m.G0
	ee = EF - 16
	m.G0 = ee
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = qT
	*(*int32)(unsafe.Add(a, uint32(ee))) = ed
	m.StepsLeft = b - 1
	EG = Fn10873(m, 8584077, ee)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = EG
	base.Wasm_trap_unreachable()
	for {
	}
lo:
	DH = 8502797
	DI = 0
	DJ = j + 2760
	qN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	DK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(DK) <= uint32(qN) {
		goto lv
	}
lw:
	DL = 4
	DM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+4))))
	bX = DM + qN*40
	DN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX))), uint32(DH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX)+4)), uint32(DI))
	DO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX)+8)), uint32(DJ))
	DP = 917505
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX)+32)), uint32(DP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX)+24)), uint32(DN))
	DQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	DR = DQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aL)+8)), uint32(DR))
	goto lp
lv:
	m.StepsLeft = b - 1
	Fn5250(m, aL)
	a = m.M
	b = m.StepsLeft
	goto lw
W:
	m.G0 = l + 144
	h8 = *(*int32)(unsafe.Add(a, uint32(j)+2760))
	if h8 != 0 {
		goto lx
	}
ly:
	if h7 == 0 {
		b2 = g4
		goto A
	}
	EK = *(*int32)(unsafe.Add(a, uint32(h)))
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+72))
	m.StepsLeft = b - 1
	EM = Fn6904(m, EL, p)
	a = m.M
	b = m.StepsLeft
	if EM == 0 {
		b2 = g4
		goto A
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	EN = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j + 2760
	*(*int32)(unsafe.Add(a, uint32(j)+2768)) = EN
	ra = p + 16
	*(*int32)(unsafe.Add(a, uint32(j)+2760)) = ra
	*(*int32)(unsafe.Add(a, uint32(j)+2764)) = q9
	rb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(rb)+17)))
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(rb)+16)))
	if EO|EP == 0 {
		goto lz
	}
	rc = q9
	rd = ra
lA:
	*(*int32)(unsafe.Add(a, uint32(rd))) = rc
	b2 = 1
	goto A
bj:
	h7 = 0
	goto W
lq:
	DX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+80)), base.Ui32(int32(1))))
	DY = *(*int32)(unsafe.Add(a, uint32(al)))
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+12))
	qO = DZ + 48
	sN = *(*int64)(unsafe.Add(a, uint32(qO)))
	if uint64(sN) < 18446743571198377984 {
		goto u
	}
	bY = base.I32_wrap_i64(sN)
	d8 = bY & -1048576
	D0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if D0 != 0 {
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(d8)+32))
	D1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h5)+8))))
	if D1 == 0 {
		goto u
	}
	D2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d8+int32(uint32(bY)>>6)&16380-192)))))
	if int32(uint32(D2)>>(uint(int32(uint32(bY)>>3))%32))&1 != 0 {
		goto u
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+16)))
	if D3 == 1 {
		goto lB
	}
lC:
	D8 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(bY&-4096)+4)))
	Ea = *(*int32)(unsafe.Add(a, uint32(D9<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, D8, bY, Ea)
	a = m.M
	b = m.StepsLeft
u:
	*(*int64)(unsafe.Add(a, uint32(qO))) = base.I64_extend_i32_u(h | 2)
	goto lr
lB:
	D4 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+68))
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6+172)))
	if D5 != D7 {
		goto u
	}
	goto lC
ls:
	h7 = 1
	goto W
lD:
	h7 = q7
	goto W
X:
	q7 = 1
	q8 = ed + q7
	if qP != q8 {
		ec = ec + 4
		ed = q8
		goto lt
	}
	goto lD
lE:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
lu:
	Eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qU = Eb + ec
	Ec = 0
	Ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qU)))))
	if Ed == Ec {
		goto X
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(al)+16))
	Ef = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if Ef == 1 {
		goto lF
	}
	qV = Ee + ec + 4
lG:
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = l + 132
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = qW
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = qX
	*(*int32)(unsafe.Add(a, uint32(l)+132)) = d9
	qY = qW + 32
	Eg = *(*int32)(unsafe.Add(a, uint32(qY)))
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+4))
	if Eh&3 != 2 {
		goto lH
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(p)+56))
	Ej = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = l + 68
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = 25380828
	*(*uint8)(unsafe.Add(a, uint32(l)+104)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(l)+84)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l)+128)) = uint8(aZ)
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+108)) = a0
	*(*int64)(unsafe.Add(a, uint32(l)+92)) = a0
	*(*int32)(unsafe.Add(a, uint32(l)+116)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = qQ
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = Ej
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = Ei
	Ek = *(*int32)(unsafe.Add(a, uint32(qY)))
	El = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	m.StepsLeft = b - 1
	Fn2975(m, qR, Ek, El)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(aY))) = a0
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(aY)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(aY)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25396552
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(eb))) = aZ
	qZ = 0
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = qZ
	*(*int32)(unsafe.Add(a, uint32(ea))) = qZ
	Em = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = l + h6
	En = 0
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = En
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = qQ
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Em
	Eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qU)))))
	m.StepsLeft = b - 1
	Ep = Fn3236(m, p, qR, Eo, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25396552
	Eq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Er = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(Eq))) = Er
	q0 = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if q0 != 0 {
		goto lI
	}
lJ:
	q1 = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if q1 != 0 {
		goto lK
	}
lL:
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = 25380828
	Es = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Et = *(*int32)(unsafe.Add(a, uint32(l)+72))
	*(*int32)(unsafe.Add(a, uint32(Es))) = Et
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+128)))
	if 3 <= uint32(Eu) {
		goto lE
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if S == 0 {
		goto Y
	}
	q2 = 1
	Ev = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(q2)))
	if Ev != q2 {
		goto Y
	}
	m.StepsLeft = b - 1
	Ew = Fn5928(m, S+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ex = Fn5928(m, S+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ey = Fn5928(m, S+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ez = Fn5928(m, S+60)
	a = m.M
	b = m.StepsLeft
	q3 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if q3 != 0 {
		goto lM
	}
lN:
	m.StepsLeft = b - 1
	q4 = Fn932(m, S+20)
	a = m.M
	b = m.StepsLeft
	if q4 == 0 {
		goto lO
	}
	EC = m.G1
	*(*int32)(unsafe.Add(a, uint32(EC+40))) = q4
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
lF:
	qV = al + h6
	goto lG
lH:
	*(*int32)(unsafe.Add(a, uint32(d9))) = qX
	goto X
lI:
	m.StepsLeft = b - 1
	Fn1062(m, q0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = 0
	goto lJ
lK:
	m.StepsLeft = b - 1
	Fn1062(m, q1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = 0
	goto lL
Y:
	q6 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if q6 != 4 {
		goto lP
	}
lQ:
	ED = *(*int32)(unsafe.Add(a, uint32(l)+132))
	EE = *(*int32)(unsafe.Add(a, uint32(l)+136))
	*(*int32)(unsafe.Add(a, uint32(ED))) = EE
	if Ep != 0 {
		goto X
	}
	goto bj
lR:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto Y
lM:
	if uint32(q3) <= 2 {
		goto lS
	}
lT:
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = 0
	goto lN
lS:
	m.StepsLeft = b - 1
	EA = Fn5928(m, S+48)
	a = m.M
	b = m.StepsLeft
	goto lT
lO:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if 8 <= uint32(q5) {
		goto lU
	}
	m.StepsLeft = b - 1
	EB = Fn5928(m, S+8)
	a = m.M
	b = m.StepsLeft
lV:
	goto lR
lU:
	if uint32(q5) < 11 {
		goto lV
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
lP:
	m.StepsLeft = b - 1
	Fn1062(m, q6)
	a = m.M
	b = m.StepsLeft
	goto lQ
lx:
	EH = 8
	EI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h8)+8))))
	EJ = EI - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h8)+8)), uint32(EJ))
	goto ly
lz:
	m.StepsLeft = b - 1
	Fn2504(m, p, j+2768)
	a = m.M
	b = m.StepsLeft
	EQ = *(*int32)(unsafe.Add(a, uint32(j)+2760))
	ER = *(*int32)(unsafe.Add(a, uint32(j)+2764))
	rc = ER
	rd = EQ
	goto lA
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = *(*int32)(unsafe.Add(a, uint32(A)))
	rg = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = rg
	rh = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = rg
	ri = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = rh
	if ri != 0 {
		goto lW
	}
	rj = rh
lX:
	if rj == 0 {
		goto lY
	}
lZ:
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ia)
	a = m.M
	b = m.StepsLeft
	EW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if EW != 0 {
		goto aW
	}
	goto iK
lW:
	m.StepsLeft = b - 1
	Fn2133(m, ri)
	a = m.M
	b = m.StepsLeft
	EV = *(*int32)(unsafe.Add(a, uint32(A)))
	rj = EV
	goto lX
lY:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	goto lZ
iL:
	b0 = j + 2788
l0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b0)))
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b0))) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = rk
	rm = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = rl
	if rm != 0 {
		goto l1
	}
	rn = rl
l2:
	if rn == 0 {
		goto l3
	}
l4:
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ib)
	a = m.M
	b = m.StepsLeft
	EZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if EZ != 0 {
		goto l0
	}
	goto iM
l1:
	m.StepsLeft = b - 1
	Fn2133(m, rm)
	a = m.M
	b = m.StepsLeft
	EY = *(*int32)(unsafe.Add(a, uint32(b0)))
	rn = EY
	goto l2
l3:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	goto l4
iN:
	b1 = j + 2796
l5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	ro = 0
	*(*int32)(unsafe.Add(a, uint32(b1))) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ro
	rq = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = rp
	if rq != 0 {
		goto l6
	}
	rr = rp
l7:
	if rr == 0 {
		goto l8
	}
l9:
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ic)
	a = m.M
	b = m.StepsLeft
	E2 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if E2 != 0 {
		goto l5
	}
	goto iO
l6:
	m.StepsLeft = b - 1
	Fn2133(m, rq)
	a = m.M
	b = m.StepsLeft
	E1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	rr = E1
	goto l7
l8:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 0
	goto l9
iP:
	E3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h9))), base.Ui32(int32(1))))
	goto iQ
iR:
	rt = 0
	m.StepsLeft = b - 1
	Fn1154(m, ie, 8502797, rt, Z+4, 14, rt)
	a = m.M
	b = m.StepsLeft
	goto iS
iT:
	E6 = 8
	E7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ig)+8))))
	E8 = E7 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ig)+8)), uint32(E8))
	goto iU
iV:
	m.StepsLeft = b - 1
	Fn2504(m, p, Z+12)
	a = m.M
	b = m.StepsLeft
	Fe = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	rx = Ff
	ry = Fe
	goto iW
iX:
	m.StepsLeft = b - 1
	Fn2133(m, rB)
	a = m.M
	b = m.StepsLeft
	goto iY
iZ:
	m.StepsLeft = b - 1
	Fn2133(m, rC)
	a = m.M
	b = m.StepsLeft
	goto i0
i1:
	m.StepsLeft = b - 1
	Fn2133(m, rD)
	a = m.M
	b = m.StepsLeft
	goto i2
i3:
	m.StepsLeft = b - 1
	Fk = Fn2131(m, rE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Fk)
	a = m.M
	b = m.StepsLeft
	goto i4
ma:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	z = bh
	at = j
	au = b2
	av = bi
	goto i
mb:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	im = rK
	rL = rK
mc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rM = 0
	ef = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(Fo+im))), base.Ui32(rM)))
	if ef == rM {
		goto bk
	}
	Fp = 0
	Fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ef)))))
	if Fq == Fp {
		goto mb
	}
	rN = 1
	Fr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ef))), base.Ui32(rN)))
	if Fr != rN {
		goto bk
	}
	m.StepsLeft = b - 1
	Fs = Fn2964(m, ef)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Fs)
	a = m.M
	b = m.StepsLeft
bk:
	rO = rL + 1
	Ft = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(rO) < uint32(Ft) {
		im = im + 4
		rL = rO
		goto mc
	}
	goto hm
hn:
	m.StepsLeft = b - 1
	Fn1062(m, rP)
	a = m.M
	b = m.StepsLeft
	goto ho
md:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	rR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if rR != 0 {
		goto me
	}
mf:
	rS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if rS != 4 {
		goto mg
	}
mh:
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if eg == 0 {
		goto bl
	}
	Fu = 0
	Fv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eg)))))
	if Fv == Fu {
		goto md
	}
	rT = 1
	Fw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eg))), base.Ui32(rT)))
	if Fw != rT {
		goto bl
	}
	m.StepsLeft = b - 1
	Fx = Fn2964(m, eg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Fx)
	a = m.M
	b = m.StepsLeft
bl:
	goto ma
me:
	m.StepsLeft = b - 1
	Fn1062(m, rR)
	a = m.M
	b = m.StepsLeft
	goto mf
mg:
	m.StepsLeft = b - 1
	Fn1062(m, rS)
	a = m.M
	b = m.StepsLeft
	goto mh
hd:
	m.StepsLeft = b - 1
	Fn2133(m, rX)
	a = m.M
	b = m.StepsLeft
	goto he
hf:
	m.StepsLeft = b - 1
	Fn2133(m, rY)
	a = m.M
	b = m.StepsLeft
	goto hg
hh:
	m.StepsLeft = b - 1
	Fn2133(m, rZ)
	a = m.M
	b = m.StepsLeft
	goto hi
hj:
	m.StepsLeft = b - 1
	FG = Fn2131(m, r0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, FG)
	a = m.M
	b = m.StepsLeft
	goto hk
gm:
	m.StepsLeft = b - 1
	Fn1062(m, r2)
	a = m.M
	b = m.StepsLeft
	goto gn
gp:
	m.StepsLeft = b - 1
	Fn1062(m, r3)
	a = m.M
	b = m.StepsLeft
	goto gq
gr:
	m.StepsLeft = b - 1
	Fn1062(m, r4)
	a = m.M
	b = m.StepsLeft
	goto gs
gt:
	m.StepsLeft = b - 1
	Fn1062(m, r5)
	a = m.M
	b = m.StepsLeft
	goto gu
gv:
	m.StepsLeft = b - 1
	Fn1062(m, r6)
	a = m.M
	b = m.StepsLeft
	goto gw
gx:
	m.StepsLeft = b - 1
	Fn1062(m, r7)
	a = m.M
	b = m.StepsLeft
	goto gy
gz:
	m.StepsLeft = b - 1
	Fn1062(m, r8)
	a = m.M
	b = m.StepsLeft
	goto gA
gB:
	m.StepsLeft = b - 1
	Fn1062(m, r9)
	a = m.M
	b = m.StepsLeft
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn1062(m, sa)
	a = m.M
	b = m.StepsLeft
	goto gE
gF:
	m.StepsLeft = b - 1
	Fn1062(m, sb)
	a = m.M
	b = m.StepsLeft
	goto gG
gH:
	m.StepsLeft = b - 1
	Fn2133(m, sd)
	a = m.M
	b = m.StepsLeft
	goto gI
gJ:
	m.StepsLeft = b - 1
	Fn2133(m, se)
	a = m.M
	b = m.StepsLeft
	goto gK
gL:
	m.StepsLeft = b - 1
	Fn2133(m, sf)
	a = m.M
	b = m.StepsLeft
	goto gM
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	sg = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = sg
	sh = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = sg
	si = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = sh
	if si != 0 {
		goto mi
	}
	sj = sh
mj:
	if sj == 0 {
		goto mk
	}
ml:
	FT = *(*int32)(unsafe.Add(a, uint32(s)+36))
	FU = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = FT + (b4 - FU)
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, b4)
	a = m.M
	b = m.StepsLeft
	FV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if FV != 0 {
		goto Z
	}
	goto b1
mi:
	m.StepsLeft = b - 1
	Fn2133(m, si)
	a = m.M
	b = m.StepsLeft
	FS = *(*int32)(unsafe.Add(a, uint32(s)))
	sj = FS
	goto mj
mk:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	goto ml
b2:
	b5 = s + 8
mm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = sk
	sm = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = sl
	if sm != 0 {
		goto mn
	}
	sn = sl
mo:
	if sn == 0 {
		goto mp
	}
mq:
	FY = *(*int32)(unsafe.Add(a, uint32(s)+36))
	FZ = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = FY + (b6 - FZ)
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, b6)
	a = m.M
	b = m.StepsLeft
	F0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if F0 != 0 {
		goto mm
	}
	goto b3
mn:
	m.StepsLeft = b - 1
	Fn2133(m, sm)
	a = m.M
	b = m.StepsLeft
	FX = *(*int32)(unsafe.Add(a, uint32(b5)))
	sn = FX
	goto mo
mp:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	goto mq
b4:
	b7 = s + 16
mr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = so
	sp = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = so
	sq = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = sp
	if sq != 0 {
		goto ms
	}
	sr = sp
mt:
	if sr == 0 {
		goto mu
	}
mv:
	F3 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	F4 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = F3 + (b8 - F4)
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, b8)
	a = m.M
	b = m.StepsLeft
	F5 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if F5 != 0 {
		goto mr
	}
	goto b5
ms:
	m.StepsLeft = b - 1
	Fn2133(m, sq)
	a = m.M
	b = m.StepsLeft
	F2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	sr = F2
	goto mt
mu:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 0
	goto mv
bL:
	sv = 0
	goto bM
bO:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bP
bG:
	sA = 0
	goto bH
bJ:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bK
}
func Fn4093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, vl, bl, bm, f6, vm, vn, aB, ap, aC, f7, aD, B, aE, C, aF int32
	var dp, f8, vo, aX, vp, vq, vr, vs, vt, vu, vv, vw, lz, vx, vy, vz int32
	var f9, D, ga, aq, gb, gc, gd, ge, gf, vA, aY, vB, vC, vD, vE, vF int32
	var vG, vH, vI, lA, vJ, vK, vL, lB, ar, Q, lC, bn, lD, gg, lE, vM int32
	var lF, lG, lH, dq, vN, gh, lI, lJ, vO, aG, lK, lL, bo, lM, lN, lO int32
	var lP, lQ, bp, vP, gi, gj, gk, dr, gl, bq, vQ, vR, vS, lR, vT, vU int32
	var vV, vW, vX, vY, lS, br, vZ, v0, v1, lT, v2, v3, v4, v5, v6, v7 int32
	var lU, v8, e, v9, i, lV, lW, ds, gm, lX, gn, wa, wb, wc, gp, wd int32
	var dt, du, lY, we, dv, lZ, l3, gq, wf, dw, dx, l4, dy, l5, wg, l6 int32
	var wh, wi, wj, bs, bt, l7, l8, R, dz, l9, ma, mb, wk, mc, wl, wm int32
	var gr, md, me, mf, wn, mg, wo, wp, bu, bv, bw, mh, mi, dA, gs, mj int32
	var gt, wq, wr, ws, gu, wt, dB, dC, mk, wu, dD, ml, mm, gv, wv, dE int32
	var dF, mn, dG, ww, mo, wx, wy, wz, bx, by, mp, mq, S, dH, mr, ms int32
	var mt, wA, mu, wB, wC, gw, mv, mw, mx, wD, my, wE, wF, bz, bA, gx int32
	var wG, mz, wH, wI, wJ, bB, bC, mA, mB, T, dI, mC, mD, mE, wK, mF int32
	var wL, wM, gy, mG, mH, mI, wN, mJ, wO, wP, bD, bE, gz, gA, wQ, wR int32
	var mK, mL, mM, mN, mO, mP, dJ, mQ, mR, mS, gB, mT, mU, mV, mW, mX int32
	var mY, mZ, m0, m1, m2, wS, m3, wT, m4, wU, bF, gC, gD, wV, m5, wW int32
	var dK, wX, m6, wY, dL, wZ, m7, w0, dM, w1, gE, gF, aZ, w2, bG, w3 int32
	var m8, w4, m9, w5, na, w6, nb, w7, nc, w8, nd, w9, ne, xa, xb, xc int32
	var nf, ng, gG, gH, nh, xd, gI, ni, nj, nk, nl, gJ, gK, bH, xe, xf int32
	var xg, nm, xh, xi, xj, xk, xl, xm, nn, bI, xn, xo, xp, no, xq, xr int32
	var xs, xt, xu, xv, np, gL, nq, xw, f, xx, j, nr, ns, dN, gM, nt int32
	var gN, xy, xz, xA, gO, xB, dO, dP, nu, xC, dQ, nv, nw, gP, xD, dR int32
	var dS, nx, dT, ny, xE, nz, xF, xG, xH, bJ, bK, nA, nB, U, dU, nC int32
	var nD, nE, xI, nF, xJ, xK, gQ, nG, nH, nI, xL, nJ, xM, xN, bL, bM int32
	var bN, nK, nL, dV, gR, nM, gS, xO, xP, xQ, gT, xR, dW, dX, nN, xS int32
	var dY, nO, nP, gU, xT, dZ, d0, nQ, d1, xU, nR, xV, xW, xX, bO, bP int32
	var nS, nT, V, d2, nU, nV, nW, xY, nX, xZ, x0, gV, nY, nZ, n0, x1 int32
	var n1, x2, x3, bQ, bR, gW, x4, n2, x5, x6, x7, bS, bT, n3, n4, W int32
	var d3, n5, n6, n7, x8, n8, x9, ya, gX, n9, oa, ob, yb, oc, yc, yd int32
	var bU, bV, gY, gZ, bW, g0, a0, bX, g1, bY, ye, yf, yg, od, yh, yi int32
	var yj, yk, yl, ym, oe, bZ, yn, yo, yp, of, yq, yr, ys, yt, yu, yv int32
	var og, yw, g, yx, k, oh, oi, d4, g2, oj, g3, yy, yz, yA, g4, yB int32
	var d5, d6, ok, yC, d7, ol, om, g5, yD, d8, d9, on, ea, oo, yE, op int32
	var yF, yG, yH, b0, b1, oq, or, X, eb, os, ot, ou, yI, ov, yJ, yK int32
	var g6, ow, ox, oy, yL, oz, yM, yN, b2, b3, b4, oA, oB, ec, g7, oC int32
	var g8, yO, yP, yQ, g9, yR, ed, ee, oD, yS, ef, oE, oF, ha, yT, eg int32
	var eh, oG, ei, yU, oH, yV, yW, yX, b5, b6, oI, oJ, Y, ej, oK, oL int32
	var oM, yY, oN, yZ, y0, hb, oO, oP, oQ, y1, oR, y2, y3, b7, b8, hc int32
	var y4, oS, y5, y6, y7, b9, ca, oT, oU, Z, ek, oV, oW, oX, y8, oY int32
	var y9, za, hd, oZ, o0, o1, zb, o2, zc, zd, cb, cc, he, hf, ze, o3 int32
	var o4, o5, zf, o6, o7, o8, hg, hh, hi, hj, o9, hk, pa, hl, zg, hm int32
	var pb, pc, hn, ho, hp, hq, hr, pd, hs, ht, pe, pf, el, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, cd, hE, pg, hF, hG, hH, ph, hI, hJ int32
	var hK, hL, x, hM, aH, pi, zh, em, hN, hO, pj, ce, zi, hP, hQ, hR int32
	var pk, a1, pl, cf, zj, zk, zl, pm, zm, zn, zo, zp, zq, zr, pn, cg int32
	var zs, zt, zu, po, zv, zw, zx, zy, zz, zA, pp, zB, zC, zD, zE, pq int32
	var pr, ps, ch, hS, en, hT, aa, hU, hV, ci, hW, pt, pu, hX, hY, pv int32
	var zF, hZ, pw, px, py, pz, h0, h1, cj, zG, zH, zI, pA, zJ, zK, zL int32
	var zM, zN, zO, pB, ck, zP, zQ, zR, pC, zS, zT, zU, zV, zW, zX, pD int32
	var h2, pE, zY, zZ, z0, z1, a2, cl, cm, h3, h4, cn, z2, z3, z4, pF int32
	var z5, z6, z7, z8, z9, Aa, pG, co, Ab, Ac, Ad, pH, Ae, Af, Ag, Ah int32
	var Ai, Aj, pI, Ak, Al, Am, An, Ao, pJ, pK, pL, pM, pN, Ap, pO, h5 int32
	var h6, h7, h8, pP, h9, pQ, ia, Aq, ib, pR, pS, pT, aI, aJ, aK, a3 int32
	var aL, a4, a5, aM, aN, aO, a6, pU, pV, cp, a7, eo, cq, ep, eq, pW int32
	var Ar, ic, pX, pY, pZ, cr, aP, cs, y, r, aQ, as, L, u, aR, ct int32
	var cu, id, As, E, At, Au, Av, Aw, Ax, Ay, Az, AA, p0, AB, AC, AD int32
	var p1, AE, p2, AF, AG, AH, p3, AI, AJ, AK, AL, AM, AN, ie, ig, AO int32
	var l, AP, N, ih, a8, ii, at, ij, AQ, F, AR, AS, AT, AU, AV, AW int32
	var AX, AY, p4, AZ, A0, A1, A2, A3, A4, p5, A5, A6, A7, A8, A9, Ba int32
	var ik, Bb, d, p6, p7, er, il, p8, im, Bc, Bd, Be, in, Bf, es, et int32
	var p9, Bg, eu, qa, qb, io, Bh, ev, ew, qc, ex, qd, Bi, qe, Bj, Bk int32
	var Bl, cv, cw, qf, qg, ab, ey, qh, qi, qj, Bm, qk, Bn, Bo, ip, ql int32
	var qm, qn, Bp, qo, Bq, Br, cx, cy, iq, qp, qq, ez, ir, qr, is, Bs int32
	var Bt, Bu, it, Bv, eA, eB, qs, Bw, eC, qt, qu, iu, Bx, eD, eE, qv int32
	var eF, qw, By, qx, Bz, BA, BB, cz, cA, qy, qz, ac, eG, qA, qB, qC int32
	var BC, qD, BD, BE, iv, qE, qF, qG, BF, qH, BG, BH, cB, cC, qI, BI int32
	var qJ, BJ, BK, BL, cD, cE, qK, qL, ad, eH, qM, qN, qO, BM, qP, BN int32
	var BO, iw, qQ, qR, qS, BP, qT, BQ, BR, cF, cG, qU, qV, qW, ix, qX int32
	var aS, au, av, iy, eI, qY, cH, iz, qZ, iA, q0, BS, q1, q2, iB, iC int32
	var eJ, a9, ba, q3, q4, BT, q5, BU, BV, q6, eK, BW, BX, q7, q8, BY int32
	var BZ, q9, ra, B0, rb, rc, rd, re, bb, iD, B1, cI, B2, B3, B4, rf int32
	var B5, B6, B7, B8, B9, Ca, cJ, Cb, rg, Cc, Cd, Ce, rh, aT, iE, Cf int32
	var cK, Cg, Ch, Ci, ri, Cj, Ck, Cl, Cm, Cn, Co, eL, rj, Cp, rk, Cq int32
	var iF, iG, iH, Cr, Cs, rl, rm, eM, rn, ro, Ct, o, Cu, p, rp, rq int32
	var eN, iI, rr, iJ, Cv, Cw, Cx, iK, Cy, eO, eP, rs, Cz, eQ, rt, ru int32
	var iL, CA, eR, eS, rv, eT, rw, CB, rx, CC, CD, CE, cL, cM, ry, rz int32
	var ae, eU, rA, rB, rC, CF, rD, CG, CH, iM, rE, rF, rG, CI, rH, CJ int32
	var CK, cN, cO, rI, rJ, rK, eV, iN, rL, iO, CL, CM, CN, iP, CO, eW int32
	var eX, rM, CP, eY, rN, rO, iQ, CQ, eZ, e0, rP, e1, rQ, CR, rR, CS int32
	var CT, CU, cP, cQ, rS, rT, af, e2, rU, rV, rW, CV, rX, CW, CX, iR int32
	var rY, rZ, r0, CY, r1, CZ, C0, cR, cS, r2, r3, r4, C1, r5, C2, iS int32
	var iT, iU, s, t, C3, r6, C4, C5, C6, cT, cU, r7, r8, ag, e3, r9 int32
	var sa, sb, C7, sc, C8, C9, iV, sd, se, sf, Da, sg, Db, Dc, cV, cW int32
	var Dd, sh, De, Df, Dg, cX, cY, si, sj, ah, e4, sk, sl, sm, Dh, sn int32
	var Di, Dj, iW, so, sp, sq, Dk, sr, Dl, Dm, cZ, c0, ss, st, ai, su int32
	var aw, Dn, Do, e5, Dp, Dq, e6, iX, iY, iZ, Dr, Ds, i0, ax, Dt, Du int32
	var i1, sv, Dv, i2, Dw, sw, Dx, sx, Dy, Dz, DA, DB, DC, DD, DE, DF int32
	var e7, DG, DH, e8, i3, i4, i5, DI, DJ, i6, n, DK, i7, i8, DL, sy int32
	var i9, sz, DM, DN, sA, sB, ja, jb, sC, DO, DP, jc, sD, e9, DQ, DR int32
	var fa, jd, je, jf, DS, DT, jg, DU, c, sE, jh, DV, sF, ji, jj, DW int32
	var sG, DX, DY, DZ, D0, sH, D1, D2, sI, sJ, sK, fb, D3, D4, fc, jk int32
	var jl, jm, D5, D6, jn, fd, jo, sL, D7, D8, sM, sN, jp, jq, sO, D9 int32
	var Ea, jr, Eb, fe, Ec, Ed, ff, js, jt, ju, Ee, Ef, jv, bc, jw, sP int32
	var Eg, Eh, sQ, sR, jx, jy, sS, Ei, Ej, jz, sT, fg, Ek, El, fh, jA int32
	var jB, jC, Em, En, jD, Eo, h, sU, fi, Ep, Eq, fj, jE, jF, jG, Er int32
	var Es, jH, sV, Et, sW, Eu, Ev, fk, Ew, sX, sY, Ex, Ey, fl, Ez, EA int32
	var fm, jI, jJ, jK, EB, EC, jL, bd, jM, sZ, ED, fn, s0, s1, EE, c1 int32
	var fo, EF, EG, fp, jN, jO, jP, EH, EI, jQ, jR, s2, s3, EJ, s4, EK int32
	var fq, EL, EM, EN, s5, jS, EO, jT, s6, jU, EP, jV, s7, EQ, s8, s9 int32
	var c2, ER, fr, ES, ET, fs, jW, jX, jY, EU, EV, jZ, ft, j0, ta, EW int32
	var EX, j1, fu, EY, tb, EZ, tc, E0, E1, j2, td, E2, E3, te, tf, j3 int32
	var j4, tg, E4, E5, j5, E6, fv, E7, E8, fw, j6, j7, j8, E9, Fa, j9 int32
	var fx, ka, th, Fb, Fc, ti, tj, kb, kc, tk, Fd, Fe, kd, tl, Ff, fy int32
	var Fg, Fh, fz, ke, kf, kg, Fi, Fj, kh, G, Fk, fA, Fl, Fm, Fn, Fo int32
	var Fp, Fq, Fr, ki, tm, Fs, fB, Ft, Fu, tn, to, tp, Fv, Fw, tq, tr int32
	var ts, tt, Fx, kj, tu, Fy, Fz, tv, tw, kk, kl, tx, FA, FB, km, FC int32
	var fC, FD, FE, fD, kn, ko, kp, FF, FG, kq, aj, FH, ty, kr, tz, FI int32
	var fE, FJ, FK, tA, tB, ks, tC, FL, FM, tD, tE, kt, tF, tG, FN, FO int32
	var c3, c4, c5, c6, c7, fF, c8, c9, da, fG, db, dc, tH, tI, tJ, tK int32
	var tL, tM, tN, tO, dd, de, ku, kv, kw, kx, FP, FQ, ky, tP, FR, kz int32
	var FS, tQ, FT, tR, FU, FV, FW, FX, FY, FZ, F0, be, ak, df, z, dg int32
	var bf, F1, A, dh, H, O, di, F2, fH, F3, F4, F5, F6, F7, tS, F8 int32
	var fI, F9, Ga, Gb, fJ, fK, kA, Gc, fL, Gd, Ge, Gf, Gg, Gh, tT, Gi int32
	var Gj, Gk, tU, tV, bg, kB, aU, dj, kC, kD, tW, tX, Gl, tY, tZ, kE int32
	var t0, kF, fM, bh, t1, bi, t2, Gm, t3, Gn, Go, t4, fN, Gp, Gq, t5 int32
	var t6, Gr, Gs, t7, t8, Gt, t9, ua, ub, uc, Gu, fO, Gv, Gw, fP, kG int32
	var kH, kI, Gx, Gy, kJ, q, Gz, kK, kL, GA, ud, ue, kM, uf, GB, ug int32
	var GC, GD, GE, GF, kN, uh, GG, ui, uj, dk, GH, fQ, GI, GJ, fR, kO int32
	var kP, kQ, GK, GL, kR, fS, kS, uk, GM, GN, kT, ul, um, fT, GO, GP int32
	var fU, kU, kV, kW, GQ, GR, kX, GS, al, un, uo, kY, up, GT, uq, GU int32
	var ur, us, kZ, k0, ut, GV, GW, k1, GX, uu, k2, uv, GY, uw, k3, GZ int32
	var ux, G1, uy, G2, uz, dl, dm, uA, G3, G4, k4, uB, G5, k5, G6, uC int32
	var G7, uD, G8, G9, Ha, Hb, Hc, Hd, He, uE, Hf, Hg, Hh, I, k6, am int32
	var fV, uF, Hi, fW, fX, Hj, Hk, fY, k7, k8, k9, Hl, Hm, la, v, lb int32
	var fZ, Hn, Ho, f0, lc, ld, le, Hp, Hq, lf, bj, Hr, lg, lh, Hs, uG int32
	var uH, li, uI, Ht, Hu, lj, Hv, Hw, Hx, P, lk, uJ, Hy, Hz, uK, uL int32
	var ll, lm, uM, HA, HB, ln, uN, uO, J, uP, uQ, an, uR, uS, uT, lo int32
	var f1, aV, HC, HD, uU, HE, uV, HF, HG, uW, HH, HI, HJ, lp, uX, HK int32
	var uY, HL, uZ, HM, u0, HN, HO, HP, HQ, u1, u2, HR, HS, HT, u3, f2 int32
	var HU, HV, f3, lq, lr, ls, HW, HX, lt, w, u4, u5, K, u6, u7, ao int32
	var u8, u9, va, lu, f4, aW, HY, HZ, vb, H0, vc, H1, H2, vd, H3, H4 int32
	var H5, lv, ve, H6, vf, H7, vg, H8, vh, H9, Ia, Ib, Ic, dn, do, Id int32
	var ay, lw, Ie, If, az, lx, Ig, Ih, aA, ly, Ii int32
	var Ij, vi, vj, f5, vk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vP, wf, wv, xD, xT, yD, yT, zi, Bh, Bx, Ce, CA, CQ, Dx, Dz, DE
	_, _, _, _, _, _, _, _, _, _ = FT, FV, F0, G7, G9, He, HM, HO, H8, Ia
	bk = 0
	vl = m.G0
	bl = vl - 16
	m.G0 = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if f6 < 3 {
		I = l1
		k6 = l2
		am = bl
		fV = f6
		uF = bm
		goto au
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if vm != 0 {
		be = l0
		ak = l1
		df = l2
		z = bl
		dg = bk
		bf = bm
		goto af
	}
	vn = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if vn&1 == 0 {
		be = l0
		ak = l1
		df = l2
		z = bl
		dg = bk
		bf = bm
		goto af
	}
	aB = l0
	ap = l1
	aC = l2
	f7 = bk
	aD = bl
	B = f6
	aE = bk
	C = bm
	aF = bk
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = f7
	f8 = f7 << 2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vo = *(*int32)(unsafe.Add(a, uint32(C)))
	aX = *(*int32)(unsafe.Add(a, uint32(vo+f8)))
	vp = *(*int32)(unsafe.Add(a, uint32(aX)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+96))
	m.StepsLeft = b - 1
	vr = m.T0[vq].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	b = m.StepsLeft
	if vr != 0 {
		D = dp
		goto av
	}
	vs = *(*int32)(unsafe.Add(a, uint32(aX)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+152))
	m.StepsLeft = b - 1
	vu = m.T0[vt].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	b = m.StepsLeft
	if vu == 0 {
		goto aw
	}
	vv = *(*int32)(unsafe.Add(a, uint32(aX)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+148))
	m.StepsLeft = b - 1
	lz = m.T0[vw].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	b = m.StepsLeft
	vx = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	if vx == 0 {
		goto aw
	}
	vy = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+4))
	if vz == 0 {
		D = dp
		goto av
	}
aw:
	f9 = dp + 1
	if f9 < B {
		dp = f9
		f8 = f8 + 4
		goto bF
	}
	D = f9
av:
	if D != B {
		goto bG
	}
	cp = aB
	a7 = ap
	eo = aC
	cq = aD
	ep = aE
	eq = C
	pW = aF
bH:
	if pW&1 != 0 {
		goto bI
	}
	dd = cp
	de = a7
	ku = eo
	kv = cq
	kw = ep
	kx = eq
bJ:
	FP = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if FP != 1 {
		be = dd
		ak = de
		df = ku
		z = kv
		dg = kw
		bf = kx
		goto af
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(de)+1076))
	ky = *(*int32)(unsafe.Add(a, uint32(FQ)+16))
	tP = 0
	FR = *(*int32)(unsafe.Add(a, uint32(ky)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(FR)+20))
	FS = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	if tP < FS {
		goto bK
	}
bL:
	m.StepsLeft = b - 1
	FV = Fn3887(m, kz, 8628909, 41)
	a = m.M
	b = m.StepsLeft
	FW = *(*int32)(unsafe.Add(a, uint32(de)+1076))
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+12))
	FY = *(*int32)(unsafe.Add(a, uint32(dd)))
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+8))
	m.StepsLeft = b - 1
	F0 = m.T0[FZ].(func(*base.Module, int32, int32, int32) int32)(m, dd, FX, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, kz)
	a = m.M
	b = m.StepsLeft
	be = dd
	ak = de
	df = ku
	z = kv
	dg = kw
	bf = kx
af:
	F1 = *(*int32)(unsafe.Add(a, uint32(ak)+1084))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = F1
	A = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 0 < dh {
		goto bM
	}
	uA = dg
bN:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = uA
	G3 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if G3 == 1 {
		goto bO
	}
bP:
	uE = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uE != 1 {
		I = ak
		k6 = df
		am = z
		fV = uE
		uF = bf
		goto au
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(bf)))
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)))
	m.StepsLeft = b - 1
	Hh = Fn4075(m, Hg, ak, df)
	a = m.M
	b = m.StepsLeft
	dn = Hh
	do = z
w:
	m.G0 = do + 16
	m.StepsLeft = b
	return dn
c:
	Ih = m.G0
	aA = Ih - 1056
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 8398187
	ly = aA + 32
	m.StepsLeft = b - 1
	Fn3720(m, ly, 8452071, aA+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aA))) = ly
	Ii = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, Ii, 8631474, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ly
	base.Wasm_trap_unreachable()
	for {
	}
a:
	If = m.G0
	az = If - 1056
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 8402548
	lx = az + 32
	m.StepsLeft = b - 1
	Fn3720(m, lx, 8452071, az+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(az))) = lx
	Ig = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, Ig, 8631474, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = lx
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Id = m.G0
	ay = Id - 1056
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 8521276
	lw = ay + 32
	m.StepsLeft = b - 1
	Fn3720(m, lw, 8452071, ay+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ay))) = lw
	Ie = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, Ie, 8631474, ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = lw
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(I)+24)))
	fW = *(*int32)(unsafe.Add(a, uint32(I)+1084))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	Hj = *(*int32)(unsafe.Add(a, uint32(fX)+32))
	if uint32(Hj) <= 47 {
		goto bQ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	if fY == 0 {
		goto ax
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	k8 = (0-k7)&7 + k7
	k9 = k8 + 48
	Hl = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if base.B2i32(uint32(Hl) < uint32(k9))|base.B2i32(uint32(k9) < uint32(k7)) != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = k9
	if k8 != 0 {
		v = k8
		goto bR
	}
ax:
	m.StepsLeft = b - 1
	Hm = Fn2611(m, fX, 48)
	a = m.M
	b = m.StepsLeft
	la = Hm
bS:
	if la == 0 {
		goto a
	}
	v = la
bR:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = lb
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(Hi)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = fW
	*(*int32)(unsafe.Add(a, uint32(v)+17)) = lb
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = fV
	*(*int32)(unsafe.Add(a, uint32(v))) = 25407544
	fZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	Hn = *(*int32)(unsafe.Add(a, uint32(fZ)+32))
	if uint32(Hn) <= 11 {
		goto bT
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	if f0 == 0 {
		goto ay
	}
	lc = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	ld = (0-lc)&7 + lc
	le = ld + 12
	Hp = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	if base.B2i32(uint32(Hp) < uint32(le))|base.B2i32(uint32(le) < uint32(lc)) != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = le
	if ld != 0 {
		bj = ld
		goto bU
	}
ay:
	m.StepsLeft = b - 1
	Hq = Fn2611(m, fZ, 12)
	a = m.M
	b = m.StepsLeft
	lf = Hq
bV:
	if lf == 0 {
		goto bW
	}
	bj = lf
bU:
	Hr = *(*int32)(unsafe.Add(a, uint32(am+8)))
	lg = *(*int32)(unsafe.Add(a, uint32(am+12)))
	lh = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = lh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = lg
	*(*int32)(unsafe.Add(a, uint32(bj))) = lh
	if lh < lg {
		goto bX
	}
	uG = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(bj))) = uG
	uH = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+44)) = uint16(uH)
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = bj
	if uH < fV {
		goto bZ
	}
b0:
	uO = *(*int32)(unsafe.Add(a, uint32(I)+1076))
	if uO == 0 {
		goto ag
	}
	J = *(*int32)(unsafe.Add(a, uint32(uO)))
	if J == 0 {
		goto ag
	}
	uP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uP == 0 {
		goto b1
	}
	an = uP
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uR = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if uint32(v) < uint32(uR) {
		goto b2
	}
	if uint32(v) <= uint32(uR) {
		goto aA
	}
	uT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if uT != 0 {
		an = uT
		goto az
	}
	lo = an
	f1 = an + 4
aB:
	m.StepsLeft = b - 1
	aV = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	ga = D + 1
	if B <= ga {
		goto b4
	}
	gb = ga
	gd = D<<2 + 4
	gf = D
	aq = gb
	gc = gd
	ge = gf
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vA = *(*int32)(unsafe.Add(a, uint32(C)))
	aY = *(*int32)(unsafe.Add(a, uint32(vA+gc)))
	vB = *(*int32)(unsafe.Add(a, uint32(aY)))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+96))
	m.StepsLeft = b - 1
	vD = m.T0[vC].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	b = m.StepsLeft
	if vD == 0 {
		goto b6
	}
b7:
	lB = aq + 1
	if B != lB {
		gb = lB
		gd = gc + 4
		gf = aq
		aq = gb
		gc = gd
		ge = gf
		goto b5
	}
	ar = B
	Q = aq
y:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+24)))
	if lC&1 != 0 {
		goto b8
	}
	x = ar - D
	if 1073741824 <= uint32(x) {
		goto x
	}
	hM = x << 2
	m.StepsLeft = b - 1
	aH = Fn1061(m, hM)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto x
	}
	if uint32(x) < 2 {
		aI = aB
		aJ = ap
		aK = aC
		a3 = aH
		aL = aD
		a4 = x
		a5 = Q
		aM = B
		aN = aE
		aO = C
		a6 = aF
		goto d
	}
	pi = D << 2
	zh = *(*int32)(unsafe.Add(a, uint32(C)))
	em = pi + zh
	hN = em
	hO = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = hO + 1
	ce = hO + 3
	zi = base.B2i32(uint32(ce) < uint32(x))
	if uint32(ce) < uint32(x) {
		goto ca
	}
	hP = x
cb:
	if pj != hP {
		goto cc
	}
cd:
	if uint32(ce) < uint32(x) {
		hN = hN + 12
		hO = ce
		goto b9
	}
	if 4 <= uint32(x) {
		goto ce
	}
	pT = em
cf:
	if base.B2i32(hM == 0)|base.B2i32(pT != aH) != 0 {
		aI = aB
		aJ = ap
		aK = aC
		a3 = aH
		aL = aD
		a4 = x
		a5 = Q
		aM = B
		aN = aE
		aO = C
		a6 = aF
		goto d
	}
	base.MemoryCopy(m, em, aH, hM)
	aI = aB
	aJ = ap
	aK = aC
	a3 = aH
	aL = aD
	a4 = x
	a5 = Q
	aM = B
	aN = aE
	aO = C
	a6 = aF
d:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	pU = base.B2i32(1 < a4) | a6
	pV = a5 + 2
	if pV < aM {
		aB = aI
		ap = aJ
		aC = aK
		f7 = pV
		aD = aL
		B = aM
		aE = aN
		C = aO
		aF = pU
		goto bE
	}
	cp = aI
	a7 = aJ
	eo = aK
	cq = aL
	ep = aN
	eq = aO
	pW = pU
	goto bH
b4:
	ar = ga
	Q = D
	goto y
cg:
	ar = aq
	Q = aq - 1
	goto y
b6:
	vE = *(*int32)(unsafe.Add(a, uint32(aY)))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+152))
	m.StepsLeft = b - 1
	vG = m.T0[vF].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	b = m.StepsLeft
	if vG == 0 {
		ar = aq
		Q = ge
		goto y
	}
	vH = *(*int32)(unsafe.Add(a, uint32(aY)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+148))
	m.StepsLeft = b - 1
	lA = m.T0[vI].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	b = m.StepsLeft
	vJ = *(*int32)(unsafe.Add(a, uint32(lA)+12))
	if vJ == 0 {
		goto cg
	}
	vK = *(*int32)(unsafe.Add(a, uint32(lA)+4))
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+4))
	if vL != 0 {
		ar = aq
		Q = ge
		goto y
	}
	goto b7
b8:
	bn = ar - D
	if !(uint32(bn) < 1073741824) {
		goto x
	}
	lD = bn << 2
	m.StepsLeft = b - 1
	gg = Fn1061(m, lD)
	a = m.M
	b = m.StepsLeft
	if gg == 0 {
		goto x
	}
	if uint32(bn) < 2 {
		aI = aB
		aJ = ap
		aK = aC
		a3 = gg
		aL = aD
		a4 = bn
		a5 = Q
		aM = B
		aN = aE
		aO = C
		a6 = aF
		goto d
	}
	lE = D << 2
	vM = *(*int32)(unsafe.Add(a, uint32(C)))
	lF = aB
	lG = ap
	lH = aC
	dq = 0
	vN = ar
	gh = gg
	lI = aD
	lJ = lC & 144
	vO = lE
	aG = bn
	lK = Q
	lL = lD
	bo = lE + vM
	lM = B
	lN = aE
	lO = C
	lP = aF
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = dq + 1
	bp = dq + 3
	vP = base.B2i32(uint32(bp) < uint32(aG))
	if uint32(bp) < uint32(aG) {
		goto ci
	}
	gi = aG
cj:
	if lQ != gi {
		goto ck
	}
cl:
	if uint32(bp) < uint32(aG) {
		dq = bp
		goto ch
	}
	if 4 <= uint32(aG) {
		goto cm
	}
	hB = lF
	hC = lG
	hD = lH
	cd = gh
	hE = lI
	pg = bo
	hF = aG
	hG = lK
	hH = lL
	ph = bo
	hI = lM
	hJ = lN
	hK = lO
	hL = lP
cn:
	if base.B2i32(hH == 0)|base.B2i32(cd != pg) != 0 {
		aI = hB
		aJ = hC
		aK = hD
		a3 = cd
		aL = hE
		a4 = hF
		a5 = hG
		aM = hI
		aN = hJ
		aO = hK
		a6 = hL
		goto d
	}
	base.MemoryCopy(m, ph, cd, hH)
	aI = hB
	aJ = hC
	aK = hD
	a3 = cd
	aL = hE
	a4 = hF
	a5 = hG
	aM = hI
	aN = hJ
	aO = hK
	a6 = hL
	goto d
ci:
	gi = bp
	goto cj
ck:
	gj = lQ
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = gj
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = bo + gk<<2
	gl = dr - 4
	bq = *(*int32)(unsafe.Add(a, uint32(gl)))
	vQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+96))
	m.StepsLeft = b - 1
	vS = m.T0[vR].(func(*base.Module, int32) int32)(m, bq)
	a = m.M
	b = m.StepsLeft
	lR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if vS != 0 {
		goto cq
	}
	vV = *(*int32)(unsafe.Add(a, uint32(lR)+148))
	m.StepsLeft = b - 1
	vW = m.T0[vV].(func(*base.Module, int32) int32)(m, bq)
	a = m.M
	b = m.StepsLeft
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+8))
	lS = vY
cr:
	br = *(*int32)(unsafe.Add(a, uint32(dr)))
	vZ = *(*int32)(unsafe.Add(a, uint32(br)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+96))
	m.StepsLeft = b - 1
	v1 = m.T0[v0].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	b = m.StepsLeft
	lT = *(*int32)(unsafe.Add(a, uint32(br)))
	if v1 != 0 {
		goto cs
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(lT)+148))
	m.StepsLeft = b - 1
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	b = m.StepsLeft
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+8))
	lU = v7
ct:
	v8 = *(*int32)(unsafe.Add(a, uint32(lS)+4))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(v8))))
	v9 = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(v9))))
	if e == i {
		goto aC
	}
	if lJ == 0 {
		goto cu
	}
	if uint32(e) <= 55295 {
		goto cv
	}
	if uint32(e) <= 65535 {
		goto cw
	}
	if 1114111 < uint32(e) {
		bx = 3596
		goto z
	}
	if 919551 < uint32(e) {
		bx = 13540
		goto z
	}
	wy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[16]))))
	wz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+wy<<1)+uint32(_consts[17]))))
	bx = e&31 + wz<<2
z:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[17]))))
	if by&8 == 0 {
		goto cx
	}
	mp = int32(uint32(by)>>3) & 8190
	mq = int32(*(*int16)(unsafe.Add(a, uint32(mp)+uint32(_consts[18]))))
	if 0 <= mq {
		goto cy
	}
	if e == 73 {
		goto cz
	}
	if e == 304 {
		bz = e
		goto e
	}
cy:
	S = mq & 65535
	if S&512 != 0 {
		bz = e
		goto e
	}
	dH = mp + 25593970
	if S&16 != 0 {
		goto cA
	}
	mr = 0
cB:
	if mr == 0 {
		goto cC
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(S&15)+uint32(_consts[19]))))
	mt = 0
	if S&256 == mt {
		goto cD
	}
	mu = dH + ms<<2
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(mu))))
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(mu)+2)))
	gw = wB<<16 | wC
cE:
	if S&1024 != 0 {
		goto cF
	}
	mv = gw
cG:
	bA = e + mv
A:
	gx = bA
aD:
	if uint32(i) <= 55295 {
		goto cH
	}
	if uint32(i) <= 65535 {
		goto cI
	}
	if 1114111 < uint32(i) {
		bB = 3596
		goto B
	}
	if 919551 < uint32(i) {
		bB = 13540
		goto B
	}
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[16]))))
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&126+wI<<1)+uint32(_consts[17]))))
	bB = i&31 + wJ<<2
B:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[17]))))
	if bC&8 == 0 {
		goto cJ
	}
	mA = int32(uint32(bC)>>3) & 8190
	mB = int32(*(*int16)(unsafe.Add(a, uint32(mA)+uint32(_consts[18]))))
	if 0 <= mB {
		goto cK
	}
	if i == 73 {
		goto cL
	}
	if i == 304 {
		bD = i
		goto f
	}
cK:
	T = mB & 65535
	if T&512 != 0 {
		bD = i
		goto f
	}
	dI = mA + 25593970
	if T&16 != 0 {
		goto cM
	}
	mC = 0
cN:
	if mC == 0 {
		goto cO
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(T&15)+uint32(_consts[19]))))
	mE = 0
	if T&256 == mE {
		goto cP
	}
	mF = dI + mD<<2
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(mF))))
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(mF)+2)))
	gy = wL<<16 | wM
cQ:
	if T&1024 != 0 {
		goto cR
	}
	mG = gy
cS:
	bE = i + mG
C:
	gz = gx
	gA = bE
aE:
	if gz <= gA {
		goto aC
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(gl)))
	wR = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = wR
	*(*int32)(unsafe.Add(a, uint32(dr))) = wQ
	mK = gk - 1
	if mK != dq {
		gk = mK
		goto cp
	}
aC:
	mL = gj + 1
	if mL != gi {
		gj = mL
		goto co
	}
	goto cl
cq:
	vT = *(*int32)(unsafe.Add(a, uint32(lR)+92))
	m.StepsLeft = b - 1
	vU = m.T0[vT].(func(*base.Module, int32) int32)(m, bq)
	a = m.M
	b = m.StepsLeft
	lS = vU
	goto cr
cs:
	v2 = *(*int32)(unsafe.Add(a, uint32(lT)+92))
	m.StepsLeft = b - 1
	v3 = m.T0[v2].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	b = m.StepsLeft
	lU = v3
	goto ct
cu:
	m.StepsLeft = b - 1
	lV = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+24))
	if lW == 0 {
		goto cT
	}
	gn = lW
cU:
	wa = *(*int32)(unsafe.Add(a, uint32(gn)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+8))
	m.StepsLeft = b - 1
	wc = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, gn, e)
	a = m.M
	b = m.StepsLeft
	l5 = wc
cV:
	if l5 == 0 {
		goto cW
	}
	bw = e
cX:
	m.StepsLeft = b - 1
	mh = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+24))
	if mi == 0 {
		goto cY
	}
	gt = mi
cZ:
	wq = *(*int32)(unsafe.Add(a, uint32(gt)))
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+8))
	m.StepsLeft = b - 1
	ws = m.T0[wr].(func(*base.Module, int32, int32) int32)(m, gt, i)
	a = m.M
	b = m.StepsLeft
	if ws == 0 {
		gx = bw
		goto aD
	}
	gz = bw
	gA = i
	goto aE
c0:
	gp = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(gp)))
	if e < wd {
		dy = 0
		goto ah
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	du = dt - 1
	lY = 2
	if base.B2i32(dt == lY)|base.B2i32(dt < lY) != 0 {
		dy = du
		goto ah
	}
	we = *(*int32)(unsafe.Add(a, uint32(gp+dt<<2-8)))
	if we <= e {
		dy = du
		goto ah
	}
	dv = int32(uint32(du) >> 1)
	lZ = 0
	l3 = du
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(gp+dv<<2)))
	wf = base.B2i32(e < gq)
	if e < gq {
		goto c2
	}
	dw = dv
c3:
	if e < gq {
		goto c4
	}
	dx = l3
c5:
	l4 = int32(uint32(dw+dx) >> 1)
	if dw != l4 {
		dv = l4
		lZ = dw
		l3 = dx
		goto c1
	}
	dy = dx
ah:
	l5 = dy & 1
	goto cV
cT:
	ds = lV
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if gm == 0 {
		goto c0
	}
	lX = *(*int32)(unsafe.Add(a, uint32(gm)+28))
	if lX == 0 {
		ds = gm + 4
		goto c6
	}
	gn = lX
	goto cU
c2:
	dw = lZ
	goto c3
c4:
	dx = dv
	goto c5
cW:
	if uint32(e) <= 55295 {
		goto c7
	}
	if uint32(e) <= 65535 {
		goto c8
	}
	if 1114111 < uint32(e) {
		bs = 3596
		goto D
	}
	if 919551 < uint32(e) {
		bs = 13540
		goto D
	}
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[16]))))
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+wi<<1)+uint32(_consts[17]))))
	bs = e&31 + wj<<2
D:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[17]))))
	if bt&8 == 0 {
		goto c9
	}
	l7 = int32(uint32(bt)>>3) & 8190
	l8 = int32(*(*int16)(unsafe.Add(a, uint32(l7)+uint32(_consts[18]))))
	if 0 <= l8 {
		goto da
	}
	if e == 73 {
		goto db
	}
	if e == 304 {
		bu = e
		goto g
	}
da:
	R = l8 & 65535
	if R&512 != 0 {
		bu = e
		goto g
	}
	dz = l7 + 25593970
	if R&16 != 0 {
		goto dc
	}
	l9 = 0
dd:
	if l9 == 0 {
		goto de
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(R&15)+uint32(_consts[19]))))
	mb = 0
	if R&256 == mb {
		goto df
	}
	mc = dz + ma<<2
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(mc))))
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(mc)+2)))
	gr = wl<<16 | wm
dg:
	if R&1024 != 0 {
		goto dh
	}
	md = gr
di:
	bv = e + md
E:
	bw = bv
	goto cX
g:
	bv = bu
	goto E
c7:
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[17]))))
	bs = e&31 + wg<<2
	goto D
c8:
	if uint32(e) < 56320 {
		goto dj
	}
	l6 = 0
dk:
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+l6)+uint32(_consts[17]))))
	bs = e&31 + wh<<2
	goto D
dj:
	l6 = 640
	goto dk
c9:
	if bt&2 == 0 {
		bu = e
		goto g
	}
	bv = e + base.I32_extend16_s(bt)>>7
	goto E
db:
	bv = 105
	goto E
aF:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(me)%32))^int64(int32(-1)))&R)+uint32(_consts[19]))))
	if R&256 == 0 {
		goto dl
	}
	mg = dz + mf<<2
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(mg))))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(mg)+2)))
	bu = wo<<16 | wp
	goto g
dm:
	if R&1 == 0 {
		bu = e
		goto g
	}
	me = 0
	goto aF
dc:
	l9 = bt & 2
	goto dd
de:
	if R&2 == 0 {
		goto dm
	}
	me = 1
	goto aF
df:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(dz+ma<<1))))
	gr = wk
	goto dg
dh:
	md = mb - gr
	goto di
dl:
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(dz+mf<<1))))
	bv = wn
	goto E
dn:
	gu = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(gu)))
	if i < wt {
		dG = 0
		goto ai
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+16))
	dC = dB - 1
	mk = 2
	if base.B2i32(dB == mk)|base.B2i32(dB < mk) != 0 {
		dG = dC
		goto ai
	}
	wu = *(*int32)(unsafe.Add(a, uint32(gu+dB<<2-8)))
	if wu <= i {
		dG = dC
		goto ai
	}
	dD = int32(uint32(dC) >> 1)
	ml = 0
	mm = dC
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu+dD<<2)))
	wv = base.B2i32(i < gv)
	if i < gv {
		goto dp
	}
	dE = dD
dq:
	if i < gv {
		goto dr
	}
	dF = mm
ds:
	mn = int32(uint32(dE+dF) >> 1)
	if dE != mn {
		dD = mn
		ml = dE
		mm = dF
		goto do
	}
	dG = dF
ai:
	if dG&1 == 0 {
		gx = bw
		goto aD
	}
	gz = bw
	gA = i
	goto aE
cY:
	dA = mh
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(dA)+48))
	if gs == 0 {
		goto dn
	}
	mj = *(*int32)(unsafe.Add(a, uint32(gs)+28))
	if mj == 0 {
		dA = gs + 4
		goto dt
	}
	gt = mj
	goto cZ
dp:
	dE = ml
	goto dq
dr:
	dF = dD
	goto ds
e:
	bA = bz
	goto A
cv:
	ww = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[17]))))
	bx = e&31 + ww<<2
	goto z
cw:
	if uint32(e) < 56320 {
		goto du
	}
	mo = 0
dv:
	wx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+mo)+uint32(_consts[17]))))
	bx = e&31 + wx<<2
	goto z
du:
	mo = 640
	goto dv
cx:
	if by&2 == 0 {
		bz = e
		goto e
	}
	bA = e + base.I32_extend16_s(by)>>7
	goto A
cz:
	bA = 105
	goto A
aG:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(mw)%32))^int64(int32(-1)))&S)+uint32(_consts[19]))))
	if S&256 == 0 {
		goto dw
	}
	my = dH + mx<<2
	wE = int32(*(*uint16)(unsafe.Add(a, uint32(my))))
	wF = int32(*(*uint16)(unsafe.Add(a, uint32(my)+2)))
	bz = wE<<16 | wF
	goto e
dx:
	if S&1 == 0 {
		bz = e
		goto e
	}
	mw = 0
	goto aG
cA:
	mr = by & 2
	goto cB
cC:
	if S&2 == 0 {
		goto dx
	}
	mw = 1
	goto aG
cD:
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(dH+ms<<1))))
	gw = wA
	goto cE
cF:
	mv = mt - gw
	goto cG
dw:
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(dH+mx<<1))))
	bA = wD
	goto A
f:
	bE = bD
	goto C
cH:
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[17]))))
	bB = i&31 + wG<<2
	goto B
cI:
	if uint32(i) < 56320 {
		goto dy
	}
	mz = 0
dz:
	wH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454+mz)+uint32(_consts[17]))))
	bB = i&31 + wH<<2
	goto B
dy:
	mz = 640
	goto dz
cJ:
	if bC&2 == 0 {
		bD = i
		goto f
	}
	bE = i + base.I32_extend16_s(bC)>>7
	goto C
cL:
	bE = 105
	goto C
aH:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(mH)%32))^int64(int32(-1)))&T)+uint32(_consts[19]))))
	if T&256 == 0 {
		goto dA
	}
	mJ = dI + mI<<2
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(mJ))))
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(mJ)+2)))
	bD = wO<<16 | wP
	goto f
dB:
	if T&1 == 0 {
		bD = i
		goto f
	}
	mH = 0
	goto aH
cM:
	mC = bC & 2
	goto cN
cO:
	if T&2 == 0 {
		goto dB
	}
	mH = 1
	goto aH
cP:
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(dI+mD<<1))))
	gy = wK
	goto cQ
cR:
	mG = mE - gy
	goto cS
dA:
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(dI+mI<<1))))
	bE = wN
	goto C
cm:
	mM = lF
	mN = lG
	mO = lH
	mP = gh
	dJ = 3
	mQ = gh
	mR = lI
	mS = bo
	gB = vN<<2 - vO
	mT = lJ
	mU = aG
	mV = lK
	mW = lL
	mX = bo
	mY = lM
	mZ = lN
	m0 = lO
	m1 = lP
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wS = mM
	wT = mN
	wU = mO
	gC = 0
	wV = dJ << 1
	wW = mQ
	wX = mS
	wY = mR
	wZ = mP
	w0 = gB
	w1 = mT
	gF = gB
	w2 = dJ
	w3 = mU
	w4 = mV
	w5 = mW
	w6 = mX
	w7 = mY
	w8 = mZ
	w9 = m0
	xa = m1
	xc = dJ << 3
	m2 = wS
	m3 = wT
	m4 = wU
	bF = gC
	gD = wV
	m5 = wW
	dK = wX
	m6 = wY
	dL = wZ
	m7 = w0
	dM = w1
	gE = gF
	aZ = w2
	bG = w3
	m8 = w4
	m9 = w5
	na = w6
	nb = w7
	nc = w8
	nd = w9
	ne = xa
	xb = xc
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = bF + aZ
	if uint32(bG) <= uint32(nf) {
		goto dE
	}
	nj = bG - nf
	nk = 2
	nl = bF << (uint(nk) % 32)
	gJ = dK + nl
	gK = gJ + aZ<<(uint(nk)%32)
	bH = *(*int32)(unsafe.Add(a, uint32(gK-4)))
	xe = *(*int32)(unsafe.Add(a, uint32(bH)))
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+96))
	m.StepsLeft = b - 1
	xg = m.T0[xf].(func(*base.Module, int32) int32)(m, bH)
	a = m.M
	b = m.StepsLeft
	nm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if xg != 0 {
		goto dF
	}
	xj = *(*int32)(unsafe.Add(a, uint32(nm)+148))
	m.StepsLeft = b - 1
	xk = m.T0[xj].(func(*base.Module, int32) int32)(m, bH)
	a = m.M
	b = m.StepsLeft
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+8))
	nn = xm
dG:
	bI = *(*int32)(unsafe.Add(a, uint32(gK)))
	xn = *(*int32)(unsafe.Add(a, uint32(bI)))
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+96))
	m.StepsLeft = b - 1
	xp = m.T0[xo].(func(*base.Module, int32) int32)(m, bI)
	a = m.M
	b = m.StepsLeft
	no = *(*int32)(unsafe.Add(a, uint32(bI)))
	if xp != 0 {
		goto dH
	}
	xs = *(*int32)(unsafe.Add(a, uint32(no)+148))
	m.StepsLeft = b - 1
	xt = m.T0[xs].(func(*base.Module, int32) int32)(m, bI)
	a = m.M
	b = m.StepsLeft
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+4))
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+8))
	np = xv
dI:
	if uint32(aZ) < uint32(nj) {
		goto dJ
	}
	gL = nj
dK:
	nq = nl + dL
	xw = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(xw))))
	xx = *(*int32)(unsafe.Add(a, uint32(np)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(xx))))
	if f == j {
		goto aI
	}
	if dM == 0 {
		goto dL
	}
	if uint32(f) <= 55295 {
		goto dM
	}
	if uint32(f) <= 65535 {
		goto dN
	}
	if 1114111 < uint32(f) {
		bO = 3596
		goto F
	}
	if 919551 < uint32(f) {
		bO = 13540
		goto F
	}
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[16]))))
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+xW<<1)+uint32(_consts[17]))))
	bO = f&31 + xX<<2
F:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[17]))))
	if bP&8 == 0 {
		goto dO
	}
	nS = int32(uint32(bP)>>3) & 8190
	nT = int32(*(*int16)(unsafe.Add(a, uint32(nS)+uint32(_consts[18]))))
	if 0 <= nT {
		goto dP
	}
	if f == 73 {
		goto dQ
	}
	if f == 304 {
		bQ = f
		goto h
	}
dP:
	V = nT & 65535
	if V&512 != 0 {
		bQ = f
		goto h
	}
	d2 = nS + 25593970
	if V&16 != 0 {
		goto dR
	}
	nU = 0
dS:
	if nU == 0 {
		goto dT
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(V&15)+uint32(_consts[19]))))
	nW = 0
	if V&256 == nW {
		goto dU
	}
	nX = d2 + nV<<2
	xZ = int32(*(*uint16)(unsafe.Add(a, uint32(nX))))
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(nX)+2)))
	gV = xZ<<16 | x0
dV:
	if V&1024 != 0 {
		goto dW
	}
	nY = gV
dX:
	bR = f + nY
G:
	gW = bR
aJ:
	if uint32(j) <= 55295 {
		goto dY
	}
	if uint32(j) <= 65535 {
		goto dZ
	}
	if 1114111 < uint32(j) {
		bS = 3596
		goto H
	}
	if 919551 < uint32(j) {
		bS = 13540
		goto H
	}
	x6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>10)&4194302)+uint32(_consts[16]))))
	x7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&126+x6<<1)+uint32(_consts[17]))))
	bS = j&31 + x7<<2
H:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<1)+uint32(_consts[17]))))
	if bT&8 == 0 {
		goto d0
	}
	n3 = int32(uint32(bT)>>3) & 8190
	n4 = int32(*(*int16)(unsafe.Add(a, uint32(n3)+uint32(_consts[18]))))
	if 0 <= n4 {
		goto d1
	}
	if j == 73 {
		goto d2
	}
	if j == 304 {
		bU = j
		goto i
	}
d1:
	W = n4 & 65535
	if W&512 != 0 {
		bU = j
		goto i
	}
	d3 = n3 + 25593970
	if W&16 != 0 {
		goto d3
	}
	n5 = 0
d4:
	if n5 == 0 {
		goto d5
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(W&15)+uint32(_consts[19]))))
	n7 = 0
	if W&256 == n7 {
		goto d6
	}
	n8 = d3 + n6<<2
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8))))
	ya = int32(*(*uint16)(unsafe.Add(a, uint32(n8)+2)))
	gX = x9<<16 | ya
d7:
	if W&1024 != 0 {
		goto d8
	}
	n9 = gX
d9:
	bV = j + n9
I:
	gY = bV
	gZ = gW
aK:
	if gZ <= gY {
		goto aI
	}
	bW = gK
	g0 = gL
	a0 = nq
	bX = gJ
	g1 = aZ
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ye = *(*int32)(unsafe.Add(a, uint32(bY)))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+96))
	m.StepsLeft = b - 1
	yg = m.T0[yf].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b = m.StepsLeft
	od = *(*int32)(unsafe.Add(a, uint32(bY)))
	if yg != 0 {
		goto ea
	}
	yj = *(*int32)(unsafe.Add(a, uint32(od)+148))
	m.StepsLeft = b - 1
	yk = m.T0[yj].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b = m.StepsLeft
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+4))
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+8))
	oe = ym
eb:
	bZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	yn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+96))
	m.StepsLeft = b - 1
	yp = m.T0[yo].(func(*base.Module, int32) int32)(m, bZ)
	a = m.M
	b = m.StepsLeft
	of = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if yp != 0 {
		goto ec
	}
	ys = *(*int32)(unsafe.Add(a, uint32(of)+148))
	m.StepsLeft = b - 1
	yt = m.T0[ys].(func(*base.Module, int32) int32)(m, bZ)
	a = m.M
	b = m.StepsLeft
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+8))
	og = yv
ed:
	yw = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(yw))))
	yx = *(*int32)(unsafe.Add(a, uint32(og)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(yx))))
	if g != k {
		goto ee
	}
ef:
	ze = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ze
	o3 = 4
	o4 = a0 + o3
	o5 = g1 - 1
	if o5 != 0 {
		a0 = o4
		bX = bX + o3
		g1 = o5
		goto aL
	}
	hg = bW
	hh = 0
	hi = g0
	hj = o4
aM:
	o9 = 2
	hk = hg
	pa = hh<<(uint(o9)%32) + hi<<(uint(o9)%32)
	hl = hj
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zg = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = zg
	hm = 4
	pb = pa - hm
	if pb != 0 {
		hk = hk + hm
		pa = pb
		hl = hl + hm
		goto eg
	}
	pc = bF + gD
	if uint32(pc) < uint32(bG) {
		gC = pc
		gF = gE - xb
		bF = gC
		gE = gF
		goto dD
	}
	hn = m2
	ho = m3
	hp = m4
	hq = gD
	hr = m5
	pd = dK
	hs = m6
	ht = dL
	pe = m7
	pf = dM
	el = bG
	hu = m8
	hv = m9
	hw = na
	hx = nb
	hy = nc
	hz = nd
	hA = ne
eh:
	if uint32(hq) < uint32(el) {
		mM = hn
		mN = ho
		mO = hp
		mP = pd
		dJ = hq
		mQ = hr
		mR = hs
		mS = ht
		gB = pe
		mT = pf
		mU = el
		mV = hu
		mW = hv
		mX = hw
		mY = hx
		mZ = hy
		m0 = hz
		m1 = hA
		goto dC
	}
	hB = hn
	hC = ho
	hD = hp
	cd = hr
	hE = hs
	pg = ht
	hF = el
	hG = hu
	hH = hv
	ph = hw
	hI = hx
	hJ = hy
	hK = hz
	hL = hA
	goto cn
dE:
	ng = bF << 2
	gG = dK + ng
	gH = ng + dL
	nh = gE
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xd = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = xd
	gI = 4
	ni = nh - gI
	if ni != 0 {
		gG = gG + gI
		gH = gH + gI
		nh = ni
		goto ei
	}
	hn = m2
	ho = m3
	hp = m4
	hq = gD
	hr = m5
	pd = dK
	hs = m6
	ht = dL
	pe = m7
	pf = dM
	el = bG
	hu = m8
	hv = m9
	hw = na
	hx = nb
	hy = nc
	hz = nd
	hA = ne
	goto eh
dF:
	xh = *(*int32)(unsafe.Add(a, uint32(nm)+92))
	m.StepsLeft = b - 1
	xi = m.T0[xh].(func(*base.Module, int32) int32)(m, bH)
	a = m.M
	b = m.StepsLeft
	nn = xi
	goto dG
dH:
	xq = *(*int32)(unsafe.Add(a, uint32(no)+92))
	m.StepsLeft = b - 1
	xr = m.T0[xq].(func(*base.Module, int32) int32)(m, bI)
	a = m.M
	b = m.StepsLeft
	np = xr
	goto dI
dJ:
	gL = aZ
	goto dK
aI:
	hg = gJ
	hh = aZ
	hi = gL
	hj = nq
	goto aM
dL:
	m.StepsLeft = b - 1
	nr = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+24))
	if ns == 0 {
		goto ej
	}
	gN = ns
ek:
	xy = *(*int32)(unsafe.Add(a, uint32(gN)))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+8))
	m.StepsLeft = b - 1
	xA = m.T0[xz].(func(*base.Module, int32, int32) int32)(m, gN, f)
	a = m.M
	b = m.StepsLeft
	ny = xA
el:
	if ny == 0 {
		goto em
	}
	bN = f
en:
	m.StepsLeft = b - 1
	nK = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+24))
	if nL == 0 {
		goto eo
	}
	gS = nL
ep:
	xO = *(*int32)(unsafe.Add(a, uint32(gS)))
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+8))
	m.StepsLeft = b - 1
	xQ = m.T0[xP].(func(*base.Module, int32, int32) int32)(m, gS, j)
	a = m.M
	b = m.StepsLeft
	if xQ == 0 {
		gW = bN
		goto aJ
	}
	gY = j
	gZ = bN
	goto aK
eq:
	gO = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	xB = *(*int32)(unsafe.Add(a, uint32(gO)))
	if f < xB {
		dT = 0
		goto aj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	dP = dO - 1
	nu = 2
	if base.B2i32(dO == nu)|base.B2i32(dO < nu) != 0 {
		dT = dP
		goto aj
	}
	xC = *(*int32)(unsafe.Add(a, uint32(gO+dO<<2-8)))
	if xC <= f {
		dT = dP
		goto aj
	}
	dQ = int32(uint32(dP) >> 1)
	nv = 0
	nw = dP
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(gO+dQ<<2)))
	xD = base.B2i32(f < gP)
	if f < gP {
		goto es
	}
	dR = dQ
et:
	if f < gP {
		goto eu
	}
	dS = nw
ev:
	nx = int32(uint32(dR+dS) >> 1)
	if dR != nx {
		dQ = nx
		nv = dR
		nw = dS
		goto er
	}
	dT = dS
aj:
	ny = dT & 1
	goto el
ej:
	dN = nr
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(dN)+48))
	if gM == 0 {
		goto eq
	}
	nt = *(*int32)(unsafe.Add(a, uint32(gM)+28))
	if nt == 0 {
		dN = gM + 4
		goto ew
	}
	gN = nt
	goto ek
es:
	dR = nv
	goto et
eu:
	dS = dQ
	goto ev
em:
	if uint32(f) <= 55295 {
		goto ex
	}
	if uint32(f) <= 65535 {
		goto ey
	}
	if 1114111 < uint32(f) {
		bJ = 3596
		goto J
	}
	if 919551 < uint32(f) {
		bJ = 13540
		goto J
	}
	xG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[16]))))
	xH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+xG<<1)+uint32(_consts[17]))))
	bJ = f&31 + xH<<2
J:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[17]))))
	if bK&8 == 0 {
		goto ez
	}
	nA = int32(uint32(bK)>>3) & 8190
	nB = int32(*(*int16)(unsafe.Add(a, uint32(nA)+uint32(_consts[18]))))
	if 0 <= nB {
		goto eA
	}
	if f == 73 {
		goto eB
	}
	if f == 304 {
		bL = f
		goto j
	}
eA:
	U = nB & 65535
	if U&512 != 0 {
		bL = f
		goto j
	}
	dU = nA + 25593970
	if U&16 != 0 {
		goto eC
	}
	nC = 0
eD:
	if nC == 0 {
		goto eE
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(U&15)+uint32(_consts[19]))))
	nE = 0
	if U&256 == nE {
		goto eF
	}
	nF = dU + nD<<2
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32(nF))))
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(nF)+2)))
	gQ = xJ<<16 | xK
eG:
	if U&1024 != 0 {
		goto eH
	}
	nG = gQ
eI:
	bM = f + nG
K:
	bN = bM
	goto en
j:
	bM = bL
	goto K
ex:
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[17]))))
	bJ = f&31 + xE<<2
	goto J
ey:
	if uint32(f) < 56320 {
		goto eJ
	}
	nz = 0
eK:
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+nz)+uint32(_consts[17]))))
	bJ = f&31 + xF<<2
	goto J
eJ:
	nz = 640
	goto eK
ez:
	if bK&2 == 0 {
		bL = f
		goto j
	}
	bM = f + base.I32_extend16_s(bK)>>7
	goto K
eB:
	bM = 105
	goto K
aN:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(nH)%32))^int64(int32(-1)))&U)+uint32(_consts[19]))))
	if U&256 == 0 {
		goto eL
	}
	nJ = dU + nI<<2
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(nJ))))
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(nJ)+2)))
	bL = xM<<16 | xN
	goto j
eM:
	if U&1 == 0 {
		bL = f
		goto j
	}
	nH = 0
	goto aN
eC:
	nC = bK & 2
	goto eD
eE:
	if U&2 == 0 {
		goto eM
	}
	nH = 1
	goto aN
eF:
	xI = int32(*(*uint16)(unsafe.Add(a, uint32(dU+nD<<1))))
	gQ = xI
	goto eG
eH:
	nG = nE - gQ
	goto eI
eL:
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(dU+nI<<1))))
	bM = xL
	goto K
eN:
	gT = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	xR = *(*int32)(unsafe.Add(a, uint32(gT)))
	if j < xR {
		d1 = 0
		goto ak
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	dX = dW - 1
	nN = 2
	if base.B2i32(dW == nN)|base.B2i32(dW < nN) != 0 {
		d1 = dX
		goto ak
	}
	xS = *(*int32)(unsafe.Add(a, uint32(gT+dW<<2-8)))
	if xS <= j {
		d1 = dX
		goto ak
	}
	dY = int32(uint32(dX) >> 1)
	nO = 0
	nP = dX
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(gT+dY<<2)))
	xT = base.B2i32(j < gU)
	if j < gU {
		goto eP
	}
	dZ = dY
eQ:
	if j < gU {
		goto eR
	}
	d0 = nP
eS:
	nQ = int32(uint32(dZ+d0) >> 1)
	if dZ != nQ {
		dY = nQ
		nO = dZ
		nP = d0
		goto eO
	}
	d1 = d0
ak:
	if d1&1 == 0 {
		gW = bN
		goto aJ
	}
	gY = j
	gZ = bN
	goto aK
eo:
	dV = nK
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	if gR == 0 {
		goto eN
	}
	nM = *(*int32)(unsafe.Add(a, uint32(gR)+28))
	if nM == 0 {
		dV = gR + 4
		goto eT
	}
	gS = nM
	goto ep
eP:
	dZ = nO
	goto eQ
eR:
	d0 = dY
	goto eS
h:
	bR = bQ
	goto G
dM:
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[17]))))
	bO = f&31 + xU<<2
	goto F
dN:
	if uint32(f) < 56320 {
		goto eU
	}
	nR = 0
eV:
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+nR)+uint32(_consts[17]))))
	bO = f&31 + xV<<2
	goto F
eU:
	nR = 640
	goto eV
dO:
	if bP&2 == 0 {
		bQ = f
		goto h
	}
	bR = f + base.I32_extend16_s(bP)>>7
	goto G
dQ:
	bR = 105
	goto G
aO:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(nZ)%32))^int64(int32(-1)))&V)+uint32(_consts[19]))))
	if V&256 == 0 {
		goto eW
	}
	n1 = d2 + n0<<2
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(n1))))
	x3 = int32(*(*uint16)(unsafe.Add(a, uint32(n1)+2)))
	bQ = x2<<16 | x3
	goto h
eX:
	if V&1 == 0 {
		bQ = f
		goto h
	}
	nZ = 0
	goto aO
dR:
	nU = bP & 2
	goto dS
dT:
	if V&2 == 0 {
		goto eX
	}
	nZ = 1
	goto aO
dU:
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(d2+nV<<1))))
	gV = xY
	goto dV
dW:
	nY = nW - gV
	goto dX
eW:
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+n0<<1))))
	bR = x1
	goto G
i:
	bV = bU
	goto I
dY:
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&268435454)+uint32(_consts[17]))))
	bS = j&31 + x4<<2
	goto H
dZ:
	if uint32(j) < 56320 {
		goto eY
	}
	n2 = 0
eZ:
	x5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&268435454+n2)+uint32(_consts[17]))))
	bS = j&31 + x5<<2
	goto H
eY:
	n2 = 640
	goto eZ
d0:
	if bT&2 == 0 {
		bU = j
		goto i
	}
	bV = j + base.I32_extend16_s(bT)>>7
	goto I
d2:
	bV = 105
	goto I
aP:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(oa)%32))^int64(int32(-1)))&W)+uint32(_consts[19]))))
	if W&256 == 0 {
		goto e0
	}
	oc = d3 + ob<<2
	yc = int32(*(*uint16)(unsafe.Add(a, uint32(oc))))
	yd = int32(*(*uint16)(unsafe.Add(a, uint32(oc)+2)))
	bU = yc<<16 | yd
	goto i
e1:
	if W&1 == 0 {
		bU = j
		goto i
	}
	oa = 0
	goto aP
d3:
	n5 = bT & 2
	goto d4
d5:
	if W&2 == 0 {
		goto e1
	}
	oa = 1
	goto aP
d6:
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(d3+n6<<1))))
	gX = x8
	goto d7
d8:
	n9 = n7 - gX
	goto d9
e0:
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(d3+ob<<1))))
	bV = yb
	goto I
e2:
	hg = bX
	hh = g1
	hi = 0
	hj = o7
	goto aM
ea:
	yh = *(*int32)(unsafe.Add(a, uint32(od)+92))
	m.StepsLeft = b - 1
	yi = m.T0[yh].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b = m.StepsLeft
	oe = yi
	goto eb
ec:
	yq = *(*int32)(unsafe.Add(a, uint32(of)+92))
	m.StepsLeft = b - 1
	yr = m.T0[yq].(func(*base.Module, int32) int32)(m, bZ)
	a = m.M
	b = m.StepsLeft
	og = yr
	goto ed
e3:
	zf = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = zf
	o6 = 4
	o7 = a0 + o6
	o8 = g0 - 1
	if o8 != 0 {
		bW = bW + o6
		g0 = o8
		a0 = o7
		goto aL
	}
	goto e2
ee:
	if dM == 0 {
		goto e4
	}
	if uint32(g) <= 55295 {
		goto e5
	}
	if uint32(g) <= 65535 {
		goto e6
	}
	if 1114111 < uint32(g) {
		b5 = 3596
		goto L
	}
	if 919551 < uint32(g) {
		b5 = 13540
		goto L
	}
	yW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[16]))))
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+yW<<1)+uint32(_consts[17]))))
	b5 = g&31 + yX<<2
L:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b5<<1)+uint32(_consts[17]))))
	if b6&8 == 0 {
		goto e7
	}
	oI = int32(uint32(b6)>>3) & 8190
	oJ = int32(*(*int16)(unsafe.Add(a, uint32(oI)+uint32(_consts[18]))))
	if 0 <= oJ {
		goto e8
	}
	if g == 73 {
		goto e9
	}
	if g == 304 {
		b7 = g
		goto k
	}
e8:
	Y = oJ & 65535
	if Y&512 != 0 {
		b7 = g
		goto k
	}
	ej = oI + 25593970
	if Y&16 != 0 {
		goto fa
	}
	oK = 0
fb:
	if oK == 0 {
		goto fc
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(Y&15)+uint32(_consts[19]))))
	oM = 0
	if Y&256 == oM {
		goto fd
	}
	oN = ej + oL<<2
	yZ = int32(*(*uint16)(unsafe.Add(a, uint32(oN))))
	y0 = int32(*(*uint16)(unsafe.Add(a, uint32(oN)+2)))
	hb = yZ<<16 | y0
fe:
	if Y&1024 != 0 {
		goto ff
	}
	oO = hb
fg:
	b8 = g + oO
M:
	hc = b8
aQ:
	if uint32(k) <= 55295 {
		goto fh
	}
	if uint32(k) <= 65535 {
		goto fi
	}
	if 1114111 < uint32(k) {
		b9 = 3596
		goto N
	}
	if 919551 < uint32(k) {
		b9 = 13540
		goto N
	}
	y6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>10)&4194302)+uint32(_consts[16]))))
	y7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&126+y6<<1)+uint32(_consts[17]))))
	b9 = k&31 + y7<<2
N:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[17]))))
	if ca&8 == 0 {
		goto fj
	}
	oT = int32(uint32(ca)>>3) & 8190
	oU = int32(*(*int16)(unsafe.Add(a, uint32(oT)+uint32(_consts[18]))))
	if 0 <= oU {
		goto fk
	}
	if k == 73 {
		goto fl
	}
	if k == 304 {
		cb = k
		goto l
	}
fk:
	Z = oU & 65535
	if Z&512 != 0 {
		cb = k
		goto l
	}
	ek = oT + 25593970
	if Z&16 != 0 {
		goto fm
	}
	oV = 0
fn:
	if oV == 0 {
		goto fo
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(Z&15)+uint32(_consts[19]))))
	oX = 0
	if Z&256 == oX {
		goto fp
	}
	oY = ek + oW<<2
	y9 = int32(*(*uint16)(unsafe.Add(a, uint32(oY))))
	za = int32(*(*uint16)(unsafe.Add(a, uint32(oY)+2)))
	hd = y9<<16 | za
fq:
	if Z&1024 != 0 {
		goto fr
	}
	oZ = hd
fs:
	cc = k + oZ
O:
	he = cc
	hf = hc
aR:
	if he < hf {
		goto e3
	}
	goto ef
e4:
	m.StepsLeft = b - 1
	oh = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+24))
	if oi == 0 {
		goto ft
	}
	g3 = oi
fu:
	yy = *(*int32)(unsafe.Add(a, uint32(g3)))
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+8))
	m.StepsLeft = b - 1
	yA = m.T0[yz].(func(*base.Module, int32, int32) int32)(m, g3, g)
	a = m.M
	b = m.StepsLeft
	oo = yA
fv:
	if oo == 0 {
		goto fw
	}
	b4 = g
fx:
	m.StepsLeft = b - 1
	oA = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+24))
	if oB == 0 {
		goto fy
	}
	g8 = oB
fz:
	yO = *(*int32)(unsafe.Add(a, uint32(g8)))
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+8))
	m.StepsLeft = b - 1
	yQ = m.T0[yP].(func(*base.Module, int32, int32) int32)(m, g8, k)
	a = m.M
	b = m.StepsLeft
	if yQ == 0 {
		hc = b4
		goto aQ
	}
	he = k
	hf = b4
	goto aR
fA:
	g4 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	yB = *(*int32)(unsafe.Add(a, uint32(g4)))
	if g < yB {
		ea = 0
		goto al
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	d6 = d5 - 1
	ok = 2
	if base.B2i32(d5 == ok)|base.B2i32(d5 < ok) != 0 {
		ea = d6
		goto al
	}
	yC = *(*int32)(unsafe.Add(a, uint32(g4+d5<<2-8)))
	if yC <= g {
		ea = d6
		goto al
	}
	d7 = int32(uint32(d6) >> 1)
	ol = 0
	om = d6
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+d7<<2)))
	yD = base.B2i32(g < g5)
	if g < g5 {
		goto fC
	}
	d8 = d7
fD:
	if g < g5 {
		goto fE
	}
	d9 = om
fF:
	on = int32(uint32(d8+d9) >> 1)
	if d8 != on {
		d7 = on
		ol = d8
		om = d9
		goto fB
	}
	ea = d9
al:
	oo = ea & 1
	goto fv
ft:
	d4 = oh
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d4)+48))
	if g2 == 0 {
		goto fA
	}
	oj = *(*int32)(unsafe.Add(a, uint32(g2)+28))
	if oj == 0 {
		d4 = g2 + 4
		goto fG
	}
	g3 = oj
	goto fu
fC:
	d8 = ol
	goto fD
fE:
	d9 = d7
	goto fF
fw:
	if uint32(g) <= 55295 {
		goto fH
	}
	if uint32(g) <= 65535 {
		goto fI
	}
	if 1114111 < uint32(g) {
		b0 = 3596
		goto P
	}
	if 919551 < uint32(g) {
		b0 = 13540
		goto P
	}
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[16]))))
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+yG<<1)+uint32(_consts[17]))))
	b0 = g&31 + yH<<2
P:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<1)+uint32(_consts[17]))))
	if b1&8 == 0 {
		goto fJ
	}
	oq = int32(uint32(b1)>>3) & 8190
	or = int32(*(*int16)(unsafe.Add(a, uint32(oq)+uint32(_consts[18]))))
	if 0 <= or {
		goto fK
	}
	if g == 73 {
		goto fL
	}
	if g == 304 {
		b2 = g
		goto m
	}
fK:
	X = or & 65535
	if X&512 != 0 {
		b2 = g
		goto m
	}
	eb = oq + 25593970
	if X&16 != 0 {
		goto fM
	}
	os = 0
fN:
	if os == 0 {
		goto fO
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(X&15)+uint32(_consts[19]))))
	ou = 0
	if X&256 == ou {
		goto fP
	}
	ov = eb + ot<<2
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(ov))))
	yK = int32(*(*uint16)(unsafe.Add(a, uint32(ov)+2)))
	g6 = yJ<<16 | yK
fQ:
	if X&1024 != 0 {
		goto fR
	}
	ow = g6
fS:
	b3 = g + ow
Q:
	b4 = b3
	goto fx
m:
	b3 = b2
	goto Q
fH:
	yE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[17]))))
	b0 = g&31 + yE<<2
	goto P
fI:
	if uint32(g) < 56320 {
		goto fT
	}
	op = 0
fU:
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+op)+uint32(_consts[17]))))
	b0 = g&31 + yF<<2
	goto P
fT:
	op = 640
	goto fU
fJ:
	if b1&2 == 0 {
		b2 = g
		goto m
	}
	b3 = g + base.I32_extend16_s(b1)>>7
	goto Q
fL:
	b3 = 105
	goto Q
aS:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ox)%32))^int64(int32(-1)))&X)+uint32(_consts[19]))))
	if X&256 == 0 {
		goto fV
	}
	oz = eb + oy<<2
	yM = int32(*(*uint16)(unsafe.Add(a, uint32(oz))))
	yN = int32(*(*uint16)(unsafe.Add(a, uint32(oz)+2)))
	b2 = yM<<16 | yN
	goto m
fW:
	if X&1 == 0 {
		b2 = g
		goto m
	}
	ox = 0
	goto aS
fM:
	os = b1 & 2
	goto fN
fO:
	if X&2 == 0 {
		goto fW
	}
	ox = 1
	goto aS
fP:
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(eb+ot<<1))))
	g6 = yI
	goto fQ
fR:
	ow = ou - g6
	goto fS
fV:
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(eb+oy<<1))))
	b3 = yL
	goto Q
fX:
	g9 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	yR = *(*int32)(unsafe.Add(a, uint32(g9)))
	if k < yR {
		ei = 0
		goto am
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	ee = ed - 1
	oD = 2
	if base.B2i32(ed == oD)|base.B2i32(ed < oD) != 0 {
		ei = ee
		goto am
	}
	yS = *(*int32)(unsafe.Add(a, uint32(g9+ed<<2-8)))
	if yS <= k {
		ei = ee
		goto am
	}
	ef = int32(uint32(ee) >> 1)
	oE = 0
	oF = ee
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g9+ef<<2)))
	yT = base.B2i32(k < ha)
	if k < ha {
		goto fZ
	}
	eg = ef
f0:
	if k < ha {
		goto f1
	}
	eh = oF
f2:
	oG = int32(uint32(eg+eh) >> 1)
	if eg != oG {
		ef = oG
		oE = eg
		oF = eh
		goto fY
	}
	ei = eh
am:
	if ei&1 == 0 {
		hc = b4
		goto aQ
	}
	he = k
	hf = b4
	goto aR
fy:
	ec = oA
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	if g7 == 0 {
		goto fX
	}
	oC = *(*int32)(unsafe.Add(a, uint32(g7)+28))
	if oC == 0 {
		ec = g7 + 4
		goto f3
	}
	g8 = oC
	goto fz
fZ:
	eg = oE
	goto f0
f1:
	eh = ef
	goto f2
k:
	b8 = b7
	goto M
e5:
	yU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[17]))))
	b5 = g&31 + yU<<2
	goto L
e6:
	if uint32(g) < 56320 {
		goto f4
	}
	oH = 0
f5:
	yV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+oH)+uint32(_consts[17]))))
	b5 = g&31 + yV<<2
	goto L
f4:
	oH = 640
	goto f5
e7:
	if b6&2 == 0 {
		b7 = g
		goto k
	}
	b8 = g + base.I32_extend16_s(b6)>>7
	goto M
e9:
	b8 = 105
	goto M
aT:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(oP)%32))^int64(int32(-1)))&Y)+uint32(_consts[19]))))
	if Y&256 == 0 {
		goto f6
	}
	oR = ej + oQ<<2
	y2 = int32(*(*uint16)(unsafe.Add(a, uint32(oR))))
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(oR)+2)))
	b7 = y2<<16 | y3
	goto k
f7:
	if Y&1 == 0 {
		b7 = g
		goto k
	}
	oP = 0
	goto aT
fa:
	oK = b6 & 2
	goto fb
fc:
	if Y&2 == 0 {
		goto f7
	}
	oP = 1
	goto aT
fd:
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(ej+oL<<1))))
	hb = yY
	goto fe
ff:
	oO = oM - hb
	goto fg
f6:
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(ej+oQ<<1))))
	b8 = y1
	goto M
l:
	cc = cb
	goto O
fh:
	y4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&268435454)+uint32(_consts[17]))))
	b9 = k&31 + y4<<2
	goto N
fi:
	if uint32(k) < 56320 {
		goto f8
	}
	oS = 0
f9:
	y5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&268435454+oS)+uint32(_consts[17]))))
	b9 = k&31 + y5<<2
	goto N
f8:
	oS = 640
	goto f9
fj:
	if ca&2 == 0 {
		cb = k
		goto l
	}
	cc = k + base.I32_extend16_s(ca)>>7
	goto O
fl:
	cc = 105
	goto O
aU:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(o0)%32))^int64(int32(-1)))&Z)+uint32(_consts[19]))))
	if Z&256 == 0 {
		goto ga
	}
	o2 = ek + o1<<2
	zc = int32(*(*uint16)(unsafe.Add(a, uint32(o2))))
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(o2)+2)))
	cb = zc<<16 | zd
	goto l
gb:
	if Z&1 == 0 {
		cb = k
		goto l
	}
	o0 = 0
	goto aU
fm:
	oV = ca & 2
	goto fn
fo:
	if Z&2 == 0 {
		goto gb
	}
	o0 = 1
	goto aU
fp:
	y8 = int32(*(*uint16)(unsafe.Add(a, uint32(ek+oW<<1))))
	hd = y8
	goto fq
fr:
	oZ = oX - hd
	goto fs
ga:
	zb = int32(*(*uint16)(unsafe.Add(a, uint32(ek+o1<<1))))
	cc = zb
	goto O
ca:
	hP = ce
	goto cb
cc:
	hQ = -1
	hR = hN
	pk = pj
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = hR
	pl = hQ
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a1)))
	zj = *(*int32)(unsafe.Add(a, uint32(cf)))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+96))
	m.StepsLeft = b - 1
	zl = m.T0[zk].(func(*base.Module, int32) int32)(m, cf)
	a = m.M
	b = m.StepsLeft
	pm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if zl != 0 {
		goto ge
	}
	zo = *(*int32)(unsafe.Add(a, uint32(pm)+148))
	m.StepsLeft = b - 1
	zp = m.T0[zo].(func(*base.Module, int32) int32)(m, cf)
	a = m.M
	b = m.StepsLeft
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+4))
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+8))
	pn = zr
gf:
	cg = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	zs = *(*int32)(unsafe.Add(a, uint32(cg)))
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+96))
	m.StepsLeft = b - 1
	zu = m.T0[zt].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	b = m.StepsLeft
	po = *(*int32)(unsafe.Add(a, uint32(cg)))
	if zu != 0 {
		goto gg
	}
	zx = *(*int32)(unsafe.Add(a, uint32(po)+148))
	m.StepsLeft = b - 1
	zy = m.T0[zx].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	b = m.StepsLeft
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+4))
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+8))
	pp = zA
gh:
	zB = *(*int32)(unsafe.Add(a, uint32(pn)+4))
	zC = int32(*(*uint16)(unsafe.Add(a, uint32(zB))))
	zD = *(*int32)(unsafe.Add(a, uint32(pp)+4))
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(zD))))
	if uint32(zE) < uint32(zC) {
		goto gi
	}
gj:
	pr = 1
	ps = pk + pr
	if ps != hP {
		hQ = hQ - pr
		hR = hR + 4
		pk = ps
		goto gc
	}
	goto cd
ge:
	zm = *(*int32)(unsafe.Add(a, uint32(pm)+92))
	m.StepsLeft = b - 1
	zn = m.T0[zm].(func(*base.Module, int32) int32)(m, cf)
	a = m.M
	b = m.StepsLeft
	pn = zn
	goto gf
gg:
	zv = *(*int32)(unsafe.Add(a, uint32(po)+92))
	m.StepsLeft = b - 1
	zw = m.T0[zv].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	b = m.StepsLeft
	pp = zw
	goto gh
gi:
	Ij = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_rotl(Ij, int64(32))
	pq = pl + 1
	if pq != 0 {
		a1 = a1 - 4
		pl = pq
		goto gd
	}
	goto gj
ce:
	hS = aH
	hT = em
	hU = 3
	ch = hS
	en = hT
	aa = hU
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = aa << 1
	ci = 0
	hW = ar<<2 - pi
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = ci + aa
	if uint32(x) <= uint32(pt) {
		goto gm
	}
	px = x - pt
	py = 2
	pz = ci << (uint(py) % 32)
	h0 = en + pz
	h1 = h0 + aa<<(uint(py)%32)
	cj = *(*int32)(unsafe.Add(a, uint32(h1-4)))
	zG = *(*int32)(unsafe.Add(a, uint32(cj)))
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+96))
	m.StepsLeft = b - 1
	zI = m.T0[zH].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	b = m.StepsLeft
	pA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if zI != 0 {
		goto gn
	}
	zL = *(*int32)(unsafe.Add(a, uint32(pA)+148))
	m.StepsLeft = b - 1
	zM = m.T0[zL].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	b = m.StepsLeft
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+4))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+8))
	pB = zO
gp:
	ck = *(*int32)(unsafe.Add(a, uint32(h1)))
	zP = *(*int32)(unsafe.Add(a, uint32(ck)))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+96))
	m.StepsLeft = b - 1
	zR = m.T0[zQ].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	b = m.StepsLeft
	pC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if zR != 0 {
		goto gq
	}
	zU = *(*int32)(unsafe.Add(a, uint32(pC)+148))
	m.StepsLeft = b - 1
	zV = m.T0[zU].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	b = m.StepsLeft
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+4))
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+8))
	pD = zX
gr:
	if uint32(aa) < uint32(px) {
		goto gs
	}
	h2 = px
gt:
	pE = ch + pz
	zY = *(*int32)(unsafe.Add(a, uint32(pB)+4))
	zZ = int32(*(*uint16)(unsafe.Add(a, uint32(zY))))
	z0 = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	z1 = int32(*(*uint16)(unsafe.Add(a, uint32(z0))))
	if uint32(zZ) <= uint32(z1) {
		goto gu
	}
	a2 = pE
	cl = h1
	cm = h0
	h3 = aa
	h4 = h2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	z2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+96))
	m.StepsLeft = b - 1
	z4 = m.T0[z3].(func(*base.Module, int32) int32)(m, cn)
	a = m.M
	b = m.StepsLeft
	pF = *(*int32)(unsafe.Add(a, uint32(cn)))
	if z4 != 0 {
		goto gv
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(pF)+148))
	m.StepsLeft = b - 1
	z8 = m.T0[z7].(func(*base.Module, int32) int32)(m, cn)
	a = m.M
	b = m.StepsLeft
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+4))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+8))
	pG = Aa
gw:
	co = *(*int32)(unsafe.Add(a, uint32(cl)))
	Ab = *(*int32)(unsafe.Add(a, uint32(co)))
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+96))
	m.StepsLeft = b - 1
	Ad = m.T0[Ac].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	pH = *(*int32)(unsafe.Add(a, uint32(co)))
	if Ad != 0 {
		goto gx
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(pH)+148))
	m.StepsLeft = b - 1
	Ah = m.T0[Ag].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+4))
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+8))
	pI = Aj
gy:
	Ak = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	Al = int32(*(*uint16)(unsafe.Add(a, uint32(Ak))))
	Am = *(*int32)(unsafe.Add(a, uint32(pI)+4))
	An = int32(*(*uint16)(unsafe.Add(a, uint32(Am))))
	if uint32(Al) <= uint32(An) {
		goto gz
	}
	pM = 4
	pN = a2 + pM
	Ap = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Ap
	pO = h4 - 1
	if pO != 0 {
		a2 = pN
		cl = cl + pM
		h4 = pO
		goto aV
	}
	h5 = pN
	h6 = cm
	h7 = h3
	h8 = 0
aW:
	pP = 2
	h9 = h5
	pQ = h7<<(uint(pP)%32) + h8<<(uint(pP)%32)
	ia = h6
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = Aq
	ib = 4
	pR = pQ - ib
	if pR != 0 {
		h9 = h9 + ib
		pQ = pR
		ia = ia + ib
		goto gA
	}
	pS = ci + hV
	if uint32(pS) < uint32(x) {
		ci = pS
		hW = hW - aa<<3
		goto gl
	}
gB:
	if uint32(hV) < uint32(x) {
		hS = en
		hT = ch
		hU = hV
		ch = hS
		en = hT
		aa = hU
		goto gk
	}
	pT = ch
	goto cf
gm:
	pu = ci << 2
	hX = en + pu
	hY = ch + pu
	pv = hW
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zF = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = zF
	hZ = 4
	pw = pv - hZ
	if pw != 0 {
		hX = hX + hZ
		hY = hY + hZ
		pv = pw
		goto gC
	}
	goto gB
gn:
	zJ = *(*int32)(unsafe.Add(a, uint32(pA)+92))
	m.StepsLeft = b - 1
	zK = m.T0[zJ].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	b = m.StepsLeft
	pB = zK
	goto gp
gq:
	zS = *(*int32)(unsafe.Add(a, uint32(pC)+92))
	m.StepsLeft = b - 1
	zT = m.T0[zS].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	b = m.StepsLeft
	pD = zT
	goto gr
gs:
	h2 = aa
	goto gt
gu:
	h5 = pE
	h6 = h0
	h7 = aa
	h8 = h2
	goto aW
gv:
	z5 = *(*int32)(unsafe.Add(a, uint32(pF)+92))
	m.StepsLeft = b - 1
	z6 = m.T0[z5].(func(*base.Module, int32) int32)(m, cn)
	a = m.M
	b = m.StepsLeft
	pG = z6
	goto gw
gx:
	Ae = *(*int32)(unsafe.Add(a, uint32(pH)+92))
	m.StepsLeft = b - 1
	Af = m.T0[Ae].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	pI = Af
	goto gy
gz:
	Ao = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Ao
	pJ = 4
	pK = a2 + pJ
	pL = h3 - 1
	if pL != 0 {
		a2 = pK
		cm = cm + pJ
		h3 = pL
		goto aV
	}
	h5 = pK
	h6 = cl
	h7 = 0
	h8 = h4
	goto aW
bI:
	Ar = *(*int32)(unsafe.Add(a, uint32(a7)+1084))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = Ar
	ic = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	if pX <= 0 {
		goto gD
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+24)))
	pZ = 0
	cr = cp
	aP = a7
	cs = eo
	y = pZ
	r = cq
	aQ = pY & -112
	as = pX
	L = pZ
	u = ic
	aR = pY & 1
	ct = ep
	cu = eq
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = y << 2
	As = *(*int32)(unsafe.Add(a, uint32(u)))
	E = *(*int32)(unsafe.Add(a, uint32(id+As)))
	At = *(*int32)(unsafe.Add(a, uint32(E)))
	Au = *(*int32)(unsafe.Add(a, uint32(At)+96))
	m.StepsLeft = b - 1
	Av = m.T0[Au].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	if Av != 0 {
		goto aX
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(E)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+152))
	m.StepsLeft = b - 1
	Ay = m.T0[Ax].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	if Ay == 0 {
		goto aY
	}
	Az = *(*int32)(unsafe.Add(a, uint32(E)))
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+148))
	m.StepsLeft = b - 1
	p0 = m.T0[AA].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	AB = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	if AB == 0 {
		goto aY
	}
	AC = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+4))
	if AD == 0 {
		goto aX
	}
aY:
	p1 = *(*int32)(unsafe.Add(a, uint32(u)))
	AE = *(*int32)(unsafe.Add(a, uint32(p1+id)))
	*(*int32)(unsafe.Add(a, uint32(p1+L<<2))) = AE
	p2 = 1
	c3 = cr
	c4 = aP
	c5 = cs
	c6 = y + p2
	c7 = r
	fF = aQ
	c8 = as
	c9 = L + p2
	da = u
	fG = aR
	db = ct
	dc = cu
an:
	if c6 < c8 {
		cr = c3
		aP = c4
		cs = c5
		y = c6
		r = c7
		aQ = fF
		as = c8
		L = c9
		u = da
		aR = fG
		ct = db
		cu = dc
		goto gE
	}
	tH = c3
	tI = c4
	tJ = c5
	tK = c7
	tL = c9
	tM = da
	tN = db
	tO = dc
gF:
	*(*int32)(unsafe.Add(a, uint32(tM)+8)) = tL
	dd = tH
	de = tI
	ku = tJ
	kv = tK
	kw = tN
	kx = tO
	goto bJ
gD:
	tH = cp
	tI = a7
	tJ = eo
	tK = cq
	tL = 0
	tM = ic
	tN = ep
	tO = eq
	goto gF
aX:
	AF = *(*int32)(unsafe.Add(a, uint32(E)))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+96))
	m.StepsLeft = b - 1
	AH = m.T0[AG].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	p3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if AH != 0 {
		goto gG
	}
	AK = *(*int32)(unsafe.Add(a, uint32(p3)+148))
	m.StepsLeft = b - 1
	AL = m.T0[AK].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+8))
	ie = AN
gH:
	ig = y + 1
	if as <= ig {
		goto gI
	}
	AO = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(AO))))
	AP = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	ih = ig
	ii = y
	ij = AP
	N = ih
	a8 = ii
	at = ij
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(u)))
	F = *(*int32)(unsafe.Add(a, uint32(AQ+N<<2)))
	AR = *(*int32)(unsafe.Add(a, uint32(F)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)+96))
	m.StepsLeft = b - 1
	AT = m.T0[AS].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	if AT == 0 {
		goto gK
	}
gL:
	A2 = *(*int32)(unsafe.Add(a, uint32(F)))
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+96))
	m.StepsLeft = b - 1
	A4 = m.T0[A3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	p5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if A4 != 0 {
		goto gM
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(p5)+148))
	m.StepsLeft = b - 1
	A8 = m.T0[A7].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+8))
	ik = Ba
gN:
	Bb = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(Bb))))
	if base.B2i32(aR == 0)|base.B2i32(l == d) == 0 {
		goto gO
	}
	if d != l {
		aS = a8
		au = N
		av = at
		goto n
	}
gP:
	qW = *(*int32)(unsafe.Add(a, uint32(ik)+8))
	if qW < at {
		goto gQ
	}
	ix = at
gR:
	qX = N + 1
	if qX != as {
		ih = qX
		ii = N
		ij = ix
		N = ih
		a8 = ii
		at = ij
		goto gJ
	}
	aS = N
	au = as
	av = ix
n:
	if y+2 <= aS {
		goto gS
	}
	iy = au
	eI = aS
gT:
	if eI < y {
		goto gU
	}
	qY = eI - y
	cH = (qY + 1) & 3
	if cH != 0 {
		goto gV
	}
	iB = L
gW:
	if 3 <= uint32(qY) {
		goto gX
	}
	re = iB
gY:
	c3 = cr
	c4 = aP
	c5 = cs
	c6 = iy
	c7 = r
	fF = aQ
	c8 = as
	c9 = re
	da = u
	fG = aR
	db = ct
	dc = cu
	goto an
gG:
	AI = *(*int32)(unsafe.Add(a, uint32(p3)+92))
	m.StepsLeft = b - 1
	AJ = m.T0[AI].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ie = AJ
	goto gH
gS:
	bb = au - y
	iD = y << 2
	B1 = *(*int32)(unsafe.Add(a, uint32(u)))
	cI = *(*int32)(unsafe.Add(a, uint32(iD+B1)))
	B2 = *(*int32)(unsafe.Add(a, uint32(cI)))
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+96))
	m.StepsLeft = b - 1
	B4 = m.T0[B3].(func(*base.Module, int32) int32)(m, cI)
	a = m.M
	b = m.StepsLeft
	rf = *(*int32)(unsafe.Add(a, uint32(cI)))
	if B4 != 0 {
		goto gZ
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(rf)+148))
	m.StepsLeft = b - 1
	B8 = m.T0[B7].(func(*base.Module, int32) int32)(m, cI)
	a = m.M
	b = m.StepsLeft
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+4))
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+8))
	cJ = Ca
g0:
	Cb = *(*int32)(unsafe.Add(a, uint32(u)))
	rg = *(*int32)(unsafe.Add(a, uint32(Cb+iD)))
	Cc = *(*int32)(unsafe.Add(a, uint32(rg)))
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+92))
	m.StepsLeft = b - 1
	Ce = m.T0[Cd].(func(*base.Module, int32) int32)(m, rg)
	a = m.M
	b = m.StepsLeft
	rh = 2
	if base.B2i32(bb < rh)|base.B2i32(av < rh) != 0 {
		aw = av
		goto aZ
	}
	aT = av
	iE = 1
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(u)))
	cK = *(*int32)(unsafe.Add(a, uint32(Cf+iE<<2+iD)))
	Cg = *(*int32)(unsafe.Add(a, uint32(cK)))
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+96))
	m.StepsLeft = b - 1
	Ci = m.T0[Ch].(func(*base.Module, int32) int32)(m, cK)
	a = m.M
	b = m.StepsLeft
	ri = *(*int32)(unsafe.Add(a, uint32(cK)))
	if Ci != 0 {
		goto g2
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(ri)+148))
	m.StepsLeft = b - 1
	Cm = m.T0[Cl].(func(*base.Module, int32) int32)(m, cK)
	a = m.M
	b = m.StepsLeft
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+4))
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+8))
	eL = Co
g3:
	if aR == 0 {
		goto g4
	}
	if aQ == 0 {
		goto g5
	}
	r4 = 4
	C1 = *(*int32)(unsafe.Add(a, uint32(cJ+r4)))
	r5 = 2
	C2 = *(*int32)(unsafe.Add(a, uint32(eL+r4)))
	iS = C1 + r5
	iT = 1
	iU = C2 + r5
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(iU))))
	if s == t {
		goto a0
	}
	if uint32(s) <= 55295 {
		goto g7
	}
	if uint32(s) <= 65535 {
		goto g8
	}
	if 1114111 < uint32(s) {
		cT = 3596
		goto R
	}
	if 919551 < uint32(s) {
		cT = 13540
		goto R
	}
	C5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>10)&4194302)+uint32(_consts[16]))))
	C6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&126+C5<<1)+uint32(_consts[17]))))
	cT = s&31 + C6<<2
R:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[17]))))
	if cU&8 == 0 {
		goto g9
	}
	r7 = int32(uint32(cU)>>3) & 8190
	r8 = int32(*(*int16)(unsafe.Add(a, uint32(r7)+uint32(_consts[18]))))
	if 0 <= r8 {
		goto ha
	}
	if s == 73 {
		goto hb
	}
	if s == 304 {
		cV = s
		goto o
	}
ha:
	ag = r8 & 65535
	if ag&512 != 0 {
		cV = s
		goto o
	}
	e3 = r7 + 25593970
	if ag&16 != 0 {
		goto hc
	}
	r9 = 0
hd:
	if r9 == 0 {
		goto he
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(ag&15)+uint32(_consts[19]))))
	sb = 0
	if ag&256 == sb {
		goto hf
	}
	sc = e3 + sa<<2
	C8 = int32(*(*uint16)(unsafe.Add(a, uint32(sc))))
	C9 = int32(*(*uint16)(unsafe.Add(a, uint32(sc)+2)))
	iV = C8<<16 | C9
hg:
	if ag&1024 != 0 {
		goto hh
	}
	sd = iV
hi:
	cW = s + sd
S:
	if uint32(t) <= 55295 {
		goto hj
	}
	if uint32(t) <= 65535 {
		goto hk
	}
	if 1114111 < uint32(t) {
		cX = 3596
		goto T
	}
	if 919551 < uint32(t) {
		cX = 13540
		goto T
	}
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>10)&4194302)+uint32(_consts[16]))))
	Dg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>4)&126+Df<<1)+uint32(_consts[17]))))
	cX = t&31 + Dg<<2
T:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX<<1)+uint32(_consts[17]))))
	if cY&8 == 0 {
		goto hl
	}
	si = int32(uint32(cY)>>3) & 8190
	sj = int32(*(*int16)(unsafe.Add(a, uint32(si)+uint32(_consts[18]))))
	if 0 <= sj {
		goto hm
	}
	if t == 73 {
		goto hn
	}
	if t == 304 {
		cZ = t
		goto p
	}
hm:
	ah = sj & 65535
	if ah&512 != 0 {
		cZ = t
		goto p
	}
	e4 = si + 25593970
	if ah&16 != 0 {
		goto ho
	}
	sk = 0
hp:
	if sk == 0 {
		goto hq
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ah&15)+uint32(_consts[19]))))
	sm = 0
	if ah&256 == sm {
		goto hr
	}
	sn = e4 + sl<<2
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(sn))))
	Dj = int32(*(*uint16)(unsafe.Add(a, uint32(sn)+2)))
	iW = Di<<16 | Dj
hs:
	if ah&1024 != 0 {
		goto ht
	}
	so = iW
hu:
	c0 = t + so
U:
	if cW == c0 {
		goto a0
	}
	ai = iT
q:
	su = iE + 1
	if bb <= su {
		aw = ai
		goto aZ
	}
	if 1 < ai {
		aT = ai
		iE = su
		goto g1
	}
	aw = ai
aZ:
	Dn = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Do = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(Do)))
	Dp = *(*int32)(unsafe.Add(a, uint32(e5)+32))
	if uint32(Dp) <= 11 {
		goto hv
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e6 == 0 {
		goto a1
	}
	iX = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	iY = (0-iX)&7 + iX
	iZ = iY + 12
	Dr = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if base.B2i32(uint32(Dr) < uint32(iZ))|base.B2i32(uint32(iZ) < uint32(iX)) != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = iZ
	if iY != 0 {
		ax = iY
		goto hw
	}
a1:
	m.StepsLeft = b - 1
	Ds = Fn2611(m, e5, 12)
	a = m.M
	b = m.StepsLeft
	i0 = Ds
hx:
	if i0 == 0 {
		goto a
	}
	ax = i0
hw:
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = Dn
	*(*int32)(unsafe.Add(a, uint32(ax))) = 25409348
	Dt = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if Dt != 0 {
		goto hy
	}
hz:
	DF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	e7 = *(*int32)(unsafe.Add(a, uint32(DF)))
	DG = *(*int32)(unsafe.Add(a, uint32(e7)+32))
	if uint32(DG) <= 11 {
		goto hA
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto a2
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	i4 = (0-i3)&7 + i3
	i5 = i4 + 12
	DI = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	if base.B2i32(uint32(DI) < uint32(i5))|base.B2i32(uint32(i5) < uint32(i3)) != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = i5
	if i4 != 0 {
		n = i4
		goto hB
	}
a2:
	m.StepsLeft = b - 1
	DJ = Fn2611(m, e7, 12)
	a = m.M
	b = m.StepsLeft
	i6 = DJ
hC:
	if i6 == 0 {
		goto hD
	}
	n = i6
hB:
	DK = *(*int32)(unsafe.Add(a, uint32(r+12)))
	i7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i8
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(n))) = i8
	if i8 < i7 {
		goto hE
	}
	sy = 0
hF:
	*(*int32)(unsafe.Add(a, uint32(n))) = sy
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if i9 < sz {
		goto hG
	}
	DN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	sA = 1
	sB = sz<<(uint(sA)%32) | sA
	m.StepsLeft = b - 1
	ja = Fn11164(m, DN, sB, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	jb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < jb {
		goto hH
	}
	jc = jb
hI:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = sB
	*(*int32)(unsafe.Add(a, uint32(n))) = ja
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jc + 1
	*(*int32)(unsafe.Add(a, uint32(ja+jc<<2))) = ax
hJ:
	sD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(sD)))
	DQ = *(*int32)(unsafe.Add(a, uint32(e9)+32))
	if uint32(DQ) <= 11 {
		goto hK
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if fa == 0 {
		goto a3
	}
	jd = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	je = (0-jd)&7 + jd
	jf = je + 12
	DS = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	if base.B2i32(uint32(DS) < uint32(jf))|base.B2i32(uint32(jf) < uint32(jd)) != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = jf
	if je != 0 {
		c = je
		sE = sD
		goto hL
	}
a3:
	m.StepsLeft = b - 1
	DT = Fn2611(m, e9, 12)
	a = m.M
	b = m.StepsLeft
	jg = DT
hM:
	if jg == 0 {
		goto a
	}
	DU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = jg
	sE = DU
hL:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jh
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(c))) = jh
	if jh < bb {
		goto hN
	}
hO:
	Ff = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fg = *(*int32)(unsafe.Add(a, uint32(fy)+32))
	if uint32(Fg) <= 15 {
		goto hP
	}
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if fz == 0 {
		goto a4
	}
	ke = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	kf = (0-ke)&7 + ke
	kg = kf + 16
	Fi = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	if base.B2i32(uint32(Fi) < uint32(kg))|base.B2i32(uint32(kg) < uint32(ke)) != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = kg
	if kf != 0 {
		G = kf
		goto hQ
	}
a4:
	m.StepsLeft = b - 1
	Fj = Fn2611(m, fy, 16)
	a = m.M
	b = m.StepsLeft
	kh = Fj
hR:
	if kh == 0 {
		goto a
	}
	G = kh
hQ:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G))) = 25408364
	Fk = *(*int32)(unsafe.Add(a, uint32(c)))
	fA = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fl = *(*int32)(unsafe.Add(a, uint32(fA)))
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+28))
	m.StepsLeft = b - 1
	Fn = m.T0[Fm].(func(*base.Module, int32) int32)(m, fA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Fn
	Fo = *(*int32)(unsafe.Add(a, uint32(fA)))
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+32))
	m.StepsLeft = b - 1
	Fq = m.T0[Fp].(func(*base.Module, int32) int32)(m, fA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Fq
	Fr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 <= Fr {
		goto hS
	}
hT:
	kj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	tu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if kj < tu {
		goto hU
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	tv = 1
	tw = tu<<(uint(tv)%32) | tv
	m.StepsLeft = b - 1
	kk = Fn11164(m, Fz, tw, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	kl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < kl {
		goto hV
	}
	km = kl
hW:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = tw
	*(*int32)(unsafe.Add(a, uint32(n))) = kk
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = km + 1
	*(*int32)(unsafe.Add(a, uint32(kk+km<<2))) = G
hX:
	FC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(FC)))
	FD = *(*int32)(unsafe.Add(a, uint32(fC)+32))
	if uint32(FD) <= 15 {
		goto hY
	}
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if fD == 0 {
		goto a5
	}
	kn = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	ko = (0-kn)&7 + kn
	kp = ko + 16
	FF = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	if base.B2i32(uint32(FF) < uint32(kp))|base.B2i32(uint32(kp) < uint32(kn)) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = kp
	if ko != 0 {
		aj = ko
		goto hZ
	}
a5:
	m.StepsLeft = b - 1
	FG = Fn2611(m, fC, 16)
	a = m.M
	b = m.StepsLeft
	kq = FG
h0:
	if kq == 0 {
		goto a
	}
	aj = kq
hZ:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(aj))) = 25408528
	FH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < FH {
		goto h1
	}
h2:
	FO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(FO+L<<2))) = aj
	c3 = cr
	c4 = aP
	c5 = cs
	c6 = au
	c7 = r
	fF = aQ
	c8 = as
	c9 = L + 1
	da = u
	fG = aR
	db = ct
	dc = cu
	goto an
gI:
	iy = ig
	eI = y
	goto gT
gK:
	AU = *(*int32)(unsafe.Add(a, uint32(F)))
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+152))
	m.StepsLeft = b - 1
	AW = m.T0[AV].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	if AW == 0 {
		aS = a8
		au = N
		av = at
		goto n
	}
	AX = *(*int32)(unsafe.Add(a, uint32(F)))
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+148))
	m.StepsLeft = b - 1
	p4 = m.T0[AY].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	AZ = *(*int32)(unsafe.Add(a, uint32(p4)+12))
	if AZ == 0 {
		aS = a8
		au = N
		av = at
		goto n
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+4))
	if A1 != 0 {
		aS = a8
		au = N
		av = at
		goto n
	}
	goto gL
a6:
	if qV != qU {
		aS = a8
		au = N
		av = at
		goto n
	}
	goto gP
a7:
	if uint32(l) <= 55295 {
		goto h3
	}
	if uint32(l) <= 65535 {
		goto h4
	}
	if 1114111 < uint32(l) {
		cD = 3596
		goto V
	}
	if 919551 < uint32(l) {
		cD = 13540
		goto V
	}
	BK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>10)&4194302)+uint32(_consts[16]))))
	BL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&126+BK<<1)+uint32(_consts[17]))))
	cD = l&31 + BL<<2
V:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[17]))))
	if cE&8 == 0 {
		goto h5
	}
	qK = int32(uint32(cE)>>3) & 8190
	qL = int32(*(*int16)(unsafe.Add(a, uint32(qK)+uint32(_consts[18]))))
	if 0 <= qL {
		goto h6
	}
	if l == 73 {
		goto h7
	}
	if l == 304 {
		cF = l
		goto r
	}
h6:
	ad = qL & 65535
	if ad&512 != 0 {
		cF = l
		goto r
	}
	eH = qK + 25593970
	if ad&16 != 0 {
		goto h8
	}
	qM = 0
h9:
	if qM == 0 {
		goto ia
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(ad&15)+uint32(_consts[19]))))
	qO = 0
	if ad&256 == qO {
		goto ib
	}
	qP = eH + qN<<2
	BN = int32(*(*uint16)(unsafe.Add(a, uint32(qP))))
	BO = int32(*(*uint16)(unsafe.Add(a, uint32(qP)+2)))
	iw = BN<<16 | BO
ic:
	if ad&1024 != 0 {
		goto id
	}
	qQ = iw
ie:
	cG = l + qQ
W:
	qU = qI
	qV = cG
	goto a6
ig:
	if uint32(d) <= 55295 {
		goto ih
	}
	if uint32(d) <= 65535 {
		goto ii
	}
	if 1114111 < uint32(d) {
		cz = 3596
		goto X
	}
	if 919551 < uint32(d) {
		cz = 13540
		goto X
	}
	BA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[16]))))
	BB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+BA<<1)+uint32(_consts[17]))))
	cz = d&31 + BB<<2
X:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[17]))))
	if cA&8 == 0 {
		goto ij
	}
	qy = int32(uint32(cA)>>3) & 8190
	qz = int32(*(*int16)(unsafe.Add(a, uint32(qy)+uint32(_consts[18]))))
	if 0 <= qz {
		goto ik
	}
	if d == 73 {
		goto il
	}
	if d == 304 {
		cB = d
		goto s
	}
ik:
	ac = qz & 65535
	if ac&512 != 0 {
		cB = d
		goto s
	}
	eG = qy + 25593970
	if ac&16 != 0 {
		goto im
	}
	qA = 0
in:
	if qA == 0 {
		goto io
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(ac&15)+uint32(_consts[19]))))
	qC = 0
	if ac&256 == qC {
		goto ip
	}
	qD = eG + qB<<2
	BD = int32(*(*uint16)(unsafe.Add(a, uint32(qD))))
	BE = int32(*(*uint16)(unsafe.Add(a, uint32(qD)+2)))
	iv = BD<<16 | BE
iq:
	if ac&1024 != 0 {
		goto ir
	}
	qE = iv
is:
	cC = d + qE
Y:
	qI = cC
	goto a7
gM:
	A5 = *(*int32)(unsafe.Add(a, uint32(p5)+92))
	m.StepsLeft = b - 1
	A6 = m.T0[A5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	ik = A6
	goto gN
gO:
	if aQ != 0 {
		goto ig
	}
	m.StepsLeft = b - 1
	p6 = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+24))
	if p7 == 0 {
		goto it
	}
	im = p7
iu:
	Bc = *(*int32)(unsafe.Add(a, uint32(im)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+8))
	m.StepsLeft = b - 1
	Be = m.T0[Bd].(func(*base.Module, int32, int32) int32)(m, im, d)
	a = m.M
	b = m.StepsLeft
	qd = Be
iv:
	if qd == 0 {
		goto iw
	}
	iq = d
ix:
	m.StepsLeft = b - 1
	qp = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+24))
	if qq == 0 {
		goto iy
	}
	is = qq
iz:
	Bs = *(*int32)(unsafe.Add(a, uint32(is)))
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+8))
	m.StepsLeft = b - 1
	Bu = m.T0[Bt].(func(*base.Module, int32, int32) int32)(m, is, l)
	a = m.M
	b = m.StepsLeft
	qw = Bu
iA:
	if qw != 0 {
		qU = iq
		qV = l
		goto a6
	}
	qI = iq
	goto a7
iB:
	in = *(*int32)(unsafe.Add(a, uint32(er)+8))
	Bf = *(*int32)(unsafe.Add(a, uint32(in)))
	if d < Bf {
		ex = 0
		goto ao
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+16))
	et = es - 1
	p9 = 2
	if base.B2i32(es == p9)|base.B2i32(es < p9) != 0 {
		ex = et
		goto ao
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(in+es<<2-8)))
	if Bg <= d {
		ex = et
		goto ao
	}
	eu = int32(uint32(et) >> 1)
	qa = et
	qb = 0
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(in+eu<<2)))
	Bh = base.B2i32(d < io)
	if d < io {
		goto iD
	}
	ev = eu
iE:
	if d < io {
		goto iF
	}
	ew = qa
iG:
	qc = int32(uint32(ev+ew) >> 1)
	if ev != qc {
		eu = qc
		qa = ew
		qb = ev
		goto iC
	}
	ex = ew
ao:
	qd = ex & 1
	goto iv
it:
	er = p6
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(er)+48))
	if il == 0 {
		goto iB
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(il)+28))
	if p8 == 0 {
		er = il + 4
		goto iH
	}
	im = p8
	goto iu
iD:
	ev = qb
	goto iE
iF:
	ew = eu
	goto iG
iw:
	if uint32(d) <= 55295 {
		goto iI
	}
	if uint32(d) <= 65535 {
		goto iJ
	}
	if 1114111 < uint32(d) {
		cv = 3596
		goto Z
	}
	if 919551 < uint32(d) {
		cv = 13540
		goto Z
	}
	Bk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[16]))))
	Bl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+Bk<<1)+uint32(_consts[17]))))
	cv = d&31 + Bl<<2
Z:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[17]))))
	if cw&8 == 0 {
		goto iK
	}
	qf = int32(uint32(cw)>>3) & 8190
	qg = int32(*(*int16)(unsafe.Add(a, uint32(qf)+uint32(_consts[18]))))
	if 0 <= qg {
		goto iL
	}
	if d == 73 {
		goto iM
	}
	if d == 304 {
		cx = d
		goto t
	}
iL:
	ab = qg & 65535
	if ab&512 != 0 {
		cx = d
		goto t
	}
	ey = qf + 25593970
	if ab&16 != 0 {
		goto iN
	}
	qh = 0
iO:
	if qh == 0 {
		goto iP
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(ab&15)+uint32(_consts[19]))))
	qj = 0
	if ab&256 == qj {
		goto iQ
	}
	qk = ey + qi<<2
	Bn = int32(*(*uint16)(unsafe.Add(a, uint32(qk))))
	Bo = int32(*(*uint16)(unsafe.Add(a, uint32(qk)+2)))
	ip = Bn<<16 | Bo
iR:
	if ab&1024 != 0 {
		goto iS
	}
	ql = ip
iT:
	cy = d + ql
aa:
	iq = cy
	goto ix
t:
	cy = cx
	goto aa
iI:
	Bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[17]))))
	cv = d&31 + Bi<<2
	goto Z
iJ:
	if uint32(d) < 56320 {
		goto iU
	}
	qe = 0
iV:
	Bj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+qe)+uint32(_consts[17]))))
	cv = d&31 + Bj<<2
	goto Z
iU:
	qe = 640
	goto iV
iK:
	if cw&2 == 0 {
		cx = d
		goto t
	}
	cy = d + base.I32_extend16_s(cw)>>7
	goto aa
iM:
	cy = 105
	goto aa
a8:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(qm)%32))^int64(int32(-1)))&ab)+uint32(_consts[19]))))
	if ab&256 == 0 {
		goto iW
	}
	qo = ey + qn<<2
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(qo))))
	Br = int32(*(*uint16)(unsafe.Add(a, uint32(qo)+2)))
	cx = Bq<<16 | Br
	goto t
iX:
	if ab&1 == 0 {
		cx = d
		goto t
	}
	qm = 0
	goto a8
iN:
	qh = cw & 2
	goto iO
iP:
	if ab&2 == 0 {
		goto iX
	}
	qm = 1
	goto a8
iQ:
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(ey+qi<<1))))
	ip = Bm
	goto iR
iS:
	ql = qj - ip
	goto iT
iW:
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(ey+qn<<1))))
	cy = Bp
	goto aa
iY:
	it = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	Bv = *(*int32)(unsafe.Add(a, uint32(it)))
	if l < Bv {
		eF = 0
		goto ap
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+16))
	eB = eA - 1
	qs = 2
	if base.B2i32(eA == qs)|base.B2i32(eA < qs) != 0 {
		eF = eB
		goto ap
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(it+eA<<2-8)))
	if Bw <= l {
		eF = eB
		goto ap
	}
	eC = int32(uint32(eB) >> 1)
	qt = eB
	qu = 0
iZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(it+eC<<2)))
	Bx = base.B2i32(l < iu)
	if l < iu {
		goto i0
	}
	eD = eC
i1:
	if l < iu {
		goto i2
	}
	eE = qt
i3:
	qv = int32(uint32(eD+eE) >> 1)
	if eD != qv {
		eC = qv
		qt = eE
		qu = eD
		goto iZ
	}
	eF = eE
ap:
	qw = eF & 1
	goto iA
iy:
	ez = qp
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ez)+48))
	if ir == 0 {
		goto iY
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ir)+28))
	if qr == 0 {
		ez = ir + 4
		goto i4
	}
	is = qr
	goto iz
i0:
	eD = qu
	goto i1
i2:
	eE = eC
	goto i3
s:
	cC = cB
	goto Y
ih:
	By = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[17]))))
	cz = d&31 + By<<2
	goto X
ii:
	if uint32(d) < 56320 {
		goto i5
	}
	qx = 0
i6:
	Bz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+qx)+uint32(_consts[17]))))
	cz = d&31 + Bz<<2
	goto X
i5:
	qx = 640
	goto i6
ij:
	if cA&2 == 0 {
		cB = d
		goto s
	}
	cC = d + base.I32_extend16_s(cA)>>7
	goto Y
il:
	cC = 105
	goto Y
a9:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(qF)%32))^int64(int32(-1)))&ac)+uint32(_consts[19]))))
	if ac&256 == 0 {
		goto i7
	}
	qH = eG + qG<<2
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(qH))))
	BH = int32(*(*uint16)(unsafe.Add(a, uint32(qH)+2)))
	cB = BG<<16 | BH
	goto s
i8:
	if ac&1 == 0 {
		cB = d
		goto s
	}
	qF = 0
	goto a9
im:
	qA = cA & 2
	goto in
io:
	if ac&2 == 0 {
		goto i8
	}
	qF = 1
	goto a9
ip:
	BC = int32(*(*uint16)(unsafe.Add(a, uint32(eG+qB<<1))))
	iv = BC
	goto iq
ir:
	qE = qC - iv
	goto is
i7:
	BF = int32(*(*uint16)(unsafe.Add(a, uint32(eG+qG<<1))))
	cC = BF
	goto Y
r:
	cG = cF
	goto W
h3:
	BI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&268435454)+uint32(_consts[17]))))
	cD = l&31 + BI<<2
	goto V
h4:
	if uint32(l) < 56320 {
		goto i9
	}
	qJ = 0
ja:
	BJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&268435454+qJ)+uint32(_consts[17]))))
	cD = l&31 + BJ<<2
	goto V
i9:
	qJ = 640
	goto ja
h5:
	if cE&2 == 0 {
		cF = l
		goto r
	}
	cG = l + base.I32_extend16_s(cE)>>7
	goto W
h7:
	cG = 105
	goto W
ba:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(qR)%32))^int64(int32(-1)))&ad)+uint32(_consts[19]))))
	if ad&256 == 0 {
		goto jb
	}
	qT = eH + qS<<2
	BQ = int32(*(*uint16)(unsafe.Add(a, uint32(qT))))
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(qT)+2)))
	cF = BQ<<16 | BR
	goto r
jc:
	if ad&1 == 0 {
		cF = l
		goto r
	}
	qR = 0
	goto ba
h8:
	qM = cE & 2
	goto h9
ia:
	if ad&2 == 0 {
		goto jc
	}
	qR = 1
	goto ba
ib:
	BM = int32(*(*uint16)(unsafe.Add(a, uint32(eH+qN<<1))))
	iw = BM
	goto ic
id:
	qQ = qO - iw
	goto ie
jb:
	BP = int32(*(*uint16)(unsafe.Add(a, uint32(eH+qS<<1))))
	cG = BP
	goto W
gQ:
	ix = qW
	goto gR
gU:
	c3 = cr
	c4 = aP
	c5 = cs
	c6 = iy
	c7 = r
	fF = aQ
	c8 = as
	c9 = L
	da = u
	fG = aR
	db = ct
	dc = cu
	goto an
gV:
	iz = L << 2
	qZ = cH
	iA = id
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(u)))
	BS = *(*int32)(unsafe.Add(a, uint32(iA+q0)))
	*(*int32)(unsafe.Add(a, uint32(q0+iz))) = BS
	q1 = 4
	q2 = qZ - 1
	if q2 != 0 {
		iz = iz + q1
		qZ = q2
		iA = iA + q1
		goto jd
	}
	iB = cH + L
	goto gW
gX:
	iC = 2
	eJ = cH << (uint(iC) % 32)
	a9 = L << (uint(iC) % 32)
	ba = y << (uint(iC) % 32)
	q3 = iB
	q4 = y + cH + (eI ^ -1)
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BT = *(*int32)(unsafe.Add(a, uint32(u)))
	q5 = BT + eJ
	BU = *(*int32)(unsafe.Add(a, uint32(ba+q5)))
	*(*int32)(unsafe.Add(a, uint32(q5+a9))) = BU
	BV = *(*int32)(unsafe.Add(a, uint32(u)))
	q6 = BV + eJ
	eK = 4
	BW = *(*int32)(unsafe.Add(a, uint32(ba+q6+eK)))
	*(*int32)(unsafe.Add(a, uint32(q6+a9+eK))) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(u)))
	q7 = BX + eJ
	q8 = 8
	BY = *(*int32)(unsafe.Add(a, uint32(ba+q7+q8)))
	*(*int32)(unsafe.Add(a, uint32(q7+a9+q8))) = BY
	BZ = *(*int32)(unsafe.Add(a, uint32(u)))
	q9 = BZ + eJ
	ra = 12
	B0 = *(*int32)(unsafe.Add(a, uint32(ba+q9+ra)))
	*(*int32)(unsafe.Add(a, uint32(q9+a9+ra))) = B0
	rb = 16
	rc = q3 + eK
	rd = q4 + eK
	if rd != 0 {
		a9 = a9 + rb
		ba = ba + rb
		q3 = rc
		q4 = rd
		goto je
	}
	re = rc
	goto gY
gZ:
	B5 = *(*int32)(unsafe.Add(a, uint32(rf)+92))
	m.StepsLeft = b - 1
	B6 = m.T0[B5].(func(*base.Module, int32) int32)(m, cI)
	a = m.M
	b = m.StepsLeft
	cJ = B6
	goto g0
g2:
	Cj = *(*int32)(unsafe.Add(a, uint32(ri)+92))
	m.StepsLeft = b - 1
	Ck = m.T0[Cj].(func(*base.Module, int32) int32)(m, cK)
	a = m.M
	b = m.StepsLeft
	eL = Ck
	goto g3
g4:
	rj = 4
	Cp = *(*int32)(unsafe.Add(a, uint32(cJ+rj)))
	rk = 2
	Cq = *(*int32)(unsafe.Add(a, uint32(eL+rj)))
	iF = Cp + rk
	iG = 1
	iH = Cq + rk
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cr = int32(*(*uint16)(unsafe.Add(a, uint32(iF))))
	Cs = int32(*(*uint16)(unsafe.Add(a, uint32(iH))))
	if Cr != Cs {
		goto jg
	}
	rl = 2
	rm = iG + 1
	if aT != rm {
		iF = iF + rl
		iG = rm
		iH = iH + rl
		goto jf
	}
	ai = aT
	goto q
jg:
	ai = iG
	goto q
g5:
	eM = 1
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = eM << 1
	ro = 4
	Ct = *(*int32)(unsafe.Add(a, uint32(cJ+ro)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(rn+Ct))))
	Cu = *(*int32)(unsafe.Add(a, uint32(eL+ro)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(Cu+rn))))
	if o == p {
		goto bb
	}
	m.StepsLeft = b - 1
	rp = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+24))
	if rq == 0 {
		goto ji
	}
	iJ = rq
jj:
	Cv = *(*int32)(unsafe.Add(a, uint32(iJ)))
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+8))
	m.StepsLeft = b - 1
	Cx = m.T0[Cw].(func(*base.Module, int32, int32) int32)(m, iJ, o)
	a = m.M
	b = m.StepsLeft
	rw = Cx
jk:
	if rw == 0 {
		goto jl
	}
	rI = o
jm:
	m.StepsLeft = b - 1
	rJ = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+24))
	if rK == 0 {
		goto jn
	}
	iO = rK
jo:
	CL = *(*int32)(unsafe.Add(a, uint32(iO)))
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+8))
	m.StepsLeft = b - 1
	CN = m.T0[CM].(func(*base.Module, int32, int32) int32)(m, iO, p)
	a = m.M
	b = m.StepsLeft
	rQ = CN
jp:
	if rQ != 0 {
		goto jq
	}
	if uint32(p) <= 55295 {
		goto jr
	}
	if uint32(p) <= 65535 {
		goto js
	}
	if 1114111 < uint32(p) {
		cP = 3596
		goto ab
	}
	if 919551 < uint32(p) {
		cP = 13540
		goto ab
	}
	CT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[16]))))
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&126+CT<<1)+uint32(_consts[17]))))
	cP = p&31 + CU<<2
ab:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[17]))))
	if cQ&8 == 0 {
		goto jt
	}
	rS = int32(uint32(cQ)>>3) & 8190
	rT = int32(*(*int16)(unsafe.Add(a, uint32(rS)+uint32(_consts[18]))))
	if 0 <= rT {
		goto ju
	}
	if p == 73 {
		goto jv
	}
	if p == 304 {
		cR = p
		goto u
	}
ju:
	af = rT & 65535
	if af&512 != 0 {
		cR = p
		goto u
	}
	e2 = rS + 25593970
	if af&16 != 0 {
		goto jw
	}
	rU = 0
jx:
	if rU == 0 {
		goto jy
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(af&15)+uint32(_consts[19]))))
	rW = 0
	if af&256 == rW {
		goto jz
	}
	rX = e2 + rV<<2
	CW = int32(*(*uint16)(unsafe.Add(a, uint32(rX))))
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(rX)+2)))
	iR = CW<<16 | CX
jA:
	if af&1024 != 0 {
		goto jB
	}
	rY = iR
jC:
	cS = p + rY
ac:
	r2 = cS
jD:
	if r2 == rI {
		goto bb
	}
	ai = eM
	goto q
jE:
	ai = aT
	goto q
bb:
	r3 = eM + 1
	if r3 != aT {
		eM = r3
		goto jh
	}
	goto jE
jF:
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	Cy = *(*int32)(unsafe.Add(a, uint32(iK)))
	if o < Cy {
		eT = 0
		goto aq
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+16))
	eP = eO - 1
	rs = 2
	if base.B2i32(eO == rs)|base.B2i32(eO < rs) != 0 {
		eT = eP
		goto aq
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(iK+eO<<2-8)))
	if Cz <= o {
		eT = eP
		goto aq
	}
	eQ = int32(uint32(eP) >> 1)
	rt = 0
	ru = eP
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(iK+eQ<<2)))
	CA = base.B2i32(o < iL)
	if o < iL {
		goto jH
	}
	eR = eQ
jI:
	if o < iL {
		goto jJ
	}
	eS = ru
jK:
	rv = int32(uint32(eR+eS) >> 1)
	if eR != rv {
		eQ = rv
		rt = eR
		ru = eS
		goto jG
	}
	eT = eS
aq:
	rw = eT & 1
	goto jk
ji:
	eN = rp
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = *(*int32)(unsafe.Add(a, uint32(eN)+48))
	if iI == 0 {
		goto jF
	}
	rr = *(*int32)(unsafe.Add(a, uint32(iI)+28))
	if rr == 0 {
		eN = iI + 4
		goto jL
	}
	iJ = rr
	goto jj
jH:
	eR = rt
	goto jI
jJ:
	eS = eQ
	goto jK
jl:
	if uint32(o) <= 55295 {
		goto jM
	}
	if uint32(o) <= 65535 {
		goto jN
	}
	if 1114111 < uint32(o) {
		cL = 3596
		goto ad
	}
	if 919551 < uint32(o) {
		cL = 13540
		goto ad
	}
	CD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[16]))))
	CE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+CD<<1)+uint32(_consts[17]))))
	cL = o&31 + CE<<2
ad:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[17]))))
	if cM&8 == 0 {
		goto jO
	}
	ry = int32(uint32(cM)>>3) & 8190
	rz = int32(*(*int16)(unsafe.Add(a, uint32(ry)+uint32(_consts[18]))))
	if 0 <= rz {
		goto jP
	}
	if o == 73 {
		goto jQ
	}
	if o == 304 {
		cN = o
		goto v
	}
jP:
	ae = rz & 65535
	if ae&512 != 0 {
		cN = o
		goto v
	}
	eU = ry + 25593970
	if ae&16 != 0 {
		goto jR
	}
	rA = 0
jS:
	if rA == 0 {
		goto jT
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ae&15)+uint32(_consts[19]))))
	rC = 0
	if ae&256 == rC {
		goto jU
	}
	rD = eU + rB<<2
	CG = int32(*(*uint16)(unsafe.Add(a, uint32(rD))))
	CH = int32(*(*uint16)(unsafe.Add(a, uint32(rD)+2)))
	iM = CG<<16 | CH
jV:
	if ae&1024 != 0 {
		goto jW
	}
	rE = iM
jX:
	cO = o + rE
ae:
	rI = cO
	goto jm
v:
	cO = cN
	goto ae
jM:
	CB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[17]))))
	cL = o&31 + CB<<2
	goto ad
jN:
	if uint32(o) < 56320 {
		goto jY
	}
	rx = 0
jZ:
	CC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+rx)+uint32(_consts[17]))))
	cL = o&31 + CC<<2
	goto ad
jY:
	rx = 640
	goto jZ
jO:
	if cM&2 == 0 {
		cN = o
		goto v
	}
	cO = o + base.I32_extend16_s(cM)>>7
	goto ae
jQ:
	cO = 105
	goto ae
bc:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(rF)%32))^int64(int32(-1)))&ae)+uint32(_consts[19]))))
	if ae&256 == 0 {
		goto j0
	}
	rH = eU + rG<<2
	CJ = int32(*(*uint16)(unsafe.Add(a, uint32(rH))))
	CK = int32(*(*uint16)(unsafe.Add(a, uint32(rH)+2)))
	cN = CJ<<16 | CK
	goto v
j1:
	if ae&1 == 0 {
		cN = o
		goto v
	}
	rF = 0
	goto bc
jR:
	rA = cM & 2
	goto jS
jT:
	if ae&2 == 0 {
		goto j1
	}
	rF = 1
	goto bc
jU:
	CF = int32(*(*uint16)(unsafe.Add(a, uint32(eU+rB<<1))))
	iM = CF
	goto jV
jW:
	rE = rC - iM
	goto jX
j0:
	CI = int32(*(*uint16)(unsafe.Add(a, uint32(eU+rG<<1))))
	cO = CI
	goto ae
j2:
	iP = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	CO = *(*int32)(unsafe.Add(a, uint32(iP)))
	if p < CO {
		e1 = 0
		goto ar
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+16))
	eX = eW - 1
	rM = 2
	if base.B2i32(eW == rM)|base.B2i32(eW < rM) != 0 {
		e1 = eX
		goto ar
	}
	CP = *(*int32)(unsafe.Add(a, uint32(iP+eW<<2-8)))
	if CP <= p {
		e1 = eX
		goto ar
	}
	eY = int32(uint32(eX) >> 1)
	rN = 0
	rO = eX
j3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+eY<<2)))
	CQ = base.B2i32(p < iQ)
	if p < iQ {
		goto j4
	}
	eZ = eY
j5:
	if p < iQ {
		goto j6
	}
	e0 = rO
j7:
	rP = int32(uint32(eZ+e0) >> 1)
	if eZ != rP {
		eY = rP
		rN = eZ
		rO = e0
		goto j3
	}
	e1 = e0
ar:
	rQ = e1 & 1
	goto jp
jn:
	eV = rJ
j8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = *(*int32)(unsafe.Add(a, uint32(eV)+48))
	if iN == 0 {
		goto j2
	}
	rL = *(*int32)(unsafe.Add(a, uint32(iN)+28))
	if rL == 0 {
		eV = iN + 4
		goto j8
	}
	iO = rL
	goto jo
j4:
	eZ = rN
	goto j5
j6:
	e0 = eY
	goto j7
jq:
	r2 = p
	goto jD
u:
	cS = cR
	goto ac
jr:
	CR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[17]))))
	cP = p&31 + CR<<2
	goto ab
js:
	if uint32(p) < 56320 {
		goto j9
	}
	rR = 0
ka:
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454+rR)+uint32(_consts[17]))))
	cP = p&31 + CS<<2
	goto ab
j9:
	rR = 640
	goto ka
jt:
	if cQ&2 == 0 {
		cR = p
		goto u
	}
	cS = p + base.I32_extend16_s(cQ)>>7
	goto ac
jv:
	cS = 105
	goto ac
bd:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(rZ)%32))^int64(int32(-1)))&af)+uint32(_consts[19]))))
	if af&256 == 0 {
		goto kb
	}
	r1 = e2 + r0<<2
	CZ = int32(*(*uint16)(unsafe.Add(a, uint32(r1))))
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(r1)+2)))
	cR = CZ<<16 | C0
	goto u
kc:
	if af&1 == 0 {
		cR = p
		goto u
	}
	rZ = 0
	goto bd
jw:
	rU = cQ & 2
	goto jx
jy:
	if af&2 == 0 {
		goto kc
	}
	rZ = 1
	goto bd
jz:
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(e2+rV<<1))))
	iR = CV
	goto jA
jB:
	rY = rW - iR
	goto jC
kb:
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(e2+r0<<1))))
	cS = CY
	goto ac
kd:
	ai = aT
	goto q
a0:
	ss = 2
	st = iT + 1
	if aT != st {
		iS = iS + ss
		iT = st
		iU = iU + ss
		goto g6
	}
	goto kd
o:
	cW = cV
	goto S
g7:
	C3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&268435454)+uint32(_consts[17]))))
	cT = s&31 + C3<<2
	goto R
g8:
	if uint32(s) < 56320 {
		goto ke
	}
	r6 = 0
kf:
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&268435454+r6)+uint32(_consts[17]))))
	cT = s&31 + C4<<2
	goto R
ke:
	r6 = 640
	goto kf
g9:
	if cU&2 == 0 {
		cV = s
		goto o
	}
	cW = s + base.I32_extend16_s(cU)>>7
	goto S
hb:
	cW = 105
	goto S
be:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(se)%32))^int64(int32(-1)))&ag)+uint32(_consts[19]))))
	if ag&256 == 0 {
		goto kg
	}
	sg = e3 + sf<<2
	Db = int32(*(*uint16)(unsafe.Add(a, uint32(sg))))
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(sg)+2)))
	cV = Db<<16 | Dc
	goto o
kh:
	if ag&1 == 0 {
		cV = s
		goto o
	}
	se = 0
	goto be
hc:
	r9 = cU & 2
	goto hd
he:
	if ag&2 == 0 {
		goto kh
	}
	se = 1
	goto be
hf:
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(e3+sa<<1))))
	iV = C7
	goto hg
hh:
	sd = sb - iV
	goto hi
kg:
	Da = int32(*(*uint16)(unsafe.Add(a, uint32(e3+sf<<1))))
	cW = Da
	goto S
p:
	c0 = cZ
	goto U
hj:
	Dd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>4)&268435454)+uint32(_consts[17]))))
	cX = t&31 + Dd<<2
	goto T
hk:
	if uint32(t) < 56320 {
		goto ki
	}
	sh = 0
kj:
	De = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>4)&268435454+sh)+uint32(_consts[17]))))
	cX = t&31 + De<<2
	goto T
ki:
	sh = 640
	goto kj
hl:
	if cY&2 == 0 {
		cZ = t
		goto p
	}
	c0 = t + base.I32_extend16_s(cY)>>7
	goto U
hn:
	c0 = 105
	goto U
bf:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(sp)%32))^int64(int32(-1)))&ah)+uint32(_consts[19]))))
	if ah&256 == 0 {
		goto kk
	}
	sr = e4 + sq<<2
	Dl = int32(*(*uint16)(unsafe.Add(a, uint32(sr))))
	Dm = int32(*(*uint16)(unsafe.Add(a, uint32(sr)+2)))
	cZ = Dl<<16 | Dm
	goto p
kl:
	if ah&1 == 0 {
		cZ = t
		goto p
	}
	sp = 0
	goto bf
ho:
	sk = cY & 2
	goto hp
hq:
	if ah&2 == 0 {
		goto kl
	}
	sp = 1
	goto bf
hr:
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(e4+sl<<1))))
	iW = Dh
	goto hs
ht:
	so = sm - iW
	goto hu
kk:
	Dk = int32(*(*uint16)(unsafe.Add(a, uint32(e4+sq<<1))))
	c0 = Dk
	goto U
hv:
	m.StepsLeft = b - 1
	Dq = Fn2612(m, e5, 12)
	a = m.M
	b = m.StepsLeft
	i0 = Dq
	goto hx
hy:
	Du = *(*int32)(unsafe.Add(a, uint32(aP)+1076))
	i1 = *(*int32)(unsafe.Add(a, uint32(Du)+16))
	sv = 0
	Dv = *(*int32)(unsafe.Add(a, uint32(i1)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(Dv)+20))
	Dw = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	if sv < Dw {
		goto km
	}
kn:
	m.StepsLeft = b - 1
	Dz = Fn3887(m, i2, 8628803, 23)
	a = m.M
	b = m.StepsLeft
	DA = *(*int32)(unsafe.Add(a, uint32(aP)+1076))
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+12))
	DC = *(*int32)(unsafe.Add(a, uint32(ax)))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+8))
	m.StepsLeft = b - 1
	DE = m.T0[DD].(func(*base.Module, int32, int32, int32) int32)(m, ax, DB, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, i2)
	a = m.M
	b = m.StepsLeft
	goto hz
km:
	sw = sv
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Dx = Fn3887(m, i2, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	sx = sw + 1
	Dy = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	if sx < Dy {
		sw = sx
		goto ko
	}
	goto kn
hD:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hA:
	m.StepsLeft = b - 1
	DH = Fn2612(m, e7, 12)
	a = m.M
	b = m.StepsLeft
	i6 = DH
	goto hC
hE:
	m.StepsLeft = b - 1
	DL = Fn3989(m, DK, i7)
	a = m.M
	b = m.StepsLeft
	sy = DL
	goto hF
hG:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i9 + 1
	DM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(DM+i9<<2))) = ax
	goto hJ
hH:
	sC = jb << 2
	if sC != 0 {
		goto kp
	}
kq:
	DP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	jc = DP
	goto hI
kp:
	DO = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, ja, DO, sC)
	goto kq
hK:
	m.StepsLeft = b - 1
	DR = Fn2612(m, e9, 12)
	a = m.M
	b = m.StepsLeft
	jg = DR
	goto hM
hN:
	m.StepsLeft = b - 1
	DV = Fn11164(m, sE, bb, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = DV
	sF = aw << 1
	ji = 0
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = (y + ji) << 2
	DW = *(*int32)(unsafe.Add(a, uint32(u)))
	sG = *(*int32)(unsafe.Add(a, uint32(jj+DW)))
	DX = *(*int32)(unsafe.Add(a, uint32(sG)))
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+96))
	m.StepsLeft = b - 1
	DZ = m.T0[DY].(func(*base.Module, int32) int32)(m, sG)
	a = m.M
	b = m.StepsLeft
	if DZ != 0 {
		goto ks
	}
	sT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(sT)))
	Ek = *(*int32)(unsafe.Add(a, uint32(fg)+32))
	if uint32(Ek) <= 19 {
		goto kt
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if fh == 0 {
		goto bg
	}
	jA = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	jB = (0-jA)&7 + jA
	jC = jB + 20
	Em = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	if base.B2i32(uint32(Em) < uint32(jC))|base.B2i32(uint32(jC) < uint32(jA)) != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = jC
	if jB != 0 {
		h = jB
		sU = sT
		goto ku
	}
bg:
	m.StepsLeft = b - 1
	En = Fn2611(m, fg, 20)
	a = m.M
	b = m.StepsLeft
	jD = En
kv:
	if jD == 0 {
		goto a
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = jD
	sU = Eo
ku:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(h))) = 25409512
	fi = *(*int32)(unsafe.Add(a, uint32(sU)))
	Ep = *(*int32)(unsafe.Add(a, uint32(fi)+32))
	if uint32(Ep) <= 23 {
		goto kw
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if fj == 0 {
		goto bh
	}
	jE = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	jF = (0-jE)&7 + jE
	jG = jF + 24
	Er = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if base.B2i32(uint32(Er) < uint32(jG))|base.B2i32(uint32(jG) < uint32(jE)) != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = jG
	if jF != 0 {
		sV = jF
		goto kx
	}
bh:
	m.StepsLeft = b - 1
	Es = Fn2611(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	jH = Es
ky:
	if jH == 0 {
		goto c
	}
	sV = jH
kx:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = sV
	Et = *(*int32)(unsafe.Add(a, uint32(u)))
	sW = *(*int32)(unsafe.Add(a, uint32(Et+jj)))
	Eu = *(*int32)(unsafe.Add(a, uint32(sW)))
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+148))
	m.StepsLeft = b - 1
	fk = m.T0[Ev].(func(*base.Module, int32) int32)(m, sW)
	a = m.M
	b = m.StepsLeft
	Ew = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(Ew)+8))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+8))
	if aw != sY {
		goto kz
	}
kA:
	EN = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if 2 <= EN {
		goto kB
	}
kC:
	E1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E1 != 0 {
		goto kD
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(E6)))
	E7 = *(*int32)(unsafe.Add(a, uint32(fv)+32))
	if uint32(E7) <= 3 {
		goto kE
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == 0 {
		goto bi
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	j7 = (0-j6)&7 + j6
	j8 = j7 + 4
	E9 = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	if base.B2i32(uint32(E9) < uint32(j8))|base.B2i32(uint32(j8) < uint32(j6)) != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = j8
	if j7 != 0 {
		fx = j7
		goto kF
	}
bi:
	m.StepsLeft = b - 1
	Fa = Fn2611(m, fv, 4)
	a = m.M
	b = m.StepsLeft
	j9 = Fa
kG:
	if j9 == 0 {
		goto a
	}
	fx = j9
kF:
	*(*int32)(unsafe.Add(a, uint32(fx))) = 25410496
	ka = *(*int32)(unsafe.Add(a, uint32(c)+8))
	th = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ka < th {
		goto kH
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ti = 1
	tj = th<<(uint(ti)%32) | ti
	m.StepsLeft = b - 1
	kb = Fn11164(m, Fc, tj, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < kc {
		goto kI
	}
	kd = kc
kJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = tj
	*(*int32)(unsafe.Add(a, uint32(c))) = kb
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kd + 1
	*(*int32)(unsafe.Add(a, uint32(kb+kd<<2))) = fx
b:
	tl = ji + 1
	if tl != bb {
		ji = tl
		goto kr
	}
	goto hO
ks:
	D0 = *(*int32)(unsafe.Add(a, uint32(u)))
	sH = *(*int32)(unsafe.Add(a, uint32(D0+jj)))
	D1 = *(*int32)(unsafe.Add(a, uint32(sH)))
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)+92))
	m.StepsLeft = b - 1
	sI = m.T0[D2].(func(*base.Module, int32) int32)(m, sH)
	a = m.M
	b = m.StepsLeft
	sJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	sK = *(*int32)(unsafe.Add(a, uint32(sI)+8))
	if aw == sK {
		goto kK
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(sI)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(sJ)))
	Ec = *(*int32)(unsafe.Add(a, uint32(fe)+32))
	if uint32(Ec) <= 11 {
		goto kL
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if ff == 0 {
		goto bj
	}
	js = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	jt = (0-js)&7 + js
	ju = jt + 12
	Ee = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	if base.B2i32(uint32(Ee) < uint32(ju))|base.B2i32(uint32(ju) < uint32(js)) != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = ju
	if jt != 0 {
		bc = jt
		goto kM
	}
bj:
	m.StepsLeft = b - 1
	Ef = Fn2611(m, fe, 12)
	a = m.M
	b = m.StepsLeft
	jv = Ef
kN:
	if jv == 0 {
		goto a
	}
	bc = jv
kM:
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = sK - aw
	*(*int32)(unsafe.Add(a, uint32(bc))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = Eb + sF
	jw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jw < sP {
		goto kO
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	sQ = 1
	sR = sP<<(uint(sQ)%32) | sQ
	m.StepsLeft = b - 1
	jx = Fn11164(m, Eh, sR, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	jy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < jy {
		goto kP
	}
	jz = jy
kQ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sR
	*(*int32)(unsafe.Add(a, uint32(c))) = jx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jz + 1
	*(*int32)(unsafe.Add(a, uint32(jx+jz<<2))) = bc
	goto b
kK:
	fb = *(*int32)(unsafe.Add(a, uint32(sJ)))
	D3 = *(*int32)(unsafe.Add(a, uint32(fb)+32))
	if uint32(D3) <= 3 {
		goto kR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	if fc == 0 {
		goto bk
	}
	jk = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	jl = (0-jk)&7 + jk
	jm = jl + 4
	D5 = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	if base.B2i32(uint32(D5) < uint32(jm))|base.B2i32(uint32(jm) < uint32(jk)) != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = jm
	if jl != 0 {
		fd = jl
		goto kS
	}
bk:
	m.StepsLeft = b - 1
	D6 = Fn2611(m, fb, 4)
	a = m.M
	b = m.StepsLeft
	jn = D6
kT:
	if jn == 0 {
		goto a
	}
	fd = jn
kS:
	*(*int32)(unsafe.Add(a, uint32(fd))) = 25410496
	jo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jo < sL {
		goto kU
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	sM = 1
	sN = sL<<(uint(sM)%32) | sM
	m.StepsLeft = b - 1
	jp = Fn11164(m, D8, sN, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	jq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < jq {
		goto kV
	}
	jr = jq
kW:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sN
	*(*int32)(unsafe.Add(a, uint32(c))) = jp
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jr + 1
	*(*int32)(unsafe.Add(a, uint32(jp+jr<<2))) = fd
	goto b
kR:
	m.StepsLeft = b - 1
	D4 = Fn2612(m, fb, 4)
	a = m.M
	b = m.StepsLeft
	jn = D4
	goto kT
kU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jo + 1
	D7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D7+jo<<2))) = fd
	goto b
kV:
	sO = jq << 2
	if sO != 0 {
		goto kX
	}
kY:
	Ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jr = Ea
	goto kW
kX:
	D9 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, jp, D9, sO)
	goto kY
kL:
	m.StepsLeft = b - 1
	Ed = Fn2612(m, fe, 12)
	a = m.M
	b = m.StepsLeft
	jv = Ed
	goto kN
kO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jw + 1
	Eg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Eg+jw<<2))) = bc
	goto b
kP:
	sS = jy << 2
	if sS != 0 {
		goto kZ
	}
k0:
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jz = Ej
	goto kQ
kZ:
	Ei = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, jx, Ei, sS)
	goto k0
kt:
	m.StepsLeft = b - 1
	El = Fn2612(m, fg, 20)
	a = m.M
	b = m.StepsLeft
	jD = El
	goto kv
kw:
	m.StepsLeft = b - 1
	Eq = Fn2612(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	jH = Eq
	goto ky
kz:
	Ex = *(*int32)(unsafe.Add(a, uint32(sX)+4))
	Ey = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(Ey)))
	Ez = *(*int32)(unsafe.Add(a, uint32(fl)+32))
	if uint32(Ez) <= 11 {
		goto k1
	}
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	if fm == 0 {
		goto bl
	}
	jI = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	jJ = (0-jI)&7 + jI
	jK = jJ + 12
	EB = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if base.B2i32(uint32(EB) < uint32(jK))|base.B2i32(uint32(jK) < uint32(jI)) != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = jK
	if jJ != 0 {
		bd = jJ
		goto k2
	}
bl:
	m.StepsLeft = b - 1
	EC = Fn2611(m, fl, 12)
	a = m.M
	b = m.StepsLeft
	jL = EC
k3:
	if jL == 0 {
		goto a
	}
	bd = jL
k2:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = sY - aw
	*(*int32)(unsafe.Add(a, uint32(bd))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = Ex + sF
	jM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	sZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jM < sZ {
		goto k4
	}
	fn = h + 4
	s0 = 1
	s1 = sZ<<(uint(s0)%32) | s0
	EE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	vi = base.I64_extend_i32_u(s1) * 12
	if base.I32_wrap_i64(int64(uint64(vi)>>32)) != 0 {
		goto bm
	}
	c1 = base.I32_wrap_i64(vi)
	if c1 < 0 {
		goto bm
	}
	fo = *(*int32)(unsafe.Add(a, uint32(EE)))
	EF = *(*int32)(unsafe.Add(a, uint32(fo)+32))
	if uint32(EF) < uint32(c1) {
		goto k5
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto bn
	}
	jN = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	jO = (0-jN)&7 + jN
	jP = jO + c1
	EH = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if base.B2i32(uint32(EH) < uint32(jP))|base.B2i32(uint32(jP) < uint32(jN)) != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = jP
	if jO != 0 {
		jR = jO
		goto k6
	}
bn:
	m.StepsLeft = b - 1
	EI = Fn2611(m, fo, c1)
	a = m.M
	b = m.StepsLeft
	jQ = EI
k7:
	if jQ == 0 {
		goto k8
	}
	jR = jQ
k6:
	s2 = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if s2 <= 0 {
		goto bo
	}
	s3 = s2 * 12
	if s3 == 0 {
		goto bo
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	base.MemoryCopy(m, jR, EJ, s3)
bo:
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = s1
	*(*int32)(unsafe.Add(a, uint32(fn))) = jR
	s4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s4 + 1
	EK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fq = EK + s4*12
k9:
	*(*int32)(unsafe.Add(a, uint32(fq))) = -1
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = 0
	EL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	EM = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = EL + EM
	goto kA
k1:
	m.StepsLeft = b - 1
	EA = Fn2612(m, fl, 12)
	a = m.M
	b = m.StepsLeft
	jL = EA
	goto k3
k4:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = jM + 1
	ED = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fq = ED + jM*12
	goto k9
k8:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k5:
	m.StepsLeft = b - 1
	EG = Fn2612(m, fo, c1)
	a = m.M
	b = m.StepsLeft
	jQ = EG
	goto k7
kB:
	s5 = 1
	jS = 20
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EO = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	jT = EO + jS
	s6 = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT-4)))
	EP = *(*int32)(unsafe.Add(a, uint32(jT-8)))
	jV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jV < s7 {
		goto lb
	}
	s8 = 1
	s9 = s7<<(uint(s8)%32) | s8
	vj = base.I64_extend_i32_u(s9) * 12
	if base.I32_wrap_i64(int64(uint64(vj)>>32)) != 0 {
		goto c
	}
	c2 = base.I32_wrap_i64(vj)
	if c2 < 0 {
		goto c
	}
	ER = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(ER)))
	ES = *(*int32)(unsafe.Add(a, uint32(fr)+32))
	if uint32(ES) < uint32(c2) {
		goto lc
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if fs == 0 {
		goto bp
	}
	jW = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	jX = (0-jW)&7 + jW
	jY = jX + c2
	EU = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	if base.B2i32(uint32(EU) < uint32(jY))|base.B2i32(uint32(jY) < uint32(jW)) != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = jY
	if jX != 0 {
		ft = jX
		goto ld
	}
bp:
	m.StepsLeft = b - 1
	EV = Fn2611(m, fr, c2)
	a = m.M
	b = m.StepsLeft
	jZ = EV
le:
	if jZ == 0 {
		goto c
	}
	ft = jZ
ld:
	j0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 0 < j0 {
		goto lf
	}
	j1 = j0
lg:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s9
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j1 + 1
	fu = ft + j1*12
lh:
	*(*int32)(unsafe.Add(a, uint32(fu))) = EP
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = s6
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = jU
	switch jU {
	case 0:
		goto li
	case 1:
		tb = jU
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
lj:
	goto kC
lb:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = jV + 1
	EQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fu = EQ + jV*12
	goto lh
lc:
	m.StepsLeft = b - 1
	ET = Fn2612(m, fr, c2)
	a = m.M
	b = m.StepsLeft
	jZ = ET
	goto le
lf:
	ta = j0 * 12
	if ta != 0 {
		goto lk
	}
ll:
	EX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j1 = EX
	goto lg
lk:
	EW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, ft, EW, ta)
	goto ll
bq:
	EZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = EZ + tb
	tc = s5 + 1
	E0 = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if tc < E0 {
		s5 = tc
		jS = jS + 12
		goto la
	}
	goto lj
li:
	EY = *(*int32)(unsafe.Add(a, uint32(s6)+8))
	tb = EY
	goto bq
kD:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	td = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j2 < td {
		goto lm
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	te = 1
	tf = td<<(uint(te)%32) | te
	m.StepsLeft = b - 1
	j3 = Fn11164(m, E3, tf, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < j4 {
		goto ln
	}
	j5 = j4
lo:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = tf
	*(*int32)(unsafe.Add(a, uint32(c))) = j3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j5 + 1
	*(*int32)(unsafe.Add(a, uint32(j3+j5<<2))) = h
	goto b
lm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j2 + 1
	E2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E2+j2<<2))) = h
	goto b
ln:
	tg = j4 << 2
	if tg != 0 {
		goto lp
	}
lq:
	E5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j5 = E5
	goto lo
lp:
	E4 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, j3, E4, tg)
	goto lq
kE:
	m.StepsLeft = b - 1
	E8 = Fn2612(m, fv, 4)
	a = m.M
	b = m.StepsLeft
	j9 = E8
	goto kG
kH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ka + 1
	Fb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Fb+ka<<2))) = fx
	goto b
kI:
	tk = kc << 2
	if tk != 0 {
		goto lr
	}
ls:
	Fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kd = Fe
	goto kJ
lr:
	Fd = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, kb, Fd, tk)
	goto ls
hP:
	m.StepsLeft = b - 1
	Fh = Fn2612(m, fy, 16)
	a = m.M
	b = m.StepsLeft
	kh = Fh
	goto hR
hS:
	ki = 4
	tm = 1
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fs = *(*int32)(unsafe.Add(a, uint32(c)))
	fB = *(*int32)(unsafe.Add(a, uint32(Fs+ki)))
	Ft = *(*int32)(unsafe.Add(a, uint32(fB)))
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+28))
	m.StepsLeft = b - 1
	tn = m.T0[Fu].(func(*base.Module, int32) int32)(m, fB)
	a = m.M
	b = m.StepsLeft
	to = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tn < to {
		goto lu
	}
	tp = to
lv:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = tp
	Fv = *(*int32)(unsafe.Add(a, uint32(fB)))
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+32))
	m.StepsLeft = b - 1
	tq = m.T0[Fw].(func(*base.Module, int32) int32)(m, fB)
	a = m.M
	b = m.StepsLeft
	tr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if tq < tr {
		goto lw
	}
	ts = tq
lx:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ts
	tt = tm + 1
	Fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tt < Fx {
		ki = ki + 4
		tm = tt
		goto lt
	}
	goto hT
lu:
	tp = tn
	goto lv
lw:
	ts = tr
	goto lx
hU:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = kj + 1
	Fy = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(Fy+kj<<2))) = G
	goto hX
hV:
	tx = kl << 2
	if tx != 0 {
		goto ly
	}
lz:
	FB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	km = FB
	goto hW
ly:
	FA = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, kk, FA, tx)
	goto lz
hY:
	m.StepsLeft = b - 1
	FE = Fn2612(m, fC, 16)
	a = m.M
	b = m.StepsLeft
	kq = FE
	goto h0
h1:
	ty = 0
	kr = ty
	tz = ty
lA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FI = *(*int32)(unsafe.Add(a, uint32(n)))
	fE = *(*int32)(unsafe.Add(a, uint32(FI+kr)))
	FJ = *(*int32)(unsafe.Add(a, uint32(fE)))
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+28))
	m.StepsLeft = b - 1
	tA = m.T0[FK].(func(*base.Module, int32) int32)(m, fE)
	a = m.M
	b = m.StepsLeft
	tB = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ks = tA + tB
	if base.B2i32(tA < 0)^base.B2i32(ks < tB) != 0 {
		goto lB
	}
	tC = ks
lC:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = tC
	FL = *(*int32)(unsafe.Add(a, uint32(fE)))
	FM = *(*int32)(unsafe.Add(a, uint32(FL)+32))
	m.StepsLeft = b - 1
	tD = m.T0[FM].(func(*base.Module, int32) int32)(m, fE)
	a = m.M
	b = m.StepsLeft
	tE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kt = tD + tE
	if base.B2i32(tD < 0)^base.B2i32(kt < tE) != 0 {
		goto lD
	}
	tF = kt
lE:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = tF
	tG = tz + 1
	FN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if tG < FN {
		kr = kr + 4
		tz = tG
		goto lA
	}
	goto h2
lB:
	tC = ks>>31 ^ -2147483648
	goto lC
lD:
	tF = kt>>31 ^ -2147483648
	goto lE
bK:
	tQ = tP
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	FT = Fn3887(m, kz, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	tR = tQ + 1
	FU = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	if tR < FU {
		tQ = tR
		goto lF
	}
	goto bL
bM:
	H = 0
	O = dg
lG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = H << 2
	F2 = *(*int32)(unsafe.Add(a, uint32(A)))
	fH = *(*int32)(unsafe.Add(a, uint32(di+F2)))
	F3 = *(*int32)(unsafe.Add(a, uint32(fH)))
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+96))
	m.StepsLeft = b - 1
	F5 = m.T0[F4].(func(*base.Module, int32) int32)(m, fH)
	a = m.M
	b = m.StepsLeft
	if F5 == 0 {
		goto br
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(fH)))
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+92))
	m.StepsLeft = b - 1
	tS = m.T0[F7].(func(*base.Module, int32) int32)(m, fH)
	a = m.M
	b = m.StepsLeft
	F8 = *(*int32)(unsafe.Add(a, uint32(tS)+8))
	if F8 != 1 {
		goto br
	}
	fI = H + 1
	if fI < dh {
		goto lH
	}
	aU = fI
lI:
	if aU <= H {
		dl = O
		dm = aU
		goto as
	}
	dj = (aU - H) & 3
	if dj != 0 {
		goto lJ
	}
	kE = O
	t0 = H
lK:
	if uint32(H-aU) <= 4294967292 {
		goto lL
	}
	uc = kE
lM:
	dl = uc
	dm = aU
as:
	if dm < dh {
		H = dm
		O = dl
		goto lG
	}
	uA = dl
	goto bN
br:
	uy = *(*int32)(unsafe.Add(a, uint32(A)))
	G2 = *(*int32)(unsafe.Add(a, uint32(uy+di)))
	*(*int32)(unsafe.Add(a, uint32(uy+O<<2))) = G2
	uz = 1
	dl = O + uz
	dm = H + uz
	goto as
lN:
	Gu = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 2
	fO = *(*int32)(unsafe.Add(a, uint32(Gu)))
	Gv = *(*int32)(unsafe.Add(a, uint32(fO)+32))
	if uint32(Gv) <= 11 {
		goto lO
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if fP == 0 {
		goto bs
	}
	kG = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	kH = (0-kG)&7 + kG
	kI = kH + 12
	Gx = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	if base.B2i32(uint32(Gx) < uint32(kI))|base.B2i32(uint32(kI) < uint32(kG)) != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = kI
	if kH != 0 {
		q = kH
		goto lP
	}
bs:
	m.StepsLeft = b - 1
	Gy = Fn2611(m, fO, 12)
	a = m.M
	b = m.StepsLeft
	kJ = Gy
lQ:
	if kJ == 0 {
		goto lR
	}
	q = kJ
lP:
	Gz = *(*int32)(unsafe.Add(a, uint32(z+12)))
	kK = *(*int32)(unsafe.Add(a, uint32(z+8)))
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = kL
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = kK
	*(*int32)(unsafe.Add(a, uint32(q))) = kL
	if kL < kK {
		goto lS
	}
	ud = 0
lT:
	*(*int32)(unsafe.Add(a, uint32(q))) = ud
	ue = bg - H
	if ue <= 0 {
		goto lU
	}
	kM = di
	uf = ue
lV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GB = *(*int32)(unsafe.Add(a, uint32(A)))
	ug = *(*int32)(unsafe.Add(a, uint32(GB+kM)))
	GC = *(*int32)(unsafe.Add(a, uint32(ug)))
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+92))
	m.StepsLeft = b - 1
	GE = m.T0[GD].(func(*base.Module, int32) int32)(m, ug)
	a = m.M
	b = m.StepsLeft
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+4))
	f5 = int64(*(*uint16)(unsafe.Add(a, uint32(GF))))
	kN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	uh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if kN < uh {
		goto lW
	}
	ui = uh << 1
	if 536870911 < uint32(ui) {
		goto bt
	}
	uj = ui | 1
	dk = uj << 3
	if dk < 0 {
		goto bt
	}
	GH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(GH)))
	GI = *(*int32)(unsafe.Add(a, uint32(fQ)+32))
	if uint32(GI) < uint32(dk) {
		goto lX
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if fR == 0 {
		goto bu
	}
	kO = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	kP = (0-kO)&7 + kO
	kQ = kP + dk
	GK = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	if base.B2i32(uint32(GK) < uint32(kQ))|base.B2i32(uint32(kQ) < uint32(kO)) != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = kQ
	if kP != 0 {
		fS = kP
		goto lY
	}
bu:
	m.StepsLeft = b - 1
	GL = Fn2611(m, fQ, dk)
	a = m.M
	b = m.StepsLeft
	kR = GL
lZ:
	if kR == 0 {
		goto c
	}
	fS = kR
lY:
	kS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < kS {
		goto l0
	}
	kT = kS
l1:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = uj
	*(*int32)(unsafe.Add(a, uint32(q))) = fS
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = kT + 1
	*(*int64)(unsafe.Add(a, uint32(fS+kT<<3))) = f5<<32 | f5
l2:
	ul = uf - 1
	if ul != 0 {
		kM = kM + 4
		uf = ul
		goto lV
	}
lU:
	um = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(um)))
	GO = *(*int32)(unsafe.Add(a, uint32(fT)+32))
	if uint32(GO) < 16 {
		goto l3
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if fU == 0 {
		goto bv
	}
	kU = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	kV = (0-kU)&7 + kU
	kW = kV + 16
	GQ = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	if base.B2i32(uint32(GQ) < uint32(kW))|base.B2i32(uint32(kW) < uint32(kU)) != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = kW
	if kV != 0 {
		al = kV
		un = um
		goto l4
	}
bv:
	m.StepsLeft = b - 1
	GR = Fn2611(m, fT, 16)
	a = m.M
	b = m.StepsLeft
	kX = GR
l5:
	if kX == 0 {
		goto a
	}
	GS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	al = kX
	un = GS
l4:
	if kB&1 != 0 {
		goto l6
	}
	uo = 0
l7:
	if F9&144 != 0 {
		goto l8
	}
	kY = 0
l9:
	up = 0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = kY
	*(*uint16)(unsafe.Add(a, uint32(al)+8)) = uint16(up)
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(al))) = 25409020
	GT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if GT == up {
		goto ma
	}
	k2 = kY
mb:
	if k2&21 != 4 {
		goto bw
	}
	uv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < uv {
		goto mc
	}
md:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = k2 | 16
bw:
	G1 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(G1+O<<2))) = al
	dl = O + 1
	dm = bg
	goto as
lH:
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+24)))
	Ga = *(*int32)(unsafe.Add(a, uint32(tS)+4))
	Gb = int32(*(*uint16)(unsafe.Add(a, uint32(Ga))))
	fJ = fI
	fK = base.B2i32(Gb&64512 == 56320)
	kA = di + 4
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(A)))
	fL = *(*int32)(unsafe.Add(a, uint32(Gc+kA)))
	Gd = *(*int32)(unsafe.Add(a, uint32(fL)))
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+96))
	m.StepsLeft = b - 1
	Gf = m.T0[Ge].(func(*base.Module, int32) int32)(m, fL)
	a = m.M
	b = m.StepsLeft
	if Gf == 0 {
		bg = fJ
		kB = fK
		goto bx
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(fL)))
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+92))
	m.StepsLeft = b - 1
	tT = m.T0[Gh].(func(*base.Module, int32) int32)(m, fL)
	a = m.M
	b = m.StepsLeft
	Gi = *(*int32)(unsafe.Add(a, uint32(tT)+8))
	if Gi != 1 {
		bg = fJ
		kB = fK
		goto bx
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(tT)+4))
	Gk = int32(*(*uint16)(unsafe.Add(a, uint32(Gj))))
	tU = fK | base.B2i32(Gk&64512 == 56320)
	tV = fJ + 1
	if dh != tV {
		fJ = tV
		fK = tU
		kA = kA + 4
		goto me
	}
	bg = dh
	kB = tU
bx:
	if fI < bg {
		goto lN
	}
	aU = bg
	goto lI
lJ:
	kC = O << 2
	kD = di
	tW = dj
mf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tX = *(*int32)(unsafe.Add(a, uint32(A)))
	Gl = *(*int32)(unsafe.Add(a, uint32(kD+tX)))
	*(*int32)(unsafe.Add(a, uint32(tX+kC))) = Gl
	tY = 4
	tZ = tW - 1
	if tZ != 0 {
		kC = kC + tY
		kD = kD + tY
		tW = tZ
		goto mf
	}
	kE = dj + O
	t0 = dj + H
	goto lK
lL:
	kF = 2
	fM = dj << (uint(kF) % 32)
	bh = H << (uint(kF) % 32)
	t1 = kE
	bi = O << (uint(kF) % 32)
	t2 = t0
mg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(A)))
	t3 = Gm + fM
	Gn = *(*int32)(unsafe.Add(a, uint32(t3+bh)))
	*(*int32)(unsafe.Add(a, uint32(t3+bi))) = Gn
	Go = *(*int32)(unsafe.Add(a, uint32(A)))
	t4 = Go + fM
	fN = 4
	Gp = *(*int32)(unsafe.Add(a, uint32(t4+bh+fN)))
	*(*int32)(unsafe.Add(a, uint32(t4+bi+fN))) = Gp
	Gq = *(*int32)(unsafe.Add(a, uint32(A)))
	t5 = Gq + fM
	t6 = 8
	Gr = *(*int32)(unsafe.Add(a, uint32(t5+bh+t6)))
	*(*int32)(unsafe.Add(a, uint32(t5+bi+t6))) = Gr
	Gs = *(*int32)(unsafe.Add(a, uint32(A)))
	t7 = Gs + fM
	t8 = 12
	Gt = *(*int32)(unsafe.Add(a, uint32(t7+bh+t8)))
	*(*int32)(unsafe.Add(a, uint32(t7+bi+t8))) = Gt
	t9 = 16
	ua = t1 + fN
	ub = t2 + fN
	if aU != ub {
		bh = bh + t9
		t1 = ua
		bi = bi + t9
		t2 = ub
		goto mg
	}
	uc = ua
	goto lM
lR:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lO:
	m.StepsLeft = b - 1
	Gw = Fn2612(m, fO, 12)
	a = m.M
	b = m.StepsLeft
	kJ = Gw
	goto lQ
lS:
	m.StepsLeft = b - 1
	GA = Fn4037(m, Gz, kK)
	a = m.M
	b = m.StepsLeft
	ud = GA
	goto lT
bt:
	goto c
lW:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = kN + 1
	GG = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(GG+kN<<3))) = f5<<32 | f5
	goto l2
lX:
	m.StepsLeft = b - 1
	GJ = Fn2612(m, fQ, dk)
	a = m.M
	b = m.StepsLeft
	kR = GJ
	goto lZ
l0:
	uk = kS << 3
	if uk != 0 {
		goto mh
	}
mi:
	GN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kT = GN
	goto l1
mh:
	GM = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, fS, GM, uk)
	goto mi
l3:
	m.StepsLeft = b - 1
	GP = Fn2612(m, fT, 16)
	a = m.M
	b = m.StepsLeft
	kX = GP
	goto l5
l6:
	uo = 2
	goto l7
l8:
	kY = uo
	goto l9
ma:
	uq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < uq {
		goto mj
	}
	ur = 1
	us = uq<<(uint(ur)%32) | ur
	m.StepsLeft = b - 1
	kZ = Fn4037(m, un, us)
	a = m.M
	b = m.StepsLeft
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < k0 {
		goto mk
	}
	k1 = k0
ml:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = us
	*(*int32)(unsafe.Add(a, uint32(q))) = kZ
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k1 + 1
	*(*int64)(unsafe.Add(a, uint32(kZ+k1<<3))) = 4785070309113856
mm:
	GX = *(*int32)(unsafe.Add(a, uint32(al)+12))
	uu = GX ^ 1
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = uu
	k2 = uu
	goto mb
mj:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	GU = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(GU))) = 4785070309113856
	goto mm
mk:
	ut = k0 << 3
	if ut != 0 {
		goto mn
	}
mo:
	GW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	k1 = GW
	goto ml
mn:
	GV = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, kZ, GV, ut)
	goto mo
mc:
	GY = *(*int32)(unsafe.Add(a, uint32(q)))
	uw = uv
	k3 = GY
mp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GZ = *(*int32)(unsafe.Add(a, uint32(k3)))
	if uint32(GZ) < 65536 {
		goto bw
	}
	ux = uw - 1
	if ux != 0 {
		uw = ux
		k3 = k3 + 8
		goto mp
	}
	goto md
bO:
	G4 = *(*int32)(unsafe.Add(a, uint32(ak)+1076))
	k4 = *(*int32)(unsafe.Add(a, uint32(G4)+16))
	uB = 0
	G5 = *(*int32)(unsafe.Add(a, uint32(k4)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(G5)+20))
	G6 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if uB < G6 {
		goto mq
	}
mr:
	m.StepsLeft = b - 1
	G9 = Fn3887(m, k5, 8628862, 46)
	a = m.M
	b = m.StepsLeft
	Ha = *(*int32)(unsafe.Add(a, uint32(ak)+1076))
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+12))
	Hc = *(*int32)(unsafe.Add(a, uint32(be)))
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+8))
	m.StepsLeft = b - 1
	He = m.T0[Hd].(func(*base.Module, int32, int32, int32) int32)(m, be, Hb, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, k5)
	a = m.M
	b = m.StepsLeft
	goto bP
mq:
	uC = uB
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	G7 = Fn3887(m, k5, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	uD = uC + 1
	G8 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if uD < G8 {
		uC = uD
		goto ms
	}
	goto mr
bQ:
	m.StepsLeft = b - 1
	Hk = Fn2612(m, fX, 48)
	a = m.M
	b = m.StepsLeft
	la = Hk
	goto bS
bW:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Ho = Fn2612(m, fZ, 12)
	a = m.M
	b = m.StepsLeft
	lf = Ho
	goto bV
bX:
	m.StepsLeft = b - 1
	Hs = Fn4037(m, Hr, lg)
	a = m.M
	b = m.StepsLeft
	uG = Hs
	goto bY
bZ:
	li = lb
	uI = fV
mt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(uF)))
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht+li)))
	m.StepsLeft = b - 1
	lj = Fn4075(m, Hu, I, k6)
	a = m.M
	b = m.StepsLeft
	Hv = *(*int32)(unsafe.Add(a, uint32(lj)))
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+76))
	m.StepsLeft = b - 1
	Hx = m.T0[Hw].(func(*base.Module, int32) int32)(m, lj)
	a = m.M
	b = m.StepsLeft
	if Hx != 0 {
		goto by
	}
	vk = base.I64_extend_i32_u(lj)
	P = *(*int32)(unsafe.Add(a, uint32(v)+40))
	lk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if lk < uJ {
		goto mu
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(v)+36))
	uK = 1
	uL = uJ<<(uint(uK)%32) | uK
	m.StepsLeft = b - 1
	ll = Fn11164(m, Hz, uL, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	lm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if 0 < lm {
		goto mv
	}
	ln = lm
mw:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = uL
	*(*int32)(unsafe.Add(a, uint32(P))) = ll
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ln + 1
	*(*int64)(unsafe.Add(a, uint32(ll+ln<<3))) = vk
by:
	uN = uI - 1
	if uN != 0 {
		li = li + 4
		uI = uN
		goto mt
	}
	goto b0
mu:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = lk + 1
	Hy = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(Hy+lk<<3))) = vk
	goto by
mv:
	uM = lm << 3
	if uM != 0 {
		goto mx
	}
my:
	HB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ln = HB
	goto mw
mx:
	HA = *(*int32)(unsafe.Add(a, uint32(P)))
	base.MemoryCopy(m, ll, HA, uM)
	goto my
ag:
	HI = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if HI == 1 {
		goto mz
	}
mA:
	u1 = *(*int32)(unsafe.Add(a, uint32(v)+40))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+8))
	if 1 < u2 {
		dn = v
		do = am
		goto w
	}
	if u2 == 1 {
		goto mB
	}
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+24)))
	u3 = *(*int32)(unsafe.Add(a, uint32(k6)+36))
	f2 = *(*int32)(unsafe.Add(a, uint32(u3)))
	HU = *(*int32)(unsafe.Add(a, uint32(f2)+32))
	if uint32(HU) <= 43 {
		goto mC
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	if f3 == 0 {
		goto bz
	}
	lq = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	lr = (0-lq)&7 + lq
	ls = lr + 44
	HW = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	if base.B2i32(uint32(HW) < uint32(ls))|base.B2i32(uint32(ls) < uint32(lq)) != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = ls
	if lr != 0 {
		w = lr
		goto mD
	}
bz:
	m.StepsLeft = b - 1
	HX = Fn2611(m, f2, 44)
	a = m.M
	b = m.StepsLeft
	lt = HX
mE:
	if lt == 0 {
		goto a
	}
	w = lt
mD:
	u4 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u4
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(HT)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = u3
	*(*int32)(unsafe.Add(a, uint32(w)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = 25407368
	u5 = *(*int32)(unsafe.Add(a, uint32(I)+1076))
	if u5 == u4 {
		goto at
	}
	K = *(*int32)(unsafe.Add(a, uint32(u5)))
	if K == 0 {
		goto at
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if u6 == 0 {
		goto mF
	}
	ao = u6
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if uint32(w) < uint32(u8) {
		goto mG
	}
	if uint32(w) <= uint32(u8) {
		goto bB
	}
	va = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if va != 0 {
		ao = va
		goto bA
	}
	lu = ao
	f4 = ao + 4
bC:
	m.StepsLeft = b - 1
	aW = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto mH
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	goto ag
b1:
	uQ = J + 4
	lo = uQ
	f1 = uQ
	goto aB
b2:
	uS = *(*int32)(unsafe.Add(a, uint32(an)))
	if uS != 0 {
		an = uS
		goto az
	}
	lo = an
	f1 = an
	goto aB
b3:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = lo
	*(*int64)(unsafe.Add(a, uint32(aV))) = 0
	HC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = HC
	*(*int32)(unsafe.Add(a, uint32(f1))) = aV
	HD = *(*int32)(unsafe.Add(a, uint32(J)))
	uU = *(*int32)(unsafe.Add(a, uint32(HD)))
	if uU != 0 {
		goto mI
	}
	uV = aV
mJ:
	HF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn3977(m, HF, uV)
	a = m.M
	b = m.StepsLeft
	HG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	uW = 1
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = HG + uW
	HH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = HH + uW
	goto aA
mI:
	*(*int32)(unsafe.Add(a, uint32(J))) = uU
	HE = *(*int32)(unsafe.Add(a, uint32(f1)))
	uV = HE
	goto mJ
mz:
	HJ = *(*int32)(unsafe.Add(a, uint32(I)+1076))
	lp = *(*int32)(unsafe.Add(a, uint32(HJ)+16))
	uX = 0
	HK = *(*int32)(unsafe.Add(a, uint32(lp)+8))
	uY = *(*int32)(unsafe.Add(a, uint32(HK)+20))
	HL = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	if uX < HL {
		goto mK
	}
mL:
	m.StepsLeft = b - 1
	HO = Fn3887(m, uY, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	HP = *(*int32)(unsafe.Add(a, uint32(I)+1076))
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)+8))
	m.StepsLeft = b - 1
	Fn4070(m, HQ, v)
	a = m.M
	b = m.StepsLeft
	goto mA
mK:
	uZ = uX
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	HM = Fn3887(m, uY, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	u0 = uZ + 1
	HN = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	if u0 < HN {
		uZ = u0
		goto mM
	}
	goto mL
mB:
	HR = *(*int32)(unsafe.Add(a, uint32(u1)))
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	dn = HS
	do = am
	goto w
mC:
	m.StepsLeft = b - 1
	HV = Fn2612(m, f2, 44)
	a = m.M
	b = m.StepsLeft
	lt = HV
	goto mE
at:
	H4 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if H4 != 1 {
		dn = w
		do = am
		goto w
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(I)+1076))
	lv = *(*int32)(unsafe.Add(a, uint32(H5)+16))
	ve = 0
	H6 = *(*int32)(unsafe.Add(a, uint32(lv)+8))
	vf = *(*int32)(unsafe.Add(a, uint32(H6)+20))
	H7 = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	if ve < H7 {
		goto mN
	}
bD:
	m.StepsLeft = b - 1
	Ia = Fn3887(m, vf, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Ib = *(*int32)(unsafe.Add(a, uint32(I)+1076))
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Ic, w)
	a = m.M
	b = m.StepsLeft
	dn = w
	do = am
	goto w
bB:
	goto at
mF:
	u7 = K + 4
	lu = u7
	f4 = u7
	goto bC
mG:
	u9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if u9 != 0 {
		ao = u9
		goto bA
	}
	lu = ao
	f4 = ao
	goto bC
mH:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = lu
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	HY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = HY
	*(*int32)(unsafe.Add(a, uint32(f4))) = aW
	HZ = *(*int32)(unsafe.Add(a, uint32(K)))
	vb = *(*int32)(unsafe.Add(a, uint32(HZ)))
	if vb != 0 {
		goto mO
	}
	vc = aW
mP:
	H1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	Fn3977(m, H1, vc)
	a = m.M
	b = m.StepsLeft
	H2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	vd = 1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H2 + vd
	H3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = H3 + vd
	goto bB
mO:
	*(*int32)(unsafe.Add(a, uint32(K))) = vb
	H0 = *(*int32)(unsafe.Add(a, uint32(f4)))
	vc = H0
	goto mP
mN:
	vg = ve
mQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	H8 = Fn3887(m, vf, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	vh = vg + 1
	H9 = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	if vh < H9 {
		vg = vh
		goto mQ
	}
	goto bD
	goto bD
}
func Fn5218(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, aH, ch, e, ci, hS, cj, ck, al, cl, hT, cm, hU, O, I, hV int32
	var f, hW, d, hX, cn, hY, aI, co, aJ, hZ, h0, h1, aK, h2, h3, am int32
	var h4, h5, cp, h6, h7, h8, an, h9, cq, aL, ia, ib, aM, cr, aN, ic int32
	var id, ie, aO, ig, ih, ao, ii, ij, cs, ik, aP, il, im, in, aQ, io int32
	var ip, p, iq, ir, ct, cu, is, it, iu, ap, iv, iw, aR, ix, aS, iy int32
	var iz, aT, cv, aU, cw, cx, iA, cy, cz, cA, cB, T, iB, aV, U, iC int32
	var aW, cC, cD, iD, cE, cF, iE, iF, iG, A, cG, iH, cH, V, cI, aX int32
	var aq, cJ, iI, aY, cK, iJ, aZ, cL, J, iK, iL, iM, iN, cM, cN, cO int32
	var iO, iP, a0, cP, iQ, a1, cQ, iR, W, iS, a2, X, iT, a3, cR, cS int32
	var iU, cT, cU, iV, iW, iX, B, iY, iZ, i0, i1, Y, i2, i3, i4, i5 int32
	var a4, cV, i6, a5, cW, i7, Z, i8, a6, aa, i9, a7, cX, cY, ja, cZ int32
	var c0, jb, jc, jd, C, je, jf, jg, jh, ab, ji, jj, jk, jl, jm, jn int32
	var a8, c1, jo, jp, a9, c2, ba, jq, jr, js, bb, jt, ju, ar, jv, jw int32
	var c3, jx, as, jy, jz, c4, jA, c5, jB, c6, jC, jD, c7, b, jE, jF int32
	var D, q, c8, c9, da, db, jG, dc, jH, jI, dd, jJ, at, de, df, jK int32
	var jL, jM, dg, jN, jO, jP, dh, jQ, jR, bc, jS, jT, jU, di, jV, jW int32
	var jX, jY, jZ, dj, dk, j0, j1, j2, dl, j3, j4, j5, dm, j6, j7, bd int32
	var j8, j9, ka, dn, kb, kc, kd, ke, kf, kg, kh, be, ki, do, dp, kj int32
	var kk, kl, dq, km, kn, ko, dr, kp, kq, bf, kr, ks, kt, ds, ku, dt int32
	var kv, du, dv, kw, kx, ky, dw, kz, kA, kB, dx, kC, kD, bg, kE, kF int32
	var kG, dy, kH, dz, kI, kJ, dA, dB, kK, kL, kM, dC, kN, kO, kP, dD int32
	var kQ, kR, bh, kS, kT, kU, dE, kV, dF, kW, kX, dG, dH, kY, kZ, k0 int32
	var dI, k1, k2, k3, dJ, k4, k5, bi, k6, k7, k8, dK, k9, dL, la, lb int32
	var dM, dN, lc, ld, le, dO, lf, lg, lh, dP, li, lj, bj, lk, ll, lm int32
	var dQ, ln, dR, lo, lp, lq, r, dS, lr, au, dT, ls, dU, lt, dV, lu int32
	var lv, lw, dW, dX, lx, ly, lz, dY, lA, lB, lC, dZ, lD, lE, bk, lF int32
	var lG, lH, d0, lI, d1, lJ, d2, d3, lK, lL, lM, d4, lN, lO, lP, d5 int32
	var lQ, lR, bl, lS, lT, lU, d6, lV, d7, lW, lX, d8, d9, lY, lZ, l4 int32
	var ea, l5, l6, l7, eb, l8, l9, bm, ma, mb, mc, ec, md, ed, me, mf int32
	var ee, ef, mg, mh, mi, eg, mj, mk, ml, eh, mm, mn, bn, mo, mp, mq int32
	var ei, mr, ej, ms, mt, ek, el, mu, mv, mw, em, mx, my, mz, en, mA int32
	var mB, bo, mC, mD, mE, eo, mF, ep, mG, mH, mI, s, eq, mJ, bp, er int32
	var mK, es, mL, et, mM, eu, mN, ev, mO, mP, mQ, ew, mR, mS, mT, ex int32
	var mU, mV, bq, mW, mX, mY, ey, mZ, ez, m0, m1, eA, m2, br, av, m3 int32
	var eB, bs, bt, eC, aw, m4, ac, m5, eD, m6, i, eE, m7, m8, m9, eF int32
	var na, nb, nc, eG, nd, ne, bu, nf, ng, nh, eH, ni, nj, nk, nl, nm int32
	var eI, eJ, nn, no, eK, np, nq, nr, eL, ns, nt, nu, eM, nv, nw, bv int32
	var nx, ny, nz, eN, nA, eO, nB, eP, nC, nD, nE, eQ, nF, nG, nH, eR int32
	var nI, nJ, bw, nK, nL, nM, eS, nN, eT, nO, nP, eU, nQ, nR, nS, eV int32
	var nT, nU, nV, eW, nW, nX, bx, nY, nZ, n0, eX, n1, eY, n2, n3, eZ int32
	var n4, n5, n6, e0, n7, n8, n9, e1, oa, ob, by, oc, od, oe, e2, of int32
	var e3, og, oh, oi, K, oj, e4, bz, e5, ok, ol, om, e6, on, oo, op int32
	var e7, oq, or, bA, os, ot, ou, e8, ov, e9, ow, ox, fa, oy, ad, ae int32
	var oz, oA, fb, oB, j, fc, oC, oD, oE, fd, oF, oG, oH, fe, oI, oJ int32
	var bB, oK, oL, oM, ff, oN, oO, oP, oQ, oR, oS, fg, oT, oU, oV, fh int32
	var oW, oX, oY, fi, oZ, o0, bC, o1, o2, o3, fj, o4, fk, o5, fl, o6 int32
	var o7, o8, fm, o9, pa, pb, fn, pc, pd, bD, pe, pf, pg, fo, ph, fp int32
	var pi, pj, fq, pk, pl, pm, fr, pn, po, pp, fs, pq, pr, bE, ps, pt int32
	var pu, ft, pv, fu, pw, px, fv, py, pz, pA, fw, pB, pC, pD, fx, pE int32
	var pF, bF, pG, pH, pI, fy, pJ, fz, pK, pL, fA, pM, pN, pO, fB, pP int32
	var pQ, pR, fC, pS, pT, bG, pU, pV, pW, fD, pX, fE, pY, pZ, p0, t int32
	var fF, p1, fG, ax, p2, ay, p3, p4, h, bH, fH, bI, p5, az, af, p6 int32
	var bJ, fI, p7, bK, p8, bL, fJ, bM, p9, bN, fK, fL, fM, qa, fN, qb int32
	var k, fO, qc, qd, qe, fP, qf, qg, qh, fQ, qi, qj, bO, qk, ql, qm int32
	var fR, qn, qo, qp, qq, qr, bP, qs, qt, fS, qu, qv, qw, fT, qx, qy int32
	var qz, fU, qA, qB, bQ, qC, qD, qE, fV, qF, fW, qG, fX, qH, qI, qJ int32
	var fY, qK, qL, qM, fZ, qN, qO, bR, qP, qQ, qR, f0, qS, f1, qT, qU int32
	var f2, qV, qW, qX, f3, qY, qZ, q0, f4, q1, q2, bS, q3, q4, q5, f5 int32
	var q6, f6, q7, q8, f7, q9, ra, rb, f8, rc, rd, re, f9, rf, rg, bT int32
	var rh, ri, rj, ga, rk, gb, rl, rm, gc, rn, ro, rp, gd, rq, rr, rs int32
	var ge, rt, ru, bU, rv, rw, rx, gf, ry, gg, rz, rA, rB, u, gh, rC int32
	var ag, rD, rE, gi, rF, l, gj, rG, rH, rI, gk, rJ, rK, rL, gl, rM int32
	var rN, bV, rO, rP, rQ, gm, rR, rS, rT, rU, rV, bW, rW, rX, gn, rY int32
	var rZ, r0, gp, r1, r2, r3, gq, r4, r5, bX, r6, r7, r8, gr, r9, gs int32
	var sa, gt, sb, sc, sd, gu, se, sf, sg, gv, sh, si, bY, sj, sk, sl int32
	var gw, sm, gx, sn, so, gy, sp, sq, sr, gz, ss, st, su, gA, sv, sw int32
	var bZ, sx, sy, sz, gB, sA, gC, sB, sC, gD, sD, sE, sF, gE, sG, sH int32
	var sI, gF, sJ, sK, b0, sL, sM, sN, gG, sO, gH, sP, sQ, gI, sR, sS int32
	var sT, gJ, sU, sV, sW, gK, sX, sY, b1, sZ, s0, s1, gL, s2, gM, s3 int32
	var s4, s5, v, gN, s6, gO, L, s7, g, s8, aA, s9, ta, tb, tc, E int32
	var td, te, tf, gP, b2, tg, th, ti, tj, gQ, b3, aB, tk, tl, gR, tm int32
	var gS, b4, tn, to, gT, tp, tq, gU, tr, ah, P, ts, tt, tu, tv, gV int32
	var gW, b5, tw, tx, ty, tz, gX, b6, aC, tA, tB, gY, tC, gZ, b7, tD int32
	var tE, g0, tF, tG, g1, tH, ai, tI, tJ, tK, tL, Q, tM, tN, aD, tO int32
	var g2, g3, tP, tQ, tR, g4, tS, tT, tU, g5, tV, tW, b8, tX, tY, tZ int32
	var g6, t0, g7, t1, t2, t3, t4, g8, g9, t5, t6, t7, ha, t8, t9, ua int32
	var hb, ub, uc, b9, ud, ue, uf, hc, ug, hd, uh, ui, uj, o, w, uk int32
	var ul, um, un, uo, up, he, hf, hg, uq, ur, us, ut, n, uu, uv, hh int32
	var uw, hi, ux, aE, hj, hk, hl, hm, N, ca, cb, hn, ho, hp, cc, F int64
	var hq, hr, hs, G, ht, H, hu, cd, hv, hw, hx, hy, hz, hA, hB, uy int64
	var ce, uz, uA, hC, hD, uB, cf, hE, uC, hF, uD, hG, uE, hH, hI, hJ int64
	var uF, hK, uG, hL, hM, uH int64
	var x, hN, y, hO, aj, aF, hP, R, hQ, S, z, hR, uI, uJ, cg, ak float64
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = l0
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ch
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cj = 8
	*(*int64)(unsafe.Add(a, uint32(aG-cj))) = 4294967296
	ck = 12
	al = aG - ck
	*(*int32)(unsafe.Add(a, uint32(al))) = hS + 48
	*(*int32)(unsafe.Add(a, uint32(ci))) = al
	cl = aG - 16
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck
	hT = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(hT)+36)) = al
	cm = *(*int32)(unsafe.Add(a, uint32(e)+112))
	hU = *(*int32)(unsafe.Add(a, uint32(cm)+60))
	*(*int32)(unsafe.Add(a, uint32(cm)+60)) = cl
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = aH + cj
	hV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f = hV + 72
	hW = m.G0
	d = hW - 368
	m.G0 = d
	hX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = hX + ch
	cn = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	if hY == 0 {
		goto U
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cn)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	an = h8
u:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if h9&32 == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if cq&3 != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	if aL == 0 {
		goto o
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+68)))
	if ia != 1 {
		goto o
	}
	ib = 2
	*(*uint8)(unsafe.Add(a, uint32(aL)+68)) = uint8(ib)
o:
	aM = *(*int32)(unsafe.Add(a, uint32(O)+60))
	cr = aM & 3
	if 2 <= uint32(cr) {
		goto V
	}
	aO = aM & -4
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	if ig&1 != 0 {
		goto W
	}
	ao = aO
X:
	ii = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if ii&1 != 0 {
		goto Y
	}
	cs = ao
Z:
	ik = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	aP = ik
E:
	il = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+8))
	in = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(im+in+33))))
	io = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = io
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8590601, d+16)
	a = m.M
	c = m.StepsLeft
	switch aQ - 18 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
	case 24:
		goto ad
	case 25:
		goto ae
	case 32:
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8592036
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	uu = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(uv)+60)) = hU
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = -523986010112
	if n != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607901
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+60))
	co = aI & 3
	if 2 <= uint32(co) {
		goto ai
	}
	aK = aI & -4
	h2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if h2&1 != 0 {
		goto aj
	}
	am = aK
ak:
	h4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	if h4&1 != 0 {
		goto al
	}
	cp = am
am:
	h6 = *(*int32)(unsafe.Add(a, uint32(cp+32)))
	an = h6
	goto u
ai:
	if co == 3 {
		goto v
	}
	aJ = aI & -4
	hZ = 0
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	if h0&1 == hZ {
		an = aJ
		goto u
	}
	h1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	an = h1 & -8
	goto u
aj:
	h3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	am = h3 & -8
	goto ak
al:
	h5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	cp = h5 & -8
	goto am
V:
	if cr == 3 {
		goto v
	}
	aN = aM & -4
	ic = 0
	id = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	if id&1 == ic {
		aP = aN
		goto E
	}
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	aP = ie & -8
	goto E
W:
	ih = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	ao = ih & -8
	goto X
Y:
	ij = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	cs = ij & -8
	goto Z
b:
	m.G0 = d + 368
	goto ag
an:
	n = 0
	goto b
a:
	m.StepsLeft = c - 1
	Fn4323(m, e, O, l2)
	a = m.M
	c = m.StepsLeft
	c1 = 1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if jo&3 == 2 {
		n = c1
		goto b
	}
	jp = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if jp&1 != 0 {
		n = c1
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+60))
	c2 = a9 & 3
	if 2 <= uint32(c2) {
		goto ao
	}
	bb = a9 & -4
	jt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if jt&1 != 0 {
		goto ap
	}
	ar = bb
aq:
	jv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	if jv&1 != 0 {
		goto ar
	}
	c3 = ar
as:
	jx = *(*int32)(unsafe.Add(a, uint32(c3+32)))
	as = jx
F:
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = e + 16
	jy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + 352
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = jy
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = as
	jz = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if c4 != 0 {
		goto at
	}
	c5 = 0
au:
	jB = *(*int32)(unsafe.Add(a, uint32(O)+16))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	jD = *(*int32)(unsafe.Add(a, uint32(e)+68))
	c7 = 24
	b = d + c7
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	jE = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(jE)
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25412100
	hA = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = hA
	jF = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(jF)
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = D
	hB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = hB
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = hA
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = jD
	c8 = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c8
	c9 = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = I
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = D
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = c5 + jz
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = d + 360
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+300)) = hB
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = -64512
	da = d + 264
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = da
	db = jC & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+329)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(d)+331)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(d)+330)) = uint8(base.B2i32(db|c6 == D))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if jG == 20 {
		au = D
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+316))
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(dc)+4)))
	ce = uy << 32
	if base.B2i32(base.B2i32(ce == -541165879296)|base.B2i32(ce == -515396075520) == 0)&base.B2i32(ce != -532575944704) != 0 {
		au = D
		goto p
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(jH)+4)))
	if uz<<32 != -541165879296 {
		au = D
		goto p
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jI + dd
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jJ + dd
	at = 0
	uA = *(*int64)(unsafe.Add(a, uint32(dc)))
	hC = uA & -4294967296
	if hC != -532575944704 {
		goto av
	}
	dj = d + 40
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dk == j0 {
		goto aw
	}
	dl = dk
ax:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j4 = 2
	*(*uint8)(unsafe.Add(a, uint32(dl+j3))) = uint8(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dm = j5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	bd = dm
ay:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j8 == bd {
		goto az
	}
	dn = bd
aA:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(dn+kb))) = uint8(kc)
	kd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kd + 1
aB:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kf + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, at)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	kg = Fn4818(m, b)
	a = m.M
	c = m.StepsLeft
	be = kg
G:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch ki - 18 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	case 24:
		goto aE
	case 25:
		goto aF
	case 32:
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607876
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*float64)(unsafe.Add(a, uint32(f))) = aF
	goto a
af:
	cd = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cd
	if uint64(cd) < 18446743536838639616 {
		goto a
	}
	hv = cd & -4294967296
	if hv == -493921239040 {
		goto a
	}
	if hv == -498216206336 {
		goto aI
	}
aJ:
	m.StepsLeft = c - 1
	jn = Fn1672(m, e, f, d+24)
	a = m.M
	c = m.StepsLeft
	if jn != 0 {
		goto aK
	}
	n = 0
	goto b
ae:
	H = *(*int64)(unsafe.Add(a, uint32(I)))
	if H&-4294967296 == -541165879296 {
		goto aL
	}
	if 18446743536838639615 < uint64(H) {
		goto aM
	}
aN:
	if uint64(H) < 18446743528248705024 {
		goto aO
	}
	hQ = base.F64_convert_i32_s(base.I32_wrap_i64(H))
aP:
	S = base.F64_add(hQ, float64(-1))
	hu = base.I64_reinterpret_f64(S)
	a4 = 0
	if base.B2i32(9218868437227405311 < uint64(hu&9223372036854775807))|base.B2i32(base.F64_ge(S, float64(-2.147483648e+09)) == a4)|(base.B2i32(base.F64_le(S, float64(2.147483647e+09)) == a4)|base.F64_ne(S, base.F64_trunc(S))) == a4 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = hu
	goto a
ad:
	G = *(*int64)(unsafe.Add(a, uint32(I)))
	if G&-4294967296 == -541165879296 {
		goto aR
	}
	if 18446743536838639615 < uint64(G) {
		goto aS
	}
aT:
	if uint64(G) < 18446743528248705024 {
		goto aU
	}
	hP = base.F64_convert_i32_s(base.I32_wrap_i64(G))
aV:
	R = base.F64_add(hP, float64(1))
	ht = base.I64_reinterpret_f64(R)
	a0 = 0
	if base.B2i32(9218868437227405311 < uint64(ht&9223372036854775807))|base.B2i32(base.F64_ge(R, float64(-2.147483648e+09)) == a0)|(base.B2i32(base.F64_le(R, float64(2.147483647e+09)) == a0)|base.F64_ne(R, base.F64_trunc(R))) == a0 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = ht
	goto a
ab:
	N = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f))) = N
	ca = N & -4294967296
	if ca == -541165879296 {
		goto aX
	}
	if base.B2i32(ca == -493921239040)|base.B2i32(uint64(N) < 18446743536838639616) != 0 {
		F = N
		goto w
	}
	if ca == -498216206336 {
		goto aY
	}
aZ:
	m.StepsLeft = c - 1
	iz = Fn1672(m, e, f, d+24)
	a = m.M
	c = m.StepsLeft
	if iz == 0 {
		goto an
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)+24))
	hn = base.I64_reinterpret_f64(y)
	ho = hn & 9223372036854775807
	hp = 9218868437227405312
	aT = 0
	if base.B2i32(hn == int64(-9223372036854775807-1))|base.B2i32(ho == hp)|base.B2i32(uint64(hp) < uint64(ho))|base.B2i32(base.F64_ge(y, float64(-2.147483648e+09)) == aT)|(base.B2i32(base.F64_le(y, float64(2.147483647e+09)) == aT)|base.F64_ne(y, base.F64_trunc(y))) == aT {
		goto a0
	}
	if base.F64_ne(y, y) != 0 {
		goto a1
	}
	hO = y
a2:
	cc = base.I64_reinterpret_f64(hO)
a3:
	*(*int64)(unsafe.Add(a, uint32(f))) = cc
	F = cc
w:
	if F&-4294967296 != -493921239040 {
		goto a4
	}
	aU = base.I32_wrap_i64(F)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aU
	cw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cw
	cx = e + 32
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cx
	iA = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if iA != 0 {
		goto a5
	}
	cM = cw
	cN = aU
	cO = cx
a6:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(cN) | -493921239040
	*(*int32)(unsafe.Add(a, uint32(cO))) = cM
	goto a
aa:
	hj = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hj
	if uint64(hj) < 18446743536838639616 {
		goto a
	}
	m.StepsLeft = c - 1
	ix = Fn1672(m, e, f, d+24)
	a = m.M
	c = m.StepsLeft
	if ix != 0 {
		goto a7
	}
	n = 0
	goto b
ac:
	uw = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f))) = uw
	ip = m.G0
	p = ip - 16
	m.G0 = p
	hi = *(*int64)(unsafe.Add(a, uint32(f)))
	if hi&-4294967296 != -541165879296 {
		goto a8
	}
	aE = hi
a9:
	if aE&-4294967296 == -493921239040 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = aE&4294967295 ^ -536870912001
	aR = 1
H:
	m.G0 = p + 16
	if aR != 0 {
		goto a
	}
	n = 0
	goto b
a8:
	m.StepsLeft = c - 1
	iq = Fn1810(m, e, f)
	a = m.M
	c = m.StepsLeft
	if iq == 0 {
		aR = 0
		goto H
	}
	ux = *(*int64)(unsafe.Add(a, uint32(f)))
	aE = ux
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e + 32
	ir = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ir
	ct = base.I32_wrap_i64(aE)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ct
	cu = p + 12
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if is&8 != 0 {
		goto bb
	}
	m.StepsLeft = c - 1
	iu = Fn5362(m, e, cu, 1)
	a = m.M
	c = m.StepsLeft
	ap = iu
bc:
	if ap != 0 {
		goto bd
	}
be:
	iv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	aR = base.B2i32(ap != 0)
	goto H
bb:
	m.StepsLeft = c - 1
	it = Fn5363(m, e, cu, 0)
	a = m.M
	c = m.StepsLeft
	ap = it
	goto bc
bd:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ap) | -493921239040
	goto be
a7:
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	hk = base.I64_reinterpret_f64(x)
	hl = hk & 9223372036854775807
	hm = 9218868437227405312
	aS = 0
	if base.B2i32(hk == int64(-9223372036854775807-1))|base.B2i32(hl == hm)|base.B2i32(uint64(hm) < uint64(hl))|base.B2i32(base.F64_ge(x, float64(-2.147483648e+09)) == aS)|(base.B2i32(base.F64_le(x, float64(2.147483647e+09)) == aS)|base.F64_ne(x, base.F64_trunc(x))) == aS {
		goto bf
	}
	if base.F64_ne(x, x) != 0 {
		goto bg
	}
	hN = x
bh:
	*(*float64)(unsafe.Add(a, uint32(f))) = hN
	goto a
bf:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(x)) | -541165879296
	goto a
bg:
	hN = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bh
aX:
	if N&2147483647 == 0 {
		F = N
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = (0-N)&4294967295 | -541165879296
	goto a
aY:
	m.StepsLeft = c - 1
	iy = Fn6869(m, e, 4, f)
	a = m.M
	c = m.StepsLeft
	if iy == 0 {
		goto bi
	}
	cb = *(*int64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(uint64(cb) < 18446743536838639616)|base.B2i32(cb&-4294967296 == -493921239040) != 0 {
		F = cb
		goto w
	}
	goto aZ
bi:
	n = 0
	goto b
a0:
	cc = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(y)) | -541165879296
	goto a3
a1:
	hO = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a2
a4:
	if uint64(F) < 18446743528248705024 {
		goto bj
	}
	aj = base.F64_convert_i32_s(base.I32_wrap_i64(F))
bk:
	aF = base.F64_neg(aj)
	cv = 0
	hq = base.I64_reinterpret_f64(aj)
	hr = hq & 9223372036854775807
	hs = 9218868437227405312
	if base.B2i32(base.F64_le(aj, float64(2.147483648e+09)) == cv)|(base.B2i32(hq == 0)|base.B2i32(hr == hs)|base.B2i32(uint64(hs) < uint64(hr)))|(base.B2i32(base.F64_ge(aj, float64(-2.147483647e+09)) == cv)|base.F64_ne(aF, base.F64_trunc(aF))) != 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(aF)) | -541165879296
	goto a
bj:
	aj = base.F64_reinterpret_i64(F)
	goto bk
bl:
	iO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	n = cy
	goto b
a5:
	cy = 0
	cz = d + 32
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == cy {
		goto bm
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cA)))
	cH = 0
	m.StepsLeft = c - 1
	V = Fn5350(m, e, cB, int32(uint32(iH&8)>>3), cH)
	a = m.M
	c = m.StepsLeft
	if V == cH {
		goto bn
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if cI == aq {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if J == 0 {
		goto bl
	}
	iK = *(*int32)(unsafe.Add(a, uint32(J)))
	iL = iK ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(iL))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cM = iN
	cN = J
	cO = iM
	goto a6
bm:
	T = *(*int32)(unsafe.Add(a, uint32(e)+84))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1313)))
	if iB != 0 {
		goto bp
	}
	m.StepsLeft = c - 1
	iG = Fn3396(m, e, 42)
	a = m.M
	c = m.StepsLeft
	A = iG
x:
	if A == 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	cG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(cG))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cG
	J = A
	goto q
bp:
	aV = T + 1424
	U = *(*int32)(unsafe.Add(a, uint32(e)+80))
	iC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	cC = aW + 24
	if !(uint32(cC) <= uint32(iC)) {
		m.StepsLeft = c - 1
		iF = Fn3395(m, e, 1, 42, 16, aV)
		a = m.M
		c = m.StepsLeft
		A = iF
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cC
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV | cD
	iD = *(*int32)(unsafe.Add(a, uint32(T)+1440))
	cE = iD + cD
	*(*int32)(unsafe.Add(a, uint32(T)+1440)) = cE
	cF = aW + 8
	if cE != 200 {
		A = cF
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(U)+156))
	*(*int32)(unsafe.Add(a, uint32(T)+1432)) = iE
	*(*int32)(unsafe.Add(a, uint32(U)+156)) = aV
	A = cF
	goto x
bq:
	J = 0
	goto q
bn:
	J = 0
	goto q
bo:
	if aq == 0 {
		goto I
	}
	cJ = aq << 2
	if cJ == 0 {
		goto I
	}
	iI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(cI) < 3 {
		goto br
	}
	aY = iI
bs:
	if aY != 0 {
		goto bt
	}
	cK = 4
bu:
	iJ = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(aq) < 3 {
		goto bv
	}
	aZ = iJ
bw:
	if aZ != 0 {
		goto bx
	}
	cL = 4
by:
	base.MemoryCopy(m, cK, cL, cJ)
I:
	J = V
	goto q
br:
	aY = V + 8
	goto bs
bt:
	cK = aY
	goto bu
bv:
	aZ = aX + 8
	goto bw
bx:
	cL = aZ
	goto by
aS:
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(G)
	cP = 32
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + cP
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = iQ
	a1 = d + cP
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	iR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if iR == 0 {
		goto bz
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if iZ&8 != 0 {
		goto bA
	}
	m.StepsLeft = c - 1
	i1 = Fn5362(m, e, a1, 0)
	a = m.M
	c = m.StepsLeft
	Y = i1
y:
	if Y != 0 {
		goto bB
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i5
	n = 0
	goto b
aR:
	if base.I32_wrap_i64(G) == 2147483647 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = (G + 1) & -536870912001
	goto a
aU:
	hP = base.F64_reinterpret_i64(G)
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(R)) | -541165879296
	goto a
bz:
	W = *(*int32)(unsafe.Add(a, uint32(e)+84))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1313)))
	if iS != 0 {
		goto bC
	}
	m.StepsLeft = c - 1
	iX = Fn3396(m, e, 42)
	a = m.M
	c = m.StepsLeft
	B = iX
z:
	if B == 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	iY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(iY))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 4294967297
	Y = B
	goto y
bC:
	a2 = W + 1424
	X = *(*int32)(unsafe.Add(a, uint32(e)+80))
	iT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	cR = a3 + 24
	if !(uint32(cR) <= uint32(iT)) {
		m.StepsLeft = c - 1
		iW = Fn3395(m, e, 1, 42, 16, a2)
		a = m.M
		c = m.StepsLeft
		B = iW
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cR
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | cS
	iU = *(*int32)(unsafe.Add(a, uint32(W)+1440))
	cT = iU + cS
	*(*int32)(unsafe.Add(a, uint32(W)+1440)) = cT
	cU = a3 + 8
	if cT != 200 {
		B = cU
		goto z
	}
	iV = *(*int32)(unsafe.Add(a, uint32(X)+156))
	*(*int32)(unsafe.Add(a, uint32(W)+1432)) = iV
	*(*int32)(unsafe.Add(a, uint32(X)+156)) = a2
	B = cU
	goto z
bD:
	Y = 0
	goto y
bA:
	m.StepsLeft = c - 1
	i0 = Fn5363(m, e, a1, 1)
	a = m.M
	c = m.StepsLeft
	Y = i0
	goto y
bB:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(Y) | -493921239040
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i3
	goto a
aM:
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(H)
	cV = 32
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + cV
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i6
	a5 = d + cV
	cW = *(*int32)(unsafe.Add(a, uint32(a5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if i7 == 0 {
		goto bE
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if jf&8 != 0 {
		goto bF
	}
	m.StepsLeft = c - 1
	jh = Fn5363(m, e, a5, 0)
	a = m.M
	c = m.StepsLeft
	ab = jh
A:
	if ab != 0 {
		goto bG
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jl
	n = 0
	goto b
aL:
	if base.I32_wrap_i64(H) == -2147483648 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = (H + 4294967295) & -536870912001
	goto a
aO:
	hQ = base.F64_reinterpret_i64(H)
	goto aP
aQ:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(S)) | -541165879296
	goto a
bE:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+84))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1313)))
	if i8 != 0 {
		goto bH
	}
	m.StepsLeft = c - 1
	jd = Fn3396(m, e, 42)
	a = m.M
	c = m.StepsLeft
	C = jd
B:
	if C == 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	je = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(je))
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 4294967297
	ab = C
	goto A
bH:
	a6 = Z + 1424
	aa = *(*int32)(unsafe.Add(a, uint32(e)+80))
	i9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	cX = a7 + 24
	if !(uint32(cX) <= uint32(i9)) {
		m.StepsLeft = c - 1
		jc = Fn3395(m, e, 1, 42, 16, a6)
		a = m.M
		c = m.StepsLeft
		C = jc
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | cY
	ja = *(*int32)(unsafe.Add(a, uint32(Z)+1440))
	cZ = ja + cY
	*(*int32)(unsafe.Add(a, uint32(Z)+1440)) = cZ
	c0 = a7 + 8
	if cZ != 200 {
		C = c0
		goto B
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	*(*int32)(unsafe.Add(a, uint32(Z)+1432)) = jb
	*(*int32)(unsafe.Add(a, uint32(aa)+156)) = a6
	C = c0
	goto B
bI:
	ab = 0
	goto A
bF:
	m.StepsLeft = c - 1
	jg = Fn5362(m, e, a5, 1)
	a = m.M
	c = m.StepsLeft
	ab = jg
	goto A
bG:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ab) | -493921239040
	ji = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jj
	goto a
aI:
	m.StepsLeft = c - 1
	jm = Fn6869(m, e, 4, f)
	a = m.M
	c = m.StepsLeft
	if jm == 0 {
		goto bJ
	}
	hw = *(*int64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(uint64(hw) < 18446743536838639616)|base.B2i32(hw&-4294967296 == -493921239040) != 0 {
		goto a
	}
	goto aJ
bJ:
	n = 0
	goto b
aK:
	z = *(*float64)(unsafe.Add(a, uint32(d)+24))
	hx = base.I64_reinterpret_f64(z)
	hy = hx & 9223372036854775807
	hz = 9218868437227405312
	a8 = 0
	if base.B2i32(hx == int64(-9223372036854775807-1))|base.B2i32(hy == hz)|base.B2i32(uint64(hz) < uint64(hy))|base.B2i32(base.F64_ge(z, float64(-2.147483648e+09)) == a8)|(base.B2i32(base.F64_le(z, float64(2.147483647e+09)) == a8)|base.F64_ne(z, base.F64_trunc(z))) == a8 {
		goto bK
	}
	if base.F64_ne(z, z) != 0 {
		goto bL
	}
	hR = z
bM:
	*(*float64)(unsafe.Add(a, uint32(f))) = hR
	goto a
bK:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(z)) | -541165879296
	goto a
bL:
	hR = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bM
ao:
	if c2 == 3 {
		goto v
	}
	ba = a9 & -4
	jq = 0
	jr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	if jr&1 == jq {
		as = ba
		goto F
	}
	js = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	as = js & -8
	goto F
ap:
	ju = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	ar = ju & -8
	goto aq
ar:
	jw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	c3 = jw & -8
	goto as
at:
	jA = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	c5 = jA + 33
	goto au
p:
	if au != 0 {
		w = q
		goto d
	}
	dT = 0
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if ls == 20 {
		bp = dT
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+316))
	hD = *(*int64)(unsafe.Add(a, uint32(dU)))
	if base.B2i32(18446743536838639616 <= uint64(hD))&base.B2i32(21474836479 < uint64(hD+532575944704)) != 0 {
		bp = dT
		goto C
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lt + dV
	lu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lu + dV
	uB = *(*int64)(unsafe.Add(a, uint32(dU)))
	m.StepsLeft = c - 1
	lv = Fn4882(m, b, 0, uB)
	a = m.M
	c = m.StepsLeft
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch lw - 18 {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
		goto k
	case 24:
		goto bP
	case 25:
		goto bQ
	case 32:
		goto bR
	}
bS:
	m.StepsLeft = c - 1
	kh = Fn4812(m, b, at)
	a = m.M
	c = m.StepsLeft
	be = kh
	goto G
av:
	if hC != -541165879296 {
		goto bS
	}
	de = d + 40
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if df == jK {
		goto bT
	}
	dg = df
bU:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jO = 11
	*(*uint8)(unsafe.Add(a, uint32(dg+jN))) = uint8(jO)
	jP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dh = jP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh
	bc = dh
bV:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jS == bc {
		goto bW
	}
	di = bc
bX:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(di+jV))) = uint8(jW)
	jX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jX + 1
bY:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jZ + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, at)
	a = m.M
	c = m.StepsLeft
	be = at
	goto G
bZ:
	jQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jQ)
	jR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = jR
	goto bV
bT:
	m.StepsLeft = c - 1
	jL = Fn1773(m, de, 1)
	a = m.M
	c = m.StepsLeft
	if jL == 0 {
		goto bZ
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = jM
	goto bU
b0:
	jY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jY)
	goto bY
bW:
	m.StepsLeft = c - 1
	jT = Fn1773(m, de, 1)
	a = m.M
	c = m.StepsLeft
	if jT == 0 {
		goto b0
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	di = jU
	goto bX
b1:
	j6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(j6)
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = j7
	goto ay
aw:
	m.StepsLeft = c - 1
	j1 = Fn1773(m, dj, 1)
	a = m.M
	c = m.StepsLeft
	if j1 == 0 {
		goto b1
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dl = j2
	goto ax
b2:
	ke = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ke)
	goto aB
az:
	m.StepsLeft = c - 1
	j9 = Fn1773(m, dj, 1)
	a = m.M
	c = m.StepsLeft
	if j9 == 0 {
		goto b2
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dn = ka
	goto aA
e:
	dS = 1
	lr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lr + dS
	m.StepsLeft = c - 1
	Fn4706(m, b, be)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	au = dS
	goto p
J:
	r = 8440201
	goto e
b3:
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lq)
	goto J
aG:
	dM = d + 40
	dN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dN == lc {
		goto b4
	}
	dO = dN
b5:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lg = 48
	*(*uint8)(unsafe.Add(a, uint32(dO+lf))) = uint8(lg)
	lh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dP = lh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dP
	bj = dP
b6:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lk == bj {
		goto b7
	}
	dQ = bj
b8:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ+ln))) = uint8(dR)
	lo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lo + dR
	r = 8534237
	goto e
aF:
	dG = d + 40
	dH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dH == kY {
		goto b9
	}
	dI = dH
ca:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k2 = 124
	*(*uint8)(unsafe.Add(a, uint32(dI+k1))) = uint8(k2)
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dJ = k3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ
	bi = dJ
cb:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k6 == bi {
		goto cc
	}
	dK = bi
cd:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(dK+k9))) = uint8(dL)
	la = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = la + dL
	r = 8534669
	goto e
aE:
	dA = d + 40
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dB == kK {
		goto ce
	}
	dC = dB
cf:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kO = 123
	*(*uint8)(unsafe.Add(a, uint32(dC+kN))) = uint8(kO)
	kP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dD = kP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD
	bh = dD
cg:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kS == bh {
		goto ch
	}
	dE = bh
ci:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(dE+kV))) = uint8(dF)
	kW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kW + dF
	r = 8533676
	goto e
aD:
	du = d + 40
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dv == kw {
		goto cj
	}
	dw = dv
ck:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kA = 119
	*(*uint8)(unsafe.Add(a, uint32(dw+kz))) = uint8(kA)
	kB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dx = kB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx
	bg = dx
cl:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kE == bg {
		goto cm
	}
	dy = bg
cn:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+kH))) = uint8(dz)
	kI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kI + dz
	r = 8496803
	goto e
aC:
	do = d + 40
	dp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dp == kj {
		goto co
	}
	dq = dp
cp:
	km = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kn = 48
	*(*uint8)(unsafe.Add(a, uint32(dq+km))) = uint8(kn)
	ko = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dr = ko + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr
	bf = dr
cq:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kr == bf {
		goto cr
	}
	ds = bf
cs:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds+ku))) = uint8(dt)
	kv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kv + dt
	goto J
ct:
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kp)
	kq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = kq
	goto cq
co:
	m.StepsLeft = c - 1
	kk = Fn11088(m, do, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kk == 0 {
		goto ct
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = kl
	goto cp
cr:
	m.StepsLeft = c - 1
	ks = Fn11088(m, do, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ks == 0 {
		goto b3
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ds = kt
	goto cs
cu:
	kC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kC)
	kD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = kD
	goto cl
cj:
	m.StepsLeft = c - 1
	kx = Fn11088(m, du, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kx == 0 {
		goto cu
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dw = ky
	goto ck
cv:
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kJ)
	r = 8496803
	goto e
cm:
	m.StepsLeft = c - 1
	kF = Fn11088(m, du, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kF == 0 {
		goto cv
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dy = kG
	goto cn
cw:
	kQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kQ)
	kR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = kR
	goto cg
ce:
	m.StepsLeft = c - 1
	kL = Fn11088(m, dA, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kL == 0 {
		goto cw
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dC = kM
	goto cf
cx:
	kX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kX)
	r = 8533676
	goto e
ch:
	m.StepsLeft = c - 1
	kT = Fn11088(m, dA, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kT == 0 {
		goto cx
	}
	kU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dE = kU
	goto ci
cy:
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(k4)
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = k5
	goto cb
b9:
	m.StepsLeft = c - 1
	kZ = Fn11088(m, dG, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kZ == 0 {
		goto cy
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dI = k0
	goto ca
cz:
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lb)
	r = 8534669
	goto e
cc:
	m.StepsLeft = c - 1
	k7 = Fn11088(m, dG, 1, 64)
	a = m.M
	c = m.StepsLeft
	if k7 == 0 {
		goto cz
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = k8
	goto cd
cA:
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(li)
	lj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bj = lj
	goto b6
b4:
	m.StepsLeft = c - 1
	ld = Fn11088(m, dM, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ld == 0 {
		goto cA
	}
	le = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dO = le
	goto b5
cB:
	lp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lp)
	r = 8534237
	goto e
b7:
	m.StepsLeft = c - 1
	ll = Fn11088(m, dM, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ll == 0 {
		goto cB
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dQ = lm
	goto b8
d:
	if w == 0 {
		goto K
	}
	uk = *(*int32)(unsafe.Add(a, uint32(d)+360))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(d)+328)))
	um = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+366)) = uint16(um)
	m.StepsLeft = c - 1
	un = Fn4344(m, e, b, ul, uk, jB, l2, 1, d+366)
	a = m.M
	c = m.StepsLeft
	if un != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8488483
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25412100
	he = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if da != he {
		goto cD
	}
cE:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if c9 != hf {
		goto cF
	}
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if c8 != hg {
		goto cH
	}
cI:
	uq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ur = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(uq))) = ur
	us = *(*int32)(unsafe.Add(a, uint32(d)+352))
	ut = *(*int32)(unsafe.Add(a, uint32(d)+356))
	*(*int32)(unsafe.Add(a, uint32(us))) = ut
	n = 1
	goto b
C:
	if bp != 0 {
		w = q
		goto d
	}
	er = 0
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if mK != 20 {
		br = er
		goto L
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cf = *(*int64)(unsafe.Add(a, uint32(es)))
	if base.B2i32(uint64(cf) < 18446743536838639616)|base.B2i32(cf&-17179869184 == -532575944704) != 0 {
		goto M
	}
	hE = cf & -4294967296
	if hE == -489626271744 {
		goto M
	}
	if hE != -515396075520 {
		br = er
		goto L
	}
M:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	et = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mL + et
	mM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mM + et
	eu = d + 40
	uC = *(*int64)(unsafe.Add(a, uint32(es)))
	m.StepsLeft = c - 1
	mN = Fn4889(m, b, 0, uC)
	a = m.M
	c = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ev == mO {
		goto cJ
	}
	ew = ev
cK:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mS = 106
	*(*uint8)(unsafe.Add(a, uint32(ew+mR))) = uint8(mS)
	mT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ex = mT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex
	bq = ex
cL:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mW == bq {
		goto cM
	}
	ey = bq
cN:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(ey+mZ))) = uint8(ez)
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = m0 + ez
cO:
	eA = 1
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m2 + eA
	m.StepsLeft = c - 1
	Fn4706(m, b, mN)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8410833
	br = eA
L:
	if br != 0 {
		w = q
		goto d
	}
	av = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	hF = *(*int64)(unsafe.Add(a, uint32(m3)))
	if hF&-4294967296 != -493921239040 {
		ad = av
		goto l
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	bs = eB - 19
	if uint32(bs) <= 31 {
		goto cP
	}
D:
	goto k
f:
	eq = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mJ + eq
	m.StepsLeft = c - 1
	Fn4706(m, b, lv)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	bp = eq
	goto C
N:
	s = 8440154
	goto f
cQ:
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mI)
	goto N
bR:
	ek = d + 40
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if el == mu {
		goto cR
	}
	em = el
cS:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	my = 49
	*(*uint8)(unsafe.Add(a, uint32(em+mx))) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	en = mz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = en
	bo = en
cT:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mC == bo {
		goto cU
	}
	eo = bo
cV:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(eo+mF))) = uint8(ep)
	mG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mG + ep
	s = 8534178
	goto f
bQ:
	ee = d + 40
	ef = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ef == mg {
		goto cW
	}
	eg = ef
cX:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mk = 126
	*(*uint8)(unsafe.Add(a, uint32(eg+mj))) = uint8(mk)
	ml = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eh = ml + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eh
	bn = eh
cY:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mo == bn {
		goto cZ
	}
	ei = bn
c0:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ej = 1
	*(*uint8)(unsafe.Add(a, uint32(ei+mr))) = uint8(ej)
	ms = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ms + ej
	s = 8534622
	goto f
bP:
	d8 = d + 40
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d9 == lY {
		goto c1
	}
	ea = d9
c2:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l6 = 125
	*(*uint8)(unsafe.Add(a, uint32(ea+l5))) = uint8(l6)
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eb = l7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	bm = eb
c3:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ma == bm {
		goto c4
	}
	ec = bm
c5:
	md = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(ec+md))) = uint8(ed)
	me = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = me + ed
	s = 8533629
	goto f
bO:
	d2 = d + 40
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d3 == lK {
		goto c6
	}
	d4 = d3
c7:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lO = 120
	*(*uint8)(unsafe.Add(a, uint32(d4+lN))) = uint8(lO)
	lP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d5 = lP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d5
	bl = d5
c8:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lS == bl {
		goto c9
	}
	d6 = bl
da:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d6+lV))) = uint8(d7)
	lW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lW + d7
	s = 8496756
	goto f
bN:
	dW = d + 40
	dX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dX == lx {
		goto db
	}
	dY = dX
dc:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lB = 49
	*(*uint8)(unsafe.Add(a, uint32(dY+lA))) = uint8(lB)
	lC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dZ = lC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dZ
	bk = dZ
dd:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lF == bk {
		goto de
	}
	d0 = bk
df:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d0+lI))) = uint8(d1)
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lJ + d1
	goto N
dg:
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lD)
	lE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = lE
	goto dd
db:
	m.StepsLeft = c - 1
	ly = Fn11088(m, dW, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ly == 0 {
		goto dg
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dY = lz
	goto dc
de:
	m.StepsLeft = c - 1
	lG = Fn11088(m, dW, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lG == 0 {
		goto cQ
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d0 = lH
	goto df
dh:
	lQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lQ)
	lR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = lR
	goto c8
c6:
	m.StepsLeft = c - 1
	lL = Fn11088(m, d2, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lL == 0 {
		goto dh
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = lM
	goto c7
di:
	lX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lX)
	s = 8496756
	goto f
c9:
	m.StepsLeft = c - 1
	lT = Fn11088(m, d2, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lT == 0 {
		goto di
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d6 = lU
	goto da
dj:
	l8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(l8)
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = l9
	goto c3
c1:
	m.StepsLeft = c - 1
	lZ = Fn11088(m, d8, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lZ == 0 {
		goto dj
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ea = l4
	goto c2
dk:
	mf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mf)
	s = 8533629
	goto f
c4:
	m.StepsLeft = c - 1
	mb = Fn11088(m, d8, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mb == 0 {
		goto dk
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ec = mc
	goto c5
dl:
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mm)
	mn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = mn
	goto cY
cW:
	m.StepsLeft = c - 1
	mh = Fn11088(m, ee, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mh == 0 {
		goto dl
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eg = mi
	goto cX
dm:
	mt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mt)
	s = 8534622
	goto f
cZ:
	m.StepsLeft = c - 1
	mp = Fn11088(m, ee, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mp == 0 {
		goto dm
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ei = mq
	goto c0
dn:
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mA)
	mB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = mB
	goto cT
cR:
	m.StepsLeft = c - 1
	mv = Fn11088(m, ek, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mv == 0 {
		goto dn
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	em = mw
	goto cS
do:
	mH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mH)
	s = 8534178
	goto f
cU:
	m.StepsLeft = c - 1
	mD = Fn11088(m, ek, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mD == 0 {
		goto do
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eo = mE
	goto cV
dp:
	mU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mU)
	mV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = mV
	goto cL
cJ:
	m.StepsLeft = c - 1
	mP = Fn11088(m, eu, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mP == 0 {
		goto dp
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = mQ
	goto cK
dq:
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(m1)
	goto cO
cM:
	m.StepsLeft = c - 1
	mX = Fn11088(m, eu, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mX == 0 {
		goto dq
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ey = mY
	goto cN
m:
	if ae != 0 {
		w = q
		goto d
	}
	oz = *(*int32)(unsafe.Add(a, uint32(b)+316))
	uD = int64(*(*uint32)(unsafe.Add(a, uint32(oz)+4)))
	if uD<<32 == -493921239040 {
		goto dr
	}
	fG = 0
ds:
	if fG != 0 {
		w = q
		goto d
	}
	ax = 0
	p2 = m.G0
	ay = p2 - 16
	m.G0 = ay
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	hG = *(*int64)(unsafe.Add(a, uint32(p3)))
	if hG&-4294967296 != -489626271744 {
		ag = ax
		goto n
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	uE = int64(*(*uint32)(unsafe.Add(a, uint32(p4)+4)))
	if uE<<32 != -541165879296 {
		ag = ax
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bH = base.I32_wrap_i64(hG)
	fH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if fH&16 == 0 {
		goto dt
	}
	az = bH
	af = fH
du:
	if af&2048 != 0 {
		cg = base.F64_convert_i32_u(int32(uint32(af) >> 16))
		goto O
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if af&64 != 0 {
		goto dv
	}
	bJ = p6
dw:
	fI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if af&1024 != 0 {
		goto dx
	}
	m.StepsLeft = c - 1
	uJ = Fn1803(m, bJ, fI)
	a = m.M
	c = m.StepsLeft
	cg = uJ
O:
	*(*float64)(unsafe.Add(a, uint32(ay+8))) = cg
	fL = 1
dy:
	if fL == 0 {
		ag = ax
		goto n
	}
	ak = *(*float64)(unsafe.Add(a, uint32(ay)+8))
	hH = base.I64_reinterpret_f64(ak)
	hI = hH & 9223372036854775807
	hJ = 9218868437227405312
	fM = 0
	if base.B2i32(hH == int64(-9223372036854775807-1))|base.B2i32(hI == hJ)|base.B2i32(uint64(hJ) < uint64(hI))|base.B2i32(base.F64_ge(ak, float64(-2.147483648e+09)) == fM)|(base.B2i32(base.F64_le(ak, float64(2.147483647e+09)) == fM)|base.F64_ne(ak, base.F64_trunc(ak))) != 0 {
		ag = ax
		goto n
	}
	qa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qa + fN
	qb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qb + fN
	k = d + 40
	fO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fO == qc {
		goto dz
	}
	fP = fO
dA:
	qf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qg = 7
	*(*uint8)(unsafe.Add(a, uint32(fP+qf))) = uint8(qg)
	qh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fQ = qh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fQ
	bO = fQ
dB:
	qk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qk == bO {
		goto dC
	}
	fR = bO
dD:
	qn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(fR+qn))) = uint8(qo)
	qp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qp + 1
dE:
	qr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qr + 1
	bP = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, bP)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	qs = Fn11177(m, b, bP, bP, 66)
	a = m.M
	c = m.StepsLeft
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch qt - 18 {
	case 0:
		goto dF
	case 1:
		goto dG
	default:
		goto k
	case 24:
		goto dH
	case 25:
		goto dI
	case 32:
		goto dJ
	}
l:
	ae = ad
	goto m
dK:
	bt = base.I32_wrap_i64(hF)
	eC = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if 1 < uint32(eC) {
		ad = av
		goto l
	}
	if eC == 0 {
		goto dL
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if m4&8 != 0 {
		goto dM
	}
	if aw < 0 {
		ad = av
		goto l
	}
	ac = aw
P:
	switch eB - 19 {
	case 0:
		goto dN
	case 1:
		goto r
	default:
		goto D
	case 23:
		goto dO
	case 24:
		goto dP
	}
cP:
	if int32(1)<<(uint(bs)%32)&25165827 != 0 {
		goto dK
	}
	if bs == 31 {
		ad = av
		goto l
	}
	goto D
dL:
	ac = 0
	goto P
dM:
	if 2147483648 < uint32(aw) {
		ae = 0
		goto m
	}
	ac = 0 - aw
	goto P
r:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m5 + eD
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = m6 + eD
	i = d + 40
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eE == m7 {
		goto dQ
	}
	eF = eE
dR:
	na = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nb = 9
	*(*uint8)(unsafe.Add(a, uint32(eF+na))) = uint8(nb)
	nc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eG = nc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eG
	bu = eG
dS:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nf == bu {
		goto dT
	}
	eH = bu
dU:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nj = 0
	*(*uint8)(unsafe.Add(a, uint32(eH+ni))) = uint8(nj)
	nk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nk + 1
dV:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nm + eI
	eJ = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, eJ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	nn = Fn11177(m, b, eJ, eI, 92)
	a = m.M
	c = m.StepsLeft
	no = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch no - 19 {
	case 0:
		goto dW
	case 1:
		goto dX
	default:
		goto D
	case 23:
		goto dY
	case 24:
		goto dZ
	}
dP:
	if ac != -2147483648 {
		goto r
	}
	ae = 0
	goto m
dO:
	if ac != 2147483647 {
		goto r
	}
	ae = 0
	goto m
dN:
	if ac != -2147483648 {
		goto r
	}
	ae = 0
	goto m
d0:
	nd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nd)
	ne = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bu = ne
	goto dS
dQ:
	m.StepsLeft = c - 1
	m8 = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if m8 == 0 {
		goto d0
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eF = m9
	goto dR
d1:
	nl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nl)
	goto dV
dT:
	m.StepsLeft = c - 1
	ng = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ng == 0 {
		goto d1
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eH = nh
	goto dU
j:
	oj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oj + e4
	m.StepsLeft = c - 1
	Fn4706(m, b, nn)
	a = m.M
	c = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz + e4
	m.StepsLeft = c - 1
	Fn4706(m, b, bz)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e5 == ok {
		goto d2
	}
	e6 = e5
d3:
	on = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oo = 93
	*(*uint8)(unsafe.Add(a, uint32(e6+on))) = uint8(oo)
	op = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e7 = op + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e7
	bA = e7
d4:
	os = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if os == bA {
		goto d5
	}
	e8 = bA
d6:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e8+ov))) = uint8(e9)
	ow = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ow + e9
d7:
	fa = 1
	oy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oy + fa
	m.StepsLeft = c - 1
	Fn4706(m, b, bz)
	a = m.M
	c = m.StepsLeft
	ad = fa
	goto l
Q:
	K = 8410858
	goto j
d8:
	oi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oi)
	goto Q
dZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eZ == n4 {
		goto d9
	}
	e0 = eZ
ea:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n8 = 130
	*(*uint8)(unsafe.Add(a, uint32(e0+n7))) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = n9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e1
	by = e1
eb:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if oc == by {
		goto ec
	}
	e2 = by
ed:
	of = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e2+of))) = uint8(e3)
	og = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = og + e3
	K = 8534571
	goto j
dY:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eU == nQ {
		goto ee
	}
	eV = eU
ef:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nU = 129
	*(*uint8)(unsafe.Add(a, uint32(eV+nT))) = uint8(nU)
	nV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eW = nV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	bx = eW
eg:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nY == bx {
		goto eh
	}
	eX = bx
ei:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(eX+n1))) = uint8(eY)
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n2 + eY
	K = 8533566
	goto j
dW:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eP == nC {
		goto ej
	}
	eQ = eP
ek:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nG = 122
	*(*uint8)(unsafe.Add(a, uint32(eQ+nF))) = uint8(nG)
	nH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eR = nH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	bw = eR
el:
	nK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nK == bw {
		goto em
	}
	eS = bw
en:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(eS+nN))) = uint8(eT)
	nO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nO + eT
	K = 8496686
	goto j
dX:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	np = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eK == np {
		goto eo
	}
	eL = eK
ep:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nt = 118
	*(*uint8)(unsafe.Add(a, uint32(eL+ns))) = uint8(nt)
	nu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eM = nu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	bv = eM
eq:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nx == bv {
		goto er
	}
	eN = bv
es:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(eN+nA))) = uint8(eO)
	nB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nB + eO
	goto Q
et:
	nv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nv)
	nw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = nw
	goto eq
eo:
	m.StepsLeft = c - 1
	nq = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nq == 0 {
		goto et
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eL = nr
	goto ep
er:
	m.StepsLeft = c - 1
	ny = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ny == 0 {
		goto d8
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eN = nz
	goto es
eu:
	nI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nI)
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bw = nJ
	goto el
ej:
	m.StepsLeft = c - 1
	nD = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nD == 0 {
		goto eu
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eQ = nE
	goto ek
ev:
	nP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nP)
	K = 8496686
	goto j
em:
	m.StepsLeft = c - 1
	nL = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nL == 0 {
		goto ev
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eS = nM
	goto en
ew:
	nW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nW)
	nX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = nX
	goto eg
ee:
	m.StepsLeft = c - 1
	nR = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nR == 0 {
		goto ew
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eV = nS
	goto ef
ex:
	n3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n3)
	K = 8533566
	goto j
eh:
	m.StepsLeft = c - 1
	nZ = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nZ == 0 {
		goto ex
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eX = n0
	goto ei
ey:
	oa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oa)
	ob = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = ob
	goto eb
d9:
	m.StepsLeft = c - 1
	n5 = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if n5 == 0 {
		goto ey
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e0 = n6
	goto ea
ez:
	oh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oh)
	K = 8534571
	goto j
ec:
	m.StepsLeft = c - 1
	od = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if od == 0 {
		goto ez
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e2 = oe
	goto ed
eA:
	oq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oq)
	or = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bA = or
	goto d4
d2:
	m.StepsLeft = c - 1
	ol = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ol == 0 {
		goto eA
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e6 = om
	goto d3
eB:
	ox = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ox)
	goto d7
d5:
	m.StepsLeft = c - 1
	ot = Fn11088(m, i, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ot == 0 {
		goto eB
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e8 = ou
	goto d6
dr:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oA + fb
	oB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oB + fb
	j = d + 40
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fc == oC {
		goto eC
	}
	fd = fc
eD:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oG = 9
	*(*uint8)(unsafe.Add(a, uint32(fd+oF))) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fe = oH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fe
	bB = fe
eE:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if oK == bB {
		goto eF
	}
	ff = bB
eG:
	oN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oO = 0
	*(*uint8)(unsafe.Add(a, uint32(ff+oN))) = uint8(oO)
	oP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oP + 1
eH:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oR + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch oS - 19 {
	case 0:
		goto eI
	case 1:
		goto eJ
	default:
		goto k
	case 23:
		goto eK
	case 24:
		goto eL
	case 31:
		goto eM
	}
eN:
	oI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oI)
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = oJ
	goto eE
eC:
	m.StepsLeft = c - 1
	oD = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if oD == 0 {
		goto eN
	}
	oE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fd = oE
	goto eD
eO:
	oQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oQ)
	goto eH
eF:
	m.StepsLeft = c - 1
	oL = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if oL == 0 {
		goto eO
	}
	oM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ff = oM
	goto eG
g:
	fF = 1
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p1 + fF
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = t
	fG = fF
	goto ds
R:
	t = 8410761
	goto g
eP:
	p0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(p0)
	goto R
eM:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fA == pM {
		goto eQ
	}
	fB = fA
eR:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pQ = 50
	*(*uint8)(unsafe.Add(a, uint32(fB+pP))) = uint8(pQ)
	pR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fC = pR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fC
	bG = fC
eS:
	pU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pU == bG {
		goto eT
	}
	fD = bG
eU:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(fD+pX))) = uint8(fE)
	pY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pY + fE
	t = 8534093
	goto g
eL:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	py = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fv == py {
		goto eV
	}
	fw = fv
eW:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pC = 128
	*(*uint8)(unsafe.Add(a, uint32(fw+pB))) = uint8(pC)
	pD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fx = pD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fx
	bF = fx
eX:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pG == bF {
		goto eY
	}
	fy = bF
eZ:
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(fy+pJ))) = uint8(fz)
	pK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pK + fz
	t = 8534550
	goto g
eK:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fq == pk {
		goto e0
	}
	fr = fq
e1:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	po = 127
	*(*uint8)(unsafe.Add(a, uint32(fr+pn))) = uint8(po)
	pp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fs = pp + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fs
	bE = fs
e2:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ps == bE {
		goto e3
	}
	ft = bE
e4:
	pv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(ft+pv))) = uint8(fu)
	pw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pw + fu
	t = 8533545
	goto g
eI:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fl == o6 {
		goto e5
	}
	fm = fl
e6:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pa = 121
	*(*uint8)(unsafe.Add(a, uint32(fm+o9))) = uint8(pa)
	pb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fn = pb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fn
	bD = fn
e7:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pe == bD {
		goto e8
	}
	fo = bD
e9:
	ph = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(fo+ph))) = uint8(fp)
	pi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pi + fp
	t = 8496665
	goto g
eJ:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fg == oT {
		goto fa
	}
	fh = fg
fb:
	oW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oX = 112
	*(*uint8)(unsafe.Add(a, uint32(fh+oW))) = uint8(oX)
	oY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fi = oY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fi
	bC = fi
fc:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o1 == bC {
		goto fd
	}
	fj = bC
fe:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(fj+o4))) = uint8(fk)
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o5 + fk
	goto R
ff:
	oZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(oZ)
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bC = o0
	goto fc
fa:
	m.StepsLeft = c - 1
	oU = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if oU == 0 {
		goto ff
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fh = oV
	goto fb
fd:
	m.StepsLeft = c - 1
	o2 = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if o2 == 0 {
		goto eP
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fj = o3
	goto fe
fg:
	pc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pc)
	pd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bD = pd
	goto e7
e5:
	m.StepsLeft = c - 1
	o7 = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if o7 == 0 {
		goto fg
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fm = o8
	goto e6
fh:
	pj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pj)
	t = 8496665
	goto g
e8:
	m.StepsLeft = c - 1
	pf = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pf == 0 {
		goto fh
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fo = pg
	goto e9
fi:
	pq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pq)
	pr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = pr
	goto e2
e0:
	m.StepsLeft = c - 1
	pl = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pl == 0 {
		goto fi
	}
	pm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fr = pm
	goto e1
fj:
	px = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(px)
	t = 8533545
	goto g
e3:
	m.StepsLeft = c - 1
	pt = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pt == 0 {
		goto fj
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ft = pu
	goto e4
fk:
	pE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pE)
	pF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bF = pF
	goto eX
eV:
	m.StepsLeft = c - 1
	pz = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pz == 0 {
		goto fk
	}
	pA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fw = pA
	goto eW
fl:
	pL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pL)
	t = 8534550
	goto g
eY:
	m.StepsLeft = c - 1
	pH = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pH == 0 {
		goto fl
	}
	pI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fy = pI
	goto eZ
fm:
	pS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pS)
	pT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = pT
	goto eS
eQ:
	m.StepsLeft = c - 1
	pN = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pN == 0 {
		goto fm
	}
	pO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fB = pO
	goto eR
fn:
	pZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pZ)
	t = 8534093
	goto g
eT:
	m.StepsLeft = c - 1
	pV = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if pV == 0 {
		goto fn
	}
	pW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fD = pW
	goto eU
n:
	m.G0 = ay + 16
	if ag != 0 {
		w = q
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+316))
	uF = int64(*(*uint32)(unsafe.Add(a, uint32(rD)+4)))
	if uF<<32 == -489626271744 {
		goto fo
	}
	gO = 0
fp:
	if gO != 0 {
		w = q
		goto d
	}
	L = 0
	s7 = m.G0
	g = s7 - 32
	m.G0 = g
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	hK = *(*int64)(unsafe.Add(a, uint32(s8)))
	if hK&-4294967296 != -498216206336 {
		o = L
		goto c
	}
	aA = base.I32_wrap_i64(hK)
	s9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	if tb != 25361976 {
		o = L
		goto c
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	uG = *(*int64)(unsafe.Add(a, uint32(tc)))
	if 18446743536838639615 < uint64(uG) {
		o = L
		goto c
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(E)
	td = *(*int32)(unsafe.Add(a, uint32(b)+288))
	te = *(*int32)(unsafe.Add(a, uint32(td)+112))
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[22])))
	gP = *(*int32)(unsafe.Add(a, uint32(tf)+1980))
	b2 = g + 8
	tg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	th = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.StepsLeft = c - 1
	ti = Fn4736(m, tg, aA, gP, g, b2, th)
	a = m.M
	c = m.StepsLeft
	if ti != 2 {
		ah = E
		goto s
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	if tj == 0 {
		goto fq
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = int32(uint32(gQ) >> 8)
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	tk = *(*int32)(unsafe.Add(a, uint32(aB)))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+4))
	gR = int32(uint32(tl)>>6) & 31
	if uint32(b3) < uint32(gR) {
		goto fr
	}
	tm = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gS = tm + (b3-gR)<<3
fs:
	hL = *(*int64)(unsafe.Add(a, uint32(gS)))
	if hL&-4294967296 != -498216206336 {
		ah = E
		goto s
	}
	b4 = base.I32_wrap_i64(hL)
	tn = *(*int32)(unsafe.Add(a, uint32(b4)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	gT = *(*int32)(unsafe.Add(a, uint32(to)))
	if base.B2i32(gT != 25515568)&base.B2i32(gT != 25515592) != 0 {
		ah = E
		goto s
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(b4+16))))
	if tp&96 != 0 {
		goto ft
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	gU = tq
fu:
	if gU != 741 {
		ah = E
		goto s
	}
	m.StepsLeft = c - 1
	tr = Fn4767(m, b, aB, gP, gQ, g|4)
	a = m.M
	c = m.StepsLeft
	ah = tr
s:
	if ah == 0 {
		o = L
		goto c
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = P
	ts = *(*int32)(unsafe.Add(a, uint32(b)+288))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+112))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[23])))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+32))
	gV = tv | 4
	gW = g + 28
	b5 = g + 16
	tw = *(*int32)(unsafe.Add(a, uint32(b)+288))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.StepsLeft = c - 1
	ty = Fn4736(m, tw, aA, gV, gW, b5, tx)
	a = m.M
	c = m.StepsLeft
	if ty != 2 {
		ai = P
		goto t
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	if tz == 0 {
		goto fv
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = int32(uint32(gX) >> 8)
	aC = *(*int32)(unsafe.Add(a, uint32(gW)))
	tA = *(*int32)(unsafe.Add(a, uint32(aC)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+4))
	gY = int32(uint32(tB)>>6) & 31
	if uint32(b6) < uint32(gY) {
		goto fw
	}
	tC = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gZ = tC + (b6-gY)<<3
fx:
	hM = *(*int64)(unsafe.Add(a, uint32(gZ)))
	if hM&-4294967296 != -498216206336 {
		ai = P
		goto t
	}
	b7 = base.I32_wrap_i64(hM)
	tD = *(*int32)(unsafe.Add(a, uint32(b7)))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	g0 = *(*int32)(unsafe.Add(a, uint32(tE)))
	if base.B2i32(g0 != 25515568)&base.B2i32(g0 != 25515592) != 0 {
		ai = P
		goto t
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(b7+16))))
	if tF&96 != 0 {
		goto fy
	}
	tG = *(*int32)(unsafe.Add(a, uint32(b7+24)))
	g1 = tG
fz:
	if g1 != 742 {
		ai = P
		goto t
	}
	m.StepsLeft = c - 1
	tH = Fn4767(m, b, aC, gV, gX, g+24)
	a = m.M
	c = m.StepsLeft
	ai = tH
t:
	if ai == 0 {
		o = L
		goto c
	}
	tI = *(*int32)(unsafe.Add(a, uint32(g)))
	tJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if tI != tJ {
		o = L
		goto c
	}
	tK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if tK != tL {
		o = L
		goto c
	}
	Q = 1
	tM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tM + Q
	tN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tN + Q
	m.StepsLeft = c - 1
	aD = Fn4892(m, b, aA, 0, g)
	a = m.M
	c = m.StepsLeft
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch tO - 18 {
	case 0:
		goto fA
	case 1:
		goto fB
	case 2:
		goto fC
	default:
		goto k
	case 32:
		goto fD
	}
fE:
	p7 = *(*int32)(unsafe.Add(a, uint32(h)+1100))
	if 2 <= p7 {
		goto fF
	}
fG:
	fL = 0
	goto dy
dt:
	m.StepsLeft = c - 1
	bI = Fn5955(m, bH, h)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		goto fE
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	az = bI
	af = p5
	goto du
dv:
	bJ = az + 8
	goto dw
dx:
	m.StepsLeft = c - 1
	uI = Fn1801(m, bJ, fI)
	a = m.M
	c = m.StepsLeft
	cg = uI
	goto O
fF:
	*(*int32)(unsafe.Add(a, uint32(h)+1100)) = 0
	bK = h + 1104
	p8 = *(*int32)(unsafe.Add(a, uint32(h)+1104))
	if bK == p8 {
		goto fH
	}
fI:
	*(*int64)(unsafe.Add(a, uint32(h)+1120)) = -523986010112
	bM = h + 1128
	p9 = *(*int32)(unsafe.Add(a, uint32(h)+1128))
	if bM == p9 {
		goto fJ
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(h)+1140)) = 0
	goto fG
fH:
	*(*int64)(unsafe.Add(a, uint32(h)+1120)) = -523986010112
	bL = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+1104)) = bL + 3936
	fJ = *(*int32)(unsafe.Add(a, uint32(bL)+3940))
	*(*int32)(unsafe.Add(a, uint32(h)+1108)) = fJ
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+3940)) = bK
	goto fI
fJ:
	*(*int32)(unsafe.Add(a, uint32(h)+1140)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+1128)) = bN + 3816
	fK = *(*int32)(unsafe.Add(a, uint32(bN)+3820))
	*(*int32)(unsafe.Add(a, uint32(h)+1132)) = fK
	*(*int32)(unsafe.Add(a, uint32(fK))) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+3820)) = bM
	goto fK
fL:
	qi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qi)
	qj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = qj
	goto dB
dz:
	m.StepsLeft = c - 1
	qd = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qd == 0 {
		goto fL
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fP = qe
	goto dA
fM:
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qq)
	goto dE
dC:
	m.StepsLeft = c - 1
	ql = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ql == 0 {
		goto fM
	}
	qm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fR = qm
	goto dD
h:
	gh = 1
	rC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rC + gh
	m.StepsLeft = c - 1
	Fn4706(m, b, qs)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = u
	ag = gh
	goto n
S:
	u = 8440175
	goto h
fN:
	rB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rB)
	goto S
dJ:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gc == rn {
		goto fO
	}
	gd = gc
fP:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rr = 48
	*(*uint8)(unsafe.Add(a, uint32(gd+rq))) = uint8(rr)
	rs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ge = rs + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ge
	bU = ge
fQ:
	rv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rv == bU {
		goto fR
	}
	gf = bU
fS:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(gf+ry))) = uint8(gg)
	rz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rz + gg
	u = 8534205
	goto h
dI:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f7 == q9 {
		goto fT
	}
	f8 = f7
fU:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rd = 124
	*(*uint8)(unsafe.Add(a, uint32(f8+rc))) = uint8(rd)
	re = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f9 = re + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f9
	bT = f9
fV:
	rh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rh == bT {
		goto fW
	}
	ga = bT
fX:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ga+rk))) = uint8(gb)
	rl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rl + gb
	u = 8534643
	goto h
dH:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f2 == qV {
		goto fY
	}
	f3 = f2
fZ:
	qY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qZ = 123
	*(*uint8)(unsafe.Add(a, uint32(f3+qY))) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f4 = q0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f4
	bS = f4
f0:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q3 == bS {
		goto f1
	}
	f5 = bS
f2:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f5+q6))) = uint8(f6)
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q7 + f6
	u = 8533650
	goto h
dG:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fX == qH {
		goto f3
	}
	fY = fX
f4:
	qK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qL = 119
	*(*uint8)(unsafe.Add(a, uint32(fY+qK))) = uint8(qL)
	qM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fZ = qM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	bR = fZ
f5:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qP == bR {
		goto f6
	}
	f0 = bR
f7:
	qS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f0+qS))) = uint8(f1)
	qT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qT + f1
	u = 8496777
	goto h
dF:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fS == qu {
		goto f8
	}
	fT = fS
f9:
	qx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qy = 48
	*(*uint8)(unsafe.Add(a, uint32(fT+qx))) = uint8(qy)
	qz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fU = qz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fU
	bQ = fU
ga:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qC == bQ {
		goto gb
	}
	fV = bQ
gc:
	qF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fW = 1
	*(*uint8)(unsafe.Add(a, uint32(fV+qF))) = uint8(fW)
	qG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qG + fW
	goto S
gd:
	qA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qA)
	qB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bQ = qB
	goto ga
f8:
	m.StepsLeft = c - 1
	qv = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qv == 0 {
		goto gd
	}
	qw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fT = qw
	goto f9
gb:
	m.StepsLeft = c - 1
	qD = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qD == 0 {
		goto fN
	}
	qE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fV = qE
	goto gc
ge:
	qN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qN)
	qO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = qO
	goto f5
f3:
	m.StepsLeft = c - 1
	qI = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qI == 0 {
		goto ge
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fY = qJ
	goto f4
gf:
	qU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qU)
	u = 8496777
	goto h
f6:
	m.StepsLeft = c - 1
	qQ = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qQ == 0 {
		goto gf
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f0 = qR
	goto f7
gg:
	q1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(q1)
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bS = q2
	goto f0
fY:
	m.StepsLeft = c - 1
	qW = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qW == 0 {
		goto gg
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f3 = qX
	goto fZ
gh:
	q8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(q8)
	u = 8533650
	goto h
f1:
	m.StepsLeft = c - 1
	q4 = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if q4 == 0 {
		goto gh
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f5 = q5
	goto f2
gi:
	rf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rf)
	rg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bT = rg
	goto fV
fT:
	m.StepsLeft = c - 1
	ra = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ra == 0 {
		goto gi
	}
	rb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f8 = rb
	goto fU
gj:
	rm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rm)
	u = 8534643
	goto h
fW:
	m.StepsLeft = c - 1
	ri = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ri == 0 {
		goto gj
	}
	rj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ga = rj
	goto fX
gk:
	rt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rt)
	ru = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = ru
	goto fQ
fO:
	m.StepsLeft = c - 1
	ro = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ro == 0 {
		goto gk
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gd = rp
	goto fP
gl:
	rA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rA)
	u = 8534205
	goto h
fR:
	m.StepsLeft = c - 1
	rw = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rw == 0 {
		goto gl
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gf = rx
	goto fS
fo:
	rE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gi = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rE + gi
	rF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rF + gi
	l = d + 40
	gj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gj == rG {
		goto gm
	}
	gk = gj
gn:
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rK = 7
	*(*uint8)(unsafe.Add(a, uint32(gk+rJ))) = uint8(rK)
	rL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gl = rL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gl
	bV = gl
gp:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rO == bV {
		goto gq
	}
	gm = bV
gr:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rS = 0
	*(*uint8)(unsafe.Add(a, uint32(gm+rR))) = uint8(rS)
	rT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rT + 1
gs:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rV + 1
	bW = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, bW)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	rW = Fn11177(m, b, bW, bW, 67)
	a = m.M
	c = m.StepsLeft
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch rX - 18 {
	case 0:
		goto gt
	case 1:
		goto gu
	default:
		goto k
	case 24:
		goto gv
	case 25:
		goto gw
	case 32:
		goto gx
	}
gy:
	rM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rM)
	rN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bV = rN
	goto gp
gm:
	m.StepsLeft = c - 1
	rH = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rH == 0 {
		goto gy
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gk = rI
	goto gn
gz:
	rU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rU)
	goto gs
gq:
	m.StepsLeft = c - 1
	rP = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rP == 0 {
		goto gz
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gm = rQ
	goto gr
i:
	gN = 1
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s6 + gN
	m.StepsLeft = c - 1
	Fn4706(m, b, rW)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	gO = gN
	goto fp
T:
	v = 8440092
	goto i
gA:
	s5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s5)
	goto T
gx:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gI == sR {
		goto gB
	}
	gJ = gI
gC:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sV = 49
	*(*uint8)(unsafe.Add(a, uint32(gJ+sU))) = uint8(sV)
	sW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gK = sW + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gK
	b1 = gK
gD:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if sZ == b1 {
		goto gE
	}
	gL = b1
gF:
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(gL+s2))) = uint8(gM)
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s3 + gM
	v = 8534120
	goto i
gw:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gD == sD {
		goto gG
	}
	gE = gD
gH:
	sG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sH = 126
	*(*uint8)(unsafe.Add(a, uint32(gE+sG))) = uint8(sH)
	sI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gF = sI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gF
	b0 = gF
gI:
	sL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if sL == b0 {
		goto gJ
	}
	gG = b0
gK:
	sO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(gG+sO))) = uint8(gH)
	sP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sP + gH
	v = 8534595
	goto i
gv:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gy == sp {
		goto gL
	}
	gz = gy
gM:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+16))
	st = 125
	*(*uint8)(unsafe.Add(a, uint32(gz+ss))) = uint8(st)
	su = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gA = su + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gA
	bZ = gA
gN:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if sx == bZ {
		goto gO
	}
	gB = bZ
gP:
	sA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(gB+sA))) = uint8(gC)
	sB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sB + gC
	v = 8533590
	goto i
gu:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gt == sb {
		goto gQ
	}
	gu = gt
gR:
	se = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sf = 120
	*(*uint8)(unsafe.Add(a, uint32(gu+se))) = uint8(sf)
	sg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gv = sg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gv
	bY = gv
gS:
	sj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if sj == bY {
		goto gT
	}
	gw = bY
gU:
	sm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(gw+sm))) = uint8(gx)
	sn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sn + gx
	v = 8496710
	goto i
gt:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gn == rY {
		goto gV
	}
	gp = gn
gW:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r2 = 49
	*(*uint8)(unsafe.Add(a, uint32(gp+r1))) = uint8(r2)
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gq = r3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gq
	bX = gq
gX:
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r6 == bX {
		goto gY
	}
	gr = bX
gZ:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gs = 1
	*(*uint8)(unsafe.Add(a, uint32(gr+r9))) = uint8(gs)
	sa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sa + gs
	goto T
g0:
	r4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(r4)
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = r5
	goto gX
gV:
	m.StepsLeft = c - 1
	rZ = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rZ == 0 {
		goto g0
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gp = r0
	goto gW
gY:
	m.StepsLeft = c - 1
	r7 = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if r7 == 0 {
		goto gA
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gr = r8
	goto gZ
g1:
	sh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sh)
	si = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = si
	goto gS
gQ:
	m.StepsLeft = c - 1
	sc = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sc == 0 {
		goto g1
	}
	sd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gu = sd
	goto gR
g2:
	so = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(so)
	v = 8496710
	goto i
gT:
	m.StepsLeft = c - 1
	sk = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sk == 0 {
		goto g2
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gw = sl
	goto gU
g3:
	sv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sv)
	sw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bZ = sw
	goto gN
gL:
	m.StepsLeft = c - 1
	sq = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sq == 0 {
		goto g3
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gz = sr
	goto gM
g4:
	sC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sC)
	v = 8533590
	goto i
gO:
	m.StepsLeft = c - 1
	sy = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sy == 0 {
		goto g4
	}
	sz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gB = sz
	goto gP
g5:
	sJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sJ)
	sK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b0 = sK
	goto gI
gG:
	m.StepsLeft = c - 1
	sE = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sE == 0 {
		goto g5
	}
	sF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gE = sF
	goto gH
g6:
	sQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sQ)
	v = 8534595
	goto i
gJ:
	m.StepsLeft = c - 1
	sM = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sM == 0 {
		goto g6
	}
	sN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gG = sN
	goto gK
g7:
	sX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sX)
	sY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b1 = sY
	goto gD
gB:
	m.StepsLeft = c - 1
	sS = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sS == 0 {
		goto g7
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gJ = sT
	goto gC
g8:
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s4)
	v = 8534120
	goto i
gE:
	m.StepsLeft = c - 1
	s0 = Fn11088(m, l, 1, 64)
	a = m.M
	c = m.StepsLeft
	if s0 == 0 {
		goto g8
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gL = s1
	goto gF
c:
	m.G0 = g + 32
	if o != 0 {
		w = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8531279
	w = 0
	goto d
fq:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	gS = aB + b3<<3 + 16
	goto fs
ft:
	gU = 0
	goto fu
fv:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	gZ = aC + b6<<3 + 16
	goto fx
fy:
	g1 = 0
	goto fz
fA:
	m.StepsLeft = c - 1
	Fn11178(m, b, aD, 1, 49)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8440135
	o = Q
	goto c
fC:
	m.StepsLeft = c - 1
	t4 = Fn11177(m, b, aD, 0, 109)
	a = m.M
	c = m.StepsLeft
	g8 = d + 40
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g9 == t5 {
		goto g9
	}
	ha = g9
ha:
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t9 = 106
	*(*uint8)(unsafe.Add(a, uint32(ha+t8))) = uint8(t9)
	ua = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hb = ua + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hb
	b9 = hb
hb:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ud == b9 {
		goto hc
	}
	hc = b9
hd:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(hc+ug))) = uint8(hd)
	uh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uh + hd
he:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uj + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, t4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8410811
	o = Q
	goto c
fD:
	m.StepsLeft = c - 1
	Fn11178(m, b, aD, 1, 49)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8534153
	o = Q
	goto c
fB:
	g2 = d + 40
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g3 == tP {
		goto hf
	}
	g4 = g3
hg:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tT = 120
	*(*uint8)(unsafe.Add(a, uint32(g4+tS))) = uint8(tT)
	tU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g5 = tU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	b8 = g5
hh:
	tX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if tX == b8 {
		goto hi
	}
	g6 = b8
hj:
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g6+t0))) = uint8(g7)
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t1 + g7
hk:
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t3 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, aD)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8496737
	o = Q
	goto c
hl:
	tV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tV)
	tW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b8 = tW
	goto hh
hf:
	m.StepsLeft = c - 1
	tQ = Fn11088(m, g2, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tQ == 0 {
		goto hl
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g4 = tR
	goto hg
hm:
	t2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(t2)
	goto hk
hi:
	m.StepsLeft = c - 1
	tY = Fn11088(m, g2, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tY == 0 {
		goto hm
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g6 = tZ
	goto hj
hn:
	ub = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ub)
	uc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b9 = uc
	goto hb
g9:
	m.StepsLeft = c - 1
	t6 = Fn11088(m, g8, 1, 64)
	a = m.M
	c = m.StepsLeft
	if t6 == 0 {
		goto hn
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ha = t7
	goto ha
ho:
	ui = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ui)
	goto he
hc:
	m.StepsLeft = c - 1
	ue = Fn11088(m, g8, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ue == 0 {
		goto ho
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hc = uf
	goto hd
K:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	up = uo + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(up)
	goto cC
cD:
	m.StepsLeft = c - 1
	Fn1062(m, he)
	a = m.M
	c = m.StepsLeft
	goto cE
cF:
	m.StepsLeft = c - 1
	Fn1062(m, hf)
	a = m.M
	c = m.StepsLeft
	goto cG
cH:
	m.StepsLeft = c - 1
	Fn1062(m, hg)
	a = m.M
	c = m.StepsLeft
	goto cI
ah:
	hh = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	uH = *(*int64)(unsafe.Add(a, uint32(hh)+72))
	*(*int64)(unsafe.Add(a, uint32(hh)+72)) = -523986010112
	m.StepsLeft = c
	return uH
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gc, e, Q, gd, ct, n, ge, cu, gf, cv, cw, gg, cx, gh, aL, gi int32
	var cy, gj, gk, v, R, cz, gl, gm, gn, cA, aM, cB, o, gp, gq, gr int32
	var gs, gt, ae, gu, cC, cD, gv, gw, aN, gx, gy, gz, gA, cE, gB, gC int32
	var gD, cF, cG, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var af, gR, cH, cI, gS, gT, aO, gU, gV, gW, gX, gY, cJ, gZ, g0, cK int32
	var g1, g2, cL, A, g3, g4, g5, g6, g7, g8, g9, ha, ag, hb, cM, cN int32
	var hc, hd, aP, he, hf, hg, hh, hi, cO, hj, hk, cP, hl, hm, cQ, hn int32
	var ho, cR, hp, aQ, cS, hq, cT, aR, cU, hr, hs, ht, hu, aS, cV, hv int32
	var cW, aT, cX, hw, aU, hx, cY, hy, hz, hA, aV, hB, hC, hD, cZ, hE int32
	var hF, S, B, ah, hG, hH, hI, hJ, hK, c0, ai, c1, aW, hL, hM, c2 int32
	var hN, c3, aX, c4, hO, aY, d, hP, aj, hQ, hR, C, aZ, hS, hT, hU int32
	var hV, c5, hW, w, hX, c6, ak, c7, c8, hY, hZ, h0, c9, h1, da, h2 int32
	var T, l, x, D, db, a0, h3, a1, dc, U, dd, al, a2, am, a3, a4 int32
	var de, df, h4, dg, dh, di, dj, a5, dk, a6, a7, dl, dm, dn, a8, do int32
	var a9, ba, an, ao, ap, bb, dp, dq, dr, h5, ds, bc, dt, du, dv, bd int32
	var be, bf, bg, bh, aq, ar, dw, dx, dy, bi, bj, bk, bl, bm, as, at int32
	var dz, dA, dB, bn, bo, bp, bq, h6, h7, h8, h9, br, ia, ib, au, dC int32
	var bs, ic, id, dD, ie, dE, bt, dF, ig, dG, ih, V, W, ii, ij, bu int32
	var ik, il, dH, dI, im, in, E, X, dJ, dK, dL, av, bv, io, ip, dM int32
	var dN, bw, iq, dO, ir, is, it, dP, iu, bx, dQ, iv, dR, by, dS, iw int32
	var ix, dT, iy, iz, iA, iB, iC, aw, iD, dU, dV, iE, iF, bz, iG, dW int32
	var iH, iI, iJ, iK, dX, iL, iM, s, ax, iN, dY, ay, az, dZ, bA, bB int32
	var iO, bC, iP, iQ, iR, d0, d1, bD, d2, d3, bE, iS, aA, iT, iU, iV int32
	var bF, d4, iW, Y, aB, iX, d5, iY, d6, iZ, d7, i0, i1, i2, d8, i3 int32
	var i4, bG, i5, i6, d9, i7, bH, ea, i8, eb, bI, ec, i9, bJ, ja, ed int32
	var ee, jb, jc, jd, ef, je, jf, jg, bK, jh, bL, ji, jj, jk, jl, jm int32
	var eg, jn, jo, jp, jq, jr, aC, js, eh, ei, jt, ju, bM, jv, ej, jw int32
	var jx, jy, jz, ek, jA, jB, bN, Z, jC, jD, jE, jF, jG, jH, jI, bO int32
	var jJ, jK, jL, el, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var F, em, jY, bP, en, jZ, eo, bQ, ep, j0, eq, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, bR, kc, kd, ke, aD, kf, er, es, kg, et int32
	var kh, bS, ki, eu, kj, kk, kl, km, ev, kn, ko, ew, ex, kp, kq, kr int32
	var ks, kt, ku, kv, kw, bT, ey, kx, ez, bU, eA, ky, bV, kz, bW, k int32
	var kA, c, bX, eB, r, kB, eC, eD, kC, kD, aE, eE, aa, bY, kE, kF int32
	var eF, kG, eG, j, bZ, kH, eH, eI, kI, eJ, eK, kJ, kK, kL, eL, h int32
	var i, t, b0, kM, eM, kN, kO, eN, ab, kP, kQ, eO, kR, eP, kS, kT int32
	var kU, eQ, aF, y, p, kV, kW, kX, eR, b1, aG, eS, eT, eU, b2, b3 int32
	var kY, eV, kZ, k0, k1, eW, eX, k2, k3, u, eY, eZ, k4, k5, k6, k7 int32
	var G, k8, e0, k9, la, lb, e1, lc, ld, le, lf, e2, lg, lh, li, e3 int32
	var lj, H, e4, lk, ll, lm, e5, ln, lo, lp, lq, e6, lr, ls, lt, e7 int32
	var lu, I, e8, lv, lw, lx, e9, ly, lz, lA, lB, fa, lC, lD, lE, fb int32
	var lF, J, fc, lG, lH, lI, fd, lJ, lK, lL, lM, fe, lN, lO, lP, ff int32
	var lQ, K, fg, lR, lS, lT, fh, lU, lV, lW, lX, fi, lY, lZ, l3, fj int32
	var l4, L, fk, l5, l6, l7, fl, l8, l9, ma, mb, fm, mc, md, me, fn int32
	var mf, N, fo, mg, mh, mi, fp, mj, mk, ml, mm, fq, mn, mo, mp, fr int32
	var mq, O, fs, mr, ms, mt, ft, mu, mv, mw, mx, fu, my, mz, mA, fv int32
	var b4, fw, mB, mC, mD, mE, ac, mF, fx, mG, fy, mH, mI, mJ, g, mK int32
	var fz, fA, fB, mL, mM, mN, mO, aH, fC, fD, mP, mQ, mR, b5, fE, mS int32
	var fF, b6, fG, mT, b7, mU, mV, b8, mW, mX, b9, mY, mZ, m0, fH, m1 int32
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, ca, cb, nc, nd, ne, fI int32
	var fJ, nf, ng, cc, nh, ni, nj, nk, nl, fK, fL, fM, nm, nn, cd, no int32
	var np, nq, fN, nr, ns, fO, z, nt, nu, nv, fP, nw, nx, fQ, ny, ce int32
	var nz, nA, nB, nC, nD, cf, fR, ad, nE, nF, nG, nH, nI, fS, nJ, nK int32
	var nL, nM, nN, aI, fT, fU, fV, nO, nP, nQ, nR, nS, nT, nU, nV, nW int32
	var nX, nY, nZ, cg, n0, n1, n2, fW, n3, n4, ch, n5, n6, n7, fX, n8 int32
	var n9, ci, oa, ob, oc, fY, od, oe, of, cj, fZ, og, f0, ck, f1, oh int32
	var aJ, q, oi, P, oj, ok, ol, f2, aK, om, on, f3, oo, op, cl, f4 int32
	var cm, f5, oq, f6, or, os, f7, f8, ot, ou, ov, f9, ow, ox, f, oy int32
	var ga, oz, cn, oA, co, oB, cp, oC, cq, oD, cr, oE, cs, oF, gb int64
	gc = m.G0
	e = gc - 48
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	ct = gd + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+104)) = ct
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	ge = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	cu = base.B2i32(uint32(ge) <= uint32(ct))
	if cu == 0 {
		goto G
	}
H:
	cv = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if cv != 0 {
		goto I
	}
J:
	aL = 1
l:
	if cu == 0 {
		goto K
	}
L:
	cy = 20
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.StepsLeft = b - 1
	m.T0[gk].(func(*base.Module, int32, int32, int32))(m, l0+cy, 8597786, cy)
	a = m.M
	b = m.StepsLeft
b:
	f = 1
a:
	oy = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	*(*int32)(unsafe.Add(a, uint32(Q)+104)) = oy - 1
	m.G0 = e + 48
	m.StepsLeft = b
	return f
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	R = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[24])))
	if R == 0 {
		goto M
	}
	cz = v << 3
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[25]))))
	switch gl - 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
M:
	switch v {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4, 5, 6, 7, 8, 9:
		goto T
	default:
	case 11:
		goto U
	case 12:
		goto V
	case 13:
		goto W
	case 14:
		goto X
	case 15, 16:
		goto Y
	case 17:
		goto Z
	case 29, 30:
		goto aa
	case 42:
		goto ab
	case 43:
		goto ac
	case 50:
		goto ad
	case 53, 54:
		goto ae
	case 55:
		goto af
	case 56:
		goto ag
	case 57:
		goto ah
	case 60:
		goto ai
	case 76, 82, 83, 197:
		goto aj
	case 77, 84, 85:
		goto ak
	case 80, 81:
		goto al
	case 90:
		goto am
	case 91:
		goto an
	case 106:
		goto ao
	case 107:
		goto ap
	case 108:
		goto aq
	case 110:
		goto ar
	case 116:
		goto as
	case 117, 118, 119, 120, 121:
		goto at
	case 122:
		goto au
	case 124, 125, 126, 127:
		goto av
	case 131, 132:
		goto aw
	case 133:
		goto ax
	case 134:
		goto ay
	case 135:
		goto p
	case 136:
		goto az
	case 187, 188, 198:
		goto aA
	case 189:
		goto aB
	case 191:
		goto aC
	case 194:
		goto aD
	case 222:
		goto aE
	}
q:
	f9 = 20
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	m.StepsLeft = b - 1
	m.T0[ox].(func(*base.Module, int32, int32, int32))(m, l0+f9, 8597786, f9)
	a = m.M
	b = m.StepsLeft
	goto b
G:
	gf = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if uint32(gf) < uint32(e) {
		goto o
	}
	goto H
I:
	cw = 2
	gg = *(*int32)(unsafe.Add(a, uint32(n)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(gg)+568))
	if cx == 0 {
		aL = cw
		goto l
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cv)+296))
	if gh != cx {
		aL = cw
		goto l
	}
	goto J
K:
	gi = *(*int32)(unsafe.Add(a, uint32(n+92+aL<<2)))
	if uint32(gi) < uint32(e) {
		goto o
	}
	goto L
N:
	cL = 20
	A = l0 + cL
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	m.StepsLeft = b - 1
	m.T0[g4].(func(*base.Module, int32, int32, int32))(m, A, 8623604, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g5 = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.StepsLeft = b - 1
	m.T0[g7].(func(*base.Module, int32, int32, int32))(m, A, R, g5)
	a = m.M
	b = m.StepsLeft
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+cL)))
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(ha)+52))
	if ag != 0 {
		goto aF
	}
	cM = 0
aG:
	cN = *(*int32)(unsafe.Add(a, uint32(g9+(l1-cM)<<2)))
	hc = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aP = hc + hd<<3 - 8
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+5)))
	if he != 0 {
		goto aH
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ag != 0 {
		goto aI
	}
	cO = 0
aJ:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	m.StepsLeft = b - 1
	hk = Fn6417(m, l0, cO+hh, hj)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		f = 0
		goto a
	}
aK:
	cP = 1
	hl = *(*int32)(unsafe.Add(a, uint32(A)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	m.StepsLeft = b - 1
	m.T0[hm].(func(*base.Module, int32, int32, int32))(m, A, 8623502, cP)
	a = m.M
	b = m.StepsLeft
	f = cP
	goto a
O:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[26]))))
	if gm == 1 {
		goto aL
	}
	aM = 8637602
aM:
	cB = 20
	o = l0 + cB
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.StepsLeft = b - 1
	m.T0[gq].(func(*base.Module, int32, int32, int32))(m, o, 8623604, 1)
	a = m.M
	b = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+cB)))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(gt)+52))
	if ae != 0 {
		goto aN
	}
	cC = 0
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(gs+(l1-cC)<<2)))
	gv = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aN = gv + gw<<3 - 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+5)))
	if gx != 0 {
		goto aP
	}
	if ae != 0 {
		goto aQ
	}
	cE = 0
aR:
	gB = *(*int32)(unsafe.Add(a, uint32(aN)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	m.StepsLeft = b - 1
	gD = Fn6417(m, l0, cE+gB, gC)
	a = m.M
	b = m.StepsLeft
	if gD == 0 {
		f = 0
		goto a
	}
aS:
	cF = 8629913
	cG = 1
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	m.StepsLeft = b - 1
	m.T0[gF].(func(*base.Module, int32, int32, int32))(m, o, cF, cG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gG = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	m.StepsLeft = b - 1
	m.T0[gI].(func(*base.Module, int32, int32, int32))(m, o, R, gG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gJ = Fn1018(m, aM)
	a = m.M
	b = m.StepsLeft
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.StepsLeft = b - 1
	m.T0[gL].(func(*base.Module, int32, int32, int32))(m, o, aM, gJ)
	a = m.M
	b = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.StepsLeft = b - 1
	m.T0[gN].(func(*base.Module, int32, int32, int32))(m, o, cF, cG)
	a = m.M
	b = m.StepsLeft
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(gO+20)))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(gQ)+52))
	if af != 0 {
		goto aT
	}
	cH = 0
aU:
	cI = *(*int32)(unsafe.Add(a, uint32(gP+(l1-cH)<<2)))
	gS = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aO = gS + gT<<3 - 8
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+5)))
	if gU != 0 {
		goto aV
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if af != 0 {
		goto aW
	}
	cJ = 0
aX:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	m.StepsLeft = b - 1
	g0 = Fn6417(m, l0, cJ+gX, gZ)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		f = 0
		goto a
	}
aY:
	cK = 1
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	m.StepsLeft = b - 1
	m.T0[g2].(func(*base.Module, int32, int32, int32))(m, o, 8623502, cK)
	a = m.M
	b = m.StepsLeft
	f = cK
	goto a
aL:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if gn == 48 {
		goto aZ
	}
	cA = 8637602
a0:
	aM = cA
	goto aM
aZ:
	cA = 8573152
	goto a0
aN:
	gu = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cC = gu + 33
	goto aO
aP:
	gy = *(*int32)(unsafe.Add(a, uint32(o)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	m.StepsLeft = b - 1
	m.T0[gz].(func(*base.Module, int32, int32, int32))(m, o, 8597786, 20)
	a = m.M
	b = m.StepsLeft
	goto aS
aQ:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cE = gA + 33
	goto aR
aT:
	gR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cH = gR + 33
	goto aU
aV:
	gV = *(*int32)(unsafe.Add(a, uint32(o)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	m.StepsLeft = b - 1
	m.T0[gW].(func(*base.Module, int32, int32, int32))(m, o, 8597786, 20)
	a = m.M
	b = m.StepsLeft
	goto aY
aW:
	gY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cJ = gY + 33
	goto aX
aF:
	hb = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cM = hb + 33
	goto aG
aH:
	hf = *(*int32)(unsafe.Add(a, uint32(A)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.StepsLeft = b - 1
	m.T0[hg].(func(*base.Module, int32, int32, int32))(m, A, 8597786, 20)
	a = m.M
	b = m.StepsLeft
	goto aK
aI:
	hi = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cO = hi + 33
	goto aJ
as:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 8 <= uint32(f7) {
		goto a1
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f7<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	ot = Fn1018(m, f8)
	a = m.M
	b = m.StepsLeft
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	m.StepsLeft = b - 1
	m.T0[ov].(func(*base.Module, int32, int32, int32))(m, l0+20, f8, ot)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	of = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(of)+48))
	if cj != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ci = l0 + 20
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	m.StepsLeft = b - 1
	m.T0[ob].(func(*base.Module, int32, int32, int32))(m, ci, 8628725, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oc = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if oc == 0 {
		goto a4
	}
	fY = 1
	od = *(*int32)(unsafe.Add(a, uint32(ci)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	m.StepsLeft = b - 1
	m.T0[oe].(func(*base.Module, int32, int32, int32))(m, ci, 8623502, fY)
	a = m.M
	b = m.StepsLeft
	f = fY
	goto a
ab:
	ch = l0 + 20
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	m.StepsLeft = b - 1
	m.T0[n6].(func(*base.Module, int32, int32, int32))(m, ch, 8628707, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n7 = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if n7 == 0 {
		goto a5
	}
	fX = 1
	n8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	m.StepsLeft = b - 1
	m.T0[n9].(func(*base.Module, int32, int32, int32))(m, ch, 8623502, fX)
	a = m.M
	b = m.StepsLeft
	f = fX
	goto a
ad:
	cg = l0 + 20
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	m.StepsLeft = b - 1
	m.T0[n1].(func(*base.Module, int32, int32, int32))(m, cg, 8628713, 11)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n2 = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if n2 == 0 {
		goto a6
	}
	fW = 1
	n3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	m.StepsLeft = b - 1
	m.T0[n4].(func(*base.Module, int32, int32, int32))(m, cg, 8623502, fW)
	a = m.M
	b = m.StepsLeft
	f = fW
	goto a
aq:
	if l2 != 0 {
		goto q
	}
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.StepsLeft = b - 1
	m.T0[nZ].(func(*base.Module, int32, int32, int32))(m, l0+20, 8539777, 5)
	a = m.M
	b = m.StepsLeft
	goto b
ap:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	m.StepsLeft = b - 1
	m.T0[nX].(func(*base.Module, int32, int32, int32))(m, l0+20, 8539777, 5)
	a = m.M
	b = m.StepsLeft
	goto b
aa:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	fR = 1
	ad = l0 + 20
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	m.StepsLeft = b - 1
	m.T0[nF].(func(*base.Module, int32, int32, int32))(m, ad, 8623604, fR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nG = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if nG == 0 {
		goto a7
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.StepsLeft = b - 1
	m.T0[nI].(func(*base.Module, int32, int32, int32))(m, ad, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	if v == 29 {
		goto a8
	}
	fS = 8573144
a9:
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	m.StepsLeft = b - 1
	m.T0[nK].(func(*base.Module, int32, int32, int32))(m, ad, fS, 3)
	a = m.M
	b = m.StepsLeft
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	m.StepsLeft = b - 1
	m.T0[nM].(func(*base.Module, int32, int32, int32))(m, ad, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	nN = m.G0
	aI = nN - 16
	m.G0 = aI
	switch int32(uint32(cf&65280)>>8) - 2 {
	case 0:
		goto ba
	default:
	case 2:
		goto bb
	case 4:
		goto bc
	case 6:
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599786
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	z = l0 + 20
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	m.StepsLeft = b - 1
	m.T0[nu].(func(*base.Module, int32, int32, int32))(m, z, 8628574, 8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nv = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if nv == 0 {
		goto be
	}
	if fO < 0 {
		goto bf
	}
	fP = 8628031
bg:
	nw = *(*int32)(unsafe.Add(a, uint32(z)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	m.StepsLeft = b - 1
	m.T0[nx].(func(*base.Module, int32, int32, int32))(m, z, fP, 5)
	a = m.M
	b = m.StepsLeft
	fQ = fO & 15
	if uint32(fQ) <= 7 {
		goto bh
	}
	ce = 8637602
bi:
	m.StepsLeft = b - 1
	nz = Fn1018(m, ce)
	a = m.M
	b = m.StepsLeft
	nA = *(*int32)(unsafe.Add(a, uint32(z)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32, int32, int32))(m, z, ce, nz)
	a = m.M
	b = m.StepsLeft
	nC = *(*int32)(unsafe.Add(a, uint32(z)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	m.StepsLeft = b - 1
	m.T0[nD].(func(*base.Module, int32, int32, int32))(m, z, 8623027, 2)
	a = m.M
	b = m.StepsLeft
	goto b
Y:
	cd = l0 + 20
	no = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	m.StepsLeft = b - 1
	m.T0[np].(func(*base.Module, int32, int32, int32))(m, cd, 8628574, 8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nq = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if nq == 0 {
		goto bj
	}
	fN = 1
	nr = *(*int32)(unsafe.Add(a, uint32(cd)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	m.StepsLeft = b - 1
	m.T0[ns].(func(*base.Module, int32, int32, int32))(m, cd, 8623502, fN)
	a = m.M
	b = m.StepsLeft
	f = fN
	goto a
ag:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if fK != 0 {
		goto bk
	}
	fL = 8612008
bl:
	if fK != 0 {
		goto bm
	}
	fM = 18
bn:
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	m.StepsLeft = b - 1
	m.T0[nn].(func(*base.Module, int32, int32, int32))(m, l0+20, fL, fM)
	a = m.M
	b = m.StepsLeft
	goto b
ay:
	cc = l0 + 20
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	m.StepsLeft = b - 1
	m.T0[ni].(func(*base.Module, int32, int32, int32))(m, cc, 8628209, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nj = Fn6420(m, l0, l1, -4)
	a = m.M
	b = m.StepsLeft
	if nj == 0 {
		goto bo
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cc)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	m.StepsLeft = b - 1
	m.T0[nl].(func(*base.Module, int32, int32, int32))(m, cc, 8614361, 6)
	a = m.M
	b = m.StepsLeft
	goto b
aw:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	cb = l0 + 20
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.StepsLeft = b - 1
	m.T0[nd].(func(*base.Module, int32, int32, int32))(m, cb, 8628209, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ne = Fn6420(m, l0, l1, -3-ca)
	a = m.M
	b = m.StepsLeft
	if ne == 0 {
		goto bp
	}
	if ca != 0 {
		goto bq
	}
	fI = 8622712
br:
	if ca != 0 {
		goto bs
	}
	fJ = 3
bt:
	nf = *(*int32)(unsafe.Add(a, uint32(cb)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	m.StepsLeft = b - 1
	m.T0[ng].(func(*base.Module, int32, int32, int32))(m, cb, fI, fJ)
	a = m.M
	b = m.StepsLeft
	goto b
av:
	na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	m.StepsLeft = b - 1
	m.T0[nb].(func(*base.Module, int32, int32, int32))(m, l0+20, 8611998, 9)
	a = m.M
	b = m.StepsLeft
	goto b
az:
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	m.StepsLeft = b - 1
	m.T0[m9].(func(*base.Module, int32, int32, int32))(m, l0+20, 8460158, 5)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m.StepsLeft = b - 1
	m.T0[m7].(func(*base.Module, int32, int32, int32))(m, l0+20, 8611987, 10)
	a = m.M
	b = m.StepsLeft
	goto b
ax:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	if m3 != 0 {
		goto p
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.StepsLeft = b - 1
	m.T0[m5].(func(*base.Module, int32, int32, int32))(m, l0+20, 8622909, 7)
	a = m.M
	b = m.StepsLeft
	goto b
X:
	b9 = l0 + 20
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m.StepsLeft = b - 1
	m.T0[mZ].(func(*base.Module, int32, int32, int32))(m, b9, 8628693, 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m0 = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if m0 == 0 {
		goto bu
	}
	fH = 1
	m1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m.StepsLeft = b - 1
	m.T0[m2].(func(*base.Module, int32, int32, int32))(m, b9, 8623502, fH)
	a = m.M
	b = m.StepsLeft
	f = fH
	goto a
ai:
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(mR)+48))
	if b5 != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(kw)+48))
	if bT != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.StepsLeft = b - 1
	m.T0[kv].(func(*base.Module, int32, int32, int32))(m, l0+20, 8539699, 2)
	a = m.M
	b = m.StepsLeft
	goto b
au:
	m.StepsLeft = b - 1
	kr = Fn6420(m, l0, l1, -3)
	a = m.M
	b = m.StepsLeft
	if kr == 0 {
		goto bz
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	m.StepsLeft = b - 1
	m.T0[kt].(func(*base.Module, int32, int32, int32))(m, l0+20, 8612021, 5)
	a = m.M
	b = m.StepsLeft
	goto b
at:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(kc+20)))
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ke)+52))
	if aD != 0 {
		goto bA
	}
	er = 0
bB:
	es = *(*int32)(unsafe.Add(a, uint32(kd+(l1-er)<<2)))
	kg = *(*int32)(unsafe.Add(a, uint32(es)+8))
	et = 3
	kh = *(*int32)(unsafe.Add(a, uint32(es)+4))
	bS = kg + (-2-bR)<<(uint(et)%32) + kh<<(uint(et)%32)
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+5)))
	if ki != 0 {
		goto bC
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if aD != 0 {
		goto bD
	}
	ev = 0
bE:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+4)))
	m.StepsLeft = b - 1
	ko = Fn6417(m, l0, ev+kl, kn)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		f = 0
		goto a
	}
bF:
	if bR != 0 {
		goto bG
	}
	ew = 8623024
bH:
	if bR != 0 {
		goto bI
	}
	ex = 2
bJ:
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	m.StepsLeft = b - 1
	m.T0[kq].(func(*base.Module, int32, int32, int32))(m, l0+20, ew, ex)
	a = m.M
	b = m.StepsLeft
	goto b
ah:
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	m.StepsLeft = b - 1
	m.T0[kb].(func(*base.Module, int32, int32, int32))(m, l0+20, 8535926, 11)
	a = m.M
	b = m.StepsLeft
	goto b
af:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	m.StepsLeft = b - 1
	m.T0[j9].(func(*base.Module, int32, int32, int32))(m, l0+20, 8424393, 10)
	a = m.M
	b = m.StepsLeft
	goto b
ae:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.StepsLeft = b - 1
	m.T0[j7].(func(*base.Module, int32, int32, int32))(m, l0+20, 8443122, 4)
	a = m.M
	b = m.StepsLeft
	goto b
P:
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.StepsLeft = b - 1
	m.T0[j5].(func(*base.Module, int32, int32, int32))(m, l0+20, 8529440, 9)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 14 < uint32(eq) {
		goto q
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(n)+112))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[22])))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+eq<<2)+2592))
	m.StepsLeft = b - 1
	Fn6444(m, l0, j3)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	em = 1
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(jY+48)))
	en = *(*int32)(unsafe.Add(a, uint32(l1+em)))
	if bP != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
T:
	switch v - 5 {
	case 0:
		F = 0
		goto f
	case 1:
		goto bM
	case 2:
		goto bN
	case 3:
		goto bO
	case 4:
		goto bP
	default:
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+1))
	F = jX
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	m.StepsLeft = b - 1
	Fn5445(m, l0+20, 8533049, e)
	a = m.M
	b = m.StepsLeft
	goto b
R:
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	m.StepsLeft = b - 1
	m.T0[jT].(func(*base.Module, int32, int32, int32))(m, l0+20, 8505038, 5)
	a = m.M
	b = m.StepsLeft
	goto b
S:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	m.StepsLeft = b - 1
	m.T0[jR].(func(*base.Module, int32, int32, int32))(m, l0+20, 8500503, 4)
	a = m.M
	b = m.StepsLeft
	goto b
Q:
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	m.StepsLeft = b - 1
	m.T0[jP].(func(*base.Module, int32, int32, int32))(m, l0+20, 8480040, 4)
	a = m.M
	b = m.StepsLeft
	goto b
an:
	bO = l0 + 20
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	m.StepsLeft = b - 1
	m.T0[jK].(func(*base.Module, int32, int32, int32))(m, bO, 8539789, 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jL = Fn6420(m, l0, l1, -2)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		goto bQ
	}
	el = 1
	jM = *(*int32)(unsafe.Add(a, uint32(bO)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	m.StepsLeft = b - 1
	m.T0[jN].(func(*base.Module, int32, int32, int32))(m, bO, 8539784, el)
	a = m.M
	b = m.StepsLeft
	f = el
	goto a
ak:
	eg = v & 254
	if eg == 84 {
		goto bR
	}
bS:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(jp+20)))
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(jr)+52))
	if aC != 0 {
		goto bT
	}
	eh = 0
bU:
	ei = *(*int32)(unsafe.Add(a, uint32(jq+(l1-eh)<<2)))
	jt = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	bM = jt + ju<<3 - 16
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+5)))
	if jv != 0 {
		goto bV
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bM)))
	if aC != 0 {
		goto bW
	}
	ek = 0
bX:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	m.StepsLeft = b - 1
	jB = Fn6417(m, l0, ek+jy, jA)
	a = m.M
	b = m.StepsLeft
	if jB == 0 {
		f = 0
		goto a
	}
bY:
	bN = 1
	Z = l0 + 20
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.StepsLeft = b - 1
	m.T0[jD].(func(*base.Module, int32, int32, int32))(m, Z, 8539854, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jE = Fn6420(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	if jE == 0 {
		goto bZ
	}
	jF = *(*int32)(unsafe.Add(a, uint32(Z)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	m.StepsLeft = b - 1
	m.T0[jG].(func(*base.Module, int32, int32, int32))(m, Z, 8539784, 1)
	a = m.M
	b = m.StepsLeft
	if eg != 84 {
		f = bN
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(Z)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	m.StepsLeft = b - 1
	m.T0[jI].(func(*base.Module, int32, int32, int32))(m, Z, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	f = bN
	goto a
al:
	bK = 0
	m.StepsLeft = b - 1
	jh = Fn6420(m, l0, l1, -3)
	a = m.M
	b = m.StepsLeft
	if jh == bK {
		f = bK
		goto a
	}
	bL = l0 + 20
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	m.StepsLeft = b - 1
	m.T0[jj].(func(*base.Module, int32, int32, int32))(m, bL, 8539854, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jk = Fn6420(m, l0, l1, -2)
	a = m.M
	b = m.StepsLeft
	if jk == 0 {
		f = bK
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bL)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	m.StepsLeft = b - 1
	m.T0[jm].(func(*base.Module, int32, int32, int32))(m, bL, 8539784, 1)
	a = m.M
	b = m.StepsLeft
	goto b
am:
	d9 = 1
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(i7+48)))
	ea = *(*int32)(unsafe.Add(a, uint32(l1+d9)))
	if bH != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(iu+48)))
	if bx == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1+1)))
	iv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(iv) <= uint32(dQ) {
		goto m
	}
	dR = bx + 8
	if dR != 0 {
		goto b2
	}
	by = 4
b3:
	if by != 0 {
		goto b4
	}
	dS = 4
b5:
	iw = *(*int32)(unsafe.Add(a, uint32(dQ<<2+dS)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + 24
	ix = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ix
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = iw & -8
	dT = v & 254
	if dT == 82 {
		goto b6
	}
b7:
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(iA+20)))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(iC)+52))
	if aw != 0 {
		goto b8
	}
	dU = 0
b9:
	dV = *(*int32)(unsafe.Add(a, uint32(iB+(l1-dU)<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	bz = iE + iF<<3 - 8
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+5)))
	if iG != 0 {
		goto ca
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if aw != 0 {
		goto cb
	}
	dX = 0
cc:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	m.StepsLeft = b - 1
	iM = Fn6417(m, l0, dX+iJ, iL)
	a = m.M
	b = m.StepsLeft
	if iM == 0 {
		bG = 0
		goto r
	}
cd:
	s = l0 + 20
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dY&64 != 0 {
		goto ce
	}
	ay = iN
cf:
	az = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if dY&1024 != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	iW = Fn5130(m, ay, az)
	a = m.M
	b = m.StepsLeft
	Y = iW
g:
	aB = Y
i:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if aB != 0 {
		goto ch
	}
	d7 = 1
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32, int32, int32))(m, s, 8539854, d7)
	a = m.M
	b = m.StepsLeft
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn5449(m, s, i0, 39)
	a = m.M
	b = m.StepsLeft
	i1 = *(*int32)(unsafe.Add(a, uint32(s)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	m.StepsLeft = b - 1
	m.T0[i2].(func(*base.Module, int32, int32, int32))(m, s, 8539784, d7)
	a = m.M
	b = m.StepsLeft
ci:
	d8 = 1
	if dT != 82 {
		bG = d8
		goto r
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(s)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	m.StepsLeft = b - 1
	m.T0[i4].(func(*base.Module, int32, int32, int32))(m, s, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	bG = d8
r:
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i6
	f = bG
	goto a
aD:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dC = Fn6875(m, au, l1)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto cj
	}
	dG = dC
ck:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	V = dG
	W = ih
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	switch ii - 9 {
	case 0, 3:
		goto cm
	default:
	case 4:
		bu = W
		goto s
	}
	ij = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ij == 0 {
		bu = W
		goto s
	}
cm:
	if W == 0 {
		goto cn
	}
	bu = W - 1
s:
	ik = *(*int32)(unsafe.Add(a, uint32(V)+12))
	V = ik
	W = bu
	goto cl
aC:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	ib = Fn5670(m, ia, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6444(m, l0, ib)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+40)))
	if hF&8 != 0 {
		goto co
	}
	c0 = m.G0
	ai = c0 + -64
	m.G0 = ai
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+48))
	if aW == 0 {
		goto t
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c1)+52))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(hM)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(hN) <= uint32(c2) {
		goto t
	}
	c3 = aW + 8
	if c3 != 0 {
		goto cp
	}
	aX = 4
cq:
	if aX != 0 {
		goto cr
	}
	c4 = 4
cs:
	hO = *(*int32)(unsafe.Add(a, uint32(c2<<2+c4)))
	aY = hO & -8
	m.StepsLeft = b - 1
	d = Fn5667(m, c0+-56, aY)
	a = m.M
	b = m.StepsLeft
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if hP == 0 {
		goto ct
	}
cu:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(hU) <= uint32(hT) {
		goto cv
	}
cw:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if c5 == hW {
		goto u
	}
	w = c5
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w&65535 == cZ {
		goto cy
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if ak&7 == 0 {
		goto j
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(ak&1 == c7)|base.B2i32(uint32(c8) <= uint32(w)) == c7 {
		goto cz
	}
cA:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(h0+w<<2)))
	if c9&1 != 0 {
		goto cB
	}
	da = 0
	if base.B2i32(ak&2 == da)|(base.B2i32(ak&8 == da)|base.B2i32(uint32(c9) < 4))&base.B2i32(uint32(w) < uint32(c8)) != 0 {
		goto j
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h2 + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if T&16 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if l == x {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if T&7 == 0 {
		goto cC
	}
	dc = T & 1
	U = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&2 == 0 {
		goto cD
	}
	do = T & 8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dc != 0 {
		goto cE
	}
	if do != 0 {
		goto cF
	}
	bl = l
	bm = D + l<<2
	as = a9
	at = U
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 3 < uint32(dz) {
		goto d
	}
	if dz&1 != 0 {
		goto cH
	}
	if uint32(bl) < uint32(al) {
		bn = as
		bo = at
		goto v
	}
	dB = as + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dB
	bn = dB
	bo = at
v:
	bp = bl + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bp
	if bp != x {
		bl = bp
		bm = bm + 4
		as = bn
		at = bo
		goto cG
	}
d:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(h6) <= uint32(bq) {
		goto u
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bq != h7 {
		w = bq
		goto cx
	}
u:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596685
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(hu+48)))
	if aS == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1+1)))
	hv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(hv) <= uint32(cV) {
		goto n
	}
	cW = aS + 8
	if cW != 0 {
		goto cI
	}
	aT = 4
cJ:
	if aT != 0 {
		goto cK
	}
	cX = 4
cL:
	hw = *(*int32)(unsafe.Add(a, uint32(cV<<2+cX)))
	aU = hw & -8
	hx = *(*int32)(unsafe.Add(a, uint32(n)+112))
	cY = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[22])))
	hy = *(*int32)(unsafe.Add(a, uint32(cY)+436))
	if aU == hy {
		goto cM
	}
	aV = l0 + 20
	hB = *(*int32)(unsafe.Add(a, uint32(cY)+420))
	if aU == hB {
		goto cN
	}
	m.StepsLeft = b - 1
	Fn5448(m, aV, n, aU)
	a = m.M
	b = m.StepsLeft
	goto b
aE:
	cQ = l0 + 20
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.StepsLeft = b - 1
	m.T0[ho].(func(*base.Module, int32, int32, int32))(m, cQ, 8628618, 8)
	a = m.M
	b = m.StepsLeft
	cR = 1
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(hp+48)))
	cS = *(*int32)(unsafe.Add(a, uint32(l1+cR)))
	if aQ != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	Fn6444(m, l0, hr&-8)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.StepsLeft = b - 1
	m.T0[ht].(func(*base.Module, int32, int32, int32))(m, cQ, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	f = cR
	goto a
cR:
	cT = aQ + 8
	if cT != 0 {
		goto cS
	}
	aR = 4
cT:
	if aR != 0 {
		goto cU
	}
	cU = 4
cV:
	hr = *(*int32)(unsafe.Add(a, uint32(cS<<2+cU)))
	goto cQ
cO:
	hq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(cS) < uint32(hq) {
		goto cR
	}
	goto cP
cS:
	aR = cT
	goto cT
cU:
	cU = aR
	goto cV
cI:
	aT = cW
	goto cJ
cK:
	cX = aT
	goto cL
cM:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.StepsLeft = b - 1
	m.T0[hA].(func(*base.Module, int32, int32, int32))(m, l0+20, 8443122, 4)
	a = m.M
	b = m.StepsLeft
	goto b
cN:
	hC = *(*int32)(unsafe.Add(a, uint32(aV)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	m.StepsLeft = b - 1
	m.T0[hD].(func(*base.Module, int32, int32, int32))(m, aV, 8424393, 10)
	a = m.M
	b = m.StepsLeft
	goto b
co:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	m.StepsLeft = b - 1
	S = Fn6419(m, n, cZ, e+24)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if S != 0 {
		goto cW
	}
	if B == 0 {
		f = S
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	f = S
	goto a
cW:
	ah = l0 + 20
	if B == 0 {
		hJ = *(*int32)(unsafe.Add(a, uint32(ah)))
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
		m.StepsLeft = b - 1
		m.T0[hK].(func(*base.Module, int32, int32, int32))(m, ah, 8597786, 20)
		a = m.M
		b = m.StepsLeft
		f = S
		goto a
	}
	m.StepsLeft = b - 1
	hG = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	hH = *(*int32)(unsafe.Add(a, uint32(ah)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	m.StepsLeft = b - 1
	m.T0[hI].(func(*base.Module, int32, int32, int32))(m, ah, B, hG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	f = S
	goto a
w:
	m.G0 = ai - -64
	if br == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn6444(m, l0, br)
	a = m.M
	b = m.StepsLeft
	goto b
cY:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = 0
	m.StepsLeft = b - 1
	h9 = Fn6707(m, h8, 25495920, 24, ai)
	a = m.M
	b = m.StepsLeft
	br = h9
	goto w
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	aX = c3
	goto cq
cr:
	c4 = aX
	goto cs
ct:
	aj = *(*int32)(unsafe.Add(a, uint32(aY)))
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+12)))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+14)))
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aj + 24
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 8589934592
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(aZ)
	hS = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(hS)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hR
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	m.StepsLeft = b - 1
	Fn2594(m, d)
	a = m.M
	b = m.StepsLeft
	goto cu
cv:
	hV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hV
	goto cw
cy:
	hX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(hX+w<<2)))
	if uint32(c6) < 4 {
		goto cY
	}
	br = c6 & -4
	goto w
cz:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	hZ = hY + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(hZ)
	goto cA
cB:
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h1 + 1
	goto j
cC:
	db = l
	a0 = D + l<<2
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 3 < uint32(h3) {
		goto d
	}
	a1 = db + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a1
	if a1 != x {
		db = a1
		a0 = a0 + 4
		goto cZ
	}
	goto d
cD:
	if dc != 0 {
		goto c0
	}
	dk = l
	a6 = D + l<<2
	a7 = U
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 3 < uint32(dl) {
		goto d
	}
	if dl&1 != 0 {
		goto c2
	}
	dn = a7
c3:
	a8 = dk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8
	if a8 != x {
		dk = a8
		a6 = a6 + 4
		a7 = dn
		goto c1
	}
	goto d
c0:
	a2 = l
	am = D + l<<2
	a3 = U
	a4 = dd
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	if 3 < uint32(de) {
		goto d
	}
	if uint32(a2) < uint32(al) {
		goto c5
	}
	dg = a4
	dh = de
c6:
	if dh&1 != 0 {
		goto c7
	}
	dj = a3
c8:
	a5 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a5
	if a5 != x {
		a2 = a5
		am = am + 4
		a3 = dj
		a4 = dg
		goto c4
	}
	goto d
c5:
	df = a4 + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(df)
	h4 = *(*int32)(unsafe.Add(a, uint32(am)))
	dg = df
	dh = h4
	goto c6
c7:
	di = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = di
	dj = di
	goto c8
c2:
	dm = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dm
	dn = dm
	goto c3
cE:
	ba = l
	an = D + l<<2
	ao = a9
	ap = U
	bb = dd
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 3 < uint32(dp) {
		goto d
	}
	dq = base.B2i32(uint32(al) <= uint32(ba))
	if dq == 0 {
		goto da
	}
	ds = bb
	bc = dp
db:
	if bc&1 != 0 {
		goto dc
	}
	du = 0
	if base.B2i32(dq == du)&(base.B2i32(do == du)|base.B2i32(uint32(bc) < 4)) != 0 {
		bd = ao
		be = ap
		goto x
	}
	dv = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dv
	bd = dv
	be = ap
x:
	bf = ba + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bf
	if bf != x {
		ba = bf
		an = an + 4
		ao = bd
		ap = be
		bb = ds
		goto c9
	}
	goto d
da:
	dr = bb + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(dr)
	h5 = *(*int32)(unsafe.Add(a, uint32(an)))
	ds = dr
	bc = h5
	goto db
dc:
	dt = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dt
	bd = ao
	be = dt
	goto x
cF:
	bg = l
	bh = D + l<<2
	aq = a9
	ar = U
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 3 < uint32(dw) {
		goto d
	}
	if dw&1 != 0 {
		goto de
	}
	if uint32(bg) < uint32(al) {
		bi = aq
		bj = ar
		goto y
	}
	dy = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dy
	bi = dy
	bj = ar
y:
	bk = bg + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk
	if bk != x {
		bg = bk
		bh = bh + 4
		aq = bi
		ar = bj
		goto dd
	}
	goto d
de:
	dx = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dx
	bi = aq
	bj = dx
	goto y
cH:
	dA = at + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dA
	bn = as
	bo = dA
	goto v
cX:
	f = 0
	goto a
df:
	m.StepsLeft = b - 1
	Fn6444(m, l0, dP)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	if dO&7 != 0 {
		goto dg
	}
	dP = dO
dh:
	goto df
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	bs = *(*int32)(unsafe.Add(a, uint32(au)+48))
	if bs == 0 {
		goto A
	}
	ic = *(*int32)(unsafe.Add(a, uint32(au)+52))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(id)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(ie) <= uint32(dD) {
		goto A
	}
	dE = bs + 8
	if dE != 0 {
		goto di
	}
	bt = 4
dj:
	if bt != 0 {
		goto dk
	}
	dF = 4
dl:
	ig = *(*int32)(unsafe.Add(a, uint32(dD<<2+dF)))
	dG = ig & -8
	goto ck
di:
	bt = dE
	goto dj
dk:
	dF = bt
	goto dl
cn:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+2))
	dH = int32(uint32(il) >> 8)
	dI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	im = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	in = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	E = in
	X = im & 15
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = 1
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	dL = X + dJ
	av = E + X<<2
	bv = E + X<<(uint(dJ)%32) + 34
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dK&8 == 0 {
		goto dn
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	if dH == ip {
		goto z
	}
do:
	dM = 1
	dN = dL - dM
	if uint32(dM) < uint32(dN) {
		dL = dN
		av = av - 4
		bv = bv - 2
		goto dm
	}
	bw = 0
	if dK&16 == bw {
		E = bw
		X = bw
		goto B
	}
	iq = *(*int32)(unsafe.Add(a, uint32(E)+36))
	E = iq
	X = 8
	goto B
dn:
	io = *(*int32)(unsafe.Add(a, uint32(av+40)))
	if int32(uint32(io)>>8) != dH {
		goto do
	}
	goto z
dg:
	ir = *(*int32)(unsafe.Add(a, uint32(au&-1048576)+4))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[22])))
	it = *(*int32)(unsafe.Add(a, uint32(is)+448))
	dP = it
	goto dh
b2:
	by = dR
	goto b3
b4:
	dS = by
	goto b5
b6:
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	m.StepsLeft = b - 1
	m.T0[iz].(func(*base.Module, int32, int32, int32))(m, l0+20, 8628618, 8)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	iD = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dU = iD + 33
	goto b9
ca:
	dW = 20
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	m.StepsLeft = b - 1
	m.T0[iI].(func(*base.Module, int32, int32, int32))(m, l0+dW, 8597786, dW)
	a = m.M
	b = m.StepsLeft
	goto cd
cb:
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dX = iK + 33
	goto cc
ce:
	ay = ax + 8
	goto cf
cg:
	if az == 0 {
		goto dp
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bA = dZ & 255
	bB = 0
	if bB <= dZ {
		goto dq
	}
	bC = 6
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(bC)%32)))+uint32(_consts[28]))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA&63|iP<<(uint(bC)%32))+uint32(_consts[29]))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ*bC)+uint32(_consts[30]))))
	if iR&2 == 0 {
		Y = bB
		goto g
	}
dr:
	d0 = 1
	if az == d0 {
		Y = d0
		goto g
	}
	d1 = 1
	bD = ay + d1
	d2 = az - d1
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	bE = d3 & 255
	if 0 <= d3 {
		goto dt
	}
	aA = 6
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(aA)%32)))+uint32(_consts[28]))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(bE&63|iT<<(uint(aA)%32))+uint32(_consts[29]))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU*aA)+uint32(_consts[30]))))
	if iV&aA != 0 {
		goto C
	}
	aB = 0
	goto i
dp:
	aB = 0
	goto i
dq:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[31]))))
	if iO != 0 {
		goto dr
	}
	Y = bB
	goto g
du:
	Y = bF
	goto g
C:
	bF = 1
	d4 = d2 - bF
	if d4 != 0 {
		bD = bD + bF
		d2 = d4
		goto ds
	}
	goto du
dt:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[32]))))
	if iS != 0 {
		goto C
	}
	aB = 0
	goto i
ch:
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32, int32, int32))(m, s, 8582255, 1)
	a = m.M
	b = m.StepsLeft
	iY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e + 47
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn5444(m, e+24, iZ, iY)
	a = m.M
	b = m.StepsLeft
	goto ci
dv:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ja = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i9 & -8
	ed = 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bJ + ed
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ja
	ee = l0 + 20
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	m.StepsLeft = b - 1
	m.T0[jc].(func(*base.Module, int32, int32, int32))(m, ee, 8579872, 6)
	a = m.M
	b = m.StepsLeft
	jd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ee
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e + 47
	je = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn5444(m, e+ed, je, jd)
	a = m.M
	b = m.StepsLeft
	jf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
	f = d9
	goto a
dw:
	eb = bH + 8
	if eb != 0 {
		goto dx
	}
	bI = 4
dy:
	if bI != 0 {
		goto dz
	}
	ec = 4
dA:
	i9 = *(*int32)(unsafe.Add(a, uint32(ea<<2+ec)))
	goto dv
b0:
	i8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(ea) < uint32(i8) {
		goto dw
	}
	goto b1
dx:
	bI = eb
	goto dy
dz:
	ec = bI
	goto dA
bR:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	m.StepsLeft = b - 1
	m.T0[jo].(func(*base.Module, int32, int32, int32))(m, l0+20, 8628618, 8)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	js = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eh = js + 33
	goto bU
bV:
	ej = 20
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	m.StepsLeft = b - 1
	m.T0[jx].(func(*base.Module, int32, int32, int32))(m, l0+ej, 8597786, ej)
	a = m.M
	b = m.StepsLeft
	goto bY
bW:
	jz = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ek = jz + 33
	goto bX
bZ:
	f = 0
	goto a
bQ:
	f = 0
	goto a
bN:
	jW = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	F = jW
	goto f
bP:
	jV = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = int32(uint32(jV) >> 8)
	goto f
bO:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	F = jU
	goto f
bM:
	F = 1
	goto f
dB:
	m.StepsLeft = b - 1
	Fn5449(m, l0+20, j0&-8, 34)
	a = m.M
	b = m.StepsLeft
	f = em
	goto a
dC:
	eo = bP + 8
	if eo != 0 {
		goto dD
	}
	bQ = 4
dE:
	if bQ != 0 {
		goto dF
	}
	ep = 4
dG:
	j0 = *(*int32)(unsafe.Add(a, uint32(en<<2+ep)))
	goto dB
bK:
	jZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(en) < uint32(jZ) {
		goto dC
	}
	goto bL
dD:
	bQ = eo
	goto dE
dF:
	ep = bQ
	goto dG
bA:
	kf = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	er = kf + 33
	goto bB
bC:
	eu = 20
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	m.StepsLeft = b - 1
	m.T0[kk].(func(*base.Module, int32, int32, int32))(m, l0+eu, 8597786, eu)
	a = m.M
	b = m.StepsLeft
	goto bF
bD:
	km = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ev = km + 33
	goto bE
bG:
	ew = 8612021
	goto bH
bI:
	ex = 5
	goto bJ
bz:
	f = 0
	goto a
dH:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	kz = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = 24
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = e + bW
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ky & -8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bV + 12
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kz
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	kA = m.G0
	c = kA - 144
	m.G0 = c
	bX = k + bW
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bX
	eB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = eB
	r = e + 32
	kB = *(*int32)(unsafe.Add(a, uint32(r)))
	eC = *(*int32)(unsafe.Add(a, uint32(kB+bW)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eC
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c + 132
	if eC == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	eD = Fn5549(m, k, c+140)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eD
	kC = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = kC
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25954168
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k | 1
	kD = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(kD)
	aE = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	aa = eE + 2
	if uint32(aa) <= 1073741822 {
		goto dJ
	}
dK:
	if k != 0 {
		goto dL
	}
dM:
	g = 0
c:
	mK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	switch mK - 1 {
	case 0:
		goto dN
	case 1:
		goto dO
	default:
	}
k:
	mL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	mM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(c)+132))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aH = g
	fC = mO
	fD = mN
dP:
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC
	m.G0 = c + 144
	if aH != 0 {
		goto dQ
	}
dR:
	mP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mQ
	f = base.B2i32(aH != 0)
	goto a
dS:
	ez = bT + 8
	if ez != 0 {
		goto dT
	}
	bU = 4
dU:
	if bU != 0 {
		goto dV
	}
	eA = 4
dW:
	ky = *(*int32)(unsafe.Add(a, uint32(ey<<2+eA)))
	goto dH
bx:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+1))
	kx = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(ey) < uint32(kx) {
		goto dS
	}
	goto by
dT:
	bU = ez
	goto dU
dV:
	eA = bU
	goto dW
dI:
	aH = 0
	fC = eB
	fD = bX
	goto dP
dX:
	if aa != 0 {
		goto dY
	}
dZ:
	eG = 8
	j = c + eG
	if uint32(bY) < uint32(aa) {
		goto d0
	}
	bZ = bY
d1:
	if 81 <= uint32(bZ) {
		goto d2
	}
	eJ = aE
	eK = eG
d3:
	kJ = 47
	*(*uint8)(unsafe.Add(a, uint32(eJ+eK))) = uint8(kJ)
d4:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kL + eL
	h = 0
	i = c + 4
	t = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b0 = c + 8
	kM = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if kM != eL {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(t)))
	if eM&1024 != 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	kT = Fn5134(m, i)
	a = m.M
	b = m.StepsLeft
	if kT != 0 {
		goto D
	}
	u = 0
e:
	if u == 0 {
		g = h
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if k4 == 1 {
		goto d6
	}
	k6 = 47
	*(*uint16)(unsafe.Add(a, uint32(eZ+eY<<1))) = uint16(k6)
d7:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = k7 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	k8 = *(*int32)(unsafe.Add(a, uint32(r)))
	ga = *(*int64)(unsafe.Add(a, uint32(k8+32)))
	if base.B2i32(ga&64 == 0) == 0 {
		goto d8
	}
	H = G
	cn = ga
d9:
	if base.B2i32(cn&2 == 0) == 0 {
		goto ea
	}
	I = H
	co = cn
eb:
	if base.B2i32(co&1 == 0) == 0 {
		goto ec
	}
	J = I
	cp = co
ed:
	if base.B2i32(cp&4 == 0) == 0 {
		goto ee
	}
	K = J
	cq = cp
ef:
	if base.B2i32(cq&32 == 0) == 0 {
		goto eg
	}
	L = K
	cr = cq
eh:
	if base.B2i32(cr&16 == 0) == 0 {
		goto ei
	}
	N = L
	cs = cr
ej:
	if cs&128 == 0 {
		goto ek
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if mg == 1 {
		goto el
	}
	if N == fo {
		goto em
	}
	fq = N
en:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mo = 118
	*(*uint16)(unsafe.Add(a, uint32(mn+fq<<1))) = uint16(mo)
eo:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fr = mp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fr
	mq = *(*int32)(unsafe.Add(a, uint32(r)))
	oF = *(*int64)(unsafe.Add(a, uint32(mq+32)))
	O = fr
	gb = oF
ep:
	if base.B2i32(gb&8 == 0) == 0 {
		goto eq
	}
	b4 = O
er:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if fw == b4 {
		goto es
	}
	if 1073741823 <= uint32(b4-fw) {
		goto et
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if mH == 1 {
		goto eu
	}
	m.StepsLeft = b - 1
	mJ = Fn5138(m, c+4, fy, 0)
	a = m.M
	b = m.StepsLeft
	g = mJ
	goto c
dJ:
	bY = eE + 10
	kE = base.B2i32(uint32(bY) < uint32(aa))
	if kE == 0 {
		goto dX
	}
	goto dK
dL:
	kF = *(*int32)(unsafe.Add(a, uint32(k)+160))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = kF + eF
	m.StepsLeft = b - 1
	Fn1069(m, k, 129, 0)
	a = m.M
	b = m.StepsLeft
	kG = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = kG - eF
	goto dM
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aa
	goto dZ
ev:
	kK = 47
	*(*uint16)(unsafe.Add(a, uint32(eI+eH<<1))) = uint16(kK)
	goto d4
d0:
	bZ = 0
	goto d1
d2:
	m.StepsLeft = b - 1
	kH = Fn1105(m, j, bZ-8)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto ew
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if kI != 1 {
		goto ev
	}
	eJ = eI
	eK = eH
	goto d3
ew:
	g = 0
	goto c
D:
	kU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if eQ&64 != 0 {
		goto ex
	}
	aF = kU
ey:
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eQ&1024 != 0 {
		goto ez
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(kZ) < uint32(p+y) {
		goto eA
	}
	eW = y
eB:
	eX = p << 1
	if eX != 0 {
		goto eC
	}
eD:
	k3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k3 + p
eE:
	u = 1
	goto e
d5:
	kN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(kO) < uint32(eN+ab) {
		goto eF
	}
	eO = eN
eG:
	if ab != 0 {
		goto eH
	}
eI:
	kS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = kS + ab
	u = 1
	goto e
eF:
	m.StepsLeft = b - 1
	kP = Fn1105(m, b0, ab)
	a = m.M
	b = m.StepsLeft
	if kP != 0 {
		kQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
		eO = kQ
		goto eG
	}
	u = 0
	goto e
eH:
	kR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eM&64 != 0 {
		goto eJ
	}
	eP = kN
eK:
	base.MemoryCopy(m, kR+eO, eP, ab)
	goto eI
eJ:
	eP = t + 8
	goto eK
ex:
	aF = t + 8
	goto ey
eL:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	kV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(kV-y) < uint32(p) {
		goto eM
	}
	eR = y
eN:
	b1 = eR + p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b1
	if uint32(b1) < uint32(y) {
		goto eL
	}
	if aF != 0 {
		goto eO
	}
	aG = 1
eP:
	eS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eS != 0 {
		goto eQ
	}
	eT = 2
eR:
	eU = y<<1 + eT
	if uint32(p) <= 15 {
		goto eS
	}
	m.StepsLeft = b - 1
	Fn315(m, aG, p, eU, b1-y)
	a = m.M
	b = m.StepsLeft
	u = 1
	goto e
eM:
	m.StepsLeft = b - 1
	kW = Fn1106(m, b0, p)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		kX = *(*int32)(unsafe.Add(a, uint32(i)+16))
		eR = kX
		goto eN
	}
	u = 0
	goto e
eO:
	aG = aF
	goto eP
eQ:
	eT = eS
	goto eR
eS:
	if p == 0 {
		goto eT
	}
	b2 = eU
	b3 = aG
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(kY)
	eV = b3 + 1
	if uint32(eV) < uint32(aG+p) {
		b2 = b2 + 2
		b3 = eV
		goto eU
	}
	goto eE
eT:
	u = 1
	goto e
eA:
	m.StepsLeft = b - 1
	k0 = Fn1106(m, b0, p)
	a = m.M
	b = m.StepsLeft
	if k0 != 0 {
		k1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
		eW = k1
		goto eB
	}
	u = 0
	goto e
eC:
	k2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, k2+eW<<1, aF, eX)
	goto eD
d6:
	k5 = 47
	*(*uint8)(unsafe.Add(a, uint32(eY+eZ))) = uint8(k5)
	goto d7
d8:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if k9 == 1 {
		goto eV
	}
	if G == e0 {
		goto eW
	}
	e2 = G
eX:
	lg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lh = 100
	*(*uint16)(unsafe.Add(a, uint32(lg+e2<<1))) = uint16(lh)
eY:
	li = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e3 = li + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e3
	lj = *(*int32)(unsafe.Add(a, uint32(r)))
	oz = *(*int64)(unsafe.Add(a, uint32(lj+32)))
	H = e3
	cn = oz
	goto d9
eV:
	if G == e0 {
		goto eZ
	}
	e1 = G
e0:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ld = 100
	*(*uint8)(unsafe.Add(a, uint32(e1+lc))) = uint8(ld)
	goto eY
eZ:
	m.StepsLeft = b - 1
	la = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if la == 0 {
		g = h
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e1 = lb
	goto e0
eW:
	m.StepsLeft = b - 1
	le = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if le == 0 {
		g = h
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e2 = lf
	goto eX
ea:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if lk == 1 {
		goto e1
	}
	if H == e4 {
		goto e2
	}
	e6 = H
e3:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ls = 103
	*(*uint16)(unsafe.Add(a, uint32(lr+e6<<1))) = uint16(ls)
e4:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e7 = lt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e7
	lu = *(*int32)(unsafe.Add(a, uint32(r)))
	oA = *(*int64)(unsafe.Add(a, uint32(lu+32)))
	I = e7
	co = oA
	goto eb
e1:
	if H == e4 {
		goto e5
	}
	e5 = H
e6:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lo = 103
	*(*uint8)(unsafe.Add(a, uint32(e5+ln))) = uint8(lo)
	goto e4
e5:
	m.StepsLeft = b - 1
	ll = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if ll == 0 {
		g = h
		goto c
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e5 = lm
	goto e6
e2:
	m.StepsLeft = b - 1
	lp = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if lp == 0 {
		g = h
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e6 = lq
	goto e3
ec:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if lv == 1 {
		goto e7
	}
	if I == e8 {
		goto e8
	}
	fa = I
e9:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lD = 105
	*(*uint16)(unsafe.Add(a, uint32(lC+fa<<1))) = uint16(lD)
fa:
	lE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fb = lE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fb
	lF = *(*int32)(unsafe.Add(a, uint32(r)))
	oB = *(*int64)(unsafe.Add(a, uint32(lF+32)))
	J = fb
	cp = oB
	goto ed
e7:
	if I == e8 {
		goto fb
	}
	e9 = I
fc:
	ly = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lz = 105
	*(*uint8)(unsafe.Add(a, uint32(e9+ly))) = uint8(lz)
	goto fa
fb:
	m.StepsLeft = b - 1
	lw = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if lw == 0 {
		g = h
		goto c
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e9 = lx
	goto fc
e8:
	m.StepsLeft = b - 1
	lA = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if lA == 0 {
		g = h
		goto c
	}
	lB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fa = lB
	goto e9
ee:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if lG == 1 {
		goto fd
	}
	if J == fc {
		goto fe
	}
	fe = J
ff:
	lN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lO = 109
	*(*uint16)(unsafe.Add(a, uint32(lN+fe<<1))) = uint16(lO)
fg:
	lP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ff = lP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ff
	lQ = *(*int32)(unsafe.Add(a, uint32(r)))
	oC = *(*int64)(unsafe.Add(a, uint32(lQ+32)))
	K = ff
	cq = oC
	goto ef
fd:
	if J == fc {
		goto fh
	}
	fd = J
fi:
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lK = 109
	*(*uint8)(unsafe.Add(a, uint32(fd+lJ))) = uint8(lK)
	goto fg
fh:
	m.StepsLeft = b - 1
	lH = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if lH == 0 {
		g = h
		goto c
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = lI
	goto fi
fe:
	m.StepsLeft = b - 1
	lL = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if lL == 0 {
		g = h
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fe = lM
	goto ff
eg:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if lR == 1 {
		goto fj
	}
	if K == fg {
		goto fk
	}
	fi = K
fl:
	lY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lZ = 115
	*(*uint16)(unsafe.Add(a, uint32(lY+fi<<1))) = uint16(lZ)
fm:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fj = l3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fj
	l4 = *(*int32)(unsafe.Add(a, uint32(r)))
	oD = *(*int64)(unsafe.Add(a, uint32(l4+32)))
	L = fj
	cr = oD
	goto eh
fj:
	if K == fg {
		goto fn
	}
	fh = K
fo:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lV = 115
	*(*uint8)(unsafe.Add(a, uint32(fh+lU))) = uint8(lV)
	goto fm
fn:
	m.StepsLeft = b - 1
	lS = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if lS == 0 {
		g = h
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fh = lT
	goto fo
fk:
	m.StepsLeft = b - 1
	lW = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if lW == 0 {
		g = h
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fi = lX
	goto fl
ei:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if l5 == 1 {
		goto fp
	}
	if L == fk {
		goto fq
	}
	fm = L
fr:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = 117
	*(*uint16)(unsafe.Add(a, uint32(mc+fm<<1))) = uint16(md)
fs:
	me = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fn = me + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fn
	mf = *(*int32)(unsafe.Add(a, uint32(r)))
	oE = *(*int64)(unsafe.Add(a, uint32(mf+32)))
	N = fn
	cs = oE
	goto ej
fp:
	if L == fk {
		goto ft
	}
	fl = L
fu:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l9 = 117
	*(*uint8)(unsafe.Add(a, uint32(fl+l8))) = uint8(l9)
	goto fs
ft:
	m.StepsLeft = b - 1
	l6 = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if l6 == 0 {
		g = h
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fl = l7
	goto fu
fq:
	m.StepsLeft = b - 1
	ma = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if ma == 0 {
		g = h
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fm = mb
	goto fr
ek:
	O = N
	gb = cs
	goto ep
el:
	if N == fo {
		goto fv
	}
	fp = N
fw:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mk = 118
	*(*uint8)(unsafe.Add(a, uint32(fp+mj))) = uint8(mk)
	goto eo
fv:
	m.StepsLeft = b - 1
	mh = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if mh == 0 {
		g = h
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fp = mi
	goto fw
em:
	m.StepsLeft = b - 1
	ml = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if ml == 0 {
		g = h
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fq = mm
	goto en
eq:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if mr == 1 {
		goto fx
	}
	if O == fs {
		goto fy
	}
	fu = O
fz:
	my = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mz = 121
	*(*uint16)(unsafe.Add(a, uint32(my+fu<<1))) = uint16(mz)
fA:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fv = mA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fv
	b4 = fv
	goto er
fx:
	if O == fs {
		goto fB
	}
	ft = O
fC:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mv = 121
	*(*uint8)(unsafe.Add(a, uint32(ft+mu))) = uint8(mv)
	goto fA
fB:
	m.StepsLeft = b - 1
	ms = Fn1105(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if ms == 0 {
		g = h
		goto c
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ft = mt
	goto fC
fy:
	m.StepsLeft = b - 1
	mw = Fn1106(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if mw == 0 {
		g = h
		goto c
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fu = mx
	goto fz
es:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+112))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[22])))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+448))
	g = mE
	goto c
et:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(ac)+160)) = mF + fx
	m.StepsLeft = b - 1
	Fn11038(m, ac, 129, 0, fx)
	a = m.M
	b = m.StepsLeft
	mG = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	*(*int32)(unsafe.Add(a, uint32(ac)+160)) = mG - 1
	g = h
	goto c
eu:
	m.StepsLeft = b - 1
	mI = Fn5137(m, c+4, fy, 0)
	a = m.M
	b = m.StepsLeft
	g = mI
	goto c
E:
	m.StepsLeft = b - 1
	Fn1062(m, fB)
	a = m.M
	b = m.StepsLeft
	goto k
dO:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fA == aE {
		goto k
	}
	fB = fA
	goto E
dN:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fz != aE {
		fB = fz
		goto E
	}
	goto k
dQ:
	m.StepsLeft = b - 1
	Fn6444(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	goto dR
fD:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mU = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	*(*int32)(unsafe.Add(a, uint32(b7)+52)) = e + 24
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(mT&-8) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b7 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	b8 = Fn6046(m, mV, e+32)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto fE
	}
fF:
	mW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	mX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mX
	f = base.B2i32(b8 != 0)
	goto a
fG:
	fF = b5 + 8
	if fF != 0 {
		goto fH
	}
	b6 = 4
fI:
	if b6 != 0 {
		goto fJ
	}
	fG = 4
fK:
	mT = *(*int32)(unsafe.Add(a, uint32(fE<<2+fG)))
	goto fD
bv:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+1))
	mS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(fE) < uint32(mS) {
		goto fG
	}
	goto bw
fH:
	b6 = fF
	goto fI
fJ:
	fG = b6
	goto fK
fE:
	m.StepsLeft = b - 1
	Fn6444(m, l0, b8)
	a = m.M
	b = m.StepsLeft
	goto fF
bu:
	f = 0
	goto a
bp:
	f = 0
	goto a
bq:
	fI = 8614361
	goto br
bs:
	fJ = 6
	goto bt
bo:
	f = 0
	goto a
bk:
	fL = 8611975
	goto bl
bm:
	fM = 11
	goto bn
bj:
	f = 0
	goto a
be:
	f = 0
	goto a
bf:
	fP = 8628037
	goto bg
bh:
	ny = *(*int32)(unsafe.Add(a, uint32(fQ<<2)+uint32(_consts[33])))
	ce = ny
	goto bi
a7:
	f = 0
	goto a
a8:
	fS = 8573140
	goto a9
h:
	m.G0 = aI + 16
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	m.StepsLeft = b - 1
	m.T0[nV].(func(*base.Module, int32, int32, int32))(m, ad, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	f = fR
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.I32_extend8_s(cf)
	m.StepsLeft = b - 1
	Fn5445(m, l0+20, 8533049, aI)
	a = m.M
	b = m.StepsLeft
	goto h
bc:
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	m.StepsLeft = b - 1
	m.T0[nT].(func(*base.Module, int32, int32, int32))(m, l0+20, 8529440, 9)
	a = m.M
	b = m.StepsLeft
	goto h
bb:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.StepsLeft = b - 1
	m.T0[nR].(func(*base.Module, int32, int32, int32))(m, l0+20, 8480040, 4)
	a = m.M
	b = m.StepsLeft
	goto h
bd:
	fT = cf & 255
	if fT != 0 {
		goto fL
	}
	fU = 8505038
fM:
	if fT != 0 {
		goto fN
	}
	fV = 5
fO:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	m.StepsLeft = b - 1
	m.T0[nP].(func(*base.Module, int32, int32, int32))(m, l0+20, fU, fV)
	a = m.M
	b = m.StepsLeft
	goto h
fL:
	fU = 8500503
	goto fM
fN:
	fV = 4
	goto fO
a6:
	f = 0
	goto a
a5:
	f = 0
	goto a
a4:
	f = 0
	goto a
fP:
	q = l0 + 20
	oi = m.G0
	P = oi - 32
	m.G0 = P
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if oj&8 != 0 {
		goto fQ
	}
fR:
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	switch aK {
	case 0:
		goto fS
	case 1:
		goto fT
	default:
	}
	f3 = 2
	oo = *(*int32)(unsafe.Add(a, uint32(q)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	m.StepsLeft = b - 1
	m.T0[op].(func(*base.Module, int32, int32, int32))(m, q, 8401541, f3)
	a = m.M
	b = m.StepsLeft
	if uint32(aK) < 3 {
		goto fU
	}
	cl = f2
fV:
	if cl != 0 {
		goto fW
	}
	f4 = 4
fX:
	cm = aK<<(uint(f3)%32) + f4 - 4
	f5 = aK
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(P))) = oq
	m.StepsLeft = b - 1
	Fn5445(m, q, 8541745, P)
	a = m.M
	b = m.StepsLeft
	f6 = f5 - 1
	if f6 != 0 {
		cm = cm - 4
		f5 = f6
		goto fY
	}
F:
	or = *(*int32)(unsafe.Add(a, uint32(q)))
	os = *(*int32)(unsafe.Add(a, uint32(or)+12))
	m.StepsLeft = b - 1
	m.T0[os].(func(*base.Module, int32, int32))(m, q, 110)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + 32
	goto b
fZ:
	f0 = cj + 8
	if f0 != 0 {
		goto f0
	}
	ck = 4
f1:
	if ck != 0 {
		goto f2
	}
	f1 = 4
f3:
	oh = *(*int32)(unsafe.Add(a, uint32(fZ<<2+f1)))
	aJ = oh & -8
	goto fP
a2:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+1))
	og = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uint32(fZ) < uint32(og) {
		goto fZ
	}
	goto a3
f0:
	ck = f0
	goto f1
f2:
	f1 = ck
	goto f3
fQ:
	ok = *(*int32)(unsafe.Add(a, uint32(q)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+12))
	m.StepsLeft = b - 1
	m.T0[ol].(func(*base.Module, int32, int32))(m, q, 45)
	a = m.M
	b = m.StepsLeft
	goto fR
fT:
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = base.I64_extend_i32_u(f2)
	m.StepsLeft = b - 1
	Fn5445(m, q, 8403760, P+16)
	a = m.M
	b = m.StepsLeft
	goto F
fS:
	om = *(*int32)(unsafe.Add(a, uint32(q)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	m.StepsLeft = b - 1
	m.T0[on].(func(*base.Module, int32, int32, int32))(m, q, 8578998, 1)
	a = m.M
	b = m.StepsLeft
	goto F
fU:
	cl = aJ + 8
	goto fV
fW:
	f4 = cl
	goto fX
a1:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604121
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jr, to, d, js, tp, dr, jt, tq, fw, fx, tr, cm, fy, ju, fz, jv int32
	var ts, jw, g, h, e, jx, j, k, bx, ds, cn, fA, tt, jy, tu, tv int32
	var tw, tx, dt, ty, tz, jz, fB, tA, tB, jA, tC, jB, tD, jC, tE, tF int32
	var tG, jD, tH, jE, tI, jF, bl, tJ, jG, tK, jH, jI, jJ, jK, fC, tL int32
	var jL, du, aQ, ah, ao, tM, x, tN, tO, tP, tQ, tR, jM, jN, fD, jO int32
	var jP, jQ, jR, jS, fE, fF, jT, tS, jU, fG, jV, fH, tT, jW, tU, jX int32
	var tV, dv, tW, jY, jZ, j0, j1, fI, tX, j2, co, fJ, j3, fK, fL, fM int32
	var dw, j4, fN, fO, fP, tY, ai, cp, by, fQ, ay, tZ, fR, cq, j5, t0 int32
	var j6, t1, t2, fS, t3, t4, t5, t6, t7, j7, j8, t8, t9, ua, ub, j9 int32
	var uc, ud, ue, fT, G, cr, bz, fU, az, uf, fV, cs, ka, ug, kb, uh int32
	var ui, fW, uj, uk, ul, fX, um, kc, kd, un, uo, up, uq, ke, ur, us int32
	var l, ut, aR, kf, uu, bA, fY, dx, bB, fZ, f0, f1, uv, uw, kg, kh int32
	var f2, f3, f4, ux, uy, ki, kj, f5, f6, kk, uz, uA, uB, uC, uD, bm int32
	var dy, f7, aA, uE, kl, km, uF, aB, f8, ct, kn, uG, ko, uH, uI, f9 int32
	var uJ, uK, uL, ga, uM, kp, kq, uN, uO, uP, uQ, kr, uR, uS, p, uT int32
	var aS, ks, uU, bC, gb, dz, bD, gc, gd, ge, uV, uW, kt, ku, gf, gg int32
	var gh, uX, uY, kv, kw, gi, gj, kx, uZ, u0, u1, u2, u3, cu, bE, gk int32
	var aC, u4, gl, cv, ky, u5, kz, u6, u7, gm, u8, u9, va, vb, vc, kA int32
	var kB, vd, ve, vf, vg, kC, vh, vi, vj, C, vk, vl, vm, kD, kE, aM int32
	var ap, vn, cw, vo, vp, gn, kF, gp, kG, vq, kH, vr, vs, vt, vu, vv int32
	var kI, vw, vx, vy, vz, vA, vB, q, vC, dA, vD, vE, kJ, vF, kK, vG int32
	var kL, bF, vH, vI, dB, vJ, dC, gq, kM, vK, vL, aj, bG, kN, gr, vM int32
	var kO, vN, vO, vP, vQ, gs, vR, aq, aN, vS, Y, dD, dE, vT, kP, vU int32
	var kQ, vV, kR, vW, kS, kT, vX, vY, kU, vZ, kV, v0, kW, v1, v2, kX int32
	var v3, kY, v4, kZ, gt, k0, v5, cx, k1, v6, v7, gu, v8, k2, v9, wa int32
	var wb, k3, wc, k4, wd, k5, gv, gw, we, k6, wf, gx, wg, k7, wh, R int32
	var dF, wi, dG, wj, wk, cy, wl, wm, wn, wo, wp, wq, wr, ws, wt, ak int32
	var wu, Z, cz, dH, dI, wv, k8, ww, k9, wx, la, wy, lb, lc, wz, wA int32
	var ld, wB, le, wC, lf, wD, wE, lg, wF, lh, wG, li, gy, lj, wH, cA int32
	var lk, wI, wJ, wK, ll, wL, lm, wM, ln, gz, gA, wN, lo, wO, gB, wP int32
	var lp, wQ, wR, lq, gC, wS, wT, lr, wU, ls, wV, lt, wW, wX, lu, wY int32
	var lv, wZ, lw, lx, dJ, w0, ly, gD, lz, dK, lA, lB, w1, w2, w3, dL int32
	var w4, w5, lC, w6, lD, w7, lE, lF, dM, w8, lG, gE, lH, dN, lI, lJ int32
	var w9, xa, lK, dO, xb, lL, gF, lM, dP, lN, lO, xc, xd, xe, lP, xf int32
	var lQ, lR, dQ, xg, lS, gG, lT, dR, lU, lV, xh, xi, D, E, c, f int32
	var al, xj, lW, xk, xl, lX, lY, gH, dS, H, xm, cB, ar, xn, y, xo int32
	var xp, xq, xr, xs, lZ, l4, gI, l5, l6, l7, l8, l9, gJ, gK, ma, xt int32
	var mb, gL, mc, gM, xu, md, xv, me, xw, dT, xx, dU, xy, I, cC, bH int32
	var gN, aD, xz, gO, cD, mf, xA, mg, xB, xC, gP, xD, xE, xF, gQ, xG int32
	var mh, mi, xH, xI, xJ, xK, mj, xL, xM, n, xN, aT, mk, xO, bI, gR int32
	var dV, bJ, gS, gT, gU, xP, xQ, ml, mm, gV, gW, gX, xR, xS, mn, mo int32
	var gY, gZ, mp, xT, xU, xV, xW, xX, bn, dW, g0, aE, xY, mq, mr, xZ int32
	var aF, g1, cE, ms, x0, mt, x1, x2, g2, x3, x4, x5, g3, x6, mu, mv int32
	var x7, x8, x9, ya, mw, yb, yc, r, yd, aU, mx, ye, bK, g4, dX, bL int32
	var g5, g6, g7, yf, yg, my, mz, g8, g9, ha, yh, yi, mA, mB, hb, hc int32
	var mC, yj, yk, yl, ym, yn, cF, bM, hd, aG, yo, he, cG, mD, yp, mE int32
	var yq, yr, hf, ys, yt, yu, yv, yw, mF, mG, yx, yy, yz, yA, mH, yB int32
	var yC, yD, hg, J, aa, yE, K, yF, mI, yG, yH, yI, mJ, mK, dY, yJ int32
	var mL, hh, mM, dZ, mN, yK, yL, yM, A, mO, yN, hi, yO, aV, mP, mQ int32
	var yP, cH, bN, yQ, mR, mS, mT, d0, yR, yS, hj, mU, yT, yU, yV, mV int32
	var hk, yW, yX, d1, yY, aW, mW, mX, yZ, cI, bO, y0, mY, mZ, m0, d2 int32
	var y1, y2, hl, m1, y3, y4, y5, m2, hm, y6, y7, d3, y8, aX, m3, m4 int32
	var y9, cJ, bP, za, m5, m6, m7, d4, zb, zc, hn, m8, zd, ze, zf, m9 int32
	var ho, zg, zh, d5, zi, aY, na, nb, zj, cK, bQ, zk, nc, nd, ne, d6 int32
	var zl, zm, hp, nf, zn, zo, zp, ng, hq, zq, zr, d7, zs, aZ, nh, ni int32
	var zt, cL, bR, zu, nj, nk, nl, d8, zv, zw, hr, nm, zx, zy, zz, nn int32
	var hs, zA, zB, d9, zC, a0, no, np, zD, cM, bS, zE, nq, nr, ns, ea int32
	var zF, zG, ht, nt, zH, zI, zJ, nu, hu, zK, zL, eb, zM, a1, nv, nw int32
	var zN, cN, bT, zO, nx, ny, nz, ec, zP, zQ, hv, nA, zR, zS, zT, nB int32
	var hw, zU, zV, ed, zW, a2, nC, nD, zX, cO, bU, zY, nE, nF, nG, ee int32
	var zZ, z0, hx, nH, z1, z2, z3, nI, hy, z4, z5, ef, z6, a3, nJ, nK int32
	var z7, cP, bV, z8, nL, nM, nN, eg, z9, Aa, hz, nO, Ab, Ac, Ad, nP int32
	var hA, Ae, Af, eh, Ag, a4, nQ, nR, Ah, cQ, bW, Ai, nS, nT, nU, ei int32
	var Aj, Ak, hB, nV, Al, Am, An, nW, hC, Ao, Ap, ej, Aq, a5, nX, nY int32
	var Ar, cR, bX, As, nZ, n0, n1, ek, At, Au, hD, n2, Av, Aw, Ax, n3 int32
	var hE, Ay, Az, el, AA, a6, n4, n5, AB, cS, bY, AC, n6, n7, n8, em int32
	var AD, AE, hF, n9, AF, AG, AH, oa, hG, AI, AJ, en, AK, a7, ob, oc int32
	var AL, cT, bZ, AM, od, oe, of, eo, AN, AO, hH, og, AP, AQ, AR, oh int32
	var hI, AS, AT, ep, AU, a8, oi, oj, AV, cU, b0, AW, ok, ol, om, eq int32
	var AX, AY, hJ, on, AZ, A0, A1, oo, hK, A2, A3, er, A4, a9, op, oq int32
	var A5, cV, b1, A6, or, os, ot, es, A7, A8, hL, ou, A9, Ba, Bb, ov int32
	var hM, Bc, Bd, hN, Be, ba, ow, ox, Bf, cW, b2, Bg, oy, oz, oA, et int32
	var Bh, Bi, hO, oB, Bj, Bk, Bl, oC, hP, Bm, Bn, Bo, oD, Bp, oE, Bq int32
	var oF, oG, Br, eu, Bs, L, Bt, oH, Bu, Bv, Bw, oI, oJ, ev, Bx, oK int32
	var hQ, oL, ew, oM, By, Bz, oN, w, oO, cX, cY, oP, hR, oQ, BA, BB int32
	var as, oR, BC, oS, oT, BD, BE, BF, BG, BH, BI, oU, oV, BJ, cZ, b3 int32
	var BK, oW, oX, oY, ex, BL, BM, hS, oZ, BN, BO, BP, o0, hT, BQ, BR int32
	var hU, bb, hV, BS, BT, o1, o2, BU, o3, BV, o4, BW, o5, BX, o6, hW int32
	var hX, o7, BY, o8, BZ, o9, B0, pa, B1, pb, B2, B3, B4, B5, pc, aO int32
	var hY, B6, B7, pd, pe, B8, B9, pf, Ca, pg, Cb, ph, hZ, h0, pi, Cc int32
	var pj, Cd, pk, Ce, pl, Cf, pm, Cg, Ch, Ci, pn, h1, Cj, Ck, N, h2 int32
	var Cl, h3, ey, bo, Cm, Cn, h4, Co, O, c0, b4, h5, aH, Cp, h6, c1 int32
	var po, Cq, pp, Cr, Cs, h7, Ct, Cu, Cv, h8, Cw, pq, pr, Cx, Cy, Cz int32
	var CA, ps, CB, CC, v, CD, CE, CF, pt, CG, CH, CI, CJ, bp, ez, h9 int32
	var aI, CK, pu, pv, CL, aJ, ia, c2, pw, CM, px, CN, CO, ib, CP, CQ int32
	var CR, ic, CS, py, pz, CT, CU, CV, CW, pA, CX, CY, z, CZ, C0, C1 int32
	var pB, C2, C3, C4, C5, c3, b5, id, aK, C6, ie, c4, pC, C7, pD, C8 int32
	var C9, ig, Da, Db, Dc, Dd, De, pE, pF, Df, Dg, Dh, Di, pG, Dj, Dk int32
	var Dl, ih, Dm, P, Dn, pH, Do, Dp, Dq, pI, pJ, eA, Dr, pK, ii, pL int32
	var eB, pM, Ds, Dt, eC, Du, Dv, pN, Dw, pO, Dx, pP, Dy, pQ, pR, eD int32
	var Dz, pS, ij, pT, eE, pU, pV, DA, DB, DC, pW, DD, DE, pX, pY, pZ int32
	var p0, ik, DF, p1, eF, eG, B, DG, p2, DH, aL, DI, il, p3, p4, p5 int32
	var DJ, DK, DL, DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, p6, DW, DX int32
	var DY, p7, im, p8, DZ, in, ab, S, p9, qa, c5, qb, eH, D0, qc, io int32
	var qd, eI, qe, qf, D1, D2, qg, qh, qi, qj, qk, eJ, D3, ql, ip, qm int32
	var eK, qn, qo, D4, D5, eL, eM, D6, F, iq, b6, D7, qp, eN, qq, eO int32
	var D8, qr, ir, qs, eP, qt, qu, D9, Ea, is, c6, qv, qw, ac, ae, it int32
	var qx, qy, qz, eQ, Eb, qA, iu, qB, eR, qC, qD, Ec, Ed, qE, Ee, qF int32
	var eS, Ef, qG, iv, qH, eT, qI, qJ, Eg, Eh, Ei, qK, c7, bq, Ej, qL int32
	var iw, ix, iy, iz, qM, s, at, eU, bc, Ek, eV, El, Em, c8, En, Eo int32
	var Ep, Eq, Er, Es, Et, Eu, Ev, au, i, b7, Ew, eW, Ex, qN, qO, Ey int32
	var Ez, iA, qP, EA, b8, qQ, EB, bd, qR, qS, EC, c9, b9, ED, qT, qU int32
	var qV, eX, EE, EF, iB, qW, EG, EH, EI, qX, iC, EJ, EK, EL, qY, EM int32
	var qZ, EN, q0, br, eY, be, EO, eZ, EP, EQ, da, ER, ES, ET, EU, EV int32
	var EW, EX, EY, EZ, av, ca, E0, e0, E1, q1, q2, E2, E3, iD, q3, E4 int32
	var cb, q4, E5, bf, q5, q6, E6, db, cc, E7, q7, q8, q9, e1, E8, E9 int32
	var iE, ra, Fa, Fb, Fc, rb, iF, Fd, Fe, Ff, rc, Fg, rd, Fh, re, bs int32
	var e2, bg, Fi, e3, Fj, Fk, dc, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft int32
	var aw, cd, Fu, e4, Fv, rf, rg, Fw, Fx, iG, rh, Fy, ce, ri, Fz, bh int32
	var rj, rk, FA, dd, cf, FB, rl, rm, rn, e5, FC, FD, iH, ro, FE, FF int32
	var FG, rp, iI, FH, FI, FJ, rq, FK, rr, FL, rs, bt, e6, bi, FM, e7 int32
	var FN, FO, de, FP, FQ, FR, FS, FT, FU, FV, FW, FX, ax, cg, FY, e8 int32
	var FZ, rt, ru, F0, F1, iJ, rv, F2, ch, rw, F3, bj, rx, ry, F4, df int32
	var ci, F5, rz, rA, rB, e9, F6, F7, iK, rC, F8, F9, Ga, rD, iL, Gb int32
	var Gc, Gd, rE, Ge, rF, Gf, rG, dg, am, rH, fa, Gg, rI, iM, rJ, fb int32
	var rK, rL, Gh, Gi, T, rM, fc, Gj, rN, iN, rO, fd, rP, rQ, Gk, Gl int32
	var rR, fe, Gm, rS, iO, rT, ff, rU, rV, Gn, Go, u, U, t, o, bk int32
	var rW, Gp, Gq, rX, rY, bu, Gr, Gs, rZ, Gt, r0, Gu, r1, r2, iP, iQ int32
	var r3, Gv, r4, Gw, r5, Gx, r6, Gy, r7, r8, Gz, dh, cj, GA, r9, sa int32
	var sb, fg, GB, GC, iR, sc, GD, GE, GF, sd, iS, GG, GH, se, GI, GJ int32
	var sf, sg, GK, GL, Q, iT, iU, sh, iV, iW, fh, si, iX, GM, GN, fi int32
	var sj, iY, af, GO, GP, GQ, ad, GR, sk, GS, GT, GU, sl, sm, fj, GV int32
	var sn, iZ, so, fk, sp, GW, GX, sq, fl, GY, sr, i0, ss, fm, st, su int32
	var GZ, G1, i1, i2, i3, G2, sv, G3, sw, sx, i4, di, sy, i5, ag, G4 int32
	var fn, sz, G5, i6, i7, G6, dj, i8, sA, i9, sB, G7, G8, G9, Ha, dk int32
	var ja, sC, jb, sD, Hb, sE, fo, jc, an, Hc, Hd, He, sF, sG, jd, je int32
	var sH, Hf, dl, jf, sI, jg, sJ, Hg, Hh, Hi, Hj, Hk, sK, Hl, sL, Hm int32
	var dm, dn, Hn, sM, Ho, sN, bv, ck, jh, fp, V, Hp, sO, sP, Hq, Hr int32
	var Hs, sQ, Ht, Hu, Hv, Hw, Hx, Hy, sR, Hz, HA, HB, sS, HC, HD, ji int32
	var HE, sT, jj, sU, sV, jk, HF, W, HG, HH, sW, sX, jl, fq, HI, HJ int32
	var HK, HL, HM, bw, HN, sY, HO, sZ, jm, cl, s0, HP, HQ, HR, HS, HT int32
	var do, fr, s1, HU, HV, fs, jn, ft, X, HW, s2, s3, HX, HY, HZ, s4 int32
	var H0, H1, H2, H3, H4, H5, s5, H6, H7, H8, s6, H9, Ia, jo, Ib, s7 int32
	var Ic, aP, s8, s9, ta, tb, tc, td, te, tf, Id, Ie, If, tg, th, Ig int32
	var dp, jp, ti, jq, tj, Ih, tk, Ii, dq, fu, fv int32
	var Ij, Ik, Il, Im, tl, In, Io, Ip, Iq, Ir, tm, tn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tO, t3, t6, uj, uJ, u8, vb, xp, xD, x3, ys, yv, BD, BG, BI, Ct
	_, _, _, _, _, _, _, _, _, _, _ = CP, Da, Dd, DQ, DU, GH, Hi, Hq, Hz, HX, H6
	jr = 0
	to = m.G0
	d = to - 2672
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(jr)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25869112
	js = l0 + 4
	tp = m.G0
	dr = tp - 32
	m.G0 = dr
	jt = *(*int32)(unsafe.Add(a, _consts[34]))
	if jt == 0 {
		goto di
	}
	fw = jt
dj:
	if js == fw {
		goto dk
	}
	fx = l0 + 8
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if tr != 2 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(js)+28))
	if cm == 0 {
		goto ap
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	ju = 0
	if base.B2i32(fy == ju)|base.B2i32(fy == 25542640) == ju {
		goto dl
	}
dm:
	fz = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	jv = 0
	if base.B2i32(fz == jv)|base.B2i32(fz == 25542640) == jv {
		goto dn
	}
do:
	if cm == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
ap:
	ts = 0
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(ts)
	m.StepsLeft = b - 1
	Fn8478(m, fx, fw+4)
	a = m.M
	b = m.StepsLeft
dk:
	m.G0 = dr + 32
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = jw
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = uint16(jw)
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = uint16(g)
	h = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[40]))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+4092)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+4088)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+4028)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+4024)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3964)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3960)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3900)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3896)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3836)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3832)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3772)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3768)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3708)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3704)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3644)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3640)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3580)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3576)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3516)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3512)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3452)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3448)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3388)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3384)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3324)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3320)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3260)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3256)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3196)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3192)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3132)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3128)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3068)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3064)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+3004)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+3000)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2940)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2936)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2876)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2872)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2812)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2808)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2744)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2680)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2620)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2552)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2488)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2428)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2424)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2364)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2300)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2236)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2172)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2108)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2044)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1980)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1976)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1916)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1912)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1852)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1848)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1788)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1724)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1720)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1660)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1656)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1596)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1532)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1528)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1468)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1464)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1404)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1340)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1336)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1276)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1272)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1212)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1208)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1148)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1144)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1084)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1080)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+1020)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+956)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+892)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+888)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+828)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+764)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+700)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+636)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+572)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+508)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+444)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+380)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+252)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+188)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+124)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
	m.StepsLeft = b - 1
	e = Fn1061(m, 3212)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	m.StepsLeft = b - 1
	bx = Fn1061(m, 140)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bx
	m.StepsLeft = b - 1
	ds = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if ds != 0 {
		goto dt
	}
du:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ds
	m.StepsLeft = b - 1
	cn = Fn1061(m, 216)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = 25870728
	fA = 0
	base.MemoryFill(m, cn+4, fA, int32(208))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cn
	tt = 1
	*(*uint8)(unsafe.Add(a, uint32(cn)+212)) = uint8(tt)
	if base.B2i32(e == fA)|base.B2i32(bx == fA) != 0 {
		goto bm
	}
	if ds != 0 {
		goto dw
	}
bm:
	jy = 7
	*(*int32)(unsafe.Add(a, uint32(l2))) = jy
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = jy
	fu = l0
	fv = d
aq:
	m.G0 = fv + 2672
	m.StepsLeft = b
	return fu
di:
	*(*int32)(unsafe.Add(a, uint32(dr)+28)) = 0
	m.StepsLeft = b - 1
	tq = Fn8475(m, dr+28)
	a = m.M
	b = m.StepsLeft
	fw = tq
	goto dj
dl:
	m.StepsLeft = b - 1
	Fn1062(m, fy)
	a = m.M
	b = m.StepsLeft
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn1062(m, fz)
	a = m.M
	b = m.StepsLeft
	goto do
dp:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(e)+3208)) = jx
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+3144)) = uint16(j)
	k = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+3140)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+3080)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+3076)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+3016)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+3012)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2952)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2948)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2888)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2884)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2824)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2820)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2760)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2756)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2696)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2692)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2632)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2628)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2568)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2564)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2504)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2500)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2440)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2436)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2376)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2372)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2312)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2308)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2248)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2184)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2180)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2120)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2116)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+2056)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+2052)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1992)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1988)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1928)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1924)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1864)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1860)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1800)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1796)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1736)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1732)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1672)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1668)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1608)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1604)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1544)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1540)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1480)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1476)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1416)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1412)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1352)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1348)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1288)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1284)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1224)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1220)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1160)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1156)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1096)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1092)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+1032)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+968)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+964)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+904)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+900)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+840)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+836)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+776)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+772)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+712)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+708)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+648)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+644)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+584)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+580)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+520)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+516)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+456)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+452)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+392)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+328)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+324)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+264)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+200)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+136)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+72)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 25870760
	*(*int32)(unsafe.Add(a, uint32(e)+3204)) = jx
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 25870780
	*(*int32)(unsafe.Add(a, uint32(bx))) = 25870744
	base.MemoryFill(m, bx+72, int32(0), int32(65))
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(ds))) = 25870812
	goto du
dw:
	tu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < tu {
		fu = l0
		fv = d
		goto aq
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if tv == 0 {
		goto dx
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = 0
	tw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < tw {
		goto F
	}
	tx = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(tx)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 25837860
	dt = -30
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = 34
	*(*uint16)(unsafe.Add(a, uint32(d)+2484)) = uint16(ty)
	*(*int32)(unsafe.Add(a, uint32(d)+2480)) = 25837860
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+uint32(_consts[50]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2486)) = uint16(tz)
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if 0 < jz {
		goto dz
	}
	fB = 0
	m.StepsLeft = b - 1
	Fn9276(m, l0, d+2480, fB, fB, d+44, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+2480)) = 25837860
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2484)))
	if tA&4 == fB {
		goto G
	}
	tB = *(*int32)(unsafe.Add(a, uint32(d)+2496))
	jA = tB - 4
	tC = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = tC - 1
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	if jB != 0 {
		goto G
	}
	tD = *(*int32)(unsafe.Add(a, uint32(d)+2496))
	jC = tD - 4
	if jC == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, jC)
	a = m.M
	b = m.StepsLeft
G:
	tE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if tE <= 0 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 25837860
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if tF&4 == 0 {
		goto F
	}
	tG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	jD = tG - 4
	tH = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = tH - 1
	*(*int32)(unsafe.Add(a, uint32(jD))) = jE
	if jE != 0 {
		goto F
	}
	tI = *(*int32)(unsafe.Add(a, uint32(d)+60))
	jF = tI - 4
	if jF == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, jF)
	a = m.M
	b = m.StepsLeft
F:
	bl = l1 + 4
	if l3 != 0 {
		D = l0
		E = l1
		c = l2
		f = d
		al = bl
		goto y
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < tJ {
		u = l0
		U = l1
		t = l2
		o = d
		bk = bl
		goto k
	}
	jG = 8637602
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	switch tK {
	case 0:
		du = jG
		goto H
	case 1:
		goto dC
	case 2:
		goto dD
	default:
	}
z:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto bm
dx:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	fu = l0
	fv = d
	goto aq
dz:
	*(*int32)(unsafe.Add(a, uint32(l2))) = jz
	goto G
dA:
	if dt != 0 {
		dt = dt + 2
		goto dy
	}
	goto dB
A:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35]))) = dq
	fu = u
	fv = o
	goto aq
bn:
	jh = 0
	fp = m.G0
	V = fp + -64
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = jh
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(jh)
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = fp + -47
	if bv != 0 {
		goto dE
	}
	sO = jh
dF:
	sP = fp + -56
	m.StepsLeft = b - 1
	Hq = Fn8440(m, sP, bv, sO, t)
	a = m.M
	b = m.StepsLeft
	Hr = *(*int32)(unsafe.Add(a, uint32(V)+60))
	m.StepsLeft = b - 1
	Hs = Fn8438(m, sP, Hr+2, 0, t)
	a = m.M
	b = m.StepsLeft
	if Hs != 0 {
		goto dG
	}
dH:
	if ck != 0 {
		goto dI
	}
	sR = 0
dJ:
	m.StepsLeft = b - 1
	Hz = Fn8440(m, fp+-56, ck, sR, t)
	a = m.M
	b = m.StepsLeft
	HA = *(*int32)(unsafe.Add(a, _consts[51]))
	HB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	m.StepsLeft = b - 1
	sS = Fn8593(m, HA, HB)
	a = m.M
	b = m.StepsLeft
	if sS == 0 {
		goto dK
	}
	ji = sS
dL:
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if HE == 0 {
		goto bo
	}
	sT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if sT == 25542640 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn1062(m, sT)
	a = m.M
	b = m.StepsLeft
bo:
	m.G0 = V - -64
	jj = 0
	sU = 8435058
	sV = o + 2616
	jk = 8
	HF = m.G0
	W = HF - 48
	m.G0 = W
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	switch HG {
	case 0:
		jl = 8637602
		goto ar
	case 1:
		goto dM
	case 2:
		goto dN
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if Hn != 0 {
		goto dO
	}
	sM = 8578618
dP:
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if Ho != 0 {
		goto dQ
	}
	sN = 8522472
dR:
	bv = sN
	ck = sM
	goto bn
dS:
	dm = o + 2485
	dn = o + 2503
	goto I
dT:
	dm = o + 2485
	dn = o + 2494
	goto I
k:
	m.StepsLeft = b - 1
	rW = Fn9310(m, o+44, U, t)
	a = m.M
	b = m.StepsLeft
	Gp = *(*int32)(unsafe.Add(a, uint32(t)))
	if Gp <= 0 {
		goto dU
	}
dV:
	m.StepsLeft = b - 1
	GH = Fn9311(m, rW)
	a = m.M
	b = m.StepsLeft
	se = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < se {
		dq = se
		goto A
	}
	GI = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if GI == 0 {
		goto dW
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[53]))
	if i2 <= 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = i2
	dq = i2
	goto A
y:
	xj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < xj {
		u = D
		U = E
		t = c
		o = f
		bk = al
		goto k
	}
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2532)) = lW
	*(*int32)(unsafe.Add(a, uint32(f)+2484)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+2488)) = uint16(lW)
	*(*int32)(unsafe.Add(a, uint32(f)+2480)) = f + 2489
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch xk {
	case 0:
		gH = 8637602
		goto as
	case 1:
		goto dX
	case 2:
		goto dY
	default:
		goto z
	}
H:
	aQ = 0
	m.StepsLeft = b - 1
	ah = Fn8848(m, aQ, aQ, du, aQ, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+2668)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+2620)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+2616)) = d + 2625
	*(*uint16)(unsafe.Add(a, uint32(d)+2624)) = uint16(aQ)
	ao = d + 2616
	tM = m.G0
	x = tM - 352
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(ao)+52)) = aQ
	tN = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*uint8)(unsafe.Add(a, uint32(tN))) = uint8(aQ)
	m.StepsLeft = b - 1
	tO = Fn8440(m, ao, 25869124, -1, l2)
	a = m.M
	b = m.StepsLeft
	tP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ < tP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x)+332)) = 0
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch tQ {
	case 0:
		fD = 8637602
		goto au
	case 1:
		goto dZ
	case 2:
		goto d0
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	du = l1 + 19
	goto H
dD:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+8))
	if jI != 0 {
		du = jI
		goto H
	}
	jJ = 8637602
	jK = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	if jK != 0 {
		goto d1
	}
	fC = jJ
d2:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if tL == 64 {
		goto d3
	}
	jL = fC
d4:
	du = jL
	goto H
d1:
	fC = jK
	goto d2
d3:
	jL = jJ
	goto d4
d5:
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch tW {
	case 0:
		co = jG
		goto J
	case 1:
		goto d6
	case 2:
		goto d7
	default:
		goto z
	}
at:
	m.G0 = x + 352
	goto d5
au:
	jO = x - -64
	jP = 25869153
	jQ = x + 332
	m.StepsLeft = b - 1
	Fn8865(m, jO, jP, jP, fD, jQ)
	a = m.M
	b = m.StepsLeft
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+321)) = uint8(jR)
	jS = *(*int32)(unsafe.Add(a, uint32(x)+332))
	if jS <= jR {
		goto d8
	}
	dv = jS
d9:
	if base.B2i32(dv == 2)|base.B2i32(dv <= 0) != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dv
	goto at
dZ:
	fD = l1 + 19
	goto au
d0:
	tR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jM = *(*int32)(unsafe.Add(a, uint32(tR)+4))
	if jM != 0 {
		goto ea
	}
	jN = 8637602
eb:
	fD = jN
	goto au
ea:
	jN = jM
	goto eb
d8:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = fE
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(fE)
	fF = x + 17
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(x)+336)) = 25543276
	jT = 8
	*(*int32)(unsafe.Add(a, uint32(x)+340)) = x + jT
	*(*int32)(unsafe.Add(a, uint32(x)+348)) = jT
	*(*int32)(unsafe.Add(a, uint32(x)+344)) = 25869153
	Ij = *(*int64)(unsafe.Add(a, uint32(x)+344))
	*(*int64)(unsafe.Add(a, uint32(x))) = Ij
	m.StepsLeft = b - 1
	Fn8629(m, jO, x, x+336, jQ)
	a = m.M
	b = m.StepsLeft
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if tS == fE {
		goto bq
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if jU == 25542640 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn1062(m, jU)
	a = m.M
	b = m.StepsLeft
bq:
	fG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = fG
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(jV)
	fH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if fF != fH {
		goto ec
	}
	jW = d + 2625
	*(*int32)(unsafe.Add(a, uint32(ao))) = jW
	if fG != 0 {
		goto ed
	}
ee:
	tU = *(*int32)(unsafe.Add(a, uint32(x)+60))
	*(*int32)(unsafe.Add(a, uint32(ao)+52)) = tU
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = jX
	if jV == jX {
		goto br
	}
	m.StepsLeft = b - 1
	Fn1062(m, fH)
	a = m.M
	b = m.StepsLeft
br:
	tV = *(*int32)(unsafe.Add(a, uint32(x)+332))
	dv = tV
	goto d9
ec:
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH
	tT = *(*int32)(unsafe.Add(a, uint32(x)+60))
	*(*int32)(unsafe.Add(a, uint32(ao)+52)) = tT
	goto br
ed:
	base.MemoryCopy(m, jW, fF, fG)
	goto ee
J:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	j3 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(fJ == 0)|base.B2i32(fJ != j3) != 0 {
		fN = fJ
		fO = j3
		goto bs
	}
	fK = co + 1
	fL = 8557512
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if dw == 0 {
		fN = dw
		fO = fM
		goto bs
	}
	j4 = 1
	if dw == fM {
		fK = fK + j4
		fL = fL + j4
		goto ef
	}
	fN = dw
	fO = fM
bs:
	if fN-fO == 0 {
		goto eg
	}
eh:
	ue = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ue {
		goto av
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+2600)) = fT
	*(*int32)(unsafe.Add(a, uint32(d)+2552)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+2556)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(d)+2548)) = d + 2557
	G = d + 2548
	cr = 25869153
	bz = 8
	fU = m.G0
	az = fU + -64
	m.G0 = az
	uf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fT < uf {
		l = G
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+52))
	ka = fV + cs
	if ka == cr {
		goto ei
	}
	if base.B2i32(uint32(cr) < uint32(fV))|base.B2i32(uint32(ka) <= uint32(cr)) != 0 {
		goto bt
	}
	ui = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bz < ui-cs {
		goto bt
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(az)+60)) = fW
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = fU + -47
	m.StepsLeft = b - 1
	uj = Fn8440(m, fU+-56, cr, bz, l2)
	a = m.M
	b = m.StepsLeft
	uk = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(az)+60))
	m.StepsLeft = b - 1
	fX = Fn8440(m, G, uk, ul, l2)
	a = m.M
	b = m.StepsLeft
	um = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if um == fW {
		l = fX
		goto l
	}
	kc = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if kc == 25542640 {
		l = fX
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, kc)
	a = m.M
	b = m.StepsLeft
	l = fX
l:
	m.G0 = az - -64
	ut = *(*int32)(unsafe.Add(a, uint32(l)+52))
	aR = ut + 2
	kf = 0
	uu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if kf < uu {
		f5 = kf
		goto aw
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aR <= bA {
		f5 = 1
		goto aw
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l)+52))
	dx = fY + 1
	bB = aR + bA
	if base.B2i32(bB <= aR)|base.B2i32(bB <= 0) != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	fZ = Fn1061(m, bB)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		goto bu
	}
	if fY < 0 {
		goto bv
	}
	if dx < bA {
		goto ej
	}
	f0 = bA
ek:
	if f0 < bB {
		goto el
	}
	f1 = bB
em:
	if f1 == 0 {
		goto bv
	}
	uv = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, fZ, uv, f1)
bv:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if uw == 0 {
		goto bw
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l)))
	if kg == 25542640 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn1062(m, kg)
	a = m.M
	b = m.StepsLeft
bw:
	kh = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(kh)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(l))) = fZ
	f6 = kh
bx:
	if f6 != 0 {
		goto en
	}
eo:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+2616))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+2668))
	f7 = m.G0
	aA = f7 + -64
	m.G0 = aA
	uE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < uE {
		p = l
		goto b
	}
	kl = 0
	if bm|base.B2i32(dy == kl) != 0 {
		goto ep
	}
	km = kl
eq:
	if km == 0 {
		goto er
	}
	if dy < 0 {
		goto es
	}
	aB = dy
et:
	if aB <= 0 {
		p = l
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+52))
	kn = f8 + ct
	if kn == bm {
		goto eu
	}
	if base.B2i32(uint32(bm) < uint32(f8))|base.B2i32(uint32(kn) <= uint32(bm)) != 0 {
		goto by
	}
	uI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aB < uI-ct {
		goto by
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+60)) = f9
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aA)+16)) = uint16(f9)
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = f7 + -47
	m.StepsLeft = b - 1
	uJ = Fn8440(m, f7+-56, bm, aB, l2)
	a = m.M
	b = m.StepsLeft
	uK = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	uL = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	m.StepsLeft = b - 1
	ga = Fn8440(m, l, uK, uL, l2)
	a = m.M
	b = m.StepsLeft
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if uM == f9 {
		p = ga
		goto b
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if kp == 25542640 {
		p = ga
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, kp)
	a = m.M
	b = m.StepsLeft
	p = ga
b:
	m.G0 = aA - -64
	uT = *(*int32)(unsafe.Add(a, uint32(p)+52))
	aS = uT + 2
	ks = 0
	uU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ks < uU {
		gi = ks
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aS <= bC {
		gi = 1
		goto ax
	}
	gb = *(*int32)(unsafe.Add(a, uint32(p)+52))
	dz = gb + 1
	bD = aS + bC
	if base.B2i32(bD <= aS)|base.B2i32(bD <= 0) != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	gc = Fn1061(m, bD)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto bz
	}
	if gb < 0 {
		goto bA
	}
	if dz < bC {
		goto ev
	}
	gd = bC
ew:
	if gd < bD {
		goto ex
	}
	ge = bD
ey:
	if ge == 0 {
		goto bA
	}
	uV = *(*int32)(unsafe.Add(a, uint32(p)))
	base.MemoryCopy(m, gc, uV, ge)
bA:
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if uW == 0 {
		goto bB
	}
	kt = *(*int32)(unsafe.Add(a, uint32(p)))
	if kt == 25542640 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn1062(m, kt)
	a = m.M
	b = m.StepsLeft
bB:
	ku = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(ku)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	gj = ku
bC:
	if gj != 0 {
		goto ez
	}
eA:
	cu = 25869136
	bE = 16
	gk = m.G0
	aC = gk + -64
	m.G0 = aC
	u4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u4 {
		goto m
	}
	gl = *(*int32)(unsafe.Add(a, uint32(p)))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+52))
	ky = gl + cv
	if ky == cu {
		goto eB
	}
	if base.B2i32(uint32(cu) < uint32(gl))|base.B2i32(uint32(ky) <= uint32(cu)) != 0 {
		goto bD
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bE < u7-cv {
		goto bD
	}
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+60)) = gm
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aC)+16)) = uint16(gm)
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = gk + -47
	m.StepsLeft = b - 1
	u8 = Fn8440(m, gk+-56, cu, bE, l2)
	a = m.M
	b = m.StepsLeft
	u9 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	va = *(*int32)(unsafe.Add(a, uint32(aC)+60))
	m.StepsLeft = b - 1
	vb = Fn8440(m, p, u9, va, l2)
	a = m.M
	b = m.StepsLeft
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if vc == gm {
		goto m
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if kA == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, kA)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = aC - -64
	vj = *(*int32)(unsafe.Add(a, uint32(d)+2548))
	m.StepsLeft = b - 1
	C = Fn8850(m, ah, vj, 0, l2)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
ay:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2556)))
	if xe == 0 {
		goto av
	}
	lP = *(*int32)(unsafe.Add(a, uint32(d)+2548))
	if lP == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, lP)
	a = m.M
	b = m.StepsLeft
av:
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2624)))
	if xf == 0 {
		goto bE
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(d)+2616))
	if lQ == 25542640 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn1062(m, lQ)
	a = m.M
	b = m.StepsLeft
bE:
	if ah == 0 {
		D = l0
		E = l1
		c = l2
		f = d
		al = bl
		goto y
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if lR != 0 {
		goto eD
	}
eE:
	gG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	lT = 0
	if base.B2i32(gG == lT)|base.B2i32(gG == 25542640) == lT {
		goto eF
	}
eG:
	dR = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	lU = 0
	if base.B2i32(dR == 25542640)|base.B2i32(dR == lU)|base.B2i32(dR == ah+20) == lU {
		goto eH
	}
eI:
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+84)) = lV
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = lV
	xh = *(*int32)(unsafe.Add(a, uint32(ah)+96))
	if base.B2i32(ah == 25542640)|base.B2i32(xh != 19700503) != 0 {
		D = l0
		E = l1
		c = l2
		f = d
		al = bl
		goto y
	}
	xi = *(*int32)(unsafe.Add(a, uint32(ah)+100))
	if xi != 19641227 {
		D = l0
		E = l1
		c = l2
		f = d
		al = bl
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	D = l0
	E = l1
	c = l2
	f = d
	al = bl
	goto y
d6:
	co = l1 + 19
	goto J
d7:
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+8))
	if jZ != 0 {
		co = jZ
		goto J
	}
	j0 = 8637602
	j1 = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	if j1 != 0 {
		goto eJ
	}
	fI = j0
eK:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if tX == 64 {
		goto eL
	}
	j2 = fI
eM:
	co = j2
	goto J
eJ:
	fI = j1
	goto eK
eL:
	j2 = j0
	goto eM
eg:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+2668)) = fP
	tY = *(*int32)(unsafe.Add(a, uint32(d)+2616))
	*(*uint8)(unsafe.Add(a, uint32(tY))) = uint8(fP)
	ai = d + 2616
	cp = 25869124
	by = 9
	fQ = m.G0
	ay = fQ + -64
	m.G0 = ay
	tZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fP < tZ {
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ai)))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	j5 = fR + cq
	if j5 == cp {
		goto eN
	}
	if base.B2i32(uint32(cp) < uint32(fR))|base.B2i32(uint32(j5) <= uint32(cp)) != 0 {
		goto bF
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if by < t2-cq {
		goto bF
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+60)) = fS
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(fS)
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = fQ + -47
	m.StepsLeft = b - 1
	t3 = Fn8440(m, fQ+-56, cp, by, l2)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	t5 = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	m.StepsLeft = b - 1
	t6 = Fn8440(m, ai, t4, t5, l2)
	a = m.M
	b = m.StepsLeft
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if t7 == fS {
		goto n
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if j7 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, j7)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = ay - -64
	goto eh
eN:
	t0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if !(t0-cq <= by) {
		j6 = by + cq
		*(*int32)(unsafe.Add(a, uint32(ai)+52)) = j6
		t1 = 0
		*(*uint8)(unsafe.Add(a, uint32(j6+fR))) = uint8(t1)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto n
bF:
	j8 = 0
	m.StepsLeft = b - 1
	t8 = Fn8438(m, ai, cq+10, j8, l2)
	a = m.M
	b = m.StepsLeft
	if t8 == j8 {
		goto n
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ua = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	base.MemoryCopy(m, t9+ua, cp, by)
	ub = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	j9 = ub + by
	*(*int32)(unsafe.Add(a, uint32(ai)+52)) = j9
	uc = *(*int32)(unsafe.Add(a, uint32(ai)))
	ud = 0
	*(*uint8)(unsafe.Add(a, uint32(uc+j9))) = uint8(ud)
	goto n
ei:
	ug = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if !(ug-cs <= bz) {
		kb = bz + cs
		*(*int32)(unsafe.Add(a, uint32(G)+52)) = kb
		uh = 0
		*(*uint8)(unsafe.Add(a, uint32(kb+fV))) = uint8(uh)
		l = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	l = G
	goto l
bt:
	kd = 0
	m.StepsLeft = b - 1
	un = Fn8438(m, G, cs+9, kd, l2)
	a = m.M
	b = m.StepsLeft
	if un == kd {
		l = G
		goto l
	}
	uo = *(*int32)(unsafe.Add(a, uint32(G)))
	up = *(*int32)(unsafe.Add(a, uint32(G)+52))
	base.MemoryCopy(m, uo+up, cr, bz)
	uq = *(*int32)(unsafe.Add(a, uint32(G)+52))
	ke = uq + bz
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = ke
	ur = *(*int32)(unsafe.Add(a, uint32(G)))
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(ur+ke))) = uint8(us)
	l = G
	goto l
aw:
	f6 = f5
	goto bx
bu:
	if aR <= 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	f2 = Fn1061(m, aR)
	a = m.M
	b = m.StepsLeft
	if f2 == 0 {
		goto bG
	}
	if fY < 0 {
		goto bH
	}
	if dx < bA {
		goto eO
	}
	f3 = bA
eP:
	if f3 < aR {
		goto eQ
	}
	f4 = aR
eR:
	if f4 == 0 {
		goto bH
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, f2, ux, f4)
bH:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if uy == 0 {
		goto bI
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l)))
	if ki == 25542640 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1062(m, ki)
	a = m.M
	b = m.StepsLeft
bI:
	kj = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(kj)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(l))) = f2
	f6 = kj
	goto bx
ej:
	f0 = dx
	goto ek
el:
	f1 = f0
	goto em
bG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f5 = 0
	goto aw
eO:
	f3 = dx
	goto eP
eQ:
	f4 = f3
	goto eR
en:
	kk = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = kk + 1
	uz = *(*int32)(unsafe.Add(a, uint32(l)))
	uA = 47
	*(*uint8)(unsafe.Add(a, uint32(kk+uz))) = uint8(uA)
	uB = *(*int32)(unsafe.Add(a, uint32(l)))
	uC = *(*int32)(unsafe.Add(a, uint32(l)+52))
	uD = 0
	*(*uint8)(unsafe.Add(a, uint32(uB+uC))) = uint8(uD)
	goto eo
ep:
	km = base.B2i32(-1 <= dy)
	goto eq
er:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	p = l
	goto b
es:
	m.StepsLeft = b - 1
	uF = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	aB = uF
	goto et
eu:
	uG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uG-ct <= aB) {
		ko = aB + ct
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = ko
		uH = 0
		*(*uint8)(unsafe.Add(a, uint32(ko+f8))) = uint8(uH)
		p = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	p = l
	goto b
by:
	kq = 0
	m.StepsLeft = b - 1
	uN = Fn8438(m, l, aB+ct+1, kq, l2)
	a = m.M
	b = m.StepsLeft
	if uN == kq {
		p = l
		goto b
	}
	if aB != 0 {
		goto eS
	}
eT:
	uQ = *(*int32)(unsafe.Add(a, uint32(l)+52))
	kr = uQ + aB
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = kr
	uR = *(*int32)(unsafe.Add(a, uint32(l)))
	uS = 0
	*(*uint8)(unsafe.Add(a, uint32(uR+kr))) = uint8(uS)
	p = l
	goto b
eS:
	uO = *(*int32)(unsafe.Add(a, uint32(l)))
	uP = *(*int32)(unsafe.Add(a, uint32(l)+52))
	base.MemoryCopy(m, uO+uP, bm, aB)
	goto eT
ax:
	gj = gi
	goto bC
bz:
	if aS <= 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	gf = Fn1061(m, aS)
	a = m.M
	b = m.StepsLeft
	if gf == 0 {
		goto bJ
	}
	if gb < 0 {
		goto bK
	}
	if dz < bC {
		goto eU
	}
	gg = bC
eV:
	if gg < aS {
		goto eW
	}
	gh = aS
eX:
	if gh == 0 {
		goto bK
	}
	uX = *(*int32)(unsafe.Add(a, uint32(p)))
	base.MemoryCopy(m, gf, uX, gh)
bK:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if uY == 0 {
		goto bL
	}
	kv = *(*int32)(unsafe.Add(a, uint32(p)))
	if kv == 25542640 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn1062(m, kv)
	a = m.M
	b = m.StepsLeft
bL:
	kw = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(kw)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	gj = kw
	goto bC
ev:
	gd = dz
	goto ew
ex:
	ge = gd
	goto ey
bJ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	gi = 0
	goto ax
eU:
	gg = dz
	goto eV
eW:
	gh = gg
	goto eX
ez:
	kx = *(*int32)(unsafe.Add(a, uint32(p)+52))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = kx + 1
	uZ = *(*int32)(unsafe.Add(a, uint32(p)))
	u0 = 47
	*(*uint8)(unsafe.Add(a, uint32(kx+uZ))) = uint8(u0)
	u1 = *(*int32)(unsafe.Add(a, uint32(p)))
	u2 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	u3 = 0
	*(*uint8)(unsafe.Add(a, uint32(u1+u2))) = uint8(u3)
	goto eA
eB:
	u5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(u5-cv <= bE) {
		kz = bE + cv
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = kz
		u6 = 0
		*(*uint8)(unsafe.Add(a, uint32(kz+gl))) = uint8(u6)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto m
bD:
	kB = 0
	m.StepsLeft = b - 1
	vd = Fn8438(m, p, cv+17, kB, l2)
	a = m.M
	b = m.StepsLeft
	if vd == kB {
		goto m
	}
	ve = *(*int32)(unsafe.Add(a, uint32(p)))
	vf = *(*int32)(unsafe.Add(a, uint32(p)+52))
	base.MemoryCopy(m, ve+vf, cu, bE)
	vg = *(*int32)(unsafe.Add(a, uint32(p)+52))
	kC = vg + bE
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = kC
	vh = *(*int32)(unsafe.Add(a, uint32(p)))
	vi = 0
	*(*uint8)(unsafe.Add(a, uint32(vh+kC))) = uint8(vi)
	goto m
s:
	lK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if lK != 0 {
		goto eY
	}
eZ:
	gF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lM = 0
	if base.B2i32(gF == lM)|base.B2i32(gF == 25542640) == lM {
		goto e0
	}
e1:
	dP = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lN = 0
	if base.B2i32(dP == 25542640)|base.B2i32(dP == lN)|base.B2i32(dP == C+20) == lN {
		goto e2
	}
e3:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(C)+84)) = lO
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = lO
	xc = *(*int32)(unsafe.Add(a, uint32(C)+96))
	if base.B2i32(C == 25542640)|base.B2i32(xc != 19700503) != 0 {
		goto ay
	}
	xd = *(*int32)(unsafe.Add(a, uint32(C)+100))
	if xd != 19641227 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto ay
e4:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	dL = d + 44
	*(*int32)(unsafe.Add(a, uint32(dL))) = 25837860
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+4)))
	if w4&4 == 0 {
		goto az
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	lC = w5 - 4
	w6 = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = w6 - 1
	*(*int32)(unsafe.Add(a, uint32(lC))) = lD
	if lD != 0 {
		goto az
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	lE = w7 - 4
	if lE == 25542640 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, lE)
	a = m.M
	b = m.StepsLeft
az:
	if q == 0 {
		goto aA
	}
	lF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if lF != 0 {
		goto e5
	}
e6:
	gE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	lH = 0
	if base.B2i32(gE == lH)|base.B2i32(gE == 25542640) == lH {
		goto e7
	}
e8:
	dN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	lI = 0
	if base.B2i32(dN == 25542640)|base.B2i32(dN == lI)|base.B2i32(dN == q+20) == lI {
		goto e9
	}
fa:
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = lJ
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = lJ
	w9 = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if base.B2i32(q == 25542640)|base.B2i32(w9 != 19700503) != 0 {
		goto aA
	}
	xa = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if xa != 19641227 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
aA:
	goto s
eC:
	vk = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if -1610612737 < vk {
		goto bM
	}
	vl = *(*int32)(unsafe.Add(a, uint32(C)+108))
	if vl < 8 {
		goto bM
	}
	vm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < vm {
		goto s
	}
	kD = d + 2486
	kE = d + 50
	aM = jr
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 0
	vn = m.G0
	cw = vn - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ap
	if l2 == ap {
		q = ap
		goto j
	}
	vo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < vo {
		q = ap
		goto j
	}
	if C == 0 {
		goto fc
	}
	if aM < 0 {
		goto bN
	}
	vp = *(*int32)(unsafe.Add(a, uint32(C)+108))
	if vp <= aM {
		goto bN
	}
	gn = *(*int32)(unsafe.Add(a, uint32(C)+88))
	kF = int32(uint32(gn) >> 28)
	if 14 < uint32(kF) {
		q = ap
		goto j
	}
	gp = int32(1) << (uint(kF) % 32)
	if gp&16579 == 0 {
		goto fd
	}
	m.StepsLeft = b - 1
	vu = Fn8839(m, ap, C, l2)
	a = m.M
	b = m.StepsLeft
	q = vu
j:
	m.G0 = cw + 16
	vC = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(vC)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 25837860
	if q == 0 {
		goto fe
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+88))
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF)>>28))+uint32(_consts[55]))))
	switch vH {
	case 0:
		goto ff
	default:
		goto e4
	case 8:
		goto fg
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto s
fc:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	q = ap
	goto j
bN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	q = ap
	goto j
fh:
	vv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kI = 12
	m.StepsLeft = b - 1
	vw = Fn8892(m, vv+20, gn, aM, cw+kI)
	a = m.M
	b = m.StepsLeft
	vx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	vz = *(*int32)(unsafe.Add(a, uint32(C+kI)))
	vA = *(*int32)(unsafe.Add(a, uint32(C+16)))
	m.StepsLeft = b - 1
	vB = Fn8846(m, vx, vw, vy, aM, vz, vA, 0, ap, l2)
	a = m.M
	b = m.StepsLeft
	q = vB
	goto j
fd:
	if gp&52 != 0 {
		goto fh
	}
	if gp&768 == 0 {
		q = ap
		goto j
	}
	kG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	vq = Fn8894(m, kG+20, gn, aM)
	a = m.M
	b = m.StepsLeft
	kH = 0
	vr = *(*int32)(unsafe.Add(a, uint32(C+12)))
	vs = *(*int32)(unsafe.Add(a, uint32(C+16)))
	m.StepsLeft = b - 1
	vt = Fn8846(m, kG, vq, kH, aM, vr, vs, kH, ap, l2)
	a = m.M
	b = m.StepsLeft
	q = vt
	goto j
fe:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	dA = d + 44
	*(*int32)(unsafe.Add(a, uint32(dA))) = 25837860
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+4)))
	if vD&4 == 0 {
		goto aB
	}
	vE = *(*int32)(unsafe.Add(a, uint32(dA)+16))
	kJ = vE - 4
	vF = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = vF - 1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kK
	if kK != 0 {
		goto aB
	}
	vG = *(*int32)(unsafe.Add(a, uint32(dA)+16))
	kL = vG - 4
	if kL == 25542640 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, kL)
	a = m.M
	b = m.StepsLeft
aB:
	goto s
a:
	wQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < wQ {
		goto K
	}
	wR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+2484)) = uint16(wR)
	lq = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+2480)) = lq
	gC = 0
	m.StepsLeft = b - 1
	Fn9276(m, l0, d+44, gC, gC, d+2480, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+2480)) = lq
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2484)))
	if wS&4 == gC {
		goto K
	}
	wT = *(*int32)(unsafe.Add(a, uint32(d)+2496))
	lr = wT - 4
	wU = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = wU - 1
	*(*int32)(unsafe.Add(a, uint32(lr))) = ls
	if ls != 0 {
		goto K
	}
	wV = *(*int32)(unsafe.Add(a, uint32(d)+2496))
	lt = wV - 4
	if lt == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, lt)
	a = m.M
	b = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 25837860
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if wW&4 == 0 {
		goto aC
	}
	wX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	lu = wX - 4
	wY = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = wY - 1
	*(*int32)(unsafe.Add(a, uint32(lu))) = lv
	if lv != 0 {
		goto aC
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	lw = wZ - 4
	if lw == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, lw)
	a = m.M
	b = m.StepsLeft
aC:
	lx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if lx != 0 {
		goto fi
	}
fj:
	gD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	lz = 0
	if base.B2i32(gD == lz)|base.B2i32(gD == 25542640) == lz {
		goto fk
	}
fl:
	dK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	lA = 0
	if base.B2i32(dK == 25542640)|base.B2i32(dK == lA)|base.B2i32(dK == q+20) == lA {
		goto fm
	}
fn:
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = lB
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = lB
	w1 = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if base.B2i32(q == 25542640)|base.B2i32(w1 != 19700503) != 0 {
		goto bO
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if w2 != 19641227 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
bO:
	w3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w3 {
		goto s
	}
	if uint32(aM) < 7 {
		aM = aM + 1
		goto fb
	}
	goto s
fg:
	wh = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+2484)) = uint16(wh)
	*(*int32)(unsafe.Add(a, uint32(d)+2480)) = 25837860
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d)+2604)) = R
	dF = d + 2604
	wi = m.G0
	dG = wi - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = R
	if l2 == R {
		ak = R
		goto c
	}
	wj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < wj {
		ak = R
		goto c
	}
	if q == 0 {
		goto fo
	}
	wk = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if wk <= R {
		goto fp
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)+88))
	switch int32(uint32(cy) >> 28) {
	case 0, 6:
		goto fq
	case 1, 7, 14:
		goto fr
	case 2, 4, 5:
		goto fs
	case 3:
		goto ft
	case 8, 9:
		goto fu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	ak = R
c:
	m.G0 = dG + 16
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak
	wu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if wu <= 0 {
		goto fv
	}
	wI = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2484)) = uint16(wI)
	*(*int64)(unsafe.Add(a, uint32(d)+2492)) = 0
fw:
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if wJ&4 == 0 {
		goto aD
	}
	wK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ll = wK - 4
	wL = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = wL - 1
	*(*int32)(unsafe.Add(a, uint32(ll))) = lm
	if lm != 0 {
		goto aD
	}
	wM = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ln = wM - 4
	if ln == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, ln)
	a = m.M
	b = m.StepsLeft
aD:
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2484)))
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(gz)
	gA = base.I32_extend16_s(gz)
	if gz&2 == 0 {
		goto fx
	}
	lo = gA >> 5 << 1
	if lo != 0 {
		goto fy
	}
fz:
	if gA&4 == 0 {
		goto a
	}
	wO = *(*int32)(unsafe.Add(a, uint32(d)+2496))
	gB = wO - 4
	wP = *(*int32)(unsafe.Add(a, uint32(gB)))
	lp = wP - 1
	*(*int32)(unsafe.Add(a, uint32(gB))) = lp
	if lp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
	goto a
ff:
	vI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+2484)) = uint16(vI)
	*(*int32)(unsafe.Add(a, uint32(d)+2480)) = 25837860
	dB = 0
	vJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dB < vJ {
		aq = dB
		aN = dB
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bF&-268435456 == 1610612736 {
		goto fA
	}
	if uint32(bF) <= 268435455 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	aq = 0
	aN = dB
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aN
	vS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if vS <= 0 {
		goto fC
	}
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2484)))
	if v6&4 == 0 {
		goto bP
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(d)+2496))
	gu = v7 - 4
	v8 = *(*int32)(unsafe.Add(a, uint32(gu)))
	k2 = v8 - 1
	*(*int32)(unsafe.Add(a, uint32(gu))) = k2
	if k2 != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
bP:
	v9 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2484)) = uint16(v9)
	*(*int64)(unsafe.Add(a, uint32(d)+2492)) = 0
fD:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if wa&4 == 0 {
		goto aE
	}
	wb = *(*int32)(unsafe.Add(a, uint32(d)+60))
	k3 = wb - 4
	wc = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = wc - 1
	*(*int32)(unsafe.Add(a, uint32(k3))) = k4
	if k4 != 0 {
		goto aE
	}
	wd = *(*int32)(unsafe.Add(a, uint32(d)+60))
	k5 = wd - 4
	if k5 == 25542640 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, k5)
	a = m.M
	b = m.StepsLeft
aE:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2484)))
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(gv)
	gw = base.I32_extend16_s(gv)
	if gv&2 == 0 {
		goto fE
	}
	k6 = gw >> 5 << 1
	if k6 != 0 {
		goto fF
	}
fG:
	if gw&4 == 0 {
		goto a
	}
	wf = *(*int32)(unsafe.Add(a, uint32(d)+2496))
	gx = wf - 4
	wg = *(*int32)(unsafe.Add(a, uint32(gx)))
	k7 = wg - 1
	*(*int32)(unsafe.Add(a, uint32(gx))) = k7
	if k7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, gx)
	a = m.M
	b = m.StepsLeft
	goto a
fA:
	gq = bF & 268435455
	kM = *(*int32)(unsafe.Add(a, uint32(dC)+48))
	if gq < kM {
		goto fH
	}
	vL = *(*int32)(unsafe.Add(a, uint32(dC)+28))
	aj = vL + (gq-kM)<<1
fI:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bG&64512 != 56320 {
		goto fJ
	}
	if uint32(bG) <= 57326 {
		goto fK
	}
	if uint32(bG) <= 57342 {
		goto fL
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	aq = vO | vP<<16
	aN = aj + 6
	goto t
fH:
	vK = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	aj = vK + gq<<1
	goto fI
fJ:
	if bG != 0 {
		goto fM
	}
	kO = aj
fN:
	aq = (kO - aj) >> 1
	aN = aj
	goto t
fM:
	kN = aj
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = kN + 2
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(gr))))
	if vM != 0 {
		kN = gr
		goto fO
	}
	kO = gr
	goto fN
fK:
	aq = bG & 1023
	aN = aj + 2
	goto t
fL:
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	aq = vN | bG<<16 + 537985024
	aN = aj + 4
	goto t
fB:
	if bF != 0 {
		goto fP
	}
	gs = 25856192
fQ:
	vR = *(*int32)(unsafe.Add(a, uint32(gs)))
	aq = vR
	aN = gs + 4
	goto t
fP:
	vQ = *(*int32)(unsafe.Add(a, uint32(dC)+24))
	gs = vQ + bF<<2
	goto fQ
fC:
	*(*int32)(unsafe.Add(a, uint32(d)+2604)) = aN
	Y = d + 2480
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if dD&16 == 0 {
		goto fR
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN
	goto fD
fR:
	dE = *(*int32)(unsafe.Add(a, uint32(d+2604)))
	if dE == 0 {
		goto fS
	}
	kS = -1
	kT = base.B2i32(aq == kS)
	if kT&0|base.B2i32(aq < kS) == 0 {
		goto fT
	}
fU:
	if dD&4 == 0 {
		goto aG
	}
	vY = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	kU = vY - 4
	vZ = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = vZ - 1
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	if kV != 0 {
		goto aG
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	kW = v0 - 4
	if kW == 25542640 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, kW)
	a = m.M
	b = m.StepsLeft
aG:
	v1 = 1
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(v1)
	*(*int64)(unsafe.Add(a, uint32(Y)+12)) = 0
	goto aF
fS:
	if dD&4 == 0 {
		goto aH
	}
	vT = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	kP = vT - 4
	vU = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = vU - 1
	*(*int32)(unsafe.Add(a, uint32(kP))) = kQ
	if kQ != 0 {
		goto aH
	}
	vV = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	kR = vV - 4
	if kR == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, kR)
	a = m.M
	b = m.StepsLeft
aH:
	vW = 2
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(vW)
	goto aF
bQ:
	if dD&4 == 0 {
		goto aI
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	kX = v2 - 4
	v3 = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = v3 - 1
	*(*int32)(unsafe.Add(a, uint32(kX))) = kY
	if kY != 0 {
		goto aI
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	kZ = v4 - 4
	if kZ == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, kZ)
	a = m.M
	b = m.StepsLeft
aI:
	if aq == -1 {
		goto fV
	}
	cx = aq
fW:
	if cx <= 1023 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cx
	k1 = 65512
fY:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dE
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(k1)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cx + 1
	goto aF
fT:
	if kT|0 != 0 {
		goto bQ
	}
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(dE+aq<<1))))
	if vX == 0 {
		goto bQ
	}
	goto fU
fV:
	gt = 0
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = gt + 2
	v5 = int32(*(*uint16)(unsafe.Add(a, uint32(dE+gt))))
	if v5 != 0 {
		gt = k0
		goto fZ
	}
	cx = (k0 - 2) >> 1
	goto fW
fX:
	k1 = cx<<5 | 8
	goto fY
fE:
	Ik = *(*int64)(unsafe.Add(a, uint32(d)+2492))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Ik
	if 0 <= gw {
		goto a
	}
	we = *(*int32)(unsafe.Add(a, uint32(d)+2488))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = we
	goto a
fF:
	base.MemoryCopy(m, kE, kD, k6)
	goto fG
fo:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	ak = R
	goto c
fp:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	ak = R
	goto c
fr:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	ak = R
	goto c
ft:
	m.StepsLeft = b - 1
	wt = Fn8843(m, q, cy, R, dF, l2)
	a = m.M
	b = m.StepsLeft
	ak = wt
	goto c
fu:
	wq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	wr = Fn8894(m, wq+20, cy, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ws = Fn8843(m, q, wr, R, dF, l2)
	a = m.M
	b = m.StepsLeft
	ak = ws
	goto c
fs:
	wn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	wo = Fn8892(m, wn+20, cy, R, dG+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wp = Fn8843(m, q, wo, R, dF, l2)
	a = m.M
	b = m.StepsLeft
	ak = wp
	goto c
fq:
	wl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	wm = Fn8876(m, wl+20, cy, dF)
	a = m.M
	b = m.StepsLeft
	ak = wm
	goto c
fv:
	*(*int32)(unsafe.Add(a, uint32(d)+2612)) = ak
	Z = d + 2480
	cz = *(*int32)(unsafe.Add(a, uint32(d)+2604))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if dH&16 == 0 {
		goto f0
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	goto fw
f0:
	dI = *(*int32)(unsafe.Add(a, uint32(d+2612)))
	if dI == 0 {
		goto f1
	}
	lb = -1
	lc = base.B2i32(cz == lb)
	if lc&0|base.B2i32(cz < lb) == 0 {
		goto f2
	}
f3:
	if dH&4 == 0 {
		goto aK
	}
	wA = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ld = wA - 4
	wB = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = wB - 1
	*(*int32)(unsafe.Add(a, uint32(ld))) = le
	if le != 0 {
		goto aK
	}
	wC = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	lf = wC - 4
	if lf == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, lf)
	a = m.M
	b = m.StepsLeft
aK:
	wD = 1
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(wD)
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = 0
	goto aJ
f1:
	if dH&4 == 0 {
		goto aL
	}
	wv = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	k8 = wv - 4
	ww = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = ww - 1
	*(*int32)(unsafe.Add(a, uint32(k8))) = k9
	if k9 != 0 {
		goto aL
	}
	wx = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	la = wx - 4
	if la == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, la)
	a = m.M
	b = m.StepsLeft
aL:
	wy = 2
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(wy)
	goto aJ
bR:
	if dH&4 == 0 {
		goto aM
	}
	wE = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	lg = wE - 4
	wF = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = wF - 1
	*(*int32)(unsafe.Add(a, uint32(lg))) = lh
	if lh != 0 {
		goto aM
	}
	wG = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	li = wG - 4
	if li == 25542640 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, li)
	a = m.M
	b = m.StepsLeft
aM:
	if cz == -1 {
		goto f4
	}
	cA = cz
f5:
	if cA <= 1023 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cA
	lk = 65512
f7:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = dI
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(lk)
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cA + 1
	goto aJ
f2:
	if lc|0 != 0 {
		goto bR
	}
	wz = int32(*(*uint16)(unsafe.Add(a, uint32(dI+cz<<1))))
	if wz == 0 {
		goto bR
	}
	goto f3
f4:
	gy = 0
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = gy + 2
	wH = int32(*(*uint16)(unsafe.Add(a, uint32(dI+gy))))
	if wH != 0 {
		gy = lj
		goto f8
	}
	cA = (lj - 2) >> 1
	goto f5
f6:
	lk = cA<<5 | 8
	goto f7
fx:
	Il = *(*int64)(unsafe.Add(a, uint32(d)+2492))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Il
	if 0 <= gA {
		goto a
	}
	wN = *(*int32)(unsafe.Add(a, uint32(d)+2488))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = wN
	goto a
fy:
	base.MemoryCopy(m, kE, kD, lo)
	goto fz
fi:
	dJ = lx
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(dJ)+64))
	*(*int32)(unsafe.Add(a, uint32(dJ)+64)) = w0 - 1
	ly = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	if ly != 0 {
		dJ = ly
		goto f9
	}
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
	goto fl
fm:
	m.StepsLeft = b - 1
	Fn1062(m, dK)
	a = m.M
	b = m.StepsLeft
	goto fn
e5:
	dM = lF
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(dM)+64))
	*(*int32)(unsafe.Add(a, uint32(dM)+64)) = w8 - 1
	lG = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if lG != 0 {
		dM = lG
		goto ga
	}
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn1062(m, gE)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
	goto fa
eY:
	dO = lK
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	*(*int32)(unsafe.Add(a, uint32(dO)+64)) = xb - 1
	lL = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if lL != 0 {
		dO = lL
		goto gb
	}
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
	goto e1
e2:
	m.StepsLeft = b - 1
	Fn1062(m, dP)
	a = m.M
	b = m.StepsLeft
	goto e3
eD:
	dQ = lR
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = *(*int32)(unsafe.Add(a, uint32(dQ)+64))
	*(*int32)(unsafe.Add(a, uint32(dQ)+64)) = xg - 1
	lS = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	if lS != 0 {
		dQ = lS
		goto gc
	}
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn1062(m, gG)
	a = m.M
	b = m.StepsLeft
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn1062(m, dR)
	a = m.M
	b = m.StepsLeft
	goto eI
as:
	dS = 0
	m.StepsLeft = b - 1
	H = Fn8848(m, dS, dS, gH, dS, c)
	a = m.M
	b = m.StepsLeft
	xm = *(*int32)(unsafe.Add(a, uint32(c)))
	if dS < xm {
		goto L
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2668)) = cB
	*(*int32)(unsafe.Add(a, uint32(f)+2620)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+2624)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(f)+2616)) = f + 2625
	ar = f + 2616
	xn = m.G0
	y = xn - 352
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(ar)+52)) = cB
	xo = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*uint8)(unsafe.Add(a, uint32(xo))) = uint8(cB)
	m.StepsLeft = b - 1
	xp = Fn8440(m, ar, 25869124, -1, c)
	a = m.M
	b = m.StepsLeft
	xq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB < xq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(y)+332)) = 0
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch xr {
	case 0:
		gI = 8637602
		goto aO
	case 1:
		goto gd
	case 2:
		goto ge
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	gH = E + 19
	goto as
dY:
	xl = *(*int32)(unsafe.Add(a, uint32(E)+28))
	lX = *(*int32)(unsafe.Add(a, uint32(xl)+4))
	if lX != 0 {
		goto gf
	}
	lY = 8637602
gg:
	gH = lY
	goto as
gf:
	lY = lX
	goto gg
L:
	if H == 0 {
		goto aP
	}
	pR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if pR != 0 {
		goto gh
	}
gi:
	ij = *(*int32)(unsafe.Add(a, uint32(H)+8))
	pT = 0
	if base.B2i32(ij == pT)|base.B2i32(ij == 25542640) == pT {
		goto gj
	}
gk:
	eE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	pU = 0
	if base.B2i32(eE == 25542640)|base.B2i32(eE == pU)|base.B2i32(eE == H+20) == pU {
		goto gl
	}
gm:
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(H)+84)) = pV
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = pV
	DA = *(*int32)(unsafe.Add(a, uint32(H)+96))
	if base.B2i32(H == 25542640)|base.B2i32(DA != 19700503) != 0 {
		goto aP
	}
	DB = *(*int32)(unsafe.Add(a, uint32(H)+100))
	if DB != 19641227 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
aP:
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2488)))
	if DC == 0 {
		goto bS
	}
	pW = *(*int32)(unsafe.Add(a, uint32(f)+2480))
	if pW == 25542640 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn1062(m, pW)
	a = m.M
	b = m.StepsLeft
bS:
	DD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < DD {
		u = D
		U = E
		t = c
		o = f
		bk = al
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+2616)) = 0
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch DE {
	case 0:
		eF = 8637602
		goto M
	case 1:
		goto gn
	case 2:
		goto gp
	default:
		goto z
	}
gq:
	xx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < xx {
		goto u
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2612)) = dU
	*(*int32)(unsafe.Add(a, uint32(f)+2532)) = dU
	*(*int32)(unsafe.Add(a, uint32(f)+2552)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+2548)) = 25870912
	xy = *(*int32)(unsafe.Add(a, uint32(f)+2480))
	*(*uint8)(unsafe.Add(a, uint32(xy))) = uint8(dU)
	I = f + 2480
	cC = 25869153
	bH = 8
	gN = m.G0
	aD = gN + -64
	m.G0 = aD
	xz = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU < xz {
		n = I
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+52))
	mf = gO + cD
	if mf == cC {
		goto gr
	}
	if base.B2i32(uint32(cC) < uint32(gO))|base.B2i32(uint32(mf) <= uint32(cC)) != 0 {
		goto bT
	}
	xC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bH < xC-cD {
		goto bT
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+60)) = gP
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aD)+16)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = gN + -47
	m.StepsLeft = b - 1
	xD = Fn8440(m, gN+-56, cC, bH, c)
	a = m.M
	b = m.StepsLeft
	xE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	xF = *(*int32)(unsafe.Add(a, uint32(aD)+60))
	m.StepsLeft = b - 1
	gQ = Fn8440(m, I, xE, xF, c)
	a = m.M
	b = m.StepsLeft
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if xG == gP {
		n = gQ
		goto o
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if mh == 25542640 {
		n = gQ
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, mh)
	a = m.M
	b = m.StepsLeft
	n = gQ
o:
	m.G0 = aD - -64
	xN = *(*int32)(unsafe.Add(a, uint32(n)+52))
	aT = xN + 2
	mk = 0
	xO = *(*int32)(unsafe.Add(a, uint32(c)))
	if mk < xO {
		gY = mk
		goto aQ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aT <= bI {
		gY = 1
		goto aQ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(n)+52))
	dV = gR + 1
	bJ = aT + bI
	if base.B2i32(bJ <= aT)|base.B2i32(bJ <= 0) != 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	gS = Fn1061(m, bJ)
	a = m.M
	b = m.StepsLeft
	if gS == 0 {
		goto bU
	}
	if gR < 0 {
		goto bV
	}
	if dV < bI {
		goto gs
	}
	gT = bI
gt:
	if gT < bJ {
		goto gu
	}
	gU = bJ
gv:
	if gU == 0 {
		goto bV
	}
	xP = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, gS, xP, gU)
bV:
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if xQ == 0 {
		goto bW
	}
	ml = *(*int32)(unsafe.Add(a, uint32(n)))
	if ml == 25542640 {
		goto bW
	}
	m.StepsLeft = b - 1
	Fn1062(m, ml)
	a = m.M
	b = m.StepsLeft
bW:
	mm = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(mm)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(n))) = gS
	gZ = mm
bX:
	if gZ != 0 {
		goto gw
	}
gx:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+2616))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+2668))
	g0 = m.G0
	aE = g0 + -64
	m.G0 = aE
	xY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < xY {
		r = n
		goto d
	}
	mq = 0
	if bn|base.B2i32(dW == mq) != 0 {
		goto gy
	}
	mr = mq
gz:
	if mr == 0 {
		goto gA
	}
	if dW < 0 {
		goto gB
	}
	aF = dW
gC:
	if aF <= 0 {
		r = n
		goto d
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(n)))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+52))
	ms = g1 + cE
	if ms == bn {
		goto gD
	}
	if base.B2i32(uint32(bn) < uint32(g1))|base.B2i32(uint32(ms) <= uint32(bn)) != 0 {
		goto bY
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aF < x2-cE {
		goto bY
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+60)) = g2
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aE)+16)) = uint16(g2)
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = g0 + -47
	m.StepsLeft = b - 1
	x3 = Fn8440(m, g0+-56, bn, aF, c)
	a = m.M
	b = m.StepsLeft
	x4 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	x5 = *(*int32)(unsafe.Add(a, uint32(aE)+60))
	m.StepsLeft = b - 1
	g3 = Fn8440(m, n, x4, x5, c)
	a = m.M
	b = m.StepsLeft
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if x6 == g2 {
		r = g3
		goto d
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if mu == 25542640 {
		r = g3
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, mu)
	a = m.M
	b = m.StepsLeft
	r = g3
d:
	m.G0 = aE - -64
	yd = *(*int32)(unsafe.Add(a, uint32(r)+52))
	aU = yd + 2
	mx = 0
	ye = *(*int32)(unsafe.Add(a, uint32(c)))
	if mx < ye {
		hb = mx
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aU <= bK {
		hb = 1
		goto aR
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(r)+52))
	dX = g4 + 1
	bL = aU + bK
	if base.B2i32(bL <= aU)|base.B2i32(bL <= 0) != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	g5 = Fn1061(m, bL)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		goto bZ
	}
	if g4 < 0 {
		goto b0
	}
	if dX < bK {
		goto gE
	}
	g6 = bK
gF:
	if g6 < bL {
		goto gG
	}
	g7 = bL
gH:
	if g7 == 0 {
		goto b0
	}
	yf = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, g5, yf, g7)
b0:
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if yg == 0 {
		goto b1
	}
	my = *(*int32)(unsafe.Add(a, uint32(r)))
	if my == 25542640 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn1062(m, my)
	a = m.M
	b = m.StepsLeft
b1:
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(mz)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(r))) = g5
	hc = mz
b2:
	if hc != 0 {
		goto gI
	}
gJ:
	cF = 25869188
	bM = 11
	hd = m.G0
	aG = hd + -64
	m.G0 = aG
	yo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < yo {
		goto p
	}
	he = *(*int32)(unsafe.Add(a, uint32(r)))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+52))
	mD = he + cG
	if mD == cF {
		goto gK
	}
	if base.B2i32(uint32(cF) < uint32(he))|base.B2i32(uint32(mD) <= uint32(cF)) != 0 {
		goto b3
	}
	yr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bM < yr-cG {
		goto b3
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+60)) = hf
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aG)+16)) = uint16(hf)
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = hd + -47
	m.StepsLeft = b - 1
	ys = Fn8440(m, hd+-56, cF, bM, c)
	a = m.M
	b = m.StepsLeft
	yt = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	yu = *(*int32)(unsafe.Add(a, uint32(aG)+60))
	m.StepsLeft = b - 1
	yv = Fn8440(m, r, yt, yu, c)
	a = m.M
	b = m.StepsLeft
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if yw == hf {
		goto p
	}
	mF = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if mF == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, mF)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = aG - -64
	yD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < yD {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(f)+2480))
	J = f + 2548
	aa = f + 2612
	yE = m.G0
	K = yE - 144
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 25839704
	yF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < yF {
		goto N
	}
	if hg == 0 {
		goto gL
	}
	mI = K + 32
	base.MemoryFill(m, mI, int32(0), int32(112))
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	if yG != 0 {
		goto gM
	}
	mJ = H
gN:
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, mJ, K+12, K+4, aa)
	a = m.M
	b = m.StepsLeft
gO:
	mK = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if mK != 0 {
		goto gP
	}
gQ:
	hh = *(*int32)(unsafe.Add(a, uint32(K)+40))
	mM = 0
	if base.B2i32(hh == mM)|base.B2i32(hh == 25542640) == mM {
		goto gR
	}
gS:
	dZ = *(*int32)(unsafe.Add(a, uint32(K)+48))
	mN = 0
	if base.B2i32(dZ == 25542640)|base.B2i32(dZ == mN)|base.B2i32(dZ == K+52) == mN {
		goto gT
	}
gU:
	yK = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if yK != 19700503 {
		goto N
	}
	yL = *(*int32)(unsafe.Add(a, uint32(K)+132))
	if yL != 19641227 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, K+32)
	a = m.M
	b = m.StepsLeft
N:
	m.G0 = K + 144
	yM = m.G0
	A = yM - 80
	m.G0 = A
	mO = 25871440
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = mO
	yN = 456
	*(*uint16)(unsafe.Add(a, uint32(A)+20)) = uint16(yN)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = 15
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = mO
	hi = *(*int32)(unsafe.Add(a, uint32(J)+4))
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(hi)+60)))
	if uint32(yO) <= 31 {
		goto gV
	}
	d1 = hi
gW:
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+124)))
	if uint32(yY) <= 31 {
		goto gX
	}
	d3 = d1
gY:
	y8 = int32(*(*uint16)(unsafe.Add(a, uint32(d3)+188)))
	if uint32(y8) <= 31 {
		goto gZ
	}
	d5 = d3
g0:
	zi = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+252)))
	if uint32(zi) <= 31 {
		goto g1
	}
	d7 = d5
g2:
	zs = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+316)))
	if uint32(zs) <= 31 {
		goto g3
	}
	d9 = d7
g4:
	zC = int32(*(*uint16)(unsafe.Add(a, uint32(d9)+380)))
	if uint32(zC) <= 31 {
		goto g5
	}
	eb = d9
g6:
	zM = int32(*(*uint16)(unsafe.Add(a, uint32(eb)+444)))
	if uint32(zM) <= 31 {
		goto g7
	}
	ed = eb
g8:
	zW = int32(*(*uint16)(unsafe.Add(a, uint32(ed)+508)))
	if uint32(zW) <= 31 {
		goto g9
	}
	ef = ed
ha:
	z6 = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+572)))
	if uint32(z6) <= 31 {
		goto hb
	}
	eh = ef
hc:
	Ag = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+636)))
	if uint32(Ag) <= 31 {
		goto hd
	}
	ej = eh
he:
	Aq = int32(*(*uint16)(unsafe.Add(a, uint32(ej)+700)))
	if uint32(Aq) <= 31 {
		goto hf
	}
	el = ej
hg:
	AA = int32(*(*uint16)(unsafe.Add(a, uint32(el)+764)))
	if uint32(AA) <= 31 {
		goto hh
	}
	en = el
hi:
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(en)+828)))
	if uint32(AK) <= 31 {
		goto hj
	}
	ep = en
hk:
	AU = int32(*(*uint16)(unsafe.Add(a, uint32(ep)+892)))
	if uint32(AU) <= 31 {
		goto hl
	}
	er = ep
hm:
	A4 = int32(*(*uint16)(unsafe.Add(a, uint32(er)+956)))
	if uint32(A4) <= 31 {
		goto hn
	}
	hN = er
ho:
	Be = int32(*(*uint16)(unsafe.Add(a, uint32(hN)+1020)))
	if uint32(Be) <= 31 {
		goto hp
	}
hq:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 25837860
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+20)))
	if Bn&4 == 0 {
		goto aS
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(A)+32))
	oD = Bo - 4
	Bp = *(*int32)(unsafe.Add(a, uint32(oD)))
	oE = Bp - 1
	*(*int32)(unsafe.Add(a, uint32(oD))) = oE
	if oE != 0 {
		goto aS
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(A)+32))
	oF = Bq - 4
	if oF == 25542640 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn1062(m, oF)
	a = m.M
	b = m.StepsLeft
aS:
	m.G0 = A + 80
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2612)) = oG
	*(*int32)(unsafe.Add(a, uint32(f)+2608)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+2604)) = 25871008
	Br = 25869200
	eu = f + 2604
	Bs = m.G0
	L = Bs - 144
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 25839704
	Bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if oG < Bt {
		goto aT
	}
	oH = L + 32
	base.MemoryFill(m, oH, int32(0), int32(112))
	Bu = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if Bu != 0 {
		goto hr
	}
	oI = H
hs:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, oI, L+12, L+4, aa)
	a = m.M
	b = m.StepsLeft
ht:
	oJ = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if oJ != 0 {
		goto hu
	}
hv:
	hQ = *(*int32)(unsafe.Add(a, uint32(L)+40))
	oL = 0
	if base.B2i32(hQ == oL)|base.B2i32(hQ == 25542640) == oL {
		goto hw
	}
hx:
	ew = *(*int32)(unsafe.Add(a, uint32(L)+48))
	oM = 0
	if base.B2i32(ew == 25542640)|base.B2i32(ew == oM)|base.B2i32(ew == L+52) == oM {
		goto hy
	}
hz:
	By = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if By != 19700503 {
		goto aT
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(L)+132))
	if Bz != 19641227 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1062(m, L+32)
	a = m.M
	b = m.StepsLeft
aT:
	m.G0 = L + 144
	oN = m.G0
	w = oN + -64
	m.G0 = w
	oO = oN + -58
	cX = 0
	cY = 1224
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	hR = oP + cY
	oQ = hR - 140
	BA = int32(*(*uint16)(unsafe.Add(a, uint32(oQ))))
	if uint32(BA) <= 31 {
		goto hB
	}
	hU = oP
hC:
	bb = hU + cY
	hV = bb - 76
	BS = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	if uint32(BS) <= 31 {
		goto hD
	}
	pc = hU
hE:
	aO = pc + cY
	hY = aO - 12
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
	if 31 < uint32(B6) {
		goto v
	}
	B7 = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(B7)
	*(*int32)(unsafe.Add(a, uint32(w))) = 25837860
	pd = 0
	m.StepsLeft = b - 1
	pe = Fn8750(m, w, aO-80, pd)
	a = m.M
	b = m.StepsLeft
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	if B8&4 == pd {
		goto aU
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	pf = B9 - 4
	Ca = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = Ca - 1
	*(*int32)(unsafe.Add(a, uint32(pf))) = pg
	if pg != 0 {
		goto aU
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	ph = Cb - 4
	if ph == 25542640 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, ph)
	a = m.M
	b = m.StepsLeft
aU:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	*(*uint16)(unsafe.Add(a, uint32(hY))) = uint16(hZ)
	h0 = base.I32_extend16_s(hZ)
	if hZ&2 != 0 {
		goto hF
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Cg
	Ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(aO-4))) = Ch
	if 0 <= h0 {
		goto v
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aO-8))) = Ci
v:
	pn = cY + 192
	if pn != 4296 {
		cX = cX + 1
		cY = pn
		goto hA
	}
	m.G0 = w - -64
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2612)) = h1
	Cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if h1 < Cj {
		goto O
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	if Ck != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
O:
	Cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Cm {
		goto u
	}
	Cn = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(Cn)
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 25869172
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2532)) = h4
	Co = *(*int32)(unsafe.Add(a, uint32(f)+2480))
	*(*uint8)(unsafe.Add(a, uint32(Co))) = uint8(h4)
	O = f + 2480
	c0 = 25869153
	b4 = 8
	h5 = m.G0
	aH = h5 + -64
	m.G0 = aH
	Cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if h4 < Cp {
		v = O
		goto q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(O)))
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+52))
	po = h6 + c1
	if po == c0 {
		goto hH
	}
	if base.B2i32(uint32(c0) < uint32(h6))|base.B2i32(uint32(po) <= uint32(c0)) != 0 {
		goto b4
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if b4 < Cs-c1 {
		goto b4
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+60)) = h7
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aH)+16)) = uint16(h7)
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = h5 + -47
	m.StepsLeft = b - 1
	Ct = Fn8440(m, h5+-56, c0, b4, c)
	a = m.M
	b = m.StepsLeft
	Cu = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	Cv = *(*int32)(unsafe.Add(a, uint32(aH)+60))
	m.StepsLeft = b - 1
	h8 = Fn8440(m, O, Cu, Cv, c)
	a = m.M
	b = m.StepsLeft
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if Cw == h7 {
		v = h8
		goto q
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if pq == 25542640 {
		v = h8
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, pq)
	a = m.M
	b = m.StepsLeft
	v = h8
q:
	m.G0 = aH - -64
	CD = 47
	CE = *(*int32)(unsafe.Add(a, uint32(v)+52))
	m.StepsLeft = b - 1
	CF = Fn8438(m, v, CE+2, 0, c)
	a = m.M
	b = m.StepsLeft
	if CF != 0 {
		goto hI
	}
hJ:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+2616))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+2668))
	h9 = m.G0
	aI = h9 + -64
	m.G0 = aI
	CK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < CK {
		z = v
		goto e
	}
	pu = 0
	if bp|base.B2i32(ez == pu) != 0 {
		goto hK
	}
	pv = pu
hL:
	if pv == 0 {
		goto hM
	}
	if ez < 0 {
		goto hN
	}
	aJ = ez
hO:
	if aJ <= 0 {
		z = v
		goto e
	}
	ia = *(*int32)(unsafe.Add(a, uint32(v)))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	pw = ia + c2
	if pw == bp {
		goto hP
	}
	if base.B2i32(uint32(bp) < uint32(ia))|base.B2i32(uint32(pw) <= uint32(bp)) != 0 {
		goto b5
	}
	CO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aJ < CO-c2 {
		goto b5
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+60)) = ib
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aI)+16)) = uint16(ib)
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = h9 + -47
	m.StepsLeft = b - 1
	CP = Fn8440(m, h9+-56, bp, aJ, c)
	a = m.M
	b = m.StepsLeft
	CQ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	CR = *(*int32)(unsafe.Add(a, uint32(aI)+60))
	m.StepsLeft = b - 1
	ic = Fn8440(m, v, CQ, CR, c)
	a = m.M
	b = m.StepsLeft
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if CS == ib {
		z = ic
		goto e
	}
	py = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if py == 25542640 {
		z = ic
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, py)
	a = m.M
	b = m.StepsLeft
	z = ic
e:
	m.G0 = aI - -64
	CZ = 47
	C0 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	m.StepsLeft = b - 1
	C1 = Fn8438(m, z, C0+2, 0, c)
	a = m.M
	b = m.StepsLeft
	if C1 != 0 {
		goto hQ
	}
hR:
	c3 = 25869216
	b5 = 16
	id = m.G0
	aK = id + -64
	m.G0 = aK
	C6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < C6 {
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	pC = ie + c4
	if pC == c3 {
		goto hS
	}
	if base.B2i32(uint32(c3) < uint32(ie))|base.B2i32(uint32(pC) <= uint32(c3)) != 0 {
		goto b6
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if b5 < C9-c4 {
		goto b6
	}
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+60)) = ig
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aK)+16)) = uint16(ig)
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = id + -47
	m.StepsLeft = b - 1
	Da = Fn8440(m, id+-56, c3, b5, c)
	a = m.M
	b = m.StepsLeft
	Db = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	Dc = *(*int32)(unsafe.Add(a, uint32(aK)+60))
	m.StepsLeft = b - 1
	Dd = Fn8440(m, z, Db, Dc, c)
	a = m.M
	b = m.StepsLeft
	De = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	if De == ig {
		goto r
	}
	pE = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if pE == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, pE)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = aK - -64
	Dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if Dl <= 0 {
		goto hT
	}
hU:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 25869172
	eC = f + 52
	*(*int32)(unsafe.Add(a, uint32(eC))) = 25837860
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+4)))
	if Du&4 == 0 {
		goto u
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	pN = Dv - 4
	Dw = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = Dw - 1
	*(*int32)(unsafe.Add(a, uint32(pN))) = pO
	if pO != 0 {
		goto u
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	pP = Dx - 4
	if pP == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, pP)
	a = m.M
	b = m.StepsLeft
u:
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2624)))
	if Dy == 0 {
		goto L
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(f)+2616))
	if pQ == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, pQ)
	a = m.M
	b = m.StepsLeft
	goto L
aN:
	m.G0 = y + 352
	goto gq
aO:
	l5 = y - -64
	l6 = 25869153
	l7 = y + 332
	m.StepsLeft = b - 1
	Fn8865(m, l5, l6, l6, gI, l7)
	a = m.M
	b = m.StepsLeft
	l8 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+321)) = uint8(l8)
	l9 = *(*int32)(unsafe.Add(a, uint32(y)+332))
	if l9 <= l8 {
		goto hV
	}
	dT = l9
hW:
	if base.B2i32(dT == 2)|base.B2i32(dT <= 0) != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	goto aN
gd:
	gI = E + 19
	goto aO
ge:
	xs = *(*int32)(unsafe.Add(a, uint32(E)+28))
	lZ = *(*int32)(unsafe.Add(a, uint32(xs)+4))
	if lZ != 0 {
		goto hX
	}
	l4 = 8637602
hY:
	gI = l4
	goto aO
hX:
	l4 = lZ
	goto hY
hV:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = gJ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(gJ)
	gK = y + 17
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(y)+336)) = 25543276
	ma = 8
	*(*int32)(unsafe.Add(a, uint32(y)+340)) = y + ma
	*(*int32)(unsafe.Add(a, uint32(y)+348)) = ma
	*(*int32)(unsafe.Add(a, uint32(y)+344)) = 25869153
	Im = *(*int64)(unsafe.Add(a, uint32(y)+344))
	*(*int64)(unsafe.Add(a, uint32(y))) = Im
	m.StepsLeft = b - 1
	Fn8629(m, l5, y, y+336, l7)
	a = m.M
	b = m.StepsLeft
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if xt == gJ {
		goto b7
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if mb == 25542640 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn1062(m, mb)
	a = m.M
	b = m.StepsLeft
b7:
	gL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = gL
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ar)+8)) = uint8(mc)
	gM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if gK != gM {
		goto hZ
	}
	md = f + 2625
	*(*int32)(unsafe.Add(a, uint32(ar))) = md
	if gL != 0 {
		goto h0
	}
h1:
	xv = *(*int32)(unsafe.Add(a, uint32(y)+60))
	*(*int32)(unsafe.Add(a, uint32(ar)+52)) = xv
	me = 0
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = me
	if mc == me {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn1062(m, gM)
	a = m.M
	b = m.StepsLeft
b8:
	xw = *(*int32)(unsafe.Add(a, uint32(y)+332))
	dT = xw
	goto hW
hZ:
	*(*int32)(unsafe.Add(a, uint32(ar))) = gM
	xu = *(*int32)(unsafe.Add(a, uint32(y)+60))
	*(*int32)(unsafe.Add(a, uint32(ar)+52)) = xu
	goto b8
h0:
	base.MemoryCopy(m, md, gK, gL)
	goto h1
gr:
	xA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if !(xA-cD <= bH) {
		mg = bH + cD
		*(*int32)(unsafe.Add(a, uint32(I)+52)) = mg
		xB = 0
		*(*uint8)(unsafe.Add(a, uint32(mg+gO))) = uint8(xB)
		n = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	n = I
	goto o
bT:
	mi = 0
	m.StepsLeft = b - 1
	xH = Fn8438(m, I, cD+9, mi, c)
	a = m.M
	b = m.StepsLeft
	if xH == mi {
		n = I
		goto o
	}
	xI = *(*int32)(unsafe.Add(a, uint32(I)))
	xJ = *(*int32)(unsafe.Add(a, uint32(I)+52))
	base.MemoryCopy(m, xI+xJ, cC, bH)
	xK = *(*int32)(unsafe.Add(a, uint32(I)+52))
	mj = xK + bH
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = mj
	xL = *(*int32)(unsafe.Add(a, uint32(I)))
	xM = 0
	*(*uint8)(unsafe.Add(a, uint32(xL+mj))) = uint8(xM)
	n = I
	goto o
aQ:
	gZ = gY
	goto bX
bU:
	if aT <= 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	gV = Fn1061(m, aT)
	a = m.M
	b = m.StepsLeft
	if gV == 0 {
		goto b9
	}
	if gR < 0 {
		goto ca
	}
	if dV < bI {
		goto h2
	}
	gW = bI
h3:
	if gW < aT {
		goto h4
	}
	gX = aT
h5:
	if gX == 0 {
		goto ca
	}
	xR = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, gV, xR, gX)
ca:
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if xS == 0 {
		goto cb
	}
	mn = *(*int32)(unsafe.Add(a, uint32(n)))
	if mn == 25542640 {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn1062(m, mn)
	a = m.M
	b = m.StepsLeft
cb:
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(mo)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(n))) = gV
	gZ = mo
	goto bX
gs:
	gT = dV
	goto gt
gu:
	gU = gT
	goto gv
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	gY = 0
	goto aQ
h2:
	gW = dV
	goto h3
h4:
	gX = gW
	goto h5
gw:
	mp = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = mp + 1
	xT = *(*int32)(unsafe.Add(a, uint32(n)))
	xU = 47
	*(*uint8)(unsafe.Add(a, uint32(mp+xT))) = uint8(xU)
	xV = *(*int32)(unsafe.Add(a, uint32(n)))
	xW = *(*int32)(unsafe.Add(a, uint32(n)+52))
	xX = 0
	*(*uint8)(unsafe.Add(a, uint32(xV+xW))) = uint8(xX)
	goto gx
gy:
	mr = base.B2i32(-1 <= dW)
	goto gz
gA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	r = n
	goto d
gB:
	m.StepsLeft = b - 1
	xZ = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	aF = xZ
	goto gC
gD:
	x0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(x0-cE <= aF) {
		mt = aF + cE
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = mt
		x1 = 0
		*(*uint8)(unsafe.Add(a, uint32(mt+g1))) = uint8(x1)
		r = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	r = n
	goto d
bY:
	mv = 0
	m.StepsLeft = b - 1
	x7 = Fn8438(m, n, aF+cE+1, mv, c)
	a = m.M
	b = m.StepsLeft
	if x7 == mv {
		r = n
		goto d
	}
	if aF != 0 {
		goto h6
	}
h7:
	ya = *(*int32)(unsafe.Add(a, uint32(n)+52))
	mw = ya + aF
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = mw
	yb = *(*int32)(unsafe.Add(a, uint32(n)))
	yc = 0
	*(*uint8)(unsafe.Add(a, uint32(yb+mw))) = uint8(yc)
	r = n
	goto d
h6:
	x8 = *(*int32)(unsafe.Add(a, uint32(n)))
	x9 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, x8+x9, bn, aF)
	goto h7
aR:
	hc = hb
	goto b2
bZ:
	if aU <= 0 {
		goto cc
	}
	m.StepsLeft = b - 1
	g8 = Fn1061(m, aU)
	a = m.M
	b = m.StepsLeft
	if g8 == 0 {
		goto cc
	}
	if g4 < 0 {
		goto cd
	}
	if dX < bK {
		goto h8
	}
	g9 = bK
h9:
	if g9 < aU {
		goto ia
	}
	ha = aU
ib:
	if ha == 0 {
		goto cd
	}
	yh = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, g8, yh, ha)
cd:
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if yi == 0 {
		goto ce
	}
	mA = *(*int32)(unsafe.Add(a, uint32(r)))
	if mA == 25542640 {
		goto ce
	}
	m.StepsLeft = b - 1
	Fn1062(m, mA)
	a = m.M
	b = m.StepsLeft
ce:
	mB = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(mB)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(r))) = g8
	hc = mB
	goto b2
gE:
	g6 = dX
	goto gF
gG:
	g7 = g6
	goto gH
cc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	hb = 0
	goto aR
h8:
	g9 = dX
	goto h9
ia:
	ha = g9
	goto ib
gI:
	mC = *(*int32)(unsafe.Add(a, uint32(r)+52))
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = mC + 1
	yj = *(*int32)(unsafe.Add(a, uint32(r)))
	yk = 47
	*(*uint8)(unsafe.Add(a, uint32(mC+yj))) = uint8(yk)
	yl = *(*int32)(unsafe.Add(a, uint32(r)))
	ym = *(*int32)(unsafe.Add(a, uint32(r)+52))
	yn = 0
	*(*uint8)(unsafe.Add(a, uint32(yl+ym))) = uint8(yn)
	goto gJ
gK:
	yp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if !(yp-cG <= bM) {
		mE = bM + cG
		*(*int32)(unsafe.Add(a, uint32(r)+52)) = mE
		yq = 0
		*(*uint8)(unsafe.Add(a, uint32(mE+he))) = uint8(yq)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	goto p
b3:
	mG = 0
	m.StepsLeft = b - 1
	yx = Fn8438(m, r, cG+12, mG, c)
	a = m.M
	b = m.StepsLeft
	if yx == mG {
		goto p
	}
	yy = *(*int32)(unsafe.Add(a, uint32(r)))
	yz = *(*int32)(unsafe.Add(a, uint32(r)+52))
	base.MemoryCopy(m, yy+yz, cF, bM)
	yA = *(*int32)(unsafe.Add(a, uint32(r)+52))
	mH = yA + bM
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = mH
	yB = *(*int32)(unsafe.Add(a, uint32(r)))
	yC = 0
	*(*uint8)(unsafe.Add(a, uint32(yB+mH))) = uint8(yC)
	goto p
gL:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	goto N
gM:
	m.StepsLeft = b - 1
	yH = Fn8850(m, H, hg, mI, aa)
	a = m.M
	b = m.StepsLeft
	yI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < yI {
		goto gO
	}
	mJ = yH
	goto gN
gP:
	dY = mK
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(dY)+64))
	*(*int32)(unsafe.Add(a, uint32(dY)+64)) = yJ - 1
	mL = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	if mL != 0 {
		dY = mL
		goto ic
	}
	goto gQ
gR:
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto gU
gV:
	m.StepsLeft = b - 1
	aV = Fn8750(m, hi+56, A+16, 0)
	a = m.M
	b = m.StepsLeft
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+4)))
	if mP&17 != 0 {
		goto P
	}
	mQ = aV + 6
	yP = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	cH = base.I32_extend16_s(mP)
	if cH < 0 {
		goto id
	}
	bN = cH >> 5
ie:
	yQ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	mR = cH & 2
	if mR != 0 {
		goto ig
	}
	mS = yQ
ih:
	if bN < mS {
		goto ii
	}
	if bN == 2147483647 {
		goto P
	}
cf:
	hj = 0
	mU = 1
	m.StepsLeft = b - 1
	yT = Fn8754(m, aV, bN+mU, -1, mU, hj, hj)
	a = m.M
	b = m.StepsLeft
	if yT == hj {
		goto P
	}
	yU = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if yV&2 != 0 {
		goto ij
	}
	mV = yU
ik:
	hk = mV
cg:
	yW = 0
	*(*uint16)(unsafe.Add(a, uint32(hk+bN<<1))) = uint16(yW)
P:
	yX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d1 = yX
	goto gW
id:
	bN = yP
	goto ie
ig:
	mS = 29
	goto ih
ii:
	mT = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if mR != 0 {
		goto il
	}
	d0 = mT
im:
	if cH&8 != 0 {
		goto in
	}
	if cH&4 == 0 {
		hk = d0
		goto cg
	}
	yS = *(*int32)(unsafe.Add(a, uint32(mT-4)))
	if yS != 1 {
		goto cf
	}
	hk = d0
	goto cg
il:
	d0 = mQ
	goto im
in:
	yR = int32(*(*uint16)(unsafe.Add(a, uint32(d0+bN<<1))))
	if yR != 0 {
		goto cf
	}
	goto P
ij:
	mV = mQ
	goto ik
gX:
	m.StepsLeft = b - 1
	aW = Fn8750(m, d1+120, A+16, 0)
	a = m.M
	b = m.StepsLeft
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+4)))
	if mW&17 != 0 {
		goto Q
	}
	mX = aW + 6
	yZ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	cI = base.I32_extend16_s(mW)
	if cI < 0 {
		goto io
	}
	bO = cI >> 5
ip:
	y0 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	mY = cI & 2
	if mY != 0 {
		goto iq
	}
	mZ = y0
ir:
	if bO < mZ {
		goto is
	}
	if bO == 2147483647 {
		goto Q
	}
ch:
	hl = 0
	m1 = 1
	m.StepsLeft = b - 1
	y3 = Fn8754(m, aW, bO+m1, -1, m1, hl, hl)
	a = m.M
	b = m.StepsLeft
	if y3 == hl {
		goto Q
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if y5&2 != 0 {
		goto it
	}
	m2 = y4
iu:
	hm = m2
ci:
	y6 = 0
	*(*uint16)(unsafe.Add(a, uint32(hm+bO<<1))) = uint16(y6)
Q:
	y7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d3 = y7
	goto gY
io:
	bO = yZ
	goto ip
iq:
	mZ = 29
	goto ir
is:
	m0 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if mY != 0 {
		goto iv
	}
	d2 = m0
iw:
	if cI&8 != 0 {
		goto ix
	}
	if cI&4 == 0 {
		hm = d2
		goto ci
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(m0-4)))
	if y2 != 1 {
		goto ch
	}
	hm = d2
	goto ci
iv:
	d2 = mX
	goto iw
ix:
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+bO<<1))))
	if y1 != 0 {
		goto ch
	}
	goto Q
it:
	m2 = mX
	goto iu
gZ:
	m.StepsLeft = b - 1
	aX = Fn8750(m, d3+184, A+16, 0)
	a = m.M
	b = m.StepsLeft
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+4)))
	if m3&17 != 0 {
		goto R
	}
	m4 = aX + 6
	y9 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cJ = base.I32_extend16_s(m3)
	if cJ < 0 {
		goto iy
	}
	bP = cJ >> 5
iz:
	za = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m5 = cJ & 2
	if m5 != 0 {
		goto iA
	}
	m6 = za
iB:
	if bP < m6 {
		goto iC
	}
	if bP == 2147483647 {
		goto R
	}
cj:
	hn = 0
	m8 = 1
	m.StepsLeft = b - 1
	zd = Fn8754(m, aX, bP+m8, -1, m8, hn, hn)
	a = m.M
	b = m.StepsLeft
	if zd == hn {
		goto R
	}
	ze = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if zf&2 != 0 {
		goto iD
	}
	m9 = ze
iE:
	ho = m9
ck:
	zg = 0
	*(*uint16)(unsafe.Add(a, uint32(ho+bP<<1))) = uint16(zg)
R:
	zh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d5 = zh
	goto g0
iy:
	bP = y9
	goto iz
iA:
	m6 = 29
	goto iB
iC:
	m7 = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if m5 != 0 {
		goto iF
	}
	d4 = m7
iG:
	if cJ&8 != 0 {
		goto iH
	}
	if cJ&4 == 0 {
		ho = d4
		goto ck
	}
	zc = *(*int32)(unsafe.Add(a, uint32(m7-4)))
	if zc != 1 {
		goto cj
	}
	ho = d4
	goto ck
iF:
	d4 = m4
	goto iG
iH:
	zb = int32(*(*uint16)(unsafe.Add(a, uint32(d4+bP<<1))))
	if zb != 0 {
		goto cj
	}
	goto R
iD:
	m9 = m4
	goto iE
g1:
	m.StepsLeft = b - 1
	aY = Fn8750(m, d5+248, A+16, 0)
	a = m.M
	b = m.StepsLeft
	na = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+4)))
	if na&17 != 0 {
		goto S
	}
	nb = aY + 6
	zj = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	cK = base.I32_extend16_s(na)
	if cK < 0 {
		goto iI
	}
	bQ = cK >> 5
iJ:
	zk = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	nc = cK & 2
	if nc != 0 {
		goto iK
	}
	nd = zk
iL:
	if bQ < nd {
		goto iM
	}
	if bQ == 2147483647 {
		goto S
	}
cl:
	hp = 0
	nf = 1
	m.StepsLeft = b - 1
	zn = Fn8754(m, aY, bQ+nf, -1, nf, hp, hp)
	a = m.M
	b = m.StepsLeft
	if zn == hp {
		goto S
	}
	zo = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if zp&2 != 0 {
		goto iN
	}
	ng = zo
iO:
	hq = ng
cm:
	zq = 0
	*(*uint16)(unsafe.Add(a, uint32(hq+bQ<<1))) = uint16(zq)
S:
	zr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d7 = zr
	goto g2
iI:
	bQ = zj
	goto iJ
iK:
	nd = 29
	goto iL
iM:
	ne = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if nc != 0 {
		goto iP
	}
	d6 = ne
iQ:
	if cK&8 != 0 {
		goto iR
	}
	if cK&4 == 0 {
		hq = d6
		goto cm
	}
	zm = *(*int32)(unsafe.Add(a, uint32(ne-4)))
	if zm != 1 {
		goto cl
	}
	hq = d6
	goto cm
iP:
	d6 = nb
	goto iQ
iR:
	zl = int32(*(*uint16)(unsafe.Add(a, uint32(d6+bQ<<1))))
	if zl != 0 {
		goto cl
	}
	goto S
iN:
	ng = nb
	goto iO
g3:
	m.StepsLeft = b - 1
	aZ = Fn8750(m, d7+312, A+16, 0)
	a = m.M
	b = m.StepsLeft
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+4)))
	if nh&17 != 0 {
		goto T
	}
	ni = aZ + 6
	zt = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cL = base.I32_extend16_s(nh)
	if cL < 0 {
		goto iS
	}
	bR = cL >> 5
iT:
	zu = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	nj = cL & 2
	if nj != 0 {
		goto iU
	}
	nk = zu
iV:
	if bR < nk {
		goto iW
	}
	if bR == 2147483647 {
		goto T
	}
cn:
	hr = 0
	nm = 1
	m.StepsLeft = b - 1
	zx = Fn8754(m, aZ, bR+nm, -1, nm, hr, hr)
	a = m.M
	b = m.StepsLeft
	if zx == hr {
		goto T
	}
	zy = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if zz&2 != 0 {
		goto iX
	}
	nn = zy
iY:
	hs = nn
co:
	zA = 0
	*(*uint16)(unsafe.Add(a, uint32(hs+bR<<1))) = uint16(zA)
T:
	zB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d9 = zB
	goto g4
iS:
	bR = zt
	goto iT
iU:
	nk = 29
	goto iV
iW:
	nl = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if nj != 0 {
		goto iZ
	}
	d8 = nl
i0:
	if cL&8 != 0 {
		goto i1
	}
	if cL&4 == 0 {
		hs = d8
		goto co
	}
	zw = *(*int32)(unsafe.Add(a, uint32(nl-4)))
	if zw != 1 {
		goto cn
	}
	hs = d8
	goto co
iZ:
	d8 = ni
	goto i0
i1:
	zv = int32(*(*uint16)(unsafe.Add(a, uint32(d8+bR<<1))))
	if zv != 0 {
		goto cn
	}
	goto T
iX:
	nn = ni
	goto iY
g5:
	m.StepsLeft = b - 1
	a0 = Fn8750(m, d9+376, A+16, 0)
	a = m.M
	b = m.StepsLeft
	no = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+4)))
	if no&17 != 0 {
		goto U
	}
	np = a0 + 6
	zD = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cM = base.I32_extend16_s(no)
	if cM < 0 {
		goto i2
	}
	bS = cM >> 5
i3:
	zE = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	nq = cM & 2
	if nq != 0 {
		goto i4
	}
	nr = zE
i5:
	if bS < nr {
		goto i6
	}
	if bS == 2147483647 {
		goto U
	}
cp:
	ht = 0
	nt = 1
	m.StepsLeft = b - 1
	zH = Fn8754(m, a0, bS+nt, -1, nt, ht, ht)
	a = m.M
	b = m.StepsLeft
	if zH == ht {
		goto U
	}
	zI = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if zJ&2 != 0 {
		goto i7
	}
	nu = zI
i8:
	hu = nu
cq:
	zK = 0
	*(*uint16)(unsafe.Add(a, uint32(hu+bS<<1))) = uint16(zK)
U:
	zL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eb = zL
	goto g6
i2:
	bS = zD
	goto i3
i4:
	nr = 29
	goto i5
i6:
	ns = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if nq != 0 {
		goto i9
	}
	ea = ns
ja:
	if cM&8 != 0 {
		goto jb
	}
	if cM&4 == 0 {
		hu = ea
		goto cq
	}
	zG = *(*int32)(unsafe.Add(a, uint32(ns-4)))
	if zG != 1 {
		goto cp
	}
	hu = ea
	goto cq
i9:
	ea = np
	goto ja
jb:
	zF = int32(*(*uint16)(unsafe.Add(a, uint32(ea+bS<<1))))
	if zF != 0 {
		goto cp
	}
	goto U
i7:
	nu = np
	goto i8
g7:
	m.StepsLeft = b - 1
	a1 = Fn8750(m, eb+440, A+16, 0)
	a = m.M
	b = m.StepsLeft
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+4)))
	if nv&17 != 0 {
		goto V
	}
	nw = a1 + 6
	zN = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	cN = base.I32_extend16_s(nv)
	if cN < 0 {
		goto jc
	}
	bT = cN >> 5
jd:
	zO = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	nx = cN & 2
	if nx != 0 {
		goto je
	}
	ny = zO
jf:
	if bT < ny {
		goto jg
	}
	if bT == 2147483647 {
		goto V
	}
cr:
	hv = 0
	nA = 1
	m.StepsLeft = b - 1
	zR = Fn8754(m, a1, bT+nA, -1, nA, hv, hv)
	a = m.M
	b = m.StepsLeft
	if zR == hv {
		goto V
	}
	zS = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if zT&2 != 0 {
		goto jh
	}
	nB = zS
ji:
	hw = nB
cs:
	zU = 0
	*(*uint16)(unsafe.Add(a, uint32(hw+bT<<1))) = uint16(zU)
V:
	zV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ed = zV
	goto g8
jc:
	bT = zN
	goto jd
je:
	ny = 29
	goto jf
jg:
	nz = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if nx != 0 {
		goto jj
	}
	ec = nz
jk:
	if cN&8 != 0 {
		goto jl
	}
	if cN&4 == 0 {
		hw = ec
		goto cs
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(nz-4)))
	if zQ != 1 {
		goto cr
	}
	hw = ec
	goto cs
jj:
	ec = nw
	goto jk
jl:
	zP = int32(*(*uint16)(unsafe.Add(a, uint32(ec+bT<<1))))
	if zP != 0 {
		goto cr
	}
	goto V
jh:
	nB = nw
	goto ji
g9:
	m.StepsLeft = b - 1
	a2 = Fn8750(m, ed+504, A+16, 0)
	a = m.M
	b = m.StepsLeft
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+4)))
	if nC&17 != 0 {
		goto W
	}
	nD = a2 + 6
	zX = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	cO = base.I32_extend16_s(nC)
	if cO < 0 {
		goto jm
	}
	bU = cO >> 5
jn:
	zY = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	nE = cO & 2
	if nE != 0 {
		goto jo
	}
	nF = zY
jp:
	if bU < nF {
		goto jq
	}
	if bU == 2147483647 {
		goto W
	}
ct:
	hx = 0
	nH = 1
	m.StepsLeft = b - 1
	z1 = Fn8754(m, a2, bU+nH, -1, nH, hx, hx)
	a = m.M
	b = m.StepsLeft
	if z1 == hx {
		goto W
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if z3&2 != 0 {
		goto jr
	}
	nI = z2
js:
	hy = nI
cu:
	z4 = 0
	*(*uint16)(unsafe.Add(a, uint32(hy+bU<<1))) = uint16(z4)
W:
	z5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ef = z5
	goto ha
jm:
	bU = zX
	goto jn
jo:
	nF = 29
	goto jp
jq:
	nG = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if nE != 0 {
		goto jt
	}
	ee = nG
ju:
	if cO&8 != 0 {
		goto jv
	}
	if cO&4 == 0 {
		hy = ee
		goto cu
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(nG-4)))
	if z0 != 1 {
		goto ct
	}
	hy = ee
	goto cu
jt:
	ee = nD
	goto ju
jv:
	zZ = int32(*(*uint16)(unsafe.Add(a, uint32(ee+bU<<1))))
	if zZ != 0 {
		goto ct
	}
	goto W
jr:
	nI = nD
	goto js
hb:
	m.StepsLeft = b - 1
	a3 = Fn8750(m, ef+568, A+16, 0)
	a = m.M
	b = m.StepsLeft
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+4)))
	if nJ&17 != 0 {
		goto X
	}
	nK = a3 + 6
	z7 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	cP = base.I32_extend16_s(nJ)
	if cP < 0 {
		goto jw
	}
	bV = cP >> 5
jx:
	z8 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	nL = cP & 2
	if nL != 0 {
		goto jy
	}
	nM = z8
jz:
	if bV < nM {
		goto jA
	}
	if bV == 2147483647 {
		goto X
	}
cv:
	hz = 0
	nO = 1
	m.StepsLeft = b - 1
	Ab = Fn8754(m, a3, bV+nO, -1, nO, hz, hz)
	a = m.M
	b = m.StepsLeft
	if Ab == hz {
		goto X
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if Ad&2 != 0 {
		goto jB
	}
	nP = Ac
jC:
	hA = nP
cw:
	Ae = 0
	*(*uint16)(unsafe.Add(a, uint32(hA+bV<<1))) = uint16(Ae)
X:
	Af = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eh = Af
	goto hc
jw:
	bV = z7
	goto jx
jy:
	nM = 29
	goto jz
jA:
	nN = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if nL != 0 {
		goto jD
	}
	eg = nN
jE:
	if cP&8 != 0 {
		goto jF
	}
	if cP&4 == 0 {
		hA = eg
		goto cw
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(nN-4)))
	if Aa != 1 {
		goto cv
	}
	hA = eg
	goto cw
jD:
	eg = nK
	goto jE
jF:
	z9 = int32(*(*uint16)(unsafe.Add(a, uint32(eg+bV<<1))))
	if z9 != 0 {
		goto cv
	}
	goto X
jB:
	nP = nK
	goto jC
hd:
	m.StepsLeft = b - 1
	a4 = Fn8750(m, eh+632, A+16, 0)
	a = m.M
	b = m.StepsLeft
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+4)))
	if nQ&17 != 0 {
		goto Y
	}
	nR = a4 + 6
	Ah = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	cQ = base.I32_extend16_s(nQ)
	if cQ < 0 {
		goto jG
	}
	bW = cQ >> 5
jH:
	Ai = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	nS = cQ & 2
	if nS != 0 {
		goto jI
	}
	nT = Ai
jJ:
	if bW < nT {
		goto jK
	}
	if bW == 2147483647 {
		goto Y
	}
cx:
	hB = 0
	nV = 1
	m.StepsLeft = b - 1
	Al = Fn8754(m, a4, bW+nV, -1, nV, hB, hB)
	a = m.M
	b = m.StepsLeft
	if Al == hB {
		goto Y
	}
	Am = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	An = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if An&2 != 0 {
		goto jL
	}
	nW = Am
jM:
	hC = nW
cy:
	Ao = 0
	*(*uint16)(unsafe.Add(a, uint32(hC+bW<<1))) = uint16(Ao)
Y:
	Ap = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ej = Ap
	goto he
jG:
	bW = Ah
	goto jH
jI:
	nT = 29
	goto jJ
jK:
	nU = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if nS != 0 {
		goto jN
	}
	ei = nU
jO:
	if cQ&8 != 0 {
		goto jP
	}
	if cQ&4 == 0 {
		hC = ei
		goto cy
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(nU-4)))
	if Ak != 1 {
		goto cx
	}
	hC = ei
	goto cy
jN:
	ei = nR
	goto jO
jP:
	Aj = int32(*(*uint16)(unsafe.Add(a, uint32(ei+bW<<1))))
	if Aj != 0 {
		goto cx
	}
	goto Y
jL:
	nW = nR
	goto jM
hf:
	m.StepsLeft = b - 1
	a5 = Fn8750(m, ej+696, A+16, 0)
	a = m.M
	b = m.StepsLeft
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+4)))
	if nX&17 != 0 {
		goto Z
	}
	nY = a5 + 6
	Ar = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	cR = base.I32_extend16_s(nX)
	if cR < 0 {
		goto jQ
	}
	bX = cR >> 5
jR:
	As = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	nZ = cR & 2
	if nZ != 0 {
		goto jS
	}
	n0 = As
jT:
	if bX < n0 {
		goto jU
	}
	if bX == 2147483647 {
		goto Z
	}
cz:
	hD = 0
	n2 = 1
	m.StepsLeft = b - 1
	Av = Fn8754(m, a5, bX+n2, -1, n2, hD, hD)
	a = m.M
	b = m.StepsLeft
	if Av == hD {
		goto Z
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if Ax&2 != 0 {
		goto jV
	}
	n3 = Aw
jW:
	hE = n3
cA:
	Ay = 0
	*(*uint16)(unsafe.Add(a, uint32(hE+bX<<1))) = uint16(Ay)
Z:
	Az = *(*int32)(unsafe.Add(a, uint32(J)+4))
	el = Az
	goto hg
jQ:
	bX = Ar
	goto jR
jS:
	n0 = 29
	goto jT
jU:
	n1 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if nZ != 0 {
		goto jX
	}
	ek = n1
jY:
	if cR&8 != 0 {
		goto jZ
	}
	if cR&4 == 0 {
		hE = ek
		goto cA
	}
	Au = *(*int32)(unsafe.Add(a, uint32(n1-4)))
	if Au != 1 {
		goto cz
	}
	hE = ek
	goto cA
jX:
	ek = nY
	goto jY
jZ:
	At = int32(*(*uint16)(unsafe.Add(a, uint32(ek+bX<<1))))
	if At != 0 {
		goto cz
	}
	goto Z
jV:
	n3 = nY
	goto jW
hh:
	m.StepsLeft = b - 1
	a6 = Fn8750(m, el+760, A+16, 0)
	a = m.M
	b = m.StepsLeft
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	if n4&17 != 0 {
		goto aa
	}
	n5 = a6 + 6
	AB = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	cS = base.I32_extend16_s(n4)
	if cS < 0 {
		goto j0
	}
	bY = cS >> 5
j1:
	AC = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	n6 = cS & 2
	if n6 != 0 {
		goto j2
	}
	n7 = AC
j3:
	if bY < n7 {
		goto j4
	}
	if bY == 2147483647 {
		goto aa
	}
cB:
	hF = 0
	n9 = 1
	m.StepsLeft = b - 1
	AF = Fn8754(m, a6, bY+n9, -1, n9, hF, hF)
	a = m.M
	b = m.StepsLeft
	if AF == hF {
		goto aa
	}
	AG = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if AH&2 != 0 {
		goto j5
	}
	oa = AG
j6:
	hG = oa
cC:
	AI = 0
	*(*uint16)(unsafe.Add(a, uint32(hG+bY<<1))) = uint16(AI)
aa:
	AJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	en = AJ
	goto hi
j0:
	bY = AB
	goto j1
j2:
	n7 = 29
	goto j3
j4:
	n8 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if n6 != 0 {
		goto j7
	}
	em = n8
j8:
	if cS&8 != 0 {
		goto j9
	}
	if cS&4 == 0 {
		hG = em
		goto cC
	}
	AE = *(*int32)(unsafe.Add(a, uint32(n8-4)))
	if AE != 1 {
		goto cB
	}
	hG = em
	goto cC
j7:
	em = n5
	goto j8
j9:
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(em+bY<<1))))
	if AD != 0 {
		goto cB
	}
	goto aa
j5:
	oa = n5
	goto j6
hj:
	m.StepsLeft = b - 1
	a7 = Fn8750(m, en+824, A+16, 0)
	a = m.M
	b = m.StepsLeft
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+4)))
	if ob&17 != 0 {
		goto ab
	}
	oc = a7 + 6
	AL = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	cT = base.I32_extend16_s(ob)
	if cT < 0 {
		goto ka
	}
	bZ = cT >> 5
kb:
	AM = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	od = cT & 2
	if od != 0 {
		goto kc
	}
	oe = AM
kd:
	if bZ < oe {
		goto ke
	}
	if bZ == 2147483647 {
		goto ab
	}
cD:
	hH = 0
	og = 1
	m.StepsLeft = b - 1
	AP = Fn8754(m, a7, bZ+og, -1, og, hH, hH)
	a = m.M
	b = m.StepsLeft
	if AP == hH {
		goto ab
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if AR&2 != 0 {
		goto kf
	}
	oh = AQ
kg:
	hI = oh
cE:
	AS = 0
	*(*uint16)(unsafe.Add(a, uint32(hI+bZ<<1))) = uint16(AS)
ab:
	AT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ep = AT
	goto hk
ka:
	bZ = AL
	goto kb
kc:
	oe = 29
	goto kd
ke:
	of = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if od != 0 {
		goto kh
	}
	eo = of
ki:
	if cT&8 != 0 {
		goto kj
	}
	if cT&4 == 0 {
		hI = eo
		goto cE
	}
	AO = *(*int32)(unsafe.Add(a, uint32(of-4)))
	if AO != 1 {
		goto cD
	}
	hI = eo
	goto cE
kh:
	eo = oc
	goto ki
kj:
	AN = int32(*(*uint16)(unsafe.Add(a, uint32(eo+bZ<<1))))
	if AN != 0 {
		goto cD
	}
	goto ab
kf:
	oh = oc
	goto kg
hl:
	m.StepsLeft = b - 1
	a8 = Fn8750(m, ep+888, A+16, 0)
	a = m.M
	b = m.StepsLeft
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+4)))
	if oi&17 != 0 {
		goto ac
	}
	oj = a8 + 6
	AV = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	cU = base.I32_extend16_s(oi)
	if cU < 0 {
		goto kk
	}
	b0 = cU >> 5
kl:
	AW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ok = cU & 2
	if ok != 0 {
		goto km
	}
	ol = AW
kn:
	if b0 < ol {
		goto ko
	}
	if b0 == 2147483647 {
		goto ac
	}
cF:
	hJ = 0
	on = 1
	m.StepsLeft = b - 1
	AZ = Fn8754(m, a8, b0+on, -1, on, hJ, hJ)
	a = m.M
	b = m.StepsLeft
	if AZ == hJ {
		goto ac
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if A1&2 != 0 {
		goto kp
	}
	oo = A0
kq:
	hK = oo
cG:
	A2 = 0
	*(*uint16)(unsafe.Add(a, uint32(hK+b0<<1))) = uint16(A2)
ac:
	A3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	er = A3
	goto hm
kk:
	b0 = AV
	goto kl
km:
	ol = 29
	goto kn
ko:
	om = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if ok != 0 {
		goto kr
	}
	eq = om
ks:
	if cU&8 != 0 {
		goto kt
	}
	if cU&4 == 0 {
		hK = eq
		goto cG
	}
	AY = *(*int32)(unsafe.Add(a, uint32(om-4)))
	if AY != 1 {
		goto cF
	}
	hK = eq
	goto cG
kr:
	eq = oj
	goto ks
kt:
	AX = int32(*(*uint16)(unsafe.Add(a, uint32(eq+b0<<1))))
	if AX != 0 {
		goto cF
	}
	goto ac
kp:
	oo = oj
	goto kq
hn:
	m.StepsLeft = b - 1
	a9 = Fn8750(m, er+952, A+16, 0)
	a = m.M
	b = m.StepsLeft
	op = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+4)))
	if op&17 != 0 {
		goto ad
	}
	oq = a9 + 6
	A5 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	cV = base.I32_extend16_s(op)
	if cV < 0 {
		goto ku
	}
	b1 = cV >> 5
kv:
	A6 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	or = cV & 2
	if or != 0 {
		goto kw
	}
	os = A6
kx:
	if b1 < os {
		goto ky
	}
	if b1 == 2147483647 {
		goto ad
	}
cH:
	hL = 0
	ou = 1
	m.StepsLeft = b - 1
	A9 = Fn8754(m, a9, b1+ou, -1, ou, hL, hL)
	a = m.M
	b = m.StepsLeft
	if A9 == hL {
		goto ad
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if Bb&2 != 0 {
		goto kz
	}
	ov = Ba
kA:
	hM = ov
cI:
	Bc = 0
	*(*uint16)(unsafe.Add(a, uint32(hM+b1<<1))) = uint16(Bc)
ad:
	Bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hN = Bd
	goto ho
ku:
	b1 = A5
	goto kv
kw:
	os = 29
	goto kx
ky:
	ot = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if or != 0 {
		goto kB
	}
	es = ot
kC:
	if cV&8 != 0 {
		goto kD
	}
	if cV&4 == 0 {
		hM = es
		goto cI
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(ot-4)))
	if A8 != 1 {
		goto cH
	}
	hM = es
	goto cI
kB:
	es = oq
	goto kC
kD:
	A7 = int32(*(*uint16)(unsafe.Add(a, uint32(es+b1<<1))))
	if A7 != 0 {
		goto cH
	}
	goto ad
kz:
	ov = oq
	goto kA
hp:
	m.StepsLeft = b - 1
	ba = Fn8750(m, hN+1016, A+16, 0)
	a = m.M
	b = m.StepsLeft
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+4)))
	if ow&17 != 0 {
		goto ae
	}
	ox = ba + 6
	Bf = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	cW = base.I32_extend16_s(ow)
	if cW < 0 {
		goto kE
	}
	b2 = cW >> 5
kF:
	Bg = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	oy = cW & 2
	if oy != 0 {
		goto kG
	}
	oz = Bg
kH:
	if b2 < oz {
		goto kI
	}
	if b2 == 2147483647 {
		goto ae
	}
cJ:
	hO = 0
	oB = 1
	m.StepsLeft = b - 1
	Bj = Fn8754(m, ba, b2+oB, -1, oB, hO, hO)
	a = m.M
	b = m.StepsLeft
	if Bj == hO {
		goto ae
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if Bl&2 != 0 {
		goto kJ
	}
	oC = Bk
kK:
	hP = oC
cK:
	Bm = 0
	*(*uint16)(unsafe.Add(a, uint32(hP+b2<<1))) = uint16(Bm)
ae:
	goto hq
kE:
	b2 = Bf
	goto kF
kG:
	oz = 29
	goto kH
kI:
	oA = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if oy != 0 {
		goto kL
	}
	et = oA
kM:
	if cW&8 != 0 {
		goto kN
	}
	if cW&4 == 0 {
		hP = et
		goto cK
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(oA-4)))
	if Bi != 1 {
		goto cJ
	}
	hP = et
	goto cK
kL:
	et = ox
	goto kM
kN:
	Bh = int32(*(*uint16)(unsafe.Add(a, uint32(et+b2<<1))))
	if Bh != 0 {
		goto cJ
	}
	goto ae
kJ:
	oC = ox
	goto kK
hr:
	m.StepsLeft = b - 1
	Bv = Fn8850(m, H, Br, oH, aa)
	a = m.M
	b = m.StepsLeft
	Bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < Bw {
		goto ht
	}
	oI = Bv
	goto hs
hu:
	ev = oJ
kO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	*(*int32)(unsafe.Add(a, uint32(ev)+64)) = Bx - 1
	oK = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if oK != 0 {
		ev = oK
		goto kO
	}
	goto hv
hw:
	m.StepsLeft = b - 1
	Fn1062(m, hQ)
	a = m.M
	b = m.StepsLeft
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn1062(m, ew)
	a = m.M
	b = m.StepsLeft
	goto hz
hB:
	BB = 70
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(BB)
	as = hR - 144
	oR = 0
	BC = *(*int32)(unsafe.Add(a, uint32(hR-136)))
	oS = int32(*(*int16)(unsafe.Add(a, uint32(oQ))))
	if oS < oR {
		goto kP
	}
	oT = oS >> 5
kQ:
	m.StepsLeft = b - 1
	BD = Fn8759(m, as, oR, oT, w, 0, 1)
	a = m.M
	b = m.StepsLeft
	if uint32(cX) <= 9 {
		goto kR
	}
	BF = 49
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(BF)
	m.StepsLeft = b - 1
	BG = Fn8749(m, as, w, 0, 1)
	a = m.M
	b = m.StepsLeft
	BH = cX + 38
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(BH)
kS:
	m.StepsLeft = b - 1
	BI = Fn8749(m, as, w, 0, 1)
	a = m.M
	b = m.StepsLeft
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(as)+4)))
	if oU&17 != 0 {
		goto af
	}
	oV = as + 6
	BJ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cZ = base.I32_extend16_s(oU)
	if cZ < 0 {
		goto kT
	}
	b3 = cZ >> 5
kU:
	BK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	oW = cZ & 2
	if oW != 0 {
		goto kV
	}
	oX = BK
kW:
	if b3 < oX {
		goto kX
	}
	if b3 == 2147483647 {
		goto af
	}
cL:
	hS = 0
	oZ = 1
	m.StepsLeft = b - 1
	BN = Fn8754(m, as, b3+oZ, -1, oZ, hS, hS)
	a = m.M
	b = m.StepsLeft
	if BN == hS {
		goto af
	}
	BO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if BP&2 != 0 {
		goto kY
	}
	o0 = BO
kZ:
	hT = o0
cM:
	BQ = 0
	*(*uint16)(unsafe.Add(a, uint32(hT+b3<<1))) = uint16(BQ)
af:
	BR = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	hU = BR
	goto hC
kP:
	oT = BC
	goto kQ
kR:
	BE = cX | 48
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(BE)
	goto kS
kT:
	b3 = BJ
	goto kU
kV:
	oX = 29
	goto kW
kX:
	oY = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if oW != 0 {
		goto k0
	}
	ex = oY
k1:
	if cZ&8 != 0 {
		goto k2
	}
	if cZ&4 == 0 {
		hT = ex
		goto cM
	}
	BM = *(*int32)(unsafe.Add(a, uint32(oY-4)))
	if BM != 1 {
		goto cL
	}
	hT = ex
	goto cM
k0:
	ex = oV
	goto k1
k2:
	BL = int32(*(*uint16)(unsafe.Add(a, uint32(ex+b3<<1))))
	if BL != 0 {
		goto cL
	}
	goto af
kY:
	o0 = oV
	goto kZ
hD:
	BT = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(BT)
	*(*int32)(unsafe.Add(a, uint32(w))) = 25837860
	o1 = 0
	m.StepsLeft = b - 1
	o2 = Fn8750(m, w, bb-144, o1)
	a = m.M
	b = m.StepsLeft
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	if BU&4 == o1 {
		goto aV
	}
	o3 = bb + -64
	BV = *(*int32)(unsafe.Add(a, uint32(o3)))
	o4 = BV - 4
	BW = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = BW - 1
	*(*int32)(unsafe.Add(a, uint32(o4))) = o5
	if o5 != 0 {
		goto aV
	}
	BX = *(*int32)(unsafe.Add(a, uint32(o3)))
	o6 = BX - 4
	if o6 == 25542640 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn1062(m, o6)
	a = m.M
	b = m.StepsLeft
aV:
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(hW)
	hX = base.I32_extend16_s(hW)
	if hW&2 != 0 {
		goto k3
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(bb+-64))) = B2
	B3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(bb-68))) = B3
	if 0 <= hX {
		goto B
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(bb-72))) = B4
B:
	B5 = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	pc = B5
	goto hE
k3:
	if o2 != bb-80 {
		goto k4
	}
	o8 = hX
k5:
	*(*int32)(unsafe.Add(a, uint32(o2))) = 25837860
	if o8&4 == 0 {
		goto B
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	o9 = BZ - 4
	B0 = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = B0 - 1
	*(*int32)(unsafe.Add(a, uint32(o9))) = pa
	if pa != 0 {
		goto B
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	pb = B1 - 4
	if pb == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, pb)
	a = m.M
	b = m.StepsLeft
	goto B
k4:
	o7 = hX >> 5 << 1
	if o7 != 0 {
		goto k6
	}
k7:
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	o8 = BY
	goto k5
k6:
	base.MemoryCopy(m, bb-74, oO, o7)
	goto k7
hF:
	if pe != aO-16 {
		goto k8
	}
	pj = h0
k9:
	*(*int32)(unsafe.Add(a, uint32(pe))) = 25837860
	if pj&4 == 0 {
		goto v
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	pk = Cd - 4
	Ce = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = Ce - 1
	*(*int32)(unsafe.Add(a, uint32(pk))) = pl
	if pl != 0 {
		goto v
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	pm = Cf - 4
	if pm == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, pm)
	a = m.M
	b = m.StepsLeft
	goto v
k8:
	pi = h0 >> 5 << 1
	if pi != 0 {
		goto la
	}
lb:
	Cc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	pj = Cc
	goto k9
la:
	base.MemoryCopy(m, aO-10, oO, pi)
	goto lb
lc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto O
ld:
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(N))) = N + 4
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57]))) = N
	goto O
hG:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = h2
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 4776
	*(*int32)(unsafe.Add(a, uint32(N))) = h2
	Cl = 4
	*(*uint16)(unsafe.Add(a, uint32(N)+52)) = uint16(Cl)
	*(*int64)(unsafe.Add(a, uint32(N)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = 127
	m.StepsLeft = b - 1
	h3 = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h3
	if h3 == h2 {
		goto lc
	}
	ey = h1
le:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = ey + h3
	tl = 2147483649
	*(*int64)(unsafe.Add(a, uint32(bo))) = tl
	*(*int64)(unsafe.Add(a, uint32(bo+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(bo+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(bo+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(bo+24))) = tl
	if 1487 < uint32(ey) {
		goto ld
	}
	*(*int32)(unsafe.Add(a, uint32(bo+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(bo+36))) = 2147483649
	ey = ey + 48
	goto le
hH:
	Cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if !(Cq-c1 <= b4) {
		pp = b4 + c1
		*(*int32)(unsafe.Add(a, uint32(O)+52)) = pp
		Cr = 0
		*(*uint8)(unsafe.Add(a, uint32(pp+h6))) = uint8(Cr)
		v = O
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	v = O
	goto q
b4:
	pr = 0
	m.StepsLeft = b - 1
	Cx = Fn8438(m, O, c1+9, pr, c)
	a = m.M
	b = m.StepsLeft
	if Cx == pr {
		v = O
		goto q
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(O)))
	Cz = *(*int32)(unsafe.Add(a, uint32(O)+52))
	base.MemoryCopy(m, Cy+Cz, c0, b4)
	CA = *(*int32)(unsafe.Add(a, uint32(O)+52))
	ps = CA + b4
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = ps
	CB = *(*int32)(unsafe.Add(a, uint32(O)))
	CC = 0
	*(*uint8)(unsafe.Add(a, uint32(CB+ps))) = uint8(CC)
	v = O
	goto q
hI:
	pt = *(*int32)(unsafe.Add(a, uint32(v)+52))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = pt + 1
	CG = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*uint8)(unsafe.Add(a, uint32(pt+CG))) = uint8(CD)
	CH = *(*int32)(unsafe.Add(a, uint32(v)))
	CI = *(*int32)(unsafe.Add(a, uint32(v)+52))
	CJ = 0
	*(*uint8)(unsafe.Add(a, uint32(CH+CI))) = uint8(CJ)
	goto hJ
hK:
	pv = base.B2i32(-1 <= ez)
	goto hL
hM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	z = v
	goto e
hN:
	m.StepsLeft = b - 1
	CL = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	aJ = CL
	goto hO
hP:
	CM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if !(CM-c2 <= aJ) {
		px = aJ + c2
		*(*int32)(unsafe.Add(a, uint32(v)+52)) = px
		CN = 0
		*(*uint8)(unsafe.Add(a, uint32(px+ia))) = uint8(CN)
		z = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	z = v
	goto e
b5:
	pz = 0
	m.StepsLeft = b - 1
	CT = Fn8438(m, v, aJ+c2+1, pz, c)
	a = m.M
	b = m.StepsLeft
	if CT == pz {
		z = v
		goto e
	}
	if aJ != 0 {
		goto lf
	}
lg:
	CW = *(*int32)(unsafe.Add(a, uint32(v)+52))
	pA = CW + aJ
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = pA
	CX = *(*int32)(unsafe.Add(a, uint32(v)))
	CY = 0
	*(*uint8)(unsafe.Add(a, uint32(CX+pA))) = uint8(CY)
	z = v
	goto e
lf:
	CU = *(*int32)(unsafe.Add(a, uint32(v)))
	CV = *(*int32)(unsafe.Add(a, uint32(v)+52))
	base.MemoryCopy(m, CU+CV, bp, aJ)
	goto lg
hQ:
	pB = *(*int32)(unsafe.Add(a, uint32(z)+52))
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = pB + 1
	C2 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*uint8)(unsafe.Add(a, uint32(pB+C2))) = uint8(CZ)
	C3 = *(*int32)(unsafe.Add(a, uint32(z)))
	C4 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	C5 = 0
	*(*uint8)(unsafe.Add(a, uint32(C3+C4))) = uint8(C5)
	goto hR
hS:
	C7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if !(C7-c4 <= b5) {
		pD = b5 + c4
		*(*int32)(unsafe.Add(a, uint32(z)+52)) = pD
		C8 = 0
		*(*uint8)(unsafe.Add(a, uint32(pD+ie))) = uint8(C8)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	goto r
b6:
	pF = 0
	m.StepsLeft = b - 1
	Df = Fn8438(m, z, c4+17, pF, c)
	a = m.M
	b = m.StepsLeft
	if Df == pF {
		goto r
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(z)))
	Dh = *(*int32)(unsafe.Add(a, uint32(z)+52))
	base.MemoryCopy(m, Dg+Dh, c3, b5)
	Di = *(*int32)(unsafe.Add(a, uint32(z)+52))
	pG = Di + b5
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = pG
	Dj = *(*int32)(unsafe.Add(a, uint32(z)))
	Dk = 0
	*(*uint8)(unsafe.Add(a, uint32(Dj+pG))) = uint8(Dk)
	goto r
hT:
	ih = *(*int32)(unsafe.Add(a, uint32(f)+2480))
	Dm = m.G0
	P = Dm - 144
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f + 44
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 25839704
	Dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < Dn {
		goto ag
	}
	if ih == 0 {
		goto lh
	}
	pH = P + 32
	base.MemoryFill(m, pH, int32(0), int32(112))
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	if Do != 0 {
		goto li
	}
	pI = H
lj:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, pI, P+12, P+4, aa)
	a = m.M
	b = m.StepsLeft
lk:
	pJ = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if pJ != 0 {
		goto ll
	}
lm:
	ii = *(*int32)(unsafe.Add(a, uint32(P)+40))
	pL = 0
	if base.B2i32(ii == pL)|base.B2i32(ii == 25542640) == pL {
		goto ln
	}
lo:
	eB = *(*int32)(unsafe.Add(a, uint32(P)+48))
	pM = 0
	if base.B2i32(eB == 25542640)|base.B2i32(eB == pM)|base.B2i32(eB == P+52) == pM {
		goto lp
	}
lq:
	Ds = *(*int32)(unsafe.Add(a, uint32(P)+128))
	if Ds != 19700503 {
		goto ag
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(P)+132))
	if Dt != 19641227 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, P+32)
	a = m.M
	b = m.StepsLeft
ag:
	m.G0 = P + 144
	goto hU
lh:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	goto ag
li:
	m.StepsLeft = b - 1
	Dp = Fn8850(m, H, ih, pH, aa)
	a = m.M
	b = m.StepsLeft
	Dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < Dq {
		goto lk
	}
	pI = Dp
	goto lj
ll:
	eA = pJ
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	*(*int32)(unsafe.Add(a, uint32(eA)+64)) = Dr - 1
	pK = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	if pK != 0 {
		eA = pK
		goto lr
	}
	goto lm
ln:
	m.StepsLeft = b - 1
	Fn1062(m, ii)
	a = m.M
	b = m.StepsLeft
	goto lo
lp:
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
	goto lq
gh:
	eD = pR
ls:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	*(*int32)(unsafe.Add(a, uint32(eD)+64)) = Dz - 1
	pS = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	if pS != 0 {
		eD = pS
		goto ls
	}
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn1062(m, ij)
	a = m.M
	b = m.StepsLeft
	goto gk
gl:
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
	goto gm
M:
	eG = 0
	m.StepsLeft = b - 1
	B = Fn8848(m, eG, eG, eF, eG, c)
	a = m.M
	b = m.StepsLeft
	DG = *(*int32)(unsafe.Add(a, uint32(c)))
	if eG < DG {
		goto C
	}
	p2 = 25869153
	DH = m.G0
	aL = DH - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = p2
	if c == 0 {
		goto w
	}
	DI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < DI {
		goto w
	}
	if B == 0 {
		goto lt
	}
	il = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if base.B2i32(il&-268435456 != 536870912)&base.B2i32(il&-536870912 != 1073741824) == 0 {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
w:
	m.G0 = aL + 16
	DV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < DV {
		goto C
	}
	m.StepsLeft = b - 1
	Fn8965(m, E, f+2480, 32, c)
	a = m.M
	b = m.StepsLeft
	p6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+2512)) = uint8(p6)
	DW = *(*int32)(unsafe.Add(a, uint32(c)))
	if DW <= p6 {
		goto lv
	}
lw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	In = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(f)+2480)) = In
	DY = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(f)+2488)) = uint16(DY)
lx:
	Io = *(*int64)(unsafe.Add(a, uint32(f)+2480))
	Ip = int64(*(*uint16)(unsafe.Add(a, uint32(f)+2488)))
	p7 = base.B2i32(Io^7019267317035266663|(Ip^110) != 0)
	if p7 == 0 {
		goto ly
	}
	in = 0
	m.StepsLeft = b - 1
	ab = Fn8850(m, B, f+2480, in, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn8850(m, ab, 25869296, in, c)
	a = m.M
	b = m.StepsLeft
	if S == in {
		goto cN
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if p9 == 2 {
		goto cN
	}
	F = ab
	iq = p9
	b6 = S
lz:
	if iq <= 0 {
		goto lA
	}
	if iq != 2 {
		iy = F
		iz = b6
		goto lB
	}
	qp = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = qp
	if p7 == qp {
		goto lC
	}
	m.StepsLeft = b - 1
	eN = Fn8850(m, B, f+2480, 0, c)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto lD
	}
lE:
	is = 0
	m.StepsLeft = b - 1
	c6 = Fn8850(m, eN, 25869136, is, c)
	a = m.M
	b = m.StepsLeft
	qv = base.B2i32(c6 == is)
	if c6 == is {
		ac = eN
		ae = c6
		it = qv
		goto cO
	}
	qw = *(*int32)(unsafe.Add(a, uint32(c)))
	if qw != 2 {
		qK = qw
		c7 = eN
		bq = c6
		goto lF
	}
	ac = eN
	ae = c6
	it = qv
cO:
	qx = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = qx
	m.StepsLeft = b - 1
	qy = Fn8850(m, B, 25869124, qx, c)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto lG
	}
lH:
	qE = 0
	m.StepsLeft = b - 1
	Ee = Fn8850(m, qy, 25869136, qE, c)
	a = m.M
	b = m.StepsLeft
	if it == qE {
		goto lI
	}
lJ:
	Ei = *(*int32)(unsafe.Add(a, uint32(c)))
	qK = Ei
	c7 = qy
	bq = Ee
lF:
	if 0 < qK {
		goto lK
	}
	if bq == 0 {
		goto lL
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(bq)+108))
	if 13 <= Ej {
		goto lM
	}
	qL = bq
lN:
	iw = c7
	ix = qL
cP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	iy = iw
	iz = ix
lB:
	if iz != 0 {
		dg = iy
		am = iz
		goto aW
	}
	T = iy
ah:
	if T == 0 {
		goto C
	}
	rM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if rM != 0 {
		goto lO
	}
lP:
	iN = *(*int32)(unsafe.Add(a, uint32(T)+8))
	rO = 0
	if base.B2i32(iN == rO)|base.B2i32(iN == 25542640) == rO {
		goto lQ
	}
lR:
	fd = *(*int32)(unsafe.Add(a, uint32(T)+16))
	rP = 0
	if base.B2i32(fd == 25542640)|base.B2i32(fd == rP)|base.B2i32(fd == T+20) == rP {
		goto lS
	}
lT:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(T)+84)) = rQ
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = rQ
	Gk = *(*int32)(unsafe.Add(a, uint32(T)+96))
	if base.B2i32(T == 25542640)|base.B2i32(Gk != 19700503) != 0 {
		goto C
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(T)+100))
	if Gl != 19641227 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
C:
	if B == 0 {
		u = D
		U = E
		t = c
		o = f
		bk = al
		goto k
	}
	rR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if rR != 0 {
		goto lU
	}
lV:
	iO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	rT = 0
	if base.B2i32(iO == rT)|base.B2i32(iO == 25542640) == rT {
		goto lW
	}
lX:
	ff = *(*int32)(unsafe.Add(a, uint32(B)+16))
	rU = 0
	if base.B2i32(ff == 25542640)|base.B2i32(ff == rU)|base.B2i32(ff == B+20) == rU {
		goto lY
	}
lZ:
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = rV
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = rV
	Gn = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if base.B2i32(B == 25542640)|base.B2i32(Gn != 19700503) != 0 {
		u = D
		U = E
		t = c
		o = f
		bk = al
		goto k
	}
	Go = *(*int32)(unsafe.Add(a, uint32(B)+100))
	if Go != 19641227 {
		u = D
		U = E
		t = c
		o = f
		bk = al
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	u = D
	U = E
	t = c
	o = f
	bk = al
	goto k
gn:
	eF = E + 19
	goto M
gp:
	pX = *(*int32)(unsafe.Add(a, uint32(E)+28))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+8))
	if pY != 0 {
		eF = pY
		goto M
	}
	pZ = 8637602
	p0 = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	if p0 != 0 {
		goto l0
	}
	ik = pZ
l1:
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	if DF == 64 {
		goto l2
	}
	p1 = ik
l3:
	eF = p1
	goto M
l0:
	ik = p0
	goto l1
l2:
	p1 = pZ
	goto l3
lt:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto w
lu:
	p3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p4 = aL + 8
	m.StepsLeft = b - 1
	p5 = Fn8891(m, p3+20, il, aL+4, p4)
	a = m.M
	b = m.StepsLeft
	if p5 == -1 {
		goto l4
	}
	DR = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	DS = *(*int32)(unsafe.Add(a, uint32(B+12)))
	DT = *(*int32)(unsafe.Add(a, uint32(B+16)))
	m.StepsLeft = b - 1
	DU = Fn8846(m, p3, p5, DR, -1, DS, DT, 0, B, c)
	a = m.M
	b = m.StepsLeft
	goto w
cQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto w
l4:
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = p2
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+92)))
	if DJ == 0 {
		goto cQ
	}
	m.StepsLeft = b - 1
	DK = Fn8856(m, B, p4, aL+12, c)
	a = m.M
	b = m.StepsLeft
	DL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < DL {
		goto cQ
	}
	DM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	DN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	DO = *(*int32)(unsafe.Add(a, uint32(B+12)))
	DP = *(*int32)(unsafe.Add(a, uint32(B+16)))
	m.StepsLeft = b - 1
	DQ = Fn8846(m, DK, DM, DN, -1, DO, DP, 0, B, c)
	a = m.M
	b = m.StepsLeft
	goto w
lv:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2480)))
	if DX != 0 {
		goto lx
	}
	goto lw
ai:
	D6 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = eL
	iq = D6
	b6 = eM
	goto lz
ly:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = im
	m.StepsLeft = b - 1
	p8 = Fn8850(m, B, 25869124, im, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	DZ = Fn8850(m, p8, 25869296, im, c)
	a = m.M
	b = m.StepsLeft
	eL = p8
	eM = DZ
	goto ai
cN:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = qa
	m.StepsLeft = b - 1
	c5 = Fn8850(m, B, 25869124, qa, c)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto l5
	}
	qh = 0
	m.StepsLeft = b - 1
	qi = Fn8850(m, c5, 25869296, qh, c)
	a = m.M
	b = m.StepsLeft
	if S == qh {
		eL = c5
		eM = qi
		goto ai
	}
	qj = qi
l6:
	if S == 0 {
		goto aX
	}
	qk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if qk != 0 {
		goto l7
	}
l8:
	ip = *(*int32)(unsafe.Add(a, uint32(S)+8))
	qm = 0
	if base.B2i32(ip == qm)|base.B2i32(ip == 25542640) == qm {
		goto l9
	}
ma:
	eK = *(*int32)(unsafe.Add(a, uint32(S)+16))
	qn = 0
	if base.B2i32(eK == 25542640)|base.B2i32(eK == qn)|base.B2i32(eK == S+20) == qn {
		goto mb
	}
mc:
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = qo
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = qo
	D4 = *(*int32)(unsafe.Add(a, uint32(S)+96))
	if base.B2i32(S == 25542640)|base.B2i32(D4 != 19700503) != 0 {
		goto aX
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(S)+100))
	if D5 != 19641227 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
aX:
	eL = c5
	eM = qj
	goto ai
l5:
	if ab == 0 {
		goto aY
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if qb != 0 {
		goto md
	}
me:
	io = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	qd = 0
	if base.B2i32(io == qd)|base.B2i32(io == 25542640) == qd {
		goto mf
	}
mg:
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	qe = 0
	if base.B2i32(eI == 25542640)|base.B2i32(eI == qe)|base.B2i32(eI == ab+20) == qe {
		goto mh
	}
mi:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+84)) = qf
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = qf
	D1 = *(*int32)(unsafe.Add(a, uint32(ab)+96))
	if base.B2i32(ab == 25542640)|base.B2i32(D1 != 19700503) != 0 {
		goto aY
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(ab)+100))
	if D2 != 19641227 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
aY:
	m.StepsLeft = b - 1
	qg = Fn8850(m, c5, 25869296, 0, c)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		qj = qg
		goto l6
	}
	eL = c5
	eM = qg
	goto ai
md:
	eH = qb
mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(eH)+64))
	*(*int32)(unsafe.Add(a, uint32(eH)+64)) = D0 - 1
	qc = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if qc != 0 {
		eH = qc
		goto mj
	}
	goto me
mf:
	m.StepsLeft = b - 1
	Fn1062(m, io)
	a = m.M
	b = m.StepsLeft
	goto mg
mh:
	m.StepsLeft = b - 1
	Fn1062(m, eI)
	a = m.M
	b = m.StepsLeft
	goto mi
l7:
	eJ = qk
mk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(eJ)+64))
	*(*int32)(unsafe.Add(a, uint32(eJ)+64)) = D3 - 1
	ql = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	if ql != 0 {
		eJ = ql
		goto mk
	}
	goto l8
l9:
	m.StepsLeft = b - 1
	Fn1062(m, ip)
	a = m.M
	b = m.StepsLeft
	goto ma
mb:
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
	goto mc
aW:
	rH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if rH != 0 {
		goto ml
	}
mm:
	iM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	rJ = 0
	if base.B2i32(iM == rJ)|base.B2i32(iM == 25542640) == rJ {
		goto mn
	}
mo:
	fb = *(*int32)(unsafe.Add(a, uint32(am)+16))
	rK = 0
	if base.B2i32(fb == 25542640)|base.B2i32(fb == rK)|base.B2i32(fb == am+20) == rK {
		goto mp
	}
mq:
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(am)+84)) = rL
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = rL
	Gh = *(*int32)(unsafe.Add(a, uint32(am)+96))
	if base.B2i32(am == 25542640)|base.B2i32(Gh != 19700503) != 0 {
		T = dg
		goto ah
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if Gi != 19641227 {
		T = dg
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	T = dg
	goto ah
cR:
	eU = f + 2616
	bc = 0
	Ek = m.G0
	eV = Ek - 16
	m.G0 = eV
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = bc
	if c == bc {
		au = bc
		goto f
	}
	El = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < El {
		au = bc
		goto f
	}
	if s == 0 {
		goto mr
	}
	if at < 0 {
		goto cS
	}
	Em = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if Em <= at {
		goto cS
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+88))
	switch int32(uint32(c8) >> 28) {
	case 0, 6:
		goto ms
	case 1, 7, 14:
		goto mt
	case 2, 4, 5:
		goto mu
	case 3:
		goto mv
	case 8, 9:
		goto mw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	au = bc
f:
	m.G0 = eV + 16
	*(*int32)(unsafe.Add(a, uint32(f)+2548)) = au
	i = f + 44
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+2616))
	Ew = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Ew)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	eW = *(*int32)(unsafe.Add(a, uint32(f+2548)))
	if eW == 0 {
		goto mx
	}
	qN = -1
	qO = base.B2i32(b7 == qN)
	if qO&0|base.B2i32(b7 < qN) == 0 {
		goto my
	}
mz:
	Ez = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Ez)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
cT:
	EB = *(*int32)(unsafe.Add(a, uint32(c)))
	if EB <= 0 {
		goto mA
	}
mB:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if EK&4 == 0 {
		goto aZ
	}
	EL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	qY = EL - 4
	EM = *(*int32)(unsafe.Add(a, uint32(qY)))
	qZ = EM - 1
	*(*int32)(unsafe.Add(a, uint32(qY))) = qZ
	if qZ != 0 {
		goto aZ
	}
	EN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q0 = EN - 4
	if q0 == 25542640 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, q0)
	a = m.M
	b = m.StepsLeft
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = au
	br = at + 1
	eY = f + 2616
	be = 0
	EO = m.G0
	eZ = EO - 16
	m.G0 = eZ
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = be
	if c == be {
		av = be
		goto g
	}
	EP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < EP {
		av = be
		goto g
	}
	if s == 0 {
		goto mC
	}
	if br < 0 {
		goto cU
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if EQ <= br {
		goto cU
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)+88))
	switch int32(uint32(da) >> 28) {
	case 0, 6:
		goto mD
	case 1, 7, 14:
		goto mE
	case 2, 4, 5:
		goto mF
	case 3:
		goto mG
	case 8, 9:
		goto mH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	av = be
g:
	m.G0 = eZ + 16
	*(*int32)(unsafe.Add(a, uint32(f)+2548)) = av
	ca = *(*int32)(unsafe.Add(a, uint32(f)+2616))
	E0 = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(E0)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	e0 = *(*int32)(unsafe.Add(a, uint32(f+2548)))
	if e0 == 0 {
		goto mI
	}
	q1 = -1
	q2 = base.B2i32(ca == q1)
	if q2&0|base.B2i32(ca < q1) == 0 {
		goto mJ
	}
mK:
	E3 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(E3)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
cV:
	E5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if E5 <= 0 {
		goto mL
	}
mM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Fe&4 == 0 {
		goto a0
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rc = Ff - 4
	Fg = *(*int32)(unsafe.Add(a, uint32(rc)))
	rd = Fg - 1
	*(*int32)(unsafe.Add(a, uint32(rc))) = rd
	if rd != 0 {
		goto a0
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	re = Fh - 4
	if re == 25542640 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1062(m, re)
	a = m.M
	b = m.StepsLeft
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	bs = at | 2
	e2 = f + 2616
	bg = 0
	Fi = m.G0
	e3 = Fi - 16
	m.G0 = e3
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = bg
	if c == bg {
		aw = bg
		goto h
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Fj {
		aw = bg
		goto h
	}
	if s == 0 {
		goto mN
	}
	if bs < 0 {
		goto cW
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if Fk <= bs {
		goto cW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(s)+88))
	switch int32(uint32(dc) >> 28) {
	case 0, 6:
		goto mO
	case 1, 7, 14:
		goto mP
	case 2, 4, 5:
		goto mQ
	case 3:
		goto mR
	case 8, 9:
		goto mS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	aw = bg
h:
	m.G0 = e3 + 16
	*(*int32)(unsafe.Add(a, uint32(f)+2548)) = aw
	cd = *(*int32)(unsafe.Add(a, uint32(f)+2616))
	Fu = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Fu)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	e4 = *(*int32)(unsafe.Add(a, uint32(f+2548)))
	if e4 == 0 {
		goto mT
	}
	rf = -1
	rg = base.B2i32(cd == rf)
	if rg&0|base.B2i32(cd < rf) == 0 {
		goto mU
	}
mV:
	Fx = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Fx)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
cX:
	Fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if Fz <= 0 {
		goto mW
	}
mX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if FI&4 == 0 {
		goto a1
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rq = FJ - 4
	FK = *(*int32)(unsafe.Add(a, uint32(rq)))
	rr = FK - 1
	*(*int32)(unsafe.Add(a, uint32(rq))) = rr
	if rr != 0 {
		goto a1
	}
	FL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rs = FL - 4
	if rs == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, rs)
	a = m.M
	b = m.StepsLeft
a1:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	bt = at + 3
	e6 = f + 2616
	bi = 0
	FM = m.G0
	e7 = FM - 16
	m.G0 = e7
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = bi
	if c == bi {
		ax = bi
		goto i
	}
	FN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < FN {
		ax = bi
		goto i
	}
	if s == 0 {
		goto mY
	}
	if bt < 0 {
		goto cY
	}
	FO = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if FO <= bt {
		goto cY
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)+88))
	switch int32(uint32(de) >> 28) {
	case 0, 6:
		goto mZ
	case 1, 7, 14:
		goto m0
	case 2, 4, 5:
		goto m1
	case 3:
		goto m2
	case 8, 9:
		goto m3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	ax = bi
i:
	m.G0 = e7 + 16
	*(*int32)(unsafe.Add(a, uint32(f)+2548)) = ax
	cg = *(*int32)(unsafe.Add(a, uint32(f)+2616))
	FY = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(FY)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	e8 = *(*int32)(unsafe.Add(a, uint32(f+2548)))
	if e8 == 0 {
		goto m4
	}
	rt = -1
	ru = base.B2i32(cg == rt)
	if ru&0|base.B2i32(cg < rt) == 0 {
		goto m5
	}
m6:
	F1 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(F1)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
cZ:
	F3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if F3 <= 0 {
		goto m7
	}
m8:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Gc&4 == 0 {
		goto a2
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rE = Gd - 4
	Ge = *(*int32)(unsafe.Add(a, uint32(rE)))
	rF = Ge - 1
	*(*int32)(unsafe.Add(a, uint32(rE))) = rF
	if rF != 0 {
		goto a2
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rG = Gf - 4
	if rG == 25542640 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1062(m, rG)
	a = m.M
	b = m.StepsLeft
a2:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	dg = qM
	am = s
	goto aW
lM:
	qM = c7
	s = bq
	at = 9
	goto cR
lA:
	if b6 == 0 {
		goto m9
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(b6)+108))
	if D7 < 4 {
		iw = F
		ix = b6
		goto cP
	}
	qM = F
	s = b6
	at = 0
	goto cR
m9:
	iw = F
	ix = 0
	goto cP
lC:
	ac = F
	ae = 0
	it = 1
	goto cO
lD:
	if F == 0 {
		goto a3
	}
	qq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if qq != 0 {
		goto na
	}
nb:
	ir = *(*int32)(unsafe.Add(a, uint32(F)+8))
	qs = 0
	if base.B2i32(ir == qs)|base.B2i32(ir == 25542640) == qs {
		goto nc
	}
nd:
	eP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	qt = 0
	if base.B2i32(eP == 25542640)|base.B2i32(eP == qt)|base.B2i32(eP == F+20) == qt {
		goto ne
	}
nf:
	qu = 0
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = qu
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = qu
	D9 = *(*int32)(unsafe.Add(a, uint32(F)+96))
	if base.B2i32(F == 25542640)|base.B2i32(D9 != 19700503) != 0 {
		goto a3
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(F)+100))
	if Ea != 19641227 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
a3:
	goto lE
na:
	eO = qq
ng:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(eO)+64))
	*(*int32)(unsafe.Add(a, uint32(eO)+64)) = D8 - 1
	qr = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if qr != 0 {
		eO = qr
		goto ng
	}
	goto nb
nc:
	m.StepsLeft = b - 1
	Fn1062(m, ir)
	a = m.M
	b = m.StepsLeft
	goto nd
ne:
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	goto nf
lG:
	if ac == 0 {
		goto a4
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if qz != 0 {
		goto nh
	}
ni:
	iu = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	qB = 0
	if base.B2i32(iu == qB)|base.B2i32(iu == 25542640) == qB {
		goto nj
	}
nk:
	eR = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	qC = 0
	if base.B2i32(eR == 25542640)|base.B2i32(eR == qC)|base.B2i32(eR == ac+20) == qC {
		goto nl
	}
nm:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+84)) = qD
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = qD
	Ec = *(*int32)(unsafe.Add(a, uint32(ac)+96))
	if base.B2i32(ac == 25542640)|base.B2i32(Ec != 19700503) != 0 {
		goto a4
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(ac)+100))
	if Ed != 19641227 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
a4:
	goto lH
nh:
	eQ = qz
nn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(eQ)+64))
	*(*int32)(unsafe.Add(a, uint32(eQ)+64)) = Eb - 1
	qA = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if qA != 0 {
		eQ = qA
		goto nn
	}
	goto ni
nj:
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
	goto nk
nl:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	goto nm
lI:
	if ae == 0 {
		goto a5
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if qF != 0 {
		goto no
	}
np:
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	qH = 0
	if base.B2i32(iv == qH)|base.B2i32(iv == 25542640) == qH {
		goto nq
	}
nr:
	eT = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	qI = 0
	if base.B2i32(eT == 25542640)|base.B2i32(eT == qI)|base.B2i32(eT == ae+20) == qI {
		goto ns
	}
nt:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+84)) = qJ
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = qJ
	Eg = *(*int32)(unsafe.Add(a, uint32(ae)+96))
	if base.B2i32(ae == 25542640)|base.B2i32(Eg != 19700503) != 0 {
		goto a5
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(ae)+100))
	if Eh != 19641227 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
a5:
	goto lJ
no:
	eS = qF
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(eS)+64))
	*(*int32)(unsafe.Add(a, uint32(eS)+64)) = Ef - 1
	qG = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if qG != 0 {
		eS = qG
		goto nu
	}
	goto np
nq:
	m.StepsLeft = b - 1
	Fn1062(m, iv)
	a = m.M
	b = m.StepsLeft
	goto nr
ns:
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	goto nt
lK:
	if bq != 0 {
		dg = c7
		am = bq
		goto aW
	}
	T = c7
	goto ah
lL:
	qL = 0
	goto lN
mr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	au = bc
	goto f
cS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	au = bc
	goto f
mt:
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	au = bc
	goto f
mv:
	m.StepsLeft = b - 1
	Ev = Fn8843(m, s, c8, at, eU, c)
	a = m.M
	b = m.StepsLeft
	au = Ev
	goto f
mw:
	Es = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Et = Fn8894(m, Es+20, c8, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Eu = Fn8843(m, s, Et, at, eU, c)
	a = m.M
	b = m.StepsLeft
	au = Eu
	goto f
mu:
	Ep = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Eq = Fn8892(m, Ep+20, c8, at, eV+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Er = Fn8843(m, s, Eq, at, eU, c)
	a = m.M
	b = m.StepsLeft
	au = Er
	goto f
ms:
	En = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Eo = Fn8876(m, En+20, c8, eU)
	a = m.M
	b = m.StepsLeft
	au = Eo
	goto f
mx:
	Ex = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Ex)
	goto cT
a6:
	if b8 <= 1023 {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b8
	qQ = 65512
nw:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eW
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(qQ)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b8 + 1
	goto cT
nx:
	if b7 != -1 {
		b8 = b7
		goto a6
	}
	iA = 0
ny:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = iA + 2
	EA = int32(*(*uint16)(unsafe.Add(a, uint32(eW+iA))))
	if EA != 0 {
		iA = qP
		goto ny
	}
	b8 = (qP - 2) >> 1
	goto a6
my:
	if qO|0 != 0 {
		goto nx
	}
	Ey = int32(*(*uint16)(unsafe.Add(a, uint32(eW+b7<<1))))
	if Ey == 0 {
		b8 = b7
		goto a6
	}
	goto mz
nv:
	qQ = b8<<5 | 8
	goto nw
mA:
	m.StepsLeft = b - 1
	bd = Fn8750(m, D+4152, i, 0)
	a = m.M
	b = m.StepsLeft
	qR = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	if qR&17 != 0 {
		goto aj
	}
	qS = bd + 6
	EC = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	c9 = base.I32_extend16_s(qR)
	if c9 < 0 {
		goto nz
	}
	b9 = c9 >> 5
nA:
	ED = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	qT = c9 & 2
	if qT != 0 {
		goto nB
	}
	qU = ED
nC:
	if b9 < qU {
		goto nD
	}
	if b9 == 2147483647 {
		goto aj
	}
c0:
	iB = 0
	qW = 1
	m.StepsLeft = b - 1
	EG = Fn8754(m, bd, b9+qW, -1, qW, iB, iB)
	a = m.M
	b = m.StepsLeft
	if EG == iB {
		goto aj
	}
	EH = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if EI&2 != 0 {
		goto nE
	}
	qX = EH
nF:
	iC = qX
c1:
	EJ = 0
	*(*uint16)(unsafe.Add(a, uint32(iC+b9<<1))) = uint16(EJ)
aj:
	goto mB
nz:
	b9 = EC
	goto nA
nB:
	qU = 29
	goto nC
nD:
	qV = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if qT != 0 {
		goto nG
	}
	eX = qV
nH:
	if c9&8 != 0 {
		goto nI
	}
	if c9&4 == 0 {
		iC = eX
		goto c1
	}
	EF = *(*int32)(unsafe.Add(a, uint32(qV-4)))
	if EF != 1 {
		goto c0
	}
	iC = eX
	goto c1
nG:
	eX = qS
	goto nH
nI:
	EE = int32(*(*uint16)(unsafe.Add(a, uint32(eX+b9<<1))))
	if EE != 0 {
		goto c0
	}
	goto aj
nE:
	qX = qS
	goto nF
mC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	av = be
	goto g
cU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	av = be
	goto g
mE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	av = be
	goto g
mG:
	m.StepsLeft = b - 1
	EZ = Fn8843(m, s, da, br, eY, c)
	a = m.M
	b = m.StepsLeft
	av = EZ
	goto g
mH:
	EW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	EX = Fn8894(m, EW+20, da, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	EY = Fn8843(m, s, EX, br, eY, c)
	a = m.M
	b = m.StepsLeft
	av = EY
	goto g
mF:
	ET = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	EU = Fn8892(m, ET+20, da, br, eZ+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	EV = Fn8843(m, s, EU, br, eY, c)
	a = m.M
	b = m.StepsLeft
	av = EV
	goto g
mD:
	ER = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	ES = Fn8876(m, ER+20, da, eY)
	a = m.M
	b = m.StepsLeft
	av = ES
	goto g
mI:
	E1 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(E1)
	goto cV
a7:
	if cb <= 1023 {
		goto nJ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cb
	q4 = 65512
nK:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(q4)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cb + 1
	goto cV
nL:
	if ca != -1 {
		cb = ca
		goto a7
	}
	iD = 0
nM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = iD + 2
	E4 = int32(*(*uint16)(unsafe.Add(a, uint32(e0+iD))))
	if E4 != 0 {
		iD = q3
		goto nM
	}
	cb = (q3 - 2) >> 1
	goto a7
mJ:
	if q2|0 != 0 {
		goto nL
	}
	E2 = int32(*(*uint16)(unsafe.Add(a, uint32(e0+ca<<1))))
	if E2 == 0 {
		cb = ca
		goto a7
	}
	goto mK
nJ:
	q4 = cb<<5 | 8
	goto nK
mL:
	m.StepsLeft = b - 1
	bf = Fn8750(m, D+4216, i, 0)
	a = m.M
	b = m.StepsLeft
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+4)))
	if q5&17 != 0 {
		goto ak
	}
	q6 = bf + 6
	E6 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	db = base.I32_extend16_s(q5)
	if db < 0 {
		goto nN
	}
	cc = db >> 5
nO:
	E7 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	q7 = db & 2
	if q7 != 0 {
		goto nP
	}
	q8 = E7
nQ:
	if cc < q8 {
		goto nR
	}
	if cc == 2147483647 {
		goto ak
	}
c2:
	iE = 0
	ra = 1
	m.StepsLeft = b - 1
	Fa = Fn8754(m, bf, cc+ra, -1, ra, iE, iE)
	a = m.M
	b = m.StepsLeft
	if Fa == iE {
		goto ak
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if Fc&2 != 0 {
		goto nS
	}
	rb = Fb
nT:
	iF = rb
c3:
	Fd = 0
	*(*uint16)(unsafe.Add(a, uint32(iF+cc<<1))) = uint16(Fd)
ak:
	goto mM
nN:
	cc = E6
	goto nO
nP:
	q8 = 29
	goto nQ
nR:
	q9 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if q7 != 0 {
		goto nU
	}
	e1 = q9
nV:
	if db&8 != 0 {
		goto nW
	}
	if db&4 == 0 {
		iF = e1
		goto c3
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(q9-4)))
	if E9 != 1 {
		goto c2
	}
	iF = e1
	goto c3
nU:
	e1 = q6
	goto nV
nW:
	E8 = int32(*(*uint16)(unsafe.Add(a, uint32(e1+cc<<1))))
	if E8 != 0 {
		goto c2
	}
	goto ak
nS:
	rb = q6
	goto nT
mN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	aw = bg
	goto h
cW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	aw = bg
	goto h
mP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	aw = bg
	goto h
mR:
	m.StepsLeft = b - 1
	Ft = Fn8843(m, s, dc, bs, e2, c)
	a = m.M
	b = m.StepsLeft
	aw = Ft
	goto h
mS:
	Fq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fr = Fn8894(m, Fq+20, dc, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fs = Fn8843(m, s, Fr, bs, e2, c)
	a = m.M
	b = m.StepsLeft
	aw = Fs
	goto h
mQ:
	Fn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fo = Fn8892(m, Fn+20, dc, bs, e3+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fp = Fn8843(m, s, Fo, bs, e2, c)
	a = m.M
	b = m.StepsLeft
	aw = Fp
	goto h
mO:
	Fl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fm = Fn8876(m, Fl+20, dc, e2)
	a = m.M
	b = m.StepsLeft
	aw = Fm
	goto h
mT:
	Fv = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Fv)
	goto cX
a8:
	if ce <= 1023 {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ce
	ri = 65512
nY:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e4
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ri)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ce + 1
	goto cX
nZ:
	if cd != -1 {
		ce = cd
		goto a8
	}
	iG = 0
n0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rh = iG + 2
	Fy = int32(*(*uint16)(unsafe.Add(a, uint32(e4+iG))))
	if Fy != 0 {
		iG = rh
		goto n0
	}
	ce = (rh - 2) >> 1
	goto a8
mU:
	if rg|0 != 0 {
		goto nZ
	}
	Fw = int32(*(*uint16)(unsafe.Add(a, uint32(e4+cd<<1))))
	if Fw == 0 {
		ce = cd
		goto a8
	}
	goto mV
nX:
	ri = ce<<5 | 8
	goto nY
mW:
	m.StepsLeft = b - 1
	bh = Fn8750(m, D+4280, i, 0)
	a = m.M
	b = m.StepsLeft
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+4)))
	if rj&17 != 0 {
		goto al
	}
	rk = bh + 6
	FA = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	dd = base.I32_extend16_s(rj)
	if dd < 0 {
		goto n1
	}
	cf = dd >> 5
n2:
	FB = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	rl = dd & 2
	if rl != 0 {
		goto n3
	}
	rm = FB
n4:
	if cf < rm {
		goto n5
	}
	if cf == 2147483647 {
		goto al
	}
c4:
	iH = 0
	ro = 1
	m.StepsLeft = b - 1
	FE = Fn8754(m, bh, cf+ro, -1, ro, iH, iH)
	a = m.M
	b = m.StepsLeft
	if FE == iH {
		goto al
	}
	FF = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if FG&2 != 0 {
		goto n6
	}
	rp = FF
n7:
	iI = rp
c5:
	FH = 0
	*(*uint16)(unsafe.Add(a, uint32(iI+cf<<1))) = uint16(FH)
al:
	goto mX
n1:
	cf = FA
	goto n2
n3:
	rm = 29
	goto n4
n5:
	rn = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if rl != 0 {
		goto n8
	}
	e5 = rn
n9:
	if dd&8 != 0 {
		goto oa
	}
	if dd&4 == 0 {
		iI = e5
		goto c5
	}
	FD = *(*int32)(unsafe.Add(a, uint32(rn-4)))
	if FD != 1 {
		goto c4
	}
	iI = e5
	goto c5
n8:
	e5 = rk
	goto n9
oa:
	FC = int32(*(*uint16)(unsafe.Add(a, uint32(e5+cf<<1))))
	if FC != 0 {
		goto c4
	}
	goto al
n6:
	rp = rk
	goto n7
mY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	ax = bi
	goto i
cY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	ax = bi
	goto i
m0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	ax = bi
	goto i
m2:
	m.StepsLeft = b - 1
	FX = Fn8843(m, s, de, bt, e6, c)
	a = m.M
	b = m.StepsLeft
	ax = FX
	goto i
m3:
	FU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	FV = Fn8894(m, FU+20, de, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	FW = Fn8843(m, s, FV, bt, e6, c)
	a = m.M
	b = m.StepsLeft
	ax = FW
	goto i
m1:
	FR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	FS = Fn8892(m, FR+20, de, bt, e7+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	FT = Fn8843(m, s, FS, bt, e6, c)
	a = m.M
	b = m.StepsLeft
	ax = FT
	goto i
mZ:
	FP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	FQ = Fn8876(m, FP+20, de, e6)
	a = m.M
	b = m.StepsLeft
	ax = FQ
	goto i
m4:
	FZ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(FZ)
	goto cZ
a9:
	if ch <= 1023 {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ch
	rw = 65512
oc:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(rw)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ch + 1
	goto cZ
od:
	if cg != -1 {
		ch = cg
		goto a9
	}
	iJ = 0
oe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rv = iJ + 2
	F2 = int32(*(*uint16)(unsafe.Add(a, uint32(e8+iJ))))
	if F2 != 0 {
		iJ = rv
		goto oe
	}
	ch = (rv - 2) >> 1
	goto a9
m5:
	if ru|0 != 0 {
		goto od
	}
	F0 = int32(*(*uint16)(unsafe.Add(a, uint32(e8+cg<<1))))
	if F0 == 0 {
		ch = cg
		goto a9
	}
	goto m6
ob:
	rw = ch<<5 | 8
	goto oc
m7:
	m.StepsLeft = b - 1
	bj = Fn8750(m, D+4344, i, 0)
	a = m.M
	b = m.StepsLeft
	rx = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+4)))
	if rx&17 != 0 {
		goto am
	}
	ry = bj + 6
	F4 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	df = base.I32_extend16_s(rx)
	if df < 0 {
		goto of
	}
	ci = df >> 5
og:
	F5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	rz = df & 2
	if rz != 0 {
		goto oh
	}
	rA = F5
oi:
	if ci < rA {
		goto oj
	}
	if ci == 2147483647 {
		goto am
	}
c6:
	iK = 0
	rC = 1
	m.StepsLeft = b - 1
	F8 = Fn8754(m, bj, ci+rC, -1, rC, iK, iK)
	a = m.M
	b = m.StepsLeft
	if F8 == iK {
		goto am
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if Ga&2 != 0 {
		goto ok
	}
	rD = F9
ol:
	iL = rD
c7:
	Gb = 0
	*(*uint16)(unsafe.Add(a, uint32(iL+ci<<1))) = uint16(Gb)
am:
	goto m8
of:
	ci = F4
	goto og
oh:
	rA = 29
	goto oi
oj:
	rB = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if rz != 0 {
		goto om
	}
	e9 = rB
on:
	if df&8 != 0 {
		goto oo
	}
	if df&4 == 0 {
		iL = e9
		goto c7
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(rB-4)))
	if F7 != 1 {
		goto c6
	}
	iL = e9
	goto c7
om:
	e9 = ry
	goto on
oo:
	F6 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+ci<<1))))
	if F6 != 0 {
		goto c6
	}
	goto am
ok:
	rD = ry
	goto ol
ml:
	fa = rH
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(fa)+64))
	*(*int32)(unsafe.Add(a, uint32(fa)+64)) = Gg - 1
	rI = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	if rI != 0 {
		fa = rI
		goto op
	}
	goto mm
mn:
	m.StepsLeft = b - 1
	Fn1062(m, iM)
	a = m.M
	b = m.StepsLeft
	goto mo
mp:
	m.StepsLeft = b - 1
	Fn1062(m, fb)
	a = m.M
	b = m.StepsLeft
	goto mq
lO:
	fc = rM
oq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(fc)+64))
	*(*int32)(unsafe.Add(a, uint32(fc)+64)) = Gj - 1
	rN = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	if rN != 0 {
		fc = rN
		goto oq
	}
	goto lP
lQ:
	m.StepsLeft = b - 1
	Fn1062(m, iN)
	a = m.M
	b = m.StepsLeft
	goto lR
lS:
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
	goto lT
lU:
	fe = rR
or:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(fe)+64))
	*(*int32)(unsafe.Add(a, uint32(fe)+64)) = Gm - 1
	rS = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	if rS != 0 {
		fe = rS
		goto or
	}
	goto lV
lW:
	m.StepsLeft = b - 1
	Fn1062(m, iO)
	a = m.M
	b = m.StepsLeft
	goto lX
lY:
	m.StepsLeft = b - 1
	Fn1062(m, ff)
	a = m.M
	b = m.StepsLeft
	goto lZ
dU:
	Gq = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+2484)) = uint16(Gq)
	*(*int32)(unsafe.Add(a, uint32(o)+2480)) = 25837860
	rX = 4
	rY = 0
	m.StepsLeft = b - 1
	bu = Fn8750(m, o+2480, rW+rX, rY)
	a = m.M
	b = m.StepsLeft
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[40]))))
	if Gr&rX == rY {
		goto ba
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	rZ = Gs - 4
	Gt = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r0 = Gt - 1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r0
	if r0 != 0 {
		goto ba
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	r1 = Gu - 4
	if r1 == 25542640 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1062(m, r1)
	a = m.M
	b = m.StepsLeft
ba:
	r2 = u + 4408
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2484)))
	*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[40]))) = uint16(iP)
	iQ = base.I32_extend16_s(iP)
	if iP&2 != 0 {
		goto os
	}
	Iq = *(*int64)(unsafe.Add(a, uint32(bu)+12))
	*(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[61]))) = Iq
	if 0 <= iQ {
		goto D
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62]))) = Gy
D:
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[40]))))
	if r7&17 != 0 {
		goto an
	}
	r8 = u + 4414
	Gz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	dh = base.I32_extend16_s(r7)
	if dh < 0 {
		goto ot
	}
	cj = dh >> 5
ou:
	GA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	r9 = dh & 2
	if r9 != 0 {
		goto ov
	}
	sa = GA
ow:
	if cj < sa {
		goto ox
	}
	if cj == 2147483647 {
		goto an
	}
c8:
	iR = 0
	sc = 1
	m.StepsLeft = b - 1
	GD = Fn8754(m, r2, cj+sc, -1, sc, iR, iR)
	a = m.M
	b = m.StepsLeft
	if GD == iR {
		goto an
	}
	GE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[40]))))
	if GF&2 != 0 {
		goto oy
	}
	sd = GE
oz:
	iS = sd
c9:
	GG = 0
	*(*uint16)(unsafe.Add(a, uint32(iS+cj<<1))) = uint16(GG)
an:
	goto dV
os:
	if bu == r2 {
		goto da
	}
	r3 = iQ >> 5 << 1
	if r3 == 0 {
		goto da
	}
	base.MemoryCopy(m, u+4414, bu+6, r3)
da:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 25837860
	if iQ&4 == 0 {
		goto D
	}
	Gv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	r4 = Gv - 4
	Gw = *(*int32)(unsafe.Add(a, uint32(r4)))
	r5 = Gw - 1
	*(*int32)(unsafe.Add(a, uint32(r4))) = r5
	if r5 != 0 {
		goto D
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	r6 = Gx - 4
	if r6 == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, r6)
	a = m.M
	b = m.StepsLeft
	goto D
ot:
	cj = Gz
	goto ou
ov:
	sa = 29
	goto ow
ox:
	sb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	if r9 != 0 {
		goto oA
	}
	fg = sb
oB:
	if dh&8 != 0 {
		goto oC
	}
	if dh&4 == 0 {
		iS = fg
		goto c9
	}
	GC = *(*int32)(unsafe.Add(a, uint32(sb-4)))
	if GC != 1 {
		goto c8
	}
	iS = fg
	goto c9
oA:
	fg = r8
	goto oB
oC:
	GB = int32(*(*uint16)(unsafe.Add(a, uint32(fg+cj<<1))))
	if GB != 0 {
		goto c8
	}
	goto an
oy:
	sd = r8
	goto oz
bp:
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	switch G2 {
	case 0:
		goto oD
	case 1:
		goto oE
	case 2:
		goto oF
	default:
		goto z
	}
db:
	*(*int32)(unsafe.Add(a, _consts[53])) = i3
	dq = i3
	goto A
dW:
	GJ = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(GJ)
	sf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < sf {
		i3 = sf
		goto db
	}
	sg = 0
	GK = 4
	GL = *(*int32)(unsafe.Add(a, uint32(t)))
	if GL <= sg {
		goto oG
	}
oH:
	fi = 0
dc:
	*(*int32)(unsafe.Add(a, _consts[51])) = fi
	sj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < sj {
		i3 = sj
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(fi)+20)) = 5251
	*(*int32)(unsafe.Add(a, _consts[63])) = 5252
	*(*int32)(unsafe.Add(a, _consts[64])) = 1363
	iY = 0
	m.StepsLeft = b - 1
	af = Fn8848(m, iY, iY, 8536756, 2, t)
	a = m.M
	b = m.StepsLeft
	GO = *(*int32)(unsafe.Add(a, uint32(t)))
	if GO <= iY {
		goto oI
	}
oJ:
	if af == 0 {
		goto bb
	}
	sq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if sq != 0 {
		goto oK
	}
oL:
	i0 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ss = 0
	if base.B2i32(i0 == ss)|base.B2i32(i0 == 25542640) == ss {
		goto oM
	}
oN:
	fm = *(*int32)(unsafe.Add(a, uint32(af)+16))
	st = 0
	if base.B2i32(fm == 25542640)|base.B2i32(fm == st)|base.B2i32(fm == af+20) == st {
		goto oO
	}
oP:
	su = 0
	*(*int32)(unsafe.Add(a, uint32(af)+84)) = su
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = su
	GZ = *(*int32)(unsafe.Add(a, uint32(af)+96))
	if base.B2i32(af == 25542640)|base.B2i32(GZ != 19700503) != 0 {
		goto bb
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(af)+100))
	if G1 != 19641227 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
bb:
	i1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[53])) = i1
	if 0 < i1 {
		dq = i1
		goto A
	}
	goto bp
oG:
	m.StepsLeft = b - 1
	Q = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto oQ
	}
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = sg
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(Q)+48)) = uint8(GK)
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = 1056964608
	iT = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = iT
	iU = iT * 12
	if iU == 0 {
		goto oR
	}
	m.StepsLeft = b - 1
	iV = Fn1061(m, iU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q))) = iV
	if iV == 0 {
		goto oS
	}
	iW = iV
oT:
	fh = iW
oU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(fh))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(fh+8))) = 0
	si = fh + 12
	if uint32(si) < uint32(iU+iW) {
		fh = si
		goto oU
	}
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = iX
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = iX
	GM = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+49)) = uint8(GM)
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(iT), float32(0.5)))
	GN = *(*int32)(unsafe.Add(a, uint32(t)))
	if iX < GN {
		goto dd
	}
	fi = Q
	goto dc
oQ:
	*(*int32)(unsafe.Add(a, uint32(t))) = 7
	fi = 0
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto oH
oS:
	*(*int32)(unsafe.Add(a, uint32(t))) = 7
	goto dd
oR:
	sh = 25542640
	*(*int32)(unsafe.Add(a, uint32(Q))) = sh
	iW = sh
	goto oT
oI:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 25871356
	GP = 8536810
	GQ = m.G0
	ad = GQ - 144
	m.G0 = ad
	GR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < GR {
		goto bc
	}
	sk = ad + 32
	base.MemoryFill(m, sk, int32(0), int32(112))
	GS = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if GS != 0 {
		goto oV
	}
	sl = af
oW:
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, sl, ad+12, o+44, t)
	a = m.M
	b = m.StepsLeft
oX:
	sm = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	if sm != 0 {
		goto oY
	}
oZ:
	iZ = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	so = 0
	if base.B2i32(iZ == so)|base.B2i32(iZ == 25542640) == so {
		goto o0
	}
o1:
	fk = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	sp = 0
	if base.B2i32(fk == 25542640)|base.B2i32(fk == sp)|base.B2i32(fk == ad+52) == sp {
		goto o2
	}
o3:
	GW = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if GW != 19700503 {
		goto bc
	}
	GX = *(*int32)(unsafe.Add(a, uint32(ad)+132))
	if GX != 19641227 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad+32)
	a = m.M
	b = m.StepsLeft
bc:
	m.G0 = ad + 144
	goto oJ
oV:
	m.StepsLeft = b - 1
	GT = Fn8850(m, af, GP, sk, t)
	a = m.M
	b = m.StepsLeft
	GU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < GU {
		goto oX
	}
	sl = GT
	goto oW
oY:
	fj = sm
o4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GV = *(*int32)(unsafe.Add(a, uint32(fj)+64))
	*(*int32)(unsafe.Add(a, uint32(fj)+64)) = GV - 1
	sn = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if sn != 0 {
		fj = sn
		goto o4
	}
	goto oZ
o0:
	m.StepsLeft = b - 1
	Fn1062(m, iZ)
	a = m.M
	b = m.StepsLeft
	goto o1
o2:
	m.StepsLeft = b - 1
	Fn1062(m, fk)
	a = m.M
	b = m.StepsLeft
	goto o3
oK:
	fl = sq
o5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GY = *(*int32)(unsafe.Add(a, uint32(fl)+64))
	*(*int32)(unsafe.Add(a, uint32(fl)+64)) = GY - 1
	sr = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if sr != 0 {
		fl = sr
		goto o5
	}
	goto oL
oM:
	m.StepsLeft = b - 1
	Fn1062(m, i0)
	a = m.M
	b = m.StepsLeft
	goto oN
oO:
	m.StepsLeft = b - 1
	Fn1062(m, fm)
	a = m.M
	b = m.StepsLeft
	goto oP
bd:
	sy = 0
	m.StepsLeft = b - 1
	Fn8518(m, o+44, i4, sy, t)
	a = m.M
	b = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*uint8)(unsafe.Add(a, uint32(o)+2484)) = uint8(sy)
	*(*int32)(unsafe.Add(a, uint32(o)+2480)) = 25543456
	ag = o + 2480
	G4 = m.G0
	fn = G4 - 32
	m.G0 = fn
	sz = *(*int32)(unsafe.Add(a, _consts[34]))
	if sz == 0 {
		goto o6
	}
	i6 = sz
o7:
	if ag == i6 {
		goto o8
	}
	i7 = o + 2484
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if G6 != 2 {
		goto be
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if dj == 0 {
		goto be
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	sA = 0
	if base.B2i32(i8 == sA)|base.B2i32(i8 == 25542640) == sA {
		goto o9
	}
pa:
	i9 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	sB = 0
	if base.B2i32(i9 == sB)|base.B2i32(i9 == 25542640) == sB {
		goto pb
	}
pc:
	if dj == 25542640 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
be:
	G7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i7))) = uint8(G7)
	m.StepsLeft = b - 1
	Fn8478(m, i7, i6+4)
	a = m.M
	b = m.StepsLeft
o8:
	m.G0 = fn + 32
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if G8 != 0 {
		goto pd
	}
pe:
	if U != ag {
		goto pf
	}
pg:
	sE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+2616)) = sE
	fo = o + 2616
	jc = m.G0
	an = jc + -64
	m.G0 = an
	Hc = *(*int32)(unsafe.Add(a, uint32(fo)))
	if sE < Hc {
		goto ao
	}
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	switch Hd {
	case 0:
		jd = 8637602
		goto bf
	case 1:
		goto ph
	case 2:
		goto pi
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oF:
	G3 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	sw = *(*int32)(unsafe.Add(a, uint32(G3)+4))
	if sw != 0 {
		goto pj
	}
	sx = 8637602
pk:
	i4 = sx
	di = U + 5
	goto bd
oE:
	i4 = U + 19
	di = U + 5
	goto bd
oD:
	sv = 8637602
	i4 = sv
	di = sv
	goto bd
pj:
	sx = sw
	goto pk
o6:
	*(*int32)(unsafe.Add(a, uint32(fn)+28)) = 0
	m.StepsLeft = b - 1
	G5 = Fn8475(m, fn+28)
	a = m.M
	b = m.StepsLeft
	i6 = G5
	goto o7
o9:
	m.StepsLeft = b - 1
	Fn1062(m, i8)
	a = m.M
	b = m.StepsLeft
	goto pa
pb:
	m.StepsLeft = b - 1
	Fn1062(m, i9)
	a = m.M
	b = m.StepsLeft
	goto pc
pd:
	G9 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if G9 != 0 {
		bv = di
		ck = i5
		goto bn
	}
	goto pe
pf:
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2484)))
	if Ha != 2 {
		goto bg
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if dk == 0 {
		goto bg
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	sC = 0
	if base.B2i32(ja == sC)|base.B2i32(ja == 25542640) == sC {
		goto pl
	}
pm:
	jb = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	sD = 0
	if base.B2i32(jb == sD)|base.B2i32(jb == 25542640) == sD {
		goto pn
	}
po:
	if dk == 25542640 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
bg:
	Hb = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+2484)) = uint8(Hb)
	m.StepsLeft = b - 1
	Fn8478(m, o+2484, bk)
	a = m.M
	b = m.StepsLeft
	goto pg
pl:
	m.StepsLeft = b - 1
	Fn1062(m, ja)
	a = m.M
	b = m.StepsLeft
	goto pm
pn:
	m.StepsLeft = b - 1
	Fn1062(m, jb)
	a = m.M
	b = m.StepsLeft
	goto po
pp:
	Hl = *(*int32)(unsafe.Add(a, uint32(o)+2616))
	if 0 < Hl {
		dm = di
		dn = i5
		goto I
	}
	sL = 8637602
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2484)))
	switch Hm {
	case 0:
		dm = sL
		dn = sL
		goto I
	case 1:
		goto dT
	case 2:
		goto dS
	default:
		goto z
	}
ao:
	m.G0 = an - -64
	goto pp
bf:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(an)+52)) = je
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(an)+8)) = uint16(je)
	*(*int32)(unsafe.Add(a, uint32(an))) = jc + -55
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = an
	m.StepsLeft = b - 1
	Fn8515(m, jd, jc+-8, fo)
	a = m.M
	b = m.StepsLeft
	sH = *(*int32)(unsafe.Add(a, uint32(fo)))
	if je < sH {
		goto pq
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Hi = Fn8480(m, ag, Hh, 0)
	a = m.M
	b = m.StepsLeft
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if Hj != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = 1
bh:
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if Hk == 0 {
		goto ao
	}
	sK = *(*int32)(unsafe.Add(a, uint32(an)))
	if sK == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, sK)
	a = m.M
	b = m.StepsLeft
	goto ao
ph:
	jd = o + 2499
	goto bf
pi:
	He = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	sF = *(*int32)(unsafe.Add(a, uint32(He)+4))
	if sF != 0 {
		goto pr
	}
	sG = 8637602
ps:
	jd = sG
	goto bf
pr:
	sG = sF
	goto ps
pq:
	if sH != 7 {
		goto bh
	}
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if Hf != 2 {
		goto bi
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if dl == 0 {
		goto bi
	}
	jf = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	sI = 0
	if base.B2i32(jf == sI)|base.B2i32(jf == 25542640) == sI {
		goto pt
	}
pu:
	jg = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	sJ = 0
	if base.B2i32(jg == sJ)|base.B2i32(jg == 25542640) == sJ {
		goto pv
	}
pw:
	if dl == 25542640 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
bi:
	Hg = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(Hg)
	goto bh
pt:
	m.StepsLeft = b - 1
	Fn1062(m, jf)
	a = m.M
	b = m.StepsLeft
	goto pu
pv:
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	goto pw
dO:
	sM = dn
	goto dP
dQ:
	sN = dm
	goto dR
dE:
	m.StepsLeft = b - 1
	Hp = Fn1018(m, bv)
	a = m.M
	b = m.StepsLeft
	sO = Hp
	goto dF
dG:
	sQ = *(*int32)(unsafe.Add(a, uint32(V)+60))
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = sQ + 1
	Ht = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Hu = 95
	*(*uint8)(unsafe.Add(a, uint32(sQ+Ht))) = uint8(Hu)
	Hv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Hw = *(*int32)(unsafe.Add(a, uint32(V)+60))
	Hx = 0
	*(*uint8)(unsafe.Add(a, uint32(Hv+Hw))) = uint8(Hx)
	goto dH
dI:
	m.StepsLeft = b - 1
	Hy = Fn1018(m, ck)
	a = m.M
	b = m.StepsLeft
	sR = Hy
	goto dJ
dK:
	HC = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	HD = Fn8593(m, HC, ck)
	a = m.M
	b = m.StepsLeft
	ji = HD
	goto dL
px:
	s0 = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))) = uint16(s0)
	if cl <= s0 {
		fr = jj
		goto bj
	}
	HP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < HP {
		fr = jj
		goto bj
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(o)+2616))
	if HQ == 3420776 {
		do = 107
		goto bk
	}
	HR = *(*int32)(unsafe.Add(a, uint32(o)+2616))
	if HR == 3355240 {
		do = 72
		goto bk
	}
	HS = *(*int32)(unsafe.Add(a, uint32(o)+2616))
	if HS == 3289448 {
		do = 104
		goto bk
	}
	HT = *(*int32)(unsafe.Add(a, uint32(o)+2616))
	if HT != 3223912 {
		fr = jj
		goto bj
	}
	do = 75
bk:
	*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))) = uint16(do)
	fr = do
bj:
	if ji != 0 {
		goto py
	}
	s1 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+2548)) = s1
	m.StepsLeft = b - 1
	HU = Fn10035(m, ck, o+2548)
	a = m.M
	b = m.StepsLeft
	HV = *(*int32)(unsafe.Add(a, uint32(o)+2548))
	if s1 < HV {
		goto de
	}
	fs = HU + 4
	jn = 0
	ft = m.G0
	X = ft + -64
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = jn
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(X)+16)) = uint16(jn)
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ft + -47
	if bv != 0 {
		goto pz
	}
	s2 = jn
pA:
	s3 = ft + -56
	m.StepsLeft = b - 1
	HX = Fn8440(m, s3, bv, s2, t)
	a = m.M
	b = m.StepsLeft
	HY = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	HZ = Fn8438(m, s3, HY+2, 0, t)
	a = m.M
	b = m.StepsLeft
	if HZ != 0 {
		goto pB
	}
pC:
	if fs != 0 {
		goto pD
	}
	s5 = 0
pE:
	m.StepsLeft = b - 1
	H6 = Fn8440(m, ft+-56, fs, s5, t)
	a = m.M
	b = m.StepsLeft
	H7 = *(*int32)(unsafe.Add(a, _consts[51]))
	H8 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	m.StepsLeft = b - 1
	s6 = Fn8593(m, H7, H8)
	a = m.M
	b = m.StepsLeft
	if s6 == 0 {
		goto pF
	}
	jo = s6
pG:
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if Ib == 0 {
		goto df
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if s7 == 25542640 {
		goto df
	}
	m.StepsLeft = b - 1
	Fn1062(m, s7)
	a = m.M
	b = m.StepsLeft
df:
	m.G0 = X - -64
	if jo == 0 {
		goto de
	}
	Ic = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))))
	aP = jo
	s8 = Ic
pH:
	if s8&65535 == 0 {
		goto pI
	}
pJ:
	ta = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67]))) = ta
	if ta == -1 {
		goto x
	}
	tb = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68]))) = tb
	if tb == -1 {
		goto x
	}
	tc = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))) = tc
	if tc == -1 {
		goto x
	}
	td = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70]))) = td
	if td == -1 {
		goto x
	}
	te = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71]))) = te
	if te == -1 {
		goto x
	}
	tf = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72]))) = tf
	if tf == -1 {
		goto x
	}
	Id = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	tg = 4572
	th = Id
pK:
	*(*int32)(unsafe.Add(a, uint32(u+tg))) = th
x:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 25543456
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2484)))
	if Ig != 2 {
		goto bl
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if dp == 0 {
		goto bl
	}
	jp = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	ti = 0
	if base.B2i32(jp == ti)|base.B2i32(jp == 25542640) == ti {
		goto pL
	}
pM:
	jq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	tj = 0
	if base.B2i32(jq == tj)|base.B2i32(jq == 25542640) == tj {
		goto pN
	}
pO:
	if dp == 25542640 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
bl:
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	if Ih == 0 {
		goto dg
	}
	tk = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if tk == 25542640 {
		goto dg
	}
	m.StepsLeft = b - 1
	Fn1062(m, tk)
	a = m.M
	b = m.StepsLeft
dg:
	Ii = *(*int32)(unsafe.Add(a, uint32(t)))
	dq = Ii
	goto A
ar:
	fq = 0
	HI = *(*int32)(unsafe.Add(a, uint32(t)))
	if fq < HI {
		cl = fq
		goto E
	}
	HJ = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if HJ != 0 {
		goto pP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	cl = fq
E:
	m.G0 = W + 48
	goto px
dM:
	jl = U + 19
	goto ar
dN:
	HH = *(*int32)(unsafe.Add(a, uint32(U)+28))
	sW = *(*int32)(unsafe.Add(a, uint32(HH)+4))
	if sW != 0 {
		goto pQ
	}
	sX = 8637602
pR:
	jl = sX
	goto ar
pQ:
	sX = sW
	goto pR
pP:
	*(*int64)(unsafe.Add(a, uint32(W)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = sV
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 25543348
	HK = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+36)) = uint8(HK)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = jk
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = sU
	m.StepsLeft = b - 1
	HL = Fn1018(m, sU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = HL
	Ir = *(*int64)(unsafe.Add(a, uint32(W)+40))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = Ir
	m.StepsLeft = b - 1
	Fn8629(m, jl, W+8, W+16, t)
	a = m.M
	b = m.StepsLeft
	HM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < HM {
		cl = fq
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(W)+32))
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+36)))
	if HN != 0 {
		jm = 15
		goto dh
	}
	if bw < 0 {
		cl = bw
		goto E
	}
	if bw < jk {
		goto pS
	}
	if bw == jk {
		goto pT
	}
	sZ = 15
pU:
	jm = sZ
dh:
	*(*int32)(unsafe.Add(a, uint32(t))) = jm
	cl = bw
	goto E
pS:
	sY = 0
	*(*uint8)(unsafe.Add(a, uint32(bw+sV))) = uint8(sY)
	HO = *(*int32)(unsafe.Add(a, uint32(t)))
	if HO == -124 {
		jm = sY
		goto dh
	}
	cl = bw
	goto E
pT:
	sZ = -124
	goto pU
de:
	Ie = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))))
	if Ie == 0 {
		goto pV
	}
pW:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67]))) = 1
	tg = 4552
	th = -1
	goto pK
py:
	aP = ji
	s8 = fr
	goto pH
pz:
	m.StepsLeft = b - 1
	HW = Fn1018(m, bv)
	a = m.M
	b = m.StepsLeft
	s2 = HW
	goto pA
pB:
	s4 = *(*int32)(unsafe.Add(a, uint32(X)+60))
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = s4 + 1
	H0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	H1 = 95
	*(*uint8)(unsafe.Add(a, uint32(s4+H0))) = uint8(H1)
	H2 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	H3 = *(*int32)(unsafe.Add(a, uint32(X)+60))
	H4 = 0
	*(*uint8)(unsafe.Add(a, uint32(H2+H3))) = uint8(H4)
	goto pC
pD:
	m.StepsLeft = b - 1
	H5 = Fn1018(m, fs)
	a = m.M
	b = m.StepsLeft
	s5 = H5
	goto pE
pF:
	H9 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Ia = Fn8593(m, H9, fs)
	a = m.M
	b = m.StepsLeft
	jo = Ia
	goto pG
pI:
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(aP))))
	tn = 4
	if uint64(tn) <= uint64(tm) {
		goto pX
	}
	s9 = base.I32_wrap_i64(int64(base.Ui64(int64(30118144635306088)) >> (uint(tm<<(uint(tn)%64)) % 64)))
pY:
	*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))) = uint16(s9)
	goto pJ
pX:
	s9 = 72
	goto pY
pV:
	If = 72
	*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))) = uint16(If)
	goto pW
pL:
	m.StepsLeft = b - 1
	Fn1062(m, jp)
	a = m.M
	b = m.StepsLeft
	goto pM
pN:
	m.StepsLeft = b - 1
	Fn1062(m, jq)
	a = m.M
	b = m.StepsLeft
	goto pO
}
func Fn10295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var iY, d6, co, ue, aL, uf, T, iZ, aM, i0, i1, d7, d8, i2, ug, i3 int32
	var i4, uh, ui, i5, d9, cp, uj, bt, uk, b, p, F, bu, e, f, i6 int32
	var aN, h, l, i7, ul, ea, U, r, um, eb, aO, V, i8, bv, i9, ja int32
	var ec, ed, jb, un, jc, jd, uo, up, ee, je, uq, ef, jf, W, jg, bw int32
	var jh, ji, eg, eh, jj, ur, jk, jl, us, ut, jm, ei, jn, uu, ej, cq int32
	var uv, X, jo, bx, jp, jq, ek, el, jr, uw, js, jt, ux, uy, ju, em int32
	var uz, en, Y, jv, by, jw, jx, eo, ep, jy, uA, jz, jA, uB, uC, jB int32
	var eq, uD, er, jC, Z, jD, bz, jE, jF, es, et, jG, uE, jH, jI, uF int32
	var uG, jJ, eu, uH, jK, ev, aa, jL, A, jM, jN, ew, ex, jO, uI, jP int32
	var jQ, uJ, uK, jR, ey, uL, ez, G, uM, uN, cr, cs, bA, eA, uO, ab int32
	var jS, bB, jT, ct, uP, jU, jV, jW, bC, eB, d, eC, eD, uQ, jX, jY int32
	var uR, jZ, cu, j0, eE, j1, j2, eF, j3, j4, uS, eG, eH, uT, j5, uU int32
	var j6, bD, cv, uV, j7, j8, uW, j9, cw, ka, eI, kb, kc, kd, ke, eJ int32
	var kf, uX, eK, kg, kh, cx, ki, H, uY, uZ, u0, eL, kj, kk, eM, kl int32
	var ac, eN, eO, km, eP, eQ, aP, eR, eS, kn, ko, u1, eT, eU, kp, cy int32
	var kq, eV, kr, u2, u3, ad, ks, bE, kt, ku, eW, eX, kv, u4, kw, kx int32
	var u5, u6, eY, ky, u7, bF, u8, kz, kA, kB, u9, kC, eZ, bG, e0, kD int32
	var kE, va, kF, vb, kG, e1, ae, cz, e2, e3, cA, kH, kI, e4, e5, vc int32
	var kJ, kK, cB, kL, kM, kN, e6, kO, kP, vd, cC, aQ, kQ, ve, e7, kR int32
	var kS, vf, kT, e8, aR, kU, kV, e9, kW, kX, cD, kY, kZ, k0, fa, k1 int32
	var vg, k2, vh, vi, af, k3, bH, k4, k5, fb, fc, k6, vj, k7, k8, vk int32
	var vl, fd, k9, vm, bI, la, vn, lb, lc, ld, vo, le, fe, bJ, ff, lf int32
	var lg, vp, lh, vq, li, fg, ag, cE, fh, fi, cF, lj, lk, fj, fk, vr int32
	var ll, lm, cG, ln, lo, lp, fl, lq, lr, vs, cH, aS, ls, vt, fm, lt int32
	var lu, vu, lv, fn, aT, lw, lx, fo, ly, lz, cI, lA, lB, lC, fp, lD int32
	var vv, vw, lE, lF, lG, vx, lH, fq, bK, fr, lI, lJ, vy, lK, vz, lL int32
	var fs, ah, cJ, ft, fu, cK, lM, lN, fv, fw, vA, lO, lP, cL, lQ, lR int32
	var lS, fx, lT, lU, vB, cM, aU, lV, vC, fy, lW, lX, vD, lY, fz, aV int32
	var lZ, l7, fA, l8, l9, cN, ma, mb, mc, fB, md, vE, vF, cO, bL, fC int32
	var fD, vG, B, fE, me, bM, mf, cP, vH, mg, mh, mi, cQ, mj, cR, fF int32
	var fG, vI, mk, ml, vJ, mm, cS, mn, fH, mo, mp, fI, mq, mr, vK, fJ int32
	var fK, vL, ms, vM, mt, bN, cT, vN, mu, mv, vO, mw, cU, mx, fL, my int32
	var mz, mA, mB, fM, mC, vP, mD, vQ, mE, mF, mG, vR, mH, fN, bO, fO int32
	var mI, mJ, vS, mK, vT, mL, fP, ai, cV, fQ, fR, cW, mM, mN, fS, fT int32
	var vU, mO, mP, cX, mQ, mR, mS, fU, mT, mU, vV, cY, aW, mV, vW, fV int32
	var mW, mX, vX, mY, fW, aX, mZ, m0, fX, m1, m2, cZ, m3, m4, m5, fY int32
	var m6, vY, m7, m8, fZ, vZ, c0, f0, v0, m9, f1, na, bP, nb, c1, v1 int32
	var nc, nd, ne, c2, g, f2, f3, v2, f4, aY, nf, f5, v3, c3, f6, v4 int32
	var ng, f7, nh, bQ, ni, c4, v5, nj, nk, nl, c5, D, aj, v6, nm, f8 int32
	var v7, f9, c6, ga, gb, v8, nn, no, gc, np, gd, nq, nr, v9, c7, aZ int32
	var ns, wa, ge, nt, wb, nu, gf, a0, gg, nv, nw, c8, nx, ny, nz, gh int32
	var nA, wc, a1, wd, nB, nC, nD, we, nE, gi, bR, gj, nF, nG, wf, nH int32
	var wg, nI, gk, ak, c9, gl, gm, da, nJ, nK, gn, gp, wh, nL, nM, db int32
	var nN, nO, nP, gq, nQ, nR, wi, dc, a2, nS, wj, gr, nT, nU, wk, nV int32
	var gs, a3, nW, nX, gt, nY, nZ, dd, n0, n1, n2, gu, n3, wl, gv, wm int32
	var n4, n5, n6, wn, n7, gw, bS, gx, n8, n9, wo, oa, wp, ob, gy, al int32
	var de, gz, gA, df, oc, od, gB, gC, wq, oe, of, dg, og, oh, oi, gD int32
	var oj, ok, wr, dh, a4, ol, ws, gE, om, on, wt, oo, gF, a5, op, oq int32
	var gG, or, os, di, ot, ou, ov, gH, ow, wu, wv, t, ww, gI, am, wx int32
	var an, wy, ox, wz, oy, wA, oz, wB, oA, wC, oB, wD, u, v, wE, gJ int32
	var ao, wF, ap, wG, oC, wH, oD, wI, oE, wJ, oF, wK, oG, wL, w, gK int32
	var wM, wN, x, wO, gL, aq, wP, ar, wQ, oH, wR, oI, wS, oJ, wT, oK int32
	var wU, oL, wV, s, oM, oN, y, wW, gM, as, wX, at, wY, oO, wZ, oP int32
	var w0, oQ, w1, oR, w2, oS, w3, z, oT, w4, w5, oU, w6, q, w7, gN int32
	var I, oV, w8, J, w9, oW, xa, oX, xb, oY, xc, oZ, xd, o0, xe, o1 int32
	var xf, o, o2, o3, o4, xg, xh, xi, xj, xk, C, o5, xl, dj, xm, o6 int32
	var bT, xn, dk, gO, xo, a6, gP, o7, bU, o8, dl, xp, o9, pa, pb, dm int32
	var pc, dn, bV, pd, pe, xq, do, n, pf, pg, ph, bW, gQ, a7, pi, gR int32
	var K, xr, pj, pk, pl, xs, pm, gS, bX, gT, pn, po, xt, pp, xu, pq int32
	var gU, au, dp, gV, gW, dq, pr, ps, gX, gY, xv, pt, pu, dr, pv, pw int32
	var px, gZ, py, pz, xw, ds, a8, pA, xx, g0, pB, pC, xy, pD, g1, a9 int32
	var pE, pF, g2, pG, pH, dt, pI, pJ, pK, g3, pL, xz, pM, xA, xB, du int32
	var g4, g5, g6, xC, dv, g7, pN, bY, pO, dw, xD, pP, pQ, pR, dx, pS int32
	var dy, g8, av, pT, bZ, pU, pV, g9, ha, pW, xE, pX, pY, xF, xG, hb int32
	var pZ, xH, hc, hd, L, xI, xJ, b0, N, p0, he, p1, xK, xL, xM, xN int32
	var p2, hf, p3, p4, hg, p5, b1, p6, dz, xO, p7, p8, p9, dA, hh, xP int32
	var qa, qb, qc, xQ, qd, hi, b2, hj, qe, qf, xR, qg, xS, qh, hk, aw int32
	var dB, hl, hm, dC, qi, qj, hn, ho, xT, qk, ql, dD, qm, qn, qo, hp int32
	var qp, qq, xU, dE, ba, qr, xV, hq, qs, qt, xW, qu, hr, bb, qv, qw int32
	var hs, qx, qy, dF, qz, qA, qB, ht, qC, xX, qD, hu, qE, qF, qG, qH int32
	var xY, qI, bc, qJ, xZ, qK, b3, qL, qM, qN, dG, qO, qP, qQ, hv, qR int32
	var x0, dH, ax, qS, x1, x2, bd, x3, ay, qT, qU, qV, hw, hx, qW, x4 int32
	var qX, qY, x5, x6, hy, qZ, q0, x7, b4, x8, x9, ya, yb, q1, yc, az int32
	var yd, q2, hz, ye, hA, dI, hB, hC, yf, q3, q4, hD, q5, hE, q6, q7 int32
	var yg, dJ, be, q8, yh, hF, q9, yi, ra, hG, bf, hH, rb, rc, dK, rd int32
	var re, rf, hI, rg, yj, rh, hJ, b5, b6, yk, b7, ri, yl, aA, b8, rj int32
	var rk, rl, bg, dL, hK, rm, rn, ro, hL, ym, hM, rp, rq, dM, yn, rr int32
	var rs, hN, aB, yo, O, yp, yq, rt, b9, ru, rv, hO, hP, rw, yr, rx int32
	var ry, ys, yt, rz, hQ, yu, hR, hS, rA, bh, yv, aC, rB, rC, rD, hT int32
	var hU, rE, yw, rF, rG, yx, yy, rH, hV, rI, yz, ca, rJ, rK, yA, rL int32
	var rM, rN, yB, rO, hW, cb, hX, rP, rQ, yC, rR, yD, rS, hY, aD, dN int32
	var hZ, h0, dO, rT, rU, h1, h2, yE, rV, rW, dP, rX, rY, rZ, h3, r0 int32
	var r1, yF, dQ, bi, r2, yG, h4, r3, r4, yH, r5, h5, bj, r6, r7, h6 int32
	var r8, r9, dR, sa, sb, sc, h7, sd, yI, h8, yJ, yK, aE, se, cc, sf int32
	var sg, h9, ia, sh, yL, si, sj, yM, yN, sk, ib, yO, cd, sl, sm, k int32
	var ic, yP, dS, yQ, yR, id, P, yS, ie, Q, R, bk, sn, ce, ig, so int32
	var sp, ih, sq, sr, ss, ii, st, su, dT, yT, sv, sw, sx, yU, sy, sz int32
	var sA, yV, sB, ij, cf, ik, sC, sD, yW, sE, yX, sF, il, aF, dU, im int32
	var in, dV, sG, sH, io, ip, yY, sI, sJ, dW, sK, sL, sM, iq, sN, sO int32
	var yZ, dX, bl, sP, y0, ir, sQ, sR, y1, sS, is, bm, sT, sU, it, sV int32
	var sW, dY, sX, sY, sZ, iu, s0, y2, s1, y3, s2, s3, s4, y4, s5, iv int32
	var cg, iw, s6, s7, y5, s8, y6, s9, ix, aG, dZ, iy, iz, d0, ta, tb int32
	var iA, iB, y7, tc, td, d1, te, tf, tg, iC, th, ti, y8, d2, bn, tj int32
	var y9, iD, tk, tl, za, tm, iE, bo, tn, to, iF, tp, tq, d3, tr, ts int32
	var tt, iG, tu, zb, aH, tv, ch, tw, tx, iH, iI, ty, zc, tz, tA, zd int32
	var ze, iJ, tB, zf, ci, tC, aI, bp, iK, tD, tE, tF, tG, zg, tH, bq int32
	var tI, zh, tJ, cj, tK, tL, tM, d4, tN, tO, tP, iL, tQ, zi, d5, br int32
	var ck, zj, zk, bs, zl, aJ, tR, tS, tT, iM, iN, tU, zm, tV, tW, zn int32
	var zo, tX, iO, tY, zp, cl, zq, S, iP, zr, tZ, cm, t0, t1, iQ, iR int32
	var t2, zs, t3, t4, zt, zu, t5, iS, zv, iT, zw, aK, t6, cn, t7, t8 int32
	var iU, iV, t9, zx, ua, ub, zy, zz, uc, iW, zA, iX, zB, zC, zD, E int32
	var ud, zE, i, j int32
	_ = u1
	iY = l2
	d6 = l3
	co = 0
	ue = m.G0
	aL = ue - 16
	m.G0 = aL
	uf = *(*int32)(unsafe.Add(a, uint32(l6)))
	if co < uf {
		i = co
		j = aL
		goto a
	}
	if 1024 <= d6 {
		goto bo
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	iZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aM < iZ {
		goto bp
	}
	if aM <= 0 {
		goto ak
	}
	i0 = aM << 5
	if i0 == 0 {
		goto bq
	}
	m.StepsLeft = c - 1
	i1 = Fn1061(m, i0)
	a = m.M
	c = m.StepsLeft
	if i1 == 0 {
		goto ak
	}
	d7 = i1
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	i2 = iZ << 4
	if i2 != 0 {
		goto bs
	}
bt:
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	i3 = 0
	if base.B2i32(ug == i3)|base.B2i32(d8 == 25542640) == i3 {
		goto bu
	}
bv:
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(i4)
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aM << (uint(i4) % 32)
	*(*int32)(unsafe.Add(a, uint32(T))) = d7
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i5 = uh
	d9 = ui
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d9 + 1
	cp = 0
	uj = *(*int32)(unsafe.Add(a, uint32(i5)))
	bt = uj + d9<<4
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cp
	*(*uint16)(unsafe.Add(a, uint32(bt)+10)) = uint16(d6)
	*(*uint16)(unsafe.Add(a, uint32(bt)+8)) = uint16(iY)
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bt))) = cp
	uk = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cp < uk {
		i = cp
		j = aL
		goto a
	}
	b = l0
	p = l1 + iY
	F = d6
	bu = l4
	e = l5
	f = l6
	i6 = aM
	aN = l0 + 14
	h = aL
	l = l0 + 8
	i7 = base.B2i32(l4 == 3) | base.B2i32(l4 == 5)
bx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ul = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ea < 0 {
		goto by
	}
	U = ea >> 5
bz:
	if p < U {
		goto bA
	}
	if F <= 0 {
		goto bB
	}
	if base.B2i32(F != 1)|base.B2i32(bu != 2) == 0 {
		goto bC
	}
bD:
	az = 0
	if e != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	i = az
	j = h
a:
	m.G0 = j + 16
	m.StepsLeft = c
	return i
bo:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8
	i = co
	j = aL
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	i = co
	j = aL
	goto a
bp:
	i5 = T
	d9 = aM
	goto bw
bq:
	d7 = 25542640
	goto br
bs:
	base.MemoryCopy(m, d7, d8, i2)
	goto bt
bu:
	m.StepsLeft = c - 1
	Fn1062(m, d8)
	a = m.M
	c = m.StepsLeft
	goto bv
bG:
	i = ud
	j = h
	goto a
g:
	ud = 0
	zE = *(*int32)(unsafe.Add(a, uint32(f)))
	if zE <= ud {
		p = E
		goto bx
	}
	goto bG
al:
	zD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(zD)
	E = U
	goto g
p:
	zw = *(*int32)(unsafe.Add(a, uint32(f)))
	if zw <= 0 {
		goto bH
	}
bI:
	zB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(zB)
	E = bg
	goto g
am:
	iP = 0
	zr = *(*int32)(unsafe.Add(a, uint32(f)))
	if iP < zr {
		i = iP
		j = h
		goto a
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if tZ <= cm {
		goto bJ
	}
	t5 = S
	iS = cm
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iS + 1
	zv = *(*int32)(unsafe.Add(a, uint32(t5)))
	iT = zv + iS<<4
	*(*int64)(unsafe.Add(a, uint32(iT)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = hN
	*(*int32)(unsafe.Add(a, uint32(iT))) = 2
	E = aB
	goto g
an:
	zq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(zq)
	E = r
	goto g
k:
	zj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(zk+A<<4)+12)) = bs
	zl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < zl {
		goto ao
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if tR <= bs {
		goto bL
	}
	tX = aJ
	iO = bs
bM:
	tY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iO + tY
	zp = *(*int32)(unsafe.Add(a, uint32(tX)))
	cl = zp + iO<<4
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(cl)+10)) = uint16(ck)
	*(*uint16)(unsafe.Add(a, uint32(cl)+8)) = uint16(tY)
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(cl))) = 6
ao:
	E = br + 1
	goto g
q:
	yK = *(*int32)(unsafe.Add(a, uint32(f)))
	if yK <= 0 {
		goto bN
	}
ap:
	if a1 == 125 {
		goto bO
	}
	sm = 1
	k = D + sm
	ic = 0
	yP = m.G0
	dS = yP - 16
	m.G0 = dS
	yQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if ic < yQ {
		d5 = ic
		goto r
	}
	yR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	id = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if id < 0 {
		goto bP
	}
	P = id >> 5
bQ:
	if k < P {
		goto bR
	}
bS:
	if e != 0 {
		goto bT
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
aq:
	d5 = 0
r:
	m.G0 = dS + 16
	br = d5
	ck = sm
	goto k
ar:
	m.StepsLeft = c - 1
	yJ = Fn10302(m, b, h8, D+1, F, e, f)
	a = m.M
	c = m.StepsLeft
	br = yJ
	ck = h8
	goto k
s:
	if e != 0 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	i = 0
	j = h
	goto a
t:
	if bu == 2 {
		goto bX
	}
	rK = r
bY:
	i = rK
	j = h
	goto a
as:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(rA+i6<<4)+12)) = bh
	yv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < yv {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if rB <= bh {
		goto bZ
	}
	rH = aC
	hV = bh
b0:
	rI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hV + rI
	yz = *(*int32)(unsafe.Add(a, uint32(rH)))
	ca = yz + hV<<4
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = rJ
	*(*uint16)(unsafe.Add(a, uint32(ca)+10)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(ca)+8)) = uint16(rJ)
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ca))) = rI
at:
	i = p
	j = h
	goto a
au:
	hJ = rh
	b5 = r
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if hJ == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	hS = b5
aw:
	hJ = 0
	b5 = hS
	goto av
ax:
	rh = 1
	goto au
ay:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto t
az:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	i = 0
	j = h
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	i = 0
	j = h
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto an
aC:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	i = 0
	j = h
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto al
by:
	U = ul
	goto bz
bA:
	r = p + 1
	if uint32(U) <= uint32(p) {
		goto b2
	}
	um = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ea&2 != 0 {
		goto b3
	}
	eb = um
b4:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(eb+p<<1))))
	if aO == 39 {
		goto b5
	}
	jC = 0
	if base.B2i32(i7 == jC)|base.B2i32(aO != 35) == jC {
		goto b6
	}
	if aO == 123 {
		goto b7
	}
	qS = 0
	if base.B2i32(aO == 125)&base.B2i32(qS < F)|base.B2i32(bu == 2)&base.B2i32(aO == 124) == qS {
		goto b8
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(x2+i6<<4)+12)) = bd
	x3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < x3 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if qT <= bd {
		goto b9
	}
	hy = bd
	qZ = ay
ca:
	q0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hy + q0
	x7 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	b4 = x7 + hy<<4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b4)+10)) = uint16(F)
	x8 = base.B2i32(bu != 2) | base.B2i32(aO != 125)
	*(*uint16)(unsafe.Add(a, uint32(b4)+8)) = uint16(x8)
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b4))) = q0
	goto t
b2:
	E = r
	goto g
b3:
	eb = aN
	goto b4
b5:
	if U == r {
		goto cb
	}
	if uint32(U) <= uint32(r) {
		cq = 65535
		goto aE
	}
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(eb+r<<1))))
	if jf != 39 {
		cq = jf
		goto aE
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if jg <= bw {
		goto cc
	}
	jm = W
	ei = bw
cd:
	jn = 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ei + 1
	uu = *(*int32)(unsafe.Add(a, uint32(jm)))
	ej = uu + ei<<4
	*(*int64)(unsafe.Add(a, uint32(ej)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ej))) = jn
	E = p + jn
	goto g
cb:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i8 <= bv {
		goto ce
	}
	ee = bv
	je = V
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee + 1
	uq = *(*int32)(unsafe.Add(a, uint32(je)))
	ef = uq + ee<<4
	*(*int64)(unsafe.Add(a, uint32(ef)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(ef))) = 3
	goto al
ce:
	if bv <= 0 {
		goto aD
	}
	i9 = bv << 5
	if i9 == 0 {
		goto cg
	}
	m.StepsLeft = c - 1
	ja = Fn1061(m, i9)
	a = m.M
	c = m.StepsLeft
	if ja == 0 {
		goto aD
	}
	ec = ja
ch:
	ed = *(*int32)(unsafe.Add(a, uint32(V)))
	jb = i8 << 4
	if jb != 0 {
		goto ci
	}
cj:
	un = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	jc = 0
	if base.B2i32(un == jc)|base.B2i32(ed == 25542640) == jc {
		goto ck
	}
cl:
	jd = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+8)) = uint8(jd)
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bv << (uint(jd) % 32)
	*(*int32)(unsafe.Add(a, uint32(V))) = ec
	uo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	up = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ee = up
	je = uo
	goto cf
cg:
	ec = 25542640
	goto ch
ci:
	base.MemoryCopy(m, ec, ed, jb)
	goto cj
ck:
	m.StepsLeft = c - 1
	Fn1062(m, ed)
	a = m.M
	c = m.StepsLeft
	goto cl
aE:
	uv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uv == 1 {
		goto u
	}
	switch cq - 123 {
	case 0, 2:
		goto u
	default:
	}
	if base.B2i32(bu == 2)&base.B2i32(cq == 124) != 0 {
		goto u
	}
	if i7&base.B2i32(cq == 35) == 0 {
		goto cm
	}
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if jo <= bx {
		goto cn
	}
	ju = X
	em = bx
co:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = em + 1
	uz = *(*int32)(unsafe.Add(a, uint32(ju)))
	en = uz + em<<4
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(en))) = 2
	rh = 0
	goto au
cc:
	if bw <= 0 {
		goto aC
	}
	jh = bw << 5
	if jh == 0 {
		goto cp
	}
	m.StepsLeft = c - 1
	ji = Fn1061(m, jh)
	a = m.M
	c = m.StepsLeft
	if ji == 0 {
		goto aC
	}
	eg = ji
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(W)))
	jj = jg << 4
	if jj != 0 {
		goto cr
	}
cs:
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	jk = 0
	if base.B2i32(ur == jk)|base.B2i32(eh == 25542640) == jk {
		goto ct
	}
cu:
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(jl)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bw << (uint(jl) % 32)
	*(*int32)(unsafe.Add(a, uint32(W))) = eg
	us = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jm = ut
	ei = us
	goto cd
cp:
	eg = 25542640
	goto cq
cr:
	base.MemoryCopy(m, eg, eh, jj)
	goto cs
ct:
	m.StepsLeft = c - 1
	Fn1062(m, eh)
	a = m.M
	c = m.StepsLeft
	goto cu
cm:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if jv <= by {
		goto cv
	}
	jB = Y
	eq = by
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq + 1
	uD = *(*int32)(unsafe.Add(a, uint32(jB)))
	er = uD + eq<<4
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(er))) = 3
	goto an
cn:
	if bx <= 0 {
		goto ax
	}
	jp = bx << 5
	if jp == 0 {
		goto cx
	}
	m.StepsLeft = c - 1
	jq = Fn1061(m, jp)
	a = m.M
	c = m.StepsLeft
	if jq == 0 {
		goto ax
	}
	ek = jq
cy:
	el = *(*int32)(unsafe.Add(a, uint32(X)))
	jr = jo << 4
	if jr != 0 {
		goto cz
	}
cA:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	js = 0
	if base.B2i32(uw == js)|base.B2i32(el == 25542640) == js {
		goto cB
	}
cC:
	jt = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(jt)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bx << (uint(jt) % 32)
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	ux = *(*int32)(unsafe.Add(a, uint32(b)+80))
	uy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ju = uy
	em = ux
	goto co
cx:
	ek = 25542640
	goto cy
cz:
	base.MemoryCopy(m, ek, el, jr)
	goto cA
cB:
	m.StepsLeft = c - 1
	Fn1062(m, el)
	a = m.M
	c = m.StepsLeft
	goto cC
cv:
	if by <= 0 {
		goto aB
	}
	jw = by << 5
	if jw == 0 {
		goto cD
	}
	m.StepsLeft = c - 1
	jx = Fn1061(m, jw)
	a = m.M
	c = m.StepsLeft
	if jx == 0 {
		goto aB
	}
	eo = jx
cE:
	ep = *(*int32)(unsafe.Add(a, uint32(Y)))
	jy = jv << 4
	if jy != 0 {
		goto cF
	}
cG:
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	jz = 0
	if base.B2i32(uA == jz)|base.B2i32(ep == 25542640) == jz {
		goto cH
	}
cI:
	jA = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(jA)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = by << (uint(jA) % 32)
	*(*int32)(unsafe.Add(a, uint32(Y))) = eo
	uB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	uC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jB = uC
	eq = uB
	goto cw
cD:
	eo = 25542640
	goto cE
cF:
	base.MemoryCopy(m, eo, ep, jy)
	goto cG
cH:
	m.StepsLeft = c - 1
	Fn1062(m, ep)
	a = m.M
	c = m.StepsLeft
	goto cI
b6:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if jD <= bz {
		goto cJ
	}
	jJ = Z
	eu = bz
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eu + 1
	uH = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = 4
	ev = uH + eu<<(uint(jK)%32)
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ev))) = jK
	E = r
	goto g
cJ:
	if bz <= 0 {
		goto aA
	}
	jE = bz << 5
	if jE == 0 {
		goto cL
	}
	m.StepsLeft = c - 1
	jF = Fn1061(m, jE)
	a = m.M
	c = m.StepsLeft
	if jF == 0 {
		goto aA
	}
	es = jF
cM:
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	jG = jD << 4
	if jG != 0 {
		goto cN
	}
cO:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	jH = 0
	if base.B2i32(uE == jH)|base.B2i32(et == 25542640) == jH {
		goto cP
	}
cQ:
	jI = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(jI)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bz << (uint(jI) % 32)
	*(*int32)(unsafe.Add(a, uint32(Z))) = es
	uF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jJ = uG
	eu = uF
	goto cK
cL:
	es = 25542640
	goto cM
cN:
	base.MemoryCopy(m, es, et, jG)
	goto cO
cP:
	m.StepsLeft = c - 1
	Fn1062(m, et)
	a = m.M
	c = m.StepsLeft
	goto cQ
b7:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A < jL {
		goto cR
	}
	if A <= 0 {
		goto az
	}
	jM = A << 5
	if jM == 0 {
		goto cS
	}
	m.StepsLeft = c - 1
	jN = Fn1061(m, jM)
	a = m.M
	c = m.StepsLeft
	if jN == 0 {
		goto az
	}
	ew = jN
cT:
	ex = *(*int32)(unsafe.Add(a, uint32(aa)))
	jO = jL << 4
	if jO != 0 {
		goto cU
	}
cV:
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	jP = 0
	if base.B2i32(uI == jP)|base.B2i32(ex == 25542640) == jP {
		goto cW
	}
cX:
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(jQ)
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = A << (uint(jQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jR = uJ
	ey = uK
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey + 1
	uL = *(*int32)(unsafe.Add(a, uint32(jR)))
	ez = uL + ey<<4
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ez))) = 5
	G = 0
	uM = *(*int32)(unsafe.Add(a, uint32(f)))
	if G < uM {
		i = G
		j = h
		goto a
	}
	uN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cr&2 != 0 {
		goto cZ
	}
	cs = uN
c0:
	if cr&17 != 0 {
		goto c1
	}
	bA = cs
c2:
	eA = bA + r<<1
	uO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cr < 0 {
		goto c3
	}
	ab = cr >> 5
c4:
	jS = ab - r
	if jS <= 0 {
		bC = eA
		goto v
	}
	bB = eA
	jT = ab - p
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if uint32(ct) <= 255 {
		goto c6
	}
	jU = 65535
	if base.B2i32(uint32((ct-8234)&jU) < 65508)|base.B2i32(uint32((ct-8208)&jU) < 24) != 0 {
		bC = bB
		goto v
	}
c7:
	jV = 1
	jW = jT - jV
	if jV < jW {
		bB = bB + 2
		jT = jW
		goto c5
	}
	bC = eA + jS<<1
v:
	eB = bC - bA
	d = eB >> 1
	if d == ab {
		goto c8
	}
	eK = ab - d
	if eK <= 0 {
		eM = bC
		goto aF
	}
	kg = bA + eB
	kh = 1
	cx = kg
	ki = eK + kh
c9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if uint32(H) <= 255 {
		goto da
	}
	if uint32(H) < 8206 {
		goto aG
	}
	if uint32(H) <= 12336 {
		goto db
	}
	if 264 < uint32((H+706)&65535) {
		goto aG
	}
	eL = base.B2i32(uint32((H+443)&65535) < 65275)
aH:
	if eL != 0 {
		eM = cx
		goto aF
	}
aG:
	kj = 1
	kk = ki - kj
	if kj < kk {
		cx = cx + 2
		ki = kk
		goto c9
	}
	eM = kg + eK<<(uint(kh)%32)
aF:
	kl = eM - bA
	ac = kl >> 1
	if ac <= d {
		goto w
	}
	if uint32(ab) <= uint32(d) {
		goto l
	}
	eN = d + 1
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(cs+eB))))
	if eO == 48 {
		goto dc
	}
	if 8 < uint32((eO-49)&65535) {
		goto l
	}
	eP = 0
	eQ = eO - 48
dd:
	if eN < ac {
		goto de
	}
	cy = eQ
	kq = eP
df:
	if kq&255 != 0 {
		goto w
	}
	if cy < 0 {
		goto dg
	}
	eV = cy
dh:
	kr = ac - d
	if base.B2i32(65535 < kr)|base.B2i32(32767 < uint32(eV)) == 0 {
		goto di
	}
	if e != 0 {
		goto dj
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	i = G
	j = h
	goto a
cR:
	jR = aa
	ey = A
	goto cY
cS:
	ew = 25542640
	goto cT
cU:
	base.MemoryCopy(m, ew, ex, jO)
	goto cV
cW:
	m.StepsLeft = c - 1
	Fn1062(m, ex)
	a = m.M
	c = m.StepsLeft
	goto cX
cZ:
	cs = aN
	goto c0
c1:
	bA = 0
	goto c2
c3:
	ab = uO
	goto c4
c6:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[74]))))
	if uP&4 != 0 {
		goto c7
	}
	bC = bB
	goto v
c8:
	if e != 0 {
		goto dl
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	i = G
	j = h
	goto a
dl:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eC
	eD = e + 8
	uQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if jX&2 != 0 {
		goto dn
	}
	jY = uQ
do:
	uR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	jZ = base.I32_extend16_s(jX)
	if jZ < 0 {
		goto dp
	}
	cu = jZ >> 5
dq:
	j0 = 0
	if cu <= j0 {
		goto dr
	}
	eE = j0
ds:
	j1 = jY + eE<<1
	if eD == j1 {
		goto x
	}
	j2 = cu - eE
	if eC < j2 {
		goto dt
	}
	eF = j2
du:
	if eF <= 0 {
		goto x
	}
	j3 = eF << 1
	if j3 == 0 {
		goto x
	}
	base.MemoryCopy(m, eD, j1, j3)
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eD
	j4 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(j4)
	uS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eG = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eG < j4 {
		goto dv
	}
	eH = eG >> 5
dw:
	if 16 <= eH {
		goto dx
	}
	bD = eH
dy:
	cv = e + 40
	uV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if j7&2 != 0 {
		goto dz
	}
	j8 = uV
dA:
	uW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j9 = base.I32_extend16_s(j7)
	if j9 < 0 {
		goto dB
	}
	cw = j9 >> 5
dC:
	ka = 0
	if cw <= ka {
		goto dD
	}
	eI = ka
dE:
	kb = j8 + eI<<1
	if cv == kb {
		goto y
	}
	kc = cw - eI
	if bD < kc {
		goto dF
	}
	kd = kc
dG:
	ke = 0
	if ke <= bD {
		goto dH
	}
	eJ = ke
dI:
	if eJ <= 0 {
		goto y
	}
	kf = eJ << 1
	if kf == 0 {
		goto y
	}
	base.MemoryCopy(m, cv, kb, kf)
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	uX = 0
	*(*uint16)(unsafe.Add(a, uint32(cv+bD<<1))) = uint16(uX)
	goto dm
dn:
	jY = l + 6
	goto do
dp:
	cu = uR
	goto dq
dr:
	eE = cu
	goto ds
dt:
	eF = eC
	goto du
dv:
	eH = uS
	goto dw
dx:
	uT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eG&2 != 0 {
		goto dJ
	}
	j5 = uT
dK:
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(j5)+28)))
	if uU&64512 == 55296 {
		goto dL
	}
	j6 = 15
dM:
	bD = j6
	goto dy
dJ:
	j5 = aN
	goto dK
dL:
	j6 = 14
	goto dM
dz:
	j8 = l + 6
	goto dA
dB:
	cw = uW
	goto dC
dD:
	eI = cw
	goto dE
dF:
	kd = bD
	goto dG
dH:
	eJ = kd
	goto dI
da:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[74]))))
	eL = uY & 1
	goto aH
db:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+-8192)>>5))+uint32(_consts[75]))))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ<<2)+uint32(_consts[76])))
	eL = int32(uint32(u0)>>(uint(H)%32)) & 1
	goto aH
m:
	vF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cO&2 != 0 {
		goto dN
	}
	bL = vF
dO:
	if cO&17 != 0 {
		goto dP
	}
	fC = bL
dQ:
	fD = fC + kl
	vG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cO < 0 {
		goto dR
	}
	B = cO >> 5
dS:
	fE = B - ac
	if fE <= 0 {
		cQ = fD
		goto z
	}
	me = 1
	bM = fD
	mf = fE + me
dT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if uint32(cP) <= 255 {
		goto dU
	}
	mg = 65535
	if base.B2i32(uint32((cP-8234)&mg) < 65508)|base.B2i32(uint32((cP-8208)&mg) < 24) != 0 {
		cQ = bM
		goto z
	}
dV:
	mh = 1
	mi = mf - mh
	if mh < mi {
		bM = bM + 2
		mf = mi
		goto dT
	}
	cQ = fD + fE<<(uint(me)%32)
z:
	mj = cQ - fC
	cR = mj >> 1
	if B == cR {
		goto dW
	}
	if uint32(B) <= uint32(cR) {
		goto aI
	}
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(mj+bL))))
	if mD == 44 {
		goto dX
	}
	if mD != 125 {
		goto aI
	}
	br = cR
	ck = 0
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto m
w:
	if e != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	i = G
	j = h
	goto a
l:
	k2 = ac - d
	if k2 <= 65535 {
		goto d0
	}
	if e != 0 {
		goto d1
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	i = G
	j = h
	goto a
dg:
	if cy != -1 {
		goto w
	}
	goto l
dc:
	km = 0
	if eN != ac {
		eP = 1
		eQ = km
		goto dd
	}
	eV = km
	goto dh
de:
	aP = eQ
	eR = eN
	eS = cs + d<<1 + 2
	kn = eP
d3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ab) <= uint32(eR) {
		goto l
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	if 9 < uint32((ko-48)&65535) {
		goto l
	}
	u1 = base.B2i32(214748363 < aP)
	if 214748363 < aP {
		goto d4
	}
	eT = aP*10 + ko - 48
d5:
	if 214748363 < aP {
		goto d6
	}
	eU = kn
d7:
	kp = eR + 1
	if ac != kp {
		aP = eT
		eR = kp
		eS = eS + 2
		kn = eU
		goto d3
	}
	cy = eT
	kq = eU
	goto df
d4:
	eT = aP
	goto d5
d6:
	eU = 1
	goto d7
di:
	u2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(u2)
	u3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < u3 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ks = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ks <= bE {
		goto d8
	}
	eY = bE
	ky = ad
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY + 1
	u7 = *(*int32)(unsafe.Add(a, uint32(ky)))
	bF = u7 + eY<<4
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bF)+10)) = uint16(eV)
	*(*uint16)(unsafe.Add(a, uint32(bF)+8)) = uint16(kr)
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bF))) = 7
	goto m
d8:
	if bE <= 0 {
		goto n
	}
	kt = bE << 5
	if kt == 0 {
		goto ea
	}
	m.StepsLeft = c - 1
	ku = Fn1061(m, kt)
	a = m.M
	c = m.StepsLeft
	if ku == 0 {
		goto n
	}
	eW = ku
eb:
	eX = *(*int32)(unsafe.Add(a, uint32(ad)))
	kv = ks << 4
	if kv != 0 {
		goto ec
	}
ed:
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	kw = 0
	if base.B2i32(u4 == kw)|base.B2i32(eX == 25542640) == kw {
		goto ee
	}
ef:
	kx = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+8)) = uint8(kx)
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bE << (uint(kx) % 32)
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eY = u6
	ky = u5
	goto d9
ea:
	eW = 25542640
	goto eb
ec:
	base.MemoryCopy(m, eW, eX, kv)
	goto ed
ee:
	m.StepsLeft = c - 1
	Fn1062(m, eX)
	a = m.M
	c = m.StepsLeft
	goto ef
dj:
	u8 = m.G0
	kz = u8 - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	kA = 15
	if d <= kA {
		goto eg
	}
	kC = d - 15
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	e0 = bG >> 5
	if bG < 0 {
		goto eh
	}
	kD = e0
ei:
	if uint32(kD) <= uint32(kC) {
		e1 = e0
		ae = kA
		cz = bG
		e2 = eZ
		goto aJ
	}
	kE = 14
	va = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bG&2 != 0 {
		goto ej
	}
	kF = va
ek:
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(kC<<1+kF))))
	if vb&64512 == 56320 {
		goto el
	}
	kG = 15
em:
	e1 = e0
	ae = kG
	cz = bG
	e2 = eZ
aJ:
	e3 = d - ae
	if cz < 0 {
		goto en
	}
	cA = e1
eo:
	if e3 < cA {
		goto ep
	}
	kH = cA
eq:
	kI = 0
	if kI <= e3 {
		goto er
	}
	e4 = kI
es:
	e5 = b + 14
	vc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cz&2 != 0 {
		goto et
	}
	kJ = vc
eu:
	kK = e4<<1 + kJ
	cB = e + 8
	if kK == cB {
		goto A
	}
	kL = cA - e4
	if ae < kL {
		goto ev
	}
	kM = kL
ew:
	kN = 0
	if kN <= ae {
		goto ex
	}
	e6 = kN
ey:
	if e6 <= 0 {
		goto A
	}
	kO = e6 << 1
	if kO == 0 {
		goto A
	}
	base.MemoryCopy(m, cB, kK, kO)
A:
	*(*int32)(unsafe.Add(a, uint32(kz)+12)) = cB
	kP = 0
	*(*uint16)(unsafe.Add(a, uint32(cB+ae<<1))) = uint16(kP)
	vd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cC < kP {
		goto ez
	}
	aQ = cC >> 5
eA:
	kQ = aQ - d
	if kQ <= 15 {
		goto eB
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kR = d + 14
	if uint32(aQ) <= uint32(kR) {
		goto eC
	}
	if cC&2 != 0 {
		goto eD
	}
	kS = e7
eE:
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(kR<<1+kS))))
	if vf&64512 == 55296 {
		goto eF
	}
	kT = 15
eG:
	e8 = e7
	aR = kT
aK:
	if d < aQ {
		goto eH
	}
	kU = aQ
eI:
	kV = 0
	if kV <= d {
		goto eJ
	}
	e9 = kV
eK:
	if cC&2 != 0 {
		goto eL
	}
	kW = e8
eM:
	kX = e9<<1 + kW
	cD = e + 40
	if kX == cD {
		goto B
	}
	kY = aQ - e9
	if aR < kY {
		goto eN
	}
	kZ = kY
eO:
	k0 = 0
	if k0 <= aR {
		goto eP
	}
	fa = k0
eQ:
	if fa <= 0 {
		goto B
	}
	k1 = fa << 1
	if k1 == 0 {
		goto B
	}
	base.MemoryCopy(m, cD, kX, k1)
B:
	*(*int32)(unsafe.Add(a, uint32(kz)+8)) = cD
	vg = 0
	*(*uint16)(unsafe.Add(a, uint32(cD+aR<<1))) = uint16(vg)
	goto dk
eg:
	kB = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e1 = kB >> 5
	ae = d
	cz = kB
	e2 = u9
	goto aJ
eh:
	kD = eZ
	goto ei
ej:
	kF = b + kE
	goto ek
el:
	kG = kE
	goto em
en:
	cA = e2
	goto eo
ep:
	kH = e3
	goto eq
er:
	e4 = kH
	goto es
et:
	kJ = e5
	goto eu
ev:
	kM = ae
	goto ew
ex:
	e6 = kM
	goto ey
ez:
	aQ = vd
	goto eA
eB:
	ve = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e8 = ve
	aR = kQ
	goto aK
eC:
	e8 = e7
	aR = 15
	goto aK
eD:
	kS = e5
	goto eE
eF:
	kT = 14
	goto eG
eH:
	kU = d
	goto eI
eJ:
	e9 = kU
	goto eK
eL:
	kW = e5
	goto eM
eN:
	kZ = aR
	goto eO
eP:
	fa = kZ
	goto eQ
d0:
	vh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(vh)
	vi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < vi {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k3 <= bH {
		goto eR
	}
	fd = bH
	k9 = af
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fd + 1
	vm = *(*int32)(unsafe.Add(a, uint32(k9)))
	bI = vm + fd<<4
	la = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = la
	*(*uint16)(unsafe.Add(a, uint32(bI)+10)) = uint16(la)
	*(*uint16)(unsafe.Add(a, uint32(bI)+8)) = uint16(k2)
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bI))) = 8
	goto m
eR:
	if bH <= 0 {
		goto n
	}
	k4 = bH << 5
	if k4 == 0 {
		goto eT
	}
	m.StepsLeft = c - 1
	k5 = Fn1061(m, k4)
	a = m.M
	c = m.StepsLeft
	if k5 == 0 {
		goto n
	}
	fb = k5
eU:
	fc = *(*int32)(unsafe.Add(a, uint32(af)))
	k6 = k3 << 4
	if k6 != 0 {
		goto eV
	}
eW:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	k7 = 0
	if base.B2i32(vj == k7)|base.B2i32(fc == 25542640) == k7 {
		goto eX
	}
eY:
	k8 = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+8)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bH << (uint(k8) % 32)
	*(*int32)(unsafe.Add(a, uint32(af))) = fb
	vk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fd = vl
	k9 = vk
	goto eS
eT:
	fb = 25542640
	goto eU
eV:
	base.MemoryCopy(m, fb, fc, k6)
	goto eW
eX:
	m.StepsLeft = c - 1
	Fn1062(m, fc)
	a = m.M
	c = m.StepsLeft
	goto eY
d1:
	vn = m.G0
	lb = vn - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	lc = 15
	if d <= lc {
		goto eZ
	}
	le = d - 15
	fe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	ff = bJ >> 5
	if bJ < 0 {
		goto e0
	}
	lf = ff
e1:
	if uint32(lf) <= uint32(le) {
		fg = ff
		ag = lc
		cE = bJ
		fh = fe
		goto aL
	}
	lg = 14
	vp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bJ&2 != 0 {
		goto e2
	}
	lh = vp
e3:
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(le<<1+lh))))
	if vq&64512 == 56320 {
		goto e4
	}
	li = 15
e5:
	fg = ff
	ag = li
	cE = bJ
	fh = fe
aL:
	fi = d - ag
	if cE < 0 {
		goto e6
	}
	cF = fg
e7:
	if fi < cF {
		goto e8
	}
	lj = cF
e9:
	lk = 0
	if lk <= fi {
		goto fa
	}
	fj = lk
fb:
	fk = b + 14
	vr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cE&2 != 0 {
		goto fc
	}
	ll = vr
fd:
	lm = fj<<1 + ll
	cG = e + 8
	if lm == cG {
		goto C
	}
	ln = cF - fj
	if ag < ln {
		goto fe
	}
	lo = ln
ff:
	lp = 0
	if lp <= ag {
		goto fg
	}
	fl = lp
fh:
	if fl <= 0 {
		goto C
	}
	lq = fl << 1
	if lq == 0 {
		goto C
	}
	base.MemoryCopy(m, cG, lm, lq)
C:
	*(*int32)(unsafe.Add(a, uint32(lb)+12)) = cG
	lr = 0
	*(*uint16)(unsafe.Add(a, uint32(cG+ag<<1))) = uint16(lr)
	vs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cH < lr {
		goto fi
	}
	aS = cH >> 5
fj:
	ls = aS - d
	if ls <= 15 {
		goto fk
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lt = d + 14
	if uint32(aS) <= uint32(lt) {
		goto fl
	}
	if cH&2 != 0 {
		goto fm
	}
	lu = fm
fn:
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(lt<<1+lu))))
	if vu&64512 == 55296 {
		goto fo
	}
	lv = 15
fp:
	fn = fm
	aT = lv
aM:
	if d < aS {
		goto fq
	}
	lw = aS
fr:
	lx = 0
	if lx <= d {
		goto fs
	}
	fo = lx
ft:
	if cH&2 != 0 {
		goto fu
	}
	ly = fn
fv:
	lz = fo<<1 + ly
	cI = e + 40
	if lz == cI {
		goto D
	}
	lA = aS - fo
	if aT < lA {
		goto fw
	}
	lB = lA
fx:
	lC = 0
	if lC <= aT {
		goto fy
	}
	fp = lC
fz:
	if fp <= 0 {
		goto D
	}
	lD = fp << 1
	if lD == 0 {
		goto D
	}
	base.MemoryCopy(m, cI, lz, lD)
D:
	*(*int32)(unsafe.Add(a, uint32(lb)+8)) = cI
	vv = 0
	*(*uint16)(unsafe.Add(a, uint32(cI+aT<<1))) = uint16(vv)
	goto d2
eZ:
	ld = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	vo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fg = ld >> 5
	ag = d
	cE = ld
	fh = vo
	goto aL
e0:
	lf = fe
	goto e1
e2:
	lh = b + lg
	goto e3
e4:
	li = lg
	goto e5
e6:
	cF = fh
	goto e7
e8:
	lj = fi
	goto e9
fa:
	fj = lj
	goto fb
fc:
	ll = fk
	goto fd
fe:
	lo = ag
	goto ff
fg:
	fl = lo
	goto fh
fi:
	aS = vs
	goto fj
fk:
	vt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fn = vt
	aT = ls
	goto aM
fl:
	fn = fm
	aT = 15
	goto aM
fm:
	lu = fk
	goto fn
fo:
	lv = 14
	goto fp
fq:
	lw = d
	goto fr
fs:
	fo = lw
	goto ft
fu:
	ly = fk
	goto fv
fw:
	lB = aT
	goto fx
fy:
	fp = lB
	goto fz
dY:
	vw = m.G0
	lE = vw - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	lF = 15
	if d <= lF {
		goto fA
	}
	lH = d - 15
	fq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	fr = bK >> 5
	if bK < 0 {
		goto fB
	}
	lI = fr
fC:
	if uint32(lI) <= uint32(lH) {
		fs = fr
		ah = lF
		cJ = bK
		ft = fq
		goto aN
	}
	lJ = 14
	vy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bK&2 != 0 {
		goto fD
	}
	lK = vy
fE:
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(lH<<1+lK))))
	if vz&64512 == 56320 {
		goto fF
	}
	lL = 15
fG:
	fs = fr
	ah = lL
	cJ = bK
	ft = fq
aN:
	fu = d - ah
	if cJ < 0 {
		goto fH
	}
	cK = fs
fI:
	if fu < cK {
		goto fJ
	}
	lM = cK
fK:
	lN = 0
	if lN <= fu {
		goto fL
	}
	fv = lN
fM:
	fw = b + 14
	vA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cJ&2 != 0 {
		goto fN
	}
	lO = vA
fO:
	lP = fv<<1 + lO
	cL = e + 8
	if lP == cL {
		goto E
	}
	lQ = cK - fv
	if ah < lQ {
		goto fP
	}
	lR = lQ
fQ:
	lS = 0
	if lS <= ah {
		goto fR
	}
	fx = lS
fS:
	if fx <= 0 {
		goto E
	}
	lT = fx << 1
	if lT == 0 {
		goto E
	}
	base.MemoryCopy(m, cL, lP, lT)
E:
	*(*int32)(unsafe.Add(a, uint32(lE)+12)) = cL
	lU = 0
	*(*uint16)(unsafe.Add(a, uint32(cL+ah<<1))) = uint16(lU)
	vB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cM < lU {
		goto fT
	}
	aU = cM >> 5
fU:
	lV = aU - d
	if lV <= 15 {
		goto fV
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lW = d + 14
	if uint32(aU) <= uint32(lW) {
		goto fW
	}
	if cM&2 != 0 {
		goto fX
	}
	lX = fy
fY:
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(lW<<1+lX))))
	if vD&64512 == 55296 {
		goto fZ
	}
	lY = 15
f0:
	fz = fy
	aV = lY
aO:
	if d < aU {
		goto f1
	}
	lZ = aU
f2:
	l7 = 0
	if l7 <= d {
		goto f3
	}
	fA = l7
f4:
	if cM&2 != 0 {
		goto f5
	}
	l8 = fz
f6:
	l9 = fA<<1 + l8
	cN = e + 40
	if l9 == cN {
		goto F
	}
	ma = aU - fA
	if aV < ma {
		goto f7
	}
	mb = ma
f8:
	mc = 0
	if mc <= aV {
		goto f9
	}
	fB = mc
ga:
	if fB <= 0 {
		goto F
	}
	md = fB << 1
	if md == 0 {
		goto F
	}
	base.MemoryCopy(m, cN, l9, md)
F:
	*(*int32)(unsafe.Add(a, uint32(lE)+8)) = cN
	vE = 0
	*(*uint16)(unsafe.Add(a, uint32(cN+aV<<1))) = uint16(vE)
	goto dZ
fA:
	lG = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	vx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fs = lG >> 5
	ah = d
	cJ = lG
	ft = vx
	goto aN
fB:
	lI = fq
	goto fC
fD:
	lK = b + lJ
	goto fE
fF:
	lL = lJ
	goto fG
fH:
	cK = ft
	goto fI
fJ:
	lM = fu
	goto fK
fL:
	fv = lM
	goto fM
fN:
	lO = fw
	goto fO
fP:
	lR = ah
	goto fQ
fR:
	fx = lR
	goto fS
fT:
	aU = vB
	goto fU
fV:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fz = vC
	aV = lV
	goto aO
fW:
	fz = fy
	aV = 15
	goto aO
fX:
	lX = fw
	goto fY
fZ:
	lY = 14
	goto f0
f1:
	lZ = d
	goto f2
f3:
	fA = lZ
	goto f4
f5:
	l8 = fw
	goto f6
f7:
	mb = aV
	goto f8
f9:
	fB = mb
	goto ga
dN:
	bL = aN
	goto dO
dP:
	fC = 0
	goto dQ
dR:
	B = vG
	goto dS
dU:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[74]))))
	if vH&4 != 0 {
		goto dV
	}
	cQ = bM
	goto z
dW:
	if e != 0 {
		goto gb
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	i = G
	j = h
	goto a
gb:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fF
	fG = e + 8
	vI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if mk&2 != 0 {
		goto gd
	}
	ml = vI
ge:
	vJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	mm = base.I32_extend16_s(mk)
	if mm < 0 {
		goto gf
	}
	cS = mm >> 5
gg:
	mn = 0
	if cS <= mn {
		goto gh
	}
	fH = mn
gi:
	mo = ml + fH<<1
	if fG == mo {
		goto G
	}
	mp = cS - fH
	if fF < mp {
		goto gj
	}
	fI = mp
gk:
	if fI <= 0 {
		goto G
	}
	mq = fI << 1
	if mq == 0 {
		goto G
	}
	base.MemoryCopy(m, fG, mo, mq)
G:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fG
	mr = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(mr)
	vK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fJ < mr {
		goto gl
	}
	fK = fJ >> 5
gm:
	if 16 <= fK {
		goto gn
	}
	bN = fK
gp:
	cT = e + 40
	vN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if mu&2 != 0 {
		goto gq
	}
	mv = vN
gr:
	vO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	mw = base.I32_extend16_s(mu)
	if mw < 0 {
		goto gs
	}
	cU = mw >> 5
gt:
	mx = 0
	if cU <= mx {
		goto gu
	}
	fL = mx
gv:
	my = mv + fL<<1
	if cT == my {
		goto H
	}
	mz = cU - fL
	if bN < mz {
		goto gw
	}
	mA = mz
gx:
	mB = 0
	if mB <= bN {
		goto gy
	}
	fM = mB
gz:
	if fM <= 0 {
		goto H
	}
	mC = fM << 1
	if mC == 0 {
		goto H
	}
	base.MemoryCopy(m, cT, my, mC)
H:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cT
	vP = 0
	*(*uint16)(unsafe.Add(a, uint32(cT+bN<<1))) = uint16(vP)
	goto gc
gd:
	ml = l + 6
	goto ge
gf:
	cS = vJ
	goto gg
gh:
	fH = cS
	goto gi
gj:
	fI = fF
	goto gk
gl:
	fK = vK
	goto gm
gn:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fJ&2 != 0 {
		goto gA
	}
	ms = vL
gB:
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(ms)+28)))
	if vM&64512 == 55296 {
		goto gC
	}
	mt = 15
gD:
	bN = mt
	goto gp
gA:
	ms = aN
	goto gB
gC:
	mt = 14
	goto gD
gq:
	mv = l + 6
	goto gr
gs:
	cU = vO
	goto gt
gu:
	fL = cU
	goto gv
gw:
	mA = bN
	goto gx
gy:
	fM = mA
	goto gz
dX:
	m7 = cR + 1
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	fZ = base.I32_extend16_s(m8)
	if m8&17 != 0 {
		c0 = 0
		goto aP
	}
	if fZ&2 != 0 {
		c0 = b + 14
		goto aP
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c0 = vZ
aP:
	f0 = c0 + m7<<1
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fZ < 0 {
		goto gE
	}
	m9 = fZ >> 5
gF:
	f1 = m9 - m7
	if f1 <= 0 {
		c2 = f0
		goto I
	}
	na = 1
	bP = f0
	nb = f1 + na
gG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if uint32(c1) <= 255 {
		goto gH
	}
	nc = 65535
	if base.B2i32(uint32((c1-8234)&nc) < 65508)|base.B2i32(uint32((c1-8208)&nc) < 24) != 0 {
		c2 = bP
		goto I
	}
gI:
	nd = 1
	ne = nb - nd
	if nd < ne {
		bP = bP + 2
		nb = ne
		goto gG
	}
	c2 = f0 + f1<<(uint(na)%32)
I:
	g = (c2 - c0) >> 1
	if base.B2i32(B <= g)|base.B2i32(uint32(B) <= uint32(g)) != 0 {
		aY = g
		goto aQ
	}
	f2 = bL + g<<1
	f3 = g
gJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v2 = int32(*(*uint16)(unsafe.Add(a, uint32(f2))))
	if uint32((v2&65503-91)&65535) < 65510 {
		aY = f3
		goto aQ
	}
	f4 = f3 + 1
	if base.B2i32(f4 < B)&base.B2i32(uint32(f4) < uint32(B)) != 0 {
		f2 = f2 + 2
		f3 = f4
		goto gJ
	}
	aY = B
aQ:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	f5 = base.I32_extend16_s(nf)
	if nf&17 != 0 {
		c3 = 0
		goto aR
	}
	if f5&2 != 0 {
		c3 = b + 14
		goto aR
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = v3
aR:
	f6 = c3 + aY<<1
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f5 < 0 {
		goto gK
	}
	ng = f5 >> 5
gL:
	f7 = ng - aY
	if f7 <= 0 {
		c5 = f6
		goto J
	}
	nh = 1
	bQ = f6
	ni = f7 + nh
gM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if uint32(c4) <= 255 {
		goto gN
	}
	nj = 65535
	if base.B2i32(uint32((c4-8234)&nj) < 65508)|base.B2i32(uint32((c4-8208)&nj) < 24) != 0 {
		c5 = bQ
		goto J
	}
gO:
	nk = 1
	nl = ni - nk
	if nk < nl {
		bQ = bQ + 2
		ni = nl
		goto gM
	}
	c5 = f6 + f7<<(uint(nh)%32)
J:
	D = (c5 - c3) >> 1
	if B == D {
		goto gP
	}
	if base.B2i32(aY == g)|base.B2i32(uint32(B) <= uint32(D)) == 0 {
		goto gQ
	}
gR:
	if e != 0 {
		goto gS
	}
gT:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	i = 0
	j = h
	goto a
aI:
	if e != 0 {
		goto gU
	}
gV:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	i = G
	j = h
	goto a
gU:
	vQ = m.G0
	mE = vQ - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	mF = 15
	if d <= mF {
		goto gW
	}
	mH = d - 15
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	fO = bO >> 5
	if bO < 0 {
		goto gX
	}
	mI = fO
gY:
	if uint32(mI) <= uint32(mH) {
		fP = fO
		ai = mF
		cV = bO
		fQ = fN
		goto aS
	}
	mJ = 14
	vS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO&2 != 0 {
		goto gZ
	}
	mK = vS
g0:
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(mH<<1+mK))))
	if vT&64512 == 56320 {
		goto g1
	}
	mL = 15
g2:
	fP = fO
	ai = mL
	cV = bO
	fQ = fN
aS:
	fR = d - ai
	if cV < 0 {
		goto g3
	}
	cW = fP
g4:
	if fR < cW {
		goto g5
	}
	mM = cW
g6:
	mN = 0
	if mN <= fR {
		goto g7
	}
	fS = mN
g8:
	fT = b + 14
	vU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cV&2 != 0 {
		goto g9
	}
	mO = vU
ha:
	mP = fS<<1 + mO
	cX = e + 8
	if mP == cX {
		goto K
	}
	mQ = cW - fS
	if ai < mQ {
		goto hb
	}
	mR = mQ
hc:
	mS = 0
	if mS <= ai {
		goto hd
	}
	fU = mS
he:
	if fU <= 0 {
		goto K
	}
	mT = fU << 1
	if mT == 0 {
		goto K
	}
	base.MemoryCopy(m, cX, mP, mT)
K:
	*(*int32)(unsafe.Add(a, uint32(mE)+12)) = cX
	mU = 0
	*(*uint16)(unsafe.Add(a, uint32(cX+ai<<1))) = uint16(mU)
	vV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cY = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cY < mU {
		goto hf
	}
	aW = cY >> 5
hg:
	mV = aW - d
	if mV <= 15 {
		goto hh
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mW = d + 14
	if uint32(aW) <= uint32(mW) {
		goto hi
	}
	if cY&2 != 0 {
		goto hj
	}
	mX = fV
hk:
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(mW<<1+mX))))
	if vX&64512 == 55296 {
		goto hl
	}
	mY = 15
hm:
	fW = fV
	aX = mY
aT:
	if d < aW {
		goto hn
	}
	mZ = aW
ho:
	m0 = 0
	if m0 <= d {
		goto hp
	}
	fX = m0
hq:
	if cY&2 != 0 {
		goto hr
	}
	m1 = fW
hs:
	m2 = fX<<1 + m1
	cZ = e + 40
	if m2 == cZ {
		goto L
	}
	m3 = aW - fX
	if aX < m3 {
		goto ht
	}
	m4 = m3
hu:
	m5 = 0
	if m5 <= aX {
		goto hv
	}
	fY = m5
hw:
	if fY <= 0 {
		goto L
	}
	m6 = fY << 1
	if m6 == 0 {
		goto L
	}
	base.MemoryCopy(m, cZ, m2, m6)
L:
	*(*int32)(unsafe.Add(a, uint32(mE)+8)) = cZ
	vY = 0
	*(*uint16)(unsafe.Add(a, uint32(cZ+aX<<1))) = uint16(vY)
	goto gV
gW:
	mG = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fP = mG >> 5
	ai = d
	cV = mG
	fQ = vR
	goto aS
gX:
	mI = fN
	goto gY
gZ:
	mK = b + mJ
	goto g0
g1:
	mL = mJ
	goto g2
g3:
	cW = fQ
	goto g4
g5:
	mM = fR
	goto g6
g7:
	fS = mM
	goto g8
g9:
	mO = fT
	goto ha
hb:
	mR = ai
	goto hc
hd:
	fU = mR
	goto he
hf:
	aW = vV
	goto hg
hh:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fW = vW
	aX = mV
	goto aT
hi:
	fW = fV
	aX = 15
	goto aT
hj:
	mX = fT
	goto hk
hl:
	mY = 14
	goto hm
hn:
	mZ = d
	goto ho
hp:
	fX = mZ
	goto hq
hr:
	m1 = fT
	goto hs
ht:
	m4 = aX
	goto hu
hv:
	fY = m4
	goto hw
gE:
	m9 = v0
	goto gF
gH:
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[74]))))
	if v1&4 != 0 {
		goto gI
	}
	c2 = bP
	goto I
gK:
	ng = v4
	goto gL
gN:
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[74]))))
	if v5&4 != 0 {
		goto gO
	}
	c5 = bQ
	goto J
gP:
	aj = 0
	if e != 0 {
		goto hx
	}
hy:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	i = aj
	j = h
	goto a
hx:
	v6 = m.G0
	nm = v6 - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aj
	f8 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f9 = 0
	if f8 < f9 {
		goto hz
	}
	c6 = f8 >> 5
hA:
	if f9 < c6 {
		goto hB
	}
	ga = c6
hC:
	gb = b + 14
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f8&2 != 0 {
		goto hD
	}
	nn = v8
hE:
	no = ga<<1 + nn
	gc = e + 8
	if no == gc {
		goto M
	}
	np = c6 - ga
	if aj < np {
		goto hF
	}
	gd = np
hG:
	if gd <= 0 {
		goto M
	}
	nq = gd << 1
	if nq == 0 {
		goto M
	}
	base.MemoryCopy(m, gc, no, nq)
M:
	*(*int32)(unsafe.Add(a, uint32(nm)+12)) = gc
	nr = 0
	*(*uint16)(unsafe.Add(a, uint32(e+8))) = uint16(nr)
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if c7 < nr {
		goto hH
	}
	aZ = c7 >> 5
hI:
	ns = aZ - aj
	if ns <= 15 {
		goto hJ
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(aZ) <= 14 {
		goto hK
	}
	if c7&2 != 0 {
		goto hL
	}
	nt = ge
hM:
	wb = int32(*(*uint16)(unsafe.Add(a, uint32(28+nt))))
	if wb&64512 == 55296 {
		goto hN
	}
	nu = 15
hO:
	gf = ge
	a0 = nu
aU:
	if aj < aZ {
		goto hP
	}
	gg = aZ
hQ:
	if c7&2 != 0 {
		goto hR
	}
	nv = gf
hS:
	nw = gg<<1 + nv
	c8 = e + 40
	if nw == c8 {
		goto N
	}
	nx = aZ - gg
	if a0 < nx {
		goto hT
	}
	ny = nx
hU:
	nz = 0
	if nz <= a0 {
		goto hV
	}
	gh = nz
hW:
	if gh <= 0 {
		goto N
	}
	nA = gh << 1
	if nA == 0 {
		goto N
	}
	base.MemoryCopy(m, c8, nw, nA)
N:
	*(*int32)(unsafe.Add(a, uint32(nm)+8)) = c8
	wc = 0
	*(*uint16)(unsafe.Add(a, uint32(c8+a0<<1))) = uint16(wc)
	goto hy
hz:
	c6 = v7
	goto hA
hB:
	ga = f9
	goto hC
hD:
	nn = gb
	goto hE
hF:
	gd = aj
	goto hG
hH:
	aZ = v9
	goto hI
hJ:
	wa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gf = wa
	a0 = ns
	goto aU
hK:
	gf = ge
	a0 = 15
	goto aU
hL:
	nt = gb
	goto hM
hN:
	nu = 14
	goto hO
hP:
	gg = aj
	goto hQ
hR:
	nv = gb
	goto hS
hT:
	ny = a0
	goto hU
hV:
	gh = ny
	goto hW
hX:
	gv = aY - g
	if 65536 <= gv {
		goto hY
	}
	switch gv - 6 {
	case 0:
		goto hZ
	default:
	case 7:
		goto h0
	}
	wv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oT = wv
h1:
	w4 = *(*int32)(unsafe.Add(a, uint32(oT)))
	w5 = 1
	*(*uint16)(unsafe.Add(a, uint32(w4+A<<4)+10)) = uint16(w5)
	goto q
gQ:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(bL+D<<1))))
	if base.B2i32(a1 == 44)|base.B2i32(a1 == 125) != 0 {
		goto hX
	}
	goto gR
gS:
	wd = m.G0
	nB = wd - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	nC = 15
	if d <= nC {
		goto h2
	}
	nE = d - 15
	gi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	gj = bR >> 5
	if bR < 0 {
		goto h3
	}
	nF = gj
h4:
	if uint32(nF) <= uint32(nE) {
		gk = gj
		ak = nC
		c9 = bR
		gl = gi
		goto aV
	}
	nG = 14
	wf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bR&2 != 0 {
		goto h5
	}
	nH = wf
h6:
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(nE<<1+nH))))
	if wg&64512 == 56320 {
		goto h7
	}
	nI = 15
h8:
	gk = gj
	ak = nI
	c9 = bR
	gl = gi
aV:
	gm = d - ak
	if c9 < 0 {
		goto h9
	}
	da = gk
ia:
	if gm < da {
		goto ib
	}
	nJ = da
ic:
	nK = 0
	if nK <= gm {
		goto id
	}
	gn = nK
ie:
	gp = b + 14
	wh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c9&2 != 0 {
		goto ig
	}
	nL = wh
ih:
	nM = gn<<1 + nL
	db = e + 8
	if nM == db {
		goto O
	}
	nN = da - gn
	if ak < nN {
		goto ii
	}
	nO = nN
ij:
	nP = 0
	if nP <= ak {
		goto ik
	}
	gq = nP
il:
	if gq <= 0 {
		goto O
	}
	nQ = gq << 1
	if nQ == 0 {
		goto O
	}
	base.MemoryCopy(m, db, nM, nQ)
O:
	*(*int32)(unsafe.Add(a, uint32(nB)+12)) = db
	nR = 0
	*(*uint16)(unsafe.Add(a, uint32(db+ak<<1))) = uint16(nR)
	wi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dc = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dc < nR {
		goto im
	}
	a2 = dc >> 5
in:
	nS = a2 - d
	if nS <= 15 {
		goto io
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nT = d + 14
	if uint32(a2) <= uint32(nT) {
		goto ip
	}
	if dc&2 != 0 {
		goto iq
	}
	nU = gr
ir:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(nT<<1+nU))))
	if wk&64512 == 55296 {
		goto is
	}
	nV = 15
it:
	gs = gr
	a3 = nV
aW:
	if d < a2 {
		goto iu
	}
	nW = a2
iv:
	nX = 0
	if nX <= d {
		goto iw
	}
	gt = nX
ix:
	if dc&2 != 0 {
		goto iy
	}
	nY = gs
iz:
	nZ = gt<<1 + nY
	dd = e + 40
	if nZ == dd {
		goto P
	}
	n0 = a2 - gt
	if a3 < n0 {
		goto iA
	}
	n1 = n0
iB:
	n2 = 0
	if n2 <= a3 {
		goto iC
	}
	gu = n2
iD:
	if gu <= 0 {
		goto P
	}
	n3 = gu << 1
	if n3 == 0 {
		goto P
	}
	base.MemoryCopy(m, dd, nZ, n3)
P:
	*(*int32)(unsafe.Add(a, uint32(nB)+8)) = dd
	wl = 0
	*(*uint16)(unsafe.Add(a, uint32(dd+a3<<1))) = uint16(wl)
	goto gT
h2:
	nD = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	we = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gk = nD >> 5
	ak = d
	c9 = nD
	gl = we
	goto aV
h3:
	nF = gi
	goto h4
h5:
	nH = b + nG
	goto h6
h7:
	nI = nG
	goto h8
h9:
	da = gl
	goto ia
ib:
	nJ = gm
	goto ic
id:
	gn = nJ
	goto ie
ig:
	nL = gp
	goto ih
ii:
	nO = ak
	goto ij
ik:
	gq = nO
	goto il
im:
	a2 = wi
	goto in
io:
	wj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gs = wj
	a3 = nS
	goto aW
ip:
	gs = gr
	a3 = 15
	goto aW
iq:
	nU = gp
	goto ir
is:
	nV = 14
	goto it
iu:
	nW = d
	goto iv
iw:
	gt = nW
	goto ix
iy:
	nY = gp
	goto iz
iA:
	n1 = a3
	goto iB
iC:
	gu = n1
	goto iD
hY:
	if e != 0 {
		goto iE
	}
iF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	i = 0
	j = h
	goto a
iE:
	wm = m.G0
	n4 = wm - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	n5 = 15
	if d <= n5 {
		goto iG
	}
	n7 = d - 15
	gw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	gx = bS >> 5
	if bS < 0 {
		goto iH
	}
	n8 = gx
iI:
	if uint32(n8) <= uint32(n7) {
		gy = gx
		al = n5
		de = bS
		gz = gw
		goto aX
	}
	n9 = 14
	wo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bS&2 != 0 {
		goto iJ
	}
	oa = wo
iK:
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(n7<<1+oa))))
	if wp&64512 == 56320 {
		goto iL
	}
	ob = 15
iM:
	gy = gx
	al = ob
	de = bS
	gz = gw
aX:
	gA = d - al
	if de < 0 {
		goto iN
	}
	df = gy
iO:
	if gA < df {
		goto iP
	}
	oc = df
iQ:
	od = 0
	if od <= gA {
		goto iR
	}
	gB = od
iS:
	gC = b + 14
	wq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if de&2 != 0 {
		goto iT
	}
	oe = wq
iU:
	of = gB<<1 + oe
	dg = e + 8
	if of == dg {
		goto Q
	}
	og = df - gB
	if al < og {
		goto iV
	}
	oh = og
iW:
	oi = 0
	if oi <= al {
		goto iX
	}
	gD = oi
iY:
	if gD <= 0 {
		goto Q
	}
	oj = gD << 1
	if oj == 0 {
		goto Q
	}
	base.MemoryCopy(m, dg, of, oj)
Q:
	*(*int32)(unsafe.Add(a, uint32(n4)+12)) = dg
	ok = 0
	*(*uint16)(unsafe.Add(a, uint32(dg+al<<1))) = uint16(ok)
	wr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dh < ok {
		goto iZ
	}
	a4 = dh >> 5
i0:
	ol = a4 - d
	if ol <= 15 {
		goto i1
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	om = d + 14
	if uint32(a4) <= uint32(om) {
		goto i2
	}
	if dh&2 != 0 {
		goto i3
	}
	on = gE
i4:
	wt = int32(*(*uint16)(unsafe.Add(a, uint32(om<<1+on))))
	if wt&64512 == 55296 {
		goto i5
	}
	oo = 15
i6:
	gF = gE
	a5 = oo
aY:
	if d < a4 {
		goto i7
	}
	op = a4
i8:
	oq = 0
	if oq <= d {
		goto i9
	}
	gG = oq
ja:
	if dh&2 != 0 {
		goto jb
	}
	or = gF
jc:
	os = gG<<1 + or
	di = e + 40
	if os == di {
		goto R
	}
	ot = a4 - gG
	if a5 < ot {
		goto jd
	}
	ou = ot
je:
	ov = 0
	if ov <= a5 {
		goto jf
	}
	gH = ov
jg:
	if gH <= 0 {
		goto R
	}
	ow = gH << 1
	if ow == 0 {
		goto R
	}
	base.MemoryCopy(m, di, os, ow)
R:
	*(*int32)(unsafe.Add(a, uint32(n4)+8)) = di
	wu = 0
	*(*uint16)(unsafe.Add(a, uint32(di+a5<<1))) = uint16(wu)
	goto iF
iG:
	n6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	wn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gy = n6 >> 5
	al = d
	de = n6
	gz = wn
	goto aX
iH:
	n8 = gw
	goto iI
iJ:
	oa = b + n9
	goto iK
iL:
	ob = n9
	goto iM
iN:
	df = gz
	goto iO
iP:
	oc = gA
	goto iQ
iR:
	gB = oc
	goto iS
iT:
	oe = gC
	goto iU
iV:
	oh = al
	goto iW
iX:
	gD = oh
	goto iY
iZ:
	a4 = wr
	goto i0
i1:
	ws = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gF = ws
	a5 = ol
	goto aY
i2:
	gF = gE
	a5 = 15
	goto aY
i3:
	on = gC
	goto i4
i5:
	oo = 14
	goto i6
i7:
	op = d
	goto i8
i9:
	gG = op
	goto ja
jb:
	or = gC
	goto jc
jd:
	ou = a5
	goto je
jf:
	gH = ou
	goto jg
jh:
	xi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	xk = 2
	*(*uint16)(unsafe.Add(a, uint32(xj+A<<4)+10)) = uint16(xk)
	if a1 == 125 {
		goto s
	}
	C = D + 1
	o5 = 0
	xl = m.G0
	dj = xl - 16
	m.G0 = dj
	xm = *(*int32)(unsafe.Add(a, uint32(f)))
	if o5 < xm {
		ax = o5
		goto i
	}
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	bT = base.I32_extend16_s(o6)
	if o6&17 != 0 {
		dk = 0
		goto aZ
	}
	if bT&2 != 0 {
		dk = b + 14
		goto aZ
	}
	xn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dk = xn
aZ:
	gO = dk + C<<1
	xo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bT < 0 {
		goto ji
	}
	a6 = bT >> 5
jj:
	gP = a6 - C
	if gP <= 0 {
		dm = gO
		goto S
	}
	o7 = 1
	bU = gO
	o8 = gP + o7
jk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	if uint32(dl) <= 255 {
		goto jl
	}
	o9 = 65535
	if base.B2i32(uint32((dl-8234)&o9) < 65508)|base.B2i32(uint32((dl-8208)&o9) < 24) != 0 {
		dm = bU
		goto S
	}
jm:
	pa = 1
	pb = o8 - pa
	if pa < pb {
		bU = bU + 2
		o8 = pb
		goto jk
	}
	dm = gO + gP<<(uint(o7)%32)
S:
	pc = dm - dk
	dn = pc >> 1
	if dn == a6 {
		goto a0
	}
	if uint32(a6) <= uint32(dn) {
		goto h
	}
	bV = b + 14
	pd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bT&2 != 0 {
		goto jn
	}
	pe = pd
jo:
	xq = int32(*(*uint16)(unsafe.Add(a, uint32(pe+pc))))
	if xq == 125 {
		goto a0
	}
	if a6 <= dn {
		goto h
	}
	do = a6
	n = dn
	pf = bT
	pg = pd
jp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if pf&2 != 0 {
		goto jq
	}
	ph = pg
jr:
	bW = n
	gQ = n<<1 + ph
js:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(gQ))))
	if uint32(a7) <= 47 {
		goto jt
	}
	if base.B2i32(a7 == 69)|base.B2i32(uint32(a7) < 58)|base.B2i32(a7 == 8734) != 0 {
		goto a1
	}
	if a7 != 101 {
		K = bW
		goto T
	}
a1:
	gR = bW + 1
	if base.B2i32(gR < do)&base.B2i32(uint32(gR) < uint32(do)) != 0 {
		bW = gR
		gQ = gQ + 2
		goto js
	}
	K = do
T:
	if K == n {
		goto h
	}
	if 65536 <= K-n {
		goto ju
	}
	m.StepsLeft = c - 1
	Fn10303(m, b, n, K, 1, e, f)
	a = m.M
	c = m.StepsLeft
	pM = 0
	xA = *(*int32)(unsafe.Add(a, uint32(f)))
	if pM < xA {
		ax = pM
		goto i
	}
	xB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	du = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if du&2 != 0 {
		goto jv
	}
	g4 = xB
jw:
	if du&17 != 0 {
		goto jx
	}
	g5 = g4
jy:
	g6 = g5 + K<<1
	xC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if du < 0 {
		goto jz
	}
	dv = du >> 5
jA:
	g7 = dv - K
	if g7 <= 0 {
		dx = g6
		goto U
	}
	pN = 1
	bY = g6
	pO = g7 + pN
jB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if uint32(dw) <= 255 {
		goto jC
	}
	pP = 65535
	if base.B2i32(uint32((dw-8234)&pP) < 65508)|base.B2i32(uint32((dw-8208)&pP) < 24) != 0 {
		dx = bY
		goto U
	}
jD:
	pQ = 1
	pR = pO - pQ
	if pQ < pR {
		bY = bY + 2
		pO = pR
		goto jB
	}
	dx = g6 + g7<<(uint(pN)%32)
U:
	pS = dx - g5
	dy = pS >> 1
	if base.B2i32(dy == dv)|base.B2i32(uint32(dv) <= uint32(dy)) != 0 {
		goto h
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(pS+g4))))
	if base.B2i32(base.B2i32(g8 == 35)|base.B2i32(g8 == 60) == 0)&base.B2i32(g8 != 8804) != 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pT = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if pT <= bZ {
		goto jE
	}
	hb = bZ
	pZ = av
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hb + 1
	xH = *(*int32)(unsafe.Add(a, uint32(pZ)))
	hc = xH + hb<<4
	*(*int64)(unsafe.Add(a, uint32(hc)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(hc))) = 11
jG:
	hd = 0
	m.StepsLeft = c - 1
	L = Fn10295(m, b, dy+1, hd, F+1, 2, e, f)
	a = m.M
	c = m.StepsLeft
	xI = *(*int32)(unsafe.Add(a, uint32(f)))
	if hd < xI {
		ax = hd
		goto i
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if b0 < 0 {
		goto jH
	}
	N = b0 >> 5
jI:
	if L == N {
		goto jJ
	}
	p0 = b0 & 2
	he = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(N) <= uint32(L) {
		goto a2
	}
	if p0 != 0 {
		goto jK
	}
	p1 = he
jL:
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1+p1))))
	if xK != 125 {
		goto a2
	}
	if 0 < F {
		goto jM
	}
	xL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	if xN != 0 {
		goto h
	}
	ax = L
i:
	m.G0 = dj + 16
	br = ax
	ck = 2
	goto k
jN:
	o4 = 3
	xg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*uint16)(unsafe.Add(a, uint32(xh+A<<4)+10)) = uint16(o4)
	if a1 != 125 {
		h8 = o4
		goto ar
	}
	goto s
a3:
	if a1 == 125 {
		goto s
	}
	h8 = o3
	goto ar
jO:
	oU = 5
	w6 = *(*int32)(unsafe.Add(a, uint32(oN)))
	q = 0
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gN < q {
		goto jP
	}
	I = gN >> (uint(oU) % 32)
jQ:
	oV = g + 6
	if uint32(I) <= uint32(oV) {
		o = q
		goto b
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gN&2 != 0 {
		goto jR
	}
	J = w8
jS:
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(J+oV<<1))))
	if w9&65503 != 79 {
		o = q
		goto b
	}
	oW = g + 7
	if uint32(I) <= uint32(oW) {
		o = q
		goto b
	}
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(J+oW<<1))))
	if xa&65503 != 82 {
		o = q
		goto b
	}
	oX = g + 8
	if uint32(I) <= uint32(oX) {
		o = q
		goto b
	}
	xb = int32(*(*uint16)(unsafe.Add(a, uint32(J+oX<<1))))
	if xb&65503 != 68 {
		o = q
		goto b
	}
	oY = g + 9
	if uint32(I) <= uint32(oY) {
		o = q
		goto b
	}
	xc = int32(*(*uint16)(unsafe.Add(a, uint32(J+oY<<1))))
	if xc&65503 != 73 {
		o = q
		goto b
	}
	oZ = g + 10
	if uint32(I) <= uint32(oZ) {
		o = q
		goto b
	}
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(J+oZ<<1))))
	if xd&65503 != 78 {
		o = q
		goto b
	}
	o0 = g + 11
	if uint32(I) <= uint32(o0) {
		o = q
		goto b
	}
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(J+o0<<1))))
	if xe&65503 != 65 {
		o = q
		goto b
	}
	o1 = g + 12
	if uint32(I) <= uint32(o1) {
		o = q
		goto b
	}
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(J+o1<<1))))
	o = base.B2i32(xf&65503 == 76)
b:
	if o != 0 {
		goto jT
	}
	o2 = 1
jU:
	*(*uint16)(unsafe.Add(a, uint32(w6+A<<4)+10)) = uint16(o2)
	if o == 0 {
		goto q
	}
	o3 = oU
	goto a3
h0:
	oN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = 0
	wW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gM = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gM < y {
		goto jV
	}
	as = gM >> 5
jW:
	if uint32(as) <= uint32(g) {
		z = y
		goto c
	}
	wX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gM&2 != 0 {
		goto jX
	}
	at = wX
jY:
	wY = int32(*(*uint16)(unsafe.Add(a, uint32(at+g<<1))))
	if wY&65503 != 83 {
		z = y
		goto c
	}
	oO = g + 1
	if uint32(as) <= uint32(oO) {
		z = y
		goto c
	}
	wZ = int32(*(*uint16)(unsafe.Add(a, uint32(at+oO<<1))))
	if wZ&65503 != 69 {
		z = y
		goto c
	}
	oP = g + 2
	if uint32(as) <= uint32(oP) {
		z = y
		goto c
	}
	w0 = int32(*(*uint16)(unsafe.Add(a, uint32(at+oP<<1))))
	if w0&65503 != 76 {
		z = y
		goto c
	}
	oQ = g + 3
	if uint32(as) <= uint32(oQ) {
		z = y
		goto c
	}
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(at+oQ<<1))))
	if w1&65503 != 69 {
		z = y
		goto c
	}
	oR = g + 4
	if uint32(as) <= uint32(oR) {
		z = y
		goto c
	}
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(at+oR<<1))))
	if w2&65503 != 67 {
		z = y
		goto c
	}
	oS = g + 5
	if uint32(as) <= uint32(oS) {
		z = y
		goto c
	}
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(at+oS<<1))))
	z = base.B2i32(w3&65503 == 84)
c:
	if z != 0 {
		goto jO
	}
	oT = oN
	goto h1
hZ:
	t = 0
	ww = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gI = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gI < t {
		goto jZ
	}
	am = gI >> 5
j0:
	if uint32(am) <= uint32(g) {
		u = t
		goto d
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gI&2 != 0 {
		goto j1
	}
	an = wx
j2:
	wy = int32(*(*uint16)(unsafe.Add(a, uint32(an+g<<1))))
	if wy&65503 != 67 {
		u = t
		goto d
	}
	ox = g + 1
	if uint32(am) <= uint32(ox) {
		u = t
		goto d
	}
	wz = int32(*(*uint16)(unsafe.Add(a, uint32(an+ox<<1))))
	if wz&65503 != 72 {
		u = t
		goto d
	}
	oy = g + 2
	if uint32(am) <= uint32(oy) {
		u = t
		goto d
	}
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(an+oy<<1))))
	if wA&65503 != 79 {
		u = t
		goto d
	}
	oz = g + 3
	if uint32(am) <= uint32(oz) {
		u = t
		goto d
	}
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(an+oz<<1))))
	if wB&65503 != 73 {
		u = t
		goto d
	}
	oA = g + 4
	if uint32(am) <= uint32(oA) {
		u = t
		goto d
	}
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(an+oA<<1))))
	if wC&65503 != 67 {
		u = t
		goto d
	}
	oB = g + 5
	if uint32(am) <= uint32(oB) {
		u = t
		goto d
	}
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(an+oB<<1))))
	u = base.B2i32(wD&65503 == 69)
d:
	if u != 0 {
		goto jh
	}
	v = 0
	wE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gJ < v {
		goto j3
	}
	ao = gJ >> 5
j4:
	if uint32(ao) <= uint32(g) {
		w = v
		goto e
	}
	wF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gJ&2 != 0 {
		goto j5
	}
	ap = wF
j6:
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(ap+g<<1))))
	if wG&65503 != 80 {
		w = v
		goto e
	}
	oC = g + 1
	if uint32(ao) <= uint32(oC) {
		w = v
		goto e
	}
	wH = int32(*(*uint16)(unsafe.Add(a, uint32(ap+oC<<1))))
	if wH&65503 != 76 {
		w = v
		goto e
	}
	oD = g + 2
	if uint32(ao) <= uint32(oD) {
		w = v
		goto e
	}
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(ap+oD<<1))))
	if wI&65503 != 85 {
		w = v
		goto e
	}
	oE = g + 3
	if uint32(ao) <= uint32(oE) {
		w = v
		goto e
	}
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(ap+oE<<1))))
	if wJ&65503 != 82 {
		w = v
		goto e
	}
	oF = g + 4
	if uint32(ao) <= uint32(oF) {
		w = v
		goto e
	}
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(ap+oF<<1))))
	if wK&65503 != 65 {
		w = v
		goto e
	}
	oG = g + 5
	if uint32(ao) <= uint32(oG) {
		w = v
		goto e
	}
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(ap+oG<<1))))
	w = base.B2i32(wL&65503 == 76)
e:
	if w != 0 {
		goto jN
	}
	gK = 4
	wM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	x = 0
	wO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gL = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gL < x {
		goto j7
	}
	aq = gL >> 5
j8:
	if uint32(aq) <= uint32(g) {
		s = x
		goto f
	}
	wP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gL&2 != 0 {
		goto j9
	}
	ar = wP
ka:
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(ar+g<<1))))
	if wQ&65503 != 83 {
		s = x
		goto f
	}
	oH = g + 1
	if uint32(aq) <= uint32(oH) {
		s = x
		goto f
	}
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(ar+oH<<1))))
	if wR&65503 != 69 {
		s = x
		goto f
	}
	oI = g + 2
	if uint32(aq) <= uint32(oI) {
		s = x
		goto f
	}
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(ar+oI<<1))))
	if wS&65503 != 76 {
		s = x
		goto f
	}
	oJ = g + 3
	if uint32(aq) <= uint32(oJ) {
		s = x
		goto f
	}
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(ar+oJ<<1))))
	if wT&65503 != 69 {
		s = x
		goto f
	}
	oK = g + 4
	if uint32(aq) <= uint32(oK) {
		s = x
		goto f
	}
	wU = int32(*(*uint16)(unsafe.Add(a, uint32(ar+oK<<1))))
	if wU&65503 != 67 {
		s = x
		goto f
	}
	oL = g + 5
	if uint32(aq) <= uint32(oL) {
		s = x
		goto f
	}
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(ar+oL<<1))))
	s = base.B2i32(wV&65503 == 84)
f:
	if s != 0 {
		goto kb
	}
	oM = 1
kc:
	*(*uint16)(unsafe.Add(a, uint32(wN+A<<(uint(gK)%32))+10)) = uint16(oM)
	if s != 0 {
		o3 = gK
		goto a3
	}
	goto q
jZ:
	am = ww
	goto j0
j1:
	an = b + 14
	goto j2
j3:
	ao = wE
	goto j4
j5:
	ap = b + 14
	goto j6
j7:
	aq = wO
	goto j8
j9:
	ar = b + 14
	goto ka
kb:
	oM = gK
	goto kc
jV:
	as = wW
	goto jW
jX:
	at = b + 14
	goto jY
jP:
	I = w7
	goto jQ
jR:
	J = b + 14
	goto jS
jT:
	o2 = 5
	goto jU
ji:
	a6 = xo
	goto jj
jl:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[74]))))
	if xp&4 != 0 {
		goto jm
	}
	dm = bU
	goto S
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	ax = 0
	goto i
a0:
	qD = 65799
	if e == 0 {
		dH = qD
		goto o
	}
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = e + 8
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(hu)
	qE = b + 14
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	qG = qF & 2
	qH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	xY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qI = base.I32_extend16_s(qF)
	if qI < hu {
		goto kd
	}
	bc = qI >> 5
ke:
	if 16 <= bc {
		goto kf
	}
	b3 = bc
kg:
	qL = bc >> 31 & bc
	if qG != 0 {
		goto kh
	}
	qM = qH
ki:
	qN = qL<<1 + qM
	dG = e + 40
	if qN == dG {
		goto V
	}
	qO = bc - qL
	if b3 < qO {
		goto kj
	}
	qP = qO
kk:
	qQ = 0
	if qQ <= b3 {
		goto kl
	}
	hv = qQ
km:
	if hv <= 0 {
		goto V
	}
	qR = hv << 1
	if qR == 0 {
		goto V
	}
	base.MemoryCopy(m, dG, qN, qR)
V:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = dG
	x0 = 0
	*(*uint16)(unsafe.Add(a, uint32(dG+b3<<1))) = uint16(x0)
	dH = qD
	goto o
h:
	if e != 0 {
		goto kn
	}
ko:
	dH = 65799
	goto o
jn:
	pe = bV
	goto jo
jq:
	ph = bV
	goto jr
jt:
	pi = a7 - 43
	if 3 < uint32(pi) {
		K = bW
		goto T
	}
	if pi != 1 {
		goto a1
	}
	K = bW
	goto T
ju:
	if e != 0 {
		goto kp
	}
kq:
	dH = 8
	goto o
kp:
	xr = m.G0
	pj = xr - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	pk = 15
	if n <= pk {
		goto kr
	}
	pm = n - 15
	gS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	gT = bX >> 5
	if bX < 0 {
		goto ks
	}
	pn = gT
kt:
	if uint32(pn) <= uint32(pm) {
		gU = gT
		au = pk
		dp = bX
		gV = gS
		goto a4
	}
	po = 14
	xt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX&2 != 0 {
		goto ku
	}
	pp = xt
kv:
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(pm<<1+pp))))
	if xu&64512 == 56320 {
		goto kw
	}
	pq = 15
kx:
	gU = gT
	au = pq
	dp = bX
	gV = gS
a4:
	gW = n - au
	if dp < 0 {
		goto ky
	}
	dq = gU
kz:
	if gW < dq {
		goto kA
	}
	pr = dq
kB:
	ps = 0
	if ps <= gW {
		goto kC
	}
	gX = ps
kD:
	gY = b + 14
	xv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dp&2 != 0 {
		goto kE
	}
	pt = xv
kF:
	pu = gX<<1 + pt
	dr = e + 8
	if pu == dr {
		goto W
	}
	pv = dq - gX
	if au < pv {
		goto kG
	}
	pw = pv
kH:
	px = 0
	if px <= au {
		goto kI
	}
	gZ = px
kJ:
	if gZ <= 0 {
		goto W
	}
	py = gZ << 1
	if py == 0 {
		goto W
	}
	base.MemoryCopy(m, dr, pu, py)
W:
	*(*int32)(unsafe.Add(a, uint32(pj)+12)) = dr
	pz = 0
	*(*uint16)(unsafe.Add(a, uint32(dr+au<<1))) = uint16(pz)
	xw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ds = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ds < pz {
		goto kK
	}
	a8 = ds >> 5
kL:
	pA = a8 - n
	if pA <= 15 {
		goto kM
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	pB = n + 14
	if uint32(a8) <= uint32(pB) {
		goto kN
	}
	if ds&2 != 0 {
		goto kO
	}
	pC = g0
kP:
	xy = int32(*(*uint16)(unsafe.Add(a, uint32(pB<<1+pC))))
	if xy&64512 == 55296 {
		goto kQ
	}
	pD = 15
kR:
	g1 = g0
	a9 = pD
a5:
	if n < a8 {
		goto kS
	}
	pE = a8
kT:
	pF = 0
	if pF <= n {
		goto kU
	}
	g2 = pF
kV:
	if ds&2 != 0 {
		goto kW
	}
	pG = g1
kX:
	pH = g2<<1 + pG
	dt = e + 40
	if pH == dt {
		goto X
	}
	pI = a8 - g2
	if a9 < pI {
		goto kY
	}
	pJ = pI
kZ:
	pK = 0
	if pK <= a9 {
		goto k0
	}
	g3 = pK
k1:
	if g3 <= 0 {
		goto X
	}
	pL = g3 << 1
	if pL == 0 {
		goto X
	}
	base.MemoryCopy(m, dt, pH, pL)
X:
	*(*int32)(unsafe.Add(a, uint32(pj)+8)) = dt
	xz = 0
	*(*uint16)(unsafe.Add(a, uint32(dt+a9<<1))) = uint16(xz)
	goto kq
kr:
	pl = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	xs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gU = pl >> 5
	au = n
	dp = pl
	gV = xs
	goto a4
ks:
	pn = gS
	goto kt
ku:
	pp = b + po
	goto kv
kw:
	pq = po
	goto kx
ky:
	dq = gV
	goto kz
kA:
	pr = gW
	goto kB
kC:
	gX = pr
	goto kD
kE:
	pt = gY
	goto kF
kG:
	pw = au
	goto kH
kI:
	gZ = pw
	goto kJ
kK:
	a8 = xw
	goto kL
kM:
	xx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g1 = xx
	a9 = pA
	goto a5
kN:
	g1 = g0
	a9 = 15
	goto a5
kO:
	pC = gY
	goto kP
kQ:
	pD = 14
	goto kR
kS:
	pE = n
	goto kT
kU:
	g2 = pE
	goto kV
kW:
	pG = gY
	goto kX
kY:
	pJ = a9
	goto kZ
k0:
	g3 = pJ
	goto k1
jv:
	g4 = bV
	goto jw
jx:
	g5 = 0
	goto jy
jz:
	dv = xC
	goto jA
jC:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[74]))))
	if xD&4 != 0 {
		goto jD
	}
	dx = bY
	goto U
a6:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto jG
jE:
	if bZ <= 0 {
		goto a6
	}
	pU = bZ << 5
	if pU == 0 {
		goto k2
	}
	m.StepsLeft = c - 1
	pV = Fn1061(m, pU)
	a = m.M
	c = m.StepsLeft
	if pV == 0 {
		goto a6
	}
	g9 = pV
k3:
	ha = *(*int32)(unsafe.Add(a, uint32(av)))
	pW = pT << 4
	if pW != 0 {
		goto k4
	}
k5:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	pX = 0
	if base.B2i32(xE == pX)|base.B2i32(ha == 25542640) == pX {
		goto k6
	}
k7:
	pY = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+8)) = uint8(pY)
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bZ << (uint(pY) % 32)
	*(*int32)(unsafe.Add(a, uint32(av))) = g9
	xF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hb = xG
	pZ = xF
	goto jF
k2:
	g9 = 25542640
	goto k3
k4:
	base.MemoryCopy(m, g9, ha, pW)
	goto k5
k6:
	m.StepsLeft = c - 1
	Fn1062(m, ha)
	a = m.M
	c = m.StepsLeft
	goto k7
jH:
	N = xJ
	goto jI
jJ:
	ax = L
	goto i
a2:
	if p0 != 0 {
		goto k8
	}
	p2 = he
k9:
	if b0&17 != 0 {
		goto la
	}
	hf = p2
lb:
	p3 = 1
	p4 = L + p3
	hg = hf + p4<<(uint(p3)%32)
	p5 = N - p4
	if p5 <= 0 {
		dA = hg
		goto Y
	}
	b1 = hg
	p6 = N - L
lc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if uint32(dz) <= 255 {
		goto ld
	}
	p7 = 65535
	if base.B2i32(uint32((dz-8234)&p7) < 65508)|base.B2i32(uint32((dz-8208)&p7) < 24) != 0 {
		dA = b1
		goto Y
	}
le:
	p8 = 1
	p9 = p6 - p8
	if p8 < p9 {
		b1 = b1 + 2
		p6 = p9
		goto lc
	}
	dA = hg + p5<<1
Y:
	hh = (dA - hf) >> 1
	if base.B2i32(hh < N)&base.B2i32(uint32(hh) < uint32(N)) != 0 {
		do = N
		n = hh
		pf = b0
		pg = he
		goto jp
	}
	goto h
jK:
	p1 = bV
	goto jL
jM:
	ax = L
	goto i
k8:
	p2 = bV
	goto k9
la:
	hf = 0
	goto lb
ld:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[74]))))
	if xO&4 != 0 {
		goto le
	}
	dA = b1
	goto Y
kn:
	xP = m.G0
	qa = xP - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	qb = 15
	if C <= qb {
		goto lf
	}
	qd = C - 15
	hi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	hj = b2 >> 5
	if b2 < 0 {
		goto lg
	}
	qe = hj
lh:
	if uint32(qe) <= uint32(qd) {
		hk = hj
		aw = qb
		dB = b2
		hl = hi
		goto a7
	}
	qf = 14
	xR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b2&2 != 0 {
		goto li
	}
	qg = xR
lj:
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(qd<<1+qg))))
	if xS&64512 == 56320 {
		goto lk
	}
	qh = 15
ll:
	hk = hj
	aw = qh
	dB = b2
	hl = hi
a7:
	hm = C - aw
	if dB < 0 {
		goto lm
	}
	dC = hk
ln:
	if hm < dC {
		goto lo
	}
	qi = dC
lp:
	qj = 0
	if qj <= hm {
		goto lq
	}
	hn = qj
lr:
	ho = b + 14
	xT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dB&2 != 0 {
		goto ls
	}
	qk = xT
lt:
	ql = hn<<1 + qk
	dD = e + 8
	if ql == dD {
		goto Z
	}
	qm = dC - hn
	if aw < qm {
		goto lu
	}
	qn = qm
lv:
	qo = 0
	if qo <= aw {
		goto lw
	}
	hp = qo
lx:
	if hp <= 0 {
		goto Z
	}
	qp = hp << 1
	if qp == 0 {
		goto Z
	}
	base.MemoryCopy(m, dD, ql, qp)
Z:
	*(*int32)(unsafe.Add(a, uint32(qa)+12)) = dD
	qq = 0
	*(*uint16)(unsafe.Add(a, uint32(dD+aw<<1))) = uint16(qq)
	xU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dE = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dE < qq {
		goto ly
	}
	ba = dE >> 5
lz:
	qr = ba - C
	if qr <= 15 {
		goto lA
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	qs = D + 15
	if uint32(ba) <= uint32(qs) {
		goto lB
	}
	if dE&2 != 0 {
		goto lC
	}
	qt = hq
lD:
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(qs<<1+qt))))
	if xW&64512 == 55296 {
		goto lE
	}
	qu = 15
lF:
	hr = hq
	bb = qu
a8:
	if C < ba {
		goto lG
	}
	qv = ba
lH:
	qw = 0
	if qw <= C {
		goto lI
	}
	hs = qw
lJ:
	if dE&2 != 0 {
		goto lK
	}
	qx = hr
lL:
	qy = hs<<1 + qx
	dF = e + 40
	if qy == dF {
		goto aa
	}
	qz = ba - hs
	if bb < qz {
		goto lM
	}
	qA = qz
lN:
	qB = 0
	if qB <= bb {
		goto lO
	}
	ht = qB
lP:
	if ht <= 0 {
		goto aa
	}
	qC = ht << 1
	if qC == 0 {
		goto aa
	}
	base.MemoryCopy(m, dF, qy, qC)
aa:
	*(*int32)(unsafe.Add(a, uint32(qa)+8)) = dF
	xX = 0
	*(*uint16)(unsafe.Add(a, uint32(dF+bb<<1))) = uint16(xX)
	goto ko
lf:
	qc = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hk = qc >> 5
	aw = C
	dB = qc
	hl = xQ
	goto a7
lg:
	qe = hi
	goto lh
li:
	qg = b + qf
	goto lj
lk:
	qh = qf
	goto ll
lm:
	dC = hl
	goto ln
lo:
	qi = hm
	goto lp
lq:
	hn = qi
	goto lr
ls:
	qk = ho
	goto lt
lu:
	qn = aw
	goto lv
lw:
	hp = qn
	goto lx
ly:
	ba = xU
	goto lz
lA:
	xV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hr = xV
	bb = qr
	goto a8
lB:
	hr = hq
	bb = 15
	goto a8
lC:
	qt = ho
	goto lD
lE:
	qu = 14
	goto lF
lG:
	qv = C
	goto lH
lI:
	hs = qv
	goto lJ
lK:
	qx = ho
	goto lL
lM:
	qA = bb
	goto lN
lO:
	ht = qA
	goto lP
kd:
	bc = xY
	goto ke
kf:
	if qG != 0 {
		goto lQ
	}
	qJ = qH
lR:
	xZ = int32(*(*uint16)(unsafe.Add(a, uint32(qJ)+28)))
	if xZ&64512 == 55296 {
		goto lS
	}
	qK = 15
lT:
	b3 = qK
	goto kg
lQ:
	qJ = qE
	goto lR
lS:
	qK = 14
	goto lT
kh:
	qM = qE
	goto ki
kj:
	qP = b3
	goto kk
kl:
	hv = qP
	goto km
b8:
	E = r
	goto g
b9:
	if bd <= 0 {
		goto ay
	}
	qU = bd << 5
	if qU == 0 {
		goto lU
	}
	m.StepsLeft = c - 1
	qV = Fn1061(m, qU)
	a = m.M
	c = m.StepsLeft
	if qV == 0 {
		goto ay
	}
	hw = qV
lV:
	hx = *(*int32)(unsafe.Add(a, uint32(ay)))
	qW = qT << 4
	if qW != 0 {
		goto lW
	}
lX:
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	qX = 0
	if base.B2i32(x4 == qX)|base.B2i32(hx == 25542640) == qX {
		goto lY
	}
lZ:
	qY = 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+8)) = uint8(qY)
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bd << (uint(qY) % 32)
	*(*int32)(unsafe.Add(a, uint32(ay))) = hw
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hy = x6
	qZ = x5
	goto ca
lU:
	hw = 25542640
	goto lV
lW:
	base.MemoryCopy(m, hw, hx, qW)
	goto lX
lY:
	m.StepsLeft = c - 1
	Fn1062(m, hx)
	a = m.M
	c = m.StepsLeft
	goto lZ
bB:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	rA = ya
	goto as
bC:
	yb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	q1 = *(*int32)(unsafe.Add(a, uint32(yb)))
	yc = *(*int32)(unsafe.Add(a, uint32(q1)))
	if yc != 0 {
		rA = q1
		goto as
	}
	goto bD
bE:
	yd = m.G0
	q2 = yd - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	hz = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	ye = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hA = 0
	if hz < hA {
		goto l0
	}
	dI = hz >> 5
l1:
	if hA < dI {
		goto l2
	}
	hB = dI
l3:
	hC = b + 14
	yf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hz&2 != 0 {
		goto l4
	}
	q3 = yf
l5:
	q4 = hB<<1 + q3
	hD = e + 8
	if q4 == hD {
		goto ab
	}
	q5 = dI - hB
	if az < q5 {
		goto l6
	}
	hE = q5
l7:
	if hE <= 0 {
		goto ab
	}
	q6 = hE << 1
	if q6 == 0 {
		goto ab
	}
	base.MemoryCopy(m, hD, q4, q6)
ab:
	*(*int32)(unsafe.Add(a, uint32(q2)+12)) = hD
	q7 = 0
	*(*uint16)(unsafe.Add(a, uint32(e+8))) = uint16(q7)
	yg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dJ < q7 {
		goto l8
	}
	be = dJ >> 5
l9:
	q8 = be - az
	if q8 <= 15 {
		goto ma
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(be) <= 14 {
		goto mb
	}
	if dJ&2 != 0 {
		goto mc
	}
	q9 = hF
md:
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(28+q9))))
	if yi&64512 == 55296 {
		goto me
	}
	ra = 15
mf:
	hG = hF
	bf = ra
a9:
	if az < be {
		goto mg
	}
	hH = be
mh:
	if dJ&2 != 0 {
		goto mi
	}
	rb = hG
mj:
	rc = hH<<1 + rb
	dK = e + 40
	if rc == dK {
		goto ac
	}
	rd = be - hH
	if bf < rd {
		goto mk
	}
	re = rd
ml:
	rf = 0
	if rf <= bf {
		goto mm
	}
	hI = rf
mn:
	if hI <= 0 {
		goto ac
	}
	rg = hI << 1
	if rg == 0 {
		goto ac
	}
	base.MemoryCopy(m, dK, rc, rg)
ac:
	*(*int32)(unsafe.Add(a, uint32(q2)+8)) = dK
	yj = 0
	*(*uint16)(unsafe.Add(a, uint32(dK+bf<<1))) = uint16(yj)
	goto bF
l0:
	dI = ye
	goto l1
l2:
	hB = hA
	goto l3
l4:
	q3 = hC
	goto l5
l6:
	hE = az
	goto l7
l8:
	be = yg
	goto l9
ma:
	yh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hG = yh
	bf = q8
	goto a9
mb:
	hG = hF
	bf = 15
	goto a9
mc:
	q9 = hC
	goto md
me:
	ra = 14
	goto mf
mg:
	hH = az
	goto mh
mi:
	rb = hC
	goto mj
mk:
	re = bf
	goto ml
mm:
	hI = re
	goto mn
ba:
	hJ = 1
	b5 = aB
	goto av
b1:
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if b5 <= -2 {
		goto mo
	}
	ri = b5 + 1
	yl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b6 < 0 {
		goto mp
	}
	aA = b6 >> 5
mq:
	if ri < aA {
		goto mr
	}
	b8 = aA
ms:
	if b8 < aA {
		goto mt
	}
	rj = aA
mu:
	rk = 0
	if rk <= b8 {
		goto mv
	}
	rl = rk
mw:
	bg = aA
	dL = aA - b8
	hK = rl
mx:
	rm = bg - hK
	if dL < rm {
		goto my
	}
	rn = rm
mz:
	ro = 0
	if ro <= dL {
		goto mA
	}
	hL = ro
mB:
	if hL <= 0 {
		goto p
	}
	ym = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b6&2 != 0 {
		goto mC
	}
	hM = ym
mD:
	rp = 1
	rq = hL << (uint(rp) % 32)
	dM = hK << (uint(rp) % 32)
mE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(dM+hM))))
	if yn != 39 {
		goto mF
	}
	hN = dM >> 1
	if hN < 0 {
		goto p
	}
	aB = hN + 1
	if uint32(bg) <= uint32(aB) {
		goto mG
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(hM+aB<<1))))
	if yp != 39 {
		S = O
		goto am
	}
	yq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < yq {
		hS = aB
		goto aw
	}
	rt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if rt <= b9 {
		goto mH
	}
	rz = O
	hQ = b9
mI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hQ + 1
	yu = *(*int32)(unsafe.Add(a, uint32(rz)))
	hR = yu + hQ<<4
	*(*int64)(unsafe.Add(a, uint32(hR)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(hR))) = 2
	hS = aB
	goto aw
mo:
	yk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b6 < 0 {
		goto mJ
	}
	b7 = b6 >> 5
mK:
	bg = b7
	dL = b7
	hK = b7 >> 31 & b7
	goto mx
mJ:
	b7 = yk
	goto mK
mp:
	aA = yl
	goto mq
mr:
	b8 = ri
	goto ms
mt:
	rj = b8
	goto mu
mv:
	rl = rj
	goto mw
my:
	rn = dL
	goto mz
mA:
	hL = rn
	goto mB
mC:
	hM = aN
	goto mD
mF:
	rr = 2
	rs = rq - rr
	if rs != 0 {
		rq = rs
		dM = dM + rr
		goto mE
	}
	goto p
mG:
	yo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = yo
	goto am
mH:
	if b9 <= 0 {
		goto ba
	}
	ru = b9 << 5
	if ru == 0 {
		goto mL
	}
	m.StepsLeft = c - 1
	rv = Fn1061(m, ru)
	a = m.M
	c = m.StepsLeft
	if rv == 0 {
		goto ba
	}
	hO = rv
mM:
	hP = *(*int32)(unsafe.Add(a, uint32(O)))
	rw = rt << 4
	if rw != 0 {
		goto mN
	}
mO:
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	rx = 0
	if base.B2i32(yr == rx)|base.B2i32(hP == 25542640) == rx {
		goto mP
	}
mQ:
	ry = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(ry)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b9 << (uint(ry) % 32)
	*(*int32)(unsafe.Add(a, uint32(O))) = hO
	ys = *(*int32)(unsafe.Add(a, uint32(b)+80))
	yt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rz = yt
	hQ = ys
	goto mI
mL:
	hO = 25542640
	goto mM
mN:
	base.MemoryCopy(m, hO, hP, rw)
	goto mO
mP:
	m.StepsLeft = c - 1
	Fn1062(m, hP)
	a = m.M
	c = m.StepsLeft
	goto mQ
bb:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto at
bZ:
	if bh <= 0 {
		goto bb
	}
	rC = bh << 5
	if rC == 0 {
		goto mR
	}
	m.StepsLeft = c - 1
	rD = Fn1061(m, rC)
	a = m.M
	c = m.StepsLeft
	if rD == 0 {
		goto bb
	}
	hT = rD
mS:
	hU = *(*int32)(unsafe.Add(a, uint32(aC)))
	rE = rB << 4
	if rE != 0 {
		goto mT
	}
mU:
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	rF = 0
	if base.B2i32(yw == rF)|base.B2i32(hU == 25542640) == rF {
		goto mV
	}
mW:
	rG = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+8)) = uint8(rG)
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bh << (uint(rG) % 32)
	*(*int32)(unsafe.Add(a, uint32(aC))) = hT
	yx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	yy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rH = yy
	hV = yx
	goto b0
mR:
	hT = 25542640
	goto mS
mT:
	base.MemoryCopy(m, hT, hU, rE)
	goto mU
mV:
	m.StepsLeft = c - 1
	Fn1062(m, hU)
	a = m.M
	c = m.StepsLeft
	goto mW
bX:
	rK = p
	goto bY
bV:
	yA = m.G0
	rL = yA - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	rM = 15
	if d <= rM {
		goto mX
	}
	rO = d - 15
	hW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	hX = cb >> 5
	if cb < 0 {
		goto mY
	}
	rP = hX
mZ:
	if uint32(rP) <= uint32(rO) {
		hY = hX
		aD = rM
		dN = cb
		hZ = hW
		goto bc
	}
	rQ = 14
	yC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cb&2 != 0 {
		goto m0
	}
	rR = yC
m1:
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(rO<<1+rR))))
	if yD&64512 == 56320 {
		goto m2
	}
	rS = 15
m3:
	hY = hX
	aD = rS
	dN = cb
	hZ = hW
bc:
	h0 = d - aD
	if dN < 0 {
		goto m4
	}
	dO = hY
m5:
	if h0 < dO {
		goto m6
	}
	rT = dO
m7:
	rU = 0
	if rU <= h0 {
		goto m8
	}
	h1 = rU
m9:
	h2 = b + 14
	yE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dN&2 != 0 {
		goto na
	}
	rV = yE
nb:
	rW = h1<<1 + rV
	dP = e + 8
	if rW == dP {
		goto ad
	}
	rX = dO - h1
	if aD < rX {
		goto nc
	}
	rY = rX
nd:
	rZ = 0
	if rZ <= aD {
		goto ne
	}
	h3 = rZ
nf:
	if h3 <= 0 {
		goto ad
	}
	r0 = h3 << 1
	if r0 == 0 {
		goto ad
	}
	base.MemoryCopy(m, dP, rW, r0)
ad:
	*(*int32)(unsafe.Add(a, uint32(rL)+12)) = dP
	r1 = 0
	*(*uint16)(unsafe.Add(a, uint32(dP+aD<<1))) = uint16(r1)
	yF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dQ < r1 {
		goto ng
	}
	bi = dQ >> 5
nh:
	r2 = bi - d
	if r2 <= 15 {
		goto ni
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r3 = d + 14
	if uint32(bi) <= uint32(r3) {
		goto nj
	}
	if dQ&2 != 0 {
		goto nk
	}
	r4 = h4
nl:
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(r3<<1+r4))))
	if yH&64512 == 55296 {
		goto nm
	}
	r5 = 15
nn:
	h5 = h4
	bj = r5
bd:
	if d < bi {
		goto no
	}
	r6 = bi
np:
	r7 = 0
	if r7 <= d {
		goto nq
	}
	h6 = r7
nr:
	if dQ&2 != 0 {
		goto ns
	}
	r8 = h5
nt:
	r9 = h6<<1 + r8
	dR = e + 40
	if r9 == dR {
		goto ae
	}
	sa = bi - h6
	if bj < sa {
		goto nu
	}
	sb = sa
nv:
	sc = 0
	if sc <= bj {
		goto nw
	}
	h7 = sc
nx:
	if h7 <= 0 {
		goto ae
	}
	sd = h7 << 1
	if sd == 0 {
		goto ae
	}
	base.MemoryCopy(m, dR, r9, sd)
ae:
	*(*int32)(unsafe.Add(a, uint32(rL)+8)) = dR
	yI = 0
	*(*uint16)(unsafe.Add(a, uint32(dR+bj<<1))) = uint16(yI)
	goto bW
mX:
	rN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	yB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hY = rN >> 5
	aD = d
	dN = rN
	hZ = yB
	goto bc
mY:
	rP = hW
	goto mZ
m0:
	rR = b + rQ
	goto m1
m2:
	rS = rQ
	goto m3
m4:
	dO = hZ
	goto m5
m6:
	rT = h0
	goto m7
m8:
	h1 = rT
	goto m9
na:
	rV = h2
	goto nb
nc:
	rY = aD
	goto nd
ne:
	h3 = rY
	goto nf
ng:
	bi = yF
	goto nh
ni:
	yG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h5 = yG
	bj = r2
	goto bd
nj:
	h5 = h4
	bj = 15
	goto bd
nk:
	r4 = h2
	goto nl
nm:
	r5 = 14
	goto nn
no:
	r6 = d
	goto np
nq:
	h6 = r6
	goto nr
ns:
	r8 = h2
	goto nt
nu:
	sb = bj
	goto nv
nw:
	h7 = sb
	goto nx
be:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto ap
bN:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	se = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if se <= cc {
		goto ny
	}
	sk = aE
	ib = cc
nz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ib + 1
	yO = *(*int32)(unsafe.Add(a, uint32(sk)))
	cd = yO + ib<<4
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = sl
	*(*uint16)(unsafe.Add(a, uint32(cd)+10)) = uint16(sl)
	*(*uint16)(unsafe.Add(a, uint32(cd)+8)) = uint16(gv)
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(cd))) = 9
	goto ap
ny:
	if cc <= 0 {
		goto be
	}
	sf = cc << 5
	if sf == 0 {
		goto nA
	}
	m.StepsLeft = c - 1
	sg = Fn1061(m, sf)
	a = m.M
	c = m.StepsLeft
	if sg == 0 {
		goto be
	}
	h9 = sg
nB:
	ia = *(*int32)(unsafe.Add(a, uint32(aE)))
	sh = se << 4
	if sh != 0 {
		goto nC
	}
nD:
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	si = 0
	if base.B2i32(yL == si)|base.B2i32(ia == 25542640) == si {
		goto nE
	}
nF:
	sj = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+8)) = uint8(sj)
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cc << (uint(sj) % 32)
	*(*int32)(unsafe.Add(a, uint32(aE))) = h9
	yM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	yN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sk = yN
	ib = yM
	goto nz
nA:
	h9 = 25542640
	goto nB
nC:
	base.MemoryCopy(m, h9, ia, sh)
	goto nD
nE:
	m.StepsLeft = c - 1
	Fn1062(m, ia)
	a = m.M
	c = m.StepsLeft
	goto nF
bO:
	br = D
	ck = 1
	goto k
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	d5 = Q
	goto r
bP:
	P = yR
	goto bQ
bR:
	yS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if id&2 != 0 {
		goto nG
	}
	ie = yS
nH:
	Q = k
	R = ic
nI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bk = Q + 1
	if uint32(P) <= uint32(Q) {
		aI = bk
		bp = R
		goto j
	}
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(ie+Q<<1))))
	switch sn - 123 {
	case 0:
		goto nJ
	case 1:
		aI = bk
		bp = R
		goto j
	case 2:
		goto nK
	default:
	}
	if sn != 39 {
		aI = bk
		bp = R
		goto j
	}
	if -1 <= Q {
		goto nL
	}
	ce = 0
nM:
	ig = P - ce
	if ce < P {
		goto nN
	}
	so = P
nO:
	sp = 0
	if sp <= ce {
		goto nP
	}
	ih = sp
nQ:
	sq = P - ih
	if ig < sq {
		goto nR
	}
	sr = sq
nS:
	ss = 0
	if ss <= ig {
		goto nT
	}
	ii = ss
nU:
	if ii <= 0 {
		goto bg
	}
	st = 1
	su = ii << (uint(st) % 32)
	dT = ih << (uint(st) % 32)
nV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yT = int32(*(*uint16)(unsafe.Add(a, uint32(dT+ie))))
	if yT != 39 {
		goto nW
	}
	sx = dT >> 1
	if 0 <= sx {
		goto nX
	}
bg:
	if e != 0 {
		goto nY
	}
nZ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	goto aq
nG:
	ie = b + 14
	goto nH
j:
	if aI < P {
		Q = aI
		R = bp
		goto nI
	}
	goto bS
nX:
	aI = sx + 1
	bp = R
	goto j
nK:
	if 0 < R {
		goto n0
	}
	s1 = Q - k
	if 65536 <= s1 {
		goto n1
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if tv <= ch {
		goto n2
	}
	iJ = ch
	tB = aH
n3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iJ + 1
	zf = *(*int32)(unsafe.Add(a, uint32(tB)))
	ci = zf + iJ<<4
	tC = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = tC
	*(*uint16)(unsafe.Add(a, uint32(ci)+10)) = uint16(tC)
	*(*uint16)(unsafe.Add(a, uint32(ci)+8)) = uint16(s1)
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ci))) = 10
	d5 = Q
	goto r
nJ:
	aI = bk
	bp = R + 1
	goto j
nL:
	ce = bk
	goto nM
nN:
	so = ce
	goto nO
nP:
	ih = so
	goto nQ
nR:
	sr = ig
	goto nS
nT:
	ii = sr
	goto nU
nW:
	sv = 2
	sw = su - sv
	if sw != 0 {
		su = sw
		dT = dT + sv
		goto nV
	}
	goto bg
nY:
	yU = m.G0
	sy = yU - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	sz = 15
	if k <= sz {
		goto n4
	}
	sB = k - 15
	ij = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	ik = cf >> 5
	if cf < 0 {
		goto n5
	}
	sC = ik
n6:
	if uint32(sC) <= uint32(sB) {
		il = ik
		aF = sz
		dU = cf
		im = ij
		goto bh
	}
	sD = 14
	yW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cf&2 != 0 {
		goto n7
	}
	sE = yW
n8:
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(sB<<1+sE))))
	if yX&64512 == 56320 {
		goto n9
	}
	sF = 15
oa:
	il = ik
	aF = sF
	dU = cf
	im = ij
bh:
	in = k - aF
	if dU < 0 {
		goto ob
	}
	dV = il
oc:
	if in < dV {
		goto od
	}
	sG = dV
oe:
	sH = 0
	if sH <= in {
		goto of
	}
	io = sH
og:
	ip = b + 14
	yY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dU&2 != 0 {
		goto oh
	}
	sI = yY
oi:
	sJ = io<<1 + sI
	dW = e + 8
	if sJ == dW {
		goto af
	}
	sK = dV - io
	if aF < sK {
		goto oj
	}
	sL = sK
ok:
	sM = 0
	if sM <= aF {
		goto ol
	}
	iq = sM
om:
	if iq <= 0 {
		goto af
	}
	sN = iq << 1
	if sN == 0 {
		goto af
	}
	base.MemoryCopy(m, dW, sJ, sN)
af:
	*(*int32)(unsafe.Add(a, uint32(sy)+12)) = dW
	sO = 0
	*(*uint16)(unsafe.Add(a, uint32(dW+aF<<1))) = uint16(sO)
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dX < sO {
		goto on
	}
	bl = dX >> 5
oo:
	sP = bl - k
	if sP <= 15 {
		goto op
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+24))
	sQ = D + 15
	if uint32(bl) <= uint32(sQ) {
		goto oq
	}
	if dX&2 != 0 {
		goto or
	}
	sR = ir
os:
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(sQ<<1+sR))))
	if y1&64512 == 55296 {
		goto ot
	}
	sS = 15
ou:
	is = ir
	bm = sS
bi:
	if k < bl {
		goto ov
	}
	sT = bl
ow:
	sU = 0
	if sU <= k {
		goto ox
	}
	it = sU
oy:
	if dX&2 != 0 {
		goto oz
	}
	sV = is
oA:
	sW = it<<1 + sV
	dY = e + 40
	if sW == dY {
		goto ag
	}
	sX = bl - it
	if bm < sX {
		goto oB
	}
	sY = sX
oC:
	sZ = 0
	if sZ <= bm {
		goto oD
	}
	iu = sZ
oE:
	if iu <= 0 {
		goto ag
	}
	s0 = iu << 1
	if s0 == 0 {
		goto ag
	}
	base.MemoryCopy(m, dY, sW, s0)
ag:
	*(*int32)(unsafe.Add(a, uint32(sy)+8)) = dY
	y2 = 0
	*(*uint16)(unsafe.Add(a, uint32(dY+bm<<1))) = uint16(y2)
	goto nZ
n4:
	sA = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	yV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	il = sA >> 5
	aF = k
	dU = sA
	im = yV
	goto bh
n5:
	sC = ij
	goto n6
n7:
	sE = b + sD
	goto n8
n9:
	sF = sD
	goto oa
ob:
	dV = im
	goto oc
od:
	sG = in
	goto oe
of:
	io = sG
	goto og
oh:
	sI = ip
	goto oi
oj:
	sL = aF
	goto ok
ol:
	iq = sL
	goto om
on:
	bl = yZ
	goto oo
op:
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	is = y0
	bm = sP
	goto bi
oq:
	is = ir
	bm = 15
	goto bi
or:
	sR = ip
	goto os
ot:
	sS = 14
	goto ou
ov:
	sT = k
	goto ow
ox:
	it = sT
	goto oy
oz:
	sV = ip
	goto oA
oB:
	sY = bm
	goto oC
oD:
	iu = sY
	goto oE
n0:
	aI = bk
	bp = R - 1
	goto j
n1:
	if e != 0 {
		goto oF
	}
oG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	goto aq
oF:
	y3 = m.G0
	s2 = y3 - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	s3 = 15
	if k <= s3 {
		goto oH
	}
	s5 = k - 15
	iv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	iw = cg >> 5
	if cg < 0 {
		goto oI
	}
	s6 = iw
oJ:
	if uint32(s6) <= uint32(s5) {
		ix = iw
		aG = s3
		dZ = cg
		iy = iv
		goto bj
	}
	s7 = 14
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cg&2 != 0 {
		goto oK
	}
	s8 = y5
oL:
	y6 = int32(*(*uint16)(unsafe.Add(a, uint32(s5<<1+s8))))
	if y6&64512 == 56320 {
		goto oM
	}
	s9 = 15
oN:
	ix = iw
	aG = s9
	dZ = cg
	iy = iv
bj:
	iz = k - aG
	if dZ < 0 {
		goto oO
	}
	d0 = ix
oP:
	if iz < d0 {
		goto oQ
	}
	ta = d0
oR:
	tb = 0
	if tb <= iz {
		goto oS
	}
	iA = tb
oT:
	iB = b + 14
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dZ&2 != 0 {
		goto oU
	}
	tc = y7
oV:
	td = iA<<1 + tc
	d1 = e + 8
	if td == d1 {
		goto ah
	}
	te = d0 - iA
	if aG < te {
		goto oW
	}
	tf = te
oX:
	tg = 0
	if tg <= aG {
		goto oY
	}
	iC = tg
oZ:
	if iC <= 0 {
		goto ah
	}
	th = iC << 1
	if th == 0 {
		goto ah
	}
	base.MemoryCopy(m, d1, td, th)
ah:
	*(*int32)(unsafe.Add(a, uint32(s2)+12)) = d1
	ti = 0
	*(*uint16)(unsafe.Add(a, uint32(d1+aG<<1))) = uint16(ti)
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d2 < ti {
		goto o0
	}
	bn = d2 >> 5
o1:
	tj = bn - k
	if tj <= 15 {
		goto o2
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	tk = D + 15
	if uint32(bn) <= uint32(tk) {
		goto o3
	}
	if d2&2 != 0 {
		goto o4
	}
	tl = iD
o5:
	za = int32(*(*uint16)(unsafe.Add(a, uint32(tk<<1+tl))))
	if za&64512 == 55296 {
		goto o6
	}
	tm = 15
o7:
	iE = iD
	bo = tm
bk:
	if k < bn {
		goto o8
	}
	tn = bn
o9:
	to = 0
	if to <= k {
		goto pa
	}
	iF = to
pb:
	if d2&2 != 0 {
		goto pc
	}
	tp = iE
pd:
	tq = iF<<1 + tp
	d3 = e + 40
	if tq == d3 {
		goto ai
	}
	tr = bn - iF
	if bo < tr {
		goto pe
	}
	ts = tr
pf:
	tt = 0
	if tt <= bo {
		goto pg
	}
	iG = tt
ph:
	if iG <= 0 {
		goto ai
	}
	tu = iG << 1
	if tu == 0 {
		goto ai
	}
	base.MemoryCopy(m, d3, tq, tu)
ai:
	*(*int32)(unsafe.Add(a, uint32(s2)+8)) = d3
	zb = 0
	*(*uint16)(unsafe.Add(a, uint32(d3+bo<<1))) = uint16(zb)
	goto oG
oH:
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ix = s4 >> 5
	aG = k
	dZ = s4
	iy = y4
	goto bj
oI:
	s6 = iv
	goto oJ
oK:
	s8 = b + s7
	goto oL
oM:
	s9 = s7
	goto oN
oO:
	d0 = iy
	goto oP
oQ:
	ta = iz
	goto oR
oS:
	iA = ta
	goto oT
oU:
	tc = iB
	goto oV
oW:
	tf = aG
	goto oX
oY:
	iC = tf
	goto oZ
o0:
	bn = y8
	goto o1
o2:
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iE = y9
	bo = tj
	goto bk
o3:
	iE = iD
	bo = 15
	goto bk
o4:
	tl = iB
	goto o5
o6:
	tm = 14
	goto o7
o8:
	tn = k
	goto o9
pa:
	iF = tn
	goto pb
pc:
	tp = iB
	goto pd
pe:
	ts = bo
	goto pf
pg:
	iG = ts
	goto ph
n2:
	if ch <= 0 {
		goto bf
	}
	tw = ch << 5
	if tw == 0 {
		goto pi
	}
	m.StepsLeft = c - 1
	tx = Fn1061(m, tw)
	a = m.M
	c = m.StepsLeft
	if tx == 0 {
		goto bf
	}
	iH = tx
pj:
	iI = *(*int32)(unsafe.Add(a, uint32(aH)))
	ty = tv << 4
	if ty != 0 {
		goto pk
	}
pl:
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	tz = 0
	if base.B2i32(zc == tz)|base.B2i32(iI == 25542640) == tz {
		goto pm
	}
pn:
	tA = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+8)) = uint8(tA)
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ch << (uint(tA) % 32)
	*(*int32)(unsafe.Add(a, uint32(aH))) = iH
	zd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ze = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iJ = ze
	tB = zd
	goto n3
pi:
	iH = 25542640
	goto pj
pk:
	base.MemoryCopy(m, iH, iI, ty)
	goto pl
pm:
	m.StepsLeft = c - 1
	Fn1062(m, iI)
	a = m.M
	c = m.StepsLeft
	goto pn
bT:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = e + 8
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(iK)
	tD = b + 14
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	tF = tE & 2
	tG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	zg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tH = base.I32_extend16_s(tE)
	if tH < iK {
		goto po
	}
	bq = tH >> 5
pp:
	if 16 <= bq {
		goto pq
	}
	cj = bq
pr:
	tK = bq >> 31 & bq
	if tF != 0 {
		goto ps
	}
	tL = tG
pt:
	tM = tK<<1 + tL
	d4 = e + 40
	if tM == d4 {
		goto aj
	}
	tN = bq - tK
	if cj < tN {
		goto pu
	}
	tO = tN
pv:
	tP = 0
	if tP <= cj {
		goto pw
	}
	iL = tP
px:
	if iL <= 0 {
		goto aj
	}
	tQ = iL << 1
	if tQ == 0 {
		goto aj
	}
	base.MemoryCopy(m, d4, tM, tQ)
aj:
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = d4
	zi = 0
	*(*uint16)(unsafe.Add(a, uint32(d4+cj<<1))) = uint16(zi)
	goto bU
po:
	bq = zg
	goto pp
pq:
	if tF != 0 {
		goto py
	}
	tI = tG
pz:
	zh = int32(*(*uint16)(unsafe.Add(a, uint32(tI)+28)))
	if zh&64512 == 55296 {
		goto pA
	}
	tJ = 15
pB:
	cj = tJ
	goto pr
py:
	tI = tD
	goto pz
pA:
	tJ = 14
	goto pB
ps:
	tL = tD
	goto pt
pu:
	tO = cj
	goto pv
pw:
	iL = tO
	goto px
bl:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto ao
bL:
	if bs <= 0 {
		goto bl
	}
	tS = bs << 5
	if tS == 0 {
		goto pC
	}
	m.StepsLeft = c - 1
	tT = Fn1061(m, tS)
	a = m.M
	c = m.StepsLeft
	if tT == 0 {
		goto bl
	}
	iM = tT
pD:
	iN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	tU = tR << 4
	if tU != 0 {
		goto pE
	}
pF:
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	tV = 0
	if base.B2i32(zm == tV)|base.B2i32(iN == 25542640) == tV {
		goto pG
	}
pH:
	tW = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+8)) = uint8(tW)
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bs << (uint(tW) % 32)
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iM
	zn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	zo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tX = zo
	iO = zn
	goto bM
pC:
	iM = 25542640
	goto pD
pE:
	base.MemoryCopy(m, iM, iN, tU)
	goto pF
pG:
	m.StepsLeft = c - 1
	Fn1062(m, iN)
	a = m.M
	c = m.StepsLeft
	goto pH
bm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	i = iP
	j = h
	goto a
bJ:
	if cm <= 0 {
		goto bm
	}
	t0 = cm << 5
	if t0 == 0 {
		goto pI
	}
	m.StepsLeft = c - 1
	t1 = Fn1061(m, t0)
	a = m.M
	c = m.StepsLeft
	if t1 == 0 {
		goto bm
	}
	iQ = t1
pJ:
	iR = *(*int32)(unsafe.Add(a, uint32(S)))
	t2 = tZ << 4
	if t2 != 0 {
		goto pK
	}
pL:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	t3 = 0
	if base.B2i32(zs == t3)|base.B2i32(iR == 25542640) == t3 {
		goto pM
	}
pN:
	t4 = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(t4)
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cm << (uint(t4) % 32)
	*(*int32)(unsafe.Add(a, uint32(S))) = iQ
	zt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	zu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t5 = zu
	iS = zt
	goto bK
pI:
	iQ = 25542640
	goto pJ
pK:
	base.MemoryCopy(m, iQ, iR, t2)
	goto pL
pM:
	m.StepsLeft = c - 1
	Fn1062(m, iR)
	a = m.M
	c = m.StepsLeft
	goto pN
bn:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	zC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(zC)
	E = bg
	goto g
bH:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t6 <= cn {
		goto pO
	}
	uc = aK
	iW = cn
pP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iW + 1
	zA = *(*int32)(unsafe.Add(a, uint32(uc)))
	iX = zA + iW<<4
	*(*int64)(unsafe.Add(a, uint32(iX)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(iX))) = 3
	goto bI
pO:
	if cn <= 0 {
		goto bn
	}
	t7 = cn << 5
	if t7 == 0 {
		goto pQ
	}
	m.StepsLeft = c - 1
	t8 = Fn1061(m, t7)
	a = m.M
	c = m.StepsLeft
	if t8 == 0 {
		goto bn
	}
	iU = t8
pR:
	iV = *(*int32)(unsafe.Add(a, uint32(aK)))
	t9 = t6 << 4
	if t9 != 0 {
		goto pS
	}
pT:
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	ua = 0
	if base.B2i32(zx == ua)|base.B2i32(iV == 25542640) == ua {
		goto pU
	}
pV:
	ub = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+8)) = uint8(ub)
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cn << (uint(ub) % 32)
	*(*int32)(unsafe.Add(a, uint32(aK))) = iU
	zy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	zz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uc = zz
	iW = zy
	goto pP
pQ:
	iU = 25542640
	goto pR
pS:
	base.MemoryCopy(m, iU, iV, t9)
	goto pT
pU:
	m.StepsLeft = c - 1
	Fn1062(m, iV)
	a = m.M
	c = m.StepsLeft
	goto pV
}
func Fn10302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, fh, af, fi, ce, y, ag, ah, g, aO, fj, aP, o, p, aQ, fk int32
	var aR, d, aS, cf, O, cg, ai, fl, ch, ci, cj, P, aj, c, fm, fn int32
	var fo, fp, fq, fr, fs, ft, aT, ck, aU, aV, fu, cl, cm, fv, cn, ak int32
	var co, aW, cp, cq, aX, cr, cs, fw, aY, aZ, fx, ct, fy, cu, Q, al int32
	var fz, cv, cw, fA, cx, am, cy, a0, cz, cA, cB, cC, a1, cD, fB, fC int32
	var z, a2, R, A, cE, a3, i, a4, q, cF, S, cG, cH, a5, a6, cI int32
	var fD, cJ, cK, fE, fF, a7, cL, fG, T, a8, a9, cM, cN, an, cO, l int32
	var fH, fI, fJ, ba, cP, cQ, bb, f, B, cR, cS, bc, j, n, fK, fL int32
	var fM, fN, fO, fP, fQ, cT, cU, bd, cV, U, cW, ao, fR, cX, cY, cZ int32
	var ap, e, be, V, C, c0, bf, r, fS, c1, c2, c3, fT, c4, bg, W int32
	var bh, c5, c6, fU, c7, fV, c8, bi, s, aq, bj, bk, ar, c9, da, bl int32
	var bm, fW, db, dc, as, dd, de, df, bn, dg, dh, fX, at, D, di, fY int32
	var bo, dj, dk, fZ, dl, bp, E, dm, dn, bq, do, dp, au, dq, dr, ds int32
	var br, dt, f0, bs, f1, t, du, X, dv, dw, bt, bu, dx, f2, dy, dz int32
	var f3, f4, bv, dA, f5, Y, dB, dC, f6, bw, av, dD, dE, bx, dF, dG int32
	var dH, u, f7, dI, F, f8, f9, ga, gb, gc, dJ, h, k, by, gd, ge int32
	var aw, bz, bA, bB, gf, bC, bD, dK, Z, dL, ax, gg, dM, dN, dO, ay int32
	var dP, dQ, gh, gi, dR, dS, dT, gj, dU, bE, aa, bF, dV, dW, gk, dX int32
	var gl, dY, bG, v, az, bH, bI, aA, dZ, d0, bJ, bK, gm, d1, d2, aB int32
	var d3, d4, d5, bL, d6, d7, gn, aC, G, d8, gp, bM, d9, ea, gq, eb int32
	var bN, H, ec, ed, bO, ee, ef, aD, eg, eh, ei, bP, ej, gr, ek, gs int32
	var gt, gu, el, em, en, gv, eo, bQ, ab, bR, ep, eq, gw, er, gx, es int32
	var bS, w, aE, bT, bU, aF, et, eu, bV, bW, gy, ev, ew, aG, ex, ey int32
	var ez, bX, eA, eB, gz, aH, I, eC, gA, bY, eD, eE, gB, eF, bZ, J int32
	var eG, eH, b0, eI, eJ, aI, eK, eL, eM, b1, eN, gC, gD, eO, eP, eQ int32
	var gE, eR, b2, ac, b3, eS, eT, gF, eU, gG, eV, b4, x, aJ, b5, b6 int32
	var aK, eW, eX, b7, b8, gH, eY, eZ, aL, e0, e1, e2, b9, e3, e4, gI int32
	var aM, K, e5, gJ, ca, e6, e7, gK, e8, cb, L, e9, fa, cc, fb, fc int32
	var aN, fd, fe, ff, cd, fg, gL, ad, N int32
	_ = fm
	ae = 0
	fh = m.G0
	af = fh - 16
	m.G0 = af
	fi = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ae < fi {
		N = ae
		goto f
	}
	ce = 3
	y = l0 + 8
	ag = l0 + 14
	ah = l2
	g = ae
	aO = ae
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aP&2 != 0 {
		goto R
	}
	o = fj
S:
	if aP&17 != 0 {
		goto T
	}
	p = o
U:
	aQ = p + ah<<1
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = base.I32_extend16_s(aP)
	if aR < 0 {
		goto V
	}
	d = aR >> 5
W:
	aS = d - ah
	if aS <= 0 {
		P = aQ
		goto i
	}
	cf = 1
	O = aQ
	cg = aS + cf
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if uint32(ai) <= 255 {
		goto Y
	}
	ch = 65535
	if base.B2i32(uint32((ai-8234)&ch) < 65508)|base.B2i32(uint32((ai-8208)&ch) < 24) != 0 {
		P = O
		goto i
	}
Z:
	ci = 1
	cj = cg - ci
	if ci < cj {
		O = O + 2
		cg = cj
		goto X
	}
	P = aQ + aS<<(uint(cf)%32)
i:
	aj = P - p
	c = aj >> 1
	if c != d {
		goto aa
	}
	if 0 < l3 {
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if fq != 0 {
		aT = d
		goto j
	}
d:
	if l4 != 0 {
		goto ab
	}
y:
	ad = 65799
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ad
	N = 0
f:
	m.G0 = af + 16
	m.StepsLeft = b
	return N
ac:
	if l4 != 0 {
		goto ad
	}
ae:
	ad = 8
	goto g
R:
	o = ag
	goto S
T:
	p = 0
	goto U
V:
	d = fk
	goto W
Y:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[74]))))
	if fl&4 != 0 {
		goto Z
	}
	P = O
	goto i
z:
	switch l1 - ce {
	case 0, 2:
		goto af
	default:
	}
A:
	a9 = d - c
	if a9 <= 0 {
		bb = P
		goto B
	}
	cM = aj + p
	cN = 1
	an = cM
	cO = a9 + cN
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if uint32(l) <= 255 {
		goto ah
	}
	if uint32(l) < 8206 {
		goto C
	}
	if uint32(l) <= 12336 {
		goto ai
	}
	if 264 < uint32((l+706)&65535) {
		goto C
	}
	ba = base.B2i32(uint32((l+443)&65535) < 65275)
D:
	if ba != 0 {
		bb = an
		goto B
	}
C:
	cP = 1
	cQ = cO - cP
	if cP < cQ {
		an = an + 2
		cO = cQ
		goto ag
	}
	bb = cM + a9<<(uint(cN)%32)
B:
	f = (bb - p) >> 1
	if f == c {
		goto d
	}
	B = f - c
	if base.B2i32(B == 6)&(base.B2i32(l1 == ce)|base.B2i32(l1 == 5)) != 0 {
		goto aj
	}
	if 65536 <= B {
		goto E
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	du = *(*int32)(unsafe.Add(a, uint32(t)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if du <= X {
		goto ak
	}
	bv = X
	dA = t
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bv + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	Y = f5 + bv<<4
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dB
	*(*uint16)(unsafe.Add(a, uint32(Y)+10)) = uint16(dB)
	*(*uint16)(unsafe.Add(a, uint32(Y)+8)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = 11
am:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if dC&1 != 0 {
		h = f
		k = g
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = base.I32_extend16_s(dC)
	if bw < 0 {
		goto an
	}
	av = bw >> 5
ao:
	if c < av {
		goto ap
	}
	dD = av
aq:
	dE = 0
	if dE <= c {
		goto ar
	}
	bx = dE
as:
	dF = av - bx
	if B < dF {
		goto at
	}
	dG = dF
au:
	dH = 0
	if dH <= B {
		goto av
	}
	u = dH
aw:
	if u <= 0 {
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bw&2 != 0 {
		goto ax
	}
	dI = f7
ay:
	F = bx<<1 + dI
	if F == 25897962 {
		goto e
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if f8 != 111 {
		h = f
		k = g
		goto b
	}
	if uint32(u) < 2 {
		goto e
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if f9 != 116 {
		h = f
		k = g
		goto b
	}
	if u == 2 {
		goto e
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if ga != 104 {
		h = f
		k = g
		goto b
	}
	if uint32(u) < 4 {
		goto e
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if gb != 101 {
		h = f
		k = g
		goto b
	}
	if u == 4 {
		goto e
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	if gc != 114 {
		h = f
		k = g
		goto b
	}
e:
	if u == 5 {
		goto az
	}
	dJ = g
aA:
	h = f
	k = dJ
b:
	by = 0
	gd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if by < gd {
		N = by
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aw&2 != 0 {
		goto aB
	}
	bz = ge
aC:
	if aw&17 != 0 {
		goto aD
	}
	bA = bz
aE:
	bB = bA + h<<1
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw < 0 {
		goto aF
	}
	bC = aw >> 5
aG:
	bD = bC - h
	if bD <= 0 {
		ay = bB
		goto k
	}
	dK = 1
	Z = bB
	dL = bD + dK
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if uint32(ax) <= 255 {
		goto aI
	}
	dM = 65535
	if base.B2i32(uint32((ax-8234)&dM) < 65508)|base.B2i32(uint32((ax-8208)&dM) < 24) != 0 {
		ay = Z
		goto k
	}
aJ:
	dN = 1
	dO = dL - dN
	if dN < dO {
		Z = Z + 2
		dL = dO
		goto aH
	}
	ay = bB + bD<<(uint(dK)%32)
k:
	dP = ay - bA
	dQ = dP >> 1
	if uint32(dQ) < uint32(bC) {
		goto aK
	}
aL:
	if l4 != 0 {
		goto aM
	}
aN:
	goto y
j:
	if g&255 != 0 {
		N = aT
		goto f
	}
	ck = 65807
	if l4 == 0 {
		ad = ck
		goto g
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aU
	aV = l4 + 8
	fu = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if cl&2 != 0 {
		goto aO
	}
	cm = fu
aP:
	fv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cn = base.I32_extend16_s(cl)
	if cn < 0 {
		goto aQ
	}
	ak = cn >> 5
aR:
	co = 0
	if ak <= co {
		goto aS
	}
	aW = co
aT:
	cp = cm + aW<<1
	if aV == cp {
		goto l
	}
	cq = ak - aW
	if aU < cq {
		goto aU
	}
	aX = cq
aV:
	if aX <= 0 {
		goto l
	}
	cr = aX << 1
	if cr == 0 {
		goto l
	}
	base.MemoryCopy(m, aV, cp, cr)
l:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aV
	cs = 0
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(cs)
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aY < cs {
		goto aW
	}
	aZ = aY >> 5
aX:
	if 16 <= aZ {
		goto aY
	}
	Q = aZ
aZ:
	al = l4 + 40
	fz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if cv&2 != 0 {
		goto a0
	}
	cw = fz
a1:
	fA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = base.I32_extend16_s(cv)
	if cx < 0 {
		goto a2
	}
	am = cx >> 5
a3:
	cy = 0
	if am <= cy {
		goto a4
	}
	a0 = cy
a5:
	cz = cw + a0<<1
	if al == cz {
		goto m
	}
	cA = am - a0
	if Q < cA {
		goto a6
	}
	cB = cA
a7:
	cC = 0
	if cC <= Q {
		goto a8
	}
	a1 = cC
a9:
	if a1 <= 0 {
		goto m
	}
	cD = a1 << 1
	if cD == 0 {
		goto m
	}
	base.MemoryCopy(m, al, cz, cD)
m:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = al
	fB = 0
	*(*uint16)(unsafe.Add(a, uint32(al+Q<<1))) = uint16(fB)
	ad = ck
	goto g
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft != 0 {
		goto d
	}
	aT = c
	goto j
aa:
	fm = base.B2i32(uint32(d) <= uint32(c))
	if uint32(d) <= uint32(c) {
		goto z
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(aj+o))))
	if fn != 125 {
		goto z
	}
	if l3 <= 0 {
		goto ba
	}
	aT = c
	goto j
aO:
	cm = l0 + 14
	goto aP
aQ:
	ak = fv
	goto aR
aS:
	aW = ak
	goto aT
aU:
	aX = aU
	goto aV
aW:
	aZ = fw
	goto aX
aY:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY&2 != 0 {
		goto bb
	}
	ct = fx
bc:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+28)))
	if fy&64512 == 55296 {
		goto bd
	}
	cu = 15
be:
	Q = cu
	goto aZ
bb:
	ct = ag
	goto bc
bd:
	cu = 14
	goto be
a0:
	cw = l0 + 14
	goto a1
a2:
	am = fA
	goto a3
a4:
	a0 = am
	goto a5
a6:
	cB = Q
	goto a7
a8:
	a1 = cB
	goto a9
E:
	goto ac
F:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto am
G:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	m.StepsLeft = b - 1
	Fn10303(m, l0, z, i, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	h = i
	k = g
	goto b
af:
	if uint32(d) <= uint32(c) {
		goto A
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(aj+o))))
	if fC != 61 {
		goto A
	}
	z = c + 1
	if base.B2i32(d <= z)|base.B2i32(uint32(d) <= uint32(z)) != 0 {
		i = z
		goto h
	}
	a2 = o + c<<1 + 2
	R = z
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if uint32(A) <= 47 {
		goto bg
	}
	if base.B2i32(A == 69)|base.B2i32(uint32(A) < 58)|base.B2i32(A == 8734) != 0 {
		goto H
	}
	if A != 101 {
		i = R
		goto h
	}
H:
	a3 = R + 1
	if base.B2i32(a3 < d)&base.B2i32(uint32(a3) < uint32(d)) != 0 {
		a2 = a2 + 2
		R = a3
		goto bf
	}
	i = d
h:
	a4 = i - c
	if a4 == 1 {
		goto d
	}
	if 65536 <= a4 {
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cF <= S {
		goto bh
	}
	a7 = S
	cL = q
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a7 + 1
	fG = *(*int32)(unsafe.Add(a, uint32(cL)))
	T = fG + a7<<4
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a8
	*(*uint16)(unsafe.Add(a, uint32(T)+10)) = uint16(a8)
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(T))) = 11
	m.StepsLeft = b - 1
	Fn10303(m, l0, z, i, a8, l4, l5)
	a = m.M
	b = m.StepsLeft
	h = i
	k = g
	goto b
bg:
	cE = A - 43
	if 3 < uint32(cE) {
		i = R
		goto h
	}
	if cE != 1 {
		goto H
	}
	i = R
	goto h
bh:
	if S <= 0 {
		goto G
	}
	cG = S << 5
	if cG == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	cH = Fn1061(m, cG)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto G
	}
	a5 = cH
bk:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	cI = cF << 4
	if cI != 0 {
		goto bl
	}
bm:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	cJ = 0
	if base.B2i32(fD == cJ)|base.B2i32(a6 == 25542640) == cJ {
		goto bn
	}
bo:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S << (uint(cK) % 32)
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a7 = fF
	cL = fE
	goto bi
bj:
	a5 = 25542640
	goto bk
bl:
	base.MemoryCopy(m, a5, a6, cI)
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto bo
ah:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[74]))))
	ba = fH & 1
	goto D
ai:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+-8192)>>5))+uint32(_consts[75]))))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI<<2)+uint32(_consts[76])))
	ba = int32(uint32(fJ)>>(uint(l)%32)) & 1
	goto D
aj:
	if aR&1|base.B2i32(d <= f) != 0 {
		goto a
	}
	if c < d {
		goto bp
	}
	cR = d
bq:
	cS = 0
	if cS <= c {
		goto br
	}
	bc = cS
bs:
	j = d - bc
	if j <= 0 {
		goto c
	}
	n = o + bc<<1
	if n == 25897948 {
		goto c
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if fK != 111 {
		goto a
	}
	if uint32(j) < 2 {
		goto c
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if fL != 102 {
		goto a
	}
	if j == 2 {
		goto c
	}
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if fM != 102 {
		goto a
	}
	if uint32(j) < 4 {
		goto c
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if fN != 115 {
		goto a
	}
	if j == 4 {
		goto c
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	if fO != 101 {
		goto a
	}
	if uint32(j) < 6 {
		goto c
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(n)+10)))
	if fP != 116 {
		goto a
	}
	if j == 6 {
		goto c
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(n)+12)))
	if fQ != 58 {
		goto a
	}
	if !(6 < j) {
		goto a
	}
bt:
	if aO != 0 {
		goto d
	}
	cT = 1
	cU = f + cT
	bd = p + cU<<(uint(cT)%32)
	cV = d - cU
	if cV <= 0 {
		ap = bd
		goto n
	}
	U = bd
	cW = d - f
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if uint32(ao) <= 255 {
		goto bv
	}
	cX = 65535
	if base.B2i32(uint32((ao-8234)&cX) < 65508)|base.B2i32(uint32((ao-8208)&cX) < 24) != 0 {
		ap = U
		goto n
	}
bw:
	cY = 1
	cZ = cW - cY
	if cY < cZ {
		U = U + 2
		cW = cZ
		goto bu
	}
	ap = bd + cV<<1
n:
	e = (ap - p) >> 1
	if base.B2i32(d <= e)|base.B2i32(uint32(d) <= uint32(e)) != 0 {
		goto d
	}
	be = o + e<<1
	V = e
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if uint32(C) <= 47 {
		goto by
	}
	if base.B2i32(C == 69)|base.B2i32(uint32(C) < 58)|base.B2i32(C == 8734) != 0 {
		goto I
	}
	if C != 101 {
		r = V
		goto o
	}
I:
	bf = V + 1
	if base.B2i32(bf < d)&base.B2i32(uint32(bf) < uint32(d)) != 0 {
		be = be + 2
		V = bf
		goto bx
	}
	r = d
o:
	if r == e {
		goto d
	}
	if 65536 <= r-e {
		goto bz
	}
	bs = 0
	m.StepsLeft = b - 1
	Fn10303(m, l0, e, r, bs, l4, l5)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f1 <= bs {
		ah = r
		aO = 1
		goto x
	}
	N = bs
	goto f
c:
	if j < 7 {
		goto a
	}
	goto bt
bp:
	cR = c
	goto bq
br:
	bc = cR
	goto bs
bv:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[74]))))
	if fR&4 != 0 {
		goto bw
	}
	ap = U
	goto n
by:
	c0 = C - 43
	if 3 < uint32(c0) {
		r = V
		goto o
	}
	if c0 != 1 {
		goto I
	}
	r = V
	goto o
bz:
	if l4 != 0 {
		goto bA
	}
bB:
	ad = 8
	goto g
bA:
	fS = m.G0
	c1 = fS - 16
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = e
	c2 = 15
	if e <= c2 {
		goto bC
	}
	c4 = e - 15
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	bh = W >> 5
	if W < 0 {
		goto bD
	}
	c5 = bh
bE:
	if uint32(c5) <= uint32(c4) {
		bi = bh
		s = c2
		aq = W
		bj = bg
		goto J
	}
	c6 = 14
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W&2 != 0 {
		goto bF
	}
	c7 = fU
bG:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<1+c7))))
	if fV&64512 == 56320 {
		goto bH
	}
	c8 = 15
bI:
	bi = bh
	s = c8
	aq = W
	bj = bg
J:
	bk = e - s
	if aq < 0 {
		goto bJ
	}
	ar = bi
bK:
	if bk < ar {
		goto bL
	}
	c9 = ar
bM:
	da = 0
	if da <= bk {
		goto bN
	}
	bl = da
bO:
	bm = l0 + 14
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq&2 != 0 {
		goto bP
	}
	db = fW
bQ:
	dc = bl<<1 + db
	as = l4 + 8
	if dc == as {
		goto p
	}
	dd = ar - bl
	if s < dd {
		goto bR
	}
	de = dd
bS:
	df = 0
	if df <= s {
		goto bT
	}
	bn = df
bU:
	if bn <= 0 {
		goto p
	}
	dg = bn << 1
	if dg == 0 {
		goto p
	}
	base.MemoryCopy(m, as, dc, dg)
p:
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = as
	dh = 0
	*(*uint16)(unsafe.Add(a, uint32(as+s<<1))) = uint16(dh)
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if at < dh {
		goto bV
	}
	D = at >> 5
bW:
	di = D - e
	if di <= 15 {
		goto bX
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dj = e + 14
	if uint32(D) <= uint32(dj) {
		goto bY
	}
	if at&2 != 0 {
		goto bZ
	}
	dk = bo
b0:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(dj<<1+dk))))
	if fZ&64512 == 55296 {
		goto b1
	}
	dl = 15
b2:
	bp = bo
	E = dl
K:
	if e < D {
		goto b3
	}
	dm = D
b4:
	dn = 0
	if dn <= e {
		goto b5
	}
	bq = dn
b6:
	if at&2 != 0 {
		goto b7
	}
	do = bp
b8:
	dp = bq<<1 + do
	au = l4 + 40
	if dp == au {
		goto q
	}
	dq = D - bq
	if E < dq {
		goto b9
	}
	dr = dq
ca:
	ds = 0
	if ds <= E {
		goto cb
	}
	br = ds
cc:
	if br <= 0 {
		goto q
	}
	dt = br << 1
	if dt == 0 {
		goto q
	}
	base.MemoryCopy(m, au, dp, dt)
q:
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = au
	f0 = 0
	*(*uint16)(unsafe.Add(a, uint32(au+E<<1))) = uint16(f0)
	goto bB
bC:
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = c3 >> 5
	s = e
	aq = c3
	bj = fT
	goto J
bD:
	c5 = bg
	goto bE
bF:
	c7 = l0 + c6
	goto bG
bH:
	c8 = c6
	goto bI
bJ:
	ar = bj
	goto bK
bL:
	c9 = bk
	goto bM
bN:
	bl = c9
	goto bO
bP:
	db = bm
	goto bQ
bR:
	de = s
	goto bS
bT:
	bn = de
	goto bU
bV:
	D = fX
	goto bW
bX:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bp = fY
	E = di
	goto K
bY:
	bp = bo
	E = 15
	goto K
bZ:
	dk = bm
	goto b0
b1:
	dl = 14
	goto b2
b3:
	dm = e
	goto b4
b5:
	bq = dm
	goto b6
b7:
	do = bm
	goto b8
b9:
	dr = E
	goto ca
cb:
	br = dr
	goto cc
ak:
	if X <= 0 {
		goto F
	}
	dv = X << 5
	if dv == 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	dw = Fn1061(m, dv)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		goto F
	}
	bt = dw
ce:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	dx = du << 4
	if dx != 0 {
		goto cf
	}
cg:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	dy = 0
	if base.B2i32(f2 == dy)|base.B2i32(bu == 25542640) == dy {
		goto ch
	}
ci:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X << (uint(dz) % 32)
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bv = f4
	dA = f3
	goto al
cd:
	bt = 25542640
	goto ce
cf:
	base.MemoryCopy(m, bt, bu, dx)
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	goto ci
an:
	av = f6
	goto ao
ap:
	dD = c
	goto aq
ar:
	bx = dD
	goto as
at:
	dG = B
	goto au
av:
	u = dG
	goto aw
ax:
	dI = ag
	goto ay
az:
	dJ = 1
	goto aA
aB:
	bz = ag
	goto aC
aD:
	bA = 0
	goto aE
aF:
	bC = gf
	goto aG
aI:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[74]))))
	if gg&4 != 0 {
		goto aJ
	}
	ay = Z
	goto k
cj:
	ek = 1
	m.StepsLeft = b - 1
	gs = Fn10295(m, l0, dQ, ek, l3+1, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	gt = *(*int32)(unsafe.Add(a, uint32(l5)))
	if gt <= 0 {
		ah = gs
		g = k
		aO = ek
		goto x
	}
	N = by
	goto f
aK:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(dP+bz))))
	if gh == 123 {
		goto cj
	}
	goto aL
aM:
	gi = m.G0
	dR = gi - 16
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	dS = 15
	if c <= dS {
		goto ck
	}
	dU = c - 15
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	bF = aa >> 5
	if aa < 0 {
		goto cl
	}
	dV = bF
cm:
	if uint32(dV) <= uint32(dU) {
		bG = bF
		v = dS
		az = aa
		bH = bE
		goto L
	}
	dW = 14
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa&2 != 0 {
		goto cn
	}
	dX = gk
co:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1+dX))))
	if gl&64512 == 56320 {
		goto cp
	}
	dY = 15
cq:
	bG = bF
	v = dY
	az = aa
	bH = bE
L:
	bI = c - v
	if az < 0 {
		goto cr
	}
	aA = bG
cs:
	if bI < aA {
		goto ct
	}
	dZ = aA
cu:
	d0 = 0
	if d0 <= bI {
		goto cv
	}
	bJ = d0
cw:
	bK = l0 + 14
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az&2 != 0 {
		goto cx
	}
	d1 = gm
cy:
	d2 = bJ<<1 + d1
	aB = l4 + 8
	if d2 == aB {
		goto r
	}
	d3 = aA - bJ
	if v < d3 {
		goto cz
	}
	d4 = d3
cA:
	d5 = 0
	if d5 <= v {
		goto cB
	}
	bL = d5
cC:
	if bL <= 0 {
		goto r
	}
	d6 = bL << 1
	if d6 == 0 {
		goto r
	}
	base.MemoryCopy(m, aB, d2, d6)
r:
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = aB
	d7 = 0
	*(*uint16)(unsafe.Add(a, uint32(aB+v<<1))) = uint16(d7)
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aC < d7 {
		goto cD
	}
	G = aC >> 5
cE:
	d8 = G - c
	if d8 <= 15 {
		goto cF
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d9 = c + 14
	if uint32(G) <= uint32(d9) {
		goto cG
	}
	if aC&2 != 0 {
		goto cH
	}
	ea = bM
cI:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1+ea))))
	if gq&64512 == 55296 {
		goto cJ
	}
	eb = 15
cK:
	bN = bM
	H = eb
M:
	if c < G {
		goto cL
	}
	ec = G
cM:
	ed = 0
	if ed <= c {
		goto cN
	}
	bO = ed
cO:
	if aC&2 != 0 {
		goto cP
	}
	ee = bN
cQ:
	ef = bO<<1 + ee
	aD = l4 + 40
	if ef == aD {
		goto s
	}
	eg = G - bO
	if H < eg {
		goto cR
	}
	eh = eg
cS:
	ei = 0
	if ei <= H {
		goto cT
	}
	bP = ei
cU:
	if bP <= 0 {
		goto s
	}
	ej = bP << 1
	if ej == 0 {
		goto s
	}
	base.MemoryCopy(m, aD, ef, ej)
s:
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = aD
	gr = 0
	*(*uint16)(unsafe.Add(a, uint32(aD+H<<1))) = uint16(gr)
	goto aN
ck:
	dT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = dT >> 5
	v = c
	az = dT
	bH = gj
	goto L
cl:
	dV = bE
	goto cm
cn:
	dX = l0 + dW
	goto co
cp:
	dY = dW
	goto cq
cr:
	aA = bH
	goto cs
ct:
	dZ = bI
	goto cu
cv:
	bJ = dZ
	goto cw
cx:
	d1 = bK
	goto cy
cz:
	d4 = v
	goto cA
cB:
	bL = d4
	goto cC
cD:
	G = gn
	goto cE
cF:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bN = gp
	H = d8
	goto M
cG:
	bN = bM
	H = 15
	goto M
cH:
	ea = bK
	goto cI
cJ:
	eb = 14
	goto cK
cL:
	ec = c
	goto cM
cN:
	bO = ec
	goto cO
cP:
	ee = bK
	goto cQ
cR:
	eh = H
	goto cS
cT:
	bP = eh
	goto cU
ad:
	gu = m.G0
	el = gu - 16
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	em = 15
	if c <= em {
		goto cV
	}
	eo = c - 15
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	bR = ab >> 5
	if ab < 0 {
		goto cW
	}
	ep = bR
cX:
	if uint32(ep) <= uint32(eo) {
		bS = bR
		w = em
		aE = ab
		bT = bQ
		goto N
	}
	eq = 14
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab&2 != 0 {
		goto cY
	}
	er = gw
cZ:
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(eo<<1+er))))
	if gx&64512 == 56320 {
		goto c0
	}
	es = 15
c1:
	bS = bR
	w = es
	aE = ab
	bT = bQ
N:
	bU = c - w
	if aE < 0 {
		goto c2
	}
	aF = bS
c3:
	if bU < aF {
		goto c4
	}
	et = aF
c5:
	eu = 0
	if eu <= bU {
		goto c6
	}
	bV = eu
c7:
	bW = l0 + 14
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE&2 != 0 {
		goto c8
	}
	ev = gy
c9:
	ew = bV<<1 + ev
	aG = l4 + 8
	if ew == aG {
		goto t
	}
	ex = aF - bV
	if w < ex {
		goto da
	}
	ey = ex
db:
	ez = 0
	if ez <= w {
		goto dc
	}
	bX = ez
dd:
	if bX <= 0 {
		goto t
	}
	eA = bX << 1
	if eA == 0 {
		goto t
	}
	base.MemoryCopy(m, aG, ew, eA)
t:
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = aG
	eB = 0
	*(*uint16)(unsafe.Add(a, uint32(aG+w<<1))) = uint16(eB)
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aH < eB {
		goto de
	}
	I = aH >> 5
df:
	eC = I - c
	if eC <= 15 {
		goto dg
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eD = c + 14
	if uint32(I) <= uint32(eD) {
		goto dh
	}
	if aH&2 != 0 {
		goto di
	}
	eE = bY
dj:
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(eD<<1+eE))))
	if gB&64512 == 55296 {
		goto dk
	}
	eF = 15
dl:
	bZ = bY
	J = eF
O:
	if c < I {
		goto dm
	}
	eG = I
dn:
	eH = 0
	if eH <= c {
		goto do
	}
	b0 = eH
dp:
	if aH&2 != 0 {
		goto dq
	}
	eI = bZ
dr:
	eJ = b0<<1 + eI
	aI = l4 + 40
	if eJ == aI {
		goto u
	}
	eK = I - b0
	if J < eK {
		goto ds
	}
	eL = eK
dt:
	eM = 0
	if eM <= J {
		goto du
	}
	b1 = eM
dv:
	if b1 <= 0 {
		goto u
	}
	eN = b1 << 1
	if eN == 0 {
		goto u
	}
	base.MemoryCopy(m, aI, eJ, eN)
u:
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = aI
	gC = 0
	*(*uint16)(unsafe.Add(a, uint32(aI+J<<1))) = uint16(gC)
	goto ae
cV:
	en = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = en >> 5
	w = c
	aE = en
	bT = gv
	goto N
cW:
	ep = bQ
	goto cX
cY:
	er = l0 + eq
	goto cZ
c0:
	es = eq
	goto c1
c2:
	aF = bT
	goto c3
c4:
	et = bU
	goto c5
c6:
	bV = et
	goto c7
c8:
	ev = bW
	goto c9
da:
	ey = w
	goto db
dc:
	bX = ey
	goto dd
de:
	I = gz
	goto df
dg:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bZ = gA
	J = eC
	goto O
dh:
	bZ = bY
	J = 15
	goto O
di:
	eE = bW
	goto dj
dk:
	eF = 14
	goto dl
dm:
	eG = c
	goto dn
do:
	b0 = eG
	goto dp
dq:
	eI = bW
	goto dr
ds:
	eL = J
	goto dt
du:
	b1 = eL
	goto dv
ab:
	gD = m.G0
	eO = gD - 16
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l2
	eP = 15
	if l2 <= eP {
		goto dw
	}
	eR = l2 - 15
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	b3 = ac >> 5
	if ac < 0 {
		goto dx
	}
	eS = b3
dy:
	if uint32(eS) <= uint32(eR) {
		b4 = b3
		x = eP
		aJ = ac
		b5 = b2
		goto P
	}
	eT = 14
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac&2 != 0 {
		goto dz
	}
	eU = gF
dA:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(eR<<1+eU))))
	if gG&64512 == 56320 {
		goto dB
	}
	eV = 15
dC:
	b4 = b3
	x = eV
	aJ = ac
	b5 = b2
P:
	b6 = l2 - x
	if aJ < 0 {
		goto dD
	}
	aK = b4
dE:
	if b6 < aK {
		goto dF
	}
	eW = aK
dG:
	eX = 0
	if eX <= b6 {
		goto dH
	}
	b7 = eX
dI:
	b8 = l0 + 14
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aJ&2 != 0 {
		goto dJ
	}
	eY = gH
dK:
	eZ = b7<<1 + eY
	aL = l4 + 8
	if eZ == aL {
		goto v
	}
	e0 = aK - b7
	if x < e0 {
		goto dL
	}
	e1 = e0
dM:
	e2 = 0
	if e2 <= x {
		goto dN
	}
	b9 = e2
dO:
	if b9 <= 0 {
		goto v
	}
	e3 = b9 << 1
	if e3 == 0 {
		goto v
	}
	base.MemoryCopy(m, aL, eZ, e3)
v:
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = aL
	e4 = 0
	*(*uint16)(unsafe.Add(a, uint32(aL+x<<1))) = uint16(e4)
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aM < e4 {
		goto dP
	}
	K = aM >> 5
dQ:
	e5 = K - l2
	if e5 <= 15 {
		goto dR
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e6 = l2 + 14
	if uint32(K) <= uint32(e6) {
		goto dS
	}
	if aM&2 != 0 {
		goto dT
	}
	e7 = ca
dU:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(e6<<1+e7))))
	if gK&64512 == 55296 {
		goto dV
	}
	e8 = 15
dW:
	cb = ca
	L = e8
Q:
	if l2 < K {
		goto dX
	}
	e9 = K
dY:
	fa = 0
	if fa <= l2 {
		goto dZ
	}
	cc = fa
d0:
	if aM&2 != 0 {
		goto d1
	}
	fb = cb
d2:
	fc = cc<<1 + fb
	aN = l4 + 40
	if fc == aN {
		goto w
	}
	fd = K - cc
	if L < fd {
		goto d3
	}
	fe = fd
d4:
	ff = 0
	if ff <= L {
		goto d5
	}
	cd = ff
d6:
	if cd <= 0 {
		goto w
	}
	fg = cd << 1
	if fg == 0 {
		goto w
	}
	base.MemoryCopy(m, aN, fc, fg)
w:
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = aN
	gL = 0
	*(*uint16)(unsafe.Add(a, uint32(aN+L<<1))) = uint16(gL)
	goto y
dw:
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = eQ >> 5
	x = l2
	aJ = eQ
	b5 = gE
	goto P
dx:
	eS = b2
	goto dy
dz:
	eU = l0 + eT
	goto dA
dB:
	eV = eT
	goto dC
dD:
	aK = b5
	goto dE
dF:
	eW = b6
	goto dG
dH:
	b7 = eW
	goto dI
dJ:
	eY = b8
	goto dK
dL:
	e1 = x
	goto dM
dN:
	b9 = e1
	goto dO
dP:
	K = gI
	goto dQ
dR:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cb = gJ
	L = e5
	goto Q
dS:
	cb = ca
	L = 15
	goto Q
dT:
	e7 = b8
	goto dU
dV:
	e8 = 14
	goto dW
dX:
	e9 = l2
	goto dY
dZ:
	cc = e9
	goto d0
d1:
	fb = b8
	goto d2
d3:
	fe = L
	goto d4
d5:
	cd = fe
	goto d6
}
