//go:build !arm64 && !amd64

package p16

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p15"
	"sync/atomic"
	"unsafe"
)

func Fn1036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e int32
	b = l0
	if uint32(b) <= 2 {
		d = m.G1
		c = d + 52
		if l1 != 0 {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = e
		} else {
		}
		*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(b)
	} else {
	}
	return
}
func Fn1072(m *base.Module, l0 int32, l1 int32) int32 {
	var q uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fm, cl, kE, xl, bC, xm, xn, c, xo, kF, xp, cm, xq, fn, kG, kH int32
	var kI, xr, kJ, xs, xt, cn, fo, kK, kL, kM, xu, kN, xv, xw, co, fp int32
	var kO, kP, kQ, xx, kR, xy, fq, dp, cp, xz, kS, cq, a7, xA, fr, cr int32
	var fs, xB, kT, xC, W, kU, dq, a8, xD, ft, cs, fu, xE, kV, xF, X int32
	var kW, bl, fv, xG, bD, a9, kX, xH, fw, ct, fx, xI, kY, xJ, Y, kZ int32
	var R, k0, k1, xK, xL, D, d, fy, xM, bE, ba, k2, xN, fz, cu, fA int32
	var xO, k3, xP, Z, k4, fB, xQ, k5, bm, i, xR, dr, xS, k6, xT, K int32
	var xU, bn, bb, xV, xW, xX, xY, xZ, x0, k7, x1, aL, k8, fC, x2, k9 int32
	var la, lb, x3, fD, bo, x4, x5, cv, x6, x7, bp, bc, x8, x9, ya, yb int32
	var yc, yd, lc, ye, aM, ld, fE, yf, le, lf, lg, yg, fF, bq, yh, yi int32
	var cw, cx, ds, lh, li, lj, fG, yj, o, cy, yk, lk, yl, ll, ym, lm int32
	var yn, cz, ln, yo, lo, yp, lp, yq, yr, ys, lq, fH, dt, fI, lr, ls int32
	var lt, yt, lu, lv, lw, lx, ly, fJ, lz, lA, lB, lC, yu, lD, fK, lE int32
	var lF, lG, aE, yv, fL, G, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, yw, du, yx, lX, yy, yz, dv, yA, lY, yB int32
	var bF, yC, lZ, yD, cA, yE, fM, l2, l3, l4, yF, l5, yG, yH, fN, l6 int32
	var l7, l8, yI, l9, yJ, yK, fO, ma, mb, mc, yL, md, yM, fP, yN, me int32
	var yO, cB, yP, fQ, mf, mg, mh, yQ, mi, yR, yS, fR, mj, mk, ml, yT int32
	var mm, yU, yV, fS, mn, mo, mp, yW, mq, yX, fT, yY, mr, yZ, cC, y0 int32
	var fU, ms, mt, mu, y1, mv, y2, y3, fV, mw, mx, my, y4, mz, y5, y6 int32
	var fW, mA, mB, mC, y7, mD, y8, fX, S, y9, bG, za, bH, zb, bI, dw int32
	var zc, mE, zd, mF, dx, ze, mG, bd, fY, mH, mI, j, zf, zg, mJ, mK int32
	var mL, zh, zi, zj, mM, zk, mN, zl, zm, zn, mO, mP, mQ, mR, aF, mS int32
	var zo, zp, zq, bJ, zr, dy, zs, mT, zt, bK, zu, mU, mV, fZ, H, aa int32
	var mW, bL, zv, bM, mX, zw, zx, zy, f0, zz, mY, e, zA, mZ, br, m0 int32
	var zB, zC, zD, A, m1, zE, cD, zF, f1, m2, m3, m4, zG, m5, zH, zI int32
	var cE, f2, m6, m7, m8, zJ, m9, zK, zL, cF, f3, na, nb, nc, zM, nd int32
	var zN, f4, I, ne, nf, ng, aN, bN, nh, cG, zO, ni, nj, nk, cH, zP int32
	var nl, nm, zQ, zR, nn, cI, zS, no, np, zT, nq, cJ, zU, nr, ns, zV int32
	var zW, f5, zX, zY, nt, zZ, nu, nv, nw, bO, nx, z0, ny, z1, nz, nA int32
	var nB, nC, nD, nE, z2, nF, z3, f6, z4, z5, z6, z7, f7, z8, z9, Aa int32
	var cK, f8, f9, nG, ga, dz, Ab, nH, gb, Ac, gc, Ad, Ae, nI, Af, gd int32
	var T, Ag, nJ, nK, Ah, ge, cL, gf, Ai, nL, Aj, ab, nM, r, Ak, nN int32
	var nO, ac, nP, dA, Al, Am, aG, cM, An, E, Ao, nQ, Ap, nR, dB, nS int32
	var nT, nU, Aq, gg, nV, Ar, gh, As, At, cN, Au, bP, Av, Aw, Ax, cO int32
	var Ay, cP, Az, nW, AA, cQ, AB, bQ, AC, AD, AE, nX, gi, nY, L, dC int32
	var dD, bR, nZ, n0, n1, n2, AF, n3, gj, AG, AH, f, AI, x, n4, n5 int32
	var n6, AJ, n7, n8, AK, n9, gk, as, AL, gl, dE, AM, AN, oa, AO, ob int32
	var AP, gm, AQ, AR, AS, AT, gn, oc, dF, bS, od, AU, AV, cR, gp, AW int32
	var gq, gr, AX, oe, of, AY, og, oh, oi, AZ, oj, A0, gs, at, A1, ok int32
	var gt, ol, gu, dG, A2, om, on, oo, A3, A4, A5, A6, gv, op, A7, gw int32
	var oq, dH, A8, A9, Ba, or, os, Bb, Bc, ot, Bd, ou, Be, aO, Bf, Bg int32
	var ov, gx, gy, Bh, ow, Bi, au, Bj, Bk, dI, ox, gz, oy, gA, dJ, Bl int32
	var oz, oA, oB, Bm, Bn, Bo, Bp, gB, oC, oD, oE, oF, gC, cS, oG, dK int32
	var Bq, Br, Bs, oH, Bt, Bu, oI, oJ, Bv, aP, Bw, Bx, oK, gD, gE, By int32
	var oL, oM, oN, oO, oP, oQ, Bz, oR, BA, BB, BC, oS, BD, BE, BF, oT int32
	var BG, BH, BI, gF, BJ, dL, BK, oU, BL, BM, BN, gG, oV, oW, BO, BP int32
	var BQ, gH, oX, oY, BR, BS, BT, gI, oZ, o0, BU, BV, BW, BX, BY, BZ int32
	var B0, B1, B2, B3, B4, B5, dM, bT, o1, dN, gJ, B6, B7, dO, bU, B8 int32
	var B9, dP, Ca, Cb, Cc, gK, Cd, o2, Ce, aQ, Cf, Cg, o3, gL, gM, Ch int32
	var o4, Ci, gN, o5, cT, gO, o6, dQ, bV, o7, Cj, Ck, cU, gP, Cl, gQ int32
	var gR, Cm, o8, o9, Cn, pa, pb, pc, Co, pd, Cp, gS, bW, aR, gT, dR int32
	var pe, Cq, pf, pg, dS, Cr, ph, pi, pj, pk, gU, gV, gW, gX, gY, Cs int32
	var gZ, dT, Ct, g0, g1, Cu, pl, g2, pm, Cv, Cw, Cx, Cy, pn, Cz, po int32
	var CA, dU, CB, N, CC, h, CD, u, CE, pp, pq, pr, aS, g3, dV, ps int32
	var CF, pt, pu, dW, CG, pv, pw, px, py, g4, g5, g6, g7, g8, CH, g9 int32
	var dX, CI, ha, hb, CJ, hc, pz, CK, CL, CM, CN, pA, CO, pB, pC, CP int32
	var pD, pE, hd, pF, he, pG, dY, pH, pI, pJ, pK, bs, cV, CQ, CR, pL int32
	var CS, CT, hf, CU, CV, CW, CX, bX, pM, pN, pO, pP, pQ, pR, pS, aT int32
	var hg, dZ, pT, CY, pU, pV, d0, CZ, pW, pX, pY, pZ, hh, hi, hj, hk int32
	var hl, C0, hm, d1, C1, hn, ho, C2, hp, p0, C3, C4, C5, C6, p1, C7 int32
	var p2, p3, C8, p4, C9, s, Da, Db, p5, p6, p7, p8, p9, aU, hq, d2 int32
	var qa, Dc, qb, qc, d3, Dd, qd, qe, qf, qg, hr, hs, ht, hu, hv, De int32
	var hw, d4, Df, hx, hy, Dg, hz, qh, Dh, Di, Dj, Dk, qi, Dl, qj, qk int32
	var ql, qm, hA, bt, Dm, Dn, d5, Do, qn, qo, qp, hB, Dp, Dq, hC, qq int32
	var Dr, aV, hD, d6, qr, Ds, qs, qt, d7, Dt, qu, qv, qw, qx, hE, hF int32
	var hG, hH, hI, Du, hJ, d8, Dv, hK, hL, Dw, qy, hM, qz, Dx, Dy, Dz int32
	var DA, qA, DB, qB, ad, cW, g, qC, qD, d9, DC, DD, DE, qE, qF, qG int32
	var DF, hN, hO, qH, qI, qJ, qK, qL, qM, DG, bY, ea, hP, qN, qO, eb int32
	var cX, qP, qQ, hQ, ec, DH, qR, qS, qT, qU, ed, ae, qV, DI, qW, DJ int32
	var DK, DL, DM, DN, qX, qY, DO, ee, hR, DP, qZ, q0, hS, q1, q2, ef int32
	var af, q3, DQ, q4, DR, DS, DT, DU, DV, q5, DW, hT, eg, DX, q6, hU int32
	var DY, DZ, D0, q7, q8, D1, q9, D2, hV, D3, D4, D5, D6, D7, ra, rb int32
	var rc, D8, rd, eh, ag, re, D9, rf, Ea, Eb, Ec, Ed, Ee, rg, Ef, rh int32
	var bZ, ri, Eg, rj, rk, Eh, Ei, b0, F, cY, ei, hW, Ej, p, cZ, Ek int32
	var rl, El, rm, Em, rn, En, c0, ro, Eo, rp, Ep, rq, Eq, Er, Es, ej int32
	var hX, rr, hY, hZ, h0, ek, rs, h1, h2, h3, el, h4, rt, ru, rv, Et int32
	var rw, rx, ry, rz, rA, h5, rB, rC, rD, rE, Eu, rF, h6, rG, rH, b1 int32
	var h7, rI, h8, h9, ia, em, rJ, ib, ic, Ev, id, ah, en, ie, rK, ig int32
	var c1, Ew, rL, Ex, Ey, Ez, rM, ih, EA, rN, EB, eo, ii, rO, rP, rQ int32
	var rR, EC, ED, EE, rS, ij, EF, rT, rU, rV, ik, rW, EG, ep, rX, v int32
	var rY, rZ, EH, B, r0, r1, il, eq, im, in, r2, r3, io, r4, r5, r6 int32
	var r7, r8, r9, EI, sa, EJ, EK, sb, sc, sd, ip, er, iq, ir, se, sf int32
	var is, sg, sh, si, sj, sk, sl, EL, sm, EM, EN, sn, so, sp, it, es int32
	var iu, iv, sq, sr, iw, ss, st, su, sv, sw, sx, EO, sy, EP, EQ, sz int32
	var sA, sB, ix, et, iy, iz, sC, sD, iA, sE, sF, sG, sH, sI, sJ, ER int32
	var sK, ES, ET, sL, sM, sN, iB, eu, iC, iD, sO, sP, iE, sQ, sR, sS int32
	var sT, sU, sV, EU, sW, EV, EW, sX, sY, sZ, iF, ev, iG, iH, s0, s1 int32
	var iI, s2, s3, s4, s5, s6, s7, EX, s8, EY, EZ, s9, ta, tb, iJ, ew int32
	var iK, iL, tc, td, iM, te, tf, tg, th, ti, tj, E0, tk, E1, E2, tl int32
	var tm, tn, iN, ex, iO, iP, to, tp, iQ, tq, tr, ts, tt, tu, tv, E3 int32
	var tw, E4, E5, tx, ty, tz, iR, ey, iS, iT, tA, tB, iU, tC, tD, tE int32
	var tF, tG, tH, E6, tI, E7, E8, tJ, E9, aH, Fa, Fb, Fc, Fd, Fe, tK int32
	var tL, tM, tN, tO, O, tP, Ff, Fg, tQ, ez, Fh, Fi, Fj, Fk, tR, c2 int32
	var y, eA, Fl, Fm, tS, eB, Fn, Fo, Fp, Fq, tT, t, Fr, tU, aW, tV int32
	var tW, Fs, aX, tX, tY, tZ, t0, iV, iW, t1, aY, t2, t3, Ft, aZ, t4 int32
	var t5, t6, t7, c3, t8, t9, eC, Fu, ua, ub, eD, Fv, Fw, Fx, Fy, ai int32
	var uc, ud, Fz, ue, uf, ug, uh, ui, FA, iX, uj, FB, iY, uk, ul, FC int32
	var c4, um, un, c5, FD, uo, up, iZ, FE, FF, uq, FG, ur, FH, i0, FI int32
	var FJ, FK, FL, FM, FN, FO, av, i1, FP, FQ, us, eE, i2, FR, b2, ut int32
	var FS, FT, FU, FV, FW, uu, FX, FY, FZ, F0, F1, F2, i3, eF, i4, F3 int32
	var uv, F4, uw, c6, F5, ux, uy, uz, F6, uA, F7, F8, F9, Ga, uB, Gb int32
	var Gc, uC, c7, Gd, uD, uE, uF, Ge, uG, Gf, Gg, Gh, Gi, uH, uI, uJ int32
	var c8, uK, uL, eG, Gj, i5, Gk, aj, i6, Gl, uM, i7, uN, Gm, i8, Gn int32
	var Go, Gp, Gq, uO, Gr, uP, i9, Gs, ak, ja, Gt, uQ, jb, uR, Gu, jc int32
	var Gv, Gw, Gx, Gy, uS, eH, Gz, uT, jd, GA, al, je, GB, uU, jf, uV int32
	var GC, jg, GD, GE, GF, GG, GH, a0, jh, eI, uW, GI, uX, uY, eJ, GJ int32
	var uZ, u0, u1, u2, ji, jj, jk, jl, jm, GK, jn, eK, GL, jo, jp, GM int32
	var GN, GO, GP, a1, jq, eL, u3, GQ, u4, u5, eM, GR, u6, u7, u8, u9 int32
	var jr, js, jt, ju, jv, GS, jw, eN, GT, jx, jy, bu, va, GU, jz, vb int32
	var aI, vc, GV, jA, jB, vd, ve, vf, vg, vh, vi, vj, GW, n, vk, c9 int32
	var da, jC, db, dc, dd, jD, jE, de, jF, df, bv, vl, b3, be, vm, a2 int32
	var am, b4, bf, vn, U, J, an, k, jG, aw, GX, GY, GZ, vo, G2, G3 int32
	var G4, vp, jH, G5, ax, G6, G7, G8, vq, G9, Ha, Hb, vr, jI, Hc, a3 int32
	var Hd, He, Hf, vs, Hg, Hh, Hi, vt, jJ, Hj, bw, Hk, Hl, Hm, vu, Hn int32
	var Ho, Hp, vv, jK, Hq, dg, Hr, Hs, Ht, vw, Hu, Hv, Hw, vx, jL, Hx int32
	var ay, az, aA, aB, jM, vy, eO, eP, Hy, Hz, HA, vz, HB, jN, jO, jP int32
	var jQ, jR, jS, vA, vB, vC, vD, vE, HC, HD, HE, b5, b6, bx, b7, b8 int32
	var HF, HG, HH, HI, HJ, HK, HL, HM, HN, HO, HP, HQ, HR, HS, HT, vF int32
	var bg, vG, HU, HV, HW, jT, b9, ao, eQ, vH, eR, jU, dh, jV, vI, eS int32
	var HX, HY, HZ, H0, H1, vJ, vK, eT, vL, vM, vN, vO, H2, eU, jW, eV int32
	var eW, H3, H4, H5, vP, H6, jX, vQ, H7, ca, di, H8, H9, Ia, eX, Ib int32
	var Ic, Id, eY, Ie, If, Ig, eZ, Ih, Ii, Ij, e0, Ik, Il, Im, e1, In int32
	var Io, Ip, e2, Iq, Ir, Is, e3, It, Iu, Iv, e4, Iw, Ix, Iy, e5, Iz int32
	var IA, IB, e6, IC, ID, IE, e7, IF, IG, IH, e8, II, IJ, IK, vR, bh int32
	var jY, IL, IM, IN, e9, fa, IO, IP, IQ, IR, vS, vT, IS, aJ, vU, vV int32
	var jZ, vW, ap, j0, vX, vY, j1, aK, vZ, IT, IU, IV, IW, j2, IX, IY int32
	var IZ, v0, I0, I1, I2, I3, I4, j3, I5, I6, I7, I8, v1, v2, I9, Ja int32
	var a4, v3, Jb, dj, Jc, aq, v4, Jd, Je, Jf, j4, fb, v5, Jg, v6, v7 int32
	var fc, Jh, v8, v9, wa, wb, j5, j6, j7, j8, j9, Ji, ka, fd, Jj, kb int32
	var kc, kd, bi, Jk, wc, ke, ar, fe, wd, Jl, we, Jm, wf, kf, Jn, wg int32
	var Jo, Jp, ff, dk, wh, Jq, Jr, wi, Js, Jt, wj, Ju, Jv, Jw, Jx, kg int32
	var Jy, Jz, wk, JA, wl, JB, JC, wm, JD, JE, wn, JF, JG, JH, JI, kh int32
	var JJ, JK, wo, JL, wp, JM, fg, JN int32
	var ki, wq, V, wr, cb, JO, JP, JQ, JR, JS, JT, ws, cc, cd, JU, JV int64
	var JW, JX, JY, JZ, aC, wt, J0, J1, J2, ce, J3, J4, J5, J6, J7, J8 int64
	var C, J9, Ka, Kb, Kc, cf, Kd, Ke, Kf, Kg, Kh, Ki, cg, wu, wv, ww int64
	var Kj, Kk, Kl, a5, P, wx, wy, wz, wA, wB, wC, Km, Kn, Ko, wD, wE int64
	var wF, Kp, Kq, Kr, Q, kj, kk, w, dl, Ks, Kt, Ku, kl, Kv, Kw, Kx int64
	var km, Ky, Kz, KA, wG, l, kn, ko, fh, kp, wH, z, by, KB, KC, KD int64
	var fi, wI, wJ, wK, KE, KF, KG, wL, bj, bz, fj, bA, kq, KH, KI, KJ int64
	var ch, fk, aD, ci, a6, cj, KK, KL, KM, KN, KO, KP, fl, bB, wM, wN int64
	var kr, wO, wP, KQ, wQ, wR, dm, ks, wS, wT, wU, wV, kt, wW, wX, KR int64
	var wY, wZ, dn, ku, w0, w1, w2, w3, kv, w4, w5, KS, w6, w7, do, kw int64
	var w8, w9, xa, ck, KT, KU, xb, xc, xd, xe, KV, kx, xf, ky, kz, bk int64
	var KW, xg, kA, xh, kB, xi, kC, KX, kD, KY, xj, xk float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x2, yf, zw, z6, Aa, AY, A5, Bo, Cn, Ct, CI, C1, Df, Dv, DN, DV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D7, Ee, Fj, Fp, Gl, Gn, Gp, Gq, Gt, Gv, Gx, Gy, GB, GD, GF, GG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GL, GT, HA, HE, HH, HK, HN, HQ, HT, HW, H5, Ia, Id, Ig, Ij, Im
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ip, Is, Iv, Iy, IB, IE, IH, IK, IN, IQ, IV, I2, Jj, Jy, JA, JJ
	_ = JL
	fm = 0
	cl = l1
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl != 0 {
		goto bM
	}
bN:
	xl = m.G0
	bC = xl - 16
	m.G0 = bC
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm+172)))
	if xn == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616110
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	kE = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	if kE != 0 {
		cl = kE
		goto bL
	}
	goto bN
e:
	wp = 0
	JM = m.G0
	fg = JM - 16
	m.G0 = fg
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = wp
	*(*int32)(unsafe.Add(a, uint32(fg))) = wp
	m.StepsLeft = b - 1
	JN = Fn10873(m, 8584077, fg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = JN
	base.Wasm_trap_unreachable()
	for {
	}
i:
	wl = 8530192
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB+40)))
	m.StepsLeft = b - 1
	wm = Fn927(m, JC)
	a = m.M
	b = m.StepsLeft
	JD = *(*int32)(unsafe.Add(a, _consts[1]))
	if JD < 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	JE = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	wn = JE
bQ:
	JF = *(*int32)(unsafe.Add(a, _consts[2]))
	JG = *(*int32)(unsafe.Add(a, _consts[3]))
	JH = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if JH == 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	JI = Fn1018(m, wl)
	a = m.M
	b = m.StepsLeft
	kh = 25925896
	m.StepsLeft = b - 1
	JJ = Fn985(m, wl, JI, 1, kh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, kh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, kh)
	a = m.M
	b = m.StepsLeft
bR:
	m.StepsLeft = b - 1
	JK = Fn1018(m, wm)
	a = m.M
	b = m.StepsLeft
	wo = 25925896
	m.StepsLeft = b - 1
	JL = Fn985(m, wm, JK, 1, wo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, wo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = JG
	*(*int32)(unsafe.Add(a, _consts[2])) = JF
	if base.B2i32(wn == 0) == 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	wh = 8530256
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq+40)))
	m.StepsLeft = b - 1
	wi = Fn927(m, Jr)
	a = m.M
	b = m.StepsLeft
	Js = *(*int32)(unsafe.Add(a, _consts[1]))
	if Js < 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	Jt = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	wj = Jt
bV:
	Ju = *(*int32)(unsafe.Add(a, _consts[2]))
	Jv = *(*int32)(unsafe.Add(a, _consts[3]))
	Jw = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if Jw == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	Jx = Fn1018(m, wh)
	a = m.M
	b = m.StepsLeft
	kg = 25925896
	m.StepsLeft = b - 1
	Jy = Fn985(m, wh, Jx, 1, kg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, kg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, kg)
	a = m.M
	b = m.StepsLeft
bW:
	m.StepsLeft = b - 1
	Jz = Fn1018(m, wi)
	a = m.M
	b = m.StepsLeft
	wk = 25925896
	m.StepsLeft = b - 1
	JA = Fn985(m, wi, Jz, 1, wk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, wk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = Jv
	*(*int32)(unsafe.Add(a, _consts[2])) = Ju
	if base.B2i32(wj == 0) == 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn929(m, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.StepsLeft = b
	return dk
bO:
	m.StepsLeft = b - 1
	c = Fn1061(m, 24264)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	xo = *(*int32)(unsafe.Add(a, _consts[6]))
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ki
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ki
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ki
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = xo
	kF = 4096
	xp = m.G0
	cm = xp - 16
	m.G0 = cm
	xq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if xq != 0 {
		goto ad
	}
b1:
	xt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if xt != 0 {
		goto b2
	}
b3:
	xw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if xw != 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kF
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kF
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fq
	m.G0 = cm + 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	wq = base.I64_extend_i32_u(int32(524288)) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(wq)>>32)) != 0 {
		goto b6
	}
	dp = base.I32_wrap_i64(wq)
b7:
	m.StepsLeft = b - 1
	cp = Fn1061(m, dp)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto ae
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(cp-4))))
	kS = 0
	if base.B2i32(xz&3 == kS)|base.B2i32(dp == kS) != 0 {
		goto ae
	}
	base.MemoryFill(m, cp, int32(0), dp)
ae:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = V
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cq
	wr = 4
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = wr
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = wr
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cp + 524288
	a7 = c + 168
	xA = m.G0
	fr = xA - 16
	m.G0 = fr
	cr = fr + 12
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq
	fs = *(*int32)(unsafe.Add(a, _consts[7]))
	if base.B2i32(fs < cq)|base.B2i32(fs&2147483646 == 2) != 0 {
		goto b8
	}
	xB = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = xB&-2147483648 | fs
	kT = 0
b9:
	if kT == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = bC + 16
	goto bZ
b0:
	dk = 0
	goto j
cb:
	zx = 255
	*(*uint8)(unsafe.Add(a, uint32(bC)+14)) = uint8(zx)
	zy = 2575
	*(*uint16)(unsafe.Add(a, uint32(bC)+12)) = uint16(zy)
	f0 = 0
	zz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if zz != 0 {
		goto cc
	}
	mY = -7
cd:
	*(*uint8)(unsafe.Add(a, uint32(bC)+14)) = uint8(mY)
	m.StepsLeft = b - 1
	e = Fn1061(m, 1392)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = 350
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = fk
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = fk
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = fk
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = fk
	if c != 0 {
		goto cf
	}
	mZ = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = mZ
	br = 0
	base.MemoryFill(m, e, br, int32(72))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = c
	m0 = bC + 12
	zB = int32(*(*uint16)(unsafe.Add(a, uint32(m0))))
	*(*uint16)(unsafe.Add(a, uint32(e)+116)) = uint16(zB)
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(m0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e)+118)) = uint8(zC)
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(e)+119)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+127)) = aD
	*(*uint8)(unsafe.Add(a, uint32(e)+135)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = br
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = br
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+168)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = aD
	ci = 137438953472
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = ci
	*(*int64)(unsafe.Add(a, uint32(e)+328)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = e + 196
	*(*int64)(unsafe.Add(a, uint32(e)+468)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+324)) = e + 336
	*(*int64)(unsafe.Add(a, uint32(e)+608)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = e + 476
	*(*int32)(unsafe.Add(a, uint32(e)+604)) = e + 616
	*(*int64)(unsafe.Add(a, uint32(e)+748)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+744)) = e + 756
	*(*int64)(unsafe.Add(a, uint32(e)+888)) = ci
	*(*int64)(unsafe.Add(a, uint32(e)+1024)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+884)) = e + 896
	*(*int64)(unsafe.Add(a, uint32(e)+1030)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+1040)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+1084)) = br
	*(*int64)(unsafe.Add(a, uint32(e)+1044)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+1052)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+1060)) = aD
	zD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+1092)) = zD
	A = e + 1044
	m1 = 4096
	zE = m.G0
	cD = zE - 16
	m.G0 = cD
	zF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if zF != 0 {
		goto af
	}
ch:
	zI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if zI != 0 {
		goto ci
	}
cj:
	zL = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if zL != 0 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = m1
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = m1
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = f4
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = f4
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = f4
	m.G0 = cD + 16
	*(*int64)(unsafe.Add(a, uint32(e)+1168)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(e)+1160)) = e | 1
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+1156)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+1148)) = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+1144)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = I
	*(*uint8)(unsafe.Add(a, uint32(e)+1136)) = uint8(I)
	ne = e + 1128
	*(*int32)(unsafe.Add(a, uint32(e)+1132)) = ne
	*(*int32)(unsafe.Add(a, uint32(e)+1128)) = ne
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	*(*uint8)(unsafe.Add(a, uint32(e)+1112)) = uint8(I)
	nf = e + 1104
	*(*int32)(unsafe.Add(a, uint32(e)+1108)) = nf
	*(*int32)(unsafe.Add(a, uint32(e)+1104)) = nf
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+1096)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+1240)) = I
	*(*uint8)(unsafe.Add(a, uint32(e)+1220)) = uint8(I)
	ng = e + 1212
	*(*int32)(unsafe.Add(a, uint32(e)+1216)) = ng
	*(*int32)(unsafe.Add(a, uint32(e)+1212)) = ng
	*(*int32)(unsafe.Add(a, uint32(e)+1208)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+1164)) = e + 1176
	*(*uint8)(unsafe.Add(a, uint32(e)+1232)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+1224)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+1244)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+1236)) = e + 1248
	*(*uint8)(unsafe.Add(a, uint32(e)+1256)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+1260)) = a6
	*(*int64)(unsafe.Add(a, uint32(e)+1265)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+1316)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+1276)) = -1
	*(*uint8)(unsafe.Add(a, uint32(e)+1324)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(e)+1312)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+1284)) = a6
	*(*uint8)(unsafe.Add(a, uint32(e)+1292)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+1296)) = a6
	*(*int64)(unsafe.Add(a, uint32(e)+1301)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+1320)) = 25456220
	*(*int32)(unsafe.Add(a, uint32(e)+1328)) = I
	*(*uint8)(unsafe.Add(a, uint32(e)+1332)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+1344)) = a6
	*(*int64)(unsafe.Add(a, uint32(e)+1336)) = a6
	*(*int64)(unsafe.Add(a, uint32(e)+1352)) = 12884901888
	m.StepsLeft = b - 1
	aN = Fn926(m, 8542088)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto cm
	}
cn:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+1380)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(e)+1364)) = cK
	*(*uint16)(unsafe.Add(a, uint32(e)+1360)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(e)+1384)) = cK
	*(*int32)(unsafe.Add(a, uint32(e)+1368)) = 25514720
	f8 = e + 1372
	*(*int32)(unsafe.Add(a, uint32(e)+1376)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1372)) = f9 + 3948
	nG = *(*int32)(unsafe.Add(a, uint32(f9)+3952))
	*(*int32)(unsafe.Add(a, uint32(e)+1376)) = nG
	*(*int32)(unsafe.Add(a, uint32(nG))) = f8
	*(*int32)(unsafe.Add(a, uint32(f9)+3952)) = f8
	*(*int32)(unsafe.Add(a, uint32(e)+1388)) = cK
	ga = base.I32_wrap_i64(base.I64_extend_i32_u(int32(4096)) * base.I64_extend_i32_u(int32(1)))
	m.StepsLeft = b - 1
	dz = Fn1061(m, ga)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		goto ag
	}
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(dz-4))))
	nH = 0
	if base.B2i32(Ab&3 == nH)|base.B2i32(ga == nH) != 0 {
		goto ag
	}
	base.MemoryFill(m, dz, int32(0), ga)
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+1304)) = dz
	gb = 0
	Ac = m.G0
	gc = Ac - 16
	m.G0 = gc
	Ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ad+172))) = e
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	if Ae == gb {
		goto co
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = kG
	kI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kH
	if kI != 0 {
		goto cp
	}
	kJ = kH
cq:
	if kJ == 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fn)
	a = m.M
	b = m.StepsLeft
	xs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if xs != 0 {
		goto ad
	}
	goto b1
cp:
	m.StepsLeft = b - 1
	Fn2133(m, kI)
	a = m.M
	b = m.StepsLeft
	xr = *(*int32)(unsafe.Add(a, uint32(c)))
	kJ = xr
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto cs
b2:
	cn = c + 8
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cn)))
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = kK
	kM = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = kL
	if kM != 0 {
		goto cu
	}
	kN = kL
cv:
	if kN == 0 {
		goto cw
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fo)
	a = m.M
	b = m.StepsLeft
	xv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if xv != 0 {
		goto ct
	}
	goto b3
cu:
	m.StepsLeft = b - 1
	Fn2133(m, kM)
	a = m.M
	b = m.StepsLeft
	xu = *(*int32)(unsafe.Add(a, uint32(cn)))
	kN = xu
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto cx
b4:
	co = c + 16
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(co)))
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(co))) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = kO
	kQ = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = kP
	if kQ != 0 {
		goto cz
	}
	kR = kP
cA:
	if kR == 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fp)
	a = m.M
	b = m.StepsLeft
	xy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if xy != 0 {
		goto cy
	}
	goto b5
cz:
	m.StepsLeft = b - 1
	Fn2133(m, kQ)
	a = m.M
	b = m.StepsLeft
	xx = *(*int32)(unsafe.Add(a, uint32(co)))
	kR = xx
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto cC
b6:
	dp = -1
	goto b7
cD:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dq
	ws = 4
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = ws
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = dq
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = ws
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = cc
	a8 = c + 240
	xD = m.G0
	ft = xD - 16
	m.G0 = ft
	cs = ft + 12
	*(*int32)(unsafe.Add(a, uint32(cs))) = dq
	fu = *(*int32)(unsafe.Add(a, _consts[7]))
	if base.B2i32(fu < dq)|base.B2i32(fu&2147483646 == 2) != 0 {
		goto cE
	}
	xE = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = xE&-2147483648 | fu
	kV = 0
cF:
	if kV == 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	kT = 28
	goto b9
ca:
	xC = m.G0
	W = xC - 48
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = cb
	JO = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = JO
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = cb
	JP = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = JP
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = cb
	JQ = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = JQ
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = cb
	JR = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = JR
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = cb
	JS = *(*int64)(unsafe.Add(a, uint32(W)+32))
	*(*int64)(unsafe.Add(a, uint32(a7)+32)) = JS
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = cb
	JT = *(*int64)(unsafe.Add(a, uint32(W)+40))
	*(*int64)(unsafe.Add(a, uint32(a7)+40)) = JT
	if cr == 0 {
		goto ah
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = kU & 2147483647
	if 0 <= kU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
ah:
	m.G0 = fr + 16
	goto cD
cH:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = bl
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(bl)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = 16
	*(*int64)(unsafe.Add(a, uint32(c)+309)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = aC
	wt = 27
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = wt
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = wt
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 3170
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 25488016
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = c
	fv = c + 440
	xG = m.G0
	bD = xG - 32
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = aC
	J0 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(fv))) = J0
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = aC
	J1 = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(fv)+8)) = J1
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = aC
	J2 = *(*int64)(unsafe.Add(a, uint32(bD)+24))
	*(*int64)(unsafe.Add(a, uint32(fv)+16)) = J2
	a9 = c + 464
	kX = 0
	xH = m.G0
	fw = xH - 16
	m.G0 = fw
	ct = fw + 12
	*(*int32)(unsafe.Add(a, uint32(ct))) = kX
	fx = *(*int32)(unsafe.Add(a, _consts[7]))
	if base.B2i32(fx < kX)|base.B2i32(fx&2147483646 == 2) != 0 {
		goto cI
	}
	xI = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = xI&-2147483648 | fx
	kY = 0
cJ:
	if kY == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	kV = 28
	goto cF
cG:
	xF = m.G0
	X = xF - 48
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = cd
	JU = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = JU
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cd
	JV = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = JV
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = cd
	JW = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = JW
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = cd
	JX = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = JX
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = cd
	JY = *(*int64)(unsafe.Add(a, uint32(X)+32))
	*(*int64)(unsafe.Add(a, uint32(a8)+32)) = JY
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = cd
	JZ = *(*int64)(unsafe.Add(a, uint32(X)+40))
	*(*int64)(unsafe.Add(a, uint32(a8)+40)) = JZ
	if cs == 0 {
		goto ai
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = kW & 2147483647
	if 0 <= kW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = -1
ai:
	m.G0 = ft + 16
	goto cH
cL:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+548)) = C
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = 27
	*(*int64)(unsafe.Add(a, uint32(c)+556)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+564)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = 25461792
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+596)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = c + 608
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = R
	k0 = c + 692
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = k0
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = k0
	k1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+700)) = uint8(k1)
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+756)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+742)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = 25456220
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+764)) = uint8(R)
	J9 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+732)) = J9
	xK = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(c)+740)) = uint16(xK)
	*(*int64)(unsafe.Add(a, uint32(c)+824)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+808)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+800)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+784)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+772)) = uint8(k1)
	*(*int32)(unsafe.Add(a, uint32(c)+768)) = 42
	xL = m.G0
	D = xL - 16
	m.G0 = D
	d = c + 832
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	fy = c + 860
	xM = m.G0
	bE = xM - 32
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = C
	Ka = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(fy))) = Ka
	*(*int64)(unsafe.Add(a, uint32(bE)+16)) = C
	Kb = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	*(*int64)(unsafe.Add(a, uint32(fy)+8)) = Kb
	*(*int64)(unsafe.Add(a, uint32(bE)+24)) = C
	Kc = *(*int64)(unsafe.Add(a, uint32(bE)+24))
	*(*int64)(unsafe.Add(a, uint32(fy)+16)) = Kc
	ba = c + 884
	k2 = 0
	xN = m.G0
	fz = xN - 16
	m.G0 = fz
	cu = fz + 12
	*(*int32)(unsafe.Add(a, uint32(cu))) = k2
	fA = *(*int32)(unsafe.Add(a, _consts[7]))
	if base.B2i32(fA < k2)|base.B2i32(fA&2147483646 == 2) != 0 {
		goto cM
	}
	xO = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = xO&-2147483648 | fA
	k3 = 0
cN:
	if k3 == 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	kY = 28
	goto cJ
cK:
	xJ = m.G0
	Y = xJ - 48
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = ce
	J3 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = J3
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ce
	J4 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = J4
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = ce
	J5 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = J5
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = ce
	J6 = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = J6
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = ce
	J7 = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(a9)+32)) = J7
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = ce
	J8 = *(*int64)(unsafe.Add(a, uint32(Y)+40))
	*(*int64)(unsafe.Add(a, uint32(a9)+40)) = J8
	if ct == 0 {
		goto aj
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = kZ & 2147483647
	if 0 <= kZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = -1
aj:
	m.G0 = fw + 16
	goto cL
cP:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = bj
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = bK
	zu = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint16(zu)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = bj
	bz = 27
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = bz
	base.MemoryFill(m, c+7328, bK, int32(128))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = bz
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = bj
	if cl != 0 {
		goto cQ
	}
	mU = bK
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = mU
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = 3171
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = 0
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(mV)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 4294967296
	base.MemoryFill(m, c+7536, mV, int32(16632))
	fZ = -16384
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = fZ + c
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[36]))) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[37]))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38]))) = aa
	fj = 8589934592
	*(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[39]))) = fj
	*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[40]))) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[41]))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[42]))) = aa
	*(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[43]))) = fj
	*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[44]))) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[45]))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46]))) = aa
	*(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[47]))) = fj
	*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[48]))) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[49]))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50]))) = aa
	*(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[51]))) = fj
	mW = fZ - -64
	if mW != 0 {
		fZ = mW
		goto cS
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = bL
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = bA
	kq = 27
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = kq
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = bL
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = kq
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = bL
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = bA
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = uint16(bL)
	base.MemoryFill(m, c+23984, bL, int32(144))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = bL
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = kq
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = 25398412
	zv = m.G0
	bM = zv - 32
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = bA
	KH = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = KH
	*(*int64)(unsafe.Add(a, uint32(bM)+16)) = bA
	KI = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = KI
	*(*int64)(unsafe.Add(a, uint32(bM)+24)) = bA
	KJ = *(*int64)(unsafe.Add(a, uint32(bM)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = KJ
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = ch
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = mX
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = mX
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = 27
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = 25487384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = 25487412
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = 25487440
	zw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[71])), base.Ui32(int32(1))))
	goto cb
cT:
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = 17179869184
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = cg
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = fB
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = c + 952
	xQ = m.G0
	k5 = 16
	bm = xQ - k5
	m.G0 = bm
	i = c + 976
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = cg
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cg
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = cg
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cg
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = cg
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = 9345848836096
	base.MemoryFill(m, i - -64, fB, int32(1016))
	xR = m.G0
	dr = xR - k5
	m.G0 = dr
	xS = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	k6 = Fn918(m, xS, 1, dr+8)
	a = m.M
	b = m.StepsLeft
	if k6 != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = 0
	wu = *(*int64)(unsafe.Add(a, uint32(dr)+8))
	wv = 1000000000
	ww = base.I64_div_u_s(wu, wv)
	*(*int64)(unsafe.Add(a, uint32(bm))) = ww
	Kj = wu - ww*wv
	*(*uint32)(unsafe.Add(a, uint32(bm)+8)) = uint32(Kj)
cV:
	m.G0 = dr + 16
	Kk = int64(*(*int32)(unsafe.Add(a, uint32(bm)+8)))
	Kl = *(*int64)(unsafe.Add(a, uint32(bm)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+1080)) = Kk + Kl*1000000000
	base.MemoryFill(m, c+2064, K, int32(1068))
	*(*uint8)(unsafe.Add(a, uint32(i)+2196)) = uint8(K)
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+2188)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+2180)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+2172)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+2204)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+2212)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+2220)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+2228)) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+2236)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+2248)) = 4
	*(*int64)(unsafe.Add(a, uint32(i)+2260)) = 51539607552
	*(*int32)(unsafe.Add(a, uint32(i)+2240)) = c + 3228
	*(*int32)(unsafe.Add(a, uint32(i)+2288)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+2256)) = c + 3244
	*(*int64)(unsafe.Add(a, uint32(i)+2280)) = 8
	base.MemoryFill(m, c+3272, K, int32(104))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+2128)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+2132)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+2136)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+2140)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+2144)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+2148)), uint32(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+2152)), uint32(K))
	*(*int64)(unsafe.Add(a, uint32(i)+2164)) = a5
	*(*int64)(unsafe.Add(a, uint32(i)+2156)) = a5
	xU = m.G0
	bn = xU - 320
	m.G0 = bn
	m.StepsLeft = b - 1
	bb = Fn926(m, 8550702)
	a = m.M
	b = m.StepsLeft
	if bb == K {
		cv = K
		goto n
	}
	m.StepsLeft = b - 1
	xV = Fn1015(m, bb, 8509385)
	a = m.M
	b = m.StepsLeft
	if xV == 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	xW = Fn1015(m, bb, 8407510)
	a = m.M
	b = m.StepsLeft
	if xW == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	xY = Fn1015(m, bb, 8453112)
	a = m.M
	b = m.StepsLeft
	if xY == 0 {
		goto cY
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if x0 == 47 {
		fD = bb
		goto ak
	}
	m.StepsLeft = b - 1
	k7 = Fn926(m, 8550261)
	a = m.M
	b = m.StepsLeft
	if k7 == 0 {
		fD = bb
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bn))) = k7
	x1 = m.G0
	aL = x1 - 32
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = 300
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = 0
	k8 = 16
	fC = bn + k8
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = fC
	m.StepsLeft = b - 1
	x2 = Fn10906(m, aL+k8, 8451625, bn)
	a = m.M
	b = m.StepsLeft
	k9 = 299
	la = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if uint32(k9) <= uint32(la) {
		goto cZ
	}
	lb = la
c0:
	x3 = 0
	*(*uint8)(unsafe.Add(a, uint32(fC+lb))) = uint8(x3)
	m.G0 = aL + 32
	fD = fC
ak:
	m.StepsLeft = b - 1
	bo = Fn972(m, fD, 8537655)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+72)) = -1
	x4 = *(*int32)(unsafe.Add(a, uint32(bo)+44))
	if x4 != 0 {
		goto c2
	}
c3:
	x5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = x5 | 64
	cv = bo
n:
	m.G0 = bn + 320
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cv
	x6 = *(*int32)(unsafe.Add(a, _consts[72]))
	x7 = m.G0
	bp = x7 - 320
	m.G0 = bp
	m.StepsLeft = b - 1
	bc = Fn926(m, 8565456)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		cw = x6
		goto o
	}
	m.StepsLeft = b - 1
	x8 = Fn1015(m, bc, 8509385)
	a = m.M
	b = m.StepsLeft
	if x8 == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	x9 = Fn1015(m, bc, 8407510)
	a = m.M
	b = m.StepsLeft
	if x9 == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	yb = Fn1015(m, bc, 8453112)
	a = m.M
	b = m.StepsLeft
	if yb == 0 {
		goto c6
	}
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if yd == 47 {
		fF = bc
		goto al
	}
	m.StepsLeft = b - 1
	lc = Fn926(m, 8550261)
	a = m.M
	b = m.StepsLeft
	if lc == 0 {
		fF = bc
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bp))) = lc
	ye = m.G0
	aM = ye - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = 300
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = 0
	ld = 16
	fE = bp + ld
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = fE
	m.StepsLeft = b - 1
	yf = Fn10906(m, aM+ld, 8451625, bp)
	a = m.M
	b = m.StepsLeft
	le = 299
	lf = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if uint32(le) <= uint32(lf) {
		goto c7
	}
	lg = lf
c8:
	yg = 0
	*(*uint8)(unsafe.Add(a, uint32(fE+lg))) = uint8(yg)
	m.G0 = aM + 32
	fF = fE
al:
	m.StepsLeft = b - 1
	bq = Fn972(m, fF, 8537655)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+72)) = -1
	yh = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	if yh != 0 {
		goto da
	}
db:
	yi = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = yi | 64
	cw = bq
o:
	m.G0 = bp + 320
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cw
	cx = 8565475
	ds = 8631218
	lh = c + 3285
	li = c + 3286
	lj = c + 3288
	fG = 0
	yj = m.G0
	o = yj - 144
	m.G0 = o
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(fG)
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(fG)
	*(*int64)(unsafe.Add(a, uint32(lj))) = 0
	m.StepsLeft = b - 1
	cy = Fn926(m, cx)
	a = m.M
	b = m.StepsLeft
	if cy == fG {
		goto am
	}
	m.StepsLeft = b - 1
	yk = Fn1015(m, cy, 8466761)
	a = m.M
	b = m.StepsLeft
	if yk == 0 {
		goto dc
	}
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(o)+132)) = lk
	*(*int64)(unsafe.Add(a, uint32(o)+124)) = 8
	m.StepsLeft = b - 1
	yl = Fn1018(m, cy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+136)) = cy
	*(*int32)(unsafe.Add(a, uint32(o)+140)) = cy + yl
	ll = o + 136
	m.StepsLeft = b - 1
	ym = Fn3474(m, ll, o+124)
	a = m.M
	b = m.StepsLeft
	if ym == lk {
		goto dd
	}
	lm = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if uint32(lm-3) <= 4294967293 {
		goto de
	}
	yn = 1
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(yn)
	cz = *(*int32)(unsafe.Add(a, uint32(o)+124))
	ln = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.StepsLeft = b - 1
	yo = Fn1009(m, ln, ll, 10)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(lj))) = base.I64_extend_i32_s(yo) * 1000000
	lo = *(*int32)(unsafe.Add(a, uint32(o)+136))
	if ln == lo {
		goto an
	}
	yp = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if lo != yp {
		goto an
	}
	if lm != 2 {
		goto ao
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	m.StepsLeft = b - 1
	yq = Fn1015(m, lp, 8481378)
	a = m.M
	b = m.StepsLeft
	if yq == 0 {
		goto df
	}
	m.StepsLeft = b - 1
	ys = Fn1015(m, lp, 8476349)
	a = m.M
	b = m.StepsLeft
	if ys != 0 {
		goto dg
	}
ao:
	if cz == 8 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
am:
	m.G0 = o + 144
	m.StepsLeft = b - 1
	lq = Fn926(m, 8546702)
	a = m.M
	b = m.StepsLeft
	if lq != 0 {
		goto dh
	}
	lF = 0
di:
	*(*uint8)(unsafe.Add(a, uint32(i)+2311)) = uint8(lF)
	lG = 16
	m.G0 = bm + lG
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+2600)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2592)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2584)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2576)) = P
	wx = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+2612)) = wx
	*(*int64)(unsafe.Add(a, uint32(d)+2644)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+2640)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+2636)) = c
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+2628)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+2624)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+2608)) = c + 3452
	*(*uint8)(unsafe.Add(a, uint32(d)+2652)) = uint8(aE)
	yv = 259
	*(*uint16)(unsafe.Add(a, uint32(d)+2657)) = uint16(yv)
	fL = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+2656)) = uint8(fL)
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d)+2880)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+2864)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2856)) = 4294967298
	*(*int64)(unsafe.Add(a, uint32(d)+2848)) = 4294967304
	*(*int64)(unsafe.Add(a, uint32(d)+2840)) = 4602678819172646912
	*(*uint16)(unsafe.Add(a, uint32(d)+2836)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+2832)) = aE
	wy = 4598175219545276416
	*(*int64)(unsafe.Add(a, uint32(d)+2824)) = wy
	*(*int32)(unsafe.Add(a, uint32(d)+2816)) = 16384
	*(*int64)(unsafe.Add(a, uint32(d)+2808)) = 4000000
	*(*uint8)(unsafe.Add(a, uint32(d)+2804)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+2800)) = 4194304
	*(*int64)(unsafe.Add(a, uint32(d)+2792)) = 60000000000
	*(*int64)(unsafe.Add(a, uint32(d)+2784)) = 4632233691727265792
	*(*uint8)(unsafe.Add(a, uint32(d)+2776)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+2768)) = 5000000000
	*(*int64)(unsafe.Add(a, uint32(d)+2760)) = wy
	*(*int64)(unsafe.Add(a, uint32(d)+2752)) = 1125899923619840
	*(*int64)(unsafe.Add(a, uint32(d)+2744)) = 4503599667216384
	wz = 4609434218613702656
	*(*int64)(unsafe.Add(a, uint32(d)+2736)) = wz
	*(*int64)(unsafe.Add(a, uint32(d)+2728)) = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(d)+2720)) = wz
	*(*int64)(unsafe.Add(a, uint32(d)+2712)) = 1000000000
	*(*int64)(unsafe.Add(a, uint32(d)+2704)) = 4607632778762754458
	*(*int64)(unsafe.Add(a, uint32(d)+2696)) = 4610334938539176755
	*(*int32)(unsafe.Add(a, uint32(d)+2692)) = 524288000
	*(*int64)(unsafe.Add(a, uint32(d)+2684)) = 450359962765361152
	*(*int64)(unsafe.Add(a, uint32(d)+2676)) = 288230376151973888
	*(*int64)(unsafe.Add(a, uint32(d)+2668)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+2660)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+2632)) = 25400140
	*(*int64)(unsafe.Add(a, uint32(d)+2888)) = P
	lH = c + 3704
	*(*int32)(unsafe.Add(a, uint32(d)+2876)) = lH
	*(*int32)(unsafe.Add(a, uint32(d)+2872)) = lH
	*(*int32)(unsafe.Add(a, uint32(d)+2884)) = fL
	*(*int64)(unsafe.Add(a, uint32(d)+2900)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2908)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+2896)) = fL
	*(*int64)(unsafe.Add(a, uint32(d)+2916)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2924)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2932)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+2940)) = wx
	base.MemoryFill(m, c+3788, aE, int32(172))
	*(*int32)(unsafe.Add(a, uint32(d)+3160)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+3152)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+3144)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+3136)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+3128)) = 23
	*(*uint8)(unsafe.Add(a, uint32(d)+3124)) = uint8(G)
	lI = c + 3948
	*(*int32)(unsafe.Add(a, uint32(d)+3120)) = lI
	*(*int32)(unsafe.Add(a, uint32(d)+3116)) = lI
	*(*uint8)(unsafe.Add(a, uint32(d)+3112)) = uint8(G)
	lJ = c + 3936
	*(*int32)(unsafe.Add(a, uint32(d)+3108)) = lJ
	*(*int32)(unsafe.Add(a, uint32(d)+3104)) = lJ
	*(*uint8)(unsafe.Add(a, uint32(d)+3100)) = uint8(G)
	lK = c + 3924
	*(*int32)(unsafe.Add(a, uint32(d)+3096)) = lK
	*(*int32)(unsafe.Add(a, uint32(d)+3092)) = lK
	*(*uint8)(unsafe.Add(a, uint32(d)+3088)) = uint8(G)
	lL = c + 3912
	*(*int32)(unsafe.Add(a, uint32(d)+3084)) = lL
	*(*int32)(unsafe.Add(a, uint32(d)+3080)) = lL
	*(*uint8)(unsafe.Add(a, uint32(d)+3076)) = uint8(G)
	lM = c + 3900
	*(*int32)(unsafe.Add(a, uint32(d)+3072)) = lM
	*(*int32)(unsafe.Add(a, uint32(d)+3068)) = lM
	*(*uint8)(unsafe.Add(a, uint32(d)+3064)) = uint8(G)
	lN = c + 3888
	*(*int32)(unsafe.Add(a, uint32(d)+3060)) = lN
	*(*int32)(unsafe.Add(a, uint32(d)+3056)) = lN
	*(*uint8)(unsafe.Add(a, uint32(d)+3052)) = uint8(G)
	lO = c + 3876
	*(*int32)(unsafe.Add(a, uint32(d)+3048)) = lO
	*(*int32)(unsafe.Add(a, uint32(d)+3044)) = lO
	*(*uint8)(unsafe.Add(a, uint32(d)+3040)) = uint8(G)
	lP = c + 3864
	*(*int32)(unsafe.Add(a, uint32(d)+3036)) = lP
	*(*int32)(unsafe.Add(a, uint32(d)+3032)) = lP
	*(*uint8)(unsafe.Add(a, uint32(d)+3028)) = uint8(G)
	lQ = c + 3852
	*(*int32)(unsafe.Add(a, uint32(d)+3024)) = lQ
	*(*int32)(unsafe.Add(a, uint32(d)+3020)) = lQ
	*(*uint8)(unsafe.Add(a, uint32(d)+3016)) = uint8(G)
	lR = c + 3840
	*(*int32)(unsafe.Add(a, uint32(d)+3012)) = lR
	*(*int32)(unsafe.Add(a, uint32(d)+3008)) = lR
	*(*uint8)(unsafe.Add(a, uint32(d)+3004)) = uint8(G)
	lS = c + 3828
	*(*int32)(unsafe.Add(a, uint32(d)+3000)) = lS
	*(*int32)(unsafe.Add(a, uint32(d)+2996)) = lS
	*(*uint8)(unsafe.Add(a, uint32(d)+2992)) = uint8(G)
	lT = c + 3816
	*(*int32)(unsafe.Add(a, uint32(d)+2988)) = lT
	*(*int32)(unsafe.Add(a, uint32(d)+2984)) = lT
	*(*uint8)(unsafe.Add(a, uint32(d)+2980)) = uint8(G)
	lU = c + 3804
	*(*int32)(unsafe.Add(a, uint32(d)+2976)) = lU
	*(*int32)(unsafe.Add(a, uint32(d)+2972)) = lU
	*(*uint8)(unsafe.Add(a, uint32(d)+2968)) = uint8(G)
	lV = c + 3792
	*(*int32)(unsafe.Add(a, uint32(d)+2964)) = lV
	*(*int32)(unsafe.Add(a, uint32(d)+2960)) = lV
	*(*uint8)(unsafe.Add(a, uint32(d)+2956)) = uint8(G)
	lW = c + 3780
	*(*int32)(unsafe.Add(a, uint32(d)+2952)) = lW
	*(*int32)(unsafe.Add(a, uint32(d)+2948)) = lW
	yw = m.G0
	du = yw - lG
	m.G0 = du
	yx = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	lX = Fn918(m, yx, 1, du+8)
	a = m.M
	b = m.StepsLeft
	if lX != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	wA = *(*int64)(unsafe.Add(a, uint32(du)+8))
	wB = 1000000000
	wC = base.I64_div_u_s(wA, wB)
	*(*int64)(unsafe.Add(a, uint32(D))) = wC
	Km = wA - wC*wB
	*(*uint32)(unsafe.Add(a, uint32(D)+8)) = uint32(Km)
dk:
	m.G0 = du + 16
	Kn = int64(*(*int32)(unsafe.Add(a, uint32(D)+8)))
	Ko = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(d)+3168)) = Kn + Ko*1000000000
	yz = m.G0
	dv = yz - 16
	m.G0 = dv
	yA = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	lY = Fn918(m, yA, 1, dv+8)
	a = m.M
	b = m.StepsLeft
	if lY != 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	wD = *(*int64)(unsafe.Add(a, uint32(dv)+8))
	wE = 1000000000
	wF = base.I64_div_u_s(wD, wE)
	*(*int64)(unsafe.Add(a, uint32(D))) = wF
	Kp = wD - wF*wE
	*(*uint32)(unsafe.Add(a, uint32(D)+8)) = uint32(Kp)
dm:
	m.G0 = dv + 16
	Kq = int64(*(*int32)(unsafe.Add(a, uint32(D)+8)))
	Kr = *(*int64)(unsafe.Add(a, uint32(D)))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+3200)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+3196)) = 99
	*(*int64)(unsafe.Add(a, uint32(d)+3188)) = Q
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+3186)) = uint8(bF)
	*(*uint16)(unsafe.Add(a, uint32(d)+3184)) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(d)+3208)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+3216)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+3224)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+3232)) = Q
	*(*uint8)(unsafe.Add(a, uint32(d)+3240)) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(d)+3244)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+3252)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+3260)) = Q
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = 65536
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = Q
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(d)+3176)) = Kq + Kr*1000000000
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = Q
	yC = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = yC
	lZ = 4096
	yD = m.G0
	cA = yD - 16
	m.G0 = cA
	yE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if yE != 0 {
		goto ap
	}
dn:
	yH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if yH != 0 {
		goto aq
	}
do:
	yK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if yK != 0 {
		goto ar
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = lZ
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = lZ
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = fP
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = fP
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = fP
	m.G0 = cA + 16
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = 0
	kj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = kj
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = kj
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = kj
	yN = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = yN
	me = 4096
	yO = m.G0
	cB = yO - 16
	m.G0 = cB
	yP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if yP != 0 {
		goto as
	}
dq:
	yS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	if yS != 0 {
		goto at
	}
dr:
	yV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if yV != 0 {
		goto au
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = me
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = me
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = fT
	m.G0 = cB + 16
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = 0
	kk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = kk
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = kk
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = kk
	yY = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = yY
	mr = 4096
	yZ = m.G0
	cC = yZ - 16
	m.G0 = cC
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	if y0 != 0 {
		goto av
	}
dt:
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	if y3 != 0 {
		goto aw
	}
du:
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	if y6 != 0 {
		goto ax
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = mr
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = mr
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = fX
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = fX
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = fX
	m.G0 = cC + 16
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = 34359738368
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = S
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = 27
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = S
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = c + 4324
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = uint8(S)
	base.MemoryFill(m, c+4460, S, int32(525))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = 1103806595072
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = S
	dl = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = dl
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = dl
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = c + 5056
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = c + 5108
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = dl
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = c + 5152
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = c + 5196
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = S
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = dl
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = c + 5252
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = uint8(S)
	y9 = m.G0
	bG = y9 - 32
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = w
	Ks = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = Ks
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = w
	Kt = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))) = Kt
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = w
	Ku = *(*int64)(unsafe.Add(a, uint32(bG)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = Ku
	za = m.G0
	bH = za - 32
	kl = 0
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = kl
	Kv = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = Kv
	*(*int64)(unsafe.Add(a, uint32(bH)+16)) = kl
	Kw = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = Kw
	*(*int64)(unsafe.Add(a, uint32(bH)+24)) = kl
	Kx = *(*int64)(unsafe.Add(a, uint32(bH)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = Kx
	zb = m.G0
	bI = zb - 32
	km = 0
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = km
	Ky = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = Ky
	*(*int64)(unsafe.Add(a, uint32(bI)+16)) = km
	Kz = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = Kz
	*(*int64)(unsafe.Add(a, uint32(bI)+24)) = km
	KA = *(*int64)(unsafe.Add(a, uint32(bI)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = KA
	wG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = wG
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = uint8(dw)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = 1
	zc = 66
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = uint8(zc)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))) = uint8(dw)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))) = wG
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = c + 3768
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = 25399620
	mE = c + 5380
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = mE
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))) = mE
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183]))) = d
	zd = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if zd == 1 {
		goto dw
	}
	mI = dw
dx:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = l
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = uint8(j)
	kn = 1
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = kn
	zf = 11
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = uint8(zf)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = uint8(mI)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = 3
	zg = 30
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = uint8(zg)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = 25400000
	mJ = c + 5452
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))) = mJ
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))) = mJ
	mK = c + 5516
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))) = mK
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))) = mK
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[205]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[206]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207]))) = 25404632
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[208]))) = 9223372036854775807
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211]))) = j
	mL = c + 5636
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212]))) = mL
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213]))) = mL
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))) = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[215]))) = uint8(j)
	zh = 56
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = uint8(zh)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = uint8(j)
	zi = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))) = uint8(zi)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[220]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[221]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[224]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = kn
	zj = 66
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = uint8(zj)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = uint8(j)
	mM = c + 5700
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = mM
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229]))) = mM
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230]))) = 25403964
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))) = uint8(j)
	zk = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[235]))) = uint8(zk)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = kn
	mN = c + 5764
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))) = mN
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))) = mN
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = 25404004
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))) = 25399960
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = j
	ko = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[248]))) = ko
	zl = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))) = uint8(zl)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[252]))) = l
	fh = 27
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[253]))) = fh
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[254]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[256]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[257]))) = l
	zm = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[258]))) = uint8(zm)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[261]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[262]))) = fh
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[263]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[264]))) = ko
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267]))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[268]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[269]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[270]))) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[272]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[273]))) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[274]))) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[275]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[276]))) = 99
	zn = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[277]))) = uint16(zn)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[278]))) = uint8(j)
	base.MemoryFill(m, c+6040, j, int32(504))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[279]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280]))) = 99
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[281]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[282]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[283]))) = l
	kp = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[284]))) = kp
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[286]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[287]))) = fh
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[288]))) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[289]))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290]))) = c + 6636
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[291]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[292]))) = ko
	wH = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[293]))) = wH
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[294]))) = kp
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295]))) = c + 6704
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[296]))) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297]))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[298]))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[299]))) = kp
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[300]))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301]))) = c + 6804
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[302]))) = wH
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303]))) = j
	m.StepsLeft = b - 1
	mO = Fn926(m, 8547919)
	a = m.M
	b = m.StepsLeft
	if mO == j {
		goto ay
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	if mP == 0 {
		goto ay
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[277]))) = uint8(base.B2i32(mP == 49))
ay:
	m.StepsLeft = b - 1
	mQ = Fn926(m, 8546278)
	a = m.M
	b = m.StepsLeft
	if mQ == 0 {
		goto az
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	if mR == 0 {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[304]))) = uint8(base.B2i32(mR == 49))
az:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305]))) = aF
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[306]))) = z
	by = 27
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[307]))) = by
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[308]))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309]))) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[310]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[311]))) = by
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[312]))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313]))) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[314]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[315]))) = by
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[316]))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317]))) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[318]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[319]))) = by
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[320]))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321]))) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[322]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[323]))) = by
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[324]))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325]))) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[326]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[327]))) = by
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[328]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[329]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[330]))) = by
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331]))) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[332]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[333]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[334]))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[335]))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[336]))) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[337]))) = c + 5824
	mS = c + 7144
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338]))) = mS
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[339]))) = mS
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[340]))) = uint16(aF)
	zo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[341]))) = uint8(zo)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[342]))) = uint8(aF)
	zp = *(*int32)(unsafe.Add(a, uint32(d)+2816))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[343]))) = zp
	KW = *(*float64)(unsafe.Add(a, uint32(d)+2824))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[344]))) = KW
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[345]))) = d
	zq = m.G0
	bJ = zq - 32
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = z
	KB = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[346]))) = KB
	*(*int64)(unsafe.Add(a, uint32(bJ)+16)) = z
	KC = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[347]))) = KC
	*(*int64)(unsafe.Add(a, uint32(bJ)+24)) = z
	KD = *(*int64)(unsafe.Add(a, uint32(bJ)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[348]))) = KD
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[349]))) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[350]))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[351]))) = fi
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[352]))) = 27
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[353]))) = fi
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[354]))) = fi
	zr = m.G0
	dy = zr - 16
	m.G0 = dy
	zs = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	mT = Fn918(m, zs, 1, dy+8)
	a = m.M
	b = m.StepsLeft
	if mT != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	wI = *(*int64)(unsafe.Add(a, uint32(dy)+8))
	wJ = 1000000000
	wK = base.I64_div_u_s(wI, wJ)
	*(*int64)(unsafe.Add(a, uint32(D))) = wK
	KE = wI - wK*wJ
	*(*uint32)(unsafe.Add(a, uint32(D)+8)) = uint32(KE)
dz:
	m.G0 = dy + 16
	KF = int64(*(*int32)(unsafe.Add(a, uint32(D)+8)))
	KG = *(*int64)(unsafe.Add(a, uint32(D)))
	wL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[355]))) = wL
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[356]))) = wL
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[357]))) = KF + KG*1000000000
	m.G0 = D + 16
	goto cP
cM:
	k3 = 28
	goto cN
cO:
	xP = m.G0
	Z = xP - 48
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = cf
	Kd = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = Kd
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cf
	Ke = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = Ke
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = cf
	Kf = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = Kf
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = cf
	Kg = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(ba)+24)) = Kg
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = cf
	Kh = *(*int64)(unsafe.Add(a, uint32(Z)+32))
	*(*int64)(unsafe.Add(a, uint32(ba)+32)) = Kh
	*(*int64)(unsafe.Add(a, uint32(Z)+40)) = cf
	Ki = *(*int64)(unsafe.Add(a, uint32(Z)+40))
	*(*int64)(unsafe.Add(a, uint32(ba)+40)) = Ki
	if cu == 0 {
		goto aA
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = k4 & 2147483647
	if 0 <= k4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = -1
aA:
	m.G0 = fz + 16
	goto cT
cU:
	xT = m.G1
	*(*int32)(unsafe.Add(a, uint32(xT+40))) = k6
	goto cV
c1:
	m.StepsLeft = b - 1
	Fn990(m, 8513226)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611551
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	cv = 0
	goto n
cX:
	xX = *(*int32)(unsafe.Add(a, _consts[358]))
	cv = xX
	goto n
cY:
	xZ = *(*int32)(unsafe.Add(a, _consts[72]))
	cv = xZ
	goto n
cZ:
	lb = k9
	goto c0
c2:
	*(*int32)(unsafe.Add(a, uint32(bo)+72)) = 10
	goto c3
c9:
	m.StepsLeft = b - 1
	Fn990(m, 8513226)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611551
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	cw = 0
	goto o
c5:
	ya = *(*int32)(unsafe.Add(a, _consts[358]))
	cw = ya
	goto o
c6:
	yc = *(*int32)(unsafe.Add(a, _consts[72]))
	cw = yc
	goto o
c7:
	lg = le
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(bq)+72)) = 10
	goto db
p:
	m.StepsLeft = b - 1
	Fn929(m, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = cx
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, o+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = ds
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, o - -64)
	a = m.M
	b = m.StepsLeft
	goto p
an:
	*(*int32)(unsafe.Add(a, uint32(o)+112)) = cx
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, o+112)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = ds
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, o+96)
	a = m.M
	b = m.StepsLeft
	goto p
de:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = cx
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, o+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ds
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, o+32)
	a = m.M
	b = m.StepsLeft
	goto p
dd:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601710
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cx
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, o)
	a = m.M
	b = m.StepsLeft
	goto p
df:
	yr = 1
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(yr)
	goto ao
dh:
	fH = lq
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = fH + 1
	fI = int32(*(*int8)(unsafe.Add(a, uint32(fH))))
	lr = fI & 255
	if base.B2i32(lr == 32)|base.B2i32(4294967290 < uint32(fI-14)) != 0 {
		fH = dt
		goto dA
	}
	ls = 1
	switch lr - 43 {
	case 0:
		lt = ls
		goto aB
	default:
	case 2:
		goto dB
	}
	lu = dt - 1
	lv = fI
	lw = ls
dC:
	lx = 0
	ly = lv - 48
	if uint32(ly) <= 9 {
		goto dD
	}
	fK = lx
dE:
	if lw != 0 {
		goto dF
	}
	lE = fK
dG:
	lF = base.B2i32(lE != 0)
	goto di
aB:
	yt = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	lu = dt
	lv = yt
	lw = lt
	goto dC
dB:
	lt = 0
	goto aB
dD:
	fJ = lu + 1
	lz = ly
	lA = lx
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lB = 10
	lC = lA*lB - lz
	yu = int32(*(*int8)(unsafe.Add(a, uint32(fJ))))
	lD = yu - 48
	if uint32(lD) < uint32(lB) {
		fJ = fJ + 1
		lz = lD
		lA = lC
		goto dH
	}
	fK = lC
	goto dE
dF:
	lE = 0 - fK
	goto dG
dj:
	yy = m.G1
	*(*int32)(unsafe.Add(a, uint32(yy+40))) = lX
	goto dk
dl:
	yB = m.G1
	*(*int32)(unsafe.Add(a, uint32(yB+40))) = lY
	goto dm
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = l2
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = l3
	if l4 != 0 {
		goto dI
	}
	l5 = l3
dJ:
	if l5 == 0 {
		goto dK
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fM)
	a = m.M
	b = m.StepsLeft
	yG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if yG != 0 {
		goto ap
	}
	goto dn
dI:
	m.StepsLeft = b - 1
	Fn2133(m, l4)
	a = m.M
	b = m.StepsLeft
	yF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	l5 = yF
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = 0
	goto dL
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = l6
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = l7
	if l8 != 0 {
		goto dM
	}
	l9 = l7
dN:
	if l9 == 0 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fN)
	a = m.M
	b = m.StepsLeft
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if yJ != 0 {
		goto aq
	}
	goto do
dM:
	m.StepsLeft = b - 1
	Fn2133(m, l8)
	a = m.M
	b = m.StepsLeft
	yI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	l9 = yI
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = 0
	goto dP
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ma
	mc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = mb
	if mc != 0 {
		goto dQ
	}
	md = mb
dR:
	if md == 0 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fO)
	a = m.M
	b = m.StepsLeft
	yM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if yM != 0 {
		goto ar
	}
	goto dp
dQ:
	m.StepsLeft = b - 1
	Fn2133(m, mc)
	a = m.M
	b = m.StepsLeft
	yL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	md = yL
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = 0
	goto dT
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mf
	mh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = mg
	if mh != 0 {
		goto dU
	}
	mi = mg
dV:
	if mi == 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fQ)
	a = m.M
	b = m.StepsLeft
	yR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if yR != 0 {
		goto as
	}
	goto dq
dU:
	m.StepsLeft = b - 1
	Fn2133(m, mh)
	a = m.M
	b = m.StepsLeft
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	mi = yQ
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = 0
	goto dX
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = mj
	ml = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = mk
	if ml != 0 {
		goto dY
	}
	mm = mk
dZ:
	if mm == 0 {
		goto d0
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fR)
	a = m.M
	b = m.StepsLeft
	yU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	if yU != 0 {
		goto at
	}
	goto dr
dY:
	m.StepsLeft = b - 1
	Fn2133(m, ml)
	a = m.M
	b = m.StepsLeft
	yT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	mm = yT
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = 0
	goto d1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = mn
	mp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = mo
	if mp != 0 {
		goto d2
	}
	mq = mo
d3:
	if mq == 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fS)
	a = m.M
	b = m.StepsLeft
	yX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if yX != 0 {
		goto au
	}
	goto ds
d2:
	m.StepsLeft = b - 1
	Fn2133(m, mp)
	a = m.M
	b = m.StepsLeft
	yW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	mq = yW
	goto d3
d4:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = 0
	goto d5
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = ms
	mu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = mt
	if mu != 0 {
		goto d6
	}
	mv = mt
d7:
	if mv == 0 {
		goto d8
	}
d9:
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fU)
	a = m.M
	b = m.StepsLeft
	y2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	if y2 != 0 {
		goto av
	}
	goto dt
d6:
	m.StepsLeft = b - 1
	Fn2133(m, mu)
	a = m.M
	b = m.StepsLeft
	y1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	mv = y1
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = 0
	goto d9
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = mw
	my = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = mx
	if my != 0 {
		goto ea
	}
	mz = mx
eb:
	if mz == 0 {
		goto ec
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fV)
	a = m.M
	b = m.StepsLeft
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	if y5 != 0 {
		goto aw
	}
	goto du
ea:
	m.StepsLeft = b - 1
	Fn2133(m, my)
	a = m.M
	b = m.StepsLeft
	y4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	mz = y4
	goto eb
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = 0
	goto ed
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = mA
	mC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = mB
	if mC != 0 {
		goto ee
	}
	mD = mB
ef:
	if mD == 0 {
		goto eg
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, fW)
	a = m.M
	b = m.StepsLeft
	y8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	if y8 != 0 {
		goto ax
	}
	goto dv
ee:
	m.StepsLeft = b - 1
	Fn2133(m, mC)
	a = m.M
	b = m.StepsLeft
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	mD = y7
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = 0
	goto eh
dw:
	mF = *(*int32)(unsafe.Add(a, _consts[359]))
	if mF == 0 {
		goto ei
	}
	mH = mF
ej:
	mI = base.B2i32(1 < uint32(mH))
	goto dx
ei:
	dx = int32(*(*int16)(unsafe.Add(a, _consts[360])))
	if dx != 0 {
		goto ek
	}
	ze = m.G1
	*(*int32)(unsafe.Add(a, uint32(ze+40))) = 28
	bd = -1
f:
	if bd <= 1 {
		goto el
	}
	fY = bd
em:
	*(*int32)(unsafe.Add(a, _consts[359])) = fY
	mH = fY
	goto ej
ek:
	if -2 < dx {
		goto en
	}
	switch dx&255 - 1 {
	case 0:
		mG = 200809
		goto eo
	case 1:
		goto ep
	default:
	case 3:
		goto eq
	case 5, 6:
		goto er
	case 9:
		goto es
	case 10:
		goto et
	}
en:
	mG = dx
eo:
	bd = mG
	goto f
es:
	bd = 0
	goto f
er:
	bd = 1
	goto f
et:
	bd = 2147483647
	goto f
eq:
	bd = 65536
	goto f
ep:
	bd = 131072
	goto f
el:
	fY = 1
	goto em
dy:
	zt = m.G1
	*(*int32)(unsafe.Add(a, uint32(zt+40))) = mT
	goto dz
cQ:
	mU = 2
	goto cR
cc:
	mY = -5
	goto cd
ce:
	m.StepsLeft = b - 1
	zA = Fn5612(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, zA)
	a = m.M
	b = m.StepsLeft
	dk = f0
	goto j
cf:
	mZ = c + 5824
	goto cg
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	m2 = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = m2
	m4 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = m3
	if m4 != 0 {
		goto eu
	}
	m5 = m3
ev:
	if m5 == 0 {
		goto ew
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, f1)
	a = m.M
	b = m.StepsLeft
	zH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if zH != 0 {
		goto af
	}
	goto ch
eu:
	m.StepsLeft = b - 1
	Fn2133(m, m4)
	a = m.M
	b = m.StepsLeft
	zG = *(*int32)(unsafe.Add(a, uint32(A)))
	m5 = zG
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	goto ex
ci:
	cE = e + 1052
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(cE))) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = m6
	m8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = m7
	if m8 != 0 {
		goto ez
	}
	m9 = m7
eA:
	if m9 == 0 {
		goto eB
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, f2)
	a = m.M
	b = m.StepsLeft
	zK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if zK != 0 {
		goto ey
	}
	goto cj
ez:
	m.StepsLeft = b - 1
	Fn2133(m, m8)
	a = m.M
	b = m.StepsLeft
	zJ = *(*int32)(unsafe.Add(a, uint32(cE)))
	m9 = zJ
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	goto eC
ck:
	cF = e + 1060
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	na = 0
	*(*int32)(unsafe.Add(a, uint32(cF))) = na
	nb = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = na
	nc = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = nb
	if nc != 0 {
		goto eE
	}
	nd = nb
eF:
	if nd == 0 {
		goto eG
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, f3)
	a = m.M
	b = m.StepsLeft
	zN = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if zN != 0 {
		goto eD
	}
	goto cl
eE:
	m.StepsLeft = b - 1
	Fn2133(m, nc)
	a = m.M
	b = m.StepsLeft
	zM = *(*int32)(unsafe.Add(a, uint32(cF)))
	nd = zM
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 0
	goto eH
cm:
	bN = e + 1312
	m.StepsLeft = b - 1
	nh = Fn1023(m, aN, 8434352)
	a = m.M
	b = m.StepsLeft
	if nh != 0 {
		goto eI
	}
eJ:
	m.StepsLeft = b - 1
	nk = Fn1023(m, aN, 8408847)
	a = m.M
	b = m.StepsLeft
	if nk == 0 {
		goto k
	}
	cH = nk
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH != aN {
		goto eL
	}
eM:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+19)))
	if base.B2i32(nl == 0)|base.B2i32(nl == 44) != 0 {
		goto eN
	}
eO:
	m.StepsLeft = b - 1
	nm = Fn1023(m, cH+19, 8408847)
	a = m.M
	b = m.StepsLeft
	if nm != 0 {
		cH = nm
		goto eK
	}
k:
	m.StepsLeft = b - 1
	nn = Fn1023(m, aN, 8465834)
	a = m.M
	b = m.StepsLeft
	if nn == 0 {
		goto aC
	}
	cI = nn
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cI != aN {
		goto eQ
	}
eR:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+9)))
	if base.B2i32(no == 0)|base.B2i32(no == 44) != 0 {
		goto eS
	}
eT:
	m.StepsLeft = b - 1
	np = Fn1023(m, cI+9, 8465834)
	a = m.M
	b = m.StepsLeft
	if np != 0 {
		cI = np
		goto eP
	}
aC:
	m.StepsLeft = b - 1
	nq = Fn1023(m, aN, 8466761)
	a = m.M
	b = m.StepsLeft
	if nq != 0 {
		goto eU
	}
eV:
	goto cn
eN:
	zR = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	if zR != 3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+44)) = 1
	goto k
eW:
	zQ = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	if zQ != 3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+44)) = 0
	goto k
eI:
	cG = nh
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG != aN {
		goto eY
	}
eZ:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+15)))
	if base.B2i32(ni == 0)|base.B2i32(ni == 44) != 0 {
		goto eW
	}
e0:
	m.StepsLeft = b - 1
	nj = Fn1023(m, cG+15, 8434352)
	a = m.M
	b = m.StepsLeft
	if nj != 0 {
		cG = nj
		goto eX
	}
	goto eJ
eY:
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(cG-1))))
	if zO != 44 {
		goto e0
	}
	goto eZ
eL:
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(cH-1))))
	if zP != 44 {
		goto eO
	}
	goto eM
eS:
	zT = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = zT + 1
	goto aC
eQ:
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(cI-1))))
	if zS != 44 {
		goto eT
	}
	goto eR
e1:
	zV = *(*int32)(unsafe.Add(a, _consts[361]))
	if zV < 0 {
		goto e2
	}
	zW = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(zW+52)+20))
	zX = *(*int32)(unsafe.Add(a, _consts[361]))
	if f5 == zX&-1073741825 {
		goto e3
	}
	zY = 25926236
	nt = 0
	zZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[361])), base.Ui32(nt), base.Ui32(f5)))
	if zZ == nt {
		goto aD
	}
	nu = 0
	nv = f5 | 1073741824
	nw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[361])), base.Ui32(nu), base.Ui32(nv)))
	if nw == nu {
		goto aD
	}
	bO = nw
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO&1073741824 == 0 {
		goto e5
	}
	ny = bO
e6:
	m.StepsLeft = b - 1
	Fn1032(m, zY, 0, ny)
	a = m.M
	b = m.StepsLeft
e7:
	z1 = 0
	nz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[361])), base.Ui32(z1), base.Ui32(nv)))
	if nz != 0 {
		bO = nz
		goto e4
	}
aD:
	nA = 1
e8:
	nB = nA
e9:
	nC = 0
	nD = 8579990
	m.StepsLeft = b - 1
	nE = Fn1018(m, nD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z2 = Fn985(m, nD, 1, nE, 25926168)
	a = m.M
	b = m.StepsLeft
	if z2 != nE {
		goto fa
	}
	nF = nC
fb:
	if nF < 0 {
		goto aE
	}
	z3 = *(*int32)(unsafe.Add(a, _consts[362]))
	if z3 == 10 {
		goto aF
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[363]))
	z4 = *(*int32)(unsafe.Add(a, _consts[364]))
	if f6 == z4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[363])) = f6 + 1
	z5 = 10
	*(*uint8)(unsafe.Add(a, uint32(f6))) = uint8(z5)
aE:
	if base.B2i32(nB == nC) == 0 {
		goto fc
	}
fd:
	goto m
eU:
	cJ = nq
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ != aN {
		goto ff
	}
fg:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+4)))
	if base.B2i32(nr == 0)|base.B2i32(nr == 44) != 0 {
		goto e1
	}
fh:
	m.StepsLeft = b - 1
	ns = Fn1023(m, cJ+4, 8466761)
	a = m.M
	b = m.StepsLeft
	if ns != 0 {
		cJ = ns
		goto fe
	}
	goto eV
ff:
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ-1))))
	if zU != 44 {
		goto fh
	}
	goto fg
e2:
	nB = 0
	goto e9
e3:
	nA = 0
	goto e8
e5:
	nx = bO | 1073741824
	z0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[361])), base.Ui32(bO), base.Ui32(nx)))
	if bO != z0 {
		goto e7
	}
	ny = nx
	goto e6
fa:
	nF = -1
	goto fb
aF:
	m.StepsLeft = b - 1
	z6 = Fn975(m, 25926168, 10)
	a = m.M
	b = m.StepsLeft
	goto aE
fc:
	z7 = 25926236
fi:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[361]))
	z8 = 0
	z9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[361])), base.Ui32(f7), base.Ui32(z8)))
	if f7 != z9 {
		goto fi
	}
	if f7&1073741824 != 0 {
		goto fj
	}
fk:
	goto fd
fj:
	Aa = base.AtomicNotify(m, z7, int32(0), int32(1))
	goto fk
fl:
	if gj == 0 {
		goto fm
	}
	AH = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if AH == 1 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	dU = 0
	CB = m.G0
	N = CB - 16
	m.G0 = N
	CC = m.G1
	h = c + 832
	*(*int32)(unsafe.Add(a, uint32(CC+160))) = c + 840
	CD = m.G0
	u = CD - 32
	m.G0 = u
	CE = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if CE == dU {
		goto fp
	}
	pC = *(*int32)(unsafe.Add(a, uint32(h)+2856))
	CP = *(*int32)(unsafe.Add(a, _consts[365]))
	pD = *(*int32)(unsafe.Add(a, uint32(CP)))
	pE = int32(uint32(pD) >> 1)
	if uint32(pC) < uint32(pE) {
		goto fq
	}
	hd = pE
fr:
	*(*int32)(unsafe.Add(a, uint32(h)+2860)) = hd
	pF = *(*int32)(unsafe.Add(a, uint32(h)+2848))
	KX = *(*float64)(unsafe.Add(a, uint32(h)+2840))
	he = base.I32_trunc_sat_f64_u(base.F64_mul(KX, base.F64_convert_i32_u(pD)))
	if uint32(pF) < uint32(he) {
		goto fs
	}
	pG = he
ft:
	if he != 0 {
		goto fu
	}
	dY = 1
fv:
	*(*int32)(unsafe.Add(a, uint32(h)+2852)) = dY
	pH = 25954296
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = pH
	pI = u + 24
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = pI
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 4294967296
	m.StepsLeft = b - 1
	pJ = Fn1044(m, pH)
	a = m.M
	b = m.StepsLeft
	if pJ != 0 {
		dj = pJ
		goto q
	}
	pK = hd + 2
	if uint32(pK) < uint32(dY) {
		goto fw
	}
	bs = pK
fx:
	cV = *(*int32)(unsafe.Add(a, _consts[365]))
	CQ = *(*int32)(unsafe.Add(a, uint32(cV)+320))
	if uint32(CQ) < uint32(bs) {
		goto fy
	}
fz:
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+377)))
	if CT != 1 {
		goto r
	}
	hf = *(*int32)(unsafe.Add(a, _consts[366]))
	CU = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	if uint32(bs) <= uint32(CU) {
		goto r
	}
	m.StepsLeft = b - 1
	CV = Fn6643(m, hf, bs)
	a = m.M
	b = m.StepsLeft
	if CV == 0 {
		goto r
	}
	CW = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = CW
r:
	CX = *(*int32)(unsafe.Add(a, _consts[365]))
	bX = *(*int32)(unsafe.Add(a, uint32(CX)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(h)+2852))
	if uint32(bX) < uint32(pM) {
		goto fA
	}
	pN = pM
fB:
	*(*int32)(unsafe.Add(a, uint32(h)+2852)) = pN
	if uint32(bX) < uint32(bs) {
		goto fC
	}
	pO = bs
fD:
	*(*int32)(unsafe.Add(a, uint32(h)+2864)) = pO
	pP = bX - 2
	pQ = *(*int32)(unsafe.Add(a, uint32(h)+2860))
	if uint32(pP) < uint32(pQ) {
		goto fE
	}
	pR = pQ
fF:
	if uint32(bX) <= 1 {
		goto fG
	}
	pS = pR
fH:
	*(*int32)(unsafe.Add(a, uint32(h)+2860)) = pS
	aT = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hg = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	pT = dZ & 128
	CY = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	pU = dZ & 15
	if pU == hg {
		hi = hg
		hj = hg
		goto v
	}
	pV = m.G1
	d0 = pV + 52
	CZ = *(*int32)(unsafe.Add(a, uint32(d0)+20))
	pW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if CZ != pW&1073741823 {
		hn = 63
		goto w
	}
	if dZ&3 != 1 {
		goto aG
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if pX == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = pX - 1
	ho = 0
fI:
	if ho != 0 {
		p3 = ho
		goto aH
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if C2 != 0 {
		goto fJ
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if p2 == pI {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, p2)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = u + 32
	p4 = 0
	C9 = m.G0
	s = C9 - 32
	m.G0 = s
	Da = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[367]))))
	p5 = *(*int32)(unsafe.Add(a, uint32(h)+2860))
	p6 = 25954296
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = p6
	p7 = s + 20
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p7
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 4294967296
	m.StepsLeft = b - 1
	p8 = Fn1044(m, p6)
	a = m.M
	b = m.StepsLeft
	if p8 == p4 {
		goto fL
	}
	dj = p8
q:
	Jc = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jc+40))) = dj
	goto ac
co:
	nI = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(nI)
	Af = *(*int32)(unsafe.Add(a, _consts[368]))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = Af
	gd = base.I32_wrap_i64(base.I64_extend_i32_u(nI) * base.I64_extend_i32_u(int32(48)))
	m.StepsLeft = b - 1
	T = Fn1061(m, gd)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto aI
	}
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(T-4))))
	nJ = 0
	if base.B2i32(Ag&3 == nJ)|base.B2i32(gd == nJ) != 0 {
		goto aI
	}
	base.MemoryFill(m, T, int32(0), gd)
aI:
	if T == 0 {
		goto fM
	}
	nK = 0
	Ah = m.G0
	ge = Ah - 16
	m.G0 = ge
	cL = ge + 12
	*(*int32)(unsafe.Add(a, uint32(cL))) = nK
	gf = *(*int32)(unsafe.Add(a, _consts[7]))
	if base.B2i32(gf < nK)|base.B2i32(gf&2147483646 == 2) != 0 {
		goto fN
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = Ai&-2147483648 | gf
	nL = 0
fO:
	if nL == 0 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = gc + 16
	goto fl
fM:
	*(*int32)(unsafe.Add(a, uint32(e)+1264)) = 0
	gj = gb
	goto y
fQ:
	*(*int32)(unsafe.Add(a, uint32(e)+1264)) = T
	m.StepsLeft = b - 1
	r = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto fR
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 0
	gj = gb
	goto y
fN:
	nL = 28
	goto fO
fP:
	Aj = m.G0
	ab = Aj - 48
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = cj
	KK = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(T))) = KK
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cj
	KL = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = KL
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = cj
	KM = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = KM
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = cj
	KN = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = KN
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = cj
	KO = *(*int64)(unsafe.Add(a, uint32(ab)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = KO
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = cj
	KP = *(*int64)(unsafe.Add(a, uint32(ab)+40))
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = KP
	if cL == 0 {
		goto aJ
	}
	nM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = nM & 2147483647
	if 0 <= nM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
aJ:
	m.G0 = ge + 16
	goto fQ
fT:
	nX = 0
	gi = 1024
	base.MemoryFill(m, ac, nX, gi)
	*(*uint8)(unsafe.Add(a, uint32(ac)+1044)) = uint8(nX)
	*(*int32)(unsafe.Add(a, uint32(ac)+1040)) = ac + 128
	nY = ac + gi
	*(*int32)(unsafe.Add(a, uint32(ac)+1036)) = nY
	*(*int32)(unsafe.Add(a, uint32(ac)+1032)) = gi
	*(*int32)(unsafe.Add(a, uint32(ac)+1028)) = nY
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+1024)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r
	m.StepsLeft = b - 1
	L = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto fU
	}
fV:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+1384))
	*(*int32)(unsafe.Add(a, uint32(e)+1384)) = L
	if bR != 0 {
		goto fW
	}
	n3 = L
fX:
	gj = base.B2i32(n3 != 0)
	goto y
fR:
	Ak = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(Ak)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = e
	nN = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(nN)
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(nN)
	nO = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = nO
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = nO
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = r
	m.StepsLeft = b - 1
	ac = Fn1061(m, 1048)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto fT
	}
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = nP
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = nP
	if r != 0 {
		goto fY
	}
fZ:
	goto fS
fY:
	dA = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if dA != 0 {
		goto f0
	}
f1:
	aG = r + 12
	cM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cM == 0 {
		bP = cM
		goto z
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+8)))
	if An&1 != 0 {
		bP = cM
		goto z
	}
	E = cM
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = nQ
	Ap = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(nQ)+4)) = Ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = E
	nR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if nR != 0 {
		goto f3
	}
f4:
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if Ar != 0 {
		goto aK
	}
	gh = *(*int32)(unsafe.Add(a, uint32(E)))
	if gh == E {
		goto aK
	}
	As = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(As))) = gh
	At = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = At
aK:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cN == 0 {
		bP = cN
		goto z
	}
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+8)))
	if Au&1 == 0 {
		E = cN
		goto f2
	}
	bP = cN
z:
	if aG == bP {
		goto aL
	}
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if Av&1 != 0 {
		goto aL
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = bP
	Ax = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = Ax
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG))) = aG
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if cO == 0 {
		bQ = cO
		goto A
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+8)))
	if Ay&1 != 0 {
		bQ = cO
		goto A
	}
	cP = cO
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Az = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = nW
	AA = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	*(*int32)(unsafe.Add(a, uint32(nW)+4)) = AA
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if cQ == 0 {
		bQ = cQ
		goto A
	}
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if AB&1 == 0 {
		cP = cQ
		goto f5
	}
	bQ = cQ
A:
	if bQ == r {
		goto aM
	}
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if AC&1 != 0 {
		goto aM
	}
	AD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(AD))) = bQ
	AE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = AE
aM:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto fZ
f0:
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+1044)))
	if Al == 1 {
		goto f6
	}
f7:
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	goto f1
f6:
	Am = *(*int32)(unsafe.Add(a, uint32(dA)+1024))
	m.StepsLeft = b - 1
	Fn1062(m, Am)
	a = m.M
	b = m.StepsLeft
	goto f7
f3:
	dB = E + 16
	nS = nR
	nT = 0
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	if nU != 0 {
		goto f9
	}
	gg = nS
ga:
	nV = nT + 1
	if uint32(nV) < uint32(gg) {
		dB = dB + 4
		nS = gg
		nT = nV
		goto f8
	}
	goto f4
f9:
	m.StepsLeft = b - 1
	Fn1062(m, nU)
	a = m.M
	b = m.StepsLeft
	Aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gg = Aq
	goto ga
fU:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = dC
	fl = 56
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = dC
	*(*int64)(unsafe.Add(a, uint32(L)+20)) = fl
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = dC
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = fl
	*(*int64)(unsafe.Add(a, uint32(L)+52)) = fl
	dD = e | 1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = dD
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = dD
	goto fV
fW:
	nZ = *(*int32)(unsafe.Add(a, uint32(bR)+52))
	if nZ != 56 {
		goto gb
	}
gc:
	n0 = *(*int32)(unsafe.Add(a, uint32(bR)+36))
	if n0 != 56 {
		goto gd
	}
ge:
	n1 = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if n1 != 56 {
		goto gf
	}
gg:
	n2 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if n2 != 56 {
		goto gh
	}
gi:
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	AF = *(*int32)(unsafe.Add(a, uint32(e)+1384))
	n3 = AF
	goto fX
gb:
	m.StepsLeft = b - 1
	Fn1062(m, nZ)
	a = m.M
	b = m.StepsLeft
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn1062(m, n0)
	a = m.M
	b = m.StepsLeft
	goto ge
gf:
	m.StepsLeft = b - 1
	Fn1062(m, n1)
	a = m.M
	b = m.StepsLeft
	goto gg
gh:
	m.StepsLeft = b - 1
	Fn1062(m, n2)
	a = m.M
	b = m.StepsLeft
	goto gi
fm:
	m.StepsLeft = b - 1
	Fn6746(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	AG = Fn5612(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, AG)
	a = m.M
	b = m.StepsLeft
	dk = f0
	goto j
gj:
	if kf == 0 {
		goto gk
	}
	ff = 1024
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = ff
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = 4398046512128
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+1276)), uint32(ff))
	*(*int32)(unsafe.Add(a, uint32(e)+1040)) = ff
	*(*int32)(unsafe.Add(a, uint32(e)+1280)) = ff
	dk = e
	goto j
aN:
	Jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jo+40))) = wg
	goto ac
gl:
	Jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jn+40))) = kc
	goto i
B:
	goto gj
fn:
	f = *(*int32)(unsafe.Add(a, _consts[365]))
	AI = m.G0
	x = AI - 32
	m.G0 = x
	n4 = 25954296
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n4
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4294967296
	n5 = x + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n5
	m.StepsLeft = b - 1
	n6 = Fn1044(m, n4)
	a = m.M
	b = m.StepsLeft
	if n6 == 0 {
		goto gm
	}
	wg = n6
	goto aN
gn:
	if bW == 0 {
		kf = fm
		goto B
	}
	goto fo
gp:
	CA = m.G1
	*(*int32)(unsafe.Add(a, uint32(CA+40))) = g1
	goto i
gq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620037
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609046
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609046
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gT = 0
	dR = *(*int32)(unsafe.Add(a, uint32(aR)))
	pe = dR & 128
	Cq = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	pf = dR & 15
	if pf == gT {
		gV = gT
		gW = gT
		goto C
	}
	pg = m.G1
	dS = pg + 52
	Cr = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	ph = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if Cr != ph&1073741823 {
		g0 = 63
		goto D
	}
	if dR&3 != 1 {
		goto aO
	}
	pi = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if pi == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = pi - 1
	g1 = 0
gt:
	if g1 != 0 {
		goto gp
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Cu != 0 {
		goto gu
	}
gv:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	po = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n5 != po {
		goto gw
	}
gx:
	m.G0 = x + 32
	goto gn
E:
	oO = f + 248
	oP = f + 300
	oQ = f + 328
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(oP)))
	if Bz == oP {
		goto aP
	}
	oR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BA = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if uint32(oR) <= uint32(BA) {
		goto aP
	}
	BB = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if oR != BB {
		goto a
	}
aP:
	BC = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if BC == 0 {
		goto aQ
	}
	oS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(oS) <= uint32(BD) {
		goto aQ
	}
	BE = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if oS != BE {
		goto a
	}
aQ:
	BF = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if BF == 0 {
		goto aR
	}
	oT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if uint32(oT) <= uint32(BG) {
		goto aR
	}
	BH = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if oT != BH {
		goto a
	}
aR:
	BI = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if BI == 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(gF) <= 1 {
		goto gs
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if 20 < uint32(BJ) {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dL == 0 {
		goto s
	}
	BK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(dL) < uint32(gF) {
		goto gz
	}
	oU = gF
gA:
	if uint32(oU) <= uint32(BK) {
		goto s
	}
	BL = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if dL != BL {
		goto a
	}
s:
	BM = *(*int32)(unsafe.Add(a, uint32(f)+240))
	if BM == 0 {
		goto aS
	}
	BN = *(*int32)(unsafe.Add(a, uint32(f)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(gG) < uint32(oV) {
		goto gB
	}
	oW = oV
gC:
	if uint32(oW) <= uint32(BN) {
		goto aS
	}
	BO = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if 1 < uint32(gG-BO) {
		goto a
	}
aS:
	BP = *(*int32)(unsafe.Add(a, uint32(f)+264))
	if BP == 0 {
		goto aT
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(f)+72))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(gH) < uint32(oX) {
		goto gD
	}
	oY = oX
gE:
	if uint32(oY) <= uint32(BQ) {
		goto aT
	}
	BR = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if 1 < uint32(gH-BR) {
		goto a
	}
aT:
	BS = *(*int32)(unsafe.Add(a, uint32(oO)))
	if BS == oO {
		goto aU
	}
	BT = *(*int32)(unsafe.Add(a, uint32(f)+68))
	gI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(gI) < uint32(oZ) {
		goto gF
	}
	o0 = oZ
gG:
	if uint32(o0) <= uint32(BT) {
		goto aU
	}
	BU = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if 1 < uint32(gI-BU) {
		goto a
	}
aU:
	BV = *(*int32)(unsafe.Add(a, uint32(f)+280))
	if BV == 0 {
		goto aV
	}
	BW = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if BW != 0 {
		goto aV
	}
	BX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if BX != BY {
		goto a
	}
aV:
	BZ = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if BZ == 0 {
		goto aW
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if B0 != 0 {
		goto aW
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B2 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if B1 != B2 {
		goto a
	}
aW:
	B3 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if B3 == 0 {
		goto gH
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(dM) <= 1 {
		goto gr
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(bT) < uint32(dM) {
		goto gI
	}
	o1 = dM
gJ:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if 20 < uint32(dN) {
		goto gK
	}
	gJ = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(base.F64_convert_i32_u(dM), float64(3))))
gL:
	if gJ == 0 {
		dO = dN
		bU = bT
		goto F
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(gJ) <= uint32(B6) {
		dO = dN
		bU = bT
		goto F
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if bT != B7 {
		goto a
	}
	dO = dN
	bU = bT
F:
	if dO == 0 {
		goto aX
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if B8 != 0 {
		goto aX
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if 1 < uint32(bU-B9) {
		goto a
	}
aX:
	dP = 0
	Ca = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if base.B2i32(Ca == dP)|base.B2i32(bU == dP) != 0 {
		gK = dP
		goto aY
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if Cb != 0 {
		gK = dP
		goto aY
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(f)+76))
	gK = base.B2i32(bU != Cc)
aY:
	if gK != 0 {
		goto a
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(f)+316))
	if Cd == 0 {
		goto gM
	}
a:
	w3 = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = w3
	o2 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	Ce = m.G0
	aQ = Ce - 32
	m.G0 = aQ
	kv = *(*int64)(unsafe.Add(a, uint32(x+24)))
	if kv == w3 {
		goto gN
	}
	w4 = 0
	if w4 < kv {
		goto gO
	}
	w5 = w4
gP:
	xi = base.F64_div(base.F64_convert_i64_u(w5), float64(1e+09))
	kC = float64(1000)
	KS = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(xi, kC), kC), kC)), int64(1000000000))
	m.StepsLeft = b - 1
	Cg = Fn914(m, 25349928, aQ+16)
	a = m.M
	b = m.StepsLeft
	if Cg != 0 {
		goto gQ
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if 1000000000 <= o3 {
		goto gR
	}
	gL = o3 + base.I32_wrap_i64(KS)
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gL
	w6 = base.I64_trunc_sat_f64_s(xi)
	w7 = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	do = w7 + w6
	gM = base.B2i32(w6 < 0) ^ base.B2i32(do < w7)
	if 1000000000 <= gL {
		goto gS
	}
	if gM != 0 {
		goto aZ
	}
	xa = do
gT:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = xa
	m.StepsLeft = b - 1
	o4 = Fn1039(m, oQ, o2, aQ)
	a = m.M
	b = m.StepsLeft
	if o4 == 0 {
		goto a0
	}
	if o4 != 73 {
		goto gU
	}
a0:
	m.G0 = aQ + 32
	goto gy
a1:
	op = *(*int32)(unsafe.Add(a, uint32(at)+316))
	if op == 0 {
		goto a2
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(at)+312))
	gw = A7
	oq = op << 2
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(gw)))
	A8 = *(*int32)(unsafe.Add(a, uint32(dH)))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+4))
	m.StepsLeft = b - 1
	Ba = m.T0[A9].(func(*base.Module, int32) int32)(m, dH)
	a = m.M
	b = m.StepsLeft
	if Ba != 10 {
		goto gW
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(dH)))
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+24))
	m.StepsLeft = b - 1
	m.T0[Bc].(func(*base.Module, int32))(m, dH)
	a = m.M
	b = m.StepsLeft
	ot = at + 328
	Bd = *(*int32)(unsafe.Add(a, uint32(at)+232))
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wN = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = wN
	ou = *(*int32)(unsafe.Add(a, uint32(x)+20))
	Be = m.G0
	aO = Be - 32
	m.G0 = aO
	kr = *(*int64)(unsafe.Add(a, uint32(x+24)))
	if kr == wN {
		goto gY
	}
	wO = 0
	if wO < kr {
		goto gZ
	}
	wP = wO
g0:
	xg = base.F64_div(base.F64_convert_i64_u(wP), float64(1e+09))
	kA = float64(1000)
	KQ = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(xg, kA), kA), kA)), int64(1000000000))
	m.StepsLeft = b - 1
	Bg = Fn914(m, 25349928, aO+16)
	a = m.M
	b = m.StepsLeft
	if Bg != 0 {
		goto g1
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if 1000000000 <= ov {
		goto g2
	}
	gx = ov + base.I32_wrap_i64(KQ)
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = gx
	wQ = base.I64_trunc_sat_f64_s(xg)
	wR = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	dm = wR + wQ
	gy = base.B2i32(wQ < 0) ^ base.B2i32(dm < wR)
	if 1000000000 <= gx {
		goto g3
	}
	if gy != 0 {
		goto a3
	}
	wU = dm
g4:
	*(*int64)(unsafe.Add(a, uint32(aO))) = wU
	m.StepsLeft = b - 1
	ow = Fn1039(m, ot, ou, aO)
	a = m.M
	b = m.StepsLeft
	if ow == 0 {
		goto a4
	}
	if ow != 73 {
		goto g5
	}
a4:
	m.G0 = aO + 32
	Bi = *(*int32)(unsafe.Add(a, uint32(at)+232))
	if Bi == Bd {
		goto gX
	}
a2:
	au = *(*int32)(unsafe.Add(a, _consts[365]))
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(au)+376)))
	if Bj != 1 {
		goto E
	}
	Bk = m.G0
	dI = Bk - 16
	m.G0 = dI
	ox = *(*int32)(unsafe.Add(a, uint32(au)+224))
	if ox != 0 {
		goto g6
	}
g7:
	oC = *(*int32)(unsafe.Add(a, uint32(au)+316))
	if oC == 0 {
		goto a5
	}
	oD = au + 328
	oE = *(*int32)(unsafe.Add(a, uint32(au)+312))
	oF = oE
	gC = oE + oC<<2
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = oF
	oG = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(cS)))
	Bq = *(*int32)(unsafe.Add(a, uint32(dK)))
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+4))
	m.StepsLeft = b - 1
	Bs = m.T0[Br].(func(*base.Module, int32) int32)(m, dK)
	a = m.M
	b = m.StepsLeft
	if Bs != 11 {
		goto g9
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(dK)))
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+24))
	m.StepsLeft = b - 1
	m.T0[Bu].(func(*base.Module, int32))(m, dK)
	a = m.M
	b = m.StepsLeft
	oI = cS + 4
	if oI != gC {
		cS = oI
		oG = 1
		goto a6
	}
ha:
	wV = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = wV
	oJ = *(*int32)(unsafe.Add(a, uint32(x+4)+16))
	Bv = m.G0
	aP = Bv - 32
	m.G0 = aP
	kt = *(*int64)(unsafe.Add(a, uint32(dI+8)))
	if kt == wV {
		goto hb
	}
	wW = 0
	if wW < kt {
		goto hc
	}
	wX = wW
hd:
	xh = base.F64_div(base.F64_convert_i64_u(wX), float64(1e+09))
	kB = float64(1000)
	KR = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(xh, kB), kB), kB)), int64(1000000000))
	m.StepsLeft = b - 1
	Bx = Fn914(m, 25349928, aP+16)
	a = m.M
	b = m.StepsLeft
	if Bx != 0 {
		goto he
	}
	oK = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if 1000000000 <= oK {
		goto hf
	}
	gD = oK + base.I32_wrap_i64(KR)
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gD
	wY = base.I64_trunc_sat_f64_s(xh)
	wZ = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	dn = wZ + wY
	gE = base.B2i32(wY < 0) ^ base.B2i32(dn < wZ)
	if 1000000000 <= gD {
		goto hg
	}
	if gE != 0 {
		goto a7
	}
	w2 = dn
hh:
	*(*int64)(unsafe.Add(a, uint32(aP))) = w2
	m.StepsLeft = b - 1
	oL = Fn1039(m, oD, oJ, aP)
	a = m.M
	b = m.StepsLeft
	if oL == 0 {
		goto a8
	}
	if oL != 73 {
		goto hi
	}
a8:
	m.G0 = aP + 32
	oM = *(*int32)(unsafe.Add(a, uint32(au)+312))
	oN = *(*int32)(unsafe.Add(a, uint32(au)+316))
	if oN != 0 {
		oF = oM
		gC = oM + oN<<2
		goto g8
	}
a5:
	m.G0 = dI + 16
	goto E
hj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620037
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+376)))
	if AJ != 0 {
		bW = 1
		goto g
	}
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = n7
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bB
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+324))
	*(*uint8)(unsafe.Add(a, uint32(f)+377)) = uint8(base.B2i32(n8 == n7))
	if n8 != 0 {
		goto a9
	}
	AK = *(*int32)(unsafe.Add(a, _consts[366]))
	if AK != 0 {
		goto a9
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gk = 0
	m.StepsLeft = b - 1
	as = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if as == gk {
		bW = gk
		goto g
	}
	wM = 0
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = wM
	*(*int64)(unsafe.Add(a, uint32(as)+12)) = wM
	*(*int32)(unsafe.Add(a, uint32(as))) = 4
	m.StepsLeft = b - 1
	AL = Fn6643(m, as, n9)
	a = m.M
	b = m.StepsLeft
	if AL == 0 {
		goto hk
	}
	*(*int32)(unsafe.Add(a, _consts[366])) = as
	gl = *(*int32)(unsafe.Add(a, _consts[365]))
	*(*int32)(unsafe.Add(a, uint32(gl)+324)) = 3709
	*(*int32)(unsafe.Add(a, uint32(gl)+8)) = 1880064
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = n9
a9:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	AM = *(*int32)(unsafe.Add(a, uint32(f)+320))
	if uint32(AM) < uint32(dE) {
		goto hl
	}
hm:
	ob = 1
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+377)))
	if AP != ob {
		goto ba
	}
	gm = *(*int32)(unsafe.Add(a, _consts[366]))
	AQ = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if uint32(dE) <= uint32(AQ) {
		goto ba
	}
	m.StepsLeft = b - 1
	AR = Fn6643(m, gm, dE)
	a = m.M
	b = m.StepsLeft
	if AR == 0 {
		goto bb
	}
	AS = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = AS
ba:
	AT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+376)) = uint8(AT)
	bW = ob
	goto g
bb:
	at = *(*int32)(unsafe.Add(a, _consts[365]))
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+376)))
	if A1 != 1 {
		goto E
	}
	ok = *(*int32)(unsafe.Add(a, uint32(at)+212))
	if ok == 0 {
		goto a1
	}
	gt = ok
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = 1
	gu = *(*int32)(unsafe.Add(a, uint32(at)+208))
	dG = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gt == ol {
		on = ol
		goto bc
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(gu+gt<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = A2
	om = *(*int32)(unsafe.Add(a, uint32(at)+212))
	if om != 0 {
		on = om
		goto bc
	}
	goto e
hk:
	m.StepsLeft = b - 1
	Fn6645(m, as, x+4)
	a = m.M
	b = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(as)))
	oc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if oc != 0 {
		goto ho
	}
	gs = gn
hp:
	if gs != 4 {
		goto hq
	}
hr:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	bW = gk
	goto g
hl:
	AN = *(*int32)(unsafe.Add(a, uint32(f)+316))
	oa = 3
	m.StepsLeft = b - 1
	AO = Fn11080(m, f+312, dE-AN, 4, 2, oa, oa, 268435455)
	a = m.M
	b = m.StepsLeft
	if AO == 0 {
		goto bb
	}
	goto hm
ho:
	dF = gn
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	if bS != 0 {
		goto ht
	}
hu:
	oj = dF + 4
	if uint32(oj) < uint32(gn+oc<<2) {
		dF = oj
		goto hs
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(as)))
	gs = A0
	goto hp
ht:
	od = bS + 12
	AU = *(*int32)(unsafe.Add(a, uint32(od)))
	if AU == 0 {
		goto G
	}
	AV = *(*int32)(unsafe.Add(a, uint32(od)+12))
	if AV == 0 {
		goto G
	}
	cR = bS + 24
hv:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cR)))
	AW = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cR))), base.Ui32(gp), base.Ui32(gp|-2147483648)))
	if gp != AW {
		goto hv
	}
	gq = bS + 20
hw:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	AX = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gq))), base.Ui32(gr), base.Ui32(gr+1)))
	if gr != AX {
		goto hw
	}
	oe = 2147483647
	of = 0
	AY = base.AtomicNotify(m, gq, of, oe)
	og = *(*int32)(unsafe.Add(a, uint32(cR)))
	if og&oe == of {
		goto G
	}
	oh = og
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, cR, 0, oh)
	a = m.M
	b = m.StepsLeft
	oi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if oi&2147483647 != 0 {
		oh = oi
		goto hx
	}
G:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+4)))
	if AZ == 1 {
		goto hj
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto hu
hq:
	m.StepsLeft = b - 1
	Fn1062(m, gs)
	a = m.M
	b = m.StepsLeft
	goto hr
bc:
	oo = on - 1
	*(*int32)(unsafe.Add(a, uint32(at)+212)) = oo
	if dG != 0 {
		goto hy
	}
	gv = oo
hz:
	if gv != 0 {
		gt = gv
		goto hn
	}
	goto a1
hy:
	A3 = *(*int32)(unsafe.Add(a, uint32(dG)))
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+8))
	m.StepsLeft = b - 1
	A5 = m.T0[A4].(func(*base.Module, int32) int32)(m, dG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dG)
	a = m.M
	b = m.StepsLeft
	A6 = *(*int32)(unsafe.Add(a, uint32(at)+212))
	gv = A6
	goto hz
gW:
	or = 4
	os = oq - or
	if os != 0 {
		gw = gw + or
		oq = os
		goto gV
	}
	goto a2
g5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
g1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	m.StepsLeft = b - 1
	Bf = Fn1040(m, ot, ou)
	a = m.M
	b = m.StepsLeft
	if Bf == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
gZ:
	wP = kr
	goto g0
g3:
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = gx - 1000000000
	ks = dm + 1
	Bh = base.B2i32(ks < dm)
	if gy|Bh != 0 {
		goto a3
	}
	if ks < dm {
		goto hA
	}
	wS = ks
hB:
	if gy != 0 {
		goto hC
	}
	wT = wS
hD:
	wU = wT
	goto g4
hA:
	wS = 0
	goto hB
hC:
	wT = 1
	goto hD
g6:
	gz = ox
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = 1
	gA = *(*int32)(unsafe.Add(a, uint32(au)+220))
	dJ = *(*int32)(unsafe.Add(a, uint32(gA)))
	if gz == oy {
		oA = oy
		goto bd
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(gA+gz<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = Bl
	oz = *(*int32)(unsafe.Add(a, uint32(au)+224))
	if oz != 0 {
		oA = oz
		goto bd
	}
	goto e
bd:
	oB = oA - 1
	*(*int32)(unsafe.Add(a, uint32(au)+224)) = oB
	if dJ != 0 {
		goto hF
	}
	gB = oB
hG:
	if gB != 0 {
		gz = gB
		goto hE
	}
	goto g7
hF:
	Bm = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+8))
	m.StepsLeft = b - 1
	Bo = m.T0[Bn].(func(*base.Module, int32) int32)(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	Bp = *(*int32)(unsafe.Add(a, uint32(au)+224))
	gB = Bp
	goto hG
g9:
	oH = cS + 4
	if oH != gC {
		cS = oH
		goto a6
	}
	if oG != 0 {
		goto ha
	}
	goto a5
hi:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
he:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
hb:
	m.StepsLeft = b - 1
	Bw = Fn1040(m, oD, oJ)
	a = m.M
	b = m.StepsLeft
	if Bw == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	wX = kt
	goto hd
hg:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gD - 1000000000
	ku = dn + 1
	By = base.B2i32(ku < dn)
	if gE|By != 0 {
		goto a7
	}
	if ku < dn {
		goto hH
	}
	w0 = ku
hI:
	if gE != 0 {
		goto hJ
	}
	w1 = w0
hK:
	w2 = w1
	goto hh
hH:
	w0 = 0
	goto hI
hJ:
	w1 = 1
	goto hK
gM:
	Ci = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(Ci)
	gN = 0
	o5 = *(*int32)(unsafe.Add(a, _consts[366]))
	if o5 == gN {
		bW = gN
		goto g
	}
	m.StepsLeft = b - 1
	Fn6645(m, o5, x+4)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, _consts[366]))
	if cT != 0 {
		goto hL
	}
hM:
	*(*int32)(unsafe.Add(a, _consts[366])) = 0
	bW = gN
	goto g
gz:
	oU = dL
	goto gA
gB:
	oW = gG
	goto gC
gD:
	oY = gH
	goto gE
gF:
	o0 = gI
	goto gG
gH:
	B4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(f)+212))
	dO = B5
	bU = B4
	goto F
gI:
	o1 = bT
	goto gJ
gK:
	gJ = o1
	goto gL
gU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	m.StepsLeft = b - 1
	Cf = Fn1040(m, oQ, o2)
	a = m.M
	b = m.StepsLeft
	if Cf == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	w5 = kv
	goto gP
gS:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gL - 1000000000
	kw = do + 1
	Ch = base.B2i32(kw < do)
	if gM|Ch != 0 {
		goto aZ
	}
	if kw < do {
		goto hN
	}
	w8 = kw
hO:
	if gM != 0 {
		goto hP
	}
	w9 = w8
hQ:
	xa = w9
	goto gT
hN:
	w8 = 0
	goto hO
hP:
	w9 = 1
	goto hQ
hL:
	gO = *(*int32)(unsafe.Add(a, uint32(cT)))
	o6 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if o6 != 0 {
		goto hR
	}
	gS = gO
hS:
	if gS != 4 {
		goto hT
	}
hU:
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	goto hM
hR:
	dQ = gO
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	if bV != 0 {
		goto hW
	}
hX:
	pd = dQ + 4
	if uint32(pd) < uint32(gO+o6<<2) {
		dQ = pd
		goto hV
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(cT)))
	gS = Cp
	goto hS
hW:
	o7 = bV + 12
	Cj = *(*int32)(unsafe.Add(a, uint32(o7)))
	if Cj == 0 {
		goto H
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(o7)+12))
	if Ck == 0 {
		goto H
	}
	cU = bV + 24
hY:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cU)))
	Cl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cU))), base.Ui32(gP), base.Ui32(gP|-2147483648)))
	if gP != Cl {
		goto hY
	}
	gQ = bV + 20
hZ:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	Cm = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gQ))), base.Ui32(gR), base.Ui32(gR+1)))
	if gR != Cm {
		goto hZ
	}
	o8 = 2147483647
	o9 = 0
	Cn = base.AtomicNotify(m, gQ, o9, o8)
	pa = *(*int32)(unsafe.Add(a, uint32(cU)))
	if pa&o8 == o9 {
		goto H
	}
	pb = pa
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, cU, 0, pb)
	a = m.M
	b = m.StepsLeft
	pc = *(*int32)(unsafe.Add(a, uint32(cU)))
	if pc&2147483647 != 0 {
		pb = pc
		goto h0
	}
H:
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	if Co == 1 {
		goto gq
	}
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto hX
hT:
	m.StepsLeft = b - 1
	Fn1062(m, gS)
	a = m.M
	b = m.StepsLeft
	goto hU
D:
	g1 = g0
	goto gt
C:
	gX = aR + 4
h1:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	Cs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gX))), base.Ui32(gY), base.Ui32(gV)))
	if gY != Cs {
		goto h1
	}
	gZ = 0
	if base.B2i32(pf == gZ)|base.B2i32(pe == gZ) == gZ {
		goto h2
	}
h3:
	dT = 0
	if base.B2i32(Cq == dT)&base.B2i32(dT <= gY) != 0 {
		g0 = dT
		goto D
	}
	Ct = base.AtomicNotify(m, gX, int32(0), int32(1))
	g0 = dT
	goto D
aO:
	if pe != 0 {
		goto h4
	}
h5:
	pj = ph << 1 & (dR << 29) >> 31 & 2147483647
	pk = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	*(*int32)(unsafe.Add(a, uint32(pk))) = gU
	if gU == pg+124 {
		gV = pj
		gW = dS
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(gU-4))) = pk
	gV = pj
	gW = dS
	goto C
h4:
	*(*int32)(unsafe.Add(a, uint32(dS)+80)) = aR + 16
	goto h5
h2:
	*(*int32)(unsafe.Add(a, uint32(gW)+80)) = 0
	goto h3
gu:
	pl = 0
	g2 = pl
	pm = pl
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv+g2)))
	Cx = *(*int32)(unsafe.Add(a, _consts[365]))
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)+324))
	m.StepsLeft = b - 1
	m.T0[Cy].(func(*base.Module, int32))(m, Cw)
	a = m.M
	b = m.StepsLeft
	pn = pm + 1
	Cz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(pn) < uint32(Cz) {
		g2 = g2 + 4
		pm = pn
		goto h6
	}
	goto gv
gw:
	m.StepsLeft = b - 1
	Fn1062(m, po)
	a = m.M
	b = m.StepsLeft
	goto gx
h7:
	if a4 == 0 {
		kf = fm
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, _consts[369]))
	m.StepsLeft = b - 1
	v4 = Fn1044(m, aq)
	a = m.M
	b = m.StepsLeft
	if v4 != 0 {
		wg = v4
		goto aN
	}
	Jd = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+24)))
	if Jd != 1 {
		goto h8
	}
h9:
	Jf = -2147483648
	j4 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[370])), uint32(Jf))
	fb = *(*int32)(unsafe.Add(a, uint32(aq)))
	v5 = fb & 128
	Jg = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	v6 = fb & 15
	if v6 == j4 {
		j6 = j4
		j7 = j4
		goto I
	}
	v7 = m.G1
	fc = v7 + 52
	Jh = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	v8 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if Jh != v8&1073741823 {
		kb = 63
		goto J
	}
	if fb&3 != 1 {
		goto be
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if v9 == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = v9 - 1
	kc = 0
ia:
	if kc != 0 {
		goto gl
	}
	kd = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20484)))
	m.StepsLeft = b - 1
	bi = Fn1061(m, kd)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto bf
	}
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(bi-4))))
	wc = 0
	if base.B2i32(Jk&3 == wc)|base.B2i32(kd == wc) != 0 {
		goto bf
	}
	base.MemoryFill(m, bi, int32(0), kd)
bf:
	if bi != 0 {
		goto ib
	}
ic:
	we = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = bi
	if we != 0 {
		goto id
	}
	wf = bi
ie:
	kf = base.B2i32(wf != 0)
	goto B
K:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	C8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(C8+40))) = p3
	goto i
fp:
	*(*int32)(unsafe.Add(a, uint32(h)+2860)) = 1
	pp = 25954296
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = pp
	pq = u + 24
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = pq
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 4294967296
	m.StepsLeft = b - 1
	pr = Fn1044(m, pp)
	a = m.M
	b = m.StepsLeft
	if pr != 0 {
		dj = pr
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2864)) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(u)+28))
	g3 = 0
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	ps = dV & 128
	CF = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	pt = dV & 15
	if pt == g3 {
		g5 = g3
		g6 = g3
		goto L
	}
	pu = m.G1
	dW = pu + 52
	CG = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	pv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if CG != pv&1073741823 {
		ha = 63
		goto M
	}
	if dV&3 != 1 {
		goto bg
	}
	pw = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if pw == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = pw - 1
	hb = 0
ig:
	if hb != 0 {
		p3 = hb
		goto aH
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if CJ != 0 {
		goto ih
	}
ii:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	pB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if pq == pB {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, pB)
	a = m.M
	b = m.StepsLeft
	goto x
M:
	hb = ha
	goto ig
L:
	g7 = aS + 4
ij:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	CH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g7))), base.Ui32(g8), base.Ui32(g5)))
	if g8 != CH {
		goto ij
	}
	g9 = 0
	if base.B2i32(pt == g9)|base.B2i32(ps == g9) == g9 {
		goto ik
	}
il:
	dX = 0
	if base.B2i32(CF == dX)&base.B2i32(dX <= g8) != 0 {
		ha = dX
		goto M
	}
	CI = base.AtomicNotify(m, g7, int32(0), int32(1))
	ha = dX
	goto M
bg:
	if ps != 0 {
		goto im
	}
in:
	px = pv << 1 & (dV << 29) >> 31 & 2147483647
	py = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(py))) = g4
	if g4 == pu+124 {
		g5 = px
		g6 = dW
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g4-4))) = py
	g5 = px
	g6 = dW
	goto L
im:
	*(*int32)(unsafe.Add(a, uint32(dW)+80)) = aS + 16
	goto in
ik:
	*(*int32)(unsafe.Add(a, uint32(g6)+80)) = 0
	goto il
ih:
	hc = 0
	pz = dU
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	CL = *(*int32)(unsafe.Add(a, uint32(CK+hc)))
	CM = *(*int32)(unsafe.Add(a, _consts[365]))
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+324))
	m.StepsLeft = b - 1
	m.T0[CN].(func(*base.Module, int32))(m, CL)
	a = m.M
	b = m.StepsLeft
	pA = pz + 1
	CO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if uint32(pA) < uint32(CO) {
		hc = hc + 4
		pz = pA
		goto io
	}
	goto ii
fq:
	hd = pC
	goto fr
fs:
	pG = pF
	goto ft
fu:
	dY = pG
	goto fv
fw:
	bs = dY
	goto fx
fy:
	CR = *(*int32)(unsafe.Add(a, uint32(cV)+316))
	pL = 3
	m.StepsLeft = b - 1
	CS = Fn11080(m, cV+312, bs-CR, 4, 2, pL, pL, 268435455)
	a = m.M
	b = m.StepsLeft
	if CS == 0 {
		goto r
	}
	goto fz
fA:
	pN = bX
	goto fB
fC:
	pO = bX
	goto fD
fE:
	pR = pP
	goto fF
fG:
	pS = 1
	goto fH
w:
	ho = hn
	goto fI
v:
	hk = aT + 4
ip:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	C0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(hk))), base.Ui32(hl), base.Ui32(hi)))
	if hl != C0 {
		goto ip
	}
	hm = 0
	if base.B2i32(pU == hm)|base.B2i32(pT == hm) == hm {
		goto iq
	}
ir:
	d1 = 0
	if base.B2i32(CY == d1)&base.B2i32(d1 <= hl) != 0 {
		hn = d1
		goto w
	}
	C1 = base.AtomicNotify(m, hk, int32(0), int32(1))
	hn = d1
	goto w
aG:
	if pT != 0 {
		goto is
	}
it:
	pY = pW << 1 & (dZ << 29) >> 31 & 2147483647
	pZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = hh
	if hh == pV+124 {
		hi = pY
		hj = d0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(hh-4))) = pZ
	hi = pY
	hj = d0
	goto v
is:
	*(*int32)(unsafe.Add(a, uint32(d0)+80)) = aT + 16
	goto it
iq:
	*(*int32)(unsafe.Add(a, uint32(hj)+80)) = 0
	goto ir
fJ:
	hp = 0
	p0 = dU
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	C4 = *(*int32)(unsafe.Add(a, uint32(C3+hp)))
	C5 = *(*int32)(unsafe.Add(a, _consts[365]))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+324))
	m.StepsLeft = b - 1
	m.T0[C6].(func(*base.Module, int32))(m, C4)
	a = m.M
	b = m.StepsLeft
	p1 = p0 + 1
	C7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if uint32(p1) < uint32(C7) {
		hp = hp + 4
		p0 = p1
		goto iu
	}
	goto fK
bh:
	Jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jb+40))) = v3
	goto i
c:
	m.G0 = N + 16
	goto h7
iv:
	if bZ == 0 {
		a4 = fm
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	rj = c + 5304
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = rj
	m.StepsLeft = b - 1
	rk = Fn1044(m, rj)
	a = m.M
	b = m.StepsLeft
	if rk != 0 {
		dj = rk
		goto q
	}
	Eh = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(Eh)
	Ei = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(Ei)
	*(*int32)(unsafe.Add(a, uint32(c+3504))) = l0
	b0 = m.G0
	F = b0 + -64
	m.G0 = F
	cY = 8540609
	ei = 8634526
	hW = 0
	Ej = m.G0
	p = Ej - 144
	m.G0 = p
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[274]))) = uint8(hW)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[371]))) = uint8(hW)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[268]))) = 0
	m.StepsLeft = b - 1
	cZ = Fn926(m, cY)
	a = m.M
	b = m.StepsLeft
	if cZ == hW {
		goto bi
	}
	m.StepsLeft = b - 1
	Ek = Fn1015(m, cZ, 8466761)
	a = m.M
	b = m.StepsLeft
	if Ek == 0 {
		goto iw
	}
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(p)+132)) = rl
	*(*int64)(unsafe.Add(a, uint32(p)+124)) = 8
	m.StepsLeft = b - 1
	El = Fn1018(m, cZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+136)) = cZ
	*(*int32)(unsafe.Add(a, uint32(p)+140)) = cZ + El
	rm = p + 136
	m.StepsLeft = b - 1
	Em = Fn3474(m, rm, p+124)
	a = m.M
	b = m.StepsLeft
	if Em == rl {
		goto ix
	}
	rn = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if uint32(rn-3) <= 4294967293 {
		goto iy
	}
	En = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[274]))) = uint8(En)
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+124))
	ro = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.StepsLeft = b - 1
	Eo = Fn1009(m, ro, rm, 10)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[268]))) = base.I64_extend_i32_s(Eo) * 1000000
	rp = *(*int32)(unsafe.Add(a, uint32(p)+136))
	if ro == rp {
		goto bj
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if rp != Ep {
		goto bj
	}
	if rn != 2 {
		goto bk
	}
	rq = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	m.StepsLeft = b - 1
	Eq = Fn1015(m, rq, 8481378)
	a = m.M
	b = m.StepsLeft
	if Eq == 0 {
		goto iz
	}
	m.StepsLeft = b - 1
	Es = Fn1015(m, rq, 8476349)
	a = m.M
	b = m.StepsLeft
	if Es != 0 {
		goto iA
	}
bk:
	if c0 == 8 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
bi:
	m.G0 = p + 144
	m.StepsLeft = b - 1
	ej = Fn926(m, 8546683)
	a = m.M
	b = m.StepsLeft
	if ej != 0 {
		goto iB
	}
	rH = 0
iC:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[278]))) = uint8(rH)
	m.StepsLeft = b - 1
	b1 = Fn926(m, 8563554)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto iD
	}
iE:
	m.StepsLeft = b - 1
	O = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto iF
	}
iG:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302]))) = O
	if ez != 0 {
		goto iH
	}
	tR = O
iI:
	c2 = 0
	if tR == c2 {
		c8 = c2
		goto t
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, 104)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto iJ
	}
iK:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303]))) = y
	if eB != 0 {
		goto iL
	}
	tT = y
iM:
	if tT == 0 {
		c8 = c2
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[372]))))
	if Fr == 0 {
		goto iN
	}
iO:
	FA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	iX = *(*int32)(unsafe.Add(a, uint32(FA)+2676))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))))
	if uj == 1 {
		goto iP
	}
	c4 = iX
iQ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270]))) = c4
	um = 1048577
	if uint32(c4) <= uint32(um) {
		goto iR
	}
	un = c4
iS:
	if c4 != 0 {
		goto iT
	}
	c5 = 0
iU:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373]))) = c5
	if uj == 0 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374]))) = c5
	uo = c5
iW:
	up = uo + c5
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	FE = *(*int32)(unsafe.Add(a, uint32(iZ)+68))
	if uint32(FE) < uint32(up) {
		goto iX
	}
iY:
	ur = 0
	FH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	i0 = FH + 1
	FI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	if uint32(i0) <= uint32(FI) {
		goto bl
	}
	m.StepsLeft = b - 1
	FJ = Fn1587(m, c+5832, 1)
	a = m.M
	b = m.StepsLeft
	if FJ != 0 {
		goto bl
	}
	eF = 0
N:
	if eF != 0 {
		goto iZ
	}
i0:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373]))) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270]))) = i4
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))))
	if F3 != 1 {
		uI = i4
		goto bm
	}
	uv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374]))) = uv
	uJ = uv
i1:
	c8 = uJ
t:
	m.G0 = F - -64
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if GH != 0 {
		goto i2
	}
i3:
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	if GN != 1 {
		goto bn
	}
	GO = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn3397(m, GO)
	a = m.M
	b = m.StepsLeft
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if GP == 0 {
		goto bn
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jq = 0
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	u3 = eL & 128
	GQ = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	u4 = eL & 15
	if u4 == jq {
		js = jq
		jt = jq
		goto O
	}
	u5 = m.G1
	eM = u5 + 52
	GR = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	u6 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if GR != u6&1073741823 {
		jx = 63
		goto P
	}
	if eL&3 != 1 {
		goto bo
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if u7 == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = u7 - 1
	jy = 0
i4:
	if jy != 0 {
		v3 = jy
		goto bh
	}
bn:
	bu = 0
	if c8 == bu {
		a4 = bu
		goto c
	}
	va = *(*int32)(unsafe.Add(a, uint32(h)+2612))
	if va != 0 {
		goto i5
	}
i6:
	GW = m.G0
	n = GW + -64
	m.G0 = n
	vk = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	c9 = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		goto i7
	}
i8:
	m.StepsLeft = b - 1
	da = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if da != 0 {
		goto i9
	}
ja:
	m.StepsLeft = b - 1
	jC = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if jC != 0 {
		goto jb
	}
jc:
	m.StepsLeft = b - 1
	db = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		goto jd
	}
je:
	m.StepsLeft = b - 1
	dc = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		goto jf
	}
jg:
	m.StepsLeft = b - 1
	dd = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		goto jh
	}
ji:
	m.StepsLeft = b - 1
	jD = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if jD != 0 {
		goto jj
	}
jk:
	m.StepsLeft = b - 1
	jE = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if jE != 0 {
		goto jl
	}
jm:
	m.StepsLeft = b - 1
	de = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		goto jn
	}
jo:
	m.StepsLeft = b - 1
	jF = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if jF != 0 {
		goto jp
	}
jq:
	m.StepsLeft = b - 1
	df = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto jr
	}
js:
	m.StepsLeft = b - 1
	bv = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto jt
	}
ju:
	vl = c + 4396
	m.StepsLeft = b - 1
	b3 = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto jv
	}
jw:
	a2 = 0
jx:
	m.StepsLeft = b - 1
	am = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto jy
	}
jz:
	m.StepsLeft = b - 1
	b4 = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto jA
	}
jB:
	U = 0
jC:
	m.StepsLeft = b - 1
	J = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto jD
	}
jE:
	m.StepsLeft = b - 1
	an = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto jF
	}
jG:
	m.StepsLeft = b - 1
	k = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto jH
	}
	jO = U
	jP = a2
	jQ = J
	jR = am
jI:
	jS = 0
	if an == jS {
		b5 = jO
		b6 = jP
		bx = jS
		b7 = jQ
		b8 = jR
		goto bp
	}
	vA = jO
	vB = jP
	vC = jS
	vD = jQ
	vE = jR
jJ:
	HC = *(*int32)(unsafe.Add(a, uint32(an)))
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	m.StepsLeft = b - 1
	HE = m.T0[HD].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	b5 = vA
	b6 = vB
	bx = vC
	b7 = vD
	b8 = vE
bp:
	if b7 != 0 {
		goto jK
	}
jL:
	if b5 != 0 {
		goto jM
	}
jN:
	if b8 != 0 {
		goto jO
	}
jP:
	if b6 != 0 {
		goto jQ
	}
jR:
	if bv != 0 {
		goto jS
	}
jT:
	vF = 0
	if bx == vF {
		jT = vF
		goto bq
	}
	m.StepsLeft = b - 1
	bg = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto jU
	}
	HU = *(*int32)(unsafe.Add(a, uint32(bx)))
	HV = *(*int32)(unsafe.Add(a, uint32(HU)))
	m.StepsLeft = b - 1
	HW = m.T0[HV].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	jT = 0
bq:
	m.StepsLeft = b - 1
	b9 = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto jV
	}
jW:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = b9
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = jT
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = df
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = jF
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = de
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = jE
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = jD
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dc
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jC
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	m.StepsLeft = b - 1
	ao = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto jX
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(ao))) = 25404604
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = eQ
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 4
	vH = 4
	eR = ao + vH
	jU = vH
	dh = eQ
	jV = eQ
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vI = n + jV
	eS = *(*int32)(unsafe.Add(a, uint32(vI)))
	if eS == 0 {
		eU = jU
		jW = dh
		goto br
	}
	HX = *(*int32)(unsafe.Add(a, uint32(eS)))
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+16))
	m.StepsLeft = b - 1
	HZ = m.T0[HY].(func(*base.Module, int32) int32)(m, eS)
	a = m.M
	b = m.StepsLeft
	if HZ == 0 {
		goto jZ
	}
	vM = jU
	vN = dh
j0:
	vO = jV + 4
	if vO != 52 {
		jU = vM
		dh = vN
		jV = vO
		goto jY
	}
	vQ = ao
j1:
	H7 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	ca = vQ
	di = H7
j2:
	if di != 0 {
		goto j3
	}
j4:
	eX = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if eX != 0 {
		goto j5
	}
j6:
	eY = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if eY != 0 {
		goto j7
	}
j8:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if eZ != 0 {
		goto j9
	}
ka:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if e0 != 0 {
		goto kb
	}
kc:
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if e1 != 0 {
		goto kd
	}
ke:
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if e2 != 0 {
		goto kf
	}
kg:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if e3 != 0 {
		goto kh
	}
ki:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if e4 != 0 {
		goto kj
	}
kk:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if e5 != 0 {
		goto kl
	}
km:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e6 != 0 {
		goto kn
	}
ko:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if e7 != 0 {
		goto kp
	}
kq:
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if e8 != 0 {
		goto kr
	}
ks:
	vR = 0
	if ca == vR {
		e9 = vR
		goto bs
	}
	m.StepsLeft = b - 1
	bh = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto kt
	}
	IL = *(*int32)(unsafe.Add(a, uint32(ca)))
	IM = *(*int32)(unsafe.Add(a, uint32(IL)))
	m.StepsLeft = b - 1
	IN = m.T0[IM].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	e9 = 0
bs:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376]))) = e9
	if fa != 0 {
		goto ku
	}
	vS = e9
kv:
	m.G0 = n - -64
	if base.B2i32(vS != 0) == 0 {
		a4 = bu
		goto c
	}
	m.StepsLeft = b - 1
	vT = Fn1061(m, 2496)
	a = m.M
	b = m.StepsLeft
	if vT == 0 {
		a4 = bu
		goto c
	}
	IS = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	aJ = Fn3835(m, vT, IS, 1)
	a = m.M
	b = m.StepsLeft
	vU = 0
	m.StepsLeft = b - 1
	vV = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if vV == vU {
		goto kw
	}
	ap = vV
kx:
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+12)) = uint8(j0)
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aJ + 1816
	vX = *(*int32)(unsafe.Add(a, uint32(aJ)+1820))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = vX
	vY = ap + 4
	*(*int32)(unsafe.Add(a, uint32(vX))) = vY
	*(*int32)(unsafe.Add(a, uint32(ap)+48)) = j0
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = j0
	*(*int64)(unsafe.Add(a, uint32(ap)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ap))) = 25457384
	*(*int32)(unsafe.Add(a, uint32(aJ)+1820)) = vY
	j1 = ap
ky:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+1856))
	*(*int32)(unsafe.Add(a, uint32(aJ)+1856)) = j1
	if aK != 0 {
		goto kz
	}
	v0 = j1
kA:
	if base.B2i32(v0 != 0) == 0 {
		goto kB
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if I0 == 0 {
		goto kC
	}
kD:
	I3 = *(*int32)(unsafe.Add(a, uint32(h)+108))
	I4 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(I3+I4<<2))) = aJ
	j3 = 1
	I5 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = I5 + j3
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3184)))
	if I6 != 0 {
		a4 = j3
		goto c
	}
	I7 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+3184)) = uint8(I7)
	a4 = j3
	goto c
bt:
	goto K
bu:
	Eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(Eg+40))) = ri
	goto i
h:
	m.G0 = s + 32
	goto iv
kE:
	ra = 0
	rb = cW - bt
	rc = ra - rb<<2
	if rc < ra {
		goto kF
	}
	rh = cW
kG:
	*(*int32)(unsafe.Add(a, uint32(h)+2612)) = rh - rb
	bZ = 1
	goto h
fL:
	p9 = *(*int32)(unsafe.Add(a, uint32(h)+2864))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	hq = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	qa = d2 & 128
	Dc = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	qb = d2 & 15
	if qb == hq {
		hs = hq
		ht = hq
		goto Q
	}
	qc = m.G1
	d3 = qc + 52
	Dd = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	qd = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if Dd != qd&1073741823 {
		hx = 63
		goto R
	}
	if d2&3 != 1 {
		goto bv
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if qe == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = qe - 1
	hy = 0
kH:
	if hy != 0 {
		ri = hy
		goto bu
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Dg != 0 {
		goto kI
	}
kJ:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	qj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if p7 != qj {
		goto kK
	}
kL:
	if p5 != 0 {
		goto kM
	}
	qk = 2
kN:
	ql = 1
	if Db&ql != 0 {
		goto kO
	}
	qm = ql
kP:
	if Da != 0 {
		goto kQ
	}
	hA = 1
kR:
	if uint32(p9) < uint32(hA) {
		goto kS
	}
	bt = hA
kT:
	Dm = *(*int32)(unsafe.Add(a, uint32(h)))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)+64))
	if Dn != 0 {
		goto bw
	}
	if 1 < uint32(bt) {
		goto kU
	}
	d5 = 0
kV:
	Do = *(*int32)(unsafe.Add(a, uint32(h)+3232))
	if d5 == Do {
		goto bw
	}
	qn = 25954296
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = qn
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 4294967296
	qo = s + 20
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = qo
	m.StepsLeft = b - 1
	qp = Fn1044(m, qn)
	a = m.M
	b = m.StepsLeft
	if qp != 0 {
		dj = qp
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, _consts[365]))
	Dp = *(*int32)(unsafe.Add(a, uint32(hB)+88))
	Dq = *(*int32)(unsafe.Add(a, uint32(h)+3232))
	hC = Dp - Dq + d5
	qq = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	Dr = base.B2i32(uint32(qq) < uint32(hC))
	if Dr == 0 {
		goto kW
	}
kX:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	hD = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	qr = d6 & 128
	Ds = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	qs = d6 & 15
	if qs == hD {
		hF = hD
		hG = hD
		goto S
	}
	qt = m.G1
	d7 = qt + 52
	Dt = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	qu = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if Dt != qu&1073741823 {
		hK = 63
		goto T
	}
	if d6&3 != 1 {
		goto bx
	}
	qv = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if qv == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = qv - 1
	hL = 0
kY:
	if hL != 0 {
		ri = hL
		goto bu
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Dw != 0 {
		goto kZ
	}
k0:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	qB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if qo != qB {
		goto k1
	}
k2:
	if uint32(qq) < uint32(hC) {
		bZ = dU
		goto h
	}
bw:
	ad = c + 3440
	cW = *(*int32)(unsafe.Add(a, uint32(h)+2612))
	if uint32(bt) < uint32(cW) {
		goto kE
	}
	if uint32(bt) <= uint32(cW) {
		bZ = 1
		goto h
	}
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	qC = 0
	qD = base.B2i32(g != qC)
	if g == qC {
		bZ = qD
		goto h
	}
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(d9)
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(d9)
	DC = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+25)) = uint16(DC)
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = ck
	*(*int32)(unsafe.Add(a, uint32(g))) = 25400680
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = ck
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = ck
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = ck
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = ck
	DD = 512
	*(*uint16)(unsafe.Add(a, uint32(g)+68)) = uint16(DD)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 4
	DE = 256
	*(*uint16)(unsafe.Add(a, uint32(g)+84)) = uint16(DE)
	qE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = qE
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = qE
	qF = s + 8
	m.StepsLeft = b - 1
	Fn943(m, qF)
	a = m.M
	b = m.StepsLeft
	KT = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Fn943(m, qF)
	a = m.M
	b = m.StepsLeft
	KU = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = d9
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = KU
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = KT
	qG = *(*int32)(unsafe.Add(a, uint32(g)+36))
	DF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if DF != 4096 {
		goto k4
	}
	qJ = qG
k5:
	qK = *(*int32)(unsafe.Add(a, uint32(g)+48))
	qL = 4096 - qK
	if qL != 0 {
		goto k6
	}
k7:
	qM = *(*int32)(unsafe.Add(a, uint32(h)+2612))
	DG = *(*int32)(unsafe.Add(a, uint32(h)+2616))
	if qM == DG {
		goto k8
	}
	q6 = qM
k9:
	hU = q6 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+2612)) = hU
	if hU == 0 {
		goto e
	}
	DY = *(*int32)(unsafe.Add(a, uint32(h)+2608))
	*(*int32)(unsafe.Add(a, uint32(DY+hU<<2-4))) = g
	DZ = *(*int32)(unsafe.Add(a, uint32(h)+2612))
	if uint32(DZ) < uint32(bt) {
		goto k3
	}
	bZ = qD
	goto h
R:
	hy = hx
	goto kH
Q:
	hu = aU + 4
la:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	De = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(hu))), base.Ui32(hv), base.Ui32(hs)))
	if hv != De {
		goto la
	}
	hw = 0
	if base.B2i32(qb == hw)|base.B2i32(qa == hw) == hw {
		goto lb
	}
lc:
	d4 = 0
	if base.B2i32(Dc == d4)&base.B2i32(d4 <= hv) != 0 {
		hx = d4
		goto R
	}
	Df = base.AtomicNotify(m, hu, int32(0), int32(1))
	hx = d4
	goto R
bv:
	if qa != 0 {
		goto ld
	}
le:
	qf = qd << 1 & (d2 << 29) >> 31 & 2147483647
	qg = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(qg))) = hr
	if hr == qc+124 {
		hs = qf
		ht = d3
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(hr-4))) = qg
	hs = qf
	ht = d3
	goto Q
ld:
	*(*int32)(unsafe.Add(a, uint32(d3)+80)) = aU + 16
	goto le
lb:
	*(*int32)(unsafe.Add(a, uint32(ht)+80)) = 0
	goto lc
kI:
	hz = 0
	qh = p4
lf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Di = *(*int32)(unsafe.Add(a, uint32(Dh+hz)))
	Dj = *(*int32)(unsafe.Add(a, _consts[365]))
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+324))
	m.StepsLeft = b - 1
	m.T0[Dk].(func(*base.Module, int32))(m, Di)
	a = m.M
	b = m.StepsLeft
	qi = qh + 1
	Dl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(qi) < uint32(Dl) {
		hz = hz + 4
		qh = qi
		goto lf
	}
	goto kJ
kK:
	m.StepsLeft = b - 1
	Fn1062(m, qj)
	a = m.M
	b = m.StepsLeft
	goto kL
kM:
	qk = p5
	goto kN
kO:
	qm = qk
	goto kP
kQ:
	hA = qm
	goto kR
kS:
	bt = p9
	goto kT
kU:
	d5 = bt
	goto kV
kW:
	*(*int32)(unsafe.Add(a, uint32(hB)+88)) = hC
	*(*int32)(unsafe.Add(a, uint32(h)+3232)) = d5
	goto kX
T:
	hL = hK
	goto kY
S:
	hH = aV + 4
lg:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	Du = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(hH))), base.Ui32(hI), base.Ui32(hF)))
	if hI != Du {
		goto lg
	}
	hJ = 0
	if base.B2i32(qs == hJ)|base.B2i32(qr == hJ) == hJ {
		goto lh
	}
li:
	d8 = 0
	if base.B2i32(Ds == d8)&base.B2i32(d8 <= hI) != 0 {
		hK = d8
		goto T
	}
	Dv = base.AtomicNotify(m, hH, int32(0), int32(1))
	hK = d8
	goto T
bx:
	if qr != 0 {
		goto lj
	}
lk:
	qw = qu << 1 & (d6 << 29) >> 31 & 2147483647
	qx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(qx))) = hE
	if hE == qt+124 {
		hF = qw
		hG = d7
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(hE-4))) = qx
	hF = qw
	hG = d7
	goto S
lj:
	*(*int32)(unsafe.Add(a, uint32(d7)+80)) = aV + 16
	goto lk
lh:
	*(*int32)(unsafe.Add(a, uint32(hG)+80)) = 0
	goto li
kZ:
	qy = 0
	hM = qy
	qz = qy
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx+hM)))
	Dz = *(*int32)(unsafe.Add(a, _consts[365]))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+324))
	m.StepsLeft = b - 1
	m.T0[DA].(func(*base.Module, int32))(m, Dy)
	a = m.M
	b = m.StepsLeft
	qA = qz + 1
	DB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(qA) < uint32(DB) {
		hM = hM + 4
		qz = qA
		goto ll
	}
	goto k0
k1:
	m.StepsLeft = b - 1
	Fn1062(m, qB)
	a = m.M
	b = m.StepsLeft
	goto k2
by:
	q9 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if q9 != 4 {
		goto lm
	}
ln:
	D2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	m.StepsLeft = b - 1
	Fn1062(m, D2)
	a = m.M
	b = m.StepsLeft
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = hV
	xd = 0
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = xd
	D3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	Fn1062(m, D3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hV
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = xd
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if 5 <= uint32(D4) {
		goto bt
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(g)))
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+52))
	m.StepsLeft = b - 1
	D7 = m.T0[D6].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	bZ = hV
	goto h
lo:
	D0 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	q7 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	q8 = D0 - q7
	if q8 != 0 {
		goto lp
	}
lq:
	goto by
k4:
	m.StepsLeft = b - 1
	hN = Fn1064(m, qG, 16384)
	a = m.M
	b = m.StepsLeft
	if hN == 0 {
		goto lo
	}
	hO = 4096
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = hO
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = hN
	qH = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if uint32(qH) <= uint32(hO) {
		goto lr
	}
	qI = qH
ls:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = qI
	qJ = hN
	goto k5
lr:
	qI = hO
	goto ls
k6:
	base.MemoryFill(m, qJ+qK<<2, int32(159), qL)
	goto k7
k8:
	bY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bY == c+3452 {
		eb = 2
		goto bz
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ea == 0 {
		eb = 1
		goto bz
	}
	if 268435455 < uint32(ea) {
		eg = 0
		goto U
	}
	hP = 1
	qN = 3
	qO = ea << (uint(qN) % 32)
	eb = ea<<(uint(hP)%32) | base.B2i32(uint32(qN) < uint32(hP<<(uint(0-base.I32_clz(qO-hP))%32)-qO))
bz:
	m.StepsLeft = b - 1
	cX = Fn1061(m, eb<<2)
	a = m.M
	b = m.StepsLeft
	if c+3452 == bY {
		goto lt
	}
	qY = 0
	if cX == qY {
		eg = qY
		goto U
	}
	DO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if DO == 0 {
		hT = bY
		goto bA
	}
	ee = bY
	hR = cX
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DP = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	*(*int32)(unsafe.Add(a, uint32(hR))) = DP
	qZ = 4
	q0 = ee + qZ
	hS = *(*int32)(unsafe.Add(a, uint32(ad)))
	q1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	q2 = hS + q1<<2
	if uint32(q0) < uint32(q2) {
		ee = q0
		hR = hR + qZ
		goto lu
	}
	if q1 == 0 {
		goto lv
	}
	ef = hS
lw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	if af != 0 {
		goto lx
	}
ly:
	q5 = ef + 4
	if uint32(q5) < uint32(q2) {
		ef = q5
		goto lw
	}
	DW = *(*int32)(unsafe.Add(a, uint32(ad)))
	hT = DW
bA:
	m.StepsLeft = b - 1
	Fn1062(m, hT)
	a = m.M
	b = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX
	eg = 1
U:
	if eg == 0 {
		goto by
	}
	DX = *(*int32)(unsafe.Add(a, uint32(h)+2612))
	q6 = DX
	goto k9
lt:
	qP = 0
	if cX == qP {
		eg = qP
		goto U
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if qQ == 0 {
		goto V
	}
	hQ = cX
	ec = bY
lz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DH = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	*(*int32)(unsafe.Add(a, uint32(hQ))) = DH
	qR = 4
	qS = ec + qR
	if uint32(qS) < uint32(bY+qQ<<2) {
		hQ = hQ + qR
		ec = qS
		goto lz
	}
	qT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if qT == 0 {
		goto V
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ad)))
	ed = qU
lA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	if ae != 0 {
		goto lB
	}
lC:
	qX = ed + 4
	if uint32(qX) < uint32(qU+qT<<2) {
		ed = qX
		goto lA
	}
	goto V
lB:
	qV = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if qV != 4 {
		goto lD
	}
lE:
	DI = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	m.StepsLeft = b - 1
	Fn1062(m, DI)
	a = m.M
	b = m.StepsLeft
	qW = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = qW
	xb = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+52)) = xb
	DJ = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	m.StepsLeft = b - 1
	Fn1062(m, DJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = qW
	*(*int64)(unsafe.Add(a, uint32(ae)+36)) = xb
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+28)))
	if 5 <= uint32(DK) {
		goto K
	}
	DL = *(*int32)(unsafe.Add(a, uint32(ae)))
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+52))
	m.StepsLeft = b - 1
	DN = m.T0[DM].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto lC
lD:
	m.StepsLeft = b - 1
	Fn1062(m, qV)
	a = m.M
	b = m.StepsLeft
	goto lE
lv:
	hT = hS
	goto bA
lx:
	q3 = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if q3 != 4 {
		goto lF
	}
lG:
	DQ = *(*int32)(unsafe.Add(a, uint32(af)+52))
	m.StepsLeft = b - 1
	Fn1062(m, DQ)
	a = m.M
	b = m.StepsLeft
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = q4
	xc = 0
	*(*int64)(unsafe.Add(a, uint32(af)+52)) = xc
	DR = *(*int32)(unsafe.Add(a, uint32(af)+36))
	m.StepsLeft = b - 1
	Fn1062(m, DR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+48)) = q4
	*(*int64)(unsafe.Add(a, uint32(af)+36)) = xc
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(af)+28)))
	if 5 <= uint32(DS) {
		goto K
	}
	DT = *(*int32)(unsafe.Add(a, uint32(af)))
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+52))
	m.StepsLeft = b - 1
	DV = m.T0[DU].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto ly
lF:
	m.StepsLeft = b - 1
	Fn1062(m, q3)
	a = m.M
	b = m.StepsLeft
	goto lG
lp:
	D1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	base.MemoryFill(m, D1+q7<<2, int32(159), q8)
	goto lq
lm:
	m.StepsLeft = b - 1
	Fn1062(m, q9)
	a = m.M
	b = m.StepsLeft
	goto ln
kF:
	D8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	rd = D8 + cW<<2
	eh = rd + rc
lH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	if ag != 0 {
		goto lI
	}
lJ:
	rg = eh + 4
	if uint32(rg) < uint32(rd) {
		eh = rg
		goto lH
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(h)+2612))
	rh = Ef
	goto kG
lI:
	re = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if re != 4 {
		goto lK
	}
lL:
	D9 = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	m.StepsLeft = b - 1
	Fn1062(m, D9)
	a = m.M
	b = m.StepsLeft
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = rf
	xe = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+52)) = xe
	Ea = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	m.StepsLeft = b - 1
	Fn1062(m, Ea)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = rf
	*(*int64)(unsafe.Add(a, uint32(ag)+36)) = xe
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+28)))
	if 5 <= uint32(Eb) {
		goto bt
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+52))
	m.StepsLeft = b - 1
	Ee = m.T0[Ed].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto lJ
lK:
	m.StepsLeft = b - 1
	Fn1062(m, re)
	a = m.M
	b = m.StepsLeft
	goto lL
u:
	m.StepsLeft = b - 1
	Fn929(m, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = cY
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, p+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = ei
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, p - -64)
	a = m.M
	b = m.StepsLeft
	goto u
bj:
	*(*int32)(unsafe.Add(a, uint32(p)+112)) = cY
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, p+112)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+96)) = ei
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, p+96)
	a = m.M
	b = m.StepsLeft
	goto u
iy:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = cY
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, p+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ei
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, p+32)
	a = m.M
	b = m.StepsLeft
	goto u
ix:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601710
	base.Wasm_trap_unreachable()
	for {
	}
iw:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cY
	m.StepsLeft = b - 1
	Fn10904(m, 8632177, p+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = ei
	m.StepsLeft = b - 1
	Fn10904(m, 8452465, p)
	a = m.M
	b = m.StepsLeft
	goto u
iz:
	Er = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[371]))) = uint8(Er)
	goto bk
lM:
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = 8636776
	uS = 8452465
	eH = b0 + -32
	Gz = m.G0
	uT = 16
	jd = Gz - uT
	m.G0 = jd
	*(*int32)(unsafe.Add(a, uint32(jd)+12)) = eH
	GA = m.G0
	al = GA - 1072
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+1052)) = eH
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(al)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(al)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(al)+1060)) = 0
	je = al + uT
	*(*int32)(unsafe.Add(a, uint32(al)+1064)) = je
	m.StepsLeft = b - 1
	GB = Fn10906(m, al+1056, uS, eH)
	a = m.M
	b = m.StepsLeft
	uU = 1023
	jf = *(*int32)(unsafe.Add(a, uint32(al)+1060))
	if uint32(uU) <= uint32(jf) {
		goto lN
	}
	uV = jf
lO:
	GC = 0
	*(*uint8)(unsafe.Add(a, uint32(uV+je))) = uint8(GC)
	jg = *(*int32)(unsafe.Add(a, _consts[72]))
	if jf <= 1023 {
		goto lP
	}
	GE = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	GF = Fn1052(m, jg, uS, GE)
	a = m.M
	b = m.StepsLeft
lQ:
	m.StepsLeft = b - 1
	GG = Fn965(m, jg)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + 1072
	m.G0 = jd + 16
	goto m
iB:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	rr = int32(*(*uint8)(unsafe.Add(a, _consts[377])))
	if base.B2i32(hX == 0)|base.B2i32(hX != rr) != 0 {
		h1 = hX
		h2 = rr
		goto bB
	}
	hY = ej + 1
	hZ = 8466762
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	if ek == 0 {
		h1 = ek
		h2 = h0
		goto bB
	}
	rs = 1
	if ek == h0 {
		hY = hY + rs
		hZ = hZ + rs
		goto lR
	}
	h1 = ek
	h2 = h0
bB:
	if h1-h2 == 0 {
		goto lM
	}
	h3 = ej
lS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = h3 + 1
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(h3))))
	rt = h4 & 255
	if base.B2i32(rt == 32)|base.B2i32(4294967290 < uint32(h4-14)) != 0 {
		h3 = el
		goto lS
	}
	ru = 1
	switch rt - 43 {
	case 0:
		rv = ru
		goto bC
	default:
	case 2:
		goto lT
	}
	rw = el - 1
	rx = h4
	ry = ru
lU:
	rz = 0
	rA = rx - 48
	if uint32(rA) <= 9 {
		goto lV
	}
	h6 = rz
lW:
	if ry != 0 {
		goto lX
	}
	rG = h6
lY:
	rH = base.B2i32(rG != 0)
	goto iC
bC:
	Et = int32(*(*int8)(unsafe.Add(a, uint32(el))))
	rw = el
	rx = Et
	ry = rv
	goto lU
lT:
	rv = 0
	goto bC
lV:
	h5 = rw + 1
	rB = rA
	rC = rz
lZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = 10
	rE = rC*rD - rB
	Eu = int32(*(*int8)(unsafe.Add(a, uint32(h5))))
	rF = Eu - 48
	if uint32(rF) < uint32(rD) {
		h5 = h5 + 1
		rB = rF
		rC = rE
		goto lZ
	}
	h6 = rE
	goto lW
lX:
	rG = 0 - h6
	goto lY
l0:
	*(*int32)(unsafe.Add(a, uint32(F))) = 8635394
	uO = 8452465
	Gr = m.G0
	uP = 16
	i9 = Gr - uP
	m.G0 = i9
	*(*int32)(unsafe.Add(a, uint32(i9)+12)) = F
	Gs = m.G0
	ak = Gs - 1072
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+1052)) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(ak)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(ak)+1060)) = 0
	ja = ak + uP
	*(*int32)(unsafe.Add(a, uint32(ak)+1064)) = ja
	m.StepsLeft = b - 1
	Gt = Fn10906(m, ak+1056, uO, F)
	a = m.M
	b = m.StepsLeft
	uQ = 1023
	jb = *(*int32)(unsafe.Add(a, uint32(ak)+1060))
	if uint32(uQ) <= uint32(jb) {
		goto l1
	}
	uR = jb
l2:
	Gu = 0
	*(*uint8)(unsafe.Add(a, uint32(uR+ja))) = uint8(Gu)
	jc = *(*int32)(unsafe.Add(a, _consts[72]))
	if jb <= 1023 {
		goto l3
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.StepsLeft = b - 1
	Gx = Fn1052(m, jc, uO, Gw)
	a = m.M
	b = m.StepsLeft
l4:
	m.StepsLeft = b - 1
	Gy = Fn965(m, jc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + 1072
	m.G0 = i9 + 16
	goto m
l5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591107
	base.Wasm_trap_unreachable()
	for {
	}
l6:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8635394
	uK = 8452465
	uL = 16
	eG = b0 + -48
	Gj = m.G0
	i5 = Gj - uL
	m.G0 = i5
	*(*int32)(unsafe.Add(a, uint32(i5)+12)) = eG
	Gk = m.G0
	aj = Gk - 1072
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+1052)) = eG
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(aj)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(aj)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(aj)+1060)) = 0
	i6 = aj + uL
	*(*int32)(unsafe.Add(a, uint32(aj)+1064)) = i6
	m.StepsLeft = b - 1
	Gl = Fn10906(m, aj+1056, uK, eG)
	a = m.M
	b = m.StepsLeft
	uM = 1023
	i7 = *(*int32)(unsafe.Add(a, uint32(aj)+1060))
	if uint32(uM) <= uint32(i7) {
		goto l7
	}
	uN = i7
l8:
	Gm = 0
	*(*uint8)(unsafe.Add(a, uint32(uN+i6))) = uint8(Gm)
	i8 = *(*int32)(unsafe.Add(a, _consts[72]))
	if i7 <= 1023 {
		goto l9
	}
	Go = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	m.StepsLeft = b - 1
	Gp = Fn1052(m, i8, uK, Go)
	a = m.M
	b = m.StepsLeft
ma:
	m.StepsLeft = b - 1
	Gq = Fn965(m, i8)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + 1072
	m.G0 = i5 + 16
	goto m
iD:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	rI = int32(*(*uint8)(unsafe.Add(a, _consts[377])))
	if base.B2i32(h7 == 0)|base.B2i32(h7 != rI) != 0 {
		ib = h7
		ic = rI
		goto bD
	}
	h8 = b1 + 1
	h9 = 8466762
mb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if em == 0 {
		ib = em
		ic = ia
		goto bD
	}
	rJ = 1
	if em == ia {
		h8 = h8 + rJ
		h9 = h9 + rJ
		goto mb
	}
	ib = em
	ic = ia
bD:
	if ib-ic == 0 {
		goto l0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[275]))) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+44)) = 8
	m.StepsLeft = b - 1
	Ev = Fn1018(m, b1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = b1
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = b1 + Ev
	id = b0 + -8
	ah = b0 + -20
	en = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if en != ie {
		goto mc
	}
	rP = ie
	rQ = en
md:
	rR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	EC = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if rR == EC {
		goto me
	}
	rS = rR
mf:
	ij = rS + 1
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ij
	if ij == 0 {
		goto mg
	}
	EF = *(*int32)(unsafe.Add(a, uint32(ah)))
	rT = EF + ij<<3
	*(*int32)(unsafe.Add(a, uint32(rT-4))) = rP
	*(*int32)(unsafe.Add(a, uint32(rT-8))) = rQ
	ik = 1
bE:
	if ik == 0 {
		goto l5
	}
	rW = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if rW != 0 {
		goto mh
	}
mi:
	tM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[378]))) = uint8(tM)
	tN = tM
mj:
	tO = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if tO != 8 {
		goto mk
	}
ml:
	if tN == 0 {
		goto l6
	}
	goto iE
mg:
	rV = 0
	m.StepsLeft = b - 1
	Fn10874(m, rV, rV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mm:
	rU = 0
	m.StepsLeft = b - 1
	Fn10874(m, rU, rU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mc:
	rK = ie
	ig = en
	c1 = en
mn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if Ew == 44 {
		goto mo
	}
	eo = rK
	ii = ig
mp:
	rO = c1 + 1
	if rO != eo {
		rK = eo
		ig = ii
		c1 = rO
		goto mn
	}
	rP = eo
	rQ = ii
	goto md
mo:
	rL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Ex = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if rL == Ex {
		goto mq
	}
	rM = rL
mr:
	ih = rM + 1
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ih
	if ih == 0 {
		goto mm
	}
	EA = *(*int32)(unsafe.Add(a, uint32(ah)))
	rN = EA + ih<<3
	*(*int32)(unsafe.Add(a, uint32(rN-4))) = c1
	*(*int32)(unsafe.Add(a, uint32(rN-8))) = ig
	EB = *(*int32)(unsafe.Add(a, uint32(id)+4))
	eo = EB
	ii = c1 + 1
	goto mp
mq:
	m.StepsLeft = b - 1
	Ey = Fn3475(m, ah)
	a = m.M
	b = m.StepsLeft
	if Ey != 0 {
		Ez = *(*int32)(unsafe.Add(a, uint32(ah)+4))
		rM = Ez
		goto mr
	}
	ik = 0
	goto bE
me:
	m.StepsLeft = b - 1
	ED = Fn3475(m, ah)
	a = m.M
	b = m.StepsLeft
	if ED != 0 {
		EE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
		rS = EE
		goto mf
	}
	ik = 0
	goto bE
mh:
	EG = *(*int32)(unsafe.Add(a, uint32(F)+44))
	ep = EG
	rX = rW << 3
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ep)))
	rY = 8482817
	rZ = ep + 4
	EH = *(*int32)(unsafe.Add(a, uint32(rZ)))
	B = EH - v
	if B == 0 {
		goto mt
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if r0 == 0 {
		goto mu
	}
	r1 = 1
	il = v + r1
	eq = rY
	im = B - r1
	in = r0
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = 0
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if base.B2i32(im == r2)|(base.B2i32(in != r3)|base.B2i32(r3 == r2)) != 0 {
		r6 = eq
		r7 = in
		goto mw
	}
	io = 1
	r4 = eq + io
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	if r5 != 0 {
		il = il + io
		eq = r4
		im = im - io
		in = r5
		goto mv
	}
	r6 = r4
	r7 = 0
mw:
	r8 = r6
	r9 = r7
mx:
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(r8))))
	sa = r9 - EI
my:
	if sa == 0 {
		goto mz
	}
	sb = 8469386
	if B == 0 {
		goto mA
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if sc == 0 {
		goto mB
	}
	sd = 1
	ip = v + sd
	er = sb
	iq = B - sd
	ir = sc
mC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = 0
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if base.B2i32(iq == se)|(base.B2i32(ir != sf)|base.B2i32(sf == se)) != 0 {
		si = er
		sj = ir
		goto mD
	}
	is = 1
	sg = er + is
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if sh != 0 {
		ip = ip + is
		er = sg
		iq = iq - is
		ir = sh
		goto mC
	}
	si = sg
	sj = 0
mD:
	sk = si
	sl = sj
mE:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(sk))))
	sm = sl - EL
mF:
	if sm == 0 {
		goto mG
	}
	sn = 8525536
	if B == 0 {
		goto mH
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if so == 0 {
		goto mI
	}
	sp = 1
	it = v + sp
	es = sn
	iu = B - sp
	iv = so
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = 0
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if base.B2i32(iu == sq)|(base.B2i32(iv != sr)|base.B2i32(sr == sq)) != 0 {
		su = es
		sv = iv
		goto mK
	}
	iw = 1
	ss = es + iw
	st = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	if st != 0 {
		it = it + iw
		es = ss
		iu = iu - iw
		iv = st
		goto mJ
	}
	su = ss
	sv = 0
mK:
	sw = su
	sx = sv
mL:
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(sw))))
	sy = sx - EO
mM:
	if sy == 0 {
		goto mN
	}
	sz = 8492915
	if B == 0 {
		goto mO
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if sA == 0 {
		goto mP
	}
	sB = 1
	ix = v + sB
	et = sz
	iy = B - sB
	iz = sA
mQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = 0
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if base.B2i32(iy == sC)|(base.B2i32(iz != sD)|base.B2i32(sD == sC)) != 0 {
		sG = et
		sH = iz
		goto mR
	}
	iA = 1
	sE = et + iA
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	if sF != 0 {
		ix = ix + iA
		et = sE
		iy = iy - iA
		iz = sF
		goto mQ
	}
	sG = sE
	sH = 0
mR:
	sI = sG
	sJ = sH
mS:
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(sI))))
	sK = sJ - ER
mT:
	if sK == 0 {
		goto mU
	}
	sL = 8428180
	if B == 0 {
		goto mV
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if sM == 0 {
		goto mW
	}
	sN = 1
	iB = v + sN
	eu = sL
	iC = B - sN
	iD = sM
mX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = 0
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if base.B2i32(iC == sO)|(base.B2i32(iD != sP)|base.B2i32(sP == sO)) != 0 {
		sS = eu
		sT = iD
		goto mY
	}
	iE = 1
	sQ = eu + iE
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	if sR != 0 {
		iB = iB + iE
		eu = sQ
		iC = iC - iE
		iD = sR
		goto mX
	}
	sS = sQ
	sT = 0
mY:
	sU = sS
	sV = sT
mZ:
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(sU))))
	sW = sV - EU
m0:
	if sW == 0 {
		goto m1
	}
	sX = 8493787
	if B == 0 {
		goto m2
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if sY == 0 {
		goto m3
	}
	sZ = 1
	iF = v + sZ
	ev = sX
	iG = B - sZ
	iH = sY
m4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s0 = 0
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if base.B2i32(iG == s0)|(base.B2i32(iH != s1)|base.B2i32(s1 == s0)) != 0 {
		s4 = ev
		s5 = iH
		goto m5
	}
	iI = 1
	s2 = ev + iI
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if s3 != 0 {
		iF = iF + iI
		ev = s2
		iG = iG - iI
		iH = s3
		goto m4
	}
	s4 = s2
	s5 = 0
m5:
	s6 = s4
	s7 = s5
m6:
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(s6))))
	s8 = s7 - EX
m7:
	if s8 == 0 {
		goto m8
	}
	s9 = 8411591
	if B == 0 {
		goto m9
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ta == 0 {
		goto na
	}
	tb = 1
	iJ = v + tb
	ew = s9
	iK = B - tb
	iL = ta
nb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = 0
	td = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if base.B2i32(iK == tc)|(base.B2i32(iL != td)|base.B2i32(td == tc)) != 0 {
		tg = ew
		th = iL
		goto nc
	}
	iM = 1
	te = ew + iM
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	if tf != 0 {
		iJ = iJ + iM
		ew = te
		iK = iK - iM
		iL = tf
		goto nb
	}
	tg = te
	th = 0
nc:
	ti = tg
	tj = th
nd:
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(ti))))
	tk = tj - E0
ne:
	if tk == 0 {
		goto nf
	}
	tl = 8526190
	if B == 0 {
		goto ng
	}
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if tm == 0 {
		goto nh
	}
	tn = 1
	iN = v + tn
	ex = tl
	iO = B - tn
	iP = tm
ni:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = 0
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if base.B2i32(iO == to)|(base.B2i32(iP != tp)|base.B2i32(tp == to)) != 0 {
		ts = ex
		tt = iP
		goto nj
	}
	iQ = 1
	tq = ex + iQ
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	if tr != 0 {
		iN = iN + iQ
		ex = tq
		iO = iO - iQ
		iP = tr
		goto ni
	}
	ts = tq
	tt = 0
nj:
	tu = ts
	tv = tt
nk:
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(tu))))
	tw = tv - E3
nl:
	if tw == 0 {
		goto nm
	}
	tx = 8526179
	if B == 0 {
		goto nn
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ty == 0 {
		goto no
	}
	tz = 1
	iR = v + tz
	ey = tx
	iS = B - tz
	iT = ty
np:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tA = 0
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if base.B2i32(iS == tA)|(base.B2i32(iT != tB)|base.B2i32(tB == tA)) != 0 {
		tE = ey
		tF = iT
		goto nq
	}
	iU = 1
	tC = ey + iU
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if tD != 0 {
		iR = iR + iU
		ey = tC
		iS = iS - iU
		iT = tD
		goto np
	}
	tE = tC
	tF = 0
nq:
	tG = tE
	tH = tF
nr:
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(tG))))
	tI = tH - E6
ns:
	if tI == 0 {
		goto nt
	}
	tJ = b0 + -8
	E9 = m.G0
	aH = E9 - 128
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, aH, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	KV = Fn1007(m, aH, 10, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if tJ != 0 {
		goto nu
	}
nv:
	m.G0 = aH + 128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275]))) = base.I32_wrap_i64(KV)
	Fd = *(*int32)(unsafe.Add(a, uint32(F)+56))
	Fe = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if !(uint32(Fe) <= uint32(Fd)) {
		tN = 0
		goto mj
	}
d:
	tK = 8
	tL = rX - tK
	if tL != 0 {
		ep = ep + tK
		rX = tL
		goto ms
	}
	goto mi
mt:
	sa = 0
	goto my
mu:
	r8 = rY
	r9 = 0
	goto mx
mz:
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))))
	EK = EJ | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))) = uint8(EK)
	goto d
mA:
	sm = 0
	goto mF
mB:
	sk = sb
	sl = 0
	goto mE
mG:
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))))
	EN = EM | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))) = uint8(EN)
	goto d
mH:
	sy = 0
	goto mM
mI:
	sw = sn
	sx = 0
	goto mL
mN:
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))))
	EQ = EP | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))) = uint8(EQ)
	goto d
mO:
	sK = 0
	goto mT
mP:
	sI = sz
	sJ = 0
	goto mS
mU:
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))))
	ET = ES | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))) = uint8(ET)
	goto d
mV:
	sW = 0
	goto m0
mW:
	sU = sL
	sV = 0
	goto mZ
m1:
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[380]))))
	EW = EV | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[380]))) = uint8(EW)
	goto d
m2:
	s8 = 0
	goto m7
m3:
	s6 = sX
	s7 = 0
	goto m6
m8:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[380]))))
	EZ = EY | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[380]))) = uint8(EZ)
	goto d
m9:
	tk = 0
	goto ne
na:
	ti = s9
	tj = 0
	goto nd
nf:
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[380]))))
	E2 = E1 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[380]))) = uint8(E2)
	goto d
ng:
	tw = 0
	goto nl
nh:
	tu = tl
	tv = 0
	goto nk
nm:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[381]))))
	E5 = E4 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[381]))) = uint8(E5)
	goto d
nn:
	tI = 0
	goto ns
no:
	tG = tx
	tH = 0
	goto nr
nt:
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[381]))))
	E8 = E7 | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[381]))) = uint8(E8)
	goto d
nu:
	Fa = *(*int32)(unsafe.Add(a, uint32(aH)+104))
	Fb = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Fc = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = Fa + (v + (Fb - Fc))
	goto nv
mk:
	m.StepsLeft = b - 1
	Fn1062(m, tO)
	a = m.M
	b = m.StepsLeft
	goto ml
iF:
	kx = 0
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = kx
	tP = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+32)) = uint8(tP)
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 1
	Ff = 66
	*(*uint8)(unsafe.Add(a, uint32(O)+20)) = uint8(Ff)
	*(*uint8)(unsafe.Add(a, uint32(O)+12)) = uint8(tP)
	*(*int64)(unsafe.Add(a, uint32(O)+48)) = kx
	*(*int64)(unsafe.Add(a, uint32(O)+56)) = kx
	*(*int32)(unsafe.Add(a, uint32(O))) = 25401292
	Fg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = Fg
	tQ = O + 4
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = tQ
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = tQ
	goto iG
iH:
	Fh = *(*int32)(unsafe.Add(a, uint32(ez)))
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+8))
	m.StepsLeft = b - 1
	Fj = m.T0[Fi].(func(*base.Module, int32) int32)(m, ez)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
	Fk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	tR = Fk
	goto iI
iJ:
	xf = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = xf
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+32)) = uint8(eA)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	Fl = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(Fl)
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(eA)
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = xf
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = eA
	*(*int32)(unsafe.Add(a, uint32(y))) = 25401212
	*(*int64)(unsafe.Add(a, uint32(y)+76)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(y)+60)) = 4
	Fm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Fm
	tS = y + 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = tS
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = tS
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = y + 84
	goto iK
iL:
	Fn = *(*int32)(unsafe.Add(a, uint32(eB)))
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)+8))
	m.StepsLeft = b - 1
	Fp = m.T0[Fo].(func(*base.Module, int32) int32)(m, eB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
	Fq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	tT = Fq
	goto iM
iN:
	tU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[382])))
	if tU != 0 {
		iV = tU
		goto W
	}
	m.StepsLeft = b - 1
	aW = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto nw
	}
	tW = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+40)) = tW
	ky = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = ky
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = ky
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = ky
	Fs = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aW)+48)) = Fs
	m.StepsLeft = b - 1
	Fn2609(m, aW, 8192)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[382]))) = aW
	if aX == tW {
		iV = aW
		goto W
	}
	m.StepsLeft = b - 1
	Fn2610(m, aX)
	a = m.M
	b = m.StepsLeft
	tX = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 0
	if tX != 0 {
		goto nx
	}
ny:
	tY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 0
	if tY != 0 {
		goto nz
	}
nA:
	tZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	if tZ != 0 {
		goto nB
	}
nC:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	t0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[382])))
	if t0 != 0 {
		iV = t0
		goto W
	}
	iW = 0
bF:
	if iW == 0 {
		c8 = c2
		goto t
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383])))
	if t1 != 0 {
		c3 = t1
		goto X
	}
	m.StepsLeft = b - 1
	aY = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto nD
	}
	t3 = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+40)) = t3
	kz = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = kz
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = kz
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = kz
	Ft = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aY)+48)) = Ft
	m.StepsLeft = b - 1
	Fn2609(m, aY, 8192)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383]))) = aY
	if aZ == t3 {
		c3 = aY
		goto X
	}
	m.StepsLeft = b - 1
	Fn2610(m, aZ)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	if t4 != 0 {
		goto nE
	}
nF:
	t5 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	if t5 != 0 {
		goto nG
	}
nH:
	t6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	if t6 != 0 {
		goto nI
	}
nJ:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	t7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383])))
	if t7 != 0 {
		c3 = t7
		goto X
	}
	eD = 0
Y:
	if eD == 0 {
		c8 = c2
		goto t
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[384])))
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+148))
	Fx = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[372]))) = uint8(Fx)
	kD = float64(1)
	KY = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[385])))
	Fy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[386])))
	xj = base.F64_mul(base.F64_add(base.F64_mul(KY, base.F64_add(base.F64_mul(base.F64_convert_i32_u(Fw), float64(5.960464477539063e-08)), float64(-1))), kD), base.F64_convert_i32_u(Fy))
	if base.F64_lt(xj, kD) != 0 {
		goto nK
	}
	xk = xj
nL:
	ai = base.I32_trunc_sat_f64_u(xk)
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[387]))) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[388]))) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[389]))) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[390]))) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[391]))) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[392]))) = ai
	uc = 72
	ud = 10
	Fz = base.I32_div_u_s(ai, ud)
	if uint32(ai) < uint32(ud) {
		goto nM
	}
	ue = Fz * uc
nN:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[393]))) = ue
	uf = 2
	if uint32(ai) <= uint32(uf) {
		goto nO
	}
	ug = ai
nP:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[394]))) = int32(uint32(ug) >> 1)
	uh = 4
	if uint32(ai) <= uint32(uh) {
		goto nQ
	}
	ui = ai
nR:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[395]))) = ui << 1 & -8
	goto iO
W:
	*(*int32)(unsafe.Add(a, uint32(iV)+32)) = -1
	m.StepsLeft = b - 1
	Fn3385(m, t+6264)
	a = m.M
	b = m.StepsLeft
	iW = 1
	goto bF
nw:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[382]))) = tV
	iW = tV
	goto bF
nx:
	m.StepsLeft = b - 1
	Fn2133(m, tX)
	a = m.M
	b = m.StepsLeft
	goto ny
nz:
	m.StepsLeft = b - 1
	Fn2133(m, tY)
	a = m.M
	b = m.StepsLeft
	goto nA
nB:
	m.StepsLeft = b - 1
	Fn2133(m, tZ)
	a = m.M
	b = m.StepsLeft
	goto nC
X:
	t8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if t8 == 0 {
		goto bG
	}
	t9 = 0
	eC = t8
nS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	ua = Fu + (t9 - eC) - 16
	ub = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ub != 0 {
		t9 = ua
		eC = ub
		goto nS
	}
	if ua == 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn3386(m, c3)
	a = m.M
	b = m.StepsLeft
	eD = 1
	goto Y
nD:
	t2 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383]))) = t2
	eD = t2
	goto Y
nE:
	m.StepsLeft = b - 1
	Fn2133(m, t4)
	a = m.M
	b = m.StepsLeft
	goto nF
nG:
	m.StepsLeft = b - 1
	Fn2133(m, t5)
	a = m.M
	b = m.StepsLeft
	goto nH
nI:
	m.StepsLeft = b - 1
	Fn2133(m, t6)
	a = m.M
	b = m.StepsLeft
	goto nJ
bG:
	m.StepsLeft = b - 1
	Fn2610(m, c3)
	a = m.M
	b = m.StepsLeft
	eD = 1
	goto Y
nK:
	xk = kD
	goto nL
nM:
	ue = uc
	goto nN
nO:
	ug = uf
	goto nP
nQ:
	ui = uh
	goto nR
iP:
	FB = *(*int32)(unsafe.Add(a, _consts[396]))
	if 2097151 < uint32(iX) {
		goto nT
	}
	iY = FB
nU:
	uk = 1
	ul = int32(uint32(iY)>>(uint(uk)%32)) + int32(uint32(iX)>>(uint(uk)%32))
	FC = base.I32_rem_u_s(ul, iY)
	c4 = ul - FC
	goto iQ
nT:
	iY = 1048576
	goto nU
iR:
	un = um
	goto iS
iT:
	c5 = int32(uint32(un) >> 20)
	goto iU
bm:
	uJ = uI
	goto i1
iZ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254]))) = 1
	F4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	if F4 == 0 {
		goto e
	}
	uw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	c6 = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257]))) = c6 + 16
	F5 = *(*int32)(unsafe.Add(a, uint32(uw)))
	ux = 1048568
	uy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	if uint32(ux) <= uint32(uy) {
		goto nV
	}
	uz = uy
nW:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[397]))) = F5 + uz
	F6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	uA = *(*int32)(unsafe.Add(a, uint32(F6)))
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))))
	F8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c6)+9)) = uint8(F8)
	*(*uint8)(unsafe.Add(a, uint32(c6)+8)) = uint8(F7)
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = uA
	*(*int32)(unsafe.Add(a, uint32(c6))) = uA + 6864
	F9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[398]))) = F9
	Ga = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	uB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256]))) = Ga - uB
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))))
	if Gb == uB {
		goto nX
	}
nY:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[288]))) = 0
	uH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[289]))) = uint8(uH)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[399]))) = uH
	uI = 1
	goto bm
iV:
	FD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	uo = FD
	goto iW
iX:
	FF = *(*int32)(unsafe.Add(a, uint32(iZ)+64))
	uq = 3
	m.StepsLeft = b - 1
	FG = Fn11080(m, iZ+60, up-FF, 4, 2, uq, uq, 268435455)
	a = m.M
	b = m.StepsLeft
	if FG == 0 {
		goto i0
	}
	goto iY
bl:
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))))
	if FK != 1 {
		goto bH
	}
	FL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	if uint32(i0) <= uint32(FL) {
		goto bH
	}
	FM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400])))
	m.StepsLeft = b - 1
	FN = Fn1587(m, c+5904, i0-FM)
	a = m.M
	b = m.StepsLeft
	if FN == 0 {
		eF = 0
		goto N
	}
bH:
	FO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	m.StepsLeft = b - 1
	av = Fn3399(m, FO, N)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		i3 = ur
		goto Z
	}
	i1 = 1
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))))
	if FP != i1 {
		b2 = ur
		goto bI
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	m.StepsLeft = b - 1
	us = Fn3399(m, FQ, N)
	a = m.M
	b = m.StepsLeft
	if us != 0 {
		b2 = us
		goto bI
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = -1953789045
	*(*int64)(unsafe.Add(a, uint32(av))) = -8391460049216894069
	i2 = *(*int32)(unsafe.Add(a, uint32(eE)+2936))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = i2
	if i2 != 0 {
		goto nZ
	}
n0:
	*(*int32)(unsafe.Add(a, uint32(eE)+2936)) = av
	FR = *(*int32)(unsafe.Add(a, uint32(eE)+2940))
	*(*int32)(unsafe.Add(a, uint32(eE)+2940)) = FR + 1
	eF = 0
	goto N
Z:
	eF = i3
	goto N
bI:
	ut = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*uint8)(unsafe.Add(a, uint32(av)+9)) = uint8(ut)
	FS = 3
	*(*uint8)(unsafe.Add(a, uint32(av)+8)) = uint8(FS)
	FT = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(av))) = FT + 6864
	FU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	FV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(FU+FV<<2))) = av
	FW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	uu = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375]))) = FW + uu
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))))
	if FX != uu {
		i3 = i1
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(b2)+9)) = uint8(ut)
	FY = 4
	*(*uint8)(unsafe.Add(a, uint32(b2)+8)) = uint8(FY)
	FZ = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	*(*int32)(unsafe.Add(a, uint32(b2))) = FZ + 6864
	F0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	F1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(F0+F1<<2))) = b2
	F2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400]))) = F2 + 1
	i3 = i1
	goto Z
nZ:
	*(*int32)(unsafe.Add(a, uint32(i2)+16)) = av
	goto n0
nV:
	uz = ux
	goto nW
nX:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263]))) = 1
	Gc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400])))
	if Gc == 0 {
		goto e
	}
	uC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	c7 = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))) = c7 + 16
	Gd = *(*int32)(unsafe.Add(a, uint32(uC)))
	uD = 1048568
	uE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	if uint32(uD) <= uint32(uE) {
		goto n1
	}
	uF = uE
n2:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[401]))) = Gd + uF
	Ge = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	uG = *(*int32)(unsafe.Add(a, uint32(Ge)))
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[258]))))
	Gg = 0
	*(*uint8)(unsafe.Add(a, uint32(c7)+9)) = uint8(Gg)
	*(*uint8)(unsafe.Add(a, uint32(c7)+8)) = uint8(Gf)
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = uG
	*(*int32)(unsafe.Add(a, uint32(c7))) = uG + 6864
	Gh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[402]))) = Gh
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269]))) = Gi - 1
	goto nY
n1:
	uF = uD
	goto n2
l7:
	uN = uM
	goto l8
l9:
	m.StepsLeft = b - 1
	Gn = Fn977(m, i6, i8)
	a = m.M
	b = m.StepsLeft
	goto ma
l1:
	uR = uQ
	goto l2
l3:
	m.StepsLeft = b - 1
	Gv = Fn977(m, ja, jc)
	a = m.M
	b = m.StepsLeft
	goto l4
lN:
	uV = uU
	goto lO
lP:
	m.StepsLeft = b - 1
	GD = Fn977(m, je, jg)
	a = m.M
	b = m.StepsLeft
	goto lQ
i2:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jh = 0
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	uW = eI & 128
	GI = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	uX = eI & 15
	if uX == jh {
		jj = jh
		jk = jh
		goto aa
	}
	uY = m.G1
	eJ = uY + 52
	GJ = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	uZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if GJ != uZ&1073741823 {
		jo = 63
		goto ab
	}
	if eI&3 != 1 {
		goto bJ
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if u0 == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = u0 - 1
	jp = 0
n3:
	if jp != 0 {
		v3 = jp
		goto bh
	}
	GM = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(GM)
	goto i3
ab:
	jp = jo
	goto n3
aa:
	jl = a0 + 4
n4:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	GK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(jl))), base.Ui32(jm), base.Ui32(jj)))
	if jm != GK {
		goto n4
	}
	jn = 0
	if base.B2i32(uX == jn)|base.B2i32(uW == jn) == jn {
		goto n5
	}
n6:
	eK = 0
	if base.B2i32(GI == eK)&base.B2i32(eK <= jm) != 0 {
		jo = eK
		goto ab
	}
	GL = base.AtomicNotify(m, jl, int32(0), int32(1))
	jo = eK
	goto ab
bJ:
	if uW != 0 {
		goto n7
	}
n8:
	u1 = uZ << 1 & (eI << 29) >> 31 & 2147483647
	u2 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	*(*int32)(unsafe.Add(a, uint32(u2))) = ji
	if ji == uY+124 {
		jj = u1
		jk = eJ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ji-4))) = u2
	jj = u1
	jk = eJ
	goto aa
n7:
	*(*int32)(unsafe.Add(a, uint32(eJ)+80)) = a0 + 16
	goto n8
n5:
	*(*int32)(unsafe.Add(a, uint32(jk)+80)) = 0
	goto n6
P:
	jy = jx
	goto i4
O:
	ju = a1 + 4
n9:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	GS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ju))), base.Ui32(jv), base.Ui32(js)))
	if jv != GS {
		goto n9
	}
	jw = 0
	if base.B2i32(u4 == jw)|base.B2i32(u3 == jw) == jw {
		goto oa
	}
ob:
	eN = 0
	if base.B2i32(GQ == eN)&base.B2i32(eN <= jv) != 0 {
		jx = eN
		goto P
	}
	GT = base.AtomicNotify(m, ju, int32(0), int32(1))
	jx = eN
	goto P
bo:
	if u3 != 0 {
		goto oc
	}
od:
	u8 = u6 << 1 & (eL << 29) >> 31 & 2147483647
	u9 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	*(*int32)(unsafe.Add(a, uint32(u9))) = jr
	if jr == u5+124 {
		js = u8
		jt = eM
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(jr-4))) = u9
	js = u8
	jt = eM
	goto O
oc:
	*(*int32)(unsafe.Add(a, uint32(eM)+80)) = a1 + 16
	goto od
oa:
	*(*int32)(unsafe.Add(a, uint32(jt)+80)) = 0
	goto ob
kB:
	m.StepsLeft = b - 1
	Ja = Fn3836(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Ja)
	a = m.M
	b = m.StepsLeft
	a4 = bu
	goto c
oe:
	I8 = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	v1 = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	v2 = I8 - v1
	if v2 == 0 {
		a4 = bu
		goto c
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	base.MemoryFill(m, I9+v1<<2, int32(159), v2)
	a4 = bu
	goto c
i5:
	GU = *(*int32)(unsafe.Add(a, uint32(h)+2608))
	jz = GU
	vb = va << 2
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(jz)))
	vc = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	GV = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if GV != 4096 {
		goto og
	}
	vf = vc
oh:
	vg = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	vh = 4096 - vg
	if vh != 0 {
		goto oi
	}
oj:
	vi = 4
	vj = vb - vi
	if vj != 0 {
		jz = jz + vi
		vb = vj
		goto of
	}
	goto i6
og:
	m.StepsLeft = b - 1
	jA = Fn1064(m, vc, 16384)
	a = m.M
	b = m.StepsLeft
	if jA == 0 {
		goto oe
	}
	jB = 4096
	*(*int32)(unsafe.Add(a, uint32(aI)+40)) = jB
	*(*int32)(unsafe.Add(a, uint32(aI)+36)) = jA
	vd = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	if uint32(vd) <= uint32(jB) {
		goto ok
	}
	ve = vd
ol:
	*(*int32)(unsafe.Add(a, uint32(aI)+44)) = ve
	vf = jA
	goto oh
ok:
	ve = jB
	goto ol
oi:
	base.MemoryFill(m, vf+vg<<2, int32(159), vh)
	goto oj
i7:
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = 1769
	*(*int32)(unsafe.Add(a, uint32(c9))) = 25404232
	goto i8
i9:
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = 1770
	*(*int32)(unsafe.Add(a, uint32(da))) = 25404232
	goto ja
jb:
	*(*int32)(unsafe.Add(a, uint32(jC))) = 25404260
	goto jc
jd:
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = 1771
	*(*int32)(unsafe.Add(a, uint32(db))) = 25404232
	goto je
jf:
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = 1772
	*(*int32)(unsafe.Add(a, uint32(dc))) = 25404232
	goto jg
jh:
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = 1773
	*(*int32)(unsafe.Add(a, uint32(dd))) = 25404232
	goto ji
jj:
	*(*int32)(unsafe.Add(a, uint32(jD))) = 25404260
	goto jk
jl:
	*(*int32)(unsafe.Add(a, uint32(jE))) = 25404260
	goto jm
jn:
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 1774
	*(*int32)(unsafe.Add(a, uint32(de))) = 25404232
	goto jo
jp:
	*(*int32)(unsafe.Add(a, uint32(jF))) = 25404260
	goto jq
jr:
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = 1775
	*(*int32)(unsafe.Add(a, uint32(df))) = 25404232
	goto js
jt:
	*(*int32)(unsafe.Add(a, uint32(bv))) = 25404260
	goto ju
jv:
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 1776
	*(*int32)(unsafe.Add(a, uint32(b3))) = 25404232
	m.StepsLeft = b - 1
	be = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, b3)
		a = m.M
		b = m.StepsLeft
		goto jw
	}
	vm = 0
	*(*uint8)(unsafe.Add(a, uint32(be)+40)) = uint8(vm)
	*(*uint8)(unsafe.Add(a, uint32(be)+24)) = uint8(vm)
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = vl
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = 71582792
	*(*int32)(unsafe.Add(a, uint32(be))) = 25404316
	a2 = be
	goto jx
jy:
	*(*int32)(unsafe.Add(a, uint32(am))) = 25404260
	goto jz
jA:
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = 1776
	*(*int32)(unsafe.Add(a, uint32(b4))) = 25404232
	m.StepsLeft = b - 1
	bf = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, b4)
		a = m.M
		b = m.StepsLeft
		goto jB
	}
	vn = 0
	*(*uint8)(unsafe.Add(a, uint32(bf)+40)) = uint8(vn)
	*(*uint8)(unsafe.Add(a, uint32(bf)+24)) = uint8(vn)
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = vl
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 550024249344
	*(*int32)(unsafe.Add(a, uint32(bf))) = 25404316
	U = bf
	goto jC
jD:
	*(*int32)(unsafe.Add(a, uint32(J))) = 25404260
	goto jE
jF:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 1777
	*(*int32)(unsafe.Add(a, uint32(an))) = 25404232
	goto jG
jH:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = jG
	*(*int32)(unsafe.Add(a, uint32(k))) = 25404604
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = jG
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 4
	aw = k + 4
	if bv == jG {
		ay = U
		az = a2
		aA = J
		aB = am
		goto b
	}
	if a2 == 0 {
		goto om
	}
	GX = *(*int32)(unsafe.Add(a, uint32(a2)))
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+16))
	m.StepsLeft = b - 1
	GZ = m.T0[GY].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	b = m.StepsLeft
	if GZ == 0 {
		goto on
	}
	ax = a2
oo:
	if am == 0 {
		goto op
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(am)))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)+16))
	m.StepsLeft = b - 1
	G8 = m.T0[G7].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	b = m.StepsLeft
	if G8 == 0 {
		goto oq
	}
	a3 = am
or:
	if U == 0 {
		goto os
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(U)))
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+16))
	m.StepsLeft = b - 1
	Hf = m.T0[He].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	if Hf == 0 {
		goto ot
	}
	bw = U
ou:
	if J == 0 {
		goto ov
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(J)))
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+16))
	m.StepsLeft = b - 1
	Hm = m.T0[Hl].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	if Hm == 0 {
		goto ow
	}
	dg = J
ox:
	if an == 0 {
		ay = bw
		az = ax
		aA = dg
		aB = a3
		goto b
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(an)))
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+16))
	m.StepsLeft = b - 1
	Ht = m.T0[Hs].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	if Ht != 0 {
		vA = bw
		vB = ax
		vC = k
		vD = dg
		vE = a3
		goto jJ
	}
	vw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Hu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if vw == Hu {
		goto oy
	}
	vx = vw
oz:
	jL = vx + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jL
	if jL == 0 {
		goto l
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(Hx+jL<<2-4))) = an
	b5 = bw
	b6 = ax
	bx = k
	b7 = dg
	b8 = a3
	goto bp
b:
	jM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if vy != 0 {
		goto oA
	}
	jN = jM
oB:
	if jN != 4 {
		goto oC
	}
oD:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	jO = ay
	jP = az
	jQ = aA
	jR = aB
	goto jI
om:
	ay = U
	az = 0
	aA = J
	aB = am
	goto b
l:
	goto e
on:
	vo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if vo == G2 {
		goto oE
	}
	vp = vo
oF:
	jH = vp + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jH
	if jH == 0 {
		goto l
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(G5+jH<<2-4))) = a2
	ax = 0
	goto oo
oE:
	m.StepsLeft = b - 1
	G3 = Fn3781(m, aw)
	a = m.M
	b = m.StepsLeft
	if G3 == 0 {
		ay = U
		az = a2
		aA = J
		aB = am
		goto b
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	vp = G4
	goto oF
op:
	ay = U
	az = ax
	aA = J
	aB = 0
	goto b
oq:
	vq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if vq == G9 {
		goto oG
	}
	vr = vq
oH:
	jI = vr + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jI
	if jI == 0 {
		goto l
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(Hc+jI<<2-4))) = am
	a3 = 0
	goto or
oG:
	m.StepsLeft = b - 1
	Ha = Fn3781(m, aw)
	a = m.M
	b = m.StepsLeft
	if Ha == 0 {
		ay = U
		az = ax
		aA = J
		aB = am
		goto b
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	vr = Hb
	goto oH
os:
	ay = 0
	az = ax
	aA = J
	aB = a3
	goto b
ot:
	vs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Hg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if vs == Hg {
		goto oI
	}
	vt = vs
oJ:
	jJ = vt + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jJ
	if jJ == 0 {
		goto l
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(Hj+jJ<<2-4))) = U
	bw = 0
	goto ou
oI:
	m.StepsLeft = b - 1
	Hh = Fn3781(m, aw)
	a = m.M
	b = m.StepsLeft
	if Hh == 0 {
		ay = U
		az = ax
		aA = J
		aB = a3
		goto b
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	vt = Hi
	goto oJ
ov:
	ay = bw
	az = ax
	aA = 0
	aB = a3
	goto b
ow:
	vu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Hn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if vu == Hn {
		goto oK
	}
	vv = vu
oL:
	jK = vv + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jK
	if jK == 0 {
		goto l
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(Hq+jK<<2-4))) = J
	dg = 0
	goto ox
oK:
	m.StepsLeft = b - 1
	Ho = Fn3781(m, aw)
	a = m.M
	b = m.StepsLeft
	if Ho == 0 {
		ay = bw
		az = ax
		aA = J
		aB = a3
		goto b
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	vv = Hp
	goto oL
oy:
	m.StepsLeft = b - 1
	Hv = Fn3781(m, aw)
	a = m.M
	b = m.StepsLeft
	if Hv == 0 {
		ay = bw
		az = ax
		aA = dg
		aB = a3
		goto b
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	vx = Hw
	goto oz
oA:
	eO = jM
oM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	if eP != 0 {
		goto oN
	}
oO:
	vz = eO + 4
	if uint32(vz) < uint32(jM+vy<<2) {
		eO = vz
		goto oM
	}
	HB = *(*int32)(unsafe.Add(a, uint32(aw)))
	jN = HB
	goto oB
oN:
	Hy = *(*int32)(unsafe.Add(a, uint32(eP)))
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)))
	m.StepsLeft = b - 1
	HA = m.T0[Hz].(func(*base.Module, int32) int32)(m, eP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	goto oO
oC:
	m.StepsLeft = b - 1
	Fn1062(m, jN)
	a = m.M
	b = m.StepsLeft
	goto oD
jK:
	HF = *(*int32)(unsafe.Add(a, uint32(b7)))
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	m.StepsLeft = b - 1
	HH = m.T0[HG].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	goto jL
jM:
	HI = *(*int32)(unsafe.Add(a, uint32(b5)))
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)))
	m.StepsLeft = b - 1
	HK = m.T0[HJ].(func(*base.Module, int32) int32)(m, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto jN
jO:
	HL = *(*int32)(unsafe.Add(a, uint32(b8)))
	HM = *(*int32)(unsafe.Add(a, uint32(HL)))
	m.StepsLeft = b - 1
	HN = m.T0[HM].(func(*base.Module, int32) int32)(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	goto jP
jQ:
	HO = *(*int32)(unsafe.Add(a, uint32(b6)))
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	m.StepsLeft = b - 1
	HQ = m.T0[HP].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto jR
jS:
	HR = *(*int32)(unsafe.Add(a, uint32(bv)))
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	m.StepsLeft = b - 1
	HT = m.T0[HS].(func(*base.Module, int32) int32)(m, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto jT
jU:
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = vG
	*(*uint8)(unsafe.Add(a, uint32(bg)+16)) = uint8(vG)
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = c + 4392
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = vk
	*(*int32)(unsafe.Add(a, uint32(bg))) = 25404288
	jT = bg
	goto bq
jV:
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 1778
	*(*int32)(unsafe.Add(a, uint32(b9))) = 25404232
	goto jW
jX:
	ca = 0
	di = b9
	goto j2
br:
	if jW != 0 {
		goto oP
	}
	jX = eU
oQ:
	if jX != 4 {
		goto oR
	}
oS:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	vQ = 0
	goto j1
oT:
	H2 = *(*int32)(unsafe.Add(a, uint32(eR)))
	eU = H2
	jW = vJ
	goto br
jZ:
	H0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if dh == H0 {
		goto oU
	}
	vK = dh
oV:
	eT = vK + 1
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = eT
	if eT == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(vI))) = 0
	vL = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(vL+eT<<2-4))) = eS
	vM = vL
	vN = eT
	goto j0
oU:
	m.StepsLeft = b - 1
	H1 = Fn3781(m, eR)
	a = m.M
	b = m.StepsLeft
	vJ = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if H1 == 0 {
		goto oT
	}
	vK = vJ
	goto oV
oP:
	eV = eU
oW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	if eW != 0 {
		goto oX
	}
oY:
	vP = eV + 4
	if uint32(vP) < uint32(eU+jW<<2) {
		eV = vP
		goto oW
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(eR)))
	jX = H6
	goto oQ
oX:
	H3 = *(*int32)(unsafe.Add(a, uint32(eW)))
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)))
	m.StepsLeft = b - 1
	H5 = m.T0[H4].(func(*base.Module, int32) int32)(m, eW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
	goto oY
oR:
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
	goto oS
j3:
	H8 = *(*int32)(unsafe.Add(a, uint32(di)))
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	m.StepsLeft = b - 1
	Ia = m.T0[H9].(func(*base.Module, int32) int32)(m, di)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto j4
j5:
	Ib = *(*int32)(unsafe.Add(a, uint32(eX)))
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	m.StepsLeft = b - 1
	Id = m.T0[Ic].(func(*base.Module, int32) int32)(m, eX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	goto j6
j7:
	Ie = *(*int32)(unsafe.Add(a, uint32(eY)))
	If = *(*int32)(unsafe.Add(a, uint32(Ie)))
	m.StepsLeft = b - 1
	Ig = m.T0[If].(func(*base.Module, int32) int32)(m, eY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
	goto j8
j9:
	Ih = *(*int32)(unsafe.Add(a, uint32(eZ)))
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)))
	m.StepsLeft = b - 1
	Ij = m.T0[Ii].(func(*base.Module, int32) int32)(m, eZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
	goto ka
kb:
	Ik = *(*int32)(unsafe.Add(a, uint32(e0)))
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	m.StepsLeft = b - 1
	Im = m.T0[Il].(func(*base.Module, int32) int32)(m, e0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
	goto kc
kd:
	In = *(*int32)(unsafe.Add(a, uint32(e1)))
	Io = *(*int32)(unsafe.Add(a, uint32(In)))
	m.StepsLeft = b - 1
	Ip = m.T0[Io].(func(*base.Module, int32) int32)(m, e1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
	goto ke
kf:
	Iq = *(*int32)(unsafe.Add(a, uint32(e2)))
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	m.StepsLeft = b - 1
	Is = m.T0[Ir].(func(*base.Module, int32) int32)(m, e2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
	goto kg
kh:
	It = *(*int32)(unsafe.Add(a, uint32(e3)))
	Iu = *(*int32)(unsafe.Add(a, uint32(It)))
	m.StepsLeft = b - 1
	Iv = m.T0[Iu].(func(*base.Module, int32) int32)(m, e3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e3)
	a = m.M
	b = m.StepsLeft
	goto ki
kj:
	Iw = *(*int32)(unsafe.Add(a, uint32(e4)))
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	m.StepsLeft = b - 1
	Iy = m.T0[Ix].(func(*base.Module, int32) int32)(m, e4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	goto kk
kl:
	Iz = *(*int32)(unsafe.Add(a, uint32(e5)))
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	m.StepsLeft = b - 1
	IB = m.T0[IA].(func(*base.Module, int32) int32)(m, e5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
	goto km
kn:
	IC = *(*int32)(unsafe.Add(a, uint32(e6)))
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	m.StepsLeft = b - 1
	IE = m.T0[ID].(func(*base.Module, int32) int32)(m, e6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e6)
	a = m.M
	b = m.StepsLeft
	goto ko
kp:
	IF = *(*int32)(unsafe.Add(a, uint32(e7)))
	IG = *(*int32)(unsafe.Add(a, uint32(IF)))
	m.StepsLeft = b - 1
	IH = m.T0[IG].(func(*base.Module, int32) int32)(m, e7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e7)
	a = m.M
	b = m.StepsLeft
	goto kq
kr:
	II = *(*int32)(unsafe.Add(a, uint32(e8)))
	IJ = *(*int32)(unsafe.Add(a, uint32(II)))
	m.StepsLeft = b - 1
	IK = m.T0[IJ].(func(*base.Module, int32) int32)(m, e8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
	goto ks
kt:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = jY
	*(*uint8)(unsafe.Add(a, uint32(bh)+16)) = uint8(jY)
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = jY
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = vk
	*(*int32)(unsafe.Add(a, uint32(bh))) = 25404204
	e9 = bh
	goto bs
ku:
	IO = *(*int32)(unsafe.Add(a, uint32(fa)))
	IP = *(*int32)(unsafe.Add(a, uint32(IO)))
	m.StepsLeft = b - 1
	IQ = m.T0[IP].(func(*base.Module, int32) int32)(m, fa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
	IR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	vS = IR
	goto kv
kw:
	jZ = 0
	m.StepsLeft = b - 1
	vW = Fn3834(m, aJ, jZ, 56, jZ)
	a = m.M
	b = m.StepsLeft
	if vW == jZ {
		j1 = vU
		goto ky
	}
	ap = vW
	goto kx
kz:
	vZ = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	if vZ != 0 {
		goto oZ
	}
o0:
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+12)))
	if IW != 0 {
		goto bK
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if j2 == aK+4 {
		goto bK
	}
	IX = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(IX))) = j2
	IY = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = IY
bK:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	IZ = *(*int32)(unsafe.Add(a, uint32(aJ)+1856))
	v0 = IZ
	goto kA
oZ:
	IT = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	IU = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+24)))
	IV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(IT)+48)), base.Ui32(int32(8)<<(uint(32-IU)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, vZ)
	a = m.M
	b = m.StepsLeft
	goto o0
kC:
	I1 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = b - 1
	I2 = Fn11123(m, c+940, 1-I1, 8)
	a = m.M
	b = m.StepsLeft
	goto kD
h8:
	Je = 2
	*(*uint8)(unsafe.Add(a, uint32(aq)+24)) = uint8(Je)
	goto h9
J:
	kc = kb
	goto ia
I:
	j8 = aq + 4
o1:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	Ji = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(j8))), base.Ui32(j9), base.Ui32(j6)))
	if j9 != Ji {
		goto o1
	}
	ka = 0
	if base.B2i32(v6 == ka)|base.B2i32(v5 == ka) == ka {
		goto o2
	}
o3:
	fd = 0
	if base.B2i32(Jg == fd)&base.B2i32(fd <= j9) != 0 {
		kb = fd
		goto J
	}
	Jj = base.AtomicNotify(m, j8, int32(0), int32(1))
	kb = fd
	goto J
be:
	if v5 != 0 {
		goto o4
	}
o5:
	wa = v8 << 1 & (fb << 29) >> 31 & 2147483647
	wb = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	*(*int32)(unsafe.Add(a, uint32(wb))) = j5
	if j5 == v7+124 {
		j6 = wa
		j7 = fc
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j5-4))) = wb
	j6 = wa
	j7 = fc
	goto I
o4:
	*(*int32)(unsafe.Add(a, uint32(fc)+80)) = aq + 16
	goto o5
o2:
	*(*int32)(unsafe.Add(a, uint32(j7)+80)) = 0
	goto o3
ib:
	ke = -20480
o6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = ke + bi
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[403]))) = bk
	fe = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[404]))) = fe
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[405]))) = bk
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[406]))) = bk
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[407]))) = fe
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[408]))) = bk
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[409]))) = bk
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[410]))) = fe
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[411]))) = bk
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[412]))) = bk
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[413]))) = fe
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[414]))) = bk
	wd = ke + 80
	if wd != 0 {
		ke = wd
		goto o6
	}
	Jl = 0
	*(*uint16)(unsafe.Add(a, uint32(bi)+uint32(_consts[414]))) = uint16(Jl)
	goto ic
id:
	m.StepsLeft = b - 1
	Fn1062(m, we)
	a = m.M
	b = m.StepsLeft
	Jm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	wf = Jm
	goto ie
gk:
	m.StepsLeft = b - 1
	Fn5613(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6746(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Jp = Fn5612(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Jp)
	a = m.M
	b = m.StepsLeft
	dk = f0
	goto j
bU:
	wj = 0
	goto bV
bX:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bY
bP:
	wn = 0
	goto bQ
bS:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bT
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a6, mq, c, ay, cd, mr, ms, a7, dQ, ce, mt, mu, a8, I, dR int32
	var mv, a9, mw, dS, dT, dU, mx, dV, dW, my, mz, dX, dY, dZ, mA, d0 int32
	var d1, d2, mB, mC, d3, cf, mD, d4, az, mE, mF, d5, d6, mG, mH, mI int32
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, d7, ba, mT, d8, d9, mU int32
	var ea, eb, cg, mV, ec, mW, ed, ee, ef, eg, eh, ei, ch, ej, mX, ek int32
	var mY, mZ, el, m0, em, m1, en, bb, eo, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, ep, nc, w, eq, er, nd, es, et, eu, ne, nf, ci, ev int32
	var ew, ng, ex, ey, ez, nh, ni, eA, nj, nk, nl, nm, nn, eB, no, np int32
	var nq, nr, ns, nt, nu, nv, cj, nw, nx, eC, ck, eD, eE, ny, eF, eG int32
	var eH, nz, nA, bc, cl, eI, cm, nB, eJ, eK, eL, nC, nD, eM, eN, nE int32
	var eO, nF, eP, cn, eQ, eR, eS, eT, eU, nG, eV, co, eW, nH, eX, eY int32
	var nI, cp, nJ, eZ, nK, nL, e0, nM, nN, e1, cq, nO, e2, U, nP, nQ int32
	var e3, nR, nS, nT, cr, nU, e4, e5, nV, nW, cs, C, e6, e7, nX, e8 int32
	var e9, nY, fa, nZ, n0, fb, n1, fc, fd, n2, fe, ff, n3, n4, fg, fh int32
	var n5, fi, ct, n6, bd, fj, cu, n7, n8, cv, cw, fk, n9, cx, oa, ob int32
	var fl, oc, J, fm, fn, od, fo, fp, fq, oe, fr, fs, ft, of, og, aA int32
	var fu, fv, oh, fw, fx, cy, oi, oj, be, fy, fz, fA, ok, fB, ol, fC int32
	var cz, om, bf, on, oo, op, q, g, fD, oq, K, fE, fF, or, fG, fH int32
	var os, ot, fI, fJ, ou, fK, ov, fL, aB, fM, fN, fO, fP, ow, ox, fQ int32
	var fR, oy, fS, oz, V, aC, fT, fU, fV, fW, oA, fX, oB, oC, fY, oD int32
	var fZ, f0, f1, f2, oE, f3, cA, f4, oF, f5, f6, oG, cB, oH, oI, oJ int32
	var f7, oK, f8, f9, bg, o, ao, ga, oL, gb, oM, oN, gc, oO, oP, oQ int32
	var oR, gd, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, ge int32
	var o5, o6, gf, gg, gh, o7, gi, bh, o8, o9, gj, pa, gk, gl, bi, W int32
	var pb, pc, pd, pe, pf, pg, ph, pi, r, pj, gm, pk, pl, gn, pm, pn int32
	var po, pp, gp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC int32
	var gq, pD, pE, gr, gs, gt, pF, gu, bj, gv, gw, pG, gx, gy, pH, gz int32
	var pI, pJ, gA, gB, pK, gC, cC, gD, gE, gF, gG, pL, pM, pN, gH, gI int32
	var pO, pP, gJ, gK, aD, X, t, pQ, pR, gL, aE, gM, pS, gN, pT, pU int32
	var cD, gO, gP, gQ, gR, gS, pV, pW, gT, gU, bk, gV, gW, gX, pX, pY int32
	var pZ, cE, gY, bl, bm, p0, p1, gZ, p2, cF, aF, p3, d, A, p4, g0 int32
	var g1, L, Y, k, j, g2, g3, g4, g5, p5, p6, g6, g7, p7, g8, p8 int32
	var cG, bn, g9, ha, hb, hc, hd, he, p9, hf, cH, hg, qa, hh, hi, qb int32
	var cI, qc, qd, qe, hj, qf, hk, hl, bo, p, ap, cJ, qg, hm, qh, qi int32
	var hn, qj, qk, ql, qm, ho, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw int32
	var qx, qy, qz, hp, qA, qB, hq, hr, hs, ht, qC, qD, hu, aG, qE, aH int32
	var hv, qF, Z, qG, qH, qI, qJ, hw, qK, hx, hy, bp, aa, qL, qM, qN int32
	var qO, hz, qP, qQ, qR, qS, hA, s, qT, hB, qU, qV, hC, qW, qX, qY int32
	var qZ, hD, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, hE int32
	var rd, re, hF, hG, hH, rf, hI, bq, rg, hJ, hK, cK, rh, hL, hM, br int32
	var bs, ri, rj, bt, cL, hN, hO, rk, rl, rm, cM, rn, aI, hP, hQ, ro int32
	var hR, hS, rp, hT, hU, hV, cN, rq, rr, ab, rs, hW, hX, hY, bu, bv int32
	var rt, ru, bw, cO, hZ, h0, rv, rw, rx, cP, ry, aJ, h1, h2, rz, h3 int32
	var h4, rA, h5, h6, h7, cQ, rB, rC, ac, rD, h8, h9, rE, rF, cR, aK int32
	var rG, h, rH, cS, rI, rJ, rK, rL, ia, bx, ib, rM, ic, id, ie, rN int32
	var rO, rP, ig, rQ, aq, rR, ih, ii, ij, by, ik, cT, il, rS, rT, rU int32
	var bz, rV, im, rW, rX, bA, rY, in, rZ, bB, bC, io, r0, r1, r2, r3 int32
	var r4, r5, r6, r7, r8, r9, sa, ip, sb, iq, ir, sc, is, it, iu, sd int32
	var iv, se, sf, iw, sg, sh, si, ix, cU, sj, sk, N, sl, sm, iy, cV int32
	var sn, cW, bD, iz, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, iA int32
	var sz, sA, sB, iB, sC, sD, iC, l, n, iD, iE, sE, iF, iG, sF, iH int32
	var sG, sH, iI, iJ, sI, iK, iL, cX, iM, iN, iO, sJ, sK, sL, sM, sN int32
	var iP, iQ, aL, ad, u, sO, sP, iR, aM, iS, sQ, iT, sR, sS, cY, iU int32
	var iV, iW, iX, iY, sT, sU, iZ, i0, bE, i1, i2, i3, sV, sW, sX, cZ int32
	var i4, bF, bG, sY, sZ, i5, s0, c0, ar, aN, s1, s2, i6, i7, s3, s4 int32
	var i8, s5, s6, i9, ja, jb, s7, c1, D, jc, jd, s8, je, jf, s9, jg int32
	var ta, tb, jh, tc, ji, ae, td, te, jj, tf, tg, th, c2, ti, jk, jl int32
	var tj, tk, aO, c3, jm, tl, aP, jn, jo, tm, jp, jq, tn, to, jr, js int32
	var c4, jt, bH, ju, as, tp, bI, O, tq, jv, jw, tr, jx, jy, ts, tt int32
	var jz, tu, tv, tw, jA, tx, ty, jB, tz, tA, jC, c5, tB, jD, aQ, tC int32
	var jE, c6, jF, tD, jG, tE, bJ, jH, c7, jI, tF, tG, jJ, jK, jL, tH int32
	var jM, tI, tJ, tK, jN, jO, aR, jP, c8, tL, jQ, tM, tN, jR, tO, jS int32
	var jT, v, af, ag, x, aS, tP, aT, tQ, aU, tR, bK, tS, bL, jU, bM int32
	var c9, jV, jW, bN, da, tT, db, bO, dc, dd, jX, jY, ah, ai, y, aV int32
	var tU, aW, tV, aX, tW, bP, tX, bQ, jZ, bR, de, j0, j1, bS, df, tY int32
	var dg, bT, dh, di, j2, tZ, j3, t0, t1, t2, dj, E, j4, j5, t3, j6 int32
	var j7, t4, j8, t5, t6, j9, t7, ka, t8, P, kb, kc, t9, kd, ke, kf int32
	var ua, kg, kh, ki, ub, uc, aY, kj, kk, ud, kl, km, dk, ue, uf, bU int32
	var kn, ko, kp, ug, kq, uh, kr, dl, ui, bV, uj, uk, ks, kt, ku, bW int32
	var bX, ul, um, bY, dm, kv, kw, un, uo, up, dn, uq, aZ, kx, ky, ur int32
	var us, kz, kA, do, ut, uu, aj, uv, F, kB, uw, ux, kC, dp, bZ, kD int32
	var uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, kE, uJ, kF, uK, kG int32
	var uL, Q, kH, kI, at, ak, z, a0, uM, a1, uN, a2, uO, b0, uP, b1 int32
	var kJ, b2, dq, kK, kL, b3, dr, uQ, ds, b4, dt, du, au, b5, uR, kM int32
	var uS, uT, dv, kN, kO, kP, kQ, uU, uV, kR, kS, kT, uW, b6, uX, b7 int32
	var dw, uY, uZ, kU, u0, u1, u2, u3, u4, u5, u6, u7, kV, u8, G, b8 int32
	var kW, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, kX, vk, kY, vl int32
	var R, kZ, S, k0, a3, k1, dx, vm, k2, vn, vo, k3, al, vp, k4, k5 int32
	var vq, vr, k6, k7, a4, k8, dy, vs, k9, vt, vu, la, dz, vv, lb, lc int32
	var am, vw, vx, ld, vy, vz, vA, dA, vB, le, lf, lg, vC, dB, H, lh int32
	var li, vD, lj, lk, vE, ll, vF, vG, lm, vH, ln, vI, lo, dC, vJ, vK int32
	var e, dD, vL, b9, ca, lp, lq, i, lr, ls, vM, lt, lu, dE, vN, vO int32
	var dF, dG, lv, lw, vP, lx, ly, dH, vQ, vR, av, lz, lA, lB, dI, vS int32
	var lC, lD, vT, lE, vU, lF, cb, lG, vV, vW, vX, lH, vY, vZ, dJ, dK int32
	var lI, lJ, v0, v1, v2, lK, lL, lM, v3, lN, v4, lO, lP, lQ, dL, lR int32
	var v5, v6, lS, v7, v8, v9, wa, wb, lT, T, wc, an, wd, lU, lV, we int32
	var lW, lX, wf, wg, lY, lZ, wh, wi, wj, aw, l6, wk, wl, wm, l7, l8 int32
	var l9, wn, a5, ma, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, mb int32
	var wz, wA, ax, dM, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, dN int32
	var wM, mc, wN, dO, cc, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY int32
	var md, wZ, me, w0, mf, w1, w2, mg, w3, mh, f, dP, w4 int32
	var w5, w6, w7, mi, mj, w8, w9, xa, xb, mk, ml, xc, xd, mm, mn, xe int64
	var xf, xg, xh, xi, mo, xj, xk, xl, xm, mp, xn, xo, xp int64
	_, _, _ = tT, tY, uQ
	B = l3
	a6 = 0
	mq = m.G0
	c = mq - 304
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(B)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ay)+100))
	if cd == a6 {
		goto aX
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cd)+104))
	*(*int32)(unsafe.Add(a, uint32(cd)+104)) = ms + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+100))
	if ce == 0 {
		a8 = dQ
		I = a7
		goto P
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ce)+104))
	mu = *(*int32)(unsafe.Add(a, uint32(ce)+108))
	if uint32(mu) <= uint32(mt) {
		dR = a7
		goto aY
	}
	a8 = dQ
	I = a7
P:
	if uint32(a8) < uint32(c) {
		goto aZ
	}
	dR = I
aY:
	mv = 1
	*(*uint8)(unsafe.Add(a, uint32(dR)+72)) = uint8(mv)
	f = 0
b:
	dP = *(*int32)(unsafe.Add(a, uint32(ay)+100))
	if dP != 0 {
		goto a0
	}
a1:
	m.G0 = c + 304
	m.StepsLeft = b
	return f
aZ:
	switch B - 44 {
	case 0:
		goto a2
	default:
	case 8:
		goto a3
	case 11:
		goto a4
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)+100))
	if ct == 0 {
		cv = a8
		cw = I
		goto Q
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(ct)+104))
	*(*int32)(unsafe.Add(a, uint32(ct)+104)) = n6 + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(I)+100))
	if cu == 0 {
		cv = fj
		cw = bd
		goto Q
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cu)+104))
	n8 = *(*int32)(unsafe.Add(a, uint32(cu)+108))
	if uint32(n8) <= uint32(n7) {
		fk = bd
		goto a5
	}
	cv = fj
	cw = bd
Q:
	if uint32(cv) < uint32(c) {
		goto a6
	}
	fk = cw
a5:
	n9 = 1
	*(*uint8)(unsafe.Add(a, uint32(fk)+72)) = uint8(n9)
	e = 0
a:
	dD = *(*int32)(unsafe.Add(a, uint32(I)+100))
	if dD != 0 {
		goto a7
	}
a8:
	if e != 0 {
		b9 = e
		goto o
	}
	f = 0
	goto b
aX:
	mr = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	a8 = mr
	I = ay
	goto P
o:
	ca = l0 + 624
	lp = l0 + 936
	lq = c + 297
	i = b9
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lr != 0 {
		goto a9
	}
	dE = 0
	m.StepsLeft = b - 1
	vN = Fn3359(m, lp, c+263, dE)
	a = m.M
	b = m.StepsLeft
	if vN == dE {
		f = dE
		goto b
	}
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+263)))
	dF = vO
ba:
	dG = dF & 255
	switch dG {
	case 0:
		goto bb
	default:
	case 8:
		goto bc
	case 11:
		goto bd
	}
	l6 = base.B2i32(dG == 15)
	if base.B2i32(l4&l6 == 0)&base.B2i32(dF&254 != 22) != 0 {
		goto be
	}
	if i == 35 {
		goto bf
	}
	m.StepsLeft = b - 1
	me = Fn2947(m, l0, dG, i, l1, l5)
	a = m.M
	b = m.StepsLeft
	if me != 0 {
		i = me
		goto g
	}
	f = 0
	goto b
i:
	b9 = 1
	goto o
a3:
	w = l0 + 936
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eq != 0 {
		goto bg
	}
	eu = 0
	m.StepsLeft = b - 1
	ne = Fn3359(m, w, c+272, eu)
	a = m.M
	b = m.StepsLeft
	if ne == eu {
		goto e
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	ci = nf
bh:
	if ci&255 != 8 {
		bc = ci
		cl = 1
		goto A
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ev != 0 {
		goto bi
	}
	ez = 0
	m.StepsLeft = b - 1
	nh = Fn3359(m, w, c+272, ez)
	a = m.M
	b = m.StepsLeft
	if nh == ez {
		goto e
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	eA = ni
bj:
	if eA&255 == 64 {
		goto bk
	}
	no = *(*int32)(unsafe.Add(a, uint32(l0)))
	np = *(*int32)(unsafe.Add(a, uint32(no)+4))
	m.StepsLeft = b - 1
	nq = m.T0[np].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+29)))
	if nr&2 != 0 {
		goto bl
	}
bm:
	nt = *(*int32)(unsafe.Add(a, uint32(l0)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	m.StepsLeft = b - 1
	nv = m.T0[nu].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+29)))
	if nw&4 != 0 {
		goto bn
	}
bo:
	if uint32(cj) <= 125 {
		goto bp
	}
	eC = 8573029
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = eC
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+256, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	en = 0
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = en
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	m2 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(m2)+4)))
	if m3&7 != 0 {
		goto B
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bb)+96))
	if eo != m4 {
		goto B
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+460))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+32))
	if m7 != 0 {
		goto B
	}
	b9 = 35
	goto o
a2:
	a9 = l0 + 936
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dS = *(*int32)(unsafe.Add(a, uint32(l0+mw<<5+628)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dT != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	my = Fn3359(m, a9, c+272, 1)
	a = m.M
	b = m.StepsLeft
	if my == 0 {
		goto R
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	dX = mz
bs:
	if dX&255 != 8 {
		goto bt
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dY != 0 {
		goto bu
	}
	d2 = 0
	m.StepsLeft = b - 1
	mB = Fn3359(m, a9, c+272, d2)
	a = m.M
	b = m.StepsLeft
	if mB == d2 {
		goto R
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	d3 = mC
bv:
	cf = d3 & 255
	if cf != 69 {
		goto bw
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(mE)+33)))
	if mF&1 == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871017
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	mG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+4)))
	if mH&7 != 0 {
		goto S
	}
	mI = *(*int32)(unsafe.Add(a, uint32(az)+96))
	if d6 != mI {
		goto S
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+460))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+32))
	if mL == 0 {
		goto i
	}
S:
	mM = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	mN = *(*int32)(unsafe.Add(a, uint32(az)+160))
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = mQ
	w5 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = w5
	m.StepsLeft = b - 1
	mR = Fn3150(m, mP, mO, 536871017, 0, mN, mM, c+192)
	a = m.M
	b = m.StepsLeft
	if mR != 0 {
		goto i
	}
R:
	f = 0
	goto b
bt:
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+mS<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(d7)
	ba = 0
	m.StepsLeft = b - 1
	mT = Fn2944(m, l0, l1, 1, d7, ba, ba)
	a = m.M
	b = m.StepsLeft
	if mT == ba {
		f = ba
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d8 != 0 {
		goto by
	}
	eb = c + 288
	cg = 0
	m.StepsLeft = b - 1
	mV = Fn3359(m, a9, eb, cg)
	a = m.M
	b = m.StepsLeft
	if mV == cg {
		f = cg
		goto b
	}
	ec = eb
bz:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if mW == 10 {
		goto bA
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ef = 1
	eg = ee + ef
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (eh - ef) & 3
	if eg != 0 {
		goto bB
	}
	ch = 0
	ej = c + 288
	m.StepsLeft = b - 1
	mX = Fn3359(m, a9, ej, ch)
	a = m.M
	b = m.StepsLeft
	if mX == ch {
		f = ch
		goto b
	}
	ek = ej
bC:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if mY != 15 {
		goto bD
	}
	em = 0
	m.StepsLeft = b - 1
	m1 = Fn2946(m, l0, l1, c+288, em)
	a = m.M
	b = m.StepsLeft
	if m1 != 0 {
		goto i
	}
	f = em
	goto b
br:
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dT - dU
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dV = (mx + dU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(dW)
	dX = dW
	goto bs
bu:
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dY - dZ
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d0 = (mA + dZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d0
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(d1)
	d3 = d1
	goto bv
bw:
	if uint32(cf) <= 125 {
		goto bE
	}
	d4 = 8573029
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8424571
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+208, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
bE:
	mD = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[415])))
	d4 = mD
	goto bF
bx:
	d5 = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, dS, 314, d5)
	a = m.M
	b = m.StepsLeft
	f = d5
	goto b
by:
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d8 - d9
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ea = (mU + d9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ea
	ec = l0 + ea<<5 + 624
	goto bz
bA:
	ed = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, dS, 315, ed)
	a = m.M
	b = m.StepsLeft
	f = ed
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ee
	ei = eh & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ei
	ek = l0 + ei<<5 + 624
	goto bC
bD:
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	el = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mZ + el
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (m0 - el) & 3
	goto i
B:
	m8 = *(*int32)(unsafe.Add(a, uint32(eo)+24))
	m9 = *(*int32)(unsafe.Add(a, uint32(bb)+160))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = nb
	w6 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = w6
	ep = 0
	m.StepsLeft = b - 1
	nc = Fn3150(m, na, I, 536871021, ep, m9, m8, c+224)
	a = m.M
	b = m.StepsLeft
	if nc == ep {
		f = en
		goto b
	}
	b9 = 35
	goto o
e:
	f = 0
	goto b
bg:
	er = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eq - er
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	es = (nd + er) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = es
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0+es<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(et)
	ci = et
	goto bh
A:
	eI = 0
	if base.B2i32(l4 == eI)|base.B2i32(bc&255 != 15) == eI {
		goto bG
	}
	fh = bc & 255
	if uint32(fh) <= 125 {
		goto bH
	}
	fi = 8573029
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = fi
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+240, 1)
	a = m.M
	b = m.StepsLeft
	goto e
bi:
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ev - ew
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ex = (ng + ew) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ex
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ex<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(ey)
	eA = ey
	goto bj
bk:
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk)+5)))
	if nl&2 != 0 {
		goto i
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nn = *(*int32)(unsafe.Add(a, uint32(l0+628+nm<<5)))
	eB = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, nn, 231, eB)
	a = m.M
	b = m.StepsLeft
	f = eB
	goto b
T:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eD != 0 {
		goto bJ
	}
	eH = 0
	m.StepsLeft = b - 1
	nz = Fn3359(m, w, c+272, eH)
	a = m.M
	b = m.StepsLeft
	if nz == eH {
		goto e
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	bc = nA
	cl = ck
	goto A
bl:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if ns == 68 {
		ck = 0
		goto T
	}
	goto bm
bn:
	if cj == 60 {
		ck = 2
		goto T
	}
	goto bo
bp:
	nx = *(*int32)(unsafe.Add(a, uint32(cj<<2)+uint32(_consts[415])))
	eC = nx
	goto bq
bJ:
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eD - eE
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eF = (ny + eE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(eG)
	bc = eG
	cl = ck
	goto A
bG:
	cm = 0
	m.StepsLeft = b - 1
	nB = Fn2907(m, l0, cm, l1, 1, cm)
	a = m.M
	b = m.StepsLeft
	if nB == cm {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eJ != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	nC = Fn3359(m, w, c+272, 1)
	a = m.M
	b = m.StepsLeft
	if nC == 0 {
		goto e
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eM = 1
	eN = nD + eM
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eN
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eO = (nE - eM) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eO
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	eP = eO
	cn = eN
	eQ = nF
bL:
	if base.B2i32(cl == 0)|base.B2i32(eQ&255 != 3) != 0 {
		goto C
	}
	if cn != 0 {
		goto bM
	}
	eU = c + 288
	m.StepsLeft = b - 1
	nG = Fn3359(m, w, eU, 1)
	a = m.M
	b = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if nG == 0 {
		cp = eV
		goto U
	}
	co = eV
	eW = eU
bN:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if nH == 3 {
		cp = co
		goto U
	}
	eX = 1
	eY = co + eX
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eY
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (nI - eX) & 3
	cp = eY
U:
	if cp != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	nK = Fn3359(m, w, c+272, 1)
	a = m.M
	b = m.StepsLeft
	if nK == 0 {
		goto e
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nL + e0
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (nM - e0) & 3
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	e1 = nN
bP:
	if e1&255 == 16 {
		goto C
	}
	cq = 0
	m.StepsLeft = b - 1
	nO = Fn2907(m, l0, cq, l1, 1, cq)
	a = m.M
	b = m.StepsLeft
	if nO == cq {
		goto e
	}
	e2 = c + 272
	U = w - 936
	nP = *(*int32)(unsafe.Add(a, uint32(U)+756))
	if nP != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	nS = Fn3359(m, w, e2, 1)
	a = m.M
	b = m.StepsLeft
	if nS != 0 {
		goto bR
	}
	e4 = 0
bS:
	e5 = e4
bT:
	if e5 == 0 {
		goto e
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if nV != 3 {
		goto C
	}
	nW = m.G0
	cs = nW - 16
	m.G0 = cs
	C = w - 936
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+756))
	if e6 != 0 {
		goto bU
	}
	e9 = cs + 15
	m.StepsLeft = b - 1
	nY = Fn3359(m, w, e9, 1)
	a = m.M
	b = m.StepsLeft
	if nY == 0 {
		goto V
	}
	fa = e9
bV:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if nZ == 3 {
		goto V
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+756))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(C)+756)) = n0 + fb
	n1 = *(*int32)(unsafe.Add(a, uint32(C)+752))
	*(*int32)(unsafe.Add(a, uint32(C)+752)) = (n1 - fb) & 3
V:
	m.G0 = cs + 16
C:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fc != 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	n3 = Fn3359(m, w, c+288, 2)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		goto e
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	fg = n4
bX:
	if fg&255 == 16 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
bK:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(eK+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(eL)
	eP = eK
	cn = eJ
	eQ = eL
	goto bL
bM:
	eR = 1
	eS = cn - eR
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eS
	eT = (eP + eR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eT
	co = eS
	eW = l0 + eT<<5 + 624
	goto bN
bO:
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(nJ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(eZ)
	e1 = eZ
	goto bP
bQ:
	nQ = *(*int32)(unsafe.Add(a, uint32(U)+752))
	e3 = 1
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(U+(nQ+e3)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(nR)
	e5 = e3
	goto bT
bR:
	nT = *(*int32)(unsafe.Add(a, uint32(U)+756))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(U)+756)) = nT + cr
	nU = *(*int32)(unsafe.Add(a, uint32(U)+752))
	*(*int32)(unsafe.Add(a, uint32(U)+752)) = (nU - cr) & 3
	e4 = cr
	goto bS
bU:
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(C)+756)) = e6 - e7
	nX = *(*int32)(unsafe.Add(a, uint32(C)+752))
	e8 = (nX + e7) & 3
	*(*int32)(unsafe.Add(a, uint32(C)+752)) = e8
	fa = C + e8<<5 + 624
	goto bV
bW:
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fc - fd
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fe = (n2 + fd) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fe
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fe<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(ff)
	fg = ff
	goto bX
bH:
	n5 = *(*int32)(unsafe.Add(a, uint32(fh<<2)+uint32(_consts[415])))
	fi = n5
	goto bI
a6:
	cx = 1
	switch B - 9 {
	case 0:
		goto bY
	default:
	case 2:
		goto bZ
	case 4:
		goto b0
	case 6:
		goto b1
	case 10, 12, 16, 17, 18:
		e = cx
		goto a
	case 11:
		goto b2
	case 13:
		goto b3
	case 14:
		goto b4
	case 15:
		goto b5
	case 19:
		goto b6
	case 20:
		goto b7
	case 44:
		goto b8
	}
	if base.B2i32(B == 17)|base.B2i32(uint32((B-56)&255) < 16) == 0 {
		goto b9
	}
	if B != 57 {
		goto p
	}
	c5 = l0 + 624
	tB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jD = c5 + tB<<5
	aQ = l0 + 936
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if tC == 0 {
		goto W
	}
	jE = c + 288
	c6 = l0 + 88
	jF = *(*int32)(unsafe.Add(a, uint32(jD)+8))
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	jG = 0
	tE = *(*int32)(unsafe.Add(a, uint32(c6)+528))
	bJ = tD - tE
	jH = bJ + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if uint32(jH) < uint32(c7) {
		goto ca
	}
	jK = jG
	jL = jG
cb:
	*(*uint8)(unsafe.Add(a, uint32(jE)+1)) = uint8(jL)
	*(*uint8)(unsafe.Add(a, uint32(jE))) = uint8(jK)
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+289)))
	if tH == 0 {
		goto cc
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if tI == 0 {
		goto W
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(c5+(tJ+1)&3<<5))))
	j3 = tK
cd:
	if j3&255 != 29 {
		goto p
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	t1 = *(*int32)(unsafe.Add(a, uint32(l0+t0<<5+628)))
	t2 = m.G0
	dj = t2 - 16
	m.G0 = dj
	E = aQ - 936
	j4 = *(*int32)(unsafe.Add(a, uint32(E)+756))
	if j4 != 0 {
		goto ce
	}
	j7 = dj + 15
	m.StepsLeft = b - 1
	t4 = Fn3359(m, aQ, j7, 0)
	a = m.M
	b = m.StepsLeft
	if t4 == 0 {
		goto X
	}
	j8 = j7
cf:
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	if t5 == 29 {
		goto X
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(E)+756))
	j9 = 1
	*(*int32)(unsafe.Add(a, uint32(E)+756)) = t6 + j9
	t7 = *(*int32)(unsafe.Add(a, uint32(E)+752))
	*(*int32)(unsafe.Add(a, uint32(E)+752)) = (t7 - j9) & 3
X:
	m.G0 = dj + 16
	ka = 1
	t8 = m.G0
	P = t8 - 16
	m.G0 = P
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	kc = int32(uint32(kb)>>(uint(ka)%32)) & 3
	if kc != 2 {
		goto cg
	}
ch:
	kd = l0 + 936
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ke != 0 {
		goto ci
	}
	ki = 0
	m.StepsLeft = b - 1
	ub = Fn3359(m, kd, P+15, ki)
	a = m.M
	b = m.StepsLeft
	if ub == ki {
		bV = 0
		goto D
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+15)))
	aY = uc
cj:
	if aY != 101 {
		bU = aY
		goto Y
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kj != 0 {
		goto ck
	}
	dk = 0
	m.StepsLeft = b - 1
	ue = Fn3359(m, kd, P+15, dk)
	a = m.M
	b = m.StepsLeft
	if ue == dk {
		bV = dk
		goto D
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(P)+15)))
	bU = uf
Y:
	kn = base.B2i32(aY == 101)
	if uint32((bU-56)&255) < 16 {
		goto Z
	}
	ko = bU & 255
	if uint32(ko-73) < 6 {
		goto Z
	}
	if ko != 17 {
		goto cl
	}
Z:
	m.StepsLeft = b - 1
	kp = Fn2681(m, l0, kn)
	a = m.M
	b = m.StepsLeft
	if kp != 0 {
		kr = kp
		goto aa
	}
	bV = 0
D:
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	uk = uj&249 | kc<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(uk)
	m.G0 = P + 16
	e = bV
	goto a
bY:
	if l2 != 0 {
		goto cm
	}
	R = 0
	kZ = 936
	S = l0 + kZ
	k0 = c + 288
	a3 = S - kZ
	k1 = *(*int32)(unsafe.Add(a, uint32(a3)+756))
	if k1 != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	vo = Fn3359(m, S, k0, R)
	a = m.M
	b = m.StepsLeft
	k3 = vo
co:
	if k3 == 0 {
		e = R
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	switch al - 11 {
	case 0, 2:
		goto cp
	default:
	}
	if base.B2i32(uint32((al-56)&255) < 16)|base.B2i32(uint32(al-73) < 6)|base.B2i32(al == 17) != 0 {
		goto ab
	}
	if uint32(al) <= 125 {
		goto cq
	}
	k4 = 8573029
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = k4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8511477
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+160, 1)
	a = m.M
	b = m.StepsLeft
	e = R
	goto a
b6:
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+8))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(u6)+32)))
	if u7&254 != 2 {
		e = cx
		goto a
	}
	kV = 0
	u8 = m.G0
	G = u8 - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = kV
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	u9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(u9)+4)))
	if va&7 != 0 {
		goto ac
	}
	vb = *(*int32)(unsafe.Add(a, uint32(b8)+96))
	if kW != vb {
		goto ac
	}
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+460))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+32))
	if ve == 0 {
		goto cs
	}
ac:
	vf = *(*int32)(unsafe.Add(a, uint32(kW)+24))
	vg = *(*int32)(unsafe.Add(a, uint32(b8)+160))
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vj = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = vj
	xm = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = xm
	kX = 0
	m.StepsLeft = b - 1
	vk = Fn3150(m, vi, vh, 536871021, kX, vg, vf, G)
	a = m.M
	b = m.StepsLeft
	if vk == kX {
		kY = kV
		goto ct
	}
cs:
	kY = 15
ct:
	m.G0 = G + 32
	if kY != 0 {
		e = cx
		goto a
	}
	e = 0
	goto a
b5:
	uK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kG = l0 + uK<<5
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+640)))
	Q = *(*int32)(unsafe.Add(a, uint32(kG)+628))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 1
	kH = c + 280
	kI = l0 + 940
	at = kI - 852
	ak = *(*int32)(unsafe.Add(a, uint32(at)+532))
	z = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(ak) < uint32(z) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn10874(m, ak, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jB = l0 + ty<<5
	tz = *(*int32)(unsafe.Add(a, uint32(jB+640)))
	xi = *(*int64)(unsafe.Add(a, uint32(jB+628)))
	*(*int64)(unsafe.Add(a, uint32(l0)+924)) = xi
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = tz
	e = 32
	goto a
b4:
	jA = 936
	m.StepsLeft = b - 1
	tx = Fn11115(m, l0+jA, jA)
	a = m.M
	b = m.StepsLeft
	e = tx
	goto a
b3:
	ju = 936
	as = l0 + ju
	m.StepsLeft = b - 1
	tp = Fn11115(m, as, ju)
	a = m.M
	b = m.StepsLeft
	if tp == 0 {
		goto cv
	}
	bI = as - 936
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 0
	m.StepsLeft = b - 1
	tq = Fn2906(m, l0, O, l1, 1, O)
	a = m.M
	b = m.StepsLeft
	if tq == O {
		e = O
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bI)+756))
	if jv != 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	ts = Fn3359(m, as, c+288, 1)
	a = m.M
	b = m.StepsLeft
	if ts == 0 {
		e = O
		goto a
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	jz = tt
cy:
	if jz&255 != 14 {
		goto cz
	}
	m.StepsLeft = b - 1
	tu = Fn3361(m, as, 96, c+272)
	a = m.M
	b = m.StepsLeft
	if tu == 0 {
		e = O
		goto a
	}
	m.StepsLeft = b - 1
	tv = Fn11115(m, as, 936)
	a = m.M
	b = m.StepsLeft
	if tv == 0 {
		e = O
		goto a
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if tw == 22 {
		goto cw
	}
	e = 1
	goto a
b1:
	aN = l0 + 936
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if s1 != 0 {
		goto cA
	}
	i7 = 0
	m.StepsLeft = b - 1
	s3 = Fn3359(m, aN, c+288, 1)
	a = m.M
	b = m.StepsLeft
	if s3 == i7 {
		e = i7
		goto a
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	i8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = s4 + i8
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (s5 - i8) & 3
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	i9 = s6
cB:
	if i9&255 == 16 {
		goto cC
	}
	aO = 0
	m.StepsLeft = b - 1
	c3 = Fn2906(m, l0, aO, l1, aO, l5)
	a = m.M
	b = m.StepsLeft
	if c3 == aO {
		e = aO
		goto a
	}
	jm = 16
	tl = m.G0
	aP = tl - jm
	m.G0 = aP
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jn != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	tn = Fn3359(m, l0+936, aP+15, 2)
	a = m.M
	b = m.StepsLeft
	if tn == 0 {
		goto cE
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+15)))
	jr = to
cF:
	if jm == jr {
		goto cG
	}
	js = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 272, js)
	a = m.M
	b = m.StepsLeft
	c4 = js
ad:
	m.G0 = aP + 16
	if c4 == 0 {
		e = aO
		goto a
	}
	switch c3 - 19 {
	case 0:
		goto cH
	default:
	case 11:
		jt = 28
		goto ae
	case 12:
		goto cI
	case 13, 14, 15:
		goto cJ
	}
	bH = c3
E:
	e = bH
	goto a
b0:
	p3 = m.G0
	d = p3 - 128
	m.G0 = d
	A = l0 + 628
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xb = *(*int64)(unsafe.Add(a, uint32(A+p4<<5)))
	g0 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+118)) = uint16(g0)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = g0
	g1 = l0 + 640
	L = l0 + 624
	Y = l0 + 936
	k = a6
	j = a6
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g2 != 0 {
		goto cK
	}
	g5 = 0
	m.StepsLeft = b - 1
	p5 = Fn3359(m, Y, d+111, g5)
	a = m.M
	b = m.StepsLeft
	if p5 == g5 {
		goto c
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	g6 = 1
	g7 = p6 + g6
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g7
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g8 = (p7 - g6) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g8
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	cG = g8
	bn = g7
	g9 = p8
cL:
	switch g9&255 - 9 {
	case 0:
		goto cM
	default:
	case 5:
		iL = cG
		cX = bn
		goto cN
	}
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aH = *(*int32)(unsafe.Add(a, uint32(A+(qE<<5+32)&96)))
	hv = 0
	m.StepsLeft = b - 1
	qF = Fn2936(m, l0, l1, hv, d+118, d+68, d+112)
	a = m.M
	b = m.StepsLeft
	if qF == hv {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch Z {
	case 0:
		goto cO
	case 1:
		goto cP
	case 2:
		goto cQ
	default:
	}
	h9 = 0
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(L+rE<<5))))
	if rF == 12 {
		by = h9
		goto F
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if cR == 0 {
		by = h9
		goto F
	}
	if 1 < uint32(Z-3) {
		goto cR
	}
	aK = 0
	rG = m.G0
	h = rG - 128
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aK
	*(*uint8)(unsafe.Add(a, uint32(h)+124)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(h)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 25954156
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = rH
	cS = h + 36
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cS
	if Z == 4 {
		goto cS
	}
	m.StepsLeft = b - 1
	rJ = Fn1158(m, h+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if rJ == 0 {
		aq = aK
		goto r
	}
cT:
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	rL = Fn3185(m, rK+240, h+12, cR)
	a = m.M
	b = m.StepsLeft
	if rL == 0 {
		aq = aK
		goto r
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+124)))
	if ia == bx {
		aq = 536871024
		goto r
	}
	ib = ia - bx
	rM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ic = rM + 240
	id = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(h)+24))
	rN = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if rN == 1 {
		goto cU
	}
	m.StepsLeft = b - 1
	rP = Fn3179(m, ic, id, ie+bx<<1, ib)
	a = m.M
	b = m.StepsLeft
	ig = rP
cV:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+124)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = rQ
	aq = ig
r:
	rR = *(*int32)(unsafe.Add(a, uint32(h)+116))
	switch rR - 1 {
	case 0:
		goto cW
	case 1:
		goto cX
	default:
	}
G:
	m.G0 = h + 128
	if aq == 0 {
		goto c
	}
	by = aq
F:
	ik = Z - 3
	if 8 <= uint32(ik) {
		goto cY
	}
	cT = 0
	il = base.B2i32(Z == 6) | base.B2i32(Z == 8)
	m.StepsLeft = b - 1
	rS = Fn2931(m, l0, 10, aH, cT, il, by, base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272))>>(uint(base.I64_extend_i32_u(ik<<3))%64)))&15, il, base.B2i32(uint32(Z-7) < 2), cT)
	a = m.M
	b = m.StepsLeft
	if rS == cT {
		goto c
	}
	if l5 == 0 {
		l = k
		n = j
		goto d
	}
	rT = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if rT == 1 {
		l = k
		n = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
cZ:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	l = k
	n = j
d:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iD != 0 {
		goto c0
	}
	iG = d + 80
	m.StepsLeft = b - 1
	sF = Fn3359(m, Y, iG, 2)
	a = m.M
	b = m.StepsLeft
	if sF == 0 {
		goto c
	}
	iH = iG
c1:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if sG == 3 {
		goto c2
	}
	sH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iI = 1
	iJ = sH + iI
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iJ
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iK = (sI - iI) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iK
	iL = iK
	cX = iJ
cN:
	if cX == 0 {
		goto c3
	}
	iM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cX - iM
	iN = (iL + iM) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(L+iN<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(iO)
	iP = iO
c4:
	if iP == 14 {
		goto c5
	}
	iQ = base.I32_wrap_i64(xb)
	aL = m.G0
	ad = aL + -64
	m.G0 = ad
	m.StepsLeft = b - 1
	u = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	iR = u + 12
	*(*int32)(unsafe.Add(a, uint32(u))) = iR
	m.StepsLeft = b - 1
	aM = Fn3273(m, l0+88, iQ)
	a = m.M
	b = m.StepsLeft
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(iS) <= uint32(aM) {
		goto c7
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	iT = sQ + aM
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	sS = *(*int32)(unsafe.Add(a, uint32(sR+aM<<2)))
	cY = iQ - sS
	if aM != 0 {
		goto c8
	}
	iX = 1073741823
	if uint32(cY-iX) < 3221225472 {
		bE = iX
		goto af
	}
	iY = 1073741823
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+52))
	iZ = sU + cY
	if uint32(iY) <= uint32(iZ) {
		goto c9
	}
	i0 = iZ
da:
	bE = i0
af:
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = bE
	i1 = aL + -11
	i2 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, i1, i2, aL+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = iT
	i3 = aL + -22
	m.StepsLeft = b - 1
	Fn2728(m, i3, i2, aL+-48)
	a = m.M
	b = m.StepsLeft
	sV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	sW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i3
	m.StepsLeft = b - 1
	sX = Fn1116(m, u, sW, sV, iT, bE, 192, ad)
	a = m.M
	b = m.StepsLeft
	if sX != 0 {
		goto db
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if i4 != 0 {
		goto dc
	}
	c0 = cZ
dd:
	if c0 != iR {
		goto de
	}
df:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
ag:
	m.G0 = ad - -64
dg:
	ar = 0
j:
	m.G0 = d + 128
	e = ar
	goto a
bZ:
	q = m.G0
	g = q + -64
	m.G0 = g
	fD = l0 + 628
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w7 = *(*int64)(unsafe.Add(a, uint32(fD+oq<<5)))
	K = l0 + 936
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fE != 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	os = Fn3359(m, K, q+-9, 1)
	a = m.M
	b = m.StepsLeft
	if os == 0 {
		aF = a6
		goto s
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(g)+55)))
	fI = ot
di:
	fJ = 30
	if fI&255 == 12 {
		aF = fJ
		goto s
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ou + fK
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ov - fK) & 3
	fL = l0 + 628
	aB = l0 + 624
	fM = 268435453
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fN != 0 {
		goto dk
	}
	m.StepsLeft = b - 1
	ow = Fn3359(m, K, q+-10, 1)
	a = m.M
	b = m.StepsLeft
	if ow == 0 {
		goto f
	}
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fQ = 1
	fR = ox + fQ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fR
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fS = (oy - fQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fS
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	V = fR
	aC = fS
	fT = oz
dl:
	switch fT&255 - 3 {
	case 0:
		goto dm
	default:
	case 6:
		goto dn
	case 9:
		cC = V
		gD = aC
		goto do
	}
	if V == 0 {
		goto dp
	}
	gl = aC
dq:
	mj = *(*int64)(unsafe.Add(a, uint32(fL+(gl<<5+32)&96)))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l0
	m.StepsLeft = b - 1
	W = Fn2907(m, l0, bi, l1, 1, q+-40)
	a = m.M
	b = m.StepsLeft
	if W == bi {
		goto f
	}
	if W == 33 {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = mj
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = mj
	r = q + -40
	if W == 27 {
		goto ds
	}
dt:
	if (W-21)&-7 != 0 {
		goto du
	}
	gn = 0
dv:
	if gn == 0 {
		goto dw
	}
	pq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if pq != 1 {
		goto ah
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if pr == 1 {
		goto ah
	}
	ps = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = pu
ah:
	pv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if pv != 1 {
		goto ai
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if pw == 1 {
		goto ai
	}
	px = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = px
	py = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = pz
ai:
	pA = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if pA == 1 {
		goto k
	}
	if uint32(W-15) <= 4 {
		goto dx
	}
	gt = W & -2
	if gt == 30 {
		goto k
	}
	pF = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = pF
	if base.B2i32(gt != 28)|0 == 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
k:
	bj = 1
H:
	if bj == 0 {
		goto f
	}
l:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gv != 0 {
		goto dz
	}
	gy = q + -40
	m.StepsLeft = b - 1
	pH = Fn3359(m, K, gy, 1)
	a = m.M
	b = m.StepsLeft
	if pH == 0 {
		goto f
	}
	gz = gy
dA:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if pI == 3 {
		goto dB
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gA = 1
	gB = pJ + gA
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gB
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gC = (pK - gA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gC
	cC = gB
	gD = gC
do:
	if cC == 0 {
		goto dC
	}
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cC - gE
	gF = (gD + gE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gF
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aB+gF<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(gG)
	gJ = gG
dD:
	if gJ&255 == 12 {
		aF = fJ
		goto s
	}
	gK = base.I32_wrap_i64(w7)
	aD = m.G0
	X = aD + -64
	m.G0 = X
	m.StepsLeft = b - 1
	t = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto dE
	}
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	gL = t + 12
	*(*int32)(unsafe.Add(a, uint32(t))) = gL
	m.StepsLeft = b - 1
	aE = Fn3273(m, l0+88, gK)
	a = m.M
	b = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(gM) <= uint32(aE) {
		goto dF
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	gN = pS + aE
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	pU = *(*int32)(unsafe.Add(a, uint32(pT+aE<<2)))
	cD = gK - pU
	if aE != 0 {
		goto dG
	}
	gR = 1073741823
	if uint32(cD-gR) < 3221225472 {
		bk = gR
		goto aj
	}
	gS = 1073741823
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+52))
	gT = pW + cD
	if uint32(gS) <= uint32(gT) {
		goto dH
	}
	gU = gT
dI:
	bk = gU
aj:
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = bk
	gV = aD + -11
	gW = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, gV, gW, aD+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = gN
	gX = aD + -22
	m.StepsLeft = b - 1
	Fn2728(m, gX, gW, aD+-48)
	a = m.M
	b = m.StepsLeft
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(X))) = gX
	m.StepsLeft = b - 1
	pZ = Fn1116(m, t, pY, pX, gN, bk, 182, X)
	a = m.M
	b = m.StepsLeft
	if pZ != 0 {
		goto dJ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	gY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if gY != 0 {
		goto dK
	}
	cF = cE
dL:
	if cF != gL {
		goto dM
	}
dN:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
ak:
	m.G0 = X - -64
f:
	aF = 0
s:
	m.G0 = g - -64
	e = aF
	goto a
b8:
	m.StepsLeft = b - 1
	op = Fn2928(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	e = op
	goto a
b7:
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ob = *(*int32)(unsafe.Add(a, uint32(l0+oa<<5+628)))
	fl = 0
	oc = m.G0
	J = oc - 16
	m.G0 = J
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	fn = int32(uint32(fm)>>1) & 3
	if fn != 2 {
		goto dO
	}
dP:
	fo = l0 + 936
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fp != 0 {
		goto dQ
	}
	ft = 0
	m.StepsLeft = b - 1
	of = Fn3359(m, fo, J+15, ft)
	a = m.M
	b = m.StepsLeft
	if of == ft {
		bf = fl
		goto I
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(J)+15)))
	aA = og
dR:
	if aA != 101 {
		be = aA
		goto al
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fu != 0 {
		goto dS
	}
	cy = 0
	m.StepsLeft = b - 1
	oi = Fn3359(m, fo, J+15, cy)
	a = m.M
	b = m.StepsLeft
	if oi == cy {
		bf = cy
		goto I
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+15)))
	be = oj
al:
	fy = base.B2i32(aA == 101)
	if uint32((be-56)&255) < 16 {
		goto am
	}
	fz = be & 255
	if uint32(fz-73) < 6 {
		goto am
	}
	if fz != 17 {
		goto dT
	}
am:
	m.StepsLeft = b - 1
	fA = Fn2681(m, l0, fy)
	a = m.M
	b = m.StepsLeft
	if fA != 0 {
		fC = fA
		goto an
	}
	bf = 0
I:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	oo = on&249 | fn<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(oo)
	m.G0 = J + 16
	e = bf
	goto a
dO:
	od = fm&249 | 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(od)
	goto dP
dQ:
	fq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fp - fq
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fr = (oe + fq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fr
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fr<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(J)+15)) = uint8(fs)
	aA = fs
	goto dR
dS:
	fv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fu - fv
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fw = (oh + fv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fw<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(J)+15)) = uint8(fx)
	be = fx
	goto al
an:
	cz = 0
	m.StepsLeft = b - 1
	om = Fn2931(m, l0, 10, ob, cz, fy, fC, cz, base.B2i32(aA == 101), fl, cz)
	a = m.M
	b = m.StepsLeft
	bf = om
	goto I
dT:
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ok + fB
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ol - fB) & 3
	fC = 0
	goto an
dh:
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fE - fF
	or = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fG = (or + fF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fG<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+55)) = uint8(fH)
	fI = fH
	goto di
dC:
	m.StepsLeft = b - 1
	pO = Fn3359(m, K, q+-40, 2)
	a = m.M
	b = m.StepsLeft
	if pO == 0 {
		goto f
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	gJ = pP
	goto dD
dU:
	gI = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, gI, 1)
	a = m.M
	b = m.StepsLeft
	aF = gI
	goto s
dk:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aB+(fO+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+54)) = uint8(fP)
	V = fN
	aC = fO
	fT = fP
	goto dl
h:
	gH = fM - 1
	if gH != 0 {
		fM = gH
		goto dj
	}
	goto dU
dB:
	if l5 == 0 {
		goto h
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	if pL != 9 {
		goto h
	}
	pM = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if pM == 1 {
		goto h
	}
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xa = *(*int64)(unsafe.Add(a, uint32(fD+pN<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(xa)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	goto h
dn:
	if V != 0 {
		goto dV
	}
	f2 = q + -40
	m.StepsLeft = b - 1
	oE = Fn3359(m, K, f2, 1)
	a = m.M
	b = m.StepsLeft
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if oE == 0 {
		cB = f3
		goto ao
	}
	cA = f3
	f4 = f2
dW:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	if oF == 9 {
		cB = cA
		goto ao
	}
	f5 = 1
	f6 = cA + f5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f6
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (oG - f5) & 3
	cB = f6
ao:
	if cB != 0 {
		goto dX
	}
	m.StepsLeft = b - 1
	oI = Fn3359(m, K, q+-40, 1)
	a = m.M
	b = m.StepsLeft
	if oI == 0 {
		goto f
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oJ + f7
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f8 = (oK - f7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = f8
	f9 = f8
dY:
	mi = *(*int64)(unsafe.Add(a, uint32(fL+(f9<<5+32)&96)))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l0
	o = q + -40
	m.StepsLeft = b - 1
	ao = Fn2907(m, l0, bg, l1, 1, o)
	a = m.M
	b = m.StepsLeft
	if ao == bg {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = mi
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = mi
	ga = q + -56
	if ao == 27 {
		goto dZ
	}
d0:
	if (ao-21)&-7 != 0 {
		goto d1
	}
	gc = 0
d2:
	if gc == 0 {
		goto d3
	}
	oS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if oS != 1 {
		goto ap
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if oT == 1 {
		goto ap
	}
	oU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = oW
ap:
	oX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if oX != 1 {
		goto aq
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if oY == 1 {
		goto aq
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = o1
aq:
	o2 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if o2 == 1 {
		goto m
	}
	if uint32(ao-15) <= 4 {
		goto d4
	}
	gh = ao & -2
	if gh == 30 {
		goto m
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = o7
	if base.B2i32(gh != 28)|0 == 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
m:
	bh = 1
J:
	if bh != 0 {
		goto l
	}
	goto f
dm:
	if V != 0 {
		goto d6
	}
	fW = q + -40
	m.StepsLeft = b - 1
	oA = Fn3359(m, K, fW, 1)
	a = m.M
	b = m.StepsLeft
	if oA == 0 {
		goto h
	}
	fX = fW
d7:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if oB == 3 {
		goto h
	}
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oC + fY
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (oD - fY) & 3
	goto h
d6:
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = V - fU
	fV = (aC + fU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fV
	fX = aB + fV<<5
	goto d7
dV:
	fZ = 1
	f0 = V - fZ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f0
	f1 = (aC + fZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = f1
	cA = f0
	f4 = aB + f1<<5
	goto dW
dX:
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f9 = oH
	goto dY
dZ:
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(gb)+33)))
	oN = oM & 65023
	*(*uint16)(unsafe.Add(a, uint32(gb)+33)) = uint16(oN)
	goto d0
d1:
	gc = l5
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if oO != 1 {
		goto m
	}
	oP = *(*int32)(unsafe.Add(a, uint32(o)))
	oQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gd = 0
	m.StepsLeft = b - 1
	Fn2623(m, oP, oQ, oR, gd)
	a = m.M
	b = m.StepsLeft
	bh = gd
	goto J
d4:
	o3 = *(*int32)(unsafe.Add(a, uint32(ga)))
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(o4)+8))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+5)))
	if o5&1 == 0 {
		goto d8
	}
d9:
	switch ao - 16 {
	case 0:
		gf = 172
		goto ar
	default:
		goto m
	case 2:
		goto ea
	}
d8:
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(ge)+33)))
	if o6&64 == 0 {
		goto m
	}
	goto d9
ar:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = gf
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = o3
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gg
	bh = gg
	goto J
ea:
	gf = 173
	goto ar
d5:
	gi = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gi
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	bh = gi
	goto J
dp:
	m.StepsLeft = b - 1
	o8 = Fn3359(m, K, q+-40, 1)
	a = m.M
	b = m.StepsLeft
	if o8 == 0 {
		goto f
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o9 + gj
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gk = (pa - gj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gk
	gl = gk
	goto dq
dr:
	if l5 == 0 {
		goto eb
	}
	pf = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if pf != 1 {
		goto as
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if pg == 1 {
		goto as
	}
	w8 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = w8
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
as:
	ph = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ph != 1 {
		goto l
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if pi == 1 {
		goto l
	}
	w9 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = w9
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
	goto l
eb:
	pb = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if pb != 1 {
		goto l
	}
	pc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	pd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	pe = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	Fn2623(m, pc, pd, pe, 0)
	a = m.M
	b = m.StepsLeft
	goto f
ds:
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(gm)+33)))
	pl = pk & 65023
	*(*uint16)(unsafe.Add(a, uint32(gm)+33)) = uint16(pl)
	goto dt
du:
	gn = l5
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	pm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if pm != 1 {
		goto k
	}
	pn = *(*int32)(unsafe.Add(a, uint32(r)))
	po = *(*int32)(unsafe.Add(a, uint32(r)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gp = 0
	m.StepsLeft = b - 1
	Fn2623(m, pn, po, pp, gp)
	a = m.M
	b = m.StepsLeft
	bj = gp
	goto H
dx:
	pB = *(*int32)(unsafe.Add(a, uint32(g)))
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(pC)+8))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+5)))
	if pD&1 == 0 {
		goto ec
	}
ed:
	switch W - 16 {
	case 0:
		gr = 172
		goto at
	default:
		goto k
	case 2:
		goto ee
	}
ec:
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(gq)+33)))
	if pE&64 == 0 {
		goto k
	}
	goto ed
at:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = gr
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = pB
	gs = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gs
	bj = gs
	goto H
ee:
	gr = 173
	goto at
dy:
	gu = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	bj = gu
	goto H
dz:
	gw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gv - gw
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gx = (pG + gw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gx
	gz = aB + gx<<5
	goto dA
dF:
	m.StepsLeft = b - 1
	Fn10874(m, aE, gM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pR = 1
	*(*uint8)(unsafe.Add(a, uint32(pQ)+73)) = uint8(pR)
	goto ak
dG:
	gO = 1073741823
	gP = cD + 1
	if uint32(gO) <= uint32(gP) {
		goto ef
	}
	gQ = gP
eg:
	bk = gQ
	goto aj
ef:
	gQ = gO
	goto eg
dH:
	gU = gS
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn2729(m, l0, t, 180)
	a = m.M
	b = m.StepsLeft
	goto ak
dK:
	bl = cE
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	if bm != 0 {
		goto ei
	}
ej:
	gZ = bl + 4
	if uint32(gZ) < uint32(cE+gY<<2) {
		bl = gZ
		goto eh
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(t)))
	cF = p2
	goto dL
ei:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+28)))
	if p0&1 != 0 {
		goto ek
	}
el:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto ej
ek:
	p1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Fn1062(m, p1)
	a = m.M
	b = m.StepsLeft
	goto el
dM:
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	goto dN
c:
	ar = 0
	goto j
c5:
	ar = 31
	goto j
c3:
	m.StepsLeft = b - 1
	sM = Fn3359(m, Y, d+80, 2)
	a = m.M
	b = m.StepsLeft
	if sM == 0 {
		goto dg
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	iP = sN
	goto c4
cK:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(L+(g3+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+111)) = uint8(g4)
	cG = g3
	bn = g2
	g9 = g4
	goto cL
c2:
	if l5 == 0 {
		k = l
		j = n
		goto q
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	if sJ != 9 {
		k = l
		j = n
		goto q
	}
	sK = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if sK == 1 {
		k = l
		j = n
		goto q
	}
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xh = *(*int64)(unsafe.Add(a, uint32(A+sL<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(xh)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	k = l
	j = n
	goto q
cM:
	if bn != 0 {
		goto em
	}
	hd = d + 80
	he = 0
	m.StepsLeft = b - 1
	p9 = Fn3359(m, Y, hd, he)
	a = m.M
	b = m.StepsLeft
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if p9 == he {
		cI = hf
		goto au
	}
	cH = hf
	hg = hd
en:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	if qa == 9 {
		cI = cH
		goto au
	}
	hh = 1
	hi = cH + hh
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hi
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (qb - hh) & 3
	cI = hi
au:
	if cI != 0 {
		goto eo
	}
	m.StepsLeft = b - 1
	qd = Fn3359(m, Y, d+80, 1)
	a = m.M
	b = m.StepsLeft
	if qd == 0 {
		goto c
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qe + hj
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hk = (qf - hj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hk
	hl = hk
ep:
	mk = *(*int64)(unsafe.Add(a, uint32(A+(hl<<5+32)&96)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0
	p = d + 80
	m.StepsLeft = b - 1
	ap = Fn2907(m, l0, bo, l1, 1, p)
	a = m.M
	b = m.StepsLeft
	if ap == bo {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = mk
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = mk
	cJ = d + 56
	if ap == 27 {
		goto eq
	}
er:
	if (ap-21)&-7 != 0 {
		goto es
	}
	hn = 0
et:
	if hn == 0 {
		goto eu
	}
	qn = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if qn != 1 {
		goto av
	}
	qo = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if qo == 1 {
		goto av
	}
	qp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = qr
av:
	qs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if qs != 1 {
		goto aw
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if qt == 1 {
		goto aw
	}
	qu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = qw
aw:
	qx = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if qx == 1 {
		goto t
	}
	if uint32(ap-15) <= 4 {
		goto ev
	}
	hs = ap & -2
	if hs == 30 {
		goto ew
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = qD
	if base.B2i32(hs != 28)|1 == 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
t:
	aG = 1
u:
	if aG != 0 {
		l = k
		n = j
		goto d
	}
	goto c
em:
	ha = 1
	hb = bn - ha
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hb
	hc = (cG + ha) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hc
	cH = hb
	hg = L + hc<<5
	goto en
eo:
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hl = qc
	goto ep
eq:
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(qg)+8))
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(hm)+33)))
	qi = qh & 65023
	*(*uint16)(unsafe.Add(a, uint32(hm)+33)) = uint16(qi)
	goto er
es:
	hn = l5
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	qj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if qj != 1 {
		goto t
	}
	qk = *(*int32)(unsafe.Add(a, uint32(p)))
	ql = *(*int32)(unsafe.Add(a, uint32(p)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ho = 0
	m.StepsLeft = b - 1
	Fn2623(m, qk, ql, qm, ho)
	a = m.M
	b = m.StepsLeft
	aG = ho
	goto u
ev:
	qy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(qz)+8))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+5)))
	if qA&1 == 0 {
		goto ey
	}
ez:
	switch ap - 16 {
	case 0:
		hq = 172
		goto ax
	default:
		goto t
	case 2:
		goto eA
	}
ey:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(hp)+33)))
	if qB&64 == 0 {
		goto t
	}
	goto ez
ax:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = hq
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = qy
	hr = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = hr
	aG = hr
	goto u
eA:
	hq = 173
	goto ax
ew:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	ht = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = ht
	qC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = qC
	aG = ht
	goto u
ex:
	hu = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = hu
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	aG = hu
	goto u
K:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	so = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(so)+4)))
	if sp&7 != 0 {
		goto ay
	}
	sq = *(*int32)(unsafe.Add(a, uint32(bD)+96))
	if iz != sq {
		goto ay
	}
	sr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+460))
	st = *(*int32)(unsafe.Add(a, uint32(ss)+32))
	if st == 0 {
		goto eB
	}
ay:
	su = *(*int32)(unsafe.Add(a, uint32(iz)+24))
	sv = *(*int32)(unsafe.Add(a, uint32(bD)+160))
	sw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sy = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = sy
	xg = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = xg
	iA = 0
	m.StepsLeft = b - 1
	sz = Fn3150(m, sx, sw, ab, iA, sv, su, d+16)
	a = m.M
	b = m.StepsLeft
	if sz == iA {
		goto c
	}
eB:
	if l5 == 0 {
		l = k
		n = j
		goto d
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if sA == 1 {
		l = k
		n = j
		goto d
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(sB)+8))
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+5)))
	if sC&1 == 0 {
		goto eC
	}
eD:
	switch cW - 16 {
	case 0:
		iC = 172
		goto az
	default:
		l = k
		n = j
		goto d
	case 2:
		goto eE
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	io = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	r0 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(r0)+4)))
	if r1&7 != 0 {
		goto aA
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(bC)+96))
	if io != r2 {
		goto aA
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+460))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+32))
	if r5 == 0 {
		goto eF
	}
aA:
	r6 = *(*int32)(unsafe.Add(a, uint32(io)+24))
	r7 = *(*int32)(unsafe.Add(a, uint32(bC)+160))
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sa = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = sa
	xe = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = xe
	ip = 0
	m.StepsLeft = b - 1
	sb = Fn3150(m, r9, r8, ac, ip, r7, r6, d+40)
	a = m.M
	b = m.StepsLeft
	if sb == ip {
		goto c
	}
eF:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iq != 0 {
		goto eG
	}
	it = d + 80
	iu = 0
	m.StepsLeft = b - 1
	sd = Fn3359(m, Y, it, iu)
	a = m.M
	b = m.StepsLeft
	if sd == iu {
		goto aB
	}
	iv = it
eH:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	if se == 110 {
		goto aB
	}
	sf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = sf + iw
	sg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (sg - iw) & 3
aB:
	if j != 0 {
		goto aC
	}
	if l5 == 0 {
		goto eI
	}
	sh = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if sh == 1 {
		goto aC
	}
	si = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xf = *(*int64)(unsafe.Add(a, uint32(A+si<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 188
	*(*uint32)(unsafe.Add(a, uint32(l5)+8)) = uint32(xf)
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
aC:
	if bB == 16 {
		goto eJ
	}
	ix = 0
eK:
	if bB == 18 {
		goto eL
	}
	cU = ix
eM:
	if cU != 0 {
		goto eN
	}
eO:
	iy = 1
	cV = 0
	m.StepsLeft = b - 1
	sn = Fn2907(m, l0, cV, l1, iy, cV)
	a = m.M
	b = m.StepsLeft
	if sn == cV {
		goto c
	}
	l = k
	n = iy
	goto d
cY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	in = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rZ = *(*int32)(unsafe.Add(a, uint32(in)+168))
	*(*int32)(unsafe.Add(a, uint32(in)+168)) = rZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	bB = 16
	goto L
eQ:
	rX = m.G0
	bA = rX - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(bA))) = cO
	m.StepsLeft = b - 1
	rY = Fn10873(m, 8584077, bA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = rY
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	im = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rW = *(*int32)(unsafe.Add(a, uint32(im)+168))
	*(*int32)(unsafe.Add(a, uint32(im)+168)) = rW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	cW = 16
	goto K
eS:
	rU = m.G0
	bz = rU - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = hO
	*(*int32)(unsafe.Add(a, uint32(bz))) = cL
	m.StepsLeft = b - 1
	rV = Fn10873(m, 8584077, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = rV
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hY = hX << 5
	bu = L + hY
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32((bv-17)&255) <= 1 {
		goto eT
	}
	h3 = 255
	h4 = (bv&h3 - 25) & h3
	if uint32(h4) <= 81 {
		goto eU
	}
	h5 = 0
eV:
	h6 = bv
	h7 = hY
	cQ = h5
eW:
	rB = *(*int32)(unsafe.Add(a, uint32(A+h7)))
	m.StepsLeft = b - 1
	rC = Fn2679(m, l0, cQ, rB, l1, h6&255)
	a = m.M
	b = m.StepsLeft
	if rC != 0 {
		goto eX
	}
	ac = 0
eY:
	if ac == 536870925 {
		goto eP
	}
	if ac == 0 {
		goto c
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mn = *(*int64)(unsafe.Add(a, uint32(A+rD<<5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = ac
	if ac == 536870934 {
		goto eZ
	}
e0:
	if ac == 536871040 {
		goto e1
	}
	h8 = 15
e2:
	bB = h8
	goto L
cP:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hM = hL << 5
	br = L + hM
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if uint32((bs-17)&255) <= 1 {
		goto e3
	}
	hR = 255
	hS = (bs&hR - 25) & hR
	if uint32(hS) <= 81 {
		goto e4
	}
	hT = 0
e5:
	hU = bs
	hV = hM
	cN = hT
e6:
	rq = *(*int32)(unsafe.Add(a, uint32(A+hV)))
	m.StepsLeft = b - 1
	rr = Fn2679(m, l0, cN, rq, l1, hU&255)
	a = m.M
	b = m.StepsLeft
	if rr != 0 {
		goto e7
	}
	ab = 0
e8:
	if ab == 536870925 {
		goto eR
	}
	if ab == 0 {
		goto c
	}
	rs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mm = *(*int64)(unsafe.Add(a, uint32(A+rs<<5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = ab
	if ab == 536870934 {
		goto e9
	}
fa:
	if ab == 536871040 {
		goto fb
	}
	hW = 15
fc:
	cW = hW
	goto K
cO:
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if qG != 0 {
		goto fd
	}
	m.StepsLeft = b - 1
	qI = Fn3359(m, Y, d+80, 1)
	a = m.M
	b = m.StepsLeft
	if qI == 0 {
		goto c
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qJ + hw
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hx = (qK - hw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hx
	hy = hx
fe:
	ml = *(*int64)(unsafe.Add(a, uint32(A+(hy<<5+32)&96)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0
	m.StepsLeft = b - 1
	aa = Fn2907(m, l0, bp, l1, 1, d+80)
	a = m.M
	b = m.StepsLeft
	if aa == bp {
		goto c
	}
	if aa == 33 {
		goto ff
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ml
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = ml
	hA = d + 8
	s = d + 80
	if aa == 27 {
		goto fg
	}
fh:
	if (aa-21)&-7 != 0 {
		goto fi
	}
	hC = 0
fj:
	if hC == 0 {
		goto fk
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if q0 != 1 {
		goto aD
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if q1 == 1 {
		goto aD
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = q4
aD:
	q5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if q5 != 1 {
		goto aE
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if q6 == 1 {
		goto aE
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = q8
	q9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = q9
aE:
	ra = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if ra == 1 {
		goto n
	}
	if uint32(aa-15) <= 4 {
		goto fl
	}
	hH = aa & -2
	if hH == 30 {
		goto n
	}
	rf = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = rf
	if base.B2i32(hH != 28)|0 == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
n:
	bq = 1
M:
	if bq == 0 {
		goto c
	}
v:
	rg = *(*int32)(unsafe.Add(a, uint32(d)+112))
	hJ = base.B2i32(rg == 536871281)
	if k&hJ == 0 {
		goto fn
	}
	if l5 == 0 {
		goto fo
	}
	cK = 1
	rh = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if rh == cK {
		l = cK
		n = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 216
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
	l = cK
	n = j
	goto d
fd:
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hy = qH
	goto fe
ff:
	if l5 == 0 {
		goto fp
	}
	qP = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if qP != 1 {
		goto aF
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if qQ == 1 {
		goto aF
	}
	xc = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = xc
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
aF:
	qR = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if qR != 1 {
		goto v
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if qS == 1 {
		goto v
	}
	xd = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = xd
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
	goto v
fp:
	qL = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if qL != 1 {
		goto v
	}
	qM = *(*int32)(unsafe.Add(a, uint32(d)+80))
	qN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	qO = *(*int32)(unsafe.Add(a, uint32(d)+92))
	hz = 0
	m.StepsLeft = b - 1
	Fn2623(m, qM, qN, qO, hz)
	a = m.M
	b = m.StepsLeft
	ar = hz
	goto j
fg:
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(qT)+8))
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(hB)+33)))
	qV = qU & 65023
	*(*uint16)(unsafe.Add(a, uint32(hB)+33)) = uint16(qV)
	goto fh
fi:
	hC = l5
	goto fj
fk:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	qW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if qW != 1 {
		goto n
	}
	qX = *(*int32)(unsafe.Add(a, uint32(s)))
	qY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	qZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hD = 0
	m.StepsLeft = b - 1
	Fn2623(m, qX, qY, qZ, hD)
	a = m.M
	b = m.StepsLeft
	bq = hD
	goto M
fl:
	rb = *(*int32)(unsafe.Add(a, uint32(hA)))
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(rc)+8))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+5)))
	if rd&1 == 0 {
		goto fq
	}
fr:
	switch aa - 16 {
	case 0:
		hF = 172
		goto aG
	default:
		goto n
	case 2:
		goto fs
	}
fq:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(hE)+33)))
	if re&64 == 0 {
		goto n
	}
	goto fr
aG:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = hF
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = rb
	hG = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = hG
	bq = hG
	goto M
fs:
	hF = 173
	goto aG
fm:
	hI = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = hI
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	bq = hI
	goto M
fn:
	l = hJ | k
	n = j
	goto d
fo:
	hK = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, aH, 216, hK)
	a = m.M
	b = m.StepsLeft
	ar = hK
	goto j
e3:
	ri = *(*int32)(unsafe.Add(a, uint32(br)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if bt&-268435456 == 268435456 {
		goto ft
	}
	cM = bt & -268238848
	if cM != 537001984 {
		goto fu
	}
	aI = 2
w:
	if aI != rj-ri {
		goto fv
	}
	hP = bs
fw:
	hQ = hL << 5
	ro = *(*int32)(unsafe.Add(a, uint32(g1+hQ)))
	hU = hP
	hV = hQ
	cN = ro
	goto e6
ft:
	cL = bt & 268435455
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+276))
	if uint32(hO) <= uint32(cL) {
		goto eS
	}
	rk = *(*int32)(unsafe.Add(a, uint32(hN)+272))
	rl = *(*int32)(unsafe.Add(a, uint32(rk+cL<<2)))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+4))
	aI = rm
	goto w
fx:
	aI = 3
	goto w
fu:
	if cM == 536936448 {
		aI = 1
		goto w
	}
	if cM != 536870912 {
		goto fx
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bt&65535*12)+uint32(_consts[416])))
	aI = rn
	goto w
fv:
	hP = 126
	goto fw
e4:
	rp = *(*int32)(unsafe.Add(a, uint32(hS<<2)+uint32(_consts[417])))
	hT = rp
	goto e5
e7:
	ab = cN
	goto e8
e9:
	if base.I32_wrap_i64(int64(uint64(mm)>>32)) == base.I32_wrap_i64(mm)+5 {
		cW = 19
		goto K
	}
	goto fa
fb:
	hW = 18
	goto fc
eT:
	rt = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ru = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if bw&-268435456 == 268435456 {
		goto fy
	}
	cP = bw & -268238848
	if cP != 537001984 {
		goto fz
	}
	aJ = 2
x:
	if aJ != ru-rt {
		goto fA
	}
	h1 = bv
fB:
	h2 = hX << 5
	rz = *(*int32)(unsafe.Add(a, uint32(g1+h2)))
	h6 = h1
	h7 = h2
	cQ = rz
	goto eW
fy:
	cO = bw & 268435455
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+276))
	if uint32(h0) <= uint32(cO) {
		goto eQ
	}
	rv = *(*int32)(unsafe.Add(a, uint32(hZ)+272))
	rw = *(*int32)(unsafe.Add(a, uint32(rv+cO<<2)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+4))
	aJ = rx
	goto x
fC:
	aJ = 3
	goto x
fz:
	if cP == 536936448 {
		aJ = 1
		goto x
	}
	if cP != 536870912 {
		goto fC
	}
	ry = *(*int32)(unsafe.Add(a, uint32(bw&65535*12)+uint32(_consts[416])))
	aJ = ry
	goto x
fA:
	h1 = 126
	goto fB
eU:
	rA = *(*int32)(unsafe.Add(a, uint32(h4<<2)+uint32(_consts[417])))
	h5 = rA
	goto eV
eX:
	ac = cQ
	goto eY
eZ:
	if base.I32_wrap_i64(int64(uint64(mn)>>32)) == base.I32_wrap_i64(mn)+5 {
		bB = 19
		goto L
	}
	goto e0
e1:
	h8 = 18
	goto e2
cR:
	by = cR
	goto F
cS:
	m.StepsLeft = b - 1
	rI = Fn1158(m, h+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if rI != 0 {
		goto cT
	}
	aq = aK
	goto r
cU:
	m.StepsLeft = b - 1
	rO = Fn3173(m, ic, id, bx+ie, ib)
	a = m.M
	b = m.StepsLeft
	ig = rO
	goto cV
aH:
	m.StepsLeft = b - 1
	Fn1062(m, ij)
	a = m.M
	b = m.StepsLeft
	goto G
cX:
	ii = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ii == cS {
		goto G
	}
	ij = ii
	goto aH
cW:
	ih = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ih != cS {
		ij = ih
		goto aH
	}
	goto G
eG:
	ir = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iq - ir
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	is = (sc + ir) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = is
	iv = L + is<<5
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, 0, 1)
	a = m.M
	b = m.StepsLeft
	ar = 0
	goto j
eJ:
	ix = 8432773
	goto eK
eL:
	cU = 8482065
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cU
	sj = 0
	sk = m.G0
	N = sk - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aH
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(sj)
	m.StepsLeft = b - 1
	sl = Fn2739(m, l0, N+4, 171, N+12)
	a = m.M
	b = m.StepsLeft
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if 3 <= uint32(sm) {
		goto fD
	}
	m.G0 = N + 16
	if sl == 0 {
		goto c
	}
	goto eO
fD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(iB)+33)))
	if sD&64 == 0 {
		l = k
		n = j
		goto d
	}
	goto eD
az:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = iC
	goto cZ
eE:
	iC = 173
	goto az
c0:
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iD - iE
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iF = (sE + iE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iF
	iH = L + iF<<5
	goto c1
c7:
	m.StepsLeft = b - 1
	Fn10874(m, aM, iS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sP = 1
	*(*uint8)(unsafe.Add(a, uint32(sO)+73)) = uint8(sP)
	goto ag
c8:
	iU = 1073741823
	iV = cY + 1
	if uint32(iU) <= uint32(iV) {
		goto fE
	}
	iW = iV
fF:
	bE = iW
	goto af
fE:
	iW = iU
	goto fF
c9:
	i0 = iY
	goto da
db:
	m.StepsLeft = b - 1
	Fn2729(m, l0, u, 195)
	a = m.M
	b = m.StepsLeft
	goto ag
dc:
	bF = cZ
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	if bG != 0 {
		goto fH
	}
fI:
	i5 = bF + 4
	if uint32(i5) < uint32(cZ+i4<<2) {
		bF = i5
		goto fG
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(u)))
	c0 = s0
	goto dd
fH:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+28)))
	if sY&1 != 0 {
		goto fJ
	}
fK:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto fI
fJ:
	sZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	Fn1062(m, sZ)
	a = m.M
	b = m.StepsLeft
	goto fK
de:
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
	goto df
cA:
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(s2+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(i6)
	i9 = i6
	goto cB
cC:
	ja = 1
	jb = 16
	s7 = m.G0
	c1 = s7 - jb
	m.G0 = c1
	D = aN - 936
	jc = *(*int32)(unsafe.Add(a, uint32(D)+756))
	if jc != 0 {
		goto fL
	}
	jf = c1 + 15
	m.StepsLeft = b - 1
	s9 = Fn3359(m, aN, jf, ja)
	a = m.M
	b = m.StepsLeft
	if s9 == 0 {
		goto aI
	}
	jg = jf
fM:
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	if ta == jb {
		goto aI
	}
	tb = *(*int32)(unsafe.Add(a, uint32(D)+756))
	jh = 1
	*(*int32)(unsafe.Add(a, uint32(D)+756)) = tb + jh
	tc = *(*int32)(unsafe.Add(a, uint32(D)+752))
	*(*int32)(unsafe.Add(a, uint32(D)+752)) = (tc - jh) & 3
aI:
	m.G0 = c1 + 16
	ji = c + 288
	ae = aN - 936
	td = *(*int32)(unsafe.Add(a, uint32(ae)+756))
	if td != 0 {
		goto fN
	}
	m.StepsLeft = b - 1
	tg = Fn3359(m, aN, ji, 0)
	a = m.M
	b = m.StepsLeft
	if tg != 0 {
		goto fO
	}
	jk = 0
fP:
	jl = jk
fQ:
	if jl == 0 {
		goto fR
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if tj == 109 {
		e = ja
		goto a
	}
	tk = *(*int32)(unsafe.Add(a, _consts[418]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = tk
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+96, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
fL:
	jd = 1
	*(*int32)(unsafe.Add(a, uint32(D)+756)) = jc - jd
	s8 = *(*int32)(unsafe.Add(a, uint32(D)+752))
	je = (s8 + jd) & 3
	*(*int32)(unsafe.Add(a, uint32(D)+752)) = je
	jg = D + je<<5 + 624
	goto fM
fN:
	te = *(*int32)(unsafe.Add(a, uint32(ae)+752))
	jj = 1
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(ae+(te+jj)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(tf)
	jl = jj
	goto fQ
fO:
	th = *(*int32)(unsafe.Add(a, uint32(ae)+756))
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+756)) = th + c2
	ti = *(*int32)(unsafe.Add(a, uint32(ae)+752))
	*(*int32)(unsafe.Add(a, uint32(ae)+752)) = (ti - c2) & 3
	jk = c2
	goto fP
fR:
	e = 0
	goto a
cD:
	jo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jn - jo
	tm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jp = (tm + jo) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = jp
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+jp<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aP)+15)) = uint8(jq)
	jr = jq
	goto cF
cE:
	c4 = 0
	goto ad
cG:
	c4 = 1
	goto ad
ae:
	bH = jt
	goto E
cJ:
	jt = 1
	goto ae
cH:
	bH = 15
	goto E
cI:
	bH = 29
	goto E
cv:
	e = 0
	goto a
cx:
	jw = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+756)) = jv - jw
	tr = *(*int32)(unsafe.Add(a, uint32(bI)+752))
	jx = (tr + jw) & 3
	*(*int32)(unsafe.Add(a, uint32(bI)+752)) = jx
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(as-312+jx<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(jy)
	jz = jy
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 288, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = O
	goto a
p:
	ks = l0 + 624
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ku = kt << 5
	bW = ks + ku
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if uint32((bX-17)&255) <= 1 {
		goto fS
	}
	m.StepsLeft = b - 1
	us = Fn3364(m, bX&255)
	a = m.M
	b = m.StepsLeft
	kz = bX
	kA = ku
	do = us
fT:
	ut = *(*int32)(unsafe.Add(a, uint32(l0+kA+628)))
	m.StepsLeft = b - 1
	uu = Fn2679(m, l0, do, ut, l1, kz&255)
	a = m.M
	b = m.StepsLeft
	if uu != 0 {
		goto fU
	}
	aj = 0
fV:
	if aj == 0 {
		goto fW
	}
	uv = m.G0
	F = uv - 32
	m.G0 = F
	if aj == 536870925 {
		goto fX
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mo = *(*int64)(unsafe.Add(a, uint32(l0+ux<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = aj
	if aj == 536870934 {
		goto fY
	}
fZ:
	if aj == 536871040 {
		goto f0
	}
	kC = 15
f1:
	dp = kC
aJ:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	uy = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(uy)+4)))
	if uz&7 != 0 {
		goto aK
	}
	uA = *(*int32)(unsafe.Add(a, uint32(bZ)+96))
	if kD != uA {
		goto aK
	}
	uB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+460))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+32))
	if uD == 0 {
		goto f2
	}
aK:
	uE = *(*int32)(unsafe.Add(a, uint32(kD)+24))
	uF = *(*int32)(unsafe.Add(a, uint32(bZ)+160))
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	uI = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = uI
	xj = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = xj
	kE = 0
	m.StepsLeft = b - 1
	uJ = Fn3150(m, uH, uG, aj, kE, uF, uE, F)
	a = m.M
	b = m.StepsLeft
	if uJ == kE {
		kF = 0
		goto f3
	}
f2:
	kF = dp
f3:
	m.G0 = F + 32
	e = kF
	goto a
b9:
	if uint32((B-73)&255) < 6 {
		goto p
	}
	if uint32(B) <= 125 {
		goto f4
	}
	jC = 8573029
f5:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = jC
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+80, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
f4:
	tA = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[415])))
	jC = tA
	goto f5
W:
	jN = 0
	jO = c + 288
	aR = aQ - 936
	jP = *(*int32)(unsafe.Add(a, uint32(aR)+756))
	if jP != 0 {
		goto f6
	}
	m.StepsLeft = b - 1
	tN = Fn3359(m, aQ, jO, jN)
	a = m.M
	b = m.StepsLeft
	jR = tN
f7:
	if jR == 0 {
		e = jN
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	jS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = tO + jS
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jT - jS) & 3
	v = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(jD)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(v)+532))
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ag) < uint32(x) {
		goto f8
	}
	m.StepsLeft = b - 1
	Fn10874(m, ag, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	m.StepsLeft = b - 1
	Fn10874(m, bJ, c7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	if uint32(c7) <= uint32(bJ) {
		goto f9
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(jI+bJ<<2)))
	if uint32(tF) <= uint32(jF) {
		goto ga
	}
	jJ = 0
gb:
	jK = jJ
	jL = 1
	goto cb
ga:
	tG = *(*int32)(unsafe.Add(a, uint32(jI+jH<<2)))
	jJ = base.B2i32(uint32(jF) < uint32(tG))
	goto gb
cc:
	jM = 0
	m.StepsLeft = b - 1
	Fn11114(m, aQ, 134, jM, 1)
	a = m.M
	b = m.StepsLeft
	e = jM
	goto a
f6:
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(aR)+756)) = jP - c8
	tL = *(*int32)(unsafe.Add(a, uint32(aR)+752))
	jQ = (tL + c8) & 3
	*(*int32)(unsafe.Add(a, uint32(aR)+752)) = jQ
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(aR+jQ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(tM)
	jR = c8
	goto f7
aL:
	jY = c5 + jT<<5
	ah = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+532))
	y = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ai) < uint32(y) {
		goto gc
	}
	m.StepsLeft = b - 1
	Fn10874(m, ai, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	m.StepsLeft = b - 1
	Fn10874(m, bN, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	m.StepsLeft = b - 1
	Fn10874(m, bK, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	m.StepsLeft = b - 1
	Fn10874(m, aU, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	m.StepsLeft = b - 1
	Fn10874(m, aT, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(aS+ag<<2)))
	if uint32(tP) <= uint32(af) {
		goto gh
	}
	bL = 0
gi:
	jU = x - 2
	if uint32(jU) <= uint32(bL) {
		goto gj
	}
	bM = bL
	c9 = jU
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = 1
	jW = int32(uint32(c9-bM)>>(uint(jV)%32)) + bM
	bN = jW + jV
	if uint32(x) <= uint32(bN) {
		goto gd
	}
	da = *(*int32)(unsafe.Add(a, uint32(aS+bN<<2)))
	tT = base.B2i32(uint32(af) < uint32(da))
	if uint32(af) < uint32(da) {
		goto gl
	}
	db = c9
gm:
	if uint32(af) < uint32(da) {
		goto gn
	}
	bO = bN
gp:
	if uint32(bO) < uint32(db) {
		bM = bO
		c9 = db
		goto gk
	}
	dc = bO
gq:
	*(*int32)(unsafe.Add(a, uint32(v)+532)) = dc
	dd = dc
aM:
	jX = dd
	goto aL
gh:
	aT = ag + 1
	if uint32(x) <= uint32(aT) {
		goto gg
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(aS+aT<<2)))
	if uint32(af) < uint32(tQ) {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(v)+532)) = aT
	aU = ag + 2
	if uint32(x) <= uint32(aU) {
		goto gf
	}
	tR = *(*int32)(unsafe.Add(a, uint32(aS+aU<<2)))
	if uint32(af) < uint32(tR) {
		dd = aT
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(v)+532)) = aU
	bK = ag + 3
	if uint32(x) <= uint32(bK) {
		goto ge
	}
	tS = *(*int32)(unsafe.Add(a, uint32(aS+bK<<2)))
	if uint32(af) < uint32(tS) {
		dd = aU
		goto aM
	}
	bL = bK
	goto gi
gr:
	jX = ag
	goto aL
gj:
	dc = bL
	goto gq
gl:
	db = jW
	goto gm
gn:
	bO = bM
	goto gp
aN:
	if jX != j2 {
		goto p
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	j3 = tZ
	goto cd
gs:
	m.StepsLeft = b - 1
	Fn10874(m, bS, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	m.StepsLeft = b - 1
	Fn10874(m, bP, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	m.StepsLeft = b - 1
	Fn10874(m, aX, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	m.StepsLeft = b - 1
	Fn10874(m, aW, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(aV+ai<<2)))
	if uint32(tU) <= uint32(ah) {
		goto gw
	}
	bQ = 0
gx:
	jZ = y - 2
	if uint32(jZ) <= uint32(bQ) {
		goto gy
	}
	bR = bQ
	de = jZ
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = 1
	j1 = int32(uint32(de-bR)>>(uint(j0)%32)) + bR
	bS = j1 + j0
	if uint32(y) <= uint32(bS) {
		goto gs
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV+bS<<2)))
	tY = base.B2i32(uint32(ah) < uint32(df))
	if uint32(ah) < uint32(df) {
		goto gA
	}
	dg = de
gB:
	if uint32(ah) < uint32(df) {
		goto gC
	}
	bT = bS
gD:
	if uint32(bT) < uint32(dg) {
		bR = bT
		de = dg
		goto gz
	}
	dh = bT
gE:
	*(*int32)(unsafe.Add(a, uint32(v)+532)) = dh
	di = dh
aO:
	j2 = di
	goto aN
gw:
	aW = ai + 1
	if uint32(y) <= uint32(aW) {
		goto gv
	}
	tV = *(*int32)(unsafe.Add(a, uint32(aV+aW<<2)))
	if uint32(ah) < uint32(tV) {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(v)+532)) = aW
	aX = ai + 2
	if uint32(y) <= uint32(aX) {
		goto gu
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aV+aX<<2)))
	if uint32(ah) < uint32(tW) {
		di = aW
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v)+532)) = aX
	bP = ai + 3
	if uint32(y) <= uint32(bP) {
		goto gt
	}
	tX = *(*int32)(unsafe.Add(a, uint32(aV+bP<<2)))
	if uint32(ah) < uint32(tX) {
		di = aX
		goto aO
	}
	bQ = bP
	goto gx
gF:
	j2 = ai
	goto aN
gy:
	dh = bQ
	goto gE
gA:
	dg = j1
	goto gB
gC:
	bT = bR
	goto gD
ce:
	j5 = 1
	*(*int32)(unsafe.Add(a, uint32(E)+756)) = j4 - j5
	t3 = *(*int32)(unsafe.Add(a, uint32(E)+752))
	j6 = (t3 + j5) & 3
	*(*int32)(unsafe.Add(a, uint32(E)+752)) = j6
	j8 = E + j6<<5 + 624
	goto cf
cg:
	t9 = kb&249 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(t9)
	goto ch
ci:
	kf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ke - kf
	ua = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kg = (ua + kf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kg
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kg<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(P)+15)) = uint8(kh)
	aY = kh
	goto cj
ck:
	kk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kj - kk
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kl = (ud + kk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kl
	km = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kl<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(P)+15)) = uint8(km)
	bU = km
	goto Y
aa:
	dl = 0
	m.StepsLeft = b - 1
	ui = Fn2931(m, l0, 10, t1, dl, kn, kr, dl, base.B2i32(aY == 101), ka, dl)
	a = m.M
	b = m.StepsLeft
	bV = ui
	goto D
cl:
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ug + kq
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (uh - kq) & 3
	kr = 0
	goto aa
gG:
	m.StepsLeft = b - 1
	Fn10874(m, dm, kw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	ul = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	um = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if bY&-268435456 == 268435456 {
		goto gH
	}
	dn = bY & -268238848
	if dn != 537001984 {
		goto gI
	}
	aZ = 2
y:
	if aZ != um-ul {
		goto gJ
	}
	kx = bX
gK:
	ky = kt << 5
	ur = *(*int32)(unsafe.Add(a, uint32(ks+ky)+16))
	kz = kx
	kA = ky
	do = ur
	goto fT
gH:
	dm = bY & 268435455
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+276))
	if uint32(kw) <= uint32(dm) {
		goto gG
	}
	un = *(*int32)(unsafe.Add(a, uint32(kv)+272))
	uo = *(*int32)(unsafe.Add(a, uint32(un+dm<<2)))
	up = *(*int32)(unsafe.Add(a, uint32(uo)+4))
	aZ = up
	goto y
gL:
	aZ = 3
	goto y
gI:
	if dn == 536936448 {
		aZ = 1
		goto y
	}
	if dn != 536870912 {
		goto gL
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bY&65535*12)+uint32(_consts[416])))
	aZ = uq
	goto y
gJ:
	kx = 126
	goto gK
fU:
	aj = do
	goto fV
fW:
	e = 0
	goto a
fX:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uw = *(*int32)(unsafe.Add(a, uint32(kB)+168))
	*(*int32)(unsafe.Add(a, uint32(kB)+168)) = uw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	dp = 16
	goto aJ
fY:
	if base.I32_wrap_i64(int64(uint64(mo)>>32)) == base.I32_wrap_i64(mo)+5 {
		dp = 19
		goto aJ
	}
	goto fZ
f0:
	kC = 18
	goto f1
aP:
	b5 = kI - 940
	uR = *(*int32)(unsafe.Add(a, uint32(b5)+616))
	*(*int32)(unsafe.Add(a, uint32(c+284))) = au + uR
	kM = *(*int32)(unsafe.Add(a, uint32(b5)+96))
	if uint32(au) < uint32(kM) {
		goto gM
	}
	uW = m.G0
	b6 = uW - 16
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = kM
	*(*int32)(unsafe.Add(a, uint32(b6))) = au
	m.StepsLeft = b - 1
	uX = Fn10873(m, 8584077, b6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = uX
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	m.StepsLeft = b - 1
	Fn10874(m, b3, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	m.StepsLeft = b - 1
	Fn10874(m, b0, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	m.StepsLeft = b - 1
	Fn10874(m, a2, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	m.StepsLeft = b - 1
	Fn10874(m, a1, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	uM = *(*int32)(unsafe.Add(a, uint32(a0+ak<<2)))
	if uint32(uM) <= uint32(Q) {
		goto gR
	}
	b1 = 0
gS:
	kJ = z - 2
	if uint32(kJ) <= uint32(b1) {
		goto gT
	}
	b2 = b1
	dq = kJ
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = 1
	kL = int32(uint32(dq-b2)>>(uint(kK)%32)) + b2
	b3 = kL + kK
	if uint32(z) <= uint32(b3) {
		goto gN
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a0+b3<<2)))
	uQ = base.B2i32(uint32(Q) < uint32(dr))
	if uint32(Q) < uint32(dr) {
		goto gV
	}
	ds = dq
gW:
	if uint32(Q) < uint32(dr) {
		goto gX
	}
	b4 = b3
gY:
	if uint32(b4) < uint32(ds) {
		b2 = b4
		dq = ds
		goto gU
	}
	dt = b4
gZ:
	*(*int32)(unsafe.Add(a, uint32(at)+532)) = dt
	du = dt
aQ:
	au = du
	goto aP
gR:
	a1 = ak + 1
	if uint32(z) <= uint32(a1) {
		goto gQ
	}
	uN = *(*int32)(unsafe.Add(a, uint32(a0+a1<<2)))
	if uint32(Q) < uint32(uN) {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(at)+532)) = a1
	a2 = ak + 2
	if uint32(z) <= uint32(a2) {
		goto gP
	}
	uO = *(*int32)(unsafe.Add(a, uint32(a0+a2<<2)))
	if uint32(Q) < uint32(uO) {
		du = a1
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(at)+532)) = a2
	b0 = ak + 3
	if uint32(z) <= uint32(b0) {
		goto gO
	}
	uP = *(*int32)(unsafe.Add(a, uint32(a0+b0<<2)))
	if uint32(Q) < uint32(uP) {
		du = a2
		goto aQ
	}
	b1 = b0
	goto gS
g0:
	au = ak
	goto aP
gT:
	dt = b1
	goto gZ
gV:
	ds = kL
	goto gW
gX:
	b4 = b2
	goto gY
aR:
	b7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+277)) = uint16(b7)
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+276)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(c)+279)) = uint8(b7)
	uY = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = uY
	*(*uint16)(unsafe.Add(a, uint32(c)+269)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(c)+268)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(b7)
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = uZ
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = kU
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = kU + u0<<(uint(dw)%32)
	u1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+92))
	xk = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = xl
	m.StepsLeft = b - 1
	u4 = Fn3873(m, u1, u3, l0+24, c+288, uL, c+120, c+112)
	a = m.M
	b = m.StepsLeft
	e = u4
	goto a
gM:
	uS = *(*int32)(unsafe.Add(a, uint32(b5)+92))
	uT = *(*int32)(unsafe.Add(a, uint32(uS+au<<2)))
	dv = Q - uT
	if au != 0 {
		goto g1
	}
	if 3221225472 <= uint32(dv-1073741823) {
		goto g2
	}
	kT = 1073741823
g3:
	*(*int32)(unsafe.Add(a, uint32(kH))) = kT
	goto aR
g1:
	kN = 1073741823
	kO = dv + 1
	if uint32(kN) <= uint32(kO) {
		goto g4
	}
	kP = kO
g5:
	*(*int32)(unsafe.Add(a, uint32(kH))) = kP
	goto aR
g4:
	kP = kN
	goto g5
g2:
	kQ = 1073741823
	uU = *(*int32)(unsafe.Add(a, uint32(b5)+28))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+52))
	kR = uV + dv
	if uint32(kQ) <= uint32(kR) {
		goto g6
	}
	kS = kR
g7:
	kT = kS
	goto g3
g6:
	kS = kQ
	goto g7
cm:
	vl = *(*int32)(unsafe.Add(a, _consts[419]))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = vl
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+176, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
cn:
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(a3)+756)) = k1 - dx
	vm = *(*int32)(unsafe.Add(a, uint32(a3)+752))
	k2 = (vm + dx) & 3
	*(*int32)(unsafe.Add(a, uint32(a3)+752)) = k2
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(a3+k2<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(vn)
	k3 = dx
	goto co
ab:
	k7 = c + 288
	a4 = S - 936
	k8 = *(*int32)(unsafe.Add(a, uint32(a4)+756))
	if k8 != 0 {
		goto g8
	}
	m.StepsLeft = b - 1
	vu = Fn3359(m, S, k7, 0)
	a = m.M
	b = m.StepsLeft
	la = vu
g9:
	if la == 0 {
		e = R
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if dz != 16 {
		goto ha
	}
	lc = c + 288
	am = S - 936
	vw = *(*int32)(unsafe.Add(a, uint32(am)+756))
	if vw != 0 {
		goto hb
	}
	m.StepsLeft = b - 1
	vz = Fn3359(m, S, lc, 0)
	a = m.M
	b = m.StepsLeft
	if vz != 0 {
		goto hc
	}
	le = 0
hd:
	lf = le
he:
	if lf == 0 {
		e = R
		goto a
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if lg != 109 {
		goto hf
	}
	dC = 1
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = vJ + dC
	vK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (vK - dC) & 3
	e = dC
	goto a
cp:
	k5 = 2
	if al == 11 {
		goto hg
	}
	m.StepsLeft = b - 1
	vr = Fn2939(m, l0, k5, l1)
	a = m.M
	b = m.StepsLeft
	k6 = vr
hh:
	if k6 == 0 {
		e = R
		goto a
	}
	goto ab
cq:
	vp = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[415])))
	k4 = vp
	goto cr
hg:
	m.StepsLeft = b - 1
	vq = Fn2938(m, l0, k5, l1)
	a = m.M
	b = m.StepsLeft
	k6 = vq
	goto hh
g8:
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(a4)+756)) = k8 - dy
	vs = *(*int32)(unsafe.Add(a, uint32(a4)+752))
	k9 = (vs + dy) & 3
	*(*int32)(unsafe.Add(a, uint32(a4)+752)) = k9
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(a4+k9<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(k7))) = uint8(vt)
	la = dy
	goto g9
ha:
	if uint32(dz) <= 125 {
		goto hi
	}
	lb = 8573029
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = lb
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8442937
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+144, 1)
	a = m.M
	b = m.StepsLeft
	e = R
	goto a
hi:
	vv = *(*int32)(unsafe.Add(a, uint32(dz<<2)+uint32(_consts[415])))
	lb = vv
	goto hj
hb:
	vx = *(*int32)(unsafe.Add(a, uint32(am)+752))
	ld = 1
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(am+(vx+ld)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(lc))) = uint8(vy)
	lf = ld
	goto he
hc:
	vA = *(*int32)(unsafe.Add(a, uint32(am)+756))
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(am)+756)) = vA + dA
	vB = *(*int32)(unsafe.Add(a, uint32(am)+752))
	*(*int32)(unsafe.Add(a, uint32(am)+752)) = (vB - dA) & 3
	le = dA
	goto hd
hf:
	vC = m.G0
	dB = vC - 16
	m.G0 = dB
	H = S - 936
	lh = *(*int32)(unsafe.Add(a, uint32(H)+756))
	if lh != 0 {
		goto hk
	}
	lk = dB + 15
	m.StepsLeft = b - 1
	vE = Fn3359(m, S, lk, 0)
	a = m.M
	b = m.StepsLeft
	if vE == 0 {
		goto aS
	}
	ll = lk
hl:
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	if vF == lg {
		goto aS
	}
	vG = *(*int32)(unsafe.Add(a, uint32(H)+756))
	lm = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = vG + lm
	vH = *(*int32)(unsafe.Add(a, uint32(H)+752))
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = (vH - lm) & 3
aS:
	m.G0 = dB + 16
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if uint32(ln) <= 125 {
		goto hm
	}
	lo = 8573029
hn:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = lo
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8407902
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+128, 1)
	a = m.M
	b = m.StepsLeft
	e = R
	goto a
hk:
	li = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = lh - li
	vD = *(*int32)(unsafe.Add(a, uint32(H)+752))
	lj = (vD + li) & 3
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = lj
	ll = H + lj<<5 + 624
	goto hl
hm:
	vI = *(*int32)(unsafe.Add(a, uint32(ln<<2)+uint32(_consts[415])))
	lo = vI
	goto hn
a7:
	vL = *(*int32)(unsafe.Add(a, uint32(dD)+104))
	*(*int32)(unsafe.Add(a, uint32(dD)+104)) = vL - 1
	goto a8
aT:
	f = 0
	goto b
aU:
	mh = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, mh, 1)
	a = m.M
	b = m.StepsLeft
	f = mh
	goto b
bb:
	w2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = w2 + mg
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (w3 - mg) & 3
	if i != 35 {
		f = i
		goto b
	}
	goto aU
be:
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = w0 + mf
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (w1 - mf) & 3
	if i == 35 {
		goto aU
	}
	f = i
	goto b
a9:
	ls = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lr - ls
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lt = (vM + ls) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lt
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ca+lt<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(lu)
	dF = lu
	goto ba
bd:
	T = 0
	wc = m.G0
	an = wc - 16
	m.G0 = an
	m.StepsLeft = b - 1
	wd = Fn2906(m, l0, T, l1, 1, T)
	a = m.M
	b = m.StepsLeft
	if wd == T {
		aw = T
		goto z
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lU != 0 {
		goto ho
	}
	m.StepsLeft = b - 1
	wf = Fn3359(m, l0+936, an+15, 2)
	a = m.M
	b = m.StepsLeft
	if wf == 0 {
		aw = T
		goto z
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(an)+15)))
	lY = wg
hp:
	if lY&255 != 12 {
		goto hq
	}
	if i == 35 {
		goto hr
	}
hs:
	aw = 23
z:
	m.G0 = an + 16
	if aw != 0 {
		i = aw
		goto g
	}
	f = T
	goto b
bc:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lv != 0 {
		goto ht
	}
	dH = 0
	m.StepsLeft = b - 1
	vQ = Fn3359(m, lp, c+263, dH)
	a = m.M
	b = m.StepsLeft
	if vQ == dH {
		f = dH
		goto b
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+263)))
	av = vR
hu:
	lz = 28
	lA = 255
	if base.B2i32(uint32((av-lz)&lA) < uint32(lz))|base.B2i32(uint32((av-73)&lA) < 6) != 0 {
		goto N
	}
	lB = 255
	dI = av & lB
	if base.B2i32(dI == 17)|base.B2i32(uint32((av-56)&lB) < 16) != 0 {
		goto N
	}
	switch dI - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto N
	default:
	}
	if 2 < uint32((av-25)&255) {
		goto hv
	}
N:
	vS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lC = ca + vS<<5
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	if uint32((lD-17)&255) <= 1 {
		goto hw
	}
	lE = (lD - 25) & 255
	if uint32(lE) <= 81 {
		goto hx
	}
	lF = 0
hy:
	cb = lF
hz:
	if i == 35 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = cb
	if base.B2i32(i != 16)|base.B2i32(cb != 536871163) != 0 {
		i = 21
		goto g
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vY = *(*int32)(unsafe.Add(a, uint32(lH)+168))
	*(*int32)(unsafe.Add(a, uint32(lH)+168)) = vY - 1
	vZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(vZ)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	lI = 32772
	if dK&lI != lI {
		goto hB
	}
hC:
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(dJ)+33)))
	v1 = v0 & 65023
	*(*uint16)(unsafe.Add(a, uint32(dJ)+33)) = uint16(v1)
	i = 27
	goto g
ht:
	lw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lv - lw
	vP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lx = (vP + lw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lx
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(ca+lx<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+263)) = uint8(ly)
	av = ly
	goto hu
hv:
	if dI == 18 {
		goto hD
	}
	lT = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, lT, 1)
	a = m.M
	b = m.StepsLeft
	f = lT
	goto b
hw:
	vT = *(*int32)(unsafe.Add(a, uint32(lC)+16))
	cb = vT
	goto hz
hx:
	vU = *(*int32)(unsafe.Add(a, uint32(lE<<2)+uint32(_consts[417])))
	lF = vU
	goto hy
hE:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8395006
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, c+48, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
hA:
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vV = *(*int32)(unsafe.Add(a, uint32(lG)+8))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(vV)+33)))
	if vW&2 == 0 {
		goto hE
	}
	vX = 1
	*(*uint8)(unsafe.Add(a, uint32(lG)+164)) = uint8(vX)
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = cb
	i = 21
	goto g
hB:
	lJ = 0
	if base.B2i32(dK&6 == lJ)|base.B2i32(dK&16384 == lJ) != 0 {
		i = 27
		goto g
	}
	goto hC
hD:
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lK = v2 << 5
	lL = ca + lK
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL))))
	if uint32((lM-17)&255) <= 1 {
		goto hF
	}
	lN = (lM - 25) & 255
	if uint32(lN) <= 81 {
		goto hG
	}
	lO = 0
hH:
	lP = lO
hI:
	if i == 35 {
		goto hJ
	}
	mp = *(*int64)(unsafe.Add(a, uint32(lK+(l0+628))))
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(lq)+2)) = uint8(dL)
	*(*uint16)(unsafe.Add(a, uint32(lq))) = uint16(dL)
	lR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(lR)
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = mp
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v7 = *(*int32)(unsafe.Add(a, uint32(lS)+160))
	v8 = *(*int32)(unsafe.Add(a, uint32(lS)+20))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+24))
	wa = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = wa
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = mp
	m.StepsLeft = b - 1
	wb = Fn3150(m, v5, v6, lP, lR, v7, v9, c - -64)
	a = m.M
	b = m.StepsLeft
	if wb != 0 {
		i = 25
		goto g
	}
	f = dL
	goto b
hF:
	v3 = *(*int32)(unsafe.Add(a, uint32(lL)+16))
	lP = v3
	goto hI
hG:
	v4 = *(*int32)(unsafe.Add(a, uint32(lN<<2)+uint32(_consts[417])))
	lO = v4
	goto hH
hJ:
	lQ = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 177, lQ, 1)
	a = m.M
	b = m.StepsLeft
	f = lQ
	goto b
ho:
	lV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lU - lV
	we = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lW = (we + lV) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lW
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+lW<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(an)+15)) = uint8(lX)
	lY = lX
	goto hp
hq:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	aw = T
	goto z
hK:
	*(*int32)(unsafe.Add(a, uint32(an))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, an)
	a = m.M
	b = m.StepsLeft
	aw = T
	goto z
hr:
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wh = *(*int32)(unsafe.Add(a, uint32(lZ)+8))
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(wh)+33)))
	if wi&2 == 0 {
		goto hK
	}
	wj = 1
	*(*uint8)(unsafe.Add(a, uint32(lZ)+164)) = uint8(wj)
	goto hs
bf:
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+8))
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(wl)+33)))
	if wm&4 == 0 {
		goto hL
	}
	if l6 == 0 {
		goto hM
	}
	l9 = 0
	m.StepsLeft = b - 1
	wn = Fn2946(m, l0, l1, c+272, l9)
	a = m.M
	b = m.StepsLeft
	if wn == l9 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	wo = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(wo)+4)))
	if wp&7 != 0 {
		goto aV
	}
	wq = *(*int32)(unsafe.Add(a, uint32(a5)+96))
	if ma != wq {
		goto aV
	}
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+460))
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+32))
	if wt == 0 {
		ax = a5
		goto hN
	}
aV:
	wu = *(*int32)(unsafe.Add(a, uint32(ma)+24))
	wv = *(*int32)(unsafe.Add(a, uint32(a5)+160))
	ww = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wy = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = wy
	xn = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = xn
	mb = 0
	m.StepsLeft = b - 1
	wz = Fn3150(m, wx, ww, 536871017, mb, wv, wu, c+32)
	a = m.M
	b = m.StepsLeft
	if wz == mb {
		goto aT
	}
	wA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = wA
hN:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	wB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(wB)+4)))
	if wC&7 != 0 {
		goto aW
	}
	wD = *(*int32)(unsafe.Add(a, uint32(ax)+96))
	if dM != wD {
		goto aW
	}
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+460))
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+32))
	if wG == 0 {
		dO = dM
		cc = ax
		goto hO
	}
aW:
	wH = *(*int32)(unsafe.Add(a, uint32(dM)+24))
	wI = *(*int32)(unsafe.Add(a, uint32(ax)+160))
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wL = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = wL
	xo = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = xo
	dN = 0
	m.StepsLeft = b - 1
	wM = Fn3150(m, wK, wJ, 536871021, dN, wI, wH, c+16)
	a = m.M
	b = m.StepsLeft
	if wM == dN {
		f = dN
		goto b
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wN = *(*int32)(unsafe.Add(a, uint32(mc)+20))
	dO = wN
	cc = mc
hO:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	wO = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(wO)+4)))
	if wP&7 != 0 {
		goto O
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(cc)+96))
	if dO != wQ {
		goto O
	}
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+460))
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+32))
	if wT != 0 {
		goto O
	}
	i = 1
	goto g
hL:
	l7 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 178, l7, 1)
	a = m.M
	b = m.StepsLeft
	f = l7
	goto b
hM:
	l8 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, l8, 1)
	a = m.M
	b = m.StepsLeft
	f = l8
	goto b
O:
	wU = *(*int32)(unsafe.Add(a, uint32(dO)+24))
	wV = *(*int32)(unsafe.Add(a, uint32(cc)+160))
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wY = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wY
	xp = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c))) = xp
	md = 0
	m.StepsLeft = b - 1
	wZ = Fn3150(m, wX, wW, 536871016, md, wV, wU, c)
	a = m.M
	b = m.StepsLeft
	if wZ != 0 {
		i = 1
		goto g
	}
	f = md
	goto b
a0:
	w4 = *(*int32)(unsafe.Add(a, uint32(dP)+104))
	*(*int32)(unsafe.Add(a, uint32(dP)+104)) = w4 - 1
	goto a1
}
func Fn6706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, Hg, c, a5, Hh, a6, Hi, Hj, Hk, ag, rR, rS, fg, rT, hD, hE int32
	var rU, rV, rW, rX, Hl, rY, rZ, r0, r1, hF, hG, hH, r2, Hm, r3, r4 int32
	var r5, r6, hI, hJ, r7, ay, d, Hn, Ho, dw, r8, r9, Hp, hK, hL, Hq int32
	var Hr, Hs, Ht, sa, Hu, Hv, hM, hN, Hw, sb, hO, dx, hP, aw, bL, hQ int32
	var sc, Hx, sd, Hy, hR, a7, W, hS, hT, Hz, se, sf, fh, fi, sg, sh int32
	var si, sj, sk, sl, hU, sm, sn, bM, hV, fj, HA, so, HB, sp, HC, HD int32
	var hW, hX, sq, hY, hZ, sr, HE, ss, st, HF, a8, HG, HH, h0, h1, HI int32
	var h2, h3, HJ, HK, HL, HM, su, HN, HO, h4, h5, HP, sv, h6, HQ, h7 int32
	var h8, h9, ia, sw, ib, sx, ic, fk, id, sy, sz, sA, bN, sB, sC, bO int32
	var HR, HS, HT, sD, ie, ig, ih, sE, sF, sG, ii, sH, ij, ik, bP, HU int32
	var HV, HW, sI, il, im, in, sJ, sK, sL, io, sM, ip, sN, sO, fl, HX int32
	var sP, sQ, sR, sS, sT, iq, ir, g, x, z, is, HY, HZ, H0, H1, sU int32
	var dy, sV, H2, it, H3, sW, sX, sY, sZ, s0, s1, s2, s3, iu, s4, dz int32
	var s5, iv, fm, a9, H4, s6, iw, K, az, s7, s8, s9, bQ, aA, aB, ix int32
	var H5, ta, iy, iz, H6, H7, tb, H8, tc, iA, iB, iC, td, te, tf, iD int32
	var tg, iE, aC, iF, H9, th, iG, iH, iI, ti, tj, tk, iJ, tl, iK, Ia int32
	var tm, iL, iM, Ib, Ic, tn, to, aD, iN, Id, tp, iO, iP, iQ, tq, tr int32
	var ts, iR, tt, iS, Ie, tu, iT, iU, If, Ig, tv, iV, aE, iW, Ih, tw int32
	var iX, iY, iZ, tx, ty, tz, i0, tA, i1, Ii, tB, i2, i3, Ij, Ik, tC int32
	var aF, aG, fn, tD, Il, i4, Im, dA, tE, fo, fp, tF, tG, tH, dB, tI int32
	var tJ, i5, fq, bR, In, i6, Io, tK, i7, i8, tL, Ip, Iq, tM, tN, Ir int32
	var tO, i9, ja, jb, tP, tQ, tR, jc, tS, jd, tT, tU, tV, tW, tX, tY int32
	var je, tZ, t0, jf, dC, bS, Is, jg, It, t1, jh, ji, t2, Iu, Iv, t3 int32
	var t4, Iw, t5, jj, jk, jl, t6, t7, t8, jm, t9, jn, ua, ub, uc, ud int32
	var jo, ue, jp, jq, Ix, dD, bT, ah, fr, Iy, uf, Iz, IA, IB, IC, ID int32
	var ug, IE, uh, ui, uj, IF, IG, uk, IH, ul, um, II, fs, X, un, O int32
	var dE, jr, uo, up, uq, ft, ur, us, js, bU, IJ, jt, IK, ut, ju, jv int32
	var uu, IL, IM, uv, uw, IN, ux, jw, jx, jy, uy, uz, uA, jz, uB, jA int32
	var jB, uC, bV, dF, bW, dG, dH, dI, uD, IO, aH, jC, bX, uE, dJ, dK int32
	var ba, uF, uG, bY, bZ, IP, jD, uH, IQ, uI, jE, jF, uJ, IR, IS, uK int32
	var uL, IT, uM, jG, jH, jI, uN, uO, uP, jJ, uQ, jK, fu, uR, jL, jM int32
	var uS, uT, uU, fv, uV, uW, jN, b0, IU, jO, IV, uX, jP, jQ, uY, IW int32
	var IX, uZ, u0, IY, u1, jR, jS, jT, u2, u3, u4, jU, u5, jV, jW, u6 int32
	var b1, dL, b2, dM, dN, dO, u7, IZ, jX, aI, b3, u8, dP, dQ, bb, u9 int32
	var va, b4, b5, I0, jY, vb, I1, vc, jZ, j0, vd, I2, I3, ve, vf, I4 int32
	var vg, j1, j2, j3, vh, vi, vj, j4, vk, j5, fw, vl, vm, I5, j6, vn int32
	var vo, vp, fx, vq, vr, j7, b6, I6, j8, I7, vs, j9, ka, vt, I8, I9 int32
	var vu, vv, Ja, vw, kb, kc, kd, vx, vy, vz, ke, vA, kf, kg, vB, b7 int32
	var dR, b8, dS, dT, dU, vC, Jb, aJ, kh, b9, vD, dV, dW, bc, vE, vF int32
	var ca, cb, Jc, ki, vG, Jd, vH, kj, kk, vI, Je, Jf, vJ, vK, Jg, vL int32
	var kl, km, kn, vM, vN, vO, ko, vP, kp, fy, fz, kq, Jh, fA, vQ, kr int32
	var Ji, Jj, Jk, Jl, Jm, ks, Jn, kt, Jo, vR, ku, Jp, ai, fB, Jq, vS int32
	var Jr, Js, Jt, Ju, Jv, vT, Jw, vU, vV, vW, Jx, Jy, vX, Jz, vY, vZ int32
	var JA, fC, v0, JB, v1, JC, v2, JD, JE, P, v3, v4, JF, Y, bd, JG int32
	var v5, Z, JH, v6, v7, kv, v8, JI, v9, fD, cc, wa, kw, kx, JJ, wb int32
	var ky, kz, fE, kA, wc, JK, wd, fF, we, wf, fG, cd, wg, kB, kC, wh int32
	var fH, kD, fI, kE, be, aj, wi, wj, wk, JL, wl, kF, JM, wm, wn, wo int32
	var JN, bf, dX, h, ax, dY, dZ, d0, d1, d2, d3, JO, wp, wq, JP, kG int32
	var wr, fJ, ws, ce, bg, fK, fL, wt, wu, kH, wv, kI, ww, wx, kJ, JQ int32
	var wy, wz, kK, kL, wA, kM, wB, wC, wD, JR, cf, kN, kO, kP, kQ, wE int32
	var wF, kR, JS, wG, kS, kT, JT, JU, kU, kV, JV, cg, d4, JW, wH, wI int32
	var wJ, fM, wK, ch, fN, wL, wM, kW, wN, kX, wO, wP, kY, JX, wQ, wR int32
	var kZ, k0, wS, k1, wT, wU, wV, JY, ci, k2, k3, k4, k5, wW, wX, k6 int32
	var JZ, wY, k7, k8, J0, J1, k9, la, J2, cj, d5, J3, wZ, lb, w0, J4 int32
	var d6, d7, d8, d9, ea, fO, fP, eb, ck, ec, lc, l, ld, n, le, o int32
	var lf, J5, fQ, lg, J6, f, e, J7, cl, J8, w1, w2, w3, w4, w5, w6 int32
	var w7, w8, lh, w9, xa, xb, xc, xd, xe, J9, Ka, li, Kb, xf, xg, Kc int32
	var xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, lj, xr, Kd, xs, xt, Ke int32
	var lk, xu, xv, xw, ll, xx, lm, xy, Kf, xz, xA, fR, ln, lo, ed, cm int32
	var lp, xB, xC, Kg, xD, lq, lr, xE, xF, Kh, xG, xH, Ki, xI, xJ, w int32
	var ak, ls, xK, xL, fS, bh, Kj, xM, lt, L, aK, xN, ee, aL, cn, Kk int32
	var xO, lu, lv, lw, xP, Kl, Km, xQ, xR, lx, ly, lz, xS, xT, xU, lA int32
	var xV, lB, co, Kn, xW, lC, lD, lE, xX, Ko, Kp, xY, xZ, lF, lG, lH int32
	var x0, x1, x2, lI, x3, lJ, cp, Kq, x4, lK, lL, lM, x5, Kr, Ks, x6 int32
	var x7, lN, lO, lP, x8, x9, ya, lQ, yb, lR, lS, cq, Kt, yc, lT, lU int32
	var lV, yd, Ku, Kv, ye, yf, lW, lX, lY, yg, yh, yi, lZ, yj, l2, yk int32
	var bi, ef, fT, yl, Kw, l3, Kx, eg, ym, fU, fV, yn, yo, yp, eh, yq int32
	var yr, l4, fW, fX, Ky, Kz, ys, l5, l6, l7, yt, KA, KB, yu, yv, l8 int32
	var l9, ma, yw, yx, yy, mb, yz, mc, yA, yB, yC, yD, yE, yF, md, me int32
	var yG, yH, ei, fY, KC, KD, yI, mf, mg, mh, yJ, KE, KF, yK, yL, mi int32
	var mj, mk, yM, yN, yO, ml, yP, mm, yQ, yR, yS, yT, mn, yU, mo, mp int32
	var KG, ej, cr, al, fZ, KH, yV, KI, KJ, KK, KL, KM, yW, KN, yX, yY int32
	var yZ, KO, KP, y0, KQ, y1, y2, y3, f0, aa, y4, Q, ek, mq, y5, y6 int32
	var y7, f1, y8, y9, mr, f2, KR, KS, za, ms, mt, mu, zb, KT, KU, zc int32
	var zd, mv, mw, mx, ze, zf, zg, my, zh, mz, mA, zi, el, em, cs, ct int32
	var en, eo, zj, KV, mB, aM, cu, zk, ep, eq, bj, zl, zm, cv, f3, KW int32
	var KX, zn, mC, zo, mD, mE, zp, KY, KZ, zq, zr, mF, mG, mH, zs, zt int32
	var zu, mI, zv, mJ, f4, zw, mK, mL, zx, zy, zz, f5, zA, zB, mM, f6 int32
	var K0, K1, zC, mN, mO, mP, zD, K2, K3, zE, zF, mQ, mR, mS, zG, zH int32
	var zI, mT, zJ, mU, mV, zK, er, es, cw, cx, et, eu, zL, K4, mW, aN int32
	var cy, zM, ev, ew, bk, zN, zO, cz, f7, K5, K6, zP, mX, zQ, mY, mZ int32
	var zR, K7, K8, zS, zT, m0, m1, m2, zU, zV, zW, m3, zX, m4, f8, zY int32
	var zZ, K9, m5, z0, z1, z2, f9, z3, z4, m6, ga, La, Lb, z5, m7, m8 int32
	var m9, z6, Lc, Ld, z7, z8, na, nb, nc, z9, Aa, Ab, nd, Ac, ne, nf int32
	var Ad, ex, ey, cA, cB, ez, eA, Ae, Le, ng, aO, cC, Af, eB, eC, bl int32
	var Ag, Ah, cD, gb, Lf, Lg, Ai, nh, Aj, ni, nj, Ak, Lh, Li, Al, Am int32
	var nk, nl, nm, An, Ao, Ap, nn, Aq, no, gc, gd, np, Lj, ge, Ar, nq int32
	var Lk, Ll, Lm, Ln, Lo, nr, Lp, ns, Lq, As, nt, Lr, am, gf, Ls, At int32
	var Lt, Lu, Lv, Lw, Lx, Au, Ly, Av, Aw, Ax, Lz, LA, Ay, LB, Az, AA int32
	var LC, gg, AB, LD, AC, LE, AD, LF, LG, R, AE, AF, LH, ab, bm, LI int32
	var AG, ac, LJ, AH, AI, nu, AJ, LK, AK, gh, cE, AL, nv, nw, LL, AM int32
	var nx, ny, gi, nz, AN, LM, AO, gj, AP, AQ, gk, cF, AR, nA, nB, AS int32
	var gl, nC, gm, nD, bn, an, AT, AU, AV, LN, AW, nE, LO, AX, AY, AZ int32
	var LP, cG, gn, i, aP, nF, gp, nG, gq, gr, gs, LQ, A0, A1, LR, nH int32
	var A2, gt, A3, cH, bo, gu, gv, A4, A5, nI, A6, nJ, A7, A8, nK, LS int32
	var A9, Ba, Bb, nL, Bc, nM, Bd, nN, Be, LT, cI, nO, nP, nQ, nR, Bf int32
	var Bg, nS, LU, Bh, nT, nU, LV, LW, nV, nW, LX, cJ, eD, LY, Bi, Bj int32
	var Bk, gw, Bl, cK, gx, Bm, Bn, nX, Bo, nY, Bp, Bq, nZ, LZ, Br, Bs int32
	var Bt, n0, Bu, n1, Bv, n2, Bw, L0, cL, n3, n4, n5, n6, Bx, By, n7 int32
	var L3, Bz, n8, n9, L4, L8, oa, ob, L9, cM, eE, Ma, BA, oc, BB, Mb int32
	var BC, BD, od, oe, of, og, BE, oh, gy, oi, BF, oj, BG, BH, ao, S int32
	var ok, BI, BJ, gz, bp, Mc, BK, ol, N, aQ, BL, eF, aR, aS, om, Md int32
	var BM, on, oo, BN, Me, Mf, BO, BP, Mg, BQ, op, oq, or, BR, BS, BT int32
	var os, BU, ot, aT, ou, Mh, BV, ov, ow, ox, BW, BX, BY, oy, BZ, oz int32
	var Mi, B0, oA, oB, B1, Mj, Mk, B2, B3, B4, aU, oC, Ml, B5, oD, oE int32
	var oF, B6, B7, B8, oG, B9, oH, Mm, Ca, oI, oJ, Cb, Mn, Mo, Cc, Cd int32
	var oK, aV, oL, Mp, Ce, oM, oN, oO, Cf, Cg, Ch, oP, Ci, oQ, Mq, Cj int32
	var oR, oS, Ck, Mr, Ms, Cl, Cm, bq, br, gA, Cn, Mt, oT, Mu, eG, Co int32
	var gB, gC, Cp, Cq, Cr, eH, Cs, Ct, oU, gD, cN, Mv, oV, Mw, Cu, oW int32
	var oX, Cv, Mx, My, Cw, Cx, Mz, Cy, oY, oZ, o0, Cz, CA, CB, o1, CC int32
	var o2, CD, CE, CF, CG, CH, CI, o3, CJ, o4, CK, eI, cO, MA, o5, MB int32
	var CL, o6, o7, CM, MC, MD, CN, CO, ME, CP, o8, o9, pa, CQ, CR, CS int32
	var pb, CT, pc, CU, CV, CW, CX, pd, CY, pe, pf, MF, eJ, cP, ap, gE int32
	var MG, CZ, MH, MI, MJ, MK, ML, C0, MM, C1, C2, C3, MN, MO, C4, MP int32
	var C5, C6, C7, gF, ad, C8, T, eK, pg, C9, Da, Db, gG, Dc, Dd, ph int32
	var cQ, MQ, pi, MR, De, pj, pk, Df, MS, MT, Dg, Dh, MU, Di, pl, pm int32
	var pn, Dj, Dk, Dl, po, Dm, pp, pq, Dn, eL, eM, cR, eN, cS, eO, Do int32
	var MV, pr, aW, cT, Dp, eP, eQ, bs, Dq, Dr, cU, cV, MW, ps, Ds, MX int32
	var Dt, pt, pu, Du, MY, MZ, Dv, Dw, M0, Dx, pv, pw, px, Dy, Dz, DA int32
	var py, DB, pz, gH, DC, pA, pB, DD, DE, DF, gI, DG, DH, pC, cW, M1 int32
	var pD, M2, DI, pE, pF, DJ, M3, M4, DK, DL, M5, DM, pG, pH, pI, DN int32
	var DO, DP, pJ, DQ, pK, pL, DR, eR, eS, cX, eT, cY, eU, DS, M6, pM int32
	var aX, cZ, DT, eV, eW, bt, DU, DV, c0, c1, M7, pN, DW, M8, DX, pO int32
	var pP, DY, M9, Na, DZ, D0, Nb, D1, pQ, pR, pS, D2, D3, D4, pT, D5 int32
	var pU, gJ, D6, D7, Nc, pV, D8, D9, Ea, gK, Eb, Ec, pW, c2, Nd, pX int32
	var Ne, Ed, pY, pZ, Ee, Nf, Ng, Ef, Eg, Nh, Eh, p0, p1, p2, Ei, Ej int32
	var Ek, p3, El, p4, p5, Em, eX, eY, c3, eZ, c4, e0, En, Ni, p6, aY int32
	var c5, Eo, e1, e2, bu, Ep, Eq, c6, c7, Nj, p7, Er, Nk, Es, p8, p9 int32
	var Et, Nl, Nm, Eu, Ev, Nn, Ew, qa, qb, qc, Ex, Ey, Ez, qd, EA, qe int32
	var gL, gM, qf, No, gN, EB, qg, Np, Nq, Nr, Ns, Nt, qh, Nu, qi, Nv int32
	var EC, qj, Nw, aq, gO, Nx, ED, Ny, Nz, NA, NB, NC, EE, ND, EF, EG int32
	var EH, NE, NF, EI, NG, EJ, EK, NH, gP, EL, NI, EM, NJ, EN, NK, NL int32
	var U, EO, EP, NM, ae, bv, NN, EQ, af, NO, ER, ES, qk, ET, NP, EU int32
	var gQ, c8, EV, ql, qm, NQ, EW, qn, qo, gR, qp, EX, NR, EY, gS, EZ int32
	var E0, gT, c9, E1, qq, qr, E2, gU, qs, gV, qt, bw, ar, E3, E4, E5 int32
	var NS, E6, qu, NT, E7, E8, E9, NU, da, gW, j, aZ, qv, gX, qw, gY int32
	var gZ, qx, g0, NV, Fa, Fb, NW, qy, Fc, g1, Fd, db, bx, g2, g3, Fe int32
	var Ff, qz, Fg, qA, Fh, Fi, qB, NX, Fj, Fk, Fl, qC, Fm, qD, Fn, qE int32
	var Fo, NY, dc, qF, qG, qH, qI, Fp, Fq, qJ, NZ, Fr, qK, qL, N0, N1 int32
	var qM, qN, N2, dd, e3, N3, Fs, Ft, Fu, g4, Fv, de, g5, Fw, Fx, qO int32
	var Fy, qP, Fz, FA, qQ, N4, FB, FC, FD, qR, FE, qS, FF, qT, FG, N5 int32
	var df, qU, qV, qW, qX, FH, FI, qY, N6, FJ, qZ, q0, q1, q2, N7, N8 int32
	var q3, q4, N9, dg, e4, Oa, FK, q5, FL, Ob, C, D, A, B, E, F int32
	var G, H, e5, e6, e7, by, dh, e8, e9, fa, fb, fc, V, Oc, Od, Oe int32
	var t, p, q, k, r, s, u, v, Of, y, q6, FM, FN, FO, FP, di int32
	var FQ, Og, Oh, Oi, FR, q7, q8, q9, FS, FT, FU, ra, FV, rb, rc, FW int32
	var fd, Oj, Ok, Ol, FX, rd, re, rf, FY, FZ, F0, rg, F1, rh, F2, F3 int32
	var F4, ri, Om, F5, On, F6, rj, fe, dj, rk, F7, as, ff, F8, F9, Ga int32
	var at, au, a0, rl, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, rm, rn, Gj, Gk int32
	var Gl, g6, Gm, ro, Gn, Go, Gp, rp, Gq, rq, Gr, rr, Gs, Gt, Gu, Gv int32
	var rs, Gw, Gx, rt, Gy, ru, rv, Gz, Oo, GA, GB, GC, GD, GE, Op, GF int32
	var g7, GG, GH, GI, GJ, g8, rw, GK, rx, ry, GL, GM, GN, rz, GO, GP int32
	var rA, GQ, rB, rC, rD, Oq, GR, GS, rE, Or, GT, GU, Os, Ot, Ou, I int32
	var J int32
	var GV, a1, g9, Ov, Ow, Ox, Oy, GW, Oz, OA, OB, dk, dl, OC, OD, bz int64
	var bA, OE, ha, GX, OF, OG, OH, dm, dn, OI, OJ, bB, bC, OK, hb, GY int64
	var OL, OM, ON, do, dp, OO, OP, bD, bE, OQ, hc, GZ, OR, OS, OT, rF int64
	var rG, OU, OV, hd, he, OW, hf, OX, G1, OY, OZ, O0, rH, rI, O1, O2 int64
	var hg, hh, O3, hi, O4, G2, a2, hj, O5, O6, O7, O8, G3, O9, Pa, dq int64
	var Pb, Pc, bF, Pd, hk, G4, Pe, Pf, dr, Pg, Ph, bG, Pi, hl, G5, Pj int64
	var Pk, ds, Pl, Pm, bH, Pn, hm, G6, Po, Pp, Pq, rJ, rK, Pr, Ps, hn int64
	var ho, Pt, hp, Pu, G7, Pv, Pw, Px, rL, rM, Py, Pz, hq, hr, PA, hs int64
	var PB, G8, a3, ht, PC, PD, PE, PF, G9, PG, PH, dt, PI, PJ, bI, PK int64
	var hu, Ha, PL, PM, du, PN, PO, bJ, PP, hv, Hb, PQ, PR, dv, PS, PT int64
	var bK, PU, hw, Hc, PV, PW, PX, rN, rO, PY, PZ, hx, hy, P0, hz, P1 int64
	var Hd, P2, P3, P4, rP, rQ, P5, P6, hA, hB, P7, hC, P8, P9, Qa, Qb int64
	var Qc, Qd, He, Hf, a4, Qe int64
	_ = HX
	av = 0
	Hg = m.G0
	c = Hg - 368
	m.G0 = c
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5&520 == 512 {
		goto c2
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Hi = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[420])))
	if l1 == Hi {
		goto c3
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[421])))
	if l1 == Hj {
		goto c4
	}
	if a5&8192 == 0 {
		ay = av
		goto j
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[422])))
	if Hk == 0 {
		ay = av
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
	rR = -2
	rS = l1 * -480352335
	if uint32(rS) <= 1 {
		goto c5
	}
	fg = rS & rR
c6:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[42]))))
	hD = int32(uint32(fg) >> (uint(rT) % 32))
	hE = *(*int32)(unsafe.Add(a, uint32(ag+hD<<2)))
	if hE == 0 {
		ay = ag
		goto j
	}
	rU = 32 - rT
	if ag != 0 {
		goto c7
	}
	rV = 0
c8:
	rW = ag + rV<<2
	if fg == hE&-2 {
		goto c9
	}
da:
	rY = -1
	rZ = int32(int64(rY<<(uint(rU)%32)) ^ int64(rY))
	r0 = rZ & (hD + 1)
	r1 = *(*int32)(unsafe.Add(a, uint32(ag+r0<<2)))
	if r1 == 0 {
		ay = ag
		goto j
	}
	hF = r1
	hG = 2
	hH = r0
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fg == hF&-2 {
		goto dc
	}
dd:
	r3 = (hG + hH) & rZ
	r4 = *(*int32)(unsafe.Add(a, uint32(ag+r3<<2)))
	if r4 != 0 {
		hF = r4
		hG = hG + 1
		hH = r3
		goto db
	}
	ay = ag
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(a5&1040 == 1024)&base.B2i32(uint32(d) < 39) == 0 {
		goto de
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 108
	Ho = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 288
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 167503724544
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25514664
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0 | 1
	r8 = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = r8
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Hn
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = Ho
	r9 = c + 116
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Hp&16 == dw {
		goto df
	}
	sb = dw
	hO = l1
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = hO
	dx = sb
	hP = dw
	aw = hO
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = c + 304 + hP
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hQ&1024 != 0 {
		goto di
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if hQ&64 != 0 {
		goto dj
	}
	hR = Hy
dk:
	if hR != 0 {
		goto dl
	}
	a7 = 2
dm:
	W = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if uint32(W) <= 15 {
		goto dn
	}
	if uint32(W) <= uint32(W) {
		goto do
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = I + 368
	m.StepsLeft = b
	return J
c2:
	Hh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = c
	J = Hh
	goto b
ab:
	r7 = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	if r7 != 0 {
		I = c
		J = r7
		goto b
	}
	ay = hJ
	goto j
c3:
	hI = a6 + 23984
	hJ = av
	goto ab
c4:
	hI = a6 + 23992
	hJ = av
	goto ab
c5:
	fg = rR
	goto c6
c7:
	rV = int32(1) << (uint(rU) % 32)
	goto c8
aM:
	if uint32(r5) < 2 {
		ay = ag
		goto j
	}
	hI = r6
	hJ = ag
	goto ab
c9:
	rX = rW + hD<<3
	Hl = *(*int32)(unsafe.Add(a, uint32(rX)))
	if Hl == l1 {
		r5 = hE
		r6 = rX
		goto aM
	}
	goto da
dc:
	r2 = rW + hH<<3
	Hm = *(*int32)(unsafe.Add(a, uint32(r2)))
	if Hm == l1 {
		r5 = hF
		r6 = r2
		goto aM
	}
	goto dd
a:
	m.StepsLeft = b - 1
	Of = Fn5986(m, p, k)
	a = m.M
	b = m.StepsLeft
	if Of != 0 {
		I = q
		J = k
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if v != 0 {
		goto dp
	}
dq:
	Qd = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[421]))) = Qd
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[423]))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[420]))) = p
	Om = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(Om) < 39 {
		I = q
		J = k
		goto b
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	On = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[422])))
	He = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	F6 = base.I32_wrap_i64(He) & 255
	rj = 32 - F6
	fe = int32(1) << (uint(rj) % 32)
	dj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	if dj != 0 {
		goto dr
	}
	rk = 0
ds:
	if uint32(int32(uint32(rk*3)>>2)) <= uint32(F5+On) {
		goto dt
	}
	GF = rj
	g7 = dj
	GG = F6
	GH = fe
du:
	GI = -2
	GJ = p * -480352335
	if uint32(GJ) <= 1 {
		goto dv
	}
	g8 = GJ & GI
dw:
	rw = int32(uint32(g8) >> (uint(GG) % 32))
	GK = 2
	rx = g7 + rw<<(uint(GK)%32)
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	if uint32(ry) < uint32(GK) {
		goto dx
	}
	GM = -1
	GN = ry
	rz = 1
	GO = rw
	GP = rx
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = 1
	*(*int32)(unsafe.Add(a, uint32(GP))) = GN | rA
	GQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	rB = (rz + GO) & int32(int64(GM<<(uint(GF)%32))^int64(GM))
	rC = GQ + rB<<2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	if uint32(rA) < uint32(rD) {
		GN = rD
		rz = rz + rA
		GO = rB
		GP = rC
		goto dy
	}
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))))
	GR = rD
	GS = rC
	rE = GQ + int32(1)<<(uint(32-Oq)%32)<<2 + rB<<3
dz:
	if GR == 1 {
		goto dA
	}
	GU = g8
dB:
	*(*int32)(unsafe.Add(a, uint32(GS))) = GU
	*(*int32)(unsafe.Add(a, uint32(rE)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(rE))) = p
	Os = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[422]))) = Os + 1
	Ot = *(*int32)(unsafe.Add(a, uint32(p)))
	Ou = Ot | 8192
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(Ou))
	I = q
	J = k
	goto b
t:
	P9 = int64(*(*uint32)(unsafe.Add(a, uint32(by)+4)))
	V = e9 + dh&2047<<6
	Oc = *(*int32)(unsafe.Add(a, uint32(V)+40))
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = Oc
	Qa = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+48)) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(V)+16))
	Qc = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = Qc
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = Qb
	Od = *(*int32)(unsafe.Add(a, uint32(V)+24))
	Oe = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = Oe
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = Od
	*(*int64)(unsafe.Add(a, uint32(V))) = base.I64_extend_i32_u(dh) | P9<<32
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = by
	t = e5
	p = e6
	q = e7
	k = by
	r = e8
	s = fa
	u = fb
	v = fc
	goto a
c:
	if B != 0 {
		t = C
		p = D
		q = A
		k = B
		r = E
		s = F
		u = G
		v = H
		goto a
	}
	I = A
	J = 0
	goto b
ac:
	if qx == 0 {
		e5 = da
		e6 = gW
		e7 = j
		by = aZ
		dh = qv
		e8 = gX
		e9 = qw
		fa = gY
		fb = gZ
		fc = g0
		goto t
	}
	C = da
	D = gW
	A = j
	B = aZ
	E = gX
	F = gY
	G = gZ
	H = g0
	goto c
aN:
	if q5 == 0 {
		goto ac
	}
	FL = q5 + int32(uint32(qy)>>5)&1023<<2
	Ob = *(*int32)(unsafe.Add(a, uint32(FL)))
	*(*int32)(unsafe.Add(a, uint32(FL))) = int32(int64(Ob) | int64(int32(1)<<(uint(Fb)%32)))
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = q3
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = q4
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = de
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = de
	P8 = *(*int64)(unsafe.Add(a, uint32(j)+104))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = P8
	N9 = m.G0
	dg = N9 - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = g4
	m.StepsLeft = b - 1
	e4 = Fn1063(m, 1, 4096)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		goto dC
	}
dD:
	FK = 0
dE:
	m.G0 = dg + 16
	q5 = FK
	goto aN
ae:
	q1 = base.I32_wrap_i64(int64(uint64(hC) >> 32))
	q2 = base.I32_wrap_i64(hC)
	if q2 == 0 {
		goto dF
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(q1)))
	if uint32(N7) < 2 {
		q3 = q1
		q4 = q2
		goto ad
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(q2)+4))
	q5 = N8
	goto aN
af:
	m.StepsLeft = b - 1
	Fn6684(m, qZ)
	a = m.M
	b = m.StepsLeft
	I = q0
	J = 0
	goto b
aO:
	if lc&16 == 0 {
		goto dG
	}
	fQ = l1
	lg = lc
dH:
	J6 = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if lg&64 != 0 {
		goto dI
	}
	f = J6
dJ:
	e = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	J7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[424])))
	if lg&1024 != 0 {
		goto dK
	}
	switch e - 1 {
	case 0:
		goto dL
	case 1:
		goto dM
	case 2:
		goto dN
	default:
	}
	if uint32(e) < 1073741823 {
		goto aP
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	xs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = Kd + xs
	xt = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, xt, xs)
	a = m.M
	b = m.StepsLeft
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = Ke - 1
	I = c
	J = xt
	goto b
de:
	lc = a5
	l = av
	ld = a5 << 20 >> 31 & int32(uint32(a5)>>16)
	n = ay
	le = base.B2i32(a5&2048 == 0)
	o = av
	goto aO
ag:
	HY = *(*int32)(unsafe.Add(a, uint32(c)+288))
	HZ = *(*int32)(unsafe.Add(a, uint32(c)+292))
	*(*int32)(unsafe.Add(a, uint32(HY))) = HZ
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25514664
	H0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	H1 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(H0))) = H1
	sU = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if r8 != sU {
		goto dO
	}
dP:
	if is == 0 {
		I = c
		J = iq
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	sV = dy & 2048
	if ir != 0 {
		goto dQ
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	it = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[424])))
	switch d - 1 {
	case 0:
		goto dR
	case 1:
		goto dS
	case 2:
		goto dT
	default:
	}
d:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s5 = *(*int32)(unsafe.Add(a, uint32(dz)+1888))
	if s5 != 0 {
		bQ = s5
		goto ah
	}
	iv = 1
	GV = base.I64_extend_i32_u(iv) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(GV)>>32)) != 0 {
		goto dU
	}
	fm = base.I32_wrap_i64(GV)
dV:
	m.StepsLeft = b - 1
	a9 = Fn1061(m, fm)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto aQ
	}
	H4 = int32(*(*uint8)(unsafe.Add(a, uint32(a9-4))))
	s6 = 0
	if base.B2i32(H4&3 == s6)|base.B2i32(fm == s6) != 0 {
		goto aQ
	}
	base.MemoryFill(m, a9, int32(0), fm)
aQ:
	if a9 == 0 {
		goto dW
	}
	iw = -131072
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = iw + a9
	az = 0
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[425]))) = az
	a1 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[426]))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[427]))) = az
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[428]))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[429]))) = az
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[430]))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[431]))) = az
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[432]))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[433]))) = az
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[434]))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[435]))) = az
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[436]))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[437]))) = az
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[438]))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[439]))) = az
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[440]))) = a1
	s7 = iw + 128
	if s7 != 0 {
		iw = s7
		goto dX
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(dz)+1888))
	*(*int32)(unsafe.Add(a, uint32(dz)+1888)) = a9
	if s8 == 0 {
		bQ = a9
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, s8)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int32)(unsafe.Add(a, uint32(dz)+1888))
	if s9 != 0 {
		bQ = s9
		goto ah
	}
	aF = iv
	aG = 0
B:
	fn = x * -1640531527
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Il = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[18])))
	i4 = *(*int32)(unsafe.Add(a, uint32(Il)))
	Im = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	if Im == 0 {
		goto dY
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i4)+8))
	tE = -2
	fo = fn & tE
	if uint32(fn) <= 1 {
		goto dZ
	}
	fp = fo
d0:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	tG = int32(uint32(fp) >> (uint(tF) % 32))
	tH = tG << 2
	dB = *(*int32)(unsafe.Add(a, uint32(dA+tH)))
	if dB == 0 {
		fs = fo
		goto C
	}
	tI = 32 - tF
	if dA != 0 {
		goto d1
	}
	tJ = 0
d2:
	i5 = dA + tJ<<2
	if dB&-2 != fp {
		goto ai
	}
	fq = tH + i5
	bR = *(*int32)(unsafe.Add(a, uint32(fq)))
	In = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if In != d {
		goto ai
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if i6&1024 == 0 {
		goto d3
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if i6&64 != 0 {
		goto d4
	}
	tO = Ir
d5:
	i9 = 0
	if d == i9 {
		jd = i9
		goto aR
	}
	ja = tO
	jb = g
	tP = d
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	if tQ == tR {
		goto d7
	}
	jd = tQ - tR
aR:
	if jd == 0 {
		dD = dB
		bT = fq
		goto D
	}
ai:
	tT = -1
	tU = int32(int64(tT<<(uint(tI)%32)) ^ int64(tT))
	tV = tU & (tG + 1)
	tW = tV << 2
	tX = dA + tW
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	if tY == 0 {
		fs = fo
		goto C
	}
	je = tX
	tZ = tV
	t0 = 1
	jf = tY
	dC = tW + i5
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jf&-2 != fp {
		goto aj
	}
	bS = *(*int32)(unsafe.Add(a, uint32(dC)))
	Is = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if Is != d {
		goto aj
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if jg&1024 == 0 {
		goto d9
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if jg&64 != 0 {
		goto ea
	}
	t5 = Iw
eb:
	jj = 0
	if d == jj {
		jn = jj
		goto aS
	}
	jk = t5
	jl = g
	t6 = d
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	if t7 == t8 {
		goto ed
	}
	jn = t7 - t8
aS:
	if jn == 0 {
		jp = je
		jq = dC
		goto aT
	}
aj:
	ua = t0 + 1
	ub = (ua + tZ) & tU
	uc = ub << 2
	ud = i5 + uc
	jo = uc + dA
	ue = *(*int32)(unsafe.Add(a, uint32(jo)))
	if ue != 0 {
		je = jo
		tZ = ub
		t0 = ua
		jf = ue
		dC = ud
		goto d8
	}
	jp = jo
	jq = ud
aT:
	Ix = *(*int32)(unsafe.Add(a, uint32(jp)))
	dD = Ix
	bT = jq
D:
	if uint32(dD) < 2 {
		fs = fo
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ah == 0 {
		goto k
	}
	fr = ah & -1048576
	Iy = *(*int32)(unsafe.Add(a, uint32(fr)))
	if Iy != 0 {
		goto k
	}
	uf = *(*int32)(unsafe.Add(a, uint32(fr)+32))
	Iz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uf)+8))))
	if Iz != 0 {
		goto ee
	}
	ug = fr - -64
	IE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ug+int32(uint32(ah)>>6)&16380-256)))))
	uh = int32(uint32(ah) >> 3)
	if int32(uint32(IE)>>(uint(uh)%32))&1 != 0 {
		goto k
	}
	ui = 1
	uj = uh&131071 + ui
	IF = 0
	IG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ug+int32(uint32(uj)>>3)&32764-256)))))
	if int32(uint32(IG)>>(uint(uj)%32))&ui == IF {
		goto k
	}
	uk = 7
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(ah&-4096)+4)))
	ul = *(*int32)(unsafe.Add(a, uint32(IH<<2)+uint32(_consts[441])))
	if uint32(uk) <= uint32(ul) {
		goto ef
	}
	um = ul
eg:
	m.StepsLeft = b - 1
	Fn3593(m, ah|um)
	a = m.M
	b = m.StepsLeft
k:
	II = *(*int32)(unsafe.Add(a, uint32(bT)))
	d6 = l0
	d7 = l1
	d8 = c
	d9 = II
	ea = d
	fO = aF
	fP = aG
	eb = g
	ck = x
	ec = z
ak:
	if fO != 0 {
		C = d6
		D = d7
		A = d8
		B = d9
		E = ea
		F = eb
		G = ck
		H = ec
		goto c
	}
	e5 = d6
	e6 = d7
	e7 = d8
	by = d9
	dh = ck
	e8 = ea
	e9 = fP
	fa = eb
	fb = ck
	fc = ec
	goto t
aU:
	iq = 0
	ir = sT
	g = sQ
	x = sR
	z = sS
	is = 1
	goto ag
df:
	hK = dw
	hL = l1
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(hL)+12))
	Hr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if Hr == hK {
		goto ei
	}
	sa = hK
ej:
	Hu = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(Hu+sa<<2))) = Hq
	Hv = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hM = Hv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	if Hw&16 == 0 {
		hK = hM
		hL = hN
		goto eh
	}
	sb = hM
	hO = hN
	goto dg
ei:
	m.StepsLeft = b - 1
	Hs = Fn11117(m, r9, 64, 256)
	a = m.M
	b = m.StepsLeft
	if Hs == 0 {
		sQ = av
		sR = ay
		sS = av
		sT = 1
		goto aU
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(c)+124))
	sa = Ht
	goto ej
ek:
	HQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto el
	}
	h7 = 0
	h8 = c + 304
	h9 = h7
	ia = h7
	sw = d
	ib = h7
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if ia&1 == 0 {
		goto en
	}
	ic = h9
	fk = (h9&65535 | sx<<16 ^ base.I32_rotl(ib, int32(5))) * -1640531527
eo:
	id = 1
	sy = sw - id
	if sy != 0 {
		h8 = h8 + id
		h9 = ic
		ia = ia ^ id
		sw = sy
		ib = fk
		goto em
	}
	if d&1 == 0 {
		bN = fk
		goto aV
	}
	sz = 5
	sA = -1640531527
	bN = base.I32_rotl((ic&65535^base.I32_rotl(fk, sz))*sA, sz) * sA
aV:
	sB = HQ + 24000
	sC = bN * -1640531527
	bO = *(*int32)(unsafe.Add(a, uint32(sB+int32(uint32(sC)>>25)&120)))
	if bO == 0 {
		goto aW
	}
	HR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if HR != d {
		goto aW
	}
	HS = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	HT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if HT&64 != 0 {
		goto ep
	}
	sD = HS
eq:
	ie = 0
	if d == ie {
		ij = ie
		goto aX
	}
	ig = c + 304
	ih = sD
	sE = d
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	if sF == sG {
		goto es
	}
	ij = sF - sG
aX:
	if ij == 0 {
		fl = bO
		goto aY
	}
aW:
	ik = c + 304
	bP = *(*int32)(unsafe.Add(a, uint32(sB+(int32(uint32(sC)>>27)<<2|4))))
	if bP == 0 {
		goto aZ
	}
	HU = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if HU != d {
		goto aZ
	}
	HV = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	HW = *(*int32)(unsafe.Add(a, uint32(bP)))
	if HW&64 != 0 {
		goto et
	}
	sI = HV
eu:
	il = 0
	if d == il {
		ip = il
		goto a0
	}
	im = ik
	in = sI
	sJ = d
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if sK == sL {
		goto ew
	}
	ip = sK - sL
a0:
	if ip == 0 {
		fl = bP
		goto aY
	}
	sN = 0
	sO = 1
	iq = sN
	ir = sN
	g = ik
	x = bN
	z = sO
	is = sO
	goto ag
u:
	if a8 == 0 {
		goto ex
	}
	HG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	HH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	h0 = *(*int32)(unsafe.Add(a, uint32(HH+a8<<2-4)))
	h1 = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h1
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	if HI&16 == 0 {
		goto ey
	}
	sv = h1
	h6 = h0
ez:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = h6
	dx = sv
	hP = HG + hP
	aw = h6
	goto dh
di:
	sc = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if sc == 0 {
		a8 = dx
		goto u
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if hQ&64 != 0 {
		goto eA
	}
	sd = Hx
eB:
	base.MemoryCopy(m, bL, sd, sc)
	a8 = dx
	goto u
eA:
	sd = aw + 8
	goto eB
dj:
	hR = aw + 8
	goto dk
dl:
	a7 = hR
	goto dm
dn:
	if W == 0 {
		a8 = dx
		goto u
	}
	hS = a7
	hT = bL
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(Hz)
	se = hS + 2
	if uint32(se) < uint32(a7+W<<1) {
		hS = se
		hT = hT + 1
		goto eC
	}
	a8 = dx
	goto u
eD:
	HF = *(*int32)(unsafe.Add(a, uint32(c)+124))
	a8 = HF
	goto u
do:
	sf = int32(uint32(W) >> 5)
	if sf != 0 {
		goto eE
	}
eF:
	if W&16 != 0 {
		goto eG
	}
eH:
	sl = W & 15
	if sl == 0 {
		goto a1
	}
	hU = W & 1073741808
	sm = W & 3
	sn = 0
	if 4 <= uint32(sl) {
		goto eI
	}
	hX = sn
eJ:
	sq = 1
	hY = a7 + (W<<(uint(sq)%32)&2147483616 + hX<<(uint(sq)%32))
	hZ = bL + (hX + hU)
	sr = sm
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	*(*uint8)(unsafe.Add(a, uint32(hZ))) = uint8(HE)
	ss = 1
	st = sr - ss
	if st != 0 {
		hY = hY + 2
		hZ = hZ + ss
		sr = st
		goto eK
	}
a1:
	goto eD
eE:
	fh = a7
	fi = bL
	sg = sf
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, fh, fi)
	a = m.M
	b = m.StepsLeft
	sh = 32
	m.StepsLeft = b - 1
	Fn321(m, fh+sh, fi+16)
	a = m.M
	b = m.StepsLeft
	si = sg - 1
	if si != 0 {
		fh = fh - -64
		fi = fi + sh
		sg = si
		goto eL
	}
	goto eF
eG:
	sj = 4
	sk = int32(uint32(W)>>(uint(sj)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, a7+sk<<5, bL+sk<<(uint(sj)%32))
	a = m.M
	b = m.StepsLeft
	goto eH
eI:
	bM = a7 + hU<<1
	hV = sn
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = hV + (bL + hU)
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(HA)
	so = 2
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(bM+so))))
	*(*uint8)(unsafe.Add(a, uint32(fj+1))) = uint8(HB)
	sp = 4
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(bM+sp))))
	*(*uint8)(unsafe.Add(a, uint32(fj+so))) = uint8(HC)
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(bM+6))))
	*(*uint8)(unsafe.Add(a, uint32(fj+3))) = uint8(HD)
	hW = hV + sp
	if W&12 != hW {
		bM = bM + 8
		hV = hW
		goto eM
	}
	if sm == 0 {
		goto a1
	}
	hX = hW
	goto eJ
a2:
	goto ek
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	goto a2
ey:
	h2 = h1
	h3 = h0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	HK = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if HK == h2 {
		goto eO
	}
	su = h2
eP:
	HN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(HN+su<<2))) = HJ
	HO = *(*int32)(unsafe.Add(a, uint32(c)+124))
	h4 = HO + 1
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	if HP&16 == 0 {
		h2 = h4
		h3 = h5
		goto eN
	}
	sv = h4
	h6 = h5
	goto ez
eO:
	m.StepsLeft = b - 1
	HL = Fn11117(m, r9, 64, 256)
	a = m.M
	b = m.StepsLeft
	if HL == 0 {
		goto a2
	}
	HM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	su = HM
	goto eP
el:
	bN = 0
	goto aV
en:
	ic = sx
	fk = ib
	goto eo
aZ:
	sQ = ik
	sR = bN
	sS = 1
	sT = 0
	goto aU
aY:
	m.StepsLeft = b - 1
	Fn3402(m, l0, fl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	HX = Fn5986(m, l1, fl)
	a = m.M
	b = m.StepsLeft
	sP = 0
	iq = fl
	ir = sP
	g = c + 304
	x = bN
	z = 1
	is = sP
	goto ag
ep:
	sD = bO + 8
	goto eq
es:
	ii = 1
	sH = sE - ii
	if sH != 0 {
		ig = ig + ii
		ih = ih + ii
		sE = sH
		goto er
	}
	ij = ie
	goto aX
et:
	sI = bP + 8
	goto eu
ew:
	io = 1
	sM = sJ - io
	if sM != 0 {
		im = im + io
		in = in + io
		sJ = sM
		goto ev
	}
	ip = il
	goto a0
dO:
	m.StepsLeft = b - 1
	Fn1062(m, sU)
	a = m.M
	b = m.StepsLeft
	goto dP
dQ:
	lc = dy
	l = g
	ld = dy << 20 >> 31 & int32(uint32(dy)>>16)
	n = x
	le = base.B2i32(sV == 0)
	o = z
	goto aO
al:
	s4 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if s4 != 0 {
		t = l0
		p = l1
		q = c
		k = s4
		r = d
		s = g
		u = x
		v = z
		goto a
	}
	goto d
dT:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 1 < uint32((s0-49)&255) {
		goto d
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if 9 < uint32((s1-48)&255) {
		goto d
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((s2-48)&255) {
		goto d
	}
	s3 = s0*100 + s1*10 + s2 - 5328
	if 255 < uint32(s3) {
		goto d
	}
	iu = it + s3<<2 + 17408
	goto al
dS:
	sW = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if sW < 0 {
		goto d
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(sW)+uint32(_consts[442]))))
	if sX == 255 {
		goto d
	}
	sY = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if sY < 0 {
		goto d
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(sY)+uint32(_consts[442]))))
	if sZ == 255 {
		goto d
	}
	iu = it + sX<<8 + sZ<<2
	goto al
dR:
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	iu = it + H3<<2 + 16384
	goto al
am:
	Ox = *(*int64)(unsafe.Add(a, uint32(aA)+32))
	if Ox != g9 {
		goto an
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aA)+40))
	iN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if iN&1024 != 0 {
		goto eQ
	}
	if d == 0 {
		t = l0
		p = l1
		q = c
		k = aD
		r = d
		s = g
		u = x
		v = z
		goto a
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if iN&64 != 0 {
		goto eR
	}
	tu = Ie
eS:
	iT = 0
	iU = tu
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	If = int32(*(*uint16)(unsafe.Add(a, uint32(iU))))
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(iT+g))))
	if If != Ig {
		goto an
	}
	tv = iT + 1
	if d != tv {
		iT = tv
		iU = iU + 2
		goto eT
	}
	C = l0
	D = l1
	A = c
	B = aD
	E = d
	F = g
	G = x
	H = z
	goto c
dW:
	to = 0
	*(*int32)(unsafe.Add(a, uint32(dz)+1888)) = to
	aF = iv
	aG = to
	goto B
ah:
	g9 = base.I64_extend_i32_u(x) | base.I64_extend_i32_u(d)<<32
	aA = bQ + x&2047<<6
	Ov = *(*int64)(unsafe.Add(a, uint32(aA)))
	if g9 != Ov {
		goto a3
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(aB)))
	if ix&1024 == 0 {
		goto eU
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if ix&64 != 0 {
		goto eV
	}
	tc = H8
eW:
	iA = 0
	if d == iA {
		iE = iA
		goto a4
	}
	iB = tc
	iC = g
	td = d
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	if te == tf {
		goto eY
	}
	iE = te - tf
a4:
	if iE == 0 {
		t = l0
		p = l1
		q = c
		k = aB
		r = d
		s = g
		u = x
		v = z
		goto a
	}
a3:
	Ow = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if Ow != g9 {
		goto am
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	iF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if iF&1024 != 0 {
		goto eZ
	}
	if d == 0 {
		t = l0
		p = l1
		q = c
		k = aC
		r = d
		s = g
		u = x
		v = z
		goto a
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if iF&64 != 0 {
		goto e0
	}
	tm = Ia
e1:
	iL = 0
	iM = tm
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ib = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(iL+g))))
	if Ib != Ic {
		goto am
	}
	tn = iL + 1
	if d != tn {
		iL = tn
		iM = iM + 2
		goto e2
	}
	C = l0
	D = l1
	A = c
	B = aC
	E = d
	F = g
	G = x
	H = z
	goto c
dU:
	fm = -1
	goto dV
eU:
	if d == 0 {
		t = l0
		p = l1
		q = c
		k = aB
		r = d
		s = g
		u = x
		v = z
		goto a
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if ix&64 != 0 {
		goto e3
	}
	ta = H5
e4:
	iy = 0
	iz = ta
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H6 = int32(*(*uint16)(unsafe.Add(a, uint32(iz))))
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(iy+g))))
	if H6 != H7 {
		goto a3
	}
	tb = iy + 1
	if d != tb {
		iy = tb
		iz = iz + 2
		goto e5
	}
	C = l0
	D = l1
	A = c
	B = aB
	E = d
	F = g
	G = x
	H = z
	goto c
e3:
	ta = aB + 8
	goto e4
eV:
	tc = aB + 8
	goto eW
eY:
	iD = 1
	tg = td - iD
	if tg != 0 {
		iB = iB + iD
		iC = iC + iD
		td = tg
		goto eX
	}
	iE = iA
	goto a4
eZ:
	H9 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if iF&64 != 0 {
		goto e6
	}
	th = H9
e7:
	iG = 0
	if d == iG {
		iK = iG
		goto a5
	}
	iH = th
	iI = g
	ti = d
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if tj == tk {
		goto e9
	}
	iK = tj - tk
a5:
	if iK != 0 {
		goto am
	}
	t = l0
	p = l1
	q = c
	k = aC
	r = d
	s = g
	u = x
	v = z
	goto a
e6:
	th = aC + 8
	goto e7
e9:
	iJ = 1
	tl = ti - iJ
	if tl != 0 {
		iH = iH + iJ
		iI = iI + iJ
		ti = tl
		goto e8
	}
	iK = iG
	goto a5
e0:
	tm = aC + 8
	goto e1
an:
	iV = 0
	Oy = *(*int64)(unsafe.Add(a, uint32(aA)+48))
	if Oy != g9 {
		aF = iV
		aG = bQ
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	iW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if iW&1024 != 0 {
		goto fa
	}
	if d == 0 {
		t = l0
		p = l1
		q = c
		k = aE
		r = d
		s = g
		u = x
		v = z
		goto a
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if iW&64 != 0 {
		goto fb
	}
	tB = Ii
fc:
	i2 = 0
	i3 = tB
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ij = int32(*(*uint16)(unsafe.Add(a, uint32(i3))))
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(i2+g))))
	if Ij != Ik {
		aF = iV
		aG = bQ
		goto B
	}
	tC = i2 + 1
	if d != tC {
		i2 = tC
		i3 = i3 + 2
		goto fd
	}
	C = l0
	D = l1
	A = c
	B = aE
	E = d
	F = g
	G = x
	H = z
	goto c
eQ:
	Id = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if iN&64 != 0 {
		goto fe
	}
	tp = Id
ff:
	iO = 0
	if d == iO {
		iS = iO
		goto a6
	}
	iP = tp
	iQ = g
	tq = d
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	if tr == ts {
		goto fh
	}
	iS = tr - ts
a6:
	if iS != 0 {
		goto an
	}
	t = l0
	p = l1
	q = c
	k = aD
	r = d
	s = g
	u = x
	v = z
	goto a
fe:
	tp = aD + 8
	goto ff
fh:
	iR = 1
	tt = tq - iR
	if tt != 0 {
		iP = iP + iR
		iQ = iQ + iR
		tq = tt
		goto fg
	}
	iS = iO
	goto a6
eR:
	tu = aD + 8
	goto eS
fa:
	Ih = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if iW&64 != 0 {
		goto fi
	}
	tw = Ih
fj:
	iX = 0
	if d == iX {
		i1 = iX
		goto a7
	}
	iY = tw
	iZ = g
	tx = d
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if ty == tz {
		goto fl
	}
	i1 = ty - tz
a7:
	if i1 != 0 {
		aF = iV
		aG = bQ
		goto B
	}
	t = l0
	p = l1
	q = c
	k = aE
	r = d
	s = g
	u = x
	v = z
	goto a
fi:
	tw = aE + 8
	goto fj
fl:
	i0 = 1
	tA = tx - i0
	if tA != 0 {
		iY = iY + i0
		iZ = iZ + i0
		tx = tA
		goto fk
	}
	i1 = iX
	goto a7
fb:
	tB = aE + 8
	goto fc
C:
	X = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[12])))
	un = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = un
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	if uint32(fn) <= 1 {
		goto fm
	}
	O = fs
fn:
	dE = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if dE == 0 {
		goto fo
	}
	jM = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if jM == 0 {
		goto fp
	}
	GX = *(*int64)(unsafe.Add(a, uint32(dE)))
	uS = base.I32_wrap_i64(GX) & 255
	uT = int32(uint32(O) >> (uint(uS) % 32))
	uU = 2
	fv = jM + uT<<(uint(uU)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = fv
	uV = 32 - uS
	uW = fv + int32(1)<<(uint(uV)%32)<<(uint(uU)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = uW
	jN = *(*int32)(unsafe.Add(a, uint32(fv)))
	if jN == 0 {
		goto fq
	}
	if jN&-2 != O {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(uW)))
	IU = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if IU != d {
		goto E
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if jO&1024 == 0 {
		goto fr
	}
	IY = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if jO&64 != 0 {
		goto fs
	}
	u1 = IY
ft:
	jR = 0
	if d == jR {
		jV = jR
		goto a8
	}
	jS = u1
	jT = g
	u2 = d
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	if u3 == u4 {
		goto fv
	}
	jV = u3 - u4
a8:
	if jV != 0 {
		goto E
	}
a9:
	OG = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hb = OG
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = O
	vl = base.I32_wrap_i64(hb)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = vl
	vm = base.I32_wrap_i64(int64(uint64(hb) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = vm
	if vl == 0 {
		goto bb
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(vm)))
	if 1 < uint32(I5) {
		goto v
	}
bb:
	j6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if j6 == 0 {
		goto v
	}
	GY = *(*int64)(unsafe.Add(a, uint32(X)))
	vn = base.I32_wrap_i64(GY) & 255
	vo = int32(uint32(O) >> (uint(vn) % 32))
	vp = 2
	fx = j6 + vo<<(uint(vp)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = fx
	vq = 32 - vn
	vr = fx + int32(1)<<(uint(vq)%32)<<(uint(vp)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = vr
	j7 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if j7 == 0 {
		goto fw
	}
	if j7&-2 != O {
		goto F
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(vr)))
	I6 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if I6 != d {
		goto F
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if j8&1024 == 0 {
		goto fx
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if j8&64 != 0 {
		goto fy
	}
	vw = Ja
fz:
	kb = 0
	if d == kb {
		kf = kb
		goto bc
	}
	kc = vw
	kd = g
	vx = d
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	if vy == vz {
		goto fB
	}
	kf = vy - vz
bc:
	if kf != 0 {
		goto F
	}
bd:
	OM = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hc = OM
be:
	fz = base.I32_wrap_i64(hc)
	if fz == 0 {
		goto v
	}
	kq = base.I32_wrap_i64(int64(uint64(hc) >> 32))
	Jh = *(*int32)(unsafe.Add(a, uint32(kq)))
	if uint32(Jh) < 2 {
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	vQ = 0
	kr = fA & -1048576
	Ji = *(*int32)(unsafe.Add(a, uint32(kr)))
	if Ji != 0 {
		ks = vQ
		goto bf
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(kr)+32))
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+12))
	if Jk != 4 {
		ks = vQ
		goto bf
	}
	m.StepsLeft = b - 1
	Fn3567(m, fA)
	a = m.M
	b = m.StepsLeft
	Jl = 0
	Jm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kr+int32(uint32(fA)>>6)&16380-192)))))
	ks = base.B2i32(int32(uint32(Jm)>>(uint(int32(uint32(fA)>>3))%32))&1 == Jl)
bf:
	if ks != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = kq
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fz
	vR = kq
	ku = fz
fC:
	Jp = *(*int32)(unsafe.Add(a, uint32(vR)))
	if uint32(Jp) < 2 {
		goto bg
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ku)))
	if ai == 0 {
		goto l
	}
	fB = ai & -1048576
	Jq = *(*int32)(unsafe.Add(a, uint32(fB)))
	if Jq != 0 {
		goto l
	}
	vS = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	Jr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vS)+8))))
	if Jr != 0 {
		goto fD
	}
	vT = fB - -64
	Jw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vT+int32(uint32(ai)>>6)&16380-256)))))
	vU = int32(uint32(ai) >> 3)
	if int32(uint32(Jw)>>(uint(vU)%32))&1 != 0 {
		goto l
	}
	vV = 1
	vW = vU&131071 + vV
	Jx = 0
	Jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vT+int32(uint32(vW)>>3)&32764-256)))))
	if int32(uint32(Jy)>>(uint(vW)%32))&vV == Jx {
		goto l
	}
	vX = 7
	Jz = int32(*(*uint8)(unsafe.Add(a, uint32(ai&-4096)+4)))
	vY = *(*int32)(unsafe.Add(a, uint32(Jz<<2)+uint32(_consts[441])))
	if uint32(vX) <= uint32(vY) {
		goto fE
	}
	vZ = vY
fF:
	m.StepsLeft = b - 1
	Fn3593(m, ai|vZ)
	a = m.M
	b = m.StepsLeft
l:
	JA = *(*int32)(unsafe.Add(a, uint32(ku)))
	bf = l0
	dX = l1
	h = c
	ax = JA
	dY = d
	dZ = aF
	d0 = aG
	d1 = g
	d2 = x
	d3 = z
bh:
	if ax == 0 {
		goto fG
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if JO&128 != 0 {
		d6 = bf
		d7 = dX
		d8 = h
		d9 = ax
		ea = dY
		fO = dZ
		fP = d0
		eb = d1
		ck = d2
		ec = d3
		goto ak
	}
	wp = -2
	wq = int32(uint32(ax) >> 3)
	JP = *(*int32)(unsafe.Add(a, uint32(ax&-4096)+16))
	kG = wq&511 + JP<<5
	wr = 1
	fJ = int32(uint32(kG+wr) >> 15)
	ws = fJ * -1640531527
	if uint32(ws) <= uint32(wr) {
		goto fH
	}
	ce = ws & wp
fI:
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	fK = bg + 1864
	fL = *(*int32)(unsafe.Add(a, uint32(bg)+1872))
	if fL == 0 {
		goto fJ
	}
	GZ = *(*int64)(unsafe.Add(a, uint32(fK)))
	wu = base.I32_wrap_i64(GZ) & 255
	kH = int32(uint32(ce) >> (uint(wu) % 32))
	wv = 2
	kI = fL + kH<<(uint(wv)%32)
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = kI
	ww = 32 - wu
	wx = fL + int32(1)<<(uint(ww)%32)<<(uint(wv)%32) + kH<<3
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = wx
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	if kJ == 0 {
		goto fK
	}
	if kJ&-2 != ce {
		goto bi
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(wx)))
	if JQ != fJ {
		goto bi
	}
	OS = *(*int64)(unsafe.Add(a, uint32(h)+104))
	hf = OS
bj:
	kS = base.I32_wrap_i64(int64(uint64(hf) >> 32))
	kT = base.I32_wrap_i64(hf)
	if kT == 0 {
		goto fL
	}
	JT = *(*int32)(unsafe.Add(a, uint32(kS)))
	if uint32(JT) < 2 {
		kU = kT
		kV = kS
		goto ao
	}
	JU = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	wI = JU
fM:
	if wI == 0 {
		qZ = bf
		q0 = h
		goto af
	}
	wJ = -2
	fM = int32(uint32(kG) >> 15)
	wK = fM * -1640531527
	if uint32(wK) <= 1 {
		goto fN
	}
	ch = wK & wJ
fO:
	fN = *(*int32)(unsafe.Add(a, uint32(bg)+1872))
	if fN == 0 {
		goto fP
	}
	G1 = *(*int64)(unsafe.Add(a, uint32(fK)))
	wM = base.I32_wrap_i64(G1) & 255
	kW = int32(uint32(ch) >> (uint(wM) % 32))
	wN = 2
	kX = fN + kW<<(uint(wN)%32)
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = kX
	wO = 32 - wM
	wP = fN + int32(1)<<(uint(wO)%32)<<(uint(wN)%32) + kW<<3
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = wP
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	if kY == 0 {
		goto fQ
	}
	if kY&-2 != ch {
		goto bk
	}
	JX = *(*int32)(unsafe.Add(a, uint32(wP)))
	if JX != fM {
		goto bk
	}
	OZ = *(*int64)(unsafe.Add(a, uint32(h)+104))
	hi = OZ
bl:
	k7 = base.I32_wrap_i64(int64(uint64(hi) >> 32))
	k8 = base.I32_wrap_i64(hi)
	if k8 == 0 {
		goto fR
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(k7)))
	if uint32(J0) < 2 {
		k9 = k8
		la = k7
		goto ap
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	lb = J1
fS:
	if lb == 0 {
		d6 = bf
		d7 = dX
		d8 = h
		d9 = ax
		ea = dY
		fO = dZ
		fP = d0
		eb = d1
		ck = d2
		ec = d3
		goto ak
	}
	w0 = lb + int32(uint32(kG)>>5)&1023<<2
	J4 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = int32(int64(J4) | int64(int32(1)<<(uint(wq)%32)))
	d6 = bf
	d7 = dX
	d8 = h
	d9 = ax
	ea = dY
	fO = dZ
	fP = d0
	eb = d1
	ck = d2
	ec = d3
	goto ak
dY:
	fs = fn & -2
	goto C
dZ:
	fp = tE
	goto d0
d1:
	tJ = int32(1) << (uint(tI) % 32)
	goto d2
d3:
	if d == 0 {
		dD = dB
		bT = fq
		goto D
	}
	Io = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if i6&64 != 0 {
		goto fT
	}
	tK = Io
fU:
	i7 = g
	i8 = tK
	tL = d
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ip = int32(*(*uint16)(unsafe.Add(a, uint32(i8))))
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if Ip != Iq {
		goto ai
	}
	tM = 1
	tN = tL - tM
	if tN != 0 {
		i7 = i7 + tM
		i8 = i8 + 2
		tL = tN
		goto fV
	}
	dD = dB
	bT = fq
	goto D
fT:
	tK = bR + 8
	goto fU
d4:
	tO = bR + 8
	goto d5
d7:
	jc = 1
	tS = tP - jc
	if tS != 0 {
		ja = ja + jc
		jb = jb + jc
		tP = tS
		goto d6
	}
	jd = i9
	goto aR
d9:
	if d == 0 {
		jp = je
		jq = dC
		goto aT
	}
	It = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if jg&64 != 0 {
		goto fW
	}
	t1 = It
fX:
	jh = g
	ji = t1
	t2 = d
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iu = int32(*(*uint16)(unsafe.Add(a, uint32(ji))))
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if Iu != Iv {
		goto aj
	}
	t3 = 1
	t4 = t2 - t3
	if t4 != 0 {
		jh = jh + t3
		ji = ji + 2
		t2 = t4
		goto fY
	}
	dD = jf
	bT = dC
	goto D
fW:
	t1 = bS + 8
	goto fX
ea:
	t5 = bS + 8
	goto eb
ed:
	jm = 1
	t9 = t6 - jm
	if t9 != 0 {
		jk = jk + jm
		jl = jl + jm
		t6 = t9
		goto ec
	}
	jn = jj
	goto aS
ee:
	IA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fr+int32(uint32(ah)>>6)&16380-192)))))
	if int32(uint32(IA)>>(uint(int32(uint32(ah)>>3))%32))&1 != 0 {
		goto k
	}
	IB = *(*int32)(unsafe.Add(a, uint32(uf)+4))
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(ah&-4096)+4)))
	ID = *(*int32)(unsafe.Add(a, uint32(IC<<2)+uint32(_consts[441])))
	m.StepsLeft = b - 1
	Fn3508(m, IB, ah, ID)
	a = m.M
	b = m.StepsLeft
	goto k
ef:
	um = uk
	goto eg
fm:
	O = -2
	goto fn
bg:
	fC = c + 360
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(fC))) = l0
	JB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = JB
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = v0
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	JC = *(*int32)(unsafe.Add(a, uint32(v1)+944))
	if JC == v0 {
		goto fZ
	}
	JD = *(*int32)(unsafe.Add(a, uint32(v1)+940))
	JE = *(*int32)(unsafe.Add(a, uint32(JD)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = JE
	m.StepsLeft = b - 1
	P = Fn5983(m, l0, g, d, x)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto f0
	}
	if sV != 0 {
		goto f1
	}
	Y = 0
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(bd-11) < 4294967286 {
		aj = Y
		goto e
	}
	JG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	v5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if v5&64 != 0 {
		goto f2
	}
	Z = JG
f3:
	if v5&1024 != 0 {
		goto f4
	}
	JK = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	wd = JK - 48
	if 9 < uint32(wd&65535) {
		aj = Y
		goto e
	}
	fF = wd & 255
	if fF == 0 {
		goto f5
	}
	if uint32(bd) < 2 {
		be = fF
		goto m
	}
	we = Z + bd<<1
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	if 9 < uint32((wf-48)&65535) {
		goto f6
	}
	fG = fF
	cd = Z + 4
	wg = wf
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = wg & 15
	kC = kB + fG*10
	if uint32(we) <= uint32(cd) {
		fH = kC
		kD = cd
		fI = fG
		kE = kB
		goto bm
	}
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if uint32((wh-48)&65535) <= 9 {
		fG = kC
		cd = cd + 2
		wg = wh
		goto f7
	}
	fH = kC
	kD = cd
	fI = fG
	kE = kB
bm:
	if kD != we {
		aj = Y
		goto e
	}
	if uint32(fI) < 429496729 {
		be = fH
		goto m
	}
	if base.B2i32(fI == 429496729)&base.B2i32(uint32(kE) < 5) == 0 {
		aj = Y
		goto e
	}
	be = fH
m:
	*(*int32)(unsafe.Add(a, uint32(c+352))) = be
	aj = 1
e:
	if aj == 0 {
		goto w
	}
	wi = *(*int32)(unsafe.Add(a, uint32(c)+352))
	wj = *(*int32)(unsafe.Add(a, uint32(P)))
	wk = wj | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(wk))
	if wj&2048|base.B2i32(65535 < uint32(wi)) != 0 {
		goto w
	}
	JL = wi<<16 | wk | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(JL))
w:
	wl = *(*int32)(unsafe.Add(a, uint32(fC)))
	kF = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	*(*int32)(unsafe.Add(a, uint32(wl)+88)) = kF
	if kF != 0 {
		goto f8
	}
	wm = 0
f9:
	*(*int32)(unsafe.Add(a, uint32(wl)+84)) = wm
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = P
	if P != 0 {
		goto ga
	}
gb:
	bf = l0
	dX = l1
	h = c
	ax = 0
	dY = d
	dZ = aF
	d0 = aG
	d1 = g
	d2 = x
	d3 = z
	goto bh
bn:
	if kt == 0 {
		goto bg
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	vR = Jo
	ku = kt
	goto fC
fo:
	jr = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if jr != 0 {
		goto gc
	}
	uR = un
	jL = 0
gd:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = uR
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jL
	kt = jL
	goto bn
gc:
	GW = *(*int64)(unsafe.Add(a, uint32(X)))
	uo = base.I32_wrap_i64(GW) & 255
	up = int32(uint32(O) >> (uint(uo) % 32))
	uq = 2
	ft = jr + up<<(uint(uq)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = ft
	ur = 32 - uo
	us = ft + int32(1)<<(uint(ur)%32)<<(uint(uq)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = us
	js = *(*int32)(unsafe.Add(a, uint32(ft)))
	if js == 0 {
		goto ge
	}
	if js&-2 != O {
		goto G
	}
	bU = *(*int32)(unsafe.Add(a, uint32(us)))
	IJ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if IJ != d {
		goto G
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if jt&1024 == 0 {
		goto gf
	}
	IN = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if jt&64 != 0 {
		goto gg
	}
	ux = IN
gh:
	jw = 0
	if d == jw {
		jA = jw
		goto bo
	}
	jx = ux
	jy = g
	uy = d
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if uz == uA {
		goto gj
	}
	jA = uz - uA
bo:
	if jA != 0 {
		goto G
	}
bp:
	OA = *(*int64)(unsafe.Add(a, uint32(c)+360))
	ha = OA
bq:
	uR = base.I32_wrap_i64(int64(uint64(ha) >> 32))
	jL = base.I32_wrap_i64(ha)
	goto gd
ge:
	Oz = *(*int64)(unsafe.Add(a, uint32(c)+360))
	ha = Oz
	goto bq
G:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(jB)
	uC = -1
	OB = *(*int64)(unsafe.Add(a, uint32(c)+352))
	bV = js
	dF = ft
	bW = jr
	dG = jB
	dH = jB
	dI = up
	dk = GW
	dl = OB
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = c + 352
	if dG != 0 {
		aH = bW
		jC = uD
		bz = dk
		bA = dl
		bX = 1
		goto br
	}
	if bV == 1 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = bV | 1
	OD = *(*int64)(unsafe.Add(a, uint32(X)))
	IO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aH = IO
	jC = c + 360
	bz = OD
	bA = dl
	bX = 0
br:
	uE = 1
	dJ = dH + uE
	dK = (dJ + dI) & int32(int64(uC<<(uint(ur)%32))^int64(uC))
	ba = aH + dK<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = ba
	if aH != 0 {
		goto gl
	}
	uF = 0
gm:
	uG = ba + uF<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = uG
	bY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bY == 0 {
		fu = jC
		goto aq
	}
	if bY&-2 != O {
		bV = bY
		dF = ba
		bW = aH
		dG = bX
		dH = dJ
		dI = dK
		dk = bz
		dl = bA
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(uG)))
	IP = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if IP != d {
		bV = bY
		dF = ba
		bW = aH
		dG = bX
		dH = dJ
		dI = dK
		dk = bz
		dl = bA
		goto H
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if jD&1024 == 0 {
		goto gn
	}
	IT = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if jD&64 != 0 {
		goto gp
	}
	uM = IT
gq:
	jG = 0
	if d == jG {
		jK = jG
		goto bs
	}
	jH = uM
	jI = g
	uN = d
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(jI))))
	if uO == uP {
		goto gs
	}
	jK = uO - uP
bs:
	if jK != 0 {
		bV = bY
		dF = ba
		bW = aH
		dG = bX
		dH = dJ
		dI = dK
		dk = bz
		dl = bA
		goto H
	}
	fu = c + 360
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = bA
	OE = *(*int64)(unsafe.Add(a, uint32(fu)))
	ha = OE
	goto bq
gf:
	if d == 0 {
		goto bp
	}
	IK = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if jt&64 != 0 {
		goto gt
	}
	ut = IK
gu:
	ju = g
	jv = ut
	uu = d
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IL = int32(*(*uint16)(unsafe.Add(a, uint32(jv))))
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	if IL != IM {
		goto G
	}
	uv = 1
	uw = uu - uv
	if uw != 0 {
		ju = ju + uv
		jv = jv + 2
		uu = uw
		goto gv
	}
	goto bp
gt:
	ut = bU + 8
	goto gu
gg:
	ux = bU + 8
	goto gh
gj:
	jz = 1
	uB = uy - jz
	if uB != 0 {
		jx = jx + jz
		jy = jy + jz
		uy = uB
		goto gi
	}
	jA = jw
	goto bo
gk:
	OC = *(*int64)(unsafe.Add(a, uint32(c)+360))
	aH = bW
	jC = uD
	bz = dk
	bA = OC
	bX = 1
	goto br
gl:
	uF = uE << (uint(32-base.I32_wrap_i64(bz)&255) % 32)
	goto gm
gn:
	uH = c + 360
	if d == 0 {
		fu = uH
		goto aq
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if jD&64 != 0 {
		goto gw
	}
	uI = IQ
gx:
	jE = g
	jF = uI
	uJ = d
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IR = int32(*(*uint16)(unsafe.Add(a, uint32(jF))))
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	if IR != IS {
		bV = bY
		dF = ba
		bW = aH
		dG = bX
		dH = dJ
		dI = dK
		dk = bz
		dl = bA
		goto H
	}
	uK = 1
	uL = uJ - uK
	if uL != 0 {
		jE = jE + uK
		jF = jF + 2
		uJ = uL
		goto gy
	}
	fu = uH
	goto aq
gw:
	uI = bZ + 8
	goto gx
gp:
	uM = bZ + 8
	goto gq
gs:
	jJ = 1
	uQ = uN - jJ
	if uQ != 0 {
		jH = jH + jJ
		jI = jI + jJ
		uN = uQ
		goto gr
	}
	jK = jG
	goto bs
v:
	Jn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	kt = Jn
	goto bn
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = O
	goto bb
fq:
	OF = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hb = OF
	goto ba
E:
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(jW)
	u6 = -1
	OH = *(*int64)(unsafe.Add(a, uint32(c)+352))
	b1 = jN
	dL = fv
	b2 = jM
	dM = jW
	dN = jW
	dO = uT
	dm = GX
	dn = OH
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = c + 352
	if dN != 0 {
		jX = u7
		aI = b2
		bB = dm
		bC = dn
		b3 = 1
		goto bt
	}
	if b1 == 1 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = b1 | 1
	OJ = *(*int64)(unsafe.Add(a, uint32(dE)))
	IZ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	jX = c + 360
	aI = IZ
	bB = OJ
	bC = dn
	b3 = 0
bt:
	u8 = 1
	dP = dM + u8
	dQ = (dP + dO) & int32(int64(u6<<(uint(uV)%32))^int64(u6))
	bb = aI + dQ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bb
	if aI != 0 {
		goto gA
	}
	u9 = 0
gB:
	va = bb + u9<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = va
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if b4 == 0 {
		fw = jX
		goto ar
	}
	if b4&-2 != O {
		b1 = b4
		dL = bb
		b2 = aI
		dM = dP
		dN = b3
		dO = dQ
		dm = bB
		dn = bC
		goto I
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(va)))
	I0 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if I0 != d {
		b1 = b4
		dL = bb
		b2 = aI
		dM = dP
		dN = b3
		dO = dQ
		dm = bB
		dn = bC
		goto I
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if jY&1024 == 0 {
		goto gC
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if jY&64 != 0 {
		goto gD
	}
	vg = I4
gE:
	j1 = 0
	if d == j1 {
		j5 = j1
		goto bu
	}
	j2 = vg
	j3 = g
	vh = d
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(j3))))
	if vi == vj {
		goto gG
	}
	j5 = vi - vj
bu:
	if j5 != 0 {
		b1 = b4
		dL = bb
		b2 = aI
		dM = dP
		dN = b3
		dO = dQ
		dm = bB
		dn = bC
		goto I
	}
	fw = c + 360
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = bC
	OK = *(*int64)(unsafe.Add(a, uint32(fw)))
	hb = OK
	goto ba
fr:
	if d == 0 {
		goto a9
	}
	IV = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if jO&64 != 0 {
		goto gH
	}
	uX = IV
gI:
	jP = g
	jQ = uX
	uY = d
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(jQ))))
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	if IW != IX {
		goto E
	}
	uZ = 1
	u0 = uY - uZ
	if u0 != 0 {
		jP = jP + uZ
		jQ = jQ + 2
		uY = u0
		goto gJ
	}
	goto a9
gH:
	uX = b0 + 8
	goto gI
fs:
	u1 = b0 + 8
	goto ft
fv:
	jU = 1
	u5 = u2 - jU
	if u5 != 0 {
		jS = jS + jU
		jT = jT + jU
		u2 = u5
		goto fu
	}
	jV = jR
	goto a8
gz:
	OI = *(*int64)(unsafe.Add(a, uint32(c)+360))
	jX = u7
	aI = b2
	bB = dm
	bC = OI
	b3 = 1
	goto bt
gA:
	u9 = u8 << (uint(32-base.I32_wrap_i64(bB)&255) % 32)
	goto gB
gC:
	vb = c + 360
	if d == 0 {
		fw = vb
		goto ar
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if jY&64 != 0 {
		goto gK
	}
	vc = I1
gL:
	jZ = g
	j0 = vc
	vd = d
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(j0))))
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if I2 != I3 {
		b1 = b4
		dL = bb
		b2 = aI
		dM = dP
		dN = b3
		dO = dQ
		dm = bB
		dn = bC
		goto I
	}
	ve = 1
	vf = vd - ve
	if vf != 0 {
		jZ = jZ + ve
		j0 = j0 + 2
		vd = vf
		goto gM
	}
	fw = vb
	goto ar
gK:
	vc = b5 + 8
	goto gL
gD:
	vg = b5 + 8
	goto gE
gG:
	j4 = 1
	vk = vh - j4
	if vk != 0 {
		j2 = j2 + j4
		j3 = j3 + j4
		vh = vk
		goto gF
	}
	j5 = j1
	goto bu
fw:
	OL = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hc = OL
	goto be
F:
	kg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(kg)
	vB = -1
	ON = *(*int64)(unsafe.Add(a, uint32(c)+352))
	b7 = j7
	dR = fx
	b8 = j6
	dS = kg
	dT = kg
	dU = vo
	do = GY
	dp = ON
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = c + 352
	if dS != 0 {
		aJ = b8
		kh = vC
		bD = do
		bE = dp
		b9 = 1
		goto bv
	}
	if b7 == 1 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = b7 | 1
	OP = *(*int64)(unsafe.Add(a, uint32(X)))
	Jb = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aJ = Jb
	kh = c + 360
	bD = OP
	bE = dp
	b9 = 0
bv:
	vD = 1
	dV = dT + vD
	dW = (dV + dU) & int32(int64(vB<<(uint(vq)%32))^int64(vB))
	bc = aJ + dW<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bc
	if aJ != 0 {
		goto gO
	}
	vE = 0
gP:
	vF = bc + vE<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = vF
	ca = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ca == 0 {
		fy = kh
		goto as
	}
	if ca&-2 != O {
		b7 = ca
		dR = bc
		b8 = aJ
		dS = b9
		dT = dV
		dU = dW
		do = bD
		dp = bE
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(vF)))
	Jc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if Jc != d {
		b7 = ca
		dR = bc
		b8 = aJ
		dS = b9
		dT = dV
		dU = dW
		do = bD
		dp = bE
		goto J
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ki&1024 == 0 {
		goto gQ
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if ki&64 != 0 {
		goto gR
	}
	vL = Jg
gS:
	kl = 0
	if d == kl {
		kp = kl
		goto bw
	}
	km = vL
	kn = g
	vM = d
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	if vN == vO {
		goto gU
	}
	kp = vN - vO
bw:
	if kp != 0 {
		b7 = ca
		dR = bc
		b8 = aJ
		dS = b9
		dT = dV
		dU = dW
		do = bD
		dp = bE
		goto J
	}
	fy = c + 360
as:
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = bE
	OQ = *(*int64)(unsafe.Add(a, uint32(fy)))
	hc = OQ
	goto be
fx:
	if d == 0 {
		goto bd
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if j8&64 != 0 {
		goto gV
	}
	vs = I7
gW:
	j9 = g
	ka = vs
	vt = d
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I8 = int32(*(*uint16)(unsafe.Add(a, uint32(ka))))
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	if I8 != I9 {
		goto F
	}
	vu = 1
	vv = vt - vu
	if vv != 0 {
		j9 = j9 + vu
		ka = ka + 2
		vt = vv
		goto gX
	}
	goto bd
gV:
	vs = b6 + 8
	goto gW
fy:
	vw = b6 + 8
	goto fz
fB:
	ke = 1
	vA = vx - ke
	if vA != 0 {
		kc = kc + ke
		kd = kd + ke
		vx = vA
		goto fA
	}
	kf = kb
	goto bc
gN:
	OO = *(*int64)(unsafe.Add(a, uint32(c)+360))
	aJ = b8
	kh = vC
	bD = do
	bE = OO
	b9 = 1
	goto bv
gO:
	vE = vD << (uint(32-base.I32_wrap_i64(bD)&255) % 32)
	goto gP
gQ:
	vG = c + 360
	if d == 0 {
		fy = vG
		goto as
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if ki&64 != 0 {
		goto gY
	}
	vH = Jd
gZ:
	kj = g
	kk = vH
	vI = d
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Je = int32(*(*uint16)(unsafe.Add(a, uint32(kk))))
	Jf = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if Je != Jf {
		b7 = ca
		dR = bc
		b8 = aJ
		dS = b9
		dT = dV
		dU = dW
		do = bD
		dp = bE
		goto J
	}
	vJ = 1
	vK = vI - vJ
	if vK != 0 {
		kj = kj + vJ
		kk = kk + 2
		vI = vK
		goto g0
	}
	fy = vG
	goto as
gY:
	vH = cb + 8
	goto gZ
gR:
	vL = cb + 8
	goto gS
gU:
	ko = 1
	vP = vM - ko
	if vP != 0 {
		km = km + ko
		kn = kn + ko
		vM = vP
		goto gT
	}
	kp = kl
	goto bw
fD:
	Js = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fB+int32(uint32(ai)>>6)&16380-192)))))
	if int32(uint32(Js)>>(uint(int32(uint32(ai)>>3))%32))&1 != 0 {
		goto l
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(vS)+4))
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(ai&-4096)+4)))
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju<<2)+uint32(_consts[441])))
	m.StepsLeft = b - 1
	Fn3508(m, Jt, ai, Jv)
	a = m.M
	b = m.StepsLeft
	goto l
fE:
	vZ = vX
	goto fF
fZ:
	v2 = 0
	m.StepsLeft = b - 1
	Fn10874(m, v2, v2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto w
f1:
	v3 = *(*int32)(unsafe.Add(a, uint32(P)))
	v4 = v3 | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(v4))
	if v3&2048 != 0 {
		goto w
	}
	JF = v4 | dy&-63488
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(JF))
	goto w
f2:
	Z = P + 8
	goto f3
f5:
	if bd != 1 {
		aj = Y
		goto e
	}
	be = 0
	goto m
g1:
	if bd == 1 {
		be = 0
		goto m
	}
	aj = Y
	goto e
f4:
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	v6 = JH - 48
	v7 = v6 & 255
	if 9 < uint32(v7) {
		aj = Y
		goto e
	}
	if v7 == 0 {
		goto g1
	}
	kv = v6 & 255
	if uint32(bd) < 2 {
		be = kv
		goto m
	}
	v8 = Z + bd
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	v9 = JI - 48
	if 9 < uint32(v9&255) {
		goto g2
	}
	fD = kv
	cc = Z + 2
	wa = v9
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = wa & 255
	kx = kw + fD*10
	if uint32(v8) <= uint32(cc) {
		ky = kx
		kz = cc
		fE = fD
		kA = kw
		goto bx
	}
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	wb = JJ - 48
	if uint32(wb&255) <= 9 {
		fD = kx
		cc = cc + 1
		wa = wb
		goto g3
	}
	ky = kx
	kz = cc
	fE = fD
	kA = kw
bx:
	if kz != v8 {
		aj = Y
		goto e
	}
	wc = 429496729
	if base.B2i32(fE == wc)&base.B2i32(uint32(kA) < 5)|base.B2i32(uint32(fE) < uint32(wc)) != 0 {
		be = ky
		goto m
	}
	aj = Y
	goto e
g2:
	ky = kv
	kz = Z + 1
	fE = 0
	kA = Y
	goto bx
f6:
	fH = fF
	kD = Z + 2
	fI = 0
	kE = Y
	goto bm
f8:
	JM = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	wm = JM
	goto f9
ga:
	wn = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if wn != 0 {
		goto g4
	}
	wo = X
g5:
	m.StepsLeft = b - 1
	JN = Fn6719(m, wo, c+104, c+352)
	a = m.M
	b = m.StepsLeft
	if JN != 0 {
		bf = l0
		dX = l1
		h = c
		ax = P
		dY = d
		dZ = aF
		d0 = aG
		d1 = g
		d2 = x
		d3 = z
		goto bh
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto gb
g4:
	wo = wn
	goto g5
fG:
	I = h
	J = 0
	goto b
fH:
	ce = wp
	goto fI
ao:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = kV
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = kU
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = ce
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = ce
	OX = *(*int64)(unsafe.Add(a, uint32(h)+104))
	*(*int64)(unsafe.Add(a, uint32(h)+88)) = OX
	JV = m.G0
	cg = JV - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = fJ
	m.StepsLeft = b - 1
	d4 = Fn1063(m, 1, 4096)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		goto g6
	}
g7:
	wH = 0
g8:
	m.G0 = cg + 16
	wI = wH
	goto fM
fJ:
	wt = 0
	kU = wt
	kV = wt
	goto ao
fK:
	OR = *(*int64)(unsafe.Add(a, uint32(h)+104))
	hf = OR
	goto bj
bi:
	wy = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+360)) = uint8(wy)
	wz = -1
	OT = *(*int64)(unsafe.Add(a, uint32(h)+360))
	kK = 1
	kL = fL
	wA = wy
	kM = kJ
	wB = kI
	wC = kH
	rF = GZ
	rG = OT
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wD = h + 360
	if wA != 0 {
		cf = kL
		kN = wD
		hd = rF
		he = rG
		kO = 1
		goto by
	}
	if kM == 1 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(wB))) = kM | 1
	OV = *(*int64)(unsafe.Add(a, uint32(bg)+1864))
	JR = *(*int32)(unsafe.Add(a, uint32(bg)+1872))
	cf = JR
	kN = h + 104
	hd = OV
	he = rG
	kO = 0
by:
	kP = (kK + wC) & int32(int64(wz<<(uint(ww)%32))^int64(wz))
	kQ = cf + kP<<2
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = kQ
	if cf != 0 {
		goto hb
	}
	wE = 0
hc:
	wF = cf + wE<<2 + kP<<3
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = wF
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if kR != 0 {
		goto hd
	}
	wG = kN
he:
	*(*int64)(unsafe.Add(a, uint32(h)+360)) = he
	OW = *(*int64)(unsafe.Add(a, uint32(wG)))
	hf = OW
	goto bj
ha:
	OU = *(*int64)(unsafe.Add(a, uint32(h)+104))
	cf = kL
	kN = wD
	hd = rF
	he = OU
	kO = 1
	goto by
hb:
	wE = int32(1) << (uint(32-base.I32_wrap_i64(hd)&255) % 32)
	goto hc
bz:
	kK = kK + 1
	kL = cf
	wA = kO
	kM = kR
	wB = kQ
	wC = kP
	rF = hd
	rG = he
	goto g9
hd:
	if kR&-2 != ce {
		goto bz
	}
	JS = *(*int32)(unsafe.Add(a, uint32(wF)))
	if JS != fJ {
		goto bz
	}
	wG = h + 104
	goto he
fL:
	kU = 0
	kV = kS
	goto ao
g6:
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = d4
	m.StepsLeft = b - 1
	JW = Fn2607(m, fK, h+88, cg+12, cg+8)
	a = m.M
	b = m.StepsLeft
	if JW == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, d4)
		a = m.M
		b = m.StepsLeft
		goto g7
	}
	base.MemoryFill(m, d4, int32(0), int32(4096))
	wH = d4
	goto g8
fN:
	ch = wJ
	goto fO
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = la
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = k9
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = ch
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = ch
	O4 = *(*int64)(unsafe.Add(a, uint32(h)+104))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = O4
	J2 = m.G0
	cj = J2 - 16
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = fM
	m.StepsLeft = b - 1
	d5 = Fn1063(m, 1, 4096)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		goto hf
	}
hg:
	wZ = 0
hh:
	m.G0 = cj + 16
	lb = wZ
	goto fS
fP:
	wL = 0
	k9 = wL
	la = wL
	goto ap
fQ:
	OY = *(*int64)(unsafe.Add(a, uint32(h)+104))
	hi = OY
	goto bl
bk:
	wQ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+360)) = uint8(wQ)
	wR = -1
	O0 = *(*int64)(unsafe.Add(a, uint32(h)+360))
	kZ = 1
	k0 = fN
	wS = wQ
	k1 = kY
	wT = kX
	wU = kW
	rH = G1
	rI = O0
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wV = h + 360
	if wS != 0 {
		ci = k0
		k2 = wV
		hg = rH
		hh = rI
		k3 = 1
		goto bA
	}
	if k1 == 1 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(wT))) = k1 | 1
	O2 = *(*int64)(unsafe.Add(a, uint32(bg)+1864))
	JY = *(*int32)(unsafe.Add(a, uint32(bg)+1872))
	ci = JY
	k2 = h + 104
	hg = O2
	hh = rI
	k3 = 0
bA:
	k4 = (kZ + wU) & int32(int64(wR<<(uint(wO)%32))^int64(wR))
	k5 = ci + k4<<2
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = k5
	if ci != 0 {
		goto hk
	}
	wW = 0
hl:
	wX = ci + wW<<2 + k4<<3
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = wX
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if k6 != 0 {
		goto hm
	}
	wY = k2
hn:
	*(*int64)(unsafe.Add(a, uint32(h)+360)) = hh
	O3 = *(*int64)(unsafe.Add(a, uint32(wY)))
	hi = O3
	goto bl
hj:
	O1 = *(*int64)(unsafe.Add(a, uint32(h)+104))
	ci = k0
	k2 = wV
	hg = rH
	hh = O1
	k3 = 1
	goto bA
hk:
	wW = int32(1) << (uint(32-base.I32_wrap_i64(hg)&255) % 32)
	goto hl
bB:
	kZ = kZ + 1
	k0 = ci
	wS = k3
	k1 = k6
	wT = k5
	wU = k4
	rH = hg
	rI = hh
	goto hi
hm:
	if k6&-2 != ch {
		goto bB
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(wX)))
	if JZ != fM {
		goto bB
	}
	wY = h + 104
	goto hn
fR:
	k9 = 0
	la = k7
	goto ap
hf:
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = d5
	m.StepsLeft = b - 1
	J3 = Fn2607(m, fK, h+72, cj+12, cj+8)
	a = m.M
	b = m.StepsLeft
	if J3 == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, d5)
		a = m.M
		b = m.StepsLeft
		goto hg
	}
	base.MemoryFill(m, d5, int32(0), int32(4096))
	wZ = d5
	goto hh
dG:
	m.StepsLeft = b - 1
	lf = Fn5955(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if lf != 0 {
		J5 = *(*int32)(unsafe.Add(a, uint32(lf)))
		fQ = lf
		lg = J5
		goto dH
	}
	I = c
	J = 0
	goto b
dI:
	f = fQ + 8
	goto dJ
at:
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	BI = *(*int32)(unsafe.Add(a, uint32(ok)+1888))
	if BI == 0 {
		goto ho
	}
	eF = BI
hp:
	ht = base.I64_extend_i32_u(ao) | base.I64_extend_i32_u(e)<<32
	aR = eF + ao&2047<<6
	PC = *(*int64)(unsafe.Add(a, uint32(aR)))
	if ht != PC {
		goto bC
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	om = *(*int32)(unsafe.Add(a, uint32(aS)))
	if om&1024 == 0 {
		goto hq
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if om&64 != 0 {
		goto hr
	}
	BQ = Mg
hs:
	op = 0
	if e == op {
		ot = op
		goto bD
	}
	oq = BQ
	or = f
	BR = e
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(oq))))
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	if BS == BT {
		goto hu
	}
	ot = BS - BT
bD:
	if ot == 0 {
		t = l0
		p = l1
		q = c
		k = aS
		r = d
		s = l
		u = n
		v = o
		goto a
	}
bC:
	PD = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	if PD != ht {
		goto au
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	ou = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ou&1024 != 0 {
		goto hv
	}
	if S != 0 {
		t = l0
		p = l1
		q = c
		k = aT
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if ou&64 != 0 {
		goto hw
	}
	B0 = Mi
hx:
	oA = f
	oB = B0
	B1 = e
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mj = int32(*(*uint16)(unsafe.Add(a, uint32(oB))))
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(oA))))
	if Mj != Mk {
		goto au
	}
	B2 = 1
	B3 = B1 - B2
	if B3 != 0 {
		oA = oA + B2
		oB = oB + 2
		B1 = B3
		goto hy
	}
	C = l0
	D = l1
	A = c
	B = aT
	E = d
	F = l
	G = n
	H = o
	goto c
h:
	BC = 0
	BD = e
	od = f
	oe = av
	of = BC
	og = BC
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	if og&1 == 0 {
		goto hA
	}
	oh = oe
	gy = (oe&65535 | BE<<16 ^ base.I32_rotl(of, int32(5))) * -1640531527
hB:
	oi = 1
	BF = BD - oi
	if BF != 0 {
		BD = BF
		od = od + oi
		oe = oh
		of = gy
		og = og ^ oi
		goto hz
	}
	oj = 0
	if e&1 == oj {
		ao = gy
		S = oj
		goto at
	}
	BG = 5
	BH = -1640531527
	ao = base.I32_rotl((oh&65535^base.I32_rotl(gy, BG))*BH, BG) * BH
	S = oj
	goto at
dK:
	switch e - 1 {
	case 0:
		goto hC
	case 1:
		goto hD
	case 2:
		goto hE
	default:
	}
	if 1073741823 <= uint32(e) {
		goto hF
	}
	if e != 0 {
		goto h
	}
	ao = 0
	S = 1
	goto at
hE:
	w7 = 0
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	lh = 255
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	xa = 48
	xb = 9
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if base.B2i32(1 < uint32((w8-49)&lh))|base.B2i32(uint32(xb) < uint32((w9-xa)&lh))|base.B2i32(uint32(xb) < uint32((xc-xa)&lh)) == w7 {
		goto hG
	}
hH:
	xe = 0
hI:
	if xe != 0 {
		goto hJ
	}
	li = w7
hK:
	if li != 0 {
		t = l0
		p = l1
		q = c
		k = li
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	goto h
hD:
	w2 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if w2 < 0 {
		goto h
	}
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(w2)+uint32(_consts[442]))))
	if w3 == 255 {
		goto h
	}
	w4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if w4 < 0 {
		goto h
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(w4)+uint32(_consts[442]))))
	if w5 == 255 {
		goto h
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(cl+w3<<8+w5<<2)))
	if w6 != 0 {
		t = l0
		p = l1
		q = c
		k = w6
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	goto h
hC:
	J8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w1 = *(*int32)(unsafe.Add(a, uint32(cl+J8<<2)+uint32(_consts[443])))
	if w1 != 0 {
		t = l0
		p = l1
		q = c
		k = w1
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	goto h
hG:
	xd = w8*100 + w9*10 + xc - 5328
	*(*int32)(unsafe.Add(a, uint32(c+104))) = xd
	if uint32(xd) < 256 {
		xe = 1
		goto hI
	}
	goto hH
hJ:
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Ka = *(*int32)(unsafe.Add(a, uint32(cl+J9<<2)+uint32(_consts[444])))
	li = Ka
	goto hK
hF:
	Kb = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	xf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = Kb + xf
	xg = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, xg, xf)
	a = m.M
	b = m.StepsLeft
	Kc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = Kc - 1
	I = c
	J = xg
	goto b
av:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	xK = *(*int32)(unsafe.Add(a, uint32(ls)+1888))
	if xK == 0 {
		goto hL
	}
	ee = xK
hM:
	hj = base.I64_extend_i32_u(ak) | base.I64_extend_i32_u(e)<<32
	aL = ee + ak&2047<<6
	O5 = *(*int64)(unsafe.Add(a, uint32(aL)))
	if hj != O5 {
		goto bE
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	Kk = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	xO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if xO&64 != 0 {
		goto hN
	}
	lu = Kk
hO:
	if xO&1024 != 0 {
		goto hP
	}
	lx = 0
	if w == lx {
		lB = lx
		goto bF
	}
	ly = lu
	lz = f
	xS = w
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	if xT == xU {
		goto hR
	}
	lB = xT - xU
bF:
	if lB == 0 {
		t = l0
		p = l1
		q = c
		k = cn
		r = d
		s = l
		u = n
		v = o
		goto a
	}
bE:
	O6 = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	if O6 != hj {
		goto bG
	}
	co = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	Kn = *(*int32)(unsafe.Add(a, uint32(co)+8))
	xW = *(*int32)(unsafe.Add(a, uint32(co)))
	if xW&64 != 0 {
		goto hS
	}
	lC = Kn
hT:
	if xW&1024 != 0 {
		goto hU
	}
	lF = 0
	if w == lF {
		lJ = lF
		goto bH
	}
	lG = lC
	lH = f
	x0 = w
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(lG))))
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	if x1 == x2 {
		goto hW
	}
	lJ = x1 - x2
bH:
	if lJ == 0 {
		t = l0
		p = l1
		q = c
		k = co
		r = d
		s = l
		u = n
		v = o
		goto a
	}
bG:
	O7 = *(*int64)(unsafe.Add(a, uint32(aL)+32))
	if O7 != hj {
		goto bI
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	Kq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	x4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if x4&64 != 0 {
		goto hX
	}
	lK = Kq
hY:
	if x4&1024 != 0 {
		goto hZ
	}
	lN = 0
	if w == lN {
		lR = lN
		goto bJ
	}
	lO = lK
	lP = f
	x8 = w
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(lP))))
	if x9 == ya {
		goto h1
	}
	lR = x9 - ya
bJ:
	if lR == 0 {
		t = l0
		p = l1
		q = c
		k = cp
		r = d
		s = l
		u = n
		v = o
		goto a
	}
bI:
	lS = 0
	O8 = *(*int64)(unsafe.Add(a, uint32(aL)+48))
	if O8 != hj {
		bi = ee
		ef = lS
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	Kt = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	yc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if yc&64 != 0 {
		goto h2
	}
	lT = Kt
h3:
	if yc&1024 != 0 {
		goto h4
	}
	lW = 0
	if w == lW {
		l2 = lW
		goto bK
	}
	lX = lT
	lY = f
	yg = w
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	if yh == yi {
		goto h6
	}
	l2 = yh - yi
bK:
	if l2 == 0 {
		t = l0
		p = l1
		q = c
		k = cq
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	bi = ee
	ef = lS
aw:
	fT = ak * -1640531527
	yl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Kw = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[18])))
	l3 = *(*int32)(unsafe.Add(a, uint32(Kw)))
	Kx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if Kx == 0 {
		goto h7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ym = -2
	fU = fT & ym
	if uint32(fT) <= 1 {
		goto h8
	}
	fV = fU
h9:
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	yo = int32(uint32(fV) >> (uint(yn) % 32))
	yp = yo << 2
	eh = *(*int32)(unsafe.Add(a, uint32(eg+yp)))
	if eh == 0 {
		f0 = fU
		goto K
	}
	yq = 32 - yn
	if eg != 0 {
		goto ia
	}
	yr = 0
ib:
	l4 = eg + yr<<2
	if eh&-2 != fV {
		goto ax
	}
	fW = yp + l4
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	Ky = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	if Ky != e {
		goto ax
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	ys = *(*int32)(unsafe.Add(a, uint32(fX)))
	if ys&64 != 0 {
		goto ic
	}
	l5 = Kz
id:
	if ys&1024 != 0 {
		goto ie
	}
	l8 = 0
	if w == l8 {
		mc = l8
		goto bL
	}
	l9 = l5
	ma = f
	yw = w
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if yx == yy {
		goto ih
	}
	mc = yx - yy
bL:
	if mc == 0 {
		ej = eh
		cr = fW
		goto L
	}
ax:
	yA = -1
	yB = int32(int64(yA<<(uint(yq)%32)) ^ int64(yA))
	yC = yB & (yo + 1)
	yD = yC << 2
	yE = eg + yD
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	if yF == 0 {
		f0 = fU
		goto K
	}
	md = yE
	me = yF
	yG = yC
	yH = 1
	ei = yD + l4
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if me&-2 != fV {
		goto ay
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ei)))
	KC = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if KC != e {
		goto ay
	}
	KD = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	yI = *(*int32)(unsafe.Add(a, uint32(fY)))
	if yI&64 != 0 {
		goto ij
	}
	mf = KD
ik:
	if yI&1024 != 0 {
		goto il
	}
	mi = 0
	if w == mi {
		mm = mi
		goto bM
	}
	mj = mf
	mk = f
	yM = w
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(mj))))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	if yN == yO {
		goto in
	}
	mm = yN - yO
bM:
	if mm == 0 {
		mo = md
		mp = ei
		goto bN
	}
ay:
	yQ = yH + 1
	yR = (yQ + yG) & yB
	yS = yR << 2
	yT = l4 + yS
	mn = yS + eg
	yU = *(*int32)(unsafe.Add(a, uint32(mn)))
	if yU != 0 {
		md = mn
		me = yU
		yG = yR
		yH = yQ
		ei = yT
		goto ii
	}
	mo = mn
	mp = yT
bN:
	KG = *(*int32)(unsafe.Add(a, uint32(mo)))
	ej = KG
	cr = mp
L:
	if uint32(ej) < 2 {
		f0 = fU
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(cr)))
	if al == 0 {
		goto n
	}
	fZ = al & -1048576
	KH = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if KH != 0 {
		goto n
	}
	yV = *(*int32)(unsafe.Add(a, uint32(fZ)+32))
	KI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yV)+8))))
	if KI != 0 {
		goto io
	}
	yW = fZ - -64
	KN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yW+int32(uint32(al)>>6)&16380-256)))))
	yX = int32(uint32(al) >> 3)
	if int32(uint32(KN)>>(uint(yX)%32))&1 != 0 {
		goto n
	}
	yY = 1
	yZ = yX&131071 + yY
	KO = 0
	KP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yW+int32(uint32(yZ)>>3)&32764-256)))))
	if int32(uint32(KP)>>(uint(yZ)%32))&yY == KO {
		goto n
	}
	y0 = 7
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(al&-4096)+4)))
	y1 = *(*int32)(unsafe.Add(a, uint32(KQ<<2)+uint32(_consts[441])))
	if uint32(y0) <= uint32(y1) {
		goto ip
	}
	y2 = y1
iq:
	m.StepsLeft = b - 1
	Fn3593(m, al|y2)
	a = m.M
	b = m.StepsLeft
n:
	y3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ef == 0 {
		e5 = l0
		e6 = l1
		e7 = c
		by = y3
		dh = ak
		e8 = d
		e9 = bi
		fa = l
		fb = n
		fc = o
		goto t
	}
	C = l0
	D = l1
	A = c
	B = y3
	E = d
	F = l
	G = n
	H = o
	goto c
bO:
	xB = 1
	xC = ed + xB
	if (cm-ed)&xB != 0 {
		goto ir
	}
	xD = ed
	lq = lp
is:
	if xC == cm {
		w = cm
		ak = lq
		goto av
	}
	lr = xD
	xE = lq
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xF = lr + f
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(xF))))
	xG = 5
	xH = -1640531527
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(xF+1))))
	xI = (base.I32_rotl((Kh^base.I32_rotl(xE, xG))*xH, xG) ^ Ki) * xH
	xJ = lr + 2
	if cm != xJ {
		lr = xJ
		xE = xI
		goto it
	}
	w = cm
	ak = xI
	goto av
bP:
	if uint32(fR) <= uint32(lo) {
		w = fR
		ak = ln
		goto av
	}
	ed = lo
	cm = fR
	lp = ln
	goto bO
bQ:
	xx = 0
	lm = xx
	xy = xx
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(lm+f)))
	xz = (Kf ^ base.I32_rotl(xy, int32(5))) * -1640531527
	xA = lm + 4
	if uint32(xA) < uint32(ll) {
		lm = xA
		xy = xz
		goto iu
	}
	fR = xw
	ln = xz
	lo = (ll-1)&-4 + 4
	goto bP
aP:
	lk = e << 1
	xu = lk & 2147483644
	if xu != 0 {
		xw = lk
		ll = xu
		goto bQ
	}
	xv = 0
	fR = lk
	ln = xv
	lo = xv
	goto bP
i:
	xw = e << 1
	ll = 4
	goto bQ
az:
	xr = *(*int32)(unsafe.Add(a, uint32(lj)))
	if xr != 0 {
		t = l0
		p = l1
		q = c
		k = xr
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	goto aP
dN:
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 1 < uint32((xn-49)&65535) {
		goto i
	}
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((xo-48)&65535) {
		goto i
	}
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if 9 < uint32((xp-48)&65535) {
		goto i
	}
	xq = xo*10 + xn*100 + xp
	if 5583 < uint32(xq&65535) {
		goto i
	}
	lj = cl + xq&65535<<2 - 3904
	goto az
dM:
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 127 < uint32(xj) {
		goto i
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(xj)+uint32(_consts[442]))))
	if xk == 255 {
		goto i
	}
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 127 < uint32(xl) {
		goto i
	}
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(xl)+uint32(_consts[442]))))
	if xm == 255 {
		goto i
	}
	lj = cl + xk<<8 + xm<<2
	goto az
dL:
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if !(255 < uint32(xh)) {
		lj = cl + xh<<2 + 16384
		goto az
	}
	xi = 0
	ed = xi
	cm = 2
	lp = xi
	goto bO
ir:
	Kg = int32(*(*uint8)(unsafe.Add(a, uint32(ed+f))))
	xD = xC
	lq = (Kg ^ base.I32_rotl(lp, int32(5))) * -1640531527
	goto is
iv:
	yk = 0
	*(*int32)(unsafe.Add(a, uint32(ls)+1888)) = yk
	bi = yk
	ef = xL
	goto aw
hL:
	xL = 1
	G2 = base.I64_extend_i32_u(xL) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(G2)>>32)) != 0 {
		goto iw
	}
	fS = base.I32_wrap_i64(G2)
ix:
	m.StepsLeft = b - 1
	bh = Fn1061(m, fS)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto bR
	}
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(bh-4))))
	xM = 0
	if base.B2i32(Kj&3 == xM)|base.B2i32(fS == xM) != 0 {
		goto bR
	}
	base.MemoryFill(m, bh, int32(0), fS)
bR:
	if bh == 0 {
		goto iv
	}
	lt = -131072
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = lt + bh
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[425]))) = aK
	a2 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[426]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[427]))) = aK
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[428]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[429]))) = aK
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[430]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[431]))) = aK
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[432]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[433]))) = aK
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[434]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[435]))) = aK
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[436]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[437]))) = aK
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[438]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[439]))) = aK
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[440]))) = a2
	xN = lt + 128
	if xN != 0 {
		lt = xN
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(ls)+1888)) = bh
	ee = bh
	goto hM
iw:
	fS = -1
	goto ix
hN:
	lu = cn + 8
	goto hO
hP:
	if e == 0 {
		t = l0
		p = l1
		q = c
		k = cn
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	lv = f
	lw = lu
	xP = e
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kl = int32(*(*uint16)(unsafe.Add(a, uint32(lv))))
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	if Kl != Km {
		goto bE
	}
	xQ = 1
	xR = xP - xQ
	if xR != 0 {
		lv = lv + 2
		lw = lw + xQ
		xP = xR
		goto iz
	}
	C = l0
	D = l1
	A = c
	B = cn
	E = d
	F = l
	G = n
	H = o
	goto c
hR:
	lA = 1
	xV = xS - lA
	if xV != 0 {
		ly = ly + lA
		lz = lz + lA
		xS = xV
		goto hQ
	}
	lB = lx
	goto bF
hS:
	lC = co + 8
	goto hT
hU:
	if e == 0 {
		t = l0
		p = l1
		q = c
		k = co
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	lD = f
	lE = lC
	xX = e
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ko = int32(*(*uint16)(unsafe.Add(a, uint32(lD))))
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	if Ko != Kp {
		goto bG
	}
	xY = 1
	xZ = xX - xY
	if xZ != 0 {
		lD = lD + 2
		lE = lE + xY
		xX = xZ
		goto iA
	}
	C = l0
	D = l1
	A = c
	B = co
	E = d
	F = l
	G = n
	H = o
	goto c
hW:
	lI = 1
	x3 = x0 - lI
	if x3 != 0 {
		lG = lG + lI
		lH = lH + lI
		x0 = x3
		goto hV
	}
	lJ = lF
	goto bH
hX:
	lK = cp + 8
	goto hY
hZ:
	if e == 0 {
		t = l0
		p = l1
		q = c
		k = cp
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	lL = f
	lM = lK
	x5 = e
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kr = int32(*(*uint16)(unsafe.Add(a, uint32(lL))))
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	if Kr != Ks {
		goto bI
	}
	x6 = 1
	x7 = x5 - x6
	if x7 != 0 {
		lL = lL + 2
		lM = lM + x6
		x5 = x7
		goto iB
	}
	C = l0
	D = l1
	A = c
	B = cp
	E = d
	F = l
	G = n
	H = o
	goto c
h1:
	lQ = 1
	yb = x8 - lQ
	if yb != 0 {
		lO = lO + lQ
		lP = lP + lQ
		x8 = yb
		goto h0
	}
	lR = lN
	goto bJ
h2:
	lT = cq + 8
	goto h3
h4:
	if e == 0 {
		t = l0
		p = l1
		q = c
		k = cq
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	lU = f
	lV = lT
	yd = e
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ku = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	if Ku != Kv {
		bi = ee
		ef = lS
		goto aw
	}
	ye = 1
	yf = yd - ye
	if yf != 0 {
		lU = lU + 2
		lV = lV + ye
		yd = yf
		goto iC
	}
	C = l0
	D = l1
	A = c
	B = cq
	E = d
	F = l
	G = n
	H = o
	goto c
h6:
	lZ = 1
	yj = yg - lZ
	if yj != 0 {
		lX = lX + lZ
		lY = lY + lZ
		yg = yj
		goto h5
	}
	l2 = lW
	goto bK
K:
	aa = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[12])))
	y4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = y4
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	if uint32(fT) <= 1 {
		goto iD
	}
	Q = f0
iE:
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ek == 0 {
		goto iF
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	if mL == 0 {
		goto iG
	}
	G4 = *(*int64)(unsafe.Add(a, uint32(ek)))
	zx = base.I32_wrap_i64(G4) & 255
	zy = int32(uint32(Q) >> (uint(zx) % 32))
	zz = 2
	f5 = mL + zy<<(uint(zz)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = f5
	zA = 32 - zx
	zB = f5 + int32(1)<<(uint(zA)%32)<<(uint(zz)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = zB
	mM = *(*int32)(unsafe.Add(a, uint32(f5)))
	if mM == 0 {
		goto iH
	}
	if mM&-2 != Q {
		goto M
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(zB)))
	K0 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if K0 != e {
		goto M
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	zC = *(*int32)(unsafe.Add(a, uint32(f6)))
	if zC&64 != 0 {
		goto iI
	}
	mN = K1
iJ:
	if zC&1024 != 0 {
		goto iK
	}
	mQ = 0
	if w == mQ {
		mU = mQ
		goto bS
	}
	mR = mN
	mS = f
	zG = w
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(mS))))
	if zH == zI {
		goto iM
	}
	mU = zH - zI
bS:
	if mU != 0 {
		goto M
	}
bT:
	Pf = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hl = Pf
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q
	zY = base.I32_wrap_i64(hl)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = zY
	zZ = base.I32_wrap_i64(int64(uint64(hl) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = zZ
	if zY == 0 {
		goto bV
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	if 1 < uint32(K9) {
		goto x
	}
bV:
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if m5 == 0 {
		goto x
	}
	G5 = *(*int64)(unsafe.Add(a, uint32(aa)))
	z0 = base.I32_wrap_i64(G5) & 255
	z1 = int32(uint32(Q) >> (uint(z0) % 32))
	z2 = 2
	f9 = m5 + z1<<(uint(z2)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = f9
	z3 = 32 - z0
	z4 = f9 + int32(1)<<(uint(z3)%32)<<(uint(z2)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = z4
	m6 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if m6 == 0 {
		goto iN
	}
	if m6&-2 != Q {
		goto N
	}
	ga = *(*int32)(unsafe.Add(a, uint32(z4)))
	La = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if La != e {
		goto N
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	z5 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if z5&64 != 0 {
		goto iO
	}
	m7 = Lb
iP:
	if z5&1024 != 0 {
		goto iQ
	}
	na = 0
	if w == na {
		ne = na
		goto bW
	}
	nb = m7
	nc = f
	z9 = w
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	if Aa == Ab {
		goto iS
	}
	ne = Aa - Ab
bW:
	if ne != 0 {
		goto N
	}
bX:
	Pk = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hm = Pk
bY:
	gd = base.I32_wrap_i64(hm)
	if gd == 0 {
		goto x
	}
	np = base.I32_wrap_i64(int64(uint64(hm) >> 32))
	Lj = *(*int32)(unsafe.Add(a, uint32(np)))
	if uint32(Lj) < 2 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	Ar = 0
	nq = ge & -1048576
	Lk = *(*int32)(unsafe.Add(a, uint32(nq)))
	if Lk != 0 {
		nr = Ar
		goto bZ
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(nq)+32))
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+12))
	if Lm != 4 {
		nr = Ar
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn3567(m, ge)
	a = m.M
	b = m.StepsLeft
	Ln = 0
	Lo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nq+int32(uint32(ge)>>6)&16380-192)))))
	nr = base.B2i32(int32(uint32(Lo)>>(uint(int32(uint32(ge)>>3))%32))&1 == Ln)
bZ:
	if nr != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = np
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gd
	As = np
	nt = gd
iT:
	Lr = *(*int32)(unsafe.Add(a, uint32(As)))
	if uint32(Lr) < 2 {
		goto b0
	}
	am = *(*int32)(unsafe.Add(a, uint32(nt)))
	if am == 0 {
		goto o
	}
	gf = am & -1048576
	Ls = *(*int32)(unsafe.Add(a, uint32(gf)))
	if Ls != 0 {
		goto o
	}
	At = *(*int32)(unsafe.Add(a, uint32(gf)+32))
	Lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(At)+8))))
	if Lt != 0 {
		goto iU
	}
	Au = gf - -64
	Ly = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Au+int32(uint32(am)>>6)&16380-256)))))
	Av = int32(uint32(am) >> 3)
	if int32(uint32(Ly)>>(uint(Av)%32))&1 != 0 {
		goto o
	}
	Aw = 1
	Ax = Av&131071 + Aw
	Lz = 0
	LA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Au+int32(uint32(Ax)>>3)&32764-256)))))
	if int32(uint32(LA)>>(uint(Ax)%32))&Aw == Lz {
		goto o
	}
	Ay = 7
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(am&-4096)+4)))
	Az = *(*int32)(unsafe.Add(a, uint32(LB<<2)+uint32(_consts[441])))
	if uint32(Ay) <= uint32(Az) {
		goto iV
	}
	AA = Az
iW:
	m.StepsLeft = b - 1
	Fn3593(m, am|AA)
	a = m.M
	b = m.StepsLeft
o:
	LC = *(*int32)(unsafe.Add(a, uint32(nt)))
	cG = l0
	gn = l1
	i = c
	aP = LC
	nF = ak
	gp = d
	nG = bi
	gq = l
	gr = n
	gs = o
b1:
	if aP == 0 {
		goto iX
	}
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if LQ&128 != 0 {
		goto b2
	}
	A0 = -2
	A1 = int32(uint32(aP) >> 3)
	LR = *(*int32)(unsafe.Add(a, uint32(aP&-4096)+16))
	nH = A1&511 + LR<<5
	A2 = 1
	gt = int32(uint32(nH+A2) >> 15)
	A3 = gt * -1640531527
	if uint32(A3) <= uint32(A2) {
		goto iY
	}
	cH = A3 & A0
iZ:
	bo = *(*int32)(unsafe.Add(a, uint32(cG)+84))
	gu = bo + 1864
	gv = *(*int32)(unsafe.Add(a, uint32(bo)+1872))
	if gv == 0 {
		goto i0
	}
	G6 = *(*int64)(unsafe.Add(a, uint32(gu)))
	A5 = base.I32_wrap_i64(G6) & 255
	nI = int32(uint32(cH) >> (uint(A5) % 32))
	A6 = 2
	nJ = gv + nI<<(uint(A6)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = nJ
	A7 = 32 - A5
	A8 = gv + int32(1)<<(uint(A7)%32)<<(uint(A6)%32) + nI<<3
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = A8
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if nK == 0 {
		goto i1
	}
	if nK&-2 != cH {
		goto b3
	}
	LS = *(*int32)(unsafe.Add(a, uint32(A8)))
	if LS != gt {
		goto b3
	}
	Pp = *(*int64)(unsafe.Add(a, uint32(i)+104))
	hp = Pp
b4:
	nT = base.I32_wrap_i64(int64(uint64(hp) >> 32))
	nU = base.I32_wrap_i64(hp)
	if nU == 0 {
		goto i2
	}
	LV = *(*int32)(unsafe.Add(a, uint32(nT)))
	if uint32(LV) < 2 {
		nV = nT
		nW = nU
		goto aA
	}
	LW = *(*int32)(unsafe.Add(a, uint32(nU)+4))
	Bj = LW
i3:
	if Bj == 0 {
		qZ = cG
		q0 = i
		goto af
	}
	Bk = -2
	gw = int32(uint32(nH) >> 15)
	Bl = gw * -1640531527
	if uint32(Bl) <= 1 {
		goto i4
	}
	cK = Bl & Bk
i5:
	gx = *(*int32)(unsafe.Add(a, uint32(bo)+1872))
	if gx == 0 {
		goto i6
	}
	G7 = *(*int64)(unsafe.Add(a, uint32(gu)))
	Bn = base.I32_wrap_i64(G7) & 255
	nX = int32(uint32(cK) >> (uint(Bn) % 32))
	Bo = 2
	nY = gx + nX<<(uint(Bo)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = nY
	Bp = 32 - Bn
	Bq = gx + int32(1)<<(uint(Bp)%32)<<(uint(Bo)%32) + nX<<3
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = Bq
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	if nZ == 0 {
		goto i7
	}
	if nZ&-2 != cK {
		goto b5
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(Bq)))
	if LZ != gw {
		goto b5
	}
	Pw = *(*int64)(unsafe.Add(a, uint32(i)+104))
	hs = Pw
b6:
	n8 = base.I32_wrap_i64(int64(uint64(hs) >> 32))
	n9 = base.I32_wrap_i64(hs)
	if n9 == 0 {
		goto i8
	}
	L4 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if uint32(L4) < 2 {
		oa = n8
		ob = n9
		goto aB
	}
	L8 = *(*int32)(unsafe.Add(a, uint32(n9)+4))
	oc = L8
i9:
	if oc == 0 {
		goto b2
	}
	BB = oc + int32(uint32(nH)>>5)&1023<<2
	Mb = *(*int32)(unsafe.Add(a, uint32(BB)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = int32(int64(Mb) | int64(int32(1)<<(uint(A1)%32)))
b2:
	if ef == 0 {
		e5 = cG
		e6 = gn
		e7 = i
		by = aP
		dh = nF
		e8 = gp
		e9 = nG
		fa = gq
		fb = gr
		fc = gs
		goto t
	}
	C = cG
	D = gn
	A = i
	B = aP
	E = gp
	F = gq
	G = gr
	H = gs
	goto c
h7:
	f0 = fT & -2
	goto K
h8:
	fV = ym
	goto h9
ia:
	yr = int32(1) << (uint(yq) % 32)
	goto ib
ic:
	l5 = fX + 8
	goto id
ie:
	if e == 0 {
		ej = eh
		cr = fW
		goto L
	}
	l6 = f
	l7 = l5
	yt = e
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KA = int32(*(*uint16)(unsafe.Add(a, uint32(l6))))
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if KA != KB {
		goto ax
	}
	yu = 1
	yv = yt - yu
	if yv != 0 {
		l6 = l6 + 2
		l7 = l7 + yu
		yt = yv
		goto ja
	}
	ej = eh
	cr = fW
	goto L
ih:
	mb = 1
	yz = yw - mb
	if yz != 0 {
		l9 = l9 + mb
		ma = ma + mb
		yw = yz
		goto ig
	}
	mc = l8
	goto bL
ij:
	mf = fY + 8
	goto ik
il:
	if e == 0 {
		mo = md
		mp = ei
		goto bN
	}
	mg = f
	mh = mf
	yJ = e
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KE = int32(*(*uint16)(unsafe.Add(a, uint32(mg))))
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	if KE != KF {
		goto ay
	}
	yK = 1
	yL = yJ - yK
	if yL != 0 {
		mg = mg + 2
		mh = mh + yK
		yJ = yL
		goto jb
	}
	ej = me
	cr = ei
	goto L
in:
	ml = 1
	yP = yM - ml
	if yP != 0 {
		mj = mj + ml
		mk = mk + ml
		yM = yP
		goto im
	}
	mm = mi
	goto bM
io:
	KJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fZ+int32(uint32(al)>>6)&16380-192)))))
	if int32(uint32(KJ)>>(uint(int32(uint32(al)>>3))%32))&1 != 0 {
		goto n
	}
	KK = *(*int32)(unsafe.Add(a, uint32(yV)+4))
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(al&-4096)+4)))
	KM = *(*int32)(unsafe.Add(a, uint32(KL<<2)+uint32(_consts[441])))
	m.StepsLeft = b - 1
	Fn3508(m, KK, al, KM)
	a = m.M
	b = m.StepsLeft
	goto n
ip:
	y2 = y0
	goto iq
iD:
	Q = -2
	goto iE
b0:
	gg = c + 360
	AB = 0
	*(*int32)(unsafe.Add(a, uint32(gg))) = l0
	LD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = LD
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = AB
	AC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	LE = *(*int32)(unsafe.Add(a, uint32(AC)+944))
	if LE == AB {
		goto jc
	}
	LF = *(*int32)(unsafe.Add(a, uint32(AC)+940))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = LG
	m.StepsLeft = b - 1
	R = Fn5984(m, l0, f, e, ak)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto jd
	}
	if le == 0 {
		goto je
	}
	ab = 0
	bm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(bm-11) < 4294967286 {
		an = ab
		goto f
	}
	LI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(R)))
	if AG&64 != 0 {
		goto jf
	}
	ac = LI
jg:
	if AG&1024 != 0 {
		goto jh
	}
	LM = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	AO = LM - 48
	if 9 < uint32(AO&65535) {
		an = ab
		goto f
	}
	gj = AO & 255
	if gj == 0 {
		goto ji
	}
	if uint32(bm) < 2 {
		bn = gj
		goto p
	}
	AP = ac + bm<<1
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	if 9 < uint32((AQ-48)&65535) {
		goto jj
	}
	gk = gj
	cF = ac + 4
	AR = AQ
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = AR & 15
	nB = nA + gk*10
	if uint32(AP) <= uint32(cF) {
		gl = nB
		nC = cF
		gm = gk
		nD = nA
		goto b7
	}
	AS = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if uint32((AS-48)&65535) <= 9 {
		gk = nB
		cF = cF + 2
		AR = AS
		goto jk
	}
	gl = nB
	nC = cF
	gm = gk
	nD = nA
b7:
	if nC != AP {
		an = ab
		goto f
	}
	if uint32(gm) < 429496729 {
		bn = gl
		goto p
	}
	if base.B2i32(gm == 429496729)&base.B2i32(uint32(nD) < 5) == 0 {
		an = ab
		goto f
	}
	bn = gl
p:
	*(*int32)(unsafe.Add(a, uint32(c+352))) = bn
	an = 1
f:
	if an == 0 {
		goto y
	}
	AT = *(*int32)(unsafe.Add(a, uint32(c)+352))
	AU = *(*int32)(unsafe.Add(a, uint32(R)))
	AV = AU | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R))), uint32(AV))
	if AU&2048|base.B2i32(65535 < uint32(AT)) != 0 {
		goto y
	}
	LN = AT<<16 | AV | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R))), uint32(LN))
y:
	AW = *(*int32)(unsafe.Add(a, uint32(gg)))
	nE = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	*(*int32)(unsafe.Add(a, uint32(AW)+88)) = nE
	if nE != 0 {
		goto jl
	}
	AX = 0
jm:
	*(*int32)(unsafe.Add(a, uint32(AW)+84)) = AX
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = R
	if R != 0 {
		goto jn
	}
jo:
	cG = l0
	gn = l1
	i = c
	aP = 0
	nF = ak
	gp = d
	nG = bi
	gq = l
	gr = n
	gs = o
	goto b1
b8:
	if ns == 0 {
		goto b0
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	As = Lq
	nt = ns
	goto iT
iF:
	mq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if mq != 0 {
		goto jp
	}
	zw = 0
	mK = y4
jq:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = zw
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = mK
	ns = mK
	goto b8
jp:
	G3 = *(*int64)(unsafe.Add(a, uint32(aa)))
	y5 = base.I32_wrap_i64(G3) & 255
	y6 = int32(uint32(Q) >> (uint(y5) % 32))
	y7 = 2
	f1 = mq + y6<<(uint(y7)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = f1
	y8 = 32 - y5
	y9 = f1 + int32(1)<<(uint(y8)%32)<<(uint(y7)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = y9
	mr = *(*int32)(unsafe.Add(a, uint32(f1)))
	if mr == 0 {
		goto jr
	}
	if mr&-2 != Q {
		goto O
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(y9)))
	KR = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	if KR != e {
		goto O
	}
	KS = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	za = *(*int32)(unsafe.Add(a, uint32(f2)))
	if za&64 != 0 {
		goto js
	}
	ms = KS
jt:
	if za&1024 != 0 {
		goto ju
	}
	mv = 0
	if w == mv {
		mz = mv
		goto b9
	}
	mw = ms
	mx = f
	ze = w
jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	if zf == zg {
		goto jw
	}
	mz = zf - zg
b9:
	if mz != 0 {
		goto O
	}
ca:
	Pa = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hk = Pa
cb:
	zw = base.I32_wrap_i64(int64(uint64(hk) >> 32))
	mK = base.I32_wrap_i64(hk)
	goto jq
jr:
	O9 = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hk = O9
	goto cb
O:
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(mA)
	zi = -1
	el = mA
	em = f1
	cs = mr
	ct = mq
	en = y6
	eo = mA
	dq = G3
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zj = c + 352
	if el != 0 {
		mB = zj
		aM = ct
		bF = dq
		cu = 1
		goto cc
	}
	if cs == 1 {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = cs | 1
	Pc = *(*int64)(unsafe.Add(a, uint32(aa)))
	KV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	mB = c + 360
	aM = KV
	bF = Pc
	cu = 0
cc:
	zk = 1
	ep = eo + zk
	eq = (ep + en) & int32(int64(zi<<(uint(y8)%32))^int64(zi))
	bj = aM + eq<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bj
	if aM != 0 {
		goto jy
	}
	zl = 0
jz:
	zm = bj + zl<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = zm
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cv == 0 {
		f4 = mB
		goto aC
	}
	if cv&-2 != Q {
		el = cu
		em = bj
		cs = cv
		ct = aM
		en = eq
		eo = ep
		dq = bF
		goto P
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(zm)))
	KW = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	if KW != e {
		el = cu
		em = bj
		cs = cv
		ct = aM
		en = eq
		eo = ep
		dq = bF
		goto P
	}
	KX = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	zn = *(*int32)(unsafe.Add(a, uint32(f3)))
	if zn&64 != 0 {
		goto jA
	}
	mC = KX
jB:
	if zn&1024 != 0 {
		goto jC
	}
	mF = 0
	if w == mF {
		mJ = mF
		goto cd
	}
	mG = mC
	mH = f
	zs = w
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(mH))))
	if zt == zu {
		goto jE
	}
	mJ = zt - zu
cd:
	if mJ != 0 {
		el = cu
		em = bj
		cs = cv
		ct = aM
		en = eq
		eo = ep
		dq = bF
		goto P
	}
	f4 = c + 360
aC:
	Pd = *(*int64)(unsafe.Add(a, uint32(f4)))
	hk = Pd
	goto cb
js:
	ms = f2 + 8
	goto jt
ju:
	if e == 0 {
		goto ca
	}
	mt = f
	mu = ms
	zb = e
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KT = int32(*(*uint16)(unsafe.Add(a, uint32(mt))))
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	if KT != KU {
		goto O
	}
	zc = 1
	zd = zb - zc
	if zd != 0 {
		mt = mt + 2
		mu = mu + zc
		zb = zd
		goto jF
	}
	goto ca
jw:
	my = 1
	zh = ze - my
	if zh != 0 {
		mw = mw + my
		mx = mx + my
		ze = zh
		goto jv
	}
	mz = mv
	goto b9
jx:
	Pb = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Pb
	mB = zj
	aM = ct
	bF = dq
	cu = 1
	goto cc
jy:
	zl = zk << (uint(32-base.I32_wrap_i64(bF)&255) % 32)
	goto jz
jA:
	mC = f3 + 8
	goto jB
jC:
	zo = c + 360
	if e == 0 {
		f4 = zo
		goto aC
	}
	mD = f
	mE = mC
	zp = e
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KY = int32(*(*uint16)(unsafe.Add(a, uint32(mD))))
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(mE))))
	if KY != KZ {
		el = cu
		em = bj
		cs = cv
		ct = aM
		en = eq
		eo = ep
		dq = bF
		goto P
	}
	zq = 1
	zr = zp - zq
	if zr != 0 {
		mD = mD + 2
		mE = mE + zq
		zp = zr
		goto jG
	}
	f4 = zo
	goto aC
jE:
	mI = 1
	zv = zs - mI
	if zv != 0 {
		mG = mG + mI
		mH = mH + mI
		zs = zv
		goto jD
	}
	mJ = mF
	goto cd
x:
	Lp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ns = Lp
	goto b8
iG:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q
	goto bV
iH:
	Pe = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hl = Pe
	goto bU
M:
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(mV)
	zK = -1
	er = mV
	es = f5
	cw = mM
	cx = mL
	et = zy
	eu = mV
	dr = G4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zL = c + 352
	if eu != 0 {
		mW = zL
		aN = cx
		bG = dr
		cy = 1
		goto ce
	}
	if cw == 1 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = cw | 1
	Ph = *(*int64)(unsafe.Add(a, uint32(ek)))
	K4 = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	mW = c + 360
	aN = K4
	bG = Ph
	cy = 0
ce:
	zM = 1
	ev = er + zM
	ew = (ev + et) & int32(int64(zK<<(uint(zA)%32))^int64(zK))
	bk = aN + ew<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bk
	if aN != 0 {
		goto jI
	}
	zN = 0
jJ:
	zO = bk + zN<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = zO
	cz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cz == 0 {
		f8 = mW
		goto aD
	}
	if cz&-2 != Q {
		er = ev
		es = bk
		cw = cz
		cx = aN
		et = ew
		eu = cy
		dr = bG
		goto Q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(zO)))
	K5 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	if K5 != e {
		er = ev
		es = bk
		cw = cz
		cx = aN
		et = ew
		eu = cy
		dr = bG
		goto Q
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	zP = *(*int32)(unsafe.Add(a, uint32(f7)))
	if zP&64 != 0 {
		goto jK
	}
	mX = K6
jL:
	if zP&1024 != 0 {
		goto jM
	}
	m0 = 0
	if w == m0 {
		m4 = m0
		goto cf
	}
	m1 = mX
	m2 = f
	zU = w
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	if zV == zW {
		goto jO
	}
	m4 = zV - zW
cf:
	if m4 != 0 {
		er = ev
		es = bk
		cw = cz
		cx = aN
		et = ew
		eu = cy
		dr = bG
		goto Q
	}
	f8 = c + 360
aD:
	Pi = *(*int64)(unsafe.Add(a, uint32(f8)))
	hl = Pi
	goto bU
iI:
	mN = f6 + 8
	goto iJ
iK:
	if e == 0 {
		goto bT
	}
	mO = f
	mP = mN
	zD = e
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K2 = int32(*(*uint16)(unsafe.Add(a, uint32(mO))))
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	if K2 != K3 {
		goto M
	}
	zE = 1
	zF = zD - zE
	if zF != 0 {
		mO = mO + 2
		mP = mP + zE
		zD = zF
		goto jP
	}
	goto bT
iM:
	mT = 1
	zJ = zG - mT
	if zJ != 0 {
		mR = mR + mT
		mS = mS + mT
		zG = zJ
		goto iL
	}
	mU = mQ
	goto bS
jH:
	Pg = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Pg
	mW = zL
	aN = cx
	bG = dr
	cy = 1
	goto ce
jI:
	zN = zM << (uint(32-base.I32_wrap_i64(bG)&255) % 32)
	goto jJ
jK:
	mX = f7 + 8
	goto jL
jM:
	zQ = c + 360
	if e == 0 {
		f8 = zQ
		goto aD
	}
	mY = f
	mZ = mX
	zR = e
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K7 = int32(*(*uint16)(unsafe.Add(a, uint32(mY))))
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	if K7 != K8 {
		er = ev
		es = bk
		cw = cz
		cx = aN
		et = ew
		eu = cy
		dr = bG
		goto Q
	}
	zS = 1
	zT = zR - zS
	if zT != 0 {
		mY = mY + 2
		mZ = mZ + zS
		zR = zT
		goto jQ
	}
	f8 = zQ
	goto aD
jO:
	m3 = 1
	zX = zU - m3
	if zX != 0 {
		m1 = m1 + m3
		m2 = m2 + m3
		zU = zX
		goto jN
	}
	m4 = m0
	goto cf
iN:
	Pj = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hm = Pj
	goto bY
N:
	nf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(nf)
	Ad = -1
	ex = nf
	ey = f9
	cA = m6
	cB = m5
	ez = z1
	eA = nf
	ds = G5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ae = c + 352
	if ex != 0 {
		ng = Ae
		aO = cB
		bH = ds
		cC = 1
		goto cg
	}
	if cA == 1 {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = cA | 1
	Pm = *(*int64)(unsafe.Add(a, uint32(aa)))
	Le = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ng = c + 360
	aO = Le
	bH = Pm
	cC = 0
cg:
	Af = 1
	eB = eA + Af
	eC = (eB + ez) & int32(int64(Ad<<(uint(z3)%32))^int64(Ad))
	bl = aO + eC<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bl
	if aO != 0 {
		goto jS
	}
	Ag = 0
jT:
	Ah = bl + Ag<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = Ah
	cD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cD == 0 {
		gc = ng
		goto aE
	}
	if cD&-2 != Q {
		ex = cC
		ey = bl
		cA = cD
		cB = aO
		ez = eC
		eA = eB
		ds = bH
		goto R
	}
	gb = *(*int32)(unsafe.Add(a, uint32(Ah)))
	Lf = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if Lf != e {
		ex = cC
		ey = bl
		cA = cD
		cB = aO
		ez = eC
		eA = eB
		ds = bH
		goto R
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	Ai = *(*int32)(unsafe.Add(a, uint32(gb)))
	if Ai&64 != 0 {
		goto jU
	}
	nh = Lg
jV:
	if Ai&1024 != 0 {
		goto jW
	}
	nk = 0
	if w == nk {
		no = nk
		goto ch
	}
	nl = nh
	nm = f
	An = w
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	if Ao == Ap {
		goto jY
	}
	no = Ao - Ap
ch:
	if no != 0 {
		ex = cC
		ey = bl
		cA = cD
		cB = aO
		ez = eC
		eA = eB
		ds = bH
		goto R
	}
	gc = c + 360
aE:
	Pn = *(*int64)(unsafe.Add(a, uint32(gc)))
	hm = Pn
	goto bY
iO:
	m7 = ga + 8
	goto iP
iQ:
	if e == 0 {
		goto bX
	}
	m8 = f
	m9 = m7
	z6 = e
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lc = int32(*(*uint16)(unsafe.Add(a, uint32(m8))))
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	if Lc != Ld {
		goto N
	}
	z7 = 1
	z8 = z6 - z7
	if z8 != 0 {
		m8 = m8 + 2
		m9 = m9 + z7
		z6 = z8
		goto jZ
	}
	goto bX
iS:
	nd = 1
	Ac = z9 - nd
	if Ac != 0 {
		nb = nb + nd
		nc = nc + nd
		z9 = Ac
		goto iR
	}
	ne = na
	goto bW
jR:
	Pl = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Pl
	ng = Ae
	aO = cB
	bH = ds
	cC = 1
	goto cg
jS:
	Ag = Af << (uint(32-base.I32_wrap_i64(bH)&255) % 32)
	goto jT
jU:
	nh = gb + 8
	goto jV
jW:
	Aj = c + 360
	if e == 0 {
		gc = Aj
		goto aE
	}
	ni = f
	nj = nh
	Ak = e
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lh = int32(*(*uint16)(unsafe.Add(a, uint32(ni))))
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	if Lh != Li {
		ex = cC
		ey = bl
		cA = cD
		cB = aO
		ez = eC
		eA = eB
		ds = bH
		goto R
	}
	Al = 1
	Am = Ak - Al
	if Am != 0 {
		ni = ni + 2
		nj = nj + Al
		Ak = Am
		goto j0
	}
	gc = Aj
	goto aE
jY:
	nn = 1
	Aq = An - nn
	if Aq != 0 {
		nl = nl + nn
		nm = nm + nn
		An = Aq
		goto jX
	}
	no = nk
	goto ch
iU:
	Lu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gf+int32(uint32(am)>>6)&16380-192)))))
	if int32(uint32(Lu)>>(uint(int32(uint32(am)>>3))%32))&1 != 0 {
		goto o
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(At)+4))
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(am&-4096)+4)))
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw<<2)+uint32(_consts[441])))
	m.StepsLeft = b - 1
	Fn3508(m, Lv, am, Lx)
	a = m.M
	b = m.StepsLeft
	goto o
iV:
	AA = Ay
	goto iW
jc:
	AD = 0
	m.StepsLeft = b - 1
	Fn10874(m, AD, AD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jd:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto y
je:
	AE = *(*int32)(unsafe.Add(a, uint32(R)))
	AF = AE | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R))), uint32(AF))
	if AE&2048 != 0 {
		goto y
	}
	LH = ld<<16 | AF | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R))), uint32(LH))
	goto y
jf:
	ac = R + 8
	goto jg
ji:
	if bm != 1 {
		an = ab
		goto f
	}
	bn = 0
	goto p
j1:
	if bm == 1 {
		bn = 0
		goto p
	}
	an = ab
	goto f
jh:
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	AH = LJ - 48
	AI = AH & 255
	if 9 < uint32(AI) {
		an = ab
		goto f
	}
	if AI == 0 {
		goto j1
	}
	nu = AH & 255
	if uint32(bm) < 2 {
		bn = nu
		goto p
	}
	AJ = ac + bm
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	AK = LK - 48
	if 9 < uint32(AK&255) {
		goto j2
	}
	gh = nu
	cE = ac + 2
	AL = AK
j3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = AL & 255
	nw = nv + gh*10
	if uint32(AJ) <= uint32(cE) {
		nx = nw
		ny = cE
		gi = gh
		nz = nv
		goto ci
	}
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	AM = LL - 48
	if uint32(AM&255) <= 9 {
		gh = nw
		cE = cE + 1
		AL = AM
		goto j3
	}
	nx = nw
	ny = cE
	gi = gh
	nz = nv
ci:
	if ny != AJ {
		an = ab
		goto f
	}
	AN = 429496729
	if base.B2i32(gi == AN)&base.B2i32(uint32(nz) < 5)|base.B2i32(uint32(gi) < uint32(AN)) != 0 {
		bn = nx
		goto p
	}
	an = ab
	goto f
j2:
	nx = nu
	ny = ac + 1
	gi = 0
	nz = ab
	goto ci
jj:
	gl = gj
	nC = ac + 2
	gm = 0
	nD = ab
	goto b7
jl:
	LO = *(*int32)(unsafe.Add(a, uint32(nE)+4))
	AX = LO
	goto jm
jn:
	AY = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if AY != 0 {
		goto j4
	}
	AZ = aa
j5:
	m.StepsLeft = b - 1
	LP = Fn6719(m, AZ, c+104, c+352)
	a = m.M
	b = m.StepsLeft
	if LP != 0 {
		cG = l0
		gn = l1
		i = c
		aP = R
		nF = ak
		gp = d
		nG = bi
		gq = l
		gr = n
		gs = o
		goto b1
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto jo
j4:
	AZ = AY
	goto j5
iX:
	I = i
	J = 0
	goto b
iY:
	cH = A0
	goto iZ
aA:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = nV
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = nW
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = cH
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cH
	Pu = *(*int64)(unsafe.Add(a, uint32(i)+104))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = Pu
	LX = m.G0
	cJ = LX - 16
	m.G0 = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = gt
	m.StepsLeft = b - 1
	eD = Fn1063(m, 1, 4096)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto j6
	}
j7:
	Bi = 0
j8:
	m.G0 = cJ + 16
	Bj = Bi
	goto i3
i0:
	A4 = 0
	nV = A4
	nW = A4
	goto aA
i1:
	Po = *(*int64)(unsafe.Add(a, uint32(i)+104))
	hp = Po
	goto b4
b3:
	A9 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+360)) = uint8(A9)
	Ba = -1
	Pq = *(*int64)(unsafe.Add(a, uint32(i)+360))
	Bb = nI
	nL = gv
	Bc = nJ
	nM = 1
	Bd = A9
	nN = nK
	rJ = G6
	rK = Pq
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Be = i + 360
	if Bd != 0 {
		cI = nL
		nO = Be
		hn = rJ
		ho = rK
		nP = 1
		goto cj
	}
	if nN == 1 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(Bc))) = nN | 1
	Ps = *(*int64)(unsafe.Add(a, uint32(bo)+1864))
	LT = *(*int32)(unsafe.Add(a, uint32(bo)+1872))
	cI = LT
	nO = i + 104
	hn = Ps
	ho = rK
	nP = 0
cj:
	nQ = (Bb + nM) & int32(int64(Ba<<(uint(A7)%32))^int64(Ba))
	nR = cI + nQ<<2
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = nR
	if cI != 0 {
		goto kb
	}
	Bf = 0
kc:
	Bg = cI + Bf<<2 + nQ<<3
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = Bg
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	if nS != 0 {
		goto kd
	}
	Bh = nO
ke:
	*(*int64)(unsafe.Add(a, uint32(i)+360)) = ho
	Pt = *(*int64)(unsafe.Add(a, uint32(Bh)))
	hp = Pt
	goto b4
ka:
	Pr = *(*int64)(unsafe.Add(a, uint32(i)+104))
	cI = nL
	nO = Be
	hn = rJ
	ho = Pr
	nP = 1
	goto cj
kb:
	Bf = int32(1) << (uint(32-base.I32_wrap_i64(hn)&255) % 32)
	goto kc
ck:
	Bb = nQ
	nL = cI
	Bc = nR
	nM = nM + 1
	Bd = nP
	nN = nS
	rJ = hn
	rK = ho
	goto j9
kd:
	if nS&-2 != cH {
		goto ck
	}
	LU = *(*int32)(unsafe.Add(a, uint32(Bg)))
	if LU != gt {
		goto ck
	}
	Bh = i + 104
	goto ke
i2:
	nV = nT
	nW = 0
	goto aA
j6:
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = eD
	m.StepsLeft = b - 1
	LY = Fn2607(m, gu, i+24, cJ+12, cJ+8)
	a = m.M
	b = m.StepsLeft
	if LY == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, eD)
		a = m.M
		b = m.StepsLeft
		goto j7
	}
	base.MemoryFill(m, eD, int32(0), int32(4096))
	Bi = eD
	goto j8
i4:
	cK = Bk
	goto i5
aB:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = oa
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = ob
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = cK
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cK
	PB = *(*int64)(unsafe.Add(a, uint32(i)+104))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = PB
	L9 = m.G0
	cM = L9 - 16
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = gw
	m.StepsLeft = b - 1
	eE = Fn1063(m, 1, 4096)
	a = m.M
	b = m.StepsLeft
	if eE != 0 {
		goto kf
	}
kg:
	BA = 0
kh:
	m.G0 = cM + 16
	oc = BA
	goto i9
i6:
	Bm = 0
	oa = Bm
	ob = Bm
	goto aB
i7:
	Pv = *(*int64)(unsafe.Add(a, uint32(i)+104))
	hs = Pv
	goto b6
b5:
	Br = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+360)) = uint8(Br)
	Bs = -1
	Px = *(*int64)(unsafe.Add(a, uint32(i)+360))
	Bt = nX
	n0 = gx
	Bu = nY
	n1 = 1
	Bv = Br
	n2 = nZ
	rL = G7
	rM = Px
ki:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bw = i + 360
	if Bv != 0 {
		cL = n0
		n3 = Bw
		hq = rL
		hr = rM
		n4 = 1
		goto cl
	}
	if n2 == 1 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(Bu))) = n2 | 1
	Pz = *(*int64)(unsafe.Add(a, uint32(bo)+1864))
	L0 = *(*int32)(unsafe.Add(a, uint32(bo)+1872))
	cL = L0
	n3 = i + 104
	hq = Pz
	hr = rM
	n4 = 0
cl:
	n5 = (Bt + n1) & int32(int64(Bs<<(uint(Bp)%32))^int64(Bs))
	n6 = cL + n5<<2
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = n6
	if cL != 0 {
		goto kk
	}
	Bx = 0
kl:
	By = cL + Bx<<2 + n5<<3
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = By
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if n7 != 0 {
		goto km
	}
	Bz = n3
kn:
	*(*int64)(unsafe.Add(a, uint32(i)+360)) = hr
	PA = *(*int64)(unsafe.Add(a, uint32(Bz)))
	hs = PA
	goto b6
kj:
	Py = *(*int64)(unsafe.Add(a, uint32(i)+104))
	cL = n0
	n3 = Bw
	hq = rL
	hr = Py
	n4 = 1
	goto cl
kk:
	Bx = int32(1) << (uint(32-base.I32_wrap_i64(hq)&255) % 32)
	goto kl
cm:
	Bt = n5
	n0 = cL
	Bu = n6
	n1 = n1 + 1
	Bv = n4
	n2 = n7
	rL = hq
	rM = hr
	goto ki
km:
	if n7&-2 != cK {
		goto cm
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(By)))
	if L3 != gw {
		goto cm
	}
	Bz = i + 104
	goto kn
i8:
	oa = n8
	ob = 0
	goto aB
kf:
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = eE
	m.StepsLeft = b - 1
	Ma = Fn2607(m, gu, i+8, cM+12, cM+8)
	a = m.M
	b = m.StepsLeft
	if Ma == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, eE)
		a = m.M
		b = m.StepsLeft
		goto kg
	}
	base.MemoryFill(m, eE, int32(0), int32(4096))
	BA = eE
	goto kh
hA:
	oh = BE
	gy = of
	goto hB
S:
	gA = ao * -1640531527
	Cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Mt = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[18])))
	oT = *(*int32)(unsafe.Add(a, uint32(Mt)))
	Mu = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	if Mu == 0 {
		goto ko
	}
	eG = *(*int32)(unsafe.Add(a, uint32(oT)+8))
	Co = -2
	gB = gA & Co
	if uint32(gA) <= 1 {
		goto kp
	}
	gC = gB
kq:
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(oT))))
	Cq = int32(uint32(gC) >> (uint(Cp) % 32))
	Cr = Cq << 2
	eH = *(*int32)(unsafe.Add(a, uint32(eG+Cr)))
	if eH == 0 {
		gF = gB
		goto T
	}
	Cs = 32 - Cp
	if eG != 0 {
		goto kr
	}
	Ct = 0
ks:
	oU = eG + Ct<<2
	if eH&-2 != gC {
		goto aF
	}
	gD = Cr + oU
	cN = *(*int32)(unsafe.Add(a, uint32(gD)))
	Mv = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if Mv != e {
		goto aF
	}
	oV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if oV&1024 == 0 {
		goto kt
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if oV&64 != 0 {
		goto ku
	}
	Cy = Mz
kv:
	oY = 0
	if e == oY {
		o2 = oY
		goto cn
	}
	oZ = Cy
	o0 = f
	Cz = e
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(o0))))
	if CA == CB {
		goto kx
	}
	o2 = CA - CB
cn:
	if o2 == 0 {
		eJ = eH
		cP = gD
		goto U
	}
aF:
	CD = -1
	CE = int32(int64(CD<<(uint(Cs)%32)) ^ int64(CD))
	CF = CE & (Cq + 1)
	CG = CF << 2
	CH = eG + CG
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	if CI == 0 {
		gF = gB
		goto T
	}
	o3 = CH
	CJ = CF
	o4 = CI
	CK = 1
	eI = CG + oU
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o4&-2 != gC {
		goto aG
	}
	cO = *(*int32)(unsafe.Add(a, uint32(eI)))
	MA = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if MA != e {
		goto aG
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if o5&1024 == 0 {
		goto kz
	}
	ME = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if o5&64 != 0 {
		goto kA
	}
	CP = ME
kB:
	o8 = 0
	if e == o8 {
		pc = o8
		goto co
	}
	o9 = CP
	pa = f
	CQ = e
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(o9))))
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(pa))))
	if CR == CS {
		goto kD
	}
	pc = CR - CS
co:
	if pc == 0 {
		pe = o3
		pf = eI
		goto cp
	}
aG:
	CU = CK + 1
	CV = (CU + CJ) & CE
	CW = CV << 2
	CX = oU + CW
	pd = CW + eG
	CY = *(*int32)(unsafe.Add(a, uint32(pd)))
	if CY != 0 {
		o3 = pd
		CJ = CV
		o4 = CY
		CK = CU
		eI = CX
		goto ky
	}
	pe = pd
	pf = CX
cp:
	MF = *(*int32)(unsafe.Add(a, uint32(pe)))
	eJ = MF
	cP = pf
U:
	if uint32(eJ) < 2 {
		gF = gB
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(cP)))
	if ap == 0 {
		goto q
	}
	gE = ap & -1048576
	MG = *(*int32)(unsafe.Add(a, uint32(gE)))
	if MG != 0 {
		goto q
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(gE)+32))
	MH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(CZ)+8))))
	if MH != 0 {
		goto kE
	}
	C0 = gE - -64
	MM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C0+int32(uint32(ap)>>6)&16380-256)))))
	C1 = int32(uint32(ap) >> 3)
	if int32(uint32(MM)>>(uint(C1)%32))&1 != 0 {
		goto q
	}
	C2 = 1
	C3 = C1&131071 + C2
	MN = 0
	MO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C0+int32(uint32(C3)>>3)&32764-256)))))
	if int32(uint32(MO)>>(uint(C3)%32))&C2 == MN {
		goto q
	}
	C4 = 7
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(ap&-4096)+4)))
	C5 = *(*int32)(unsafe.Add(a, uint32(MP<<2)+uint32(_consts[441])))
	if uint32(C4) <= uint32(C5) {
		goto kF
	}
	C6 = C5
kG:
	m.StepsLeft = b - 1
	Fn3593(m, ap|C6)
	a = m.M
	b = m.StepsLeft
q:
	C7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if br == 0 {
		e5 = l0
		e6 = l1
		e7 = c
		by = C7
		dh = ao
		e8 = d
		e9 = bq
		fa = l
		fb = n
		fc = o
		goto t
	}
	C = l0
	D = l1
	A = c
	B = C7
	E = d
	F = l
	G = n
	H = o
	goto c
au:
	PE = *(*int64)(unsafe.Add(a, uint32(aR)+32))
	if PE != ht {
		goto aH
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aR)+40))
	oC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if oC&1024 != 0 {
		goto kH
	}
	if S != 0 {
		t = l0
		p = l1
		q = c
		k = aU
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if oC&64 != 0 {
		goto kI
	}
	Ca = Mm
kJ:
	oI = f
	oJ = Ca
	Cb = e
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mn = int32(*(*uint16)(unsafe.Add(a, uint32(oJ))))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(oI))))
	if Mn != Mo {
		goto aH
	}
	Cc = 1
	Cd = Cb - Cc
	if Cd != 0 {
		oI = oI + Cc
		oJ = oJ + 2
		Cb = Cd
		goto kK
	}
	C = l0
	D = l1
	A = c
	B = aU
	E = d
	F = l
	G = n
	H = o
	goto c
kL:
	B4 = 0
	*(*int32)(unsafe.Add(a, uint32(ok)+1888)) = B4
	bq = B4
	br = BJ
	goto S
ho:
	BJ = 1
	G8 = base.I64_extend_i32_u(BJ) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(G8)>>32)) != 0 {
		goto kM
	}
	gz = base.I32_wrap_i64(G8)
kN:
	m.StepsLeft = b - 1
	bp = Fn1061(m, gz)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto cq
	}
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(bp-4))))
	BK = 0
	if base.B2i32(Mc&3 == BK)|base.B2i32(gz == BK) != 0 {
		goto cq
	}
	base.MemoryFill(m, bp, int32(0), gz)
cq:
	if bp == 0 {
		goto kL
	}
	ol = -131072
kO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ol + bp
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[425]))) = aQ
	a3 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[426]))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[427]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[428]))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[429]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[430]))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[431]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[432]))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[433]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[434]))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[435]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[436]))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[437]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[438]))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[439]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[440]))) = a3
	BL = ol + 128
	if BL != 0 {
		ol = BL
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(ok)+1888)) = bp
	eF = bp
	goto hp
kM:
	gz = -1
	goto kN
hq:
	if S != 0 {
		t = l0
		p = l1
		q = c
		k = aS
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	Md = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if om&64 != 0 {
		goto kP
	}
	BM = Md
kQ:
	on = f
	oo = BM
	BN = e
kR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Me = int32(*(*uint16)(unsafe.Add(a, uint32(oo))))
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(on))))
	if Me != Mf {
		goto bC
	}
	BO = 1
	BP = BN - BO
	if BP != 0 {
		on = on + BO
		oo = oo + 2
		BN = BP
		goto kR
	}
	C = l0
	D = l1
	A = c
	B = aS
	E = d
	F = l
	G = n
	H = o
	goto c
kP:
	BM = aS + 8
	goto kQ
hr:
	BQ = aS + 8
	goto hs
hu:
	os = 1
	BU = BR - os
	if BU != 0 {
		oq = oq + os
		or = or + os
		BR = BU
		goto ht
	}
	ot = op
	goto bD
hv:
	Mh = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if ou&64 != 0 {
		goto kS
	}
	BV = Mh
kT:
	ov = 0
	if e == ov {
		oz = ov
		goto cr
	}
	ow = BV
	ox = f
	BW = e
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(ox))))
	if BX == BY {
		goto kV
	}
	oz = BX - BY
cr:
	if oz == 0 {
		t = l0
		p = l1
		q = c
		k = aT
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	goto au
kS:
	BV = aT + 8
	goto kT
kV:
	oy = 1
	BZ = BW - oy
	if BZ != 0 {
		ow = ow + oy
		ox = ox + oy
		BW = BZ
		goto kU
	}
	oz = ov
	goto cr
hw:
	B0 = aT + 8
	goto hx
aH:
	oK = 0
	PF = *(*int64)(unsafe.Add(a, uint32(aR)+48))
	if PF != ht {
		bq = eF
		br = oK
		goto S
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	oL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if oL&1024 != 0 {
		goto kW
	}
	if S != 0 {
		t = l0
		p = l1
		q = c
		k = aV
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if oL&64 != 0 {
		goto kX
	}
	Cj = Mq
kY:
	oR = f
	oS = Cj
	Ck = e
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mr = int32(*(*uint16)(unsafe.Add(a, uint32(oS))))
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(oR))))
	if Mr != Ms {
		bq = eF
		br = oK
		goto S
	}
	Cl = 1
	Cm = Ck - Cl
	if Cm != 0 {
		oR = oR + Cl
		oS = oS + 2
		Ck = Cm
		goto kZ
	}
	C = l0
	D = l1
	A = c
	B = aV
	E = d
	F = l
	G = n
	H = o
	goto c
kH:
	Ml = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if oC&64 != 0 {
		goto k0
	}
	B5 = Ml
k1:
	oD = 0
	if e == oD {
		oH = oD
		goto cs
	}
	oE = B5
	oF = f
	B6 = e
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(oE))))
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(oF))))
	if B7 == B8 {
		goto k3
	}
	oH = B7 - B8
cs:
	if oH == 0 {
		t = l0
		p = l1
		q = c
		k = aU
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	goto aH
k0:
	B5 = aU + 8
	goto k1
k3:
	oG = 1
	B9 = B6 - oG
	if B9 != 0 {
		oE = oE + oG
		oF = oF + oG
		B6 = B9
		goto k2
	}
	oH = oD
	goto cs
kI:
	Ca = aU + 8
	goto kJ
kW:
	Mp = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if oL&64 != 0 {
		goto k4
	}
	Ce = Mp
k5:
	oM = 0
	if e == oM {
		oQ = oM
		goto ct
	}
	oN = Ce
	oO = f
	Cf = e
k6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(oN))))
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(oO))))
	if Cg == Ch {
		goto k7
	}
	oQ = Cg - Ch
ct:
	if oQ == 0 {
		t = l0
		p = l1
		q = c
		k = aV
		r = d
		s = l
		u = n
		v = o
		goto a
	}
	bq = eF
	br = oK
	goto S
k4:
	Ce = aV + 8
	goto k5
k7:
	oP = 1
	Ci = Cf - oP
	if Ci != 0 {
		oN = oN + oP
		oO = oO + oP
		Cf = Ci
		goto k6
	}
	oQ = oM
	goto ct
kX:
	Cj = aV + 8
	goto kY
T:
	ad = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[12])))
	C8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = C8
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	if uint32(gA) <= 1 {
		goto k8
	}
	T = gF
k9:
	eK = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if eK == 0 {
		goto la
	}
	pB = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if pB == 0 {
		goto lb
	}
	Ha = *(*int64)(unsafe.Add(a, uint32(eK)))
	DD = base.I32_wrap_i64(Ha) & 255
	DE = int32(uint32(T) >> (uint(DD) % 32))
	DF = 2
	gI = pB + DE<<(uint(DF)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = gI
	DG = 32 - DD
	DH = gI + int32(1)<<(uint(DG)%32)<<(uint(DF)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = DH
	pC = *(*int32)(unsafe.Add(a, uint32(gI)))
	if pC == 0 {
		goto lc
	}
	if pC&-2 != T {
		goto V
	}
	cW = *(*int32)(unsafe.Add(a, uint32(DH)))
	M1 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if M1 != e {
		goto V
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if pD&1024 == 0 {
		goto ld
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if pD&64 != 0 {
		goto le
	}
	DM = M5
lf:
	pG = 0
	if e == pG {
		pK = pG
		goto cu
	}
	pH = DM
	pI = f
	DN = e
lg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(pH))))
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(pI))))
	if DO == DP {
		goto lh
	}
	pK = DO - DP
cu:
	if pK != 0 {
		goto V
	}
cv:
	PM = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hv = PM
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	D6 = base.I32_wrap_i64(hv)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = D6
	D7 = base.I32_wrap_i64(int64(uint64(hv) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D7
	if D6 == 0 {
		goto cx
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(D7)))
	if 1 < uint32(Nc) {
		goto z
	}
cx:
	pV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if pV == 0 {
		goto z
	}
	Hb = *(*int64)(unsafe.Add(a, uint32(ad)))
	D8 = base.I32_wrap_i64(Hb) & 255
	D9 = int32(uint32(T) >> (uint(D8) % 32))
	Ea = 2
	gK = pV + D9<<(uint(Ea)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = gK
	Eb = 32 - D8
	Ec = gK + int32(1)<<(uint(Eb)%32)<<(uint(Ea)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = Ec
	pW = *(*int32)(unsafe.Add(a, uint32(gK)))
	if pW == 0 {
		goto li
	}
	if pW&-2 != T {
		goto W
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Ec)))
	Nd = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if Nd != e {
		goto W
	}
	pX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if pX&1024 == 0 {
		goto lj
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if pX&64 != 0 {
		goto lk
	}
	Eh = Nh
ll:
	p0 = 0
	if e == p0 {
		p4 = p0
		goto cy
	}
	p1 = Eh
	p2 = f
	Ei = e
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(p1))))
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	if Ej == Ek {
		goto ln
	}
	p4 = Ej - Ek
cy:
	if p4 != 0 {
		goto W
	}
cz:
	PR = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hw = PR
cA:
	gM = base.I32_wrap_i64(hw)
	if gM == 0 {
		goto z
	}
	qf = base.I32_wrap_i64(int64(uint64(hw) >> 32))
	No = *(*int32)(unsafe.Add(a, uint32(qf)))
	if uint32(No) < 2 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	EB = 0
	qg = gN & -1048576
	Np = *(*int32)(unsafe.Add(a, uint32(qg)))
	if Np != 0 {
		qh = EB
		goto cB
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(qg)+32))
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+12))
	if Nr != 4 {
		qh = EB
		goto cB
	}
	m.StepsLeft = b - 1
	Fn3567(m, gN)
	a = m.M
	b = m.StepsLeft
	Ns = 0
	Nt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qg+int32(uint32(gN)>>6)&16380-192)))))
	qh = base.B2i32(int32(uint32(Nt)>>(uint(int32(uint32(gN)>>3))%32))&1 == Ns)
cB:
	if qh != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = qf
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gM
	EC = qf
	qj = gM
lo:
	Nw = *(*int32)(unsafe.Add(a, uint32(EC)))
	if uint32(Nw) < 2 {
		goto cC
	}
	aq = *(*int32)(unsafe.Add(a, uint32(qj)))
	if aq == 0 {
		goto r
	}
	gO = aq & -1048576
	Nx = *(*int32)(unsafe.Add(a, uint32(gO)))
	if Nx != 0 {
		goto r
	}
	ED = *(*int32)(unsafe.Add(a, uint32(gO)+32))
	Ny = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ED)+8))))
	if Ny != 0 {
		goto lp
	}
	EE = gO - -64
	ND = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(EE+int32(uint32(aq)>>6)&16380-256)))))
	EF = int32(uint32(aq) >> 3)
	if int32(uint32(ND)>>(uint(EF)%32))&1 != 0 {
		goto r
	}
	EG = 1
	EH = EF&131071 + EG
	NE = 0
	NF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(EE+int32(uint32(EH)>>3)&32764-256)))))
	if int32(uint32(NF)>>(uint(EH)%32))&EG == NE {
		goto r
	}
	EI = 7
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(aq&-4096)+4)))
	EJ = *(*int32)(unsafe.Add(a, uint32(NG<<2)+uint32(_consts[441])))
	if uint32(EI) <= uint32(EJ) {
		goto lq
	}
	EK = EJ
lr:
	m.StepsLeft = b - 1
	Fn3593(m, aq|EK)
	a = m.M
	b = m.StepsLeft
r:
	NH = *(*int32)(unsafe.Add(a, uint32(qj)))
	da = l0
	gW = l1
	j = c
	aZ = NH
	qv = ao
	gX = d
	qw = bq
	gY = l
	gZ = n
	qx = br
	g0 = o
cD:
	if aZ == 0 {
		goto ls
	}
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if NV&128 != 0 {
		goto ac
	}
	Fa = -2
	Fb = int32(uint32(aZ) >> 3)
	NW = *(*int32)(unsafe.Add(a, uint32(aZ&-4096)+16))
	qy = Fb&511 + NW<<5
	Fc = 1
	g1 = int32(uint32(qy+Fc) >> 15)
	Fd = g1 * -1640531527
	if uint32(Fd) <= uint32(Fc) {
		goto lt
	}
	db = Fd & Fa
lu:
	bx = *(*int32)(unsafe.Add(a, uint32(da)+84))
	g2 = bx + 1864
	g3 = *(*int32)(unsafe.Add(a, uint32(bx)+1872))
	if g3 == 0 {
		goto lv
	}
	Hc = *(*int64)(unsafe.Add(a, uint32(g2)))
	Ff = base.I32_wrap_i64(Hc) & 255
	qz = int32(uint32(db) >> (uint(Ff) % 32))
	Fg = 2
	qA = g3 + qz<<(uint(Fg)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = qA
	Fh = 32 - Ff
	Fi = g3 + int32(1)<<(uint(Fh)%32)<<(uint(Fg)%32) + qz<<3
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Fi
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	if qB == 0 {
		goto lw
	}
	if qB&-2 != db {
		goto cE
	}
	NX = *(*int32)(unsafe.Add(a, uint32(Fi)))
	if NX != g1 {
		goto cE
	}
	PW = *(*int64)(unsafe.Add(a, uint32(j)+104))
	hz = PW
cF:
	qK = base.I32_wrap_i64(int64(uint64(hz) >> 32))
	qL = base.I32_wrap_i64(hz)
	if qL == 0 {
		goto lx
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(qK)))
	if uint32(N0) < 2 {
		qM = qK
		qN = qL
		goto aI
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	Ft = N1
ly:
	if Ft == 0 {
		qZ = da
		q0 = j
		goto af
	}
	Fu = -2
	g4 = int32(uint32(qy) >> 15)
	Fv = g4 * -1640531527
	if uint32(Fv) <= 1 {
		goto lz
	}
	de = Fv & Fu
lA:
	g5 = *(*int32)(unsafe.Add(a, uint32(bx)+1872))
	if g5 == 0 {
		goto lB
	}
	Hd = *(*int64)(unsafe.Add(a, uint32(g2)))
	Fx = base.I32_wrap_i64(Hd) & 255
	qO = int32(uint32(de) >> (uint(Fx) % 32))
	Fy = 2
	qP = g5 + qO<<(uint(Fy)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = qP
	Fz = 32 - Fx
	FA = g5 + int32(1)<<(uint(Fz)%32)<<(uint(Fy)%32) + qO<<3
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = FA
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	if qQ == 0 {
		goto lC
	}
	if qQ&-2 != de {
		goto cG
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(FA)))
	if N4 != g4 {
		goto cG
	}
	P3 = *(*int64)(unsafe.Add(a, uint32(j)+104))
	hC = P3
	goto ae
ko:
	gF = gA & -2
	goto T
kp:
	gC = Co
	goto kq
kr:
	Ct = int32(1) << (uint(Cs) % 32)
	goto ks
kt:
	if S != 0 {
		eJ = eH
		cP = gD
		goto U
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if oV&64 != 0 {
		goto lD
	}
	Cu = Mw
lE:
	oW = f
	oX = Cu
	Cv = e
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mx = int32(*(*uint16)(unsafe.Add(a, uint32(oX))))
	My = int32(*(*uint8)(unsafe.Add(a, uint32(oW))))
	if Mx != My {
		goto aF
	}
	Cw = 1
	Cx = Cv - Cw
	if Cx != 0 {
		oW = oW + Cw
		oX = oX + 2
		Cv = Cx
		goto lF
	}
	eJ = eH
	cP = gD
	goto U
lD:
	Cu = cN + 8
	goto lE
ku:
	Cy = cN + 8
	goto kv
kx:
	o1 = 1
	CC = Cz - o1
	if CC != 0 {
		oZ = oZ + o1
		o0 = o0 + o1
		Cz = CC
		goto kw
	}
	o2 = oY
	goto cn
kz:
	if S != 0 {
		pe = o3
		pf = eI
		goto cp
	}
	MB = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if o5&64 != 0 {
		goto lG
	}
	CL = MB
lH:
	o6 = f
	o7 = CL
	CM = e
lI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MC = int32(*(*uint16)(unsafe.Add(a, uint32(o7))))
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(o6))))
	if MC != MD {
		goto aG
	}
	CN = 1
	CO = CM - CN
	if CO != 0 {
		o6 = o6 + CN
		o7 = o7 + 2
		CM = CO
		goto lI
	}
	eJ = o4
	cP = eI
	goto U
lG:
	CL = cO + 8
	goto lH
kA:
	CP = cO + 8
	goto kB
kD:
	pb = 1
	CT = CQ - pb
	if CT != 0 {
		o9 = o9 + pb
		pa = pa + pb
		CQ = CT
		goto kC
	}
	pc = o8
	goto co
kE:
	MI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gE+int32(uint32(ap)>>6)&16380-192)))))
	if int32(uint32(MI)>>(uint(int32(uint32(ap)>>3))%32))&1 != 0 {
		goto q
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(CZ)+4))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(ap&-4096)+4)))
	ML = *(*int32)(unsafe.Add(a, uint32(MK<<2)+uint32(_consts[441])))
	m.StepsLeft = b - 1
	Fn3508(m, MJ, ap, ML)
	a = m.M
	b = m.StepsLeft
	goto q
kF:
	C6 = C4
	goto kG
k8:
	T = -2
	goto k9
cC:
	gP = c + 360
	EL = 0
	*(*int32)(unsafe.Add(a, uint32(gP))) = l0
	NI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(gP)+4)) = NI
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = EL
	EM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	NJ = *(*int32)(unsafe.Add(a, uint32(EM)+944))
	if NJ == EL {
		goto lJ
	}
	NK = *(*int32)(unsafe.Add(a, uint32(EM)+940))
	NL = *(*int32)(unsafe.Add(a, uint32(NK)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = NL
	m.StepsLeft = b - 1
	U = Fn5983(m, l0, f, e, ao)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto lK
	}
	if le == 0 {
		goto lL
	}
	ae = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(bv-11) < 4294967286 {
		ar = ae
		goto g
	}
	NN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	EQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if EQ&64 != 0 {
		goto lM
	}
	af = NN
lN:
	if EQ&1024 != 0 {
		goto lO
	}
	NR = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	EY = NR - 48
	if 9 < uint32(EY&65535) {
		ar = ae
		goto g
	}
	gS = EY & 255
	if gS == 0 {
		goto lP
	}
	if uint32(bv) < 2 {
		bw = gS
		goto s
	}
	EZ = af + bv<<1
	E0 = int32(*(*uint16)(unsafe.Add(a, uint32(af)+2)))
	if 9 < uint32((E0-48)&65535) {
		goto lQ
	}
	gT = gS
	c9 = af + 4
	E1 = E0
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = E1 & 15
	qr = qq + gT*10
	if uint32(EZ) <= uint32(c9) {
		gU = qr
		qs = c9
		gV = gT
		qt = qq
		goto cH
	}
	E2 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if uint32((E2-48)&65535) <= 9 {
		gT = qr
		c9 = c9 + 2
		E1 = E2
		goto lR
	}
	gU = qr
	qs = c9
	gV = gT
	qt = qq
cH:
	if qs != EZ {
		ar = ae
		goto g
	}
	if uint32(gV) < 429496729 {
		bw = gU
		goto s
	}
	if base.B2i32(gV == 429496729)&base.B2i32(uint32(qt) < 5) == 0 {
		ar = ae
		goto g
	}
	bw = gU
s:
	*(*int32)(unsafe.Add(a, uint32(c+352))) = bw
	ar = 1
g:
	if ar == 0 {
		goto A
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	E4 = *(*int32)(unsafe.Add(a, uint32(U)))
	E5 = E4 | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U))), uint32(E5))
	if E4&2048|base.B2i32(65535 < uint32(E3)) != 0 {
		goto A
	}
	NS = E3<<16 | E5 | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U))), uint32(NS))
A:
	E6 = *(*int32)(unsafe.Add(a, uint32(gP)))
	qu = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	*(*int32)(unsafe.Add(a, uint32(E6)+88)) = qu
	if qu != 0 {
		goto lS
	}
	E7 = 0
lT:
	*(*int32)(unsafe.Add(a, uint32(E6)+84)) = E7
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = U
	if U != 0 {
		goto lU
	}
lV:
	da = l0
	gW = l1
	j = c
	aZ = 0
	qv = ao
	gX = d
	qw = bq
	gY = l
	gZ = n
	qx = br
	g0 = o
	goto cD
cI:
	if qi == 0 {
		goto cC
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	EC = Nv
	qj = qi
	goto lo
la:
	pg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if pg != 0 {
		goto lW
	}
	DC = C8
	pA = 0
lX:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = DC
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = pA
	qi = pA
	goto cI
lW:
	G9 = *(*int64)(unsafe.Add(a, uint32(ad)))
	C9 = base.I32_wrap_i64(G9) & 255
	Da = int32(uint32(T) >> (uint(C9) % 32))
	Db = 2
	gG = pg + Da<<(uint(Db)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = gG
	Dc = 32 - C9
	Dd = gG + int32(1)<<(uint(Dc)%32)<<(uint(Db)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = Dd
	ph = *(*int32)(unsafe.Add(a, uint32(gG)))
	if ph == 0 {
		goto lY
	}
	if ph&-2 != T {
		goto X
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Dd)))
	MQ = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if MQ != e {
		goto X
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if pi&1024 == 0 {
		goto lZ
	}
	MU = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if pi&64 != 0 {
		goto l0
	}
	Di = MU
l1:
	pl = 0
	if e == pl {
		pp = pl
		goto cJ
	}
	pm = Di
	pn = f
	Dj = e
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(pm))))
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(pn))))
	if Dk == Dl {
		goto l3
	}
	pp = Dk - Dl
cJ:
	if pp != 0 {
		goto X
	}
cK:
	PH = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hu = PH
cL:
	DC = base.I32_wrap_i64(int64(uint64(hu) >> 32))
	pA = base.I32_wrap_i64(hu)
	goto lX
lY:
	PG = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hu = PG
	goto cL
X:
	pq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(pq)
	Dn = -1
	eL = pq
	eM = gG
	cR = pg
	eN = Da
	cS = ph
	eO = pq
	dt = G9
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Do = c + 352
	if eO != 0 {
		pr = Do
		aW = cR
		bI = dt
		cT = 1
		goto cM
	}
	if cS == 1 {
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = cS | 1
	PJ = *(*int64)(unsafe.Add(a, uint32(ad)))
	MV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	pr = c + 360
	aW = MV
	bI = PJ
	cT = 0
cM:
	Dp = 1
	eP = eL + Dp
	eQ = (eN + eP) & int32(int64(Dn<<(uint(Dc)%32))^int64(Dn))
	bs = aW + eQ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bs
	if aW != 0 {
		goto l5
	}
	Dq = 0
l6:
	Dr = bs + Dq<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = Dr
	cU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if cU == 0 {
		gH = pr
		goto aJ
	}
	if cU&-2 != T {
		eL = eP
		eM = bs
		cR = aW
		eN = eQ
		cS = cU
		eO = cT
		dt = bI
		goto Y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Dr)))
	MW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if MW != e {
		eL = eP
		eM = bs
		cR = aW
		eN = eQ
		cS = cU
		eO = cT
		dt = bI
		goto Y
	}
	ps = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ps&1024 == 0 {
		goto l7
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if ps&64 != 0 {
		goto l8
	}
	Dx = M0
l9:
	pv = 0
	if e == pv {
		pz = pv
		goto cN
	}
	pw = Dx
	px = f
	Dy = e
ma:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(pw))))
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(px))))
	if Dz == DA {
		goto mb
	}
	pz = Dz - DA
cN:
	if pz != 0 {
		eL = eP
		eM = bs
		cR = aW
		eN = eQ
		cS = cU
		eO = cT
		dt = bI
		goto Y
	}
	gH = c + 360
aJ:
	PK = *(*int64)(unsafe.Add(a, uint32(gH)))
	hu = PK
	goto cL
lZ:
	if S != 0 {
		goto cK
	}
	MR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if pi&64 != 0 {
		goto mc
	}
	De = MR
md:
	pj = f
	pk = De
	Df = e
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MS = int32(*(*uint16)(unsafe.Add(a, uint32(pk))))
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(pj))))
	if MS != MT {
		goto X
	}
	Dg = 1
	Dh = Df - Dg
	if Dh != 0 {
		pj = pj + Dg
		pk = pk + 2
		Df = Dh
		goto me
	}
	goto cK
mc:
	De = cQ + 8
	goto md
l0:
	Di = cQ + 8
	goto l1
l3:
	po = 1
	Dm = Dj - po
	if Dm != 0 {
		pm = pm + po
		pn = pn + po
		Dj = Dm
		goto l2
	}
	pp = pl
	goto cJ
l4:
	PI = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = PI
	pr = Do
	aW = cR
	bI = dt
	cT = 1
	goto cM
l5:
	Dq = Dp << (uint(32-base.I32_wrap_i64(bI)&255) % 32)
	goto l6
l7:
	Ds = c + 360
	if S != 0 {
		gH = Ds
		goto aJ
	}
	MX = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if ps&64 != 0 {
		goto mf
	}
	Dt = MX
mg:
	pt = f
	pu = Dt
	Du = e
mh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MY = int32(*(*uint16)(unsafe.Add(a, uint32(pu))))
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(pt))))
	if MY != MZ {
		eL = eP
		eM = bs
		cR = aW
		eN = eQ
		cS = cU
		eO = cT
		dt = bI
		goto Y
	}
	Dv = 1
	Dw = Du - Dv
	if Dw != 0 {
		pt = pt + Dv
		pu = pu + 2
		Du = Dw
		goto mh
	}
	gH = Ds
	goto aJ
mf:
	Dt = cV + 8
	goto mg
l8:
	Dx = cV + 8
	goto l9
mb:
	py = 1
	DB = Dy - py
	if DB != 0 {
		pw = pw + py
		px = px + py
		Dy = DB
		goto ma
	}
	pz = pv
	goto cN
z:
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	qi = Nu
	goto cI
lb:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	goto cx
lc:
	PL = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hv = PL
	goto cw
V:
	pL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(pL)
	DR = -1
	eR = pL
	eS = gI
	cX = pB
	eT = DE
	cY = pC
	eU = pL
	du = Ha
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DS = c + 352
	if eU != 0 {
		pM = DS
		aX = cX
		bJ = du
		cZ = 1
		goto cO
	}
	if cY == 1 {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = cY | 1
	PO = *(*int64)(unsafe.Add(a, uint32(eK)))
	M6 = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	pM = c + 360
	aX = M6
	bJ = PO
	cZ = 0
cO:
	DT = 1
	eV = eR + DT
	eW = (eT + eV) & int32(int64(DR<<(uint(DG)%32))^int64(DR))
	bt = aX + eW<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bt
	if aX != 0 {
		goto mj
	}
	DU = 0
mk:
	DV = bt + DU<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = DV
	c0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if c0 == 0 {
		gJ = pM
		goto aK
	}
	if c0&-2 != T {
		eR = eV
		eS = bt
		cX = aX
		eT = eW
		cY = c0
		eU = cZ
		du = bJ
		goto Z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(DV)))
	M7 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if M7 != e {
		eR = eV
		eS = bt
		cX = aX
		eT = eW
		cY = c0
		eU = cZ
		du = bJ
		goto Z
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c1)))
	if pN&1024 == 0 {
		goto ml
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if pN&64 != 0 {
		goto mm
	}
	D1 = Nb
mn:
	pQ = 0
	if e == pQ {
		pU = pQ
		goto cP
	}
	pR = D1
	pS = f
	D2 = e
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(pR))))
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(pS))))
	if D3 == D4 {
		goto mp
	}
	pU = D3 - D4
cP:
	if pU != 0 {
		eR = eV
		eS = bt
		cX = aX
		eT = eW
		cY = c0
		eU = cZ
		du = bJ
		goto Z
	}
	gJ = c + 360
aK:
	PP = *(*int64)(unsafe.Add(a, uint32(gJ)))
	hv = PP
	goto cw
ld:
	if S != 0 {
		goto cv
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if pD&64 != 0 {
		goto mq
	}
	DI = M2
mr:
	pE = f
	pF = DI
	DJ = e
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M3 = int32(*(*uint16)(unsafe.Add(a, uint32(pF))))
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	if M3 != M4 {
		goto V
	}
	DK = 1
	DL = DJ - DK
	if DL != 0 {
		pE = pE + DK
		pF = pF + 2
		DJ = DL
		goto ms
	}
	goto cv
mq:
	DI = cW + 8
	goto mr
le:
	DM = cW + 8
	goto lf
lh:
	pJ = 1
	DQ = DN - pJ
	if DQ != 0 {
		pH = pH + pJ
		pI = pI + pJ
		DN = DQ
		goto lg
	}
	pK = pG
	goto cu
mi:
	PN = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = PN
	pM = DS
	aX = cX
	bJ = du
	cZ = 1
	goto cO
mj:
	DU = DT << (uint(32-base.I32_wrap_i64(bJ)&255) % 32)
	goto mk
ml:
	DW = c + 360
	if S != 0 {
		gJ = DW
		goto aK
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if pN&64 != 0 {
		goto mt
	}
	DX = M8
mu:
	pO = f
	pP = DX
	DY = e
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M9 = int32(*(*uint16)(unsafe.Add(a, uint32(pP))))
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(pO))))
	if M9 != Na {
		eR = eV
		eS = bt
		cX = aX
		eT = eW
		cY = c0
		eU = cZ
		du = bJ
		goto Z
	}
	DZ = 1
	D0 = DY - DZ
	if D0 != 0 {
		pO = pO + DZ
		pP = pP + 2
		DY = D0
		goto mv
	}
	gJ = DW
	goto aK
mt:
	DX = c1 + 8
	goto mu
mm:
	D1 = c1 + 8
	goto mn
mp:
	pT = 1
	D5 = D2 - pT
	if D5 != 0 {
		pR = pR + pT
		pS = pS + pT
		D2 = D5
		goto mo
	}
	pU = pQ
	goto cP
li:
	PQ = *(*int64)(unsafe.Add(a, uint32(c)+360))
	hw = PQ
	goto cA
W:
	p5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(p5)
	Em = -1
	eX = p5
	eY = gK
	c3 = pV
	eZ = D9
	c4 = pW
	e0 = p5
	dv = Hb
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	En = c + 352
	if e0 != 0 {
		p6 = En
		aY = c3
		bK = dv
		c5 = 1
		goto cQ
	}
	if c4 == 1 {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = c4 | 1
	PT = *(*int64)(unsafe.Add(a, uint32(ad)))
	Ni = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	p6 = c + 360
	aY = Ni
	bK = PT
	c5 = 0
cQ:
	Eo = 1
	e1 = eX + Eo
	e2 = (eZ + e1) & int32(int64(Em<<(uint(Eb)%32))^int64(Em))
	bu = aY + e2<<2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bu
	if aY != 0 {
		goto mx
	}
	Ep = 0
my:
	Eq = bu + Ep<<2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = Eq
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if c6 == 0 {
		gL = p6
		goto aL
	}
	if c6&-2 != T {
		eX = e1
		eY = bu
		c3 = aY
		eZ = e2
		c4 = c6
		e0 = c5
		dv = bK
		goto aa
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Eq)))
	Nj = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if Nj != e {
		eX = e1
		eY = bu
		c3 = aY
		eZ = e2
		c4 = c6
		e0 = c5
		dv = bK
		goto aa
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if p7&1024 == 0 {
		goto mz
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if p7&64 != 0 {
		goto mA
	}
	Ew = Nn
mB:
	qa = 0
	if e == qa {
		qe = qa
		goto cR
	}
	qb = Ew
	qc = f
	Ex = e
mC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(qb))))
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(qc))))
	if Ey == Ez {
		goto mD
	}
	qe = Ey - Ez
cR:
	if qe != 0 {
		eX = e1
		eY = bu
		c3 = aY
		eZ = e2
		c4 = c6
		e0 = c5
		dv = bK
		goto aa
	}
	gL = c + 360
aL:
	PU = *(*int64)(unsafe.Add(a, uint32(gL)))
	hw = PU
	goto cA
lj:
	if S != 0 {
		goto cz
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if pX&64 != 0 {
		goto mE
	}
	Ed = Ne
mF:
	pY = f
	pZ = Ed
	Ee = e
mG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nf = int32(*(*uint16)(unsafe.Add(a, uint32(pZ))))
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(pY))))
	if Nf != Ng {
		goto W
	}
	Ef = 1
	Eg = Ee - Ef
	if Eg != 0 {
		pY = pY + Ef
		pZ = pZ + 2
		Ee = Eg
		goto mG
	}
	goto cz
mE:
	Ed = c2 + 8
	goto mF
lk:
	Eh = c2 + 8
	goto ll
ln:
	p3 = 1
	El = Ei - p3
	if El != 0 {
		p1 = p1 + p3
		p2 = p2 + p3
		Ei = El
		goto lm
	}
	p4 = p0
	goto cy
mw:
	PS = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = PS
	p6 = En
	aY = c3
	bK = dv
	c5 = 1
	goto cQ
mx:
	Ep = Eo << (uint(32-base.I32_wrap_i64(bK)&255) % 32)
	goto my
mz:
	Er = c + 360
	if S != 0 {
		gL = Er
		goto aL
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if p7&64 != 0 {
		goto mH
	}
	Es = Nk
mI:
	p8 = f
	p9 = Es
	Et = e
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nl = int32(*(*uint16)(unsafe.Add(a, uint32(p9))))
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(p8))))
	if Nl != Nm {
		eX = e1
		eY = bu
		c3 = aY
		eZ = e2
		c4 = c6
		e0 = c5
		dv = bK
		goto aa
	}
	Eu = 1
	Ev = Et - Eu
	if Ev != 0 {
		p8 = p8 + Eu
		p9 = p9 + 2
		Et = Ev
		goto mJ
	}
	gL = Er
	goto aL
mH:
	Es = c7 + 8
	goto mI
mA:
	Ew = c7 + 8
	goto mB
mD:
	qd = 1
	EA = Ex - qd
	if EA != 0 {
		qb = qb + qd
		qc = qc + qd
		Ex = EA
		goto mC
	}
	qe = qa
	goto cR
lp:
	Nz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gO+int32(uint32(aq)>>6)&16380-192)))))
	if int32(uint32(Nz)>>(uint(int32(uint32(aq)>>3))%32))&1 != 0 {
		goto r
	}
	NA = *(*int32)(unsafe.Add(a, uint32(ED)+4))
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(aq&-4096)+4)))
	NC = *(*int32)(unsafe.Add(a, uint32(NB<<2)+uint32(_consts[441])))
	m.StepsLeft = b - 1
	Fn3508(m, NA, aq, NC)
	a = m.M
	b = m.StepsLeft
	goto r
lq:
	EK = EI
	goto lr
lJ:
	EN = 0
	m.StepsLeft = b - 1
	Fn10874(m, EN, EN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto A
lL:
	EO = *(*int32)(unsafe.Add(a, uint32(U)))
	EP = EO | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U))), uint32(EP))
	if EO&2048 != 0 {
		goto A
	}
	NM = ld<<16 | EP | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U))), uint32(NM))
	goto A
lM:
	af = U + 8
	goto lN
lP:
	if bv != 1 {
		ar = ae
		goto g
	}
	bw = 0
	goto s
mK:
	if bv == 1 {
		bw = 0
		goto s
	}
	ar = ae
	goto g
lO:
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ER = NO - 48
	ES = ER & 255
	if 9 < uint32(ES) {
		ar = ae
		goto g
	}
	if ES == 0 {
		goto mK
	}
	qk = ER & 255
	if uint32(bv) < 2 {
		bw = qk
		goto s
	}
	ET = af + bv
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	EU = NP - 48
	if 9 < uint32(EU&255) {
		goto mL
	}
	gQ = qk
	c8 = af + 2
	EV = EU
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ql = EV & 255
	qm = ql + gQ*10
	if uint32(ET) <= uint32(c8) {
		qn = qm
		qo = c8
		gR = gQ
		qp = ql
		goto cS
	}
	NQ = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	EW = NQ - 48
	if uint32(EW&255) <= 9 {
		gQ = qm
		c8 = c8 + 1
		EV = EW
		goto mM
	}
	qn = qm
	qo = c8
	gR = gQ
	qp = ql
cS:
	if qo != ET {
		ar = ae
		goto g
	}
	EX = 429496729
	if base.B2i32(gR == EX)&base.B2i32(uint32(qp) < 5)|base.B2i32(uint32(gR) < uint32(EX)) != 0 {
		bw = qn
		goto s
	}
	ar = ae
	goto g
mL:
	qn = qk
	qo = af + 1
	gR = 0
	qp = ae
	goto cS
lQ:
	gU = gS
	qs = af + 2
	gV = 0
	qt = ae
	goto cH
lS:
	NT = *(*int32)(unsafe.Add(a, uint32(qu)+4))
	E7 = NT
	goto lT
lU:
	E8 = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if E8 != 0 {
		goto mN
	}
	E9 = ad
mO:
	m.StepsLeft = b - 1
	NU = Fn6719(m, E9, c+104, c+352)
	a = m.M
	b = m.StepsLeft
	if NU != 0 {
		da = l0
		gW = l1
		j = c
		aZ = U
		qv = ao
		gX = d
		qw = bq
		gY = l
		gZ = n
		qx = br
		g0 = o
		goto cD
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto lV
mN:
	E9 = E8
	goto mO
ls:
	I = j
	J = 0
	goto b
lt:
	db = Fa
	goto lu
aI:
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = qM
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = qN
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = db
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = db
	P1 = *(*int64)(unsafe.Add(a, uint32(j)+104))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = P1
	N2 = m.G0
	dd = N2 - 16
	m.G0 = dd
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = g1
	m.StepsLeft = b - 1
	e3 = Fn1063(m, 1, 4096)
	a = m.M
	b = m.StepsLeft
	if e3 != 0 {
		goto mP
	}
mQ:
	Fs = 0
mR:
	m.G0 = dd + 16
	Ft = Fs
	goto ly
lv:
	Fe = 0
	qM = Fe
	qN = Fe
	goto aI
lw:
	PV = *(*int64)(unsafe.Add(a, uint32(j)+104))
	hz = PV
	goto cF
cE:
	Fj = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+360)) = uint8(Fj)
	Fk = -1
	PX = *(*int64)(unsafe.Add(a, uint32(j)+360))
	Fl = qz
	qC = g3
	Fm = qA
	qD = 1
	Fn = Fj
	qE = qB
	rN = Hc
	rO = PX
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fo = j + 360
	if Fn != 0 {
		dc = qC
		qF = Fo
		hx = rN
		hy = rO
		qG = 1
		goto cT
	}
	if qE == 1 {
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(Fm))) = qE | 1
	PZ = *(*int64)(unsafe.Add(a, uint32(bx)+1864))
	NY = *(*int32)(unsafe.Add(a, uint32(bx)+1872))
	dc = NY
	qF = j + 104
	hx = PZ
	hy = rO
	qG = 0
cT:
	qH = (Fl + qD) & int32(int64(Fk<<(uint(Fh)%32))^int64(Fk))
	qI = dc + qH<<2
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = qI
	if dc != 0 {
		goto mU
	}
	Fp = 0
mV:
	Fq = dc + Fp<<2 + qH<<3
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = Fq
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	if qJ != 0 {
		goto mW
	}
	Fr = qF
mX:
	*(*int64)(unsafe.Add(a, uint32(j)+360)) = hy
	P0 = *(*int64)(unsafe.Add(a, uint32(Fr)))
	hz = P0
	goto cF
mT:
	PY = *(*int64)(unsafe.Add(a, uint32(j)+104))
	dc = qC
	qF = Fo
	hx = rN
	hy = PY
	qG = 1
	goto cT
mU:
	Fp = int32(1) << (uint(32-base.I32_wrap_i64(hx)&255) % 32)
	goto mV
cU:
	Fl = qH
	qC = dc
	Fm = qI
	qD = qD + 1
	Fn = qG
	qE = qJ
	rN = hx
	rO = hy
	goto mS
mW:
	if qJ&-2 != db {
		goto cU
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(Fq)))
	if NZ != g1 {
		goto cU
	}
	Fr = j + 104
	goto mX
lx:
	qM = qK
	qN = 0
	goto aI
mP:
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = e3
	m.StepsLeft = b - 1
	N3 = Fn2607(m, g2, j+56, dd+12, dd+8)
	a = m.M
	b = m.StepsLeft
	if N3 == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, e3)
		a = m.M
		b = m.StepsLeft
		goto mQ
	}
	base.MemoryFill(m, e3, int32(0), int32(4096))
	Fs = e3
	goto mR
lz:
	de = Fu
	goto lA
lB:
	Fw = 0
	q3 = Fw
	q4 = Fw
	goto ad
lC:
	P2 = *(*int64)(unsafe.Add(a, uint32(j)+104))
	hC = P2
	goto ae
cG:
	FB = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+360)) = uint8(FB)
	FC = -1
	P4 = *(*int64)(unsafe.Add(a, uint32(j)+360))
	FD = qO
	qR = g5
	FE = qP
	qS = 1
	FF = FB
	qT = qQ
	rP = Hd
	rQ = P4
mY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FG = j + 360
	if FF != 0 {
		df = qR
		qU = FG
		hA = rP
		hB = rQ
		qV = 1
		goto cV
	}
	if qT == 1 {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(FE))) = qT | 1
	P6 = *(*int64)(unsafe.Add(a, uint32(bx)+1864))
	N5 = *(*int32)(unsafe.Add(a, uint32(bx)+1872))
	df = N5
	qU = j + 104
	hA = P6
	hB = rQ
	qV = 0
cV:
	qW = (FD + qS) & int32(int64(FC<<(uint(Fz)%32))^int64(FC))
	qX = df + qW<<2
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = qX
	if df != 0 {
		goto m0
	}
	FH = 0
m1:
	FI = df + FH<<2 + qW<<3
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = FI
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	if qY != 0 {
		goto m2
	}
	FJ = qU
m3:
	*(*int64)(unsafe.Add(a, uint32(j)+360)) = hB
	P7 = *(*int64)(unsafe.Add(a, uint32(FJ)))
	hC = P7
	goto ae
mZ:
	P5 = *(*int64)(unsafe.Add(a, uint32(j)+104))
	df = qR
	qU = FG
	hA = rP
	hB = P5
	qV = 1
	goto cV
m0:
	FH = int32(1) << (uint(32-base.I32_wrap_i64(hA)&255) % 32)
	goto m1
cW:
	FD = qW
	qR = df
	FE = qX
	qS = qS + 1
	FF = qV
	qT = qY
	rP = hA
	rQ = hB
	goto mY
m2:
	if qY&-2 != de {
		goto cW
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(FI)))
	if N6 != g4 {
		goto cW
	}
	FJ = j + 104
	goto m3
dF:
	q3 = q1
	q4 = 0
	goto ad
dC:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = e4
	m.StepsLeft = b - 1
	Oa = Fn2607(m, g2, j+40, dg+12, dg+8)
	a = m.M
	b = m.StepsLeft
	if Oa == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, e4)
		a = m.M
		b = m.StepsLeft
		goto dD
	}
	base.MemoryFill(m, e4, int32(0), int32(4096))
	FK = e4
	goto dE
dp:
	q6 = y + 24000
	FM = u * -1640531527
	FN = int32(uint32(FM) >> 27)
	FO = FN & 30
	FP = q6 + FO<<2
	di = *(*int32)(unsafe.Add(a, uint32(FP)))
	if di == 0 {
		goto m4
	}
	FQ = 2
	Og = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if Og != r {
		rc = FQ
		goto cX
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(di)+8))
	Oi = *(*int32)(unsafe.Add(a, uint32(di)))
	if Oi&64 != 0 {
		goto m5
	}
	FR = Oh
m6:
	q7 = 0
	if r == q7 {
		rb = q7
		goto cY
	}
	q8 = s
	q9 = FR
	FS = r
m7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(q8))))
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	if FT == FU {
		goto m8
	}
	rb = FT - FU
cY:
	if rb == 0 {
		ri = FP
		goto cZ
	}
	rc = FQ
cX:
	FW = q6 + (FN<<2 | 4)
	fd = *(*int32)(unsafe.Add(a, uint32(FW)))
	if fd != 0 {
		goto m9
	}
	F3 = 1
na:
	F4 = 2
	ri = q6 + F3<<(uint(F4)%32) + FO<<(uint(F4)%32)
cZ:
	*(*int32)(unsafe.Add(a, uint32(ri))) = k
	goto dq
m4:
	rc = 0
	goto cX
m5:
	FR = di + 8
	goto m6
m8:
	ra = 1
	FV = FS - ra
	if FV != 0 {
		q8 = q8 + ra
		q9 = q9 + ra
		FS = FV
		goto m7
	}
	rb = q7
	goto cY
m9:
	Oj = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if r == Oj {
		goto nb
	}
nc:
	if di != 0 {
		goto nd
	}
	F2 = rc
ne:
	F3 = F2
	goto na
nb:
	Ok = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	Ol = *(*int32)(unsafe.Add(a, uint32(fd)))
	if Ol&64 != 0 {
		goto nf
	}
	FX = Ok
ng:
	rd = 0
	if r == rd {
		rh = rd
		goto c0
	}
	re = s
	rf = FX
	FY = r
nh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(re))))
	F0 = int32(*(*uint8)(unsafe.Add(a, uint32(rf))))
	if FZ == F0 {
		goto ni
	}
	rh = FZ - F0
c0:
	if rh == 0 {
		ri = FW
		goto cZ
	}
	goto nc
nf:
	FX = fd + 8
	goto ng
ni:
	rg = 1
	F1 = FY - rg
	if F1 != 0 {
		re = re + rg
		rf = rf + rg
		FY = F1
		goto nh
	}
	rh = rd
	goto c0
nd:
	F2 = FM & 1
	goto ne
dr:
	rk = fe
	goto ds
dt:
	F7 = 2
	if uint32(F5) < uint32(int32(uint32(rk)>>(uint(F7)%32))) {
		goto nj
	}
	as = fe
nk:
	if 1073741824 < uint32(as) {
		I = q
		J = k
		goto b
	}
	Hf = base.I64_extend_i32_u(as) * 12
	if base.I32_wrap_i64(int64(uint64(Hf)>>32)) != 0 {
		I = q
		J = k
		goto b
	}
	m.StepsLeft = b - 1
	ff = Fn1061(m, base.I32_wrap_i64(Hf))
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		I = q
		J = k
		goto b
	}
	if as == 0 {
		goto c1
	}
	F8 = as & 7
	F9 = ff + as<<2
	if uint32(as) < 8 {
		goto nl
	}
	Ga = as & 2147483640
	at = F9
	au = ff
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = a0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = a4
	*(*int32)(unsafe.Add(a, uint32(au+4))) = a0
	rl = 8
	*(*int64)(unsafe.Add(a, uint32(at+rl))) = a4
	*(*int32)(unsafe.Add(a, uint32(au+rl))) = a0
	Gb = 16
	*(*int64)(unsafe.Add(a, uint32(at+Gb))) = a4
	*(*int32)(unsafe.Add(a, uint32(au+12))) = a0
	Gc = 24
	*(*int64)(unsafe.Add(a, uint32(at+Gc))) = a4
	*(*int32)(unsafe.Add(a, uint32(au+Gb))) = a0
	Gd = 32
	*(*int64)(unsafe.Add(a, uint32(at+Gd))) = a4
	*(*int32)(unsafe.Add(a, uint32(au+20))) = a0
	*(*int64)(unsafe.Add(a, uint32(at+40))) = a4
	*(*int32)(unsafe.Add(a, uint32(au+Gc))) = a0
	*(*int64)(unsafe.Add(a, uint32(at+48))) = a4
	*(*int32)(unsafe.Add(a, uint32(au+28))) = a0
	*(*int64)(unsafe.Add(a, uint32(at+56))) = a4
	Ge = au + Gd
	Gf = at - -64
	Gg = Ga - rl
	if Gg != 0 {
		Ga = Gg
		at = Gf
		au = Ge
		goto nm
	}
	if F8 == 0 {
		goto c1
	}
	Gh = Gf
	Gi = Ge
nn:
	rm = Gh
	rn = Gi
	Gj = F8
no:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(rn))) = 0
	*(*int64)(unsafe.Add(a, uint32(rm))) = 0
	Gk = Gj - 1
	if Gk != 0 {
		rm = rm + 8
		rn = rn + 4
		Gj = Gk
		goto no
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39]))) = ff
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38]))) = 0
	if uint32(as) < 2 {
		goto np
	}
	Gl = base.I32_clz(as - 1)
nq:
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))) = base.I64_extend_i32_u(Gl) | He&-256 + 256
	if dj != 0 {
		goto nr
	}
ns:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))))
	GE = 32 - GD
	Op = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	GF = GE
	g7 = Op
	GG = GD
	GH = int32(1) << (uint(GE) % 32)
	goto du
nj:
	as = F7 << (uint(rj) % 32)
	goto nk
nl:
	Gh = F9
	Gi = ff
	goto nn
np:
	Gl = 32
	goto nq
nr:
	g6 = dj
	Gm = 0
	ro = dj + fe<<2
nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 2 <= uint32(Gn) {
		goto nu
	}
nv:
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	GC = Gm + 1
	if fe != GC {
		g6 = g6 + 4
		Gm = GC
		ro = ro + 8
		goto nt
	}
	goto ns
nu:
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))))
	Gp = 32 - Go
	rp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	Gq = Gn & -2
	rq = int32(uint32(Gq) >> (uint(Go) % 32))
	Gr = 2
	rr = rp + rq<<(uint(Gr)%32)
	Gs = *(*int32)(unsafe.Add(a, uint32(rr)))
	if uint32(Gs) < uint32(Gr) {
		goto nw
	}
	Gu = -1
	Gv = Gs
	rs = 1
	Gw = rq
	Gx = rr
nx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = 1
	*(*int32)(unsafe.Add(a, uint32(Gx))) = Gv | rt
	Gy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	ru = (rs + Gw) & int32(int64(Gu<<(uint(Gp)%32))^int64(Gu))
	rv = Gy + ru<<2
	Gz = *(*int32)(unsafe.Add(a, uint32(rv)))
	if uint32(rt) < uint32(Gz) {
		Gv = Gz
		rs = rs + rt
		Gw = ru
		Gx = rv
		goto nx
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))))
	GA = rv
	GB = Gy + int32(1)<<(uint(32-Oo)%32)<<2 + ru<<3
ny:
	*(*int32)(unsafe.Add(a, uint32(GA))) = Gq
	Qe = *(*int64)(unsafe.Add(a, uint32(ro)))
	*(*int64)(unsafe.Add(a, uint32(GB))) = Qe
	goto nv
nw:
	if rp != 0 {
		goto nz
	}
	Gt = 0
nA:
	GA = rr
	GB = rp + Gt<<2 + rq<<3
	goto ny
nz:
	Gt = int32(1) << (uint(Gp) % 32)
	goto nA
dv:
	g8 = GI
	goto dw
dx:
	if g7 != 0 {
		goto nB
	}
	GL = 0
nC:
	GR = ry
	GS = rx
	rE = g7 + GL<<2 + rw<<3
	goto dz
nB:
	GL = GH
	goto nC
dA:
	Or = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	GT = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38]))) = Or - GT
	GU = g8 | GT
	goto dB
}
func Fn10315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, oR, d, an, n, o, at, X, fM, oS, oT, oU, ai, fN, oV, B int32
	var oW, fO, fP, de, df, fQ, fR, oX, oY, fS, fT, dg, dh, oZ, o0, o1 int32
	var o2, fU, fV, o3, aE, di, dj, fW, fX, p, fY, o4, aM, dk, bP, dl int32
	var dm, fZ, f0, o5, bQ, f1, o6, o7, f2, f3, bR, o8, f4, o9, f5, f6 int32
	var pa, pb, pc, pd, pe, au, dn, f7, f8, do, f9, ga, pf, dp, gb, pg int32
	var dq, gc, ph, gd, pi, ge, dr, gf, ds, gg, pj, dt, gh, gi, gj, pk int32
	var pl, pm, pn, po, du, pp, dv, gk, gl, dw, gm, gn, gp, gq, pq, pr int32
	var ps, dx, aj, c, k, l, h, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var Y, z, Z, aa, r, pt, ao, dy, gA, gB, gC, pu, pv, pw, gD, px int32
	var gE, py, gF, pz, pA, pB, pC, gG, pD, gH, pE, gI, pF, pG, gJ, pH int32
	var gK, pI, gL, aN, dz, dA, pJ, pK, pL, gM, gN, pM, bS, pN, gO, pO int32
	var gP, pP, gQ, bg, g, C, D, aO, pQ, pR, pS, gR, pT, gS, pU, gT int32
	var dB, gU, gV, pV, pW, pX, pY, pZ, p0, gW, p1, gX, p2, gY, dC, gZ int32
	var g0, p3, p4, p5, p6, p7, p8, g1, p9, g2, qa, g3, dD, g4, g5, qb int32
	var qc, qd, qe, qf, qg, g6, qh, g7, qi, g8, dE, g9, ha, qj, qk, ql int32
	var qm, qn, hb, qo, hc, qp, hd, dF, he, hf, qq, qr, qs, qt, qu, qv int32
	var bT, bU, bV, bW, bX, hg, bY, hh, hi, bZ, b0, hj, qw, qx, qy, bh int32
	var b1, b2, hk, hl, e, j, ab, A, ac, ad, qz, qA, qB, qC, qD, qE int32
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, b3, ak, hm, qR int32
	var hn, av, ho, hp, hq, qS, dG, hr, hs, dH, ht, qT, dI, qU, hu, qV int32
	var hv, hw, hx, hy, qW, dJ, hz, hA, dK, hB, qX, dL, hC, qY, ap, dM int32
	var qZ, J, b4, q0, f, q1, q2, q3, q4, hD, hE, q5, q6, q7, q8, q9 int32
	var dN, dO, ra, hF, rb, hG, rc, hH, rd, hI, re, rf, dP, dQ, rg, hJ int32
	var rh, hK, ri, hL, rj, hM, rk, rl, s, rm, rn, ro, rp, t, rq, rr int32
	var aP, rs, E, rt, hN, hO, aA, b5, dR, hP, hQ, ru, hR, hS, rv, dS int32
	var dT, rw, hT, rx, ry, hU, hV, dU, rz, rA, rB, rC, hW, aF, aQ, rD int32
	var F, rE, hX, hY, aB, b6, dV, hZ, h0, rF, h1, h2, rG, dW, dX, rH int32
	var h3, rI, rJ, h4, h5, dY, rK, rL, rM, rN, h6, aG, aR, rO, G, rP int32
	var h7, h8, aC, b7, dZ, h9, ia, rQ, ib, ic, rR, d0, d1, rS, id, rT int32
	var rU, ie, ig, d2, rV, rW, rX, rY, ih, aH, aI, rZ, H, r0, ii, ij int32
	var aD, b8, d3, ik, il, r1, im, in, r2, d4, d5, r3, io, r4, r5, ip int32
	var iq, d6, r6, r7, r8, r9, ir, aJ, is, sa, sb, it, sc, iu, sd, iv int32
	var se, sf, iw, sg, ix, sh, iy, si, sj, iz, sk, iA, sl, iB, sm, sn int32
	var iC, so, iD, sp, iE, sq, iF, iG, aS, aT, d7, aq, al, ae, aK, am int32
	var d8, sr, ss, st, su, sv, sw, sx, iH, iI, iJ, iK, d9, iL, sy, I int32
	var sz, iM, iN, sA, iO, ea, iP, sB, eb, sC, b9, sD, iQ, iR, iS, ec int32
	var sE, iT, iU, sF, iV, ca, cb, iW, sG, iX, K, sH, iY, iZ, sI, i0 int32
	var ed, i1, sJ, ee, sK, cc, sL, i2, i3, i4, ef, sM, i5, i6, sN, i7 int32
	var cd, eg, eh, sO, i8, i9, ja, jb, sP, O, aU, ei, jc, sQ, jd, bi int32
	var je, jf, bj, aV, ej, jg, sR, jh, bk, ji, jj, aW, jk, jl, ek, jm int32
	var jn, jo, jp, sS, ce, el, sT, jq, em, sU, jr, js, jt, ju, sV, P int32
	var aX, en, jv, sW, jw, bl, jx, jy, bm, aY, eo, jz, sX, jA, bn, jB int32
	var jC, aZ, jD, jE, ep, jF, jG, jH, jI, sY, cf, eq, sZ, jJ, er, s0 int32
	var jK, a0, a1, jL, es, cg, ch, jM, jN, jO, s1, Q, a2, et, jP, s2 int32
	var jQ, bo, jR, jS, bp, a3, eu, jT, s3, jU, bq, jV, jW, a4, jX, jY int32
	var ev, jZ, j0, j1, j2, s4, ci, ew, s5, j3, ex, s6, j4, ey, ez, j5 int32
	var br, j6, s7, R, a5, eA, j7, s8, j8, bs, j9, ka, bt, a6, eB, kb int32
	var s9, kc, bu, kd, ke, a7, kf, kg, eC, kh, ki, kj, kk, ta, cj, eD int32
	var tb, kl, eE, tc, km, ck, eF, kn, cl, cm, cn, bv, bw, bx, af, a8 int32
	var eG, ko, a9, ba, kp, co, eH, kq, td, cp, eI, cq, kr, cr, eJ, te int32
	var cs, ct, cu, eK, cv, eL, ks, tf, cw, eM, by, kt, cx, bz, tg, ku int32
	var aL, cy, bA, eN, kv, cz, eO, kw, th, cA, eP, cB, kx, cC, eQ, ti int32
	var cD, cE, cF, ky, cG, eR, kz, tj, cH, eS, cI, kA, cJ, eT, tk, kB int32
	var cK, eU, kC, kD, cL, eV, kE, tl, cM, eW, cN, kF, cO, eX, tm, cP int32
	var bB, cQ, kG, cR, eY, kH, tn, cS, eZ, cT, kI, cU, e0, to, cV, bC int32
	var cW, e1, kJ, cX, e2, kK, tp, cY, e3, cZ, kL, c0, kM, e4, tq, c1 int32
	var c2, c3, kN, c4, e5, kO, tr, c5, e6, c6, kP, c7, e7, ts, kQ, c8 int32
	var tt, tu, bD, kR, e8, kS, kT, kU, kV, bb, kW, tv, tw, tx, ty, tz int32
	var tA, tB, tC, e9, kX, kY, fa, tD, tE, kZ, tF, tG, k0, tH, k1, tI int32
	var k2, k3, k4, k5, tJ, tK, tL, k6, tM, tN, tO, tP, k7, k8, k9, la int32
	var tQ, tR, tS, ag, tT, tU, lb, tV, lc, tW, ld, fb, le, lf, tX, tY int32
	var tZ, t0, t1, t2, t3, lg, t4, lh, t5, li, lj, lk, ll, lm, t6, t7 int32
	var t8, ah, t9, ua, ln, ub, lo, uc, lp, fc, lq, lr, ud, ue, uf, ug int32
	var uh, ui, uj, ls, uk, lt, ul, lu, S, um, un, lv, uo, lw, up, lx int32
	var fd, ly, lz, uq, ur, us, ut, uu, uv, uw, ux, lA, uy, lB, uz, lC int32
	var T, uA, uB, lD, uC, lE, uD, lF, fe, lG, lH, uE, uF, uG, uH, uI int32
	var uJ, uK, uL, lI, uM, lJ, uN, lK, U, uO, uP, lL, uQ, lM, uR, lN int32
	var ff, lO, lP, uS, uT, uU, uV, uW, uX, uY, uZ, lQ, u0, lR, u1, lS int32
	var u, u2, lT, lU, u3, u4, u5, lV, u6, lW, u7, lX, u8, u9, va, vb int32
	var lY, vc, lZ, vd, l4, fg, l5, l6, ve, vf, vg, vh, vi, vj, vk, l7 int32
	var vl, l8, vm, l9, v, vn, ma, mb, vo, vp, vq, mc, vr, md, vs, me int32
	var vt, vu, vv, vw, mf, vx, mg, vy, mh, fh, mi, mj, vz, vA, vB, vC int32
	var vD, vE, vF, mk, vG, ml, vH, mm, vI, bc, vJ, vK, vL, w, vM, mn int32
	var vN, vO, vP, mo, vQ, mp, vR, mq, vS, vT, vU, vV, mr, vW, ms, vX int32
	var mt, fi, mu, mv, vY, vZ, v0, v1, v2, v3, v4, mw, v5, mx, v6, my int32
	var v7, v8, L, v9, wa, wb, fj, fk, mz, fl, fm, wc, mA, wd, mB, we int32
	var mC, wf, mD, mE, mF, mG, mH, mI, mJ, mK, wg, wh, mL, wi, mM, wj int32
	var mN, wk, wl, mO, wm, mP, wn, mQ, wo, wp, i, c9, fn, wq, wr, ar int32
	var ws, as, mR, wt, wu, wv, mS, ww, mT, wx, mU, wy, wz, wA, wB, mV int32
	var wC, mW, wD, mX, mY, mZ, wE, m0, wF, wG, wH, m1, wI, m2, wJ, m3 int32
	var wK, wL, wM, m4, wN, wO, wP, m5, wQ, m6, wR, m7, wS, wT, wU, wV int32
	var m8, wW, m9, wX, na, fo, nb, nc, wY, wZ, N, w0, w1, w2, nd, w3 int32
	var ne, w4, nf, fp, ng, nh, w5, w6, w7, w8, w9, ni, xa, nj, xb, nk int32
	var fq, nl, nm, xc, xd, xe, xf, nn, xg, no, xh, np, fr, nq, nr, xi int32
	var xj, xk, xl, xm, xn, ns, xo, nt, xp, nu, xq, xr, nv, xs, nw, xt int32
	var nx, xu, xv, ny, xw, nz, xx, nA, fs, ft, nB, fu, fv, xy, nC, xz int32
	var nD, xA, nE, xB, nF, nG, nH, nI, nJ, nK, nL, nM, xC, xD, nN, xE int32
	var nO, xF, nP, xG, xH, nQ, xI, nR, xJ, nS, xK, xL, nT, xM, nU, xN int32
	var nV, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, bE int32
	var nW, da, aw, x2, bF, x, db, nX, nY, nZ, bd, x3, x4, x5, x6, x7 int32
	var x8, n0, ax, x9, bG, y, bH, n1, n2, n3, be, ya, yb, yc, yd, ye int32
	var n4, yf, n5, V, n6, yg, fw, yh, W, yi, dc, yj, fx, bI, yk, yl int32
	var dd, fy, ym, n7, n8, fz, bJ, yn, n9, yo, yp, yq, yr, oa, ys, yt int32
	var ob, yu, oc, yv, od, bK, bf, bL, yw, yx, oe, yy, of, yz, og, yA int32
	var yB, oh, yC, oi, yD, oj, yE, ok, fA, ay, fB, ol, om, fC, on, oo int32
	var yF, fD, op, yG, fE, oq, yH, or, fF, az, fG, os, ot, fH, ou, ov int32
	var yI, fI, ow, yJ, fJ, ox, yK, oy, oz, q, oA, yL, yM, yN, oB, yO int32
	var oC, yP, oD, yQ, yR, oE, yS, oF, yT, oG, yU, yV, oH, yW, oI, yX int32
	var oJ, yY, yZ, oK, y0, oL, y1, oM, y2, bM, fK, oN, fL, oO int32
	var y3, oP, bN, y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg int64
	var zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw int64
	var zx, zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM int64
	var zN, zO, zP, oQ, zQ, zR, zS, zT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oZ, o1, o9, pa, pc, pe, pA, qt, tP, u9, vu, vT, wq, wr, wz, wL
	_, _, _ = wT, w0, yL
	bO = 0
	oR = m.G0
	d = oR - 4032
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+4000)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(d)+3996)) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, d+4000, l1+1932)
	a = m.M
	b = m.StepsLeft
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3992)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+3990)) = uint8(an)
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+3928)) = uint16(n)
	o = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+3924)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3864)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3860)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3800)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3796)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3736)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3732)) = o
	at = 25886168
	*(*int32)(unsafe.Add(a, uint32(d)+3728)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+3726)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+3664)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3660)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3600)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3596)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3536)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3532)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3472)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3468)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+3464)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+3462)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+3400)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3396)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3336)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3332)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3272)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3268)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3208)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3204)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+3200)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+3198)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+3136)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3132)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3072)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3068)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+3008)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+3004)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2944)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2940)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+2936)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+2934)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+2872)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2868)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2808)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2804)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2744)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2740)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2680)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2676)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+2672)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+2670)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+2608)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2604)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2544)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2540)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2480)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2476)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2416)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2412)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+2408)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+2406)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+2344)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2340)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2280)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2276)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2216)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2212)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2152)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2148)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+2144)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+2142)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+2080)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2076)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+2016)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+2012)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+1952)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+1948)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+1888)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+1884)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+1880)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+1876)) = 25886224
	*(*uint8)(unsafe.Add(a, uint32(d)+1874)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(d)+1812)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+1808)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+1748)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+1744)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+1684)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+1680)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+1620)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = at
	X = d + 1876
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fM == bO {
		goto b3
	}
	oT = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1874)) = uint8(oT)
	m.StepsLeft = b - 1
	Fn9693(m, X, fM, l0, l3)
	a = m.M
	b = m.StepsLeft
b4:
	oU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if oU <= 0 {
		goto b5
	}
	oz = bO
	q = d
	oA = X
b6:
	m.StepsLeft = b - 1
	yL = Fn9544(m, oA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+1808)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(q)+1612)) = 25886168
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1812)))
	if yM&4 == 0 {
		goto w
	}
	yN = *(*int32)(unsafe.Add(a, uint32(q)+1824))
	oB = yN - 4
	yO = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = yO - 1
	*(*int32)(unsafe.Add(a, uint32(oB))) = oC
	if oC != 0 {
		goto w
	}
	yP = *(*int32)(unsafe.Add(a, uint32(q)+1824))
	oD = yP - 4
	if oD == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, oD)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(q)+1744)) = 25837860
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1748)))
	if yQ&4 == 0 {
		goto x
	}
	yR = *(*int32)(unsafe.Add(a, uint32(q)+1760))
	oE = yR - 4
	yS = *(*int32)(unsafe.Add(a, uint32(oE)))
	oF = yS - 1
	*(*int32)(unsafe.Add(a, uint32(oE))) = oF
	if oF != 0 {
		goto x
	}
	yT = *(*int32)(unsafe.Add(a, uint32(q)+1760))
	oG = yT - 4
	if oG == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, oG)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(q)+1680)) = 25837860
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1684)))
	if yU&4 == 0 {
		goto y
	}
	yV = *(*int32)(unsafe.Add(a, uint32(q)+1696))
	oH = yV - 4
	yW = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = yW - 1
	*(*int32)(unsafe.Add(a, uint32(oH))) = oI
	if oI != 0 {
		goto y
	}
	yX = *(*int32)(unsafe.Add(a, uint32(q)+1696))
	oJ = yX - 4
	if oJ == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, oJ)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(q)+1616)) = 25837860
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1620)))
	if yY&4 == 0 {
		goto z
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(q)+1632))
	oK = yZ - 4
	y0 = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = y0 - 1
	*(*int32)(unsafe.Add(a, uint32(oK))) = oL
	if oL != 0 {
		goto z
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(q)+1632))
	oM = y1 - 4
	if oM == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, oM)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(q)+3996)) = 25543456
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4000)))
	if y2 != 2 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4024))
	if bM == 0 {
		goto A
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	oN = 0
	if base.B2i32(fK == oN)|base.B2i32(fK == 25542640) == oN {
		goto b7
	}
b8:
	fL = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	oO = 0
	if base.B2i32(fL == oO)|base.B2i32(fL == 25542640) == oO {
		goto b9
	}
ca:
	if bM == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = q + 4032
	m.StepsLeft = b
	return oz
b3:
	m.StepsLeft = b - 1
	Fn9692(m, d+1612, l0, l3)
	a = m.M
	b = m.StepsLeft
	oS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3992)) = uint8(oS)
	goto b4
b5:
	ai = d + 1592
	fN = d + 3996
	oV = m.G0
	B = oV - 48
	m.G0 = B
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if oW == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 0
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+4)))
	switch oX {
	case 0:
		dg = 8637602
		goto B
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+1368)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1364)) = 25879776
	m.StepsLeft = b - 1
	aE = Fn9504(m, d+1364, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE))) = 25882852
	di = aE + 12
	dj = d + 1604
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(fW)
	fX = 2
	if fW != 0 {
		di = di + fX
		dj = dj + fX
		goto cf
	}
	p = d + 1384
	fY = d + 3996
	o4 = m.G0
	aM = o4 - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 25879776
	dk = 12
	m.StepsLeft = b - 1
	bP = Fn9504(m, aM+dk, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bP))) = 25882852
	dl = aE + dk
	dm = bP + dk
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	*(*uint16)(unsafe.Add(a, uint32(dm))) = uint16(fZ)
	f0 = 2
	if fZ != 0 {
		dl = dl + f0
		dm = dm + f0
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25879776
	m.StepsLeft = b - 1
	o5 = Fn9504(m, d+1388, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o5))) = 25882852
	bQ = 12
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(aM+12+bQ))))
	*(*uint16)(unsafe.Add(a, uint32(p+bQ+4))) = uint16(f1)
	if f1 != 0 {
		bQ = bQ + 2
		goto ch
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+4)))
	switch o6 {
	case 0:
		bR = 8637602
		goto C
	case 1:
		goto ci
	case 2:
		goto cj
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = B + 48
	goto ce
cb:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = 25879776
	fO = 12
	m.StepsLeft = b - 1
	fP = Fn9504(m, ai, l0+fO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fP))) = 25882852
	de = l0 + 24
	df = fP + fO
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	*(*uint16)(unsafe.Add(a, uint32(df))) = uint16(fQ)
	fR = 2
	if fQ != 0 {
		de = de + fR
		df = df + fR
		goto ck
	}
	goto D
B:
	dh = B + 24
	m.StepsLeft = b - 1
	oZ = Fn8564(m, dg, dh, 4, B+32)
	a = m.M
	b = m.StepsLeft
	o0 = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if o0 <= 0 {
		goto cl
	}
	o2 = 17
	*(*uint8)(unsafe.Add(a, uint32(ai)+10)) = uint8(o2)
	fU = 0
	*(*uint16)(unsafe.Add(a, uint32(ai)+8)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = fU
	*(*int64)(unsafe.Add(a, uint32(ai)+12)) = 377962889304
	*(*int32)(unsafe.Add(a, uint32(ai))) = 25882852
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = 5789784
	fV = B + 44
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = fV
	m.StepsLeft = b - 1
	o3 = Fn1018(m, fV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = o3
	y3 = *(*int64)(unsafe.Add(a, uint32(B)+36))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = y3
	m.StepsLeft = b - 1
	Fn9512(m, ai, B+8)
	a = m.M
	b = m.StepsLeft
	goto D
cc:
	dg = d + 4015
	goto B
cd:
	oY = *(*int32)(unsafe.Add(a, uint32(fN)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(oY)+4))
	if fS != 0 {
		goto cm
	}
	fT = 8637602
cn:
	dg = fT
	goto B
cm:
	fT = fS
	goto cn
cl:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dh
	m.StepsLeft = b - 1
	o1 = Fn9558(m, ai, B+20, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dh
	goto D
co:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 25879776
	au = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if au != 0 {
		goto cp
	}
cq:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if pi != 1 {
		goto cr
	}
	dr = int32(*(*int16)(unsafe.Add(a, uint32(l0)+56)))
	gf = int32(*(*int16)(unsafe.Add(a, uint32(l0)+728)))
	if 0 < gf {
		goto cs
	}
	ds = dr
ct:
	if 0 < dr {
		goto cu
	}
	gg = ds
cv:
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dt = gg
	gh = 5
	gi = ds
	gj = pj
cw:
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	*(*int32)(unsafe.Add(a, uint32(d)+1360)) = gh
	*(*uint16)(unsafe.Add(a, uint32(d)+1356)) = uint16(gj)
	*(*uint16)(unsafe.Add(a, uint32(d)+1354)) = uint16(gi)
	*(*uint16)(unsafe.Add(a, uint32(d)+1352)) = uint16(dt)
	pm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < pm {
		bK = 0
		bf = d
		bL = X
		goto k
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	du = 1
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	dv = pl | base.B2i32(pk == du)
	if dv&du != 0 {
		goto cx
	}
	gk = 128
cy:
	gl = pn | po<<4&16 ^ du | pp<<10 | gk
	if base.I32_extend16_s(dt) <= 0 {
		goto cz
	}
	dw = gl
cA:
	if l2 == 0 {
		goto cB
	}
cC:
	dx = dw | 2
cD:
	if l2 != 0 {
		goto cE
	}
	aj = dx | 8192
cF:
	m.StepsLeft = b - 1
	c = Fn1061(m, 4396)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto cG
	}
cH:
	r = d + 68
	pt = m.G0
	ao = pt + -64
	m.G0 = ao
	dy = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(dy)
	gA = 25837860
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(r))) = 25898948
	*(*uint16)(unsafe.Add(a, uint32(ao)+4)) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(ao))) = gA
	if aj&32768 != 0 {
		goto cI
	}
	gB = 1
cJ:
	m.StepsLeft = b - 1
	gC = Fn8579(m, gB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = gC
	m.StepsLeft = b - 1
	pu = Fn8680(m, gC, ao)
	a = m.M
	b = m.StepsLeft
	if pu != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	pA = Fn8750(m, d+72, ao, 0)
	a = m.M
	b = m.StepsLeft
cL:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 25837860
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if pB&4 == 0 {
		goto E
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	gG = pC - 4
	pD = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = pD - 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	if gH != 0 {
		goto E
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	gI = pE - 4
	if gI == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, gI)
	a = m.M
	b = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(r))) = 25898992
	m.G0 = ao - -64
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if pF&4 == 0 {
		goto F
	}
	pG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gJ = pG - 4
	pH = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = pH - 1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	if gK != 0 {
		goto F
	}
	pI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gL = pI - 4
	if gL == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, gL)
	a = m.M
	b = m.StepsLeft
F:
	aN = c + 68
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(dz)
	dA = base.I32_extend16_s(dz)
	if dz&2 == 0 {
		goto cM
	}
	gM = dA >> 5 << 1
	if gM != 0 {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(r))) = 25898948
	pM = *(*int32)(unsafe.Add(a, uint32(r)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = pM
	bS = c + 136
	if dA&4 == 0 {
		bg = bS
		goto l
	}
	pN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gO = pN - 4
	pO = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = pO - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		bg = bS
		goto l
	}
	pP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gQ = pP - 4
	if gQ == 25542640 {
		bg = bS
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, gQ)
	a = m.M
	b = m.StepsLeft
	bg = bS
l:
	*(*int32)(unsafe.Add(a, uint32(d)+1348)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+1340)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+1336)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+1332)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1344)) = d + 3996
	g = d + 68
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(C)
	D = 25837860
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 1332
	*(*uint16)(unsafe.Add(a, uint32(g)+88)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25899080
	*(*uint16)(unsafe.Add(a, uint32(g)+164)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 25899300
	*(*uint16)(unsafe.Add(a, uint32(g)+240)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 25899344
	*(*uint16)(unsafe.Add(a, uint32(g)+312)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+232)) = 25899212
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(g)+1212)) = aO
	*(*uint8)(unsafe.Add(a, uint32(g)+1168)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(g)+1164)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+1100)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+1096)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+1036)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+1032)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+972)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+968)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+908)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+904)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+844)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+840)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+780)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+776)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+716)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+712)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+652)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+648)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+588)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+584)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+524)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+520)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+456)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+452)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+392)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+388)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+376)) = 25899956
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = 25899256
	*(*int32)(unsafe.Add(a, uint32(g)+1160)) = d + 1237
	*(*uint8)(unsafe.Add(a, uint32(g)+1228)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(g)+1224)) = 8
	*(*int32)(unsafe.Add(a, uint32(g)+1220)) = d + 1300
	*(*int32)(unsafe.Add(a, uint32(g)+1216)) = aO
	*(*uint8)(unsafe.Add(a, uint32(g)+1169)) = uint8(aO)
	pQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+3096)) = pQ
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3108)))
	if pR&4 == aO {
		goto G
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c)+3120))
	gR = pS - 4
	pT = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = pT - 1
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	if gS != 0 {
		goto G
	}
	pU = *(*int32)(unsafe.Add(a, uint32(c)+3120))
	gT = pU - 4
	if gT == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, gT)
	a = m.M
	b = m.StepsLeft
G:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	*(*uint16)(unsafe.Add(a, uint32(c)+3108)) = uint16(dB)
	gU = base.I32_extend16_s(dB)
	if dB&2 != 0 {
		goto cP
	}
	y5 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+3116)) = y5
	if gU < 0 {
		goto cQ
	}
cR:
	pW = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(pW)
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 0
aP:
	pX = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+3168)) = pX
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+76)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3172)) = uint8(pY)
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3184)))
	if pZ&4 == 0 {
		goto H
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+3196))
	gW = p0 - 4
	p1 = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = p1 - 1
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	if gX != 0 {
		goto H
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+3196))
	gY = p2 - 4
	if gY == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, gY)
	a = m.M
	b = m.StepsLeft
H:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(g)+88)))
	*(*uint16)(unsafe.Add(a, uint32(c)+3184)) = uint16(dC)
	gZ = base.I32_extend16_s(dC)
	if dC&2 != 0 {
		goto cS
	}
	y6 = *(*int64)(unsafe.Add(a, uint32(g)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+3192)) = y6
	if gZ < 0 {
		goto cT
	}
cU:
	p4 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+88)) = uint16(p4)
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = 0
aQ:
	p5 = *(*int32)(unsafe.Add(a, uint32(g)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+3244)) = p5
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+152)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(p6)
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3260)))
	if p7&4 == 0 {
		goto I
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+3272))
	g1 = p8 - 4
	p9 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = p9 - 1
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2
	if g2 != 0 {
		goto I
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c)+3272))
	g3 = qa - 4
	if g3 == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, g3)
	a = m.M
	b = m.StepsLeft
I:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(g)+164)))
	*(*uint16)(unsafe.Add(a, uint32(c)+3260)) = uint16(dD)
	g4 = base.I32_extend16_s(dD)
	if dD&2 != 0 {
		goto cV
	}
	y7 = *(*int64)(unsafe.Add(a, uint32(g)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+3268)) = y7
	if g4 < 0 {
		goto cW
	}
cX:
	qc = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+164)) = uint16(qc)
	*(*int64)(unsafe.Add(a, uint32(g)+172)) = 0
aR:
	qd = *(*int32)(unsafe.Add(a, uint32(g)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+3320)) = qd
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+228)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3324)) = uint8(qe)
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3336)))
	if qf&4 == 0 {
		goto J
	}
	qg = *(*int32)(unsafe.Add(a, uint32(c)+3348))
	g6 = qg - 4
	qh = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = qh - 1
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7
	if g7 != 0 {
		goto J
	}
	qi = *(*int32)(unsafe.Add(a, uint32(c)+3348))
	g8 = qi - 4
	if g8 == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, g8)
	a = m.M
	b = m.StepsLeft
J:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+240)))
	*(*uint16)(unsafe.Add(a, uint32(c)+3336)) = uint16(dE)
	g9 = base.I32_extend16_s(dE)
	if dE&2 != 0 {
		goto cY
	}
	y8 = *(*int64)(unsafe.Add(a, uint32(g)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+3344)) = y8
	if g9 < 0 {
		goto cZ
	}
c0:
	qk = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+240)) = uint16(qk)
	*(*int64)(unsafe.Add(a, uint32(g)+248)) = 0
aS:
	ql = *(*int32)(unsafe.Add(a, uint32(g)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+3396)) = ql
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	if qm&4 == 0 {
		goto K
	}
	qn = *(*int32)(unsafe.Add(a, uint32(c)+3420))
	hb = qn - 4
	qo = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = qo - 1
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	if hc != 0 {
		goto K
	}
	qp = *(*int32)(unsafe.Add(a, uint32(c)+3420))
	hd = qp - 4
	if hd == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, hd)
	a = m.M
	b = m.StepsLeft
K:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+312)))
	*(*uint16)(unsafe.Add(a, uint32(c)+3408)) = uint16(dF)
	he = base.I32_extend16_s(dF)
	if dF&2 != 0 {
		goto c1
	}
	y9 = *(*int64)(unsafe.Add(a, uint32(g)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+3416)) = y9
	if he < 0 {
		goto c2
	}
c3:
	qr = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+312)) = uint16(qr)
	*(*int64)(unsafe.Add(a, uint32(g)+320)) = 0
aT:
	qs = *(*int32)(unsafe.Add(a, uint32(g)+372))
	*(*int32)(unsafe.Add(a, uint32(c)+3468)) = qs
	m.StepsLeft = b - 1
	qt = Fn10314(m, c+3472, d+444)
	a = m.M
	b = m.StepsLeft
	qu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	qv = *(*int32)(unsafe.Add(a, uint32(g)+1216))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = qv
	*(*int32)(unsafe.Add(a, uint32(g)+1216)) = qu
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[446]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bV)
	bW = c + 4328
	if bW != bT {
		goto c4
	}
	bX = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bX
	hg = bU << 2
	if hg != 0 {
		goto c5
	}
c6:
	if bV&255 == 0 {
		bY = bX
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	bY = bX
aU:
	hh = *(*int32)(unsafe.Add(a, uint32(g)+1224))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[445]))) = hh
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1228)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[446]))) = uint8(hi)
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+1220))
	b0 = d + 1300
	if bZ != b0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = bW
	hj = hh << 2
	if hj != 0 {
		goto c8
	}
c9:
	if base.B2i32(hi == 0)|base.B2i32(bZ == 25542640) != 0 {
		bh = bY
		b1 = bV
		b2 = bU
		goto aV
	}
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	qw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	qy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = qw
	b1 = qx
	b2 = qy
aV:
	*(*uint8)(unsafe.Add(a, uint32(g)+1228)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(g)+1224)) = b2
	hk = d + 16
	if hk != bh {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1220)) = b0
	hl = b2 << 2
	if hl != 0 {
		goto db
	}
dc:
	if b1&255 == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
aW:
	m.StepsLeft = b - 1
	Fn10309(m, g)
	a = m.M
	b = m.StepsLeft
	e = d + 68
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+316)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+300)) = uint8(j)
	ab = 3
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = ab
	A = 25899784
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = d + 372
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+352)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+348)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d + 424
	*(*uint16)(unsafe.Add(a, uint32(e)+330)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(j)
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(e)+324)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = d + 398
	ad = 25898160
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+340)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = d + 450
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+396)) = d + 476
	*(*int32)(unsafe.Add(a, uint32(e)+400)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+420)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+404)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+382)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+380)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+472)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+456)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+452)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+448)) = d + 528
	*(*uint16)(unsafe.Add(a, uint32(e)+434)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+432)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+428)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+424)) = d + 502
	*(*int32)(unsafe.Add(a, uint32(e)+392)) = ad
	*(*uint8)(unsafe.Add(a, uint32(e)+484)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+486)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+508)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+444)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+476)) = d + 554
	*(*int32)(unsafe.Add(a, uint32(e)+480)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = d + 580
	*(*int32)(unsafe.Add(a, uint32(e)+504)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+524)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+576)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+560)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+556)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+552)) = d + 632
	*(*uint16)(unsafe.Add(a, uint32(e)+538)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+536)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+528)) = d + 606
	*(*int32)(unsafe.Add(a, uint32(e)+496)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+628)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+612)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+608)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+604)) = d + 684
	*(*uint16)(unsafe.Add(a, uint32(e)+590)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+588)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+584)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+580)) = d + 658
	*(*int32)(unsafe.Add(a, uint32(e)+548)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+680)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+664)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+660)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+656)) = d + 736
	*(*uint16)(unsafe.Add(a, uint32(e)+642)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+640)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+636)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+632)) = d + 710
	*(*int32)(unsafe.Add(a, uint32(e)+600)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+732)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+716)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+712)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+708)) = d + 788
	*(*uint16)(unsafe.Add(a, uint32(e)+694)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+692)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+688)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+684)) = d + 762
	*(*int32)(unsafe.Add(a, uint32(e)+652)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+784)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+768)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+764)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+760)) = d + 840
	*(*uint16)(unsafe.Add(a, uint32(e)+746)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+744)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+740)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+736)) = d + 814
	*(*int32)(unsafe.Add(a, uint32(e)+704)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+836)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+820)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+816)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+812)) = d + 892
	*(*uint16)(unsafe.Add(a, uint32(e)+798)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+796)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+788)) = d + 866
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+888)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+872)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+868)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+864)) = d + 944
	*(*uint16)(unsafe.Add(a, uint32(e)+850)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+848)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+844)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+840)) = d + 918
	*(*int32)(unsafe.Add(a, uint32(e)+808)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+912)) = c + 3096
	*(*uint16)(unsafe.Add(a, uint32(e)+902)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+900)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+896)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+892)) = d + 970
	*(*int32)(unsafe.Add(a, uint32(e)+860)) = ad
	qz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+2192)) = qz
	za = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+2184)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+2200)) = zb
	qA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+2208)) = qA
	zc = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+2216)) = zc
	qB = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+2224)) = qB
	zd = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+2232)) = zd
	qC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+2240)) = qC
	qD = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+2256)) = qD
	ze = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+2248)) = ze
	qE = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = qE
	zf = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+2264)) = zf
	qF = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+2288)) = qF
	zg = *(*int64)(unsafe.Add(a, uint32(e)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+2280)) = zg
	qG = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+2304)) = qG
	zh = *(*int64)(unsafe.Add(a, uint32(e)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+2296)) = zh
	qH = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+2320)) = qH
	zi = *(*int64)(unsafe.Add(a, uint32(e)+132))
	*(*int64)(unsafe.Add(a, uint32(c)+2312)) = zi
	qI = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+2336)) = qI
	zj = *(*int64)(unsafe.Add(a, uint32(e)+148))
	*(*int64)(unsafe.Add(a, uint32(c)+2328)) = zj
	qJ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+2352)) = qJ
	zk = *(*int64)(unsafe.Add(a, uint32(e)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+2344)) = zk
	qK = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+2368)) = qK
	zl = *(*int64)(unsafe.Add(a, uint32(e)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+2360)) = zl
	qL = *(*int32)(unsafe.Add(a, uint32(e)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+2384)) = qL
	zm = *(*int64)(unsafe.Add(a, uint32(e)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+2376)) = zm
	qM = *(*int32)(unsafe.Add(a, uint32(e)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+2400)) = qM
	zn = *(*int64)(unsafe.Add(a, uint32(e)+212))
	*(*int64)(unsafe.Add(a, uint32(c)+2392)) = zn
	qN = *(*int32)(unsafe.Add(a, uint32(e)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+2416)) = qN
	zo = *(*int64)(unsafe.Add(a, uint32(e)+228))
	*(*int64)(unsafe.Add(a, uint32(c)+2408)) = zo
	qO = *(*int32)(unsafe.Add(a, uint32(e)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+2432)) = qO
	zp = *(*int64)(unsafe.Add(a, uint32(e)+244))
	*(*int64)(unsafe.Add(a, uint32(c)+2424)) = zp
	qP = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+2448)) = qP
	zq = *(*int64)(unsafe.Add(a, uint32(e)+260))
	*(*int64)(unsafe.Add(a, uint32(c)+2440)) = zq
	qQ = *(*int32)(unsafe.Add(a, uint32(e)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+2464)) = qQ
	zr = *(*int64)(unsafe.Add(a, uint32(e)+276))
	*(*int64)(unsafe.Add(a, uint32(c)+2456)) = zr
	b3 = j
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = c + b3
	hm = ak + 2480
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if qR == 0 {
		goto aX
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ak+2472)))
	if hn == 25542640 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1062(m, hn)
	a = m.M
	b = m.StepsLeft
aX:
	av = d + 68 + b3
	ho = av + 296
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ak+2476))) = hp
	hq = av + 300
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(qS)
	dG = av + 304
	hr = av + 292
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	if dG == hs {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = 3
	*(*int32)(unsafe.Add(a, uint32(hr))) = dG
	qT = 0
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(qT)
	dI = hs
aY:
	*(*int32)(unsafe.Add(a, uint32(ak+2472))) = dI
	qU = *(*int32)(unsafe.Add(a, uint32(av+316)))
	*(*int32)(unsafe.Add(a, uint32(ak+2496))) = qU
	hu = ak + 2508
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if qV == 0 {
		goto aZ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ak+2500)))
	if hv == 25542640 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, hv)
	a = m.M
	b = m.StepsLeft
aZ:
	hw = av + 324
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(ak+2504))) = hx
	hy = av + 328
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(qW)
	dJ = av + 330
	hz = av + 320
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	if dJ == hA {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = 4
	*(*int32)(unsafe.Add(a, uint32(hz))) = dJ
	qX = 0
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(qX)
	dL = hA
a0:
	*(*int32)(unsafe.Add(a, uint32(ak+2500))) = dL
	hC = b3 + 52
	if hC != 624 {
		b3 = hC
		goto dd
	}
	qY = *(*int32)(unsafe.Add(a, uint32(e)+912))
	*(*int32)(unsafe.Add(a, uint32(c)+3092)) = qY
	m.StepsLeft = b - 1
	Fn10311(m, e)
	a = m.M
	b = m.StepsLeft
	ap = c + 2180
	dM = d + 1612
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3992)))
	if qZ != 0 {
		goto dg
	}
	J = X
dh:
	b4 = 0
	q0 = m.G0
	f = q0 - 368
	m.G0 = f
	q1 = *(*int32)(unsafe.Add(a, uint32(J)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+16))
	m.StepsLeft = b - 1
	m.T0[q2].(func(*base.Module, int32, int32, int32))(m, f+304, J, 256)
	a = m.M
	b = m.StepsLeft
	q3 = *(*int32)(unsafe.Add(a, uint32(J)))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+16))
	m.StepsLeft = b - 1
	m.T0[q4].(func(*base.Module, int32, int32, int32))(m, f+240, J, b4)
	a = m.M
	b = m.StepsLeft
	hD = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+180)) = uint16(hD)
	hE = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = hE
	*(*uint16)(unsafe.Add(a, uint32(f)+116)) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = hE
	q5 = *(*int32)(unsafe.Add(a, uint32(J)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+28))
	m.StepsLeft = b - 1
	q7 = m.T0[q6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	if q7 == b4 {
		goto b
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(J)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+16))
	m.StepsLeft = b - 1
	m.T0[q9].(func(*base.Module, int32, int32, int32))(m, f+48, J, 768)
	a = m.M
	b = m.StepsLeft
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+52)))
	*(*uint16)(unsafe.Add(a, uint32(f)+180)) = uint16(dN)
	dO = base.I32_extend16_s(dN)
	if dN&2 == 0 {
		goto di
	}
	hF = dO >> 5 << 1
	if hF != 0 {
		goto dj
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 25837860
	if dO&4 == 0 {
		goto g
	}
	rb = *(*int32)(unsafe.Add(a, uint32(f)+64))
	hG = rb - 4
	rc = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = rc - 1
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH
	if hH != 0 {
		goto g
	}
	rd = *(*int32)(unsafe.Add(a, uint32(f)+64))
	hI = rd - 4
	if hI == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, hI)
	a = m.M
	b = m.StepsLeft
g:
	re = *(*int32)(unsafe.Add(a, uint32(J)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)+16))
	m.StepsLeft = b - 1
	m.T0[rf].(func(*base.Module, int32, int32, int32))(m, f+48, J, 512)
	a = m.M
	b = m.StepsLeft
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+52)))
	*(*uint16)(unsafe.Add(a, uint32(f)+116)) = uint16(dP)
	dQ = base.I32_extend16_s(dP)
	if dP&2 == 0 {
		goto dl
	}
	hJ = dQ >> 5 << 1
	if hJ != 0 {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 25837860
	if dQ&4 == 0 {
		goto b
	}
	rh = *(*int32)(unsafe.Add(a, uint32(f)+64))
	hK = rh - 4
	ri = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = ri - 1
	*(*int32)(unsafe.Add(a, uint32(hK))) = hL
	if hL != 0 {
		goto b
	}
	rj = *(*int32)(unsafe.Add(a, uint32(f)+64))
	hM = rj - 4
	if hM == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
b:
	if aj&256 != 0 {
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	m.StepsLeft = b - 1
	rl = Fn9737(m, f+304, rk, l3)
	a = m.M
	b = m.StepsLeft
	if rl == 0 {
		goto a
	}
	s = f + 240
	rm = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	m.StepsLeft = b - 1
	rn = Fn9737(m, s, rm, l3)
	a = m.M
	b = m.StepsLeft
	if rn == 0 {
		goto a
	}
	ro = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	m.StepsLeft = b - 1
	rp = Fn9737(m, f+176, ro, l3)
	a = m.M
	b = m.StepsLeft
	if rp == 0 {
		goto a
	}
	t = f + 112
	rq = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	m.StepsLeft = b - 1
	rr = Fn9737(m, t, rq, l3)
	a = m.M
	b = m.StepsLeft
	if rr == 0 {
		goto a
	}
	aP = 0
	rs = m.G0
	E = rs - 48
	m.G0 = E
	rt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hN = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if hN < aP {
		goto do
	}
	hO = hN >> 5
dp:
	if hO == 0 {
		aF = aP
		goto c
	}
	aA = 0
	b5 = aP
	dR = aP
	hP = aP
	hQ = aP
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA < 0 {
		aF = b5
		goto c
	}
	if aA == 0 {
		goto dr
	}
	switch dR {
	case 0:
		goto ds
	default:
	case 2:
		goto dt
	}
m:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = hP
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = hQ
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = dR
	zu = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = zv
	m.StepsLeft = b - 1
	Fn9733(m, E+32, E, s, l3)
	a = m.M
	b = m.StepsLeft
	dU = 0
	rz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dU < rz {
		aF = dU
		goto c
	}
	rA = *(*int32)(unsafe.Add(a, uint32(E)+40))
	rB = *(*int32)(unsafe.Add(a, uint32(E)+36))
	rC = *(*int32)(unsafe.Add(a, uint32(E)+32))
	hW = *(*int32)(unsafe.Add(a, uint32(E)+44))
	if hW != -2 {
		aA = rC
		b5 = dU
		dR = rA
		hP = rB
		hQ = hW
		goto dq
	}
	aF = 1
c:
	m.G0 = E + 48
	if aF != 0 {
		goto a
	}
	aQ = 0
	rD = m.G0
	F = rD - 48
	m.G0 = F
	rE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hX = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if hX < aQ {
		goto du
	}
	hY = hX >> 5
dv:
	if hY == 0 {
		aG = aQ
		goto d
	}
	aB = 0
	b6 = aQ
	dV = aQ
	hZ = aQ
	h0 = aQ
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB < 0 {
		aG = b6
		goto d
	}
	if aB == 0 {
		goto dx
	}
	switch dV {
	case 0:
		goto dy
	default:
	case 2:
		goto dz
	}
n:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = hZ
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = h0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = dV
	zw = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = zx
	m.StepsLeft = b - 1
	Fn9733(m, F+32, F, s, l3)
	a = m.M
	b = m.StepsLeft
	dY = 0
	rK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dY < rK {
		aG = dY
		goto d
	}
	rL = *(*int32)(unsafe.Add(a, uint32(F)+40))
	rM = *(*int32)(unsafe.Add(a, uint32(F)+36))
	rN = *(*int32)(unsafe.Add(a, uint32(F)+32))
	h6 = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if h6 != -1 {
		aB = rN
		b6 = dY
		dV = rL
		hZ = rM
		h0 = h6
		goto dw
	}
	aG = 1
d:
	m.G0 = F + 48
	if aG != 0 {
		goto a
	}
	aR = 0
	rO = m.G0
	G = rO - 48
	m.G0 = G
	rP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h7 = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if h7 < aR {
		goto dA
	}
	h8 = h7 >> 5
dB:
	if h8 == 0 {
		aH = aR
		goto e
	}
	aC = 0
	b7 = aR
	dZ = aR
	h9 = aR
	ia = aR
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC < 0 {
		aH = b7
		goto e
	}
	if aC == 0 {
		goto dD
	}
	switch dZ {
	case 0:
		goto dE
	default:
	case 2:
		goto dF
	}
o:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = h9
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ia
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = dZ
	zy = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = zz
	m.StepsLeft = b - 1
	Fn9733(m, G+32, G, t, l3)
	a = m.M
	b = m.StepsLeft
	d2 = 0
	rV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d2 < rV {
		aH = d2
		goto e
	}
	rW = *(*int32)(unsafe.Add(a, uint32(G)+40))
	rX = *(*int32)(unsafe.Add(a, uint32(G)+36))
	rY = *(*int32)(unsafe.Add(a, uint32(G)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if ih != -2 {
		aC = rY
		b7 = d2
		dZ = rW
		h9 = rX
		ia = ih
		goto dC
	}
	aH = 1
e:
	m.G0 = G + 48
	if aH != 0 {
		goto a
	}
	aI = 0
	rZ = m.G0
	H = rZ - 48
	m.G0 = H
	r0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ii = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ii < aI {
		goto dG
	}
	ij = ii >> 5
dH:
	if ij == 0 {
		aJ = aI
		goto f
	}
	aD = 0
	b8 = aI
	d3 = aI
	ik = aI
	il = aI
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD < 0 {
		aJ = b8
		goto f
	}
	if aD == 0 {
		goto dJ
	}
	switch d3 {
	case 0:
		goto dK
	default:
	case 2:
		goto dL
	}
p:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ik
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = il
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = d3
	zA = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = zB
	m.StepsLeft = b - 1
	Fn9733(m, H+32, H, t, l3)
	a = m.M
	b = m.StepsLeft
	d6 = 0
	r6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d6 < r6 {
		aJ = d6
		goto f
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	r8 = *(*int32)(unsafe.Add(a, uint32(H)+36))
	r9 = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ir = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if ir != -1 {
		aD = r9
		b8 = d6
		d3 = r7
		ik = r8
		il = ir
		goto dI
	}
	aJ = 1
f:
	m.G0 = H + 48
	if aJ == 0 {
		is = aI
		goto dM
	}
a:
	is = 1
dM:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = 25837860
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+116)))
	if sa&4 == 0 {
		goto L
	}
	sb = *(*int32)(unsafe.Add(a, uint32(f)+128))
	it = sb - 4
	sc = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = sc - 1
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	if iu != 0 {
		goto L
	}
	sd = *(*int32)(unsafe.Add(a, uint32(f)+128))
	iv = sd - 4
	if iv == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, iv)
	a = m.M
	b = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = 25837860
	se = int32(*(*uint8)(unsafe.Add(a, uint32(f)+180)))
	if se&4 == 0 {
		goto M
	}
	sf = *(*int32)(unsafe.Add(a, uint32(f)+192))
	iw = sf - 4
	sg = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = sg - 1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	if ix != 0 {
		goto M
	}
	sh = *(*int32)(unsafe.Add(a, uint32(f)+192))
	iy = sh - 4
	if iy == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = 25837860
	si = int32(*(*uint8)(unsafe.Add(a, uint32(f)+244)))
	if si&4 == 0 {
		goto N
	}
	sj = *(*int32)(unsafe.Add(a, uint32(f)+256))
	iz = sj - 4
	sk = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = sk - 1
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	if iA != 0 {
		goto N
	}
	sl = *(*int32)(unsafe.Add(a, uint32(f)+256))
	iB = sl - 4
	if iB == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = 25837860
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+308)))
	if sm&4 == 0 {
		goto O
	}
	sn = *(*int32)(unsafe.Add(a, uint32(f)+320))
	iC = sn - 4
	so = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = so - 1
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	if iD != 0 {
		goto O
	}
	sp = *(*int32)(unsafe.Add(a, uint32(f)+320))
	iE = sp - 4
	if iE == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, iE)
	a = m.M
	b = m.StepsLeft
O:
	if is == 0 {
		goto q
	}
	sq = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+308)) = uint16(sq)
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = 25837860
	iF = c + 2468
	iG = aj & 1024
	aS = f + 282
	aT = f + 256
	d7 = 0
	aq = d7
	al = d7
	ae = d7
	aK = b4
	am = b4
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = aq & 1
	if d8 != 0 {
		goto dO
	}
dP:
	if uint32(aq&255) < 2 {
		goto dQ
	}
	iH = 0
dR:
	if iH != 0 {
		bv = al
		bw = ae
		bx = aK
		af = am
		goto r
	}
	iI = aq & 6
	if base.B2i32(iG == 0)&base.B2i32(iI == 2) != 0 {
		bv = al
		bw = ae
		bx = aK
		af = am
		goto r
	}
	iJ = 1
	iK = int32(uint32(aq&254) >> (uint(iJ) % 32))
	d9 = 0
	iL = f + 304
	m.StepsLeft = b - 1
	Fn9831(m, J, iJ, iK, d9, 5, d9, d8, iL)
	a = m.M
	b = m.StepsLeft
	sy = *(*int32)(unsafe.Add(a, uint32(ap)+912))
	m.StepsLeft = b - 1
	Fn10352(m, f+240, iL, sy, aj, f+176, l3)
	a = m.M
	b = m.StepsLeft
	I = iF + aK*52
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if sz == d9 {
		goto a1
	}
	iM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iM == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, iM)
	a = m.M
	b = m.StepsLeft
a1:
	iN = *(*int32)(unsafe.Add(a, uint32(f)+248))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = iN
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+252)))
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(sA)
	iO = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if aT == iO {
		goto dS
	}
	sB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+252)) = uint8(sB)
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+244)) = aT
	eb = iO
a2:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = eb
	sC = *(*int32)(unsafe.Add(a, uint32(f)+268))
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = sC
	b9 = I + 32
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+40)))
	if sD == 0 {
		goto a3
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if iQ == 25542640 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, iQ)
	a = m.M
	b = m.StepsLeft
a3:
	iR = *(*int32)(unsafe.Add(a, uint32(f)+276))
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+280)))
	*(*uint8)(unsafe.Add(a, uint32(I)+40)) = uint8(iS)
	ec = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if aS != ec {
		goto dT
	}
	iT = I + 42
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = iT
	iU = iR << 1
	if iU != 0 {
		goto dU
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = 25898160
	if iS == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn1062(m, ec)
	a = m.M
	b = m.StepsLeft
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = 25900184
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+252)))
	if sF == 0 {
		goto a5
	}
	iV = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if iV == 25542640 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn1062(m, iV)
	a = m.M
	b = m.StepsLeft
a5:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+176)))
	cb = 0
	iW = f + 304
	m.StepsLeft = b - 1
	Fn9831(m, J, cb, iK, cb, 5, cb, d8, iW)
	a = m.M
	b = m.StepsLeft
	sG = *(*int32)(unsafe.Add(a, uint32(ap)+912))
	m.StepsLeft = b - 1
	Fn10352(m, f+240, iW, sG, aj, f+112, l3)
	a = m.M
	b = m.StepsLeft
	iX = aK + ca
	K = iF + iX*52
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if sH == cb {
		goto a6
	}
	iY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iY == 25542640 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, iY)
	a = m.M
	b = m.StepsLeft
a6:
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+248))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = iZ
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+252)))
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(sI)
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if aT == i0 {
		goto dW
	}
	sJ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+252)) = uint8(sJ)
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+244)) = aT
	ee = i0
a7:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ee
	sK = *(*int32)(unsafe.Add(a, uint32(f)+268))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = sK
	cc = K + 32
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(K)+40)))
	if sL == 0 {
		goto a8
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if i2 == 25542640 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn1062(m, i2)
	a = m.M
	b = m.StepsLeft
a8:
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+276))
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = i3
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+280)))
	*(*uint8)(unsafe.Add(a, uint32(K)+40)) = uint8(i4)
	ef = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if aS != ef {
		goto dX
	}
	i5 = K + 42
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = i5
	i6 = i3 << 1
	if i6 != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = 25898160
	if i4 == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = 25900184
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+252)))
	if sN == 0 {
		goto ba
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if i7 == 25542640 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1062(m, i7)
	a = m.M
	b = m.StepsLeft
ba:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	if cd != 0 {
		goto d0
	}
	eg = 0
d1:
	if ca != 0 {
		goto d2
	}
	eh = 0
d3:
	sO = base.B2i32(uint32(aq&255) < 2)
	if uint32(aq&255) < 2 {
		a0 = eg
		a1 = eh
		goto bb
	}
	i8 = 1
	i9 = ca ^ i8
	if i9 != 0 {
		goto d4
	}
	ja = i8
d5:
	if ja != 0 {
		goto d6
	}
d7:
	js = cd ^ 1
	jt = 0
	if al|base.B2i32(js == jt) == jt {
		goto d8
	}
	if base.B2i32(al == 0)|js != 0 {
		goto P
	}
	ju = 0
	sV = m.G0
	P = sV - 144
	m.G0 = P
	aX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aX == ju {
		goto d9
	}
	en = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = en + 2
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(en+aX))))
	if sW != 0 {
		en = jv
		goto ea
	}
	jw = 1
	bl = (jv - 2) >> (uint(jw) % 32)
	if bl <= 1023 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = bl
	jx = 65512
ec:
	*(*int32)(unsafe.Add(a, uint32(P)+92)) = bl + jw
	*(*int32)(unsafe.Add(a, uint32(P)+96)) = aX
	jy = bl
	bm = jx
ed:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(al+32)))
	if aY != 0 {
		goto ee
	}
	jC = P + 12
	aZ = 2
ef:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aY
	if bm&1 != 0 {
		goto eg
	}
	jD = 0
	if aZ&1 != 0 {
		cf = jD
		goto Q
	}
	jE = base.I32_extend16_s(bm)
	if jE < 0 {
		goto eh
	}
	ep = jE >> 5
ei:
	jF = base.I32_extend16_s(aZ)
	if jF < 0 {
		goto ej
	}
	jG = jF >> 5
ek:
	if ep != jG {
		cf = jD
		goto Q
	}
	if bm&2 != 0 {
		goto el
	}
	jH = aX
em:
	if aZ&2 != 0 {
		goto en
	}
	jI = aY
eo:
	m.StepsLeft = b - 1
	sY = Fn1011(m, jH, jI, ep<<1)
	a = m.M
	b = m.StepsLeft
	cf = base.B2i32(sY == 0)
Q:
	if aZ&4 == 0 {
		goto bc
	}
	eq = aY - 4
	sZ = *(*int32)(unsafe.Add(a, uint32(eq)))
	jJ = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = jJ
	if jJ != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
bc:
	if bm&4 == 0 {
		goto bd
	}
	er = aX - 4
	s0 = *(*int32)(unsafe.Add(a, uint32(er)))
	jK = s0 - 1
	*(*int32)(unsafe.Add(a, uint32(er))) = jK
	if jK != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
bd:
	m.G0 = P + 144
	if cf != 0 {
		cl = al
		cm = ae
		cn = am
		goto R
	}
	a0 = al
	a1 = ae
bb:
	jL = 4
	es = ap + am<<(uint(jL)%32)
	cg = base.B2i32(iI == jL)
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = eh
	ch = am + 1
	jM = 0
	if base.B2i32(aj&128 == jM)|base.B2i32(ca&cd == jM) != 0 {
		kn = ch
		goto be
	}
	jN = 0
	if sO|base.B2i32(a1 == jN) == jN {
		goto ep
	}
	ez = ap + ch<<4
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = I
	j5 = am + 2
	if uint32(aq&255) < 2 {
		ck = j5
		goto bf
	}
	br = j5
bg:
	if a0 == 0 {
		ck = br
		goto bf
	}
	j6 = 0
	s7 = m.G0
	R = s7 - 144
	m.G0 = R
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if a5 == j6 {
		goto eq
	}
	eA = 0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = eA + 2
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(eA+a5))))
	if s8 != 0 {
		eA = j7
		goto er
	}
	j8 = 1
	bs = (j7 - 2) >> (uint(j8) % 32)
	if bs <= 1023 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = bs
	j9 = 65512
et:
	*(*int32)(unsafe.Add(a, uint32(R)+92)) = bs + j8
	*(*int32)(unsafe.Add(a, uint32(R)+96)) = a5
	ka = bs
	bt = j9
eu:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	if a6 != 0 {
		goto ev
	}
	ke = R + 12
	a7 = 2
ew:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a6
	if bt&1 != 0 {
		goto ex
	}
	kf = 0
	if a7&1 != 0 {
		cj = kf
		goto S
	}
	kg = base.I32_extend16_s(bt)
	if kg < 0 {
		goto ey
	}
	eC = kg >> 5
ez:
	kh = base.I32_extend16_s(a7)
	if kh < 0 {
		goto eA
	}
	ki = kh >> 5
eB:
	if eC != ki {
		cj = kf
		goto S
	}
	if bt&2 != 0 {
		goto eC
	}
	kj = a5
eD:
	if a7&2 != 0 {
		goto eE
	}
	kk = a6
eF:
	m.StepsLeft = b - 1
	ta = Fn1011(m, kj, kk, eC<<1)
	a = m.M
	b = m.StepsLeft
	cj = base.B2i32(ta == 0)
S:
	if a7&4 == 0 {
		goto bh
	}
	eD = a6 - 4
	tb = *(*int32)(unsafe.Add(a, uint32(eD)))
	kl = tb - 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kl
	if kl != 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
bh:
	if bt&4 == 0 {
		goto bi
	}
	eE = a5 - 4
	tc = *(*int32)(unsafe.Add(a, uint32(eE)))
	km = tc - 1
	*(*int32)(unsafe.Add(a, uint32(eE))) = km
	if km != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
bi:
	m.G0 = R + 144
	if cj != 0 {
		kn = br
		goto be
	}
	ck = br
bf:
	eF = ap + ck<<4
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = 0
	cl = a0
	cm = a1
	cn = ck + 1
R:
	bv = cl
	bw = cm
	bx = cd + iX
	af = cn
r:
	if uint32(aq&255) < 5 {
		aq = aq + 1
		al = bv
		ae = bw
		aK = bx
		am = af
		goto dN
	}
	if 2 <= af {
		goto eG
	}
eH:
	if af <= 0 {
		goto bj
	}
	kU = af & 3
	kV = 0
	if 4 <= uint32(af) {
		goto eI
	}
	kX = kV
eJ:
	kY = kU
	fa = ap + kX<<4
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(c)))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+8))
	m.StepsLeft = b - 1
	m.T0[tE].(func(*base.Module, int32, int32))(m, c, fa)
	a = m.M
	b = m.StepsLeft
	kZ = kY - 1
	if kZ != 0 {
		kY = kZ
		fa = fa + 16
		goto eK
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = 25837860
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+308)))
	if tF&4 == 0 {
		goto q
	}
	tG = *(*int32)(unsafe.Add(a, uint32(f)+320))
	k0 = tG - 4
	tH = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = tH - 1
	*(*int32)(unsafe.Add(a, uint32(k0))) = k1
	if k1 != 0 {
		goto q
	}
	tI = *(*int32)(unsafe.Add(a, uint32(f)+320))
	k2 = tI - 4
	if k2 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, k2)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = f + 368
	if l2 == 0 {
		goto eL
	}
eM:
	m.StepsLeft = b - 1
	k6 = Fn10363(m, d+68, p, l1, aj, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tM = Fn10314(m, c+1340, k6)
	a = m.M
	b = m.StepsLeft
	tN = *(*int32)(unsafe.Add(a, uint32(c)))
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+8))
	m.StepsLeft = b - 1
	m.T0[tO].(func(*base.Module, int32, int32))(m, c, tM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tP = Fn10310(m, k6)
	a = m.M
	b = m.StepsLeft
eN:
	if dv&1 != 0 {
		goto s
	}
	k7 = d + 1612
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3992)))
	if k8 != 0 {
		goto eO
	}
	k9 = X
eP:
	if k8 != 0 {
		goto eQ
	}
	la = 264
eR:
	tQ = *(*int32)(unsafe.Add(a, uint32(la+k7)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+36))
	m.StepsLeft = b - 1
	tS = m.T0[tR].(func(*base.Module, int32, int32, int32) int32)(m, k9, -4, l3)
	a = m.M
	b = m.StepsLeft
	if tS == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ag = Fn11031(m, d+68, l1, 25899212, 196, 13)
	a = m.M
	b = m.StepsLeft
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if tT&4 == 0 {
		goto T
	}
	tU = *(*int32)(unsafe.Add(a, uint32(c)+452))
	lb = tU - 4
	tV = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = tV - 1
	*(*int32)(unsafe.Add(a, uint32(lb))) = lc
	if lc != 0 {
		goto T
	}
	tW = *(*int32)(unsafe.Add(a, uint32(c)+452))
	ld = tW - 4
	if ld == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, ld)
	a = m.M
	b = m.StepsLeft
T:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(fb)
	le = base.I32_extend16_s(fb)
	if fb&2 != 0 {
		goto eS
	}
	zE = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = zE
	if le < 0 {
		goto eT
	}
eU:
	tY = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+8)) = uint16(tY)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = 0
bk:
	tZ = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = tZ
	t0 = *(*int32)(unsafe.Add(a, uint32(c)))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+8))
	m.StepsLeft = b - 1
	m.T0[t1].(func(*base.Module, int32, int32))(m, c, c+432)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(ag))) = 25898948
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if t2&4 == 0 {
		goto t
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	lg = t3 - 4
	t4 = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = t4 - 1
	*(*int32)(unsafe.Add(a, uint32(lg))) = lh
	if lh != 0 {
		goto t
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	li = t5 - 4
	if li == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, li)
	a = m.M
	b = m.StepsLeft
t:
	lj = d + 1612
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3992)))
	if lk != 0 {
		goto eV
	}
	ll = X
eW:
	if lk != 0 {
		goto eX
	}
	lm = 264
eY:
	t6 = *(*int32)(unsafe.Add(a, uint32(lm+lj)))
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+36))
	m.StepsLeft = b - 1
	t8 = m.T0[t7].(func(*base.Module, int32, int32, int32) int32)(m, ll, -5, l3)
	a = m.M
	b = m.StepsLeft
	if t8 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ah = Fn11031(m, d+68, l1, 25899256, 772, 14)
	a = m.M
	b = m.StepsLeft
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	if t9&4 == 0 {
		goto U
	}
	ua = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ln = ua - 4
	ub = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = ub - 1
	*(*int32)(unsafe.Add(a, uint32(ln))) = lo
	if lo != 0 {
		goto U
	}
	uc = *(*int32)(unsafe.Add(a, uint32(c)+524))
	lp = uc - 4
	if lp == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, lp)
	a = m.M
	b = m.StepsLeft
U:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+512)) = uint16(fc)
	lq = base.I32_extend16_s(fc)
	if fc&2 != 0 {
		goto eZ
	}
	zF = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = zF
	if lq < 0 {
		goto e0
	}
e1:
	ue = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+8)) = uint16(ue)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = 0
bl:
	uf = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = uf
	ug = *(*int32)(unsafe.Add(a, uint32(c)))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+8))
	m.StepsLeft = b - 1
	m.T0[uh].(func(*base.Module, int32, int32))(m, c, c+504)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(ah))) = 25898948
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if ui&4 == 0 {
		goto u
	}
	uj = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	ls = uj - 4
	uk = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = uk - 1
	*(*int32)(unsafe.Add(a, uint32(ls))) = lt
	if lt != 0 {
		goto u
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	lu = ul - 4
	if lu == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, lu)
	a = m.M
	b = m.StepsLeft
u:
	m.StepsLeft = b - 1
	S = Fn11030(m, d+68, l1, 0, 25899300, 452, 12)
	a = m.M
	b = m.StepsLeft
	um = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if um&4 == 0 {
		goto V
	}
	un = *(*int32)(unsafe.Add(a, uint32(c)+596))
	lv = un - 4
	uo = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = uo - 1
	*(*int32)(unsafe.Add(a, uint32(lv))) = lw
	if lw != 0 {
		goto V
	}
	up = *(*int32)(unsafe.Add(a, uint32(c)+596))
	lx = up - 4
	if lx == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, lx)
	a = m.M
	b = m.StepsLeft
V:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(S)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(fd)
	ly = base.I32_extend16_s(fd)
	if fd&2 != 0 {
		goto e2
	}
	zG = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = zG
	if ly < 0 {
		goto e3
	}
e4:
	ur = 1
	*(*uint16)(unsafe.Add(a, uint32(S)+8)) = uint16(ur)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = 0
bm:
	us = *(*int32)(unsafe.Add(a, uint32(S)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = us
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(S)+72)))
	*(*uint8)(unsafe.Add(a, uint32(c)+648)) = uint8(ut)
	uu = *(*int32)(unsafe.Add(a, uint32(c)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+8))
	m.StepsLeft = b - 1
	m.T0[uv].(func(*base.Module, int32, int32))(m, c, c+576)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(S))) = 25898948
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if uw&4 == 0 {
		goto W
	}
	ux = *(*int32)(unsafe.Add(a, uint32(S)+20))
	lA = ux - 4
	uy = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = uy - 1
	*(*int32)(unsafe.Add(a, uint32(lA))) = lB
	if lB != 0 {
		goto W
	}
	uz = *(*int32)(unsafe.Add(a, uint32(S)+20))
	lC = uz - 4
	if lC == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, lC)
	a = m.M
	b = m.StepsLeft
W:
	m.StepsLeft = b - 1
	T = Fn11030(m, d+68, l1, 0, 25899080, 388, 11)
	a = m.M
	b = m.StepsLeft
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	if uA&4 == 0 {
		goto X
	}
	uB = *(*int32)(unsafe.Add(a, uint32(c)+232))
	lD = uB - 4
	uC = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = uC - 1
	*(*int32)(unsafe.Add(a, uint32(lD))) = lE
	if lE != 0 {
		goto X
	}
	uD = *(*int32)(unsafe.Add(a, uint32(c)+232))
	lF = uD - 4
	if lF == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, lF)
	a = m.M
	b = m.StepsLeft
X:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(T)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+220)) = uint16(fe)
	lG = base.I32_extend16_s(fe)
	if fe&2 != 0 {
		goto e5
	}
	zH = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = zH
	if lG < 0 {
		goto e6
	}
e7:
	uF = 1
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(uF)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = 0
bn:
	uG = *(*int32)(unsafe.Add(a, uint32(T)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = uG
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+72)))
	*(*uint8)(unsafe.Add(a, uint32(c)+284)) = uint8(uH)
	uI = *(*int32)(unsafe.Add(a, uint32(c)))
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+8))
	m.StepsLeft = b - 1
	m.T0[uJ].(func(*base.Module, int32, int32))(m, c, c+212)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(T))) = 25898948
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if uK&4 == 0 {
		goto Y
	}
	uL = *(*int32)(unsafe.Add(a, uint32(T)+20))
	lI = uL - 4
	uM = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = uM - 1
	*(*int32)(unsafe.Add(a, uint32(lI))) = lJ
	if lJ != 0 {
		goto Y
	}
	uN = *(*int32)(unsafe.Add(a, uint32(T)+20))
	lK = uN - 4
	if lK == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, lK)
	a = m.M
	b = m.StepsLeft
Y:
	m.StepsLeft = b - 1
	U = Fn11030(m, d+68, l1, 0, 25899344, 1796, 16)
	a = m.M
	b = m.StepsLeft
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+660)))
	if uO&4 == 0 {
		goto Z
	}
	uP = *(*int32)(unsafe.Add(a, uint32(c)+672))
	lL = uP - 4
	uQ = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = uQ - 1
	*(*int32)(unsafe.Add(a, uint32(lL))) = lM
	if lM != 0 {
		goto Z
	}
	uR = *(*int32)(unsafe.Add(a, uint32(c)+672))
	lN = uR - 4
	if lN == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, lN)
	a = m.M
	b = m.StepsLeft
Z:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(U)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+660)) = uint16(ff)
	lO = base.I32_extend16_s(ff)
	if ff&2 != 0 {
		goto e8
	}
	zI = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+668)) = zI
	if lO < 0 {
		goto e9
	}
fa:
	uT = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+8)) = uint16(uT)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = 0
bo:
	uU = *(*int32)(unsafe.Add(a, uint32(U)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = uU
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(U)+72)))
	*(*uint8)(unsafe.Add(a, uint32(c)+724)) = uint8(uV)
	uW = *(*int32)(unsafe.Add(a, uint32(c)))
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+8))
	m.StepsLeft = b - 1
	m.T0[uX].(func(*base.Module, int32, int32))(m, c, c+652)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(U))) = 25898948
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if uY&4 == 0 {
		goto s
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	lQ = uZ - 4
	u0 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = u0 - 1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lR
	if lR != 0 {
		goto s
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	lS = u1 - 4
	if lS == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, lS)
	a = m.M
	b = m.StepsLeft
s:
	u = d + 68
	u2 = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(u2)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(u))) = 25898948
	m.StepsLeft = b - 1
	lT = Fn8579(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = lT
	lU = l1 + 964
	m.StepsLeft = b - 1
	u3 = Fn8680(m, lT, lU)
	a = m.M
	b = m.StepsLeft
	if u3 != 0 {
		goto fb
	}
	m.StepsLeft = b - 1
	u9 = Fn8750(m, d+72, lU, 0)
	a = m.M
	b = m.StepsLeft
fc:
	*(*int32)(unsafe.Add(a, uint32(u))) = 25899124
	va = int32(*(*uint8)(unsafe.Add(a, uint32(c)+296)))
	if va&4 == 0 {
		goto aa
	}
	vb = *(*int32)(unsafe.Add(a, uint32(c)+308))
	lY = vb - 4
	vc = *(*int32)(unsafe.Add(a, uint32(lY)))
	lZ = vc - 1
	*(*int32)(unsafe.Add(a, uint32(lY))) = lZ
	if lZ != 0 {
		goto aa
	}
	vd = *(*int32)(unsafe.Add(a, uint32(c)+308))
	l4 = vd - 4
	if l4 == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, l4)
	a = m.M
	b = m.StepsLeft
aa:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+296)) = uint16(fg)
	l5 = base.I32_extend16_s(fg)
	if fg&2 != 0 {
		goto fd
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = zJ
	if l5 < 0 {
		goto fe
	}
ff:
	vf = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(vf)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
bp:
	vg = *(*int32)(unsafe.Add(a, uint32(u)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = vg
	vh = *(*int32)(unsafe.Add(a, uint32(c)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+8))
	m.StepsLeft = b - 1
	m.T0[vi].(func(*base.Module, int32, int32))(m, c, c+288)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(u))) = 25898948
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if vj&4 == 0 {
		goto ab
	}
	vk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	l7 = vk - 4
	vl = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = vl - 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = l8
	if l8 != 0 {
		goto ab
	}
	vm = *(*int32)(unsafe.Add(a, uint32(u)+20))
	l9 = vm - 4
	if l9 == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, l9)
	a = m.M
	b = m.StepsLeft
ab:
	v = d + 68
	vn = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(vn)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(v))) = 25898948
	m.StepsLeft = b - 1
	ma = Fn8579(m, 15)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = ma
	mb = l1 + 900
	m.StepsLeft = b - 1
	vo = Fn8680(m, ma, mb)
	a = m.M
	b = m.StepsLeft
	if vo != 0 {
		goto fg
	}
	m.StepsLeft = b - 1
	vu = Fn8750(m, d+72, mb, 0)
	a = m.M
	b = m.StepsLeft
fh:
	*(*int32)(unsafe.Add(a, uint32(v))) = 25899036
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if vv&4 == 0 {
		goto ac
	}
	vw = *(*int32)(unsafe.Add(a, uint32(c)+160))
	mf = vw - 4
	vx = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = vx - 1
	*(*int32)(unsafe.Add(a, uint32(mf))) = mg
	if mg != 0 {
		goto ac
	}
	vy = *(*int32)(unsafe.Add(a, uint32(c)+160))
	mh = vy - 4
	if mh == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, mh)
	a = m.M
	b = m.StepsLeft
ac:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(fh)
	mi = base.I32_extend16_s(fh)
	if fh&2 != 0 {
		goto fi
	}
	zK = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = zK
	if mi < 0 {
		goto fj
	}
fk:
	vA = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(vA)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
bq:
	vB = *(*int32)(unsafe.Add(a, uint32(v)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(c)))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+8))
	m.StepsLeft = b - 1
	m.T0[vD].(func(*base.Module, int32, int32))(m, c, c+140)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(v))) = 25898948
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if vE&4 == 0 {
		goto ad
	}
	vF = *(*int32)(unsafe.Add(a, uint32(v)+20))
	mk = vF - 4
	vG = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = vG - 1
	*(*int32)(unsafe.Add(a, uint32(mk))) = ml
	if ml != 0 {
		goto ad
	}
	vH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	mm = vH - 4
	if mm == 25542640 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, mm)
	a = m.M
	b = m.StepsLeft
ad:
	vI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(vI)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	m.StepsLeft = b - 1
	bc = Fn8750(m, d+4, l0+372, 0)
	a = m.M
	b = m.StepsLeft
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if vJ&1 != 0 {
		goto h
	}
	vK = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	vL = Fn8680(m, vK, bc)
	a = m.M
	b = m.StepsLeft
	if vL != 0 {
		goto h
	}
	w = d + 68
	vM = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(vM)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(w))) = 25898948
	m.StepsLeft = b - 1
	mn = Fn8579(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = mn
	m.StepsLeft = b - 1
	vN = Fn8680(m, mn, bc)
	a = m.M
	b = m.StepsLeft
	if vN != 0 {
		goto fl
	}
	m.StepsLeft = b - 1
	vT = Fn8750(m, d+72, bc, 0)
	a = m.M
	b = m.StepsLeft
fm:
	*(*int32)(unsafe.Add(a, uint32(w))) = 25899168
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	if vU&4 == 0 {
		goto ae
	}
	vV = *(*int32)(unsafe.Add(a, uint32(c)+380))
	mr = vV - 4
	vW = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = vW - 1
	*(*int32)(unsafe.Add(a, uint32(mr))) = ms
	if ms != 0 {
		goto ae
	}
	vX = *(*int32)(unsafe.Add(a, uint32(c)+380))
	mt = vX - 4
	if mt == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, mt)
	a = m.M
	b = m.StepsLeft
ae:
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+368)) = uint16(fi)
	mu = base.I32_extend16_s(fi)
	if fi&2 != 0 {
		goto fn
	}
	zL = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = zL
	if mu < 0 {
		goto fo
	}
fp:
	vZ = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(vZ)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
br:
	v0 = *(*int32)(unsafe.Add(a, uint32(w)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = v0
	v1 = *(*int32)(unsafe.Add(a, uint32(c)))
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+8))
	m.StepsLeft = b - 1
	m.T0[v2].(func(*base.Module, int32, int32))(m, c, c+360)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(w))) = 25898948
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if v3&4 == 0 {
		goto h
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	mw = v4 - 4
	v5 = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = v5 - 1
	*(*int32)(unsafe.Add(a, uint32(mw))) = mx
	if mx != 0 {
		goto h
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	my = v6 - 4
	if my == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, my)
	a = m.M
	b = m.StepsLeft
h:
	v7 = *(*int32)(unsafe.Add(a, uint32(c)))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+8))
	m.StepsLeft = b - 1
	m.T0[v8].(func(*base.Module, int32, int32))(m, c, aN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn10374(m, d+68, l1, d+1352, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v9 = Fn10312(m, c+728, L)
	a = m.M
	b = m.StepsLeft
	wa = *(*int32)(unsafe.Add(a, uint32(c)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+8))
	m.StepsLeft = b - 1
	m.T0[wb].(func(*base.Module, int32, int32))(m, c, v9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = 25900324
	fj = *(*int32)(unsafe.Add(a, uint32(L)+168))
	if fj == 0 {
		goto bs
	}
	fk = fj - 4
	mz = *(*int32)(unsafe.Add(a, uint32(fk)))
	if mz != 0 {
		goto fq
	}
fr:
	if fk == 25542640 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn1062(m, fk)
	a = m.M
	b = m.StepsLeft
bs:
	mF = *(*int32)(unsafe.Add(a, uint32(L)+164))
	if mF == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	mG = Fn8674(m, mF)
	a = m.M
	b = m.StepsLeft
	if mG == 25542640 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1062(m, mG)
	a = m.M
	b = m.StepsLeft
bt:
	mH = *(*int32)(unsafe.Add(a, uint32(L)+160))
	if mH == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	mI = Fn8674(m, mH)
	a = m.M
	b = m.StepsLeft
	if mI == 25542640 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn1062(m, mI)
	a = m.M
	b = m.StepsLeft
bu:
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+156))
	if mJ == 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	mK = Fn8674(m, mJ)
	a = m.M
	b = m.StepsLeft
	if mK == 25542640 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn1062(m, mK)
	a = m.M
	b = m.StepsLeft
bv:
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = 25837860
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(L)+80)))
	if wg&4 == 0 {
		goto af
	}
	wh = *(*int32)(unsafe.Add(a, uint32(L)+92))
	mL = wh - 4
	wi = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = wi - 1
	*(*int32)(unsafe.Add(a, uint32(mL))) = mM
	if mM != 0 {
		goto af
	}
	wj = *(*int32)(unsafe.Add(a, uint32(L)+92))
	mN = wj - 4
	if mN == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, mN)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 25837860
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if wk&4 == 0 {
		goto ag
	}
	wl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	mO = wl - 4
	wm = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = wm - 1
	*(*int32)(unsafe.Add(a, uint32(mO))) = mP
	if mP != 0 {
		goto ag
	}
	wn = *(*int32)(unsafe.Add(a, uint32(L)+28))
	mQ = wn - 4
	if mQ == 25542640 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, mQ)
	a = m.M
	b = m.StepsLeft
ag:
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	if wo == 1 {
		goto fs
	}
ft:
	i = d + 68
	c9 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(c9)
	fn = 25837860
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(i))) = 25900464
	m.StepsLeft = b - 1
	wq = Fn8750(m, d+72, l1+708, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wr = Fn10374(m, d+136, l1, d+1352, 48)
	a = m.M
	b = m.StepsLeft
	ar = d + 308
	ws = m.G0
	as = ws + -64
	m.G0 = as
	*(*uint16)(unsafe.Add(a, uint32(ar)+8)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(ar))) = 25898948
	*(*uint16)(unsafe.Add(a, uint32(as)+4)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	m.StepsLeft = b - 1
	mR = Fn8579(m, c9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = mR
	m.StepsLeft = b - 1
	wt = Fn8680(m, mR, as)
	a = m.M
	b = m.StepsLeft
	if wt != 0 {
		goto fu
	}
	m.StepsLeft = b - 1
	wz = Fn8750(m, d+312, as, 0)
	a = m.M
	b = m.StepsLeft
fv:
	*(*int32)(unsafe.Add(a, uint32(as))) = 25837860
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if wA&4 == 0 {
		goto ah
	}
	wB = *(*int32)(unsafe.Add(a, uint32(as)+16))
	mV = wB - 4
	wC = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = wC - 1
	*(*int32)(unsafe.Add(a, uint32(mV))) = mW
	if mW != 0 {
		goto ah
	}
	wD = *(*int32)(unsafe.Add(a, uint32(as)+16))
	mX = wD - 4
	if mX == 25542640 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, mX)
	a = m.M
	b = m.StepsLeft
ah:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 25898992
	m.G0 = as - -64
	mY = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+380)) = uint16(mY)
	mZ = 25837860
	*(*int32)(unsafe.Add(a, uint32(i)+376)) = mZ
	*(*uint16)(unsafe.Add(a, uint32(i)+316)) = uint16(mY)
	*(*int32)(unsafe.Add(a, uint32(i)+312)) = mZ
	m.StepsLeft = b - 1
	wE = Fn8579(m, 11)
	a = m.M
	b = m.StepsLeft
	m0 = l1 + 388
	m.StepsLeft = b - 1
	wF = Fn8680(m, wE, m0)
	a = m.M
	b = m.StepsLeft
	if wF != 0 {
		goto fw
	}
	m.StepsLeft = b - 1
	wL = Fn8750(m, d+380, m0, 0)
	a = m.M
	b = m.StepsLeft
fx:
	m.StepsLeft = b - 1
	wM = Fn8579(m, 12)
	a = m.M
	b = m.StepsLeft
	m4 = l1 + 452
	m.StepsLeft = b - 1
	wN = Fn8680(m, wM, m4)
	a = m.M
	b = m.StepsLeft
	if wN != 0 {
		goto fy
	}
	m.StepsLeft = b - 1
	wT = Fn8750(m, d+444, m4, 0)
	a = m.M
	b = m.StepsLeft
fz:
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+908)))
	if wU&4 == 0 {
		goto ai
	}
	wV = *(*int32)(unsafe.Add(a, uint32(c)+920))
	m8 = wV - 4
	wW = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = wW - 1
	*(*int32)(unsafe.Add(a, uint32(m8))) = m9
	if m9 != 0 {
		goto ai
	}
	wX = *(*int32)(unsafe.Add(a, uint32(c)+920))
	na = wX - 4
	if na == 25542640 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, na)
	a = m.M
	b = m.StepsLeft
ai:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+908)) = uint16(fo)
	nb = base.I32_extend16_s(fo)
	if fo&2 != 0 {
		goto fA
	}
	zM = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+916)) = zM
	if nb < 0 {
		goto fB
	}
fC:
	wZ = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(wZ)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
bw:
	N = d + 136
	m.StepsLeft = b - 1
	w0 = Fn10312(m, c+968, N)
	a = m.M
	b = m.StepsLeft
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1148)))
	if w1&4 == 0 {
		goto aj
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+1160))
	nd = w2 - 4
	w3 = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = w3 - 1
	*(*int32)(unsafe.Add(a, uint32(nd))) = ne
	if ne != 0 {
		goto aj
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(c)+1160))
	nf = w4 - 4
	if nf == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, nf)
	a = m.M
	b = m.StepsLeft
aj:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(i)+248)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1148)) = uint16(fp)
	ng = base.I32_extend16_s(fp)
	if fp&2 != 0 {
		goto fD
	}
	zN = *(*int64)(unsafe.Add(a, uint32(i)+256))
	*(*int64)(unsafe.Add(a, uint32(c)+1156)) = zN
	if ng < 0 {
		goto fE
	}
fF:
	w6 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+248)) = uint16(w6)
	*(*int64)(unsafe.Add(a, uint32(i)+256)) = 0
bx:
	w7 = *(*int32)(unsafe.Add(a, uint32(i)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+1208)) = w7
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	if w8&4 == 0 {
		goto ak
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+1228))
	ni = w9 - 4
	xa = *(*int32)(unsafe.Add(a, uint32(ni)))
	nj = xa - 1
	*(*int32)(unsafe.Add(a, uint32(ni))) = nj
	if nj != 0 {
		goto ak
	}
	xb = *(*int32)(unsafe.Add(a, uint32(c)+1228))
	nk = xb - 4
	if nk == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, nk)
	a = m.M
	b = m.StepsLeft
ak:
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(i)+316)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1216)) = uint16(fq)
	nl = base.I32_extend16_s(fq)
	if fq&2 != 0 {
		goto fG
	}
	zO = *(*int64)(unsafe.Add(a, uint32(i)+324))
	*(*int64)(unsafe.Add(a, uint32(c)+1224)) = zO
	if nl < 0 {
		goto fH
	}
fI:
	xd = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+316)) = uint16(xd)
	*(*int64)(unsafe.Add(a, uint32(i)+324)) = 0
by:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1280)))
	if xe&4 == 0 {
		goto al
	}
	xf = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	nn = xf - 4
	xg = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = xg - 1
	*(*int32)(unsafe.Add(a, uint32(nn))) = no
	if no != 0 {
		goto al
	}
	xh = *(*int32)(unsafe.Add(a, uint32(c)+1292))
	np = xh - 4
	if np == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, np)
	a = m.M
	b = m.StepsLeft
al:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(i)+380)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1280)) = uint16(fr)
	nq = base.I32_extend16_s(fr)
	if fr&2 != 0 {
		goto fJ
	}
	zP = *(*int64)(unsafe.Add(a, uint32(i)+388))
	*(*int64)(unsafe.Add(a, uint32(c)+1288)) = zP
	if nq < 0 {
		goto fK
	}
fL:
	xj = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+380)) = uint16(xj)
	*(*int64)(unsafe.Add(a, uint32(i)+388)) = 0
bz:
	xk = *(*int32)(unsafe.Add(a, uint32(c)))
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+8))
	m.StepsLeft = b - 1
	m.T0[xl].(func(*base.Module, int32, int32))(m, c, c+900)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+376)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(i))) = 25900464
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+380)))
	if xm&4 == 0 {
		goto am
	}
	xn = *(*int32)(unsafe.Add(a, uint32(i)+392))
	ns = xn - 4
	xo = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = xo - 1
	*(*int32)(unsafe.Add(a, uint32(ns))) = nt
	if nt != 0 {
		goto am
	}
	xp = *(*int32)(unsafe.Add(a, uint32(i)+392))
	nu = xp - 4
	if nu == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, nu)
	a = m.M
	b = m.StepsLeft
am:
	*(*int32)(unsafe.Add(a, uint32(i)+312)) = 25837860
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+316)))
	if xq&4 == 0 {
		goto an
	}
	xr = *(*int32)(unsafe.Add(a, uint32(i)+328))
	nv = xr - 4
	xs = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = xs - 1
	*(*int32)(unsafe.Add(a, uint32(nv))) = nw
	if nw != 0 {
		goto an
	}
	xt = *(*int32)(unsafe.Add(a, uint32(i)+328))
	nx = xt - 4
	if nx == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, nx)
	a = m.M
	b = m.StepsLeft
an:
	*(*int32)(unsafe.Add(a, uint32(i)+244)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(i)+240)) = 25898948
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+248)))
	if xu&4 == 0 {
		goto ao
	}
	xv = *(*int32)(unsafe.Add(a, uint32(i)+260))
	ny = xv - 4
	xw = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = xw - 1
	*(*int32)(unsafe.Add(a, uint32(ny))) = nz
	if nz != 0 {
		goto ao
	}
	xx = *(*int32)(unsafe.Add(a, uint32(i)+260))
	nA = xx - 4
	if nA == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, nA)
	a = m.M
	b = m.StepsLeft
ao:
	*(*int32)(unsafe.Add(a, uint32(N))) = 25900324
	fs = *(*int32)(unsafe.Add(a, uint32(N)+168))
	if fs == 0 {
		goto bA
	}
	ft = fs - 4
	nB = *(*int32)(unsafe.Add(a, uint32(ft)))
	if nB != 0 {
		goto fM
	}
fN:
	if ft == 25542640 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
bA:
	nH = *(*int32)(unsafe.Add(a, uint32(N)+164))
	if nH == 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	nI = Fn8674(m, nH)
	a = m.M
	b = m.StepsLeft
	if nI == 25542640 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn1062(m, nI)
	a = m.M
	b = m.StepsLeft
bB:
	nJ = *(*int32)(unsafe.Add(a, uint32(N)+160))
	if nJ == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	nK = Fn8674(m, nJ)
	a = m.M
	b = m.StepsLeft
	if nK == 25542640 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn1062(m, nK)
	a = m.M
	b = m.StepsLeft
bC:
	nL = *(*int32)(unsafe.Add(a, uint32(N)+156))
	if nL == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	nM = Fn8674(m, nL)
	a = m.M
	b = m.StepsLeft
	if nM == 25542640 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn1062(m, nM)
	a = m.M
	b = m.StepsLeft
bD:
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = 25837860
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+80)))
	if xC&4 == 0 {
		goto ap
	}
	xD = *(*int32)(unsafe.Add(a, uint32(N)+92))
	nN = xD - 4
	xE = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = xE - 1
	*(*int32)(unsafe.Add(a, uint32(nN))) = nO
	if nO != 0 {
		goto ap
	}
	xF = *(*int32)(unsafe.Add(a, uint32(N)+92))
	nP = xF - 4
	if nP == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, nP)
	a = m.M
	b = m.StepsLeft
ap:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 25837860
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if xG&4 == 0 {
		goto aq
	}
	xH = *(*int32)(unsafe.Add(a, uint32(N)+28))
	nQ = xH - 4
	xI = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = xI - 1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nR
	if nR != 0 {
		goto aq
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(N)+28))
	nS = xJ - 4
	if nS == 25542640 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, nS)
	a = m.M
	b = m.StepsLeft
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25837860
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if xK&4 == 0 {
		goto v
	}
	xL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	nT = xL - 4
	xM = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = xM - 1
	*(*int32)(unsafe.Add(a, uint32(nT))) = nU
	if nU != 0 {
		goto v
	}
	xN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	nV = xN - 4
	if nV == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, nV)
	a = m.M
	b = m.StepsLeft
v:
	xO = *(*int32)(unsafe.Add(a, uint32(c)))
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+8))
	m.StepsLeft = b - 1
	m.T0[xP].(func(*base.Module, int32, int32))(m, c, c+4376)
	a = m.M
	b = m.StepsLeft
	if dv&1 != 0 {
		goto fO
	}
fP:
	if l2 != 0 {
		goto fQ
	}
fR:
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if xU == 1 {
		goto fS
	}
fT:
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bE = x0 + x1
	nW = 0
	da = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(bE == nW)|base.B2i32(da == 1) == nW {
		goto fU
	}
	if bE != 0 {
		goto fV
	}
	if da != 1 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 0
ar:
	V = *(*int32)(unsafe.Add(a, uint32(d)+72))
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if V|n6 == 0 {
		goto fX
	}
	fw = 0
	yh = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if V == fw {
		fz = fw
		goto bE
	}
	m.StepsLeft = b - 1
	W = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		fz = fw
		goto bE
	}
	yi = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(yi)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 34
	dc = W + 12
	*(*int32)(unsafe.Add(a, uint32(W))) = dc
	oQ = *(*int64)(unsafe.Add(a, uint32(V)+60))
	*(*int64)(unsafe.Add(a, uint32(W)+60)) = oQ
	zQ = *(*int64)(unsafe.Add(a, uint32(V)+68))
	*(*int64)(unsafe.Add(a, uint32(W)+68)) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(V)+76))
	*(*int64)(unsafe.Add(a, uint32(W)+76)) = zR
	yj = *(*int32)(unsafe.Add(a, uint32(V)+84))
	*(*int32)(unsafe.Add(a, uint32(W)+84)) = yj
	fx = base.I32_wrap_i64(oQ)
	if fx < 35 {
		goto fY
	}
	m.StepsLeft = b - 1
	bI = Fn1061(m, fx+12)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto bF
	}
	yk = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(yk)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	yl = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = yl
	zS = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = zS
	dd = bI
fZ:
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	ym = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = ym
	zT = *(*int64)(unsafe.Add(a, uint32(fy)))
	*(*int64)(unsafe.Add(a, uint32(dd))) = zT
	n7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if n7 == 0 {
		goto bF
	}
	n8 = 12
	base.MemoryCopy(m, dd+n8, fy+n8, n7)
bF:
	fz = W
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = n6
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	if bJ == 0 {
		goto bG
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if yn == 0 {
		goto bH
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if n9 == 25542640 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn1062(m, n9)
	a = m.M
	b = m.StepsLeft
bH:
	if bJ == 25542640 {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[447]))) = yh
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376]))) = fz
	yo = *(*int32)(unsafe.Add(a, uint32(c)))
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+8))
	m.StepsLeft = b - 1
	m.T0[yp].(func(*base.Module, int32, int32))(m, c, c+4380)
	a = m.M
	b = m.StepsLeft
	yq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(yq)
	if V == 0 {
		goto as
	}
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if yr == 0 {
		goto bI
	}
	oa = *(*int32)(unsafe.Add(a, uint32(V)))
	if oa == 25542640 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1062(m, oa)
	a = m.M
	b = m.StepsLeft
bI:
	if V == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
as:
	*(*int32)(unsafe.Add(a, uint32(bc))) = 25837860
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ys&4 == 0 {
		bK = c
		bf = d
		bL = X
		goto k
	}
	yt = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	ob = yt - 4
	yu = *(*int32)(unsafe.Add(a, uint32(ob)))
	oc = yu - 1
	*(*int32)(unsafe.Add(a, uint32(ob))) = oc
	if oc != 0 {
		bK = c
		bf = d
		bL = X
		goto k
	}
	yv = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	od = yv - 4
	if od == 25542640 {
		bK = c
		bf = d
		bL = X
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, od)
	a = m.M
	b = m.StepsLeft
	bK = c
	bf = d
	bL = X
k:
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = 25837860
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+148)))
	if yw&4 == 0 {
		goto at
	}
	yx = *(*int32)(unsafe.Add(a, uint32(p)+160))
	oe = yx - 4
	yy = *(*int32)(unsafe.Add(a, uint32(oe)))
	of = yy - 1
	*(*int32)(unsafe.Add(a, uint32(oe))) = of
	if of != 0 {
		goto at
	}
	yz = *(*int32)(unsafe.Add(a, uint32(p)+160))
	og = yz - 4
	if og == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, og)
	a = m.M
	b = m.StepsLeft
at:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = 25837860
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+84)))
	if yA&4 == 0 {
		goto au
	}
	yB = *(*int32)(unsafe.Add(a, uint32(p)+96))
	oh = yB - 4
	yC = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = yC - 1
	*(*int32)(unsafe.Add(a, uint32(oh))) = oi
	if oi != 0 {
		goto au
	}
	yD = *(*int32)(unsafe.Add(a, uint32(p)+96))
	oj = yD - 4
	if oj == 25542640 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, oj)
	a = m.M
	b = m.StepsLeft
au:
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	if yE == 0 {
		goto bJ
	}
	ok = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ok == 25542640 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, ok)
	a = m.M
	b = m.StepsLeft
bJ:
	fA = p + 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = 25879776
	ay = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	if ay != 0 {
		goto f0
	}
f1:
	fF = bf + 1592
	*(*int32)(unsafe.Add(a, uint32(fF))) = 25879776
	az = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if az != 0 {
		goto f2
	}
f3:
	oz = bK
	q = bf
	oA = bL
	goto b6
C:
	m.StepsLeft = b - 1
	o8 = Fn1018(m, bR)
	a = m.M
	b = m.StepsLeft
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = f4
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = d + 1417
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(f4)
	m.StepsLeft = b - 1
	o9 = Fn8440(m, d+1408, bR, o8, l3)
	a = m.M
	b = m.StepsLeft
	f5 = 25837860
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = f5
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = f5
	f6 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+84)) = uint16(f6)
	*(*uint16)(unsafe.Add(a, uint32(p)+148)) = uint16(f6)
	oP = 0
	*(*int64)(unsafe.Add(a, uint32(p)+92)) = oP
	*(*int64)(unsafe.Add(a, uint32(p)+156)) = oP
	m.StepsLeft = b - 1
	pa = Fn9506(m, bP)
	a = m.M
	b = m.StepsLeft
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2424)))
	if pb != 0 {
		goto f4
	}
f5:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2425)))
	if pd != 0 {
		goto f6
	}
f7:
	m.G0 = aM + 32
	goto co
ci:
	bR = d + 4015
	goto C
cj:
	o7 = *(*int32)(unsafe.Add(a, uint32(fY)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(o7)+4))
	if f2 != 0 {
		goto f8
	}
	f3 = 8637602
f9:
	bR = f3
	goto C
f8:
	f3 = f2
	goto f9
f4:
	m.StepsLeft = b - 1
	pc = Fn8750(m, d+1464, l1+516, 0)
	a = m.M
	b = m.StepsLeft
	goto f5
f6:
	m.StepsLeft = b - 1
	pe = Fn8750(m, d+1528, l1+580, 0)
	a = m.M
	b = m.StepsLeft
	goto f7
cp:
	dn = *(*int32)(unsafe.Add(a, uint32(au)+52))
	f7 = 0
	if base.B2i32(dn == f7)|base.B2i32(dn == 25542640) == f7 {
		goto ga
	}
gb:
	f8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if 0 < f8 {
		goto gc
	}
gd:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if ph == 0 {
		goto bK
	}
	gd = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if gd == 25542640 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn1062(m, gd)
	a = m.M
	b = m.StepsLeft
bK:
	if au != 25542640 {
		goto ge
	}
gf:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 0
	goto cq
ga:
	m.StepsLeft = b - 1
	Fn1062(m, dn)
	a = m.M
	b = m.StepsLeft
	goto gb
gc:
	do = 0
	f9 = f8
	ga = 0
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pf = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(pf+do)))
	gb = 0
	if base.B2i32(dp == gb)|base.B2i32(dp == 25542640) == gb {
		goto gh
	}
	dq = f9
gi:
	gc = ga + 1
	if gc < dq {
		do = do + 4
		f9 = dq
		ga = gc
		goto gg
	}
	goto gd
gh:
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
	pg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dq = pg
	goto gi
ge:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto gf
cr:
	ge = 65535
	dt = ge
	gh = bO
	gi = ge
	gj = 65534
	goto cw
cs:
	ds = gf
	goto ct
cu:
	gg = dr
	goto cv
cx:
	gk = 33548
	goto cy
cz:
	dw = gl | 32
	goto cA
cB:
	gm = d + 1612
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3992)))
	if gn != 0 {
		goto gj
	}
	gp = X
gk:
	if gn != 0 {
		goto gl
	}
	gq = 264
gm:
	pq = *(*int32)(unsafe.Add(a, uint32(gq+gm)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+20))
	m.StepsLeft = b - 1
	ps = m.T0[pr].(func(*base.Module, int32) int32)(m, gp)
	a = m.M
	b = m.StepsLeft
	if ps == 0 {
		dx = dw
		goto cD
	}
	goto cC
gj:
	gp = gm
	goto gk
gl:
	gq = 0
	goto gm
cE:
	aj = dx
	goto cF
cG:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(k)
	l = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = 25898020
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l
	gr = 25898992
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gr
	*(*uint16)(unsafe.Add(a, uint32(c)+220)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25899036
	*(*uint16)(unsafe.Add(a, uint32(c)+296)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = l
	gs = 25899080
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = gs
	*(*uint16)(unsafe.Add(a, uint32(c)+368)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 25899124
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 25899168
	gt = 25899212
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = gt
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+512)) = uint16(k)
	gu = 25899256
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(k)
	gv = 25899300
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+660)) = uint16(k)
	gw = 25899344
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = gw
	gx = 25900324
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+808)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+744)) = uint16(k)
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+892)) = bN
	*(*int64)(unsafe.Add(a, uint32(c)+884)) = bN
	*(*uint16)(unsafe.Add(a, uint32(c)+1048)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+984)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+908)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+980)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+968)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+904)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 25900464
	*(*int64)(unsafe.Add(a, uint32(c)+1124)) = bN
	*(*int64)(unsafe.Add(a, uint32(c)+1132)) = bN
	*(*uint16)(unsafe.Add(a, uint32(c)+1148)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1144)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1216)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1280)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1356)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1420)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1488)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1552)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1616)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1680)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1744)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1808)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1872)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+1936)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+2000)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+2064)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+2132)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = gr
	*(*int32)(unsafe.Add(a, uint32(c)+1212)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1276)) = l
	gy = 25899956
	*(*int32)(unsafe.Add(a, uint32(c)+1340)) = gy
	*(*int32)(unsafe.Add(a, uint32(c)+1352)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1416)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1484)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1676)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1740)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1804)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1868)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1932)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1996)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2060)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2124)) = c + 2133
	gz = 40
	*(*int32)(unsafe.Add(a, uint32(c)+2128)) = gz
	*(*int32)(unsafe.Add(a, uint32(c)+2176)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2496)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(h)
	Y = 3
	*(*int32)(unsafe.Add(a, uint32(c)+2476)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2472)) = c + 2484
	z = 25899784
	*(*int32)(unsafe.Add(a, uint32(c)+2452)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2436)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2420)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2388)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2372)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2356)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2340)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2324)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2308)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2292)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2228)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2212)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2196)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+2180)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+2133)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2548)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2532)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2528)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2524)) = c + 2536
	*(*uint16)(unsafe.Add(a, uint32(c)+2510)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2508)) = uint8(h)
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2504)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2500)) = c + 2510
	aa = 25898160
	*(*int32)(unsafe.Add(a, uint32(c)+2468)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+2520)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+2552)) = c + 2562
	*(*int32)(unsafe.Add(a, uint32(c)+2556)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2576)) = c + 2588
	*(*int32)(unsafe.Add(a, uint32(c)+2580)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2600)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2584)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+2562)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2560)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2652)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2636)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2632)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2628)) = c + 2640
	*(*uint16)(unsafe.Add(a, uint32(c)+2614)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2612)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2608)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2604)) = c + 2614
	*(*int32)(unsafe.Add(a, uint32(c)+2572)) = aa
	*(*uint8)(unsafe.Add(a, uint32(c)+2664)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+2666)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2688)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2624)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+2656)) = c + 2666
	*(*int32)(unsafe.Add(a, uint32(c)+2660)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2680)) = c + 2692
	*(*int32)(unsafe.Add(a, uint32(c)+2684)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2704)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2756)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2740)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2736)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2732)) = c + 2744
	*(*uint16)(unsafe.Add(a, uint32(c)+2718)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2716)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2712)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2708)) = c + 2718
	*(*int32)(unsafe.Add(a, uint32(c)+2676)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2792)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2788)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2784)) = c + 2796
	*(*uint16)(unsafe.Add(a, uint32(c)+2770)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2768)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2764)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2760)) = c + 2770
	*(*int32)(unsafe.Add(a, uint32(c)+2728)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+2860)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2844)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2840)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2836)) = c + 2848
	*(*uint16)(unsafe.Add(a, uint32(c)+2822)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2820)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2816)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2812)) = c + 2822
	*(*int32)(unsafe.Add(a, uint32(c)+2780)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+2912)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2892)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2888)) = c + 2900
	*(*uint16)(unsafe.Add(a, uint32(c)+2874)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2872)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2868)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2864)) = c + 2874
	*(*int32)(unsafe.Add(a, uint32(c)+2832)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+2964)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+2948)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2944)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2940)) = c + 2952
	*(*uint16)(unsafe.Add(a, uint32(c)+2926)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2924)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2920)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2916)) = c + 2926
	*(*int32)(unsafe.Add(a, uint32(c)+2884)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+3016)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+3000)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+2992)) = c + 3004
	*(*uint16)(unsafe.Add(a, uint32(c)+2978)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+2976)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+2972)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+2968)) = c + 2978
	*(*int32)(unsafe.Add(a, uint32(c)+2936)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+3068)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+3052)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+3048)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+3044)) = c + 3056
	*(*uint16)(unsafe.Add(a, uint32(c)+3030)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+3028)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+3024)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+3020)) = c + 3030
	*(*int32)(unsafe.Add(a, uint32(c)+2988)) = aa
	*(*uint16)(unsafe.Add(a, uint32(c)+3108)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3104)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3082)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+3080)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+3076)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+3072)) = c + 3082
	*(*int32)(unsafe.Add(a, uint32(c)+3040)) = aa
	*(*uint16)(unsafe.Add(a, uint32(c)+3184)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3180)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3100)) = gs
	*(*uint16)(unsafe.Add(a, uint32(c)+3260)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3256)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3176)) = gv
	*(*uint16)(unsafe.Add(a, uint32(c)+3336)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3332)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3252)) = gw
	*(*uint16)(unsafe.Add(a, uint32(c)+3408)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3404)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3328)) = gt
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[448]))) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = gz
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = c + 4265
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+4068)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+4064)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+4004)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+4000)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3940)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3936)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3876)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3872)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3812)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3808)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3748)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3744)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3684)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3680)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3620)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3616)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3552)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3548)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3488)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3484)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3472)) = gy
	*(*int32)(unsafe.Add(a, uint32(c)+3400)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[447]))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[449]))) = 25901196
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = 25901088
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = 25901232
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[450]))) = 25901160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = 25901124
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[446]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[445]))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = c + 4328
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[451]))) = uint8(h)
	goto cH
cI:
	gB = dy
	goto cJ
cK:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if pv&4 == 0 {
		goto av
	}
	pw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gD = pw - 4
	px = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = px - 1
	*(*int32)(unsafe.Add(a, uint32(gD))) = gE
	if gE != 0 {
		goto av
	}
	py = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gF = py - 4
	if gF == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
av:
	pz = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(pz)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	goto cL
cM:
	y4 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = y4
	if dA < 0 {
		goto gn
	}
gp:
	pK = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(pK)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	pL = *(*int32)(unsafe.Add(a, uint32(r)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = pL
	bg = c + 136
	goto l
gn:
	pJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = pJ
	goto gp
cN:
	gN = 78
	base.MemoryCopy(m, c+gN, d+gN, gM)
	goto cO
cP:
	gV = gU >> 5 << 1
	if gV == 0 {
		goto aP
	}
	base.MemoryCopy(m, c+3110, d+82, gV)
	goto aP
cQ:
	pV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+3112)) = pV
	goto cR
cS:
	g0 = gZ >> 5 << 1
	if g0 == 0 {
		goto aQ
	}
	base.MemoryCopy(m, c+3186, d+158, g0)
	goto aQ
cT:
	p3 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+3188)) = p3
	goto cU
cV:
	g5 = g4 >> 5 << 1
	if g5 == 0 {
		goto aR
	}
	base.MemoryCopy(m, c+3262, d+234, g5)
	goto aR
cW:
	qb = *(*int32)(unsafe.Add(a, uint32(g)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+3264)) = qb
	goto cX
cY:
	ha = g9 >> 5 << 1
	if ha == 0 {
		goto aS
	}
	base.MemoryCopy(m, c+3338, d+310, ha)
	goto aS
cZ:
	qj = *(*int32)(unsafe.Add(a, uint32(g)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+3340)) = qj
	goto c0
c1:
	hf = he >> 5 << 1
	if hf == 0 {
		goto aT
	}
	base.MemoryCopy(m, c+3410, d+382, hf)
	goto aT
c2:
	qq = *(*int32)(unsafe.Add(a, uint32(g)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+3412)) = qq
	goto c3
c4:
	bY = bT
	goto aU
c5:
	base.MemoryCopy(m, bX, bW, hg)
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = bZ
	bh = bY
	b1 = bV
	b2 = bU
	goto aV
c8:
	base.MemoryCopy(m, bW, b0, hj)
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(g)+1220)) = bh
	goto aW
db:
	base.MemoryCopy(m, b0, hk, hl)
	goto dc
de:
	dH = ak + 2484
	ht = hp << 2
	if ht == 0 {
		dI = dH
		goto aY
	}
	base.MemoryCopy(m, dH, dG, ht)
	dI = dH
	goto aY
df:
	dK = ak + 2510
	hB = hx << 1
	if hB == 0 {
		dL = dK
		goto a0
	}
	base.MemoryCopy(m, dK, dJ, hB)
	dL = dK
	goto a0
dg:
	J = dM
	goto dh
di:
	zs = *(*int64)(unsafe.Add(a, uint32(f)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+188)) = zs
	if 0 <= dO {
		goto g
	}
	ra = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = ra
	goto g
dj:
	base.MemoryCopy(m, f+182, f+54, hF)
	goto dk
dl:
	zt = *(*int64)(unsafe.Add(a, uint32(f)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+124)) = zt
	if 0 <= dQ {
		goto b
	}
	rg = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = rg
	goto b
dm:
	base.MemoryCopy(m, f+118, f+54, hJ)
	goto dn
do:
	hO = rt
	goto dp
dr:
	ru = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hR = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if hR < 0 {
		goto gq
	}
	hS = hR >> 5
gr:
	if 0 < hS {
		goto m
	}
	aF = b5
	goto c
gq:
	hS = ru
	goto gr
ds:
	ry = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hU = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if hU < 0 {
		goto gs
	}
	hV = hU >> 5
gt:
	if hV <= aA {
		aF = b5
		goto c
	}
	goto m
dt:
	rv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dS = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if dS < 0 {
		goto gu
	}
	dT = dS >> 5
gv:
	if base.B2i32(uint32(dT) <= uint32(aA))|base.B2i32(aA != dT-1) != 0 {
		goto m
	}
	rw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dS&2 != 0 {
		goto gw
	}
	hT = rw
gx:
	rx = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1+hT))))
	if rx != 39 {
		goto m
	}
	aF = 0
	goto c
gu:
	dT = rv
	goto gv
gw:
	hT = f + 246
	goto gx
gs:
	hV = ry
	goto gt
du:
	hY = rE
	goto dv
dx:
	rF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h1 = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if h1 < 0 {
		goto gy
	}
	h2 = h1 >> 5
gz:
	if 0 < h2 {
		goto n
	}
	aG = b6
	goto d
gy:
	h2 = rF
	goto gz
dy:
	rJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h4 = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if h4 < 0 {
		goto gA
	}
	h5 = h4 >> 5
gB:
	if h5 <= aB {
		aG = b6
		goto d
	}
	goto n
dz:
	rG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if dW < 0 {
		goto gC
	}
	dX = dW >> 5
gD:
	if base.B2i32(uint32(dX) <= uint32(aB))|base.B2i32(aB != dX-1) != 0 {
		goto n
	}
	rH = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dW&2 != 0 {
		goto gE
	}
	h3 = rH
gF:
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1+h3))))
	if rI != 39 {
		goto n
	}
	aG = 0
	goto d
gC:
	dX = rG
	goto gD
gE:
	h3 = f + 246
	goto gF
gA:
	h5 = rJ
	goto gB
dA:
	h8 = rP
	goto dB
dD:
	rQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ib = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ib < 0 {
		goto gG
	}
	ic = ib >> 5
gH:
	if 0 < ic {
		goto o
	}
	aH = b7
	goto e
gG:
	ic = rQ
	goto gH
dE:
	rU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ie = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ie < 0 {
		goto gI
	}
	ig = ie >> 5
gJ:
	if ig <= aC {
		aH = b7
		goto e
	}
	goto o
dF:
	rR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d0 = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if d0 < 0 {
		goto gK
	}
	d1 = d0 >> 5
gL:
	if base.B2i32(uint32(d1) <= uint32(aC))|base.B2i32(aC != d1-1) != 0 {
		goto o
	}
	rS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if d0&2 != 0 {
		goto gM
	}
	id = rS
gN:
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1+id))))
	if rT != 39 {
		goto o
	}
	aH = 0
	goto e
gK:
	d1 = rR
	goto gL
gM:
	id = f + 118
	goto gN
gI:
	ig = rU
	goto gJ
dG:
	ij = r0
	goto dH
dJ:
	r1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	im = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if im < 0 {
		goto gO
	}
	in = im >> 5
gP:
	if 0 < in {
		goto p
	}
	aJ = b8
	goto f
gO:
	in = r1
	goto gP
dK:
	r5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ip = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ip < 0 {
		goto gQ
	}
	iq = ip >> 5
gR:
	if iq <= aD {
		aJ = b8
		goto f
	}
	goto p
dL:
	r2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if d4 < 0 {
		goto gS
	}
	d5 = d4 >> 5
gT:
	if base.B2i32(uint32(d5) <= uint32(aD))|base.B2i32(aD != d5-1) != 0 {
		goto p
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if d4&2 != 0 {
		goto gU
	}
	io = r3
gV:
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1+io))))
	if r4 != 39 {
		goto p
	}
	aJ = 0
	goto f
gS:
	d5 = r2
	goto gT
gU:
	io = f + 118
	goto gV
gQ:
	iq = r5
	goto gR
dO:
	sr = *(*int32)(unsafe.Add(a, uint32(J)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+20))
	m.StepsLeft = b - 1
	st = m.T0[ss].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	if st == 0 {
		bv = al
		bw = ae
		bx = aK
		af = am
		goto r
	}
	su = *(*int32)(unsafe.Add(a, uint32(ap)+912))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(sw)+84)))
	if sx&65505 != 0 {
		bv = al
		bw = ae
		bx = aK
		af = am
		goto r
	}
	goto dP
dQ:
	iH = iG
	goto dR
dS:
	ea = I + 16
	iP = iN << 2
	if iP == 0 {
		eb = ea
		goto a2
	}
	base.MemoryCopy(m, ea, aT, iP)
	eb = ea
	goto a2
dT:
	*(*int32)(unsafe.Add(a, uint32(b9))) = ec
	sE = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+280)) = uint8(sE)
	*(*int32)(unsafe.Add(a, uint32(f)+276)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = aS
	goto a4
dU:
	base.MemoryCopy(m, iT, aS, iU)
	goto dV
dW:
	ed = K + 16
	i1 = iZ << 2
	if i1 == 0 {
		ee = ed
		goto a7
	}
	base.MemoryCopy(m, ed, aT, i1)
	ee = ed
	goto a7
dX:
	*(*int32)(unsafe.Add(a, uint32(cc))) = ef
	sM = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+280)) = uint8(sM)
	*(*int32)(unsafe.Add(a, uint32(f)+276)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = aS
	goto a9
dY:
	base.MemoryCopy(m, i5, aS, i6)
	goto dZ
d0:
	eg = K
	goto d1
d2:
	eh = I
	goto d3
P:
	a0 = al
	a1 = ae
	goto bb
d4:
	ja = ae
	goto d5
d6:
	if base.B2i32(ae == 0)|i9 != 0 {
		goto P
	}
	jb = 0
	sP = m.G0
	O = sP - 144
	m.G0 = O
	aU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if aU == jb {
		goto gW
	}
	ei = 0
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = ei + 2
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(ei+aU))))
	if sQ != 0 {
		ei = jc
		goto gX
	}
	jd = 1
	bi = (jc - 2) >> (uint(jd) % 32)
	if bi <= 1023 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = bi
	je = 65512
gZ:
	*(*int32)(unsafe.Add(a, uint32(O)+92)) = bi + jd
	*(*int32)(unsafe.Add(a, uint32(O)+96)) = aU
	jf = bi
	bj = je
g0:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(ae+32)))
	if aV != 0 {
		goto g1
	}
	jj = O + 12
	aW = 2
g2:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aV
	if bj&1 != 0 {
		goto g3
	}
	jk = 0
	if aW&1 != 0 {
		ce = jk
		goto aw
	}
	jl = base.I32_extend16_s(bj)
	if jl < 0 {
		goto g4
	}
	ek = jl >> 5
g5:
	jm = base.I32_extend16_s(aW)
	if jm < 0 {
		goto g6
	}
	jn = jm >> 5
g7:
	if ek != jn {
		ce = jk
		goto aw
	}
	if bj&2 != 0 {
		goto g8
	}
	jo = aU
g9:
	if aW&2 != 0 {
		goto ha
	}
	jp = aV
hb:
	m.StepsLeft = b - 1
	sS = Fn1011(m, jo, jp, ek<<1)
	a = m.M
	b = m.StepsLeft
	ce = base.B2i32(sS == 0)
aw:
	if aW&4 == 0 {
		goto bL
	}
	el = aV - 4
	sT = *(*int32)(unsafe.Add(a, uint32(el)))
	jq = sT - 1
	*(*int32)(unsafe.Add(a, uint32(el))) = jq
	if jq != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
bL:
	if bj&4 == 0 {
		goto bM
	}
	em = aU - 4
	sU = *(*int32)(unsafe.Add(a, uint32(em)))
	jr = sU - 1
	*(*int32)(unsafe.Add(a, uint32(em))) = jr
	if jr != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
bM:
	m.G0 = O + 144
	if ce == 0 {
		goto P
	}
	goto d7
gW:
	jf = jb
	bj = 2
	goto g0
gY:
	je = bi<<5 | 8
	goto gZ
g1:
	ej = 0
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = ej + 2
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(ej+aV))))
	if sR != 0 {
		ej = jg
		goto hc
	}
	jh = 1
	bk = (jg - 2) >> (uint(jh) % 32)
	if bk <= 1023 {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = bk
	ji = 65512
he:
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = bk + jh
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = aV
	jj = bk
	aW = ji
	goto g2
hd:
	ji = bk<<5 | 8
	goto he
g3:
	ce = aW & 1
	goto aw
g4:
	ek = jf
	goto g5
g6:
	jn = jj
	goto g7
g8:
	jo = O + 86
	goto g9
ha:
	jp = O + 22
	goto hb
d8:
	cl = 0
	cm = ae
	cn = am
	goto R
d9:
	jy = ju
	bm = 2
	goto ed
eb:
	jx = bl<<5 | 8
	goto ec
ee:
	eo = 0
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = eo + 2
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(eo+aY))))
	if sX != 0 {
		eo = jz
		goto hf
	}
	jA = 1
	bn = (jz - 2) >> (uint(jA) % 32)
	if bn <= 1023 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bn
	jB = 65512
hh:
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = bn + jA
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = aY
	jC = bn
	aZ = jB
	goto ef
hg:
	jB = bn<<5 | 8
	goto hh
eg:
	cf = aZ & 1
	goto Q
eh:
	ep = jy
	goto ei
ej:
	jG = jC
	goto ek
el:
	jH = P + 86
	goto em
en:
	jI = P + 22
	goto eo
be:
	cl = a0
	cm = a1
	cn = kn
	goto R
ep:
	jO = 0
	s1 = m.G0
	Q = s1 - 144
	m.G0 = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a2 == jO {
		goto hi
	}
	et = 0
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = et + 2
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(et+a2))))
	if s2 != 0 {
		et = jP
		goto hj
	}
	jQ = 1
	bo = (jP - 2) >> (uint(jQ) % 32)
	if bo <= 1023 {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = bo
	jR = 65512
hl:
	*(*int32)(unsafe.Add(a, uint32(Q)+92)) = bo + jQ
	*(*int32)(unsafe.Add(a, uint32(Q)+96)) = a2
	jS = bo
	bp = jR
hm:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+32)))
	if a3 != 0 {
		goto hn
	}
	jW = Q + 12
	a4 = 2
ho:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	if bp&1 != 0 {
		goto hp
	}
	jX = 0
	if a4&1 != 0 {
		ci = jX
		goto ax
	}
	jY = base.I32_extend16_s(bp)
	if jY < 0 {
		goto hq
	}
	ev = jY >> 5
hr:
	jZ = base.I32_extend16_s(a4)
	if jZ < 0 {
		goto hs
	}
	j0 = jZ >> 5
ht:
	if ev != j0 {
		ci = jX
		goto ax
	}
	if bp&2 != 0 {
		goto hu
	}
	j1 = a2
hv:
	if a4&2 != 0 {
		goto hw
	}
	j2 = a3
hx:
	m.StepsLeft = b - 1
	s4 = Fn1011(m, j1, j2, ev<<1)
	a = m.M
	b = m.StepsLeft
	ci = base.B2i32(s4 == 0)
ax:
	if a4&4 == 0 {
		goto bN
	}
	ew = a3 - 4
	s5 = *(*int32)(unsafe.Add(a, uint32(ew)))
	j3 = s5 - 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = j3
	if j3 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn1062(m, ew)
	a = m.M
	b = m.StepsLeft
bN:
	if bp&4 == 0 {
		goto bO
	}
	ex = a2 - 4
	s6 = *(*int32)(unsafe.Add(a, uint32(ex)))
	j4 = s6 - 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = j4
	if j4 != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
bO:
	m.G0 = Q + 144
	if ci != 0 {
		br = ch
		goto bg
	}
	ey = ap + ch<<4
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = I
	br = am + 2
	goto bg
hi:
	jS = jO
	bp = 2
	goto hm
hk:
	jR = bo<<5 | 8
	goto hl
hn:
	eu = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = eu + 2
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(eu+a3))))
	if s3 != 0 {
		eu = jT
		goto hy
	}
	jU = 1
	bq = (jT - 2) >> (uint(jU) % 32)
	if bq <= 1023 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bq
	jV = 65512
hA:
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = bq + jU
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = a3
	jW = bq
	a4 = jV
	goto ho
hz:
	jV = bq<<5 | 8
	goto hA
hp:
	ci = a4 & 1
	goto ax
hq:
	ev = jS
	goto hr
hs:
	j0 = jW
	goto ht
hu:
	j1 = Q + 86
	goto hv
hw:
	j2 = Q + 22
	goto hx
eq:
	ka = j6
	bt = 2
	goto eu
es:
	j9 = bs<<5 | 8
	goto et
ev:
	eB = 0
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = eB + 2
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(eB+a6))))
	if s9 != 0 {
		eB = kb
		goto hB
	}
	kc = 1
	bu = (kb - 2) >> (uint(kc) % 32)
	if bu <= 1023 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = bu
	kd = 65512
hD:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = bu + kc
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = a6
	ke = bu
	a7 = kd
	goto ew
hC:
	kd = bu<<5 | 8
	goto hD
ex:
	cj = a7 & 1
	goto S
ey:
	eC = ka
	goto ez
eA:
	ki = ke
	goto eB
eC:
	kj = R + 86
	goto eD
eE:
	kk = R + 22
	goto eF
eG:
	a8 = 0
	eG = 1
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = 0
	a9 = ap + eG<<4
	ba = a9 - 12
	kp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if kp == ko {
		ct = a8
		cu = ko
		goto ay
	}
	co = *(*int32)(unsafe.Add(a, uint32(kp)+32))
	if co == 0 {
		eI = a8
		cq = 2
		goto bP
	}
	eH = 0
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = eH + 2
	td = int32(*(*uint16)(unsafe.Add(a, uint32(eH+co))))
	if td != 0 {
		eH = kq
		goto hF
	}
	cp = (kq - 2) >> 1
	if 1023 < cp {
		eI = cp
		cq = 65512
		goto bP
	}
	eI = cp
	cq = cp<<5 | 8
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = co
	kr = base.I32_extend16_s(cq)
	if kr < 0 {
		goto hG
	}
	cr = kr >> 5
hH:
	if cq&4 == 0 {
		ct = f + 28
		cu = cr
		goto ay
	}
	eJ = co - 4
	te = *(*int32)(unsafe.Add(a, uint32(eJ)))
	cs = te - 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cs
	if cs != 0 {
		ct = cs
		cu = cr
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
	ct = cs
	cu = cr
ay:
	eK = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if eK == 0 {
		goto hI
	}
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+32))
	if cv == 0 {
		eM = eK
		by = 2
		goto bQ
	}
	eL = 0
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = eL + 2
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(eL+cv))))
	if tf != 0 {
		eL = ks
		goto hJ
	}
	cw = (ks - 2) >> 1
	if 1023 < cw {
		eM = cw
		by = 65512
		goto bQ
	}
	eM = cw
	by = cw<<5 | 8
bQ:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cv
	kt = base.I32_extend16_s(by)
	if kt < 0 {
		goto hK
	}
	cx = kt >> 5
hL:
	if by&4 == 0 {
		aL = by
		cy = cx
		goto az
	}
	bz = cv - 4
	tg = *(*int32)(unsafe.Add(a, uint32(bz)))
	ku = tg - 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ku
	if ku != 0 {
		aL = bz
		cy = cx
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	aL = bz
	cy = cx
az:
	bA = a9 + 4
	if cy != cu {
		goto hM
	}
	eU = 0
	kC = a9 - 8
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	if kD == eU {
		bB = aL
		cQ = eU
		goto aA
	}
	cL = *(*int32)(unsafe.Add(a, uint32(kD)+32))
	if cL == 0 {
		eW = aL
		cN = 2
		goto bR
	}
	eV = 0
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = eV + 2
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(eV+cL))))
	if tl != 0 {
		eV = kE
		goto hN
	}
	cM = (kE - 2) >> 1
	if 1023 < cM {
		eW = cM
		cN = 65512
		goto bR
	}
	eW = cM
	cN = cM<<5 | 8
bR:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cL
	kF = base.I32_extend16_s(cN)
	if kF < 0 {
		goto hO
	}
	cO = kF >> 5
hP:
	if cN&4 == 0 {
		bB = f + 12
		cQ = cO
		goto aA
	}
	eX = cL - 4
	tm = *(*int32)(unsafe.Add(a, uint32(eX)))
	cP = tm - 1
	*(*int32)(unsafe.Add(a, uint32(eX))) = cP
	if cP != 0 {
		bB = cP
		cQ = cO
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	bB = cP
	cQ = cO
aA:
	kG = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if kG == 0 {
		bC = bB
		cW = eU
		goto aB
	}
	cR = *(*int32)(unsafe.Add(a, uint32(kG)+32))
	if cR == 0 {
		eZ = bB
		cT = 2
		goto bS
	}
	eY = 0
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = eY + 2
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(eY+cR))))
	if tn != 0 {
		eY = kH
		goto hQ
	}
	cS = (kH - 2) >> 1
	if 1023 < cS {
		eZ = cS
		cT = 65512
		goto bS
	}
	eZ = cS
	cT = cS<<5 | 8
bS:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cR
	kI = base.I32_extend16_s(cT)
	if kI < 0 {
		goto hR
	}
	cU = kI >> 5
hS:
	if cT&4 == 0 {
		bC = f + 8
		cW = cU
		goto aB
	}
	e0 = cR - 4
	to = *(*int32)(unsafe.Add(a, uint32(e0)))
	cV = to - 1
	*(*int32)(unsafe.Add(a, uint32(e0))) = cV
	if cV != 0 {
		bC = cV
		cW = cU
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
	bC = cV
	cW = cU
aB:
	if cQ == cW {
		bD = a8
		goto aC
	}
	e1 = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(kC)))
	if kJ == e1 {
		c2 = bC
		c3 = e1
		goto aD
	}
	cX = *(*int32)(unsafe.Add(a, uint32(kJ)+32))
	if cX == 0 {
		e3 = bC
		cZ = 2
		goto bT
	}
	e2 = 0
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = e2 + 2
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(e2+cX))))
	if tp != 0 {
		e2 = kK
		goto hT
	}
	cY = (kK - 2) >> 1
	if 1023 < cY {
		e3 = cY
		cZ = 65512
		goto bT
	}
	e3 = cY
	cZ = cY<<5 | 8
bT:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cX
	kL = base.I32_extend16_s(cZ)
	if kL < 0 {
		goto hU
	}
	c0 = kL >> 5
hV:
	kM = 4
	if cZ&kM == 0 {
		c2 = f + kM
		c3 = c0
		goto aD
	}
	e4 = cX - 4
	tq = *(*int32)(unsafe.Add(a, uint32(e4)))
	c1 = tq - 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = c1
	if c1 != 0 {
		c2 = c1
		c3 = c0
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	c2 = c1
	c3 = c0
aD:
	kN = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if kN == 0 {
		c8 = e1
		goto aE
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(kN)+32))
	if c4 == 0 {
		e6 = c2
		c6 = 2
		goto bU
	}
	e5 = 0
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = e5 + 2
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(e5+c4))))
	if tr != 0 {
		e5 = kO
		goto hW
	}
	c5 = (kO - 2) >> 1
	if 1023 < c5 {
		e6 = c5
		c6 = 65512
		goto bU
	}
	e6 = c5
	c6 = c5<<5 | 8
bU:
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	kP = base.I32_extend16_s(c6)
	if kP < 0 {
		goto hX
	}
	c7 = kP >> 5
hY:
	if c6&4 == 0 {
		c8 = c7
		goto aE
	}
	e7 = c4 - 4
	ts = *(*int32)(unsafe.Add(a, uint32(e7)))
	kQ = ts - 1
	*(*int32)(unsafe.Add(a, uint32(e7))) = kQ
	if kQ != 0 {
		c8 = c7
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, e7)
	a = m.M
	b = m.StepsLeft
	c8 = c7
aE:
	if c8 < c3 {
		bD = a8
		goto aC
	}
hZ:
	zC = *(*int64)(unsafe.Add(a, uint32(bA)))
	zD = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = zD
	*(*int64)(unsafe.Add(a, uint32(ba))) = zC
	tt = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	tu = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = tu
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = tt
	bD = 1
aC:
	kR = 1
	e8 = eG + kR
	kS = base.B2i32(e8 != af)
	if e8 != af {
		goto h0
	}
	kT = kR
h1:
	if kS|bD&1 != 0 {
		a8 = kS & bD
		eG = kT
		goto hE
	}
	goto eH
hG:
	cr = eI
	goto hH
hI:
	aL = ct
	cy = 0
	goto az
hK:
	cx = eM
	goto hL
hM:
	eN = 0
	kv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if kv == eN {
		cE = aL
		cF = eN
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(kv)+32))
	if cz == 0 {
		eP = aL
		cB = 2
		goto bV
	}
	eO = 0
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = eO + 2
	th = int32(*(*uint16)(unsafe.Add(a, uint32(eO+cz))))
	if th != 0 {
		eO = kw
		goto h2
	}
	cA = (kw - 2) >> 1
	if 1023 < cA {
		eP = cA
		cB = 65512
		goto bV
	}
	eP = cA
	cB = cA<<5 | 8
bV:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cz
	kx = base.I32_extend16_s(cB)
	if kx < 0 {
		goto h3
	}
	cC = kx >> 5
h4:
	if cB&4 == 0 {
		cE = f + 20
		cF = cC
		goto aF
	}
	eQ = cz - 4
	ti = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cD = ti - 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cD
	if cD != 0 {
		cE = cD
		cF = cC
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, eQ)
	a = m.M
	b = m.StepsLeft
	cE = cD
	cF = cC
aF:
	ky = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ky == 0 {
		cK = eN
		goto aG
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ky)+32))
	if cG == 0 {
		eS = cE
		cI = 2
		goto bW
	}
	eR = 0
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = eR + 2
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(eR+cG))))
	if tj != 0 {
		eR = kz
		goto h5
	}
	cH = (kz - 2) >> 1
	if 1023 < cH {
		eS = cH
		cI = 65512
		goto bW
	}
	eS = cH
	cI = cH<<5 | 8
bW:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cG
	kA = base.I32_extend16_s(cI)
	if kA < 0 {
		goto h6
	}
	cJ = kA >> 5
h7:
	if cI&4 == 0 {
		cK = cJ
		goto aG
	}
	eT = cG - 4
	tk = *(*int32)(unsafe.Add(a, uint32(eT)))
	kB = tk - 1
	*(*int32)(unsafe.Add(a, uint32(eT))) = kB
	if kB != 0 {
		cK = cJ
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	cK = cJ
aG:
	if cF <= cK {
		goto hZ
	}
	bD = a8
	goto aC
h3:
	cC = eP
	goto h4
h6:
	cJ = eS
	goto h7
hO:
	cO = eW
	goto hP
hR:
	cU = eZ
	goto hS
hU:
	c0 = e3
	goto hV
hX:
	c7 = e6
	goto hY
h0:
	kT = e8
	goto h1
eI:
	bb = ap
	kW = kV
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tv = *(*int32)(unsafe.Add(a, uint32(c)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+8))
	m.StepsLeft = b - 1
	m.T0[tw].(func(*base.Module, int32, int32))(m, c, bb)
	a = m.M
	b = m.StepsLeft
	tx = *(*int32)(unsafe.Add(a, uint32(c)))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+8))
	m.StepsLeft = b - 1
	m.T0[ty].(func(*base.Module, int32, int32))(m, c, bb+16)
	a = m.M
	b = m.StepsLeft
	tz = *(*int32)(unsafe.Add(a, uint32(c)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+8))
	m.StepsLeft = b - 1
	m.T0[tA].(func(*base.Module, int32, int32))(m, c, bb+32)
	a = m.M
	b = m.StepsLeft
	tB = *(*int32)(unsafe.Add(a, uint32(c)))
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+8))
	m.StepsLeft = b - 1
	m.T0[tC].(func(*base.Module, int32, int32))(m, c, bb+48)
	a = m.M
	b = m.StepsLeft
	e9 = kW + 4
	if af&-4 != e9 {
		bb = bb - -64
		kW = e9
		goto h8
	}
	if kU == 0 {
		goto bj
	}
	kX = e9
	goto eJ
eL:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3992)))
	if k3 != 0 {
		goto h9
	}
	k4 = X
ia:
	if k3 != 0 {
		goto ib
	}
	k5 = 264
ic:
	tJ = *(*int32)(unsafe.Add(a, uint32(k5+dM)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+20))
	m.StepsLeft = b - 1
	tL = m.T0[tK].(func(*base.Module, int32) int32)(m, k4)
	a = m.M
	b = m.StepsLeft
	if tL == 0 {
		goto eN
	}
	goto eM
h9:
	k4 = dM
	goto ia
ib:
	k5 = 0
	goto ic
eO:
	k9 = k7
	goto eP
eQ:
	la = 0
	goto eR
eS:
	lf = le >> 5 << 1
	if lf == 0 {
		goto bk
	}
	base.MemoryCopy(m, c+442, ag+10, lf)
	goto bk
eT:
	tX = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = tX
	goto eU
eV:
	ll = lj
	goto eW
eX:
	lm = 0
	goto eY
eZ:
	lr = lq >> 5 << 1
	if lr == 0 {
		goto bl
	}
	base.MemoryCopy(m, c+514, ah+10, lr)
	goto bl
e0:
	ud = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = ud
	goto e1
e2:
	lz = ly >> 5 << 1
	if lz == 0 {
		goto bm
	}
	base.MemoryCopy(m, c+586, S+10, lz)
	goto bm
e3:
	uq = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = uq
	goto e4
e5:
	lH = lG >> 5 << 1
	if lH == 0 {
		goto bn
	}
	base.MemoryCopy(m, c+222, T+10, lH)
	goto bn
e6:
	uE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = uE
	goto e7
e8:
	lP = lO >> 5 << 1
	if lP == 0 {
		goto bo
	}
	base.MemoryCopy(m, c+662, U+10, lP)
	goto bo
e9:
	uS = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = uS
	goto fa
fb:
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if u4&4 == 0 {
		goto aH
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	lV = u5 - 4
	u6 = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = u6 - 1
	*(*int32)(unsafe.Add(a, uint32(lV))) = lW
	if lW != 0 {
		goto aH
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	lX = u7 - 4
	if lX == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, lX)
	a = m.M
	b = m.StepsLeft
aH:
	u8 = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(u8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	goto fc
fd:
	l6 = l5 >> 5 << 1
	if l6 == 0 {
		goto bp
	}
	base.MemoryCopy(m, c+298, d+78, l6)
	goto bp
fe:
	ve = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = ve
	goto ff
fg:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if vp&4 == 0 {
		goto aI
	}
	vq = *(*int32)(unsafe.Add(a, uint32(v)+20))
	mc = vq - 4
	vr = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = vr - 1
	*(*int32)(unsafe.Add(a, uint32(mc))) = md
	if md != 0 {
		goto aI
	}
	vs = *(*int32)(unsafe.Add(a, uint32(v)+20))
	me = vs - 4
	if me == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, me)
	a = m.M
	b = m.StepsLeft
aI:
	vt = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(vt)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	goto fh
fi:
	mj = mi >> 5 << 1
	if mj == 0 {
		goto bq
	}
	base.MemoryCopy(m, c+150, d+78, mj)
	goto bq
fj:
	vz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = vz
	goto fk
fl:
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if vO&4 == 0 {
		goto aJ
	}
	vP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	mo = vP - 4
	vQ = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = vQ - 1
	*(*int32)(unsafe.Add(a, uint32(mo))) = mp
	if mp != 0 {
		goto aJ
	}
	vR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	mq = vR - 4
	if mq == 25542640 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, mq)
	a = m.M
	b = m.StepsLeft
aJ:
	vS = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(vS)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	goto fm
fn:
	mv = mu >> 5 << 1
	if mv == 0 {
		goto br
	}
	base.MemoryCopy(m, c+370, d+78, mv)
	goto br
fo:
	vY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = vY
	goto fp
fq:
	fl = mz << 6
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = fl + fj
	*(*int32)(unsafe.Add(a, uint32(fm+-64))) = 25837860
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(fm-60))))
	if wc&4 == 0 {
		goto aK
	}
	mA = fm - 48
	wd = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = wd - 4
	we = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = we - 1
	*(*int32)(unsafe.Add(a, uint32(mB))) = mC
	if mC != 0 {
		goto aK
	}
	wf = *(*int32)(unsafe.Add(a, uint32(mA)))
	mD = wf - 4
	if mD == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, mD)
	a = m.M
	b = m.StepsLeft
aK:
	mE = fl + -64
	if mE != 0 {
		fl = mE
		goto id
	}
	goto fr
fs:
	wp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if wp <= 0 {
		goto v
	}
	goto ft
fu:
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if wu&4 == 0 {
		goto aL
	}
	wv = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	mS = wv - 4
	ww = *(*int32)(unsafe.Add(a, uint32(mS)))
	mT = ww - 1
	*(*int32)(unsafe.Add(a, uint32(mS))) = mT
	if mT != 0 {
		goto aL
	}
	wx = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	mU = wx - 4
	if mU == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, mU)
	a = m.M
	b = m.StepsLeft
aL:
	wy = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+8)) = uint16(wy)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = 0
	goto fv
fw:
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+316)))
	if wG&4 == 0 {
		goto aM
	}
	wH = *(*int32)(unsafe.Add(a, uint32(i)+328))
	m1 = wH - 4
	wI = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = wI - 1
	*(*int32)(unsafe.Add(a, uint32(m1))) = m2
	if m2 != 0 {
		goto aM
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(i)+328))
	m3 = wJ - 4
	if m3 == 25542640 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, m3)
	a = m.M
	b = m.StepsLeft
aM:
	wK = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+316)) = uint16(wK)
	*(*int64)(unsafe.Add(a, uint32(i)+324)) = 0
	goto fx
fy:
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+380)))
	if wO&4 == 0 {
		goto aN
	}
	wP = *(*int32)(unsafe.Add(a, uint32(i)+392))
	m5 = wP - 4
	wQ = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = wQ - 1
	*(*int32)(unsafe.Add(a, uint32(m5))) = m6
	if m6 != 0 {
		goto aN
	}
	wR = *(*int32)(unsafe.Add(a, uint32(i)+392))
	m7 = wR - 4
	if m7 == 25542640 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, m7)
	a = m.M
	b = m.StepsLeft
aN:
	wS = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+380)) = uint16(wS)
	*(*int64)(unsafe.Add(a, uint32(i)+388)) = 0
	goto fz
fA:
	nc = nb >> 5 << 1
	if nc == 0 {
		goto bw
	}
	base.MemoryCopy(m, c+910, d+78, nc)
	goto bw
fB:
	wY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+912)) = wY
	goto fC
fD:
	nh = ng >> 5 << 1
	if nh == 0 {
		goto bx
	}
	base.MemoryCopy(m, c+1150, d+318, nh)
	goto bx
fE:
	w5 = *(*int32)(unsafe.Add(a, uint32(i)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+1152)) = w5
	goto fF
fG:
	nm = nl >> 5 << 1
	if nm == 0 {
		goto by
	}
	base.MemoryCopy(m, c+1218, d+386, nm)
	goto by
fH:
	xc = *(*int32)(unsafe.Add(a, uint32(i)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+1220)) = xc
	goto fI
fJ:
	nr = nq >> 5 << 1
	if nr == 0 {
		goto bz
	}
	base.MemoryCopy(m, c+1282, d+450, nr)
	goto bz
fK:
	xi = *(*int32)(unsafe.Add(a, uint32(i)+384))
	*(*int32)(unsafe.Add(a, uint32(c)+1284)) = xi
	goto fL
fM:
	fu = nB << 6
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = fu + fs
	*(*int32)(unsafe.Add(a, uint32(fv+-64))) = 25837860
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(fv-60))))
	if xy&4 == 0 {
		goto aO
	}
	nC = fv - 48
	xz = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = xz - 4
	xA = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = xA - 1
	*(*int32)(unsafe.Add(a, uint32(nD))) = nE
	if nE != 0 {
		goto aO
	}
	xB = *(*int32)(unsafe.Add(a, uint32(nC)))
	nF = xB - 4
	if nF == 25542640 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1062(m, nF)
	a = m.M
	b = m.StepsLeft
aO:
	nG = fu + -64
	if nG != 0 {
		fu = nG
		goto ie
	}
	goto fN
fO:
	xQ = *(*int32)(unsafe.Add(a, uint32(c)))
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+8))
	m.StepsLeft = b - 1
	m.T0[xR].(func(*base.Module, int32, int32))(m, c, c+4360)
	a = m.M
	b = m.StepsLeft
	goto fP
fQ:
	xS = *(*int32)(unsafe.Add(a, uint32(c)))
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+8))
	m.StepsLeft = b - 1
	m.T0[xT].(func(*base.Module, int32, int32))(m, c, c+4364)
	a = m.M
	b = m.StepsLeft
	goto fR
fS:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	xW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	xX = xV | base.B2i32(xW != 0)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[452]))) = uint8(xX)
	xY = *(*int32)(unsafe.Add(a, uint32(c)))
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+8))
	m.StepsLeft = b - 1
	m.T0[xZ].(func(*base.Module, int32, int32))(m, c, c+4368)
	a = m.M
	b = m.StepsLeft
	goto fT
fU:
	aw = d + 68
	x2 = m.G0
	bF = x2 - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 0
	m.StepsLeft = b - 1
	x = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
i:
	m.G0 = bF + 16
	goto ar
ih:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = nY
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if x8 == 0 {
		goto bX
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if n0 == 25542640 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn1062(m, n0)
	a = m.M
	b = m.StepsLeft
bX:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto i
ig:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+84)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = db
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(x)+60)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 34
	*(*int64)(unsafe.Add(a, uint32(x)+72)) = 3
	nX = 12
	*(*int32)(unsafe.Add(a, uint32(x))) = x + nX
	m.StepsLeft = b - 1
	Fn9894(m, x, base.F64_convert_i32_s(da), bF+nX)
	a = m.M
	b = m.StepsLeft
	nY = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if db < nY {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aw))) = bE
	nZ = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn9903(m, nZ, nZ, x+60)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	x3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if x3 != 1 {
		goto i
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+9)))
	if x4 != 1 {
		goto i
	}
	x5 = int32(*(*int8)(unsafe.Add(a, uint32(bd)+8)))
	if x5 < 0 {
		goto i
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x6 + bE
	if bd == 25542640 {
		goto bY
	}
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if x7 == 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
bY:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	goto i
fV:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bE
	goto ar
fW:
	ax = d + 68
	x9 = m.G0
	bG = x9 - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 0
	m.StepsLeft = b - 1
	y = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(ax))) = 0
j:
	m.G0 = bG + 16
	goto ar
ij:
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = n2
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = n4
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if yf == n4 {
		goto bZ
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if n5 == 25542640 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, n5)
	a = m.M
	b = m.StepsLeft
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto j
ii:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+84)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = bH
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(y)+60)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 34
	*(*int64)(unsafe.Add(a, uint32(y)+72)) = 3
	n1 = 12
	*(*int32)(unsafe.Add(a, uint32(y))) = y + n1
	m.StepsLeft = b - 1
	Fn9894(m, y, base.F64_convert_i32_s(da), bG+n1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH
	n2 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if bH < n2 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = y
	n3 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn9903(m, n3, n3, y+60)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	ya = *(*int32)(unsafe.Add(a, uint32(be)))
	if ya != 1 {
		goto j
	}
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(be)+9)))
	if yb != 1 {
		goto j
	}
	yc = int32(*(*int8)(unsafe.Add(a, uint32(be)+8)))
	if yc < 0 {
		goto j
	}
	yd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(ax))) = yd
	if be == 25542640 {
		goto b0
	}
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ye == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
b0:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 0
	goto j
fX:
	yg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(yg)
	goto as
fY:
	dd = dc
	goto fZ
f0:
	fB = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	ol = 0
	if base.B2i32(fB == ol)|base.B2i32(fB == 25542640) == ol {
		goto ik
	}
il:
	om = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if 0 < om {
		goto im
	}
in:
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if yH == 0 {
		goto b1
	}
	or = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if or == 25542640 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn1062(m, or)
	a = m.M
	b = m.StepsLeft
b1:
	if ay != 25542640 {
		goto io
	}
ip:
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = 0
	goto f1
ik:
	m.StepsLeft = b - 1
	Fn1062(m, fB)
	a = m.M
	b = m.StepsLeft
	goto il
im:
	fC = 0
	on = om
	oo = 0
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yF = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(yF+fC)))
	op = 0
	if base.B2i32(fD == op)|base.B2i32(fD == 25542640) == op {
		goto ir
	}
	fE = on
is:
	oq = oo + 1
	if oq < fE {
		fC = fC + 4
		on = fE
		oo = oq
		goto iq
	}
	goto in
ir:
	m.StepsLeft = b - 1
	Fn1062(m, fD)
	a = m.M
	b = m.StepsLeft
	yG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fE = yG
	goto is
io:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto ip
f2:
	fG = *(*int32)(unsafe.Add(a, uint32(az)+52))
	os = 0
	if base.B2i32(fG == os)|base.B2i32(fG == 25542640) == os {
		goto it
	}
iu:
	ot = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if 0 < ot {
		goto iv
	}
iw:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if yK == 0 {
		goto b2
	}
	oy = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if oy == 25542640 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn1062(m, oy)
	a = m.M
	b = m.StepsLeft
b2:
	if az != 25542640 {
		goto ix
	}
iy:
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = 0
	goto f3
it:
	m.StepsLeft = b - 1
	Fn1062(m, fG)
	a = m.M
	b = m.StepsLeft
	goto iu
iv:
	fH = 0
	ou = ot
	ov = 0
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(yI+fH)))
	ow = 0
	if base.B2i32(fI == ow)|base.B2i32(fI == 25542640) == ow {
		goto iA
	}
	fJ = ou
iB:
	ox = ov + 1
	if ox < fJ {
		fH = fH + 4
		ou = fJ
		ov = ox
		goto iz
	}
	goto iw
iA:
	m.StepsLeft = b - 1
	Fn1062(m, fI)
	a = m.M
	b = m.StepsLeft
	yJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fJ = yJ
	goto iB
ix:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto iy
b7:
	m.StepsLeft = b - 1
	Fn1062(m, fK)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, fL)
	a = m.M
	b = m.StepsLeft
	goto ca
}
