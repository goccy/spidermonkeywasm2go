//go:build !arm64 && !amd64

package p18

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p17"
	"sync/atomic"
	"unsafe"
)

func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d, e, g, h, f, i int32
	m.StepsLeft = a - 1
	Fn79(m, l0, 10)
	b = m.M
	a = m.StepsLeft
	c = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(l1)<<3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = base.I32_wrap_i64(c)
		if 128 <= uint64(c) {
			e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e + 1
			g = *(*int32)(unsafe.Add(b, uint32(l0)))
			h = d | 128
			*(*uint8)(unsafe.Add(b, uint32(e+g))) = uint8(h)
			c = int64(uint64(c) >> 7)
			continue
		}
		break
		break
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f + 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*uint8)(unsafe.Add(b, uint32(f+i))) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hp, yn, c, aB, yo, yp, nF, nG, yq, yr, ys, yt, yu, nH, O, nI int32
	var nJ, yv, nK, nL, hq, yw, yx, hr, nM, yy, bB, nN, nO, nP, dj, dk int32
	var yz, yA, dl, hs, nQ, nR, yB, yC, yD, ht, yE, cb, nS, nT, yF, yG int32
	var nU, nV, cc, hu, yH, nW, yI, yJ, yK, yL, yM, cd, yN, yO, nX, yP int32
	var nY, nZ, yQ, n0, yR, n1, hv, P, hw, n2, ce, yS, yT, n3, hx, n4 int32
	var n5, n6, dm, dn, bh, yU, hy, yV, n7, hz, yW, yX, A, n8, n9, oa int32
	var ob, yY, yZ, y0, hA, y1, hB, y2, y3, y4, y5, y6, do, y7, y8, y9 int32
	var za, zb, dp, zc, oc, dq, od, oe, zd, of, og, oh, ze, oi, oj, zf int32
	var ok, ol, zg, om, on, zh, oo, op, oq, zi, zj, or, os, hC, ot, zk int32
	var hD, dr, ds, ou, zl, ov, ow, zm, zn, ox, bi, hE, oy, hF, zo, hG int32
	var zp, zq, B, oz, oA, oB, oC, zr, zs, zt, hH, zu, hI, zv, zw, zx int32
	var zy, zz, dt, zA, zB, zC, zD, zE, du, zF, oD, dv, aC, zG, oE, dw int32
	var zH, zI, dx, hJ, hK, hL, zJ, zK, hM, zL, zM, ah, zN, zO, zP, u int32
	var dy, hN, dz, oF, oG, oH, zQ, oI, oJ, zR, zS, oK, oL, dA, zT, zU int32
	var zV, zW, hO, zX, zY, oM, a2, zZ, k, oN, oO, hP, z0, z1, C, oP int32
	var oQ, oR, ai, oS, z2, z3, z4, hQ, z5, hR, z6, z7, z8, z9, Aa, dB int32
	var Ab, Ac, Ad, Ae, Af, dC, Ag, oT, dD, oU, Ah, oV, Ai, Aj, Ak, Al int32
	var Am, dE, An, Ao, dF, hS, hT, hU, Ap, Aq, hV, Ar, As, I, At, cf int32
	var Au, Av, Aw, oW, Ax, Ay, oX, Az, oY, hW, i, a3, dG, AA, a4, AB int32
	var oZ, AC, AD, o0, AE, o1, AF, o2, AG, o3, AH, o4, o5, hX, AI, AJ int32
	var o6, AK, o7, o8, o9, pa, pb, dH, AL, pc, AM, AN, pd, AO, pe, AP int32
	var AQ, bC, AR, hY, pf, hZ, AS, pg, h0, dI, AT, AU, h1, ph, h2, AV int32
	var pi, h3, AW, AX, AY, AZ, pj, A0, aD, J, e, bD, bE, A1, A2, A3 int32
	var A4, pk, h4, A5, A6, A7, A8, h5, A9, Ba, h6, Bb, pl, pm, Bc, h7 int32
	var Bd, Be, h8, Bf, pn, po, dJ, bF, Bg, Bh, dK, h9, Bi, Bj, Bk, Bl int32
	var Bm, Bn, Bo, pp, Bp, pq, pr, ps, pt, Bq, Br, pu, Bs, pv, Bt, Bu int32
	var pw, px, Bv, Bw, Bx, By, Bz, BA, BB, py, ia, BC, pz, BD, pA, a5 int32
	var BE, cg, BF, pB, BG, BH, BI, BJ, dL, BK, BL, pC, BM, BN, BO, pD int32
	var BP, BQ, dM, BR, pE, pF, BS, BT, pG, BU, ch, pH, pI, dN, BV, BW int32
	var BX, pJ, dO, BY, BZ, B0, B1, pK, dP, B2, B3, B4, pL, dQ, B5, B6 int32
	var B7, B8, B9, Ca, pM, dR, Cb, Cc, Cd, pN, dS, Ce, Cf, Cg, Ch, Ci int32
	var Cj, Ck, a6, Cl, dT, Cm, Cn, dU, ib, ic, id, Co, Cp, ie, Cq, Cr int32
	var aE, Cs, Ct, Cu, Cv, pO, pP, Cw, Cx, Cy, Cz, CA, dV, CB, CC, dW int32
	var ig, ih, ii, CD, CE, ij, CF, CG, Q, CH, bG, CI, CJ, pQ, CK, CL int32
	var ci, CM, CN, CO, dX, CP, CQ, dY, ik, il, im, CR, CS, in, CT, CU int32
	var aj, CV, CW, CX, bj, cj, CY, CZ, pR, C0, Y, pS, dZ, C1, C2, C3 int32
	var pT, d0, C4, C5, C6, C7, C8, pU, C9, p, pV, Da, io, pW, pX, Db int32
	var ip, pY, Dc, pZ, Dd, p0, p1, De, Df, iq, d1, d2, Dg, Dh, d3, ir int32
	var is, it, Di, Dj, bH, p2, p3, Dk, p4, p5, iu, p6, p7, ck, Dl, Dm int32
	var iv, p8, p9, Dn, Do, iw, qa, qb, Dp, qc, qd, Dq, qe, Dr, Ds, ix int32
	var qf, qg, Dt, Du, Dv, bk, Dw, d4, Dx, Dy, d5, Dz, DA, d6, DB, DC int32
	var d7, DD, qh, qi, DE, qj, qk, DF, DG, ql, qm, DH, DI, qn, iy, qo int32
	var qp, qq, DJ, d, DK, DL, DM, DN, qr, qs, DO, iz, DP, DQ, bl, DR int32
	var d8, DS, DT, d9, iA, iB, iC, DU, DV, iD, DW, DX, F, DY, DZ, iE int32
	var D0, D1, qt, D2, D3, iF, j, iG, D4, a7, D5, qu, D6, D7, qv, D8 int32
	var qw, D9, qx, Ea, qy, Eb, Ec, qz, qA, qB, qC, iH, Ed, Ee, Ef, qD int32
	var Eg, Eh, iI, Ei, iJ, qE, iK, Ej, qF, iL, ea, Ek, El, iM, qG, iN int32
	var Em, qH, iO, En, bI, Eo, aF, bm, Z, cl, Ep, cm, Eq, cn, Er, eb int32
	var Es, ec, qI, ed, iP, qJ, qK, ee, iQ, Et, iR, ef, iS, iT, bJ, qL int32
	var Eu, iU, ak, Ev, Ew, iV, qM, qN, qO, qP, qQ, Ex, Ey, qR, qS, iW int32
	var aG, aa, bK, bL, Ez, EA, EB, EC, qT, iX, ED, EE, EF, EG, iY, EH int32
	var EI, iZ, EJ, qU, qV, EK, i0, EL, EM, i1, EN, qW, qX, eg, bM, EO int32
	var EP, eh, i2, EQ, ER, ES, ET, EU, EV, EW, qY, EX, qZ, q0, q1, q2 int32
	var EY, EZ, q3, E0, q4, E1, E2, q5, q6, E3, E4, E5, E6, E7, E8, E9 int32
	var q7, i3, Fa, q8, Fb, q9, a8, i4, Fc, Fd, ra, rb, Fe, rc, rd, re int32
	var Ff, rf, Fg, Fh, rg, Fi, Fj, rh, a9, co, Fk, ri, rj, Fl, rk, rl int32
	var Fm, rm, Fn, Fo, rn, Fp, Fq, Fr, Fs, Ft, ro, ei, Fu, Fv, ej, i5 int32
	var i6, i7, Fw, Fx, i8, Fy, Fz, al, FA, FB, FC, FD, FE, FF, FG, FH int32
	var FI, FJ, rp, FK, cp, FL, FM, FN, rq, FO, cq, FP, rr, FQ, FR, FS int32
	var FT, ek, FU, FV, rs, FW, FX, FY, rt, FZ, F0, el, F1, ru, rv, F2 int32
	var F3, rw, F4, bn, rx, ry, em, F5, F6, F7, rz, en, F8, F9, Ga, Gb int32
	var rA, eo, Gc, Gd, Ge, rB, ep, Gf, Gg, Gh, Gi, Gj, Gk, rC, eq, Gl int32
	var Gm, Gn, rD, er, Go, Gp, Gq, Gr, Gs, Gt, Gu, cr, rE, Gv, Gw, i9 int32
	var Gx, Gy, Gz, es, GA, et, GB, GC, eu, ja, jb, jc, GD, GE, jd, GF int32
	var GG, ba, GH, GI, GJ, cs, GK, GL, GM, GN, rF, rG, GO, R, je, GP int32
	var GQ, GR, rH, GS, rI, rJ, jf, K, jg, ct, D, rK, GT, GU, ev, rL int32
	var bo, GV, r, GW, jh, ew, rM, rN, rO, rP, rQ, rR, rS, cu, ex, ey int32
	var ez, eA, GX, GY, GZ, G1, G2, rT, G3, bN, rU, G4, rV, G5, G6, rW int32
	var G7, G8, G9, rX, Ha, ji, eB, Hb, Hc, Hd, y, He, v, rY, rZ, r0 int32
	var Hf, r1, r2, r3, Hg, r4, r5, Hh, r6, Hi, Hj, Hk, Hl, Hm, eC, Hn int32
	var Ho, eD, jj, jk, jl, Hp, Hq, jm, Hr, Hs, L, Ht, Hu, Hv, Hw, jn int32
	var r7, am, jo, l, jp, Hx, bb, Hy, r8, Hz, HA, r9, HB, sa, HC, sb int32
	var HD, sc, HE, HF, sd, se, sf, sg, sh, HG, si, HH, jq, HI, jr, sj int32
	var js, HJ, sk, jt, eE, HK, HL, ju, sl, jv, HM, sm, jw, HN, bO, bp int32
	var ab, cv, HO, cw, HP, cx, HQ, eF, HR, eG, sn, eH, jx, so, sp, eI int32
	var jy, HS, jz, eJ, jA, jB, bP, sq, HT, bq, HU, HV, jC, sr, ss, st int32
	var su, sv, HW, HX, sw, sx, jD, aH, S, f, bQ, bR, HY, HZ, H0, H1 int32
	var sy, jE, H2, H3, H4, H5, jF, H6, H7, jG, H8, sz, sA, H9, jH, Ia int32
	var Ib, jI, Ic, sB, sC, eK, bS, Id, Ie, eL, jJ, If, Ig, Ih, Ii, Ij int32
	var Ik, Il, sD, Im, sE, sF, sG, sH, In, Io, sI, Ip, sJ, Iq, Ir, sK int32
	var sL, Is, It, Iu, Iv, Iw, Ix, Iy, sM, jK, Iz, sN, IA, sO, bc, jL int32
	var IB, sP, sQ, IC, jM, ID, IE, eM, sR, an, sS, IF, IG, jN, IH, II int32
	var eN, sT, IJ, IK, IL, IM, IN, eO, IO, IP, eP, jO, jP, jQ, IQ, IR int32
	var jR, IS, IT, br, sU, IU, IV, bT, ac, IW, sV, sW, IX, IY, IZ, I0 int32
	var jS, cy, jT, jU, sX, I1, I2, sY, I3, sZ, s0, eQ, eR, eS, jV, I4 int32
	var bs, s1, bt, cz, jW, s2, eT, eU, s3, s4, s5, jX, s6, s7, s8, jY int32
	var eV, s9, ta, tb, tc, td, te, eW, I5, tf, I6, eX, I7, I8, I9, tg int32
	var th, ti, jZ, Ja, Jb, Jc, Jd, tj, eY, Je, Jf, eZ, j0, j1, j2, Jg int32
	var Jh, j3, Ji, Jj, ao, Jk, Jl, Jm, cA, tk, Jn, aI, Jo, e0, Jp, Jq int32
	var e1, j4, j5, j6, Jr, Js, j7, Jt, Ju, aJ, Jv, j8, Jw, Jx, Jy, e2 int32
	var tl, Jz, JA, JB, JC, JD, JE, JF, JG, JH, JI, JJ, j9, JK, e3, e4 int32
	var JL, JM, e5, ka, kb, kc, JN, JO, kd, JP, JQ, T, JR, tm, JS, JT int32
	var tn, JU, aK, JV, e6, JW, JX, e7, ke, kf, kg, JY, JZ, kh, J0, J1 int32
	var aL, J2, ki, J3, J4, J5, e8, to, J6, J7, J8, J9, Ka, Kb, Kc, Kd int32
	var Ke, Kf, Kg, kj, Kh, e9, tp, Ki, aM, Kj, fa, Kk, Kl, fb, kk, kl int32
	var km, Km, Kn, kn, Ko, Kp, aN, Kq, ko, Kr, Ks, Kt, fc, tq, Ku, Kv int32
	var Kw, Kx, Ky, Kz, KA, KB, KC, KD, KE, kp, KF, fd, tr, ts, tt, kq int32
	var fe, KG, KH, ff, kr, ks, kt, KI, KJ, ku, KK, KL, aO, KM, tu, KN int32
	var KO, fg, KP, KQ, fh, kv, kw, kx, KR, KS, ky, KT, KU, aP, KV, KW int32
	var KX, fi, KY, KZ, fj, kz, kA, kB, K0, K1, kC, K2, K3, bU, tv, K4 int32
	var K5, K6, K7, K8, fk, K9, La, fl, kD, kE, kF, Lb, Lc, kG, Ld, Le int32
	var aQ, Lf, bV, Lg, Lh, Li, tw, Lj, Lk, Ll, tx, Lm, Ln, Lo, Lp, Lq int32
	var fm, Lr, Ls, fn, kH, kI, kJ, Lt, Lu, kK, Lv, Lw, Lx, Ly, fo, Lz int32
	var LA, fp, kL, kM, kN, LB, LC, kO, LD, LE, E, LF, LG, LH, ty, LI int32
	var LJ, fq, LK, LL, fr, kP, kQ, kR, LM, LN, kS, LO, LP, bW, tz, LQ int32
	var LR, LS, kT, LT, LU, cB, tA, kU, LV, LW, bX, kV, kW, fs, LX, LY int32
	var ft, kX, kY, kZ, LZ, L0, k0, L4, L5, aR, L6, L9, Ma, fu, Mb, Mc int32
	var fv, k1, k2, k3, Md, Me, k4, Mf, Mg, U, Mh, Mi, Mj, fw, Mk, Ml int32
	var fx, k5, k6, k7, Mm, Mn, k8, Mo, Mp, z, Mq, Mr, Ms, Mt, tB, tC int32
	var tD, tE, tF, fy, cC, k9, tG, Mu, la, cD, Mv, Mw, cE, tH, lb, tI int32
	var tJ, tK, tL, tM, Mx, tN, tO, tP, tQ, lc, ld, tR, tS, My, tT, tU int32
	var le, tV, Mz, MA, MB, MC, MD, ME, tW, tX, tY, tZ, lf, MF, fz, cF int32
	var lg, MG, lh, fA, MH, MI, cG, t0, li, t1, t2, t3, t4, t5, MJ, t6 int32
	var t7, t8, t9, lj, lk, ua, ub, MK, uc, ud, ll, ue, ML, MM, MN, MO int32
	var MP, uf, ug, uh, ui, lm, MQ, fB, MR, uj, MS, ln, MT, cH, MU, MV int32
	var MW, fC, MX, MY, fD, lo, lp, lq, MZ, M0, lr, M1, M2, ap, M3, M4 int32
	var M5, bu, cI, M6, M7, M8, uk, M9, Na, Nb, Nc, Nd, ul, Ne, cJ, Nf int32
	var um, Ng, Nh, Ni, Nj, fE, Nk, Nl, un, Nm, Nn, No, uo, Np, Nq, fF int32
	var Nr, up, uq, Ns, Nt, ur, Nu, us, ut, q, uu, uv, fG, Nv, Nw, Nx int32
	var uw, fH, Ny, Nz, NA, NB, ux, fI, NC, ND, NE, uy, fJ, NF, NG, NH int32
	var NI, NJ, NK, uz, fK, NL, NM, NN, uA, fL, NO, NP, NQ, NR, NS, NT int32
	var NU, NV, fM, NW, bY, NX, fN, NY, NZ, fO, ls, lt, lu, N0, N1, lv int32
	var N2, N3, aq, N4, N5, N6, cK, N7, N8, N9, ad, Oa, ar, uB, fP, uC int32
	var Ob, Oc, cL, Od, t, Oe, lw, Of, Og, Oh, Oi, uD, fQ, uE, Oj, uF int32
	var uG, uH, Ok, Ol, Om, uI, On, bZ, Oo, uJ, uK, uL, Op, Oq, uM, fR int32
	var lx, Or, Os, Ot, Ou, G, Ov, fS, ly, Ow, Ox, Oy, lz, Oz, OA, uN int32
	var uO, uP, OB, uQ, OC, fT, OD, OE, OF, OG, OH, uR, uS, OI, lA, OJ int32
	var lB, uT, OK, fU, OL, OM, fV, lC, lD, lE, ON, OO, lF, OP, OQ, aS int32
	var OR, uU, lG, OS, OT, uV, OU, aT, uW, lH, fW, OV, uX, OW, uY, fX int32
	var uZ, bv, OX, s, OY, lI, fY, u0, u1, u2, u3, u4, u5, u6, cM, fZ int32
	var f0, f1, f2, OZ, O0, O1, O2, O3, u7, O4, b0, u8, O5, u9, O6, O7 int32
	var va, O8, O9, Pa, vb, Pb, lJ, f3, Pc, Pd, w, Pe, h, lK, Pf, Pg int32
	var V, Ph, as, vc, b1, Pi, Pj, Pk, Pl, vd, Pm, ve, Pn, Po, Pp, Pq int32
	var Pr, Ps, vf, vg, vh, vi, bw, Pt, Pu, Pv, Pw, Px, Py, Pz, f4, vj int32
	var f5, vk, PA, vl, vm, vn, PB, PC, PD, lL, PE, lM, vo, PF, vp, PG int32
	var PH, PI, PJ, PK, f6, PL, PM, f7, lN, lO, lP, PN, PO, lQ, PP, PQ int32
	var W, PR, PS, vq, PT, PU, vr, at, lR, n, lS, PV, bd, PW, vs, PX int32
	var PY, vt, PZ, vu, P0, vv, P1, vw, P2, P3, vx, vy, vz, vA, vB, P4 int32
	var vC, P5, lT, P6, lU, vD, lV, P7, vE, lW, f8, P8, P9, lX, vF, lY int32
	var Qa, vG, lZ, Qb, aU, g, b2, bx, l4, b3, au, Qc, Qd, Qe, Qf, vH int32
	var l5, Qg, Qh, Qi, Qj, l6, Qk, Ql, l7, Qm, vI, vJ, Qn, l8, Qo, Qp int32
	var l9, Qq, vK, vL, f9, b4, Qr, Qs, ga, ma, Qt, Qu, Qv, Qw, Qx, Qy int32
	var Qz, vM, QA, vN, vO, vP, vQ, QB, QC, vR, QD, vS, QE, QF, vT, vU int32
	var QG, QH, QI, QJ, QK, QL, QM, vV, mb, QN, vW, QO, vX, be, mc, QP int32
	var gb, QQ, QR, gc, md, me, mf, QS, QT, mg, QU, QV, av, QW, QX, QY int32
	var b5, QZ, aV, by, ae, cN, Q0, cO, Q1, cP, Q2, gd, Q3, ge, vY, gf int32
	var mh, vZ, v0, gg, mi, Q4, mj, gh, mk, ml, b6, v1, Q5, v2, Q6, Q7 int32
	var mm, v3, v4, v5, v6, v7, Q8, Q9, v8, v9, mn, wa, Ra, gi, wb, Rb int32
	var Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, wc, Rm, Rn, af, wd, Ro int32
	var gj, Rp, Rq, gk, mo, mp, mq, Rr, Rs, mr, Rt, Ru, aW, Rv, cQ, Rw int32
	var Rx, Ry, we, Rz, RA, RB, wf, RC, RD, RE, RF, RG, ms, gl, RH, RI int32
	var gm, mt, mu, mv, RJ, RK, mw, RL, RM, N, RN, RO, RP, cR, mx, wg int32
	var RQ, my, cS, RR, RS, cT, wh, mz, wi, wj, wk, wl, wm, RT, wn, wo int32
	var wp, wq, mA, mB, wr, ws, RU, wt, wu, mC, wv, RV, RW, RX, RY, RZ int32
	var R0, ww, wx, wy, wz, mD, R1, gn, cU, mE, R2, mF, gp, R3, R4, cV int32
	var wA, mG, wB, wC, wD, wE, wF, R5, wG, wH, wI, wJ, mH, mI, wK, wL int32
	var R6, wM, wN, mJ, wO, R7, R8, R9, Sa, Sb, wP, wQ, wR, wS, mK, Sc int32
	var gq, Sd, wT, Se, mL, Sf, cW, Sg, Sh, Si, gr, Sj, Sk, gs, mM, mN int32
	var mO, Sl, Sm, mP, Sn, So, aw, Sp, Sq, Sr, bf, Ss, wU, cX, St, Su int32
	var wV, wW, wX, b7, bz, ag, cY, Sv, cZ, Sw, c0, Sx, gt, Sy, gu, wY int32
	var gv, mQ, wZ, w0, gw, mR, Sz, mS, gx, mT, mU, b8, gy, SA, w1, SB int32
	var SC, mV, w2, w3, w4, w5, SD, SE, w6, w7, w8, SF, gz, SG, SH, SI int32
	var SJ, SK, SL, w9, xa, SM, c1, SN, xb, SO, SP, SQ, SR, gA, SS, ST int32
	var xc, SU, SV, SW, xd, SX, SY, gB, SZ, xe, xf, S0, S1, xg, S2, xh int32
	var xi, ax, xj, xk, gC, S3, S4, S5, xl, gD, S6, S7, S8, S9, xm, gE int32
	var Ta, Tb, Tc, xn, gF, Td, Te, Tf, Tg, Th, Ti, xo, gG, Tj, Tk, Tl int32
	var xp, gH, Tm, Tn, To, Tp, Tq, Tr, Ts, bg, Tt, xq, xr, xs, Tu, gI int32
	var Tv, Tw, xt, xu, xv, xw, Tx, Ty, Tz, TA, TB, TC, xx, gJ, TD, TE int32
	var gK, mW, mX, mY, TF, TG, mZ, gL, TH, TI, gM, m0, m1, m2, TJ, TK int32
	var m3, H, gN, TL, TM, TN, TO, TP, c2, TQ, X, TR, m4, TS, c3, TT int32
	var TU, TV, gO, TW, TX, gP, m5, m6, m7, TY, TZ, m8, T1, T2, ay, T3 int32
	var T4, T5, c4, T6, xy, gQ, T7, T8, T9, xz, gR, Ua, Ub, Uc, Ud, Ue int32
	var Uf, gS, Ug, Uh, xA, Ui, aX, Uj, xB, gT, Uk, Ul, Um, xC, gU, Un int32
	var Uo, Up, Uq, Ur, b9, xD, c5, c6, m9, gV, xE, gW, Us, Ut, Uu, xF int32
	var gX, Uv, Uw, Ux, Uy, Uz, UA, UB, xG, UC, na, UD, UE, nb, UF, gY int32
	var UG, xH, UH, gZ, UI, UJ, g0, nc, nd, ne, UK, UL, nf, UM, UN, aY int32
	var UO, UP, UQ, xI, g1, xJ, xK, UR, ng, US, c7, UT, UU, UV, g2, UW int32
	var UX, g3, nh, ni, nj, UY, UZ, nk, U0, U1, az, U2, U3, U4, c8, nl int32
	var c9, da, db, xL, xM, g4, g5, o, dc, g6, xN, g7, U5, U6, U7, xO int32
	var g8, U8, U9, Va, Vb, Vc, Vd, Ve, g9, xP, xQ, Vf, xR, Vg, ha, Vh int32
	var Vi, hb, nm, nn, no, Vj, Vk, np, Vl, Vm, aZ, Vn, Vo, Vp, xS, nq int32
	var xT, hc, Vq, Vr, hd, nr, ns, nt, Vs, Vt, nu, Vu, Vv, a0, Vw, Vx int32
	var Vy, xU, Vz, xV, VA, VB, xW, VC, VD, xX, he, xY, hf, xZ, VE, VF int32
	var x0, x1, hg, VG, nv, VH, VI, hh, VJ, VK, hi, nw, nx, ny, VL, VM int32
	var nz, VN, VO, aA, VP, VQ, VR, a1, VS, VT, dd, de int32
	var bA, x2, x, nA, x3, VU, nB, x4, nC, VV, VW, VX, VY, VZ, V0, V1 int64
	var nD, V2, V3, x5, V4, x6, V5, V6, V7, x7, x8, x9, V8, V9, ya, hj int64
	var Wa, Wb, Wc, Wd, yb, We, yc, df, dg, Wf, Wg, Wh, Wi, Wj, Wk, Wl int64
	var Wm, Wn, Wo, Wp, Wq, yd, ye, Wr, Ws, yf, Wt, nE, yg, Wu, Wv, yh int64
	var yi, hk, yj, Ww, Wx, Wy, Wz, yk, WA, dh, WB, WC, WD, di, hl, WE int64
	var WF, hm, WG int64
	var ca, yl, ym, hn, ho float64
	_, _, _, _ = Et, HS, Q4, Sz
	hp = 0
	bA = 0
	yn = m.G0
	c = yn - 608
	m.G0 = c
	aB = l0 + 628
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x2 = *(*int64)(unsafe.Add(a, uint32(aB+yo<<5)))
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nF = *(*int32)(unsafe.Add(a, uint32(yp)+8))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(nF)+33)))
	yq = nG | 64
	*(*uint16)(unsafe.Add(a, uint32(nF)+33)) = uint16(yq)
	yr = *(*int32)(unsafe.Add(a, uint32(l0)))
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+4))
	m.StepsLeft = b - 1
	yt = m.T0[ys].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(yt)+20)))
	if yu == 1 {
		goto dm
	}
	O = l0 + 948
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if nI != 0 {
		goto dn
	}
	hq = 0
	m.StepsLeft = b - 1
	yw = Fn3351(m, O, c+503, hq)
	a = m.M
	b = m.StepsLeft
	if yw == hq {
		dd = hq
		de = c
		goto v
	}
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+503)))
	hr = yx
do:
	if uint32((hr-56)&255) < 16 {
		goto aF
	}
	nM = hr & 255
	if uint32(nM-73) < 6 {
		goto aF
	}
	if nM != 17 {
		goto dp
	}
aF:
	yy = m.G0
	bB = yy - 32
	m.G0 = bB
	nN = l0 + 624
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nP = nO << 5
	dj = nN + nP
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if uint32((dk-17)&255) <= 1 {
		goto dq
	}
	m.StepsLeft = b - 1
	yG = Fn3364(m, dk&255)
	a = m.M
	b = m.StepsLeft
	nU = dk
	nV = nP
	cc = yG
dr:
	hu = *(*int32)(unsafe.Add(a, uint32(l0+nV+628)))
	yH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(yH)+8))
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+5)))
	if yI&1 == 0 {
		goto ds
	}
dt:
	if cc == 536871040 {
		goto du
	}
	if cc != 536870925 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = 8432773
	m.StepsLeft = b - 1
	yK = Fn2688(m, l0, hu, 171, bB)
	a = m.M
	b = m.StepsLeft
	if yK == 0 {
		goto N
	}
	cd = 536870925
O:
	m.G0 = bB + 32
	if cd == 0 {
		goto dv
	}
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hv = yN
	P = cd
aH:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n2 = hw + 16
	ce = *(*int32)(unsafe.Add(a, uint32(hw)+16))
	yS = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(yS)+33)))
	if yT&32 != 0 {
		goto dw
	}
	if ce == 0 {
		goto dx
	}
	hx = ce
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+8)))
	n5 = base.B2i32(n4 == 14)
	if n4 == 14 {
		dm = n5
		dn = ce
		goto P
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	if n6 != 0 {
		hx = n6
		goto dy
	}
	dm = n5
	dn = ce
P:
	x = *(*int64)(unsafe.Add(a, uint32(aB+hv<<5)))
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = n2
	*(*int32)(unsafe.Add(a, uint32(n2))) = c + 484
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = bh
	yU = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+492)) = uint8(yU)
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = hy + 16
	yV = *(*int32)(unsafe.Add(a, uint32(hy)+16))
	*(*int32)(unsafe.Add(a, uint32(hy)+16)) = c + 472
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = yV
	n7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(n7)
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yW = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	*(*int32)(unsafe.Add(a, uint32(hz)+20)) = c + 440
	yX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(yX)+80))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+36))
	oa = n9 + n7
	*(*int32)(unsafe.Add(a, uint32(n8)+36)) = oa
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = hz + 20
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = yW
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = n9
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = A
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oa == bh {
		goto dz
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(ob)+8))
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	hA = *(*int32)(unsafe.Add(a, uint32(A)+144))
	if hA == 0 {
		goto dA
	}
	zb = *(*int32)(unsafe.Add(a, uint32(A)+140))
	dp = *(*int32)(unsafe.Add(a, uint32(zb+hA<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = hA - 1
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+392)))
	if zc == 0 {
		goto aI
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if oc == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, oc)
	a = m.M
	b = m.StepsLeft
aI:
	base.MemoryFill(m, dp, int32(0), int32(393))
	dq = dp
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = dq
	if dq == 0 {
		goto o
	}
	od = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if od != 0 {
		goto dB
	}
	og = c + 264
	oh = 0
	m.StepsLeft = b - 1
	ze = Fn3351(m, O, og, oh)
	a = m.M
	b = m.StepsLeft
	if ze == oh {
		goto o
	}
	oi = og
dC:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(oi))))
	if oj != 54 {
		goto dD
	}
	om = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if om != 0 {
		goto dE
	}
	oq = 0
	m.StepsLeft = b - 1
	zi = Fn3351(m, O, c+503, oq)
	a = m.M
	b = m.StepsLeft
	if zi == oq {
		goto o
	}
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+503)))
	or = zj
dF:
	os = 1
	hC = 0
	m.StepsLeft = b - 1
	ot = Fn2873(m, l0, l1, os, or&255, hC, hC)
	a = m.M
	b = m.StepsLeft
	if ot == hC {
		goto o
	}
	zk = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hD = zk
	dr = os
	ds = ot
dG:
	if hD != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	zm = Fn3351(m, O, c+264, 2)
	a = m.M
	b = m.StepsLeft
	if zm == 0 {
		goto dI
	}
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+264)))
	ox = zn
dJ:
	if ox&255 == 13 {
		goto dK
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 199, 0, 1)
	a = m.M
	b = m.StepsLeft
dI:
	g4 = 0
	g5 = bh
	o = c
	dc = O
	g6 = ds
	hm = bA
Q:
	xN = *(*int32)(unsafe.Add(a, uint32(o)+460))
	if xN != 0 {
		goto dL
	}
dM:
	xO = *(*int32)(unsafe.Add(a, uint32(o)+452))
	if xO != 0 {
		goto dN
	}
dO:
	Vb = *(*int32)(unsafe.Add(a, uint32(o)+440))
	Vc = *(*int32)(unsafe.Add(a, uint32(o)+444))
	*(*int32)(unsafe.Add(a, uint32(Vb))) = Vc
	Vd = *(*int32)(unsafe.Add(a, uint32(o)+472))
	Ve = *(*int32)(unsafe.Add(a, uint32(o)+476))
	*(*int32)(unsafe.Add(a, uint32(Vd))) = Ve
	g9 = 0
	if g4 == g9 {
		a1 = g9
		goto f
	}
	if P == 0 {
		goto dP
	}
	xP = 0
	if l2 == xP {
		goto dQ
	}
	xT = xP
dR:
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Vq = *(*int32)(unsafe.Add(a, uint32(hc)+32))
	if uint32(Vq) <= 23 {
		goto dS
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	if hd == 0 {
		goto aK
	}
	nr = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	ns = (0-nr)&7 + nr
	nt = ns + 24
	Vs = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	if base.B2i32(uint32(Vs) < uint32(nt))|base.B2i32(uint32(nt) < uint32(nr)) != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = nt
	if ns != 0 {
		a0 = ns
		goto aL
	}
aK:
	m.StepsLeft = b - 1
	Vt = Fn2611(m, hc, 24)
	a = m.M
	b = m.StepsLeft
	nu = Vt
dT:
	if nu != 0 {
		a0 = nu
		goto aL
	}
	Vu = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Vv = 1
	*(*uint8)(unsafe.Add(a, uint32(Vu)+73)) = uint8(Vv)
	a1 = 0
f:
	VS = *(*int32)(unsafe.Add(a, uint32(o)+484))
	VT = *(*int32)(unsafe.Add(a, uint32(o)+488))
	*(*int32)(unsafe.Add(a, uint32(VS))) = VT
	dd = a1
	de = o
v:
	m.G0 = de + 608
	m.StepsLeft = b
	return dd
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	nH = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 281, nH, 1)
	a = m.M
	b = m.StepsLeft
	dd = nH
	de = c
	goto v
dn:
	nJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nI - nJ
	yv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nK = (yv + nJ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nK
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+nK<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+503)) = uint8(nL)
	hr = nL
	goto do
dp:
	if l2 == 0 {
		goto dU
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	n0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = yQ + n0
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n1 = (yR - n0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = n1
	hv = n1
	P = hp
	goto aH
dV:
	m.StepsLeft = b - 1
	Fn10874(m, hs, nR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	yz = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	yA = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	if dl&-268435456 == 268435456 {
		goto dW
	}
	ht = dl & -268238848
	if ht != 537001984 {
		goto dX
	}
	cb = 2
x:
	if cb != yA-yz {
		goto dY
	}
	nS = dk
dZ:
	nT = nO << 5
	yF = *(*int32)(unsafe.Add(a, uint32(nN+nT)+16))
	nU = nS
	nV = nT
	cc = yF
	goto dr
dW:
	hs = dl & 268435455
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+276))
	if uint32(nR) <= uint32(hs) {
		goto dV
	}
	yB = *(*int32)(unsafe.Add(a, uint32(nQ)+272))
	yC = *(*int32)(unsafe.Add(a, uint32(yB+hs<<2)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+4))
	cb = yD
	goto x
d0:
	cb = 3
	goto x
dX:
	if ht == 536936448 {
		cb = 1
		goto x
	}
	if ht != 536870912 {
		goto d0
	}
	yE = *(*int32)(unsafe.Add(a, uint32(dl&65535*12)+uint32(_consts[1])))
	cb = yE
	goto x
dY:
	nS = 126
	goto dZ
N:
	cd = 0
	goto O
du:
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 8482065
	m.StepsLeft = b - 1
	yM = Fn2688(m, l0, hu, 171, bB+16)
	a = m.M
	b = m.StepsLeft
	if yM != 0 {
		cd = 536871040
		goto O
	}
	goto N
aG:
	m.StepsLeft = b - 1
	yL = Fn2679(m, l0, cc, hu, l1, nU&255)
	a = m.M
	b = m.StepsLeft
	if yL == 0 {
		goto N
	}
	cd = cc
	goto O
ds:
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(nW)+33)))
	if yJ&64 == 0 {
		goto aG
	}
	goto dt
dv:
	dd = 0
	de = c
	goto v
dU:
	if l3 == 0 {
		nZ = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 299, nZ, 1)
		a = m.M
		b = m.StepsLeft
		dd = nZ
		de = c
		goto v
	}
	yO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	nX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = yO + nX
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nY = (yP - nX) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nY
	hv = nY
	P = 536870991
	goto aH
dw:
	dm = 1
	dn = ce
	goto P
dx:
	n3 = 0
	dm = n3
	dn = n3
	goto P
o:
	xM = 0
	g4 = xM
	g5 = bh
	o = c
	dc = O
	g6 = xM
	hm = bA
	goto Q
dz:
	yY = *(*int32)(unsafe.Add(a, uint32(ob)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, yY, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	goto o
dA:
	y1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hB = y1 + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(y2) < uint32(hB) {
		goto d1
	}
d2:
	y4 = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if uint32(y4) < uint32(hB) {
		goto d3
	}
d4:
	m.StepsLeft = b - 1
	do = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if do != 0 {
		base.MemoryFill(m, do, int32(0), int32(400))
		y7 = *(*int32)(unsafe.Add(a, uint32(A)))
		y8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
		*(*int32)(unsafe.Add(a, uint32(y7+y8<<2))) = do
		y9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = y9 + 1
		dq = do
		goto aJ
	}
aM:
	za = 1
	*(*uint8)(unsafe.Add(a, uint32(y0)+73)) = uint8(za)
	dq = 0
	goto aJ
d1:
	m.StepsLeft = b - 1
	y3 = Fn2953(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if y3 == 0 {
		goto aM
	}
	goto d2
d3:
	y5 = *(*int32)(unsafe.Add(a, uint32(A)+144))
	m.StepsLeft = b - 1
	y6 = Fn2953(m, A+140, hB-y5)
	a = m.M
	b = m.StepsLeft
	if y6 == 0 {
		goto aM
	}
	goto d4
dB:
	oe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = od - oe
	zd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	of = (zd + oe) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = of
	oi = l0 + of<<5 + 624
	goto dC
dD:
	zf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ok = 1
	ol = zf + ok
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ol
	zg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (zg - ok) & 3
	hD = ol
	dr = hp
	ds = hp
	goto dG
dE:
	on = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = om - on
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oo = (zh + on) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = oo
	op = int32(*(*uint8)(unsafe.Add(a, uint32(l0+oo<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+503)) = uint8(op)
	or = op
	goto dF
dK:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = bi
	nA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = nA
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = nA
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = nA
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = 34359738368
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(hE)
	oy = c + 312
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = oy
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(hE)
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hF + 16
	zo = *(*int32)(unsafe.Add(a, uint32(hF)+16))
	*(*int32)(unsafe.Add(a, uint32(hF)+16)) = c + 252
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = zo
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zp = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	*(*int32)(unsafe.Add(a, uint32(hG)+20)) = c + 220
	zq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(zq)+80))
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+36))
	oB = oA + hE
	*(*int32)(unsafe.Add(a, uint32(oz)+36)) = oB
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = hG + 20
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = zp
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = oA
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = B
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oB == bi {
		goto d5
	}
	zs = *(*int32)(unsafe.Add(a, uint32(oC)+8))
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	hH = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if hH == 0 {
		goto d6
	}
	zE = *(*int32)(unsafe.Add(a, uint32(B)+140))
	du = *(*int32)(unsafe.Add(a, uint32(zE+hH<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = hH - 1
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(du)+392)))
	if zF == 0 {
		goto aN
	}
	oD = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if oD == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, oD)
	a = m.M
	b = m.StepsLeft
aN:
	base.MemoryFill(m, du, int32(0), int32(393))
	dv = du
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = dv
	if dv == 0 {
		goto d7
	}
	aC = l0 + 920
	zG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oE = *(*int32)(unsafe.Add(a, uint32(aB+zG<<5)))
	dw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	zH = *(*int32)(unsafe.Add(a, uint32(dw)+32))
	if uint32(zH) <= 31 {
		goto d8
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto aP
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	hK = (0-hJ)&7 + hJ
	hL = hK + 32
	zJ = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if base.B2i32(uint32(zJ) < uint32(hL))|base.B2i32(uint32(hL) < uint32(hJ)) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = hL
	if hK != 0 {
		ah = hK
		goto aQ
	}
aP:
	m.StepsLeft = b - 1
	zK = Fn2611(m, dw, 32)
	a = m.M
	b = m.StepsLeft
	hM = zK
d9:
	if hM != 0 {
		ah = hM
		goto aQ
	}
	zL = *(*int32)(unsafe.Add(a, uint32(aC)))
	zM = 1
	*(*uint8)(unsafe.Add(a, uint32(zL)+73)) = uint8(zM)
	u = 0
ea:
	if u == 0 {
		goto b
	}
	dy = base.I32_wrap_i64(x2)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = u
	if oj == 54 {
		goto eb
	}
	hN = 9
ec:
	dz = l0 + 624
	oF = l0 + 756
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if oG != 0 {
		goto ed
	}
	m.StepsLeft = b - 1
	zR = Fn3351(m, O, c+607, 2)
	a = m.M
	b = m.StepsLeft
	if zR == 0 {
		goto b
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	oK = zS
ee:
	oL = oK & 255
	switch oL - 2 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto R
	case 12:
		goto ef
	default:
	}
	if oL == 67 {
		goto eg
	}
R:
	GN = *(*int32)(unsafe.Add(a, uint32(oF)))
	rF = 1
	rG = GN + rF
	*(*int32)(unsafe.Add(a, uint32(oF))) = rG
	GO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (GO - rF) & 3
	R = 0
	je = rG
aR:
	if je != 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	GQ = Fn3351(m, O, c+540, 2)
	a = m.M
	b = m.StepsLeft
	if GQ == 0 {
		goto b
	}
	GR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	rH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = GR + rH
	GS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rI = (GS - rH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rI
	rJ = rI
ei:
	x7 = *(*int64)(unsafe.Add(a, uint32(l0+628+(rJ<<5+32)&96)))
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = jf
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(jf)
	m.StepsLeft = b - 1
	K = Fn2874(m, l0, l1, 2, c+540, u, c+596, c+600)
	a = m.M
	b = m.StepsLeft
	if K == jf {
		goto b
	}
	x8 = x7 & 4294967295
	jg = base.I32_wrap_i64(x7)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+596))
	if uint32(ct-11) <= 1 {
		goto ej
	}
	if uint32(ct-9) < 4294967290 {
		goto ek
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if R == 0 {
		goto el
	}
	if ad == 536871282 {
		goto aS
	}
em:
	ar = ct
	uB = 0
	fP = ad
en:
	switch ar - 3 {
	case 0, 1:
		goto eo
	default:
	case 6, 7:
		fR = P
		goto S
	}
	Op = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(dz+Op<<5))))
	if Oq != 12 {
		goto ep
	}
	uM = 0
eq:
	fR = uM
S:
	lx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+572)) = uint8(lx)
	*(*uint8)(unsafe.Add(a, uint32(c)+540)) = uint8(lx)
	if uB == lx {
		lB = jg
		goto aT
	}
	Or = *(*int32)(unsafe.Add(a, uint32(l0)))
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+4))
	m.StepsLeft = b - 1
	Ot = m.T0[Os].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(Ot)+20)))
	if Ou != 0 {
		lB = dy
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = l0
	G = c + 540
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(G)+32)))
	if Ov != 0 {
		goto er
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+536)))
	ly = *(*int32)(unsafe.Add(a, uint32(fS)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = ly + 20
	Ow = *(*int32)(unsafe.Add(a, uint32(ly)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Ow
	*(*int32)(unsafe.Add(a, uint32(ly)+20)) = G
	Ox = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Oy = *(*int32)(unsafe.Add(a, uint32(Ox)+80))
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = lz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Oy
	Oz = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)+80))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = lz
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = OA
	uN = *(*int32)(unsafe.Add(a, uint32(fS)+20))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+36))
	uP = 1
	*(*int32)(unsafe.Add(a, uint32(uN)+36)) = uO + uP
	*(*uint8)(unsafe.Add(a, uint32(G)+32)) = uint8(uP)
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = lz
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = uO
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if OB == 0 {
		goto w
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	OC = m.G0
	fT = OC - 16
	m.G0 = fT
	OD = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if OD == -1 {
		goto es
	}
	OF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	OG = *(*int32)(unsafe.Add(a, uint32(uQ)+8))
	OH = *(*int32)(unsafe.Add(a, uint32(OG)))
	m.StepsLeft = b - 1
	uR = Fn2640(m, OF, OH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = uR
	uS = base.B2i32(uR != 0)
et:
	m.G0 = fT + 16
	if uS == 0 {
		goto eu
	}
	OI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	yf = *(*int64)(unsafe.Add(a, uint32(aB+OI<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = yf
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = yf
	lA = 0
	m.StepsLeft = b - 1
	OJ = Fn2867(m, l0, 536871016, 4, c+128, lA)
	a = m.M
	b = m.StepsLeft
	if OJ == lA {
		aX = lA
		goto d
	}
	lB = dy
aT:
	uT = ar - 3
	if uint32(uT) < 8 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	ou = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hD - ou
	zl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ov = (zl + ou) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ov
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ov<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+264)) = uint8(ow)
	ox = ow
	goto dJ
T:
	xE = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if xE != 0 {
		goto ew
	}
ex:
	xF = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if xF != 0 {
		goto ey
	}
ez:
	Uy = *(*int32)(unsafe.Add(a, uint32(c)+220))
	Uz = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(Uy))) = Uz
	UA = *(*int32)(unsafe.Add(a, uint32(c)+252))
	UB = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(UA))) = UB
	if m9 == 0 {
		goto eA
	}
	UC = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if UC != 0 {
		goto eB
	}
eC:
	UE = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if UE != 0 {
		goto eD
	}
eE:
	if P == 0 {
		xJ = O
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = x
	gY = 0
	m.StepsLeft = b - 1
	UG = Fn2867(m, l0, P, 5, c+56, gY)
	a = m.M
	b = m.StepsLeft
	if UG == gY {
		nl = gY
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = x
	if P == 536870925 {
		goto eF
	}
eG:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	UI = *(*int32)(unsafe.Add(a, uint32(gZ)+32))
	if uint32(UI) <= 23 {
		goto eH
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	if g0 == 0 {
		goto aV
	}
	nc = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	nd = (0-nc)&7 + nc
	ne = nd + 24
	UK = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	if base.B2i32(uint32(UK) < uint32(ne))|base.B2i32(uint32(ne) < uint32(nc)) != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = ne
	if nd != 0 {
		aY = nd
		goto aW
	}
aV:
	m.StepsLeft = b - 1
	UL = Fn2611(m, gZ, 24)
	a = m.M
	b = m.StepsLeft
	nf = UL
eI:
	if nf != 0 {
		aY = nf
		goto aW
	}
	UM = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	UN = 1
	*(*uint8)(unsafe.Add(a, uint32(UM)+73)) = uint8(UN)
	g1 = 0
eJ:
	if g1 != 0 {
		xJ = g1
		goto aU
	}
	c9 = gY
	da = g1
	db = 0
V:
	xL = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if xL == oy {
		g4 = db
		g5 = c9
		o = c
		dc = da
		g6 = ds
		hm = hl
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, xL)
	a = m.M
	b = m.StepsLeft
	g4 = db
	g5 = c9
	o = c
	dc = da
	g6 = ds
	hm = hl
	goto Q
d5:
	zr = *(*int32)(unsafe.Add(a, uint32(oC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, zr, 133, c+80, 2)
	a = m.M
	b = m.StepsLeft
	m9 = 0
	gV = bi
	hl = bA
	goto T
d6:
	zu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hI = zu + 1
	zv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(zv) < uint32(hI) {
		goto eK
	}
eL:
	zx = *(*int32)(unsafe.Add(a, uint32(B)+148))
	if uint32(zx) < uint32(hI) {
		goto eM
	}
eN:
	m.StepsLeft = b - 1
	dt = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if dt != 0 {
		base.MemoryFill(m, dt, int32(0), int32(400))
		zA = *(*int32)(unsafe.Add(a, uint32(B)))
		zB = *(*int32)(unsafe.Add(a, uint32(B)+4))
		*(*int32)(unsafe.Add(a, uint32(zA+zB<<2))) = dt
		zC = *(*int32)(unsafe.Add(a, uint32(B)+4))
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = zC + 1
		dv = dt
		goto aO
	}
aX:
	zD = 1
	*(*uint8)(unsafe.Add(a, uint32(zt)+73)) = uint8(zD)
	dv = 0
	goto aO
eK:
	m.StepsLeft = b - 1
	zw = Fn2953(m, B, 1)
	a = m.M
	b = m.StepsLeft
	if zw == 0 {
		goto aX
	}
	goto eL
eM:
	zy = *(*int32)(unsafe.Add(a, uint32(B)+144))
	m.StepsLeft = b - 1
	zz = Fn2953(m, B+140, hI-zy)
	a = m.M
	b = m.StepsLeft
	if zz == 0 {
		goto aX
	}
	goto eN
d7:
	m9 = 0
	gV = bi
	hl = bA
	goto T
p:
	m9 = c5
	gV = c6
	hl = di << 32
	goto T
b:
	xD = 0
	c5 = xD
	c6 = xD
	di = bA
	goto p
aQ:
	zN = 1105
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(zN)
	x3 = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = x3
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = x3
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ah + 16
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	zP = zO & 248
	*(*uint8)(unsafe.Add(a, uint32(ah)+2)) = uint8(zP)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = base.I64_extend_i32_u(oE) | base.I64_extend_i32_u(oE+1)<<32
	u = ah
	goto ea
d8:
	m.StepsLeft = b - 1
	zI = Fn2612(m, dw, 32)
	a = m.M
	b = m.StepsLeft
	hM = zI
	goto d9
eb:
	hN = 10
	goto ec
l:
	m.StepsLeft = b - 1
	Fn2623(m, l0, jg, b9, 0)
	a = m.M
	b = m.StepsLeft
	goto b
aS:
	b9 = 186
	goto l
ed:
	oH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oG - oH
	zQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oI = (zQ + oH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = oI
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(dz+oI<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+607)) = uint8(oJ)
	oK = oJ
	goto ee
eg:
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if qi != 0 {
		goto eO
	}
	qk = 0
	m.StepsLeft = b - 1
	DF = Fn3351(m, O, c+607, qk)
	a = m.M
	b = m.StepsLeft
	if DF == qk {
		goto b
	}
	DG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ql = 1
	qm = DG + ql
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qm
	DH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (DH - ql) & 3
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	qn = DI
	iy = qm
eP:
	qo = 1
	qp = qn & 255
	switch qp - 2 {
	case 0, 12, 13:
		goto R
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		R = qo
		je = iy
		goto aR
	case 11:
		goto eQ
	default:
	}
	if qp == 110 {
		goto R
	}
	R = qo
	je = iy
	goto aR
ef:
	dA = 0
	zT = *(*int32)(unsafe.Add(a, uint32(c)+284))
	zU = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if zT == dA-zU {
		goto eR
	}
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = x
	m.StepsLeft = b - 1
	zV = Fn2867(m, l0, 536871018, 18, c+144, 1)
	a = m.M
	b = m.StepsLeft
	if zV == 0 {
		c5 = 0
		c6 = dA
		di = bA
		goto p
	}
eR:
	zW = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if zW != 0 {
		goto eS
	}
eT:
	zY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VU = *(*int64)(unsafe.Add(a, uint32(aB+zY<<5)))
	nB = int64(uint64(VU) >> 32)
	oM = base.I32_wrap_i64(nB)
	a2 = c + 264
	zZ = m.G0
	k = zZ - 256
	m.G0 = k
	oN = c + 484
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+12))
	if oO == 0 {
		goto eU
	}
	p = oO
eV:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = oM
	pV = 1
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(p)+34)))
	if Da&pV != 0 {
		goto eW
	}
eX:
	pY = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	Dc = *(*int32)(unsafe.Add(a, uint32(a2)))
	pZ = pY + Dc
	Dd = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	p0 = Dd | pY
	if pZ|p0 == 0 {
		bk = pV
		goto m
	}
	p1 = base.B2i32(p0 != 0)
	if dr|p1 != 0 {
		goto z
	}
	De = int32(*(*uint16)(unsafe.Add(a, uint32(p)+88)))
	if De&1 == 0 {
		goto z
	}
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+28)))
	if Df&1 == 0 {
		goto z
	}
	iq = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	if iq == 0 {
		goto z
	}
	if 268435455 < uint32(iq) {
		goto aY
	}
	d1 = iq << 4
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Dg = *(*int32)(unsafe.Add(a, uint32(d2)+32))
	if uint32(Dg) < uint32(d1) {
		goto eY
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if d3 == 0 {
		goto aZ
	}
	ir = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	is = (0-ir)&7 + ir
	it = is + d1
	Di = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if base.B2i32(uint32(Di) < uint32(it))|base.B2i32(uint32(it) < uint32(ir)) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = it
	if is != 0 {
		bH = is
		goto a0
	}
aZ:
	m.StepsLeft = b - 1
	Dj = Fn2611(m, d2, d1)
	a = m.M
	b = m.StepsLeft
	bH = Dj
a0:
	if bH == 0 {
		goto aY
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	if p2 != 0 {
		goto eZ
	}
	iu = 0
	nD = base.I64_extend_i32_u(bH) << 32
a1:
	*(*int64)(unsafe.Add(a, uint32(p)+80)) = nD
	p6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	p7 = p6 | 2097152
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p7
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = iu | pZ<<2
	ck = 1
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+34)))
	if Dl&ck == 0 {
		goto e0
	}
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+89)))
	if Dm&2 == 0 {
		goto a2
	}
	iv = *(*int32)(unsafe.Add(a, uint32(p)+64))
	p8 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+100))
	if uint32(p9) <= uint32(iv) {
		goto e1
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(p8)+96))
	*(*int32)(unsafe.Add(a, uint32(Dn+iv*36))) = p7
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(p)+89)))
	if Do&2 == 0 {
		goto a2
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)+64))
	qa = *(*int32)(unsafe.Add(a, uint32(p)+36))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+100))
	if uint32(qb) <= uint32(iw) {
		goto e2
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(qa)+96))
	qc = *(*int32)(unsafe.Add(a, uint32(p)+76))
	qd = base.I32_rotr(qc&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(Dp+iw*36)+28)) = qd<<5&1073741824 | qd<<7 | int32(uint32(qc)>>2)
a2:
	Dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qe = Dq | 131072
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = qe
	Dr = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	if Dr&256 == 0 {
		bk = ck
		goto m
	}
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(p)+89)))
	if Ds&2 == 0 {
		bk = ck
		goto m
	}
	ix = *(*int32)(unsafe.Add(a, uint32(p)+64))
	qf = *(*int32)(unsafe.Add(a, uint32(p)+36))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+100))
	if uint32(qg) <= uint32(ix) {
		goto e3
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(qf)+96))
	*(*int32)(unsafe.Add(a, uint32(Dt+ix*36))) = qe
	bk = ck
m:
	m.G0 = k + 256
	if bk == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	qh = Fn2699(m, l0, c+220, u)
	a = m.M
	b = m.StepsLeft
	c5 = base.B2i32(qh != 0)
	c6 = qh
	di = nB
	goto p
eS:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = x
	hO = 0
	m.StepsLeft = b - 1
	zX = Fn2867(m, l0, 536871014, 18, c+136, hO)
	a = m.M
	b = m.StepsLeft
	if zX == hO {
		c5 = hO
		c6 = dA
		di = bA
		goto p
	}
	goto eT
e3:
	DC = m.G0
	d7 = DC - 16
	m.G0 = d7
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = qg
	*(*int32)(unsafe.Add(a, uint32(d7))) = ix
	m.StepsLeft = b - 1
	DD = Fn10873(m, 8584077, d7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = DD
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	DA = m.G0
	d6 = DA - 16
	m.G0 = d6
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = qb
	*(*int32)(unsafe.Add(a, uint32(d6))) = iw
	m.StepsLeft = b - 1
	DB = Fn10873(m, 8584077, d6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = DB
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	Dy = m.G0
	d5 = Dy - 16
	m.G0 = d5
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = p9
	*(*int32)(unsafe.Add(a, uint32(d5))) = iv
	m.StepsLeft = b - 1
	Dz = Fn10873(m, 8584077, d5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Dz
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	Dw = m.G0
	d4 = Dw - 16
	m.G0 = d4
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = pX
	*(*int32)(unsafe.Add(a, uint32(d4))) = io
	m.StepsLeft = b - 1
	Dx = Fn10873(m, 8584077, d4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Dx
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z0 = *(*int32)(unsafe.Add(a, uint32(hP)+20))
	*(*int32)(unsafe.Add(a, uint32(hP)+20)) = k + 40
	z1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(z1)+80))
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+36))
	oR = oQ + 1
	*(*int32)(unsafe.Add(a, uint32(oP)+36)) = oR
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = hP + 20
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = z0
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = oQ
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = C
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oR == ai {
		goto e6
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(oS)+8))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	hQ = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if hQ == 0 {
		goto e7
	}
	Af = *(*int32)(unsafe.Add(a, uint32(C)+140))
	dC = *(*int32)(unsafe.Add(a, uint32(Af+hQ<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = hQ - 1
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+392)))
	if Ag == 0 {
		goto a3
	}
	oT = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if oT == 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, oT)
	a = m.M
	b = m.StepsLeft
a3:
	base.MemoryFill(m, dC, int32(0), int32(393))
	dD = dC
a4:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = dD
	if dD == 0 {
		Y = ai
		goto c
	}
	oU = l0 + 628
	Ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x4 = *(*int64)(unsafe.Add(a, uint32(oU+Ah<<5)))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = x4
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = x4
	oV = 0
	m.StepsLeft = b - 1
	Ai = Fn2867(m, l0, 536871016, 4, k+24, oV)
	a = m.M
	b = m.StepsLeft
	if Ai == oV {
		Y = ai
		goto c
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+4))
	m.StepsLeft = b - 1
	Al = m.T0[Ak].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(Al)+20)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	An = *(*int32)(unsafe.Add(a, uint32(dE)+32))
	if uint32(An) <= 27 {
		goto e8
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if dF == 0 {
		goto a5
	}
	hS = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	hT = (0-hS)&7 + hS
	hU = hT + 28
	Ap = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	if base.B2i32(uint32(Ap) < uint32(hU))|base.B2i32(uint32(hU) < uint32(hS)) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = hU
	if hT != 0 {
		I = hT
		goto a6
	}
a5:
	m.StepsLeft = b - 1
	Aq = Fn2611(m, dE, 28)
	a = m.M
	b = m.StepsLeft
	hV = Aq
e9:
	if hV != 0 {
		I = hV
		goto a6
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	As = 1
	*(*uint8)(unsafe.Add(a, uint32(Ar)+73)) = uint8(As)
	Y = ai
c:
	pS = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if pS != 0 {
		goto fa
	}
fb:
	pT = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if pT != 0 {
		goto fc
	}
fd:
	C7 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	C8 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(C7))) = C8
	pU = 0
	if Y == pU {
		bk = pU
		goto m
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(oN)+12))
	p = C9
	goto eV
e6:
	z2 = *(*int32)(unsafe.Add(a, uint32(oS)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, z2, 133, k, 2)
	a = m.M
	b = m.StepsLeft
	Y = ai
	goto c
e7:
	z5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hR = z5 + 1
	z6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(z6) < uint32(hR) {
		goto fe
	}
ff:
	z8 = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if uint32(z8) < uint32(hR) {
		goto fg
	}
fh:
	m.StepsLeft = b - 1
	dB = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if dB != 0 {
		base.MemoryFill(m, dB, int32(0), int32(400))
		Ab = *(*int32)(unsafe.Add(a, uint32(C)))
		Ac = *(*int32)(unsafe.Add(a, uint32(C)+4))
		*(*int32)(unsafe.Add(a, uint32(Ab+Ac<<2))) = dB
		Ad = *(*int32)(unsafe.Add(a, uint32(C)+4))
		*(*int32)(unsafe.Add(a, uint32(C)+4)) = Ad + 1
		dD = dB
		goto a4
	}
a7:
	Ae = 1
	*(*uint8)(unsafe.Add(a, uint32(z4)+73)) = uint8(Ae)
	dD = 0
	goto a4
fe:
	m.StepsLeft = b - 1
	z7 = Fn2953(m, C, 1)
	a = m.M
	b = m.StepsLeft
	if z7 == 0 {
		goto a7
	}
	goto ff
fg:
	z9 = *(*int32)(unsafe.Add(a, uint32(C)+144))
	m.StepsLeft = b - 1
	Aa = Fn2953(m, C+140, hR-z9)
	a = m.M
	b = m.StepsLeft
	if Aa == 0 {
		goto a7
	}
	goto fh
a6:
	At = 1047
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(At)
	if dr != 0 {
		goto fi
	}
	cf = 6
fj:
	*(*uint8)(unsafe.Add(a, uint32(I)+24)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	nC = base.I64_extend_i32_u(dy) | base.I64_extend_i32_u(oM)<<32
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = nC
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	Av = Au & 248
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(Av)
	Aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(Aw)+8))
	Ax = *(*int32)(unsafe.Add(a, uint32(oW)+4))
	*(*int32)(unsafe.Add(a, uint32(oW)+4)) = Ax | 1024
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Ay == 1 {
		goto fk
	}
	if Am != 0 {
		goto fl
	}
	oY = 291
fm:
	hW = 0
	m.StepsLeft = b - 1
	i = Fn2631(m, l0, I, P, oY, dy, 1, hW, hW)
	a = m.M
	b = m.StepsLeft
	if i == hW {
		Y = ai
		goto c
	}
	a3 = l0 + 16
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	AA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	AB = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = AA&-513 | AB&512
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+68)))
	if oZ&7 == 1 {
		goto fn
	}
	o4 = cf & 254
	if o4 == 6 {
		goto fo
	}
	o6 = oZ
fp:
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+33)))
	o7 = 2
	o8 = o6 & 6
	if o8 == 4 {
		goto fq
	}
	o9 = 0
fr:
	if o8 == 2 {
		goto fs
	}
	pa = o9
ft:
	pb = AK&-4 | pa
	dH = pb | 1
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(dH)
	if cf == 7 {
		goto fu
	}
	AN = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(AN)
	if o4 != 4 {
		goto fv
	}
	pd = dH & 65527
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(pd)
	AO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = AO | 1048576
	if cf != 5 {
		bC = pd
		goto A
	}
	pe = dH & 65523
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(pe)
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+88)))
	AQ = AP & 65407
	*(*uint16)(unsafe.Add(a, uint32(i)+88)) = uint16(AQ)
	bC = pe
A:
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+33)))
	if AR&16 != 0 {
		goto fw
	}
	hY = 0
	pf = *(*int32)(unsafe.Add(a, uint32(dG+16)))
	if pf == hY {
		h0 = hY
		goto a8
	}
	hZ = pf
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+8))))
	if AS == 4 {
		goto fy
	}
	pg = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	if pg != 0 {
		hZ = pg
		goto fx
	}
	h0 = hY
a8:
	dI = h0 | bC&-17
fz:
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(dI)
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+33)))
	if AT&32 != 0 {
		goto fA
	}
	h1 = 0
	ph = *(*int32)(unsafe.Add(a, uint32(dG+16)))
	if ph == h1 {
		h3 = h1
		goto a9
	}
	h2 = ph
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(h2+8))))
	if AV == 14 {
		goto fC
	}
	pi = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	if pi != 0 {
		h2 = pi
		goto fB
	}
	h3 = h1
a9:
	AW = h3 | dI&65503
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(AW)
fD:
	AX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+4))
	if AY == 0 {
		goto fE
	}
fF:
	A0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A0 | 1048576
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 0
	e = k + 84
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	A1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = J
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 948
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(J)
	A2 = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = A2
	A3 = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = A3
	A4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = A4
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = k + 216
	pk = *(*int32)(unsafe.Add(a, uint32(bE)+440))
	*(*int32)(unsafe.Add(a, uint32(bE)+440)) = pk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = J
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = pk
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+4)))
	if A5&4 != 0 {
		goto fG
	}
fH:
	dJ = m.G0
	bF = dJ + -64
	m.G0 = bF
	Bg = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if Bg == -1 {
		goto fI
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+4)))
	if Bi&4 != 0 {
		goto fJ
	}
fK:
	BD = *(*int32)(unsafe.Add(a, uint32(e)+108))
	m.StepsLeft = b - 1
	pA = Fn3154(m, BD+280, h9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = pA
	a5 = base.B2i32(pA != 0)
g:
	m.G0 = bF - -64
	if a5 == 0 {
		ch = J
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = nC
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = nC
	m.StepsLeft = b - 1
	BE = Fn2900(m, l0, k+16, dr, I, i)
	a = m.M
	b = m.StepsLeft
	if BE == 0 {
		ch = J
		goto W
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a3)))
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+164)))
	if BF != 1 {
		dL = cg
		goto X
	}
	pB = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(pB)+4)))
	if BG&4 == 0 {
		dL = cg
		goto X
	}
	BH = int32(*(*uint16)(unsafe.Add(a, uint32(pB)+68)))
	if BH&7 != 1 {
		dL = cg
		goto X
	}
	BI = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+164)) = uint8(BI)
	BJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	dL = BJ
X:
	BK = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+64))
	pC = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	BM = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if pC == BM {
		goto fL
	}
	pD = pC
fM:
	BP = *(*int32)(unsafe.Add(a, uint32(aD)+120))
	*(*int32)(unsafe.Add(a, uint32(BP+pD<<2))) = BL
	BQ = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	*(*int32)(unsafe.Add(a, uint32(aD)+124)) = BQ + 1
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	BR = *(*int32)(unsafe.Add(a, uint32(a3)))
	pE = *(*int32)(unsafe.Add(a, uint32(BR)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	if pF&4096 != 0 {
		goto fN
	}
	pG = pF
fO:
	if pG&2048 != 0 {
		goto fP
	}
fQ:
	ch = I
W:
	pH = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if pH != k+216 {
		goto fR
	}
fS:
	pI = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if pI != 0 {
		goto fT
	}
fU:
	pJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if pJ != 0 {
		goto fV
	}
fW:
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if B1 != 0 {
		goto fX
	}
fY:
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if Ca != 0 {
		goto fZ
	}
f0:
	Cj = *(*int32)(unsafe.Add(a, uint32(e)))
	Ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Ck
	if ch != 0 {
		a6 = ch
		goto ba
	}
	Y = 0
	goto c
e8:
	m.StepsLeft = b - 1
	Ao = Fn2612(m, dE, 28)
	a = m.M
	b = m.StepsLeft
	hV = Ao
	goto e9
fi:
	cf = 7
	goto fj
ba:
	Cl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VV = *(*int64)(unsafe.Add(a, uint32(oU+Cl<<5)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Cm = *(*int32)(unsafe.Add(a, uint32(dT)+32))
	if uint32(Cm) <= 23 {
		goto f1
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU == 0 {
		goto bb
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	ic = (0-ib)&7 + ib
	id = ic + 24
	Co = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if base.B2i32(uint32(Co) < uint32(id))|base.B2i32(uint32(id) < uint32(ib)) != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = id
	if ic != 0 {
		aE = ic
		goto bc
	}
bb:
	m.StepsLeft = b - 1
	Cp = Fn2611(m, dT, 24)
	a = m.M
	b = m.StepsLeft
	ie = Cp
f2:
	if ie != 0 {
		aE = ie
		goto bc
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Cr = 1
	*(*uint8)(unsafe.Add(a, uint32(Cq)+73)) = uint8(Cr)
	Y = 0
	goto c
fk:
	oX = 0
	m.StepsLeft = b - 1
	Az = Fn2840(m, l0, I, oX)
	a = m.M
	b = m.StepsLeft
	if Az == oX {
		Y = ai
		goto c
	}
	a6 = I
	goto ba
fl:
	oY = 51
	goto fm
fn:
	AC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+33)))
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+33)))
	o0 = AC&-2 | AD&1
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(o0)
	AE = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+33)))
	o1 = o0&-3 | AE&2
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(o1)
	AF = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+33)))
	o2 = o1&-5 | AF&4
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(o2)
	AG = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+33)))
	o3 = o2&-9 | AG&8
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(o3)
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+32)))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(AH)
	bC = o3
	goto A
fo:
	o5 = dG + 16
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(o5)))
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+8)))
	if AI != 14 {
		o5 = hX + 4
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(hX)+12)) = i
	AJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+68)))
	o6 = AJ
	goto fp
fq:
	o9 = o7
	goto fr
fs:
	pa = o7
	goto ft
fu:
	AL = 3
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(AL)
	pc = pb | 5
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(pc)
	AM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = AM | 524288
	bC = pc
	goto A
fv:
	bC = dH
	goto A
fw:
	dI = bC | 16
	goto fz
fy:
	h0 = 16
	goto a8
fA:
	AU = dI | 32
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(AU)
	goto fD
fC:
	h3 = 32
	goto a9
fE:
	AZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pj = *(*int32)(unsafe.Add(a, uint32(l0+AZ<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = pj
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = pj
	goto fF
f4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(h4)+68)))
	if A6&6656 != 512 {
		goto bd
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(h4)+60))
	if A7 == 0 {
		goto bd
	}
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if A8 != 0 {
		goto f5
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h5 + 20
	A9 = *(*int32)(unsafe.Add(a, uint32(h5)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A9
	*(*int32)(unsafe.Add(a, uint32(h5)+20)) = k + 108
	Ba = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = h6
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Ba
	Bb = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = h6
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Bb
	pl = *(*int32)(unsafe.Add(a, uint32(bE)+444))
	pm = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+444)) = pl + pm
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(pm)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = h6
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = pl
bd:
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if Bc != 0 {
		goto f4
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = h7 + 20
	Bd = *(*int32)(unsafe.Add(a, uint32(h7)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Bd
	*(*int32)(unsafe.Add(a, uint32(h7)+20)) = k + 144
	Be = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = h8
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = h8
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = Bf
	pn = *(*int32)(unsafe.Add(a, uint32(bE)+444))
	po = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+444)) = pn + po
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(po)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = h8
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = pn
	goto fH
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	Bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Bh, 133, bF)
	a = m.M
	b = m.StepsLeft
	a5 = 0
	goto g
fJ:
	Bj = int32(*(*uint16)(unsafe.Add(a, uint32(dK)+68)))
	if Bj&6656 != 512 {
		goto be
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(dK)+60))
	if Bk == 0 {
		goto be
	}
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if Bl == 0 {
		goto B
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if Bm == -1 {
		goto f6
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	pp = Fn2640(m, Bo, h9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = pp
	if pp == 0 {
		goto f7
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if Bp == 0 {
		goto B
	}
	pq = 0
	pr = dJ + -28
	ps = k + 108
	pt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Bq = *(*int32)(unsafe.Add(a, uint32(pt)+60))
	Br = int32(*(*uint16)(unsafe.Add(a, uint32(pt)+68)))
	if Br&6144 != 0 {
		goto f8
	}
	pu = Bq
f9:
	m.StepsLeft = b - 1
	Fn2725(m, pr, ps, pu)
	a = m.M
	b = m.StepsLeft
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if Bs == 0 {
		goto B
	}
	pv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Bt = *(*int32)(unsafe.Add(a, uint32(pv)+60))
	Bu = int32(*(*uint16)(unsafe.Add(a, uint32(pv)+68)))
	if Bu&6144 != 0 {
		goto ga
	}
	pw = Bt
gb:
	px = 0
	m.StepsLeft = b - 1
	Bv = Fn2726(m, ps, e, pr, pw, 5, -1, px)
	a = m.M
	b = m.StepsLeft
	if Bv == px {
		a5 = pq
		goto g
	}
be:
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if Bw == 0 {
		goto B
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if Bx == -1 {
		goto gc
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(e)+68))
	BA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	m.StepsLeft = b - 1
	py = Fn2640(m, Bz, BB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = py
	ia = 0
	if py == ia {
		a5 = ia
		goto g
	}
	BC = *(*int32)(unsafe.Add(a, uint32(e)+100))
	m.StepsLeft = b - 1
	pz = Fn3154(m, BC+280, h9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = pz
	if pz == 0 {
		a5 = ia
		goto g
	}
	goto fK
f6:
	Bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Bn, 133, dJ+-48)
	a = m.M
	b = m.StepsLeft
	a5 = 0
	goto g
f7:
	a5 = 0
	goto g
f8:
	pu = pq
	goto f9
ga:
	pw = 0
	goto gb
gc:
	By = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, By, 133, dJ+-32)
	a = m.M
	b = m.StepsLeft
	a5 = 0
	goto g
fL:
	m.StepsLeft = b - 1
	BN = Fn11120(m, aD+116, 8)
	a = m.M
	b = m.StepsLeft
	if BN == 0 {
		ch = J
		goto W
	}
	BO = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	pD = BO
	goto fM
fN:
	BS = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = BS | 4096
	BT = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	pG = BT
	goto fO
fP:
	BU = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = BU | 2048
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn1062(m, pH)
	a = m.M
	b = m.StepsLeft
	goto fS
fT:
	dN = *(*int32)(unsafe.Add(a, uint32(e)+108))
	BV = *(*int32)(unsafe.Add(a, uint32(dN)+420))
	BW = *(*int32)(unsafe.Add(a, uint32(dN)+424))
	*(*int32)(unsafe.Add(a, uint32(BV+BW<<2))) = pI
	BX = *(*int32)(unsafe.Add(a, uint32(dN)+424))
	*(*int32)(unsafe.Add(a, uint32(dN)+424)) = BX + 1
	goto fU
fV:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+100))
	BY = *(*int32)(unsafe.Add(a, uint32(dO)+420))
	BZ = *(*int32)(unsafe.Add(a, uint32(dO)+424))
	*(*int32)(unsafe.Add(a, uint32(BY+BZ<<2))) = pJ
	B0 = *(*int32)(unsafe.Add(a, uint32(dO)+424))
	*(*int32)(unsafe.Add(a, uint32(dO)+424)) = B0 + 1
	goto fW
fX:
	pK = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if pK != 0 {
		goto gd
	}
ge:
	pL = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if pL != 0 {
		goto gf
	}
gg:
	B8 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	B9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(B8))) = B9
	goto fY
gd:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+76))
	B2 = *(*int32)(unsafe.Add(a, uint32(dP)+700))
	B3 = *(*int32)(unsafe.Add(a, uint32(dP)+704))
	*(*int32)(unsafe.Add(a, uint32(B2+B3<<2))) = pK
	B4 = *(*int32)(unsafe.Add(a, uint32(dP)+704))
	*(*int32)(unsafe.Add(a, uint32(dP)+704)) = B4 + 1
	goto ge
gf:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	B5 = *(*int32)(unsafe.Add(a, uint32(dQ)+140))
	B6 = *(*int32)(unsafe.Add(a, uint32(dQ)+144))
	*(*int32)(unsafe.Add(a, uint32(B5+B6<<2))) = pL
	B7 = *(*int32)(unsafe.Add(a, uint32(dQ)+144))
	*(*int32)(unsafe.Add(a, uint32(dQ)+144)) = B7 + 1
	goto gg
fZ:
	pM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if pM != 0 {
		goto gh
	}
gi:
	pN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if pN != 0 {
		goto gj
	}
gk:
	Ch = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Ci = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(Ch))) = Ci
	goto f0
gh:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Cb = *(*int32)(unsafe.Add(a, uint32(dR)+700))
	Cc = *(*int32)(unsafe.Add(a, uint32(dR)+704))
	*(*int32)(unsafe.Add(a, uint32(Cb+Cc<<2))) = pM
	Cd = *(*int32)(unsafe.Add(a, uint32(dR)+704))
	*(*int32)(unsafe.Add(a, uint32(dR)+704)) = Cd + 1
	goto gi
gj:
	dS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Ce = *(*int32)(unsafe.Add(a, uint32(dS)+140))
	Cf = *(*int32)(unsafe.Add(a, uint32(dS)+144))
	*(*int32)(unsafe.Add(a, uint32(Ce+Cf<<2))) = pN
	Cg = *(*int32)(unsafe.Add(a, uint32(dS)+144))
	*(*int32)(unsafe.Add(a, uint32(dS)+144)) = Cg + 1
	goto gk
bc:
	Cs = 1031
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(Cs)
	Ct = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+20)) = uint8(Ct)
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = 2305843262616764416
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = VV
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	Cv = Cu & 248
	*(*uint8)(unsafe.Add(a, uint32(aE)+2)) = uint8(Cv)
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if pO != 1099 {
		goto gl
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if Cy != 0 {
		goto Y
	}
bf:
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+2)))
	CA = Cz | 2
	*(*uint8)(unsafe.Add(a, uint32(a6)+2)) = uint8(CA)
Y:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	CB = *(*int32)(unsafe.Add(a, uint32(dV)+32))
	if uint32(CB) <= 35 {
		goto gm
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW == 0 {
		goto bg
	}
	ig = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ih = (0-ig)&7 + ig
	ii = ih + 36
	CD = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	if base.B2i32(uint32(CD) < uint32(ii))|base.B2i32(uint32(ii) < uint32(ig)) != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = ii
	if ih != 0 {
		Q = ih
		goto bh
	}
bg:
	m.StepsLeft = b - 1
	CE = Fn2611(m, dV, 36)
	a = m.M
	b = m.StepsLeft
	ij = CE
gn:
	if ij != 0 {
		Q = ij
		goto bh
	}
	CF = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	CG = 1
	*(*uint8)(unsafe.Add(a, uint32(CF)+73)) = uint8(CG)
	Y = 0
	goto c
f1:
	m.StepsLeft = b - 1
	Cn = Fn2612(m, dT, 24)
	a = m.M
	b = m.StepsLeft
	ie = Cn
	goto f2
gl:
	if pO != 1047 {
		goto Y
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(pP)+69)))
	if Cw&24 != 0 {
		goto bf
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(pP)+60))
	if Cx == 0 {
		goto bf
	}
	goto Y
bh:
	VW = int64(*(*uint32)(unsafe.Add(a, uint32(aE)+4)))
	VX = int64(*(*uint32)(unsafe.Add(a, uint32(a6)+8)))
	CH = 1100
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(CH)
	*(*int64)(unsafe.Add(a, uint32(Q)+28)) = 0
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+24)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bG
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	CJ = CI & 248
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(CJ)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = VW | VX<<32
	pQ = k + 40
	CK = 2
	CL = m.G0
	ci = CL - 16
	m.G0 = ci
	m.StepsLeft = b - 1
	CM = Fn2617(m, l0, pQ)
	a = m.M
	b = m.StepsLeft
	if CM == bG {
		bj = bG
		goto Z
	}
	m.StepsLeft = b - 1
	Fn2678(m, ci+8, l0, pQ)
	a = m.M
	b = m.StepsLeft
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+12)))
	if CN == 0 {
		bj = bG
		goto Z
	}
	CO = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	CP = *(*int32)(unsafe.Add(a, uint32(dX)+32))
	if uint32(CP) <= 27 {
		goto gp
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	if dY == 0 {
		goto bi
	}
	ik = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	il = (0-ik)&7 + ik
	im = il + 28
	CR = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	if base.B2i32(uint32(CR) < uint32(im))|base.B2i32(uint32(im) < uint32(ik)) != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = im
	if il != 0 {
		aj = il
		goto bj
	}
bi:
	m.StepsLeft = b - 1
	CS = Fn2611(m, dX, 28)
	a = m.M
	b = m.StepsLeft
	in = CS
gq:
	if in != 0 {
		aj = in
		goto bj
	}
	CT = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	CU = 1
	*(*uint8)(unsafe.Add(a, uint32(CT)+73)) = uint8(CU)
	bj = 0
Z:
	m.G0 = ci + 16
	if bj == 0 {
		Y = bG
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+216)))
	CY = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = CY
	CZ = *(*int32)(unsafe.Add(a, uint32(cj)+20))
	*(*int32)(unsafe.Add(a, uint32(CZ))) = bj
	*(*int32)(unsafe.Add(a, uint32(cj)+20)) = bj + 12
	pR = 1
	C0 = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	*(*int32)(unsafe.Add(a, uint32(cj)+24)) = C0 + pR
	Y = pR
	goto c
gm:
	m.StepsLeft = b - 1
	CC = Fn2612(m, dV, 36)
	a = m.M
	b = m.StepsLeft
	ij = CC
	goto gn
bj:
	CV = 1077
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(CV)
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	CX = CW & 248
	*(*uint8)(unsafe.Add(a, uint32(aj)+2)) = uint8(CX)
	VY = *(*int64)(unsafe.Add(a, uint32(Q)+4))
	*(*uint8)(unsafe.Add(a, uint32(aj)+24)) = uint8(CK)
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = CO
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = VY
	bj = aj
	goto Z
gp:
	m.StepsLeft = b - 1
	CQ = Fn2612(m, dX, 28)
	a = m.M
	b = m.StepsLeft
	in = CQ
	goto gq
fa:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+56))
	C1 = *(*int32)(unsafe.Add(a, uint32(dZ)+700))
	C2 = *(*int32)(unsafe.Add(a, uint32(dZ)+704))
	*(*int32)(unsafe.Add(a, uint32(C1+C2<<2))) = pS
	C3 = *(*int32)(unsafe.Add(a, uint32(dZ)+704))
	*(*int32)(unsafe.Add(a, uint32(dZ)+704)) = C3 + 1
	goto fb
fc:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	C4 = *(*int32)(unsafe.Add(a, uint32(d0)+140))
	C5 = *(*int32)(unsafe.Add(a, uint32(d0)+144))
	*(*int32)(unsafe.Add(a, uint32(C4+C5<<2))) = pT
	C6 = *(*int32)(unsafe.Add(a, uint32(d0)+144))
	*(*int32)(unsafe.Add(a, uint32(d0)+144)) = C6 + 1
	goto fd
eW:
	io = *(*int32)(unsafe.Add(a, uint32(p)+64))
	pW = *(*int32)(unsafe.Add(a, uint32(p)+36))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+100))
	if uint32(pX) <= uint32(io) {
		goto e5
	}
	Db = *(*int32)(unsafe.Add(a, uint32(pW)+96))
	ip = Db + io*36
	VZ = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(ip)+20)) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(ip)+12)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(ip)+4)) = V1
	goto eX
aY:
	Du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Dv = 1
	*(*uint8)(unsafe.Add(a, uint32(Du)+73)) = uint8(Dv)
	bk = 0
	goto m
eZ:
	p3 = p2 << 4
	if p3 != 0 {
		goto gr
	}
gs:
	p4 = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	if p4 != 0 {
		goto gt
	}
	p5 = 0
gu:
	iu = p5
	nD = base.I64_extend_i32_u(p4) | base.I64_extend_i32_u(bH)<<32
	goto a1
z:
	iu = p1
	nD = 34359738368
	goto a1
eY:
	m.StepsLeft = b - 1
	Dh = Fn2612(m, d2, d1)
	a = m.M
	b = m.StepsLeft
	bH = Dh
	goto a0
gr:
	Dk = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	base.MemoryCopy(m, bH, Dk, p3)
	goto gs
gt:
	p5 = 2
	goto gu
e0:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p6 | 2228224
	bk = ck
	goto m
e4:
	c5 = 0
	c6 = dA
	di = nB
	goto p
eO:
	DE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(dz+(DE+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+607)) = uint8(qj)
	qn = qj
	iy = qi
	goto eP
eQ:
	qq = c + 264
	DJ = m.G0
	d = DJ - 176
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	DK = *(*int32)(unsafe.Add(a, uint32(l0)))
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+4))
	m.StepsLeft = b - 1
	DM = m.T0[DL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(DM)+20)))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	qs = int32(uint32(qr)>>1) & 3
	if qs == 2 {
		goto bk
	}
	DO = qr | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(DO)
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if iz == 0 {
		goto bk
	}
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+916)))
	DQ = DP | 6
	*(*uint8)(unsafe.Add(a, uint32(iz)+916)) = uint8(DQ)
bk:
	bl = l0 + 628
	DR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V2 = *(*int64)(unsafe.Add(a, uint32(bl+DR<<5)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	DS = *(*int32)(unsafe.Add(a, uint32(d8)+32))
	if uint32(DS) <= 27 {
		goto gv
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if d9 == 0 {
		goto bl
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	iB = (0-iA)&7 + iA
	iC = iB + 28
	DU = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if base.B2i32(uint32(DU) < uint32(iC))|base.B2i32(uint32(iC) < uint32(iA)) != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = iC
	if iB != 0 {
		F = iB
		goto bm
	}
bl:
	m.StepsLeft = b - 1
	DV = Fn2611(m, d8, 28)
	a = m.M
	b = m.StepsLeft
	iD = DV
gw:
	if iD != 0 {
		F = iD
		goto bm
	}
	DW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	DX = 1
	*(*uint8)(unsafe.Add(a, uint32(DW)+73)) = uint8(DX)
	cr = 0
bn:
	rE = qs << 1
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	Gw = rE | Gv&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(Gw)
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if i9 != 0 {
		goto gx
	}
gy:
	m.G0 = d + 176
	if cr == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(et)+32))
	if uint32(GB) <= 19 {
		goto gz
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto bo
	}
	ja = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	jb = (0-ja)&7 + ja
	jc = jb + 20
	GD = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if base.B2i32(uint32(GD) < uint32(jc))|base.B2i32(uint32(jc) < uint32(ja)) != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = jc
	if jb != 0 {
		ba = jb
		goto bp
	}
bo:
	m.StepsLeft = b - 1
	GE = Fn2611(m, et, 20)
	a = m.M
	b = m.StepsLeft
	jd = GE
gA:
	if jd != 0 {
		ba = jd
		goto bp
	}
	GF = *(*int32)(unsafe.Add(a, uint32(aC)))
	GG = 1
	*(*uint8)(unsafe.Add(a, uint32(GF)+73)) = uint8(GG)
	cs = 0
gB:
	if cs == 0 {
		goto b
	}
	GK = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = GK
	GL = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(GL))) = cs
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cs + 12
	GM = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = GM + 1
	goto y
gC:
	Gz = m.G0
	es = Gz - 16
	m.G0 = es
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = qL
	*(*int32)(unsafe.Add(a, uint32(es))) = bJ
	m.StepsLeft = b - 1
	GA = Fn10873(m, 8584077, es)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = GA
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	DY = 1047
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(DY)
	DZ = 5
	*(*uint8)(unsafe.Add(a, uint32(F)+24)) = uint8(DZ)
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = iE
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = V2
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	D1 = D0 & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(D1)
	if DN != 0 {
		goto gD
	}
	qt = 34
gE:
	D2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D3 = *(*int32)(unsafe.Add(a, uint32(bl+D2<<5)))
	iF = 0
	m.StepsLeft = b - 1
	j = Fn2631(m, l0, F, iE, qt, D3, 1, iF, iF)
	a = m.M
	b = m.StepsLeft
	if j == iF {
		cr = iE
		goto bn
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	D5 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D4&-513 | D5&512
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+68)))
	if qu&7 == 1 {
		goto gF
	}
	Ec = int32(*(*uint16)(unsafe.Add(a, uint32(j)+33)))
	qz = 2
	qA = qu & 6
	if qA == 4 {
		goto gG
	}
	qB = 0
gH:
	if qA == 2 {
		goto gI
	}
	qC = qB
gJ:
	iH = Ec&-4 | qC | 1
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(iH)
	Ed = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(Ed)
	Ee = iH & 65527
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(Ee)
	Ef = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Ef | 1048576
	qD = iH & 65523
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qD)
	Eg = int32(*(*uint16)(unsafe.Add(a, uint32(j)+88)))
	Eh = Eg & 65407
	*(*uint16)(unsafe.Add(a, uint32(j)+88)) = uint16(Eh)
	iI = qD
gK:
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+33)))
	if Ei&16 != 0 {
		goto gL
	}
	iJ = 0
	qE = *(*int32)(unsafe.Add(a, uint32(iG+16)))
	if qE == iJ {
		iL = iJ
		goto bq
	}
	iK = qE
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(iK+8))))
	if Ej == 4 {
		goto gN
	}
	qF = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	if qF != 0 {
		iK = qF
		goto gM
	}
	iL = iJ
bq:
	ea = iL | iI&-17
gO:
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(ea)
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+33)))
	if Ek&32 != 0 {
		goto gP
	}
	iM = 0
	qG = *(*int32)(unsafe.Add(a, uint32(iG+16)))
	if qG == iM {
		iO = iM
		goto br
	}
	iN = qG
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(iN+8))))
	if Em == 14 {
		goto gR
	}
	qH = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	if qH != 0 {
		iN = qH
		goto gQ
	}
	iO = iM
br:
	En = iO | ea&65503
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(En)
gS:
	bI = l0 + 88
	Eo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aF = *(*int32)(unsafe.Add(a, uint32(bl+Eo<<5)))
	bm = *(*int32)(unsafe.Add(a, uint32(bI)+532))
	Z = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if uint32(bm) < uint32(Z) {
		goto gT
	}
	m.StepsLeft = b - 1
	Fn10874(m, bm, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	m.StepsLeft = b - 1
	DT = Fn2612(m, d8, 28)
	a = m.M
	b = m.StepsLeft
	iD = DT
	goto gw
gD:
	qt = 50
	goto gE
gF:
	D6 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+33)))
	D7 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+33)))
	qv = D6&-2 | D7&1
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qv)
	D8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+33)))
	qw = qv&-3 | D8&2
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qw)
	D9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+33)))
	qx = qw&-5 | D9&4
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qx)
	Ea = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+33)))
	qy = qx&-9 | Ea&8
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qy)
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+32)))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(Eb)
	iI = qy
	goto gK
gG:
	qB = qz
	goto gH
gI:
	qC = qz
	goto gJ
gL:
	ea = iI | 16
	goto gO
gN:
	iL = 16
	goto bq
gP:
	El = ea | 32
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(El)
	goto gS
gR:
	iO = 32
	goto br
bs:
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(qL) <= uint32(bJ) {
		goto gC
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	iU = l0 + 948
	ak = l0 + 16
	Ev = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev+bJ<<2)))
	iV = aF - Ew
	if bJ != 0 {
		goto gU
	}
	qP = 1073741823
	if uint32(iV-qP) < 3221225472 {
		iW = qP
		goto bt
	}
	qQ = 1073741823
	Ex = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+52))
	qR = Ey + iV
	if uint32(qQ) <= uint32(qR) {
		goto gV
	}
	qS = qR
gW:
	iW = qS
bt:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = iW
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Eu + bJ
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	Ez = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Ez
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aa
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iU
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aa)
	EA = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = EA
	EB = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = EB
	EC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = EC
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = d + 132
	qT = *(*int32)(unsafe.Add(a, uint32(bL)+440))
	*(*int32)(unsafe.Add(a, uint32(bL)+440)) = qT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aa
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = qT
	iX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+4)))
	if ED&4 != 0 {
		goto gX
	}
gY:
	eg = m.G0
	bM = eg + -64
	m.G0 = bM
	EO = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if EO == -1 {
		goto gZ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(eh)))
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+4)))
	if EQ&4 != 0 {
		goto g0
	}
g1:
	Fb = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	q9 = Fn3154(m, Fb+280, i2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = q9
	a8 = base.B2i32(q9 != 0)
h:
	m.G0 = bM - -64
	if a8 == 0 {
		bn = aa
		goto n
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+92)))
	if Fc == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i4)+96)) = i4 + 60
	Fd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V3 = int64(*(*uint32)(unsafe.Add(a, uint32(bl+Fd<<5))))
	ra = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if ra != 0 {
		goto g2
	}
	rd = d + 175
	re = 0
	m.StepsLeft = b - 1
	Ff = Fn3351(m, iU, rd, re)
	a = m.M
	b = m.StepsLeft
	if Ff == re {
		goto bu
	}
	rf = rd
g3:
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(rf))))
	if Fg == 13 {
		goto bu
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	rg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Fh + rg
	Fi = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Fi - rg) & 3
bu:
	Fj = *(*int32)(unsafe.Add(a, uint32(qq)+8))
	rh = 1
	*(*int32)(unsafe.Add(a, uint32(qq)+8)) = Fj + rh
	a9 = 0
	m.StepsLeft = b - 1
	co = Fn2885(m, l0, a9, rh, 5, a9)
	a = m.M
	b = m.StepsLeft
	if co == a9 {
		bn = a9
		goto n
	}
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if Fk&1 != 0 {
		goto g4
	}
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ri != 0 {
		goto g5
	}
	rl = d + 175
	m.StepsLeft = b - 1
	Fm = Fn3351(m, iU, rl, 1)
	a = m.M
	b = m.StepsLeft
	if Fm == 0 {
		goto bv
	}
	rm = rl
g6:
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(rm))))
	if Fn == 14 {
		goto bv
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	rn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Fo + rn
	Fp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Fp - rn) & 3
bv:
	Fq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x5 = *(*int64)(unsafe.Add(a, uint32(bl+Fq<<5)))
	V4 = int64(uint64(x5) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(V4)
	Fr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+4))
	if Fs == 0 {
		goto g7
	}
g8:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Fu = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	if uint32(Fu) <= 31 {
		goto g9
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ej == 0 {
		goto bw
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	i6 = (0-i5)&7 + i5
	i7 = i6 + 32
	Fw = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if base.B2i32(uint32(Fw) < uint32(i7))|base.B2i32(uint32(i7) < uint32(i5)) != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = i7
	if i6 != 0 {
		al = i6
		goto bx
	}
bw:
	m.StepsLeft = b - 1
	Fx = Fn2611(m, ei, 32)
	a = m.M
	b = m.StepsLeft
	i8 = Fx
ha:
	if i8 != 0 {
		al = i8
		goto bx
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Fz = 1
	*(*uint8)(unsafe.Add(a, uint32(Fy)+73)) = uint8(Fz)
	bn = a9
n:
	rx = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if rx != d+132 {
		goto hb
	}
hc:
	ry = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ry != 0 {
		goto hd
	}
he:
	rz = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if rz != 0 {
		goto hf
	}
hg:
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if Gb != 0 {
		goto hh
	}
hi:
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if Gk != 0 {
		goto hj
	}
hk:
	Gt = *(*int32)(unsafe.Add(a, uint32(d)))
	Gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(Gt))) = Gu
	cr = bn
	goto bn
hl:
	m.StepsLeft = b - 1
	Fn10874(m, ee, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	m.StepsLeft = b - 1
	Fn10874(m, eb, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hn:
	m.StepsLeft = b - 1
	Fn10874(m, cn, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	m.StepsLeft = b - 1
	Fn10874(m, cm, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	cl = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	Ep = *(*int32)(unsafe.Add(a, uint32(cl+bm<<2)))
	if uint32(Ep) <= uint32(aF) {
		goto hp
	}
	ec = 0
hq:
	qI = Z - 2
	if uint32(qI) <= uint32(ec) {
		goto hr
	}
	ed = ec
	iP = qI
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qJ = 1
	qK = int32(uint32(iP-ed)>>(uint(qJ)%32)) + ed
	ee = qK + qJ
	if uint32(Z) <= uint32(ee) {
		goto hl
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cl+ee<<2)))
	Et = base.B2i32(uint32(aF) < uint32(iQ))
	if uint32(aF) < uint32(iQ) {
		goto ht
	}
	iR = iP
hu:
	if uint32(aF) < uint32(iQ) {
		goto hv
	}
	ef = ee
hw:
	if uint32(ef) < uint32(iR) {
		ed = ef
		iP = iR
		goto hs
	}
	iS = ef
hx:
	*(*int32)(unsafe.Add(a, uint32(bI)+532)) = iS
	iT = iS
by:
	bJ = iT
	goto bs
hp:
	cm = bm + 1
	if uint32(Z) <= uint32(cm) {
		goto ho
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(cl+cm<<2)))
	if uint32(aF) < uint32(Eq) {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+532)) = cm
	cn = bm + 2
	if uint32(Z) <= uint32(cn) {
		goto hn
	}
	Er = *(*int32)(unsafe.Add(a, uint32(cl+cn<<2)))
	if uint32(aF) < uint32(Er) {
		iT = cm
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+532)) = cn
	eb = bm + 3
	if uint32(Z) <= uint32(eb) {
		goto hm
	}
	Es = *(*int32)(unsafe.Add(a, uint32(cl+eb<<2)))
	if uint32(aF) < uint32(Es) {
		iT = cn
		goto by
	}
	ec = eb
	goto hq
hy:
	bJ = bm
	goto bs
hr:
	iS = ec
	goto hx
ht:
	iR = qK
	goto hu
hv:
	ef = ed
	goto hw
gU:
	qM = 1073741823
	qN = iV + 1
	if uint32(qM) <= uint32(qN) {
		goto hz
	}
	qO = qN
hA:
	iW = qO
	goto bt
hz:
	qO = qM
	goto hA
gV:
	qS = qQ
	goto gW
hB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
hC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	EE = int32(*(*uint16)(unsafe.Add(a, uint32(iX)+68)))
	if EE&6656 != 512 {
		goto bz
	}
	EF = *(*int32)(unsafe.Add(a, uint32(iX)+60))
	if EF == 0 {
		goto bz
	}
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if EG != 0 {
		goto hC
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = iY + 20
	EH = *(*int32)(unsafe.Add(a, uint32(iY)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = EH
	*(*int32)(unsafe.Add(a, uint32(iY)+20)) = d + 24
	EI = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = iZ
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = EI
	EJ = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iZ
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = EJ
	qU = *(*int32)(unsafe.Add(a, uint32(bL)+444))
	qV = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+444)) = qU + qV
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(qV)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iZ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = qU
bz:
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if EK != 0 {
		goto hB
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = i0 + 20
	EL = *(*int32)(unsafe.Add(a, uint32(i0)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = EL
	*(*int32)(unsafe.Add(a, uint32(i0)+20)) = d + 60
	EM = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = i1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = EM
	EN = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = i1
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = EN
	qW = *(*int32)(unsafe.Add(a, uint32(bL)+444))
	qX = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+444)) = qW + qX
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(qX)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = i1
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = qW
	goto gY
C:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gZ:
	EP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, EP, 133, bM)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	goto h
g0:
	ER = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+68)))
	if ER&6656 != 512 {
		goto bA
	}
	ES = *(*int32)(unsafe.Add(a, uint32(eh)+60))
	if ES == 0 {
		goto bA
	}
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if ET == 0 {
		goto C
	}
	EU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if EU == -1 {
		goto hD
	}
	EW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	qY = Fn2640(m, EW, i2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = qY
	if qY == 0 {
		goto hE
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if EX == 0 {
		goto C
	}
	qZ = 0
	q0 = eg + -28
	q1 = d + 24
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	EY = *(*int32)(unsafe.Add(a, uint32(q2)+60))
	EZ = int32(*(*uint16)(unsafe.Add(a, uint32(q2)+68)))
	if EZ&6144 != 0 {
		goto hF
	}
	q3 = EY
hG:
	m.StepsLeft = b - 1
	Fn2725(m, q0, q1, q3)
	a = m.M
	b = m.StepsLeft
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if E0 == 0 {
		goto C
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E1 = *(*int32)(unsafe.Add(a, uint32(q4)+60))
	E2 = int32(*(*uint16)(unsafe.Add(a, uint32(q4)+68)))
	if E2&6144 != 0 {
		goto hH
	}
	q5 = E1
hI:
	q6 = 0
	m.StepsLeft = b - 1
	E3 = Fn2726(m, q1, d, q0, q5, 5, -1, q6)
	a = m.M
	b = m.StepsLeft
	if E3 == q6 {
		a8 = qZ
		goto h
	}
bA:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if E4 == 0 {
		goto C
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if E5 == -1 {
		goto hJ
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	E8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	m.StepsLeft = b - 1
	q7 = Fn2640(m, E7, E9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = q7
	i3 = 0
	if q7 == i3 {
		a8 = i3
		goto h
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	q8 = Fn3154(m, Fa+280, i2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = q8
	if q8 == 0 {
		a8 = i3
		goto h
	}
	goto g1
hD:
	EV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, EV, 133, eg+-48)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	goto h
hE:
	a8 = 0
	goto h
hF:
	q3 = qZ
	goto hG
hH:
	q5 = 0
	goto hI
hJ:
	E6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bM)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, E6, 133, eg+-32)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	goto h
g2:
	rb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ra - rb
	Fe = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rc = (Fe + rb) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rc
	rf = l0 + rc<<5 + 624
	goto g3
g4:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 304, 0, 1)
	a = m.M
	b = m.StepsLeft
	bn = a9
	goto n
g5:
	rj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ri - rj
	Fl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rk = (Fl + rj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rk
	rm = l0 + rk<<5 + 624
	goto g6
g7:
	Ft = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ro = *(*int32)(unsafe.Add(a, uint32(l0+Ft<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ro
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ro
	goto g8
bx:
	FA = 1096
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(FA)
	x6 = 0
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = x6
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = x6
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = al + 16
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	FC = FB & 248
	*(*uint8)(unsafe.Add(a, uint32(al)+2)) = uint8(FC)
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = x5&-4294967296 | V3
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = al
	FD = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+72)) = uint16(FD)
	FE = *(*int32)(unsafe.Add(a, uint32(ak)))
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(FE)+164)))
	if FF == 1 {
		goto hK
	}
hL:
	FJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rp = 5
	V5 = *(*int64)(unsafe.Add(a, uint32(bl+FJ<<(uint(rp)%32))))
	*(*uint32)(unsafe.Add(a, uint32(co)+8)) = uint32(V5)
	FK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V6 = int64(*(*uint32)(unsafe.Add(a, uint32(bl+FK<<(uint(rp)%32))+4)))
	*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(V6)
	cp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	FL = *(*int32)(unsafe.Add(a, uint32(co)+8))
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = FL
	FM = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	*(*int32)(unsafe.Add(a, uint32(FM))) = co
	*(*int32)(unsafe.Add(a, uint32(cp)+20)) = co + 12
	FN = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	*(*int32)(unsafe.Add(a, uint32(cp)+24)) = FN + 1
	rq = 0
	m.StepsLeft = b - 1
	FO = Fn2722(m, l0, rq)
	a = m.M
	b = m.StepsLeft
	if FO == rq {
		bn = a9
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+164)))
	if FP != 1 {
		ek = cq
		goto aa
	}
	rr = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(rr)+4)))
	if FQ&4 == 0 {
		ek = cq
		goto aa
	}
	FR = int32(*(*uint16)(unsafe.Add(a, uint32(rr)+68)))
	if FR&7 != 1 {
		ek = cq
		goto aa
	}
	FS = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+164)) = uint8(FS)
	FT = *(*int32)(unsafe.Add(a, uint32(ak)))
	ek = FT
aa:
	FU = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+64))
	rs = *(*int32)(unsafe.Add(a, uint32(aG)+124))
	FW = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if rs == FW {
		goto hM
	}
	rt = rs
hN:
	FZ = *(*int32)(unsafe.Add(a, uint32(aG)+120))
	*(*int32)(unsafe.Add(a, uint32(FZ+rt<<2))) = FV
	F0 = *(*int32)(unsafe.Add(a, uint32(aG)+124))
	*(*int32)(unsafe.Add(a, uint32(aG)+124)) = F0 + 1
	el = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	F1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	ru = *(*int32)(unsafe.Add(a, uint32(F1)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+4))
	if rv&4096 != 0 {
		goto hO
	}
	rw = rv
hP:
	if rw&2048 != 0 {
		goto hQ
	}
hR:
	bn = F
	goto n
g9:
	m.StepsLeft = b - 1
	Fv = Fn2612(m, ei, 32)
	a = m.M
	b = m.StepsLeft
	i8 = Fv
	goto ha
hK:
	FG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = FG | 262144
	FH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+68)))
	FI = FH | 8
	*(*uint16)(unsafe.Add(a, uint32(j)+68)) = uint16(FI)
	goto hL
hM:
	m.StepsLeft = b - 1
	FX = Fn11120(m, aG+116, 8)
	a = m.M
	b = m.StepsLeft
	if FX == 0 {
		bn = a9
		goto n
	}
	FY = *(*int32)(unsafe.Add(a, uint32(aG)+124))
	rt = FY
	goto hN
hO:
	F2 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = F2 | 4096
	F3 = *(*int32)(unsafe.Add(a, uint32(ru)+4))
	rw = F3
	goto hP
hQ:
	F4 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = F4 | 2048
	goto hR
hb:
	m.StepsLeft = b - 1
	Fn1062(m, rx)
	a = m.M
	b = m.StepsLeft
	goto hc
hd:
	em = *(*int32)(unsafe.Add(a, uint32(d)+108))
	F5 = *(*int32)(unsafe.Add(a, uint32(em)+420))
	F6 = *(*int32)(unsafe.Add(a, uint32(em)+424))
	*(*int32)(unsafe.Add(a, uint32(F5+F6<<2))) = ry
	F7 = *(*int32)(unsafe.Add(a, uint32(em)+424))
	*(*int32)(unsafe.Add(a, uint32(em)+424)) = F7 + 1
	goto he
hf:
	en = *(*int32)(unsafe.Add(a, uint32(d)+100))
	F8 = *(*int32)(unsafe.Add(a, uint32(en)+420))
	F9 = *(*int32)(unsafe.Add(a, uint32(en)+424))
	*(*int32)(unsafe.Add(a, uint32(F8+F9<<2))) = rz
	Ga = *(*int32)(unsafe.Add(a, uint32(en)+424))
	*(*int32)(unsafe.Add(a, uint32(en)+424)) = Ga + 1
	goto hg
hh:
	rA = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if rA != 0 {
		goto hS
	}
hT:
	rB = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if rB != 0 {
		goto hU
	}
hV:
	Gi = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Gj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gj
	goto hi
hS:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Gc = *(*int32)(unsafe.Add(a, uint32(eo)+700))
	Gd = *(*int32)(unsafe.Add(a, uint32(eo)+704))
	*(*int32)(unsafe.Add(a, uint32(Gc+Gd<<2))) = rA
	Ge = *(*int32)(unsafe.Add(a, uint32(eo)+704))
	*(*int32)(unsafe.Add(a, uint32(eo)+704)) = Ge + 1
	goto hT
hU:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+68))
	Gf = *(*int32)(unsafe.Add(a, uint32(ep)+140))
	Gg = *(*int32)(unsafe.Add(a, uint32(ep)+144))
	*(*int32)(unsafe.Add(a, uint32(Gf+Gg<<2))) = rB
	Gh = *(*int32)(unsafe.Add(a, uint32(ep)+144))
	*(*int32)(unsafe.Add(a, uint32(ep)+144)) = Gh + 1
	goto hV
hj:
	rC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if rC != 0 {
		goto hW
	}
hX:
	rD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if rD != 0 {
		goto hY
	}
hZ:
	Gr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Gs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = Gs
	goto hk
hW:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Gl = *(*int32)(unsafe.Add(a, uint32(eq)+700))
	Gm = *(*int32)(unsafe.Add(a, uint32(eq)+704))
	*(*int32)(unsafe.Add(a, uint32(Gl+Gm<<2))) = rC
	Gn = *(*int32)(unsafe.Add(a, uint32(eq)+704))
	*(*int32)(unsafe.Add(a, uint32(eq)+704)) = Gn + 1
	goto hX
hY:
	er = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Go = *(*int32)(unsafe.Add(a, uint32(er)+140))
	Gp = *(*int32)(unsafe.Add(a, uint32(er)+144))
	*(*int32)(unsafe.Add(a, uint32(Go+Gp<<2))) = rD
	Gq = *(*int32)(unsafe.Add(a, uint32(er)+144))
	*(*int32)(unsafe.Add(a, uint32(er)+144)) = Gq + 1
	goto hZ
gx:
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+916)))
	Gy = Gx&249 | rE
	*(*uint8)(unsafe.Add(a, uint32(i9)+916)) = uint8(Gy)
	goto gy
bp:
	GH = 1103
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(GH)
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+2)))
	GJ = GI & 248
	*(*uint8)(unsafe.Add(a, uint32(ba)+2)) = uint8(GJ)
	V7 = *(*int64)(unsafe.Add(a, uint32(cr)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba)+4)) = V7
	cs = ba
	goto gB
gz:
	m.StepsLeft = b - 1
	GC = Fn2612(m, et, 20)
	a = m.M
	b = m.StepsLeft
	jd = GC
	goto gA
eh:
	GP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rJ = GP
	goto ei
ej:
	D = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if R&base.B2i32(D == 536871282) != 0 {
		goto aS
	}
	rK = 155
	if D == 536870971 {
		b9 = rK
		goto l
	}
	GT = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if GT == 1032 {
		goto h0
	}
h1:
	if R != 0 {
		goto h2
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = Hc + 1
h3:
	Hd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V9 = int64(*(*uint32)(unsafe.Add(a, uint32(aB+Hd<<5)+4)))
	ya = V9<<32 | x8
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = ya
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ya
	y = c + 264
	ca = float64(0)
	He = m.G0
	v = He - 208
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	rY = l0 + 948
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if rZ != 0 {
		goto h4
	}
	r2 = v + 20
	r3 = 0
	m.StepsLeft = b - 1
	Hg = Fn3351(m, rY, r2, r3)
	a = m.M
	b = m.StepsLeft
	if Hg == r3 {
		goto h5
	}
	r4 = r2
h6:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(r4))))
	if r5 != 110 {
		goto h7
	}
h8:
	Hj = *(*int32)(unsafe.Add(a, uint32(l0)))
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+4))
	m.StepsLeft = b - 1
	Hl = m.T0[Hk].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(Hl)+20)))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Hn = *(*int32)(unsafe.Add(a, uint32(eC)+32))
	if uint32(Hn) <= 27 {
		goto h9
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if eD == 0 {
		goto bB
	}
	jj = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	jk = (0-jj)&7 + jj
	jl = jk + 28
	Hp = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	if base.B2i32(uint32(Hp) < uint32(jl))|base.B2i32(uint32(jl) < uint32(jj)) != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = jl
	if jk != 0 {
		L = jk
		goto bC
	}
bB:
	m.StepsLeft = b - 1
	Hq = Fn2611(m, eC, 28)
	a = m.M
	b = m.StepsLeft
	jm = Hq
ia:
	if jm != 0 {
		L = jm
		goto bC
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Hs = 1
	*(*uint8)(unsafe.Add(a, uint32(Hr)+73)) = uint8(Hs)
	bY = 0
ab:
	m.G0 = v + 208
	if bY == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	NX = Fn2843(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	if NX == 0 {
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	NY = *(*int32)(unsafe.Add(a, uint32(fN)+32))
	if uint32(NY) <= 27 {
		goto ib
	}
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if fO == 0 {
		goto bD
	}
	ls = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	lt = (0-ls)&7 + ls
	lu = lt + 28
	N0 = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if base.B2i32(uint32(N0) < uint32(lu))|base.B2i32(uint32(lu) < uint32(ls)) != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = lu
	if lt != 0 {
		aq = lt
		goto bE
	}
bD:
	m.StepsLeft = b - 1
	N1 = Fn2611(m, fN, 28)
	a = m.M
	b = m.StepsLeft
	lv = N1
ic:
	if lv != 0 {
		aq = lv
		goto bE
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	N3 = 1
	*(*uint8)(unsafe.Add(a, uint32(N2)+73)) = uint8(N3)
	cK = 0
id:
	if cK == 0 {
		goto b
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = N7
	N8 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(N8))) = cK
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cK + 12
	N9 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = N9 + 1
	goto y
h0:
	if D == 536871105 {
		b9 = rK
		goto l
	}
	GU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x9 = *(*int64)(unsafe.Add(a, uint32(aB+GU<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = x9
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = x9
	if R != 0 {
		goto ie
	}
	ev = 1
ig:
	rL = c + 96
	bo = 0
	GV = m.G0
	r = GV - 80
	m.G0 = r
	GW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(GW)+20))
	m.StepsLeft = b - 1
	Fn2725(m, r+32, jh, D)
	a = m.M
	b = m.StepsLeft
	ew = 17
	switch ct - 3 {
	case 0:
		goto ih
	case 1:
		goto ii
	case 2, 3, 4, 5:
		goto ij
	default:
	case 8:
		cu = 1
		ex = bo
		ey = bo
		ez = ew
		eA = bo
		goto D
	case 9:
		goto ik
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
ie:
	ev = 2
	goto ig
il:
	if eB == 0 {
		goto b
	}
	goto h1
D:
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+56)))
	if GX == 1 {
		goto im
	}
	GZ = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if GZ == 0 {
		goto ac
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	G2 = *(*int32)(unsafe.Add(a, uint32(G1)))
	if uint32(G2) < 2 {
		goto ac
	}
in:
	rT = *(*int32)(unsafe.Add(a, uint32(r)+32))
	G3 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if rT != 0 {
		goto io
	}
	bN = G3
ip:
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+14)))
	if ex&base.B2i32(rU == 3)|eA&base.B2i32(rU == 4) == 0 {
		goto bF
	}
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+15)))
	if ev != G4 {
		goto bF
	}
	rV = 5
	*(*uint8)(unsafe.Add(a, uint32(bN)+14)) = uint8(rV)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(rV)
	eB = 1
ad:
	m.G0 = r + 80
	goto il
bG:
	cu = rS
	ex = bo
	ey = rQ
	ez = rR
	eA = bo
	goto D
ik:
	rQ = 1
	rR = ew
	rS = 5
	goto bG
ii:
	rP = 1
	cu = 4
	ex = rP
	ey = rP
	ez = ew
	eA = bo
	goto D
ih:
	rO = 1
	cu = 3
	ex = bo
	ey = rO
	ez = ew
	eA = rO
	goto D
ij:
	rM = 1
	if ev == rM {
		goto iq
	}
	rN = 17
ir:
	rQ = rM
	rR = rN
	rS = 2
	goto bG
iq:
	rN = 19
	goto ir
ac:
	rW = 0
	G7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G8 = *(*int32)(unsafe.Add(a, uint32(rL)))
	m.StepsLeft = b - 1
	G9 = Fn2726(m, jh, G7, r+32, D, ez, G8, ey)
	a = m.M
	b = m.StepsLeft
	if G9 == rW {
		eB = rW
		goto ad
	}
	m.StepsLeft = b - 1
	Fn2618(m, r+8, jh, D)
	a = m.M
	b = m.StepsLeft
	rX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Ha = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if rX != 0 {
		goto is
	}
	ji = Ha
it:
	*(*uint8)(unsafe.Add(a, uint32(ji)+15)) = uint8(ev)
	*(*uint8)(unsafe.Add(a, uint32(ji)+14)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(cu)
	eB = 1
	goto ad
im:
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+57)))
	if GY != 0 {
		goto in
	}
	goto ac
bF:
	G5 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+12)))
	V8 = *(*int64)(unsafe.Add(a, uint32(rL)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = V8
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = D
	*(*uint8)(unsafe.Add(a, uint32(r)+75)) = uint8(G6)
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = G5
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = 35
	m.StepsLeft = b - 1
	Fn2886(m, l0, r+76, r+75, r+8, r+68, r - -64, r+60)
	a = m.M
	b = m.StepsLeft
	eB = 0
	goto ad
io:
	bN = rT
	goto ip
is:
	ji = rX
	goto it
h2:
	Hb = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = Hb + 1
	goto h3
iu:
	NV = m.G0
	fM = NV - 16
	m.G0 = fM
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = sq
	*(*int32)(unsafe.Add(a, uint32(fM))) = bP
	m.StepsLeft = b - 1
	NW = Fn10873(m, 8584077, fM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = NW
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	bY = 0
	goto ab
h4:
	r0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = rZ - r0
	Hf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r1 = (Hf + r0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = r1
	r4 = l0 + r1<<5 + 624
	goto h6
h7:
	Hh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	r6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Hh + r6
	Hi = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Hi - r6) & 3
	goto h8
bC:
	Ht = 1047
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(Ht)
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	Hv = Hu & 248
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(Hv)
	hj = *(*int64)(unsafe.Add(a, uint32(c+88)))
	Hw = 4
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(Hw)
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = jn
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = hj
	if Hm&1 != 0 {
		goto iv
	}
	r7 = 34
iw:
	am = base.I32_wrap_i64(hj)
	jo = 0
	m.StepsLeft = b - 1
	l = Fn2631(m, l0, L, jn, r7, am, 1, jo, jo)
	a = m.M
	b = m.StepsLeft
	if l == jo {
		bY = jn
		goto ab
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(jp)+8))
	Hy = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Hx&-513 | Hy&512
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+68)))
	if r8&7 == 1 {
		goto ix
	}
	HF = int32(*(*uint16)(unsafe.Add(a, uint32(l)+33)))
	sd = 2
	se = r8 & 6
	if se == 4 {
		goto iy
	}
	sf = 0
iz:
	if se == 2 {
		goto iA
	}
	sg = sf
iB:
	sh = HF&-4 | sg | 1
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(sh)
	HG = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(HG)
	si = sh & 65527
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(si)
	HH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = HH | 1048576
	jq = si
iC:
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+33)))
	if HI&16 != 0 {
		goto iD
	}
	jr = 0
	sj = *(*int32)(unsafe.Add(a, uint32(jp+16)))
	if sj == jr {
		jt = jr
		goto bH
	}
	js = sj
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(js+8))))
	if HJ == 4 {
		goto iF
	}
	sk = *(*int32)(unsafe.Add(a, uint32(js)+4))
	if sk != 0 {
		js = sk
		goto iE
	}
	jt = jr
bH:
	eE = jt | jq&-17
iG:
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(eE)
	HK = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+33)))
	if HK&32 != 0 {
		goto iH
	}
	ju = 0
	sl = *(*int32)(unsafe.Add(a, uint32(jp+16)))
	if sl == ju {
		jw = ju
		goto bI
	}
	jv = sl
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HM = int32(*(*uint8)(unsafe.Add(a, uint32(jv+8))))
	if HM == 14 {
		goto iJ
	}
	sm = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	if sm != 0 {
		jv = sm
		goto iI
	}
	jw = ju
bI:
	HN = jw | eE&65503
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(HN)
iK:
	bO = l0 + 88
	bp = *(*int32)(unsafe.Add(a, uint32(bO)+532))
	ab = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if uint32(bp) < uint32(ab) {
		goto iL
	}
	m.StepsLeft = b - 1
	Fn10874(m, bp, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	m.StepsLeft = b - 1
	Ho = Fn2612(m, eC, 28)
	a = m.M
	b = m.StepsLeft
	jm = Ho
	goto ia
iv:
	r7 = 50
	goto iw
ix:
	Hz = int32(*(*uint16)(unsafe.Add(a, uint32(l)+33)))
	HA = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	r9 = Hz&-2 | HA&1
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(r9)
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	sa = r9&-3 | HB&2
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(sa)
	HC = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	sb = sa&-5 | HC&4
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(sb)
	HD = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	sc = sb&-9 | HD&8
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(sc)
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(HE)
	jq = sc
	goto iC
iy:
	sf = sd
	goto iz
iA:
	sg = sd
	goto iB
iD:
	eE = jq | 16
	goto iG
iF:
	jt = 16
	goto bH
iH:
	HL = eE | 32
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(HL)
	goto iK
iJ:
	jw = 32
	goto bI
bJ:
	sq = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(sq) <= uint32(bP) {
		goto iu
	}
	HT = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	bq = l0 + 16
	HU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	HV = *(*int32)(unsafe.Add(a, uint32(HU+bP<<2)))
	jC = am - HV
	if bP != 0 {
		goto iM
	}
	su = 1073741823
	if uint32(jC-su) < 3221225472 {
		jD = su
		goto bK
	}
	sv = 1073741823
	HW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+52))
	sw = HX + jC
	if uint32(sv) <= uint32(sw) {
		goto iN
	}
	sx = sw
iO:
	jD = sx
bK:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = jD
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = HT + bP
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = 0
	f = v + 20
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	HY = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = HY
	*(*int32)(unsafe.Add(a, uint32(bq))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = rY
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(S)
	HZ = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = HZ
	H0 = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = H0
	H1 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = H1
	*(*int64)(unsafe.Add(a, uint32(f)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = v + 152
	sy = *(*int32)(unsafe.Add(a, uint32(bR)+440))
	*(*int32)(unsafe.Add(a, uint32(bR)+440)) = sy + 1
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = sy
	jE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H2 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+4)))
	if H2&4 != 0 {
		goto iP
	}
iQ:
	eK = m.G0
	bS = eK + -64
	m.G0 = bS
	Id = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if Id == -1 {
		goto iR
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(eL)))
	If = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+4)))
	if If&4 != 0 {
		goto iS
	}
iT:
	IA = *(*int32)(unsafe.Add(a, uint32(f)+108))
	m.StepsLeft = b - 1
	sO = Fn3154(m, IA+280, jJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = sO
	bc = base.B2i32(sO != 0)
i:
	m.G0 = bS - -64
	if bc == 0 {
		q = S
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bq)))
	IB = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+92)))
	if IB == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(jL)+96)) = jL + 60
	if r5 == 110 {
		goto iU
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	IO = *(*int32)(unsafe.Add(a, uint32(eO)+32))
	if uint32(IO) <= 15 {
		goto iV
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if eP == 0 {
		goto bL
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	jP = (0-jO)&7 + jO
	jQ = jP + 16
	IQ = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if base.B2i32(uint32(IQ) < uint32(jQ))|base.B2i32(uint32(jQ) < uint32(jO)) != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = jQ
	if jP != 0 {
		br = jP
		goto bM
	}
bL:
	m.StepsLeft = b - 1
	IR = Fn2611(m, eO, 16)
	a = m.M
	b = m.StepsLeft
	jR = IR
iW:
	if jR != 0 {
		br = jR
		goto bM
	}
	IS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	IT = 1
	*(*uint8)(unsafe.Add(a, uint32(IS)+73)) = uint8(IT)
	q = 0
a:
	uu = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if uu != v+152 {
		goto iX
	}
iY:
	uv = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if uv != 0 {
		goto iZ
	}
i0:
	uw = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if uw != 0 {
		goto i1
	}
i2:
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if NB != 0 {
		goto i3
	}
i4:
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if NK != 0 {
		goto i5
	}
i6:
	NT = *(*int32)(unsafe.Add(a, uint32(f)))
	NU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(NT))) = NU
	bY = q
	goto ab
i7:
	m.StepsLeft = b - 1
	Fn10874(m, eI, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i8:
	m.StepsLeft = b - 1
	Fn10874(m, eF, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i9:
	m.StepsLeft = b - 1
	Fn10874(m, cx, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	m.StepsLeft = b - 1
	Fn10874(m, cw, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iL:
	cv = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	HO = *(*int32)(unsafe.Add(a, uint32(cv+bp<<2)))
	if uint32(HO) <= uint32(am) {
		goto jb
	}
	eG = 0
jc:
	sn = ab - 2
	if uint32(sn) <= uint32(eG) {
		goto jd
	}
	eH = eG
	jx = sn
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	so = 1
	sp = int32(uint32(jx-eH)>>(uint(so)%32)) + eH
	eI = sp + so
	if uint32(ab) <= uint32(eI) {
		goto i7
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cv+eI<<2)))
	HS = base.B2i32(uint32(am) < uint32(jy))
	if uint32(am) < uint32(jy) {
		goto jf
	}
	jz = jx
jg:
	if uint32(am) < uint32(jy) {
		goto jh
	}
	eJ = eI
ji:
	if uint32(eJ) < uint32(jz) {
		eH = eJ
		jx = jz
		goto je
	}
	jA = eJ
jj:
	*(*int32)(unsafe.Add(a, uint32(bO)+532)) = jA
	jB = jA
bN:
	bP = jB
	goto bJ
jb:
	cw = bp + 1
	if uint32(ab) <= uint32(cw) {
		goto ja
	}
	HP = *(*int32)(unsafe.Add(a, uint32(cv+cw<<2)))
	if uint32(am) < uint32(HP) {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+532)) = cw
	cx = bp + 2
	if uint32(ab) <= uint32(cx) {
		goto i9
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(cv+cx<<2)))
	if uint32(am) < uint32(HQ) {
		jB = cw
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+532)) = cx
	eF = bp + 3
	if uint32(ab) <= uint32(eF) {
		goto i8
	}
	HR = *(*int32)(unsafe.Add(a, uint32(cv+eF<<2)))
	if uint32(am) < uint32(HR) {
		jB = cx
		goto bN
	}
	eG = eF
	goto jc
jk:
	bP = bp
	goto bJ
jd:
	jA = eG
	goto jj
jf:
	jz = sp
	goto jg
jh:
	eJ = eH
	goto ji
iM:
	sr = 1073741823
	ss = jC + 1
	if uint32(sr) <= uint32(ss) {
		goto jl
	}
	st = ss
jm:
	jD = st
	goto bK
jl:
	st = sr
	goto jm
iN:
	sx = sv
	goto iO
jn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
jo:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
iP:
	H3 = int32(*(*uint16)(unsafe.Add(a, uint32(jE)+68)))
	if H3&6656 != 512 {
		goto bO
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(jE)+60))
	if H4 == 0 {
		goto bO
	}
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if H5 != 0 {
		goto jo
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = jF + 20
	H6 = *(*int32)(unsafe.Add(a, uint32(jF)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H6
	*(*int32)(unsafe.Add(a, uint32(jF)+20)) = v + 44
	H7 = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jG
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H7
	H8 = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = jG
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H8
	sz = *(*int32)(unsafe.Add(a, uint32(bR)+444))
	sA = 1
	*(*int32)(unsafe.Add(a, uint32(bR)+444)) = sz + sA
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(sA)
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = jG
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = sz
bO:
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if H9 != 0 {
		goto jn
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = jH + 20
	Ia = *(*int32)(unsafe.Add(a, uint32(jH)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Ia
	*(*int32)(unsafe.Add(a, uint32(jH)+20)) = v + 80
	Ib = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = jI
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = jI
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = Ic
	sB = *(*int32)(unsafe.Add(a, uint32(bR)+444))
	sC = 1
	*(*int32)(unsafe.Add(a, uint32(bR)+444)) = sB + sC
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(sC)
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = jI
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = sB
	goto iQ
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
iR:
	Ie = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Ie, 133, bS)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto i
iS:
	Ig = int32(*(*uint16)(unsafe.Add(a, uint32(eL)+68)))
	if Ig&6656 != 512 {
		goto bP
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(eL)+60))
	if Ih == 0 {
		goto bP
	}
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if Ii == 0 {
		goto E
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if Ij == -1 {
		goto jp
	}
	Il = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	sD = Fn2640(m, Il, jJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = sD
	if sD == 0 {
		goto jq
	}
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if Im == 0 {
		goto E
	}
	sE = 0
	sF = eK + -28
	sG = v + 44
	sH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	In = *(*int32)(unsafe.Add(a, uint32(sH)+60))
	Io = int32(*(*uint16)(unsafe.Add(a, uint32(sH)+68)))
	if Io&6144 != 0 {
		goto jr
	}
	sI = In
js:
	m.StepsLeft = b - 1
	Fn2725(m, sF, sG, sI)
	a = m.M
	b = m.StepsLeft
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if Ip == 0 {
		goto E
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Iq = *(*int32)(unsafe.Add(a, uint32(sJ)+60))
	Ir = int32(*(*uint16)(unsafe.Add(a, uint32(sJ)+68)))
	if Ir&6144 != 0 {
		goto jt
	}
	sK = Iq
ju:
	sL = 0
	m.StepsLeft = b - 1
	Is = Fn2726(m, sG, f, sF, sK, 5, -1, sL)
	a = m.M
	b = m.StepsLeft
	if Is == sL {
		bc = sE
		goto i
	}
bP:
	It = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if It == 0 {
		goto E
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if Iu == -1 {
		goto jv
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(f)+68))
	Ix = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)))
	m.StepsLeft = b - 1
	sM = Fn2640(m, Iw, Iy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = sM
	jK = 0
	if sM == jK {
		bc = jK
		goto i
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(f)+100))
	m.StepsLeft = b - 1
	sN = Fn3154(m, Iz+280, jJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = sN
	if sN == 0 {
		bc = jK
		goto i
	}
	goto iT
jp:
	Ik = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Ik, 133, eK+-48)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto i
jq:
	bc = 0
	goto i
jr:
	sI = sE
	goto js
jt:
	sK = 0
	goto ju
jv:
	Iv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bS)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Iv, 133, eK+-32)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto i
q:
	if R != 0 {
		goto F
	}
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if IW != 1 {
		goto F
	}
	sV = 0
	if D == sV {
		goto jw
	}
	sW = 1
	IX = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if IX == 1032 {
		jS = sW
		cy = bT
		jT = sW
		goto bQ
	}
	IY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	IZ = Fn3181(m, IY+240, D, v+192)
	a = m.M
	b = m.StepsLeft
	I0 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	jS = 0
	cy = I0
	jT = IZ ^ 1
bQ:
	jU = 1
	sX = cy & 65535
	switch sX - 1023 {
	case 0:
		goto jx
	default:
	case 4:
		goto jy
	case 19:
		eR = jU
		eS = jU
		ho = ca
		goto ae
	case 20:
		goto jz
	case 21:
		goto jA
	case 22:
		goto jB
	}
	if sX == 1008 {
		goto jC
	}
	sZ = ac
	s0 = cy
jD:
	if s0&65535 != 1034 {
		goto af
	}
	yl = *(*float64)(unsafe.Add(a, uint32(sZ)+16))
	if cy&65535 == 1008 {
		goto jE
	}
	ym = yl
jF:
	hn = ym
	eQ = 0
ag:
	eR = eQ
	eS = jU
	ho = hn
ae:
	if eS&jT != 1 {
		goto af
	}
	jV = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if 7 < uint32(jV) {
		goto af
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if I4 == jV {
		goto jG
	}
	tf = jV
jH:
	I6 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eX = I6 + tf<<4
	*(*float64)(unsafe.Add(a, uint32(eX)+8)) = ho
	*(*uint8)(unsafe.Add(a, uint32(eX)+5)) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(eX)+4)) = uint8(jS)
	*(*int32)(unsafe.Add(a, uint32(eX))) = D
	I7 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = I7 + 1
F:
	jZ = l0 + 628
	Ja = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	yb = *(*int64)(unsafe.Add(a, uint32(jZ+Ja<<5)))
	We = int64(uint64(yb) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(L)+8)) = uint32(We)
	Jb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+4))
	if Jc == 0 {
		goto jI
	}
jJ:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Je = *(*int32)(unsafe.Add(a, uint32(eY)+32))
	if uint32(Je) <= 31 {
		goto jK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eZ == 0 {
		goto bR
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	j1 = (0-j0)&7 + j0
	j2 = j1 + 32
	Jg = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	if base.B2i32(uint32(Jg) < uint32(j2))|base.B2i32(uint32(j2) < uint32(j0)) != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = j2
	if j1 != 0 {
		ao = j1
		goto bS
	}
bR:
	m.StepsLeft = b - 1
	Jh = Fn2611(m, eY, 32)
	a = m.M
	b = m.StepsLeft
	j3 = Jh
jL:
	if j3 != 0 {
		ao = j3
		goto bS
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Jj = 1
	*(*uint8)(unsafe.Add(a, uint32(Ji)+73)) = uint8(Jj)
	q = 0
	goto a
iU:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	sQ = int32(uint32(sP)>>1) & 3
	if sQ == 2 {
		goto bT
	}
	IC = sP & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(IC)
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if jM == 0 {
		goto bT
	}
	ID = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+916)))
	IE = ID & 249
	*(*uint8)(unsafe.Add(a, uint32(jM)+916)) = uint8(IE)
bT:
	eM = 0
	sR = 1
	m.StepsLeft = b - 1
	an = Fn2839(m, l0, eM, eM, sR, eM, eM)
	a = m.M
	b = m.StepsLeft
	sS = sQ << (uint(sR) % 32)
	IF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	IG = sS | IF&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(IG)
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if jN != 0 {
		goto jM
	}
jN:
	if an == 0 {
		q = S
		goto a
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if eN != 1099 {
		goto jO
	}
	IL = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if IL == 0 {
		goto ah
	}
	bT = 1099
	ac = an
	goto q
jM:
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+916)))
	II = IH&249 | sS
	*(*uint8)(unsafe.Add(a, uint32(jN)+916)) = uint8(II)
	goto jN
ah:
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	IN = IM | 2
	*(*uint8)(unsafe.Add(a, uint32(an)+2)) = uint8(IN)
	bT = eN
	ac = an
	goto q
jO:
	if eN != 1047 {
		bT = eN
		ac = an
		goto q
	}
	sT = *(*int32)(unsafe.Add(a, uint32(an)+16))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(sT)+69)))
	if IJ&24 != 0 {
		goto ah
	}
	IK = *(*int32)(unsafe.Add(a, uint32(sT)+60))
	if IK == 0 {
		goto ah
	}
	bT = 1047
	ac = an
	goto q
bM:
	sU = 1045
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(sU)
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(br)+4)) = hj
	IU = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	IV = IU & 248
	*(*uint8)(unsafe.Add(a, uint32(br)+2)) = uint8(IV)
	bT = sU
	ac = br
	goto q
iV:
	m.StepsLeft = b - 1
	IP = Fn2612(m, eO, 16)
	a = m.M
	b = m.StepsLeft
	jR = IP
	goto iW
jw:
	jS = sV
	cy = bT
	jT = 0
	goto bQ
af:
	tg = 0
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = tg
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(tg)
	th = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ti = c + 312
	if th == ti {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, th)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = 8
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = ti
	goto F
jy:
	I2 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	eR = 6
	eS = base.B2i32(I2 == 0)
	ho = ca
	goto ae
jx:
	I1 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	eR = 5
	eS = base.B2i32(I1 == 0)
	ho = ca
	goto ae
jB:
	hn = ca
	eQ = 4
	goto ag
jA:
	hn = ca
	eQ = 3
	goto ag
jz:
	hn = ca
	eQ = 2
	goto ag
jC:
	sY = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	I3 = int32(*(*uint16)(unsafe.Add(a, uint32(sY))))
	sZ = sY
	s0 = I3
	goto jD
jE:
	ym = base.F64_neg(yl)
	goto jF
jP:
	I8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I9 = 1
	*(*uint8)(unsafe.Add(a, uint32(I8)+73)) = uint8(I9)
	q = 0
	goto a
jG:
	bs = c + 296
	s1 = 0
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != c+312 {
		goto jQ
	}
	m.StepsLeft = b - 1
	jW = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if jW == 0 {
		goto jR
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if s2 != 0 {
		goto jS
	}
jT:
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(bs))) = jW
jU:
	te = 1
jV:
	eW = te
ai:
	if eW == 0 {
		goto jP
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	tf = I5
	goto jH
bU:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = td
	*(*int32)(unsafe.Add(a, uint32(bs))) = tc
	goto jU
jW:
	jX = 1
	s6 = 0
	s7 = cz << 5
	s8 = cz<<(uint(jX)%32) | base.B2i32(15 < uint32(jX<<(uint(s6-base.I32_clz(s7-jX))%32)-s7))
	m.StepsLeft = b - 1
	jY = Fn1061(m, s8<<4)
	a = m.M
	b = m.StepsLeft
	if jY == s6 {
		te = s1
		goto jV
	}
	eV = s1
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = eV + jY
	ta = eV + bt
	Wc = *(*int64)(unsafe.Add(a, uint32(ta)+8))
	*(*int64)(unsafe.Add(a, uint32(s9)+8)) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(ta)))
	*(*int64)(unsafe.Add(a, uint32(s9))) = Wd
	tb = eV + 16
	if uint32(bt+tb) < uint32(bt+cz<<4) {
		eV = tb
		goto jX
	}
	tc = jY
	td = s8
	goto bU
jY:
	m.StepsLeft = b - 1
	s5 = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if s5 != 0 {
		tc = s5
		td = 1
		goto bU
	}
	eW = 0
	goto ai
jQ:
	cz = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cz == 0 {
		goto jY
	}
	if uint32(cz) < 67108864 {
		goto jW
	}
	eW = 0
	goto ai
jR:
	eW = 0
	goto ai
jS:
	eT = jW
	eU = bt
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wa = *(*int64)(unsafe.Add(a, uint32(eU)+8))
	*(*int64)(unsafe.Add(a, uint32(eT)+8)) = Wa
	Wb = *(*int64)(unsafe.Add(a, uint32(eU)))
	*(*int64)(unsafe.Add(a, uint32(eT))) = Wb
	s3 = 16
	s4 = eU + s3
	if uint32(s4) < uint32(bt+s2<<4) {
		eT = eT + s3
		eU = s4
		goto jZ
	}
	goto jT
jI:
	Jd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	tj = *(*int32)(unsafe.Add(a, uint32(l0+Jd<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = tj
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = tj
	goto jJ
bS:
	Jk = 1096
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(Jk)
	yc = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = yc
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = yc
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ao + 16
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	Jm = Jl & 248
	*(*uint8)(unsafe.Add(a, uint32(ao)+2)) = uint8(Jm)
	df = yb & -4294967296
	dg = df | hj&4294967295
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ao
	cA = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+72)) = uint16(cA)
	tk = 536871021
	Jn = m.G0
	aI = Jn - 32
	m.G0 = aI
	Jo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wf = *(*int64)(unsafe.Add(a, uint32(l0+Jo<<5+628)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Jp = *(*int32)(unsafe.Add(a, uint32(e0)+32))
	if uint32(Jp) <= 23 {
		goto j0
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	if e1 == 0 {
		goto bV
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	j5 = (0-j4)&7 + j4
	j6 = j5 + 24
	Jr = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	if base.B2i32(uint32(Jr) < uint32(j6))|base.B2i32(uint32(j6) < uint32(j4)) != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = j6
	if j5 != 0 {
		aJ = j5
		goto bW
	}
bV:
	m.StepsLeft = b - 1
	Js = Fn2611(m, e0, 24)
	a = m.M
	b = m.StepsLeft
	j7 = Js
j1:
	if j7 != 0 {
		aJ = j7
		goto bW
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Ju = 1
	*(*uint8)(unsafe.Add(a, uint32(Jt)+73)) = uint8(Ju)
	e3 = 0
bX:
	m.G0 = aI + 32
	if e3 == 0 {
		q = cA
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	JL = *(*int32)(unsafe.Add(a, uint32(e4)+32))
	if uint32(JL) <= 19 {
		goto j2
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if e5 == 0 {
		goto bY
	}
	ka = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	kb = (0-ka)&7 + ka
	kc = kb + 20
	JN = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if base.B2i32(uint32(JN) < uint32(kc))|base.B2i32(uint32(kc) < uint32(ka)) != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = kc
	if kb != 0 {
		T = kb
		goto bZ
	}
bY:
	m.StepsLeft = b - 1
	JO = Fn2611(m, e4, 20)
	a = m.M
	b = m.StepsLeft
	kd = JO
j3:
	if kd != 0 {
		T = kd
		goto bZ
	}
	JP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	JQ = 1
	*(*uint8)(unsafe.Add(a, uint32(JP)+73)) = uint8(JQ)
	q = cA
	goto a
jK:
	m.StepsLeft = b - 1
	Jf = Fn2612(m, eY, 32)
	a = m.M
	b = m.StepsLeft
	j3 = Jf
	goto jL
bW:
	Jv = 1030
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(Jv)
	j8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+20)) = uint8(j8)
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = tk
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = j8
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = Wf
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	Jx = Jw & 248
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(Jx)
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = j8
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = 0
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Jy != 0 {
		goto b0
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tl = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	Jz = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(Jz)+4)))
	if JA&7 != 0 {
		goto b1
	}
	JB = *(*int32)(unsafe.Add(a, uint32(e2)+96))
	if tl != JB {
		goto b1
	}
	JC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+460))
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+32))
	if JE == 0 {
		goto b0
	}
b1:
	JF = *(*int32)(unsafe.Add(a, uint32(tl)+24))
	JG = *(*int32)(unsafe.Add(a, uint32(e2)+160))
	JH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	JI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	JJ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = JJ
	Wg = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Wg
	j9 = 0
	m.StepsLeft = b - 1
	JK = Fn3150(m, JI, JH, tk, j9, JG, JF, aI)
	a = m.M
	b = m.StepsLeft
	if JK == j9 {
		e3 = j9
		goto bX
	}
b0:
	e3 = aJ
	goto bX
j0:
	m.StepsLeft = b - 1
	Jq = Fn2612(m, e0, 24)
	a = m.M
	b = m.StepsLeft
	j7 = Jq
	goto j1
bZ:
	JR = 1046
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(JR)
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = e3
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = tm
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = dg
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	JT = JS & 248
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(JT)
	if D == tm {
		goto j4
	}
	K7 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if K7 == 1032 {
		goto j5
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Ly = Fn3181(m, Lx+240, D, v+192)
	a = m.M
	b = m.StepsLeft
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Lz = *(*int32)(unsafe.Add(a, uint32(fo)+32))
	if uint32(Lz) <= 23 {
		goto j6
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto b2
	}
	kL = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	kM = (0-kL)&7 + kL
	kN = kM + 24
	LB = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if base.B2i32(uint32(LB) < uint32(kN))|base.B2i32(uint32(kN) < uint32(kL)) != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = kN
	if kM != 0 {
		E = kM
		goto b3
	}
b2:
	m.StepsLeft = b - 1
	LC = Fn2611(m, fo, 24)
	a = m.M
	b = m.StepsLeft
	kO = LC
j7:
	if kO != 0 {
		E = kO
		goto b3
	}
	LD = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	LE = 1
	*(*uint8)(unsafe.Add(a, uint32(LD)+73)) = uint8(LE)
	E = 0
b3:
	if Ly != 0 {
		goto j8
	}
	if E == 0 {
		goto j9
	}
	LH = 1013
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(LH)
	ty = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+20)) = uint8(ty)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ty
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = dg
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	LJ = LI & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(LJ)
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	LK = *(*int32)(unsafe.Add(a, uint32(fq)+32))
	if uint32(LK) <= 23 {
		goto ka
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	if fr == 0 {
		goto b4
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	kQ = (0-kP)&7 + kP
	kR = kQ + 24
	LM = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	if base.B2i32(uint32(LM) < uint32(kR))|base.B2i32(uint32(kR) < uint32(kP)) != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = kR
	if kQ != 0 {
		bW = kQ
		goto b5
	}
b4:
	m.StepsLeft = b - 1
	LN = Fn2611(m, fq, 24)
	a = m.M
	b = m.StepsLeft
	kS = LN
kb:
	if kS != 0 {
		bW = kS
		goto b5
	}
	LO = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	LP = 1
	*(*uint8)(unsafe.Add(a, uint32(LO)+73)) = uint8(LP)
	q = 0
	goto a
j2:
	m.StepsLeft = b - 1
	JM = Fn2612(m, e4, 20)
	a = m.M
	b = m.StepsLeft
	kd = JM
	goto j3
aj:
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = kV
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = 0
	Wq = int64(*(*uint32)(unsafe.Add(a, uint32(ac)+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	LX = *(*int32)(unsafe.Add(a, uint32(fs)+32))
	if uint32(LX) <= 23 {
		goto kc
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if ft == 0 {
		goto b6
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	kY = (0-kX)&7 + kX
	kZ = kY + 24
	LZ = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if base.B2i32(uint32(LZ) < uint32(kZ))|base.B2i32(uint32(kZ) < uint32(kX)) != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = kZ
	if kY != 0 {
		aR = kY
		goto b7
	}
b6:
	m.StepsLeft = b - 1
	L0 = Fn2611(m, fs, 24)
	a = m.M
	b = m.StepsLeft
	k0 = L0
kd:
	if k0 != 0 {
		aR = k0
		goto b7
	}
	L4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	L5 = 1
	*(*uint8)(unsafe.Add(a, uint32(L4)+73)) = uint8(L5)
	q = 0
	goto a
j4:
	if R != 0 {
		goto ke
	}
	tp = 536871014
	Ki = m.G0
	aM = Ki - 32
	m.G0 = aM
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wj = *(*int64)(unsafe.Add(a, uint32(l0+Kj<<5+628)))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Kk = *(*int32)(unsafe.Add(a, uint32(fa)+32))
	if uint32(Kk) <= 23 {
		goto kf
	}
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if fb == 0 {
		goto b8
	}
	kk = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	kl = (0-kk)&7 + kk
	km = kl + 24
	Km = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if base.B2i32(uint32(Km) < uint32(km))|base.B2i32(uint32(km) < uint32(kk)) != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = km
	if kl != 0 {
		aN = kl
		goto b9
	}
b8:
	m.StepsLeft = b - 1
	Kn = Fn2611(m, fa, 24)
	a = m.M
	b = m.StepsLeft
	kn = Kn
kg:
	if kn != 0 {
		aN = kn
		goto b9
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Kp = 1
	*(*uint8)(unsafe.Add(a, uint32(Ko)+73)) = uint8(Kp)
	fd = 0
ca:
	m.G0 = aM + 32
	if fd != 0 {
		goto kh
	}
	q = cA
	goto a
cb:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	KG = *(*int32)(unsafe.Add(a, uint32(fe)+32))
	if uint32(KG) <= 31 {
		goto ki
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if ff == 0 {
		goto cc
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	ks = (0-kr)&7 + kr
	kt = ks + 32
	KI = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	if base.B2i32(uint32(KI) < uint32(kt))|base.B2i32(uint32(kt) < uint32(kr)) != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = kt
	if ks != 0 {
		aO = ks
		goto cd
	}
cc:
	m.StepsLeft = b - 1
	KJ = Fn2611(m, fe, 32)
	a = m.M
	b = m.StepsLeft
	ku = KJ
kj:
	if ku != 0 {
		aO = ku
		goto cd
	}
	KK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	KL = 1
	*(*uint8)(unsafe.Add(a, uint32(KK)+73)) = uint8(KL)
	q = 0
	goto a
kh:
	ts = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ts + 1
	tt = ts
	kq = fd
	goto cb
kk:
	tr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = tr + 1
	tt = tr
	kq = e9
	goto cb
ke:
	tn = 536871019
	JU = m.G0
	aK = JU - 32
	m.G0 = aK
	JV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wh = *(*int64)(unsafe.Add(a, uint32(l0+JV<<5+628)))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	JW = *(*int32)(unsafe.Add(a, uint32(e6)+32))
	if uint32(JW) <= 23 {
		goto kl
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if e7 == 0 {
		goto ce
	}
	ke = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	kf = (0-ke)&7 + ke
	kg = kf + 24
	JY = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if base.B2i32(uint32(JY) < uint32(kg))|base.B2i32(uint32(kg) < uint32(ke)) != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = kg
	if kf != 0 {
		aL = kf
		goto cf
	}
ce:
	m.StepsLeft = b - 1
	JZ = Fn2611(m, e6, 24)
	a = m.M
	b = m.StepsLeft
	kh = JZ
km:
	if kh != 0 {
		aL = kh
		goto cf
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	J1 = 1
	*(*uint8)(unsafe.Add(a, uint32(J0)+73)) = uint8(J1)
	e9 = 0
cg:
	m.G0 = aK + 32
	if e9 != 0 {
		goto kk
	}
	q = cA
	goto a
cf:
	J2 = 1030
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(J2)
	ki = 0
	*(*uint8)(unsafe.Add(a, uint32(aL)+20)) = uint8(ki)
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = tn
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ki
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = Wh
	J3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	J4 = J3 & 248
	*(*uint8)(unsafe.Add(a, uint32(aL)+2)) = uint8(J4)
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = ki
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = 0
	J5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if J5 != 0 {
		goto ch
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	to = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	J6 = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	J7 = int32(*(*uint8)(unsafe.Add(a, uint32(J6)+4)))
	if J7&7 != 0 {
		goto ci
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(e8)+96))
	if to != J8 {
		goto ci
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)+460))
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+32))
	if Kb == 0 {
		goto ch
	}
ci:
	Kc = *(*int32)(unsafe.Add(a, uint32(to)+24))
	Kd = *(*int32)(unsafe.Add(a, uint32(e8)+160))
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Kf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Kg = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = Kg
	Wi = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(aK))) = Wi
	kj = 0
	m.StepsLeft = b - 1
	Kh = Fn3150(m, Kf, Ke, tn, kj, Kd, Kc, aK)
	a = m.M
	b = m.StepsLeft
	if Kh == kj {
		e9 = kj
		goto cg
	}
ch:
	e9 = aL
	goto cg
kl:
	m.StepsLeft = b - 1
	JX = Fn2612(m, e6, 24)
	a = m.M
	b = m.StepsLeft
	kh = JX
	goto km
b9:
	Kq = 1030
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(Kq)
	ko = 0
	*(*uint8)(unsafe.Add(a, uint32(aN)+20)) = uint8(ko)
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = tp
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ko
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = Wj
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	Ks = Kr & 248
	*(*uint8)(unsafe.Add(a, uint32(aN)+2)) = uint8(Ks)
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = ko
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = 0
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Kt != 0 {
		goto cj
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tq = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	Ku = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(Ku)+4)))
	if Kv&7 != 0 {
		goto ck
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(fc)+96))
	if tq != Kw {
		goto ck
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)+460))
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+32))
	if Kz == 0 {
		goto cj
	}
ck:
	KA = *(*int32)(unsafe.Add(a, uint32(tq)+24))
	KB = *(*int32)(unsafe.Add(a, uint32(fc)+160))
	KC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	KD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	KE = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = KE
	Wk = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	*(*int64)(unsafe.Add(a, uint32(aM))) = Wk
	kp = 0
	m.StepsLeft = b - 1
	KF = Fn3150(m, KD, KC, tp, kp, KB, KA, aM)
	a = m.M
	b = m.StepsLeft
	if KF == kp {
		fd = kp
		goto ca
	}
cj:
	fd = aN
	goto ca
kf:
	m.StepsLeft = b - 1
	Kl = Fn2612(m, fa, 24)
	a = m.M
	b = m.StepsLeft
	kn = Kl
	goto kg
cd:
	KM = 1034
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(KM)
	tu = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = tu
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = tu
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = dg
	*(*float64)(unsafe.Add(a, uint32(aO)+16)) = base.F64_convert_i32_u(tt)
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	KO = KN & 248
	*(*uint8)(unsafe.Add(a, uint32(aO)+2)) = uint8(KO)
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	KP = *(*int32)(unsafe.Add(a, uint32(fg)+32))
	if uint32(KP) <= 23 {
		goto kn
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if fh == 0 {
		goto cl
	}
	kv = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	kw = (0-kv)&7 + kv
	kx = kw + 24
	KR = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	if base.B2i32(uint32(KR) < uint32(kx))|base.B2i32(uint32(kx) < uint32(kv)) != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = kx
	if kw != 0 {
		aP = kw
		goto cm
	}
cl:
	m.StepsLeft = b - 1
	KS = Fn2611(m, fg, 24)
	a = m.M
	b = m.StepsLeft
	ky = KS
ko:
	if ky != 0 {
		aP = ky
		goto cm
	}
	KT = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	KU = 1
	*(*uint8)(unsafe.Add(a, uint32(KT)+73)) = uint8(KU)
	q = 0
	goto a
ki:
	m.StepsLeft = b - 1
	KH = Fn2612(m, fe, 32)
	a = m.M
	b = m.StepsLeft
	ku = KH
	goto kj
cm:
	Wl = int64(*(*uint32)(unsafe.Add(a, uint32(kq)+4)))
	KV = 1016
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(KV)
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = kq
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 0
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	KX = KW & 248
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(KX)
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = Wl | df
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	KY = *(*int32)(unsafe.Add(a, uint32(fi)+32))
	if uint32(KY) <= 23 {
		goto kp
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if fj == 0 {
		goto cn
	}
	kz = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	kA = (0-kz)&7 + kz
	kB = kA + 24
	K0 = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if base.B2i32(uint32(K0) < uint32(kB))|base.B2i32(uint32(kB) < uint32(kz)) != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = kB
	if kA != 0 {
		bU = kA
		goto co
	}
cn:
	m.StepsLeft = b - 1
	K1 = Fn2611(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	kC = K1
kq:
	if kC != 0 {
		bU = kC
		goto co
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	K3 = 1
	*(*uint8)(unsafe.Add(a, uint32(K2)+73)) = uint8(K3)
	q = 0
	goto a
kn:
	m.StepsLeft = b - 1
	KQ = Fn2612(m, fg, 24)
	a = m.M
	b = m.StepsLeft
	ky = KQ
	goto ko
co:
	tv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	K4 = 1016
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(K4)
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	K6 = K5 & 248
	*(*uint8)(unsafe.Add(a, uint32(bU)+2)) = uint8(K6)
	*(*int64)(unsafe.Add(a, uint32(bU)+4)) = df | base.I64_extend_i32_u(tv)
	bX = bU
	kV = aP
	kW = tv
	goto aj
kp:
	m.StepsLeft = b - 1
	KZ = Fn2612(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	kC = KZ
	goto kq
cp:
	*(*int64)(unsafe.Add(a, uint32(cB)+4)) = df | base.I64_extend_i32_u(kU)
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	LW = LV & 248
	*(*uint8)(unsafe.Add(a, uint32(cB)+2)) = uint8(LW)
	bX = cB
	kV = tA
	kW = kU
	goto aj
cq:
	LT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	LU = 1017
	*(*uint16)(unsafe.Add(a, uint32(kT))) = uint16(LU)
	cB = kT
	tA = aQ
	kU = LT
	goto cp
j5:
	K8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wm = *(*int64)(unsafe.Add(a, uint32(jZ+K8<<5)))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	K9 = *(*int32)(unsafe.Add(a, uint32(fk)+32))
	if uint32(K9) <= 23 {
		goto kr
	}
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if fl == 0 {
		goto cr
	}
	kD = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	kE = (0-kD)&7 + kD
	kF = kE + 24
	Lb = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if base.B2i32(uint32(Lb) < uint32(kF))|base.B2i32(uint32(kF) < uint32(kD)) != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = kF
	if kE != 0 {
		aQ = kE
		goto cs
	}
cr:
	m.StepsLeft = b - 1
	Lc = Fn2611(m, fk, 24)
	a = m.M
	b = m.StepsLeft
	kG = Lc
ks:
	if kG != 0 {
		aQ = kG
		goto cs
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Le = 1
	*(*uint8)(unsafe.Add(a, uint32(Ld)+73)) = uint8(Le)
	q = 0
	goto a
cs:
	Lf = 1032
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(Lf)
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+20)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bV
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = Wm
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	Lh = Lg & 248
	*(*uint8)(unsafe.Add(a, uint32(aQ)+2)) = uint8(Lh)
	Li = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wn = *(*int64)(unsafe.Add(a, uint32(jZ+Li<<5)))
	*(*uint8)(unsafe.Add(a, uint32(v)+203)) = uint8(bV)
	*(*uint16)(unsafe.Add(a, uint32(v)+201)) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(v)+192)) = Wn
	tw = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+200)) = uint8(tw)
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Lj != tw {
		goto kt
	}
ku:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Lr = *(*int32)(unsafe.Add(a, uint32(fm)+32))
	if uint32(Lr) <= 23 {
		goto kv
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if fn == 0 {
		goto ct
	}
	kH = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	kI = (0-kH)&7 + kH
	kJ = kI + 24
	Lt = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if base.B2i32(uint32(Lt) < uint32(kJ))|base.B2i32(uint32(kJ) < uint32(kH)) != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = kJ
	if kI != 0 {
		kT = kI
		goto cq
	}
ct:
	m.StepsLeft = b - 1
	Lu = Fn2611(m, fm, 24)
	a = m.M
	b = m.StepsLeft
	kK = Lu
kw:
	if kK != 0 {
		kT = kK
		goto cq
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Lw = 1
	*(*uint8)(unsafe.Add(a, uint32(Lv)+73)) = uint8(Lw)
	q = bV
	goto a
kr:
	m.StepsLeft = b - 1
	La = Fn2612(m, fk, 24)
	a = m.M
	b = m.StepsLeft
	kG = La
	goto ks
kt:
	Lk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ll = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Lm = *(*int32)(unsafe.Add(a, uint32(tx)+160))
	Ln = *(*int32)(unsafe.Add(a, uint32(tx)+20))
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+24))
	Lp = *(*int32)(unsafe.Add(a, uint32(v)+200))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Lp
	Wo = *(*int64)(unsafe.Add(a, uint32(v)+192))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = Wo
	m.StepsLeft = b - 1
	Lq = Fn3150(m, Ll, Lk, D, 1, Lm, Lo, v+8)
	a = m.M
	b = m.StepsLeft
	if Lq == 0 {
		q = bV
		goto a
	}
	goto ku
kv:
	m.StepsLeft = b - 1
	Ls = Fn2612(m, fm, 24)
	a = m.M
	b = m.StepsLeft
	kK = Ls
	goto kw
j6:
	m.StepsLeft = b - 1
	LA = Fn2612(m, fo, 24)
	a = m.M
	b = m.StepsLeft
	kO = LA
	goto j7
j8:
	if E != 0 {
		LF = *(*int32)(unsafe.Add(a, uint32(T)+4))
		LG = 1016
		*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(LG)
		cB = E
		tA = K
		kU = LF
		goto cp
	}
	q = 0
	goto a
j9:
	q = 0
	goto a
b5:
	tz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Wp = int64(*(*uint32)(unsafe.Add(a, uint32(E)+8)))
	LQ = 1014
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(LQ)
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+2)))
	LS = LR & 248
	*(*uint8)(unsafe.Add(a, uint32(bW)+2)) = uint8(LS)
	*(*int64)(unsafe.Add(a, uint32(bW)+4)) = base.I64_extend_i32_u(tz) | Wp<<32
	bX = bW
	kV = E
	kW = tz
	goto aj
ka:
	m.StepsLeft = b - 1
	LL = Fn2612(m, fq, 24)
	a = m.M
	b = m.StepsLeft
	kS = LL
	goto kb
b7:
	L6 = 1115
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(L6)
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 0
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	Ma = L9 & 248
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(Ma)
	yd = base.I64_extend_i32_u(kW)
	*(*int64)(unsafe.Add(a, uint32(aR)+4)) = yd | Wq<<32
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Mb = *(*int32)(unsafe.Add(a, uint32(fu)+32))
	if uint32(Mb) <= 19 {
		goto kx
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv == 0 {
		goto cu
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	k2 = (0-k1)&7 + k1
	k3 = k2 + 20
	Md = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if base.B2i32(uint32(Md) < uint32(k3))|base.B2i32(uint32(k3) < uint32(k1)) != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = k3
	if k2 != 0 {
		U = k2
		goto cv
	}
cu:
	m.StepsLeft = b - 1
	Me = Fn2611(m, fu, 20)
	a = m.M
	b = m.StepsLeft
	k4 = Me
ky:
	if k4 != 0 {
		U = k4
		goto cv
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Mg = 1
	*(*uint8)(unsafe.Add(a, uint32(Mf)+73)) = uint8(Mg)
	q = 0
	goto a
kc:
	m.StepsLeft = b - 1
	LY = Fn2612(m, fs, 24)
	a = m.M
	b = m.StepsLeft
	k0 = LY
	goto kd
cv:
	Mh = 1002
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(Mh)
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = yd | df
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	Mj = Mi & 248
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(Mj)
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Mk = *(*int32)(unsafe.Add(a, uint32(fw)+32))
	if uint32(Mk) <= 31 {
		goto kz
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	if fx == 0 {
		goto cw
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	k6 = (0-k5)&7 + k5
	k7 = k6 + 32
	Mm = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if base.B2i32(uint32(Mm) < uint32(k7))|base.B2i32(uint32(k7) < uint32(k5)) != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = k7
	if k6 != 0 {
		z = k6
		goto cx
	}
cw:
	m.StepsLeft = b - 1
	Mn = Fn2611(m, fw, 32)
	a = m.M
	b = m.StepsLeft
	k8 = Mn
kA:
	if k8 != 0 {
		z = k8
		goto cx
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Mp = 1
	*(*uint8)(unsafe.Add(a, uint32(Mo)+73)) = uint8(Mp)
	q = 0
	goto a
kx:
	m.StepsLeft = b - 1
	Mc = Fn2612(m, fu, 20)
	a = m.M
	b = m.StepsLeft
	k4 = Mc
	goto ky
cx:
	Mq = 1025
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(Mq)
	ye = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ye
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = ye
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = z + 16
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	Ms = Mr & 248
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(Ms)
	Mt = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = U + 12
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Mt
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if tB == 1026 {
		goto kB
	}
	tF = tB
kC:
	if tF == 1047 {
		goto kD
	}
kE:
	fy = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	Mu = m.G0
	la = Mu - 32
	m.G0 = la
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if tG != 0 {
		goto kF
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(k9)+20))
	if Mw == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k9)+16))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(k9)+8)))
	lb = int32(base.Ui32(int32(2107560900)) >> (uint(tH) % 32))
	tI = *(*int32)(unsafe.Add(a, uint32(cE+lb<<2)))
	if tI == 0 {
		goto r
	}
	tJ = 32 - tH
	if cE != 0 {
		goto kG
	}
	tK = 0
kH:
	tL = cE + tK<<2
	if tI&-2 == 2107560900 {
		goto kI
	}
kJ:
	tN = -1
	tO = int32(int64(tN<<(uint(tJ)%32)) ^ int64(tN))
	tP = tO & (lb + 1)
	tQ = *(*int32)(unsafe.Add(a, uint32(cE+tP<<2)))
	if tQ == 0 {
		goto r
	}
	lc = 2
	ld = tP
	tR = tQ
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tR&-2 == 2107560900 {
		goto kL
	}
kM:
	tT = (lc + ld) & tO
	tU = *(*int32)(unsafe.Add(a, uint32(cE+tT<<2)))
	if tU != 0 {
		lc = lc + 1
		ld = tT
		tR = tU
		goto kK
	}
r:
	MC = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+5)))
	if MC&16 != 0 {
		goto G
	}
	MD = int32(*(*uint16)(unsafe.Add(a, uint32(cD)+68)))
	if MD&7 == 3 {
		goto G
	}
	fz = 1
ak:
	m.G0 = la + 32
	if fz == 0 {
		q = fy
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	MG = m.G0
	lh = MG - 32
	m.G0 = lh
	fA = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if tG != 0 {
		goto kN
	}
	MI = *(*int32)(unsafe.Add(a, uint32(lg)+20))
	if MI == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(lg)+16))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+8)))
	li = int32(base.Ui32(int32(79752416)) >> (uint(t0) % 32))
	t1 = *(*int32)(unsafe.Add(a, uint32(cG+li<<2)))
	if t1 == 0 {
		goto s
	}
	t2 = 32 - t0
	if cG != 0 {
		goto kO
	}
	t3 = 0
kP:
	t4 = cG + t3<<2
	if t1&-2 == 79752416 {
		goto kQ
	}
kR:
	t6 = -1
	t7 = int32(int64(t6<<(uint(t2)%32)) ^ int64(t6))
	t8 = t7 & (li + 1)
	t9 = *(*int32)(unsafe.Add(a, uint32(cG+t8<<2)))
	if t9 == 0 {
		goto s
	}
	lj = 2
	lk = t8
	ua = t9
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ua&-2 == 79752416 {
		goto kT
	}
kU:
	uc = (lj + lk) & t7
	ud = *(*int32)(unsafe.Add(a, uint32(cG+uc<<2)))
	if ud != 0 {
		lj = lj + 1
		lk = uc
		ua = ud
		goto kS
	}
s:
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+5)))
	if MO&16 != 0 {
		goto al
	}
	fB = 1
am:
	m.G0 = lh + 32
	if fB == 0 {
		q = fy
		goto a
	}
	MR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uj = *(*int32)(unsafe.Add(a, uint32(MR)+96))
	MS = 7
	ln = 0
	MT = m.G0
	cH = MT - 16
	m.G0 = cH
	m.StepsLeft = b - 1
	MU = Fn2617(m, l0, uj)
	a = m.M
	b = m.StepsLeft
	if MU == ln {
		bu = ln
		goto an
	}
	m.StepsLeft = b - 1
	Fn2678(m, cH+8, l0, uj)
	a = m.M
	b = m.StepsLeft
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+12)))
	if MV == 0 {
		bu = ln
		goto an
	}
	MW = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	MX = *(*int32)(unsafe.Add(a, uint32(fC)+32))
	if uint32(MX) <= 27 {
		goto kV
	}
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if fD == 0 {
		goto cy
	}
	lo = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	lp = (0-lo)&7 + lo
	lq = lp + 28
	MZ = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	if base.B2i32(uint32(MZ) < uint32(lq))|base.B2i32(uint32(lq) < uint32(lo)) != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = lq
	if lp != 0 {
		ap = lp
		goto cz
	}
cy:
	m.StepsLeft = b - 1
	M0 = Fn2611(m, fC, 28)
	a = m.M
	b = m.StepsLeft
	lr = M0
kW:
	if lr != 0 {
		ap = lr
		goto cz
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	M2 = 1
	*(*uint8)(unsafe.Add(a, uint32(M1)+73)) = uint8(M2)
	bu = 0
an:
	m.G0 = cH + 16
	if bu == 0 {
		q = fy
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)+20))
	M6 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = M6
	M7 = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	*(*int32)(unsafe.Add(a, uint32(M7))) = bu
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = bu + 12
	M8 = *(*int32)(unsafe.Add(a, uint32(cI)+24))
	uk = 1
	*(*int32)(unsafe.Add(a, uint32(cI)+24)) = M8 + uk
	M9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(M9)+164)))
	if Na == uk {
		goto kX
	}
kY:
	ul = 0
	m.StepsLeft = b - 1
	Ne = Fn2722(m, l0, ul)
	a = m.M
	b = m.StepsLeft
	if Ne == ul {
		q = fy
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+164)))
	if Nf != 1 {
		fE = cJ
		goto ao
	}
	um = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(um)+4)))
	if Ng&4 == 0 {
		fE = cJ
		goto ao
	}
	Nh = int32(*(*uint16)(unsafe.Add(a, uint32(um)+68)))
	if Nh&7 != 1 {
		fE = cJ
		goto ao
	}
	Ni = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+164)) = uint8(Ni)
	Nj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fE = Nj
ao:
	Nk = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+64))
	un = *(*int32)(unsafe.Add(a, uint32(aH)+124))
	Nm = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if un == Nm {
		goto kZ
	}
	uo = un
k0:
	Np = *(*int32)(unsafe.Add(a, uint32(aH)+120))
	*(*int32)(unsafe.Add(a, uint32(Np+uo<<2))) = Nl
	Nq = *(*int32)(unsafe.Add(a, uint32(aH)+124))
	*(*int32)(unsafe.Add(a, uint32(aH)+124)) = Nq + 1
	fF = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	Nr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	up = *(*int32)(unsafe.Add(a, uint32(Nr)+8))
	uq = *(*int32)(unsafe.Add(a, uint32(up)+4))
	if uq&4096 != 0 {
		goto k1
	}
	ur = uq
k2:
	if ur&2048 != 0 {
		goto k3
	}
k4:
	us = 1
k5:
	if us != 0 {
		goto k6
	}
	ut = 0
k7:
	q = ut
	goto a
kz:
	m.StepsLeft = b - 1
	Ml = Fn2612(m, fw, 32)
	a = m.M
	b = m.StepsLeft
	k8 = Ml
	goto kA
kB:
	tC = U
k8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+24))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(tD))))
	if tE == 1026 {
		tC = tD
		goto k8
	}
	tF = tE
	goto kC
kD:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 1
	goto kE
k9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+92)))
	if ME == 0 {
		goto k9
	}
	tW = la + 4
	tX = cC + 60
	tY = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, tW, tX, tY)
	a = m.M
	b = m.StepsLeft
	tZ = 0
	m.StepsLeft = b - 1
	lf = Fn2726(m, tX, cC, tW, tY, 3, -1, tZ)
	a = m.M
	b = m.StepsLeft
	if lf == tZ {
		fz = lf
		goto ak
	}
	MF = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = MF | 131072
	fz = lf
	goto ak
kF:
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+6)))
	if Mv&2 != 0 {
		goto G
	}
	fz = 1
	goto ak
kG:
	tK = int32(1) << (uint(tJ) % 32)
	goto kH
cA:
	tV = *(*int32)(unsafe.Add(a, uint32(le)+12))
	if tV == 0 {
		goto r
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(le)+8))
	MA = *(*int32)(unsafe.Add(a, uint32(Mz+tV<<3-8)))
	MB = *(*int32)(unsafe.Add(a, uint32(cC)+160))
	if uint32(MB) <= uint32(MA) {
		goto G
	}
	goto r
kI:
	tM = tL + lb*84
	Mx = *(*int32)(unsafe.Add(a, uint32(tM)))
	if Mx == 536871021 {
		le = tM
		goto cA
	}
	goto kJ
kL:
	tS = tL + ld*84
	My = *(*int32)(unsafe.Add(a, uint32(tS)))
	if My == 536871021 {
		le = tS
		goto cA
	}
	goto kM
la:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
al:
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+92)))
	if MP == 0 {
		goto la
	}
	uf = lh + 4
	ug = cF + 60
	uh = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, uf, ug, uh)
	a = m.M
	b = m.StepsLeft
	ui = 0
	m.StepsLeft = b - 1
	lm = Fn2726(m, ug, cF, uf, uh, 3, -1, ui)
	a = m.M
	b = m.StepsLeft
	if lm == ui {
		fB = lm
		goto am
	}
	MQ = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = MQ | 536870912
	fB = lm
	goto am
kN:
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+7)))
	if MH&32 != 0 {
		goto al
	}
	fB = 1
	goto am
kO:
	t3 = int32(1) << (uint(t2) % 32)
	goto kP
cB:
	ue = *(*int32)(unsafe.Add(a, uint32(ll)+12))
	if ue == 0 {
		goto s
	}
	ML = *(*int32)(unsafe.Add(a, uint32(ll)+8))
	MM = *(*int32)(unsafe.Add(a, uint32(ML+ue<<3-8)))
	MN = *(*int32)(unsafe.Add(a, uint32(cF)+160))
	if uint32(MN) <= uint32(MM) {
		goto al
	}
	goto s
kQ:
	t5 = t4 + li*84
	MJ = *(*int32)(unsafe.Add(a, uint32(t5)))
	if MJ == 536871017 {
		ll = t5
		goto cB
	}
	goto kR
kT:
	ub = t4 + lk*84
	MK = *(*int32)(unsafe.Add(a, uint32(ub)))
	if MK == 536871017 {
		ll = ub
		goto cB
	}
	goto kU
cz:
	M3 = 1077
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(M3)
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	M5 = M4 & 248
	*(*uint8)(unsafe.Add(a, uint32(ap)+2)) = uint8(M5)
	Wr = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*uint8)(unsafe.Add(a, uint32(ap)+24)) = uint8(MS)
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = MW
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = Wr
	bu = ap
	goto an
kV:
	m.StepsLeft = b - 1
	MY = Fn2612(m, fC, 28)
	a = m.M
	b = m.StepsLeft
	lr = MY
	goto kW
kX:
	Nb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Nb | 262144
	Nc = int32(*(*uint16)(unsafe.Add(a, uint32(l)+68)))
	Nd = Nc | 8
	*(*uint16)(unsafe.Add(a, uint32(l)+68)) = uint16(Nd)
	goto kY
kZ:
	m.StepsLeft = b - 1
	Nn = Fn2724(m, aH+116)
	a = m.M
	b = m.StepsLeft
	if Nn != 0 {
		No = *(*int32)(unsafe.Add(a, uint32(aH)+124))
		uo = No
		goto k0
	}
	us = 0
	goto k5
k1:
	Ns = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = Ns | 4096
	Nt = *(*int32)(unsafe.Add(a, uint32(up)+4))
	ur = Nt
	goto k2
k3:
	Nu = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = Nu | 2048
	goto k4
k6:
	ut = L
	goto k7
iX:
	m.StepsLeft = b - 1
	Fn1062(m, uu)
	a = m.M
	b = m.StepsLeft
	goto iY
iZ:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Nv = *(*int32)(unsafe.Add(a, uint32(fG)+420))
	Nw = *(*int32)(unsafe.Add(a, uint32(fG)+424))
	*(*int32)(unsafe.Add(a, uint32(Nv+Nw<<2))) = uv
	Nx = *(*int32)(unsafe.Add(a, uint32(fG)+424))
	*(*int32)(unsafe.Add(a, uint32(fG)+424)) = Nx + 1
	goto i0
i1:
	fH = *(*int32)(unsafe.Add(a, uint32(f)+100))
	Ny = *(*int32)(unsafe.Add(a, uint32(fH)+420))
	Nz = *(*int32)(unsafe.Add(a, uint32(fH)+424))
	*(*int32)(unsafe.Add(a, uint32(Ny+Nz<<2))) = uw
	NA = *(*int32)(unsafe.Add(a, uint32(fH)+424))
	*(*int32)(unsafe.Add(a, uint32(fH)+424)) = NA + 1
	goto i2
i3:
	ux = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if ux != 0 {
		goto lb
	}
lc:
	uy = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if uy != 0 {
		goto ld
	}
le:
	NI = *(*int32)(unsafe.Add(a, uint32(f)+60))
	NJ = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(NI))) = NJ
	goto i4
lb:
	fI = *(*int32)(unsafe.Add(a, uint32(f)+76))
	NC = *(*int32)(unsafe.Add(a, uint32(fI)+700))
	ND = *(*int32)(unsafe.Add(a, uint32(fI)+704))
	*(*int32)(unsafe.Add(a, uint32(NC+ND<<2))) = ux
	NE = *(*int32)(unsafe.Add(a, uint32(fI)+704))
	*(*int32)(unsafe.Add(a, uint32(fI)+704)) = NE + 1
	goto lc
ld:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+68))
	NF = *(*int32)(unsafe.Add(a, uint32(fJ)+140))
	NG = *(*int32)(unsafe.Add(a, uint32(fJ)+144))
	*(*int32)(unsafe.Add(a, uint32(NF+NG<<2))) = uy
	NH = *(*int32)(unsafe.Add(a, uint32(fJ)+144))
	*(*int32)(unsafe.Add(a, uint32(fJ)+144)) = NH + 1
	goto le
i5:
	uz = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if uz != 0 {
		goto lf
	}
lg:
	uA = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if uA != 0 {
		goto lh
	}
li:
	NR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	NS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(NR))) = NS
	goto i6
lf:
	fK = *(*int32)(unsafe.Add(a, uint32(f)+40))
	NL = *(*int32)(unsafe.Add(a, uint32(fK)+700))
	NM = *(*int32)(unsafe.Add(a, uint32(fK)+704))
	*(*int32)(unsafe.Add(a, uint32(NL+NM<<2))) = uz
	NN = *(*int32)(unsafe.Add(a, uint32(fK)+704))
	*(*int32)(unsafe.Add(a, uint32(fK)+704)) = NN + 1
	goto lg
lh:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+32))
	NO = *(*int32)(unsafe.Add(a, uint32(fL)+140))
	NP = *(*int32)(unsafe.Add(a, uint32(fL)+144))
	*(*int32)(unsafe.Add(a, uint32(NO+NP<<2))) = uA
	NQ = *(*int32)(unsafe.Add(a, uint32(fL)+144))
	*(*int32)(unsafe.Add(a, uint32(fL)+144)) = NQ + 1
	goto li
bE:
	N4 = 1104
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(N4)
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	N6 = N5 & 248
	*(*uint8)(unsafe.Add(a, uint32(aq)+2)) = uint8(N6)
	Ws = *(*int64)(unsafe.Add(a, uint32(bY)+4))
	*(*uint8)(unsafe.Add(a, uint32(aq)+24)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = Ws
	cK = aq
	goto id
ib:
	m.StepsLeft = b - 1
	NZ = Fn2612(m, fN, 28)
	a = m.M
	b = m.StepsLeft
	lv = NZ
	goto ic
ek:
	b9 = 150
	goto l
lj:
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = hN
	ar = hN
	uB = 1
	fP = 536870971
	goto en
el:
	if ad != 536870971 {
		goto em
	}
	if ct != 5 {
		goto lk
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if Oa == 0 {
		goto lj
	}
	b9 = 212
	goto l
lk:
	b9 = 155
	goto l
eo:
	uC = 0
	Ob = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(dz+Ob<<5))))
	if base.B2i32(fP == uC)|base.B2i32(Oc == 12) != 0 {
		fR = uC
		goto S
	}
	cL = 0
	Od = m.G0
	t = Od - 128
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cL
	*(*uint8)(unsafe.Add(a, uint32(t)+124)) = uint8(cL)
	*(*int64)(unsafe.Add(a, uint32(t)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 25954156
	Oe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Oe
	lw = t + 36
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = lw
	if ar == 4 {
		goto ll
	}
	m.StepsLeft = b - 1
	Og = Fn1158(m, t+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if Og == 0 {
		bZ = cL
		goto H
	}
lm:
	Oh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Oi = Fn3185(m, Oh+240, t+12, fP)
	a = m.M
	b = m.StepsLeft
	if Oi == 0 {
		bZ = cL
		goto H
	}
	uD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+124)))
	if uD == fQ {
		bZ = 536871024
		goto H
	}
	uE = uD - fQ
	Oj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uF = Oj + 240
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	Ok = *(*int32)(unsafe.Add(a, uint32(t)+116))
	if Ok == 1 {
		goto ln
	}
	m.StepsLeft = b - 1
	Om = Fn3179(m, uF, uG, uH+fQ<<1, uE)
	a = m.M
	b = m.StepsLeft
	uI = Om
lo:
	On = int32(*(*uint8)(unsafe.Add(a, uint32(t)+124)))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = On
	bZ = uI
H:
	Oo = *(*int32)(unsafe.Add(a, uint32(t)+116))
	switch Oo - 1 {
	case 0:
		goto lp
	case 1:
		goto lq
	default:
	}
ap:
	m.G0 = t + 128
	if bZ == 0 {
		goto b
	}
	fR = bZ
	goto S
ll:
	m.StepsLeft = b - 1
	Of = Fn1158(m, t+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if Of != 0 {
		goto lm
	}
	bZ = cL
	goto H
ln:
	m.StepsLeft = b - 1
	Ol = Fn3173(m, uF, uG, fQ+uH, uE)
	a = m.M
	b = m.StepsLeft
	uI = Ol
	goto lo
cC:
	m.StepsLeft = b - 1
	Fn1062(m, uL)
	a = m.M
	b = m.StepsLeft
	goto ap
lq:
	uK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uK == lw {
		goto ap
	}
	uL = uK
	goto cC
lp:
	uJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uJ != lw {
		uL = uJ
		goto cC
	}
	goto ap
ep:
	uM = fP
	goto eq
d:
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if Uj != 0 {
		goto lr
	}
ls:
	if aX == 0 {
		goto b
	}
	goto y
er:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
es:
	OE = *(*int32)(unsafe.Add(a, uint32(uQ)+12))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, OE, 133, fT)
	a = m.M
	b = m.StepsLeft
	uS = 0
	goto et
eu:
	aX = 0
	goto d
cD:
	if aT == 0 {
		goto lt
	}
	if uint32(ar-5) < 6 {
		goto cE
	}
	uW = 0
	switch ar {
	case 0:
		goto cE
	default:
	case 3:
		lH = uW
		fW = 1
		goto aq
	case 4:
		goto lu
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	OK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wt = *(*int64)(unsafe.Add(a, uint32(l0+OK<<5+628)))
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	OL = *(*int32)(unsafe.Add(a, uint32(fU)+32))
	if uint32(OL) <= 27 {
		goto lv
	}
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	if fV == 0 {
		goto cF
	}
	lC = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	lD = (0-lC)&7 + lC
	lE = lD + 28
	ON = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	if base.B2i32(uint32(ON) < uint32(lE))|base.B2i32(uint32(lE) < uint32(lC)) != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = lE
	if lD != 0 {
		aS = lD
		goto cG
	}
cF:
	m.StepsLeft = b - 1
	OO = Fn2611(m, fU, 28)
	a = m.M
	b = m.StepsLeft
	lF = OO
lw:
	if lF != 0 {
		aS = lF
		goto cG
	}
	OP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	OQ = 1
	*(*uint8)(unsafe.Add(a, uint32(OP)+73)) = uint8(OQ)
	aT = 0
	goto cD
cG:
	OR = 1047
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(OR)
	uU = base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272)) >> (uint(base.I64_extend_i32_u(uT<<3)) % 64)))
	*(*uint8)(unsafe.Add(a, uint32(aS)+24)) = uint8(uU)
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = lG
	*(*int64)(unsafe.Add(a, uint32(aS)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aS)+4)) = Wt
	OS = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	OT = OS & 248
	*(*uint8)(unsafe.Add(a, uint32(aS)+2)) = uint8(OT)
	uV = base.B2i32(ar == 6) | base.B2i32(ar == 8)
	m.StepsLeft = b - 1
	OU = Fn2868(m, l0, aS, lB, lG, uV, fR, uU&255, uV, base.B2i32(uint32(ar-7) < 2), lG)
	a = m.M
	b = m.StepsLeft
	aT = OU
	goto cD
lv:
	m.StepsLeft = b - 1
	OM = Fn2612(m, fU, 28)
	a = m.M
	b = m.StepsLeft
	lF = OM
	goto lw
lt:
	aX = 0
	goto d
aq:
	nE = 0
	OV = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if OV != 1032 {
		dh = nE
		goto I
	}
	if ad == 536871105 {
		goto lx
	}
	OW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	yg = *(*int64)(unsafe.Add(a, uint32(aB+OW<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = yg
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = yg
	uY = 0
	if R != 0 {
		goto ly
	}
	fX = 1
lz:
	uZ = c + 120
	bv = 0
	OX = m.G0
	s = OX - 80
	m.G0 = s
	OY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(OY)+20))
	m.StepsLeft = b - 1
	Fn2725(m, s+32, lI, ad)
	a = m.M
	b = m.StepsLeft
	fY = 17
	switch ar - 3 {
	case 0:
		goto lA
	case 1:
		goto lB
	case 2, 3, 4, 5:
		goto lC
	default:
	case 8:
		cM = 1
		fZ = bv
		f0 = bv
		f1 = fY
		f2 = bv
		goto J
	case 9:
		goto lD
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
lu:
	lH = uW
	fW = 2
	goto aq
cE:
	lH = 1
	fW = 0
	goto aq
I:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dh
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = dh
	xt = 0
	xu = c + 104
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if xv != 1099 {
		goto lE
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if Tz != 0 {
		goto ar
	}
cH:
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	TB = TA | 2
	*(*uint8)(unsafe.Add(a, uint32(aT)+2)) = uint8(TB)
ar:
	TC = int32(*(*uint8)(unsafe.Add(a, uint32(xu)+4)))
	if TC != 0 {
		goto lF
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	TH = *(*int32)(unsafe.Add(a, uint32(gL)+32))
	if uint32(TH) <= 35 {
		goto lG
	}
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	if gM == 0 {
		goto as
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	m1 = (0-m0)&7 + m0
	m2 = m1 + 36
	TJ = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	if base.B2i32(uint32(TJ) < uint32(m2))|base.B2i32(uint32(m2) < uint32(m0)) != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = m2
	if m1 == 0 {
		goto as
	}
	H = m1
	gN = 0
at:
	WB = int64(*(*uint32)(unsafe.Add(a, uint32(K)+4)))
	WC = int64(*(*uint32)(unsafe.Add(a, uint32(aT)+8)))
	TL = 1102
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(TL)
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = gN
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = fW
	*(*uint8)(unsafe.Add(a, uint32(H)+24)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	TN = TM & 248
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(TN)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = WB | WC<<32
	c2 = H
lH:
	if c2 == 0 {
		aX = xt
		goto d
	}
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if TQ != 0 {
		goto lI
	}
	gS = c2
lJ:
	Ug = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Ug
	Uh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(Uh))) = gS
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = gS + 12
	xA = 1
	Ui = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = Ui + xA
	aX = xA
	goto d
lx:
	uX = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, jg, 155, uX)
	a = m.M
	b = m.StepsLeft
	aX = uX
	goto d
ly:
	fX = 2
	goto lz
lK:
	if f3 == 0 {
		aX = uY
		goto d
	}
	if R != 0 {
		dh = nE
		goto I
	}
	if lH == 0 {
		goto lL
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = Tw + 1
	dh = nE
	goto I
J:
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+56)))
	if OZ == 1 {
		goto lM
	}
	O1 = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if O1 == 0 {
		goto au
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(s)+44))
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	if uint32(O3) < 2 {
		goto au
	}
lN:
	u7 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	O4 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if u7 != 0 {
		goto lO
	}
	b0 = O4
lP:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+14)))
	if fZ&base.B2i32(u8 == 3)|f2&base.B2i32(u8 == 4) == 0 {
		goto cI
	}
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+15)))
	if fX != O5 {
		goto cI
	}
	u9 = 5
	*(*uint8)(unsafe.Add(a, uint32(b0)+14)) = uint8(u9)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(u9)
	f3 = 1
av:
	m.G0 = s + 80
	goto lK
cJ:
	cM = u6
	fZ = bv
	f0 = u4
	f1 = u5
	f2 = bv
	goto J
lD:
	u4 = 1
	u5 = fY
	u6 = 5
	goto cJ
lB:
	u3 = 1
	cM = 4
	fZ = u3
	f0 = u3
	f1 = fY
	f2 = bv
	goto J
lA:
	u2 = 1
	cM = 3
	fZ = bv
	f0 = u2
	f1 = fY
	f2 = u2
	goto J
lC:
	u0 = 1
	if fX == u0 {
		goto lQ
	}
	u1 = 17
lR:
	u4 = u0
	u5 = u1
	u6 = 2
	goto cJ
lQ:
	u1 = 19
	goto lR
au:
	va = 0
	O8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O9 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	m.StepsLeft = b - 1
	Pa = Fn2726(m, lI, O8, s+32, ad, f1, O9, f0)
	a = m.M
	b = m.StepsLeft
	if Pa == va {
		f3 = va
		goto av
	}
	m.StepsLeft = b - 1
	Fn2618(m, s+8, lI, ad)
	a = m.M
	b = m.StepsLeft
	vb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Pb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if vb != 0 {
		goto lS
	}
	lJ = Pb
lT:
	*(*uint8)(unsafe.Add(a, uint32(lJ)+15)) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint32(lJ)+14)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(cM)
	f3 = 1
	goto av
lM:
	O0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+57)))
	if O0 != 0 {
		goto lN
	}
	goto au
cI:
	O6 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+12)))
	Wu = *(*int64)(unsafe.Add(a, uint32(uZ)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Wu
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = ad
	*(*uint8)(unsafe.Add(a, uint32(s)+75)) = uint8(O7)
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = O6
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = 35
	m.StepsLeft = b - 1
	Fn2886(m, l0, s+76, s+75, s+8, s+68, s - -64, s+60)
	a = m.M
	b = m.StepsLeft
	f3 = 0
	goto av
lO:
	b0 = u7
	goto lP
lS:
	lJ = vb
	goto lT
lL:
	Pc = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = Pc + 1
	Pd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wv = int64(*(*uint32)(unsafe.Add(a, uint32(aB+Pd<<5)+4)))
	yh = Wv<<32 | x8
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = yh
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = yh
	w = 0
	Pe = m.G0
	h = Pe - 336
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 25954156
	lK = h + 56
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = lK
	Pf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = Pf
	Pg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = h + 32
	m.StepsLeft = b - 1
	Ph = Fn3185(m, Pg+240, V, ad)
	a = m.M
	b = m.StepsLeft
	if Ph == w {
		bg = w
		goto j
	}
	if fW == 1 {
		goto lU
	}
	as = 8457218
lV:
	vc = h + 36
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	Pi = *(*int32)(unsafe.Add(a, uint32(V)+104))
	if Pi == 1 {
		goto lW
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(Pq-b1) <= 6 {
		goto lX
	}
	vf = b1
lY:
	vg = vf + 7
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = vg
	if uint32(b1) <= uint32(vg) {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
l0:
	if bg == 0 {
		aX = uY
		goto d
	}
	dh = base.I64_extend_i32_u(bg) | 4294967296
	goto I
l1:
	Tu = m.G0
	gI = Tu - 16
	m.G0 = gI
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = v1
	*(*int32)(unsafe.Add(a, uint32(gI))) = b6
	m.StepsLeft = b - 1
	Tv = Fn10873(m, 8584077, gI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Tv
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Tt = *(*int32)(unsafe.Add(a, uint32(h)+136))
	switch Tt - 1 {
	case 0:
		goto l2
	case 1:
		goto l3
	default:
	}
aw:
	m.G0 = h + 336
	goto l0
lU:
	as = 8457673
	goto lV
K:
	if f4 == 0 {
		bg = w
		goto j
	}
	vj = *(*int32)(unsafe.Add(a, uint32(h)+48))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+144)))
	if vj != f5 {
		goto l4
	}
	lM = 536871024
l5:
	vo = l0 + 628
	PF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	yi = *(*int64)(unsafe.Add(a, uint32(vo+PF<<5)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = yi
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = yi
	vp = 0
	m.StepsLeft = b - 1
	PG = Fn2867(m, l0, lM, 18, h+16, vp)
	a = m.M
	b = m.StepsLeft
	if PG == vp {
		bg = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	hk = *(*int64)(unsafe.Add(a, uint32(c+112)))
	PH = *(*int32)(unsafe.Add(a, uint32(l0)))
	PI = *(*int32)(unsafe.Add(a, uint32(PH)+4))
	m.StepsLeft = b - 1
	PJ = m.T0[PI].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(PJ)+20)))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	PL = *(*int32)(unsafe.Add(a, uint32(f6)+32))
	if uint32(PL) <= 27 {
		goto l6
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if f7 == 0 {
		goto cK
	}
	lN = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	lO = (0-lN)&7 + lN
	lP = lO + 28
	PN = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	if base.B2i32(uint32(PN) < uint32(lP))|base.B2i32(uint32(lP) < uint32(lN)) != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = lP
	if lO != 0 {
		W = lO
		goto cL
	}
cK:
	m.StepsLeft = b - 1
	PO = Fn2611(m, f6, 28)
	a = m.M
	b = m.StepsLeft
	lQ = PO
l7:
	if lQ != 0 {
		W = lQ
		goto cL
	}
	PP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	PQ = 1
	*(*uint8)(unsafe.Add(a, uint32(PP)+73)) = uint8(PQ)
	bg = w
	goto j
lW:
	Pj = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(Pj) < uint32(b1+7) {
		goto l8
	}
	vd = b1
l9:
	Pm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ve = vd + Pm
	Pn = *(*int32)(unsafe.Add(a, uint32(as)+3))
	*(*int32)(unsafe.Add(a, uint32(ve)+3)) = Pn
	Po = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = Po
	Pp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = Pp + 7
	f4 = 1
	goto K
l8:
	m.StepsLeft = b - 1
	Pk = Fn1105(m, vc, 7)
	a = m.M
	b = m.StepsLeft
	if Pk != 0 {
		Pl = *(*int32)(unsafe.Add(a, uint32(V)+16))
		vd = Pl
		goto l9
	}
	f4 = 0
	goto K
lX:
	m.StepsLeft = b - 1
	Pr = Fn1106(m, vc, 7)
	a = m.M
	b = m.StepsLeft
	if Pr != 0 {
		Ps = *(*int32)(unsafe.Add(a, uint32(V)+16))
		vf = Ps
		goto lY
	}
	f4 = 0
	goto K
lZ:
	vh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if vh != 0 {
		goto ma
	}
	vi = 2
mb:
	bw = b1<<1 + vi
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(Pt)
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+2)) = uint16(Pu)
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+4)) = uint16(Pv)
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+6)) = uint16(Pw)
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+8)) = uint16(Px)
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(as)+5)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+10)) = uint16(Py)
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(as)+6)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+12)) = uint16(Pz)
	f4 = 1
	goto K
ma:
	vi = vh
	goto mb
l4:
	vk = vj - f5
	PA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vl = PA + 240
	vm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vn = *(*int32)(unsafe.Add(a, uint32(h)+44))
	PB = *(*int32)(unsafe.Add(a, uint32(h)+136))
	if PB == 1 {
		goto mc
	}
	m.StepsLeft = b - 1
	PD = Fn3179(m, vl, vm, vn+f5<<1, vk)
	a = m.M
	b = m.StepsLeft
	lL = PD
md:
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+144)))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = PE
	if lL == 0 {
		bg = w
		goto j
	}
	lM = lL
	goto l5
mc:
	m.StepsLeft = b - 1
	PC = Fn3173(m, vl, vm, vn+f5, vk)
	a = m.M
	b = m.StepsLeft
	lL = PC
	goto md
cL:
	PR = 1047
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(PR)
	PS = 4
	*(*uint8)(unsafe.Add(a, uint32(W)+24)) = uint8(PS)
	vq = 0
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = vq
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = hk
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	PU = PT & 248
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(PU)
	if PK&1 != 0 {
		goto me
	}
	vr = 34
mf:
	at = base.I32_wrap_i64(hk)
	lR = 0
	m.StepsLeft = b - 1
	n = Fn2631(m, l0, W, vq, vr, at, 1, lR, lR)
	a = m.M
	b = m.StepsLeft
	if n == lR {
		bg = w
		goto j
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	PV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(lS)+8))
	PW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = PV&-513 | PW&512
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(n)+68)))
	if vs&7 == 1 {
		goto mg
	}
	P3 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+33)))
	vx = 2
	vy = vs & 6
	if vy == 4 {
		goto mh
	}
	vz = 0
mi:
	if vy == 2 {
		goto mj
	}
	vA = vz
mk:
	vB = P3&-4 | vA | 1
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vB)
	P4 = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(P4)
	vC = vB & 65527
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vC)
	P5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P5 | 1048576
	lT = vC
ml:
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+33)))
	if P6&16 != 0 {
		goto mm
	}
	lU = 0
	vD = *(*int32)(unsafe.Add(a, uint32(lS+16)))
	if vD == lU {
		lW = lU
		goto cM
	}
	lV = vD
mn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(lV+8))))
	if P7 == 4 {
		goto mo
	}
	vE = *(*int32)(unsafe.Add(a, uint32(lV)+4))
	if vE != 0 {
		lV = vE
		goto mn
	}
	lW = lU
cM:
	f8 = lW | lT&-17
mp:
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(f8)
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+33)))
	if P8&32 != 0 {
		goto mq
	}
	lX = 0
	vF = *(*int32)(unsafe.Add(a, uint32(lS+16)))
	if vF == lX {
		lZ = lX
		goto cN
	}
	lY = vF
mr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(lY+8))))
	if Qa == 14 {
		goto ms
	}
	vG = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	if vG != 0 {
		lY = vG
		goto mr
	}
	lZ = lX
cN:
	Qb = lZ | f8&65503
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(Qb)
mt:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = h + 148
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = l0 + 16
	l4 = l0 + 948
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	Qc = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Qc
	*(*int32)(unsafe.Add(a, uint32(bx))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = au
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(au)
	Qd = *(*int32)(unsafe.Add(a, uint32(b2)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = Qd
	Qe = *(*int32)(unsafe.Add(a, uint32(b2)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = Qe
	Qf = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = Qf
	*(*int64)(unsafe.Add(a, uint32(g)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = h + 280
	vH = *(*int32)(unsafe.Add(a, uint32(b3)+440))
	*(*int32)(unsafe.Add(a, uint32(b3)+440)) = vH + 1
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = au
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = vH
	l5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if Qg&4 != 0 {
		goto mu
	}
mv:
	f9 = m.G0
	b4 = f9 + -64
	m.G0 = b4
	Qr = *(*int32)(unsafe.Add(a, uint32(g)+160))
	if Qr == -1 {
		goto mw
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(ga)))
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+4)))
	if Qt&4 != 0 {
		goto mx
	}
my:
	QO = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	vX = Fn3154(m, QO+280, ma)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = vX
	be = base.B2i32(vX != 0)
k:
	m.G0 = b4 - -64
	if be == 0 {
		ax = w
		goto e
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bx)))
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(mc)+92)))
	if QP == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(mc)+96)) = mc + 60
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	QQ = *(*int32)(unsafe.Add(a, uint32(gb)+32))
	if uint32(QQ) <= 31 {
		goto mz
	}
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if gc == 0 {
		goto cO
	}
	md = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	me = (0-md)&7 + md
	mf = me + 32
	QS = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if base.B2i32(uint32(QS) < uint32(mf))|base.B2i32(uint32(mf) < uint32(md)) != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = mf
	if me != 0 {
		av = me
		goto cP
	}
cO:
	m.StepsLeft = b - 1
	QT = Fn2611(m, gb, 32)
	a = m.M
	b = m.StepsLeft
	mg = QT
mA:
	if mg != 0 {
		av = mg
		goto cP
	}
	QU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	QV = 1
	*(*uint8)(unsafe.Add(a, uint32(QU)+73)) = uint8(QV)
	ax = w
e:
	xj = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if xj != h+280 {
		goto mB
	}
mC:
	xk = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if xk != 0 {
		goto mD
	}
mE:
	xl = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if xl != 0 {
		goto mF
	}
mG:
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if S9 != 0 {
		goto mH
	}
mI:
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if Ti != 0 {
		goto mJ
	}
mK:
	Tr = *(*int32)(unsafe.Add(a, uint32(g)))
	Ts = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(Tr))) = Ts
	bg = ax
	goto j
l6:
	m.StepsLeft = b - 1
	PM = Fn2612(m, f6, 28)
	a = m.M
	b = m.StepsLeft
	lQ = PM
	goto l7
me:
	vr = 50
	goto mf
mg:
	PX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+33)))
	PY = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+33)))
	vt = PX&-2 | PY&1
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vt)
	PZ = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+33)))
	vu = vt&-3 | PZ&2
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vu)
	P0 = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+33)))
	vv = vu&-5 | P0&4
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vv)
	P1 = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+33)))
	vw = vv&-9 | P1&8
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vw)
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+32)))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(P2)
	lT = vw
	goto ml
mh:
	vz = vx
	goto mi
mj:
	vA = vx
	goto mk
mm:
	f8 = lT | 16
	goto mp
mo:
	lW = 16
	goto cM
mq:
	P9 = f8 | 32
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(P9)
	goto mt
ms:
	lZ = 32
	goto cN
mL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
mM:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
mu:
	Qh = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+68)))
	if Qh&6656 != 512 {
		goto cQ
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(l5)+60))
	if Qi == 0 {
		goto cQ
	}
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if Qj != 0 {
		goto mM
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l6 + 20
	Qk = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Qk
	*(*int32)(unsafe.Add(a, uint32(l6)+20)) = h + 172
	Ql = *(*int32)(unsafe.Add(a, uint32(b2)+80))
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l7
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Ql
	Qm = *(*int32)(unsafe.Add(a, uint32(b2)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l7
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Qm
	vI = *(*int32)(unsafe.Add(a, uint32(b3)+444))
	vJ = 1
	*(*int32)(unsafe.Add(a, uint32(b3)+444)) = vI + vJ
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(vJ)
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l7
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = vI
cQ:
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if Qn != 0 {
		goto mL
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = l8 + 20
	Qo = *(*int32)(unsafe.Add(a, uint32(l8)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = Qo
	*(*int32)(unsafe.Add(a, uint32(l8)+20)) = h + 208
	Qp = *(*int32)(unsafe.Add(a, uint32(b2)+80))
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = l9
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = Qp
	Qq = *(*int32)(unsafe.Add(a, uint32(b2)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = l9
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = Qq
	vK = *(*int32)(unsafe.Add(a, uint32(b3)+444))
	vL = 1
	*(*int32)(unsafe.Add(a, uint32(b3)+444)) = vK + vL
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(vL)
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = l9
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = vK
	goto mv
L:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
mw:
	Qs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Qs, 133, b4)
	a = m.M
	b = m.StepsLeft
	be = 0
	goto k
mx:
	Qu = int32(*(*uint16)(unsafe.Add(a, uint32(ga)+68)))
	if Qu&6656 != 512 {
		goto cR
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(ga)+60))
	if Qv == 0 {
		goto cR
	}
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if Qw == 0 {
		goto L
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if Qx == -1 {
		goto mN
	}
	Qz = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	vM = Fn2640(m, Qz, ma)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = vM
	if vM == 0 {
		goto mO
	}
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if QA == 0 {
		goto L
	}
	vN = 0
	vO = f9 + -28
	vP = h + 172
	vQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	QB = *(*int32)(unsafe.Add(a, uint32(vQ)+60))
	QC = int32(*(*uint16)(unsafe.Add(a, uint32(vQ)+68)))
	if QC&6144 != 0 {
		goto mP
	}
	vR = QB
mQ:
	m.StepsLeft = b - 1
	Fn2725(m, vO, vP, vR)
	a = m.M
	b = m.StepsLeft
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if QD == 0 {
		goto L
	}
	vS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	QE = *(*int32)(unsafe.Add(a, uint32(vS)+60))
	QF = int32(*(*uint16)(unsafe.Add(a, uint32(vS)+68)))
	if QF&6144 != 0 {
		goto mR
	}
	vT = QE
mS:
	vU = 0
	m.StepsLeft = b - 1
	QG = Fn2726(m, vP, g, vO, vT, 5, -1, vU)
	a = m.M
	b = m.StepsLeft
	if QG == vU {
		be = vN
		goto k
	}
cR:
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if QH == 0 {
		goto L
	}
	QI = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if QI == -1 {
		goto mT
	}
	QK = *(*int32)(unsafe.Add(a, uint32(g)+68))
	QL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	QM = *(*int32)(unsafe.Add(a, uint32(QL)))
	m.StepsLeft = b - 1
	vV = Fn2640(m, QK, QM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = vV
	mb = 0
	if vV == mb {
		be = mb
		goto k
	}
	QN = *(*int32)(unsafe.Add(a, uint32(g)+100))
	m.StepsLeft = b - 1
	vW = Fn3154(m, QN+280, ma)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = vW
	if vW == 0 {
		be = mb
		goto k
	}
	goto my
mN:
	Qy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Qy, 133, f9+-48)
	a = m.M
	b = m.StepsLeft
	be = 0
	goto k
mO:
	be = 0
	goto k
mP:
	vR = vN
	goto mQ
mR:
	vT = 0
	goto mS
mT:
	QJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b4)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, QJ, 133, f9+-32)
	a = m.M
	b = m.StepsLeft
	be = 0
	goto k
cP:
	QW = 1096
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(QW)
	yj = 0
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = yj
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = yj
	*(*int64)(unsafe.Add(a, uint32(av)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = av + 16
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	QY = QX & 248
	*(*uint8)(unsafe.Add(a, uint32(av)+2)) = uint8(QY)
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = av
	b5 = l4 - 860
	QZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aV = *(*int32)(unsafe.Add(a, uint32(vo+QZ<<5)))
	by = *(*int32)(unsafe.Add(a, uint32(b5)+532))
	ae = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if uint32(by) < uint32(ae) {
		goto mU
	}
	m.StepsLeft = b - 1
	Fn10874(m, by, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mz:
	m.StepsLeft = b - 1
	QR = Fn2612(m, gb, 32)
	a = m.M
	b = m.StepsLeft
	mg = QR
	goto mA
cS:
	v1 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(v1) <= uint32(b6) {
		goto l1
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	v2 = l4 - 948
	Q6 = *(*int32)(unsafe.Add(a, uint32(v2)+92))
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6+b6<<2)))
	mm = aV - Q7
	if b6 != 0 {
		goto mV
	}
	v6 = 1073741823
	if uint32(mm-v6) < 3221225472 {
		mn = v6
		goto cT
	}
	v7 = 1073741823
	Q8 = *(*int32)(unsafe.Add(a, uint32(v2)+28))
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)+52))
	v8 = Q9 + mm
	if uint32(v7) <= uint32(v8) {
		goto mW
	}
	v9 = v8
mX:
	mn = v9
cT:
	wa = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+72)) = uint16(wa)
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = mn
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = Q5 + b6
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = wa
	*(*int64)(unsafe.Add(a, uint32(h)+320)) = 0
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Ra != 0 {
		goto cU
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bx)))
	wb = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	Rb = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(Rb)+4)))
	if Rc&7 != 0 {
		goto cV
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(gi)+96))
	if wb != Rd {
		goto cV
	}
	Re = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)+460))
	Rg = *(*int32)(unsafe.Add(a, uint32(Rf)+32))
	if Rg == 0 {
		goto cU
	}
cV:
	Rh = *(*int32)(unsafe.Add(a, uint32(wb)+24))
	Ri = *(*int32)(unsafe.Add(a, uint32(gi)+160))
	Rj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Rl = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Rl
	Ww = *(*int64)(unsafe.Add(a, uint32(h)+320))
	*(*int64)(unsafe.Add(a, uint32(h))) = Ww
	wc = 0
	m.StepsLeft = b - 1
	Rm = Fn3150(m, Rk, Rj, lM, wc, Ri, Rh, h)
	a = m.M
	b = m.StepsLeft
	if Rm == wc {
		ax = w
		goto e
	}
cU:
	Rn = m.G0
	af = Rn - 32
	m.G0 = af
	wd = l0 + 628
	Ro = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wx = *(*int64)(unsafe.Add(a, uint32(wd+Ro<<5)))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Rp = *(*int32)(unsafe.Add(a, uint32(gj)+32))
	if uint32(Rp) <= 23 {
		goto mY
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk == 0 {
		goto cW
	}
	mo = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	mp = (0-mo)&7 + mo
	mq = mp + 24
	Rr = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if base.B2i32(uint32(Rr) < uint32(mq))|base.B2i32(uint32(mq) < uint32(mo)) != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = mq
	if mp != 0 {
		aW = mp
		goto cX
	}
cW:
	m.StepsLeft = b - 1
	Rs = Fn2611(m, gj, 24)
	a = m.M
	b = m.StepsLeft
	mr = Rs
mZ:
	if mr != 0 {
		aW = mr
		goto cX
	}
	Rt = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Ru = 1
	*(*uint8)(unsafe.Add(a, uint32(Rt)+73)) = uint8(Ru)
	ms = 0
cY:
	m.G0 = af + 32
	if ms == 0 {
		ax = w
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	RH = *(*int32)(unsafe.Add(a, uint32(gl)+32))
	if uint32(RH) <= 31 {
		goto m0
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	if gm == 0 {
		goto cZ
	}
	mt = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	mu = (0-mt)&7 + mt
	mv = mu + 32
	RJ = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if base.B2i32(uint32(RJ) < uint32(mv))|base.B2i32(uint32(mv) < uint32(mt)) != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = mv
	if mu != 0 {
		N = mu
		goto c0
	}
cZ:
	m.StepsLeft = b - 1
	RK = Fn2611(m, gl, 32)
	a = m.M
	b = m.StepsLeft
	mw = RK
m1:
	if mw != 0 {
		N = mw
		goto c0
	}
	RL = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	RM = 1
	*(*uint8)(unsafe.Add(a, uint32(RL)+73)) = uint8(RM)
	ax = w
	goto e
m2:
	m.StepsLeft = b - 1
	Fn10874(m, gg, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m3:
	m.StepsLeft = b - 1
	Fn10874(m, gd, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m4:
	m.StepsLeft = b - 1
	Fn10874(m, cP, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m5:
	m.StepsLeft = b - 1
	Fn10874(m, cO, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mU:
	cN = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Q0 = *(*int32)(unsafe.Add(a, uint32(cN+by<<2)))
	if uint32(Q0) <= uint32(aV) {
		goto m6
	}
	ge = 0
m7:
	vY = ae - 2
	if uint32(vY) <= uint32(ge) {
		goto m8
	}
	gf = ge
	mh = vY
m9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = 1
	v0 = int32(uint32(mh-gf)>>(uint(vZ)%32)) + gf
	gg = v0 + vZ
	if uint32(ae) <= uint32(gg) {
		goto m2
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cN+gg<<2)))
	Q4 = base.B2i32(uint32(aV) < uint32(mi))
	if uint32(aV) < uint32(mi) {
		goto na
	}
	mj = mh
nb:
	if uint32(aV) < uint32(mi) {
		goto nc
	}
	gh = gg
nd:
	if uint32(gh) < uint32(mj) {
		gf = gh
		mh = mj
		goto m9
	}
	mk = gh
ne:
	*(*int32)(unsafe.Add(a, uint32(b5)+532)) = mk
	ml = mk
c1:
	b6 = ml
	goto cS
m6:
	cO = by + 1
	if uint32(ae) <= uint32(cO) {
		goto m5
	}
	Q1 = *(*int32)(unsafe.Add(a, uint32(cN+cO<<2)))
	if uint32(aV) < uint32(Q1) {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+532)) = cO
	cP = by + 2
	if uint32(ae) <= uint32(cP) {
		goto m4
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(cN+cP<<2)))
	if uint32(aV) < uint32(Q2) {
		ml = cO
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+532)) = cP
	gd = by + 3
	if uint32(ae) <= uint32(gd) {
		goto m3
	}
	Q3 = *(*int32)(unsafe.Add(a, uint32(cN+gd<<2)))
	if uint32(aV) < uint32(Q3) {
		ml = cP
		goto c1
	}
	ge = gd
	goto m7
nf:
	b6 = by
	goto cS
m8:
	mk = ge
	goto ne
na:
	mj = v0
	goto nb
nc:
	gh = gf
	goto nd
mV:
	v3 = 1073741823
	v4 = mm + 1
	if uint32(v3) <= uint32(v4) {
		goto ng
	}
	v5 = v4
nh:
	mn = v5
	goto cT
ng:
	v5 = v3
	goto nh
mW:
	v9 = v7
	goto mX
cX:
	Rv = 1032
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(Rv)
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aW)+20)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = cQ
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = Wx
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	Rx = Rw & 248
	*(*uint8)(unsafe.Add(a, uint32(aW)+2)) = uint8(Rx)
	Ry = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Wy = *(*int64)(unsafe.Add(a, uint32(wd+Ry<<5)))
	*(*uint8)(unsafe.Add(a, uint32(af)+27)) = uint8(cQ)
	*(*uint16)(unsafe.Add(a, uint32(af)+25)) = uint16(cQ)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = Wy
	we = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+24)) = uint8(we)
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Rz != we {
		goto ni
	}
nj:
	ms = aW
	goto cY
mY:
	m.StepsLeft = b - 1
	Rq = Fn2612(m, gj, 24)
	a = m.M
	b = m.StepsLeft
	mr = Rq
	goto mZ
ni:
	RA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	RB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	RC = *(*int32)(unsafe.Add(a, uint32(wf)+160))
	RD = *(*int32)(unsafe.Add(a, uint32(wf)+20))
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+24))
	RF = *(*int32)(unsafe.Add(a, uint32(af)+24))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = RF
	Wz = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(af))) = Wz
	m.StepsLeft = b - 1
	RG = Fn3150(m, RB, RA, ad, 1, RC, RE, af)
	a = m.M
	b = m.StepsLeft
	if RG == 0 {
		ms = cQ
		goto cY
	}
	goto nj
c0:
	RN = 1025
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(RN)
	yk = 0
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = yk
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = yk
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = N + 16
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	RP = RO & 248
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(RP)
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	RQ = m.G0
	my = RQ - 32
	m.G0 = my
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if wg != 0 {
		goto nk
	}
	RS = *(*int32)(unsafe.Add(a, uint32(mx)+20))
	if RS == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(mx)+16))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+8)))
	mz = int32(base.Ui32(int32(2107560900)) >> (uint(wh) % 32))
	wi = *(*int32)(unsafe.Add(a, uint32(cT+mz<<2)))
	if wi == 0 {
		goto t
	}
	wj = 32 - wh
	if cT != 0 {
		goto nl
	}
	wk = 0
nm:
	wl = cT + wk<<2
	if wi&-2 == 2107560900 {
		goto nn
	}
no:
	wn = -1
	wo = int32(int64(wn<<(uint(wj)%32)) ^ int64(wn))
	wp = wo & (mz + 1)
	wq = *(*int32)(unsafe.Add(a, uint32(cT+wp<<2)))
	if wq == 0 {
		goto t
	}
	mA = 2
	mB = wp
	wr = wq
np:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wr&-2 == 2107560900 {
		goto nq
	}
nr:
	wt = (mA + mB) & wo
	wu = *(*int32)(unsafe.Add(a, uint32(cT+wt<<2)))
	if wu != 0 {
		mA = mA + 1
		mB = wt
		wr = wu
		goto np
	}
t:
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+5)))
	if RY&16 != 0 {
		goto M
	}
	RZ = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+68)))
	if RZ&7 == 3 {
		goto M
	}
	gn = 1
ax:
	m.G0 = my + 32
	if gn == 0 {
		ax = w
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R2 = m.G0
	mF = R2 - 32
	m.G0 = mF
	gp = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if wg != 0 {
		goto ns
	}
	R4 = *(*int32)(unsafe.Add(a, uint32(mE)+20))
	if R4 == 0 {
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(mE)+16))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+8)))
	mG = int32(base.Ui32(int32(79752416)) >> (uint(wA) % 32))
	wB = *(*int32)(unsafe.Add(a, uint32(cV+mG<<2)))
	if wB == 0 {
		goto u
	}
	wC = 32 - wA
	if cV != 0 {
		goto nt
	}
	wD = 0
nu:
	wE = cV + wD<<2
	if wB&-2 == 79752416 {
		goto nv
	}
nw:
	wG = -1
	wH = int32(int64(wG<<(uint(wC)%32)) ^ int64(wG))
	wI = wH & (mG + 1)
	wJ = *(*int32)(unsafe.Add(a, uint32(cV+wI<<2)))
	if wJ == 0 {
		goto u
	}
	mH = 2
	mI = wI
	wK = wJ
nx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wK&-2 == 79752416 {
		goto ny
	}
nz:
	wM = (mH + mI) & wH
	wN = *(*int32)(unsafe.Add(a, uint32(cV+wM<<2)))
	if wN != 0 {
		mH = mH + 1
		mI = wM
		wK = wN
		goto nx
	}
u:
	Sa = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+5)))
	if Sa&16 != 0 {
		goto ay
	}
	gq = 1
az:
	m.G0 = mF + 32
	if gq == 0 {
		ax = w
		goto e
	}
	Sd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wT = *(*int32)(unsafe.Add(a, uint32(Sd)+96))
	Se = 7
	mL = 0
	Sf = m.G0
	cW = Sf - 16
	m.G0 = cW
	m.StepsLeft = b - 1
	Sg = Fn2617(m, l0, wT)
	a = m.M
	b = m.StepsLeft
	if Sg == mL {
		bf = mL
		goto aA
	}
	m.StepsLeft = b - 1
	Fn2678(m, cW+8, l0, wT)
	a = m.M
	b = m.StepsLeft
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+12)))
	if Sh == 0 {
		bf = mL
		goto aA
	}
	Si = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Sj = *(*int32)(unsafe.Add(a, uint32(gr)+32))
	if uint32(Sj) <= 27 {
		goto nA
	}
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if gs == 0 {
		goto c2
	}
	mM = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	mN = (0-mM)&7 + mM
	mO = mN + 28
	Sl = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	if base.B2i32(uint32(Sl) < uint32(mO))|base.B2i32(uint32(mO) < uint32(mM)) != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = mO
	if mN != 0 {
		aw = mN
		goto c3
	}
c2:
	m.StepsLeft = b - 1
	Sm = Fn2611(m, gr, 28)
	a = m.M
	b = m.StepsLeft
	mP = Sm
nB:
	if mP != 0 {
		aw = mP
		goto c3
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	So = 1
	*(*uint8)(unsafe.Add(a, uint32(Sn)+73)) = uint8(So)
	bf = 0
aA:
	m.G0 = cW + 16
	if bf == 0 {
		ax = w
		goto e
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Ss
	wU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = wU
	cX = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = wU
	St = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	*(*int32)(unsafe.Add(a, uint32(St))) = bf
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = bf + 12
	Su = *(*int32)(unsafe.Add(a, uint32(cX)+24))
	wV = 1
	*(*int32)(unsafe.Add(a, uint32(cX)+24)) = Su + wV
	*(*int32)(unsafe.Add(a, uint32(h)+332)) = wV
	wW = h + 332
	wX = l0 + 952
	b7 = wX - 864
	bz = *(*int32)(unsafe.Add(a, uint32(b7)+532))
	ag = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if uint32(bz) < uint32(ag) {
		goto nC
	}
	m.StepsLeft = b - 1
	Fn10874(m, bz, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m0:
	m.StepsLeft = b - 1
	RI = Fn2612(m, gl, 32)
	a = m.M
	b = m.StepsLeft
	mw = RI
	goto m1
nD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
M:
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+92)))
	if R0 == 0 {
		goto nD
	}
	ww = my + 4
	wx = cR + 60
	wy = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, ww, wx, wy)
	a = m.M
	b = m.StepsLeft
	wz = 0
	m.StepsLeft = b - 1
	mD = Fn2726(m, wx, cR, ww, wy, 3, -1, wz)
	a = m.M
	b = m.StepsLeft
	if mD == wz {
		gn = mD
		goto ax
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = R1 | 131072
	gn = mD
	goto ax
nk:
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+6)))
	if RR&2 != 0 {
		goto M
	}
	gn = 1
	goto ax
nl:
	wk = int32(1) << (uint(wj) % 32)
	goto nm
c4:
	wv = *(*int32)(unsafe.Add(a, uint32(mC)+12))
	if wv == 0 {
		goto t
	}
	RV = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	RW = *(*int32)(unsafe.Add(a, uint32(RV+wv<<3-8)))
	RX = *(*int32)(unsafe.Add(a, uint32(cR)+160))
	if uint32(RX) <= uint32(RW) {
		goto M
	}
	goto t
nn:
	wm = wl + mz*84
	RT = *(*int32)(unsafe.Add(a, uint32(wm)))
	if RT == 536871021 {
		mC = wm
		goto c4
	}
	goto no
nq:
	ws = wl + mB*84
	RU = *(*int32)(unsafe.Add(a, uint32(ws)))
	if RU == 536871021 {
		mC = ws
		goto c4
	}
	goto nr
nE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+92)))
	if Sb == 0 {
		goto nE
	}
	wP = mF + 4
	wQ = cU + 60
	wR = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, wP, wQ, wR)
	a = m.M
	b = m.StepsLeft
	wS = 0
	m.StepsLeft = b - 1
	mK = Fn2726(m, wQ, cU, wP, wR, 3, -1, wS)
	a = m.M
	b = m.StepsLeft
	if mK == wS {
		gq = mK
		goto az
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = Sc | 536870912
	gq = mK
	goto az
ns:
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+7)))
	if R3&32 != 0 {
		goto ay
	}
	gq = 1
	goto az
nt:
	wD = int32(1) << (uint(wC) % 32)
	goto nu
c5:
	wO = *(*int32)(unsafe.Add(a, uint32(mJ)+12))
	if wO == 0 {
		goto u
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(mJ)+8))
	R8 = *(*int32)(unsafe.Add(a, uint32(R7+wO<<3-8)))
	R9 = *(*int32)(unsafe.Add(a, uint32(cU)+160))
	if uint32(R9) <= uint32(R8) {
		goto ay
	}
	goto u
nv:
	wF = wE + mG*84
	R5 = *(*int32)(unsafe.Add(a, uint32(wF)))
	if R5 == 536871017 {
		mJ = wF
		goto c5
	}
	goto nw
ny:
	wL = wE + mI*84
	R6 = *(*int32)(unsafe.Add(a, uint32(wL)))
	if R6 == 536871017 {
		mJ = wL
		goto c5
	}
	goto nz
c3:
	Sp = 1077
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(Sp)
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	Sr = Sq & 248
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(Sr)
	WA = *(*int64)(unsafe.Add(a, uint32(N)+4))
	*(*uint8)(unsafe.Add(a, uint32(aw)+24)) = uint8(Se)
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = Si
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = WA
	bf = aw
	goto aA
nA:
	m.StepsLeft = b - 1
	Sk = Fn2612(m, gr, 28)
	a = m.M
	b = m.StepsLeft
	mP = Sk
	goto nB
c6:
	gy = wX - 952
	SA = *(*int32)(unsafe.Add(a, uint32(gy)+616))
	*(*int32)(unsafe.Add(a, uint32(h+320))) = b8 + SA
	w1 = *(*int32)(unsafe.Add(a, uint32(gy)+96))
	if uint32(b8) < uint32(w1) {
		goto nF
	}
	SF = m.G0
	gz = SF - 16
	m.G0 = gz
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = w1
	*(*int32)(unsafe.Add(a, uint32(gz))) = b8
	m.StepsLeft = b - 1
	SG = Fn10873(m, 8584077, gz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = SG
	base.Wasm_trap_unreachable()
	for {
	}
nG:
	m.StepsLeft = b - 1
	Fn10874(m, gw, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nH:
	m.StepsLeft = b - 1
	Fn10874(m, gt, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nI:
	m.StepsLeft = b - 1
	Fn10874(m, c0, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nJ:
	m.StepsLeft = b - 1
	Fn10874(m, cZ, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nC:
	cY = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	Sv = *(*int32)(unsafe.Add(a, uint32(cY+bz<<2)))
	if uint32(Sv) <= uint32(at) {
		goto nK
	}
	gu = 0
nL:
	wY = ag - 2
	if uint32(wY) <= uint32(gu) {
		goto nM
	}
	gv = gu
	mQ = wY
nN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = 1
	w0 = int32(uint32(mQ-gv)>>(uint(wZ)%32)) + gv
	gw = w0 + wZ
	if uint32(ag) <= uint32(gw) {
		goto nG
	}
	mR = *(*int32)(unsafe.Add(a, uint32(cY+gw<<2)))
	Sz = base.B2i32(uint32(at) < uint32(mR))
	if uint32(at) < uint32(mR) {
		goto nO
	}
	mS = mQ
nP:
	if uint32(at) < uint32(mR) {
		goto nQ
	}
	gx = gw
nR:
	if uint32(gx) < uint32(mS) {
		gv = gx
		mQ = mS
		goto nN
	}
	mT = gx
nS:
	*(*int32)(unsafe.Add(a, uint32(b7)+532)) = mT
	mU = mT
c7:
	b8 = mU
	goto c6
nK:
	cZ = bz + 1
	if uint32(ag) <= uint32(cZ) {
		goto nJ
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(cY+cZ<<2)))
	if uint32(at) < uint32(Sw) {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+532)) = cZ
	c0 = bz + 2
	if uint32(ag) <= uint32(c0) {
		goto nI
	}
	Sx = *(*int32)(unsafe.Add(a, uint32(cY+c0<<2)))
	if uint32(at) < uint32(Sx) {
		mU = cZ
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+532)) = c0
	gt = bz + 3
	if uint32(ag) <= uint32(gt) {
		goto nH
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(cY+gt<<2)))
	if uint32(at) < uint32(Sy) {
		mU = c0
		goto c7
	}
	gu = gt
	goto nL
nT:
	b8 = bz
	goto c6
nM:
	mT = gu
	goto nS
nO:
	mS = w0
	goto nP
nQ:
	gx = gv
	goto nR
c8:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	SH = *(*int32)(unsafe.Add(a, uint32(h)+332))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = SH
	SI = *(*int32)(unsafe.Add(a, uint32(h)+320))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = SI
	SJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+4))
	if SK == 0 {
		goto nU
	}
nV:
	xa = 0
	m.StepsLeft = b - 1
	SM = Fn2722(m, l0, xa)
	a = m.M
	b = m.StepsLeft
	if SM == xa {
		ax = w
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+164)))
	if SN != 1 {
		gA = c1
		goto aB
	}
	xb = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	SO = int32(*(*uint8)(unsafe.Add(a, uint32(xb)+4)))
	if SO&4 == 0 {
		gA = c1
		goto aB
	}
	SP = int32(*(*uint16)(unsafe.Add(a, uint32(xb)+68)))
	if SP&7 != 1 {
		gA = c1
		goto aB
	}
	SQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+164)) = uint8(SQ)
	SR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gA = SR
aB:
	SS = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+64))
	xc = *(*int32)(unsafe.Add(a, uint32(aU)+124))
	SU = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if xc == SU {
		goto nW
	}
	xd = xc
nX:
	SX = *(*int32)(unsafe.Add(a, uint32(aU)+120))
	*(*int32)(unsafe.Add(a, uint32(SX+xd<<2))) = ST
	SY = *(*int32)(unsafe.Add(a, uint32(aU)+124))
	*(*int32)(unsafe.Add(a, uint32(aU)+124)) = SY + 1
	gB = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	SZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xe = *(*int32)(unsafe.Add(a, uint32(SZ)+8))
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+4))
	if xf&4096 != 0 {
		goto nY
	}
	xg = xf
nZ:
	if xg&2048 != 0 {
		goto n0
	}
n1:
	xh = 1
n2:
	if xh != 0 {
		goto n3
	}
	xi = 0
n4:
	ax = xi
	goto e
nF:
	SB = *(*int32)(unsafe.Add(a, uint32(gy)+92))
	SC = *(*int32)(unsafe.Add(a, uint32(SB+b8<<2)))
	mV = at - SC
	if b8 != 0 {
		goto n5
	}
	if 3221225472 <= uint32(mV-1073741823) {
		goto n6
	}
	w8 = 1073741823
n7:
	*(*int32)(unsafe.Add(a, uint32(wW))) = w8
	goto c8
n5:
	w2 = 1073741823
	w3 = mV + 1
	if uint32(w2) <= uint32(w3) {
		goto n8
	}
	w4 = w3
n9:
	*(*int32)(unsafe.Add(a, uint32(wW))) = w4
	goto c8
n8:
	w4 = w2
	goto n9
n6:
	w5 = 1073741823
	SD = *(*int32)(unsafe.Add(a, uint32(gy)+28))
	SE = *(*int32)(unsafe.Add(a, uint32(SD)+52))
	w6 = SE + mV
	if uint32(w5) <= uint32(w6) {
		goto oa
	}
	w7 = w6
ob:
	w8 = w7
	goto n7
oa:
	w7 = w5
	goto ob
nU:
	SL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w9 = *(*int32)(unsafe.Add(a, uint32(l0+SL<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w9
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w9
	goto nV
nW:
	m.StepsLeft = b - 1
	SV = Fn2724(m, aU+116)
	a = m.M
	b = m.StepsLeft
	if SV != 0 {
		SW = *(*int32)(unsafe.Add(a, uint32(aU)+124))
		xd = SW
		goto nX
	}
	xh = 0
	goto n2
nY:
	S0 = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = S0 | 4096
	S1 = *(*int32)(unsafe.Add(a, uint32(xe)+4))
	xg = S1
	goto nZ
n0:
	S2 = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = S2 | 2048
	goto n1
n3:
	xi = W
	goto n4
mB:
	m.StepsLeft = b - 1
	Fn1062(m, xj)
	a = m.M
	b = m.StepsLeft
	goto mC
mD:
	gC = *(*int32)(unsafe.Add(a, uint32(g)+108))
	S3 = *(*int32)(unsafe.Add(a, uint32(gC)+420))
	S4 = *(*int32)(unsafe.Add(a, uint32(gC)+424))
	*(*int32)(unsafe.Add(a, uint32(S3+S4<<2))) = xk
	S5 = *(*int32)(unsafe.Add(a, uint32(gC)+424))
	*(*int32)(unsafe.Add(a, uint32(gC)+424)) = S5 + 1
	goto mE
mF:
	gD = *(*int32)(unsafe.Add(a, uint32(g)+100))
	S6 = *(*int32)(unsafe.Add(a, uint32(gD)+420))
	S7 = *(*int32)(unsafe.Add(a, uint32(gD)+424))
	*(*int32)(unsafe.Add(a, uint32(S6+S7<<2))) = xl
	S8 = *(*int32)(unsafe.Add(a, uint32(gD)+424))
	*(*int32)(unsafe.Add(a, uint32(gD)+424)) = S8 + 1
	goto mG
mH:
	xm = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if xm != 0 {
		goto oc
	}
od:
	xn = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if xn != 0 {
		goto oe
	}
of:
	Tg = *(*int32)(unsafe.Add(a, uint32(g)+60))
	Th = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(Tg))) = Th
	goto mI
oc:
	gE = *(*int32)(unsafe.Add(a, uint32(g)+76))
	Ta = *(*int32)(unsafe.Add(a, uint32(gE)+700))
	Tb = *(*int32)(unsafe.Add(a, uint32(gE)+704))
	*(*int32)(unsafe.Add(a, uint32(Ta+Tb<<2))) = xm
	Tc = *(*int32)(unsafe.Add(a, uint32(gE)+704))
	*(*int32)(unsafe.Add(a, uint32(gE)+704)) = Tc + 1
	goto od
oe:
	gF = *(*int32)(unsafe.Add(a, uint32(g)+68))
	Td = *(*int32)(unsafe.Add(a, uint32(gF)+140))
	Te = *(*int32)(unsafe.Add(a, uint32(gF)+144))
	*(*int32)(unsafe.Add(a, uint32(Td+Te<<2))) = xn
	Tf = *(*int32)(unsafe.Add(a, uint32(gF)+144))
	*(*int32)(unsafe.Add(a, uint32(gF)+144)) = Tf + 1
	goto of
mJ:
	xo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if xo != 0 {
		goto og
	}
oh:
	xp = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if xp != 0 {
		goto oi
	}
oj:
	Tp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Tq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(Tp))) = Tq
	goto mK
og:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+40))
	Tj = *(*int32)(unsafe.Add(a, uint32(gG)+700))
	Tk = *(*int32)(unsafe.Add(a, uint32(gG)+704))
	*(*int32)(unsafe.Add(a, uint32(Tj+Tk<<2))) = xo
	Tl = *(*int32)(unsafe.Add(a, uint32(gG)+704))
	*(*int32)(unsafe.Add(a, uint32(gG)+704)) = Tl + 1
	goto oh
oi:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+32))
	Tm = *(*int32)(unsafe.Add(a, uint32(gH)+140))
	Tn = *(*int32)(unsafe.Add(a, uint32(gH)+144))
	*(*int32)(unsafe.Add(a, uint32(Tm+Tn<<2))) = xp
	To = *(*int32)(unsafe.Add(a, uint32(gH)+144))
	*(*int32)(unsafe.Add(a, uint32(gH)+144)) = To + 1
	goto oj
c9:
	m.StepsLeft = b - 1
	Fn1062(m, xs)
	a = m.M
	b = m.StepsLeft
	goto aw
l3:
	xr = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if xr == lK {
		goto aw
	}
	xs = xr
	goto c9
l2:
	xq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if xq != lK {
		xs = xq
		goto c9
	}
	goto aw
lE:
	if xv != 1047 {
		goto ar
	}
	xw = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(xw)+69)))
	if Tx&24 != 0 {
		goto cH
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(xw)+60))
	if Ty == 0 {
		goto cH
	}
	goto ar
da:
	TO = *(*int32)(unsafe.Add(a, uint32(aC)))
	TP = 1
	*(*uint8)(unsafe.Add(a, uint32(TO)+73)) = uint8(TP)
	c2 = 0
	goto lH
lF:
	xx = *(*int32)(unsafe.Add(a, uint32(xu)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	TD = *(*int32)(unsafe.Add(a, uint32(gJ)+32))
	if uint32(TD) <= 35 {
		goto ok
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if gK == 0 {
		goto db
	}
	mW = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	mX = (0-mW)&7 + mW
	mY = mX + 36
	TF = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	if base.B2i32(uint32(TF) < uint32(mY))|base.B2i32(uint32(mY) < uint32(mW)) != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(gK)+4)) = mY
	if mX != 0 {
		H = mX
		gN = xx
		goto at
	}
db:
	m.StepsLeft = b - 1
	TG = Fn2611(m, gJ, 36)
	a = m.M
	b = m.StepsLeft
	mZ = TG
ol:
	if mZ != 0 {
		H = mZ
		gN = xx
		goto at
	}
	goto da
ok:
	m.StepsLeft = b - 1
	TE = Fn2612(m, gJ, 36)
	a = m.M
	b = m.StepsLeft
	mZ = TE
	goto ol
dc:
	if m3 != 0 {
		H = m3
		gN = 0
		goto at
	}
	goto da
lG:
	m.StepsLeft = b - 1
	TI = Fn2612(m, gL, 36)
	a = m.M
	b = m.StepsLeft
	m3 = TI
	goto dc
as:
	m.StepsLeft = b - 1
	TK = Fn2611(m, gL, 36)
	a = m.M
	b = m.StepsLeft
	m3 = TK
	goto dc
lI:
	X = c + 540
	TR = 2
	m4 = 0
	TS = m.G0
	c3 = TS - 16
	m.G0 = c3
	m.StepsLeft = b - 1
	TT = Fn2617(m, l0, X)
	a = m.M
	b = m.StepsLeft
	if TT == m4 {
		c4 = m4
		goto aC
	}
	m.StepsLeft = b - 1
	Fn2678(m, c3+8, l0, X)
	a = m.M
	b = m.StepsLeft
	TU = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+12)))
	if TU == 0 {
		c4 = m4
		goto aC
	}
	TV = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	TW = *(*int32)(unsafe.Add(a, uint32(gO)+32))
	if uint32(TW) <= 27 {
		goto om
	}
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	if gP == 0 {
		goto dd
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	m6 = (0-m5)&7 + m5
	m7 = m6 + 28
	TY = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if base.B2i32(uint32(TY) < uint32(m7))|base.B2i32(uint32(m7) < uint32(m5)) != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(gP)+4)) = m7
	if m6 != 0 {
		ay = m6
		goto de
	}
dd:
	m.StepsLeft = b - 1
	TZ = Fn2611(m, gO, 28)
	a = m.M
	b = m.StepsLeft
	m8 = TZ
on:
	if m8 != 0 {
		ay = m8
		goto de
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	T2 = 1
	*(*uint8)(unsafe.Add(a, uint32(T1)+73)) = uint8(T2)
	c4 = 0
aC:
	m.G0 = c3 + 16
	if c4 == 0 {
		aX = xt
		goto d
	}
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+32)))
	if T6 != 0 {
		goto oo
	}
op:
	gS = c4
	goto lJ
de:
	T3 = 1077
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(T3)
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	T5 = T4 & 248
	*(*uint8)(unsafe.Add(a, uint32(ay)+2)) = uint8(T5)
	WD = *(*int64)(unsafe.Add(a, uint32(c2)+4))
	*(*uint8)(unsafe.Add(a, uint32(ay)+24)) = uint8(TR)
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = c2
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = TV
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = WD
	c4 = ay
	goto aC
om:
	m.StepsLeft = b - 1
	TX = Fn2612(m, gO, 28)
	a = m.M
	b = m.StepsLeft
	m8 = TX
	goto on
oo:
	xy = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if xy != 0 {
		goto oq
	}
or:
	xz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if xz != 0 {
		goto os
	}
ot:
	Ud = *(*int32)(unsafe.Add(a, uint32(X)))
	Ue = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(Ud))) = Ue
	Uf = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+32)) = uint8(Uf)
	goto op
oq:
	gQ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	T7 = *(*int32)(unsafe.Add(a, uint32(gQ)+700))
	T8 = *(*int32)(unsafe.Add(a, uint32(gQ)+704))
	*(*int32)(unsafe.Add(a, uint32(T7+T8<<2))) = xy
	T9 = *(*int32)(unsafe.Add(a, uint32(gQ)+704))
	*(*int32)(unsafe.Add(a, uint32(gQ)+704)) = T9 + 1
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 0
	goto or
os:
	gR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Ua = *(*int32)(unsafe.Add(a, uint32(gR)+140))
	Ub = *(*int32)(unsafe.Add(a, uint32(gR)+144))
	*(*int32)(unsafe.Add(a, uint32(Ua+Ub<<2))) = xz
	Uc = *(*int32)(unsafe.Add(a, uint32(gR)+144))
	*(*int32)(unsafe.Add(a, uint32(gR)+144)) = Uc + 1
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	goto ot
lr:
	xB = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if xB != 0 {
		goto ou
	}
ov:
	xC = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if xC != 0 {
		goto ow
	}
ox:
	Uq = *(*int32)(unsafe.Add(a, uint32(c)+540))
	Ur = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(Uq))) = Ur
	goto ls
ou:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+556))
	Uk = *(*int32)(unsafe.Add(a, uint32(gT)+700))
	Ul = *(*int32)(unsafe.Add(a, uint32(gT)+704))
	*(*int32)(unsafe.Add(a, uint32(Uk+Ul<<2))) = xB
	Um = *(*int32)(unsafe.Add(a, uint32(gT)+704))
	*(*int32)(unsafe.Add(a, uint32(gT)+704)) = Um + 1
	goto ov
ow:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+548))
	Un = *(*int32)(unsafe.Add(a, uint32(gU)+140))
	Uo = *(*int32)(unsafe.Add(a, uint32(gU)+144))
	*(*int32)(unsafe.Add(a, uint32(Un+Uo<<2))) = xC
	Up = *(*int32)(unsafe.Add(a, uint32(gU)+144))
	*(*int32)(unsafe.Add(a, uint32(gU)+144)) = Up + 1
	goto ox
ew:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+236))
	Us = *(*int32)(unsafe.Add(a, uint32(gW)+700))
	Ut = *(*int32)(unsafe.Add(a, uint32(gW)+704))
	*(*int32)(unsafe.Add(a, uint32(Us+Ut<<2))) = xE
	Uu = *(*int32)(unsafe.Add(a, uint32(gW)+704))
	*(*int32)(unsafe.Add(a, uint32(gW)+704)) = Uu + 1
	goto ex
ey:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+228))
	Uv = *(*int32)(unsafe.Add(a, uint32(gX)+140))
	Uw = *(*int32)(unsafe.Add(a, uint32(gX)+144))
	*(*int32)(unsafe.Add(a, uint32(Uv+Uw<<2))) = xF
	Ux = *(*int32)(unsafe.Add(a, uint32(gX)+144))
	*(*int32)(unsafe.Add(a, uint32(gX)+144)) = Ux + 1
	goto ez
eA:
	xG = 0
	c9 = xG
	da = O
	db = xG
	goto V
U:
	c9 = nl
	da = O
	db = 0
	goto V
eB:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = x
	na = 0
	m.StepsLeft = b - 1
	UD = Fn2867(m, l0, 536871020, 4, c+72, na)
	a = m.M
	b = m.StepsLeft
	if UD == na {
		nl = na
		goto U
	}
	goto eC
eD:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = x
	nb = 0
	m.StepsLeft = b - 1
	UF = Fn2867(m, l0, 536871019, 4, c - -64, nb)
	a = m.M
	b = m.StepsLeft
	if UF == nb {
		nl = nb
		goto U
	}
	goto eE
aU:
	xK = c + 440
	UR = 2
	ng = 0
	US = m.G0
	c7 = US - 16
	m.G0 = c7
	m.StepsLeft = b - 1
	UT = Fn2617(m, l0, xK)
	a = m.M
	b = m.StepsLeft
	if UT == ng {
		c8 = ng
		goto aD
	}
	m.StepsLeft = b - 1
	Fn2678(m, c7+8, l0, xK)
	a = m.M
	b = m.StepsLeft
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+12)))
	if UU == 0 {
		c8 = ng
		goto aD
	}
	UV = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	UW = *(*int32)(unsafe.Add(a, uint32(g2)+32))
	if uint32(UW) <= 27 {
		goto oy
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 == 0 {
		goto df
	}
	nh = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	ni = (0-nh)&7 + nh
	nj = ni + 28
	UY = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	if base.B2i32(uint32(UY) < uint32(nj))|base.B2i32(uint32(nj) < uint32(nh)) != 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = nj
	if ni != 0 {
		az = ni
		goto dg
	}
df:
	m.StepsLeft = b - 1
	UZ = Fn2611(m, g2, 28)
	a = m.M
	b = m.StepsLeft
	nk = UZ
oz:
	if nk != 0 {
		az = nk
		goto dg
	}
	U0 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	U1 = 1
	*(*uint8)(unsafe.Add(a, uint32(U0)+73)) = uint8(U1)
	c8 = 0
aD:
	m.G0 = c7 + 16
	c9 = c8
	da = xJ
	db = base.B2i32(c8 != 0)
	goto V
eF:
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	UH = *(*int32)(unsafe.Add(a, uint32(xH)+168))
	*(*int32)(unsafe.Add(a, uint32(xH)+168)) = UH + 1
	goto eG
aW:
	UO = 1030
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(UO)
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	UQ = UP & 248
	*(*uint8)(unsafe.Add(a, uint32(aY)+2)) = uint8(UQ)
	WE = *(*int64)(unsafe.Add(a, uint32(c+48)))
	xI = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+20)) = uint8(xI)
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = xI
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = WE
	g1 = aY
	goto eJ
eH:
	m.StepsLeft = b - 1
	UJ = Fn2612(m, gZ, 24)
	a = m.M
	b = m.StepsLeft
	nf = UJ
	goto eI
dg:
	U2 = 1077
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(U2)
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	U4 = U3 & 248
	*(*uint8)(unsafe.Add(a, uint32(az)+2)) = uint8(U4)
	WF = *(*int64)(unsafe.Add(a, uint32(gV)+4))
	*(*uint8)(unsafe.Add(a, uint32(az)+24)) = uint8(UR)
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = gV
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = UV
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = WF
	c8 = az
	goto aD
oy:
	m.StepsLeft = b - 1
	UX = Fn2612(m, g2, 28)
	a = m.M
	b = m.StepsLeft
	nk = UX
	goto oz
dL:
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+456))
	U5 = *(*int32)(unsafe.Add(a, uint32(g7)+700))
	U6 = *(*int32)(unsafe.Add(a, uint32(g7)+704))
	*(*int32)(unsafe.Add(a, uint32(U5+U6<<2))) = xN
	U7 = *(*int32)(unsafe.Add(a, uint32(g7)+704))
	*(*int32)(unsafe.Add(a, uint32(g7)+704)) = U7 + 1
	goto dM
dN:
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+448))
	U8 = *(*int32)(unsafe.Add(a, uint32(g8)+140))
	U9 = *(*int32)(unsafe.Add(a, uint32(g8)+144))
	*(*int32)(unsafe.Add(a, uint32(U8+U9<<2))) = xO
	Va = *(*int32)(unsafe.Add(a, uint32(g8)+144))
	*(*int32)(unsafe.Add(a, uint32(g8)+144)) = Va + 1
	goto dO
dh:
	Vz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xV = *(*int32)(unsafe.Add(a, uint32(Vz)+8))
	VA = int32(*(*uint16)(unsafe.Add(a, uint32(xV)+33)))
	VB = VA&65471 | nG&64
	*(*uint16)(unsafe.Add(a, uint32(xV)+33)) = uint16(VB)
	if dm != 0 {
		goto aE
	}
	xW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(xW)+40)))
	if VC != 1 {
		goto aE
	}
	VD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+272)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(o)+264)) = VD
	xX = o + 280
	*(*int32)(unsafe.Add(a, uint32(o)+268)) = xX
	he = 0
	m.StepsLeft = b - 1
	xY = Fn3152(m, xW, o+264)
	a = m.M
	b = m.StepsLeft
	hf = *(*int32)(unsafe.Add(a, uint32(o)+268))
	xZ = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if base.B2i32(xY == he)|base.B2i32(xZ == he) == he {
		goto oA
	}
	x0 = he
	x1 = dc
oB:
	if xX != hf {
		goto oC
	}
oD:
	hg = 0
	if xY == hg {
		a1 = hg
		goto f
	}
	if xZ == 0 {
		goto aE
	}
	VG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	nv = Fn3183(m, VG+240, x0)
	a = m.M
	b = m.StepsLeft
	if nv == 0 {
		goto oE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = nv
	m.StepsLeft = b - 1
	Fn2623(m, l0, x1, 229, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, nv)
	a = m.M
	b = m.StepsLeft
	a1 = hg
	goto f
dP:
	xU = 0
	goto dh
dQ:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(o)+160)) = x
	xQ = 0
	m.StepsLeft = b - 1
	Vf = Fn2867(m, l0, P, 8, o+24, xQ)
	a = m.M
	b = m.StepsLeft
	if Vf == xQ {
		a1 = g9
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(o)+152)) = x
	if P == 536870925 {
		goto oF
	}
oG:
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Vh = *(*int32)(unsafe.Add(a, uint32(ha)+32))
	if uint32(Vh) <= 23 {
		goto oH
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	if hb == 0 {
		goto di
	}
	nm = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	nn = (0-nm)&7 + nm
	no = nn + 24
	Vj = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	if base.B2i32(uint32(Vj) < uint32(no))|base.B2i32(uint32(no) < uint32(nm)) != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = no
	if nn != 0 {
		aZ = nn
		goto dj
	}
di:
	m.StepsLeft = b - 1
	Vk = Fn2611(m, ha, 24)
	a = m.M
	b = m.StepsLeft
	np = Vk
oI:
	if np != 0 {
		aZ = np
		goto dj
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Vm = 1
	*(*uint8)(unsafe.Add(a, uint32(Vl)+73)) = uint8(Vm)
	nq = 0
oJ:
	if nq == 0 {
		a1 = g9
		goto f
	}
	xT = nq
	goto dR
oF:
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Vg = *(*int32)(unsafe.Add(a, uint32(xR)+168))
	*(*int32)(unsafe.Add(a, uint32(xR)+168)) = Vg + 1
	goto oG
dj:
	Vn = 1030
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(Vn)
	Vo = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	Vp = Vo & 248
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2)) = uint8(Vp)
	WG = *(*int64)(unsafe.Add(a, uint32(o+16)))
	xS = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+20)) = uint8(xS)
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = xS
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = WG
	nq = aZ
	goto oJ
oH:
	m.StepsLeft = b - 1
	Vi = Fn2612(m, ha, 24)
	a = m.M
	b = m.StepsLeft
	np = Vi
	goto oI
aL:
	Vw = 1106
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(Vw)
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = dc
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = xT
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = x
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+2)))
	Vy = Vx & 248
	*(*uint8)(unsafe.Add(a, uint32(a0)+2)) = uint8(Vy)
	xU = a0
	goto dh
dS:
	m.StepsLeft = b - 1
	Vr = Fn2612(m, hc, 24)
	a = m.M
	b = m.StepsLeft
	nu = Vr
	goto dT
aE:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	VJ = *(*int32)(unsafe.Add(a, uint32(hh)+32))
	if uint32(VJ) <= 27 {
		goto oK
	}
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	if hi == 0 {
		goto dk
	}
	nw = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	nx = (0-nw)&7 + nw
	ny = nx + 28
	VL = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	if base.B2i32(uint32(VL) < uint32(ny))|base.B2i32(uint32(ny) < uint32(nw)) != 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = ny
	if nx != 0 {
		aA = nx
		goto dl
	}
dk:
	m.StepsLeft = b - 1
	VM = Fn2611(m, hh, 28)
	a = m.M
	b = m.StepsLeft
	nz = VM
oL:
	if nz != 0 {
		aA = nz
		goto dl
	}
	VN = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	VO = 1
	*(*uint8)(unsafe.Add(a, uint32(VN)+73)) = uint8(VO)
	a1 = 0
	goto f
oA:
	VE = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	VF = *(*int32)(unsafe.Add(a, uint32(hf)))
	x0 = VF
	x1 = VE
	goto oB
oC:
	m.StepsLeft = b - 1
	Fn1062(m, hf)
	a = m.M
	b = m.StepsLeft
	goto oD
oE:
	VH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	VI = 1
	*(*uint8)(unsafe.Add(a, uint32(VH)+73)) = uint8(VI)
	a1 = hg
	goto f
dl:
	VP = 1099
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(VP)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = g5
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = g6
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = xU
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = hm | x2&4294967295
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	VR = VQ & 248
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(VR)
	a1 = aA
	goto f
oK:
	m.StepsLeft = b - 1
	VK = Fn2612(m, hh, 28)
	a = m.M
	b = m.StepsLeft
	nz = VK
	goto oL
}
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, z8, j, lV, lW, lX, lY, z9, ga, Aa, lZ, bc, gb, Ab, gc, gd int32
	var l4, l5, l6, l7, cW, cX, Ac, l8, Ad, ge, l9, ma, mb, mc, cY, cZ int32
	var Ae, md, eg, c0, eh, Af, me, Ag, Ah, mf, Ai, mg, ei, mh, mi, mj int32
	var mk, Aj, ml, Ak, mm, mn, Al, f, bt, mo, Am, An, c1, mp, h, mq int32
	var mr, ms, Ao, gf, Ap, gg, Aq, aj, bd, Ar, bu, gh, c2, As, At, Au int32
	var mt, c3, mu, Av, Aw, ej, bv, gi, Ax, mv, Ay, Az, mw, AA, mx, ek int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, AB, AC, el, bw, gj, AD, mH int32
	var AE, AF, mI, AG, mJ, em, mK, mL, mM, mN, mO, mP, mQ, en, AH, mR int32
	var AI, AJ, mS, mT, mU, AK, eo, AL, mV, gk, mW, mX, AM, ep, AN, ak int32
	var gl, mY, mZ, AO, U, m0, ay, az, m1, m2, m3, AP, AQ, m4, gm, AR int32
	var AS, AT, m5, m6, m7, m8, AU, m9, AV, AW, AX, eq, AY, AZ, A0, na int32
	var nb, aA, A1, nc, nd, A2, ne, bx, A3, J, A4, A5, nf, A6, A7, A8 int32
	var gn, ng, nh, A9, Ba, ni, Bb, nj, c4, er, Bc, gp, Bd, Be, Bf, Bg int32
	var Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, nk, nl, Bp, Bq, Br, Bs, Bt, Bu int32
	var Bv, nm, Bw, Bx, nn, By, k, Bz, no, BA, np, gq, BB, BC, BD, BE int32
	var BF, BG, BH, es, gr, n, by, BI, BJ, gs, nq, BK, BL, nr, gt, ns int32
	var nt, BM, BN, al, gu, nu, nv, BO, V, nw, aB, aC, nx, ny, nz, BP int32
	var BQ, nA, gv, BR, BS, BT, nB, nC, nD, nE, BU, nF, BV, BW, BX, et int32
	var BY, BZ, B0, nG, nH, c5, B1, nI, B2, am, B3, B4, B5, B6, nJ, nK int32
	var B7, nL, nM, gw, an, B8, B9, gx, Ca, Cb, Cc, nN, nO, Cd, gy, Ce int32
	var Cf, Cg, nP, eu, Ch, nQ, gz, nR, gA, nS, gB, nT, Ci, nU, nV, nW int32
	var nX, W, Cj, aD, Ck, Cl, Cm, Cn, Co, Cp, Cq, nY, Cr, Cs, Ct, Cu int32
	var Cv, gC, Cw, Cx, c6, Cy, Cz, nZ, CA, CB, u, gD, CC, c, CD, P int32
	var C, gE, CE, F, n0, gF, gG, n1, n2, n3, n4, n5, gH, ev, ew, n6 int32
	var n7, ex, gI, ey, gJ, c7, bz, gK, n8, c8, CF, CG, X, CH, c9, n9 int32
	var gL, oa, ez, ob, oc, od, oe, gM, of, og, oh, CI, oi, oj, ok, ol int32
	var om, gN, gO, gP, on, CJ, oo, op, oq, gQ, gR, or, CK, CL, os, ot int32
	var CM, CN, eA, CO, bA, bB, ou, CP, ov, eB, ow, CQ, gS, ox, CR, oy int32
	var oz, oA, CS, gT, oB, CT, oC, oD, CU, CV, CW, CX, CY, oE, oF, gU int32
	var oG, oH, CZ, bC, bD, bE, oI, gV, C0, C1, C2, C3, C4, C5, C6, C7 int32
	var C8, oJ, gW, oK, da, C9, Da, Y, Db, db, oL, gX, oM, eC, oN, oO int32
	var oP, oQ, gY, oR, oS, oT, Dc, oU, oV, oW, oX, oY, gZ, g0, g1, oZ int32
	var Dd, o0, o1, o2, g2, g3, o3, De, Df, o4, o5, Dg, Dh, eD, Di, o6 int32
	var Dj, g4, g5, o7, g6, o8, o9, dc, bF, g7, pa, dd, Dk, Dl, Z, Dm int32
	var de, pb, g8, pc, eE, pd, pe, pf, pg, g9, ph, pi, pj, Dn, pk, pl int32
	var pm, pn, po, ha, hb, hc, pp, Do, pq, pr, ps, hd, he, pt, Dp, Dq int32
	var pu, pv, Dr, Ds, eF, Dt, bG, bH, pw, Du, px, eG, py, Dv, hf, pz int32
	var Dw, pA, pB, pC, Dx, hg, pD, Dy, pE, pF, Dz, DA, DB, DC, DD, pG int32
	var pH, pI, pJ, DE, bI, bJ, bK, pK, hh, DF, DG, DH, DI, DJ, DK, DL int32
	var DM, DN, pL, hi, pM, df, DO, DP, aa, DQ, dg, pN, hj, pO, eH, pP int32
	var pQ, pR, pS, hk, pT, pU, pV, DR, pW, pX, pY, pZ, p0, hl, hm, hn int32
	var p1, DS, p2, p3, p4, ho, hp, p5, DT, DU, p6, p7, DV, DW, eI, DX int32
	var p8, p9, qa, bL, qb, qc, K, qd, qe, qf, aE, bM, aF, hq, DY, DZ int32
	var hr, D0, eJ, hs, qg, D1, qh, be, qi, D2, D3, ht, D4, D5, D6, D7 int32
	var D8, D9, Ea, Eb, dh, qj, bf, qk, Ec, Ed, hu, Ee, Ef, Eg, Eh, Ei int32
	var Ej, Ek, El, di, Em, En, hv, Eo, ql, qm, hw, bN, bO, qn, Ep, qo int32
	var eK, qp, Eq, hx, qq, Er, qr, qs, qt, Es, hy, qu, Et, qv, qw, Eu int32
	var Ev, Ew, Ex, Ey, qx, Ez, EA, EB, EC, bg, qy, ED, EE, hz, EF, EG int32
	var EH, EI, EJ, EK, EL, EM, dj, EN, EO, EP, EQ, ab, qz, qA, ER, qB int32
	var ES, ET, eL, qC, EU, eM, EV, qD, qE, hA, hB, hC, EW, Q, qF, qG int32
	var qH, qI, hD, eN, hE, EX, EY, EZ, E0, qJ, eO, E1, E2, E3, E4, eP int32
	var hF, E5, E6, E7, E8, aG, qK, qL, hG, E9, aH, hH, aI, qM, Fa, Fb int32
	var hI, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, dk, dl, Fk, r, qN, eQ, Fl int32
	var Fm, qO, hJ, qP, qQ, qR, Fn, Fo, Fp, Fq, Fr, Fs, qS, Ft, Fu, ao int32
	var qT, Fv, Fw, Fx, Fy, Fz, hK, qU, FA, FB, FC, hL, FD, FE, FF, FG int32
	var FH, FI, FJ, hM, hN, hO, FK, FL, dm, FM, FN, FO, eR, hP, qV, FP int32
	var qW, eS, eT, aJ, eU, qX, hQ, FQ, FR, FS, FT, FU, FV, FW, FX, FY int32
	var qY, hR, qZ, dn, FZ, F0, bP, eV, F1, hS, F2, F3, F4, F5, F6, F7 int32
	var F8, F9, Ga, q0, Gb, hT, Gc, hU, Gd, q1, bQ, bR, q2, Ge, q3, eW int32
	var q4, Gf, hV, q5, Gg, q6, q7, q8, Gh, hW, q9, Gi, ra, rb, Gj, Gk int32
	var Gl, Gm, Gn, rc, Go, Gp, Gq, rd, l, hX, re, rf, hY, rg, rh, ri int32
	var rj, Gr, Gs, eX, hZ, rk, eY, rl, Gt, bS, h0, h1, rm, eZ, h2, do int32
	var h3, h4, bT, bU, rn, Gu, ro, e0, rp, Gv, h5, rq, Gw, rr, rs, rt int32
	var Gx, h6, ru, Gy, rv, rw, Gz, GA, GB, GC, GD, GE, GF, bV, dp, rx int32
	var h7, ry, rz, GG, bW, aK, e1, rA, h8, GH, GI, GJ, GK, GL, GM, GN int32
	var GO, GP, rB, h9, rC, dq, GQ, GR, ac, GS, dr, rD, ia, rE, e2, rF int32
	var rG, rH, rI, ib, rJ, rK, rL, GT, rM, rN, rO, rP, rQ, ic, id, ie int32
	var rR, GU, rS, rT, rU, ig, ih, rV, GV, GW, rW, rX, GX, GY, e3, GZ int32
	var rY, G2, ii, ij, ik, il, rZ, G3, bX, im, r0, r1, ds, e4, in, bY int32
	var bZ, r2, G4, r3, e5, r4, G5, io, r5, G6, r6, r7, r8, G7, ip, r9 int32
	var G8, sa, sb, G9, Ha, Hb, Hc, Hd, sc, sd, se, sf, sg, He, b0, aL int32
	var e6, sh, iq, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, si, ir, sj, dt int32
	var Ho, Hp, ad, Hq, du, sk, is, sl, e7, sm, sn, so, sp, it, sq, sr int32
	var ss, Hr, st, su, sv, sw, sx, iu, iv, iw, sy, Hs, sz, sA, sB, ix int32
	var iy, sC, Ht, Hu, sD, sE, Hv, Hw, e8, Hx, sF, iz, iA, sG, sH, dv int32
	var Hy, iB, sI, Hz, e9, HA, iC, HB, HC, HD, sJ, iD, sK, b1, b2, HE int32
	var sL, fa, sM, HF, iE, sN, HG, sO, sP, sQ, HH, iF, sR, HI, sS, sT int32
	var HJ, HK, HL, HM, HN, HO, HP, sU, HQ, sV, q, iG, HR, b3, sW, iH int32
	var iI, sX, sY, sZ, s0, s1, iJ, dw, iK, s2, dx, fb, fc, iL, iM, aM int32
	var bh, iN, iO, b4, b5, s3, HS, s4, fd, s5, HT, iP, s6, HU, s7, s8 int32
	var s9, HV, iQ, ta, HW, tb, tc, HX, HY, HZ, H0, H1, H2, H3, b6, dy int32
	var td, H4, te, H5, tf, tg, H6, iR, th, ti, aN, H7, fe, b7, ff, H8 int32
	var iS, H9, Ia, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, b8, fg, Ij, iT, Ik int32
	var Il, Im, In, Io, Ip, Iq, Ir, Is, It, aO, fh, tj, iU, Iu, Iv, Iw int32
	var Ix, Iy, Iz, IA, IB, IC, ID, tk, iV, tl, dz, IE, IF, tm, IG, iW int32
	var iX, tn, iY, to, iZ, aP, bi, i0, b9, ca, tp, IH, tq, fi, tr, II int32
	var i1, ts, IJ, tt, tu, tv, IK, i2, tw, IL, tx, ty, IM, IN, IO, IP int32
	var IQ, tz, IR, tA, IS, tB, tC, IT, tD, tE, tF, tG, aQ, IU, fj, cb int32
	var fk, IV, i3, IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5, cc, fl, I6 int32
	var i4, I7, I8, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, aR, fm, tH, i5, Jh int32
	var Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, tI, i6, tJ, dA, Jr, Js, tK int32
	var tL, tM, cd, tN, tO, dB, aS, Jt, i7, tP, Ju, fn, Jv, aT, tQ, Jw int32
	var Jx, i8, Jy, Jz, JA, JB, JC, JD, JE, JF, dC, JG, aU, tR, JH, JI int32
	var i9, JJ, JK, JL, JM, JN, JO, JP, JQ, dD, JR, JS, ja, jb, JT, JU int32
	var JV, JW, ce, tS, cf, cg, tT, JX, tU, fo, tV, JY, jc, tW, JZ, tX int32
	var tY, tZ, J0, jd, t0, J1, t1, t2, J2, J3, J4, J5, J6, J7, J8, J9 int32
	var Ka, Kb, Kc, Kd, Ke, t3, Kf, dE, ae, Kg, Kh, Ki, s, dF, t4, je int32
	var jf, jg, t5, t6, t7, t8, t9, jh, dG, ji, ua, ub, fp, dH, fq, jj int32
	var jk, jl, Kj, uc, ud, jm, jn, ue, uf, jo, jp, Kk, ug, uh, jq, fr int32
	var ui, Kl, Km, jr, js, Kn, uj, uk, Ko, ul, Kp, um, jt, un, uo, up int32
	var Kq, fs, Kr, ap, ju, uq, ur, Ks, af, us, aV, aW, ut, uu, uv, Kt int32
	var Ku, uw, jv, Kv, Kw, Kx, ux, uy, uz, uA, Ky, uB, Kz, KA, KB, ft int32
	var KC, KD, KE, uC, uD, fu, uE, KF, uF, uG, KG, KH, KI, KJ, dI, KK int32
	var ch, ag, fv, KL, jw, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV, jx int32
	var jy, KW, dJ, KX, KY, jz, uH, KZ, K0, ah, bj, jA, uI, K1, ci, cj int32
	var ck, uJ, jB, K2, K3, K4, K5, K6, K7, K8, K9, La, uK, jC, uL, dK int32
	var Lb, Lc, ai, Ld, dL, uM, jD, uN, fw, uO, uP, uQ, uR, jE, uS, uT int32
	var uU, Le, uV, uW, uX, uY, uZ, jF, jG, jH, u0, Lf, u1, u2, u3, jI int32
	var jJ, u4, Lg, Lh, u5, u6, Li, Lj, fx, Lk, u7, Ll, jK, Lm, Ln, u8 int32
	var u9, va, vb, fy, dM, jL, cl, cm, vc, Lo, vd, fz, ve, Lp, jM, vf int32
	var Lq, vg, vh, vi, Lr, jN, vj, Ls, vk, vl, Lt, Lu, Lv, Lw, Lx, vm int32
	var vn, vo, bk, jO, vp, aX, Ly, fA, cn, fB, Lz, jP, LA, LB, LC, LD int32
	var LE, LF, LG, LH, LI, LJ, co, fC, LK, jQ, LL, LM, LN, LO, LP, LQ int32
	var LR, LS, LT, LU, aY, fD, vq, jR, LV, LW, LX, LY, LZ, L0, L3, L5 int32
	var L6, Ma, vr, jS, vs, dN, Mb, Mc, vt, Md, jT, Me, Mf, vu, vv, vw int32
	var vx, bl, aZ, jU, cp, cq, vy, Mg, vz, fE, vA, Mh, jV, vB, Mi, vC int32
	var vD, vE, Mj, jW, vF, Mk, vG, vH, Ml, Mm, Mn, Mo, Mp, vI, Mq, vJ int32
	var Mr, vK, vL, Ms, vM, vN, aq, jX, vO, jY, Mt, vP, Mu, jZ, Mv, Mw int32
	var vQ, vR, vS, a0, vT, bm, Mx, vU, j0, cr, cs, vV, My, vW, fF, vX int32
	var Mz, j1, vY, MA, vZ, v0, v1, MB, j2, v2, MC, v3, v4, MD, ME, MF int32
	var MG, MH, MI, MJ, MK, ML, MM, v5, v6, MN, fG, MO, MP, a1, j3, MQ int32
	var MR, MS, MT, fH, MU, MV, fI, MW, MX, v7, v8, j4, v9, dO, MY, MZ int32
	var j5, wa, j6, M0, wb, M1, j7, fJ, M2, M3, j8, wc, a2, M4, fK, ct int32
	var fL, M5, j9, M6, M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, cu, fM, Ng int32
	var ka, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, a3, fN, wd, kb, Nr int32
	var Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, we, kc, wf, dP, NB, NC, wg int32
	var ND, kd, ke, cv, NE, fO, NF, NG, kf, wh, NH, cw, a4, fP, wi, kg int32
	var NI, NJ, NK, NL, NM, NN, NO, NP, NQ, wj, kh, wk, dQ, NR, NS, wl int32
	var NT, ki, kj, cx, NU, fQ, NV, NW, kk, wm, NX, cy, a5, fR, wn, kl int32
	var NY, NZ, N0, N1, N2, N3, N4, N5, N6, wo, km, wp, dR, N7, N8, wq int32
	var N9, kn, wr, Oa, fS, Ob, Oc, Od, e, fT, ar, dS, g, cz, dT, ws int32
	var wt, Oe, Of, wu, wv, Og, Oh, R, ww, Oi, ko, Oj, wx, Ok, Ol, Om int32
	var On, wy, kp, Oo, wz, wA, Op, wB, kq, cA, Oq, Or, kr, wC, Os, cB int32
	var wD, wE, Ot, Ou, wF, wG, Ov, S, wH, Ow, ks, Ox, wI, Oy, Oz, OA int32
	var OB, wJ, kt, OC, wK, wL, OD, wM, ku, cC, OE, OF, kv, wN, wO, kw int32
	var OG, OH, wP, dU, kx, ky, kz, fU, OI, OJ, wQ, OK, OL, OM, dV, bn int32
	var ON, kA, wR, wS, G, dW, x, wT, cD, wU, OO, OP, wV, kB, kC, kD int32
	var wW, OQ, OR, OS, OT, OU, a6, wX, OV, OW, kE, OX, OY, OZ, O0, O1 int32
	var O2, O3, O4, dX, wY, dY, y, wZ, cE, w0, O5, O6, w1, kF, kG, kH int32
	var w2, O7, O8, O9, Pa, Pb, w3, Pc, v, w4, Pd, w5, Pe, Pf, Pg, a7 int32
	var w6, Ph, Pi, kI, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, dZ, Pr, Ps, Pt int32
	var w7, Pu, Pv, Pw, kJ, Px, Py, a8, Pz, bo, w8, PA, PB, kK, PC, PD int32
	var PE, PF, PG, PH, PI, PJ, d0, d1, w9, d2, fV, PK, kL, PL, PM, PN int32
	var PO, PP, PQ, PR, PS, PT, PU, z, xa, cF, xb, PV, PW, xc, kM, kN int32
	var kO, xd, PX, PY, PZ, P0, P1, P2, P3, xe, xf, P4, P5, P6, P7, P8 int32
	var xg, P9, Qa, xh, Qb, Qc, Qd, Qe, kP, xi, xj, kQ, xk, xl, kR, fW int32
	var kS, xm, xn, Qf, Qg, xo, Qh, Qi, xp, xq, xr, i, a9, o, w, d int32
	var as, ba, bp, xs, xt, kT, kU, fX, fY, Qj, Qk, Ql, Qm, Qn, kV, Qo int32
	var Qp, Qq, Qr, xu, Qs, xv, Qt, Qu, xw, Qv, Qw, Qx, Qy, xx, xy, xz int32
	var xA, kW, kX, Qz, QA, cG, d3, kY, kZ, d4, k0, QB, QC, xB, QD, QE int32
	var QF, d5, QG, QH, xC, QI, k1, xD, xE, fZ, k2, QJ, QK, QL, QM, xF int32
	var xG, at, k3, xH, QN, D, t, k4, k5, xI, cH, xJ, cI, xK, QO, xL int32
	var f0, xM, QP, k6, xN, QQ, xO, xP, xQ, QR, k7, xR, QS, xS, xT, QT int32
	var QU, QV, QW, QX, cJ, cK, xU, QY, xV, f1, xW, QZ, k8, xX, Q0, xY int32
	var xZ, x0, Q1, k9, x1, Q2, x2, x3, Q3, Q4, Q5, Q6, Q7, x4, x5, la int32
	var d6, Q8, x6, Q9, cL, Ra, bq, Rb, Rc, d7, x7, x8, x9, d8, ya, yb int32
	var yc, yd, ye, Rd, lb, yf, Re, yg, Rf, Rg, Rh, lc, Ri, bb, yh, Rj int32
	var yi, ld, yj, Rk, yk, le, yl, br, ym, yn, yo, yp, cM, yq, yr, ys int32
	var yt, lf, yu, yv, Rl, yw, lg, cN, yx, yy, yz, Rm, yA, Rn, lh, Ro int32
	var Rp, li, yB, yC, yD, lj, yE, yF, Rq, Rr, cO, yG, yH, lk, f2, Rs int32
	var yI, yJ, yK, yL, ll, yM, lm, yN, yO, Rt, yP, yQ, Ru, Rv, Rw, yR int32
	var yS, Rx, Ry, Rz, ln, RA, RB, lo, yT, RC, yU, RD, RE, RF, RG, RH int32
	var yV, RI, RJ, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, cP, lp, E int32
	var T, au, y6, d9, y7, y8, RK, f3, RL, lq, RM, RN, RO, RP, ea, lr int32
	var ls, f4, RQ, RR, RS, RT, f5, RU, RV, RW, y9, N, lt, RX, RY, RZ int32
	var R0, za, R1, cQ, lu, eb, R2, R3, zb, R4, R5, R6, zc, R7, R8, R9 int32
	var Sa, Sb, Sc, Sd, Se, zd, ze, lv, bs, zf, Sf, Sg, Sh, lw, Si, Sj int32
	var Sk, Sl, Sm, Sn, So, Sp, Sq, Sr, Ss, St, av, ec, zg, ed, f6, Su int32
	var lx, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, SE, A, zh, cR, zi, SF int32
	var SG, zj, ly, lz, lA, zk, SH, SI, SJ, SK, SL, zl, SM, zm, ee, zn int32
	var ef, f7, SN, lB, SO, SP, SQ, SR, SS, ST, SU, SV, SW, SX, B, zo int32
	var cS, zp, SY, SZ, zq, lC, lD, lE, zr, S0, S1, S2, S3, S4, zs, zt int32
	var lF, S5, S6, zu, zv, cT, S7, S8, S9, Ta, Tb, Tc, Td, zw, Te, f8 int32
	var Tf, lG, zx, zy, lH, zz, lI, zA, lJ, zB, zC, Tg, Th, zD, zE, Ti int32
	var zF, zG, zH, Tj, Tk, Tl, Tm, Tn, To, p, H, I, zI, Tp, cU, Tq int32
	var aw, zJ, zK, lK, zL, lL, Tr, zM, Ts, lM, Tt, Tu, zN, L, zO, Tv int32
	var Tw, ax, zP, zQ, lN, zR, lO, Tx, zS, Ty, lP, Tz, TA int32
	var zT, zU, zV, zW, cV, zX, zY, TB, zZ, TC, TD, TE, TF, TG, TH, TI int64
	var lQ, lR, z0, z1, z2, lS, TJ, TK, TL, f9, TM, TN, z3, z4, z5, lT int64
	var TO, z6, z7, lU, TP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A1, B3, B4, B5, Ch, Cr, Cw, CO, Di, Dt, DX, Fu, FD, GZ, Hx, Lk
	_, _, _, _, _, _ = Re, Rf, Rg, Rh, Tu, TA
	O = 0
	z8 = m.G0
	j = z8 - 112
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+56)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = 52
	*(*uint8)(unsafe.Add(a, uint32(j)+76)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = O
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = l0 + 184
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = lV + 7456
	*(*int32)(unsafe.Add(a, uint32(j))) = j
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if lW != 0 {
		goto cw
	}
cx:
	ga = 1
a3:
	Aa = *(*int32)(unsafe.Add(a, uint32(l0+ga<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = Aa
	lZ = 0
	bc = l1 + 8
	gb = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	Ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Ab != 0 {
		goto aA
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gc
	if gc == 1 {
		goto cy
	}
	gd = gc << 2
	l4 = 1
	l5 = 0
	if gd == l5 {
		cW = l5
		goto a4
	}
	zT = base.I64_extend_i32_u(gd) * base.I64_extend_i32_u(l4)
	l6 = base.I32_wrap_i64(zT)
	if uint32(gd|l4) < 65536 {
		cW = l6
		goto a4
	}
	if base.I32_wrap_i64(int64(uint64(zT)>>32)) != 0 {
		goto cz
	}
	l7 = l6
cA:
	cW = l7
a4:
	m.StepsLeft = b - 1
	cX = Fn1061(m, cW)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto a5
	}
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(cX-4))))
	l8 = 0
	if base.B2i32(Ac&3 == l8)|base.B2i32(cW == l8) != 0 {
		goto a5
	}
	base.MemoryFill(m, cX, int32(0), cW)
a5:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = cX
	if cX != 0 {
		goto aA
	}
a6:
	Ak = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+73)) = uint8(Ak)
	mm = 0
cB:
	mn = mm
cC:
	if mn != 0 {
		goto cD
	}
	zN = lZ
	L = j
cE:
	zO = *(*int32)(unsafe.Add(a, uint32(L)+104))
	if zO != 0 {
		goto cF
	}
cG:
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+84)))
	if Tw != 1 {
		goto a7
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)+80))
	if ax == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn3108(m, ax+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, ax+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, ax)
	a = m.M
	b = m.StepsLeft
	zP = *(*int32)(unsafe.Add(a, uint32(ax)+140))
	if zP != ax+152 {
		goto cH
	}
cI:
	zQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if zQ != ax+12 {
		goto cJ
	}
cK:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
a7:
	lN = *(*int32)(unsafe.Add(a, uint32(L)+60))
	zR = *(*int32)(unsafe.Add(a, uint32(L)+64))
	if zR != 0 {
		goto cL
	}
	lP = lN
cM:
	if lP != 52 {
		goto cN
	}
cO:
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+56)))
	if Tz != 0 {
		goto cP
	}
cQ:
	m.G0 = L + 112
	m.StepsLeft = b
	return zN
cw:
	lX = 2
	lY = *(*int32)(unsafe.Add(a, uint32(lV)+568))
	if lY == 0 {
		ga = lX
		goto a3
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(lW)+296))
	if z9 != lY {
		ga = lX
		goto a3
	}
	goto cx
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Ad = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if Ad != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = gb
	if gb == 1 {
		goto cR
	}
	ge = gb << 2
	l9 = 1
	ma = 0
	if ge == ma {
		cY = ma
		goto a8
	}
	zU = base.I64_extend_i32_u(ge) * base.I64_extend_i32_u(l9)
	mb = base.I32_wrap_i64(zU)
	if uint32(ge|l9) < 65536 {
		cY = mb
		goto a8
	}
	if base.I32_wrap_i64(int64(uint64(zU)>>32)) != 0 {
		goto cS
	}
	mc = mb
cT:
	cY = mc
a8:
	m.StepsLeft = b - 1
	cZ = Fn1061(m, cY)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto a9
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(cZ-4))))
	md = 0
	if base.B2i32(Ae&3 == md)|base.B2i32(cY == md) != 0 {
		goto a9
	}
	base.MemoryFill(m, cZ, int32(0), cY)
a9:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cZ
	if cZ != 0 {
		goto aB
	}
	goto a6
cy:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 0
	goto aA
cz:
	l7 = -1
	goto cA
aB:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+140))
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if eg == c0 {
		mm = 1
		goto cB
	}
	if uint32(c0) < uint32(eg) {
		goto cU
	}
	ml = eg
cV:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ml
	mn = 1
	goto cC
cR:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 0
	goto aB
cS:
	mc = -1
	goto cT
cU:
	eh = eg - c0
	Af = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if uint32(Af-c0) < uint32(eh) {
		goto cW
	}
	mf = c0
cX:
	Ai = *(*int32)(unsafe.Add(a, uint32(bc)))
	mg = 2
	ei = Ai + mf<<(uint(mg)%32)
	mh = ei + eh<<(uint(mg)%32)
	mi = ei + 4
	if uint32(mi) < uint32(mh) {
		goto cY
	}
	mj = mi
cZ:
	mk = (mj+(ei^-1))&-4 + 4
	if mk != 0 {
		goto c0
	}
c1:
	Aj = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ml = Aj + eh
	goto cV
cW:
	me = 3
	m.StepsLeft = b - 1
	Ag = Fn11080(m, bc, eh, 4, 2, me, me, 268435455)
	a = m.M
	b = m.StepsLeft
	if Ag == 0 {
		goto a6
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	mf = Ah
	goto cX
cY:
	mj = mh
	goto cZ
c0:
	base.MemoryFill(m, ei, int32(0), mk)
	goto c1
cD:
	Al = m.G0
	f = Al - 192
	m.G0 = f
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	mo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+15)))
	*(*uint8)(unsafe.Add(a, uint32(f)+131)) = uint8(Am)
	An = *(*int32)(unsafe.Add(a, uint32(mo)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = An
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+72)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(c1)
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+76)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = c1
	*(*uint8)(unsafe.Add(a, uint32(f)+100)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = l0 + 184
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = mp + 7456
	h = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f + 16
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if mq != 0 {
		goto c2
	}
c3:
	gf = 1
ba:
	Ap = *(*int32)(unsafe.Add(a, uint32(l0+gf<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = Ap
	gg = l2 + 140
	Aq = *(*int32)(unsafe.Add(a, uint32(gg)))
	if Aq == 0 {
		mV = 1
		goto c4
	}
	aj = 1
	bd = lZ
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(Ar+bd)))
	if bu == 0 {
		goto aC
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if gh&2 == 0 {
		goto aC
	}
	c2 = aj - 1
	As = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(c2) < uint32(As) {
		goto c6
	}
c7:
	mt = gh & 1
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if gh&4|base.B2i32(uint32(c3) < 8) == 0 {
		goto c8
	}
	mF = bu + 12
	mG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if mt == 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	AC = Fn6723(m, l0, mG, mF, c3)
	a = m.M
	b = m.StepsLeft
	el = AC
da:
	if el == 0 {
		goto aD
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(c2) < uint32(bw) {
		en = el
		goto aE
	}
	gj = aj - bw
	AD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(AD-bw) < uint32(gj) {
		goto db
	}
	mI = bw
dc:
	AG = *(*int32)(unsafe.Add(a, uint32(h)))
	mJ = 2
	em = AG + mI<<(uint(mJ)%32)
	mK = 4
	mL = bd + (em - bw<<(uint(mJ)%32)) + mK
	mM = em + mK
	if uint32(mM) < uint32(mL) {
		goto dd
	}
	mN = mM
de:
	mO = (mN+(em^-1))&-4 + 4
	if mO != 0 {
		goto df
	}
dg:
	mP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mQ = aj + mP - bw
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mQ
	if uint32(mQ) <= uint32(c2) {
		mT = mP
		mU = gj
		goto bb
	}
	en = el
aE:
	AH = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(AH+bd))) = en
aC:
	mR = 1
	AI = *(*int32)(unsafe.Add(a, uint32(gg)))
	if uint32(aj) < uint32(AI) {
		aj = aj + mR
		bd = bd + 4
		goto c5
	}
	mS = mR
dh:
	mV = mS
c4:
	if mV == 0 {
		p = f
		H = O
		I = j
		goto a
	}
	if bt == 0 {
		goto di
	}
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if P8 != 0 {
		goto aF
	}
	xg = l3 + 12
	P9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	Qa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Qa == 1 {
		goto dj
	}
	xh = P9
dk:
	Qb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)+8))
	*(*int32)(unsafe.Add(a, uint32(xh))) = Qc
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if Qd != 0 {
		goto aF
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(Qe)+48))
	if kP == 0 {
		i = l0
		a9 = l1
		o = l2
		w = l3
		d = f
		as = h
		ba = j
		bp = bt
		goto aG
	}
	xi = *(*int32)(unsafe.Add(a, uint32(kP)))
	if xi == 0 {
		i = l0
		a9 = l1
		o = l2
		w = l3
		d = f
		as = h
		ba = j
		bp = bt
		goto aG
	}
	xj = kP + 8
	if xj != 0 {
		goto dl
	}
	kQ = 4
dm:
	if kQ != 0 {
		goto dn
	}
	xk = 4
do:
	xl = xi
	kR = xk
	fW = 1
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	xm = 7
	xn = kS & xm
	if xn == xm {
		goto dq
	}
	xo = xn
dr:
	if xo == 0 {
		goto ds
	}
	xq = fW
dt:
	xr = xl - 1
	if xr != 0 {
		xl = xr
		kR = kR + 4
		fW = xq
		goto dp
	}
	i = l0
	a9 = l1
	o = l2
	w = l3
	d = f
	as = h
	ba = j
	bp = bt
aG:
	xs = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if xs != 0 {
		goto du
	}
dv:
	if bp == 0 {
		goto dw
	}
	cP = i
	lp = a9
	E = o
	T = w
	au = d
	y6 = as
	d9 = ba
	y7 = bp
dx:
	y8 = 0
	m.StepsLeft = b - 1
	RK = Fn3239(m, cP, lp, E, T)
	a = m.M
	b = m.StepsLeft
	if RK == y8 {
		p = au
		H = y8
		I = d9
		goto a
	}
	f3 = 1
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if RL != f3 {
		p = au
		H = f3
		I = d9
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if lq != 0 {
		goto dy
	}
	ea = 0
dz:
	if ea != lq {
		goto dA
	}
dB:
	if y7 != 0 {
		p = au
		H = f3
		I = d9
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if lF != 0 {
		goto dC
	}
	zu = 1
dD:
	zv = base.B2i32(zu == 0)
	if zv != lF {
		goto dE
	}
dF:
	p = au
	H = f3
	I = d9
a:
	zI = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if zI != 0 {
		goto dG
	}
dH:
	cU = p + 16
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+84)))
	if Tq != 1 {
		goto bc
	}
	aw = *(*int32)(unsafe.Add(a, uint32(cU)+80))
	if aw == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn3108(m, aw+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, aw+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, aw)
	a = m.M
	b = m.StepsLeft
	zJ = *(*int32)(unsafe.Add(a, uint32(aw)+140))
	if zJ != aw+152 {
		goto dI
	}
dJ:
	zK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if zK != aw+12 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
bc:
	lK = *(*int32)(unsafe.Add(a, uint32(cU)+60))
	zL = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if zL != 0 {
		goto dM
	}
	lM = lK
dN:
	if lM != 52 {
		goto dO
	}
dP:
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+56)))
	if Tt != 0 {
		goto dQ
	}
dR:
	m.G0 = p + 192
	zN = H
	L = I
	goto cE
c2:
	mr = 2
	ms = *(*int32)(unsafe.Add(a, uint32(mp)+568))
	if ms == 0 {
		gf = mr
		goto ba
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(mq)+296))
	if Ao != ms {
		gf = mr
		goto ba
	}
	goto c3
aF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	AK = m.G0
	eo = AK - 16
	m.G0 = eo
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = mT + mU
	*(*int32)(unsafe.Add(a, uint32(eo))) = aj - 1
	m.StepsLeft = b - 1
	AL = Fn10873(m, 8584077, eo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = AL
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	mS = 0
	goto dh
dS:
	AJ = 1
	*(*uint8)(unsafe.Add(a, uint32(f+16)+73)) = uint8(AJ)
	goto aD
bd:
	goto dS
c6:
	At = *(*int32)(unsafe.Add(a, uint32(h)))
	Au = *(*int32)(unsafe.Add(a, uint32(At+bd)))
	if Au != 0 {
		goto aC
	}
	goto c7
c8:
	mu = bu + 12
	if mt == 0 {
		goto dT
	}
	m.StepsLeft = b - 1
	Aw = Fn5976(m, l0, mu, c3, 1)
	a = m.M
	b = m.StepsLeft
	ej = Aw
dU:
	if ej == 0 {
		goto aD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(c2) < uint32(bv) {
		en = ej
		goto aE
	}
	gi = aj - bv
	Ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Ax-bv) < uint32(gi) {
		goto dV
	}
	mw = bv
dW:
	AA = *(*int32)(unsafe.Add(a, uint32(h)))
	mx = 2
	ek = AA + mw<<(uint(mx)%32)
	my = 4
	mz = bd + (ek - bv<<(uint(mx)%32)) + my
	mA = ek + my
	if uint32(mA) < uint32(mz) {
		goto dX
	}
	mB = mA
dY:
	mC = (mB+(ek^-1))&-4 + 4
	if mC != 0 {
		goto dZ
	}
d0:
	mD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mE = aj + mD - bv
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mE
	if uint32(c2) < uint32(mE) {
		en = ej
		goto aE
	}
	mT = mD
	mU = gi
	goto bb
dT:
	m.StepsLeft = b - 1
	Av = Fn5977(m, l0, mu, c3, 1)
	a = m.M
	b = m.StepsLeft
	ej = Av
	goto dU
dV:
	mv = 3
	m.StepsLeft = b - 1
	Ay = Fn11080(m, h, gi, 4, 2, mv, mv, 268435455)
	a = m.M
	b = m.StepsLeft
	if Ay == 0 {
		goto bd
	}
	Az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mw = Az
	goto dW
dX:
	mB = mz
	goto dY
dZ:
	base.MemoryFill(m, ek, int32(0), mC)
	goto d0
c9:
	m.StepsLeft = b - 1
	AB = Fn6722(m, l0, mG, mF, c3)
	a = m.M
	b = m.StepsLeft
	el = AB
	goto da
db:
	mH = 3
	m.StepsLeft = b - 1
	AE = Fn11080(m, h, gj, 4, 2, mH, mH, 268435455)
	a = m.M
	b = m.StepsLeft
	if AE == 0 {
		goto bd
	}
	AF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mI = AF
	goto dc
dd:
	mN = mL
	goto de
df:
	base.MemoryFill(m, em, int32(0), mO)
	goto dg
be:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Tl = *(*int32)(unsafe.Add(a, uint32(g)+164))
	Tm = *(*int32)(unsafe.Add(a, uint32(g)+168))
	*(*int32)(unsafe.Add(a, uint32(Tl))) = Tm
	Tn = *(*int32)(unsafe.Add(a, uint32(g)+176))
	To = *(*int32)(unsafe.Add(a, uint32(g)+180))
	*(*int32)(unsafe.Add(a, uint32(Tn))) = To
	p = g
	H = 0
	I = dT
	goto a
d1:
	*(*int32)(unsafe.Add(a, uint32(cB))) = kv
	Tj = *(*int32)(unsafe.Add(a, uint32(g)+176))
	Tk = *(*int32)(unsafe.Add(a, uint32(g)+180))
	*(*int32)(unsafe.Add(a, uint32(Tj))) = Tk
	p = g
	H = 0
	I = dT
	goto a
d2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
di:
	gk = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = mW
	mX = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+184)) = uint8(mX)
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = 0
	AM = 25515872
	ep = f + 176
	AN = m.G0
	ak = AN - 16
	m.G0 = ak
	gl = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+8)))
	if mY == mX {
		goto d3
	}
	U = mY
d4:
	switch U {
	case 0, 9, 10, 11:
		goto d5
	case 1:
		goto d6
	case 2, 3, 4:
		ay = 0
		az = U
		goto j
	case 5, 6, 7:
		goto d7
	default:
	case 13, 14, 15:
		goto d8
	case 17, 18, 19:
		goto d9
	case 21, 22, 23:
		goto ea
	case 25, 26, 27:
		m0 = U
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	if aA == 0 {
		goto ec
	}
	if gk != 0 {
		goto ed
	}
ee:
	*(*int64)(unsafe.Add(a, uint32(aA+48))) = -523986010112
	zV = -506806140916
	*(*int64)(unsafe.Add(a, uint32(aA+40))) = zV
	nc = 32
	*(*int64)(unsafe.Add(a, uint32(aA+nc))) = zV
	*(*int64)(unsafe.Add(a, uint32(aA+24))) = base.I64_extend_i32_u(gk)
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = aA
	nd = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = nd
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aA
	A2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ne = f + 176
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ne
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = A2
	bx = f + 184
	A3 = m.G0
	J = A3 - nc
	m.G0 = J
	A4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+968))
	if A5&-2 == 2 {
		goto aI
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if nf == 0 {
		goto aI
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(nf)))
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(A8)))
	if gn == 0 {
		goto aI
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ng == 0 {
		nl = 0
		goto bh
	}
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	if gn != nh {
		nl = nh
		goto bh
	}
aI:
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+131)+2)))
	if A9 == 0 {
		goto ef
	}
	nk = 1
eg:
	m.G0 = J + 32
	Bq = *(*int32)(unsafe.Add(a, uint32(f)+176))
	Br = *(*int32)(unsafe.Add(a, uint32(f)+180))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Br
	if nk == 0 {
		p = f
		H = O
		I = j
		goto a
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	if Bs != 0 {
		goto eh
	}
	e = l0
	fT = l1
	ar = l2
	dS = l3
	g = f
	cz = h
	dT = j
	ws = bt
ei:
	wt = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Oe = *(*int32)(unsafe.Add(a, uint32(wt)+72))
	Of = *(*int32)(unsafe.Add(a, uint32(Oe+56)))
	wu = *(*int32)(unsafe.Add(a, uint32(Of)+904))
	if wu != 0 {
		goto ej
	}
	Oh = m.G0
	R = Oh - 16
	m.G0 = R
	ww = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Oi = *(*int32)(unsafe.Add(a, uint32(ww)+72))
	ko = *(*int32)(unsafe.Add(a, uint32(Oi+56)))
	Oj = *(*int32)(unsafe.Add(a, uint32(ko)+16))
	if Oj != 0 {
		goto ek
	}
	wx = ww + 72
	m.StepsLeft = b - 1
	Ok = Fn6632(m, e, wx, 2, 1)
	a = m.M
	b = m.StepsLeft
	if Ok == 0 {
		goto el
	}
	Om = *(*int32)(unsafe.Add(a, uint32(wx)))
	On = *(*int32)(unsafe.Add(a, uint32(Om+56)))
	wy = On
em:
	kp = *(*int32)(unsafe.Add(a, uint32(wy)+20))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = kp
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e + 12
	Oo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R + 4
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Oo
	if kp == 0 {
		goto en
	}
	wz = ko + 904
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	if wA != 0 {
		cA = wA
		goto ag
	}
	Op = *(*int32)(unsafe.Add(a, uint32(e)+88))
	wB = 0
	m.StepsLeft = b - 1
	kq = Fn5881(m, e, 25515568, Op, kp, 4, wB)
	a = m.M
	b = m.StepsLeft
	if kq == wB {
		cA = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(wz))) = kq
	cA = kq
ag:
	Oq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Or = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(Oq))) = Or
	m.G0 = R + 16
	kr = e + 20
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = kr
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = cA
	wC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g + 176
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = wC
	if cA == 0 {
		goto eo
	}
	Os = *(*int32)(unsafe.Add(a, uint32(e)+88))
	cB = kr
	wD = Os
	wE = g + 184
ep:
	Ot = *(*int32)(unsafe.Add(a, uint32(wD)+72))
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot+56)))
	wF = *(*int32)(unsafe.Add(a, uint32(Ou)+908))
	if wF != 0 {
		goto eq
	}
	Ov = m.G0
	S = Ov - 16
	m.G0 = S
	wH = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Ow = *(*int32)(unsafe.Add(a, uint32(wH)+72))
	ks = *(*int32)(unsafe.Add(a, uint32(Ow+56)))
	Ox = *(*int32)(unsafe.Add(a, uint32(ks)+16))
	if Ox != 0 {
		goto er
	}
	wI = wH + 72
	m.StepsLeft = b - 1
	Oy = Fn6632(m, e, wI, 2, 1)
	a = m.M
	b = m.StepsLeft
	if Oy == 0 {
		goto es
	}
	OA = *(*int32)(unsafe.Add(a, uint32(wI)))
	OB = *(*int32)(unsafe.Add(a, uint32(OA+56)))
	wJ = OB
et:
	kt = *(*int32)(unsafe.Add(a, uint32(wJ)+20))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = kt
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = e + 12
	OC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S + 4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = OC
	if kt == 0 {
		goto eu
	}
	wK = ks + 908
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	if wL != 0 {
		cC = wL
		goto ah
	}
	OD = *(*int32)(unsafe.Add(a, uint32(e)+88))
	wM = 0
	m.StepsLeft = b - 1
	ku = Fn5881(m, e, 25515592, OD, kt, 7, wM)
	a = m.M
	b = m.StepsLeft
	if ku == wM {
		cC = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(wK))) = ku
	cC = ku
ah:
	OE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	OF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(OE))) = OF
	m.G0 = S + 16
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = cB
	*(*int32)(unsafe.Add(a, uint32(g)+172)) = cC
	kv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g + 164
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = kv
	if cC == 0 {
		goto d1
	}
	wN = kv
	wO = g + 172
ev:
	kw = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	if kw != 0 {
		goto ew
	}
	wP = 1
ex:
	dU = base.B2i32(wP == 0)
	if dU == kw {
		goto ey
	}
	kx = dU << 2
	ky = dU * 36
	kz = dU * 20
	fU = dU
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OI = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	if uint32(OI) <= uint32(fU) {
		goto g
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	wQ = 0
	OK = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if OK == wQ {
		goto eA
	}
	dV = wQ
eB:
	bn = OJ + kz
	ON = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+1)))
	if ON&192 == 0 {
		goto eC
	}
	w3 = 0
	Pc = m.G0
	v = Pc - 32
	m.G0 = v
	w4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = w3
	Pd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v + 20
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = Pd
	w5 = v + 28
	m.StepsLeft = b - 1
	Pe = Fn6770(m, e, int32(uint32(w4&32768)>>15), int32(uint32(w4&16384)>>14), w5)
	a = m.M
	b = m.StepsLeft
	if Pe != 0 {
		goto eD
	}
	kJ = w3
eE:
	Px = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Py = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(Px))) = Py
	m.G0 = v + 32
	if kJ == 0 {
		goto bf
	}
	a8 = kJ
aJ:
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(bn+18))))
	if Pz&16 != 0 {
		goto eF
	}
eG:
	P2 = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	P3 = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if P3 == 1 {
		goto eH
	}
	xe = P2 + kx
eI:
	*(*int32)(unsafe.Add(a, uint32(xe))) = a8
	xf = fU + 1
	if kw != xf {
		kx = kx + 4
		ky = ky + 36
		kz = kz + 20
		fU = xf
		goto ez
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(g)+164))
	P5 = *(*int32)(unsafe.Add(a, uint32(g)+168))
	*(*int32)(unsafe.Add(a, uint32(P4))) = P5
eJ:
	P6 = *(*int32)(unsafe.Add(a, uint32(g)+176))
	P7 = *(*int32)(unsafe.Add(a, uint32(g)+180))
	*(*int32)(unsafe.Add(a, uint32(P6))) = P7
	i = e
	a9 = fT
	o = ar
	w = dS
	d = g
	as = cz
	ba = dT
	bp = ws
	goto aG
j:
	m1 = 0
	m2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if m2 == m1 {
		gm = m1
		goto bi
	}
	m3 = 0
	AP = *(*int32)(unsafe.Add(a, uint32(m2)+24))
	if AP == m3 {
		gm = m3
		goto bi
	}
	AQ = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if AQ&128 != 0 {
		goto eK
	}
	m4 = 1
eL:
	gm = m4
bi:
	AR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	AS = *(*int32)(unsafe.Add(a, _consts[4]))
	AT = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	m.StepsLeft = b - 1
	m5 = Fn5881(m, l0, AM, AR, AS, ay, AT)
	a = m.M
	b = m.StepsLeft
	m6 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = m6
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = m5
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + 4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = m7
	if m5 != 0 {
		goto eM
	}
	na = m7
	nb = m6
	aA = mW
eN:
	*(*int32)(unsafe.Add(a, uint32(nb))) = na
	m.G0 = ak + 16
	goto eb
d7:
	ay = 2
	az = U
	goto j
bg:
	ay = 16
	az = m0
	goto j
d3:
	mZ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if 16 < uint32(mZ) {
		m0 = 25
		goto bg
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+uint32(_consts[6]))))
	U = AO
	goto d4
ea:
	ay = 12
	az = U
	goto j
d9:
	ay = 8
	az = U
	goto j
d6:
	ay = 7
	az = U
	goto j
d8:
	ay = 6
	az = U
	goto j
d5:
	ay = 4
	az = U
	goto j
eK:
	m4 = 2
	goto eL
eM:
	m8 = 1
	AU = *(*int32)(unsafe.Add(a, uint32(ep)))
	if AU != 0 {
		eq = m8
		goto aK
	}
	m9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if m9 == 0 {
		goto bj
	}
	AV = *(*int32)(unsafe.Add(a, uint32(m9)+24))
	if AV == 0 {
		goto bj
	}
	AW = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if AW&16 == 0 {
		eq = m8
		goto aK
	}
bj:
	if gl == 0 {
		goto eO
	}
	AX = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	eq = AX & 1
aK:
	m.StepsLeft = b - 1
	AY = Fn1633(m, l0, (az+gm)&255, eq, ak+12, gl)
	a = m.M
	b = m.StepsLeft
	AZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	A0 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	na = A0
	nb = AZ
	aA = AY
	goto eN
eO:
	eq = 0
	goto aK
ec:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	p = f
	H = O
	I = j
	goto a
ed:
	A1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gk))), base.Ui32(int32(1))))
	goto ee
bh:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(J))) = nl
	m.StepsLeft = b - 1
	Bp = Fn10873(m, 8532912, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Bp
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = l0 + 24
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J + 20
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = Ba
	m.StepsLeft = b - 1
	ni = Fn6893(m, l0, bx, J+28)
	a = m.M
	b = m.StepsLeft
	if ni != 0 {
		goto eP
	}
eQ:
	Bn = *(*int32)(unsafe.Add(a, uint32(J)+20))
	Bo = *(*int32)(unsafe.Add(a, uint32(J)+24))
	*(*int32)(unsafe.Add(a, uint32(Bn))) = Bo
	nk = ni
	goto eg
eP:
	Bb = *(*int32)(unsafe.Add(a, uint32(bx)))
	nj = Bb + 40
	zW = *(*int64)(unsafe.Add(a, uint32(nj)))
	if uint64(zW) < 18446743571198377984 {
		goto N
	}
	c4 = base.I32_wrap_i64(zW)
	er = c4 & -1048576
	Bc = *(*int32)(unsafe.Add(a, uint32(er)))
	if Bc != 0 {
		goto N
	}
	gp = *(*int32)(unsafe.Add(a, uint32(er)+32))
	Bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gp)+8))))
	if Bd == 0 {
		goto N
	}
	Be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(er+int32(uint32(c4)>>6)&16380-192)))))
	if int32(uint32(Be)>>(uint(int32(uint32(c4)>>3))%32))&1 != 0 {
		goto N
	}
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+16)))
	if Bf == 1 {
		goto eR
	}
eS:
	Bk = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(c4&-4096)+4)))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Bk, c4, Bm)
	a = m.M
	b = m.StepsLeft
N:
	*(*int64)(unsafe.Add(a, uint32(nj))) = -523986010112
	goto eQ
eR:
	Bg = *(*int32)(unsafe.Add(a, uint32(er)+4))
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+68))
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi+172)))
	if Bh != Bj {
		goto N
	}
	goto eS
eh:
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if 3 <= uint32(Bt) {
		goto d2
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+72))
	nm = 56
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv+nm)))
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+832))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = Bx
	nn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(nn)
	By = m.G0
	k = By - 32
	m.G0 = k
	Bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k + 20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 25375624
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l0 + nm
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Bz
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = nn
	m.StepsLeft = b - 1
	no = Fn1061(m, 168)
	a = m.M
	b = m.StepsLeft
	if no != 0 {
		n = no
		goto bk
	}
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	np = 0
	gq = 168
	BB = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(BB+172)))
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+112))
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+968))
	if BE != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn3511(m, BA+832)
	a = m.M
	b = m.StepsLeft
	switch np {
	case 0:
		goto eT
	case 1:
		goto eU
	case 2:
		goto eV
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	nq = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = gs
	if nq != 0 {
		goto eW
	}
	nr = gs
eX:
	gt = 0
	if nr == gt {
		c6 = gt
		goto aM
	}
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ns
	nt = 45
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(nt)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	BM = 25377344
	BN = m.G0
	al = BN - 16
	m.G0 = al
	gu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if nu == nt {
		goto eY
	}
	V = nu
eZ:
	switch V {
	case 0, 9, 10, 11:
		goto e0
	case 1:
		goto e1
	case 2, 3, 4:
		aB = 0
		aC = V
		goto k
	case 5, 6, 7:
		goto e2
	default:
	case 13, 14, 15:
		goto e3
	case 17, 18, 19:
		goto e4
	case 21, 22, 23:
		goto e5
	case 25, 26, 27:
		nw = V
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(by)
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = cV
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = by
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cV
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(n)+88)) = 120259084288
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = by
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = cV
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 12
	*(*int64)(unsafe.Add(a, uint32(n)+96)) = cV
	*(*int64)(unsafe.Add(a, uint32(n)+80)) = 24
	*(*int64)(unsafe.Add(a, uint32(n)+152)) = cV
	*(*int64)(unsafe.Add(a, uint32(n)+144)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = by
	*(*uint8)(unsafe.Add(a, uint32(n)+136)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(n)+104)) = uint8(by)
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	BJ = BI & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(BJ)
	gs = n
	goto bl
e6:
	if gr != 0 {
		n = gr
		goto bk
	}
	gs = 0
	goto bl
bn:
	goto e6
aL:
	gr = 0
	goto bn
aN:
	if es != 0 {
		gr = es
		goto bn
	}
	if l0 == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aL
eT:
	m.StepsLeft = b - 1
	BH = Fn1061(m, gq)
	a = m.M
	b = m.StepsLeft
	es = BH
	goto aN
eV:
	m.StepsLeft = b - 1
	BG = Fn1064(m, np, gq)
	a = m.M
	b = m.StepsLeft
	es = BG
	goto aN
eU:
	m.StepsLeft = b - 1
	BF = Fn1063(m, gq, 1)
	a = m.M
	b = m.StepsLeft
	es = BF
	goto aN
eW:
	m.StepsLeft = b - 1
	BK = Fn1723(m, nq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, BK)
	a = m.M
	b = m.StepsLeft
	BL = *(*int32)(unsafe.Add(a, uint32(k)+28))
	nr = BL
	goto eX
aM:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 25375624
	Cy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Cz = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = Cz
	nZ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	if nZ != 0 {
		goto e7
	}
e8:
	m.G0 = k + 32
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c6
	if c6 == 0 {
		p = f
		H = O
		I = j
		goto a
	}
	CB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ne
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = nd
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = c6
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = CB
	u = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	gD = 0
	CC = m.G0
	c = CC - 128
	m.G0 = c
	CD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25375684
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 4
	P = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = CD
	C = c + 60
	gE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gE == gD {
		goto bo
	}
	CE = m.G0
	F = CE - 16
	m.G0 = F
	n0 = 1
	if gE != n0 {
		goto e9
	}
	gH = *(*int32)(unsafe.Add(a, uint32(C)))
	if gH == 4 {
		g5 = n0
		goto bp
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ev == 0 {
		ex = gH
		gI = gD
		ey = 1
		goto bq
	}
	if 268435455 < uint32(ev) {
		bL = 0
		goto O
	}
	ew = 1
	n6 = 3
	n7 = ev << (uint(n6) % 32)
	ex = gH
	gI = ew
	ey = ev<<(uint(ew)%32) | base.B2i32(uint32(n6) < uint32(ew<<(uint(0-base.I32_clz(n7-ew))%32)-n7))
bq:
	m.StepsLeft = b - 1
	gJ = Fn1061(m, ey<<2)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		bL = 0
		goto O
	}
	if gI == 0 {
		g4 = ex
		goto br
	}
	c7 = gJ
	bz = ex
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	if gK != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
bs:
	oE = 4
	oF = bz + oE
	gU = *(*int32)(unsafe.Add(a, uint32(C)))
	oG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oH = gU + oG<<2
	if uint32(oF) < uint32(oH) {
		c7 = c7 + oE
		bz = oF
		goto fa
	}
	if oG == 0 {
		goto fc
	}
	CZ = m.G1
	bC = gU
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD == 0 {
		goto b
	}
	bE = bD & -1048576
	oI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if oI == 0 {
		goto fe
	}
	da = oI
ff:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bC
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+273)))
	if C9 != 1 {
		goto b
	}
	Da = *(*int32)(unsafe.Add(a, uint32(da)+156))
	if Da == bC {
		goto fg
	}
	Y = da + 128
	Db = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if Db == 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	oL = -2
	gX = *(*int32)(unsafe.Add(a, uint32(F+12)))
	oM = gX * -480352335
	if uint32(oM) <= 1 {
		goto fh
	}
	eC = oM & oL
fi:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	oO = int32(uint32(eC) >> (uint(oN) % 32))
	oP = oO << 2
	oQ = db + oP
	gY = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if gY == 0 {
		goto b
	}
	oR = 32 - oN
	if db != 0 {
		goto fj
	}
	oS = 0
fk:
	oT = db + oS<<2
	if eC == gY&-2 {
		goto fl
	}
fm:
	oU = -1
	oV = int32(int64(oU<<(uint(oR)%32)) ^ int64(oU))
	oW = oV & (oO + 1)
	oX = db + oW<<2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	if oY == 0 {
		goto b
	}
	gZ = 2
	g0 = oY
	g1 = oW
	oZ = oX
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC == g0&-2 {
		goto fo
	}
fp:
	o0 = (gZ + g1) & oV
	o1 = db + o0<<2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	if o2 != 0 {
		gZ = gZ + 1
		g0 = o2
		g1 = o0
		oZ = o1
		goto fn
	}
b:
	o6 = bC + 4
	if uint32(o6) < uint32(oH) {
		bC = o6
		goto fd
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(C)))
	g4 = Dj
br:
	m.StepsLeft = b - 1
	Fn1062(m, g4)
	a = m.M
	b = m.StepsLeft
	p9 = gJ
	qa = ey
fq:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = qa
	*(*int32)(unsafe.Add(a, uint32(C))) = p9
	bL = 1
O:
	m.G0 = F + 16
	if bL != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	kj = O
bt:
	cx = c + 48
	NU = m.G0
	fQ = NU - 16
	m.G0 = fQ
	*(*int32)(unsafe.Add(a, uint32(cx))) = 25375684
	NV = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	NW = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	*(*int32)(unsafe.Add(a, uint32(NV))) = NW
	kk = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	wm = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	if wm != 0 {
		goto fr
	}
	kn = kk
fs:
	if kn != 4 {
		goto ft
	}
fu:
	m.G0 = fQ + 16
	m.G0 = c + 128
	Oc = *(*int32)(unsafe.Add(a, uint32(f)+176))
	Od = *(*int32)(unsafe.Add(a, uint32(f)+180))
	*(*int32)(unsafe.Add(a, uint32(Oc))) = Od
	if kj == 0 {
		p = f
		H = O
		I = j
		goto a
	}
	e = l0
	fT = l1
	ar = l2
	dS = l3
	g = f
	cz = h
	dT = j
	ws = bt
	goto ei
fv:
	if c5 == 0 {
		c6 = gt
		goto aM
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	nI = c5 & -1048576
	B2 = *(*int32)(unsafe.Add(a, uint32(nI)))
	if B2 != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(nI)+32))
	B3 = 48
	B4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+48))))
	B5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(am)+48)), base.Ui32(int32(168))))
	B6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+48))))
	nJ = *(*int32)(unsafe.Add(a, uint32(am)+60))
	if uint32(B6) < uint32(nJ) {
		goto m
	}
	nK = *(*int32)(unsafe.Add(a, uint32(am)))
	B7 = *(*int32)(unsafe.Add(a, uint32(nK)+968))
	if B7 != 0 {
		goto m
	}
	nL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+48))))
	nM = *(*int32)(unsafe.Add(a, uint32(am)+68))
	if nM == -1 {
		goto fw
	}
	gw = nM
fx:
	if uint32(nL) < uint32(gw) {
		goto m
	}
	an = nK + 832
	B8 = 5
	B9 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(B9+172)))
	Ca = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)+968))
	if Cb != 0 {
		goto m
	}
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	nN = 0
	*(*uint16)(unsafe.Add(a, uint32(an)+2349)) = uint16(nN)
	nO = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+2348)) = uint8(nO)
	*(*uint8)(unsafe.Add(a, uint32(an)+2351)) = uint8(nN)
	*(*int64)(unsafe.Add(a, uint32(an)+2340)) = base.I64_extend_i32_u(nL) | base.I64_extend_i32_u(gw)<<32
	if Cc == nO {
		goto fy
	}
	Ct = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+2316)) = uint8(Ct)
	Cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+3196))))
	if Cu != 99 {
		goto m
	}
fz:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(an)+3196)), uint32(B8))
	Cv = *(*int32)(unsafe.Add(a, uint32(an)))
	gC = *(*int32)(unsafe.Add(a, uint32(Cv)+68))
	Cw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gC)+1260)), base.Ui32(int32(2))))
	Cx = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(gC)+1276)), uint32(Cx))
	m.StepsLeft = b - 1
	Fn7353(m, gC)
	a = m.M
	b = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(c5+48))) = base.I64_extend_i32_u(B1)
	c6 = c5
	goto aM
k:
	nx = 0
	ny = *(*int32)(unsafe.Add(a, _consts[8]))
	if ny == nx {
		gv = nx
		goto bu
	}
	nz = 0
	BP = *(*int32)(unsafe.Add(a, uint32(ny)+24))
	if BP == nz {
		gv = nz
		goto bu
	}
	BQ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if BQ&128 != 0 {
		goto fA
	}
	nA = 1
fB:
	gv = nA
bu:
	BR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	BS = *(*int32)(unsafe.Add(a, _consts[4]))
	BT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	nB = Fn5881(m, l0, BM, BR, BS, aB, BT)
	a = m.M
	b = m.StepsLeft
	nC = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = nC
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = nB
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + 4
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = nD
	if nB != 0 {
		goto fC
	}
	nG = nD
	nH = nC
	c5 = ns
fD:
	*(*int32)(unsafe.Add(a, uint32(nH))) = nG
	m.G0 = al + 16
	goto fv
e2:
	aB = 2
	aC = V
	goto k
bm:
	aB = 16
	aC = nw
	goto k
eY:
	nv = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if 16 < uint32(nv) {
		nw = 25
		goto bm
	}
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+uint32(_consts[6]))))
	V = BO
	goto eZ
e5:
	aB = 12
	aC = V
	goto k
e4:
	aB = 8
	aC = V
	goto k
e1:
	aB = 7
	aC = V
	goto k
e3:
	aB = 6
	aC = V
	goto k
e0:
	aB = 4
	aC = V
	goto k
fA:
	nA = 2
	goto fB
fC:
	nE = 1
	BU = *(*int32)(unsafe.Add(a, uint32(k)))
	if BU != 0 {
		et = nE
		goto aO
	}
	nF = *(*int32)(unsafe.Add(a, _consts[8]))
	if nF == 0 {
		goto bv
	}
	BV = *(*int32)(unsafe.Add(a, uint32(nF)+24))
	if BV == 0 {
		goto bv
	}
	BW = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if BW&16 == 0 {
		et = nE
		goto aO
	}
bv:
	if gu == 0 {
		goto fE
	}
	BX = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	et = BX & 1
aO:
	m.StepsLeft = b - 1
	BY = Fn1633(m, l0, (aC+gv)&255, et, al+12, gu)
	a = m.M
	b = m.StepsLeft
	BZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	B0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	nG = B0
	nH = BZ
	c5 = BY
	goto fD
fE:
	et = 0
	goto aO
fw:
	gw = nJ
	goto fx
fy:
	Cd = *(*int32)(unsafe.Add(a, uint32(an)))
	gy = *(*int32)(unsafe.Add(a, uint32(Cd)+68))
	if gy != gx {
		goto bw
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+968))
	if Cf&-2 == 2 {
		goto bw
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(gy)+112))
	nP = 1
	*(*uint8)(unsafe.Add(a, uint32(Cg)+3668)) = uint8(nP)
	eu = *(*int32)(unsafe.Add(a, uint32(gy)+112))
	Ch = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eu)+4020)), base.Ui32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(eu)+944))
	if nQ == 0 {
		goto bx
	}
	gz = *(*int32)(unsafe.Add(a, uint32(eu)+940))
	nR = nQ << 2
	gA = nR - 4
	nS = 28
	if gA&nS != nS {
		goto fF
	}
	nX = gz
fG:
	if uint32(gA) < 28 {
		goto bx
	}
	W = nX
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(W)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(Cj)+2316)) = uint8(aD)
	Ck = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*uint8)(unsafe.Add(a, uint32(Ck)+2316)) = uint8(aD)
	Cl = *(*int32)(unsafe.Add(a, uint32(W+8)))
	*(*uint8)(unsafe.Add(a, uint32(Cl)+2316)) = uint8(aD)
	Cm = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*uint8)(unsafe.Add(a, uint32(Cm)+2316)) = uint8(aD)
	Cn = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*uint8)(unsafe.Add(a, uint32(Cn)+2316)) = uint8(aD)
	Co = *(*int32)(unsafe.Add(a, uint32(W+20)))
	*(*uint8)(unsafe.Add(a, uint32(Co)+2316)) = uint8(aD)
	Cp = *(*int32)(unsafe.Add(a, uint32(W+24)))
	*(*uint8)(unsafe.Add(a, uint32(Cp)+2316)) = uint8(aD)
	Cq = *(*int32)(unsafe.Add(a, uint32(W+28)))
	*(*uint8)(unsafe.Add(a, uint32(Cq)+2316)) = uint8(aD)
	nY = W + 32
	if nY != gz+nR {
		W = nY
		goto fH
	}
bx:
	Cr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eu)+4020)), base.Ui32(int32(1))))
	Cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+3196))))
	if Cs == 99 {
		goto fz
	}
	goto m
bw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	gB = gz
	nT = 0 - (int32(uint32(gA)>>2)+1)&7
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(gB)))
	nU = 1
	*(*uint8)(unsafe.Add(a, uint32(Ci)+2316)) = uint8(nU)
	nV = gB + 4
	nW = nT + nU
	if nW != 0 {
		gB = nV
		nT = nW
		goto fI
	}
	nX = nV
	goto fG
e7:
	m.StepsLeft = b - 1
	CA = Fn1723(m, nZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, CA)
	a = m.M
	b = m.StepsLeft
	goto e8
ai:
	wr = 0
	Oa = m.G0
	fS = Oa - 16
	m.G0 = fS
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = wr
	*(*int32)(unsafe.Add(a, uint32(fS))) = wr
	m.StepsLeft = b - 1
	Ob = Fn10873(m, 8584077, fS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Ob
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 112
	qc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = qc
	K = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = qb
	qd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if qd == qc {
		goto fJ
	}
	qe = *(*int32)(unsafe.Add(a, uint32(u)+4))
	qf = 24
	aE = l0 + qf
	bM = c + 100
	aF = qe
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	DY = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25377376
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = DY
	if hq != 0 {
		goto fL
	}
fM:
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bg&-268435456 == 268435456 {
		goto fN
	}
	hz = bg & -268238848
	if hz != 537001984 {
		goto fO
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[11])))
	dj = EK + bg&65535<<2
aj:
	EN = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = EN
	EO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = EO
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+20)))
	EQ = m.G0
	ab = EQ - 16
	m.G0 = ab
	qz = 1
	qA = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if qA == 0 {
		hG = qz
		goto by
	}
	ER = *(*int32)(unsafe.Add(a, uint32(bM)))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ES = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[12])))
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+1888))
	eL = ER
	qC = qA << 3
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if ET == EU {
		goto fQ
	}
	qK = 8
	qL = qC - qK
	if qL != 0 {
		eL = eL + qK
		qC = qL
		goto fP
	}
	hG = qz
by:
	m.StepsLeft = b - 1
	E9 = Fn1699(m, l0, c+32, hG, EP)
	a = m.M
	b = m.StepsLeft
	aH = E9
fR:
	m.G0 = ab + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hH
	if aH == 0 {
		goto fS
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aI == 0 {
		hM = aH
		hN = hH
		hO = K
		goto bz
	}
	if aI&-268435456 == 268435456 {
		goto fT
	}
	hI = aI & -268238848
	if hI != 537001984 {
		goto fU
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[11])))
	dk = Fh + aI&65535<<2
ak:
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dl
	Fk = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 72
	if dl != 0 {
		goto fV
	}
	zX = -532575944704
fW:
	*(*int64)(unsafe.Add(a, uint32(aH+24))) = zX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Fk
	if dl == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(dl&-1048576)))
	if r == 0 {
		goto p
	}
	qN = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if qN != aH {
		goto aP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if 2 <= uint32(eQ) {
		goto fX
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(r)+196))
	qO = Fm + eQ
	if qO == 0 {
		goto aP
	}
	hJ = qO
fY:
	qP = base.B2i32(eQ != 0)
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = qP
	qQ = 2
	if uint32(hJ) <= uint32(qQ) {
		goto fZ
	}
	qR = hJ
f0:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = qR - qP
p:
	FF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	FG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(FF))) = FG
	FH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	FJ = *(*int32)(unsafe.Add(a, uint32(c)))
	hM = FI
	hN = FH
	hO = FJ
bz:
	*(*int32)(unsafe.Add(a, uint32(hO))) = hN
	FK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	FL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(FK))) = FL
	dm = hM
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25377376
	FM = *(*int32)(unsafe.Add(a, uint32(c)+92))
	FN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FN
	FO = m.G0
	eR = FO - 16
	m.G0 = eR
	hP = *(*int32)(unsafe.Add(a, uint32(bM)))
	qV = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if qV != 0 {
		goto f2
	}
	hT = hP
f3:
	if hT != 8 {
		goto f4
	}
f5:
	m.G0 = eR + 16
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dm
	if dm == 0 {
		goto f6
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hU = Gc + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hU
	if hU == 0 {
		goto ai
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	q1 = Gd + hU<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(q1))) = dm
	bQ = *(*int32)(unsafe.Add(a, uint32(dm&-1048576)))
	if bQ != 0 {
		goto f7
	}
f8:
	rc = aF + 24
	if rc != qe+qd*qf {
		aF = rc
		goto fK
	}
	Go = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Gp = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gp
f9:
	Gq = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 92
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = rd
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25377440
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Gq
	l = c + 100
	hX = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if hX == rd {
		goto bA
	}
	re = 1
	if hX != re {
		goto ga
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(l)))
	if Gs == 12 {
		il = re
		goto bB
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eX == 0 {
		eY = 1
		goto bC
	}
	if 89478485 < uint32(eX) {
		iA = 0
		goto bD
	}
	hZ = 1
	rk = eX * 24
	eY = eX<<(uint(hZ)%32) | base.B2i32(11 < uint32(hZ<<(uint(0-base.I32_clz(rk-hZ))%32)-rk))
bC:
	rl = 0
	Gt = m.G0
	bS = Gt - 16
	m.G0 = bS
	zY = base.I64_extend_i32_u(eY) * 12
	if base.I32_wrap_i64(int64(uint64(zY)>>32)) != 0 {
		ij = rl
		goto bE
	}
	m.StepsLeft = b - 1
	h0 = Fn1061(m, base.I32_wrap_i64(zY))
	a = m.M
	b = m.StepsLeft
	if h0 == 0 {
		ij = rl
		goto bE
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l)))
	rm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if rm == 0 {
		ii = h1
		goto bF
	}
	eZ = h1
	h2 = h1
	do = h0
	h3 = rm
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(do))) = h4
	if h4 == 0 {
		bV = h2
		dp = h3
		goto bG
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h4&-1048576)))
	if bT == 0 {
		bV = h2
		dp = h3
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = do
	bU = bT + 128
	rn = bS + 8
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+273)))
	if Gu != 1 {
		goto al
	}
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT)+256))
	rp = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	if rp != 0 {
		goto gc
	}
gd:
	rt = *(*int32)(unsafe.Add(a, uint32(e0)+84))
	if rt != 0 {
		goto ge
	}
gf:
	Gz = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	if Gz != 0 {
		goto gg
	}
gh:
	*(*int32)(unsafe.Add(a, uint32(bU)+28)) = 0
	GB = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(bU)+28)) = GB
	GC = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	GD = *(*int32)(unsafe.Add(a, uint32(bU)+24))
	if uint32(GC) < uint32(GD) {
		goto al
	}
	m.StepsLeft = b - 1
	Fn3388(m, bT, 20)
	a = m.M
	b = m.StepsLeft
al:
	GE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	GF = *(*int32)(unsafe.Add(a, uint32(l)))
	bV = GF
	dp = GE
bG:
	rx = 4
	TB = *(*int64)(unsafe.Add(a, uint32(eZ+rx)))
	*(*int64)(unsafe.Add(a, uint32(do+rx))) = TB
	h7 = 12
	ry = eZ + h7
	rz = bV + dp*h7
	if uint32(ry) < uint32(rz) {
		eZ = ry
		h2 = bV
		do = do + h7
		h3 = dp
		goto gb
	}
	if dp == 0 {
		ii = bV
		goto bF
	}
	GG = m.G1
	bW = bV
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if aK == 0 {
		goto c
	}
	e1 = aK & -1048576
	rA = *(*int32)(unsafe.Add(a, uint32(e1)))
	if rA == 0 {
		goto gj
	}
	dq = rA
gk:
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = bW
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+273)))
	if GQ != 1 {
		goto c
	}
	GR = *(*int32)(unsafe.Add(a, uint32(dq)+156))
	if GR == bW {
		goto gl
	}
	ac = dq + 128
	GS = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if GS == 0 {
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	rD = -2
	ia = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	rE = ia * -480352335
	if uint32(rE) <= 1 {
		goto gm
	}
	e2 = rE & rD
gn:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	rG = int32(uint32(e2) >> (uint(rF) % 32))
	rH = rG << 2
	rI = dr + rH
	ib = *(*int32)(unsafe.Add(a, uint32(rI)))
	if ib == 0 {
		goto c
	}
	rJ = 32 - rF
	if dr != 0 {
		goto gp
	}
	rK = 0
gq:
	rL = dr + rK<<2
	if e2 == ib&-2 {
		goto gr
	}
gs:
	rM = -1
	rN = int32(int64(rM<<(uint(rJ)%32)) ^ int64(rM))
	rO = rN & (rG + 1)
	rP = dr + rO<<2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	if rQ == 0 {
		goto c
	}
	ic = 2
	id = rQ
	ie = rO
	rR = rP
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 == id&-2 {
		goto gu
	}
gv:
	rS = (ic + ie) & rN
	rT = dr + rS<<2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	if rU != 0 {
		ic = ic + 1
		id = rU
		ie = rS
		rR = rT
		goto gt
	}
c:
	rY = bW + 12
	if uint32(rY) < uint32(rz) {
		bW = rY
		goto gi
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(l)))
	ii = G2
bF:
	m.StepsLeft = b - 1
	Fn1062(m, ii)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(l))) = h0
	ij = 1
bE:
	m.G0 = bS + 16
	ik = ij
bH:
	iA = ik
bD:
	if iA == 0 {
		goto gw
	}
	sG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if sG == 0 {
		goto bA
	}
	sH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dv = sH
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	Hy = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Hy
	iB = *(*int32)(unsafe.Add(a, uint32(dv)))
	sI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if uint32(sI) <= uint32(iB) {
		goto gy
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e9 = *(*int32)(unsafe.Add(a, uint32(Hz+iB<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e9
	HA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	iC = HA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iC
	if iC == 0 {
		goto ai
	}
	HB = *(*int32)(unsafe.Add(a, uint32(dv+24)))
	HC = *(*int32)(unsafe.Add(a, uint32(dv+20)))
	HD = *(*int32)(unsafe.Add(a, uint32(c)+100))
	sJ = 12
	iD = HD + iC*sJ
	sK = iD - sJ
	*(*int32)(unsafe.Add(a, uint32(sK))) = e9
	if e9 == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e9&-1048576)))
	if b1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sK
	b2 = b1 + 128
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+273)))
	if HE != 1 {
		goto q
	}
	sL = *(*int32)(unsafe.Add(a, uint32(c)))
	fa = *(*int32)(unsafe.Add(a, uint32(b1)+256))
	sM = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	if sM != 0 {
		goto gz
	}
gA:
	sQ = *(*int32)(unsafe.Add(a, uint32(fa)+84))
	if sQ != 0 {
		goto gB
	}
gC:
	HJ = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	if HJ != 0 {
		goto gD
	}
gE:
	*(*int32)(unsafe.Add(a, uint32(b2)+28)) = 0
	HL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b2)+28)) = HL
	HM = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	HN = *(*int32)(unsafe.Add(a, uint32(b2)+24))
	if uint32(HM) < uint32(HN) {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3388(m, b1, 20)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(iD-4))) = HB
	*(*int32)(unsafe.Add(a, uint32(iD-8))) = HC
	HO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	HP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(HO))) = HP
	sU = dv + 28
	if sU != sH+sG*28 {
		dv = sU
		goto gx
	}
bA:
	HQ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 28
	sV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sV
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25377460
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = HQ
	q = c + 36
	iG = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if iG == sV {
		goto bI
	}
	HR = m.G0
	b3 = HR - 16
	m.G0 = b3
	sW = 1
	if iG != sW {
		goto gF
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if iJ == 24 {
		iX = sW
		goto bJ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dw == 0 {
		goto gG
	}
	if 44739242 < uint32(dw) {
		cd = 0
		goto P
	}
	iK = 1
	s2 = dw * 48
	dx = iJ
	fb = dw
	fc = dw<<(uint(iK)%32) | base.B2i32(23 < uint32(iK<<(uint(0-base.I32_clz(s2-iK))%32)-s2))
bK:
	m.StepsLeft = b - 1
	iL = Fn1061(m, fc*24)
	a = m.M
	b = m.StepsLeft
	if iL == 0 {
		cd = 0
		goto P
	}
	if fb == 0 {
		iW = dx
		goto bL
	}
	iM = dx
	aM = iL
	bh = dx
	iN = fb
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = iO
	if iO == 0 {
		b6 = iM
		dy = iN
		goto bM
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(iO&-1048576)))
	if b4 == 0 {
		b6 = iM
		dy = iN
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = aM
	b5 = b4 + 128
	s3 = b3 + 12
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+273)))
	if HS != 1 {
		goto am
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	fd = *(*int32)(unsafe.Add(a, uint32(b4)+256))
	s5 = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if s5 != 0 {
		goto gI
	}
gJ:
	s9 = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	if s9 != 0 {
		goto gK
	}
gL:
	HX = *(*int32)(unsafe.Add(a, uint32(b5)+28))
	if HX != 0 {
		goto gM
	}
gN:
	*(*int32)(unsafe.Add(a, uint32(b5)+28)) = 0
	HZ = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(b5)+28)) = HZ
	H0 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	H1 = *(*int32)(unsafe.Add(a, uint32(b5)+24))
	if uint32(H0) < uint32(H1) {
		goto am
	}
	m.StepsLeft = b - 1
	Fn3388(m, b4, 20)
	a = m.M
	b = m.StepsLeft
am:
	H2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	H3 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = H3
	dy = H2
bM:
	td = 4
	H4 = *(*int32)(unsafe.Add(a, uint32(bh+td)))
	*(*int32)(unsafe.Add(a, uint32(aM+td))) = H4
	te = 8
	H5 = *(*int32)(unsafe.Add(a, uint32(bh+te)))
	*(*int32)(unsafe.Add(a, uint32(aM+te))) = H5
	tf = 12
	TD = *(*int64)(unsafe.Add(a, uint32(bh+tf)))
	*(*int64)(unsafe.Add(a, uint32(aM+tf))) = TD
	tg = 20
	H6 = *(*int32)(unsafe.Add(a, uint32(bh+tg)))
	*(*int32)(unsafe.Add(a, uint32(aM+tg))) = H6
	iR = 24
	th = bh + iR
	ti = b6 + dy*iR
	if uint32(th) < uint32(ti) {
		iM = b6
		aM = aM + iR
		bh = th
		iN = dy
		goto gH
	}
	if dy == 0 {
		iW = b6
		goto bL
	}
	aN = b6
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H7 = m.G0
	fe = H7 - 16
	m.G0 = fe
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if b7 == 0 {
		goto Q
	}
	ff = b7 & -1048576
	H8 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if H8 != 0 {
		goto Q
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ff)+32))
	H9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iS)+8))))
	if H9 == 0 {
		goto Q
	}
	Ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ff+int32(uint32(b7)>>6)&16380-192)))))
	if int32(uint32(Ia)>>(uint(int32(uint32(b7)>>3))%32))&1 != 0 {
		goto Q
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+16)))
	if Ib == 1 {
		goto gP
	}
gQ:
	Ig = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(b7&-4096)+4)))
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Ig, b7, Ii)
	a = m.M
	b = m.StepsLeft
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if b8 == 0 {
		goto R
	}
	fg = b8 & -1048576
	Ij = *(*int32)(unsafe.Add(a, uint32(fg)))
	if Ij != 0 {
		goto R
	}
	iT = *(*int32)(unsafe.Add(a, uint32(fg)+32))
	Ik = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iT)+8))))
	if Ik == 0 {
		goto R
	}
	Il = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fg+int32(uint32(b8)>>6)&16380-192)))))
	if int32(uint32(Il)>>(uint(int32(uint32(b8)>>3))%32))&1 != 0 {
		goto R
	}
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+16)))
	if Im == 1 {
		goto gR
	}
gS:
	Ir = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(b8&-4096)+4)))
	It = *(*int32)(unsafe.Add(a, uint32(Is<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Ir, b8, It)
	a = m.M
	b = m.StepsLeft
R:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto r
	}
	fh = aO & -1048576
	tj = *(*int32)(unsafe.Add(a, uint32(fh)))
	if tj == 0 {
		goto gT
	}
	dz = tj
gU:
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = aN
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+273)))
	if IE != 1 {
		goto r
	}
	IF = *(*int32)(unsafe.Add(a, uint32(dz)+156))
	if aN == IF {
		goto gV
	}
	m.StepsLeft = b - 1
	Fn1413(m, dz+128, fe+12)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = fe + 16
	tm = aN + 24
	if uint32(tm) < uint32(ti) {
		aN = tm
		goto gO
	}
	IG = *(*int32)(unsafe.Add(a, uint32(q)))
	iW = IG
bL:
	m.StepsLeft = b - 1
	Fn1062(m, iW)
	a = m.M
	b = m.StepsLeft
	tL = iL
	tM = fc
gW:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = tM
	*(*int32)(unsafe.Add(a, uint32(q))) = tL
	cd = 1
P:
	m.G0 = b3 + 16
	if cd == 0 {
		goto gX
	}
	tN = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if tN == 0 {
		goto bI
	}
	tO = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dB = l0 + 24
	aS = tO
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Jt = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Jt
	i7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	tP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if uint32(tP) <= uint32(i7) {
		goto gZ
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fn = *(*int32)(unsafe.Add(a, uint32(Ju+i7<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	Jv = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Jv
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if aT != 0 {
		goto g0
	}
g1:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(dB))) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c + 72
	aU = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if aU != 0 {
		goto g2
	}
g3:
	JS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ja = JS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ja
	if ja == 0 {
		goto ai
	}
	jb = 24
	JT = *(*int32)(unsafe.Add(a, uint32(aS+jb)))
	JU = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	JW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ce = JW + ja*jb
	tS = ce - jb
	*(*int32)(unsafe.Add(a, uint32(tS))) = fn
	if fn == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(fn&-1048576)))
	if cf == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = tS
	cg = cf + 128
	tT = c + 124
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+273)))
	if JX != 1 {
		goto s
	}
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	fo = *(*int32)(unsafe.Add(a, uint32(cf)+256))
	tV = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if tV != 0 {
		goto g4
	}
g5:
	tZ = *(*int32)(unsafe.Add(a, uint32(fo)+84))
	if tZ != 0 {
		goto g6
	}
g7:
	J2 = *(*int32)(unsafe.Add(a, uint32(cg)+28))
	if J2 != 0 {
		goto g8
	}
g9:
	*(*int32)(unsafe.Add(a, uint32(cg)+28)) = 0
	J4 = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(cg)+28)) = J4
	J5 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	J6 = *(*int32)(unsafe.Add(a, uint32(cg)+24))
	if uint32(J5) < uint32(J6) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3388(m, cf, 20)
	a = m.M
	b = m.StepsLeft
s:
	J7 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(ce-20))) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(ce-4))) = JT
	*(*int32)(unsafe.Add(a, uint32(ce-8))) = JU
	*(*uint8)(unsafe.Add(a, uint32(ce-12))) = uint8(JV)
	*(*int32)(unsafe.Add(a, uint32(ce-16))) = J8
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(J9))) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Kc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(Kb))) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(c)))
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Kd))) = Ke
	t3 = aS + 28
	if t3 != tO+tN*28 {
		aS = t3
		goto gY
	}
bI:
	Kf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 4
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(c))) = 25377480
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Kf
	ae = c + 12
	m.StepsLeft = b - 1
	Kg = Fn1748(m, l0, h, C, u+40, ae)
	a = m.M
	b = m.StepsLeft
	if Kg == dE {
		dO = dE
		goto an
	}
	m.StepsLeft = b - 1
	Kh = Fn1748(m, l0, h, C, u+52, ae)
	a = m.M
	b = m.StepsLeft
	if Kh == 0 {
		dO = dE
		goto an
	}
	m.StepsLeft = b - 1
	Ki = Fn1748(m, l0, h, C, u - -64, ae)
	a = m.M
	b = m.StepsLeft
	if Ki == 0 {
		dO = dE
		goto an
	}
	m.StepsLeft = b - 1
	s = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = s
	dF = *(*int32)(unsafe.Add(a, uint32(u)+80))
	if dF != 0 {
		goto hb
	}
	ul = 0
hc:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ul + dF
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	Kp = *(*int32)(unsafe.Add(a, uint32(bx)))
	um = *(*int32)(unsafe.Add(a, uint32(Kp+48)))
	jt = *(*int32)(unsafe.Add(a, uint32(um)+144))
	*(*int32)(unsafe.Add(a, uint32(um)+144)) = s
	if jt != 0 {
		goto hd
	}
he:
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = uo
	up = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(up)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	Kq = 25516024
	fs = c + 72
	Kr = m.G0
	ap = Kr - 16
	m.G0 = ap
	ju = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+8)))
	if uq == up {
		goto hf
	}
	af = uq
hg:
	switch af {
	case 0, 9, 10, 11:
		goto hh
	case 1:
		goto hi
	case 2, 3, 4:
		aV = 0
		aW = af
		goto l
	case 5, 6, 7:
		goto hj
	default:
	case 13, 14, 15:
		goto hk
	case 17, 18, 19:
		goto hl
	case 21, 22, 23:
		goto hm
	case 25, 26, 27:
		us = af
		goto bN
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	o7 = 0
	m.StepsLeft = b - 1
	g6 = Fn1061(m, g5<<2)
	a = m.M
	b = m.StepsLeft
	if g6 == o7 {
		bL = o7
		goto O
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if o8 == 0 {
		goto bO
	}
	o9 = 4
	dc = g6
	bF = o9
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	if g7 != 0 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
bP:
	pG = 4
	pH = bF + pG
	if uint32(pH) < uint32(o8<<2+o9) {
		dc = dc + pG
		bF = pH
		goto hn
	}
	pI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if pI == 0 {
		goto bO
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(C)))
	DE = m.G1
	bI = pJ
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == 0 {
		goto d
	}
	bK = bJ & -1048576
	pK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if pK == 0 {
		goto hq
	}
	df = pK
hr:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bI
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(df)+273)))
	if DO != 1 {
		goto d
	}
	DP = *(*int32)(unsafe.Add(a, uint32(df)+156))
	if DP == bI {
		goto hs
	}
	aa = df + 128
	DQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if DQ == 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	pN = -2
	hj = *(*int32)(unsafe.Add(a, uint32(F+12)))
	pO = hj * -480352335
	if uint32(pO) <= 1 {
		goto ht
	}
	eH = pO & pN
hu:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	pQ = int32(uint32(eH) >> (uint(pP) % 32))
	pR = pQ << 2
	pS = dg + pR
	hk = *(*int32)(unsafe.Add(a, uint32(pS)))
	if hk == 0 {
		goto d
	}
	pT = 32 - pP
	if dg != 0 {
		goto hv
	}
	pU = 0
hw:
	pV = dg + pU<<2
	if eH == hk&-2 {
		goto hx
	}
hy:
	pW = -1
	pX = int32(int64(pW<<(uint(pT)%32)) ^ int64(pW))
	pY = pX & (pQ + 1)
	pZ = dg + pY<<2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if p0 == 0 {
		goto d
	}
	hl = 2
	hm = p0
	hn = pY
	p1 = pZ
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eH == hm&-2 {
		goto hA
	}
hB:
	p2 = (hl + hn) & pX
	p3 = dg + p2<<2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	if p4 != 0 {
		hl = hl + 1
		hm = p4
		hn = p2
		p1 = p3
		goto hz
	}
d:
	p8 = bI + 4
	if uint32(p8) < uint32(pJ+pI<<2) {
		bI = p8
		goto hp
	}
bO:
	p9 = g6
	qa = g5
	goto fq
e9:
	gF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gG = gF + gE
	if base.B2i32(uint32(gG) < uint32(gF))|base.B2i32(268435455 < uint32(gG)) != 0 {
		bL = 0
		goto O
	}
	n1 = 0
	n2 = 2
	n3 = (n1 - base.I32_clz(gG<<(uint(n2)%32)-1)) & 31
	if uint32(n3) < uint32(n2) {
		bL = n1
		goto O
	}
	n4 = int32(uint32(int32(1)<<(uint(n3)%32)) >> 2)
	n5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if n5 != 4 {
		ex = n5
		gI = gF
		ey = n4
		goto bq
	}
	g5 = n4
	goto bp
fb:
	n8 = gK & -1048576
	c8 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if c8 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bz
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+273)))
	if CF != 1 {
		goto h
	}
	CG = *(*int32)(unsafe.Add(a, uint32(c8)+156))
	if CG == bz {
		goto hC
	}
	X = c8 + 128
	CH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if CH == 0 {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	n9 = -2
	gL = *(*int32)(unsafe.Add(a, uint32(F+12)))
	oa = gL * -480352335
	if uint32(oa) <= 1 {
		goto hD
	}
	ez = oa & n9
hE:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	oc = int32(uint32(ez) >> (uint(ob) % 32))
	od = oc << 2
	oe = c9 + od
	gM = *(*int32)(unsafe.Add(a, uint32(oe)))
	if gM == 0 {
		goto h
	}
	of = 32 - ob
	if c9 != 0 {
		goto hF
	}
	og = 0
hG:
	oh = c9 + og<<2
	if ez == gM&-2 {
		goto hH
	}
hI:
	oi = -1
	oj = int32(int64(oi<<(uint(of)%32)) ^ int64(oi))
	ok = oj & (oc + 1)
	ol = c9 + ok<<2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	if om == 0 {
		goto h
	}
	gN = 2
	gO = om
	gP = ok
	on = ol
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ez == gO&-2 {
		goto hK
	}
hL:
	oo = (gN + gP) & oj
	op = c9 + oo<<2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	if oq != 0 {
		gN = gN + 1
		gO = oq
		gP = oo
		on = op
		goto hJ
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c7))) = gK
	bA = *(*int32)(unsafe.Add(a, uint32(n8)))
	if bA == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c7
	bB = bA + 128
	ou = F + 12
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+273)))
	if CP != 1 {
		goto ao
	}
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	eB = *(*int32)(unsafe.Add(a, uint32(bA)+256))
	ow = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	if ow != 0 {
		goto hM
	}
hN:
	oA = *(*int32)(unsafe.Add(a, uint32(eB)+84))
	if oA != 0 {
		goto hO
	}
hP:
	CU = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	if CU != 0 {
		goto hQ
	}
hR:
	*(*int32)(unsafe.Add(a, uint32(bB)+28)) = 0
	CW = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(bB)+28)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	CY = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	if uint32(CX) < uint32(CY) {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn3388(m, bA, 20)
	a = m.M
	b = m.StepsLeft
ao:
	goto bs
hC:
	*(*int32)(unsafe.Add(a, uint32(c8)+156)) = 0
	goto h
hD:
	ez = n9
	goto hE
hF:
	og = int32(1) << (uint(of) % 32)
	goto hG
bQ:
	if uint32(gQ) < 2 {
		goto h
	}
	if gQ&1 != 0 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
hT:
	CL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	os = 1
	ot = CL - os
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ot
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	CN = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if CN != 0 {
		goto hU
	}
	eA = 0
hV:
	if base.B2i32(uint32(eA) < 5)|base.B2i32(uint32(int32(uint32(eA)>>2)) < uint32(ot)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	CO = Fn1135(m, X, int32(uint32(eA)>>1))
	a = m.M
	b = m.StepsLeft
	goto h
hH:
	CI = *(*int32)(unsafe.Add(a, uint32(od+oh)))
	if CI == gL {
		gQ = gM
		gR = oe
		goto bQ
	}
	goto hI
hK:
	CJ = *(*int32)(unsafe.Add(a, uint32(oh+gP<<2)))
	if CJ == gL {
		gQ = gO
		gR = on
		goto bQ
	}
	goto hL
hS:
	or = 1
	*(*int32)(unsafe.Add(a, uint32(gR))) = or
	CK = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = CK + or
	goto hT
hU:
	eA = os << (uint(32-CM) % 32)
	goto hV
hW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hM:
	CQ = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	gS = CQ
	ox = ow << 2
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CR = *(*int32)(unsafe.Add(a, uint32(gS)))
	if uint32(ov-CR) <= 1048575 {
		goto ao
	}
	oy = 4
	oz = ox - oy
	if oz != 0 {
		gS = gS + oy
		ox = oz
		goto hX
	}
	goto hN
hO:
	CS = *(*int32)(unsafe.Add(a, uint32(eB)+80))
	gT = CS
	oB = oA << 2
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CT = *(*int32)(unsafe.Add(a, uint32(gT)))
	if uint32(ov-CT) <= 1048575 {
		goto ao
	}
	oC = 4
	oD = oB - oC
	if oD != 0 {
		gT = gT + oC
		oB = oD
		goto hY
	}
	goto hP
hQ:
	m.StepsLeft = b - 1
	CV = Fn1535(m, bB, bA+156)
	a = m.M
	b = m.StepsLeft
	if CV == 0 {
		goto hW
	}
	goto hR
fc:
	g4 = gU
	goto br
fe:
	gV = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	C0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gV)+8))))
	if C0 == 0 {
		goto b
	}
	C1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE+int32(uint32(bD)>>6)&16380-192)))))
	if int32(uint32(C1)>>(uint(int32(uint32(bD)>>3))%32))&1 != 0 {
		gW = bE
		goto bR
	}
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+16)))
	if C2 == 1 {
		goto hZ
	}
h0:
	C6 = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(bD&-4096)+4)))
	C8 = *(*int32)(unsafe.Add(a, uint32(C7<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, C6, bD, C8)
	a = m.M
	b = m.StepsLeft
	oJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if oJ == 0 {
		goto b
	}
	gW = oJ & -1048576
bR:
	oK = *(*int32)(unsafe.Add(a, uint32(gW)))
	if oK == 0 {
		goto b
	}
	da = oK
	goto ff
hZ:
	C3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+68))
	C5 = *(*int32)(unsafe.Add(a, uint32(CZ+172)))
	if C4 != C5 {
		gW = bE
		goto bR
	}
	goto h0
fg:
	*(*int32)(unsafe.Add(a, uint32(da)+156)) = 0
	goto b
fh:
	eC = oL
	goto fi
fj:
	oS = int32(1) << (uint(oR) % 32)
	goto fk
bS:
	if uint32(g2) < 2 {
		goto b
	}
	if g2&1 != 0 {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
h2:
	Df = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	o4 = 1
	o5 = Df - o4
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = o5
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Dh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Dh != 0 {
		goto h3
	}
	eD = 0
h4:
	if base.B2i32(uint32(eD) < 5)|base.B2i32(uint32(int32(uint32(eD)>>2)) < uint32(o5)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Di = Fn1135(m, Y, int32(uint32(eD)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
fl:
	Dc = *(*int32)(unsafe.Add(a, uint32(oP+oT)))
	if Dc == gX {
		g2 = gY
		g3 = oQ
		goto bS
	}
	goto fm
fo:
	Dd = *(*int32)(unsafe.Add(a, uint32(oT+g1<<2)))
	if Dd == gX {
		g2 = g0
		g3 = oZ
		goto bS
	}
	goto fp
h1:
	o3 = 1
	*(*int32)(unsafe.Add(a, uint32(g3))) = o3
	De = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = De + o3
	goto h2
h3:
	eD = o4 << (uint(32-Dg) % 32)
	goto h4
ho:
	pa = g7 & -1048576
	dd = *(*int32)(unsafe.Add(a, uint32(pa)))
	if dd == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bF
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+273)))
	if Dk != 1 {
		goto i
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(dd)+156))
	if Dl == bF {
		goto h5
	}
	Z = dd + 128
	Dm = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if Dm == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	pb = -2
	g8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	pc = g8 * -480352335
	if uint32(pc) <= 1 {
		goto h6
	}
	eE = pc & pb
h7:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	pe = int32(uint32(eE) >> (uint(pd) % 32))
	pf = pe << 2
	pg = de + pf
	g9 = *(*int32)(unsafe.Add(a, uint32(pg)))
	if g9 == 0 {
		goto i
	}
	ph = 32 - pd
	if de != 0 {
		goto h8
	}
	pi = 0
h9:
	pj = de + pi<<2
	if eE == g9&-2 {
		goto ia
	}
ib:
	pk = -1
	pl = int32(int64(pk<<(uint(ph)%32)) ^ int64(pk))
	pm = pl & (pe + 1)
	pn = de + pm<<2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	if po == 0 {
		goto i
	}
	ha = 2
	hb = po
	hc = pm
	pp = pn
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eE == hb&-2 {
		goto id
	}
ie:
	pq = (ha + hc) & pl
	pr = de + pq<<2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	if ps != 0 {
		ha = ha + 1
		hb = ps
		hc = pq
		pp = pr
		goto ic
	}
i:
	*(*int32)(unsafe.Add(a, uint32(dc))) = g7
	bG = *(*int32)(unsafe.Add(a, uint32(pa)))
	if bG == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dc
	bH = bG + 128
	pw = F + 12
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+273)))
	if Du != 1 {
		goto ap
	}
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	eG = *(*int32)(unsafe.Add(a, uint32(bG)+256))
	py = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if py != 0 {
		goto ig
	}
ih:
	pC = *(*int32)(unsafe.Add(a, uint32(eG)+84))
	if pC != 0 {
		goto ii
	}
ij:
	Dz = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	if Dz != 0 {
		goto ik
	}
il:
	*(*int32)(unsafe.Add(a, uint32(bH)+28)) = 0
	DB = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(bH)+28)) = DB
	DC = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	DD = *(*int32)(unsafe.Add(a, uint32(bH)+24))
	if uint32(DC) < uint32(DD) {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn3388(m, bG, 20)
	a = m.M
	b = m.StepsLeft
ap:
	goto bP
h5:
	*(*int32)(unsafe.Add(a, uint32(dd)+156)) = 0
	goto i
h6:
	eE = pb
	goto h7
h8:
	pi = int32(1) << (uint(ph) % 32)
	goto h9
bT:
	if uint32(hd) < 2 {
		goto i
	}
	if hd&1 != 0 {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
in:
	Dq = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	pu = 1
	pv = Dq - pu
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = pv
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	Ds = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if Ds != 0 {
		goto io
	}
	eF = 0
ip:
	if base.B2i32(uint32(eF) < 5)|base.B2i32(uint32(int32(uint32(eF)>>2)) < uint32(pv)) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Dt = Fn1135(m, Z, int32(uint32(eF)>>1))
	a = m.M
	b = m.StepsLeft
	goto i
ia:
	Dn = *(*int32)(unsafe.Add(a, uint32(pf+pj)))
	if Dn == g8 {
		hd = g9
		he = pg
		goto bT
	}
	goto ib
id:
	Do = *(*int32)(unsafe.Add(a, uint32(pj+hc<<2)))
	if Do == g8 {
		hd = hb
		he = pp
		goto bT
	}
	goto ie
im:
	pt = 1
	*(*int32)(unsafe.Add(a, uint32(he))) = pt
	Dp = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = Dp + pt
	goto in
io:
	eF = pu << (uint(32-Dr) % 32)
	goto ip
iq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	Dv = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	hf = Dv
	pz = py << 2
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(hf)))
	if uint32(px-Dw) <= 1048575 {
		goto ap
	}
	pA = 4
	pB = pz - pA
	if pB != 0 {
		hf = hf + pA
		pz = pB
		goto ir
	}
	goto ih
ii:
	Dx = *(*int32)(unsafe.Add(a, uint32(eG)+80))
	hg = Dx
	pD = pC << 2
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(hg)))
	if uint32(px-Dy) <= 1048575 {
		goto ap
	}
	pE = 4
	pF = pD - pE
	if pF != 0 {
		hg = hg + pE
		pD = pF
		goto is
	}
	goto ij
ik:
	m.StepsLeft = b - 1
	DA = Fn1535(m, bH, bG+156)
	a = m.M
	b = m.StepsLeft
	if DA == 0 {
		goto iq
	}
	goto il
hq:
	hh = *(*int32)(unsafe.Add(a, uint32(bK)+32))
	DF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hh)+8))))
	if DF == 0 {
		goto d
	}
	DG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK+int32(uint32(bJ)>>6)&16380-192)))))
	if int32(uint32(DG)>>(uint(int32(uint32(bJ)>>3))%32))&1 != 0 {
		hi = bK
		goto bU
	}
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+16)))
	if DH == 1 {
		goto it
	}
iu:
	DL = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(bJ&-4096)+4)))
	DN = *(*int32)(unsafe.Add(a, uint32(DM<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, DL, bJ, DN)
	a = m.M
	b = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if pL == 0 {
		goto d
	}
	hi = pL & -1048576
bU:
	pM = *(*int32)(unsafe.Add(a, uint32(hi)))
	if pM == 0 {
		goto d
	}
	df = pM
	goto hr
it:
	DI = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+68))
	DK = *(*int32)(unsafe.Add(a, uint32(DE+172)))
	if DJ != DK {
		hi = bK
		goto bU
	}
	goto iu
hs:
	*(*int32)(unsafe.Add(a, uint32(df)+156)) = 0
	goto d
ht:
	eH = pN
	goto hu
hv:
	pU = int32(1) << (uint(pT) % 32)
	goto hw
bV:
	if uint32(ho) < 2 {
		goto d
	}
	if ho&1 != 0 {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
iw:
	DU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	p6 = 1
	p7 = DU - p6
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = p7
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	DW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if DW != 0 {
		goto ix
	}
	eI = 0
iy:
	if base.B2i32(uint32(eI) < 5)|base.B2i32(uint32(int32(uint32(eI)>>2)) < uint32(p7)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	DX = Fn1135(m, aa, int32(uint32(eI)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
hx:
	DR = *(*int32)(unsafe.Add(a, uint32(pR+pV)))
	if DR == hj {
		ho = hk
		hp = pS
		goto bV
	}
	goto hy
hA:
	DS = *(*int32)(unsafe.Add(a, uint32(pV+hn<<2)))
	if DS == hj {
		ho = hm
		hp = p1
		goto bV
	}
	goto hB
iv:
	p5 = 1
	*(*int32)(unsafe.Add(a, uint32(hp))) = p5
	DT = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = DT + p5
	goto iw
ix:
	eI = p6 << (uint(32-DV) % 32)
	goto iy
aQ:
	cv = c + 88
	NE = m.G0
	fO = NE - 16
	m.G0 = fO
	*(*int32)(unsafe.Add(a, uint32(cv))) = 25377440
	NF = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	NG = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(NF))) = NG
	kf = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	wh = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	if wh != 0 {
		goto iz
	}
	ki = kf
iA:
	if ki != 12 {
		goto iB
	}
iC:
	m.G0 = fO + 16
	kj = ke
	goto bt
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25377460
	M2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	M3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(M2))) = M3
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	wc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if wc != 0 {
		goto iD
	}
	kd = j8
iE:
	if kd == 24 {
		ke = fJ
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, kd)
	a = m.M
	b = m.StepsLeft
	ke = fJ
	goto aQ
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25377480
	MY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	MZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(MY))) = MZ
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wa != 0 {
		goto iF
	}
	j7 = j5
iG:
	if j7 == 28 {
		fJ = dO
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1062(m, j7)
	a = m.M
	b = m.StepsLeft
	fJ = dO
	goto aR
bW:
	v8 = c + 124
	j4 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = 0
	if j4 != 0 {
		goto iH
	}
iI:
	dO = v7
	goto an
bX:
	MX = 1
	*(*uint8)(unsafe.Add(a, uint32(f+16)+73)) = uint8(MX)
	v7 = 0
	goto bW
gX:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	fJ = 0
	goto aR
gZ:
	MV = m.G0
	fI = MV - 16
	m.G0 = fI
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = tP
	*(*int32)(unsafe.Add(a, uint32(fI))) = i7
	m.StepsLeft = b - 1
	MW = Fn10873(m, 8584077, fI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = MW
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ke = 0
	goto aQ
gy:
	MT = m.G0
	fH = MT - 16
	m.G0 = fH
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = sI
	*(*int32)(unsafe.Add(a, uint32(fH))) = iB
	m.StepsLeft = b - 1
	MU = Fn10873(m, 8584077, fH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = MU
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	MR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	MS = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(MR))) = MS
	kj = 0
	goto bt
iJ:
	MP = m.G0
	a1 = MP - 1056
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = 8579281
	j3 = a1 + 32
	m.StepsLeft = b - 1
	Fn3720(m, j3, 8452071, a1+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(a1))) = j3
	MQ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn973(m, MQ, 8631474, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = j3
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	MN = m.G0
	fG = MN - 16
	m.G0 = fG
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = qg
	*(*int32)(unsafe.Add(a, uint32(fG))) = eJ
	m.StepsLeft = b - 1
	MO = Fn10873(m, 8584077, fG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = MO
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(K))) = qb
	goto f9
fL:
	m.StepsLeft = b - 1
	DZ = Fn1749(m, bM, hq)
	a = m.M
	b = m.StepsLeft
	if DZ == 0 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hr
	D0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D0
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(aE))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	eJ = hr
	hs = 4
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qg = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if uint32(qg) <= uint32(eJ) {
		goto iK
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	qh = D1 + hs
	be = *(*int32)(unsafe.Add(a, uint32(qh-4)))
	if be&-268435456 == 268435456 {
		goto iN
	}
	ht = be & -268238848
	if ht != 537001984 {
		goto iO
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[11])))
	dh = D9 + be&65535<<2
aq:
	qj = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = qj
	bf = *(*int32)(unsafe.Add(a, uint32(qh)))
	if bf&-268435456 == 268435456 {
		goto iP
	}
	hu = bf & -268238848
	if hu != 537001984 {
		goto iQ
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[11])))
	di = Ej + bf&65535<<2
ar:
	Em = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Em
	En = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hv = En + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = hv
	if hv == 0 {
		goto ai
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ql = Eo + hv<<3
	*(*int32)(unsafe.Add(a, uint32(ql-8))) = qj
	qm = ql - 4
	hw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(qm))) = hw
	if hw == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(hw&-1048576)))
	if bN == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = qm
	bO = bN + 32
	qn = c + 72
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+273)))
	if Ep != 1 {
		goto t
	}
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	eK = *(*int32)(unsafe.Add(a, uint32(bN)+256))
	qp = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	if qp != 0 {
		goto iR
	}
iS:
	qt = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	if qt != 0 {
		goto iT
	}
iU:
	Eu = *(*int32)(unsafe.Add(a, uint32(bO)+28))
	if Eu != 0 {
		goto iV
	}
iW:
	*(*int32)(unsafe.Add(a, uint32(bO)+28)) = 0
	Ew = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(bO)+28)) = Ew
	Ex = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	Ey = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	if uint32(Ex) < uint32(Ey) {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3388(m, bN, 28)
	a = m.M
	b = m.StepsLeft
t:
	qx = eJ + 1
	if hq != qx {
		eJ = qx
		hs = hs + 8
		goto iM
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(c)))
	EA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Ez))) = EA
	EB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	EC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(EB))) = EC
	goto fM
iL:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dm = 0
	goto f1
iN:
	qi = be & 268435455
	D2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(D2) <= uint32(qi) {
		goto o
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(h)))
	dh = D3 + qi<<2
	goto aq
iX:
	Ea = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[11])))
	dh = Eb + be&255<<2 + 17408
	goto aq
iO:
	if ht == 536936448 {
		D6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[11])))
		dh = D7 + be&255<<2 + 16384
		goto aq
	}
	if ht != 536870912 {
		goto iX
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[12])))
	dh = D5 + be&65535<<2
	goto aq
iP:
	qk = bf & 268435455
	Ec = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(Ec) <= uint32(qk) {
		goto o
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(h)))
	di = Ed + qk<<2
	goto ar
iY:
	Ek = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[11])))
	di = El + bf&255<<2 + 17408
	goto ar
iQ:
	if hu == 536936448 {
		Eg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[11])))
		di = Eh + bf&255<<2 + 16384
		goto ar
	}
	if hu != 536870912 {
		goto iY
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[12])))
	di = Ef + bf&65535<<2
	goto ar
iZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iR:
	Eq = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	hx = Eq
	qq = qp << 2
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Er = *(*int32)(unsafe.Add(a, uint32(hx)))
	if uint32(qo-Er) <= 1048575 {
		goto t
	}
	qr = 4
	qs = qq - qr
	if qs != 0 {
		hx = hx + qr
		qq = qs
		goto i0
	}
	goto iS
iT:
	Es = *(*int32)(unsafe.Add(a, uint32(eK)+80))
	hy = Es
	qu = qt << 2
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Et = *(*int32)(unsafe.Add(a, uint32(hy)))
	if uint32(qo-Et) <= 1048575 {
		goto t
	}
	qv = 4
	qw = qu - qv
	if qw != 0 {
		hy = hy + qv
		qu = qw
		goto i1
	}
	goto iU
iV:
	m.StepsLeft = b - 1
	Ev = Fn1535(m, bO, bN+60)
	a = m.M
	b = m.StepsLeft
	if Ev == 0 {
		goto iZ
	}
	goto iW
fN:
	qy = bg & 268435455
	ED = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ED) <= uint32(qy) {
		goto o
	}
	EE = *(*int32)(unsafe.Add(a, uint32(h)))
	dj = EE + qy<<2
	goto aj
i2:
	EL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[11])))
	dj = EM + bg&255<<2 + 17408
	goto aj
fO:
	if hz == 536936448 {
		EH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[11])))
		dj = EI + bg&255<<2 + 16384
		goto aj
	}
	if hz != 536870912 {
		goto i2
	}
	EF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[12])))
	dj = EG + bg&65535<<2
	goto aj
i3:
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	aH = 0
	goto fR
fQ:
	eM = *(*int32)(unsafe.Add(a, uint32(eL+4)))
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if EV&16 != 0 {
		goto i4
	}
	m.StepsLeft = b - 1
	hA = Fn5955(m, eM, l0)
	a = m.M
	b = m.StepsLeft
	hB = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = hA
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = hC
	if hA == 0 {
		goto i3
	}
	EW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = hA
	qF = EW
	qG = hC
	qH = hB
i5:
	qI = 2
	hD = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[12])))
	eN = *(*int32)(unsafe.Add(a, uint32(hD)+972))
	if Q == eN {
		aG = qI
		goto n
	}
	hE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	EX = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if hE != EX {
		goto bY
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if EY&8 != 0 {
		goto i6
	}
i7:
	m.StepsLeft = b - 1
	E0 = Fn5958(m, Q, eN)
	a = m.M
	b = m.StepsLeft
	if E0 != 0 {
		aG = qI
		goto n
	}
bY:
	qJ = 3
	eO = *(*int32)(unsafe.Add(a, uint32(hD)+272))
	if Q == eO {
		aG = qJ
		goto n
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if hE != E1 {
		goto bZ
	}
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if E2&8 != 0 {
		goto i8
	}
i9:
	m.StepsLeft = b - 1
	E4 = Fn5958(m, Q, eO)
	a = m.M
	b = m.StepsLeft
	if E4 != 0 {
		aG = qJ
		goto n
	}
bZ:
	eP = *(*int32)(unsafe.Add(a, uint32(hD)+1768))
	if eP != Q {
		goto ja
	}
jb:
	aG = 5
n:
	*(*int32)(unsafe.Add(a, uint32(qH))) = qG
	hG = aG
	goto by
i4:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = eM
	qD = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = qE
	Q = eM
	qF = qB
	qG = qE
	qH = qD
	goto i5
i6:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if EZ&8 != 0 {
		goto bY
	}
	goto i7
i8:
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if E3&8 != 0 {
		goto bZ
	}
	goto i9
ja:
	hF = 0
	E5 = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if hE != E5 {
		aG = hF
		goto n
	}
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if E6&8 != 0 {
		goto jc
	}
jd:
	m.StepsLeft = b - 1
	E8 = Fn5958(m, Q, eP)
	a = m.M
	b = m.StepsLeft
	if E8 == 0 {
		aG = hF
		goto n
	}
	goto jb
jc:
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if E7&8 != 0 {
		aG = hF
		goto n
	}
	goto jd
fS:
	hM = 0
	hN = hH
	hO = K
	goto bz
fT:
	qM = aI & 268435455
	Fa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(Fa) <= uint32(qM) {
		goto o
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(h)))
	dk = Fb + qM<<2
	goto ak
je:
	Fi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[11])))
	dk = Fj + aI&255<<2 + 17408
	goto ak
fU:
	if hI == 536936448 {
		Fe = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[11])))
		dk = Ff + aI&255<<2 + 16384
		goto ak
	}
	if hI != 536870912 {
		goto je
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[12])))
	dk = Fd + aI&65535<<2
	goto ak
fV:
	zX = base.I64_extend_i32_u(dl) | -489626271744
	goto fW
aP:
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if Fn != 1 {
		goto p
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)))
	if Fo != 0 {
		goto p
	}
	if qN != 0 {
		goto jf
	}
jg:
	*(*int64)(unsafe.Add(a, uint32(r)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = aH
	Fq = *(*int32)(unsafe.Add(a, uint32(r)+172))
	Fr = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if uint32(Fq) < uint32(Fr) {
		goto p
	}
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+272)))
	if Fs == 0 {
		goto jh
	}
ji:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+256))
	qT = *(*int32)(unsafe.Add(a, uint32(ao)+144))
	Fv = *(*int32)(unsafe.Add(a, uint32(qT)))
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+968))
	if Fw == 3 {
		goto b0
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(ao)+204))
	if Fx != 99 {
		goto b0
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao)+208)) = Fy
	Fz = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	hK = Fz - 1
	qU = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if uint32(qU) <= uint32(hK) {
		goto jj
	}
	FA = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	FB = *(*int32)(unsafe.Add(a, uint32(FA+hK<<2)))
	*(*int32)(unsafe.Add(a, uint32(ao)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(ao))) = FB - -1048576
	FC = *(*int32)(unsafe.Add(a, uint32(qT)))
	hL = *(*int32)(unsafe.Add(a, uint32(FC)+68))
	FD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hL)+1260)), base.Ui32(int32(1))))
	FE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hL)+1276)), uint32(FE))
	m.StepsLeft = b - 1
	Fn7353(m, hL)
	a = m.M
	b = m.StepsLeft
b0:
	goto p
fX:
	if eQ != 2 {
		goto aP
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(r)+196))
	hJ = Fl + 2
	goto fY
fZ:
	qR = qQ
	goto f0
jf:
	m.StepsLeft = b - 1
	Fp = Fn1126(m, r+160, r+188)
	a = m.M
	b = m.StepsLeft
	if Fp == 0 {
		goto iJ
	}
	goto jg
jh:
	qS = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+272)) = uint8(qS)
	Ft = *(*int32)(unsafe.Add(a, uint32(r)+252))
	Fu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Ft)+2284)), base.Ui32(qS)))
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn10874(m, hK, qU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	FP = m.G1
	qW = FP + 172
	eS = hP
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = eS + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(eT)))
	if aJ == 0 {
		goto u
	}
	eU = aJ & -1048576
	qX = *(*int32)(unsafe.Add(a, uint32(eU)))
	if qX == 0 {
		goto jl
	}
	dn = qX
jm:
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = eT
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+273)))
	if FZ != 1 {
		goto u
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(dn)+60))
	if F0 == eT {
		goto jn
	}
	m.StepsLeft = b - 1
	Fn1413(m, dn+32, eR+12)
	a = m.M
	b = m.StepsLeft
u:
	bP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if bP == 0 {
		goto S
	}
	eV = bP & -1048576
	F1 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if F1 != 0 {
		goto S
	}
	hS = *(*int32)(unsafe.Add(a, uint32(eV)+32))
	F2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hS)+8))))
	if F2 == 0 {
		goto S
	}
	F3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eV+int32(uint32(bP)>>6)&16380-192)))))
	if int32(uint32(F3)>>(uint(int32(uint32(bP)>>3))%32))&1 != 0 {
		goto S
	}
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+16)))
	if F4 == 1 {
		goto jo
	}
jp:
	F8 = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(bP&-4096)+4)))
	Ga = *(*int32)(unsafe.Add(a, uint32(F9<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, F8, bP, Ga)
	a = m.M
	b = m.StepsLeft
S:
	q0 = eS + 8
	if uint32(q0) < uint32(hP+qV<<3) {
		eS = q0
		goto jk
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	hT = Gb
	goto f3
jl:
	hQ = *(*int32)(unsafe.Add(a, uint32(eU)+32))
	FQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hQ)+8))))
	if FQ == 0 {
		goto u
	}
	FR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eU+int32(uint32(aJ)>>6)&16380-192)))))
	if int32(uint32(FR)>>(uint(int32(uint32(aJ)>>3))%32))&1 != 0 {
		hR = aJ
		goto b1
	}
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+16)))
	if FS == 1 {
		goto jq
	}
jr:
	FW = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&-4096)+4)))
	FY = *(*int32)(unsafe.Add(a, uint32(FX<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, FW, aJ, FY)
	a = m.M
	b = m.StepsLeft
	qY = *(*int32)(unsafe.Add(a, uint32(eT)))
	if qY == 0 {
		goto u
	}
	hR = qY
b1:
	qZ = *(*int32)(unsafe.Add(a, uint32(hR&-1048576)))
	if qZ == 0 {
		goto u
	}
	dn = qZ
	goto jm
jq:
	FT = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	FU = *(*int32)(unsafe.Add(a, uint32(FT)+68))
	FV = *(*int32)(unsafe.Add(a, uint32(qW)))
	if FU != FV {
		hR = aJ
		goto b1
	}
	goto jr
jn:
	*(*int32)(unsafe.Add(a, uint32(dn)+60)) = 0
	goto u
jo:
	F5 = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+68))
	F7 = *(*int32)(unsafe.Add(a, uint32(qW)))
	if F6 != F7 {
		goto S
	}
	goto jp
f4:
	m.StepsLeft = b - 1
	Fn1062(m, hT)
	a = m.M
	b = m.StepsLeft
	goto f5
f7:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = q1
	bR = bQ + 128
	q2 = c + 88
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+273)))
	if Ge != 1 {
		goto as
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	eW = *(*int32)(unsafe.Add(a, uint32(bQ)+256))
	q4 = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	if q4 != 0 {
		goto js
	}
jt:
	q8 = *(*int32)(unsafe.Add(a, uint32(eW)+84))
	if q8 != 0 {
		goto ju
	}
jv:
	Gj = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	if Gj != 0 {
		goto jw
	}
jx:
	*(*int32)(unsafe.Add(a, uint32(bR)+28)) = 0
	Gl = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(bR)+28)) = Gl
	Gm = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Gn = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if uint32(Gm) < uint32(Gn) {
		goto as
	}
	m.StepsLeft = b - 1
	Fn3388(m, bQ, 20)
	a = m.M
	b = m.StepsLeft
as:
	goto f8
jy:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
js:
	Gf = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	hV = Gf
	q5 = q4 << 2
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(hV)))
	if uint32(q3-Gg) <= 1048575 {
		goto as
	}
	q6 = 4
	q7 = q5 - q6
	if q7 != 0 {
		hV = hV + q6
		q5 = q7
		goto jz
	}
	goto jt
ju:
	Gh = *(*int32)(unsafe.Add(a, uint32(eW)+80))
	hW = Gh
	q9 = q8 << 2
jA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(hW)))
	if uint32(q3-Gi) <= 1048575 {
		goto as
	}
	ra = 4
	rb = q9 - ra
	if rb != 0 {
		hW = hW + ra
		q9 = rb
		goto jA
	}
	goto jv
jw:
	m.StepsLeft = b - 1
	Gk = Fn1535(m, bR, bQ+156)
	a = m.M
	b = m.StepsLeft
	if Gk == 0 {
		goto jy
	}
	goto jx
bB:
	rZ = 0
	G3 = m.G0
	bX = G3 - 16
	m.G0 = bX
	zZ = base.I64_extend_i32_u(il) * 12
	if base.I32_wrap_i64(int64(uint64(zZ)>>32)) != 0 {
		iz = rZ
		goto b2
	}
	m.StepsLeft = b - 1
	im = Fn1061(m, base.I32_wrap_i64(zZ))
	a = m.M
	b = m.StepsLeft
	if im == 0 {
		iz = rZ
		goto b2
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if r0 == 0 {
		goto b3
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(l)))
	ds = im
	e4 = r1
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = in
	if in == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(in&-1048576)))
	if bY == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = ds
	bZ = bY + 128
	r2 = bX + 8
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+273)))
	if G4 != 1 {
		goto v
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)+256))
	r4 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	if r4 != 0 {
		goto jC
	}
jD:
	r8 = *(*int32)(unsafe.Add(a, uint32(e5)+84))
	if r8 != 0 {
		goto jE
	}
jF:
	G9 = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	if G9 != 0 {
		goto jG
	}
jH:
	*(*int32)(unsafe.Add(a, uint32(bZ)+28)) = 0
	Hb = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+28)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	Hd = *(*int32)(unsafe.Add(a, uint32(bZ)+24))
	if uint32(Hc) < uint32(Hd) {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3388(m, bY, 20)
	a = m.M
	b = m.StepsLeft
v:
	sc = 4
	TC = *(*int64)(unsafe.Add(a, uint32(e4+sc)))
	*(*int64)(unsafe.Add(a, uint32(ds+sc))) = TC
	sd = 12
	se = e4 + sd
	if uint32(se) < uint32(r1+r0*12) {
		ds = ds + sd
		e4 = se
		goto jB
	}
	sf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if sf == 0 {
		goto b3
	}
	sg = *(*int32)(unsafe.Add(a, uint32(l)))
	He = m.G1
	b0 = sg
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b0)))
	if aL == 0 {
		goto e
	}
	e6 = aL & -1048576
	sh = *(*int32)(unsafe.Add(a, uint32(e6)))
	if sh == 0 {
		goto jJ
	}
	dt = sh
jK:
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = b0
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+273)))
	if Ho != 1 {
		goto e
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(dt)+156))
	if Hp == b0 {
		goto jL
	}
	ad = dt + 128
	Hq = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if Hq == 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	sk = -2
	is = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	sl = is * -480352335
	if uint32(sl) <= 1 {
		goto jM
	}
	e7 = sl & sk
jN:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	sn = int32(uint32(e7) >> (uint(sm) % 32))
	so = sn << 2
	sp = du + so
	it = *(*int32)(unsafe.Add(a, uint32(sp)))
	if it == 0 {
		goto e
	}
	sq = 32 - sm
	if du != 0 {
		goto jO
	}
	sr = 0
jP:
	ss = du + sr<<2
	if e7 == it&-2 {
		goto jQ
	}
jR:
	st = -1
	su = int32(int64(st<<(uint(sq)%32)) ^ int64(st))
	sv = su & (sn + 1)
	sw = du + sv<<2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	if sx == 0 {
		goto e
	}
	iu = 2
	iv = sx
	iw = sv
	sy = sw
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e7 == iv&-2 {
		goto jT
	}
jU:
	sz = (iu + iw) & su
	sA = du + sz<<2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	if sB != 0 {
		iu = iu + 1
		iv = sB
		iw = sz
		sy = sA
		goto jS
	}
e:
	sF = b0 + 12
	if uint32(sF) < uint32(sg+sf*12) {
		b0 = sF
		goto jI
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(l))) = im
	iz = 1
b2:
	m.G0 = bX + 16
	iA = iz
	goto bD
ga:
	rf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hY = hX + rf
	if base.B2i32(uint32(hY) < uint32(rf))|base.B2i32(89478485 < uint32(hY)) != 0 {
		ik = 0
		goto bH
	}
	rg = 0
	rh = (rg - base.I32_clz(hY*12-1)) & 31
	if uint32(rh) < 4 {
		ik = rg
		goto bH
	}
	ri = 12
	rj = base.I32_div_u_s(int32(1)<<(uint(rh)%32), ri)
	Gr = *(*int32)(unsafe.Add(a, uint32(l)))
	if Gr != ri {
		eY = rj
		goto bC
	}
	il = rj
	goto bB
jV:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	Gv = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	h5 = Gv
	rq = rp << 2
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(h5)))
	if uint32(ro-Gw) <= 1048575 {
		goto al
	}
	rr = 4
	rs = rq - rr
	if rs != 0 {
		h5 = h5 + rr
		rq = rs
		goto jW
	}
	goto gd
ge:
	Gx = *(*int32)(unsafe.Add(a, uint32(e0)+80))
	h6 = Gx
	ru = rt << 2
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(h6)))
	if uint32(ro-Gy) <= 1048575 {
		goto al
	}
	rv = 4
	rw = ru - rv
	if rw != 0 {
		h6 = h6 + rv
		ru = rw
		goto jX
	}
	goto gf
gg:
	m.StepsLeft = b - 1
	GA = Fn1535(m, bU, bT+156)
	a = m.M
	b = m.StepsLeft
	if GA == 0 {
		goto jV
	}
	goto gh
gj:
	h8 = *(*int32)(unsafe.Add(a, uint32(e1)+32))
	GH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h8)+8))))
	if GH == 0 {
		goto c
	}
	GI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e1+int32(uint32(aK)>>6)&16380-192)))))
	if int32(uint32(GI)>>(uint(int32(uint32(aK)>>3))%32))&1 != 0 {
		h9 = aK
		goto b4
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+16)))
	if GJ == 1 {
		goto jY
	}
jZ:
	GN = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(aK&-4096)+4)))
	GP = *(*int32)(unsafe.Add(a, uint32(GO<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, GN, aK, GP)
	a = m.M
	b = m.StepsLeft
	rB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if rB == 0 {
		goto c
	}
	h9 = rB
b4:
	rC = *(*int32)(unsafe.Add(a, uint32(h9&-1048576)))
	if rC == 0 {
		goto c
	}
	dq = rC
	goto gk
jY:
	GK = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+68))
	GM = *(*int32)(unsafe.Add(a, uint32(GG+172)))
	if GL != GM {
		h9 = aK
		goto b4
	}
	goto jZ
gl:
	*(*int32)(unsafe.Add(a, uint32(dq)+156)) = 0
	goto c
gm:
	e2 = rD
	goto gn
gp:
	rK = int32(1) << (uint(rJ) % 32)
	goto gq
b5:
	if uint32(ig) < 2 {
		goto c
	}
	if ig&1 != 0 {
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
j1:
	GW = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	rW = 1
	rX = GW - rW
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = rX
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	GY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if GY != 0 {
		goto j2
	}
	e3 = 0
j3:
	if base.B2i32(uint32(e3) < 5)|base.B2i32(uint32(int32(uint32(e3)>>2)) < uint32(rX)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	GZ = Fn1135(m, ac, int32(uint32(e3)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
gr:
	GT = *(*int32)(unsafe.Add(a, uint32(rH+rL)))
	if GT == ia {
		ig = ib
		ih = rI
		goto b5
	}
	goto gs
gu:
	GU = *(*int32)(unsafe.Add(a, uint32(rL+ie<<2)))
	if GU == ia {
		ig = id
		ih = rR
		goto b5
	}
	goto gv
j0:
	rV = 1
	*(*int32)(unsafe.Add(a, uint32(ih))) = rV
	GV = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = GV + rV
	goto j1
j2:
	e3 = rW << (uint(32-GX) % 32)
	goto j3
j4:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	G5 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	io = G5
	r5 = r4 << 2
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(io)))
	if uint32(r3-G6) <= 1048575 {
		goto v
	}
	r6 = 4
	r7 = r5 - r6
	if r7 != 0 {
		io = io + r6
		r5 = r7
		goto j5
	}
	goto jD
jE:
	G7 = *(*int32)(unsafe.Add(a, uint32(e5)+80))
	ip = G7
	r9 = r8 << 2
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if uint32(r3-G8) <= 1048575 {
		goto v
	}
	sa = 4
	sb = r9 - sa
	if sb != 0 {
		ip = ip + sa
		r9 = sb
		goto j6
	}
	goto jF
jG:
	m.StepsLeft = b - 1
	Ha = Fn1535(m, bZ, bY+156)
	a = m.M
	b = m.StepsLeft
	if Ha == 0 {
		goto j4
	}
	goto jH
jJ:
	iq = *(*int32)(unsafe.Add(a, uint32(e6)+32))
	Hf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iq)+8))))
	if Hf == 0 {
		goto e
	}
	Hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e6+int32(uint32(aL)>>6)&16380-192)))))
	if int32(uint32(Hg)>>(uint(int32(uint32(aL)>>3))%32))&1 != 0 {
		ir = aL
		goto b6
	}
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+16)))
	if Hh == 1 {
		goto j7
	}
j8:
	Hl = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(aL&-4096)+4)))
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Hl, aL, Hn)
	a = m.M
	b = m.StepsLeft
	si = *(*int32)(unsafe.Add(a, uint32(b0)))
	if si == 0 {
		goto e
	}
	ir = si
b6:
	sj = *(*int32)(unsafe.Add(a, uint32(ir&-1048576)))
	if sj == 0 {
		goto e
	}
	dt = sj
	goto jK
j7:
	Hi = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+68))
	Hk = *(*int32)(unsafe.Add(a, uint32(He+172)))
	if Hj != Hk {
		ir = aL
		goto b6
	}
	goto j8
jL:
	*(*int32)(unsafe.Add(a, uint32(dt)+156)) = 0
	goto e
jM:
	e7 = sk
	goto jN
jO:
	sr = int32(1) << (uint(sq) % 32)
	goto jP
b7:
	if uint32(ix) < 2 {
		goto e
	}
	if ix&1 != 0 {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
ka:
	Hu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	sD = 1
	sE = Hu - sD
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = sE
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	Hw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if Hw != 0 {
		goto kb
	}
	e8 = 0
kc:
	if base.B2i32(uint32(e8) < 5)|base.B2i32(uint32(int32(uint32(e8)>>2)) < uint32(sE)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Hx = Fn1135(m, ad, int32(uint32(e8)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
jQ:
	Hr = *(*int32)(unsafe.Add(a, uint32(so+ss)))
	if Hr == is {
		ix = it
		iy = sp
		goto b7
	}
	goto jR
jT:
	Hs = *(*int32)(unsafe.Add(a, uint32(ss+iw<<2)))
	if Hs == is {
		ix = iv
		iy = sy
		goto b7
	}
	goto jU
j9:
	sC = 1
	*(*int32)(unsafe.Add(a, uint32(iy))) = sC
	Ht = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = Ht + sC
	goto ka
kb:
	e8 = sD << (uint(32-Hv) % 32)
	goto kc
kd:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	HF = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	iE = HF
	sN = sM << 2
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HG = *(*int32)(unsafe.Add(a, uint32(iE)))
	if uint32(sL-HG) <= 1048575 {
		goto q
	}
	sO = 4
	sP = sN - sO
	if sP != 0 {
		iE = iE + sO
		sN = sP
		goto ke
	}
	goto gA
gB:
	HH = *(*int32)(unsafe.Add(a, uint32(fa)+80))
	iF = HH
	sR = sQ << 2
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HI = *(*int32)(unsafe.Add(a, uint32(iF)))
	if uint32(sL-HI) <= 1048575 {
		goto q
	}
	sS = 4
	sT = sR - sS
	if sT != 0 {
		iF = iF + sS
		sR = sT
		goto kf
	}
	goto gC
gD:
	m.StepsLeft = b - 1
	HK = Fn1535(m, b2, b1+156)
	a = m.M
	b = m.StepsLeft
	if HK == 0 {
		goto kd
	}
	goto gE
bJ:
	tn = 0
	m.StepsLeft = b - 1
	iY = Fn1061(m, iX*24)
	a = m.M
	b = m.StepsLeft
	if iY == tn {
		cd = tn
		goto P
	}
	to = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if to == 0 {
		goto b8
	}
	iZ = 24
	aP = iY
	bi = iZ
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = i0
	if i0 == 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i0&-1048576)))
	if b9 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = aP
	ca = b9 + 128
	tp = b3 + 8
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+273)))
	if IH != 1 {
		goto w
	}
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	fi = *(*int32)(unsafe.Add(a, uint32(b9)+256))
	tr = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if tr != 0 {
		goto kh
	}
ki:
	tv = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if tv != 0 {
		goto kj
	}
kk:
	IM = *(*int32)(unsafe.Add(a, uint32(ca)+28))
	if IM != 0 {
		goto kl
	}
km:
	*(*int32)(unsafe.Add(a, uint32(ca)+28)) = 0
	IO = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(ca)+28)) = IO
	IP = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	IQ = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	if uint32(IP) < uint32(IQ) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3388(m, b9, 20)
	a = m.M
	b = m.StepsLeft
w:
	tz = 4
	IR = *(*int32)(unsafe.Add(a, uint32(bi+tz)))
	*(*int32)(unsafe.Add(a, uint32(aP+tz))) = IR
	tA = 8
	IS = *(*int32)(unsafe.Add(a, uint32(bi+tA)))
	*(*int32)(unsafe.Add(a, uint32(aP+tA))) = IS
	tB = 12
	TE = *(*int64)(unsafe.Add(a, uint32(bi+tB)))
	*(*int64)(unsafe.Add(a, uint32(aP+tB))) = TE
	tC = 20
	IT = *(*int32)(unsafe.Add(a, uint32(bi+tC)))
	*(*int32)(unsafe.Add(a, uint32(aP+tC))) = IT
	tD = 24
	tE = bi + tD
	if uint32(tE) < uint32(to*iZ+iZ) {
		aP = aP + tD
		bi = tE
		goto kg
	}
	tF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if tF == 0 {
		goto b8
	}
	tG = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = tG
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IU = m.G0
	fj = IU - 16
	m.G0 = fj
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cb == 0 {
		goto T
	}
	fk = cb & -1048576
	IV = *(*int32)(unsafe.Add(a, uint32(fk)))
	if IV != 0 {
		goto T
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(fk)+32))
	IW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i3)+8))))
	if IW == 0 {
		goto T
	}
	IX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fk+int32(uint32(cb)>>6)&16380-192)))))
	if int32(uint32(IX)>>(uint(int32(uint32(cb)>>3))%32))&1 != 0 {
		goto T
	}
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+16)))
	if IY == 1 {
		goto ko
	}
kp:
	I3 = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(cb&-4096)+4)))
	I5 = *(*int32)(unsafe.Add(a, uint32(I4<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, I3, cb, I5)
	a = m.M
	b = m.StepsLeft
T:
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cc == 0 {
		goto U
	}
	fl = cc & -1048576
	I6 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if I6 != 0 {
		goto U
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(fl)+32))
	I7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i4)+8))))
	if I7 == 0 {
		goto U
	}
	I8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fl+int32(uint32(cc)>>6)&16380-192)))))
	if int32(uint32(I8)>>(uint(int32(uint32(cc)>>3))%32))&1 != 0 {
		goto U
	}
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+16)))
	if I9 == 1 {
		goto kq
	}
kr:
	Je = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	Jf = int32(*(*uint8)(unsafe.Add(a, uint32(cc&-4096)+4)))
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Je, cc, Jg)
	a = m.M
	b = m.StepsLeft
U:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto x
	}
	fm = aR & -1048576
	tH = *(*int32)(unsafe.Add(a, uint32(fm)))
	if tH == 0 {
		goto ks
	}
	dA = tH
kt:
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = aQ
	Jr = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+273)))
	if Jr != 1 {
		goto x
	}
	Js = *(*int32)(unsafe.Add(a, uint32(dA)+156))
	if aQ == Js {
		goto ku
	}
	m.StepsLeft = b - 1
	Fn1413(m, dA+128, fj+12)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = fj + 16
	tK = aQ + 24
	if uint32(tK) < uint32(tG+tF*24) {
		aQ = tK
		goto kn
	}
b8:
	tL = iY
	tM = iX
	goto gW
gF:
	iH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iI = iH + iG
	if base.B2i32(uint32(iI) < uint32(iH))|base.B2i32(44739242 < uint32(iI)) != 0 {
		cd = 0
		goto P
	}
	sX = 0
	sY = (sX - base.I32_clz(iI*24-1)) & 31
	if uint32(sY) < 5 {
		cd = sX
		goto P
	}
	sZ = 24
	s0 = base.I32_div_u_s(int32(1)<<(uint(sY)%32), sZ)
	s1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if s1 != sZ {
		dx = s1
		fb = iH
		fc = s0
		goto bK
	}
	iX = s0
	goto bJ
gG:
	dx = iJ
	fb = 0
	fc = 1
	goto bK
kv:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	HT = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	iP = HT
	s6 = s5 << 2
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HU = *(*int32)(unsafe.Add(a, uint32(iP)))
	if uint32(s4-HU) <= 1048575 {
		goto am
	}
	s7 = 4
	s8 = s6 - s7
	if s8 != 0 {
		iP = iP + s7
		s6 = s8
		goto kw
	}
	goto gJ
gK:
	HV = *(*int32)(unsafe.Add(a, uint32(fd)+80))
	iQ = HV
	ta = s9 << 2
kx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if uint32(s4-HW) <= 1048575 {
		goto am
	}
	tb = 4
	tc = ta - tb
	if tc != 0 {
		iQ = iQ + tb
		ta = tc
		goto kx
	}
	goto gL
gM:
	m.StepsLeft = b - 1
	HY = Fn1535(m, b5, b4+156)
	a = m.M
	b = m.StepsLeft
	if HY == 0 {
		goto kv
	}
	goto gN
gP:
	Ic = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+68))
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie+172)))
	if Id != If {
		goto Q
	}
	goto gQ
gR:
	In = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	Io = *(*int32)(unsafe.Add(a, uint32(In)+68))
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip+172)))
	if Io != Iq {
		goto R
	}
	goto gS
gT:
	iU = *(*int32)(unsafe.Add(a, uint32(fh)+32))
	Iu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iU)+8))))
	if Iu == 0 {
		goto r
	}
	Iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fh+int32(uint32(aO)>>6)&16380-192)))))
	if int32(uint32(Iv)>>(uint(int32(uint32(aO)>>3))%32))&1 != 0 {
		iV = aO
		goto b9
	}
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+16)))
	if Iw == 1 {
		goto ky
	}
kz:
	IB = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(aO&-4096)+4)))
	ID = *(*int32)(unsafe.Add(a, uint32(IC<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, IB, aO, ID)
	a = m.M
	b = m.StepsLeft
	tk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if tk == 0 {
		goto r
	}
	iV = tk
b9:
	tl = *(*int32)(unsafe.Add(a, uint32(iV&-1048576)))
	if tl == 0 {
		goto r
	}
	dz = tl
	goto gU
ky:
	Ix = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+68))
	Iz = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(Iz+172)))
	if Iy != IA {
		iV = aO
		goto b9
	}
	goto kz
gV:
	*(*int32)(unsafe.Add(a, uint32(dz)+156)) = 0
	goto r
kA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kh:
	II = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	i1 = II
	ts = tr << 2
kB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(i1)))
	if uint32(tq-IJ) <= 1048575 {
		goto w
	}
	tt = 4
	tu = ts - tt
	if tu != 0 {
		i1 = i1 + tt
		ts = tu
		goto kB
	}
	goto ki
kj:
	IK = *(*int32)(unsafe.Add(a, uint32(fi)+80))
	i2 = IK
	tw = tv << 2
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IL = *(*int32)(unsafe.Add(a, uint32(i2)))
	if uint32(tq-IL) <= 1048575 {
		goto w
	}
	tx = 4
	ty = tw - tx
	if ty != 0 {
		i2 = i2 + tx
		tw = ty
		goto kC
	}
	goto kk
kl:
	m.StepsLeft = b - 1
	IN = Fn1535(m, ca, b9+156)
	a = m.M
	b = m.StepsLeft
	if IN == 0 {
		goto kA
	}
	goto km
ko:
	IZ = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+68))
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1+172)))
	if I0 != I2 {
		goto T
	}
	goto kp
kq:
	Ja = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+68))
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc+172)))
	if Jb != Jd {
		goto U
	}
	goto kr
ks:
	i5 = *(*int32)(unsafe.Add(a, uint32(fm)+32))
	Jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i5)+8))))
	if Jh == 0 {
		goto x
	}
	Ji = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fm+int32(uint32(aR)>>6)&16380-192)))))
	if int32(uint32(Ji)>>(uint(int32(uint32(aR)>>3))%32))&1 != 0 {
		i6 = aR
		goto ca
	}
	Jj = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+16)))
	if Jj == 1 {
		goto kD
	}
kE:
	Jo = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	Jp = int32(*(*uint8)(unsafe.Add(a, uint32(aR&-4096)+4)))
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Jo, aR, Jq)
	a = m.M
	b = m.StepsLeft
	tI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if tI == 0 {
		goto x
	}
	i6 = tI
ca:
	tJ = *(*int32)(unsafe.Add(a, uint32(i6&-1048576)))
	if tJ == 0 {
		goto x
	}
	dA = tJ
	goto kt
kD:
	Jk = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+68))
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm+172)))
	if Jl != Jn {
		i6 = aR
		goto ca
	}
	goto kE
ku:
	*(*int32)(unsafe.Add(a, uint32(dA)+156)) = 0
	goto x
g0:
	if aT&-268435456 == 268435456 {
		goto kF
	}
	i8 = aT & -268238848
	if i8 != 537001984 {
		goto kG
	}
	JC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[11])))
	dC = JD + aT&65535<<2
at:
	JG = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = JG
	goto g1
kF:
	tQ = aT & 268435455
	Jw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(Jw) <= uint32(tQ) {
		goto o
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(h)))
	dC = Jx + tQ<<2
	goto at
kH:
	JE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[11])))
	dC = JF + aT&255<<2 + 17408
	goto at
kG:
	if i8 == 536936448 {
		JA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		JB = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[11])))
		dC = JB + aT&255<<2 + 16384
		goto at
	}
	if i8 != 536870912 {
		goto kH
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[12])))
	dC = Jz + aT&65535<<2
	goto at
g2:
	if aU&-268435456 == 268435456 {
		goto kI
	}
	i9 = aU & -268238848
	if i9 != 537001984 {
		goto kJ
	}
	JN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[11])))
	dD = JO + aU&65535<<2
au:
	JR = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = JR
	goto g3
kI:
	tR = aU & 268435455
	JH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(JH) <= uint32(tR) {
		goto o
	}
	JI = *(*int32)(unsafe.Add(a, uint32(h)))
	dD = JI + tR<<2
	goto au
kK:
	JP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[11])))
	dD = JQ + aU&255<<2 + 17408
	goto au
kJ:
	if i9 == 536936448 {
		JL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[11])))
		dD = JM + aU&255<<2 + 16384
		goto au
	}
	if i9 != 536870912 {
		goto kK
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[12])))
	dD = JK + aU&65535<<2
	goto au
kL:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	JY = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	jc = JY
	tW = tV << 2
kM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(jc)))
	if uint32(tU-JZ) <= 1048575 {
		goto s
	}
	tX = 4
	tY = tW - tX
	if tY != 0 {
		jc = jc + tX
		tW = tY
		goto kM
	}
	goto g5
g6:
	J0 = *(*int32)(unsafe.Add(a, uint32(fo)+80))
	jd = J0
	t0 = tZ << 2
kN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if uint32(tU-J1) <= 1048575 {
		goto s
	}
	t1 = 4
	t2 = t0 - t1
	if t2 != 0 {
		jd = jd + t1
		t0 = t2
		goto kN
	}
	goto g7
g8:
	m.StepsLeft = b - 1
	J3 = Fn1535(m, cg, cf+156)
	a = m.M
	b = m.StepsLeft
	if J3 == 0 {
		goto kL
	}
	goto g9
ha:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	goto bX
hb:
	t4 = *(*int32)(unsafe.Add(a, uint32(u)+76))
	je = 1
	if dF != je {
		goto kO
	}
	jh = *(*int32)(unsafe.Add(a, uint32(s)))
	if jh == 4 {
		jm = je
		goto cb
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dG == 0 {
		goto kP
	}
	if 268435455 < uint32(dG) {
		goto kQ
	}
	ji = 1
	ua = 3
	ub = dG << (uint(ua) % 32)
	fp = dG
	dH = jh
	fq = dG<<(uint(ji)%32) | base.B2i32(uint32(ua) < uint32(ji<<(uint(0-base.I32_clz(ub-ji))%32)-ub))
cc:
	m.StepsLeft = b - 1
	jj = Fn1061(m, fq<<2)
	a = m.M
	b = m.StepsLeft
	if jj == 0 {
		goto kR
	}
	if fp != 0 {
		goto kS
	}
kT:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(s))) = jj
kU:
	jq = 1
cd:
	fr = jq
aS:
	if fr == 0 {
		goto bX
	}
	ui = 2
	Kl = *(*int32)(unsafe.Add(a, uint32(s)))
	Km = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jr = t4
	js = Kl + Km<<(uint(ui)%32)
kV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = Kn
	uj = 4
	uk = jr + uj
	if uint32(uk) < uint32(t4+dF<<(uint(ui)%32)) {
		jr = uk
		js = js + uj
		goto kV
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ul = Ko
	goto hc
cb:
	m.StepsLeft = b - 1
	jn = Fn1061(m, jm<<2)
	a = m.M
	b = m.StepsLeft
	if jn == 0 {
		goto kW
	}
	ue = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ue != 0 {
		goto kX
	}
kY:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = jm
	*(*int32)(unsafe.Add(a, uint32(s))) = jn
	goto kU
kO:
	jf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jg = dF + jf
	if base.B2i32(uint32(jg) < uint32(jf))|base.B2i32(268435455 < uint32(jg)) != 0 {
		jq = 0
		goto cd
	}
	t5 = 0
	t6 = 2
	t7 = (t5 - base.I32_clz(jg<<(uint(t6)%32)-1)) & 31
	if uint32(t7) < uint32(t6) {
		jq = t5
		goto cd
	}
	t8 = int32(uint32(int32(1)<<(uint(t7)%32)) >> 2)
	t9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if t9 != 4 {
		fp = jf
		dH = t9
		fq = t8
		goto cc
	}
	jm = t8
	goto cb
kP:
	fp = 0
	dH = jh
	fq = je
	goto cc
kQ:
	fr = 0
	goto aS
kR:
	fr = 0
	goto aS
kS:
	jk = dH
	jl = jj
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = Kj
	uc = 4
	ud = jk + uc
	if uint32(ud) < uint32(dH+fp<<2) {
		jk = ud
		jl = jl + uc
		goto kZ
	}
	goto kT
kW:
	fr = 0
	goto aS
kX:
	uf = 4
	jo = uf
	jp = jn
k0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = Kk
	ug = 4
	uh = jo + ug
	if uint32(uh) < uint32(ue<<2+uf) {
		jo = uh
		jp = jp + ug
		goto k0
	}
	goto kY
hd:
	un = *(*int32)(unsafe.Add(a, uint32(jt)))
	if un != 4 {
		goto k1
	}
k2:
	m.StepsLeft = b - 1
	Fn1062(m, jt)
	a = m.M
	b = m.StepsLeft
	goto he
k1:
	m.StepsLeft = b - 1
	Fn1062(m, un)
	a = m.M
	b = m.StepsLeft
	goto k2
k3:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = fu
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = K
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uE
	if fu != 0 {
		goto k4
	}
	v5 = uE
	v6 = K
k5:
	*(*int32)(unsafe.Add(a, uint32(v6))) = v5
	v7 = base.B2i32(fu != 0)
	goto bW
l:
	ut = 0
	uu = *(*int32)(unsafe.Add(a, _consts[14]))
	if uu == ut {
		jv = ut
		goto ce
	}
	uv = 0
	Kt = *(*int32)(unsafe.Add(a, uint32(uu)+24))
	if Kt == uv {
		jv = uv
		goto ce
	}
	Ku = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if Ku&128 != 0 {
		goto k6
	}
	uw = 1
k7:
	jv = uw
ce:
	Kv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Kw = *(*int32)(unsafe.Add(a, _consts[4]))
	Kx = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	m.StepsLeft = b - 1
	ux = Fn5881(m, l0, Kq, Kv, Kw, aV, Kx)
	a = m.M
	b = m.StepsLeft
	uy = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = uy
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ux
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap + 4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = uz
	if ux != 0 {
		goto k8
	}
	uC = uz
	uD = uy
	fu = uo
k9:
	*(*int32)(unsafe.Add(a, uint32(uD))) = uC
	m.G0 = ap + 16
	goto k3
hj:
	aV = 2
	aW = af
	goto l
bN:
	aV = 16
	aW = us
	goto l
hf:
	ur = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if 16 < uint32(ur) {
		us = 25
		goto bN
	}
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(ur)+uint32(_consts[6]))))
	af = Ks
	goto hg
hm:
	aV = 12
	aW = af
	goto l
hl:
	aV = 8
	aW = af
	goto l
hi:
	aV = 7
	aW = af
	goto l
hk:
	aV = 6
	aW = af
	goto l
hh:
	aV = 4
	aW = af
	goto l
k6:
	uw = 2
	goto k7
k8:
	uA = 1
	Ky = *(*int32)(unsafe.Add(a, uint32(fs)))
	if Ky != 0 {
		ft = uA
		goto aT
	}
	uB = *(*int32)(unsafe.Add(a, _consts[14]))
	if uB == 0 {
		goto cf
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(uB)+24))
	if Kz == 0 {
		goto cf
	}
	KA = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if KA&16 == 0 {
		ft = uA
		goto aT
	}
cf:
	if ju == 0 {
		goto la
	}
	KB = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	ft = KB & 1
aT:
	m.StepsLeft = b - 1
	KC = Fn1633(m, l0, (aW+jv)&255, ft, ap+12, ju)
	a = m.M
	b = m.StepsLeft
	KD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	KE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	uC = KE
	uD = KD
	fu = KC
	goto k9
la:
	ft = 0
	goto aT
k4:
	KF = *(*int32)(unsafe.Add(a, uint32(bx)))
	uF = KF + 48
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	KG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+88)))
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(uG)+1)))
	KI = KG | KH&254
	*(*uint8)(unsafe.Add(a, uint32(uG)+1)) = uint8(KI)
	KJ = *(*int32)(unsafe.Add(a, uint32(uF)))
	dI = KJ + 156
	KK = m.G0
	ch = KK - 16
	m.G0 = ch
	ag = *(*int32)(unsafe.Add(a, uint32(dI)))
	if ag == 0 {
		goto V
	}
	fv = ag & -1048576
	KL = *(*int32)(unsafe.Add(a, uint32(fv)))
	if KL != 0 {
		goto V
	}
	jw = *(*int32)(unsafe.Add(a, uint32(fv)+32))
	KM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jw)+8))))
	if KM == 0 {
		goto V
	}
	KN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fv+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(KN)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		goto V
	}
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+16)))
	if KO == 1 {
		goto lb
	}
lc:
	KT = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	KV = *(*int32)(unsafe.Add(a, uint32(KU<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, KT, ag, KV)
	a = m.M
	b = m.StepsLeft
V:
	jx = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = jx
	if jx == 0 {
		goto cg
	}
	jy = *(*int32)(unsafe.Add(a, uint32(jx&-1048576)))
	if jy == 0 {
		goto cg
	}
	if ag != 0 {
		goto ld
	}
le:
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = dI
	m.StepsLeft = b - 1
	Fn1422(m, jy, jy+128, ch+8, 20)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = ch + 16
	jz = *(*int32)(unsafe.Add(a, uint32(bx)))
	uH = *(*int32)(unsafe.Add(a, uint32(u)+44))
	KZ = *(*int32)(unsafe.Add(a, uint32(u)+56))
	K0 = m.G0
	ah = K0 - 16
	m.G0 = ah
	bj = *(*int32)(unsafe.Add(a, uint32(jz+48)))
	jA = *(*int32)(unsafe.Add(a, uint32(bj)+40))
	uI = *(*int32)(unsafe.Add(a, uint32(bj)+44))
	if uI != 0 {
		goto lf
	}
	jK = jA
lg:
	if jK != 12 {
		goto lh
	}
li:
	Lm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(bj)+44)) = Lm
	Ln = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+48)) = Ln
	u8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if u8 == 12 {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+40)) = u8
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 12
ch:
	bk = *(*int32)(unsafe.Add(a, uint32(jz+48)))
	jO = *(*int32)(unsafe.Add(a, uint32(bk)+80))
	vp = *(*int32)(unsafe.Add(a, uint32(bk)+84))
	if vp != 0 {
		goto lk
	}
	jT = jO
ll:
	if jT != 24 {
		goto lm
	}
ln:
	Me = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+84)) = Me
	Mf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+88)) = Mf
	vu = *(*int32)(unsafe.Add(a, uint32(q)))
	if vu == 24 {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+80)) = vu
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 24
ci:
	aq = *(*int32)(unsafe.Add(a, uint32(jz+48)))
	jX = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	vO = *(*int32)(unsafe.Add(a, uint32(aq)+96))
	if vO != 0 {
		goto lp
	}
	jZ = jX
lq:
	if jZ != 28 {
		goto lr
	}
ls:
	Mv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+96)) = Mv
	Mw = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+100)) = Mw
	vQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if vQ == 28 {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = vQ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 28
cj:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = uH
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = uH + KZ
	m.G0 = ah + 16
	ML = *(*int32)(unsafe.Add(a, uint32(c)+116))
	MM = *(*int32)(unsafe.Add(a, uint32(c)+112))
	v5 = ML
	v6 = MM
	goto k5
lb:
	KP = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+68))
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR+172)))
	if KQ != KS {
		goto V
	}
	goto lc
cg:
	if ag == 0 {
		goto y
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)))
	if dJ == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dI
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+273)))
	if KX != 1 {
		goto y
	}
	KY = *(*int32)(unsafe.Add(a, uint32(dJ)+156))
	if dI == KY {
		goto lu
	}
	m.StepsLeft = b - 1
	Fn1413(m, dJ+128, ch+12)
	a = m.M
	b = m.StepsLeft
	goto y
ld:
	KW = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)))
	if KW != 0 {
		goto y
	}
	goto le
lu:
	*(*int32)(unsafe.Add(a, uint32(dJ)+156)) = 0
	goto y
lf:
	K1 = m.G1
	ci = jA
lv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == 0 {
		goto f
	}
	ck = cj & -1048576
	uJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uJ == 0 {
		goto lw
	}
	dK = uJ
lx:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ci
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+273)))
	if Lb != 1 {
		goto f
	}
	Lc = *(*int32)(unsafe.Add(a, uint32(dK)+156))
	if Lc == ci {
		goto ly
	}
	ai = dK + 128
	Ld = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if Ld == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	uM = -2
	jD = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	uN = jD * -480352335
	if uint32(uN) <= 1 {
		goto lz
	}
	fw = uN & uM
lA:
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	uP = int32(uint32(fw) >> (uint(uO) % 32))
	uQ = uP << 2
	uR = dL + uQ
	jE = *(*int32)(unsafe.Add(a, uint32(uR)))
	if jE == 0 {
		goto f
	}
	uS = 32 - uO
	if dL != 0 {
		goto lB
	}
	uT = 0
lC:
	uU = dL + uT<<2
	if fw == jE&-2 {
		goto lD
	}
lE:
	uV = -1
	uW = int32(int64(uV<<(uint(uS)%32)) ^ int64(uV))
	uX = uW & (uP + 1)
	uY = dL + uX<<2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	if uZ == 0 {
		goto f
	}
	jF = 2
	jG = uZ
	jH = uX
	u0 = uY
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fw == jG&-2 {
		goto lG
	}
lH:
	u1 = (jF + jH) & uW
	u2 = dL + u1<<2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	if u3 != 0 {
		jF = jF + 1
		jG = u3
		jH = u1
		u0 = u2
		goto lF
	}
f:
	u7 = ci + 12
	if uint32(u7) < uint32(jA+uI*12) {
		ci = u7
		goto lv
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(bj)+40))
	jK = Ll
	goto lg
lw:
	jB = *(*int32)(unsafe.Add(a, uint32(ck)+32))
	K2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jB)+8))))
	if K2 == 0 {
		goto f
	}
	K3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ck+int32(uint32(cj)>>6)&16380-192)))))
	if int32(uint32(K3)>>(uint(int32(uint32(cj)>>3))%32))&1 != 0 {
		jC = ck
		goto ck
	}
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+16)))
	if K4 == 1 {
		goto lI
	}
lJ:
	K8 = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(cj&-4096)+4)))
	La = *(*int32)(unsafe.Add(a, uint32(K9<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, K8, cj, La)
	a = m.M
	b = m.StepsLeft
	uK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uK == 0 {
		goto f
	}
	jC = uK & -1048576
ck:
	uL = *(*int32)(unsafe.Add(a, uint32(jC)))
	if uL == 0 {
		goto f
	}
	dK = uL
	goto lx
lI:
	K5 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)+68))
	K7 = *(*int32)(unsafe.Add(a, uint32(K1+172)))
	if K6 != K7 {
		jC = ck
		goto ck
	}
	goto lJ
ly:
	*(*int32)(unsafe.Add(a, uint32(dK)+156)) = 0
	goto f
lz:
	fw = uM
	goto lA
lB:
	uT = int32(1) << (uint(uS) % 32)
	goto lC
cl:
	if uint32(jI) < 2 {
		goto f
	}
	if jI&1 != 0 {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = 0
lL:
	Lh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	u5 = 1
	u6 = Lh - u5
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = u6
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	Lj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if Lj != 0 {
		goto lM
	}
	fx = 0
lN:
	if base.B2i32(uint32(fx) < 5)|base.B2i32(uint32(int32(uint32(fx)>>2)) < uint32(u6)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Lk = Fn1135(m, ai, int32(uint32(fx)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
lD:
	Le = *(*int32)(unsafe.Add(a, uint32(uQ+uU)))
	if Le == jD {
		jI = jE
		jJ = uR
		goto cl
	}
	goto lE
lG:
	Lf = *(*int32)(unsafe.Add(a, uint32(uU+jH<<2)))
	if Lf == jD {
		jI = jG
		jJ = u0
		goto cl
	}
	goto lH
lK:
	u4 = 1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = u4
	Lg = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = Lg + u4
	goto lL
lM:
	fx = u5 << (uint(32-Li) % 32)
	goto lN
lh:
	m.StepsLeft = b - 1
	Fn1062(m, jK)
	a = m.M
	b = m.StepsLeft
	goto li
lj:
	*(*int32)(unsafe.Add(a, uint32(bj)+40)) = 12
	u9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if u9 == 0 {
		goto ch
	}
	va = *(*int32)(unsafe.Add(a, uint32(l)))
	vb = 12
	fy = va
	dM = vb
lO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = jL
	if jL == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(jL&-1048576)))
	if cl == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dM
	cm = cl + 128
	vc = ah + 12
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+273)))
	if Lo != 1 {
		goto z
	}
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+256))
	ve = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	if ve != 0 {
		goto lP
	}
lQ:
	vi = *(*int32)(unsafe.Add(a, uint32(fz)+84))
	if vi != 0 {
		goto lR
	}
lS:
	Lt = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	if Lt != 0 {
		goto lT
	}
lU:
	*(*int32)(unsafe.Add(a, uint32(cm)+28)) = 0
	Lv = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(cm)+28)) = Lv
	Lw = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	Lx = *(*int32)(unsafe.Add(a, uint32(cm)+24))
	if uint32(Lw) < uint32(Lx) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3388(m, cl, 20)
	a = m.M
	b = m.StepsLeft
z:
	vm = 4
	TF = *(*int64)(unsafe.Add(a, uint32(fy+vm)))
	*(*int64)(unsafe.Add(a, uint32(dM+vm))) = TF
	vn = 12
	vo = fy + vn
	if uint32(vo) < uint32(va+u9*vb) {
		fy = vo
		dM = dM + vn
		goto lO
	}
	goto ch
lV:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lP:
	Lp = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	jM = Lp
	vf = ve << 2
lW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(jM)))
	if uint32(vd-Lq) <= 1048575 {
		goto z
	}
	vg = 4
	vh = vf - vg
	if vh != 0 {
		jM = jM + vg
		vf = vh
		goto lW
	}
	goto lQ
lR:
	Lr = *(*int32)(unsafe.Add(a, uint32(fz)+80))
	jN = Lr
	vj = vi << 2
lX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(jN)))
	if uint32(vd-Ls) <= 1048575 {
		goto z
	}
	vk = 4
	vl = vj - vk
	if vl != 0 {
		jN = jN + vk
		vj = vl
		goto lX
	}
	goto lS
lT:
	m.StepsLeft = b - 1
	Lu = Fn1535(m, cm, cl+156)
	a = m.M
	b = m.StepsLeft
	if Lu == 0 {
		goto lV
	}
	goto lU
lk:
	aX = jO
lY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ly = m.G0
	fA = Ly - 16
	m.G0 = fA
	cn = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if cn == 0 {
		goto W
	}
	fB = cn & -1048576
	Lz = *(*int32)(unsafe.Add(a, uint32(fB)))
	if Lz != 0 {
		goto W
	}
	jP = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	LA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jP)+8))))
	if LA == 0 {
		goto W
	}
	LB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fB+int32(uint32(cn)>>6)&16380-192)))))
	if int32(uint32(LB)>>(uint(int32(uint32(cn)>>3))%32))&1 != 0 {
		goto W
	}
	LC = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+16)))
	if LC == 1 {
		goto lZ
	}
l0:
	LH = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(cn&-4096)+4)))
	LJ = *(*int32)(unsafe.Add(a, uint32(LI<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, LH, cn, LJ)
	a = m.M
	b = m.StepsLeft
W:
	co = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if co == 0 {
		goto X
	}
	fC = co & -1048576
	LK = *(*int32)(unsafe.Add(a, uint32(fC)))
	if LK != 0 {
		goto X
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(fC)+32))
	LL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jQ)+8))))
	if LL == 0 {
		goto X
	}
	LM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fC+int32(uint32(co)>>6)&16380-192)))))
	if int32(uint32(LM)>>(uint(int32(uint32(co)>>3))%32))&1 != 0 {
		goto X
	}
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+16)))
	if LN == 1 {
		goto l1
	}
l2:
	LS = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(co&-4096)+4)))
	LU = *(*int32)(unsafe.Add(a, uint32(LT<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, LS, co, LU)
	a = m.M
	b = m.StepsLeft
X:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto A
	}
	fD = aY & -1048576
	vq = *(*int32)(unsafe.Add(a, uint32(fD)))
	if vq == 0 {
		goto l3
	}
	dN = vq
l4:
	*(*int32)(unsafe.Add(a, uint32(fA)+12)) = aX
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+273)))
	if Mb != 1 {
		goto A
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(dN)+156))
	if aX == Mc {
		goto l5
	}
	m.StepsLeft = b - 1
	Fn1413(m, dN+128, fA+12)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = fA + 16
	vt = aX + 24
	if uint32(vt) < uint32(jO+vp*24) {
		aX = vt
		goto lY
	}
	Md = *(*int32)(unsafe.Add(a, uint32(bk)+80))
	jT = Md
	goto ll
lZ:
	LD = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+68))
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF+172)))
	if LE != LG {
		goto W
	}
	goto l0
l1:
	LO = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	LP = *(*int32)(unsafe.Add(a, uint32(LO)+68))
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ+172)))
	if LP != LR {
		goto X
	}
	goto l2
l3:
	jR = *(*int32)(unsafe.Add(a, uint32(fD)+32))
	LV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jR)+8))))
	if LV == 0 {
		goto A
	}
	LW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fD+int32(uint32(aY)>>6)&16380-192)))))
	if int32(uint32(LW)>>(uint(int32(uint32(aY)>>3))%32))&1 != 0 {
		jS = aY
		goto cm
	}
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+16)))
	if LX == 1 {
		goto l6
	}
l7:
	L5 = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	L6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY&-4096)+4)))
	Ma = *(*int32)(unsafe.Add(a, uint32(L6<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, L5, aY, Ma)
	a = m.M
	b = m.StepsLeft
	vr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if vr == 0 {
		goto A
	}
	jS = vr
cm:
	vs = *(*int32)(unsafe.Add(a, uint32(jS&-1048576)))
	if vs == 0 {
		goto A
	}
	dN = vs
	goto l4
l6:
	LY = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	LZ = *(*int32)(unsafe.Add(a, uint32(LY)+68))
	L0 = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(L0+172)))
	if LZ != L3 {
		jS = aY
		goto cm
	}
	goto l7
l5:
	*(*int32)(unsafe.Add(a, uint32(dN)+156)) = 0
	goto A
lm:
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	goto ln
lo:
	*(*int32)(unsafe.Add(a, uint32(bk)+80)) = 24
	vv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if vv == 0 {
		goto ci
	}
	vw = *(*int32)(unsafe.Add(a, uint32(q)))
	vx = 24
	bl = vw
	aZ = vx
l8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jU
	if jU == 0 {
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(jU&-1048576)))
	if cp == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aZ
	cq = cp + 128
	vy = ah + 12
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+273)))
	if Mg != 1 {
		goto B
	}
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	fE = *(*int32)(unsafe.Add(a, uint32(cp)+256))
	vA = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	if vA != 0 {
		goto l9
	}
ma:
	vE = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if vE != 0 {
		goto mb
	}
mc:
	Ml = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	if Ml != 0 {
		goto md
	}
me:
	*(*int32)(unsafe.Add(a, uint32(cq)+28)) = 0
	Mn = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(cq)+28)) = Mn
	Mo = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	Mp = *(*int32)(unsafe.Add(a, uint32(cq)+24))
	if uint32(Mo) < uint32(Mp) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3388(m, cp, 20)
	a = m.M
	b = m.StepsLeft
B:
	vI = 4
	Mq = *(*int32)(unsafe.Add(a, uint32(bl+vI)))
	*(*int32)(unsafe.Add(a, uint32(aZ+vI))) = Mq
	vJ = 8
	Mr = *(*int32)(unsafe.Add(a, uint32(bl+vJ)))
	*(*int32)(unsafe.Add(a, uint32(aZ+vJ))) = Mr
	vK = 12
	TG = *(*int64)(unsafe.Add(a, uint32(bl+vK)))
	*(*int64)(unsafe.Add(a, uint32(aZ+vK))) = TG
	vL = 20
	Ms = *(*int32)(unsafe.Add(a, uint32(bl+vL)))
	*(*int32)(unsafe.Add(a, uint32(aZ+vL))) = Ms
	vM = 24
	vN = bl + vM
	if uint32(vN) < uint32(vw+vv*vx) {
		bl = vN
		aZ = aZ + vM
		goto l8
	}
	goto ci
mf:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l9:
	Mh = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	jV = Mh
	vB = vA << 2
mg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(jV)))
	if uint32(vz-Mi) <= 1048575 {
		goto B
	}
	vC = 4
	vD = vB - vC
	if vD != 0 {
		jV = jV + vC
		vB = vD
		goto mg
	}
	goto ma
mb:
	Mj = *(*int32)(unsafe.Add(a, uint32(fE)+80))
	jW = Mj
	vF = vE << 2
mh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(jW)))
	if uint32(vz-Mk) <= 1048575 {
		goto B
	}
	vG = 4
	vH = vF - vG
	if vH != 0 {
		jW = jW + vG
		vF = vH
		goto mh
	}
	goto mc
md:
	m.StepsLeft = b - 1
	Mm = Fn1535(m, cq, cp+156)
	a = m.M
	b = m.StepsLeft
	if Mm == 0 {
		goto mf
	}
	goto me
lp:
	jY = jX
mi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Mt = Fn1732(m, jY)
	a = m.M
	b = m.StepsLeft
	vP = 28
	if uint32(Mt+vP) < uint32(jX+vO*28) {
		jY = jY + vP
		goto mi
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	jZ = Mu
	goto lq
lr:
	m.StepsLeft = b - 1
	Fn1062(m, jZ)
	a = m.M
	b = m.StepsLeft
	goto ls
lt:
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = 28
	vR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if vR == 0 {
		goto cj
	}
	vS = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = 0
mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = a0 + 28
	bm = a0 + vS
	Mx = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = Mx
	vU = a0 + 32
	j0 = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = j0
	if j0 == 0 {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j0&-1048576)))
	if cr == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = vU
	cs = cr + 128
	vV = ah + 12
	My = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+273)))
	if My != 1 {
		goto C
	}
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	fF = *(*int32)(unsafe.Add(a, uint32(cr)+256))
	vX = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	if vX != 0 {
		goto mk
	}
ml:
	v1 = *(*int32)(unsafe.Add(a, uint32(fF)+84))
	if v1 != 0 {
		goto mm
	}
mn:
	MD = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	if MD != 0 {
		goto mo
	}
mp:
	*(*int32)(unsafe.Add(a, uint32(cs)+28)) = 0
	MF = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(cs)+28)) = MF
	MG = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	MH = *(*int32)(unsafe.Add(a, uint32(cs)+24))
	if uint32(MG) < uint32(MH) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3388(m, cr, 20)
	a = m.M
	b = m.StepsLeft
C:
	MI = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	*(*int32)(unsafe.Add(a, uint32(a0+36))) = MI
	MJ = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	*(*int32)(unsafe.Add(a, uint32(a0+40))) = MJ
	TH = *(*int64)(unsafe.Add(a, uint32(bm+16)))
	*(*int64)(unsafe.Add(a, uint32(a0+44))) = TH
	MK = *(*int32)(unsafe.Add(a, uint32(bm+24)))
	*(*int32)(unsafe.Add(a, uint32(a0+52))) = MK
	if uint32(bm+28) < uint32(vS+vR*28) {
		a0 = vT
		goto mj
	}
	goto cj
mq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mk:
	Mz = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	j1 = Mz
	vY = vX << 2
mr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MA = *(*int32)(unsafe.Add(a, uint32(j1)))
	if uint32(vW-MA) <= 1048575 {
		goto C
	}
	vZ = 4
	v0 = vY - vZ
	if v0 != 0 {
		j1 = j1 + vZ
		vY = v0
		goto mr
	}
	goto ml
mm:
	MB = *(*int32)(unsafe.Add(a, uint32(fF)+80))
	j2 = MB
	v2 = v1 << 2
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MC = *(*int32)(unsafe.Add(a, uint32(j2)))
	if uint32(vW-MC) <= 1048575 {
		goto C
	}
	v3 = 4
	v4 = v2 - v3
	if v4 != 0 {
		j2 = j2 + v3
		v2 = v4
		goto ms
	}
	goto mn
mo:
	m.StepsLeft = b - 1
	ME = Fn1535(m, cs, cr+156)
	a = m.M
	b = m.StepsLeft
	if ME == 0 {
		goto mq
	}
	goto mp
iH:
	v9 = *(*int32)(unsafe.Add(a, uint32(j4)))
	if v9 != 4 {
		goto mt
	}
mu:
	m.StepsLeft = b - 1
	Fn1062(m, j4)
	a = m.M
	b = m.StepsLeft
	goto iI
mt:
	m.StepsLeft = b - 1
	Fn1062(m, v9)
	a = m.M
	b = m.StepsLeft
	goto mu
iF:
	j6 = j5
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	M0 = Fn1732(m, j6)
	a = m.M
	b = m.StepsLeft
	wb = 28
	if uint32(M0+wb) < uint32(j5+wa*28) {
		j6 = j6 + wb
		goto mv
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j7 = M1
	goto iG
iD:
	a2 = j8
mw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M4 = m.G0
	fK = M4 - 16
	m.G0 = fK
	ct = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if ct == 0 {
		goto Y
	}
	fL = ct & -1048576
	M5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if M5 != 0 {
		goto Y
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(fL)+32))
	M6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j9)+8))))
	if M6 == 0 {
		goto Y
	}
	M7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fL+int32(uint32(ct)>>6)&16380-192)))))
	if int32(uint32(M7)>>(uint(int32(uint32(ct)>>3))%32))&1 != 0 {
		goto Y
	}
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(j9)+16)))
	if M8 == 1 {
		goto mx
	}
my:
	Nd = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(ct&-4096)+4)))
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Nd, ct, Nf)
	a = m.M
	b = m.StepsLeft
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if cu == 0 {
		goto Z
	}
	fM = cu & -1048576
	Ng = *(*int32)(unsafe.Add(a, uint32(fM)))
	if Ng != 0 {
		goto Z
	}
	ka = *(*int32)(unsafe.Add(a, uint32(fM)+32))
	Nh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ka)+8))))
	if Nh == 0 {
		goto Z
	}
	Ni = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fM+int32(uint32(cu)>>6)&16380-192)))))
	if int32(uint32(Ni)>>(uint(int32(uint32(cu)>>3))%32))&1 != 0 {
		goto Z
	}
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+16)))
	if Nj == 1 {
		goto mz
	}
mA:
	No = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(cu&-4096)+4)))
	Nq = *(*int32)(unsafe.Add(a, uint32(Np<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, No, cu, Nq)
	a = m.M
	b = m.StepsLeft
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto D
	}
	fN = a3 & -1048576
	wd = *(*int32)(unsafe.Add(a, uint32(fN)))
	if wd == 0 {
		goto mB
	}
	dP = wd
mC:
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = a2
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+273)))
	if NB != 1 {
		goto D
	}
	NC = *(*int32)(unsafe.Add(a, uint32(dP)+156))
	if a2 == NC {
		goto mD
	}
	m.StepsLeft = b - 1
	Fn1413(m, dP+128, fK+12)
	a = m.M
	b = m.StepsLeft
D:
	m.G0 = fK + 16
	wg = a2 + 24
	if uint32(wg) < uint32(j8+wc*24) {
		a2 = wg
		goto mw
	}
	ND = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kd = ND
	goto iE
mx:
	M9 = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+68))
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb+172)))
	if Na != Nc {
		goto Y
	}
	goto my
mz:
	Nk = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+68))
	Nm = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm+172)))
	if Nl != Nn {
		goto Z
	}
	goto mA
mB:
	kb = *(*int32)(unsafe.Add(a, uint32(fN)+32))
	Nr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kb)+8))))
	if Nr == 0 {
		goto D
	}
	Ns = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fN+int32(uint32(a3)>>6)&16380-192)))))
	if int32(uint32(Ns)>>(uint(int32(uint32(a3)>>3))%32))&1 != 0 {
		kc = a3
		goto cn
	}
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+16)))
	if Nt == 1 {
		goto mE
	}
mF:
	Ny = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(a3&-4096)+4)))
	NA = *(*int32)(unsafe.Add(a, uint32(Nz<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Ny, a3, NA)
	a = m.M
	b = m.StepsLeft
	we = *(*int32)(unsafe.Add(a, uint32(a2)))
	if we == 0 {
		goto D
	}
	kc = we
cn:
	wf = *(*int32)(unsafe.Add(a, uint32(kc&-1048576)))
	if wf == 0 {
		goto D
	}
	dP = wf
	goto mC
mE:
	Nu = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)+68))
	Nw = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw+172)))
	if Nv != Nx {
		kc = a3
		goto cn
	}
	goto mF
mD:
	*(*int32)(unsafe.Add(a, uint32(dP)+156)) = 0
	goto D
iz:
	NH = m.G1
	cw = kf
mG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if a4 == 0 {
		goto E
	}
	fP = a4 & -1048576
	wi = *(*int32)(unsafe.Add(a, uint32(fP)))
	if wi == 0 {
		goto mH
	}
	dQ = wi
mI:
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = cw
	NR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+273)))
	if NR != 1 {
		goto E
	}
	NS = *(*int32)(unsafe.Add(a, uint32(dQ)+156))
	if NS == cw {
		goto mJ
	}
	m.StepsLeft = b - 1
	Fn1413(m, dQ+128, fO+12)
	a = m.M
	b = m.StepsLeft
E:
	wl = cw + 12
	if uint32(wl) < uint32(kf+wh*12) {
		cw = wl
		goto mG
	}
	NT = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	ki = NT
	goto iA
mH:
	kg = *(*int32)(unsafe.Add(a, uint32(fP)+32))
	NI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kg)+8))))
	if NI == 0 {
		goto E
	}
	NJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fP+int32(uint32(a4)>>6)&16380-192)))))
	if int32(uint32(NJ)>>(uint(int32(uint32(a4)>>3))%32))&1 != 0 {
		kh = a4
		goto co
	}
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+16)))
	if NK == 1 {
		goto mK
	}
mL:
	NO = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(a4&-4096)+4)))
	NQ = *(*int32)(unsafe.Add(a, uint32(NP<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, NO, a4, NQ)
	a = m.M
	b = m.StepsLeft
	wj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if wj == 0 {
		goto E
	}
	kh = wj
co:
	wk = *(*int32)(unsafe.Add(a, uint32(kh&-1048576)))
	if wk == 0 {
		goto E
	}
	dQ = wk
	goto mI
mK:
	NL = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	NM = *(*int32)(unsafe.Add(a, uint32(NL)+68))
	NN = *(*int32)(unsafe.Add(a, uint32(NH+172)))
	if NM != NN {
		kh = a4
		goto co
	}
	goto mL
mJ:
	*(*int32)(unsafe.Add(a, uint32(dQ)+156)) = 0
	goto E
iB:
	m.StepsLeft = b - 1
	Fn1062(m, ki)
	a = m.M
	b = m.StepsLeft
	goto iC
fr:
	NX = m.G1
	cy = kk
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if a5 == 0 {
		goto F
	}
	fR = a5 & -1048576
	wn = *(*int32)(unsafe.Add(a, uint32(fR)))
	if wn == 0 {
		goto mN
	}
	dR = wn
mO:
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = cy
	N7 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+273)))
	if N7 != 1 {
		goto F
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(dR)+156))
	if N8 == cy {
		goto mP
	}
	m.StepsLeft = b - 1
	Fn1413(m, dR+128, fQ+12)
	a = m.M
	b = m.StepsLeft
F:
	wq = cy + 4
	if uint32(wq) < uint32(kk+wm<<2) {
		cy = wq
		goto mM
	}
	N9 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	kn = N9
	goto fs
mN:
	kl = *(*int32)(unsafe.Add(a, uint32(fR)+32))
	NY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kl)+8))))
	if NY == 0 {
		goto F
	}
	NZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fR+int32(uint32(a5)>>6)&16380-192)))))
	if int32(uint32(NZ)>>(uint(int32(uint32(a5)>>3))%32))&1 != 0 {
		km = a5
		goto cp
	}
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+16)))
	if N0 == 1 {
		goto mQ
	}
mR:
	N4 = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(a5&-4096)+4)))
	N6 = *(*int32)(unsafe.Add(a, uint32(N5<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, N4, a5, N6)
	a = m.M
	b = m.StepsLeft
	wo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if wo == 0 {
		goto F
	}
	km = wo
cp:
	wp = *(*int32)(unsafe.Add(a, uint32(km&-1048576)))
	if wp == 0 {
		goto F
	}
	dR = wp
	goto mO
mQ:
	N1 = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)+68))
	N3 = *(*int32)(unsafe.Add(a, uint32(NX+172)))
	if N2 != N3 {
		km = a5
		goto cp
	}
	goto mR
mP:
	*(*int32)(unsafe.Add(a, uint32(dR)+156)) = 0
	goto F
ft:
	m.StepsLeft = b - 1
	Fn1062(m, kn)
	a = m.M
	b = m.StepsLeft
	goto fu
ej:
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = wu
	wv = e + 20
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = wv
	Og = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g + 176
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = Og
	cB = wv
	wD = wt
	wE = g + 184
	goto ep
ek:
	wy = ko
	goto em
el:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e + 12
	Ol = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R + 4
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Ol
	cA = 0
	goto ag
en:
	cA = 0
	goto ag
eo:
	*(*int32)(unsafe.Add(a, uint32(kr))) = wC
	p = g
	H = 0
	I = dT
	goto a
eq:
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = cB
	*(*int32)(unsafe.Add(a, uint32(g)+172)) = wF
	*(*int32)(unsafe.Add(a, uint32(cB))) = g + 164
	wG = g + 176
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = wG
	wN = wG
	wO = g + 172
	goto ev
er:
	wJ = ks
	goto et
es:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = e + 12
	Oz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S + 4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Oz
	cC = 0
	goto ah
eu:
	cC = 0
	goto ah
ew:
	OG = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	OH = int32(*(*uint16)(unsafe.Add(a, uint32(OG)+16)))
	wP = OH
	goto ex
ey:
	*(*int32)(unsafe.Add(a, uint32(cB))) = wN
	goto eJ
eA:
	OL = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if uint32(OL) <= uint32(fU) {
		goto g
	}
	OM = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	dV = OM + ky
	goto eB
eC:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(bn+16))))
	wR = 1
	if kA&8 != 0 {
		goto mS
	}
	wS = wE
mT:
	m.StepsLeft = b - 1
	G = Fn3237(m, e, int32(uint32(kA)>>3)&wR, wR, wS)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto bf
	}
	TI = int64(*(*uint16)(unsafe.Add(a, uint32(dV)+32)))
	*(*int64)(unsafe.Add(a, uint32(G+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(G+16))) = base.I64_extend_i32_u(kA) | TI<<16 | -541165879296
	*(*int64)(unsafe.Add(a, uint32(g)+136)) = -532575944704
	dW = 1
	lQ = *(*int64)(unsafe.Add(a, uint32(g+136)))
	*(*int64)(unsafe.Add(a, uint32(G+24))) = lQ
	if uint64(lQ) < 18446743571198377984 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(lQ)&-1048576)))
	if x == 0 {
		goto G
	}
	wT = *(*int32)(unsafe.Add(a, uint32(x)+188))
	if wT != G {
		goto aU
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if uint32(dW) < uint32(cD) {
		goto mU
	}
	OP = *(*int32)(unsafe.Add(a, uint32(x)+196))
	wV = OP + cD
	if uint32(wV) < uint32(dW) {
		goto aU
	}
	kB = 2
	kC = wV
mV:
	if uint32(dW) < uint32(cD) {
		goto mW
	}
	kD = cD
mX:
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = kD
	if uint32(kB) < uint32(kC) {
		goto mY
	}
	wW = kB
mZ:
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = wW - kD
m0:
	a6 = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if a6 == 0 {
		a8 = G
		goto aJ
	}
	if a6&-268435456 == 268435456 {
		goto m1
	}
	kE = a6 & -268238848
	if kE != 537001984 {
		goto m2
	}
	O1 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[11])))
	dX = O2 + a6&65535<<2
av:
	wY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if wY == 0 {
		a8 = G
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(g)+136)) = base.I64_extend_i32_u(wY) | -489626271744
	dY = 3
	lR = *(*int64)(unsafe.Add(a, uint32(g+136)))
	*(*int64)(unsafe.Add(a, uint32(G+40))) = lR
	if uint64(lR) < 18446743571198377984 {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(lR)&-1048576)))
	if y == 0 {
		goto H
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(y)+188))
	if wZ != G {
		goto aV
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if uint32(dY) < uint32(cE) {
		goto m3
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(y)+196))
	w1 = O6 + cE
	if uint32(w1) < uint32(dY) {
		goto aV
	}
	kF = 4
	kG = w1
m4:
	if uint32(dY) < uint32(cE) {
		goto m5
	}
	kH = cE
m6:
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = kH
	if uint32(kF) < uint32(kG) {
		goto m7
	}
	w2 = kF
m8:
	*(*int32)(unsafe.Add(a, uint32(y)+196)) = w2 - kH
m9:
	a8 = G
	goto aJ
mS:
	wS = wO
	goto mT
na:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto m0
aU:
	OQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if OQ != 1 {
		goto G
	}
	OR = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if OR != 0 {
		goto G
	}
	if wT != 0 {
		goto nb
	}
nc:
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = dW
	*(*int32)(unsafe.Add(a, uint32(x)+188)) = G
	OT = *(*int32)(unsafe.Add(a, uint32(x)+172))
	OU = *(*int32)(unsafe.Add(a, uint32(x)+184))
	if uint32(OT) < uint32(OU) {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3388(m, x, 21)
	a = m.M
	b = m.StepsLeft
	goto G
mU:
	wU = 2
	if uint32(wU) < uint32(cD) {
		goto aU
	}
	OO = *(*int32)(unsafe.Add(a, uint32(x)+196))
	kB = wU
	kC = OO + cD
	goto mV
mW:
	kD = dW
	goto mX
mY:
	wW = kC
	goto mZ
nb:
	m.StepsLeft = b - 1
	OS = Fn1126(m, x+160, x+188)
	a = m.M
	b = m.StepsLeft
	if OS == 0 {
		goto na
	}
	goto nc
m1:
	wX = a6 & 268435455
	OV = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if uint32(OV) <= uint32(wX) {
		goto aH
	}
	OW = *(*int32)(unsafe.Add(a, uint32(cz)))
	dX = OW + wX<<2
	goto av
nd:
	O3 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[11])))
	dX = O4 + a6&255<<2 + 17408
	goto av
m2:
	if kE == 536936448 {
		OZ = *(*int32)(unsafe.Add(a, uint32(e)+112))
		O0 = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[11])))
		dX = O0 + a6&255<<2 + 16384
		goto av
	}
	if kE != 536870912 {
		goto nd
	}
	OX = *(*int32)(unsafe.Add(a, uint32(e)+112))
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[12])))
	dX = OY + a6&65535<<2
	goto av
ne:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto m9
aV:
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if O7 != 1 {
		goto H
	}
	O8 = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if O8 != 0 {
		goto H
	}
	if wZ != 0 {
		goto nf
	}
ng:
	*(*int32)(unsafe.Add(a, uint32(y)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = dY
	*(*int32)(unsafe.Add(a, uint32(y)+188)) = G
	Pa = *(*int32)(unsafe.Add(a, uint32(y)+172))
	Pb = *(*int32)(unsafe.Add(a, uint32(y)+184))
	if uint32(Pa) < uint32(Pb) {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, 21)
	a = m.M
	b = m.StepsLeft
	goto H
m3:
	w0 = 4
	if uint32(w0) < uint32(cE) {
		goto aV
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(y)+196))
	kF = w0
	kG = O5 + cE
	goto m4
m5:
	kH = dY
	goto m6
m7:
	w2 = kG
	goto m8
nf:
	m.StepsLeft = b - 1
	O9 = Fn1126(m, y+160, y+188)
	a = m.M
	b = m.StepsLeft
	if O9 == 0 {
		goto ne
	}
	goto ng
nh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+16)))
	Pg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v + 8
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Pg
	a7 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if a7 != 0 {
		goto ni
	}
nj:
	Ps = int32(*(*uint16)(unsafe.Add(a, uint32(dV)+32)))
	Pt = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+16)))
	w7 = 1
	m.StepsLeft = b - 1
	Pu = Fn6769(m, e, 0, Ps, Pt, 8637760, v+16, w5, int32(uint32(Pf)>>3)&w7, w7)
	a = m.M
	b = m.StepsLeft
	Pv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Pw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(Pv))) = Pw
	kJ = Pu
	goto eE
ni:
	if a7&-268435456 == 268435456 {
		goto nk
	}
	kI = a7 & -268238848
	if kI != 537001984 {
		goto nl
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(e)+112))
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[11])))
	dZ = Po + a7&65535<<2
aw:
	Pr = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Pr
	goto nj
nk:
	w6 = a7 & 268435455
	Ph = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if uint32(Ph) <= uint32(w6) {
		goto nh
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(cz)))
	dZ = Pi + w6<<2
	goto aw
nm:
	Pp = *(*int32)(unsafe.Add(a, uint32(e)+112))
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[11])))
	dZ = Pq + a7&255<<2 + 17408
	goto aw
nl:
	if kI == 536936448 {
		Pl = *(*int32)(unsafe.Add(a, uint32(e)+112))
		Pm = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[11])))
		dZ = Pm + a7&255<<2 + 16384
		goto aw
	}
	if kI != 536870912 {
		goto nm
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(e)+112))
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[12])))
	dZ = Pk + a7&65535<<2
	goto aw
eF:
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if bo&-268435456 == 268435456 {
		goto nn
	}
	kK = bo & -268238848
	if kK != 537001984 {
		goto no
	}
	PG = *(*int32)(unsafe.Add(a, uint32(e)+112))
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[11])))
	d0 = PH + bo&65535<<2
ax:
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(d0))))
	if z0 == 0 {
		goto np
	}
	z1 = z0 | -489626271744
nq:
	*(*int64)(unsafe.Add(a, uint32(g)+136)) = z1
	d1 = 3
	w9 = a8 + 40
	z2 = *(*int64)(unsafe.Add(a, uint32(w9)))
	if uint64(z2) < 18446743571198377984 {
		goto aa
	}
	d2 = base.I32_wrap_i64(z2)
	fV = d2 & -1048576
	PK = *(*int32)(unsafe.Add(a, uint32(fV)))
	if PK != 0 {
		goto aa
	}
	kL = *(*int32)(unsafe.Add(a, uint32(fV)+32))
	PL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kL)+8))))
	if PL == 0 {
		goto aa
	}
	PM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fV+int32(uint32(d2)>>6)&16380-192)))))
	if int32(uint32(PM)>>(uint(int32(uint32(d2)>>3))%32))&1 != 0 {
		goto aa
	}
	PN = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+16)))
	if PN == 1 {
		goto nr
	}
ns:
	PS = *(*int32)(unsafe.Add(a, uint32(kL)+4))
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(d2&-4096)+4)))
	PU = *(*int32)(unsafe.Add(a, uint32(PT<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, PS, d2, PU)
	a = m.M
	b = m.StepsLeft
aa:
	lS = *(*int64)(unsafe.Add(a, uint32(g+136)))
	*(*int64)(unsafe.Add(a, uint32(w9))) = lS
	if uint64(lS) < 18446743571198377984 {
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(lS)&-1048576)))
	if z == 0 {
		goto I
	}
	xa = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if xa != a8 {
		goto aW
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if uint32(d1) < uint32(cF) {
		goto nt
	}
	PW = *(*int32)(unsafe.Add(a, uint32(z)+196))
	xc = PW + cF
	if uint32(xc) < uint32(d1) {
		goto aW
	}
	kM = 4
	kN = xc
nu:
	if uint32(d1) < uint32(cF) {
		goto nv
	}
	kO = cF
nw:
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = kO
	if uint32(kM) < uint32(kN) {
		goto nx
	}
	xd = kM
ny:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = xd - kO
nz:
	goto eG
nn:
	w8 = bo & 268435455
	PA = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if uint32(PA) <= uint32(w8) {
		goto aH
	}
	PB = *(*int32)(unsafe.Add(a, uint32(cz)))
	d0 = PB + w8<<2
	goto ax
nA:
	PI = *(*int32)(unsafe.Add(a, uint32(e)+112))
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[11])))
	d0 = PJ + bo&255<<2 + 17408
	goto ax
no:
	if kK == 536936448 {
		PE = *(*int32)(unsafe.Add(a, uint32(e)+112))
		PF = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[11])))
		d0 = PF + bo&255<<2 + 16384
		goto ax
	}
	if kK != 536870912 {
		goto nA
	}
	PC = *(*int32)(unsafe.Add(a, uint32(e)+112))
	PD = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[12])))
	d0 = PD + bo&65535<<2
	goto ax
np:
	z1 = -523986010112
	goto nq
nr:
	PO = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+68))
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ+172)))
	if PP != PR {
		goto aa
	}
	goto ns
nB:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto nz
aW:
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if PX != 1 {
		goto I
	}
	PY = *(*int32)(unsafe.Add(a, uint32(a8&-1048576)))
	if PY != 0 {
		goto I
	}
	if xa != 0 {
		goto nC
	}
nD:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = d1
	*(*int32)(unsafe.Add(a, uint32(z)+188)) = a8
	P0 = *(*int32)(unsafe.Add(a, uint32(z)+172))
	P1 = *(*int32)(unsafe.Add(a, uint32(z)+184))
	if uint32(P0) < uint32(P1) {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3388(m, z, 21)
	a = m.M
	b = m.StepsLeft
	goto I
nt:
	xb = 4
	if uint32(xb) < uint32(cF) {
		goto aW
	}
	PV = *(*int32)(unsafe.Add(a, uint32(z)+196))
	kM = xb
	kN = PV + cF
	goto nu
nv:
	kO = d1
	goto nw
nx:
	xd = kN
	goto ny
nC:
	m.StepsLeft = b - 1
	PZ = Fn1126(m, z+160, z+188)
	a = m.M
	b = m.StepsLeft
	if PZ == 0 {
		goto nB
	}
	goto nD
eH:
	xe = dS + 12
	goto eI
dj:
	xh = xg
	goto dk
dl:
	kQ = xj
	goto dm
dn:
	xk = kQ
	goto do
dq:
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(kS&-4096)+4)))
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf<<2)+uint32(_consts[7])))
	xo = Qg
	goto dr
ds:
	Qh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	Qi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Qi == 1 {
		goto nE
	}
	xp = Qh + fW<<2
nF:
	*(*int32)(unsafe.Add(a, uint32(xp))) = kS & -8
	xq = fW + 1
	goto dt
nE:
	xp = xg
	goto nF
du:
	xt = w + 24
	kT = 0
	kU = kT
	fX = kT
	fY = kT
nG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if uint32(Qj) <= uint32(fX) {
		goto g
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if uint32(Qk) <= uint32(fX) {
		goto g
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(o)+112))
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql+fY)))
	Qn = *(*int32)(unsafe.Add(a, uint32(o)+104))
	kV = Qn + kU
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(kV+17))))
	if Qo&1 != 0 {
		goto nH
	}
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+52)))
	if Qs != 0 {
		goto aF
	}
	xv = a9 + 40
nI:
	Qt = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = Qt
	Qu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 176
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = Qu
	m.StepsLeft = b - 1
	xw = Fn3232(m, kV, i, as, d+184, Qm)
	a = m.M
	b = m.StepsLeft
	Qv = *(*int32)(unsafe.Add(a, uint32(d)+176))
	Qw = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(Qv))) = Qw
	if xw == 0 {
		goto nJ
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Qy = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Qy == 1 {
		goto nK
	}
	xx = Qx + fY
nL:
	*(*int32)(unsafe.Add(a, uint32(xx))) = xw
	xy = fX + 1
	if xs != xy {
		kU = kU + 20
		fX = xy
		fY = fY + 4
		goto nG
	}
	goto dv
nH:
	Qp = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Qq = *(*int32)(unsafe.Add(a, uint32(kV)))
	Qr = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Qr == 1 {
		goto nM
	}
	xu = Qp + Qq<<2
nN:
	xv = xu
	goto nI
nM:
	xu = xt
	goto nN
nJ:
	p = d
	H = 0
	I = ba
	goto a
nK:
	xx = xt
	goto nL
dy:
	RO = *(*int32)(unsafe.Add(a, uint32(E)+80))
	RP = int32(*(*uint16)(unsafe.Add(a, uint32(RO)+16)))
	ea = base.B2i32(RP == 0)
	goto dz
cq:
	RM = *(*int32)(unsafe.Add(a, uint32(d)+136))
	RN = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(RM))) = RN
	p = d
	H = 0
	I = ba
	goto a
nO:
	*(*int32)(unsafe.Add(a, uint32(d3))) = k2
	goto cq
dw:
	xz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d + 136
	xA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = xA
	kW = i + 12
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = kW
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = xz
	kX = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if kX != 0 {
		goto nP
	}
	cG = xA
nQ:
	if cG != kX {
		goto nR
	}
	yW = i
	yX = a9
	yY = o
	yZ = w
	y0 = d
	y1 = as
	y2 = xz
	y3 = ba
	y4 = bp
	y5 = kW
nS:
	*(*int32)(unsafe.Add(a, uint32(y5))) = y2
	cP = yW
	lp = yX
	E = yY
	T = yZ
	au = y0
	y6 = y1
	d9 = y3
	y7 = y4
	goto dx
nP:
	Qz = *(*int32)(unsafe.Add(a, uint32(o)+80))
	QA = int32(*(*uint16)(unsafe.Add(a, uint32(Qz)+16)))
	cG = base.B2i32(QA == 0)
	goto nQ
nR:
	d3 = i + 16
	kY = cG * 36
	kZ = cG << 2
	d4 = cG
	k0 = cG * 20
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QB = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if uint32(QB) <= uint32(d4) {
		goto g
	}
	QC = *(*int32)(unsafe.Add(a, uint32(o)+80))
	xB = 0
	QD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if QD == xB {
		goto nU
	}
	d5 = xB
nV:
	QG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	QH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if QH == 1 {
		goto nW
	}
	xC = QG + kZ
nX:
	QI = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = QI
	k1 = QC + k0
	xD = k1 + 18
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(xD))))
	if xE&4 != 0 {
		goto nY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = kW
	QL = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = QL
	QM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d + 176
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = QM
	xF = 4
	xG = k1 + xF
	at = *(*int32)(unsafe.Add(a, uint32(xG)))
	k3 = d5 + xF
	xH = *(*int32)(unsafe.Add(a, uint32(d5)))
	QN = m.G0
	D = QN - 32
	m.G0 = D
	m.StepsLeft = b - 1
	t = Fn3396(m, i, 28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto nZ
	}
n0:
	cO = 0
cr:
	m.G0 = D + 32
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = d3
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = cO
	yG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d + 164
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = yG
	if cO != 0 {
		goto n1
	}
	yR = yG
	yS = d3
n2:
	*(*int32)(unsafe.Add(a, uint32(yS))) = yR
	Rx = *(*int32)(unsafe.Add(a, uint32(d)+176))
	Ry = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(Rx))) = Ry
	goto cq
n3:
	RI = *(*int32)(unsafe.Add(a, uint32(d)+140))
	RJ = *(*int32)(unsafe.Add(a, uint32(d)+136))
	yW = i
	yX = a9
	yY = o
	yZ = w
	y0 = d
	y1 = as
	y2 = RI
	y3 = ba
	y4 = bp
	y5 = RJ
	goto nS
nU:
	QE = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if uint32(QE) <= uint32(d4) {
		goto g
	}
	QF = *(*int32)(unsafe.Add(a, uint32(o)+88))
	d5 = QF + kY
	goto nV
nW:
	xC = w + 12
	goto nX
aX:
	yV = d4 + 1
	if kX != yV {
		kY = kY + 36
		kZ = kZ + 4
		d4 = yV
		k0 = k0 + 20
		goto nT
	}
	goto n3
nY:
	if xE&1 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	fZ = Fn6913(m, i, as, o, w, d4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d3
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = fZ
	k2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d + 176
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = k2
	if fZ == 0 {
		goto nO
	}
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(xD))))
	if QJ&2 != 0 {
		goto n4
	}
n5:
	*(*int32)(unsafe.Add(a, uint32(d3))) = k2
	goto aX
n4:
	QK = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
	*(*int32)(unsafe.Add(a, uint32(fZ)+44)) = QK | 16384
	goto n5
nZ:
	k4 = *(*int32)(unsafe.Add(a, uint32(d+184)))
	k5 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	xI = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(xI))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k5
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 3
	if k5 == xI {
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k5&-1048576)))
	if cH == 0 {
		goto J
	}
	xJ = 8
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t + xJ
	cI = cH + 128
	xK = D + xJ
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+273)))
	if QO != 1 {
		goto J
	}
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cH)+256))
	xM = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	if xM != 0 {
		goto n6
	}
n7:
	xQ = *(*int32)(unsafe.Add(a, uint32(f0)+84))
	if xQ != 0 {
		goto n8
	}
n9:
	QT = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	if QT != 0 {
		goto oa
	}
ob:
	*(*int32)(unsafe.Add(a, uint32(cI)+28)) = 0
	QV = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(cI)+28)) = QV
	QW = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	QX = *(*int32)(unsafe.Add(a, uint32(cI)+24))
	if uint32(QW) < uint32(QX) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3388(m, cH, 20)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k4
	if k4 == 0 {
		goto K
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k4&-1048576)))
	if cJ == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t + 12
	cK = cJ + 128
	xU = D + 8
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+273)))
	if QY != 1 {
		goto K
	}
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cJ)+256))
	xW = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	if xW != 0 {
		goto oc
	}
od:
	x0 = *(*int32)(unsafe.Add(a, uint32(f1)+84))
	if x0 != 0 {
		goto oe
	}
of:
	Q3 = *(*int32)(unsafe.Add(a, uint32(cK)+28))
	if Q3 != 0 {
		goto og
	}
oh:
	*(*int32)(unsafe.Add(a, uint32(cK)+28)) = 0
	Q5 = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(cK)+28)) = Q5
	Q6 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	Q7 = *(*int32)(unsafe.Add(a, uint32(cK)+24))
	if uint32(Q6) < uint32(Q7) {
		goto K
	}
	m.StepsLeft = b - 1
	Fn3388(m, cJ, 20)
	a = m.M
	b = m.StepsLeft
K:
	TJ = *(*int64)(unsafe.Add(a, uint32(k3)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(k3)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(k3)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = TL
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = xH
	if at != 0 {
		goto oi
	}
	if xH&2097152 == 0 {
		cO = t
		goto cr
	}
	Rl = *(*int32)(unsafe.Add(a, uint32(i)+84))
	yw = 0
	m.StepsLeft = b - 1
	lg = Fn3408(m, Rl+996, 8, yw, yw)
	a = m.M
	b = m.StepsLeft
	if lg != 0 {
		goto oj
	}
	m.StepsLeft = b - 1
	Fn6684(m, i)
	a = m.M
	b = m.StepsLeft
ok:
	cN = 0
aY:
	yx = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = D + 12
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 25515860
	yy = i + 56
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = yy
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = yx
	if cN != 0 {
		goto ol
	}
	*(*int32)(unsafe.Add(a, uint32(yy))) = yx
	goto n0
om:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n6:
	QP = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	k6 = QP
	xN = xM << 2
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(k6)))
	if uint32(xL-QQ) <= 1048575 {
		goto J
	}
	xO = 4
	xP = xN - xO
	if xP != 0 {
		k6 = k6 + xO
		xN = xP
		goto on
	}
	goto n7
n8:
	QR = *(*int32)(unsafe.Add(a, uint32(f0)+80))
	k7 = QR
	xR = xQ << 2
oo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QS = *(*int32)(unsafe.Add(a, uint32(k7)))
	if uint32(xL-QS) <= 1048575 {
		goto J
	}
	xS = 4
	xT = xR - xS
	if xT != 0 {
		k7 = k7 + xS
		xR = xT
		goto oo
	}
	goto n9
oa:
	m.StepsLeft = b - 1
	QU = Fn1535(m, cI, cH+156)
	a = m.M
	b = m.StepsLeft
	if QU == 0 {
		goto om
	}
	goto ob
op:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oc:
	QZ = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	k8 = QZ
	xX = xW << 2
oq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q0 = *(*int32)(unsafe.Add(a, uint32(k8)))
	if uint32(xV-Q0) <= 1048575 {
		goto K
	}
	xY = 4
	xZ = xX - xY
	if xZ != 0 {
		k8 = k8 + xY
		xX = xZ
		goto oq
	}
	goto od
oe:
	Q1 = *(*int32)(unsafe.Add(a, uint32(f1)+80))
	k9 = Q1
	x1 = x0 << 2
or:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(k9)))
	if uint32(xV-Q2) <= 1048575 {
		goto K
	}
	x2 = 4
	x3 = x1 - x2
	if x3 != 0 {
		k9 = k9 + x2
		x1 = x3
		goto or
	}
	goto of
og:
	m.StepsLeft = b - 1
	Q4 = Fn1535(m, cK, cJ+156)
	a = m.M
	b = m.StepsLeft
	if Q4 == 0 {
		goto op
	}
	goto oh
oi:
	if uint32(at) <= 1073741823 {
		goto os
	}
ot:
	if i != 0 {
		goto ou
	}
ov:
	goto ok
ow:
	cL = 0
	Ra = *(*int32)(unsafe.Add(a, uint32(i)+84))
	bq = Ra + 996
	if 1044481 <= uint32(d6) {
		goto ox
	}
	if uint32(d6) <= 4080 {
		goto oy
	}
	d7 = (la + 4103) & 2093056
	x7 = 28 - base.I32_clz(d7-1)
	m.StepsLeft = b - 1
	x8 = Fn3409(m, bq, d7, x7, 16, cL)
	a = m.M
	b = m.StepsLeft
	if x8 == 0 {
		goto oz
	}
	d8 = x8
oA:
	ya = d8 & -1048576
	yb = ya | int32(uint32(d8)>>15)&28
	yc = 1
	yd = 12
	ye = int32(uint32(d8) >> (uint(yd) % 32))
	Rd = *(*int32)(unsafe.Add(a, uint32(yb)+52))
	*(*int32)(unsafe.Add(a, uint32(yb)+52)) = int32(int64(yc<<(uint(ye)%32)) | int64(Rd))
	lb = ye&255 + int32(uint32(d7)>>(uint(yd)%32)) - yc
	yf = int32(uint32(lb) >> 5)
	if uint32(lb) < 256 {
		goto oB
	}
	m.StepsLeft = b - 1
	Fn10874(m, yf, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
os:
	x4 = 1073741824
	if uint32(x4) <= uint32(at) {
		goto oC
	}
	x5 = at
oD:
	la = x5 << 2
	d6 = la + 8
	if uint32(la) <= uint32(d6) {
		goto ow
	}
	goto ot
oC:
	x5 = x4
	goto oD
ou:
	Q8 = *(*int32)(unsafe.Add(a, uint32(i)+160))
	x6 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = Q8 + x6
	m.StepsLeft = b - 1
	Fn1069(m, i, 129, 0)
	a = m.M
	b = m.StepsLeft
	Q9 = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = Q9 - x6
	goto ov
aZ:
	if br != 0 {
		goto oE
	}
	m.StepsLeft = b - 1
	Fn6684(m, i)
	a = m.M
	b = m.StepsLeft
	cN = cL
	goto aY
ox:
	m.StepsLeft = b - 1
	Rb = Fn3407(m, bq, d6, cL, 0)
	a = m.M
	b = m.StepsLeft
	br = Rb
	goto aZ
oy:
	m.StepsLeft = b - 1
	Rc = Fn3408(m, bq, d6, cL, 0)
	a = m.M
	b = m.StepsLeft
	br = Rc
	goto aZ
cs:
	br = yl
	goto aZ
oz:
	m.StepsLeft = b - 1
	x9 = Fn3410(m, bq, d7, x7, cL)
	a = m.M
	b = m.StepsLeft
	if x9 == 0 {
		yl = cL
		goto cs
	}
	d8 = x9
	goto oA
ct:
	yl = d8
	goto cs
oB:
	Re = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ya+yf<<2)+84)), base.Ui32(int32(1)<<(uint(lb)%32))))
	yg = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Rf = 48
	Rg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yg)+48))))
	Rh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(yg)+48)), base.Ui32(d7)))
	lc = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	Ri = *(*int32)(unsafe.Add(a, uint32(lc)+136))
	if Ri != 0 {
		goto cu
	}
	bb = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	yh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)+48))))
	Rj = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	yi = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	if yi == -1 {
		goto oF
	}
	ld = yi
oG:
	if uint32(ld) <= uint32(yh) {
		goto oH
	}
	yj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)+72))))
	Rk = *(*int32)(unsafe.Add(a, uint32(bb)+84))
	yk = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if yk == -1 {
		goto oI
	}
	le = yk
oJ:
	if uint32(yj) < uint32(le) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn3485(m, lc, bb, 29, yj, le)
	a = m.M
	b = m.StepsLeft
cu:
	goto ct
oF:
	ld = Rj
	goto oG
oH:
	m.StepsLeft = b - 1
	Fn3485(m, lc, bb, 5, yh, ld)
	a = m.M
	b = m.StepsLeft
	goto ct
oI:
	le = Rk
	goto oJ
oE:
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(br))) = at
	ym = at & 7
	yn = 8
	yo = br + yn
	if uint32(yn) <= uint32(at) {
		goto oK
	}
	yt = yo
oL:
	lf = yt
	yu = ym
oM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(lf))) = 6
	yv = yu - 1
	if yv != 0 {
		lf = lf + 4
		yu = yv
		goto oM
	}
oN:
	cN = br
	goto aY
oK:
	yp = at & 1073741816
	cM = yo
oO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = 25769803782
	*(*int64)(unsafe.Add(a, uint32(cM))) = f9
	*(*int64)(unsafe.Add(a, uint32(cM+24))) = f9
	*(*int64)(unsafe.Add(a, uint32(cM+16))) = f9
	yq = 8
	*(*int64)(unsafe.Add(a, uint32(cM+yq))) = f9
	yr = cM + 32
	ys = yp - yq
	if ys != 0 {
		yp = ys
		cM = yr
		goto oO
	}
	if ym == 0 {
		goto oN
	}
	yt = yr
	goto oL
oj:
	*(*int64)(unsafe.Add(a, uint32(lg))) = 0
	cN = lg
	goto aY
ol:
	yz = t + 48
	Rm = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if uint32(Rm) < 6 {
		goto ay
	}
	yA = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+32))
	Rn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yA)+8))))
	if Rn == 0 {
		goto ay
	}
	lh = *(*int32)(unsafe.Add(a, uint32(yA)+4))
	Ro = *(*int32)(unsafe.Add(a, uint32(lh)))
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+48))
	m.StepsLeft = b - 1
	m.T0[Rp].(func(*base.Module, int32, int32, int32, int32))(m, D+24, lh, yz, 8505847)
	a = m.M
	b = m.StepsLeft
	li = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if li == 0 {
		goto ay
	}
	yB = *(*int32)(unsafe.Add(a, uint32(li)))
	if yB == 0 {
		goto ay
	}
	yC = li + 8
	if yC != 0 {
		goto oP
	}
	yD = 4
oQ:
	lj = yD
	yE = yB
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, lh, lj)
	a = m.M
	b = m.StepsLeft
	yF = yE - 1
	if yF != 0 {
		lj = lj + 4
		yE = yF
		goto oR
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(yz))) = cN
	Rq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Rr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(Rq))) = Rr
	cO = t
	goto cr
oP:
	yD = yC
	goto oQ
cv:
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+2)))
	if RA&32 != 0 {
		goto oS
	}
	yU = ln
oT:
	RD = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int64)(unsafe.Add(a, uint32(RD+32))) = base.I64_extend_i32_u(yU)
	RE = *(*int32)(unsafe.Add(a, uint32(d)+164))
	RF = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(RE))) = RF
	RG = *(*int32)(unsafe.Add(a, uint32(d)+176))
	RH = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(RG))) = RH
	goto aX
oU:
	Rz = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ln = Rz
	goto cv
n1:
	if at == 0 {
		ln = cO
		goto cv
	}
	yH = *(*int32)(unsafe.Add(a, uint32(o)+92))
	lk = *(*int32)(unsafe.Add(a, uint32(k1)))
	if uint32(yH) < uint32(lk) {
		goto be
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(xG)))
	Rs = base.B2i32(f2 == -1)
	yI = yH - lk
	if base.B2i32(Rs == 0)&base.B2i32(uint32(yI) < uint32(f2)) != 0 {
		goto be
	}
	if f2 == -1 {
		goto oV
	}
	yJ = f2
oW:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = yJ
	yK = 4
	yL = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if yL != 0 {
		goto oX
	}
	ll = yK
oY:
	if ll != 0 {
		goto oZ
	}
	yM = 4
o0:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = yM
	lm = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	if lm != 0 {
		goto o1
	}
	yP = yK
	yQ = 0
o2:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = yP
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = yQ
	TM = *(*int64)(unsafe.Add(a, uint32(d)+156))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(d)+148))
	*(*int64)(unsafe.Add(a, uint32(d))) = TN
	m.StepsLeft = b - 1
	Ru = Fn3076(m, i, as, o, w, d+8, d)
	a = m.M
	b = m.StepsLeft
	if Ru != 0 {
		goto oU
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(d)+168))
	Rw = *(*int32)(unsafe.Add(a, uint32(d)+164))
	yR = Rv
	yS = Rw
	goto n2
oV:
	yJ = yI
	goto oW
oX:
	ll = yL + lk<<2
	goto oY
oZ:
	yM = ll
	goto o0
o1:
	yN = lm + 8
	if yN != 0 {
		goto o3
	}
	yO = 4
o4:
	Rt = *(*int32)(unsafe.Add(a, uint32(lm)))
	yP = yO
	yQ = Rt
	goto o2
o3:
	yO = yN
	goto o4
oS:
	RB = *(*int32)(unsafe.Add(a, uint32(ln)+48))
	lo = *(*int32)(unsafe.Add(a, uint32(d5)+28))
	yT = 2
	*(*int32)(unsafe.Add(a, uint32(RB)+4)) = int32(uint32(lo)>>31) | int32(uint32(lo)>>29)&yT | lo<<(uint(yT)%32)
	RC = *(*int32)(unsafe.Add(a, uint32(d)+172))
	yU = RC
	goto oT
dA:
	lr = ea*20 + 18
	ls = ea << 2
	f4 = ea
o5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RQ = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if uint32(RQ) <= uint32(f4) {
		goto g
	}
	RR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if RR == 0 {
		goto o6
	}
o7:
	RT = *(*int32)(unsafe.Add(a, uint32(E)+80))
	f5 = RT + lr
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if RU&1 == 0 {
		goto az
	}
	RV = *(*int32)(unsafe.Add(a, uint32(T)+16))
	RW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if RW == 1 {
		goto o8
	}
	y9 = RV + ls
o9:
	N = *(*int32)(unsafe.Add(a, uint32(y9)))
	lt = *(*int32)(unsafe.Add(a, uint32(N+32)))
	RX = *(*int32)(unsafe.Add(a, uint32(lt)+52))
	if RX != 0 {
		goto az
	}
	RY = *(*int32)(unsafe.Add(a, uint32(T)+28))
	RZ = *(*int32)(unsafe.Add(a, uint32(f5-6)))
	R0 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if R0 == 1 {
		goto pa
	}
	za = RY + RZ&268435455<<2
pb:
	R1 = *(*int32)(unsafe.Add(a, uint32(za)))
	cQ = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	if cQ&3 != 1 {
		goto ab
	}
	lu = cQ & -4
	if lu == 0 {
		goto ab
	}
	eb = cQ & -1048576
	R2 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if R2 == 0 {
		goto pc
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(lu-8)))
	zb = R3 & -4
pd:
	R4 = *(*int32)(unsafe.Add(a, uint32(zb)))
	R5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R4)+8))))
	if R5 == 0 {
		goto ab
	}
	R6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eb+int32(uint32(cQ)>>6)&16380-192)))))
	if int32(uint32(R6)>>(uint(int32(uint32(cQ)>>3))%32))&1 != 0 {
		goto ab
	}
	zc = *(*int32)(unsafe.Add(a, uint32(eb)+32))
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(zc)+16)))
	if R7 == 1 {
		goto pe
	}
pf:
	Sc = *(*int32)(unsafe.Add(a, uint32(zc)+4))
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&-4096)+4)))
	Se = *(*int32)(unsafe.Add(a, uint32(Sd<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Sc, lu, Se)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(lt)+4)) = R1 | 2
	z3 = *(*int64)(unsafe.Add(a, uint32(N+40)))
	if base.B2i32(z3&-4294967296 != -523986010112)&base.B2i32(z3&4294967295 != 0) != 0 {
		goto az
	}
	zd = 0
	ze = f5 - 2
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(ze))))
	if lv&6144 == zd {
		av = zd
		goto ac
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f5-10)))
	if bs&-268435456 == 268435456 {
		goto pg
	}
	lw = bs & -268238848
	if lw != 537001984 {
		goto ph
	}
	So = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	Sp = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[11])))
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp+bs&65535<<2)))
	av = Sq
ac:
	if lv&2048 != 0 {
		goto pi
	}
	zm = lv
pj:
	if zm&4096 == 0 {
		goto az
	}
	if av != 0 {
		goto pk
	}
	z6 = -523986010112
pl:
	*(*int64)(unsafe.Add(a, uint32(au)+176)) = z6
	ee = 3
	zn = N + 40
	z7 = *(*int64)(unsafe.Add(a, uint32(zn)))
	if uint64(z7) < 18446743571198377984 {
		goto ad
	}
	ef = base.I32_wrap_i64(z7)
	f7 = ef & -1048576
	SN = *(*int32)(unsafe.Add(a, uint32(f7)))
	if SN != 0 {
		goto ad
	}
	lB = *(*int32)(unsafe.Add(a, uint32(f7)+32))
	SO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lB)+8))))
	if SO == 0 {
		goto ad
	}
	SP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f7+int32(uint32(ef)>>6)&16380-192)))))
	if int32(uint32(SP)>>(uint(int32(uint32(ef)>>3))%32))&1 != 0 {
		goto ad
	}
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(lB)+16)))
	if SQ == 1 {
		goto pm
	}
pn:
	SV = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(ef&-4096)+4)))
	SX = *(*int32)(unsafe.Add(a, uint32(SW<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, SV, ef, SX)
	a = m.M
	b = m.StepsLeft
ad:
	lU = *(*int64)(unsafe.Add(a, uint32(au+176)))
	*(*int64)(unsafe.Add(a, uint32(zn))) = lU
	if uint64(lU) < 18446743571198377984 {
		goto L
	}
	B = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(lU)&-1048576)))
	if B == 0 {
		goto L
	}
	zo = *(*int32)(unsafe.Add(a, uint32(B)+188))
	if zo != N {
		goto a0
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)+192))
	if uint32(ee) < uint32(cS) {
		goto po
	}
	SZ = *(*int32)(unsafe.Add(a, uint32(B)+196))
	zq = SZ + cS
	if uint32(zq) < uint32(ee) {
		goto a0
	}
	lC = 4
	lD = zq
pp:
	if uint32(ee) < uint32(cS) {
		goto pq
	}
	lE = cS
pr:
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = lE
	if uint32(lC) < uint32(lD) {
		goto ps
	}
	zr = lC
pt:
	*(*int32)(unsafe.Add(a, uint32(B)+196)) = zr - lE
pu:
	zs = N + 16
	TP = *(*int64)(unsafe.Add(a, uint32(zs)))
	*(*int64)(unsafe.Add(a, uint32(zs))) = TP&4294963199 | -541165875200
az:
	zt = f4 + 1
	if lq != zt {
		lr = lr + 20
		ls = ls + 4
		f4 = zt
		goto o5
	}
	goto dB
o6:
	RS = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if uint32(RS) <= uint32(f4) {
		goto g
	}
	goto o7
o8:
	y9 = T + 12
	goto o9
pa:
	za = T + 24
	goto pb
pc:
	zb = eb + 32
	goto pd
pe:
	R8 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+68))
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa+172)))
	if R9 != Sb {
		goto ab
	}
	goto pf
pg:
	zf = bs & 268435455
	Sf = *(*int32)(unsafe.Add(a, uint32(lp)+12))
	if uint32(Sf) <= uint32(zf) {
		goto aH
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(y6)))
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg+zf<<2)))
	av = Sh
	goto ac
pv:
	Sr = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	Ss = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[11])))
	St = *(*int32)(unsafe.Add(a, uint32(Ss+bs&255<<2)+uint32(_consts[17])))
	av = St
	goto ac
ph:
	if lw == 536936448 {
		Sl = *(*int32)(unsafe.Add(a, uint32(cP)+112))
		Sm = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[11])))
		Sn = *(*int32)(unsafe.Add(a, uint32(Sm+bs&255<<2)+uint32(_consts[18])))
		av = Sn
		goto ac
	}
	if lw != 536870912 {
		goto pv
	}
	Si = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[12])))
	Sk = *(*int32)(unsafe.Add(a, uint32(Sj+bs&65535<<2)))
	av = Sk
	goto ac
pi:
	if av != 0 {
		goto pw
	}
	z4 = -523986010112
px:
	*(*int64)(unsafe.Add(a, uint32(au)+176)) = z4
	ec = 3
	zg = N + 40
	z5 = *(*int64)(unsafe.Add(a, uint32(zg)))
	if uint64(z5) < 18446743571198377984 {
		goto ae
	}
	ed = base.I32_wrap_i64(z5)
	f6 = ed & -1048576
	Su = *(*int32)(unsafe.Add(a, uint32(f6)))
	if Su != 0 {
		goto ae
	}
	lx = *(*int32)(unsafe.Add(a, uint32(f6)+32))
	Sv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lx)+8))))
	if Sv == 0 {
		goto ae
	}
	Sw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f6+int32(uint32(ed)>>6)&16380-192)))))
	if int32(uint32(Sw)>>(uint(int32(uint32(ed)>>3))%32))&1 != 0 {
		goto ae
	}
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+16)))
	if Sx == 1 {
		goto py
	}
pz:
	SC = *(*int32)(unsafe.Add(a, uint32(lx)+4))
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(ed&-4096)+4)))
	SE = *(*int32)(unsafe.Add(a, uint32(SD<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, SC, ed, SE)
	a = m.M
	b = m.StepsLeft
ae:
	lT = *(*int64)(unsafe.Add(a, uint32(au+176)))
	*(*int64)(unsafe.Add(a, uint32(zg))) = lT
	if uint64(lT) < 18446743571198377984 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(lT)&-1048576)))
	if A == 0 {
		goto M
	}
	zh = *(*int32)(unsafe.Add(a, uint32(A)+188))
	if zh != N {
		goto a1
	}
	cR = *(*int32)(unsafe.Add(a, uint32(A)+192))
	if uint32(ec) < uint32(cR) {
		goto pA
	}
	SG = *(*int32)(unsafe.Add(a, uint32(A)+196))
	zj = SG + cR
	if uint32(zj) < uint32(ec) {
		goto a1
	}
	ly = 4
	lz = zj
pB:
	if uint32(ec) < uint32(cR) {
		goto pC
	}
	lA = cR
pD:
	*(*int32)(unsafe.Add(a, uint32(A)+192)) = lA
	if uint32(ly) < uint32(lz) {
		goto pE
	}
	zk = ly
pF:
	*(*int32)(unsafe.Add(a, uint32(A)+196)) = zk - lA
pG:
	zl = N + 16
	TO = *(*int64)(unsafe.Add(a, uint32(zl)))
	*(*int64)(unsafe.Add(a, uint32(zl))) = TO&4294965247 | -541165877248
	SM = int32(*(*uint16)(unsafe.Add(a, uint32(ze))))
	zm = SM
	goto pj
pw:
	z4 = base.I64_extend_i32_u(av) | -489626271744
	goto px
py:
	Sy = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	Sz = *(*int32)(unsafe.Add(a, uint32(Sy)+68))
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA+172)))
	if Sz != SB {
		goto ae
	}
	goto pz
pH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto pG
a1:
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if SH != 1 {
		goto M
	}
	SI = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if SI != 0 {
		goto M
	}
	if zh != 0 {
		goto pI
	}
pJ:
	*(*int32)(unsafe.Add(a, uint32(A)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(A)+192)) = ec
	*(*int32)(unsafe.Add(a, uint32(A)+188)) = N
	SK = *(*int32)(unsafe.Add(a, uint32(A)+172))
	SL = *(*int32)(unsafe.Add(a, uint32(A)+184))
	if uint32(SK) < uint32(SL) {
		goto M
	}
	m.StepsLeft = b - 1
	Fn3388(m, A, 21)
	a = m.M
	b = m.StepsLeft
	goto M
pA:
	zi = 4
	if uint32(zi) < uint32(cR) {
		goto a1
	}
	SF = *(*int32)(unsafe.Add(a, uint32(A)+196))
	ly = zi
	lz = SF + cR
	goto pB
pC:
	lA = ec
	goto pD
pE:
	zk = lz
	goto pF
pI:
	m.StepsLeft = b - 1
	SJ = Fn1126(m, A+160, A+188)
	a = m.M
	b = m.StepsLeft
	if SJ == 0 {
		goto pH
	}
	goto pJ
pk:
	z6 = base.I64_extend_i32_u(av) | -489626271744
	goto pl
pm:
	SR = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+68))
	ST = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(ST+172)))
	if SS != SU {
		goto ad
	}
	goto pn
pK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto pu
a0:
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if S0 != 1 {
		goto L
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if S1 != 0 {
		goto L
	}
	if zo != 0 {
		goto pL
	}
pM:
	*(*int32)(unsafe.Add(a, uint32(B)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = ee
	*(*int32)(unsafe.Add(a, uint32(B)+188)) = N
	S3 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	S4 = *(*int32)(unsafe.Add(a, uint32(B)+184))
	if uint32(S3) < uint32(S4) {
		goto L
	}
	m.StepsLeft = b - 1
	Fn3388(m, B, 21)
	a = m.M
	b = m.StepsLeft
	goto L
po:
	zp = 4
	if uint32(zp) < uint32(cS) {
		goto a0
	}
	SY = *(*int32)(unsafe.Add(a, uint32(B)+196))
	lC = zp
	lD = SY + cS
	goto pp
pq:
	lE = ee
	goto pr
ps:
	zr = lD
	goto pt
pL:
	m.StepsLeft = b - 1
	S2 = Fn1126(m, B+160, B+188)
	a = m.M
	b = m.StepsLeft
	if S2 == 0 {
		goto pK
	}
	goto pM
dC:
	S5 = *(*int32)(unsafe.Add(a, uint32(E)+80))
	S6 = int32(*(*uint16)(unsafe.Add(a, uint32(S5)+16)))
	zu = S6
	goto dD
dE:
	cT = zv
pN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S7 = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if uint32(S7) <= uint32(cT) {
		goto g
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if S8 == 0 {
		goto pO
	}
pP:
	Ta = *(*int32)(unsafe.Add(a, uint32(E)+80))
	Tb = int32(*(*uint8)(unsafe.Add(a, uint32(Ta+cT*20)+16)))
	if Tb&32 == 0 {
		goto af
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(T)+16))
	Td = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if Td == 1 {
		goto pQ
	}
	zw = Tc + cT<<2
pR:
	Te = *(*int32)(unsafe.Add(a, uint32(zw)))
	f8 = *(*int32)(unsafe.Add(a, uint32(Te+32)))
	if f8 == 0 {
		goto af
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(f8)+52))
	if Tf != 0 {
		goto af
	}
	lG = *(*int32)(unsafe.Add(a, uint32(f8)+48))
	if lG == 0 {
		goto af
	}
	zx = *(*int32)(unsafe.Add(a, uint32(lG)))
	if zx == 0 {
		goto af
	}
	zy = lG + 8
	if zy != 0 {
		goto pS
	}
	lH = 4
pT:
	if lH != 0 {
		goto pU
	}
	zz = 4
pV:
	lI = zz
	zA = zx
pW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	zB = 7
	zC = lJ & zB
	if zC == zB {
		goto pX
	}
	zD = zC
pY:
	if zD != 0 {
		goto a2
	}
	zE = lJ & -8
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(zE+16))))
	if Ti&32 == 0 {
		goto a2
	}
	zF = *(*int32)(unsafe.Add(a, uint32(zE+32)))
	if zF == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(zF)+4)) = f8 | 1
a2:
	zG = zA - 1
	if zG != 0 {
		lI = lI + 4
		zA = zG
		goto pW
	}
af:
	zH = cT + 1
	if zH != lF {
		cT = zH
		goto pN
	}
	goto dF
pO:
	S9 = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if uint32(S9) <= uint32(cT) {
		goto g
	}
	goto pP
pQ:
	zw = T + 12
	goto pR
pS:
	lH = zy
	goto pT
pU:
	zz = lH
	goto pV
pX:
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(lJ&-4096)+4)))
	Th = *(*int32)(unsafe.Add(a, uint32(Tg<<2)+uint32(_consts[7])))
	zD = Th
	goto pY
dG:
	Tp = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.StepsLeft = b - 1
	Fn3111(m, p+16, zI, Tp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+120)) = 0
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn1062(m, zJ)
	a = m.M
	b = m.StepsLeft
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn1062(m, zK)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	lL = lK
pZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Tr = Fn3110(m, lL)
	a = m.M
	b = m.StepsLeft
	zM = 52
	if uint32(Tr+zM) < uint32(lK+zL*52) {
		lL = lL + zM
		goto pZ
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(cU)+60))
	lM = Ts
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1062(m, lM)
	a = m.M
	b = m.StepsLeft
	goto dP
dQ:
	m.StepsLeft = b - 1
	Tu = Fn3110(m, p+20)
	a = m.M
	b = m.StepsLeft
	goto dR
cF:
	Tv = *(*int32)(unsafe.Add(a, uint32(L)+108))
	m.StepsLeft = b - 1
	Fn3111(m, L, zO, Tv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+104)) = 0
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn1062(m, zP)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1062(m, zQ)
	a = m.M
	b = m.StepsLeft
	goto cK
cL:
	lO = lN
p0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Tx = Fn3110(m, lO)
	a = m.M
	b = m.StepsLeft
	zS = 52
	if uint32(Tx+zS) < uint32(lN+zR*52) {
		lO = lO + zS
		goto p0
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(L)+60))
	lP = Ty
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1062(m, lP)
	a = m.M
	b = m.StepsLeft
	goto cO
cP:
	m.StepsLeft = b - 1
	TA = Fn3110(m, L+4)
	a = m.M
	b = m.StepsLeft
	goto cQ
}
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fa, Kc, Kd, hJ, g, k6, Ke, oM, ah, k7, oN, k8, Kf, fb, at, oO int32
	var oP, hK, Kg, fc, Kh, k9, bG, cu, a9, fd, oQ, Ki, d, db, ai, oR int32
	var Kj, Kk, la, oS, oT, fe, lb, lc, ld, dc, dd, le, de, hL, bH, bI int32
	var aa, oU, lf, Kl, Km, Kn, oV, ba, oW, df, oX, Ko, oY, oZ, o0, ff int32
	var o1, o2, cv, o3, dg, aj, Kp, o4, dh, Kq, Kr, lg, o5, Ks, bJ, o6 int32
	var o7, o8, o9, pa, bb, pb, n, t, pc, pd, pe, pf, bK, pg, Kt, bc int32
	var ph, pi, hM, Ku, bd, pj, hN, hO, pk, Kv, hP, Kw, Kx, au, pl, hQ int32
	var pm, pn, po, pp, pq, pr, h, lh, ps, pt, pu, li, pv, lj, lk, ll int32
	var pw, px, py, pz, pA, pB, lm, pC, ln, pD, pE, Ky, bL, pF, Kz, pG int32
	var hR, pH, KA, cw, di, pI, pJ, KB, KC, pK, KD, KE, KF, pL, KG, KH int32
	var KI, av, pM, D, pN, pO, E, KJ, pP, pQ, KK, KL, pR, KM, KN, KO int32
	var KP, cx, fg, KQ, pS, KR, pT, pU, fh, pV, pW, fi, KS, pX, lo, pY int32
	var pZ, p0, p1, KT, p2, lp, p3, p4, lq, KU, KV, p5, bM, p6, p7, cy int32
	var fj, KW, p8, KX, p9, qa, fk, qb, qc, fl, KY, qd, lr, qe, qf, qg int32
	var qh, KZ, qi, ls, qj, qk, lt, K0, K1, ql, bN, qm, K2, be, ab, K3 int32
	var qn, qo, K4, K5, qp, K6, K7, K8, K9, cz, fm, La, qq, Lb, qr, qs int32
	var fn, qt, qu, fo, Lc, qv, lu, qw, qx, qy, qz, Ld, qA, lv, qB, qC int32
	var lw, Le, Lf, qD, bO, qE, qF, cA, fp, Lg, qG, Lh, qH, qI, fq, qJ int32
	var qK, fr, Li, qL, lx, qM, qN, qO, qP, Lj, qQ, ly, qR, qS, lz, Lk int32
	var Ll, qT, bP, qU, Lm, qV, dj, bf, Ln, qW, qX, Lo, Lp, qY, Lq, Lr int32
	var Ls, Lt, cB, fs, Lu, qZ, Lv, q0, q1, ft, q2, q3, fu, Lw, q4, lA int32
	var q5, q6, q7, q8, Lx, q9, lB, ra, rb, lC, Ly, Lz, rc, bQ, rd, re int32
	var cC, fv, LA, rf, LB, rg, rh, fw, ri, rj, fx, LC, rk, lD, rl, rm int32
	var rn, ro, LD, rp, lE, rq, rr, lF, LE, LF, rs, bR, rt, LG, ru, dk int32
	var ak, dl, rv, rw, rx, LH, LI, LJ, ry, LK, LL, lG, lH, o, dm, rz int32
	var rA, rB, LM, LN, LO, rC, LP, LQ, lI, lJ, u, rD, rE, al, rF, LR int32
	var LS, rG, rH, LT, rI, LU, lK, rJ, rK, rL, rM, fy, rN, rO, LV, LW int32
	var rP, rQ, LX, rR, LY, lL, rS, rT, rU, rV, fz, rW, rX, rY, rZ, hS int32
	var hT, r0, r1, r2, r3, ac, ad, ae, af, r4, I, J, r5, aw, r6, ax int32
	var hU, lM, lN, cD, lO, K, lP, LZ, r7, r8, r9, sa, L0, sb, L4, fA int32
	var lQ, ay, dn, fB, hV, hW, sc, lR, do, sd, se, sf, sg, sh, si, sj int32
	var hX, sk, hY, L6, L8, hZ, sl, fC, sm, dp, Ma, sn, so, sp, sq, Mb int32
	var sr, Mc, fD, lS, az, dq, fE, h0, h1, ss, lT, dr, st, su, sv, sw int32
	var sx, sy, sz, h2, sA, h3, Md, Me, h4, sB, fF, sC, sD, Mf, cE, Mg int32
	var Mh, aA, sE, sF, sG, sH, sI, v, sJ, Mi, sK, sL, Mj, Mk, sM, Ml int32
	var Mm, Mn, Mo, fG, Mp, sN, Mq, sO, sP, fH, sQ, sR, fI, Mr, sS, lU int32
	var sT, sU, sV, sW, Ms, sX, lV, sY, sZ, lW, Mt, Mu, s0, bS, s1, s2 int32
	var fJ, Mv, s3, Mw, s4, s5, fK, s6, s7, fL, Mx, s8, lX, s9, ta, tb int32
	var tc, My, td, lY, te, tf, lZ, Mz, MA, tg, bT, th, MB, bg, ds, h5 int32
	var MC, ti, tj, MD, ME, tk, MF, MG, MH, MI, fM, MJ, tl, MK, tm, tn int32
	var fN, to, tp, fO, ML, tq, l5, tr, ts, tt, tu, MM, tv, l6, tw, tx int32
	var l7, MN, MO, ty, bU, tz, tA, fP, MP, tB, MQ, tC, tD, fQ, tE, tF int32
	var fR, MR, tG, l8, tH, tI, tJ, tK, MS, tL, l9, tM, tN, ma, MT, MU int32
	var tO, bV, tP, MV, cF, tQ, tR, tS, tT, fS, fT, fU, MW, h6, h7, tU int32
	var bW, bX, tV, tW, dt, tX, du, MX, tY, tZ, t0, t1, MY, t2, t3, bh int32
	var MZ, fV, mb, aB, dv, fW, h8, h9, t4, mc, dw, t5, t6, t7, t8, t9 int32
	var ua, ub, ia, uc, ib, M0, M1, md, ud, ue, M2, dx, uf, dy, M3, ug int32
	var uh, ui, M4, uj, uk, ul, bi, M5, fX, me, aC, dz, fY, ic, id, um int32
	var mf, dA, un, uo, up, uq, ur, us, ut, ie, uu, ig, M6, M7, uv, uw int32
	var ux, mg, M8, uy, dB, uz, dC, M9, uA, uB, uC, Na, uD, uE, uF, bj int32
	var Nb, fZ, mh, aD, dD, f0, ih, ii, uG, mi, dE, uH, uI, uJ, uK, uL int32
	var uM, uN, ij, uO, ik, Nc, Nd, uP, uQ, uR, dF, uS, dG, Ne, uT, uU int32
	var uV, uW, Nf, uX, uY, bk, Ng, f1, mj, aE, dH, f2, il, im, uZ, mk int32
	var dI, u0, u1, u2, u3, u4, u5, u6, in, u7, io, Nh, Ni, ml, u8, u9 int32
	var va, Nj, L, vb, vc, vd, dJ, Nk, ve, vf, vg, vh, Nl, vi, bl, Nm int32
	var f3, mm, aF, dK, f4, ip, iq, vj, mn, dL, vk, vl, vm, vn, vo, vp int32
	var vq, ir, vr, is, Nn, No, mo, vs, vt, Np, vu, dM, Nq, vv, vw, vx int32
	var vy, Nr, vz, bm, Ns, f5, mp, aG, dN, f6, it, iu, vA, mq, dO, vB int32
	var vC, vD, vE, vF, vG, vH, iv, vI, iw, Nt, Nu, vJ, vK, vL, mr, Nv int32
	var vM, vN, dP, Nw, vO, vP, vQ, vR, Nx, vS, bn, Ny, f7, ms, aH, dQ int32
	var f8, ix, iy, vT, mt, dR, vU, vV, vW, vX, vY, vZ, v0, iz, v1, iA int32
	var Nz, NA, v2, v3, v4, v5, dS, NB, v6, v7, v8, v9, NC, wa, bo, ND int32
	var f9, mu, aI, dT, ga, iB, iC, wb, mv, dU, wc, wd, we, wf, wg, wh int32
	var wi, iD, wj, iE, NE, NF, mw, wk, wl, wm, NG, T, mx, wn, iF, wo int32
	var iG, bY, NH, iH, NI, gb, NJ, iI, NK, iJ, NL, gc, NM, iK, wp, cG int32
	var NN, wq, wr, ws, iL, dV, NO, wt, wu, wv, my, aJ, ww, wx, NP, wy int32
	var NQ, NR, mz, NS, iM, NT, wz, NU, wA, NV, wB, wC, cH, cI, bZ, gd int32
	var ge, dW, NW, wD, iN, wE, NX, wF, mA, iO, dX, NY, wG, mB, wH, NZ int32
	var wI, dY, wJ, cJ, wK, wL, N0, mC, wM, iP, dZ, wN, N1, mD, wO, mE int32
	var wP, iQ, mF, N2, i, N3, wQ, N4, mG, wR, wS, wT, wU, am, wV, N5 int32
	var wW, wX, N6, wY, N7, wZ, mH, w0, w1, w2, cK, cL, w3, N8, iR, N9 int32
	var iS, Oa, w4, d0, Ob, iT, iU, Oc, iV, Od, w5, d1, cM, w6, Oe, w7 int32
	var w8, w9, d2, Of, xa, xb, xc, xd, iW, iX, cN, xe, Og, xf, xg, xh int32
	var xi, d3, Oh, xj, xk, xl, xm, iY, iZ, Oi, xn, xo, Oj, xp, xq, xr int32
	var mI, Ok, i0, Ol, i1, Om, xs, d4, On, i2, i3, Oo, i4, Op, xt, d5 int32
	var xu, mJ, cO, Oq, xv, xw, xx, xy, xz, d6, mK, d7, xA, Or, xB, xC int32
	var xD, xE, mL, d8, xF, xG, xH, cP, Os, xI, xJ, xK, xL, F, d9, Ot int32
	var xM, xN, xO, xP, U, i5, Ou, Ov, Ow, Ox, i6, Oy, Oz, OA, OB, OC int32
	var OD, xQ, OE, an, xR, OF, OG, xS, xT, OH, xU, OI, mM, xV, xW, xX int32
	var xY, gf, xZ, x0, OJ, OK, x1, x2, OL, x3, OM, mN, x4, x5, x6, x7 int32
	var gg, x8, x9, ya, yb, gh, i7, i8, yc, yd, B, ON, OO, OP, OQ, OR int32
	var OS, OT, OU, OV, OW, OX, ye, OY, i9, e, yf, yg, yh, yi, yj, yk int32
	var mO, ja, jb, jc, yl, jd, OZ, O0, O1, O2, gi, gj, ym, O3, O4, mP int32
	var aK, aL, O5, mQ, b0, bp, je, O6, c, jf, gk, jg, O7, O8, yn, ea int32
	var mR, mS, O9, cQ, mT, cR, eb, b1, b2, b3, bq, br, ag, yo, mU, Pa int32
	var Pb, Pc, yp, bs, yq, bt, N, aM, bu, Pd, Pe, Pf, Pg, gl, Ph, yr int32
	var Pi, ys, yt, gm, yu, yv, gn, Pj, yw, mV, yx, yy, yz, yA, Pk, yB int32
	var mW, yC, yD, mX, Pl, Pm, yE, b4, yF, Pn, ec, Po, Pp, Pq, Pr, gp int32
	var Ps, yG, Pt, yH, yI, gq, yJ, yK, gr, Pu, yL, mY, yM, yN, yO, yP int32
	var Pv, yQ, mZ, yR, yS, m0, Pw, Px, yT, b5, yU, Py, ed, yV, yW, yX int32
	var Pz, PA, PB, r, yY, yZ, PC, PD, PE, w, y0, y1, ao, y2, PF, PG int32
	var y3, y4, PH, y5, PI, m1, y6, y7, y8, y9, gs, za, zb, PJ, PK, zc int32
	var zd, PL, ze, PM, m2, zf, zg, zh, zi, gt, zj, zk, zl, zm, m3, jh int32
	var zn, zo, zp, m4, zq, m5, zr, zs, zt, zu, zv, zw, ji, zx, m6, zy int32
	var zz, zA, jj, b6, PN, zB, zC, ee, PO, PP, m7, zD, PQ, b7, zE, zF int32
	var zG, zH, zI, zJ, bv, zK, p, x, zL, zM, zN, zO, gu, PR, PS, PT int32
	var PU, zP, gv, zQ, zR, PV, zS, zT, PW, zU, PX, zV, PY, PZ, P0, P1 int32
	var zW, zX, P2, P3, aN, aO, zY, zZ, z0, z1, m8, P4, gw, z2, P5, P6 int32
	var P7, P8, z3, gx, z4, m9, P9, z5, Qa, z6, Qb, z7, Qc, Qd, Qe, Qf int32
	var z8, z9, Qg, Qh, jk, aP, Aa, jl, Ab, aQ, ef, Qi, Ac, Ad, Ae, Af int32
	var Qj, Ag, Qk, gy, na, aR, eg, gz, jm, jn, Ah, nb, eh, Ai, Aj, Ak int32
	var Al, Am, An, Ao, jo, Ap, jp, Ql, Qm, Aq, jq, gA, Ar, nc, nd, Qn int32
	var gB, As, Qo, Qp, Qq, Qr, At, gC, Au, ne, Qs, Av, Qt, Aw, Qu, Ax int32
	var Qv, Qw, Qx, Qy, Ay, Az, Qz, QA, jr, ap, AA, gD, AB, aS, ei, QB int32
	var AC, AD, AE, AF, QC, AG, QD, gE, nf, aT, ej, gF, js, jt, AH, ng int32
	var ek, AI, AJ, AK, AL, AM, AN, AO, ju, AP, jv, QE, QF, jw, AQ, gG int32
	var AR, AS, AT, AU, AV, AW, j, jx, gH, AX, AY, AZ, nh, A0, ni, nj int32
	var nk, A1, A2, A3, A4, A5, A6, nl, A7, nm, A8, A9, QG, b8, Ba, QH int32
	var Bb, jy, Bc, QI, cS, el, Bd, Be, QJ, QK, Bf, QL, QM, QN, Bg, QO int32
	var QP, QQ, aU, Bh, G, Bi, Bj, Bk, Bl, gI, QR, QS, QT, QU, cT, gJ int32
	var QV, Bm, QW, Bn, Bo, gK, Bp, Bq, gL, QX, Br, nn, Bs, Bt, Bu, Bv int32
	var QY, Bw, no, Bx, By, np, QZ, Q0, Bz, b9, BA, Q1, nq, Q2, Q3, Q4 int32
	var Q5, Q6, BB, ca, O, y, Q7, BC, BD, Q8, Q9, BE, Ra, Rb, Rc, Rd int32
	var cU, gM, Re, BF, Rf, BG, BH, gN, BI, BJ, gO, Rg, BK, nr, BL, BM int32
	var BN, BO, Rh, BP, ns, BQ, BR, nt, Ri, Rj, BS, cb, BT, BU, cV, gP int32
	var Rk, BV, Rl, BW, BX, gQ, BY, BZ, gR, Rm, B0, nu, B1, B2, B3, B4 int32
	var Rn, B5, nv, B6, B7, nw, Ro, Rp, B8, cc, B9, Rq, Ca, em, bw, Rr int32
	var Cb, Cc, Rs, Rt, Cd, Ru, Rv, Rw, Rx, cW, gS, Ry, Ce, Rz, Cf, Cg int32
	var gT, Ch, Ci, gU, RA, Cj, nx, Ck, Cl, Cm, Cn, RB, Co, ny, Cp, Cq int32
	var nz, RC, RD, Cr, cd, Cs, Ct, cX, gV, RE, Cu, RF, Cv, Cw, gW, Cx int32
	var Cy, gX, RG, Cz, nA, CA, CB, CC, CD, RH, CE, nB, CF, CG, nC, RI int32
	var RJ, CH, ce, CI, RK, CJ, aV, en, eo, CK, CL, CM, RL, RM, RN, CN int32
	var RO, RP, nD, nE, q, ep, CO, CP, CQ, RQ, RR, RS, CR, RT, RU, nF int32
	var nG, z, CS, CT, aq, CU, RV, RW, CV, CW, RX, CX, RY, nH, CY, CZ int32
	var C0, C1, gY, C2, C3, RZ, R0, C4, C5, R1, C6, R2, nI, C7, C8, C9 int32
	var Da, gZ, Db, Dc, Dd, De, cY, jz, nJ, Df, V, W, X, Dg, P, Q int32
	var Dh, aW, Di, aX, cf, s, cg, ch, ci, eq, R3, Dj, Dk, Dl, Dm, R4 int32
	var Dn, R5, g0, nK, aY, er, g1, jA, jB, Do, nL, es, Dp, Dq, Dr, Ds int32
	var Dt, Du, Dv, jC, Dw, jD, R6, R7, jE, Dx, g2, Dy, et, R8, Dz, DA int32
	var DB, DC, R9, DD, Sa, g3, nM, aZ, eu, g4, jF, jG, DE, nN, ev, DF int32
	var DG, DH, DI, DJ, DK, DL, jH, DM, jI, Sb, Sc, jJ, DN, g5, DO, DP int32
	var Sd, DQ, g6, DR, Se, Sf, Sg, Sh, DS, g7, DT, DU, Si, DV, DW, Sj int32
	var DX, Sk, DY, Sl, Sm, Sn, So, DZ, D0, Sp, Sq, cj, R, D1, cZ, D2 int32
	var D3, jK, D4, A, nO, Sr, D5, D6, Ss, St, D7, Su, Sv, Sw, Sx, g8 int32
	var Sy, D8, Sz, D9, Ea, g9, Eb, Ec, ha, SA, Ed, nP, Ee, Ef, Eg, Eh int32
	var SB, Ei, nQ, Ej, Ek, nR, SC, SD, El, ck, Em, En, hb, SE, Eo, SF int32
	var Ep, Eq, hc, Er, Es, hd, SG, Et, nS, Eu, Ev, Ew, Ex, SH, Ey, nT int32
	var Ez, EA, nU, SI, SJ, EB, cl, EC, SK, bx, ew, jL, jM, SL, ED, EE int32
	var SM, SN, EF, SO, SP, SQ, SR, he, SS, EG, ST, EH, EI, hf, EJ, EK int32
	var hg, SU, EL, nV, EM, EN, EO, EP, SV, EQ, nW, ER, ES, nX, SW, SX int32
	var ET, cm, EU, EV, hh, SY, EW, SZ, EX, EY, hi, EZ, E0, hj, S0, E1 int32
	var nY, E2, E3, E4, E5, S1, E6, nZ, E7, E8, n0, S2, S3, E9, cn, Fa int32
	var S4, c0, Fb, Fc, Fd, Fe, jN, jO, Ff, co, cp, Fg, Fh, Fi, ex, S5 int32
	var Fj, Fk, Fl, Fm, S6, Fn, by, S7, hk, n1, a0, ey, hl, jP, jQ, Fo int32
	var n2, ez, Fp, Fq, Fr, Fs, Ft, Fu, Fv, jR, Fw, jS, S8, S9, n3, Fx int32
	var Fy, Ta, Fz, eA, Tb, FA, FB, FC, Tc, FD, FE, bz, Td, hm, n4, a1 int32
	var eB, hn, jT, jU, FF, n5, eC, FG, FH, FI, FJ, FK, FL, FM, jV, FN int32
	var jW, Te, Tf, FO, FP, FQ, n6, Tg, FR, FS, eD, Th, FT, FU, FV, Ti int32
	var FW, FX, bA, Tj, ho, n7, a2, eE, hp, jX, jY, FY, n8, eF, FZ, F0 int32
	var F1, F2, F3, F4, F5, jZ, F6, j0, Tk, Tl, F7, F8, F9, Ga, eG, Tm int32
	var Gb, Gc, Gd, Ge, Tn, Gf, bB, To, hq, n9, a3, eH, hr, j1, j2, Gg int32
	var oa, eI, Gh, Gi, Gj, Gk, Gl, Gm, Gn, j3, Go, j4, Tp, Tq, ob, Gp int32
	var Gq, Gr, Tr, S, Gs, Gt, Gu, eJ, Ts, Gv, Gw, Gx, Gy, Tt, Gz, bC int32
	var Tu, hs, oc, a4, eK, ht, j5, j6, GA, od, eL, GB, GC, GD, GE, GF int32
	var GG, GH, j7, GI, j8, Tv, Tw, oe, GJ, GK, Tx, GL, eM, Ty, GM, GN int32
	var GO, GP, Tz, GQ, bD, TA, hu, of, a5, eN, hv, j9, ka, GR, og, eO int32
	var GS, GT, GU, GV, GW, GX, GY, kb, GZ, kc, TB, TC, G1, G2, G3, oh int32
	var TD, G4, G5, eP, TE, G6, G7, G8, G9, TF, Ha, bE, TG, hw, oi, a6 int32
	var eQ, hx, kd, ke, Hb, oj, eR, Hc, Hd, He, Hf, Hg, Hh, Hi, kf, Hj int32
	var kg, TH, TI, Hk, Hl, Hm, Hn, eS, TJ, Ho, Hp, Hq, Hr, TK, Hs, bF int32
	var TL, hy, ok, a7, eT, hz, kh, ki, Ht, ol, eU, Hu, Hv, Hw, Hx, Hy int32
	var Hz, HA, kj, HB, kk, TM, TN, om, HC, HD, HE, TO, Y, on, HF, kl int32
	var HG, km, cq, TP, kn, TQ, hA, TR, ko, TS, TT, hB, TU, kp, c1, HH int32
	var TV, HI, HJ, HK, kq, eV, TW, HL, HM, HN, oo, a8, HO, HP, TX, HQ int32
	var TY, TZ, op, T0, kr, T1, HR, T2, HS, T3, HT, HU, hC, cr, c2, c3 int32
	var hD, eW, T4, HV, ks, HW, T5, HX, oq, kt, eX, T6, HY, or, HZ, T7 int32
	var H0, eY, H1, c4, H2, H3, T8, os, H4, ku, eZ, H5, T9, ot, H6, ou int32
	var H7, kv, ov, Ua, k, Ub, H8, Uc, ow, H9, Ia, Ib, Ic, ar, Id, Ud int32
	var Ie, If, Ue, Ig, Uf, ox, Ih, Ii, Ij, Ik, c5, c6, Il, Ug, kw, Uh int32
	var kx, Ui, Im, e0, Uj, ky, Uk, kz, Ul, In, e1, c7, Io, Um, Ip, Iq int32
	var Ir, e2, Un, Is, It, Iu, Iv, kA, kB, c8, Iw, Uo, Ix, Iy, Iz, IA int32
	var e3, Up, IB, IC, ID, IE, kC, kD, Uq, IF, IG, Ur, IH, II, IJ, oy int32
	var Us, kE, Ut, kF, Uu, IK, e4, Uv, kG, Uw, kH, Ux, IL, e5, oz, IM int32
	var c9, Uy, IN, IO, IP, IQ, IR, e6, oA, IS, e7, Uz, IT, IU, IV, IW int32
	var oB, e8, IX, IY, da, IZ, UA, I0, I1, I2, I3, H, e9, UB, I4, I5 int32
	var I6, I7, Z, kI, UC, UD, UE, UF, kJ, UG, UH, UI, UJ, UK, UL, I8 int32
	var UM, as, I9, UN, UO, Ja, Jb, UP, Jc, UQ, oC, Jd, Je, Jf, Jg, hE int32
	var Jh, Ji, UR, US, Jj, Jk, UT, Jl, UU, oD, Jm, Jn, Jo, Jp, hF, Jq int32
	var Jr, Js, Jt, hG, kK, kL, Ju, Jv, C, UV, UW, UX, UY, UZ, U0, U1 int32
	var U2, U3, U4, U5, Jw, U6, f, kM, Jx, Jy, Jz, JA, JB, JC, oE, kN int32
	var kO, kP, JD, kQ, U7, U8, U9, Va, cs, ct, Vb, oF, JE, Vc, Vd, oG int32
	var JF, Ve, Vf, kR, kS, hH, hI, kT, oH, Vg, l int32
	var Vh, Vi, Vj, Vk, Vl, kU, JG, kV, JH, kW, JI, kX, JJ, JK, JL, JM int64
	var kY, oI, JN, JO, JP, JQ, JR, JS, JT, oJ, kZ, Vm, Vn, Vo, Vp, Vq int64
	var k0, JU, k1, JV, k2, JW, k3, JX, JY, JZ, J0, k4, oK, J1, J2, J3 int64
	var J4, J5, J6, J7, oL, k5, J8, J9, Ka, Kb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LZ, Ma, MX, M3, M9, Ne, Nk, Nq, Nw, NB, NI, NL, NN, NO, NR, NT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NW, NY, N0, N1, N9, Oc, Oe, Of, Og, Oh, Oi, Oj, Ol, Oo, Oq, Or
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Os, Ot, Qi, QB, R3, R8, S5, Tb, Th, Tm, Ts, Ty, TE, TJ, TQ, TT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = TV, TW, TZ, T1, T4, T6, T8, T9, Uh, Uk, Um, Un, Uo, Up, Uq, Ur
	_, _, _, _, _, _ = Ut, Uw, Uy, Uz, UA, UB
	fa = 0
	Kc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Kd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Kc == Kd {
		goto dU
	}
	hJ = 0
	m.StepsLeft = b - 1
	g = Fn7445(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if g == hJ {
		kS = hJ
		goto aW
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ke = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	if Ke&16 == 0 {
		goto dV
	}
	ah = k6
dW:
	k7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	oN = *(*int32)(unsafe.Add(a, uint32(k7)))
	if oN&16 == 0 {
		goto dX
	}
	fb = oN
	at = k7
dY:
	oO = 1024
	oP = fb & oO
	hK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hK&oO != 0 {
		goto dZ
	}
	if oP == 0 {
		goto d0
	}
	Vb = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if fb&64 != 0 {
		goto d1
	}
	oF = Vb
d2:
	if oF != 0 {
		goto d3
	}
	JE = 1
d4:
	Vc = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Vd = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if hK&64 != 0 {
		goto d5
	}
	oG = Vd
d6:
	if oG != 0 {
		goto d7
	}
	JF = 2
d8:
	Ve = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	Vf = Fn264(m, g, JE, Vc, JF, Ve)
	a = m.M
	b = m.StepsLeft
	kR = 0 - Vf
aX:
	J8 = base.I64_extend_i32_u(kR) | -541165879296
d9:
	*(*int64)(unsafe.Add(a, uint32(l4))) = J8
	kS = 1
aW:
	m.StepsLeft = b
	return kS
b3:
	kT = 0
	oH = 21531120
	Vg = m.G0
	l = Vg - 32
	m.G0 = l
	if uint32(kT) <= uint32(hH) {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = kT
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hH
	Ka = 154618822656
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(l+12) | Ka
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(l+8) | Ka
	m.StepsLeft = b - 1
	Fn197(m, 8389200, l+16, oH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	J8 = -541165879296
	goto d9
dV:
	m.StepsLeft = b - 1
	oM = Fn5955(m, k6, l0)
	a = m.M
	b = m.StepsLeft
	if oM == 0 {
		kS = hJ
		goto aW
	}
	ah = oM
	goto dW
dX:
	m.StepsLeft = b - 1
	k8 = Fn5955(m, k7, l0)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		kS = hJ
		goto aW
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(k8)))
	fb = Kf
	at = k8
	goto dY
dZ:
	Kg = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if fb&64 != 0 {
		goto eb
	}
	fc = Kg
ec:
	Kh = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if hK&64 != 0 {
		goto ed
	}
	k9 = Kh
ee:
	if k9 != 0 {
		goto ef
	}
	bG = 1
eg:
	cu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if oP != 0 {
		goto eh
	}
	if fc != 0 {
		goto ei
	}
	ym = 2
ej:
	m.StepsLeft = b - 1
	O3 = Fn264(m, g, bG, a9, ym, cu)
	a = m.M
	b = m.StepsLeft
	kR = O3
	goto aX
eb:
	fc = at + 8
	goto ec
ed:
	k9 = ah + 8
	goto ee
ef:
	bG = k9
	goto eg
eh:
	if fc != 0 {
		goto ek
	}
	fd = 1
el:
	oQ = 0
	Ki = m.G0
	d = Ki - 576
	m.G0 = d
	if uint32(cu) < uint32(a9) {
		goto em
	}
	db = a9
en:
	if db == 0 {
		goto eo
	}
	ai = oQ
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = ai + bG
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(oR))))
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(ai+fd))))
	if Kj != Kk {
		goto eq
	}
	la = ai + 1
	if db != la {
		ai = la
		goto ep
	}
	fe = db
	lb = la
	lc = a9 - db
	ld = db + bG
b4:
	dc = fe
	dd = cu - fe
	le = lb
	de = lc
	hL = bG
	bH = ld
	bI = fe + fd
b5:
	if dd|de == 0 {
		goto er
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if aa&8 != 0 {
		goto es
	}
	oV = le
	ba = fa
et:
	oW = 0
	if base.B2i32(dd == oW)|(dc|base.B2i32(de == oW)) != 0 {
		dg = oV
		goto j
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	if df < 0 {
		dg = df
		goto j
	}
	oX = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if oX < 0 {
		dg = df
		goto j
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(g)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(Ko)+52))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY+oX<<2)))
	o0 = 192
	if oZ&o0 == o0 {
		dg = df
		goto j
	}
	ff = oZ & -65536
	if ff == 0 {
		dg = df
		goto j
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(oY+df<<2)))
	o2 = 192
	if o1&o2 != o2 {
		goto eu
	}
	cv = 0
ev:
	if base.B2i32(uint32(ff) < uint32(ba))&base.B2i32(33554432 < uint32(ff))|(base.B2i32(cv == ff)|base.B2i32(cv == 0)|base.B2i32(uint32(cv) < uint32(ba))&base.B2i32(33554432 < uint32(cv))) != 0 {
		dg = cv
		goto j
	}
	if uint32(cv) < uint32(ff) {
		goto ew
	}
	o3 = 1
ex:
	gi = o3
	gj = d
M:
	m.G0 = gj + 576
	kR = gi
	goto aX
ek:
	fd = fc
	goto el
em:
	db = cu
	goto en
eo:
	fe = 0
	lb = oQ
	lc = a9
	ld = bG
	goto b4
eq:
	oS = 0
	oT = 1
	if uint32(a9) < uint32(ai) {
		goto ey
	}
	if uint32(cu) < uint32(ai) {
		goto ez
	}
	fe = ai
	lb = ai
	lc = a9 - ai
	ld = oR
	goto b4
ey:
	dc = oS
	dd = cu
	le = ai
	de = a9
	hL = oT
	bH = bG
	bI = fd
	goto b5
ez:
	dc = oS
	dd = cu
	le = ai
	de = a9
	hL = oT
	bH = bG
	bI = fd
	goto b5
er:
	gi = 0
	gj = d
	goto M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+44)))
	if Kp != 1 {
		goto eA
	}
	Ky = m.G0
	bL = Ky - 32
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = 119
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = 25204082
	pF = 1
	*(*uint16)(unsafe.Add(a, uint32(bL)+28)) = uint16(pF)
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = 21663800
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = bL + 12
	Kz = m.G0
	pG = 16
	hR = Kz - pG
	m.G0 = hR
	pH = bL + 20
	Vl = *(*int64)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(hR)+12)) = pH
	*(*int64)(unsafe.Add(a, uint32(hR)+4)) = Vl
	KA = m.G0
	cw = KA - pG
	m.G0 = cw
	di = hR + 4
	pI = *(*int32)(unsafe.Add(a, uint32(di)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+4))
	if pJ&pF != 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = di
	KF = *(*int32)(unsafe.Add(a, uint32(di)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(di)+8))
	KG = int32(*(*uint8)(unsafe.Add(a, uint32(pL)+8)))
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(pL)+9)))
	m.StepsLeft = b - 1
	Fn535(m, cw, 25335264, KF, KG, KH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22688736)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
es:
	oU = int32(uint32(aa)>>5) & 3
	lf = *(*int32)(unsafe.Add(a, uint32(g)))
	Kl = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	if uint32(Kl) <= uint32(oU) {
		goto eC
	}
	Km = *(*int32)(unsafe.Add(a, uint32(lf)))
	Kn = int32(*(*uint16)(unsafe.Add(a, uint32(Km+oU<<1))))
	oV = lf
	ba = Kn << 16
	goto et
eu:
	cv = o1 & -65536
	goto ev
ew:
	o3 = -1
	goto ex
aY:
	yf = 7
	if base.B2i32(aa&yf != yf)|i9 != 0 {
		gi = i9
		gj = e
		goto M
	}
	yg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	yh = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	yj = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	oJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = oJ
	kZ = 1
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = kZ
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = kZ
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = yj
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = yi
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = yh
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = yg
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = pa
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = bH
	yk = 0
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = yk
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = yk
	*(*int64)(unsafe.Add(a, uint32(e)+420)) = oJ
	*(*int64)(unsafe.Add(a, uint32(e)+404)) = kZ
	*(*int64)(unsafe.Add(a, uint32(e)+396)) = kZ
	*(*int32)(unsafe.Add(a, uint32(e)+392)) = yj
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = yi
	*(*int32)(unsafe.Add(a, uint32(e)+384)) = yh
	*(*int32)(unsafe.Add(a, uint32(e)+380)) = yg
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = pe
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = bI
	*(*int64)(unsafe.Add(a, uint32(e)+360)) = oJ
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mO = Fn263(m, e+152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ja = Fn263(m, e+360)
	a = m.M
	b = m.StepsLeft
	if mO == 1114112 {
		goto eE
	}
	if ja == 1114112 {
		jd = 1
		goto b6
	}
	if mO == 65534 {
		goto eF
	}
	jb = mO
eG:
	if ja == 65534 {
		goto eH
	}
	jc = ja
eI:
	if jb == jc {
		goto eD
	}
	jd = base.B2i32(jc < jb) - base.B2i32(jb < jc)
b6:
	OZ = *(*int32)(unsafe.Add(a, uint32(e)+420))
	if 3 <= uint32(OZ) {
		goto eJ
	}
eK:
	O1 = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if uint32(O1) < 3 {
		gi = jd
		gj = e
		goto M
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	m.StepsLeft = b - 1
	Fn1062(m, O2)
	a = m.M
	b = m.StepsLeft
	gi = jd
	gj = e
	goto M
b7:
	OY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn1062(m, OY)
	a = m.M
	b = m.StepsLeft
	i9 = ye
	e = d
	goto aY
a:
	ON = *(*int32)(unsafe.Add(a, uint32(d)+440))
	if 7 <= uint32(ON) {
		goto eL
	}
eM:
	OP = *(*int32)(unsafe.Add(a, uint32(d)+556))
	if 11 <= uint32(OP) {
		goto eN
	}
eO:
	OR = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if 7 <= uint32(OR) {
		goto eP
	}
eQ:
	OT = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if 11 <= uint32(OT) {
		goto eR
	}
eS:
	OV = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if 9 <= uint32(OV) {
		goto eT
	}
eU:
	OX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(OX) <= 8 {
		i9 = B
		e = d
		goto aY
	}
	ye = B
	goto b7
f:
	h6 = d + 144
	h7 = d + 72
	m.StepsLeft = b - 1
	Fn259(m, d+152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn259(m, d+360)
	a = m.M
	b = m.StepsLeft
	tU = 4
	bW = d + 80 | tU
	bX = d + 8 | tU
	tV = fa
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	kU = Fn260(m, d+152)
	a = m.M
	b = m.StepsLeft
	JG = int64(uint64(kU) >> 32)
	tW = base.I32_wrap_i64(JG)
	if base.B2i32(uint32(tW) < uint32(ba))&base.B2i32(144115192370823168 <= uint64(kU)) == 0 {
		goto eV
	}
	dx = 8
	uf = d + dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	M3 = base.B2i32(uint32(dx) < uint32(dy))
	if uint32(dx) < uint32(dy) {
		goto eW
	}
	ug = 64
eX:
	uh = *(*int32)(unsafe.Add(a, uint32(uf+ug)))
	if uint32(dx) < uint32(dy) {
		goto eY
	}
	ui = 8
eZ:
	if uh != ui {
		goto e0
	}
	ul = 8
	bi = d + ul
	M5 = m.G0
	fX = M5 - 16
	m.G0 = fX
	me = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bi)+64))
	if uint32(ul) < uint32(aC) {
		goto e1
	}
	dz = aC
e2:
	if dz == -1 {
		goto b9
	}
	if dz != 0 {
		goto e3
	}
	fY = 0
e4:
	if fY == -1 {
		goto b9
	}
	ic = fY + 1
	if uint32(ic) < uint32(dz) {
		goto e5
	}
	id = *(*int32)(unsafe.Add(a, uint32(bi)))
	um = 8
	if uint32(aC) <= uint32(um) {
		goto e6
	}
	mf = aC
e7:
	if 8 <= uint32(fY) {
		goto e8
	}
	if 9 <= uint32(aC) {
		goto e9
	}
aZ:
	m.G0 = fX + 16
	M6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	M7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uv = M7
	uw = M6
	ux = bX
fa:
	*(*int64)(unsafe.Add(a, uint32(uv+uw<<3))) = kU & -4294967296
	mg = ux
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = M8 + 1
	m.StepsLeft = b - 1
	kV = Fn260(m, d+152)
	a = m.M
	b = m.StepsLeft
	JH = int64(uint64(kV) >> 32)
	if base.B2i32(JH == 0) == 0 {
		goto fc
	}
fd:
	dB = 8
	uz = d + dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+72))
	M9 = base.B2i32(uint32(dB) < uint32(dC))
	if uint32(dB) < uint32(dC) {
		goto fe
	}
	uA = 64
ff:
	uB = *(*int32)(unsafe.Add(a, uint32(uz+uA)))
	if uint32(dB) < uint32(dC) {
		goto fg
	}
	uC = 8
fh:
	if uB != uC {
		goto fi
	}
	uF = 8
	bj = d + uF
	Nb = m.G0
	fZ = Nb - 16
	m.G0 = fZ
	mh = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if uint32(uF) < uint32(aD) {
		goto fj
	}
	dD = aD
fk:
	if dD == -1 {
		goto ca
	}
	if dD != 0 {
		goto fl
	}
	f0 = 0
fm:
	if f0 == -1 {
		goto ca
	}
	ih = f0 + 1
	if uint32(ih) < uint32(dD) {
		goto fn
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bj)))
	uG = 8
	if uint32(aD) <= uint32(uG) {
		goto fo
	}
	mi = aD
fp:
	if 8 <= uint32(f0) {
		goto fq
	}
	if 9 <= uint32(aD) {
		goto fr
	}
a0:
	m.G0 = fZ + 16
	Nc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Nd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uP = Nd
	uQ = Nc
	uR = bX
fs:
	*(*int64)(unsafe.Add(a, uint32(uP+uQ<<3))) = kV & -4294967296
	mg = uR
	goto fb
e:
	r4 = 36
	I = t + r4
	J = n + r4
	r5 = d + 480
	aw = d + 476
	r6 = d + 272
	ax = d + 268
	hU = dc
	lM = ac
	lN = bc
	cD = ad
	lO = ae
	K = af
	lP = pi
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LZ = base.B2i32(10 < uint32(cD))
	if 10 < uint32(cD) {
		goto fu
	}
	r7 = 196
fv:
	r8 = *(*int32)(unsafe.Add(a, uint32(d+152+r7)))
	if 10 < uint32(cD) {
		goto fw
	}
	r9 = 10
fx:
	if r8 != r9 {
		goto fy
	}
	L4 = m.G0
	fA = L4 - 16
	m.G0 = fA
	lQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+80))
	if 10 < uint32(ay) {
		goto fz
	}
	dn = ay
fA:
	if dn == -1 {
		goto cb
	}
	if dn != 0 {
		goto fB
	}
	fB = 0
fC:
	if fB == -1 {
		goto cb
	}
	hV = fB + 1
	if uint32(hV) < uint32(dn) {
		goto fD
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ax)))
	sc = 10
	if uint32(ay) <= uint32(sc) {
		goto fE
	}
	lR = ay
fF:
	if 10 <= uint32(fB) {
		goto fG
	}
	if 11 <= uint32(ay) {
		goto fH
	}
a1:
	m.G0 = fA + 16
	L6 = *(*int32)(unsafe.Add(a, uint32(d)+272))
	L8 = *(*int32)(unsafe.Add(a, uint32(d)+268))
	hZ = L6
	sl = r6
	fC = L8
fI:
	if hZ == 0 {
		goto cc
	}
	sm = hZ << 3
	if sm == 0 {
		goto cc
	}
	base.MemoryCopy(m, fC+8, fC, sm)
cc:
	*(*int32)(unsafe.Add(a, uint32(sl))) = hZ + 1
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = lN
	*(*int32)(unsafe.Add(a, uint32(fC))) = lP
	dp = *(*int32)(unsafe.Add(a, uint32(d)+556))
	Ma = base.B2i32(10 < uint32(dp))
	if 10 < uint32(dp) {
		goto fJ
	}
	sn = 196
fK:
	so = *(*int32)(unsafe.Add(a, uint32(d+360+sn)))
	if 10 < uint32(dp) {
		goto fL
	}
	sp = 10
fM:
	if so != sp {
		goto fN
	}
	Mc = m.G0
	fD = Mc - 16
	m.G0 = fD
	lS = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	az = *(*int32)(unsafe.Add(a, uint32(aw)+80))
	if 10 < uint32(az) {
		goto fO
	}
	dq = az
fP:
	if dq == -1 {
		goto cd
	}
	if dq != 0 {
		goto fQ
	}
	fE = 0
fR:
	if fE == -1 {
		goto cd
	}
	h0 = fE + 1
	if uint32(h0) < uint32(dq) {
		goto fS
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ss = 10
	if uint32(az) <= uint32(ss) {
		goto fT
	}
	lT = az
fU:
	if 10 <= uint32(fE) {
		goto fV
	}
	if 11 <= uint32(az) {
		goto fW
	}
a2:
	m.G0 = fD + 16
	Md = *(*int32)(unsafe.Add(a, uint32(d)+480))
	Me = *(*int32)(unsafe.Add(a, uint32(d)+476))
	h4 = Md
	sB = r5
	fF = Me
fX:
	if h4 == 0 {
		goto ce
	}
	sC = h4 << 3
	if sC == 0 {
		goto ce
	}
	base.MemoryCopy(m, fF+8, fF, sC)
ce:
	sD = 1
	*(*int32)(unsafe.Add(a, uint32(sB))) = h4 + sD
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = lN
	*(*int32)(unsafe.Add(a, uint32(fF))) = lP
	if hU == sD {
		goto f
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(hU+(hL-2)))))
	Mg = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Mh = int32(*(*uint16)(unsafe.Add(a, uint32(Mg+int32(uint32(cE)>>5)&6))))
	aA = *(*int32)(unsafe.Add(a, uint32(Mf+(cE&63+Mh)<<2)))
	if aA&1073741568 == 55552 {
		goto fY
	}
	if aA&1073741312 == 55296 {
		goto fZ
	}
	sE = 0
f0:
	sF = sE | cE
f1:
	if aA&1073741823 != 0 {
		goto f2
	}
	v = cE
f3:
	sJ = 1
	if lO&sJ == 0 {
		goto f4
	}
	if uint32(v) <= 4095 {
		goto f5
	}
	fG = *(*int32)(unsafe.Add(a, uint32(J)+20))
	Mp = *(*int32)(unsafe.Add(a, uint32(J)+16))
	sN = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if uint32(v) < uint32(sN) {
		goto f6
	}
	bS = fG - 2
k:
	if uint32(bS) < uint32(fG) {
		goto f7
	}
	s1 = J
f8:
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	if s2 != 192 {
		bg = s2
		goto a3
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+20))
	Mv = *(*int32)(unsafe.Add(a, uint32(I)+16))
	s3 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if uint32(v) < uint32(s3) {
		goto f9
	}
	bT = fJ - 2
l:
	if uint32(bT) < uint32(fJ) {
		goto ga
	}
	th = I
gb:
	MB = *(*int32)(unsafe.Add(a, uint32(th)))
	bg = MB
a3:
	if base.B2i32(bg&2048 == 0)|base.B2i32(uint32(bg&255) < 192) != 0 {
		ds = bg
		h5 = v
		goto cf
	}
	if bg&15 == 9 {
		fS = bg
		fT = 1
		fU = v
		goto N
	}
	ds = bg
	h5 = v
cf:
	if lM != 1 {
		cF = lM
		goto O
	}
	if uint32(K) <= 4095 {
		goto gc
	}
	fM = *(*int32)(unsafe.Add(a, uint32(J)+20))
	MJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	tl = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if uint32(K) < uint32(tl) {
		goto gd
	}
	bU = fM - 2
m:
	if uint32(bU) < uint32(fM) {
		goto ge
	}
	tz = J
gf:
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	if tA != 192 {
		cF = tA
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(I)+20))
	MP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	tB = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if uint32(K) < uint32(tB) {
		goto gg
	}
	bV = fP - 2
n:
	if uint32(bV) < uint32(fP) {
		goto gh
	}
	tP = I
gi:
	MV = *(*int32)(unsafe.Add(a, uint32(tP)))
	cF = MV
O:
	tQ = 1
	tR = cF & 15
	tS = cF & 255
	if base.B2i32(tR == 8)&base.B2i32(192 <= uint32(tS)) != 0 {
		fS = ds
		fT = tQ
		fU = h5
		goto N
	}
	tT = 10
	if base.B2i32(dh == 0)|base.B2i32(uint32(ds&255) < 192)|(cF&3840|base.B2i32(tR != tT))|(base.B2i32(ds&15 != tT)|base.B2i32(uint32(tS) <= 191)) != 0 {
		goto f
	}
	fS = ds
	fT = tQ
	fU = h5
N:
	MW = *(*int32)(unsafe.Add(a, uint32(d)+348))
	hU = hU - 1
	lM = fS
	lN = aA
	cD = MW
	lO = fT
	K = fU
	lP = sF
	goto ft
cg:
	ac = lh
	ad = hO
	ae = 1
	af = h
	goto e
a4:
	pN = hQ & 16777215
	if au&1073741823 == 0 {
		E = pN
		goto ch
	}
	if au&65504 != 0 {
		goto gj
	}
	pO = 0
gk:
	if pO == 0 {
		goto gl
	}
	E = au & 32767
ch:
	if pr == 0 {
		ab = lh
		goto a5
	}
	if uint32(h) <= 4095 {
		goto gm
	}
	cx = n + 36
	fg = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	KQ = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	pS = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	if uint32(h) < uint32(pS) {
		goto gn
	}
	bM = fg - 2
o:
	if uint32(bM) < uint32(fg) {
		goto gp
	}
	p6 = cx
gq:
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	if p7 != 192 {
		be = p7
		goto a6
	}
	cy = t + 36
	fj = *(*int32)(unsafe.Add(a, uint32(cy)+20))
	KW = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	p8 = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	if uint32(h) < uint32(p8) {
		goto gr
	}
	bN = fj - 2
p:
	if uint32(bN) < uint32(fj) {
		goto gs
	}
	qm = cy
gt:
	K2 = *(*int32)(unsafe.Add(a, uint32(qm)))
	be = K2
a6:
	if base.B2i32(be&2048 == 0)|base.B2i32(uint32(be&255) < 192) != 0 {
		ab = be
		goto a5
	}
	if be&15 != 9 {
		ab = be
		goto a5
	}
	ac = be
	ad = 1
	ae = 1
	af = h
	goto e
gu:
	if uint32(lj) < uint32(ll) {
		goto gv
	}
	pM = 1
gw:
	B = pM
	goto a
gx:
	KI = m.G0
	av = KI - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(av))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 21531136
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = d + 575
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = base.I64_extend_i32_u(av+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = base.I64_extend_i32_u(av) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, av+16, 21531152)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = o4
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = o4
	dh = aa & 4096
	if dh != 0 {
		goto gy
	}
	lg = dg
gz:
	o5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Ks = *(*int32)(unsafe.Add(a, uint32(o5)+4))
	if Ks != 256 {
		goto gx
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Vh = *(*int64)(unsafe.Add(a, uint32(bJ)))
	Vi = *(*int64)(unsafe.Add(a, uint32(bJ)+12))
	o6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = aj
	pa = de + bH
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = pa
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = bH
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = bb
	pb = 65535
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = pb
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = pb
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = o9
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = n
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = o8
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = o7
	*(*uint8)(unsafe.Add(a, uint32(d)+355)) = uint8(bb)
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	*(*uint8)(unsafe.Add(a, uint32(d)+354)) = uint8(pc)
	*(*uint8)(unsafe.Add(a, uint32(d)+353)) = uint8(lg)
	pd = int32(uint32(dh) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(pd)
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = Vi
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = Vh
	*(*uint8)(unsafe.Add(a, uint32(d)+563)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(d)+562)) = uint8(pc)
	*(*uint8)(unsafe.Add(a, uint32(d)+561)) = uint8(lg)
	*(*uint8)(unsafe.Add(a, uint32(d)+560)) = uint8(pd)
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = o7
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = o8
	Vj = *(*int64)(unsafe.Add(a, uint32(bJ)))
	Vk = *(*int64)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = aj
	pe = dd + bI
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = pe
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+556)) = bb
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 281470681808895
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = o9
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = Vk
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = Vj
	if dc == bb {
		goto f
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(dc+hL-1))))
	pg = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Kt = int32(*(*uint16)(unsafe.Add(a, uint32(pg+int32(uint32(bK)>>5)&6))))
	bc = *(*int32)(unsafe.Add(a, uint32(pf+(bK&63+Kt)<<2)))
	if bc&1073741568 == 55552 {
		goto gA
	}
	if bc&1073741312 == 55296 {
		goto gB
	}
	ph = 0
gC:
	pi = ph | bK
gD:
	if de == 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = bH + 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	Ku = int32(*(*uint16)(unsafe.Add(a, uint32(pg+int32(uint32(hM)>>5)&6))))
	bd = *(*int32)(unsafe.Add(a, uint32(pf+(hM&63+Ku)<<2)))
	if bd&1073741568 == 55552 {
		goto gF
	}
	if bd&1073741312 == 55296 {
		goto gG
	}
	pj = 0
gH:
	hN = pj | hM
gI:
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = hN
	hO = 1
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = hO
	if dd != 0 {
		goto gJ
	}
	pk = hO
gK:
	ac = 1
	ad = pk
	ae = 0
	af = bK
	goto e
gy:
	Kq = *(*int32)(unsafe.Add(a, uint32(g)))
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(Kq)+16)))
	lg = Kr
	goto gz
gA:
	pi = bK | -16777216
	goto gD
gB:
	ph = bc << 24
	goto gC
gJ:
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = bI + 1
	Kv = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	Kw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Kx = int32(*(*uint16)(unsafe.Add(a, uint32(Kw+int32(uint32(hP)>>5)&6))))
	au = *(*int32)(unsafe.Add(a, uint32(Kv+(hP&63+Kx)<<2)))
	if au&1073741568 == 55552 {
		goto gL
	}
	if au&1073741312 == 55296 {
		goto gM
	}
	pl = 0
gN:
	hQ = pl | hP
gO:
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = hQ
	pm = 1
	*(*int32)(unsafe.Add(a, uint32(d)+556)) = pm
	if bc&1073741823 != 0 {
		goto gP
	}
	pq = bK
gQ:
	pr = pm
	h = pq
	lh = 1
gR:
	if bd&1073741823 == 0 {
		goto gS
	}
	if bd&65504 != 0 {
		goto gT
	}
	ps = 0
gU:
	if ps == 0 {
		goto gV
	}
	D = bd & 32767
	goto a4
gE:
	pk = 0
	goto gK
gF:
	hN = hM | -16777216
	goto gI
gG:
	pj = bd << 24
	goto gH
gL:
	hQ = hP | -16777216
	goto gO
gM:
	pl = au << 24
	goto gN
gP:
	if bc&65504 != 0 {
		goto gW
	}
	pn = 0
gX:
	if pn == 0 {
		goto gY
	}
	pq = bc & 32767
	goto gQ
gW:
	pn = bc & 1073676288
	goto gX
gY:
	po = 0
	pp = 1
	if bc == pp {
		pr = po
		h = bK
		lh = 194
		goto gR
	}
	ac = pp
	ad = hO
	ae = po
	af = bK
	goto e
gS:
	D = hN & 16777215
	goto a4
gZ:
	pt = hN & 16777215
	if au != 1 {
		D = pt
		goto a4
	}
	pu = 44032
	li = pt - pu
	pv = 588
	lj = base.I32_div_u_s(li, pv)
	lk = hQ&16777215 - pu
	ll = base.I32_div_u_s(lk, pv)
	if lj != ll {
		goto gu
	}
	pw = 588
	px = 65535
	py = 28
	pz = base.I32_div_u_s((li-lj*pw)&px, py)
	pA = base.I32_div_u_s((lk-ll*pw)&px, py)
	if pz == pA {
		goto g0
	}
	if uint32(pz) < uint32(pA) {
		goto g1
	}
	pD = 1
g2:
	B = pD
	goto a
gT:
	ps = bd & 1073676288
	goto gU
gV:
	if bd == 1 {
		goto gZ
	}
	goto cg
g3:
	if uint32(ln) < uint32(lm) {
		goto g4
	}
	pE = 1
g5:
	B = pE
	goto a
g0:
	pB = 28
	lm = base.I32_rem_u_s(lk, pB)
	pC = 0
	ln = base.I32_rem_u_s(li, pB)
	if base.B2i32(lm == pC)|base.B2i32(ln == pC) != 0 {
		goto f
	}
	if ln != lm {
		goto g3
	}
	goto f
g1:
	pD = -1
	goto g2
g4:
	pE = -1
	goto g5
eB:
	KB = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = int32(uint32(pJ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(cw))) = KB
	KC = *(*int32)(unsafe.Add(a, uint32(di)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(di)+8))
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(pK)+8)))
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(pK)+9)))
	m.StepsLeft = b - 1
	Fn535(m, cw, 25335236, KC, KD, KE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	pM = -1
	goto gw
gj:
	pO = au & 1073676288
	goto gk
gl:
	if au != 1 {
		goto cg
	}
	E = pN
	goto ch
a5:
	if uint32(D) <= 4095 {
		goto g6
	}
	cz = n + 36
	fm = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	La = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	if uint32(D) < uint32(qq) {
		goto g7
	}
	bO = fm - 2
q:
	if uint32(bO) < uint32(fm) {
		goto g8
	}
	qE = cz
g9:
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	if qF != 192 {
		dj = n
		bf = qF
		goto ci
	}
	cA = t + 36
	fp = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	Lg = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	qG = *(*int32)(unsafe.Add(a, uint32(cA)+28))
	if uint32(D) < uint32(qG) {
		goto ha
	}
	bP = fp - 2
r:
	if uint32(bP) < uint32(fp) {
		goto hb
	}
	qU = cA
hc:
	Lm = *(*int32)(unsafe.Add(a, uint32(qU)))
	qV = Lm
hd:
	dj = t
	bf = qV
ci:
	if uint32(E) <= 4095 {
		goto he
	}
	cB = n + 36
	fs = *(*int32)(unsafe.Add(a, uint32(cB)+20))
	Lu = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	qZ = *(*int32)(unsafe.Add(a, uint32(cB)+28))
	if uint32(E) < uint32(qZ) {
		goto hf
	}
	bQ = fs - 2
s:
	if uint32(bQ) < uint32(fs) {
		goto hg
	}
	rd = cB
hh:
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	if re != 192 {
		dk = n
		ak = re
		goto cj
	}
	cC = t + 36
	fv = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	LA = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	rf = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	if uint32(E) < uint32(rf) {
		goto hi
	}
	bR = fv - 2
t:
	if uint32(bR) < uint32(fv) {
		goto hj
	}
	rt = cC
hk:
	LG = *(*int32)(unsafe.Add(a, uint32(rt)))
	ru = LG
hl:
	dk = t
	ak = ru
cj:
	if uint32(bf&255) < 192 {
		lH = bf
		goto ck
	}
	dl = bf
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl&255 == 193 {
		goto hn
	}
	rv = 0
	rw = dl & 15
	if rw != 10 {
		goto ho
	}
	if dh != 0 {
		o = rv
		goto I
	}
	ry = int32(uint32(dl) >> 13)
	LK = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	if uint32(LK) <= uint32(ry) {
		goto hp
	}
	LL = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(LL+ry<<2)))
	if 192 <= uint32(lG&255) {
		dl = lG
		goto hm
	}
	lH = lG
ck:
	o = lH & -65536
I:
	if uint32(ak&255) < 192 {
		lJ = ak
		goto cl
	}
	dm = ak
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = 193
	if dm&255 == rz {
		u = dm - rz
		goto a7
	}
	rA = dm & 15
	if rA != 10 {
		goto hr
	}
	if dh != 0 {
		goto a8
	}
	rC = int32(uint32(dm) >> 13)
	LP = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if uint32(LP) <= uint32(rC) {
		goto hs
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(LQ+rC<<2)))
	if 192 <= uint32(lI&255) {
		dm = lI
		goto hq
	}
	lJ = lI
cl:
	u = lJ & -65536
a7:
	rD = 0
	rE = 33554432
	if base.B2i32(u == rD)|base.B2i32(o == rD)|base.B2i32(u == o)|(base.B2i32(uint32(o) < uint32(ba))&base.B2i32(uint32(rE) < uint32(o))|base.B2i32(uint32(u) < uint32(ba))&base.B2i32(uint32(rE) < uint32(u))) != 0 {
		goto a8
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if al != 0 {
		goto ht
	}
	rX = o
	rY = u
hu:
	if uint32(rX) < uint32(rY) {
		goto hv
	}
	rZ = 1
hw:
	B = rZ
	goto a
gm:
	KJ = *(*int32)(unsafe.Add(a, uint32(n)+52))
	pP = h & 63
	pQ = int32(uint32(h)>>6) << 1
	KK = *(*int32)(unsafe.Add(a, uint32(n)+40))
	KL = int32(*(*uint16)(unsafe.Add(a, uint32(pQ+KK))))
	pR = *(*int32)(unsafe.Add(a, uint32(KJ+(pP+KL)<<2)))
	if pR != 192 {
		be = pR
		goto a6
	}
	KM = *(*int32)(unsafe.Add(a, uint32(t)+52))
	KN = *(*int32)(unsafe.Add(a, uint32(t)+40))
	KO = int32(*(*uint16)(unsafe.Add(a, uint32(KN+pQ))))
	KP = *(*int32)(unsafe.Add(a, uint32(KM+(pP+KO)<<2)))
	be = KP
	goto a6
cm:
	bM = p5 + h&15
	goto o
hx:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+44)))
	if KR != 0 {
		goto hy
	}
	pT = 1020
hz:
	pU = pT + int32(uint32(h)>>14)
	fh = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(fh) <= uint32(pU) {
		bM = fg - 1
		goto o
	}
	pV = 1
	pW = fg - pV
	fi = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	KS = int32(*(*uint16)(unsafe.Add(a, uint32(fi+pU<<(uint(pV)%32)))))
	pX = KS + int32(uint32(h)>>9)&31
	if uint32(fh) <= uint32(pX) {
		bM = pW
		goto o
	}
	lo = int32(uint32(h) >> 4)
	pY = lo & 31
	pZ = int32(*(*int16)(unsafe.Add(a, uint32(fi+pX<<1))))
	p0 = pZ & 65535
	if 0 <= pZ {
		goto hA
	}
	p2 = fg - 1
	lp = p0&32767 + (lo&24 | int32(uint32(pY)>>3))
	if uint32(fh) <= uint32(lp) {
		bM = p2
		goto o
	}
	p3 = lo & 7
	p4 = p3 + lp + 1
	if uint32(fh) <= uint32(p4) {
		bM = p2
		goto o
	}
	lq = 1
	KU = int32(*(*uint16)(unsafe.Add(a, uint32(fi+p4<<(uint(lq)%32)))))
	KV = int32(*(*uint16)(unsafe.Add(a, uint32(fi+lp<<(uint(lq)%32)))))
	p5 = KU | KV<<(uint(p3<<(uint(lq)%32)+2)%32)&196608
	goto cm
hy:
	if uint32(pS) < 4097 {
		goto hx
	}
	pT = 64
	goto hz
hA:
	p1 = p0 + pY
	if uint32(fh) <= uint32(p1) {
		bM = pW
		goto o
	}
	KT = int32(*(*uint16)(unsafe.Add(a, uint32(fi+p1<<1))))
	p5 = KT
	goto cm
gp:
	p6 = KQ + bM<<2
	goto gq
cn:
	bN = ql + h&15
	goto p
hB:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+44)))
	if KX != 0 {
		goto hC
	}
	p9 = 1020
hD:
	qa = p9 + int32(uint32(h)>>14)
	fk = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if uint32(fk) <= uint32(qa) {
		bN = fj - 1
		goto p
	}
	qb = 1
	qc = fj - qb
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	KY = int32(*(*uint16)(unsafe.Add(a, uint32(fl+qa<<(uint(qb)%32)))))
	qd = KY + int32(uint32(h)>>9)&31
	if uint32(fk) <= uint32(qd) {
		bN = qc
		goto p
	}
	lr = int32(uint32(h) >> 4)
	qe = lr & 31
	qf = int32(*(*int16)(unsafe.Add(a, uint32(fl+qd<<1))))
	qg = qf & 65535
	if 0 <= qf {
		goto hE
	}
	qi = fj - 1
	ls = qg&32767 + (lr&24 | int32(uint32(qe)>>3))
	if uint32(fk) <= uint32(ls) {
		bN = qi
		goto p
	}
	qj = lr & 7
	qk = qj + ls + 1
	if uint32(fk) <= uint32(qk) {
		bN = qi
		goto p
	}
	lt = 1
	K0 = int32(*(*uint16)(unsafe.Add(a, uint32(fl+qk<<(uint(lt)%32)))))
	K1 = int32(*(*uint16)(unsafe.Add(a, uint32(fl+ls<<(uint(lt)%32)))))
	ql = K0 | K1<<(uint(qj<<(uint(lt)%32)+2)%32)&196608
	goto cn
hC:
	if uint32(p8) < 4097 {
		goto hB
	}
	p9 = 64
	goto hD
hE:
	qh = qg + qe
	if uint32(fk) <= uint32(qh) {
		bN = qc
		goto p
	}
	KZ = int32(*(*uint16)(unsafe.Add(a, uint32(fl+qh<<1))))
	ql = KZ
	goto cn
gs:
	qm = KW + bN<<2
	goto gt
g6:
	K3 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	qn = D & 63
	qo = int32(uint32(D)>>6) << 1
	K4 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	K5 = int32(*(*uint16)(unsafe.Add(a, uint32(qo+K4))))
	qp = *(*int32)(unsafe.Add(a, uint32(K3+(qn+K5)<<2)))
	if qp != 192 {
		dj = n
		bf = qp
		goto ci
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	K7 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	K8 = int32(*(*uint16)(unsafe.Add(a, uint32(K7+qo))))
	K9 = *(*int32)(unsafe.Add(a, uint32(K6+(qn+K8)<<2)))
	qV = K9
	goto hd
co:
	bO = qD + D&15
	goto q
hF:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+44)))
	if Lb != 0 {
		goto hG
	}
	qr = 1020
hH:
	qs = qr + int32(uint32(D)>>14)
	fn = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if uint32(fn) <= uint32(qs) {
		bO = fm - 1
		goto q
	}
	qt = 1
	qu = fm - qt
	fo = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	Lc = int32(*(*uint16)(unsafe.Add(a, uint32(fo+qs<<(uint(qt)%32)))))
	qv = Lc + int32(uint32(D)>>9)&31
	if uint32(fn) <= uint32(qv) {
		bO = qu
		goto q
	}
	lu = int32(uint32(D) >> 4)
	qw = lu & 31
	qx = int32(*(*int16)(unsafe.Add(a, uint32(fo+qv<<1))))
	qy = qx & 65535
	if 0 <= qx {
		goto hI
	}
	qA = fm - 1
	lv = qy&32767 + (lu&24 | int32(uint32(qw)>>3))
	if uint32(fn) <= uint32(lv) {
		bO = qA
		goto q
	}
	qB = lu & 7
	qC = qB + lv + 1
	if uint32(fn) <= uint32(qC) {
		bO = qA
		goto q
	}
	lw = 1
	Le = int32(*(*uint16)(unsafe.Add(a, uint32(fo+qC<<(uint(lw)%32)))))
	Lf = int32(*(*uint16)(unsafe.Add(a, uint32(fo+lv<<(uint(lw)%32)))))
	qD = Le | Lf<<(uint(qB<<(uint(lw)%32)+2)%32)&196608
	goto co
hG:
	if uint32(qq) < 4097 {
		goto hF
	}
	qr = 64
	goto hH
hI:
	qz = qy + qw
	if uint32(fn) <= uint32(qz) {
		bO = qu
		goto q
	}
	Ld = int32(*(*uint16)(unsafe.Add(a, uint32(fo+qz<<1))))
	qD = Ld
	goto co
g8:
	qE = La + bO<<2
	goto g9
cp:
	bP = qT + D&15
	goto r
hJ:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+44)))
	if Lh != 0 {
		goto hK
	}
	qH = 1020
hL:
	qI = qH + int32(uint32(D)>>14)
	fq = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if uint32(fq) <= uint32(qI) {
		bP = fp - 1
		goto r
	}
	qJ = 1
	qK = fp - qJ
	fr = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	Li = int32(*(*uint16)(unsafe.Add(a, uint32(fr+qI<<(uint(qJ)%32)))))
	qL = Li + int32(uint32(D)>>9)&31
	if uint32(fq) <= uint32(qL) {
		bP = qK
		goto r
	}
	lx = int32(uint32(D) >> 4)
	qM = lx & 31
	qN = int32(*(*int16)(unsafe.Add(a, uint32(fr+qL<<1))))
	qO = qN & 65535
	if 0 <= qN {
		goto hM
	}
	qQ = fp - 1
	ly = qO&32767 + (lx&24 | int32(uint32(qM)>>3))
	if uint32(fq) <= uint32(ly) {
		bP = qQ
		goto r
	}
	qR = lx & 7
	qS = qR + ly + 1
	if uint32(fq) <= uint32(qS) {
		bP = qQ
		goto r
	}
	lz = 1
	Lk = int32(*(*uint16)(unsafe.Add(a, uint32(fr+qS<<(uint(lz)%32)))))
	Ll = int32(*(*uint16)(unsafe.Add(a, uint32(fr+ly<<(uint(lz)%32)))))
	qT = Lk | Ll<<(uint(qR<<(uint(lz)%32)+2)%32)&196608
	goto cp
hK:
	if uint32(qG) < 4097 {
		goto hJ
	}
	qH = 64
	goto hL
hM:
	qP = qO + qM
	if uint32(fq) <= uint32(qP) {
		bP = qK
		goto r
	}
	Lj = int32(*(*uint16)(unsafe.Add(a, uint32(fr+qP<<1))))
	qT = Lj
	goto cp
hb:
	qU = Lg + bP<<2
	goto hc
he:
	Ln = *(*int32)(unsafe.Add(a, uint32(n)+52))
	qW = E & 63
	qX = int32(uint32(E)>>6) << 1
	Lo = *(*int32)(unsafe.Add(a, uint32(n)+40))
	Lp = int32(*(*uint16)(unsafe.Add(a, uint32(qX+Lo))))
	qY = *(*int32)(unsafe.Add(a, uint32(Ln+(qW+Lp)<<2)))
	if qY != 192 {
		dk = n
		ak = qY
		goto cj
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(t)+52))
	Lr = *(*int32)(unsafe.Add(a, uint32(t)+40))
	Ls = int32(*(*uint16)(unsafe.Add(a, uint32(Lr+qX))))
	Lt = *(*int32)(unsafe.Add(a, uint32(Lq+(qW+Ls)<<2)))
	ru = Lt
	goto hl
cq:
	bQ = rc + E&15
	goto s
hN:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+44)))
	if Lv != 0 {
		goto hO
	}
	q0 = 1020
hP:
	q1 = q0 + int32(uint32(E)>>14)
	ft = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if uint32(ft) <= uint32(q1) {
		bQ = fs - 1
		goto s
	}
	q2 = 1
	q3 = fs - q2
	fu = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	Lw = int32(*(*uint16)(unsafe.Add(a, uint32(fu+q1<<(uint(q2)%32)))))
	q4 = Lw + int32(uint32(E)>>9)&31
	if uint32(ft) <= uint32(q4) {
		bQ = q3
		goto s
	}
	lA = int32(uint32(E) >> 4)
	q5 = lA & 31
	q6 = int32(*(*int16)(unsafe.Add(a, uint32(fu+q4<<1))))
	q7 = q6 & 65535
	if 0 <= q6 {
		goto hQ
	}
	q9 = fs - 1
	lB = q7&32767 + (lA&24 | int32(uint32(q5)>>3))
	if uint32(ft) <= uint32(lB) {
		bQ = q9
		goto s
	}
	ra = lA & 7
	rb = ra + lB + 1
	if uint32(ft) <= uint32(rb) {
		bQ = q9
		goto s
	}
	lC = 1
	Ly = int32(*(*uint16)(unsafe.Add(a, uint32(fu+rb<<(uint(lC)%32)))))
	Lz = int32(*(*uint16)(unsafe.Add(a, uint32(fu+lB<<(uint(lC)%32)))))
	rc = Ly | Lz<<(uint(ra<<(uint(lC)%32)+2)%32)&196608
	goto cq
hO:
	if uint32(qZ) < 4097 {
		goto hN
	}
	q0 = 64
	goto hP
hQ:
	q8 = q7 + q5
	if uint32(ft) <= uint32(q8) {
		bQ = q3
		goto s
	}
	Lx = int32(*(*uint16)(unsafe.Add(a, uint32(fu+q8<<1))))
	rc = Lx
	goto cq
hg:
	rd = Lu + bQ<<2
	goto hh
cr:
	bR = rs + E&15
	goto t
hR:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+44)))
	if LB != 0 {
		goto hS
	}
	rg = 1020
hT:
	rh = rg + int32(uint32(E)>>14)
	fw = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if uint32(fw) <= uint32(rh) {
		bR = fv - 1
		goto t
	}
	ri = 1
	rj = fv - ri
	fx = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	LC = int32(*(*uint16)(unsafe.Add(a, uint32(fx+rh<<(uint(ri)%32)))))
	rk = LC + int32(uint32(E)>>9)&31
	if uint32(fw) <= uint32(rk) {
		bR = rj
		goto t
	}
	lD = int32(uint32(E) >> 4)
	rl = lD & 31
	rm = int32(*(*int16)(unsafe.Add(a, uint32(fx+rk<<1))))
	rn = rm & 65535
	if 0 <= rm {
		goto hU
	}
	rp = fv - 1
	lE = rn&32767 + (lD&24 | int32(uint32(rl)>>3))
	if uint32(fw) <= uint32(lE) {
		bR = rp
		goto t
	}
	rq = lD & 7
	rr = rq + lE + 1
	if uint32(fw) <= uint32(rr) {
		bR = rp
		goto t
	}
	lF = 1
	LE = int32(*(*uint16)(unsafe.Add(a, uint32(fx+rr<<(uint(lF)%32)))))
	LF = int32(*(*uint16)(unsafe.Add(a, uint32(fx+lE<<(uint(lF)%32)))))
	rs = LE | LF<<(uint(rq<<(uint(lF)%32)+2)%32)&196608
	goto cr
hS:
	if uint32(rf) < 4097 {
		goto hR
	}
	rg = 64
	goto hT
hU:
	ro = rn + rl
	if uint32(fw) <= uint32(ro) {
		bR = rj
		goto t
	}
	LD = int32(*(*uint16)(unsafe.Add(a, uint32(fx+ro<<1))))
	rs = LD
	goto cr
hj:
	rt = LA + bR<<2
	goto hk
hn:
	o = dl - 193
	goto I
ho:
	if rw != 6 {
		o = rv
		goto I
	}
	rx = int32(uint32(dl) >> 13)
	LH = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if uint32(LH) <= uint32(rx) {
		o = -196608
		goto I
	}
	LI = *(*int32)(unsafe.Add(a, uint32(dj)))
	LJ = *(*int32)(unsafe.Add(a, uint32(LI+rx<<3)+4))
	o = LJ
	goto I
hp:
	lH = -195323
	goto ck
a8:
	hS = bf & 15
	if uint32(bf&255) < 192 {
		goto cs
	}
	if hS != 8 {
		goto cs
	}
	ac = ab
	ad = 1
	ae = 1
	af = h
	goto e
hr:
	if rA != 6 {
		goto a8
	}
	rB = int32(uint32(dm) >> 13)
	LM = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if uint32(LM) <= uint32(rB) {
		u = -196608
		goto a7
	}
	LN = *(*int32)(unsafe.Add(a, uint32(dk)))
	LO = *(*int32)(unsafe.Add(a, uint32(LN+rB<<3)+4))
	u = LO
	goto a7
hs:
	lJ = -195323
	goto cl
ht:
	rF = int32(uint32(o) >> 24)
	LR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(LR) <= uint32(rF) {
		fy = o
		goto P
	}
	LS = *(*int32)(unsafe.Add(a, uint32(al)))
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(LS+rF))))
	rH = 0
	if base.B2i32(rG == rH)&base.B2i32(2 <= uint32(o)) == rH {
		goto hV
	}
	LT = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if uint32(LT) <= uint32(o) {
		fy = o
		goto P
	}
	rI = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if rI == 0 {
		fy = o
		goto P
	}
	LU = *(*int32)(unsafe.Add(a, uint32(al)+12))
	lK = LU
	rJ = rI << 2
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = *(*int32)(unsafe.Add(a, uint32(lK)))
	if uint32(rK) <= uint32(o|65535) {
		goto hX
	}
	fy = rK<<24 + o
P:
	rN = fy
hY:
	rO = int32(uint32(u) >> 24)
	LV = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(LV) <= uint32(rO) {
		fz = u
		goto Q
	}
	LW = *(*int32)(unsafe.Add(a, uint32(al)))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(LW+rO))))
	rQ = 0
	if base.B2i32(rP == rQ)&base.B2i32(2 <= uint32(u)) == rQ {
		goto hZ
	}
	LX = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if uint32(LX) <= uint32(u) {
		fz = u
		goto Q
	}
	rR = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if rR == 0 {
		fz = u
		goto Q
	}
	LY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	lL = LY
	rS = rR << 2
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rT = *(*int32)(unsafe.Add(a, uint32(lL)))
	if uint32(rT) <= uint32(u|65535) {
		goto h1
	}
	fz = rT<<24 + u
Q:
	rW = fz
h2:
	rX = rN
	rY = rW
	goto hu
hV:
	rN = o&16777215 | rG<<24
	goto hY
hX:
	rL = 4
	rM = rJ - rL
	if rM != 0 {
		lK = lK + rL
		rJ = rM
		goto hW
	}
	fy = o
	goto P
hZ:
	rW = u&16777215 | rP<<24
	goto h2
h1:
	rU = 4
	rV = rS - rU
	if rV != 0 {
		lL = lL + rU
		rS = rV
		goto h0
	}
	fz = u
	goto Q
hv:
	rZ = -1
	goto hw
cs:
	hT = ak & 15
	if uint32(ak&255) < 192 {
		goto h3
	}
	if hT == 8 {
		ac = ab
		ad = 1
		ae = 1
		af = h
		goto e
	}
h3:
	if base.B2i32(dh == 0)|base.B2i32(uint32(ab&255) < 192)|base.B2i32(ab&15 != 10) != 0 {
		goto f
	}
	if 192 <= uint32(bf&255) {
		goto h4
	}
	if uint32(ak&255) <= 191 {
		goto f
	}
	if hT != 10 {
		goto ct
	}
	if ak&3840 != 0 {
		goto ct
	}
	ac = ab
	ad = 1
	ae = 1
	af = h
	goto e
h5:
	r2 = 1
	r3 = base.B2i32(hT == 10)
	if r3&base.B2i32(ak&3840 == 0) != 0 {
		goto h6
	}
	if base.B2i32(hS == 10)^r3 != 0 {
		ac = ab
		ad = r2
		ae = 1
		af = h
		goto e
	}
	goto f
ct:
	r1 = 1
	if hT == 10 {
		ac = ab
		ad = r1
		ae = r1
		af = h
		goto e
	}
	goto f
cu:
	if 191 < uint32(ak&255) {
		goto h5
	}
	r0 = 1
	if hS == 10 {
		ac = ab
		ad = r0
		ae = r0
		af = h
		goto e
	}
	goto f
h4:
	if hS != 10 {
		goto cu
	}
	if bf&3840 != 0 {
		goto cu
	}
	ac = ab
	ad = 1
	ae = 1
	af = h
	goto e
h6:
	ac = ab
	ad = r2
	ae = 1
	af = h
	goto e
fu:
	r7 = 120
	goto fv
fw:
	r9 = cD
	goto fx
fy:
	if 10 < uint32(cD) {
		goto h7
	}
	sa = d + 348
h8:
	L0 = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if 10 < uint32(cD) {
		goto h9
	}
	sb = ax
ia:
	hZ = r8
	sl = sa
	fC = sb
	goto fI
h7:
	sa = r6
	goto h8
h9:
	sb = L0
	goto ia
R:
	*(*int32)(unsafe.Add(a, uint32(ax)+80)) = hV
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(ax))) = hY
	goto a1
cv:
	sk = ay << 3
	if sk == 0 {
		hY = hX
		goto R
	}
	base.MemoryCopy(m, hX, ax, sk)
	hY = hX
	goto R
fH:
	si = lQ << 3
	if si != 0 {
		goto ib
	}
ic:
	*(*int32)(unsafe.Add(a, uint32(ax)+80)) = lQ
	sj = lR << 3
	if base.B2i32(536870911 < uint32(ay))|base.B2i32(2147483645 <= uint32(sj)) == 0 {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(fA)+12)) = sj
	*(*int32)(unsafe.Add(a, uint32(fA)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fA+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	dn = lQ
	goto fA
fB:
	fB = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dn)) % 32))
	goto fC
fE:
	lR = sc
	goto fF
fG:
	if ay == hV {
		goto a1
	}
	if 536870910 < uint32(fB) {
		goto a9
	}
	do = hV << 3
	if 2147483644 < uint32(do) {
		goto a9
	}
	if uint32(ay) < 11 {
		goto ie
	}
	if 536870911 < uint32(ay) {
		goto a9
	}
	if uint32(lR<<3) < 2147483645 {
		goto ig
	}
a9:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn193(m, 4, do)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ih:
	m.StepsLeft = b - 1
	sh = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if sh != 0 {
		hX = sh
		goto cv
	}
	goto S
ig:
	if do == 0 {
		goto ii
	}
	m.StepsLeft = b - 1
	sg = Fn1064(m, hW, do)
	a = m.M
	b = m.StepsLeft
	if sg == 0 {
		goto S
	}
	hY = sg
	goto R
ie:
	if do == 0 {
		goto ih
	}
	m.StepsLeft = b - 1
	sd = Fn1061(m, do)
	a = m.M
	b = m.StepsLeft
	if sd == 0 {
		goto S
	}
	hX = sd
	goto cv
ii:
	se = 0
	m.StepsLeft = b - 1
	sf = Fn10868(m, 4, se)
	a = m.M
	b = m.StepsLeft
	if sf == se {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, hW)
	a = m.M
	b = m.StepsLeft
	hY = sf
	goto R
ib:
	base.MemoryCopy(m, ax, hW, si)
	goto ic
id:
	m.StepsLeft = b - 1
	Fn1062(m, hW)
	a = m.M
	b = m.StepsLeft
	goto a1
fJ:
	sn = 120
	goto fK
fL:
	sp = dp
	goto fM
fN:
	if 10 < uint32(dp) {
		goto ij
	}
	sq = d + 556
ik:
	Mb = *(*int32)(unsafe.Add(a, uint32(d)+476))
	if 10 < uint32(dp) {
		goto il
	}
	sr = aw
im:
	h4 = so
	sB = sq
	fF = sr
	goto fX
ij:
	sq = r5
	goto ik
il:
	sr = Mb
	goto im
T:
	*(*int32)(unsafe.Add(a, uint32(aw)+80)) = h0
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(aw))) = h3
	goto a2
cw:
	sA = az << 3
	if sA == 0 {
		h3 = h2
		goto T
	}
	base.MemoryCopy(m, h2, aw, sA)
	h3 = h2
	goto T
fW:
	sy = lS << 3
	if sy != 0 {
		goto in
	}
io:
	*(*int32)(unsafe.Add(a, uint32(aw)+80)) = lS
	sz = lT << 3
	if base.B2i32(536870911 < uint32(az))|base.B2i32(2147483645 <= uint32(sz)) == 0 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = sz
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fD+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	dq = lS
	goto fP
fQ:
	fE = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dq)) % 32))
	goto fR
fT:
	lT = ss
	goto fU
fV:
	if az == h0 {
		goto a2
	}
	if 536870910 < uint32(fE) {
		goto ba
	}
	dr = h0 << 3
	if 2147483644 < uint32(dr) {
		goto ba
	}
	if uint32(az) < 11 {
		goto iq
	}
	if 536870911 < uint32(az) {
		goto ba
	}
	if uint32(lT<<3) < 2147483645 {
		goto ir
	}
ba:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn193(m, 4, dr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
is:
	m.StepsLeft = b - 1
	sx = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if sx != 0 {
		h2 = sx
		goto cw
	}
	goto U
ir:
	if dr == 0 {
		goto it
	}
	m.StepsLeft = b - 1
	sw = Fn1064(m, h1, dr)
	a = m.M
	b = m.StepsLeft
	if sw == 0 {
		goto U
	}
	h3 = sw
	goto T
iq:
	if dr == 0 {
		goto is
	}
	m.StepsLeft = b - 1
	st = Fn1061(m, dr)
	a = m.M
	b = m.StepsLeft
	if st == 0 {
		goto U
	}
	h2 = st
	goto cw
it:
	su = 0
	m.StepsLeft = b - 1
	sv = Fn10868(m, 4, su)
	a = m.M
	b = m.StepsLeft
	if sv == su {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, h1)
	a = m.M
	b = m.StepsLeft
	h3 = sv
	goto T
in:
	base.MemoryCopy(m, aw, h1, sy)
	goto io
ip:
	m.StepsLeft = b - 1
	Fn1062(m, h1)
	a = m.M
	b = m.StepsLeft
	goto a2
fY:
	sF = cE | -16777216
	goto f1
fZ:
	sE = aA << 24
	goto f0
f2:
	if aA&65504 != 0 {
		goto iu
	}
	sG = 0
iv:
	if sG == 0 {
		goto iw
	}
	v = aA & 32767
	goto f3
iu:
	sG = aA & 1073676288
	goto iv
iw:
	sH = base.B2i32(aA == 1)
	if lO&sH != 0 {
		ds = -195323
		h5 = cE
		goto cf
	}
	if aA == 1 {
		goto ix
	}
	sI = 1
iy:
	fS = sI
	fT = sH
	fU = cE
	goto N
ix:
	sI = -195323
	goto iy
f4:
	fS = sJ
	fT = 1
	fU = v
	goto N
f5:
	Mi = *(*int32)(unsafe.Add(a, uint32(n)+52))
	sK = v & 63
	sL = int32(uint32(v)>>6) << 1
	Mj = *(*int32)(unsafe.Add(a, uint32(n)+40))
	Mk = int32(*(*uint16)(unsafe.Add(a, uint32(sL+Mj))))
	sM = *(*int32)(unsafe.Add(a, uint32(Mi+(sK+Mk)<<2)))
	if sM != 192 {
		bg = sM
		goto a3
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(t)+52))
	Mm = *(*int32)(unsafe.Add(a, uint32(t)+40))
	Mn = int32(*(*uint16)(unsafe.Add(a, uint32(Mm+sL))))
	Mo = *(*int32)(unsafe.Add(a, uint32(Ml+(sK+Mn)<<2)))
	bg = Mo
	goto a3
cx:
	bS = s0 + v&15
	goto k
iz:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if Mq != 0 {
		goto iA
	}
	sO = 1020
iB:
	sP = sO + int32(uint32(v)>>14)
	fH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(fH) <= uint32(sP) {
		bS = fG - 1
		goto k
	}
	sQ = 1
	sR = fG - sQ
	fI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Mr = int32(*(*uint16)(unsafe.Add(a, uint32(fI+sP<<(uint(sQ)%32)))))
	sS = Mr + int32(uint32(v)>>9)&31
	if uint32(fH) <= uint32(sS) {
		bS = sR
		goto k
	}
	lU = int32(uint32(v) >> 4)
	sT = lU & 31
	sU = int32(*(*int16)(unsafe.Add(a, uint32(fI+sS<<1))))
	sV = sU & 65535
	if 0 <= sU {
		goto iC
	}
	sX = fG - 1
	lV = sV&32767 + (lU&24 | int32(uint32(sT)>>3))
	if uint32(fH) <= uint32(lV) {
		bS = sX
		goto k
	}
	sY = lU & 7
	sZ = sY + lV + 1
	if uint32(fH) <= uint32(sZ) {
		bS = sX
		goto k
	}
	lW = 1
	Mt = int32(*(*uint16)(unsafe.Add(a, uint32(fI+sZ<<(uint(lW)%32)))))
	Mu = int32(*(*uint16)(unsafe.Add(a, uint32(fI+lV<<(uint(lW)%32)))))
	s0 = Mt | Mu<<(uint(sY<<(uint(lW)%32)+2)%32)&196608
	goto cx
iA:
	if uint32(sN) < 4097 {
		goto iz
	}
	sO = 64
	goto iB
iC:
	sW = sV + sT
	if uint32(fH) <= uint32(sW) {
		bS = sR
		goto k
	}
	Ms = int32(*(*uint16)(unsafe.Add(a, uint32(fI+sW<<1))))
	s0 = Ms
	goto cx
f7:
	s1 = Mp + bS<<2
	goto f8
cy:
	bT = tg + v&15
	goto l
iD:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+44)))
	if Mw != 0 {
		goto iE
	}
	s4 = 1020
iF:
	s5 = s4 + int32(uint32(v)>>14)
	fK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(fK) <= uint32(s5) {
		bT = fJ - 1
		goto l
	}
	s6 = 1
	s7 = fJ - s6
	fL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Mx = int32(*(*uint16)(unsafe.Add(a, uint32(fL+s5<<(uint(s6)%32)))))
	s8 = Mx + int32(uint32(v)>>9)&31
	if uint32(fK) <= uint32(s8) {
		bT = s7
		goto l
	}
	lX = int32(uint32(v) >> 4)
	s9 = lX & 31
	ta = int32(*(*int16)(unsafe.Add(a, uint32(fL+s8<<1))))
	tb = ta & 65535
	if 0 <= ta {
		goto iG
	}
	td = fJ - 1
	lY = tb&32767 + (lX&24 | int32(uint32(s9)>>3))
	if uint32(fK) <= uint32(lY) {
		bT = td
		goto l
	}
	te = lX & 7
	tf = te + lY + 1
	if uint32(fK) <= uint32(tf) {
		bT = td
		goto l
	}
	lZ = 1
	Mz = int32(*(*uint16)(unsafe.Add(a, uint32(fL+tf<<(uint(lZ)%32)))))
	MA = int32(*(*uint16)(unsafe.Add(a, uint32(fL+lY<<(uint(lZ)%32)))))
	tg = Mz | MA<<(uint(te<<(uint(lZ)%32)+2)%32)&196608
	goto cy
iE:
	if uint32(s3) < 4097 {
		goto iD
	}
	s4 = 64
	goto iF
iG:
	tc = tb + s9
	if uint32(fK) <= uint32(tc) {
		bT = s7
		goto l
	}
	My = int32(*(*uint16)(unsafe.Add(a, uint32(fL+tc<<1))))
	tg = My
	goto cy
ga:
	th = Mv + bT<<2
	goto gb
gc:
	MC = *(*int32)(unsafe.Add(a, uint32(n)+52))
	ti = K & 63
	tj = int32(uint32(K)>>6) << 1
	MD = *(*int32)(unsafe.Add(a, uint32(n)+40))
	ME = int32(*(*uint16)(unsafe.Add(a, uint32(tj+MD))))
	tk = *(*int32)(unsafe.Add(a, uint32(MC+(ti+ME)<<2)))
	if tk != 192 {
		cF = tk
		goto O
	}
	MF = *(*int32)(unsafe.Add(a, uint32(t)+52))
	MG = *(*int32)(unsafe.Add(a, uint32(t)+40))
	MH = int32(*(*uint16)(unsafe.Add(a, uint32(MG+tj))))
	MI = *(*int32)(unsafe.Add(a, uint32(MF+(ti+MH)<<2)))
	cF = MI
	goto O
cz:
	bU = ty + K&15
	goto m
iH:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if MK != 0 {
		goto iI
	}
	tm = 1020
iJ:
	tn = tm + int32(uint32(K)>>14)
	fN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(fN) <= uint32(tn) {
		bU = fM - 1
		goto m
	}
	to = 1
	tp = fM - to
	fO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ML = int32(*(*uint16)(unsafe.Add(a, uint32(fO+tn<<(uint(to)%32)))))
	tq = ML + int32(uint32(K)>>9)&31
	if uint32(fN) <= uint32(tq) {
		bU = tp
		goto m
	}
	l5 = int32(uint32(K) >> 4)
	tr = l5 & 31
	ts = int32(*(*int16)(unsafe.Add(a, uint32(fO+tq<<1))))
	tt = ts & 65535
	if 0 <= ts {
		goto iK
	}
	tv = fM - 1
	l6 = tt&32767 + (l5&24 | int32(uint32(tr)>>3))
	if uint32(fN) <= uint32(l6) {
		bU = tv
		goto m
	}
	tw = l5 & 7
	tx = tw + l6 + 1
	if uint32(fN) <= uint32(tx) {
		bU = tv
		goto m
	}
	l7 = 1
	MN = int32(*(*uint16)(unsafe.Add(a, uint32(fO+tx<<(uint(l7)%32)))))
	MO = int32(*(*uint16)(unsafe.Add(a, uint32(fO+l6<<(uint(l7)%32)))))
	ty = MN | MO<<(uint(tw<<(uint(l7)%32)+2)%32)&196608
	goto cz
iI:
	if uint32(tl) < 4097 {
		goto iH
	}
	tm = 64
	goto iJ
iK:
	tu = tt + tr
	if uint32(fN) <= uint32(tu) {
		bU = tp
		goto m
	}
	MM = int32(*(*uint16)(unsafe.Add(a, uint32(fO+tu<<1))))
	ty = MM
	goto cz
ge:
	tz = MJ + bU<<2
	goto gf
cA:
	bV = tO + K&15
	goto n
iL:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+44)))
	if MQ != 0 {
		goto iM
	}
	tC = 1020
iN:
	tD = tC + int32(uint32(K)>>14)
	fQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(fQ) <= uint32(tD) {
		bV = fP - 1
		goto n
	}
	tE = 1
	tF = fP - tE
	fR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	MR = int32(*(*uint16)(unsafe.Add(a, uint32(fR+tD<<(uint(tE)%32)))))
	tG = MR + int32(uint32(K)>>9)&31
	if uint32(fQ) <= uint32(tG) {
		bV = tF
		goto n
	}
	l8 = int32(uint32(K) >> 4)
	tH = l8 & 31
	tI = int32(*(*int16)(unsafe.Add(a, uint32(fR+tG<<1))))
	tJ = tI & 65535
	if 0 <= tI {
		goto iO
	}
	tL = fP - 1
	l9 = tJ&32767 + (l8&24 | int32(uint32(tH)>>3))
	if uint32(fQ) <= uint32(l9) {
		bV = tL
		goto n
	}
	tM = l8 & 7
	tN = tM + l9 + 1
	if uint32(fQ) <= uint32(tN) {
		bV = tL
		goto n
	}
	ma = 1
	MT = int32(*(*uint16)(unsafe.Add(a, uint32(fR+tN<<(uint(ma)%32)))))
	MU = int32(*(*uint16)(unsafe.Add(a, uint32(fR+l9<<(uint(ma)%32)))))
	tO = MT | MU<<(uint(tM<<(uint(ma)%32)+2)%32)&196608
	goto cA
iM:
	if uint32(tB) < 4097 {
		goto iL
	}
	tC = 64
	goto iN
iO:
	tK = tJ + tH
	if uint32(fQ) <= uint32(tK) {
		bV = tF
		goto n
	}
	MS = int32(*(*uint16)(unsafe.Add(a, uint32(fR+tK<<1))))
	tO = MS
	goto cA
gh:
	tP = MP + bV<<2
	goto gi
V:
	if aa&1024 == 0 {
		goto bb
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	iR = *(*int32)(unsafe.Add(a, uint32(d)+144))
	N9 = base.B2i32(8 < uint32(iR))
	if 8 < uint32(iR) {
		goto iP
	}
	iS = d + 80
iQ:
	Oa = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if 8 < uint32(iR) {
		goto iR
	}
	w4 = iR
iS:
	d0 = iS + w4<<3
	Ob = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iT = 8
	iU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	Oc = base.B2i32(uint32(iT) < uint32(iU))
	if uint32(iT) < uint32(iU) {
		goto iT
	}
	iV = d + iT
iU:
	Od = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(iT) < uint32(iU) {
		goto iV
	}
	w5 = iU
iW:
	d1 = iV + w5<<3
	if iG == 0 {
		goto iX
	}
	cN = iV
	xe = iS
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Og = base.B2i32(cN == d1)
	if cN == d1 {
		goto iY
	}
	xf = 8
iZ:
	xg = cN + xf
	if cN == d1 {
		goto i0
	}
	xh = cN
i1:
	JN = *(*int64)(unsafe.Add(a, uint32(xh)))
	xi = base.I32_wrap_i64(int64(uint64(JN)>>16)) & 65535
	if xi == 0 {
		cN = xg
		goto cB
	}
	d3 = xe
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oh = base.B2i32(d3 == d0)
	if d3 == d0 {
		goto i3
	}
	xj = 8
i4:
	xk = d3 + xj
	if d3 == d0 {
		goto i5
	}
	xl = d3
i6:
	JO = *(*int64)(unsafe.Add(a, uint32(xl)))
	if JO&4294901760 == 0 {
		d3 = xk
		goto i2
	}
	xm = 49152
	iY = base.I32_wrap_i64(JN) & xm
	iZ = base.I32_wrap_i64(JO) & xm
	if iY == iZ {
		goto i7
	}
	Oi = base.B2i32(uint32(iY) < uint32(iZ))
	if uint32(iY) < uint32(iZ) {
		goto i8
	}
	xn = 1
i9:
	if aa&256 == 0 {
		B = xn
		goto a
	}
	if uint32(iY) < uint32(iZ) {
		goto ja
	}
	xo = -1
jb:
	B = xo
	goto a
g:
	if uint32(cL) < uint32(cK) {
		goto jc
	}
	w3 = 1
jd:
	B = w3
	goto a
u:
	wV = int32(uint32(T) >> 24)
	if uint32(wx) <= uint32(wV) {
		cK = T
		cL = am
		goto g
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(N5+wV))))
	wX = 0
	if base.B2i32(wW == wX)&base.B2i32(2 <= uint32(T)) == wX {
		goto je
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if uint32(N6) <= uint32(T) {
		cK = T
		cL = am
		goto g
	}
	wY = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if wY == 0 {
		cK = T
		cL = am
		goto g
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	wZ = wY << 2
	mH = N7
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(mH)))
	if uint32(w0) <= uint32(T|65535) {
		goto jg
	}
	cK = w0<<24 + T
	cL = am
	goto g
jh:
	N3 = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if uint32(N3) <= uint32(L) {
		am = L
		goto u
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if wQ == 0 {
		am = L
		goto u
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	mG = N4
	wR = wQ << 2
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wS = *(*int32)(unsafe.Add(a, uint32(mG)))
	if uint32(wS) <= uint32(L|65535) {
		goto jj
	}
	am = wS<<24 + L
	goto u
jk:
	cH = wA
	cI = wB
	bZ = wz
	gd = mz
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = cH + gd<<3
	dW = cH
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NW = base.B2i32(dW == ge)
	if dW == ge {
		goto jn
	}
	wD = 8
jo:
	iN = dW + wD
	if dW == ge {
		goto jp
	}
	wE = dW
jq:
	NX = *(*int32)(unsafe.Add(a, uint32(wE)+4))
	if 33554431 < uint32(NX-1) {
		dW = iN
		goto jm
	}
	wF = int32(uint32(ge-iN) >> 3)
	mA = gd + (wF ^ -1)
	if uint32(mA) <= uint32(gd) {
		goto jr
	}
	hH = gd
	hI = mA
	goto b3
js:
	if uint32(iL) < uint32(my) {
		goto jt
	}
	wC = 1
ju:
	B = wC
	goto a
jv:
	NQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	NR = base.B2i32(8 < uint32(bY))
	if 8 < uint32(bY) {
		goto jw
	}
	mz = bY
jx:
	if mz == 0 {
		goto V
	}
	NS = *(*int32)(unsafe.Add(a, uint32(d)+84))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+144))
	NT = base.B2i32(8 < uint32(iM))
	if 8 < uint32(iM) {
		goto jy
	}
	wz = iM
jz:
	NU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 8 < uint32(bY) {
		goto jA
	}
	wA = d + 8
jB:
	NV = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 8 < uint32(iM) {
		goto jC
	}
	wB = d + 80
jD:
	goto jk
jE:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if aJ == 0 {
		cK = T
		cL = L
		goto g
	}
	ww = int32(uint32(L) >> 24)
	wx = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if uint32(wx) <= uint32(ww) {
		am = L
		goto u
	}
	NP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(NP+ww))))
	if base.B2i32(wy == 0)&base.B2i32(2 <= uint32(L)) != 0 {
		goto jh
	}
	am = L&16777215 | wy<<24
	goto u
jF:
	wn = 7
	iF = aa & wn
	if iF != wn {
		goto jG
	}
	wo = iF
jH:
	if uint32(iF) < 4 {
		goto jI
	}
	iG = wo
jJ:
	if iG == 0 {
		goto V
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aa&2048 != 0 {
		goto jv
	}
	NH = *(*int32)(unsafe.Add(a, uint32(d)+80))
	iH = *(*int32)(unsafe.Add(a, uint32(d)+144))
	NI = base.B2i32(8 < uint32(iH))
	if 8 < uint32(iH) {
		goto jK
	}
	gb = d + 80
jL:
	NJ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if 8 < uint32(iH) {
		goto jM
	}
	iI = iH
jN:
	NK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iJ = 8
	NL = base.B2i32(uint32(iJ) < uint32(bY))
	if uint32(iJ) < uint32(bY) {
		goto jO
	}
	gc = d + iJ
jP:
	NM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(iJ) < uint32(bY) {
		goto jQ
	}
	iK = bY
jR:
	wp = gb
	cG = gc
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NN = base.B2i32(cG == gc+iK<<3)
	if cG == gc+iK<<3 {
		goto jS
	}
	wq = 8
jT:
	wr = cG + wq
	if cG == gc+iK<<3 {
		goto jU
	}
	ws = cG
jV:
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(ws)+2)))
	if iL == 0 {
		cG = wr
		goto cC
	}
	dV = wp
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NO = base.B2i32(dV == gb+iI<<3)
	if dV == gb+iI<<3 {
		goto jX
	}
	wt = 8
jY:
	wu = dV + wt
	if dV == gb+iI<<3 {
		goto jZ
	}
	wv = dV
j0:
	my = int32(*(*uint16)(unsafe.Add(a, uint32(wv)+2)))
	if my == 0 {
		dV = wu
		goto jW
	}
	if my != iL {
		goto js
	}
	if iL != 256 {
		wp = wu
		cG = wr
		goto cC
	}
	goto V
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	kW = Fn260(m, d+360)
	a = m.M
	b = m.StepsLeft
	JI = int64(uint64(kW) >> 32)
	vc = base.I32_wrap_i64(JI)
	if base.B2i32(uint32(vc) < uint32(ba))&base.B2i32(144115192370823168 <= uint64(kW)) == 0 {
		goto j1
	}
	vu = d + 80
	dM = *(*int32)(unsafe.Add(a, uint32(d)+144))
	Nq = base.B2i32(8 < uint32(dM))
	if 8 < uint32(dM) {
		goto j2
	}
	vv = 64
j3:
	vw = *(*int32)(unsafe.Add(a, uint32(vu+vv)))
	if 8 < uint32(dM) {
		goto j4
	}
	vx = 8
j5:
	if vw != vx {
		goto j6
	}
	bm = d + 80
	Ns = m.G0
	f5 = Ns - 16
	m.G0 = f5
	mp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bm)+64))
	if 8 < uint32(aG) {
		goto j7
	}
	dN = aG
j8:
	if dN == -1 {
		goto cD
	}
	if dN != 0 {
		goto j9
	}
	f6 = 0
ka:
	if f6 == -1 {
		goto cD
	}
	it = f6 + 1
	if uint32(it) < uint32(dN) {
		goto kb
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bm)))
	vA = 8
	if uint32(aG) <= uint32(vA) {
		goto kc
	}
	mq = aG
kd:
	if 8 <= uint32(f6) {
		goto ke
	}
	if 9 <= uint32(aG) {
		goto kf
	}
bd:
	m.G0 = f5 + 16
	Nt = *(*int32)(unsafe.Add(a, uint32(d)+84))
	Nu = *(*int32)(unsafe.Add(a, uint32(d)+80))
	vJ = bW
	vK = Nt
	vL = Nu
kg:
	*(*int64)(unsafe.Add(a, uint32(vL+vK<<3))) = kW & -4294967296
	mr = vJ
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = Nv + 1
	m.StepsLeft = b - 1
	kX = Fn260(m, d+360)
	a = m.M
	b = m.StepsLeft
	JJ = int64(uint64(kX) >> 32)
	if base.B2i32(JJ == 0) == 0 {
		goto ki
	}
kj:
	vN = d + 80
	dP = *(*int32)(unsafe.Add(a, uint32(d)+144))
	Nw = base.B2i32(8 < uint32(dP))
	if 8 < uint32(dP) {
		goto kk
	}
	vO = 64
kl:
	vP = *(*int32)(unsafe.Add(a, uint32(vN+vO)))
	if 8 < uint32(dP) {
		goto km
	}
	vQ = 8
kn:
	if vP != vQ {
		goto ko
	}
	bn = d + 80
	Ny = m.G0
	f7 = Ny - 16
	m.G0 = f7
	ms = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if 8 < uint32(aH) {
		goto kp
	}
	dQ = aH
kq:
	if dQ == -1 {
		goto cE
	}
	if dQ != 0 {
		goto kr
	}
	f8 = 0
ks:
	if f8 == -1 {
		goto cE
	}
	ix = f8 + 1
	if uint32(ix) < uint32(dQ) {
		goto kt
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bn)))
	vT = 8
	if uint32(aH) <= uint32(vT) {
		goto ku
	}
	mt = aH
kv:
	if 8 <= uint32(f8) {
		goto kw
	}
	if 9 <= uint32(aH) {
		goto kx
	}
be:
	m.G0 = f7 + 16
	Nz = *(*int32)(unsafe.Add(a, uint32(d)+84))
	NA = *(*int32)(unsafe.Add(a, uint32(d)+80))
	v2 = bW
	v3 = Nz
	v4 = NA
ky:
	*(*int64)(unsafe.Add(a, uint32(v4+v3<<3))) = kX & -4294967296
	mr = v2
	goto kh
eV:
	dt = 8
	tX = d + dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+72))
	MX = base.B2i32(uint32(dt) < uint32(du))
	if uint32(dt) < uint32(du) {
		goto kz
	}
	tY = 64
kA:
	tZ = *(*int32)(unsafe.Add(a, uint32(tX+tY)))
	if uint32(dt) < uint32(du) {
		goto kB
	}
	t0 = 8
kC:
	if tZ != t0 {
		goto kD
	}
	t3 = 8
	bh = d + t3
	MZ = m.G0
	fV = MZ - 16
	m.G0 = fV
	mb = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bh)+64))
	if uint32(t3) < uint32(aB) {
		goto kE
	}
	dv = aB
kF:
	if dv == -1 {
		goto cF
	}
	if dv != 0 {
		goto kG
	}
	fW = 0
kH:
	if fW == -1 {
		goto cF
	}
	h8 = fW + 1
	if uint32(h8) < uint32(dv) {
		goto kI
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	t4 = 8
	if uint32(aB) <= uint32(t4) {
		goto kJ
	}
	mc = aB
kK:
	if 8 <= uint32(fW) {
		goto kL
	}
	if 9 <= uint32(aB) {
		goto kM
	}
bf:
	m.G0 = fV + 16
	M0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	M1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	md = bX
	ud = M0
	ue = M1
kN:
	*(*int64)(unsafe.Add(a, uint32(ue+ud<<3))) = kU
	M2 = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(md))) = M2 + 1
	if JG == 0 {
		goto b8
	}
	L = tW
	vb = tV
	goto bc
kz:
	tY = 4
	goto kA
kB:
	t0 = du
	goto kC
kD:
	if uint32(dt) < uint32(du) {
		goto kO
	}
	t1 = h7
kP:
	MY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dt) < uint32(du) {
		goto kQ
	}
	t2 = tX
kR:
	md = t1
	ud = tZ
	ue = t2
	goto kN
kO:
	t1 = bX
	goto kP
kQ:
	t2 = MY
	goto kR
W:
	*(*int32)(unsafe.Add(a, uint32(bh)+64)) = h8
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bh))) = ib
	goto bf
cG:
	uc = aB << 3
	if uc == 0 {
		ib = ia
		goto W
	}
	base.MemoryCopy(m, ia, bh, uc)
	ib = ia
	goto W
kM:
	ua = mb << 3
	if ua != 0 {
		goto kS
	}
kT:
	*(*int32)(unsafe.Add(a, uint32(bh)+64)) = mb
	ub = mc << 3
	if base.B2i32(536870911 < uint32(aB))|base.B2i32(2147483641 <= uint32(ub)) == 0 {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = ub
	*(*int32)(unsafe.Add(a, uint32(fV)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fV+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kI:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kE:
	dv = mb
	goto kF
kG:
	fW = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dv)) % 32))
	goto kH
kJ:
	mc = t4
	goto kK
kL:
	if aB == h8 {
		goto bf
	}
	if 536870910 < uint32(fW) {
		goto bg
	}
	dw = h8 << 3
	if 2147483640 < uint32(dw) {
		goto bg
	}
	if uint32(aB) < 9 {
		goto kV
	}
	if 536870911 < uint32(aB) {
		goto bg
	}
	if uint32(mc<<3) < 2147483641 {
		goto kW
	}
bg:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn193(m, 8, dw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kX:
	m.StepsLeft = b - 1
	t9 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if t9 != 0 {
		ia = t9
		goto cG
	}
	goto X
kW:
	if dw == 0 {
		goto kY
	}
	m.StepsLeft = b - 1
	t8 = Fn1064(m, h9, dw)
	a = m.M
	b = m.StepsLeft
	if t8 == 0 {
		goto X
	}
	ib = t8
	goto W
kV:
	if dw == 0 {
		goto kX
	}
	m.StepsLeft = b - 1
	t5 = Fn1061(m, dw)
	a = m.M
	b = m.StepsLeft
	if t5 == 0 {
		goto X
	}
	ia = t5
	goto cG
kY:
	t6 = 0
	m.StepsLeft = b - 1
	t7 = Fn10868(m, 8, t6)
	a = m.M
	b = m.StepsLeft
	if t7 == t6 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, h9)
	a = m.M
	b = m.StepsLeft
	ib = t7
	goto W
kS:
	base.MemoryCopy(m, bh, h9, ua)
	goto kT
kU:
	m.StepsLeft = b - 1
	Fn1062(m, h9)
	a = m.M
	b = m.StepsLeft
	goto bf
eW:
	ug = 4
	goto eX
eY:
	ui = dy
	goto eZ
e0:
	M4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dx) < uint32(dy) {
		goto kZ
	}
	uj = uf
k0:
	if uint32(dx) < uint32(dy) {
		goto k1
	}
	uk = h7
k2:
	uv = uj
	uw = uh
	ux = uk
	goto fa
kZ:
	uj = M4
	goto k0
k1:
	uk = bX
	goto k2
Y:
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = ic
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(bi))) = ig
	goto aZ
cH:
	uu = aC << 3
	if uu == 0 {
		ig = ie
		goto Y
	}
	base.MemoryCopy(m, ie, bi, uu)
	ig = ie
	goto Y
e9:
	us = me << 3
	if us != 0 {
		goto k3
	}
k4:
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = me
	ut = mf << 3
	if base.B2i32(536870911 < uint32(aC))|base.B2i32(2147483641 <= uint32(ut)) == 0 {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = ut
	*(*int32)(unsafe.Add(a, uint32(fX)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fX+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	dz = me
	goto e2
e3:
	fY = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dz)) % 32))
	goto e4
e6:
	mf = um
	goto e7
e8:
	if aC == ic {
		goto aZ
	}
	if 536870910 < uint32(fY) {
		goto bh
	}
	dA = ic << 3
	if 2147483640 < uint32(dA) {
		goto bh
	}
	if uint32(aC) < 9 {
		goto k6
	}
	if 536870911 < uint32(aC) {
		goto bh
	}
	if uint32(mf<<3) < 2147483641 {
		goto k7
	}
bh:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn193(m, 8, dA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k8:
	m.StepsLeft = b - 1
	ur = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if ur != 0 {
		ie = ur
		goto cH
	}
	goto Z
k7:
	if dA == 0 {
		goto k9
	}
	m.StepsLeft = b - 1
	uq = Fn1064(m, id, dA)
	a = m.M
	b = m.StepsLeft
	if uq == 0 {
		goto Z
	}
	ig = uq
	goto Y
k6:
	if dA == 0 {
		goto k8
	}
	m.StepsLeft = b - 1
	un = Fn1061(m, dA)
	a = m.M
	b = m.StepsLeft
	if un == 0 {
		goto Z
	}
	ie = un
	goto cH
k9:
	uo = 0
	m.StepsLeft = b - 1
	up = Fn10868(m, 8, uo)
	a = m.M
	b = m.StepsLeft
	if up == uo {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, id)
	a = m.M
	b = m.StepsLeft
	ig = up
	goto Y
k3:
	base.MemoryCopy(m, bi, id, us)
	goto k4
k5:
	m.StepsLeft = b - 1
	Fn1062(m, id)
	a = m.M
	b = m.StepsLeft
	goto aZ
la:
	dF = 8
	uS = d + dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+72))
	Ne = base.B2i32(uint32(dF) < uint32(dG))
	if uint32(dF) < uint32(dG) {
		goto lb
	}
	uT = 64
lc:
	uU = *(*int32)(unsafe.Add(a, uint32(uS+uT)))
	if uint32(dF) < uint32(dG) {
		goto ld
	}
	uV = 8
le:
	if uU != uV {
		goto lf
	}
	uY = 8
	bk = d + uY
	Ng = m.G0
	f1 = Ng - 16
	m.G0 = f1
	mj = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	if uint32(uY) < uint32(aE) {
		goto lg
	}
	dH = aE
lh:
	if dH == -1 {
		goto cI
	}
	if dH != 0 {
		goto li
	}
	f2 = 0
lj:
	if f2 == -1 {
		goto cI
	}
	il = f2 + 1
	if uint32(il) < uint32(dH) {
		goto lk
	}
	im = *(*int32)(unsafe.Add(a, uint32(bk)))
	uZ = 8
	if uint32(aE) <= uint32(uZ) {
		goto ll
	}
	mk = aE
lm:
	if 8 <= uint32(f2) {
		goto ln
	}
	if 9 <= uint32(aE) {
		goto lo
	}
bi:
	m.G0 = f1 + 16
	Nh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Ni = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ml = bX
	u8 = Nh
	u9 = Ni
lp:
	*(*int64)(unsafe.Add(a, uint32(u9+u8<<3))) = kV
	va = 1
	Nj = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = Nj + va
	L = uy
	vb = va
	goto bc
fc:
	uy = base.I32_wrap_i64(JH)
	if base.B2i32(uint32(ba) <= uint32(uy))|base.B2i32(uint64(kV) < 144115192370823168) != 0 {
		goto la
	}
	goto fd
fe:
	uA = 4
	goto ff
fg:
	uC = dC
	goto fh
fi:
	Na = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dB) < uint32(dC) {
		goto lq
	}
	uD = uz
lr:
	if uint32(dB) < uint32(dC) {
		goto ls
	}
	uE = h7
lt:
	uP = uD
	uQ = uB
	uR = uE
	goto fs
lq:
	uD = Na
	goto lr
ls:
	uE = bX
	goto lt
aa:
	*(*int32)(unsafe.Add(a, uint32(bj)+64)) = ih
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(bj))) = ik
	goto a0
cJ:
	uO = aD << 3
	if uO == 0 {
		ik = ij
		goto aa
	}
	base.MemoryCopy(m, ij, bj, uO)
	ik = ij
	goto aa
fr:
	uM = mh << 3
	if uM != 0 {
		goto lu
	}
lv:
	*(*int32)(unsafe.Add(a, uint32(bj)+64)) = mh
	uN = mi << 3
	if base.B2i32(536870911 < uint32(aD))|base.B2i32(2147483641 <= uint32(uN)) == 0 {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = uN
	*(*int32)(unsafe.Add(a, uint32(fZ)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fZ+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	dD = mh
	goto fk
fl:
	f0 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dD)) % 32))
	goto fm
fo:
	mi = uG
	goto fp
fq:
	if aD == ih {
		goto a0
	}
	if 536870910 < uint32(f0) {
		goto bj
	}
	dE = ih << 3
	if 2147483640 < uint32(dE) {
		goto bj
	}
	if uint32(aD) < 9 {
		goto lx
	}
	if 536870911 < uint32(aD) {
		goto bj
	}
	if uint32(mi<<3) < 2147483641 {
		goto ly
	}
bj:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn193(m, 8, dE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lz:
	m.StepsLeft = b - 1
	uL = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if uL != 0 {
		ij = uL
		goto cJ
	}
	goto ab
ly:
	if dE == 0 {
		goto lA
	}
	m.StepsLeft = b - 1
	uK = Fn1064(m, ii, dE)
	a = m.M
	b = m.StepsLeft
	if uK == 0 {
		goto ab
	}
	ik = uK
	goto aa
lx:
	if dE == 0 {
		goto lz
	}
	m.StepsLeft = b - 1
	uH = Fn1061(m, dE)
	a = m.M
	b = m.StepsLeft
	if uH == 0 {
		goto ab
	}
	ij = uH
	goto cJ
lA:
	uI = 0
	m.StepsLeft = b - 1
	uJ = Fn10868(m, 8, uI)
	a = m.M
	b = m.StepsLeft
	if uJ == uI {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, ii)
	a = m.M
	b = m.StepsLeft
	ik = uJ
	goto aa
lu:
	base.MemoryCopy(m, bj, ii, uM)
	goto lv
lw:
	m.StepsLeft = b - 1
	Fn1062(m, ii)
	a = m.M
	b = m.StepsLeft
	goto a0
lb:
	uT = 4
	goto lc
ld:
	uV = dG
	goto le
lf:
	if uint32(dF) < uint32(dG) {
		goto lB
	}
	uW = h7
lC:
	Nf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dF) < uint32(dG) {
		goto lD
	}
	uX = uS
lE:
	ml = uW
	u8 = uU
	u9 = uX
	goto lp
lB:
	uW = bX
	goto lC
lD:
	uX = Nf
	goto lE
ac:
	*(*int32)(unsafe.Add(a, uint32(bk)+64)) = il
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(bk))) = io
	goto bi
cK:
	u7 = aE << 3
	if u7 == 0 {
		io = in
		goto ac
	}
	base.MemoryCopy(m, in, bk, u7)
	io = in
	goto ac
lo:
	u5 = mj << 3
	if u5 != 0 {
		goto lF
	}
lG:
	*(*int32)(unsafe.Add(a, uint32(bk)+64)) = mj
	u6 = mk << 3
	if base.B2i32(536870911 < uint32(aE))|base.B2i32(2147483641 <= uint32(u6)) == 0 {
		goto lH
	}
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = u6
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f1+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lk:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lg:
	dH = mj
	goto lh
li:
	f2 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dH)) % 32))
	goto lj
ll:
	mk = uZ
	goto lm
ln:
	if aE == il {
		goto bi
	}
	if 536870910 < uint32(f2) {
		goto bk
	}
	dI = il << 3
	if 2147483640 < uint32(dI) {
		goto bk
	}
	if uint32(aE) < 9 {
		goto lI
	}
	if 536870911 < uint32(aE) {
		goto bk
	}
	if uint32(mk<<3) < 2147483641 {
		goto lJ
	}
bk:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn193(m, 8, dI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	m.StepsLeft = b - 1
	u4 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if u4 != 0 {
		in = u4
		goto cK
	}
	goto ad
lJ:
	if dI == 0 {
		goto lL
	}
	m.StepsLeft = b - 1
	u3 = Fn1064(m, im, dI)
	a = m.M
	b = m.StepsLeft
	if u3 == 0 {
		goto ad
	}
	io = u3
	goto ac
lI:
	if dI == 0 {
		goto lK
	}
	m.StepsLeft = b - 1
	u0 = Fn1061(m, dI)
	a = m.M
	b = m.StepsLeft
	if u0 == 0 {
		goto ad
	}
	in = u0
	goto cK
lL:
	u1 = 0
	m.StepsLeft = b - 1
	u2 = Fn10868(m, 8, u1)
	a = m.M
	b = m.StepsLeft
	if u2 == u1 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
	io = u2
	goto ac
lF:
	base.MemoryCopy(m, bk, im, u5)
	goto lG
lH:
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
	goto bi
cL:
	if T != L {
		goto jE
	}
	if L != 1 {
		tV = mx
		goto b8
	}
	goto jF
j1:
	vd = d + 80
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+144))
	Nk = base.B2i32(8 < uint32(dJ))
	if 8 < uint32(dJ) {
		goto lM
	}
	ve = 64
lN:
	vf = *(*int32)(unsafe.Add(a, uint32(vd+ve)))
	if 8 < uint32(dJ) {
		goto lO
	}
	vg = 8
lP:
	if vf != vg {
		goto lQ
	}
	bl = d + 80
	Nm = m.G0
	f3 = Nm - 16
	m.G0 = f3
	mm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+64))
	if 8 < uint32(aF) {
		goto lR
	}
	dK = aF
lS:
	if dK == -1 {
		goto cM
	}
	if dK != 0 {
		goto lT
	}
	f4 = 0
lU:
	if f4 == -1 {
		goto cM
	}
	ip = f4 + 1
	if uint32(ip) < uint32(dK) {
		goto lV
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bl)))
	vj = 8
	if uint32(aF) <= uint32(vj) {
		goto lW
	}
	mn = aF
lX:
	if 8 <= uint32(f4) {
		goto lY
	}
	if 9 <= uint32(aF) {
		goto lZ
	}
bl:
	m.G0 = f3 + 16
	Nn = *(*int32)(unsafe.Add(a, uint32(d)+84))
	No = *(*int32)(unsafe.Add(a, uint32(d)+80))
	mo = bW
	vs = Nn
	vt = No
l0:
	*(*int64)(unsafe.Add(a, uint32(vt+vs<<3))) = kW
	Np = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = Np + 1
	if JI == 0 {
		goto bc
	}
	T = vc
	mx = vb
	goto cL
lM:
	ve = 4
	goto lN
lO:
	vg = dJ
	goto lP
lQ:
	if 8 < uint32(dJ) {
		goto l1
	}
	vh = h6
l2:
	Nl = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 8 < uint32(dJ) {
		goto l3
	}
	vi = vd
l4:
	mo = vh
	vs = vf
	vt = vi
	goto l0
l1:
	vh = bW
	goto l2
l3:
	vi = Nl
	goto l4
ae:
	*(*int32)(unsafe.Add(a, uint32(bl)+64)) = ip
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(bl))) = is
	goto bl
cN:
	vr = aF << 3
	if vr == 0 {
		is = ir
		goto ae
	}
	base.MemoryCopy(m, ir, bl, vr)
	is = ir
	goto ae
lZ:
	vp = mm << 3
	if vp != 0 {
		goto l5
	}
l6:
	*(*int32)(unsafe.Add(a, uint32(bl)+64)) = mm
	vq = mn << 3
	if base.B2i32(536870911 < uint32(aF))|base.B2i32(2147483641 <= uint32(vq)) == 0 {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = vq
	*(*int32)(unsafe.Add(a, uint32(f3)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f3+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lV:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lR:
	dK = mm
	goto lS
lT:
	f4 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dK)) % 32))
	goto lU
lW:
	mn = vj
	goto lX
lY:
	if aF == ip {
		goto bl
	}
	if 536870910 < uint32(f4) {
		goto bm
	}
	dL = ip << 3
	if 2147483640 < uint32(dL) {
		goto bm
	}
	if uint32(aF) < 9 {
		goto l8
	}
	if 536870911 < uint32(aF) {
		goto bm
	}
	if uint32(mn<<3) < 2147483641 {
		goto l9
	}
bm:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn193(m, 8, dL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ma:
	m.StepsLeft = b - 1
	vo = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if vo != 0 {
		ir = vo
		goto cN
	}
	goto af
l9:
	if dL == 0 {
		goto mb
	}
	m.StepsLeft = b - 1
	vn = Fn1064(m, iq, dL)
	a = m.M
	b = m.StepsLeft
	if vn == 0 {
		goto af
	}
	is = vn
	goto ae
l8:
	if dL == 0 {
		goto ma
	}
	m.StepsLeft = b - 1
	vk = Fn1061(m, dL)
	a = m.M
	b = m.StepsLeft
	if vk == 0 {
		goto af
	}
	ir = vk
	goto cN
mb:
	vl = 0
	m.StepsLeft = b - 1
	vm = Fn10868(m, 8, vl)
	a = m.M
	b = m.StepsLeft
	if vm == vl {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, iq)
	a = m.M
	b = m.StepsLeft
	is = vm
	goto ae
l5:
	base.MemoryCopy(m, bl, iq, vp)
	goto l6
l7:
	m.StepsLeft = b - 1
	Fn1062(m, iq)
	a = m.M
	b = m.StepsLeft
	goto bl
j2:
	vv = 4
	goto j3
j4:
	vx = dM
	goto j5
j6:
	if 8 < uint32(dM) {
		goto mc
	}
	vy = h6
md:
	Nr = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 8 < uint32(dM) {
		goto me
	}
	vz = vu
mf:
	vJ = vy
	vK = vw
	vL = vz
	goto kg
mc:
	vy = bW
	goto md
me:
	vz = Nr
	goto mf
ag:
	*(*int32)(unsafe.Add(a, uint32(bm)+64)) = it
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(bm))) = iw
	goto bd
cO:
	vI = aG << 3
	if vI == 0 {
		iw = iv
		goto ag
	}
	base.MemoryCopy(m, iv, bm, vI)
	iw = iv
	goto ag
kf:
	vG = mp << 3
	if vG != 0 {
		goto mg
	}
mh:
	*(*int32)(unsafe.Add(a, uint32(bm)+64)) = mp
	vH = mq << 3
	if base.B2i32(536870911 < uint32(aG))|base.B2i32(2147483641 <= uint32(vH)) == 0 {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = vH
	*(*int32)(unsafe.Add(a, uint32(f5)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f5+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kb:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j7:
	dN = mp
	goto j8
j9:
	f6 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dN)) % 32))
	goto ka
kc:
	mq = vA
	goto kd
ke:
	if aG == it {
		goto bd
	}
	if 536870910 < uint32(f6) {
		goto bn
	}
	dO = it << 3
	if 2147483640 < uint32(dO) {
		goto bn
	}
	if uint32(aG) < 9 {
		goto mj
	}
	if 536870911 < uint32(aG) {
		goto bn
	}
	if uint32(mq<<3) < 2147483641 {
		goto mk
	}
bn:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn193(m, 8, dO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ml:
	m.StepsLeft = b - 1
	vF = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if vF != 0 {
		iv = vF
		goto cO
	}
	goto ah
mk:
	if dO == 0 {
		goto mm
	}
	m.StepsLeft = b - 1
	vE = Fn1064(m, iu, dO)
	a = m.M
	b = m.StepsLeft
	if vE == 0 {
		goto ah
	}
	iw = vE
	goto ag
mj:
	if dO == 0 {
		goto ml
	}
	m.StepsLeft = b - 1
	vB = Fn1061(m, dO)
	a = m.M
	b = m.StepsLeft
	if vB == 0 {
		goto ah
	}
	iv = vB
	goto cO
mm:
	vC = 0
	m.StepsLeft = b - 1
	vD = Fn10868(m, 8, vC)
	a = m.M
	b = m.StepsLeft
	if vD == vC {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
	iw = vD
	goto ag
mg:
	base.MemoryCopy(m, bm, iu, vG)
	goto mh
mi:
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
	goto bd
mn:
	v5 = d + 80
	dS = *(*int32)(unsafe.Add(a, uint32(d)+144))
	NB = base.B2i32(8 < uint32(dS))
	if 8 < uint32(dS) {
		goto mo
	}
	v6 = 64
mp:
	v7 = *(*int32)(unsafe.Add(a, uint32(v5+v6)))
	if 8 < uint32(dS) {
		goto mq
	}
	v8 = 8
mr:
	if v7 != v8 {
		goto ms
	}
	bo = d + 80
	ND = m.G0
	f9 = ND - 16
	m.G0 = f9
	mu = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	if 8 < uint32(aI) {
		goto mt
	}
	dT = aI
mu:
	if dT == -1 {
		goto cP
	}
	if dT != 0 {
		goto mv
	}
	ga = 0
mw:
	if ga == -1 {
		goto cP
	}
	iB = ga + 1
	if uint32(iB) < uint32(dT) {
		goto mx
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bo)))
	wb = 8
	if uint32(aI) <= uint32(wb) {
		goto my
	}
	mv = aI
mz:
	if 8 <= uint32(ga) {
		goto mA
	}
	if 9 <= uint32(aI) {
		goto mB
	}
bo:
	m.G0 = f9 + 16
	NE = *(*int32)(unsafe.Add(a, uint32(d)+84))
	NF = *(*int32)(unsafe.Add(a, uint32(d)+80))
	mw = bW
	wk = NE
	wl = NF
mC:
	*(*int64)(unsafe.Add(a, uint32(wl+wk<<3))) = kX
	wm = 1
	NG = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = NG + wm
	T = vM
	mx = wm
	goto cL
ki:
	vM = base.I32_wrap_i64(JJ)
	if base.B2i32(uint32(ba) <= uint32(vM))|base.B2i32(uint64(kX) < 144115192370823168) != 0 {
		goto mn
	}
	goto kj
kk:
	vO = 4
	goto kl
km:
	vQ = dP
	goto kn
ko:
	if 8 < uint32(dP) {
		goto mD
	}
	vR = h6
mE:
	Nx = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 8 < uint32(dP) {
		goto mF
	}
	vS = vN
mG:
	v2 = vR
	v3 = vP
	v4 = vS
	goto ky
mD:
	vR = bW
	goto mE
mF:
	vS = Nx
	goto mG
ai:
	*(*int32)(unsafe.Add(a, uint32(bn)+64)) = ix
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(bn))) = iA
	goto be
cQ:
	v1 = aH << 3
	if v1 == 0 {
		iA = iz
		goto ai
	}
	base.MemoryCopy(m, iz, bn, v1)
	iA = iz
	goto ai
kx:
	vZ = ms << 3
	if vZ != 0 {
		goto mH
	}
mI:
	*(*int32)(unsafe.Add(a, uint32(bn)+64)) = ms
	v0 = mt << 3
	if base.B2i32(536870911 < uint32(aH))|base.B2i32(2147483641 <= uint32(v0)) == 0 {
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = v0
	*(*int32)(unsafe.Add(a, uint32(f7)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f7+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kp:
	dQ = ms
	goto kq
kr:
	f8 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dQ)) % 32))
	goto ks
ku:
	mt = vT
	goto kv
kw:
	if aH == ix {
		goto be
	}
	if 536870910 < uint32(f8) {
		goto bp
	}
	dR = ix << 3
	if 2147483640 < uint32(dR) {
		goto bp
	}
	if uint32(aH) < 9 {
		goto mK
	}
	if 536870911 < uint32(aH) {
		goto bp
	}
	if uint32(mt<<3) < 2147483641 {
		goto mL
	}
bp:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn193(m, 8, dR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mM:
	m.StepsLeft = b - 1
	vY = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if vY != 0 {
		iz = vY
		goto cQ
	}
	goto aj
mL:
	if dR == 0 {
		goto mN
	}
	m.StepsLeft = b - 1
	vX = Fn1064(m, iy, dR)
	a = m.M
	b = m.StepsLeft
	if vX == 0 {
		goto aj
	}
	iA = vX
	goto ai
mK:
	if dR == 0 {
		goto mM
	}
	m.StepsLeft = b - 1
	vU = Fn1061(m, dR)
	a = m.M
	b = m.StepsLeft
	if vU == 0 {
		goto aj
	}
	iz = vU
	goto cQ
mN:
	vV = 0
	m.StepsLeft = b - 1
	vW = Fn10868(m, 8, vV)
	a = m.M
	b = m.StepsLeft
	if vW == vV {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
	iA = vW
	goto ai
mH:
	base.MemoryCopy(m, bn, iy, vZ)
	goto mI
mJ:
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
	goto be
mo:
	v6 = 4
	goto mp
mq:
	v8 = dS
	goto mr
ms:
	if 8 < uint32(dS) {
		goto mO
	}
	v9 = h6
mP:
	NC = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 8 < uint32(dS) {
		goto mQ
	}
	wa = v5
mR:
	mw = v9
	wk = v7
	wl = wa
	goto mC
mO:
	v9 = bW
	goto mP
mQ:
	wa = NC
	goto mR
ak:
	*(*int32)(unsafe.Add(a, uint32(bo)+64)) = iB
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(bo))) = iE
	goto bo
cR:
	wj = aI << 3
	if wj == 0 {
		iE = iD
		goto ak
	}
	base.MemoryCopy(m, iD, bo, wj)
	iE = iD
	goto ak
mB:
	wh = mu << 3
	if wh != 0 {
		goto mS
	}
mT:
	*(*int32)(unsafe.Add(a, uint32(bo)+64)) = mu
	wi = mv << 3
	if base.B2i32(536870911 < uint32(aI))|base.B2i32(2147483641 <= uint32(wi)) == 0 {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = wi
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f9+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mx:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mt:
	dT = mu
	goto mu
mv:
	ga = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dT)) % 32))
	goto mw
my:
	mv = wb
	goto mz
mA:
	if aI == iB {
		goto bo
	}
	if 536870910 < uint32(ga) {
		goto bq
	}
	dU = iB << 3
	if 2147483640 < uint32(dU) {
		goto bq
	}
	if uint32(aI) < 9 {
		goto mV
	}
	if 536870911 < uint32(aI) {
		goto bq
	}
	if uint32(mv<<3) < 2147483641 {
		goto mW
	}
bq:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn193(m, 8, dU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mX:
	m.StepsLeft = b - 1
	wg = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if wg != 0 {
		iD = wg
		goto cR
	}
	goto al
mW:
	if dU == 0 {
		goto mY
	}
	m.StepsLeft = b - 1
	wf = Fn1064(m, iC, dU)
	a = m.M
	b = m.StepsLeft
	if wf == 0 {
		goto al
	}
	iE = wf
	goto ak
mV:
	if dU == 0 {
		goto mX
	}
	m.StepsLeft = b - 1
	wc = Fn1061(m, dU)
	a = m.M
	b = m.StepsLeft
	if wc == 0 {
		goto al
	}
	iD = wc
	goto cR
mY:
	wd = 0
	m.StepsLeft = b - 1
	we = Fn10868(m, 8, wd)
	a = m.M
	b = m.StepsLeft
	if we == wd {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, iC)
	a = m.M
	b = m.StepsLeft
	iE = we
	goto ak
mS:
	base.MemoryCopy(m, bo, iC, wh)
	goto mT
mU:
	m.StepsLeft = b - 1
	Fn1062(m, iC)
	a = m.M
	b = m.StepsLeft
	goto bo
jG:
	wo = 3
	goto jH
jI:
	iG = iF
	goto jJ
jK:
	gb = NH
	goto jL
jM:
	iI = NJ
	goto jN
jO:
	gc = NK
	goto jP
jQ:
	iK = NM
	goto jR
jS:
	wq = 0
	goto jT
jU:
	ws = 22688752
	goto jV
jX:
	wt = 0
	goto jY
jZ:
	wv = 22688752
	goto j0
jw:
	mz = NQ
	goto jx
jy:
	wz = NS
	goto jz
jA:
	wA = NU
	goto jB
jC:
	wB = NV
	goto jD
jt:
	wC = -1
	goto ju
jn:
	wD = 0
	goto jo
jp:
	wE = 22688752
	goto jq
mZ:
	if iN != ge {
		cH = iN
		cI = mB
		bZ = wI
		gd = wF
		goto jl
	}
	goto V
m0:
	iQ = 0
	mF = 21531104
	N2 = m.G0
	i = N2 - 32
	m.G0 = i
	if uint32(iQ) <= uint32(bZ) {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bZ
	JL = 154618822656
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(i+12) | JL
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(i+8) | JL
	m.StepsLeft = b - 1
	Fn197(m, 8389200, i+16, mF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jr:
	iO = cI + bZ<<3
	dX = cI
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NY = base.B2i32(dX == iO)
	if dX == iO {
		goto m3
	}
	wG = 8
m4:
	mB = dX + wG
	if dX == iO {
		goto m5
	}
	wH = dX
m6:
	NZ = *(*int32)(unsafe.Add(a, uint32(wH)+4))
	if 33554431 < uint32(NZ-1) {
		dX = mB
		goto m2
	}
	wI = int32(uint32(iO-mB) >> 3)
	dY = bZ + (wI ^ -1)
	if uint32(bZ) < uint32(dY) {
		goto m0
	}
	wJ = 3
	cJ = cH + mA<<(uint(wJ)%32)
	wK = cI + dY<<(uint(wJ)%32)
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = cJ - 8
	N0 = base.B2i32(cJ == cH)
	if cJ == cH {
		goto m7
	}
	mC = wL
m8:
	if cJ == cH {
		goto m9
	}
	wM = wL
na:
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(wM)+2)))
	if iP == 0 {
		cJ = mC
		goto cS
	}
	dZ = wK
nb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wN = dZ - 8
	N1 = base.B2i32(cI == dZ)
	if cI == dZ {
		goto nc
	}
	mD = wN
nd:
	if cI == dZ {
		goto ne
	}
	wO = wN
nf:
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(wO)+2)))
	if mE == 0 {
		dZ = mD
		goto nb
	}
	if mE == iP {
		goto ng
	}
	if uint32(iP) < uint32(mE) {
		goto nh
	}
	wP = 1
ni:
	B = wP
	goto a
m3:
	wG = 0
	goto m4
m5:
	wH = 22688752
	goto m6
m7:
	mC = cJ
	goto m8
m9:
	wM = 22688752
	goto na
nc:
	mD = dZ
	goto nd
ne:
	wO = 22688752
	goto nf
ng:
	if iP == 256 {
		goto mZ
	}
	cJ = mC
	wK = mD
	goto cS
nh:
	wP = -1
	goto ni
nj:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bZ
	JM = 154618822656
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(i+12) | JM
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(i+8) | JM
	m.StepsLeft = b - 1
	Fn197(m, 8389257, i+16, mF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m1:
	if base.B2i32(uint32(iQ) <= uint32(dY))|base.B2i32(uint32(bZ) < uint32(dY)) != 0 {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dY
	JK = 154618822656
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(i+12) | JK
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(i+8) | JK
	m.StepsLeft = b - 1
	Fn197(m, 8389105, i+16, mF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jj:
	wT = 4
	wU = wR - wT
	if wU != 0 {
		mG = mG + wT
		wR = wU
		goto ji
	}
	am = L
	goto u
je:
	cK = T&16777215 | wW<<24
	cL = am
	goto g
jg:
	w1 = 4
	w2 = wZ - w1
	if w2 != 0 {
		wZ = w2
		mH = mH + w1
		goto jf
	}
	cK = T
	cL = am
	goto g
jc:
	w3 = -1
	goto jd
bb:
	xr = 0
	if aa&6 == xr {
		B = xr
		goto a
	}
	if aa&1536 == 512 {
		goto nk
	}
	mI = 16191
nl:
	Ok = *(*int32)(unsafe.Add(a, uint32(d)+80))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	Ol = base.B2i32(8 < uint32(i0))
	if 8 < uint32(i0) {
		goto nm
	}
	i1 = d + 80
nn:
	Om = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if 8 < uint32(i0) {
		goto no
	}
	xs = i0
np:
	d4 = i1 + xs<<3
	On = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i2 = 8
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	Oo = base.B2i32(uint32(i2) < uint32(i3))
	if uint32(i2) < uint32(i3) {
		goto nq
	}
	i4 = d + i2
nr:
	Op = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(i2) < uint32(i3) {
		goto ns
	}
	xt = i3
nt:
	d5 = i4 + xt<<3
	xu = i1
	mJ = 0
	cO = i4
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oq = base.B2i32(cO == d5)
	if cO == d5 {
		goto nu
	}
	xv = 8
nv:
	xw = cO + xv
	if cO == d5 {
		goto nw
	}
	xx = cO
nx:
	JP = *(*int64)(unsafe.Add(a, uint32(xx)))
	xy = base.I32_wrap_i64(JP)
	xz = mJ | xy
	d6 = xy & mI
	mK = d6 & 65535
	if mK == 0 {
		mJ = xz
		cO = xw
		goto cT
	}
	d7 = xu
	xA = xz
ny:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Or = base.B2i32(d7 == d4)
	if d7 == d4 {
		goto nz
	}
	xB = 8
nA:
	xC = d7 + xB
	if d7 == d4 {
		goto nB
	}
	xD = d7
nC:
	JQ = *(*int64)(unsafe.Add(a, uint32(xD)))
	xE = base.I32_wrap_i64(JQ)
	mL = xA | xE
	d8 = xE & mI
	xF = d8 & 65535
	if xF == 0 {
		d7 = xC
		xA = mL
		goto ny
	}
	if xF != mK {
		goto nD
	}
	if mK != 256 {
		xu = xC
		mJ = mL
		cO = xw
		goto cT
	}
	xG = 0
	if base.B2i32(mL&192 == xG)&(mx^-1)|base.B2i32(uint32(iG) < 3) != 0 {
		B = xG
		goto a
	}
	xH = i1
	cP = i4
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Os = base.B2i32(d5 == cP)
	if d5 == cP {
		goto nE
	}
	xI = cP
nF:
	if d5 == cP {
		goto nG
	}
	xJ = 8
nH:
	xK = cP + xJ
	JR = *(*int64)(unsafe.Add(a, uint32(xI)))
	xL = base.I32_wrap_i64(JR)
	if uint32(xL&65535) < 257 {
		goto nI
	}
	F = xL | -193
nJ:
	if F == 0 {
		cP = xK
		goto cU
	}
	d9 = xH
nK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ot = base.B2i32(d9 == d4)
	if d9 == d4 {
		goto nL
	}
	xM = 8
nM:
	xN = d9 + xM
	if d9 == d4 {
		goto nN
	}
	xO = d9
nO:
	JS = *(*int64)(unsafe.Add(a, uint32(xO)))
	xP = base.I32_wrap_i64(JS)
	if 257 <= uint32(xP&65535) {
		goto nP
	}
	JT = int64(uint64(JS) >> 32)
	if JT == 0 {
		d9 = xN
		goto nK
	}
	U = base.I32_wrap_i64(JT)
nQ:
	if U != F {
		goto nR
	}
	if F != 1 {
		xH = xN
		cP = xK
		goto cU
	}
	i5 = d + 360
	Ou = *(*int32)(unsafe.Add(a, uint32(i5)+80))
	if 7 <= uint32(Ou) {
		goto nS
	}
nT:
	Ow = *(*int32)(unsafe.Add(a, uint32(i5)+196))
	if 11 <= uint32(Ow) {
		goto nU
	}
nV:
	i6 = d + 152
	Oy = *(*int32)(unsafe.Add(a, uint32(i6)+80))
	if 7 <= uint32(Oy) {
		goto nW
	}
nX:
	OA = *(*int32)(unsafe.Add(a, uint32(i6)+196))
	if 11 <= uint32(OA) {
		goto nY
	}
nZ:
	OC = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if 9 <= uint32(OC) {
		goto n0
	}
n1:
	xQ = 0
	OE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(OE) < 9 {
		i9 = xQ
		e = d
		goto aY
	}
	ye = xQ
	goto b7
iP:
	iS = N8
	goto iQ
iR:
	w4 = Oa
	goto iS
iT:
	iV = Ob
	goto iU
iV:
	w5 = Od
	goto iW
n2:
	Oj = base.B2i32(uint32(iW) < uint32(iX))
	if uint32(iW) < uint32(iX) {
		goto n3
	}
	xp = -1
n4:
	if aa&256 != 0 {
		B = xp
		goto a
	}
	if uint32(iW) < uint32(iX) {
		goto n5
	}
	xq = 1
n6:
	B = xq
	goto a
iX:
	cM = iV
	w6 = iS
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oe = base.B2i32(cM == d1)
	if cM == d1 {
		goto n7
	}
	w7 = 8
n8:
	w8 = cM + w7
	if cM == d1 {
		goto n9
	}
	w9 = cM
oa:
	kY = *(*int64)(unsafe.Add(a, uint32(w9)))
	if base.B2i32(kY&4294967295 == 0)|base.B2i32(uint64(kY) < 4294967296) != 0 {
		cM = w8
		goto cV
	}
	d2 = w6
ob:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Of = base.B2i32(d2 == d0)
	if d2 == d0 {
		goto oc
	}
	xa = 8
od:
	xb = d2 + xa
	if d2 == d0 {
		goto oe
	}
	xc = d2
of:
	oI = *(*int64)(unsafe.Add(a, uint32(xc)))
	if base.B2i32(oI&4294967295 == 0)|base.B2i32(uint64(oI) < 4294967296) != 0 {
		d2 = xb
		goto ob
	}
	xd = 49152
	iW = base.I32_wrap_i64(kY) & xd
	iX = base.I32_wrap_i64(oI) & xd
	if iW != iX {
		goto n2
	}
	if kY&4294901760 != 16777216 {
		cM = w8
		w6 = xb
		goto cV
	}
	goto bb
n7:
	w7 = 0
	goto n8
n9:
	w9 = 22688752
	goto oa
oc:
	xa = 0
	goto od
oe:
	xc = 22688752
	goto of
iY:
	xf = 0
	goto iZ
i0:
	xh = 22688752
	goto i1
i3:
	xj = 0
	goto i4
i5:
	xl = 22688752
	goto i6
i7:
	if xi == 256 {
		goto bb
	}
	cN = xg
	xe = xk
	goto cB
i8:
	xn = -1
	goto i9
ja:
	xo = 1
	goto jb
n3:
	xp = 1
	goto n4
n5:
	xq = -1
	goto n6
nk:
	mI = -193
	goto nl
nm:
	i1 = Ok
	goto nn
no:
	xs = Om
	goto np
nq:
	i4 = On
	goto nr
ns:
	xt = Op
	goto nt
nD:
	if aa&256 == 0 {
		i7 = d8
		i8 = d6
		goto br
	}
	if uint32(d6&65535) < 257 {
		gh = d6
		goto cW
	}
	if JP&4294901760 == 0 {
		goto og
	}
	gh = d6 ^ -16384
cW:
	if uint32(d8&65535) <= 256 {
		i7 = d8
		i8 = gh
		goto br
	}
	if JQ&4294901760 == 0 {
		goto oh
	}
	i7 = d8 ^ -16384
	i8 = gh
br:
	yc = 65535
	if uint32(i8&yc) < uint32(i7&yc) {
		goto oi
	}
	yd = 1
oj:
	B = yd
	goto a
nu:
	xv = 0
	goto nv
nw:
	xx = 22688752
	goto nx
nz:
	xB = 0
	goto nA
nB:
	xD = 22688752
	goto nC
nR:
	an = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if an != 0 {
		goto ok
	}
	x9 = F
	ya = U
ol:
	if uint32(x9) < uint32(ya) {
		goto om
	}
	yb = 1
on:
	B = yb
	goto a
nE:
	xI = 22688752
	goto nF
nG:
	xJ = 0
	goto nH
nI:
	F = base.I32_wrap_i64(int64(uint64(JR) >> 32))
	goto nJ
nL:
	xM = 0
	goto nM
nN:
	xO = 22688752
	goto nO
nP:
	U = xP | -193
	goto nQ
nS:
	Ov = *(*int32)(unsafe.Add(a, uint32(i5)+32))
	m.StepsLeft = b - 1
	Fn1062(m, Ov)
	a = m.M
	b = m.StepsLeft
	goto nT
nU:
	Ox = *(*int32)(unsafe.Add(a, uint32(i5)+116))
	m.StepsLeft = b - 1
	Fn1062(m, Ox)
	a = m.M
	b = m.StepsLeft
	goto nV
nW:
	Oz = *(*int32)(unsafe.Add(a, uint32(i6)+32))
	m.StepsLeft = b - 1
	Fn1062(m, Oz)
	a = m.M
	b = m.StepsLeft
	goto nX
nY:
	OB = *(*int32)(unsafe.Add(a, uint32(i6)+116))
	m.StepsLeft = b - 1
	Fn1062(m, OB)
	a = m.M
	b = m.StepsLeft
	goto nZ
n0:
	OD = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	Fn1062(m, OD)
	a = m.M
	b = m.StepsLeft
	goto n1
ok:
	xR = int32(uint32(F) >> 24)
	OF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if uint32(OF) <= uint32(xR) {
		gf = F
		goto am
	}
	OG = *(*int32)(unsafe.Add(a, uint32(an)))
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(OG+xR))))
	xT = 0
	if base.B2i32(xS == xT)&base.B2i32(2 <= uint32(F)) == xT {
		goto oo
	}
	OH = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if uint32(OH) <= uint32(F) {
		gf = F
		goto am
	}
	xU = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if xU == 0 {
		gf = F
		goto am
	}
	OI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	mM = OI
	xV = xU << 2
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xW = *(*int32)(unsafe.Add(a, uint32(mM)))
	if uint32(xW) <= uint32(F|65535) {
		goto oq
	}
	gf = xW<<24 + F
am:
	xZ = gf
or:
	x0 = int32(uint32(U) >> 24)
	OJ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if uint32(OJ) <= uint32(x0) {
		gg = U
		goto an
	}
	OK = *(*int32)(unsafe.Add(a, uint32(an)))
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(OK+x0))))
	x2 = 0
	if base.B2i32(x1 == x2)&base.B2i32(2 <= uint32(U)) == x2 {
		goto os
	}
	OL = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if uint32(OL) <= uint32(U) {
		gg = U
		goto an
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if x3 == 0 {
		gg = U
		goto an
	}
	OM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	mN = OM
	x4 = x3 << 2
ot:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if uint32(x5) <= uint32(U|65535) {
		goto ou
	}
	gg = x5<<24 + U
an:
	x8 = gg
ov:
	x9 = xZ
	ya = x8
	goto ol
oo:
	xZ = F&16777215 | xS<<24
	goto or
oq:
	xX = 4
	xY = xV - xX
	if xY != 0 {
		mM = mM + xX
		xV = xY
		goto op
	}
	gf = F
	goto am
os:
	x8 = U&16777215 | x1<<24
	goto ov
ou:
	x6 = 4
	x7 = x4 - x6
	if x7 != 0 {
		mN = mN + x6
		x4 = x7
		goto ot
	}
	gg = U
	goto an
om:
	yb = -1
	goto on
og:
	gh = d6 + 16384
	goto cW
oh:
	i7 = d8 + 16384
	i8 = gh
	goto br
oi:
	yd = -1
	goto oj
eL:
	OO = *(*int32)(unsafe.Add(a, uint32(d)+392))
	m.StepsLeft = b - 1
	Fn1062(m, OO)
	a = m.M
	b = m.StepsLeft
	goto eM
eN:
	OQ = *(*int32)(unsafe.Add(a, uint32(d)+476))
	m.StepsLeft = b - 1
	Fn1062(m, OQ)
	a = m.M
	b = m.StepsLeft
	goto eO
eP:
	OS = *(*int32)(unsafe.Add(a, uint32(d)+184))
	m.StepsLeft = b - 1
	Fn1062(m, OS)
	a = m.M
	b = m.StepsLeft
	goto eQ
eR:
	OU = *(*int32)(unsafe.Add(a, uint32(d)+268))
	m.StepsLeft = b - 1
	Fn1062(m, OU)
	a = m.M
	b = m.StepsLeft
	goto eS
eT:
	OW = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	Fn1062(m, OW)
	a = m.M
	b = m.StepsLeft
	goto eU
eE:
	if ja != 1114112 {
		goto ow
	}
	yl = 0
ox:
	jd = yl
	goto b6
eF:
	jb = -1
	goto eG
eH:
	jc = -1
	goto eI
ow:
	yl = -1
	goto ox
eJ:
	O0 = *(*int32)(unsafe.Add(a, uint32(e)+412))
	m.StepsLeft = b - 1
	Fn1062(m, O0)
	a = m.M
	b = m.StepsLeft
	goto eK
ei:
	ym = fc
	goto ej
d0:
	O4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if hK&64 != 0 {
		goto oy
	}
	mP = O4
oz:
	if mP != 0 {
		goto oA
	}
	aK = 2
oB:
	aL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	O5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if fb&64 != 0 {
		goto oC
	}
	mQ = O5
oD:
	if mQ != 0 {
		goto oE
	}
	b0 = 2
oF:
	bp = *(*int32)(unsafe.Add(a, uint32(at)+4))
	je = 0
	O6 = m.G0
	c = O6 - 624
	m.G0 = c
	if uint32(bp) < uint32(aL) {
		goto oG
	}
	jf = aL
oH:
	if jf == 0 {
		goto oI
	}
	gk = je
	jg = je
oJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O7 = int32(*(*uint16)(unsafe.Add(a, uint32(jg+aK))))
	O8 = int32(*(*uint16)(unsafe.Add(a, uint32(jg+b0))))
	if O7 != O8 {
		goto oK
	}
	yn = gk + 1
	if jf != yn {
		gk = yn
		jg = jg + 2
		goto oJ
	}
	ea = jf
oL:
	mR = 2
	mS = ea - 1
	if uint32(aL) <= uint32(mS) {
		goto oM
	}
	O9 = int32(*(*uint16)(unsafe.Add(a, uint32(aK+mS<<1))))
	if O9&64512 == 55296 {
		goto oN
	}
	cQ = ea
oO:
	if uint32(aL) < uint32(cQ) {
		goto oP
	}
	if uint32(bp) < uint32(cQ) {
		goto oQ
	}
	mT = cQ << 1
	cR = aK
	eb = mT
	b1 = bp - cQ
	b2 = cQ
	b3 = aL - cQ
	bq = mT + aK
	br = b0 + mT
J:
	if b1|b3 == 0 {
		cs = c
		ct = fa
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ag&8 != 0 {
		goto oR
	}
	yp = eb
	bs = fa
oS:
	yq = 0
	if base.B2i32(b1 == yq)|(b2|base.B2i32(b3 == yq)) != 0 {
		jj = yp
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = bt + 36
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32(bu) <= 4095 {
		goto oT
	}
	gl = *(*int32)(unsafe.Add(a, uint32(N)+20))
	Ph = *(*int32)(unsafe.Add(a, uint32(N)+16))
	yr = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if uint32(bu) < uint32(yr) {
		goto oU
	}
	b4 = gl - 2
v:
	if uint32(b4) < uint32(gl) {
		goto oV
	}
	yF = N
oW:
	Pn = *(*int32)(unsafe.Add(a, uint32(yF)))
	ec = Pn
oX:
	if uint32(aM) <= 4095 {
		goto oY
	}
	gp = *(*int32)(unsafe.Add(a, uint32(N)+20))
	Ps = *(*int32)(unsafe.Add(a, uint32(N)+16))
	yG = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if uint32(aM) < uint32(yG) {
		goto oZ
	}
	b5 = gp - 2
w:
	if uint32(b5) < uint32(gp) {
		goto o0
	}
	yU = N
o1:
	Py = *(*int32)(unsafe.Add(a, uint32(yU)))
	ed = Py
o2:
	yV = ec & 255
	if uint32(yV) < 192 {
		goto o3
	}
	yW = 193
	if yV == yW {
		r = ec - yW
		goto ap
	}
	if ec&15 != 6 {
		r = 0
		goto ap
	}
	yX = int32(uint32(ec) >> 13)
	Pz = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if uint32(Pz) <= uint32(yX) {
		r = -196608
		goto ap
	}
	PA = *(*int32)(unsafe.Add(a, uint32(bt)))
	PB = *(*int32)(unsafe.Add(a, uint32(PA+yX<<3)+4))
	r = PB
ap:
	yY = ed & 255
	if 192 <= uint32(yY) {
		goto o4
	}
	w = ed & -65536
bs:
	y0 = 0
	y1 = 33554432
	if base.B2i32(w == y0)|base.B2i32(r == y0)|base.B2i32(w == r)|(base.B2i32(uint32(r) < uint32(bs))&base.B2i32(uint32(y1) < uint32(r))|base.B2i32(uint32(w) < uint32(bs))&base.B2i32(uint32(y1) < uint32(w))) != 0 {
		goto cX
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if ao != 0 {
		goto o5
	}
	zk = r
	zl = w
o6:
	if uint32(zk) < uint32(zl) {
		goto o7
	}
	zm = 1
o8:
	cs = c
	ct = zm
h:
	m.G0 = cs + 624
	kR = ct
	goto aX
oy:
	mP = ah + 8
	goto oz
oA:
	aK = mP
	goto oB
oC:
	mQ = at + 8
	goto oD
oE:
	b0 = mQ
	goto oF
oG:
	jf = bp
	goto oH
oI:
	cR = 2
	eb = je
	b1 = bp
	b2 = je
	b3 = aL
	bq = aK
	br = b0
	goto J
oK:
	if gk != 0 {
		ea = gk
		goto oL
	}
	cR = 2
	eb = gk
	b1 = bp
	b2 = 0
	b3 = aL
	bq = aK
	br = b0
	goto J
oM:
	cR = mR
	eb = ea
	b1 = bp
	b2 = 0
	b3 = aL
	bq = aK
	br = b0
	goto J
oN:
	cQ = mS
	goto oO
oP:
	cR = mR
	eb = ea
	b1 = bp
	b2 = 0
	b3 = aL
	bq = aK
	br = b0
	goto J
oQ:
	cR = mR
	eb = ea
	b1 = bp
	b2 = 0
	b3 = aL
	bq = aK
	br = b0
	goto J
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	PN = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+44)))
	if PN != 1 {
		goto o9
	}
	QG = m.G0
	b8 = QG - 32
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = 119
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = 25204082
	Ba = 1
	*(*uint16)(unsafe.Add(a, uint32(b8)+28)) = uint16(Ba)
	*(*int32)(unsafe.Add(a, uint32(b8)+24)) = 21663800
	*(*int32)(unsafe.Add(a, uint32(b8)+20)) = b8 + 12
	QH = m.G0
	Bb = 16
	jy = QH - Bb
	m.G0 = jy
	Bc = b8 + 20
	Vq = *(*int64)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(jy)+12)) = Bc
	*(*int64)(unsafe.Add(a, uint32(jy)+4)) = Vq
	QI = m.G0
	cS = QI - Bb
	m.G0 = cS
	el = jy + 4
	Bd = *(*int32)(unsafe.Add(a, uint32(el)))
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+4))
	if Be&Ba != 0 {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = el
	QN = *(*int32)(unsafe.Add(a, uint32(el)+4))
	Bg = *(*int32)(unsafe.Add(a, uint32(el)+8))
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(Bg)+8)))
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(Bg)+9)))
	m.StepsLeft = b - 1
	Fn535(m, cS, 25335264, QN, QO, QP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o3:
	r = ec & -65536
	goto ap
pb:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22688736)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oR:
	yo = int32(uint32(ag)>>5) & 3
	mU = *(*int32)(unsafe.Add(a, uint32(g)))
	Pa = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	if uint32(Pa) <= uint32(yo) {
		goto pb
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(mU)))
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(Pb+yo<<1))))
	yp = mU
	bs = Pc << 16
	goto oS
oT:
	Pd = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	Pe = *(*int32)(unsafe.Add(a, uint32(bt)+40))
	Pf = int32(*(*uint16)(unsafe.Add(a, uint32(Pe+int32(uint32(bu)>>5)&2046))))
	Pg = *(*int32)(unsafe.Add(a, uint32(Pd+(Pf+bu&63)<<2)))
	ec = Pg
	goto oX
cY:
	b4 = yE + bu&15
	goto v
pc:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oU:
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+44)))
	if Pi != 0 {
		goto pd
	}
	ys = 1020
pe:
	yt = ys + int32(uint32(bu)>>14)
	gm = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(gm) <= uint32(yt) {
		b4 = gl - 1
		goto v
	}
	yu = 1
	yv = gl - yu
	gn = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Pj = int32(*(*uint16)(unsafe.Add(a, uint32(gn+yt<<(uint(yu)%32)))))
	yw = Pj + int32(uint32(bu)>>9)&31
	if uint32(gm) <= uint32(yw) {
		b4 = yv
		goto v
	}
	mV = int32(uint32(bu) >> 4)
	yx = mV & 31
	yy = int32(*(*int16)(unsafe.Add(a, uint32(gn+yw<<1))))
	yz = yy & 65535
	if 0 <= yy {
		goto pf
	}
	yB = gl - 1
	mW = yz&32767 + (mV&24 | int32(uint32(yx)>>3))
	if uint32(gm) <= uint32(mW) {
		b4 = yB
		goto v
	}
	yC = mV & 7
	yD = yC + mW + 1
	if uint32(gm) <= uint32(yD) {
		b4 = yB
		goto v
	}
	mX = 1
	Pl = int32(*(*uint16)(unsafe.Add(a, uint32(gn+yD<<(uint(mX)%32)))))
	Pm = int32(*(*uint16)(unsafe.Add(a, uint32(gn+mW<<(uint(mX)%32)))))
	yE = Pl | Pm<<(uint(yC<<(uint(mX)%32)+2)%32)&196608
	goto cY
pd:
	if uint32(yr) < 4097 {
		goto pc
	}
	ys = 64
	goto pe
pf:
	yA = yz + yx
	if uint32(gm) <= uint32(yA) {
		b4 = yv
		goto v
	}
	Pk = int32(*(*uint16)(unsafe.Add(a, uint32(gn+yA<<1))))
	yE = Pk
	goto cY
oV:
	yF = Ph + b4<<2
	goto oW
oY:
	Po = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	Pp = *(*int32)(unsafe.Add(a, uint32(bt)+40))
	Pq = int32(*(*uint16)(unsafe.Add(a, uint32(Pp+int32(uint32(aM)>>5)&2046))))
	Pr = *(*int32)(unsafe.Add(a, uint32(Po+(Pq+aM&63)<<2)))
	ed = Pr
	goto o2
cZ:
	b5 = yT + aM&15
	goto w
pg:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oZ:
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(N)+44)))
	if Pt != 0 {
		goto ph
	}
	yH = 1020
pi:
	yI = yH + int32(uint32(aM)>>14)
	gq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(gq) <= uint32(yI) {
		b5 = gp - 1
		goto w
	}
	yJ = 1
	yK = gp - yJ
	gr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Pu = int32(*(*uint16)(unsafe.Add(a, uint32(gr+yI<<(uint(yJ)%32)))))
	yL = Pu + int32(uint32(aM)>>9)&31
	if uint32(gq) <= uint32(yL) {
		b5 = yK
		goto w
	}
	mY = int32(uint32(aM) >> 4)
	yM = mY & 31
	yN = int32(*(*int16)(unsafe.Add(a, uint32(gr+yL<<1))))
	yO = yN & 65535
	if 0 <= yN {
		goto pj
	}
	yQ = gp - 1
	mZ = yO&32767 + (mY&24 | int32(uint32(yM)>>3))
	if uint32(gq) <= uint32(mZ) {
		b5 = yQ
		goto w
	}
	yR = mY & 7
	yS = yR + mZ + 1
	if uint32(gq) <= uint32(yS) {
		b5 = yQ
		goto w
	}
	m0 = 1
	Pw = int32(*(*uint16)(unsafe.Add(a, uint32(gr+yS<<(uint(m0)%32)))))
	Px = int32(*(*uint16)(unsafe.Add(a, uint32(gr+mZ<<(uint(m0)%32)))))
	yT = Pw | Px<<(uint(yR<<(uint(m0)%32)+2)%32)&196608
	goto cZ
ph:
	if uint32(yG) < 4097 {
		goto pg
	}
	yH = 64
	goto pi
pj:
	yP = yO + yM
	if uint32(gq) <= uint32(yP) {
		b5 = yK
		goto w
	}
	Pv = int32(*(*uint16)(unsafe.Add(a, uint32(gr+yP<<1))))
	yT = Pv
	goto cZ
o0:
	yU = Ps + b5<<2
	goto o1
cX:
	m3 = bu - 44032
	if 11172 <= uint32(m3) {
		jj = aM
		goto ao
	}
	jh = aM - 44032
	if 11171 < uint32(jh) {
		jj = jh
		goto ao
	}
	zn = 65535
	zo = m3 & zn
	zp = 588
	m4 = base.I32_div_u_s(zo, zp)
	zq = jh & zn
	m5 = base.I32_div_u_s(zq, zp)
	if m4 == m5 {
		goto pk
	}
	if uint32(m4) < uint32(m5) {
		goto pl
	}
	zz = 1
pm:
	cs = c
	ct = zz
	goto h
pn:
	if ed&15 != 6 {
		goto cX
	}
	yZ = int32(uint32(ed) >> 13)
	PC = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if uint32(PC) <= uint32(yZ) {
		w = -196608
		goto bs
	}
	PD = *(*int32)(unsafe.Add(a, uint32(bt)))
	PE = *(*int32)(unsafe.Add(a, uint32(PD+yZ<<3)+4))
	w = PE
	goto bs
o4:
	if yY != 193 {
		goto pn
	}
	w = ed - 193
	goto bs
o5:
	y2 = int32(uint32(r) >> 24)
	PF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uint32(PF) <= uint32(y2) {
		gs = r
		goto aq
	}
	PG = *(*int32)(unsafe.Add(a, uint32(ao)))
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(PG+y2))))
	y4 = 0
	if base.B2i32(y3 == y4)&base.B2i32(2 <= uint32(r)) == y4 {
		goto po
	}
	PH = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if uint32(PH) <= uint32(r) {
		gs = r
		goto aq
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if y5 == 0 {
		gs = r
		goto aq
	}
	PI = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m1 = PI
	y6 = y5 << 2
pp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(m1)))
	if uint32(y7) <= uint32(r|65535) {
		goto pq
	}
	gs = y7<<24 + r
aq:
	za = gs
pr:
	zb = int32(uint32(w) >> 24)
	PJ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uint32(PJ) <= uint32(zb) {
		gt = w
		goto ar
	}
	PK = *(*int32)(unsafe.Add(a, uint32(ao)))
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(PK+zb))))
	zd = 0
	if base.B2i32(zc == zd)&base.B2i32(2 <= uint32(w)) == zd {
		goto ps
	}
	PL = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if uint32(PL) <= uint32(w) {
		gt = w
		goto ar
	}
	ze = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if ze == 0 {
		gt = w
		goto ar
	}
	PM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m2 = PM
	zf = ze << 2
pt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zg = *(*int32)(unsafe.Add(a, uint32(m2)))
	if uint32(zg) <= uint32(w|65535) {
		goto pu
	}
	gt = zg<<24 + w
ar:
	zj = gt
pv:
	zk = za
	zl = zj
	goto o6
po:
	za = r&16777215 | y3<<24
	goto pr
pq:
	y8 = 4
	y9 = y6 - y8
	if y9 != 0 {
		m1 = m1 + y8
		y6 = y9
		goto pp
	}
	gs = r
	goto aq
ps:
	zj = w&16777215 | zc<<24
	goto pv
pu:
	zh = 4
	zi = zf - zh
	if zi != 0 {
		m2 = m2 + zh
		zf = zi
		goto pt
	}
	gt = w
	goto ar
o7:
	zm = -1
	goto o8
pw:
	if uint32(zu) < uint32(zv) {
		goto px
	}
	zA = 1
py:
	cs = c
	ct = zA
	goto h
pk:
	zr = 588
	zs = 65535
	zt = 28
	zu = base.I32_div_u_s((m3-m4*zr)&zs, zt)
	zv = base.I32_div_u_s((jh-m5*zr)&zs, zt)
	if zu != zv {
		goto pw
	}
	zw = 28
	ji = base.I32_rem_u_s(zq, zw)
	zx = 0
	m6 = base.I32_rem_u_s(zo, zw)
	if base.B2i32(ji == zx)|base.B2i32(m6 == zx)|base.B2i32(m6 == ji) != 0 {
		jj = ji
		goto ao
	}
	if uint32(m6) < uint32(ji) {
		goto pz
	}
	zy = 1
pA:
	cs = c
	ct = zy
	goto h
pz:
	zy = -1
	goto pA
pl:
	zz = -1
	goto pm
px:
	zA = -1
	goto py
bt:
	Jx = 7
	if base.B2i32(ag&Jx != Jx)|kM != 0 {
		cs = f
		ct = kM
		goto h
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(b7)))
	Jz = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	JA = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	JB = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	oL = 0
	*(*int64)(unsafe.Add(a, uint32(f)+260)) = oL
	k5 = 1
	*(*int64)(unsafe.Add(a, uint32(f)+244)) = k5
	*(*int64)(unsafe.Add(a, uint32(f)+236)) = k5
	*(*int32)(unsafe.Add(a, uint32(f)+232)) = JB
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = JA
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = Jz
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = Jy
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = zJ
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = bq
	JC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = JC
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = JC
	*(*int64)(unsafe.Add(a, uint32(f)+468)) = oL
	*(*int64)(unsafe.Add(a, uint32(f)+452)) = k5
	*(*int64)(unsafe.Add(a, uint32(f)+444)) = k5
	*(*int32)(unsafe.Add(a, uint32(f)+440)) = JB
	*(*int32)(unsafe.Add(a, uint32(f)+436)) = JA
	*(*int32)(unsafe.Add(a, uint32(f)+432)) = Jz
	*(*int32)(unsafe.Add(a, uint32(f)+428)) = Jy
	*(*int32)(unsafe.Add(a, uint32(f)+424)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+420)) = zN
	*(*int32)(unsafe.Add(a, uint32(f)+416)) = br
	*(*int64)(unsafe.Add(a, uint32(f)+408)) = oL
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oE = Fn269(m, f+200)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kN = Fn269(m, f+408)
	a = m.M
	b = m.StepsLeft
	if oE == 1114112 {
		goto pC
	}
	if kN == 1114112 {
		kQ = 1
		goto c0
	}
	if oE == 65534 {
		goto pD
	}
	kO = oE
pE:
	if kN == 65534 {
		goto pF
	}
	kP = kN
pG:
	if kO == kP {
		goto pB
	}
	kQ = base.B2i32(kP < kO) - base.B2i32(kO < kP)
c0:
	U7 = *(*int32)(unsafe.Add(a, uint32(f)+468))
	if 3 <= uint32(U7) {
		goto pH
	}
pI:
	U9 = *(*int32)(unsafe.Add(a, uint32(f)+260))
	if uint32(U9) < 3 {
		cs = f
		ct = kQ
		goto h
	}
	Va = *(*int32)(unsafe.Add(a, uint32(f)+252))
	m.StepsLeft = b - 1
	Fn1062(m, Va)
	a = m.M
	b = m.StepsLeft
	cs = f
	ct = kQ
	goto h
c1:
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1062(m, U6)
	a = m.M
	b = m.StepsLeft
	f = c
	kM = Jw
	goto bt
b:
	UV = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if 7 <= uint32(UV) {
		goto pJ
	}
pK:
	UX = *(*int32)(unsafe.Add(a, uint32(c)+604))
	if 11 <= uint32(UX) {
		goto pL
	}
pM:
	UZ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if 7 <= uint32(UZ) {
		goto pN
	}
pO:
	U1 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if 11 <= uint32(U1) {
		goto pP
	}
pQ:
	U3 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 9 <= uint32(U3) {
		goto pR
	}
pS:
	U5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if uint32(U5) <= 8 {
		f = c
		kM = C
		goto bt
	}
	Jw = C
	goto c1
c:
	jN = c + 192
	jO = c + 120
	m.StepsLeft = b - 1
	Fn267(m, c+200)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn267(m, c+408)
	a = m.M
	b = m.StepsLeft
	Ff = 4
	co = c + 128 | Ff
	cp = c + 56 | Ff
	Fg = fa
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k0 = Fn268(m, c+200)
	a = m.M
	b = m.StepsLeft
	JU = int64(uint64(k0) >> 32)
	Fh = base.I32_wrap_i64(JU)
	if base.B2i32(uint32(Fh) < uint32(bs))&base.B2i32(144115192370823168 <= uint64(k0)) == 0 {
		goto pT
	}
	Fz = c + 56
	eA = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Tb = base.B2i32(8 < uint32(eA))
	if 8 < uint32(eA) {
		goto pU
	}
	FA = 64
pV:
	FB = *(*int32)(unsafe.Add(a, uint32(Fz+FA)))
	if 8 < uint32(eA) {
		goto pW
	}
	FC = 8
pX:
	if FB != FC {
		goto pY
	}
	bz = c + 56
	Td = m.G0
	hm = Td - 16
	m.G0 = hm
	n4 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if 8 < uint32(a1) {
		goto pZ
	}
	eB = a1
p0:
	if eB == -1 {
		goto c3
	}
	if eB != 0 {
		goto p1
	}
	hn = 0
p2:
	if hn == -1 {
		goto c3
	}
	jT = hn + 1
	if uint32(jT) < uint32(eB) {
		goto p3
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bz)))
	FF = 8
	if uint32(a1) <= uint32(FF) {
		goto p4
	}
	n5 = a1
p5:
	if 8 <= uint32(hn) {
		goto p6
	}
	if 9 <= uint32(a1) {
		goto p7
	}
bu:
	m.G0 = hm + 16
	Te = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Tf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	FO = Te
	FP = Tf
	FQ = cp
p8:
	*(*int64)(unsafe.Add(a, uint32(FP+FO<<3))) = k0 & -4294967296
	n6 = FQ
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tg = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = Tg + 1
	m.StepsLeft = b - 1
	k1 = Fn268(m, c+200)
	a = m.M
	b = m.StepsLeft
	JV = int64(uint64(k1) >> 32)
	if base.B2i32(JV == 0) == 0 {
		goto qa
	}
qb:
	FS = c + 56
	eD = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Th = base.B2i32(8 < uint32(eD))
	if 8 < uint32(eD) {
		goto qc
	}
	FT = 64
qd:
	FU = *(*int32)(unsafe.Add(a, uint32(FS+FT)))
	if 8 < uint32(eD) {
		goto qe
	}
	FV = 8
qf:
	if FU != FV {
		goto qg
	}
	bA = c + 56
	Tj = m.G0
	ho = Tj - 16
	m.G0 = ho
	n7 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(bA)+64))
	if 8 < uint32(a2) {
		goto qh
	}
	eE = a2
qi:
	if eE == -1 {
		goto c4
	}
	if eE != 0 {
		goto qj
	}
	hp = 0
qk:
	if hp == -1 {
		goto c4
	}
	jX = hp + 1
	if uint32(jX) < uint32(eE) {
		goto ql
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bA)))
	FY = 8
	if uint32(a2) <= uint32(FY) {
		goto qm
	}
	n8 = a2
qn:
	if 8 <= uint32(hp) {
		goto qo
	}
	if 9 <= uint32(a2) {
		goto qp
	}
bv:
	m.G0 = ho + 16
	Tk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Tl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F7 = Tk
	F8 = Tl
	F9 = cp
qq:
	*(*int64)(unsafe.Add(a, uint32(F8+F7<<3))) = k1 & -4294967296
	n6 = F9
	goto p9
d:
	Dg = 36
	P = x + Dg
	Q = p + Dg
	Dh = c + 528
	aW = c + 524
	Di = c + 320
	aX = c + 316
	cf = V
	s = W
	cg = X
	ch = aO
	ci = zZ
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+396))
	R3 = base.B2i32(10 < uint32(eq))
	if 10 < uint32(eq) {
		goto qr
	}
	Dj = 196
qs:
	Dk = *(*int32)(unsafe.Add(a, uint32(c+200+Dj)))
	if 10 < uint32(eq) {
		goto qt
	}
	Dl = 10
qu:
	if Dk != Dl {
		goto qv
	}
	R5 = m.G0
	g0 = R5 - 16
	m.G0 = g0
	nK = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	if 10 < uint32(aY) {
		goto qw
	}
	er = aY
qx:
	if er == -1 {
		goto c5
	}
	if er != 0 {
		goto qy
	}
	g1 = 0
qz:
	if g1 == -1 {
		goto c5
	}
	jA = g1 + 1
	if uint32(jA) < uint32(er) {
		goto qA
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aX)))
	Do = 10
	if uint32(aY) <= uint32(Do) {
		goto qB
	}
	nL = aY
qC:
	if 10 <= uint32(g1) {
		goto qD
	}
	if 11 <= uint32(aY) {
		goto qE
	}
bw:
	m.G0 = g0 + 16
	R6 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	R7 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	jE = R6
	Dx = Di
	g2 = R7
qF:
	if jE == 0 {
		goto c6
	}
	Dy = jE << 3
	if Dy == 0 {
		goto c6
	}
	base.MemoryCopy(m, g2+8, g2, Dy)
c6:
	*(*int32)(unsafe.Add(a, uint32(Dx))) = jE + 1
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(g2))) = ci
	et = *(*int32)(unsafe.Add(a, uint32(c)+604))
	R8 = base.B2i32(10 < uint32(et))
	if 10 < uint32(et) {
		goto qG
	}
	Dz = 196
qH:
	DA = *(*int32)(unsafe.Add(a, uint32(c+408+Dz)))
	if 10 < uint32(et) {
		goto qI
	}
	DB = 10
qJ:
	if DA != DB {
		goto qK
	}
	Sa = m.G0
	g3 = Sa - 16
	m.G0 = g3
	nM = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aW)+80))
	if 10 < uint32(aZ) {
		goto qL
	}
	eu = aZ
qM:
	if eu == -1 {
		goto c7
	}
	if eu != 0 {
		goto qN
	}
	g4 = 0
qO:
	if g4 == -1 {
		goto c7
	}
	jF = g4 + 1
	if uint32(jF) < uint32(eu) {
		goto qP
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aW)))
	DE = 10
	if uint32(aZ) <= uint32(DE) {
		goto qQ
	}
	nN = aZ
qR:
	if 10 <= uint32(g4) {
		goto qS
	}
	if 11 <= uint32(aZ) {
		goto qT
	}
bx:
	m.G0 = g3 + 16
	Sb = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Sc = *(*int32)(unsafe.Add(a, uint32(c)+524))
	jJ = Sb
	DN = Dh
	g5 = Sc
qU:
	if jJ == 0 {
		goto c8
	}
	DO = jJ << 3
	if DO == 0 {
		goto c8
	}
	base.MemoryCopy(m, g5+8, g5, DO)
c8:
	*(*int32)(unsafe.Add(a, uint32(DN))) = jJ + 1
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(g5))) = ci
	DP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Sd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if DP == Sd {
		goto c
	}
	DQ = DP - 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DQ
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(DQ))))
	if uint32((g6 - -8192)&65535) <= 63487 {
		goto qV
	}
	DS = c + 8
	g7 = c + 44
	DT = g6 & 65535
	if uint32(DT) < 56320 {
		goto by
	}
	DU = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	Si = *(*int32)(unsafe.Add(a, uint32(g7)))
	if DU == Si {
		goto by
	}
	DV = DU - 2
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(DV))))
	if DW&64512 != 55296 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = DV
	Sj = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	DX = DW<<10 + DT - 56613888
	m.StepsLeft = b - 1
	Sk = Fn256(m, Sj, DX)
	a = m.M
	b = m.StepsLeft
	DZ = DX
	D0 = Sk
qW:
	*(*int32)(unsafe.Add(a, uint32(DS)+4)) = D0
	*(*int32)(unsafe.Add(a, uint32(DS))) = DZ
	Sp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Sq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = Sp
	R = Sq
qX:
	if cj == 1114112 {
		goto c
	}
	if R&1073741312 == 55296 {
		goto qY
	}
	D1 = 0
qZ:
	if R&1073741568 == 55552 {
		goto q0
	}
	cZ = D1 | cj
q1:
	if R&1073741823 != 0 {
		goto q2
	}
	A = cj
q3:
	nO = 1
	if cg&nO == 0 {
		cf = nO
		s = A
		cg = nO
		ch = R
		ci = cZ
		goto x
	}
	if uint32(A) <= 4095 {
		goto q4
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	Sy = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	D8 = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if uint32(A) < uint32(D8) {
		goto q5
	}
	ck = g8 - 2
y:
	if uint32(ck) < uint32(g8) {
		goto q6
	}
	Em = Q
q7:
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	if En != 192 {
		bx = En
		goto bz
	}
	hb = *(*int32)(unsafe.Add(a, uint32(P)+20))
	SE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Eo = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if uint32(A) < uint32(Eo) {
		goto q8
	}
	cl = hb - 2
z:
	if uint32(cl) < uint32(hb) {
		goto q9
	}
	EC = P
ra:
	SK = *(*int32)(unsafe.Add(a, uint32(EC)))
	bx = SK
bz:
	if base.B2i32(bx&2048 == 0)|base.B2i32(uint32(bx&255) < 192) != 0 {
		ew = bx
		jL = A
		jM = R
		goto c9
	}
	if bx&15 == 9 {
		cf = bx
		s = A
		cg = 1
		ch = R
		ci = cZ
		goto x
	}
	ew = bx
	jL = A
	jM = R
c9:
	if cf != 1 {
		c0 = cf
		goto as
	}
	if uint32(s) <= 4095 {
		goto rb
	}
	he = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	SS = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	EG = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if uint32(s) < uint32(EG) {
		goto rc
	}
	cm = he - 2
A:
	if uint32(cm) < uint32(he) {
		goto rd
	}
	EU = Q
re:
	EV = *(*int32)(unsafe.Add(a, uint32(EU)))
	if EV != 192 {
		c0 = EV
		goto as
	}
	hh = *(*int32)(unsafe.Add(a, uint32(P)+20))
	SY = *(*int32)(unsafe.Add(a, uint32(P)+16))
	EW = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if uint32(s) < uint32(EW) {
		goto rf
	}
	cn = hh - 2
B:
	if uint32(cn) < uint32(hh) {
		goto rg
	}
	Fa = P
rh:
	S4 = *(*int32)(unsafe.Add(a, uint32(Fa)))
	c0 = S4
as:
	Fb = 1
	Fc = c0 & 15
	Fd = c0 & 255
	if base.B2i32(Fc == 8)&base.B2i32(192 <= uint32(Fd)) != 0 {
		cf = ew
		s = jL
		cg = Fb
		ch = jM
		ci = cZ
		goto x
	}
	Fe = 10
	if base.B2i32(ee == 0)|base.B2i32(uint32(ew&255) < 192)|(c0&3840|base.B2i32(Fc != Fe))|base.B2i32(ew&15 != Fe) != 0 {
		goto c
	}
	if 191 < uint32(Fd) {
		cf = ew
		s = jL
		cg = Fb
		ch = jM
		ci = cZ
		goto x
	}
	goto c
da:
	V = 1
	W = aN
	X = 0
	goto d
db:
	V = gH
	W = j
	X = 1
	goto d
bA:
	if ap&1073741823 == 0 {
		goto ri
	}
	if ap&65504 != 0 {
		goto rj
	}
	Bj = 0
rk:
	if Bj == 0 {
		goto rl
	}
	Bl = ap & 32767
	if jx == 0 {
		O = gH
		y = Bl
		goto K
	}
	gI = Bl
dc:
	if uint32(j) <= 4095 {
		goto rm
	}
	cT = p + 36
	gJ = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	QV = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	Bm = *(*int32)(unsafe.Add(a, uint32(cT)+28))
	if uint32(j) < uint32(Bm) {
		goto rn
	}
	b9 = gJ - 2
C:
	if uint32(b9) < uint32(gJ) {
		goto ro
	}
	BA = cT
rp:
	Q1 = *(*int32)(unsafe.Add(a, uint32(BA)))
	nq = Q1
rq:
	if nq == 192 {
		goto rr
	}
	ca = nq
rs:
	if uint32(ca&255) < 192 {
		goto rt
	}
	if ca&2048 == 0 {
		goto ru
	}
	if ca&15 == 9 {
		V = ca
		W = j
		X = 1
		goto d
	}
	O = ca
	y = gI
K:
	if uint32(G) <= 4095 {
		goto rv
	}
	cU = p + 36
	gM = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	Re = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	BF = *(*int32)(unsafe.Add(a, uint32(cU)+28))
	if uint32(G) < uint32(BF) {
		goto rw
	}
	cb = gM - 2
D:
	if uint32(cb) < uint32(gM) {
		goto rx
	}
	BT = cU
ry:
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	if BU != 192 {
		em = p
		bw = BU
		goto dd
	}
	cV = x + 36
	gP = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	Rk = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	BV = *(*int32)(unsafe.Add(a, uint32(cV)+28))
	if uint32(G) < uint32(BV) {
		goto rz
	}
	cc = gP - 2
E:
	if uint32(cc) < uint32(gP) {
		goto rA
	}
	B9 = cV
rB:
	Rq = *(*int32)(unsafe.Add(a, uint32(B9)))
	Ca = Rq
rC:
	em = x
	bw = Ca
dd:
	if uint32(y) <= 4095 {
		goto rD
	}
	cW = p + 36
	gS = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	Ry = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	Ce = *(*int32)(unsafe.Add(a, uint32(cW)+28))
	if uint32(y) < uint32(Ce) {
		goto rE
	}
	cd = gS - 2
F:
	if uint32(cd) < uint32(gS) {
		goto rF
	}
	Cs = cW
rG:
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	if Ct != 192 {
		aV = Ct
		en = p
		goto de
	}
	cX = x + 36
	gV = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	RE = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	Cu = *(*int32)(unsafe.Add(a, uint32(cX)+28))
	if uint32(y) < uint32(Cu) {
		goto rH
	}
	ce = gV - 2
G:
	if uint32(ce) < uint32(gV) {
		goto rI
	}
	CI = cX
rJ:
	RK = *(*int32)(unsafe.Add(a, uint32(CI)))
	CJ = RK
rK:
	aV = CJ
	en = x
de:
	if uint32(bw&255) < 192 {
		nE = bw
		goto df
	}
	eo = bw
rL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo&255 == 193 {
		goto rM
	}
	CK = 0
	CL = eo & 15
	if CL != 10 {
		goto rN
	}
	if ee != 0 {
		q = CK
		goto L
	}
	CN = int32(uint32(eo) >> 13)
	RO = *(*int32)(unsafe.Add(a, uint32(em)+16))
	if uint32(RO) <= uint32(CN) {
		goto rO
	}
	RP = *(*int32)(unsafe.Add(a, uint32(em)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(RP+CN<<2)))
	if 192 <= uint32(nD&255) {
		eo = nD
		goto rL
	}
	nE = nD
df:
	q = nE & -65536
L:
	if uint32(aV&255) < 192 {
		nG = aV
		goto dg
	}
	ep = aV
rP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CO = 193
	if ep&255 == CO {
		z = ep - CO
		goto bB
	}
	CP = ep & 15
	if CP != 10 {
		goto rQ
	}
	if ee != 0 {
		goto bC
	}
	CR = int32(uint32(ep) >> 13)
	RT = *(*int32)(unsafe.Add(a, uint32(en)+16))
	if uint32(RT) <= uint32(CR) {
		goto rR
	}
	RU = *(*int32)(unsafe.Add(a, uint32(en)+12))
	nF = *(*int32)(unsafe.Add(a, uint32(RU+CR<<2)))
	if 192 <= uint32(nF&255) {
		ep = nF
		goto rP
	}
	nG = nF
dg:
	z = nG & -65536
bB:
	CS = 0
	CT = 33554432
	if base.B2i32(z == CS)|base.B2i32(q == CS)|base.B2i32(z == q)|(base.B2i32(uint32(q) < uint32(bs))&base.B2i32(uint32(CT) < uint32(q))|base.B2i32(uint32(z) < uint32(bs))&base.B2i32(uint32(CT) < uint32(z))) != 0 {
		goto bC
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if aq != 0 {
		goto rS
	}
	Dc = q
	Dd = z
rT:
	if uint32(Dc) < uint32(Dd) {
		goto rU
	}
	De = 1
rV:
	C = De
	goto b
rW:
	if uint32(ni) < uint32(nk) {
		goto rX
	}
	Bh = 1
rY:
	C = Bh
	goto b
rZ:
	QQ = m.G0
	aU = QQ - 32
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(aU))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 21531136
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = c + 623
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = base.I64_extend_i32_u(aU+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = base.I64_extend_i32_u(aU) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, aU+16, 21531152)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o9:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cR
	zB = cR + b2<<1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = zB
	zC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = zC
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = zC
	ee = ag & 4096
	if ee != 0 {
		goto r0
	}
	m7 = jj
r1:
	zD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	PQ = *(*int32)(unsafe.Add(a, uint32(zD)+4))
	if PQ != 256 {
		goto rZ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Vm = *(*int64)(unsafe.Add(a, uint32(b7)))
	Vn = *(*int64)(unsafe.Add(a, uint32(b7)+12))
	zE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(zE)))
	zH = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = b6
	zI = 1
	zJ = bq + b3<<(uint(zI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = zJ
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = bq
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = bv
	zK = 65535
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = zK
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = zK
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = zH
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = p
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = zG
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = zF
	*(*uint8)(unsafe.Add(a, uint32(c)+403)) = uint8(bv)
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+402)) = uint8(zL)
	*(*uint8)(unsafe.Add(a, uint32(c)+401)) = uint8(m7)
	zM = int32(uint32(ee) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(zM)
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = Vn
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = Vm
	*(*uint8)(unsafe.Add(a, uint32(c)+611)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(c)+610)) = uint8(zL)
	*(*uint8)(unsafe.Add(a, uint32(c)+609)) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint32(c)+608)) = uint8(zM)
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = zF
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = zG
	Vo = *(*int64)(unsafe.Add(a, uint32(b7)))
	Vp = *(*int64)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = b6
	zN = br + b1<<(uint(zI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = zN
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 281470681808895
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = zH
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = Vp
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = Vo
	if b2 == bv {
		goto c
	}
	zO = zB - 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = zO
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(zO))))
	if uint32((gu - -8192)&65535) <= 63487 {
		goto r2
	}
	zP = c + 32
	gv = c + 44
	zQ = gu & 65535
	if uint32(zQ) < 56320 {
		goto bD
	}
	zR = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	PV = *(*int32)(unsafe.Add(a, uint32(gv)))
	if zR == PV {
		goto bD
	}
	zS = zR - 2
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(zS))))
	if zT&64512 != 55296 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = zS
	PW = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	zU = zT<<10 + zQ - 56613888
	m.StepsLeft = b - 1
	PX = Fn256(m, PW, zU)
	a = m.M
	b = m.StepsLeft
	zW = zU
	zX = PX
r3:
	*(*int32)(unsafe.Add(a, uint32(zP)+4)) = zX
	*(*int32)(unsafe.Add(a, uint32(zP))) = zW
	P2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aN = P2
	aO = P3
r4:
	if aN == 1114112 {
		goto c
	}
	if aO&1073741312 == 55296 {
		goto r5
	}
	zY = 0
r6:
	if aO&1073741568 == 55552 {
		goto r7
	}
	zZ = zY | aN
r8:
	z0 = c + 604
	z1 = c + 396
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+288))
	P4 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if m8 == P4 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = m8 + 2
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(m8))))
	if uint32((gw - -8192)&65535) <= 63487 {
		goto r9
	}
	z3 = c + 24
	gx = c + 288
	z4 = gw & 65535
	if 56319 < uint32(z4) {
		goto bE
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	P9 = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	if m9 == P9 {
		goto bE
	}
	z5 = int32(*(*uint16)(unsafe.Add(a, uint32(m9))))
	if z5&64512 != 56320 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = m9 + 2
	Qa = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	z6 = z4<<10 + z5 - 56613888
	m.StepsLeft = b - 1
	Qb = Fn256(m, Qa, z6)
	a = m.M
	b = m.StepsLeft
	z8 = z6
	z9 = Qb
sa:
	*(*int32)(unsafe.Add(a, uint32(z3)+4)) = z9
	*(*int32)(unsafe.Add(a, uint32(z3))) = z8
	Qg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Qh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jk = Qg
	aP = Qh
sb:
	if jk == 1114112 {
		goto da
	}
	if aP&1073741312 == 55296 {
		goto sc
	}
	Aa = 0
sd:
	if aP&1073741568 == 55552 {
		goto se
	}
	jl = Aa | jk
sf:
	Ab = c + 320
	aQ = c + 316
	ef = *(*int32)(unsafe.Add(a, uint32(c)+396))
	Qi = base.B2i32(10 < uint32(ef))
	if 10 < uint32(ef) {
		goto sg
	}
	Ac = 196
sh:
	Ad = *(*int32)(unsafe.Add(a, uint32(c+200+Ac)))
	if 10 < uint32(ef) {
		goto si
	}
	Ae = 10
sj:
	if Ad != Ae {
		goto sk
	}
	Qk = m.G0
	gy = Qk - 16
	m.G0 = gy
	na = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+80))
	if 10 < uint32(aR) {
		goto sl
	}
	eg = aR
sm:
	if eg == -1 {
		goto dh
	}
	if eg != 0 {
		goto sn
	}
	gz = 0
so:
	if gz == -1 {
		goto dh
	}
	jm = gz + 1
	if uint32(jm) < uint32(eg) {
		goto sp
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Ah = 10
	if uint32(aR) <= uint32(Ah) {
		goto sq
	}
	nb = aR
sr:
	if 10 <= uint32(gz) {
		goto ss
	}
	if 11 <= uint32(aR) {
		goto st
	}
bF:
	m.G0 = gy + 16
	Ql = *(*int32)(unsafe.Add(a, uint32(c)+320))
	Qm = *(*int32)(unsafe.Add(a, uint32(c)+316))
	Aq = Ab
	jq = Ql
	gA = Qm
su:
	if jq == 0 {
		goto di
	}
	Ar = jq << 3
	if Ar == 0 {
		goto di
	}
	base.MemoryCopy(m, gA+8, gA, Ar)
di:
	nc = 1
	*(*int32)(unsafe.Add(a, uint32(Aq))) = jq + nc
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(gA))) = jl
	nd = *(*int32)(unsafe.Add(a, uint32(c)+496))
	Qn = *(*int32)(unsafe.Add(a, uint32(c)+500))
	if nd == Qn {
		goto sv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = nd + 2
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(nd))))
	if uint32((gB - -8192)&65535) <= 63487 {
		goto sw
	}
	At = c + 16
	gC = c + 496
	Au = gB & 65535
	if 56319 < uint32(Au) {
		goto bG
	}
	ne = *(*int32)(unsafe.Add(a, uint32(gC)))
	Qs = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if ne == Qs {
		goto bG
	}
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(ne))))
	if Av&64512 != 56320 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = ne + 2
	Qt = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	Aw = Au<<10 + Av - 56613888
	m.StepsLeft = b - 1
	Qu = Fn256(m, Qt, Aw)
	a = m.M
	b = m.StepsLeft
	Ay = Aw
	Az = Qu
sx:
	*(*int32)(unsafe.Add(a, uint32(At)+4)) = Az
	*(*int32)(unsafe.Add(a, uint32(At))) = Ay
	Qz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jr = Qz
	ap = QA
sy:
	if jr == 1114112 {
		goto sz
	}
	if ap&1073741312 == 55296 {
		goto sA
	}
	AA = 0
sB:
	if ap&1073741568 == 55552 {
		goto sC
	}
	gD = AA | jr
sD:
	AB = c + 528
	aS = c + 524
	ei = *(*int32)(unsafe.Add(a, uint32(c)+604))
	QB = base.B2i32(10 < uint32(ei))
	if 10 < uint32(ei) {
		goto sE
	}
	AC = 196
sF:
	AD = *(*int32)(unsafe.Add(a, uint32(c+408+AC)))
	if 10 < uint32(ei) {
		goto sG
	}
	AE = 10
sH:
	if AD != AE {
		goto sI
	}
	QD = m.G0
	gE = QD - 16
	m.G0 = gE
	nf = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	if 10 < uint32(aT) {
		goto sJ
	}
	ej = aT
sK:
	if ej == -1 {
		goto dj
	}
	if ej != 0 {
		goto sL
	}
	gF = 0
sM:
	if gF == -1 {
		goto dj
	}
	js = gF + 1
	if uint32(js) < uint32(ej) {
		goto sN
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aS)))
	AH = 10
	if uint32(aT) <= uint32(AH) {
		goto sO
	}
	ng = aT
sP:
	if 10 <= uint32(gF) {
		goto sQ
	}
	if 11 <= uint32(aT) {
		goto sR
	}
bH:
	m.G0 = gE + 16
	QE = *(*int32)(unsafe.Add(a, uint32(c)+528))
	QF = *(*int32)(unsafe.Add(a, uint32(c)+524))
	jw = QE
	AQ = AB
	gG = QF
sS:
	if jw == 0 {
		goto dk
	}
	AR = jw << 3
	if AR == 0 {
		goto dk
	}
	base.MemoryCopy(m, gG+8, gG, AR)
dk:
	AS = 1
	*(*int32)(unsafe.Add(a, uint32(AQ))) = jw + AS
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(gG))) = gD
	if aO&1073741823 != 0 {
		goto sT
	}
	AW = aN
sU:
	j = AW
	jx = AS
	gH = 1
sV:
	if aP&1073741823 == 0 {
		goto sW
	}
	if aP&65504 != 0 {
		goto sX
	}
	AX = 0
sY:
	if AX == 0 {
		goto sZ
	}
	G = aP & 32767
	goto bA
r0:
	PO = *(*int32)(unsafe.Add(a, uint32(g)))
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(PO)+16)))
	m7 = PP
	goto r1
r2:
	PR = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	PS = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	PT = int32(*(*uint16)(unsafe.Add(a, uint32(PS+int32(uint32(gu)>>5)&2046))))
	PU = *(*int32)(unsafe.Add(a, uint32(PR+(PT+gu&63)<<2)))
	aN = gu
	aO = PU
	goto r4
bD:
	zV = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	PY = *(*int32)(unsafe.Add(a, uint32(zV)+4))
	PZ = int32(*(*uint16)(unsafe.Add(a, uint32(PY)+2046)))
	P0 = *(*int32)(unsafe.Add(a, uint32(zV)+16))
	P1 = *(*int32)(unsafe.Add(a, uint32(PZ<<2+P0+244)))
	zW = 65533
	zX = P1
	goto r3
r5:
	zY = aO << 24
	goto r6
r7:
	zZ = aN | -16777216
	goto r8
r9:
	z2 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	P5 = *(*int32)(unsafe.Add(a, uint32(z2)+16))
	P6 = *(*int32)(unsafe.Add(a, uint32(z2)+4))
	P7 = int32(*(*uint16)(unsafe.Add(a, uint32(P6+int32(uint32(gw)>>5)&2046))))
	P8 = *(*int32)(unsafe.Add(a, uint32(P5+(P7+gw&63)<<2)))
	jk = gw
	aP = P8
	goto sb
bE:
	z7 = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	Qc = *(*int32)(unsafe.Add(a, uint32(z7)+4))
	Qd = int32(*(*uint16)(unsafe.Add(a, uint32(Qc)+2046)))
	Qe = *(*int32)(unsafe.Add(a, uint32(z7)+16))
	Qf = *(*int32)(unsafe.Add(a, uint32(Qd<<2+Qe+244)))
	z8 = 65533
	z9 = Qf
	goto sa
sc:
	Aa = aP << 24
	goto sd
se:
	jl = jk | -16777216
	goto sf
sg:
	Ac = 120
	goto sh
si:
	Ae = ef
	goto sj
sk:
	if 10 < uint32(ef) {
		goto s0
	}
	Af = z1
s1:
	Qj = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if 10 < uint32(ef) {
		goto s2
	}
	Ag = aQ
s3:
	Aq = Af
	jq = Ad
	gA = Ag
	goto su
s0:
	Af = Ab
	goto s1
s2:
	Ag = Qj
	goto s3
at:
	*(*int32)(unsafe.Add(a, uint32(aQ)+80)) = jm
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jp
	goto bF
dl:
	Ap = aR << 3
	if Ap == 0 {
		jp = jo
		goto at
	}
	base.MemoryCopy(m, jo, aQ, Ap)
	jp = jo
	goto at
st:
	An = na << 3
	if An != 0 {
		goto s4
	}
s5:
	*(*int32)(unsafe.Add(a, uint32(aQ)+80)) = na
	Ao = nb << 3
	if base.B2i32(536870911 < uint32(aR))|base.B2i32(2147483645 <= uint32(Ao)) == 0 {
		goto s6
	}
	*(*int32)(unsafe.Add(a, uint32(gy)+12)) = Ao
	*(*int32)(unsafe.Add(a, uint32(gy)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gy+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sp:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sl:
	eg = na
	goto sm
sn:
	gz = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eg)) % 32))
	goto so
sq:
	nb = Ah
	goto sr
ss:
	if aR == jm {
		goto bF
	}
	if 536870910 < uint32(gz) {
		goto bI
	}
	eh = jm << 3
	if 2147483644 < uint32(eh) {
		goto bI
	}
	if uint32(aR) < 11 {
		goto s7
	}
	if 536870911 < uint32(aR) {
		goto bI
	}
	if uint32(nb<<3) < 2147483645 {
		goto s8
	}
bI:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn193(m, 4, eh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s9:
	m.StepsLeft = b - 1
	Am = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Am != 0 {
		jo = Am
		goto dl
	}
	goto au
s8:
	if eh == 0 {
		goto ta
	}
	m.StepsLeft = b - 1
	Al = Fn1064(m, jn, eh)
	a = m.M
	b = m.StepsLeft
	if Al == 0 {
		goto au
	}
	jp = Al
	goto at
s7:
	if eh == 0 {
		goto s9
	}
	m.StepsLeft = b - 1
	Ai = Fn1061(m, eh)
	a = m.M
	b = m.StepsLeft
	if Ai == 0 {
		goto au
	}
	jo = Ai
	goto dl
ta:
	Aj = 0
	m.StepsLeft = b - 1
	Ak = Fn10868(m, 4, Aj)
	a = m.M
	b = m.StepsLeft
	if Ak == Aj {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, jn)
	a = m.M
	b = m.StepsLeft
	jp = Ak
	goto at
s4:
	base.MemoryCopy(m, aQ, jn, An)
	goto s5
s6:
	m.StepsLeft = b - 1
	Fn1062(m, jn)
	a = m.M
	b = m.StepsLeft
	goto bF
sv:
	V = nc
	W = aN
	X = 0
	goto d
sw:
	As = *(*int32)(unsafe.Add(a, uint32(c)+504))
	Qo = *(*int32)(unsafe.Add(a, uint32(As)+16))
	Qp = *(*int32)(unsafe.Add(a, uint32(As)+4))
	Qq = int32(*(*uint16)(unsafe.Add(a, uint32(Qp+int32(uint32(gB)>>5)&2046))))
	Qr = *(*int32)(unsafe.Add(a, uint32(Qo+(Qq+gB&63)<<2)))
	jr = gB
	ap = Qr
	goto sy
bG:
	Ax = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	Qv = *(*int32)(unsafe.Add(a, uint32(Ax)+4))
	Qw = int32(*(*uint16)(unsafe.Add(a, uint32(Qv)+2046)))
	Qx = *(*int32)(unsafe.Add(a, uint32(Ax)+16))
	Qy = *(*int32)(unsafe.Add(a, uint32(Qw<<2+Qx+244)))
	Ay = 65533
	Az = Qy
	goto sx
sz:
	V = nc
	W = aN
	X = 0
	goto d
sA:
	AA = ap << 24
	goto sB
sC:
	gD = jr | -16777216
	goto sD
sE:
	AC = 120
	goto sF
sG:
	AE = ei
	goto sH
sI:
	if 10 < uint32(ei) {
		goto tb
	}
	AF = z0
tc:
	QC = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if 10 < uint32(ei) {
		goto td
	}
	AG = aS
te:
	jw = AD
	AQ = AF
	gG = AG
	goto sS
tb:
	AF = AB
	goto tc
td:
	AG = QC
	goto te
av:
	*(*int32)(unsafe.Add(a, uint32(aS)+80)) = js
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(aS))) = jv
	goto bH
dm:
	AP = aT << 3
	if AP == 0 {
		jv = ju
		goto av
	}
	base.MemoryCopy(m, ju, aS, AP)
	jv = ju
	goto av
sR:
	AN = nf << 3
	if AN != 0 {
		goto tf
	}
tg:
	*(*int32)(unsafe.Add(a, uint32(aS)+80)) = nf
	AO = ng << 3
	if base.B2i32(536870911 < uint32(aT))|base.B2i32(2147483645 <= uint32(AO)) == 0 {
		goto th
	}
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = AO
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gE+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sN:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sJ:
	ej = nf
	goto sK
sL:
	gF = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ej)) % 32))
	goto sM
sO:
	ng = AH
	goto sP
sQ:
	if aT == js {
		goto bH
	}
	if 536870910 < uint32(gF) {
		goto bJ
	}
	ek = js << 3
	if 2147483644 < uint32(ek) {
		goto bJ
	}
	if uint32(aT) < 11 {
		goto ti
	}
	if 536870911 < uint32(aT) {
		goto bJ
	}
	if uint32(ng<<3) < 2147483645 {
		goto tj
	}
bJ:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn193(m, 4, ek)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tk:
	m.StepsLeft = b - 1
	AM = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if AM != 0 {
		ju = AM
		goto dm
	}
	goto aw
tj:
	if ek == 0 {
		goto tl
	}
	m.StepsLeft = b - 1
	AL = Fn1064(m, jt, ek)
	a = m.M
	b = m.StepsLeft
	if AL == 0 {
		goto aw
	}
	jv = AL
	goto av
ti:
	if ek == 0 {
		goto tk
	}
	m.StepsLeft = b - 1
	AI = Fn1061(m, ek)
	a = m.M
	b = m.StepsLeft
	if AI == 0 {
		goto aw
	}
	ju = AI
	goto dm
tl:
	AJ = 0
	m.StepsLeft = b - 1
	AK = Fn10868(m, 4, AJ)
	a = m.M
	b = m.StepsLeft
	if AK == AJ {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, jt)
	a = m.M
	b = m.StepsLeft
	jv = AK
	goto av
tf:
	base.MemoryCopy(m, aS, jt, AN)
	goto tg
th:
	m.StepsLeft = b - 1
	Fn1062(m, jt)
	a = m.M
	b = m.StepsLeft
	goto bH
sT:
	if aO&65504 != 0 {
		goto tm
	}
	AT = 0
tn:
	if AT == 0 {
		goto to
	}
	AW = aO & 32767
	goto sU
tm:
	AT = aO & 1073676288
	goto tn
to:
	AU = 1
	AV = 0
	if aO == AU {
		j = aN
		jx = AV
		gH = 194
		goto sV
	}
	V = AU
	W = aN
	X = AV
	goto d
sW:
	G = jl & 16777215
	goto bA
tp:
	AY = jl & 16777215
	if ap != 1 {
		G = AY
		goto bA
	}
	AZ = 44032
	nh = AY - AZ
	A0 = 588
	ni = base.I32_div_u_s(nh, A0)
	nj = gD&16777215 - AZ
	nk = base.I32_div_u_s(nj, A0)
	if ni != nk {
		goto rW
	}
	A1 = 588
	A2 = 65535
	A3 = 28
	A4 = base.I32_div_u_s((nh-ni*A1)&A2, A3)
	A5 = base.I32_div_u_s((nj-nk*A1)&A2, A3)
	if A4 == A5 {
		goto tq
	}
	if uint32(A4) < uint32(A5) {
		goto tr
	}
	A8 = 1
ts:
	C = A8
	goto b
sX:
	AX = aP & 1073676288
	goto sY
sZ:
	if aP == 1 {
		goto tp
	}
	goto db
tt:
	if uint32(nm) < uint32(nl) {
		goto tu
	}
	A9 = 1
tv:
	C = A9
	goto b
tq:
	A6 = 28
	nl = base.I32_rem_u_s(nj, A6)
	A7 = 0
	nm = base.I32_rem_u_s(nh, A6)
	if base.B2i32(nl == A7)|base.B2i32(nm == A7) != 0 {
		goto c
	}
	if nm != nl {
		goto tt
	}
	goto c
tr:
	A8 = -1
	goto ts
tu:
	A9 = -1
	goto tv
pa:
	QJ = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = int32(uint32(Be) >> 1)
	*(*int32)(unsafe.Add(a, uint32(cS))) = QJ
	QK = *(*int32)(unsafe.Add(a, uint32(el)+4))
	Bf = *(*int32)(unsafe.Add(a, uint32(el)+8))
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(Bf)+8)))
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(Bf)+9)))
	m.StepsLeft = b - 1
	Fn535(m, cS, 25335236, QK, QL, QM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rX:
	Bh = -1
	goto rY
ri:
	Bi = gD & 16777215
	if jx != 0 {
		gI = Bi
		goto dc
	}
	O = gH
	y = Bi
	goto K
rj:
	Bj = ap & 1073676288
	goto rk
rl:
	if ap != 1 {
		goto db
	}
	Bk = gD & 16777215
	if jx == 0 {
		O = gH
		y = Bk
		goto K
	}
	gI = Bk
	goto dc
rm:
	QR = *(*int32)(unsafe.Add(a, uint32(p)+52))
	QS = *(*int32)(unsafe.Add(a, uint32(p)+40))
	QT = int32(*(*uint16)(unsafe.Add(a, uint32(QS+int32(uint32(j)>>5)&134217726))))
	QU = *(*int32)(unsafe.Add(a, uint32(QR+(QT+j&63)<<2)))
	nq = QU
	goto rq
dn:
	b9 = Bz + j&15
	goto C
tw:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rn:
	QW = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+44)))
	if QW != 0 {
		goto tx
	}
	Bn = 1020
ty:
	Bo = Bn + int32(uint32(j)>>14)
	gK = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if uint32(gK) <= uint32(Bo) {
		b9 = gJ - 1
		goto C
	}
	Bp = 1
	Bq = gJ - Bp
	gL = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	QX = int32(*(*uint16)(unsafe.Add(a, uint32(gL+Bo<<(uint(Bp)%32)))))
	Br = QX + int32(uint32(j)>>9)&31
	if uint32(gK) <= uint32(Br) {
		b9 = Bq
		goto C
	}
	nn = int32(uint32(j) >> 4)
	Bs = nn & 31
	Bt = int32(*(*int16)(unsafe.Add(a, uint32(gL+Br<<1))))
	Bu = Bt & 65535
	if 0 <= Bt {
		goto tz
	}
	Bw = gJ - 1
	no = Bu&32767 + (nn&24 | int32(uint32(Bs)>>3))
	if uint32(gK) <= uint32(no) {
		b9 = Bw
		goto C
	}
	Bx = nn & 7
	By = Bx + no + 1
	if uint32(gK) <= uint32(By) {
		b9 = Bw
		goto C
	}
	np = 1
	QZ = int32(*(*uint16)(unsafe.Add(a, uint32(gL+By<<(uint(np)%32)))))
	Q0 = int32(*(*uint16)(unsafe.Add(a, uint32(gL+no<<(uint(np)%32)))))
	Bz = QZ | Q0<<(uint(Bx<<(uint(np)%32)+2)%32)&196608
	goto dn
tx:
	if uint32(Bm) < 4097 {
		goto tw
	}
	Bn = 64
	goto ty
tz:
	Bv = Bu + Bs
	if uint32(gK) <= uint32(Bv) {
		b9 = Bq
		goto C
	}
	QY = int32(*(*uint16)(unsafe.Add(a, uint32(gL+Bv<<1))))
	Bz = QY
	goto dn
ro:
	BA = QV + b9<<2
	goto rp
rr:
	if uint32(j) <= 4095 {
		goto tA
	}
	m.StepsLeft = b - 1
	Q6 = Fn256(m, x+36, j)
	a = m.M
	b = m.StepsLeft
	BB = Q6
tB:
	ca = BB
	goto rs
tA:
	Q2 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	Q3 = *(*int32)(unsafe.Add(a, uint32(x)+40))
	Q4 = int32(*(*uint16)(unsafe.Add(a, uint32(Q3+int32(uint32(j)>>5)&134217726))))
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q2+(Q4+j&63)<<2)))
	BB = Q5
	goto tB
rt:
	O = ca
	y = gI
	goto K
ru:
	O = ca
	y = gI
	goto K
rv:
	Q7 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	BC = G & 63
	BD = int32(uint32(G)>>6) << 1
	Q8 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	Q9 = int32(*(*uint16)(unsafe.Add(a, uint32(BD+Q8))))
	BE = *(*int32)(unsafe.Add(a, uint32(Q7+(BC+Q9)<<2)))
	if BE != 192 {
		em = p
		bw = BE
		goto dd
	}
	Ra = *(*int32)(unsafe.Add(a, uint32(x)+52))
	Rb = *(*int32)(unsafe.Add(a, uint32(x)+40))
	Rc = int32(*(*uint16)(unsafe.Add(a, uint32(Rb+BD))))
	Rd = *(*int32)(unsafe.Add(a, uint32(Ra+(BC+Rc)<<2)))
	Ca = Rd
	goto rC
do:
	cb = BS + G&15
	goto D
tC:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rw:
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+44)))
	if Rf != 0 {
		goto tD
	}
	BG = 1020
tE:
	BH = BG + int32(uint32(G)>>14)
	gN = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if uint32(gN) <= uint32(BH) {
		cb = gM - 1
		goto D
	}
	BI = 1
	BJ = gM - BI
	gO = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	Rg = int32(*(*uint16)(unsafe.Add(a, uint32(gO+BH<<(uint(BI)%32)))))
	BK = Rg + int32(uint32(G)>>9)&31
	if uint32(gN) <= uint32(BK) {
		cb = BJ
		goto D
	}
	nr = int32(uint32(G) >> 4)
	BL = nr & 31
	BM = int32(*(*int16)(unsafe.Add(a, uint32(gO+BK<<1))))
	BN = BM & 65535
	if 0 <= BM {
		goto tF
	}
	BP = gM - 1
	ns = BN&32767 + (nr&24 | int32(uint32(BL)>>3))
	if uint32(gN) <= uint32(ns) {
		cb = BP
		goto D
	}
	BQ = nr & 7
	BR = BQ + ns + 1
	if uint32(gN) <= uint32(BR) {
		cb = BP
		goto D
	}
	nt = 1
	Ri = int32(*(*uint16)(unsafe.Add(a, uint32(gO+BR<<(uint(nt)%32)))))
	Rj = int32(*(*uint16)(unsafe.Add(a, uint32(gO+ns<<(uint(nt)%32)))))
	BS = Ri | Rj<<(uint(BQ<<(uint(nt)%32)+2)%32)&196608
	goto do
tD:
	if uint32(BF) < 4097 {
		goto tC
	}
	BG = 64
	goto tE
tF:
	BO = BN + BL
	if uint32(gN) <= uint32(BO) {
		cb = BJ
		goto D
	}
	Rh = int32(*(*uint16)(unsafe.Add(a, uint32(gO+BO<<1))))
	BS = Rh
	goto do
rx:
	BT = Re + cb<<2
	goto ry
dp:
	cc = B8 + G&15
	goto E
tG:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rz:
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+44)))
	if Rl != 0 {
		goto tH
	}
	BW = 1020
tI:
	BX = BW + int32(uint32(G)>>14)
	gQ = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if uint32(gQ) <= uint32(BX) {
		cc = gP - 1
		goto E
	}
	BY = 1
	BZ = gP - BY
	gR = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	Rm = int32(*(*uint16)(unsafe.Add(a, uint32(gR+BX<<(uint(BY)%32)))))
	B0 = Rm + int32(uint32(G)>>9)&31
	if uint32(gQ) <= uint32(B0) {
		cc = BZ
		goto E
	}
	nu = int32(uint32(G) >> 4)
	B1 = nu & 31
	B2 = int32(*(*int16)(unsafe.Add(a, uint32(gR+B0<<1))))
	B3 = B2 & 65535
	if 0 <= B2 {
		goto tJ
	}
	B5 = gP - 1
	nv = B3&32767 + (nu&24 | int32(uint32(B1)>>3))
	if uint32(gQ) <= uint32(nv) {
		cc = B5
		goto E
	}
	B6 = nu & 7
	B7 = B6 + nv + 1
	if uint32(gQ) <= uint32(B7) {
		cc = B5
		goto E
	}
	nw = 1
	Ro = int32(*(*uint16)(unsafe.Add(a, uint32(gR+B7<<(uint(nw)%32)))))
	Rp = int32(*(*uint16)(unsafe.Add(a, uint32(gR+nv<<(uint(nw)%32)))))
	B8 = Ro | Rp<<(uint(B6<<(uint(nw)%32)+2)%32)&196608
	goto dp
tH:
	if uint32(BV) < 4097 {
		goto tG
	}
	BW = 64
	goto tI
tJ:
	B4 = B3 + B1
	if uint32(gQ) <= uint32(B4) {
		cc = BZ
		goto E
	}
	Rn = int32(*(*uint16)(unsafe.Add(a, uint32(gR+B4<<1))))
	B8 = Rn
	goto dp
rA:
	B9 = Rk + cc<<2
	goto rB
rD:
	Rr = *(*int32)(unsafe.Add(a, uint32(p)+52))
	Cb = y & 63
	Cc = int32(uint32(y)>>6) << 1
	Rs = *(*int32)(unsafe.Add(a, uint32(p)+40))
	Rt = int32(*(*uint16)(unsafe.Add(a, uint32(Cc+Rs))))
	Cd = *(*int32)(unsafe.Add(a, uint32(Rr+(Cb+Rt)<<2)))
	if Cd != 192 {
		aV = Cd
		en = p
		goto de
	}
	Ru = *(*int32)(unsafe.Add(a, uint32(x)+52))
	Rv = *(*int32)(unsafe.Add(a, uint32(x)+40))
	Rw = int32(*(*uint16)(unsafe.Add(a, uint32(Rv+Cc))))
	Rx = *(*int32)(unsafe.Add(a, uint32(Ru+(Cb+Rw)<<2)))
	CJ = Rx
	goto rK
dq:
	cd = Cr + y&15
	goto F
tK:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rE:
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+44)))
	if Rz != 0 {
		goto tL
	}
	Cf = 1020
tM:
	Cg = Cf + int32(uint32(y)>>14)
	gT = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if uint32(gT) <= uint32(Cg) {
		cd = gS - 1
		goto F
	}
	Ch = 1
	Ci = gS - Ch
	gU = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	RA = int32(*(*uint16)(unsafe.Add(a, uint32(gU+Cg<<(uint(Ch)%32)))))
	Cj = RA + int32(uint32(y)>>9)&31
	if uint32(gT) <= uint32(Cj) {
		cd = Ci
		goto F
	}
	nx = int32(uint32(y) >> 4)
	Ck = nx & 31
	Cl = int32(*(*int16)(unsafe.Add(a, uint32(gU+Cj<<1))))
	Cm = Cl & 65535
	if 0 <= Cl {
		goto tN
	}
	Co = gS - 1
	ny = Cm&32767 + (nx&24 | int32(uint32(Ck)>>3))
	if uint32(gT) <= uint32(ny) {
		cd = Co
		goto F
	}
	Cp = nx & 7
	Cq = Cp + ny + 1
	if uint32(gT) <= uint32(Cq) {
		cd = Co
		goto F
	}
	nz = 1
	RC = int32(*(*uint16)(unsafe.Add(a, uint32(gU+Cq<<(uint(nz)%32)))))
	RD = int32(*(*uint16)(unsafe.Add(a, uint32(gU+ny<<(uint(nz)%32)))))
	Cr = RC | RD<<(uint(Cp<<(uint(nz)%32)+2)%32)&196608
	goto dq
tL:
	if uint32(Ce) < 4097 {
		goto tK
	}
	Cf = 64
	goto tM
tN:
	Cn = Cm + Ck
	if uint32(gT) <= uint32(Cn) {
		cd = Ci
		goto F
	}
	RB = int32(*(*uint16)(unsafe.Add(a, uint32(gU+Cn<<1))))
	Cr = RB
	goto dq
rF:
	Cs = Ry + cd<<2
	goto rG
dr:
	ce = CH + y&15
	goto G
tO:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rH:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+44)))
	if RF != 0 {
		goto tP
	}
	Cv = 1020
tQ:
	Cw = Cv + int32(uint32(y)>>14)
	gW = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if uint32(gW) <= uint32(Cw) {
		ce = gV - 1
		goto G
	}
	Cx = 1
	Cy = gV - Cx
	gX = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	RG = int32(*(*uint16)(unsafe.Add(a, uint32(gX+Cw<<(uint(Cx)%32)))))
	Cz = RG + int32(uint32(y)>>9)&31
	if uint32(gW) <= uint32(Cz) {
		ce = Cy
		goto G
	}
	nA = int32(uint32(y) >> 4)
	CA = nA & 31
	CB = int32(*(*int16)(unsafe.Add(a, uint32(gX+Cz<<1))))
	CC = CB & 65535
	if 0 <= CB {
		goto tR
	}
	CE = gV - 1
	nB = CC&32767 + (nA&24 | int32(uint32(CA)>>3))
	if uint32(gW) <= uint32(nB) {
		ce = CE
		goto G
	}
	CF = nA & 7
	CG = CF + nB + 1
	if uint32(gW) <= uint32(CG) {
		ce = CE
		goto G
	}
	nC = 1
	RI = int32(*(*uint16)(unsafe.Add(a, uint32(gX+CG<<(uint(nC)%32)))))
	RJ = int32(*(*uint16)(unsafe.Add(a, uint32(gX+nB<<(uint(nC)%32)))))
	CH = RI | RJ<<(uint(CF<<(uint(nC)%32)+2)%32)&196608
	goto dr
tP:
	if uint32(Cu) < 4097 {
		goto tO
	}
	Cv = 64
	goto tQ
tR:
	CD = CC + CA
	if uint32(gW) <= uint32(CD) {
		ce = Cy
		goto G
	}
	RH = int32(*(*uint16)(unsafe.Add(a, uint32(gX+CD<<1))))
	CH = RH
	goto dr
rI:
	CI = RE + ce<<2
	goto rJ
rM:
	q = eo - 193
	goto L
rN:
	if CL != 6 {
		q = CK
		goto L
	}
	CM = int32(uint32(eo) >> 13)
	RL = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if uint32(RL) <= uint32(CM) {
		q = -196608
		goto L
	}
	RM = *(*int32)(unsafe.Add(a, uint32(em)))
	RN = *(*int32)(unsafe.Add(a, uint32(RM+CM<<3)+4))
	q = RN
	goto L
rO:
	nE = -195323
	goto df
bC:
	cY = 1
	jz = bw & 15
	if base.B2i32(jz != 8)|base.B2i32(uint32(bw&255) < 192) == 0 {
		goto tS
	}
	nJ = aV & 15
	if base.B2i32(nJ != 8)|base.B2i32(uint32(aV&255) < 192) == 0 {
		goto tT
	}
	if base.B2i32(ee == 0)|base.B2i32(uint32(O&255) < 192)|base.B2i32(O&15 != 10) != 0 {
		goto c
	}
	if 192 <= uint32(bw&255) {
		goto tU
	}
	if uint32(aV&255) < 192 {
		goto c
	}
	if nJ == 10 {
		V = O
		W = j
		X = cY
		goto d
	}
	goto c
rQ:
	if CP != 6 {
		goto bC
	}
	CQ = int32(uint32(ep) >> 13)
	RQ = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if uint32(RQ) <= uint32(CQ) {
		z = -196608
		goto bB
	}
	RR = *(*int32)(unsafe.Add(a, uint32(en)))
	RS = *(*int32)(unsafe.Add(a, uint32(RR+CQ<<3)+4))
	z = RS
	goto bB
rR:
	nG = -195323
	goto dg
rS:
	CU = int32(uint32(q) >> 24)
	RV = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if uint32(RV) <= uint32(CU) {
		gY = q
		goto ax
	}
	RW = *(*int32)(unsafe.Add(a, uint32(aq)))
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(RW+CU))))
	CW = 0
	if base.B2i32(CV == CW)&base.B2i32(2 <= uint32(q)) == CW {
		goto tV
	}
	RX = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if uint32(RX) <= uint32(q) {
		gY = q
		goto ax
	}
	CX = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if CX == 0 {
		gY = q
		goto ax
	}
	RY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	nH = RY
	CY = CX << 2
tW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(nH)))
	if uint32(CZ) <= uint32(q|65535) {
		goto tX
	}
	gY = CZ<<24 + q
ax:
	C2 = gY
tY:
	C3 = int32(uint32(z) >> 24)
	RZ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if uint32(RZ) <= uint32(C3) {
		gZ = z
		goto ay
	}
	R0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(R0+C3))))
	C5 = 0
	if base.B2i32(C4 == C5)&base.B2i32(2 <= uint32(z)) == C5 {
		goto tZ
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if uint32(R1) <= uint32(z) {
		gZ = z
		goto ay
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if C6 == 0 {
		gZ = z
		goto ay
	}
	R2 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	nI = R2
	C7 = C6 << 2
t0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(nI)))
	if uint32(C8) <= uint32(z|65535) {
		goto t1
	}
	gZ = C8<<24 + z
ay:
	Db = gZ
t2:
	Dc = C2
	Dd = Db
	goto rT
tV:
	C2 = q&16777215 | CV<<24
	goto tY
tX:
	C0 = 4
	C1 = CY - C0
	if C1 != 0 {
		nH = nH + C0
		CY = C1
		goto tW
	}
	gY = q
	goto ax
tZ:
	Db = z&16777215 | C4<<24
	goto t2
t1:
	C9 = 4
	Da = C7 - C9
	if Da != 0 {
		nI = nI + C9
		C7 = Da
		goto t0
	}
	gZ = z
	goto ay
rU:
	De = -1
	goto rV
tS:
	V = O
	W = j
	X = cY
	goto d
tT:
	V = O
	W = j
	X = cY
	goto d
t3:
	if uint32(aV&255) <= 191 {
		goto t4
	}
	Df = base.B2i32(nJ == 10)
	if Df&base.B2i32(aV&3840 == 0) != 0 {
		goto t5
	}
	if base.B2i32(jz == 10)^Df != 0 {
		V = O
		W = j
		X = cY
		goto d
	}
	goto c
tU:
	if bw&3840|base.B2i32(jz != 10) != 0 {
		goto t3
	}
	V = O
	W = j
	X = cY
	goto d
t4:
	if jz == 10 {
		V = O
		W = j
		X = cY
		goto d
	}
	goto c
t5:
	V = O
	W = j
	X = cY
	goto d
qr:
	Dj = 120
	goto qs
qt:
	Dl = eq
	goto qu
qv:
	if 10 < uint32(eq) {
		goto t6
	}
	Dm = z1
t7:
	R4 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if 10 < uint32(eq) {
		goto t8
	}
	Dn = aX
t9:
	jE = Dk
	Dx = Dm
	g2 = Dn
	goto qF
t6:
	Dm = Di
	goto t7
t8:
	Dn = R4
	goto t9
az:
	*(*int32)(unsafe.Add(a, uint32(aX)+80)) = jA
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(aX))) = jD
	goto bw
ds:
	Dw = aY << 3
	if Dw == 0 {
		jD = jC
		goto az
	}
	base.MemoryCopy(m, jC, aX, Dw)
	jD = jC
	goto az
qE:
	Du = nK << 3
	if Du != 0 {
		goto ua
	}
ub:
	*(*int32)(unsafe.Add(a, uint32(aX)+80)) = nK
	Dv = nL << 3
	if base.B2i32(536870911 < uint32(aY))|base.B2i32(2147483645 <= uint32(Dv)) == 0 {
		goto uc
	}
	*(*int32)(unsafe.Add(a, uint32(g0)+12)) = Dv
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, g0+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qA:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qw:
	er = nK
	goto qx
qy:
	g1 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(er)) % 32))
	goto qz
qB:
	nL = Do
	goto qC
qD:
	if aY == jA {
		goto bw
	}
	if 536870910 < uint32(g1) {
		goto bK
	}
	es = jA << 3
	if 2147483644 < uint32(es) {
		goto bK
	}
	if uint32(aY) < 11 {
		goto ud
	}
	if 536870911 < uint32(aY) {
		goto bK
	}
	if uint32(nL<<3) < 2147483645 {
		goto ue
	}
bK:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn193(m, 4, es)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uf:
	m.StepsLeft = b - 1
	Dt = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Dt != 0 {
		jC = Dt
		goto ds
	}
	goto aA
ue:
	if es == 0 {
		goto ug
	}
	m.StepsLeft = b - 1
	Ds = Fn1064(m, jB, es)
	a = m.M
	b = m.StepsLeft
	if Ds == 0 {
		goto aA
	}
	jD = Ds
	goto az
ud:
	if es == 0 {
		goto uf
	}
	m.StepsLeft = b - 1
	Dp = Fn1061(m, es)
	a = m.M
	b = m.StepsLeft
	if Dp == 0 {
		goto aA
	}
	jC = Dp
	goto ds
ug:
	Dq = 0
	m.StepsLeft = b - 1
	Dr = Fn10868(m, 4, Dq)
	a = m.M
	b = m.StepsLeft
	if Dr == Dq {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, jB)
	a = m.M
	b = m.StepsLeft
	jD = Dr
	goto az
ua:
	base.MemoryCopy(m, aX, jB, Du)
	goto ub
uc:
	m.StepsLeft = b - 1
	Fn1062(m, jB)
	a = m.M
	b = m.StepsLeft
	goto bw
qG:
	Dz = 120
	goto qH
qI:
	DB = et
	goto qJ
qK:
	if 10 < uint32(et) {
		goto uh
	}
	DC = z0
ui:
	R9 = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if 10 < uint32(et) {
		goto uj
	}
	DD = aW
uk:
	jJ = DA
	DN = DC
	g5 = DD
	goto qU
uh:
	DC = Dh
	goto ui
uj:
	DD = R9
	goto uk
aB:
	*(*int32)(unsafe.Add(a, uint32(aW)+80)) = jF
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(aW))) = jI
	goto bx
dt:
	DM = aZ << 3
	if DM == 0 {
		jI = jH
		goto aB
	}
	base.MemoryCopy(m, jH, aW, DM)
	jI = jH
	goto aB
qT:
	DK = nM << 3
	if DK != 0 {
		goto ul
	}
um:
	*(*int32)(unsafe.Add(a, uint32(aW)+80)) = nM
	DL = nN << 3
	if base.B2i32(536870911 < uint32(aZ))|base.B2i32(2147483645 <= uint32(DL)) == 0 {
		goto un
	}
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = DL
	*(*int32)(unsafe.Add(a, uint32(g3)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, g3+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qP:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qL:
	eu = nM
	goto qM
qN:
	g4 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eu)) % 32))
	goto qO
qQ:
	nN = DE
	goto qR
qS:
	if aZ == jF {
		goto bx
	}
	if 536870910 < uint32(g4) {
		goto bL
	}
	ev = jF << 3
	if 2147483644 < uint32(ev) {
		goto bL
	}
	if uint32(aZ) < 11 {
		goto uo
	}
	if 536870911 < uint32(aZ) {
		goto bL
	}
	if uint32(nN<<3) < 2147483645 {
		goto up
	}
bL:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn193(m, 4, ev)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uq:
	m.StepsLeft = b - 1
	DJ = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if DJ != 0 {
		jH = DJ
		goto dt
	}
	goto aC
up:
	if ev == 0 {
		goto ur
	}
	m.StepsLeft = b - 1
	DI = Fn1064(m, jG, ev)
	a = m.M
	b = m.StepsLeft
	if DI == 0 {
		goto aC
	}
	jI = DI
	goto aB
uo:
	if ev == 0 {
		goto uq
	}
	m.StepsLeft = b - 1
	DF = Fn1061(m, ev)
	a = m.M
	b = m.StepsLeft
	if DF == 0 {
		goto aC
	}
	jH = DF
	goto dt
ur:
	DG = 0
	m.StepsLeft = b - 1
	DH = Fn10868(m, 4, DG)
	a = m.M
	b = m.StepsLeft
	if DH == DG {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, jG)
	a = m.M
	b = m.StepsLeft
	jI = DH
	goto aB
ul:
	base.MemoryCopy(m, aW, jG, DK)
	goto um
un:
	m.StepsLeft = b - 1
	Fn1062(m, jG)
	a = m.M
	b = m.StepsLeft
	goto bx
qV:
	DR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Se = *(*int32)(unsafe.Add(a, uint32(DR)+16))
	Sf = *(*int32)(unsafe.Add(a, uint32(DR)+4))
	Sg = int32(*(*uint16)(unsafe.Add(a, uint32(Sf+int32(uint32(g6)>>5)&2046))))
	Sh = *(*int32)(unsafe.Add(a, uint32(Se+(Sg+g6&63)<<2)))
	cj = g6
	R = Sh
	goto qX
by:
	DY = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	Sl = *(*int32)(unsafe.Add(a, uint32(DY)+4))
	Sm = int32(*(*uint16)(unsafe.Add(a, uint32(Sl)+2046)))
	Sn = *(*int32)(unsafe.Add(a, uint32(DY)+16))
	So = *(*int32)(unsafe.Add(a, uint32(Sm<<2+Sn+244)))
	DZ = 65533
	D0 = So
	goto qW
qY:
	D1 = R << 24
	goto qZ
q0:
	cZ = cj | -16777216
	goto q1
q2:
	if R&65504 != 0 {
		goto us
	}
	D2 = 0
ut:
	if D2 == 0 {
		goto uu
	}
	A = R & 32767
	goto q3
us:
	D2 = R & 1073676288
	goto ut
uu:
	D3 = 1
	if R != D3 {
		cf = D3
		s = cj
		cg = 0
		ch = R
		ci = cZ
		goto x
	}
	jK = 1
	D4 = -195323
	if cg&jK == 0 {
		cf = D4
		s = cj
		cg = jK
		ch = jK
		ci = cZ
		goto x
	}
	ew = D4
	jL = cj
	jM = jK
	goto c9
q4:
	Sr = *(*int32)(unsafe.Add(a, uint32(p)+52))
	D5 = A & 63
	D6 = int32(uint32(A)>>6) << 1
	Ss = *(*int32)(unsafe.Add(a, uint32(p)+40))
	St = int32(*(*uint16)(unsafe.Add(a, uint32(D6+Ss))))
	D7 = *(*int32)(unsafe.Add(a, uint32(Sr+(D5+St)<<2)))
	if D7 != 192 {
		bx = D7
		goto bz
	}
	Su = *(*int32)(unsafe.Add(a, uint32(x)+52))
	Sv = *(*int32)(unsafe.Add(a, uint32(x)+40))
	Sw = int32(*(*uint16)(unsafe.Add(a, uint32(Sv+D6))))
	Sx = *(*int32)(unsafe.Add(a, uint32(Su+(D5+Sw)<<2)))
	bx = Sx
	goto bz
du:
	ck = El + A&15
	goto y
uv:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q5:
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if Sz != 0 {
		goto uw
	}
	D9 = 1020
ux:
	Ea = D9 + int32(uint32(A)>>14)
	g9 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(g9) <= uint32(Ea) {
		ck = g8 - 1
		goto y
	}
	Eb = 1
	Ec = g8 - Eb
	ha = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	SA = int32(*(*uint16)(unsafe.Add(a, uint32(ha+Ea<<(uint(Eb)%32)))))
	Ed = SA + int32(uint32(A)>>9)&31
	if uint32(g9) <= uint32(Ed) {
		ck = Ec
		goto y
	}
	nP = int32(uint32(A) >> 4)
	Ee = nP & 31
	Ef = int32(*(*int16)(unsafe.Add(a, uint32(ha+Ed<<1))))
	Eg = Ef & 65535
	if 0 <= Ef {
		goto uy
	}
	Ei = g8 - 1
	nQ = Eg&32767 + (nP&24 | int32(uint32(Ee)>>3))
	if uint32(g9) <= uint32(nQ) {
		ck = Ei
		goto y
	}
	Ej = nP & 7
	Ek = Ej + nQ + 1
	if uint32(g9) <= uint32(Ek) {
		ck = Ei
		goto y
	}
	nR = 1
	SC = int32(*(*uint16)(unsafe.Add(a, uint32(ha+Ek<<(uint(nR)%32)))))
	SD = int32(*(*uint16)(unsafe.Add(a, uint32(ha+nQ<<(uint(nR)%32)))))
	El = SC | SD<<(uint(Ej<<(uint(nR)%32)+2)%32)&196608
	goto du
uw:
	if uint32(D8) < 4097 {
		goto uv
	}
	D9 = 64
	goto ux
uy:
	Eh = Eg + Ee
	if uint32(g9) <= uint32(Eh) {
		ck = Ec
		goto y
	}
	SB = int32(*(*uint16)(unsafe.Add(a, uint32(ha+Eh<<1))))
	El = SB
	goto du
q6:
	Em = Sy + ck<<2
	goto q7
dv:
	cl = EB + A&15
	goto z
uz:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q8:
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+44)))
	if SF != 0 {
		goto uA
	}
	Ep = 1020
uB:
	Eq = Ep + int32(uint32(A)>>14)
	hc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(hc) <= uint32(Eq) {
		cl = hb - 1
		goto z
	}
	Er = 1
	Es = hb - Er
	hd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	SG = int32(*(*uint16)(unsafe.Add(a, uint32(hd+Eq<<(uint(Er)%32)))))
	Et = SG + int32(uint32(A)>>9)&31
	if uint32(hc) <= uint32(Et) {
		cl = Es
		goto z
	}
	nS = int32(uint32(A) >> 4)
	Eu = nS & 31
	Ev = int32(*(*int16)(unsafe.Add(a, uint32(hd+Et<<1))))
	Ew = Ev & 65535
	if 0 <= Ev {
		goto uC
	}
	Ey = hb - 1
	nT = Ew&32767 + (nS&24 | int32(uint32(Eu)>>3))
	if uint32(hc) <= uint32(nT) {
		cl = Ey
		goto z
	}
	Ez = nS & 7
	EA = Ez + nT + 1
	if uint32(hc) <= uint32(EA) {
		cl = Ey
		goto z
	}
	nU = 1
	SI = int32(*(*uint16)(unsafe.Add(a, uint32(hd+EA<<(uint(nU)%32)))))
	SJ = int32(*(*uint16)(unsafe.Add(a, uint32(hd+nT<<(uint(nU)%32)))))
	EB = SI | SJ<<(uint(Ez<<(uint(nU)%32)+2)%32)&196608
	goto dv
uA:
	if uint32(Eo) < 4097 {
		goto uz
	}
	Ep = 64
	goto uB
uC:
	Ex = Ew + Eu
	if uint32(hc) <= uint32(Ex) {
		cl = Es
		goto z
	}
	SH = int32(*(*uint16)(unsafe.Add(a, uint32(hd+Ex<<1))))
	EB = SH
	goto dv
q9:
	EC = SE + cl<<2
	goto ra
rb:
	SL = *(*int32)(unsafe.Add(a, uint32(p)+52))
	ED = s & 63
	EE = int32(uint32(s)>>6) << 1
	SM = *(*int32)(unsafe.Add(a, uint32(p)+40))
	SN = int32(*(*uint16)(unsafe.Add(a, uint32(EE+SM))))
	EF = *(*int32)(unsafe.Add(a, uint32(SL+(ED+SN)<<2)))
	if EF != 192 {
		c0 = EF
		goto as
	}
	SO = *(*int32)(unsafe.Add(a, uint32(x)+52))
	SP = *(*int32)(unsafe.Add(a, uint32(x)+40))
	SQ = int32(*(*uint16)(unsafe.Add(a, uint32(SP+EE))))
	SR = *(*int32)(unsafe.Add(a, uint32(SO+(ED+SQ)<<2)))
	c0 = SR
	goto as
dw:
	cm = ET + s&15
	goto A
uD:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rc:
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if ST != 0 {
		goto uE
	}
	EH = 1020
uF:
	EI = EH + int32(uint32(s)>>14)
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(hf) <= uint32(EI) {
		cm = he - 1
		goto A
	}
	EJ = 1
	EK = he - EJ
	hg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	SU = int32(*(*uint16)(unsafe.Add(a, uint32(hg+EI<<(uint(EJ)%32)))))
	EL = SU + int32(uint32(s)>>9)&31
	if uint32(hf) <= uint32(EL) {
		cm = EK
		goto A
	}
	nV = int32(uint32(s) >> 4)
	EM = nV & 31
	EN = int32(*(*int16)(unsafe.Add(a, uint32(hg+EL<<1))))
	EO = EN & 65535
	if 0 <= EN {
		goto uG
	}
	EQ = he - 1
	nW = EO&32767 + (nV&24 | int32(uint32(EM)>>3))
	if uint32(hf) <= uint32(nW) {
		cm = EQ
		goto A
	}
	ER = nV & 7
	ES = ER + nW + 1
	if uint32(hf) <= uint32(ES) {
		cm = EQ
		goto A
	}
	nX = 1
	SW = int32(*(*uint16)(unsafe.Add(a, uint32(hg+ES<<(uint(nX)%32)))))
	SX = int32(*(*uint16)(unsafe.Add(a, uint32(hg+nW<<(uint(nX)%32)))))
	ET = SW | SX<<(uint(ER<<(uint(nX)%32)+2)%32)&196608
	goto dw
uE:
	if uint32(EG) < 4097 {
		goto uD
	}
	EH = 64
	goto uF
uG:
	EP = EO + EM
	if uint32(hf) <= uint32(EP) {
		cm = EK
		goto A
	}
	SV = int32(*(*uint16)(unsafe.Add(a, uint32(hg+EP<<1))))
	ET = SV
	goto dw
rd:
	EU = SS + cm<<2
	goto re
dx:
	cn = E9 + s&15
	goto B
uH:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rf:
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+44)))
	if SZ != 0 {
		goto uI
	}
	EX = 1020
uJ:
	EY = EX + int32(uint32(s)>>14)
	hi = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(hi) <= uint32(EY) {
		cn = hh - 1
		goto B
	}
	EZ = 1
	E0 = hh - EZ
	hj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	S0 = int32(*(*uint16)(unsafe.Add(a, uint32(hj+EY<<(uint(EZ)%32)))))
	E1 = S0 + int32(uint32(s)>>9)&31
	if uint32(hi) <= uint32(E1) {
		cn = E0
		goto B
	}
	nY = int32(uint32(s) >> 4)
	E2 = nY & 31
	E3 = int32(*(*int16)(unsafe.Add(a, uint32(hj+E1<<1))))
	E4 = E3 & 65535
	if 0 <= E3 {
		goto uK
	}
	E6 = hh - 1
	nZ = E4&32767 + (nY&24 | int32(uint32(E2)>>3))
	if uint32(hi) <= uint32(nZ) {
		cn = E6
		goto B
	}
	E7 = nY & 7
	E8 = E7 + nZ + 1
	if uint32(hi) <= uint32(E8) {
		cn = E6
		goto B
	}
	n0 = 1
	S2 = int32(*(*uint16)(unsafe.Add(a, uint32(hj+E8<<(uint(n0)%32)))))
	S3 = int32(*(*uint16)(unsafe.Add(a, uint32(hj+nZ<<(uint(n0)%32)))))
	E9 = S2 | S3<<(uint(E7<<(uint(n0)%32)+2)%32)&196608
	goto dx
uI:
	if uint32(EW) < 4097 {
		goto uH
	}
	EX = 64
	goto uJ
uK:
	E5 = E4 + E2
	if uint32(hi) <= uint32(E5) {
		cn = E0
		goto B
	}
	S1 = int32(*(*uint16)(unsafe.Add(a, uint32(hj+E5<<1))))
	E9 = S1
	goto dx
rg:
	Fa = SY + cn<<2
	goto rh
aD:
	if ag&1024 == 0 {
		goto bM
	}
	Ug = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Uh = base.B2i32(8 < uint32(kw))
	if 8 < uint32(kw) {
		goto uL
	}
	kx = c + 128
uM:
	Ui = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if 8 < uint32(kw) {
		goto uN
	}
	Im = kw
uO:
	e0 = kx + Im<<3
	Uj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ky = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Uk = base.B2i32(8 < uint32(ky))
	if 8 < uint32(ky) {
		goto uP
	}
	kz = c + 56
uQ:
	Ul = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 8 < uint32(ky) {
		goto uR
	}
	In = ky
uS:
	e1 = kz + In<<3
	if km == 0 {
		goto uT
	}
	c8 = kz
	Iw = kx
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uo = base.B2i32(c8 == e1)
	if c8 == e1 {
		goto uU
	}
	Ix = 8
uV:
	Iy = c8 + Ix
	if c8 == e1 {
		goto uW
	}
	Iz = c8
uX:
	J1 = *(*int64)(unsafe.Add(a, uint32(Iz)))
	IA = base.I32_wrap_i64(int64(uint64(J1)>>16)) & 65535
	if IA == 0 {
		c8 = Iy
		goto dy
	}
	e3 = Iw
uY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Up = base.B2i32(e3 == e0)
	if e3 == e0 {
		goto uZ
	}
	IB = 8
u0:
	IC = e3 + IB
	if e3 == e0 {
		goto u1
	}
	ID = e3
u2:
	J2 = *(*int64)(unsafe.Add(a, uint32(ID)))
	if J2&4294901760 == 0 {
		e3 = IC
		goto uY
	}
	IE = 49152
	kC = base.I32_wrap_i64(J1) & IE
	kD = base.I32_wrap_i64(J2) & IE
	if kC == kD {
		goto u3
	}
	Uq = base.B2i32(uint32(kC) < uint32(kD))
	if uint32(kC) < uint32(kD) {
		goto u4
	}
	IF = 1
u5:
	if ag&256 == 0 {
		C = IF
		goto b
	}
	if uint32(kC) < uint32(kD) {
		goto u6
	}
	IG = -1
u7:
	C = IG
	goto b
i:
	if uint32(c5) < uint32(c6) {
		goto u8
	}
	Il = 1
u9:
	C = Il
	goto b
H:
	Id = int32(uint32(Y) >> 24)
	if uint32(HP) <= uint32(Id) {
		c5 = ar
		c6 = Y
		goto i
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(a8)))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(Ud+Id))))
	If = 0
	if base.B2i32(Ie == If)&base.B2i32(2 <= uint32(Y)) == If {
		goto va
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if uint32(Ue) <= uint32(Y) {
		c5 = ar
		c6 = Y
		goto i
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if Ig == 0 {
		c5 = ar
		c6 = Y
		goto i
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ox = Uf
	Ih = Ig << 2
vb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(ox)))
	if uint32(Ii) <= uint32(Y|65535) {
		goto vc
	}
	c5 = ar
	c6 = Ii<<24 + Y
	goto i
vd:
	Ub = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if uint32(Ub) <= uint32(S) {
		ar = S
		goto H
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if H8 == 0 {
		ar = S
		goto H
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ow = Uc
	H9 = H8 << 2
ve:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(ow)))
	if uint32(Ia) <= uint32(S|65535) {
		goto vf
	}
	ar = Ia<<24 + S
	goto H
vg:
	hC = op
	cr = HR
	c2 = HT
	c3 = HS
vh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = c3 + hC<<3
	eW = c3
vi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T4 = base.B2i32(eW == hD)
	if eW == hD {
		goto vj
	}
	HV = 8
vk:
	ks = eW + HV
	if eW == hD {
		goto vl
	}
	HW = eW
vm:
	T5 = *(*int32)(unsafe.Add(a, uint32(HW)+4))
	if 33554431 < uint32(T5-1) {
		eW = ks
		goto vi
	}
	HX = int32(uint32(hD-ks) >> 3)
	oq = hC + (HX ^ -1)
	if uint32(oq) <= uint32(hC) {
		goto vn
	}
	hH = hC
	hI = oq
	goto b3
vo:
	if uint32(kq) < uint32(oo) {
		goto vp
	}
	HU = 1
vq:
	C = HU
	goto b
vr:
	TY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	TZ = base.B2i32(8 < uint32(cq))
	if 8 < uint32(cq) {
		goto vs
	}
	op = cq
vt:
	if op == 0 {
		goto aD
	}
	T0 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+192))
	T1 = base.B2i32(8 < uint32(kr))
	if 8 < uint32(kr) {
		goto vu
	}
	HR = kr
vv:
	T2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 8 < uint32(cq) {
		goto vw
	}
	HS = c + 56
vx:
	T3 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if 8 < uint32(kr) {
		goto vy
	}
	HT = c + 128
vz:
	goto vg
vA:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a8 == 0 {
		c5 = S
		c6 = Y
		goto i
	}
	HO = int32(uint32(S) >> 24)
	HP = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if uint32(HP) <= uint32(HO) {
		ar = S
		goto H
	}
	TX = *(*int32)(unsafe.Add(a, uint32(a8)))
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(TX+HO))))
	if base.B2i32(HQ == 0)&base.B2i32(2 <= uint32(S)) != 0 {
		goto vd
	}
	ar = S&16777215 | HQ<<24
	goto H
vB:
	HF = 7
	kl = ag & HF
	if kl != HF {
		goto vC
	}
	HG = kl
vD:
	if uint32(kl) < 4 {
		goto vE
	}
	km = HG
vF:
	if km == 0 {
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ag&2048 != 0 {
		goto vr
	}
	TP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+192))
	TQ = base.B2i32(8 < uint32(kn))
	if 8 < uint32(kn) {
		goto vG
	}
	hA = c + 128
vH:
	TR = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if 8 < uint32(kn) {
		goto vI
	}
	ko = kn
vJ:
	TS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	TT = base.B2i32(8 < uint32(cq))
	if 8 < uint32(cq) {
		goto vK
	}
	hB = c + 56
vL:
	TU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 8 < uint32(cq) {
		goto vM
	}
	kp = cq
vN:
	c1 = hB
	HH = hA
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TV = base.B2i32(c1 == hB+kp<<3)
	if c1 == hB+kp<<3 {
		goto vO
	}
	HI = 8
vP:
	HJ = c1 + HI
	if c1 == hB+kp<<3 {
		goto vQ
	}
	HK = c1
vR:
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(HK)+2)))
	if kq == 0 {
		c1 = HJ
		goto dz
	}
	eV = HH
vS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TW = base.B2i32(eV == hA+ko<<3)
	if eV == hA+ko<<3 {
		goto vT
	}
	HL = 8
vU:
	HM = eV + HL
	if eV == hA+ko<<3 {
		goto vV
	}
	HN = eV
vW:
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(HN)+2)))
	if oo == 0 {
		eV = HM
		goto vS
	}
	if oo != kq {
		goto vo
	}
	if kq != 256 {
		c1 = HJ
		HH = HM
		goto dz
	}
	goto aD
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k2 = Fn268(m, c+408)
	a = m.M
	b = m.StepsLeft
	JW = int64(uint64(k2) >> 32)
	Gt = base.I32_wrap_i64(JW)
	if base.B2i32(uint32(Gt) < uint32(bs))&base.B2i32(144115192370823168 <= uint64(k2)) == 0 {
		goto vX
	}
	GL = c + 128
	eM = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Ty = base.B2i32(8 < uint32(eM))
	if 8 < uint32(eM) {
		goto vY
	}
	GM = 64
vZ:
	GN = *(*int32)(unsafe.Add(a, uint32(GL+GM)))
	if 8 < uint32(eM) {
		goto v0
	}
	GO = 8
v1:
	if GN != GO {
		goto v2
	}
	bD = c + 128
	TA = m.G0
	hu = TA - 16
	m.G0 = hu
	of = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(bD)+64))
	if 8 < uint32(a5) {
		goto v3
	}
	eN = a5
v4:
	if eN == -1 {
		goto dA
	}
	if eN != 0 {
		goto v5
	}
	hv = 0
v6:
	if hv == -1 {
		goto dA
	}
	j9 = hv + 1
	if uint32(j9) < uint32(eN) {
		goto v7
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bD)))
	GR = 8
	if uint32(a5) <= uint32(GR) {
		goto v8
	}
	og = a5
v9:
	if 8 <= uint32(hv) {
		goto wa
	}
	if 9 <= uint32(a5) {
		goto wb
	}
bO:
	m.G0 = hu + 16
	TB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	TC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	G1 = co
	G2 = TB
	G3 = TC
wc:
	*(*int64)(unsafe.Add(a, uint32(G3+G2<<3))) = k2 & -4294967296
	oh = G1
wd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TD = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = TD + 1
	m.StepsLeft = b - 1
	k3 = Fn268(m, c+408)
	a = m.M
	b = m.StepsLeft
	JX = int64(uint64(k3) >> 32)
	if base.B2i32(JX == 0) == 0 {
		goto we
	}
wf:
	G5 = c + 128
	eP = *(*int32)(unsafe.Add(a, uint32(c)+192))
	TE = base.B2i32(8 < uint32(eP))
	if 8 < uint32(eP) {
		goto wg
	}
	G6 = 64
wh:
	G7 = *(*int32)(unsafe.Add(a, uint32(G5+G6)))
	if 8 < uint32(eP) {
		goto wi
	}
	G8 = 8
wj:
	if G7 != G8 {
		goto wk
	}
	bE = c + 128
	TG = m.G0
	hw = TG - 16
	m.G0 = hw
	oi = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if 8 < uint32(a6) {
		goto wl
	}
	eQ = a6
wm:
	if eQ == -1 {
		goto dB
	}
	if eQ != 0 {
		goto wn
	}
	hx = 0
wo:
	if hx == -1 {
		goto dB
	}
	kd = hx + 1
	if uint32(kd) < uint32(eQ) {
		goto wp
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bE)))
	Hb = 8
	if uint32(a6) <= uint32(Hb) {
		goto wq
	}
	oj = a6
wr:
	if 8 <= uint32(hx) {
		goto ws
	}
	if 9 <= uint32(a6) {
		goto wt
	}
bP:
	m.G0 = hw + 16
	TH = *(*int32)(unsafe.Add(a, uint32(c)+132))
	TI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Hk = co
	Hl = TH
	Hm = TI
wu:
	*(*int64)(unsafe.Add(a, uint32(Hm+Hl<<3))) = k3 & -4294967296
	oh = Hk
	goto wd
pT:
	Fi = c + 56
	ex = *(*int32)(unsafe.Add(a, uint32(c)+120))
	S5 = base.B2i32(8 < uint32(ex))
	if 8 < uint32(ex) {
		goto wv
	}
	Fj = 64
ww:
	Fk = *(*int32)(unsafe.Add(a, uint32(Fi+Fj)))
	if 8 < uint32(ex) {
		goto wx
	}
	Fl = 8
wy:
	if Fk != Fl {
		goto wz
	}
	by = c + 56
	S7 = m.G0
	hk = S7 - 16
	m.G0 = hk
	n1 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if 8 < uint32(a0) {
		goto wA
	}
	ey = a0
wB:
	if ey == -1 {
		goto dC
	}
	if ey != 0 {
		goto wC
	}
	hl = 0
wD:
	if hl == -1 {
		goto dC
	}
	jP = hl + 1
	if uint32(jP) < uint32(ey) {
		goto wE
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(by)))
	Fo = 8
	if uint32(a0) <= uint32(Fo) {
		goto wF
	}
	n2 = a0
wG:
	if 8 <= uint32(hl) {
		goto wH
	}
	if 9 <= uint32(a0) {
		goto wI
	}
bQ:
	m.G0 = hk + 16
	S8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	S9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	n3 = cp
	Fx = S8
	Fy = S9
wJ:
	*(*int64)(unsafe.Add(a, uint32(Fy+Fx<<3))) = k0
	Ta = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = Ta + 1
	if JU == 0 {
		goto c2
	}
	S = Fh
	Gs = Fg
	goto bN
wv:
	Fj = 4
	goto ww
wx:
	Fl = ex
	goto wy
wz:
	if 8 < uint32(ex) {
		goto wK
	}
	Fm = jO
wL:
	S6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 8 < uint32(ex) {
		goto wM
	}
	Fn = Fi
wN:
	n3 = Fm
	Fx = Fk
	Fy = Fn
	goto wJ
wK:
	Fm = cp
	goto wL
wM:
	Fn = S6
	goto wN
aE:
	*(*int32)(unsafe.Add(a, uint32(by)+64)) = jP
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(by))) = jS
	goto bQ
dD:
	Fw = a0 << 3
	if Fw == 0 {
		jS = jR
		goto aE
	}
	base.MemoryCopy(m, jR, by, Fw)
	jS = jR
	goto aE
wI:
	Fu = n1 << 3
	if Fu != 0 {
		goto wO
	}
wP:
	*(*int32)(unsafe.Add(a, uint32(by)+64)) = n1
	Fv = n2 << 3
	if base.B2i32(536870911 < uint32(a0))|base.B2i32(2147483641 <= uint32(Fv)) == 0 {
		goto wQ
	}
	*(*int32)(unsafe.Add(a, uint32(hk)+12)) = Fv
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hk+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wE:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wA:
	ey = n1
	goto wB
wC:
	hl = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ey)) % 32))
	goto wD
wF:
	n2 = Fo
	goto wG
wH:
	if a0 == jP {
		goto bQ
	}
	if 536870910 < uint32(hl) {
		goto bR
	}
	ez = jP << 3
	if 2147483640 < uint32(ez) {
		goto bR
	}
	if uint32(a0) < 9 {
		goto wR
	}
	if 536870911 < uint32(a0) {
		goto bR
	}
	if uint32(n2<<3) < 2147483641 {
		goto wS
	}
bR:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn193(m, 8, ez)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wT:
	m.StepsLeft = b - 1
	Ft = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Ft != 0 {
		jR = Ft
		goto dD
	}
	goto aF
wS:
	if ez == 0 {
		goto wU
	}
	m.StepsLeft = b - 1
	Fs = Fn1064(m, jQ, ez)
	a = m.M
	b = m.StepsLeft
	if Fs == 0 {
		goto aF
	}
	jS = Fs
	goto aE
wR:
	if ez == 0 {
		goto wT
	}
	m.StepsLeft = b - 1
	Fp = Fn1061(m, ez)
	a = m.M
	b = m.StepsLeft
	if Fp == 0 {
		goto aF
	}
	jR = Fp
	goto dD
wU:
	Fq = 0
	m.StepsLeft = b - 1
	Fr = Fn10868(m, 8, Fq)
	a = m.M
	b = m.StepsLeft
	if Fr == Fq {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, jQ)
	a = m.M
	b = m.StepsLeft
	jS = Fr
	goto aE
wO:
	base.MemoryCopy(m, by, jQ, Fu)
	goto wP
wQ:
	m.StepsLeft = b - 1
	Fn1062(m, jQ)
	a = m.M
	b = m.StepsLeft
	goto bQ
pU:
	FA = 4
	goto pV
pW:
	FC = eA
	goto pX
pY:
	Tc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 8 < uint32(eA) {
		goto wV
	}
	FD = Fz
wW:
	if 8 < uint32(eA) {
		goto wX
	}
	FE = jO
wY:
	FO = FB
	FP = FD
	FQ = FE
	goto p8
wV:
	FD = Tc
	goto wW
wX:
	FE = cp
	goto wY
aG:
	*(*int32)(unsafe.Add(a, uint32(bz)+64)) = jT
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(bz))) = jW
	goto bu
dE:
	FN = a1 << 3
	if FN == 0 {
		jW = jV
		goto aG
	}
	base.MemoryCopy(m, jV, bz, FN)
	jW = jV
	goto aG
p7:
	FL = n4 << 3
	if FL != 0 {
		goto wZ
	}
w0:
	*(*int32)(unsafe.Add(a, uint32(bz)+64)) = n4
	FM = n5 << 3
	if base.B2i32(536870911 < uint32(a1))|base.B2i32(2147483641 <= uint32(FM)) == 0 {
		goto w1
	}
	*(*int32)(unsafe.Add(a, uint32(hm)+12)) = FM
	*(*int32)(unsafe.Add(a, uint32(hm)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hm+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p3:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pZ:
	eB = n4
	goto p0
p1:
	hn = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eB)) % 32))
	goto p2
p4:
	n5 = FF
	goto p5
p6:
	if a1 == jT {
		goto bu
	}
	if 536870910 < uint32(hn) {
		goto bS
	}
	eC = jT << 3
	if 2147483640 < uint32(eC) {
		goto bS
	}
	if uint32(a1) < 9 {
		goto w2
	}
	if 536870911 < uint32(a1) {
		goto bS
	}
	if uint32(n5<<3) < 2147483641 {
		goto w3
	}
bS:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn193(m, 8, eC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w4:
	m.StepsLeft = b - 1
	FK = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if FK != 0 {
		jV = FK
		goto dE
	}
	goto aH
w3:
	if eC == 0 {
		goto w5
	}
	m.StepsLeft = b - 1
	FJ = Fn1064(m, jU, eC)
	a = m.M
	b = m.StepsLeft
	if FJ == 0 {
		goto aH
	}
	jW = FJ
	goto aG
w2:
	if eC == 0 {
		goto w4
	}
	m.StepsLeft = b - 1
	FG = Fn1061(m, eC)
	a = m.M
	b = m.StepsLeft
	if FG == 0 {
		goto aH
	}
	jV = FG
	goto dE
w5:
	FH = 0
	m.StepsLeft = b - 1
	FI = Fn10868(m, 8, FH)
	a = m.M
	b = m.StepsLeft
	if FI == FH {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, jU)
	a = m.M
	b = m.StepsLeft
	jW = FI
	goto aG
wZ:
	base.MemoryCopy(m, bz, jU, FL)
	goto w0
w1:
	m.StepsLeft = b - 1
	Fn1062(m, jU)
	a = m.M
	b = m.StepsLeft
	goto bu
w6:
	Ga = c + 56
	eG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Tm = base.B2i32(8 < uint32(eG))
	if 8 < uint32(eG) {
		goto w7
	}
	Gb = 64
w8:
	Gc = *(*int32)(unsafe.Add(a, uint32(Ga+Gb)))
	if 8 < uint32(eG) {
		goto w9
	}
	Gd = 8
xa:
	if Gc != Gd {
		goto xb
	}
	bB = c + 56
	To = m.G0
	hq = To - 16
	m.G0 = hq
	n9 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(bB)+64))
	if 8 < uint32(a3) {
		goto xc
	}
	eH = a3
xd:
	if eH == -1 {
		goto dF
	}
	if eH != 0 {
		goto xe
	}
	hr = 0
xf:
	if hr == -1 {
		goto dF
	}
	j1 = hr + 1
	if uint32(j1) < uint32(eH) {
		goto xg
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	Gg = 8
	if uint32(a3) <= uint32(Gg) {
		goto xh
	}
	oa = a3
xi:
	if 8 <= uint32(hr) {
		goto xj
	}
	if 9 <= uint32(a3) {
		goto xk
	}
bT:
	m.G0 = hq + 16
	Tp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Tq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ob = cp
	Gp = Tp
	Gq = Tq
xl:
	*(*int64)(unsafe.Add(a, uint32(Gq+Gp<<3))) = k1
	Gr = 1
	Tr = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = Tr + Gr
	S = FR
	Gs = Gr
	goto bN
qa:
	FR = base.I32_wrap_i64(JV)
	if base.B2i32(uint32(bs) <= uint32(FR))|base.B2i32(uint64(k1) < 144115192370823168) != 0 {
		goto w6
	}
	goto qb
qc:
	FT = 4
	goto qd
qe:
	FV = eD
	goto qf
qg:
	Ti = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 8 < uint32(eD) {
		goto xm
	}
	FW = FS
xn:
	if 8 < uint32(eD) {
		goto xo
	}
	FX = jO
xp:
	F7 = FU
	F8 = FW
	F9 = FX
	goto qq
xm:
	FW = Ti
	goto xn
xo:
	FX = cp
	goto xp
aI:
	*(*int32)(unsafe.Add(a, uint32(bA)+64)) = jX
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(bA))) = j0
	goto bv
dG:
	F6 = a2 << 3
	if F6 == 0 {
		j0 = jZ
		goto aI
	}
	base.MemoryCopy(m, jZ, bA, F6)
	j0 = jZ
	goto aI
qp:
	F4 = n7 << 3
	if F4 != 0 {
		goto xq
	}
xr:
	*(*int32)(unsafe.Add(a, uint32(bA)+64)) = n7
	F5 = n8 << 3
	if base.B2i32(536870911 < uint32(a2))|base.B2i32(2147483641 <= uint32(F5)) == 0 {
		goto xs
	}
	*(*int32)(unsafe.Add(a, uint32(ho)+12)) = F5
	*(*int32)(unsafe.Add(a, uint32(ho)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ho+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ql:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qh:
	eE = n7
	goto qi
qj:
	hp = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eE)) % 32))
	goto qk
qm:
	n8 = FY
	goto qn
qo:
	if a2 == jX {
		goto bv
	}
	if 536870910 < uint32(hp) {
		goto bU
	}
	eF = jX << 3
	if 2147483640 < uint32(eF) {
		goto bU
	}
	if uint32(a2) < 9 {
		goto xt
	}
	if 536870911 < uint32(a2) {
		goto bU
	}
	if uint32(n8<<3) < 2147483641 {
		goto xu
	}
bU:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn193(m, 8, eF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xv:
	m.StepsLeft = b - 1
	F3 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if F3 != 0 {
		jZ = F3
		goto dG
	}
	goto aJ
xu:
	if eF == 0 {
		goto xw
	}
	m.StepsLeft = b - 1
	F2 = Fn1064(m, jY, eF)
	a = m.M
	b = m.StepsLeft
	if F2 == 0 {
		goto aJ
	}
	j0 = F2
	goto aI
xt:
	if eF == 0 {
		goto xv
	}
	m.StepsLeft = b - 1
	FZ = Fn1061(m, eF)
	a = m.M
	b = m.StepsLeft
	if FZ == 0 {
		goto aJ
	}
	jZ = FZ
	goto dG
xw:
	F0 = 0
	m.StepsLeft = b - 1
	F1 = Fn10868(m, 8, F0)
	a = m.M
	b = m.StepsLeft
	if F1 == F0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, jY)
	a = m.M
	b = m.StepsLeft
	j0 = F1
	goto aI
xq:
	base.MemoryCopy(m, bA, jY, F4)
	goto xr
xs:
	m.StepsLeft = b - 1
	Fn1062(m, jY)
	a = m.M
	b = m.StepsLeft
	goto bv
w7:
	Gb = 4
	goto w8
w9:
	Gd = eG
	goto xa
xb:
	if 8 < uint32(eG) {
		goto xx
	}
	Ge = jO
xy:
	Tn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 8 < uint32(eG) {
		goto xz
	}
	Gf = Ga
xA:
	ob = Ge
	Gp = Gc
	Gq = Gf
	goto xl
xx:
	Ge = cp
	goto xy
xz:
	Gf = Tn
	goto xA
aK:
	*(*int32)(unsafe.Add(a, uint32(bB)+64)) = j1
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(bB))) = j4
	goto bT
dH:
	Go = a3 << 3
	if Go == 0 {
		j4 = j3
		goto aK
	}
	base.MemoryCopy(m, j3, bB, Go)
	j4 = j3
	goto aK
xk:
	Gm = n9 << 3
	if Gm != 0 {
		goto xB
	}
xC:
	*(*int32)(unsafe.Add(a, uint32(bB)+64)) = n9
	Gn = oa << 3
	if base.B2i32(536870911 < uint32(a3))|base.B2i32(2147483641 <= uint32(Gn)) == 0 {
		goto xD
	}
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = Gn
	*(*int32)(unsafe.Add(a, uint32(hq)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hq+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xg:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xc:
	eH = n9
	goto xd
xe:
	hr = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eH)) % 32))
	goto xf
xh:
	oa = Gg
	goto xi
xj:
	if a3 == j1 {
		goto bT
	}
	if 536870910 < uint32(hr) {
		goto bV
	}
	eI = j1 << 3
	if 2147483640 < uint32(eI) {
		goto bV
	}
	if uint32(a3) < 9 {
		goto xE
	}
	if 536870911 < uint32(a3) {
		goto bV
	}
	if uint32(oa<<3) < 2147483641 {
		goto xF
	}
bV:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn193(m, 8, eI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xG:
	m.StepsLeft = b - 1
	Gl = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Gl != 0 {
		j3 = Gl
		goto dH
	}
	goto aL
xF:
	if eI == 0 {
		goto xH
	}
	m.StepsLeft = b - 1
	Gk = Fn1064(m, j2, eI)
	a = m.M
	b = m.StepsLeft
	if Gk == 0 {
		goto aL
	}
	j4 = Gk
	goto aK
xE:
	if eI == 0 {
		goto xG
	}
	m.StepsLeft = b - 1
	Gh = Fn1061(m, eI)
	a = m.M
	b = m.StepsLeft
	if Gh == 0 {
		goto aL
	}
	j3 = Gh
	goto dH
xH:
	Gi = 0
	m.StepsLeft = b - 1
	Gj = Fn10868(m, 8, Gi)
	a = m.M
	b = m.StepsLeft
	if Gj == Gi {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, j2)
	a = m.M
	b = m.StepsLeft
	j4 = Gj
	goto aK
xB:
	base.MemoryCopy(m, bB, j2, Gm)
	goto xC
xD:
	m.StepsLeft = b - 1
	Fn1062(m, j2)
	a = m.M
	b = m.StepsLeft
	goto bT
dI:
	if S != Y {
		goto vA
	}
	if S != 1 {
		Fg = on
		goto c2
	}
	goto vB
vX:
	Gu = c + 128
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Ts = base.B2i32(8 < uint32(eJ))
	if 8 < uint32(eJ) {
		goto xI
	}
	Gv = 64
xJ:
	Gw = *(*int32)(unsafe.Add(a, uint32(Gu+Gv)))
	if 8 < uint32(eJ) {
		goto xK
	}
	Gx = 8
xL:
	if Gw != Gx {
		goto xM
	}
	bC = c + 128
	Tu = m.G0
	hs = Tu - 16
	m.G0 = hs
	oc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(bC)+64))
	if 8 < uint32(a4) {
		goto xN
	}
	eK = a4
xO:
	if eK == -1 {
		goto dJ
	}
	if eK != 0 {
		goto xP
	}
	ht = 0
xQ:
	if ht == -1 {
		goto dJ
	}
	j5 = ht + 1
	if uint32(j5) < uint32(eK) {
		goto xR
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	GA = 8
	if uint32(a4) <= uint32(GA) {
		goto xS
	}
	od = a4
xT:
	if 8 <= uint32(ht) {
		goto xU
	}
	if 9 <= uint32(a4) {
		goto xV
	}
bW:
	m.G0 = hs + 16
	Tv = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Tw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	oe = co
	GJ = Tv
	GK = Tw
xW:
	*(*int64)(unsafe.Add(a, uint32(GK+GJ<<3))) = k2
	Tx = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = Tx + 1
	if JW == 0 {
		goto bN
	}
	Y = Gt
	on = Gs
	goto dI
xI:
	Gv = 4
	goto xJ
xK:
	Gx = eJ
	goto xL
xM:
	if 8 < uint32(eJ) {
		goto xX
	}
	Gy = jN
xY:
	Tt = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if 8 < uint32(eJ) {
		goto xZ
	}
	Gz = Gu
x0:
	oe = Gy
	GJ = Gw
	GK = Gz
	goto xW
xX:
	Gy = co
	goto xY
xZ:
	Gz = Tt
	goto x0
aM:
	*(*int32)(unsafe.Add(a, uint32(bC)+64)) = j5
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(bC))) = j8
	goto bW
dK:
	GI = a4 << 3
	if GI == 0 {
		j8 = j7
		goto aM
	}
	base.MemoryCopy(m, j7, bC, GI)
	j8 = j7
	goto aM
xV:
	GG = oc << 3
	if GG != 0 {
		goto x1
	}
x2:
	*(*int32)(unsafe.Add(a, uint32(bC)+64)) = oc
	GH = od << 3
	if base.B2i32(536870911 < uint32(a4))|base.B2i32(2147483641 <= uint32(GH)) == 0 {
		goto x3
	}
	*(*int32)(unsafe.Add(a, uint32(hs)+12)) = GH
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hs+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xR:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xN:
	eK = oc
	goto xO
xP:
	ht = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eK)) % 32))
	goto xQ
xS:
	od = GA
	goto xT
xU:
	if a4 == j5 {
		goto bW
	}
	if 536870910 < uint32(ht) {
		goto bX
	}
	eL = j5 << 3
	if 2147483640 < uint32(eL) {
		goto bX
	}
	if uint32(a4) < 9 {
		goto x4
	}
	if 536870911 < uint32(a4) {
		goto bX
	}
	if uint32(od<<3) < 2147483641 {
		goto x5
	}
bX:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn193(m, 8, eL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x6:
	m.StepsLeft = b - 1
	GF = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if GF != 0 {
		j7 = GF
		goto dK
	}
	goto aN
x5:
	if eL == 0 {
		goto x7
	}
	m.StepsLeft = b - 1
	GE = Fn1064(m, j6, eL)
	a = m.M
	b = m.StepsLeft
	if GE == 0 {
		goto aN
	}
	j8 = GE
	goto aM
x4:
	if eL == 0 {
		goto x6
	}
	m.StepsLeft = b - 1
	GB = Fn1061(m, eL)
	a = m.M
	b = m.StepsLeft
	if GB == 0 {
		goto aN
	}
	j7 = GB
	goto dK
x7:
	GC = 0
	m.StepsLeft = b - 1
	GD = Fn10868(m, 8, GC)
	a = m.M
	b = m.StepsLeft
	if GD == GC {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, j6)
	a = m.M
	b = m.StepsLeft
	j8 = GD
	goto aM
x1:
	base.MemoryCopy(m, bC, j6, GG)
	goto x2
x3:
	m.StepsLeft = b - 1
	Fn1062(m, j6)
	a = m.M
	b = m.StepsLeft
	goto bW
vY:
	GM = 4
	goto vZ
v0:
	GO = eM
	goto v1
v2:
	if 8 < uint32(eM) {
		goto x8
	}
	GP = jN
x9:
	Tz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if 8 < uint32(eM) {
		goto ya
	}
	GQ = GL
yb:
	G1 = GP
	G2 = GN
	G3 = GQ
	goto wc
x8:
	GP = co
	goto x9
ya:
	GQ = Tz
	goto yb
aO:
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = j9
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(bD))) = kc
	goto bO
dL:
	GZ = a5 << 3
	if GZ == 0 {
		kc = kb
		goto aO
	}
	base.MemoryCopy(m, kb, bD, GZ)
	kc = kb
	goto aO
wb:
	GX = of << 3
	if GX != 0 {
		goto yc
	}
yd:
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = of
	GY = og << 3
	if base.B2i32(536870911 < uint32(a5))|base.B2i32(2147483641 <= uint32(GY)) == 0 {
		goto ye
	}
	*(*int32)(unsafe.Add(a, uint32(hu)+12)) = GY
	*(*int32)(unsafe.Add(a, uint32(hu)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hu+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v7:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v3:
	eN = of
	goto v4
v5:
	hv = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eN)) % 32))
	goto v6
v8:
	og = GR
	goto v9
wa:
	if a5 == j9 {
		goto bO
	}
	if 536870910 < uint32(hv) {
		goto bY
	}
	eO = j9 << 3
	if 2147483640 < uint32(eO) {
		goto bY
	}
	if uint32(a5) < 9 {
		goto yf
	}
	if 536870911 < uint32(a5) {
		goto bY
	}
	if uint32(og<<3) < 2147483641 {
		goto yg
	}
bY:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn193(m, 8, eO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yh:
	m.StepsLeft = b - 1
	GW = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if GW != 0 {
		kb = GW
		goto dL
	}
	goto aP
yg:
	if eO == 0 {
		goto yi
	}
	m.StepsLeft = b - 1
	GV = Fn1064(m, ka, eO)
	a = m.M
	b = m.StepsLeft
	if GV == 0 {
		goto aP
	}
	kc = GV
	goto aO
yf:
	if eO == 0 {
		goto yh
	}
	m.StepsLeft = b - 1
	GS = Fn1061(m, eO)
	a = m.M
	b = m.StepsLeft
	if GS == 0 {
		goto aP
	}
	kb = GS
	goto dL
yi:
	GT = 0
	m.StepsLeft = b - 1
	GU = Fn10868(m, 8, GT)
	a = m.M
	b = m.StepsLeft
	if GU == GT {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, ka)
	a = m.M
	b = m.StepsLeft
	kc = GU
	goto aO
yc:
	base.MemoryCopy(m, bD, ka, GX)
	goto yd
ye:
	m.StepsLeft = b - 1
	Fn1062(m, ka)
	a = m.M
	b = m.StepsLeft
	goto bO
yj:
	Hn = c + 128
	eS = *(*int32)(unsafe.Add(a, uint32(c)+192))
	TJ = base.B2i32(8 < uint32(eS))
	if 8 < uint32(eS) {
		goto yk
	}
	Ho = 64
yl:
	Hp = *(*int32)(unsafe.Add(a, uint32(Hn+Ho)))
	if 8 < uint32(eS) {
		goto ym
	}
	Hq = 8
yn:
	if Hp != Hq {
		goto yo
	}
	bF = c + 128
	TL = m.G0
	hy = TL - 16
	m.G0 = hy
	ok = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if 8 < uint32(a7) {
		goto yp
	}
	eT = a7
yq:
	if eT == -1 {
		goto dM
	}
	if eT != 0 {
		goto yr
	}
	hz = 0
ys:
	if hz == -1 {
		goto dM
	}
	kh = hz + 1
	if uint32(kh) < uint32(eT) {
		goto yt
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bF)))
	Ht = 8
	if uint32(a7) <= uint32(Ht) {
		goto yu
	}
	ol = a7
yv:
	if 8 <= uint32(hz) {
		goto yw
	}
	if 9 <= uint32(a7) {
		goto yx
	}
bZ:
	m.G0 = hy + 16
	TM = *(*int32)(unsafe.Add(a, uint32(c)+132))
	TN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	om = co
	HC = TM
	HD = TN
yy:
	*(*int64)(unsafe.Add(a, uint32(HD+HC<<3))) = k3
	HE = 1
	TO = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(om))) = TO + HE
	Y = G4
	on = HE
	goto dI
we:
	G4 = base.I32_wrap_i64(JX)
	if base.B2i32(uint32(bs) <= uint32(G4))|base.B2i32(uint64(k3) < 144115192370823168) != 0 {
		goto yj
	}
	goto wf
wg:
	G6 = 4
	goto wh
wi:
	G8 = eP
	goto wj
wk:
	if 8 < uint32(eP) {
		goto yz
	}
	G9 = jN
yA:
	TF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if 8 < uint32(eP) {
		goto yB
	}
	Ha = G5
yC:
	Hk = G9
	Hl = G7
	Hm = Ha
	goto wu
yz:
	G9 = co
	goto yA
yB:
	Ha = TF
	goto yC
aQ:
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = kd
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bE))) = kg
	goto bP
dN:
	Hj = a6 << 3
	if Hj == 0 {
		kg = kf
		goto aQ
	}
	base.MemoryCopy(m, kf, bE, Hj)
	kg = kf
	goto aQ
wt:
	Hh = oi << 3
	if Hh != 0 {
		goto yD
	}
yE:
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = oi
	Hi = oj << 3
	if base.B2i32(536870911 < uint32(a6))|base.B2i32(2147483641 <= uint32(Hi)) == 0 {
		goto yF
	}
	*(*int32)(unsafe.Add(a, uint32(hw)+12)) = Hi
	*(*int32)(unsafe.Add(a, uint32(hw)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hw+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wp:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wl:
	eQ = oi
	goto wm
wn:
	hx = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eQ)) % 32))
	goto wo
wq:
	oj = Hb
	goto wr
ws:
	if a6 == kd {
		goto bP
	}
	if 536870910 < uint32(hx) {
		goto b0
	}
	eR = kd << 3
	if 2147483640 < uint32(eR) {
		goto b0
	}
	if uint32(a6) < 9 {
		goto yG
	}
	if 536870911 < uint32(a6) {
		goto b0
	}
	if uint32(oj<<3) < 2147483641 {
		goto yH
	}
b0:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn193(m, 8, eR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yI:
	m.StepsLeft = b - 1
	Hg = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Hg != 0 {
		kf = Hg
		goto dN
	}
	goto aR
yH:
	if eR == 0 {
		goto yJ
	}
	m.StepsLeft = b - 1
	Hf = Fn1064(m, ke, eR)
	a = m.M
	b = m.StepsLeft
	if Hf == 0 {
		goto aR
	}
	kg = Hf
	goto aQ
yG:
	if eR == 0 {
		goto yI
	}
	m.StepsLeft = b - 1
	Hc = Fn1061(m, eR)
	a = m.M
	b = m.StepsLeft
	if Hc == 0 {
		goto aR
	}
	kf = Hc
	goto dN
yJ:
	Hd = 0
	m.StepsLeft = b - 1
	He = Fn10868(m, 8, Hd)
	a = m.M
	b = m.StepsLeft
	if He == Hd {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1062(m, ke)
	a = m.M
	b = m.StepsLeft
	kg = He
	goto aQ
yD:
	base.MemoryCopy(m, bE, ke, Hh)
	goto yE
yF:
	m.StepsLeft = b - 1
	Fn1062(m, ke)
	a = m.M
	b = m.StepsLeft
	goto bP
yk:
	Ho = 4
	goto yl
ym:
	Hq = eS
	goto yn
yo:
	if 8 < uint32(eS) {
		goto yK
	}
	Hr = jN
yL:
	TK = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if 8 < uint32(eS) {
		goto yM
	}
	Hs = Hn
yN:
	om = Hr
	HC = Hp
	HD = Hs
	goto yy
yK:
	Hr = co
	goto yL
yM:
	Hs = TK
	goto yN
aS:
	*(*int32)(unsafe.Add(a, uint32(bF)+64)) = kh
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(bF))) = kk
	goto bZ
dO:
	HB = a7 << 3
	if HB == 0 {
		kk = kj
		goto aS
	}
	base.MemoryCopy(m, kj, bF, HB)
	kk = kj
	goto aS
yx:
	Hz = ok << 3
	if Hz != 0 {
		goto yO
	}
yP:
	*(*int32)(unsafe.Add(a, uint32(bF)+64)) = ok
	HA = ol << 3
	if base.B2i32(536870911 < uint32(a7))|base.B2i32(2147483641 <= uint32(HA)) == 0 {
		goto yQ
	}
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = HA
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hy+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yt:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yp:
	eT = ok
	goto yq
yr:
	hz = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eT)) % 32))
	goto ys
yu:
	ol = Ht
	goto yv
yw:
	if a7 == kh {
		goto bZ
	}
	if 536870910 < uint32(hz) {
		goto b1
	}
	eU = kh << 3
	if 2147483640 < uint32(eU) {
		goto b1
	}
	if uint32(a7) < 9 {
		goto yR
	}
	if 536870911 < uint32(a7) {
		goto b1
	}
	if uint32(ol<<3) < 2147483641 {
		goto yS
	}
b1:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn193(m, 8, eU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yT:
	m.StepsLeft = b - 1
	Hy = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Hy != 0 {
		kj = Hy
		goto dO
	}
	goto aT
yS:
	if eU == 0 {
		goto yU
	}
	m.StepsLeft = b - 1
	Hx = Fn1064(m, ki, eU)
	a = m.M
	b = m.StepsLeft
	if Hx == 0 {
		goto aT
	}
	kk = Hx
	goto aS
yR:
	if eU == 0 {
		goto yT
	}
	m.StepsLeft = b - 1
	Hu = Fn1061(m, eU)
	a = m.M
	b = m.StepsLeft
	if Hu == 0 {
		goto aT
	}
	kj = Hu
	goto dO
yU:
	Hv = 0
	m.StepsLeft = b - 1
	Hw = Fn10868(m, 8, Hv)
	a = m.M
	b = m.StepsLeft
	if Hw == Hv {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1062(m, ki)
	a = m.M
	b = m.StepsLeft
	kk = Hw
	goto aS
yO:
	base.MemoryCopy(m, bF, ki, Hz)
	goto yP
yQ:
	m.StepsLeft = b - 1
	Fn1062(m, ki)
	a = m.M
	b = m.StepsLeft
	goto bZ
vC:
	HG = 3
	goto vD
vE:
	km = kl
	goto vF
vG:
	hA = TP
	goto vH
vI:
	ko = TR
	goto vJ
vK:
	hB = TS
	goto vL
vM:
	kp = TU
	goto vN
vO:
	HI = 0
	goto vP
vQ:
	HK = 22688752
	goto vR
vT:
	HL = 0
	goto vU
vV:
	HN = 22688752
	goto vW
vs:
	op = TY
	goto vt
vu:
	HR = T0
	goto vv
vw:
	HS = T2
	goto vx
vy:
	HT = T3
	goto vz
vp:
	HU = -1
	goto vq
vj:
	HV = 0
	goto vk
vl:
	HW = 22688752
	goto vm
yV:
	if hD != ks {
		hC = HX
		cr = H0
		c2 = or
		c3 = ks
		goto vh
	}
	goto aD
yW:
	kv = 0
	ov = 21531104
	Ua = m.G0
	k = Ua - 32
	m.G0 = k
	if uint32(kv) <= uint32(cr) {
		goto yX
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = kv
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	JZ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(k+12) | JZ
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(k+8) | JZ
	m.StepsLeft = b - 1
	Fn197(m, 8389200, k+16, ov)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vn:
	kt = c2 + cr<<3
	eX = c2
yY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T6 = base.B2i32(eX == kt)
	if eX == kt {
		goto yZ
	}
	HY = 8
y0:
	or = eX + HY
	if eX == kt {
		goto y1
	}
	HZ = eX
y2:
	T7 = *(*int32)(unsafe.Add(a, uint32(HZ)+4))
	if 33554431 < uint32(T7-1) {
		eX = or
		goto yY
	}
	H0 = int32(uint32(kt-or) >> 3)
	eY = cr + (H0 ^ -1)
	if uint32(cr) < uint32(eY) {
		goto yW
	}
	H1 = 3
	c4 = c3 + oq<<(uint(H1)%32)
	H2 = c2 + eY<<(uint(H1)%32)
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H3 = c4 - 8
	T8 = base.B2i32(c4 == c3)
	if c4 == c3 {
		goto y3
	}
	os = H3
y4:
	if c4 == c3 {
		goto y5
	}
	H4 = H3
y6:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(H4)+2)))
	if ku == 0 {
		c4 = os
		goto dP
	}
	eZ = H2
y7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H5 = eZ - 8
	T9 = base.B2i32(c2 == eZ)
	if c2 == eZ {
		goto y8
	}
	ot = H5
y9:
	if c2 == eZ {
		goto za
	}
	H6 = H5
zb:
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(H6)+2)))
	if ou == 0 {
		eZ = ot
		goto y7
	}
	if ou == ku {
		goto zc
	}
	if uint32(ku) < uint32(ou) {
		goto zd
	}
	H7 = 1
ze:
	C = H7
	goto b
yZ:
	HY = 0
	goto y0
y1:
	HZ = 22688752
	goto y2
y3:
	os = c4
	goto y4
y5:
	H4 = 22688752
	goto y6
y8:
	ot = eZ
	goto y9
za:
	H6 = 22688752
	goto zb
zc:
	if ku == 256 {
		goto yV
	}
	c4 = os
	H2 = ot
	goto dP
zd:
	H7 = -1
	goto ze
zf:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	J0 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(k+12) | J0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(k+8) | J0
	m.StepsLeft = b - 1
	Fn197(m, 8389257, k+16, ov)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yX:
	if base.B2i32(uint32(kv) <= uint32(eY))|base.B2i32(uint32(cr) < uint32(eY)) != 0 {
		goto zf
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = kv
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = eY
	JY = 154618822656
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(k+12) | JY
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(k+8) | JY
	m.StepsLeft = b - 1
	Fn197(m, 8389105, k+16, ov)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vf:
	Ib = 4
	Ic = H9 - Ib
	if Ic != 0 {
		ow = ow + Ib
		H9 = Ic
		goto ve
	}
	ar = S
	goto H
va:
	c5 = ar
	c6 = Y&16777215 | Ie<<24
	goto i
vc:
	Ij = 4
	Ik = Ih - Ij
	if Ik != 0 {
		ox = ox + Ij
		Ih = Ik
		goto vb
	}
	c5 = ar
	c6 = Y
	goto i
u8:
	Il = -1
	goto u9
bM:
	IJ = 0
	if ag&6 == IJ {
		C = IJ
		goto b
	}
	if ag&1536 == 512 {
		goto zg
	}
	oy = 16191
zh:
	Us = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Ut = base.B2i32(8 < uint32(kE))
	if 8 < uint32(kE) {
		goto zi
	}
	kF = c + 128
zj:
	Uu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if 8 < uint32(kE) {
		goto zk
	}
	IK = kE
zl:
	e4 = kF + IK<<3
	Uv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Uw = base.B2i32(8 < uint32(kG))
	if 8 < uint32(kG) {
		goto zm
	}
	kH = c + 56
zn:
	Ux = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 8 < uint32(kG) {
		goto zo
	}
	IL = kG
zp:
	e5 = kH + IL<<3
	oz = 0
	IM = kF
	c9 = kH
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uy = base.B2i32(c9 == e5)
	if c9 == e5 {
		goto zq
	}
	IN = 8
zr:
	IO = c9 + IN
	if c9 == e5 {
		goto zs
	}
	IP = c9
zt:
	J3 = *(*int64)(unsafe.Add(a, uint32(IP)))
	IQ = base.I32_wrap_i64(J3)
	IR = oz | IQ
	e6 = IQ & oy
	oA = e6 & 65535
	if oA == 0 {
		oz = IR
		c9 = IO
		goto dQ
	}
	IS = IR
	e7 = IM
zu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uz = base.B2i32(e7 == e4)
	if e7 == e4 {
		goto zv
	}
	IT = 8
zw:
	IU = e7 + IT
	if e7 == e4 {
		goto zx
	}
	IV = e7
zy:
	J4 = *(*int64)(unsafe.Add(a, uint32(IV)))
	IW = base.I32_wrap_i64(J4)
	oB = IS | IW
	e8 = IW & oy
	IX = e8 & 65535
	if IX == 0 {
		IS = oB
		e7 = IU
		goto zu
	}
	if IX != oA {
		goto zz
	}
	if oA != 256 {
		oz = oB
		IM = IU
		c9 = IO
		goto dQ
	}
	IY = 0
	if base.B2i32(oB&192 == IY)&(on^-1)|base.B2i32(uint32(km) < 3) != 0 {
		C = IY
		goto b
	}
	da = kH
	IZ = kF
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UA = base.B2i32(da == e5)
	if da == e5 {
		goto zA
	}
	I0 = da
zB:
	if da == e5 {
		goto zC
	}
	I1 = 8
zD:
	I2 = da + I1
	J5 = *(*int64)(unsafe.Add(a, uint32(I0)))
	I3 = base.I32_wrap_i64(J5)
	if uint32(I3&65535) < 257 {
		goto zE
	}
	H = I3 | -193
zF:
	if H == 0 {
		da = I2
		goto dR
	}
	e9 = IZ
zG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UB = base.B2i32(e9 == e4)
	if e9 == e4 {
		goto zH
	}
	I4 = 8
zI:
	I5 = e9 + I4
	if e9 == e4 {
		goto zJ
	}
	I6 = e9
zK:
	J6 = *(*int64)(unsafe.Add(a, uint32(I6)))
	I7 = base.I32_wrap_i64(J6)
	if 257 <= uint32(I7&65535) {
		goto zL
	}
	J7 = int64(uint64(J6) >> 32)
	if J7 == 0 {
		e9 = I5
		goto zG
	}
	Z = base.I32_wrap_i64(J7)
zM:
	if H != Z {
		goto zN
	}
	if H != 1 {
		da = I2
		IZ = I5
		goto dR
	}
	kI = c + 408
	UC = *(*int32)(unsafe.Add(a, uint32(kI)+80))
	if 7 <= uint32(UC) {
		goto zO
	}
zP:
	UE = *(*int32)(unsafe.Add(a, uint32(kI)+196))
	if 11 <= uint32(UE) {
		goto zQ
	}
zR:
	kJ = c + 200
	UG = *(*int32)(unsafe.Add(a, uint32(kJ)+80))
	if 7 <= uint32(UG) {
		goto zS
	}
zT:
	UI = *(*int32)(unsafe.Add(a, uint32(kJ)+196))
	if 11 <= uint32(UI) {
		goto zU
	}
zV:
	UK = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 9 <= uint32(UK) {
		goto zW
	}
zX:
	I8 = 0
	UM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if uint32(UM) < 9 {
		f = c
		kM = I8
		goto bt
	}
	Jw = I8
	goto c1
uL:
	kx = Ug
	goto uM
uN:
	Im = Ui
	goto uO
uP:
	kz = Uj
	goto uQ
uR:
	In = Ul
	goto uS
zY:
	Ur = base.B2i32(uint32(kA) < uint32(kB))
	if uint32(kA) < uint32(kB) {
		goto zZ
	}
	IH = -1
z0:
	if ag&256 != 0 {
		C = IH
		goto b
	}
	if uint32(kA) < uint32(kB) {
		goto z1
	}
	II = 1
z2:
	C = II
	goto b
uT:
	c7 = kz
	Io = kx
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Um = base.B2i32(c7 == e1)
	if c7 == e1 {
		goto z3
	}
	Ip = 8
z4:
	Iq = c7 + Ip
	if c7 == e1 {
		goto z5
	}
	Ir = c7
z6:
	k4 = *(*int64)(unsafe.Add(a, uint32(Ir)))
	if base.B2i32(k4&4294967295 == 0)|base.B2i32(uint64(k4) < 4294967296) != 0 {
		c7 = Iq
		goto dS
	}
	e2 = Io
z7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Un = base.B2i32(e2 == e0)
	if e2 == e0 {
		goto z8
	}
	Is = 8
z9:
	It = e2 + Is
	if e2 == e0 {
		goto Aa
	}
	Iu = e2
Ab:
	oK = *(*int64)(unsafe.Add(a, uint32(Iu)))
	if base.B2i32(oK&4294967295 == 0)|base.B2i32(uint64(oK) < 4294967296) != 0 {
		e2 = It
		goto z7
	}
	Iv = 49152
	kA = base.I32_wrap_i64(k4) & Iv
	kB = base.I32_wrap_i64(oK) & Iv
	if kA != kB {
		goto zY
	}
	if k4&4294901760 != 16777216 {
		c7 = Iq
		Io = It
		goto dS
	}
	goto bM
z3:
	Ip = 0
	goto z4
z5:
	Ir = 22688752
	goto z6
z8:
	Is = 0
	goto z9
Aa:
	Iu = 22688752
	goto Ab
uU:
	Ix = 0
	goto uV
uW:
	Iz = 22688752
	goto uX
uZ:
	IB = 0
	goto u0
u1:
	ID = 22688752
	goto u2
u3:
	if IA == 256 {
		goto bM
	}
	c8 = Iy
	Iw = IC
	goto dy
u4:
	IF = -1
	goto u5
u6:
	IG = 1
	goto u7
zZ:
	IH = 1
	goto z0
z1:
	II = -1
	goto z2
zg:
	oy = -193
	goto zh
zi:
	kF = Us
	goto zj
zk:
	IK = Uu
	goto zl
zm:
	kH = Uv
	goto zn
zo:
	IL = Ux
	goto zp
zz:
	if ag&256 == 0 {
		kK = e8
		kL = e6
		goto b2
	}
	if uint32(e6&65535) < 257 {
		hG = e6
		goto dT
	}
	if J3&4294901760 == 0 {
		goto Ac
	}
	hG = e6 ^ -16384
dT:
	if uint32(e8&65535) <= 256 {
		kK = e8
		kL = hG
		goto b2
	}
	if J4&4294901760 == 0 {
		goto Ad
	}
	kK = e8 ^ -16384
	kL = hG
b2:
	Ju = 65535
	if uint32(kL&Ju) < uint32(kK&Ju) {
		goto Ae
	}
	Jv = 1
Af:
	C = Jv
	goto b
zq:
	IN = 0
	goto zr
zs:
	IP = 22688752
	goto zt
zv:
	IT = 0
	goto zw
zx:
	IV = 22688752
	goto zy
zN:
	as = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if as != 0 {
		goto Ag
	}
	Jr = H
	Js = Z
Ah:
	if uint32(Jr) < uint32(Js) {
		goto Ai
	}
	Jt = 1
Aj:
	C = Jt
	goto b
zA:
	I0 = 22688752
	goto zB
zC:
	I1 = 0
	goto zD
zE:
	H = base.I32_wrap_i64(int64(uint64(J5) >> 32))
	goto zF
zH:
	I4 = 0
	goto zI
zJ:
	I6 = 22688752
	goto zK
zL:
	Z = I7 | -193
	goto zM
zO:
	UD = *(*int32)(unsafe.Add(a, uint32(kI)+32))
	m.StepsLeft = b - 1
	Fn1062(m, UD)
	a = m.M
	b = m.StepsLeft
	goto zP
zQ:
	UF = *(*int32)(unsafe.Add(a, uint32(kI)+116))
	m.StepsLeft = b - 1
	Fn1062(m, UF)
	a = m.M
	b = m.StepsLeft
	goto zR
zS:
	UH = *(*int32)(unsafe.Add(a, uint32(kJ)+32))
	m.StepsLeft = b - 1
	Fn1062(m, UH)
	a = m.M
	b = m.StepsLeft
	goto zT
zU:
	UJ = *(*int32)(unsafe.Add(a, uint32(kJ)+116))
	m.StepsLeft = b - 1
	Fn1062(m, UJ)
	a = m.M
	b = m.StepsLeft
	goto zV
zW:
	UL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn1062(m, UL)
	a = m.M
	b = m.StepsLeft
	goto zX
Ag:
	I9 = int32(uint32(H) >> 24)
	UN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if uint32(UN) <= uint32(I9) {
		hE = H
		goto aU
	}
	UO = *(*int32)(unsafe.Add(a, uint32(as)))
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(UO+I9))))
	Jb = 0
	if base.B2i32(Ja == Jb)&base.B2i32(2 <= uint32(H)) == Jb {
		goto Ak
	}
	UP = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if uint32(UP) <= uint32(H) {
		hE = H
		goto aU
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if Jc == 0 {
		hE = H
		goto aU
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	oC = UQ
	Jd = Jc << 2
Al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Je = *(*int32)(unsafe.Add(a, uint32(oC)))
	if uint32(Je) <= uint32(H|65535) {
		goto Am
	}
	hE = Je<<24 + H
aU:
	Jh = hE
An:
	Ji = int32(uint32(Z) >> 24)
	UR = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if uint32(UR) <= uint32(Ji) {
		hF = Z
		goto aV
	}
	US = *(*int32)(unsafe.Add(a, uint32(as)))
	Jj = int32(*(*uint8)(unsafe.Add(a, uint32(US+Ji))))
	Jk = 0
	if base.B2i32(Jj == Jk)&base.B2i32(2 <= uint32(Z)) == Jk {
		goto Ao
	}
	UT = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if uint32(UT) <= uint32(Z) {
		hF = Z
		goto aV
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if Jl == 0 {
		hF = Z
		goto aV
	}
	UU = *(*int32)(unsafe.Add(a, uint32(as)+12))
	oD = UU
	Jm = Jl << 2
Ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jn = *(*int32)(unsafe.Add(a, uint32(oD)))
	if uint32(Jn) <= uint32(Z|65535) {
		goto Aq
	}
	hF = Jn<<24 + Z
aV:
	Jq = hF
Ar:
	Jr = Jh
	Js = Jq
	goto Ah
Ak:
	Jh = H&16777215 | Ja<<24
	goto An
Am:
	Jf = 4
	Jg = Jd - Jf
	if Jg != 0 {
		oC = oC + Jf
		Jd = Jg
		goto Al
	}
	hE = H
	goto aU
Ao:
	Jq = Z&16777215 | Jj<<24
	goto Ar
Aq:
	Jo = 4
	Jp = Jm - Jo
	if Jp != 0 {
		oD = oD + Jo
		Jm = Jp
		goto Ap
	}
	hF = Z
	goto aV
Ai:
	Jt = -1
	goto Aj
Ac:
	hG = e6 + 16384
	goto dT
Ad:
	kK = e8 + 16384
	kL = hG
	goto b2
Ae:
	Jv = -1
	goto Af
pJ:
	UW = *(*int32)(unsafe.Add(a, uint32(c)+440))
	m.StepsLeft = b - 1
	Fn1062(m, UW)
	a = m.M
	b = m.StepsLeft
	goto pK
pL:
	UY = *(*int32)(unsafe.Add(a, uint32(c)+524))
	m.StepsLeft = b - 1
	Fn1062(m, UY)
	a = m.M
	b = m.StepsLeft
	goto pM
pN:
	U0 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn1062(m, U0)
	a = m.M
	b = m.StepsLeft
	goto pO
pP:
	U2 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	Fn1062(m, U2)
	a = m.M
	b = m.StepsLeft
	goto pQ
pR:
	U4 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn1062(m, U4)
	a = m.M
	b = m.StepsLeft
	goto pS
pC:
	if kN != 1114112 {
		goto As
	}
	JD = 0
At:
	kQ = JD
	goto c0
pD:
	kO = -1
	goto pE
pF:
	kP = -1
	goto pG
As:
	JD = -1
	goto At
pH:
	U8 = *(*int32)(unsafe.Add(a, uint32(f)+460))
	m.StepsLeft = b - 1
	Fn1062(m, U8)
	a = m.M
	b = m.StepsLeft
	goto pI
d1:
	oF = at + 8
	goto d2
d3:
	JE = oF
	goto d4
d5:
	oG = ah + 8
	goto d6
d7:
	JF = oG
	goto d8
Au:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hH
	Kb = 154618822656
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(l+12) | Kb
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(l+8) | Kb
	m.StepsLeft = b - 1
	Fn197(m, 8389257, l+16, oH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	if base.B2i32(uint32(kT) <= uint32(hI))|base.B2i32(uint32(hH) < uint32(hI)) != 0 {
		goto Au
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = kT
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hI
	J9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(l+12) | J9
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(l+8) | J9
	m.StepsLeft = b - 1
	Fn197(m, 8389105, l+16, oH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10404(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eW, eX, eY, m0, bH, d8, eZ, d9, e0, m1, e1, e2, m2, bI, ea, e3 int32
	var eb, e4, m3, e5, a8, e6, bJ, e7, e8, ec, cl, e9, cm, fa, m4, fb int32
	var fc, fd, c, O, P, fe, cn, ff, m5, fg, m6, fh, fi, a9, fj, bK int32
	var fk, fl, ed, co, fm, cp, fn, m7, fo, fp, fq, d, Q, R, fr, cq int32
	var fs, m8, ft, m9, fu, fv, ba, fw, bL, fx, fy, ee, cr, fz, cs, fA int32
	var na, fB, fC, fD, e, S, T, fE, ct, fF, nb, fG, nc, fH, fI, bb int32
	var fJ, bM, fK, fL, ef, cu, fM, cv, fN, nd, fO, fP, fQ, f, U, V int32
	var fR, cw, fS, ne, fT, nf, fU, fV, bc, fW, bN, fX, fY, eg, cx, fZ int32
	var cy, f0, ng, f1, f2, f3, g, W, X, f4, cz, f5, nh, f6, ni, f7 int32
	var f8, bd, f9, bO, ga, gb, eh, cA, gc, cB, gd, nj, ge, gf, gg, h int32
	var Y, Z, gh, cC, gi, nk, gj, nl, gk, gl, be, gm, bP, gn, gp, ei int32
	var cD, gq, cE, gr, nm, gs, gt, gu, i, aa, ab, gv, cF, gw, nn, gx int32
	var no, gy, gz, bf, gA, bQ, gB, gC, ej, cG, gD, cH, gE, np, gF, gG int32
	var gH, j, ac, ad, gI, cI, gJ, nq, gK, nr, gL, gM, bg, gN, bR, gO int32
	var gP, ek, cJ, gQ, cK, gR, ns, gS, gT, gU, k, ae, af, gV, cL, gW int32
	var nt, gX, nu, gY, gZ, bh, g0, bS, g1, g2, el, cM, g3, cN, g4, nv int32
	var g5, g6, g7, l, ag, ah, g8, cO, g9, nw, ha, nx, hb, hc, bi, hd int32
	var bT, he, hf, em, cP, hg, cQ, hh, ny, hi, hj, hk, n, ai, aj, hl int32
	var cR, hm, nz, hn, nA, ho, hp, bj, hq, bU, hr, hs, en, cS, ht, cT int32
	var hu, nB, hv, hw, hx, o, ak, al, hy, cU, hz, nC, hA, nD, hB, hC int32
	var bk, hD, bV, hE, hF, eo, cV, hG, cW, hH, nE, hI, hJ, hK, p, am int32
	var an, hL, cX, hM, nF, hN, nG, hO, hP, bl, hQ, bW, hR, hS, ep, cY int32
	var hT, cZ, hU, nH, hV, hW, hX, q, ao, ap, hY, c0, hZ, nI, h0, nJ int32
	var h1, h2, bm, h3, bX, h4, h5, eq, c1, h6, c2, h7, nK, h8, h9, ia int32
	var r, aq, ar, ib, c3, ic, nL, id, nM, ie, ig, bn, ih, bY, ii, ij int32
	var er, c4, ik, c5, il, nN, im, in, io, s, as, at, ip, c6, iq, nO int32
	var ir, nP, is, it, bo, iu, bZ, iv, iw, es, c7, ix, c8, iy, nQ, iz int32
	var iA, iB, t, au, av, iC, c9, iD, nR, iE, nS, iF, iG, bp, iH, b0 int32
	var iI, iJ, et, da, iK, db, iL, nT, iM, iN, iO, u, aw, ax, iP, dc int32
	var iQ, nU, iR, nV, iS, iT, bq, iU, b1, iV, iW, eu, dd, iX, de, iY int32
	var nW, iZ, i0, i1, v, ay, az, i2, df, i3, nX, i4, nY, i5, i6, br int32
	var i7, b2, i8, i9, ev, dg, ja, dh, jb, nZ, jc, jd, je, w, aA, aB int32
	var jf, di, jg, n0, jh, n1, ji, jj, n2, jk, bs, jl, b3, jm, jn, ew int32
	var dj, jo, dk, jp, n3, jq, jr, js, x, aC, aD, jt, dl, ju, n4, jv int32
	var n5, jw, jx, bt, jy, b4, jz, jA, ex, dm, jB, dn, jC, n6, jD, jE int32
	var jF, y, aE, aF, jG, do, jH, n7, jI, n8, jJ, jK, bu, jL, b5, jM int32
	var jN, ey, dp, jO, dq, jP, n9, jQ, jR, jS, z, aG, aH, jT, dr, jU int32
	var oa, jV, ob, jW, jX, bv, jY, b6, jZ, j0, ez, ds, j1, dt, j2, oc int32
	var j3, j4, j5, A, aI, aJ, j6, du, j7, od, j8, oe, j9, ka, bw, kb int32
	var b7, kc, kd, eA, dv, ke, dw, kf, of, kg, kh, ki, B, aK, aL, kj int32
	var dx, kk, og, kl, oh, km, kn, bx, ko, b8, kp, kq, eB, dy, kr, dz int32
	var ks, oi, kt, ku, kv, C, aM, aN, kw, dA, kx, oj, ky, ok, kz, kA int32
	var by, kB, b9, kC, kD, eC, dB, kE, dC, kF, ol, kG, kH, kI, D, aO int32
	var aP, kJ, dD, kK, om, kL, on, kM, kN, bz, kO, ca, kP, kQ, eD, dE int32
	var kR, dF, kS, oo, kT, kU, kV, E, aQ, aR, kW, dG, kX, op, kY, oq int32
	var kZ, k0, bA, k1, cb, k2, k3, eE, dH, k4, dI, k5, or, k6, k7, k8 int32
	var F, aS, aT, k9, dJ, la, os, lb, ot, lc, ld, bB, le, cc, lf, lg int32
	var eF, dK, lh, dL, li, ou, lj, lk, ll, G, aU, aV, lm, dM, ln, ov int32
	var lo, ow, lp, lq, bC, lr, cd, ls, lt, eG, dN, lu, dO, lv, ox, lw int32
	var lx, ly, H, aW, aX, lz, dP, lA, oy, lB, oz, lC, lD, bD, lE, ce int32
	var lF, lG, eH, dQ, lH, dR, lI, oA, lJ, lK, lL, I, aY, aZ, lM, dS int32
	var lN, oB, lO, oC, lP, lQ, bE, lR, cf, lS, lT, eI, dT, lU, dU, lV int32
	var oD, lW, lX, lY, J, a0, a1, lZ, dV, l2, oE, l3, oF, l4, l5, bF int32
	var l6, cg, l7, l8, eJ, dW, l9, dX, ma, oG, mb, mc, md, K, a2, a3 int32
	var me, dY, mf, oH, mg, oI, mh, mi, bG, mj, ch, mk, ml, eK, dZ, mm int32
	var d0, mn, oJ, mo, mp, mq, L, a4, a5, mr, d1, ms, oK, mt, oL, mu int32
	var oM, mv, eL, oN, mw, oO, eM, mx, d2, d3, my, ci, mz, mA, eN, cj int32
	var mB, d4, mC, oP, mD, mE, mF, N, a6, a7, mG, eO, d5, oQ, oR, oS int32
	var d6, oT, eP, eQ, mH, eR, eS, oU, mI, oV, mJ, oW, mK, oX, mL, mM int32
	var mN, mO, mP, d7, mQ, oY, oZ, o0, mR, o1, mS, mT, mU, mV, o2, mW int32
	var eT, o3, ck, eU, mX, eV, mY, o4, mZ, o5, o6 int32
	var o7, o8, o9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = m6, m9, nc, nf, ni, nl, no, nr, nu, nx, nA, nD, nG, nJ, nM, nP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nS, nV, nY, n1, n2, n5, n8, ob, oe, oh, ok, on, oq, ot, ow, oz
	_, _, _, _, _, _ = oC, oF, oI, oL, o1, o5
	eW = base.B2i32(l0 == l1)
	if eW == 0 {
		goto aw
	}
ax:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e5 == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	e6 = 1
	if uint32(a8) <= uint32(e6) {
		goto az
	}
	bJ = a8
aA:
	e7 = bJ << 6
	if 67108863 < uint32(a8) {
		goto aB
	}
	e8 = e7 | 4
aC:
	m.StepsLeft = b - 1
	ec = Fn1061(m, e8)
	a = m.M
	b = m.StepsLeft
	if ec == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = bJ
	cl = ec + 4
	e9 = bJ & 7
	if e9 != 0 {
		goto aD
	}
	fd = cl
aE:
	if 7 <= uint32((bJ-1)&67108863) {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cl
	if a8 <= 0 {
		goto j
	}
	cn = 0
	ff = a8
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fg = 1
	m.StepsLeft = b - 1
	m6 = Fn8750(m, m5+cn, cn+e5, fg)
	a = m.M
	b = m.StepsLeft
	fh = ff - fg
	if fh != 0 {
		cn = cn - -64
		ff = fh
		goto aH
	}
j:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if fi == 0 {
		goto aI
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9
	fj = 1
	if uint32(a9) <= uint32(fj) {
		goto aJ
	}
	bK = a9
aK:
	fk = bK << 6
	if 67108863 < uint32(a9) {
		goto aL
	}
	fl = fk | 4
aM:
	m.StepsLeft = b - 1
	ed = Fn1061(m, fl)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = bK
	co = ed + 4
	fm = bK & 7
	if fm != 0 {
		goto aN
	}
	fq = co
aO:
	if 7 <= uint32((bK-1)&67108863) {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = co
	if a9 <= 0 {
		goto l
	}
	cq = 0
	fs = a9
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ft = 1
	m.StepsLeft = b - 1
	m9 = Fn8750(m, m8+cq, cq+fi, ft)
	a = m.M
	b = m.StepsLeft
	fu = fs - ft
	if fu != 0 {
		cq = cq - -64
		fs = fu
		goto aR
	}
l:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fv == 0 {
		goto aS
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ba
	fw = 1
	if uint32(ba) <= uint32(fw) {
		goto aT
	}
	bL = ba
aU:
	fx = bL << 6
	if 67108863 < uint32(ba) {
		goto aV
	}
	fy = fx | 4
aW:
	m.StepsLeft = b - 1
	ee = Fn1061(m, fy)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = bL
	cr = ee + 4
	fz = bL & 7
	if fz != 0 {
		goto aX
	}
	fD = cr
aY:
	if 7 <= uint32((bL-1)&67108863) {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cr
	if ba <= 0 {
		goto n
	}
	ct = 0
	fF = ba
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fG = 1
	m.StepsLeft = b - 1
	nc = Fn8750(m, nb+ct, ct+fv, fG)
	a = m.M
	b = m.StepsLeft
	fH = fF - fG
	if fH != 0 {
		ct = ct - -64
		fF = fH
		goto a1
	}
n:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fI == 0 {
		goto a2
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bb
	fJ = 1
	if uint32(bb) <= uint32(fJ) {
		goto a3
	}
	bM = bb
a4:
	fK = bM << 6
	if 67108863 < uint32(bb) {
		goto a5
	}
	fL = fK | 4
a6:
	m.StepsLeft = b - 1
	ef = Fn1061(m, fL)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	cu = ef + 4
	fM = bM & 7
	if fM != 0 {
		goto a7
	}
	fQ = cu
a8:
	if 7 <= uint32((bM-1)&67108863) {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cu
	if bb <= 0 {
		goto p
	}
	cw = 0
	fS = bb
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fT = 1
	m.StepsLeft = b - 1
	nf = Fn8750(m, ne+cw, cw+fI, fT)
	a = m.M
	b = m.StepsLeft
	fU = fS - fT
	if fU != 0 {
		cw = cw - -64
		fS = fU
		goto bb
	}
p:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if fV == 0 {
		goto bc
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bc
	fW = 1
	if uint32(bc) <= uint32(fW) {
		goto bd
	}
	bN = bc
be:
	fX = bN << 6
	if 67108863 < uint32(bc) {
		goto bf
	}
	fY = fX | 4
bg:
	m.StepsLeft = b - 1
	eg = Fn1061(m, fY)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = bN
	cx = eg + 4
	fZ = bN & 7
	if fZ != 0 {
		goto bh
	}
	f3 = cx
bi:
	if 7 <= uint32((bN-1)&67108863) {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cx
	if bc <= 0 {
		goto r
	}
	cz = 0
	f5 = bc
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f6 = 1
	m.StepsLeft = b - 1
	ni = Fn8750(m, nh+cz, cz+fV, f6)
	a = m.M
	b = m.StepsLeft
	f7 = f5 - f6
	if f7 != 0 {
		cz = cz - -64
		f5 = f7
		goto bl
	}
r:
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if f8 == 0 {
		goto bm
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bd
	f9 = 1
	if uint32(bd) <= uint32(f9) {
		goto bn
	}
	bO = bd
bo:
	ga = bO << 6
	if 67108863 < uint32(bd) {
		goto bp
	}
	gb = ga | 4
bq:
	m.StepsLeft = b - 1
	eh = Fn1061(m, gb)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = bO
	cA = eh + 4
	gc = bO & 7
	if gc != 0 {
		goto br
	}
	gg = cA
bs:
	if 7 <= uint32((bO-1)&67108863) {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cA
	if bd <= 0 {
		goto t
	}
	cC = 0
	gi = bd
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gj = 1
	m.StepsLeft = b - 1
	nl = Fn8750(m, nk+cC, cC+f8, gj)
	a = m.M
	b = m.StepsLeft
	gk = gi - gj
	if gk != 0 {
		cC = cC - -64
		gi = gk
		goto bv
	}
t:
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if gl == 0 {
		goto bw
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = be
	gm = 1
	if uint32(be) <= uint32(gm) {
		goto bx
	}
	bP = be
by:
	gn = bP << 6
	if 67108863 < uint32(be) {
		goto bz
	}
	gp = gn | 4
bA:
	m.StepsLeft = b - 1
	ei = Fn1061(m, gp)
	a = m.M
	b = m.StepsLeft
	if ei == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = bP
	cD = ei + 4
	gq = bP & 7
	if gq != 0 {
		goto bB
	}
	gu = cD
bC:
	if 7 <= uint32((bP-1)&67108863) {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cD
	if be <= 0 {
		goto v
	}
	cF = 0
	gw = be
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gx = 1
	m.StepsLeft = b - 1
	no = Fn8750(m, nn+cF, cF+gl, gx)
	a = m.M
	b = m.StepsLeft
	gy = gw - gx
	if gy != 0 {
		cF = cF - -64
		gw = gy
		goto bF
	}
v:
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if gz == 0 {
		goto bG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bf
	gA = 1
	if uint32(bf) <= uint32(gA) {
		goto bH
	}
	bQ = bf
bI:
	gB = bQ << 6
	if 67108863 < uint32(bf) {
		goto bJ
	}
	gC = gB | 4
bK:
	m.StepsLeft = b - 1
	ej = Fn1061(m, gC)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = bQ
	cG = ej + 4
	gD = bQ & 7
	if gD != 0 {
		goto bL
	}
	gH = cG
bM:
	if 7 <= uint32((bQ-1)&67108863) {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cG
	if bf <= 0 {
		goto x
	}
	cI = 0
	gJ = bf
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gK = 1
	m.StepsLeft = b - 1
	nr = Fn8750(m, nq+cI, cI+gz, gK)
	a = m.M
	b = m.StepsLeft
	gL = gJ - gK
	if gL != 0 {
		cI = cI - -64
		gJ = gL
		goto bP
	}
x:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if gM == 0 {
		goto bQ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bg
	gN = 1
	if uint32(bg) <= uint32(gN) {
		goto bR
	}
	bR = bg
bS:
	gO = bR << 6
	if 67108863 < uint32(bg) {
		goto bT
	}
	gP = gO | 4
bU:
	m.StepsLeft = b - 1
	ek = Fn1061(m, gP)
	a = m.M
	b = m.StepsLeft
	if ek == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = bR
	cJ = ek + 4
	gQ = bR & 7
	if gQ != 0 {
		goto bV
	}
	gU = cJ
bW:
	if 7 <= uint32((bR-1)&67108863) {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cJ
	if bg <= 0 {
		goto z
	}
	cL = 0
	gW = bg
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gX = 1
	m.StepsLeft = b - 1
	nu = Fn8750(m, nt+cL, cL+gM, gX)
	a = m.M
	b = m.StepsLeft
	gY = gW - gX
	if gY != 0 {
		cL = cL - -64
		gW = gY
		goto bZ
	}
z:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if gZ == 0 {
		goto b0
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bh
	g0 = 1
	if uint32(bh) <= uint32(g0) {
		goto b1
	}
	bS = bh
b2:
	g1 = bS << 6
	if 67108863 < uint32(bh) {
		goto b3
	}
	g2 = g1 | 4
b4:
	m.StepsLeft = b - 1
	el = Fn1061(m, g2)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = bS
	cM = el + 4
	g3 = bS & 7
	if g3 != 0 {
		goto b5
	}
	g7 = cM
b6:
	if 7 <= uint32((bS-1)&67108863) {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cM
	if bh <= 0 {
		goto B
	}
	cO = 0
	g9 = bh
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ha = 1
	m.StepsLeft = b - 1
	nx = Fn8750(m, nw+cO, cO+gZ, ha)
	a = m.M
	b = m.StepsLeft
	hb = g9 - ha
	if hb != 0 {
		cO = cO - -64
		g9 = hb
		goto b9
	}
B:
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if hc == 0 {
		goto ca
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bi
	hd = 1
	if uint32(bi) <= uint32(hd) {
		goto cb
	}
	bT = bi
cc:
	he = bT << 6
	if 67108863 < uint32(bi) {
		goto cd
	}
	hf = he | 4
ce:
	m.StepsLeft = b - 1
	em = Fn1061(m, hf)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = bT
	cP = em + 4
	hg = bT & 7
	if hg != 0 {
		goto cf
	}
	hk = cP
cg:
	if 7 <= uint32((bT-1)&67108863) {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cP
	if bi <= 0 {
		goto D
	}
	cR = 0
	hm = bi
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hn = 1
	m.StepsLeft = b - 1
	nA = Fn8750(m, nz+cR, cR+hc, hn)
	a = m.M
	b = m.StepsLeft
	ho = hm - hn
	if ho != 0 {
		cR = cR - -64
		hm = ho
		goto cj
	}
D:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if hp == 0 {
		goto ck
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bj
	hq = 1
	if uint32(bj) <= uint32(hq) {
		goto cl
	}
	bU = bj
cm:
	hr = bU << 6
	if 67108863 < uint32(bj) {
		goto cn
	}
	hs = hr | 4
co:
	m.StepsLeft = b - 1
	en = Fn1061(m, hs)
	a = m.M
	b = m.StepsLeft
	if en == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = bU
	cS = en + 4
	ht = bU & 7
	if ht != 0 {
		goto cp
	}
	hx = cS
cq:
	if 7 <= uint32((bU-1)&67108863) {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cS
	if bj <= 0 {
		goto F
	}
	cU = 0
	hz = bj
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hA = 1
	m.StepsLeft = b - 1
	nD = Fn8750(m, nC+cU, cU+hp, hA)
	a = m.M
	b = m.StepsLeft
	hB = hz - hA
	if hB != 0 {
		cU = cU - -64
		hz = hB
		goto ct
	}
F:
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if hC == 0 {
		goto cu
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bk
	hD = 1
	if uint32(bk) <= uint32(hD) {
		goto cv
	}
	bV = bk
cw:
	hE = bV << 6
	if 67108863 < uint32(bk) {
		goto cx
	}
	hF = hE | 4
cy:
	m.StepsLeft = b - 1
	eo = Fn1061(m, hF)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = bV
	cV = eo + 4
	hG = bV & 7
	if hG != 0 {
		goto cz
	}
	hK = cV
cA:
	if 7 <= uint32((bV-1)&67108863) {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cV
	if bk <= 0 {
		goto H
	}
	cX = 0
	hM = bk
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	hN = 1
	m.StepsLeft = b - 1
	nG = Fn8750(m, nF+cX, cX+hC, hN)
	a = m.M
	b = m.StepsLeft
	hO = hM - hN
	if hO != 0 {
		cX = cX - -64
		hM = hO
		goto cD
	}
H:
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if hP == 0 {
		goto cE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bl
	hQ = 1
	if uint32(bl) <= uint32(hQ) {
		goto cF
	}
	bW = bl
cG:
	hR = bW << 6
	if 67108863 < uint32(bl) {
		goto cH
	}
	hS = hR | 4
cI:
	m.StepsLeft = b - 1
	ep = Fn1061(m, hS)
	a = m.M
	b = m.StepsLeft
	if ep == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = bW
	cY = ep + 4
	hT = bW & 7
	if hT != 0 {
		goto cJ
	}
	hX = cY
cK:
	if 7 <= uint32((bW-1)&67108863) {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cY
	if bl <= 0 {
		goto J
	}
	c0 = 0
	hZ = bl
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h0 = 1
	m.StepsLeft = b - 1
	nJ = Fn8750(m, nI+c0, c0+hP, h0)
	a = m.M
	b = m.StepsLeft
	h1 = hZ - h0
	if h1 != 0 {
		c0 = c0 - -64
		hZ = h1
		goto cN
	}
J:
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if h2 == 0 {
		goto cO
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bm
	h3 = 1
	if uint32(bm) <= uint32(h3) {
		goto cP
	}
	bX = bm
cQ:
	h4 = bX << 6
	if 67108863 < uint32(bm) {
		goto cR
	}
	h5 = h4 | 4
cS:
	m.StepsLeft = b - 1
	eq = Fn1061(m, h5)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = bX
	c1 = eq + 4
	h6 = bX & 7
	if h6 != 0 {
		goto cT
	}
	ia = c1
cU:
	if 7 <= uint32((bX-1)&67108863) {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c1
	if bm <= 0 {
		goto L
	}
	c3 = 0
	ic = bm
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	id = 1
	m.StepsLeft = b - 1
	nM = Fn8750(m, nL+c3, c3+h2, id)
	a = m.M
	b = m.StepsLeft
	ie = ic - id
	if ie != 0 {
		c3 = c3 - -64
		ic = ie
		goto cX
	}
L:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if ig == 0 {
		goto cY
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bn
	ih = 1
	if uint32(bn) <= uint32(ih) {
		goto cZ
	}
	bY = bn
c0:
	ii = bY << 6
	if 67108863 < uint32(bn) {
		goto c1
	}
	ij = ii | 4
c2:
	m.StepsLeft = b - 1
	er = Fn1061(m, ij)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = bY
	c4 = er + 4
	ik = bY & 7
	if ik != 0 {
		goto c3
	}
	io = c4
c4:
	if 7 <= uint32((bY-1)&67108863) {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = c4
	if bn <= 0 {
		goto N
	}
	c6 = 0
	iq = bn
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ir = 1
	m.StepsLeft = b - 1
	nP = Fn8750(m, nO+c6, c6+ig, ir)
	a = m.M
	b = m.StepsLeft
	is = iq - ir
	if is != 0 {
		c6 = c6 - -64
		iq = is
		goto c7
	}
N:
	it = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if it == 0 {
		goto c8
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bo
	iu = 1
	if uint32(bo) <= uint32(iu) {
		goto c9
	}
	bZ = bo
da:
	iv = bZ << 6
	if 67108863 < uint32(bo) {
		goto db
	}
	iw = iv | 4
dc:
	m.StepsLeft = b - 1
	es = Fn1061(m, iw)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = bZ
	c7 = es + 4
	ix = bZ & 7
	if ix != 0 {
		goto dd
	}
	iB = c7
de:
	if 7 <= uint32((bZ-1)&67108863) {
		goto df
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c7
	if bo <= 0 {
		goto P
	}
	c9 = 0
	iD = bo
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	iE = 1
	m.StepsLeft = b - 1
	nS = Fn8750(m, nR+c9, c9+it, iE)
	a = m.M
	b = m.StepsLeft
	iF = iD - iE
	if iF != 0 {
		c9 = c9 - -64
		iD = iF
		goto dh
	}
P:
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if iG == 0 {
		goto di
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bp
	iH = 1
	if uint32(bp) <= uint32(iH) {
		goto dj
	}
	b0 = bp
dk:
	iI = b0 << 6
	if 67108863 < uint32(bp) {
		goto dl
	}
	iJ = iI | 4
dm:
	m.StepsLeft = b - 1
	et = Fn1061(m, iJ)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = b0
	da = et + 4
	iK = b0 & 7
	if iK != 0 {
		goto dn
	}
	iO = da
do:
	if 7 <= uint32((b0-1)&67108863) {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = da
	if bp <= 0 {
		goto R
	}
	dc = 0
	iQ = bp
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	iR = 1
	m.StepsLeft = b - 1
	nV = Fn8750(m, nU+dc, dc+iG, iR)
	a = m.M
	b = m.StepsLeft
	iS = iQ - iR
	if iS != 0 {
		dc = dc - -64
		iQ = iS
		goto dr
	}
R:
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if iT == 0 {
		goto ds
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bq
	iU = 1
	if uint32(bq) <= uint32(iU) {
		goto dt
	}
	b1 = bq
du:
	iV = b1 << 6
	if 67108863 < uint32(bq) {
		goto dv
	}
	iW = iV | 4
dw:
	m.StepsLeft = b - 1
	eu = Fn1061(m, iW)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = b1
	dd = eu + 4
	iX = b1 & 7
	if iX != 0 {
		goto dx
	}
	i1 = dd
dy:
	if 7 <= uint32((b1-1)&67108863) {
		goto dz
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = dd
	if bq <= 0 {
		goto T
	}
	df = 0
	i3 = bq
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	i4 = 1
	m.StepsLeft = b - 1
	nY = Fn8750(m, nX+df, df+iT, i4)
	a = m.M
	b = m.StepsLeft
	i5 = i3 - i4
	if i5 != 0 {
		df = df - -64
		i3 = i5
		goto dB
	}
T:
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if i6 == 0 {
		goto dC
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = br
	i7 = 1
	if uint32(br) <= uint32(i7) {
		goto dD
	}
	b2 = br
dE:
	i8 = b2 << 6
	if 67108863 < uint32(br) {
		goto dF
	}
	i9 = i8 | 4
dG:
	m.StepsLeft = b - 1
	ev = Fn1061(m, i9)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = b2
	dg = ev + 4
	ja = b2 & 7
	if ja != 0 {
		goto dH
	}
	je = dg
dI:
	if 7 <= uint32((b2-1)&67108863) {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dg
	if br <= 0 {
		goto V
	}
	di = 0
	jg = br
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	jh = 1
	m.StepsLeft = b - 1
	n1 = Fn8750(m, n0+di, di+i6, jh)
	a = m.M
	b = m.StepsLeft
	ji = jg - jh
	if ji != 0 {
		di = di - -64
		jg = ji
		goto dL
	}
V:
	jj = 164
	m.StepsLeft = b - 1
	n2 = Fn8750(m, l0+jj, l1+jj, 1)
	a = m.M
	b = m.StepsLeft
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if jk == 0 {
		goto dM
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bs
	jl = 1
	if uint32(bs) <= uint32(jl) {
		goto dN
	}
	b3 = bs
dO:
	jm = b3 << 6
	if 67108863 < uint32(bs) {
		goto dP
	}
	jn = jm | 4
dQ:
	m.StepsLeft = b - 1
	ew = Fn1061(m, jn)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = b3
	dj = ew + 4
	jo = b3 & 7
	if jo != 0 {
		goto dR
	}
	js = dj
dS:
	if 7 <= uint32((b3-1)&67108863) {
		goto dT
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = dj
	if bs <= 0 {
		goto X
	}
	dl = 0
	ju = bs
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	jv = 1
	m.StepsLeft = b - 1
	n5 = Fn8750(m, n4+dl, dl+jk, jv)
	a = m.M
	b = m.StepsLeft
	jw = ju - jv
	if jw != 0 {
		dl = dl - -64
		ju = jw
		goto dV
	}
X:
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if jx == 0 {
		goto dW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bt
	jy = 1
	if uint32(bt) <= uint32(jy) {
		goto dX
	}
	b4 = bt
dY:
	jz = b4 << 6
	if 67108863 < uint32(bt) {
		goto dZ
	}
	jA = jz | 4
d0:
	m.StepsLeft = b - 1
	ex = Fn1061(m, jA)
	a = m.M
	b = m.StepsLeft
	if ex == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = b4
	dm = ex + 4
	jB = b4 & 7
	if jB != 0 {
		goto d1
	}
	jF = dm
d2:
	if 7 <= uint32((b4-1)&67108863) {
		goto d3
	}
d4:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = dm
	if bt <= 0 {
		goto Z
	}
	do = 0
	jH = bt
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	jI = 1
	m.StepsLeft = b - 1
	n8 = Fn8750(m, n7+do, do+jx, jI)
	a = m.M
	b = m.StepsLeft
	jJ = jH - jI
	if jJ != 0 {
		do = do - -64
		jH = jJ
		goto d5
	}
Z:
	jK = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	if jK == 0 {
		goto d6
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = bu
	jL = 1
	if uint32(bu) <= uint32(jL) {
		goto d7
	}
	b5 = bu
d8:
	jM = b5 << 6
	if 67108863 < uint32(bu) {
		goto d9
	}
	jN = jM | 4
ea:
	m.StepsLeft = b - 1
	ey = Fn1061(m, jN)
	a = m.M
	b = m.StepsLeft
	if ey == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = b5
	dp = ey + 4
	jO = b5 & 7
	if jO != 0 {
		goto eb
	}
	jS = dp
ec:
	if 7 <= uint32((b5-1)&67108863) {
		goto ed
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = dp
	if bu <= 0 {
		goto ab
	}
	dr = 0
	jU = bu
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	jV = 1
	m.StepsLeft = b - 1
	ob = Fn8750(m, oa+dr, dr+jK, jV)
	a = m.M
	b = m.StepsLeft
	jW = jU - jV
	if jW != 0 {
		dr = dr - -64
		jU = jW
		goto ef
	}
ab:
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if jX == 0 {
		goto eg
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = bv
	jY = 1
	if uint32(bv) <= uint32(jY) {
		goto eh
	}
	b6 = bv
ei:
	jZ = b6 << 6
	if 67108863 < uint32(bv) {
		goto ej
	}
	j0 = jZ | 4
ek:
	m.StepsLeft = b - 1
	ez = Fn1061(m, j0)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = b6
	ds = ez + 4
	j1 = b6 & 7
	if j1 != 0 {
		goto el
	}
	j5 = ds
em:
	if 7 <= uint32((b6-1)&67108863) {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = ds
	if bv <= 0 {
		goto ad
	}
	du = 0
	j7 = bv
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	od = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	j8 = 1
	m.StepsLeft = b - 1
	oe = Fn8750(m, od+du, du+jX, j8)
	a = m.M
	b = m.StepsLeft
	j9 = j7 - j8
	if j9 != 0 {
		du = du - -64
		j7 = j9
		goto ep
	}
ad:
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	if ka == 0 {
		goto eq
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = bw
	kb = 1
	if uint32(bw) <= uint32(kb) {
		goto er
	}
	b7 = bw
es:
	kc = b7 << 6
	if 67108863 < uint32(bw) {
		goto et
	}
	kd = kc | 4
eu:
	m.StepsLeft = b - 1
	eA = Fn1061(m, kd)
	a = m.M
	b = m.StepsLeft
	if eA == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = b7
	dv = eA + 4
	ke = b7 & 7
	if ke != 0 {
		goto ev
	}
	ki = dv
ew:
	if 7 <= uint32((b7-1)&67108863) {
		goto ex
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = dv
	if bw <= 0 {
		goto af
	}
	dx = 0
	kk = bw
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	kl = 1
	m.StepsLeft = b - 1
	oh = Fn8750(m, og+dx, dx+ka, kl)
	a = m.M
	b = m.StepsLeft
	km = kk - kl
	if km != 0 {
		dx = dx - -64
		kk = km
		goto ez
	}
af:
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if kn == 0 {
		goto eA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = bx
	ko = 1
	if uint32(bx) <= uint32(ko) {
		goto eB
	}
	b8 = bx
eC:
	kp = b8 << 6
	if 67108863 < uint32(bx) {
		goto eD
	}
	kq = kp | 4
eE:
	m.StepsLeft = b - 1
	eB = Fn1061(m, kq)
	a = m.M
	b = m.StepsLeft
	if eB == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = b8
	dy = eB + 4
	kr = b8 & 7
	if kr != 0 {
		goto eF
	}
	kv = dy
eG:
	if 7 <= uint32((b8-1)&67108863) {
		goto eH
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = dy
	if bx <= 0 {
		goto ah
	}
	dA = 0
	kx = bx
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	ky = 1
	m.StepsLeft = b - 1
	ok = Fn8750(m, oj+dA, dA+kn, ky)
	a = m.M
	b = m.StepsLeft
	kz = kx - ky
	if kz != 0 {
		dA = dA - -64
		kx = kz
		goto eJ
	}
ah:
	kA = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	if kA == 0 {
		goto eK
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = by
	kB = 1
	if uint32(by) <= uint32(kB) {
		goto eL
	}
	b9 = by
eM:
	kC = b9 << 6
	if 67108863 < uint32(by) {
		goto eN
	}
	kD = kC | 4
eO:
	m.StepsLeft = b - 1
	eC = Fn1061(m, kD)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = b9
	dB = eC + 4
	kE = b9 & 7
	if kE != 0 {
		goto eP
	}
	kI = dB
eQ:
	if 7 <= uint32((b9-1)&67108863) {
		goto eR
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = dB
	if by <= 0 {
		goto aj
	}
	dD = 0
	kK = by
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	kL = 1
	m.StepsLeft = b - 1
	on = Fn8750(m, om+dD, dD+kA, kL)
	a = m.M
	b = m.StepsLeft
	kM = kK - kL
	if kM != 0 {
		dD = dD - -64
		kK = kM
		goto eT
	}
aj:
	kN = *(*int32)(unsafe.Add(a, uint32(l1)+460))
	if kN == 0 {
		goto eU
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = bz
	kO = 1
	if uint32(bz) <= uint32(kO) {
		goto eV
	}
	ca = bz
eW:
	kP = ca << 6
	if 67108863 < uint32(bz) {
		goto eX
	}
	kQ = kP | 4
eY:
	m.StepsLeft = b - 1
	eD = Fn1061(m, kQ)
	a = m.M
	b = m.StepsLeft
	if eD == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = ca
	dE = eD + 4
	kR = ca & 7
	if kR != 0 {
		goto eZ
	}
	kV = dE
e0:
	if 7 <= uint32((ca-1)&67108863) {
		goto e1
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = dE
	if bz <= 0 {
		goto al
	}
	dG = 0
	kX = bz
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	kY = 1
	m.StepsLeft = b - 1
	oq = Fn8750(m, op+dG, dG+kN, kY)
	a = m.M
	b = m.StepsLeft
	kZ = kX - kY
	if kZ != 0 {
		dG = dG - -64
		kX = kZ
		goto e3
	}
al:
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if k0 == 0 {
		goto e4
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = bA
	k1 = 1
	if uint32(bA) <= uint32(k1) {
		goto e5
	}
	cb = bA
e6:
	k2 = cb << 6
	if 67108863 < uint32(bA) {
		goto e7
	}
	k3 = k2 | 4
e8:
	m.StepsLeft = b - 1
	eE = Fn1061(m, k3)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = cb
	dH = eE + 4
	k4 = cb & 7
	if k4 != 0 {
		goto e9
	}
	k8 = dH
fa:
	if 7 <= uint32((cb-1)&67108863) {
		goto fb
	}
fc:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = dH
	if bA <= 0 {
		goto an
	}
	dJ = 0
	la = bA
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	lb = 1
	m.StepsLeft = b - 1
	ot = Fn8750(m, os+dJ, dJ+k0, lb)
	a = m.M
	b = m.StepsLeft
	lc = la - lb
	if lc != 0 {
		dJ = dJ - -64
		la = lc
		goto fd
	}
an:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+476))
	if ld == 0 {
		goto fe
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = bB
	le = 1
	if uint32(bB) <= uint32(le) {
		goto ff
	}
	cc = bB
fg:
	lf = cc << 6
	if 67108863 < uint32(bB) {
		goto fh
	}
	lg = lf | 4
fi:
	m.StepsLeft = b - 1
	eF = Fn1061(m, lg)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = cc
	dK = eF + 4
	lh = cc & 7
	if lh != 0 {
		goto fj
	}
	ll = dK
fk:
	if 7 <= uint32((cc-1)&67108863) {
		goto fl
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = dK
	if bB <= 0 {
		goto ap
	}
	dM = 0
	ln = bB
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	lo = 1
	m.StepsLeft = b - 1
	ow = Fn8750(m, ov+dM, dM+ld, lo)
	a = m.M
	b = m.StepsLeft
	lp = ln - lo
	if lp != 0 {
		dM = dM - -64
		ln = lp
		goto fn
	}
ap:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+484))
	if lq == 0 {
		goto fo
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = bC
	lr = 1
	if uint32(bC) <= uint32(lr) {
		goto fp
	}
	cd = bC
fq:
	ls = cd << 6
	if 67108863 < uint32(bC) {
		goto fr
	}
	lt = ls | 4
fs:
	m.StepsLeft = b - 1
	eG = Fn1061(m, lt)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = cd
	dN = eG + 4
	lu = cd & 7
	if lu != 0 {
		goto ft
	}
	ly = dN
fu:
	if 7 <= uint32((cd-1)&67108863) {
		goto fv
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = dN
	if bC <= 0 {
		goto ar
	}
	dP = 0
	lA = bC
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	lB = 1
	m.StepsLeft = b - 1
	oz = Fn8750(m, oy+dP, dP+lq, lB)
	a = m.M
	b = m.StepsLeft
	lC = lA - lB
	if lC != 0 {
		dP = dP - -64
		lA = lC
		goto fx
	}
ar:
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	if lD == 0 {
		goto fy
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+472))
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bD
	lE = 1
	if uint32(bD) <= uint32(lE) {
		goto fz
	}
	ce = bD
fA:
	lF = ce << 6
	if 67108863 < uint32(bD) {
		goto fB
	}
	lG = lF | 4
fC:
	m.StepsLeft = b - 1
	eH = Fn1061(m, lG)
	a = m.M
	b = m.StepsLeft
	if eH == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ce
	dQ = eH + 4
	lH = ce & 7
	if lH != 0 {
		goto fD
	}
	lL = dQ
fE:
	if 7 <= uint32((ce-1)&67108863) {
		goto fF
	}
fG:
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = dQ
	if bD <= 0 {
		goto at
	}
	dS = 0
	lN = bD
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	lO = 1
	m.StepsLeft = b - 1
	oC = Fn8750(m, oB+dS, dS+lD, lO)
	a = m.M
	b = m.StepsLeft
	lP = lN - lO
	if lP != 0 {
		dS = dS - -64
		lN = lP
		goto fH
	}
at:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if lQ != 0 {
		goto fI
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+276)) = 0
a:
	l5 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if l5 != 0 {
		goto fJ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+284)) = 0
b:
	mi = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	if mi != 0 {
		goto fK
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = 0
c:
	oM = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if oM != 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+308)) = 0
d:
	if eW == 0 {
		goto fM
	}
fN:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 0
	mZ = 352
	m.StepsLeft = b - 1
	o5 = Fn8750(m, l0+mZ, l1+mZ, 1)
	a = m.M
	b = m.StepsLeft
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l1)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+424)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l1)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = o9
	m.StepsLeft = b
	return
aw:
	eX = 496
	eY = l0 + eX
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if m0 != 2 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if bH == 0 {
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	eZ = 0
	if base.B2i32(d8 == eZ)|base.B2i32(d8 == 25542640) == eZ {
		goto fO
	}
fP:
	d9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	e0 = 0
	if base.B2i32(d9 == e0)|base.B2i32(d9 == 25542640) == e0 {
		goto fQ
	}
fR:
	if bH == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
e:
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+496)) = uint8(m1)
	m.StepsLeft = b - 1
	Fn8478(m, eY, l1+eX)
	a = m.M
	b = m.StepsLeft
	e1 = 532
	e2 = l0 + e1
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if m2 != 2 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	if bI == 0 {
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	e3 = 0
	if base.B2i32(ea == e3)|base.B2i32(ea == 25542640) == e3 {
		goto fS
	}
fT:
	eb = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	e4 = 0
	if base.B2i32(eb == e4)|base.B2i32(eb == 25542640) == e4 {
		goto fU
	}
fV:
	if bI == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
f:
	m3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(m3)
	m.StepsLeft = b - 1
	Fn8478(m, e2, l1+e1)
	a = m.M
	b = m.StepsLeft
	goto ax
fO:
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto fR
fS:
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	goto fV
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto i
az:
	bJ = e6
	goto aA
aB:
	e8 = -1
	goto aC
aD:
	cm = cl
	fa = e9
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = 25837860
	m4 = 2
	*(*uint16)(unsafe.Add(a, uint32(cm+4))) = uint16(m4)
	fb = cm - -64
	fc = fa - 1
	if fc != 0 {
		cm = fb
		fa = fc
		goto fW
	}
	fd = fb
	goto aE
aF:
	c = fd
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c+448))) = O
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = O
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = O
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = O
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = O
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = O
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = O
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(P)
	fe = c + 512
	if fe != cl+e7 {
		c = fe
		goto fX
	}
	goto aG
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto l
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto k
aJ:
	bK = fj
	goto aK
aL:
	fl = -1
	goto aM
aN:
	cp = co
	fn = fm
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 25837860
	m7 = 2
	*(*uint16)(unsafe.Add(a, uint32(cp+4))) = uint16(m7)
	fo = cp - -64
	fp = fn - 1
	if fp != 0 {
		cp = fo
		fn = fp
		goto fY
	}
	fq = fo
	goto aO
aP:
	d = fq
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(d+452))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d+448))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d+388))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d+384))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d+324))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d+320))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d+260))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d+256))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d+196))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d+192))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d+132))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d+128))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d+68))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(R)
	fr = d + 512
	if fr != co+fk {
		d = fr
		goto fZ
	}
	goto aQ
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto n
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto m
aT:
	bL = fw
	goto aU
aV:
	fy = -1
	goto aW
aX:
	cs = cr
	fA = fz
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = 25837860
	na = 2
	*(*uint16)(unsafe.Add(a, uint32(cs+4))) = uint16(na)
	fB = cs - -64
	fC = fA - 1
	if fC != 0 {
		cs = fB
		fA = fC
		goto f0
	}
	fD = fB
	goto aY
aZ:
	e = fD
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(e+452))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e+448))) = S
	*(*uint16)(unsafe.Add(a, uint32(e+388))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e+384))) = S
	*(*uint16)(unsafe.Add(a, uint32(e+324))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e+320))) = S
	*(*uint16)(unsafe.Add(a, uint32(e+260))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e+256))) = S
	*(*uint16)(unsafe.Add(a, uint32(e+196))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e+192))) = S
	*(*uint16)(unsafe.Add(a, uint32(e+132))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e+128))) = S
	*(*uint16)(unsafe.Add(a, uint32(e+68))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = S
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(T)
	fE = e + 512
	if fE != cr+fx {
		e = fE
		goto f1
	}
	goto a0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto p
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto o
a3:
	bM = fJ
	goto a4
a5:
	fL = -1
	goto a6
a7:
	cv = cu
	fN = fM
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 25837860
	nd = 2
	*(*uint16)(unsafe.Add(a, uint32(cv+4))) = uint16(nd)
	fO = cv - -64
	fP = fN - 1
	if fP != 0 {
		cv = fO
		fN = fP
		goto f2
	}
	fQ = fO
	goto a8
a9:
	f = fQ
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 25837860
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(f+452))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(f+448))) = U
	*(*uint16)(unsafe.Add(a, uint32(f+388))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(f+384))) = U
	*(*uint16)(unsafe.Add(a, uint32(f+324))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(f+320))) = U
	*(*uint16)(unsafe.Add(a, uint32(f+260))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(f+256))) = U
	*(*uint16)(unsafe.Add(a, uint32(f+196))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(f+192))) = U
	*(*uint16)(unsafe.Add(a, uint32(f+132))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(f+128))) = U
	*(*uint16)(unsafe.Add(a, uint32(f+68))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = U
	*(*uint16)(unsafe.Add(a, uint32(f+4))) = uint16(V)
	fR = f + 512
	if fR != cu+fK {
		f = fR
		goto f3
	}
	goto ba
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto r
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto q
bd:
	bN = fW
	goto be
bf:
	fY = -1
	goto bg
bh:
	cy = cx
	f0 = fZ
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = 25837860
	ng = 2
	*(*uint16)(unsafe.Add(a, uint32(cy+4))) = uint16(ng)
	f1 = cy - -64
	f2 = f0 - 1
	if f2 != 0 {
		cy = f1
		f0 = f2
		goto f4
	}
	f3 = f1
	goto bi
bj:
	g = f3
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 25837860
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(g+452))) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(g+448))) = W
	*(*uint16)(unsafe.Add(a, uint32(g+388))) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(g+384))) = W
	*(*uint16)(unsafe.Add(a, uint32(g+324))) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(g+320))) = W
	*(*uint16)(unsafe.Add(a, uint32(g+260))) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(g+256))) = W
	*(*uint16)(unsafe.Add(a, uint32(g+196))) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(g+192))) = W
	*(*uint16)(unsafe.Add(a, uint32(g+132))) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(g+128))) = W
	*(*uint16)(unsafe.Add(a, uint32(g+68))) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(g - -64))) = W
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(X)
	f4 = g + 512
	if f4 != cx+fX {
		g = f4
		goto f5
	}
	goto bk
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto t
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto s
bn:
	bO = f9
	goto bo
bp:
	gb = -1
	goto bq
br:
	cB = cA
	gd = gc
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = 25837860
	nj = 2
	*(*uint16)(unsafe.Add(a, uint32(cB+4))) = uint16(nj)
	ge = cB - -64
	gf = gd - 1
	if gf != 0 {
		cB = ge
		gd = gf
		goto f6
	}
	gg = ge
	goto bs
bt:
	h = gg
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 25837860
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(h+452))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(h+448))) = Y
	*(*uint16)(unsafe.Add(a, uint32(h+388))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(h+384))) = Y
	*(*uint16)(unsafe.Add(a, uint32(h+324))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(h+320))) = Y
	*(*uint16)(unsafe.Add(a, uint32(h+260))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(h+256))) = Y
	*(*uint16)(unsafe.Add(a, uint32(h+196))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(h+192))) = Y
	*(*uint16)(unsafe.Add(a, uint32(h+132))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(h+128))) = Y
	*(*uint16)(unsafe.Add(a, uint32(h+68))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = Y
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(Z)
	gh = h + 512
	if gh != cA+ga {
		h = gh
		goto f7
	}
	goto bu
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto v
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto u
bx:
	bP = gm
	goto by
bz:
	gp = -1
	goto bA
bB:
	cE = cD
	gr = gq
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = 25837860
	nm = 2
	*(*uint16)(unsafe.Add(a, uint32(cE+4))) = uint16(nm)
	gs = cE - -64
	gt = gr - 1
	if gt != 0 {
		cE = gs
		gr = gt
		goto f8
	}
	gu = gs
	goto bC
bD:
	i = gu
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 25837860
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(i+452))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i+448))) = aa
	*(*uint16)(unsafe.Add(a, uint32(i+388))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i+384))) = aa
	*(*uint16)(unsafe.Add(a, uint32(i+324))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i+320))) = aa
	*(*uint16)(unsafe.Add(a, uint32(i+260))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i+256))) = aa
	*(*uint16)(unsafe.Add(a, uint32(i+196))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i+192))) = aa
	*(*uint16)(unsafe.Add(a, uint32(i+132))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i+128))) = aa
	*(*uint16)(unsafe.Add(a, uint32(i+68))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i - -64))) = aa
	*(*uint16)(unsafe.Add(a, uint32(i+4))) = uint16(ab)
	gv = i + 512
	if gv != cD+gn {
		i = gv
		goto f9
	}
	goto bE
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto x
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto w
bH:
	bQ = gA
	goto bI
bJ:
	gC = -1
	goto bK
bL:
	cH = cG
	gE = gD
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = 25837860
	np = 2
	*(*uint16)(unsafe.Add(a, uint32(cH+4))) = uint16(np)
	gF = cH - -64
	gG = gE - 1
	if gG != 0 {
		cH = gF
		gE = gG
		goto ga
	}
	gH = gF
	goto bM
bN:
	j = gH
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 25837860
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	ad = 2
	*(*uint16)(unsafe.Add(a, uint32(j+452))) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j+448))) = ac
	*(*uint16)(unsafe.Add(a, uint32(j+388))) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j+384))) = ac
	*(*uint16)(unsafe.Add(a, uint32(j+324))) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j+320))) = ac
	*(*uint16)(unsafe.Add(a, uint32(j+260))) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j+256))) = ac
	*(*uint16)(unsafe.Add(a, uint32(j+196))) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j+192))) = ac
	*(*uint16)(unsafe.Add(a, uint32(j+132))) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j+128))) = ac
	*(*uint16)(unsafe.Add(a, uint32(j+68))) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j - -64))) = ac
	*(*uint16)(unsafe.Add(a, uint32(j+4))) = uint16(ad)
	gI = j + 512
	if gI != cG+gB {
		j = gI
		goto gb
	}
	goto bO
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	goto z
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto y
bR:
	bR = gN
	goto bS
bT:
	gP = -1
	goto bU
bV:
	cK = cJ
	gR = gQ
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = 25837860
	ns = 2
	*(*uint16)(unsafe.Add(a, uint32(cK+4))) = uint16(ns)
	gS = cK - -64
	gT = gR - 1
	if gT != 0 {
		cK = gS
		gR = gT
		goto gc
	}
	gU = gS
	goto bW
bX:
	k = gU
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 25837860
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(k+452))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k+448))) = ae
	*(*uint16)(unsafe.Add(a, uint32(k+388))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k+384))) = ae
	*(*uint16)(unsafe.Add(a, uint32(k+324))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k+320))) = ae
	*(*uint16)(unsafe.Add(a, uint32(k+260))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k+256))) = ae
	*(*uint16)(unsafe.Add(a, uint32(k+196))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k+192))) = ae
	*(*uint16)(unsafe.Add(a, uint32(k+132))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k+128))) = ae
	*(*uint16)(unsafe.Add(a, uint32(k+68))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k - -64))) = ae
	*(*uint16)(unsafe.Add(a, uint32(k+4))) = uint16(af)
	gV = k + 512
	if gV != cJ+gO {
		k = gV
		goto gd
	}
	goto bY
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto B
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto A
b1:
	bS = g0
	goto b2
b3:
	g2 = -1
	goto b4
b5:
	cN = cM
	g4 = g3
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = 25837860
	nv = 2
	*(*uint16)(unsafe.Add(a, uint32(cN+4))) = uint16(nv)
	g5 = cN - -64
	g6 = g4 - 1
	if g6 != 0 {
		cN = g5
		g4 = g6
		goto ge
	}
	g7 = g5
	goto b6
b7:
	l = g7
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 25837860
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(l+452))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l+448))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l+388))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l+384))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l+324))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l+320))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l+260))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l+256))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l+196))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l+192))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l+132))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l+128))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l+68))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l - -64))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l+4))) = uint16(ah)
	g8 = l + 512
	if g8 != cM+g1 {
		l = g8
		goto gf
	}
	goto b8
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto D
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto C
cb:
	bT = hd
	goto cc
cd:
	hf = -1
	goto ce
cf:
	cQ = cP
	hh = hg
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 25837860
	ny = 2
	*(*uint16)(unsafe.Add(a, uint32(cQ+4))) = uint16(ny)
	hi = cQ - -64
	hj = hh - 1
	if hj != 0 {
		cQ = hi
		hh = hj
		goto gg
	}
	hk = hi
	goto cg
ch:
	n = hk
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 25837860
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	aj = 2
	*(*uint16)(unsafe.Add(a, uint32(n+452))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(n+448))) = ai
	*(*uint16)(unsafe.Add(a, uint32(n+388))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(n+384))) = ai
	*(*uint16)(unsafe.Add(a, uint32(n+324))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(n+320))) = ai
	*(*uint16)(unsafe.Add(a, uint32(n+260))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(n+256))) = ai
	*(*uint16)(unsafe.Add(a, uint32(n+196))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(n+192))) = ai
	*(*uint16)(unsafe.Add(a, uint32(n+132))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(n+128))) = ai
	*(*uint16)(unsafe.Add(a, uint32(n+68))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(n - -64))) = ai
	*(*uint16)(unsafe.Add(a, uint32(n+4))) = uint16(aj)
	hl = n + 512
	if hl != cP+he {
		n = hl
		goto gh
	}
	goto ci
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto F
ck:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto E
cl:
	bU = hq
	goto cm
cn:
	hs = -1
	goto co
cp:
	cT = cS
	hu = ht
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = 25837860
	nB = 2
	*(*uint16)(unsafe.Add(a, uint32(cT+4))) = uint16(nB)
	hv = cT - -64
	hw = hu - 1
	if hw != 0 {
		cT = hv
		hu = hw
		goto gi
	}
	hx = hv
	goto cq
cr:
	o = hx
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 25837860
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(o+452))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(o+448))) = ak
	*(*uint16)(unsafe.Add(a, uint32(o+388))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(o+384))) = ak
	*(*uint16)(unsafe.Add(a, uint32(o+324))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(o+320))) = ak
	*(*uint16)(unsafe.Add(a, uint32(o+260))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(o+256))) = ak
	*(*uint16)(unsafe.Add(a, uint32(o+196))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(o+192))) = ak
	*(*uint16)(unsafe.Add(a, uint32(o+132))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(o+128))) = ak
	*(*uint16)(unsafe.Add(a, uint32(o+68))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(o - -64))) = ak
	*(*uint16)(unsafe.Add(a, uint32(o+4))) = uint16(al)
	hy = o + 512
	if hy != cS+hr {
		o = hy
		goto gj
	}
	goto cs
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto H
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto G
cv:
	bV = hD
	goto cw
cx:
	hF = -1
	goto cy
cz:
	cW = cV
	hH = hG
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = 25837860
	nE = 2
	*(*uint16)(unsafe.Add(a, uint32(cW+4))) = uint16(nE)
	hI = cW - -64
	hJ = hH - 1
	if hJ != 0 {
		cW = hI
		hH = hJ
		goto gk
	}
	hK = hI
	goto cA
cB:
	p = hK
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 25837860
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(p+452))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(p+448))) = am
	*(*uint16)(unsafe.Add(a, uint32(p+388))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(p+384))) = am
	*(*uint16)(unsafe.Add(a, uint32(p+324))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(p+320))) = am
	*(*uint16)(unsafe.Add(a, uint32(p+260))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(p+256))) = am
	*(*uint16)(unsafe.Add(a, uint32(p+196))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(p+192))) = am
	*(*uint16)(unsafe.Add(a, uint32(p+132))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(p+128))) = am
	*(*uint16)(unsafe.Add(a, uint32(p+68))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(p - -64))) = am
	*(*uint16)(unsafe.Add(a, uint32(p+4))) = uint16(an)
	hL = p + 512
	if hL != cV+hE {
		p = hL
		goto gl
	}
	goto cC
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	goto J
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto I
cF:
	bW = hQ
	goto cG
cH:
	hS = -1
	goto cI
cJ:
	cZ = cY
	hU = hT
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 25837860
	nH = 2
	*(*uint16)(unsafe.Add(a, uint32(cZ+4))) = uint16(nH)
	hV = cZ - -64
	hW = hU - 1
	if hW != 0 {
		cZ = hV
		hU = hW
		goto gm
	}
	hX = hV
	goto cK
cL:
	q = hX
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 25837860
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(q+452))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(q+448))) = ao
	*(*uint16)(unsafe.Add(a, uint32(q+388))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(q+384))) = ao
	*(*uint16)(unsafe.Add(a, uint32(q+324))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(q+320))) = ao
	*(*uint16)(unsafe.Add(a, uint32(q+260))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(q+256))) = ao
	*(*uint16)(unsafe.Add(a, uint32(q+196))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(q+192))) = ao
	*(*uint16)(unsafe.Add(a, uint32(q+132))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(q+128))) = ao
	*(*uint16)(unsafe.Add(a, uint32(q+68))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(q - -64))) = ao
	*(*uint16)(unsafe.Add(a, uint32(q+4))) = uint16(ap)
	hY = q + 512
	if hY != cY+hR {
		q = hY
		goto gn
	}
	goto cM
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto L
cO:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto K
cP:
	bX = h3
	goto cQ
cR:
	h5 = -1
	goto cS
cT:
	c2 = c1
	h7 = h6
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = 25837860
	nK = 2
	*(*uint16)(unsafe.Add(a, uint32(c2+4))) = uint16(nK)
	h8 = c2 - -64
	h9 = h7 - 1
	if h9 != 0 {
		c2 = h8
		h7 = h9
		goto gp
	}
	ia = h8
	goto cU
cV:
	r = ia
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 25837860
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(r+452))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(r+448))) = aq
	*(*uint16)(unsafe.Add(a, uint32(r+388))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(r+384))) = aq
	*(*uint16)(unsafe.Add(a, uint32(r+324))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(r+320))) = aq
	*(*uint16)(unsafe.Add(a, uint32(r+260))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(r+256))) = aq
	*(*uint16)(unsafe.Add(a, uint32(r+196))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(r+192))) = aq
	*(*uint16)(unsafe.Add(a, uint32(r+132))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(r+128))) = aq
	*(*uint16)(unsafe.Add(a, uint32(r+68))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(r - -64))) = aq
	*(*uint16)(unsafe.Add(a, uint32(r+4))) = uint16(ar)
	ib = r + 512
	if ib != c1+h4 {
		r = ib
		goto gq
	}
	goto cW
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto N
cY:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto M
cZ:
	bY = ih
	goto c0
c1:
	ij = -1
	goto c2
c3:
	c5 = c4
	il = ik
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = 25837860
	nN = 2
	*(*uint16)(unsafe.Add(a, uint32(c5+4))) = uint16(nN)
	im = c5 - -64
	in = il - 1
	if in != 0 {
		c5 = im
		il = in
		goto gr
	}
	io = im
	goto c4
c5:
	s = io
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 25837860
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(s+452))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(s+448))) = as
	*(*uint16)(unsafe.Add(a, uint32(s+388))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(s+384))) = as
	*(*uint16)(unsafe.Add(a, uint32(s+324))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(s+320))) = as
	*(*uint16)(unsafe.Add(a, uint32(s+260))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(s+256))) = as
	*(*uint16)(unsafe.Add(a, uint32(s+196))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(s+192))) = as
	*(*uint16)(unsafe.Add(a, uint32(s+132))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(s+128))) = as
	*(*uint16)(unsafe.Add(a, uint32(s+68))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(s - -64))) = as
	*(*uint16)(unsafe.Add(a, uint32(s+4))) = uint16(at)
	ip = s + 512
	if ip != c4+ii {
		s = ip
		goto gs
	}
	goto c6
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto P
c8:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto O
c9:
	bZ = iu
	goto da
db:
	iw = -1
	goto dc
dd:
	c8 = c7
	iy = ix
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = 25837860
	nQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c8+4))) = uint16(nQ)
	iz = c8 - -64
	iA = iy - 1
	if iA != 0 {
		c8 = iz
		iy = iA
		goto gt
	}
	iB = iz
	goto de
df:
	t = iB
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 25837860
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(t+452))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(t+448))) = au
	*(*uint16)(unsafe.Add(a, uint32(t+388))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(t+384))) = au
	*(*uint16)(unsafe.Add(a, uint32(t+324))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(t+320))) = au
	*(*uint16)(unsafe.Add(a, uint32(t+260))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(t+256))) = au
	*(*uint16)(unsafe.Add(a, uint32(t+196))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(t+192))) = au
	*(*uint16)(unsafe.Add(a, uint32(t+132))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(t+128))) = au
	*(*uint16)(unsafe.Add(a, uint32(t+68))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(t - -64))) = au
	*(*uint16)(unsafe.Add(a, uint32(t+4))) = uint16(av)
	iC = t + 512
	if iC != c7+iv {
		t = iC
		goto gu
	}
	goto dg
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto R
di:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	goto Q
dj:
	b0 = iH
	goto dk
dl:
	iJ = -1
	goto dm
dn:
	db = da
	iL = iK
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = 25837860
	nT = 2
	*(*uint16)(unsafe.Add(a, uint32(db+4))) = uint16(nT)
	iM = db - -64
	iN = iL - 1
	if iN != 0 {
		db = iM
		iL = iN
		goto gv
	}
	iO = iM
	goto do
dp:
	u = iO
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 25837860
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(u+452))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(u+448))) = aw
	*(*uint16)(unsafe.Add(a, uint32(u+388))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(u+384))) = aw
	*(*uint16)(unsafe.Add(a, uint32(u+324))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(u+320))) = aw
	*(*uint16)(unsafe.Add(a, uint32(u+260))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(u+256))) = aw
	*(*uint16)(unsafe.Add(a, uint32(u+196))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(u+192))) = aw
	*(*uint16)(unsafe.Add(a, uint32(u+132))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(u+128))) = aw
	*(*uint16)(unsafe.Add(a, uint32(u+68))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(u - -64))) = aw
	*(*uint16)(unsafe.Add(a, uint32(u+4))) = uint16(ax)
	iP = u + 512
	if iP != da+iI {
		u = iP
		goto gw
	}
	goto dq
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto T
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto S
dt:
	b1 = iU
	goto du
dv:
	iW = -1
	goto dw
dx:
	de = dd
	iY = iX
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = 25837860
	nW = 2
	*(*uint16)(unsafe.Add(a, uint32(de+4))) = uint16(nW)
	iZ = de - -64
	i0 = iY - 1
	if i0 != 0 {
		de = iZ
		iY = i0
		goto gx
	}
	i1 = iZ
	goto dy
dz:
	v = i1
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 25837860
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(v+452))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(v+448))) = ay
	*(*uint16)(unsafe.Add(a, uint32(v+388))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(v+384))) = ay
	*(*uint16)(unsafe.Add(a, uint32(v+324))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(v+320))) = ay
	*(*uint16)(unsafe.Add(a, uint32(v+260))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(v+256))) = ay
	*(*uint16)(unsafe.Add(a, uint32(v+196))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(v+192))) = ay
	*(*uint16)(unsafe.Add(a, uint32(v+132))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(v+128))) = ay
	*(*uint16)(unsafe.Add(a, uint32(v+68))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(v - -64))) = ay
	*(*uint16)(unsafe.Add(a, uint32(v+4))) = uint16(az)
	i2 = v + 512
	if i2 != dd+iV {
		v = i2
		goto gy
	}
	goto dA
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	goto V
dC:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto U
dD:
	b2 = i7
	goto dE
dF:
	i9 = -1
	goto dG
dH:
	dh = dg
	jb = ja
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = 25837860
	nZ = 2
	*(*uint16)(unsafe.Add(a, uint32(dh+4))) = uint16(nZ)
	jc = dh - -64
	jd = jb - 1
	if jd != 0 {
		dh = jc
		jb = jd
		goto gz
	}
	je = jc
	goto dI
dJ:
	w = je
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 25837860
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(w+452))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(w+448))) = aA
	*(*uint16)(unsafe.Add(a, uint32(w+388))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(w+384))) = aA
	*(*uint16)(unsafe.Add(a, uint32(w+324))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(w+320))) = aA
	*(*uint16)(unsafe.Add(a, uint32(w+260))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(w+256))) = aA
	*(*uint16)(unsafe.Add(a, uint32(w+196))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(w+192))) = aA
	*(*uint16)(unsafe.Add(a, uint32(w+132))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(w+128))) = aA
	*(*uint16)(unsafe.Add(a, uint32(w+68))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(w - -64))) = aA
	*(*uint16)(unsafe.Add(a, uint32(w+4))) = uint16(aB)
	jf = w + 512
	if jf != dg+i8 {
		w = jf
		goto gA
	}
	goto dK
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto X
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	goto W
dN:
	b3 = jl
	goto dO
dP:
	jn = -1
	goto dQ
dR:
	dk = dj
	jp = jo
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = 25837860
	n3 = 2
	*(*uint16)(unsafe.Add(a, uint32(dk+4))) = uint16(n3)
	jq = dk - -64
	jr = jp - 1
	if jr != 0 {
		dk = jq
		jp = jr
		goto gB
	}
	js = jq
	goto dS
dT:
	x = js
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 25837860
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(x+452))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(x+448))) = aC
	*(*uint16)(unsafe.Add(a, uint32(x+388))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(x+384))) = aC
	*(*uint16)(unsafe.Add(a, uint32(x+324))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(x+320))) = aC
	*(*uint16)(unsafe.Add(a, uint32(x+260))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(x+256))) = aC
	*(*uint16)(unsafe.Add(a, uint32(x+196))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(x+192))) = aC
	*(*uint16)(unsafe.Add(a, uint32(x+132))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(x+128))) = aC
	*(*uint16)(unsafe.Add(a, uint32(x+68))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(x - -64))) = aC
	*(*uint16)(unsafe.Add(a, uint32(x+4))) = uint16(aD)
	jt = x + 512
	if jt != dj+jm {
		x = jt
		goto gC
	}
	goto dU
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	goto Z
dW:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	goto Y
dX:
	b4 = jy
	goto dY
dZ:
	jA = -1
	goto d0
d1:
	dn = dm
	jC = jB
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = 25837860
	n6 = 2
	*(*uint16)(unsafe.Add(a, uint32(dn+4))) = uint16(n6)
	jD = dn - -64
	jE = jC - 1
	if jE != 0 {
		dn = jD
		jC = jE
		goto gD
	}
	jF = jD
	goto d2
d3:
	y = jF
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 25837860
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(y+452))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(y+448))) = aE
	*(*uint16)(unsafe.Add(a, uint32(y+388))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(y+384))) = aE
	*(*uint16)(unsafe.Add(a, uint32(y+324))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(y+320))) = aE
	*(*uint16)(unsafe.Add(a, uint32(y+260))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(y+256))) = aE
	*(*uint16)(unsafe.Add(a, uint32(y+196))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(y+192))) = aE
	*(*uint16)(unsafe.Add(a, uint32(y+132))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(y+128))) = aE
	*(*uint16)(unsafe.Add(a, uint32(y+68))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(y - -64))) = aE
	*(*uint16)(unsafe.Add(a, uint32(y+4))) = uint16(aF)
	jG = y + 512
	if jG != dm+jz {
		y = jG
		goto gE
	}
	goto d4
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	goto ab
d6:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	goto aa
d7:
	b5 = jL
	goto d8
d9:
	jN = -1
	goto ea
eb:
	dq = dp
	jP = jO
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = 25837860
	n9 = 2
	*(*uint16)(unsafe.Add(a, uint32(dq+4))) = uint16(n9)
	jQ = dq - -64
	jR = jP - 1
	if jR != 0 {
		dq = jQ
		jP = jR
		goto gF
	}
	jS = jQ
	goto ec
ed:
	z = jS
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 25837860
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(z+452))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(z+448))) = aG
	*(*uint16)(unsafe.Add(a, uint32(z+388))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(z+384))) = aG
	*(*uint16)(unsafe.Add(a, uint32(z+324))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(z+320))) = aG
	*(*uint16)(unsafe.Add(a, uint32(z+260))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(z+256))) = aG
	*(*uint16)(unsafe.Add(a, uint32(z+196))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(z+192))) = aG
	*(*uint16)(unsafe.Add(a, uint32(z+132))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(z+128))) = aG
	*(*uint16)(unsafe.Add(a, uint32(z+68))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(z - -64))) = aG
	*(*uint16)(unsafe.Add(a, uint32(z+4))) = uint16(aH)
	jT = z + 512
	if jT != dp+jM {
		z = jT
		goto gG
	}
	goto ee
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	goto ad
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	goto ac
eh:
	b6 = jY
	goto ei
ej:
	j0 = -1
	goto ek
el:
	dt = ds
	j2 = j1
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = 25837860
	oc = 2
	*(*uint16)(unsafe.Add(a, uint32(dt+4))) = uint16(oc)
	j3 = dt - -64
	j4 = j2 - 1
	if j4 != 0 {
		dt = j3
		j2 = j4
		goto gH
	}
	j5 = j3
	goto em
en:
	A = j5
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 25837860
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(A+452))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(A+448))) = aI
	*(*uint16)(unsafe.Add(a, uint32(A+388))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(A+384))) = aI
	*(*uint16)(unsafe.Add(a, uint32(A+324))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(A+320))) = aI
	*(*uint16)(unsafe.Add(a, uint32(A+260))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(A+256))) = aI
	*(*uint16)(unsafe.Add(a, uint32(A+196))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(A+192))) = aI
	*(*uint16)(unsafe.Add(a, uint32(A+132))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(A+128))) = aI
	*(*uint16)(unsafe.Add(a, uint32(A+68))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(A - -64))) = aI
	*(*uint16)(unsafe.Add(a, uint32(A+4))) = uint16(aJ)
	j6 = A + 512
	if j6 != ds+jZ {
		A = j6
		goto gI
	}
	goto eo
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	goto af
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
	goto ae
er:
	b7 = kb
	goto es
et:
	kd = -1
	goto eu
ev:
	dw = dv
	kf = ke
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = 25837860
	of = 2
	*(*uint16)(unsafe.Add(a, uint32(dw+4))) = uint16(of)
	kg = dw - -64
	kh = kf - 1
	if kh != 0 {
		dw = kg
		kf = kh
		goto gJ
	}
	ki = kg
	goto ew
ex:
	B = ki
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 25837860
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(B+452))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(B+448))) = aK
	*(*uint16)(unsafe.Add(a, uint32(B+388))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(B+384))) = aK
	*(*uint16)(unsafe.Add(a, uint32(B+324))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(B+320))) = aK
	*(*uint16)(unsafe.Add(a, uint32(B+260))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(B+256))) = aK
	*(*uint16)(unsafe.Add(a, uint32(B+196))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(B+192))) = aK
	*(*uint16)(unsafe.Add(a, uint32(B+132))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(B+128))) = aK
	*(*uint16)(unsafe.Add(a, uint32(B+68))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(B - -64))) = aK
	*(*uint16)(unsafe.Add(a, uint32(B+4))) = uint16(aL)
	kj = B + 512
	if kj != dv+kc {
		B = kj
		goto gK
	}
	goto ey
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 0
	goto ah
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 0
	goto ag
eB:
	b8 = ko
	goto eC
eD:
	kq = -1
	goto eE
eF:
	dz = dy
	ks = kr
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = 25837860
	oi = 2
	*(*uint16)(unsafe.Add(a, uint32(dz+4))) = uint16(oi)
	kt = dz - -64
	ku = ks - 1
	if ku != 0 {
		dz = kt
		ks = ku
		goto gL
	}
	kv = kt
	goto eG
eH:
	C = kv
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 25837860
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(C+452))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(C+448))) = aM
	*(*uint16)(unsafe.Add(a, uint32(C+388))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(C+384))) = aM
	*(*uint16)(unsafe.Add(a, uint32(C+324))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(C+320))) = aM
	*(*uint16)(unsafe.Add(a, uint32(C+260))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(C+256))) = aM
	*(*uint16)(unsafe.Add(a, uint32(C+196))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(C+192))) = aM
	*(*uint16)(unsafe.Add(a, uint32(C+132))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(C+128))) = aM
	*(*uint16)(unsafe.Add(a, uint32(C+68))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(C - -64))) = aM
	*(*uint16)(unsafe.Add(a, uint32(C+4))) = uint16(aN)
	kw = C + 512
	if kw != dy+kp {
		C = kw
		goto gM
	}
	goto eI
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 0
	goto aj
eK:
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = 0
	goto ai
eL:
	b9 = kB
	goto eM
eN:
	kD = -1
	goto eO
eP:
	dC = dB
	kF = kE
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = 25837860
	ol = 2
	*(*uint16)(unsafe.Add(a, uint32(dC+4))) = uint16(ol)
	kG = dC - -64
	kH = kF - 1
	if kH != 0 {
		dC = kG
		kF = kH
		goto gN
	}
	kI = kG
	goto eQ
eR:
	D = kI
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 25837860
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(D+452))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(D+448))) = aO
	*(*uint16)(unsafe.Add(a, uint32(D+388))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(D+384))) = aO
	*(*uint16)(unsafe.Add(a, uint32(D+324))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(D+320))) = aO
	*(*uint16)(unsafe.Add(a, uint32(D+260))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(D+256))) = aO
	*(*uint16)(unsafe.Add(a, uint32(D+196))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(D+192))) = aO
	*(*uint16)(unsafe.Add(a, uint32(D+132))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(D+128))) = aO
	*(*uint16)(unsafe.Add(a, uint32(D+68))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(D - -64))) = aO
	*(*uint16)(unsafe.Add(a, uint32(D+4))) = uint16(aP)
	kJ = D + 512
	if kJ != dB+kC {
		D = kJ
		goto gO
	}
	goto eS
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = 0
	goto al
eU:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 0
	goto ak
eV:
	ca = kO
	goto eW
eX:
	kQ = -1
	goto eY
eZ:
	dF = dE
	kS = kR
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = 25837860
	oo = 2
	*(*uint16)(unsafe.Add(a, uint32(dF+4))) = uint16(oo)
	kT = dF - -64
	kU = kS - 1
	if kU != 0 {
		dF = kT
		kS = kU
		goto gP
	}
	kV = kT
	goto e0
e1:
	E = kV
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 25837860
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(E+452))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(E+448))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(E+388))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(E+384))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(E+324))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(E+320))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(E+260))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(E+256))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(E+196))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(E+192))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(E+132))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(E+128))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(E+68))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(E - -64))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(E+4))) = uint16(aR)
	kW = E + 512
	if kW != dE+kP {
		E = kW
		goto gQ
	}
	goto e2
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = 0
	goto an
e4:
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = 0
	goto am
e5:
	cb = k1
	goto e6
e7:
	k3 = -1
	goto e8
e9:
	dI = dH
	k5 = k4
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = 25837860
	or = 2
	*(*uint16)(unsafe.Add(a, uint32(dI+4))) = uint16(or)
	k6 = dI - -64
	k7 = k5 - 1
	if k7 != 0 {
		dI = k6
		k5 = k7
		goto gR
	}
	k8 = k6
	goto fa
fb:
	F = k8
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 25837860
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(F+452))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(F+448))) = aS
	*(*uint16)(unsafe.Add(a, uint32(F+388))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(F+384))) = aS
	*(*uint16)(unsafe.Add(a, uint32(F+324))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(F+320))) = aS
	*(*uint16)(unsafe.Add(a, uint32(F+260))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(F+256))) = aS
	*(*uint16)(unsafe.Add(a, uint32(F+196))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(F+192))) = aS
	*(*uint16)(unsafe.Add(a, uint32(F+132))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(F+128))) = aS
	*(*uint16)(unsafe.Add(a, uint32(F+68))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(F - -64))) = aS
	*(*uint16)(unsafe.Add(a, uint32(F+4))) = uint16(aT)
	k9 = F + 512
	if k9 != dH+k2 {
		F = k9
		goto gS
	}
	goto fc
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 0
	goto ap
fe:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 0
	goto ao
ff:
	cc = le
	goto fg
fh:
	lg = -1
	goto fi
fj:
	dL = dK
	li = lh
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = 25837860
	ou = 2
	*(*uint16)(unsafe.Add(a, uint32(dL+4))) = uint16(ou)
	lj = dL - -64
	lk = li - 1
	if lk != 0 {
		dL = lj
		li = lk
		goto gT
	}
	ll = lj
	goto fk
fl:
	G = ll
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 25837860
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(G+452))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(G+448))) = aU
	*(*uint16)(unsafe.Add(a, uint32(G+388))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(G+384))) = aU
	*(*uint16)(unsafe.Add(a, uint32(G+324))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(G+320))) = aU
	*(*uint16)(unsafe.Add(a, uint32(G+260))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(G+256))) = aU
	*(*uint16)(unsafe.Add(a, uint32(G+196))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(G+192))) = aU
	*(*uint16)(unsafe.Add(a, uint32(G+132))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(G+128))) = aU
	*(*uint16)(unsafe.Add(a, uint32(G+68))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(G - -64))) = aU
	*(*uint16)(unsafe.Add(a, uint32(G+4))) = uint16(aV)
	lm = G + 512
	if lm != dK+lf {
		G = lm
		goto gU
	}
	goto fm
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = 0
	goto ar
fo:
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = 0
	goto aq
fp:
	cd = lr
	goto fq
fr:
	lt = -1
	goto fs
ft:
	dO = dN
	lv = lu
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = 25837860
	ox = 2
	*(*uint16)(unsafe.Add(a, uint32(dO+4))) = uint16(ox)
	lw = dO - -64
	lx = lv - 1
	if lx != 0 {
		dO = lw
		lv = lx
		goto gV
	}
	ly = lw
	goto fu
fv:
	H = ly
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 25837860
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(H+452))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(H+448))) = aW
	*(*uint16)(unsafe.Add(a, uint32(H+388))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(H+384))) = aW
	*(*uint16)(unsafe.Add(a, uint32(H+324))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(H+320))) = aW
	*(*uint16)(unsafe.Add(a, uint32(H+260))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(H+256))) = aW
	*(*uint16)(unsafe.Add(a, uint32(H+196))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(H+192))) = aW
	*(*uint16)(unsafe.Add(a, uint32(H+132))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(H+128))) = aW
	*(*uint16)(unsafe.Add(a, uint32(H+68))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(H - -64))) = aW
	*(*uint16)(unsafe.Add(a, uint32(H+4))) = uint16(aX)
	lz = H + 512
	if lz != dN+ls {
		H = lz
		goto gW
	}
	goto fw
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = 0
	goto at
fy:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = 0
	goto as
fz:
	ce = lE
	goto fA
fB:
	lG = -1
	goto fC
fD:
	dR = dQ
	lI = lH
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = 25837860
	oA = 2
	*(*uint16)(unsafe.Add(a, uint32(dR+4))) = uint16(oA)
	lJ = dR - -64
	lK = lI - 1
	if lK != 0 {
		dR = lJ
		lI = lK
		goto gX
	}
	lL = lJ
	goto fE
fF:
	I = lL
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 25837860
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(I+452))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(I+448))) = aY
	*(*uint16)(unsafe.Add(a, uint32(I+388))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(I+384))) = aY
	*(*uint16)(unsafe.Add(a, uint32(I+324))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(I+320))) = aY
	*(*uint16)(unsafe.Add(a, uint32(I+260))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(I+256))) = aY
	*(*uint16)(unsafe.Add(a, uint32(I+196))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(I+192))) = aY
	*(*uint16)(unsafe.Add(a, uint32(I+132))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(I+128))) = aY
	*(*uint16)(unsafe.Add(a, uint32(I+68))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(I - -64))) = aY
	*(*uint16)(unsafe.Add(a, uint32(I+4))) = uint16(aZ)
	lM = I + 512
	if lM != dQ+lF {
		I = lM
		goto gY
	}
	goto fG
fI:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = bE
	lR = 1
	if uint32(bE) <= uint32(lR) {
		goto gZ
	}
	cf = bE
g0:
	lS = cf << 6
	if 67108863 < uint32(bE) {
		goto g1
	}
	lT = lS | 4
g2:
	m.StepsLeft = b - 1
	eI = Fn1061(m, lT)
	a = m.M
	b = m.StepsLeft
	if eI != 0 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	goto a
gZ:
	cf = lR
	goto g0
g1:
	lT = -1
	goto g2
g3:
	*(*int32)(unsafe.Add(a, uint32(eI))) = cf
	dT = eI + 4
	lU = cf & 7
	if lU != 0 {
		goto g4
	}
	lY = dT
g5:
	if 7 <= uint32((cf-1)&67108863) {
		goto g6
	}
g7:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = dT
	if bE <= 0 {
		goto a
	}
	dV = 0
	l2 = bE
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	l3 = 1
	m.StepsLeft = b - 1
	oF = Fn8750(m, oE+dV, dV+lQ, l3)
	a = m.M
	b = m.StepsLeft
	l4 = l2 - l3
	if l4 != 0 {
		dV = dV - -64
		l2 = l4
		goto g8
	}
	goto a
g4:
	dU = dT
	lV = lU
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = 25837860
	oD = 2
	*(*uint16)(unsafe.Add(a, uint32(dU+4))) = uint16(oD)
	lW = dU - -64
	lX = lV - 1
	if lX != 0 {
		dU = lW
		lV = lX
		goto g9
	}
	lY = lW
	goto g5
g6:
	J = lY
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 25837860
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(J+452))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(J+448))) = a0
	*(*uint16)(unsafe.Add(a, uint32(J+388))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(J+384))) = a0
	*(*uint16)(unsafe.Add(a, uint32(J+324))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(J+320))) = a0
	*(*uint16)(unsafe.Add(a, uint32(J+260))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(J+256))) = a0
	*(*uint16)(unsafe.Add(a, uint32(J+196))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(J+192))) = a0
	*(*uint16)(unsafe.Add(a, uint32(J+132))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(J+128))) = a0
	*(*uint16)(unsafe.Add(a, uint32(J+68))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(J - -64))) = a0
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(a1)
	lZ = J + 512
	if lZ != dT+lS {
		J = lZ
		goto ha
	}
	goto g7
fJ:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = bF
	l6 = 1
	if uint32(bF) <= uint32(l6) {
		goto hb
	}
	cg = bF
hc:
	l7 = cg << 6
	if 67108863 < uint32(bF) {
		goto hd
	}
	l8 = l7 | 4
he:
	m.StepsLeft = b - 1
	eJ = Fn1061(m, l8)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 0
	goto b
hb:
	cg = l6
	goto hc
hd:
	l8 = -1
	goto he
hf:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cg
	dW = eJ + 4
	l9 = cg & 7
	if l9 != 0 {
		goto hg
	}
	md = dW
hh:
	if 7 <= uint32((cg-1)&67108863) {
		goto hi
	}
hj:
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = dW
	if bF <= 0 {
		goto b
	}
	dY = 0
	mf = bF
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	mg = 1
	m.StepsLeft = b - 1
	oI = Fn8750(m, oH+dY, dY+l5, mg)
	a = m.M
	b = m.StepsLeft
	mh = mf - mg
	if mh != 0 {
		dY = dY - -64
		mf = mh
		goto hk
	}
	goto b
hg:
	dX = dW
	ma = l9
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = 25837860
	oG = 2
	*(*uint16)(unsafe.Add(a, uint32(dX+4))) = uint16(oG)
	mb = dX - -64
	mc = ma - 1
	if mc != 0 {
		dX = mb
		ma = mc
		goto hl
	}
	md = mb
	goto hh
hi:
	K = md
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 25837860
	*(*int32)(unsafe.Add(a, uint32(K))) = a2
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(K+452))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(K+448))) = a2
	*(*uint16)(unsafe.Add(a, uint32(K+388))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(K+384))) = a2
	*(*uint16)(unsafe.Add(a, uint32(K+324))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(K+320))) = a2
	*(*uint16)(unsafe.Add(a, uint32(K+260))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(K+256))) = a2
	*(*uint16)(unsafe.Add(a, uint32(K+196))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(K+192))) = a2
	*(*uint16)(unsafe.Add(a, uint32(K+132))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(K+128))) = a2
	*(*uint16)(unsafe.Add(a, uint32(K+68))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(K - -64))) = a2
	*(*uint16)(unsafe.Add(a, uint32(K+4))) = uint16(a3)
	me = K + 512
	if me != dW+l7 {
		K = me
		goto hm
	}
	goto hj
fK:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = bG
	mj = 1
	if uint32(bG) <= uint32(mj) {
		goto hn
	}
	ch = bG
ho:
	mk = ch << 6
	if 67108863 < uint32(bG) {
		goto hp
	}
	ml = mk | 4
hq:
	m.StepsLeft = b - 1
	eK = Fn1061(m, ml)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	goto c
hn:
	ch = mj
	goto ho
hp:
	ml = -1
	goto hq
hr:
	*(*int32)(unsafe.Add(a, uint32(eK))) = ch
	dZ = eK + 4
	mm = ch & 7
	if mm != 0 {
		goto hs
	}
	mq = dZ
ht:
	if 7 <= uint32((ch-1)&67108863) {
		goto hu
	}
hv:
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = dZ
	if bG <= 0 {
		goto c
	}
	d1 = 0
	ms = bG
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	mt = 1
	m.StepsLeft = b - 1
	oL = Fn8750(m, oK+d1, d1+mi, mt)
	a = m.M
	b = m.StepsLeft
	mu = ms - mt
	if mu != 0 {
		d1 = d1 - -64
		ms = mu
		goto hw
	}
	goto c
hs:
	d0 = dZ
	mn = mm
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = 25837860
	oJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d0+4))) = uint16(oJ)
	mo = d0 - -64
	mp = mn - 1
	if mp != 0 {
		d0 = mo
		mn = mp
		goto hx
	}
	mq = mo
	goto ht
hu:
	L = mq
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 25837860
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(L+452))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(L+448))) = a4
	*(*uint16)(unsafe.Add(a, uint32(L+388))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(L+384))) = a4
	*(*uint16)(unsafe.Add(a, uint32(L+324))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(L+320))) = a4
	*(*uint16)(unsafe.Add(a, uint32(L+260))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(L+256))) = a4
	*(*uint16)(unsafe.Add(a, uint32(L+196))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(L+192))) = a4
	*(*uint16)(unsafe.Add(a, uint32(L+132))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(L+128))) = a4
	*(*uint16)(unsafe.Add(a, uint32(L+68))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(L - -64))) = a4
	*(*uint16)(unsafe.Add(a, uint32(L+4))) = uint16(a5)
	mr = L + 512
	if mr != dZ+mk {
		L = mr
		goto hy
	}
	goto hv
fL:
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = mv
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = eL
	oN = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	mw = eL << 2
	if mw != 0 {
		goto hz
	}
	eM = 25542640
hA:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = eM
	mx = 0
	if base.B2i32(eM == mx)|base.B2i32(eL <= mx) != 0 {
		goto d
	}
	d2 = 0
	d3 = mv
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = 1
	if uint32(d3) <= uint32(my) {
		goto hC
	}
	ci = d3
hD:
	mz = ci << 6
	if 67108863 < uint32(d3) {
		goto hE
	}
	mA = mz | 4
hF:
	m.StepsLeft = b - 1
	eN = Fn1061(m, mA)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		eO = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = ci
	cj = eN + 4
	mB = ci & 7
	if mB != 0 {
		goto hG
	}
	mF = cj
hH:
	if uint32((ci-1)&67108863) < 7 {
		eO = cj
		goto au
	}
	N = mF
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 25837860
	*(*int32)(unsafe.Add(a, uint32(N))) = a6
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(N+452))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(N+448))) = a6
	*(*uint16)(unsafe.Add(a, uint32(N+388))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(N+384))) = a6
	*(*uint16)(unsafe.Add(a, uint32(N+324))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(N+320))) = a6
	*(*uint16)(unsafe.Add(a, uint32(N+260))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(N+256))) = a6
	*(*uint16)(unsafe.Add(a, uint32(N+196))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(N+192))) = a6
	*(*uint16)(unsafe.Add(a, uint32(N+132))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(N+128))) = a6
	*(*uint16)(unsafe.Add(a, uint32(N+68))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(N - -64))) = a6
	*(*uint16)(unsafe.Add(a, uint32(N+4))) = uint16(a7)
	mG = N + 512
	if mG != cj+mz {
		N = mG
		goto hI
	}
	eO = cj
au:
	d5 = d2 << 2
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(d5+oQ))) = eO
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	oS = *(*int32)(unsafe.Add(a, uint32(oR+d5)))
	if oS == 0 {
		goto hJ
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 0 < mO {
		goto hK
	}
	mU = mO
hL:
	mV = d2 + 1
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if mV < o2 {
		d2 = mV
		d3 = mU
		goto hB
	}
	goto d
hz:
	m.StepsLeft = b - 1
	oO = Fn1061(m, mw)
	a = m.M
	b = m.StepsLeft
	eM = oO
	goto hA
hC:
	ci = my
	goto hD
hE:
	mA = -1
	goto hF
hG:
	d4 = cj
	mC = mB
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = 25837860
	oP = 2
	*(*uint16)(unsafe.Add(a, uint32(d4+4))) = uint16(oP)
	mD = d4 - -64
	mE = mC - 1
	if mE != 0 {
		d4 = mD
		mC = mE
		goto hM
	}
	mF = mD
	goto hH
hJ:
	d6 = d2
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	eP = *(*int32)(unsafe.Add(a, uint32(oT+d6<<2)))
	if eP == 0 {
		goto av
	}
	eQ = eP - 4
	mH = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if mH != 0 {
		goto hO
	}
hP:
	if eQ == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, eQ)
	a = m.M
	b = m.StepsLeft
av:
	if 0 < d6 {
		d6 = d6 - 1
		goto hN
	}
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if mN != 25542640 {
		goto hQ
	}
hR:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = 0
	goto d
hO:
	eR = mH << 6
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = eR + eP
	*(*int32)(unsafe.Add(a, uint32(eS+-64))) = 25837860
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(eS-60))))
	if oU&4 == 0 {
		goto g
	}
	mI = eS - 48
	oV = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = oV - 4
	oW = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mK = oW - 1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mK
	if mK != 0 {
		goto g
	}
	oX = *(*int32)(unsafe.Add(a, uint32(mI)))
	mL = oX - 4
	if mL == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, mL)
	a = m.M
	b = m.StepsLeft
g:
	mM = eR + -64
	if mM != 0 {
		eR = mM
		goto hS
	}
	goto hP
hQ:
	m.StepsLeft = b - 1
	Fn1062(m, mN)
	a = m.M
	b = m.StepsLeft
	goto hR
hK:
	mP = 0
	d7 = mP
	mQ = mP
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY+d5)))
	o0 = *(*int32)(unsafe.Add(a, uint32(d5+oN)))
	mR = 1
	m.StepsLeft = b - 1
	o1 = Fn8750(m, oZ+d7, o0+d7, mR)
	a = m.M
	b = m.StepsLeft
	mS = mQ + mR
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if mS < mT {
		d7 = d7 - -64
		mQ = mS
		goto hT
	}
	mU = mT
	goto hL
fM:
	mW = 320
	eT = l0 + mW
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if o3 != 2 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if ck == 0 {
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	mX = 0
	if base.B2i32(eU == mX)|base.B2i32(eU == 25542640) == mX {
		goto hU
	}
hV:
	eV = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	mY = 0
	if base.B2i32(eV == mY)|base.B2i32(eV == 25542640) == mY {
		goto hW
	}
hX:
	if ck == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
h:
	o4 = 0
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(o4)
	m.StepsLeft = b - 1
	Fn8478(m, eT, l1+mW)
	a = m.M
	b = m.StepsLeft
	goto fN
hU:
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	goto hV
hW:
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto hX
}
