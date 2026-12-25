//go:build !arm64 && !amd64

package p26

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p25"
	"unsafe"
)

func Fn2187(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var va, e, hL, mx, hM, my, hN, mz, hO, mA, hP, mB, hQ, mC, hR, mD int32
	var hS, mE, hT, mF, hU, mG, hV, mH, hW, mI, hX, mJ, hY, mK, hZ, mL int32
	var i, g, c, mM, vb, h0, z, mN, h1, mO, mP, h2, mQ, mR, h3, mS int32
	var mT, h4, mU, mV, h5, mW, mX, h6, mY, mZ, h7, m0, m1, h8, m2, m3 int32
	var D, l, m4, dp, a6, dq, dr, ds, m5, A, vc, vd, ve, vf, vg, vh int32
	var vi, vj, m6, h9, m7, m8, dt, du, m9, dv, na, dw, dx, vk, vl, nb int32
	var nc, vm, nd, a7, ia, ne, nf, dy, ng, a8, a9, vn, vo, nh, ba, ni int32
	var bb, vp, bc, nj, nk, ib, nl, nm, ic, id, ie, nn, no, np, ig, nq int32
	var ih, nr, ii, dz, vq, ij, vr, vs, ik, t, u, dA, bd, il, dB, dC int32
	var ns, be, bf, E, im, dD, nt, ac, dE, vt, dF, vu, in, vv, vw, io int32
	var vx, vy, nu, vz, vA, nv, dG, nw, dH, nx, dI, dJ, ny, dK, dL, vB int32
	var vC, nz, nA, bg, bh, bi, ip, iq, vD, nB, nC, dM, dN, bj, nD, vE int32
	var vF, vG, ir, dO, bk, is, dP, dQ, nE, bl, bm, F, it, dR, nF, ad int32
	var dS, vH, dT, vI, iu, vJ, vK, iv, vL, vM, nG, vN, vO, nH, dU, nI int32
	var dV, nJ, dW, dX, nK, dY, dZ, vP, vQ, nL, nM, bn, bo, bp, iw, ix int32
	var vR, nN, nO, d0, d1, bq, nP, vS, vT, vU, iy, nQ, nR, ae, nS, nT int32
	var vV, nU, iz, nV, iA, iB, nW, nX, af, nY, nZ, vW, n0, n1, iC, d2 int32
	var d3, d4, d5, n2, br, bs, d6, iD, G, n3, x, d7, vX, vY, n4, vZ int32
	var v0, n5, v1, v2, v3, v4, d8, n6, n7, iE, n8, d9, ea, n9, eb, oa int32
	var ec, ed, v5, v6, ob, oc, bt, bu, iF, iG, v7, od, oe, ee, ef, ag int32
	var v8, v9, wa, wb, wc, wd, eg, eh, iH, H, I, we, wf, wg, wh, of int32
	var og, ei, wi, wj, wk, oh, oi, wl, wm, wn, wo, wp, oj, ok, ol, wq int32
	var om, on, oo, op, iI, bv, iJ, ej, wr, ek, oq, ws, wt, iK, wu, or int32
	var wv, ww, os, iL, wx, wy, ot, wz, wA, iM, iN, iO, ou, ov, ah, p int32
	var ai, aj, wB, bw, iP, wC, wD, wE, ow, bx, iQ, iR, iS, iT, ox, el int32
	var oy, oz, oA, oB, oC, oD, wF, wG, em, wH, ak, iU, wI, wJ, oE, wK int32
	var wL, iV, by, al, wM, wN, wO, wP, wQ, wR, wS, wT, oF, wU, wV, wW int32
	var bz, bA, en, bB, iW, eo, ep, oG, bC, bD, J, iX, eq, oH, am, er int32
	var wX, es, wY, iY, wZ, w0, iZ, w1, w2, oI, w3, w4, oJ, et, oK, eu int32
	var oL, ev, ew, oM, ex, ey, w5, w6, oN, oO, bE, bF, bG, i0, i1, w7 int32
	var oP, oQ, ez, eA, bH, oR, w8, w9, xa, i2, oS, oT, an, oU, oV, xb int32
	var xc, oW, i3, xd, xe, xf, xg, oX, xh, i4, i5, eB, bI, i6, eC, eD int32
	var oY, bJ, bK, K, i7, eE, oZ, ao, eF, xi, eG, xj, i8, xk, xl, i9 int32
	var xm, xn, o0, xo, xp, o1, eH, o2, eI, o3, eJ, eK, o4, eL, eM, xq int32
	var xr, o5, o6, bL, bM, bN, ja, jb, xs, o7, o8, eN, eO, bO, o9, xt int32
	var xu, xv, jc, pa, pb, pc, pd, ap, pe, pf, xw, xx, pg, jd, ph, xy int32
	var xz, xA, xB, xC, je, jf, eP, bP, jg, eQ, eR, pi, bQ, bR, L, jh int32
	var eS, pj, aq, eT, xD, eU, xE, ji, xF, xG, jj, xH, xI, pk, xJ, xK int32
	var pl, eV, pm, eW, pn, eX, eY, po, eZ, e0, xL, xM, pp, pq, bS, bT int32
	var bU, jk, jl, xN, pr, ps, e1, e2, bV, pt, xO, xP, xQ, jm, pu, pv int32
	var pw, px, ar, py, pz, xR, xS, pA, jn, pB, xT, xU, xV, xW, e3, xX int32
	var xY, xZ, x0, x1, j, k, e4, bW, jo, e5, e6, pC, bX, bY, N, jp int32
	var e7, pD, as, e8, x2, e9, x3, jq, x4, x5, jr, x6, x7, pE, x8, x9 int32
	var pF, fa, pG, fb, pH, fc, fd, pI, fe, ff, ya, yb, pJ, pK, bZ, b0 int32
	var b1, js, jt, yc, pL, pM, fg, fh, b2, pN, yd, ye, yf, ju, fi, b3 int32
	var jv, fj, fk, pO, b4, b5, O, jw, fl, pP, at, fm, yg, fn, yh, jx int32
	var yi, yj, jy, yk, yl, pQ, ym, yn, pR, fo, pS, fp, pT, fq, fr, pU int32
	var fs, ft, yo, yp, pV, pW, b6, b7, b8, jz, jA, yq, pX, pY, fu, fv int32
	var b9, pZ, yr, ys, yt, jB, fw, p0, p1, p2, au, p3, p4, yu, p5, p6 int32
	var jC, p7, jD, p8, p9, av, qa, qb, yv, yw, qc, jE, qd, qe, yx, yy int32
	var yz, fx, ca, jF, fy, fz, qf, cb, cc, P, jG, fA, qg, aw, fB, yA int32
	var fC, yB, jH, yC, yD, jI, yE, yF, qh, yG, yH, qi, fD, qj, fE, qk int32
	var fF, fG, ql, fH, fI, yI, yJ, qm, qn, cd, ce, cf, jJ, jK, yK, qo int32
	var qp, fJ, fK, cg, qq, yL, yM, yN, jL, fL, ch, jM, fM, fN, qr, ci int32
	var cj, Q, jN, fO, qs, ax, fP, yO, fQ, yP, jO, yQ, yR, jP, yS, yT int32
	var qt, yU, yV, qu, fR, qv, fS, qw, fT, fU, qx, fV, fW, yW, yX, qy int32
	var qz, ck, cl, cm, jQ, jR, yY, qA, qB, fX, fY, cn, qC, yZ, y0, y1 int32
	var jS, fZ, qD, qE, qF, ay, qG, qH, y2, qI, qJ, jT, qK, jU, qL, qM int32
	var az, qN, qO, y3, y4, qP, jV, qQ, qR, y5, y6, y7, f0, co, jW, f1 int32
	var f2, qS, cp, cq, R, jX, f3, qT, aA, f4, y8, f5, y9, jY, za, zb int32
	var jZ, zc, zd, qU, ze, zf, qV, f6, qW, f7, qX, f8, f9, qY, ga, gb int32
	var zg, zh, qZ, q0, cr, cs, ct, j0, j1, zi, q1, q2, gc, gd, cu, q3 int32
	var zj, zk, zl, j2, q4, q5, q6, q7, aB, q8, q9, zm, zn, ra, j3, rb int32
	var zo, zp, ge, cv, j4, gf, gg, rc, cw, cx, S, j5, gh, rd, aC, gi int32
	var zq, gj, zr, j6, zs, zt, j7, zu, zv, re, zw, zx, rf, gk, rg, gl int32
	var rh, gm, gn, ri, gp, gq, zy, zz, rj, rk, cy, cz, cA, j8, j9, zA int32
	var rl, rm, gr, gs, cB, rn, zB, zC, zD, ka, ro, rp, rq, rr, aD, rs int32
	var rt, zE, zF, ru, kb, rv, zG, zH, zI, gt, cC, kc, gu, gv, rw, cD int32
	var cE, T, kd, gw, rx, aE, gx, zJ, gy, zK, ke, zL, zM, kf, zN, zO int32
	var ry, zP, zQ, rz, gz, rA, gA, rB, gB, gC, rC, gD, gE, zR, zS, rD int32
	var rE, cF, cG, cH, kg, kh, zT, rF, rG, gF, gG, cI, rH, zU, zV, zW int32
	var ki, rI, rJ, rK, rL, aF, rM, rN, zX, zY, rO, kj, rP, zZ, z0, z1 int32
	var z2, z3, aG, aH, gH, cJ, kk, gI, gJ, rQ, cK, cL, U, kl, gK, rR int32
	var aI, gL, z4, gM, z5, km, z6, z7, kn, z8, z9, rS, Aa, Ab, rT, gN int32
	var rU, gO, rV, gP, gQ, rW, gR, gS, Ac, Ad, rX, rY, cM, cN, cO, ko int32
	var kp, Ae, rZ, r0, gT, gU, cP, r1, Af, Ag, Ah, kq, r2, r3, r4, r5 int32
	var aJ, r6, r7, Ai, Aj, r8, kr, r9, Ak, Al, gV, cQ, ks, gW, gX, sa int32
	var cR, cS, V, kt, gY, sb, aK, gZ, Am, g0, An, ku, Ao, Ap, kv, Aq int32
	var Ar, sc, As, At, sd, g1, se, g2, sf, g3, g4, sg, g5, g6, Au, Av int32
	var sh, si, cT, cU, cV, kw, kx, Aw, sj, sk, g7, g8, cW, sl, Ax, Ay int32
	var Az, ky, sm, sn, so, sp, aL, sq, sr, AA, AB, ss, kz, st, AC, AD int32
	var cX, cY, g9, cZ, kA, ha, hb, su, c0, c1, W, kB, hc, sv, aM, hd int32
	var AE, he, AF, kC, AG, AH, kD, AI, AJ, sw, AK, AL, sx, hf, sy, hg int32
	var sz, hh, hi, sA, hj, hk, AM, AN, sB, sC, c2, c3, c4, kE, kF, AO int32
	var sD, sE, hl, hm, c5, sF, AP, AQ, AR, kG, sG, sH, aN, sI, sJ, AS int32
	var AT, sK, kH, AU, AV, AW, f, AX, kI, kJ, kK, kL, sL, sM, aO, q int32
	var aP, aQ, AY, c6, kM, sN, AZ, A0, A1, sO, c7, kN, kO, kP, kQ, kR int32
	var sP, hn, sQ, sR, sS, sT, sU, A2, A3, ho, A4, aR, kS, kT, A5, A6 int32
	var A7, A8, kU, c8, aS, X, A9, kV, kW, kX, kY, sV, hp, sW, sX, sY int32
	var sZ, s0, s1, Ba, Bb, hq, Bc, c9, kZ, s2, hr, s3, s4, s5, s6, s7 int32
	var s8, Bd, Be, s9, Bf, ta, Bg, Bh, Bi, Bj, Bk, Bl, Bm, tb, Bn, Bo int32
	var Bp, Bq, Br, Bs, Bt, tc, Bu, td, Bv, Bw, Bx, By, Bz, BA, k0, BB int32
	var BC, BD, BE, te, BF, tf, tg, BG, BH, o, th, k1, k2, k3, ti, tj int32
	var aT, r, aU, aV, BI, da, k4, BJ, BK, BL, tk, db, k5, k6, k7, k8 int32
	var tl, hs, tm, tn, to, tp, tq, tr, BM, BN, ht, BO, aW, k9, BP, BQ int32
	var ts, BR, BS, la, dc, BT, BU, BV, BW, BX, BY, BZ, B0, lb, lc, ld int32
	var le, tt, hu, tu, tv, tw, tx, ty, tz, B1, B2, hv, B3, dd, lf, tA int32
	var hw, tB, tC, tD, tE, tF, tG, B4, B5, tH, B6, tI, B7, B8, hx, B9 int32
	var hy, Ca, Cb, Cc, Cd, Ce, Cf, Cg, de, Ch, B, Ci, df, Cj, Ck, Cl int32
	var Cm, tJ, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, aX, Cv, v, Cw, Cx, Cy int32
	var Cz, CA, CB, lg, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, hz, CM int32
	var CN, CO, CP, CQ, tK, CR, CS, tL, CT, CU, CV, hA, CW, CX, CY, CZ int32
	var C0, tM, C1, tN, C2, C3, C4, C5, C6, dg, C7, dh, C8, C9, Da, Db int32
	var tO, Dc, Dd, tP, De, Df, Dg, Dh, di, Di, lh, Dj, Dk, tQ, Dl, Dm int32
	var Dn, Do, Dp, Y, Dq, li, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA int32
	var lj, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, tR, tS, DM, DN int32
	var DO, DP, DQ, DR, lk, DS, DT, DU, DV, tT, DW, DX, DY, DZ, D0, tU int32
	var D1, hB, D2, D3, tV, D4, ll, D5, D6, D7, D8, D9, Ea, hC, Eb, hD int32
	var Ec, Ed, Ee, Ef, Eg, Eh, Ei, dj, Ej, C, Ek, dk, El, Em, En, Eo int32
	var tW, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, tX, Ex, Ey, Ez, tY, EA, EB int32
	var tZ, EC, ED, EE, t0, EF, EG, hE, EH, EI, EJ, EK, EL, w, EM, hF int32
	var EN, EO, EP, EQ, ER, lm, ES, ET, EU, EV, t1, EW, EX, EY, EZ, E0 int32
	var E1, hG, E2, E3, E4, E5, E6, t2, E7, t3, E8, E9, Fa, ln, Fb, Fc int32
	var Fd, dl, Fe, Ff, Fg, t4, Fh, Fi, Fj, t5, Fk, Fl, Fm, dm, Fn, Fo int32
	var Fp, aY, Fq, Fr, Fs, Ft, t6, Fu, Fv, Fw, Fx, Fy, Fz, dn, FA, FB int32
	var FC, lo, FD, FE, FF, FG, FH, FI, Z, FJ, lp, FK, FL, FM, FN, FO int32
	var FP, FQ, FR, FS, FT, lq, FU, FV, FW, FX, FY, hH, FZ, hI, F0, F1 int32
	var F2, F3, F4, F5, F6, F7, F8, F9, Ga, n, Gb, hJ, Gc, Gd, Ge, Gf int32
	var Gg, lr, Gh, Gi, Gj, Gk, aZ, Gl, Gm, Gn, Go, t7, Gp, Gq, ls, Gr int32
	var Gs, Gt, t8, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, d, aa, t9, y int32
	var ab, do, GD, a0, s, h, lt, lu, lv, ua, ub, uc, lw, ud, lx, ly int32
	var lz, lA, ue, uf, ug, lB, uh, lC, lD, lE, lF, ui, uj, uk, lG, ul int32
	var lH, lI, lJ, lK, um, un, uo, lL, up, lM, lN, lO, lP, uq, ur, us int32
	var lQ, ut, lR, lS, lT, lU, uu, uv, uw, lV, ux, lW, uy, a1, lX, GE int32
	var uz, GF, lY, uA, GG, GH, lZ, l2, l3, uB, uC, uD, l4, uE, l5, l6 int32
	var l7, l8, uF, uG, uH, l9, uI, ma, mb, mc, md, uJ, uK, uL, me, uM int32
	var mf, uN, a2, mg, GI, uO, GJ, mh, uP, mi, mj, mk, uQ, uR, uS, ml int32
	var uT, mm, uU, a3, mn, GK, uV, GL, mo, uW, GM, mp, mq, mr, uX, uY int32
	var uZ, ms, u0, mt, u1, a4, mu, GN, u2, GO, mv, u3, GP, a5, u4, mw int32
	var u5, u6, u7, u8, u9, GQ, hK, GR int32
	var GS, GT, GU, GV, GW, GX, GY, GZ, G1, G2, G3, G4, G5, G6, G7, G8 int64
	var G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho int64
	var Hp, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vD, vR, v7, wB, wH, w7, xs, xN, yc, yq, yK, yY, zi, zA, zT, Ae
	_, _, _, _, _, _, _, _ = Aw, AO, AY, A4, Bc, BI, BO, B3
	va = m.G0
	e = va - 272
	m.G0 = e
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((hL-65)&255) < 26 {
		goto bh
	}
	mx = hL
bi:
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(mx)
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((hM-65)&255) < 26 {
		goto bj
	}
	my = hM
bk:
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(my)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((hN-65)&255) < 26 {
		goto bl
	}
	mz = hN
bm:
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(mz)
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if uint32((hO-65)&255) < 26 {
		goto bn
	}
	mA = hO
bo:
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(mA)
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if uint32((hP-65)&255) < 26 {
		goto bp
	}
	mB = hP
bq:
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(mB)
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if uint32((hQ-65)&255) < 26 {
		goto br
	}
	mC = hQ
bs:
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(mC)
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if uint32((hR-65)&255) < 26 {
		goto bt
	}
	mD = hR
bu:
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(mD)
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if uint32((hS-65)&255) < 26 {
		goto bv
	}
	mE = hS
bw:
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(mE)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if uint32((hT-97)&255) < 26 {
		goto bx
	}
	mF = hT
by:
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(mF)
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if uint32((hU-65)&255) < 26 {
		goto bz
	}
	mG = hU
bA:
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(mG)
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if uint32((hV-65)&255) < 26 {
		goto bB
	}
	mH = hV
bC:
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(mH)
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if uint32((hW-65)&255) < 26 {
		goto bD
	}
	mI = hW
bE:
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(mI)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if uint32((hX-97)&255) < 26 {
		goto bF
	}
	mJ = hX
bG:
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(mJ)
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if uint32((hY-97)&255) < 26 {
		goto bH
	}
	mK = hY
bI:
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(mK)
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32((hZ-97)&255) < 26 {
		goto bJ
	}
	mL = hZ
bK:
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(mL)
	i = l1 + 20
	g = l1 + 15
	c = l1 + 1
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if mM != 0 {
		goto bL
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if vm != 3 {
		f = e
		goto b
	}
	ij = 0
bM:
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if vr^26483|(vs^110) == 0 {
		t = ij
		goto bN
	}
	ik = ij
bO:
	if ik == 0 {
		f = e
		goto b
	}
	t = ik
bN:
	if uint32(t) < 2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = 8469768
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = 7
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	GU = *(*int64)(unsafe.Add(a, uint32(e)+264))
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = GU
	dA = e + 128
	if t != 0 {
		goto bP
	}
	bj = u
bQ:
	if bj == u+t*9 {
		goto aj
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	vE = *(*int32)(unsafe.Add(a, uint32(dA)))
	if nD != vE {
		goto aj
	}
	vF = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	m.StepsLeft = b - 1
	vG = Fn1011(m, bj+1, vF, nD)
	a = m.M
	b = m.StepsLeft
	if vG == 0 {
		ir = bj
		goto bR
	}
aj:
	ir = 0
bR:
	if ir == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 8533243
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = 6
	GV = *(*int64)(unsafe.Add(a, uint32(e)+244))
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = GV
	dO = e + 120
	if t != 0 {
		goto bS
	}
	bq = u
bT:
	if bq == u+t*9 {
		goto ak
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	vS = *(*int32)(unsafe.Add(a, uint32(dO)))
	if nP != vS {
		goto ak
	}
	vT = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	m.StepsLeft = b - 1
	vU = Fn1011(m, bq+1, vT, nP)
	a = m.M
	b = m.StepsLeft
	if vU == 0 {
		iy = bq
		goto bU
	}
ak:
	iy = 0
bU:
	if iy == 0 {
		goto l
	}
	nQ = iy - u
	nR = 9
	if uint32(nQ+nR) < uint32(t*nR) {
		goto bV
	}
	nV = t
	iA = u
bW:
	iB = nV - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = iB
	nW = ir - u
	nX = 9
	if uint32(nW+nX) < uint32(iB*nX) {
		goto bX
	}
	iC = iB
	d2 = iA
bY:
	if iC == 0 {
		goto d
	}
	d3 = iC - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d3
	if d3 != 0 {
		goto bZ
	}
	ag = d2
b0:
	if ag == d2+d3*9 {
		goto al
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if v8 != 7 {
		goto al
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(ag)+1))
	wa = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if v9^1818324065|(wa^926507884) == 0 {
		goto l
	}
al:
	*(*int64)(unsafe.Add(a, uint32(e)+253)) = 0
	wb = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+252)) = uint8(wb)
	wc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = wc
	wd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+253)) = wd
	eg = e + 252
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	iH = ag - eh
	H = base.I32_div_s(iH, int32(9))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H == I {
		goto b1
	}
	if I == 0 {
		goto b2
	}
	oh = 9
	oi = eh + I*oh
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(oi-oh))))
	GZ = *(*int64)(unsafe.Add(a, uint32(oi-8)))
	wm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if wm == I {
		goto b3
	}
	oj = eh
	ok = I
b4:
	ol = ok*9 + oj
	*(*uint8)(unsafe.Add(a, uint32(ol))) = uint8(wl)
	*(*int64)(unsafe.Add(a, uint32(ol)+1)) = GZ
	wq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	om = 1
	on = wq + om
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = on
	oo = I - om
	if uint32(H) < uint32(oo) {
		goto b5
	}
	iK = on
b6:
	if uint32(iK) <= uint32(H) {
		goto b7
	}
	wu = *(*int32)(unsafe.Add(a, uint32(i)))
	or = wu + iH
	G2 = *(*int64)(unsafe.Add(a, uint32(eg)+1))
	*(*int64)(unsafe.Add(a, uint32(or)+1)) = G2
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(wv)
b8:
	ww = *(*int32)(unsafe.Add(a, uint32(i)))
	iL = ww + iH
am:
	if iL == 0 {
		mw = e
		goto H
	}
l:
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch wx - 2 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
		f = e
	}
b:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch AX - 2 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
		X = 0
	}
f:
	if X != 0 {
		goto c
	}
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch A9 - 2 {
	case 0:
		goto cd
	case 1:
		goto ce
	default:
	}
c:
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	tf = BC
cf:
	if tf&255 != 4 {
		o = 0
		goto an
	}
cg:
	tg = 1
	BG = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if BG != 1767989585 {
		o = tg
		goto an
	}
	BH = 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(BH)
	*(*int32)(unsafe.Add(a, uint32(l1)+10)) = 1752066394
	o = tg
an:
	th = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	switch th {
	case 0:
		goto g
	default:
	case 2:
		goto ch
	}
	k5 = 300
	k6 = 25384640
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(uint32(k5) >> 1)
	k8 = k6 + k7<<2
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(k8))))
	hs = 8
	tm = 65535
	tn = (tl<<(uint(hs)%32) | int32(uint32(tl)>>(uint(hs)%32))) & tm
	to = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	tp = (to<<(uint(hs)%32) | int32(uint32(to)>>(uint(hs)%32))) & tm
	if tn != tp {
		goto cj
	}
	tr = 2
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(k8+tr))))
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(g+tr))))
	ht = BM - BN
ck:
	BO = base.B2i32(ht < 0)
	if ht < 0 {
		goto cl
	}
	aW = k6
cm:
	if ht < 0 {
		goto cn
	}
	k9 = k7
co:
	if k9 != 0 {
		k5 = k9
		k6 = aW
		goto ci
	}
	if aW == 25385840 {
		goto I
	}
	BP = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	BQ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ts = 2
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(aW+ts))))
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(g+ts))))
	if BP^BQ|(BR^BS) != 0 {
		goto I
	}
	la = *(*int32)(unsafe.Add(a, uint32(aW+1200)))
	if la == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	dc = Fn1018(m, la)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto cp
	}
	if dc == 0 {
		aa = dc
		goto h
	}
	base.MemoryCopy(m, g, la, dc)
	aa = dc
h:
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aa)
g:
	t9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if t9 != 0 {
		goto cq
	}
cr:
	u7 = f
	u8 = 1
cs:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(u8)
	m.G0 = u7 + 272
	m.StepsLeft = b
	return
bh:
	mx = hL + 32
	goto bi
bj:
	my = hM + 32
	goto bk
bl:
	mz = hN + 32
	goto bm
bn:
	mA = hO + 32
	goto bo
bp:
	mB = hP + 32
	goto bq
br:
	mC = hQ + 32
	goto bs
bt:
	mD = hR + 32
	goto bu
bv:
	mE = hS + 32
	goto bw
bx:
	mF = hT - 32
	goto by
bz:
	mG = hU + 32
	goto bA
bB:
	mH = hV + 32
	goto bC
bD:
	mI = hW + 32
	goto bE
bF:
	mJ = hX - 32
	goto bG
bH:
	mK = hY - 32
	goto bI
bJ:
	mL = hZ - 32
	goto bK
d:
	u9 = 0
	GQ = m.G0
	hK = GQ - 16
	m.G0 = hK
	*(*int32)(unsafe.Add(a, uint32(hK)+4)) = u9
	*(*int32)(unsafe.Add(a, uint32(hK))) = u9
	m.StepsLeft = b - 1
	GR = Fn10873(m, 8584077, hK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = GR
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(u6)
	u7 = u5
	u8 = 0
	goto cs
H:
	u5 = mw
	u6 = 2
	goto ao
J:
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if vq != 3 {
		ik = dz
		goto bO
	}
	ij = dz
	goto bM
j:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ni = ba * 9
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ba == 0 {
		ii = bb
		goto K
	}
	if ba == 1 {
		goto ct
	}
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = bb
	nj = vp
	nk = ni - 9
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = nj & 255
	nl = bc + 9
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	if ib == nm {
		goto cv
	}
cw:
	nr = nk - 9
	if nr != 0 {
		bc = nl
		nj = nm
		nk = nr
		goto cu
	}
	dz = ba
	goto J
m:
	if a8 == m4+dp {
		goto j
	}
	if a6+dq != a9 {
		goto cx
	}
cy:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(dp)
	GS = *(*int64)(unsafe.Add(a, uint32(l)+1))
	nh = l + 10
	GT = *(*int64)(unsafe.Add(a, uint32(nh)))
	*(*int64)(unsafe.Add(a, uint32(l)+1)) = GT
	*(*int64)(unsafe.Add(a, uint32(nh))) = GS
	goto j
n:
	ng = dy + l + ds
	a8 = ng + 1
	a9 = ng + 10
	goto m
cz:
	nd = l + D*9
	a7 = D
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ia = Fn910(m, a7*9)
	a = m.M
	b = m.StepsLeft
	if ia != 0 {
		goto cB
	}
	ne = 1
	nf = int32(uint32(a7) >> (uint(ne) % 32))
	if uint32(ne) < uint32(a7) {
		a7 = nf
		goto cA
	}
	m.StepsLeft = b - 1
	Fn2188(m, l, nd, D, 0, nf)
	a = m.M
	b = m.StepsLeft
	goto j
bL:
	vb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h0 = 0
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = h0 + vb
	mN = z + 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	if uint32((h1-65)&255) < 26 {
		goto cD
	}
	mO = h1
cE:
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(mO)
	mP = z + 2
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	if uint32((h2-65)&255) < 26 {
		goto cF
	}
	mQ = h2
cG:
	*(*uint8)(unsafe.Add(a, uint32(mP))) = uint8(mQ)
	mR = z + 3
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	if uint32((h3-65)&255) < 26 {
		goto cH
	}
	mS = h3
cI:
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(mS)
	mT = z + 4
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	if uint32((h4-65)&255) < 26 {
		goto cJ
	}
	mU = h4
cK:
	*(*uint8)(unsafe.Add(a, uint32(mT))) = uint8(mU)
	mV = z + 5
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(mV))))
	if uint32((h5-65)&255) < 26 {
		goto cL
	}
	mW = h5
cM:
	*(*uint8)(unsafe.Add(a, uint32(mV))) = uint8(mW)
	mX = z + 6
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(mX))))
	if uint32((h6-65)&255) < 26 {
		goto cN
	}
	mY = h6
cO:
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(mY)
	mZ = z + 7
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	if uint32((h7-65)&255) < 26 {
		goto cP
	}
	m0 = h7
cQ:
	*(*uint8)(unsafe.Add(a, uint32(mZ))) = uint8(m0)
	m1 = z + 8
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	if uint32((h8-65)&255) < 26 {
		goto cR
	}
	m2 = h8
cS:
	*(*uint8)(unsafe.Add(a, uint32(m1))) = uint8(m2)
	m3 = h0 + 9
	if mM*9 != m3 {
		h0 = m3
		goto cC
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(D) <= 1 {
		dz = D
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if D != 2 {
		goto cz
	}
	m4 = l + 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a6 = l + 10
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if uint32(dp) < uint32(dq) {
		goto cT
	}
	dr = dq
cU:
	if 4 <= uint32(dr) {
		goto cV
	}
	dt = a6
	du = m4
	m9 = a6
cW:
	dv = dr + a6
	if dv == dt {
		a8 = du
		a9 = dv
		goto m
	}
	na = dv - m9
	dw = dt
	dx = du
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if vk != vl {
		goto cY
	}
	nb = 1
	nc = dw + nb
	if nc != dv {
		dw = nc
		dx = dx + nb
		goto cX
	}
	a8 = du + na
	a9 = dt + na
	goto m
cD:
	mO = h1 + 32
	goto cE
cF:
	mQ = h2 + 32
	goto cG
cH:
	mS = h3 + 32
	goto cI
cJ:
	mU = h4 + 32
	goto cK
cL:
	mW = h5 + 32
	goto cM
cN:
	mY = h6 + 32
	goto cO
cP:
	m0 = h7 + 32
	goto cQ
cR:
	m2 = h8 + 32
	goto cS
cT:
	dr = dp
	goto cU
cV:
	ds = 0
	m5 = dr
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = ds + l
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(A+10))))
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	if vc != vd {
		dy = 0
		goto n
	}
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(A+11))))
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if ve != vf {
		goto c0
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(A+12))))
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	if vg != vh {
		goto c1
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(A+13))))
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	if vi != vj {
		goto c2
	}
	m6 = 4
	h9 = ds + m6
	m7 = m5 - m6
	if 3 < uint32(m7) {
		ds = h9
		m5 = m7
		goto cZ
	}
	m8 = h9 + l
	dt = m8 + 10
	du = m8 + 1
	m9 = h9 + a6
	goto cW
c0:
	dy = 1
	goto n
c1:
	dy = 2
	goto n
c2:
	dy = 3
	goto n
cY:
	a8 = dx
	a9 = dw
	goto m
cB:
	m.StepsLeft = b - 1
	Fn2188(m, l, nd, D, ia, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ia)
	a = m.M
	b = m.StepsLeft
	goto j
cx:
	vn = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	vo = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if vo <= vn {
		goto j
	}
	goto cy
K:
	if ii != ni+bb {
		u5 = e
		u6 = 0
		goto ao
	}
	dz = ba
	goto J
ct:
	ii = bb + 9
	goto K
cv:
	ic = 0
	if ib == ic {
		ih = ic
		goto ap
	}
	id = bc + 1
	ie = bc + 10
	nn = ib
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if no == np {
		goto c4
	}
	ih = no - np
ap:
	if ih == 0 {
		ii = bc
		goto K
	}
	goto cw
c4:
	ig = 1
	nq = nn - ig
	if nq != 0 {
		id = id + ig
		ie = ie + ig
		nn = nq
		goto c3
	}
	ih = ic
	goto ap
bP:
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	il = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = u
	dC = t
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = 1
	be = int32(uint32(dC) >> (uint(ns) % 32))
	bf = dB + be*9
	E = bf + ns
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if il < im {
		goto c6
	}
	dD = im
c7:
	if uint32(dD) < 4 {
		goto c8
	}
	nt = dD
	ac = 0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = ac + E
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dF = ac + bd
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if vt != vu {
		bg = 0
		goto o
	}
	in = 1
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(dE+in))))
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(dF+in))))
	if vv != vw {
		bg = in
		goto o
	}
	io = 2
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(dE+io))))
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(dF+io))))
	if vx != vy {
		bg = io
		goto o
	}
	nu = 3
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(dE+nu))))
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(dF+nu))))
	if vz != vA {
		goto da
	}
	nv = 4
	dG = ac + nv
	nw = nt - nv
	if 3 < uint32(nw) {
		nt = nw
		ac = dG
		goto c9
	}
	dH = dG + bd
	nx = dG + bf + 1
	dI = dG + E
db:
	dJ = dD + E
	if dJ == dI {
		bh = dH
		bi = dJ
		goto L
	}
	ny = dJ - nx
	dK = dH
	dL = dI
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if vB != vC {
		goto dd
	}
	nz = 1
	nA = dL + nz
	if nA != dJ {
		dK = dK + nz
		dL = nA
		goto dc
	}
	bh = dH + ny
	bi = dI + ny
L:
	if bh == bd+il {
		dM = dB
		dN = be
		goto aq
	}
	if E+im == bi {
		goto de
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	vD = base.B2i32(base.I32_extend8_s(ip) < base.I32_extend8_s(iq))
	if base.I32_extend8_s(ip) < base.I32_extend8_s(iq) {
		goto df
	}
	nB = dB
dg:
	if base.I32_extend8_s(ip) < base.I32_extend8_s(iq) {
		goto dh
	}
	nC = be
di:
	dM = nB
	dN = nC
aq:
	if dN != 0 {
		dB = dM
		dC = dN
		goto c5
	}
	bj = dM
	goto bQ
o:
	bh = bg + bd + ac
	bi = bg + E + ac
	goto L
da:
	bg = 3
	goto o
c6:
	dD = il
	goto c7
c8:
	dH = bd
	nx = E
	dI = E
	goto db
dd:
	bh = dK
	bi = dL
	goto L
de:
	dM = bf + 9
	dN = dC + (be ^ -1)
	goto aq
df:
	nB = bf + 9
	goto dg
dh:
	nC = dC + (be ^ -1)
	goto di
bS:
	bk = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	is = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = u
	dQ = t
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = 1
	bl = int32(uint32(dQ) >> (uint(nE) % 32))
	bm = dP + bl*9
	F = bm + nE
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if is < it {
		goto dk
	}
	dR = it
dl:
	if uint32(dR) < 4 {
		goto dm
	}
	nF = dR
	ad = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = ad + F
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	dT = ad + bk
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if vH != vI {
		bn = 0
		goto p
	}
	iu = 1
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(dS+iu))))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(dT+iu))))
	if vJ != vK {
		bn = iu
		goto p
	}
	iv = 2
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(dS+iv))))
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(dT+iv))))
	if vL != vM {
		bn = iv
		goto p
	}
	nG = 3
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(dS+nG))))
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(dT+nG))))
	if vN != vO {
		goto do
	}
	nH = 4
	dU = ad + nH
	nI = nF - nH
	if 3 < uint32(nI) {
		nF = nI
		ad = dU
		goto dn
	}
	dV = dU + bk
	nJ = dU + bm + 1
	dW = dU + F
dp:
	dX = dR + F
	if dX == dW {
		bo = dV
		bp = dX
		goto M
	}
	nK = dX - nJ
	dY = dV
	dZ = dW
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if vP != vQ {
		goto dr
	}
	nL = 1
	nM = dZ + nL
	if nM != dX {
		dY = dY + nL
		dZ = nM
		goto dq
	}
	bo = dV + nK
	bp = dW + nK
M:
	if bo == bk+is {
		d0 = dP
		d1 = bl
		goto ar
	}
	if F+it == bp {
		goto ds
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	vR = base.B2i32(base.I32_extend8_s(iw) < base.I32_extend8_s(ix))
	if base.I32_extend8_s(iw) < base.I32_extend8_s(ix) {
		goto dt
	}
	nN = dP
du:
	if base.I32_extend8_s(iw) < base.I32_extend8_s(ix) {
		goto dv
	}
	nO = bl
dw:
	d0 = nN
	d1 = nO
ar:
	if d1 != 0 {
		dP = d0
		dQ = d1
		goto dj
	}
	bq = d0
	goto bT
p:
	bo = bn + bk + ad
	bp = bn + F + ad
	goto M
do:
	bn = 3
	goto p
dk:
	dR = is
	goto dl
dm:
	dV = bk
	nJ = F
	dW = F
	goto dp
dr:
	bo = dY
	bp = dZ
	goto M
ds:
	d0 = bm + 9
	d1 = dQ + (bl ^ -1)
	goto ar
dt:
	nN = bm + 9
	goto du
dv:
	nO = dQ + (bl ^ -1)
	goto dw
bV:
	ae = nQ + u
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GW = *(*int64)(unsafe.Add(a, uint32(ae+10)))
	*(*int64)(unsafe.Add(a, uint32(ae+1))) = GW
	nS = 9
	nT = ae + nS
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(nT))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(vV)
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(ae+18) < uint32(nU+iz*nS) {
		ae = nT
		goto dx
	}
	if iz == 0 {
		goto d
	}
	nV = iz
	iA = nU
	goto bW
bX:
	af = nW + iA
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GX = *(*int64)(unsafe.Add(a, uint32(af+10)))
	*(*int64)(unsafe.Add(a, uint32(af+1))) = GX
	nY = 9
	nZ = af + nY
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(nZ))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(vW)
	n0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(af+18) < uint32(n0+n1*nY) {
		af = nZ
		goto dy
	}
	iC = n1
	d2 = n0
	goto bY
bZ:
	d4 = d2
	d5 = d3
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = 7
	br = int32(uint32(d5) >> 1)
	bs = d4 + br*9
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if uint32(n2) <= uint32(d6) {
		goto dA
	}
	iD = d6
dB:
	G = bs + 1
	if 4 <= uint32(d6) {
		goto dC
	}
	d9 = G
	ea = 8574469
	n9 = G
dD:
	eb = iD + G
	if eb == d9 {
		bt = ea
		bu = eb
		goto N
	}
	oa = eb - n9
	ec = d9
	ed = ea
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if v5 != v6 {
		goto dF
	}
	ob = 1
	oc = ec + ob
	if oc != eb {
		ec = oc
		ed = ed + ob
		goto dE
	}
	bt = ea + oa
	bu = d9 + oa
N:
	if bt == 8574476 {
		ee = d4
		ef = br
		goto as
	}
	if G+d6 == bu {
		goto dG
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	v7 = base.B2i32(base.I32_extend8_s(iF) < base.I32_extend8_s(iG))
	if base.I32_extend8_s(iF) < base.I32_extend8_s(iG) {
		goto dH
	}
	od = d4
dI:
	if base.I32_extend8_s(iF) < base.I32_extend8_s(iG) {
		goto dJ
	}
	oe = br
dK:
	ee = od
	ef = oe
as:
	if ef != 0 {
		d4 = ee
		d5 = ef
		goto dz
	}
	ag = ee
	goto b0
dA:
	iD = n2
	goto dB
dC:
	n3 = iD
	x = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = x + G
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[1]))))
	if vX != vY {
		d8 = 0
		goto O
	}
	n4 = 1
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(d7+n4))))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))))
	if vZ != v0 {
		d8 = n4
		goto O
	}
	n5 = 2
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+n5))))
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))))
	if v1 != v2 {
		d8 = n5
		goto O
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+3))))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))))
	if v3 == v4 {
		goto dM
	}
	d8 = 3
O:
	n6 = d8 + x
	bt = n6 + 8574469
	bu = n6 + G
	goto N
dN:
	d9 = iE + G
	ea = x + 8574473
	n9 = iE + bs + 1
	goto dD
dM:
	n7 = 4
	iE = x + n7
	n8 = n3 - n7
	if 3 < uint32(n8) {
		n3 = n8
		x = iE
		goto dL
	}
	goto dN
dF:
	bt = ed
	bu = ec
	goto N
dG:
	ee = bs + 9
	ef = d5 + (br ^ -1)
	goto as
dH:
	od = bs + 9
	goto dI
dJ:
	oe = d5 + (br ^ -1)
	goto dK
dO:
	m.StepsLeft = b - 1
	Fn10874(m, bv, ej)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.StepsLeft = b - 1
	Fn10874(m, bv-1, ej)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	m.StepsLeft = b - 1
	Fn10874(m, H, iK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	os = 0
	m.StepsLeft = b - 1
	Fn10874(m, os, os)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	we = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if we == H {
		goto dQ
	}
	of = eh
	og = H
dR:
	ei = of + og*9
	*(*int64)(unsafe.Add(a, uint32(ei)+1)) = 0
	wi = 0
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(wi)
	GY = *(*int64)(unsafe.Add(a, uint32(eg)+1))
	*(*int64)(unsafe.Add(a, uint32(ei)+1)) = GY
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(wj)
	wk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = wk + 1
	goto b8
dQ:
	m.StepsLeft = b - 1
	wf = Fn2206(m, i)
	a = m.M
	b = m.StepsLeft
	if wf != 0 {
		wg = *(*int32)(unsafe.Add(a, uint32(i)+4))
		wh = *(*int32)(unsafe.Add(a, uint32(i)))
		of = wh
		og = wg
		goto dR
	}
	iL = 0
	goto am
b3:
	m.StepsLeft = b - 1
	wn = Fn2206(m, i)
	a = m.M
	b = m.StepsLeft
	if wn != 0 {
		wo = *(*int32)(unsafe.Add(a, uint32(i)))
		wp = *(*int32)(unsafe.Add(a, uint32(i)+4))
		oj = wo
		ok = wp
		goto b4
	}
	iL = 0
	goto am
b5:
	op = 9
	iI = I*op - op
	bv = oo
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = bv - 1
	ej = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(ej) <= uint32(iJ) {
		goto dP
	}
	if uint32(ej) <= uint32(bv) {
		goto dO
	}
	wr = *(*int32)(unsafe.Add(a, uint32(i)))
	ek = wr + iI
	G1 = *(*int64)(unsafe.Add(a, uint32(ek-8)))
	*(*int64)(unsafe.Add(a, uint32(ek+1))) = G1
	oq = 9
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(ek-oq))))
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(ws)
	if uint32(H) < uint32(iJ) {
		iI = iI - oq
		bv = iJ
		goto dS
	}
	wt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iK = wt
	goto b6
at:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 8468988
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = 5
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Hr = *(*int64)(unsafe.Add(a, uint32(e)+236))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Hr
	g9 = e + 16
	if cY != 0 {
		goto dT
	}
	c5 = cX
dU:
	if c5 == cX+cY*9 {
		goto au
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	AP = *(*int32)(unsafe.Add(a, uint32(g9)))
	if sF != AP {
		goto au
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	m.StepsLeft = b - 1
	AR = Fn1011(m, c5+1, AQ, sF)
	a = m.M
	b = m.StepsLeft
	if AR == 0 {
		kG = c5
		goto dV
	}
au:
	kG = 0
dV:
	if kG == 0 {
		f = e
		goto b
	}
	sG = kG - cX
	sH = 9
	if uint32(sG+sH) < uint32(cY*sH) {
		goto dW
	}
	kH = cY
dX:
	if kH == 0 {
		goto d
	}
	AU = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(AU)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = kH - 1
	AV = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(AV)
	AW = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(AW)
	f = e
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = 8482831
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 6
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Hn = *(*int64)(unsafe.Add(a, uint32(e)+148))
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = Hn
	gH = e + 112
	if aH != 0 {
		goto dY
	}
	cP = aG
dZ:
	if cP == aG+aH*9 {
		goto aw
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	Af = *(*int32)(unsafe.Add(a, uint32(gH)))
	if r1 != Af {
		goto aw
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	m.StepsLeft = b - 1
	Ah = Fn1011(m, cP+1, Ag, r1)
	a = m.M
	b = m.StepsLeft
	if Ah == 0 {
		kq = cP
		goto d0
	}
aw:
	kq = 0
d0:
	if kq != 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 8483741
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 7
	Hp = *(*int64)(unsafe.Add(a, uint32(e)+140))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = Hp
	gV = e + 104
	if aH != 0 {
		goto d2
	}
	cW = aG
d3:
	if cW == aG+aH*9 {
		goto ax
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	Ax = *(*int32)(unsafe.Add(a, uint32(gV)))
	if sl != Ax {
		goto ax
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	m.StepsLeft = b - 1
	Az = Fn1011(m, cW+1, Ay, sl)
	a = m.M
	b = m.StepsLeft
	if Az == 0 {
		ky = cW
		goto d4
	}
ax:
	ky = 0
d4:
	if ky == 0 {
		f = e
		goto b
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	sn = ky - sm
	so = 9
	sp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(sn+so) < uint32(sp*so) {
		goto d5
	}
	kz = sp
d6:
	if kz == 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = kz - 1
	AC = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(AC)
	AD = 28270
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(AD)
	f = e
	goto b
d8:
	z2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if z2^28526|(z3^114) != 0 {
		f = e
		goto b
	}
	goto av
q:
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 8403562
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 5
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G9 = *(*int64)(unsafe.Add(a, uint32(e)+204))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = G9
	e4 = e + 96
	if k != 0 {
		goto d9
	}
	b2 = j
ea:
	if b2 == j+k*9 {
		goto ay
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	yd = *(*int32)(unsafe.Add(a, uint32(e4)))
	if pN != yd {
		goto ay
	}
	ye = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	m.StepsLeft = b - 1
	yf = Fn1011(m, b2+1, ye, pN)
	a = m.M
	b = m.StepsLeft
	if yf == 0 {
		ju = b2
		goto eb
	}
ay:
	ju = 0
eb:
	if ju == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = 8537279
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 5
	Ha = *(*int64)(unsafe.Add(a, uint32(e)+196))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = Ha
	fi = e + 88
	if k != 0 {
		goto ec
	}
	b9 = j
ed:
	if b9 == j+k*9 {
		goto aA
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	yr = *(*int32)(unsafe.Add(a, uint32(fi)))
	if pZ != yr {
		goto aA
	}
	ys = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	m.StepsLeft = b - 1
	yt = Fn1011(m, b9+1, ys, pZ)
	a = m.M
	b = m.StepsLeft
	if yt == 0 {
		jB = b9
		goto ee
	}
aA:
	jB = 0
ee:
	if jB == 0 {
		goto az
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p0 = jB - fw
	p1 = 9
	p2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(p0+p1) < uint32(p2*p1) {
		goto ef
	}
	jC = p2
	p7 = fw
eg:
	if jC != 0 {
		goto eh
	}
	qd = 0
	m.StepsLeft = b - 1
	Fn10874(m, qd, qd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	xg = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	oX = c + 2
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(oX))))
	if xg^29281|(xh^116) == 0 {
		goto ej
	}
	xB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(oX))))
	if xB^25955|(xC^108) == 0 {
		goto ek
	}
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	e3 = c + 2
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if xW^26723|(xX^105) == 0 {
		goto q
	}
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if xY^28003|(xZ^110) == 0 {
		goto q
	}
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if x0^26746|(x1^111) != 0 {
		goto d8
	}
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = 8537426
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = 7
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G3 = *(*int64)(unsafe.Add(a, uint32(e)+228))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = G3
	en = e + 24
	if bA != 0 {
		goto el
	}
	bH = bz
em:
	if bH == bz+bA*9 {
		goto aB
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	w8 = *(*int32)(unsafe.Add(a, uint32(en)))
	if oR != w8 {
		goto aB
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(en)+4))
	m.StepsLeft = b - 1
	xa = Fn1011(m, bH+1, w9, oR)
	a = m.M
	b = m.StepsLeft
	if xa == 0 {
		i2 = bH
		goto en
	}
aB:
	i2 = 0
en:
	if i2 == 0 {
		f = e
		goto b
	}
	oS = i2 - bz
	oT = 9
	if uint32(oS+oT) < uint32(bA*oT) {
		goto eo
	}
	i3 = bA
ep:
	if i3 == 0 {
		goto d
	}
	xd = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(xd)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i3 - 1
	xe = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(xe)
	xf = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(xf)
	f = e
	goto b
eq:
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	oF = c + 2
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(oF))))
	if wT^29281|(wU^109) == 0 {
		goto P
	}
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(oF))))
	if wV^31080|(wW^101) != 0 {
		goto ei
	}
	goto P
b9:
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if wP == 24929 {
		goto at
	}
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if wQ == 31080 {
		goto P
	}
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if wR == 26746 {
		goto q
	}
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if wS == 28526 {
		goto av
	}
	f = e
	goto b
ca:
	wy = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ot = c + 2
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(ot))))
	if wy^26483|(wz^110) == 0 {
		goto er
	}
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(ot))))
	if wN^24929|(wO^114) != 0 {
		goto eq
	}
	goto at
er:
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	switch wA {
	case 0:
		f = e
		goto b
	default:
	case 2:
		goto es
	}
	iQ = 22
	iR = 25387248
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = int32(uint32(iQ) >> 1)
	iT = iR + iS<<2
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(iT))))
	el = 8
	oy = 65535
	oz = (ox<<(uint(el)%32) | int32(uint32(ox)>>(uint(el)%32))) & oy
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	oB = (oA<<(uint(el)%32) | int32(uint32(oA)>>(uint(el)%32))) & oy
	if oz != oB {
		goto eu
	}
	oD = 2
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(iT+oD))))
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(g+oD))))
	em = wF - wG
ev:
	wH = base.B2i32(em < 0)
	if em < 0 {
		goto ew
	}
	ak = iR
ex:
	if em < 0 {
		goto ey
	}
	iU = iS
ez:
	if iU != 0 {
		iQ = iU
		iR = ak
		goto et
	}
	if ak == 25387336 {
		f = e
		goto b
	}
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	oE = 2
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(ak+oE))))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(g+oE))))
	if wI^wJ|(wK^wL) != 0 {
		f = e
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ak+96)))
	if iV == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	by = Fn1018(m, iV)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto eA
	}
	if by == 0 {
		al = by
		goto k
	}
	base.MemoryCopy(m, c, iV, by)
	al = by
k:
	wM = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(wM)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(al)
	f = e
	goto b
es:
	iM = 22
	iN = 25387072
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(uint32(iM) >> 1)
	ou = 3
	ov = iN + iO*ou
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ov))))
	p = 8
	ai = 65535
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	wB = base.B2i32((ah<<(uint(p)%32)|int32(uint32(ah)>>(uint(p)%32)))&ai-(aj<<(uint(p)%32)|int32(uint32(aj)>>(uint(p)%32)))&ai < 0)
	if (ah<<(uint(p)%32)|int32(uint32(ah)>>(uint(p)%32)))&ai-(aj<<(uint(p)%32)|int32(uint32(aj)>>(uint(p)%32)))&ai < 0 {
		goto eC
	}
	bw = iN
eD:
	if (ah<<(uint(p)%32)|int32(uint32(ah)>>(uint(p)%32)))&ai-(aj<<(uint(p)%32)|int32(uint32(aj)>>(uint(p)%32)))&ai < 0 {
		goto eE
	}
	iP = iO
eF:
	if iP != 0 {
		iM = iP
		iN = bw
		goto eB
	}
	if bw == 25387138 {
		f = e
		goto b
	}
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if wC != wD {
		f = e
		goto b
	}
	wE = base.I32_div_s(bw-25387072, int32(3))
	ow = *(*int32)(unsafe.Add(a, uint32(wE<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	bx = Fn1018(m, ow)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto eG
	}
	if bx == 0 {
		al = bx
		goto k
	}
	base.MemoryCopy(m, c, ow, bx)
	al = bx
	goto k
eC:
	bw = ov + ou
	goto eD
eE:
	iP = iM + (iO ^ -1)
	goto eF
eG:
	al = 0
	goto k
eu:
	if uint32(oz) < uint32(oB) {
		goto eH
	}
	oC = 1
eI:
	em = oC
	goto ev
eH:
	oC = -1
	goto eI
ew:
	ak = iT + 4
	goto ex
ey:
	iU = iQ + (iS ^ -1)
	goto ez
eA:
	al = 0
	goto k
el:
	bB = *(*int32)(unsafe.Add(a, uint32(en)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = bz
	ep = bA
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = 1
	bC = int32(uint32(ep) >> (uint(oG) % 32))
	bD = eo + bC*9
	J = bD + oG
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if iW < iX {
		goto eK
	}
	eq = iX
eL:
	if uint32(eq) < 4 {
		goto eM
	}
	oH = eq
	am = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = am + J
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	es = am + bB
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if wX != wY {
		bE = 0
		goto r
	}
	iY = 1
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(er+iY))))
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(es+iY))))
	if wZ != w0 {
		bE = iY
		goto r
	}
	iZ = 2
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(er+iZ))))
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(es+iZ))))
	if w1 != w2 {
		bE = iZ
		goto r
	}
	oI = 3
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(er+oI))))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(es+oI))))
	if w3 != w4 {
		goto eO
	}
	oJ = 4
	et = am + oJ
	oK = oH - oJ
	if 3 < uint32(oK) {
		oH = oK
		am = et
		goto eN
	}
	eu = et + bB
	oL = et + bD + 1
	ev = et + J
eP:
	ew = eq + J
	if ew == ev {
		bF = eu
		bG = ew
		goto Q
	}
	oM = ew - oL
	ex = eu
	ey = ev
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if w5 != w6 {
		goto eR
	}
	oN = 1
	oO = ey + oN
	if oO != ew {
		ex = ex + oN
		ey = oO
		goto eQ
	}
	bF = eu + oM
	bG = ev + oM
Q:
	if bF == bB+iW {
		ez = eo
		eA = bC
		goto aC
	}
	if J+iX == bG {
		goto eS
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	w7 = base.B2i32(base.I32_extend8_s(i0) < base.I32_extend8_s(i1))
	if base.I32_extend8_s(i0) < base.I32_extend8_s(i1) {
		goto eT
	}
	oP = eo
eU:
	if base.I32_extend8_s(i0) < base.I32_extend8_s(i1) {
		goto eV
	}
	oQ = bC
eW:
	ez = oP
	eA = oQ
aC:
	if eA != 0 {
		eo = ez
		ep = eA
		goto eJ
	}
	bH = ez
	goto em
r:
	bF = bE + bB + am
	bG = bE + J + am
	goto Q
eO:
	bE = 3
	goto r
eK:
	eq = iW
	goto eL
eM:
	eu = bB
	oL = J
	ev = J
	goto eP
eR:
	bF = ex
	bG = ey
	goto Q
eS:
	ez = bD + 9
	eA = ep + (bC ^ -1)
	goto aC
eT:
	oP = bD + 9
	goto eU
eV:
	oQ = ep + (bC ^ -1)
	goto eW
eo:
	an = bz + oS
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G4 = *(*int64)(unsafe.Add(a, uint32(an+10)))
	*(*int64)(unsafe.Add(a, uint32(an+1))) = G4
	oU = 9
	oV = an + oU
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(oV))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(xb)
	xc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	oW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(an+18) < uint32(xc+oW*oU) {
		an = oV
		goto eX
	}
	i3 = oW
	goto ep
ej:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = 8477479
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 6
	i4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G5 = *(*int64)(unsafe.Add(a, uint32(e)+220))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = G5
	eB = e + 32
	if i5 != 0 {
		goto eY
	}
	bO = i4
eZ:
	if bO == i4+i5*9 {
		goto aD
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	xt = *(*int32)(unsafe.Add(a, uint32(eB)))
	if o9 != xt {
		goto aD
	}
	xu = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	m.StepsLeft = b - 1
	xv = Fn1011(m, bO+1, xu, o9)
	a = m.M
	b = m.StepsLeft
	if xv == 0 {
		jc = bO
		goto e0
	}
aD:
	jc = 0
e0:
	if jc == 0 {
		f = e
		goto b
	}
	pa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	pb = jc - pa
	pc = 9
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(pb+pc) < uint32(pd*pc) {
		goto e1
	}
	jd = pd
e2:
	if jd == 0 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = jd - 1
	xy = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(xy)
	xz = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(xz)
	xA = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(xA)
	f = e
	goto b
eY:
	bI = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = i4
	eD = i5
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = 1
	bJ = int32(uint32(eD) >> (uint(oY) % 32))
	bK = eC + bJ*9
	K = bK + oY
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if i6 < i7 {
		goto e5
	}
	eE = i7
e6:
	if uint32(eE) < 4 {
		goto e7
	}
	oZ = eE
	ao = 0
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = ao + K
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	eG = ao + bI
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if xi != xj {
		bL = 0
		goto s
	}
	i8 = 1
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(eF+i8))))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(eG+i8))))
	if xk != xl {
		bL = i8
		goto s
	}
	i9 = 2
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(eF+i9))))
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(eG+i9))))
	if xm != xn {
		bL = i9
		goto s
	}
	o0 = 3
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(eF+o0))))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(eG+o0))))
	if xo != xp {
		goto e9
	}
	o1 = 4
	eH = ao + o1
	o2 = oZ - o1
	if 3 < uint32(o2) {
		oZ = o2
		ao = eH
		goto e8
	}
	eI = eH + bI
	o3 = eH + bK + 1
	eJ = eH + K
fa:
	eK = eE + K
	if eK == eJ {
		bM = eI
		bN = eK
		goto R
	}
	o4 = eK - o3
	eL = eI
	eM = eJ
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if xq != xr {
		goto fc
	}
	o5 = 1
	o6 = eM + o5
	if o6 != eK {
		eL = eL + o5
		eM = o6
		goto fb
	}
	bM = eI + o4
	bN = eJ + o4
R:
	if bM == bI+i6 {
		eN = eC
		eO = bJ
		goto aE
	}
	if K+i7 == bN {
		goto fd
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	xs = base.B2i32(base.I32_extend8_s(ja) < base.I32_extend8_s(jb))
	if base.I32_extend8_s(ja) < base.I32_extend8_s(jb) {
		goto fe
	}
	o7 = eC
ff:
	if base.I32_extend8_s(ja) < base.I32_extend8_s(jb) {
		goto fg
	}
	o8 = bJ
fh:
	eN = o7
	eO = o8
aE:
	if eO != 0 {
		eC = eN
		eD = eO
		goto e4
	}
	bO = eN
	goto eZ
s:
	bM = bL + bI + ao
	bN = bL + K + ao
	goto R
e9:
	bL = 3
	goto s
e5:
	eE = i6
	goto e6
e7:
	eI = bI
	o3 = K
	eJ = K
	goto fa
fc:
	bM = eL
	bN = eM
	goto R
fd:
	eN = bK + 9
	eO = eD + (bJ ^ -1)
	goto aE
fe:
	o7 = bK + 9
	goto ff
fg:
	o8 = eD + (bJ ^ -1)
	goto fh
e1:
	ap = pa + pb
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G6 = *(*int64)(unsafe.Add(a, uint32(ap+10)))
	*(*int64)(unsafe.Add(a, uint32(ap+1))) = G6
	pe = 9
	pf = ap + pe
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(pf))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(xw)
	xx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	pg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(ap+18) < uint32(xx+pg*pe) {
		ap = pf
		goto fi
	}
	jd = pg
	goto e2
e3:
	ph = 0
	m.StepsLeft = b - 1
	Fn10874(m, ph, ph)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 8490028
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = 7
	je = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G7 = *(*int64)(unsafe.Add(a, uint32(e)+212))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = G7
	eP = e + 40
	if jf != 0 {
		goto fj
	}
	bV = je
fk:
	if bV == je+jf*9 {
		goto aF
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	xO = *(*int32)(unsafe.Add(a, uint32(eP)))
	if pt != xO {
		goto aF
	}
	xP = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	m.StepsLeft = b - 1
	xQ = Fn1011(m, bV+1, xP, pt)
	a = m.M
	b = m.StepsLeft
	if xQ == 0 {
		jm = bV
		goto fl
	}
aF:
	jm = 0
fl:
	if jm == 0 {
		f = e
		goto b
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	pv = jm - pu
	pw = 9
	px = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(pv+pw) < uint32(px*pw) {
		goto fm
	}
	jn = px
fn:
	if jn == 0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = jn - 1
	xT = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(xT)
	xU = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(xU)
	xV = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(xV)
	f = e
	goto b
fj:
	bP = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = je
	eR = jf
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = 1
	bQ = int32(uint32(eR) >> (uint(pi) % 32))
	bR = eQ + bQ*9
	L = bR + pi
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if jg < jh {
		goto fq
	}
	eS = jh
fr:
	if uint32(eS) < 4 {
		goto fs
	}
	pj = eS
	aq = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = aq + L
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	eU = aq + bP
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if xD != xE {
		bS = 0
		goto t
	}
	ji = 1
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(eT+ji))))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(eU+ji))))
	if xF != xG {
		bS = ji
		goto t
	}
	jj = 2
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(eT+jj))))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(eU+jj))))
	if xH != xI {
		bS = jj
		goto t
	}
	pk = 3
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(eT+pk))))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(eU+pk))))
	if xJ != xK {
		goto fu
	}
	pl = 4
	eV = aq + pl
	pm = pj - pl
	if 3 < uint32(pm) {
		pj = pm
		aq = eV
		goto ft
	}
	eW = eV + bP
	pn = eV + bR + 1
	eX = eV + L
fv:
	eY = eS + L
	if eY == eX {
		bT = eW
		bU = eY
		goto S
	}
	po = eY - pn
	eZ = eW
	e0 = eX
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if xL != xM {
		goto fx
	}
	pp = 1
	pq = e0 + pp
	if pq != eY {
		eZ = eZ + pp
		e0 = pq
		goto fw
	}
	bT = eW + po
	bU = eX + po
S:
	if bT == bP+jg {
		e1 = eQ
		e2 = bQ
		goto aG
	}
	if L+jh == bU {
		goto fy
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	xN = base.B2i32(base.I32_extend8_s(jk) < base.I32_extend8_s(jl))
	if base.I32_extend8_s(jk) < base.I32_extend8_s(jl) {
		goto fz
	}
	pr = eQ
fA:
	if base.I32_extend8_s(jk) < base.I32_extend8_s(jl) {
		goto fB
	}
	ps = bQ
fC:
	e1 = pr
	e2 = ps
aG:
	if e2 != 0 {
		eQ = e1
		eR = e2
		goto fp
	}
	bV = e1
	goto fk
t:
	bT = bS + bP + aq
	bU = bS + L + aq
	goto S
fu:
	bS = 3
	goto t
fq:
	eS = jg
	goto fr
fs:
	eW = bP
	pn = L
	eX = L
	goto fv
fx:
	bT = eZ
	bU = e0
	goto S
fy:
	e1 = bR + 9
	e2 = eR + (bQ ^ -1)
	goto aG
fz:
	pr = bR + 9
	goto fA
fB:
	ps = eR + (bQ ^ -1)
	goto fC
fm:
	ar = pu + pv
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G8 = *(*int64)(unsafe.Add(a, uint32(ar+10)))
	*(*int64)(unsafe.Add(a, uint32(ar+1))) = G8
	py = 9
	pz = ar + py
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(pz))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(xR)
	xS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(ar+18) < uint32(xS+pA*py) {
		ar = pz
		goto fD
	}
	jn = pA
	goto fn
fo:
	pB = 0
	m.StepsLeft = b - 1
	Fn10874(m, pB, pB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 8403562
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = 5
	Hd = *(*int64)(unsafe.Add(a, uint32(e)+188))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = Hd
	fx = e + 80
	if k != 0 {
		goto fE
	}
	cg = j
fF:
	if cg == j+k*9 {
		goto aH
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	yL = *(*int32)(unsafe.Add(a, uint32(fx)))
	if qq != yL {
		goto aH
	}
	yM = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	m.StepsLeft = b - 1
	yN = Fn1011(m, cg+1, yM, qq)
	a = m.M
	b = m.StepsLeft
	if yN == 0 {
		jL = cg
		goto fG
	}
aH:
	jL = 0
fG:
	if jL == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 8496178
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = 5
	He = *(*int64)(unsafe.Add(a, uint32(e)+180))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = He
	fL = e + 72
	if k != 0 {
		goto fH
	}
	cn = j
fI:
	if cn == j+k*9 {
		goto aJ
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	yZ = *(*int32)(unsafe.Add(a, uint32(fL)))
	if qC != yZ {
		goto aJ
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	m.StepsLeft = b - 1
	y1 = Fn1011(m, cn+1, y0, qC)
	a = m.M
	b = m.StepsLeft
	if y1 == 0 {
		jS = cn
		goto fJ
	}
aJ:
	jS = 0
fJ:
	if jS == 0 {
		goto aI
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	qD = jS - fZ
	qE = 9
	qF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(qD+qE) < uint32(qF*qE) {
		goto fK
	}
	jT = qF
	qK = fZ
fL:
	if jT != 0 {
		goto fM
	}
	qQ = 0
	m.StepsLeft = b - 1
	Fn10874(m, qQ, qQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	bW = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = j
	e6 = k
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = 1
	bX = int32(uint32(e6) >> (uint(pC) % 32))
	bY = e5 + bX*9
	N = bY + pC
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if jo < jp {
		goto fO
	}
	e7 = jp
fP:
	if uint32(e7) < 4 {
		goto fQ
	}
	pD = e7
	as = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = as + N
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	e9 = as + bW
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if x2 != x3 {
		bZ = 0
		goto u
	}
	jq = 1
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+jq))))
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+jq))))
	if x4 != x5 {
		bZ = jq
		goto u
	}
	jr = 2
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+jr))))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+jr))))
	if x6 != x7 {
		bZ = jr
		goto u
	}
	pE = 3
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+pE))))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+pE))))
	if x8 != x9 {
		goto fS
	}
	pF = 4
	fa = as + pF
	pG = pD - pF
	if 3 < uint32(pG) {
		pD = pG
		as = fa
		goto fR
	}
	fb = fa + bW
	pH = fa + bY + 1
	fc = fa + N
fT:
	fd = e7 + N
	if fd == fc {
		b0 = fb
		b1 = fd
		goto T
	}
	pI = fd - pH
	fe = fb
	ff = fc
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if ya != yb {
		goto fV
	}
	pJ = 1
	pK = ff + pJ
	if pK != fd {
		fe = fe + pJ
		ff = pK
		goto fU
	}
	b0 = fb + pI
	b1 = fc + pI
T:
	if b0 == bW+jo {
		fg = e5
		fh = bX
		goto aK
	}
	if N+jp == b1 {
		goto fW
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	yc = base.B2i32(base.I32_extend8_s(js) < base.I32_extend8_s(jt))
	if base.I32_extend8_s(js) < base.I32_extend8_s(jt) {
		goto fX
	}
	pL = e5
fY:
	if base.I32_extend8_s(js) < base.I32_extend8_s(jt) {
		goto fZ
	}
	pM = bX
f0:
	fg = pL
	fh = pM
aK:
	if fh != 0 {
		e5 = fg
		e6 = fh
		goto fN
	}
	b2 = fg
	goto ea
u:
	b0 = bZ + bW + as
	b1 = bZ + N + as
	goto T
fS:
	bZ = 3
	goto u
fO:
	e7 = jo
	goto fP
fQ:
	fb = bW
	pH = N
	fc = N
	goto fT
fV:
	b0 = fe
	b1 = ff
	goto T
fW:
	fg = bY + 9
	fh = e6 + (bX ^ -1)
	goto aK
fX:
	pL = bY + 9
	goto fY
fZ:
	pM = e6 + (bX ^ -1)
	goto f0
ec:
	b3 = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = j
	fk = k
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = 1
	b4 = int32(uint32(fk) >> (uint(pO) % 32))
	b5 = fj + b4*9
	O = b5 + pO
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if jv < jw {
		goto f2
	}
	fl = jw
f3:
	if uint32(fl) < 4 {
		goto f4
	}
	pP = fl
	at = 0
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = at + O
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	fn = at + b3
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if yg != yh {
		b6 = 0
		goto v
	}
	jx = 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(fm+jx))))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(fn+jx))))
	if yi != yj {
		b6 = jx
		goto v
	}
	jy = 2
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(fm+jy))))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(fn+jy))))
	if yk != yl {
		b6 = jy
		goto v
	}
	pQ = 3
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(fm+pQ))))
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(fn+pQ))))
	if ym != yn {
		goto f6
	}
	pR = 4
	fo = at + pR
	pS = pP - pR
	if 3 < uint32(pS) {
		pP = pS
		at = fo
		goto f5
	}
	fp = fo + b3
	pT = fo + b5 + 1
	fq = fo + O
f7:
	fr = fl + O
	if fr == fq {
		b7 = fp
		b8 = fr
		goto U
	}
	pU = fr - pT
	fs = fp
	ft = fq
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if yo != yp {
		goto f9
	}
	pV = 1
	pW = ft + pV
	if pW != fr {
		fs = fs + pV
		ft = pW
		goto f8
	}
	b7 = fp + pU
	b8 = fq + pU
U:
	if b7 == b3+jv {
		fu = fj
		fv = b4
		goto aL
	}
	if O+jw == b8 {
		goto ga
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	yq = base.B2i32(base.I32_extend8_s(jz) < base.I32_extend8_s(jA))
	if base.I32_extend8_s(jz) < base.I32_extend8_s(jA) {
		goto gb
	}
	pX = fj
gc:
	if base.I32_extend8_s(jz) < base.I32_extend8_s(jA) {
		goto gd
	}
	pY = b4
ge:
	fu = pX
	fv = pY
aL:
	if fv != 0 {
		fj = fu
		fk = fv
		goto f1
	}
	b9 = fu
	goto ed
v:
	b7 = b6 + b3 + at
	b8 = b6 + O + at
	goto U
f6:
	b6 = 3
	goto v
f2:
	fl = jv
	goto f3
f4:
	fp = b3
	pT = O
	fq = O
	goto f7
f9:
	b7 = fs
	b8 = ft
	goto U
ga:
	fu = b5 + 9
	fv = fk + (b4 ^ -1)
	goto aL
gb:
	pX = b5 + 9
	goto gc
gd:
	pY = fk + (b4 ^ -1)
	goto ge
gf:
	yx = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(yx)
	yy = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(yy)
	yz = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(yz)
	f = e
	goto b
ef:
	au = p0 + fw
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hb = *(*int64)(unsafe.Add(a, uint32(au+10)))
	*(*int64)(unsafe.Add(a, uint32(au+1))) = Hb
	p3 = 9
	p4 = au + p3
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(yu)
	p5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(au+18) < uint32(p5+p6*p3) {
		au = p4
		goto gg
	}
	jC = p6
	p7 = p5
	goto eg
gh:
	qe = 0
	m.StepsLeft = b - 1
	Fn10874(m, qe, qe)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	jD = jC - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = jD
	p8 = ju - fw
	p9 = 9
	if uint32(p8+p9) < uint32(jD*p9) {
		goto gi
	}
	jE = jD
gj:
	if jE == 0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = jE - 1
	goto gf
gi:
	av = p8 + p7
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hc = *(*int64)(unsafe.Add(a, uint32(av+10)))
	*(*int64)(unsafe.Add(a, uint32(av+1))) = Hc
	qa = 9
	qb = av + qa
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(qb))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(yv)
	yw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	qc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(av+18) < uint32(yw+qc*qa) {
		av = qb
		goto gk
	}
	jE = qc
	goto gj
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 8403562
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 5
	Hh = *(*int64)(unsafe.Add(a, uint32(e)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = Hh
	f0 = e - -64
	if k != 0 {
		goto gl
	}
	cu = j
gm:
	if cu == j+k*9 {
		goto aM
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	zj = *(*int32)(unsafe.Add(a, uint32(f0)))
	if q3 != zj {
		goto aM
	}
	zk = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	m.StepsLeft = b - 1
	zl = Fn1011(m, cu+1, zk, q3)
	a = m.M
	b = m.StepsLeft
	if zl == 0 {
		j2 = cu
		goto gn
	}
aM:
	j2 = 0
gn:
	if j2 != 0 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 8537279
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = 5
	Hj = *(*int64)(unsafe.Add(a, uint32(e)+164))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = Hj
	ge = e + 56
	if k != 0 {
		goto gq
	}
	cB = j
gr:
	if cB == j+k*9 {
		goto aN
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	zB = *(*int32)(unsafe.Add(a, uint32(ge)))
	if rn != zB {
		goto aN
	}
	zC = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	m.StepsLeft = b - 1
	zD = Fn1011(m, cB+1, zC, rn)
	a = m.M
	b = m.StepsLeft
	if zD == 0 {
		ka = cB
		goto gs
	}
aN:
	ka = 0
gs:
	if ka != 0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 8496178
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 5
	Hl = *(*int64)(unsafe.Add(a, uint32(e)+156))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Hl
	gt = e + 48
	if k != 0 {
		goto gu
	}
	cI = j
gv:
	if cI == j+k*9 {
		goto aO
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	zU = *(*int32)(unsafe.Add(a, uint32(gt)))
	if rH != zU {
		goto aO
	}
	zV = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	m.StepsLeft = b - 1
	zW = Fn1011(m, cI+1, zV, rH)
	a = m.M
	b = m.StepsLeft
	if zW == 0 {
		ki = cI
		goto gw
	}
aO:
	ki = 0
gw:
	if ki == 0 {
		f = e
		goto b
	}
	rI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	rJ = ki - rI
	rK = 9
	rL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(rJ+rK) < uint32(rL*rK) {
		goto gx
	}
	kj = rL
gy:
	if kj == 0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = kj - 1
	zZ = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(zZ)
	z0 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(z0)
	z1 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z1)
	f = e
	goto b
fE:
	ca = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = j
	fz = k
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qf = 1
	cb = int32(uint32(fz) >> (uint(qf) % 32))
	cc = fy + cb*9
	P = cc + qf
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if jF < jG {
		goto gB
	}
	fA = jG
gC:
	if uint32(fA) < 4 {
		goto gD
	}
	qg = fA
	aw = 0
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = aw + P
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	fC = aw + ca
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if yA != yB {
		cd = 0
		goto w
	}
	jH = 1
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+jH))))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(fC+jH))))
	if yC != yD {
		cd = jH
		goto w
	}
	jI = 2
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(fB+jI))))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(fC+jI))))
	if yE != yF {
		cd = jI
		goto w
	}
	qh = 3
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(fB+qh))))
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(fC+qh))))
	if yG != yH {
		goto gF
	}
	qi = 4
	fD = aw + qi
	qj = qg - qi
	if 3 < uint32(qj) {
		qg = qj
		aw = fD
		goto gE
	}
	fE = fD + ca
	qk = fD + cc + 1
	fF = fD + P
gG:
	fG = fA + P
	if fG == fF {
		ce = fE
		cf = fG
		goto V
	}
	ql = fG - qk
	fH = fE
	fI = fF
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if yI != yJ {
		goto gI
	}
	qm = 1
	qn = fI + qm
	if qn != fG {
		fH = fH + qm
		fI = qn
		goto gH
	}
	ce = fE + ql
	cf = fF + ql
V:
	if ce == ca+jF {
		fJ = fy
		fK = cb
		goto aP
	}
	if P+jG == cf {
		goto gJ
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	yK = base.B2i32(base.I32_extend8_s(jJ) < base.I32_extend8_s(jK))
	if base.I32_extend8_s(jJ) < base.I32_extend8_s(jK) {
		goto gK
	}
	qo = fy
gL:
	if base.I32_extend8_s(jJ) < base.I32_extend8_s(jK) {
		goto gM
	}
	qp = cb
gN:
	fJ = qo
	fK = qp
aP:
	if fK != 0 {
		fy = fJ
		fz = fK
		goto gA
	}
	cg = fJ
	goto fF
w:
	ce = cd + ca + aw
	cf = cd + P + aw
	goto V
gF:
	cd = 3
	goto w
gB:
	fA = jF
	goto gC
gD:
	fE = ca
	qk = P
	fF = P
	goto gG
gI:
	ce = fH
	cf = fI
	goto V
gJ:
	fJ = cc + 9
	fK = fz + (cb ^ -1)
	goto aP
gK:
	qo = cc + 9
	goto gL
gM:
	qp = fz + (cb ^ -1)
	goto gN
fH:
	ch = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = j
	fN = k
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qr = 1
	ci = int32(uint32(fN) >> (uint(qr) % 32))
	cj = fM + ci*9
	Q = cj + qr
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if jM < jN {
		goto gP
	}
	fO = jN
gQ:
	if uint32(fO) < 4 {
		goto gR
	}
	qs = fO
	ax = 0
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = ax + Q
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	fQ = ax + ch
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if yO != yP {
		ck = 0
		goto x
	}
	jO = 1
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+jO))))
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+jO))))
	if yQ != yR {
		ck = jO
		goto x
	}
	jP = 2
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(fP+jP))))
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+jP))))
	if yS != yT {
		ck = jP
		goto x
	}
	qt = 3
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(fP+qt))))
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+qt))))
	if yU != yV {
		goto gT
	}
	qu = 4
	fR = ax + qu
	qv = qs - qu
	if 3 < uint32(qv) {
		qs = qv
		ax = fR
		goto gS
	}
	fS = fR + ch
	qw = fR + cj + 1
	fT = fR + Q
gU:
	fU = fO + Q
	if fU == fT {
		cl = fS
		cm = fU
		goto W
	}
	qx = fU - qw
	fV = fS
	fW = fT
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	if yW != yX {
		goto gW
	}
	qy = 1
	qz = fW + qy
	if qz != fU {
		fV = fV + qy
		fW = qz
		goto gV
	}
	cl = fS + qx
	cm = fT + qx
W:
	if cl == ch+jM {
		fX = fM
		fY = ci
		goto aQ
	}
	if Q+jN == cm {
		goto gX
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	yY = base.B2i32(base.I32_extend8_s(jQ) < base.I32_extend8_s(jR))
	if base.I32_extend8_s(jQ) < base.I32_extend8_s(jR) {
		goto gY
	}
	qA = fM
gZ:
	if base.I32_extend8_s(jQ) < base.I32_extend8_s(jR) {
		goto g0
	}
	qB = ci
g1:
	fX = qA
	fY = qB
aQ:
	if fY != 0 {
		fM = fX
		fN = fY
		goto gO
	}
	cn = fX
	goto fI
x:
	cl = ck + ch + ax
	cm = ck + Q + ax
	goto W
gT:
	ck = 3
	goto x
gP:
	fO = jM
	goto gQ
gR:
	fS = ch
	qw = Q
	fT = Q
	goto gU
gW:
	cl = fV
	cm = fW
	goto W
gX:
	fX = cj + 9
	fY = fN + (ci ^ -1)
	goto aQ
gY:
	qA = cj + 9
	goto gZ
g0:
	qB = fN + (ci ^ -1)
	goto g1
g2:
	y5 = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(y5)
	y6 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(y6)
	y7 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y7)
	f = e
	goto b
fK:
	ay = qD + fZ
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hf = *(*int64)(unsafe.Add(a, uint32(ay+10)))
	*(*int64)(unsafe.Add(a, uint32(ay+1))) = Hf
	qG = 9
	qH = ay + qG
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(qH))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(y2)
	qI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	qJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(ay+18) < uint32(qI+qJ*qG) {
		ay = qH
		goto g3
	}
	jT = qJ
	qK = qI
	goto fL
g4:
	qR = 0
	m.StepsLeft = b - 1
	Fn10874(m, qR, qR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	jU = jT - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = jU
	qL = jL - fZ
	qM = 9
	if uint32(qL+qM) < uint32(jU*qM) {
		goto g5
	}
	jV = jU
g6:
	if jV == 0 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = jV - 1
	goto g2
g5:
	az = qL + qK
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hg = *(*int64)(unsafe.Add(a, uint32(az+10)))
	*(*int64)(unsafe.Add(a, uint32(az+1))) = Hg
	qN = 9
	qO = az + qN
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(qO))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(y3)
	y4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	qP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(az+18) < uint32(y4+qP*qN) {
		az = qO
		goto g7
	}
	jV = qP
	goto g6
gl:
	co = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = j
	f2 = k
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qS = 1
	cp = int32(uint32(f2) >> (uint(qS) % 32))
	cq = f1 + cp*9
	R = cq + qS
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jW < jX {
		goto g9
	}
	f3 = jX
ha:
	if uint32(f3) < 4 {
		goto hb
	}
	qT = f3
	aA = 0
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = aA + R
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	f5 = aA + co
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if y8 != y9 {
		cr = 0
		goto y
	}
	jY = 1
	za = int32(*(*uint8)(unsafe.Add(a, uint32(f4+jY))))
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(f5+jY))))
	if za != zb {
		cr = jY
		goto y
	}
	jZ = 2
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(f4+jZ))))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(f5+jZ))))
	if zc != zd {
		cr = jZ
		goto y
	}
	qU = 3
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(f4+qU))))
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(f5+qU))))
	if ze != zf {
		goto hd
	}
	qV = 4
	f6 = aA + qV
	qW = qT - qV
	if 3 < uint32(qW) {
		qT = qW
		aA = f6
		goto hc
	}
	f7 = f6 + co
	qX = f6 + cq + 1
	f8 = f6 + R
he:
	f9 = f3 + R
	if f9 == f8 {
		cs = f7
		ct = f9
		goto X
	}
	qY = f9 - qX
	ga = f7
	gb = f8
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if zg != zh {
		goto hg
	}
	qZ = 1
	q0 = gb + qZ
	if q0 != f9 {
		ga = ga + qZ
		gb = q0
		goto hf
	}
	cs = f7 + qY
	ct = f8 + qY
X:
	if cs == co+jW {
		gc = f1
		gd = cp
		goto aR
	}
	if R+jX == ct {
		goto hh
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	zi = base.B2i32(base.I32_extend8_s(j0) < base.I32_extend8_s(j1))
	if base.I32_extend8_s(j0) < base.I32_extend8_s(j1) {
		goto hi
	}
	q1 = f1
hj:
	if base.I32_extend8_s(j0) < base.I32_extend8_s(j1) {
		goto hk
	}
	q2 = cp
hl:
	gc = q1
	gd = q2
aR:
	if gd != 0 {
		f1 = gc
		f2 = gd
		goto g8
	}
	cu = gc
	goto gm
y:
	cs = cr + co + aA
	ct = cr + R + aA
	goto X
hd:
	cr = 3
	goto y
g9:
	f3 = jW
	goto ha
hb:
	f7 = co
	qX = R
	f8 = R
	goto he
hg:
	cs = ga
	ct = gb
	goto X
hh:
	gc = cq + 9
	gd = f2 + (cp ^ -1)
	goto aR
hi:
	q1 = cq + 9
	goto hj
hk:
	q2 = f2 + (cp ^ -1)
	goto hl
gp:
	q4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q5 = j2 - q4
	q6 = 9
	q7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(q5+q6) < uint32(q7*q6) {
		goto hm
	}
	j3 = q7
hn:
	if j3 == 0 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j3 - 1
	zo = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(zo)
	zp = 26746
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(zp)
	f = e
	goto b
hm:
	aB = q4 + q5
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hi = *(*int64)(unsafe.Add(a, uint32(aB+10)))
	*(*int64)(unsafe.Add(a, uint32(aB+1))) = Hi
	q8 = 9
	q9 = aB + q8
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(zm)
	zn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ra = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aB+18) < uint32(zn+ra*q8) {
		aB = q9
		goto hp
	}
	j3 = ra
	goto hn
ho:
	rb = 0
	m.StepsLeft = b - 1
	Fn10874(m, rb, rb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	cv = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = j
	gg = k
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = 1
	cw = int32(uint32(gg) >> (uint(rc) % 32))
	cx = gf + cw*9
	S = cx + rc
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if j4 < j5 {
		goto hr
	}
	gh = j5
hs:
	if uint32(gh) < 4 {
		goto ht
	}
	rd = gh
	aC = 0
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = aC + S
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	gj = aC + cv
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if zq != zr {
		cy = 0
		goto z
	}
	j6 = 1
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(gi+j6))))
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(gj+j6))))
	if zs != zt {
		cy = j6
		goto z
	}
	j7 = 2
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(gi+j7))))
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(gj+j7))))
	if zu != zv {
		cy = j7
		goto z
	}
	re = 3
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(gi+re))))
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(gj+re))))
	if zw != zx {
		goto hv
	}
	rf = 4
	gk = aC + rf
	rg = rd - rf
	if 3 < uint32(rg) {
		rd = rg
		aC = gk
		goto hu
	}
	gl = gk + cv
	rh = gk + cx + 1
	gm = gk + S
hw:
	gn = gh + S
	if gn == gm {
		cz = gl
		cA = gn
		goto Y
	}
	ri = gn - rh
	gp = gl
	gq = gm
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if zy != zz {
		goto hy
	}
	rj = 1
	rk = gq + rj
	if rk != gn {
		gp = gp + rj
		gq = rk
		goto hx
	}
	cz = gl + ri
	cA = gm + ri
Y:
	if cz == cv+j4 {
		gr = gf
		gs = cw
		goto aS
	}
	if S+j5 == cA {
		goto hz
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	zA = base.B2i32(base.I32_extend8_s(j8) < base.I32_extend8_s(j9))
	if base.I32_extend8_s(j8) < base.I32_extend8_s(j9) {
		goto hA
	}
	rl = gf
hB:
	if base.I32_extend8_s(j8) < base.I32_extend8_s(j9) {
		goto hC
	}
	rm = cw
hD:
	gr = rl
	gs = rm
aS:
	if gs != 0 {
		gf = gr
		gg = gs
		goto hq
	}
	cB = gr
	goto gr
z:
	cz = cy + cv + aC
	cA = cy + S + aC
	goto Y
hv:
	cy = 3
	goto z
hr:
	gh = j4
	goto hs
ht:
	gl = cv
	rh = S
	gm = S
	goto hw
hy:
	cz = gp
	cA = gq
	goto Y
hz:
	gr = cx + 9
	gs = gg + (cw ^ -1)
	goto aS
hA:
	rl = cx + 9
	goto hB
hC:
	rm = gg + (cw ^ -1)
	goto hD
gt:
	ro = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	rp = ka - ro
	rq = 9
	rr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(rp+rq) < uint32(rr*rq) {
		goto hE
	}
	kb = rr
hF:
	if kb == 0 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = kb - 1
	zG = 3
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(zG)
	zH = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(zH)
	zI = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(zI)
	f = e
	goto b
hE:
	aD = ro + rp
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hk = *(*int64)(unsafe.Add(a, uint32(aD+10)))
	*(*int64)(unsafe.Add(a, uint32(aD+1))) = Hk
	rs = 9
	rt = aD + rs
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(rt))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(zE)
	zF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ru = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aD+18) < uint32(zF+ru*rs) {
		aD = rt
		goto hH
	}
	kb = ru
	goto hF
hG:
	rv = 0
	m.StepsLeft = b - 1
	Fn10874(m, rv, rv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	cC = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = j
	gv = k
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rw = 1
	cD = int32(uint32(gv) >> (uint(rw) % 32))
	cE = gu + cD*9
	T = cE + rw
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if kc < kd {
		goto hJ
	}
	gw = kd
hK:
	if uint32(gw) < 4 {
		goto hL
	}
	rx = gw
	aE = 0
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = aE + T
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	gy = aE + cC
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	if zJ != zK {
		cF = 0
		goto A
	}
	ke = 1
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(gx+ke))))
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(gy+ke))))
	if zL != zM {
		cF = ke
		goto A
	}
	kf = 2
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(gx+kf))))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(gy+kf))))
	if zN != zO {
		cF = kf
		goto A
	}
	ry = 3
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(gx+ry))))
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(gy+ry))))
	if zP != zQ {
		goto hN
	}
	rz = 4
	gz = aE + rz
	rA = rx - rz
	if 3 < uint32(rA) {
		rx = rA
		aE = gz
		goto hM
	}
	gA = gz + cC
	rB = gz + cE + 1
	gB = gz + T
hO:
	gC = gw + T
	if gC == gB {
		cG = gA
		cH = gC
		goto Z
	}
	rC = gC - rB
	gD = gA
	gE = gB
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	if zR != zS {
		goto hQ
	}
	rD = 1
	rE = gE + rD
	if rE != gC {
		gD = gD + rD
		gE = rE
		goto hP
	}
	cG = gA + rC
	cH = gB + rC
Z:
	if cG == cC+kc {
		gF = gu
		gG = cD
		goto aT
	}
	if T+kd == cH {
		goto hR
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	zT = base.B2i32(base.I32_extend8_s(kg) < base.I32_extend8_s(kh))
	if base.I32_extend8_s(kg) < base.I32_extend8_s(kh) {
		goto hS
	}
	rF = gu
hT:
	if base.I32_extend8_s(kg) < base.I32_extend8_s(kh) {
		goto hU
	}
	rG = cD
hV:
	gF = rF
	gG = rG
aT:
	if gG != 0 {
		gu = gF
		gv = gG
		goto hI
	}
	cI = gF
	goto gv
A:
	cG = cF + cC + aE
	cH = cF + T + aE
	goto Z
hN:
	cF = 3
	goto A
hJ:
	gw = kc
	goto hK
hL:
	gA = cC
	rB = T
	gB = T
	goto hO
hQ:
	cG = gD
	cH = gE
	goto Z
hR:
	gF = cE + 9
	gG = gv + (cD ^ -1)
	goto aT
hS:
	rF = cE + 9
	goto hT
hU:
	rG = gv + (cD ^ -1)
	goto hV
gx:
	aF = rI + rJ
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hm = *(*int64)(unsafe.Add(a, uint32(aF+10)))
	*(*int64)(unsafe.Add(a, uint32(aF+1))) = Hm
	rM = 9
	rN = aF + rM
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(rN))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(zX)
	zY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aF+18) < uint32(zY+rO*rM) {
		aF = rN
		goto hW
	}
	kj = rO
	goto gy
gz:
	rP = 0
	m.StepsLeft = b - 1
	Fn10874(m, rP, rP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	cJ = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = aG
	gJ = aH
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = 1
	cK = int32(uint32(gJ) >> (uint(rQ) % 32))
	cL = gI + cK*9
	U = cL + rQ
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if kk < kl {
		goto hY
	}
	gK = kl
hZ:
	if uint32(gK) < 4 {
		goto h0
	}
	rR = gK
	aI = 0
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = aI + U
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	gM = aI + cJ
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if z4 != z5 {
		cM = 0
		goto B
	}
	km = 1
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(gL+km))))
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(gM+km))))
	if z6 != z7 {
		cM = km
		goto B
	}
	kn = 2
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(gL+kn))))
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(gM+kn))))
	if z8 != z9 {
		cM = kn
		goto B
	}
	rS = 3
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(gL+rS))))
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(gM+rS))))
	if Aa != Ab {
		goto h2
	}
	rT = 4
	gN = aI + rT
	rU = rR - rT
	if 3 < uint32(rU) {
		rR = rU
		aI = gN
		goto h1
	}
	gO = gN + cJ
	rV = gN + cL + 1
	gP = gN + U
h3:
	gQ = gK + U
	if gQ == gP {
		cN = gO
		cO = gQ
		goto aa
	}
	rW = gQ - rV
	gR = gO
	gS = gP
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if Ac != Ad {
		goto h5
	}
	rX = 1
	rY = gS + rX
	if rY != gQ {
		gR = gR + rX
		gS = rY
		goto h4
	}
	cN = gO + rW
	cO = gP + rW
aa:
	if cN == cJ+kk {
		gT = gI
		gU = cK
		goto aU
	}
	if U+kl == cO {
		goto h6
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	Ae = base.B2i32(base.I32_extend8_s(ko) < base.I32_extend8_s(kp))
	if base.I32_extend8_s(ko) < base.I32_extend8_s(kp) {
		goto h7
	}
	rZ = gI
h8:
	if base.I32_extend8_s(ko) < base.I32_extend8_s(kp) {
		goto h9
	}
	r0 = cK
ia:
	gT = rZ
	gU = r0
aU:
	if gU != 0 {
		gI = gT
		gJ = gU
		goto hX
	}
	cP = gT
	goto dZ
B:
	cN = cM + cJ + aI
	cO = cM + U + aI
	goto aa
h2:
	cM = 3
	goto B
hY:
	gK = kk
	goto hZ
h0:
	gO = cJ
	rV = U
	gP = U
	goto h3
h5:
	cN = gR
	cO = gS
	goto aa
h6:
	gT = cL + 9
	gU = gJ + (cK ^ -1)
	goto aU
h7:
	rZ = cL + 9
	goto h8
h9:
	r0 = gJ + (cK ^ -1)
	goto ia
d1:
	r2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r3 = kq - r2
	r4 = 9
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(r3+r4) < uint32(r5*r4) {
		goto ib
	}
	kr = r5
ic:
	if kr == 0 {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = kr - 1
	Ak = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(Ak)
	Al = 25198
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(Al)
	f = e
	goto b
ib:
	aJ = r2 + r3
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ho = *(*int64)(unsafe.Add(a, uint32(aJ+10)))
	*(*int64)(unsafe.Add(a, uint32(aJ+1))) = Ho
	r6 = 9
	r7 = aJ + r6
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(r7))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(Ai)
	Aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aJ+18) < uint32(Aj+r8*r6) {
		aJ = r7
		goto ie
	}
	kr = r8
	goto ic
id:
	r9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, r9, r9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	cQ = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = aG
	gX = aH
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sa = 1
	cR = int32(uint32(gX) >> (uint(sa) % 32))
	cS = gW + cR*9
	V = cS + sa
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if ks < kt {
		goto ih
	}
	gY = kt
ii:
	if uint32(gY) < 4 {
		goto ij
	}
	sb = gY
	aK = 0
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = aK + V
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	g0 = aK + cQ
	An = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if Am != An {
		cT = 0
		goto C
	}
	ku = 1
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+ku))))
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(g0+ku))))
	if Ao != Ap {
		cT = ku
		goto C
	}
	kv = 2
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+kv))))
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(g0+kv))))
	if Aq != Ar {
		cT = kv
		goto C
	}
	sc = 3
	As = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+sc))))
	At = int32(*(*uint8)(unsafe.Add(a, uint32(g0+sc))))
	if As != At {
		goto il
	}
	sd = 4
	g1 = aK + sd
	se = sb - sd
	if 3 < uint32(se) {
		sb = se
		aK = g1
		goto ik
	}
	g2 = g1 + cQ
	sf = g1 + cS + 1
	g3 = g1 + V
im:
	g4 = gY + V
	if g4 == g3 {
		cU = g2
		cV = g4
		goto ab
	}
	sg = g4 - sf
	g5 = g2
	g6 = g3
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if Au != Av {
		goto io
	}
	sh = 1
	si = g6 + sh
	if si != g4 {
		g5 = g5 + sh
		g6 = si
		goto in
	}
	cU = g2 + sg
	cV = g3 + sg
ab:
	if cU == cQ+ks {
		g7 = gW
		g8 = cR
		goto aV
	}
	if V+kt == cV {
		goto ip
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	Aw = base.B2i32(base.I32_extend8_s(kw) < base.I32_extend8_s(kx))
	if base.I32_extend8_s(kw) < base.I32_extend8_s(kx) {
		goto iq
	}
	sj = gW
ir:
	if base.I32_extend8_s(kw) < base.I32_extend8_s(kx) {
		goto is
	}
	sk = cR
it:
	g7 = sj
	g8 = sk
aV:
	if g8 != 0 {
		gW = g7
		gX = g8
		goto ig
	}
	cW = g7
	goto d3
C:
	cU = cT + cQ + aK
	cV = cT + V + aK
	goto ab
il:
	cT = 3
	goto C
ih:
	gY = ks
	goto ii
ij:
	g2 = cQ
	sf = V
	g3 = V
	goto im
io:
	cU = g5
	cV = g6
	goto ab
ip:
	g7 = cS + 9
	g8 = gX + (cR ^ -1)
	goto aV
iq:
	sj = cS + 9
	goto ir
is:
	sk = gX + (cR ^ -1)
	goto it
d5:
	aL = sm + sn
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hq = *(*int64)(unsafe.Add(a, uint32(aL+10)))
	*(*int64)(unsafe.Add(a, uint32(aL+1))) = Hq
	sq = 9
	sr = aL + sq
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(sr))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(AA)
	AB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ss = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aL+18) < uint32(AB+ss*sq) {
		aL = sr
		goto iu
	}
	kz = ss
	goto d6
d7:
	st = 0
	m.StepsLeft = b - 1
	Fn10874(m, st, st)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	cZ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = cX
	hb = cY
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	su = 1
	c0 = int32(uint32(hb) >> (uint(su) % 32))
	c1 = ha + c0*9
	W = c1 + su
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if kA < kB {
		goto iw
	}
	hc = kB
ix:
	if uint32(hc) < 4 {
		goto iy
	}
	sv = hc
	aM = 0
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = aM + W
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	he = aM + cZ
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if AE != AF {
		c2 = 0
		goto D
	}
	kC = 1
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(hd+kC))))
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(he+kC))))
	if AG != AH {
		c2 = kC
		goto D
	}
	kD = 2
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(hd+kD))))
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(he+kD))))
	if AI != AJ {
		c2 = kD
		goto D
	}
	sw = 3
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(hd+sw))))
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(he+sw))))
	if AK != AL {
		goto iA
	}
	sx = 4
	hf = aM + sx
	sy = sv - sx
	if 3 < uint32(sy) {
		sv = sy
		aM = hf
		goto iz
	}
	hg = hf + cZ
	sz = hf + c1 + 1
	hh = hf + W
iB:
	hi = hc + W
	if hi == hh {
		c3 = hg
		c4 = hi
		goto ac
	}
	sA = hi - sz
	hj = hg
	hk = hh
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	if AM != AN {
		goto iD
	}
	sB = 1
	sC = hk + sB
	if sC != hi {
		hj = hj + sB
		hk = sC
		goto iC
	}
	c3 = hg + sA
	c4 = hh + sA
ac:
	if c3 == cZ+kA {
		hl = ha
		hm = c0
		goto aW
	}
	if W+kB == c4 {
		goto iE
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	AO = base.B2i32(base.I32_extend8_s(kE) < base.I32_extend8_s(kF))
	if base.I32_extend8_s(kE) < base.I32_extend8_s(kF) {
		goto iF
	}
	sD = ha
iG:
	if base.I32_extend8_s(kE) < base.I32_extend8_s(kF) {
		goto iH
	}
	sE = c0
iI:
	hl = sD
	hm = sE
aW:
	if hm != 0 {
		ha = hl
		hb = hm
		goto iv
	}
	c5 = hl
	goto dU
D:
	c3 = c2 + cZ + aM
	c4 = c2 + W + aM
	goto ac
iA:
	c2 = 3
	goto D
iw:
	hc = kA
	goto ix
iy:
	hg = cZ
	sz = W
	hh = W
	goto iB
iD:
	c3 = hj
	c4 = hk
	goto ac
iE:
	hl = c1 + 9
	hm = hb + (c0 ^ -1)
	goto aW
iF:
	sD = c1 + 9
	goto iG
iH:
	sE = hb + (c0 ^ -1)
	goto iI
dW:
	aN = cX + sG
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hs = *(*int64)(unsafe.Add(a, uint32(aN+10)))
	*(*int64)(unsafe.Add(a, uint32(aN+1))) = Hs
	sI = 9
	sJ = aN + sI
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(sJ))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(AS)
	AT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	sK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aN+18) < uint32(AT+sK*sI) {
		aN = sJ
		goto iJ
	}
	kH = sK
	goto dX
aX:
	BD = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(BD)
	BE = 29299
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(BE)
	te = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if te != 0 {
		tf = te
		goto cf
	}
	BF = 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(BF)
	*(*int32)(unsafe.Add(a, uint32(l1)+10)) = 1853120844
	goto cg
i:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aS)
	X = 1
	goto f
cc:
	kN = l1 + 1
	kO = 25381072
	kP = 420
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = int32(uint32(kP) >> 1)
	kR = kO + kQ<<2
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(kR))))
	hn = 8
	sQ = 65535
	sR = (sP<<(uint(hn)%32) | int32(uint32(sP)>>(uint(hn)%32))) & sQ
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(kN))))
	sT = (sS<<(uint(hn)%32) | int32(uint32(sS)>>(uint(hn)%32))) & sQ
	if sR != sT {
		goto iL
	}
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(kR+2))))
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	ho = A2 - A3
iM:
	A4 = base.B2i32(ho < 0)
	if ho < 0 {
		goto iN
	}
	aR = kO
iO:
	if ho < 0 {
		goto iP
	}
	kS = kQ
iQ:
	if kS != 0 {
		kO = aR
		kP = kS
		goto iK
	}
	kT = 0
	if aR == 25382752 {
		X = kT
		goto f
	}
	A5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(kN))))
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+2))))
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if A5^A6|(A7^A8) != 0 {
		X = kT
		goto f
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aR+1680)))
	if kU == 0 {
		X = kT
		goto f
	}
	m.StepsLeft = b - 1
	c8 = Fn1018(m, kU)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto iR
	}
	if c8 == 0 {
		aS = c8
		goto i
	}
	base.MemoryCopy(m, kN, kU, c8)
	aS = c8
	goto i
cb:
	kI = l1 + 1
	kJ = 25381008
	kK = 8
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = int32(uint32(kK) >> 1)
	sL = 3
	sM = kJ + kL*sL
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(sM))))
	q = 8
	aP = 65535
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(kI))))
	AY = base.B2i32((aO<<(uint(q)%32)|int32(uint32(aO)>>(uint(q)%32)))&aP-(aQ<<(uint(q)%32)|int32(uint32(aQ)>>(uint(q)%32)))&aP < 0)
	if (aO<<(uint(q)%32)|int32(uint32(aO)>>(uint(q)%32)))&aP-(aQ<<(uint(q)%32)|int32(uint32(aQ)>>(uint(q)%32)))&aP < 0 {
		goto iT
	}
	c6 = kJ
iU:
	if (aO<<(uint(q)%32)|int32(uint32(aO)>>(uint(q)%32)))&aP-(aQ<<(uint(q)%32)|int32(uint32(aQ)>>(uint(q)%32)))&aP < 0 {
		goto iV
	}
	kM = kL
iW:
	if kM != 0 {
		kJ = c6
		kK = kM
		goto iS
	}
	sN = 0
	if c6 == 25381032 {
		X = sN
		goto f
	}
	AZ = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	A0 = int32(*(*uint16)(unsafe.Add(a, uint32(kI))))
	if AZ != A0 {
		X = sN
		goto f
	}
	A1 = base.I32_div_s(c6-25381008, int32(3))
	sO = *(*int32)(unsafe.Add(a, uint32(A1<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	c7 = Fn1018(m, sO)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		goto iX
	}
	if c7 == 0 {
		aS = c7
		goto i
	}
	base.MemoryCopy(m, kI, sO, c7)
	aS = c7
	goto i
iT:
	c6 = sM + sL
	goto iU
iV:
	kM = kK + (kL ^ -1)
	goto iW
iX:
	aS = 0
	goto i
iL:
	if uint32(sR) < uint32(sT) {
		goto iY
	}
	sU = 1
iZ:
	ho = sU
	goto iM
iY:
	sU = -1
	goto iZ
iN:
	aR = kR + 4
	goto iO
iP:
	kS = kP + (kQ ^ -1)
	goto iQ
iR:
	aS = 0
	goto i
ad:
	BB = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(BB)
	*(*uint16)(unsafe.Add(a, uint32(l1)+15)) = uint16(k0)
	goto c
i0:
	Bu = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	td = c + 2
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(td))))
	if Bu^25192|(Bv^115) == 0 {
		goto aX
	}
	Bw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(td))))
	if Bw^30579|(Bx^99) != 0 {
		goto c
	}
	By = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(By)
	Bz = 30579
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(Bz)
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if BA != 0 {
		goto c
	}
	k0 = 17475
	goto ad
cd:
	Bt = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	tc = base.B2i32(Bt != 26739)
	if tc|tc != 0 {
		goto c
	}
	goto aX
ce:
	kV = 6
	kW = 25384432
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(uint32(kV) >> 1)
	kY = kW + kX<<2
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(kY))))
	hp = 8
	sW = 65535
	sX = (sV<<(uint(hp)%32) | int32(uint32(sV)>>(uint(hp)%32))) & sW
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	sZ = (sY<<(uint(hp)%32) | int32(uint32(sY)>>(uint(hp)%32))) & sW
	if sX != sZ {
		goto i2
	}
	s1 = 2
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(kY+s1))))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+s1))))
	hq = Ba - Bb
i3:
	Bc = base.B2i32(hq < 0)
	if hq < 0 {
		goto i4
	}
	c9 = kW
i5:
	if hq < 0 {
		goto i6
	}
	kZ = kX
i7:
	if kZ != 0 {
		kV = kZ
		kW = c9
		goto i1
	}
	if c9 == 25384456 {
		goto c
	}
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hr = 8
	s3 = 65535
	s4 = (s2<<(uint(hr)%32) | int32(uint32(s2)>>(uint(hr)%32))) & s3
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	s6 = (s5<<(uint(hr)%32) | int32(uint32(s5)>>(uint(hr)%32))) & s3
	if s4 != s6 {
		goto i8
	}
	s8 = 2
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+s8))))
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(c9+s8))))
	s9 = Bd - Be
i9:
	if s9 < 0 {
		goto c
	}
	Bf = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ta = c + 2
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	if Bf^28259|(Bg^114) == 0 {
		goto ja
	}
	Bk = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	if Bk^29284|(Bl^119) == 0 {
		goto aY
	}
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	tb = c + 2
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(tb))))
	if Bm^29296|(Bn^115) == 0 {
		goto aY
	}
	Bo = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(tb))))
	if Bo^28276|(Bp^102) != 0 {
		goto i0
	}
aY:
	Bq = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(Bq)
	Br = 24934
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(Br)
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if Bs != 0 {
		goto c
	}
	k0 = 17985
	goto ad
i2:
	if uint32(sX) < uint32(sZ) {
		goto jb
	}
	s0 = 1
jc:
	hq = s0
	goto i3
jb:
	s0 = -1
	goto jc
i4:
	c9 = kY + 4
	goto i5
i6:
	kZ = kV + (kX ^ -1)
	goto i7
i8:
	if uint32(s4) < uint32(s6) {
		goto jd
	}
	s7 = 1
je:
	s9 = s7
	goto i9
jd:
	s7 = -1
	goto je
ja:
	Bh = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(Bh)
	Bi = 29299
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(Bi)
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if Bj != 0 {
		goto c
	}
	k0 = 17741
	goto ad
a:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(d)
	aa = 2
	goto h
aZ:
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch Ga - 2 {
	case 0:
		goto jf
	case 1:
		goto jg
	default:
	}
E:
	d = 16723
	goto a
ae:
	d = 21842
	goto a
af:
	d = 21842
	goto a
ag:
	d = 21330
	goto a
jh:
	F7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if F7 == 29288 {
		goto ji
	}
	F8 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if F8 == 27501 {
		goto jj
	}
	F9 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if F9 != 27763 {
		goto ag
	}
	d = 18771
	goto a
jk:
	hH = 21064
	FZ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hI = c + 2
	F0 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if FZ^27491|(F0^109) == 0 {
		d = hH
		goto a
	}
	F1 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if F1^27748|(F2^109) == 0 {
		d = hH
		goto a
	}
	F3 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if F3^29545|(F4^116) == 0 {
		d = hH
		goto a
	}
	F5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if F5^30066|(F6^111) == 0 {
		d = hH
		goto a
	}
	goto ag
jl:
	FY = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if FY != 29538 {
		goto jh
	}
	d = 16706
	goto a
a0:
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch Ea - 2 {
	case 0:
		goto jm
	case 1:
		goto jn
	default:
		goto af
	}
a1:
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch DZ - 2 {
	case 0:
		goto jo
	case 1:
		goto jp
	default:
	}
a2:
	d = 19782
	goto a
jq:
	DR = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	lk = g + 2
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	if DR^13109|(DS^54) == 0 {
		goto aZ
	}
	DT = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	if DT^14389|(DU^50) == 0 {
		goto a1
	}
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	tT = DV ^ 48
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if tT|(DW^12600) == 0 {
		goto a0
	}
	DX = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if tT|(DX^14648) != 0 {
		goto g
	}
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch DY - 2 {
	case 0:
		goto jl
	case 1:
		goto jk
	default:
		goto ag
	}
ah:
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if DO != 3 {
		goto a3
	}
	DP = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if DP^26998|(DQ^99) != 0 {
		goto a3
	}
	d = 22611
	goto a
I:
	lb = 8
	lc = 25387040
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = int32(uint32(lb) >> 1)
	le = lc + ld<<2
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(le))))
	hu = 8
	tu = 65535
	tv = (tt<<(uint(hu)%32) | int32(uint32(tt)>>(uint(hu)%32))) & tu
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	tx = (tw<<(uint(hu)%32) | int32(uint32(tw)>>(uint(hu)%32))) & tu
	if tv != tx {
		goto js
	}
	tz = 2
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(le+tz))))
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+tz))))
	hv = B1 - B2
jt:
	B3 = base.B2i32(hv < 0)
	if hv < 0 {
		goto ju
	}
	dd = lc
jv:
	if hv < 0 {
		goto jw
	}
	lf = ld
jx:
	if lf != 0 {
		lb = lf
		lc = dd
		goto jr
	}
	if dd == 25387072 {
		goto g
	}
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	hw = 8
	tB = 65535
	tC = (tA<<(uint(hw)%32) | int32(uint32(tA)>>(uint(hw)%32))) & tB
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	tE = (tD<<(uint(hw)%32) | int32(uint32(tD)>>(uint(hw)%32))) & tB
	if tC != tE {
		goto jy
	}
	tG = 2
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+tG))))
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(dd+tG))))
	tH = B4 - B5
jz:
	if base.B2i32(th != 3)|base.B2i32(tH < 0) != 0 {
		goto g
	}
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	tI = g + 2
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(tI))))
	if B6^14129|(B7^50) == 0 {
		goto jA
	}
	DF = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(tI))))
	if DF^12338|(DG^48) == 0 {
		goto jB
	}
	DL = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	tR = DL ^ 13109
	tS = g + 2
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(tS))))
	if tR|(DM^48) == 0 {
		goto ah
	}
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(tS))))
	if DN^50|tR != 0 {
		goto jq
	}
	goto ah
a4:
	BT = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BT == 20033 {
		goto ai
	}
	BU = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BU == 21582 {
		goto ai
	}
	BV = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BV == 17232 {
		goto ai
	}
	BW = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BW != 21843 {
		goto g
	}
ai:
	BX = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BX == 20033 {
		goto ah
	}
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BY == 21582 {
		goto aZ
	}
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BZ == 17232 {
		goto a1
	}
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if B0 != 21843 {
		goto g
	}
	goto a0
ch:
	k1 = 23
	k2 = 25384464
jC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = int32(uint32(k1) >> 1)
	ti = 3
	tj = k2 + k3*ti
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(tj))))
	r = 8
	aU = 65535
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	BI = base.B2i32((aT<<(uint(r)%32)|int32(uint32(aT)>>(uint(r)%32)))&aU-(aV<<(uint(r)%32)|int32(uint32(aV)>>(uint(r)%32)))&aU < 0)
	if (aT<<(uint(r)%32)|int32(uint32(aT)>>(uint(r)%32)))&aU-(aV<<(uint(r)%32)|int32(uint32(aV)>>(uint(r)%32)))&aU < 0 {
		goto jD
	}
	da = k2
jE:
	if (aT<<(uint(r)%32)|int32(uint32(aT)>>(uint(r)%32)))&aU-(aV<<(uint(r)%32)|int32(uint32(aV)>>(uint(r)%32)))&aU < 0 {
		goto jF
	}
	k4 = k3
jG:
	if k4 != 0 {
		k1 = k4
		k2 = da
		goto jC
	}
	if da == 25384533 {
		goto a4
	}
	BJ = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	BK = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if BJ != BK {
		goto a4
	}
	BL = base.I32_div_s(da-25384464, int32(3))
	tk = *(*int32)(unsafe.Add(a, uint32(BL<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	db = Fn1018(m, tk)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto jH
	}
	if db == 0 {
		aa = db
		goto h
	}
	base.MemoryCopy(m, g, tk, db)
	aa = db
	goto h
jD:
	da = tj + ti
	goto jE
jF:
	k4 = k1 + (k3 ^ -1)
	goto jG
jH:
	aa = 0
	goto h
cj:
	if uint32(tn) < uint32(tp) {
		goto jI
	}
	tq = 1
jJ:
	ht = tq
	goto ck
jI:
	tq = -1
	goto jJ
cl:
	aW = k8 + 4
	goto cm
cn:
	k9 = k5 + (k7 ^ -1)
	goto co
cp:
	aa = 0
	goto h
js:
	if uint32(tv) < uint32(tx) {
		goto jK
	}
	ty = 1
jL:
	hv = ty
	goto jt
jK:
	ty = -1
	goto jL
ju:
	dd = le + 4
	goto jv
jw:
	lf = lb + (ld ^ -1)
	goto jx
jy:
	if uint32(tC) < uint32(tE) {
		goto jM
	}
	tF = 1
jN:
	tH = tF
	goto jz
jM:
	tF = -1
	goto jN
jA:
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch B8 - 2 {
	case 0:
		goto jO
	case 1:
		goto jP
	default:
		goto ae
	}
jQ:
	lj = 16725
	DB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if DB == 26986 {
		d = lj
		goto a
	}
	DC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if DC == 27509 {
		d = lj
		goto a
	}
	DD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if DD == 27001 {
		d = lj
		goto a
	}
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if DE != 31349 {
		goto ae
	}
	d = 23125
	goto a
jR:
	di = 16725
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	lh = c + 2
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	if Di^29283|(Dj^104) == 0 {
		d = di
		goto a
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	tQ = Dk ^ 116
	Dl = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tQ|(Dl^28519) == 0 {
		d = di
		goto a
	}
	Dm = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tQ|(Dm^25450) == 0 {
		d = di
		goto a
	}
	Dn = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	if Dn^30066|(Do^101) == 0 {
		d = di
		goto a
	}
	if de != 0 {
		goto jS
	}
jT:
	Y = 23125
	Dq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	li = c + 2
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	if Dq^30049|(Dr^122) == 0 {
		d = Y
		goto a
	}
	Ds = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	if Ds^24939|(Dt^97) == 0 {
		d = Y
		goto a
	}
	Du = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	if Du^28531|(Dv^103) == 0 {
		d = Y
		goto a
	}
	if de != 0 {
		goto jU
	}
jV:
	Dz = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if Dz^25464|(DA^111) == 0 {
		d = Y
		goto a
	}
	goto ae
jW:
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Dh != 27508 {
		goto jQ
	}
	d = 19796
	goto a
jX:
	C5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if C5^24935|(C6^103) == 0 {
		goto jY
	}
	dg = 19028
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	dh = c + 2
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if C7^25185|(C8^104) == 0 {
		d = dg
		goto a
	}
	C9 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if C9^24944|(Da^113) == 0 {
		d = dg
		goto a
	}
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	tO = Db ^ 104
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tO|(Dc^26483) == 0 {
		d = dg
		goto a
	}
	Dd = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	tP = Dd ^ 24953
	if tO|tP == 0 {
		d = dg
		goto a
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if De^105|tP == 0 {
		d = dg
		goto a
	}
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if Df^26723|(Dg^103) != 0 {
		goto jR
	}
	d = 19796
	goto a
jO:
	tK = 19777
	CR = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if CR == 31080 {
		d = tK
		goto a
	}
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	tL = base.B2i32(CS == 30059) & o
	if tL != 0 {
		goto jZ
	}
j0:
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if CU == 31329 {
		goto j1
	}
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if CV == 25954 {
		goto j2
	}
	hA = 17735
	CW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if CW == 25185 {
		d = hA
		goto a
	}
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if CX == 24939 {
		d = hA
		goto a
	}
	if tL != 0 {
		goto j3
	}
j4:
	CZ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if CZ == 29551 {
		d = hA
		goto a
	}
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if C0 == 31083 {
		goto j5
	}
	tM = 23115
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if C1 == 27499 {
		d = tM
		goto a
	}
	tN = 0
	C2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if base.B2i32(o == tN)|base.B2i32(C2 != 26485) == tN {
		goto j6
	}
j7:
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if C4 != 26484 {
		goto jW
	}
	d = 19028
	goto a
jP:
	hx = 19777
	B9 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hy = c + 2
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if B9^30817|(Ca^109) == 0 {
		d = hx
		goto a
	}
	Cb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if Cb^31080|(Cc^119) == 0 {
		d = hx
		goto a
	}
	Cd = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if Cd^28018|(Ce^105) == 0 {
		d = hx
		goto a
	}
	Cf = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	de = base.B2i32(Cf^28277|(Cg^100) == 0) & o
	if de != 0 {
		goto j8
	}
j9:
	B = 23105
	Ci = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	df = c + 2
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if Ci^25698|(Cj^107) == 0 {
		d = B
		goto a
	}
	Ck = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if Ck^27243|(Cl^106) == 0 {
		d = B
		goto a
	}
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	tJ = Cm ^ 121
	Cn = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tJ|(Cn^29291) == 0 {
		d = B
		goto a
	}
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if Co^27508|(Cp^114) == 0 {
		d = B
		goto a
	}
	Cq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tJ|(Cq^27764) == 0 {
		d = B
		goto a
	}
	Cr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if Cr^29812|(Cs^116) == 0 {
		d = B
		goto a
	}
	if de != 0 {
		goto ka
	}
kb:
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aX = c + 2
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if Cu^24952|(Cv^103) == 0 {
		d = B
		goto a
	}
	v = 17735
	Cw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if Cw^25186|(Cx^108) == 0 {
		d = v
		goto a
	}
	Cy = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if Cy^26722|(Cz^110) == 0 {
		d = v
		goto a
	}
	CA = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if CA^26474|(CB^101) == 0 {
		d = v
		goto a
	}
	lg = 0
	CC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if base.B2i32(o == lg)|base.B2i32(CC^31340|(CD^122) != lg) == lg {
		goto kc
	}
kd:
	CF = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if CF^24943|(CG^118) == 0 {
		d = v
		goto a
	}
	CH = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if CH^30323|(CI^97) == 0 {
		d = v
		goto a
	}
	if de != 0 {
		goto ke
	}
kf:
	CL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hz = c + 2
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if CL^30069|(CM^109) == 0 {
		d = v
		goto a
	}
	CN = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if CN^28024|(CO^102) == 0 {
		d = v
		goto a
	}
	CP = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if CP^28260|(CQ^103) != 0 {
		goto jX
	}
	d = 18251
	goto a
j8:
	Ch = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Ch == 1852666433 {
		d = hx
		goto a
	}
	goto j9
ka:
	Ct = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Ct == 1651009345 {
		d = B
		goto a
	}
	goto kb
kc:
	CE = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if CE == 1919903047 {
		d = v
		goto a
	}
	goto kd
ke:
	CJ = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if CJ == 1919903047 {
		d = v
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if CK == 1769629017 {
		d = v
		goto a
	}
	goto kf
jZ:
	CT = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if CT == 1819441475 {
		d = tK
		goto a
	}
	goto j0
j1:
	d = 23105
	goto a
j2:
	d = 22850
	goto a
j3:
	CY = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if CY == 1769629017 {
		d = hA
		goto a
	}
	goto j4
j5:
	d = 18251
	goto a
j6:
	C3 = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if C3 == 1819441475 {
		d = tM
		goto a
	}
	goto j7
jY:
	d = 17485
	goto a
jS:
	Dp = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Dp == 1752461127 {
		d = di
		goto a
	}
	goto jT
jU:
	Dw = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Dw == 1936877635 {
		d = Y
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Dx == 1684500307 {
		d = Y
		goto a
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Dy == 1869049683 {
		d = Y
		goto a
	}
	goto jV
jB:
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch DH - 2 {
	case 0:
		goto kg
	case 1:
		goto kh
	default:
	}
a5:
	d = 23107
	goto a
kg:
	DK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if DK != 27507 {
		goto a5
	}
	d = 19283
	goto a
kh:
	DI = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if DI^28018|(DJ^99) != 0 {
		goto a5
	}
	d = 19283
	goto a
a3:
	d = 22339
	goto a
jp:
	tU = 20557
	D1 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hB = c + 2
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if D1^24931|(D2^108) == 0 {
		d = tU
		goto a
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	tV = D3 ^ 118
	D4 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tV|(D4^28788) == 0 {
		d = tU
		goto a
	}
	ll = 22352
	D5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if D5^24944|(D6^117) == 0 {
		d = ll
		goto a
	}
	D7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tV|(D7^28531) == 0 {
		d = ll
		goto a
	}
	D8 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if D8^28532|(D9^120) == 0 {
		d = ll
		goto a
	}
	goto a2
jo:
	D0 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if D0 != 26733 {
		goto a2
	}
	d = 18509
	goto a
ki:
	lq = 16725
	FU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if FU == 26986 {
		d = lq
		goto a
	}
	FV = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if FV == 27509 {
		d = lq
		goto a
	}
	FW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if FW == 27001 {
		d = lq
		goto a
	}
	FX = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if FX != 31349 {
		goto af
	}
	d = 23125
	goto a
kj:
	dn = 16725
	FA = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if FA^29283|(FB^104) == 0 {
		d = dn
		goto a
	}
	FC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	lo = c + 2
	FD = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	if FC^28519|(FD^116) == 0 {
		d = dn
		goto a
	}
	FE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	if FE^25450|(FF^116) == 0 {
		d = dn
		goto a
	}
	FG = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	if FG^30066|(FH^101) == 0 {
		d = dn
		goto a
	}
	if dj != 0 {
		goto kk
	}
kl:
	Z = 23125
	FJ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	lp = c + 2
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	if FJ^30049|(FK^122) == 0 {
		d = Z
		goto a
	}
	FL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	if FL^24939|(FM^97) == 0 {
		d = Z
		goto a
	}
	FN = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	if FN^28531|(FO^103) == 0 {
		d = Z
		goto a
	}
	if dj != 0 {
		goto km
	}
kn:
	FS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if FS^25464|(FT^111) == 0 {
		d = Z
		goto a
	}
	goto af
ko:
	Fy = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Fy == 26484 {
		goto kp
	}
	Fz = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Fz != 27508 {
		goto ki
	}
	d = 19796
	goto a
kq:
	dm = 19028
	Fn = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if Fn^25185|(Fo^104) == 0 {
		d = dm
		goto a
	}
	Fp = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aY = c + 2
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if Fp^24944|(Fq^113) == 0 {
		d = dm
		goto a
	}
	Fr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if Fr^26483|(Fs^104) == 0 {
		d = dm
		goto a
	}
	Ft = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t6 = Ft ^ 24953
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if t6|(Fu^104) == 0 {
		d = dm
		goto a
	}
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if Fv^105|t6 == 0 {
		d = dm
		goto a
	}
	Fw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if Fw^26723|(Fx^103) != 0 {
		goto kj
	}
	d = 19796
	goto a
kr:
	Fm = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Fm != 30316 {
		goto ko
	}
	d = 22092
	goto a
ks:
	ln = 21580
	Fb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if Fb^25707|(Fc^114) == 0 {
		d = ln
		goto a
	}
	Fd = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	dl = c + 2
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if Fd^27759|(Fe^116) == 0 {
		d = ln
		goto a
	}
	Ff = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if Ff^26483|(Fg^115) == 0 {
		d = ln
		goto a
	}
	t4 = 22092
	Fh = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if Fh^26988|(Fi^118) == 0 {
		d = t4
		goto a
	}
	Fj = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	t5 = Fj ^ 103
	Fk = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if t5|(Fk^29804) == 0 {
		d = t4
		goto a
	}
	Fl = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if t5|(Fl^24935) != 0 {
		goto kq
	}
	d = 17485
	goto a
kt:
	t2 = 23115
	E7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if E7 == 27499 {
		d = t2
		goto a
	}
	t3 = 0
	E8 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if base.B2i32(o == t3)|base.B2i32(E8 != 26485) == t3 {
		goto ku
	}
kv:
	Fa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Fa != 29804 {
		goto kr
	}
	d = 21580
	goto a
kw:
	w = 17735
	EM = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hF = c + 2
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if EM^25186|(EN^108) == 0 {
		d = w
		goto a
	}
	EO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if EO^26722|(EP^110) == 0 {
		d = w
		goto a
	}
	EQ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if EQ^26474|(ER^101) == 0 {
		d = w
		goto a
	}
	lm = 0
	ES = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if base.B2i32(o == lm)|base.B2i32(ES^31340|(ET^122) != lm) == lm {
		goto kx
	}
ky:
	EV = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t1 = c + 2
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(t1))))
	if EV^24943|(EW^118) == 0 {
		d = w
		goto a
	}
	EX = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(t1))))
	if EX^30323|(EY^97) == 0 {
		d = w
		goto a
	}
	if dj != 0 {
		goto kz
	}
kA:
	E1 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hG = c + 2
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if E1^30069|(E2^109) == 0 {
		d = w
		goto a
	}
	E3 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if E3^28024|(E4^102) == 0 {
		d = w
		goto a
	}
	E5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if E5^28260|(E6^103) != 0 {
		goto ks
	}
	d = 18251
	goto a
jm:
	tY = 19777
	EA = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EA == 31080 {
		d = tY
		goto a
	}
	EB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	tZ = base.B2i32(EB == 30059) & o
	if tZ != 0 {
		goto kB
	}
kC:
	ED = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ED == 31329 {
		goto kD
	}
	EE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EE == 25954 {
		goto kE
	}
	t0 = 17733
	EF = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EF == 29797 {
		d = t0
		goto a
	}
	EG = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EG == 25961 {
		d = t0
		goto a
	}
	hE = 17735
	EH = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EH == 25185 {
		d = hE
		goto a
	}
	EI = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EI == 24939 {
		d = hE
		goto a
	}
	if tZ != 0 {
		goto kF
	}
kG:
	EK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EK == 29551 {
		d = hE
		goto a
	}
	EL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if EL != 31083 {
		goto kt
	}
	d = 18251
	goto a
jn:
	hC = 19777
	Eb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hD = c + 2
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if Eb^30817|(Ec^109) == 0 {
		d = hC
		goto a
	}
	Ed = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if Ed^31080|(Ee^119) == 0 {
		d = hC
		goto a
	}
	Ef = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if Ef^28018|(Eg^105) == 0 {
		d = hC
		goto a
	}
	Eh = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	dj = base.B2i32(Eh^28277|(Ei^100) == 0) & o
	if dj != 0 {
		goto kH
	}
kI:
	C = 23105
	Ek = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	dk = c + 2
	El = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if Ek^25698|(El^107) == 0 {
		d = C
		goto a
	}
	Em = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	En = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if Em^27243|(En^106) == 0 {
		d = C
		goto a
	}
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	tW = Eo ^ 121
	Ep = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tW|(Ep^29291) == 0 {
		d = C
		goto a
	}
	Eq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if Eq^27508|(Er^114) == 0 {
		d = C
		goto a
	}
	Es = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if tW|(Es^27764) == 0 {
		d = C
		goto a
	}
	Et = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if Et^29812|(Eu^116) == 0 {
		d = C
		goto a
	}
	if dj != 0 {
		goto kJ
	}
kK:
	Ew = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	tX = c + 2
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(tX))))
	if Ew^24952|(Ex^103) == 0 {
		d = C
		goto a
	}
	Ey = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(tX))))
	if Ey^29302|(Ez^111) != 0 {
		goto kw
	}
	d = 17733
	goto a
kH:
	Ej = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Ej == 1852666433 {
		d = hC
		goto a
	}
	goto kI
kJ:
	Ev = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Ev == 1651009345 {
		d = C
		goto a
	}
	goto kK
kB:
	EC = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if EC == 1819441475 {
		d = tY
		goto a
	}
	goto kC
kD:
	d = 23105
	goto a
kE:
	d = 22850
	goto a
kF:
	EJ = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if EJ == 1769629017 {
		d = hE
		goto a
	}
	goto kG
kx:
	EU = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if EU == 1919903047 {
		d = w
		goto a
	}
	goto ky
kz:
	EZ = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if EZ == 1919903047 {
		d = w
		goto a
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if E0 == 1769629017 {
		d = w
		goto a
	}
	goto kA
ku:
	E9 = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if E9 == 1819441475 {
		d = t2
		goto a
	}
	goto kv
kp:
	d = 19028
	goto a
kk:
	FI = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if FI == 1752461127 {
		d = dn
		goto a
	}
	goto kl
km:
	FP = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if FP == 1936877635 {
		d = Z
		goto a
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if FQ == 1684500307 {
		d = Z
		goto a
	}
	FR = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if FR == 1869049683 {
		d = Z
		goto a
	}
	goto kn
ji:
	d = 21064
	goto a
jj:
	d = 19277
	goto a
jf:
	GB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if base.B2i32(o == 0)|base.B2i32(GB != 30059) != 0 {
		goto E
	}
	GC = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if GC != 1650553409 {
		goto E
	}
	d = 20809
	goto a
jg:
	n = 20809
	Gb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hJ = c + 2
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if Gb^25441|(Gc^109) == 0 {
		d = n
		goto a
	}
	Gd = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if Gd^26977|(Ge^105) == 0 {
		d = n
		goto a
	}
	Gf = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if Gf^27489|(Gg^107) == 0 {
		d = n
		goto a
	}
	lr = 0
	Gh = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if base.B2i32(o == lr)|base.B2i32(Gh^29281|(Gi^99) != lr) == lr {
		goto kL
	}
kM:
	Gk = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aZ = c + 2
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if Gk^31073|(Gl^112) == 0 {
		d = n
		goto a
	}
	Gm = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if Gm^27234|(Gn^109) == 0 {
		d = n
		goto a
	}
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	t7 = Go ^ 98
	Gp = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if t7|(Gp^27491) == 0 {
		d = n
		goto a
	}
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	ls = Gq ^ 100
	Gr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ls|(Gr^29035) == 0 {
		d = n
		goto a
	}
	Gs = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ls|(Gs^26989) == 0 {
		d = n
		goto a
	}
	Gt = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t8 = Gt ^ 25715
	if t7|t8 == 0 {
		d = n
		goto a
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if Gu^102|t8 == 0 {
		d = n
		goto a
	}
	Gv = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if Gv^31091|(Gw^114) == 0 {
		d = n
		goto a
	}
	Gx = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if base.B2i32(o == 0)|(ls|(Gx^28277)) != 0 {
		goto E
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Gy == 1920229704 {
		d = n
		goto a
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Gz == 1668446547 {
		d = n
		goto a
	}
	GA = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if GA == 2020963160 {
		d = n
		goto a
	}
	goto E
kL:
	Gj = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if Gj == 1920229704 {
		d = n
		goto a
	}
	goto kM
cq:
	y = t9
	ab = 0
kN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = ab * 9
	GD = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = do + GD
	s = a0 + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	switch h - 5 {
	case 0:
		goto kO
	case 1:
		goto kP
	case 2:
		goto kQ
	case 3:
		goto kR
	default:
	}
F:
	a5 = ab + 1
G:
	u4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(a5) < uint32(u4) {
		y = u4
		ab = a5
		goto kN
	}
	goto cr
kR:
	mp = 0
	if h == mp {
		mt = mp
		goto a6
	}
	mq = s
	mr = 8487659
	uX = h
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(mq))))
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if uY == uZ {
		goto kT
	}
	mt = uY - uZ
a6:
	if mt != 0 {
		goto F
	}
	u1 = 9
	if uint32(do+u1) < uint32(y*u1) {
		goto kU
	}
	u3 = y
kV:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u3 - 1
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = 8469896
	*(*int32)(unsafe.Add(a, uint32(f)+264)) = 7
	Hy = *(*int64)(unsafe.Add(a, uint32(f)+264))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Hy
	m.StepsLeft = b - 1
	GP = Fn2194(m, l1, f+8)
	a = m.M
	b = m.StepsLeft
	if GP == 0 {
		mw = f
		goto H
	}
	a5 = ab
	goto G
kW:
	mi = 0
	if h == mi {
		mm = mi
		goto a7
	}
	mj = s
	mk = 8533243
	uQ = h
kX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(mj))))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	if uR == uS {
		goto kY
	}
	mm = uR - uS
a7:
	if mm != 0 {
		goto F
	}
	uU = 9
	if uint32(do+uU) < uint32(y*uU) {
		goto kZ
	}
	uW = y
k0:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = uW - 1
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 8574469
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 7
	Hw = *(*int64)(unsafe.Add(a, uint32(f)+252))
	*(*int64)(unsafe.Add(a, uint32(f))) = Hw
	m.StepsLeft = b - 1
	GM = Fn2194(m, l1, f)
	a = m.M
	b = m.StepsLeft
	if GM != 0 {
		a5 = ab
		goto G
	}
	mw = f
	goto H
e:
	uN = 9
	if uint32(do+uN) < uint32(y*uN) {
		goto k1
	}
	uP = y
k2:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = uP - 1
	a5 = ab
	goto G
kO:
	lZ = 0
	if h == lZ {
		l5 = lZ
		goto a8
	}
	l2 = s
	l3 = 8537279
	uB = h
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if uC == uD {
		goto k4
	}
	l5 = uC - uD
a8:
	if l5 == 0 {
		goto e
	}
	l6 = 0
	if h == l6 {
		ma = l6
		goto a9
	}
	l7 = s
	l8 = 8468988
	uF = h
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	if uG == uH {
		goto k6
	}
	ma = uG - uH
a9:
	if ma == 0 {
		goto e
	}
	mb = 0
	if h == mb {
		mf = mb
		goto ba
	}
	mc = s
	md = 8496178
	uJ = h
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	if uK == uL {
		goto k8
	}
	mf = uK - uL
ba:
	if mf != 0 {
		goto F
	}
	goto e
kP:
	lI = 0
	if h == lI {
		lM = lI
		goto bb
	}
	lJ = s
	lK = 8482831
	um = h
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	if un == uo {
		goto la
	}
	lM = un - uo
bb:
	if lM == 0 {
		goto e
	}
	lN = 0
	if h == lN {
		lR = lN
		goto bc
	}
	lO = s
	lP = 8477479
	uq = h
lb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	us = int32(*(*uint8)(unsafe.Add(a, uint32(lP))))
	if ur == us {
		goto lc
	}
	lR = ur - us
bc:
	if lR == 0 {
		goto e
	}
	lS = 0
	if h == lS {
		lW = lS
		goto bd
	}
	lT = s
	lU = 8523593
	uu = h
ld:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(lT))))
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(lU))))
	if uv == uw {
		goto le
	}
	lW = uv - uw
bd:
	if lW != 0 {
		goto kW
	}
	uy = 9
	if uint32(do+uy) < uint32(y*uy) {
		goto lf
	}
	uA = y
lg:
	GG = 22593
	*(*uint16)(unsafe.Add(a, uint32(l1)+15)) = uint16(GG)
	GH = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(GH)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = uA - 1
	a5 = ab
	goto G
kQ:
	lt = 0
	if h == lt {
		lx = lt
		goto be
	}
	lu = s
	lv = 8537233
	ua = h
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	if ub == uc {
		goto li
	}
	lx = ub - uc
be:
	if lx == 0 {
		goto e
	}
	ly = 0
	if h == ly {
		lC = ly
		goto bf
	}
	lz = s
	lA = 8537426
	ue = h
lj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	if uf == ug {
		goto lk
	}
	lC = uf - ug
bf:
	if lC == 0 {
		goto e
	}
	lD = 0
	if h == lD {
		lH = lD
		goto bg
	}
	lE = s
	lF = 8483741
	ui = h
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(lF))))
	if uj == uk {
		goto lm
	}
	lH = uj - uk
bg:
	if lH == 0 {
		goto e
	}
	goto F
li:
	lw = 1
	ud = ua - lw
	if ud != 0 {
		lu = lu + lw
		lv = lv + lw
		ua = ud
		goto lh
	}
	lx = lt
	goto be
lk:
	lB = 1
	uh = ue - lB
	if uh != 0 {
		lz = lz + lB
		lA = lA + lB
		ue = uh
		goto lj
	}
	lC = ly
	goto bf
lm:
	lG = 1
	ul = ui - lG
	if ul != 0 {
		lE = lE + lG
		lF = lF + lG
		ui = ul
		goto ll
	}
	lH = lD
	goto bg
la:
	lL = 1
	up = um - lL
	if up != 0 {
		lJ = lJ + lL
		lK = lK + lL
		um = up
		goto k9
	}
	lM = lI
	goto bb
lc:
	lQ = 1
	ut = uq - lQ
	if ut != 0 {
		lO = lO + lQ
		lP = lP + lQ
		uq = ut
		goto lb
	}
	lR = lN
	goto bc
le:
	lV = 1
	ux = uu - lV
	if ux != 0 {
		lT = lT + lV
		lU = lU + lV
		uu = ux
		goto ld
	}
	lW = lS
	goto bd
lf:
	a1 = a0 + 9
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = 9
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(a1-lX))) = uint8(GE)
	Ht = *(*int64)(unsafe.Add(a, uint32(a1+1)))
	*(*int64)(unsafe.Add(a, uint32(a1-8))) = Ht
	uz = a1 + lX
	GF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(uz) < uint32(GF+lY*lX) {
		a1 = uz
		goto ln
	}
	if lY == 0 {
		goto d
	}
	uA = lY
	goto lg
k4:
	l4 = 1
	uE = uB - l4
	if uE != 0 {
		l2 = l2 + l4
		l3 = l3 + l4
		uB = uE
		goto k3
	}
	l5 = lZ
	goto a8
k6:
	l9 = 1
	uI = uF - l9
	if uI != 0 {
		l7 = l7 + l9
		l8 = l8 + l9
		uF = uI
		goto k5
	}
	ma = l6
	goto a9
k8:
	me = 1
	uM = uJ - me
	if uM != 0 {
		mc = mc + me
		md = md + me
		uJ = uM
		goto k7
	}
	mf = mb
	goto ba
k1:
	a2 = a0 + 9
lo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = 9
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint8)(unsafe.Add(a, uint32(a2-mg))) = uint8(GI)
	Hu = *(*int64)(unsafe.Add(a, uint32(a2+1)))
	*(*int64)(unsafe.Add(a, uint32(a2-8))) = Hu
	uO = a2 + mg
	GJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	mh = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(uO) < uint32(GJ+mh*mg) {
		a2 = uO
		goto lo
	}
	if mh == 0 {
		goto d
	}
	uP = mh
	goto k2
kY:
	ml = 1
	uT = uQ - ml
	if uT != 0 {
		mj = mj + ml
		mk = mk + ml
		uQ = uT
		goto kX
	}
	mm = mi
	goto a7
kZ:
	a3 = a0 + 9
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = 9
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a3-mn))) = uint8(GK)
	Hv = *(*int64)(unsafe.Add(a, uint32(a3+1)))
	*(*int64)(unsafe.Add(a, uint32(a3-8))) = Hv
	uV = a3 + mn
	GL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	mo = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(uV) < uint32(GL+mo*mn) {
		a3 = uV
		goto lp
	}
	if mo == 0 {
		goto d
	}
	uW = mo
	goto k0
kT:
	ms = 1
	u0 = uX - ms
	if u0 != 0 {
		mq = mq + ms
		mr = mr + ms
		uX = u0
		goto kS
	}
	mt = mp
	goto a6
kU:
	a4 = a0 + 9
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = 9
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(a4-mu))) = uint8(GN)
	Hx = *(*int64)(unsafe.Add(a, uint32(a4+1)))
	*(*int64)(unsafe.Add(a, uint32(a4-8))) = Hx
	u2 = a4 + mu
	GO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(u2) < uint32(GO+mv*mu) {
		a4 = u2
		goto lq
	}
	if mv == 0 {
		goto d
	}
	u3 = mv
	goto kV
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, c, e, b, i, f, j, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(d, uint32(c)+12)) = l2
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = a - 1
	b = Fn1061(m, e)
	d = m.M
	a = m.StepsLeft
	if b == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint32(b-4))))
	f = 0
	if base.B2i32(i&3 == f)|base.B2i32(e == f) != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), e)
a:
	if b != 0 {
		goto b
	}
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	*(*int32)(unsafe.Add(d, uint32(c)+8)) = b
	m.StepsLeft = a - 1
	j = Fn2607(m, l0, l1, c+12, c+8)
	d = m.M
	a = m.StepsLeft
	if j == 0 {
		m.StepsLeft = a - 1
		Fn1062(m, b)
		d = m.M
		a = m.StepsLeft
		goto c
	}
	base.MemoryFill(m, b, int32(0), int32(4096))
	g = b
	goto d
}
func Fn4286(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gU, c, v, t, cO, gV, gW, gX, cP, cQ, cR, cS, cT, cU, cV, gY int32
	var cW, cX, cY, w, x, gZ, g0, D, g1, g2, cZ, g3, c0, j, h, c1 int32
	var E, g4, g5, F, aq, ar, as, g6, g7, at, d, g8, au, av, g9, c2 int32
	var ha, G, aw, hb, hc, hd, ax, he, hf, hg, hh, hi, hj, c3, H, hk int32
	var hl, I, ay, az, aA, hm, hn, aB, o, c4, ho, c5, hp, c6, c7, aC int32
	var aD, c8, hq, hr, aE, hs, c9, aF, da, ht, db, aG, hu, dc, dd, hv int32
	var de, aH, hw, aI, hx, hy, hz, hA, J, aJ, hB, hC, aK, hD, df, dg int32
	var hE, hF, dh, aL, di, hG, hH, dj, dk, aM, aN, dl, hI, hJ, aO, aP int32
	var dm, hK, hL, dn, do, aQ, aR, dp, hM, hN, aS, hO, hP, dq, dr, hQ int32
	var hR, hS, hT, ds, hU, hV, dt, du, dv, dw, aT, dx, hW, hX, dy, dz int32
	var aU, aV, dA, hY, hZ, aW, aX, dB, h0, h1, dC, dD, aY, aZ, dE, h2 int32
	var h3, a0, dF, a1, dG, h4, h5, dH, dI, a2, a3, dJ, h6, h7, a4, a5 int32
	var a6, h8, h9, dK, ia, ib, dL, dM, dN, a7, dO, ic, id, dP, dQ, a8 int32
	var a9, dR, ie, ig, ba, ih, dS, bb, dT, ii, ij, dU, dV, bc, bd, dW int32
	var ik, il, be, im, in, io, ip, iq, ir, is, dX, it, dY, iu, iv, dZ int32
	var d0, d1, K, bf, iw, d2, ix, d3, d4, d5, d6, iy, iz, iA, d7, iB int32
	var d8, L, iC, iD, N, bg, bh, bi, iE, iF, bj, p, O, d9, bk, ea int32
	var iG, eb, iH, ec, ed, bl, bm, ee, iI, iJ, bn, iK, ef, bo, eg, iL int32
	var eh, bp, iM, ei, iN, ej, P, iO, iP, Q, bq, br, bs, iQ, iR, bt int32
	var n, ek, iS, iT, iU, el, iV, iW, iX, em, iY, iZ, i0, en, i1, i2 int32
	var i3, eo, i4, i5, ep, eq, er, i6, es, et, eu, R, i7, i8, S, bu int32
	var bv, bw, i9, ja, bx, f, jb, by, bz, jc, ev, ew, jd, bA, ex, je int32
	var jf, jg, ey, ez, bB, bC, eA, jh, ji, bD, jj, T, jk, U, bE, jl int32
	var jm, eB, jn, eC, eD, eE, eF, jo, jp, jq, jr, js, jt, y, V, eG int32
	var ju, jv, jw, jx, jy, jz, eH, eI, eJ, jA, bF, jB, jC, jD, eK, jE int32
	var jF, jG, jH, bG, eL, jI, jJ, jK, jL, eM, eN, bH, bI, eO, jM, jN int32
	var bJ, jO, jP, jQ, jR, eP, jS, jT, eQ, eR, eS, jU, eT, jV, jW, jX int32
	var eU, jY, jZ, j0, eV, eW, W, j1, j2, X, bK, bL, bM, j3, j4, bN int32
	var g, j5, bO, bP, j6, eX, eY, j7, bQ, eZ, j8, j9, ka, e0, e1, bR int32
	var bS, e2, kb, kc, bT, kd, bU, Y, bV, ke, e3, kf, kg, kh, ki, z int32
	var A, e4, kj, kk, kl, km, kn, ko, e5, e6, e7, kp, Z, kq, kr, e8 int32
	var e9, ks, kt, ku, kv, fa, kw, kx, ky, kz, kA, fb, bW, fc, kB, kC int32
	var kD, kE, fd, fe, bX, bY, ff, kF, kG, bZ, kH, kI, kJ, kK, fg, kL int32
	var kM, fh, fi, fj, kN, kO, aa, b0, kP, kQ, fk, kR, fl, fm, fn, fo int32
	var kS, kT, kU, kV, fp, kW, fq, kX, fr, ab, kY, kZ, ac, b1, b2, b3 int32
	var k0, k1, b4, e, k2, b5, b6, k3, fs, b7, b8, b9, ft, k4, k5, fu int32
	var fv, ca, cb, fw, k6, k7, cc, k8, i, k, B, fx, k9, la, lb, u int32
	var C, lc, fy, ld, le, fz, lf, lg, lh, cd, fA, fB, li, lj, lk, fC int32
	var ll, fD, lm, ln, lo, lp, fE, lq, fF, lr, ls, fG, fH, fI, fJ, lt int32
	var fK, lu, fL, lv, lw, fM, fN, fO, lx, fP, ad, ly, fQ, lz, fR, fS int32
	var lA, ae, lB, lC, af, ce, cf, cg, lD, lE, ch, l, lF, lG, fT, fU int32
	var ag, ah, lH, lI, fV, fW, fX, lJ, lK, fY, fZ, f0, f1, ci, f2, cj int32
	var ck, lL, cl, cm, f3, lM, lN, f4, f5, cn, co, f6, lO, lP, cp, f7 int32
	var ai, lQ, lR, aj, cq, cr, cs, lS, lT, ct, s, lU, cu, cv, lV, f8 int32
	var f9, ak, lW, lX, al, cw, cx, cy, lY, lZ, cz, q, ga, cA, cB, cC int32
	var cD, gb, l2, l3, l4, l5, gc, gd, cE, cF, ge, l6, l7, cG, l8, am int32
	var an, ao, l9, gf, ma, mb, mc, md, gg, me, mf, gh, gi, gj, mg, mh int32
	var gk, mi, gl, gm, mj, mk, gn, ml, cH, gp, mm, mn, mo, gq, gr, cI int32
	var cJ, gs, mp, mq, cK, cL, mr, ap, cM, ms, mt, gt, mu, gu, gv, gw int32
	var gx, mv, mw, mx, my, mz, mA, gy, mB, mC, gz, gA, gB, mD, gC, mE int32
	var mF, mG, gD, mH, mI, r, cN, mJ int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	gU = m.G0
	c = gU - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v < t {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cU = t + 1
R:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cU
	j = l1 + 36
	h = cV
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c1
	E = *(*int32)(unsafe.Add(a, uint32(c1)))
	g4 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(g4) <= 11 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ar = (0-aq)&7 + aq
	as = ar + 12
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(g6) < uint32(as))|base.B2i32(uint32(as) < uint32(aq)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	if ar != 0 {
		d = ar
		goto T
	}
o:
	m.StepsLeft = b - 1
	g7 = Fn2611(m, E, 12)
	a = m.M
	b = m.StepsLeft
	at = g7
U:
	if at == 0 {
		goto V
	}
	d = at
T:
	g8 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	au = *(*int32)(unsafe.Add(a, uint32(c+48)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av < au {
		goto W
	}
	c2 = 0
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ha == 93 {
		goto Y
	}
	de = 0
	aH = int32(*(*int8)(unsafe.Add(a, uint32(l1)+40)))
	if de <= aH {
		goto Z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ej)))
	iO = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if uint32(iO) <= 15 {
		goto aa
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	br = (0-bq)&7 + bq
	bs = br + 16
	iQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if base.B2i32(uint32(iQ) < uint32(bs))|base.B2i32(uint32(bs) < uint32(bq)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bs
	if br != 0 {
		n = br
		goto ab
	}
p:
	m.StepsLeft = b - 1
	iR = Fn2611(m, P, 16)
	a = m.M
	b = m.StepsLeft
	bt = iR
ac:
	if bt == 0 {
		goto e
	}
	n = bt
ab:
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 4
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	m.StepsLeft = b - 1
	Fn4294(m, c+8, l1, c+24, d, n, c+16)
	a = m.M
	b = m.StepsLeft
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if iS == 1 {
		goto ad
	}
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	switch iU - 38 {
	case 0:
		goto ae
	default:
	case 7:
		goto af
	}
f:
	gR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = kX
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fr
	ab = *(*int32)(unsafe.Add(a, uint32(fr)))
	kY = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if uint32(kY) <= 11 {
		goto ag
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b2 = (0-b1)&7 + b1
	b3 = b2 + 12
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if base.B2i32(uint32(k0) < uint32(b3))|base.B2i32(uint32(b3) < uint32(b1)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b3
	if b2 != 0 {
		e = b2
		goto ah
	}
q:
	m.StepsLeft = b - 1
	k1 = Fn2611(m, ab, 12)
	a = m.M
	b = m.StepsLeft
	b4 = k1
ai:
	if b4 == 0 {
		goto aj
	}
	e = b4
ah:
	k2 = *(*int32)(unsafe.Add(a, uint32(c+60)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 < b5 {
		goto ak
	}
	fs = 0
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	switch fq {
	case 0, 4:
		b7 = 0
		goto r
	case 1, 2, 3:
		goto am
	default:
	}
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
s:
	x = l1 + 36
	if cY != 94 {
		j = x
		h = 0
		goto d
	}
	if w < t {
		goto an
	}
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(g3)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t + c0
	j = x
	h = c0
	goto d
ao:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(gY+v))))
	cX = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cX
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cW
	cY = cW
	w = cX
	goto s
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	gV = base.B2i32(uint32(cO) <= uint32(c))
	if uint32(cO) <= uint32(c) {
		goto ao
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gW == 1 {
		goto ap
	}
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cP
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cR = -1
	if 65535 < uint32(cQ) {
		goto aq
	}
	cS = cR
ar:
	if cQ == 2097152 {
		goto as
	}
	cT = cS
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cT + v
	cU = t
	goto R
ap:
	gX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cY = gX
	w = v
	goto s
aq:
	cS = -2
	goto ar
as:
	cT = cR
	goto at
an:
	if gV != 0 {
		g1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+w))))
		cZ = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = w + cZ
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g2
		j = x
		h = cZ
		goto d
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gZ != 0 {
		j = x
		h = 1
		goto d
	}
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(g0)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w - D
	j = x
	h = D
	goto d
V:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	g5 = Fn2612(m, E, 12)
	a = m.M
	b = m.StepsLeft
	at = g5
	goto U
W:
	m.StepsLeft = b - 1
	g9 = Fn4037(m, g8, au)
	a = m.M
	b = m.StepsLeft
	c2 = g9
	goto X
e:
	mI = m.G0
	r = mI - 1056
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8402548
	cN = r + 32
	m.StepsLeft = b - 1
	Fn3720(m, cN, 8452071, r+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	mJ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, mJ, 8631474, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = cN
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
Y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if G < aw {
		goto au
	}
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hg)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aw + 1
i:
	hh = int32(*(*int8)(unsafe.Add(a, uint32(l1)+40)))
	if hh < 0 {
		goto av
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c3)))
	hk = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(hk) <= 15 {
		goto aw
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)+4))
	az = (0-ay)&7 + ay
	aA = az + 16
	hm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(hm) < uint32(aA))|base.B2i32(uint32(aA) < uint32(ay)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aA
	if az != 0 {
		o = az
		goto ax
	}
t:
	m.StepsLeft = b - 1
	hn = Fn2611(m, H, 16)
	a = m.M
	b = m.StepsLeft
	aB = hn
ay:
	if aB == 0 {
		goto e
	}
	o = aB
ax:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = 25409020
	ho = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ho == c4 {
		goto az
	}
	aF = h
aA:
	if aF&21 != 4 {
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < da {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aF | 16
u:
	dd = o
aD:
	hv = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dd
	goto a
au:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(hb)) {
		he = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+G))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = G + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = hf
		goto i
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if hc != 0 {
		goto i
	}
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = G - ax
	goto i
av:
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	hj = Fn4154(m, hi, h)
	a = m.M
	b = m.StepsLeft
	dd = hj
	goto aD
aw:
	m.StepsLeft = b - 1
	hl = Fn2612(m, H, 16)
	a = m.M
	b = m.StepsLeft
	aB = hl
	goto ay
az:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < c5 {
		goto aE
	}
	c6 = 1
	c7 = c5<<(uint(c6)%32) | c6
	m.StepsLeft = b - 1
	aC = Fn4037(m, c3, c7)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aD {
		goto aF
	}
	aE = aD
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE + 1
	*(*int64)(unsafe.Add(a, uint32(aC+aE<<3))) = 4785070309113856
aH:
	hs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c9 = hs ^ 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c9
	aF = c9
	goto aA
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(hp))) = 4785070309113856
	goto aH
aF:
	c8 = aD << 3
	if c8 != 0 {
		goto aI
	}
aJ:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = hr
	goto aG
aI:
	hq = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aC, hq, c8)
	goto aJ
aB:
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	db = da
	aG = ht
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(hu) < 65536 {
		goto u
	}
	dc = db - 1
	if dc != 0 {
		db = dc
		aG = aG + 8
		goto aK
	}
	goto aC
Z:
	if aH&16 == 0 {
		goto aL
	}
aM:
	aI = aH & 1
aN:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if hx != 1 {
		goto b
	}
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4293(m, l1, d, hy, aI, c+48, c+8)
	a = m.M
	b = m.StepsLeft
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if hz != 0 {
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(j)))
	if hA == 45 {
		goto aP
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ih != 0 {
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb < dT {
		goto aQ
	}
	gL = base.I64_extend_i32_u(dS)
	ij = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dU = 1
	dV = dT<<(uint(dU)%32) | dU
	m.StepsLeft = b - 1
	bc = Fn11164(m, ij, dV, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bd {
		goto aR
	}
	be = bd
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = be + 1
	*(*int64)(unsafe.Add(a, uint32(bc+be<<3))) = gL<<32 | gL
c:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if in != 1 {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if io != 93 {
		goto aO
	}
b:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ip == 1 {
		goto aT
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ir == 0 {
		goto aU
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if K < bf {
		goto aV
	}
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(iA)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bf + 1
v:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d8)))
	iC = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(iC) <= 15 {
		goto aW
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bh = (0-bg)&7 + bg
	bi = bh + 16
	iE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(iE) < uint32(bi))|base.B2i32(uint32(bi) < uint32(bg)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bi
	if bh != 0 {
		p = bh
		goto aX
	}
w:
	m.StepsLeft = b - 1
	iF = Fn2611(m, L, 16)
	a = m.M
	b = m.StepsLeft
	bj = iF
aY:
	if bj == 0 {
		goto e
	}
	p = bj
aX:
	if d7&1 != 0 {
		goto aZ
	}
	O = h | 4
a0:
	if iB&1 != 0 {
		goto a1
	}
	d9 = O | 8
a2:
	if d7&144 != 0 {
		goto a3
	}
	bk = d9
a4:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bk
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p))) = 25409020
	iG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iG == ea {
		goto a5
	}
	bo = bk
a6:
	if bo&21 != 4 {
		goto x
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < eg {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bo | 16
x:
	iN = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(iN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
aL:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if hw&1 == 0 {
		aI = de
		goto aN
	}
	goto aM
a9:
	im = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(im)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aJ + 1
	goto b
aP:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aJ <= J {
		goto a9
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(hB) {
		goto ba
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(hD+J))))
	dg = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = J + dg
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = df
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if hE != dg {
		goto b
	}
	if df == 93 {
		goto bb
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4293(m, l1, d, hO, aI, c+32, c+72)
	a = m.M
	b = m.StepsLeft
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if hP != 0 {
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if dq|dr&1 != 0 {
		goto bc
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(a6) < uint32(a5) {
		goto bd
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a7 < dO {
		goto be
	}
	id = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dP = 1
	dQ = dO<<(uint(dP)%32) | dP
	m.StepsLeft = b - 1
	a8 = Fn11164(m, id, dQ, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < a9 {
		goto bf
	}
	ba = a9
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba + 1
	*(*int64)(unsafe.Add(a, uint32(a8+ba<<3))) = base.I64_extend_i32_u(a5) | base.I64_extend_i32_u(a6)<<32
	goto c
ba:
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hC)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = J - aK
	goto b
bb:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hF != 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL < di {
		goto bh
	}
	gF = base.I64_extend_i32_u(dh)
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = 1
	dk = di<<(uint(dj)%32) | dj
	m.StepsLeft = b - 1
	aM = Fn11164(m, hH, dk, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aN {
		goto bi
	}
	aO = aN
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO + 1
	*(*int64)(unsafe.Add(a, uint32(aM+aO<<3))) = gF<<32 | gF
y:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aP < dm {
		goto bk
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = 1
	do = dm<<(uint(dn)%32) | dn
	m.StepsLeft = b - 1
	aQ = Fn11164(m, hL, do, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aR {
		goto bl
	}
	aS = aR
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS + 1
	*(*int64)(unsafe.Add(a, uint32(aQ+aS<<3))) = 193273528365
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL + 1
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	gE = base.I64_extend_i32_u(dh)
	*(*int64)(unsafe.Add(a, uint32(hG+aL<<3))) = gE<<32 | gE
	goto y
bi:
	dl = aN << 3
	if dl != 0 {
		goto bn
	}
bo:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = hJ
	goto bj
bn:
	hI = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aM, hI, dl)
	goto bo
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP + 1
	hK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(hK+aP<<3))) = 193273528365
	goto b
bl:
	dp = aR << 3
	if dp != 0 {
		goto bp
	}
bq:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = hN
	goto bm
bp:
	hM = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aQ, hM, dp)
	goto bq
bc:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if hQ&144 == 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(hS)
	hT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hT)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = hV
	dt = -1
	if 65535 < uint32(ds) {
		goto bt
	}
	du = dt
bu:
	if ds == 2097152 {
		goto bv
	}
	dv = du
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hU + dv
	goto b
bx:
	if dq != 0 {
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aT < dx {
		goto by
	}
	gH = base.I64_extend_i32_u(dw)
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = 1
	dz = dx<<(uint(dy)%32) | dy
	m.StepsLeft = b - 1
	aU = Fn11164(m, hX, dz, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aV {
		goto bz
	}
	aW = aV
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + 1
	*(*int64)(unsafe.Add(a, uint32(aU+aW<<3))) = gH<<32 | gH
z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX < dB {
		goto bB
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = 1
	dD = dB<<(uint(dC)%32) | dC
	m.StepsLeft = b - 1
	aY = Fn11164(m, h1, dD, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aZ {
		goto bC
	}
	a0 = aZ
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0 + 1
	*(*int64)(unsafe.Add(a, uint32(aY+a0<<3))) = 193273528365
bE:
	if dr&1 != 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 < dG {
		goto bF
	}
	gJ = base.I64_extend_i32_u(dF)
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = 1
	dI = dG<<(uint(dH)%32) | dH
	m.StepsLeft = b - 1
	a2 = Fn11164(m, h5, dI, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < a3 {
		goto bG
	}
	a4 = a3
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4 + 1
	*(*int64)(unsafe.Add(a, uint32(a2+a4<<3))) = gJ<<32 | gJ
	goto c
br:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if hR&1 == 0 {
		goto bx
	}
	goto bs
bt:
	du = -2
	goto bu
bv:
	dv = dt
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT + 1
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	gG = base.I64_extend_i32_u(dw)
	*(*int64)(unsafe.Add(a, uint32(hW+aT<<3))) = gG<<32 | gG
	goto z
bz:
	dA = aV << 3
	if dA != 0 {
		goto bI
	}
bJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = hZ
	goto bA
bI:
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aU, hY, dA)
	goto bJ
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h0+aX<<3))) = 193273528365
	goto bE
bC:
	dE = aZ << 3
	if dE != 0 {
		goto bK
	}
bL:
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = h3
	goto bD
bK:
	h2 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aY, h2, dE)
	goto bL
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1 + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	gI = base.I64_extend_i32_u(dF)
	*(*int64)(unsafe.Add(a, uint32(h4+a1<<3))) = gI<<32 | gI
	goto c
bG:
	dJ = a3 << 3
	if dJ != 0 {
		goto bM
	}
bN:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = h7
	goto bH
bM:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, a2, h6, dJ)
	goto bN
bd:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(h8)
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(h9)
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ib
	dL = -1
	if 65535 < uint32(dK) {
		goto bO
	}
	dM = dL
bP:
	if dK == 2097152 {
		goto bQ
	}
	dN = dM
bR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ia + dN
	goto b
bO:
	dM = -2
	goto bP
bQ:
	dN = dL
	goto bR
be:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7 + 1
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ic+a7<<3))) = base.I64_extend_i32_u(a5) | base.I64_extend_i32_u(a6)<<32
	goto c
bf:
	dR = a9 << 3
	if dR != 0 {
		goto bS
	}
bT:
	ig = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = ig
	goto bg
bS:
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, a8, ie, dR)
	goto bT
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	ii = *(*int32)(unsafe.Add(a, uint32(d)))
	gK = base.I64_extend_i32_u(dS)
	*(*int64)(unsafe.Add(a, uint32(ii+bb<<3))) = gK<<32 | gK
	goto c
aR:
	dW = bd << 3
	if dW != 0 {
		goto bU
	}
bV:
	il = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = il
	goto aS
bU:
	ik = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bc, ik, dW)
	goto bV
aT:
	iq = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(iq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(is)
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dX)
	it = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(it)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = iv
	dZ = -1
	if 65535 < uint32(dY) {
		goto bW
	}
	d0 = dZ
bX:
	if dY == 2097152 {
		goto bY
	}
	d1 = d0
bZ:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = iu + d1
	goto a
bW:
	d0 = -2
	goto bX
bY:
	d1 = dZ
	goto bZ
aV:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(iw)) {
		iy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy+K))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = K + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = iz
		goto v
	}
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d2
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(d2)
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ix)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bf
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	d4 = -1
	if 65535 < uint32(d3) {
		goto b0
	}
	d5 = d4
b1:
	if d3 == 2097152 {
		goto b2
	}
	d6 = d5
b3:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d6 + K
	goto v
b0:
	d5 = -2
	goto b1
b2:
	d6 = d4
	goto b3
aW:
	m.StepsLeft = b - 1
	iD = Fn2612(m, L, 16)
	a = m.M
	b = m.StepsLeft
	bj = iD
	goto aY
aZ:
	O = h
	goto a0
a1:
	d9 = O
	goto a2
a3:
	bk = O
	goto a4
a5:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < eb {
		goto b4
	}
	ec = 1
	ed = eb<<(uint(ec)%32) | ec
	m.StepsLeft = b - 1
	bl = Fn4037(m, d8, ed)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bm {
		goto b5
	}
	bn = bm
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bn + 1
	*(*int64)(unsafe.Add(a, uint32(bl+bn<<3))) = 4785070309113856
b7:
	iK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ef = iK ^ 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ef
	bo = ef
	goto a6
b4:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	iH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(iH))) = 4785070309113856
	goto b7
b5:
	ee = bm << 3
	if ee != 0 {
		goto b8
	}
b9:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = iJ
	goto b6
b8:
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bl, iI, ee)
	goto b9
a7:
	iL = *(*int32)(unsafe.Add(a, uint32(d)))
	eh = eg
	bp = iL
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(iM) < 65536 {
		goto x
	}
	ei = eh - 1
	if ei != 0 {
		eh = ei
		bp = bp + 8
		goto ca
	}
	goto a8
aa:
	m.StepsLeft = b - 1
	iP = Fn2612(m, P, 16)
	a = m.M
	b = m.StepsLeft
	bt = iP
	goto ac
ad:
	iT = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(iT)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ae:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if jV <= eT {
		goto f
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(jW+eT))))
	if jX != 38 {
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jY == 0 {
		goto cb
	}
cc:
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gQ
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	switch eU {
	case 0, 4:
		eV = 0
		goto A
	case 1, 2, 3:
		goto cd
	default:
		goto g
	}
af:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if iV <= el {
		goto f
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+el))))
	if iX != 45 {
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iY == 0 {
		goto ce
	}
cf:
	gN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gN
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	switch em {
	case 0, 4:
		goto cg
	case 1, 2, 3:
		goto ch
	default:
		goto g
	}
ce:
	if em == 0 {
		goto ci
	}
cj:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	i0 = Fn4279(m, iZ, c+28, c+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i0
	goto cf
ci:
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, d, gM<<32|gM)
	a = m.M
	b = m.StepsLeft
	goto cj
B:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eu
	R = *(*int32)(unsafe.Add(a, uint32(eu)))
	i7 = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if uint32(i7) <= 11 {
		goto ck
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bv = (0-bu)&7 + bu
	bw = bv + 12
	i9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if base.B2i32(uint32(i9) < uint32(bw))|base.B2i32(uint32(bw) < uint32(bu)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bw
	if bv != 0 {
		f = bv
		goto cl
	}
C:
	m.StepsLeft = b - 1
	ja = Fn2611(m, R, 12)
	a = m.M
	b = m.StepsLeft
	bx = ja
cm:
	if bx == 0 {
		goto cn
	}
	f = bx
cl:
	jb = *(*int32)(unsafe.Add(a, uint32(c+68)))
	by = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz < by {
		goto co
	}
	ev = 0
cp:
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	ew = c + 32
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bA < ex {
		goto cq
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = 1
	ez = ex<<(uint(ey)%32) | ey
	m.StepsLeft = b - 1
	bB = Fn3989(m, jd, ez)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < bC {
		goto cr
	}
	bD = bC
cs:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(bB+bD<<2))) = jg
ct:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if jj == 1 {
		goto D
	}
cu:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if jP == 0 {
		goto cv
	}
cw:
	jU = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(jU)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cg:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(es)
	et = es
	goto B
ch:
	gO = gN & 4294967296
	en = base.I32_wrap_i64(int64(uint64(gO) >> 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(en)
	if base.B2i32(h == 0)|base.B2i32(gO == 0) != 0 {
		et = en
		goto B
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if i1 == 0 {
		goto cx
	}
cy:
	i6 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cx:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	i2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(i2)
	i3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(i3)
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	i4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i5
	ep = -1
	if 65535 < uint32(eo) {
		goto cz
	}
	eq = ep
cA:
	if eo == 2097152 {
		goto cB
	}
	er = eq
cC:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i4 + er
	goto cy
cz:
	eq = -2
	goto cA
cB:
	er = ep
	goto cC
cn:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	i8 = Fn2612(m, R, 12)
	a = m.M
	b = m.StepsLeft
	bx = i8
	goto cm
co:
	m.StepsLeft = b - 1
	jc = Fn3989(m, jb, by)
	a = m.M
	b = m.StepsLeft
	ev = jc
	goto cp
cq:
	je = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bA + 1
	jf = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(jf+bA<<2))) = je
	goto ct
cr:
	eA = bC << 2
	if eA != 0 {
		goto cD
	}
cE:
	ji = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = ji
	goto cs
cD:
	jh = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, bB, jh, eA)
	goto cE
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T != 45 {
		goto cF
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if V <= y {
		goto E
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eG+y))))
	if ju == 45 {
		goto cG
	}
E:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if jv == 0 {
		goto cH
	}
cI:
	jA = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(jA)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cG:
	bF = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bF
	if bF < V {
		goto cJ
	}
	jF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jF)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = V + 1
j:
	m.StepsLeft = b - 1
	Fn4298(m, c+48, l1, c+68)
	a = m.M
	b = m.StepsLeft
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if jG == 1 {
		goto cK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bG < eL {
		goto cL
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = 1
	eN = eL<<(uint(eM)%32) | eM
	m.StepsLeft = b - 1
	bH = Fn11164(m, jL, eN, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < bI {
		goto cM
	}
	bJ = bI
cN:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(bH+bJ<<2))) = jK
cO:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if jO != 0 {
		goto D
	}
	goto cu
cF:
	if T != 93 {
		goto E
	}
	jk = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if U < bE {
		goto cP
	}
	jq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jq)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bE + 1
k:
	jr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	m.StepsLeft = b - 1
	js = Fn4297(m, jr, c+48, c - -64, c+60, c+72)
	a = m.M
	b = m.StepsLeft
	jt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(jt)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(l0))) = js
	goto a
cP:
	jl = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(jk) < uint32(jl)) {
		jo = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo+U))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = U + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = jp
		goto k
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if jm != 0 {
		goto k
	}
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eB
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eB)
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jn)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bE
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	eD = -1
	if 65535 < uint32(eC) {
		goto cQ
	}
	eE = eD
cR:
	if eC == 2097152 {
		goto cS
	}
	eF = eE
cT:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = eF + U
	goto k
cQ:
	eE = -2
	goto cR
cS:
	eF = eD
	goto cT
cH:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(jw)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jx)
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = jz
	eH = -1
	if 65535 < uint32(T) {
		goto cU
	}
	eI = eH
cV:
	if T == 2097152 {
		goto cW
	}
	eJ = eI
cX:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = jy + eJ
	goto cI
cU:
	eI = -2
	goto cV
cW:
	eJ = eH
	goto cX
cJ:
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(jB)) {
		jE = int32(*(*uint8)(unsafe.Add(a, uint32(bF+eG))))
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = jE
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = y + 2
		goto j
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if jC != 0 {
		goto j
	}
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	eK = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eK
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eK)
	goto j
cK:
	jH = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(jH)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cL:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bG + 1
	jI = *(*int32)(unsafe.Add(a, uint32(f)))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(jI+bG<<2))) = jJ
	goto cO
cM:
	eO = bI << 2
	if eO != 0 {
		goto cY
	}
cZ:
	jN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bJ = jN
	goto cN
cY:
	jM = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, bH, jM, eO)
	goto cZ
cv:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(jQ)
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jR)
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = jT
	eQ = -1
	if 65535 < uint32(eP) {
		goto c0
	}
	eR = eQ
c1:
	if eP == 2097152 {
		goto c2
	}
	eS = eR
c3:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = jS + eS
	goto cw
c0:
	eR = -2
	goto c1
c2:
	eS = eQ
	goto c3
cb:
	if eU == 0 {
		goto c4
	}
c5:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	j0 = Fn4279(m, jZ, c+28, c+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j0
	goto cc
c4:
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, d, gP<<32|gP)
	a = m.M
	b = m.StepsLeft
	goto c5
A:
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eW
	W = *(*int32)(unsafe.Add(a, uint32(eW)))
	j1 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if uint32(j1) <= 11 {
		goto c6
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = (0-bK)&7 + bK
	bM = bL + 12
	j3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if base.B2i32(uint32(j3) < uint32(bM))|base.B2i32(uint32(bM) < uint32(bK)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bM
	if bL != 0 {
		g = bL
		goto c7
	}
F:
	m.StepsLeft = b - 1
	j4 = Fn2611(m, W, 12)
	a = m.M
	b = m.StepsLeft
	bN = j4
c8:
	if bN == 0 {
		goto c9
	}
	g = bN
c7:
	j5 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	bO = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP < bO {
		goto da
	}
	eX = 0
db:
	*(*int32)(unsafe.Add(a, uint32(g))) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	eY = c + 32
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bQ < eZ {
		goto dc
	}
	ka = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = 1
	e1 = eZ<<(uint(e0)%32) | e0
	m.StepsLeft = b - 1
	bR = Fn3989(m, j7, e1)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < bS {
		goto dd
	}
	bT = bS
de:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(bR+bT<<2))) = ka
df:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if kd == 1 {
		goto dg
	}
dh:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if kI == 0 {
		goto di
	}
dj:
	kN = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(kN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cd:
	eV = base.I32_wrap_i64(int64(uint64(gQ&4294967296) >> 32))
	goto A
c9:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.StepsLeft = b - 1
	j2 = Fn2612(m, W, 12)
	a = m.M
	b = m.StepsLeft
	bN = j2
	goto c8
da:
	m.StepsLeft = b - 1
	j6 = Fn3989(m, j5, bO)
	a = m.M
	b = m.StepsLeft
	eX = j6
	goto db
dc:
	j8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bQ + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(j9+bQ<<2))) = j8
	goto df
dd:
	e2 = bS << 2
	if e2 != 0 {
		goto dk
	}
dl:
	kc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = kc
	goto de
dk:
	kb = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, bR, kb, e2)
	goto dl
dm:
	kO = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aa < b0 {
		goto dn
	}
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kU)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b0 + 1
l:
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fp
	m.StepsLeft = b - 1
	kW = Fn4297(m, kV, c+48, c - -64, c+60, c+72)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(l0))) = kW
	goto a
dg:
	bU = eV
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y != 38 {
		goto dp
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if A <= z {
		goto G
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(e4+z))))
	if kj == 38 {
		goto dq
	}
G:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if kk == 0 {
		goto dr
	}
ds:
	kp = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(kp)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dq:
	Z = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Z
	if Z < A {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2097152
	fa = A + 1
du:
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kw)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = fa
dv:
	m.StepsLeft = b - 1
	Fn4298(m, c+48, l1, c+68)
	a = m.M
	b = m.StepsLeft
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if kx == 1 {
		goto dw
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch kz {
	case 0, 4:
		fb = 0
		goto H
	case 1, 2, 3:
		goto dx
	default:
		goto g
	}
dp:
	if Y != 93 {
		goto G
	}
	bV = bU & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bV)
	if bV&h == 0 {
		goto dm
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ke == 0 {
		goto dy
	}
dz:
	ki = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ki)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dy:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	kf = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = kh
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = kg - e3
	goto dz
dr:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	kl = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(kl)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	km = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(km)
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ko
	e5 = -1
	if 65535 < uint32(Y) {
		goto dA
	}
	e6 = e5
dB:
	if Y == 2097152 {
		goto dC
	}
	e7 = e6
dD:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = kn + e7
	goto ds
dA:
	e6 = -2
	goto dB
dC:
	e7 = e5
	goto dD
dt:
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(kq) {
		goto dE
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e4))))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = e9
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = z + 2
	if e9 != 38 {
		goto dv
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ks != 0 {
		goto I
	}
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kt)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 31
	ku = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ku)
I:
	kv = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dE:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if kr != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = z
	e8 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e8
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(e8)
	fa = A
	goto du
dw:
	ky = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ky)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
H:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bW < fc {
		goto dF
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fd = 1
	fe = fc<<(uint(fd)%32) | fd
	m.StepsLeft = b - 1
	bX = Fn11164(m, kE, fe, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < bY {
		goto dG
	}
	bZ = bY
dH:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(bX+bZ<<2))) = kD
dI:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if kH != 0 {
		bU = fb & bU
		goto do
	}
	goto dh
dx:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	fb = kA & 1
	goto H
dF:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bW + 1
	kB = *(*int32)(unsafe.Add(a, uint32(g)))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(kB+bW<<2))) = kC
	goto dI
dG:
	ff = bY << 2
	if ff != 0 {
		goto dJ
	}
dK:
	kG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bZ = kG
	goto dH
dJ:
	kF = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, bX, kF, ff)
	goto dK
di:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	kJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(kJ)
	kK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kK)
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = kM
	fh = -1
	if 65535 < uint32(fg) {
		goto dL
	}
	fi = fh
dM:
	if fg == 2097152 {
		goto dN
	}
	fj = fi
dO:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = kL + fj
	goto dj
dL:
	fi = -2
	goto dM
dN:
	fj = fh
	goto dO
dn:
	kP = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(kO) < uint32(kP)) {
		kS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		kT = int32(*(*uint8)(unsafe.Add(a, uint32(kS+aa))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aa + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = kT
		goto l
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if kQ != 0 {
		goto l
	}
	fk = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fk
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fk)
	kR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kR)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b0
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	fm = -1
	if 65535 < uint32(fl) {
		goto dP
	}
	fn = fm
dQ:
	if fl == 2097152 {
		goto dR
	}
	fo = fn
dS:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fo + aa
	goto l
dP:
	fn = -2
	goto dQ
dR:
	fo = fm
	goto dS
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	kZ = Fn2612(m, ab, 12)
	a = m.M
	b = m.StepsLeft
	b4 = kZ
	goto ai
ak:
	m.StepsLeft = b - 1
	k3 = Fn3989(m, k2, b5)
	a = m.M
	b = m.StepsLeft
	fs = k3
	goto al
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(b7)
	b8 = base.I32_wrap_i64(gR)
	if b8 == 0 {
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b9 < ft {
		goto dT
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fu = 1
	fv = ft<<(uint(fu)%32) | fu
	m.StepsLeft = b - 1
	ca = Fn11164(m, k5, fv, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < cb {
		goto dU
	}
	cc = cb
dV:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc + 1
	*(*int32)(unsafe.Add(a, uint32(ca+cc<<2))) = b8
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fq
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if k8 != 1 {
		goto m
	}
	i = d
	k = n
	B = b7
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if fx != 45 {
		goto dX
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if C <= u {
		goto dY
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(lc+u))))
	if fy == 45 {
		goto dZ
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(lg) {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = fy
	fA = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = fA
	fB = fA
d1:
	li = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if li != 0 {
		goto d2
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn4294(m, c+48, l1, c+60, i, k, c+68)
	a = m.M
	b = m.StepsLeft
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if lm == 1 {
		goto d3
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if lo != 0 {
		goto d4
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(fD) <= uint32(fJ) {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	lt = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(lt)
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fK)
	lu = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(lu)
	*(*int32)(unsafe.Add(a, uint32(l0))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = lw
	fM = -1
	if 65535 < uint32(fL) {
		goto d6
	}
	fN = fM
d7:
	if fL == 2097152 {
		goto d8
	}
	fO = fN
d9:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = lv + fO
	goto a
am:
	b7 = base.I32_wrap_i64(int64(uint64(gR&4294967296) >> 32))
	goto r
dT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b9 + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(k4+b9<<2))) = b8
	goto J
dU:
	fw = cb << 2
	if fw != 0 {
		goto ea
	}
eb:
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = k7
	goto dV
ea:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, ca, k6, fw)
	goto eb
ec:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if mh == 0 {
		goto ed
	}
ee:
	gk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if mi != 0 {
		goto ef
	}
	if gk == 0 {
		cL = B
		goto eg
	}
	gl = 1
eh:
	gm = gl | B
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(gm)
	mj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	mk = Fn4279(m, mj, c+32, c+72)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = mk
	gn = c + 48
	ml = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cH < gp {
		goto ei
	}
	mo = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = 1
	gr = gp<<(uint(gq)%32) | gq
	m.StepsLeft = b - 1
	cI = Fn3989(m, ml, gr)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < cJ {
		goto ej
	}
	cK = cJ
ek:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cK + 1
	*(*int32)(unsafe.Add(a, uint32(cI+cK<<2))) = mo
el:
	cL = gm
eg:
	mr = m.G0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ap < cM {
		goto em
	}
	mx = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(mx)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cM + 1
n:
	if cL&h != 0 {
		goto en
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mE == 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	mG = Fn4297(m, gC, c+48, c+79, c+59, c - -64)
	a = m.M
	b = m.StepsLeft
	gD = mG
ep:
	mH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(mH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = gD
	goto a
m:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if mb == 0 {
		goto eq
	}
er:
	mg = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(mg)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
K:
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ma)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = gf
	goto m
dY:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2097152
	gf = C + 1
	goto K
h:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if l9 != 0 {
		i = am
		k = an
		B = ao
		goto dW
	}
	goto m
d5:
	m.StepsLeft = b - 1
	Fn4295(m, l1, i, base.I64_extend_i32_u(fD)|base.I64_extend_i32_u(fJ)<<32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 4
	am = i
	an = k
	ao = B
	goto h
es:
	l8 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l8)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
L:
	ad = fP | B
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(ad)
	ly = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ly == 0 {
		am = i
		an = k
		ao = ad
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if lz != 0 {
		goto et
	}
	if fQ == 0 {
		cA = i
		cB = k
		cC = ad
		goto eu
	}
	fR = 1
ev:
	fS = fR | ad
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(fS)
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if uint32(lB) <= 19 {
		goto ew
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto M
	}
	ce = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cf = (0-ce)&7 + ce
	cg = cf + 20
	lD = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.B2i32(uint32(lD) < uint32(cg))|base.B2i32(uint32(cg) < uint32(ce)) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cg
	if cf != 0 {
		l = cf
		goto ex
	}
M:
	m.StepsLeft = b - 1
	lE = Fn2611(m, ae, 20)
	a = m.M
	b = m.StepsLeft
	ch = lE
ey:
	if ch == 0 {
		goto e
	}
	l = ch
ex:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l))) = 25408692
	lF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if lF != 0 {
		goto ez
	}
eA:
	lG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if lG == 0 {
		goto N
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	fU = k + 4
	if fT == fU {
		goto N
	}
	ag = fT
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	lH = *(*int32)(unsafe.Add(a, uint32(ah)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+28))
	m.StepsLeft = b - 1
	fV = m.T0[lI].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fV < fW {
		goto eC
	}
	fX = fW
eD:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fX
	lJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+32))
	m.StepsLeft = b - 1
	fY = m.T0[lK].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	fZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if fY < fZ {
		goto eE
	}
	f0 = fY
eF:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if f1 != 0 {
		goto eG
	}
	cj = ag
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cj != lL {
		cj = ck
		goto eH
	}
	cl = ck
eI:
	if cl != fU {
		ag = cl
		goto eB
	}
N:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cm < f3 {
		goto eJ
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = 1
	f5 = f3<<(uint(f4)%32) | f4
	m.StepsLeft = b - 1
	cn = Fn11164(m, lN, f5, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < co {
		goto eK
	}
	cp = co
eL:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cp + 1
	*(*int32)(unsafe.Add(a, uint32(cn+cp<<2))) = l
eM:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f7
	ai = *(*int32)(unsafe.Add(a, uint32(f7)))
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if uint32(lQ) <= 11 {
		goto eN
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto O
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cr = (0-cq)&7 + cq
	cs = cr + 12
	lS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if base.B2i32(uint32(lS) < uint32(cs))|base.B2i32(uint32(cs) < uint32(cq)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cs
	if cr != 0 {
		s = cr
		goto eO
	}
O:
	m.StepsLeft = b - 1
	lT = Fn2611(m, ai, 12)
	a = m.M
	b = m.StepsLeft
	ct = lT
eP:
	if ct == 0 {
		goto eQ
	}
	s = ct
eO:
	lU = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cu = *(*int32)(unsafe.Add(a, uint32(c+44)))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv < cu {
		goto eR
	}
	f8 = 0
eS:
	*(*int32)(unsafe.Add(a, uint32(s))) = f8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f9)))
	lW = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if uint32(lW) <= 15 {
		goto eT
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al == 0 {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cx = (0-cw)&7 + cw
	cy = cx + 16
	lY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if base.B2i32(uint32(lY) < uint32(cy))|base.B2i32(uint32(cy) < uint32(cw)) != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cy
	if cx != 0 {
		q = cx
		goto eU
	}
P:
	m.StepsLeft = b - 1
	lZ = Fn2611(m, ak, 16)
	a = m.M
	b = m.StepsLeft
	cz = lZ
eV:
	if cz == 0 {
		goto e
	}
	q = cz
eU:
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 4
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	cA = s
	cB = q
	cC = fS
eu:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cD < gb {
		goto eW
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gc = 1
	gd = gb<<(uint(gc)%32) | gc
	m.StepsLeft = b - 1
	cE = Fn11164(m, l5, gd, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < cF {
		goto eX
	}
	cG = cF
eY:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cG + 1
	*(*int32)(unsafe.Add(a, uint32(cE+cG<<2))) = l4
	am = cA
	an = cB
	ao = cC
	goto h
eZ:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	fP = lx & 1
	goto L
dX:
	if fx == 93 {
		goto ec
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k9 == 0 {
		goto e0
	}
e1:
	m.StepsLeft = b - 1
	Fn4294(m, c+48, l1, c+60, i, k, c+68)
	a = m.M
	b = m.StepsLeft
	la = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if la != 0 {
		goto es
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	switch lb {
	case 0, 4:
		fP = 0
		goto L
	case 1, 2, 3:
		goto eZ
	default:
		goto g
	}
e0:
	gS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+68)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, i, gS<<32|gS)
	a = m.M
	b = m.StepsLeft
	goto e1
dZ:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ld == 0 {
		goto e2
	}
e3:
	lf = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(lf)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e2:
	le = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(le)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u - fz
	goto e3
d0:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if lh != 0 {
		fB = u
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cd
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u - cd
	gf = C
	goto K
d2:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if lj == 0 {
		goto e4
	}
e5:
	ll = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ll)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e4:
	lk = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(lk)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fB - fC
	goto e5
d3:
	ln = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ln)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d4:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	lp = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(lp)
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fE)
	lq = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(lq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ls = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ls
	fG = -1
	if 65535 < uint32(fF) {
		goto e6
	}
	fH = fG
e7:
	if fF == 2097152 {
		goto e8
	}
	fI = fH
e9:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = lr + fI
	goto a
e6:
	fH = -2
	goto e7
e8:
	fI = fG
	goto e9
d6:
	fN = -2
	goto d7
d8:
	fO = fM
	goto d9
et:
	fR = base.B2i32(fQ != 0)
	goto ev
ew:
	m.StepsLeft = b - 1
	lC = Fn2612(m, ae, 20)
	a = m.M
	b = m.StepsLeft
	ch = lC
	goto ey
ez:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 8589934593
	goto eA
eC:
	fX = fV
	goto eD
eE:
	f0 = fZ
	goto eF
eG:
	ci = f1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if f2 != 0 {
		ci = f2
		goto fa
	}
	cl = ci
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cm + 1
	lM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(lM+cm<<2))) = l
	goto eM
eK:
	f6 = co << 2
	if f6 != 0 {
		goto fb
	}
fc:
	lP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = lP
	goto eL
fb:
	lO = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, cn, lO, f6)
	goto fc
eQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	m.StepsLeft = b - 1
	lR = Fn2612(m, ai, 12)
	a = m.M
	b = m.StepsLeft
	ct = lR
	goto eP
eR:
	m.StepsLeft = b - 1
	lV = Fn4037(m, lU, cu)
	a = m.M
	b = m.StepsLeft
	f8 = lV
	goto eS
eT:
	m.StepsLeft = b - 1
	lX = Fn2612(m, ak, 16)
	a = m.M
	b = m.StepsLeft
	cz = lX
	goto eV
eW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cD + 1
	l2 = *(*int32)(unsafe.Add(a, uint32(e)))
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l2+cD<<2))) = l3
	am = cA
	an = cB
	ao = cC
	goto h
eX:
	ge = cF << 2
	if ge != 0 {
		goto fd
	}
fe:
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = l7
	goto eY
fd:
	l6 = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, cE, l6, ge)
	goto fe
eq:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	mc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(mc)
	md = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(md)
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	me = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	mf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = mf
	gh = -1
	if 65535 < uint32(gg) {
		goto ff
	}
	gi = gh
fg:
	if gg == 2097152 {
		goto fh
	}
	gj = gi
fi:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = me + gj
	goto er
ff:
	gi = -2
	goto fg
fh:
	gj = gh
	goto fi
ed:
	gT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+68)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, i, gT<<32|gT)
	a = m.M
	b = m.StepsLeft
	goto ee
ef:
	gl = base.B2i32(gk != 0)
	goto eh
ei:
	mm = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cH + 1
	mn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(mn+cH<<2))) = mm
	goto el
ej:
	gs = cJ << 2
	if gs != 0 {
		goto fj
	}
fk:
	mq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cK = mq
	goto ek
fj:
	mp = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, cI, mp, gs)
	goto fk
em:
	ms = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(mr) < uint32(ms)) {
		mv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		mw = int32(*(*uint8)(unsafe.Add(a, uint32(mv+ap))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ap + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = mw
		goto n
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if mt != 0 {
		goto n
	}
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gt
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gt)
	mu = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(mu)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cM
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	gv = -1
	if 65535 < uint32(gu) {
		goto fl
	}
	gw = gv
fm:
	if gu == 2097152 {
		goto fn
	}
	gx = gw
fo:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = gx + ap
	goto n
fl:
	gw = -2
	goto fm
fn:
	gx = gv
	goto fo
en:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if my == 0 {
		goto fp
	}
fq:
	mD = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(mD)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
fp:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(mz)
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(mA)
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	mC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = mC
	gz = -1
	if 65535 < uint32(gy) {
		goto fr
	}
	gA = gz
fs:
	if gy == 2097152 {
		goto ft
	}
	gB = gA
fu:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = mB + gB
	goto fq
fr:
	gA = -2
	goto fs
ft:
	gB = gz
	goto fu
eo:
	m.StepsLeft = b - 1
	mF = Fn4154(m, gC, h)
	a = m.M
	b = m.StepsLeft
	gD = mF
	goto ep
}
func Fn4294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, c, bb, af, bc, bd, ag, ah, ai, n, h, aj, be, bf, bg, ak int32
	var al, am, an, ao, D, bh, bi, ap, aq, E, j, F, ar, bj, bk, bl int32
	var as, at, au, bm, bn, bo, G, bp, bq, br, av, aw, t, bs, bt, u int32
	var H, I, J, bu, bv, K, i, bw, L, N, bx, ax, O, by, P, bz int32
	var bA, bB, v, e, bC, bD, ay, az, bE, bF, aA, w, bG, bH, x, Q int32
	var R, S, bI, bJ, T, f, bK, U, V, bL, aB, y, z, W, bM, bN int32
	var aC, bO, aD, aE, aF, aG, bP, bQ, bR, d, bS, bT, bU, aH, bV, bW int32
	var bX, o, p, aI, aJ, g, A, aK, aL, aM, bY, aN, bZ, b0, X, aO int32
	var aP, aQ, b1, aR, b2, b3, q, r, B, Y, aS, b4, b5, aT, aU, Z int32
	var aa, aV, b6, b7, ab, k, l, b8, ac, s, b9, ad, ca, cb, C, ae int32
	var cc, cd, aW, ce, aX, aY, aZ, a0, cf, cg, ch, a1, ci, a2, a3, cj int32
	var a4, a5, ck, a6, cl, cm, cn, co, cp, cq, cr int32
	var a7, a8, a9, cs int64
	ba = m.G0
	c = ba - 144
	m.G0 = c
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch bb - 91 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	co = Fn4303(m, l1)
	a = m.M
	b = m.StepsLeft
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cp == 1 {
		goto q
	}
	cr = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = co
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b - 1
	Fn4286(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bc <= af {
		a2 = 2097152
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bd+af))))
	if ag != 113 {
		a2 = ag
		goto h
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n = ai + ah
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = n
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n < h {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	D = h + 1
s:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = D
	F = 2097152
	ar = D
t:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bj == 0 {
		goto u
	}
v:
	bm = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	a3 = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if a4&144 == a3 {
		goto w
	}
x:
	a6 = a4 & 1
y:
	m.StepsLeft = b - 1
	Fn4276(m, c+8, l1, a2, a3, l3, l4, cj, a6)
	a = m.M
	b = m.StepsLeft
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cl == 1 {
		goto z
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if cn != 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	cs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto a
A:
	if j < h {
		goto B
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h + 1
f:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	aw = c + 76
	t = *(*int32)(unsafe.Add(a, uint32(av)))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(bs) <= 11 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	I = (0-H)&7 + H
	J = I + 12
	bu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(bu) < uint32(J))|base.B2i32(uint32(J) < uint32(H)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	if I != 0 {
		i = I
		goto D
	}
i:
	m.StepsLeft = b - 1
	bv = Fn2611(m, t, 12)
	a = m.M
	b = m.StepsLeft
	K = bv
E:
	if K == 0 {
		goto F
	}
	i = K
D:
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	L = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N < L {
		goto G
	}
	ax = 0
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	a7 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 92
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 40
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a7
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if bB != 1 {
		ac = P
		s = i
		goto j
	}
	v = P
	e = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch bC - 124 {
	case 0:
		goto J
	case 1:
		ac = v
		s = e
		goto j
	default:
	}
	m.StepsLeft = b - 1
	d = Fn4303(m, l1)
	a = m.M
	b = m.StepsLeft
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bS != 0 {
		a1 = 0
		goto K
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bT&1 != 0 {
		goto L
	}
	B = d
M:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y < aS {
		goto N
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = 1
	aU = aS<<(uint(aT)%32) | aT
	m.StepsLeft = b - 1
	Z = Fn11164(m, b5, aU, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aa {
		goto O
	}
	ab = aa
P:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(Z+ab<<2))) = B
Q:
	m.StepsLeft = b - 1
	Fn4273(m, c+8, B)
	a = m.M
	b = m.StepsLeft
	k = v
	l = e
c:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if b8 != 0 {
		v = k
		e = l
		goto I
	}
	ac = k
	s = l
j:
	m.StepsLeft = b - 1
	b9 = Fn4301(m, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b9
	ad = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ad == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ad
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cb
	m.StepsLeft = b - 1
	Fn4302(m, c+136, l4, c+124, c+132)
	a = m.M
	b = m.StepsLeft
S:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if C < ae {
		goto T
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ae + 1
g:
	a1 = (ac | base.B2i32(ad != 1)) & 1
K:
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	if E == 123 {
		goto A
	}
	F = E
	ar = j
	goto t
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bi+n))))
	aq = ai + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ap
	E = ap
	j = aq
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	be = base.B2i32(uint32(aj) <= uint32(c))
	if uint32(aj) <= uint32(c) {
		goto U
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bf == 1 {
		goto V
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	am = -1
	if 65535 < uint32(al) {
		goto W
	}
	an = am
X:
	if al == 2097152 {
		goto Y
	}
	ao = an
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ao + n
	D = h
	goto s
V:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = bg
	j = n
	goto k
W:
	an = -2
	goto X
Y:
	ao = am
	goto Z
u:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 8
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bl)
	as = -1
	if 65535 < uint32(F) {
		goto aa
	}
	at = as
ab:
	if F == 2097152 {
		goto ac
	}
	au = at
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = au + ar
	goto v
aa:
	at = -2
	goto ab
ac:
	au = as
	goto ad
B:
	if be != 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+j))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bq
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bn != 0 {
		goto f
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j - G
	goto f
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	bt = Fn2612(m, t, 12)
	a = m.M
	b = m.StepsLeft
	K = bt
	goto E
G:
	m.StepsLeft = b - 1
	bx = Fn3989(m, bw, L)
	a = m.M
	b = m.StepsLeft
	ax = bx
	goto H
J:
	m.StepsLeft = b - 1
	bD = Fn4301(m, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bD
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = base.B2i32(ay != 1)
	if az == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ay
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bF
	m.StepsLeft = b - 1
	Fn4302(m, c+136, l4, c+124, c+132)
	a = m.M
	b = m.StepsLeft
af:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aA
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(bG) <= 11 {
		goto ag
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = (0-Q)&7 + Q
	S = R + 12
	bI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bI) < uint32(S))|base.B2i32(uint32(S) < uint32(Q)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S
	if R != 0 {
		f = R
		goto ah
	}
l:
	m.StepsLeft = b - 1
	bJ = Fn2611(m, w, 12)
	a = m.M
	b = m.StepsLeft
	T = bJ
ai:
	if T == 0 {
		goto aj
	}
	f = T
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(c+124)))
	U = *(*int32)(unsafe.Add(a, uint32(c+136)))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V < U {
		goto ak
	}
	aB = 0
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	y = v | az
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z < W {
		goto am
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = W + 1
	k = y
	l = f
	goto c
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(bE))))
	m.StepsLeft = b - 1
	Fn4295(m, l1, l3, a8<<32|a8)
	a = m.M
	b = m.StepsLeft
	goto af
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	bH = Fn2612(m, w, 12)
	a = m.M
	b = m.StepsLeft
	T = bH
	goto ai
ak:
	m.StepsLeft = b - 1
	bL = Fn3989(m, bK, U)
	a = m.M
	b = m.StepsLeft
	aB = bL
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(bM)) {
		bP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+z))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = z + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bQ
		k = y
		l = f
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bN != 0 {
		k = y
		l = f
		goto c
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aC)
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = W
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aE = -1
	if 65535 < uint32(aD) {
		goto an
	}
	aF = aE
ao:
	if aD == 2097152 {
		goto ap
	}
	aG = aF
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aG + z
	k = y
	l = f
	goto c
an:
	aF = -2
	goto ao
ap:
	aG = aE
	goto aq
L:
	if uint32(d) <= 55295 {
		goto ar
	}
	if uint32(d) <= 65535 {
		goto as
	}
	if 1114111 < uint32(d) {
		o = 3596
		goto d
	}
	if 919551 < uint32(d) {
		o = 13540
		goto d
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[21]))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+bW<<1)+uint32(_consts[22]))))
	o = d&31 + bX<<2
d:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[22]))))
	if p&8 == 0 {
		goto at
	}
	aI = int32(uint32(p)>>3) & 8190
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(aI)+uint32(_consts[23]))))
	if 0 <= aJ {
		goto au
	}
	if d == 73 {
		goto av
	}
	if d == 304 {
		q = d
		goto b
	}
au:
	g = aJ & 65535
	if g&512 != 0 {
		q = d
		goto b
	}
	A = aI + 25593970
	if g&16 != 0 {
		goto aw
	}
	aK = 0
ax:
	if aK == 0 {
		goto ay
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[24]))))
	aM = 0
	if g&256 == aM {
		goto az
	}
	aN = A + aL<<2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
	X = bZ<<16 | b0
aA:
	if g&1024 != 0 {
		goto aB
	}
	aO = X
aC:
	r = d + aO
e:
	B = r
	goto M
b:
	r = q
	goto e
ar:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[22]))))
	o = d&31 + bU<<2
	goto d
as:
	if uint32(d) < 56320 {
		goto aD
	}
	aH = 0
aE:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+aH)+uint32(_consts[22]))))
	o = d&31 + bV<<2
	goto d
aD:
	aH = 640
	goto aE
at:
	if p&2 == 0 {
		q = d
		goto b
	}
	r = d + base.I32_extend16_s(p)>>7
	goto e
av:
	r = 105
	goto e
m:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(aP)%32))^int64(int32(-1)))&g)+uint32(_consts[24]))))
	if g&256 == 0 {
		goto aF
	}
	aR = A + aQ<<2
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+2)))
	q = b2<<16 | b3
	goto b
aG:
	if g&1 == 0 {
		q = d
		goto b
	}
	aP = 0
	goto m
aw:
	aK = p & 2
	goto ax
ay:
	if g&2 == 0 {
		goto aG
	}
	aP = 1
	goto m
az:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(A+aL<<1))))
	X = bY
	goto aA
aB:
	aO = aM - X
	goto aC
aF:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(A+aQ<<1))))
	r = b1
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b4+Y<<2))) = B
	goto Q
O:
	aV = aa << 2
	if aV != 0 {
		goto aH
	}
aI:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = b7
	goto P
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, Z, b6, aV)
	goto aI
R:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(ca))))
	m.StepsLeft = b - 1
	Fn4295(m, l1, l3, a9<<32|a9)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(cc)) {
		cf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+C))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = C + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cg
		goto g
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cd != 0 {
		goto g
	}
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aW)
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ae
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aY = -1
	if 65535 < uint32(aX) {
		goto aJ
	}
	aZ = aY
aK:
	if aX == 2097152 {
		goto aL
	}
	a0 = aZ
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a0 + C
	goto g
aJ:
	aZ = -2
	goto aK
aL:
	a0 = aY
	goto aM
w:
	a5 = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if ck&1 == a5 {
		a6 = a5
		goto y
	}
	goto x
z:
	cm = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
q:
	cq = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, N, i, ac, ad, j, r, s, t, ae, af, u, f, ag, v int32
	var w, ah, O, P, k, ai, aj, l, x, y, z, ak, al, A, e, Q int32
	var B, am, an, ao, ap, aq, n, ar, as, o, C, D, E, at, au, F int32
	var d, av, aw, R, p, q, ax, ay, S, T, U, az, aA, V, W, X int32
	var Y, G, Z, H, I, aB, J, aC, g, K, aD, aE, h, L, aF int32
	var aa, aG int64
	ab = m.G0
	c = ab - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(ac) <= 11 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = (0-r)&7 + r
	t = s + 12
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(ae) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	if s != 0 {
		f = s
		goto f
	}
a:
	m.StepsLeft = b - 1
	af = Fn2611(m, i, 12)
	a = m.M
	b = m.StepsLeft
	u = af
g:
	if u == 0 {
		goto h
	}
	f = u
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w < v {
		goto i
	}
	O = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(ai) <= 15 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = (0-x)&7 + x
	z = y + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ak) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	if y != 0 {
		e = y
		goto l
	}
b:
	m.StepsLeft = b - 1
	al = Fn2611(m, k, 16)
	a = m.M
	b = m.StepsLeft
	A = al
m:
	if A == 0 {
		goto n
	}
	e = A
l:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	B = e + 4
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	m.StepsLeft = b - 1
	Fn4294(m, c, l1, l2, f, e, c+12)
	a = m.M
	b = m.StepsLeft
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if am == 1 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 0 {
		goto p
	}
q:
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	ad = Fn2612(m, i, 12)
	a = m.M
	b = m.StepsLeft
	u = ad
	goto g
i:
	m.StepsLeft = b - 1
	ah = Fn4037(m, ag, v)
	a = m.M
	b = m.StepsLeft
	O = ah
	goto j
s:
	aE = m.G0
	h = aE - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8402548
	L = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, L, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	aF = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, aF, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aC = m.G0
	g = aC - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	K = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, K, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, aD, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = K
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	aj = Fn2612(m, k, 16)
	a = m.M
	b = m.StepsLeft
	A = aj
	goto m
o:
	an = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto r
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 0 {
		goto t
	}
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(ar) <= 19 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = (0-C)&7 + C
	E = D + 20
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(at) < uint32(E))|base.B2i32(uint32(E) < uint32(C)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	if D != 0 {
		d = D
		goto w
	}
c:
	m.StepsLeft = b - 1
	au = Fn2611(m, n, 20)
	a = m.M
	b = m.StepsLeft
	F = au
x:
	if F == 0 {
		goto s
	}
	d = F
w:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = 25408692
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if av != 0 {
		goto y
	}
z:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == B {
		goto d
	}
	p = R
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	m.StepsLeft = b - 1
	S = m.T0[ay].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S < T {
		goto B
	}
	U = T
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+32))
	m.StepsLeft = b - 1
	V = m.T0[aA].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V < W {
		goto D
	}
	X = V
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Y != 0 {
		goto F
	}
	H = p
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if H != aB {
		H = I
		goto G
	}
	J = I
H:
	if J != B {
		p = J
		goto A
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto q
t:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, f, aa<<32|aa)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	m.StepsLeft = b - 1
	as = Fn2612(m, n, 20)
	a = m.M
	b = m.StepsLeft
	F = as
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 8589934593
	goto z
B:
	U = S
	goto C
D:
	X = W
	goto E
F:
	G = Y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if Z != 0 {
		G = Z
		goto I
	}
	J = G
	goto H
}
func Fn8663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bP, pD, f, pE, pF, H, hk, bQ, hl, R, pG, i, bk, ad, bR, hm int32
	var hn, X, pH, ho, dl, dm, bl, bS, hp, hq, hr, dn, hs, Y, do, dp int32
	var bT, dq, dr, I, pI, ht, hu, hv, ds, hw, hx, hy, dt, hz, du, hA int32
	var dv, hB, hC, aI, aU, bU, hD, hE, hF, dw, hG, hH, dx, bV, hI, dy int32
	var bW, bX, dz, hJ, hK, hL, hM, pJ, hN, hO, hP, aV, hQ, bY, hR, hS int32
	var bm, hT, dA, dB, bn, bZ, hU, hV, hW, dC, hX, dD, hY, hZ, h0, b0 int32
	var pK, h1, pL, h2, pM, b1, dE, h3, J, S, r, d, h4, w, aq, k int32
	var T, b2, h5, h6, az, pN, ar, pO, h7, pP, h8, pQ, h9, pR, ia, pS int32
	var ib, pT, ic, pU, id, pV, aA, pW, b3, dF, dG, ie, pX, ig, pY, pZ int32
	var p0, p1, b4, dH, dI, ih, ii, p2, ij, p3, p4, p5, p6, p7, dJ, ik int32
	var il, b5, b6, im, in, p8, io, p9, qa, qb, qc, qd, qe, b7, dK, dL int32
	var qf, ip, qg, as, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, at, au, iN, iO, qh int32
	var b8, dM, dN, iP, b9, iQ, dO, iR, iS, dP, dQ, dR, ca, iT, dS, dT int32
	var iU, qi, iV, bo, dU, iW, iX, iY, iZ, qj, cb, dV, dW, Z, cc, i0 int32
	var qk, i1, cd, i2, ce, ql, i3, bp, dX, i4, bq, qm, dY, i5, qn, qo int32
	var cf, dZ, d0, br, i6, qp, av, i7, i8, i9, ja, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, d1, d2, jm, jn, jo, qq, cg, d3, d4, ae int32
	var ch, ci, jp, d5, jq, jr, d6, d7, d8, cj, js, d9, ea, jt, ck, ju int32
	var cl, jv, eb, jw, jx, ec, ed, ee, cm, jy, ef, eg, jz, eh, C, y int32
	var aJ, bs, bt, jA, jB, jC, ei, cn, ej, ek, jD, jE, el, jF, jG, jH int32
	var jI, jJ, jK, qr, jL, jM, jN, jO, qs, aw, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, em, D, qt int32
	var j8, co, en, eo, j9, aW, aX, K, L, N, ka, kb, qu, cp, ep, eq int32
	var aa, cq, cr, kc, er, kd, ke, es, et, eu, cs, kf, ev, ew, kg, ct int32
	var kh, cu, ki, ex, kj, kk, ey, ez, eA, cv, kl, eB, eC, km, aK, aB int32
	var kn, eD, ko, qv, kp, kq, cw, kr, ks, cx, kt, eE, eF, l, qw, ku int32
	var qx, cy, kv, qy, qz, bu, eG, kw, eH, eI, eJ, cz, kx, eK, eL, ky int32
	var qA, qB, eM, eN, kz, qC, qD, eO, kA, eP, qE, qF, qG, qH, kB, eQ int32
	var kC, qI, qJ, eR, kD, cA, eS, kE, kF, qK, qL, kG, cB, eT, bv, kH int32
	var cC, eU, eV, eW, kI, kJ, eX, eY, eZ, cD, kK, e0, e1, kL, kM, kN int32
	var kO, kP, kQ, kR, qM, qN, kS, kT, e2, e3, kU, e4, kV, kW, qO, kX int32
	var cE, qP, qQ, kY, cF, e5, kZ, k0, qR, qS, k1, k2, k3, k4, qT, qU int32
	var qV, qW, qX, qY, qZ, k5, q0, e6, aL, k6, k7, k8, k9, la, lb, cG int32
	var U, bw, e, c, q1, t, E, e7, q2, q3, e8, e9, lc, fa, ld, q4 int32
	var le, fb, fc, lf, lg, q5, lh, aC, bx, q6, q7, li, lj, q8, aM, lk int32
	var ll, aD, cH, O, af, lm, ln, lo, lp, q9, lq, ra, aY, rb, lr, ls int32
	var aZ, lt, lu, fd, lv, lw, rc, rd, lx, re, aE, ly, lz, rf, lA, rg int32
	var a0, rh, lB, lC, a1, lD, lE, fe, lF, lG, ri, rj, lH, rk, p, lI int32
	var lJ, rl, cI, ff, ag, rm, lK, lL, rn, ah, fg, by, lM, ro, lN, rp int32
	var rq, fh, rr, rs, rt, ru, rv, lO, lP, rw, rx, ry, rz, lQ, rA, rB int32
	var lR, rC, rD, bz, lS, fi, lT, lU, fj, fk, fl, cJ, lV, fm, fn, lW int32
	var fo, lX, cK, lY, fp, lZ, l5, fq, fr, fs, cL, l6, ft, fu, l7, fv int32
	var fw, fx, l8, rE, l9, ma, ab, cM, a2, rF, mb, a3, mc, md, fy, me int32
	var mf, rG, rH, mg, rI, fz, z, rJ, mh, mi, rK, mj, a4, rL, mk, a5 int32
	var ml, mm, fA, mn, mo, rM, rN, mp, rO, j, mq, rP, mr, ms, rQ, cN int32
	var mt, rR, rS, rT, mu, rU, rV, rW, rX, ax, rY, bA, fB, ai, rZ, mv int32
	var mw, r0, aj, fC, bB, mx, r1, my, r2, r3, fD, r4, r5, r6, r7, r8 int32
	var mz, mA, r9, sa, sb, sc, mB, sd, se, mC, sf, sg, mD, fE, cO, mE int32
	var sh, mF, cP, mG, cQ, si, mH, bC, P, Q, aN, a6, mI, mJ, fF, mK int32
	var mL, sj, fG, mM, sk, fH, mN, sl, mO, mP, mQ, fI, mR, mS, sm, bD int32
	var sn, mT, so, fJ, mU, sp, mV, cR, mW, cS, ak, V, al, F, A, cT int32
	var am, bE, mX, aF, mY, cU, mZ, m0, sq, m1, sr, fK, fL, fM, fN, m2 int32
	var fO, m3, ss, st, m4, m5, m6, m7, m8, m9, a7, su, na, a8, nb, nc int32
	var fP, nd, ne, sv, sw, nf, sx, n, ng, sy, fQ, a9, fR, an, sz, nh int32
	var fS, bF, ni, sA, nj, sB, sC, fT, sD, sE, sF, sG, sH, nk, nl, sI int32
	var sJ, sK, sL, nm, sM, sN, nn, sO, sP, no, cV, fU, fV, sQ, W, sR int32
	var bG, sS, sT, fW, sU, np, cW, sV, sW, sX, nq, sY, fX, fY, nr, ns int32
	var nt, fZ, nu, nv, bH, f0, sZ, s0, nw, f1, s1, nx, s2, ny, s3, nz int32
	var nA, bI, cX, cY, nB, nC, nD, nE, nF, ba, s4, nG, bb, nH, nI, f2 int32
	var nJ, nK, s5, s6, nL, s7, o, nM, s8, f3, f4, ao, s9, nN, nO, ta int32
	var ap, f5, bJ, nP, tb, nQ, tc, td, f6, te, tf, tg, th, ti, nR, nS int32
	var tj, tk, tl, tm, nT, tn, to, nU, tp, tq, nV, cZ, f7, f8, tr, bc int32
	var ts, tt, tu, f9, nW, ga, gb, gc, c0, nX, gd, ge, bd, tv, nY, be int32
	var nZ, n0, gf, n1, n2, tw, tx, n3, ty, gg, B, tz, n4, n5, tA, n6 int32
	var aO, n7, gh, n8, n9, gi, gj, gk, c1, oa, gl, gm, ob, c2, oc, c3 int32
	var od, gn, oe, of, gp, gq, gr, c4, og, gs, gt, oh, bK, bL, oi, oj int32
	var ok, gu, gv, ol, om, on, oo, gw, gx, aP, aQ, op, c5, oq, gy, or int32
	var os, gz, gA, gB, c6, ot, gC, gD, ou, gE, ov, c7, ow, gF, ox, oy int32
	var gG, gH, gI, c8, oz, gJ, gK, oA, gL, gM, gN, c9, da, tB, bf, tC int32
	var bg, oB, oC, gO, oD, oE, tD, tE, oF, tF, gP, ac, tG, oG, oH, tH int32
	var oI, oJ, gQ, oK, oL, gR, gS, gT, db, oM, gU, gV, oN, gW, oO, dc int32
	var oP, gX, oQ, oR, gY, gZ, g0, dd, oS, g1, g2, oT, g3, g4, de, df int32
	var oU, tI, aR, aS, ay, u, aG, aH, oV, tJ, bh, tK, bi, oW, oX, g5 int32
	var oY, oZ, tL, tM, o0, tN, g6, G, tO, o1, o2, tP, o3, bj, g7, g8 int32
	var g9, o4, o5, tQ, ha, o6, o7, hb, g, x, v, h, q, s, hc, o8 int32
	var tR, tS, tT, o9, pa, tU, tV, pb, tW, tX, tY, tZ, t0, pc, t1, t2 int32
	var t3, pd, dg, pe, t4, t5, pf, t6, t7, t8, t9, ua, pg, ub, uc, ud int32
	var ph, pi, pj, pk, hd, pl, ue, bM, uf, pm, ug, he, pn, uh, po, pp int32
	var pq, hf, pr, ps, ui, hg, pt, uj, hh, pu, uk, pv, bN, bO, dh, aT int32
	var pw, px, di, py, pz, dj, pA, dk int32
	var pB, hi, ul, hj, pC, um, un, uo int64
	_, _, _, _, _, _, _, _ = rr, ru, r4, r7, sD, sG, te, th
	bP = 0
	pD = m.G0
	f = pD - 224
	m.G0 = f
	pE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bP < pE {
		dk = f
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 0
	if l3 != 0 {
		goto bp
	}
bq:
	if l1 < 0 {
		goto br
	}
	H = l1
bs:
	hk = H + 1
	if hk == 0 {
		R = 25542640
		goto T
	}
	m.StepsLeft = b - 1
	bQ = Fn1061(m, hk)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto U
	}
	hl = 0
	if base.B2i32(H == hl)|base.B2i32(H <= hl) != 0 {
		R = bQ
		goto T
	}
	base.MemoryCopy(m, bQ, l0, H)
	R = bQ
T:
	pG = 0
	*(*uint8)(unsafe.Add(a, uint32(H+R))) = uint8(pG)
	m.StepsLeft = b - 1
	i = Fn1061(m, 44)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto bt
	}
	if R == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	dk = f
H:
	m.G0 = dk + 224
	m.StepsLeft = b
	return
bp:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto bq
br:
	m.StepsLeft = b - 1
	pF = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	H = pF
	goto bs
bt:
	pB = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = pB
	bk = 25808048
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = pB
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bk
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if H < 2 {
		l = i
		goto y
	}
	ad = i + 32
	bR = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = bR << 2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	X = Fn1018(m, hn)
	a = m.M
	b = m.StepsLeft
	if H < X {
		goto z
	}
	if X < H {
		goto bv
	}
bw:
	if X == 0 {
		goto V
	}
	ho = X
	dl = hn
	dm = R
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if bS == 0 {
		goto by
	}
	if uint32((bl-65)&255) < 26 {
		goto bz
	}
	hp = bl
bA:
	hq = 255
	if uint32((bS-65)&hq) < 26 {
		goto bB
	}
	hr = bS
bC:
	if base.B2i32(bl == 0)|base.B2i32(hp&hq != hr) != 0 {
		goto z
	}
	dn = 1
	hs = ho - dn
	if hs != 0 {
		ho = hs
		dl = dl + dn
		dm = dm + dn
		goto bx
	}
V:
	Y = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[26])))
	m.StepsLeft = b - 1
	do = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	dp = H - X
	bT = do + dp
	if bT <= H {
		goto bD
	}
	if R != 25542640 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	dq = Fn1061(m, bT+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq == 0 {
		goto bG
	}
	dr = bT
	I = dq
bH:
	if (Y^I)&3 != 0 {
		goto bI
	}
	if Y&3 == 0 {
		aI = Y
		aU = I
		goto A
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ht)
	if ht == 0 {
		goto s
	}
	hu = 1
	hv = I + hu
	ds = Y + hu
	if ds&3 == 0 {
		goto bJ
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(hw)
	if hw == 0 {
		goto s
	}
	hx = 2
	hy = I + hx
	dt = Y + hx
	if dt&3 == 0 {
		goto bK
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(hz)
	if hz == 0 {
		goto s
	}
	du = 3
	hA = I + du
	dv = Y + du
	if dv&du == 0 {
		goto bL
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(hB)
	if hB == 0 {
		goto s
	}
	hC = 4
	aI = Y + hC
	aU = I + hC
A:
	bU = *(*int32)(unsafe.Add(a, uint32(aI)))
	hD = -2139062144
	if (16843008-bU|bU)&hD != hD {
		dy = aI
		bW = bU
		bX = aU
		goto W
	}
	hE = aI
	hF = bU
	dw = aU
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hF
	hG = 4
	hH = dw + hG
	dx = hE + hG
	bV = *(*int32)(unsafe.Add(a, uint32(dx)))
	hI = -2139062144
	if (16843008-bV|bV)&hI == hI {
		hE = dx
		hF = bV
		dw = hH
		goto bM
	}
	dy = dx
	bW = bV
	bX = hH
W:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(bW)
	if bW&255 == 0 {
		goto s
	}
	dz = dy + 1
	hJ = bX
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = 1
	hL = hJ + hK
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	*(*uint8)(unsafe.Add(a, uint32(hL))) = uint8(hM)
	if hM != 0 {
		dz = dz + hK
		hJ = hL
		goto bN
	}
s:
	if X != dr {
		goto bO
	}
	hN = X
bP:
	hO = X - do
	if X != 0 {
		b1 = I
		dE = hO
		goto X
	}
	hP = hN
	aV = I
	hQ = hO
bQ:
	bY = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = bY << 2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	bm = Fn1018(m, hS)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto Y
	}
	hT = bm
	dA = hS
	dB = aV
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if bZ == 0 {
		goto bT
	}
	if uint32((bn-65)&255) < 26 {
		goto bU
	}
	hU = bn
bV:
	hV = 255
	if uint32((bZ-65)&hV) < 26 {
		goto bW
	}
	hW = bZ
bX:
	if base.B2i32(bn == 0)|base.B2i32(hU&hV != hW) != 0 {
		goto I
	}
	dC = 1
	hX = hT - dC
	if hX != 0 {
		hT = hX
		dA = dA + dC
		dB = dB + dC
		goto bS
	}
Y:
	dD = bm + aV
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if hY != 0 {
		goto bY
	}
	hZ = 0
bZ:
	if hZ != 0 {
		goto I
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	b0 = Fn1018(m, h0)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto b0
	}
b1:
	h1 = b0 + aV
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if pL == 45 {
		goto b2
	}
	pM = 0
	*(*uint8)(unsafe.Add(a, uint32(h1))) = uint8(pM)
Z:
	b1 = aV
	dE = bm - b0
X:
	h3 = 0
	J = b1
	S = 129
	r = h3
	d = b1
	h4 = bP
	w = h3
	aq = bP
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = d + k
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	h5 = 0
	if base.B2i32(b2 == h5)|base.B2i32(b2 == 45) == h5 {
		goto b4
	}
	h6 = T + 1
	if b2 != 0 {
		goto b5
	}
	az = 0
b6:
	if S&1 == 0 {
		goto J
	}
	if k < 0 {
		goto b7
	}
	ar = k
b8:
	if 6 < uint32(ar-2) {
		goto J
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h7 = (pO&223 - 65) & 255
	if base.B2i32(ar == 1)|base.B2i32(25 < uint32(h7)) != 0 {
		aA = base.B2i32(uint32(h7) < 26)
		goto m
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h8 = (pP&223 - 65) & 255
	if base.B2i32(ar == 2)|base.B2i32(25 < uint32(h8)) != 0 {
		aA = base.B2i32(uint32(h8) < 26)
		goto m
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h9 = (pQ&223 - 65) & 255
	if base.B2i32(ar == 3)|base.B2i32(25 < uint32(h9)) != 0 {
		aA = base.B2i32(uint32(h9) < 26)
		goto m
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ia = (pR&223 - 65) & 255
	if base.B2i32(ar == 4)|base.B2i32(25 < uint32(ia)) != 0 {
		aA = base.B2i32(uint32(ia) < 26)
		goto m
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ib = (pS&223 - 65) & 255
	if base.B2i32(ar == 5)|base.B2i32(25 < uint32(ib)) != 0 {
		aA = base.B2i32(uint32(ib) < 26)
		goto m
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ic = (pT&223 - 65) & 255
	if base.B2i32(ar == 6)|base.B2i32(25 < uint32(ic)) != 0 {
		aA = base.B2i32(uint32(ic) < 26)
		goto m
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	id = (pU&223 - 65) & 255
	if base.B2i32(ar == 7)|base.B2i32(25 < uint32(id)) != 0 {
		aA = base.B2i32(uint32(id) < 26)
		goto m
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	aA = base.B2i32(uint32((pV&223-65)&255) < 26)
m:
	if aA == 0 {
		goto J
	}
	pW = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(pW)
	b3 = d
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32((dF-65)&255) < 26 {
		goto ca
	}
	dG = dF
cb:
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(dG)
	if dG&255 != 0 {
		b3 = b3 + 1
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	if k < 4 {
		goto cc
	}
	ie = 188
cd:
	aW = ie
	aX = aq
t:
	if az != 0 {
		J = T
		S = aW
		d = az
		aq = aX
		goto B
	}
	K = T
	L = r
	N = w
c:
	ka = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if ka == 0 {
		eD = K
		goto K
	}
	kb = 0
	if base.B2i32(L == kb)|base.B2i32(N == kb) != 0 {
		aK = K
		aB = ka
		goto p
	}
	qu = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(qu)
	cp = L
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if uint32((ep-65)&255) < 26 {
		goto cf
	}
	eq = ep
cg:
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(eq)
	if eq&255 != 0 {
		cp = cp + 1
		goto ce
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = L
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cq != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
L:
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 0
	ko = N
ci:
	if l3 == 0 {
		l = i
		goto y
	}
	qv = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ko + dE - qv
	l = i
y:
	qw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < qw {
		bN = f
		bO = l
		goto M
	}
	ku = 1
	qx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = 0
	kv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(qx != cy)+base.B2i32(kv != cy)|base.B2i32(qy != cy) == cy {
		goto cj
	}
	bu = kv
ck:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	kw = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if base.B2i32(eG == 0)|base.B2i32(eG != kw) != 0 {
		eK = eG
		eL = kw
		goto aa
	}
	eH = bu + 1
	eI = 25806913
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if cz == 0 {
		eK = cz
		eL = eJ
		goto aa
	}
	kx = 1
	if cz == eJ {
		eH = eH + kx
		eI = eI + kx
		goto cl
	}
	eK = cz
	eL = eJ
aa:
	if eK-eL == 0 {
		eM = ku
		goto ab
	}
	m.StepsLeft = b - 1
	ky = Fn1018(m, bu)
	a = m.M
	b = m.StepsLeft
	if ky <= 0 {
		eM = ku
		goto ab
	}
	qA = *(*int32)(unsafe.Add(a, uint32(l2)))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	m.StepsLeft = b - 1
	m.T0[qB].(func(*base.Module, int32, int32, int32))(m, l2, bu, ky)
	a = m.M
	b = m.StepsLeft
	eM = 0
ab:
	eN = *(*int32)(unsafe.Add(a, uint32(l+20)))
	m.StepsLeft = b - 1
	kz = Fn1018(m, eN)
	a = m.M
	b = m.StepsLeft
	if 0 < kz {
		goto cm
	}
	kB = eM
cn:
	eQ = *(*int32)(unsafe.Add(a, uint32(l+24)))
	m.StepsLeft = b - 1
	kC = Fn1018(m, eQ)
	a = m.M
	b = m.StepsLeft
	if kC <= 0 {
		cB = kB
		goto ac
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l2)))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+8))
	m.StepsLeft = b - 1
	m.T0[qJ].(func(*base.Module, int32, int32, int32))(m, l2, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	eR = 0
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if kD == eR {
		cB = eR
		goto ac
	}
	cA = kD
	eS = eQ + 1
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((cA-97)&255) < 26 {
		goto cp
	}
	kE = cA
cq:
	*(*uint8)(unsafe.Add(a, uint32(f)+160)) = uint8(kE)
	kF = 1
	qK = *(*int32)(unsafe.Add(a, uint32(l2)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+8))
	m.StepsLeft = b - 1
	m.T0[qL].(func(*base.Module, int32, int32, int32))(m, l2, f+160, kF)
	a = m.M
	b = m.StepsLeft
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if kG != 0 {
		cA = kG
		eS = eS + kF
		goto co
	}
	cB = eR
ac:
	eT = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if eT != 0 {
		goto cr
	}
	k4 = cB
cs:
	qT = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if qT != 0 {
		goto ct
	}
	qY = *(*int32)(unsafe.Add(a, uint32(l+36)))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(qY))))
	if qZ == 0 {
		dh = f
		aT = l
		goto N
	}
	k5 = 0
	q0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k5 < q0 {
		dh = f
		aT = l
		goto N
	}
	e6 = k5
cu:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+76)) = uint8(aL)
	k6 = 8
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = k6
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = f + 80
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aL
	if e6 == aL {
		goto cv
	}
	k7 = e6
	k8 = -1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = k8 + 1
	la = *(*int32)(unsafe.Add(a, uint32(k7)+8))
	if la != 0 {
		k7 = la
		k8 = k9
		goto cw
	}
	lb = 0
	cG = 1
	U = l2
	bw = aL
	e = l4
	c = f
	q1 = k9
	t = lb
	E = l
	e7 = lb
	q2 = f + 128
	q3 = f + 176
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if e9 == e8 {
		aC = e8
		bx = e8
		goto ad
	}
	lc = cG
	fa = e9
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = lc - 1
	if ld == 0 {
		goto cz
	}
	le = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	if le != 0 {
		lc = ld
		fa = le
		goto cy
	}
	fb = 0
cA:
	fc = e9
	lf = cG
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = lf - 1
	if lg == 0 {
		goto cC
	}
	lh = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	if lh != 0 {
		fc = lh
		lf = lg
		goto cB
	}
	aC = fb
	bx = 0
ad:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if q6 == 117 {
		goto cD
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	tC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bf == tC {
		goto cE
	}
cF:
	gP = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	ac = Fn1061(m, gP)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto ae
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(ac-4))))
	oG = 0
	if base.B2i32(tG&3 == oG)|base.B2i32(gP == oG) != 0 {
		goto ae
	}
	base.MemoryFill(m, ac, int32(0), gP)
ae:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = oH + 1
	tH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	oI = tH + oH<<2
	if ac != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(oI))) = 0
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	g = U
	x = bw
	v = e
	h = c
	q = t
	s = E
a:
	hc = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(x&1 == hc)|base.B2i32(hc < o8) != 0 {
		goto cH
	}
	tR = *(*int32)(unsafe.Add(a, uint32(g)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+8))
	m.StepsLeft = b - 1
	m.T0[tS].(func(*base.Module, int32, int32, int32))(m, g, 25808049, 6)
	a = m.M
	b = m.StepsLeft
	tT = *(*int32)(unsafe.Add(a, uint32(v)))
	o9 = tT
cI:
	if base.B2i32(q == hc)|base.B2i32(0 < o9) != 0 {
		goto ag
	}
	pa = 1
	tU = *(*int32)(unsafe.Add(a, uint32(g)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+8))
	m.StepsLeft = b - 1
	m.T0[tV].(func(*base.Module, int32, int32, int32))(m, g, 8572878, pa)
	a = m.M
	b = m.StepsLeft
	pb = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	tW = Fn1018(m, pb)
	a = m.M
	b = m.StepsLeft
	tX = *(*int32)(unsafe.Add(a, uint32(g)))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+8))
	m.StepsLeft = b - 1
	m.T0[tY].(func(*base.Module, int32, int32, int32))(m, g, pb, tW)
	a = m.M
	b = m.StepsLeft
	tZ = *(*int32)(unsafe.Add(a, uint32(g)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+8))
	m.StepsLeft = b - 1
	m.T0[t0].(func(*base.Module, int32, int32, int32))(m, g, 8573152, pa)
	a = m.M
	b = m.StepsLeft
	pc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	t1 = Fn1018(m, pc)
	a = m.M
	b = m.StepsLeft
	t2 = *(*int32)(unsafe.Add(a, uint32(g)))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+8))
	m.StepsLeft = b - 1
	m.T0[t3].(func(*base.Module, int32, int32, int32))(m, g, pc, t1)
	a = m.M
	b = m.StepsLeft
	pd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if pd == 0 {
		goto ag
	}
	dg = pd
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = 1
	t4 = *(*int32)(unsafe.Add(a, uint32(g)))
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+8))
	m.StepsLeft = b - 1
	m.T0[t5].(func(*base.Module, int32, int32, int32))(m, g, 8573190, pe)
	a = m.M
	b = m.StepsLeft
	pf = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.StepsLeft = b - 1
	t6 = Fn1018(m, pf)
	a = m.M
	b = m.StepsLeft
	t7 = *(*int32)(unsafe.Add(a, uint32(g)))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+8))
	m.StepsLeft = b - 1
	m.T0[t8].(func(*base.Module, int32, int32, int32))(m, g, pf, t6)
	a = m.M
	b = m.StepsLeft
	t9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+8))
	m.StepsLeft = b - 1
	m.T0[ua].(func(*base.Module, int32, int32, int32))(m, g, 8573152, pe)
	a = m.M
	b = m.StepsLeft
	pg = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	m.StepsLeft = b - 1
	ub = Fn1018(m, pg)
	a = m.M
	b = m.StepsLeft
	uc = *(*int32)(unsafe.Add(a, uint32(g)))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+8))
	m.StepsLeft = b - 1
	m.T0[ud].(func(*base.Module, int32, int32, int32))(m, g, pg, ub)
	a = m.M
	b = m.StepsLeft
	ph = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if ph != 0 {
		dg = ph
		goto cJ
	}
ag:
	pi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if 0 < pi {
		goto cK
	}
cL:
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if uh == 0 {
		goto ah
	}
	po = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if po == 25542640 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, po)
	a = m.M
	b = m.StepsLeft
ah:
	pp = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if 0 < pp {
		goto cM
	}
cN:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+76)))
	if uk == 0 {
		bN = h
		bO = s
		goto M
	}
	pv = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if pv == 25542640 {
		bN = h
		bO = s
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, pv)
	a = m.M
	b = m.StepsLeft
	bN = h
	bO = s
M:
	if bO == 0 {
		dk = bN
		goto H
	}
	dh = bN
	aT = bO
N:
	pw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if pw != 25542640 {
		goto cO
	}
cP:
	px = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	if px != 0 {
		goto cQ
	}
cR:
	pz = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if pz != 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	dk = dh
	goto H
ai:
	kq = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if kq != 0 {
		goto cU
	}
cV:
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ks != 0 {
		goto cW
	}
cX:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	eE = 0
	eF = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if base.B2i32(eF == eE)|base.B2i32(eF == 25542640) != 0 {
		l = eE
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, eF)
	a = m.M
	b = m.StepsLeft
	l = eE
	goto y
aj:
	m.StepsLeft = b - 1
	Fn1062(m, kp)
	a = m.M
	b = m.StepsLeft
	goto ai
z:
	if uint32(bR) < 48 {
		bR = bR + 2
		goto bu
	}
	hP = H
	aV = R
	hQ = bP
	goto bQ
bv:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(X+R))))
	if pH != 45 {
		goto z
	}
	goto bw
by:
	if bl == 0 {
		goto V
	}
	goto z
bz:
	hp = bl | 32
	goto bA
bB:
	hr = bS | 32
	goto bC
bG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	kp = 0
	goto aj
bD:
	dr = H
	I = R
	goto bH
bE:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto bF
bI:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dy = Y
	bW = pI
	bX = I
	goto W
bJ:
	aI = ds
	aU = hv
	goto A
bK:
	aI = dt
	aU = hy
	goto A
bL:
	aI = dv
	aU = hA
	goto A
bO:
	if dp != 0 {
		goto cY
	}
cZ:
	pJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bT+I))) = uint8(pJ)
	hN = dr
	goto bP
cY:
	base.MemoryCopy(m, do+I, l0+X, dp)
	goto cZ
c0:
	b1 = aV
	dE = hQ
	goto X
I:
	if uint32(bY) < 50 {
		bY = bY + 2
		goto bR
	}
	goto c0
bT:
	if bn == 0 {
		goto Y
	}
	goto I
bU:
	hU = bn | 32
	goto bV
bW:
	hW = bZ | 32
	goto bX
bY:
	hZ = base.B2i32(hY != 45)
	goto bZ
b0:
	pK = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, pK, h0, b0)
	goto b1
b2:
	h2 = hP - bm + 1
	if h2 == 0 {
		goto Z
	}
	base.MemoryCopy(m, h1, dD, h2)
	goto Z
c1:
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cu
	goto L
K:
	ko = eD
	goto ci
p:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = kn
	if base.B2i32(aB == kn)|base.B2i32(aB == 25542640) != 0 {
		eD = aK
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	eD = aK
	goto K
b4:
	k = k + 1
	goto b3
b5:
	az = h6
	goto b6
J:
	if S&2 == 0 {
		goto u
	}
	if k < 0 {
		goto c2
	}
	ig = k
c3:
	if ig != 3 {
		goto u
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 25 < uint32((pY&223-65)&255) {
		goto u
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 25 < uint32((pZ&223-65)&255) {
		goto u
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 25 < uint32((p0&223-65)&255) {
		goto u
	}
	p1 = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(p1)
	b4 = d
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if uint32((dH-65)&255) < 26 {
		goto c5
	}
	dI = dH
c6:
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(dI)
	if dI&255 != 0 {
		b4 = b4 + 1
		goto c4
	}
	ih = 2
	*(*int32)(unsafe.Add(a, uint32(i+8+aq<<(uint(ih)%32)))) = d
	if aq < ih {
		goto c7
	}
	ii = 188
c8:
	aW = ii
	aX = aq + 1
	goto t
b7:
	m.StepsLeft = b - 1
	pN = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	ar = pN
	goto b8
ca:
	dG = dF | 32
	goto cb
cc:
	ie = 190
	goto cd
u:
	if S&4 == 0 {
		goto q
	}
	if k < 0 {
		goto c9
	}
	ij = k
da:
	if ij != 4 {
		goto q
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 25 < uint32((p3&223-65)&255) {
		goto q
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 25 < uint32((p4&223-65)&255) {
		goto q
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 25 < uint32((p5&223-65)&255) {
		goto q
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 25 < uint32((p6&223-65)&255) {
		goto q
	}
	p7 = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(p7)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((dJ-97)&255) < 26 {
		goto db
	}
	ik = dJ
dc:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ik)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if il != 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	aW = 184
	aX = aq
	goto t
c2:
	m.StepsLeft = b - 1
	pX = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	ig = pX
	goto c3
c5:
	dI = dH | 32
	goto c6
c7:
	ii = 190
	goto c8
q:
	if S&8 == 0 {
		goto r
	}
	if k < 0 {
		goto df
	}
	io = k
dg:
	switch io - 2 {
	case 0:
		goto dh
	case 1:
		goto di
	default:
	}
r:
	if S&16 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	qf = Fn8654(m, d, k)
	a = m.M
	b = m.StepsLeft
	if qf == 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	au = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(l4)))
	iO = 0
	if au|base.B2i32(iO < iN) == iO {
		goto dl
	}
	if iN <= 0 {
		goto dm
	}
	if au == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
P:
	j9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if j9 != 25542640 {
		kp = j9
		goto aj
	}
	goto ai
c9:
	m.StepsLeft = b - 1
	p2 = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	ij = p2
	goto da
db:
	ik = dJ - 32
	goto dc
dd:
	b5 = il
	b6 = d + 2
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((b5-65)&255) < 26 {
		goto do
	}
	im = b5
dp:
	*(*uint8)(unsafe.Add(a, uint32(b6-1))) = uint8(im)
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if in != 0 {
		b5 = in
		b6 = b6 + 1
		goto dn
	}
	goto de
do:
	im = b5 | 32
	goto dp
ak:
	qe = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(qe)
	b7 = d
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if uint32((dK-97)&255) < 26 {
		goto dr
	}
	dL = dK
ds:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(dL)
	if dL&255 != 0 {
		b7 = b7 + 1
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	aW = 176
	aX = aq
	goto t
di:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((qb-48)&255) {
		goto r
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((qc-48)&255) {
		goto r
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((qd-48)&255) {
		goto r
	}
	goto ak
dh:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 25 < uint32((p9&223-65)&255) {
		goto r
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((qa&223-65)&255) < 26 {
		goto ak
	}
	goto r
df:
	m.StepsLeft = b - 1
	p8 = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	io = p8
	goto dg
dr:
	dL = dK - 32
	goto ds
O:
	if S&32 == 0 {
		goto Q
	}
	if k < 0 {
		goto dt
	}
	iV = k
du:
	if iV != 1 {
		goto Q
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dU = 255
	iW = 65
	if uint32((bo-iW)&dU) < 26 {
		goto dv
	}
	iX = bo
dw:
	if base.B2i32(10 <= uint32((bo-48)&dU))&base.B2i32(25 < uint32((bo&-33-iW)&dU))|base.B2i32(iX&255 == 120) != 0 {
		goto Q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if iY != 0 {
		goto dx
	}
	dX = J
dy:
	i4 = f + 160
	m.StepsLeft = b - 1
	bq = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	qm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if qm <= 0 {
		goto dz
	}
	if base.B2i32(bq == 0)|base.B2i32(bq == 25542640) != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
R:
	qn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < qn {
		goto P
	}
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(qo)
	cf = d
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if uint32((dZ-65)&255) < 26 {
		goto dB
	}
	d0 = dZ
dC:
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(d0)
	if d0&255 != 0 {
		cf = cf + 1
		goto dA
	}
	br = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(i6)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(i6))) = d
	if az != 0 {
		J = dX
		S = 64
		r = br
		d = az
		w = br
		goto B
	}
	K = dX
	L = br
	N = br
	goto c
dj:
	if h4&1 == 0 {
		goto O
	}
	ip = 0
	if k < ip {
		goto dD
	}
	as = k
dE:
	if 7 < uint32(as-1) {
		at = ip
		goto j
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ir = 255
	is = base.B2i32(uint32((iq-48)&ir) < 10) | base.B2i32(uint32((iq&223-65)&ir) < 26)
	if base.B2i32(is == 0)|base.B2i32(as == 1) != 0 {
		at = is
		goto j
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	iu = 255
	iv = base.B2i32(uint32((it-48)&iu) < 10) | base.B2i32(uint32((it&223-65)&iu) < 26)
	if base.B2i32(iv == 0)|base.B2i32(as == 2) != 0 {
		at = iv
		goto j
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ix = 255
	iy = base.B2i32(uint32((iw-48)&ix) < 10) | base.B2i32(uint32((iw&223-65)&ix) < 26)
	if base.B2i32(iy == 0)|base.B2i32(as == 3) != 0 {
		at = iy
		goto j
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	iA = 255
	iB = base.B2i32(uint32((iz-48)&iA) < 10) | base.B2i32(uint32((iz&223-65)&iA) < 26)
	if base.B2i32(iB == 0)|base.B2i32(as == 4) != 0 {
		at = iB
		goto j
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	iD = 255
	iE = base.B2i32(uint32((iC-48)&iD) < 10) | base.B2i32(uint32((iC&223-65)&iD) < 26)
	if base.B2i32(iE == 0)|base.B2i32(as == 5) != 0 {
		at = iE
		goto j
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	iG = 255
	iH = base.B2i32(uint32((iF-48)&iG) < 10) | base.B2i32(uint32((iF&223-65)&iG) < 26)
	if base.B2i32(iH == 0)|base.B2i32(as == 6) != 0 {
		at = iH
		goto j
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	iJ = 255
	iK = base.B2i32(uint32((iI-48)&iJ) < 10) | base.B2i32(uint32((iI&223-65)&iJ) < 26)
	if base.B2i32(iK == 0)|base.B2i32(as == 7) != 0 {
		at = iK
		goto j
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	iM = 255
	at = base.B2i32(uint32((iL-48)&iM) < 10) | base.B2i32(uint32((iL&223-65)&iM) < 26)
j:
	if at == 0 {
		goto O
	}
	goto dk
dD:
	m.StepsLeft = b - 1
	qg = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	as = qg
	goto dE
dl:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto P
dm:
	qh = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(qh)
	if d != 0 {
		goto dF
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	iP = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if iP == 0 {
		goto dH
	}
	b9 = iP
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	if base.B2i32(dO == 0)|base.B2i32(dO != iR) != 0 {
		dS = dO
		dT = iR
		goto al
	}
	iS = 1
	dP = d + iS
	dQ = iQ + iS
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if ca == 0 {
		dS = ca
		dT = dR
		goto al
	}
	iT = 1
	if ca == dR {
		dP = dP + iT
		dQ = dQ + iT
		goto dJ
	}
	dS = ca
	dT = dR
al:
	if dS-dT == 0 {
		goto dK
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if iU != 0 {
		b9 = iU
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = au
	aW = 176
	aX = aq
	goto t
dF:
	b8 = d
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((dM-97)&255) < 26 {
		goto dM
	}
	dN = dM
dN:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(dN)
	if dN&255 != 0 {
		b8 = b8 + 1
		goto dL
	}
	goto dG
dM:
	dN = dM - 32
	goto dN
dH:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	aW = 176
	aX = aq
	goto t
dK:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	K = J
	L = r
	N = w
	goto c
Q:
	if S&64 == 0 {
		goto d
	}
	if k < 0 {
		goto dO
	}
	av = k
dP:
	if 6 < uint32(av-2) {
		goto d
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i8 = 255
	if base.B2i32(10 <= uint32((i7-48)&i8))&base.B2i32(25 < uint32((i7&-33-65)&i8)) != 0 {
		goto d
	}
	if av == 1 {
		goto k
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ja = 255
	if base.B2i32(10 <= uint32((i9-48)&ja))&base.B2i32(25 < uint32((i9&-33-65)&ja)) != 0 {
		goto d
	}
	if av == 2 {
		goto k
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	jc = 255
	if base.B2i32(10 <= uint32((jb-48)&jc))&base.B2i32(25 < uint32((jb&-33-65)&jc)) != 0 {
		goto d
	}
	if av == 3 {
		goto k
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	je = 255
	if base.B2i32(10 <= uint32((jd-48)&je))&base.B2i32(25 < uint32((jd&-33-65)&je)) != 0 {
		goto d
	}
	if av == 4 {
		goto k
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	jg = 255
	if base.B2i32(10 <= uint32((jf-48)&jg))&base.B2i32(25 < uint32((jf&-33-65)&jg)) != 0 {
		goto d
	}
	if av == 5 {
		goto k
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ji = 255
	if base.B2i32(10 <= uint32((jh-48)&ji))&base.B2i32(25 < uint32((jh&-33-65)&ji)) != 0 {
		goto d
	}
	if av == 6 {
		goto k
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	jk = 255
	if base.B2i32(10 <= uint32((jj-48)&jk))&base.B2i32(25 < uint32((jj&-33-65)&jk)) != 0 {
		goto d
	}
	if av == 7 {
		goto k
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if uint32((jl-48)&255) < 10 {
		goto k
	}
	if 25 < uint32((jl&-33-65)&255) {
		goto d
	}
k:
	if r != 0 {
		goto dQ
	}
	d1 = d
dR:
	if az != 0 {
		S = 224
		r = d1
		d = az
		w = T
		goto B
	}
	K = J
	L = d1
	N = T
	goto c
dt:
	m.StepsLeft = b - 1
	qi = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	iV = qi
	goto du
dv:
	iX = bo | 32
	goto dw
dx:
	iZ = 0
	if base.B2i32(r == iZ)|base.B2i32(w == iZ) != 0 {
		aK = J
		aB = iY
		goto p
	}
	qj = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(qj)
	cb = r
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if uint32((dV-65)&255) < 26 {
		goto dT
	}
	dW = dV
dU:
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(dW)
	if dW&255 != 0 {
		cb = cb + 1
		goto dS
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = r
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cc != 0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	bp = 1
C:
	if bp == 0 {
		aK = J
		aB = Z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 0
	dX = w
	goto dy
dT:
	dW = dV | 32
	goto dU
dW:
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ce
	bp = 1
	goto C
dX:
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	bp = 1
	goto C
dV:
	i0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	qk = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.StepsLeft = b - 1
	i1 = Fn1015(m, i0, qk)
	a = m.M
	b = m.StepsLeft
	if !(0 <= i1) {
		*(*int32)(unsafe.Add(a, uint32(ad))) = Z
		*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cc
		bp = 1
		goto C
	}
	cd = cc
	i2 = i1
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i2 == 0 {
		goto dZ
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if ce != 0 {
		goto d0
	}
	goto dX
dZ:
	bp = 0
	goto C
d0:
	ql = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.StepsLeft = b - 1
	i3 = Fn1015(m, i0, ql)
	a = m.M
	b = m.StepsLeft
	if i3 < 0 {
		goto dW
	}
	cd = ce
	i2 = i3
	goto dY
dz:
	dY = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = 0
	if base.B2i32(dY == i5)|base.B2i32(dY == 25542640) == i5 {
		goto d1
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(i4))) = bq
	if bq != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto R
d1:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto d2
dB:
	d0 = dZ | 32
	goto dC
d:
	if base.B2i32(S&128 == 0)|base.B2i32(k != 1) != 0 {
		K = J
		L = r
		N = w
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((d2-65)&255) < 26 {
		goto d3
	}
	jm = d2
d4:
	if jm&255 != 120 {
		K = J
		L = r
		N = w
		goto c
	}
	jn = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if jn != 0 {
		goto d5
	}
	eh = J
d6:
	if b2 == 0 {
		goto d7
	}
	C = eh
	y = h6
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = aJ + y
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	jA = 0
	if base.B2i32(bt == jA)|base.B2i32(bt == 45) == jA {
		goto d9
	}
	jB = 25807613
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if jC == 0 {
		goto ea
	}
	ei = y + 1
	cn = jB
	ej = 7
	ek = jC
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = 0
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if base.B2i32(ej == jD)|(base.B2i32(ek != jE)|base.B2i32(jE == jD)) != 0 {
		jH = cn
		jI = ek
		goto ec
	}
	el = 1
	jF = cn + el
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if jG != 0 {
		ei = ei + el
		cn = jF
		ej = ej - el
		ek = jG
		goto eb
	}
	jH = jF
	jI = 0
ec:
	jJ = jH
	jK = jI
ed:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if jK-qr == 0 {
		goto ee
	}
	if aJ < 0 {
		goto ef
	}
	aw = aJ
eg:
	if 7 < uint32(aw-1) {
		D = C
		goto e
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	jQ = 255
	if base.B2i32(10 <= uint32((jP-48)&jQ))&base.B2i32(25 < uint32((jP&-33-65)&jQ)) != 0 {
		D = C
		goto e
	}
	jR = 1
	jS = bs + jR
	if aw == jR {
		goto n
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	jU = 255
	if base.B2i32(10 <= uint32((jT-48)&jU))&base.B2i32(25 < uint32((jT&-33-65)&jU)) != 0 {
		D = C
		goto e
	}
	if aw == 2 {
		goto n
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	jW = 255
	if base.B2i32(10 <= uint32((jV-48)&jW))&base.B2i32(25 < uint32((jV&-33-65)&jW)) != 0 {
		D = C
		goto e
	}
	if aw == 3 {
		goto n
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	jY = 255
	if base.B2i32(10 <= uint32((jX-48)&jY))&base.B2i32(25 < uint32((jX&-33-65)&jY)) != 0 {
		D = C
		goto e
	}
	if aw == 4 {
		goto n
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	j0 = 255
	if base.B2i32(10 <= uint32((jZ-48)&j0))&base.B2i32(25 < uint32((jZ&-33-65)&j0)) != 0 {
		D = C
		goto e
	}
	if aw == 5 {
		goto n
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	j2 = 255
	if base.B2i32(10 <= uint32((j1-48)&j2))&base.B2i32(25 < uint32((j1&-33-65)&j2)) != 0 {
		D = C
		goto e
	}
	if aw == 6 {
		goto n
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	j4 = 255
	if base.B2i32(10 <= uint32((j3-48)&j4))&base.B2i32(25 < uint32((j3&-33-65)&j4)) != 0 {
		D = C
		goto e
	}
	if aw == 7 {
		goto n
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	j6 = 255
	j7 = base.B2i32(uint32((j5-48)&j6) < 10) | base.B2i32(uint32((j5&223-65)&j6) < 26)
	if j7 != 0 {
		goto eh
	}
	em = C
ei:
	if j7 == 0 {
		D = em
		goto e
	}
	if bt != 0 {
		C = bs
		y = jS
		goto am
	}
	D = em
e:
	if D-az <= 0 {
		K = D
		L = r
		N = w
		goto c
	}
	qt = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(qt)
	j8 = d + k + 1
	co = j8
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if uint32((en-65)&255) < 26 {
		goto ek
	}
	eo = en
el:
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(eo)
	if eo&255 != 0 {
		co = co + 1
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = j8
	K = D
	L = r
	N = w
	goto c
dO:
	m.StepsLeft = b - 1
	qp = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	av = qp
	goto dP
dQ:
	d1 = r
	goto dR
d3:
	jm = d2 | 32
	goto d4
d5:
	jo = 0
	if base.B2i32(r == jo)|base.B2i32(w == jo) != 0 {
		aK = J
		aB = jn
		goto p
	}
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(qq)
	cg = r
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if uint32((d3-65)&255) < 26 {
		goto en
	}
	d4 = d3
eo:
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(d4)
	if d4&255 != 0 {
		cg = cg + 1
		goto em
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ch != 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
eq:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
an:
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 0
	eh = w
	goto d6
en:
	d4 = d3 | 32
	goto eo
er:
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cl
	goto an
ep:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	jp = *(*int32)(unsafe.Add(a, uint32(ch)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	if base.B2i32(d5 == 0)|base.B2i32(d5 != jq) != 0 {
		d9 = d5
		ea = jq
		goto ao
	}
	jr = 1
	d6 = ci + jr
	d7 = jp + jr
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if cj == 0 {
		d9 = cj
		ea = d8
		goto ao
	}
	js = 1
	if cj == d8 {
		d6 = d6 + js
		d7 = d7 + js
		goto es
	}
	d9 = cj
	ea = d8
ao:
	jt = d9 - ea
	if jt < 0 {
		goto et
	}
	ck = ch
	ju = jt
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ju == 0 {
		aK = J
		aB = ae
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if cl != 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ae
	goto eq
et:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ch
	goto an
ev:
	jv = *(*int32)(unsafe.Add(a, uint32(cl)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	if base.B2i32(eb == 0)|base.B2i32(eb != jw) != 0 {
		ef = eb
		eg = jw
		goto ap
	}
	jx = 1
	ec = ci + jx
	ed = jv + jx
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if cm == 0 {
		ef = cm
		eg = ee
		goto ap
	}
	jy = 1
	if cm == ee {
		ec = ec + jy
		ed = ed + jy
		goto ew
	}
	ef = cm
	eg = ee
ap:
	jz = ef - eg
	if jz < 0 {
		goto er
	}
	ck = cl
	ju = jz
	goto eu
d7:
	K = eh
	L = r
	N = w
	goto c
ex:
	D = aJ + y
	goto e
d9:
	aJ = aJ + 1
	goto d8
ea:
	jJ = jB
	jK = 0
	goto ed
ee:
	jL = aJ + y
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(jL))) = uint8(jM)
	if bt == jM {
		K = C
		L = r
		N = w
		goto c
	}
	jN = 1
	jO = jL + jN
	if jO != 0 {
		J = C
		S = 16
		d = jO
		h4 = jN
		goto B
	}
	K = C
	L = r
	N = w
	goto c
ef:
	m.StepsLeft = b - 1
	qs = Fn1018(m, y)
	a = m.M
	b = m.StepsLeft
	aw = qs
	goto eg
n:
	if bt != 0 {
		C = bs
		y = jS
		goto am
	}
	goto ex
eh:
	em = bs
	goto ei
ek:
	eo = en | 32
	goto el
cf:
	eq = ep | 32
	goto cg
ch:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	kc = *(*int32)(unsafe.Add(a, uint32(cq)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	if base.B2i32(er == 0)|base.B2i32(er != kd) != 0 {
		ev = er
		ew = kd
		goto aq
	}
	ke = 1
	es = cr + ke
	et = kc + ke
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if cs == 0 {
		ev = cs
		ew = eu
		goto aq
	}
	kf = 1
	if cs == eu {
		es = es + kf
		et = et + kf
		goto ey
	}
	ev = cs
	ew = eu
aq:
	kg = ev - ew
	if kg < 0 {
		goto ez
	}
	ct = cq
	kh = kg
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kh == 0 {
		aK = K
		aB = aa
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if cu != 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	goto L
ez:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cq
	goto L
eB:
	ki = *(*int32)(unsafe.Add(a, uint32(cu)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	if base.B2i32(ex == 0)|base.B2i32(ex != kj) != 0 {
		eB = ex
		eC = kj
		goto ar
	}
	kk = 1
	ey = cr + kk
	ez = ki + kk
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if cv == 0 {
		eB = cv
		eC = eA
		goto ar
	}
	kl = 1
	if cv == eA {
		ey = ey + kl
		ez = ez + kl
		goto eC
	}
	eB = cv
	eC = eA
ar:
	km = eB - eC
	if km < 0 {
		goto c1
	}
	ct = cu
	kh = km
	goto eA
cU:
	cw = kq
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cw != 25542640 {
		goto eE
	}
eF:
	if kr != 0 {
		cw = kr
		goto eD
	}
	goto cV
eE:
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto eF
cW:
	cx = ks
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if cx != 25542640 {
		goto eH
	}
eI:
	if kt != 0 {
		cx = kt
		goto eG
	}
	goto cX
eH:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto eI
cj:
	qz = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bu = qz
	goto ck
cm:
	qC = *(*int32)(unsafe.Add(a, uint32(l2)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+8))
	m.StepsLeft = b - 1
	m.T0[qD].(func(*base.Module, int32, int32, int32))(m, l2, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if uint32((eO-97)&255) < 26 {
		goto eJ
	}
	kA = eO
eK:
	*(*uint8)(unsafe.Add(a, uint32(f)+160)) = uint8(kA)
	eP = 1
	qE = *(*int32)(unsafe.Add(a, uint32(l2)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+8))
	m.StepsLeft = b - 1
	m.T0[qF].(func(*base.Module, int32, int32, int32))(m, l2, f+160, eP)
	a = m.M
	b = m.StepsLeft
	qG = *(*int32)(unsafe.Add(a, uint32(l2)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+8))
	m.StepsLeft = b - 1
	m.T0[qH].(func(*base.Module, int32, int32, int32))(m, l2, eN+eP, kz-eP)
	a = m.M
	b = m.StepsLeft
	kB = 0
	goto cn
eJ:
	kA = eO - 32
	goto eK
cp:
	kE = cA - 32
	goto cq
cr:
	bv = eT
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if kH != 0 {
		goto eM
	}
eN:
	kN = eT
	kO = 0
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = kO + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	if kQ != 0 {
		kN = kQ
		kO = kP
		goto eO
	}
	kR = 0
	if kC <= kR {
		goto eP
	}
	kS = cB
eQ:
	kT = kR
	e2 = 1
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 0
	kU = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if kU == e3 {
		cE = e3
		goto as
	}
	e4 = kU
	kV = e2
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = kV - 1
	if kW == 0 {
		goto eT
	}
	kX = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if kX != 0 {
		e4 = kX
		kV = kW
		goto eS
	}
	cE = e3
as:
	qP = *(*int32)(unsafe.Add(a, uint32(l2)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+8))
	m.StepsLeft = b - 1
	m.T0[qQ].(func(*base.Module, int32, int32, int32))(m, l2, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if kY != 0 {
		goto eU
	}
eV:
	k2 = 1
	k3 = kT + k2
	if kP != k3 {
		kT = k3
		e2 = e2 + k2
		goto eR
	}
	k4 = kS
	goto cs
eM:
	cC = kH
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bv)))
	eV = *(*int32)(unsafe.Add(a, uint32(cC)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if base.B2i32(eW == 0)|base.B2i32(eW != kI) != 0 {
		e0 = eW
		e1 = kI
		goto at
	}
	kJ = 1
	eX = eU + kJ
	eY = eV + kJ
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if cD == 0 {
		e0 = cD
		e1 = eZ
		goto at
	}
	kK = 1
	if cD == eZ {
		eX = eX + kK
		eY = eY + kK
		goto eX
	}
	e0 = cD
	e1 = eZ
at:
	if 0 < e0-e1 {
		goto eY
	}
eZ:
	kL = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if kL != 0 {
		cC = kL
		goto eW
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if kM != 0 {
		bv = kM
		goto eL
	}
	goto eN
eY:
	*(*int32)(unsafe.Add(a, uint32(bv))) = eV
	*(*int32)(unsafe.Add(a, uint32(cC))) = eU
	goto eZ
eP:
	qM = *(*int32)(unsafe.Add(a, uint32(l2)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+8))
	m.StepsLeft = b - 1
	m.T0[qN].(func(*base.Module, int32, int32, int32))(m, l2, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	kS = 0
	goto eQ
eT:
	qO = *(*int32)(unsafe.Add(a, uint32(e4)))
	cE = qO
	goto as
eU:
	cF = kY
	e5 = cE + 1
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((cF-97)&255) < 26 {
		goto e1
	}
	kZ = cF
e2:
	*(*uint8)(unsafe.Add(a, uint32(f)+160)) = uint8(kZ)
	k0 = 1
	qR = *(*int32)(unsafe.Add(a, uint32(l2)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+8))
	m.StepsLeft = b - 1
	m.T0[qS].(func(*base.Module, int32, int32, int32))(m, l2, f+160, k0)
	a = m.M
	b = m.StepsLeft
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if k1 != 0 {
		cF = k1
		e5 = e5 + k0
		goto e0
	}
	goto eV
e1:
	kZ = cF - 32
	goto e2
ct:
	if k4 != 0 {
		goto e3
	}
e4:
	qW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < qW {
		dh = f
		aT = l
		goto N
	}
	qX = *(*int32)(unsafe.Add(a, uint32(l)+32))
	e6 = qX
	goto cu
e3:
	qU = *(*int32)(unsafe.Add(a, uint32(l2)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+8))
	m.StepsLeft = b - 1
	m.T0[qV].(func(*base.Module, int32, int32, int32))(m, l2, 25806912, 3)
	a = m.M
	b = m.StepsLeft
	goto e4
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = hb
	g = U
	x = V
	v = e
	h = c
	q = t
	s = E
	goto a
e5:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	g = aR
	x = aS
	v = ay
	h = u
	q = G
	s = aH
	goto a
e6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = U
	x = bw
	v = e
	h = c
	q = t
	s = E
	goto a
au:
	oV = *(*int32)(unsafe.Add(a, uint32(aH+36)))
	m.StepsLeft = b - 1
	tJ = Fn1018(m, oV)
	a = m.M
	b = m.StepsLeft
	if tJ <= 0 {
		g = aR
		x = aS
		v = ay
		h = u
		q = aG
		s = aH
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)+72))
	tK = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if bh == tK {
		goto e7
	}
e8:
	g6 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	G = Fn1061(m, g6)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto av
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(G-4))))
	o1 = 0
	if base.B2i32(tO&3 == o1)|base.B2i32(g6 == o1) != 0 {
		goto av
	}
	base.MemoryFill(m, G, int32(0), g6)
av:
	o2 = *(*int32)(unsafe.Add(a, uint32(u)+64))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = o2 + 1
	tP = *(*int32)(unsafe.Add(a, uint32(u)+68))
	o3 = tP + o2<<2
	if G != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(o3))) = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 7
	g = aR
	x = aS
	v = ay
	h = u
	q = aG
	s = aH
	goto a
cv:
	aR = l2
	aS = aL
	ay = l4
	u = f
	aG = 0
	aH = l
	goto au
fa:
	tI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < tI {
		g = U
		x = de
		v = e
		h = c
		q = df
		s = E
		goto a
	}
	aR = U
	aS = de
	ay = e
	u = c
	aG = df
	aH = E
	goto au
cz:
	q4 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = q4
	goto cA
cC:
	q5 = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	aC = fb
	bx = q5
	goto ad
ax:
	oU = 1
	if q1 != e7 {
		cG = cG + oU
		bw = de
		t = df
		e7 = e7 + oU
		goto cx
	}
	goto fa
cD:
	q7 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	li = 0
	lj = base.B2i32(q7 != li) | bw
	q8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if li < q8 {
		goto fb
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = aM
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(aM)
	lk = 8
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = lk
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = q3
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aM
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = lk
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = q2
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aM
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if ll == aM {
		goto fc
	}
	aD = 0
	cH = ll
	O = bx
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 0
	lm = cH
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = lm & 255
	lo = 0
	if base.B2i32(ln == lo)|base.B2i32(ln == 45) == lo {
		goto ff
	}
	lq = 255
	if base.B2i32(9 < uint32((cH-48)&lq))&base.B2i32(26 <= uint32((cH&223-65)&lq))|base.B2i32(af != 2) != 0 {
		goto ay
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if uint32((ra&223-91)&255) <= 229 {
		goto ay
	}
	ab = O
	cM = aD
fg:
	if cM == 0 {
		goto fh
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	rF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a2 == rF {
		goto fi
	}
fj:
	fz = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	z = Fn1061(m, fz)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto az
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(z-4))))
	mh = 0
	if base.B2i32(rJ&3 == mh)|base.B2i32(fz == mh) != 0 {
		goto az
	}
	base.MemoryFill(m, z, int32(0), fz)
az:
	mi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mi + 1
	rK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mj = rK + mi<<2
	if z == 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(mj))) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a4 == rL {
		goto fl
	}
fm:
	m.StepsLeft = b - 1
	j = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto fn
	}
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = mr
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(mr)
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 9
	ms = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ms + 1
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(rQ+ms<<2))) = j
	cN = cM
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if cM != cN {
		goto fp
	}
fq:
	ax = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ax != 0 {
		goto fr
	}
	bA = 0
fs:
	fB = m.G0
	ai = fB + -64
	m.G0 = ai
	rZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < rZ {
		goto g
	}
	mv = 0
	if ax|base.B2i32(bA == mv) != 0 {
		goto ft
	}
	mw = mv
fu:
	if mw == 0 {
		goto fv
	}
	if bA < 0 {
		goto fw
	}
	aj = bA
fx:
	if aj <= 0 {
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+52))
	mx = fC + bB
	if mx == ax {
		goto fy
	}
	if base.B2i32(uint32(ax) < uint32(fC))|base.B2i32(uint32(mx) <= uint32(ax)) != 0 {
		goto aA
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aj < r3-bB {
		goto aA
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+60)) = fD
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ai)+16)) = uint16(fD)
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = fB + -47
	m.StepsLeft = b - 1
	r4 = Fn8440(m, fB+-56, ax, aj, e)
	a = m.M
	b = m.StepsLeft
	r5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	r6 = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	m.StepsLeft = b - 1
	r7 = Fn8440(m, j, r5, r6, e)
	a = m.M
	b = m.StepsLeft
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if r8 == fD {
		goto g
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if mz == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, mz)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = ai - -64
	if mt != 0 {
		cN = mt
		goto fo
	}
	mC = 0
	sf = *(*int32)(unsafe.Add(a, uint32(e)))
	if mC < sf {
		aN = ab
		a6 = mC
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 25807594
	sg = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = sg
	mD = 1
	fE = c + 212
	cO = *(*int32)(unsafe.Add(a, uint32(fE)))
	if cO != 0 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(fE))) = z
	bC = 1
D:
	if bC != 0 {
		aN = ab
		a6 = mD
		goto v
	}
	P = ab
	Q = mD
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	aN = P
	a6 = 0
v:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 0 < mI {
		goto fA
	}
fB:
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if sl == 0 {
		goto aB
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if mO == 25542640 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, mO)
	a = m.M
	b = m.StepsLeft
aB:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if 0 < mP {
		goto fC
	}
fD:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if sp == 0 {
		goto aC
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if mV == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, mV)
	a = m.M
	b = m.StepsLeft
aC:
	cR = 0
	if a6 == cR {
		c9 = cR
		da = t
		goto aD
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if aN != 0 {
		goto fE
	}
	gw = cR
	gx = mW
fF:
	if gx == 0 {
		c9 = gw
		da = t
		goto aD
	}
	aP = gx
	aQ = t
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ == 0 {
		goto fH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	oq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(oq))))
	if base.B2i32(gy == 0)|base.B2i32(gy != or) != 0 {
		gC = gy
		gD = or
		goto aE
	}
	os = 1
	gz = c5 + os
	gA = oq + os
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if c6 == 0 {
		gC = c6
		gD = gB
		goto aE
	}
	ot = 1
	if c6 == gB {
		gz = gz + ot
		gA = gA + ot
		goto fI
	}
	gC = c6
	gD = gB
aE:
	ou = gC - gD
	if ou < 0 {
		goto fJ
	}
	gE = aQ
	ov = ou
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ov == 0 {
		gN = aQ
		goto fL
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	if c7 != 0 {
		goto fM
	}
fN:
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = aP
	gL = c7
	gM = aQ
aF:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gL
	gN = gM
fL:
	if op != 0 {
		aP = op
		aQ = gN
		goto fG
	}
	c9 = gw
	da = gN
aD:
	tB = *(*int32)(unsafe.Add(a, uint32(e)))
	if tB <= 0 {
		de = c9
		df = da
		goto ax
	}
	g = U
	x = c9
	v = e
	h = c
	q = da
	s = E
	goto a
fb:
	g = U
	x = lj
	v = e
	h = c
	q = t
	s = E
	goto a
fc:
	aN = aM
	a6 = 1
	goto v
ff:
	lp = 1
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(af+O+lp))))
	af = af + lp
	lm = q9
	goto fe
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+120))
	rb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aY == rb {
		goto fO
	}
fP:
	m.StepsLeft = b - 1
	aE = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto fQ
	}
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	lA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = lA + 1
	rg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(rg+lA<<2))) = aE
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	rh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if a0 == rh {
		goto fR
	}
fS:
	m.StepsLeft = b - 1
	p = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto fT
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = cI
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 9
	ff = m.G0
	ag = ff + -64
	m.G0 = ag
	rm = *(*int32)(unsafe.Add(a, uint32(e)))
	if cI < rm {
		goto h
	}
	lK = 0
	if O|base.B2i32(af == lK) != 0 {
		goto fU
	}
	lL = lK
fV:
	if lL == 0 {
		goto fW
	}
	if af < 0 {
		goto fX
	}
	ah = af
fY:
	if ah <= 0 {
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	by = *(*int32)(unsafe.Add(a, uint32(p)+52))
	lM = fg + by
	if lM == O {
		goto fZ
	}
	if base.B2i32(uint32(O) < uint32(fg))|base.B2i32(uint32(lM) <= uint32(O)) != 0 {
		goto aG
	}
	rq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah < rq-by {
		goto aG
	}
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+60)) = fh
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ag)+16)) = uint16(fh)
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ff + -47
	m.StepsLeft = b - 1
	rr = Fn8440(m, ff+-56, O, ah, e)
	a = m.M
	b = m.StepsLeft
	rs = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	m.StepsLeft = b - 1
	ru = Fn8440(m, p, rs, rt, e)
	a = m.M
	b = m.StepsLeft
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if rv == fh {
		goto h
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if lO == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, lO)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ag - -64
	lR = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = lR + 1
	rC = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(rC+lR<<2))) = p
	rD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < rD {
		goto f0
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	if aD == 0 {
		goto f1
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aD)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	if base.B2i32(fi == 0)|base.B2i32(fi != lT) != 0 {
		fm = fi
		fn = lT
		goto aH
	}
	lU = 1
	fj = bz + lU
	fk = lS + lU
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if cJ == 0 {
		fm = cJ
		fn = fl
		goto aH
	}
	lV = 1
	if cJ == fl {
		fj = fj + lV
		fk = fk + lV
		goto f2
	}
	fm = cJ
	fn = fl
aH:
	lW = fm - fn
	if lW < 0 {
		goto f3
	}
	fo = aD
	lX = lW
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lX == 0 {
		fx = aD
		goto f5
	}
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if cK != 0 {
		goto f6
	}
f7:
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = aE
	fv = aD
	fw = cK
aI:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = fw
	fx = fv
f5:
	l8 = 0
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(af+O))))
	l9 = O + base.B2i32(rE != l8) + af
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	if ma != 0 {
		aD = fx
		cH = ma
		O = l9
		goto fd
	}
	ab = l8
	cM = fx
	goto fg
fO:
	lr = 0
	ls = 7
	if aY == 8 {
		goto f8
	}
	aZ = aY << 1
f9:
	if aZ <= 0 {
		P = lr
		Q = ls
		goto b
	}
	lt = aZ << 2
	if lt == 0 {
		goto ga
	}
	m.StepsLeft = b - 1
	lu = Fn1061(m, lt)
	a = m.M
	b = m.StepsLeft
	if lu == 0 {
		P = lr
		Q = ls
		goto b
	}
	fd = lu
gb:
	if aY <= 0 {
		goto aJ
	}
	if uint32(aY) < uint32(aZ) {
		goto gc
	}
	lv = aZ
gd:
	lw = lv << 2
	if lw == 0 {
		goto aJ
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c)+116))
	base.MemoryCopy(m, fd, rc, lw)
aJ:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if rd == 0 {
		goto aK
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if lx == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, lx)
	a = m.M
	b = m.StepsLeft
aK:
	re = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(re)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = fd
	goto fP
f8:
	aZ = 32
	goto f9
ga:
	fd = 25542640
	goto gb
gc:
	lv = aY
	goto gd
fQ:
	ly = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ly + 1
	lz = 0
	rf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(rf+ly<<2))) = lz
	P = lz
	Q = 7
	goto b
fR:
	lB = 0
	lC = 7
	if a0 == 8 {
		goto ge
	}
	a1 = a0 << 1
gf:
	if a1 <= 0 {
		P = lB
		Q = lC
		goto b
	}
	lD = a1 << 2
	if lD == 0 {
		goto gg
	}
	m.StepsLeft = b - 1
	lE = Fn1061(m, lD)
	a = m.M
	b = m.StepsLeft
	if lE == 0 {
		P = lB
		Q = lC
		goto b
	}
	fe = lE
gh:
	if a0 <= 0 {
		goto aL
	}
	if uint32(a0) < uint32(a1) {
		goto gi
	}
	lF = a1
gj:
	lG = lF << 2
	if lG == 0 {
		goto aL
	}
	ri = *(*int32)(unsafe.Add(a, uint32(c)+164))
	base.MemoryCopy(m, fe, ri, lG)
aL:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if rj == 0 {
		goto aM
	}
	lH = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if lH == 25542640 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, lH)
	a = m.M
	b = m.StepsLeft
aM:
	rk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(rk)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fe
	goto fS
ge:
	a1 = 32
	goto gf
gg:
	fe = 25542640
	goto gh
gi:
	lF = a0
	goto gj
fT:
	lI = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = lI + 1
	lJ = 0
	rl = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(rl+lI<<2))) = lJ
	P = lJ
	Q = 7
	goto b
fU:
	lL = base.B2i32(-1 <= af)
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto h
fX:
	m.StepsLeft = b - 1
	rn = Fn1018(m, O)
	a = m.M
	b = m.StepsLeft
	ah = rn
	goto fY
fZ:
	ro = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(ro-by <= ah) {
		lN = ah + by
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = lN
		rp = 0
		*(*uint8)(unsafe.Add(a, uint32(lN+fg))) = uint8(rp)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto h
aG:
	lP = 0
	m.StepsLeft = b - 1
	rw = Fn8438(m, p, ah+by+1, lP, e)
	a = m.M
	b = m.StepsLeft
	if rw == lP {
		goto h
	}
	if ah != 0 {
		goto gk
	}
gl:
	rz = *(*int32)(unsafe.Add(a, uint32(p)+52))
	lQ = rz + ah
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = lQ
	rA = *(*int32)(unsafe.Add(a, uint32(p)))
	rB = 0
	*(*uint8)(unsafe.Add(a, uint32(rA+lQ))) = uint8(rB)
	goto h
gk:
	rx = *(*int32)(unsafe.Add(a, uint32(p)))
	ry = *(*int32)(unsafe.Add(a, uint32(p)+52))
	base.MemoryCopy(m, rx+ry, O, ah)
	goto gl
f0:
	aN = 0
	a6 = cI
	goto v
f1:
	fv = aE
	fw = 0
	goto aI
f3:
	fv = aE
	fw = aD
	goto aI
f6:
	lY = *(*int32)(unsafe.Add(a, uint32(cK)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	if base.B2i32(fp == 0)|base.B2i32(fp != lZ) != 0 {
		ft = fp
		fu = lZ
		goto aN
	}
	l5 = 1
	fq = bz + l5
	fr = lY + l5
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if cL == 0 {
		ft = cL
		fu = fs
		goto aN
	}
	l6 = 1
	if cL == fs {
		fq = fq + l6
		fr = fr + l6
		goto gm
	}
	ft = cL
	fu = fs
aN:
	l7 = ft - fu
	if 0 <= l7 {
		fo = cK
		lX = l7
		goto f4
	}
	goto f7
fh:
	aN = ab
	a6 = 1
	goto v
fi:
	mb = 7
	if a2 == 8 {
		goto gn
	}
	a3 = a2 << 1
gp:
	if a3 <= 0 {
		P = ab
		Q = mb
		goto b
	}
	mc = a3 << 2
	if mc == 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	md = Fn1061(m, mc)
	a = m.M
	b = m.StepsLeft
	if md == 0 {
		P = ab
		Q = mb
		goto b
	}
	fy = md
gr:
	if a2 <= 0 {
		goto aO
	}
	if uint32(a2) < uint32(a3) {
		goto gs
	}
	me = a3
gt:
	mf = me << 2
	if mf == 0 {
		goto aO
	}
	rG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryCopy(m, fy, rG, mf)
aO:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if rH == 0 {
		goto aP
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if mg == 25542640 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, mg)
	a = m.M
	b = m.StepsLeft
aP:
	rI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(rI)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fy
	goto fj
gn:
	a3 = 32
	goto gp
gq:
	fy = 25542640
	goto gr
gs:
	me = a2
	goto gt
fk:
	*(*int32)(unsafe.Add(a, uint32(mj))) = 0
	P = ab
	Q = 7
	goto b
fl:
	mk = 7
	if a4 == 8 {
		goto gu
	}
	a5 = a4 << 1
gv:
	if a5 <= 0 {
		P = ab
		Q = mk
		goto b
	}
	ml = a5 << 2
	if ml == 0 {
		goto gw
	}
	m.StepsLeft = b - 1
	mm = Fn1061(m, ml)
	a = m.M
	b = m.StepsLeft
	if mm == 0 {
		P = ab
		Q = mk
		goto b
	}
	fA = mm
gx:
	if a4 <= 0 {
		goto aQ
	}
	if uint32(a4) < uint32(a5) {
		goto gy
	}
	mn = a5
gz:
	mo = mn << 2
	if mo == 0 {
		goto aQ
	}
	rM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, fA, rM, mo)
aQ:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if rN == 0 {
		goto aR
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if mp == 25542640 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1062(m, mp)
	a = m.M
	b = m.StepsLeft
aR:
	rO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(rO)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fA
	goto fm
gu:
	a5 = 32
	goto gv
gw:
	fA = 25542640
	goto gx
gy:
	mn = a4
	goto gz
fn:
	mq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mq + 1
	rP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(rP+mq<<2))) = 0
	P = ab
	Q = 7
	goto b
fp:
	rR = 45
	rS = *(*int32)(unsafe.Add(a, uint32(j)+52))
	m.StepsLeft = b - 1
	rT = Fn8438(m, j, rS+2, 0, e)
	a = m.M
	b = m.StepsLeft
	if rT != 0 {
		goto gA
	}
gB:
	goto fq
gA:
	mu = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = mu + 1
	rU = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(mu+rU))) = uint8(rR)
	rV = *(*int32)(unsafe.Add(a, uint32(j)))
	rW = *(*int32)(unsafe.Add(a, uint32(j)+52))
	rX = 0
	*(*uint8)(unsafe.Add(a, uint32(rV+rW))) = uint8(rX)
	goto gB
fr:
	m.StepsLeft = b - 1
	rY = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	bA = rY
	goto fs
ft:
	mw = base.B2i32(-1 <= bA)
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto g
fw:
	m.StepsLeft = b - 1
	r0 = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	aj = r0
	goto fx
fy:
	r1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(r1-bB <= aj) {
		my = aj + bB
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = my
		r2 = 0
		*(*uint8)(unsafe.Add(a, uint32(my+fC))) = uint8(r2)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto g
aA:
	mA = 0
	m.StepsLeft = b - 1
	r9 = Fn8438(m, j, aj+bB+1, mA, e)
	a = m.M
	b = m.StepsLeft
	if r9 == mA {
		goto g
	}
	if aj != 0 {
		goto gC
	}
gD:
	sc = *(*int32)(unsafe.Add(a, uint32(j)+52))
	mB = sc + aj
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = mB
	sd = *(*int32)(unsafe.Add(a, uint32(j)))
	se = 0
	*(*uint8)(unsafe.Add(a, uint32(sd+mB))) = uint8(se)
	goto g
gC:
	sa = *(*int32)(unsafe.Add(a, uint32(j)))
	sb = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, sa+sb, ax, aj)
	goto gD
gE:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cQ
	bC = 1
	goto D
gF:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	bC = 1
	goto D
fz:
	mE = *(*int32)(unsafe.Add(a, uint32(z)))
	sh = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.StepsLeft = b - 1
	mF = Fn1015(m, mE, sh)
	a = m.M
	b = m.StepsLeft
	if !(0 <= mF) {
		*(*int32)(unsafe.Add(a, uint32(fE))) = z
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = cO
		bC = 1
		goto D
	}
	cP = cO
	mG = mF
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mG == 0 {
		goto gH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if cQ != 0 {
		goto gI
	}
	goto gF
gH:
	bC = 0
	goto D
gI:
	si = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.StepsLeft = b - 1
	mH = Fn1015(m, mE, si)
	a = m.M
	b = m.StepsLeft
	if mH < 0 {
		goto gE
	}
	cP = cQ
	mG = mH
	goto gG
fA:
	mJ = 0
	fF = mJ
	mK = mJ
	mL = mI
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	fG = *(*int32)(unsafe.Add(a, uint32(sj+fF)))
	mM = 0
	if base.B2i32(fG == mM)|base.B2i32(fG == 25542640) == mM {
		goto gK
	}
	fH = mL
gL:
	mN = mK + 1
	if mN < fH {
		fF = fF + 4
		mK = mN
		mL = fH
		goto gJ
	}
	goto fB
gK:
	m.StepsLeft = b - 1
	Fn1062(m, fG)
	a = m.M
	b = m.StepsLeft
	sk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fH = sk
	goto gL
fC:
	mQ = 0
	fI = mQ
	mR = mP
	mS = mQ
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bD = *(*int32)(unsafe.Add(a, uint32(sm+fI)))
	if bD != 0 {
		goto gN
	}
	fJ = mR
gO:
	mU = mS + 1
	if mU < fJ {
		fI = fI + 4
		mR = fJ
		mS = mU
		goto gM
	}
	goto fD
gN:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+8)))
	if sn == 0 {
		goto aS
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if mT == 25542640 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn1062(m, mT)
	a = m.M
	b = m.StepsLeft
aS:
	if bD != 25542640 {
		goto gP
	}
gQ:
	so = *(*int32)(unsafe.Add(a, uint32(c)+160))
	fJ = so
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto gQ
fE:
	cS = 0
	ak = aN
	V = cR
	al = mW
	F = cS
	A = cS
	cT = cS
	am = cS
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bE == 0 {
		goto gS
	}
	aF = 0
	mY = bE
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = mY & 255
	mZ = 0
	if base.B2i32(cU == mZ)|base.B2i32(cU == 45) == mZ {
		goto gU
	}
	m1 = 255
	if base.B2i32(25 < uint32((bE&223-65)&m1))&base.B2i32(10 <= uint32((bE-48)&m1))|base.B2i32(aF != 2) != 0 {
		goto aT
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if uint32((sr&223-91)&255) < 230 {
		goto aT
	}
	if F != 0 {
		goto gV
	}
	fK = A
	fL = 2
	fM = am
	fN = ak
aU:
	ok = ak + base.B2i32(cU != 0) + aF
	gu = V
	gv = al
	ol = fK
	om = fN
	on = fL
	oo = fM
gW:
	if bE != 0 {
		ak = ok
		V = gu
		al = gv
		F = om
		A = ol
		cT = on
		am = oo
		goto gR
	}
	gw = gu
	gx = gv
	goto fF
aV:
	if cT != 2 {
		goto gX
	}
	hi = base.I64_extend_i32_u(F) | 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = hi
	m.StepsLeft = b - 1
	ss = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if ss == 0 {
		goto aW
	}
	st = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m4 = Fn8593(m, st, c+160)
	a = m.M
	b = m.StepsLeft
	if m4 == 0 {
		goto aW
	}
	ul = *(*int64)(unsafe.Add(a, uint32(m4)))
	hj = ul
aX:
	m9 = base.I32_wrap_i64(hj)
	if F != m9 {
		W = m9
		goto aY
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	su = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a7 == su {
		goto gY
	}
gZ:
	m.StepsLeft = b - 1
	n = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g0
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = fQ
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 9
	a9 = 2
	fR = m.G0
	an = fR + -64
	m.G0 = an
	sz = *(*int32)(unsafe.Add(a, uint32(e)))
	if fQ < sz {
		goto l
	}
	if F|0 != 0 {
		goto g1
	}
	nh = 0
g2:
	if nh == 0 {
		goto g3
	}
	fS = *(*int32)(unsafe.Add(a, uint32(n)))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+52))
	ni = fS + bF
	if ni == F {
		goto g4
	}
	if base.B2i32(uint32(F) < uint32(fS))|base.B2i32(uint32(ni) <= uint32(F)) != 0 {
		goto aZ
	}
	sC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a9 < sC-bF {
		goto aZ
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = fT
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(an)+16)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = fR + -47
	m.StepsLeft = b - 1
	sD = Fn8440(m, fR+-56, F, a9, e)
	a = m.M
	b = m.StepsLeft
	sE = *(*int32)(unsafe.Add(a, uint32(an)+8))
	sF = *(*int32)(unsafe.Add(a, uint32(an)+60))
	m.StepsLeft = b - 1
	sG = Fn8440(m, n, sE, sF, e)
	a = m.M
	b = m.StepsLeft
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if sH == fT {
		goto l
	}
	nk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if nk == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, nk)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = an - -64
	nn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nn + 1
	sO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(sO+nn<<2))) = n
	sP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < sP {
		g = U
		x = V
		v = e
		h = c
		q = t
		s = E
		goto a
	}
	no = *(*int32)(unsafe.Add(a, uint32(n)))
	if no == 0 {
		goto g5
	}
	cV = no
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if uint32((fU-65)&255) < 26 {
		goto g7
	}
	fV = fU
g8:
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(fV)
	if fV&255 != 0 {
		cV = cV + 1
		goto g6
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(n)))
	W = sQ
aY:
	if A == 0 {
		goto g9
	}
	m.StepsLeft = b - 1
	sR = Fn1018(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = sR
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = W
	pC = base.I64_extend_i32_u(A) | base.I64_extend_i32_u(am)<<32
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = pC
	*(*int64)(unsafe.Add(a, uint32(c))) = pC
	um = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = um
	bG = c + 160
	m.StepsLeft = b - 1
	sS = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if sS == 0 {
		goto f
	}
	sT = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	fW = Fn8593(m, sT, c+8)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto f
	}
	sU = *(*int32)(unsafe.Add(a, uint32(fW)+16))
	m.StepsLeft = b - 1
	np = Fn8593(m, sU, c)
	a = m.M
	b = m.StepsLeft
	if np != 0 {
		goto ha
	}
	cW = *(*int32)(unsafe.Add(a, uint32(fW)+20))
	if cW == 0 {
		goto f
	}
	if cW&1 != 0 {
		goto hb
	}
hc:
	if cW&2 == 0 {
		goto E
	}
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if nq == 0 {
		goto E
	}
	sY = *(*int32)(unsafe.Add(a, uint32(c)))
	fX = sY
	fY = 0
	nr = nq
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if ns != 45 {
		goto he
	}
	if 5 < uint32(fY-3) {
		goto E
	}
	fZ = 0
hf:
	nu = 1
	nv = nr - nu
	if nv != 0 {
		fX = fX + nu
		fY = fZ
		nr = nv
		goto hd
	}
	if uint32(fZ-3) < 6 {
		goto a0
	}
E:
	if cW&4 == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bH == 0 {
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if base.B2i32(bH == 1)|base.B2i32(uint32((sZ&223-91)&255) < 230) != 0 {
		goto f
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+1)))
	if uint32((s0&223-91)&255) < 230 {
		goto f
	}
	nw = 2
	if bH == nw {
		goto f
	}
	f1 = nw
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(f1+f0))))
	if s1&223 != 90 {
		goto f
	}
	nx = f1 + 1
	if bH != nx {
		f1 = nx
		goto hg
	}
	if bH != 6 {
		goto f
	}
a0:
	uo = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = uo
hh:
	s2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bG)+8)) = uint8(s2)
hi:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if s3 == 1 {
		goto hj
	}
	if am == 0 {
		goto F
	}
	nA = A + am
	bI = A
	cX = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	switch cY - 45 {
	case 0, 2:
		goto a2
	case 1:
		goto hk
	default:
	}
	if cY == 95 {
		goto a2
	}
hk:
	nB = 255
	if base.B2i32(10 <= uint32((cY-48)&nB))&base.B2i32(26 <= uint32((cY&223-65)&nB)) != 0 {
		goto F
	}
	nC = 1
	nD = cX + nC
	nE = bI + nC
	if nE != nA {
		bI = nE
		cX = nD
		goto a1
	}
	if nD != 0 {
		goto a3
	}
F:
	hb = 1
	goto S
gS:
	mX = 0
	m2 = ak
	fO = mX
	m3 = mX
	goto aV
gU:
	m0 = 1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(ak+aF+m0))))
	aF = aF + m0
	mY = sq
	goto gT
gV:
	m2 = ak + base.B2i32(cU != 0) + aF
	fO = ak
	m3 = 2
	goto aV
aT:
	if A != 0 {
		fK = A
		fL = cT
		fM = aF + am + 1
		fN = F
		goto aU
	}
	fK = ak
	fL = cT
	fM = aF
	fN = F
	goto aU
gX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = U
	x = V
	v = e
	h = c
	q = t
	s = E
	goto a
w:
	oi = 0
	if fO != 0 {
		goto hl
	}
	oj = oi
hm:
	ok = m2
	gu = bK
	gv = bL
	ol = oi
	om = fO
	on = oj
	oo = 0
	goto gW
hn:
	*(*int32)(unsafe.Add(a, uint32(n6))) = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	if al != 0 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = B
hp:
	bK = V
	bL = B
	goto w
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	g = U
	x = V
	v = e
	h = c
	q = t
	s = E
	goto a
aW:
	m5 = 1
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	m7 = 255
	if base.B2i32(10 <= uint32((m6-48)&m7))&base.B2i32(25 < uint32((m6&-33-65)&m7)) != 0 {
		aO = m5
		goto o
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if uint32((m8-48)&255) < 10 {
		hj = hi
		goto aX
	}
	if 25 < uint32((m8&-33-65)&255) {
		aO = m5
		goto o
	}
	hj = hi
	goto aX
a4:
	aO = 7
	goto o
gY:
	na = 7
	if a7 == 8 {
		goto hq
	}
	a8 = a7 << 1
hr:
	if a8 <= 0 {
		aO = na
		goto o
	}
	nb = a8 << 2
	if nb == 0 {
		goto hs
	}
	m.StepsLeft = b - 1
	nc = Fn1061(m, nb)
	a = m.M
	b = m.StepsLeft
	if nc == 0 {
		aO = na
		goto o
	}
	fP = nc
ht:
	if a7 <= 0 {
		goto a5
	}
	if uint32(a7) < uint32(a8) {
		goto hu
	}
	nd = a8
hv:
	ne = nd << 2
	if ne == 0 {
		goto a5
	}
	sv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, fP, sv, ne)
a5:
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if sw == 0 {
		goto a6
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if nf == 25542640 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, nf)
	a = m.M
	b = m.StepsLeft
a6:
	sx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(sx)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fP
	goto gZ
hq:
	a8 = 32
	goto hr
hs:
	fP = 25542640
	goto ht
hu:
	nd = a7
	goto hv
g0:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ng + 1
	sy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(sy+ng<<2))) = 0
	goto a4
g1:
	nh = 1
	goto g2
g3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto l
g4:
	sA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(sA-bF <= a9) {
		nj = a9 + bF
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = nj
		sB = 0
		*(*uint8)(unsafe.Add(a, uint32(nj+fS))) = uint8(sB)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto l
aZ:
	nl = 0
	m.StepsLeft = b - 1
	sI = Fn8438(m, n, bF+3, nl, e)
	a = m.M
	b = m.StepsLeft
	if sI == nl {
		goto l
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(n)))
	sK = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, sJ+sK, F, a9)
	sL = *(*int32)(unsafe.Add(a, uint32(n)+52))
	nm = sL + a9
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = nm
	sM = *(*int32)(unsafe.Add(a, uint32(n)))
	sN = 0
	*(*uint8)(unsafe.Add(a, uint32(sM+nm))) = uint8(sN)
	goto l
g5:
	W = 0
	goto aY
g7:
	fV = fU | 32
	goto g8
G:
	if lj&1 != 0 {
		goto x
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ts != 118 {
		goto x
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if tt != 97 {
		goto x
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if tu != 0 {
		goto x
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	nW = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if base.B2i32(f9 == 0)|base.B2i32(f9 != nW) != 0 {
		gd = f9
		ge = nW
		goto a7
	}
	ga = bc + 1
	gb = 25807589
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if c0 == 0 {
		gd = c0
		ge = gc
		goto a7
	}
	nX = 1
	if c0 == gc {
		ga = ga + nX
		gb = gb + nX
		goto hw
	}
	gd = c0
	ge = gc
a7:
	if gd-ge != 0 {
		goto x
	}
	bK = 1
	bL = al
	goto w
g9:
	bc = 25807607
	goto G
f:
	ny = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(ny)
	*(*uint8)(unsafe.Add(a, uint32(bG)+8)) = uint8(ny)
	goto hi
ha:
	un = *(*int64)(unsafe.Add(a, uint32(np)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = un
	goto hh
hb:
	sV = *(*int32)(unsafe.Add(a, uint32(c)))
	sW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	sX = Fn8651(m, sV, sW)
	a = m.M
	b = m.StepsLeft
	if sX != 0 {
		goto a0
	}
	goto hc
he:
	nt = base.B2i32(uint32((ns&223-65)&255) < 26)
	if nt == 0 {
		goto E
	}
	fZ = fY + nt
	goto hf
a3:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ba == s4 {
		goto hx
	}
hy:
	m.StepsLeft = b - 1
	o = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto hz
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = f3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(f3)
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 9
	f4 = m.G0
	ao = f4 + -64
	m.G0 = ao
	s9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f3 < s9 {
		goto i
	}
	nN = 0
	if A|base.B2i32(am == nN) != 0 {
		goto hA
	}
	nO = nN
hB:
	if nO == 0 {
		goto hC
	}
	if am < 0 {
		goto hD
	}
	ap = am
hE:
	if ap <= 0 {
		goto i
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+52))
	nP = f5 + bJ
	if nP == A {
		goto hF
	}
	if base.B2i32(uint32(A) < uint32(f5))|base.B2i32(uint32(nP) <= uint32(A)) != 0 {
		goto a8
	}
	td = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ap < td-bJ {
		goto a8
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+60)) = f6
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ao)+16)) = uint16(f6)
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = f4 + -47
	m.StepsLeft = b - 1
	te = Fn8440(m, f4+-56, A, ap, e)
	a = m.M
	b = m.StepsLeft
	tf = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	tg = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	m.StepsLeft = b - 1
	th = Fn8440(m, o, tf, tg, e)
	a = m.M
	b = m.StepsLeft
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if ti == f6 {
		goto i
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if nR == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, nR)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = ao - -64
	nU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nU + 1
	tp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(tp+nU<<2))) = o
	tq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < tq {
		g = U
		x = V
		v = e
		h = c
		q = t
		s = E
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(o)))
	if nV == 0 {
		goto hG
	}
	cZ = nV
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if uint32((f7-65)&255) < 26 {
		goto hI
	}
	f8 = f7
hJ:
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(f8)
	if f8&255 != 0 {
		cZ = cZ + 1
		goto hH
	}
	tr = *(*int32)(unsafe.Add(a, uint32(o)))
	bc = tr
	goto G
hj:
	nz = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if nz != A {
		bc = nz
		goto G
	}
	goto a3
a2:
	if cX == 0 {
		goto F
	}
	nF = bI + 1
	if nF != nA {
		bI = nF
		cX = 0
		goto a1
	}
	goto F
hx:
	nG = 7
	if ba == 8 {
		goto hK
	}
	bb = ba << 1
hL:
	if bb <= 0 {
		hb = nG
		goto S
	}
	nH = bb << 2
	if nH == 0 {
		goto hM
	}
	m.StepsLeft = b - 1
	nI = Fn1061(m, nH)
	a = m.M
	b = m.StepsLeft
	if nI == 0 {
		hb = nG
		goto S
	}
	f2 = nI
hN:
	if ba <= 0 {
		goto a9
	}
	if uint32(ba) < uint32(bb) {
		goto hO
	}
	nJ = bb
hP:
	nK = nJ << 2
	if nK == 0 {
		goto a9
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, f2, s5, nK)
a9:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if s6 == 0 {
		goto ba
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if nL == 25542640 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1062(m, nL)
	a = m.M
	b = m.StepsLeft
ba:
	s7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(s7)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f2
	goto hy
hK:
	bb = 32
	goto hL
hM:
	f2 = 25542640
	goto hN
hO:
	nJ = ba
	goto hP
hz:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nM + 1
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(s8+nM<<2))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	g = U
	x = V
	v = e
	h = c
	q = t
	s = E
	goto a
hA:
	nO = base.B2i32(-1 <= am)
	goto hB
hC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto i
hD:
	m.StepsLeft = b - 1
	ta = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	ap = ta
	goto hE
hF:
	tb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(tb-bJ <= ap) {
		nQ = ap + bJ
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = nQ
		tc = 0
		*(*uint8)(unsafe.Add(a, uint32(nQ+f5))) = uint8(tc)
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto i
a8:
	nS = 0
	m.StepsLeft = b - 1
	tj = Fn8438(m, o, ap+bJ+1, nS, e)
	a = m.M
	b = m.StepsLeft
	if tj == nS {
		goto i
	}
	if ap != 0 {
		goto hQ
	}
hR:
	tm = *(*int32)(unsafe.Add(a, uint32(o)+52))
	nT = tm + ap
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = nT
	tn = *(*int32)(unsafe.Add(a, uint32(o)))
	to = 0
	*(*uint8)(unsafe.Add(a, uint32(tn+nT))) = uint8(to)
	goto i
hQ:
	tk = *(*int32)(unsafe.Add(a, uint32(o)))
	tl = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, tk+tl, A, ap)
	goto hR
hG:
	bc = 0
	goto G
hI:
	f8 = f7 | 32
	goto hJ
x:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	tv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bd == tv {
		goto hS
	}
hT:
	gg = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	B = Fn1061(m, gg)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto bb
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(B-4))))
	n4 = 0
	if base.B2i32(tz&3 == n4)|base.B2i32(gg == n4) != 0 {
		goto bb
	}
	base.MemoryFill(m, B, int32(0), gg)
bb:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n5 + 1
	tA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	n6 = tA + n5<<2
	if B != 0 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(n6))) = 0
	goto a4
hS:
	nY = 7
	if bd == 8 {
		goto hU
	}
	be = bd << 1
hV:
	if be <= 0 {
		aO = nY
		goto o
	}
	nZ = be << 2
	if nZ == 0 {
		goto hW
	}
	m.StepsLeft = b - 1
	n0 = Fn1061(m, nZ)
	a = m.M
	b = m.StepsLeft
	if n0 == 0 {
		aO = nY
		goto o
	}
	gf = n0
hX:
	if bd <= 0 {
		goto bc
	}
	if uint32(bd) < uint32(be) {
		goto hY
	}
	n1 = be
hZ:
	n2 = n1 << 2
	if n2 == 0 {
		goto bc
	}
	tw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryCopy(m, gf, tw, n2)
bc:
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if tx == 0 {
		goto bd
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if n3 == 25542640 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1062(m, n3)
	a = m.M
	b = m.StepsLeft
bd:
	ty = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(ty)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gf
	goto hT
hU:
	be = 32
	goto hV
hW:
	gf = 25542640
	goto hX
hY:
	n1 = bd
	goto hZ
h0:
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c3
	bK = V
	bL = al
	goto w
ho:
	n7 = *(*int32)(unsafe.Add(a, uint32(al)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	if base.B2i32(gh == 0)|base.B2i32(gh != n8) != 0 {
		gl = gh
		gm = n8
		goto be
	}
	n9 = 1
	gi = W + n9
	gj = n7 + n9
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if c1 == 0 {
		gl = c1
		gm = gk
		goto be
	}
	oa = 1
	if c1 == gk {
		gi = gi + oa
		gj = gj + oa
		goto h1
	}
	gl = c1
	gm = gk
be:
	ob = gl - gm
	if ob < 0 {
		goto h2
	}
	c2 = al
	oc = ob
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oc == 0 {
		bK = V
		bL = al
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if c3 != 0 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	bK = V
	bL = al
	goto w
h2:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = al
	goto hp
h4:
	od = *(*int32)(unsafe.Add(a, uint32(c3)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	if base.B2i32(gn == 0)|base.B2i32(gn != oe) != 0 {
		gs = gn
		gt = oe
		goto bf
	}
	of = 1
	gp = W + of
	gq = od + of
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if c4 == 0 {
		gs = c4
		gt = gr
		goto bf
	}
	og = 1
	if c4 == gr {
		gp = gp + og
		gq = gq + og
		goto h5
	}
	gs = c4
	gt = gr
bf:
	oh = gs - gt
	if oh < 0 {
		goto h0
	}
	c2 = c3
	oc = oh
	goto h3
hl:
	oj = m3
	goto hm
fH:
	gL = 0
	gM = aP
	goto aF
fJ:
	gL = aQ
	gM = aP
	goto aF
fM:
	ow = *(*int32)(unsafe.Add(a, uint32(c7)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	if base.B2i32(gF == 0)|base.B2i32(gF != ox) != 0 {
		gJ = gF
		gK = ox
		goto bg
	}
	oy = 1
	gG = c5 + oy
	gH = ow + oy
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if c8 == 0 {
		gJ = c8
		gK = gI
		goto bg
	}
	oz = 1
	if c8 == gI {
		gG = gG + oz
		gH = gH + oz
		goto h6
	}
	gJ = c8
	gK = gI
bg:
	oA = gJ - gK
	if 0 <= oA {
		gE = c7
		ov = oA
		goto fK
	}
	goto fN
cG:
	*(*int32)(unsafe.Add(a, uint32(oI))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC
	if t == 0 {
		goto h7
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(t)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(oJ))))
	if base.B2i32(gQ == 0)|base.B2i32(gQ != oK) != 0 {
		gU = gQ
		gV = oK
		goto bh
	}
	oL = 1
	gR = aC + oL
	gS = oJ + oL
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if db == 0 {
		gU = db
		gV = gT
		goto bh
	}
	oM = 1
	if db == gT {
		gR = gR + oM
		gS = gS + oM
		goto h8
	}
	gU = db
	gV = gT
bh:
	oN = gU - gV
	if oN < 0 {
		goto h9
	}
	gW = t
	oO = oN
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oO == 0 {
		goto e6
	}
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	if dc != 0 {
		goto ib
	}
ic:
	*(*int32)(unsafe.Add(a, uint32(gW)+8)) = ac
	g3 = dc
	g4 = t
bi:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = g3
	de = bw
	df = g4
	goto ax
cE:
	if bf == 8 {
		goto id
	}
	bg = bf << 1
ie:
	if bg <= 0 {
		goto af
	}
	oB = bg << 2
	if oB == 0 {
		goto ig
	}
	m.StepsLeft = b - 1
	oC = Fn1061(m, oB)
	a = m.M
	b = m.StepsLeft
	if oC == 0 {
		goto af
	}
	gO = oC
ih:
	if bf <= 0 {
		goto bj
	}
	if uint32(bf) < uint32(bg) {
		goto ii
	}
	oD = bg
ij:
	oE = oD << 2
	if oE == 0 {
		goto bj
	}
	tD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryCopy(m, gO, tD, oE)
bj:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if tE == 0 {
		goto bk
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if oF == 25542640 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn1062(m, oF)
	a = m.M
	b = m.StepsLeft
bk:
	tF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(tF)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gO
	goto cF
id:
	bg = 32
	goto ie
ig:
	gO = 25542640
	goto ih
ii:
	oD = bf
	goto ij
h7:
	g3 = 0
	g4 = ac
	goto bi
h9:
	g3 = t
	g4 = ac
	goto bi
ib:
	oP = *(*int32)(unsafe.Add(a, uint32(dc)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	if base.B2i32(gX == 0)|base.B2i32(gX != oQ) != 0 {
		g1 = gX
		g2 = oQ
		goto bl
	}
	oR = 1
	gY = aC + oR
	gZ = oP + oR
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if dd == 0 {
		g1 = dd
		g2 = g0
		goto bl
	}
	oS = 1
	if dd == g0 {
		gY = gY + oS
		gZ = gZ + oS
		goto ik
	}
	g1 = dd
	g2 = g0
bl:
	oT = g1 - g2
	if 0 <= oT {
		gW = dc
		oO = oT
		goto ia
	}
	goto ic
e9:
	*(*int32)(unsafe.Add(a, uint32(o3))) = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = oV
	*(*int32)(unsafe.Add(a, uint32(G))) = 25807611
	if aG == 0 {
		goto e5
	}
	g7 = aG
	g9 = 0
	bj = g7
	g8 = g9
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o4))))
	if o5 != 120 {
		goto im
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+1)))
	ha = 0 - tQ
in:
	if ha < 0 {
		goto io
	}
	if ha == 0 {
		goto ip
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if o7 != 0 {
		g7 = o7
		g9 = bj
		bj = g7
		g8 = g9
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	g = aR
	x = aS
	v = ay
	h = u
	q = aG
	s = aH
	goto a
e7:
	if bh == 8 {
		goto iq
	}
	bi = bh << 1
ir:
	if bi <= 0 {
		goto aw
	}
	oW = bi << 2
	if oW == 0 {
		goto is
	}
	m.StepsLeft = b - 1
	oX = Fn1061(m, oW)
	a = m.M
	b = m.StepsLeft
	if oX == 0 {
		goto aw
	}
	g5 = oX
it:
	if bh <= 0 {
		goto bm
	}
	if uint32(bh) < uint32(bi) {
		goto iu
	}
	oY = bi
iv:
	oZ = oY << 2
	if oZ == 0 {
		goto bm
	}
	tL = *(*int32)(unsafe.Add(a, uint32(u)+68))
	base.MemoryCopy(m, g5, tL, oZ)
bm:
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+76)))
	if tM == 0 {
		goto bn
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if o0 == 25542640 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn1062(m, o0)
	a = m.M
	b = m.StepsLeft
bn:
	tN = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+76)) = uint8(tN)
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = g5
	goto e8
iq:
	bi = 32
	goto ir
is:
	g5 = 25542640
	goto it
iu:
	oY = bh
	goto iv
ip:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	g = aR
	x = aS
	v = ay
	h = u
	q = aG
	s = aH
	goto a
im:
	ha = 120 - o5
	goto in
io:
	if g8 != 0 {
		goto iw
	}
	o6 = G
ix:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bj
	g = aR
	x = aS
	v = ay
	h = u
	q = o6
	s = aH
	goto a
iw:
	*(*int32)(unsafe.Add(a, uint32(g8)+8)) = G
	o6 = aG
	goto ix
cH:
	o9 = o8
	goto cI
cK:
	pj = 0
	pk = pj
	hd = pj
	pl = pi
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ue = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(ue+hd)))
	if bM != 0 {
		goto iz
	}
	he = pl
iA:
	pn = pk + 1
	if pn < he {
		pk = pn
		hd = hd + 4
		pl = he
		goto iy
	}
	goto cL
iz:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+8)))
	if uf == 0 {
		goto bo
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if pm == 25542640 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn1062(m, pm)
	a = m.M
	b = m.StepsLeft
bo:
	if bM != 25542640 {
		goto iB
	}
iC:
	ug = *(*int32)(unsafe.Add(a, uint32(h)+16))
	he = ug
	goto iA
iB:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	goto iC
cM:
	pq = 0
	hf = pq
	pr = pq
	ps = pp
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ui = *(*int32)(unsafe.Add(a, uint32(h)+68))
	hg = *(*int32)(unsafe.Add(a, uint32(ui+hf)))
	pt = 0
	if base.B2i32(hg == pt)|base.B2i32(hg == 25542640) == pt {
		goto iE
	}
	hh = ps
iF:
	pu = pr + 1
	if pu < hh {
		hf = hf + 4
		pr = pu
		ps = hh
		goto iD
	}
	goto cN
iE:
	m.StepsLeft = b - 1
	Fn1062(m, hg)
	a = m.M
	b = m.StepsLeft
	uj = *(*int32)(unsafe.Add(a, uint32(h)+64))
	hh = uj
	goto iF
cO:
	m.StepsLeft = b - 1
	Fn1062(m, pw)
	a = m.M
	b = m.StepsLeft
	goto cP
cQ:
	di = px
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if di != 25542640 {
		goto iH
	}
iI:
	if py != 0 {
		di = py
		goto iG
	}
	goto cR
iH:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto iI
cS:
	dj = pz
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	if dj != 25542640 {
		goto iK
	}
iL:
	if pA != 0 {
		dj = pA
		goto iJ
	}
	goto cT
iK:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto iL
}
func Fn8730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d9, AW, bh, AX, AY, AZ, ow, ox, A0, A1, A2, i5, dG, A3, oy, i6 int32
	var oz, oA, A4, oB, A5, A6, i7, oC, A7, i8, oD, i9, c, g, l, t int32
	var p, d, ay, f, bi, e, oE, am, k, bj, A, n, q, r, u, s int32
	var v, w, o, A8, gy, gz, oF, A9, oG, oH, oI, gA, oJ, oK, oL, ja int32
	var Ba, Bb, Bc, Bd, Be, Bf, Bg, cI, Bh, Bi, Bj, Bk, jb, Bl, Bm, oM int32
	var oN, jc, oO, Bn, ea, gB, dH, oP, jd, gC, oQ, gD, gE, Bo, oR, oS int32
	var Bp, Bq, Br, Bs, oT, Bt, oU, Bu, oV, oW, Bv, oX, oY, Bw, Bx, oZ int32
	var By, je, Bz, gF, BA, bk, o0, BB, BC, BD, BE, BF, BG, BH, o1, BI int32
	var BJ, o2, o3, o4, BK, o5, o6, BL, o7, o8, jf, BM, BN, BO, o9, pa int32
	var BP, BQ, BR, BS, BT, BU, BV, jg, jh, ji, jj, gG, BW, BX, B, aF int32
	var BY, j, z, cJ, gH, BZ, jk, jl, B0, jm, pb, ch, pc, pd, pe, B1 int32
	var eS, gI, B2, jn, gJ, B3, jo, pf, ci, pg, ph, pi, gK, B4, aB, B5 int32
	var pj, B6, pk, pl, pm, B7, pn, B8, po, jp, pp, B9, Ca, Cb, jq, Cc int32
	var pq, eT, Cd, jr, pr, Ce, ps, js, Cf, gL, pt, pu, jt, Cg, Ch, Ci int32
	var ju, pv, jv, jw, pw, Cj, px, Ck, jx, py, jy, Cl, gM, pz, jz, Cm int32
	var pA, jA, pB, eU, pC, gN, Cn, pD, pE, pF, gO, eV, Co, jB, eb, Cp int32
	var pG, pH, pI, eW, pJ, pK, pL, eX, jC, jD, pM, Cq, jE, jF, Cr, gP int32
	var pN, pO, jG, H, pP, pQ, pR, cj, Cs, pS, ec, gQ, jH, cK, pT, jI int32
	var gR, pU, pV, pW, pX, jJ, Ct, Cu, Cv, pY, pZ, p0, jK, p1, aG, p2 int32
	var p3, p4, p5, jL, p6, p7, p8, p9, jM, qa, qb, qc, qd, qe, jN, ed int32
	var qf, gS, Cw, Cx, qg, jO, qh, eY, cL, gT, qi, Cy, qj, qk, eZ, ql int32
	var qm, qn, dI, jP, jQ, jR, gU, qo, Cz, qp, CA, CB, CC, gV, qq, qr int32
	var qs, ck, e0, qt, CD, gW, CE, CF, qu, CG, CH, CI, cl, jS, gX, qv int32
	var qw, qx, gY, ee, qy, jT, CJ, gZ, qz, jU, CK, qA, jV, qB, e1, qC int32
	var g0, CL, qD, qE, qF, g1, e2, CM, jW, ef, CN, qG, CO, qH, qI, jX int32
	var qJ, e3, jY, qK, CP, jZ, CQ, CR, qL, j0, qM, g2, qN, qO, j1, qP int32
	var qQ, qR, j2, g3, qS, CS, qT, qU, g4, qV, eg, j3, D, E, C, j4 int32
	var qW, e4, qX, CT, qY, j5, qZ, q0, e5, q1, j6, q2, CU, j7, CV, CW int32
	var q3, j8, q4, g5, q5, q6, j9, q7, q8, q9, ka, g6, ra, CX, rb, rc int32
	var g7, g8, rd, re, CY, rf, CZ, C0, rg, C1, rh, C2, C3, ri, rj, rk int32
	var rl, eh, rm, rn, C4, ro, C5, rp, C6, rq, C7, rr, C8, C9, ei, cM int32
	var Da, i, Db, Dc, Dd, rs, kb, De, kc, Df, rt, e6, g9, ru, Dg, ha int32
	var rv, Dh, rw, kd, Di, ke, Dj, rx, e7, hb, ry, Dk, hc, rz, Dl, e8 int32
	var rA, y, rB, kf, Dm, ej, Dn, Do, cm, hd, e9, rC, Dp, he, rD, Dq int32
	var Dr, rE, Ds, rF, rG, kg, hf, Dt, rH, rI, rJ, rK, rL, hg, hh, rM int32
	var hi, Du, rN, hj, Dv, rO, kh, rP, Dw, Dx, rQ, rR, rS, Dy, x, rT int32
	var ki, Dz, ek, DA, DB, cn, hk, fa, rU, DC, hl, rV, DD, DE, rW, DF int32
	var rX, rY, kj, hm, DG, rZ, r0, r1, r2, r3, hn, ho, r4, hp, DH, r5 int32
	var hq, DI, r6, kk, r7, DJ, DK, r8, r9, sa, DL, DM, el, DN, sb, sc int32
	var sd, DO, co, fb, se, sf, sg, sh, kl, hr, fc, km, kn, si, sj, sk int32
	var sl, cN, hs, ht, DP, DQ, DR, sm, sn, so, DS, az, sp, av, DT, sq int32
	var ko, sr, dJ, em, en, ss, DU, st, DV, cp, fd, su, sv, sw, sx, kp int32
	var hu, fe, kq, kr, sy, sz, sA, sB, cO, hv, hw, DW, DX, DY, sC, sD int32
	var sE, DZ, cq, sF, cr, sG, ks, D0, bl, sH, D1, D2, D3, D4, D5, sI int32
	var sJ, sK, D6, kt, sL, D7, bm, sM, D8, D9, Ea, Eb, Ec, Ed, Ee, sN int32
	var Ef, ku, cP, hx, kv, Eg, Eh, kw, sO, kx, sP, Ei, sQ, sR, sS, ff int32
	var Ej, h, sT, ky, Ek, sU, El, Em, En, Eo, kz, kA, Ep, hy, kB, sV int32
	var Eq, sW, kC, sX, sY, cs, dK, sZ, s0, s1, s2, kD, s3, Er, eo, Es int32
	var hz, ep, kE, Et, fg, kF, s4, kG, s5, hA, as, kH, s6, s7, s8, s9 int32
	var Eu, ta, Ev, Ew, Ex, hB, Ey, tb, tc, td, Ez, te, EA, EB, tf, tg int32
	var th, hC, EC, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ap, ts, tt int32
	var tu, tv, ED, aI, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH int32
	var tI, tJ, tK, tL, EE, hD, fh, hE, dL, tM, tN, EF, tO, tP, kI, hF int32
	var hG, tQ, kJ, tR, hH, kK, kL, kM, hI, kN, kO, kP, tS, EG, tT, tU int32
	var tV, hJ, tW, tX, kQ, tY, kR, hK, tZ, kS, kT, t0, t1, kU, kV, kW int32
	var t2, EH, EI, t3, kX, t4, EJ, t5, t6, t7, t8, t9, ua, ub, EK, EL int32
	var kY, uc, kZ, k0, k1, hL, ud, k2, k3, ue, uf, k4, ug, k5, hM, EM int32
	var EN, uh, ui, uj, uk, EO, ul, EP, k6, um, un, k7, uo, k8, EQ, up int32
	var ER, uq, ur, us, ut, uu, ES, uv, k9, la, uw, ux, uy, lb, uz, uA int32
	var hN, lc, ET, ld, uB, uC, le, uD, lf, uE, lg, uF, uG, EU, fi, lh int32
	var uH, EV, uI, uJ, uK, li, uL, uM, lj, uN, uO, uP, uQ, uR, hO, EW int32
	var EX, EY, fj, EZ, uS, lk, ll, lm, ln, lo, lp, lq, lr, cQ, ls, lt int32
	var lu, lv, at, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, uT, uU, uV, uW, hP, uX, uY, uZ, u0, lM, u1, lN, u2 int32
	var lO, lP, lQ, hQ, u3, fk, hR, lR, E0, E1, lS, u4, lT, E2, eq, E3 int32
	var fl, dM, dN, lU, hS, lV, fm, u5, lW, lX, fn, u6, u7, u8, u9, lY int32
	var lZ, l8, hT, l9, va, fo, hU, E4, vb, fp, vc, E5, vd, hV, er, ct int32
	var ma, fq, ve, vf, vg, es, vh, vi, E6, E7, mb, fr, hW, vj, E8, vk int32
	var vl, vm, et, mc, vn, vo, E9, vp, vq, Fa, Fb, md, me, mf, vr, vs int32
	var vt, vu, Fc, vv, vw, vx, mg, hX, vy, vz, Fd, vA, vB, vC, mh, vD int32
	var mi, eu, Fe, vE, mj, vF, Ff, Fg, mk, Fh, ev, Fi, fs, dO, dP, ml int32
	var hY, mm, ft, vG, mn, mo, fu, vH, vI, vJ, vK, mp, mq, mr, hZ, ms int32
	var vL, fv, h0, Fj, vM, fw, vN, Fk, vO, h1, ew, cu, mt, fx, vP, vQ int32
	var vR, ex, vS, vT, Fl, Fm, mu, fy, h2, vU, Fn, vV, vW, vX, ey, mv int32
	var vY, vZ, Fo, v0, v1, Fp, Fq, mw, mx, my, v2, v3, v4, v5, Fr, v6 int32
	var v7, v8, mz, h3, v9, wa, Fs, wb, wc, wd, mA, we, mB, ez, Ft, wf int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, F, bn, bo, bp int32
	var bq, br, bs, bt, aJ, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, cR, cS, cT, cU, cV, cW int32
	var bP, cX, dQ, cv, dR, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, Fu, Fv, Fw, Fx, m4, dg, h4, m5, Fy int32
	var Fz, m6, wg, m7, wh, FA, wi, wj, wk, m8, FB, dS, dT, dh, FC, bQ int32
	var FD, FE, FF, FG, m9, wl, FH, wm, h5, FI, bR, FJ, FK, FL, FM, na int32
	var wn, FN, wo, h6, FO, bS, FP, FQ, FR, FS, nb, wp, FT, wq, h7, FU int32
	var bT, FV, FW, FX, FY, FZ, cw, wr, F0, F1, ws, nc, wt, F2, cx, fz int32
	var wu, wv, ww, wx, nd, h8, fA, ne, nf, wy, wz, wA, wB, di, h9, ia int32
	var F3, F4, F5, wC, wD, wE, F6, bU, wF, F7, ng, wG, F8, cy, fB, wH int32
	var wI, wJ, wK, nh, ib, fC, ni, nj, wL, wM, wN, wO, dj, ic, id, F9 int32
	var Ga, Gb, wP, wQ, wR, Gc, bV, wS, Gd, wT, Ge, cz, fD, wU, wV, wW int32
	var wX, nk, ie, fE, nl, nm, wY, wZ, w0, w1, dk, ig, ih, Gf, Gg, Gh int32
	var w2, w3, w4, Gi, bW, w5, Gj, nn, w6, Gk, cA, fF, w7, w8, w9, xa int32
	var no, ii, fG, np, nq, xb, xc, xd, xe, dl, ij, ik, Gl, Gm, Gn, xf int32
	var xg, xh, Go, bX, xi, Gp, xj, nr, Gq, cB, fH, xk, xl, xm, xn, ns int32
	var il, fI, nt, nu, xo, xp, xq, xr, dm, im, in, Gr, Gs, Gt, xs, xt int32
	var xu, Gu, bY, xv, Gv, Gw, nv, nw, nx, io, dU, xw, fJ, ny, ip, dV int32
	var xx, fK, xy, xz, xA, xB, Gx, nz, nA, nB, iq, dW, xC, fL, nC, ir int32
	var dX, xD, fM, xE, xF, xG, xH, Gy, nD, nE, nF, is, dY, xI, fN, nG int32
	var it, dZ, xJ, fO, xK, xL, xM, xN, aw, Gz, GA, GB, nH, GC, GD, xO int32
	var GE, GF, GG, GH, xP, xQ, GI, GJ, nI, GK, GL, N, O, P, Q, R int32
	var S, T, U, V, J, W, X, Y, Z, an, aa, ao, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, GM, xR, GN, xS, dn, aH, do, dp, dq, dr int32
	var aK, aC, K, eA, ds, dt, eB, du, eC, dv, cC, eD, dw, dx, bZ, dy int32
	var dz, dA, dB, xT, GO, GP, GQ, GR, nJ, GS, GT, xU, GU, GV, GW, GX int32
	var xV, xW, GY, GZ, nK, eE, iu, G1, G2, xX, G3, xY, G4, xZ, iv, G5 int32
	var G6, x0, G7, x1, G8, x2, G9, nL, Ha, x3, Hb, x4, x5, x6, Hc, x7 int32
	var Hd, x8, nM, x9, He, Hf, ya, yb, Hg, yc, iw, yd, ye, yf, Hh, cD int32
	var nN, Hi, eF, Hj, yg, yh, nO, ix, yi, fP, yj, fQ, yk, ax, fR, yl int32
	var Hk, ym, iy, iz, yn, nP, yo, Hl, Hm, Hn, Ho, Hp, yp, Hq, yq, yr int32
	var ys, Hr, Hs, yt, Ht, eG, iA, d0, yu, nQ, iB, yv, iC, iD, Hu, yw int32
	var yx, Hv, Hw, Hx, Hy, yy, Hz, yz, HA, yA, yB, HB, yC, yD, HC, HD int32
	var yE, HE, nR, HF, iE, HG, b0, yF, HH, HI, HJ, HK, HL, HM, HN, yG int32
	var HO, HP, yH, HQ, HR, HS, HT, HU, HV, yI, HW, HX, HY, HZ, yJ, H0 int32
	var yK, yL, H1, eH, iF, d1, yM, nS, iG, yN, iH, iI, H2, yO, yP, H3 int32
	var H4, H5, H6, yQ, H7, yR, H8, yS, yT, H9, yU, yV, Ia, Ib, yW, Ic int32
	var nT, Id, iJ, Ie, b1, yX, If, Ig, Ih, Ii, Ij, Ik, Il, yY, Im, yZ int32
	var In, nU, y0, y1, Io, Ip, Iq, y2, Ir, y3, y4, eI, Is, It, Iu, Iv int32
	var y5, Iw, eJ, Ix, iK, aD, y6, Iy, y7, nV, y8, y9, nW, eK, za, nX int32
	var Iz, nY, zb, cE, zc, zd, au, IA, b2, ze, IB, IC, ID, IE, IF, IG int32
	var IH, zf, II, zg, al, IJ, b3, zh, IK, IL, IM, IN, IO, IP, IQ, zi int32
	var IR, aq, IS, b4, zj, IT, IU, IV, IW, IX, IY, IZ, zk, I0, nZ, zl int32
	var zm, n0, zn, I1, I2, I3, I4, I5, I6, I7, I8, I9, zo, zp, zq, zr int32
	var Ja, eL, iL, d2, zs, n1, iM, zt, iN, iO, Jb, zu, zv, Jc, Jd, Je int32
	var Jf, zw, Jg, zx, Jh, zy, zz, Ji, zA, zB, Jj, Jk, zC, Jl, n2, Jm int32
	var iP, Jn, b5, zD, Jo, Jp, Jq, Jr, Js, Jt, Ju, zE, Jv, Jw, Jx, n3 int32
	var zF, zG, zH, Jy, Jz, JA, n4, JB, G, dC, iQ, zI, JC, eM, iR, d3 int32
	var zJ, n5, iS, zK, iT, iU, JD, zL, zM, JE, JF, JG, JH, zN, JI, zO int32
	var JJ, zP, zQ, JK, zR, zS, JL, JM, zT, JN, n6, JO, cF, JP, b6, zU int32
	var JQ, JR, JS, JT, JU, JV, JW, zV, JX, JY, JZ, J0, b7, zW, J1, J2 int32
	var J3, J4, J5, J6, J7, zX, J8, zY, zZ, z0, J9, eN, iV, d4, z1, n7 int32
	var iW, z2, iX, iY, Ka, z3, z4, Kb, Kc, Kd, Ke, z5, Kf, z6, Kg, z7 int32
	var z8, Kh, z9, Aa, Ki, Kj, Ab, Kk, n8, Kl, iZ, Km, b8, Ac, Kn, Ko int32
	var Kp, Kq, Kr, Ks, Kt, Ad, Ku, Kv, fS, fT, fU, fV, fW, fX, eO, b9 int32
	var fY, fZ, eP, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, Kw, Kx, Ae int32
	var Ky, Af, Kz, Ag, KA, ar, aL, ca, aM, aN, n9, aO, aP, dD, cb, aQ int32
	var aR, oa, cc, aS, aT, cd, ce, cf, cg, aU, Ah, KB, L, aV, ob, oc int32
	var od, Ai, dE, i0, Aj, oe, of, Ak, dF, i1, KC, og, oh, KD, oi, Al int32
	var cG, Am, An, Ao, KE, ga, i2, KF, oj, i3, KG, ok, Ap, cH, Aq, Ar int32
	var As, i4, KH, aE, KI, At, KJ, Au, Av, Aw, KK, Ax, KL, Ay, ol, Az int32
	var KM, AA, AB, KN, KO, AC, KP, KQ, KR, KS, om, KT, KU, AD, KV, KW int32
	var KX, KY, AE, AF, KZ, K0, on, K1, K2, d5, oo, K3, AG, op, AH, AI int32
	var K4, AJ, K5, K6, oq, AK, AL, or, K7, os, eQ, K8, AM, AN, AO, K9 int32
	var d6, d7, La, Lb, d8, Lc, Ld, Le, ot, Lf, ou, Lg, Lh, Li, Lj, Lk int32
	var Ll, I, aA, AP, Lm, Ln, AQ, Lo, AR, Lp, AS, Lq, Lr, AT, Ls, AU int32
	var Lt, AV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, eR int32
	var ov, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, LI int64
	var LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX, LY int64
	var LZ, L0, L2, L4, L5, L7, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj int64
	var Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My, Mz int64
	var MA, MB, MC, MD, ME, MF, MG, MH, MI, MJ, MK, ML, MM, MN, MO, MP int64
	var MQ, MR, MS, MT int64
	var gx, MU float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bz, BC, BF, BI, BK, BP, BX, Cg, Cs, C1, C9, D6, ET, Fw, F7, Gd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Gj, Gp, Gv, Hh, Hq, Hr, HF, HI, HL, HO, HQ, HS, HU, HW, H0, Id
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ig, Ij, Im, Iw, Iy, IC, IF, II, IL, IO, IR, IU, IX, I0, I2, Jm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Jp, Js, Jv, Jw, Jy, JA, JO, JR, JU, JX, JZ, J2, J5, J8, Kl, Ko
	_, _, _, _, _, _, _, _ = Kr, Ku, KB, KP, K9, Lh, Li, Lj
	d9 = 0
	AW = m.G0
	bh = AW - 368
	m.G0 = bh
	AX = *(*int32)(unsafe.Add(a, uint32(l7)))
	if d9 < AX {
		eR = bh
		goto x
	}
	if 101 <= l6 {
		goto cm
	}
	AY = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	AZ = *(*int32)(unsafe.Add(a, uint32(l5)))
	ow = 2
	*(*uint16)(unsafe.Add(a, uint32(bh)+104)) = uint16(ow)
	ox = 25837860
	*(*int32)(unsafe.Add(a, uint32(bh)+100)) = ox
	*(*uint16)(unsafe.Add(a, uint32(bh)+40)) = uint16(ow)
	*(*int32)(unsafe.Add(a, uint32(bh)+36)) = ox
	A0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A0|A1 == 0 {
		goto cn
	}
co:
	if l4&1 != 0 {
		goto cp
	}
	i8 = 3
cq:
	oD = 1
	i9 = 0
	c = l0
	g = l1
	l = l2
	t = l3
	p = l4
	d = i9
	ay = i9
	f = l7
	bi = d9
	e = bh
	oE = d9
	am = i9
	k = i8
	bj = d9
	A = oD
	n = bh + 170
	q = AY
	r = AZ
	u = l1 + 16
	s = bh + 172
	v = i8 & 5
	w = l6 + oD
	o = d9
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(A8)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if gz == 0 {
		goto cs
	}
ct:
	oI = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(oI)
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = oI
	gA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	oJ = e + 228
	oK = e + 292
	m.StepsLeft = b - 1
	oL = Fn8716(m, g, v, oJ, oK)
	a = m.M
	b = m.StepsLeft
	if uint32(oL-91) <= 1 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gz
	Bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(Bc)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gA
R:
	Be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+4))
	m.StepsLeft = b - 1
	cI = Fn8716(m, g, k, e+35, f)
	a = m.M
	b = m.StepsLeft
	Bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Bh {
		I = e
		aA = am
		goto c
	}
	if cI == 91 {
		goto cv
	}
cw:
	if l == 0 {
		goto bh
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(l)))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+12))
	m.StepsLeft = b - 1
	jb = m.T0[Bk].(func(*base.Module, int32, int32) int32)(m, l, cI)
	a = m.M
	b = m.StepsLeft
	if jb == 0 {
		goto bh
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(jb)))
	if Bl != 25808064 {
		goto d
	}
	oN = 3
	jc = jb
cx:
	if bi != 1 {
		goto cy
	}
	if ay&65535 != 0 {
		goto d
	}
	oO = 0
	Bn = m.G0
	ea = Bn - 16
	m.G0 = ea
	if oO < d {
		goto cz
	}
	gB = oO
cA:
	if 1114111 <= gB {
		goto cB
	}
	dH = gB
cC:
	oP = 0
	if oP < d {
		goto cD
	}
	jd = oP
cE:
	if 1114111 <= jd {
		goto cF
	}
	gC = jd
cG:
	if uint32(gB) < uint32(gC) {
		goto cH
	}
	if dH != gC {
		goto S
	}
	m.StepsLeft = b - 1
	Bz = Fn8669(m, c, dH)
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = ea + 16
	gF = e + 100
	BA = m.G0
	bk = BA - 16
	m.G0 = bk
	if d < 32 {
		goto az
	}
	if uint32(d) < 127 {
		goto aA
	}
	if uint32(d) < 160 {
		goto az
	}
	if uint32(d) < 55296 {
		goto aA
	}
	o0 = 65534
	if base.B2i32(d&o0 == o0)|base.B2i32(uint32(d) < 57344)|base.B2i32(uint32(d-64976) < 32) != 0 {
		goto az
	}
	if uint32(d) < 1114112 {
		goto aA
	}
az:
	m.StepsLeft = b - 1
	Fn8921(m, gF, d)
	a = m.M
	b = m.StepsLeft
cI:
	m.G0 = bk + 16
	B = 0
bi:
	if jc != 0 {
		j = jc
		z = am
		goto bj
	}
	if am != 0 {
		j = am
		z = am
		goto bj
	}
	m.StepsLeft = b - 1
	aF = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto cJ
	}
	ov = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = ov
	BY = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+20)) = uint8(BY)
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(aF))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(aF)+32)) = ov
	*(*int64)(unsafe.Add(a, uint32(aF)+40)) = ov
	*(*int64)(unsafe.Add(a, uint32(aF)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aF + 52
	j = aF
	z = aF
bj:
	switch oN - 2 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = r
	Lu = *(*int64)(unsafe.Add(a, uint32(e)+292))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Lu
	m.StepsLeft = b - 1
	Fn8730(m, j, g, l, e+100, p, e+16, w, f)
	a = m.M
	b = m.StepsLeft
	ar = c
	aL = g
	ca = l
	aM = t
	aN = p
	n9 = B
	aO = f
	aP = e
	dD = j
	cb = d
	aQ = z
	aR = k
	oa = A
	cc = n
	aS = q
	aT = r
	cd = u
	ce = s
	cf = v
	cg = w
	aU = o
bk:
	if oa&1 == 0 {
		goto cM
	}
	Ah = 0
	m.StepsLeft = b - 1
	KB = Fn8670(m, ar, dD, Ah)
	a = m.M
	b = m.StepsLeft
	L = ar
	aV = aL
	ob = aM
	oc = aN
	od = aO
	Ai = Ah
	dE = aP
	i0 = aQ
	Aj = aR
	oe = aS
	of = aT
	Ak = aU
cN:
	if Aj&4 == 0 {
		goto z
	}
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if dF != 0 {
		goto cO
	}
	KE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(KE)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	KF = *(*int32)(unsafe.Add(a, uint32(i2)+8))
	oj = int32(*(*int16)(unsafe.Add(a, uint32(i2)+4)))
	if oj < 0 {
		goto cP
	}
	i3 = oj >> 5
cQ:
	if base.B2i32(i3 <= ga)|base.B2i32(uint32(i3) <= uint32(ga)) != 0 {
		goto z
	}
	KG = *(*int32)(unsafe.Add(a, uint32(i2)+16))
	if oj&2 != 0 {
		goto cR
	}
	ok = KG
cS:
	Ap = ok + ga<<1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(Ap))))
	if cH&63488 != 55296 {
		i4 = cH
		goto bl
	}
	if cH&1024 == 0 {
		goto cT
	}
	if ga <= 0 {
		aE = cH
		goto e
	}
	As = int32(*(*uint16)(unsafe.Add(a, uint32(Ap-2))))
	if As&64512 != 55296 {
		aE = cH
		goto e
	}
	aE = cH + As<<10 - 56613888
e:
	if base.B2i32(uint32(aE-8234) < 4294967268)|base.B2i32(uint32(aE-8208) < 24) != 0 {
		goto z
	}
cU:
	if dF != 0 {
		goto cV
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	KK = *(*int32)(unsafe.Add(a, uint32(Aw)+4))
	*(*int32)(unsafe.Add(a, uint32(Aw)+4)) = KK + 1
	Ax = *(*int32)(unsafe.Add(a, uint32(aV)))
	KL = *(*int32)(unsafe.Add(a, uint32(Ax)+8))
	Ay = int32(*(*int16)(unsafe.Add(a, uint32(Ax)+4)))
	if Ay < 0 {
		goto cW
	}
	ol = Ay >> 5
cX:
	Az = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	KM = *(*int32)(unsafe.Add(a, uint32(Az)+4))
	if KM <= ol {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Az)+4)) = ol
	goto T
x:
	m.G0 = eR + 368
	m.StepsLeft = b
	return
cm:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	eR = bh
	goto x
cn:
	A2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(A2))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i5 != 0 {
		goto cY
	}
cZ:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dG != 0 {
		goto c0
	}
c1:
	A7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(A7)
	goto co
cY:
	if i5 != 25542640 {
		goto c2
	}
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto cZ
c2:
	m.StepsLeft = b - 1
	Fn1062(m, i5)
	a = m.M
	b = m.StepsLeft
	goto c3
c0:
	A3 = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	if A3 == 0 {
		goto bm
	}
	oy = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if oy <= 0 {
		goto bm
	}
	i6 = 0
	oz = oy
	oA = d9
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	oB = *(*int32)(unsafe.Add(a, uint32(A4+i6)))
	if oB != 0 {
		goto c5
	}
	i7 = oz
c6:
	oC = oA + 1
	if oC < i7 {
		i6 = i6 + 4
		oz = i7
		oA = oC
		goto c4
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = 0
	goto c1
c5:
	A5 = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	m.StepsLeft = b - 1
	m.T0[A5].(func(*base.Module, int32))(m, oB)
	a = m.M
	b = m.StepsLeft
	A6 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	i7 = A6
	goto c6
cp:
	i8 = 7
	goto cq
A:
	c = gb
	g = gc
	l = gd
	t = ge
	p = gf
	d = gg
	ay = gh
	f = gi
	bi = gj
	e = gk
	oE = 1
	am = gl
	k = gm
	bj = gn
	A = 0
	n = gp
	q = gq
	r = gr
	u = gs
	s = gt
	v = gu
	w = gv
	o = gw
	goto cr
h:
	gb = aW
	gc = aX
	gd = aY
	ge = aZ
	gf = a0
	gg = a5
	gh = a1
	gi = a2
	gj = a3
	gk = a4
	gl = a6
	gm = a7
	gn = a8
	gp = a9
	gq = ba
	gr = bb
	gs = bc
	gt = bd
	gu = be
	gv = bf
	gw = bg
	goto A
bn:
	aW = ar
	aX = aL
	aY = ca
	aZ = aM
	a0 = aN
	a1 = 0
	a2 = aO
	a3 = 2
	a4 = aP
	a5 = cb
	a6 = aQ
	a7 = aR
	a8 = 1
	a9 = cc
	ba = aS
	bb = aT
	bc = cd
	bd = ce
	be = cf
	bf = cg
	bg = aU
	goto h
c:
	if aA == 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	AP = Fn8674(m, aA)
	a = m.M
	b = m.StepsLeft
	if AP == 25542640 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn1062(m, AP)
	a = m.M
	b = m.StepsLeft
bo:
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = 25837860
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(I)+40)))
	if Lm&4 == 0 {
		goto aB
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(I)+52))
	AQ = Ln - 4
	Lo = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AR = Lo - 1
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AR
	if AR != 0 {
		goto aB
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(I)+52))
	AS = Lp - 4
	if AS == 25542640 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, AS)
	a = m.M
	b = m.StepsLeft
aB:
	*(*int32)(unsafe.Add(a, uint32(I)+100)) = 25837860
	Lq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+104)))
	if Lq&4 == 0 {
		eR = I
		goto x
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(I)+116))
	AT = Lr - 4
	Ls = *(*int32)(unsafe.Add(a, uint32(AT)))
	AU = Ls - 1
	*(*int32)(unsafe.Add(a, uint32(AT))) = AU
	if AU != 0 {
		eR = I
		goto x
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(I)+116))
	AV = Lt - 4
	if AV == 25542640 {
		eR = I
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, AV)
	a = m.M
	b = m.StepsLeft
	eR = I
	goto x
aC:
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+20)))
	if Lk&1 == 0 {
		I = dE
		aA = i0
		goto c
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(od)))
	if 0 < Ll {
		I = dE
		aA = i0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = 7
	I = dE
	aA = i0
	goto c
c7:
	m.StepsLeft = b - 1
	Lj = Fn8702(m, L, ob, 0)
	a = m.M
	b = m.StepsLeft
	goto aC
cM:
	switch n9&65535 - 38 {
	case 0:
		goto c8
	case 1, 2, 3, 4, 5, 6:
		goto c9
	case 7:
		goto da
	default:
	}
	m.StepsLeft = b - 1
	Li = Fn8688(m, ar, dD)
	a = m.M
	b = m.StepsLeft
	goto bn
B:
	*(*int32)(unsafe.Add(a, uint32(b9)+164)) = 25837860
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+168)))
	if Kw&4 == 0 {
		goto aD
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(b9)+180))
	Ae = Kx - 4
	Ky = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Af = Ky - 1
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Af
	if Af != 0 {
		goto aD
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(b9)+180))
	Ag = Kz - 4
	if Ag == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ag)
	a = m.M
	b = m.StepsLeft
aD:
	KA = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 0 < KA {
		I = b9
		aA = eP
		goto c
	}
	ar = fS
	aL = fT
	ca = fU
	aM = fV
	aN = fW
	n9 = fX
	aO = eO
	aP = b9
	dD = fY
	cb = fZ
	aQ = eP
	aR = f0
	oa = f1
	cc = f2
	aS = f3
	aT = f4
	cd = f5
	ce = f6
	cf = f7
	cg = f8
	aU = f9
	goto bk
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	fS = c
	fT = g
	fU = l
	fV = t
	fW = p
	fX = B
	eO = f
	b9 = e
	fY = j
	fZ = d
	eP = z
	f0 = k
	f1 = A
	f2 = n
	f3 = q
	f4 = r
	f5 = u
	f6 = s
	f7 = v
	f8 = w
	f9 = o
	goto B
db:
	gb = c
	gc = g
	gd = l
	ge = t
	gf = p
	gg = G
	gh = 0
	gi = f
	gj = iQ
	gk = e
	gl = am
	gm = k
	gn = bj
	gp = n
	gq = q
	gr = r
	gs = u
	gt = s
	gu = v
	gv = w
	gw = dC
	goto A
dc:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = jh
	Kv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(Kv)+4)) = jj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ji
	aW = c
	aX = g
	aY = l
	aZ = t
	a0 = p
	a1 = ay
	a2 = f
	a3 = bi
	a4 = e
	a5 = d
	a6 = am
	a7 = k
	a8 = bj
	a9 = n
	ba = q
	bb = r
	bc = u
	bd = s
	be = v
	bf = w
	bg = gG
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65538
	I = e
	aA = am
	goto c
dd:
	if ay&65535 == 0 {
		goto db
	}
	goto d
de:
	z0 = 0
	J9 = m.G0
	eN = J9 - 16
	m.G0 = eN
	if z0 < d {
		goto df
	}
	iV = z0
dg:
	if 1114111 <= iV {
		goto dh
	}
	d4 = iV
di:
	z1 = 0
	if z1 < d {
		goto dj
	}
	n7 = z1
dk:
	if 1114111 <= n7 {
		goto dl
	}
	iW = n7
dm:
	if uint32(iV) < uint32(iW) {
		goto dn
	}
	if d4 != iW {
		goto U
	}
	m.StepsLeft = b - 1
	Kl = Fn8669(m, c, d4)
	a = m.M
	b = m.StepsLeft
U:
	m.G0 = eN + 16
	iZ = e + 100
	Km = m.G0
	b8 = Km - 16
	m.G0 = b8
	if d < 32 {
		goto aE
	}
	if uint32(d) < 127 {
		goto aF
	}
	if uint32(d) < 160 {
		goto aE
	}
	if uint32(d) < 55296 {
		goto aF
	}
	Ac = 65534
	if base.B2i32(d&Ac == Ac)|base.B2i32(uint32(d) < 57344)|base.B2i32(uint32(d-64976) < 32) != 0 {
		goto aE
	}
	if uint32(d) < 1114112 {
		goto aF
	}
aE:
	m.StepsLeft = b - 1
	Fn8921(m, iZ, d)
	a = m.M
	b = m.StepsLeft
do:
	m.G0 = b8 + 16
	gb = c
	gc = g
	gd = l
	ge = t
	gf = p
	gg = G
	gh = ay
	gi = f
	gj = iQ
	gk = e
	gl = am
	gm = k
	gn = bj
	gp = n
	gq = q
	gr = r
	gs = u
	gt = s
	gu = v
	gv = w
	gw = dC
	goto A
bp:
	gb = c
	gc = g
	gd = l
	ge = t
	gf = p
	gg = d
	gh = zY
	gi = f
	gj = 0
	gk = e
	gl = am
	gm = k
	gn = bj
	gp = n
	gq = q
	gr = r
	gs = u
	gt = s
	gu = v
	gv = w
	gw = zZ
	goto A
C:
	iQ = 1
	switch bi - iQ {
	case 0:
		goto dp
	case 1:
		goto dd
	default:
		gb = c
		gc = g
		gd = l
		ge = t
		gf = p
		gg = G
		gh = ay
		gi = f
		gj = iQ
		gk = e
		gl = am
		gm = k
		gn = bj
		gp = n
		gq = q
		gr = r
		gs = u
		gt = s
		gu = v
		gv = w
		gw = dC
		goto A
	}
bh:
	if A&1 != 0 {
		goto d
	}
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if Hs != 0 {
		G = cI
		dC = o
		goto C
	}
	switch cI - 36 {
	case 0:
		goto dq
	case 1, 3, 4, 5, 6, 7, 8:
		G = cI
		dC = o
		goto C
	case 2:
		goto dr
	case 9:
		goto ds
	default:
	}
	if cI == 123 {
		goto dt
	}
	switch cI - 93 {
	case 0:
		goto du
	case 1:
		goto d
	default:
		G = cI
		dC = o
		goto C
	}
cy:
	switch ay&65535 - 38 {
	case 0, 7:
		goto dv
	default:
		B = ay
		goto bi
	}
dw:
	BJ = 91
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(BJ)
	o2 = e + 100
	o3 = e + 292
	o4 = 0
	m.StepsLeft = b - 1
	BK = Fn8749(m, o2, o3, o4, 1)
	a = m.M
	b = m.StepsLeft
	o5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	BL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(BL)+4))
	o8 = e + 35
	m.StepsLeft = b - 1
	jf = Fn8716(m, g, k, o8, f)
	a = m.M
	b = m.StepsLeft
	BM = *(*int32)(unsafe.Add(a, uint32(f)))
	if o4 < BM {
		I = e
		aA = am
		goto c
	}
	if jf != 94 {
		jg = jf
		jh = o6
		ji = o5
		jj = o7
		gG = o
		goto bq
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if BN != 0 {
		jg = jf
		jh = o6
		ji = o5
		jj = o7
		gG = o
		goto bq
	}
	BO = 94
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(BO)
	o9 = 1
	pa = 0
	m.StepsLeft = b - 1
	BP = Fn8749(m, o2, o3, pa, o9)
	a = m.M
	b = m.StepsLeft
	BQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	BR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	BS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+4))
	m.StepsLeft = b - 1
	BU = Fn8716(m, g, k, o8, f)
	a = m.M
	b = m.StepsLeft
	BV = *(*int32)(unsafe.Add(a, uint32(f)))
	if pa < BV {
		I = e
		aA = am
		goto c
	}
	jg = BU
	jh = BR
	ji = BQ
	jj = BT
	gG = o9
bq:
	if jg != 45 {
		goto dc
	}
	BW = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(BW)
	G = 45
	dC = gG
	goto C
br:
	oN = oM
	jc = 0
	goto cx
dx:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65538
	I = e
	aA = am
	goto c
cs:
	oF = *(*int32)(unsafe.Add(a, uint32(g)))
	A9 = *(*int32)(unsafe.Add(a, uint32(oF)+8))
	oG = int32(*(*int16)(unsafe.Add(a, uint32(oF)+4)))
	if oG < 0 {
		goto dy
	}
	oH = oG >> 5
dz:
	if gy == oH {
		goto dx
	}
	goto ct
dy:
	oH = A9
	goto dz
aG:
	Bd = *(*int32)(unsafe.Add(a, uint32(e)+292))
	if 0 < Bd {
		goto R
	}
	oM = 2
	goto br
dA:
	if ja != 112 {
		goto R
	}
	goto aG
cu:
	m.StepsLeft = b - 1
	ja = Fn8716(m, g, 1, oJ, oK)
	a = m.M
	b = m.StepsLeft
	if oL != 91 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gz
	Bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(Bb)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gA
	if ja != 58 {
		goto R
	}
	goto aG
dB:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gz
	Ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(Ba)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gA
	switch ja - 78 {
	case 0, 2:
		goto aG
	case 1:
		goto R
	default:
		goto dA
	}
dC:
	if oE == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Be
	Bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(Bm)+4)) = Bg
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gA
	oM = 1
	goto br
cv:
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if Bi == 0 {
		goto dC
	}
	goto cw
cz:
	gB = d
	goto cA
cB:
	dH = 1114111
	goto cC
cD:
	jd = d
	goto cE
cF:
	gC = 1114111
	goto cG
cH:
	oQ = 1
	gD = gC + oQ
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gE&oQ == 0 {
		goto V
	}
	if gE != 1 {
		goto dD
	}
	oS = -2
dE:
	Bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Bq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Bp|Bq != 0 {
		goto V
	}
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if Br&1 != 0 {
		goto V
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oT = Bs + gE<<2
	if dH == oS {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(oT-4))) = dH
	oU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d <= 1114110 {
		goto dG
	}
	m.StepsLeft = b - 1
	Bx = Fn8667(m, c, oU+1)
	a = m.M
	b = m.StepsLeft
	if Bx == 0 {
		goto D
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oZ + 1
	By = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(By+oZ<<2))) = 1114112
D:
	je = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if je == 0 {
		goto S
	}
	if je != 25542640 {
		goto dH
	}
dI:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto S
V:
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = dH
	m.StepsLeft = b - 1
	Fn8668(m, c, ea+4, 2)
	a = m.M
	b = m.StepsLeft
	goto S
dD:
	Bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(Bo+gE<<2-8)))
	if dH < oR {
		goto V
	}
	oS = oR
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(oT-8))) = gD
	if gD != 1114112 {
		goto D
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Bt - 1
	goto D
dG:
	m.StepsLeft = b - 1
	Bu = Fn8667(m, c, oU+2)
	a = m.M
	b = m.StepsLeft
	if Bu == 0 {
		goto D
	}
	oV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oW = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oV + oW
	Bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oX = 2
	*(*int32)(unsafe.Add(a, uint32(Bv+oV<<(uint(oX)%32)))) = gD
	oY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oY + oW
	Bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Bw+oY<<(uint(oX)%32)))) = 1114112
	goto D
dH:
	m.StepsLeft = b - 1
	Fn1062(m, je)
	a = m.M
	b = m.StepsLeft
	goto dI
aA:
	switch d - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto dJ
	default:
	}
	if uint32(d) <= 255 {
		goto dK
	}
	if 27 < uint32(d-8206) {
		goto dL
	}
	if uint32(d-8208) < 24 {
		goto W
	}
dM:
	BE = 92
	*(*uint16)(unsafe.Add(a, uint32(bk)+10)) = uint16(BE)
	m.StepsLeft = b - 1
	BF = Fn8749(m, gF, bk+10, 0, 1)
	a = m.M
	b = m.StepsLeft
W:
	*(*uint16)(unsafe.Add(a, uint32(bk)+12)) = uint16(d)
	o1 = 1
dN:
	m.StepsLeft = b - 1
	BI = Fn8749(m, gF, bk+12, 0, o1)
	a = m.M
	b = m.StepsLeft
	goto cI
dO:
	BG = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(bk)+14)) = uint16(BG)
	BH = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bk)+12)) = uint16(BH)
	o1 = 2
	goto dN
dJ:
	BB = 92
	*(*uint16)(unsafe.Add(a, uint32(bk)+8)) = uint16(BB)
	m.StepsLeft = b - 1
	BC = Fn8749(m, gF, bk+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto W
dL:
	if 65535 < uint32(d) {
		goto dO
	}
	goto W
dK:
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	if BD&4 != 0 {
		goto dM
	}
	goto W
dv:
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(ay)
	m.StepsLeft = b - 1
	BX = Fn8749(m, e+100, e+292, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = ay
	goto bi
cJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	I = e
	aA = 0
	goto c
cL:
	cD = e + 100
	nN = 0
	Hi = m.G0
	eF = Hi - 16
	m.G0 = eF
	Hj = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if Hj != 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	Hr = Fn8702(m, j, cD, nN)
	a = m.M
	b = m.StepsLeft
bs:
	m.G0 = eF + 16
	ar = c
	aL = g
	ca = l
	aM = t
	aN = p
	n9 = B
	aO = f
	aP = e
	dD = j
	cb = d
	aQ = z
	aR = k
	oa = A
	cc = n
	aS = q
	aT = r
	cd = u
	ce = s
	cf = v
	cg = w
	aU = o
	goto bk
cK:
	if k&4 == 0 {
		goto E
	}
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cJ != 0 {
		goto dQ
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(B1)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	B2 = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	jn = int32(*(*int16)(unsafe.Add(a, uint32(gI)+4)))
	if jn < 0 {
		goto dR
	}
	gJ = jn >> 5
dS:
	if base.B2i32(gJ <= eS)|base.B2i32(uint32(gJ) <= uint32(eS)) != 0 {
		goto E
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(gI)+16))
	if jn&2 != 0 {
		goto dT
	}
	jo = B3
dU:
	pf = jo + eS<<1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(pf))))
	if ci&63488 != 55296 {
		gK = ci
		goto bt
	}
	if ci&1024 == 0 {
		goto dV
	}
	if eS <= 0 {
		aB = ci
		goto f
	}
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(pf-2))))
	if pi&64512 != 55296 {
		aB = ci
		goto f
	}
	aB = ci + pi<<10 - 56613888
f:
	if base.B2i32(uint32(aB-8234) < 4294967268)|base.B2i32(uint32(aB-8208) < 24) != 0 {
		goto E
	}
dW:
	if cJ != 0 {
		goto dX
	}
	pm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(pm)+4))
	*(*int32)(unsafe.Add(a, uint32(pm)+4)) = B7 + 1
	pn = *(*int32)(unsafe.Add(a, uint32(g)))
	B8 = *(*int32)(unsafe.Add(a, uint32(pn)+8))
	po = int32(*(*int16)(unsafe.Add(a, uint32(pn)+4)))
	if po < 0 {
		goto dY
	}
	jp = po >> 5
dZ:
	pp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B9 = *(*int32)(unsafe.Add(a, uint32(pp)+4))
	if B9 <= jp {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(pp)+4)) = jp
	goto X
d0:
	Ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Ca {
		I = e
		aA = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = 25837860
	Cb = *(*int32)(unsafe.Add(a, uint32(g)))
	jq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Cc = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+168)) = uint16(Cc)
	pq = 0
	if jq != 0 {
		goto d1
	}
	eT = Cb
d2:
	Cd = *(*int32)(unsafe.Add(a, uint32(eT)+16))
	jr = int32(*(*int16)(unsafe.Add(a, uint32(eT)+4)))
	if jr&2 != 0 {
		goto d3
	}
	pr = Cd
d4:
	Ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if jq != 0 {
		goto d5
	}
	ps = Ce + 4
d6:
	js = *(*int32)(unsafe.Add(a, uint32(ps)))
	Cf = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	if jr < 0 {
		goto d7
	}
	gL = jr >> 5
d8:
	if js < gL {
		goto d9
	}
	pt = gL
ea:
	pu = 0
	if pu <= js {
		goto eb
	}
	jt = pu
ec:
	m.StepsLeft = b - 1
	Cg = Fn8759(m, e+164, pq, pq, pr, jt, gL-jt)
	a = m.M
	b = m.StepsLeft
	Ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Ch {
		fS = c
		fT = g
		fU = l
		fV = t
		fW = p
		fX = B
		eO = f
		b9 = e
		fY = j
		fZ = d
		eP = z
		f0 = k
		f1 = A
		f2 = n
		f3 = q
		f4 = r
		f5 = u
		f6 = s
		f7 = v
		f8 = w
		f9 = o
		goto B
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(e)+172))
	ju = int32(*(*int16)(unsafe.Add(a, uint32(e)+168)))
	if ju < 0 {
		goto ed
	}
	pv = ju >> 5
ee:
	if pv < 5 {
		goto j
	}
	jv = *(*int32)(unsafe.Add(a, uint32(e)+180))
	jw = ju & 2
	if jw != 0 {
		goto ef
	}
	pw = jv
eg:
	Cj = int32(*(*uint16)(unsafe.Add(a, uint32(pw))))
	switch Cj - 91 {
	case 0:
		goto eh
	case 1:
		goto ei
	default:
		goto j
	}
E:
	goto d0
bt:
	if 255 < uint32(gK) {
		aB = gK
		goto f
	}
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[32]))))
	if B4&4 == 0 {
		goto E
	}
	goto dW
dQ:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	BZ = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	jk = int32(*(*int16)(unsafe.Add(a, uint32(cJ)+4)))
	if jk < 0 {
		goto ej
	}
	jl = jk >> 5
ek:
	if uint32(jl) <= uint32(gH) {
		goto E
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	if jk&2 != 0 {
		goto el
	}
	jm = B0
em:
	pb = jm + gH<<1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(pb))))
	if ch&63488 != 55296 {
		gK = ch
		goto bt
	}
	if ch&1024 == 0 {
		goto en
	}
	if gH <= 0 {
		aB = ch
		goto f
	}
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(pb-2))))
	if pe&64512 != 55296 {
		aB = ch
		goto f
	}
	aB = ch + pe<<10 - 56613888
	goto f
ej:
	jl = BZ
	goto ek
el:
	jm = cJ + 6
	goto em
en:
	pc = gH + 1
	if pc == jl {
		aB = ch
		goto f
	}
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(jm+pc<<1))))
	if pd&64512 != 56320 {
		aB = ch
		goto f
	}
	aB = ch<<10 + pd - 56613888
	goto f
dR:
	gJ = B2
	goto dS
dT:
	jo = gI + 6
	goto dU
dV:
	pg = eS + 1
	if pg == gJ {
		aB = ci
		goto f
	}
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(jo+pg<<1))))
	if ph&64512 != 56320 {
		aB = ci
		goto f
	}
	aB = ci<<10 + ph - 56613888
	goto f
dX:
	B5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	pj = B5 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = pj
	B6 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	pk = int32(*(*int16)(unsafe.Add(a, uint32(cJ)+4)))
	if pk < 0 {
		goto eo
	}
	pl = pk >> 5
ep:
	if pj != pl {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto X
eo:
	pl = B6
	goto ep
dY:
	jp = B8
	goto dZ
d1:
	eT = jq
	goto d2
d3:
	pr = eT + 6
	goto d4
d5:
	ps = u
	goto d6
d7:
	gL = Cf
	goto d8
d9:
	pt = js
	goto ea
eb:
	jt = pt
	goto ec
ed:
	pv = Ci
	goto ee
bu:
	if C < 0 {
		goto j
	}
	j4 = int32(*(*int16)(unsafe.Add(a, uint32(e)+168)))
	qW = j4 >> 5
	e4 = e + 164
	qX = 61
	if eg < 0 {
		goto eq
	}
	qY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if j4 < 0 {
		goto er
	}
	j5 = qW
es:
	if eg < j5 {
		goto et
	}
	qZ = j5
eu:
	q0 = qY
	e5 = qZ
ev:
	if j4 < 0 {
		goto ew
	}
	q1 = qW
ex:
	j6 = q1 - e5
	q2 = 0
	CU = m.G0
	j7 = CU - 16
	m.G0 = j7
	CV = *(*int32)(unsafe.Add(a, uint32(e4)+16))
	CW = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(e4)+4)))
	*(*uint16)(unsafe.Add(a, uint32(j7)+14)) = uint16(qX)
	if q3&2 != 0 {
		goto ey
	}
	j8 = CV
ez:
	q4 = base.I32_extend16_s(q3)
	if q4 < 0 {
		goto eA
	}
	g5 = q4 >> 5
eB:
	if e5 < g5 {
		goto eC
	}
	q5 = g5
eD:
	q6 = 0
	if q6 <= e5 {
		goto eE
	}
	j9 = q6
eF:
	q7 = g5 - j9
	if j6 < q7 {
		goto eG
	}
	q8 = q7
eH:
	q9 = 0
	if q9 <= j6 {
		goto eI
	}
	ka = q9
eJ:
	if ka <= 0 {
		g7 = q2
		goto bv
	}
	g6 = j8 + j9<<1
	ra = ka << 1
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(g6))))
	if qX == CX {
		goto eL
	}
	rb = 2
	rc = ra - rb
	if rc != 0 {
		g6 = g6 + rb
		ra = rc
		goto eK
	}
	g7 = q2
bv:
	m.G0 = j7 + 16
	if g7 != 0 {
		goto eM
	}
	g8 = -1
eN:
	rd = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+296)) = uint16(rd)
	re = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = re
	*(*uint16)(unsafe.Add(a, uint32(e)+232)) = uint16(rd)
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = re
	CY = *(*int32)(unsafe.Add(a, uint32(e)+164))
	rf = *(*int32)(unsafe.Add(a, uint32(CY)+12))
	if j3|base.B2i32(uint32(C) <= uint32(g8)) == 0 {
		goto eO
	}
	rg = e + 292
	m.StepsLeft = b - 1
	m.T0[rf].(func(*base.Module, int32, int32, int32, int32))(m, e+164, eg, C, rg)
	a = m.M
	b = m.StepsLeft
	if j3 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	C1 = Fn8750(m, e+228, rg, 0)
	a = m.M
	b = m.StepsLeft
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+296)))
	if rh&1 != 0 {
		goto eP
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(e)+300))
	ri = base.I32_extend16_s(rh)
	if ri < 0 {
		goto eQ
	}
	rj = int32(uint32(ri&65504) >> 5)
eR:
	rk = rj
eS:
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = 25837816
	Lv = *(*int64)(unsafe.Add(a, uint32(e)+360))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Lv
	rl = e + 24
	eh = e + 292
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+4)))
	if rm&17 != 0 {
		goto Y
	}
	rn = *(*int32)(unsafe.Add(a, uint32(rl)+4))
	if rn < 0 {
		goto eT
	}
	rr = 0
	C8 = *(*int32)(unsafe.Add(a, uint32(rl)))
	m.StepsLeft = b - 1
	C9 = Fn8759(m, eh, rr, rk, C8, rr, rn)
	a = m.M
	b = m.StepsLeft
Y:
	ei = e + 292
	cM = e + 228
	Da = m.G0
	i = Da - 256
	m.G0 = i
	Db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Db {
		dn = c
		aH = g
		do = l
		dp = t
		dq = p
		dr = B
		aK = f
		aC = e
		K = j
		eA = i
		ds = d
		dt = z
		eB = D
		du = k
		eC = E
		dv = A
		cC = n
		eD = C
		dw = q
		dx = r
		bZ = u
		dy = s
		dz = v
		dA = w
		dB = o
		goto F
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	Dd = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if Dc|Dd != 0 {
		dn = c
		aH = g
		do = l
		dp = t
		dq = p
		dr = B
		aK = f
		aC = e
		K = j
		eA = i
		ds = d
		dt = z
		eB = D
		du = k
		eC = E
		dv = A
		cC = n
		eD = C
		dw = q
		dx = r
		bZ = u
		dy = s
		dz = v
		dA = w
		dB = o
		goto F
	}
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+4)))
	kb = base.I32_extend16_s(rs)
	if rs&17 != 0 {
		kc = 0
		goto bw
	}
	if kb&2 != 0 {
		kc = e + 298
		goto bw
	}
	De = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	kc = De
bw:
	Df = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if kb < 0 {
		goto eU
	}
	rt = kb >> 5
eV:
	e6 = rt
	g9 = kc
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e6 < 0 {
		goto eX
	}
	if e6 == 0 {
		goto bx
	}
	Dg = int32(*(*uint16)(unsafe.Add(a, uint32(g9))))
	ha = Dg
	rv = e6 - 1
eY:
	if 127 < uint32(ha) {
		goto aH
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ha)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(Dh)>>(uint(ha)%32))&1 != 0 {
		e6 = rv
		g9 = g9 + 2
		goto eW
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	dn = c
	aH = g
	do = l
	dp = t
	dq = p
	dr = B
	aK = f
	aC = e
	K = j
	eA = i
	ds = d
	dt = z
	eB = D
	du = k
	eC = E
	dv = A
	cC = n
	eD = C
	dw = q
	dx = r
	bZ = u
	dy = s
	dz = v
	dA = w
	dB = o
F:
	m.G0 = eA + 256
	xT = 0
	GO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if GO <= xT {
		goto eZ
	}
	eE = xT
e0:
	iu = aC + 228
	*(*int32)(unsafe.Add(a, uint32(iu))) = 25837860
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+4)))
	if G1&4 == 0 {
		goto aI
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(iu)+16))
	xX = G2 - 4
	G3 = *(*int32)(unsafe.Add(a, uint32(xX)))
	xY = G3 - 1
	*(*int32)(unsafe.Add(a, uint32(xX))) = xY
	if xY != 0 {
		goto aI
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(iu)+16))
	xZ = G4 - 4
	if xZ == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, xZ)
	a = m.M
	b = m.StepsLeft
aI:
	iv = aC + 292
	*(*int32)(unsafe.Add(a, uint32(iv))) = 25837860
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+4)))
	if G5&4 == 0 {
		goto aJ
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(iv)+16))
	x0 = G6 - 4
	G7 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x1 = G7 - 1
	*(*int32)(unsafe.Add(a, uint32(x0))) = x1
	if x1 != 0 {
		goto aJ
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(iv)+16))
	x2 = G8 - 4
	if x2 == 25542640 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, x2)
	a = m.M
	b = m.StepsLeft
aJ:
	G9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 0 < G9 {
		fS = dn
		fT = aH
		fU = do
		fV = dp
		fW = dq
		fX = dr
		eO = aK
		b9 = aC
		fY = K
		fZ = ds
		eP = dt
		f0 = du
		f1 = dv
		f2 = cC
		f3 = dw
		f4 = dx
		f5 = bZ
		f6 = dy
		f7 = dz
		f8 = dA
		f9 = dB
		goto B
	}
	if eE == 0 {
		goto e1
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if nL != 0 {
		goto e2
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Hc = *(*int32)(unsafe.Add(a, uint32(x6)+4))
	*(*int32)(unsafe.Add(a, uint32(x6)+4)) = Hc + eE
	x7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	Hd = *(*int32)(unsafe.Add(a, uint32(x7)+8))
	x8 = int32(*(*int16)(unsafe.Add(a, uint32(x7)+4)))
	if x8 < 0 {
		goto e3
	}
	nM = x8 >> 5
e4:
	x9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	He = *(*int32)(unsafe.Add(a, uint32(x9)+4))
	if He <= nM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(x9)+4)) = nM
aK:
	Hf = *(*int32)(unsafe.Add(a, uint32(aC)+180))
	ya = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+168)))
	if ya&2 != 0 {
		goto e5
	}
	yb = Hf
e6:
	Hg = *(*int32)(unsafe.Add(a, uint32(aC)+172))
	yc = base.I32_extend16_s(ya)
	if yc < 0 {
		goto e7
	}
	iw = yc >> 5
e8:
	yd = iw >> 31 & iw
	ye = iw - yd
	if eE < ye {
		goto e9
	}
	yf = ye
fa:
	m.StepsLeft = b - 1
	Hh = Fn8749(m, aC+100, yb, yd, yf)
	a = m.M
	b = m.StepsLeft
	fS = dn
	fT = aH
	fU = do
	fV = dp
	fW = dq
	fX = dr
	eO = aK
	b9 = aC
	fY = K
	fZ = ds
	eP = dt
	f0 = du
	f1 = dv
	f2 = cC
	f3 = dw
	f4 = dx
	f5 = bZ
	f6 = dy
	f7 = dz
	f8 = dA
	f9 = dB
	goto B
ei:
	if jw != 0 {
		goto fb
	}
	qx = jv + 2
fc:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(qx))))
	switch gY - 78 {
	case 0, 2:
		goto fd
	case 1:
		goto j
	default:
	}
	if gY != 112 {
		goto j
	}
fd:
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 2
	ee = e + 164
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+4)))
	jT = base.I32_extend16_s(qy)
	if qy&17 != 0 {
		gZ = 0
		goto by
	}
	if jT&2 != 0 {
		gZ = e + 170
		goto by
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	gZ = CJ
by:
	qz = *(*int32)(unsafe.Add(a, uint32(e+356)))
	jU = gZ + qz<<1
	CK = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if jT < 0 {
		goto fe
	}
	qA = jT >> 5
ff:
	jV = qA - qz
	if jV <= 0 {
		g1 = jU
		goto aL
	}
	qB = 1
	e1 = jU
	qC = jV + qB
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	if uint32(g0) <= 255 {
		goto fh
	}
	qD = 65535
	if base.B2i32(uint32((g0-8234)&qD) < 65508)|base.B2i32(uint32((g0-8208)&qD) < 24) != 0 {
		g1 = e1
		goto aL
	}
fi:
	qE = 1
	qF = qC - qE
	if qE < qF {
		e1 = e1 + 2
		qC = qF
		goto fg
	}
	g1 = jU + jV<<(uint(qB)%32)
aL:
	e2 = (g1 - gZ) >> 1
	CM = *(*int32)(unsafe.Add(a, uint32(e)+172))
	jW = int32(*(*int16)(unsafe.Add(a, uint32(e)+168)))
	if jW < 0 {
		goto fj
	}
	ef = jW >> 5
fk:
	if base.B2i32(e2 == ef)|base.B2i32(uint32(ef) <= uint32(e2)) != 0 {
		goto j
	}
	CN = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if jW&2 != 0 {
		goto fl
	}
	qG = CN
fm:
	CO = int32(*(*uint16)(unsafe.Add(a, uint32(e2<<1+qG))))
	if CO != 123 {
		goto j
	}
	qH = 1
	qI = 125
	jX = e2 + qH
	if jX < ef {
		goto fn
	}
	qJ = ef
fo:
	if -1 <= e2 {
		goto fp
	}
	e3 = 0
fq:
	jY = ef - e3
	qK = 0
	CP = m.G0
	jZ = CP - 16
	m.G0 = jZ
	CQ = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	CR = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+4)))
	*(*uint16)(unsafe.Add(a, uint32(jZ)+14)) = uint16(qI)
	if qL&2 != 0 {
		goto fr
	}
	j0 = CQ
fs:
	qM = base.I32_extend16_s(qL)
	if qM < 0 {
		goto ft
	}
	g2 = qM >> 5
fu:
	if e3 < g2 {
		goto fv
	}
	qN = g2
fw:
	qO = 0
	if qO <= e3 {
		goto fx
	}
	j1 = qO
fy:
	qP = g2 - j1
	if jY < qP {
		goto fz
	}
	qQ = qP
fA:
	qR = 0
	if qR <= jY {
		goto fB
	}
	j2 = qR
fC:
	if j2 <= 0 {
		g4 = qK
		goto bz
	}
	g3 = j0 + j1<<1
	qS = j2 << 1
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(g3))))
	if qI == CS {
		goto fE
	}
	qT = 2
	qU = qS - qT
	if qU != 0 {
		g3 = g3 + qT
		qS = qU
		goto fD
	}
	g4 = qK
bz:
	m.G0 = jZ + 16
	if g4 != 0 {
		goto fF
	}
	qV = -1
fG:
	eg = jX
	j3 = base.B2i32(gY == 78)
	D = base.B2i32(gY != 80)
	E = qH
	C = qV
	goto bu
eh:
	if jw != 0 {
		goto fH
	}
	px = jv + 2
fI:
	Ck = int32(*(*uint16)(unsafe.Add(a, uint32(px))))
	if Ck != 58 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = 2
	jx = e + 164
	py = int32(*(*uint16)(unsafe.Add(a, uint32(jx)+4)))
	jy = base.I32_extend16_s(py)
	if py&17 != 0 {
		gM = 0
		goto bA
	}
	if jy&2 != 0 {
		gM = e + 170
		goto bA
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(jx)+16))
	gM = Cl
bA:
	pz = *(*int32)(unsafe.Add(a, uint32(e+356)))
	jz = gM + pz<<1
	Cm = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	if jy < 0 {
		goto fJ
	}
	pA = jy >> 5
fK:
	jA = pA - pz
	if jA <= 0 {
		gO = jz
		goto aM
	}
	pB = 1
	eU = jz
	pC = jA + pB
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	if uint32(gN) <= 255 {
		goto fM
	}
	pD = 65535
	if base.B2i32(uint32((gN-8234)&pD) < 65508)|base.B2i32(uint32((gN-8208)&pD) < 24) != 0 {
		gO = eU
		goto aM
	}
fN:
	pE = 1
	pF = pC - pE
	if pE < pF {
		eU = eU + 2
		pC = pF
		goto fL
	}
	gO = jz + jA<<(uint(pB)%32)
aM:
	eV = (gO - gM) >> 1
	Co = *(*int32)(unsafe.Add(a, uint32(e)+172))
	jB = int32(*(*int16)(unsafe.Add(a, uint32(e)+168)))
	if jB < 0 {
		goto fO
	}
	eb = jB >> 5
fP:
	if base.B2i32(eb <= eV)|base.B2i32(uint32(eb) <= uint32(eV)) == 0 {
		goto fQ
	}
	eW = eV
	pJ = 1
fR:
	if eW < eb {
		goto fS
	}
	pK = eb
fT:
	pL = 0
	if pL <= eW {
		goto fU
	}
	eX = pL
fV:
	jC = eb - eX
	jD = e + 164
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(jD)+4)))
	if pM&1 != 0 {
		goto fW
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(jD)+16))
	jE = base.I32_extend16_s(pM)
	if jE&2 != 0 {
		goto fX
	}
	jF = Cq
fY:
	Cr = *(*int32)(unsafe.Add(a, uint32(jD)+8))
	if jE < 0 {
		goto fZ
	}
	gP = jE >> 5
f0:
	if eX < gP {
		goto f1
	}
	pN = gP
f2:
	pO = 0
	if pO <= eX {
		goto f3
	}
	jG = pO
f4:
	H = jF + jG<<1
	pP = gP - jG
	if jC < pP {
		goto f5
	}
	pQ = pP
f6:
	pR = 0
	if pR <= jC {
		goto f7
	}
	cj = pR
f8:
	Cs = 25837810
	pS = 2
	if base.B2i32(H == 0)|base.B2i32(cj < -1) != 0 {
		goto g
	}
	if cj&pS < 0 {
		goto f9
	}
	aG = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	if base.B2i32(aG&-2048 == 55296)|1 == 0 {
		goto ga
	}
	eZ = 4
	if cj < 0 {
		goto gb
	}
	if cj < pS {
		goto g
	}
	qr = cj << 1
	if qr == 2 {
		goto g
	}
	qs = H + qr
	ck = H
	e0 = H + eZ
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = ck + 2
	CD = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if CD != aG {
		goto aN
	}
	gW = 2
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CE = int32(*(*uint16)(unsafe.Add(a, uint32(ck+gW))))
	CF = int32(*(*uint16)(unsafe.Add(a, uint32(gW)+uint32(_consts[34]))))
	if CE != CF {
		goto aN
	}
	qu = gW + 2
	if eZ != qu {
		gW = qu
		goto gd
	}
	if base.B2i32(aG&64512 != 56320)|base.B2i32(H == ck) == 0 {
		goto ge
	}
gf:
	if e0 == qs {
		cl = ck
		goto k
	}
	CH = int32(*(*uint16)(unsafe.Add(a, uint32(e0-2))))
	if CH&-1024 != 55296 {
		cl = ck
		goto k
	}
	CI = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	if CI&64512 != 56320 {
		cl = ck
		goto k
	}
aN:
	if qt != qs-eZ+2 {
		ck = qt
		e0 = e0 + 2
		goto gc
	}
g:
	cl = 0
k:
	gX = cl
bB:
	if gX != 0 {
		goto gg
	}
	qv = -1
gh:
	qw = qv
gi:
	eg = eW
	j3 = 0
	D = pJ
	E = 2
	C = qw
	goto bu
ef:
	pw = n
	goto eg
fH:
	px = s
	goto fI
fJ:
	pA = Cm
	goto fK
fM:
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+uint32(_consts[32]))))
	if Cn&4 != 0 {
		goto fN
	}
	gO = eU
	goto aM
fO:
	eb = Co
	goto fP
fQ:
	Cp = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if jB&2 != 0 {
		goto gj
	}
	pG = Cp
gk:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(eV<<1+pG))))
	pI = 94
	eW = eV + base.B2i32(pH == pI)
	pJ = base.B2i32(pH != pI)
	goto fR
gj:
	pG = n
	goto gk
fS:
	pK = eW
	goto fT
fU:
	eX = pK
	goto fV
fW:
	qw = -1
	goto gi
fX:
	jF = e + 170
	goto fY
fZ:
	gP = Cr
	goto f0
f1:
	pN = eX
	goto f2
f3:
	jG = pN
	goto f4
f5:
	pQ = jC
	goto f6
f7:
	cj = pQ
	goto f8
aO:
	gX = jS
	goto bB
f9:
	ec = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	if ec == 0 {
		jS = H
		goto aO
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	jH = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	if jH|base.B2i32(ec&63488 == 55296) == 0 {
		goto gl
	}
	if gQ&65535 == 0 {
		goto g
	}
	cK = H
	pT = gQ
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = cK + 2
	if pT&65535 != ec {
		goto aP
	}
	if jH != 0 {
		goto gn
	}
	jJ = jI
gp:
	if base.B2i32(ec&64512 != 56320)|base.B2i32(H == cK) == 0 {
		goto gq
	}
gr:
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(jJ-2))))
	if Cu&64512 != 55296 {
		cl = cK
		goto k
	}
	Cv = int32(*(*uint16)(unsafe.Add(a, uint32(jJ))))
	if Cv&64512 != 56320 {
		cl = cK
		goto k
	}
aP:
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(jI))))
	if pY != 0 {
		cK = jI
		pT = pY
		goto gm
	}
	goto g
gs:
	pZ = H
	p0 = gQ
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p0&65535 == 0 {
		goto g
	}
	jK = pZ + 2
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(jK))))
	if p1 != ec {
		pZ = jK
		p0 = p1
		goto gt
	}
	cl = jK
	goto k
gl:
	if gQ&65535 != ec {
		goto gs
	}
	jS = H
	goto aO
gn:
	gR = 2
	pU = jH
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(cK+gR))))
	if pV == 0 {
		goto g
	}
	if pV != pU&65535 {
		goto aP
	}
	pW = gR + 2
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(gR)+uint32(_consts[35]))))
	if pX != 0 {
		gR = pW
		pU = pX
		goto gu
	}
	jJ = cK + pW
	goto gp
gq:
	Ct = int32(*(*uint16)(unsafe.Add(a, uint32(cK-2))))
	if Ct&64512 == 55296 {
		goto aP
	}
	goto gr
ga:
	if cj < 0 {
		goto gv
	}
	if cj == 0 {
		goto g
	}
	gT = H
	qi = cj << 1
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cy = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	if aG == Cy {
		jS = gT
		goto aO
	}
	qj = 2
	qk = qi - qj
	if qk != 0 {
		gT = gT + qj
		qi = qk
		goto gw
	}
	goto g
gv:
	if aG&63488 != 55296 {
		goto gx
	}
	p7 = 0
	if H == p7 {
		cL = p7
		goto t
	}
	p8 = 0
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if p9 == p8 {
		cL = p8
		goto t
	}
	jM = H + 2
	if p9 == aG {
		goto gy
	}
	qc = 0
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(jM))))
	if qd == qc {
		cL = qc
		goto t
	}
	qe = qd
	jN = aG & 56320
gz:
	ed = H
	qf = qe
	gS = jM
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qf != aG {
		goto bC
	}
	if jN == 55296 {
		goto gB
	}
	if jN != 56320 {
		cL = gS
		goto t
	}
	Cw = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	if Cw&64512 == 55296 {
		goto bC
	}
	cL = gS
t:
	gX = cL
	goto bB
G:
	cL = eY
	goto t
gx:
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if p2 == aG {
		eY = H
		goto G
	}
	p3 = H
	p4 = p2
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = 0
	if p4 == p5 {
		cL = p5
		goto t
	}
	jL = p3 + 2
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(jL))))
	if p6 != aG {
		p3 = jL
		p4 = p6
		goto gC
	}
	eY = jL
	goto G
gy:
	qa = 55296
	if aG&56320 != qa {
		eY = H
		goto G
	}
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(jM))))
	if qb&64512 == 56320 {
		qe = qb
		jN = qa
		goto gz
	}
	eY = H
	goto G
gD:
	cL = 0
	goto t
bD:
	qh = 2
	if jO != 0 {
		ed = ed + qh
		qf = jO
		gS = gS + qh
		goto gA
	}
	goto gD
gB:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(ed+4))))
	if qg&64512 == 56320 {
		jO = qg
		goto bD
	}
	eY = ed + 2
	goto G
bC:
	Cx = int32(*(*uint16)(unsafe.Add(a, uint32(ed+4))))
	jO = Cx
	goto bD
gb:
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if ql == 0 {
		goto g
	}
	qm = H + eZ
	qn = ql
	dI = H
	jP = H + 2
	jQ = qm
	jR = qm - 2
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qn&65535 != aG {
		goto aQ
	}
	gU = 2
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(dI+gU))))
	if qo == 0 {
		goto g
	}
	Cz = int32(*(*uint16)(unsafe.Add(a, uint32(gU)+uint32(_consts[34]))))
	if qo != Cz {
		goto aQ
	}
	qp = gU + 2
	if eZ != qp {
		gU = qp
		goto gF
	}
	if base.B2i32(H == dI)|base.B2i32(aG&64512 != 56320) == 0 {
		goto gG
	}
gH:
	CB = int32(*(*uint16)(unsafe.Add(a, uint32(jR))))
	if CB&64512 != 55296 {
		cl = dI
		goto k
	}
	CC = int32(*(*uint16)(unsafe.Add(a, uint32(jQ))))
	if CC&64512 != 56320 {
		cl = dI
		goto k
	}
aQ:
	gV = 2
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(jP))))
	if qq != 0 {
		qn = qq
		dI = dI + gV
		jP = jP + gV
		jQ = jQ + gV
		jR = jR + gV
		goto gE
	}
	goto g
gG:
	CA = int32(*(*uint16)(unsafe.Add(a, uint32(dI-2))))
	if CA&64512 == 55296 {
		goto aQ
	}
	goto gH
ge:
	CG = int32(*(*uint16)(unsafe.Add(a, uint32(ck-2))))
	if CG&64512 == 55296 {
		goto aN
	}
	goto gf
gg:
	qv = (gX - jF) >> 1
	goto gh
fb:
	qx = s
	goto fc
fe:
	qA = CK
	goto ff
fh:
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[32]))))
	if CL&4 != 0 {
		goto fi
	}
	g1 = e1
	goto aL
fj:
	ef = CM
	goto fk
fl:
	qG = n
	goto fm
fn:
	qJ = jX
	goto fo
fp:
	e3 = qJ
	goto fq
fr:
	j0 = e + 170
	goto fs
ft:
	g2 = CR
	goto fu
fv:
	qN = e3
	goto fw
fx:
	j1 = qN
	goto fy
fz:
	qQ = jY
	goto fA
fB:
	j2 = qQ
	goto fC
fE:
	g4 = g3
	goto bz
fF:
	qV = (g4 - j0) >> 1
	goto fG
eq:
	CT = *(*int32)(unsafe.Add(a, uint32(e)+172))
	q0 = CT
	e5 = 0
	goto ev
er:
	j5 = qY
	goto es
et:
	qZ = eg
	goto eu
ew:
	q1 = q0
	goto ex
ey:
	j8 = e + 170
	goto ez
eA:
	g5 = CW
	goto eB
eC:
	q5 = e5
	goto eD
eE:
	j9 = q5
	goto eF
eG:
	q8 = j6
	goto eH
eI:
	ka = q8
	goto eJ
eL:
	g7 = g6
	goto bv
eM:
	g8 = (g7 - j8) >> 1
	goto eN
eO:
	m.StepsLeft = b - 1
	m.T0[rf].(func(*base.Module, int32, int32, int32, int32))(m, e4, eg, g8, e+292)
	a = m.M
	b = m.StepsLeft
	CZ = *(*int32)(unsafe.Add(a, uint32(e)+164))
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+12))
	m.StepsLeft = b - 1
	m.T0[C0].(func(*base.Module, int32, int32, int32, int32))(m, e4, g8+1, C, e+228)
	a = m.M
	b = m.StepsLeft
	goto Y
eP:
	C2 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+296)) = uint16(C2)
	rk = 0
	goto eS
eQ:
	rj = C3
	goto eR
eT:
	if rm&4 == 0 {
		goto aR
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	ro = C4 - 4
	C5 = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = C5 - 1
	*(*int32)(unsafe.Add(a, uint32(ro))) = rp
	if rp != 0 {
		goto aR
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	rq = C6 - 4
	if rq == 25542640 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1062(m, rq)
	a = m.M
	b = m.StepsLeft
aR:
	C7 = 1
	*(*uint16)(unsafe.Add(a, uint32(eh)+4)) = uint16(C7)
	*(*int64)(unsafe.Add(a, uint32(eh)+12)) = 0
	goto Y
eU:
	rt = Df
	goto eV
bE:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+252)) = e8
	rA = 40
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = rA
	*(*uint16)(unsafe.Add(a, uint32(i)+208)) = uint16(e8)
	*(*int32)(unsafe.Add(a, uint32(i)+200)) = i + 209
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = e8
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = rA
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = i + 153
	*(*uint16)(unsafe.Add(a, uint32(i)+152)) = uint16(e8)
	y = i + 200
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+4)))
	kf = base.I32_extend16_s(rB)
	if rB&17 != 0 {
		ej = e8
		goto bF
	}
	if kf&2 != 0 {
		ej = e + 298
		goto bF
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	ej = Dm
bF:
	Dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Dn {
		goto aS
	}
	Do = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if kf < 0 {
		goto gI
	}
	cm = kf >> 5
gJ:
	hd = ej
	e9 = cm
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e9 < 0 {
		goto gL
	}
	if e9 == 0 {
		goto bG
	}
	Dp = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	he = Dp
	rD = e9 - 1
gM:
	if uint32(he&65535) <= 127 {
		goto gN
	}
gO:
	*(*int32)(unsafe.Add(a, uint32(f))) = 26
gP:
	x = i + 144
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+4)))
	ki = base.I32_extend16_s(rT)
	if rT&17 != 0 {
		ek = 0
		goto bH
	}
	if ki&2 != 0 {
		ek = e + 234
		goto bH
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	ek = Dz
bH:
	DA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < DA {
		goto aT
	}
	DB = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if ki < 0 {
		goto gQ
	}
	cn = ki >> 5
gR:
	hk = ek
	fa = cn
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fa < 0 {
		goto gT
	}
	if fa == 0 {
		goto bI
	}
	DC = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	hl = DC
	rV = fa - 1
gU:
	if uint32(hl&65535) <= 127 {
		goto gV
	}
gW:
	*(*int32)(unsafe.Add(a, uint32(f))) = 26
gX:
	DM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < DM {
		N = c
		O = g
		P = l
		Q = t
		R = p
		S = B
		T = f
		U = e
		V = j
		J = i
		W = d
		X = z
		Y = D
		Z = k
		an = x
		aa = E
		ao = y
		ab = A
		ac = n
		ad = C
		ae = q
		af = r
		ag = u
		ah = s
		ai = v
		aj = w
		ak = o
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(y)))
	DN = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	sb = int32(*(*int16)(unsafe.Add(a, uint32(cM)+4)))
	if sb < 0 {
		goto gY
	}
	sc = sb >> 5
gZ:
	if 0 < sc {
		goto g0
	}
	wT = 0
	Ge = m.G0
	cz = Ge - 16
	m.G0 = cz
	fD = -1
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = fD
	*(*int32)(unsafe.Add(a, uint32(cz))) = wT
	wU = 25566287
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = wU
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = wU
	if el == wT {
		bW = fD
		goto l
	}
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if wV == 0 {
		bW = fD
		goto l
	}
	wW = wV
	wX = el
	nk = 1
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = wW
	fE = wX + 1
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ie-65)&255) < 26 {
		goto g3
	}
	nl = ie
g4:
	nm = nl & 255
	switch nm - 32 {
	case 0, 13:
		goto bJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto g5
	default:
	}
	if nm == 95 {
		goto bJ
	}
g5:
	if 4 < uint32((nl-9)&255) {
		goto g6
	}
bJ:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if wY != 0 {
		ie = wY
		fE = fE + 1
		goto g2
	}
	w1 = nk
g7:
	if w1 < 2 {
		bW = fD
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	ih = int32(uint32(ig) >> 1)
	if uint32(ig) <= 161 {
		goto g8
	}
	if uint32(ig) <= 215 {
		goto g9
	}
	if uint32(ig) <= 251 {
		goto ha
	}
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+3)))
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+2)))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+1)))
	if ih == 126 {
		goto hb
	}
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+4)))
	bW = Gi | (w3<<16 | w4<<24 | w2<<8)
l:
	w5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if w5 != 25542640 {
		goto hc
	}
hd:
	m.G0 = cz + 16
	if bW != -1 {
		goto he
	}
	nn = *(*int32)(unsafe.Add(a, uint32(y)))
	w6 = 0
	Gk = m.G0
	cA = Gk - 16
	m.G0 = cA
	fF = -1
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(cA))) = w6
	w7 = 25561914
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = w7
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = w7
	if nn == w6 {
		bX = fF
		goto m
	}
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(nn))))
	if w8 == 0 {
		bX = fF
		goto m
	}
	w9 = w8
	xa = nn
	no = 1
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = w9
	fG = xa + 1
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ii-65)&255) < 26 {
		goto hh
	}
	np = ii
hi:
	nq = np & 255
	switch nq - 32 {
	case 0, 13:
		goto bK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto hj
	default:
	}
	if nq == 95 {
		goto bK
	}
hj:
	if 4 < uint32((np-9)&255) {
		goto hk
	}
bK:
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if xb != 0 {
		ii = xb
		fG = fG + 1
		goto hg
	}
	xe = no
hl:
	if xe < 2 {
		bX = fF
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	ik = int32(uint32(ij) >> 1)
	if uint32(ij) <= 161 {
		goto hm
	}
	if uint32(ij) <= 215 {
		goto hn
	}
	if uint32(ij) <= 251 {
		goto ho
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+3)))
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+2)))
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+1)))
	if ik == 126 {
		goto hp
	}
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+4)))
	bX = Go | (xg<<16 | xh<<24 | xf<<8)
m:
	xi = *(*int32)(unsafe.Add(a, uint32(cA)))
	if xi != 25542640 {
		goto hq
	}
hr:
	m.G0 = cA + 16
	if bX != -1 {
		goto hs
	}
	xj = 0
	nr = *(*int32)(unsafe.Add(a, uint32(y)))
	Gq = m.G0
	cB = Gq - 16
	m.G0 = cB
	fH = -1
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = fH
	*(*int32)(unsafe.Add(a, uint32(cB))) = xj
	xk = 25550928
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = xk
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = xk
	if nr == xj {
		bY = fH
		goto n
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	if xl == 0 {
		bY = fH
		goto n
	}
	xm = xl
	xn = nr
	ns = 1
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = xm
	fI = xn + 1
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((il-65)&255) < 26 {
		goto hv
	}
	nt = il
hw:
	nu = nt & 255
	switch nu - 32 {
	case 0, 13:
		goto bL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto hx
	default:
	}
	if nu == 95 {
		goto bL
	}
hx:
	if 4 < uint32((nt-9)&255) {
		goto hy
	}
bL:
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if xo != 0 {
		il = xo
		fI = fI + 1
		goto hu
	}
	xr = ns
hz:
	if xr < 2 {
		bY = fH
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	in = int32(uint32(im) >> 1)
	if uint32(im) <= 161 {
		goto hA
	}
	if uint32(im) <= 215 {
		goto hB
	}
	if uint32(im) <= 251 {
		goto hC
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+3)))
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+2)))
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if in == 126 {
		goto hD
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+4)))
	bY = Gu | (xt<<16 | xu<<24 | xs<<8)
n:
	xv = *(*int32)(unsafe.Add(a, uint32(cB)))
	if xv != 25542640 {
		goto hE
	}
hF:
	m.G0 = cB + 16
	if uint32(bY) < 76 {
		goto hG
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(y)))
	nv = 25837790
	nw = Gw
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = nv
	io = 256
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(nx))))
	switch dU - 32 {
	case 0, 13:
		goto bM
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto hJ
	default:
	}
	if dU == 95 {
		goto bM
	}
hJ:
	if 4 < uint32((dU-9)&255) {
		goto hK
	}
bM:
	nx = nx + 1
	io = io + 256
	goto hI
hL:
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+4)))
	kd = base.I32_extend16_s(rw)
	if rw&17 != 0 {
		ke = 0
		goto bN
	}
	if kd&2 != 0 {
		ke = e + 234
		goto bN
	}
	Di = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	ke = Di
bN:
	Dj = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if kd < 0 {
		goto hM
	}
	rx = kd >> 5
hN:
	e7 = rx
	hb = ke
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e7 < 0 {
		goto hP
	}
	if e7 == 0 {
		goto bE
	}
	Dk = int32(*(*uint16)(unsafe.Add(a, uint32(hb))))
	hc = Dk
	rz = e7 - 1
hQ:
	if 127 < uint32(hc) {
		goto aH
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hc)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(Dl)>>(uint(hc)%32))&1 != 0 {
		e7 = rz
		hb = hb + 2
		goto hO
	}
	goto aH
bx:
	goto hL
eX:
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(g9))))
	if ru != 0 {
		ha = ru
		rv = e6
		goto eY
	}
	goto bx
hM:
	rx = Dj
	goto hN
hP:
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(hb))))
	if ry != 0 {
		hc = ry
		rz = e7
		goto hQ
	}
	goto bE
aS:
	goto gP
gI:
	cm = Do
	goto gJ
bG:
	Dr = *(*int32)(unsafe.Add(a, uint32(y)+52))
	rE = 0
	m.StepsLeft = b - 1
	Ds = Fn8438(m, y, cm+Dr+1, rE, f)
	a = m.M
	b = m.StepsLeft
	if Ds == rE {
		goto aS
	}
	rF = *(*int32)(unsafe.Add(a, uint32(y)+52))
	rG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < cm {
		goto hR
	}
	rQ = rG
	rR = rF
hS:
	rS = rR + cm
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = rS
	Dy = 0
	*(*uint8)(unsafe.Add(a, uint32(rS+rQ))) = uint8(Dy)
	goto aS
gL:
	rC = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	if rC != 0 {
		he = rC
		rD = e9
		goto gM
	}
	goto bG
gN:
	Dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(he)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(Dq)>>(uint(he)%32))&1 != 0 {
		hd = hd + 2
		e9 = rD
		goto gK
	}
	goto gO
hR:
	kg = rF + rG
	if cm&1 != 0 {
		goto hT
	}
	rJ = kg
	rK = ej
	rL = cm
hU:
	if cm != 1 {
		goto hV
	}
hW:
	Dw = *(*int32)(unsafe.Add(a, uint32(y)))
	Dx = *(*int32)(unsafe.Add(a, uint32(y)+52))
	rQ = Dw
	rR = Dx
	goto hS
hT:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	if uint32(hf) <= 127 {
		goto hX
	}
hY:
	rH = 0
hZ:
	*(*uint8)(unsafe.Add(a, uint32(kg))) = uint8(rH)
	rI = 1
	rJ = kg + rI
	rK = ej + 2
	rL = cm - rI
	goto hU
hX:
	Dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hf)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(Dt)>>(uint(hf)%32))&1 != 0 {
		rH = hf
		goto hZ
	}
	goto hY
hV:
	hg = rJ
	hh = rK
	rM = rL + 2
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(hh))))
	if uint32(hi) <= 127 {
		goto h1
	}
h2:
	rN = 0
h3:
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(rN)
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hh+2))))
	if uint32(hj) <= 127 {
		goto h4
	}
h5:
	rO = 0
h6:
	*(*uint8)(unsafe.Add(a, uint32(hg+1))) = uint8(rO)
	kh = 2
	rP = rM - kh
	if kh < rP {
		hg = hg + kh
		hh = hh + 4
		rM = rP
		goto h0
	}
	goto hW
h1:
	Du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hi)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(Du)>>(uint(hi)%32))&1 != 0 {
		rN = hi
		goto h3
	}
	goto h2
h4:
	Dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hj)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(Dv)>>(uint(hj)%32))&1 != 0 {
		rO = hj
		goto h6
	}
	goto h5
aT:
	goto gX
gQ:
	cn = DB
	goto gR
bI:
	DE = *(*int32)(unsafe.Add(a, uint32(x)+52))
	rW = 0
	m.StepsLeft = b - 1
	DF = Fn8438(m, x, cn+DE+1, rW, f)
	a = m.M
	b = m.StepsLeft
	if DF == rW {
		goto aT
	}
	rX = *(*int32)(unsafe.Add(a, uint32(x)+52))
	rY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 < cn {
		goto h7
	}
	r8 = rY
	r9 = rX
h8:
	sa = r9 + cn
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = sa
	DL = 0
	*(*uint8)(unsafe.Add(a, uint32(sa+r8))) = uint8(DL)
	goto aT
gT:
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	if rU != 0 {
		hl = rU
		rV = fa
		goto gU
	}
	goto bI
gV:
	DD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hl)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(DD)>>(uint(hl)%32))&1 != 0 {
		hk = hk + 2
		fa = rV
		goto gS
	}
	goto gW
h7:
	kj = rX + rY
	if cn&1 != 0 {
		goto h9
	}
	r1 = kj
	r2 = ek
	r3 = cn
ia:
	if cn != 1 {
		goto ib
	}
ic:
	DJ = *(*int32)(unsafe.Add(a, uint32(x)))
	DK = *(*int32)(unsafe.Add(a, uint32(x)+52))
	r8 = DJ
	r9 = DK
	goto h8
h9:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	if uint32(hm) <= 127 {
		goto id
	}
ie:
	rZ = 0
ig:
	*(*uint8)(unsafe.Add(a, uint32(kj))) = uint8(rZ)
	r0 = 1
	r1 = kj + r0
	r2 = ek + 2
	r3 = cn - r0
	goto ia
id:
	DG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hm)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(DG)>>(uint(hm)%32))&1 != 0 {
		rZ = hm
		goto ig
	}
	goto ie
ib:
	hn = r1
	ho = r2
	r4 = r3 + 2
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(ho))))
	if uint32(hp) <= 127 {
		goto ii
	}
ij:
	r5 = 0
ik:
	*(*uint8)(unsafe.Add(a, uint32(hn))) = uint8(r5)
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(ho+2))))
	if uint32(hq) <= 127 {
		goto il
	}
im:
	r6 = 0
in:
	*(*uint8)(unsafe.Add(a, uint32(hn+1))) = uint8(r6)
	kk = 2
	r7 = r4 - kk
	if kk < r7 {
		hn = hn + kk
		ho = ho + 4
		r4 = r7
		goto ih
	}
	goto ic
ii:
	DH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hp)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(DH)>>(uint(hp)%32))&1 != 0 {
		r5 = hp
		goto ik
	}
	goto ij
il:
	DI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hq)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(DI)>>(uint(hq)%32))&1 != 0 {
		r6 = hq
		goto in
	}
	goto im
b:
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+152)))
	if GM == 0 {
		goto bO
	}
	xR = *(*int32)(unsafe.Add(a, uint32(an)))
	if xR == 25542640 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn1062(m, xR)
	a = m.M
	b = m.StepsLeft
bO:
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(J)+208)))
	if GN == 0 {
		dn = N
		aH = O
		do = P
		dp = Q
		dq = R
		dr = S
		aK = T
		aC = U
		K = V
		eA = J
		ds = W
		dt = X
		eB = Y
		du = Z
		eC = aa
		dv = ab
		cC = ac
		eD = ad
		dw = ae
		dx = af
		bZ = ag
		dy = ah
		dz = ai
		dA = aj
		dB = ak
		goto F
	}
	xS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if xS == 25542640 {
		dn = N
		aH = O
		do = P
		dp = Q
		dq = R
		dr = S
		aK = T
		aC = U
		K = V
		eA = J
		ds = W
		dt = X
		eB = Y
		du = Z
		eC = aa
		dv = ab
		cC = ac
		eD = ad
		dw = ae
		dx = af
		bZ = ag
		dy = ah
		dz = ai
		dA = aj
		dB = ak
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, xS)
	a = m.M
	b = m.StepsLeft
	dn = N
	aH = O
	do = P
	dp = Q
	dq = R
	dr = S
	aK = T
	aC = U
	K = V
	eA = J
	ds = W
	dt = X
	eB = Y
	du = Z
	eC = aa
	dv = ab
	cC = ac
	eD = ad
	dw = ae
	dx = af
	bZ = ag
	dy = ah
	dz = ai
	dA = aj
	dB = ak
	goto F
u:
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if GK&1 == 0 {
		N = c
		O = g
		P = l
		Q = t
		R = p
		S = B
		T = f
		U = e
		V = j
		J = i
		W = d
		X = z
		Y = D
		Z = k
		an = x
		aa = E
		ao = y
		ab = A
		ac = n
		ad = C
		ae = q
		af = r
		ag = u
		ah = s
		ai = v
		aj = w
		ak = o
		goto b
	}
	GL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < GL {
		N = c
		O = g
		P = l
		Q = t
		R = p
		S = B
		T = f
		U = e
		V = j
		J = i
		W = d
		X = z
		Y = D
		Z = k
		an = x
		aa = E
		ao = y
		ab = A
		ac = n
		ad = C
		ae = q
		af = r
		ag = u
		ah = s
		ai = v
		aj = w
		ak = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
gY:
	sc = DN
	goto gZ
g0:
	sd = 0
	DO = m.G0
	co = DO - 16
	m.G0 = co
	fb = -1
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(co))) = sd
	se = 25550928
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = se
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = se
	if el == sd {
		az = fb
		goto o
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if sf == 0 {
		az = fb
		goto o
	}
	sg = sf
	sh = el
	kl = 1
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = sg
	fc = sh + 1
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((hr-65)&255) < 26 {
		goto iq
	}
	km = hr
ir:
	kn = km & 255
	switch kn - 32 {
	case 0, 13:
		goto bP
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto is
	default:
	}
	if kn == 95 {
		goto bP
	}
is:
	if 4 < uint32((km-9)&255) {
		goto it
	}
bP:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if si != 0 {
		hr = si
		fc = fc + 1
		goto ip
	}
	sl = kl
iu:
	if sl < 2 {
		az = fb
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(co)+8))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	ht = int32(uint32(hs) >> 1)
	if uint32(hs) <= 161 {
		goto iv
	}
	if uint32(hs) <= 215 {
		goto iw
	}
	if uint32(hs) <= 251 {
		goto ix
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+3)))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+2)))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+1)))
	if ht == 126 {
		goto iy
	}
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+4)))
	az = DS | (sn<<16 | so<<24 | sm<<8)
o:
	sp = *(*int32)(unsafe.Add(a, uint32(co)))
	if sp != 25542640 {
		goto iz
	}
iA:
	m.G0 = co + 16
	if az == -1 {
		goto iB
	}
	if az == 4101 {
		goto iC
	}
	av = az
iD:
	DT = base.B2i32(uint32(av) < 76)
	sq = 0
	if base.B2i32(base.B2i32(av == 8192)|DT == sq)&base.B2i32(26 < uint32(av-4096)) == sq {
		goto iE
	}
	switch az - 16384 {
	case 0:
		goto iF
	case 1, 2, 3, 4, 6, 7, 8, 9, 10:
		goto bQ
	case 5:
		goto iG
	case 11:
		goto iH
	default:
	}
	switch az - 28672 {
	case 0:
		goto iI
	case 1:
		goto iJ
	default:
	}
	if az != 12288 {
		goto bQ
	}
	kt = *(*int32)(unsafe.Add(a, uint32(x)))
	sL = i + 140
	D7 = m.G0
	bm = D7 - 128
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+40)) = kt
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, bm, 0)
	a = m.M
	b = m.StepsLeft
	sM = 1
	m.StepsLeft = b - 1
	MU = Fn1057(m, bm, sM, sM)
	a = m.M
	b = m.StepsLeft
	if sL != 0 {
		goto iK
	}
iL:
	m.G0 = bm + 128
	*(*float64)(unsafe.Add(a, uint32(i))) = MU
	Eb = *(*int32)(unsafe.Add(a, uint32(i)+140))
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(Eb))))
	if Ec != 0 {
		goto iM
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if Ed <= 0 {
		goto iN
	}
	sN = 0
iO:
	m.StepsLeft = b - 1
	Fn8731(m, j, 4840, i, sN, f)
	a = m.M
	b = m.StepsLeft
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
it:
	if kl&1 == 0 {
		az = fb
		goto o
	}
	m.StepsLeft = b - 1
	sj = Fn8531(m, co, kn)
	a = m.M
	b = m.StepsLeft
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if sk != 0 {
		sg = sk
		sh = fc
		kl = sj
		goto io
	}
	sl = sj
	goto iu
iq:
	km = hr | 32
	goto ir
iv:
	az = ht - 16
	goto o
iw:
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+1)))
	az = DP | ht<<8 - 20736
	goto o
ix:
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+2)))
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+1)))
	az = DQ | (ht<<16 | DR<<8) - 7077888
	goto o
iy:
	az = sn<<8 | so<<16 | sm
	goto o
iz:
	m.StepsLeft = b - 1
	Fn1062(m, sp)
	a = m.M
	b = m.StepsLeft
	goto iA
iB:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
iC:
	av = 8192
	goto iD
iE:
	ko = *(*int32)(unsafe.Add(a, uint32(x)))
	sr = 0
	dJ = -1
	if av < sr {
		cr = dJ
		goto v
	}
	if uint32(av) < 76 {
		em = sr
		en = 4
		goto H
	}
	if uint32(av) < 4096 {
		cr = dJ
		goto v
	}
	if uint32(av) < 4123 {
		goto iP
	}
	if uint32(av) < 8192 {
		cr = dJ
		goto v
	}
	if av == 8192 {
		goto iQ
	}
	if uint32(av) < 12288 {
		cr = dJ
		goto v
	}
	if av == 12288 {
		goto iR
	}
	if uint32(av) < 16384 {
		cr = dJ
		goto v
	}
	if uint32(av) < 16398 {
		goto iS
	}
	if av&2147483646 != 28672 {
		cr = dJ
		goto v
	}
	em = -28672
	en = 252
H:
	ss = *(*int32)(unsafe.Add(a, uint32((em+av)<<3+en<<2)+uint32(_consts[36])))
	if ss == 0 {
		cr = dJ
		goto v
	}
	DU = *(*int32)(unsafe.Add(a, uint32(ss<<2)+uint32(_consts[36])))
	st = 0
	DV = m.G0
	cp = DV - 16
	m.G0 = cp
	fd = -1
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(cp))) = st
	su = DU + 25550928
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = su
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = su
	if ko == st {
		cq = fd
		goto p
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	if sv == 0 {
		cq = fd
		goto p
	}
	sw = sv
	sx = ko
	kp = 1
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = sw
	fe = sx + 1
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((hu-65)&255) < 26 {
		goto iV
	}
	kq = hu
iW:
	kr = kq & 255
	switch kr - 32 {
	case 0, 13:
		goto bR
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto iX
	default:
	}
	if kr == 95 {
		goto bR
	}
iX:
	if 4 < uint32((kq-9)&255) {
		goto iY
	}
bR:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if sy != 0 {
		hu = sy
		fe = fe + 1
		goto iU
	}
	sB = kp
iZ:
	if sB < 2 {
		cq = fd
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	hw = int32(uint32(hv) >> 1)
	if uint32(hv) <= 161 {
		goto i0
	}
	if uint32(hv) <= 215 {
		goto i1
	}
	if uint32(hv) <= 251 {
		goto i2
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+3)))
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+2)))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+1)))
	if hw == 126 {
		goto i3
	}
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+4)))
	cq = DZ | (sD<<16 | sE<<24 | sC<<8)
p:
	sF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if sF != 25542640 {
		goto i4
	}
i5:
	m.G0 = cp + 16
	cr = cq
v:
	if cr == -1 {
		goto i6
	}
	sJ = cr
	sK = av
i7:
	m.StepsLeft = b - 1
	D6 = Fn8732(m, j, sK, sJ, f)
	a = m.M
	b = m.StepsLeft
	goto u
iP:
	em = -4096
	en = 158
	goto H
iQ:
	em = -8192
	en = 214
	goto H
iR:
	em = -12288
	en = 218
	goto H
iS:
	em = -16384
	en = 222
	goto H
iY:
	if kp&1 == 0 {
		cq = fd
		goto p
	}
	m.StepsLeft = b - 1
	sz = Fn8531(m, cp, kr)
	a = m.M
	b = m.StepsLeft
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if sA != 0 {
		sw = sA
		sx = fe
		kp = sz
		goto iT
	}
	sB = sz
	goto iZ
iV:
	kq = hu | 32
	goto iW
i0:
	cq = hw - 16
	goto p
i1:
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+1)))
	cq = DW | hw<<8 - 20736
	goto p
i2:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+2)))
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+1)))
	cq = DX | (hw<<16 | DY<<8) - 7077888
	goto p
i3:
	cq = sD<<8 | sE<<16 | sC
	goto p
i4:
	m.StepsLeft = b - 1
	Fn1062(m, sF)
	a = m.M
	b = m.StepsLeft
	goto i5
i8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
i9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
i6:
	sG = az - 4098
	if base.B2i32(15 < uint32(sG))|base.B2i32(int32(1)<<(uint(sG)%32)&49153 == 0) != 0 {
		goto i8
	}
	ks = *(*int32)(unsafe.Add(a, uint32(x)))
	D0 = m.G0
	bl = D0 - 128
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = ks
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, bl, 0)
	a = m.M
	b = m.StepsLeft
	sH = 1
	m.StepsLeft = b - 1
	gx = Fn1057(m, bl, sH, sH)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto ja
	}
jb:
	m.G0 = bl + 128
	D4 = *(*int32)(unsafe.Add(a, uint32(i)))
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(D4))))
	sI = 0
	if D5|base.B2i32(base.F64_ge(gx, float64(0)) == sI)|(base.B2i32(base.F64_le(gx, float64(255)) == sI)|base.F64_ne(gx, base.F64_trunc(gx))) != 0 {
		goto i9
	}
	sJ = base.I32_trunc_sat_f64_s(gx)
	sK = az
	goto i7
ja:
	D1 = *(*int32)(unsafe.Add(a, uint32(bl)+104))
	D2 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	D3 = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	*(*int32)(unsafe.Add(a, uint32(i))) = D1 + (ks + (D2 - D3))
	goto jb
bQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
iJ:
	ng = *(*int32)(unsafe.Add(a, uint32(x)))
	wG = 0
	F8 = m.G0
	cy = F8 - 16
	m.G0 = cy
	fB = -1
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(cy))) = wG
	wH = 25567078
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = wH
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = wH
	if ng == wG {
		bV = fB
		goto q
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(ng))))
	if wI == 0 {
		bV = fB
		goto q
	}
	wJ = wI
	wK = ng
	nh = 1
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = wJ
	fC = wK + 1
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ib-65)&255) < 26 {
		goto je
	}
	ni = ib
jf:
	nj = ni & 255
	switch nj - 32 {
	case 0, 13:
		goto bS
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto jg
	default:
	}
	if nj == 95 {
		goto bS
	}
jg:
	if 4 < uint32((ni-9)&255) {
		goto jh
	}
bS:
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if wL != 0 {
		ib = wL
		fC = fC + 1
		goto jd
	}
	wO = nh
ji:
	if wO < 2 {
		bV = fB
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	id = int32(uint32(ic) >> 1)
	if uint32(ic) <= 161 {
		goto jj
	}
	if uint32(ic) <= 215 {
		goto jk
	}
	if uint32(ic) <= 251 {
		goto jl
	}
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+3)))
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+2)))
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	if id == 126 {
		goto jm
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+4)))
	bV = Gc | (wQ<<16 | wR<<24 | wP<<8)
q:
	wS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if wS != 25542640 {
		goto jn
	}
jo:
	m.G0 = cy + 16
	if bV != -1 {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
iI:
	nc = *(*int32)(unsafe.Add(a, uint32(x)))
	wt = 0
	F2 = m.G0
	cx = F2 - 16
	m.G0 = cx
	fz = -1
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = fz
	*(*int32)(unsafe.Add(a, uint32(cx))) = wt
	wu = 25561914
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = wu
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = wu
	if nc == wt {
		bU = fz
		goto r
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	if wv == 0 {
		bU = fz
		goto r
	}
	ww = wv
	wx = nc
	nd = 1
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = ww
	fA = wx + 1
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((h8-65)&255) < 26 {
		goto js
	}
	ne = h8
jt:
	nf = ne & 255
	switch nf - 32 {
	case 0, 13:
		goto bT
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto ju
	default:
	}
	if nf == 95 {
		goto bT
	}
ju:
	if 4 < uint32((ne-9)&255) {
		goto jv
	}
bT:
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if wy != 0 {
		h8 = wy
		fA = fA + 1
		goto jr
	}
	wB = nd
jw:
	if wB < 2 {
		bU = fz
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	ia = int32(uint32(h9) >> 1)
	if uint32(h9) <= 161 {
		goto jx
	}
	if uint32(h9) <= 215 {
		goto jy
	}
	if uint32(h9) <= 251 {
		goto jz
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(di)+3)))
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(di)+2)))
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	if ia == 126 {
		goto jA
	}
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+4)))
	bU = F6 | (wD<<16 | wE<<24 | wC<<8)
r:
	wF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if wF != 25542640 {
		goto jB
	}
jC:
	m.G0 = cx + 16
	if bU != -1 {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
iF:
	Fx = *(*int32)(unsafe.Add(a, uint32(x)))
	m4 = Fx
	dg = 0
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dg != 0 {
		goto jF
	}
	m6 = m4
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = m6 + 1
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	if m7 == 32 {
		m6 = wg
		goto jG
	}
	if m7 != 0 {
		wi = wg
		wj = m7
		goto bU
	}
	wh = 0
jH:
	FA = 0
	*(*uint8)(unsafe.Add(a, uint32(wh+i))) = uint8(FA)
	wk = 1
jI:
	if wk == 0 {
		goto jJ
	}
	m8 = 0
	FB = m.G0
	dS = FB - 16
	m.G0 = dS
	dT = i + 140
	if dT == m8 {
		goto aU
	}
	if i == 0 {
		cw = m8
		goto w
	}
	dh = dS + 12
	FC = m.G0
	bQ = FC - 128
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, bQ, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	MQ = Fn1007(m, bQ, 10, 1, 4294967295)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto jK
	}
jL:
	m.G0 = bQ + 128
	FG = base.I32_wrap_i64(MQ)
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(FG)
	m9 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if i == m9 {
		cw = m8
		goto w
	}
	wl = 1
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	if FH != 46 {
		cw = wl
		goto w
	}
	wm = 1
	h5 = m9 + wm
	FI = m.G0
	bR = FI - 128
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+40)) = h5
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, bR, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	MR = Fn1007(m, bR, 10, wm, 4294967295)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto jM
	}
jN:
	m.G0 = bR + 128
	FM = base.I32_wrap_i64(MR)
	*(*uint8)(unsafe.Add(a, uint32(dT)+1)) = uint8(FM)
	na = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if h5 == na {
		cw = wl
		goto w
	}
	wn = 2
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	if FN != 46 {
		cw = wn
		goto w
	}
	wo = 1
	h6 = na + wo
	FO = m.G0
	bS = FO - 128
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+40)) = h6
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = h6
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, bS, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	MS = Fn1007(m, bS, 10, wo, 4294967295)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto jO
	}
jP:
	m.G0 = bS + 128
	FS = base.I32_wrap_i64(MS)
	*(*uint8)(unsafe.Add(a, uint32(dT)+2)) = uint8(FS)
	nb = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if h6 == nb {
		cw = wn
		goto w
	}
	wp = 3
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	if FT != 46 {
		cw = wp
		goto w
	}
	wq = 1
	h7 = nb + wq
	FU = m.G0
	bT = FU - 128
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+40)) = h7
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, bT, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	MT = Fn1007(m, bT, 10, wq, 4294967295)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto jQ
	}
jR:
	m.G0 = bT + 128
	FY = base.I32_wrap_i64(MT)
	*(*uint8)(unsafe.Add(a, uint32(dT)+3)) = uint8(FY)
	FZ = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if FZ != h7 {
		goto aU
	}
	cw = wp
w:
	wr = 4 - cw
	if wr == 0 {
		goto aU
	}
	base.MemoryFill(m, cw+dT, int32(0), wr)
aU:
	m.G0 = dS + 16
	F0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if F0 <= 0 {
		goto jS
	}
	ws = 0
jT:
	m.StepsLeft = b - 1
	Fn8731(m, j, 4841, dT, ws, f)
	a = m.M
	b = m.StepsLeft
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
iH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
iG:
	Ef = *(*int32)(unsafe.Add(a, uint32(x)))
	ku = Ef
	cP = 0
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP != 0 {
		goto jV
	}
	kw = ku
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = kw + 1
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	if kx == 32 {
		kw = sO
		goto jW
	}
	if kx != 0 {
		sQ = sO
		sR = kx
		goto bV
	}
	sP = 0
jX:
	Ei = 0
	*(*uint8)(unsafe.Add(a, uint32(sP+i))) = uint8(Ei)
	sS = 1
jY:
	if sS == 0 {
		goto jZ
	}
	ff = 0
	Ej = m.G0
	h = Ej - 400
	m.G0 = h
	sT = 120
	base.MemoryFill(m, h+128, ff, sT)
	base.MemoryFill(m, h, ff, sT)
	ky = 65535
	if f == ff {
		cR = c
		cS = g
		cT = l
		cU = t
		cV = p
		cW = B
		bP = f
		cX = e
		dQ = h
		cv = j
		dR = ky
		cY = i
		cZ = d
		c0 = z
		c1 = D
		c2 = k
		c3 = x
		c4 = E
		c5 = y
		c6 = A
		c7 = n
		c8 = C
		c9 = q
		da = r
		db = u
		dc = s
		dd = v
		de = w
		df = o
		goto y
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Ek {
		cR = c
		cS = g
		cT = l
		cU = t
		cV = p
		cW = B
		bP = f
		cX = e
		dQ = h
		cv = j
		dR = ky
		cY = i
		cZ = d
		c0 = z
		c1 = D
		c2 = k
		c3 = x
		c4 = E
		c5 = y
		c6 = A
		c7 = n
		c8 = C
		c9 = q
		da = r
		db = u
		dc = s
		dd = v
		de = w
		df = o
		goto y
	}
	sU = 1
	if i == 0 {
		bn = c
		bo = g
		bp = l
		bq = t
		br = p
		bs = sU
		bt = B
		aJ = f
		bu = e
		bv = h
		bw = j
		bx = i
		by = d
		bz = z
		bA = D
		bB = k
		bC = x
		bD = E
		bE = y
		bF = A
		bG = n
		bH = C
		bI = q
		bJ = r
		bK = u
		bL = s
		bM = v
		bN = w
		bO = o
		goto i
	}
	El = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if El == 0 {
		bn = c
		bo = g
		bp = l
		bq = t
		br = p
		bs = sU
		bt = B
		aJ = f
		bu = e
		bv = h
		bw = j
		bx = i
		by = d
		bz = z
		bA = D
		bB = k
		bC = x
		bD = E
		bE = y
		bF = A
		bG = n
		bH = C
		bI = q
		bJ = r
		bK = u
		bL = s
		bM = v
		bN = w
		bO = o
		goto i
	}
	Em = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if Em == 0 {
		goto j0
	}
	sY = *(*int32)(unsafe.Add(a, _consts[38]))
	if 0 < sY {
		bn = c
		bo = g
		bp = l
		bq = t
		br = p
		bs = sY
		bt = B
		aJ = f
		bu = e
		bv = h
		bw = j
		bx = i
		by = d
		bz = z
		bA = D
		bB = k
		bC = x
		bD = E
		bE = y
		bF = A
		bG = n
		bH = C
		bI = q
		bJ = r
		bK = u
		bL = s
		bM = v
		bN = w
		bO = o
		goto i
	}
j1:
	cs = -3
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(cs+i+3))))
	if dK != 0 {
		goto j3
	}
	kD = cs + h
	s3 = 0
	*(*uint8)(unsafe.Add(a, uint32(kD+3))) = uint8(s3)
	*(*uint8)(unsafe.Add(a, uint32(kD+131))) = uint8(s3)
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Er == 60 {
		goto j4
	}
	hC = *(*int32)(unsafe.Add(a, _consts[39]))
	EC = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	ti = EC + hC
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	if tj != 0 {
		goto j5
	}
	lk = c
	ll = g
	lm = l
	ln = t
	lo = p
	lp = B
	lq = f
	lr = e
	cQ = h
	ls = j
	lt = i
	lu = d
	lv = z
	at = hC
	lw = D
	lx = k
	ly = x
	lz = E
	lA = y
	lB = A
	lC = n
	lD = C
	lE = q
	lF = r
	lG = u
	lH = s
	lI = v
	lJ = w
	lK = o
j6:
	*(*int32)(unsafe.Add(a, uint32(cQ)+336)) = cQ + 128
	*(*int32)(unsafe.Add(a, uint32(cQ)+340)) = 65535
	lL = 0
	uT = *(*int32)(unsafe.Add(a, uint32(at)+4))
	uU = uT + at
	uV = 2
	uW = uU + uV
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(uU))))
	if uint32(uV) <= uint32(hP) {
		goto j7
	}
	lQ = lL
j8:
	hQ = cQ + 336
	u3 = hP * 6
	if uint32(u3) <= uint32(lQ) {
		goto Z
	}
	fk = lQ + uT + at + 6
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = fk - 4
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(hR))))
	if uint32(lR) <= 34814 {
		goto ka
	}
	if lR != 34815 {
		goto Z
	}
	Ff = int32(*(*uint16)(unsafe.Add(a, uint32(fk-2))))
	Fg = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	mk = 0
	Fh = m.G0
	ev = Fh - 160
	m.G0 = ev
	Fi = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fs = mk
	dO = ev + 80
	dP = ev
	ml = mk
	hY = mk
	mm = at + Fi + Ff<<16 + Fg&65535
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(mm))))
	if 12 <= uint32(ml) {
		goto kc
	}
	if 191 < uint32(ft) {
		goto kd
	}
	mn = int32(uint32(ft&240) >> 4)
ke:
	*(*uint16)(unsafe.Add(a, uint32(dP))) = uint16(mn)
	*(*uint16)(unsafe.Add(a, uint32(dO))) = uint16(fs)
	mo = fs + mn
	fu = ft & 15
	if 11 < uint32(fu) {
		goto kf
	}
	*(*uint16)(unsafe.Add(a, uint32(dP)+2)) = uint16(fu)
	*(*uint16)(unsafe.Add(a, uint32(dO)+2)) = uint16(mo)
	vI = 4
	mp = mo + fu
	mq = dP + vI
	mr = fu
	hZ = hY + 2
	ms = dO + vI
bW:
	vL = mm + 1
	if uint32(hZ&65535) < 32 {
		fs = mp
		dO = ms
		dP = mq
		ml = mr
		hY = hZ
		mm = vL
		goto kb
	}
	fv = *(*int32)(unsafe.Add(a, uint32(hQ)))
	h0 = at + 18
	Fj = *(*int32)(unsafe.Add(a, uint32(at)))
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(at)+16)))
	fw = 1114080
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vN = fw << 1 & 62
	Fk = int32(*(*uint16)(unsafe.Add(a, uint32(vN+(ev+80)))))
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(vN+ev))))
	if vO == 0 {
		ez = fv
		goto I
	}
	h1 = vO
	ew = vL + Fk
	cu = fv
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu == fv {
		goto ki
	}
	vV = 1
	vW = ew + vV
	vX = h1 - vV
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if uint32(ey) < uint32(vM) {
		goto kj
	}
	mv = ey
	vY = vX
	vZ = vW
kk:
	if mv == 59 {
		ez = cu
		goto I
	}
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if mv != Fo {
		goto aa
	}
	mA = vY
	we = vZ
	mB = cu + 1
kl:
	if mA&65535 != 0 {
		h1 = mA
		ew = we
		cu = mB
		goto kh
	}
	ez = mB
I:
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if Ft != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = fw
km:
	m.G0 = ev + 160
Z:
	wf = *(*int32)(unsafe.Add(a, uint32(cQ)+340))
	if wf != 65535 {
		cR = lk
		cS = ll
		cT = lm
		cU = ln
		cV = lo
		cW = lp
		bP = lq
		cX = lr
		dQ = cQ
		cv = ls
		dR = wf
		cY = lt
		cZ = lu
		c0 = lv
		c1 = lw
		c2 = lx
		c3 = ly
		c4 = lz
		c5 = lA
		c6 = lB
		c7 = lC
		c8 = lD
		c9 = lE
		da = lF
		db = lG
		dc = lH
		dd = lI
		de = lJ
		df = lK
		goto y
	}
	mC = lk
	mD = ll
	mE = lm
	mF = ln
	mG = lo
	mH = lp
	mI = lq
	mJ = lr
	mK = cQ
	mL = ls
	mM = lt
	mN = lu
	mO = lv
	mP = lw
	mQ = lx
	mR = ly
	mS = lz
	mT = lA
	mU = lB
	mV = lC
	mW = lD
	mX = lE
	mY = lF
	mZ = lG
	m0 = lH
	m1 = lI
	m2 = lJ
	m3 = lK
bX:
	bn = mC
	bo = mD
	bp = mE
	bq = mF
	br = mG
	bs = 12
	bt = mH
	aJ = mI
	bu = mJ
	bv = mK
	bw = mL
	bx = mM
	by = mN
	bz = mO
	bA = mP
	bB = mQ
	bC = mR
	bD = mS
	bE = mT
	bF = mU
	bG = mV
	bH = mW
	bI = mX
	bJ = mY
	bK = mZ
	bL = m0
	bM = m1
	bN = m2
	bO = m3
i:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs
	cR = bn
	cS = bo
	cT = bp
	cU = bq
	cV = br
	cW = bt
	bP = aJ
	cX = bu
	dQ = bv
	cv = bw
	dR = 65535
	cY = bx
	cZ = by
	c0 = bz
	c1 = bA
	c2 = bB
	c3 = bC
	c4 = bD
	c5 = bE
	c6 = bF
	c7 = bG
	c8 = bH
	c9 = bI
	da = bJ
	db = bK
	dc = bL
	dd = bM
	de = bN
	df = bO
y:
	m.G0 = dQ + 400
	Fu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if Fu <= 0 {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = 1
	N = cR
	O = cS
	P = cT
	Q = cU
	R = cV
	S = cW
	T = bP
	U = cX
	V = cv
	J = cY
	W = cZ
	X = c0
	Y = c1
	Z = c2
	an = c3
	aa = c4
	ao = c5
	ab = c6
	ac = c7
	ad = c8
	ae = c9
	af = da
	ag = db
	ah = dc
	ai = dd
	aj = de
	ak = df
	goto b
iK:
	D8 = *(*int32)(unsafe.Add(a, uint32(bm)+104))
	D9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Ea = *(*int32)(unsafe.Add(a, uint32(bm)+40))
	*(*int32)(unsafe.Add(a, uint32(sL))) = D8 + (kt + (D9 - Ea))
	goto iL
iM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
iN:
	m.StepsLeft = b - 1
	Ee = Fn8719(m, 1, f)
	a = m.M
	b = m.StepsLeft
	sN = Ee
	goto iO
bV:
	*(*uint8)(unsafe.Add(a, uint32(i+cP))) = uint8(sR)
	ku = sQ
	cP = cP + 1
	goto jU
jV:
	hx = ku
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if kv != 32 {
		goto kp
	}
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(cP+(i-1)))))
	if Eh == 32 {
		hx = hx + 1
		goto ko
	}
kq:
	if cP != 127 {
		goto kr
	}
	sS = 0
	goto jY
kp:
	if kv != 0 {
		goto kq
	}
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(i+cP-1))))
	sP = cP - base.B2i32(Eg == 32)
	goto jX
kr:
	sQ = hx + 1
	sR = kv
	goto bV
jZ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
j0:
	En = 1
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(En)
	Eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if Eo <= 0 {
		goto ks
	}
kt:
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
ku:
	*(*int32)(unsafe.Add(a, _consts[41])) = 4844
	sX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[38])) = sX
	if sX <= 0 {
		goto j1
	}
	cR = c
	cS = g
	cT = l
	cU = t
	cV = p
	cW = B
	bP = f
	cX = e
	dQ = h
	cv = j
	dR = ky
	cY = i
	cZ = d
	c0 = z
	c1 = D
	c2 = k
	c3 = x
	c4 = E
	c5 = y
	c6 = A
	c7 = n
	c8 = C
	c9 = q
	da = r
	db = u
	dc = s
	dd = v
	de = w
	df = o
	goto y
kv:
	if kA == 0 {
		kC = ff
		goto bY
	}
	hy = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	if hy == 0 {
		kC = ff
		goto bY
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	sV = 8
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+8)))
	if Eq != 0 {
		goto kw
	}
	sW = kB
kx:
	kC = hy + sW&65535
bY:
	*(*int32)(unsafe.Add(a, _consts[39])) = kC
	goto ku
ks:
	kz = 0
	m.StepsLeft = b - 1
	kA = Fn8614(m, kz, 25837822, 25837826, 4843, kz, f)
	a = m.M
	b = m.StepsLeft
	Ep = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[40])) = kA
	if Ep <= kz {
		goto kv
	}
	goto kt
kw:
	sW = kB<<(uint(sV)%32) | int32(uint32(kB)>>(uint(sV)%32))
	goto kx
a:
	if F == td {
		cR = c
		cS = g
		cT = l
		cU = t
		cV = p
		cW = B
		bP = f
		cX = e
		dQ = h
		cv = j
		dR = as
		cY = i
		cZ = d
		c0 = z
		c1 = D
		c2 = k
		c3 = x
		c4 = E
		c5 = y
		c6 = A
		c7 = n
		c8 = C
		c9 = q
		da = r
		db = u
		dc = s
		dd = v
		de = w
		df = o
		goto y
	}
	bn = c
	bo = g
	bp = l
	bq = t
	br = p
	bs = eo
	bt = B
	aJ = f
	bu = e
	bv = h
	bw = j
	bx = i
	by = d
	bz = z
	bA = D
	bB = k
	bC = x
	bD = E
	bE = y
	bF = A
	bG = n
	bH = C
	bI = q
	bJ = r
	bK = u
	bL = s
	bM = v
	bN = w
	bO = o
	goto i
j3:
	sZ = cs + h
	if uint32((dK-65)&255) < 26 {
		goto ky
	}
	s0 = dK
kz:
	*(*uint8)(unsafe.Add(a, uint32(sZ+3))) = uint8(s0)
	if uint32((dK-97)&255) < 26 {
		goto kA
	}
	s1 = dK
kB:
	*(*uint8)(unsafe.Add(a, uint32(sZ+131))) = uint8(s1)
	s2 = cs + 1
	if s2 != 117 {
		cs = s2
		goto j2
	}
	mC = c
	mD = g
	mE = l
	mF = t
	mG = p
	mH = B
	mI = f
	mJ = e
	mK = h
	mL = j
	mM = i
	mN = d
	mO = z
	mP = D
	mQ = k
	mR = x
	mS = E
	mT = y
	mU = A
	mV = n
	mW = C
	mX = q
	mY = r
	mZ = u
	m0 = s
	m1 = v
	m2 = w
	m3 = o
	goto bX
ky:
	s0 = dK | 32
	goto kz
kA:
	s1 = dK - 32
	goto kB
j4:
	eo = 12
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(kD+2))))
	if Es != 62 {
		bn = c
		bo = g
		bp = l
		bq = t
		br = p
		bs = eo
		bt = B
		aJ = f
		bu = e
		bv = h
		bw = j
		bx = i
		by = d
		bz = z
		bA = D
		bB = k
		bC = x
		bD = E
		bE = y
		bF = A
		bG = n
		bH = C
		bI = q
		bJ = r
		bK = u
		bL = s
		bM = v
		bN = w
		bO = o
		goto i
	}
	hz = cs + 2
	if 3 <= uint32(hz) {
		goto kC
	}
	if cs != 0 {
		bn = c
		bo = g
		bp = l
		bq = t
		br = p
		bs = eo
		bt = B
		aJ = f
		bu = e
		bv = h
		bw = j
		bx = i
		by = d
		bz = z
		bA = D
		bB = k
		bC = x
		bD = E
		bE = y
		bF = A
		bG = n
		bH = C
		bI = q
		bJ = r
		bK = u
		bL = s
		bM = v
		bN = w
		bO = o
		goto i
	}
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	fg = 2
	kF = Et
bZ:
	if base.B2i32(kF&255 != 45)|base.B2i32(7 < uint32(cs-fg)) != 0 {
		bn = c
		bo = g
		bp = l
		bq = t
		br = p
		bs = eo
		bt = B
		aJ = f
		bu = e
		bv = h
		bw = j
		bx = i
		by = d
		bz = z
		bA = D
		bB = k
		bC = x
		bD = E
		bE = y
		bF = A
		bG = n
		bH = C
		bI = q
		bJ = r
		bK = u
		bL = s
		bM = v
		bN = w
		bO = o
		goto i
	}
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint32(fg+h))) = uint8(s4)
	kG = fg + 1
	if uint32(kG) < uint32(hz) {
		goto kD
	}
	s5 = kG
kE:
	hA = kG
	as = s4
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hA) < uint32(hz) {
		goto kG
	}
	if as&-1024 == 55296 {
		goto kH
	}
	s8 = 32
kI:
	if 64976 <= as {
		goto kJ
	}
	if 55295 < uint32(as) {
		goto b0
	}
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>4)&268435454)+uint32(_consts[42]))))
	hB = as&31 + Eu<<2
aV:
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(hB<<1)+uint32(_consts[42]))))
	tb = Ey & 31
	if tb == 18 {
		goto kK
	}
	tc = tb
kL:
	td = tc
kM:
	Ez = 0
	*(*uint8)(unsafe.Add(a, uint32(h+s5))) = uint8(Ez)
	Lw = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Lx = *(*int64)(unsafe.Add(a, uint32(h)+4))
	if Lw^7955443211351191157|(Lx^28259022526837619) == 0 {
		F = 0
		goto a
	}
	te = h + 17
	Ly = int64(*(*uint8)(unsafe.Add(a, uint32(te))))
	Lz = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LA = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if Ly|(Lz^8314035730081935477|(LA^8243122736238174309)) == 0 {
		goto kN
	}
	LB = int64(*(*uint8)(unsafe.Add(a, uint32(te))))
	LC = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LD = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if LB|(LC^8314035730082393964|(LD^8243122736238174309)) == 0 {
		goto kO
	}
	LE = int64(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	LF = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LG = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if LE|(LF^8314035674365061492|(LG^8243122736238174309)) == 0 {
		goto kP
	}
	LH = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LI = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if LH^8243110581547331437|(LI^32199698188430368) == 0 {
		goto kQ
	}
	LJ = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LK = *(*int64)(unsafe.Add(a, uint32(h)+6))
	if LJ^7308251971015177327|(LK^32199698188430368) == 0 {
		goto kR
	}
	LL = int64(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	LM = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LN = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if LL|(LM^7161128522263457646|(LN^7742357830726282857)) == 0 {
		goto kS
	}
	LO = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LP = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if LO^7956017139123711589|(LP^30243585276274542) == 0 {
		goto kT
	}
	LQ = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LR = *(*int64)(unsafe.Add(a, uint32(h)+9))
	LS = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if LQ^7956011615628652387|(LR^7955999486876262503)|(LS^30243585276274542) == 0 {
		goto kU
	}
	LT = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LU = *(*int64)(unsafe.Add(a, uint32(h)+9))
	LV = *(*int64)(unsafe.Add(a, uint32(h)+14))
	if LT^2336349429245896036|(LU^8461736434232420708)|(LV^32199620762627616) == 0 {
		goto kV
	}
	LW = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LX = *(*int64)(unsafe.Add(a, uint32(h)+7))
	if LW^7935468323497862508|(LX^32199620762627616) == 0 {
		goto kW
	}
	LY = *(*int64)(unsafe.Add(a, uint32(h)+1))
	LZ = *(*int64)(unsafe.Add(a, uint32(h)+6))
	if LY^8461736425575445615|(LZ^32199620762627616) == 0 {
		goto kX
	}
	L0 = *(*int64)(unsafe.Add(a, uint32(h)+1))
	L2 = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if L0^7310222239983562867|(L2^32210692986790256) == 0 {
		goto kY
	}
	L4 = *(*int64)(unsafe.Add(a, uint32(h)+1))
	L5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if L4^8099006087873587564|(L5^32210692986790256) == 0 {
		goto kZ
	}
	L7 = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Ma = *(*int64)(unsafe.Add(a, uint32(h)+9))
	Mb = int64(*(*uint32)(unsafe.Add(a, uint32(h+17))))
	if L7^8097879393330946416|(Ma^7021781904390299752)|(Mb^7499636) == 0 {
		goto k0
	}
	Mc = *(*int64)(unsafe.Add(a, uint32(h)+1))
	if Mc == 30521834855100259 {
		goto k1
	}
	EA = *(*int32)(unsafe.Add(a, uint32(h)+1))
	EB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if EA^1836216166|(EB^7627117) == 0 {
		goto k2
	}
	tf = 17
	Md = int64(*(*uint8)(unsafe.Add(a, uint32(h+tf))))
	Me = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mf = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if Md|(Me^2334399943808742000|(Mf^7018141355807699829)) == 0 {
		F = tf
		goto a
	}
	Mg = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mh = int64(*(*uint16)(unsafe.Add(a, uint32(h)+9)))
	if Mg^8386097709499708787|(Mh^101) == 0 {
		goto k3
	}
	tg = h + 17
	Mi = int64(*(*uint8)(unsafe.Add(a, uint32(tg))))
	Mj = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mk = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if Mi|(Mj^7959391200940876132|(Mk^7957695015159166051)) == 0 {
		goto k4
	}
	Ml = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mm = *(*int64)(unsafe.Add(a, uint32(h)+9))
	Mn = int64(*(*uint16)(unsafe.Add(a, uint32(tg))))
	if Ml^8462299384336446579|(Mm^8028075772695831406)|(Mn^110) == 0 {
		goto k5
	}
	Mo = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mp = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if Mo^7164793181633277541|(Mp^31084746152965492) == 0 {
		goto k6
	}
	Mq = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mr = *(*int64)(unsafe.Add(a, uint32(h)+9))
	Ms = *(*int64)(unsafe.Add(a, uint32(h)+15))
	if Mq^8031153322804014947|(Mr^8463498925803839602)|(Ms^31084746152965492) == 0 {
		goto k7
	}
	Mt = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mu = *(*int64)(unsafe.Add(a, uint32(h)+9))
	Mv = int64(*(*uint16)(unsafe.Add(a, uint32(h+17))))
	if Mt^8462299375528866927|(Mu^8028075772695831406)|(Mv^110) == 0 {
		goto k8
	}
	Mw = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mx = int64(*(*uint32)(unsafe.Add(a, uint32(h)+9)))
	if Mw^7888462805344739693|(Mx^7106402) == 0 {
		goto k9
	}
	My = *(*int64)(unsafe.Add(a, uint32(h)+1))
	Mz = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if My^8746956283274491235|(Mz^30521766018904864) == 0 {
		goto la
	}
	MA = *(*int64)(unsafe.Add(a, uint32(h)+1))
	MB = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if MA^8243110581547331437|(MB^30521766018904864) == 0 {
		goto lb
	}
	MC = *(*int64)(unsafe.Add(a, uint32(h)+1))
	MD = *(*int64)(unsafe.Add(a, uint32(h)+6))
	if MC^8751374176610710639|(MD^30521766018904864) == 0 {
		goto lc
	}
	ME = *(*int64)(unsafe.Add(a, uint32(h)+1))
	MF = *(*int64)(unsafe.Add(a, uint32(h)+9))
	th = h + 17
	MG = int64(*(*uint32)(unsafe.Add(a, uint32(th))))
	if ME^2336349412250971753|(MF^8386113123885413744)|(MG^7237481) == 0 {
		goto ld
	}
	MH = *(*int64)(unsafe.Add(a, uint32(h)+1))
	MI = *(*int64)(unsafe.Add(a, uint32(h)+9))
	MJ = int64(*(*uint16)(unsafe.Add(a, uint32(th))))
	if MH^8462299349692344678|(MI^8028075772695831406)|(MJ^110) == 0 {
		goto le
	}
	MK = *(*int64)(unsafe.Add(a, uint32(h)+1))
	ML = *(*int64)(unsafe.Add(a, uint32(h)+6))
	if MK^7021781869996699502|(ML^32199697902957153) == 0 {
		goto lf
	}
	MM = *(*int64)(unsafe.Add(a, uint32(h)+1))
	MN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if MM^8247624875559183724|(MN^28556934343783026) == 0 {
		goto lg
	}
	MO = *(*int64)(unsafe.Add(a, uint32(h)+1))
	MP = *(*int64)(unsafe.Add(a, uint32(h)+9))
	if base.B2i32(MO^8463143774755844724|(MP^28556934343783026) == 0) == 0 {
		mC = c
		mD = g
		mE = l
		mF = t
		mG = p
		mH = B
		mI = f
		mJ = e
		mK = h
		mL = j
		mM = i
		mN = d
		mO = z
		mP = D
		mQ = k
		mR = x
		mS = E
		mT = y
		mU = A
		mV = n
		mW = C
		mX = q
		mY = r
		mZ = u
		m0 = s
		m1 = v
		m2 = w
		m3 = o
		goto bX
	}
	F = 32
	goto a
kC:
	ep = cs + 1
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(h+ep))))
	if kE == 45 {
		fg = ep
		kF = kE
		goto bZ
	}
	if 2 < uint32(ep) {
		ep = ep - 1
		goto lh
	}
	fg = ep
	kF = kE
	goto bZ
kD:
	s5 = hz
	goto kE
kG:
	kH = int32(*(*int8)(unsafe.Add(a, uint32(hA+h))))
	if 10 <= uint32((kH-48)&255) {
		goto li
	}
	s6 = -48
lj:
	s7 = as<<4 + kH + s6
	if s7 <= 1114111 {
		hA = hA + 1
		as = s7
		goto kF
	}
	bn = c
	bo = g
	bp = l
	bq = t
	br = p
	bs = eo
	bt = B
	aJ = f
	bu = e
	bv = h
	bw = j
	bx = i
	by = d
	bz = z
	bA = D
	bB = k
	bC = x
	bD = E
	bE = y
	bF = A
	bG = n
	bH = C
	bI = q
	bJ = r
	bK = u
	bL = s
	bM = v
	bN = w
	bO = o
	goto i
li:
	if 5 < uint32((kH-97)&255) {
		bn = c
		bo = g
		bp = l
		bq = t
		br = p
		bs = eo
		bt = B
		aJ = f
		bu = e
		bv = h
		bw = j
		bx = i
		by = d
		bz = z
		bA = D
		bB = k
		bC = x
		bD = E
		bE = y
		bF = A
		bG = n
		bH = C
		bI = q
		bJ = r
		bK = u
		bL = s
		bM = v
		bN = w
		bO = o
		goto i
	}
	s6 = -87
	goto lj
kH:
	s8 = 31
	goto kI
b0:
	if uint32(as) <= 65535 {
		goto lk
	}
	if 1114111 < uint32(as) {
		hB = 4756
		goto aV
	}
	Ew = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>10)&4194302)+uint32(_consts[43]))))
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>4)&126+Ew<<1)+uint32(_consts[42]))))
	hB = as&31 + Ex<<2
	goto aV
kJ:
	s9 = 65534
	if base.B2i32(as&s9 == s9)|base.B2i32(uint32(as) < 65008) != 0 {
		td = 30
		goto kM
	}
	goto b0
lk:
	if uint32(as) < 56320 {
		goto ll
	}
	ta = 0
lm:
	Ev = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>4)&268435454+ta)+uint32(_consts[42]))))
	hB = as&31 + Ev<<2
	goto aV
ll:
	ta = 640
	goto lm
kK:
	tc = s8
	goto kL
kN:
	F = 1
	goto a
kO:
	F = 2
	goto a
kP:
	F = 3
	goto a
kQ:
	F = 4
	goto a
kR:
	F = 5
	goto a
kS:
	F = 6
	goto a
kT:
	F = 7
	goto a
kU:
	F = 8
	goto a
kV:
	F = 9
	goto a
kW:
	F = 10
	goto a
kX:
	F = 11
	goto a
kY:
	F = 12
	goto a
kZ:
	F = 13
	goto a
k0:
	F = 14
	goto a
k1:
	F = 15
	goto a
k2:
	F = 16
	goto a
k3:
	F = 18
	goto a
k4:
	F = 19
	goto a
k5:
	F = 20
	goto a
k6:
	F = 21
	goto a
k7:
	F = 22
	goto a
k8:
	F = 23
	goto a
k9:
	F = 24
	goto a
la:
	F = 25
	goto a
lb:
	F = 26
	goto a
lc:
	F = 27
	goto a
ld:
	F = 28
	goto a
le:
	F = 29
	goto a
lf:
	F = 30
	goto a
lg:
	F = 31
	goto a
j5:
	tk = c
	tl = g
	tm = l
	tn = t
	to = p
	tp = B
	tq = f
	tr = e
	ap = h
	ts = j
	tt = i
	tu = d
	tv = z
	ED = hC
	aI = ti + 4
	tw = D
	tx = k
	ty = x
	tz = E
	tA = y
	tB = A
	tC = n
	tD = C
	tE = q
	tF = r
	tG = u
	tH = s
	tI = tj
	tJ = v
	tK = w
	tL = o
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	switch EE {
	case 0:
		goto lo
	case 1:
		goto lp
	default:
	}
s:
	EZ = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+10)))
	uS = tI - 1
	if uS != 0 {
		aI = aI + EZ
		tI = uS
		goto ln
	}
	lk = tk
	ll = tl
	lm = tm
	ln = tn
	lo = to
	lp = tp
	lq = tq
	lr = tr
	cQ = ap
	ls = ts
	lt = tt
	lu = tu
	lv = tv
	at = ED
	lw = tw
	lx = tx
	ly = ty
	lz = tz
	lA = tA
	lB = tB
	lC = tC
	lD = tD
	lE = tE
	lF = tF
	lG = tG
	lH = tH
	lI = tJ
	lJ = tK
	lK = tL
	goto j6
ab:
	if fj != 65535 {
		cR = tk
		cS = tl
		cT = tm
		cU = tn
		cV = to
		cW = tp
		bP = tq
		cX = tr
		dQ = ap
		cv = ts
		dR = fj
		cY = tt
		cZ = tu
		c0 = tv
		c1 = tw
		c2 = tx
		c3 = ty
		c4 = tz
		c5 = tA
		c6 = tB
		c7 = tC
		c8 = tD
		c9 = tE
		da = tF
		db = tG
		dc = tH
		dd = tJ
		de = tK
		df = tL
		goto y
	}
	goto s
lo:
	fi = 0
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = ap + 128 + fi
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(fi+aI+12))))
	if uH == 0 {
		goto lr
	}
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	if uH == EV {
		fi = fi + 1
		goto lq
	}
	goto s
lp:
	hD = aI + 12
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+9)))
	hE = hD + fh<<1
	dL = ap + 128
ls:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	if tM == 0 {
		goto lt
	}
	tN = 1
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if tM == EF {
		hE = hE + tN
		dL = dL + tN
		goto ls
	}
	fj = 65535
	goto ab
lt:
	tO = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(aI)))
	kI = 0
	hF = fh - 1
	if hF == kI {
		kJ = kI
		goto b1
	}
	hG = hF & 65535
	tQ = hG << 1
	if tQ == 0 {
		kJ = hG
		goto b1
	}
	base.MemoryFill(m, ap+320+(hG-(fh-2)&65535)<<1, int32(0), tQ)
	kJ = hG
b1:
	tR = 0
	*(*uint16)(unsafe.Add(a, uint32(ap)+320)) = uint16(tR)
	hH = hE + 1
	kK = tR
	kL = 64
	kM = ap + 336
	hI = kI
	kN = ap + 256
	kO = ap + 288
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = hH
	if kK&65535 != 0 {
		goto lv
	}
	hJ = hH
lw:
	*(*int32)(unsafe.Add(a, uint32(kN))) = hJ
	tW = hJ + 1
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if tX == 0 {
		goto lx
	}
	kQ = tW
	tY = tX
	kR = kL
	hK = kM
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kR&65535 != 0 {
		goto lz
	}
	kS = hK
	kT = 0
lA:
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ))))
	t1 = kQ + 1
	if t0 != 0 {
		kQ = t1
		tY = t0
		kR = kT
		hK = kS
		goto ly
	}
	kU = t1
	kV = kT
	kW = kS
lB:
	if hI != kJ {
		goto lC
	}
	if kV&65535 != 0 {
		goto lD
	}
lE:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ap+336))))
	if base.B2i32(kY == 0)|base.B2i32(kY != uc) != 0 {
		k2 = kY
		k3 = uc
		goto b2
	}
	kZ = dL + 1
	k0 = ap + 337
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	if hL == 0 {
		k2 = hL
		k3 = k1
		goto b2
	}
	ud = 1
	if hL == k1 {
		kZ = kZ + ud
		k0 = k0 + ud
		goto lF
	}
	k2 = hL
	k3 = k1
b2:
	if k2-k3 == 0 {
		fj = tP
		goto ab
	}
	ue = 1
	uf = tP + ue
	if tO+ue <= uf {
		goto s
	}
	k4 = hF & 65535
	ug = k4 << 1
	k5 = ap + 320 + ug
	hM = uf
lG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EM = int32(*(*uint16)(unsafe.Add(a, uint32(hD+ug))))
	EN = int32(*(*uint16)(unsafe.Add(a, uint32(k5))))
	uh = EN + 1
	if uint32(EM) <= uint32(uh&65535) {
		goto lH
	}
	uq = k4
	ur = k5
	us = uh
lI:
	*(*uint16)(unsafe.Add(a, uint32(ur))) = uint16(us)
	ut = ap + 256 + uq<<2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	m.StepsLeft = b - 1
	ES = Fn1018(m, uu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ut))) = ES + uu + 1
	if fh != 0 {
		goto lJ
	}
	uG = dL
lK:
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(uG))))
	if EU == 0 {
		fj = hM
		goto ab
	}
lL:
	if hM != tO {
		hM = hM + 1
		goto lG
	}
	goto s
lv:
	kP = hH
	tS = kK
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	EG = Fn1018(m, kP)
	a = m.M
	b = m.StepsLeft
	tT = 1
	tU = EG + kP + tT
	tV = tS - tT
	if tV&65535 != 0 {
		kP = tU
		tS = tV
		goto lM
	}
	hJ = tU
	goto lw
lx:
	kU = tW
	kV = kL
	kW = kM
	goto lB
lz:
	*(*uint8)(unsafe.Add(a, uint32(hK))) = uint8(tY)
	tZ = 1
	kS = hK + tZ
	kT = kR - tZ
	goto lA
lC:
	t2 = hI << 1
	EH = int32(*(*uint16)(unsafe.Add(a, uint32(hD+t2))))
	EI = int32(*(*uint16)(unsafe.Add(a, uint32(ap+320+t2))))
	t3 = EH + (EI ^ -1)
	if t3&65535 != 0 {
		goto lN
	}
	t8 = kU
lO:
	t9 = 4
	ua = 1
	ub = hI + ua
	EK = int32(*(*uint16)(unsafe.Add(a, uint32(ap+320+ub<<(uint(ua)%32)))))
	hH = t8
	kK = EK
	kL = kV
	kM = kW
	hI = ub
	kN = kN + t9
	kO = kO + t9
	goto lu
lN:
	kX = kU
	t4 = t3
lP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	EJ = Fn1018(m, kX)
	a = m.M
	b = m.StepsLeft
	t5 = 1
	t6 = EJ + kX + t5
	t7 = t4 - t5
	if t7&65535 != 0 {
		kX = t6
		t4 = t7
		goto lP
	}
	t8 = t6
	goto lO
lD:
	EL = 0
	*(*uint8)(unsafe.Add(a, uint32(kW))) = uint8(EL)
	goto lE
lH:
	ui = k4
	uj = k5
	uk = hF
lQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EO = 0
	*(*uint16)(unsafe.Add(a, uint32(uj))) = uint16(EO)
	ul = ui << 2
	EP = *(*int32)(unsafe.Add(a, uint32(ap+288+ul)))
	*(*int32)(unsafe.Add(a, uint32(ul+(ap+256)))) = EP
	k6 = 1
	um = uk - k6
	un = 65535
	k7 = um & un
	uo = k7 << (uint(k6) % 32)
	k8 = uo + (ap + 320)
	EQ = int32(*(*uint16)(unsafe.Add(a, uint32(k8))))
	up = EQ + k6
	ER = int32(*(*uint16)(unsafe.Add(a, uint32(uo+hD))))
	if uint32(ER) <= uint32(up&un) {
		ui = k7
		uj = k8
		uk = um
		goto lQ
	}
	uq = k7
	ur = k8
	us = up
	goto lI
lJ:
	uv = 0
	k9 = dL
	la = uv
	uw = uv
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ux = *(*int32)(unsafe.Add(a, uint32(ap+256+uw<<2)))
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(ux))))
	if uy != 0 {
		goto lS
	}
	lf = k9
	uE = la
lT:
	lg = uE + 1
	uF = lg & 65535
	if uint32(uF) < uint32(fh) {
		k9 = lf
		la = lg
		uw = uF
		goto lR
	}
	if 98 < uint32(lg&65535) {
		goto lL
	}
	uG = lf
	goto lK
lS:
	lb = k9
	uz = la
	uA = ux
	hN = uy
lU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	ET = base.B2i32(lc == hN&255)
	if lc == hN&255 {
		goto lV
	}
	ld = 99
lW:
	uB = 1
	uC = lb + uB
	if lc == hN&255 {
		goto lX
	}
	le = 8637602
lY:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	if uD != 0 {
		lb = uC
		uz = ld
		uA = le
		hN = uD
		goto lU
	}
	lf = uC
	uE = ld
	goto lT
lV:
	ld = uz
	goto lW
lX:
	le = uA + uB
	goto lY
lr:
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+9)))
	if uI == 0 {
		goto lZ
	}
	uJ = 1
	uK = (uI - uJ) & 65535
	li = lh
	uL = uK + uJ
	uM = 0
l0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = int32(*(*int8)(unsafe.Add(a, uint32(li))))
	if 10 <= uint32((lj-48)&255) {
		goto l1
	}
	uN = -48
l2:
	uO = 1
	uP = uN + lj | uM<<4
	uQ = uL - uO
	if uQ != 0 {
		li = li + uO
		uL = uQ
		uM = uP
		goto l0
	}
	uR = uK + ap + fi + 129
	hO = uP
l3:
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(uR))))
	if EW != 0 {
		goto s
	}
	EX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(hO) < uint32(EX) {
		goto s
	}
	EY = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if uint32(EY) < uint32(hO) {
		goto s
	}
	fj = hO
	goto ab
lZ:
	uR = lh
	hO = 0
	goto l3
l1:
	if 5 < uint32((lj-65)&255) {
		goto s
	}
	uN = -55
	goto l2
j7:
	uX = hP
	uY = lL
	uZ = lL
	u0 = hP
l4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = int32(uint32(uX+uY) >> 1)
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(uW+lM*6))))
	if u1 != 0 {
		goto l5
	}
	lN = u0
l6:
	u2 = lN & 65535
	if u1 != 0 {
		goto l7
	}
	lO = lM
l8:
	lP = lO & 65535
	if lP < u2-1 {
		uX = u2
		uY = lP
		uZ = lO
		u0 = lN
		goto l4
	}
	lQ = lP * 6
	goto j8
l5:
	lN = lM
	goto l6
l7:
	lO = uZ
	goto l8
ka:
	E0 = int32(*(*uint16)(unsafe.Add(a, uint32(hR+2))))
	E1 = int32(*(*uint16)(unsafe.Add(a, uint32(hR+4))))
	lS = lR << 5
	u4 = lS | 31
	lT = 0
	E2 = m.G0
	eq = E2 - 160
	m.G0 = eq
	E3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fl = lT
	dM = eq + 80
	dN = eq
	lU = lT
	hS = lT
	lV = at + E3 + E0<<16 + E1&65535
l9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	if 12 <= uint32(lU) {
		goto ma
	}
	if 191 < uint32(fm) {
		goto mb
	}
	lW = int32(uint32(fm&240) >> 4)
mc:
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(lW)
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(fl)
	lX = fl + lW
	fn = fm & 15
	if 11 < uint32(fn) {
		goto md
	}
	*(*uint16)(unsafe.Add(a, uint32(dN)+2)) = uint16(fn)
	*(*uint16)(unsafe.Add(a, uint32(dM)+2)) = uint16(lX)
	u7 = 4
	lY = lX + fn
	lZ = dN + u7
	l8 = fn
	hT = hS + 2
	l9 = dM + u7
b3:
	va = lV + 1
	if uint32(hT&65535) < 32 {
		fl = lY
		dM = l9
		dN = lZ
		lU = l8
		hS = hT
		lV = va
		goto l9
	}
	if uint32(u4) < uint32(lS) {
		mj = 1
		goto b4
	}
	fo = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hU = at + 18
	E4 = *(*int32)(unsafe.Add(a, uint32(at)))
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(at)+16)))
	fp = lS
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vc = fp << 1 & 62
	E5 = int32(*(*uint16)(unsafe.Add(a, uint32(vc+(eq+80)))))
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(vc+eq))))
	if vd == 0 {
		eu = fo
		goto J
	}
	hV = vd
	er = va + E5
	ct = fo
mf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct == fo {
		goto mg
	}
	vk = 1
	vl = er + vk
	vm = hV - vk
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if uint32(et) < uint32(vb) {
		goto mh
	}
	mc = et
	vn = vm
	vo = vl
mi:
	if mc == 59 {
		eu = ct
		goto J
	}
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if mc != E9 {
		goto ac
	}
	mh = vn
	vD = vo
	mi = ct + 1
mj:
	if mh&65535 != 0 {
		hV = mh
		er = vD
		ct = mi
		goto mf
	}
	eu = mi
J:
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if Fe != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = fp
	mj = 0
b4:
	m.G0 = eq + 160
	if mj == 0 {
		goto Z
	}
	vF = 6
	if uint32(hR+vF) < uint32(u3+uW) {
		fk = fk + vF
		goto j9
	}
	goto Z
mb:
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(fl)
	u8 = fm&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(u8)
	u9 = 2
	lY = fl + u8
	lZ = dN + u9
	l8 = 0
	hT = hS + 1
	l9 = dM + u9
	goto b3
ma:
	u5 = 4
	lW = lU<<(uint(u5)%32)&48 | int32(uint32(fm&240)>>(uint(u5)%32)) + 12
	goto mc
md:
	u6 = 2
	lY = lX
	lZ = dN + u6
	l8 = fn
	hT = hS + 1
	l9 = dM + u6
	goto b3
mk:
	mj = vE
	goto b4
ac:
	vE = 1
	if u4 != fp {
		fp = fp + vE
		goto me
	}
	goto mk
b5:
	mh = vB
	vD = vC
	mi = vA
	goto mj
b6:
	mg = at + E4 + vv&65535
	hX = ct
ml:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(mg))))
	if vy == 0 {
		vA = hX
		vB = vw
		vC = vx
		goto b5
	}
	vz = 1
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	if vy == Fd {
		mg = mg + vz
		hX = hX + vz
		goto ml
	}
	goto ac
b7:
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if vs != Fc {
		goto ac
	}
	vA = ct + 1
	vB = vt
	vC = vu
	goto b5
mh:
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(hU+et<<1))))
	if vp == 65534 {
		goto mm
	}
	md = vp
	me = vm
	mf = vl
mn:
	vr = 65535
	if md&vr != vr {
		vv = md
		vw = me
		vx = mf
		goto b6
	}
	if et == 59 {
		eu = ct
		goto J
	}
	vs = et
	vt = me
	vu = mf
	goto b7
mg:
	ma = hV
	fq = er
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ve = 1
	vf = fq + ve
	vg = ma - ve
	es = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if uint32(vb) <= uint32(es) {
		mc = es
		vn = vg
		vo = vf
		goto mi
	}
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(hU+es<<1))))
	if vh == 65534 {
		goto mp
	}
	mb = vh
	fr = vg
	hW = vf
mq:
	vj = 65535
	if mb&vj != vj {
		vv = mb
		vw = fr
		vx = hW
		goto b6
	}
	if es != 59 {
		vs = es
		vt = fr
		vu = hW
		goto b7
	}
	E8 = int32(*(*uint16)(unsafe.Add(a, uint32(at)+136)))
	if E8 != 65535 {
		goto mr
	}
	if fr&65535 != 0 {
		ma = fr
		fq = hW
		goto mo
	}
	eu = fo
	goto J
mp:
	vi = 2
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+1)))
	E7 = int32(*(*uint16)(unsafe.Add(a, uint32(hU+es<<9+E6<<1))))
	mb = E7
	fr = ma - vi
	hW = fq + vi
	goto mq
mr:
	eu = fo
	goto J
mm:
	vq = 2
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(er)+1)))
	Fb = int32(*(*uint16)(unsafe.Add(a, uint32(hU+et<<9+Fa<<1))))
	md = Fb
	me = hV - vq
	mf = er + vq
	goto mn
kd:
	*(*uint16)(unsafe.Add(a, uint32(dO))) = uint16(fs)
	vJ = ft&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(dP))) = uint16(vJ)
	vK = 2
	mp = fs + vJ
	mq = dP + vK
	mr = 0
	hZ = hY + 1
	ms = dO + vK
	goto bW
kc:
	vG = 4
	mn = ml<<(uint(vG)%32)&48 | int32(uint32(ft&240)>>(uint(vG)%32)) + 12
	goto ke
kf:
	vH = 2
	mp = mo
	mq = dP + vH
	mr = fu
	hZ = hY + 1
	ms = dO + vH
	goto bW
aa:
	if 1114111 != fw {
		fw = fw + 1
		goto kg
	}
	goto km
b8:
	mA = wc
	we = wd
	mB = wb
	goto kl
b9:
	mz = at + Fj + v6&65535
	h3 = cu
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if v9 == 0 {
		wb = h3
		wc = v7
		wd = v8
		goto b8
	}
	wa = 1
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	if v9 == Fs {
		mz = mz + wa
		h3 = h3 + wa
		goto ms
	}
	goto aa
ca:
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if v3 != Fr {
		goto aa
	}
	wb = cu + 1
	wc = v4
	wd = v5
	goto b8
kj:
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(h0+ey<<1))))
	if v0 == 65534 {
		goto mt
	}
	mw = v0
	mx = vX
	my = vW
mu:
	v2 = 65535
	if mw&v2 != v2 {
		v6 = mw
		v7 = mx
		v8 = my
		goto b9
	}
	if ey == 59 {
		ez = cu
		goto I
	}
	v3 = ey
	v4 = mx
	v5 = my
	goto ca
ki:
	mt = h1
	fx = ew
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vP = 1
	vQ = fx + vP
	vR = mt - vP
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if uint32(vM) <= uint32(ex) {
		mv = ex
		vY = vR
		vZ = vQ
		goto kk
	}
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(h0+ex<<1))))
	if vS == 65534 {
		goto mw
	}
	mu = vS
	fy = vR
	h2 = vQ
mx:
	vU = 65535
	if mu&vU != vU {
		v6 = mu
		v7 = fy
		v8 = h2
		goto b9
	}
	if ex != 59 {
		v3 = ex
		v4 = fy
		v5 = h2
		goto ca
	}
	Fn = int32(*(*uint16)(unsafe.Add(a, uint32(at)+136)))
	if Fn != 65535 {
		goto my
	}
	if fy&65535 != 0 {
		mt = fy
		fx = h2
		goto mv
	}
	ez = fv
	goto I
mw:
	vT = 2
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+1)))
	Fm = int32(*(*uint16)(unsafe.Add(a, uint32(h0+ex<<9+Fl<<1))))
	mu = Fm
	fy = mt - vT
	h2 = fx + vT
	goto mx
my:
	ez = fv
	goto I
mt:
	v1 = 2
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+1)))
	Fq = int32(*(*uint16)(unsafe.Add(a, uint32(h0+ey<<9+Fp<<1))))
	mw = Fq
	mx = h1 - v1
	my = ew + v1
	goto mu
kn:
	m.StepsLeft = b - 1
	Fv = Fn8691(m, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fw = Fn8669(m, Fv, dR)
	a = m.M
	b = m.StepsLeft
	N = cR
	O = cS
	P = cT
	Q = cU
	R = cV
	S = cW
	T = bP
	U = cX
	V = cv
	J = cY
	W = cZ
	X = c0
	Y = c1
	Z = c2
	an = c3
	aa = c4
	ao = c5
	ab = c6
	ac = c7
	ad = c8
	ae = c9
	af = da
	ag = db
	ah = dc
	ai = dd
	aj = de
	ak = df
	goto b
bU:
	*(*uint8)(unsafe.Add(a, uint32(i+dg))) = uint8(wj)
	m4 = wi
	dg = dg + 1
	goto jE
jF:
	h4 = m4
mz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if m5 != 32 {
		goto mA
	}
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(dg+(i-1)))))
	if Fz == 32 {
		h4 = h4 + 1
		goto mz
	}
mB:
	if dg != 127 {
		goto mC
	}
	wk = 0
	goto jI
mA:
	if m5 != 0 {
		goto mB
	}
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(i+dg-1))))
	wh = dg - base.B2i32(Fy == 32)
	goto jH
mC:
	wi = h4 + 1
	wj = m5
	goto bU
jJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
jK:
	FD = *(*int32)(unsafe.Add(a, uint32(bQ)+104))
	FE = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	FF = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	*(*int32)(unsafe.Add(a, uint32(dh))) = FD + (i + (FE - FF))
	goto jL
jM:
	FJ = *(*int32)(unsafe.Add(a, uint32(bR)+104))
	FK = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	FL = *(*int32)(unsafe.Add(a, uint32(bR)+40))
	*(*int32)(unsafe.Add(a, uint32(dh))) = FJ + (h5 + (FK - FL))
	goto jN
jO:
	FP = *(*int32)(unsafe.Add(a, uint32(bS)+104))
	FQ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	FR = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	*(*int32)(unsafe.Add(a, uint32(dh))) = FP + (h6 + (FQ - FR))
	goto jP
jQ:
	FV = *(*int32)(unsafe.Add(a, uint32(bT)+104))
	FW = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	FX = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	*(*int32)(unsafe.Add(a, uint32(dh))) = FV + (h7 + (FW - FX))
	goto jR
jS:
	m.StepsLeft = b - 1
	F1 = Fn8719(m, 2, f)
	a = m.M
	b = m.StepsLeft
	ws = F1
	goto jT
jv:
	if nd&1 == 0 {
		bU = fz
		goto r
	}
	m.StepsLeft = b - 1
	wz = Fn8531(m, cx, nf)
	a = m.M
	b = m.StepsLeft
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if wA != 0 {
		ww = wA
		wx = fA
		nd = wz
		goto jq
	}
	wB = wz
	goto jw
js:
	ne = h8 | 32
	goto jt
jx:
	bU = ia - 16
	goto r
jy:
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	bU = F3 | ia<<8 - 20736
	goto r
jz:
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+2)))
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	bU = F4 | (ia<<16 | F5<<8) - 7077888
	goto r
jA:
	bU = wD<<8 | wE<<16 | wC
	goto r
jB:
	m.StepsLeft = b - 1
	Fn1062(m, wF)
	a = m.M
	b = m.StepsLeft
	goto jC
jD:
	m.StepsLeft = b - 1
	F7 = Fn8732(m, j, 28672, bU, f)
	a = m.M
	b = m.StepsLeft
	goto u
jh:
	if nh&1 == 0 {
		bV = fB
		goto q
	}
	m.StepsLeft = b - 1
	wM = Fn8531(m, cy, nj)
	a = m.M
	b = m.StepsLeft
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if wN != 0 {
		wJ = wN
		wK = fC
		nh = wM
		goto jc
	}
	wO = wM
	goto ji
je:
	ni = ib | 32
	goto jf
jj:
	bV = id - 16
	goto q
jk:
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	bV = F9 | id<<8 - 20736
	goto q
jl:
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+2)))
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	bV = Ga | (id<<16 | Gb<<8) - 7077888
	goto q
jm:
	bV = wQ<<8 | wR<<16 | wP
	goto q
jn:
	m.StepsLeft = b - 1
	Fn1062(m, wS)
	a = m.M
	b = m.StepsLeft
	goto jo
jp:
	m.StepsLeft = b - 1
	Gd = Fn8732(m, j, 28673, bV, f)
	a = m.M
	b = m.StepsLeft
	goto u
g6:
	if nk&1 == 0 {
		bW = fD
		goto l
	}
	m.StepsLeft = b - 1
	wZ = Fn8531(m, cz, nm)
	a = m.M
	b = m.StepsLeft
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if w0 != 0 {
		wW = w0
		wX = fE
		nk = wZ
		goto g1
	}
	w1 = wZ
	goto g7
g3:
	nl = ie | 32
	goto g4
g8:
	bW = ih - 16
	goto l
g9:
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+1)))
	bW = Gf | ih<<8 - 20736
	goto l
ha:
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+2)))
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+1)))
	bW = Gg | (ih<<16 | Gh<<8) - 7077888
	goto l
hb:
	bW = w3<<8 | w4<<16 | w2
	goto l
hc:
	m.StepsLeft = b - 1
	Fn1062(m, w5)
	a = m.M
	b = m.StepsLeft
	goto hd
he:
	m.StepsLeft = b - 1
	Gj = Fn8732(m, j, 8192, bW, f)
	a = m.M
	b = m.StepsLeft
	goto u
hk:
	if no&1 == 0 {
		bX = fF
		goto m
	}
	m.StepsLeft = b - 1
	xc = Fn8531(m, cA, nq)
	a = m.M
	b = m.StepsLeft
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if xd != 0 {
		w9 = xd
		xa = fG
		no = xc
		goto hf
	}
	xe = xc
	goto hl
hh:
	np = ii | 32
	goto hi
hm:
	bX = ik - 16
	goto m
hn:
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+1)))
	bX = Gl | ik<<8 - 20736
	goto m
ho:
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+2)))
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+1)))
	bX = Gm | (ik<<16 | Gn<<8) - 7077888
	goto m
hp:
	bX = xg<<8 | xh<<16 | xf
	goto m
hq:
	m.StepsLeft = b - 1
	Fn1062(m, xi)
	a = m.M
	b = m.StepsLeft
	goto hr
hs:
	m.StepsLeft = b - 1
	Gp = Fn8732(m, j, 4106, bX, f)
	a = m.M
	b = m.StepsLeft
	goto u
hy:
	if ns&1 == 0 {
		bY = fH
		goto n
	}
	m.StepsLeft = b - 1
	xp = Fn8531(m, cB, nu)
	a = m.M
	b = m.StepsLeft
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if xq != 0 {
		xm = xq
		xn = fI
		ns = xp
		goto ht
	}
	xr = xp
	goto hz
hv:
	nt = il | 32
	goto hw
hA:
	bY = in - 16
	goto n
hB:
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	bY = Gr | in<<8 - 20736
	goto n
hC:
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+2)))
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	bY = Gs | (in<<16 | Gt<<8) - 7077888
	goto n
hD:
	bY = xt<<8 | xu<<16 | xs
	goto n
hE:
	m.StepsLeft = b - 1
	Fn1062(m, xv)
	a = m.M
	b = m.StepsLeft
	goto hF
hG:
	m.StepsLeft = b - 1
	Gv = Fn8732(m, j, bY, 1, f)
	a = m.M
	b = m.StepsLeft
	goto u
mD:
	if xB == 0 {
		goto mE
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(y)))
	nz = 25837794
	nA = Gx
mF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = nz
	iq = 256
mG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	switch dW - 32 {
	case 0, 13:
		goto cb
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto mH
	default:
	}
	if dW == 95 {
		goto cb
	}
mH:
	if 4 < uint32((dW-9)&255) {
		goto mI
	}
cb:
	nB = nB + 1
	iq = iq + 256
	goto mG
hK:
	if uint32((dU-65)&255) < 26 {
		goto mJ
	}
	xw = dU
mK:
	if dU != 0 {
		goto mL
	}
	fJ = io
mM:
	ny = nw
	ip = 256
mN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ny))))
	switch dV - 32 {
	case 0, 13:
		goto cc
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto mO
	default:
	}
	if dV == 95 {
		goto cc
	}
mO:
	if 4 < uint32((dV-9)&255) {
		goto mP
	}
cc:
	ny = ny + 1
	ip = ip + 256
	goto mN
mJ:
	xw = dU | 32
	goto mK
mL:
	fJ = xw + io
	goto mM
mP:
	if uint32((dV-65)&255) < 26 {
		goto mQ
	}
	xx = dV
mR:
	if dV != 0 {
		goto mS
	}
	fK = ip
mT:
	if (fK|fJ)&255 == 0 {
		goto mU
	}
	if fK != fJ {
		goto mV
	}
mW:
	xA = 8
	nv = nv + fJ>>(uint(xA)%32)
	nw = nw + fK>>(uint(xA)%32)
	goto hH
cd:
	goto mD
mQ:
	xx = dV | 32
	goto mR
mS:
	fK = xx + ip
	goto mT
mU:
	xB = 0
	goto cd
mV:
	xy = 255
	xz = fJ&xy - fK&xy
	if xz != 0 {
		xB = xz
		goto cd
	}
	goto mW
mE:
	m.StepsLeft = b - 1
	Fn8690(m, j, 1114111)
	a = m.M
	b = m.StepsLeft
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
mX:
	if xH == 0 {
		goto mY
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(y)))
	nD = 25837800
	nE = Gy
mZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = nD
	is = 256
m0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	switch dY - 32 {
	case 0, 13:
		goto ce
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto m1
	default:
	}
	if dY == 95 {
		goto ce
	}
m1:
	if 4 < uint32((dY-9)&255) {
		goto m2
	}
ce:
	nF = nF + 1
	is = is + 256
	goto m0
mI:
	if uint32((dW-65)&255) < 26 {
		goto m3
	}
	xC = dW
m4:
	if dW != 0 {
		goto m5
	}
	fL = iq
m6:
	nC = nA
	ir = 256
m7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(nC))))
	switch dX - 32 {
	case 0, 13:
		goto cf
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto m8
	default:
	}
	if dX == 95 {
		goto cf
	}
m8:
	if 4 < uint32((dX-9)&255) {
		goto m9
	}
cf:
	nC = nC + 1
	ir = ir + 256
	goto m7
m3:
	xC = dW | 32
	goto m4
m5:
	fL = xC + iq
	goto m6
m9:
	if uint32((dX-65)&255) < 26 {
		goto na
	}
	xD = dX
nb:
	if dX != 0 {
		goto nc
	}
	fM = ir
nd:
	if (fM|fL)&255 == 0 {
		goto ne
	}
	if fM != fL {
		goto nf
	}
ng:
	xG = 8
	nz = nz + fL>>(uint(xG)%32)
	nA = nA + fM>>(uint(xG)%32)
	goto mF
cg:
	goto mX
na:
	xD = dX | 32
	goto nb
nc:
	fM = xD + ir
	goto nd
ne:
	xH = 0
	goto cg
nf:
	xE = 255
	xF = fL&xE - fM&xE
	if xF != 0 {
		xH = xF
		goto cg
	}
	goto ng
mY:
	m.StepsLeft = b - 1
	Fn8690(m, j, 127)
	a = m.M
	b = m.StepsLeft
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
nh:
	if xN != 0 {
		goto ni
	}
	m.StepsLeft = b - 1
	aw = Fn8732(m, j, 8192, 1, f)
	a = m.M
	b = m.StepsLeft
	Gz = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	GA = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	if Gz|GA != 0 {
		goto ad
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+20)))
	if GB&1 != 0 {
		goto ad
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	GC = *(*int32)(unsafe.Add(a, uint32(nH)))
	if GC == 0 {
		goto nj
	}
	GF = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	m.StepsLeft = b - 1
	GG = Fn8667(m, aw, GF+1)
	a = m.M
	b = m.StepsLeft
	if GG == 0 {
		goto ad
	}
	GH = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	xP = GH << 2
	if xP != 0 {
		goto nk
	}
nl:
	GI = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(GI))) = 0
	GJ = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = GJ + 1
nm:
	nI = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	if nI == 0 {
		goto ad
	}
	if nI != 25542640 {
		goto nn
	}
no:
	*(*int64)(unsafe.Add(a, uint32(aw)+36)) = 0
ad:
	m.StepsLeft = b - 1
	Fn8697(m, aw)
	a = m.M
	b = m.StepsLeft
	goto u
m2:
	if uint32((dY-65)&255) < 26 {
		goto np
	}
	xI = dY
nq:
	if dY != 0 {
		goto nr
	}
	fN = is
ns:
	nG = nE
	it = 256
nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(nG))))
	switch dZ - 32 {
	case 0, 13:
		goto ch
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto nu
	default:
	}
	if dZ == 95 {
		goto ch
	}
nu:
	if 4 < uint32((dZ-9)&255) {
		goto nv
	}
ch:
	nG = nG + 1
	it = it + 256
	goto nt
np:
	xI = dY | 32
	goto nq
nr:
	fN = xI + is
	goto ns
nv:
	if uint32((dZ-65)&255) < 26 {
		goto nw
	}
	xJ = dZ
nx:
	if dZ != 0 {
		goto ny
	}
	fO = it
nz:
	if (fO|fN)&255 == 0 {
		goto nA
	}
	if fO != fN {
		goto nB
	}
nC:
	xM = 8
	nD = nD + fN>>(uint(xM)%32)
	nE = nE + fO>>(uint(xM)%32)
	goto mZ
ci:
	goto nh
nw:
	xJ = dZ | 32
	goto nx
ny:
	fO = xJ + it
	goto nz
nA:
	xN = 0
	goto ci
nB:
	xK = 255
	xL = fN&xK - fO&xK
	if xL != 0 {
		xN = xL
		goto ci
	}
	goto nC
ni:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	N = c
	O = g
	P = l
	Q = t
	R = p
	S = B
	T = f
	U = e
	V = j
	J = i
	W = d
	X = z
	Y = D
	Z = k
	an = x
	aa = E
	ao = y
	ab = A
	ac = n
	ad = C
	ae = q
	af = r
	ag = u
	ah = s
	ai = v
	aj = w
	ak = o
	goto b
nj:
	GD = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	xO = GD<<2 - 4
	if xO != 0 {
		goto nD
	}
nE:
	GE = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = GE - 1
	goto nm
nD:
	base.MemoryCopy(m, nH, nH+4, xO)
	goto nE
nk:
	xQ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	base.MemoryCopy(m, xQ+4, xQ, xP)
	goto nl
nn:
	m.StepsLeft = b - 1
	Fn1062(m, nI)
	a = m.M
	b = m.StepsLeft
	goto no
eZ:
	if eB == 0 {
		goto nF
	}
nG:
	eE = eC + eD
	goto e0
nF:
	GP = *(*int32)(unsafe.Add(a, uint32(K)+24))
	GQ = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if GP|GQ != 0 {
		goto ae
	}
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	if GR&1 != 0 {
		goto ae
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	GS = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if GS == 0 {
		goto nH
	}
	GV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	GW = Fn8667(m, K, GV+1)
	a = m.M
	b = m.StepsLeft
	if GW == 0 {
		goto ae
	}
	GX = *(*int32)(unsafe.Add(a, uint32(K)+16))
	xV = GX << 2
	if xV != 0 {
		goto nI
	}
nJ:
	GY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(GY))) = 0
	GZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = GZ + 1
nK:
	nK = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if nK == 0 {
		goto ae
	}
	if nK != 25542640 {
		goto nL
	}
nM:
	*(*int64)(unsafe.Add(a, uint32(K)+36)) = 0
ae:
	m.StepsLeft = b - 1
	Fn8697(m, K)
	a = m.M
	b = m.StepsLeft
	goto nG
nH:
	GT = *(*int32)(unsafe.Add(a, uint32(K)+16))
	xU = GT<<2 - 4
	if xU != 0 {
		goto nN
	}
nO:
	GU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = GU - 1
	goto nK
nN:
	base.MemoryCopy(m, nJ, nJ+4, xU)
	goto nO
nI:
	xW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	base.MemoryCopy(m, xW+4, xW, xV)
	goto nJ
nL:
	m.StepsLeft = b - 1
	Fn1062(m, nK)
	a = m.M
	b = m.StepsLeft
	goto nM
e1:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 65538
	fS = dn
	fT = aH
	fU = do
	fV = dp
	fW = dq
	fX = dr
	eO = aK
	b9 = aC
	fY = K
	fZ = ds
	eP = dt
	f0 = du
	f1 = dv
	f2 = cC
	f3 = dw
	f4 = dx
	f5 = bZ
	f6 = dy
	f7 = dz
	f8 = dA
	f9 = dB
	goto B
e2:
	Ha = *(*int32)(unsafe.Add(a, uint32(bZ)))
	x3 = Ha + eE
	*(*int32)(unsafe.Add(a, uint32(bZ))) = x3
	Hb = *(*int32)(unsafe.Add(a, uint32(nL)+8))
	x4 = int32(*(*int16)(unsafe.Add(a, uint32(nL)+4)))
	if x4 < 0 {
		goto nP
	}
	x5 = x4 >> 5
nQ:
	if x3 != x5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 0
	goto aK
nP:
	x5 = Hb
	goto nQ
e3:
	nM = Hd
	goto e4
e5:
	yb = cC
	goto e6
e7:
	iw = Hg
	goto e8
e9:
	yf = eE
	goto fa
dP:
	yg = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if yg <= 0 {
		goto bs
	}
	yh = yg
	nO = nN
	ix = nN
nR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yi = 1
	fP = ix + yi
	yj = *(*int32)(unsafe.Add(a, uint32(j)+36))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(yj+ix<<(uint(yi)%32)))))
	if fQ&64512 != 55296 {
		ax = fQ
		fR = fP
		goto aW
	}
	if fP == yh {
		ax = fQ
		fR = fP
		goto aW
	}
	yk = int32(*(*uint16)(unsafe.Add(a, uint32(yj+fP<<1))))
	if yk&64512 != 56320 {
		ax = fQ
		fR = fP
		goto aW
	}
	ax = fQ<<10 + yk - 56613888
	fR = ix + 2
aW:
	if uint32(ax) < 32 {
		goto aX
	}
	if uint32(ax) < 127 {
		goto aY
	}
	if uint32(ax) < 160 {
		goto aX
	}
	if uint32(ax) < 55296 {
		goto aY
	}
	yl = 65534
	if base.B2i32(ax&yl == yl)|base.B2i32(uint32(ax) < 57344)|base.B2i32(uint32(ax-64976) < 32) != 0 {
		goto aX
	}
	if uint32(ax) < 1114112 {
		goto nS
	}
aX:
	if nO&-2147483647 != 1 {
		goto af
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(cD)+4)))
	iy = base.I32_extend16_s(ym)
	if iy < 0 {
		goto nT
	}
	iz = iy >> 5
nU:
	yn = 1
	nP = iz - yn
	yo = 0
	if nP|base.B2i32(ym&yn == yo) == yo {
		goto nV
	}
	if iz == 0 {
		goto af
	}
	if iz <= 1024 {
		goto nW
	}
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = nP
	Hn = iy | 65504
	*(*uint16)(unsafe.Add(a, uint32(cD)+4)) = uint16(Hn)
af:
	m.StepsLeft = b - 1
	Fn8921(m, cD, ax)
	a = m.M
	b = m.StepsLeft
	yr = 0
nX:
	ys = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if fR < ys {
		yh = ys
		nO = yr
		ix = fR
		goto nR
	}
	goto bs
cj:
	m.StepsLeft = b - 1
	Hq = Fn8749(m, cD, eF+12, 0, yp)
	a = m.M
	b = m.StepsLeft
	if ax == 92 {
		goto nY
	}
	yq = 0
nZ:
	yr = yq
	goto nX
aY:
	*(*uint16)(unsafe.Add(a, uint32(eF)+12)) = uint16(ax)
	yp = 1
	goto cj
nS:
	if uint32(ax) < 65536 {
		goto aY
	}
	Ho = ax&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(eF)+14)) = uint16(Ho)
	Hp = int32(uint32(ax)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(eF)+12)) = uint16(Hp)
	yp = 2
	goto cj
nT:
	iz = Hk
	goto nU
nV:
	Hl = 2
	*(*uint16)(unsafe.Add(a, uint32(cD)+4)) = uint16(Hl)
	goto af
nW:
	Hm = iy&31 | nP<<5
	*(*uint16)(unsafe.Add(a, uint32(cD)+4)) = uint16(Hm)
	goto af
nY:
	yq = nO + 1
	goto nZ
n0:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I4
	JB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(JB)+4)) = I6
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I3
	G = 36
	dC = o
	goto C
n1:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65538
	I = e
	aA = am
	goto c
aZ:
	L = c
	aV = g
	ob = t
	oc = p
	od = f
	Ai = base.B2i32(n4 == 0)
	dE = e
	i0 = am
	Aj = k
	oe = q
	of = r
	Ak = o
	goto cN
dq:
	I3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+4))
	m.StepsLeft = b - 1
	I7 = Fn8716(m, g, k, e+35, f)
	a = m.M
	b = m.StepsLeft
	I8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < I8 {
		I = e
		aA = am
		goto c
	}
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	zo = 0
	zp = base.B2i32(I9 == zo) & base.B2i32(I7 == 93)
	if l|zp == zo {
		goto n0
	}
	zq = 0
	if zp&base.B2i32(ay&65535 == zq) == zq {
		goto n1
	}
	if bi == 1 {
		goto n2
	}
n3:
	m.StepsLeft = b - 1
	Jw = Fn8669(m, c, 65535)
	a = m.M
	b = m.StepsLeft
	Jx = 36
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(Jx)
	n3 = 1
	zF = e + 100
	zG = e + 292
	zH = 0
	m.StepsLeft = b - 1
	Jy = Fn8749(m, zF, zG, zH, n3)
	a = m.M
	b = m.StepsLeft
	Jz = 93
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(Jz)
	m.StepsLeft = b - 1
	JA = Fn8749(m, zF, zG, zH, n3)
	a = m.M
	b = m.StepsLeft
	n4 = n3
	goto aZ
dt:
	if ay&65535 != 0 {
		goto d
	}
	if bi == 1 {
		goto n4
	}
n5:
	yZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+40)))
	if yZ&1 != 0 {
		goto n6
	}
	In = *(*int32)(unsafe.Add(a, uint32(e)+44))
	nU = base.I32_extend16_s(yZ)
	if nU < 0 {
		goto n7
	}
	y0 = nU >> 5
n8:
	if y0 == 0 {
		goto a0
	}
	y1 = nU & 30
n9:
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(y1)
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Io = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Io == 0 {
		goto oa
	}
ob:
	m.StepsLeft = b - 1
	eI = Fn8716(m, g, k, e+35, f)
	a = m.M
	b = m.StepsLeft
	Is = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Is {
		I = e
		aA = am
		goto c
	}
	if eI == 125 {
		goto oc
	}
od:
	if uint32(eI) <= 65535 {
		goto oe
	}
	if 1114111 < uint32(eI) {
		goto a0
	}
	Iu = eI&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e)+294)) = uint16(Iu)
	Iv = int32(uint32(eI)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(Iv)
	y5 = 2
of:
	m.StepsLeft = b - 1
	Iw = Fn8749(m, e+36, e+292, 0, y5)
	a = m.M
	b = m.StepsLeft
	goto a0
dr:
	yK = 2
	if ay&65535|base.B2i32(bi != yK) != 0 {
		goto d
	}
	aW = c
	aX = g
	aY = l
	aZ = t
	a0 = p
	a1 = 38
	a2 = f
	a3 = yK
	a4 = e
	a5 = d
	a6 = am
	a7 = k
	a8 = bj
	a9 = n
	ba = q
	bb = r
	bc = u
	bd = s
	be = v
	bf = w
	bg = o
	goto h
ds:
	if ay&65535 != 0 {
		goto d
	}
	if bi != 0 {
		goto og
	}
	HV = m.G0
	yI = HV - 16
	m.G0 = yI
	m.StepsLeft = b - 1
	HW = Fn8669(m, c, 45)
	a = m.M
	b = m.StepsLeft
	m.G0 = yI + 16
	m.StepsLeft = b - 1
	HX = Fn8716(m, g, k, e+35, f)
	a = m.M
	b = m.StepsLeft
	HY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < HY {
		I = e
		aA = am
		goto c
	}
	if HX != 93 {
		goto d
	}
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if HZ != 0 {
		goto d
	}
	yJ = 25837784
	m.StepsLeft = b - 1
	H0 = Fn8749(m, e+100, yJ, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = yJ
	n4 = bj
	goto aZ
du:
	if bi == 1 {
		goto oh
	}
oi:
	switch ay&65535 - 38 {
	case 0:
		goto d
	default:
	case 7:
		goto oj
	}
ok:
	HT = 93
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(HT)
	m.StepsLeft = b - 1
	HU = Fn8749(m, e+100, e+292, 0, 1)
	a = m.M
	b = m.StepsLeft
	n4 = bj
	goto aZ
oh:
	yt = 0
	Ht = m.G0
	eG = Ht - 16
	m.G0 = eG
	if yt < d {
		goto ol
	}
	iA = yt
om:
	if 1114111 <= iA {
		goto on
	}
	d0 = iA
oo:
	yu = 0
	if yu < d {
		goto op
	}
	nQ = yu
oq:
	if 1114111 <= nQ {
		goto or
	}
	iB = nQ
os:
	if uint32(iA) < uint32(iB) {
		goto ot
	}
	if d0 != iB {
		goto ag
	}
	m.StepsLeft = b - 1
	HF = Fn8669(m, c, d0)
	a = m.M
	b = m.StepsLeft
ag:
	m.G0 = eG + 16
	iE = e + 100
	HG = m.G0
	b0 = HG - 16
	m.G0 = b0
	if d < 32 {
		goto a1
	}
	if uint32(d) < 127 {
		goto a2
	}
	if uint32(d) < 160 {
		goto a1
	}
	if uint32(d) < 55296 {
		goto a2
	}
	yF = 65534
	if base.B2i32(d&yF == yF)|base.B2i32(uint32(d) < 57344)|base.B2i32(uint32(d-64976) < 32) != 0 {
		goto a1
	}
	if uint32(d) < 1114112 {
		goto a2
	}
a1:
	m.StepsLeft = b - 1
	Fn8921(m, iE, d)
	a = m.M
	b = m.StepsLeft
ou:
	m.G0 = b0 + 16
	goto oi
ol:
	iA = d
	goto om
on:
	d0 = 1114111
	goto oo
op:
	nQ = d
	goto oq
or:
	iB = 1114111
	goto os
ot:
	yv = 1
	iC = iB + yv
	iD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iD&yv == 0 {
		goto ah
	}
	if iD != 1 {
		goto ov
	}
	yx = -2
ow:
	Hv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Hw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Hv|Hw != 0 {
		goto ah
	}
	Hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if Hx&1 != 0 {
		goto ah
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yy = Hy + iD<<2
	if d0 == yx {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(yy-4))) = d0
	yz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d <= 1114110 {
		goto oy
	}
	m.StepsLeft = b - 1
	HD = Fn8667(m, c, yz+1)
	a = m.M
	b = m.StepsLeft
	if HD == 0 {
		goto K
	}
	yE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yE + 1
	HE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(HE+yE<<2))) = 1114112
K:
	nR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if nR == 0 {
		goto ag
	}
	if nR != 25542640 {
		goto oz
	}
oA:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = d0
	m.StepsLeft = b - 1
	Fn8668(m, c, eG+4, 2)
	a = m.M
	b = m.StepsLeft
	goto ag
ov:
	Hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yw = *(*int32)(unsafe.Add(a, uint32(Hu+iD<<2-8)))
	if d0 < yw {
		goto ah
	}
	yx = yw
	goto ow
ox:
	*(*int32)(unsafe.Add(a, uint32(yy-8))) = iC
	if iC != 1114112 {
		goto K
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Hz - 1
	goto K
oy:
	m.StepsLeft = b - 1
	HA = Fn8667(m, c, yz+2)
	a = m.M
	b = m.StepsLeft
	if HA == 0 {
		goto K
	}
	yA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yA + yB
	HB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yC = 2
	*(*int32)(unsafe.Add(a, uint32(HB+yA<<(uint(yC)%32)))) = iC
	yD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yD + yB
	HC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(HC+yD<<(uint(yC)%32)))) = 1114112
	goto K
oz:
	m.StepsLeft = b - 1
	Fn1062(m, nR)
	a = m.M
	b = m.StepsLeft
	goto oA
a2:
	switch d - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto oB
	default:
	}
	if uint32(d) <= 255 {
		goto oC
	}
	if 27 < uint32(d-8206) {
		goto oD
	}
	if uint32(d-8208) < 24 {
		goto ai
	}
oE:
	HK = 92
	*(*uint16)(unsafe.Add(a, uint32(b0)+10)) = uint16(HK)
	m.StepsLeft = b - 1
	HL = Fn8749(m, iE, b0+10, 0, 1)
	a = m.M
	b = m.StepsLeft
ai:
	*(*uint16)(unsafe.Add(a, uint32(b0)+12)) = uint16(d)
	yG = 1
oF:
	m.StepsLeft = b - 1
	HO = Fn8749(m, iE, b0+12, 0, yG)
	a = m.M
	b = m.StepsLeft
	goto ou
oG:
	HM = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b0)+14)) = uint16(HM)
	HN = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b0)+12)) = uint16(HN)
	yG = 2
	goto oF
oB:
	HH = 92
	*(*uint16)(unsafe.Add(a, uint32(b0)+8)) = uint16(HH)
	m.StepsLeft = b - 1
	HI = Fn8749(m, iE, b0+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto ai
oD:
	if 65535 < uint32(d) {
		goto oG
	}
	goto ai
oC:
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	if HJ&4 != 0 {
		goto oE
	}
	goto ai
oj:
	HP = m.G0
	yH = HP - 16
	m.G0 = yH
	m.StepsLeft = b - 1
	HQ = Fn8669(m, c, 45)
	a = m.M
	b = m.StepsLeft
	m.G0 = yH + 16
	HR = 45
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(HR)
	m.StepsLeft = b - 1
	HS = Fn8749(m, e+100, e+292, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto ok
og:
	aW = c
	aX = g
	aY = l
	aZ = t
	a0 = p
	a1 = 45
	a2 = f
	a3 = bi
	a4 = e
	a5 = d
	a6 = am
	a7 = k
	a8 = bj
	a9 = n
	ba = q
	bb = r
	bc = u
	bd = s
	be = v
	bf = w
	bg = o
	goto h
n4:
	yL = 0
	H1 = m.G0
	eH = H1 - 16
	m.G0 = eH
	if yL < d {
		goto oH
	}
	iF = yL
oI:
	if 1114111 <= iF {
		goto oJ
	}
	d1 = iF
oK:
	yM = 0
	if yM < d {
		goto oL
	}
	nS = yM
oM:
	if 1114111 <= nS {
		goto oN
	}
	iG = nS
oO:
	if uint32(iF) < uint32(iG) {
		goto oP
	}
	if d1 != iG {
		goto aj
	}
	m.StepsLeft = b - 1
	Id = Fn8669(m, c, d1)
	a = m.M
	b = m.StepsLeft
aj:
	m.G0 = eH + 16
	iJ = e + 100
	Ie = m.G0
	b1 = Ie - 16
	m.G0 = b1
	if d < 32 {
		goto a3
	}
	if uint32(d) < 127 {
		goto a4
	}
	if uint32(d) < 160 {
		goto a3
	}
	if uint32(d) < 55296 {
		goto a4
	}
	yX = 65534
	if base.B2i32(d&yX == yX)|base.B2i32(uint32(d) < 57344)|base.B2i32(uint32(d-64976) < 32) != 0 {
		goto a3
	}
	if uint32(d) < 1114112 {
		goto a4
	}
a3:
	m.StepsLeft = b - 1
	Fn8921(m, iJ, d)
	a = m.M
	b = m.StepsLeft
oQ:
	m.G0 = b1 + 16
	goto n5
oH:
	iF = d
	goto oI
oJ:
	d1 = 1114111
	goto oK
oL:
	nS = d
	goto oM
oN:
	iG = 1114111
	goto oO
oP:
	yN = 1
	iH = iG + yN
	iI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iI&yN == 0 {
		goto ak
	}
	if iI != 1 {
		goto oR
	}
	yP = -2
oS:
	H3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if H3|H4 != 0 {
		goto ak
	}
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if H5&1 != 0 {
		goto ak
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yQ = H6 + iI<<2
	if d1 == yP {
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(yQ-4))) = d1
	yR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d <= 1114110 {
		goto oU
	}
	m.StepsLeft = b - 1
	Ib = Fn8667(m, c, yR+1)
	a = m.M
	b = m.StepsLeft
	if Ib == 0 {
		goto L
	}
	yW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yW + 1
	Ic = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Ic+yW<<2))) = 1114112
L:
	nT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if nT == 0 {
		goto aj
	}
	if nT != 25542640 {
		goto oV
	}
oW:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = iH
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = d1
	m.StepsLeft = b - 1
	Fn8668(m, c, eH+4, 2)
	a = m.M
	b = m.StepsLeft
	goto aj
oR:
	H2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yO = *(*int32)(unsafe.Add(a, uint32(H2+iI<<2-8)))
	if d1 < yO {
		goto ak
	}
	yP = yO
	goto oS
oT:
	*(*int32)(unsafe.Add(a, uint32(yQ-8))) = iH
	if iH != 1114112 {
		goto L
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H7 - 1
	goto L
oU:
	m.StepsLeft = b - 1
	H8 = Fn8667(m, c, yR+2)
	a = m.M
	b = m.StepsLeft
	if H8 == 0 {
		goto L
	}
	yS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yS + yT
	H9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yU = 2
	*(*int32)(unsafe.Add(a, uint32(H9+yS<<(uint(yU)%32)))) = iH
	yV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yV + yT
	Ia = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Ia+yV<<(uint(yU)%32)))) = 1114112
	goto L
oV:
	m.StepsLeft = b - 1
	Fn1062(m, nT)
	a = m.M
	b = m.StepsLeft
	goto oW
a4:
	switch d - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto oX
	default:
	}
	if uint32(d) <= 255 {
		goto oY
	}
	if 27 < uint32(d-8206) {
		goto oZ
	}
	if uint32(d-8208) < 24 {
		goto al
	}
o0:
	Ii = 92
	*(*uint16)(unsafe.Add(a, uint32(b1)+10)) = uint16(Ii)
	m.StepsLeft = b - 1
	Ij = Fn8749(m, iJ, b1+10, 0, 1)
	a = m.M
	b = m.StepsLeft
al:
	*(*uint16)(unsafe.Add(a, uint32(b1)+12)) = uint16(d)
	yY = 1
o1:
	m.StepsLeft = b - 1
	Im = Fn8749(m, iJ, b1+12, 0, yY)
	a = m.M
	b = m.StepsLeft
	goto oQ
o2:
	Ik = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b1)+14)) = uint16(Ik)
	Il = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b1)+12)) = uint16(Il)
	yY = 2
	goto o1
oX:
	If = 92
	*(*uint16)(unsafe.Add(a, uint32(b1)+8)) = uint16(If)
	m.StepsLeft = b - 1
	Ig = Fn8749(m, iJ, b1+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto al
oZ:
	if 65535 < uint32(d) {
		goto o2
	}
	goto al
oY:
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	if Ih&4 != 0 {
		goto o0
	}
	goto al
n6:
	y1 = 2
	goto n9
n7:
	y0 = In
	goto n8
o3:
	eJ = e + 36
	m.StepsLeft = b - 1
	Fn8693(m, c, eJ)
	a = m.M
	b = m.StepsLeft
	Ix = 123
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(Ix)
	iK = 0
	aD = e + 100
	y6 = e + 292
	m.StepsLeft = b - 1
	Iy = Fn8749(m, aD, y6, iK, 1)
	a = m.M
	b = m.StepsLeft
	y7 = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	nV = int32(*(*int16)(unsafe.Add(a, uint32(eJ)+4)))
	if nV < iK {
		goto o4
	}
	y8 = nV >> 5
o5:
	if 0 < y8 {
		goto o6
	}
o7:
	I1 = 125
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(I1)
	m.StepsLeft = b - 1
	I2 = Fn8749(m, aD, y6, 0, 1)
	a = m.M
	b = m.StepsLeft
	zY = iK
	zZ = o
	goto bp
oa:
	Ip = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(g)))
	Ir = *(*int32)(unsafe.Add(a, uint32(y2)+8))
	y3 = int32(*(*int16)(unsafe.Add(a, uint32(y2)+4)))
	if y3 < 0 {
		goto o8
	}
	y4 = y3 >> 5
o9:
	if Iq == y4 {
		goto d
	}
	goto ob
o8:
	y4 = Ir
	goto o9
oc:
	It = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if It == 0 {
		goto o3
	}
	goto od
oe:
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(eI)
	y5 = 1
	goto of
o4:
	y8 = y7
	goto o5
o6:
	y9 = y7
	nW = nV
	eK = iK
pa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	za = base.I32_extend16_s(nW)
	if za < 0 {
		goto pb
	}
	nX = za >> 5
pc:
	if uint32(nX) <= uint32(eK) {
		al = 65535
		goto M
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(eJ)+16))
	if nW&2 != 0 {
		goto pd
	}
	nY = Iz
pe:
	zb = nY + eK<<1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(zb))))
	if cE&63488 != 55296 {
		al = cE
		goto M
	}
	if cE&1024 == 0 {
		goto pf
	}
	if eK == 0 {
		al = cE
		goto M
	}
	zg = int32(*(*uint16)(unsafe.Add(a, uint32(zb-2))))
	if zg&64512 == 55296 {
		goto pg
	}
	al = cE
M:
	IJ = m.G0
	b3 = IJ - 16
	m.G0 = b3
	if al < 32 {
		goto a5
	}
	if uint32(al) < 127 {
		goto a6
	}
	if uint32(al) < 160 {
		goto a5
	}
	if uint32(al) < 55296 {
		goto a6
	}
	zh = 65534
	if base.B2i32(al&zh == zh)|base.B2i32(uint32(al) < 57344)|base.B2i32(uint32(al-64976) < 32) != 0 {
		goto a5
	}
	if uint32(al) < 1114112 {
		goto a6
	}
a5:
	m.StepsLeft = b - 1
	Fn8921(m, aD, al)
	a = m.M
	b = m.StepsLeft
ph:
	m.G0 = b3 + 16
pi:
	nZ = 1
ck:
	zl = nZ + eK
	zm = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	n0 = int32(*(*int16)(unsafe.Add(a, uint32(eJ)+4)))
	if n0 < 0 {
		goto pj
	}
	zn = n0 >> 5
pk:
	if zl < zn {
		y9 = zm
		nW = n0
		eK = zl
		goto pa
	}
	goto o7
pg:
	aq = cE + zg<<10 - 56613888
	IS = m.G0
	b4 = IS - 16
	m.G0 = b4
	if aq < 32 {
		goto a7
	}
	if uint32(aq) < 127 {
		goto a8
	}
	if uint32(aq) < 160 {
		goto a7
	}
	if uint32(aq) < 55296 {
		goto a8
	}
	zj = 65534
	if base.B2i32(aq&zj == zj)|base.B2i32(uint32(aq) < 57344)|base.B2i32(uint32(aq-64976) < 32) != 0 {
		goto a7
	}
	if uint32(aq) < 1114112 {
		goto a8
	}
a7:
	m.StepsLeft = b - 1
	Fn8921(m, aD, aq)
	a = m.M
	b = m.StepsLeft
pl:
	m.G0 = b4 + 16
	if 65535 < uint32(aq) {
		nZ = 2
		goto ck
	}
	goto pi
pb:
	nX = y9
	goto pc
pd:
	nY = e + 42
	goto pe
pf:
	zc = eK + 1
	if nX == zc {
		al = cE
		goto M
	}
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(nY+zc<<1))))
	if zd&64512 != 56320 {
		al = cE
		goto M
	}
	au = cE<<10 + zd - 56613888
	IA = m.G0
	b2 = IA - 16
	m.G0 = b2
	if au < 32 {
		goto a9
	}
	if uint32(au) < 127 {
		goto ba
	}
	if uint32(au) < 160 {
		goto a9
	}
	if uint32(au) < 55296 {
		goto ba
	}
	ze = 65534
	if base.B2i32(au&ze == ze)|base.B2i32(uint32(au) < 57344)|base.B2i32(uint32(au-64976) < 32) != 0 {
		goto a9
	}
	if uint32(au) < 1114112 {
		goto ba
	}
a9:
	m.StepsLeft = b - 1
	Fn8921(m, aD, au)
	a = m.M
	b = m.StepsLeft
pm:
	m.G0 = b2 + 16
	nZ = 2
	goto ck
ba:
	switch au - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto pn
	default:
	}
	if uint32(au) <= 255 {
		goto po
	}
	if 27 < uint32(au-8206) {
		goto pp
	}
	if uint32(au-8208) < 24 {
		goto am
	}
pq:
	IE = 92
	*(*uint16)(unsafe.Add(a, uint32(b2)+10)) = uint16(IE)
	m.StepsLeft = b - 1
	IF = Fn8749(m, aD, b2+10, 0, 1)
	a = m.M
	b = m.StepsLeft
am:
	*(*uint16)(unsafe.Add(a, uint32(b2)+12)) = uint16(au)
	zf = 1
pr:
	m.StepsLeft = b - 1
	II = Fn8749(m, aD, b2+12, 0, zf)
	a = m.M
	b = m.StepsLeft
	goto pm
ps:
	IG = au&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b2)+14)) = uint16(IG)
	IH = int32(uint32(au)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b2)+12)) = uint16(IH)
	zf = 2
	goto pr
pn:
	IB = 92
	*(*uint16)(unsafe.Add(a, uint32(b2)+8)) = uint16(IB)
	m.StepsLeft = b - 1
	IC = Fn8749(m, aD, b2+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto am
pp:
	if 65535 < uint32(au) {
		goto ps
	}
	goto am
po:
	ID = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[32]))))
	if ID&4 != 0 {
		goto pq
	}
	goto am
a6:
	switch al - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto pt
	default:
	}
	if uint32(al) <= 255 {
		goto pu
	}
	if 27 < uint32(al-8206) {
		goto pv
	}
	if uint32(al-8208) < 24 {
		goto an
	}
pw:
	IN = 92
	*(*uint16)(unsafe.Add(a, uint32(b3)+10)) = uint16(IN)
	m.StepsLeft = b - 1
	IO = Fn8749(m, aD, b3+10, 0, 1)
	a = m.M
	b = m.StepsLeft
an:
	*(*uint16)(unsafe.Add(a, uint32(b3)+12)) = uint16(al)
	zi = 1
px:
	m.StepsLeft = b - 1
	IR = Fn8749(m, aD, b3+12, 0, zi)
	a = m.M
	b = m.StepsLeft
	goto ph
py:
	IP = al&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b3)+14)) = uint16(IP)
	IQ = int32(uint32(al)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b3)+12)) = uint16(IQ)
	zi = 2
	goto px
pt:
	IK = 92
	*(*uint16)(unsafe.Add(a, uint32(b3)+8)) = uint16(IK)
	m.StepsLeft = b - 1
	IL = Fn8749(m, aD, b3+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto an
pv:
	if 65535 < uint32(al) {
		goto py
	}
	goto an
pu:
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[32]))))
	if IM&4 != 0 {
		goto pw
	}
	goto an
a8:
	switch aq - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto pz
	default:
	}
	if uint32(aq) <= 255 {
		goto pA
	}
	if 27 < uint32(aq-8206) {
		goto pB
	}
	if uint32(aq-8208) < 24 {
		goto ao
	}
pC:
	IW = 92
	*(*uint16)(unsafe.Add(a, uint32(b4)+10)) = uint16(IW)
	m.StepsLeft = b - 1
	IX = Fn8749(m, aD, b4+10, 0, 1)
	a = m.M
	b = m.StepsLeft
ao:
	*(*uint16)(unsafe.Add(a, uint32(b4)+12)) = uint16(aq)
	zk = 1
pD:
	m.StepsLeft = b - 1
	I0 = Fn8749(m, aD, b4+12, 0, zk)
	a = m.M
	b = m.StepsLeft
	goto pl
pE:
	IY = aq&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b4)+14)) = uint16(IY)
	IZ = int32(uint32(aq)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b4)+12)) = uint16(IZ)
	zk = 2
	goto pD
pz:
	IT = 92
	*(*uint16)(unsafe.Add(a, uint32(b4)+8)) = uint16(IT)
	m.StepsLeft = b - 1
	IU = Fn8749(m, aD, b4+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto ao
pB:
	if 65535 < uint32(aq) {
		goto pE
	}
	goto ao
pA:
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[32]))))
	if IV&4 != 0 {
		goto pC
	}
	goto ao
pj:
	zn = zm
	goto pk
n2:
	zr = 0
	Ja = m.G0
	eL = Ja - 16
	m.G0 = eL
	if zr < d {
		goto pF
	}
	iL = zr
pG:
	if 1114111 <= iL {
		goto pH
	}
	d2 = iL
pI:
	zs = 0
	if zs < d {
		goto pJ
	}
	n1 = zs
pK:
	if 1114111 <= n1 {
		goto pL
	}
	iM = n1
pM:
	if uint32(iL) < uint32(iM) {
		goto pN
	}
	if d2 != iM {
		goto ap
	}
	m.StepsLeft = b - 1
	Jm = Fn8669(m, c, d2)
	a = m.M
	b = m.StepsLeft
ap:
	m.G0 = eL + 16
	iP = e + 100
	Jn = m.G0
	b5 = Jn - 16
	m.G0 = b5
	if d < 32 {
		goto bb
	}
	if uint32(d) < 127 {
		goto bc
	}
	if uint32(d) < 160 {
		goto bb
	}
	if uint32(d) < 55296 {
		goto bc
	}
	zD = 65534
	if base.B2i32(d&zD == zD)|base.B2i32(uint32(d) < 57344)|base.B2i32(uint32(d-64976) < 32) != 0 {
		goto bb
	}
	if uint32(d) < 1114112 {
		goto bc
	}
bb:
	m.StepsLeft = b - 1
	Fn8921(m, iP, d)
	a = m.M
	b = m.StepsLeft
pO:
	m.G0 = b5 + 16
	goto n3
pF:
	iL = d
	goto pG
pH:
	d2 = 1114111
	goto pI
pJ:
	n1 = d
	goto pK
pL:
	iM = 1114111
	goto pM
pN:
	zt = 1
	iN = iM + zt
	iO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iO&zt == 0 {
		goto aq
	}
	if iO != 1 {
		goto pP
	}
	zv = -2
pQ:
	Jc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Jd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Jc|Jd != 0 {
		goto aq
	}
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if Je&1 != 0 {
		goto aq
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zw = Jf + iO<<2
	if d2 == zv {
		goto pR
	}
	*(*int32)(unsafe.Add(a, uint32(zw-4))) = d2
	zx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d <= 1114110 {
		goto pS
	}
	m.StepsLeft = b - 1
	Jk = Fn8667(m, c, zx+1)
	a = m.M
	b = m.StepsLeft
	if Jk == 0 {
		goto N
	}
	zC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = zC + 1
	Jl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Jl+zC<<2))) = 1114112
N:
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n2 == 0 {
		goto ap
	}
	if n2 != 25542640 {
		goto pT
	}
pU:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = d2
	m.StepsLeft = b - 1
	Fn8668(m, c, eL+4, 2)
	a = m.M
	b = m.StepsLeft
	goto ap
pP:
	Jb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zu = *(*int32)(unsafe.Add(a, uint32(Jb+iO<<2-8)))
	if d2 < zu {
		goto aq
	}
	zv = zu
	goto pQ
pR:
	*(*int32)(unsafe.Add(a, uint32(zw-8))) = iN
	if iN != 1114112 {
		goto N
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Jg - 1
	goto N
pS:
	m.StepsLeft = b - 1
	Jh = Fn8667(m, c, zx+2)
	a = m.M
	b = m.StepsLeft
	if Jh == 0 {
		goto N
	}
	zy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = zy + zz
	Ji = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zA = 2
	*(*int32)(unsafe.Add(a, uint32(Ji+zy<<(uint(zA)%32)))) = iN
	zB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = zB + zz
	Jj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Jj+zB<<(uint(zA)%32)))) = 1114112
	goto N
pT:
	m.StepsLeft = b - 1
	Fn1062(m, n2)
	a = m.M
	b = m.StepsLeft
	goto pU
bc:
	switch d - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto pV
	default:
	}
	if uint32(d) <= 255 {
		goto pW
	}
	if 27 < uint32(d-8206) {
		goto pX
	}
	if uint32(d-8208) < 24 {
		goto ar
	}
pY:
	Jr = 92
	*(*uint16)(unsafe.Add(a, uint32(b5)+10)) = uint16(Jr)
	m.StepsLeft = b - 1
	Js = Fn8749(m, iP, b5+10, 0, 1)
	a = m.M
	b = m.StepsLeft
ar:
	*(*uint16)(unsafe.Add(a, uint32(b5)+12)) = uint16(d)
	zE = 1
pZ:
	m.StepsLeft = b - 1
	Jv = Fn8749(m, iP, b5+12, 0, zE)
	a = m.M
	b = m.StepsLeft
	goto pO
p0:
	Jt = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b5)+14)) = uint16(Jt)
	Ju = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b5)+12)) = uint16(Ju)
	zE = 2
	goto pZ
pV:
	Jo = 92
	*(*uint16)(unsafe.Add(a, uint32(b5)+8)) = uint16(Jo)
	m.StepsLeft = b - 1
	Jp = Fn8749(m, iP, b5+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto ar
pX:
	if 65535 < uint32(d) {
		goto p0
	}
	goto ar
pW:
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	if Jq&4 != 0 {
		goto pY
	}
	goto ar
dp:
	if ay&65535 != 45 {
		goto de
	}
	if G <= d {
		goto d
	}
	zI = 0
	JC = m.G0
	eM = JC - 16
	m.G0 = eM
	if zI < d {
		goto p1
	}
	iR = zI
p2:
	if 1114111 <= iR {
		goto p3
	}
	d3 = iR
p4:
	zJ = 0
	if zJ < G {
		goto p5
	}
	n5 = zJ
p6:
	if 1114111 <= n5 {
		goto p7
	}
	iS = n5
p8:
	if uint32(iR) < uint32(iS) {
		goto p9
	}
	if d3 != iS {
		goto as
	}
	m.StepsLeft = b - 1
	JO = Fn8669(m, c, d3)
	a = m.M
	b = m.StepsLeft
as:
	m.G0 = eM + 16
	cF = e + 100
	JP = m.G0
	b6 = JP - 16
	m.G0 = b6
	if d < 32 {
		goto bd
	}
	if uint32(d) < 127 {
		goto be
	}
	if uint32(d) < 160 {
		goto bd
	}
	if uint32(d) < 55296 {
		goto be
	}
	zU = 65534
	if base.B2i32(d&zU == zU)|base.B2i32(uint32(d) < 57344)|base.B2i32(uint32(d-64976) < 32) != 0 {
		goto bd
	}
	if uint32(d) < 1114112 {
		goto be
	}
bd:
	m.StepsLeft = b - 1
	Fn8921(m, cF, d)
	a = m.M
	b = m.StepsLeft
qa:
	m.G0 = b6 + 16
	JY = 45
	*(*uint16)(unsafe.Add(a, uint32(e)+292)) = uint16(JY)
	m.StepsLeft = b - 1
	JZ = Fn8749(m, cF, e+292, 0, 1)
	a = m.M
	b = m.StepsLeft
	J0 = m.G0
	b7 = J0 - 16
	m.G0 = b7
	if G < 32 {
		goto bf
	}
	if uint32(G) < 127 {
		goto bg
	}
	if uint32(G) < 160 {
		goto bf
	}
	if uint32(G) < 55296 {
		goto bg
	}
	zW = 65534
	if base.B2i32(G&zW == zW)|base.B2i32(uint32(G) < 57344)|base.B2i32(uint32(G-64976) < 32) != 0 {
		goto bf
	}
	if uint32(G) < 1114112 {
		goto bg
	}
bf:
	m.StepsLeft = b - 1
	Fn8921(m, cF, G)
	a = m.M
	b = m.StepsLeft
qb:
	m.G0 = b7 + 16
	zY = 0
	zZ = dC
	goto bp
p1:
	iR = d
	goto p2
p3:
	d3 = 1114111
	goto p4
p5:
	n5 = G
	goto p6
p7:
	iS = 1114111
	goto p8
p9:
	zK = 1
	iT = iS + zK
	iU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iU&zK == 0 {
		goto at
	}
	if iU != 1 {
		goto qc
	}
	zM = -2
qd:
	JE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	JF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if JE|JF != 0 {
		goto at
	}
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if JG&1 != 0 {
		goto at
	}
	JH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zN = JH + iU<<2
	if d3 == zM {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(zN-4))) = d3
	zO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G <= 1114110 {
		goto qf
	}
	m.StepsLeft = b - 1
	JM = Fn8667(m, c, zO+1)
	a = m.M
	b = m.StepsLeft
	if JM == 0 {
		goto O
	}
	zT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = zT + 1
	JN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(JN+zT<<2))) = 1114112
O:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n6 == 0 {
		goto as
	}
	if n6 != 25542640 {
		goto qg
	}
qh:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = d3
	m.StepsLeft = b - 1
	Fn8668(m, c, eM+4, 2)
	a = m.M
	b = m.StepsLeft
	goto as
qc:
	JD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zL = *(*int32)(unsafe.Add(a, uint32(JD+iU<<2-8)))
	if d3 < zL {
		goto at
	}
	zM = zL
	goto qd
qe:
	*(*int32)(unsafe.Add(a, uint32(zN-8))) = iT
	if iT != 1114112 {
		goto O
	}
	JI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = JI - 1
	goto O
qf:
	m.StepsLeft = b - 1
	JJ = Fn8667(m, c, zO+2)
	a = m.M
	b = m.StepsLeft
	if JJ == 0 {
		goto O
	}
	zP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = zP + zQ
	JK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zR = 2
	*(*int32)(unsafe.Add(a, uint32(JK+zP<<(uint(zR)%32)))) = iT
	zS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = zS + zQ
	JL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(JL+zS<<(uint(zR)%32)))) = 1114112
	goto O
qg:
	m.StepsLeft = b - 1
	Fn1062(m, n6)
	a = m.M
	b = m.StepsLeft
	goto qh
be:
	switch d - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto qi
	default:
	}
	if uint32(d) <= 255 {
		goto qj
	}
	if 27 < uint32(d-8206) {
		goto qk
	}
	if uint32(d-8208) < 24 {
		goto au
	}
ql:
	JT = 92
	*(*uint16)(unsafe.Add(a, uint32(b6)+10)) = uint16(JT)
	m.StepsLeft = b - 1
	JU = Fn8749(m, cF, b6+10, 0, 1)
	a = m.M
	b = m.StepsLeft
au:
	*(*uint16)(unsafe.Add(a, uint32(b6)+12)) = uint16(d)
	zV = 1
qm:
	m.StepsLeft = b - 1
	JX = Fn8749(m, cF, b6+12, 0, zV)
	a = m.M
	b = m.StepsLeft
	goto qa
qn:
	JV = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b6)+14)) = uint16(JV)
	JW = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b6)+12)) = uint16(JW)
	zV = 2
	goto qm
qi:
	JQ = 92
	*(*uint16)(unsafe.Add(a, uint32(b6)+8)) = uint16(JQ)
	m.StepsLeft = b - 1
	JR = Fn8749(m, cF, b6+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto au
qk:
	if 65535 < uint32(d) {
		goto qn
	}
	goto au
qj:
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	if JS&4 != 0 {
		goto ql
	}
	goto au
bg:
	switch G - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto qo
	default:
	}
	if uint32(G) <= 255 {
		goto qp
	}
	if 27 < uint32(G-8206) {
		goto qq
	}
	if uint32(G-8208) < 24 {
		goto av
	}
qr:
	J4 = 92
	*(*uint16)(unsafe.Add(a, uint32(b7)+10)) = uint16(J4)
	m.StepsLeft = b - 1
	J5 = Fn8749(m, cF, b7+10, 0, 1)
	a = m.M
	b = m.StepsLeft
av:
	*(*uint16)(unsafe.Add(a, uint32(b7)+12)) = uint16(G)
	zX = 1
qs:
	m.StepsLeft = b - 1
	J8 = Fn8749(m, cF, b7+12, 0, zX)
	a = m.M
	b = m.StepsLeft
	goto qb
qt:
	J6 = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b7)+14)) = uint16(J6)
	J7 = int32(uint32(G)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b7)+12)) = uint16(J7)
	zX = 2
	goto qs
qo:
	J1 = 92
	*(*uint16)(unsafe.Add(a, uint32(b7)+8)) = uint16(J1)
	m.StepsLeft = b - 1
	J2 = Fn8749(m, cF, b7+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto av
qq:
	if 65535 < uint32(G) {
		goto qt
	}
	goto av
qp:
	J3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[32]))))
	if J3&4 != 0 {
		goto qr
	}
	goto av
df:
	iV = d
	goto dg
dh:
	d4 = 1114111
	goto di
dj:
	n7 = d
	goto dk
dl:
	iW = 1114111
	goto dm
dn:
	z2 = 1
	iX = iW + z2
	iY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iY&z2 == 0 {
		goto aw
	}
	if iY != 1 {
		goto qu
	}
	z4 = -2
qv:
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Kc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Kb|Kc != 0 {
		goto aw
	}
	Kd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if Kd&1 != 0 {
		goto aw
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z5 = Ke + iY<<2
	if d4 == z4 {
		goto qw
	}
	*(*int32)(unsafe.Add(a, uint32(z5-4))) = d4
	z6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d <= 1114110 {
		goto qx
	}
	m.StepsLeft = b - 1
	Kj = Fn8667(m, c, z6+1)
	a = m.M
	b = m.StepsLeft
	if Kj == 0 {
		goto P
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Ab + 1
	Kk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Kk+Ab<<2))) = 1114112
P:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n8 == 0 {
		goto U
	}
	if n8 != 25542640 {
		goto qy
	}
qz:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto U
aw:
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = d4
	m.StepsLeft = b - 1
	Fn8668(m, c, eN+4, 2)
	a = m.M
	b = m.StepsLeft
	goto U
qu:
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z3 = *(*int32)(unsafe.Add(a, uint32(Ka+iY<<2-8)))
	if d4 < z3 {
		goto aw
	}
	z4 = z3
	goto qv
qw:
	*(*int32)(unsafe.Add(a, uint32(z5-8))) = iX
	if iX != 1114112 {
		goto P
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Kf - 1
	goto P
qx:
	m.StepsLeft = b - 1
	Kg = Fn8667(m, c, z6+2)
	a = m.M
	b = m.StepsLeft
	if Kg == 0 {
		goto P
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z7 + z8
	Kh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z9 = 2
	*(*int32)(unsafe.Add(a, uint32(Kh+z7<<(uint(z9)%32)))) = iX
	Aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Aa + z8
	Ki = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Ki+Aa<<(uint(z9)%32)))) = 1114112
	goto P
qy:
	m.StepsLeft = b - 1
	Fn1062(m, n8)
	a = m.M
	b = m.StepsLeft
	goto qz
aF:
	switch d - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto qA
	default:
	}
	if uint32(d) <= 255 {
		goto qB
	}
	if 27 < uint32(d-8206) {
		goto qC
	}
	if uint32(d-8208) < 24 {
		goto ax
	}
qD:
	Kq = 92
	*(*uint16)(unsafe.Add(a, uint32(b8)+10)) = uint16(Kq)
	m.StepsLeft = b - 1
	Kr = Fn8749(m, iZ, b8+10, 0, 1)
	a = m.M
	b = m.StepsLeft
ax:
	*(*uint16)(unsafe.Add(a, uint32(b8)+12)) = uint16(d)
	Ad = 1
qE:
	m.StepsLeft = b - 1
	Ku = Fn8749(m, iZ, b8+12, 0, Ad)
	a = m.M
	b = m.StepsLeft
	goto do
qF:
	Ks = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b8)+14)) = uint16(Ks)
	Kt = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b8)+12)) = uint16(Kt)
	Ad = 2
	goto qE
qA:
	Kn = 92
	*(*uint16)(unsafe.Add(a, uint32(b8)+8)) = uint16(Kn)
	m.StepsLeft = b - 1
	Ko = Fn8749(m, iZ, b8+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto ax
qC:
	if 65535 < uint32(d) {
		goto qF
	}
	goto ax
qB:
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	if Kp&4 != 0 {
		goto qD
	}
	goto ax
qG:
	if oc&6 != 0 {
		goto qH
	}
qI:
	if Ak == 0 {
		goto Q
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(L)+24))
	KR = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if KQ|KR != 0 {
		goto ay
	}
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+20)))
	if KS&1 != 0 {
		goto ay
	}
	om = *(*int32)(unsafe.Add(a, uint32(L)+8))
	KT = *(*int32)(unsafe.Add(a, uint32(om)))
	if KT == 0 {
		goto qJ
	}
	KW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	KX = Fn8667(m, L, KW+1)
	a = m.M
	b = m.StepsLeft
	if KX == 0 {
		goto ay
	}
	KY = *(*int32)(unsafe.Add(a, uint32(L)+16))
	AE = KY << 2
	if AE != 0 {
		goto qK
	}
qL:
	KZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(KZ))) = 0
	K0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = K0 + 1
qM:
	on = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if on == 0 {
		goto ay
	}
	if on != 25542640 {
		goto qN
	}
qO:
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = 0
ay:
	K1 = *(*int32)(unsafe.Add(a, uint32(L)+24))
	K2 = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if K1|K2 != 0 {
		goto Q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if d5 == 0 {
		goto Q
	}
	oo = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if oo == 0 {
		goto Q
	}
	if oo <= 0 {
		goto cl
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	if K3 == 0 {
		goto cl
	}
	AG = 0
	op = AG
	AH = AG
	AI = oo
qP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	AJ = *(*int32)(unsafe.Add(a, uint32(K4+op)))
	if AJ != 0 {
		goto qQ
	}
	oq = AI
qR:
	AK = AH + 1
	if AK < oq {
		op = op + 4
		AH = AK
		AI = oq
		goto qP
	}
cl:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = AL
	or = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if or == AL {
		goto Q
	}
	if or != 25542640 {
		goto qS
	}
qT:
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = 0
Q:
	if Ai != 0 {
		goto c7
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(dE)+108))
	os = int32(*(*int16)(unsafe.Add(a, uint32(dE)+104)))
	if os < 0 {
		goto qU
	}
	eQ = os >> 5
qV:
	if eQ == 0 {
		goto aC
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(dE)+116))
	if os&2 != 0 {
		goto qW
	}
	AM = K8
qX:
	AN = 0
	if AN < eQ {
		goto qY
	}
	AO = AN
qZ:
	m.StepsLeft = b - 1
	K9 = Fn8749(m, ob, AM, eQ>>31&eQ, AO)
	a = m.M
	b = m.StepsLeft
	goto aC
z:
	goto qG
bl:
	if 255 < uint32(i4) {
		aE = i4
		goto e
	}
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[32]))))
	if KH&4 == 0 {
		goto z
	}
	goto cU
cO:
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	KC = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	og = int32(*(*int16)(unsafe.Add(a, uint32(dF)+4)))
	if og < 0 {
		goto q0
	}
	oh = og >> 5
q1:
	if uint32(oh) <= uint32(i1) {
		goto z
	}
	KD = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	if og&2 != 0 {
		goto q2
	}
	oi = KD
q3:
	Al = oi + i1<<1
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(Al))))
	if cG&63488 != 55296 {
		i4 = cG
		goto bl
	}
	if cG&1024 == 0 {
		goto q4
	}
	if i1 <= 0 {
		aE = cG
		goto e
	}
	Ao = int32(*(*uint16)(unsafe.Add(a, uint32(Al-2))))
	if Ao&64512 != 55296 {
		aE = cG
		goto e
	}
	aE = cG + Ao<<10 - 56613888
	goto e
q0:
	oh = KC
	goto q1
q2:
	oi = dF + 6
	goto q3
q4:
	Am = i1 + 1
	if Am == oh {
		aE = cG
		goto e
	}
	An = int32(*(*uint16)(unsafe.Add(a, uint32(oi+Am<<1))))
	if An&64512 != 56320 {
		aE = cG
		goto e
	}
	aE = cG<<10 + An - 56613888
	goto e
cP:
	i3 = KF
	goto cQ
cR:
	ok = i2 + 6
	goto cS
cT:
	Aq = ga + 1
	if Aq == i3 {
		aE = cH
		goto e
	}
	Ar = int32(*(*uint16)(unsafe.Add(a, uint32(ok+Aq<<1))))
	if Ar&64512 != 56320 {
		aE = cH
		goto e
	}
	aE = cH<<10 + Ar - 56613888
	goto e
cV:
	KI = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	At = KI + 1
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = At
	KJ = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	Au = int32(*(*int16)(unsafe.Add(a, uint32(dF)+4)))
	if Au < 0 {
		goto q5
	}
	Av = Au >> 5
q6:
	if At != Av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = 0
	goto T
q5:
	Av = KJ
	goto q6
cW:
	ol = KL
	goto cX
qH:
	AA = 1
	AB = L + oe>>(uint(AA)%32)
	if oe&AA != 0 {
		goto q7
	}
	AC = of
q8:
	m.StepsLeft = b - 1
	KP = m.T0[AC].(func(*base.Module, int32, int32) int32)(m, AB, oc)
	a = m.M
	b = m.StepsLeft
	goto qI
q7:
	KN = *(*int32)(unsafe.Add(a, uint32(AB)))
	KO = *(*int32)(unsafe.Add(a, uint32(KN+of)))
	AC = KO
	goto q8
qJ:
	KU = *(*int32)(unsafe.Add(a, uint32(L)+16))
	AD = KU<<2 - 4
	if AD != 0 {
		goto q9
	}
ra:
	KV = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = KV - 1
	goto qM
q9:
	base.MemoryCopy(m, om, om+4, AD)
	goto ra
qK:
	AF = *(*int32)(unsafe.Add(a, uint32(L)+8))
	base.MemoryCopy(m, AF+4, AF, AE)
	goto qL
qN:
	m.StepsLeft = b - 1
	Fn1062(m, on)
	a = m.M
	b = m.StepsLeft
	goto qO
qQ:
	K5 = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	m.StepsLeft = b - 1
	m.T0[K5].(func(*base.Module, int32))(m, AJ)
	a = m.M
	b = m.StepsLeft
	K6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	oq = K6
	goto qR
qS:
	m.StepsLeft = b - 1
	Fn1062(m, or)
	a = m.M
	b = m.StepsLeft
	goto qT
qU:
	eQ = K7
	goto qV
qW:
	AM = dE + 106
	goto qX
qY:
	AO = eQ
	goto qZ
c9:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	m.StepsLeft = b - 1
	Lh = Fn8695(m, ar, dD)
	a = m.M
	b = m.StepsLeft
	goto bn
da:
	d6 = 2
	d7 = 0
	La = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	Lb = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if La|Lb != 0 {
		goto rb
	}
	d8 = 1
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+20)))
	if Lc&d8 != 0 {
		aW = ar
		aX = aL
		aY = ca
		aZ = aM
		a0 = aN
		a1 = d7
		a2 = aO
		a3 = d6
		a4 = aP
		a5 = cb
		a6 = aQ
		a7 = aR
		a8 = d8
		a9 = cc
		ba = aS
		bb = aT
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = aU
		goto h
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	Le = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	m.StepsLeft = b - 1
	Fn8696(m, ar, Ld, Le, 2)
	a = m.M
	b = m.StepsLeft
	ot = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	if ot == 0 {
		aW = ar
		aX = aL
		aY = ca
		aZ = aM
		a0 = aN
		a1 = d7
		a2 = aO
		a3 = d6
		a4 = aP
		a5 = cb
		a6 = aQ
		a7 = aR
		a8 = d8
		a9 = cc
		ba = aS
		bb = aT
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = aU
		goto h
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(ot)+4))
	if Lf == 0 {
		aW = ar
		aX = aL
		aY = ca
		aZ = aM
		a0 = aN
		a1 = d7
		a2 = aO
		a3 = d6
		a4 = aP
		a5 = cb
		a6 = aQ
		a7 = aR
		a8 = d8
		a9 = cc
		ba = aS
		bb = aT
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = aU
		goto h
	}
	ou = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	if ou == 0 {
		aW = ar
		aX = aL
		aY = ca
		aZ = aM
		a0 = aN
		a1 = d7
		a2 = aO
		a3 = d6
		a4 = aP
		a5 = cb
		a6 = aQ
		a7 = aR
		a8 = d8
		a9 = cc
		ba = aS
		bb = aT
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = aU
		goto h
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(ou)+4))
	if Lg == 0 {
		aW = ar
		aX = aL
		aY = ca
		aZ = aM
		a0 = aN
		a1 = d7
		a2 = aO
		a3 = d6
		a4 = aP
		a5 = cb
		a6 = aQ
		a7 = aR
		a8 = d8
		a9 = cc
		ba = aS
		bb = aT
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = aU
		goto h
	}
	m.StepsLeft = b - 1
	Fn8935(m, ot, ou)
	a = m.M
	b = m.StepsLeft
	aW = ar
	aX = aL
	aY = ca
	aZ = aM
	a0 = aN
	a1 = d7
	a2 = aO
	a3 = d6
	a4 = aP
	a5 = cb
	a6 = aQ
	a7 = aR
	a8 = d8
	a9 = cc
	ba = aS
	bb = aT
	bc = cd
	bd = ce
	be = cf
	bf = cg
	bg = aU
	goto h
rb:
	aW = ar
	aX = aL
	aY = ca
	aZ = aM
	a0 = aN
	a1 = d7
	a2 = aO
	a3 = d6
	a4 = aP
	a5 = cb
	a6 = aQ
	a7 = aR
	a8 = 1
	a9 = cc
	ba = aS
	bb = aT
	bc = cd
	bd = ce
	be = cf
	bf = cg
	bg = aU
	goto h
}
func Fn9639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, uC, c, gL, uD, gM, gN, uE, gO, gP, de, uF, gQ, df, uG, gR int32
	var aw, gS, uH, bc, gT, dg, bd, gU, dh, gV, b2, gW, gX, be, gY, di int32
	var dj, dk, gZ, dl, g0, g1, b3, g2, g3, g4, uI, Y, dm, g5, g6, g7 int32
	var dn, g8, g9, uJ, do, ha, uK, dp, hb, uL, hc, aF, hd, uM, dq, he int32
	var b4, uN, uO, uP, Z, dr, hf, hg, ds, hh, hi, uQ, dt, hj, uR, du int32
	var hk, uS, hl, hm, dv, uT, uU, uV, hn, uW, ho, uX, hp, uY, hq, bf int32
	var uZ, u0, hr, u1, hs, u2, ht, u3, hu, bg, u4, u5, hv, u6, hw, u7 int32
	var hx, u8, hy, bh, u9, va, hz, vb, hA, vc, hB, vd, hC, bi, ve, vf int32
	var hD, vg, hE, vh, hF, vi, hG, hH, bj, vj, vk, hI, vl, hJ, vm, hK int32
	var vn, hL, bk, vo, vp, hM, vq, hN, vr, hO, vs, hP, bl, vt, vu, hQ int32
	var vv, hR, vw, hS, vx, hT, bm, vy, vz, hU, vA, hV, vB, hW, vC, hX int32
	var aG, vD, vE, hY, vF, hZ, vG, h0, vH, h1, w, vI, vJ, h2, vK, h3 int32
	var vL, h4, vM, h5, L, h6, N, aH, h7, k, vN, vO, h8, vP, vQ, vR int32
	var vS, vT, vU, dw, vV, vW, h9, vX, ia, ib, vY, vZ, v0, v1, v2, v3 int32
	var ic, v4, id, v5, v6, v7, v8, v9, ie, ig, ih, dx, dy, ii, ij, wa int32
	var ik, wb, il, im, in, wc, wd, we, C, wf, wg, io, wh, ip, wi, iq int32
	var dz, ir, is, wj, wk, wl, wm, wn, wo, it, wp, iu, wq, iv, wr, iw int32
	var ix, dA, aI, O, iy, p, iz, bn, iA, aJ, bo, b5, ws, aK, wt, wu int32
	var iB, wv, ww, iC, wx, wy, iD, wz, wA, iE, wB, wC, iF, wD, wE, iG int32
	var iH, aL, s, iI, wF, iJ, wG, wH, dB, wI, iK, iL, ax, iM, wJ, bp int32
	var iN, dC, bq, iO, dD, iP, b6, iQ, iR, br, iS, dE, dF, dG, iT, dH int32
	var iU, iV, b7, iW, iX, iY, wK, aa, dI, iZ, i0, i1, dJ, i2, i3, wL int32
	var dK, i4, wM, dL, i5, wN, i6, aM, i7, ab, dM, i8, i9, dN, ja, jb int32
	var wO, dO, jc, wP, dP, jd, wQ, je, b8, wR, b9, ac, wS, jf, jg, dQ int32
	var jh, wT, wU, ca, cb, dR, ji, cc, wV, jj, jk, bs, wW, jl, cd, wX int32
	var wY, jm, wZ, jn, w0, jo, ce, D, E, jp, dS, g, bt, aN, dT, P int32
	var w1, dU, bu, jq, w2, jr, w3, w4, dV, w5, w6, w7, w8, w9, js, jt int32
	var xa, xb, xc, xd, ju, xe, xf, xg, xh, jv, xi, xj, xk, xl, xm, xn int32
	var dW, xo, xp, jw, xq, jx, jy, xr, xs, xt, xu, xv, xw, jz, xx, jA int32
	var xy, xz, xA, xB, xC, jB, jC, jD, dX, dY, jE, jF, xD, jG, xE, jH int32
	var jI, jJ, ay, cf, xF, xG, jK, xH, jL, xI, jM, xJ, xK, xL, jN, xM int32
	var jO, xN, jP, xO, xP, xQ, jQ, xR, jR, xS, jS, xT, xU, xV, jT, xW int32
	var jU, xX, jV, xY, xZ, x0, jW, x1, jX, x2, jY, x3, x4, x5, jZ, x6 int32
	var j0, x7, j1, x8, x9, ya, j2, yb, j3, yc, j4, yd, ye, yf, j5, yg int32
	var j6, yh, j7, yi, yj, yk, j8, yl, j9, ym, ka, yn, yo, yp, kb, yq int32
	var kc, yr, kd, ys, yt, yu, ke, yv, kf, yw, kg, yx, yy, yz, kh, yA int32
	var ki, yB, kj, yC, yD, yE, kk, kl, dZ, d0, z, yF, d1, F, bv, aO int32
	var d2, Q, yG, d3, bw, km, yH, kn, yI, yJ, d4, yK, yL, yM, yN, yO int32
	var ko, kp, yP, yQ, yR, yS, kq, yT, yU, yV, an, bx, G, d5, R, yW int32
	var kr, ks, yX, S, d6, by, kt, yY, ku, yZ, y0, d7, y1, y2, y3, y4 int32
	var y5, kv, kw, y6, y7, y8, y9, kx, za, zb, o, bz, aP, d8, T, zc int32
	var d9, bA, ky, zd, kz, ze, zf, ea, zg, zh, zi, zj, zk, kA, kB, zl int32
	var zm, zn, zo, kC, zp, zq, eb, U, zr, kD, kE, zs, V, ec, bB, kF int32
	var zt, kG, zu, zv, ed, zw, zx, zy, zz, zA, kH, kI, zB, zC, zD, zE int32
	var kJ, zF, zG, zH, ee, bC, zI, t, zJ, kK, zK, zL, zM, kL, kM, cg int32
	var zN, kN, ef, kO, ch, kP, zO, zP, zQ, zR, zS, kQ, kR, ci, zT, kS int32
	var eg, kT, cj, kU, kV, zU, zV, eh, zW, zX, kW, ei, zY, kX, kY, kZ int32
	var az, zZ, z0, k0, d, z1, z2, z3, k1, z4, z5, z6, z7, z8, z9, ej int32
	var Aa, Ab, k2, Ac, k3, k4, Ad, Ae, Af, Ag, Ah, Ai, k5, Aj, k6, Ak int32
	var Al, Am, An, Ao, k7, k8, k9, ek, el, la, lb, Ap, lc, Aq, ld, le int32
	var lf, Ar, ao, lg, As, aQ, em, ck, aR, en, eo, ep, At, Au, lh, li int32
	var eq, er, es, Av, Aw, lj, lk, et, eu, ll, Ax, Ay, Az, AA, AB, lm int32
	var AC, AD, ln, AE, AF, AG, AH, AI, AJ, ev, AK, AL, lo, AM, lp, lq int32
	var AN, AO, AP, AQ, AR, AS, lr, AT, ls, AU, AV, AW, AX, AY, lt, lu int32
	var lv, ew, ex, lw, lx, AZ, ly, A0, lz, lA, lB, A1, A2, lC, A3, lD int32
	var A4, lE, ey, ez, A5, lF, A6, lG, A7, lH, A8, lI, A9, lJ, H, I int32
	var W, eA, Ba, h, lK, cl, lL, Bb, Bc, Bd, lM, eB, Be, Bf, X, lN int32
	var lO, Bg, lP, lQ, Bh, Bi, lR, eC, lS, lT, lU, eD, lV, lW, Bj, eE int32
	var lX, Bk, eF, lY, Bl, lZ, ad, eG, l6, l7, eH, l8, l9, Bm, eI, ma int32
	var Bn, eJ, mb, Bo, mc, md, Bp, Bq, Br, me, eK, q, eL, Bs, u, Bt int32
	var bD, eM, mf, eN, mg, mh, mi, mj, bE, mk, ml, Bu, mm, Bv, Bw, mn int32
	var Bx, By, Bz, eO, BA, mo, BB, BC, mp, BD, mq, BE, mr, eP, ms, mt int32
	var BF, BG, BH, BI, BJ, BK, mu, BL, mv, BM, mw, BN, bF, eQ, mx, eR int32
	var my, mz, eS, r, eT, BO, v, BP, bG, eU, mA, eV, mB, mC, mD, mE int32
	var bH, mF, mG, BQ, mH, BR, BS, mI, BT, BU, BV, eW, BW, mJ, BX, BY int32
	var mK, BZ, mL, B0, mM, eX, mN, mO, B1, B2, B3, B4, B5, B6, mP, B7 int32
	var mQ, B8, mR, B9, bI, eY, mS, eZ, mT, mU, Ca, cm, Cb, bJ, e0, mV int32
	var e1, mW, Cc, e2, mX, Cd, mY, Ce, Cf, Cg, e3, Ch, cn, Ci, Cj, mZ int32
	var Ck, m0, Cl, m1, co, Cm, Cn, m2, Co, m3, Cp, m4, e4, bK, bL, m5 int32
	var x, Cq, Cr, Cs, m6, e5, Ct, m7, Cu, Cv, Cw, Cx, m8, Cy, m9, Cz int32
	var na, e6, e7, nb, CA, nc, CB, nd, CC, ne, CD, nf, CE, ng, e8, nh int32
	var e9, fa, fb, cp, ni, fc, fd, fe, nj, ff, fg, fh, cq, nk, fi, fj int32
	var CF, CG, CH, CI, ae, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS, CT int32
	var CU, CV, CW, CX, CY, CZ, C0, J, aA, nl, nm, nn, no, ap, np, nq int32
	var C1, fk, bM, C2, nr, y, fl, ns, cr, C3, C4, nt, fm, nu, cs, nv int32
	var nw, nx, ny, nz, bN, C5, aq, K, C6, C7, nA, bO, nB, fn, nC, nD int32
	var nE, C8, C9, Da, nF, Db, nG, nH, nI, Dc, Dd, nJ, nK, nL, De, nM int32
	var nN, fo, nO, nP, nQ, Df, nR, nS, nT, Dg, Dh, nU, nV, nW, Di, nX int32
	var nY, fp, nZ, n0, n1, Dj, n2, fq, n3, n4, n5, Dk, fr, n6, n7, n8 int32
	var ct, Dl, Dm, n9, oa, aS, Dn, bP, ar, Do, ob, bQ, oc, fs, od, oe int32
	var of, Dp, Dq, og, oh, Dr, Ds, oi, oj, ok, Dt, ol, om, on, oo, op int32
	var Du, Dv, ft, oq, Dw, or, Dx, os, ot, ou, Dy, Dz, ov, ow, ox, DA int32
	var oy, oz, oA, oB, oC, DB, oD, DC, fu, fv, DD, cu, fw, j, oE, oF int32
	var oG, af, DE, oH, aT, cv, fx, as, oI, fy, cw, oJ, oK, oL, oM, fz int32
	var DF, DG, DH, oN, oO, oP, fA, oQ, A, oR, oS, oT, oU, fB, oV, oW int32
	var oX, oY, fC, oZ, o0, o1, o2, o3, fD, aU, o4, cx, DI, DJ, o5, fE int32
	var o6, bR, at, cy, o7, DK, o8, o9, bS, pa, pb, pc, aB, fF, fG, fH int32
	var cz, pd, DL, pe, DM, DN, DO, cA, pf, pg, ph, ag, bT, pi, DP, cB int32
	var DQ, DR, pj, DS, DT, DU, ah, fI, cC, pk, DV, aV, aW, DW, DX, pl int32
	var DY, pm, DZ, pn, po, fJ, pp, ai, D0, pq, D1, pr, D2, D3, ps, pt int32
	var pu, pv, fK, D4, pw, e, D5, bU, D6, px, py, D7, pz, fL, pA, D8 int32
	var pB, pC, pD, fM, D9, pE, pF, Ea, pG, fN, pH, Eb, pI, pJ, pK, fO int32
	var Ec, pL, pM, Ed, pN, fP, Ee, pO, pP, Ef, pQ, fQ, pR, Eg, pS, pT int32
	var pU, fR, Eh, pV, pW, Ei, pX, fS, pY, Ej, pZ, p0, p1, fT, Ek, p2 int32
	var p3, El, p4, fU, Em, p5, p6, En, p7, fV, Eo, p8, Ep, p9, fW, l int32
	var qa, qb, cD, qc, aj, Eq, fX, Er, qd, cE, qe, Es, fY, Et, cF, Eu int32
	var Ev, cG, fZ, qf, cH, f0, aX, Ew, f1, aY, Ex, qg, qh, qi, Ey, qj int32
	var qk, Ez, cI, EA, ql, EB, EC, ED, qm, EE, qn, EF, qo, EG, EH, qp int32
	var EI, qq, EJ, qr, EK, qs, f2, EL, qt, EM, EN, EO, qu, qv, EP, EQ int32
	var qw, ER, qx, ES, qy, ET, qz, EU, EV, qA, qB, qC, qD, f3, EW, qE int32
	var f, EX, bV, EY, qF, qG, EZ, qH, f4, qI, E0, qJ, qK, qL, f5, E1 int32
	var qM, qN, E2, qO, f6, qP, E3, qQ, qR, qS, f7, E4, qT, qU, E5, qV int32
	var f8, E6, qW, qX, E7, qY, f9, qZ, E8, q0, q1, q2, ga, E9, q3, q4 int32
	var Fa, q5, gb, q6, Fb, q7, q8, q9, gc, Fc, ra, rb, Fd, rc, gd, Fe int32
	var rd, re, Ff, rf, ge, Fg, rg, Fh, rh, gf, n, ri, rj, cJ, rk, ak int32
	var Fi, gg, Fj, rl, cK, rm, Fk, gh, Fl, cL, Fm, Fn, cM, gi, rn, cN int32
	var gj, aZ, Fo, gk, a0, Fp, ro, rp, rq, Fq, rr, rs, Fr, cO, Fs, rt int32
	var Ft, Fu, Fv, ru, Fw, rv, Fx, rw, Fy, Fz, rx, FA, ry, FB, rz, FC int32
	var rA, rB, FD, rC, cP, rD, bW, FE, gl, FF, rE, cQ, rF, FG, gm, FH int32
	var cR, FI, FJ, cS, gn, rG, cT, gp, a1, FK, gq, a2, FL, rH, rI, rJ int32
	var FM, rK, rL, FN, cU, rM, FO, FP, FQ, rN, FR, rO, FS, rP, cV, FT int32
	var FU, rQ, FV, rR, FW, rS, cW, FX, FY, rT, FZ, rU, F0, rV, F1, F2 int32
	var rW, F3, rX, F4, rY, cX, F5, F6, rZ, F7, r0, F8, r1, F9, Ga, r2 int32
	var Gb, r3, Gc, r4, cY, Gd, Ge, r5, Gf, r6, Gg, r7, r8, Gh, Gi, Gj int32
	var r9, Gk, sa, Gl, sb, bX, cZ, Gm, Gn, sc, Go, sd, Gp, se, Gq, Gr int32
	var sf, Gs, sg, Gt, sh, a3, si, sj, aC, aD, Gu, Gv, sk, Gw, sl, Gx int32
	var sm, Gy, Gz, sn, GA, so, GB, sp, GC, GD, sq, GE, sr, GF, ss, GG int32
	var GH, st, GI, su, GJ, sv, GK, GL, sw, GM, sx, GN, sy, GO, GP, sz int32
	var GQ, sA, GR, sB, GS, GT, sC, GU, sD, GV, sE, GW, GX, sF, GY, sG int32
	var GZ, sH, G1, G2, sI, G3, sJ, G4, sK, G5, G6, sL, G7, sM, G8, sN int32
	var G9, Ha, sO, Hb, sP, Hc, sQ, Hd, He, sR, Hf, sS, Hg, sT, Hh, Hi int32
	var sU, Hj, sV, Hk, sW, bY, a4, Hl, Hm, sX, Hn, sY, Ho, sZ, Hp, Hq int32
	var s0, Hr, s1, Hs, s2, Ht, Hu, s3, Hv, s4, Hw, s5, Hx, Hy, s6, Hz int32
	var s7, HA, s8, HB, HC, s9, HD, ta, HE, tb, HF, HG, tc, HH, td, HI int32
	var te, HJ, HK, tf, HL, tg, HM, th, HN, HO, ti, HP, tj, HQ, tk, HR int32
	var HS, tl, HT, tm, HU, tn, HV, HW, to, HX, tp, HY, tq, HZ, H0, tr int32
	var H1, ts, H2, tt, H3, H4, tu, H5, tv, H6, tw, gr, al, gs, tx, ty int32
	var gt, tz, tA, H7, gu, tB, H8, gv, tC, H9, tD, tE, tF, i, tG, tH int32
	var c0, tI, tJ, Ia, tK, Ib, Ic, Id, Ie, If, Ig, Ih, tL, au, bZ, Ii int32
	var tM, tN, Ij, tO, c1, tP, av, Ik, gw, Il, tQ, c2, tR, Im, gx, In int32
	var c3, Io, Ip, c4, gy, tS, c5, gz, a5, Iq, gA, a6, Ir, tT, tU, tV int32
	var Is, tW, tX, It, c6, tY, Iu, Iv, Iw, tZ, Ix, t0, Iy, t1, t2, gB int32
	var b0, Iz, IA, t3, t4, IB, IC, b1, ID, gC, a7, IE, t5, t6, t7, IF int32
	var t8, IG, IH, II, t9, IJ, ua, IK, ub, IL, uc, IM, ud, gD, a8, a9 int32
	var ba, IN, ue, IO, uf, IP, ug, IQ, uh, IR, ui, IS, uj, B, IT, IU int32
	var uk, IV, ul, IW, um, IX, IY, un, IZ, uo, I0, up, aE, gE, am, gF int32
	var uq, ur, gG, us, ut, I1, gH, uu, I2, gI, uv, I3, uw, c7 int32
	var I4, c8, c9, ux, I5, I6, gJ, da, uy, db, dc, uz, gK, dd, uA, I7 int64
	var I8, I9, uB, Ja, Jb, Jc, Jd, Je, Jf, Jg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wV, w5, w8, yK, yN, y1, y4, zg, zj, zw, zz, z1, Bb, By, BU, Ch
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cu, C1, C3, Df, Dj, Du, DB, DE, DV, Ey, Ez, EB, EM, Fq, Fr, Ft
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FD, FM, FN, FO, Gh, Ij, Is, It, Iu, IB, IC, IF, IG, IL, IM
	bb = 0
	uC = m.G0
	c = uC - 2624
	m.G0 = c
	gL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bb < gL {
		c7 = c
		goto R
	}
	uD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uD == 2 {
		goto cB
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if gM == 0 {
		goto cC
	}
	gO = gL
	gP = bb
	de = gM
cD:
	if base.B2i32(0 < gO)|gP != 0 {
		c7 = c
		goto R
	}
	uF = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+2618)) = uint8(uF)
	gQ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2616)) = uint16(gQ)
	*(*int32)(unsafe.Add(a, uint32(c)+2612)) = gQ
	*(*int32)(unsafe.Add(a, uint32(c)+2608)) = 25879776
	if de != 0 {
		goto cE
	}
	df = 8637602
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+2600)) = df
	m.StepsLeft = b - 1
	uG = Fn1018(m, df)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+2604)) = uG
	I4 = *(*int64)(unsafe.Add(a, uint32(c)+2600))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = I4
	gR = c + 56
	aw = c + 2608
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(gR)))
	bc = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == 5 {
		aF = 6
		goto D
	}
	gT = 2
	dg = *(*int32)(unsafe.Add(a, uint32(bc<<(uint(gT)%32))+uint32(_consts[44])))
	bd = bc + 1
	gU = *(*int32)(unsafe.Add(a, uint32(bd<<(uint(gT)%32))+uint32(_consts[44])))
	if gU <= dg {
		aF = bd
		goto D
	}
	dh = gU
	gV = dg
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = gV
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = b2 + dh
	gX = 2
	be = base.I32_div_s(gW, gX)
	gY = *(*int32)(unsafe.Add(a, uint32(be<<(uint(gX)%32))+uint32(_consts[45])))
	m.StepsLeft = b - 1
	di = Fn1018(m, gY)
	a = m.M
	b = m.StepsLeft
	if di <= 0 {
		goto cJ
	}
	dj = gY
	dk = gS
	gZ = di
	dl = uH
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto bH
	}
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	if g0 < g1 {
		goto cL
	}
	if g1 < g0 {
		goto bH
	}
	b3 = 1
	g2 = gZ - b3
	if g2 != 0 {
		dj = dj + b3
		dk = dk - b3
		gZ = g2
		dl = dl + b3
		goto cK
	}
	g3 = di
cM:
	if gS <= g3 {
		goto cN
	}
cL:
	g4 = be + 1
	if g4 < dh {
		b2 = g4
		goto cI
	}
	aF = bd
D:
	if aF != 24 {
		bc = aF
		goto cG
	}
	hd = 0
cO:
	if hd != 0 {
		goto cP
	}
	hm = c + 2536
	m.StepsLeft = b - 1
	Fn9640(m, hm, 21483282282, l1, l2, l5)
	a = m.M
	b = m.StepsLeft
	dv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+2476)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(c)+2472)) = 25837860
	m.StepsLeft = b - 1
	Fn8545(m, c+2468, hm, dv, dv, l5)
	a = m.M
	b = m.StepsLeft
	uT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uT <= 0 {
		goto cQ
	}
	B = c
cR:
	*(*int32)(unsafe.Add(a, uint32(B)+2472)) = 25837860
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2476)))
	if IT&4 == 0 {
		goto S
	}
	IU = *(*int32)(unsafe.Add(a, uint32(B)+2488))
	uk = IU - 4
	IV = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = IV - 1
	*(*int32)(unsafe.Add(a, uint32(uk))) = ul
	if ul != 0 {
		goto S
	}
	IW = *(*int32)(unsafe.Add(a, uint32(B)+2488))
	um = IW - 4
	if um == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, um)
	a = m.M
	b = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(B)+2536)) = 25837860
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2540)))
	if IX&4 == 0 {
		aE = B
		goto r
	}
	IY = *(*int32)(unsafe.Add(a, uint32(B)+2552))
	un = IY - 4
	IZ = *(*int32)(unsafe.Add(a, uint32(un)))
	uo = IZ - 1
	*(*int32)(unsafe.Add(a, uint32(un))) = uo
	if uo != 0 {
		aE = B
		goto r
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(B)+2552))
	up = I0 - 4
	if up == 25542640 {
		aE = B
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, up)
	a = m.M
	b = m.StepsLeft
	aE = B
r:
	gE = aE + 2608
	*(*int32)(unsafe.Add(a, uint32(gE))) = 25879776
	am = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	if am != 0 {
		goto cS
	}
cT:
	c7 = aE
R:
	m.G0 = c7 + 2624
	m.StepsLeft = b
	return
T:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	c7 = c
	goto R
cC:
	m.StepsLeft = b - 1
	Fn9563(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	uE = *(*int32)(unsafe.Add(a, uint32(l5)))
	gO = uE
	gP = base.B2i32(gN == 0)
	de = gN
	goto cD
cE:
	df = de
	goto cF
cN:
	if gW < -1 {
		aF = bd
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(aw)+10)) = uint8(bc)
	uI = be - dg
	*(*uint16)(unsafe.Add(a, uint32(aw)+8)) = uint16(uI)
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if Y != 0 {
		goto cU
	}
cV:
	hd = 1
	goto cO
cW:
	if b2 < be {
		dh = be
		gV = b2
		goto cH
	}
	aF = bd
	goto D
bH:
	goto cW
cJ:
	g3 = 0
	goto cM
cU:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	g5 = 0
	if base.B2i32(dm == g5)|base.B2i32(dm == 25542640) == g5 {
		goto cX
	}
cY:
	g6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if 0 < g6 {
		goto cZ
	}
c0:
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if uL == 0 {
		goto bI
	}
	hc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if hc == 25542640 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1062(m, hc)
	a = m.M
	b = m.StepsLeft
bI:
	if Y != 25542640 {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	goto cV
cX:
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	g7 = 0
	dn = g7
	g8 = g7
	g9 = g6
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	do = *(*int32)(unsafe.Add(a, uint32(uJ+dn)))
	ha = 0
	if base.B2i32(do == ha)|base.B2i32(do == 25542640) == ha {
		goto c4
	}
	dp = g9
c5:
	hb = g8 + 1
	if hb < dp {
		dn = dn + 4
		g8 = hb
		g9 = dp
		goto c3
	}
	goto c0
c4:
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
	uK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dp = uK
	goto c5
c1:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto c2
cP:
	uM = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+1210)) = uint8(uM)
	dq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+1208)) = uint16(dq)
	*(*int32)(unsafe.Add(a, uint32(c)+1204)) = dq
	he = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = he
	b4 = c + 1200
	uN = *(*int32)(unsafe.Add(a, uint32(c)+2608))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+16))
	m.StepsLeft = b - 1
	uP = m.T0[uO].(func(*base.Module, int32, int32) int32)(m, aw, b4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4))) = he
	Z = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if Z != 0 {
		goto c6
	}
c7:
	if uP != 0 {
		aE = c
		goto r
	}
	m.StepsLeft = b - 1
	Fn9634(m, l1, aw, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9635(m, l1, aw, l4, l5)
	a = m.M
	b = m.StepsLeft
	aE = c
	goto r
c6:
	dr = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	hf = 0
	if base.B2i32(dr == hf)|base.B2i32(dr == 25542640) == hf {
		goto c8
	}
c9:
	hg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if 0 < hg {
		goto da
	}
db:
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if uS == 0 {
		goto bJ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if hl == 25542640 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
bJ:
	if Z != 25542640 {
		goto dc
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = 0
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	ds = 0
	hh = hg
	hi = dq
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(uQ+ds)))
	hj = 0
	if base.B2i32(dt == hj)|base.B2i32(dt == 25542640) == hj {
		goto df
	}
	du = hh
dg:
	hk = hi + 1
	if hk < du {
		ds = ds + 4
		hh = du
		hi = hk
		goto de
	}
	goto db
df:
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	uR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	du = uR
	goto dg
dc:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto dd
cQ:
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if uU&4 == 0 {
		goto U
	}
	uV = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	hn = uV - 4
	uW = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = uW - 1
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	if ho != 0 {
		goto U
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	hp = uX - 4
	if hp == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, hp)
	a = m.M
	b = m.StepsLeft
U:
	uY = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(uY)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2416)) = hq
	bf = l4 - -64
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if uZ&4 == hq {
		goto V
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	hr = u0 - 4
	u1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = u1 - 1
	*(*int32)(unsafe.Add(a, uint32(hr))) = hs
	if hs != 0 {
		goto V
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	ht = u2 - 4
	if ht == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
V:
	u3 = 1
	*(*uint16)(unsafe.Add(a, uint32(bf)+4)) = uint16(u3)
	*(*int64)(unsafe.Add(a, uint32(bf)+12)) = 0
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2420)) = hu
	bg = l4 + 128
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if u4&4 == hu {
		goto W
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	hv = u5 - 4
	u6 = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = u6 - 1
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	if hw != 0 {
		goto W
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	hx = u7 - 4
	if hx == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, hx)
	a = m.M
	b = m.StepsLeft
W:
	u8 = 1
	*(*uint16)(unsafe.Add(a, uint32(bg)+4)) = uint16(u8)
	*(*int64)(unsafe.Add(a, uint32(bg)+12)) = 0
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2424)) = hy
	bh = l4 + 192
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if u9&4 == hy {
		goto X
	}
	va = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	hz = va - 4
	vb = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = vb - 1
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
	if hA != 0 {
		goto X
	}
	vc = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	hB = vc - 4
	if hB == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
X:
	vd = 1
	*(*uint16)(unsafe.Add(a, uint32(bh)+4)) = uint16(vd)
	*(*int64)(unsafe.Add(a, uint32(bh)+12)) = 0
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2428)) = hC
	bi = l4 + 256
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if ve&4 == hC {
		goto Y
	}
	vf = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	hD = vf - 4
	vg = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = vg - 1
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	if hE != 0 {
		goto Y
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	hF = vh - 4
	if hF == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, hF)
	a = m.M
	b = m.StepsLeft
Y:
	vi = 1
	*(*uint16)(unsafe.Add(a, uint32(bi)+4)) = uint16(vi)
	*(*int64)(unsafe.Add(a, uint32(bi)+12)) = 0
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+324)))
	if hG&1 != 0 {
		goto dh
	}
	hH = hG & 30
di:
	*(*uint16)(unsafe.Add(a, uint32(l4)+324)) = uint16(hH)
	*(*int64)(unsafe.Add(a, uint32(c)+2432)) = 0
	bj = l4 + 384
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if vj&4 == 0 {
		goto Z
	}
	vk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	hI = vk - 4
	vl = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = vl - 1
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	if hJ != 0 {
		goto Z
	}
	vm = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	hK = vm - 4
	if hK == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
Z:
	vn = 1
	*(*uint16)(unsafe.Add(a, uint32(bj)+4)) = uint16(vn)
	*(*int64)(unsafe.Add(a, uint32(bj)+12)) = 0
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2440)) = hL
	bk = l4 + 448
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if vo&4 == hL {
		goto aa
	}
	vp = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	hM = vp - 4
	vq = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = vq - 1
	*(*int32)(unsafe.Add(a, uint32(hM))) = hN
	if hN != 0 {
		goto aa
	}
	vr = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	hO = vr - 4
	if hO == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, hO)
	a = m.M
	b = m.StepsLeft
aa:
	vs = 1
	*(*uint16)(unsafe.Add(a, uint32(bk)+4)) = uint16(vs)
	*(*int64)(unsafe.Add(a, uint32(bk)+12)) = 0
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2444)) = hP
	bl = l4 + 512
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	if vt&4 == hP {
		goto ab
	}
	vu = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	hQ = vu - 4
	vv = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = vv - 1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR
	if hR != 0 {
		goto ab
	}
	vw = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	hS = vw - 4
	if hS == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, hS)
	a = m.M
	b = m.StepsLeft
ab:
	vx = 1
	*(*uint16)(unsafe.Add(a, uint32(bl)+4)) = uint16(vx)
	*(*int64)(unsafe.Add(a, uint32(bl)+12)) = 0
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2448)) = hT
	bm = l4 + 576
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if vy&4 == hT {
		goto ac
	}
	vz = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	hU = vz - 4
	vA = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = vA - 1
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	if hV != 0 {
		goto ac
	}
	vB = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	hW = vB - 4
	if hW == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, hW)
	a = m.M
	b = m.StepsLeft
ac:
	vC = 1
	*(*uint16)(unsafe.Add(a, uint32(bm)+4)) = uint16(vC)
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = 0
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2452)) = hX
	aG = l4 + 640
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if vD&4 == hX {
		goto ad
	}
	vE = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	hY = vE - 4
	vF = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = vF - 1
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ
	if hZ != 0 {
		goto ad
	}
	vG = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	h0 = vG - 4
	if h0 == 25542640 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, h0)
	a = m.M
	b = m.StepsLeft
ad:
	vH = 1
	*(*uint16)(unsafe.Add(a, uint32(aG)+4)) = uint16(vH)
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = 0
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2456)) = h1
	w = l4 + 704
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if vI&4 == h1 {
		goto ae
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	h2 = vJ - 4
	vK = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = vK - 1
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	if h3 != 0 {
		goto ae
	}
	vL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	h4 = vL - 4
	if h4 == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, h4)
	a = m.M
	b = m.StepsLeft
ae:
	vM = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(vM)
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2460)) = 0
	h5 = 8445802
	m.StepsLeft = b - 1
	L = Fn9638(m, c+2296, l1, 8482328, h5)
	a = m.M
	b = m.StepsLeft
	h6 = 8505358
	m.StepsLeft = b - 1
	N = Fn9638(m, c+2176, l1, h6, h5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn9638(m, c+2056, l1, h6, 8456993)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if c8 == 0 {
		goto af
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = h7
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+376)) = uint16(h7)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = c + 377
	k = c + 368
	if c8 < 0 {
		goto dj
	}
	if c8 == 0 {
		goto dk
	}
dl:
	c9 = c8
	dw = 0
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c9 == 0 {
		goto dn
	}
	ux = base.I64_div_s(c9, int64(10))
	vV = *(*int32)(unsafe.Add(a, uint32(k)+52))
	m.StepsLeft = b - 1
	vW = Fn8438(m, k, vV+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if vW != 0 {
		goto do
	}
dp:
	v2 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if v2 <= 0 {
		c9 = ux
		dw = dw - 1
		goto dm
	}
s:
	wc = *(*int32)(unsafe.Add(a, uint32(k)))
	wd = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = wd
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = wc
	we = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1204)) = uint16(we)
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = 25837860
	I5 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = I5
	m.StepsLeft = b - 1
	C = Fn8758(m, c+1200, c+48)
	a = m.M
	b = m.StepsLeft
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if wf&4 == 0 {
		goto ag
	}
	wg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	io = wg - 4
	wh = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = wh - 1
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	if ip != 0 {
		goto ag
	}
	wi = *(*int32)(unsafe.Add(a, uint32(w)+16))
	iq = wi - 4
	if iq == 25542640 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, iq)
	a = m.M
	b = m.StepsLeft
ag:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(dz)
	ir = base.I32_extend16_s(dz)
	if dz&2 != 0 {
		goto dq
	}
	wj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = wj
	wk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = wk
	if ir < 0 {
		goto dr
	}
ds:
	wm = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(wm)
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(C))) = 25837860
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if wn&4 == 0 {
		goto ai
	}
	wo = *(*int32)(unsafe.Add(a, uint32(C)+16))
	it = wo - 4
	wp = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = wp - 1
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	if iu != 0 {
		goto ai
	}
	wq = *(*int32)(unsafe.Add(a, uint32(C)+16))
	iv = wq - 4
	if iv == 25542640 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, iv)
	a = m.M
	b = m.StepsLeft
ai:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+376)))
	if wr == 0 {
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(k)))
	if iw == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
af:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < ix {
		goto dt
	}
	i = c
	tG = L
	tH = N
	c0 = bb
	tI = aH
du:
	Jg = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if Jg == 0 {
		goto t
	}
	tJ = 0
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if Ia&1 == tJ {
		au = tJ
		goto k
	}
	tK = 1
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+68)))
	if Ib&tK == 0 {
		au = tK
		goto k
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+132)))
	if Ic&1 == 0 {
		au = 2
		goto k
	}
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+196)))
	if Id&1 == 0 {
		au = 3
		goto k
	}
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+260)))
	if Ie&1 == 0 {
		au = 4
		goto k
	}
	If = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+324)))
	if If&1 == 0 {
		au = 5
		goto k
	}
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+388)))
	if Ig&1 == 0 {
		au = 6
		goto k
	}
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+452)))
	if Ih&1 != 0 {
		goto dv
	}
	tL = 7
dw:
	au = tL
k:
	bZ = l4 + au<<6
	Ii = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	tM = int32(*(*int16)(unsafe.Add(a, uint32(bZ)+4)))
	if tM < 0 {
		goto dx
	}
	tN = tM >> 5
dy:
	if tN == 0 {
		goto dz
	}
	tO = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+1204)) = uint16(tO)
	*(*int32)(unsafe.Add(a, uint32(i)+1200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = bZ
	*(*int32)(unsafe.Add(a, uint32(i)+368)) = w
	c1 = i + 2468
	tP = i + 368
	av = i + 1200
	Ik = m.G0
	gw = Ik - 16
	m.G0 = gw
	Il = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < Il {
		goto aj
	}
	if base.B2i32(tP == 0)&1|0 != 0 {
		goto ak
	}
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(c1)+8)))
	c2 = base.I32_extend16_s(tQ)
	tR = tQ & 17
	if tR != 0 {
		gx = 0
		goto bK
	}
	if c2&2 != 0 {
		gx = i + 2478
		goto bK
	}
	Im = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	gx = Im
bK:
	In = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if c2 < 0 {
		goto dA
	}
	c3 = c2 >> 5
dB:
	if c3 != 0 {
		goto dC
	}
dD:
	if tR != 0 {
		c4 = 0
		goto bL
	}
	if c2&2 != 0 {
		c4 = i + 2478
		goto bL
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	c4 = Ip
bL:
	if c3 < 2 {
		goto aj
	}
	gy = 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = 1
	c5 = gy + tS
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c4+gy<<(uint(tS)%32)))))
	if uint32(gz) <= 255 {
		goto dF
	}
	tW = c4 + c5<<1
	tX = gz - 256
	m.StepsLeft = b - 1
	It = Fn8749(m, av, tW, 0, tX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gw)+12)) = tW
	c6 = tX + c5
bM:
	if c6 < c3 {
		gy = c6
		goto dE
	}
aj:
	m.G0 = gw + 16
	tY = 0
	m.StepsLeft = b - 1
	Iu = Fn8750(m, bZ, av, tY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av))) = 25837860
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if Iv&4 == tY {
		goto t
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	tZ = Iw - 4
	Ix = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t0 = Ix - 1
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t0
	if t0 != 0 {
		goto t
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(av)+16))
	t1 = Iy - 4
	if t1 == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, t1)
	a = m.M
	b = m.StepsLeft
t:
	t2 = c0 & 65535
	gB = i + 2416
	b0 = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(gB)))
	switch Iz - 2 {
	case 0:
		goto dH
	default:
	case 2:
		goto dI
	}
u:
	ud = b0 - -64
	if ud != 512 {
		gB = gB + 4
		b0 = ud
		goto dG
	}
	gD = i
	a8 = tG
	a9 = tH
	ba = tI
bN:
	IN = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+72)))
	if IN == 0 {
		goto bO
	}
	ue = *(*int32)(unsafe.Add(a, uint32(ba)+64))
	if ue == 25542640 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn1062(m, ue)
	a = m.M
	b = m.StepsLeft
bO:
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if IO == 0 {
		goto bP
	}
	uf = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uf == 25542640 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn1062(m, uf)
	a = m.M
	b = m.StepsLeft
bP:
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+72)))
	if IP == 0 {
		goto bQ
	}
	ug = *(*int32)(unsafe.Add(a, uint32(a9)+64))
	if ug == 25542640 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, ug)
	a = m.M
	b = m.StepsLeft
bQ:
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+16)))
	if IQ == 0 {
		goto bR
	}
	uh = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if uh == 25542640 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn1062(m, uh)
	a = m.M
	b = m.StepsLeft
bR:
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+72)))
	if IR == 0 {
		goto bS
	}
	ui = *(*int32)(unsafe.Add(a, uint32(a8)+64))
	if ui == 25542640 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn1062(m, ui)
	a = m.M
	b = m.StepsLeft
bS:
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	if IS == 0 {
		goto bT
	}
	uj = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uj == 25542640 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn1062(m, uj)
	a = m.M
	b = m.StepsLeft
bT:
	B = gD
	goto cR
dh:
	hH = 2
	goto di
dn:
	ie = *(*int32)(unsafe.Add(a, uint32(k)+52))
	ig = dw + ie
	ih = ie - 1
	if ih <= ig {
		goto s
	}
	dx = ig
	dy = ih
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(k)))
	ij = ii + dx
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	ik = ii + dy
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(wb)
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(wa)
	il = 1
	im = dx + il
	in = dy - il
	if im < in {
		dx = im
		dy = in
		goto dJ
	}
	goto s
dk:
	v3 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	ic = 0
	m.StepsLeft = b - 1
	v4 = Fn8438(m, k, v3+2, ic, l5)
	a = m.M
	b = m.StepsLeft
	if v4 == ic {
		goto s
	}
	id = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = id + 1
	v5 = *(*int32)(unsafe.Add(a, uint32(k)))
	v6 = 48
	*(*uint8)(unsafe.Add(a, uint32(id+v5))) = uint8(v6)
	v7 = *(*int32)(unsafe.Add(a, uint32(k)))
	v8 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	v9 = 0
	*(*uint8)(unsafe.Add(a, uint32(v7+v8))) = uint8(v9)
	goto s
dj:
	vN = *(*int32)(unsafe.Add(a, uint32(k)+52))
	m.StepsLeft = b - 1
	vO = Fn8438(m, k, vN+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if vO != 0 {
		goto dK
	}
dL:
	vU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if vU <= 0 {
		goto dl
	}
	goto s
dK:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = h8 + 1
	vP = *(*int32)(unsafe.Add(a, uint32(k)))
	vQ = 45
	*(*uint8)(unsafe.Add(a, uint32(h8+vP))) = uint8(vQ)
	vR = *(*int32)(unsafe.Add(a, uint32(k)))
	vS = *(*int32)(unsafe.Add(a, uint32(k)+52))
	vT = 0
	*(*uint8)(unsafe.Add(a, uint32(vR+vS))) = uint8(vT)
	goto dL
do:
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = h9 + 1
	vX = *(*int32)(unsafe.Add(a, uint32(k)))
	ia = base.I32_wrap_i64(c9 - ux*10)
	ib = ia >> 31
	vY = ia ^ ib - ib + 48
	*(*uint8)(unsafe.Add(a, uint32(h9+vX))) = uint8(vY)
	vZ = *(*int32)(unsafe.Add(a, uint32(k)))
	v0 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	v1 = 0
	*(*uint8)(unsafe.Add(a, uint32(vZ+v0))) = uint8(v1)
	goto dp
dq:
	if w == C {
		goto ah
	}
	is = ir >> 5 << 1
	if is == 0 {
		goto ah
	}
	base.MemoryCopy(m, l4+710, C+6, is)
	goto ah
dr:
	wl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = wl
	goto ds
dt:
	dA = l1 + 19
	aI = l1 + 4
	O = c + 134
	iy = c + 140
	p = c + 1008
	iz = c + 137
	bn = l3
	iA = ix
	aJ = bb
	bo = 8637602
	b5 = bb
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ws+aJ<<2)))
	if aJ < iA-1 {
		goto dN
	}
	wB = *(*int32)(unsafe.Add(a, uint32(N)+64))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	if wC != 0 {
		goto dO
	}
	iF = wB
dP:
	wD = *(*int32)(unsafe.Add(a, uint32(L)+64))
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	if wE != 0 {
		goto dQ
	}
	iG = wD
dR:
	iH = bn
	aL = iF
	s = iG
	iI = bo
dS:
	wF = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+2054)) = uint8(wF)
	iJ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2052)) = uint16(iJ)
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = iJ
	*(*int32)(unsafe.Add(a, uint32(c)+2044)) = 25879776
	wG = *(*int32)(unsafe.Add(a, _consts[46]))
	wH = *(*int32)(unsafe.Add(a, uint32(aK)))
	dB = *(*int32)(unsafe.Add(a, uint32(wG+wH<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+2036)) = dB
	if dB != 0 {
		goto dT
	}
	iK = 0
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+2040)) = iK
	I6 = *(*int64)(unsafe.Add(a, uint32(c)+2036))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I6
	iL = c + 40
	ax = c + 2044
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(iL)))
	bp = 0
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 5 {
		aM = 6
		goto E
	}
	iN = 2
	dC = *(*int32)(unsafe.Add(a, uint32(bp<<(uint(iN)%32))+uint32(_consts[44])))
	bq = bp + 1
	iO = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(iN)%32))+uint32(_consts[44])))
	if iO <= dC {
		aM = bq
		goto E
	}
	dD = iO
	iP = dC
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = iP
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = b6 + dD
	iR = 2
	br = base.I32_div_s(iQ, iR)
	iS = *(*int32)(unsafe.Add(a, uint32(br<<(uint(iR)%32))+uint32(_consts[45])))
	m.StepsLeft = b - 1
	dE = Fn1018(m, iS)
	a = m.M
	b = m.StepsLeft
	if dE <= 0 {
		goto dY
	}
	dF = iS
	dG = iM
	iT = dE
	dH = wJ
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == 0 {
		goto bU
	}
	iU = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	iV = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	if iU < iV {
		goto d0
	}
	if iV < iU {
		goto bU
	}
	b7 = 1
	iW = iT - b7
	if iW != 0 {
		dF = dF + b7
		dG = dG - b7
		iT = iW
		dH = dH + b7
		goto dZ
	}
	iX = dE
d1:
	if iM <= iX {
		goto d2
	}
d0:
	iY = br + 1
	if iY < dD {
		b6 = iY
		goto dX
	}
	aM = bq
E:
	if aM != 24 {
		bp = aM
		goto dV
	}
	i7 = 0
d3:
	if i7 == 0 {
		goto d4
	}
	b8 = c + 1972
	m.StepsLeft = b - 1
	Fn9643(m, b8, l1, c+2044, l5)
	a = m.M
	b = m.StepsLeft
	wR = *(*int32)(unsafe.Add(a, uint32(l5)))
	b9 = m.G0
	ac = b9 + -64
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	jf = int32(*(*int16)(unsafe.Add(a, uint32(b8)+4)))
	if jf < 0 {
		goto d5
	}
	jg = jf >> 5
d6:
	if jg == 0 {
		goto d7
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ac)+12)) = uint16(dQ)
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b9 + -51
	m.StepsLeft = b - 1
	jh = Fn8442(m, b9+-60, b8, b9+-4)
	a = m.M
	b = m.StepsLeft
	wT = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	if dQ < wT {
		goto d8
	}
	wU = *(*int32)(unsafe.Add(a, uint32(jh)))
	ca = 7
	cb = 0
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca <= cb {
		goto ea
	}
	dR = int32(uint32(ca+cb) >> 1)
	ji = *(*int32)(unsafe.Add(a, uint32(dR<<2)+uint32(_consts[47])))
	m.StepsLeft = b - 1
	cc = Fn1015(m, wU, ji)
	a = m.M
	b = m.StepsLeft
	wV = base.B2i32(0 < cc)
	if 0 < cc {
		goto eb
	}
	jj = dR
ec:
	if 0 < cc {
		goto ed
	}
	jk = cb
ee:
	if cc != 0 {
		ca = jj
		cb = jk
		goto d9
	}
	bs = ji
bV:
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+12)))
	if wW == 0 {
		cd = bs
		goto al
	}
	jl = *(*int32)(unsafe.Add(a, uint32(jh)))
	if jl == 25542640 {
		cd = bs
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, jl)
	a = m.M
	b = m.StepsLeft
	cd = bs
al:
	m.G0 = ac - -64
	*(*int32)(unsafe.Add(a, uint32(c)+1972)) = 25837860
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1976)))
	if wX&4 == 0 {
		goto am
	}
	wY = *(*int32)(unsafe.Add(a, uint32(c)+1988))
	jm = wY - 4
	wZ = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = wZ - 1
	*(*int32)(unsafe.Add(a, uint32(jm))) = jn
	if jn != 0 {
		goto am
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+1988))
	jo = w0 - 4
	if jo == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, jo)
	a = m.M
	b = m.StepsLeft
am:
	ce = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1908)) = uint16(D)
	E = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+1904)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1844)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1840)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1780)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1776)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1716)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1712)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1652)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1648)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1588)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1584)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1268)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1204)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = E
	jp = base.B2i32(ce == 1)
	if jp == 0 {
		goto ef
	}
	kZ = aL
eg:
	az = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	zZ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1140)) = uint16(zZ)
	*(*int32)(unsafe.Add(a, uint32(c)+1136)) = 25837860
	z0 = base.B2i32(az == 30)
	if az == 30 {
		goto an
	}
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = k0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = iz
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(k0)
	d = c + 128
	z1 = base.B2i32(uint32(az+59) < 8)
	if uint32(az+59) < 8 {
		goto eh
	}
	db = 10
ei:
	if db < 0 {
		goto ej
	}
	if db == 0 {
		goto ek
	}
el:
	dc = db
	ej = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc == 0 {
		goto en
	}
	uz = base.I64_div_s(dc, int64(10))
	Aa = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	Ab = Fn8438(m, d, Aa+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if Ab != 0 {
		goto eo
	}
ep:
	Ah = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Ah <= 0 {
		dc = uz
		ej = ej - 1
		goto em
	}
v:
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+180))
	ao = Ar + 2
	lg = 0
	As = *(*int32)(unsafe.Add(a, uint32(l5)))
	if lg < As {
		et = lg
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao <= aQ {
		et = 1
		goto ao
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ck = em + 1
	aR = ao + aQ
	if base.B2i32(aR <= ao)|base.B2i32(aR <= 0) != 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	en = Fn1061(m, aR)
	a = m.M
	b = m.StepsLeft
	if en == 0 {
		goto bW
	}
	if em < 0 {
		goto bX
	}
	if ck < aQ {
		goto eq
	}
	eo = aQ
er:
	if eo < aR {
		goto es
	}
	ep = aR
et:
	if ep == 0 {
		goto bX
	}
	At = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, en, At, ep)
bX:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Au == 0 {
		goto bY
	}
	lh = *(*int32)(unsafe.Add(a, uint32(d)))
	if lh == 25542640 {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn1062(m, lh)
	a = m.M
	b = m.StepsLeft
bY:
	li = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(li)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	eu = li
bZ:
	if eu != 0 {
		goto eu
	}
ev:
	if uint32(az+59) < 8 {
		goto ew
	}
	lm = -30
ex:
	gK = base.I64_extend_i32_s(lm + az)
	if gK < 0 {
		goto ey
	}
	if gK == 0 {
		goto ez
	}
eA:
	dd = gK
	ev = 0
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dd == 0 {
		goto eC
	}
	uA = base.I64_div_s(dd, int64(10))
	AK = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	AL = Fn8438(m, d, AK+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if AL != 0 {
		goto eD
	}
eE:
	AR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if AR <= 0 {
		dd = uA
		ev = ev - 1
		goto eB
	}
w:
	I7 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	I8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+180)))
	m.StepsLeft = b - 1
	Fn9640(m, c+368, I7|I8<<32, l1, l2, l5)
	a = m.M
	b = m.StepsLeft
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1140)))
	if A1&4 == 0 {
		goto ap
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+1152))
	lC = A2 - 4
	A3 = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = A3 - 1
	*(*int32)(unsafe.Add(a, uint32(lC))) = lD
	if lD != 0 {
		goto ap
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(c)+1152))
	lE = A4 - 4
	if lE == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, lE)
	a = m.M
	b = m.StepsLeft
ap:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c)+372)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1140)) = uint16(ey)
	ez = base.I32_extend16_s(ey)
	if ey&2 == 0 {
		goto eF
	}
	lF = ez >> 5 << 1
	if lF != 0 {
		goto eG
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 25837860
	if ez&4 == 0 {
		goto x
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	lG = A6 - 4
	A7 = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = A7 - 1
	*(*int32)(unsafe.Add(a, uint32(lG))) = lH
	if lH != 0 {
		goto x
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	lI = A8 - 4
	if lI == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, lI)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 30
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if A9 == 0 {
		goto an
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if lJ == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, lJ)
	a = m.M
	b = m.StepsLeft
an:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1076)) = uint16(H)
	I = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+1012)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+1008)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+948)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+944)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+884)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+820)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+756)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+692)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+628)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+564)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+500)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+436)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = I
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = I
	W = c + 128
	eA = 0
	Ba = m.G0
	h = Ba - 80
	m.G0 = h
	uB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = uB
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = eA
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(eA)
	lK = 8
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = lK
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = uB
	cl = h + 28
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cl
	lL = h + lK
	m.StepsLeft = b - 1
	Bb = Fn9564(m, lL, aK, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9563(m, lL, l5)
	a = m.M
	b = m.StepsLeft
	Bc = 255
	*(*uint8)(unsafe.Add(a, uint32(W)+10)) = uint8(Bc)
	Bd = 65535
	*(*uint16)(unsafe.Add(a, uint32(W)+8)) = uint16(Bd)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(W))) = 25879776
	lM = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if lM != 0 {
		goto eI
	}
	eB = 8637602
eJ:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = eB
	m.StepsLeft = b - 1
	Be = Fn1018(m, eB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = Be
	Ja = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h))) = Ja
	m.StepsLeft = b - 1
	Bf = Fn9507(m, h, W)
	a = m.M
	b = m.StepsLeft
	if Bf == 0 {
		goto eK
	}
eL:
	eC = *(*int32)(unsafe.Add(a, uint32(h)+60))
	lS = 0
	if base.B2i32(eC == lS)|base.B2i32(eC == 25542640) == lS {
		goto eM
	}
eN:
	lT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 0 < lT {
		goto eO
	}
eP:
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if Bl == 0 {
		goto b0
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if lZ == 25542640 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn1062(m, lZ)
	a = m.M
	b = m.StepsLeft
b0:
	m.G0 = h + 80
	m.StepsLeft = b - 1
	Fn9634(m, l1, W, l2, kZ, c+368, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W))) = 25879776
	ad = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ad != 0 {
		goto eQ
	}
eR:
	md = 0
	Bp = *(*int32)(unsafe.Add(a, uint32(l5)))
	if md < Bp {
		aC = md
		aD = b5
		goto aq
	}
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1012)))
	if Bq&1 == 0 {
		goto eS
	}
eT:
	e4 = s + 1
	bK = 0
	bL = b5
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = bK << 6
	x = l4 + m5
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if Cq&1 != 0 {
		goto eV
	}
eW:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch ng - 100 {
	case 0:
		goto eX
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11:
		goto p
	case 3:
		goto eY
	case 12:
		goto eZ
	default:
	}
	if ng == 0 {
		aA = bK
		goto q
	}
p:
	CI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < CI {
		aA = 5
		goto q
	}
	ae = s + 1
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch CJ - 48 {
	case 0:
		goto e0
	case 1:
		goto e1
	default:
	case 13:
		goto e2
	case 54:
		goto e3
	case 61:
		goto e4
	case 63:
		goto e5
	case 68:
		goto e6
	case 74:
		goto e7
	}
e:
	J = -1
g:
	if 0 <= J {
		aA = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	aA = 5
q:
	nl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(nl)
	nm = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = nm
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(nl)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = nm
	nn = aA << 6
	no = 0
	m.StepsLeft = b - 1
	ap = Fn8750(m, c+128, nn+(c+368), no)
	a = m.M
	b = m.StepsLeft
	np = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if np&1 == no {
		bM = np
		goto b1
	}
	nq = 0
	m.StepsLeft = b - 1
	C1 = Fn8750(m, ap, c+688, nq)
	a = m.M
	b = m.StepsLeft
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if fk&1 == nq {
		bM = fk
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	bM = fk
b1:
	C2 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	nr = base.I32_extend16_s(bM)
	if nr < 0 {
		goto e8
	}
	y = nr >> 5
e9:
	fl = 1
	if bM&fl != 0 {
		bN = fl
		goto F
	}
	ns = y >> 31 & y
	cr = y - ns
	C3 = base.B2i32(cr < 3)
	if cr < 3 {
		bN = fl
		goto F
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bM&2 != 0 {
		goto fa
	}
	nt = C4
fb:
	fm = ns<<1 + nt
	if fm == 25884724 {
		goto fc
	}
	if cr < 3 {
		goto fd
	}
	nu = 3
fe:
	cs = 0
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = cs + fm
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(nv))))
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+uint32(_consts[48]))))
	ny = base.B2i32(nw != nx)
	if nw != nx {
		bN = ny
		goto F
	}
	nz = 2
	if uint32(nv+nz) < uint32(fm+nu<<1) {
		cs = cs + nz
		goto ff
	}
	bN = ny
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25884724
	C5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if aq < 0 {
		goto fg
	}
	K = aq >> 5
fh:
	if bN == 0 {
		goto fi
	}
	if aq&1 != 0 {
		goto ar
	}
	n2 = 3
	if K <= n2 {
		goto fj
	}
	fq = K
fk:
	n3 = 3
	n4 = fq - n3
	n5 = K - n4
	if n5 < n3 {
		goto ar
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq&2 != 0 {
		goto fl
	}
	fr = Dk
fm:
	n6 = fr + n4<<1
	if n6 != 25884724 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25884724
	oa = 0
	aS = y - 4
	Dn = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if bP < oa {
		goto fp
	}
	ar = bP >> 5
fq:
	if uint32(aS) < uint32(ar) {
		goto fr
	}
	fs = 65535
	od = oa
fs:
	oe = fs
	of = int32(uint32(fs)>>4)&4094 + od<<1 + 25653728
ft:
	Dp = int32(*(*uint16)(unsafe.Add(a, uint32(of))))
	Dq = int32(*(*uint16)(unsafe.Add(a, uint32(Dp<<3+oe&31<<1)+uint32(_consts[42]))))
	if int32(1)<<(uint(Dq)%32)&28672 != 0 {
		goto fu
	}
	os = y - 3
	ot = 0
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(c)+308)))
	if ou&1 != 0 {
		goto fv
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ov = base.I32_extend16_s(ou)
	if ov < 0 {
		goto fw
	}
	ow = ov >> 5
fx:
	ox = ow
fy:
	DA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bP&2 != 0 {
		goto fz
	}
	oy = DA
fA:
	oz = ar >> 31 & ar
	oA = ar - oz
	if os < oA {
		goto fB
	}
	oB = oA
fC:
	if 3 <= y {
		goto fD
	}
	oC = 0
fE:
	m.StepsLeft = b - 1
	DB = Fn8759(m, c+304, ot, ox, oy, oz, oC)
	a = m.M
	b = m.StepsLeft
	aV = ot
	aW = 4
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 25837860
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if DW&4 == 0 {
		goto as
	}
	DX = *(*int32)(unsafe.Add(a, uint32(c)+144))
	pl = DX - 4
	DY = *(*int32)(unsafe.Add(a, uint32(pl)))
	pm = DY - 1
	*(*int32)(unsafe.Add(a, uint32(pl))) = pm
	if pm != 0 {
		goto as
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	pn = DZ - 4
	if pn == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, pn)
	a = m.M
	b = m.StepsLeft
as:
	po = c + 2416 + bK<<2
	fJ = *(*int32)(unsafe.Add(a, uint32(po)))
	if fJ != 0 {
		goto fF
	}
	pp = aW
fG:
	*(*int32)(unsafe.Add(a, uint32(po))) = pp
	if fJ != 0 {
		goto fH
	}
	ai = aV
fI:
	if az == 30 {
		goto G
	}
	D0 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(D0)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25837860
	pq = 1
	m.StepsLeft = b - 1
	Fn8545(m, c+128, c+1136, pq, pq, l5)
	a = m.M
	b = m.StepsLeft
	D1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < D1 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	pr = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(pr)
	D2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D2 == pr {
		goto fK
	}
fL:
	qb = c + 304
	*(*int32)(unsafe.Add(a, uint32(c)+2620)) = qb
	cD = c + 128
	qc = c + 2620
	aj = c - -64
	Eq = m.G0
	fX = Eq - 16
	m.G0 = fX
	Er = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < Er {
		goto at
	}
	if base.B2i32(qc == 0)&1|0 != 0 {
		goto au
	}
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(cD)+8)))
	cE = base.I32_extend16_s(qd)
	qe = qd & 17
	if qe != 0 {
		fY = 0
		goto b2
	}
	if cE&2 != 0 {
		fY = c + 138
		goto b2
	}
	Es = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	fY = Es
b2:
	Et = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if cE < 0 {
		goto fM
	}
	cF = cE >> 5
fN:
	if cF != 0 {
		goto fO
	}
fP:
	if qe != 0 {
		cG = 0
		goto b3
	}
	if cE&2 != 0 {
		cG = c + 138
		goto b3
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	cG = Ev
b3:
	if cF < 2 {
		goto at
	}
	fZ = 1
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qf = 1
	cH = fZ + qf
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(cG+fZ<<(uint(qf)%32)))))
	if uint32(f0) <= 255 {
		goto fR
	}
	qj = cG + cH<<1
	qk = f0 - 256
	m.StepsLeft = b - 1
	Ez = Fn8749(m, aj, qj, 0, qk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = qj
	cI = qk + cH
b4:
	if cI < cF {
		fZ = cI
		goto fQ
	}
at:
	m.G0 = fX + 16
	EA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < EA {
		goto fS
	}
	ql = 0
	m.StepsLeft = b - 1
	EB = Fn8750(m, qb, aj, ql)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj))) = 25837860
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if EC&4 == ql {
		goto av
	}
	ED = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qm = ED - 4
	EE = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = EE - 1
	*(*int32)(unsafe.Add(a, uint32(qm))) = qn
	if qn != 0 {
		goto av
	}
	EF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qo = EF - 4
	if qo == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, qo)
	a = m.M
	b = m.StepsLeft
av:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25837860
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if EG&4 == 0 {
		goto G
	}
	EH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	qp = EH - 4
	EI = *(*int32)(unsafe.Add(a, uint32(qp)))
	qq = EI - 1
	*(*int32)(unsafe.Add(a, uint32(qp))) = qq
	if qq != 0 {
		goto G
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(c)+148))
	qr = EJ - 4
	if qr == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, qr)
	a = m.M
	b = m.StepsLeft
G:
	if ce == 1 {
		goto H
	}
	EK = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(EK)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	qs = 0
	m.StepsLeft = b - 1
	f2 = Fn8750(m, c - -64, c+1200+nn, qs)
	a = m.M
	b = m.StepsLeft
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if EL&1 == qs {
		goto b5
	}
	qt = 0
	m.StepsLeft = b - 1
	EM = Fn8750(m, f2, c+1520, qt)
	a = m.M
	b = m.StepsLeft
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if EN&1 == qt {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
b5:
	EO = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(EO)
	qu = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = qu
	qv = 1
	m.StepsLeft = b - 1
	Fn8545(m, c+128, f2, qv, qv, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f2))) = qu
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if EP&4 == 0 {
		goto aw
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qw = EQ - 4
	ER = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = ER - 1
	*(*int32)(unsafe.Add(a, uint32(qw))) = qx
	if qx != 0 {
		goto aw
	}
	ES = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qy = ES - 4
	if qy == 25542640 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, qy)
	a = m.M
	b = m.StepsLeft
aw:
	ET = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ET {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	qz = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(qz)
	EU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if EU == qz {
		goto fU
	}
fV:
	rj = c + 304
	*(*int32)(unsafe.Add(a, uint32(c)+2620)) = rj
	cJ = c + 128
	rk = c + 2620
	ak = c - -64
	Fi = m.G0
	gg = Fi - 16
	m.G0 = gg
	Fj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < Fj {
		goto ax
	}
	if base.B2i32(rk == 0)&1|0 != 0 {
		goto ay
	}
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(cJ)+8)))
	cK = base.I32_extend16_s(rl)
	rm = rl & 17
	if rm != 0 {
		gh = 0
		goto b6
	}
	if cK&2 != 0 {
		gh = c + 138
		goto b6
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	gh = Fk
b6:
	Fl = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if cK < 0 {
		goto fW
	}
	cL = cK >> 5
fX:
	if cL != 0 {
		goto fY
	}
fZ:
	if rm != 0 {
		cM = 0
		goto b7
	}
	if cK&2 != 0 {
		cM = c + 138
		goto b7
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	cM = Fn
b7:
	if cL < 2 {
		goto ax
	}
	gi = 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = 1
	cN = gi + rn
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cM+gi<<(uint(rn)%32)))))
	if uint32(gj) <= 255 {
		goto f1
	}
	rr = cM + cN<<1
	rs = gj - 256
	m.StepsLeft = b - 1
	Fr = Fn8749(m, ak, rr, 0, rs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = rr
	cO = rs + cN
b8:
	if cO < cL {
		gi = cO
		goto f0
	}
ax:
	m.G0 = gg + 16
	Fs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < Fs {
		goto f2
	}
	rt = 0
	m.StepsLeft = b - 1
	Ft = Fn8750(m, rj, ak, rt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak))) = 25837860
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if Fu&4 == rt {
		goto az
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ru = Fv - 4
	Fw = *(*int32)(unsafe.Add(a, uint32(ru)))
	rv = Fw - 1
	*(*int32)(unsafe.Add(a, uint32(ru))) = rv
	if rv != 0 {
		goto az
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rw = Fx - 4
	if rw == 25542640 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, rw)
	a = m.M
	b = m.StepsLeft
az:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25837860
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if Fy&4 == 0 {
		goto H
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(c)+148))
	rx = Fz - 4
	FA = *(*int32)(unsafe.Add(a, uint32(rx)))
	ry = FA - 1
	*(*int32)(unsafe.Add(a, uint32(rx))) = ry
	if ry != 0 {
		goto H
	}
	FB = *(*int32)(unsafe.Add(a, uint32(c)+148))
	rz = FB - 4
	if rz == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, rz)
	a = m.M
	b = m.StepsLeft
H:
	FC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	rA = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if rA < 0 {
		goto f3
	}
	rB = rA >> 5
f4:
	if rB == 0 {
		goto f5
	}
	rC = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(rC)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 304
	cP = c + 2468
	rD = c - -64
	bW = c + 128
	FE = m.G0
	gl = FE - 16
	m.G0 = gl
	FF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < FF {
		goto aA
	}
	if base.B2i32(rD == 0)&1|0 != 0 {
		goto aB
	}
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(cP)+8)))
	cQ = base.I32_extend16_s(rE)
	rF = rE & 17
	if rF != 0 {
		gm = 0
		goto b9
	}
	if cQ&2 != 0 {
		gm = c + 2478
		goto b9
	}
	FG = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	gm = FG
b9:
	FH = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if cQ < 0 {
		goto f6
	}
	cR = cQ >> 5
f7:
	if cR != 0 {
		goto f8
	}
f9:
	if rF != 0 {
		cS = 0
		goto ca
	}
	if cQ&2 != 0 {
		cS = c + 2478
		goto ca
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	cS = FJ
ca:
	if cR < 2 {
		goto aA
	}
	gn = 1
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = 1
	cT = gn + rG
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(cS+gn<<(uint(rG)%32)))))
	if uint32(gp) <= 255 {
		goto gb
	}
	rK = cS + cT<<1
	rL = gp - 256
	m.StepsLeft = b - 1
	FN = Fn8749(m, bW, rK, 0, rL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = rK
	cU = rL + cT
cb:
	if cU < cR {
		gn = cU
		goto ga
	}
aA:
	m.G0 = gl + 16
	rM = 0
	m.StepsLeft = b - 1
	FO = Fn8750(m, x, bW, rM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW))) = 25837860
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if FP&4 == rM {
		goto I
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	rN = FQ - 4
	FR = *(*int32)(unsafe.Add(a, uint32(rN)))
	rO = FR - 1
	*(*int32)(unsafe.Add(a, uint32(rN))) = rO
	if rO != 0 {
		goto I
	}
	FS = *(*int32)(unsafe.Add(a, uint32(c)+144))
	rP = FS - 4
	if rP == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, rP)
	a = m.M
	b = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 25837860
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	if Gq&4 == 0 {
		a3 = ai
		goto J
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(c)+320))
	sf = Gr - 4
	Gs = *(*int32)(unsafe.Add(a, uint32(sf)))
	sg = Gs - 1
	*(*int32)(unsafe.Add(a, uint32(sf))) = sg
	if sg != 0 {
		a3 = ai
		goto J
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(c)+320))
	sh = Gt - 4
	if sh == 25542640 {
		a3 = ai
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, sh)
	a = m.M
	b = m.StepsLeft
	a3 = ai
J:
	si = 1
	sj = bK + si
	if sj != 8 {
		bK = sj
		bL = a3
		goto eU
	}
	aC = si
	aD = a3
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 25837860
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1076)))
	if Gu&4 == 0 {
		goto aC
	}
	Gv = *(*int32)(unsafe.Add(a, uint32(c)+1088))
	sk = Gv - 4
	Gw = *(*int32)(unsafe.Add(a, uint32(sk)))
	sl = Gw - 1
	*(*int32)(unsafe.Add(a, uint32(sk))) = sl
	if sl != 0 {
		goto aC
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(c)+1088))
	sm = Gx - 4
	if sm == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, sm)
	a = m.M
	b = m.StepsLeft
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+1008)) = 25837860
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1012)))
	if Gy&4 == 0 {
		goto aD
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	sn = Gz - 4
	GA = *(*int32)(unsafe.Add(a, uint32(sn)))
	so = GA - 1
	*(*int32)(unsafe.Add(a, uint32(sn))) = so
	if so != 0 {
		goto aD
	}
	GB = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	sp = GB - 4
	if sp == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, sp)
	a = m.M
	b = m.StepsLeft
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+944)) = 25837860
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+948)))
	if GC&4 == 0 {
		goto aE
	}
	GD = *(*int32)(unsafe.Add(a, uint32(c)+960))
	sq = GD - 4
	GE = *(*int32)(unsafe.Add(a, uint32(sq)))
	sr = GE - 1
	*(*int32)(unsafe.Add(a, uint32(sq))) = sr
	if sr != 0 {
		goto aE
	}
	GF = *(*int32)(unsafe.Add(a, uint32(c)+960))
	ss = GF - 4
	if ss == 25542640 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, ss)
	a = m.M
	b = m.StepsLeft
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+880)) = 25837860
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+884)))
	if GG&4 == 0 {
		goto aF
	}
	GH = *(*int32)(unsafe.Add(a, uint32(c)+896))
	st = GH - 4
	GI = *(*int32)(unsafe.Add(a, uint32(st)))
	su = GI - 1
	*(*int32)(unsafe.Add(a, uint32(st))) = su
	if su != 0 {
		goto aF
	}
	GJ = *(*int32)(unsafe.Add(a, uint32(c)+896))
	sv = GJ - 4
	if sv == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, sv)
	a = m.M
	b = m.StepsLeft
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = 25837860
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+820)))
	if GK&4 == 0 {
		goto aG
	}
	GL = *(*int32)(unsafe.Add(a, uint32(c)+832))
	sw = GL - 4
	GM = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = GM - 1
	*(*int32)(unsafe.Add(a, uint32(sw))) = sx
	if sx != 0 {
		goto aG
	}
	GN = *(*int32)(unsafe.Add(a, uint32(c)+832))
	sy = GN - 4
	if sy == 25542640 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, sy)
	a = m.M
	b = m.StepsLeft
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = 25837860
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+756)))
	if GO&4 == 0 {
		goto aH
	}
	GP = *(*int32)(unsafe.Add(a, uint32(c)+768))
	sz = GP - 4
	GQ = *(*int32)(unsafe.Add(a, uint32(sz)))
	sA = GQ - 1
	*(*int32)(unsafe.Add(a, uint32(sz))) = sA
	if sA != 0 {
		goto aH
	}
	GR = *(*int32)(unsafe.Add(a, uint32(c)+768))
	sB = GR - 4
	if sB == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, sB)
	a = m.M
	b = m.StepsLeft
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 25837860
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+692)))
	if GS&4 == 0 {
		goto aI
	}
	GT = *(*int32)(unsafe.Add(a, uint32(c)+704))
	sC = GT - 4
	GU = *(*int32)(unsafe.Add(a, uint32(sC)))
	sD = GU - 1
	*(*int32)(unsafe.Add(a, uint32(sC))) = sD
	if sD != 0 {
		goto aI
	}
	GV = *(*int32)(unsafe.Add(a, uint32(c)+704))
	sE = GV - 4
	if sE == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, sE)
	a = m.M
	b = m.StepsLeft
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 25837860
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+628)))
	if GW&4 == 0 {
		goto aJ
	}
	GX = *(*int32)(unsafe.Add(a, uint32(c)+640))
	sF = GX - 4
	GY = *(*int32)(unsafe.Add(a, uint32(sF)))
	sG = GY - 1
	*(*int32)(unsafe.Add(a, uint32(sF))) = sG
	if sG != 0 {
		goto aJ
	}
	GZ = *(*int32)(unsafe.Add(a, uint32(c)+640))
	sH = GZ - 4
	if sH == 25542640 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, sH)
	a = m.M
	b = m.StepsLeft
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 25837860
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+564)))
	if G1&4 == 0 {
		goto aK
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(c)+576))
	sI = G2 - 4
	G3 = *(*int32)(unsafe.Add(a, uint32(sI)))
	sJ = G3 - 1
	*(*int32)(unsafe.Add(a, uint32(sI))) = sJ
	if sJ != 0 {
		goto aK
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(c)+576))
	sK = G4 - 4
	if sK == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, sK)
	a = m.M
	b = m.StepsLeft
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 25837860
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if G5&4 == 0 {
		goto aL
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	sL = G6 - 4
	G7 = *(*int32)(unsafe.Add(a, uint32(sL)))
	sM = G7 - 1
	*(*int32)(unsafe.Add(a, uint32(sL))) = sM
	if sM != 0 {
		goto aL
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	sN = G8 - 4
	if sN == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, sN)
	a = m.M
	b = m.StepsLeft
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 25837860
	G9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if G9&4 == 0 {
		goto aM
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(c)+448))
	sO = Ha - 4
	Hb = *(*int32)(unsafe.Add(a, uint32(sO)))
	sP = Hb - 1
	*(*int32)(unsafe.Add(a, uint32(sO))) = sP
	if sP != 0 {
		goto aM
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(c)+448))
	sQ = Hc - 4
	if sQ == 25542640 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, sQ)
	a = m.M
	b = m.StepsLeft
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 25837860
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+372)))
	if Hd&4 == 0 {
		goto aN
	}
	He = *(*int32)(unsafe.Add(a, uint32(c)+384))
	sR = He - 4
	Hf = *(*int32)(unsafe.Add(a, uint32(sR)))
	sS = Hf - 1
	*(*int32)(unsafe.Add(a, uint32(sR))) = sS
	if sS != 0 {
		goto aN
	}
	Hg = *(*int32)(unsafe.Add(a, uint32(c)+384))
	sT = Hg - 4
	if sT == 25542640 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, sT)
	a = m.M
	b = m.StepsLeft
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+1136)) = 25837860
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1140)))
	if Hh&4 == 0 {
		bY = aC
		a4 = aD
		goto K
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(c)+1152))
	sU = Hi - 4
	Hj = *(*int32)(unsafe.Add(a, uint32(sU)))
	sV = Hj - 1
	*(*int32)(unsafe.Add(a, uint32(sU))) = sV
	if sV != 0 {
		bY = aC
		a4 = aD
		goto K
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(c)+1152))
	sW = Hk - 4
	if sW == 25542640 {
		bY = aC
		a4 = aD
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, sW)
	a = m.M
	b = m.StepsLeft
	bY = aC
	a4 = aD
K:
	*(*int32)(unsafe.Add(a, uint32(c)+1904)) = 25837860
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1908)))
	if Hl&4 == 0 {
		goto aO
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(c)+1920))
	sX = Hm - 4
	Hn = *(*int32)(unsafe.Add(a, uint32(sX)))
	sY = Hn - 1
	*(*int32)(unsafe.Add(a, uint32(sX))) = sY
	if sY != 0 {
		goto aO
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(c)+1920))
	sZ = Ho - 4
	if sZ == 25542640 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1062(m, sZ)
	a = m.M
	b = m.StepsLeft
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+1840)) = 25837860
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1844)))
	if Hp&4 == 0 {
		goto aP
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(c)+1856))
	s0 = Hq - 4
	Hr = *(*int32)(unsafe.Add(a, uint32(s0)))
	s1 = Hr - 1
	*(*int32)(unsafe.Add(a, uint32(s0))) = s1
	if s1 != 0 {
		goto aP
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(c)+1856))
	s2 = Hs - 4
	if s2 == 25542640 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, s2)
	a = m.M
	b = m.StepsLeft
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+1776)) = 25837860
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1780)))
	if Ht&4 == 0 {
		goto aQ
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(c)+1792))
	s3 = Hu - 4
	Hv = *(*int32)(unsafe.Add(a, uint32(s3)))
	s4 = Hv - 1
	*(*int32)(unsafe.Add(a, uint32(s3))) = s4
	if s4 != 0 {
		goto aQ
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(c)+1792))
	s5 = Hw - 4
	if s5 == 25542640 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, s5)
	a = m.M
	b = m.StepsLeft
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+1712)) = 25837860
	Hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1716)))
	if Hx&4 == 0 {
		goto aR
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	s6 = Hy - 4
	Hz = *(*int32)(unsafe.Add(a, uint32(s6)))
	s7 = Hz - 1
	*(*int32)(unsafe.Add(a, uint32(s6))) = s7
	if s7 != 0 {
		goto aR
	}
	HA = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	s8 = HA - 4
	if s8 == 25542640 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1062(m, s8)
	a = m.M
	b = m.StepsLeft
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+1648)) = 25837860
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1652)))
	if HB&4 == 0 {
		goto aS
	}
	HC = *(*int32)(unsafe.Add(a, uint32(c)+1664))
	s9 = HC - 4
	HD = *(*int32)(unsafe.Add(a, uint32(s9)))
	ta = HD - 1
	*(*int32)(unsafe.Add(a, uint32(s9))) = ta
	if ta != 0 {
		goto aS
	}
	HE = *(*int32)(unsafe.Add(a, uint32(c)+1664))
	tb = HE - 4
	if tb == 25542640 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn1062(m, tb)
	a = m.M
	b = m.StepsLeft
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+1584)) = 25837860
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1588)))
	if HF&4 == 0 {
		goto aT
	}
	HG = *(*int32)(unsafe.Add(a, uint32(c)+1600))
	tc = HG - 4
	HH = *(*int32)(unsafe.Add(a, uint32(tc)))
	td = HH - 1
	*(*int32)(unsafe.Add(a, uint32(tc))) = td
	if td != 0 {
		goto aT
	}
	HI = *(*int32)(unsafe.Add(a, uint32(c)+1600))
	te = HI - 4
	if te == 25542640 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1062(m, te)
	a = m.M
	b = m.StepsLeft
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = 25837860
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1524)))
	if HJ&4 == 0 {
		goto aU
	}
	HK = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	tf = HK - 4
	HL = *(*int32)(unsafe.Add(a, uint32(tf)))
	tg = HL - 1
	*(*int32)(unsafe.Add(a, uint32(tf))) = tg
	if tg != 0 {
		goto aU
	}
	HM = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	th = HM - 4
	if th == 25542640 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, th)
	a = m.M
	b = m.StepsLeft
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = 25837860
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1460)))
	if HN&4 == 0 {
		goto aV
	}
	HO = *(*int32)(unsafe.Add(a, uint32(c)+1472))
	ti = HO - 4
	HP = *(*int32)(unsafe.Add(a, uint32(ti)))
	tj = HP - 1
	*(*int32)(unsafe.Add(a, uint32(ti))) = tj
	if tj != 0 {
		goto aV
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(c)+1472))
	tk = HQ - 4
	if tk == 25542640 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn1062(m, tk)
	a = m.M
	b = m.StepsLeft
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = 25837860
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1396)))
	if HR&4 == 0 {
		goto aW
	}
	HS = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	tl = HS - 4
	HT = *(*int32)(unsafe.Add(a, uint32(tl)))
	tm = HT - 1
	*(*int32)(unsafe.Add(a, uint32(tl))) = tm
	if tm != 0 {
		goto aW
	}
	HU = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	tn = HU - 4
	if tn == 25542640 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn1062(m, tn)
	a = m.M
	b = m.StepsLeft
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = 25837860
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1332)))
	if HV&4 == 0 {
		goto aX
	}
	HW = *(*int32)(unsafe.Add(a, uint32(c)+1344))
	to = HW - 4
	HX = *(*int32)(unsafe.Add(a, uint32(to)))
	tp = HX - 1
	*(*int32)(unsafe.Add(a, uint32(to))) = tp
	if tp != 0 {
		goto aX
	}
	HY = *(*int32)(unsafe.Add(a, uint32(c)+1344))
	tq = HY - 4
	if tq == 25542640 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1062(m, tq)
	a = m.M
	b = m.StepsLeft
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = 25837860
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1268)))
	if HZ&4 == 0 {
		goto aY
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	tr = H0 - 4
	H1 = *(*int32)(unsafe.Add(a, uint32(tr)))
	ts = H1 - 1
	*(*int32)(unsafe.Add(a, uint32(tr))) = ts
	if ts != 0 {
		goto aY
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	tt = H2 - 4
	if tt == 25542640 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1062(m, tt)
	a = m.M
	b = m.StepsLeft
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = 25837860
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1204)))
	if H3&4 == 0 {
		goto aZ
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	tu = H4 - 4
	H5 = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = H5 - 1
	*(*int32)(unsafe.Add(a, uint32(tu))) = tv
	if tv != 0 {
		goto aZ
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	tw = H6 - 4
	if tw == 25542640 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, tw)
	a = m.M
	b = m.StepsLeft
aZ:
	gr = c + 2044
	*(*int32)(unsafe.Add(a, uint32(gr))) = 25879776
	al = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if al != 0 {
		goto gc
	}
gd:
	if bY == 0 {
		gD = c
		a8 = L
		a9 = N
		ba = aH
		goto bN
	}
	tE = aJ + 1
	tF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if tE < tF {
		bn = iH
		iA = tF
		aJ = tE
		bo = iI
		b5 = a4
		goto dM
	}
	i = c
	tG = L
	tH = N
	c0 = a4
	tI = aH
	goto du
dN:
	wt = *(*int32)(unsafe.Add(a, uint32(N)+8))
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if wu != 0 {
		goto ge
	}
	iB = wt
gf:
	wv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if ww != 0 {
		goto gg
	}
	iC = wv
gh:
	wx = *(*int32)(unsafe.Add(a, uint32(L)+64))
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	if wy != 0 {
		goto gi
	}
	iD = wx
gj:
	wz = *(*int32)(unsafe.Add(a, uint32(N)+64))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	if wA != 0 {
		goto gk
	}
	iE = wz
gl:
	iH = iE
	aL = iB
	s = iC
	iI = iD
	goto dS
ge:
	iB = bn
	goto gf
gg:
	iC = bo
	goto gh
gi:
	iD = bo
	goto gj
gk:
	iE = bn
	goto gl
dO:
	iF = bn
	goto dP
dQ:
	iG = bo
	goto dR
dT:
	m.StepsLeft = b - 1
	wI = Fn1018(m, dB)
	a = m.M
	b = m.StepsLeft
	iK = wI
	goto dU
d2:
	if iQ < -1 {
		aM = bq
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(ax)+10)) = uint8(bp)
	wK = br - dC
	*(*uint16)(unsafe.Add(a, uint32(ax)+8)) = uint16(wK)
	aa = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aa != 0 {
		goto gm
	}
gn:
	i7 = 1
	goto d3
gp:
	if b6 < br {
		dD = br
		iP = b6
		goto dW
	}
	aM = bq
	goto E
bU:
	goto gp
dY:
	iX = 0
	goto d1
gm:
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	iZ = 0
	if base.B2i32(dI == iZ)|base.B2i32(dI == 25542640) == iZ {
		goto gq
	}
gr:
	i0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if 0 < i0 {
		goto gs
	}
gt:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if wN == 0 {
		goto cc
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if i6 == 25542640 {
		goto cc
	}
	m.StepsLeft = b - 1
	Fn1062(m, i6)
	a = m.M
	b = m.StepsLeft
cc:
	if aa != 25542640 {
		goto gu
	}
gv:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 0
	goto gn
gq:
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
	goto gr
gs:
	i1 = 0
	dJ = i1
	i2 = i1
	i3 = i0
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(wL+dJ)))
	i4 = 0
	if base.B2i32(dK == i4)|base.B2i32(dK == 25542640) == i4 {
		goto gx
	}
	dL = i3
gy:
	i5 = i2 + 1
	if i5 < dL {
		dJ = dJ + 4
		i2 = i5
		i3 = dL
		goto gw
	}
	goto gt
gx:
	m.StepsLeft = b - 1
	Fn1062(m, dK)
	a = m.M
	b = m.StepsLeft
	wM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dL = wM
	goto gy
gu:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto gv
d4:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	*(*int32)(unsafe.Add(a, uint32(ax))) = 25879776
	ab = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ab != 0 {
		goto gz
	}
gA:
	gD = c
	a8 = L
	a9 = N
	ba = aH
	goto bN
gz:
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	i8 = 0
	if base.B2i32(dM == i8)|base.B2i32(dM == 25542640) == i8 {
		goto gB
	}
gC:
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if 0 < i9 {
		goto gD
	}
gE:
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if wQ == 0 {
		goto cd
	}
	je = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if je == 25542640 {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn1062(m, je)
	a = m.M
	b = m.StepsLeft
cd:
	if ab != 25542640 {
		goto gF
	}
gG:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 0
	goto gA
gB:
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
	goto gC
gD:
	dN = 0
	ja = i9
	jb = 0
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(wO+dN)))
	jc = 0
	if base.B2i32(dO == jc)|base.B2i32(dO == 25542640) == jc {
		goto gI
	}
	dP = ja
gJ:
	jd = jb + 1
	if jd < dP {
		dN = dN + 4
		ja = dP
		jb = jd
		goto gH
	}
	goto gE
gI:
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
	wP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dP = wP
	goto gJ
gF:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto gG
d5:
	jg = wS
	goto d6
d7:
	cd = 8637602
	goto al
d8:
	bs = 8637602
	goto bV
ea:
	bs = 8637602
	goto bV
eb:
	jj = ca
	goto ec
ed:
	jk = dR + 1
	goto ee
ef:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = iz
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(dS)
	g = c + 128
	bt = 8456984
	aN = 14
	dT = m.G0
	P = dT + -64
	m.G0 = P
	w1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if dS < w1 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+52))
	jq = dU + bu
	if jq == bt {
		goto gK
	}
	if base.B2i32(uint32(bt) < uint32(dU))|base.B2i32(uint32(jq) <= uint32(bt)) != 0 {
		goto ce
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aN < w4-bu {
		goto ce
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = dV
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(P)+16)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dT + -47
	m.StepsLeft = b - 1
	w5 = Fn8440(m, dT+-56, bt, aN, l5)
	a = m.M
	b = m.StepsLeft
	w6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	w7 = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	w8 = Fn8440(m, g, w6, w7, l5)
	a = m.M
	b = m.StepsLeft
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if w9 == dV {
		goto l
	}
	js = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if js == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, js)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = P - -64
	gJ = base.I64_extend_i32_s(ce)
	if gJ < 0 {
		goto gL
	}
	if gJ == 0 {
		goto gM
	}
gN:
	da = gJ
	dW = 0
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if da == 0 {
		goto gP
	}
	uy = base.I64_div_s(da, int64(10))
	xo = *(*int32)(unsafe.Add(a, uint32(g)+52))
	m.StepsLeft = b - 1
	xp = Fn8438(m, g, xo+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if xp != 0 {
		goto gQ
	}
gR:
	xv = *(*int32)(unsafe.Add(a, uint32(l5)))
	if xv <= 0 {
		da = uy
		dW = dW - 1
		goto gO
	}
z:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+1144)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+1136)) = 25885224
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1204)))
	*(*int32)(unsafe.Add(a, uint32(c)+1148)) = c + 1200
	if xF&4 == 0 {
		goto a0
	}
	xG = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	jK = xG - 4
	xH = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = xH - 1
	*(*int32)(unsafe.Add(a, uint32(jK))) = jL
	if jL != 0 {
		goto a0
	}
	xI = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	jM = xI - 4
	if jM == 25542640 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1062(m, jM)
	a = m.M
	b = m.StepsLeft
a0:
	xJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1204)) = uint16(xJ)
	*(*int64)(unsafe.Add(a, uint32(c)+1212)) = 0
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1268)))
	if xK&4 == 0 {
		goto a1
	}
	xL = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	jN = xL - 4
	xM = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = xM - 1
	*(*int32)(unsafe.Add(a, uint32(jN))) = jO
	if jO != 0 {
		goto a1
	}
	xN = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	jP = xN - 4
	if jP == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
a1:
	xO = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1268)) = uint16(xO)
	*(*int64)(unsafe.Add(a, uint32(c)+1276)) = 0
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1332)))
	if xP&4 == 0 {
		goto a2
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+1344))
	jQ = xQ - 4
	xR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = xR - 1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	if jR != 0 {
		goto a2
	}
	xS = *(*int32)(unsafe.Add(a, uint32(c)+1344))
	jS = xS - 4
	if jS == 25542640 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1062(m, jS)
	a = m.M
	b = m.StepsLeft
a2:
	xT = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(xT)
	*(*int64)(unsafe.Add(a, uint32(c)+1340)) = 0
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1396)))
	if xU&4 == 0 {
		goto a3
	}
	xV = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	jT = xV - 4
	xW = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = xW - 1
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	if jU != 0 {
		goto a3
	}
	xX = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	jV = xX - 4
	if jV == 25542640 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, jV)
	a = m.M
	b = m.StepsLeft
a3:
	xY = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(xY)
	*(*int64)(unsafe.Add(a, uint32(c)+1404)) = 0
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1460)))
	if xZ&4 == 0 {
		goto a4
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+1472))
	jW = x0 - 4
	x1 = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = x1 - 1
	*(*int32)(unsafe.Add(a, uint32(jW))) = jX
	if jX != 0 {
		goto a4
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+1472))
	jY = x2 - 4
	if jY == 25542640 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn1062(m, jY)
	a = m.M
	b = m.StepsLeft
a4:
	x3 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(x3)
	*(*int64)(unsafe.Add(a, uint32(c)+1468)) = 0
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1524)))
	if x4&4 == 0 {
		goto a5
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	jZ = x5 - 4
	x6 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = x6 - 1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j0
	if j0 != 0 {
		goto a5
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	j1 = x7 - 4
	if j1 == 25542640 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn1062(m, j1)
	a = m.M
	b = m.StepsLeft
a5:
	x8 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(x8)
	*(*int64)(unsafe.Add(a, uint32(c)+1532)) = 0
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1588)))
	if x9&4 == 0 {
		goto a6
	}
	ya = *(*int32)(unsafe.Add(a, uint32(c)+1600))
	j2 = ya - 4
	yb = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = yb - 1
	*(*int32)(unsafe.Add(a, uint32(j2))) = j3
	if j3 != 0 {
		goto a6
	}
	yc = *(*int32)(unsafe.Add(a, uint32(c)+1600))
	j4 = yc - 4
	if j4 == 25542640 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, j4)
	a = m.M
	b = m.StepsLeft
a6:
	yd = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1588)) = uint16(yd)
	*(*int64)(unsafe.Add(a, uint32(c)+1596)) = 0
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1652)))
	if ye&4 == 0 {
		goto a7
	}
	yf = *(*int32)(unsafe.Add(a, uint32(c)+1664))
	j5 = yf - 4
	yg = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = yg - 1
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	if j6 != 0 {
		goto a7
	}
	yh = *(*int32)(unsafe.Add(a, uint32(c)+1664))
	j7 = yh - 4
	if j7 == 25542640 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn1062(m, j7)
	a = m.M
	b = m.StepsLeft
a7:
	yi = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1652)) = uint16(yi)
	*(*int64)(unsafe.Add(a, uint32(c)+1660)) = 0
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1716)))
	if yj&4 == 0 {
		goto a8
	}
	yk = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	j8 = yk - 4
	yl = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = yl - 1
	*(*int32)(unsafe.Add(a, uint32(j8))) = j9
	if j9 != 0 {
		goto a8
	}
	ym = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	ka = ym - 4
	if ka == 25542640 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn1062(m, ka)
	a = m.M
	b = m.StepsLeft
a8:
	yn = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1716)) = uint16(yn)
	*(*int64)(unsafe.Add(a, uint32(c)+1724)) = 0
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1780)))
	if yo&4 == 0 {
		goto a9
	}
	yp = *(*int32)(unsafe.Add(a, uint32(c)+1792))
	kb = yp - 4
	yq = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = yq - 1
	*(*int32)(unsafe.Add(a, uint32(kb))) = kc
	if kc != 0 {
		goto a9
	}
	yr = *(*int32)(unsafe.Add(a, uint32(c)+1792))
	kd = yr - 4
	if kd == 25542640 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1062(m, kd)
	a = m.M
	b = m.StepsLeft
a9:
	ys = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1780)) = uint16(ys)
	*(*int64)(unsafe.Add(a, uint32(c)+1788)) = 0
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1844)))
	if yt&4 == 0 {
		goto ba
	}
	yu = *(*int32)(unsafe.Add(a, uint32(c)+1856))
	ke = yu - 4
	yv = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = yv - 1
	*(*int32)(unsafe.Add(a, uint32(ke))) = kf
	if kf != 0 {
		goto ba
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c)+1856))
	kg = yw - 4
	if kg == 25542640 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1062(m, kg)
	a = m.M
	b = m.StepsLeft
ba:
	yx = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1844)) = uint16(yx)
	*(*int64)(unsafe.Add(a, uint32(c)+1852)) = 0
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1908)))
	if yy&4 == 0 {
		goto bb
	}
	yz = *(*int32)(unsafe.Add(a, uint32(c)+1920))
	kh = yz - 4
	yA = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = yA - 1
	*(*int32)(unsafe.Add(a, uint32(kh))) = ki
	if ki != 0 {
		goto bb
	}
	yB = *(*int32)(unsafe.Add(a, uint32(c)+1920))
	kj = yB - 4
	if kj == 25542640 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1062(m, kj)
	a = m.M
	b = m.StepsLeft
bb:
	yC = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+1908)) = uint16(yC)
	*(*int64)(unsafe.Add(a, uint32(c)+1916)) = 0
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	switch yD {
	case 0:
		dZ = 8637602
		goto bc
	case 1:
		goto gS
	case 2:
		goto gT
	default:
		goto T
	}
gK:
	w2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(w2-bu <= aN) {
		jr = aN + bu
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = jr
		w3 = 0
		*(*uint8)(unsafe.Add(a, uint32(jr+dU))) = uint8(w3)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto l
ce:
	jt = 0
	m.StepsLeft = b - 1
	xa = Fn8438(m, g, bu+15, jt, l5)
	a = m.M
	b = m.StepsLeft
	if xa == jt {
		goto l
	}
	xb = *(*int32)(unsafe.Add(a, uint32(g)))
	xc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, xb+xc, bt, aN)
	xd = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ju = xd + aN
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ju
	xe = *(*int32)(unsafe.Add(a, uint32(g)))
	xf = 0
	*(*uint8)(unsafe.Add(a, uint32(xe+ju))) = uint8(xf)
	goto l
gP:
	jB = *(*int32)(unsafe.Add(a, uint32(g)+52))
	jC = dW + jB
	jD = jB - 1
	if jD <= jC {
		goto z
	}
	dX = jC
	dY = jD
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(g)))
	jF = jE + dX
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	jG = jE + dY
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	*(*uint8)(unsafe.Add(a, uint32(jF))) = uint8(xE)
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(xD)
	jH = 1
	jI = dX + jH
	jJ = dY - jH
	if jI < jJ {
		dX = jI
		dY = jJ
		goto gU
	}
	goto z
gM:
	xw = *(*int32)(unsafe.Add(a, uint32(g)+52))
	jz = 0
	m.StepsLeft = b - 1
	xx = Fn8438(m, g, xw+2, jz, l5)
	a = m.M
	b = m.StepsLeft
	if xx == jz {
		goto z
	}
	jA = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = jA + 1
	xy = *(*int32)(unsafe.Add(a, uint32(g)))
	xz = 48
	*(*uint8)(unsafe.Add(a, uint32(jA+xy))) = uint8(xz)
	xA = *(*int32)(unsafe.Add(a, uint32(g)))
	xB = *(*int32)(unsafe.Add(a, uint32(g)+52))
	xC = 0
	*(*uint8)(unsafe.Add(a, uint32(xA+xB))) = uint8(xC)
	goto z
gL:
	xg = *(*int32)(unsafe.Add(a, uint32(g)+52))
	m.StepsLeft = b - 1
	xh = Fn8438(m, g, xg+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if xh != 0 {
		goto gV
	}
gW:
	xn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if xn <= 0 {
		goto gN
	}
	goto z
gV:
	jv = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = jv + 1
	xi = *(*int32)(unsafe.Add(a, uint32(g)))
	xj = 45
	*(*uint8)(unsafe.Add(a, uint32(jv+xi))) = uint8(xj)
	xk = *(*int32)(unsafe.Add(a, uint32(g)))
	xl = *(*int32)(unsafe.Add(a, uint32(g)+52))
	xm = 0
	*(*uint8)(unsafe.Add(a, uint32(xk+xl))) = uint8(xm)
	goto gW
gQ:
	jw = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = jw + 1
	xq = *(*int32)(unsafe.Add(a, uint32(g)))
	jx = base.I32_wrap_i64(da - uy*10)
	jy = jx >> 31
	xr = jx ^ jy - jy + 48
	*(*uint8)(unsafe.Add(a, uint32(jw+xq))) = uint8(xr)
	xs = *(*int32)(unsafe.Add(a, uint32(g)))
	xt = *(*int32)(unsafe.Add(a, uint32(g)+52))
	xu = 0
	*(*uint8)(unsafe.Add(a, uint32(xs+xt))) = uint8(xu)
	goto gR
bc:
	d0 = 0
	m.StepsLeft = b - 1
	z = Fn8848(m, d0, 8422077, dZ, d0, l5)
	a = m.M
	b = m.StepsLeft
	yF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d0 < yF {
		goto bd
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = c + 377
	*(*uint16)(unsafe.Add(a, uint32(c)+376)) = uint16(d1)
	F = c + 368
	bv = 8433777
	aO = 5
	d2 = m.G0
	Q = d2 + -64
	m.G0 = Q
	yG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d1 < yG {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+52))
	km = d3 + bw
	if km == bv {
		goto gX
	}
	if base.B2i32(uint32(bv) < uint32(d3))|base.B2i32(uint32(km) <= uint32(bv)) != 0 {
		goto cf
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aO < yJ-bw {
		goto cf
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = d4
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Q)+16)) = uint16(d4)
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = d2 + -47
	m.StepsLeft = b - 1
	yK = Fn8440(m, d2+-56, bv, aO, l5)
	a = m.M
	b = m.StepsLeft
	yL = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	yM = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	m.StepsLeft = b - 1
	yN = Fn8440(m, F, yL, yM, l5)
	a = m.M
	b = m.StepsLeft
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if yO == d4 {
		goto m
	}
	ko = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ko == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, ko)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = Q - -64
	yV = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch yV {
	case 0:
		an = 8401862
		bx = 6
		goto cg
	case 1:
		goto gY
	default:
	}
gZ:
	o = c + 368
	bz = 8579116
	aP = 1
	d8 = m.G0
	T = d8 + -64
	m.G0 = T
	zc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < zc {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+52))
	ky = d9 + bA
	if ky == bz {
		goto g0
	}
	if base.B2i32(uint32(bz) < uint32(d9))|base.B2i32(uint32(ky) <= uint32(bz)) != 0 {
		goto ch
	}
	zf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aP < zf-bA {
		goto ch
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = ea
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d8 + -47
	m.StepsLeft = b - 1
	zg = Fn8440(m, d8+-56, bz, aP, l5)
	a = m.M
	b = m.StepsLeft
	zh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	zi = *(*int32)(unsafe.Add(a, uint32(T)+60))
	m.StepsLeft = b - 1
	zj = Fn8440(m, o, zh, zi, l5)
	a = m.M
	b = m.StepsLeft
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if zk == ea {
		goto n
	}
	kA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if kA == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, kA)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = T - -64
	eb = m.G0
	U = eb + -64
	m.G0 = U
	zr = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < zr {
		goto h
	}
	kD = 0
	if ay|base.B2i32(cf == kD) != 0 {
		goto g1
	}
	kE = kD
g2:
	if kE == 0 {
		goto g3
	}
	if cf < 0 {
		goto g4
	}
	V = cf
g5:
	if V <= 0 {
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+52))
	kF = ec + bB
	if kF == ay {
		goto g6
	}
	if base.B2i32(uint32(ay) < uint32(ec))|base.B2i32(uint32(kF) <= uint32(ay)) != 0 {
		goto ci
	}
	zv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if V < zv-bB {
		goto ci
	}
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(U)+60)) = ed
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(U)+16)) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = eb + -47
	m.StepsLeft = b - 1
	zw = Fn8440(m, eb+-56, ay, V, l5)
	a = m.M
	b = m.StepsLeft
	zx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	zy = *(*int32)(unsafe.Add(a, uint32(U)+60))
	m.StepsLeft = b - 1
	zz = Fn8440(m, o, zx, zy, l5)
	a = m.M
	b = m.StepsLeft
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if zA == ed {
		goto h
	}
	kH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if kH == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, kH)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = U - -64
	zH = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = zH
	ee = *(*int32)(unsafe.Add(a, uint32(c)+368))
	bC = c + 304
	zI = m.G0
	t = zI - 144
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c + 1136
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25839704
	zJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 0 < zJ {
		goto L
	}
	if ee == 0 {
		goto g7
	}
	kK = t + 32
	base.MemoryFill(m, kK, int32(0), int32(112))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if zK != 0 {
		goto g8
	}
	kL = z
g9:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, kL, t+12, t+4, bC)
	a = m.M
	b = m.StepsLeft
ha:
	kM = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if kM != 0 {
		goto hb
	}
hc:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+40))
	kO = 0
	if base.B2i32(ef == kO)|base.B2i32(ef == 25542640) == kO {
		goto hd
	}
he:
	ch = *(*int32)(unsafe.Add(a, uint32(t)+48))
	kP = 0
	if base.B2i32(ch == 25542640)|base.B2i32(ch == kP)|base.B2i32(ch == t+52) == kP {
		goto hf
	}
hg:
	zO = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if zO != 19700503 {
		goto L
	}
	zP = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if zP != 19641227 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, t+32)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = t + 144
	zQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if zQ == 1 {
		goto hh
	}
hi:
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+376)))
	if zS == 0 {
		goto bd
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if kQ == 25542640 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1062(m, kQ)
	a = m.M
	b = m.StepsLeft
bd:
	if z == 0 {
		goto be
	}
	kR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if kR != 0 {
		goto hj
	}
hk:
	eg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kT = 0
	if base.B2i32(eg == kT)|base.B2i32(eg == 25542640) == kT {
		goto hl
	}
hm:
	cj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	kU = 0
	if base.B2i32(cj == 25542640)|base.B2i32(cj == kU)|base.B2i32(cj == z+20) == kU {
		goto hn
	}
ho:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = kV
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = kV
	zU = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if base.B2i32(z == 25542640)|base.B2i32(zU != 19700503) != 0 {
		goto be
	}
	zV = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if zV != 19641227 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
be:
	eh = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < eh {
		goto hp
	}
	zW = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 1
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if zX != 0 {
		goto hq
	}
	kW = zW
hr:
	ei = kW
cj:
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if zY == 0 {
		goto ck
	}
	kX = *(*int32)(unsafe.Add(a, uint32(g)))
	if kX == 25542640 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn1062(m, kX)
	a = m.M
	b = m.StepsLeft
ck:
	kY = 0
	if kY < eh {
		bY = kY
		a4 = b5
		goto K
	}
	kZ = ei
	goto eg
gS:
	dZ = dA
	goto bc
gT:
	yE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kk = *(*int32)(unsafe.Add(a, uint32(yE)+4))
	if kk != 0 {
		goto hs
	}
	kl = 8637602
ht:
	dZ = kl
	goto bc
hs:
	kl = kk
	goto ht
gX:
	yH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if !(yH-bw <= aO) {
		kn = aO + bw
		*(*int32)(unsafe.Add(a, uint32(F)+52)) = kn
		yI = 0
		*(*uint8)(unsafe.Add(a, uint32(kn+d3))) = uint8(yI)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto m
cf:
	kp = 0
	m.StepsLeft = b - 1
	yP = Fn8438(m, F, bw+6, kp, l5)
	a = m.M
	b = m.StepsLeft
	if yP == kp {
		goto m
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(F)))
	yR = *(*int32)(unsafe.Add(a, uint32(F)+52))
	base.MemoryCopy(m, yQ+yR, bv, aO)
	yS = *(*int32)(unsafe.Add(a, uint32(F)+52))
	kq = yS + aO
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = kq
	yT = *(*int32)(unsafe.Add(a, uint32(F)))
	yU = 0
	*(*uint8)(unsafe.Add(a, uint32(yT+kq))) = uint8(yU)
	goto m
cg:
	G = c + 368
	d5 = m.G0
	R = d5 + -64
	m.G0 = R
	yW = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < yW {
		goto i
	}
	kr = 0
	if an|base.B2i32(bx == kr) != 0 {
		goto hu
	}
	ks = kr
hv:
	if ks == 0 {
		goto hw
	}
	if bx < 0 {
		goto hx
	}
	S = bx
hy:
	if S <= 0 {
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(G)))
	by = *(*int32)(unsafe.Add(a, uint32(G)+52))
	kt = d6 + by
	if kt == an {
		goto hz
	}
	if base.B2i32(uint32(an) < uint32(d6))|base.B2i32(uint32(kt) <= uint32(an)) != 0 {
		goto cl
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if S < y0-by {
		goto cl
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = d7
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(d7)
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d5 + -47
	m.StepsLeft = b - 1
	y1 = Fn8440(m, d5+-56, an, S, l5)
	a = m.M
	b = m.StepsLeft
	y2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	y3 = *(*int32)(unsafe.Add(a, uint32(R)+60))
	m.StepsLeft = b - 1
	y4 = Fn8440(m, G, y2, y3, l5)
	a = m.M
	b = m.StepsLeft
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if y5 == d7 {
		goto i
	}
	kv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if kv == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, kv)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = R - -64
	goto gZ
gY:
	an = 8408984
	bx = 5
	goto cg
hu:
	ks = base.B2i32(-1 <= bx)
	goto hv
hw:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto i
hx:
	m.StepsLeft = b - 1
	yX = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	S = yX
	goto hy
hz:
	yY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if !(yY-by <= S) {
		ku = S + by
		*(*int32)(unsafe.Add(a, uint32(G)+52)) = ku
		yZ = 0
		*(*uint8)(unsafe.Add(a, uint32(ku+d6))) = uint8(yZ)
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto i
cl:
	kw = 0
	m.StepsLeft = b - 1
	y6 = Fn8438(m, G, S+by+1, kw, l5)
	a = m.M
	b = m.StepsLeft
	if y6 == kw {
		goto i
	}
	if S != 0 {
		goto hA
	}
hB:
	y9 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	kx = y9 + S
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = kx
	za = *(*int32)(unsafe.Add(a, uint32(G)))
	zb = 0
	*(*uint8)(unsafe.Add(a, uint32(za+kx))) = uint8(zb)
	goto i
hA:
	y7 = *(*int32)(unsafe.Add(a, uint32(G)))
	y8 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	base.MemoryCopy(m, y7+y8, an, S)
	goto hB
g0:
	zd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(zd-bA <= aP) {
		kz = aP + bA
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = kz
		ze = 0
		*(*uint8)(unsafe.Add(a, uint32(kz+d9))) = uint8(ze)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto n
ch:
	kB = 0
	m.StepsLeft = b - 1
	zl = Fn8438(m, o, bA+2, kB, l5)
	a = m.M
	b = m.StepsLeft
	if zl == kB {
		goto n
	}
	zm = *(*int32)(unsafe.Add(a, uint32(o)))
	zn = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, zm+zn, bz, aP)
	zo = *(*int32)(unsafe.Add(a, uint32(o)+52))
	kC = zo + aP
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = kC
	zp = *(*int32)(unsafe.Add(a, uint32(o)))
	zq = 0
	*(*uint8)(unsafe.Add(a, uint32(zp+kC))) = uint8(zq)
	goto n
g1:
	kE = base.B2i32(-1 <= cf)
	goto g2
g3:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto h
g4:
	m.StepsLeft = b - 1
	zs = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	V = zs
	goto g5
g6:
	zt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(zt-bB <= V) {
		kG = V + bB
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = kG
		zu = 0
		*(*uint8)(unsafe.Add(a, uint32(kG+ec))) = uint8(zu)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto h
ci:
	kI = 0
	m.StepsLeft = b - 1
	zB = Fn8438(m, o, V+bB+1, kI, l5)
	a = m.M
	b = m.StepsLeft
	if zB == kI {
		goto h
	}
	if V != 0 {
		goto hC
	}
hD:
	zE = *(*int32)(unsafe.Add(a, uint32(o)+52))
	kJ = zE + V
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = kJ
	zF = *(*int32)(unsafe.Add(a, uint32(o)))
	zG = 0
	*(*uint8)(unsafe.Add(a, uint32(zF+kJ))) = uint8(zG)
	goto h
hC:
	zC = *(*int32)(unsafe.Add(a, uint32(o)))
	zD = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, zC+zD, ay, V)
	goto hD
g7:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1
	goto L
g8:
	m.StepsLeft = b - 1
	zL = Fn8850(m, z, ee, kK, bC)
	a = m.M
	b = m.StepsLeft
	zM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 0 < zM {
		goto ha
	}
	kL = zL
	goto g9
hb:
	cg = kM
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zN = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	*(*int32)(unsafe.Add(a, uint32(cg)+64)) = zN - 1
	kN = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if kN != 0 {
		cg = kN
		goto hE
	}
	goto hc
hd:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	goto he
hf:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto hg
hh:
	zR = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(l5))) = zR
	goto hi
hj:
	ci = kR
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zT = *(*int32)(unsafe.Add(a, uint32(ci)+64))
	*(*int32)(unsafe.Add(a, uint32(ci)+64)) = zT - 1
	kS = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if kS != 0 {
		ci = kS
		goto hF
	}
	goto hk
hl:
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	goto hm
hn:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto ho
hp:
	if base.B2i32(eh != 17)|base.B2i32(ce < 4) != 0 {
		ei = aL
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	ei = aL
	goto cj
hq:
	kW = aL
	goto hr
eh:
	db = 1024
	goto ei
en:
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	k8 = ej + k7
	k9 = k7 - 1
	if k9 <= k8 {
		goto v
	}
	ek = k8
	el = k9
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = *(*int32)(unsafe.Add(a, uint32(d)))
	lb = la + ek
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	lc = la + el
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(lc))))
	*(*uint8)(unsafe.Add(a, uint32(lb))) = uint8(Aq)
	*(*uint8)(unsafe.Add(a, uint32(lc))) = uint8(Ap)
	ld = 1
	le = ek + ld
	lf = el - ld
	if le < lf {
		ek = le
		el = lf
		goto hG
	}
	goto v
ek:
	Ai = *(*int32)(unsafe.Add(a, uint32(d)+52))
	k5 = 0
	m.StepsLeft = b - 1
	Aj = Fn8438(m, d, Ai+2, k5, l5)
	a = m.M
	b = m.StepsLeft
	if Aj == k5 {
		goto v
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k6 + 1
	Ak = *(*int32)(unsafe.Add(a, uint32(d)))
	Al = 48
	*(*uint8)(unsafe.Add(a, uint32(k6+Ak))) = uint8(Al)
	Am = *(*int32)(unsafe.Add(a, uint32(d)))
	An = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Ao = 0
	*(*uint8)(unsafe.Add(a, uint32(Am+An))) = uint8(Ao)
	goto v
ej:
	z2 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	z3 = Fn8438(m, d, z2+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if z3 != 0 {
		goto hH
	}
hI:
	z9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if z9 <= 0 {
		goto el
	}
	goto v
hH:
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k1 + 1
	z4 = *(*int32)(unsafe.Add(a, uint32(d)))
	z5 = 45
	*(*uint8)(unsafe.Add(a, uint32(k1+z4))) = uint8(z5)
	z6 = *(*int32)(unsafe.Add(a, uint32(d)))
	z7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z8 = 0
	*(*uint8)(unsafe.Add(a, uint32(z6+z7))) = uint8(z8)
	goto hI
eo:
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k2 + 1
	Ac = *(*int32)(unsafe.Add(a, uint32(d)))
	k3 = base.I32_wrap_i64(dc - uz*10)
	k4 = k3 >> 31
	Ad = k3 ^ k4 - k4 + 48
	*(*uint8)(unsafe.Add(a, uint32(k2+Ac))) = uint8(Ad)
	Ae = *(*int32)(unsafe.Add(a, uint32(d)))
	Af = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Ag = 0
	*(*uint8)(unsafe.Add(a, uint32(Ae+Af))) = uint8(Ag)
	goto ep
ao:
	eu = et
	goto bZ
bW:
	if ao <= 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	eq = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		goto cm
	}
	if em < 0 {
		goto cn
	}
	if ck < aQ {
		goto hJ
	}
	er = aQ
hK:
	if er < ao {
		goto hL
	}
	es = ao
hM:
	if es == 0 {
		goto cn
	}
	Av = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, eq, Av, es)
cn:
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Aw == 0 {
		goto co
	}
	lj = *(*int32)(unsafe.Add(a, uint32(d)))
	if lj == 25542640 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn1062(m, lj)
	a = m.M
	b = m.StepsLeft
co:
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(lk)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(d))) = eq
	eu = lk
	goto bZ
eq:
	eo = ck
	goto er
es:
	ep = eo
	goto et
cm:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	et = 0
	goto ao
hJ:
	er = ck
	goto hK
hL:
	es = er
	goto hM
eu:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ll + 1
	Ax = *(*int32)(unsafe.Add(a, uint32(d)))
	Ay = 112
	*(*uint8)(unsafe.Add(a, uint32(ll+Ax))) = uint8(Ay)
	Az = *(*int32)(unsafe.Add(a, uint32(d)))
	AA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	AB = 0
	*(*uint8)(unsafe.Add(a, uint32(Az+AA))) = uint8(AB)
	goto ev
ew:
	lm = 60
	goto ex
eC:
	lt = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lu = ev + lt
	lv = lt - 1
	if lv <= lu {
		goto w
	}
	ew = lu
	ex = lv
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = *(*int32)(unsafe.Add(a, uint32(d)))
	lx = lw + ew
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	ly = lw + ex
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	*(*uint8)(unsafe.Add(a, uint32(lx))) = uint8(A0)
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(AZ)
	lz = 1
	lA = ew + lz
	lB = ex - lz
	if lA < lB {
		ew = lA
		ex = lB
		goto hN
	}
	goto w
ez:
	AS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lr = 0
	m.StepsLeft = b - 1
	AT = Fn8438(m, d, AS+2, lr, l5)
	a = m.M
	b = m.StepsLeft
	if AT == lr {
		goto w
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ls + 1
	AU = *(*int32)(unsafe.Add(a, uint32(d)))
	AV = 48
	*(*uint8)(unsafe.Add(a, uint32(ls+AU))) = uint8(AV)
	AW = *(*int32)(unsafe.Add(a, uint32(d)))
	AX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	AY = 0
	*(*uint8)(unsafe.Add(a, uint32(AW+AX))) = uint8(AY)
	goto w
ey:
	AC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	AD = Fn8438(m, d, AC+2, 0, l5)
	a = m.M
	b = m.StepsLeft
	if AD != 0 {
		goto hO
	}
hP:
	AJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if AJ <= 0 {
		goto eA
	}
	goto w
hO:
	ln = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ln + 1
	AE = *(*int32)(unsafe.Add(a, uint32(d)))
	AF = 45
	*(*uint8)(unsafe.Add(a, uint32(ln+AE))) = uint8(AF)
	AG = *(*int32)(unsafe.Add(a, uint32(d)))
	AH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	AI = 0
	*(*uint8)(unsafe.Add(a, uint32(AG+AH))) = uint8(AI)
	goto hP
eD:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lo + 1
	AM = *(*int32)(unsafe.Add(a, uint32(d)))
	lp = base.I32_wrap_i64(dd - uA*10)
	lq = lp >> 31
	AN = lp ^ lq - lq + 48
	*(*uint8)(unsafe.Add(a, uint32(lo+AM))) = uint8(AN)
	AO = *(*int32)(unsafe.Add(a, uint32(d)))
	AP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	AQ = 0
	*(*uint8)(unsafe.Add(a, uint32(AO+AP))) = uint8(AQ)
	goto eE
eF:
	I9 = *(*int64)(unsafe.Add(a, uint32(c)+380))
	*(*int64)(unsafe.Add(a, uint32(c)+1148)) = I9
	if 0 <= ez {
		goto x
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	*(*int32)(unsafe.Add(a, uint32(c)+1144)) = A5
	goto x
eG:
	base.MemoryCopy(m, c+1142, c+374, lF)
	goto eH
eI:
	eB = lM
	goto eJ
eK:
	m.StepsLeft = b - 1
	X = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto hQ
	}
hR:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = X
	goto eL
hQ:
	Jb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = Jb
	lN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = lO
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(Bg)
	if lN == cl {
		goto hS
	}
	Bh = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(Bh)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cl
cp:
	Bi = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = Bi
	Jc = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(X)+56)) = Jc
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = lR
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = lR
	goto hR
hS:
	lP = X + 20
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = lP
	lQ = lO << 2
	if lQ == 0 {
		goto cp
	}
	base.MemoryCopy(m, lP, cl, lQ)
	goto cp
eM:
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	goto eN
eO:
	lU = 0
	eD = lU
	lV = lT
	lW = lU
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(Bj+eD)))
	lX = 0
	if base.B2i32(eE == lX)|base.B2i32(eE == 25542640) == lX {
		goto hU
	}
	eF = lV
hV:
	lY = lW + 1
	if lY < eF {
		eD = eD + 4
		lV = eF
		lW = lY
		goto hT
	}
	goto eP
hU:
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
	Bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eF = Bk
	goto hV
eQ:
	eG = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	l6 = 0
	if base.B2i32(eG == l6)|base.B2i32(eG == 25542640) == l6 {
		goto hW
	}
hX:
	l7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if 0 < l7 {
		goto hY
	}
hZ:
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if Bo == 0 {
		goto cq
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if mc == 25542640 {
		goto cq
	}
	m.StepsLeft = b - 1
	Fn1062(m, mc)
	a = m.M
	b = m.StepsLeft
cq:
	if ad != 25542640 {
		goto h0
	}
h1:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	goto eR
hW:
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
	goto hX
hY:
	eH = 0
	l8 = l7
	l9 = 0
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(Bm+eH)))
	ma = 0
	if base.B2i32(eI == ma)|base.B2i32(eI == 25542640) == ma {
		goto h3
	}
	eJ = l8
h4:
	mb = l9 + 1
	if mb < eJ {
		eH = eH + 4
		l8 = eJ
		l9 = mb
		goto h2
	}
	goto hZ
h3:
	m.StepsLeft = b - 1
	Fn1062(m, eI)
	a = m.M
	b = m.StepsLeft
	Bn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eJ = Bn
	goto h4
h0:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto h1
eS:
	Br = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(Br)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	if z0 == 0 {
		goto h5
	}
h6:
	if jp == 0 {
		goto h7
	}
h8:
	mU = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = mU
	Ca = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(Ca)
	m.StepsLeft = b - 1
	Fn8478(m, c+200, aI)
	a = m.M
	b = m.StepsLeft
	cm = c + 196
	m.StepsLeft = b - 1
	Fn9644(m, c+304, cm, 8445802, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cm))) = mU
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+4)))
	if Cb != 2 {
		goto bf
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	if bJ == 0 {
		goto bf
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	mV = 0
	if base.B2i32(e0 == mV)|base.B2i32(e0 == 25542640) == mV {
		goto h9
	}
ia:
	e1 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mW = 0
	if base.B2i32(e1 == mW)|base.B2i32(e1 == 25542640) == mW {
		goto ib
	}
ic:
	if bJ == 25542640 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
bf:
	Cc = *(*int32)(unsafe.Add(a, uint32(c)+312))
	e2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+308)))
	if e2 < 0 {
		goto id
	}
	mX = e2 >> 5
ie:
	if mX == 1 {
		goto ig
	}
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+644)))
	if Cg&1 == 0 {
		goto M
	}
	e3 = c + 304
cr:
	m.StepsLeft = b - 1
	Ch = Fn8750(m, aG, e3, 0)
	a = m.M
	b = m.StepsLeft
M:
	cn = c + 304
	*(*int32)(unsafe.Add(a, uint32(cn))) = 25837860
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	if Ci&4 == 0 {
		goto bg
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	mZ = Cj - 4
	Ck = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = Ck - 1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m0
	if m0 != 0 {
		goto bg
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	m1 = Cl - 4
	if m1 == 25542640 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn1062(m, m1)
	a = m.M
	b = m.StepsLeft
bg:
	co = c + 128
	*(*int32)(unsafe.Add(a, uint32(co))) = 25837860
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(co)+4)))
	if Cm&4 == 0 {
		goto bh
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(co)+16))
	m2 = Cn - 4
	Co = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = Co - 1
	*(*int32)(unsafe.Add(a, uint32(m2))) = m3
	if m3 != 0 {
		goto bh
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	m4 = Cp - 4
	if m4 == 25542640 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1062(m, m4)
	a = m.M
	b = m.StepsLeft
bh:
	goto eT
h5:
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(me)
	eK = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = eK
	m.StepsLeft = b - 1
	Fn8478(m, c+272, aI)
	a = m.M
	b = m.StepsLeft
	q = c + 304
	eL = c + 268
	Bs = m.G0
	u = Bs - 112
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(me)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eK
	m.StepsLeft = b - 1
	Fn8478(m, u+16, c+272)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9644(m, u+48, u+12, 8399914, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eK
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if Bt != 2 {
		goto bi
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if bD == 0 {
		goto bi
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	mf = 0
	if base.B2i32(eM == mf)|base.B2i32(eM == 25542640) == mf {
		goto ih
	}
ii:
	eN = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	mg = 0
	if base.B2i32(eN == mg)|base.B2i32(eN == 25542640) == mg {
		goto ij
	}
ik:
	if bD == 25542640 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
bi:
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+52)))
	mi = mh & 2
	mj = *(*int32)(unsafe.Add(a, uint32(u)+56))
	bE = base.I32_extend16_s(mh)
	mk = bE >> 5
	if bE < 0 {
		goto il
	}
	ml = mk
im:
	if ml != 1 {
		goto in
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if mi != 0 {
		goto io
	}
	mm = Bu
ip:
	Bv = int32(*(*uint16)(unsafe.Add(a, uint32(mm))))
	switch Bv - 48 {
	case 0:
		goto iq
	case 1:
		goto ir
	default:
	}
in:
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	if mi != 0 {
		goto is
	}
	Jd = *(*int64)(unsafe.Add(a, uint32(u)+60))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = Jd
	if 0 <= bE {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = mj
N:
	m.G0 = u + 112
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if BB&4 == 0 {
		goto bj
	}
	BC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mp = BC - 4
	BD = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = BD - 1
	*(*int32)(unsafe.Add(a, uint32(mp))) = mq
	if mq != 0 {
		goto bj
	}
	BE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mr = BE - 4
	if mr == 25542640 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn1062(m, mr)
	a = m.M
	b = m.StepsLeft
bj:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eP)
	ms = base.I32_extend16_s(eP)
	if eP&2 != 0 {
		goto it
	}
	BF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = BF
	BG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = BG
	if ms < 0 {
		goto iu
	}
iv:
	BI = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(BI)
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
bk:
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if BJ&4 == 0 {
		goto bl
	}
	BK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mu = BK - 4
	BL = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = BL - 1
	*(*int32)(unsafe.Add(a, uint32(mu))) = mv
	if mv != 0 {
		goto bl
	}
	BM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mw = BM - 4
	if mw == 25542640 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn1062(m, mw)
	a = m.M
	b = m.StepsLeft
bl:
	*(*int32)(unsafe.Add(a, uint32(eL))) = 25543456
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+4)))
	if BN != 2 {
		goto bm
	}
	bF = *(*int32)(unsafe.Add(a, uint32(eL)+28))
	if bF == 0 {
		goto bm
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mx = 0
	if base.B2i32(eQ == mx)|base.B2i32(eQ == 25542640) == mx {
		goto iw
	}
ix:
	eR = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	my = 0
	if base.B2i32(eR == my)|base.B2i32(eR == 25542640) == my {
		goto iy
	}
iz:
	if bF == 25542640 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
bm:
	goto h6
ih:
	m.StepsLeft = b - 1
	Fn1062(m, eM)
	a = m.M
	b = m.StepsLeft
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
	goto ik
O:
	if bE&4 == 0 {
		goto N
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(u)+64))
	eO = Bz - 4
	BA = *(*int32)(unsafe.Add(a, uint32(eO)))
	mo = BA - 1
	*(*int32)(unsafe.Add(a, uint32(eO))) = mo
	if mo != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, eO)
	a = m.M
	b = m.StepsLeft
	goto N
iq:
	Bx = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(Bx)
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	m.StepsLeft = b - 1
	By = Fn8750(m, q, c+1008, 0)
	a = m.M
	b = m.StepsLeft
	goto O
il:
	ml = mj
	goto im
ir:
	Bw = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(Bw)
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	goto O
io:
	mm = u + 54
	goto ip
is:
	mn = mk << 1
	if mn == 0 {
		goto O
	}
	base.MemoryCopy(m, c+310, u+54, mn)
	goto O
it:
	if p == q {
		goto bk
	}
	mt = ms >> 5 << 1
	if mt == 0 {
		goto bk
	}
	base.MemoryCopy(m, p+6, c+310, mt)
	goto bk
iu:
	BH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = BH
	goto iv
iw:
	m.StepsLeft = b - 1
	Fn1062(m, eQ)
	a = m.M
	b = m.StepsLeft
	goto ix
iy:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	goto iz
h7:
	mz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(mz)
	eS = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = eS
	m.StepsLeft = b - 1
	Fn8478(m, c+236, aI)
	a = m.M
	b = m.StepsLeft
	r = c + 304
	eT = c + 232
	BO = m.G0
	v = BO - 112
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(mz)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eS
	m.StepsLeft = b - 1
	Fn8478(m, v+16, c+236)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9644(m, v+48, v+12, 8456993, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eS
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if BP != 2 {
		goto bn
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if bG == 0 {
		goto bn
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	mA = 0
	if base.B2i32(eU == mA)|base.B2i32(eU == 25542640) == mA {
		goto iA
	}
iB:
	eV = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	mB = 0
	if base.B2i32(eV == mB)|base.B2i32(eV == 25542640) == mB {
		goto iC
	}
iD:
	if bG == 25542640 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
bn:
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	mD = mC & 2
	mE = *(*int32)(unsafe.Add(a, uint32(v)+56))
	bH = base.I32_extend16_s(mC)
	mF = bH >> 5
	if bH < 0 {
		goto iE
	}
	mG = mF
iF:
	if mG != 1 {
		goto iG
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if mD != 0 {
		goto iH
	}
	mH = BQ
iI:
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(mH))))
	switch BR - 48 {
	case 0:
		goto iJ
	case 1:
		goto iK
	default:
	}
iG:
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	if mD != 0 {
		goto iL
	}
	Je = *(*int64)(unsafe.Add(a, uint32(v)+60))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = Je
	if 0 <= bH {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = mE
P:
	m.G0 = v + 112
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if BX&4 == 0 {
		goto bo
	}
	BY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mK = BY - 4
	BZ = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = BZ - 1
	*(*int32)(unsafe.Add(a, uint32(mK))) = mL
	if mL != 0 {
		goto bo
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mM = B0 - 4
	if mM == 25542640 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn1062(m, mM)
	a = m.M
	b = m.StepsLeft
bo:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eX)
	mN = base.I32_extend16_s(eX)
	if eX&2 != 0 {
		goto iM
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B1
	B2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B2
	if mN < 0 {
		goto iN
	}
iO:
	B4 = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(B4)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if B5&4 == 0 {
		goto bq
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	mP = B6 - 4
	B7 = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = B7 - 1
	*(*int32)(unsafe.Add(a, uint32(mP))) = mQ
	if mQ != 0 {
		goto bq
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	mR = B8 - 4
	if mR == 25542640 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn1062(m, mR)
	a = m.M
	b = m.StepsLeft
bq:
	*(*int32)(unsafe.Add(a, uint32(eT))) = 25543456
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+4)))
	if B9 != 2 {
		goto br
	}
	bI = *(*int32)(unsafe.Add(a, uint32(eT)+28))
	if bI == 0 {
		goto br
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	mS = 0
	if base.B2i32(eY == mS)|base.B2i32(eY == 25542640) == mS {
		goto iP
	}
iQ:
	eZ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	mT = 0
	if base.B2i32(eZ == mT)|base.B2i32(eZ == 25542640) == mT {
		goto iR
	}
iS:
	if bI == 25542640 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
br:
	goto h8
iA:
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	goto iB
iC:
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto iD
Q:
	if bH&4 == 0 {
		goto P
	}
	BV = *(*int32)(unsafe.Add(a, uint32(v)+64))
	eW = BV - 4
	BW = *(*int32)(unsafe.Add(a, uint32(eW)))
	mJ = BW - 1
	*(*int32)(unsafe.Add(a, uint32(eW))) = mJ
	if mJ != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
	goto P
iJ:
	BT = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(BT)
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	m.StepsLeft = b - 1
	BU = Fn8750(m, r, c+1008, 0)
	a = m.M
	b = m.StepsLeft
	goto Q
iE:
	mG = mE
	goto iF
iK:
	BS = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(BS)
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	goto Q
iH:
	mH = v + 54
	goto iI
iL:
	mI = mF << 1
	if mI == 0 {
		goto Q
	}
	base.MemoryCopy(m, c+310, v+54, mI)
	goto Q
iM:
	if p == r {
		goto bp
	}
	mO = mN >> 5 << 1
	if mO == 0 {
		goto bp
	}
	base.MemoryCopy(m, p+6, c+310, mO)
	goto bp
iN:
	B3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B3
	goto iO
iP:
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
	goto iQ
iR:
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
	goto iS
h9:
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
	goto ia
ib:
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
	goto ic
id:
	mX = Cc
	goto ie
ig:
	Cd = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if e2&2 != 0 {
		goto iT
	}
	mY = Cd
iU:
	Ce = int32(*(*uint16)(unsafe.Add(a, uint32(mY))))
	switch Ce - 48 {
	case 0:
		goto iV
	case 1:
	default:
		goto M
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aJ == Cf-1 {
		e3 = p
		goto cr
	}
	goto M
iV:
	if aJ == 0 {
		e3 = p
		goto cr
	}
	goto M
iT:
	mY = c + 310
	goto iU
eV:
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(c+368+m5)+4)))
	if Cr&1 != 0 {
		a3 = bL
		goto J
	}
	Cs = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(Cs)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	m6 = 0
	m.StepsLeft = b - 1
	e5 = Fn8750(m, c+128, x, m6)
	a = m.M
	b = m.StepsLeft
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if Ct&1 == m6 {
		goto cs
	}
	m7 = 0
	m.StepsLeft = b - 1
	Cu = Fn8750(m, e5, l4+320, m7)
	a = m.M
	b = m.StepsLeft
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if Cv&1 == m7 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
cs:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if Cw&4 == 0 {
		goto bs
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m8 = Cx - 4
	Cy = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = Cy - 1
	*(*int32)(unsafe.Add(a, uint32(m8))) = m9
	if m9 != 0 {
		goto bs
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(x)+16))
	na = Cz - 4
	if na == 25542640 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn1062(m, na)
	a = m.M
	b = m.StepsLeft
bs:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(e6)
	e7 = base.I32_extend16_s(e6)
	if e6&2 != 0 {
		goto iW
	}
	Jf = *(*int64)(unsafe.Add(a, uint32(c)+140))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = Jf
	if 0 <= e7 {
		goto A
	}
	CD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = CD
A:
	nf = 0
	CE = *(*int32)(unsafe.Add(a, uint32(l5)))
	if nf < CE {
		aC = nf
		aD = bL
		goto aq
	}
	goto eW
iW:
	if e5 == x {
		goto ct
	}
	nb = e7 >> 5 << 1
	if nb == 0 {
		goto ct
	}
	base.MemoryCopy(m, x+6, O, nb)
ct:
	*(*int32)(unsafe.Add(a, uint32(e5))) = 25837860
	if e7&4 == 0 {
		goto A
	}
	CA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	nc = CA - 4
	CB = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = CB - 1
	*(*int32)(unsafe.Add(a, uint32(nc))) = nd
	if nd != 0 {
		goto A
	}
	CC = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ne = CC - 4
	if ne == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, ne)
	a = m.M
	b = m.StepsLeft
	goto A
eZ:
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if CF != 101 {
		goto p
	}
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if CG != 114 {
		goto p
	}
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if CH != 0 {
		goto p
	}
	aA = 9
	goto q
eY:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	nj = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(fe == 0)|base.B2i32(fe != nj) != 0 {
		fi = fe
		fj = nj
		goto cu
	}
	ff = s + 2
	fg = 8463375
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if cq == 0 {
		fi = cq
		fj = fh
		goto cu
	}
	nk = 1
	if cq == fh {
		ff = ff + nk
		fg = fg + nk
		goto iX
	}
	fi = cq
	fj = fh
cu:
	if fi-fj != 0 {
		goto p
	}
	aA = 10
	goto q
eX:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	nh = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if base.B2i32(e8 == 0)|base.B2i32(e8 != nh) != 0 {
		fc = e8
		fd = nh
		goto cv
	}
	e9 = s + 2
	fa = 8478609
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if cp == 0 {
		fc = cp
		fd = fb
		goto cv
	}
	ni = 1
	if cp == fb {
		e9 = e9 + ni
		fa = fa + ni
		goto iY
	}
	fc = cp
	fd = fb
cv:
	if fc-fd != 0 {
		goto p
	}
	aA = 8
	goto q
e1:
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if C0 != 0 {
		goto e
	}
	J = 7
	goto g
e0:
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if CZ != 0 {
		goto e
	}
	J = 6
	goto g
e2:
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	switch CW - 48 {
	case 0:
		goto iZ
	case 1:
		goto i0
	default:
		goto e
	}
e7:
	m.StepsLeft = b - 1
	CV = Fn1015(m, ae, 8468815)
	a = m.M
	b = m.StepsLeft
	if CV != 0 {
		goto e
	}
	J = 0
	goto g
e6:
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if CS != 119 {
		goto e
	}
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if CT != 111 {
		goto e
	}
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if CU != 0 {
		goto e
	}
	J = 2
	goto g
e5:
	m.StepsLeft = b - 1
	CO = Fn1015(m, ae, 8461303)
	a = m.M
	b = m.StepsLeft
	if CO == 0 {
		goto i1
	}
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if CP != 110 {
		goto e
	}
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if CQ != 101 {
		goto e
	}
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if CR != 0 {
		goto e
	}
	J = 1
	goto g
e4:
	m.StepsLeft = b - 1
	CN = Fn1015(m, ae, 8396718)
	a = m.M
	b = m.StepsLeft
	if CN != 0 {
		goto e
	}
	J = 4
	goto g
e3:
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if CK != 101 {
		goto e
	}
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if CL != 119 {
		goto e
	}
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if CM != 0 {
		goto e
	}
	J = 3
	goto g
i1:
	J = 5
	goto g
i0:
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if CY != 0 {
		goto e
	}
	J = 7
	goto g
iZ:
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if CX != 0 {
		goto e
	}
	J = 6
	goto g
e8:
	y = C2
	goto e9
fa:
	nt = O
	goto fb
fc:
	bN = 0
	goto F
fd:
	nu = cr
	goto fe
fg:
	K = C5
	goto fh
B:
	cZ = c + 304
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 25837860
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+4)))
	if Gm&4 == 0 {
		goto bt
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	sc = Gn - 4
	Go = *(*int32)(unsafe.Add(a, uint32(sc)))
	sd = Go - 1
	*(*int32)(unsafe.Add(a, uint32(sc))) = sd
	if sd != 0 {
		goto bt
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	se = Gp - 4
	if se == 25542640 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1062(m, se)
	a = m.M
	b = m.StepsLeft
bt:
	aC = 0
	aD = bX
	goto aq
i2:
	r8 = 0
	m.StepsLeft = b - 1
	Gh = Fn8750(m, c+304, ap, r8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap))) = 25837860
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if Gi&4 == r8 {
		goto bu
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	r9 = Gj - 4
	Gk = *(*int32)(unsafe.Add(a, uint32(r9)))
	sa = Gk - 1
	*(*int32)(unsafe.Add(a, uint32(r9))) = sa
	if sa != 0 {
		goto bu
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	sb = Gl - 4
	if sb == 25542640 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn1062(m, sb)
	a = m.M
	b = m.StepsLeft
bu:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	bX = bL
	goto B
fi:
	C6 = base.B2i32(uint32(K) < 4)
	if uint32(K) < 4 {
		goto i3
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq&2 != 0 {
		goto i4
	}
	nA = C7 + 6
i5:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(nA))))
	if uint32(bO) <= 55295 {
		goto i6
	}
	if uint32(bO) < 56320 {
		goto i7
	}
	nB = 0
i8:
	fn = bO
	nC = nB
i9:
	nD = fn
	nE = int32(uint32(fn)>>4)&4094 + nC<<1 + 25653728
ja:
	C8 = int32(*(*uint16)(unsafe.Add(a, uint32(nE))))
	C9 = int32(*(*uint16)(unsafe.Add(a, uint32(C8<<3+nD&31<<1)+uint32(_consts[42]))))
	if int32(1)<<(uint(C9)%32)&28672 != 0 {
		goto jb
	}
	nR = y - 3
	nS = 0
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+308)))
	if nT&1 != 0 {
		goto jc
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nU = base.I32_extend16_s(nT)
	if nU < 0 {
		goto jd
	}
	nV = nU >> 5
je:
	nW = nV
jf:
	Di = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq&2 != 0 {
		goto jg
	}
	nX = Di
jh:
	nY = 3
	if nY <= K {
		goto ji
	}
	fp = K
jj:
	nZ = K - fp
	if nR < nZ {
		goto jk
	}
	n0 = nZ
jl:
	if 3 <= y {
		goto jm
	}
	n1 = 0
jn:
	m.StepsLeft = b - 1
	Dj = Fn8759(m, c+304, nS, nW, nX, fp, n1)
	a = m.M
	b = m.StepsLeft
	aV = nS
	aW = 2
	goto y
i3:
	fn = 65535
	nC = 0
	goto i9
i4:
	nA = iy
	goto i5
i6:
	nD = bO
	nE = int32(uint32(bO)>>4)&4094 + 25653728
	goto ja
i7:
	nB = 320
	goto i8
jb:
	if C6 == 0 {
		goto jo
	}
	nG = 65535
jp:
	nH = y - 4
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+308)))
	if nI&1 != 0 {
		goto jq
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nJ = base.I32_extend16_s(nI)
	if nJ < 0 {
		goto jr
	}
	nK = nJ >> 5
js:
	nL = nK
jt:
	De = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq&2 != 0 {
		goto ju
	}
	nM = De
jv:
	nN = 4
	if nN <= K {
		goto jw
	}
	fo = K
jx:
	nO = K - fo
	if nH < nO {
		goto jy
	}
	nP = nO
jz:
	if 4 <= y {
		goto jA
	}
	nQ = 0
jB:
	m.StepsLeft = b - 1
	Df = Fn8759(m, c+304, 0, nL, nM, fo, nQ)
	a = m.M
	b = m.StepsLeft
	aV = nG
	aW = 2
	goto y
jo:
	Da = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq&2 != 0 {
		goto jC
	}
	nF = Da + 6
jD:
	Db = int32(*(*uint16)(unsafe.Add(a, uint32(nF))))
	nG = Db
	goto jp
jC:
	nF = iy
	goto jD
jq:
	Dc = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(Dc)
	nL = 0
	goto jt
jr:
	nK = Dd
	goto js
ju:
	nM = O
	goto jv
jw:
	fo = nN
	goto jx
jy:
	nP = nH
	goto jz
jA:
	nQ = nP
	goto jB
jc:
	Dg = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(Dg)
	nW = 0
	goto jf
jd:
	nV = Dh
	goto je
jg:
	nX = O
	goto jh
ji:
	fp = nY
	goto jj
jk:
	n0 = nR
	goto jl
jm:
	n1 = n0
	goto jn
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25884724
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if oD&1 == 0 {
		goto jE
	}
jF:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25884724
jG:
	pk = 0
	m.StepsLeft = b - 1
	DV = Fn8750(m, c+304, ap, pk)
	a = m.M
	b = m.StepsLeft
	aV = pk
	aW = 1
	goto y
fj:
	fq = n2
	goto fk
fl:
	fr = O
	goto fm
fn:
	n7 = 1
	n8 = fr + fq<<(uint(n7)%32)
	ct = -6
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dl = int32(*(*uint16)(unsafe.Add(a, uint32(ct+n8))))
	Dm = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+uint32(_consts[51]))))
	if Dl != Dm {
		goto ar
	}
	n9 = ct + 2
	if uint32(n8+n9) < uint32(n6+n5<<(uint(n7)%32)) {
		ct = n9
		goto jH
	}
	goto fo
fp:
	ar = Dn
	goto fq
fr:
	Do = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bP&2 != 0 {
		goto jI
	}
	ob = Do
jJ:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1+ob))))
	if uint32(bQ) <= 55295 {
		goto jK
	}
	if uint32(bQ) < 56320 {
		goto jL
	}
	oc = 0
jM:
	fs = bQ
	od = oc
	goto fs
jI:
	ob = O
	goto jJ
jK:
	oe = bQ
	of = int32(uint32(bQ)>>4)&4094 + 25653728
	goto ft
jL:
	oc = 320
	goto jM
fu:
	og = 4
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+308)))
	if oh&1 != 0 {
		goto jN
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oi = base.I32_extend16_s(oh)
	if oi < 0 {
		goto jO
	}
	oj = oi >> 5
jP:
	ok = oj
jQ:
	Dt = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bP&2 != 0 {
		goto jR
	}
	ol = Dt
jS:
	om = ar >> 31 & ar
	on = ar - om
	if aS < on {
		goto jT
	}
	oo = on
jU:
	if 4 <= y {
		goto jV
	}
	op = 0
jW:
	m.StepsLeft = b - 1
	Du = Fn8759(m, c+304, 0, ok, ol, om, op)
	a = m.M
	b = m.StepsLeft
	Dv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ft = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if ft < 0 {
		goto jX
	}
	oq = ft >> 5
jY:
	if uint32(oq) <= uint32(aS) {
		aV = 65535
		aW = og
		goto y
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ft&2 != 0 {
		goto jZ
	}
	or = Dw
j0:
	Dx = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1+or))))
	aV = Dx
	aW = og
	goto y
jN:
	Dr = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(Dr)
	ok = 0
	goto jQ
jO:
	oj = Ds
	goto jP
jR:
	ol = O
	goto jS
jT:
	oo = aS
	goto jU
jV:
	op = oo
	goto jW
jX:
	oq = Dv
	goto jY
jZ:
	or = O
	goto j0
fv:
	Dy = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(Dy)
	ox = 0
	goto fy
fw:
	ow = Dz
	goto fx
fz:
	oy = O
	goto fA
fB:
	oB = os
	goto fC
fD:
	oC = oB
	goto fE
j1:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25884724
	if cC-fv != -2 {
		goto i2
	}
	goto jG
jE:
	DC = *(*int32)(unsafe.Add(a, uint32(c)+144))
	fu = base.I32_extend16_s(oD)
	if fu&2 != 0 {
		goto j2
	}
	fv = DC
j3:
	DD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if fu < 0 {
		goto j4
	}
	cu = fu >> 5
j5:
	if 0 < cu {
		goto j6
	}
	fw = cu
j7:
	j = fv + fw<<1
	oE = y - 2
	oF = cu - fw
	if oE < oF {
		goto j8
	}
	oG = oF
j9:
	if 2 <= y {
		goto ka
	}
	af = 0
kb:
	DE = 25884724
	oH = 3
	if base.B2i32(j == 0)|base.B2i32(af < -1) != 0 {
		goto f
	}
	if af&oH < 0 {
		goto kc
	}
	A = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	if base.B2i32(A&-2048 == 55296)|1 == 0 {
		goto kd
	}
	bS = 6
	if af < 0 {
		goto ke
	}
	if af < oH {
		goto f
	}
	pg = af << 1
	if pg == 4 {
		goto f
	}
	ph = j + pg
	ag = j
	bT = j + bS
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = ag + 2
	DP = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if DP != A {
		goto bv
	}
	cB = 2
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DQ = int32(*(*uint16)(unsafe.Add(a, uint32(ag+cB))))
	DR = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+uint32(_consts[48]))))
	if DQ != DR {
		goto bv
	}
	pj = cB + 2
	if bS != pj {
		cB = pj
		goto kg
	}
	if base.B2i32(A&64512 != 56320)|base.B2i32(j == ag) == 0 {
		goto kh
	}
ki:
	if bT == ph {
		ah = ag
		goto j
	}
	DT = int32(*(*uint16)(unsafe.Add(a, uint32(bT-2))))
	if DT&-1024 != 55296 {
		ah = ag
		goto j
	}
	DU = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if DU&64512 != 56320 {
		ah = ag
		goto j
	}
bv:
	if pi != ph-bS+2 {
		ag = pi
		bT = bT + 2
		goto kf
	}
f:
	ah = 0
j:
	cC = ah
cw:
	if cC != 0 {
		goto j1
	}
	goto jF
j2:
	fv = O
	goto j3
j4:
	cu = DD
	goto j5
j6:
	fw = 1
	goto j7
j8:
	oG = oE
	goto j9
ka:
	af = oG
	goto kb
bw:
	cC = fI
	goto cw
kc:
	aT = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	if aT == 0 {
		fI = j
		goto bw
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	fx = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	if fx|base.B2i32(aT&63488 == 55296) == 0 {
		goto kj
	}
	if cv&65535 == 0 {
		goto f
	}
	as = j
	oI = cv
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = as + 2
	if oI&65535 != aT {
		goto bx
	}
	if fx != 0 {
		goto kl
	}
	fz = fy
km:
	if base.B2i32(aT&64512 != 56320)|base.B2i32(j == as) == 0 {
		goto kn
	}
ko:
	DG = int32(*(*uint16)(unsafe.Add(a, uint32(fz-2))))
	if DG&64512 != 55296 {
		ah = as
		goto j
	}
	DH = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	if DH&64512 != 56320 {
		ah = as
		goto j
	}
bx:
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(fy))))
	if oN != 0 {
		as = fy
		oI = oN
		goto kk
	}
	goto f
kp:
	oO = j
	oP = cv
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oP&65535 == 0 {
		goto f
	}
	fA = oO + 2
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if oQ != aT {
		oO = fA
		oP = oQ
		goto kq
	}
	ah = fA
	goto j
kj:
	if cv&65535 != aT {
		goto kp
	}
	fI = j
	goto bw
kl:
	cw = 2
	oJ = fx
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(as+cw))))
	if oK == 0 {
		goto f
	}
	if oK != oJ&65535 {
		goto bx
	}
	oL = cw + 2
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+uint32(_consts[52]))))
	if oM != 0 {
		cw = oL
		oJ = oM
		goto kr
	}
	fz = as + oL
	goto km
kn:
	DF = int32(*(*uint16)(unsafe.Add(a, uint32(as-2))))
	if DF&64512 == 55296 {
		goto bx
	}
	goto ko
kd:
	if af < 0 {
		goto ks
	}
	if af == 0 {
		goto f
	}
	cy = j
	o7 = af << 1
kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DK = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if A == DK {
		fI = cy
		goto bw
	}
	o8 = 2
	o9 = o7 - o8
	if o9 != 0 {
		cy = cy + o8
		o7 = o9
		goto kt
	}
	goto f
ks:
	if A&63488 != 55296 {
		goto ku
	}
	oW = 0
	if j == oW {
		at = oW
		goto o
	}
	oX = 0
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if oY == oX {
		at = oX
		goto o
	}
	fC = j + 2
	if oY == A {
		goto kv
	}
	o1 = 0
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(fC))))
	if o2 == o1 {
		at = o1
		goto o
	}
	o3 = o2
	fD = A & 56320
kw:
	aU = j
	o4 = o3
	cx = fC
kx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o4 != A {
		goto cx
	}
	if fD == 55296 {
		goto ky
	}
	if fD != 56320 {
		at = cx
		goto o
	}
	DI = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if DI&64512 == 55296 {
		goto cx
	}
	at = cx
o:
	cC = at
	goto cw
C:
	at = bR
	goto o
ku:
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if oR == A {
		bR = j
		goto C
	}
	oS = j
	oT = oR
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = 0
	if oT == oU {
		at = oU
		goto o
	}
	fB = oS + 2
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(fB))))
	if oV != A {
		oS = fB
		oT = oV
		goto kz
	}
	bR = fB
	goto C
kv:
	oZ = 55296
	if A&56320 != oZ {
		bR = j
		goto C
	}
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(fC))))
	if o0&64512 == 56320 {
		o3 = o0
		fD = oZ
		goto kw
	}
	bR = j
	goto C
kA:
	at = 0
	goto o
cy:
	o6 = 2
	if fE != 0 {
		aU = aU + o6
		o4 = fE
		cx = cx + o6
		goto kx
	}
	goto kA
ky:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+4))))
	if o5&64512 == 56320 {
		fE = o5
		goto cy
	}
	bR = aU + 2
	goto C
cx:
	DJ = int32(*(*uint16)(unsafe.Add(a, uint32(aU+4))))
	fE = DJ
	goto cy
ke:
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if pa == 0 {
		goto f
	}
	pb = j + bS
	pc = pa
	aB = j
	fF = j + 2
	fG = pb
	fH = pb - 2
kB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pc&65535 != A {
		goto by
	}
	cz = 2
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(aB+cz))))
	if pd == 0 {
		goto f
	}
	DL = int32(*(*uint16)(unsafe.Add(a, uint32(cz)+uint32(_consts[48]))))
	if pd != DL {
		goto by
	}
	pe = cz + 2
	if bS != pe {
		cz = pe
		goto kC
	}
	if base.B2i32(j == aB)|base.B2i32(A&64512 != 56320) == 0 {
		goto kD
	}
kE:
	DN = int32(*(*uint16)(unsafe.Add(a, uint32(fH))))
	if DN&64512 != 55296 {
		ah = aB
		goto j
	}
	DO = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
	if DO&64512 != 56320 {
		ah = aB
		goto j
	}
by:
	cA = 2
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if pf != 0 {
		pc = pf
		aB = aB + cA
		fF = fF + cA
		fG = fG + cA
		fH = fH + cA
		goto kB
	}
	goto f
kD:
	DM = int32(*(*uint16)(unsafe.Add(a, uint32(aB-2))))
	if DM&64512 == 55296 {
		goto by
	}
	goto kE
kh:
	DS = int32(*(*uint16)(unsafe.Add(a, uint32(ag-2))))
	if DS&64512 == 55296 {
		goto bv
	}
	goto ki
fF:
	pp = fJ
	goto fG
fH:
	ai = bL
	goto fI
f2:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 25837860
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if F9&4 == 0 {
		goto bz
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	r2 = Ga - 4
	Gb = *(*int32)(unsafe.Add(a, uint32(r2)))
	r3 = Gb - 1
	*(*int32)(unsafe.Add(a, uint32(r2))) = r3
	if r3 != 0 {
		goto bz
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	r4 = Gc - 4
	if r4 == 25542640 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn1062(m, r4)
	a = m.M
	b = m.StepsLeft
bz:
	cY = c + 128
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = 25837860
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+8)))
	if Gd&4 == 0 {
		goto bA
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	r5 = Ge - 4
	Gf = *(*int32)(unsafe.Add(a, uint32(r5)))
	r6 = Gf - 1
	*(*int32)(unsafe.Add(a, uint32(r5))) = r6
	if r6 != 0 {
		goto bA
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	r7 = Gg - 4
	if r7 == 25542640 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn1062(m, r7)
	a = m.M
	b = m.StepsLeft
bA:
	bX = ai
	goto B
fS:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 25837860
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if F1&4 == 0 {
		goto bB
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	rW = F2 - 4
	F3 = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = F3 - 1
	*(*int32)(unsafe.Add(a, uint32(rW))) = rX
	if rX != 0 {
		goto bB
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	rY = F4 - 4
	if rY == 25542640 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn1062(m, rY)
	a = m.M
	b = m.StepsLeft
bB:
	cX = c + 128
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = 25837860
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+8)))
	if F5&4 == 0 {
		goto bC
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	rZ = F6 - 4
	F7 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r0 = F7 - 1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r0
	if r0 != 0 {
		goto bC
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	r1 = F8 - 4
	if r1 == 25542640 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn1062(m, r1)
	a = m.M
	b = m.StepsLeft
bC:
	bX = ai
	goto B
fT:
	cW = c + 128
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = 25837860
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+8)))
	if FX&4 == 0 {
		goto bD
	}
	FY = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	rT = FY - 4
	FZ = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = FZ - 1
	*(*int32)(unsafe.Add(a, uint32(rT))) = rU
	if rU != 0 {
		goto bD
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	rV = F0 - 4
	if rV == 25542640 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn1062(m, rV)
	a = m.M
	b = m.StepsLeft
bD:
	bX = ai
	goto B
fJ:
	cV = c + 128
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = 25837860
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+8)))
	if FT&4 == 0 {
		goto bE
	}
	FU = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	rQ = FU - 4
	FV = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rR = FV - 1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rR
	if rR != 0 {
		goto bE
	}
	FW = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	rS = FW - 4
	if rS == 25542640 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn1062(m, rS)
	a = m.M
	b = m.StepsLeft
bE:
	bX = ai
	goto B
fK:
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	switch D3 {
	case 0:
		e = 8637602
	case 1:
		goto kF
	case 2:
		goto kG
	default:
		goto T
	}
bF:
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D5 != 0 {
		goto kH
	}
	qa = 1
kI:
	m.StepsLeft = b - 1
	Fn8792(m, c+304, qa)
	a = m.M
	b = m.StepsLeft
	goto fL
kF:
	e = dA
	goto bF
kG:
	ps = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+8))
	if pt != 0 {
		e = pt
		goto bF
	}
	pu = 8637602
	pv = *(*int32)(unsafe.Add(a, uint32(ps)+4))
	if pv != 0 {
		goto kJ
	}
	fK = pu
kK:
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if D4 == 64 {
		goto kL
	}
	pw = fK
kM:
	e = pw
	goto bF
kJ:
	fK = pv
	goto kK
kL:
	pw = pu
	goto kM
kH:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bU == 122 {
		l = 1
		goto c
	}
	if bU == 101 {
		goto kN
	}
	if 97 <= base.I32_extend8_s(bU) {
		goto kO
	}
	switch bU - 65 {
	case 0:
		goto kP
	default:
	case 4:
		goto kQ
	case 7:
		goto kR
	case 11:
		goto kS
	case 13:
		goto kT
	case 19:
		goto kU
	}
a:
	l = 1
c:
	qa = l
	goto kI
kN:
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if D6&223 != 76 {
		goto a
	}
	px = 4
	py = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if py&223 == 76 {
		goto kV
	}
	pz = py
kW:
	fL = pz & 255
	if base.B2i32(fL == 0)|base.B2i32(fL == 45) != 0 {
		l = px
		goto c
	}
	if fL != 95 {
		goto a
	}
	l = px
	goto c
kV:
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	pz = D7
	goto kW
kO:
	switch bU - 97 {
	case 0:
		goto kX
	default:
		goto a
	case 7:
	case 11:
		goto kY
	case 13:
		goto kZ
	case 19:
		goto k0
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Ee&223 != 89 {
		goto a
	}
	pO = 6
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if pP&223 == 69 {
		goto k1
	}
	pQ = pP
k2:
	fQ = pQ & 255
	if base.B2i32(fQ == 0)|base.B2i32(fQ == 45) != 0 {
		l = pO
		goto c
	}
	if fQ != 95 {
		goto a
	}
	l = pO
	goto c
kZ:
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Ec&223 != 76 {
		goto a
	}
	pL = 5
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if pM&223 == 68 {
		goto k3
	}
	pN = pM
k4:
	fP = pN & 255
	if base.B2i32(fP == 0)|base.B2i32(fP == 45) != 0 {
		l = pL
		goto c
	}
	if fP != 95 {
		goto a
	}
	l = pL
	goto c
kY:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pH&223 != 73 {
		goto k5
	}
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	pI = Eb
	pJ = e + 3
k6:
	if pI&223 != 84 {
		goto a
	}
	pK = 3
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	if base.B2i32(fO == 0)|base.B2i32(fO == 45) != 0 {
		l = pK
		goto c
	}
	if fO != 95 {
		goto a
	}
	l = pK
	goto c
kX:
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if D9&223 != 90 {
		goto a
	}
	pE = 2
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if pF&223 == 69 {
		goto k7
	}
	pG = pF
k8:
	fN = pG & 255
	if base.B2i32(fN == 0)|base.B2i32(fN == 45) != 0 {
		l = pE
		goto c
	}
	if fN != 95 {
		goto a
	}
	l = pE
	goto c
k0:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pA&223 != 85 {
		goto k9
	}
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	pB = D8
	pC = e + 3
la:
	if pB&223 != 82 {
		goto a
	}
	pD = 2
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(pC))))
	if base.B2i32(fM == 0)|base.B2i32(fM == 45) != 0 {
		l = pD
		goto c
	}
	if fM != 95 {
		goto a
	}
	l = pD
	goto c
k9:
	pB = pA
	pC = e + 2
	goto la
k7:
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	pG = Ea
	goto k8
k5:
	pI = pH
	pJ = e + 2
	goto k6
k3:
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	pN = Ed
	goto k4
k1:
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	pQ = Ef
	goto k2
kR:
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Eo&223 != 89 {
		goto a
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if p8&223 == 69 {
		goto lb
	}
	p9 = p8
lc:
	fW = p9 & 255
	if base.B2i32(fW == 0)|base.B2i32(fW == 45)|base.B2i32(fW == 95) != 0 {
		l = 6
		goto c
	}
	goto a
kT:
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Em&223 != 76 {
		goto a
	}
	p5 = 5
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if p6&223 == 68 {
		goto ld
	}
	p7 = p6
le:
	fV = p7 & 255
	if base.B2i32(fV == 0)|base.B2i32(fV == 45) != 0 {
		l = p5
		goto c
	}
	if fV != 95 {
		goto a
	}
	l = p5
	goto c
kQ:
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Ek&223 != 76 {
		goto a
	}
	p2 = 4
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if p3&223 == 76 {
		goto lf
	}
	p4 = p3
lg:
	fU = p4 & 255
	if base.B2i32(fU == 0)|base.B2i32(fU == 45) != 0 {
		l = p2
		goto c
	}
	if fU != 95 {
		goto a
	}
	l = p2
	goto c
kS:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pY&223 != 73 {
		goto lh
	}
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	pZ = Ej
	p0 = e + 3
li:
	if pZ&223 != 84 {
		goto a
	}
	p1 = 3
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(p0))))
	if base.B2i32(fT == 0)|base.B2i32(fT == 45) != 0 {
		l = p1
		goto c
	}
	if fT != 95 {
		goto a
	}
	l = p1
	goto c
kP:
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Eh&223 != 90 {
		goto a
	}
	pV = 2
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if pW&223 == 69 {
		goto lj
	}
	pX = pW
lk:
	fS = pX & 255
	if base.B2i32(fS == 0)|base.B2i32(fS == 45) != 0 {
		l = pV
		goto c
	}
	if fS != 95 {
		goto a
	}
	l = pV
	goto c
kU:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if pR&223 != 85 {
		goto ll
	}
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	pS = Eg
	pT = e + 3
lm:
	if pS&223 != 82 {
		goto a
	}
	pU = 2
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(pT))))
	if base.B2i32(fR == 0)|base.B2i32(fR == 45) != 0 {
		l = pU
		goto c
	}
	if fR != 95 {
		goto a
	}
	l = pU
	goto c
ll:
	pS = pR
	pT = e + 2
	goto lm
lj:
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	pX = Ei
	goto lk
lh:
	pZ = pY
	p0 = e + 2
	goto li
lf:
	El = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	p4 = El
	goto lg
ld:
	En = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	p7 = En
	goto le
lb:
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	p9 = Ep
	goto lc
au:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto at
fM:
	cF = Et
	goto fN
fO:
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	if 1 < uint32(Eu) {
		goto au
	}
	goto fP
fR:
	aX = *(*int32)(unsafe.Add(a, uint32(qc+f0<<2)))
	if base.B2i32(aX == 0)|base.B2i32(aX == aj) != 0 {
		goto au
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	f1 = int32(*(*int16)(unsafe.Add(a, uint32(aX)+4)))
	if f1 < 0 {
		goto ln
	}
	aY = f1 >> 5
lo:
	if aY == 0 {
		cI = cH
		goto b4
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if f1&2 != 0 {
		goto lp
	}
	qg = Ex
lq:
	qh = 0
	if qh < aY {
		goto lr
	}
	qi = qh
ls:
	m.StepsLeft = b - 1
	Ey = Fn8749(m, aj, qg, aY>>31&aY, qi)
	a = m.M
	b = m.StepsLeft
	cI = cH
	goto b4
ln:
	aY = Ew
	goto lo
lp:
	qg = aX + 6
	goto lq
lr:
	qi = aY
	goto ls
fU:
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	switch EV {
	case 0:
		f = 8637602
	case 1:
		goto lt
	case 2:
		goto lu
	default:
		goto T
	}
bG:
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if EX != 0 {
		goto lv
	}
	ri = 1
lw:
	m.StepsLeft = b - 1
	Fn8792(m, c+304, ri)
	a = m.M
	b = m.StepsLeft
	goto fV
lt:
	f = dA
	goto bG
lu:
	qA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	if qB != 0 {
		f = qB
		goto bG
	}
	qC = 8637602
	qD = *(*int32)(unsafe.Add(a, uint32(qA)+4))
	if qD != 0 {
		goto lx
	}
	f3 = qC
ly:
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if EW == 64 {
		goto lz
	}
	qE = f3
lA:
	f = qE
	goto bG
lx:
	f3 = qD
	goto ly
lz:
	qE = qC
	goto lA
lv:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bV == 122 {
		n = 1
		goto d
	}
	if bV == 101 {
		goto lB
	}
	if 97 <= base.I32_extend8_s(bV) {
		goto lC
	}
	switch bV - 65 {
	case 0:
		goto lD
	default:
	case 4:
		goto lE
	case 7:
		goto lF
	case 11:
		goto lG
	case 13:
		goto lH
	case 19:
		goto lI
	}
b:
	n = 1
d:
	ri = n
	goto lw
lB:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if EY&223 != 76 {
		goto b
	}
	qF = 4
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if qG&223 == 76 {
		goto lJ
	}
	qH = qG
lK:
	f4 = qH & 255
	if base.B2i32(f4 == 0)|base.B2i32(f4 == 45) != 0 {
		n = qF
		goto d
	}
	if f4 != 95 {
		goto b
	}
	n = qF
	goto d
lJ:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	qH = EZ
	goto lK
lC:
	switch bV - 97 {
	case 0:
		goto lL
	default:
		goto b
	case 7:
	case 11:
		goto lM
	case 13:
		goto lN
	case 19:
		goto lO
	}
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if E6&223 != 89 {
		goto b
	}
	qW = 6
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if qX&223 == 69 {
		goto lP
	}
	qY = qX
lQ:
	f9 = qY & 255
	if base.B2i32(f9 == 0)|base.B2i32(f9 == 45) != 0 {
		n = qW
		goto d
	}
	if f9 != 95 {
		goto b
	}
	n = qW
	goto d
lN:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if E4&223 != 76 {
		goto b
	}
	qT = 5
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if qU&223 == 68 {
		goto lR
	}
	qV = qU
lS:
	f8 = qV & 255
	if base.B2i32(f8 == 0)|base.B2i32(f8 == 45) != 0 {
		n = qT
		goto d
	}
	if f8 != 95 {
		goto b
	}
	n = qT
	goto d
lM:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if qP&223 != 73 {
		goto lT
	}
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	qQ = E3
	qR = f + 3
lU:
	if qQ&223 != 84 {
		goto b
	}
	qS = 3
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(qR))))
	if base.B2i32(f7 == 0)|base.B2i32(f7 == 45) != 0 {
		n = qS
		goto d
	}
	if f7 != 95 {
		goto b
	}
	n = qS
	goto d
lL:
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if E1&223 != 90 {
		goto b
	}
	qM = 2
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if qN&223 == 69 {
		goto lV
	}
	qO = qN
lW:
	f6 = qO & 255
	if base.B2i32(f6 == 0)|base.B2i32(f6 == 45) != 0 {
		n = qM
		goto d
	}
	if f6 != 95 {
		goto b
	}
	n = qM
	goto d
lO:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if qI&223 != 85 {
		goto lX
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	qJ = E0
	qK = f + 3
lY:
	if qJ&223 != 82 {
		goto b
	}
	qL = 2
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(qK))))
	if base.B2i32(f5 == 0)|base.B2i32(f5 == 45) != 0 {
		n = qL
		goto d
	}
	if f5 != 95 {
		goto b
	}
	n = qL
	goto d
lX:
	qJ = qI
	qK = f + 2
	goto lY
lV:
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	qO = E2
	goto lW
lT:
	qQ = qP
	qR = f + 2
	goto lU
lR:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	qV = E5
	goto lS
lP:
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	qY = E7
	goto lQ
lF:
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if Fg&223 != 89 {
		goto b
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if rg&223 == 69 {
		goto lZ
	}
	rh = rg
l0:
	gf = rh & 255
	if base.B2i32(gf == 0)|base.B2i32(gf == 45)|base.B2i32(gf == 95) != 0 {
		n = 6
		goto d
	}
	goto b
lH:
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if Fe&223 != 76 {
		goto b
	}
	rd = 5
	re = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if re&223 == 68 {
		goto l1
	}
	rf = re
l2:
	ge = rf & 255
	if base.B2i32(ge == 0)|base.B2i32(ge == 45) != 0 {
		n = rd
		goto d
	}
	if ge != 95 {
		goto b
	}
	n = rd
	goto d
lE:
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if Fc&223 != 76 {
		goto b
	}
	ra = 4
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if rb&223 == 76 {
		goto l3
	}
	rc = rb
l4:
	gd = rc & 255
	if base.B2i32(gd == 0)|base.B2i32(gd == 45) != 0 {
		n = ra
		goto d
	}
	if gd != 95 {
		goto b
	}
	n = ra
	goto d
lG:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if q6&223 != 73 {
		goto l5
	}
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	q7 = Fb
	q8 = f + 3
l6:
	if q7&223 != 84 {
		goto b
	}
	q9 = 3
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(q8))))
	if base.B2i32(gc == 0)|base.B2i32(gc == 45) != 0 {
		n = q9
		goto d
	}
	if gc != 95 {
		goto b
	}
	n = q9
	goto d
lD:
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if E9&223 != 90 {
		goto b
	}
	q3 = 2
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if q4&223 == 69 {
		goto l7
	}
	q5 = q4
l8:
	gb = q5 & 255
	if base.B2i32(gb == 0)|base.B2i32(gb == 45) != 0 {
		n = q3
		goto d
	}
	if gb != 95 {
		goto b
	}
	n = q3
	goto d
lI:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if qZ&223 != 85 {
		goto l9
	}
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	q0 = E8
	q1 = f + 3
ma:
	if q0&223 != 82 {
		goto b
	}
	q2 = 2
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(q1))))
	if base.B2i32(ga == 0)|base.B2i32(ga == 45) != 0 {
		n = q2
		goto d
	}
	if ga != 95 {
		goto b
	}
	n = q2
	goto d
l9:
	q0 = qZ
	q1 = f + 2
	goto ma
l7:
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	q5 = Fa
	goto l8
l5:
	q7 = q6
	q8 = f + 2
	goto l6
l3:
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	rc = Fd
	goto l4
l1:
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	rf = Ff
	goto l2
lZ:
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	rh = Fh
	goto l0
ay:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto ax
fW:
	cL = Fl
	goto fX
fY:
	Fm = int32(*(*uint16)(unsafe.Add(a, uint32(gh))))
	if 1 < uint32(Fm) {
		goto ay
	}
	goto fZ
f1:
	aZ = *(*int32)(unsafe.Add(a, uint32(rk+gj<<2)))
	if base.B2i32(aZ == 0)|base.B2i32(aZ == ak) != 0 {
		goto ay
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gk = int32(*(*int16)(unsafe.Add(a, uint32(aZ)+4)))
	if gk < 0 {
		goto mb
	}
	a0 = gk >> 5
mc:
	if a0 == 0 {
		cO = cN
		goto b8
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if gk&2 != 0 {
		goto md
	}
	ro = Fp
me:
	rp = 0
	if rp < a0 {
		goto mf
	}
	rq = rp
mg:
	m.StepsLeft = b - 1
	Fq = Fn8749(m, ak, ro, a0>>31&a0, rq)
	a = m.M
	b = m.StepsLeft
	cO = cN
	goto b8
mb:
	a0 = Fo
	goto mc
md:
	ro = aZ + 6
	goto me
mf:
	rq = a0
	goto mg
f3:
	rB = FC
	goto f4
f5:
	m.StepsLeft = b - 1
	FD = Fn8750(m, x, c+304, 0)
	a = m.M
	b = m.StepsLeft
	goto I
aB:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto aA
f6:
	cR = FH
	goto f7
f8:
	FI = int32(*(*uint16)(unsafe.Add(a, uint32(gm))))
	if uint32(rC) < uint32(FI) {
		goto aB
	}
	goto f9
gb:
	a1 = *(*int32)(unsafe.Add(a, uint32(rD+gp<<2)))
	if base.B2i32(a1 == 0)|base.B2i32(a1 == bW) != 0 {
		goto aB
	}
	FK = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gq = int32(*(*int16)(unsafe.Add(a, uint32(a1)+4)))
	if gq < 0 {
		goto mh
	}
	a2 = gq >> 5
mi:
	if a2 == 0 {
		cU = cT
		goto cb
	}
	FL = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if gq&2 != 0 {
		goto mj
	}
	rH = FL
mk:
	rI = 0
	if rI < a2 {
		goto ml
	}
	rJ = rI
mm:
	m.StepsLeft = b - 1
	FM = Fn8749(m, bW, rH, a2>>31&a2, rJ)
	a = m.M
	b = m.StepsLeft
	cU = cT
	goto cb
mh:
	a2 = FK
	goto mi
mj:
	rH = a1 + 6
	goto mk
ml:
	rJ = a2
	goto mm
gc:
	gs = *(*int32)(unsafe.Add(a, uint32(al)+52))
	tx = 0
	if base.B2i32(gs == tx)|base.B2i32(gs == 25542640) == tx {
		goto mn
	}
mo:
	ty = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if 0 < ty {
		goto mp
	}
mq:
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if H9 == 0 {
		goto cz
	}
	tD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if tD == 25542640 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn1062(m, tD)
	a = m.M
	b = m.StepsLeft
cz:
	if al != 25542640 {
		goto mr
	}
ms:
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = 0
	goto gd
mn:
	m.StepsLeft = b - 1
	Fn1062(m, gs)
	a = m.M
	b = m.StepsLeft
	goto mo
mp:
	gt = 0
	tz = ty
	tA = 0
mt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(H7+gt)))
	tB = 0
	if base.B2i32(gu == tB)|base.B2i32(gu == 25542640) == tB {
		goto mu
	}
	gv = tz
mv:
	tC = tA + 1
	if tC < gv {
		gt = gt + 4
		tz = gv
		tA = tC
		goto mt
	}
	goto mq
mu:
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	H8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gv = H8
	goto mv
mr:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto ms
dv:
	tL = -1
	goto dw
dx:
	tN = Ii
	goto dy
dz:
	m.StepsLeft = b - 1
	Ij = Fn8750(m, bZ, w, 0)
	a = m.M
	b = m.StepsLeft
	goto t
ak:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto aj
dA:
	c3 = In
	goto dB
dC:
	Io = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
	if uint32(tO) < uint32(Io) {
		goto ak
	}
	goto dD
dF:
	a5 = *(*int32)(unsafe.Add(a, uint32(tP+gz<<2)))
	if base.B2i32(a5 == 0)|base.B2i32(a5 == av) != 0 {
		goto ak
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gA = int32(*(*int16)(unsafe.Add(a, uint32(a5)+4)))
	if gA < 0 {
		goto mw
	}
	a6 = gA >> 5
mx:
	if a6 == 0 {
		c6 = c5
		goto bM
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if gA&2 != 0 {
		goto my
	}
	tT = Ir
mz:
	tU = 0
	if tU < a6 {
		goto mA
	}
	tV = tU
mB:
	m.StepsLeft = b - 1
	Is = Fn8749(m, av, tT, a6>>31&a6, tV)
	a = m.M
	b = m.StepsLeft
	c6 = c5
	goto bM
mw:
	a6 = Iq
	goto mx
my:
	tT = a5 + 6
	goto mz
mA:
	tV = a6
	goto mB
dI:
	if t2 != 0 {
		goto mC
	}
mD:
	uc = 25884724
	m.StepsLeft = b - 1
	IM = Fn8749(m, l4+b0, uc, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = uc
	goto u
dH:
	IA = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+1204)) = uint16(IA)
	*(*int32)(unsafe.Add(a, uint32(i)+1200)) = 25837860
	t3 = i + 1200
	t4 = 25884724
	m.StepsLeft = b - 1
	IB = Fn8749(m, t3, t4, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t4
	if t2 != 0 {
		goto mE
	}
mF:
	b1 = l4 + b0
	ID = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	gC = int32(*(*int16)(unsafe.Add(a, uint32(b1+4))))
	if gC < 0 {
		goto mG
	}
	a7 = gC >> 5
mH:
	if a7 != 0 {
		goto mI
	}
mJ:
	t8 = 0
	m.StepsLeft = b - 1
	IG = Fn8750(m, b1, i+1200, t8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+1200)) = 25837860
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1204)))
	if IH&4 == t8 {
		goto u
	}
	II = *(*int32)(unsafe.Add(a, uint32(i)+1216))
	t9 = II - 4
	IJ = *(*int32)(unsafe.Add(a, uint32(t9)))
	ua = IJ - 1
	*(*int32)(unsafe.Add(a, uint32(t9))) = ua
	if ua != 0 {
		goto u
	}
	IK = *(*int32)(unsafe.Add(a, uint32(i)+1216))
	ub = IK - 4
	if ub == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, ub)
	a = m.M
	b = m.StepsLeft
	goto u
mE:
	*(*uint16)(unsafe.Add(a, uint32(i)+368)) = uint16(c0)
	m.StepsLeft = b - 1
	IC = Fn8749(m, t3, i+368, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto mF
mG:
	a7 = ID
	goto mH
mI:
	IE = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	if gC&2 != 0 {
		goto mK
	}
	t5 = IE
mL:
	t6 = 0
	if t6 < a7 {
		goto mM
	}
	t7 = t6
mN:
	m.StepsLeft = b - 1
	IF = Fn8749(m, i+1200, t5, a7>>31&a7, t7)
	a = m.M
	b = m.StepsLeft
	goto mJ
mK:
	t5 = b1 + 6
	goto mL
mM:
	t7 = a7
	goto mN
mC:
	*(*uint16)(unsafe.Add(a, uint32(i)+1200)) = uint16(c0)
	m.StepsLeft = b - 1
	IL = Fn8749(m, l4+b0, i+1200, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto mD
cS:
	gF = *(*int32)(unsafe.Add(a, uint32(am)+52))
	uq = 0
	if base.B2i32(gF == uq)|base.B2i32(gF == 25542640) == uq {
		goto mO
	}
mP:
	ur = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if 0 < ur {
		goto mQ
	}
mR:
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if I3 == 0 {
		goto cA
	}
	uw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uw == 25542640 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn1062(m, uw)
	a = m.M
	b = m.StepsLeft
cA:
	if am != 25542640 {
		goto mS
	}
mT:
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = 0
	goto cT
mO:
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
	goto mP
mQ:
	gG = 0
	us = ur
	ut = 0
mU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(I1+gG)))
	uu = 0
	if base.B2i32(gH == uu)|base.B2i32(gH == 25542640) == uu {
		goto mV
	}
	gI = us
mW:
	uv = ut + 1
	if uv < gI {
		gG = gG + 4
		us = gI
		ut = uv
		goto mU
	}
	goto mR
mV:
	m.StepsLeft = b - 1
	Fn1062(m, gH)
	a = m.M
	b = m.StepsLeft
	I2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gI = I2
	goto mW
mS:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto mT
}
func Fn10031(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hk, rE, c, rF, rG, E, eE, eF, hl, eG, eH, cw, hm, eI, rH, rI int32
	var h, hn, rJ, rK, F, eJ, eK, ho, eL, eM, cx, hp, eN, rL, rM, w int32
	var hq, rN, rO, G, eO, eP, hr, eQ, eR, cy, hs, eS, rP, rQ, x, J int32
	var ht, eT, hu, hv, hw, aW, K, hx, hy, hz, bv, aL, hA, hB, ak, C int32
	var hC, rR, al, rS, eU, hD, hE, hF, rT, rU, rV, rW, rX, rY, rZ, r0 int32
	var r1, r2, r3, r4, s, hG, aX, r5, am, r6, eV, hH, hI, hJ, r7, r8 int32
	var r9, sa, sb, sc, sd, se, sf, sg, sh, si, j, an, i, hK, sj, ao int32
	var sk, eW, hL, hM, hN, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv int32
	var sw, k, hO, aY, sx, ap, sy, eX, hP, hQ, hR, sz, sA, sB, sC, sD int32
	var sE, sF, sG, sH, sI, sJ, sK, t, hS, aZ, sL, aq, sM, eY, hT, hU int32
	var hV, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, g, hW, a0 int32
	var sZ, ar, s0, eZ, hX, hY, hZ, s1, s2, s3, s4, s5, s6, s7, s8, s9 int32
	var ta, tb, tc, n, h0, a1, td, as, te, e0, h1, h2, h3, tf, tg, th int32
	var ti, tj, tk, tl, tm, tn, to, tp, tq, o, h4, a2, tr, at, ts, e1 int32
	var h5, h6, h7, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, p int32
	var h8, a3, tF, au, tG, e2, h9, ia, ib, tH, tI, tJ, tK, tL, tM, tN int32
	var tO, tP, tQ, tR, tS, e, ic, a4, tT, av, tU, e3, id, ie, ig, tV int32
	var tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, q, ih, a5, t7, aw int32
	var t8, e4, ii, ij, ik, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj int32
	var uk, l, ul, il, um, cz, un, uo, up, e5, cA, uq, im, ur, bw, bx int32
	var us, ut, uu, uv, uw, ux, uy, uz, uA, uB, ax, uC, uD, uE, in, uF int32
	var io, uG, ip, iq, cB, L, by, cC, cD, uH, ir, uI, is, uJ, it, uK int32
	var iu, iv, uL, uM, iw, uN, ix, uO, iy, uP, uQ, iz, uR, iA, uS, iB int32
	var e6, iC, uT, bz, iD, uU, e7, bA, uV, cE, ba, e8, iE, uW, iF, iG int32
	var bn, bB, a6, cF, cG, cH, iH, iI, iJ, iK, iL, iM, e9, iN, uX, fa int32
	var iO, uY, iP, uZ, iQ, iR, iS, u0, fb, u1, iT, bb, u2, u3, fc, iU int32
	var cI, u4, u5, u6, u7, u8, iV, u9, bC, va, vb, vc, vd, ve, vf, iW int32
	var vg, iX, vh, iY, vi, vj, vk, vl, fd, cJ, vm, iZ, vn, bD, bE, vo int32
	var vp, vq, vr, vs, vt, vu, vv, vw, vx, ay, vy, vz, vA, i0, vB, i1 int32
	var vC, i2, i3, cK, N, bF, cL, cM, vD, i4, vE, i5, vF, i6, vG, i7 int32
	var i8, vH, vI, i9, vJ, ja, vK, jb, vL, vM, jc, vN, jd, vO, je, fe int32
	var jf, vP, bG, jg, vQ, ff, bH, vR, cN, bc, fg, jh, vS, ji, jj, bo int32
	var bI, a7, cO, cP, cQ, jk, jl, jm, jn, jo, jp, fh, jq, vT, fi, jr int32
	var vU, js, vV, jt, ju, vW, jv, fj, vX, vY, bd, vZ, v0, fk, jw, cR int32
	var v1, v2, v3, v4, v5, jx, v6, bJ, v7, v8, v9, wa, wb, wc, jy, wd int32
	var jz, we, jA, wf, wg, wh, bK, wi, fl, cS, wj, jB, wk, bL, bM, wl int32
	var wm, wn, wo, wp, wq, wr, ws, wt, wu, az, wv, O, bN, cT, cU, ww int32
	var jC, wx, jD, wy, jE, wz, jF, jG, wA, wB, jH, wC, jI, wD, jJ, wE int32
	var wF, jK, wG, jL, wH, jM, fm, jN, wI, bO, jO, wJ, wK, wL, jP, wM int32
	var jQ, wN, jR, jS, fn, wO, fo, jT, fp, wP, bP, wQ, bp, fq, jU, jV int32
	var jW, cV, fr, jX, wR, jY, jZ, j0, j1, j2, wS, wT, wU, j3, wV, j4 int32
	var wW, j5, wX, wY, wZ, w0, y, w1, fs, cW, w2, j6, w3, bQ, bR, w4 int32
	var w5, w6, w7, w8, w9, xa, xb, xc, xd, aA, xe, bS, cX, cY, xf, j7 int32
	var xg, j8, xh, j9, xi, ka, kb, xj, xk, kc, xl, kd, xm, ke, xn, xo int32
	var kf, xp, kg, xq, kh, ft, ki, xr, bT, kj, xs, xt, kk, xu, kl, xv int32
	var km, xw, xx, kn, xy, ko, fu, r, xz, xA, kp, xB, xC, xD, kq, kr int32
	var xE, fv, be, ks, kt, fw, ku, bU, kv, xF, kw, fx, fy, kx, cZ, xG int32
	var ky, fz, kz, xH, xI, fA, fB, xJ, kA, kB, fC, fD, fE, kC, kD, kE int32
	var c0, kF, kG, xK, kH, xL, fF, ah, xM, xN, kI, xO, bV, xP, kJ, xQ int32
	var c1, fG, kK, fH, kL, xR, kM, xS, xT, xU, xV, xW, kN, xX, xY, xZ int32
	var x0, x1, x2, x3, u, x4, D, x5, c2, x6, aB, fI, x7, fJ, x8, fK int32
	var kO, fL, fM, kP, x9, kQ, kR, kS, kT, kU, kV, kW, aC, aD, kX, ya int32
	var kY, yb, kZ, yc, k0, yd, c3, ye, yf, yg, yh, k1, k2, k3, yi, yj int32
	var yk, k4, yl, k5, ym, k6, yn, yo, c4, fN, yp, k7, k8, c5, yq, aM int32
	var bf, c6, yr, c7, ys, yt, bW, yu, yv, yw, yx, yy, yz, yA, yB, yC int32
	var Z, yD, P, bX, c8, c9, yE, k9, yF, la, yG, lb, yH, lc, ld, yI int32
	var yJ, le, yK, lf, yL, lg, yM, yN, lh, yO, li, yP, lj, fO, lk, yQ int32
	var bY, ll, yR, yS, lm, yT, ln, yU, lo, yV, yW, yX, a8, lp, yY, bZ int32
	var yZ, y0, y1, y2, y3, lq, y4, lr, y5, ls, fP, y6, da, y7, y8, lt int32
	var y9, lu, za, lv, zb, db, H, lw, dc, zc, lx, fQ, ly, dd, lz, lA int32
	var zd, ze, zf, lB, zg, zh, aa, zi, b0, zj, lC, zk, de, fR, lD, fS int32
	var lE, zl, lF, zm, zn, zo, zp, zq, lG, zr, zs, zt, zu, zv, zw, zx int32
	var z, zy, b1, v, zz, aE, fT, zA, fU, zB, fV, lH, fW, fX, lI, zC int32
	var lJ, lK, lL, lM, lN, lO, lP, aF, aG, lQ, zD, lR, zE, lS, zF, lT int32
	var zG, df, zH, zI, zJ, zK, lU, lV, lW, zL, zM, zN, lX, zO, lY, zP int32
	var lZ, zQ, zR, zS, l1, fY, zT, Q, b2, dg, dh, zU, l2, zV, l3, zW int32
	var l4, zX, l5, l6, zY, zZ, l7, z0, l8, z1, l9, z2, z3, ma, z4, mb int32
	var z5, mc, fZ, md, z6, b3, me, z7, z8, mf, z9, mg, Aa, mh, Ab, mi int32
	var di, Ac, mj, f0, mk, dj, ml, mm, Ad, Ae, f1, dk, mn, Af, Ag, mo int32
	var Ah, mp, Ai, mq, A, Aj, Ak, mr, Al, ms, mt, ab, Am, mu, dl, f2 int32
	var f3, An, f4, dm, mv, f5, mw, f6, mx, bq, Ao, my, f7, f8, mz, dn int32
	var Ap, mA, f9, mB, Aq, mC, do, mD, dp, Ar, ga, gb, mE, b4, gc, mF int32
	var gd, As, mG, mH, At, ge, gf, mI, b5, Au, dq, aN, mJ, Av, mK, Aw int32
	var Ax, Ay, mL, gg, mM, b6, dr, gh, mN, Az, mO, mP, AA, AB, AC, b7 int32
	var ds, mQ, gi, gj, AD, mR, AE, mS, b8, AF, AG, AH, AI, mT, mU, mV int32
	var AJ, dt, gk, du, mW, AK, AL, AM, mX, AN, mY, AO, mZ, AP, AQ, m0 int32
	var AR, m1, AS, m2, AT, AU, AV, AW, AX, ai, AY, b9, AZ, m3, A0, dv int32
	var gl, m4, gm, m5, A1, m6, A2, A3, A4, A5, A6, m7, A7, A8, A9, Ba int32
	var Bb, Bc, Bd, f, Be, Bf, Bg, Bh, I, dw, Bi, dx, Bj, Bk, ca, Bl int32
	var Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, ac, Bu, R, cb, dy, dz, Bv, m8 int32
	var Bw, m9, Bx, na, By, nb, nc, Bz, BA, nd, BB, ne, BC, nf, BD, BE int32
	var ng, BF, nh, BG, ni, gn, nj, BH, cc, nk, cd, BI, BJ, nl, BK, nm int32
	var BL, nn, BM, BN, aO, br, dA, BO, dB, BP, BQ, ce, BR, BS, BT, BU int32
	var BV, BW, BX, BY, BZ, ad, B0, S, cf, dC, dD, B1, no, B2, np, B3 int32
	var nq, B4, nr, ns, B5, B6, nt, B7, nu, B8, nv, B9, Ca, nw, Cb, nx int32
	var Cc, ny, gp, nz, Cd, cg, nA, ch, Ce, Cf, nB, Cg, nC, Ch, nD, Ci int32
	var bg, aP, dE, Cj, dF, Ck, Cl, ci, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct int32
	var Cu, ae, Cv, T, cj, dG, dH, Cw, nE, Cx, nF, Cy, nG, Cz, nH, nI int32
	var CA, CB, nJ, CC, nK, CD, nL, CE, CF, nM, CG, nN, CH, nO, gq, nP int32
	var CI, ck, nQ, cl, CJ, CK, nR, CL, nS, CM, nT, CN, bs, dI, cm, nU int32
	var dJ, CO, gr, gs, nV, cn, gt, nW, gu, CP, nX, nY, CQ, gv, gw, nZ int32
	var co, CR, bt, CS, CT, CU, dK, CV, CW, n0, CX, n1, CY, n2, dL, CZ int32
	var C0, n3, C1, n4, C2, n5, dM, C3, C4, n6, C5, n7, C6, n8, n9, dN int32
	var C7, oa, gx, ob, dO, oc, od, C8, C9, Da, Db, bh, oe, of, gy, Dc int32
	var og, Dd, oh, De, oi, Df, Dg, Dh, oj, ok, bi, ol, om, gz, Di, on int32
	var Dj, oo, Dk, op, Dl, Dm, Dn, oq, or, gA, os, Do, Dp, ot, ou, ov int32
	var gB, ow, Dq, Dr, ox, oy, oz, bj, oA, oB, gC, Ds, oC, Dt, oD, Du int32
	var oE, Dv, Dw, Dx, oF, Dy, Dz, aj, DA, cp, DB, oG, DC, dP, gD, oH int32
	var gE, oI, DD, oJ, DE, DF, DG, DH, DI, oK, DJ, DK, DL, DM, DN, DO int32
	var DP, d, DQ, a9, gF, oL, gG, gH, gI, dQ, oM, gJ, gK, gL, oN, gM int32
	var gN, gO, dR, oO, gP, gQ, B, DR, aH, gR, DS, gS, DT, gT, oP, gU int32
	var gV, oQ, DU, oR, oS, oT, oU, oV, oW, oX, aI, aJ, oY, DV, oZ, DW int32
	var o0, DX, o1, DY, dS, DZ, D0, D1, D2, o2, o3, o4, D3, D4, D5, o5 int32
	var D6, o6, D7, o7, D8, bu, o8, aQ, D9, aR, dT, Ea, dU, Eb, Ec, cq int32
	var Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, af, Em, U, cr, dV, dW, En int32
	var o9, Eo, pa, Ep, pb, Eq, pc, pd, Er, Es, pe, Et, pf, Eu, pg, Ev int32
	var Ew, ph, Ex, pi, Ey, pj, gW, pk, Ez, cs, pl, EA, EB, pm, EC, pn int32
	var ED, po, EE, gX, EF, aS, pp, EG, pq, EH, EI, aK, EJ, EK, EL, EM int32
	var EN, EO, EP, EQ, ER, pr, ES, ps, ET, pt, pu, EU, pv, dX, EV, pw int32
	var gY, px, dY, py, pz, EW, EX, EY, EZ, pA, E0, pB, E1, pC, dZ, E2 int32
	var E3, pD, E4, pE, E5, pF, E6, E7, pG, E8, pH, E9, pI, pJ, d0, Fa int32
	var pK, gZ, pL, d1, pM, pN, Fb, Fc, aT, Fd, aU, d2, Fe, d3, Ff, Fg int32
	var ct, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, ag, Fq, V, cu, d4, d5 int32
	var Fr, pO, Fs, pP, Ft, pQ, Fu, pR, pS, Fv, Fw, pT, Fx, pU, Fy, pV int32
	var Fz, FA, pW, FB, pX, FC, pY, g0, pZ, FD, cv, p0, FE, FF, p1, FG int32
	var p2, FH, p3, FI, FJ, FK, FL, p4, FM, p5, FN, p6, p7, FO, FP, FQ int32
	var p8, FR, p9, FS, qa, qb, d6, FT, qc, g1, qd, d7, qe, qf, FU, FV int32
	var FW, FX, g2, qg, FY, g3, qh, g4, qi, qj, FZ, d8, F0, F1, aV, qk int32
	var F2, ql, F3, F4, d9, F5, F6, qm, g5, F7, F8, F9, Ga, Gb, g6, bk int32
	var bl, bm, ea, Gc, Gd, qn, Ge, qo, Gf, qp, eb, Gg, Gh, qq, Gi, qr int32
	var Gj, qs, ec, Gk, Gl, qt, Gm, qu, Gn, qv, ed, Go, Gp, qw, Gq, qx int32
	var Gr, qy, Gs, Gt, W, X, Y, qz, ee, Gu, qA, g7, qB, ef, qC, qD int32
	var Gv, Gw, qE, eg, Gx, qF, g8, qG, eh, qH, qI, Gy, Gz, qJ, ei, GA int32
	var qK, g9, qL, ej, qM, qN, GB, GC, qO, ek, GD, qP, ha, qQ, el, qR int32
	var qS, GE, GF, qT, em, GG, qU, hb, qV, en, qW, qX, GH, GI, qY, eo int32
	var GJ, qZ, hc, q0, ep, q1, q2, GK, GL, q3, eq, GM, q4, hd, q5, er int32
	var q6, q7, GN, GO, q8, es, GP, q9, he, ra, et, rb, rc, GQ, GR, rd int32
	var eu, GS, re, hf, rf, ev, rg, rh, GT, GU, ri, ew, GV, rj, hg, rk int32
	var ex, rl, rm, GW, GX, rn, ey, GY, ro, hh, rp, ez, rq, rr, GZ, G1 int32
	var rs, eA, G2, rt, hi, ru, eB, rv, rw, G3, G4, rx, eC, G5, ry, hj int32
	var rz, eD, rA, rB, G6, G7, G8, G9, Ha, Hb int32
	var rC, rD, Hc, Hd, He int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = u6, vb, v3, v8, wS, y0, AA, AG, CT, Dh, Dn, Dx, FJ
	hk = 0
	rE = m.G0
	c = rE - 512
	m.G0 = c
	rF = 4
	rG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if rG <= hk {
		goto cT
	}
cU:
	h = 0
bN:
	hn = 0
	rJ = 4
	rK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if rK <= hn {
		goto cV
	}
cW:
	w = 0
bO:
	hq = 0
	rN = 4
	rO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if rO <= hq {
		goto cX
	}
cY:
	x = 0
bP:
	m.StepsLeft = b - 1
	J = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto cZ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < hv {
		aW = hv
		goto O
	}
c0:
	hw = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = hw
	aW = hw
O:
	m.StepsLeft = b - 1
	K = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto c1
	}
	if 0 < aW {
		bv = aW
		goto P
	}
c2:
	hz = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = hz
	bv = hz
P:
	m.StepsLeft = b - 1
	aL = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto c3
	}
	if 0 < bv {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
F:
	*(*int32)(unsafe.Add(a, _consts[53])) = aL
	ak = 0
	m.StepsLeft = b - 1
	C = Fn8848(m, ak, ak, 8535962, 2, l0)
	a = m.M
	b = m.StepsLeft
	hC = 8449554
	rR = m.G0
	al = rR - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = hC
	if l0 == ak {
		s = ak
		goto q
	}
	rS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rS {
		s = ak
		goto q
	}
	if C == 0 {
		goto c4
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if base.B2i32(eU&-268435456 != 536870912)&base.B2i32(eU&-536870912 != 1073741824) == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	s = ak
q:
	m.G0 = al + 16
	hG = 8396083
	aX = 0
	r5 = m.G0
	am = r5 - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = hG
	if l0 == aX {
		j = aX
		goto r
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < r6 {
		j = aX
		goto r
	}
	if s == 0 {
		goto c6
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if base.B2i32(eV&-268435456 != 536870912)&base.B2i32(eV&-536870912 != 1073741824) == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	j = aX
r:
	m.G0 = am + 16
	an = 0
	m.StepsLeft = b - 1
	i = Fn8848(m, an, an, 8536756, 2, l0)
	a = m.M
	b = m.StepsLeft
	hK = 8443752
	sj = m.G0
	ao = sj - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = hK
	if l0 == an {
		k = an
		goto s
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < sk {
		k = an
		goto s
	}
	if i == 0 {
		goto c8
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(eW&-268435456 != 536870912)&base.B2i32(eW&-536870912 != 1073741824) == 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	k = an
s:
	m.G0 = ao + 16
	hO = 8395695
	aY = 0
	sx = m.G0
	ap = sx - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = hO
	if l0 == aY {
		t = aY
		goto t
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < sy {
		t = aY
		goto t
	}
	if i == 0 {
		goto da
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(eX&-268435456 != 536870912)&base.B2i32(eX&-536870912 != 1073741824) == 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	t = aY
t:
	m.G0 = ap + 16
	hS = 8475707
	aZ = 0
	sL = m.G0
	aq = sL - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = hS
	if l0 == aZ {
		g = aZ
		goto u
	}
	sM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < sM {
		g = aZ
		goto u
	}
	if t == 0 {
		goto dc
	}
	eY = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if base.B2i32(eY&-268435456 != 536870912)&base.B2i32(eY&-536870912 != 1073741824) == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	g = aZ
u:
	m.G0 = aq + 16
	hW = 8464462
	a0 = 0
	sZ = m.G0
	ar = sZ - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = hW
	if l0 == a0 {
		n = a0
		goto v
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < s0 {
		n = a0
		goto v
	}
	if g == 0 {
		goto de
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if base.B2i32(eZ&-268435456 != 536870912)&base.B2i32(eZ&-536870912 != 1073741824) == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	n = a0
v:
	m.G0 = ar + 16
	h0 = 8475686
	a1 = 0
	td = m.G0
	as = td - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = h0
	if l0 == a1 {
		o = a1
		goto w
	}
	te = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < te {
		o = a1
		goto w
	}
	if g == 0 {
		goto dg
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if base.B2i32(e0&-268435456 != 536870912)&base.B2i32(e0&-536870912 != 1073741824) == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	o = a1
w:
	m.G0 = as + 16
	h4 = 8469386
	a2 = 0
	tr = m.G0
	at = tr - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = h4
	if l0 == a2 {
		p = a2
		goto x
	}
	ts = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ts {
		p = a2
		goto x
	}
	if g == 0 {
		goto di
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if base.B2i32(e1&-268435456 != 536870912)&base.B2i32(e1&-536870912 != 1073741824) == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	p = a2
x:
	m.G0 = at + 16
	h8 = 8412899
	a3 = 0
	tF = m.G0
	au = tF - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = h8
	if l0 == a3 {
		e = a3
		goto y
	}
	tG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < tG {
		e = a3
		goto y
	}
	if i == 0 {
		goto dk
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(e2&-268435456 != 536870912)&base.B2i32(e2&-536870912 != 1073741824) == 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	e = a3
y:
	m.G0 = au + 16
	ic = 8578618
	a4 = 0
	tT = m.G0
	av = tT - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ic
	if l0 == a4 {
		q = a4
		goto z
	}
	tU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < tU {
		q = a4
		goto z
	}
	if e == 0 {
		goto dm
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(e3&-268435456 != 536870912)&base.B2i32(e3&-536870912 != 1073741824) == 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	q = a4
z:
	m.G0 = av + 16
	ih = 8494753
	a5 = 0
	t7 = m.G0
	aw = t7 - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ih
	if l0 == a5 {
		l = a5
		goto A
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < t8 {
		l = a5
		goto A
	}
	if e == 0 {
		goto do
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(e4&-268435456 != 536870912)&base.B2i32(e4&-536870912 != 1073741824) == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	l = a5
A:
	m.G0 = aw + 16
	*(*int32)(unsafe.Add(a, _consts[54])) = 5872
	*(*int32)(unsafe.Add(a, _consts[55])) = 1363
	ul = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ul {
		W = h
		X = w
		Y = x
		goto a
	}
	il = 4771
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = il
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = il
	um = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < um {
		W = h
		X = w
		Y = x
		goto a
	}
	cz = c + 446
	if n == 0 {
		goto bQ
	}
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = *(*int32)(unsafe.Add(a, uint32(n)+104))
	uo = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if uo-1 <= un {
		goto bQ
	}
	up = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(up)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = e5
	cA = c + 376
	if l0 == e5 {
		goto dr
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < uq {
		goto bR
	}
	if n == 0 {
		goto ds
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)+104))
	ur = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if im == ur-1 {
		goto dt
	}
	bw = im + 1
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+88))
	switch int32(uint32(bx) >> 28) {
	case 0, 6:
		goto du
	case 1, 7, 14:
		goto dv
	case 2, 4, 5:
		goto dw
	case 3:
		goto dx
	case 8, 9:
		goto dy
	default:
	}
bR:
	ax = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ax
	uC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < uC {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ax
	L = c + 440
	by = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if cC&16 == 0 {
		goto dA
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ax
	uU = *(*int32)(unsafe.Add(a, uint32(c)+456))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+444)))
	if e7&2 != 0 {
		goto dB
	}
	bA = uU
dC:
	uV = *(*int32)(unsafe.Add(a, uint32(c)+448))
	cE = base.I32_extend16_s(e7)
	if cE < 0 {
		goto dD
	}
	ba = int32(uint32(e7&65504) >> 5)
dE:
	if ba <= 0 {
		goto dF
	}
	e8 = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = e8 + bA
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(iE))))
	if uW == 126 {
		goto dH
	}
	iF = e8 + 2
	if ba<<1 != iF {
		e8 = iF
		goto dG
	}
	iG = 0
	bn = bA
	bB = iG
	a6 = ba
	cF = cE
	cG = iG
R:
	if bB != 0 {
		goto dI
	}
	cH = -1
dJ:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < iH {
		goto S
	}
	iI = 1
	if cF&iI != 0 {
		e9 = iI
		goto bS
	}
	iJ = c + 376
	if base.B2i32(bn == iJ)|base.B2i32(uint32(a6-7) < 4294967290) != 0 {
		goto bT
	}
	iK = a6 << 1
	if iK == 0 {
		goto bT
	}
	base.MemoryCopy(m, iJ, bn, iK)
bT:
	if cG != 0 {
		goto S
	}
	if uint32(a6) <= 5 {
		goto dK
	}
	if a6 == 6 {
		goto dL
	}
	iM = 15
dM:
	e9 = iM
bS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9
S:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 376
	if 0 < cH {
		goto dN
	}
	m.StepsLeft = b - 1
	bC = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto dO
	}
	vc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < vc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
bU:
	vd = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn8933(m, vd, bC, l0)
	a = m.M
	b = m.StepsLeft
T:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if ve&4 == 0 {
		goto U
	}
	vf = *(*int32)(unsafe.Add(a, uint32(c)+456))
	iW = vf - 4
	vg = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = vg - 1
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	if iX != 0 {
		goto U
	}
	vh = *(*int32)(unsafe.Add(a, uint32(c)+456))
	iY = vh - 4
	if iY == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, iY)
	a = m.M
	b = m.StepsLeft
U:
	vi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if vi <= 0 {
		goto dq
	}
	W = h
	X = w
	Y = x
a:
	if l == 0 {
		goto V
	}
	qz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if qz != 0 {
		goto dP
	}
dQ:
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qB = 0
	if base.B2i32(g7 == qB)|base.B2i32(g7 == 25542640) == qB {
		goto dR
	}
dS:
	ef = *(*int32)(unsafe.Add(a, uint32(l)+16))
	qC = 0
	if base.B2i32(ef == 25542640)|base.B2i32(ef == qC)|base.B2i32(ef == l+20) == qC {
		goto dT
	}
dU:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = qD
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = qD
	Gv = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if base.B2i32(l == 25542640)|base.B2i32(Gv != 19700503) != 0 {
		goto V
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if Gw != 19641227 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
V:
	if q == 0 {
		goto W
	}
	qE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if qE != 0 {
		goto dV
	}
dW:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	qG = 0
	if base.B2i32(g8 == qG)|base.B2i32(g8 == 25542640) == qG {
		goto dX
	}
dY:
	eh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	qH = 0
	if base.B2i32(eh == 25542640)|base.B2i32(eh == qH)|base.B2i32(eh == q+20) == qH {
		goto dZ
	}
d0:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = qI
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = qI
	Gy = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if base.B2i32(q == 25542640)|base.B2i32(Gy != 19700503) != 0 {
		goto W
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if Gz != 19641227 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
W:
	if e == 0 {
		goto X
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if qJ != 0 {
		goto d1
	}
d2:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qL = 0
	if base.B2i32(g9 == qL)|base.B2i32(g9 == 25542640) == qL {
		goto d3
	}
d4:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qM = 0
	if base.B2i32(ej == 25542640)|base.B2i32(ej == qM)|base.B2i32(ej == e+20) == qM {
		goto d5
	}
d6:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = qN
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = qN
	GB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(GB != 19700503) != 0 {
		goto X
	}
	GC = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if GC != 19641227 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
X:
	if p == 0 {
		goto Y
	}
	qO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if qO != 0 {
		goto d7
	}
d8:
	ha = *(*int32)(unsafe.Add(a, uint32(p)+8))
	qQ = 0
	if base.B2i32(ha == qQ)|base.B2i32(ha == 25542640) == qQ {
		goto d9
	}
ea:
	el = *(*int32)(unsafe.Add(a, uint32(p)+16))
	qR = 0
	if base.B2i32(el == 25542640)|base.B2i32(el == qR)|base.B2i32(el == p+20) == qR {
		goto eb
	}
ec:
	qS = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = qS
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = qS
	GE = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(GE != 19700503) != 0 {
		goto Y
	}
	GF = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if GF != 19641227 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
Y:
	if o == 0 {
		goto Z
	}
	qT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if qT != 0 {
		goto ed
	}
ee:
	hb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	qV = 0
	if base.B2i32(hb == qV)|base.B2i32(hb == 25542640) == qV {
		goto ef
	}
eg:
	en = *(*int32)(unsafe.Add(a, uint32(o)+16))
	qW = 0
	if base.B2i32(en == 25542640)|base.B2i32(en == qW)|base.B2i32(en == o+20) == qW {
		goto eh
	}
ei:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = qX
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = qX
	GH = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(GH != 19700503) != 0 {
		goto Z
	}
	GI = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if GI != 19641227 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
Z:
	if n == 0 {
		goto aa
	}
	qY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if qY != 0 {
		goto ej
	}
ek:
	hc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	q0 = 0
	if base.B2i32(hc == q0)|base.B2i32(hc == 25542640) == q0 {
		goto el
	}
em:
	ep = *(*int32)(unsafe.Add(a, uint32(n)+16))
	q1 = 0
	if base.B2i32(ep == 25542640)|base.B2i32(ep == q1)|base.B2i32(ep == n+20) == q1 {
		goto en
	}
eo:
	q2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = q2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = q2
	GK = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if base.B2i32(n == 25542640)|base.B2i32(GK != 19700503) != 0 {
		goto aa
	}
	GL = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if GL != 19641227 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
aa:
	if g == 0 {
		goto ab
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q3 != 0 {
		goto ep
	}
eq:
	hd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q5 = 0
	if base.B2i32(hd == q5)|base.B2i32(hd == 25542640) == q5 {
		goto er
	}
es:
	er = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q6 = 0
	if base.B2i32(er == 25542640)|base.B2i32(er == q6)|base.B2i32(er == g+20) == q6 {
		goto et
	}
eu:
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = q7
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q7
	GN = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(GN != 19700503) != 0 {
		goto ab
	}
	GO = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if GO != 19641227 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
ab:
	if t == 0 {
		goto ac
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if q8 != 0 {
		goto ev
	}
ew:
	he = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ra = 0
	if base.B2i32(he == ra)|base.B2i32(he == 25542640) == ra {
		goto ex
	}
ey:
	et = *(*int32)(unsafe.Add(a, uint32(t)+16))
	rb = 0
	if base.B2i32(et == 25542640)|base.B2i32(et == rb)|base.B2i32(et == t+20) == rb {
		goto ez
	}
eA:
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = rc
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = rc
	GQ = *(*int32)(unsafe.Add(a, uint32(t)+96))
	if base.B2i32(t == 25542640)|base.B2i32(GQ != 19700503) != 0 {
		goto ac
	}
	GR = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if GR != 19641227 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
ac:
	if k == 0 {
		goto ad
	}
	rd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if rd != 0 {
		goto eB
	}
eC:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	rf = 0
	if base.B2i32(hf == rf)|base.B2i32(hf == 25542640) == rf {
		goto eD
	}
eE:
	ev = *(*int32)(unsafe.Add(a, uint32(k)+16))
	rg = 0
	if base.B2i32(ev == 25542640)|base.B2i32(ev == rg)|base.B2i32(ev == k+20) == rg {
		goto eF
	}
eG:
	rh = 0
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = rh
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = rh
	GT = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if base.B2i32(k == 25542640)|base.B2i32(GT != 19700503) != 0 {
		goto ad
	}
	GU = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if GU != 19641227 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
ad:
	if i == 0 {
		goto ae
	}
	ri = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ri != 0 {
		goto eH
	}
eI:
	hg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	rk = 0
	if base.B2i32(hg == rk)|base.B2i32(hg == 25542640) == rk {
		goto eJ
	}
eK:
	ex = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rl = 0
	if base.B2i32(ex == 25542640)|base.B2i32(ex == rl)|base.B2i32(ex == i+20) == rl {
		goto eL
	}
eM:
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = rm
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = rm
	GW = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if base.B2i32(i == 25542640)|base.B2i32(GW != 19700503) != 0 {
		goto ae
	}
	GX = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if GX != 19641227 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
ae:
	if j == 0 {
		goto af
	}
	rn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if rn != 0 {
		goto eN
	}
eO:
	hh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	rp = 0
	if base.B2i32(hh == rp)|base.B2i32(hh == 25542640) == rp {
		goto eP
	}
eQ:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+16))
	rq = 0
	if base.B2i32(ez == 25542640)|base.B2i32(ez == rq)|base.B2i32(ez == j+20) == rq {
		goto eR
	}
eS:
	rr = 0
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = rr
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = rr
	GZ = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if base.B2i32(j == 25542640)|base.B2i32(GZ != 19700503) != 0 {
		goto af
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if G1 != 19641227 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
af:
	if s == 0 {
		goto ag
	}
	rs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if rs != 0 {
		goto eT
	}
eU:
	hi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ru = 0
	if base.B2i32(hi == ru)|base.B2i32(hi == 25542640) == ru {
		goto eV
	}
eW:
	eB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	rv = 0
	if base.B2i32(eB == 25542640)|base.B2i32(eB == rv)|base.B2i32(eB == s+20) == rv {
		goto eX
	}
eY:
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = rw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = rw
	G3 = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if base.B2i32(s == 25542640)|base.B2i32(G3 != 19700503) != 0 {
		goto ag
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if G4 != 19641227 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
ag:
	if C == 0 {
		goto ah
	}
	rx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if rx != 0 {
		goto eZ
	}
e0:
	hj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	rz = 0
	if base.B2i32(hj == rz)|base.B2i32(hj == 25542640) == rz {
		goto e1
	}
e2:
	eD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	rA = 0
	if base.B2i32(eD == 25542640)|base.B2i32(eD == rA)|base.B2i32(eD == C+20) == rA {
		goto e3
	}
e4:
	rB = 0
	*(*int32)(unsafe.Add(a, uint32(C)+84)) = rB
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = rB
	G6 = *(*int32)(unsafe.Add(a, uint32(C)+96))
	if base.B2i32(C == 25542640)|base.B2i32(G6 != 19700503) != 0 {
		goto ah
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(C)+100))
	if G7 != 19641227 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
ah:
	if K != 0 {
		goto e5
	}
e6:
	if J != 0 {
		goto e7
	}
e8:
	if Y != 0 {
		goto e9
	}
fa:
	if X != 0 {
		goto fb
	}
fc:
	if W != 0 {
		goto fd
	}
fe:
	m.G0 = c + 512
	m.StepsLeft = b
	return
cT:
	m.StepsLeft = b - 1
	E = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto ff
	}
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = hk
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4770
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 4776
	*(*uint8)(unsafe.Add(a, uint32(E)+48)) = uint8(rF)
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = 1056964608
	eE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = eE
	eF = eE * 12
	if eF == 0 {
		goto fg
	}
	m.StepsLeft = b - 1
	eG = Fn1061(m, eF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG == 0 {
		goto fh
	}
	eH = eG
fi:
	cw = eH
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cw))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(cw+8))) = 0
	hm = cw + 12
	if uint32(hm) < uint32(eF+eH) {
		cw = hm
		goto fj
	}
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = eI
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = eI
	rH = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+49)) = uint8(rH)
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(eE), float32(0.5)))
	rI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eI < rI {
		goto bV
	}
	h = E
	goto bN
ff:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	h = 0
	goto bN
bV:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto cU
fh:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto bV
fg:
	hl = 25542640
	*(*int32)(unsafe.Add(a, uint32(E))) = hl
	eH = hl
	goto fi
cV:
	m.StepsLeft = b - 1
	F = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto fk
	}
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hn
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(F)+48)) = uint8(rJ)
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = 1056964608
	eJ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = eJ
	eK = eJ * 12
	if eK == 0 {
		goto fl
	}
	m.StepsLeft = b - 1
	eL = Fn1061(m, eK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F))) = eL
	if eL == 0 {
		goto fm
	}
	eM = eL
fn:
	cx = eM
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cx))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(cx+8))) = 0
	hp = cx + 12
	if uint32(hp) < uint32(eK+eM) {
		cx = hp
		goto fo
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = eN
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = eN
	rL = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+49)) = uint8(rL)
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(eJ), float32(0.5)))
	rM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eN < rM {
		goto bW
	}
	w = F
	goto bO
fk:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	w = 0
	goto bO
bW:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto cW
fm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto bW
fl:
	ho = 25542640
	*(*int32)(unsafe.Add(a, uint32(F))) = ho
	eM = ho
	goto fn
cX:
	m.StepsLeft = b - 1
	G = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto fp
	}
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = hq
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4770
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 4776
	*(*uint8)(unsafe.Add(a, uint32(G)+48)) = uint8(rN)
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = 1056964608
	eO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = eO
	eP = eO * 12
	if eP == 0 {
		goto fq
	}
	m.StepsLeft = b - 1
	eQ = Fn1061(m, eP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = eQ
	if eQ == 0 {
		goto fr
	}
	eR = eQ
fs:
	cy = eR
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cy))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(cy+8))) = 0
	hs = cy + 12
	if uint32(hs) < uint32(eP+eR) {
		cy = hs
		goto ft
	}
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = eS
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = eS
	rP = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+49)) = uint8(rP)
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(eO), float32(0.5)))
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eS < rQ {
		goto bX
	}
	x = G
	goto bP
fp:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	x = 0
	goto bP
bX:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto cY
fr:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto bX
fq:
	hr = 25542640
	*(*int32)(unsafe.Add(a, uint32(G))) = hr
	eR = hr
	goto fs
cZ:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 4771
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ht
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = 25857440
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ht < eT {
		aW = eT
		goto O
	}
	m.StepsLeft = b - 1
	hu = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = hu
	if hu == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 8
	aW = eT
	goto O
c1:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 4771
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = hx
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = 25857440
	if hx < aW {
		bv = aW
		goto P
	}
	m.StepsLeft = b - 1
	hy = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = hy
	if hy == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 8
	bv = aW
	goto P
c3:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 4771
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = hA
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = 25857440
	if hA < bv {
		goto F
	}
	m.StepsLeft = b - 1
	hB = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = hB
	if hB != 0 {
		*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 8
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto F
c4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = ak
	goto q
c5:
	hD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hE = al + 8
	m.StepsLeft = b - 1
	hF = Fn8891(m, hD+20, eU, al+4, hE)
	a = m.M
	b = m.StepsLeft
	if hF == -1 {
		goto fu
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	r2 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	r3 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	m.StepsLeft = b - 1
	r4 = Fn8846(m, hD, hF, r1, -1, r2, r3, 0, ak, l0)
	a = m.M
	b = m.StepsLeft
	s = r4
	goto q
bY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	s = ak
	goto q
fu:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = hC
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+92)))
	if rT == 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	rU = Fn8856(m, C, hE, al+12, l0)
	a = m.M
	b = m.StepsLeft
	rV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rV {
		goto bY
	}
	rW = *(*int32)(unsafe.Add(a, uint32(al)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(al)+8))
	rY = *(*int32)(unsafe.Add(a, uint32(C+12)))
	rZ = *(*int32)(unsafe.Add(a, uint32(C+16)))
	m.StepsLeft = b - 1
	r0 = Fn8846(m, rU, rW, rX, -1, rY, rZ, 0, ak, l0)
	a = m.M
	b = m.StepsLeft
	s = r0
	goto q
c6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = aX
	goto r
c7:
	hH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hI = am + 8
	m.StepsLeft = b - 1
	hJ = Fn8891(m, hH+20, eV, am+4, hI)
	a = m.M
	b = m.StepsLeft
	if hJ == -1 {
		goto fv
	}
	sf = *(*int32)(unsafe.Add(a, uint32(am)+8))
	sg = *(*int32)(unsafe.Add(a, uint32(s+12)))
	sh = *(*int32)(unsafe.Add(a, uint32(s+16)))
	m.StepsLeft = b - 1
	si = Fn8846(m, hH, hJ, sf, -1, sg, sh, 0, aX, l0)
	a = m.M
	b = m.StepsLeft
	j = si
	goto r
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	j = aX
	goto r
fv:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = hG
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+92)))
	if r7 == 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	r8 = Fn8856(m, s, hI, am+12, l0)
	a = m.M
	b = m.StepsLeft
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < r9 {
		goto bZ
	}
	sa = *(*int32)(unsafe.Add(a, uint32(am)+12))
	sb = *(*int32)(unsafe.Add(a, uint32(am)+8))
	sc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	sd = *(*int32)(unsafe.Add(a, uint32(s+16)))
	m.StepsLeft = b - 1
	se = Fn8846(m, r8, sa, sb, -1, sc, sd, 0, aX, l0)
	a = m.M
	b = m.StepsLeft
	j = se
	goto r
c8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = an
	goto s
c9:
	hL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hM = ao + 8
	m.StepsLeft = b - 1
	hN = Fn8891(m, hL+20, eW, ao+4, hM)
	a = m.M
	b = m.StepsLeft
	if hN == -1 {
		goto fw
	}
	st = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	su = *(*int32)(unsafe.Add(a, uint32(i+12)))
	sv = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	sw = Fn8846(m, hL, hN, st, -1, su, sv, 0, an, l0)
	a = m.M
	b = m.StepsLeft
	k = sw
	goto s
b0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	k = an
	goto s
fw:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = hK
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if sl == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	sm = Fn8856(m, i, hM, ao+12, l0)
	a = m.M
	b = m.StepsLeft
	sn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < sn {
		goto b0
	}
	so = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	sp = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	sq = *(*int32)(unsafe.Add(a, uint32(i+12)))
	sr = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	ss = Fn8846(m, sm, so, sp, -1, sq, sr, 0, an, l0)
	a = m.M
	b = m.StepsLeft
	k = ss
	goto s
da:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = aY
	goto t
db:
	hP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hQ = ap + 8
	m.StepsLeft = b - 1
	hR = Fn8891(m, hP+20, eX, ap+4, hQ)
	a = m.M
	b = m.StepsLeft
	if hR == -1 {
		goto fx
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	sI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	sJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	sK = Fn8846(m, hP, hR, sH, -1, sI, sJ, 0, aY, l0)
	a = m.M
	b = m.StepsLeft
	t = sK
	goto t
b1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	t = aY
	goto t
fx:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = hO
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if sz == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	sA = Fn8856(m, i, hQ, ap+12, l0)
	a = m.M
	b = m.StepsLeft
	sB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < sB {
		goto b1
	}
	sC = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	sD = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	sE = *(*int32)(unsafe.Add(a, uint32(i+12)))
	sF = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	sG = Fn8846(m, sA, sC, sD, -1, sE, sF, 0, aY, l0)
	a = m.M
	b = m.StepsLeft
	t = sG
	goto t
dc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = aZ
	goto u
dd:
	hT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hU = aq + 8
	m.StepsLeft = b - 1
	hV = Fn8891(m, hT+20, eY, aq+4, hU)
	a = m.M
	b = m.StepsLeft
	if hV == -1 {
		goto fy
	}
	sV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(t+12)))
	sX = *(*int32)(unsafe.Add(a, uint32(t+16)))
	m.StepsLeft = b - 1
	sY = Fn8846(m, hT, hV, sV, -1, sW, sX, 0, aZ, l0)
	a = m.M
	b = m.StepsLeft
	g = sY
	goto u
b2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	g = aZ
	goto u
fy:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = hS
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+92)))
	if sN == 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	sO = Fn8856(m, t, hU, aq+12, l0)
	a = m.M
	b = m.StepsLeft
	sP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < sP {
		goto b2
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	sR = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	sS = *(*int32)(unsafe.Add(a, uint32(t+12)))
	sT = *(*int32)(unsafe.Add(a, uint32(t+16)))
	m.StepsLeft = b - 1
	sU = Fn8846(m, sO, sQ, sR, -1, sS, sT, 0, aZ, l0)
	a = m.M
	b = m.StepsLeft
	g = sU
	goto u
de:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = a0
	goto v
df:
	hX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hY = ar + 8
	m.StepsLeft = b - 1
	hZ = Fn8891(m, hX+20, eZ, ar+4, hY)
	a = m.M
	b = m.StepsLeft
	if hZ == -1 {
		goto fz
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(g+12)))
	tb = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	tc = Fn8846(m, hX, hZ, s9, -1, ta, tb, 0, a0, l0)
	a = m.M
	b = m.StepsLeft
	n = tc
	goto v
b3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	n = a0
	goto v
fz:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = hW
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if s1 == 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	s2 = Fn8856(m, g, hY, ar+12, l0)
	a = m.M
	b = m.StepsLeft
	s3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < s3 {
		goto b3
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	s5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	s6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	s7 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	s8 = Fn8846(m, s2, s4, s5, -1, s6, s7, 0, a0, l0)
	a = m.M
	b = m.StepsLeft
	n = s8
	goto v
dg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = a1
	goto w
dh:
	h1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h2 = as + 8
	m.StepsLeft = b - 1
	h3 = Fn8891(m, h1+20, e0, as+4, h2)
	a = m.M
	b = m.StepsLeft
	if h3 == -1 {
		goto fA
	}
	tn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	to = *(*int32)(unsafe.Add(a, uint32(g+12)))
	tp = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	tq = Fn8846(m, h1, h3, tn, -1, to, tp, 0, a1, l0)
	a = m.M
	b = m.StepsLeft
	o = tq
	goto w
b4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	o = a1
	goto w
fA:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = h0
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if tf == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	tg = Fn8856(m, g, h2, as+12, l0)
	a = m.M
	b = m.StepsLeft
	th = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < th {
		goto b4
	}
	ti = *(*int32)(unsafe.Add(a, uint32(as)+12))
	tj = *(*int32)(unsafe.Add(a, uint32(as)+8))
	tk = *(*int32)(unsafe.Add(a, uint32(g+12)))
	tl = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	tm = Fn8846(m, tg, ti, tj, -1, tk, tl, 0, a1, l0)
	a = m.M
	b = m.StepsLeft
	o = tm
	goto w
di:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = a2
	goto x
dj:
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h6 = at + 8
	m.StepsLeft = b - 1
	h7 = Fn8891(m, h5+20, e1, at+4, h6)
	a = m.M
	b = m.StepsLeft
	if h7 == -1 {
		goto fB
	}
	tB = *(*int32)(unsafe.Add(a, uint32(at)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	tD = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	tE = Fn8846(m, h5, h7, tB, -1, tC, tD, 0, a2, l0)
	a = m.M
	b = m.StepsLeft
	p = tE
	goto x
b5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	p = a2
	goto x
fB:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = h4
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if tt == 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	tu = Fn8856(m, g, h6, at+12, l0)
	a = m.M
	b = m.StepsLeft
	tv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < tv {
		goto b5
	}
	tw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	tx = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(g+12)))
	tz = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	tA = Fn8846(m, tu, tw, tx, -1, ty, tz, 0, a2, l0)
	a = m.M
	b = m.StepsLeft
	p = tA
	goto x
dk:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e = a3
	goto y
dl:
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ia = au + 8
	m.StepsLeft = b - 1
	ib = Fn8891(m, h9+20, e2, au+4, ia)
	a = m.M
	b = m.StepsLeft
	if ib == -1 {
		goto fC
	}
	tP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	tQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	tR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	tS = Fn8846(m, h9, ib, tP, -1, tQ, tR, 0, a3, l0)
	a = m.M
	b = m.StepsLeft
	e = tS
	goto y
b6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	e = a3
	goto y
fC:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = h8
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if tH == 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	tI = Fn8856(m, i, ia, au+12, l0)
	a = m.M
	b = m.StepsLeft
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < tJ {
		goto b6
	}
	tK = *(*int32)(unsafe.Add(a, uint32(au)+12))
	tL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	tM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	tN = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	tO = Fn8846(m, tI, tK, tL, -1, tM, tN, 0, a3, l0)
	a = m.M
	b = m.StepsLeft
	e = tO
	goto y
dm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = a4
	goto z
dn:
	id = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ie = av + 8
	m.StepsLeft = b - 1
	ig = Fn8891(m, id+20, e3, av+4, ie)
	a = m.M
	b = m.StepsLeft
	if ig == -1 {
		goto fD
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	t4 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	t5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	t6 = Fn8846(m, id, ig, t3, -1, t4, t5, 0, a4, l0)
	a = m.M
	b = m.StepsLeft
	q = t6
	goto z
b7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	q = a4
	goto z
fD:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ic
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if tV == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	tW = Fn8856(m, e, ie, av+12, l0)
	a = m.M
	b = m.StepsLeft
	tX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < tX {
		goto b7
	}
	tY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	tZ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	t0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	t1 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	t2 = Fn8846(m, tW, tY, tZ, -1, t0, t1, 0, a4, l0)
	a = m.M
	b = m.StepsLeft
	q = t2
	goto z
do:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = a5
	goto A
dp:
	ii = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ij = aw + 8
	m.StepsLeft = b - 1
	ik = Fn8891(m, ii+20, e4, aw+4, ij)
	a = m.M
	b = m.StepsLeft
	if ik == -1 {
		goto fE
	}
	uh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(e+12)))
	uj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	uk = Fn8846(m, ii, ik, uh, -1, ui, uj, 0, a5, l0)
	a = m.M
	b = m.StepsLeft
	l = uk
	goto A
b8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	l = a5
	goto A
fE:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ih
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if t9 == 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	ua = Fn8856(m, e, ij, aw+12, l0)
	a = m.M
	b = m.StepsLeft
	ub = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ub {
		goto b8
	}
	uc = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ud = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ue = *(*int32)(unsafe.Add(a, uint32(e+12)))
	uf = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	ug = Fn8846(m, ua, uc, ud, -1, ue, uf, 0, a5, l0)
	a = m.M
	b = m.StepsLeft
	l = ug
	goto A
bQ:
	if o == 0 {
		goto b9
	}
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vj = *(*int32)(unsafe.Add(a, uint32(o)+104))
	vk = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if vk-1 <= vj {
		goto b9
	}
	vl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(vl)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = fd
	cJ = c + 376
	if l0 == fd {
		goto fG
	}
	vm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < vm {
		goto ca
	}
	if o == 0 {
		goto fH
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+104))
	vn = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if iZ == vn-1 {
		goto fI
	}
	bD = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o)+88))
	switch int32(uint32(bE) >> 28) {
	case 0, 6:
		goto fJ
	case 1, 7, 14:
		goto fK
	case 2, 4, 5:
		goto fL
	case 3:
		goto fM
	case 8, 9:
		goto fN
	default:
	}
ca:
	ay = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ay
	vy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < vy {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ay
	N = c + 440
	bF = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if cL&16 == 0 {
		goto fP
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ay
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+456))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c)+444)))
	if ff&2 != 0 {
		goto fQ
	}
	bH = vQ
fR:
	vR = *(*int32)(unsafe.Add(a, uint32(c)+448))
	cN = base.I32_extend16_s(ff)
	if cN < 0 {
		goto fS
	}
	bc = int32(uint32(ff&65504) >> 5)
fT:
	if bc <= 0 {
		goto fU
	}
	fg = 0
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = fg + bH
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(jh))))
	if vS == 126 {
		goto fW
	}
	ji = fg + 2
	if bc<<1 != ji {
		fg = ji
		goto fV
	}
	jj = 0
	bo = bH
	bI = jj
	a7 = bc
	cO = cN
	cP = jj
aj:
	if bI != 0 {
		goto fX
	}
	cQ = -1
fY:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < jk {
		goto ak
	}
	jl = 1
	if cO&jl != 0 {
		fh = jl
		goto cb
	}
	jm = c + 376
	if base.B2i32(bo == jm)|base.B2i32(uint32(a7-7) < 4294967290) != 0 {
		goto cc
	}
	jn = a7 << 1
	if jn == 0 {
		goto cc
	}
	base.MemoryCopy(m, jm, bo, jn)
cc:
	if cP != 0 {
		goto ak
	}
	if uint32(a7) <= 5 {
		goto fZ
	}
	if a7 == 6 {
		goto f0
	}
	jp = 15
f1:
	fh = jp
cb:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fh
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 376
	if 0 < cQ {
		goto f2
	}
	m.StepsLeft = b - 1
	bJ = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto f3
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < v9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
cd:
	wa = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn8933(m, wa, bJ, l0)
	a = m.M
	b = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if wb&4 == 0 {
		goto al
	}
	wc = *(*int32)(unsafe.Add(a, uint32(c)+456))
	jy = wc - 4
	wd = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = wd - 1
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz
	if jz != 0 {
		goto al
	}
	we = *(*int32)(unsafe.Add(a, uint32(c)+456))
	jA = we - 4
	if jA == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, jA)
	a = m.M
	b = m.StepsLeft
al:
	wf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if wf <= 0 {
		goto fF
	}
	W = h
	X = w
	Y = x
	goto a
dr:
	ax = 0
	goto l
ds:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ax = 0
	goto l
dt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	ax = 0
	goto l
dv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	goto bR
dx:
	m.StepsLeft = b - 1
	uB = Fn8843(m, n, bx, bw, cA, l0)
	a = m.M
	b = m.StepsLeft
	ax = uB
	goto l
dy:
	uy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	uz = Fn8894(m, uy+20, bx, bw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uA = Fn8843(m, n, uz, bw, cA, l0)
	a = m.M
	b = m.StepsLeft
	ax = uA
	goto l
dw:
	uu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	uv = Fn8892(m, uu+20, bx, bw, e5)
	a = m.M
	b = m.StepsLeft
	uw = *(*int32)(unsafe.Add(a, uint32(n)+104))
	m.StepsLeft = b - 1
	ux = Fn8843(m, n, uv, uw, cA, l0)
	a = m.M
	b = m.StepsLeft
	ax = ux
	goto l
du:
	us = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	ut = Fn8876(m, us+20, bx, cA)
	a = m.M
	b = m.StepsLeft
	ax = ut
	goto l
dz:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if uD&4 == 0 {
		goto am
	}
	uE = *(*int32)(unsafe.Add(a, uint32(c)+456))
	in = uE - 4
	uF = *(*int32)(unsafe.Add(a, uint32(in)))
	io = uF - 1
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	if io != 0 {
		goto am
	}
	uG = *(*int32)(unsafe.Add(a, uint32(c)+456))
	ip = uG - 4
	if ip == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, ip)
	a = m.M
	b = m.StepsLeft
am:
	iq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(iq)
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = 0
	cB = 0
	bn = cB
	bB = cB
	a6 = cB
	cF = iq
	cG = cB
	goto R
dA:
	cD = *(*int32)(unsafe.Add(a, uint32(c+312)))
	if cD == 0 {
		goto f4
	}
	iu = -1
	iv = base.B2i32(by == iu)
	if iv&0|base.B2i32(by < iu) == 0 {
		goto f5
	}
f6:
	if cC&4 == 0 {
		goto an
	}
	uM = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iw = uM - 4
	uN = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = uN - 1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	if ix != 0 {
		goto an
	}
	uO = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iy = uO - 4
	if iy == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
an:
	uP = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(uP)
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	goto Q
f4:
	if cC&4 == 0 {
		goto ao
	}
	uH = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ir = uH - 4
	uI = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = uI - 1
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	if is != 0 {
		goto ao
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	it = uJ - 4
	if it == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, it)
	a = m.M
	b = m.StepsLeft
ao:
	uK = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(uK)
	goto Q
ce:
	if cC&4 == 0 {
		goto ap
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iz = uQ - 4
	uR = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = uR - 1
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	if iA != 0 {
		goto ap
	}
	uS = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iB = uS - 4
	if iB == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
ap:
	if by == -1 {
		goto f7
	}
	bz = by
f8:
	if bz <= 1023 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bz
	iD = 65512
ga:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cD
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(iD)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz + 1
	goto Q
f5:
	if iv|0 != 0 {
		goto ce
	}
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(cD+by<<1))))
	if uL == 0 {
		goto ce
	}
	goto f6
f7:
	e6 = 0
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = e6 + 2
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(cD+e6))))
	if uT != 0 {
		e6 = iC
		goto gb
	}
	bz = (iC - 2) >> 1
	goto f8
f9:
	iD = bz<<5 | 8
	goto ga
dB:
	bA = cz
	goto dC
dD:
	ba = uV
	goto dE
dF:
	bn = bA
	bB = 0
	a6 = ba
	cF = cE
	cG = int32(uint32(ba) >> 31)
	goto R
dH:
	bn = bA
	bB = iE
	a6 = ba
	cF = cE
	cG = 0
	goto R
dI:
	cH = (bB - bn) >> 1
	goto dJ
dK:
	iL = 0
	*(*uint16)(unsafe.Add(a, uint32(c+376+a6<<1))) = uint16(iL)
	if iH == -124 {
		e9 = iL
		goto bS
	}
	goto S
dL:
	iM = -124
	goto dM
dN:
	iN = cH + 1
	uX = *(*int32)(unsafe.Add(a, uint32(c)+448))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(c)+444)))
	if fa < 0 {
		goto gc
	}
	iO = fa >> 5
gd:
	if uint32(iN) < uint32(iO) {
		goto ge
	}
	iQ = 65535
gf:
	iR = c + 376 + cH<<1
	iS = 0
	*(*uint16)(unsafe.Add(a, uint32(iR))) = uint16(iS)
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if iS < u0 {
		goto T
	}
	fb = iR - 2
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	iT = u1
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iQ&65535) < uint32(iT&65535) {
		goto T
	}
	m.StepsLeft = b - 1
	bb = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
H:
	u7 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn8933(m, u7, bb, l0)
	a = m.M
	b = m.StepsLeft
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	iV = u8 + 1
	*(*uint16)(unsafe.Add(a, uint32(fb))) = uint16(iV)
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u9 <= 0 {
		iT = iV
		goto gg
	}
	goto T
gc:
	iO = uX
	goto gd
ge:
	uY = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if fa&2 != 0 {
		goto gi
	}
	iP = uY
gj:
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(iN<<1+iP))))
	iQ = uZ
	goto gf
gi:
	iP = cz
	goto gj
gh:
	u2 = 2
	*(*uint16)(unsafe.Add(a, uint32(bb)+4)) = uint16(u2)
	*(*int32)(unsafe.Add(a, uint32(bb))) = 25837860
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+376)))
	if u3 == 0 {
		goto H
	}
	fc = c + 378
	iU = 0
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = iU + 1
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(fc))))
	if u4 != 0 {
		fc = fc + 2
		iU = cI
		goto gk
	}
	if cI == 0 {
		goto H
	}
	if !(cI < 0) {
		m.StepsLeft = b - 1
		u6 = Fn8749(m, bb, c+376, 0, cI)
		a = m.M
		b = m.StepsLeft
		goto H
	}
	u5 = 1
	*(*uint16)(unsafe.Add(a, uint32(bb)+4)) = uint16(u5)
	*(*int64)(unsafe.Add(a, uint32(bb)+12)) = 0
	goto H
dO:
	va = 2
	*(*uint16)(unsafe.Add(a, uint32(bC)+4)) = uint16(va)
	*(*int32)(unsafe.Add(a, uint32(bC))) = 25837860
	m.StepsLeft = b - 1
	vb = Fn8750(m, bC, c+440, 0)
	a = m.M
	b = m.StepsLeft
	goto bU
b9:
	if p == 0 {
		goto cf
	}
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = *(*int32)(unsafe.Add(a, uint32(p)+104))
	wh = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if wh-1 <= wg {
		goto cf
	}
	m.StepsLeft = b - 1
	bK = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		goto I
	}
	wi = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(wi)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = fl
	cS = c + 376
	if l0 == fl {
		goto gm
	}
	wj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < wj {
		goto cg
	}
	if p == 0 {
		goto gn
	}
	jB = *(*int32)(unsafe.Add(a, uint32(p)+104))
	wk = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if jB == wk-1 {
		goto gp
	}
	bL = jB + 1
	*(*int32)(unsafe.Add(a, uint32(p)+104)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(p)+88))
	switch int32(uint32(bM) >> 28) {
	case 0, 6:
		goto gq
	case 1, 7, 14:
		goto gr
	case 2, 4, 5:
		goto gs
	case 3:
		goto gt
	case 8, 9:
		goto gu
	default:
	}
cg:
	az = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = az
	wv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if wv <= 0 {
		goto gv
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if wK&4 == 0 {
		goto aq
	}
	wL = *(*int32)(unsafe.Add(a, uint32(c)+456))
	jP = wL - 4
	wM = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = wM - 1
	*(*int32)(unsafe.Add(a, uint32(jP))) = jQ
	if jQ != 0 {
		goto aq
	}
	wN = *(*int32)(unsafe.Add(a, uint32(c)+456))
	jR = wN - 4
	if jR == 25542640 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, jR)
	a = m.M
	b = m.StepsLeft
aq:
	jS = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(jS)
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = 0
	fn = jS
gw:
	wO = 2
	*(*uint16)(unsafe.Add(a, uint32(bK)+4)) = uint16(wO)
	*(*int32)(unsafe.Add(a, uint32(bK))) = 25837860
	fo = base.I32_extend16_s(fn)
	jT = fo >> 5
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fp < 0 {
		goto gx
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if fo < 0 {
		goto gy
	}
	bp = jT
gz:
	if fp < bp {
		goto gA
	}
	fq = bp
gB:
	jU = 0
	if jU <= bp {
		goto gC
	}
	jV = jU
gD:
	jW = bp
	cV = bp - fq
	fr = jV
gE:
	jX = 0
	wR = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if fn&2 != 0 {
		goto gF
	}
	jY = wR
gG:
	jZ = jW - fr
	if cV < jZ {
		goto gH
	}
	j0 = jZ
gI:
	j1 = 0
	if j1 <= cV {
		goto gJ
	}
	j2 = j1
gK:
	m.StepsLeft = b - 1
	wS = Fn8759(m, bK, jX, jX, jY, fr, j2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if wT&4 == 0 {
		goto I
	}
	wU = *(*int32)(unsafe.Add(a, uint32(c)+456))
	j3 = wU - 4
	wV = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = wV - 1
	*(*int32)(unsafe.Add(a, uint32(j3))) = j4
	if j4 != 0 {
		goto I
	}
	wW = *(*int32)(unsafe.Add(a, uint32(c)+456))
	j5 = wW - 4
	if j5 == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, j5)
	a = m.M
	b = m.StepsLeft
I:
	wX = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn8933(m, wX, bK, l0)
	a = m.M
	b = m.StepsLeft
	wY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if wY <= 0 {
		goto gl
	}
	W = h
	X = w
	Y = x
	goto a
fG:
	ay = 0
	goto m
fH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ay = 0
	goto m
fI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	ay = 0
	goto m
fK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	goto ca
fM:
	m.StepsLeft = b - 1
	vx = Fn8843(m, o, bE, bD, cJ, l0)
	a = m.M
	b = m.StepsLeft
	ay = vx
	goto m
fN:
	vu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	vv = Fn8894(m, vu+20, bE, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vw = Fn8843(m, o, vv, bD, cJ, l0)
	a = m.M
	b = m.StepsLeft
	ay = vw
	goto m
fL:
	vq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	vr = Fn8892(m, vq+20, bE, bD, fd)
	a = m.M
	b = m.StepsLeft
	vs = *(*int32)(unsafe.Add(a, uint32(o)+104))
	m.StepsLeft = b - 1
	vt = Fn8843(m, o, vr, vs, cJ, l0)
	a = m.M
	b = m.StepsLeft
	ay = vt
	goto m
fJ:
	vo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	vp = Fn8876(m, vo+20, bE, cJ)
	a = m.M
	b = m.StepsLeft
	ay = vp
	goto m
fO:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if vz&4 == 0 {
		goto ar
	}
	vA = *(*int32)(unsafe.Add(a, uint32(c)+456))
	i0 = vA - 4
	vB = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = vB - 1
	*(*int32)(unsafe.Add(a, uint32(i0))) = i1
	if i1 != 0 {
		goto ar
	}
	vC = *(*int32)(unsafe.Add(a, uint32(c)+456))
	i2 = vC - 4
	if i2 == 25542640 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, i2)
	a = m.M
	b = m.StepsLeft
ar:
	i3 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(i3)
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = 0
	cK = 0
	bo = cK
	bI = cK
	a7 = cK
	cO = i3
	cP = cK
	goto aj
fP:
	cM = *(*int32)(unsafe.Add(a, uint32(c+312)))
	if cM == 0 {
		goto gL
	}
	i7 = -1
	i8 = base.B2i32(bF == i7)
	if i8&0|base.B2i32(bF < i7) == 0 {
		goto gM
	}
gN:
	if cL&4 == 0 {
		goto as
	}
	vI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	i9 = vI - 4
	vJ = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = vJ - 1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ja
	if ja != 0 {
		goto as
	}
	vK = *(*int32)(unsafe.Add(a, uint32(N)+16))
	jb = vK - 4
	if jb == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, jb)
	a = m.M
	b = m.StepsLeft
as:
	vL = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(vL)
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	goto ai
gL:
	if cL&4 == 0 {
		goto at
	}
	vD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	i4 = vD - 4
	vE = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = vE - 1
	*(*int32)(unsafe.Add(a, uint32(i4))) = i5
	if i5 != 0 {
		goto at
	}
	vF = *(*int32)(unsafe.Add(a, uint32(N)+16))
	i6 = vF - 4
	if i6 == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, i6)
	a = m.M
	b = m.StepsLeft
at:
	vG = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(vG)
	goto ai
ch:
	if cL&4 == 0 {
		goto au
	}
	vM = *(*int32)(unsafe.Add(a, uint32(N)+16))
	jc = vM - 4
	vN = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = vN - 1
	*(*int32)(unsafe.Add(a, uint32(jc))) = jd
	if jd != 0 {
		goto au
	}
	vO = *(*int32)(unsafe.Add(a, uint32(N)+16))
	je = vO - 4
	if je == 25542640 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, je)
	a = m.M
	b = m.StepsLeft
au:
	if bF == -1 {
		goto gO
	}
	bG = bF
gP:
	if bG <= 1023 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bG
	jg = 65512
gR:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cM
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(jg)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bG + 1
	goto ai
gM:
	if i8|0 != 0 {
		goto ch
	}
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(cM+bF<<1))))
	if vH == 0 {
		goto ch
	}
	goto gN
gO:
	fe = 0
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = fe + 2
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(cM+fe))))
	if vP != 0 {
		fe = jf
		goto gS
	}
	bG = (jf - 2) >> 1
	goto gP
gQ:
	jg = bG<<5 | 8
	goto gR
fQ:
	bH = cz
	goto fR
fS:
	bc = vR
	goto fT
fU:
	bo = bH
	bI = 0
	a7 = bc
	cO = cN
	cP = int32(uint32(bc) >> 31)
	goto aj
fW:
	bo = bH
	bI = jh
	a7 = bc
	cO = cN
	cP = 0
	goto aj
fX:
	cQ = (bI - bo) >> 1
	goto fY
fZ:
	jo = 0
	*(*uint16)(unsafe.Add(a, uint32(c+376+a7<<1))) = uint16(jo)
	if jk == -124 {
		fh = jo
		goto cb
	}
	goto ak
f0:
	jp = -124
	goto f1
f2:
	jq = cQ + 1
	vT = *(*int32)(unsafe.Add(a, uint32(c)+448))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(c)+444)))
	if fi < 0 {
		goto gT
	}
	jr = fi >> 5
gU:
	if uint32(jq) < uint32(jr) {
		goto gV
	}
	jt = 65535
gW:
	ju = c + 376 + cQ<<1
	vW = 0
	*(*uint16)(unsafe.Add(a, uint32(ju))) = uint16(vW)
	jv = jt & 65535
	fj = ju - 2
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
	if uint32(jv) < uint32(vX) {
		goto G
	}
	vY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < vY {
		goto G
	}
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bd = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
J:
	v4 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn8933(m, v4, bd, l0)
	a = m.M
	b = m.StepsLeft
	v5 = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
	jx = v5 + 1
	*(*uint16)(unsafe.Add(a, uint32(fj))) = uint16(jx)
	if uint32(jv) < uint32(jx&65535) {
		goto G
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v6 <= 0 {
		goto gX
	}
	goto G
gT:
	jr = vT
	goto gU
gV:
	vU = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if fi&2 != 0 {
		goto gZ
	}
	js = vU
g0:
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(jq<<1+js))))
	jt = vV
	goto gW
gZ:
	js = cz
	goto g0
gY:
	vZ = 2
	*(*uint16)(unsafe.Add(a, uint32(bd)+4)) = uint16(vZ)
	*(*int32)(unsafe.Add(a, uint32(bd))) = 25837860
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+376)))
	if v0 == 0 {
		goto J
	}
	fk = c + 378
	jw = 0
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = jw + 1
	v1 = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if v1 != 0 {
		fk = fk + 2
		jw = cR
		goto g1
	}
	if cR == 0 {
		goto J
	}
	if !(cR < 0) {
		m.StepsLeft = b - 1
		v3 = Fn8749(m, bd, c+376, 0, cR)
		a = m.M
		b = m.StepsLeft
		goto J
	}
	v2 = 1
	*(*uint16)(unsafe.Add(a, uint32(bd)+4)) = uint16(v2)
	*(*int64)(unsafe.Add(a, uint32(bd)+12)) = 0
	goto J
f3:
	v7 = 2
	*(*uint16)(unsafe.Add(a, uint32(bJ)+4)) = uint16(v7)
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 25837860
	m.StepsLeft = b - 1
	v8 = Fn8750(m, bJ, c+440, 0)
	a = m.M
	b = m.StepsLeft
	goto cd
cf:
	if q == 0 {
		goto ci
	}
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(q)+104))
	w0 = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if w0-1 <= wZ {
		goto ci
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto cj
	}
	w1 = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(w1)
	*(*int32)(unsafe.Add(a, uint32(y))) = 25837860
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = fs
	cW = c + 440
	if l0 == fs {
		goto g3
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < w2 {
		goto ck
	}
	if q == 0 {
		goto g4
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(q)+104))
	w3 = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if j6 == w3-1 {
		goto g5
	}
	bQ = j6 + 1
	*(*int32)(unsafe.Add(a, uint32(q)+104)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+88))
	switch int32(uint32(bR) >> 28) {
	case 0, 6:
		goto g6
	case 1, 7, 14:
		goto g7
	case 2, 4, 5:
		goto g8
	case 3:
		goto g9
	case 8, 9:
		goto ha
	default:
	}
ck:
	aA = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aA
	xe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if xe <= 0 {
		goto hb
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if xs&4 == 0 {
		goto av
	}
	xt = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kk = xt - 4
	xu = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = xu - 1
	*(*int32)(unsafe.Add(a, uint32(kk))) = kl
	if kl != 0 {
		goto av
	}
	xv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	km = xv - 4
	if km == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, km)
	a = m.M
	b = m.StepsLeft
av:
	xw = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(xw)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
cj:
	m.StepsLeft = b - 1
	Fn8933(m, J, y, l0)
	a = m.M
	b = m.StepsLeft
	xx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if xx <= 0 {
		goto g2
	}
	W = h
	X = w
	Y = x
	goto a
gm:
	az = 0
	goto n
gn:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = 0
	goto n
gp:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	az = 0
	goto n
gr:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	goto cg
gt:
	m.StepsLeft = b - 1
	wu = Fn8843(m, p, bM, bL, cS, l0)
	a = m.M
	b = m.StepsLeft
	az = wu
	goto n
gu:
	wr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	ws = Fn8894(m, wr+20, bM, bL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wt = Fn8843(m, p, ws, bL, cS, l0)
	a = m.M
	b = m.StepsLeft
	az = wt
	goto n
gs:
	wn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	wo = Fn8892(m, wn+20, bM, bL, fl)
	a = m.M
	b = m.StepsLeft
	wp = *(*int32)(unsafe.Add(a, uint32(p)+104))
	m.StepsLeft = b - 1
	wq = Fn8843(m, p, wo, wp, cS, l0)
	a = m.M
	b = m.StepsLeft
	az = wq
	goto n
gq:
	wl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	wm = Fn8876(m, wl+20, bM, cS)
	a = m.M
	b = m.StepsLeft
	az = wm
	goto n
gv:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = az
	O = c + 440
	bN = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if cT&16 == 0 {
		goto hc
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = az
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+444)))
	fn = wJ
	goto gw
hc:
	cU = *(*int32)(unsafe.Add(a, uint32(c+312)))
	if cU == 0 {
		goto hd
	}
	jF = -1
	jG = base.B2i32(bN == jF)
	if jG&0|base.B2i32(bN < jF) == 0 {
		goto he
	}
hf:
	if cT&4 == 0 {
		goto ax
	}
	wB = *(*int32)(unsafe.Add(a, uint32(O)+16))
	jH = wB - 4
	wC = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = wC - 1
	*(*int32)(unsafe.Add(a, uint32(jH))) = jI
	if jI != 0 {
		goto ax
	}
	wD = *(*int32)(unsafe.Add(a, uint32(O)+16))
	jJ = wD - 4
	if jJ == 25542640 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, jJ)
	a = m.M
	b = m.StepsLeft
ax:
	wE = 1
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(wE)
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	goto aw
hd:
	if cT&4 == 0 {
		goto ay
	}
	ww = *(*int32)(unsafe.Add(a, uint32(O)+16))
	jC = ww - 4
	wx = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = wx - 1
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	if jD != 0 {
		goto ay
	}
	wy = *(*int32)(unsafe.Add(a, uint32(O)+16))
	jE = wy - 4
	if jE == 25542640 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, jE)
	a = m.M
	b = m.StepsLeft
ay:
	wz = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(wz)
	goto aw
cl:
	if cT&4 == 0 {
		goto az
	}
	wF = *(*int32)(unsafe.Add(a, uint32(O)+16))
	jK = wF - 4
	wG = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = wG - 1
	*(*int32)(unsafe.Add(a, uint32(jK))) = jL
	if jL != 0 {
		goto az
	}
	wH = *(*int32)(unsafe.Add(a, uint32(O)+16))
	jM = wH - 4
	if jM == 25542640 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, jM)
	a = m.M
	b = m.StepsLeft
az:
	if bN == -1 {
		goto hg
	}
	bO = bN
hh:
	if bO <= 1023 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bO
	jO = 65512
hj:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cU
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(jO)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bO + 1
	goto aw
he:
	if jG|0 != 0 {
		goto cl
	}
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(cU+bN<<1))))
	if wA == 0 {
		goto cl
	}
	goto hf
hg:
	fm = 0
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = fm + 2
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(cU+fm))))
	if wI != 0 {
		fm = jN
		goto hk
	}
	bO = (jN - 2) >> 1
	goto hh
hi:
	jO = bO<<5 | 8
	goto hj
gx:
	wP = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if fo < 0 {
		goto hl
	}
	bP = jT
hm:
	jW = bP
	cV = bP
	fr = bP >> 31 & bP
	goto gE
hl:
	bP = wP
	goto hm
gy:
	bp = wQ
	goto gz
gA:
	fq = fp
	goto gB
gC:
	jV = fq
	goto gD
gF:
	jY = c + 446
	goto gG
gH:
	j0 = cV
	goto gI
gJ:
	j2 = j0
	goto gK
ci:
	kn = *(*int32)(unsafe.Add(a, _consts[53]))
	xy = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	if 0 < xy {
		goto hn
	}
ho:
	fF = 0
	if l == fF {
		H = fF
		goto C
	}
	ah = fF
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xM = *(*int32)(unsafe.Add(a, uint32(l)+104))
	xN = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if xN-1 <= xM {
		H = ah
		goto C
	}
	kI = 0
	xO = m.G0
	bV = xO - 16
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = kI
	if l0 == kI {
		u = ah
		goto h
	}
	xP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < xP {
		u = ah
		goto h
	}
	if l == 0 {
		goto hq
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l)+104))
	xQ = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if kJ == xQ-1 {
		goto hr
	}
	c1 = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = c1
	fG = *(*int32)(unsafe.Add(a, uint32(l)+88))
	kK = int32(uint32(fG) >> 28)
	if 14 < uint32(kK) {
		u = ah
		goto h
	}
	fH = int32(1) << (uint(kK) % 32)
	if fH&16579 == 0 {
		goto hs
	}
	m.StepsLeft = b - 1
	xV = Fn8839(m, ah, l, l0)
	a = m.M
	b = m.StepsLeft
	u = xV
h:
	m.G0 = bV + 16
	x4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < x4 {
		H = u
		goto C
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
cm:
	m.StepsLeft = b - 1
	Fn8933(m, K, D, l0)
	a = m.M
	b = m.StepsLeft
	yo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < yo {
		H = u
		goto C
	}
	m.StepsLeft = b - 1
	c4 = Fn8593(m, h, D)
	a = m.M
	b = m.StepsLeft
	fN = 0
	if base.B2i32(c4 == fN)|base.B2i32(u == fN) == fN {
		goto hu
	}
hv:
	zb = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = zb
aA:
	if db <= 0 {
		ah = u
		goto hp
	}
	H = u
C:
	if H == 0 {
		goto aB
	}
	lw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if lw != 0 {
		goto hw
	}
hx:
	fQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ly = 0
	if base.B2i32(fQ == ly)|base.B2i32(fQ == 25542640) == ly {
		goto hy
	}
hz:
	dd = *(*int32)(unsafe.Add(a, uint32(H)+16))
	lz = 0
	if base.B2i32(dd == 25542640)|base.B2i32(dd == lz)|base.B2i32(dd == H+20) == lz {
		goto hA
	}
hB:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(H)+84)) = lA
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = lA
	zd = *(*int32)(unsafe.Add(a, uint32(H)+96))
	if base.B2i32(H == 25542640)|base.B2i32(zd != 19700503) != 0 {
		goto aB
	}
	ze = *(*int32)(unsafe.Add(a, uint32(H)+100))
	if ze != 19641227 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
aB:
	zf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < zf {
		goto K
	}
	if j == 0 {
		goto cn
	}
	lB = c + 446
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zg = *(*int32)(unsafe.Add(a, uint32(j)+104))
	zh = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if zh-1 <= zg {
		goto cn
	}
	aa = 0
	zi = m.G0
	b0 = zi - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = aa
	if l0 == aa {
		z = aa
		goto i
	}
	zj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < zj {
		z = aa
		goto i
	}
	if j == 0 {
		goto hD
	}
	lC = *(*int32)(unsafe.Add(a, uint32(j)+104))
	zk = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if lC == zk-1 {
		goto hE
	}
	de = lC + 1
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = de
	fR = *(*int32)(unsafe.Add(a, uint32(j)+88))
	lD = int32(uint32(fR) >> 28)
	if 14 < uint32(lD) {
		z = aa
		goto i
	}
	fS = int32(1) << (uint(lD) % 32)
	if fS&16579 == 0 {
		goto hF
	}
	m.StepsLeft = b - 1
	zp = Fn8839(m, aa, j, l0)
	a = m.M
	b = m.StepsLeft
	z = zp
i:
	m.G0 = b0 + 16
	if z != 0 {
		goto hG
	}
	b1 = aa
hH:
	m.StepsLeft = b - 1
	v = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto hI
	}
	zR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < zR {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
co:
	zS = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(zS)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	l1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = l1
	m.StepsLeft = b - 1
	fY = Fn8857(m, z, 8414075, c+376, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = fY
	zT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if zT <= l1 {
		goto hJ
	}
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if z7&4 == 0 {
		goto aC
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	mf = z8 - 4
	z9 = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = z9 - 1
	*(*int32)(unsafe.Add(a, uint32(mf))) = mg
	if mg != 0 {
		goto aC
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(c)+456))
	mh = Aa - 4
	if mh == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, mh)
	a = m.M
	b = m.StepsLeft
aC:
	Ab = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(Ab)
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = 0
hK:
	if z == 0 {
		goto aD
	}
	mi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if mi != 0 {
		goto hL
	}
hM:
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	mk = 0
	if base.B2i32(f0 == mk)|base.B2i32(f0 == 25542640) == mk {
		goto hN
	}
hO:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ml = 0
	if base.B2i32(dj == 25542640)|base.B2i32(dj == ml)|base.B2i32(dj == z+20) == ml {
		goto hP
	}
hQ:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = mm
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = mm
	Ad = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if base.B2i32(z == 25542640)|base.B2i32(Ad != 19700503) != 0 {
		goto aD
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if Ae != 19641227 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
aD:
	m.StepsLeft = b - 1
	f1 = Fn8593(m, h, c+440)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dk = Fn8593(m, h, v)
	a = m.M
	b = m.StepsLeft
	mn = 0
	if dk|base.B2i32(f1 == mn) == mn {
		goto hR
	}
	if dk == 0 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = 6
	dq = dk
cp:
	m.StepsLeft = b - 1
	aN = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto hT
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Aw {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
cq:
	*(*int32)(unsafe.Add(a, uint32(dq)+88)) = aN
	Ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ax {
		goto L
	}
	Ay = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+380)) = uint16(Ay)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 25837860
	mL = *(*int32)(unsafe.Add(a, uint32(c)+448))
	gg = int32(*(*int16)(unsafe.Add(a, uint32(c)+444)))
	if gg < 0 {
		goto hU
	}
	mM = gg >> 5
hV:
	if mM <= 0 {
		goto M
	}
	b6 = 1
	dr = 0
	gh = gg
	mN = mL
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Az = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if gh&2 != 0 {
		goto hX
	}
	mO = Az
hY:
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(mO+dr))))
	if mP != 32 {
		goto hZ
	}
	b7 = gh
	ds = mN
h0:
	mQ = base.I32_extend16_s(b7)
	gi = mQ >> 5
	if mQ < 0 {
		goto h1
	}
	gj = gi
h2:
	if uint32(gj) <= uint32(b6-1) {
		goto h3
	}
	AD = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if b7&2 != 0 {
		goto h4
	}
	mR = AD
h5:
	AE = int32(*(*uint16)(unsafe.Add(a, uint32(mR+dr))))
	if base.B2i32(AE != 32)&base.B2i32(b6 != gj) != 0 {
		dt = b7
		gk = gi
		du = ds
		goto cr
	}
	m.StepsLeft = b - 1
	mS = Fn8593(m, h, c+376)
	a = m.M
	b = m.StepsLeft
	if mS != 0 {
		goto h6
	}
h7:
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+380)))
	if mT&1 != 0 {
		goto h8
	}
	mU = mT & 30
h9:
	*(*uint16)(unsafe.Add(a, uint32(c)+380)) = uint16(mU)
	mV = int32(*(*int16)(unsafe.Add(a, uint32(c)+444)))
	AJ = *(*int32)(unsafe.Add(a, uint32(c)+448))
	dt = mV
	gk = mV >> 5
	du = AJ
cr:
	if base.I32_extend16_s(dt) < 0 {
		goto ia
	}
	mW = gk
ib:
	if b6 < mW {
		goto ic
	}
id:
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 25837860
	AL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+380)))
	if AL&4 == 0 {
		goto M
	}
	AM = *(*int32)(unsafe.Add(a, uint32(c)+392))
	mX = AM - 4
	AN = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = AN - 1
	*(*int32)(unsafe.Add(a, uint32(mX))) = mY
	if mY != 0 {
		goto M
	}
	AO = *(*int32)(unsafe.Add(a, uint32(c)+392))
	mZ = AO - 4
	if mZ == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, mZ)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if AP&4 == 0 {
		goto aE
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m0 = AQ - 4
	AR = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = AR - 1
	*(*int32)(unsafe.Add(a, uint32(m0))) = m1
	if m1 != 0 {
		goto aE
	}
	AS = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m2 = AS - 4
	if m2 == 25542640 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, m2)
	a = m.M
	b = m.StepsLeft
aE:
	if v == 0 {
		goto D
	}
	AT = *(*int32)(unsafe.Add(a, uint32(v)))
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+4))
	m.StepsLeft = b - 1
	m.T0[AU].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
D:
	AV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if AV <= 0 {
		goto hC
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 25894194
	Db = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(Db)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	Hc = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Hc
	bh = c + 440
	oe = c + 40
	of = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+4)))
	if of&17 != 0 {
		goto aF
	}
	gy = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	if gy == 0 {
		goto aF
	}
	if gy < 0 {
		goto ie
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(oe)))
	m.StepsLeft = b - 1
	Dh = Fn8749(m, bh, Dg, 0, gy)
	a = m.M
	b = m.StepsLeft
aF:
	m.StepsLeft = b - 1
	oj = Fn8593(m, h, bh)
	a = m.M
	b = m.StepsLeft
	if oj != 0 {
		goto ig
	}
ih:
	ok = 2
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = ok
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25894202
	*(*uint16)(unsafe.Add(a, uint32(c)+380)) = uint16(ok)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 25837860
	Hd = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Hd
	bi = c + 376
	ol = c + 32
	om = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+4)))
	if om&17 != 0 {
		goto aG
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	if gz == 0 {
		goto aG
	}
	if gz < 0 {
		goto ii
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(ol)))
	m.StepsLeft = b - 1
	Dn = Fn8749(m, bi, Dm, 0, gz)
	a = m.M
	b = m.StepsLeft
aG:
	m.StepsLeft = b - 1
	oq = Fn8593(m, h, bi)
	a = m.M
	b = m.StepsLeft
	if oq != 0 {
		goto ij
	}
ik:
	or = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if 0 < or {
		goto il
	}
im:
	ov = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if 0 < ov {
		goto in
	}
io:
	oz = 2
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = oz
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 25894208
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(oz)
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25837860
	He = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = He
	bj = c + 312
	oA = c + 24
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+4)))
	if oB&17 != 0 {
		goto aH
	}
	gC = *(*int32)(unsafe.Add(a, uint32(oA)+4))
	if gC == 0 {
		goto aH
	}
	if gC < 0 {
		goto ip
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(oA)))
	m.StepsLeft = b - 1
	Dx = Fn8749(m, bj, Dw, 0, gC)
	a = m.M
	b = m.StepsLeft
aH:
	m.StepsLeft = b - 1
	oF = Fn8593(m, h, bj)
	a = m.M
	b = m.StepsLeft
	if oF != 0 {
		goto iq
	}
ir:
	if e == 0 {
		goto aI
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Dz = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if Dz-1 <= Dy {
		goto aI
	}
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 0
	DA = m.G0
	cp = DA - 16
	m.G0 = cp
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = aj
	if l0 == aj {
		d = aj
		goto j
	}
	DB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < DB {
		d = aj
		goto j
	}
	if e == 0 {
		goto it
	}
	oG = *(*int32)(unsafe.Add(a, uint32(e)+104))
	DC = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if oG == DC-1 {
		goto iu
	}
	dP = oG + 1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = dP
	gD = *(*int32)(unsafe.Add(a, uint32(e)+88))
	oH = int32(uint32(gD) >> 28)
	if 14 < uint32(oH) {
		d = aj
		goto j
	}
	gE = int32(1) << (uint(oH) % 32)
	if gE&16579 == 0 {
		goto iv
	}
	m.StepsLeft = b - 1
	DH = Fn8839(m, aj, e, l0)
	a = m.M
	b = m.StepsLeft
	d = DH
j:
	m.G0 = cp + 16
	DQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if DQ <= 0 {
		goto iw
	}
	if d == 0 {
		bk = h
		bl = w
		bm = x
		goto B
	}
	if d == 0 {
		goto aJ
	}
	pv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if pv != 0 {
		goto ix
	}
iy:
	gY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	px = 0
	if base.B2i32(gY == px)|base.B2i32(gY == 25542640) == px {
		goto iz
	}
iA:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	py = 0
	if base.B2i32(dY == 25542640)|base.B2i32(dY == py)|base.B2i32(dY == d+20) == py {
		goto iB
	}
iC:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = pz
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = pz
	EW = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(EW != 19700503) != 0 {
		goto aJ
	}
	EX = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if EX != 19641227 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
aJ:
	bk = h
	bl = w
	bm = x
B:
	ea = c + 312
	*(*int32)(unsafe.Add(a, uint32(ea))) = 25837860
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+4)))
	if Gc&4 == 0 {
		goto aK
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	qn = Gd - 4
	Ge = *(*int32)(unsafe.Add(a, uint32(qn)))
	qo = Ge - 1
	*(*int32)(unsafe.Add(a, uint32(qn))) = qo
	if qo != 0 {
		goto aK
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	qp = Gf - 4
	if qp == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, qp)
	a = m.M
	b = m.StepsLeft
aK:
	eb = c + 376
	*(*int32)(unsafe.Add(a, uint32(eb))) = 25837860
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+4)))
	if Gg&4 == 0 {
		goto aL
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	qq = Gh - 4
	Gi = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = Gi - 1
	*(*int32)(unsafe.Add(a, uint32(qq))) = qr
	if qr != 0 {
		goto aL
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	qs = Gj - 4
	if qs == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, qs)
	a = m.M
	b = m.StepsLeft
aL:
	ec = c + 440
	*(*int32)(unsafe.Add(a, uint32(ec))) = 25837860
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+4)))
	if Gk&4 == 0 {
		goto aM
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	qt = Gl - 4
	Gm = *(*int32)(unsafe.Add(a, uint32(qt)))
	qu = Gm - 1
	*(*int32)(unsafe.Add(a, uint32(qt))) = qu
	if qu != 0 {
		goto aM
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	qv = Gn - 4
	if qv == 25542640 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, qv)
	a = m.M
	b = m.StepsLeft
aM:
	W = bk
	X = bl
	Y = bm
	goto a
g3:
	aA = 0
	goto o
g4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aA = 0
	goto o
g5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	aA = 0
	goto o
g7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	goto ck
g9:
	m.StepsLeft = b - 1
	xd = Fn8843(m, q, bR, bQ, cW, l0)
	a = m.M
	b = m.StepsLeft
	aA = xd
	goto o
ha:
	xa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	xb = Fn8894(m, xa+20, bR, bQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xc = Fn8843(m, q, xb, bQ, cW, l0)
	a = m.M
	b = m.StepsLeft
	aA = xc
	goto o
g8:
	w6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	w7 = Fn8892(m, w6+20, bR, bQ, fs)
	a = m.M
	b = m.StepsLeft
	w8 = *(*int32)(unsafe.Add(a, uint32(q)+104))
	m.StepsLeft = b - 1
	w9 = Fn8843(m, q, w7, w8, cW, l0)
	a = m.M
	b = m.StepsLeft
	aA = w9
	goto o
g6:
	w4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	w5 = Fn8876(m, w4+20, bR, cW)
	a = m.M
	b = m.StepsLeft
	aA = w5
	goto o
hb:
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = aA
	bS = *(*int32)(unsafe.Add(a, uint32(c)+440))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if cX&16 == 0 {
		goto iD
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aA
	goto cj
iD:
	cY = *(*int32)(unsafe.Add(a, uint32(c+376)))
	if cY == 0 {
		goto iE
	}
	ka = -1
	kb = base.B2i32(bS == ka)
	if kb&0|base.B2i32(bS < ka) == 0 {
		goto iF
	}
iG:
	if cX&4 == 0 {
		goto aO
	}
	xk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kc = xk - 4
	xl = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = xl - 1
	*(*int32)(unsafe.Add(a, uint32(kc))) = kd
	if kd != 0 {
		goto aO
	}
	xm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ke = xm - 4
	if ke == 25542640 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1062(m, ke)
	a = m.M
	b = m.StepsLeft
aO:
	xn = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(xn)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	goto aN
iE:
	if cX&4 == 0 {
		goto aP
	}
	xf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	j7 = xf - 4
	xg = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = xg - 1
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8
	if j8 != 0 {
		goto aP
	}
	xh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	j9 = xh - 4
	if j9 == 25542640 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, j9)
	a = m.M
	b = m.StepsLeft
aP:
	xi = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(xi)
	goto aN
cs:
	if cX&4 == 0 {
		goto aQ
	}
	xo = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kf = xo - 4
	xp = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = xp - 1
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg
	if kg != 0 {
		goto aQ
	}
	xq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kh = xq - 4
	if kh == 25542640 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, kh)
	a = m.M
	b = m.StepsLeft
aQ:
	if bS == -1 {
		goto iH
	}
	bT = bS
iI:
	if bT <= 1023 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bT
	kj = 65512
iK:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cY
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(kj)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bT + 1
	goto aN
iF:
	if kb|0 != 0 {
		goto cs
	}
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(cY+bS<<1))))
	if xj == 0 {
		goto cs
	}
	goto iG
iH:
	ft = 0
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = ft + 2
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(cY+ft))))
	if xr != 0 {
		ft = ki
		goto iL
	}
	bT = (ki - 2) >> 1
	goto iI
iJ:
	kj = bT<<5 | 8
	goto iK
hn:
	ko = kn
	fu = 0
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, 92)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = -1
	xA = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(xA)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(r))) = 25894224
	rC = 0
	*(*int64)(unsafe.Add(a, uint32(r)+76)) = rC
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(kp)
	*(*int64)(unsafe.Add(a, uint32(r)+84)) = rC
	xB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if xB <= kp {
		goto iO
	}
	m.StepsLeft = b - 1
	Fn10033(m, r)
	a = m.M
	b = m.StepsLeft
	W = h
	X = w
	Y = x
	goto a
iP:
	kH = 0
	xL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kH < xL {
		H = kH
		goto C
	}
	goto ho
iN:
	xz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < xz {
		W = h
		X = w
		Y = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	W = h
	X = w
	Y = x
	goto a
iO:
	xC = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	xD = *(*int32)(unsafe.Add(a, uint32(xC+fu<<2)))
	kq = 0
	m.StepsLeft = b - 1
	kr = Fn8750(m, r+8, xD, kq)
	a = m.M
	b = m.StepsLeft
	xE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fv = int32(*(*int16)(unsafe.Add(a, uint32(r)+12)))
	if fv < kq {
		goto iQ
	}
	be = fv >> 5
iR:
	ks = be & (be >> 31)
	kt = be - ks
	if be < kt {
		goto iS
	}
	fw = kt
iT:
	ku = 0
	if ku <= be {
		goto iU
	}
	bU = ku
iV:
	if 4 < bU {
		goto ct
	}
	kv = r + 4
	if 0 < bU {
		goto iW
	}
iX:
	if 3 < uint32(bU) {
		goto ct
	}
	xH = 0
	*(*uint8)(unsafe.Add(a, uint32(kv+bU))) = uint8(xH)
ct:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = 1
	xI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fA = int32(*(*int16)(unsafe.Add(a, uint32(r)+12)))
	if fA < 0 {
		goto iY
	}
	fB = fA >> 5
iZ:
	if fB <= 0 {
		goto cu
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if fA&2 != 0 {
		goto i0
	}
	kA = xJ
i1:
	kB = 0
	fC = kA
	fD = kB
	fE = kB
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(fC))))
	if uint32((kC-48)&65535) <= 9 {
		goto i3
	}
	if fD == 0 {
		goto cu
	}
	c0 = fE
i4:
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = r
	m.StepsLeft = b - 1
	Fn8594(m, c+440, w, c+140, c+136, 2, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = 4
i5:
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = kr
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = kr
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = r
	m.StepsLeft = b - 1
	Fn8594(m, c+440, h, c+132, c+128, 3, l0)
	a = m.M
	b = m.StepsLeft
	kF = fu + 1
	kG = *(*int32)(unsafe.Add(a, _consts[53]))
	xK = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	if xK <= kF {
		goto iP
	}
	ko = kG
	fu = kF
	goto iM
iQ:
	be = xE
	goto iR
iS:
	fw = be
	goto iT
iU:
	bU = fw
	goto iV
iW:
	xF = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if fv&2 != 0 {
		goto i6
	}
	kw = xF
i7:
	fx = kv
	fy = ks<<1 + kw
	kx = fw + 1
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(fy))))
	if uint32(cZ) <= 127 {
		goto i9
	}
ja:
	ky = 0
jb:
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(ky)
	fz = 1
	kz = kx - fz
	if fz < kz {
		fx = fx + fz
		fy = fy + 2
		kx = kz
		goto i8
	}
	goto iX
i6:
	kw = r + 14
	goto i7
i9:
	xG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cZ)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(xG)>>(uint(cZ)%32))&1 != 0 {
		ky = cZ
		goto jb
	}
	goto ja
cu:
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = -1
	goto i5
iY:
	fB = xI
	goto iZ
i0:
	kA = r + 14
	goto i1
i3:
	kD = fE*10 + kC - 48
	kE = fD + 1
	if fB != kE {
		fC = fC + 2
		fD = kE
		fE = kD
		goto i2
	}
	c0 = kD
	goto i4
hq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = ah
	goto h
hr:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	u = ah
	goto h
jc:
	xW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kN = 12
	m.StepsLeft = b - 1
	xX = Fn8892(m, xW+20, fG, c1, bV+kN)
	a = m.M
	b = m.StepsLeft
	xY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	xZ = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	x0 = *(*int32)(unsafe.Add(a, uint32(l)+104))
	x1 = *(*int32)(unsafe.Add(a, uint32(l+kN)))
	x2 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	m.StepsLeft = b - 1
	x3 = Fn8846(m, xY, xX, xZ, x0, x1, x2, 0, ah, l0)
	a = m.M
	b = m.StepsLeft
	u = x3
	goto h
hs:
	if fH&52 != 0 {
		goto jc
	}
	if fH&768 == 0 {
		u = ah
		goto h
	}
	kL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	xR = Fn8894(m, kL+20, fG, c1)
	a = m.M
	b = m.StepsLeft
	kM = 0
	xS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	xT = *(*int32)(unsafe.Add(a, uint32(l+16)))
	m.StepsLeft = b - 1
	xU = Fn8846(m, kL, xR, kM, c1, xS, xT, kM, ah, l0)
	a = m.M
	b = m.StepsLeft
	u = xU
	goto h
ht:
	if u == 0 {
		goto jd
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	x6 = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(x6)
	*(*int32)(unsafe.Add(a, uint32(D))) = 25837860
	if c2 != 0 {
		goto je
	}
aR:
	goto cm
jd:
	x5 = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(x5)
	*(*int32)(unsafe.Add(a, uint32(D))) = 25837860
	goto cm
je:
	m.StepsLeft = b - 1
	aB = Fn1018(m, c2)
	a = m.M
	b = m.StepsLeft
	fI = 0
	m.StepsLeft = b - 1
	x7 = Fn8754(m, D, aB, aB, fI, fI, fI)
	a = m.M
	b = m.StepsLeft
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if x7 != 0 {
		goto jf
	}
	if fJ&4 == 0 {
		goto aS
	}
	yk = *(*int32)(unsafe.Add(a, uint32(D)+16))
	k4 = yk - 4
	yl = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = yl - 1
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5
	if k5 != 0 {
		goto aS
	}
	ym = *(*int32)(unsafe.Add(a, uint32(D)+16))
	k6 = ym - 4
	if k6 == 25542640 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn1062(m, k6)
	a = m.M
	b = m.StepsLeft
aS:
	yn = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(yn)
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	goto aR
jf:
	if 0 < aB {
		goto jg
	}
	k3 = fJ
jh:
	yi = k3&31 | aB<<5
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(yi)
	goto aR
ji:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aB
	yj = k2 | 65504
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(yj)
	goto aR
jg:
	x8 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if fJ&2 != 0 {
		goto jj
	}
	fK = x8
jk:
	kO = aB & 7
	if kO == 0 {
		goto jl
	}
	fL = c2
	fM = fK
	kP = kO
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	*(*uint16)(unsafe.Add(a, uint32(fM))) = uint16(x9)
	kQ = fM + 2
	kR = 1
	kS = fL + kR
	kT = kP - kR
	if kT != 0 {
		fL = kS
		fM = kQ
		kP = kT
		goto jm
	}
	kU = kS
	kV = kQ
	kW = aB & -8
jn:
	if 8 <= uint32(aB) {
		goto jo
	}
jp:
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if 1023 < uint32(aB) {
		goto ji
	}
	k3 = k2
	goto jh
jj:
	fK = D + 6
	goto jk
jl:
	kU = c2
	kV = fK
	kW = aB
	goto jn
jo:
	aC = kU
	aD = kV
	kX = kW + 8
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(ya)
	kY = 2
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(aC+1))))
	*(*uint16)(unsafe.Add(a, uint32(aD+kY))) = uint16(yb)
	kZ = 4
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(aC+kY))))
	*(*uint16)(unsafe.Add(a, uint32(aD+kZ))) = uint16(yc)
	k0 = 6
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(aC+3))))
	*(*uint16)(unsafe.Add(a, uint32(aD+k0))) = uint16(yd)
	c3 = 8
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(aC+kZ))))
	*(*uint16)(unsafe.Add(a, uint32(aD+c3))) = uint16(ye)
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(aC+5))))
	*(*uint16)(unsafe.Add(a, uint32(aD+10))) = uint16(yf)
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(aC+k0))))
	*(*uint16)(unsafe.Add(a, uint32(aD+12))) = uint16(yg)
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(aC+7))))
	*(*uint16)(unsafe.Add(a, uint32(aD+14))) = uint16(yh)
	k1 = kX - c3
	if c3 < k1 {
		aC = aC + c3
		aD = aD + 16
		kX = k1
		goto jq
	}
	goto jp
hu:
	yp = *(*int32)(unsafe.Add(a, uint32(u)+108))
	k7 = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(yp <= k7)|base.B2i32(k7 < k8) != 0 {
		db = k8
		goto aA
	}
	c5 = 1
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(yq)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = aM
	bf = c5 - 1
	c6 = c + 376
	yr = m.G0
	c7 = yr - 16
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = aM
	if l0 == aM {
		Z = aM
		goto b
	}
	ys = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ys {
		Z = aM
		goto b
	}
	if u == 0 {
		goto js
	}
	if bf < 0 {
		goto cv
	}
	yt = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if yt <= bf {
		goto cv
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)+88))
	switch int32(uint32(bW) >> 28) {
	case 0, 6:
		goto jt
	case 1, 7, 14:
		goto ju
	case 2, 4, 5:
		goto jv
	case 3:
		goto jw
	case 8, 9:
		goto jx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	Z = aM
b:
	m.G0 = c7 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Z
	yD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if yD <= 0 {
		goto jy
	}
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if yR&4 == 0 {
		goto aT
	}
	yS = *(*int32)(unsafe.Add(a, uint32(c)+456))
	lm = yS - 4
	yT = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = yT - 1
	*(*int32)(unsafe.Add(a, uint32(lm))) = ln
	if ln != 0 {
		goto aT
	}
	yU = *(*int32)(unsafe.Add(a, uint32(c)+456))
	lo = yU - 4
	if lo == 25542640 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1062(m, lo)
	a = m.M
	b = m.StepsLeft
aT:
	yV = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(yV)
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = 0
jz:
	yW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if yW <= 0 {
		goto jA
	}
jB:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if y2&4 == 0 {
		goto aU
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	lq = y3 - 4
	y4 = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = y4 - 1
	*(*int32)(unsafe.Add(a, uint32(lq))) = lr
	if lr != 0 {
		goto aU
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	ls = y5 - 4
	if ls == 25542640 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, ls)
	a = m.M
	b = m.StepsLeft
aU:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	y6 = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if y6 <= c5 {
		db = fP
		goto aA
	}
	if fP <= 0 {
		c5 = c5 + 1
		goto jr
	}
	db = fP
	goto aA
jC:
	da = c + 440
	*(*int32)(unsafe.Add(a, uint32(da))) = 25837860
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+4)))
	if y7&4 == 0 {
		goto aV
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(da)+16))
	lt = y8 - 4
	y9 = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = y9 - 1
	*(*int32)(unsafe.Add(a, uint32(lt))) = lu
	if lu != 0 {
		goto aV
	}
	za = *(*int32)(unsafe.Add(a, uint32(da)+16))
	lv = za - 4
	if lv == 25542640 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn1062(m, lv)
	a = m.M
	b = m.StepsLeft
aV:
	goto hv
js:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = aM
	goto b
cv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Z = aM
	goto b
ju:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	Z = aM
	goto b
jw:
	m.StepsLeft = b - 1
	yC = Fn8843(m, u, bW, bf, c6, l0)
	a = m.M
	b = m.StepsLeft
	Z = yC
	goto b
jx:
	yz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	yA = Fn8894(m, yz+20, bW, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yB = Fn8843(m, u, yA, bf, c6, l0)
	a = m.M
	b = m.StepsLeft
	Z = yB
	goto b
jv:
	yw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	yx = Fn8892(m, yw+20, bW, bf, c7+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yy = Fn8843(m, u, yx, bf, c6, l0)
	a = m.M
	b = m.StepsLeft
	Z = yy
	goto b
jt:
	yu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	yv = Fn8876(m, yu+20, bW, c6)
	a = m.M
	b = m.StepsLeft
	Z = yv
	goto b
jy:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = Z
	P = c + 440
	bX = *(*int32)(unsafe.Add(a, uint32(c)+376))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if c8&16 == 0 {
		goto jD
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Z
	goto jz
jD:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+312)))
	if c9 == 0 {
		goto jE
	}
	lc = -1
	ld = base.B2i32(bX == lc)
	if ld&0|base.B2i32(bX < lc) == 0 {
		goto jF
	}
jG:
	if c8&4 == 0 {
		goto aX
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	le = yJ - 4
	yK = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = yK - 1
	*(*int32)(unsafe.Add(a, uint32(le))) = lf
	if lf != 0 {
		goto aX
	}
	yL = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lg = yL - 4
	if lg == 25542640 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1062(m, lg)
	a = m.M
	b = m.StepsLeft
aX:
	yM = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(yM)
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	goto aW
jE:
	if c8&4 == 0 {
		goto aY
	}
	yE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	k9 = yE - 4
	yF = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = yF - 1
	*(*int32)(unsafe.Add(a, uint32(k9))) = la
	if la != 0 {
		goto aY
	}
	yG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lb = yG - 4
	if lb == 25542640 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1062(m, lb)
	a = m.M
	b = m.StepsLeft
aY:
	yH = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(yH)
	goto aW
cw:
	if c8&4 == 0 {
		goto aZ
	}
	yN = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lh = yN - 4
	yO = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = yO - 1
	*(*int32)(unsafe.Add(a, uint32(lh))) = li
	if li != 0 {
		goto aZ
	}
	yP = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lj = yP - 4
	if lj == 25542640 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, lj)
	a = m.M
	b = m.StepsLeft
aZ:
	if bX == -1 {
		goto jH
	}
	bY = bX
jI:
	if bY <= 1023 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bY
	ll = 65512
jK:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = c9
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(ll)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bY + 1
	goto aW
jF:
	if ld|0 != 0 {
		goto cw
	}
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(c9+bX<<1))))
	if yI == 0 {
		goto cw
	}
	goto jG
jH:
	fO = 0
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = fO + 2
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(c9+fO))))
	if yQ != 0 {
		fO = lk
		goto jL
	}
	bY = (lk - 2) >> 1
	goto jI
jJ:
	ll = bY<<5 | 8
	goto jK
jA:
	yX = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if yX == 0 {
		goto jM
	}
jN:
	m.StepsLeft = b - 1
	bZ = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
jP:
	y1 = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	m.StepsLeft = b - 1
	Fn8933(m, y1, bZ, l0)
	a = m.M
	b = m.StepsLeft
	goto jB
jM:
	m.StepsLeft = b - 1
	a8 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(a8)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = 25857440
	m.StepsLeft = b - 1
	lp = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = lp
	if lp == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 8
jQ:
	*(*int32)(unsafe.Add(a, uint32(c4)+84)) = a8
	yY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < yY {
		goto jC
	}
	goto jN
cx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto jQ
jO:
	yZ = 2
	*(*uint16)(unsafe.Add(a, uint32(bZ)+4)) = uint16(yZ)
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 25837860
	m.StepsLeft = b - 1
	y0 = Fn8750(m, bZ, c+440, 0)
	a = m.M
	b = m.StepsLeft
	goto jP
hw:
	dc = lw
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zc = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	*(*int32)(unsafe.Add(a, uint32(dc)+64)) = zc - 1
	lx = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if lx != 0 {
		dc = lx
		goto jR
	}
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn1062(m, fQ)
	a = m.M
	b = m.StepsLeft
	goto hz
hA:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto hB
L:
	ed = c + 440
	*(*int32)(unsafe.Add(a, uint32(ed))) = 25837860
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+4)))
	if Go&4 == 0 {
		goto a0
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	qw = Gp - 4
	Gq = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = Gq - 1
	*(*int32)(unsafe.Add(a, uint32(qw))) = qx
	if qx != 0 {
		goto a0
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	qy = Gr - 4
	if qy == 25542640 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1062(m, qy)
	a = m.M
	b = m.StepsLeft
a0:
	if v == 0 {
		W = h
		X = w
		Y = x
		goto a
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(v)))
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+4))
	m.StepsLeft = b - 1
	m.T0[Gt].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	W = h
	X = w
	Y = x
	goto a
jS:
	m.StepsLeft = b - 1
	Fn10033(m, A)
	a = m.M
	b = m.StepsLeft
	goto L
cn:
	if k == 0 {
		goto K
	}
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AW = *(*int32)(unsafe.Add(a, uint32(k)+104))
	AX = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if AX-1 <= AW {
		goto K
	}
	ai = 0
	AY = m.G0
	b9 = AY - 16
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = ai
	if l0 == ai {
		f = ai
		goto k
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < AZ {
		f = ai
		goto k
	}
	if k == 0 {
		goto jU
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(k)+104))
	A0 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if m3 == A0-1 {
		goto jV
	}
	dv = m3 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = dv
	gl = *(*int32)(unsafe.Add(a, uint32(k)+88))
	m4 = int32(uint32(gl) >> 28)
	if 14 < uint32(m4) {
		f = ai
		goto k
	}
	gm = int32(1) << (uint(m4) % 32)
	if gm&16579 == 0 {
		goto jW
	}
	m.StepsLeft = b - 1
	A5 = Fn8839(m, ai, k, l0)
	a = m.M
	b = m.StepsLeft
	f = A5
k:
	m.G0 = b9 + 16
	if f == 0 {
		goto p
	}
	Be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Be {
		goto p
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if -1610612737 < Bf {
		goto p
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if Bg != 3 {
		goto p
	}
	Bh = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(Bh)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = I
	dw = c + 376
	Bi = m.G0
	dx = Bi - 16
	m.G0 = dx
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = I
	if l0 == I {
		ac = I
		goto c
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Bj {
		ac = I
		goto c
	}
	if f == 0 {
		goto jX
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if Bk <= I {
		goto jY
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch int32(uint32(ca) >> 28) {
	case 0, 6:
		goto jZ
	case 1, 7, 14:
		goto j0
	case 2, 4, 5:
		goto j1
	case 3:
		goto j2
	case 8, 9:
		goto j3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	ac = I
c:
	m.G0 = dx + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ac
	Bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Bu <= 0 {
		goto j4
	}
	cd = c + 440
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+4)))
	if BI&4 == 0 {
		goto a1
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	nl = BJ - 4
	BK = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = BK - 1
	*(*int32)(unsafe.Add(a, uint32(nl))) = nm
	if nm != 0 {
		goto a1
	}
	BL = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	nn = BL - 4
	if nn == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, nn)
	a = m.M
	b = m.StepsLeft
a1:
	BM = 1
	*(*uint16)(unsafe.Add(a, uint32(cd)+4)) = uint16(BM)
	*(*int64)(unsafe.Add(a, uint32(cd)+12)) = 0
j5:
	BN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+380)) = uint16(BN)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 25837860
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = aO
	br = 1
	dA = c + 312
	BO = m.G0
	dB = BO - 16
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = aO
	if l0 == aO {
		ad = aO
		goto d
	}
	BP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < BP {
		ad = aO
		goto d
	}
	if f == 0 {
		goto j6
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if BQ <= br {
		goto j7
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch int32(uint32(ce) >> 28) {
	case 0, 6:
		goto j8
	case 1, 7, 14:
		goto j9
	case 2, 4, 5:
		goto ka
	case 3:
		goto kb
	case 8, 9:
		goto kc
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	ad = aO
d:
	m.G0 = dB + 16
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	B0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B0 <= 0 {
		goto kd
	}
	ch = c + 376
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if Ce&4 == 0 {
		goto a2
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	nB = Cf - 4
	Cg = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = Cg - 1
	*(*int32)(unsafe.Add(a, uint32(nB))) = nC
	if nC != 0 {
		goto a2
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	nD = Ch - 4
	if nD == 25542640 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1062(m, nD)
	a = m.M
	b = m.StepsLeft
a2:
	Ci = 1
	*(*uint16)(unsafe.Add(a, uint32(ch)+4)) = uint16(Ci)
	*(*int64)(unsafe.Add(a, uint32(ch)+12)) = 0
ke:
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25837860
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aP
	dE = c + 248
	Cj = m.G0
	dF = Cj - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = aP
	if l0 == aP {
		ae = aP
		goto e
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ck {
		ae = aP
		goto e
	}
	if f == 0 {
		goto kf
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if Cl <= bg {
		goto kg
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch int32(uint32(ci) >> 28) {
	case 0, 6:
		goto kh
	case 1, 7, 14:
		goto ki
	case 2, 4, 5:
		goto kj
	case 3:
		goto kk
	case 8, 9:
		goto kl
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	ae = aP
e:
	m.G0 = dF + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ae
	Cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Cv <= 0 {
		goto km
	}
	cl = c + 312
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+4)))
	if CJ&4 == 0 {
		goto a3
	}
	CK = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	nR = CK - 4
	CL = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = CL - 1
	*(*int32)(unsafe.Add(a, uint32(nR))) = nS
	if nS != 0 {
		goto a3
	}
	CM = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	nT = CM - 4
	if nT == 25542640 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, nT)
	a = m.M
	b = m.StepsLeft
a3:
	CN = 1
	*(*uint16)(unsafe.Add(a, uint32(cl)+4)) = uint16(CN)
	*(*int64)(unsafe.Add(a, uint32(cl)+12)) = 0
kn:
	m.StepsLeft = b - 1
	bs = Fn8593(m, h, c+440)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto ko
	}
kp:
	dK = c + 312
	*(*int32)(unsafe.Add(a, uint32(dK))) = 25837860
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+4)))
	if CV&4 == 0 {
		goto a4
	}
	CW = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	n0 = CW - 4
	CX = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = CX - 1
	*(*int32)(unsafe.Add(a, uint32(n0))) = n1
	if n1 != 0 {
		goto a4
	}
	CY = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	n2 = CY - 4
	if n2 == 25542640 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn1062(m, n2)
	a = m.M
	b = m.StepsLeft
a4:
	dL = c + 376
	*(*int32)(unsafe.Add(a, uint32(dL))) = 25837860
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+4)))
	if CZ&4 == 0 {
		goto a5
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	n3 = C0 - 4
	C1 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n4 = C1 - 1
	*(*int32)(unsafe.Add(a, uint32(n3))) = n4
	if n4 != 0 {
		goto a5
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	n5 = C2 - 4
	if n5 == 25542640 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn1062(m, n5)
	a = m.M
	b = m.StepsLeft
a5:
	dM = c + 440
	*(*int32)(unsafe.Add(a, uint32(dM))) = 25837860
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+4)))
	if C3&4 == 0 {
		goto p
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	n6 = C4 - 4
	C5 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = C5 - 1
	*(*int32)(unsafe.Add(a, uint32(n6))) = n7
	if n7 != 0 {
		goto p
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	n8 = C6 - 4
	if n8 == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, n8)
	a = m.M
	b = m.StepsLeft
p:
	if f == 0 {
		goto a6
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n9 != 0 {
		goto kq
	}
kr:
	gx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ob = 0
	if base.B2i32(gx == ob)|base.B2i32(gx == 25542640) == ob {
		goto ks
	}
kt:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	oc = 0
	if base.B2i32(dO == 25542640)|base.B2i32(dO == oc)|base.B2i32(dO == f+20) == oc {
		goto ku
	}
kv:
	od = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = od
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = od
	C8 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(C8 != 19700503) != 0 {
		goto a6
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if C9 != 19641227 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
a6:
	Da = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Da <= 0 {
		goto jT
	}
	goto K
hD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = aa
	goto i
hE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	z = aa
	goto i
kw:
	zq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lG = 12
	m.StepsLeft = b - 1
	zr = Fn8892(m, zq+20, fR, de, b0+lG)
	a = m.M
	b = m.StepsLeft
	zs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zt = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	zu = *(*int32)(unsafe.Add(a, uint32(j)+104))
	zv = *(*int32)(unsafe.Add(a, uint32(j+lG)))
	zw = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	zx = Fn8846(m, zs, zr, zt, zu, zv, zw, 0, aa, l0)
	a = m.M
	b = m.StepsLeft
	z = zx
	goto i
hF:
	if fS&52 != 0 {
		goto kw
	}
	if fS&768 == 0 {
		z = aa
		goto i
	}
	lE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	zl = Fn8894(m, lE+20, fR, de)
	a = m.M
	b = m.StepsLeft
	lF = 0
	zm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	zn = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	zo = Fn8846(m, lE, zl, lF, de, zm, zn, lF, aa, l0)
	a = m.M
	b = m.StepsLeft
	z = zo
	goto i
hG:
	zy = *(*int32)(unsafe.Add(a, uint32(z)))
	b1 = zy
	goto hH
hI:
	zz = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(zz)
	*(*int32)(unsafe.Add(a, uint32(v))) = 25837860
	if b1 != 0 {
		goto kx
	}
a7:
	goto co
kx:
	m.StepsLeft = b - 1
	aE = Fn1018(m, b1)
	a = m.M
	b = m.StepsLeft
	fT = 0
	m.StepsLeft = b - 1
	zA = Fn8754(m, v, aE, aE, fT, fT, fT)
	a = m.M
	b = m.StepsLeft
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if zA != 0 {
		goto ky
	}
	if fU&4 == 0 {
		goto a8
	}
	zN = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lX = zN - 4
	zO = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = zO - 1
	*(*int32)(unsafe.Add(a, uint32(lX))) = lY
	if lY != 0 {
		goto a8
	}
	zP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lZ = zP - 4
	if lZ == 25542640 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn1062(m, lZ)
	a = m.M
	b = m.StepsLeft
a8:
	zQ = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(zQ)
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	goto a7
ky:
	if 0 < aE {
		goto kz
	}
	lW = fU
kA:
	zL = lW&31 | aE<<5
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(zL)
	goto a7
kB:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aE
	zM = lV | 65504
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(zM)
	goto a7
kz:
	zB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if fU&2 != 0 {
		goto kC
	}
	fV = zB
kD:
	lH = aE & 7
	if lH == 0 {
		goto kE
	}
	fW = b1
	fX = fV
	lI = lH
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	*(*uint16)(unsafe.Add(a, uint32(fX))) = uint16(zC)
	lJ = fX + 2
	lK = 1
	lL = fW + lK
	lM = lI - lK
	if lM != 0 {
		fW = lL
		fX = lJ
		lI = lM
		goto kF
	}
	lN = lL
	lO = lJ
	lP = aE & -8
kG:
	if 8 <= uint32(aE) {
		goto kH
	}
kI:
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if 1023 < uint32(aE) {
		goto kB
	}
	lW = lV
	goto kA
kC:
	fV = v + 6
	goto kD
kE:
	lN = b1
	lO = fV
	lP = aE
	goto kG
kH:
	aF = lN
	aG = lO
	lQ = lP + 8
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(zD)
	lR = 2
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	*(*uint16)(unsafe.Add(a, uint32(aG+lR))) = uint16(zE)
	lS = 4
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(aF+lR))))
	*(*uint16)(unsafe.Add(a, uint32(aG+lS))) = uint16(zF)
	lT = 6
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+3))))
	*(*uint16)(unsafe.Add(a, uint32(aG+lT))) = uint16(zG)
	df = 8
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(aF+lS))))
	*(*uint16)(unsafe.Add(a, uint32(aG+df))) = uint16(zH)
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(aF+5))))
	*(*uint16)(unsafe.Add(a, uint32(aG+10))) = uint16(zI)
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+lT))))
	*(*uint16)(unsafe.Add(a, uint32(aG+12))) = uint16(zJ)
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(aF+7))))
	*(*uint16)(unsafe.Add(a, uint32(aG+14))) = uint16(zK)
	lU = lQ - df
	if df < lU {
		aF = aF + df
		aG = aG + 16
		lQ = lU
		goto kJ
	}
	goto kI
hJ:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = fY
	Q = c + 440
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if dg&16 == 0 {
		goto kK
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fY
	goto hK
kK:
	dh = *(*int32)(unsafe.Add(a, uint32(c+312)))
	if dh == 0 {
		goto kL
	}
	l5 = -1
	l6 = base.B2i32(b2 == l5)
	if l6&0|base.B2i32(b2 < l5) == 0 {
		goto kM
	}
kN:
	if dg&4 == 0 {
		goto ba
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	l7 = zZ - 4
	z0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = z0 - 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = l8
	if l8 != 0 {
		goto ba
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	l9 = z1 - 4
	if l9 == 25542640 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1062(m, l9)
	a = m.M
	b = m.StepsLeft
ba:
	z2 = 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(z2)
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	goto a9
kL:
	if dg&4 == 0 {
		goto bb
	}
	zU = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	l2 = zU - 4
	zV = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = zV - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l3
	if l3 != 0 {
		goto bb
	}
	zW = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	l4 = zW - 4
	if l4 == 25542640 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1062(m, l4)
	a = m.M
	b = m.StepsLeft
bb:
	zX = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(zX)
	goto a9
cy:
	if dg&4 == 0 {
		goto bc
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	ma = z3 - 4
	z4 = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = z4 - 1
	*(*int32)(unsafe.Add(a, uint32(ma))) = mb
	if mb != 0 {
		goto bc
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	mc = z5 - 4
	if mc == 25542640 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn1062(m, mc)
	a = m.M
	b = m.StepsLeft
bc:
	if b2 == -1 {
		goto kO
	}
	b3 = b2
kP:
	if b3 <= 1023 {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b3
	me = 65512
kR:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dh
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(me)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b3 + 1
	goto a9
kM:
	if l6|0 != 0 {
		goto cy
	}
	zY = int32(*(*uint16)(unsafe.Add(a, uint32(dh+b2<<1))))
	if zY == 0 {
		goto cy
	}
	goto kN
kO:
	fZ = 0
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = fZ + 2
	z6 = int32(*(*uint16)(unsafe.Add(a, uint32(dh+fZ))))
	if z6 != 0 {
		fZ = md
		goto kS
	}
	b3 = (md - 2) >> 1
	goto kP
kQ:
	me = b3<<5 | 8
	goto kR
hL:
	di = mi
kT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(di)+64))
	*(*int32)(unsafe.Add(a, uint32(di)+64)) = Ac - 1
	mj = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if mj != 0 {
		di = mj
		goto kT
	}
	goto hM
hN:
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
	goto hO
hP:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto hQ
hR:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = f1
	m.StepsLeft = b - 1
	Fn8594(m, c+376, x, c+92, c+88, 3, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 25837860
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if Af&4 == 0 {
		goto D
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+456))
	mo = Ag - 4
	Ah = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = Ah - 1
	*(*int32)(unsafe.Add(a, uint32(mo))) = mp
	if mp != 0 {
		goto D
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+456))
	mq = Ai - 4
	if mq == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, mq)
	a = m.M
	b = m.StepsLeft
	goto D
hS:
	m.StepsLeft = b - 1
	A = Fn1061(m, 92)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = -1
	Ak = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+12)) = uint16(Ak)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(A))) = 25894224
	rD = 0
	*(*int64)(unsafe.Add(a, uint32(A)+76)) = rD
	mr = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(mr)
	*(*int64)(unsafe.Add(a, uint32(A)+84)) = rD
	Al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if mr < Al {
		goto jS
	}
	ms = A + 76
	mt = 0
	m.StepsLeft = b - 1
	ab = Fn8750(m, A+8, v, mt)
	a = m.M
	b = m.StepsLeft
	Am = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mu = int32(*(*int16)(unsafe.Add(a, uint32(A)+12)))
	if mu < mt {
		goto kV
	}
	dl = mu >> 5
kW:
	f2 = 4
	f3 = A + f2
	if base.B2i32(f3 == 0)|0 != 0 {
		goto bd
	}
	An = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f4 = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if f4 < 0 {
		goto kX
	}
	dm = f4 >> 5
kY:
	mv = 0
	if dm <= mv {
		goto kZ
	}
	f5 = mv
k0:
	mw = dm - f5
	if dl < mw {
		goto k1
	}
	f6 = mw
k2:
	mx = 0
	if mx <= dl {
		goto k3
	}
	bq = mx
k4:
	if bq <= f2 {
		goto k5
	}
k6:
	if bq < f2 {
		goto k7
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = A
	mC = c + 376
	m.StepsLeft = b - 1
	Fn8594(m, mC, h, c+108, c+104, 3, l0)
	a = m.M
	b = m.StepsLeft
	do = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = do
	mD = c + 184
	dp = *(*int32)(unsafe.Add(a, uint32(mD)))
	Ar = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ga = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if ga < do {
		goto k8
	}
	gb = ga >> 5
k9:
	if base.B2i32(gb <= dp)|base.B2i32(uint32(gb) <= uint32(dp)) != 0 {
		b5 = do
		goto cz
	}
	mE = 1
	b4 = dp + mE
	gc = dp << (uint(mE) % 32)
	mF = ga
	gd = do
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	As = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if mF&2 != 0 {
		goto lb
	}
	mG = As
lc:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(mG+gc))))
	if 9 < uint32((mH-48)&65535) {
		b5 = gd
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = b4
	At = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ge = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if ge < 0 {
		goto ld
	}
	gf = ge >> 5
le:
	mI = gd*10 + mH - 48
	if base.B2i32(b4 < gf)&base.B2i32(uint32(b4) < uint32(gf)) != 0 {
		b4 = b4 + 1
		gc = gc + 2
		mF = ge
		gd = mI
		goto la
	}
	b5 = mI
cz:
	Au = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if 0 < Au {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = 6
	dq = A
	goto cp
kU:
	Aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto L
kV:
	dl = Am
	goto kW
kX:
	dm = An
	goto kY
kZ:
	f5 = dm
	goto k0
k1:
	f6 = dl
	goto k2
k3:
	bq = f6
	goto k4
k5:
	if 0 < bq {
		goto lg
	}
lh:
	if bq < 0 {
		goto bd
	}
	goto k6
lg:
	Ao = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if f4&2 != 0 {
		goto li
	}
	my = Ao
lj:
	f7 = f3
	f8 = f5<<1 + my
	mz = f6 + 1
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(f8))))
	if uint32(dn) <= 127 {
		goto ll
	}
lm:
	mA = 0
ln:
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(mA)
	f9 = 1
	mB = mz - f9
	if f9 < mB {
		f7 = f7 + f9
		f8 = f8 + 2
		mz = mB
		goto lk
	}
	goto lh
li:
	my = ab + 6
	goto lj
ll:
	Ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dn)>>3)&8188)+uint32(_consts[33])))
	if int32(uint32(Ap)>>(uint(dn)%32))&1 != 0 {
		mA = dn
		goto ln
	}
	goto lm
k7:
	Aq = 0
	*(*uint8)(unsafe.Add(a, uint32(f3+bq))) = uint8(Aq)
	goto bd
k8:
	gb = Ar
	goto k9
lb:
	mG = ab + 6
	goto lc
ld:
	gf = At
	goto le
lf:
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = A
	m.StepsLeft = b - 1
	Fn8594(m, mC, w, c+100, c+96, 2, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ms))) = 6
	dq = A
	goto cp
hT:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 4771
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = mJ
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = 25857440
	Av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Av <= mJ {
		goto lo
	}
cA:
	goto cq
lo:
	m.StepsLeft = b - 1
	mK = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = mK
	if mK != 0 {
		*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 8
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto cA
hU:
	mM = mL
	goto hV
hX:
	mO = lB
	goto hY
hZ:
	*(*uint16)(unsafe.Add(a, uint32(c)+312)) = uint16(mP)
	m.StepsLeft = b - 1
	AA = Fn8749(m, c+376, c+312, 0, 1)
	a = m.M
	b = m.StepsLeft
	AB = *(*int32)(unsafe.Add(a, uint32(c)+448))
	AC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+444)))
	b7 = AC
	ds = AB
	goto h0
h1:
	gj = ds
	goto h2
h3:
	dt = b7
	gk = gi
	du = ds
	goto cr
h4:
	mR = lB
	goto h5
h6:
	m.StepsLeft = b - 1
	b8 = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto lp
	}
	AH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < AH {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
cB:
	AI = *(*int32)(unsafe.Add(a, uint32(dq)+88))
	m.StepsLeft = b - 1
	Fn8933(m, AI, b8, l0)
	a = m.M
	b = m.StepsLeft
	goto h7
lp:
	AF = 2
	*(*uint16)(unsafe.Add(a, uint32(b8)+4)) = uint16(AF)
	*(*int32)(unsafe.Add(a, uint32(b8))) = 25837860
	m.StepsLeft = b - 1
	AG = Fn8750(m, b8, mS+8, 0)
	a = m.M
	b = m.StepsLeft
	goto cB
h8:
	mU = 2
	goto h9
ia:
	mW = du
	goto ib
ic:
	AK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if AK <= 0 {
		b6 = b6 + 1
		dr = dr + 2
		gh = dt
		mN = du
		goto hW
	}
	goto id
jU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f = ai
	goto k
jV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	f = ai
	goto k
lq:
	A6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m7 = 12
	m.StepsLeft = b - 1
	A7 = Fn8892(m, A6+20, gl, dv, b9+m7)
	a = m.M
	b = m.StepsLeft
	A8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A9 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	Ba = *(*int32)(unsafe.Add(a, uint32(k)+104))
	Bb = *(*int32)(unsafe.Add(a, uint32(k+m7)))
	Bc = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	Bd = Fn8846(m, A8, A7, A9, Ba, Bb, Bc, 0, ai, l0)
	a = m.M
	b = m.StepsLeft
	f = Bd
	goto k
jW:
	if gm&52 != 0 {
		goto lq
	}
	if gm&768 == 0 {
		f = ai
		goto k
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	A1 = Fn8894(m, m5+20, gl, dv)
	a = m.M
	b = m.StepsLeft
	m6 = 0
	A2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	A3 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	A4 = Fn8846(m, m5, A1, m6, dv, A2, A3, m6, ai, l0)
	a = m.M
	b = m.StepsLeft
	f = A4
	goto k
jX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ac = I
	goto c
jY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	ac = I
	goto c
j0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	ac = I
	goto c
j2:
	m.StepsLeft = b - 1
	Bt = Fn8843(m, f, ca, I, dw, l0)
	a = m.M
	b = m.StepsLeft
	ac = Bt
	goto c
j3:
	Bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Br = Fn8894(m, Bq+20, ca, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bs = Fn8843(m, f, Br, I, dw, l0)
	a = m.M
	b = m.StepsLeft
	ac = Bs
	goto c
j1:
	Bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Bo = Fn8892(m, Bn+20, ca, I, dx+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bp = Fn8843(m, f, Bo, I, dw, l0)
	a = m.M
	b = m.StepsLeft
	ac = Bp
	goto c
jZ:
	Bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Bm = Fn8876(m, Bl+20, ca, dw)
	a = m.M
	b = m.StepsLeft
	ac = Bm
	goto c
j4:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ac
	R = c + 440
	cb = *(*int32)(unsafe.Add(a, uint32(c)+376))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if dy&16 == 0 {
		goto lr
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ac
	goto j5
lr:
	dz = *(*int32)(unsafe.Add(a, uint32(c+312)))
	if dz == 0 {
		goto ls
	}
	nb = -1
	nc = base.B2i32(cb == nb)
	if nc&0|base.B2i32(cb < nb) == 0 {
		goto lt
	}
lu:
	if dy&4 == 0 {
		goto bf
	}
	BA = *(*int32)(unsafe.Add(a, uint32(R)+16))
	nd = BA - 4
	BB = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = BB - 1
	*(*int32)(unsafe.Add(a, uint32(nd))) = ne
	if ne != 0 {
		goto bf
	}
	BC = *(*int32)(unsafe.Add(a, uint32(R)+16))
	nf = BC - 4
	if nf == 25542640 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn1062(m, nf)
	a = m.M
	b = m.StepsLeft
bf:
	BD = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(BD)
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	goto be
ls:
	if dy&4 == 0 {
		goto bg
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(R)+16))
	m8 = Bv - 4
	Bw = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = Bw - 1
	*(*int32)(unsafe.Add(a, uint32(m8))) = m9
	if m9 != 0 {
		goto bg
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(R)+16))
	na = Bx - 4
	if na == 25542640 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn1062(m, na)
	a = m.M
	b = m.StepsLeft
bg:
	By = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(By)
	goto be
cC:
	if dy&4 == 0 {
		goto bh
	}
	BE = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ng = BE - 4
	BF = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = BF - 1
	*(*int32)(unsafe.Add(a, uint32(ng))) = nh
	if nh != 0 {
		goto bh
	}
	BG = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ni = BG - 4
	if ni == 25542640 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1062(m, ni)
	a = m.M
	b = m.StepsLeft
bh:
	if cb == -1 {
		goto lv
	}
	cc = cb
lw:
	if cc <= 1023 {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cc
	nk = 65512
ly:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = dz
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(nk)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cc + 1
	goto be
lt:
	if nc|0 != 0 {
		goto cC
	}
	Bz = int32(*(*uint16)(unsafe.Add(a, uint32(dz+cb<<1))))
	if Bz == 0 {
		goto cC
	}
	goto lu
lv:
	gn = 0
lz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = gn + 2
	BH = int32(*(*uint16)(unsafe.Add(a, uint32(dz+gn))))
	if BH != 0 {
		gn = nj
		goto lz
	}
	cc = (nj - 2) >> 1
	goto lw
lx:
	nk = cc<<5 | 8
	goto ly
j6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ad = aO
	goto d
j7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	ad = aO
	goto d
j9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	ad = aO
	goto d
kb:
	m.StepsLeft = b - 1
	BZ = Fn8843(m, f, ce, br, dA, l0)
	a = m.M
	b = m.StepsLeft
	ad = BZ
	goto d
kc:
	BW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	BX = Fn8894(m, BW+20, ce, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	BY = Fn8843(m, f, BX, br, dA, l0)
	a = m.M
	b = m.StepsLeft
	ad = BY
	goto d
ka:
	BT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	BU = Fn8892(m, BT+20, ce, br, dB+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	BV = Fn8843(m, f, BU, br, dA, l0)
	a = m.M
	b = m.StepsLeft
	ad = BV
	goto d
j8:
	BR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	BS = Fn8876(m, BR+20, ce, dA)
	a = m.M
	b = m.StepsLeft
	ad = BS
	goto d
kd:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = ad
	S = c + 376
	cf = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if dC&16 == 0 {
		goto lA
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	goto ke
lA:
	dD = *(*int32)(unsafe.Add(a, uint32(c+248)))
	if dD == 0 {
		goto lB
	}
	nr = -1
	ns = base.B2i32(cf == nr)
	if ns&0|base.B2i32(cf < nr) == 0 {
		goto lC
	}
lD:
	if dC&4 == 0 {
		goto bj
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	nt = B6 - 4
	B7 = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = B7 - 1
	*(*int32)(unsafe.Add(a, uint32(nt))) = nu
	if nu != 0 {
		goto bj
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	nv = B8 - 4
	if nv == 25542640 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn1062(m, nv)
	a = m.M
	b = m.StepsLeft
bj:
	B9 = 1
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(B9)
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 0
	goto bi
lB:
	if dC&4 == 0 {
		goto bk
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	no = B1 - 4
	B2 = *(*int32)(unsafe.Add(a, uint32(no)))
	np = B2 - 1
	*(*int32)(unsafe.Add(a, uint32(no))) = np
	if np != 0 {
		goto bk
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	nq = B3 - 4
	if nq == 25542640 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn1062(m, nq)
	a = m.M
	b = m.StepsLeft
bk:
	B4 = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(B4)
	goto bi
cD:
	if dC&4 == 0 {
		goto bl
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(S)+16))
	nw = Ca - 4
	Cb = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = Cb - 1
	*(*int32)(unsafe.Add(a, uint32(nw))) = nx
	if nx != 0 {
		goto bl
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ny = Cc - 4
	if ny == 25542640 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn1062(m, ny)
	a = m.M
	b = m.StepsLeft
bl:
	if cf == -1 {
		goto lE
	}
	cg = cf
lF:
	if cg <= 1023 {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cg
	nA = 65512
lH:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = dD
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(nA)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cg + 1
	goto bi
lC:
	if ns|0 != 0 {
		goto cD
	}
	B5 = int32(*(*uint16)(unsafe.Add(a, uint32(dD+cf<<1))))
	if B5 == 0 {
		goto cD
	}
	goto lD
lE:
	gp = 0
lI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = gp + 2
	Cd = int32(*(*uint16)(unsafe.Add(a, uint32(dD+gp))))
	if Cd != 0 {
		gp = nz
		goto lI
	}
	cg = (nz - 2) >> 1
	goto lF
lG:
	nA = cg<<5 | 8
	goto lH
kf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = aP
	goto e
kg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	ae = aP
	goto e
ki:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	ae = aP
	goto e
kk:
	m.StepsLeft = b - 1
	Cu = Fn8843(m, f, ci, bg, dE, l0)
	a = m.M
	b = m.StepsLeft
	ae = Cu
	goto e
kl:
	Cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Cs = Fn8894(m, Cr+20, ci, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ct = Fn8843(m, f, Cs, bg, dE, l0)
	a = m.M
	b = m.StepsLeft
	ae = Ct
	goto e
kj:
	Co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Cp = Fn8892(m, Co+20, ci, bg, dF+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Cq = Fn8843(m, f, Cp, bg, dE, l0)
	a = m.M
	b = m.StepsLeft
	ae = Cq
	goto e
kh:
	Cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Cn = Fn8876(m, Cm+20, ci, dE)
	a = m.M
	b = m.StepsLeft
	ae = Cn
	goto e
km:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ae
	T = c + 312
	cj = *(*int32)(unsafe.Add(a, uint32(c)+248))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if dG&16 == 0 {
		goto lJ
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ae
	goto kn
lJ:
	dH = *(*int32)(unsafe.Add(a, uint32(c+184)))
	if dH == 0 {
		goto lK
	}
	nH = -1
	nI = base.B2i32(cj == nH)
	if nI&0|base.B2i32(cj < nH) == 0 {
		goto lL
	}
lM:
	if dG&4 == 0 {
		goto bn
	}
	CB = *(*int32)(unsafe.Add(a, uint32(T)+16))
	nJ = CB - 4
	CC = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = CC - 1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nK
	if nK != 0 {
		goto bn
	}
	CD = *(*int32)(unsafe.Add(a, uint32(T)+16))
	nL = CD - 4
	if nL == 25542640 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn1062(m, nL)
	a = m.M
	b = m.StepsLeft
bn:
	CE = 1
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(CE)
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 0
	goto bm
lK:
	if dG&4 == 0 {
		goto bo
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(T)+16))
	nE = Cw - 4
	Cx = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = Cx - 1
	*(*int32)(unsafe.Add(a, uint32(nE))) = nF
	if nF != 0 {
		goto bo
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(T)+16))
	nG = Cy - 4
	if nG == 25542640 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn1062(m, nG)
	a = m.M
	b = m.StepsLeft
bo:
	Cz = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(Cz)
	goto bm
cE:
	if dG&4 == 0 {
		goto bp
	}
	CF = *(*int32)(unsafe.Add(a, uint32(T)+16))
	nM = CF - 4
	CG = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = CG - 1
	*(*int32)(unsafe.Add(a, uint32(nM))) = nN
	if nN != 0 {
		goto bp
	}
	CH = *(*int32)(unsafe.Add(a, uint32(T)+16))
	nO = CH - 4
	if nO == 25542640 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn1062(m, nO)
	a = m.M
	b = m.StepsLeft
bp:
	if cj == -1 {
		goto lN
	}
	ck = cj
lO:
	if ck <= 1023 {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ck
	nQ = 65512
lQ:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = dH
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(nQ)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ck + 1
	goto bm
lL:
	if nI|0 != 0 {
		goto cE
	}
	CA = int32(*(*uint16)(unsafe.Add(a, uint32(dH+cj<<1))))
	if CA == 0 {
		goto cE
	}
	goto lM
lN:
	gq = 0
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = gq + 2
	CI = int32(*(*uint16)(unsafe.Add(a, uint32(dH+gq))))
	if CI != 0 {
		gq = nP
		goto lR
	}
	ck = (nP - 2) >> 1
	goto lO
lP:
	nQ = ck<<5 | 8
	goto lQ
ko:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = dI
	cm = c + 376
	nU = c + 504
	dJ = *(*int32)(unsafe.Add(a, uint32(nU)))
	CO = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	gr = int32(*(*int16)(unsafe.Add(a, uint32(cm)+4)))
	if gr < dI {
		goto lS
	}
	gs = gr >> 5
lT:
	if base.B2i32(gs <= dJ)|base.B2i32(uint32(gs) <= uint32(dJ)) != 0 {
		co = dI
		goto cF
	}
	nV = 1
	cn = dJ + nV
	gt = dJ << (uint(nV) % 32)
	nW = gr
	gu = dI
lU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CP = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if nW&2 != 0 {
		goto lV
	}
	nX = CP
lW:
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(nX+gt))))
	if 9 < uint32((nY-48)&65535) {
		co = gu
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(nU))) = cn
	CQ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	gv = int32(*(*int16)(unsafe.Add(a, uint32(cm)+4)))
	if gv < 0 {
		goto lX
	}
	gw = gv >> 5
lY:
	nZ = gu*10 + nY - 48
	if base.B2i32(cn < gw)&base.B2i32(uint32(cn) < uint32(gw)) != 0 {
		cn = cn + 1
		gt = gt + 2
		nW = gv
		gu = nZ
		goto lU
	}
	co = nZ
cF:
	CR = *(*int32)(unsafe.Add(a, uint32(c)+504))
	if 0 < CR {
		goto lZ
	}
l0:
	m.StepsLeft = b - 1
	bt = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto l1
	}
	CU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < CU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = bs
	m.StepsLeft = b - 1
	Fn8594(m, c+248, x, c+52, c+48, 3, l0)
	a = m.M
	b = m.StepsLeft
	goto kp
lS:
	gs = CO
	goto lT
lV:
	nX = c + 382
	goto lW
lX:
	gw = CQ
	goto lY
lZ:
	*(*int32)(unsafe.Add(a, uint32(bs)+72)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = bs
	m.StepsLeft = b - 1
	Fn8594(m, c+248, w, c+60, c+56, 2, l0)
	a = m.M
	b = m.StepsLeft
	goto l0
l1:
	CS = 2
	*(*uint16)(unsafe.Add(a, uint32(bt)+4)) = uint16(CS)
	*(*int32)(unsafe.Add(a, uint32(bt))) = 25837860
	m.StepsLeft = b - 1
	CT = Fn8750(m, bt, c+312, 0)
	a = m.M
	b = m.StepsLeft
	goto cG
kq:
	dN = n9
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(dN)+64))
	*(*int32)(unsafe.Add(a, uint32(dN)+64)) = C7 - 1
	oa = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	if oa != 0 {
		dN = oa
		goto l2
	}
	goto kr
ks:
	m.StepsLeft = b - 1
	Fn1062(m, gx)
	a = m.M
	b = m.StepsLeft
	goto kt
ku:
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
	goto kv
ie:
	if of&4 == 0 {
		goto bq
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	og = Dc - 4
	Dd = *(*int32)(unsafe.Add(a, uint32(og)))
	oh = Dd - 1
	*(*int32)(unsafe.Add(a, uint32(og))) = oh
	if oh != 0 {
		goto bq
	}
	De = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	oi = De - 4
	if oi == 25542640 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn1062(m, oi)
	a = m.M
	b = m.StepsLeft
bq:
	Df = 1
	*(*uint16)(unsafe.Add(a, uint32(bh)+4)) = uint16(Df)
	*(*int64)(unsafe.Add(a, uint32(bh)+12)) = 0
	goto aF
ig:
	*(*int32)(unsafe.Add(a, uint32(oj)+76)) = 2
	goto ih
ii:
	if om&4 == 0 {
		goto br
	}
	Di = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	on = Di - 4
	Dj = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = Dj - 1
	*(*int32)(unsafe.Add(a, uint32(on))) = oo
	if oo != 0 {
		goto br
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	op = Dk - 4
	if op == 25542640 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn1062(m, op)
	a = m.M
	b = m.StepsLeft
br:
	Dl = 1
	*(*uint16)(unsafe.Add(a, uint32(bi)+4)) = uint16(Dl)
	*(*int64)(unsafe.Add(a, uint32(bi)+12)) = 0
	goto aG
ij:
	*(*int32)(unsafe.Add(a, uint32(oq)+76)) = 0
	goto ik
il:
	gA = 0
	os = or
l3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Do = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Dp = *(*int32)(unsafe.Add(a, uint32(Do+gA)))
	m.StepsLeft = b - 1
	ot = Fn8593(m, h, Dp)
	a = m.M
	b = m.StepsLeft
	if ot != 0 {
		goto l4
	}
l5:
	ou = os - 1
	if ou != 0 {
		gA = gA + 4
		os = ou
		goto l3
	}
	goto im
l4:
	*(*int32)(unsafe.Add(a, uint32(ot)+76)) = 3
	goto l5
in:
	gB = 0
	ow = ov
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq+gB)))
	m.StepsLeft = b - 1
	ox = Fn8593(m, h, Dr)
	a = m.M
	b = m.StepsLeft
	if ox != 0 {
		goto l7
	}
l8:
	oy = ow - 1
	if oy != 0 {
		gB = gB + 4
		ow = oy
		goto l6
	}
	goto io
l7:
	*(*int32)(unsafe.Add(a, uint32(ox)+76)) = 5
	goto l8
ip:
	if oB&4 == 0 {
		goto bs
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	oC = Ds - 4
	Dt = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = Dt - 1
	*(*int32)(unsafe.Add(a, uint32(oC))) = oD
	if oD != 0 {
		goto bs
	}
	Du = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	oE = Du - 4
	if oE == 25542640 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn1062(m, oE)
	a = m.M
	b = m.StepsLeft
bs:
	Dv = 1
	*(*uint16)(unsafe.Add(a, uint32(bj)+4)) = uint16(Dv)
	*(*int64)(unsafe.Add(a, uint32(bj)+12)) = 0
	goto aH
iq:
	*(*int32)(unsafe.Add(a, uint32(oF)+76)) = 4
	goto ir
aI:
	g2 = -1
l9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qg = 12
	FY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	g3 = g2*qg + qg
	qh = g2
ma:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = qh + 1
	if FY <= g4 {
		goto mb
	}
	qi = *(*int32)(unsafe.Add(a, uint32(h)))
	qj = g3 + 12
	FZ = *(*int32)(unsafe.Add(a, uint32(qi+g3)))
	if FZ < 0 {
		g3 = qj
		qh = g4
		goto ma
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(qj+qi-8)))
	F0 = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0<<2)+uint32(_consts[57])))
	if F1 == 0 {
		goto mc
	}
md:
	m.StepsLeft = b - 1
	d9 = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		goto me
	}
	F6 = 2
	*(*uint16)(unsafe.Add(a, uint32(d9)+4)) = uint16(F6)
	*(*int32)(unsafe.Add(a, uint32(d9))) = 25837860
	qm = 0
	m.StepsLeft = b - 1
	g5 = Fn8750(m, d9, d8+8, qm)
	a = m.M
	b = m.StepsLeft
	F7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if qm < F7 {
		goto mf
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga<<2)+uint32(_consts[57])))
	m.StepsLeft = b - 1
	Fn8933(m, Gb, g5, l0)
	a = m.M
	b = m.StepsLeft
	g2 = g4
	goto l9
it:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d = aj
	goto j
iu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	d = aj
	goto j
mg:
	DI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oK = 12
	m.StepsLeft = b - 1
	DJ = Fn8892(m, DI+20, gD, dP, cp+oK)
	a = m.M
	b = m.StepsLeft
	DK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	DL = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	DM = *(*int32)(unsafe.Add(a, uint32(e)+104))
	DN = *(*int32)(unsafe.Add(a, uint32(e+oK)))
	DO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	DP = Fn8846(m, DK, DJ, DL, DM, DN, DO, 0, aj, l0)
	a = m.M
	b = m.StepsLeft
	d = DP
	goto j
iv:
	if gE&52 != 0 {
		goto mg
	}
	if gE&768 == 0 {
		d = aj
		goto j
	}
	oI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	DD = Fn8894(m, oI+20, gD, dP)
	a = m.M
	b = m.StepsLeft
	oJ = 0
	DE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	DF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	DG = Fn8846(m, oI, DD, oJ, dP, DE, DF, oJ, aj, l0)
	a = m.M
	b = m.StepsLeft
	d = DG
	goto j
bt:
	qb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if qb != 0 {
		goto mh
	}
mi:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qd = 0
	if base.B2i32(g1 == qd)|base.B2i32(g1 == 25542640) == qd {
		goto mj
	}
mk:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qe = 0
	if base.B2i32(d7 == 25542640)|base.B2i32(d7 == qe)|base.B2i32(d7 == d+20) == qe {
		goto ml
	}
mm:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = qf
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = qf
	FU = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(FU != 19700503) != 0 {
		goto cH
	}
	FV = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if FV != 19641227 {
		goto cH
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
cH:
	FW = *(*int32)(unsafe.Add(a, uint32(e)+104))
	FX = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if FW < FX-1 {
		goto is
	}
	goto aI
N:
	*(*int32)(unsafe.Add(a, uint32(B))) = 25837860
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if FP&4 == 0 {
		goto bu
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	p8 = FQ - 4
	FR = *(*int32)(unsafe.Add(a, uint32(p8)))
	p9 = FR - 1
	*(*int32)(unsafe.Add(a, uint32(p8))) = p9
	if p9 != 0 {
		goto bu
	}
	FS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	qa = FS - 4
	if qa == 25542640 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn1062(m, qa)
	a = m.M
	b = m.StepsLeft
bu:
	goto bt
mn:
	if o8 <= 0 {
		goto N
	}
	aT = 0
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+188)) = uint16(Fd)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25837860
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = aU
	d2 = c + 508
	Fe = m.G0
	d3 = Fe - 16
	m.G0 = d3
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = aU
	if l0 == aU {
		ag = aU
		goto f
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ff {
		ag = aU
		goto f
	}
	if d == 0 {
		goto mp
	}
	if aT < 0 {
		goto cI
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if Fg <= aT {
		goto cI
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(ct) >> 28) {
	case 0, 6:
		goto mq
	case 1, 7, 14:
		goto mr
	case 2, 4, 5:
		goto ms
	case 3:
		goto mt
	case 8, 9:
		goto mu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	ag = aU
f:
	m.G0 = d3 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	Fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Fq <= 0 {
		goto mv
	}
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if FE&4 == 0 {
		goto bv
	}
	FF = *(*int32)(unsafe.Add(a, uint32(c)+200))
	p1 = FF - 4
	FG = *(*int32)(unsafe.Add(a, uint32(p1)))
	p2 = FG - 1
	*(*int32)(unsafe.Add(a, uint32(p1))) = p2
	if p2 != 0 {
		goto bv
	}
	FH = *(*int32)(unsafe.Add(a, uint32(c)+200))
	p3 = FH - 4
	if p3 == 25542640 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn1062(m, p3)
	a = m.M
	b = m.StepsLeft
bv:
	FI = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+188)) = uint16(FI)
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = 0
mw:
	m.StepsLeft = b - 1
	FJ = Fn8593(m, h, c+184)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25837860
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if FK&4 == 0 {
		goto bw
	}
	FL = *(*int32)(unsafe.Add(a, uint32(c)+200))
	p4 = FL - 4
	FM = *(*int32)(unsafe.Add(a, uint32(p4)))
	p5 = FM - 1
	*(*int32)(unsafe.Add(a, uint32(p4))) = p5
	if p5 != 0 {
		goto bw
	}
	FN = *(*int32)(unsafe.Add(a, uint32(c)+200))
	p6 = FN - 4
	if p6 == 25542640 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn1062(m, p6)
	a = m.M
	b = m.StepsLeft
bw:
	p7 = aT + 1
	FO = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if p7 < FO {
		aT = p7
		goto mo
	}
	goto N
E:
	dZ = c + 184
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 25837860
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+4)))
	if E2&4 == 0 {
		goto bx
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	pD = E3 - 4
	E4 = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = E4 - 1
	*(*int32)(unsafe.Add(a, uint32(pD))) = pE
	if pE != 0 {
		goto bx
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	pF = E5 - 4
	if pF == 25542640 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn1062(m, pF)
	a = m.M
	b = m.StepsLeft
bx:
	*(*int32)(unsafe.Add(a, uint32(B))) = 25837860
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if E6&4 == 0 {
		goto by
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	pG = E7 - 4
	E8 = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = E8 - 1
	*(*int32)(unsafe.Add(a, uint32(pG))) = pH
	if pH != 0 {
		goto by
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	pI = E9 - 4
	if pI == 25542640 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn1062(m, pI)
	a = m.M
	b = m.StepsLeft
by:
	if d == 0 {
		goto bz
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if pJ != 0 {
		goto mx
	}
my:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pL = 0
	if base.B2i32(gZ == pL)|base.B2i32(gZ == 25542640) == pL {
		goto mz
	}
mA:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pM = 0
	if base.B2i32(d1 == 25542640)|base.B2i32(d1 == pM)|base.B2i32(d1 == d+20) == pM {
		goto mB
	}
mC:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = pN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = pN
	Fb = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(Fb != 19700503) != 0 {
		goto bz
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if Fc != 19641227 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
bz:
	bk = h
	bl = w
	bm = x
	goto B
mD:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 25837860
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if EY&4 == 0 {
		goto bA
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	pA = EZ - 4
	E0 = *(*int32)(unsafe.Add(a, uint32(pA)))
	pB = E0 - 1
	*(*int32)(unsafe.Add(a, uint32(pA))) = pB
	if pB != 0 {
		goto bA
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	pC = E1 - 4
	if pC == 25542640 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn1062(m, pC)
	a = m.M
	b = m.StepsLeft
bA:
	if aK != 25542640 {
		goto mE
	}
mF:
	goto E
iw:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	oL = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if base.B2i32(gF == 0)|base.B2i32(gF != oL) != 0 {
		gJ = gF
		gK = oL
		goto cJ
	}
	gG = a9 + 1
	gH = 8443734
mG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if dQ == 0 {
		gJ = dQ
		gK = gI
		goto cJ
	}
	oM = 1
	if dQ == gI {
		gG = gG + oM
		gH = gH + oM
		goto mG
	}
	gJ = dQ
	gK = gI
cJ:
	if gJ-gK == 0 {
		goto bt
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	oN = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if base.B2i32(gL == 0)|base.B2i32(gL != oN) != 0 {
		gP = gL
		gQ = oN
		goto cK
	}
	gM = a9 + 1
	gN = 8527589
mH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if dR == 0 {
		gP = dR
		gQ = gO
		goto cK
	}
	oO = 1
	if dR == gO {
		gM = gM + oO
		gN = gN + oO
		goto mH
	}
	gP = dR
	gQ = gO
cK:
	if gP-gQ == 0 {
		goto bt
	}
	B = c + 248
	DR = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(DR)
	*(*int32)(unsafe.Add(a, uint32(B))) = 25837860
	if a9 != 0 {
		goto mI
	}
bB:
	m.StepsLeft = b - 1
	bu = Fn8593(m, h, B)
	a = m.M
	b = m.StepsLeft
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if bu == 0 {
		goto mn
	}
	if o8 <= 0 {
		goto N
	}
	aQ = 0
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+188)) = uint16(D9)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25837860
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = aR
	dT = c + 508
	Ea = m.G0
	dU = Ea - 16
	m.G0 = dU
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = aR
	if l0 == aR {
		af = aR
		goto g
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Eb {
		af = aR
		goto g
	}
	if d == 0 {
		goto mK
	}
	if aQ < 0 {
		goto cL
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if Ec <= aQ {
		goto cL
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(cq) >> 28) {
	case 0, 6:
		goto mL
	case 1, 7, 14:
		goto mM
	case 2, 4, 5:
		goto mN
	case 3:
		goto mO
	case 8, 9:
		goto mP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	af = aR
g:
	m.G0 = dU + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	Em = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Em <= 0 {
		goto mQ
	}
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if EA&4 == 0 {
		goto bC
	}
	EB = *(*int32)(unsafe.Add(a, uint32(c)+200))
	pm = EB - 4
	EC = *(*int32)(unsafe.Add(a, uint32(pm)))
	pn = EC - 1
	*(*int32)(unsafe.Add(a, uint32(pm))) = pn
	if pn != 0 {
		goto bC
	}
	ED = *(*int32)(unsafe.Add(a, uint32(c)+200))
	po = ED - 4
	if po == 25542640 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn1062(m, po)
	a = m.M
	b = m.StepsLeft
bC:
	EE = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+188)) = uint16(EE)
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = 0
mR:
	m.StepsLeft = b - 1
	gX = Fn8593(m, h, c+184)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		goto cM
	}
	EF = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if EF == 0 {
		goto mS
	}
mT:
	m.StepsLeft = b - 1
	aK = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto mU
	}
	EK = 2
	*(*uint16)(unsafe.Add(a, uint32(aK)+4)) = uint16(EK)
	*(*int32)(unsafe.Add(a, uint32(aK))) = 25837860
	EL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < EL {
		goto mD
	}
	m.StepsLeft = b - 1
	EM = Fn8750(m, aK, gX+8, 1)
	a = m.M
	b = m.StepsLeft
	EN = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	m.StepsLeft = b - 1
	Fn8933(m, EN, EM, l0)
	a = m.M
	b = m.StepsLeft
	EO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < EO {
		goto E
	}
	EP = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if EP == 5 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(gX)+80)) = bu
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25837860
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if EQ&4 == 0 {
		goto bD
	}
	ER = *(*int32)(unsafe.Add(a, uint32(c)+200))
	pr = ER - 4
	ES = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = ES - 1
	*(*int32)(unsafe.Add(a, uint32(pr))) = ps
	if ps != 0 {
		goto bD
	}
	ET = *(*int32)(unsafe.Add(a, uint32(c)+200))
	pt = ET - 4
	if pt == 25542640 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn1062(m, pt)
	a = m.M
	b = m.StepsLeft
bD:
	pu = aQ + 1
	EU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if pu < EU {
		aQ = pu
		goto mJ
	}
	goto N
mI:
	m.StepsLeft = b - 1
	aH = Fn1018(m, a9)
	a = m.M
	b = m.StepsLeft
	gR = 0
	m.StepsLeft = b - 1
	DS = Fn8754(m, B, aH, aH, gR, gR, gR)
	a = m.M
	b = m.StepsLeft
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if DS != 0 {
		goto mV
	}
	if gS&4 == 0 {
		goto bE
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	o5 = D5 - 4
	D6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o6 = D6 - 1
	*(*int32)(unsafe.Add(a, uint32(o5))) = o6
	if o6 != 0 {
		goto bE
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	o7 = D7 - 4
	if o7 == 25542640 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn1062(m, o7)
	a = m.M
	b = m.StepsLeft
bE:
	D8 = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(D8)
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	goto bB
mV:
	if 0 < aH {
		goto mW
	}
	o4 = gS
mX:
	D3 = o4&31 | aH<<5
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(D3)
	goto bB
mY:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aH
	D4 = o3 | 65504
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(D4)
	goto bB
mW:
	DT = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if gS&2 != 0 {
		goto mZ
	}
	gT = DT
m0:
	oP = aH & 7
	if oP == 0 {
		goto m1
	}
	gU = a9
	gV = gT
	oQ = oP
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	*(*uint16)(unsafe.Add(a, uint32(gV))) = uint16(DU)
	oR = gV + 2
	oS = 1
	oT = gU + oS
	oU = oQ - oS
	if oU != 0 {
		gU = oT
		gV = oR
		oQ = oU
		goto m2
	}
	oV = oT
	oW = oR
	oX = aH & -8
m3:
	if 8 <= uint32(aH) {
		goto m4
	}
m5:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if 1023 < uint32(aH) {
		goto mY
	}
	o4 = o3
	goto mX
mZ:
	gT = c + 254
	goto m0
m1:
	oV = a9
	oW = gT
	oX = aH
	goto m3
m4:
	aI = oV
	aJ = oW
	oY = oX + 8
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(DV)
	oZ = 2
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(aI+1))))
	*(*uint16)(unsafe.Add(a, uint32(aJ+oZ))) = uint16(DW)
	o0 = 4
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(aI+oZ))))
	*(*uint16)(unsafe.Add(a, uint32(aJ+o0))) = uint16(DX)
	o1 = 6
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(aI+3))))
	*(*uint16)(unsafe.Add(a, uint32(aJ+o1))) = uint16(DY)
	dS = 8
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+o0))))
	*(*uint16)(unsafe.Add(a, uint32(aJ+dS))) = uint16(DZ)
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+5))))
	*(*uint16)(unsafe.Add(a, uint32(aJ+10))) = uint16(D0)
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+o1))))
	*(*uint16)(unsafe.Add(a, uint32(aJ+12))) = uint16(D1)
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+7))))
	*(*uint16)(unsafe.Add(a, uint32(aJ+14))) = uint16(D2)
	o2 = oY - dS
	if dS < o2 {
		aI = aI + dS
		aJ = aJ + 16
		oY = o2
		goto m6
	}
	goto m5
mK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	af = aR
	goto g
cL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	af = aR
	goto g
mM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	af = aR
	goto g
mO:
	m.StepsLeft = b - 1
	El = Fn8843(m, d, cq, aQ, dT, l0)
	a = m.M
	b = m.StepsLeft
	af = El
	goto g
mP:
	Ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Ej = Fn8894(m, Ei+20, cq, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ek = Fn8843(m, d, Ej, aQ, dT, l0)
	a = m.M
	b = m.StepsLeft
	af = Ek
	goto g
mN:
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Eg = Fn8892(m, Ef+20, cq, aQ, dU+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Eh = Fn8843(m, d, Eg, aQ, dT, l0)
	a = m.M
	b = m.StepsLeft
	af = Eh
	goto g
mL:
	Ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Ee = Fn8876(m, Ed+20, cq, dT)
	a = m.M
	b = m.StepsLeft
	af = Ee
	goto g
mQ:
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = af
	U = c + 184
	cr = *(*int32)(unsafe.Add(a, uint32(c)+508))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if dV&16 == 0 {
		goto m7
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	goto mR
m7:
	dW = *(*int32)(unsafe.Add(a, uint32(c+504)))
	if dW == 0 {
		goto m8
	}
	pc = -1
	pd = base.B2i32(cr == pc)
	if pd&0|base.B2i32(cr < pc) == 0 {
		goto m9
	}
na:
	if dV&4 == 0 {
		goto bG
	}
	Es = *(*int32)(unsafe.Add(a, uint32(U)+16))
	pe = Es - 4
	Et = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = Et - 1
	*(*int32)(unsafe.Add(a, uint32(pe))) = pf
	if pf != 0 {
		goto bG
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(U)+16))
	pg = Eu - 4
	if pg == 25542640 {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn1062(m, pg)
	a = m.M
	b = m.StepsLeft
bG:
	Ev = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(Ev)
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = 0
	goto bF
m8:
	if dV&4 == 0 {
		goto bH
	}
	En = *(*int32)(unsafe.Add(a, uint32(U)+16))
	o9 = En - 4
	Eo = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = Eo - 1
	*(*int32)(unsafe.Add(a, uint32(o9))) = pa
	if pa != 0 {
		goto bH
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(U)+16))
	pb = Ep - 4
	if pb == 25542640 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn1062(m, pb)
	a = m.M
	b = m.StepsLeft
bH:
	Eq = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(Eq)
	goto bF
cN:
	if dV&4 == 0 {
		goto bI
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ph = Ew - 4
	Ex = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = Ex - 1
	*(*int32)(unsafe.Add(a, uint32(ph))) = pi
	if pi != 0 {
		goto bI
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(U)+16))
	pj = Ey - 4
	if pj == 25542640 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1062(m, pj)
	a = m.M
	b = m.StepsLeft
bI:
	if cr == -1 {
		goto nb
	}
	cs = cr
nc:
	if cs <= 1023 {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cs
	pl = 65512
ne:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = dW
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(pl)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cs + 1
	goto bF
m9:
	if pd|0 != 0 {
		goto cN
	}
	Er = int32(*(*uint16)(unsafe.Add(a, uint32(dW+cr<<1))))
	if Er == 0 {
		goto cN
	}
	goto na
nb:
	gW = 0
nf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = gW + 2
	Ez = int32(*(*uint16)(unsafe.Add(a, uint32(dW+gW))))
	if Ez != 0 {
		gW = pk
		goto nf
	}
	cs = (pk - 2) >> 1
	goto nc
nd:
	pl = cs<<5 | 8
	goto ne
mS:
	m.StepsLeft = b - 1
	aS = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto ng
	}
	EH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < EH {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
cO:
	*(*int32)(unsafe.Add(a, uint32(bu)+84)) = aS
	EI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < EI {
		goto E
	}
	goto mT
ng:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 4771
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = pp
	*(*int64)(unsafe.Add(a, uint32(aS)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = 25857440
	EG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if EG <= pp {
		goto nh
	}
cP:
	goto cO
nh:
	m.StepsLeft = b - 1
	pq = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = pq
	if pq != 0 {
		*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 8
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto cP
mU:
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < EJ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto E
ix:
	dX = pv
ni:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EV = *(*int32)(unsafe.Add(a, uint32(dX)+64))
	*(*int32)(unsafe.Add(a, uint32(dX)+64)) = EV - 1
	pw = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	if pw != 0 {
		dX = pw
		goto ni
	}
	goto iy
iz:
	m.StepsLeft = b - 1
	Fn1062(m, gY)
	a = m.M
	b = m.StepsLeft
	goto iA
iB:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto iC
mE:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto mF
mx:
	d0 = pJ
nj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(d0)+64))
	*(*int32)(unsafe.Add(a, uint32(d0)+64)) = Fa - 1
	pK = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if pK != 0 {
		d0 = pK
		goto nj
	}
	goto my
mz:
	m.StepsLeft = b - 1
	Fn1062(m, gZ)
	a = m.M
	b = m.StepsLeft
	goto mA
mB:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto mC
mp:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ag = aU
	goto f
cI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	ag = aU
	goto f
mr:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	ag = aU
	goto f
mt:
	m.StepsLeft = b - 1
	Fp = Fn8843(m, d, ct, aT, d2, l0)
	a = m.M
	b = m.StepsLeft
	ag = Fp
	goto f
mu:
	Fm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn = Fn8894(m, Fm+20, ct, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fo = Fn8843(m, d, Fn, aT, d2, l0)
	a = m.M
	b = m.StepsLeft
	ag = Fo
	goto f
ms:
	Fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fk = Fn8892(m, Fj+20, ct, aT, d3+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fl = Fn8843(m, d, Fk, aT, d2, l0)
	a = m.M
	b = m.StepsLeft
	ag = Fl
	goto f
mq:
	Fh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fi = Fn8876(m, Fh+20, ct, d2)
	a = m.M
	b = m.StepsLeft
	ag = Fi
	goto f
mv:
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = ag
	V = c + 184
	cu = *(*int32)(unsafe.Add(a, uint32(c)+508))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if d4&16 == 0 {
		goto nk
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	goto mw
nk:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+504)))
	if d5 == 0 {
		goto nl
	}
	pR = -1
	pS = base.B2i32(cu == pR)
	if pS&0|base.B2i32(cu < pR) == 0 {
		goto nm
	}
nn:
	if d4&4 == 0 {
		goto bK
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(V)+16))
	pT = Fw - 4
	Fx = *(*int32)(unsafe.Add(a, uint32(pT)))
	pU = Fx - 1
	*(*int32)(unsafe.Add(a, uint32(pT))) = pU
	if pU != 0 {
		goto bK
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(V)+16))
	pV = Fy - 4
	if pV == 25542640 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn1062(m, pV)
	a = m.M
	b = m.StepsLeft
bK:
	Fz = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(Fz)
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = 0
	goto bJ
nl:
	if d4&4 == 0 {
		goto bL
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(V)+16))
	pO = Fr - 4
	Fs = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = Fs - 1
	*(*int32)(unsafe.Add(a, uint32(pO))) = pP
	if pP != 0 {
		goto bL
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(V)+16))
	pQ = Ft - 4
	if pQ == 25542640 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn1062(m, pQ)
	a = m.M
	b = m.StepsLeft
bL:
	Fu = 2
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(Fu)
	goto bJ
cQ:
	if d4&4 == 0 {
		goto bM
	}
	FA = *(*int32)(unsafe.Add(a, uint32(V)+16))
	pW = FA - 4
	FB = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = FB - 1
	*(*int32)(unsafe.Add(a, uint32(pW))) = pX
	if pX != 0 {
		goto bM
	}
	FC = *(*int32)(unsafe.Add(a, uint32(V)+16))
	pY = FC - 4
	if pY == 25542640 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn1062(m, pY)
	a = m.M
	b = m.StepsLeft
bM:
	if cu == -1 {
		goto no
	}
	cv = cu
np:
	if cv <= 1023 {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cv
	p0 = 65512
nr:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = d5
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(p0)
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cv + 1
	goto bJ
nm:
	if pS|0 != 0 {
		goto cQ
	}
	Fv = int32(*(*uint16)(unsafe.Add(a, uint32(d5+cu<<1))))
	if Fv == 0 {
		goto cQ
	}
	goto nn
no:
	g0 = 0
ns:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = g0 + 2
	FD = int32(*(*uint16)(unsafe.Add(a, uint32(d5+g0))))
	if FD != 0 {
		g0 = pZ
		goto ns
	}
	cv = (pZ - 2) >> 1
	goto np
nq:
	p0 = cv<<5 | 8
	goto nr
mh:
	d6 = qb
nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FT = *(*int32)(unsafe.Add(a, uint32(d6)+64))
	*(*int32)(unsafe.Add(a, uint32(d6)+64)) = FT - 1
	qc = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	if qc != 0 {
		d6 = qc
		goto nt
	}
	goto mi
mj:
	m.StepsLeft = b - 1
	Fn1062(m, g1)
	a = m.M
	b = m.StepsLeft
	goto mk
ml:
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
	goto mm
mb:
	*(*int32)(unsafe.Add(a, _consts[60])) = h
	*(*int32)(unsafe.Add(a, _consts[61])) = w
	*(*int32)(unsafe.Add(a, _consts[62])) = x
	g6 = 0
	bk = g6
	bl = g6
	bm = g6
	goto B
mc:
	m.StepsLeft = b - 1
	aV = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto nu
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < F3 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
cR:
	F4 = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	*(*int32)(unsafe.Add(a, uint32(F4<<2)+uint32(_consts[57]))) = aV
	goto md
nu:
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 4771
	qk = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = qk
	*(*int64)(unsafe.Add(a, uint32(aV)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = 25857440
	F2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F2 <= qk {
		goto nv
	}
cS:
	goto cR
nv:
	m.StepsLeft = b - 1
	ql = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = ql
	if ql != 0 {
		*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 8
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto cS
me:
	F5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < F5 {
		bk = h
		bl = w
		bm = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	bk = h
	bl = w
	bm = x
	goto B
mf:
	F8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+4))
	m.StepsLeft = b - 1
	m.T0[F9].(func(*base.Module, int32))(m, g5)
	a = m.M
	b = m.StepsLeft
	bk = h
	bl = w
	bm = x
	goto B
dP:
	ee = qz
nw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(ee)+64))
	*(*int32)(unsafe.Add(a, uint32(ee)+64)) = Gu - 1
	qA = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if qA != 0 {
		ee = qA
		goto nw
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn1062(m, g7)
	a = m.M
	b = m.StepsLeft
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	goto dU
dV:
	eg = qE
nx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(eg)+64))
	*(*int32)(unsafe.Add(a, uint32(eg)+64)) = Gx - 1
	qF = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if qF != 0 {
		eg = qF
		goto nx
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn1062(m, g8)
	a = m.M
	b = m.StepsLeft
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto d0
d1:
	ei = qJ
ny:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GA = *(*int32)(unsafe.Add(a, uint32(ei)+64))
	*(*int32)(unsafe.Add(a, uint32(ei)+64)) = GA - 1
	qK = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if qK != 0 {
		ei = qK
		goto ny
	}
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn1062(m, g9)
	a = m.M
	b = m.StepsLeft
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto d6
d7:
	ek = qO
nz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GD = *(*int32)(unsafe.Add(a, uint32(ek)+64))
	*(*int32)(unsafe.Add(a, uint32(ek)+64)) = GD - 1
	qP = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	if qP != 0 {
		ek = qP
		goto nz
	}
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn1062(m, ha)
	a = m.M
	b = m.StepsLeft
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	em = qT
nA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GG = *(*int32)(unsafe.Add(a, uint32(em)+64))
	*(*int32)(unsafe.Add(a, uint32(em)+64)) = GG - 1
	qU = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if qU != 0 {
		em = qU
		goto nA
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn1062(m, hb)
	a = m.M
	b = m.StepsLeft
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	goto ei
ej:
	eo = qY
nB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GJ = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	*(*int32)(unsafe.Add(a, uint32(eo)+64)) = GJ - 1
	qZ = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if qZ != 0 {
		eo = qZ
		goto nB
	}
	goto ek
el:
	m.StepsLeft = b - 1
	Fn1062(m, hc)
	a = m.M
	b = m.StepsLeft
	goto em
en:
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	goto eo
ep:
	eq = q3
nC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GM = *(*int32)(unsafe.Add(a, uint32(eq)+64))
	*(*int32)(unsafe.Add(a, uint32(eq)+64)) = GM - 1
	q4 = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	if q4 != 0 {
		eq = q4
		goto nC
	}
	goto eq
er:
	m.StepsLeft = b - 1
	Fn1062(m, hd)
	a = m.M
	b = m.StepsLeft
	goto es
et:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	es = q8
nD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GP = *(*int32)(unsafe.Add(a, uint32(es)+64))
	*(*int32)(unsafe.Add(a, uint32(es)+64)) = GP - 1
	q9 = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if q9 != 0 {
		es = q9
		goto nD
	}
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn1062(m, he)
	a = m.M
	b = m.StepsLeft
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	goto eA
eB:
	eu = rd
nE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GS = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	*(*int32)(unsafe.Add(a, uint32(eu)+64)) = GS - 1
	re = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if re != 0 {
		eu = re
		goto nE
	}
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn1062(m, hf)
	a = m.M
	b = m.StepsLeft
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
	goto eG
eH:
	ew = ri
nF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GV = *(*int32)(unsafe.Add(a, uint32(ew)+64))
	*(*int32)(unsafe.Add(a, uint32(ew)+64)) = GV - 1
	rj = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if rj != 0 {
		ew = rj
		goto nF
	}
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn1062(m, hg)
	a = m.M
	b = m.StepsLeft
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
	goto eM
eN:
	ey = rn
nG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GY = *(*int32)(unsafe.Add(a, uint32(ey)+64))
	*(*int32)(unsafe.Add(a, uint32(ey)+64)) = GY - 1
	ro = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if ro != 0 {
		ey = ro
		goto nG
	}
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
	goto eS
eT:
	eA = rs
nH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	*(*int32)(unsafe.Add(a, uint32(eA)+64)) = G2 - 1
	rt = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	if rt != 0 {
		eA = rt
		goto nH
	}
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn1062(m, hi)
	a = m.M
	b = m.StepsLeft
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
	goto eY
eZ:
	eC = rx
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(eC)+64))
	*(*int32)(unsafe.Add(a, uint32(eC)+64)) = G5 - 1
	ry = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	if ry != 0 {
		eC = ry
		goto nI
	}
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn1062(m, hj)
	a = m.M
	b = m.StepsLeft
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	goto e4
e5:
	G8 = *(*int32)(unsafe.Add(a, uint32(K)))
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)+4))
	m.StepsLeft = b - 1
	m.T0[G9].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	goto e6
e7:
	Ha = *(*int32)(unsafe.Add(a, uint32(J)))
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+4))
	m.StepsLeft = b - 1
	m.T0[Hb].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn8591(m, Y)
	a = m.M
	b = m.StepsLeft
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn8591(m, X)
	a = m.M
	b = m.StepsLeft
	goto fc
fd:
	m.StepsLeft = b - 1
	Fn8591(m, W)
	a = m.M
	b = m.StepsLeft
	goto fe
}
