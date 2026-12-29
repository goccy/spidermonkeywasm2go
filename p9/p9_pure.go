//go:build !arm64 && !amd64

package p9

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p8"
	"sync/atomic"
	"unsafe"
)

func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var gV uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Jf, gW, s, gX, Jg, Jh, oA, Ji, Jj, Jk, oB, av, Jl, Jm, bD, Jn int32
	var oC, Jo, oD, oE, oF, Jp, oG, oH, oI, oJ, oK, Jq, Jr, Js, Jt, Ju int32
	var bE, oL, Jv, Jw, oM, Jx, bF, oN, Jy, oO, Jz, oP, oQ, JA, bG, JB int32
	var gY, JC, JD, aR, JE, ak, oR, JF, JG, JH, JI, JJ, oS, bH, JK, gZ int32
	var JL, dg, JM, JN, oT, JO, g0, oU, JP, e, JQ, v, JR, JS, JT, JU int32
	var oV, g1, JV, JW, g2, JX, JY, JZ, oW, oX, J0, J1, J2, J3, J4, oY int32
	var w, g3, oZ, g4, o0, g5, g6, J5, k, h, J6, J7, J8, o1, dh, J9 int32
	var Ka, Kb, o2, Kc, Kd, Ke, Kf, o3, Kg, Kh, o4, Ki, o5, o6, Kj, Kk int32
	var Kl, o7, o8, Km, Kn, o9, Ko, pa, Kp, pb, pc, pd, pe, di, pf, pg int32
	var Kq, Kr, Ks, ph, pi, pj, pk, Kt, g7, Ku, Kv, pl, Kw, Kx, ag, Ky int32
	var Kz, KA, g8, KB, KC, KD, pm, pn, KE, KF, KG, po, KH, KI, KJ, aS int32
	var bI, KK, KL, ab, pp, g9, KM, pq, pr, KN, ps, ha, pt, KO, pu, pv int32
	var pw, KP, KQ, al, KR, dj, KS, KT, KU, px, py, dk, hb, dl, KV, KW int32
	var hc, KX, KY, N, pz, pA, dm, pB, pC, KZ, K0, K1, pD, pE, pF, pG int32
	var hd, he, pH, pI, hf, ac, pJ, pK, pL, pM, pN, dn, pO, pP, K2, K3 int32
	var K4, pQ, pR, pS, pT, K5, K6, K7, K8, hg, pU, aw, K9, do, hh, dp int32
	var La, bJ, bK, Lb, dq, bL, pV, dr, Lc, Ld, Le, Lf, Lg, Lh, bM, ds int32
	var Li, Lj, pW, hi, Lk, Ll, hj, Lm, Ln, Lo, pX, pY, Lp, Lq, Lr, Ls int32
	var Lt, Lu, d, c, hk, pZ, Lv, Lw, p0, p1, Lx, Ly, Lz, LA, LB, p2 int32
	var p3, LC, LD, p4, LE, LF, p5, LG, hl, LH, p6, LI, p7, LJ, l, hm int32
	var p8, LK, LL, LM, q, p9, aT, LN, qa, hn, dt, qb, qc, LO, LP, LQ int32
	var qd, qe, qf, qg, LR, LS, LT, LU, LV, LW, qh, LX, LY, LZ, ho, L0 int32
	var L2, L3, Ma, qi, du, qj, Mb, Mc, Md, Me, qk, Mf, hp, Mg, ql, Mh int32
	var qm, Mi, Mj, Mk, qn, qo, Ml, Mm, qp, Mn, Mo, Mp, Mq, Mr, Ms, Mt int32
	var Mu, Mv, qq, dv, qr, qs, Mw, Mx, My, qt, qu, qv, qw, Mz, MA, MB int32
	var MC, MD, dw, ME, MF, MG, MH, qx, qy, MI, MJ, MK, ML, qz, hq, MM int32
	var MN, MO, MP, hr, MQ, MR, MS, MT, qA, dx, qB, MU, MV, MW, MX, qC int32
	var MY, hs, MZ, qD, M0, qE, M1, M2, M3, qF, qG, M4, M5, qH, M6, M7 int32
	var M8, M9, Na, Nb, qI, qJ, dy, qK, qL, Nc, Nd, Ne, qM, qN, qO, qP int32
	var Nf, Ng, Nh, ht, Ni, Nj, Nk, Nl, qQ, dz, qR, Nm, Nn, No, Np, qS int32
	var Nq, hu, Nr, qT, Ns, qU, Nt, Nu, Nv, qV, qW, Nw, Nx, qX, Ny, qY int32
	var qZ, dA, S, hv, Nz, NA, NB, NC, ND, NE, NF, NG, NH, dB, NI, NJ int32
	var NK, NL, q0, q1, NM, NN, NO, NP, q2, hw, aU, NQ, NR, NS, NT, q3 int32
	var q4, NU, NV, NW, q5, NX, NY, NZ, t, n, i, hx, hy, N0, N1, N2 int32
	var N3, N4, N5, N6, N7, dC, hz, N8, N9, dD, Oa, Ob, q6, q7, hA, Oc int32
	var Od, q8, Oe, q9, hB, ra, Of, Og, Oh, Oi, Oj, hC, hD, hE, Ok, Ol int32
	var Om, hF, On, Oo, dE, Op, Oq, rb, Or, hG, Os, rc, rd, re, rf, rg int32
	var rh, dF, Ot, Ou, Ov, ri, rj, rk, rl, Ow, rm, Ox, ah, Oy, Oz, OA int32
	var hH, OB, OC, OD, rn, ro, OE, OF, OG, rp, OH, OI, OJ, OK, OL, OM int32
	var rq, ON, OO, OP, rr, OQ, OR, OS, dG, rs, hI, OT, OU, hJ, OV, rt int32
	var OW, OX, ru, OY, OZ, O0, O1, O2, O3, dH, rv, hK, O4, O5, O6, hL int32
	var O7, O8, dI, O9, Pa, rw, Pb, ax, Pc, Pd, ai, rx, hM, hN, ry, hO int32
	var Pe, Pf, Pg, hP, Ph, Pi, dJ, Pj, Pk, rz, Pl, dK, rA, Pm, rB, Pn int32
	var Po, Pp, rC, rD, Pq, rE, dL, rF, rG, Pr, rH, Ps, Pt, Pu, dM, rI int32
	var rJ, hQ, Pv, rK, rL, Pw, Px, dN, dO, hR, dP, dQ, Py, dR, hS, dS int32
	var rM, Pz, rN, PA, rO, PB, rP, hT, PC, rQ, rR, PD, rS, hU, rT, PE int32
	var rU, rV, rW, PF, PG, am, PH, dT, PI, PJ, PK, rX, rY, dU, hV, dV int32
	var PL, PM, hW, PN, PO, O, PP, PQ, rZ, bN, r0, r1, dW, r2, PR, PS int32
	var PT, r3, r4, r5, r6, hX, r7, hY, r8, hZ, r9, aV, sa, sb, sc, h0 int32
	var dX, sd, se, dY, PU, PV, PW, sf, sg, sh, si, sj, PX, PY, PZ, P0 int32
	var h1, sk, ay, P1, dZ, h2, d0, P2, bO, bP, P3, bQ, d1, d2, sl, P4 int32
	var P5, P6, P7, P8, P9, bR, d3, Qa, Qb, h3, Qc, Qd, Qe, Qf, sm, d4 int32
	var sn, Qg, Qh, Qi, Qj, so, Qk, h4, Ql, sp, Qm, sq, Qn, Qo, Qp, sr int32
	var ss, Qq, Qr, st, Qs, bS, h5, h6, Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA int32
	var su, sv, QB, h7, sw, h8, QC, QD, QE, h9, QF, QG, d5, QH, QI, sx int32
	var QJ, d6, QK, QL, QM, sy, sz, sA, sB, sC, sD, sE, QN, sF, ia, QO int32
	var QP, sG, QQ, ib, sH, ic, QR, QS, QT, id, QU, QV, d7, QW, QX, sI int32
	var QY, ie, QZ, Q0, Q1, Q2, Q3, sJ, Q4, ig, d8, sK, ih, Q5, az, Q6 int32
	var sL, sM, aW, sN, ii, ij, sO, ik, sP, sQ, sR, il, sS, Q7, im, sT int32
	var sU, Q8, in, sV, Q9, bT, Ra, sW, d9, Rb, sX, sY, Rc, io, sZ, ea int32
	var ip, aX, s0, s1, iq, s2, ir, s3, Rd, s4, Re, Rf, s5, s6, s7, is int32
	var it, s8, iu, s9, ta, tb, iv, Rg, z, iw, tc, Rh, Ri, td, te, Rj int32
	var Rk, Rl, Rm, ix, iy, bU, eb, tf, tg, iz, iA, iB, iC, th, ec, ti int32
	var iD, iE, tj, tk, tl, Rn, Ro, ed, Rp, tm, iF, iG, iH, tn, to, tp int32
	var tq, tr, ts, tt, iI, aY, Rq, Rr, Rs, Rt, tu, tv, A, iJ, tw, Ru int32
	var Rv, tx, ty, Rw, Rx, Ry, Rz, iK, iL, bV, ee, tz, tA, iM, iN, iO int32
	var iP, tB, ef, tC, iQ, iR, tD, tE, tF, RA, RB, eg, RC, tG, iS, iT int32
	var iU, tH, tI, tJ, tK, RD, eh, RE, RF, RG, iV, tL, tM, RH, RI, RJ int32
	var iW, RK, RL, iX, RM, RN, RO, bW, ad, iY, bX, iZ, tN, i0, i1, tO int32
	var tP, tQ, tR, tS, tT, ei, tU, tV, i2, tW, tX, i3, tY, i4, i5, tZ int32
	var t0, t1, t2, t3, i6, i7, t4, RP, t5, i8, t6, i9, ja, t7, t8, t9 int32
	var ua, ub, jb, ej, RQ, aZ, jc, jd, uc, RR, RS, RT, RU, RV, RW, ud int32
	var ue, je, uf, RX, ug, ek, RY, a0, jf, jg, uh, RZ, R0, R1, R2, R3 int32
	var R4, ui, uj, jh, uk, R5, ul, R6, R7, el, ji, R8, R9, Sa, um, un int32
	var jj, uo, ae, jk, jl, bY, jm, up, jn, jo, uq, ur, us, ut, uu, uv int32
	var em, uw, ux, jp, uy, uz, jq, uA, jr, js, uB, uC, uD, uE, uF, jt int32
	var ju, uG, Sb, uH, jv, uI, jw, jx, uJ, uK, uL, uM, uN, jy, Sc, en int32
	var Sd, Se, Sf, jz, Sg, Sh, Si, Sj, uO, eo, uP, Sk, Sl, Sm, Sn, uQ int32
	var So, jA, Sp, uR, Sq, uS, Sr, Ss, St, uT, uU, Su, Sv, uV, Sw, uW int32
	var jB, jC, Sx, Sy, Sz, SA, SB, SC, SD, SE, uX, SF, SG, SH, uY, SI int32
	var B, SJ, SK, SL, ep, uZ, SM, SN, SO, SP, SQ, u0, SR, SS, u1, ST int32
	var SU, u2, jD, eq, SV, jE, jF, jG, u3, u4, u5, u6, SW, u7, SX, SY int32
	var SZ, S0, S1, u8, S2, S3, S4, S5, S6, jH, jI, jJ, S7, S8, S9, Ta int32
	var u9, jK, Tb, va, bZ, Tc, a1, b0, er, Td, jL, Te, Tf, Tg, Th, Ti int32
	var Tj, Tk, Tl, Tm, Tn, jM, To, b1, Tp, Tq, Tr, Ts, Tt, vb, jN, Tu int32
	var vc, b2, Tv, a2, b3, es, Tw, jO, Tx, Ty, Tz, TA, TB, TC, TD, TE int32
	var TF, TG, jP, TH, b4, TI, TJ, TK, TL, vd, ve, vf, vg, TM, TN, vh int32
	var vi, TO, TP, jQ, TQ, TR, TS, TT, vj, et, vk, TU, TV, TW, TX, vl int32
	var TY, jR, TZ, vm, T1, vn, T2, T3, T4, vo, vp, T5, T6, vq, T7, jS int32
	var jT, jU, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, vr, Ug, jV, Uh, Ui, Uj int32
	var Uk, vs, eu, vt, Ul, Um, Un, Uo, vu, Up, jW, Uq, vv, Ur, vw, Us int32
	var Ut, Uu, vx, vy, Uv, Uw, vz, Ux, b5, jX, jY, Uy, Uz, UA, UB, UC int32
	var UD, UE, UF, vA, UG, UH, vB, UI, vC, UJ, jZ, UK, UL, UM, UN, vD int32
	var ev, vE, UO, UP, UQ, UR, vF, US, j0, UT, vG, UU, vH, UV, UW, UX int32
	var vI, vJ, UY, UZ, vK, U0, j1, vL, U1, U2, U3, U4, U5, U6, j2, U7 int32
	var U8, U9, Va, vM, ew, vN, Vb, Vc, Vd, Ve, vO, Vf, j3, Vg, vP, Vh int32
	var vQ, Vi, Vj, Vk, vR, vS, Vl, Vm, vT, Vn, ex, vU, Vo, Vp, vV, Vq int32
	var Vr, Vs, j4, Vt, Vu, Vv, Vw, vW, ey, vX, Vx, Vy, Vz, VA, vY, VB int32
	var j5, VC, vZ, VD, v0, VE, VF, VG, v1, v2, VH, VI, v3, VJ, v4, b6 int32
	var v5, v6, VK, VL, VM, VN, VO, v7, v8, v9, VP, VQ, VR, VS, W, y int32
	var ez, VT, wa, eA, VU, j6, eB, b7, a3, eC, VV, VW, j7, j8, VX, VY int32
	var b8, VZ, b9, wb, V0, j9, wc, eD, wd, eE, ka, we, wf, kb, V1, wg int32
	var wh, wi, wj, kc, eF, kd, V2, wk, wl, wm, wn, V3, ca, cb, eG, cc int32
	var wo, eH, wp, ke, kf, V4, a4, wq, V5, V6, V7, V8, wr, V9, Wa, Wb int32
	var Wc, ws, kg, Wd, eI, wt, We, eJ, Wf, wu, wv, ww, wx, a5, wy, Wg int32
	var Wh, Wi, Wj, wz, Wk, Wl, Wm, Wn, wA, kh, Wo, wB, wC, Wp, Wq, aA int32
	var wD, wE, Wr, Ws, wF, wG, ki, wH, kj, Wt, wI, wJ, Wu, cd, wK, Wv int32
	var Ww, Wx, Wy, wL, wM, wN, Wz, kk, wO, wP, wQ, kl, km, wR, kn, eK int32
	var wS, wT, ko, wU, wV, wW, wX, kp, kq, wY, kr, wZ, w0, ks, WA, w1 int32
	var WB, kt, ku, w2, kv, w3, w4, kw, w5, w6, a6, w7, WC, WD, WE, WF int32
	var w8, WG, WH, WI, WJ, w9, kx, xa, WK, ky, WL, WM, WN, WO, xb, eL int32
	var xc, WP, WQ, WR, WS, xd, WT, kz, WU, xe, WV, xf, WW, WX, WY, xg int32
	var xh, WZ, W0, xi, W1, W2, W3, W4, W5, W6, W7, kA, W8, W9, Xa, Xb int32
	var xj, eM, xk, Xc, Xd, Xe, Xf, xl, Xg, kB, Xh, xm, Xi, xn, Xj, Xk int32
	var Xl, xo, xp, Xm, Xn, xq, Xo, Xp, Xq, Xr, Xs, kC, Xt, Xu, Xv, Xw int32
	var xr, eN, xs, Xx, Xy, Xz, XA, xt, XB, kD, XC, xu, XD, xv, XE, XF int32
	var XG, xw, xx, XH, XI, xy, XJ, xz, aB, T, XK, XL, XM, kE, XN, XO int32
	var XP, XQ, xA, eO, xB, XR, XS, XT, XU, xC, XV, kF, XW, xD, XX, xE int32
	var XY, XZ, X0, xF, xG, X1, X2, xH, X3, X4, an, xI, eP, X5, X6, X7 int32
	var X8, xJ, xK, X9, Ya, Yb, Yc, xL, kG, Yd, kH, Ye, Yf, Yg, Yh, xM int32
	var eQ, xN, Yi, Yj, Yk, Yl, xO, Ym, kI, Yn, xP, Yo, xQ, Yp, Yq, Yr int32
	var xR, xS, Ys, Yt, xT, Yu, xU, a7, Yv, Yw, Yx, Yy, xV, xW, Yz, kJ int32
	var YA, YB, YC, YD, xX, eR, xY, YE, YF, YG, YH, xZ, YI, kK, YJ, x0 int32
	var YK, x1, YL, YM, YN, x2, x3, YO, YP, x4, YQ, YR, YS, YT, YU, kL int32
	var YV, YW, YX, YY, x5, eS, x6, YZ, Y0, Y1, Y2, x7, Y3, kM, Y4, x8 int32
	var Y5, x9, Y6, Y7, Y8, ya, yb, Y9, Za, yc, Zb, Zc, kN, Zd, Ze, Zf int32
	var Zg, yd, eT, ye, Zh, Zi, Zj, Zk, yf, Zl, kO, Zm, yg, Zn, yh, Zo int32
	var Zp, Zq, yi, yj, Zr, Zs, yk, Zt, kP, kQ, Zu, Zv, Zw, Zx, Zy, Zz int32
	var ZA, ZB, yl, ZC, kR, ZD, ZE, ZF, ZG, ym, eU, yn, ZH, ZI, ZJ, ZK int32
	var yo, ZL, kS, ZM, yp, ZN, yq, ZO, ZP, ZQ, yr, ys, ZR, ZS, yt, ZT int32
	var ZU, kT, ZV, ZW, ZX, ZY, yu, eV, yv, ZZ, Z0, Z1, Z2, yw, Z3, kU int32
	var Z4, yx, Z5, yy, Z6, Z7, Z8, yz, yA, Z9, aaa, yB, aab, yC, aac, aad int32
	var aae, kV, aC, aaf, eW, kW, eX, aag, ce, cf, aah, eY, cg, yD, eZ, yE int32
	var aai, kX, yF, yG, yH, yI, ch, e0, aaj, aak, aal, a8, yJ, P, x, kY int32
	var yK, aam, yL, e1, yM, aan, aao, aap, yN, yO, yP, yQ, aaq, aar, aas, aat int32
	var aau, yR, yS, aav, aaw, yT, o, f, kZ, g, C, j, yU, aD, aax, yV int32
	var k0, yW, k1, yX, k2, yY, aay, aaz, aaA, yZ, y0, y1, a9, e2, aaB, aaC int32
	var aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, y2, y3, aaN, aaO, aaP, aaQ int32
	var aaR, y4, y5, aE, aaS, y6, aaT, aaU, y7, k3, y8, k4, y9, k5, za, aaV int32
	var aaW, aaX, zb, zc, zd, ba, e3, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, aa6 int32
	var aa7, aa8, aa9, ze, aba, abb, abc, zf, zg, aF, abd, zh, abe, abf, zi, k6 int32
	var zj, k7, zk, k8, zl, abg, abh, abi, zm, zn, zo, bb, e4, abj, abk, abl int32
	var abm, abn, abo, abp, abq, abr, abs, abt, abu, zp, abv, abw, abx, zq, zr, k9 int32
	var aby, abz, abA, zs, zt, la, abB, abC, abD, zu, zv, lb, abE, abF, abG, zw int32
	var zx, lc, abH, abI, abJ, zy, zz, ld, abK, abL, abM, zA, zB, le, abN, abO int32
	var abP, zC, zD, lf, abQ, abR, abS, zE, zF, lg, abT, abU, abV, zG, zH, lh int32
	var abW, abX, abY, zI, zJ, li, abZ, ab0, ab1, zK, zL, lj, ab2, ab3, ab4, zM int32
	var zN, lk, ab5, ab6, ab7, zO, zP, e5, e6, ab8, ab9, aca, acb, zQ, zR, acc int32
	var acd, ace, acf, zS, ll, zT, zU, e7, acg, ach, zV, zW, lm, zX, aci, acj int32
	var zY, zZ, aG, ack, e8, ln, e9, acl, ci, cj, acm, fa, ck, z0, fb, z1 int32
	var acn, aco, acp, fc, cl, acq, z2, acr, acs, z3, bc, act, cm, acu, z4, acv int32
	var z5, z6, z7, acw, z8, z9, Aa, Ab, acx, Ac, acy, acz, acA, X, Ad, lo int32
	var lp, acB, lq, acC, Ae, acD, acE, acF, acG, acH, cn, acI, lr, acJ, fd, acK int32
	var acL, acM, Af, Ag, Ah, r, Ai, Aj, ls, acN, acO, acP, Ak, Al, Am, lt int32
	var acQ, acR, acS, An, Ao, Ap, lu, acT, acU, acV, Aq, Ar, As, lv, acW, acX int32
	var acY, At, Au, Av, lw, acZ, ac0, ac1, Aw, Ax, Ay, lx, ac2, ac3, ac4, Az int32
	var AA, AB, ly, ac5, ac6, ac7, AC, AD, AE, lz, ac8, ac9, ada, AF, AG, AH int32
	var lA, adb, adc, add, AI, AJ, AK, lB, ade, adf, adg, AL, AM, AN, lC, adh int32
	var adi, adj, AO, AP, AQ, lD, adk, adl, adm, AR, AS, AT, fe, ff, adn, ado int32
	var adp, adq, AU, AV, adr, ads, adt, adu, AW, lE, AX, AY, AZ, fg, adv, adw int32
	var A0, A1, A2, fh, adx, A3, A4, ady, adz, A5, bd, adA, adB, adC, adD, be int32
	var adE, A6, lF, lG, fi, adF, bf, lH, adG, fj, co, A7, lI, adH, adI, adJ int32
	var A8, fk, cp, A9, adK, bg, adL, Ba, lJ, lK, fl, adM, bh, lL, adN, fm int32
	var cq, Bb, lM, adO, adP, adQ, Bc, fn, cr, Bd, adR, aH, adS, fo, lN, fp int32
	var adT, cs, ct, adU, fq, cu, Be, fr, Bf, adV, adW, adX, adY, adZ, ad0, fs int32
	var cv, ad1, ad2, cw, ao, E, Bg, lO, Bh, lP, Bi, Bj, lQ, ad3, ad4, ad5 int32
	var Bk, Bl, Bm, bi, ft, ad6, ad7, ad8, ad9, aea, aeb, aec, aed, aee, aef, aeg int32
	var aeh, Bn, Bo, Bp, Bq, lR, aei, aej, aek, Br, ael, Bs, aem, aen, aeo, aep int32
	var aeq, aer, Bt, Bu, lS, aes, fu, Bv, fv, aet, aeu, Bw, aev, Bx, aew, cx int32
	var By, aex, fw, Bz, BA, lT, BB, fx, aey, aez, BC, BD, BE, BF, lU, BG int32
	var lV, lW, BH, fy, aeA, fz, lX, aeB, aeC, aeD, aeE, aeF, lY, aeG, lZ, aeH int32
	var aeI, aeJ, BI, aeK, F, aeL, aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV int32
	var BJ, aeW, aeX, BK, aeY, aeZ, BL, l3, ae0, ae1, l4, ae2, ae3, ae4, BM, l5 int32
	var ae5, ae6, ae7, BN, ae8, ae9, afa, afb, l6, BO, BP, afc, afd, afe, l7, l8 int32
	var BQ, fA, BR, aff, fB, l9, afg, BS, afh, afi, ma, BT, afj, afk, mb, BU int32
	var mc, cy, md, BV, BW, fC, BX, afl, fD, me, afm, BY, afn, afo, afp, mf int32
	var BZ, afq, mg, afr, afs, B0, aft, afu, afv, afw, afx, B1, afy, afz, afA, bj int32
	var afB, U, aI, B2, mh, B3, mi, B4, mj, B5, afC, afD, afE, B6, B7, B8 int32
	var bk, fE, afF, afG, afH, afI, afJ, afK, afL, afM, afN, afO, afP, afQ, B9, afR int32
	var afS, afT, afU, afV, afW, afX, afY, ap, afZ, fF, fG, bl, af0, cz, fH, af1 int32
	var mk, fI, af2, Ca, ml, af3, af4, af5, cA, cB, af6, cC, af7, Cb, Q, Cc int32
	var af8, af9, Cd, Ce, aga, mm, Cf, Cg, agb, Ch, mn, Ci, Cj, Ck, aJ, agc int32
	var fJ, Cl, Cm, agd, Cn, age, Co, agf, Cp, Cq, fK, agg, Cr, Cs, agh, mo int32
	var Ct, Cu, Cv, Cw, Cx, bm, bn, Cy, mp, mq, Cz, mr, CA, CB, CC, CD int32
	var ms, CE, mt, CF, CG, mu, CH, mv, CI, CJ, CK, aq, ar, CL, agi, CM int32
	var bo, fL, agj, mw, agk, agl, agm, agn, ago, agp, agq, agr, ags, bp, fM, agt int32
	var mx, agu, agv, agw, agx, agy, agz, agA, agB, agC, bq, fN, agD, my, agE, agF int32
	var agG, agH, agI, agJ, agK, agL, agM, agN, agO, agP, mz, mA, CN, CO, CP, agQ int32
	var fO, agR, CQ, CR, agS, mB, agT, agU, agV, aK, agW, fP, mC, fQ, agX, cD int32
	var cE, agY, fR, cF, CS, cG, CT, agZ, ag0, ag1, ag2, ag3, ag4, ag5, ag6, ag7 int32
	var cH, fS, ag8, ag9, mD, fT, mE, CU, mF, CV, aha, ahb, ahc, CW, CX, CY int32
	var br, fU, ahd, ahe, ahf, ahg, ahh, ahi, ahj, ahk, ahl, ahm, ahn, aho, CZ, ahp int32
	var C0, C1, mG, fV, C2, ahq, ahr, C3, C4, mH, C5, mI, fW, ahs, aht, ahu int32
	var fX, mJ, ahv, ahw, aL, ahx, fY, mK, fZ, ahy, cI, cJ, ahz, cK, f0, mL int32
	var C6, ahA, ahB, ahC, ahD, cL, f1, ahE, mM, ahF, ahG, C7, mN, ahH, ahI, C8 int32
	var ahJ, ahK, aM, C9, Da, mO, ahL, aj, Db, Dc, Dd, aN, ahM, f2, ahN, ahO int32
	var ahP, ahQ, ahR, ahS, ahT, ahU, ahV, ahW, ahX, De, ahY, ahZ, ah0, Df, ah1, ah2 int32
	var ah3, Dg, Dh, Di, Dj, mP, ah4, Dk, Dl, Dm, mQ, ah5, Dn, Do, Dp, Dq int32
	var cM, ah6, ah7, ah8, ah9, aia, aO, aib, mR, Dr, mS, f3, aic, cN, cO, aid int32
	var f4, cP, Ds, f5, Dt, aie, aif, aig, cQ, f6, aih, Du, aii, aij, aik, mT int32
	var ail, aim, Dv, ain, aio, aip, Dw, aP, aiq, air, cR, ais, Dx, ait, Dy, Dz int32
	var DA, aiu, DB, DC, DD, DE, DF, aiv, aiw, aix, aiy, aiz, cS, DG, aiA, aiB int32
	var DH, aiC, cT, DI, aiD, DJ, aiE, DK, DL, aiF, cU, aiG, mU, aiH, aiI, bs int32
	var aiJ, as, DM, aiK, aiL, aiM, aiN, aiO, DN, cV, aiP, mV, aiQ, f7, aiR, aiS int32
	var DO, DP, mW, DQ, mX, DR, DS, f8, DT, aiT, aiU, DU, DV, DW, af, aiV int32
	var aiW, aiX, aiY, aiZ, ai0, ai1, ai2, DX, mY, ai3, DY, ai4, ai5, ai6, DZ, ai7 int32
	var ai8, D0, bt, ai9, cW, aja, D1, ajb, D2, D3, D4, ajc, D5, D6, D7, D8 int32
	var ajd, D9, aje, ajf, ajg, Y, Ea, mZ, m0, ajh, m1, aji, Eb, ajj, ajk, ajl int32
	var ajm, ajn, cX, ajo, m2, ajp, f9, ajq, ajr, ajs, Ec, Ed, Ee, ajt, Ef, Eg int32
	var cY, aju, ajv, Eh, m3, Ei, m4, ajw, ajx, cZ, Ej, ajy, Ek, ga, ajz, u int32
	var at, ajA, gb, gc, bu, ajB, gd, c0, ajC, m5, ge, ajD, El, gf, ajE, ajF int32
	var c1, c2, ajG, ajH, p, c3, ajI, Em, R, En, ajJ, ajK, Eo, Ep, ajL, m6 int32
	var Eq, Er, ajM, Es, m7, Et, Eu, Ev, aQ, ajN, gg, Ew, Ex, ajO, Ey, ajP int32
	var Ez, ajQ, EA, EB, gh, ajR, EC, ED, ajS, EE, EF, EG, EH, EI, EJ, bv int32
	var bw, EK, m8, m9, EL, na, EM, EN, EO, EP, nb, EQ, nc, ER, ES, nd int32
	var ET, ne, EU, EV, EW, D, V, EX, G, ajT, ajU, ajV, c4, EY, nf, EZ int32
	var gi, E0, E1, E2, E3, ng, E4, E5, E6, ajW, E7, E8, E9, Fa, Fb, nh int32
	var ni, nj, Fc, ajX, Fd, Fe, Ff, nk, nl, Fg, ajY, ajZ, Fh, Fi, aj0, aj1 int32
	var gj, aj2, Z, Fj, aj3, Fk, gk, Fl, aj4, nm, Fm, aj5, Fn, Fo, Fp, aj6 int32
	var nn, Fq, aj7, Fr, Fs, aj8, aj9, aka, akb, akc, Ft, H, akd, ake, akf, c5 int32
	var Fu, no, Fv, gl, Fw, Fx, Fy, Fz, np, FA, FB, FC, akg, FD, FE, FF int32
	var FG, FH, nq, nr, ns, FI, akh, FJ, FK, FL, nt, nu, FM, aki, akj, FN int32
	var FO, akk, akl, gm, akm, aa, FP, akn, FQ, gn, FR, ako, nv, FS, akp, FT int32
	var FU, FV, akq, nw, FW, akr, FX, FY, aks, akt, aku, akv, akw, c6, gp, FZ int32
	var nx, akx, aky, akz, akA, akB, akC, akD, akE, akF, F0, I, akG, akH, akI, c7 int32
	var F1, ny, F2, gq, F3, F4, F5, F6, nz, F7, F8, F9, akJ, Ga, Gb, Gc int32
	var Gd, Ge, nA, nB, nC, Gf, akK, Gg, Gh, Gi, nD, nE, Gj, akL, akM, Gk int32
	var Gl, akN, akO, gr, akP, J, akQ, akR, akS, c8, Gm, nF, Gn, gs, Go, Gp int32
	var Gq, Gr, nG, Gs, Gt, Gu, akT, Gv, Gw, Gx, Gy, Gz, nH, nI, nJ, GA int32
	var akU, GB, GC, GD, nK, nL, GE, akV, akW, GF, GG, akX, akY, gt, akZ, ak0 int32
	var bx, c9, gu, ak1, nM, ak2, ak3, ak4, ak5, ak6, ak7, ak8, ak9, ala, alb, nN int32
	var alc, da, ald, ale, K, alf, alg, alh, db, GH, nO, GI, gv, GJ, GK, GL int32
	var GM, nP, GN, GO, GP, ali, GQ, GR, GS, GT, GU, nQ, nR, nS, GV, alj int32
	var GW, GX, GY, nT, nU, GZ, alk, all, G2, G3, alm, aln, gw, alo, alp, by int32
	var dc, gx, alq, nV, alr, als, alt, alu, alv, alw, alx, aly, alz, alA, nW, alB int32
	var dd, alC, alD, de, gy, G4, nX, alE, alF, alG, alH, alI, alJ, alK, alL, alM int32
	var G5, L, alN, alO, alP, df, G6, nY, G7, gz, G8, G9, Ha, Hb, nZ, Hc int32
	var Hd, He, alQ, Hf, Hg, Hh, Hi, Hj, n0, n1, n2, Hk, alR, Hl, Hm, Hn int32
	var n3, n4, Ho, alS, alT, Hp, Hq, alU, alV, gA, alW, alX, alY, alZ, n5, n6 int32
	var Hr, Hs, Ht, al0, gB, al1, Hu, Hv, al2, n7, al3, al4, al5, gC, Hw, Hx int32
	var al6, al7 int32
	var al8, al9, Hy, n8, gD, ama, n9, Hz, gE, HA, HB, oa, amb, amc, amd, ame int64
	var amf, amg, ob, HC, gF, amh, HD, ami, HE, HF, amj, HG, HH, amk, HI, HJ int64
	var aml, HK, HL, amm, HM, HN, amn, HO, HP, amo, HQ, HR, amp, HS, HT, amq int64
	var au, HU, HV, amr, HW, HX, ams, amt, HY, amu, amv, HZ, amw, H0, H1, amx int64
	var amy, H2, amz, H3, H4, amA, amB, H5, amC, H6, amD, oc, amE, H7, amF, H8 int64
	var amG, H9, amH, Ia, Ib, amI, Ic, Id, amJ, Ie, If, amK, Ig, Ih, amL, Ii int64
	var Ij, amM, amN, Ik, amO, Il, Im, amP, gG, In, Io, amQ, Ip, Iq, od, amR int64
	var Ir, oe, gH, Is, amS, of, bz, og, bA, oh, amT, It, amU, amV, Iu, amW int64
	var amX, amY, amZ, Iv, am0, Iw, Ix, am1, am2, Iy, am3, am4, Iz, am5, am6, IA int64
	var am7, am8, am9, IB, oi, gI, ana, oj, IC, gJ, ID, IE, ok, anb, anc, IF int64
	var and, IG, ane, anf, IH, gK, II, IJ, IK, ang, anh, ani, anj, ol, IL, gL int64
	var ank, IM, anl, anm, IN, ann, ano, IO, IP, IQ, anp, anq, anr, ans, om, ant int64
	var anu, anv, anw, IR, on, gM, anx, oo, IS, gN, IT, IU, op, anz, anA, anB int64
	var anC, anD, anE, oq, IV, gO, anF, anG, IW, or, gP, anH, os, IX, gQ, IY int64
	var IZ, ot, anI, anJ, I0, anK, I1, anL, anM, I2, gR, I3, I4, I5, anN, anO int64
	var anP, anQ, ou, I6, gS, anR, I7, anS, anT, I8, I9, Ja, gT, gU, Jb, Jc int64
	var ov, bB, ow, ox, bC, oy, Jd, Je, anU, oz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Jn, JF, JJ, JZ, J4, J8, Kb, Ke, Lg, Lo, Lt, LJ, LT, Mi, Mq, Mv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MB, MO, M1, M9, Nt, NC, NF, NW, N2, N6, OM, OS, OY, O2, Py, P8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qn, Qv, Qz, RJ, RN, Sr, Sz, SD, S4, T2, Ua, Ue, Us, UA, UE, UV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = U3, Vi, VE, VN, VS, VT, VX, VY, WW, W6, Xj, Xr, XE, XY, Yp, YL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = YT, Y6, Zo, Zw, ZA, ZO, Z6, aau, aaA, aaD, aaG, aaJ, aaM, aaR, aaX, aa0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aa3, aa6, aa9, abc, abi, abl, abo, abr, abu, abx, abA, abD, abG, abJ, abM, abP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abS, abV, abY, ab1, ab4, ab7, acu, acC, acD, acH, acP, acS, acV, acY, ac1, ac4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ac7, ada, add, adg, adj, adm, adJ, adQ, adX, ad0, ad5, ad8, aeb, aee, aeh, aem
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aeq, aex, aeH, aeU, ae7, aft, afu, afw, afE, afH, afK, afN, afQ, afU, afY, af5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agV, ag4, ag7, ahc, ahf, ahi, ahl, aho, ahp, ahD, ahJ, ahP, ahT, ahX, ah0, ah3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aig, ais, aiK, aiO, ai5, aja, aji, ajj, ajn, ajt, aj2, akm, akP, akZ, alo, alW
	_, _ = al5, al7
	Jf = m.G0
	gW = Jf - 80
	m.G0 = gW
	s = l0 + 144
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if gX == 0 {
		goto aE
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	Jh = int32(*(*uint8)(unsafe.Add(a, uint32(Jg+gX-1))))
	if Jh != 0 {
		goto aE
	}
	oA = gX
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	Jj = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	Jk = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	oB = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Jk+oA-oB))))
	*(*uint8)(unsafe.Add(a, uint32(Ji+Jj))) = uint8(av)
	Jl = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = Jl + oB
	Jm = m.G0
	bD = Jm - 16
	m.G0 = bD
	m.StepsLeft = b - 1
	Jn = Fn914(m, 25349928, bD)
	a = m.M
	b = m.StepsLeft
	if uint32(av) < 127 {
		goto d5
	}
	m.StepsLeft = b - 1
	Fn10874(m, av, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Ju = m.G0
	bE = Ju - 16
	m.G0 = bE
	switch int32(-62) {
	case 0:
		goto d6
	case 1:
		aR = 128
		goto aF
	default:
	}
	oL = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if oL != 0 {
		goto d7
	}
	oM = 127
d8:
	Jx = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	bF = Jx
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(bF) {
		goto ea
	}
	oN = bF << 4
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+uint32(_consts[1]))))
	if Jy == oM {
		aR = bF
		goto aF
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+uint32(_consts[2]))))
	if oO != 127 {
		bF = oO
		goto d9
	}
	m.StepsLeft = b - 1
	Jz = Fn3719(m, 4)
	a = m.M
	b = m.StepsLeft
	oP = 66
	oQ = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if oQ == 0 {
		gY = oP
		goto bj
	}
	JA = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(JA+oQ-1))))
	if base.B2i32(bG == 0)|base.B2i32(bG == 127) != 0 {
		gY = oP
		goto bj
	}
	if 127 <= uint32(bG) {
		goto eb
	}
	JB = int32(*(*uint8)(unsafe.Add(a, uint32(bG<<4)+uint32(_consts[3]))))
	gY = JB
bj:
	m.StepsLeft = b - 1
	JC = Fn3719(m, gY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = JC
	*(*int32)(unsafe.Add(a, uint32(bE))) = Jz
	m.StepsLeft = b - 1
	JD = Fn10873(m, 8451942, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = JD
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Jq = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	Jr = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	Js = 128
	*(*uint8)(unsafe.Add(a, uint32(Jq+Jr))) = uint8(Js)
	Jt = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = Jt + 1
	goto aE
ed:
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if oK != 0 {
		oA = oK
		goto d4
	}
	goto ec
ee:
	oJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, oJ, oJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	oI = 0
	m.StepsLeft = b - 1
	Fn10874(m, oI, oI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	al8 = int64(*(*int32)(unsafe.Add(a, uint32(bD)+8)))
	al9 = *(*int64)(unsafe.Add(a, uint32(bD)))
	Hy = al8 + al9*1000000000
	oC = s - -64 + av<<3
	n8 = *(*int64)(unsafe.Add(a, uint32(oC)))
	if uint64(Hy) < uint64(n8) {
		goto eg
	}
	gD = Hy
eh:
	if av != 0 {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(s)+1088)) = gD
	oE = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if oE == 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = oE - 1
	ama = *(*int64)(unsafe.Add(a, uint32(s)+64))
	n9 = ama
ej:
	Hz = 9223372036854775807
	gE = gD - n9
	if uint64(Hz) <= uint64(gE) {
		goto ek
	}
	HA = gE
el:
	if 0 < gE {
		goto em
	}
	HB = gE
en:
	if uint64(n9) < uint64(gD) {
		goto eo
	}
	oa = HB
ep:
	oF = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if oF != 0 {
		goto eq
	}
er:
	*(*int64)(unsafe.Add(a, uint32(oC))) = 0
	oH = s + av<<3
	amc = *(*int64)(unsafe.Add(a, uint32(oH)+1104))
	*(*int64)(unsafe.Add(a, uint32(oH)+1104)) = amc + oa
	m.G0 = bD + 16
	goto ed
eg:
	Jo = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2308)) = uint8(Jo)
	gD = n8
	goto eh
ei:
	oD = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if oD == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = oD - 1
	n9 = n8
	goto ej
ek:
	HA = Hz
	goto el
em:
	HB = int64(-9223372036854775807 - 1)
	goto en
eo:
	oa = HA
	goto ep
eq:
	Jp = *(*int32)(unsafe.Add(a, uint32(s)+48))
	oG = Jp + oF*2176 + av<<3 - 2072
	amb = *(*int64)(unsafe.Add(a, uint32(oG)))
	*(*int64)(unsafe.Add(a, uint32(oG))) = amb + oa
	goto er
es:
	JE = m.G0
	ak = JE - 16
	m.G0 = ak
	oR = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if oR == 0 {
		goto et
	}
	JH = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(JH+oR-1))))
	m.StepsLeft = b - 1
	JJ = Fn914(m, 25349928, ak)
	a = m.M
	b = m.StepsLeft
	amf = int64(*(*int32)(unsafe.Add(a, uint32(ak)+8)))
	amg = *(*int64)(unsafe.Add(a, uint32(ak)))
	ob = amf + amg*1000000000
	oS = 127
	bH = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	if JI == oS {
		goto eu
	}
	if bH == 0 {
		oT = oS
		goto bk
	}
	JK = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(JK+bH-1))))
	if 127 <= uint32(gZ) {
		oT = gZ
		goto bk
	}
	HC = *(*int64)(unsafe.Add(a, uint32(s - -64 + gZ<<3)))
	if uint64(HC) <= uint64(ob) {
		goto ev
	}
	JL = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2308)) = uint8(JL)
	dg = bH
	gF = HC
aG:
	JM = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	*(*uint8)(unsafe.Add(a, uint32(JM+dg))) = uint8(aR)
	JN = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	*(*int32)(unsafe.Add(a, uint32(s)+2244)) = JN + 1
	if 127 <= uint32(aR) {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(s+aR<<3)+64)) = gF
	m.G0 = ak + 16
	JO = *(*int32)(unsafe.Add(a, uint32(l0)))
	g0 = *(*int32)(unsafe.Add(a, uint32(JO)+68))
	oU = *(*int32)(unsafe.Add(a, uint32(g0)+132))
	if oU != 0 {
		goto ex
	}
	o = l0
	f = l1
	kZ = l2
	g = gW
	C = g0
	j = s
ey:
	yU = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if yU != 0 {
		goto ez
	}
eA:
	y5 = *(*int32)(unsafe.Add(a, uint32(C)+64))
	if y5 != 0 {
		goto eB
	}
eC:
	zg = *(*int32)(unsafe.Add(a, uint32(C)+68))
	if zg != 0 {
		goto eD
	}
eE:
	zr = *(*int32)(unsafe.Add(a, uint32(C)))
	if zr != 0 {
		goto eF
	}
eG:
	zt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if zt != 0 {
		goto eH
	}
eI:
	zv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if zv != 0 {
		goto eJ
	}
eK:
	zx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if zx != 0 {
		goto eL
	}
eM:
	zz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if zz != 0 {
		goto eN
	}
eO:
	zB = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if zB != 0 {
		goto eP
	}
eQ:
	zD = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if zD != 0 {
		goto eR
	}
eS:
	zF = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if zF != 0 {
		goto eT
	}
eU:
	zH = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if zH != 0 {
		goto eV
	}
eW:
	zJ = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if zJ != 0 {
		goto eX
	}
eY:
	zL = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if zL != 0 {
		goto eZ
	}
e0:
	zN = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if zN != 0 {
		goto e1
	}
e2:
	zP = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if zP != 0 {
		goto e3
	}
e4:
	zU = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if zU != 0 {
		goto e5
	}
e6:
	zW = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if zW != 0 {
		goto e7
	}
e8:
	zZ = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)+3136))
	ack = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3128)))
	if aG != 0 {
		goto e9
	}
	e8 = zZ
fa:
	ln = aG + e8<<2
	e9 = ln + e8<<3
	if aG == 0 {
		fa = zZ
		ck = ln
		goto aH
	}
	acl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1 < uint32(acl) {
		goto fb
	}
	ci = e8<<2 + aG + 8
	cj = aG + 4
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e9) <= uint32(ci) {
		fa = cj
		ck = ci
		goto aH
	}
	acm = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uint32(acm) < 2 {
		ci = ci + 8
		cj = cj + 4
		goto fc
	}
	fa = cj
	ck = ci
aH:
	if e9 != ck {
		goto fd
	}
fe:
	z2 = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if z2 != 0 {
		goto ff
	}
	z3 = 127
fg:
	bc = z3 & 255
	act = m.G0
	cm = act - 16
	m.G0 = cm
	m.StepsLeft = b - 1
	acu = Fn914(m, 25349928, cm)
	a = m.M
	b = m.StepsLeft
	if uint32(bc) < 127 {
		goto fh
	}
	m.StepsLeft = b - 1
	Fn10874(m, bc, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	m.StepsLeft = b - 1
	Fn10874(m, bF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = bE + 16
	goto es
d6:
	aR = 127
	goto aF
d7:
	Jv = *(*int32)(unsafe.Add(a, uint32(s)+2240))
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(Jv+oL-1))))
	oM = Jw
	goto d8
eb:
	m.StepsLeft = b - 1
	Fn10874(m, bG, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	m.StepsLeft = b - 1
	Fn10874(m, aR, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	Fn10874(m, oT, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	m.StepsLeft = b - 1
	JF = Fn914(m, 25349928, ak)
	a = m.M
	b = m.StepsLeft
	amd = int64(*(*int32)(unsafe.Add(a, uint32(ak)+8)))
	ame = *(*int64)(unsafe.Add(a, uint32(ak)))
	JG = *(*int32)(unsafe.Add(a, uint32(s)+2244))
	dg = JG
	gF = amd + ame*1000000000
	goto aG
eu:
	dg = bH
	gF = ob
	goto aG
ev:
	dg = bH
	gF = ob
	goto aG
ex:
	JP = l0
	e = l1
	JQ = l2
	v = oU
	JR = gW
	JS = g0
	JT = s
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+34)))
	if JU == 0 {
		goto fj
	}
	hi = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if hi == 0 {
		goto bl
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	if Lk == 0 {
		goto bl
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = Ll
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(e)))
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+12))
	m.StepsLeft = b - 1
	Lo = m.T0[Ln].(func(*base.Module, int32, int32, int32) int32)(m, e, hj+12, 8511174)
	a = m.M
	b = m.StepsLeft
	pX = hj + 16
	pY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Lp = *(*int32)(unsafe.Add(a, uint32(pY)))
	Lq = *(*int32)(unsafe.Add(a, uint32(pY)+4))
	if uint32(pX) < uint32(Lp+Lq<<4) {
		hj = pX
		goto fk
	}
bl:
	Lr = *(*int32)(unsafe.Add(a, uint32(e)))
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)+12))
	m.StepsLeft = b - 1
	Lt = m.T0[Ls].(func(*base.Module, int32, int32, int32) int32)(m, e, v+24, 8538455)
	a = m.M
	b = m.StepsLeft
	Lu = m.G0
	d = Lu - 272
	m.G0 = d
	c = d + 12
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hk
	pZ = d + 16
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if Lv&1 == hk {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Ly = Fn7120(m, pZ, v, 0)
	a = m.M
	b = m.StepsLeft
	Lz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Lz - 1 {
	case 0:
		goto aI
	case 1:
		goto fm
	default:
	}
v:
	l = d + 16
	hm = d + 160
	p8 = d + 152
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch LK {
	case 0:
		goto aJ
	case 1:
		goto fn
	case 2:
		goto fo
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	o = JP
	f = e
	kZ = JQ
	g = JR
	C = JS
	j = JT
	goto ey
ac:
	yT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if yT != 0 {
		v = yT
		goto fi
	}
	goto fp
fj:
	oV = v + 20
	g1 = *(*int32)(unsafe.Add(a, uint32(oV)))
	if g1 == 0 {
		goto bm
	}
	JV = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	if JV == 0 {
		goto bm
	}
	JW = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = JW
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JX = *(*int32)(unsafe.Add(a, uint32(e)))
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+12))
	m.StepsLeft = b - 1
	JZ = m.T0[JY].(func(*base.Module, int32, int32, int32) int32)(m, e, g2+12, 8511174)
	a = m.M
	b = m.StepsLeft
	oW = g2 + 16
	oX = *(*int32)(unsafe.Add(a, uint32(oV)))
	J0 = *(*int32)(unsafe.Add(a, uint32(oX)))
	J1 = *(*int32)(unsafe.Add(a, uint32(oX)+4))
	if uint32(oW) < uint32(J0+J1<<4) {
		g2 = oW
		goto fq
	}
bm:
	J2 = *(*int32)(unsafe.Add(a, uint32(e)))
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+12))
	m.StepsLeft = b - 1
	J4 = m.T0[J3].(func(*base.Module, int32, int32, int32) int32)(m, e, v+24, 8538455)
	a = m.M
	b = m.StepsLeft
	oY = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if oY == 0 {
		goto ac
	}
	g3 = oY
	g4 = v
	g5 = v + 40
	w = g3
	oZ = g4
	o0 = g5
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(oZ)+36))
	J5 = *(*int32)(unsafe.Add(a, uint32(o0)))
	k = m.G0
	h = k + -64
	m.G0 = h
	J6 = *(*int32)(unsafe.Add(a, uint32(e)))
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)+12))
	m.StepsLeft = b - 1
	J8 = m.T0[J7].(func(*base.Module, int32, int32, int32) int32)(m, e, w+12, 8476388)
	a = m.M
	b = m.StepsLeft
	o1 = 8
	dh = w + o1
	J9 = *(*int32)(unsafe.Add(a, uint32(e)))
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)+16))
	m.StepsLeft = b - 1
	Kb = m.T0[Ka].(func(*base.Module, int32, int32, int32) int32)(m, e, dh, 8409645)
	a = m.M
	b = m.StepsLeft
	o2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if o2&o1 != 0 {
		goto fs
	}
	o3 = o2
ft:
	if o3&16 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8482046
	amh = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = amh
	Kg = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(Kg)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if Kh == 0 {
		goto aK
	}
	HD = *(*int64)(unsafe.Add(a, uint32(h)+24))
	ami = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HD == ami {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = HD
aK:
	o4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+40)))
	if Ki&4 != 0 {
		goto fu
	}
	g7 = o4
fv:
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Ku&2 != 0 {
		goto fw
	}
	aS = g7
fx:
	bI = w - -64
	KK = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(KL)+12))
	pp = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	if g9 == pp {
		goto bn
	}
	KM = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	pq = *(*int32)(unsafe.Add(a, uint32(KM)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+20))
	KN = *(*int32)(unsafe.Add(a, uint32(g9)))
	if uint32(KN) <= uint32(pr) {
		goto bn
	}
	ps = g9 + 8
	if ps != 0 {
		goto fy
	}
	ha = 4
fz:
	if ha != 0 {
		goto fA
	}
	pt = 4
fB:
	KO = *(*int32)(unsafe.Add(a, uint32(pr<<2+pt)))
	pu = KO & -8
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(pu)+4)))
	pw = 0
	if base.B2i32(14 < uint32(pv))|base.B2i32(int32(1)<<(uint(pv)%32)&18433 == pw) == pw {
		goto fC
	}
	al = pp
fD:
	KR = *(*int32)(unsafe.Add(a, uint32(pq)+12))
	if KR == al {
		N = al
		goto k
	}
	m.StepsLeft = b - 1
	dj = Fn6875(m, aS, J5)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		N = al
		goto k
	}
	KS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dj)))))
	if KS&1 != 0 {
		goto fE
	}
	py = dj
fF:
	dk = py
fG:
	gV++
	if gV&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+4)))
	if hb == 9 {
		goto fH
	}
	if uint32((hb-2)&255) < 6 {
		goto bo
	}
	switch hb - 1 {
	case 0, 7:
		goto bo
	default:
		N = al
	}
k:
	if ab == N {
		goto fI
	}
	pz = (g6 - bI) >> 3
	if uint32(ab) < uint32(pz) {
		goto fJ
	}
fK:
	if uint32(ab) <= uint32(N) {
		goto bp
	}
	hd = (ab - N) & 7
	if hd != 0 {
		goto fL
	}
	hf = ab
fM:
	if 4294967288 < uint32(N-ab) {
		goto bp
	}
	ac = w + hf<<3
	pJ = hf
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = -523986010112
	*(*int64)(unsafe.Add(a, uint32(ac))) = au
	*(*int64)(unsafe.Add(a, uint32(ac+48))) = au
	*(*int64)(unsafe.Add(a, uint32(ac+56))) = au
	*(*int64)(unsafe.Add(a, uint32(ac+40))) = au
	*(*int64)(unsafe.Add(a, uint32(ac+32))) = au
	*(*int64)(unsafe.Add(a, uint32(ac+24))) = au
	*(*int64)(unsafe.Add(a, uint32(ac+16))) = au
	pK = 8
	*(*int64)(unsafe.Add(a, uint32(ac+pK))) = au
	pL = pJ - pK
	if uint32(N) < uint32(pL) {
		ac = ac + -64
		pJ = pL
		goto fN
	}
bp:
	if N == 0 {
		goto bq
	}
	pM = N
fO:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pN
	dn = bI
	pO = pN
	pP = pM
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HU = *(*int64)(unsafe.Add(a, uint32(dn)))
	if 18446743571198377984 <= uint64(HU) {
		goto fQ
	}
	pQ = pO
fR:
	pR = 1
	pS = pQ + pR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pS
	pT = pP - pR
	if pT != 0 {
		dn = dn + 8
		pO = pS
		pP = pT
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
bq:
	K5 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)))
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)))
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(K8)+656))
	if hg == 0 {
		goto br
	}
	pU = 0
	aw = *(*int32)(unsafe.Add(a, uint32(hg)+104))
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+96)))
	if aw != 0 {
		goto fS
	}
	do = pU
fT:
	hh = aw + do<<2
	dp = hh + do*24
	if aw == 0 {
		dq = pU
		bL = hh
		goto aL
	}
	La = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1 < uint32(La) {
		goto fU
	}
	bJ = aw + 4
	bK = do<<2 + aw + 24
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dp) <= uint32(bK) {
		dq = bJ
		bL = bK
		goto aL
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(Lb) < 2 {
		bJ = bJ + 4
		bK = bK + 24
		goto fV
	}
	dq = bJ
	bL = bK
aL:
	if bL == dp {
		goto br
	}
	pV = dq
	dr = bL
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if w == Lc {
		goto fX
	}
fY:
	bM = dr + 24
	ds = pV + 4
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dp) <= uint32(bM) {
		goto f0
	}
	Li = *(*int32)(unsafe.Add(a, uint32(ds)))
	if uint32(Li) < 2 {
		bM = bM + 24
		ds = ds + 4
		goto fZ
	}
f0:
	if bM != dp {
		pV = ds
		dr = bM
		goto fW
	}
br:
	m.G0 = h - -64
	Lj = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if w == Lj {
		goto ac
	}
	pW = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if pW != 0 {
		g3 = pW
		g4 = w
		g5 = w + 32
		w = g3
		oZ = g4
		o0 = g5
		goto fr
	}
	goto ac
fs:
	Kc = *(*int32)(unsafe.Add(a, uint32(e)))
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)+12))
	m.StepsLeft = b - 1
	Ke = m.T0[Kd].(func(*base.Module, int32, int32, int32) int32)(m, e, w+24, 8432773)
	a = m.M
	b = m.StepsLeft
	Kf = *(*int32)(unsafe.Add(a, uint32(w)))
	o3 = Kf
	goto ft
fu:
	o5 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	o6 = o5 - 16
	HE = *(*int64)(unsafe.Add(a, uint32(o6)))
	if 18446743571198377984 <= uint64(HE) {
		goto f1
	}
	o7 = 1
f2:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o7
	o8 = o5 - 8
	HG = *(*int64)(unsafe.Add(a, uint32(o8)))
	if uint64(HG) < 18446743571198377984 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8443108
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HG
	Km = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(Km)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if Kn == 0 {
		goto aM
	}
	HH = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amk = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HH == amk {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(o8))) = HH
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	o9 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	Ko = *(*int32)(unsafe.Add(a, uint32(o9-16)))
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(Ko+18))))
	Kp = *(*int32)(unsafe.Add(a, uint32(w)))
	pb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pc
	if uint32(pa) < uint32(pb) {
		goto f3
	}
	pd = pa
f4:
	pe = Kp&1 + pd
	if pe != 0 {
		goto f5
	}
f6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	Kt = *(*int32)(unsafe.Add(a, uint32(dh)))
	g7 = Kt
	goto fv
f1:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8443108
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HE
	Kj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(Kj)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if Kk == 0 {
		goto bs
	}
	HF = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amj = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HF == amj {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(o6))) = HF
bs:
	Kl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o7 = Kl + 1
	goto f2
f3:
	pd = pb
	goto f4
f5:
	di = o9
	pf = pc
	pg = pe
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HI = *(*int64)(unsafe.Add(a, uint32(di)))
	if 18446743571198377984 <= uint64(HI) {
		goto f8
	}
	ph = pf
f9:
	pi = 1
	pj = ph + pi
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pj
	pk = pg - pi
	if pk != 0 {
		di = di + 8
		pf = pj
		pg = pk
		goto f7
	}
	goto f6
f8:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8403329
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HI
	Kq = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(Kq)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if Kr == 0 {
		goto bt
	}
	HJ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aml = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HJ == aml {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(di))) = HJ
bt:
	Ks = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ph = Ks
	goto f9
fw:
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+40)))
	if Kv&4 != 0 {
		goto ga
	}
	ag = w - 32
gb:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	HK = *(*int64)(unsafe.Add(a, uint32(ag)))
	if 18446743571198377984 <= uint64(HK) {
		goto gc
	}
	g8 = 1
gd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g8
	HM = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if 18446743571198377984 <= uint64(HM) {
		goto ge
	}
	pm = g8
gf:
	pn = pm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pn
	HO = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	if 18446743571198377984 <= uint64(HO) {
		goto gg
	}
	po = pn
gh:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = po + 1
	HQ = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	if uint64(HQ) < 18446743571198377984 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8443534
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HQ
	KH = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(KH)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	KI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if KI == 0 {
		goto aN
	}
	HR = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amp = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HR == amp {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = HR
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	KJ = *(*int32)(unsafe.Add(a, uint32(dh)))
	aS = KJ
	goto fx
ga:
	pl = *(*int32)(unsafe.Add(a, uint32(w)+44))
	Kw = *(*int32)(unsafe.Add(a, uint32(pl-16)))
	Kx = int32(*(*uint16)(unsafe.Add(a, uint32(Kw+18))))
	ag = pl + Kx<<3
	goto gb
gc:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8443534
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HK
	Ky = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(Ky)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if Kz == 0 {
		goto bu
	}
	HL = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amm = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HL == amm {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = HL
bu:
	KA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g8 = KA + 1
	goto gd
ge:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8443534
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HM
	KB = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(KB)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if KC == 0 {
		goto bv
	}
	HN = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amn = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HN == amn {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = HN
bv:
	KD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pm = KD
	goto gf
gg:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8443534
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HO
	KE = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(KE)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if KF == 0 {
		goto bw
	}
	HP = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amo = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HP == amo {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = HP
bw:
	KG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	po = KG
	goto gh
bn:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	ha = ps
	goto fz
fA:
	pt = ha
	goto fB
fC:
	KP = *(*int32)(unsafe.Add(a, uint32(pu)))
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+4))
	al = KQ
	goto fD
fE:
	KT = 0
	KU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dj)))))
	px = KU & -8
	if px == KT {
		N = al
		goto k
	}
	py = px
	goto fF
fH:
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if dl == 0 {
		N = al
		goto k
	}
	KV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dl)))))
	if KV&1 != 0 {
		goto gi
	}
	hc = dl
gj:
	if hc != 0 {
		dk = hc
		goto fG
	}
	N = al
	goto k
gi:
	KW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dl)))))
	hc = KW & -8
	goto gj
bo:
	KX = *(*int32)(unsafe.Add(a, uint32(dk)))
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+4))
	N = KY
	goto k
fI:
	if bI == g6 {
		goto bq
	}
	pM = (g6 - bI) >> 3
	goto fO
fJ:
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pA
	dm = bI + ab<<3
	pB = pz - ab
	pC = pA
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HS = *(*int64)(unsafe.Add(a, uint32(dm)))
	if 18446743571198377984 <= uint64(HS) {
		goto gl
	}
	pD = pC
gm:
	pE = 1
	pF = pD + pE
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = pF
	pG = pB - pE
	if pG != 0 {
		dm = dm + 8
		pB = pG
		pC = pF
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	goto fK
gl:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8485378
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HS
	KZ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(KZ)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if K0 == 0 {
		goto bx
	}
	HT = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amq = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HT == amq {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(dm))) = HT
bx:
	K1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pD = K1
	goto gm
fL:
	he = ab<<3 + w + 56
	pH = hd
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(he))) = -523986010112
	pI = pH - 1
	if pI != 0 {
		he = he - 8
		pH = pI
		goto gn
	}
	hf = ab - hd
	goto fM
fQ:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8485378
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = HU
	K2 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(K2)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + -4
	m.StepsLeft = b - 1
	Fn3522(m, k+-40, k+-16, k+-52)
	a = m.M
	b = m.StepsLeft
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if K3 == 0 {
		goto by
	}
	HV = *(*int64)(unsafe.Add(a, uint32(h)+24))
	amr = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if HV == amr {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(dn))) = HV
by:
	K4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pQ = K4
	goto fR
fS:
	do = int32(1) << (uint(32-K9) % 32)
	goto fT
fU:
	dq = aw
	bL = hh
	goto aL
fX:
	Ld = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(Ld)
	Le = *(*int32)(unsafe.Add(a, uint32(e)))
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+12))
	m.StepsLeft = b - 1
	Lg = m.T0[Lf].(func(*base.Module, int32, int32, int32) int32)(m, e, dr+16, 8402873)
	a = m.M
	b = m.StepsLeft
	Lh = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(Lh)
	goto fY
aI:
	LF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if LF != 8 {
		goto v
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(c)))
	LG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(LG)))
	LH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if LH == 1 {
		goto gp
	}
	p7 = p5
gq:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	LJ = Fn7120(m, pZ, p7, hl)
	a = m.M
	b = m.StepsLeft
	goto v
fl:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	Lw = *(*int32)(unsafe.Add(a, uint32(v)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	p0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p0)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Lw
	p1 = *(*int32)(unsafe.Add(a, uint32(v)+120))
	if p1 == p0 {
		goto aI
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(p1)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Lx
	goto aI
fm:
	LA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if LA != 0 {
		goto v
	}
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if LB&1 == 0 {
		goto v
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)))
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	LC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if LC == 1 {
		goto gr
	}
	p4 = p2
gs:
	*(*int32)(unsafe.Add(a, uint32(Ly))) = p3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p4
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	LE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(LE)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	goto v
gr:
	*(*int32)(unsafe.Add(a, uint32(p2)+36)) = p3
	LD = *(*int32)(unsafe.Add(a, uint32(c)))
	p4 = LD
	goto gs
gp:
	if hl != 0 {
		goto gt
	}
	p6 = 0
gu:
	*(*int32)(unsafe.Add(a, uint32(p5)+36)) = p6
	LI = *(*int32)(unsafe.Add(a, uint32(c)))
	p7 = LI
	goto gq
gt:
	p6 = hl | 1
	goto gu
gv:
	kV = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if kV == 0 {
		goto bz
	}
	aC = *(*int32)(unsafe.Add(a, uint32(kV)+16))
	aaf = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+8)))
	if aC != 0 {
		goto gw
	}
	eW = 0
gx:
	kW = aC + eW<<2
	eX = kW + eW*20
	if aC == 0 {
		goto gy
	}
	aag = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1 < uint32(aag) {
		eY = aC
		cg = kW
		goto aO
	}
	ce = aC + 4
	cf = eW<<2 + aC + 20
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eX) <= uint32(cf) {
		eY = ce
		cg = cf
		goto aO
	}
	aah = *(*int32)(unsafe.Add(a, uint32(ce)))
	if uint32(aah) < 2 {
		ce = ce + 4
		cf = cf + 20
		goto gz
	}
	eY = ce
	cg = cf
aO:
	if cg == eX {
		goto bz
	}
	yD = eY
	eZ = cg
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yE = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	if yE != 0 {
		goto gB
	}
gC:
	ch = eZ + 20
	e0 = yD + 4
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eX) <= uint32(ch) {
		goto gE
	}
	aaj = *(*int32)(unsafe.Add(a, uint32(e0)))
	if uint32(aaj) < 2 {
		ch = ch + 20
		e0 = e0 + 4
		goto gD
	}
gE:
	if ch != eX {
		yD = e0
		eZ = ch
		goto gA
	}
bz:
	aak = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if aak != 0 {
		goto gF
	}
gG:
	goto ac
aP:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	yC = *(*int32)(unsafe.Add(a, uint32(B)+80))
	aac = *(*int32)(unsafe.Add(a, uint32(d)+232))
	aad = int32(*(*uint8)(unsafe.Add(a, uint32(yC)+16)))
	if aad == 2 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599684
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto gJ
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	ZU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch ZU - 1 {
	case 0:
		goto gK
	case 1:
		goto gL
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	kP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	kQ = kP & 3
	if 2 <= uint32(kQ) {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = kP & -4
	Zy = *(*int32)(unsafe.Add(a, uint32(e)))
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)+12))
	m.StepsLeft = b - 1
	ZA = m.T0[Zz].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8517983)
	a = m.M
	b = m.StepsLeft
	ZB = *(*int32)(unsafe.Add(a, uint32(d)+120))
	yl = ZB | base.B2i32(kQ == 1)
gO:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = yl
	m.StepsLeft = b - 1
	Fn4949(m, e, l, q)
	a = m.M
	b = m.StepsLeft
	ZC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch ZC - 1 {
	case 0:
		goto gP
	case 1:
		goto gQ
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Zc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Zc - 1 {
	case 0:
		goto gR
	case 1:
		goto gS
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	W2 = int32(*(*uint8)(unsafe.Add(a, uint32(dA-390))))
	if W2 != 7 {
		goto d
	}
	W3 = int32(*(*uint8)(unsafe.Add(a, uint32(dA-391))))
	switch W3 {
	case 0:
		goto gT
	case 1:
		goto gU
	case 2:
		goto gV
	case 3:
		goto gW
	case 4:
		goto gX
	case 5:
		goto gY
	case 6:
		goto gZ
	default:
		goto d
	}
bB:
	wL = *(*int32)(unsafe.Add(a, uint32(d)+168))
	wM = wL - 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if wL != 0 {
		goto g0
	}
	wW = wN
g1:
	wX = 0
	kp = wX
	kq = wW
	wY = wX
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = 1
	wZ = kq + kr
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = wZ
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	ks = int32(int64(int32(uint32(w0)>>(uint(kr)%32))<<(uint(kp)%32)) | int64(wY))
	if w0&kr != 0 {
		kp = kp + 7
		kq = wZ
		wY = ks
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = ks - 1
	if ks != 0 {
		goto bC
	}
g3:
	WK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch WK - 1 {
	case 0:
		goto g4
	case 1:
		goto g5
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
g6:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612461
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616986
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616522
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598233
	base.Wasm_trap_unreachable()
	for {
	}
hb:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	aA = d + 96
	wD = m.G0
	wE = wD + -64
	m.G0 = wE
	Wr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Wr != 7 {
		goto hd
	}
	Wu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(Wu)+120))
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+16)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+16)) = uint8(wK)
	switch wK {
	case 0:
		goto aQ
	case 1:
		goto he
	case 2:
		goto hf
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	v5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v5 != 0 {
		goto hj
	}
	v8 = v4
hk:
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if v8&255 != 2 {
		goto hl
	}
hm:
	W = m.G0
	y = W + -64
	m.G0 = y
	ez = *(*int32)(unsafe.Add(a, uint32(v9)+96))
	VT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ez)+280)), base.Ui32(int32(1))))
	wa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ez)+276))))
	eA = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	if eA != 0 {
		goto hn
	}
ho:
	VX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ez)+280)), base.Ui32(int32(1))))
l:
	m.G0 = y - -64
	goto d
hp:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599721
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	j1 = *(*int32)(unsafe.Add(a, uint32(l)))
	vL = j1 + 12
	U1 = *(*int32)(unsafe.Add(a, uint32(e)))
	U2 = *(*int32)(unsafe.Add(a, uint32(U1)+4))
	m.StepsLeft = b - 1
	U3 = m.T0[U2].(func(*base.Module, int32, int32, int32) int32)(m, e, vL, 8518841)
	a = m.M
	b = m.StepsLeft
	U4 = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	U5 = int32(*(*uint8)(unsafe.Add(a, uint32(U4)+30)))
	if U5 == 0 {
		goto hr
	}
	ex = j1 - 4
	vU = 0
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8409969
	amT = *(*int64)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = amT
	Vo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(Vo)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	Vp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if Vp == 0 {
		goto bE
	}
	It = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amU = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if It == amU {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(ex))) = It
bE:
	vV = vU + 1
	Vq = *(*int32)(unsafe.Add(a, uint32(vL)))
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(Vq)+30)))
	if uint32(vV) < uint32(Vr) {
		ex = ex - 8
		vU = vV
		goto hs
	}
	Vs = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Vs - 1 {
	case 0:
		goto ht
	case 1:
		goto hu
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	jX = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	jY = jX & 3
	if 2 <= uint32(jY) {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = jX & -4
	UC = *(*int32)(unsafe.Add(a, uint32(e)))
	UD = *(*int32)(unsafe.Add(a, uint32(UC)+12))
	m.StepsLeft = b - 1
	UE = m.T0[UD].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8517983)
	a = m.M
	b = m.StepsLeft
	UF = *(*int32)(unsafe.Add(a, uint32(d)+120))
	vA = UF | base.B2i32(jY == 1)
hx:
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = vA
	m.StepsLeft = b - 1
	Fn4949(m, e, l, b5)
	a = m.M
	b = m.StepsLeft
	UG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	UH = *(*int32)(unsafe.Add(a, uint32(UG+776)))
	vB = UH + 488
	UI = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	vC = *(*int32)(unsafe.Add(a, uint32(UI&-4+32)))
	if uint32(vC) < uint32(vB) {
		goto g7
	}
	if 5 <= uint32(vC-vB) {
		goto g6
	}
	m.StepsLeft = b - 1
	Fn1172(m, b5-184, e)
	a = m.M
	b = m.StepsLeft
	UJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch UJ - 1 {
	case 0:
		goto hy
	case 1:
		goto hz
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
hA:
	jS = *(*int32)(unsafe.Add(a, uint32(l)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+12))
	jU = jT & 3
	if 2 <= uint32(jU) {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = jT & -4
	Uc = *(*int32)(unsafe.Add(a, uint32(e)))
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+12))
	m.StepsLeft = b - 1
	Ue = m.T0[Ud].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8517983)
	a = m.M
	b = m.StepsLeft
	Uf = *(*int32)(unsafe.Add(a, uint32(d)+120))
	vr = Uf | base.B2i32(jU == 1)
hC:
	*(*int32)(unsafe.Add(a, uint32(jS)+12)) = vr
	m.StepsLeft = b - 1
	Fn4949(m, e, l, jS)
	a = m.M
	b = m.StepsLeft
	Ug = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Ug - 1 {
	case 0:
		goto hD
	case 1:
		goto hE
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
hF:
	uW = *(*int32)(unsafe.Add(a, uint32(l)))
	jB = *(*int32)(unsafe.Add(a, uint32(uW)+12))
	jC = jB & 3
	if 2 <= uint32(jC) {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = jB & -4
	SB = *(*int32)(unsafe.Add(a, uint32(e)))
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+12))
	m.StepsLeft = b - 1
	SD = m.T0[SC].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8517983)
	a = m.M
	b = m.StepsLeft
	SE = *(*int32)(unsafe.Add(a, uint32(d)+120))
	uX = SE | base.B2i32(jC == 1)
hH:
	*(*int32)(unsafe.Add(a, uint32(uW)+12)) = uX
	SF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if SF == 7 {
		goto hI
	}
	uY = l
hJ:
	SI = *(*int32)(unsafe.Add(a, uint32(uY)))
	m.StepsLeft = b - 1
	Fn4949(m, e, l, SI)
	a = m.M
	b = m.StepsLeft
	B = d + 120
	SJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+120))
	SL = m.G0
	ep = SL - 16
	m.G0 = ep
	m.StepsLeft = b - 1
	uZ = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	SM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if SM == 7 {
		goto hK
	}
	m.StepsLeft = b - 1
	S4 = Fn4937(m, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hL:
	Sc = *(*int32)(unsafe.Add(a, uint32(l)))
	en = *(*int32)(unsafe.Add(a, uint32(Sc-4)))
	if en == 0 {
		goto d
	}
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(en)+9)))
	if Sd != 0 {
		goto d
	}
	Se = *(*int32)(unsafe.Add(a, uint32(en)+16))
	m.StepsLeft = b - 1
	Fn4907(m, e, en, Se)
	a = m.M
	b = m.StepsLeft
	Sf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Sf - 1 {
	case 0:
		goto hM
	case 1:
		goto hN
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	h6 = h5 & 3
	if 2 <= uint32(h6) {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = h5 & -4
	Qx = *(*int32)(unsafe.Add(a, uint32(e)))
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)+12))
	m.StepsLeft = b - 1
	Qz = m.T0[Qy].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8517983)
	a = m.M
	b = m.StepsLeft
	QA = *(*int32)(unsafe.Add(a, uint32(d)+120))
	su = QA | base.B2i32(h6 == 1)
hQ:
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = su
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = 0
	sv = d + 268
	QB = *(*int32)(unsafe.Add(a, uint32(l)))
	h7 = *(*int32)(unsafe.Add(a, uint32(QB)+12))
	sw = h7 & 3
	if 2 <= uint32(sw) {
		goto hR
	}
	h9 = h7 & -4
	QF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h9)))))
	if QF&1 != 0 {
		goto hS
	}
	d5 = h9
hT:
	QH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)))))
	if QH&1 != 0 {
		goto hU
	}
	sx = d5
hV:
	QJ = *(*int32)(unsafe.Add(a, uint32(sx+32)))
	d6 = QJ
bF:
	QK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if QK == 7 {
		goto hW
	}
	sA = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if sA&3 != 0 {
		goto ae
	}
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+28))
	if sB == 0 {
		goto ae
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	sD = *(*int32)(unsafe.Add(a, uint32(sB)+44))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	if uint32(sC) < uint32(sE) {
		goto ae
	}
	QN = *(*int32)(unsafe.Add(a, uint32(sD)+12))
	if uint32(sE+QN) < uint32(sC) {
		goto ae
	}
	ia = 0
bG:
	if ia != 0 {
		goto hX
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(l)))
	ib = *(*int32)(unsafe.Add(a, uint32(QQ)+12))
	sH = ib & 3
	if 2 <= uint32(sH) {
		goto hY
	}
	id = ib & -4
	QU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(id)))))
	if QU&1 != 0 {
		goto hZ
	}
	d7 = id
h0:
	QW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d7)))))
	if QW&1 != 0 {
		goto h1
	}
	sI = d7
h2:
	QY = *(*int32)(unsafe.Add(a, uint32(sI+32)))
	ie = QY
bH:
	QZ = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	Q0 = *(*int32)(unsafe.Add(a, uint32(QZ&-4)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = Q0
bI:
	Q1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q1 == 7 {
		goto h3
	}
	sJ = l
h4:
	Q4 = *(*int32)(unsafe.Add(a, uint32(sJ)))
	m.StepsLeft = b - 1
	Fn4949(m, e, l, Q4)
	a = m.M
	b = m.StepsLeft
	ig = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+268))
	sK = *(*int32)(unsafe.Add(a, uint32(d8)+44))
	ih = *(*int32)(unsafe.Add(a, uint32(sK)))
	if uint32(ig) < uint32(ih) {
		goto bD
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(sK)+12))
	if uint32(ih+Q5) < uint32(ig) {
		goto bD
	}
	az = ig - ih
	Q6 = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	sL = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	sM = Q6 - sL
	if 7 < uint32(sM) {
		goto h5
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609697
	base.Wasm_trap_unreachable()
	for {
	}
h6:
	NZ = *(*int32)(unsafe.Add(a, uint32(l)))
	t = NZ - 48
	n = m.G0
	i = n + -64
	m.G0 = i
	hx = *(*int32)(unsafe.Add(a, uint32(t)+60))
	hy = hx & 3
	if 2 <= uint32(hy) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = hx & -4
	N4 = *(*int32)(unsafe.Add(a, uint32(e)))
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+12))
	m.StepsLeft = b - 1
	N6 = m.T0[N5].(func(*base.Module, int32, int32, int32) int32)(m, e, n+-40, 8517983)
	a = m.M
	b = m.StepsLeft
	N7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dC = N7 | base.B2i32(hy == 1)
h8:
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = dC
	if dC&2 != 0 {
		goto bJ
	}
	hz = dC & -4
	N8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hz)))))
	if N8&1 != 0 {
		goto h9
	}
	dD = hz
ia:
	Oa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dD)))))
	if Oa&1 != 0 {
		goto ib
	}
	q6 = dD
ic:
	q7 = *(*int32)(unsafe.Add(a, uint32(q6+32)))
	hA = *(*int32)(unsafe.Add(a, uint32(q7)+48))
	if hA == 0 {
		goto bK
	}
	Oc = *(*int32)(unsafe.Add(a, uint32(q7)+52))
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(Od)+20))
	Oe = *(*int32)(unsafe.Add(a, uint32(hA)))
	if uint32(Oe) <= uint32(q8) {
		goto bK
	}
	q9 = hA + 8
	if q9 != 0 {
		goto id
	}
	hB = 4
ie:
	if hB != 0 {
		goto ig
	}
	ra = 4
ih:
	Of = *(*int32)(unsafe.Add(a, uint32(q8<<2+ra)))
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(Of&-8)+4)))
	if Og == 14 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8443073
	amG = *(*int64)(unsafe.Add(a, uint32(t)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = amG
	Oh = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(Oh)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -56
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if Oi == 0 {
		goto bL
	}
	H9 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amH = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if H9 == amH {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(t)+64)) = H9
bL:
	Oj = *(*int32)(unsafe.Add(a, uint32(t)+56))
	hC = *(*int32)(unsafe.Add(a, uint32(t)+60))
	hD = hC & 3
	if 2 <= uint32(hD) {
		goto ii
	}
	hF = hC & -4
	On = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hF)))))
	if On&1 != 0 {
		goto ij
	}
	dE = hF
ik:
	Op = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dE)))))
	if Op&1 != 0 {
		goto il
	}
	rb = dE
im:
	Or = *(*int32)(unsafe.Add(a, uint32(rb+32)))
	hG = Or
bM:
	Os = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(Os+18))))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	rd = int32(uint32(Oj) >> 7)
	if uint32(rc) < uint32(rd) {
		goto in
	}
	re = rc
io:
	rf = base.B2i32(hD == 1) + re
	if rf != 0 {
		goto ip
	}
iq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
bJ:
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(t)+56)))
	if Ow&64 != 0 {
		goto ir
	}
is:
	OJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if OJ != 0 {
		goto it
	}
iu:
	rq = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if rq&1 != 0 {
		goto iv
	}
	rr = rq
iw:
	if rr&16 != 0 {
		goto ix
	}
iy:
	dG = *(*int32)(unsafe.Add(a, uint32(t)+60))
	rs = dG & 3
	if 2 <= uint32(rs) {
		goto iz
	}
	hI = dG & -4
	OT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hI)))))
	if OT&1 != 0 {
		goto iA
	}
	hJ = hI
iB:
	OV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hJ)))))
	if OV&1 != 0 {
		ru = hJ
		goto bN
	}
bO:
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	if OZ&130 != 0 {
		goto iC
	}
	dH = dG
iD:
	rv = dH & 3
	if 2 <= uint32(rv) {
		goto iE
	}
	hL = dH & -4
	O7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hL)))))
	if O7&1 != 0 {
		goto iF
	}
	dI = hL
iG:
	O9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)))))
	if O9&1 != 0 {
		goto iH
	}
	rw = dI
iI:
	Pb = *(*int32)(unsafe.Add(a, uint32(rw+32)))
	ax = Pb
bP:
	Pc = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(Pd)+12))
	rx = n + -56
	hM = *(*int32)(unsafe.Add(a, uint32(l)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	ry = hN & 3
	if 2 <= uint32(ry) {
		goto iJ
	}
	hP = hN & -4
	Ph = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hP)))))
	if Ph&1 != 0 {
		goto iK
	}
	dJ = hP
iL:
	Pj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dJ)))))
	if Pj&1 != 0 {
		goto iM
	}
	rz = dJ
iN:
	Pl = *(*int32)(unsafe.Add(a, uint32(rz+32)))
	dK = Pl
bQ:
	rA = *(*int32)(unsafe.Add(a, uint32(hM-16)))
	if rA&2 != 0 {
		goto iO
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if rA&256 != 0 {
		goto iP
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(Pu&-4)+24))
	rI = *(*int32)(unsafe.Add(a, uint32(dM)+28))
	rJ = rI + dM
	if rJ != 0 {
		goto iQ
	}
	hQ = 4
iR:
	Pv = *(*int32)(unsafe.Add(a, uint32(dM)+32))
	rK = Pv - rI
	rL = int32(uint32(rK) >> 3)
	if uint32(rK) < 8 {
		dS = 0
		goto bR
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(dM)))
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)))
	dN = rB - Px
	dO = 0
	hR = rL
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(uint32(hR-dO)>>1) + dO
	dQ = *(*int32)(unsafe.Add(a, uint32(hQ+dP<<3)))
	if dQ == dN {
		goto iT
	}
	Py = base.B2i32(uint32(dN) < uint32(dQ))
	if uint32(dN) < uint32(dQ) {
		goto iU
	}
	dR = hR
iV:
	if uint32(dN) < uint32(dQ) {
		goto iW
	}
	hS = dP + 1
iX:
	if dR != hS {
		dO = hS
		hR = dR
		goto iS
	}
	dS = dR
bR:
	if uint32(rL) <= uint32(dS) {
		goto iY
	}
	rM = hQ + dS<<3
iZ:
	Pz = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(dK)+52))
	if rN != 0 {
		goto i0
	}
	rO = 0
i1:
	*(*int32)(unsafe.Add(a, uint32(rx))) = Pz&268435455 + rO
i2:
	PB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	rP = 0
	hT = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if hT == rP {
		goto bS
	}
	PC = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	rQ = *(*int32)(unsafe.Add(a, uint32(PC)+8))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+20))
	PD = *(*int32)(unsafe.Add(a, uint32(hT)))
	if uint32(PD) <= uint32(rR) {
		goto bS
	}
	rS = hT + 8
	if rS != 0 {
		goto i3
	}
	hU = 4
i4:
	if hU != 0 {
		goto i5
	}
	rT = 4
i6:
	PE = *(*int32)(unsafe.Add(a, uint32(rR<<2+rT)))
	rU = PE & -8
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(rU)+4)))
	rW = 0
	if base.B2i32(14 < uint32(rV))|base.B2i32(int32(1)<<(uint(rV)%32)&18433 == rW) == rW {
		goto i7
	}
	am = rP
i8:
	PH = *(*int32)(unsafe.Add(a, uint32(rQ)+12))
	if PH == am {
		O = am
		goto m
	}
	m.StepsLeft = b - 1
	dT = Fn6875(m, ax, PB)
	a = m.M
	b = m.StepsLeft
	if dT == 0 {
		O = am
		goto m
	}
	PI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT)))))
	if PI&1 != 0 {
		goto i9
	}
	rY = dT
ja:
	dU = rY
jb:
	gV++
	if gV&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+4)))
	if hV == 9 {
		goto jc
	}
	if uint32((hV-2)&255) < 6 {
		goto bT
	}
	switch hV - 1 {
	case 0, 7:
		goto bT
	default:
		O = am
	}
m:
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if PP == 0 {
		goto jd
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	rZ = PQ - 48
	if uint32(rZ) < 8 {
		goto bU
	}
	bN = int32(uint32(rZ) >> 3)
	if ai != O {
		goto je
	}
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = sb
	sc = e + 8
	if bN == sb {
		sj = sc
		goto jf
	}
	h0 = bN
	dX = sc
jg:
	sd = h0
	se = 0
	dY = t - h0<<3
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	In = *(*int64)(unsafe.Add(a, uint32(dY)))
	if 18446743571198377984 <= uint64(In) {
		goto ji
	}
	sf = se
jj:
	sg = 1
	sh = sf + sg
	*(*int32)(unsafe.Add(a, uint32(dX))) = sh
	si = sd - sg
	if si != 0 {
		sd = si
		se = sh
		dY = dY + 8
		goto jh
	}
	sj = dX
jf:
	*(*int32)(unsafe.Add(a, uint32(sj))) = -1
bU:
	PX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	PY = *(*int32)(unsafe.Add(a, uint32(PX)))
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)))
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(P0)+656))
	if h1 == 0 {
		goto bV
	}
	sk = 0
	ay = *(*int32)(unsafe.Add(a, uint32(h1)+104))
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+96)))
	if ay != 0 {
		goto jk
	}
	dZ = sk
jl:
	h2 = ay + dZ<<2
	d0 = h2 + dZ*24
	if ay == 0 {
		bQ = h2
		d1 = sk
		goto aR
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1 < uint32(P2) {
		goto jm
	}
	bO = ay + 4
	bP = dZ<<2 + ay + 24
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d0) <= uint32(bP) {
		bQ = bP
		d1 = bO
		goto aR
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(P3) < 2 {
		bO = bO + 4
		bP = bP + 24
		goto jn
	}
	bQ = bP
	d1 = bO
aR:
	if bQ == d0 {
		goto bV
	}
	d2 = bQ
	sl = d1
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if t|1 == P4 {
		goto jp
	}
jq:
	bR = d2 + 24
	d3 = sl + 4
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d0) <= uint32(bR) {
		goto js
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(d3)))
	if uint32(Qa) < 2 {
		bR = bR + 24
		d3 = d3 + 4
		goto jr
	}
js:
	if bR != d0 {
		d2 = bR
		sl = d3
		goto jo
	}
bV:
	m.G0 = i - -64
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Qb - 1 {
	case 0:
		goto jt
	case 1:
		goto ju
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	p9 = q - 4
	aT = *(*int32)(unsafe.Add(a, uint32(p9)))
	if uint32(aT) <= 1 {
		goto jw
	}
	switch aT - 5 {
	case 0:
		goto jx
	case 1:
		goto jy
	default:
	}
	if uint32(aT) <= 4 {
		goto jz
	}
	if uint32(aT) <= 12 {
		goto jA
	}
jB:
	qZ = aT << 5
	dA = qZ + 25415984
	H6 = int64(*(*uint8)(unsafe.Add(a, uint32(qZ)+uint32(_consts[5]))))
	if H6 == 0 {
		goto bA
	}
	amD = *(*int64)(unsafe.Add(a, uint32(dA-408)))
	S = q + 12
	hv = 0
	oc = 0
jC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch base.I32_wrap_i64(int64(uint64(amD)>>(uint(oc)%64)))&7 - 1 {
	case 0:
		goto jD
	case 1:
		goto jE
	case 2:
		goto jF
	case 3:
		goto jG
	case 4:
		goto jH
	case 5:
		goto jI
	default:
	}
c:
	q5 = 2
	NX = *(*int32)(unsafe.Add(a, uint32(dA-400)))
	NY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(NX)>>(uint(hv)%32))&3<<(uint(q5)%32))+uint32(_consts[6])))
	H8 = oc + 3
	if H6*3 != H8 {
		S = S + NY
		hv = hv + q5
		oc = H8
		goto jC
	}
	goto bA
aJ:
	m.G0 = d + 272
	goto gv
fo:
	LM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if LM != 0 {
		goto hi
	}
	goto aJ
fn:
	LL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch LL {
	case 0:
		goto hO
	case 1:
		goto h6
	case 2:
		goto hL
	case 3, 8:
		goto aJ
	case 4:
		goto hA
	case 5:
		goto hq
	case 6:
		goto jv
	case 7:
		goto hF
	case 9:
		goto hv
	default:
		goto hp
	}
jw:
	LN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	qa = q + 20
	hn = LN + 2
	if hn != 0 {
		goto jJ
	}
jK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	LR = *(*int32)(unsafe.Add(a, uint32(e)))
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+12))
	m.StepsLeft = b - 1
	LT = m.T0[LS].(func(*base.Module, int32, int32, int32) int32)(m, e, q+16, 8517994)
	a = m.M
	b = m.StepsLeft
	LU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if LU != 6 {
		goto d
	}
	LV = *(*int32)(unsafe.Add(a, uint32(l)))
	LW = *(*int32)(unsafe.Add(a, uint32(LV-4)))
	if LW != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8424404
	qh = qa + hn<<3
	amt = *(*int64)(unsafe.Add(a, uint32(qh)))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = amt
	LX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(LX)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if LY == 0 {
		goto d
	}
	HY = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amu = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if HY == amu {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(qh))) = HY
	LZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch LZ - 1 {
	case 0:
		goto jL
	case 1:
		goto jM
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
jJ:
	dt = qa
	qb = 0
	qc = hn
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HW = *(*int64)(unsafe.Add(a, uint32(dt)))
	if 18446743571198377984 <= uint64(HW) {
		goto jO
	}
	qd = qb
jP:
	qe = 1
	qf = qd + qe
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = qf
	qg = qc - qe
	if qg != 0 {
		dt = dt + 8
		qb = qf
		qc = qg
		goto jN
	}
	goto jK
jO:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8443467
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = HW
	LO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(LO)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if LP == 0 {
		goto bW
	}
	HX = *(*int64)(unsafe.Add(a, uint32(d)+120))
	ams = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if HX == ams {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(dt))) = HX
bW:
	LQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qd = LQ
	goto jP
bX:
	goto b
x:
	Md = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Md - 1 {
	case 0:
		goto jQ
	case 1:
		goto jR
	default:
	}
af:
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn4934(m, ho)
	a = m.M
	b = m.StepsLeft
	goto x
jM:
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Mc)
	a = m.M
	b = m.StepsLeft
	goto x
jL:
	ho = d + 16
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if L0 != 1 {
		goto bY
	}
	L2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch L2 {
	case 0, 1:
		qi = ho
	default:
		goto bY
	case 7:
		goto jS
	}
jT:
	du = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.StepsLeft = b - 1
	Fn4934(m, ho)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto x
	}
	qj = *(*int32)(unsafe.Add(a, uint32(c)))
	Mb = *(*int32)(unsafe.Add(a, uint32(qj)+36))
	if Mb == du {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(qj)+36)) = du
	*(*int32)(unsafe.Add(a, uint32(du-4))) = 9
	goto x
jS:
	L3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Ma = *(*int32)(unsafe.Add(a, uint32(L3)+120))
	qi = Ma + 20
	goto jT
jR:
	Mj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Mj != 0 {
		goto af
	}
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Mk&1 == 0 {
		goto af
	}
	qn = *(*int32)(unsafe.Add(a, uint32(c)))
	qo = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Ml == 1 {
		goto jU
	}
	qp = qn
jV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = qp
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Mn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Mn)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qo
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto af
jQ:
	Me = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Me != 8 {
		goto af
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c)))
	Mf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(Mf)))
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Mg == 1 {
		goto jW
	}
	qm = qk
jX:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Mi = Fn7120(m, d+16, qm, hp)
	a = m.M
	b = m.StepsLeft
	goto bX
jW:
	if hp != 0 {
		goto jY
	}
	ql = 0
jZ:
	*(*int32)(unsafe.Add(a, uint32(qk)+36)) = ql
	Mh = *(*int32)(unsafe.Add(a, uint32(c)))
	qm = Mh
	goto jX
jY:
	ql = hp | 1
	goto jZ
jU:
	*(*int32)(unsafe.Add(a, uint32(qn)+36)) = qo
	Mm = *(*int32)(unsafe.Add(a, uint32(c)))
	qp = Mm
	goto jV
jy:
	Mz = *(*int32)(unsafe.Add(a, uint32(e)))
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)+4))
	m.StepsLeft = b - 1
	MB = m.T0[MA].(func(*base.Module, int32, int32, int32) int32)(m, e, q+28, 8518822)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8465738
	amy = *(*int64)(unsafe.Add(a, uint32(q)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = amy
	MC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(MC)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if MD == 0 {
		goto bZ
	}
	H2 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amz = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if H2 == amz {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = H2
bZ:
	dw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	switch dw & 7 {
	case 0:
		goto j0
	default:
	case 4:
		goto j1
	}
b0:
	MM = *(*int32)(unsafe.Add(a, uint32(e)))
	MN = *(*int32)(unsafe.Add(a, uint32(MM)+12))
	m.StepsLeft = b - 1
	MO = m.T0[MN].(func(*base.Module, int32, int32, int32) int32)(m, e, q+12, 8394387)
	a = m.M
	b = m.StepsLeft
	MP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch MP - 1 {
	case 0:
		goto j2
	case 1:
		goto j3
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	Mo = *(*int32)(unsafe.Add(a, uint32(e)))
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+4))
	m.StepsLeft = b - 1
	Mq = m.T0[Mp].(func(*base.Module, int32, int32, int32) int32)(m, e, q+12, 8518858)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8465755
	amv = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = amv
	Mr = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(Mr)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if Ms == 0 {
		goto b1
	}
	HZ = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amw = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if HZ == amw {
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = HZ
b1:
	Mt = *(*int32)(unsafe.Add(a, uint32(e)))
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+12))
	m.StepsLeft = b - 1
	Mv = m.T0[Mu].(func(*base.Module, int32, int32, int32) int32)(m, e, q+20, 8518018)
	a = m.M
	b = m.StepsLeft
	qq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	if qq == -1 {
		goto ad
	}
	dv = q + 32
	qr = 0
	qs = qq + 1
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H0 = *(*int64)(unsafe.Add(a, uint32(dv)))
	if 18446743571198377984 <= uint64(H0) {
		goto j5
	}
	qt = qr
j6:
	qu = 1
	qv = qt + qu
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = qv
	qw = qs - qu
	if qw != 0 {
		dv = dv + 8
		qr = qv
		qs = qw
		goto j4
	}
	goto ad
j5:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8443412
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = H0
	Mw = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(Mw)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if Mx == 0 {
		goto b2
	}
	H1 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amx = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if H1 == amx {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(dv))) = H1
b2:
	My = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qt = My
	goto j6
b3:
	if hq == dw {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = hq
	goto b0
j1:
	qy = 4
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dw ^ qy
	MI = *(*int32)(unsafe.Add(a, uint32(e)))
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+28))
	m.StepsLeft = b - 1
	MK = m.T0[MJ].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8525231)
	a = m.M
	b = m.StepsLeft
	ML = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if MK != 0 {
		goto j7
	}
	qz = 2
j8:
	hq = qz
	goto b3
j0:
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dw
	ME = *(*int32)(unsafe.Add(a, uint32(e)))
	MF = *(*int32)(unsafe.Add(a, uint32(ME)+24))
	m.StepsLeft = b - 1
	MG = m.T0[MF].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8525231)
	a = m.M
	b = m.StepsLeft
	MH = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if MG != 0 {
		goto j9
	}
	qx = 2
ka:
	hq = qx
	goto b3
j9:
	qx = MH
	goto ka
j7:
	qz = ML | qy
	goto j8
b4:
	goto b
y:
	MW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch MW - 1 {
	case 0:
		goto kb
	case 1:
		goto kc
	default:
	}
ag:
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn4934(m, hr)
	a = m.M
	b = m.StepsLeft
	goto y
j3:
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, MV)
	a = m.M
	b = m.StepsLeft
	goto y
j2:
	hr = d + 16
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if MQ != 1 {
		goto b5
	}
	MR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch MR {
	case 0, 1:
		qA = hr
	default:
		goto b5
	case 7:
		goto kd
	}
ke:
	dx = *(*int32)(unsafe.Add(a, uint32(qA)))
	m.StepsLeft = b - 1
	Fn4934(m, hr)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto y
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c)))
	MU = *(*int32)(unsafe.Add(a, uint32(qB)+36))
	if MU == dx {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(qB)+36)) = dx
	*(*int32)(unsafe.Add(a, uint32(dx-4))) = 9
	goto y
kd:
	MS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	MT = *(*int32)(unsafe.Add(a, uint32(MS)+120))
	qA = MT + 20
	goto ke
kc:
	M2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if M2 != 0 {
		goto ag
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if M3&1 == 0 {
		goto ag
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c)))
	qG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if M4 == 1 {
		goto kf
	}
	qH = qF
kg:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = qH
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	M6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(M6)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qG
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ag
kb:
	MX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if MX != 8 {
		goto ag
	}
	qC = *(*int32)(unsafe.Add(a, uint32(c)))
	MY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(MY)))
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if MZ == 1 {
		goto kh
	}
	qE = qC
ki:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	M1 = Fn7120(m, d+16, qE, hs)
	a = m.M
	b = m.StepsLeft
	goto b4
kh:
	if hs != 0 {
		goto kj
	}
	qD = 0
kk:
	*(*int32)(unsafe.Add(a, uint32(qC)+36)) = qD
	M0 = *(*int32)(unsafe.Add(a, uint32(c)))
	qE = M0
	goto ki
kj:
	qD = hs | 1
	goto kk
kf:
	*(*int32)(unsafe.Add(a, uint32(qF)+36)) = qG
	M5 = *(*int32)(unsafe.Add(a, uint32(c)))
	qH = M5
	goto kg
jz:
	M7 = *(*int32)(unsafe.Add(a, uint32(e)))
	M8 = *(*int32)(unsafe.Add(a, uint32(M7)+12))
	m.StepsLeft = b - 1
	M9 = m.T0[M8].(func(*base.Module, int32, int32, int32) int32)(m, e, q+12, 8443454)
	a = m.M
	b = m.StepsLeft
	Na = *(*int32)(unsafe.Add(a, uint32(p9)))
	if Na == 4 {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8443454
	amB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = amB
	Nf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(Nf)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if Ng == 0 {
		goto b6
	}
	H5 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amC = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if H5 == amC {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = H5
b6:
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Nh - 1 {
	case 0:
		goto km
	case 1:
		goto kn
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
kl:
	Nb = *(*int32)(unsafe.Add(a, uint32(q)+20))
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = qI
	qJ = Nb + 2
	if qJ == qI {
		goto ad
	}
	dy = q + 24
	qK = 0
	qL = qJ
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H3 = *(*int64)(unsafe.Add(a, uint32(dy)))
	if 18446743571198377984 <= uint64(H3) {
		goto kp
	}
	qM = qK
kq:
	qN = 1
	qO = qM + qN
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = qO
	qP = qL - qN
	if qP != 0 {
		dy = dy + 8
		qK = qO
		qL = qP
		goto ko
	}
	goto ad
kp:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8443454
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = H3
	Nc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(Nc)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if Nd == 0 {
		goto b7
	}
	H4 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amA = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if H4 == amA {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(dy))) = H4
b7:
	Ne = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qM = Ne
	goto kq
b8:
	goto b
z:
	No = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch No - 1 {
	case 0:
		goto kr
	case 1:
		goto ks
	default:
	}
ah:
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4934(m, ht)
	a = m.M
	b = m.StepsLeft
	goto z
kn:
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Nn)
	a = m.M
	b = m.StepsLeft
	goto z
km:
	ht = d + 16
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Ni != 1 {
		goto b9
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Nj {
	case 0, 1:
		qQ = ht
	default:
		goto b9
	case 7:
		goto kt
	}
ku:
	dz = *(*int32)(unsafe.Add(a, uint32(qQ)))
	m.StepsLeft = b - 1
	Fn4934(m, ht)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		goto z
	}
	qR = *(*int32)(unsafe.Add(a, uint32(c)))
	Nm = *(*int32)(unsafe.Add(a, uint32(qR)+36))
	if Nm == dz {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(qR)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(dz-4))) = 9
	goto z
kt:
	Nk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+120))
	qQ = Nl + 20
	goto ku
ks:
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Nu != 0 {
		goto ah
	}
	Nv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Nv&1 == 0 {
		goto ah
	}
	qV = *(*int32)(unsafe.Add(a, uint32(c)))
	qW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Nw == 1 {
		goto kv
	}
	qX = qV
kw:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = qX
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Ny = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Ny)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ah
kr:
	Np = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Np != 8 {
		goto ah
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c)))
	Nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(Nq)))
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Nr == 1 {
		goto kx
	}
	qU = qS
ky:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Nt = Fn7120(m, d+16, qU, hu)
	a = m.M
	b = m.StepsLeft
	goto b8
kx:
	if hu != 0 {
		goto kz
	}
	qT = 0
kA:
	*(*int32)(unsafe.Add(a, uint32(qS)+36)) = qT
	Ns = *(*int32)(unsafe.Add(a, uint32(c)))
	qU = Ns
	goto ky
kz:
	qT = hu | 1
	goto kA
kv:
	*(*int32)(unsafe.Add(a, uint32(qV)+36)) = qW
	Nx = *(*int32)(unsafe.Add(a, uint32(c)))
	qX = Nx
	goto kw
jA:
	qY = int32(1) << (uint(aT) % 32)
	if qY&3200 != 0 {
		goto gM
	}
	if qY&4864 != 0 {
		goto d
	}
	goto jB
jI:
	NU = *(*int32)(unsafe.Add(a, uint32(e)))
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+32))
	m.StepsLeft = b - 1
	NW = m.T0[NV].(func(*base.Module, int32, int32, int32) int32)(m, e, S, 8443442)
	a = m.M
	b = m.StepsLeft
	goto c
jH:
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if aU == 0 {
		goto c
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(aU&-1048576)))
	if NQ == 0 {
		goto kB
	}
	NT = *(*int32)(unsafe.Add(a, uint32(aU-8)))
	q3 = NT & 3
kC:
	m.StepsLeft = b - 1
	q4 = Fn3525(m, e, aU, q3, 8443442)
	a = m.M
	b = m.StepsLeft
	if aU == q4 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = q4
	goto c
jF:
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	switch dB & 7 {
	case 0:
		goto kD
	default:
		goto c
	case 4:
		goto kE
	}
jG:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 8443442
	amE = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = amE
	NG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(NG)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 224
	m.StepsLeft = b - 1
	Fn3522(m, d+120, d+240, d+96)
	a = m.M
	b = m.StepsLeft
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if NH == 0 {
		goto c
	}
	H7 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	amF = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if H7 == amF {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = H7
	goto c
jE:
	ND = *(*int32)(unsafe.Add(a, uint32(e)))
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+24))
	m.StepsLeft = b - 1
	NF = m.T0[NE].(func(*base.Module, int32, int32, int32) int32)(m, e, S, 8443442)
	a = m.M
	b = m.StepsLeft
	goto c
jD:
	Nz = *(*int32)(unsafe.Add(a, uint32(S)))
	if Nz == 0 {
		goto c
	}
	NA = *(*int32)(unsafe.Add(a, uint32(e)))
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+12))
	m.StepsLeft = b - 1
	NC = m.T0[NB].(func(*base.Module, int32, int32, int32) int32)(m, e, S, 8443442)
	a = m.M
	b = m.StepsLeft
	goto c
ca:
	if hw == dB {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hw
	goto c
kE:
	q1 = 4
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dB ^ q1
	NM = *(*int32)(unsafe.Add(a, uint32(e)))
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+28))
	m.StepsLeft = b - 1
	NO = m.T0[NN].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8443442)
	a = m.M
	b = m.StepsLeft
	NP = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if NO != 0 {
		goto kF
	}
	q2 = 2
kG:
	hw = q2
	goto ca
kD:
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dB
	NI = *(*int32)(unsafe.Add(a, uint32(e)))
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)+24))
	m.StepsLeft = b - 1
	NK = m.T0[NJ].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8443442)
	a = m.M
	b = m.StepsLeft
	NL = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if NK != 0 {
		goto kH
	}
	q0 = 2
kI:
	hw = q0
	goto ca
kH:
	q0 = NL
	goto kI
kF:
	q2 = NP | q1
	goto kG
kB:
	NR = int32(*(*uint8)(unsafe.Add(a, uint32(aU&-4096)+4)))
	NS = *(*int32)(unsafe.Add(a, uint32(NR<<2)+uint32(_consts[7])))
	q3 = NS
	goto kC
h7:
	if hy != 3 {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599684
	base.Wasm_trap_unreachable()
	for {
	}
kJ:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = hx & -4
	N0 = *(*int32)(unsafe.Add(a, uint32(e)))
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+16))
	m.StepsLeft = b - 1
	N2 = m.T0[N1].(func(*base.Module, int32, int32, int32) int32)(m, e, n+-40, 8409363)
	a = m.M
	b = m.StepsLeft
	N3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dC = N3 | 2
	goto h8
aS:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
jd:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	N9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hz)))))
	dD = N9 & -8
	goto ia
ib:
	Ob = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dD)))))
	q6 = Ob & -8
	goto ic
id:
	hB = q9
	goto ie
ig:
	ra = hB
	goto ih
ii:
	if hD == 3 {
		goto aS
	}
	hE = hC & -4
	Ok = 0
	Ol = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hE)))))
	if Ol&1 == Ok {
		hG = hE
		goto bM
	}
	Om = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hE)))))
	hG = Om & -8
	goto bM
ij:
	Oo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hF)))))
	dE = Oo & -8
	goto ik
il:
	Oq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dE)))))
	rb = Oq & -8
	goto im
in:
	re = rd
	goto io
ip:
	rg = rf
	rh = 0
	dF = t + 72
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ia = *(*int64)(unsafe.Add(a, uint32(dF)))
	if 18446743571198377984 <= uint64(Ia) {
		goto kL
	}
	ri = rh
kM:
	rj = 1
	rk = ri + rj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = rk
	rl = rg - rj
	if rl != 0 {
		rg = rl
		rh = rk
		dF = dF + 8
		goto kK
	}
	goto iq
kL:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8443483
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = Ia
	Ot = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(Ot)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -56
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if Ou == 0 {
		goto cb
	}
	Ib = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amI = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if Ib == amI {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(dF))) = Ib
cb:
	Ov = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ri = Ov
	goto kM
ir:
	rm = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if rm&2 != 0 {
		goto kN
	}
	Ox = int32(*(*uint16)(unsafe.Add(a, uint32(rm&-4+18))))
	ah = t + Ox<<3 + 72
kO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Ic = *(*int64)(unsafe.Add(a, uint32(ah)))
	if 18446743571198377984 <= uint64(Ic) {
		goto kP
	}
	hH = 1
kQ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hH
	Ie = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if 18446743571198377984 <= uint64(Ie) {
		goto kR
	}
	rn = hH
kS:
	ro = rn + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ro
	Ig = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if 18446743571198377984 <= uint64(Ig) {
		goto kT
	}
	rp = ro
kU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = rp + 1
	Ii = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	if uint64(Ii) < 18446743571198377984 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8443513
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = Ii
	OH = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(OH)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -56
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if OI == 0 {
		goto aT
	}
	Ij = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amM = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if Ij == amM {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = Ij
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	goto is
kN:
	ah = t - -64
	goto kO
kP:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8443513
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = Ic
	Oy = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(Oy)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -56
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if Oz == 0 {
		goto cc
	}
	Id = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amJ = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if Id == amJ {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = Id
cc:
	OA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hH = OA + 1
	goto kQ
kR:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8443513
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = Ie
	OB = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(OB)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -56
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	OC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if OC == 0 {
		goto cd
	}
	If = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amK = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if If == amK {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = If
cd:
	OD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	rn = OD
	goto kS
kT:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8443513
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = Ig
	OE = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(OE)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -56
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if OF == 0 {
		goto ce
	}
	Ih = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amL = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if Ih == amL {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = Ih
ce:
	OG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	rp = OG
	goto kU
it:
	OK = *(*int32)(unsafe.Add(a, uint32(e)))
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+12))
	m.StepsLeft = b - 1
	OM = m.T0[OL].(func(*base.Module, int32, int32, int32) int32)(m, e, t+12, 8476354)
	a = m.M
	b = m.StepsLeft
	goto iu
iv:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8482037
	amN = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = amN
	ON = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(ON)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -56
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	OO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if OO == 0 {
		goto cf
	}
	Ik = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amO = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if Ik == amO {
		goto cf
	}
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = Ik
cf:
	OP = *(*int32)(unsafe.Add(a, uint32(t)+32))
	rr = OP
	goto iw
ix:
	OQ = *(*int32)(unsafe.Add(a, uint32(e)))
	OR = *(*int32)(unsafe.Add(a, uint32(OQ)+12))
	m.StepsLeft = b - 1
	OS = m.T0[OR].(func(*base.Module, int32, int32, int32) int32)(m, e, t+20, 8487457)
	a = m.M
	b = m.StepsLeft
	goto iy
bN:
	OY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ru)))))
	goto bO
kV:
	rt = dG & -4
	OW = 0
	OX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rt)))))
	if OX&1 == OW {
		goto bO
	}
	ru = rt
	goto bN
iz:
	if rs-3 != 0 {
		goto kV
	}
	goto aS
iA:
	OU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hI)))))
	hJ = OU & -8
	goto iB
iC:
	O0 = *(*int32)(unsafe.Add(a, uint32(e)))
	O1 = *(*int32)(unsafe.Add(a, uint32(O0)+16))
	m.StepsLeft = b - 1
	O2 = m.T0[O1].(func(*base.Module, int32, int32, int32) int32)(m, e, t, 8409652)
	a = m.M
	b = m.StepsLeft
	O3 = *(*int32)(unsafe.Add(a, uint32(t)+60))
	dH = O3
	goto iD
iE:
	if rv == 3 {
		goto aS
	}
	hK = dH & -4
	O4 = 0
	O5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hK)))))
	if O5&1 == O4 {
		ax = hK
		goto bP
	}
	O6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hK)))))
	ax = O6 & -8
	goto bP
iF:
	O8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hL)))))
	dI = O8 & -8
	goto iG
iH:
	Pa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)))))
	rw = Pa & -8
	goto iI
iY:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
kW:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	if ry == 3 {
		goto kW
	}
	hO = hN & -4
	Pe = 0
	Pf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hO)))))
	if Pf&1 == Pe {
		dK = hO
		goto bQ
	}
	Pg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hO)))))
	dK = Pg & -8
	goto bQ
iK:
	Pi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hP)))))
	dJ = Pi & -8
	goto iL
iM:
	Pk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dJ)))))
	rz = Pk & -8
	goto iN
iO:
	Pm = *(*int32)(unsafe.Add(a, uint32(hM-44)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = Pm
	goto i2
iP:
	Pn = *(*int32)(unsafe.Add(a, uint32(l)+24))
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)))
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+112))
	rC = *(*int32)(unsafe.Add(a, uint32(Pp)+776))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+152))
	Pq = *(*int32)(unsafe.Add(a, uint32(rC)+148))
	rE = 20
	dL = Pq + rD*rE - rE
	rF = rD + 1
kX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = rF - 1
	if rG == 0 {
		goto kY
	}
	Pr = *(*int32)(unsafe.Add(a, uint32(dL)))
	rH = dL - 20
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)))
	Pt = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	if Ps+Pt != rB {
		dL = rH
		rF = rG
		goto kX
	}
	rM = rH + 24
	goto iZ
kY:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598208
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	hQ = rJ
	goto iR
iT:
	dS = dP
	goto bR
iU:
	dR = dP
	goto iV
iW:
	hS = dO
	goto iX
i0:
	PA = *(*int32)(unsafe.Add(a, uint32(rN)+8))
	rO = PA + 33
	goto i1
bS:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i3:
	hU = rS
	goto i4
i5:
	rT = hU
	goto i6
i7:
	PF = *(*int32)(unsafe.Add(a, uint32(rU)))
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+4))
	am = PG
	goto i8
i9:
	PJ = 0
	PK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT)))))
	rX = PK & -8
	if rX == PJ {
		O = am
		goto m
	}
	rY = rX
	goto ja
jc:
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if dV == 0 {
		O = am
		goto m
	}
	PL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV)))))
	if PL&1 != 0 {
		goto kZ
	}
	hW = dV
k0:
	if hW != 0 {
		dU = hW
		goto jb
	}
	O = am
	goto m
kZ:
	PM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV)))))
	hW = PM & -8
	goto k0
bT:
	PN = *(*int32)(unsafe.Add(a, uint32(dU)))
	PO = *(*int32)(unsafe.Add(a, uint32(PN)+4))
	O = PO
	goto m
je:
	if uint32(ai) < uint32(bN) {
		goto k1
	}
k2:
	if uint32(ai) <= uint32(O) {
		goto cg
	}
	hX = (ai - O) & 3
	if hX != 0 {
		goto k3
	}
	hZ = ai
k4:
	if 4294967292 < uint32(O-ai) {
		goto cg
	}
	r9 = hZ
	aV = t - hZ<<3
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(aV))) = gG
	*(*int64)(unsafe.Add(a, uint32(aV+24))) = gG
	*(*int64)(unsafe.Add(a, uint32(aV+16))) = gG
	*(*int64)(unsafe.Add(a, uint32(aV+8))) = gG
	sa = r9 - 4
	if uint32(O) < uint32(sa) {
		r9 = sa
		aV = aV + 32
		goto k5
	}
cg:
	if O == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	h0 = O
	dX = e + 8
	goto jg
k1:
	r0 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r0
	r1 = r0
	dW = t - bN<<3
	r2 = bN - ai
k6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Il = *(*int64)(unsafe.Add(a, uint32(dW)))
	if 18446743571198377984 <= uint64(Il) {
		goto k7
	}
	r3 = r1
k8:
	r4 = 1
	r5 = r3 + r4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r5
	r6 = r2 - r4
	if r6 != 0 {
		r1 = r5
		dW = dW + 8
		r2 = r6
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	goto k2
k7:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8485677
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = Il
	PR = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(PR)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -17
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if PS == 0 {
		goto ch
	}
	Im = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amP = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if Im == amP {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(dW))) = Im
ch:
	PT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r3 = PT
	goto k8
k3:
	r7 = hX
	hY = t - ai<<3
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(hY))) = -523986010112
	r8 = r7 - 1
	if r8 != 0 {
		r7 = r8
		hY = hY + 8
		goto k9
	}
	hZ = ai - hX
	goto k4
ji:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 8485677
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = In
	PU = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(PU)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n + -17
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + -4
	m.StepsLeft = b - 1
	Fn3522(m, n+-40, n+-16, n+-52)
	a = m.M
	b = m.StepsLeft
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if PV == 0 {
		goto ci
	}
	Io = *(*int64)(unsafe.Add(a, uint32(i)+24))
	amQ = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if Io == amQ {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(dY))) = Io
ci:
	PW = *(*int32)(unsafe.Add(a, uint32(dX)))
	sf = PW
	goto jj
jk:
	dZ = int32(1) << (uint(32-P1) % 32)
	goto jl
jm:
	bQ = h2
	d1 = ay
	goto aR
jp:
	P5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(P5)
	P6 = *(*int32)(unsafe.Add(a, uint32(e)))
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)+12))
	m.StepsLeft = b - 1
	P8 = m.T0[P7].(func(*base.Module, int32, int32, int32) int32)(m, e, d2+16, 8402873)
	a = m.M
	b = m.StepsLeft
	P9 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(P9)
	goto jq
cj:
	goto b
A:
	Qi = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Qi - 1 {
	case 0:
		goto la
	case 1:
		goto lb
	default:
	}
ai:
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4934(m, h3)
	a = m.M
	b = m.StepsLeft
	goto A
ju:
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Qh)
	a = m.M
	b = m.StepsLeft
	goto A
jt:
	h3 = d + 16
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Qc != 1 {
		goto ck
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Qd {
	case 0, 1:
		sm = h3
	default:
		goto ck
	case 7:
		goto lc
	}
ld:
	d4 = *(*int32)(unsafe.Add(a, uint32(sm)))
	m.StepsLeft = b - 1
	Fn4934(m, h3)
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto A
	}
	sn = *(*int32)(unsafe.Add(a, uint32(c)))
	Qg = *(*int32)(unsafe.Add(a, uint32(sn)+36))
	if Qg == d4 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(sn)+36)) = d4
	*(*int32)(unsafe.Add(a, uint32(d4-4))) = 9
	goto A
lc:
	Qe = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+120))
	sm = Qf + 20
	goto ld
lb:
	Qo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Qo != 0 {
		goto ai
	}
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Qp&1 == 0 {
		goto ai
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)))
	ss = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Qq == 1 {
		goto le
	}
	st = sr
lf:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = st
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Qs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Qs)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ss
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ai
la:
	Qj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Qj != 8 {
		goto ai
	}
	so = *(*int32)(unsafe.Add(a, uint32(c)))
	Qk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(Qk)))
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Ql == 1 {
		goto lg
	}
	sq = so
lh:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Qn = Fn7120(m, d+16, sq, h4)
	a = m.M
	b = m.StepsLeft
	goto cj
lg:
	if h4 != 0 {
		goto li
	}
	sp = 0
lj:
	*(*int32)(unsafe.Add(a, uint32(so)+36)) = sp
	Qm = *(*int32)(unsafe.Add(a, uint32(c)))
	sq = Qm
	goto lh
li:
	sp = h4 | 1
	goto lj
le:
	*(*int32)(unsafe.Add(a, uint32(sr)+36)) = ss
	Qr = *(*int32)(unsafe.Add(a, uint32(c)))
	st = Qr
	goto lf
hP:
	if h6 == 3 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = h5 & -4
	Qt = *(*int32)(unsafe.Add(a, uint32(e)))
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+16))
	m.StepsLeft = b - 1
	Qv = m.T0[Qu].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8409363)
	a = m.M
	b = m.StepsLeft
	Qw = *(*int32)(unsafe.Add(a, uint32(d)+120))
	su = Qw | 2
	goto hQ
lk:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	if sw == 3 {
		goto lk
	}
	h8 = h7 & -4
	QC = 0
	QD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h8)))))
	if QD&1 == QC {
		d6 = h8
		goto bF
	}
	QE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h8)))))
	d6 = QE & -8
	goto bF
hS:
	QG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h9)))))
	d5 = QG & -8
	goto hT
hU:
	QI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)))))
	sx = QI & -8
	goto hV
ll:
	sF = *(*int32)(unsafe.Add(a, uint32(sz)+28))
	ia = base.B2i32(sF == 0) | base.B2i32(sy != sF)
	goto bG
hW:
	QL = *(*int32)(unsafe.Add(a, uint32(l)+24))
	QM = *(*int32)(unsafe.Add(a, uint32(QL)+120))
	sy = *(*int32)(unsafe.Add(a, uint32(QM)+24))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if sz&3 == 0 {
		goto ll
	}
	ia = 1
	goto bG
ae:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
hX:
	QO = *(*int32)(unsafe.Add(a, uint32(e)))
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+48))
	m.StepsLeft = b - 1
	m.T0[QP].(func(*base.Module, int32, int32, int32, int32))(m, d+120, e, sv, 8409242)
	a = m.M
	b = m.StepsLeft
	sG = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if sG == 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn4921(m, sG, e)
	a = m.M
	b = m.StepsLeft
	goto bI
hY:
	if sH == 3 {
		goto hh
	}
	ic = ib & -4
	QR = 0
	QS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ic)))))
	if QS&1 == QR {
		ie = ic
		goto bH
	}
	QT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ic)))))
	ie = QT & -8
	goto bH
hZ:
	QV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(id)))))
	d7 = QV & -8
	goto h0
h1:
	QX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d7)))))
	sI = QX & -8
	goto h2
h3:
	Q2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+120))
	sJ = Q3 + 20
	goto h4
cl:
	Q9 = *(*int32)(unsafe.Add(a, uint32(sV)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+268))
	Ra = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	sW = *(*int32)(unsafe.Add(a, uint32(bT)+24))
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(p8))) = d9
	*(*uint8)(unsafe.Add(a, uint32(p8)+4)) = uint8(d9)
	Ip = 0
	*(*int64)(unsafe.Add(a, uint32(hm))) = Ip
	*(*int64)(unsafe.Add(a, uint32(hm)+8)) = Ip
	Rb = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	sX = 2
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = int32(uint32(Rb) >> (uint(sX) % 32))
	sY = bT + sW
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = sY + (Ra - sW)
	Rc = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = int32(uint32(Rc)>>(uint(sX)%32)) + 1
	io = d9
	sZ = d9
	ea = sY + Q9 + 4
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ea - 3
	ip = 1
	aX = ea + ip
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(ea-4))))
	s1 = int32(int64(int32(uint32(s0)>>(uint(ip)%32))<<(uint(io)%32)) | int64(sZ))
	if s0&ip != 0 {
		io = io + 7
		sZ = s1
		ea = aX
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = s1
	iq = aX - 3
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = iq
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX-4))))
	*(*uint8)(unsafe.Add(a, uint32(d)+155)) = uint8(s2)
	if s2 == 0 {
		goto ln
	}
	s3 = aX - 2
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = s3
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	*(*uint8)(unsafe.Add(a, uint32(d)+152)) = uint8(Rd)
	s4 = aX - 1
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = s4
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(s3))))
	*(*uint8)(unsafe.Add(a, uint32(d)+154)) = uint8(Re)
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(s4))))
	s5 = aX
	s6 = Rf
lo:
	*(*uint8)(unsafe.Add(a, uint32(d)+156)) = uint8(s6)
	s7 = 0
	is = s5
	it = s7
	s8 = s7
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = 1
	s9 = is + iu
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = s9
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	tb = int32(int64(int32(uint32(ta)>>(uint(iu)%32))<<(uint(it)%32)) | int64(s8))
	if ta&iu != 0 {
		is = s9
		it = it + 7
		s8 = tb
		goto lp
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = iv
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = iv
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = tb
	Rg = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(Rg)
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = iv
	z = d + 120
	iw = d + 264
	tc = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if tc != 0 {
		goto lq
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(z)+8))
	td = 31
	te = 5
	Rj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Rk = *(*int32)(unsafe.Add(a, uint32(z)+24))
	Rl = *(*int32)(unsafe.Add(a, uint32(z)))
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+20)))
	ix = Rl
	iy = Rm
	bU = Rk
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iy&1 != 0 {
		goto lr
	}
	if bU == int32(uint32(Rj+td)>>(uint(te)%32)) {
		goto ls
	}
lt:
	tf = 0
	tg = tf
	iz = ix
	iA = tf
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = 1
	iC = iz + iB
	*(*int32)(unsafe.Add(a, uint32(z))) = iC
	th = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	ec = int32(int64(int32(uint32(th)>>(uint(iB)%32))<<(uint(iA)%32)) | int64(tg))
	if th&iB != 0 {
		tg = ec
		iz = iC
		iA = iA + 7
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ec
	ti = bU + 1
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ti
	if ec == 0 {
		ix = iC
		bU = ti
		goto cm
	}
	iD = ec
	iE = iy
lv:
	tj = -2
	tk = 1
	tl = base.I32_clz(iD|tk) ^ 31
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = iD & base.I32_rotl(tj, tl)
	Rn = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = Rn&tj | iE
	Ro = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(iw))) = Ro<<8 | tl<<3 + iE - 256
	tq = tk
lw:
	if tq != 0 {
		goto cn
	}
lx:
	RD = m.G0
	eh = RD - 16
	m.G0 = eh
	RE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if RE == 7 {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = 0
	m.StepsLeft = b - 1
	RF = Fn4930(m, l, eh+12)
	a = m.M
	b = m.StepsLeft
	if RF != 0 {
		goto B
	}
	RG = *(*int32)(unsafe.Add(a, uint32(l)))
	iV = *(*int32)(unsafe.Add(a, uint32(RG)+12))
	tL = iV & 3
	if 2 <= uint32(tL) {
		goto lz
	}
	iW = iV & -4
	RK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iW)))))
	if RK&1 != 0 {
		goto lA
	}
	iX = iW
lB:
	RM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iX)))))
	if RM&1 != 0 {
		goto lC
	}
B:
	m.G0 = eh + 16
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+155)))
	if RO != 0 {
		goto hg
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bW
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bW
	ad = d + 120
	iY = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	*(*int32)(unsafe.Add(a, uint32(ad)+44)) = iY - 1
	bX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if iY == bW {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bX + 1
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	tS = 2
	tT = bX + tS
	*(*int32)(unsafe.Add(a, uint32(ad))) = tT
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	tU = int32(uint32(ei)>>(uint(tS)%32)) & 7
	tV = 31
	i2 = int32(uint32(tR|ei<<8)>>5) & tV
	tW = 3
	if uint32(ei) <= uint32(tV) {
		i6 = i2<<(uint(tW)%32) | tW
		goto co
	}
	if i2 == 31 {
		goto lE
	}
	t2 = i2
lF:
	t3 = t2 << 3
	if ei&224 == 32 {
		i6 = t3 | 5
		goto co
	}
	i6 = t3 | 7
co:
	*(*int32)(unsafe.Add(a, uint32(d+92))) = i6
	i7 = tR & 31
	t4 = 3
	if tU == 0 {
		jb = i7<<(uint(t4)%32) | t4
		goto cp
	}
	if i7 == 31 {
		goto lG
	}
	ua = i7
lH:
	ub = ua << 3
	if tU == 1 {
		jb = ub | 5
		goto cp
	}
	jb = ub | 7
cp:
	*(*int32)(unsafe.Add(a, uint32(d+88))) = jb
lI:
	if base.B2i32(iY != 0) == 0 {
		goto bB
	}
lJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+92))
	RQ = m.G0
	aZ = RQ - 32
	m.G0 = aZ
	jc = ej & 7
	if jc == 3 {
		goto lK
	}
	RU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if RU == 7 {
		goto lL
	}
	ud = l
lM:
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	switch jc - 5 {
	case 0:
		goto lN
	default:
	case 2:
		goto lO
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8615868
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8611635
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583952
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	aW = d8 + sL
	sN = int32(uint32(sM) >> 3)
	if sN == 1 {
		goto lP
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(az) < uint32(ii) {
		goto cr
	}
	ij = sN - 1
	sO = *(*int32)(unsafe.Add(a, uint32(aW+ij<<3)))
	if uint32(sO) < uint32(az) {
		goto cr
	}
	ik = base.I32_div_u_s((az-ii)*ij, sO-ii)
	sP = aW + ik<<3
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	if sQ == az {
		in = sP
		goto cs
	}
	if uint32(sQ) <= uint32(az) {
		goto lQ
	}
	im = ik
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if im == 0 {
		goto cq
	}
	sT = im - 1
	sU = aW + sT<<3
	Q8 = *(*int32)(unsafe.Add(a, uint32(sU)))
	if Q8 != az {
		im = sT
		goto lR
	}
	in = sU
cs:
	sV = in
	goto cl
lP:
	sV = aW
	goto cl
lQ:
	sR = ik
lS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = sR + 1
	if uint32(ij) < uint32(il) {
		goto cq
	}
	sS = aW + il<<3
	Q7 = *(*int32)(unsafe.Add(a, uint32(sS)))
	if Q7 != az {
		sR = il
		goto lS
	}
	in = sS
	goto cs
ln:
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+154)) = uint8(ir)
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(ir)
	s5 = iq
	s6 = ir
	goto lo
ls:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ed
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ed
	Rp = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(Rp)
	tm = ed
	iF = ix
	iG = ed
lT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = 1
	tn = iF + iH
	*(*int32)(unsafe.Add(a, uint32(z))) = tn
	to = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	tp = int32(int64(int32(uint32(to)>>(uint(iH)%32))<<(uint(iG)%32)) | int64(tm))
	if to&iH != 0 {
		tm = tp
		iF = tn
		iG = iG + 7
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = tp
	tq = 0
	goto lw
lq:
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+20)))
	iD = tc
	iE = Rh
	goto lv
lr:
	if bU != int32(uint32(Ri+td)>>(uint(te)%32)) {
		goto lt
	}
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = eb
	iy = eb
	bU = eb
	goto cm
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tr = *(*int32)(unsafe.Add(a, uint32(d)+264))
	ts = 1
	tt = int32(uint32(tr) >> (uint(ts) % 32))
	if tr&ts != 0 {
		goto lU
	}
	iI = bS + 16 + tt
lV:
	aY = *(*int32)(unsafe.Add(a, uint32(iI)))
	if aY == 0 {
		goto ct
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(aY&-1048576)))
	if Rq == 0 {
		goto lW
	}
	Rt = *(*int32)(unsafe.Add(a, uint32(aY-8)))
	tu = Rt & 3
lX:
	m.StepsLeft = b - 1
	tv = Fn3525(m, e, aY, tu, 8410016)
	a = m.M
	b = m.StepsLeft
	if aY == tv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = tv
ct:
	A = d + 120
	iJ = d + 264
	tw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if tw != 0 {
		goto lY
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	tx = 31
	ty = 5
	Rw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Rx = *(*int32)(unsafe.Add(a, uint32(A)+24))
	Ry = *(*int32)(unsafe.Add(a, uint32(A)))
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+20)))
	iK = Ry
	iL = Rz
	bV = Rx
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iL&1 != 0 {
		goto lZ
	}
	if bV == int32(uint32(Rw+tx)>>(uint(ty)%32)) {
		goto l0
	}
l1:
	tz = 0
	tA = tz
	iM = iK
	iN = tz
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = 1
	iP = iM + iO
	*(*int32)(unsafe.Add(a, uint32(A))) = iP
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	ef = int32(int64(int32(uint32(tB)>>(uint(iO)%32))<<(uint(iN)%32)) | int64(tA))
	if tB&iO != 0 {
		tA = ef
		iM = iP
		iN = iN + 7
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ef
	tC = bV + 1
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = tC
	if ef == 0 {
		iK = iP
		bV = tC
		goto cu
	}
	iQ = ef
	iR = iL
l3:
	tD = -2
	tE = 1
	tF = base.I32_clz(iQ|tE) ^ 31
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = iQ & base.I32_rotl(tD, tF)
	RA = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = RA&tD | iR
	RB = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = RB<<8 | tF<<3 + iR - 256
	tK = tE
l4:
	if tK != 0 {
		goto cn
	}
	goto lx
lU:
	iI = bS - tt
	goto lV
lW:
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(aY&-4096)+4)))
	Rs = *(*int32)(unsafe.Add(a, uint32(Rr<<2)+uint32(_consts[7])))
	tu = Rs
	goto lX
l0:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = eg
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eg
	RC = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(RC)
	tG = eg
	iS = iK
	iT = eg
l5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = 1
	tH = iS + iU
	*(*int32)(unsafe.Add(a, uint32(A))) = tH
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	tJ = int32(int64(int32(uint32(tI)>>(uint(iU)%32))<<(uint(iT)%32)) | int64(tG))
	if tI&iU != 0 {
		tG = tJ
		iS = tH
		iT = iT + 7
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = tJ
	tK = 0
	goto l4
lY:
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(A)+20)))
	iQ = tw
	iR = Ru
	goto l3
lZ:
	if bV != int32(uint32(Rv+tx)>>(uint(ty)%32)) {
		goto l1
	}
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ee
	iL = ee
	bV = ee
	goto cu
l6:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ly:
	goto B
lz:
	if tL == 3 {
		goto l6
	}
	tM = iV & -4
	RH = 0
	RI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tM)))))
	if RI&1 == RH {
		goto B
	}
	RJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tM)))))
	goto B
lA:
	RL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iW)))))
	iX = RL & -8
	goto lB
lC:
	RN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iX)))))
	goto B
lD:
	iZ = bX
	tN = bW
	i0 = bW
l7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = 1
	tO = iZ + i1
	*(*int32)(unsafe.Add(a, uint32(ad))) = tO
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	tQ = int32(int64(int32(uint32(tP)>>(uint(i1)%32))<<(uint(i0)%32)) | int64(tN))
	if tP&i1 != 0 {
		iZ = tO
		tN = tQ
		i0 = i0 + 7
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = tQ
	goto lI
lE:
	tX = 0
	i3 = tX
	tY = tX
	i4 = tT
l8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = 1
	tZ = i4 + i5
	*(*int32)(unsafe.Add(a, uint32(ad))) = tZ
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	t1 = int32(int64(int32(uint32(t0)>>(uint(i5)%32))<<(uint(i3)%32)) | int64(tY))
	if t0&i5 != 0 {
		i3 = i3 + 7
		tY = t1
		i4 = tZ
		goto l8
	}
	t2 = t1
	goto lF
lG:
	RP = *(*int32)(unsafe.Add(a, uint32(ad)))
	t5 = 0
	i8 = RP
	t6 = t5
	i9 = t5
l9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = 1
	t7 = i8 + ja
	*(*int32)(unsafe.Add(a, uint32(ad))) = t7
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	t9 = int32(int64(int32(uint32(t8)>>(uint(ja)%32))<<(uint(i9)%32)) | int64(t6))
	if t8&ja != 0 {
		i8 = t7
		t6 = t9
		i9 = i9 + 7
		goto l9
	}
	ua = t9
	goto lH
ma:
	ek = *(*int32)(unsafe.Add(a, uint32(d)+88))
	RY = m.G0
	a0 = RY - 32
	m.G0 = a0
	jf = ek & 7
	if jf == 3 {
		goto mb
	}
	R2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if R2 == 7 {
		goto mc
	}
	ui = l
md:
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	switch jf - 5 {
	case 0:
		goto me
	default:
	case 2:
		goto mf
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8615868
	base.Wasm_trap_unreachable()
	for {
	}
mg:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.G0 = aZ + 32
	goto ma
lK:
	m.StepsLeft = b - 1
	Fn4936(m, aZ+12, l)
	a = m.M
	b = m.StepsLeft
	jd = int32(uint32(ej)>>3) & 255
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+28)))
	if uc != 1 {
		goto mh
	}
	if jd == 0 {
		goto mi
	}
	m.StepsLeft = b - 1
	Fn10874(m, jd, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mi:
	RS = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	RT = *(*int32)(unsafe.Add(a, uint32(RS)))
	ug = RT
	goto cv
mj:
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if int32(uint32(RR)>>(uint(jd)%32))&1 == 0 {
		goto mg
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
mh:
	if uc == 2 {
		goto mj
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
lL:
	RV = *(*int32)(unsafe.Add(a, uint32(l)+24))
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+120))
	ud = RW + 20
	goto lM
cw:
	if jc == 5 {
		goto mk
	}
	uf = ue + je + 16
ml:
	RX = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = RX
	goto cv
lO:
	je = int32(uint32(ej) >> 3)
	goto cw
lN:
	je = int32(uint32(ej)>>3) & 536870908
	goto cw
mk:
	uf = ue - je
	goto ml
mm:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 8500798
	Iq = base.I64_extend_i32_u(ul) | base.I64_extend_i32_u(ug)<<32
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = Iq
	R6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+239)) = uint8(R6)
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = d + 239
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = d + 256
	m.StepsLeft = b - 1
	Fn3522(m, d+96, d+224, d+240)
	a = m.M
	b = m.StepsLeft
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	if R7 == 0 {
		goto aU
	}
	od = *(*int64)(unsafe.Add(a, uint32(d)+96))
	amR = *(*int64)(unsafe.Add(a, uint32(d)+224))
	if base.B2i32(od == amR)|base.B2i32(od == Iq) != 0 {
		goto aU
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ji = el & 7
	if ji == 3 {
		goto hc
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R8 == 7 {
		goto mn
	}
	um = l
mo:
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	switch ji - 5 {
	case 0:
		goto mp
	default:
	case 2:
		goto mq
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8615868
	base.Wasm_trap_unreachable()
	for {
	}
mr:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.G0 = a0 + 32
	goto mm
mb:
	m.StepsLeft = b - 1
	Fn4936(m, a0+12, l)
	a = m.M
	b = m.StepsLeft
	jg = int32(uint32(ek)>>3) & 255
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+28)))
	if uh != 1 {
		goto ms
	}
	if jg == 0 {
		goto mt
	}
	m.StepsLeft = b - 1
	Fn10874(m, jg, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mt:
	R0 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)))
	ul = R1
	goto cx
mu:
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if int32(uint32(RZ)>>(uint(jg)%32))&1 == 0 {
		goto mr
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ms:
	if uh == 2 {
		goto mu
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
mc:
	R3 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+120))
	ui = R4 + 20
	goto md
cy:
	if jf == 5 {
		goto mv
	}
	uk = uj + jh + 16
mw:
	R5 = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = R5
	goto cx
mf:
	jh = int32(uint32(ek) >> 3)
	goto cy
me:
	jh = int32(uint32(ek)>>3) & 536870908
	goto cy
mv:
	uk = uj - jh
	goto mw
aU:
	ae = d + 120
	jk = 0
	jl = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = jl - 1
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if jl == jk {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bY + 1
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	uu = 2
	uv = bY + uu
	*(*int32)(unsafe.Add(a, uint32(ae))) = uv
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+1)))
	uw = int32(uint32(em)>>(uint(uu)%32)) & 7
	ux = 31
	jp = int32(uint32(ut|em<<8)>>5) & ux
	uy = 3
	if uint32(em) <= uint32(ux) {
		jt = jp<<(uint(uy)%32) | uy
		goto cz
	}
	if jp == 31 {
		goto my
	}
	uE = jp
mz:
	uF = uE << 3
	if em&224 == 32 {
		jt = uF | 5
		goto cz
	}
	jt = uF | 7
cz:
	*(*int32)(unsafe.Add(a, uint32(d+92))) = jt
	ju = ut & 31
	uG = 3
	if uw == 0 {
		jy = ju<<(uint(uG)%32) | uG
		goto cA
	}
	if ju == 31 {
		goto mA
	}
	uM = ju
mB:
	uN = uM << 3
	if uw == 1 {
		jy = uN | 5
		goto cA
	}
	jy = uN | 7
cA:
	*(*int32)(unsafe.Add(a, uint32(d+88))) = jy
mC:
	if jl != 0 {
		goto lJ
	}
	goto bB
mn:
	R9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+120))
	um = Sa + 20
	goto mo
cB:
	if ji == 5 {
		goto mD
	}
	uo = jj + un + 16
mE:
	*(*uint32)(unsafe.Add(a, uint32(uo))) = uint32(od)
	goto aU
mq:
	jj = int32(uint32(el) >> 3)
	goto cB
mp:
	jj = int32(uint32(el)>>3) & 536870908
	goto cB
mD:
	uo = un - jj
	goto mE
mx:
	jm = bY
	up = jk
	jn = jk
mF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = 1
	uq = jm + jo
	*(*int32)(unsafe.Add(a, uint32(ae))) = uq
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	us = int32(int64(int32(uint32(ur)>>(uint(jo)%32))<<(uint(jn)%32)) | int64(up))
	if ur&jo != 0 {
		jm = uq
		up = us
		jn = jn + 7
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = us
	goto mC
my:
	uz = 0
	jq = uz
	uA = uz
	jr = uv
mG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = 1
	uB = jr + js
	*(*int32)(unsafe.Add(a, uint32(ae))) = uB
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(jr))))
	uD = int32(int64(int32(uint32(uC)>>(uint(js)%32))<<(uint(jq)%32)) | int64(uA))
	if uC&js != 0 {
		jq = jq + 7
		uA = uD
		jr = uB
		goto mG
	}
	uE = uD
	goto mz
mA:
	Sb = *(*int32)(unsafe.Add(a, uint32(ae)))
	uH = 0
	jv = Sb
	uI = uH
	jw = uH
mH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = 1
	uJ = jv + jx
	*(*int32)(unsafe.Add(a, uint32(ae))) = uJ
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	uL = int32(int64(int32(uint32(uK)>>(uint(jx)%32))<<(uint(jw)%32)) | int64(uI))
	if uK&jx != 0 {
		jv = uJ
		uI = uL
		jw = jw + 7
		goto mH
	}
	uM = uL
	goto mB
cC:
	goto b
C:
	Sm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Sm - 1 {
	case 0:
		goto mI
	case 1:
		goto mJ
	default:
	}
aj:
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn4934(m, jz)
	a = m.M
	b = m.StepsLeft
	goto C
hN:
	Sl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Sl)
	a = m.M
	b = m.StepsLeft
	goto C
hM:
	jz = d + 16
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Sg != 1 {
		goto cD
	}
	Sh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Sh {
	case 0, 1:
		uO = jz
	default:
		goto cD
	case 7:
		goto mK
	}
mL:
	eo = *(*int32)(unsafe.Add(a, uint32(uO)))
	m.StepsLeft = b - 1
	Fn4934(m, jz)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		goto C
	}
	uP = *(*int32)(unsafe.Add(a, uint32(c)))
	Sk = *(*int32)(unsafe.Add(a, uint32(uP)+36))
	if Sk == eo {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(uP)+36)) = eo
	*(*int32)(unsafe.Add(a, uint32(eo-4))) = 9
	goto C
mK:
	Si = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+120))
	uO = Sj + 20
	goto mL
mJ:
	Ss = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Ss != 0 {
		goto aj
	}
	St = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if St&1 == 0 {
		goto aj
	}
	uT = *(*int32)(unsafe.Add(a, uint32(c)))
	uU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Su = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Su == 1 {
		goto mM
	}
	uV = uT
mN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = uV
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Sw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Sw)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = uU
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto aj
mI:
	Sn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Sn != 8 {
		goto aj
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(c)))
	So = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(So)))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Sp == 1 {
		goto mO
	}
	uS = uQ
mP:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Sr = Fn7120(m, d+16, uS, jA)
	a = m.M
	b = m.StepsLeft
	goto cC
mO:
	if jA != 0 {
		goto mQ
	}
	uR = 0
mR:
	*(*int32)(unsafe.Add(a, uint32(uQ)+36)) = uR
	Sq = *(*int32)(unsafe.Add(a, uint32(c)))
	uS = Sq
	goto mP
mQ:
	uR = jA | 1
	goto mR
mM:
	*(*int32)(unsafe.Add(a, uint32(uT)+36)) = uU
	Sv = *(*int32)(unsafe.Add(a, uint32(c)))
	uV = Sv
	goto mN
hG:
	if jC == 3 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = jB & -4
	Sx = *(*int32)(unsafe.Add(a, uint32(e)))
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)+16))
	m.StepsLeft = b - 1
	Sz = m.T0[Sy].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8409363)
	a = m.M
	b = m.StepsLeft
	SA = *(*int32)(unsafe.Add(a, uint32(d)+120))
	uX = SA | 2
	goto hH
hI:
	SG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+120))
	uY = SH + 20
	goto hJ
mS:
	S5 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	S6 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	jH = S5
	jI = S6
mT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(jI) < uint32(jH) {
		goto cE
	}
	vf = jH
	vg = jI
mU:
	TM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	TN = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if uint32(TM) < uint32(TN) {
		goto mV
	}
	TP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch TP - 1 {
	case 0:
		goto mW
	case 1:
		goto mX
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	SN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+120))
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+28))
	SQ = *(*int32)(unsafe.Add(a, uint32(uZ)+28))
	m.StepsLeft = b - 1
	u0 = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	SR = *(*int32)(unsafe.Add(a, uint32(u0)+36))
	SS = *(*int32)(unsafe.Add(a, uint32(u0)+32))
	m.StepsLeft = b - 1
	u1 = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	ST = *(*int32)(unsafe.Add(a, uint32(u1)+32))
	SU = *(*int32)(unsafe.Add(a, uint32(u1)+28))
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = u2
	jD = uZ + SQ
	*(*int32)(unsafe.Add(a, uint32(B))) = SP + jD
	eq = jD + (ST - SU)
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = eq + (SR - SS)
	if jD != 0 {
		goto mY
	}
mZ:
	m.StepsLeft = b - 1
	u6 = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	SW = *(*int32)(unsafe.Add(a, uint32(u6)+36))
	m.StepsLeft = b - 1
	u7 = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	SX = *(*int32)(unsafe.Add(a, uint32(u7)+40))
	SY = *(*int32)(unsafe.Add(a, uint32(u7)+36))
	m.StepsLeft = b - 1
	Fn4699(m, d+160, B, u6+SW, SX-SY)
	a = m.M
	b = m.StepsLeft
	SZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if SZ == 7 {
		goto m0
	}
	u8 = l
m1:
	S2 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = SK
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = S2
	m.StepsLeft = b - 1
	S3 = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = S3
	m.G0 = ep + 16
	goto mS
mY:
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8463534, 0)
	a = m.M
	b = m.StepsLeft
	SV = *(*int32)(unsafe.Add(a, uint32(B)))
	jE = SV
	jF = u2
	Ir = 0
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = 1
	u3 = jE + jG
	*(*int32)(unsafe.Add(a, uint32(B))) = u3
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	oe = base.I64_extend_i32_u(int32(uint32(u4)>>(uint(jG)%32)))<<(uint(base.I64_extend_i32_u(jF))%64) | Ir
	if u4&jG != 0 {
		jE = u3
		jF = jF + 7
		Ir = oe
		goto m2
	}
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = int64(uint64(oe) >> 6)
	u5 = base.I32_wrap_i64(oe) & 63
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(u5)
	*(*int32)(unsafe.Add(a, uint32(ep))) = u5
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8406582, ep)
	a = m.M
	b = m.StepsLeft
	goto mZ
m0:
	S0 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)+120))
	u8 = S1 + 20
	goto m1
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = d + 224
	m.StepsLeft = b - 1
	Fn4698(m, jJ, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S7 = Fn4941(m, B, jJ, 1)
	a = m.M
	b = m.StepsLeft
	if S7 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	gH = Fn4943(m, B, jJ, 1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = gH
	if uint64(gH) < 18446743571198377984 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = 8496563
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = gH
	S8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(S8)
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = d + 92
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = d + 264
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = d + 268
	m.StepsLeft = b - 1
	Fn3522(m, d+96, d+256, d+240)
	a = m.M
	b = m.StepsLeft
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	if S9 == 0 {
		goto cF
	}
	Is = *(*int64)(unsafe.Add(a, uint32(d)+96))
	amS = *(*int64)(unsafe.Add(a, uint32(d)+256))
	if Is == amS {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = Is
cF:
	of = *(*int64)(unsafe.Add(a, uint32(d)+216))
	if gH == of {
		goto i
	}
	Ta = *(*int32)(unsafe.Add(a, uint32(d)+224))
	switch Ta & 383 {
	case 0:
		goto m3
	case 1, 2, 3, 4, 5, 12, 13, 14, 15, 48, 49, 50, 51, 52:
		goto m4
	case 6, 8, 16:
		goto gH
	case 7, 9:
		goto m5
	case 10:
		goto m6
	case 11:
		goto m7
	default:
	case 32:
		goto m8
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8608734
	base.Wasm_trap_unreachable()
	for {
	}
m9:
	vf = ve
	vg = vd
	goto mU
i:
	vd = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ve = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(vd) < uint32(ve) {
		goto cE
	}
	goto m9
m5:
	TK = *(*int32)(unsafe.Add(a, uint32(d)+196))
	TL = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*uint32)(unsafe.Add(a, uint32(TK-TL))) = uint32(of)
	goto i
m7:
	vb = *(*int32)(unsafe.Add(a, uint32(d)+232))
	jN = *(*int32)(unsafe.Add(a, uint32(d)+204))
	Tu = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	vc = *(*int32)(unsafe.Add(a, uint32(jN)))
	if uint32(int32(uint32(Tu-vc)>>3)) <= uint32(vb) {
		goto g9
	}
	b2 = jN + vc + vb<<3
	Tv = m.G0
	a2 = Tv - 16
	m.G0 = a2
	bA = *(*int64)(unsafe.Add(a, uint32(b2)))
	if uint64(bA) < 18446743571198377984 {
		goto D
	}
	b3 = base.I32_wrap_i64(bA)
	es = b3 & -1048576
	Tw = *(*int32)(unsafe.Add(a, uint32(es)))
	if Tw != 0 {
		goto D
	}
	jO = *(*int32)(unsafe.Add(a, uint32(es)+32))
	Tx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jO)+8))))
	if Tx == 0 {
		goto D
	}
	Ty = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(es+int32(uint32(b3)>>6)&16380-192)))))
	if int32(uint32(Ty)>>(uint(int32(uint32(b3)>>3))%32))&1 != 0 {
		goto D
	}
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+16)))
	if Tz == 1 {
		goto na
	}
nb:
	TE = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	TF = int32(*(*uint8)(unsafe.Add(a, uint32(b3&-4096)+4)))
	TG = *(*int32)(unsafe.Add(a, uint32(TF<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, TE, b3, TG)
	a = m.M
	b = m.StepsLeft
D:
	oh = *(*int64)(unsafe.Add(a, uint32(d+216)))
	*(*int64)(unsafe.Add(a, uint32(b2))) = oh
	if uint64(oh) < 18446743571198377984 {
		goto cG
	}
	jP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(oh)&-1048576)))
	if jP == 0 {
		goto cG
	}
	if 18446743571198377984 <= uint64(bA) {
		goto nc
	}
nd:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b2
	m.StepsLeft = b - 1
	Fn1422(m, jP, jP, a2+8, 19)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = a2 + 16
	goto i
m6:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8611183
	base.Wasm_trap_unreachable()
	for {
	}
m8:
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if Tr&252 != 12 {
		goto ha
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Tt = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*uint32)(unsafe.Add(a, uint32(Ts-Tt))) = uint32(of)
	goto i
m4:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598233
	base.Wasm_trap_unreachable()
	for {
	}
m3:
	u9 = *(*int32)(unsafe.Add(a, uint32(d)+228))
	jK = *(*int32)(unsafe.Add(a, uint32(d)+204))
	Tb = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	va = *(*int32)(unsafe.Add(a, uint32(jK)))
	if uint32(int32(uint32(Tb-va)>>3)) <= uint32(u9) {
		goto hb
	}
	bZ = jK + va + u9<<3
	Tc = m.G0
	a1 = Tc - 16
	m.G0 = a1
	bz = *(*int64)(unsafe.Add(a, uint32(bZ)))
	if uint64(bz) < 18446743571198377984 {
		goto E
	}
	b0 = base.I32_wrap_i64(bz)
	er = b0 & -1048576
	Td = *(*int32)(unsafe.Add(a, uint32(er)))
	if Td != 0 {
		goto E
	}
	jL = *(*int32)(unsafe.Add(a, uint32(er)+32))
	Te = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jL)+8))))
	if Te == 0 {
		goto E
	}
	Tf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(er+int32(uint32(b0)>>6)&16380-192)))))
	if int32(uint32(Tf)>>(uint(int32(uint32(b0)>>3))%32))&1 != 0 {
		goto E
	}
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+16)))
	if Tg == 1 {
		goto ne
	}
nf:
	Tl = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(b0&-4096)+4)))
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Tl, b0, Tn)
	a = m.M
	b = m.StepsLeft
E:
	og = *(*int64)(unsafe.Add(a, uint32(d+216)))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = og
	if uint64(og) < 18446743571198377984 {
		goto cH
	}
	jM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(og)&-1048576)))
	if jM == 0 {
		goto cH
	}
	if 18446743571198377984 <= uint64(bz) {
		goto ng
	}
nh:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bZ
	m.StepsLeft = b - 1
	Fn1422(m, jM, jM, a1+8, 19)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = a1 + 16
	goto i
ne:
	Th = *(*int32)(unsafe.Add(a, uint32(er)+4))
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)+68))
	Tj = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(Tj+172)))
	if Ti != Tk {
		goto E
	}
	goto nf
cH:
	if uint64(bz) < 18446743571198377984 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bz)&-1048576)))
	if b1 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bZ
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+273)))
	if Tp != 1 {
		goto o
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(b1)+28))
	if bZ == Tq {
		goto ni
	}
	m.StepsLeft = b - 1
	Fn1413(m, b1, a1+12)
	a = m.M
	b = m.StepsLeft
	goto o
ng:
	To = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bz)&-1048576)))
	if To != 0 {
		goto o
	}
	goto nh
ni:
	*(*int32)(unsafe.Add(a, uint32(b1)+28)) = 0
	goto o
na:
	TA = *(*int32)(unsafe.Add(a, uint32(es)+4))
	TB = *(*int32)(unsafe.Add(a, uint32(TA)+68))
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC+172)))
	if TB != TD {
		goto D
	}
	goto nb
cG:
	if uint64(bA) < 18446743571198377984 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bA)&-1048576)))
	if b4 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b2
	TI = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+273)))
	if TI != 1 {
		goto n
	}
	TJ = *(*int32)(unsafe.Add(a, uint32(b4)+28))
	if b2 == TJ {
		goto nj
	}
	m.StepsLeft = b - 1
	Fn1413(m, b4, a2+12)
	a = m.M
	b = m.StepsLeft
	goto n
nc:
	TH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bA)&-1048576)))
	if TH != 0 {
		goto n
	}
	goto nd
nj:
	*(*int32)(unsafe.Add(a, uint32(b4)+28)) = 0
	goto n
mV:
	if vf != vg {
		goto g8
	}
	m.StepsLeft = b - 1
	vh = Fn4375(m, hm, d+176)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = vh
	vi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = vi
	TO = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = TO + 1
	jH = vh
	jI = vi
	goto mT
cI:
	goto b
F:
	TW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch TW - 1 {
	case 0:
		goto nk
	case 1:
		goto nl
	default:
	}
ak:
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4934(m, jQ)
	a = m.M
	b = m.StepsLeft
	goto F
mX:
	TV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, TV)
	a = m.M
	b = m.StepsLeft
	goto F
mW:
	jQ = d + 16
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if TQ != 1 {
		goto cJ
	}
	TR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch TR {
	case 0, 1:
		vj = jQ
	default:
		goto cJ
	case 7:
		goto nm
	}
nn:
	et = *(*int32)(unsafe.Add(a, uint32(vj)))
	m.StepsLeft = b - 1
	Fn4934(m, jQ)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto F
	}
	vk = *(*int32)(unsafe.Add(a, uint32(c)))
	TU = *(*int32)(unsafe.Add(a, uint32(vk)+36))
	if TU == et {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(vk)+36)) = et
	*(*int32)(unsafe.Add(a, uint32(et-4))) = 9
	goto F
nm:
	TS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+120))
	vj = TT + 20
	goto nn
nl:
	T3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if T3 != 0 {
		goto ak
	}
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if T4&1 == 0 {
		goto ak
	}
	vo = *(*int32)(unsafe.Add(a, uint32(c)))
	vp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if T5 == 1 {
		goto no
	}
	vq = vo
np:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = vq
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	T7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(T7)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = vp
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ak
nk:
	TX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if TX != 8 {
		goto ak
	}
	vl = *(*int32)(unsafe.Add(a, uint32(c)))
	TY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(TY)))
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if TZ == 1 {
		goto nq
	}
	vn = vl
nr:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	T2 = Fn7120(m, d+16, vn, jR)
	a = m.M
	b = m.StepsLeft
	goto cI
nq:
	if jR != 0 {
		goto ns
	}
	vm = 0
nt:
	*(*int32)(unsafe.Add(a, uint32(vl)+36)) = vm
	T1 = *(*int32)(unsafe.Add(a, uint32(c)))
	vn = T1
	goto nr
ns:
	vm = jR | 1
	goto nt
no:
	*(*int32)(unsafe.Add(a, uint32(vo)+36)) = vp
	T6 = *(*int32)(unsafe.Add(a, uint32(c)))
	vq = T6
	goto np
hB:
	if jU == 3 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = jT & -4
	T8 = *(*int32)(unsafe.Add(a, uint32(e)))
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)+16))
	m.StepsLeft = b - 1
	Ua = m.T0[T9].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8409363)
	a = m.M
	b = m.StepsLeft
	Ub = *(*int32)(unsafe.Add(a, uint32(d)+120))
	vr = Ub | 2
	goto hC
cK:
	goto b
G:
	Un = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Un - 1 {
	case 0:
		goto nu
	case 1:
		goto nv
	default:
	}
al:
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn4934(m, jV)
	a = m.M
	b = m.StepsLeft
	goto G
hE:
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Um)
	a = m.M
	b = m.StepsLeft
	goto G
hD:
	jV = d + 16
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Uh != 1 {
		goto cL
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Ui {
	case 0, 1:
		vs = jV
	default:
		goto cL
	case 7:
		goto nw
	}
nx:
	eu = *(*int32)(unsafe.Add(a, uint32(vs)))
	m.StepsLeft = b - 1
	Fn4934(m, jV)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto G
	}
	vt = *(*int32)(unsafe.Add(a, uint32(c)))
	Ul = *(*int32)(unsafe.Add(a, uint32(vt)+36))
	if Ul == eu {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(vt)+36)) = eu
	*(*int32)(unsafe.Add(a, uint32(eu-4))) = 9
	goto G
nw:
	Uj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+120))
	vs = Uk + 20
	goto nx
nv:
	Ut = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Ut != 0 {
		goto al
	}
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Uu&1 == 0 {
		goto al
	}
	vx = *(*int32)(unsafe.Add(a, uint32(c)))
	vy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Uv == 1 {
		goto ny
	}
	vz = vx
nz:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = vz
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Ux = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Ux)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = vy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto al
nu:
	Uo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Uo != 8 {
		goto al
	}
	vu = *(*int32)(unsafe.Add(a, uint32(c)))
	Up = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(Up)))
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Uq == 1 {
		goto nA
	}
	vw = vu
nB:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Us = Fn7120(m, d+16, vw, jW)
	a = m.M
	b = m.StepsLeft
	goto cK
nA:
	if jW != 0 {
		goto nC
	}
	vv = 0
nD:
	*(*int32)(unsafe.Add(a, uint32(vu)+36)) = vv
	Ur = *(*int32)(unsafe.Add(a, uint32(c)))
	vw = Ur
	goto nB
nC:
	vv = jW | 1
	goto nD
ny:
	*(*int32)(unsafe.Add(a, uint32(vx)+36)) = vy
	Uw = *(*int32)(unsafe.Add(a, uint32(c)))
	vz = Uw
	goto nz
hw:
	if jY == 3 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = jX & -4
	Uy = *(*int32)(unsafe.Add(a, uint32(e)))
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+16))
	m.StepsLeft = b - 1
	UA = m.T0[Uz].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8409363)
	a = m.M
	b = m.StepsLeft
	UB = *(*int32)(unsafe.Add(a, uint32(d)+120))
	vA = UB | 2
	goto hx
cM:
	goto b
H:
	UQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch UQ - 1 {
	case 0:
		goto nE
	case 1:
		goto nF
	default:
	}
am:
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn4934(m, jZ)
	a = m.M
	b = m.StepsLeft
	goto H
hz:
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, UP)
	a = m.M
	b = m.StepsLeft
	goto H
hy:
	jZ = d + 16
	UK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if UK != 1 {
		goto cN
	}
	UL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch UL {
	case 0, 1:
		vD = jZ
	default:
		goto cN
	case 7:
		goto nG
	}
nH:
	ev = *(*int32)(unsafe.Add(a, uint32(vD)))
	m.StepsLeft = b - 1
	Fn4934(m, jZ)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto H
	}
	vE = *(*int32)(unsafe.Add(a, uint32(c)))
	UO = *(*int32)(unsafe.Add(a, uint32(vE)+36))
	if UO == ev {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(vE)+36)) = ev
	*(*int32)(unsafe.Add(a, uint32(ev-4))) = 9
	goto H
nG:
	UM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+120))
	vD = UN + 20
	goto nH
nF:
	UW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if UW != 0 {
		goto am
	}
	UX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if UX&1 == 0 {
		goto am
	}
	vI = *(*int32)(unsafe.Add(a, uint32(c)))
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	UY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if UY == 1 {
		goto nI
	}
	vK = vI
nJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = vK
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	U0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U0)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = vJ
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto am
nE:
	UR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if UR != 8 {
		goto am
	}
	vF = *(*int32)(unsafe.Add(a, uint32(c)))
	US = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(US)))
	UT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if UT == 1 {
		goto nK
	}
	vH = vF
nL:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	UV = Fn7120(m, d+16, vH, j0)
	a = m.M
	b = m.StepsLeft
	goto cM
nK:
	if j0 != 0 {
		goto nM
	}
	vG = 0
nN:
	*(*int32)(unsafe.Add(a, uint32(vF)+36)) = vG
	UU = *(*int32)(unsafe.Add(a, uint32(c)))
	vH = UU
	goto nL
nM:
	vG = j0 | 1
	goto nN
nI:
	*(*int32)(unsafe.Add(a, uint32(vI)+36)) = vJ
	UZ = *(*int32)(unsafe.Add(a, uint32(c)))
	vK = UZ
	goto nJ
hr:
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch U6 - 1 {
	case 0:
		goto nO
	case 1:
		goto nP
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	goto b
I:
	Vd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Vd - 1 {
	case 0:
		goto nQ
	case 1:
		goto nR
	default:
	}
an:
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4934(m, j2)
	a = m.M
	b = m.StepsLeft
	goto I
nP:
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Vc)
	a = m.M
	b = m.StepsLeft
	goto I
nO:
	j2 = d + 16
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if U7 != 1 {
		goto cP
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch U8 {
	case 0, 1:
		vM = j2
	default:
		goto cP
	case 7:
		goto nS
	}
nT:
	ew = *(*int32)(unsafe.Add(a, uint32(vM)))
	m.StepsLeft = b - 1
	Fn4934(m, j2)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		goto I
	}
	vN = *(*int32)(unsafe.Add(a, uint32(c)))
	Vb = *(*int32)(unsafe.Add(a, uint32(vN)+36))
	if Vb == ew {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(vN)+36)) = ew
	*(*int32)(unsafe.Add(a, uint32(ew-4))) = 9
	goto I
nS:
	U9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Va = *(*int32)(unsafe.Add(a, uint32(U9)+120))
	vM = Va + 20
	goto nT
nR:
	Vj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Vj != 0 {
		goto an
	}
	Vk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Vk&1 == 0 {
		goto an
	}
	vR = *(*int32)(unsafe.Add(a, uint32(c)))
	vS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Vl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Vl == 1 {
		goto nU
	}
	vT = vR
nV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = vT
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Vn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Vn)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = vS
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto an
nQ:
	Ve = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Ve != 8 {
		goto an
	}
	vO = *(*int32)(unsafe.Add(a, uint32(c)))
	Vf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(Vf)))
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Vg == 1 {
		goto nW
	}
	vQ = vO
nX:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Vi = Fn7120(m, d+16, vQ, j3)
	a = m.M
	b = m.StepsLeft
	goto cO
nW:
	if j3 != 0 {
		goto nY
	}
	vP = 0
nZ:
	*(*int32)(unsafe.Add(a, uint32(vO)+36)) = vP
	Vh = *(*int32)(unsafe.Add(a, uint32(c)))
	vQ = Vh
	goto nX
nY:
	vP = j3 | 1
	goto nZ
nU:
	*(*int32)(unsafe.Add(a, uint32(vR)+36)) = vS
	Vm = *(*int32)(unsafe.Add(a, uint32(c)))
	vT = Vm
	goto nV
cQ:
	goto b
J:
	Vz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Vz - 1 {
	case 0:
		goto n0
	case 1:
		goto n1
	default:
	}
ao:
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn4934(m, j4)
	a = m.M
	b = m.StepsLeft
	goto J
hu:
	Vy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Vy)
	a = m.M
	b = m.StepsLeft
	goto J
ht:
	j4 = d + 16
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Vt != 1 {
		goto cR
	}
	Vu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Vu {
	case 0, 1:
		vW = j4
	default:
		goto cR
	case 7:
		goto n2
	}
n3:
	ey = *(*int32)(unsafe.Add(a, uint32(vW)))
	m.StepsLeft = b - 1
	Fn4934(m, j4)
	a = m.M
	b = m.StepsLeft
	if ey == 0 {
		goto J
	}
	vX = *(*int32)(unsafe.Add(a, uint32(c)))
	Vx = *(*int32)(unsafe.Add(a, uint32(vX)+36))
	if Vx == ey {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(vX)+36)) = ey
	*(*int32)(unsafe.Add(a, uint32(ey-4))) = 9
	goto J
n2:
	Vv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)+120))
	vW = Vw + 20
	goto n3
n1:
	VF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if VF != 0 {
		goto ao
	}
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if VG&1 == 0 {
		goto ao
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(c)))
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if VH == 1 {
		goto n4
	}
	v3 = v1
n5:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v3
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	VJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(VJ)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ao
n0:
	VA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if VA != 8 {
		goto ao
	}
	vY = *(*int32)(unsafe.Add(a, uint32(c)))
	VB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(VB)))
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if VC == 1 {
		goto n6
	}
	v0 = vY
n7:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	VE = Fn7120(m, d+16, v0, j5)
	a = m.M
	b = m.StepsLeft
	goto cQ
n6:
	if j5 != 0 {
		goto n8
	}
	vZ = 0
n9:
	*(*int32)(unsafe.Add(a, uint32(vY)+36)) = vZ
	VD = *(*int32)(unsafe.Add(a, uint32(c)))
	v0 = VD
	goto n7
n8:
	vZ = j5 | 1
	goto n9
n4:
	*(*int32)(unsafe.Add(a, uint32(v1)+36)) = v2
	VI = *(*int32)(unsafe.Add(a, uint32(c)))
	v3 = VI
	goto n5
hj:
	v6 = 2
	if v4&255 != v6 {
		goto oa
	}
	v7 = v6
ob:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	v8 = v7
	goto hk
oa:
	VK = *(*int32)(unsafe.Add(a, uint32(v5)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = VK
	VL = *(*int32)(unsafe.Add(a, uint32(e)))
	VM = *(*int32)(unsafe.Add(a, uint32(VL)+12))
	m.StepsLeft = b - 1
	VN = m.T0[VM].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8520619)
	a = m.M
	b = m.StepsLeft
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	v7 = VO
	goto ob
hl:
	VP = *(*int32)(unsafe.Add(a, uint32(v9)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = VP
	VQ = *(*int32)(unsafe.Add(a, uint32(e)))
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+12))
	m.StepsLeft = b - 1
	VS = m.T0[VR].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8520647)
	a = m.M
	b = m.StepsLeft
	goto hm
cS:
	if wu&1073741824 == 0 {
		goto l
	}
	wv = eG - 8
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	if ww&32 != 0 {
		goto oc
	}
	wB = ww
od:
	if wB&16 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = 8538512
	wC = eG - 24
	amV = *(*int64)(unsafe.Add(a, uint32(wC)))
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = amV
	Wp = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(Wp)
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = W + -17
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = W + -8
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W + -4
	m.StepsLeft = b - 1
	Fn3522(m, W+-40, W+-16, W+-52)
	a = m.M
	b = m.StepsLeft
	Wq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	if Wq == 0 {
		goto l
	}
	Iu = *(*int64)(unsafe.Add(a, uint32(y)+24))
	amW = *(*int64)(unsafe.Add(a, uint32(y)+48))
	if Iu == amW {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(wC))) = Iu
	goto l
oe:
	We = m.G0
	eJ = We - 16
	m.G0 = eJ
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b7
	m.StepsLeft = b - 1
	Wf = Fn10873(m, 8584077, eJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = Wf
	base.Wasm_trap_unreachable()
	for {
	}
of:
	VY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ez)+280)), base.Ui32(int32(1))))
	b8 = 0
	VZ = *(*int32)(unsafe.Add(a, uint32(a3)+924))
	if VZ == b8 {
		goto og
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+920))
	wb = -2
	V0 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	j9 = b6 - V0
	wc = j9 * -1640531527
	if uint32(wc) <= 1 {
		goto oh
	}
	eD = wc & wb
oi:
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+912)))
	eE = int32(uint32(eD) >> (uint(wd) % 32))
	ka = *(*int32)(unsafe.Add(a, uint32(b9+eE<<2)))
	if ka == 0 {
		ca = b8
		goto ap
	}
	we = 32 - wd
	if b9 != 0 {
		goto oj
	}
	wf = 0
ok:
	kb = b9 + wf<<2
	if eD == ka&-2 {
		goto ol
	}
om:
	wg = -1
	wh = int32(int64(wg<<(uint(we)%32)) ^ int64(wg))
	wi = wh & (eE + 1)
	wj = *(*int32)(unsafe.Add(a, uint32(b9+wi<<2)))
	if wj == 0 {
		ca = b8
		goto ap
	}
	kc = 2
	eF = wi
	kd = wj
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eD == kd&-2 {
		goto oo
	}
op:
	wk = (kc + eF) & wh
	wl = *(*int32)(unsafe.Add(a, uint32(b9+wk<<2)))
	if wl != 0 {
		kc = kc + 1
		eF = wk
		kd = wl
		goto on
	}
	ca = b8
ap:
	cb = ca
oq:
	if cb == 0 {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc&262143 == 0 {
		wu = cc
		goto cS
	}
	wo = 0
	eH = eG + int32(uint32(cc)>>16)&16380 - cc<<2&1048572
	wp = cc
	ke = wo
	kf = wo
or:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V4 = *(*int32)(unsafe.Add(a, uint32(cb+4+int32(uint32(kf)>>2)&1073741820)))
	if int32(uint32(V4)>>(uint(ke&30)%32))&3 == 1 {
		goto os
	}
	eI = wp
ot:
	wt = kf + 1
	if uint32(wt) < uint32(eI&262143) {
		eH = eH + 4
		wp = eI
		ke = ke + 2
		kf = wt
		goto or
	}
	wu = eI
	goto cS
hn:
	VU = *(*int32)(unsafe.Add(a, uint32(wa)))
	j6 = eA
	eB = 0
ou:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(uint32(j6-eB)>>1) + eB
	if uint32(eA) <= uint32(b7) {
		goto oe
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(VU+b7<<2)))
	eC = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	VV = base.B2i32(uint32(b6) < uint32(eC))
	if VV == 0 {
		goto ov
	}
ow:
	if uint32(b6) < uint32(eC) {
		goto ox
	}
	j7 = j6
oy:
	if uint32(b6) < uint32(eC) {
		goto oz
	}
	j8 = b7 + 1
oA:
	if j7 != j8 {
		j6 = j7
		eB = j8
		goto ou
	}
	goto ho
ov:
	VW = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if uint32(b6) < uint32(eC+VW) {
		goto of
	}
	goto ow
ox:
	j7 = b7
	goto oy
oz:
	j8 = eB
	goto oA
og:
	cb = 0
	goto oq
oh:
	eD = wb
	goto oi
oj:
	wf = int32(1) << (uint(we) % 32)
	goto ok
cT:
	if uint32(wn) < 2 {
		ca = b8
		goto ap
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(kb+wm<<3)+4))
	ca = V3
	goto ap
ol:
	V1 = *(*int32)(unsafe.Add(a, uint32(kb+eE<<3)))
	if V1 == j9 {
		wm = eE
		wn = ka
		goto cT
	}
	goto om
oo:
	V2 = *(*int32)(unsafe.Add(a, uint32(kb+eF<<3)))
	if V2 == j9 {
		wm = eF
		wn = kd
		goto cT
	}
	goto op
os:
	a4 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if a4 == 0 {
		goto aV
	}
	wq = 1
	switch a4&(a4<<(uint(wq)%32)^-1)&3 - wq {
	case 0:
		goto aV
	case 1:
		goto oB
	case 2:
		goto aP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = a4
	V5 = *(*int32)(unsafe.Add(a, uint32(e)))
	V6 = *(*int32)(unsafe.Add(a, uint32(V5)+12))
	m.StepsLeft = b - 1
	V7 = m.T0[V6].(func(*base.Module, int32, int32, int32) int32)(m, e, W+-40, 8521622)
	a = m.M
	b = m.StepsLeft
	V8 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if V7 != 0 {
		goto oC
	}
	wr = 0
oD:
	kg = wr
oE:
	if a4 == kg {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kg
aV:
	Wd = *(*int32)(unsafe.Add(a, uint32(cb)))
	eI = Wd
	goto ot
oB:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = a4 & -4
	V9 = *(*int32)(unsafe.Add(a, uint32(e)))
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)+24))
	m.StepsLeft = b - 1
	Wb = m.T0[Wa].(func(*base.Module, int32, int32, int32) int32)(m, e, W+-40, 8521622)
	a = m.M
	b = m.StepsLeft
	Wc = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if Wb != 0 {
		goto oF
	}
	ws = 0
oG:
	kg = ws
	goto oE
oC:
	wr = V8
	goto oD
oF:
	ws = Wc | 2
	goto oG
oc:
	wx = eG - 32
	a5 = *(*int32)(unsafe.Add(a, uint32(wx)))
	if a5 == 0 {
		goto aW
	}
	wy = 1
	switch a5&(a5<<(uint(wy)%32)^-1)&3 - wy {
	case 0:
		goto aW
	case 1:
		goto oH
	case 2:
		goto aP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = a5
	Wg = *(*int32)(unsafe.Add(a, uint32(e)))
	Wh = *(*int32)(unsafe.Add(a, uint32(Wg)+12))
	m.StepsLeft = b - 1
	Wi = m.T0[Wh].(func(*base.Module, int32, int32, int32) int32)(m, e, W+-40, 8538037)
	a = m.M
	b = m.StepsLeft
	Wj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if Wi != 0 {
		goto oI
	}
	wz = 0
oJ:
	kh = wz
oK:
	if a5 == kh {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(wx))) = kh
aW:
	Wo = int32(*(*uint8)(unsafe.Add(a, uint32(wv))))
	wB = Wo
	goto od
oH:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = a5 & -4
	Wk = *(*int32)(unsafe.Add(a, uint32(e)))
	Wl = *(*int32)(unsafe.Add(a, uint32(Wk)+24))
	m.StepsLeft = b - 1
	Wm = m.T0[Wl].(func(*base.Module, int32, int32, int32) int32)(m, e, W+-40, 8538037)
	a = m.M
	b = m.StepsLeft
	Wn = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if Wm != 0 {
		goto oL
	}
	wA = 0
oM:
	kh = wA
	goto oK
oI:
	wz = Wj
	goto oJ
oL:
	wA = Wn | 2
	goto oM
oN:
	Wx = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if Wx == 2 {
		goto oO
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	m.StepsLeft = b - 1
	Ws = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	wF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if wF == 0 {
		goto oP
	}
	wJ = wF
oQ:
	m.StepsLeft = b - 1
	Fn4487(m, wD+-56, Ws, wJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
oP:
	m.StepsLeft = b - 1
	wG = Fn4935(m, l)
	a = m.M
	b = m.StepsLeft
	ki = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+44))
	kj = *(*int32)(unsafe.Add(a, uint32(wH)))
	if uint32(ki) < uint32(kj) {
		goto cU
	}
	Wt = *(*int32)(unsafe.Add(a, uint32(wH)+12))
	if uint32(kj+Wt) < uint32(ki) {
		goto cU
	}
	m.StepsLeft = b - 1
	wI = Fn4922(m, wG, ki-kj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = wI
	wJ = wI
	goto oQ
aQ:
	m.G0 = wE - -64
	goto oN
hf:
	Wv = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = Wv
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(Ww)
	amY = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = amY
	goto aQ
he:
	amX = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = amX
	goto aQ
oR:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
oO:
	Wy = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if int32(uint32(Wy)>>(uint(int32(uint32(el)>>3)&255)%32))&1 == 0 {
		goto oR
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	Wz = *(*int32)(unsafe.Add(a, uint32(d)+264))
	kk = wM
	wO = wN
	wP = Wz | 1
oS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = wP
	wQ = 0
	kl = wQ
	km = wO
	wR = wQ
oT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = 1
	eK = km + kn
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = eK
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	wT = int32(int64(int32(uint32(wS)>>(uint(kn)%32))<<(uint(kl)%32)) | int64(wR))
	if wS&kn != 0 {
		kl = kl + 7
		km = eK
		wR = wT
		goto oT
	}
	ko = 1
	wU = kk - ko
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = wU
	wV = wT<<(uint(ko)%32) | ko
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = wV
	if kk != 0 {
		kk = wU
		wO = eK
		wP = wV
		goto oS
	}
	wW = eK
	goto g1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WA = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = WA | 1
	w1 = 0
	WB = *(*int32)(unsafe.Add(a, uint32(d)+120))
	kt = w1
	ku = WB
	w2 = w1
oU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = 1
	w3 = ku + kv
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = w3
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kw = int32(int64(int32(uint32(w4)>>(uint(kv)%32))<<(uint(kt)%32)) | int64(w2))
	if w4&kv != 0 {
		kt = kt + 7
		ku = w3
		w2 = kw
		goto oU
	}
	w5 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = kw<<(uint(w5)%32) | w5
	w6 = bS - kw&2147483647
	a6 = *(*int32)(unsafe.Add(a, uint32(w6)))
	if a6 == 0 {
		goto aX
	}
	w7 = 1
	switch a6&(a6<<(uint(w7)%32)^-1)&3 - w7 {
	case 0:
		goto aX
	case 1:
		goto oV
	case 2:
		goto aP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a6
	WC = *(*int32)(unsafe.Add(a, uint32(e)))
	WD = *(*int32)(unsafe.Add(a, uint32(WC)+12))
	m.StepsLeft = b - 1
	WE = m.T0[WD].(func(*base.Module, int32, int32, int32) int32)(m, e, d+96, 8409995)
	a = m.M
	b = m.StepsLeft
	WF = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if WE != 0 {
		goto oW
	}
	w8 = 0
oX:
	kx = w8
oY:
	if a6 == kx {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w6))) = kx
aX:
	xa = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = xa - 1
	if xa != 0 {
		goto bC
	}
	goto g3
oV:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a6 & -4
	WG = *(*int32)(unsafe.Add(a, uint32(e)))
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+24))
	m.StepsLeft = b - 1
	WI = m.T0[WH].(func(*base.Module, int32, int32, int32) int32)(m, e, d+96, 8409995)
	a = m.M
	b = m.StepsLeft
	WJ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if WI != 0 {
		goto oZ
	}
	w9 = 0
o0:
	kx = w9
	goto oY
oW:
	w8 = WF
	goto oX
oZ:
	w9 = WJ | 2
	goto o0
cV:
	goto b
K:
	WR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch WR - 1 {
	case 0:
		goto o1
	case 1:
		goto o2
	default:
	}
aq:
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn4934(m, ky)
	a = m.M
	b = m.StepsLeft
	goto K
g5:
	WQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, WQ)
	a = m.M
	b = m.StepsLeft
	goto K
g4:
	ky = d + 16
	WL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if WL != 1 {
		goto cW
	}
	WM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch WM {
	case 0, 1:
		xb = ky
	default:
		goto cW
	case 7:
		goto o3
	}
o4:
	eL = *(*int32)(unsafe.Add(a, uint32(xb)))
	m.StepsLeft = b - 1
	Fn4934(m, ky)
	a = m.M
	b = m.StepsLeft
	if eL == 0 {
		goto K
	}
	xc = *(*int32)(unsafe.Add(a, uint32(c)))
	WP = *(*int32)(unsafe.Add(a, uint32(xc)+36))
	if WP == eL {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(xc)+36)) = eL
	*(*int32)(unsafe.Add(a, uint32(eL-4))) = 9
	goto K
o3:
	WN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+120))
	xb = WO + 20
	goto o4
o2:
	WX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if WX != 0 {
		goto aq
	}
	WY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if WY&1 == 0 {
		goto aq
	}
	xg = *(*int32)(unsafe.Add(a, uint32(c)))
	xh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	WZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if WZ == 1 {
		goto o5
	}
	xi = xg
o6:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = xi
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	W1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(W1)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = xh
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto aq
o1:
	WS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if WS != 8 {
		goto aq
	}
	xd = *(*int32)(unsafe.Add(a, uint32(c)))
	WT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(WT)))
	WU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if WU == 1 {
		goto o7
	}
	xf = xd
o8:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	WW = Fn7120(m, d+16, xf, kz)
	a = m.M
	b = m.StepsLeft
	goto cV
o7:
	if kz != 0 {
		goto o9
	}
	xe = 0
pa:
	*(*int32)(unsafe.Add(a, uint32(xd)+36)) = xe
	WV = *(*int32)(unsafe.Add(a, uint32(c)))
	xf = WV
	goto o8
o9:
	xe = kz | 1
	goto pa
o5:
	*(*int32)(unsafe.Add(a, uint32(xg)+36)) = xh
	W0 = *(*int32)(unsafe.Add(a, uint32(c)))
	xi = W0
	goto o6
gZ:
	YR = *(*int32)(unsafe.Add(a, uint32(e)))
	YS = *(*int32)(unsafe.Add(a, uint32(YR)+32))
	m.StepsLeft = b - 1
	YT = m.T0[YS].(func(*base.Module, int32, int32, int32) int32)(m, e, q-8, 8407517)
	a = m.M
	b = m.StepsLeft
	YU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch YU - 1 {
	case 0:
		goto pb
	case 1:
		goto pc
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	xU = q - 8
	a7 = *(*int32)(unsafe.Add(a, uint32(xU)))
	if a7 == 0 {
		goto cX
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(a7&-1048576)))
	if Yv == 0 {
		goto pd
	}
	Yy = *(*int32)(unsafe.Add(a, uint32(a7-8)))
	xV = Yy & 3
pe:
	m.StepsLeft = b - 1
	xW = Fn3525(m, e, a7, xV, 8407517)
	a = m.M
	b = m.StepsLeft
	if a7 == xW {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW
cX:
	Yz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Yz - 1 {
	case 0:
		goto pf
	case 1:
		goto pg
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	X4 = m.G0
	an = X4 - 16
	m.G0 = an
	xI = q - 8
	eP = *(*int32)(unsafe.Add(a, uint32(xI)))
	switch eP & 7 {
	case 0:
		goto ph
	default:
	case 4:
		goto pi
	}
cY:
	m.G0 = an + 16
	Yd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Yd - 1 {
	case 0:
		goto pj
	case 1:
		goto pk
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	xz = q - 12
	aB = m.G0
	T = aB + -64
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = 8465725
	amZ = *(*int64)(unsafe.Add(a, uint32(xz)))
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = amZ
	XK = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+47)) = uint8(XK)
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aB + -17
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aB + -8
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aB + -4
	m.StepsLeft = b - 1
	Fn3522(m, aB+-40, aB+-16, aB+-52)
	a = m.M
	b = m.StepsLeft
	XL = int32(*(*uint8)(unsafe.Add(a, uint32(T)+32)))
	if XL == 0 {
		goto cZ
	}
	Iv = *(*int64)(unsafe.Add(a, uint32(T)+24))
	am0 = *(*int64)(unsafe.Add(a, uint32(T)+48))
	if Iv == am0 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(xz))) = Iv
cZ:
	m.G0 = T - -64
	XM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch XM - 1 {
	case 0:
		goto pl
	case 1:
		goto pm
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	Xp = *(*int32)(unsafe.Add(a, uint32(e)))
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+24))
	m.StepsLeft = b - 1
	Xr = m.T0[Xq].(func(*base.Module, int32, int32, int32) int32)(m, e, q-8, 8407517)
	a = m.M
	b = m.StepsLeft
	Xs = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Xs - 1 {
	case 0:
		goto pn
	case 1:
		goto po
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	W4 = *(*int32)(unsafe.Add(a, uint32(e)))
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+12))
	m.StepsLeft = b - 1
	W6 = m.T0[W5].(func(*base.Module, int32, int32, int32) int32)(m, e, q-8, 8407517)
	a = m.M
	b = m.StepsLeft
	W7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch W7 - 1 {
	case 0:
		goto pp
	case 1:
		goto pq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599294
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	goto b
L:
	Xe = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Xe - 1 {
	case 0:
		goto pr
	case 1:
		goto ps
	default:
	}
ar:
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4934(m, kA)
	a = m.M
	b = m.StepsLeft
	goto L
pq:
	Xd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Xd)
	a = m.M
	b = m.StepsLeft
	goto L
pp:
	kA = d + 16
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if W8 != 1 {
		goto c1
	}
	W9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch W9 {
	case 0, 1:
		xj = kA
	default:
		goto c1
	case 7:
		goto pt
	}
pu:
	eM = *(*int32)(unsafe.Add(a, uint32(xj)))
	m.StepsLeft = b - 1
	Fn4934(m, kA)
	a = m.M
	b = m.StepsLeft
	if eM == 0 {
		goto L
	}
	xk = *(*int32)(unsafe.Add(a, uint32(c)))
	Xc = *(*int32)(unsafe.Add(a, uint32(xk)+36))
	if Xc == eM {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(xk)+36)) = eM
	*(*int32)(unsafe.Add(a, uint32(eM-4))) = 9
	goto L
pt:
	Xa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)+120))
	xj = Xb + 20
	goto pu
ps:
	Xk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Xk != 0 {
		goto ar
	}
	Xl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Xl&1 == 0 {
		goto ar
	}
	xo = *(*int32)(unsafe.Add(a, uint32(c)))
	xp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Xm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Xm == 1 {
		goto pv
	}
	xq = xo
pw:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = xq
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Xo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Xo)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = xp
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ar
pr:
	Xf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Xf != 8 {
		goto ar
	}
	xl = *(*int32)(unsafe.Add(a, uint32(c)))
	Xg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(Xg)))
	Xh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Xh == 1 {
		goto px
	}
	xn = xl
py:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Xj = Fn7120(m, d+16, xn, kB)
	a = m.M
	b = m.StepsLeft
	goto c0
px:
	if kB != 0 {
		goto pz
	}
	xm = 0
pA:
	*(*int32)(unsafe.Add(a, uint32(xl)+36)) = xm
	Xi = *(*int32)(unsafe.Add(a, uint32(c)))
	xn = Xi
	goto py
pz:
	xm = kB | 1
	goto pA
pv:
	*(*int32)(unsafe.Add(a, uint32(xo)+36)) = xp
	Xn = *(*int32)(unsafe.Add(a, uint32(c)))
	xq = Xn
	goto pw
c2:
	goto b
M:
	Xz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Xz - 1 {
	case 0:
		goto pB
	case 1:
		goto pC
	default:
	}
as:
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn4934(m, kC)
	a = m.M
	b = m.StepsLeft
	goto M
po:
	Xy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Xy)
	a = m.M
	b = m.StepsLeft
	goto M
pn:
	kC = d + 16
	Xt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Xt != 1 {
		goto c3
	}
	Xu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Xu {
	case 0, 1:
		xr = kC
	default:
		goto c3
	case 7:
		goto pD
	}
pE:
	eN = *(*int32)(unsafe.Add(a, uint32(xr)))
	m.StepsLeft = b - 1
	Fn4934(m, kC)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		goto M
	}
	xs = *(*int32)(unsafe.Add(a, uint32(c)))
	Xx = *(*int32)(unsafe.Add(a, uint32(xs)+36))
	if Xx == eN {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(xs)+36)) = eN
	*(*int32)(unsafe.Add(a, uint32(eN-4))) = 9
	goto M
pD:
	Xv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Xw = *(*int32)(unsafe.Add(a, uint32(Xv)+120))
	xr = Xw + 20
	goto pE
pC:
	XF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if XF != 0 {
		goto as
	}
	XG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if XG&1 == 0 {
		goto as
	}
	xw = *(*int32)(unsafe.Add(a, uint32(c)))
	xx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	XH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if XH == 1 {
		goto pF
	}
	xy = xw
pG:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = xy
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	XJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(XJ)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = xx
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto as
pB:
	XA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if XA != 8 {
		goto as
	}
	xt = *(*int32)(unsafe.Add(a, uint32(c)))
	XB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(XB)))
	XC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if XC == 1 {
		goto pH
	}
	xv = xt
pI:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	XE = Fn7120(m, d+16, xv, kD)
	a = m.M
	b = m.StepsLeft
	goto c2
pH:
	if kD != 0 {
		goto pJ
	}
	xu = 0
pK:
	*(*int32)(unsafe.Add(a, uint32(xt)+36)) = xu
	XD = *(*int32)(unsafe.Add(a, uint32(c)))
	xv = XD
	goto pI
pJ:
	xu = kD | 1
	goto pK
pF:
	*(*int32)(unsafe.Add(a, uint32(xw)+36)) = xx
	XI = *(*int32)(unsafe.Add(a, uint32(c)))
	xy = XI
	goto pG
c4:
	goto b
N:
	XT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch XT - 1 {
	case 0:
		goto pL
	case 1:
		goto pM
	default:
	}
at:
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn4934(m, kE)
	a = m.M
	b = m.StepsLeft
	goto N
pm:
	XS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, XS)
	a = m.M
	b = m.StepsLeft
	goto N
pl:
	kE = d + 16
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if XN != 1 {
		goto c5
	}
	XO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch XO {
	case 0, 1:
		xA = kE
	default:
		goto c5
	case 7:
		goto pN
	}
pO:
	eO = *(*int32)(unsafe.Add(a, uint32(xA)))
	m.StepsLeft = b - 1
	Fn4934(m, kE)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		goto N
	}
	xB = *(*int32)(unsafe.Add(a, uint32(c)))
	XR = *(*int32)(unsafe.Add(a, uint32(xB)+36))
	if XR == eO {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(xB)+36)) = eO
	*(*int32)(unsafe.Add(a, uint32(eO-4))) = 9
	goto N
pN:
	XP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+120))
	xA = XQ + 20
	goto pO
pM:
	XZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if XZ != 0 {
		goto at
	}
	X0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if X0&1 == 0 {
		goto at
	}
	xF = *(*int32)(unsafe.Add(a, uint32(c)))
	xG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	X1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if X1 == 1 {
		goto pP
	}
	xH = xF
pQ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = xH
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	X3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(X3)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = xG
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto at
pL:
	XU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if XU != 8 {
		goto at
	}
	xC = *(*int32)(unsafe.Add(a, uint32(c)))
	XV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(XV)))
	XW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if XW == 1 {
		goto pR
	}
	xE = xC
pS:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	XY = Fn7120(m, d+16, xE, kF)
	a = m.M
	b = m.StepsLeft
	goto c4
pR:
	if kF != 0 {
		goto pT
	}
	xD = 0
pU:
	*(*int32)(unsafe.Add(a, uint32(xC)+36)) = xD
	XX = *(*int32)(unsafe.Add(a, uint32(c)))
	xE = XX
	goto pS
pT:
	xD = kF | 1
	goto pU
pP:
	*(*int32)(unsafe.Add(a, uint32(xF)+36)) = xG
	X2 = *(*int32)(unsafe.Add(a, uint32(c)))
	xH = X2
	goto pQ
c6:
	if kG == eP {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(xI))) = kG
	goto cY
pi:
	xK = 4
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = eP ^ xK
	X9 = *(*int32)(unsafe.Add(a, uint32(e)))
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+28))
	m.StepsLeft = b - 1
	Yb = m.T0[Ya].(func(*base.Module, int32, int32, int32) int32)(m, e, an+12, 8465725)
	a = m.M
	b = m.StepsLeft
	Yc = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if Yb != 0 {
		goto pV
	}
	xL = 2
pW:
	kG = xL
	goto c6
ph:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = eP
	X5 = *(*int32)(unsafe.Add(a, uint32(e)))
	X6 = *(*int32)(unsafe.Add(a, uint32(X5)+24))
	m.StepsLeft = b - 1
	X7 = m.T0[X6].(func(*base.Module, int32, int32, int32) int32)(m, e, an+8, 8465725)
	a = m.M
	b = m.StepsLeft
	X8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if X7 != 0 {
		goto pX
	}
	xJ = 2
pY:
	kG = xJ
	goto c6
pX:
	xJ = X8
	goto pY
pV:
	xL = Yc | xK
	goto pW
c7:
	goto b
O:
	Yk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Yk - 1 {
	case 0:
		goto pZ
	case 1:
		goto p0
	default:
	}
au:
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn4934(m, kH)
	a = m.M
	b = m.StepsLeft
	goto O
pk:
	Yj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Yj)
	a = m.M
	b = m.StepsLeft
	goto O
pj:
	kH = d + 16
	Ye = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Ye != 1 {
		goto c8
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Yf {
	case 0, 1:
		xM = kH
	default:
		goto c8
	case 7:
		goto p1
	}
p2:
	eQ = *(*int32)(unsafe.Add(a, uint32(xM)))
	m.StepsLeft = b - 1
	Fn4934(m, kH)
	a = m.M
	b = m.StepsLeft
	if eQ == 0 {
		goto O
	}
	xN = *(*int32)(unsafe.Add(a, uint32(c)))
	Yi = *(*int32)(unsafe.Add(a, uint32(xN)+36))
	if Yi == eQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(xN)+36)) = eQ
	*(*int32)(unsafe.Add(a, uint32(eQ-4))) = 9
	goto O
p1:
	Yg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Yh = *(*int32)(unsafe.Add(a, uint32(Yg)+120))
	xM = Yh + 20
	goto p2
p0:
	Yq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Yq != 0 {
		goto au
	}
	Yr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Yr&1 == 0 {
		goto au
	}
	xR = *(*int32)(unsafe.Add(a, uint32(c)))
	xS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Ys = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Ys == 1 {
		goto p3
	}
	xT = xR
p4:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = xT
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Yu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Yu)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = xS
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto au
pZ:
	Yl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Yl != 8 {
		goto au
	}
	xO = *(*int32)(unsafe.Add(a, uint32(c)))
	Ym = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(Ym)))
	Yn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Yn == 1 {
		goto p5
	}
	xQ = xO
p6:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Yp = Fn7120(m, d+16, xQ, kI)
	a = m.M
	b = m.StepsLeft
	goto c7
p5:
	if kI != 0 {
		goto p7
	}
	xP = 0
p8:
	*(*int32)(unsafe.Add(a, uint32(xO)+36)) = xP
	Yo = *(*int32)(unsafe.Add(a, uint32(c)))
	xQ = Yo
	goto p6
p7:
	xP = kI | 1
	goto p8
p3:
	*(*int32)(unsafe.Add(a, uint32(xR)+36)) = xS
	Yt = *(*int32)(unsafe.Add(a, uint32(c)))
	xT = Yt
	goto p4
pd:
	Yw = int32(*(*uint8)(unsafe.Add(a, uint32(a7&-4096)+4)))
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw<<2)+uint32(_consts[7])))
	xV = Yx
	goto pe
c9:
	goto b
P:
	YG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch YG - 1 {
	case 0:
		goto p9
	case 1:
		goto qa
	default:
	}
av:
	goto c9
da:
	m.StepsLeft = b - 1
	Fn4934(m, kJ)
	a = m.M
	b = m.StepsLeft
	goto P
pg:
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, YF)
	a = m.M
	b = m.StepsLeft
	goto P
pf:
	kJ = d + 16
	YA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if YA != 1 {
		goto da
	}
	YB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch YB {
	case 0, 1:
		xX = kJ
	default:
		goto da
	case 7:
		goto qb
	}
qc:
	eR = *(*int32)(unsafe.Add(a, uint32(xX)))
	m.StepsLeft = b - 1
	Fn4934(m, kJ)
	a = m.M
	b = m.StepsLeft
	if eR == 0 {
		goto P
	}
	xY = *(*int32)(unsafe.Add(a, uint32(c)))
	YE = *(*int32)(unsafe.Add(a, uint32(xY)+36))
	if YE == eR {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(xY)+36)) = eR
	*(*int32)(unsafe.Add(a, uint32(eR-4))) = 9
	goto P
qb:
	YC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	YD = *(*int32)(unsafe.Add(a, uint32(YC)+120))
	xX = YD + 20
	goto qc
qa:
	YM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if YM != 0 {
		goto av
	}
	YN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if YN&1 == 0 {
		goto av
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(c)))
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	YO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if YO == 1 {
		goto qd
	}
	x4 = x2
qe:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x4
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	YQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(YQ)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto av
p9:
	YH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if YH != 8 {
		goto av
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(c)))
	YI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(YI)))
	YJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if YJ == 1 {
		goto qf
	}
	x1 = xZ
qg:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	YL = Fn7120(m, d+16, x1, kK)
	a = m.M
	b = m.StepsLeft
	goto c9
qf:
	if kK != 0 {
		goto qh
	}
	x0 = 0
qi:
	*(*int32)(unsafe.Add(a, uint32(xZ)+36)) = x0
	YK = *(*int32)(unsafe.Add(a, uint32(c)))
	x1 = YK
	goto qg
qh:
	x0 = kK | 1
	goto qi
qd:
	*(*int32)(unsafe.Add(a, uint32(x2)+36)) = x3
	YP = *(*int32)(unsafe.Add(a, uint32(c)))
	x4 = YP
	goto qe
db:
	goto b
Q:
	Y1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Y1 - 1 {
	case 0:
		goto qj
	case 1:
		goto qk
	default:
	}
aw:
	goto db
dc:
	m.StepsLeft = b - 1
	Fn4934(m, kL)
	a = m.M
	b = m.StepsLeft
	goto Q
pc:
	Y0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Y0)
	a = m.M
	b = m.StepsLeft
	goto Q
pb:
	kL = d + 16
	YV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if YV != 1 {
		goto dc
	}
	YW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch YW {
	case 0, 1:
		x5 = kL
	default:
		goto dc
	case 7:
		goto ql
	}
qm:
	eS = *(*int32)(unsafe.Add(a, uint32(x5)))
	m.StepsLeft = b - 1
	Fn4934(m, kL)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		goto Q
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(c)))
	YZ = *(*int32)(unsafe.Add(a, uint32(x6)+36))
	if YZ == eS {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x6)+36)) = eS
	*(*int32)(unsafe.Add(a, uint32(eS-4))) = 9
	goto Q
ql:
	YX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	YY = *(*int32)(unsafe.Add(a, uint32(YX)+120))
	x5 = YY + 20
	goto qm
qk:
	Y7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Y7 != 0 {
		goto aw
	}
	Y8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Y8&1 == 0 {
		goto aw
	}
	ya = *(*int32)(unsafe.Add(a, uint32(c)))
	yb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Y9 == 1 {
		goto qn
	}
	yc = ya
qo:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yc
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Zb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Zb)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = yb
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto aw
qj:
	Y2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y2 != 8 {
		goto aw
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(Y3)))
	Y4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Y4 == 1 {
		goto qp
	}
	x9 = x7
qq:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Y6 = Fn7120(m, d+16, x9, kM)
	a = m.M
	b = m.StepsLeft
	goto db
qp:
	if kM != 0 {
		goto qr
	}
	x8 = 0
qs:
	*(*int32)(unsafe.Add(a, uint32(x7)+36)) = x8
	Y5 = *(*int32)(unsafe.Add(a, uint32(c)))
	x9 = Y5
	goto qq
qr:
	x8 = kM | 1
	goto qs
qn:
	*(*int32)(unsafe.Add(a, uint32(ya)+36)) = yb
	Za = *(*int32)(unsafe.Add(a, uint32(c)))
	yc = Za
	goto qo
dd:
	goto b
R:
	Zj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Zj - 1 {
	case 0:
		goto qt
	case 1:
		goto qu
	default:
	}
ax:
	goto dd
de:
	m.StepsLeft = b - 1
	Fn4934(m, kN)
	a = m.M
	b = m.StepsLeft
	goto R
gS:
	Zi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Zi)
	a = m.M
	b = m.StepsLeft
	goto R
gR:
	kN = d + 16
	Zd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Zd != 1 {
		goto de
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch Ze {
	case 0, 1:
		yd = kN
	default:
		goto de
	case 7:
		goto qv
	}
qw:
	eT = *(*int32)(unsafe.Add(a, uint32(yd)))
	m.StepsLeft = b - 1
	Fn4934(m, kN)
	a = m.M
	b = m.StepsLeft
	if eT == 0 {
		goto R
	}
	ye = *(*int32)(unsafe.Add(a, uint32(c)))
	Zh = *(*int32)(unsafe.Add(a, uint32(ye)+36))
	if Zh == eT {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ye)+36)) = eT
	*(*int32)(unsafe.Add(a, uint32(eT-4))) = 9
	goto R
qv:
	Zf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Zg = *(*int32)(unsafe.Add(a, uint32(Zf)+120))
	yd = Zg + 20
	goto qw
qu:
	Zp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Zp != 0 {
		goto ax
	}
	Zq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Zq&1 == 0 {
		goto ax
	}
	yi = *(*int32)(unsafe.Add(a, uint32(c)))
	yj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Zr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Zr == 1 {
		goto qx
	}
	yk = yi
qy:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yk
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Zt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Zt)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = yj
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ax
qt:
	Zk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Zk != 8 {
		goto ax
	}
	yf = *(*int32)(unsafe.Add(a, uint32(c)))
	Zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(Zl)))
	Zm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Zm == 1 {
		goto qz
	}
	yh = yf
qA:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Zo = Fn7120(m, d+16, yh, kO)
	a = m.M
	b = m.StepsLeft
	goto dd
qz:
	if kO != 0 {
		goto qB
	}
	yg = 0
qC:
	*(*int32)(unsafe.Add(a, uint32(yf)+36)) = yg
	Zn = *(*int32)(unsafe.Add(a, uint32(c)))
	yh = Zn
	goto qA
qB:
	yg = kO | 1
	goto qC
qx:
	*(*int32)(unsafe.Add(a, uint32(yi)+36)) = yj
	Zs = *(*int32)(unsafe.Add(a, uint32(c)))
	yk = Zs
	goto qy
gN:
	if kQ == 3 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = kP & -4
	Zu = *(*int32)(unsafe.Add(a, uint32(e)))
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+16))
	m.StepsLeft = b - 1
	Zw = m.T0[Zv].(func(*base.Module, int32, int32, int32) int32)(m, e, d+120, 8409363)
	a = m.M
	b = m.StepsLeft
	Zx = *(*int32)(unsafe.Add(a, uint32(d)+120))
	yl = Zx | 2
	goto gO
df:
	goto b
S:
	ZJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch ZJ - 1 {
	case 0:
		goto qD
	case 1:
		goto qE
	default:
	}
ay:
	goto df
dg:
	m.StepsLeft = b - 1
	Fn4934(m, kR)
	a = m.M
	b = m.StepsLeft
	goto S
gQ:
	ZI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, ZI)
	a = m.M
	b = m.StepsLeft
	goto S
gP:
	kR = d + 16
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ZD != 1 {
		goto dg
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch ZE {
	case 0, 1:
		ym = kR
	default:
		goto dg
	case 7:
		goto qF
	}
qG:
	eU = *(*int32)(unsafe.Add(a, uint32(ym)))
	m.StepsLeft = b - 1
	Fn4934(m, kR)
	a = m.M
	b = m.StepsLeft
	if eU == 0 {
		goto S
	}
	yn = *(*int32)(unsafe.Add(a, uint32(c)))
	ZH = *(*int32)(unsafe.Add(a, uint32(yn)+36))
	if ZH == eU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(yn)+36)) = eU
	*(*int32)(unsafe.Add(a, uint32(eU-4))) = 9
	goto S
qF:
	ZF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ZG = *(*int32)(unsafe.Add(a, uint32(ZF)+120))
	ym = ZG + 20
	goto qG
qE:
	ZP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ZP != 0 {
		goto ay
	}
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if ZQ&1 == 0 {
		goto ay
	}
	yr = *(*int32)(unsafe.Add(a, uint32(c)))
	ys = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ZR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ZR == 1 {
		goto qH
	}
	yt = yr
qI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yt
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ZT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ZT)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ys
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto ay
qD:
	ZK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ZK != 8 {
		goto ay
	}
	yo = *(*int32)(unsafe.Add(a, uint32(c)))
	ZL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(ZL)))
	ZM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ZM == 1 {
		goto qJ
	}
	yq = yo
qK:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	ZO = Fn7120(m, d+16, yq, kS)
	a = m.M
	b = m.StepsLeft
	goto df
qJ:
	if kS != 0 {
		goto qL
	}
	yp = 0
qM:
	*(*int32)(unsafe.Add(a, uint32(yo)+36)) = yp
	ZN = *(*int32)(unsafe.Add(a, uint32(c)))
	yq = ZN
	goto qK
qL:
	yp = kS | 1
	goto qM
qH:
	*(*int32)(unsafe.Add(a, uint32(yr)+36)) = ys
	ZS = *(*int32)(unsafe.Add(a, uint32(c)))
	yt = ZS
	goto qI
dh:
	goto b
T:
	Z1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch Z1 - 1 {
	case 0:
		goto qN
	case 1:
		goto qO
	default:
	}
az:
	goto dh
di:
	m.StepsLeft = b - 1
	Fn4934(m, kT)
	a = m.M
	b = m.StepsLeft
	goto T
gL:
	Z0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, d+16, Z0)
	a = m.M
	b = m.StepsLeft
	goto T
gK:
	kT = d + 16
	ZV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ZV != 1 {
		goto di
	}
	ZW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch ZW {
	case 0, 1:
		yu = kT
	default:
		goto di
	case 7:
		goto qP
	}
qQ:
	eV = *(*int32)(unsafe.Add(a, uint32(yu)))
	m.StepsLeft = b - 1
	Fn4934(m, kT)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		goto T
	}
	yv = *(*int32)(unsafe.Add(a, uint32(c)))
	ZZ = *(*int32)(unsafe.Add(a, uint32(yv)+36))
	if ZZ == eV {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(yv)+36)) = eV
	*(*int32)(unsafe.Add(a, uint32(eV-4))) = 9
	goto T
qP:
	ZX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ZY = *(*int32)(unsafe.Add(a, uint32(ZX)+120))
	yu = ZY + 20
	goto qQ
qO:
	Z7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Z7 != 0 {
		goto az
	}
	Z8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Z8&1 == 0 {
		goto az
	}
	yz = *(*int32)(unsafe.Add(a, uint32(c)))
	yA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Z9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Z9 == 1 {
		goto qR
	}
	yB = yz
qS:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yB
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aab = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aab)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = yA
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto az
qN:
	Z2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z2 != 8 {
		goto az
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c)))
	Z3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(Z3)))
	Z4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Z4 == 1 {
		goto qT
	}
	yy = yw
qU:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	Z6 = Fn7120(m, d+16, yy, kU)
	a = m.M
	b = m.StepsLeft
	goto dh
qT:
	if kU != 0 {
		goto qV
	}
	yx = 0
qW:
	*(*int32)(unsafe.Add(a, uint32(yw)+36)) = yx
	Z5 = *(*int32)(unsafe.Add(a, uint32(c)))
	yy = Z5
	goto qU
qV:
	yx = kU | 1
	goto qW
qR:
	*(*int32)(unsafe.Add(a, uint32(yz)+36)) = yA
	aaa = *(*int32)(unsafe.Add(a, uint32(c)))
	yB = aaa
	goto qS
qX:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	aae = int32(*(*uint8)(unsafe.Add(a, uint32(yC)+4)))
	if int32(uint32(aae)>>(uint(aac)%32))&1 == 0 {
		goto qX
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	eW = int32(1) << (uint(32-aaf) % 32)
	goto gx
gy:
	eY = 0
	cg = kW
	goto aO
gB:
	aai = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	kX = aai
	yF = yE << 2
qY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yG = *(*int32)(unsafe.Add(a, uint32(kX)))
	if yG != 0 {
		goto qZ
	}
q0:
	yH = 4
	yI = yF - yH
	if yI != 0 {
		kX = kX + yH
		yF = yI
		goto qY
	}
	goto gC
qZ:
	m.StepsLeft = b - 1
	Fn4486(m, yG, e)
	a = m.M
	b = m.StepsLeft
	goto q0
gF:
	aal = *(*int32)(unsafe.Add(a, uint32(v)+60))
	a8 = aal
q1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yJ = 0
	P = m.G0
	x = P + -64
	m.G0 = x
	kY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if kY == yJ {
		goto dj
	}
	yK = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if yK == 0 {
		goto dj
	}
	aam = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	yL = yK
	e1 = aam
	yM = yJ
q2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iw = *(*int64)(unsafe.Add(a, uint32(e1)))
	if 18446743571198377984 <= uint64(Iw) {
		goto q3
	}
	yN = yM
q4:
	yO = 1
	yP = yN + yO
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yP
	yQ = yL - yO
	if yQ != 0 {
		yL = yQ
		e1 = e1 + 8
		yM = yP
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
dj:
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = 8470257
	am2 = *(*int64)(unsafe.Add(a, uint32(a8)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = am2
	aaq = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(aaq)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = P + -17
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = P + -8
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P + -4
	m.StepsLeft = b - 1
	Fn3522(m, P+-40, P+-16, P+-52)
	a = m.M
	b = m.StepsLeft
	aar = int32(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	if aar == 0 {
		goto dk
	}
	Iy = *(*int64)(unsafe.Add(a, uint32(x)+24))
	am3 = *(*int64)(unsafe.Add(a, uint32(x)+48))
	if Iy == am3 {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = Iy
dk:
	aas = *(*int32)(unsafe.Add(a, uint32(e)))
	aat = *(*int32)(unsafe.Add(a, uint32(aas)+12))
	m.StepsLeft = b - 1
	aau = m.T0[aat].(func(*base.Module, int32, int32, int32) int32)(m, e, a8+32, 8485649)
	a = m.M
	b = m.StepsLeft
	m.G0 = x - -64
	yR = 40
	yS = a8 + yR
	aav = *(*int32)(unsafe.Add(a, uint32(v)+60))
	aaw = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if yS != aav+aaw*yR {
		a8 = yS
		goto q1
	}
	goto gG
q3:
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = 8433657
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = Iw
	aan = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(aan)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = P + -17
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = P + -8
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P + -4
	m.StepsLeft = b - 1
	Fn3522(m, P+-40, P+-16, P+-52)
	a = m.M
	b = m.StepsLeft
	aao = int32(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	if aao == 0 {
		goto dl
	}
	Ix = *(*int64)(unsafe.Add(a, uint32(x)+24))
	am1 = *(*int64)(unsafe.Add(a, uint32(x)+48))
	if Ix == am1 {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(e1))) = Ix
dl:
	aap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	yN = aap
	goto q4
aY:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605244
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	aD = yU
q5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aax = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	switch aax {
	case 0:
		goto q6
	case 1:
		goto q7
	case 2:
		goto q8
	default:
		goto aY
	}
q9:
	goto eA
U:
	y4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if y4 != 0 {
		aD = y4
		goto q5
	}
	goto q9
q7:
	aaP = *(*int32)(unsafe.Add(a, uint32(f)))
	aaQ = *(*int32)(unsafe.Add(a, uint32(aaP)+12))
	m.StepsLeft = b - 1
	aaR = m.T0[aaQ].(func(*base.Module, int32, int32, int32) int32)(m, f, aD+12, 8500685)
	a = m.M
	b = m.StepsLeft
	goto U
q8:
	y3 = aD - 4
	aaN = *(*int32)(unsafe.Add(a, uint32(y3)))
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)+8))
	m.StepsLeft = b - 1
	m.T0[aaO].(func(*base.Module, int32, int32))(m, y3, f)
	a = m.M
	b = m.StepsLeft
	goto U
q6:
	yV = *(*int32)(unsafe.Add(a, uint32(aD-40)))
	if yV == 0 {
		goto U
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aD-44)))
	yW = yV << 2
	k1 = yW - 4
	yX = 12
	if k1&yX != yX {
		goto ra
	}
	y1 = k0
rb:
	if uint32(k1) < 12 {
		goto U
	}
	a9 = y1
rc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 8453941
	aaB = *(*int32)(unsafe.Add(a, uint32(f)))
	aaC = *(*int32)(unsafe.Add(a, uint32(aaB)+12))
	m.StepsLeft = b - 1
	aaD = m.T0[aaC].(func(*base.Module, int32, int32, int32) int32)(m, f, a9, e2)
	a = m.M
	b = m.StepsLeft
	aaE = *(*int32)(unsafe.Add(a, uint32(f)))
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)+12))
	m.StepsLeft = b - 1
	aaG = m.T0[aaF].(func(*base.Module, int32, int32, int32) int32)(m, f, a9+4, e2)
	a = m.M
	b = m.StepsLeft
	aaH = *(*int32)(unsafe.Add(a, uint32(f)))
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)+12))
	m.StepsLeft = b - 1
	aaJ = m.T0[aaI].(func(*base.Module, int32, int32, int32) int32)(m, f, a9+8, e2)
	a = m.M
	b = m.StepsLeft
	aaK = *(*int32)(unsafe.Add(a, uint32(f)))
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)+12))
	m.StepsLeft = b - 1
	aaM = m.T0[aaL].(func(*base.Module, int32, int32, int32) int32)(m, f, a9+12, e2)
	a = m.M
	b = m.StepsLeft
	y2 = a9 + 16
	if y2 != k0+yW {
		a9 = y2
		goto rc
	}
	goto U
ra:
	k2 = k0
	yY = 0 - (int32(uint32(k1)>>2)+1)&3
rd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aay = *(*int32)(unsafe.Add(a, uint32(f)))
	aaz = *(*int32)(unsafe.Add(a, uint32(aay)+12))
	m.StepsLeft = b - 1
	aaA = m.T0[aaz].(func(*base.Module, int32, int32, int32) int32)(m, f, k2, 8453941)
	a = m.M
	b = m.StepsLeft
	yZ = k2 + 4
	y0 = yY + 1
	if y0 != 0 {
		k2 = yZ
		yY = y0
		goto rd
	}
	y1 = yZ
	goto rb
eB:
	aE = y5
re:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaS = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	switch aaS {
	case 0:
		goto rf
	case 1:
		goto rg
	case 2:
		goto rh
	default:
		goto aY
	}
ri:
	goto eC
V:
	zf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if zf != 0 {
		aE = zf
		goto re
	}
	goto ri
rg:
	aba = *(*int32)(unsafe.Add(a, uint32(f)))
	abb = *(*int32)(unsafe.Add(a, uint32(aba)+12))
	m.StepsLeft = b - 1
	abc = m.T0[abb].(func(*base.Module, int32, int32, int32) int32)(m, f, aE+12, 8500685)
	a = m.M
	b = m.StepsLeft
	goto V
rf:
	y7 = *(*int32)(unsafe.Add(a, uint32(aE-40)))
	if y7 == 0 {
		goto V
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aE-44)))
	y8 = y7 << 2
	k4 = y8 - 4
	y9 = 12
	if k4&y9 != y9 {
		goto rj
	}
	zd = k3
rk:
	if uint32(k4) < 12 {
		goto V
	}
	ba = zd
rl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 8453941
	aaY = *(*int32)(unsafe.Add(a, uint32(f)))
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+12))
	m.StepsLeft = b - 1
	aa0 = m.T0[aaZ].(func(*base.Module, int32, int32, int32) int32)(m, f, ba, e3)
	a = m.M
	b = m.StepsLeft
	aa1 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa2 = *(*int32)(unsafe.Add(a, uint32(aa1)+12))
	m.StepsLeft = b - 1
	aa3 = m.T0[aa2].(func(*base.Module, int32, int32, int32) int32)(m, f, ba+4, e3)
	a = m.M
	b = m.StepsLeft
	aa4 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)+12))
	m.StepsLeft = b - 1
	aa6 = m.T0[aa5].(func(*base.Module, int32, int32, int32) int32)(m, f, ba+8, e3)
	a = m.M
	b = m.StepsLeft
	aa7 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa8 = *(*int32)(unsafe.Add(a, uint32(aa7)+12))
	m.StepsLeft = b - 1
	aa9 = m.T0[aa8].(func(*base.Module, int32, int32, int32) int32)(m, f, ba+12, e3)
	a = m.M
	b = m.StepsLeft
	ze = ba + 16
	if ze != k3+y8 {
		ba = ze
		goto rl
	}
	goto V
rh:
	y6 = aE - 4
	aaT = *(*int32)(unsafe.Add(a, uint32(y6)))
	aaU = *(*int32)(unsafe.Add(a, uint32(aaT)+8))
	m.StepsLeft = b - 1
	m.T0[aaU].(func(*base.Module, int32, int32))(m, y6, f)
	a = m.M
	b = m.StepsLeft
	goto V
rj:
	k5 = k3
	za = 0 - (int32(uint32(k4)>>2)+1)&3
rm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(f)))
	aaW = *(*int32)(unsafe.Add(a, uint32(aaV)+12))
	m.StepsLeft = b - 1
	aaX = m.T0[aaW].(func(*base.Module, int32, int32, int32) int32)(m, f, k5, 8453941)
	a = m.M
	b = m.StepsLeft
	zb = k5 + 4
	zc = za + 1
	if zc != 0 {
		k5 = zb
		za = zc
		goto rm
	}
	zd = zb
	goto rk
eD:
	aF = zg
rn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abd = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	switch abd {
	case 0:
		goto ro
	case 1:
		goto rp
	case 2:
		goto rq
	default:
		goto aY
	}
rr:
	goto eE
W:
	zq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if zq != 0 {
		aF = zq
		goto rn
	}
	goto rr
rp:
	abv = *(*int32)(unsafe.Add(a, uint32(f)))
	abw = *(*int32)(unsafe.Add(a, uint32(abv)+12))
	m.StepsLeft = b - 1
	abx = m.T0[abw].(func(*base.Module, int32, int32, int32) int32)(m, f, aF+12, 8500685)
	a = m.M
	b = m.StepsLeft
	goto W
ro:
	zi = *(*int32)(unsafe.Add(a, uint32(aF-40)))
	if zi == 0 {
		goto W
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aF-44)))
	zj = zi << 2
	k7 = zj - 4
	zk = 12
	if k7&zk != zk {
		goto rs
	}
	zo = k6
rt:
	if uint32(k7) < 12 {
		goto W
	}
	bb = zo
ru:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = 8453941
	abj = *(*int32)(unsafe.Add(a, uint32(f)))
	abk = *(*int32)(unsafe.Add(a, uint32(abj)+12))
	m.StepsLeft = b - 1
	abl = m.T0[abk].(func(*base.Module, int32, int32, int32) int32)(m, f, bb, e4)
	a = m.M
	b = m.StepsLeft
	abm = *(*int32)(unsafe.Add(a, uint32(f)))
	abn = *(*int32)(unsafe.Add(a, uint32(abm)+12))
	m.StepsLeft = b - 1
	abo = m.T0[abn].(func(*base.Module, int32, int32, int32) int32)(m, f, bb+4, e4)
	a = m.M
	b = m.StepsLeft
	abp = *(*int32)(unsafe.Add(a, uint32(f)))
	abq = *(*int32)(unsafe.Add(a, uint32(abp)+12))
	m.StepsLeft = b - 1
	abr = m.T0[abq].(func(*base.Module, int32, int32, int32) int32)(m, f, bb+8, e4)
	a = m.M
	b = m.StepsLeft
	abs = *(*int32)(unsafe.Add(a, uint32(f)))
	abt = *(*int32)(unsafe.Add(a, uint32(abs)+12))
	m.StepsLeft = b - 1
	abu = m.T0[abt].(func(*base.Module, int32, int32, int32) int32)(m, f, bb+12, e4)
	a = m.M
	b = m.StepsLeft
	zp = bb + 16
	if zp != k6+zj {
		bb = zp
		goto ru
	}
	goto W
rq:
	zh = aF - 4
	abe = *(*int32)(unsafe.Add(a, uint32(zh)))
	abf = *(*int32)(unsafe.Add(a, uint32(abe)+8))
	m.StepsLeft = b - 1
	m.T0[abf].(func(*base.Module, int32, int32))(m, zh, f)
	a = m.M
	b = m.StepsLeft
	goto W
rs:
	k8 = k6
	zl = 0 - (int32(uint32(k7)>>2)+1)&3
rv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abg = *(*int32)(unsafe.Add(a, uint32(f)))
	abh = *(*int32)(unsafe.Add(a, uint32(abg)+12))
	m.StepsLeft = b - 1
	abi = m.T0[abh].(func(*base.Module, int32, int32, int32) int32)(m, f, k8, 8453941)
	a = m.M
	b = m.StepsLeft
	zm = k8 + 4
	zn = zl + 1
	if zn != 0 {
		k8 = zm
		zl = zn
		goto rv
	}
	zo = zm
	goto rt
eF:
	k9 = zr
rw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aby = *(*int32)(unsafe.Add(a, uint32(f)))
	abz = *(*int32)(unsafe.Add(a, uint32(aby)))
	m.StepsLeft = b - 1
	abA = m.T0[abz].(func(*base.Module, int32, int32, int32) int32)(m, f, k9+8, 8508982)
	a = m.M
	b = m.StepsLeft
	zs = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	if zs != 0 {
		k9 = zs
		goto rw
	}
	goto eG
eH:
	la = zt
rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abB = *(*int32)(unsafe.Add(a, uint32(f)))
	abC = *(*int32)(unsafe.Add(a, uint32(abB)+4))
	m.StepsLeft = b - 1
	abD = m.T0[abC].(func(*base.Module, int32, int32, int32) int32)(m, f, la+8, 8519477)
	a = m.M
	b = m.StepsLeft
	zu = *(*int32)(unsafe.Add(a, uint32(la)+4))
	if zu != 0 {
		la = zu
		goto rx
	}
	goto eI
eJ:
	lb = zv
ry:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abE = *(*int32)(unsafe.Add(a, uint32(f)))
	abF = *(*int32)(unsafe.Add(a, uint32(abE)+8))
	m.StepsLeft = b - 1
	abG = m.T0[abF].(func(*base.Module, int32, int32, int32) int32)(m, f, lb+8, 8508456)
	a = m.M
	b = m.StepsLeft
	zw = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	if zw != 0 {
		lb = zw
		goto ry
	}
	goto eK
eL:
	lc = zx
rz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abH = *(*int32)(unsafe.Add(a, uint32(f)))
	abI = *(*int32)(unsafe.Add(a, uint32(abH)+12))
	m.StepsLeft = b - 1
	abJ = m.T0[abI].(func(*base.Module, int32, int32, int32) int32)(m, f, lc+8, 8429869)
	a = m.M
	b = m.StepsLeft
	zy = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	if zy != 0 {
		lc = zy
		goto rz
	}
	goto eM
eN:
	ld = zz
rA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abK = *(*int32)(unsafe.Add(a, uint32(f)))
	abL = *(*int32)(unsafe.Add(a, uint32(abK)+16))
	m.StepsLeft = b - 1
	abM = m.T0[abL].(func(*base.Module, int32, int32, int32) int32)(m, f, ld+8, 8409777)
	a = m.M
	b = m.StepsLeft
	zA = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	if zA != 0 {
		ld = zA
		goto rA
	}
	goto eO
eP:
	le = zB
rB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abN = *(*int32)(unsafe.Add(a, uint32(f)))
	abO = *(*int32)(unsafe.Add(a, uint32(abN)+20))
	m.StepsLeft = b - 1
	abP = m.T0[abO].(func(*base.Module, int32, int32, int32) int32)(m, f, le+8, 8509063)
	a = m.M
	b = m.StepsLeft
	zC = *(*int32)(unsafe.Add(a, uint32(le)+4))
	if zC != 0 {
		le = zC
		goto rB
	}
	goto eQ
eR:
	lf = zD
rC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abQ = *(*int32)(unsafe.Add(a, uint32(f)))
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+24))
	m.StepsLeft = b - 1
	abS = m.T0[abR].(func(*base.Module, int32, int32, int32) int32)(m, f, lf+8, 8494635)
	a = m.M
	b = m.StepsLeft
	zE = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	if zE != 0 {
		lf = zE
		goto rC
	}
	goto eS
eT:
	lg = zF
rD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abT = *(*int32)(unsafe.Add(a, uint32(f)))
	abU = *(*int32)(unsafe.Add(a, uint32(abT)+28))
	m.StepsLeft = b - 1
	abV = m.T0[abU].(func(*base.Module, int32, int32, int32) int32)(m, f, lg+8, 8479646)
	a = m.M
	b = m.StepsLeft
	zG = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	if zG != 0 {
		lg = zG
		goto rD
	}
	goto eU
eV:
	lh = zH
rE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abW = *(*int32)(unsafe.Add(a, uint32(f)))
	abX = *(*int32)(unsafe.Add(a, uint32(abW)+32))
	m.StepsLeft = b - 1
	abY = m.T0[abX].(func(*base.Module, int32, int32, int32) int32)(m, f, lh+8, 8414968)
	a = m.M
	b = m.StepsLeft
	zI = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	if zI != 0 {
		lh = zI
		goto rE
	}
	goto eW
eX:
	li = zJ
rF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ab0 = *(*int32)(unsafe.Add(a, uint32(abZ)+36))
	m.StepsLeft = b - 1
	ab1 = m.T0[ab0].(func(*base.Module, int32, int32, int32) int32)(m, f, li+8, 8528309)
	a = m.M
	b = m.StepsLeft
	zK = *(*int32)(unsafe.Add(a, uint32(li)+4))
	if zK != 0 {
		li = zK
		goto rF
	}
	goto eY
eZ:
	lj = zL
rG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab2 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab3 = *(*int32)(unsafe.Add(a, uint32(ab2)+40))
	m.StepsLeft = b - 1
	ab4 = m.T0[ab3].(func(*base.Module, int32, int32, int32) int32)(m, f, lj+8, 8457860)
	a = m.M
	b = m.StepsLeft
	zM = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	if zM != 0 {
		lj = zM
		goto rG
	}
	goto e0
e1:
	lk = zN
rH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab6 = *(*int32)(unsafe.Add(a, uint32(ab5)+44))
	m.StepsLeft = b - 1
	ab7 = m.T0[ab6].(func(*base.Module, int32, int32, int32) int32)(m, f, lk+8, 8467390)
	a = m.M
	b = m.StepsLeft
	zO = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	if zO != 0 {
		lk = zO
		goto rH
	}
	goto e2
e3:
	e5 = zP
rI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	switch e6 & 7 {
	case 0:
		goto rJ
	default:
	case 4:
		goto rK
	}
dm:
	zT = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if zT != 0 {
		e5 = zT
		goto rI
	}
	goto e4
dn:
	if ll == e6 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = ll
	goto dm
rK:
	zR = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = e6 ^ zR
	acc = *(*int32)(unsafe.Add(a, uint32(f)))
	acd = *(*int32)(unsafe.Add(a, uint32(acc)+28))
	m.StepsLeft = b - 1
	ace = m.T0[acd].(func(*base.Module, int32, int32, int32) int32)(m, f, g, 8525262)
	a = m.M
	b = m.StepsLeft
	acf = *(*int32)(unsafe.Add(a, uint32(g)))
	if ace != 0 {
		goto rL
	}
	zS = 2
rM:
	ll = zS
	goto dn
rJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	ab8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab9 = *(*int32)(unsafe.Add(a, uint32(ab8)+24))
	m.StepsLeft = b - 1
	aca = m.T0[ab9].(func(*base.Module, int32, int32, int32) int32)(m, f, g, 8525262)
	a = m.M
	b = m.StepsLeft
	acb = *(*int32)(unsafe.Add(a, uint32(g)))
	if aca != 0 {
		goto rN
	}
	zQ = 2
rO:
	ll = zQ
	goto dn
rN:
	zQ = acb
	goto rO
rL:
	zS = acf | zR
	goto rM
e5:
	e7 = zU
rP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 8500749
	am4 = *(*int64)(unsafe.Add(a, uint32(e7)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = am4
	acg = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+63)) = uint8(acg)
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = g + 63
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = g + 72
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g + 76
	m.StepsLeft = b - 1
	Fn3522(m, g, g - -64, g+48)
	a = m.M
	b = m.StepsLeft
	ach = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ach == 0 {
		goto do
	}
	Iz = *(*int64)(unsafe.Add(a, uint32(g)))
	am5 = *(*int64)(unsafe.Add(a, uint32(g)+64))
	if Iz == am5 {
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = Iz
do:
	zV = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if zV != 0 {
		e7 = zV
		goto rP
	}
	goto e6
e7:
	lm = zW
rQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zX = lm - 4
	aci = *(*int32)(unsafe.Add(a, uint32(zX)))
	acj = *(*int32)(unsafe.Add(a, uint32(aci)+8))
	m.StepsLeft = b - 1
	m.T0[acj].(func(*base.Module, int32, int32, int32))(m, zX, f, 8515658)
	a = m.M
	b = m.StepsLeft
	zY = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	if zY != 0 {
		lm = zY
		goto rQ
	}
	goto e8
e9:
	e8 = int32(1) << (uint(32-ack) % 32)
	goto fa
fb:
	fa = aG
	ck = ln
	goto aH
fd:
	z0 = fa
	fb = ck
rR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(fb)))
	acn = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = acn
	am6 = *(*int64)(unsafe.Add(a, uint32(z1)))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = am6
	aco = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+63)) = uint8(aco)
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = g + 63
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = g + 72
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g + 76
	m.StepsLeft = b - 1
	Fn3522(m, g, g - -64, g+48)
	a = m.M
	b = m.StepsLeft
	acp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if acp == 0 {
		goto dp
	}
	IA = *(*int64)(unsafe.Add(a, uint32(g)))
	am7 = *(*int64)(unsafe.Add(a, uint32(g)+64))
	if IA == am7 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(z1))) = IA
dp:
	fc = z0 + 4
	cl = fb + 8
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e9) <= uint32(cl) {
		goto rT
	}
	acq = *(*int32)(unsafe.Add(a, uint32(fc)))
	if uint32(acq) < 2 {
		fc = fc + 4
		cl = cl + 8
		goto rS
	}
rT:
	if e9 != cl {
		z0 = fc
		fb = cl
		goto rR
	}
	goto fe
ff:
	acr = *(*int32)(unsafe.Add(a, uint32(o)+2384))
	acs = int32(*(*uint8)(unsafe.Add(a, uint32(acr+z2-1))))
	z3 = acs
	goto fg
rU:
	acx = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if acx != 0 {
		goto aA
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	if Ac == 0 {
		goto aA
	}
	acy = *(*int32)(unsafe.Add(a, uint32(o)+2400))
	acz = int32(*(*uint8)(unsafe.Add(a, uint32(acy+Ac-1))))
	if acz != 128 {
		goto aA
	}
	acA = m.G0
	X = acA - 16
	m.G0 = X
	Ad = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if Ad != 0 {
		goto rV
	}
	Ag = 0
	m.StepsLeft = b - 1
	Fn10874(m, Ag, Ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rW:
	Ab = 0
	m.StepsLeft = b - 1
	Fn10874(m, Ab, Ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rX:
	Aa = 0
	m.StepsLeft = b - 1
	Fn10874(m, Aa, Aa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	am8 = int64(*(*int32)(unsafe.Add(a, uint32(cm)+8)))
	am9 = *(*int64)(unsafe.Add(a, uint32(cm)))
	IB = am8 + am9*1000000000
	z4 = j - -64 + bc<<3
	oi = *(*int64)(unsafe.Add(a, uint32(z4)))
	if uint64(IB) < uint64(oi) {
		goto rY
	}
	gI = IB
rZ:
	if bc != 0 {
		goto r0
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = gI
	z6 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if z6 == 0 {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = z6 - 1
	ana = *(*int64)(unsafe.Add(a, uint32(j)+64))
	oj = ana
r1:
	IC = 9223372036854775807
	gJ = gI - oj
	if uint64(IC) <= uint64(gJ) {
		goto r2
	}
	ID = gJ
r3:
	if 0 < gJ {
		goto r4
	}
	IE = gJ
r5:
	if uint64(oj) < uint64(gI) {
		goto r6
	}
	ok = IE
r7:
	z7 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if z7 != 0 {
		goto r8
	}
r9:
	*(*int64)(unsafe.Add(a, uint32(z4))) = 0
	z9 = j + bc<<3
	anc = *(*int64)(unsafe.Add(a, uint32(z9)+1104))
	*(*int64)(unsafe.Add(a, uint32(z9)+1104)) = anc + ok
	m.G0 = cm + 16
	goto rU
rY:
	acv = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(acv)
	gI = oi
	goto rZ
r0:
	z5 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if z5 == 0 {
		goto rX
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = z5 - 1
	oj = oi
	goto r1
r2:
	ID = IC
	goto r3
r4:
	IE = int64(-9223372036854775807 - 1)
	goto r5
r6:
	ok = ID
	goto r7
r8:
	acw = *(*int32)(unsafe.Add(a, uint32(j)+48))
	z8 = acw + z7*2176 + bc<<3 - 2072
	anb = *(*int64)(unsafe.Add(a, uint32(z8)))
	*(*int64)(unsafe.Add(a, uint32(z8))) = anb + ok
	goto r9
aA:
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	Ai = *(*int32)(unsafe.Add(a, uint32(r)+3780))
	Aj = r + 3780
	if Ai != Aj {
		goto sa
	}
sb:
	Al = *(*int32)(unsafe.Add(a, uint32(r)+3792))
	Am = r + 3792
	if Al != Am {
		goto sc
	}
sd:
	Ao = *(*int32)(unsafe.Add(a, uint32(r)+3804))
	Ap = r + 3804
	if Ao != Ap {
		goto se
	}
sf:
	Ar = *(*int32)(unsafe.Add(a, uint32(r)+3816))
	As = r + 3816
	if Ar != As {
		goto sg
	}
sh:
	Au = *(*int32)(unsafe.Add(a, uint32(r)+3828))
	Av = r + 3828
	if Au != Av {
		goto si
	}
sj:
	Ax = *(*int32)(unsafe.Add(a, uint32(r)+3840))
	Ay = r + 3840
	if Ax != Ay {
		goto sk
	}
sl:
	AA = *(*int32)(unsafe.Add(a, uint32(r)+3852))
	AB = r + 3852
	if AA != AB {
		goto sm
	}
sn:
	AD = *(*int32)(unsafe.Add(a, uint32(r)+3864))
	AE = r + 3864
	if AD != AE {
		goto so
	}
sp:
	AG = *(*int32)(unsafe.Add(a, uint32(r)+3876))
	AH = r + 3876
	if AG != AH {
		goto sq
	}
sr:
	AJ = *(*int32)(unsafe.Add(a, uint32(r)+3888))
	AK = r + 3888
	if AJ != AK {
		goto ss
	}
st:
	AM = *(*int32)(unsafe.Add(a, uint32(r)+3900))
	AN = r + 3900
	if AM != AN {
		goto su
	}
sv:
	AP = *(*int32)(unsafe.Add(a, uint32(r)+3912))
	AQ = r + 3912
	if AP != AQ {
		goto sw
	}
sx:
	AS = *(*int32)(unsafe.Add(a, uint32(r)+3924))
	AT = r + 3924
	if AS != AT {
		goto sy
	}
sz:
	AY = *(*int32)(unsafe.Add(a, uint32(r)+3936))
	AZ = r + 3936
	if AY != AZ {
		goto sA
	}
sB:
	A1 = *(*int32)(unsafe.Add(a, uint32(r)+3948))
	A2 = r + 3948
	if A1 != A2 {
		goto sC
	}
sD:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	adA = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(adA+172)))
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+112))
	adD = *(*int32)(unsafe.Add(a, uint32(adC)+968))
	if adD == 3 {
		goto dq
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	adE = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[9]))))
	if be != 0 {
		goto sE
	}
	A6 = 0
sF:
	lF = A6 << 2
	lG = be + lF
	fi = lG + lF
	if be == 0 {
		goto sG
	}
	adF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1 < uint32(adF) {
		fj = be
		co = lG
		goto aZ
	}
	bf = be + 4
sH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = bf + lF
	if uint32(fi) <= uint32(lH) {
		fj = bf
		co = lH
		goto aZ
	}
	adG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(adG) < 2 {
		bf = bf + 4
		goto sH
	}
	fj = bf
	co = lH
aZ:
	if co != fi {
		goto sI
	}
sJ:
	bg = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	adL = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[11]))))
	if bg != 0 {
		goto sK
	}
	Ba = 0
sL:
	lJ = Ba << 2
	lK = bg + lJ
	fl = lK + lJ
	if bg == 0 {
		goto sM
	}
	adM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1 < uint32(adM) {
		fm = bg
		cq = lK
		goto a0
	}
	bh = bg + 4
sN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = bh + lJ
	if uint32(fl) <= uint32(lL) {
		fm = bh
		cq = lL
		goto a0
	}
	adN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(adN) < 2 {
		bh = bh + 4
		goto sN
	}
	fm = bh
	cq = lL
a0:
	if cq != fl {
		goto sO
	}
sP:
	aH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[12])))
	adS = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[13]))))
	if aH != 0 {
		goto sQ
	}
	fo = 0
sR:
	lN = aH + fo<<2
	fp = lN + fo<<3
	if aH == 0 {
		goto sS
	}
	adT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1 < uint32(adT) {
		fq = aH
		cu = lN
		goto a1
	}
	cs = fo<<2 + aH + 8
	ct = aH + 4
sT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fp) <= uint32(cs) {
		fq = ct
		cu = cs
		goto a1
	}
	adU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if uint32(adU) < 2 {
		cs = cs + 8
		ct = ct + 4
		goto sT
	}
	fq = ct
	cu = cs
a1:
	if cu == fp {
		goto dq
	}
	Be = fq
	fr = cu
sU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bf = 4
	adV = *(*int32)(unsafe.Add(a, uint32(f)))
	adW = *(*int32)(unsafe.Add(a, uint32(adV)+24))
	m.StepsLeft = b - 1
	adX = m.T0[adW].(func(*base.Module, int32, int32, int32) int32)(m, f, fr+Bf, 8501133)
	a = m.M
	b = m.StepsLeft
	adY = *(*int32)(unsafe.Add(a, uint32(f)))
	adZ = *(*int32)(unsafe.Add(a, uint32(adY)+24))
	m.StepsLeft = b - 1
	ad0 = m.T0[adZ].(func(*base.Module, int32, int32, int32) int32)(m, f, fr, 8397233)
	a = m.M
	b = m.StepsLeft
	fs = Be + Bf
	cv = fr + 8
sV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fp) <= uint32(cv) {
		goto sW
	}
	ad1 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if uint32(ad1) < 2 {
		fs = fs + 4
		cv = cv + 8
		goto sV
	}
sW:
	if cv != fp {
		Be = fs
		fr = cv
		goto sU
	}
dq:
	ad2 = *(*int32)(unsafe.Add(a, uint32(o)))
	cw = *(*int32)(unsafe.Add(a, uint32(ad2)+68))
	ao = m.G0
	E = ao + -64
	m.G0 = E
	Bg = *(*int32)(unsafe.Add(a, uint32(cw)+1168))
	if Bg == 0 {
		goto dr
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cw)+1164))
	Bh = Bg << 2
	lP = Bh - 4
	Bi = 12
	if lP&Bi != Bi {
		goto sX
	}
	Bm = lO
sY:
	if uint32(lP) < 12 {
		goto dr
	}
	bi = Bm
sZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 8413418
	ad6 = *(*int32)(unsafe.Add(a, uint32(f)))
	ad7 = *(*int32)(unsafe.Add(a, uint32(ad6)+12))
	m.StepsLeft = b - 1
	ad8 = m.T0[ad7].(func(*base.Module, int32, int32, int32) int32)(m, f, bi, ft)
	a = m.M
	b = m.StepsLeft
	ad9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aea = *(*int32)(unsafe.Add(a, uint32(ad9)+12))
	m.StepsLeft = b - 1
	aeb = m.T0[aea].(func(*base.Module, int32, int32, int32) int32)(m, f, bi+4, ft)
	a = m.M
	b = m.StepsLeft
	aec = *(*int32)(unsafe.Add(a, uint32(f)))
	aed = *(*int32)(unsafe.Add(a, uint32(aec)+12))
	m.StepsLeft = b - 1
	aee = m.T0[aed].(func(*base.Module, int32, int32, int32) int32)(m, f, bi+8, ft)
	a = m.M
	b = m.StepsLeft
	aef = *(*int32)(unsafe.Add(a, uint32(f)))
	aeg = *(*int32)(unsafe.Add(a, uint32(aef)+12))
	m.StepsLeft = b - 1
	aeh = m.T0[aeg].(func(*base.Module, int32, int32, int32) int32)(m, f, bi+12, ft)
	a = m.M
	b = m.StepsLeft
	Bn = bi + 16
	if Bn != lO+Bh {
		bi = Bn
		goto sZ
	}
dr:
	Bo = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if Bo == 0 {
		goto ds
	}
	Bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Bo)+8))))
	if Bp == 0 {
		goto ds
	}
	Bq = Bp
	lR = 32
s0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aei = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	aej = 4
	aek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aei)+4))))
	Br = aek + lR
	ael = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Br)))))
	if ael&aej != 0 {
		goto s1
	}
s2:
	Bt = Bq - 1
	if Bt != 0 {
		Bq = Bt
		lR = lR + 40
		goto s0
	}
ds:
	Bu = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if Bu == 0 {
		goto a2
	}
	lS = *(*int32)(unsafe.Add(a, uint32(Bu)))
	if lS == 0 {
		goto a2
	}
	aes = int32(*(*uint8)(unsafe.Add(a, uint32(lS)+8)))
	if aes&1 != 0 {
		goto a2
	}
	fu = lS
s3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bv = 0
	fv = fu + 16
s4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = 8537065
	anm = *(*int64)(unsafe.Add(a, uint32(fv)))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = anm
	aet = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+47)) = uint8(aet)
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ao + -17
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ao + -8
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ao + -4
	m.StepsLeft = b - 1
	Fn3522(m, ao+-40, ao+-16, ao+-52)
	a = m.M
	b = m.StepsLeft
	aeu = int32(*(*uint8)(unsafe.Add(a, uint32(E)+32)))
	if aeu == 0 {
		goto dt
	}
	IN = *(*int64)(unsafe.Add(a, uint32(E)+24))
	ann = *(*int64)(unsafe.Add(a, uint32(E)+48))
	if IN == ann {
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(fv))) = IN
dt:
	Bw = Bv + 1
	aev = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if Bw != aev {
		Bv = Bw
		fv = fv + 8
		goto s4
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(fu)))
	aew = int32(*(*uint8)(unsafe.Add(a, uint32(Bx)+8)))
	if aew != 1 {
		fu = Bx
		goto s3
	}
a2:
	m.G0 = E - -64
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	By = cx + 832
	*(*int32)(unsafe.Add(a, uint32(g))) = By
	aex = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cx)+4020)), base.Ui32(int32(1))))
	fw = *(*int32)(unsafe.Add(a, uint32(cx)+940))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fw
	Bz = *(*int32)(unsafe.Add(a, uint32(cx)+944))
	BA = Bz << 2
	lT = fw + BA
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = lT
	if Bz == 0 {
		lU = fw
		goto du
	}
	BB = BA
	fx = fw
s5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aey = *(*int32)(unsafe.Add(a, uint32(fx)))
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(aey)+16)))
	if aez != 1 {
		lU = fx
		goto du
	}
	BC = 4
	BD = fx + BC
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = BD
	BE = BB - BC
	if BE != 0 {
		BB = BE
		fx = BD
		goto s5
	}
	BF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = BF
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(BF)
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = By
	aeH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cx)+4020)), base.Ui32(int32(1))))
	aeI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if aeI == 0 {
		goto dv
	}
s6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if aeJ != 0 {
		goto s7
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
s8:
	goto aA
dw:
	m.StepsLeft = b - 1
	Fn10874(m, Ah, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rV:
	lo = Ad - 1
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = lo
	if lo == 0 {
		goto dx
	}
	lp = lo
s9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acB = *(*int32)(unsafe.Add(a, uint32(j)+2256))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(acB+lp-1))))
	if uint32((lq-127)&255) < 2 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = lp - 1
	if lq != 0 {
		goto ta
	}
	IF = *(*int64)(unsafe.Add(a, uint32(j)+1088))
	m.StepsLeft = b - 1
	acC = Fn914(m, 25349928, X)
	a = m.M
	b = m.StepsLeft
	and = *(*int64)(unsafe.Add(a, uint32(j)+1096))
	IG = 9223372036854775807
	ane = int64(*(*int32)(unsafe.Add(a, uint32(X)+8)))
	anf = *(*int64)(unsafe.Add(a, uint32(X)))
	IH = ane + anf*1000000000
	gK = IH - IF
	if uint64(IG) <= uint64(gK) {
		goto tb
	}
	II = gK
tc:
	if 0 < gK {
		goto td
	}
	IJ = gK
te:
	if uint64(IF) < uint64(IH) {
		goto tf
	}
	IK = IJ
tg:
	*(*int64)(unsafe.Add(a, uint32(j)+1096)) = and + IK
	Ae = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if Ae == 0 {
		goto th
	}
	acF = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	acG = int32(*(*uint8)(unsafe.Add(a, uint32(acF+Ae-1))))
	m.StepsLeft = b - 1
	acH = Fn914(m, 25349928, X)
	a = m.M
	b = m.StepsLeft
	ani = int64(*(*int32)(unsafe.Add(a, uint32(X)+8)))
	anj = *(*int64)(unsafe.Add(a, uint32(X)))
	ol = ani + anj*1000000000
	cn = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if acG == 127 {
		goto ti
	}
	if cn == 0 {
		goto tj
	}
	acI = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(acI+cn-1))))
	if 127 <= uint32(lr) {
		Ah = lr
		goto dw
	}
	IL = *(*int64)(unsafe.Add(a, uint32(j - -64 + lr<<3)))
	if uint64(IL) <= uint64(ol) {
		goto tk
	}
	acJ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(acJ)
	fd = cn
	gL = IL
a4:
	acK = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	acL = 0
	*(*uint8)(unsafe.Add(a, uint32(acK+fd))) = uint8(acL)
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = gL
	acM = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = acM + 1
tl:
	Af = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if Af != 0 {
		lp = Af
		goto s9
	}
dx:
	m.G0 = X + 16
	goto s8
ta:
	m.StepsLeft = b - 1
	Fn3730(m, j, lq)
	a = m.M
	b = m.StepsLeft
	goto tl
tb:
	II = IG
	goto tc
td:
	IJ = int64(-9223372036854775807 - 1)
	goto te
tf:
	IK = II
	goto tg
th:
	m.StepsLeft = b - 1
	acD = Fn914(m, 25349928, X)
	a = m.M
	b = m.StepsLeft
	ang = int64(*(*int32)(unsafe.Add(a, uint32(X)+8)))
	anh = *(*int64)(unsafe.Add(a, uint32(X)))
	acE = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	fd = acE
	gL = ang + anh*1000000000
	goto a4
ti:
	fd = cn
	gL = ol
	goto a4
tj:
	Ah = 127
	goto dw
tk:
	fd = cn
	gL = ol
	goto a4
sa:
	ls = Ai
tm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acN = *(*int32)(unsafe.Add(a, uint32(f)))
	acO = *(*int32)(unsafe.Add(a, uint32(acN)))
	m.StepsLeft = b - 1
	acP = m.T0[acO].(func(*base.Module, int32, int32, int32) int32)(m, f, ls+12, 8508961)
	a = m.M
	b = m.StepsLeft
	Ak = *(*int32)(unsafe.Add(a, uint32(ls)))
	if Ak != Aj {
		ls = Ak
		goto tm
	}
	goto sb
sc:
	lt = Al
tn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acQ = *(*int32)(unsafe.Add(a, uint32(f)))
	acR = *(*int32)(unsafe.Add(a, uint32(acQ)+4))
	m.StepsLeft = b - 1
	acS = m.T0[acR].(func(*base.Module, int32, int32, int32) int32)(m, f, lt+12, 8519458)
	a = m.M
	b = m.StepsLeft
	An = *(*int32)(unsafe.Add(a, uint32(lt)))
	if An != Am {
		lt = An
		goto tn
	}
	goto sd
se:
	lu = Ao
to:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acT = *(*int32)(unsafe.Add(a, uint32(f)))
	acU = *(*int32)(unsafe.Add(a, uint32(acT)+8))
	m.StepsLeft = b - 1
	acV = m.T0[acU].(func(*base.Module, int32, int32, int32) int32)(m, f, lu+12, 8508439)
	a = m.M
	b = m.StepsLeft
	Aq = *(*int32)(unsafe.Add(a, uint32(lu)))
	if Aq != Ap {
		lu = Aq
		goto to
	}
	goto sf
sg:
	lv = Ar
tp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acW = *(*int32)(unsafe.Add(a, uint32(f)))
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+12))
	m.StepsLeft = b - 1
	acY = m.T0[acX].(func(*base.Module, int32, int32, int32) int32)(m, f, lv+12, 8429851)
	a = m.M
	b = m.StepsLeft
	At = *(*int32)(unsafe.Add(a, uint32(lv)))
	if At != As {
		lv = At
		goto tp
	}
	goto sh
si:
	lw = Au
tq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+16))
	m.StepsLeft = b - 1
	ac1 = m.T0[ac0].(func(*base.Module, int32, int32, int32) int32)(m, f, lw+12, 8409759)
	a = m.M
	b = m.StepsLeft
	Aw = *(*int32)(unsafe.Add(a, uint32(lw)))
	if Aw != Av {
		lw = Aw
		goto tq
	}
	goto sj
sk:
	lx = Ax
tr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac2 = *(*int32)(unsafe.Add(a, uint32(f)))
	ac3 = *(*int32)(unsafe.Add(a, uint32(ac2)+20))
	m.StepsLeft = b - 1
	ac4 = m.T0[ac3].(func(*base.Module, int32, int32, int32) int32)(m, f, lx+12, 8509046)
	a = m.M
	b = m.StepsLeft
	Az = *(*int32)(unsafe.Add(a, uint32(lx)))
	if Az != Ay {
		lx = Az
		goto tr
	}
	goto sl
sm:
	ly = AA
ts:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)+24))
	m.StepsLeft = b - 1
	ac7 = m.T0[ac6].(func(*base.Module, int32, int32, int32) int32)(m, f, ly+12, 8494617)
	a = m.M
	b = m.StepsLeft
	AC = *(*int32)(unsafe.Add(a, uint32(ly)))
	if AC != AB {
		ly = AC
		goto ts
	}
	goto sn
so:
	lz = AD
tt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)+28))
	m.StepsLeft = b - 1
	ada = m.T0[ac9].(func(*base.Module, int32, int32, int32) int32)(m, f, lz+12, 8479628)
	a = m.M
	b = m.StepsLeft
	AF = *(*int32)(unsafe.Add(a, uint32(lz)))
	if AF != AE {
		lz = AF
		goto tt
	}
	goto sp
sq:
	lA = AG
tu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adb = *(*int32)(unsafe.Add(a, uint32(f)))
	adc = *(*int32)(unsafe.Add(a, uint32(adb)+32))
	m.StepsLeft = b - 1
	add = m.T0[adc].(func(*base.Module, int32, int32, int32) int32)(m, f, lA+12, 8414950)
	a = m.M
	b = m.StepsLeft
	AI = *(*int32)(unsafe.Add(a, uint32(lA)))
	if AI != AH {
		lA = AI
		goto tu
	}
	goto sr
ss:
	lB = AJ
tv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ade = *(*int32)(unsafe.Add(a, uint32(f)))
	adf = *(*int32)(unsafe.Add(a, uint32(ade)+36))
	m.StepsLeft = b - 1
	adg = m.T0[adf].(func(*base.Module, int32, int32, int32) int32)(m, f, lB+12, 8528285)
	a = m.M
	b = m.StepsLeft
	AL = *(*int32)(unsafe.Add(a, uint32(lB)))
	if AL != AK {
		lB = AL
		goto tv
	}
	goto st
su:
	lC = AM
tw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adh = *(*int32)(unsafe.Add(a, uint32(f)))
	adi = *(*int32)(unsafe.Add(a, uint32(adh)+40))
	m.StepsLeft = b - 1
	adj = m.T0[adi].(func(*base.Module, int32, int32, int32) int32)(m, f, lC+12, 8457836)
	a = m.M
	b = m.StepsLeft
	AO = *(*int32)(unsafe.Add(a, uint32(lC)))
	if AO != AN {
		lC = AO
		goto tw
	}
	goto sv
sw:
	lD = AP
tx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adk = *(*int32)(unsafe.Add(a, uint32(f)))
	adl = *(*int32)(unsafe.Add(a, uint32(adk)+44))
	m.StepsLeft = b - 1
	adm = m.T0[adl].(func(*base.Module, int32, int32, int32) int32)(m, f, lD+12, 8467371)
	a = m.M
	b = m.StepsLeft
	AR = *(*int32)(unsafe.Add(a, uint32(lD)))
	if AR != AQ {
		lD = AR
		goto tx
	}
	goto sx
sy:
	fe = AS
ty:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	switch ff & 7 {
	case 0:
		goto tz
	default:
	case 4:
		goto tA
	}
dy:
	AX = *(*int32)(unsafe.Add(a, uint32(fe)))
	if AX != AT {
		fe = AX
		goto ty
	}
	goto sz
dz:
	if lE == ff {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = lE
	goto dy
tA:
	AV = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = ff ^ AV
	adr = *(*int32)(unsafe.Add(a, uint32(f)))
	ads = *(*int32)(unsafe.Add(a, uint32(adr)+28))
	m.StepsLeft = b - 1
	adt = m.T0[ads].(func(*base.Module, int32, int32, int32) int32)(m, f, g, 8525248)
	a = m.M
	b = m.StepsLeft
	adu = *(*int32)(unsafe.Add(a, uint32(g)))
	if adt != 0 {
		goto tB
	}
	AW = 2
tC:
	lE = AW
	goto dz
tz:
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	adn = *(*int32)(unsafe.Add(a, uint32(f)))
	ado = *(*int32)(unsafe.Add(a, uint32(adn)+24))
	m.StepsLeft = b - 1
	adp = m.T0[ado].(func(*base.Module, int32, int32, int32) int32)(m, f, g, 8525248)
	a = m.M
	b = m.StepsLeft
	adq = *(*int32)(unsafe.Add(a, uint32(g)))
	if adp != 0 {
		goto tD
	}
	AU = 2
tE:
	lE = AU
	goto dz
tD:
	AU = adq
	goto tE
tB:
	AW = adu | AV
	goto tC
sA:
	fg = AY
tF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 8500732
	ank = *(*int64)(unsafe.Add(a, uint32(fg)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = ank
	adv = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+63)) = uint8(adv)
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = g + 63
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = g + 72
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g + 76
	m.StepsLeft = b - 1
	Fn3522(m, g, g - -64, g+48)
	a = m.M
	b = m.StepsLeft
	adw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if adw == 0 {
		goto dA
	}
	IM = *(*int64)(unsafe.Add(a, uint32(g)))
	anl = *(*int64)(unsafe.Add(a, uint32(g)+64))
	if IM == anl {
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(fg)+16)) = IM
dA:
	A0 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if A0 != AZ {
		fg = A0
		goto tF
	}
	goto sB
sC:
	fh = A1
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adx = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+8)))
	if adx != 0 {
		goto tH
	}
	A3 = fh
tI:
	A4 = A3 - 4
	ady = *(*int32)(unsafe.Add(a, uint32(A4)))
	adz = *(*int32)(unsafe.Add(a, uint32(ady)+8))
	m.StepsLeft = b - 1
	m.T0[adz].(func(*base.Module, int32, int32, int32))(m, A4, f, 8515637)
	a = m.M
	b = m.StepsLeft
	A5 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if A5 != A2 {
		fh = A5
		goto tG
	}
	goto sD
tH:
	A3 = 0
	goto tI
sE:
	A6 = int32(1) << (uint(32-adE) % 32)
	goto sF
sG:
	fj = 0
	co = lG
	goto aZ
sI:
	A7 = fj
	lI = co
tJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adH = *(*int32)(unsafe.Add(a, uint32(f)))
	adI = *(*int32)(unsafe.Add(a, uint32(adH)+24))
	m.StepsLeft = b - 1
	adJ = m.T0[adI].(func(*base.Module, int32, int32, int32) int32)(m, f, lI, 8413402)
	a = m.M
	b = m.StepsLeft
	A8 = 4
	fk = A7 + A8
	cp = lI + A8
tK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fi) <= uint32(cp) {
		goto tL
	}
	A9 = 4
	adK = *(*int32)(unsafe.Add(a, uint32(fk)))
	if uint32(adK) < 2 {
		fk = fk + A9
		cp = cp + A9
		goto tK
	}
tL:
	if cp != fi {
		A7 = fk
		lI = cp
		goto tJ
	}
	goto sJ
sK:
	Ba = int32(1) << (uint(32-adL) % 32)
	goto sL
sM:
	fm = 0
	cq = lK
	goto a0
sO:
	Bb = fm
	lM = cq
tM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adO = *(*int32)(unsafe.Add(a, uint32(f)))
	adP = *(*int32)(unsafe.Add(a, uint32(adO)+24))
	m.StepsLeft = b - 1
	adQ = m.T0[adP].(func(*base.Module, int32, int32, int32) int32)(m, f, lM, 8413402)
	a = m.M
	b = m.StepsLeft
	Bc = 4
	fn = Bb + Bc
	cr = lM + Bc
tN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fl) <= uint32(cr) {
		goto tO
	}
	Bd = 4
	adR = *(*int32)(unsafe.Add(a, uint32(fn)))
	if uint32(adR) < 2 {
		fn = fn + Bd
		cr = cr + Bd
		goto tN
	}
tO:
	if cr != fl {
		Bb = fn
		lM = cr
		goto tM
	}
	goto sP
sQ:
	fo = int32(1) << (uint(32-adS) % 32)
	goto sR
sS:
	fq = 0
	cu = lN
	goto a1
sX:
	Bj = 0 - (int32(uint32(lP)>>2)+1)&3
	lQ = lO
tP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad3 = *(*int32)(unsafe.Add(a, uint32(f)))
	ad4 = *(*int32)(unsafe.Add(a, uint32(ad3)+12))
	m.StepsLeft = b - 1
	ad5 = m.T0[ad4].(func(*base.Module, int32, int32, int32) int32)(m, f, lQ, 8413418)
	a = m.M
	b = m.StepsLeft
	Bk = lQ + 4
	Bl = Bj + 1
	if Bl != 0 {
		Bj = Bl
		lQ = Bk
		goto tP
	}
	Bm = Bk
	goto sY
s1:
	Bs = Br - 24
	aem = 0
	aen = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Bs)))))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aen
	aeo = *(*int32)(unsafe.Add(a, uint32(f)))
	aep = *(*int32)(unsafe.Add(a, uint32(aeo)+16))
	m.StepsLeft = b - 1
	aeq = m.T0[aep].(func(*base.Module, int32, int32, int32) int32)(m, f, ao+-40, 8409625)
	a = m.M
	b = m.StepsLeft
	aer = *(*int32)(unsafe.Add(a, uint32(E)+24))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Bs))), uint32(aer))
	goto s2
du:
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = BG
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(BG)
	if lU == lT {
		goto a3
	}
	lV = lU
tQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = lW
	BH = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = BH
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(BH)
	fy = *(*int32)(unsafe.Add(a, uint32(lW)+1752))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fy
	aeA = *(*int32)(unsafe.Add(a, uint32(lW)+1756))
	fz = fy
tR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fz) < uint32(fy+aeA<<2) {
		goto tS
	}
tT:
	aeG = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aeG)
	lZ = lV + 4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = lZ
	if lZ != lT {
		lV = lZ
		goto tQ
	}
	goto a3
tS:
	lX = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = lX
	aeB = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(aeB)
	aeC = *(*int32)(unsafe.Add(a, uint32(lX)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aeC
	aeD = *(*int32)(unsafe.Add(a, uint32(lX)+64))
	if aeD != 0 {
		goto tU
	}
	aeF = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(aeF)
	lY = fz + 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lY
	if uint32(fy) <= uint32(lY) {
		fz = lY
		goto tR
	}
	goto tT
tU:
	aeE = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aeE)
	goto a3
dv:
	afs = *(*int32)(unsafe.Add(a, uint32(g)+36))
	B0 = 1
	aft = 3188
	afu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(afs)+3188)), base.Ui32(B0)))
	afv = *(*int32)(unsafe.Add(a, uint32(g)))
	afw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(afv)+3188)), base.Ui32(B0)))
	afx = m.G1
	B1 = afx + 172
	afy = *(*int32)(unsafe.Add(a, uint32(B1)))
	afz = *(*int32)(unsafe.Add(a, uint32(afy)+112))
	afA = *(*int32)(unsafe.Add(a, uint32(afz)+968))
	if afA != 3 {
		goto tV
	}
tW:
	ahK = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(ahK)+776))
	if aM == 0 {
		goto dB
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(aM)+476))
	Da = aM + 476
	if C9 != Da {
		goto tX
	}
tY:
	Di = *(*int32)(unsafe.Add(a, uint32(aM)+448))
	Dj = aM + 448
	if Di != Dj {
		goto tZ
	}
t0:
	Dl = *(*int32)(unsafe.Add(a, uint32(aM)+460))
	Dm = aM + 460
	if Dl == Dm {
		goto dB
	}
	mQ = Dl
t1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(mQ)+20))
	m.StepsLeft = b - 1
	Fn4723(m, ah5, f)
	a = m.M
	b = m.StepsLeft
	Dn = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if Dn != Dm {
		mQ = Dn
		goto t1
	}
dB:
	Do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+692))
	Dq = Do + 692
	if Dp != Dq {
		goto t2
	}
t3:
	aii = *(*int32)(unsafe.Add(a, uint32(B1)))
	aij = *(*int32)(unsafe.Add(a, uint32(aii)+112))
	aik = *(*int32)(unsafe.Add(a, uint32(aij)+968))
	if aik == 3 {
		goto X
	}
	mT = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if mT == 0 {
		goto a5
	}
	ail = *(*int32)(unsafe.Add(a, uint32(o)+2384))
	aim = int32(*(*uint8)(unsafe.Add(a, uint32(ail+mT-1))))
	if aim != 0 {
		goto a5
	}
	Dv = mT
t4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ain = *(*int32)(unsafe.Add(a, uint32(o)+2400))
	aio = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	aip = *(*int32)(unsafe.Add(a, uint32(o)+2384))
	Dw = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aip+Dv-Dw))))
	*(*uint8)(unsafe.Add(a, uint32(ain+aio))) = uint8(aP)
	aiq = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	*(*int32)(unsafe.Add(a, uint32(o)+2404)) = aiq + Dw
	air = m.G0
	cR = air - 16
	m.G0 = cR
	m.StepsLeft = b - 1
	ais = Fn914(m, 25349928, cR)
	a = m.M
	b = m.StepsLeft
	if uint32(aP) < 127 {
		goto t5
	}
	m.StepsLeft = b - 1
	Fn10874(m, aP, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s7:
	BI = 0
	aeK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	F = *(*int32)(unsafe.Add(a, uint32(aeK)))
	aeL = *(*int32)(unsafe.Add(a, uint32(F)+248))
	if aeL == BI {
		goto t6
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607463
	base.Wasm_trap_unreachable()
	for {
	}
t7:
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if ae9 != 0 {
		goto t8
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
t6:
	aeM = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(aeM+172)))
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)+112))
	aeP = *(*int32)(unsafe.Add(a, uint32(aeO)+968))
	if aeP == 3 {
		goto aB
	}
	aeQ = *(*int32)(unsafe.Add(a, uint32(F)+792))
	if aeQ == 0 {
		goto aB
	}
	aeR = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if aeR != 0 {
		goto t9
	}
	BJ = 1
ua:
	if BJ == 0 {
		goto aB
	}
	aeW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+839)))
	if aeW&1 == 0 {
		goto aB
	}
	aeX = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+837)) = uint8(aeX)
aB:
	if kZ == 1 {
		goto ub
	}
uc:
	BL = *(*int32)(unsafe.Add(a, uint32(F)+656))
	if BL != 0 {
		goto ud
	}
ue:
	l3 = *(*int32)(unsafe.Add(a, uint32(F)+208))
	if l3 != 0 {
		goto uf
	}
ug:
	l4 = *(*int32)(unsafe.Add(a, uint32(F)+80))
	if l4 != 0 {
		goto uh
	}
ui:
	ae4 = *(*int32)(unsafe.Add(a, uint32(F)+304))
	if ae4 == 0 {
		goto dC
	}
	BM = BI
	l5 = F + 308
uj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5)+16))
	m.StepsLeft = b - 1
	ae7 = m.T0[ae6].(func(*base.Module, int32, int32, int32) int32)(m, f, l5, 8501963)
	a = m.M
	b = m.StepsLeft
	BN = BM + 1
	ae8 = *(*int32)(unsafe.Add(a, uint32(F)+304))
	if uint32(BN) < uint32(ae8) {
		BM = BN
		l5 = l5 + 4
		goto uj
	}
dC:
	goto t7
t9:
	aeS = *(*int32)(unsafe.Add(a, uint32(f)))
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)+12))
	m.StepsLeft = b - 1
	aeU = m.T0[aeT].(func(*base.Module, int32, int32, int32) int32)(m, f, F+72, 8483353)
	a = m.M
	b = m.StepsLeft
	aeV = *(*int32)(unsafe.Add(a, uint32(F)+792))
	BJ = base.B2i32(aeV != 0)
	goto ua
ub:
	BK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aeY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(BK)+8))))
	aeZ = *(*int32)(unsafe.Add(a, uint32(BK)+12))
	if aeY|aeZ == 0 {
		goto dC
	}
	goto uc
ud:
	m.StepsLeft = b - 1
	Fn3857(m, BL+8, f)
	a = m.M
	b = m.StepsLeft
	goto ue
uf:
	ae0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)+12))
	m.StepsLeft = b - 1
	m.T0[ae1].(func(*base.Module, int32, int32))(m, l3, f)
	a = m.M
	b = m.StepsLeft
	goto ug
uh:
	ae2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+12))
	m.StepsLeft = b - 1
	m.T0[ae3].(func(*base.Module, int32, int32))(m, l4, f)
	a = m.M
	b = m.StepsLeft
	goto ui
dD:
	afr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if afr != 0 {
		goto s6
	}
	goto dv
uk:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
t8:
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if afa == 0 {
		goto uk
	}
	afb = *(*int32)(unsafe.Add(a, uint32(g)+24))
	l6 = afb + 4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l6
	BO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+60))
	if uint32(BP) <= uint32(l6) {
		goto ul
	}
um:
	afd = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(afd)
	afe = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l7 = afe + 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	BQ = *(*int32)(unsafe.Add(a, uint32(l8)+1752))
	if uint32(l7) < uint32(BQ) {
		goto dE
	}
	fA = l7
	BR = BQ
un:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aff = *(*int32)(unsafe.Add(a, uint32(l8)+1756))
	if uint32(BR+aff<<2) <= uint32(fA) {
		goto dE
	}
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fB
	l9 = *(*int32)(unsafe.Add(a, uint32(fB)+60))
	afg = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(afg)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l9
	BS = *(*int32)(unsafe.Add(a, uint32(fB)+60))
	if uint32(BS) <= uint32(l9) {
		goto uo
	}
up:
	afi = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(afi)
	ma = fA + 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ma
	BT = *(*int32)(unsafe.Add(a, uint32(l8)+1752))
	if uint32(BT) <= uint32(ma) {
		fA = ma
		BR = BT
		goto un
	}
dE:
	afj = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(afj)
	afk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mb = afk + 4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = mb
	BU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if mb == BU {
		goto aC
	}
	mc = mb
uq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cy
	md = *(*int32)(unsafe.Add(a, uint32(cy)+1752))
	BV = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = BV
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(BV)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = md
	BW = *(*int32)(unsafe.Add(a, uint32(cy)+1752))
	if uint32(md) < uint32(BW) {
		goto a6
	}
	fC = md
	BX = BW
ur:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afl = *(*int32)(unsafe.Add(a, uint32(cy)+1756))
	if uint32(BX+afl<<2) <= uint32(fC) {
		goto a6
	}
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fD
	me = *(*int32)(unsafe.Add(a, uint32(fD)+60))
	afm = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(afm)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = me
	BY = *(*int32)(unsafe.Add(a, uint32(fD)+60))
	if uint32(me) < uint32(BY) {
		goto dF
	}
	afn = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if uint32(BY+afn<<2) <= uint32(me) {
		goto dF
	}
	afo = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(afo)
	goto dD
aC:
	goto dD
ul:
	afc = *(*int32)(unsafe.Add(a, uint32(BO)+64))
	if uint32(l6) < uint32(BP+afc<<2) {
		goto aC
	}
	goto um
uo:
	afh = *(*int32)(unsafe.Add(a, uint32(fB)+64))
	if uint32(l9) < uint32(BS+afh<<2) {
		goto aC
	}
	goto up
a6:
	afq = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(afq)
	mg = mc + 4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = mg
	if mg != BU {
		mc = mg
		goto uq
	}
	goto aC
dF:
	afp = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(afp)
	mf = fC + 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = mf
	BZ = *(*int32)(unsafe.Add(a, uint32(cy)+1752))
	if uint32(BZ) <= uint32(mf) {
		fC = mf
		BX = BZ
		goto ur
	}
	goto a6
tV:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	afB = m.G0
	U = afB - 32
	m.G0 = U
	aI = *(*int32)(unsafe.Add(a, uint32(bj)+372))
	if aI == 0 {
		goto dG
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if B2 == 0 {
		goto dH
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	B3 = B2 << 2
	mi = B3 - 4
	B4 = 12
	if mi&B4 != B4 {
		goto us
	}
	B8 = mh
ut:
	if uint32(mi) < 12 {
		goto dH
	}
	bk = B8
uu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = 8413418
	afF = *(*int32)(unsafe.Add(a, uint32(f)))
	afG = *(*int32)(unsafe.Add(a, uint32(afF)+24))
	m.StepsLeft = b - 1
	afH = m.T0[afG].(func(*base.Module, int32, int32, int32) int32)(m, f, bk, fE)
	a = m.M
	b = m.StepsLeft
	afI = *(*int32)(unsafe.Add(a, uint32(f)))
	afJ = *(*int32)(unsafe.Add(a, uint32(afI)+24))
	m.StepsLeft = b - 1
	afK = m.T0[afJ].(func(*base.Module, int32, int32, int32) int32)(m, f, bk+4, fE)
	a = m.M
	b = m.StepsLeft
	afL = *(*int32)(unsafe.Add(a, uint32(f)))
	afM = *(*int32)(unsafe.Add(a, uint32(afL)+24))
	m.StepsLeft = b - 1
	afN = m.T0[afM].(func(*base.Module, int32, int32, int32) int32)(m, f, bk+8, fE)
	a = m.M
	b = m.StepsLeft
	afO = *(*int32)(unsafe.Add(a, uint32(f)))
	afP = *(*int32)(unsafe.Add(a, uint32(afO)+24))
	m.StepsLeft = b - 1
	afQ = m.T0[afP].(func(*base.Module, int32, int32, int32) int32)(m, f, bk+12, fE)
	a = m.M
	b = m.StepsLeft
	B9 = bk + 16
	if B9 != mh+B3 {
		bk = B9
		goto uu
	}
dH:
	afR = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	if afR == 0 {
		goto uv
	}
uw:
	afV = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+52)))
	if afV != 0 {
		goto dG
	}
	afW = *(*int32)(unsafe.Add(a, uint32(f)))
	afX = *(*int32)(unsafe.Add(a, uint32(afW)+8))
	m.StepsLeft = b - 1
	afY = m.T0[afX].(func(*base.Module, int32, int32, int32) int32)(m, f, aI+40, 8508273)
	a = m.M
	b = m.StepsLeft
dG:
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+392))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+384)))
	if ap != 0 {
		goto ux
	}
	fF = 0
uy:
	fG = ap + fF<<2
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = fG
	bl = fG + fF*12
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bl
	if ap == 0 {
		goto uz
	}
	af0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1 < uint32(af0) {
		mk = ap
		fI = fG
		goto dI
	}
	cz = ap + 4
	fH = fF<<2 + ap + 12
uA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bl) <= uint32(fH) {
		goto uB
	}
	af1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if uint32(af1) < 2 {
		cz = cz + 4
		fH = fH + 12
		goto uA
	}
uB:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cz
	mk = cz
	fI = fH
dI:
	af2 = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(af2)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = bj + 384
	if bl != fI {
		goto uC
	}
uD:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bl
	cC = U + 8
	af7 = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+20)))
	if af7 != 1 {
		goto p
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	ano = *(*int64)(unsafe.Add(a, uint32(Cb)))
	*(*int64)(unsafe.Add(a, uint32(Cb))) = ano + 256
	Q = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	Cc = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	af8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	af9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	Cd = 32 - af9
	Ce = int32(1) << (uint(Cd) % 32)
	aga = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aga != 0 {
		goto uE
	}
	mm = 0
uF:
	if uint32(Cc+af8) < uint32(int32(uint32(mm*3)>>2)) {
		goto p
	}
	Cf = 2
	if uint32(Cc) < uint32(int32(uint32(mm)>>(uint(Cf)%32))) {
		goto uG
	}
	Cg = Ce
uH:
	m.StepsLeft = b - 1
	agb = Fn5685(m, Q, Cg)
	a = m.M
	b = m.StepsLeft
	if agb != 2 {
		goto p
	}
	Ch = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = Ch
	IO = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = IO + 256
	mn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if mn == Ch {
		goto p
	}
	Ci = 32 - base.I32_wrap_i64(IO)&255
	Cj = int32(1) << (uint(Ci) % 32)
	if 2 <= uint32(Ci) {
		goto uI
	}
	Cq = Cj
	fK = mn
uJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agg = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = agg & -2
	Cr = Cq - 1
	if Cr != 0 {
		Cq = Cr
		fK = fK + 4
		goto uJ
	}
uK:
	Cs = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if Cs == 0 {
		goto p
	}
	agh = m.G1
	mo = agh + 172
	IP = *(*int64)(unsafe.Add(a, uint32(Q)))
	Ct = base.I32_wrap_i64(IP) & 255
	Cu = 32 - Ct
	Cv = Ct
	Cw = int32(1) << (uint(Cu) % 32)
	Cx = Cu
	bm = 0
	bn = Cs
	IQ = IP
uL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cy = 2
	mp = bn + bm<<(uint(Cy)%32)
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	Cz = 0
	if base.B2i32(uint32(Cy) <= uint32(mq))&base.B2i32(mq&1 == Cz) == Cz {
		goto uM
	}
	mr = int32(uint32(mq) >> (uint(Cv) % 32))
	CA = bn + mr<<2
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	if CB&1 != 0 {
		goto uN
	}
	mu = mr
	CH = CB
	mv = CA
uO:
	if mu == bm {
		goto j
	}
	CI = 2
	CJ = bn + Cw<<(uint(CI)%32)
	CK = 12
	aq = CJ + mu*CK
	ar = CJ + bm*CK
	CL = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	if uint32(CI) <= uint32(CH) {
		goto uP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = CL
	anr = *(*int64)(unsafe.Add(a, uint32(ar)+4))
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = anr
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bq == 0 {
		goto j
	}
	fN = bq & -1048576
	agD = *(*int32)(unsafe.Add(a, uint32(fN)))
	if agD != 0 {
		goto j
	}
	my = *(*int32)(unsafe.Add(a, uint32(fN)+32))
	agE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(my)+8))))
	if agE == 0 {
		goto j
	}
	agF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fN+int32(uint32(bq)>>6)&16380-192)))))
	if int32(uint32(agF)>>(uint(int32(uint32(bq)>>3))%32))&1 != 0 {
		goto j
	}
	agG = int32(*(*uint8)(unsafe.Add(a, uint32(my)+16)))
	if agG == 1 {
		goto uQ
	}
uR:
	agK = *(*int32)(unsafe.Add(a, uint32(my)+4))
	agL = int32(*(*uint8)(unsafe.Add(a, uint32(bq&-4096)+4)))
	agM = *(*int32)(unsafe.Add(a, uint32(agL<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, agK, bq, agM)
	a = m.M
	b = m.StepsLeft
j:
	agN = *(*int32)(unsafe.Add(a, uint32(mp)))
	agO = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = agO
	*(*int32)(unsafe.Add(a, uint32(mv))) = agN | 1
	ans = *(*int64)(unsafe.Add(a, uint32(Q)))
	agP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	mz = bm
	mA = agP
	om = ans
uS:
	if mA == 0 {
		goto p
	}
	CN = base.I32_wrap_i64(om) & 255
	CO = 32 - CN
	CP = int32(1) << (uint(CO) % 32)
	if uint32(mz) < uint32(CP) {
		Cv = CN
		Cw = CP
		Cx = CO
		bm = mz
		bn = mA
		IQ = om
		goto uL
	}
p:
	agQ = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+21)))
	if agQ != 1 {
		goto a7
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	agR = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	CQ = agR << 2
	if 12 <= uint32(CQ) {
		goto uT
	}
	mB = 4
uU:
	agT = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if agT == 0 {
		goto a7
	}
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if int32(uint32(mB)>>(uint(32-agU)%32)) != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	agV = Fn5685(m, fO, mB)
	a = m.M
	b = m.StepsLeft
a7:
	aK = *(*int32)(unsafe.Add(a, uint32(bj)+416))
	agW = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+408)))
	if aK != 0 {
		goto uV
	}
	fP = 0
uW:
	mC = aK + fP<<2
	fQ = mC + fP*12
	if aK == 0 {
		goto uX
	}
	agX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1 < uint32(agX) {
		fR = aK
		cF = mC
		goto a8
	}
	cD = aK + 4
	cE = fP<<2 + aK + 12
uY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fQ) <= uint32(cE) {
		fR = cD
		cF = cE
		goto a8
	}
	agY = *(*int32)(unsafe.Add(a, uint32(cD)))
	if uint32(agY) < 2 {
		cD = cD + 4
		cE = cE + 12
		goto uY
	}
	fR = cD
	cF = cE
a8:
	if fQ != cF {
		goto uZ
	}
u0:
	m.G0 = U + 32
	ag9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(ag9)+776))
	if mD == 0 {
		goto a9
	}
	fT = *(*int32)(unsafe.Add(a, uint32(mD)+152))
	if fT == 0 {
		goto a9
	}
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+148))
	CU = fT & 3
	if CU != 0 {
		goto u1
	}
	CY = mE
u2:
	if uint32((fT-1)&1073741823) < 3 {
		goto a9
	}
	br = CY
u3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = 8539151
	ahd = *(*int32)(unsafe.Add(a, uint32(f)))
	ahe = *(*int32)(unsafe.Add(a, uint32(ahd)+4))
	m.StepsLeft = b - 1
	ahf = m.T0[ahe].(func(*base.Module, int32, int32, int32) int32)(m, f, br, fU)
	a = m.M
	b = m.StepsLeft
	ahg = *(*int32)(unsafe.Add(a, uint32(f)))
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+4))
	m.StepsLeft = b - 1
	ahi = m.T0[ahh].(func(*base.Module, int32, int32, int32) int32)(m, f, br+20, fU)
	a = m.M
	b = m.StepsLeft
	ahj = *(*int32)(unsafe.Add(a, uint32(f)))
	ahk = *(*int32)(unsafe.Add(a, uint32(ahj)+4))
	m.StepsLeft = b - 1
	ahl = m.T0[ahk].(func(*base.Module, int32, int32, int32) int32)(m, f, br+40, fU)
	a = m.M
	b = m.StepsLeft
	ahm = *(*int32)(unsafe.Add(a, uint32(f)))
	ahn = *(*int32)(unsafe.Add(a, uint32(ahm)+4))
	m.StepsLeft = b - 1
	aho = m.T0[ahn].(func(*base.Module, int32, int32, int32) int32)(m, f, br+60, fU)
	a = m.M
	b = m.StepsLeft
	CZ = br + 80
	if CZ != mE+fT*20 {
		br = CZ
		goto u3
	}
a9:
	ahp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	C0 = *(*int32)(unsafe.Add(a, uint32(o)+112))
	C1 = C0 << 2
	mG = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if C0 == 0 {
		mH = mG
		goto dJ
	}
	fV = mG
	C2 = C1
u4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahq = *(*int32)(unsafe.Add(a, uint32(fV)))
	ahr = int32(*(*uint8)(unsafe.Add(a, uint32(ahq)+16)))
	if ahr != 1 {
		mH = fV
		goto dJ
	}
	C3 = 4
	C4 = C2 - C3
	if C4 != 0 {
		fV = fV + C3
		C2 = C4
		goto u4
	}
dK:
	ahJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	goto tW
us:
	mj = mh
	B5 = 0 - (int32(uint32(mi)>>2)+1)&3
u5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afC = *(*int32)(unsafe.Add(a, uint32(f)))
	afD = *(*int32)(unsafe.Add(a, uint32(afC)+24))
	m.StepsLeft = b - 1
	afE = m.T0[afD].(func(*base.Module, int32, int32, int32) int32)(m, f, mj, 8413418)
	a = m.M
	b = m.StepsLeft
	B6 = mj + 4
	B7 = B5 + 1
	if B7 != 0 {
		mj = B6
		B5 = B7
		goto u5
	}
	B8 = B6
	goto ut
uv:
	afS = *(*int32)(unsafe.Add(a, uint32(f)))
	afT = *(*int32)(unsafe.Add(a, uint32(afS)+16))
	m.StepsLeft = b - 1
	afU = m.T0[afT].(func(*base.Module, int32, int32, int32) int32)(m, f, aI+20, 8394364)
	a = m.M
	b = m.StepsLeft
	goto uw
ux:
	fF = int32(1) << (uint(32-afZ) % 32)
	goto uy
uz:
	mk = 0
	fI = fG
	goto dI
uC:
	Ca = mk
	ml = fI
u6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af3 = *(*int32)(unsafe.Add(a, uint32(f)))
	af4 = *(*int32)(unsafe.Add(a, uint32(af3)+24))
	m.StepsLeft = b - 1
	af5 = m.T0[af4].(func(*base.Module, int32, int32, int32) int32)(m, f, ml, 8397233)
	a = m.M
	b = m.StepsLeft
	cA = ml + 12
	cB = Ca + 4
u7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cB
	if uint32(bl) <= uint32(cA) {
		goto u8
	}
	af6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(af6) < 2 {
		cA = cA + 12
		cB = cB + 4
		goto u7
	}
u8:
	if bl != cA {
		Ca = cB
		ml = cA
		goto u6
	}
	goto uD
uE:
	mm = Ce
	goto uF
uG:
	Cg = Cf << (uint(Cd) % 32)
	goto uH
uI:
	Ck = Cj & -4
	aJ = mn
u9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fJ = -2
	*(*int32)(unsafe.Add(a, uint32(aJ))) = agc & fJ
	Cl = 4
	Cm = aJ + Cl
	agd = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = agd & fJ
	Cn = aJ + 8
	age = *(*int32)(unsafe.Add(a, uint32(Cn)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = age & fJ
	Co = aJ + 12
	agf = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Co))) = agf & fJ
	Cp = Ck - Cl
	if Cp != 0 {
		Ck = Cp
		aJ = aJ + 16
		goto u9
	}
	goto uK
uM:
	mz = bm + 1
	mA = bn
	om = IQ
	goto uS
uN:
	CC = -1
	CD = mr
	ms = 1
va:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CE = 1
	mt = (CD + ms) & int32(int64(CC<<(uint(Cx)%32))^int64(CC))
	CF = bn + mt<<2
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	if CG&CE != 0 {
		CD = mt
		ms = ms + CE
		goto va
	}
	mu = mt
	CH = CG
	mv = CF
	goto uO
uP:
	agi = *(*int32)(unsafe.Add(a, uint32(aq)))
	CM = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = CM
	anp = *(*int64)(unsafe.Add(a, uint32(ar)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bo == CM {
		goto Y
	}
	fL = bo & -1048576
	agj = *(*int32)(unsafe.Add(a, uint32(fL)))
	if agj != 0 {
		goto Y
	}
	mw = *(*int32)(unsafe.Add(a, uint32(fL)+32))
	agk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mw)+8))))
	if agk == 0 {
		goto Y
	}
	agl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fL+int32(uint32(bo)>>6)&16380-192)))))
	if int32(uint32(agl)>>(uint(int32(uint32(bo)>>3))%32))&1 != 0 {
		goto Y
	}
	agm = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+16)))
	if agm == 1 {
		goto vb
	}
vc:
	agq = *(*int32)(unsafe.Add(a, uint32(mw)+4))
	agr = int32(*(*uint8)(unsafe.Add(a, uint32(bo&-4096)+4)))
	ags = *(*int32)(unsafe.Add(a, uint32(agr<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, agq, bo, ags)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(ar))) = agi
	anq = *(*int64)(unsafe.Add(a, uint32(aq)+4))
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = anq
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bp == 0 {
		goto Z
	}
	fM = bp & -1048576
	agt = *(*int32)(unsafe.Add(a, uint32(fM)))
	if agt != 0 {
		goto Z
	}
	mx = *(*int32)(unsafe.Add(a, uint32(fM)+32))
	agu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mx)+8))))
	if agu == 0 {
		goto Z
	}
	agv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fM+int32(uint32(bp)>>6)&16380-192)))))
	if int32(uint32(agv)>>(uint(int32(uint32(bp)>>3))%32))&1 != 0 {
		goto Z
	}
	agw = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+16)))
	if agw == 1 {
		goto vd
	}
ve:
	agA = *(*int32)(unsafe.Add(a, uint32(mx)+4))
	agB = int32(*(*uint8)(unsafe.Add(a, uint32(bp&-4096)+4)))
	agC = *(*int32)(unsafe.Add(a, uint32(agB<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, agA, bp, agC)
	a = m.M
	b = m.StepsLeft
Z:
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = anp
	*(*int32)(unsafe.Add(a, uint32(aq))) = CL
	goto j
vb:
	agn = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	ago = *(*int32)(unsafe.Add(a, uint32(agn)+68))
	agp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if ago != agp {
		goto Y
	}
	goto vc
vd:
	agx = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	agy = *(*int32)(unsafe.Add(a, uint32(agx)+68))
	agz = *(*int32)(unsafe.Add(a, uint32(mo)))
	if agy != agz {
		goto Z
	}
	goto ve
uQ:
	agH = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	agI = *(*int32)(unsafe.Add(a, uint32(agH)+68))
	agJ = *(*int32)(unsafe.Add(a, uint32(mo)))
	if agI != agJ {
		goto j
	}
	goto uR
uT:
	CR = 1
	agS = base.I32_div_u_s(CQ|2, int32(3))
	mB = CR << (uint(0-base.I32_clz(agS-CR)) % 32)
	goto uU
uV:
	fP = int32(1) << (uint(32-agW) % 32)
	goto uW
uX:
	fR = 0
	cF = mC
	goto a8
uZ:
	CS = fR
	cG = cF
vf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CT = 8
	agZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ag0 = *(*int32)(unsafe.Add(a, uint32(agZ)+48))
	m.StepsLeft = b - 1
	m.T0[ag0].(func(*base.Module, int32, int32, int32, int32))(m, U+CT, f, cG+CT, 8501133)
	a = m.M
	b = m.StepsLeft
	ag1 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	ag2 = *(*int32)(unsafe.Add(a, uint32(f)))
	ag3 = *(*int32)(unsafe.Add(a, uint32(ag2)+4))
	m.StepsLeft = b - 1
	ag4 = m.T0[ag3].(func(*base.Module, int32, int32, int32) int32)(m, f, ag1, 8521935)
	a = m.M
	b = m.StepsLeft
	ag5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ag6 = *(*int32)(unsafe.Add(a, uint32(ag5)+24))
	m.StepsLeft = b - 1
	ag7 = m.T0[ag6].(func(*base.Module, int32, int32, int32) int32)(m, f, cG, 8511262)
	a = m.M
	b = m.StepsLeft
	cH = cG + 12
	fS = CS + 4
vg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fQ) <= uint32(cH) {
		goto vh
	}
	ag8 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if uint32(ag8) < 2 {
		cH = cH + 12
		fS = fS + 4
		goto vg
	}
vh:
	if fQ != cH {
		CS = fS
		cG = cH
		goto vf
	}
	goto u0
u1:
	mF = mE
	CV = CU
vi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aha = *(*int32)(unsafe.Add(a, uint32(f)))
	ahb = *(*int32)(unsafe.Add(a, uint32(aha)+4))
	m.StepsLeft = b - 1
	ahc = m.T0[ahb].(func(*base.Module, int32, int32, int32) int32)(m, f, mF, 8539151)
	a = m.M
	b = m.StepsLeft
	CW = mF + 20
	CX = CV - 1
	if CX != 0 {
		mF = CW
		CV = CX
		goto vi
	}
	CY = CW
	goto u2
dJ:
	C5 = C1 + mG
	if mH == C5 {
		goto dK
	}
	mI = mH
vj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(mI)))
	ahs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if ahs == 0 {
		goto vk
	}
vl:
	ahu = m.G0
	fX = ahu - 16
	m.G0 = fX
	mJ = *(*int32)(unsafe.Add(a, uint32(fW)+1316))
	if mJ == 0 {
		goto ba
	}
	ahv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ahw = int32(*(*uint8)(unsafe.Add(a, uint32(ahv)+742)))
	if ahw != 1 {
		goto ba
	}
	aL = *(*int32)(unsafe.Add(a, uint32(mJ)+24))
	ahx = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+16)))
	if aL != 0 {
		goto vm
	}
	fY = 0
vn:
	mK = aL + fY<<2
	fZ = mK + fY<<3
	if aL == 0 {
		goto vo
	}
	ahy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1 < uint32(ahy) {
		cK = mK
		f0 = aL
		goto bb
	}
	cI = aL + 4
	cJ = fY<<2 + aL + 8
vp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fZ) <= uint32(cJ) {
		cK = cJ
		f0 = cI
		goto bb
	}
	ahz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(ahz) < 2 {
		cI = cI + 4
		cJ = cJ + 8
		goto vp
	}
	cK = cJ
	f0 = cI
bb:
	if cK == fZ {
		goto ba
	}
	mL = cK
	C6 = f0
vq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahA = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = ahA
	ahB = *(*int32)(unsafe.Add(a, uint32(f)))
	ahC = *(*int32)(unsafe.Add(a, uint32(ahB)+16))
	m.StepsLeft = b - 1
	ahD = m.T0[ahC].(func(*base.Module, int32, int32, int32) int32)(m, f, fX+12, 8432178)
	a = m.M
	b = m.StepsLeft
	cL = mL + 8
	f1 = C6 + 4
vr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fZ) <= uint32(cL) {
		goto vs
	}
	ahE = *(*int32)(unsafe.Add(a, uint32(f1)))
	if uint32(ahE) < 2 {
		cL = cL + 8
		f1 = f1 + 4
		goto vr
	}
vs:
	if cL != fZ {
		mL = cL
		C6 = f1
		goto vq
	}
ba:
	mM = *(*int32)(unsafe.Add(a, uint32(fW)+1324))
	if mM != 0 {
		goto vt
	}
vu:
	C7 = *(*int32)(unsafe.Add(a, uint32(fW)+2308))
	if C7 == 0 {
		goto dL
	}
	mN = *(*int32)(unsafe.Add(a, uint32(C7)+144))
	if mN == 0 {
		goto dL
	}
	ahH = *(*int32)(unsafe.Add(a, uint32(mN)))
	ahI = *(*int32)(unsafe.Add(a, uint32(ahH)+12))
	m.StepsLeft = b - 1
	m.T0[ahI].(func(*base.Module, int32, int32))(m, mN, f)
	a = m.M
	b = m.StepsLeft
dL:
	m.G0 = fX + 16
vv:
	C8 = mI + 4
	if C8 != C5 {
		mI = C8
		goto vj
	}
	goto dK
vk:
	aht = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	if int32(1)<<(uint(aht)%32)&12 == 0 {
		goto vv
	}
	goto vl
vm:
	fY = int32(1) << (uint(32-ahx) % 32)
	goto vn
vo:
	cK = mK
	f0 = 0
	goto bb
vt:
	ahF = *(*int32)(unsafe.Add(a, uint32(mM)))
	ahG = *(*int32)(unsafe.Add(a, uint32(ahF)+12))
	m.StepsLeft = b - 1
	m.T0[ahG].(func(*base.Module, int32, int32))(m, mM, f)
	a = m.M
	b = m.StepsLeft
	goto vu
tX:
	mO = C9
vw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahL = m.G0
	aj = ahL - 16
	m.G0 = aj
	Db = mO - 4
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+24))
	Dd = Db + 24
	if Dc != Dd {
		goto vx
	}
vy:
	m.G0 = aj + 16
	Dh = *(*int32)(unsafe.Add(a, uint32(mO)))
	if Dh != Da {
		mO = Dh
		goto vw
	}
	goto tY
vx:
	aN = Dc
vz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahM = *(*int32)(unsafe.Add(a, uint32(aN-32)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ahM
	f2 = aj + 12
	ahN = *(*int32)(unsafe.Add(a, uint32(f)))
	ahO = *(*int32)(unsafe.Add(a, uint32(ahN)+16))
	m.StepsLeft = b - 1
	ahP = m.T0[ahO].(func(*base.Module, int32, int32, int32) int32)(m, f, f2, 8409338)
	a = m.M
	b = m.StepsLeft
	ahQ = *(*int32)(unsafe.Add(a, uint32(aN-28)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ahQ
	ahR = *(*int32)(unsafe.Add(a, uint32(f)))
	ahS = *(*int32)(unsafe.Add(a, uint32(ahR)+12))
	m.StepsLeft = b - 1
	ahT = m.T0[ahS].(func(*base.Module, int32, int32, int32) int32)(m, f, f2, 8483135)
	a = m.M
	b = m.StepsLeft
	ahU = *(*int32)(unsafe.Add(a, uint32(aN-24)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ahU
	ahV = *(*int32)(unsafe.Add(a, uint32(f)))
	ahW = *(*int32)(unsafe.Add(a, uint32(ahV)+12))
	m.StepsLeft = b - 1
	ahX = m.T0[ahW].(func(*base.Module, int32, int32, int32) int32)(m, f, f2, 8443050)
	a = m.M
	b = m.StepsLeft
	De = *(*int32)(unsafe.Add(a, uint32(aN-20)))
	if De != 0 {
		goto vA
	}
vB:
	Df = *(*int32)(unsafe.Add(a, uint32(aN-16)))
	if Df != 0 {
		goto vC
	}
vD:
	Dg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if Dg != Dd {
		aN = Dg
		goto vz
	}
	goto vy
vA:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = De
	ahY = *(*int32)(unsafe.Add(a, uint32(f)))
	ahZ = *(*int32)(unsafe.Add(a, uint32(ahY)+12))
	m.StepsLeft = b - 1
	ah0 = m.T0[ahZ].(func(*base.Module, int32, int32, int32) int32)(m, f, f2, 8502593)
	a = m.M
	b = m.StepsLeft
	goto vB
vC:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = Df
	ah1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ah2 = *(*int32)(unsafe.Add(a, uint32(ah1)+12))
	m.StepsLeft = b - 1
	ah3 = m.T0[ah2].(func(*base.Module, int32, int32, int32) int32)(m, f, aj+12, 8502679)
	a = m.M
	b = m.StepsLeft
	goto vD
tZ:
	mP = Di
vE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah4 = *(*int32)(unsafe.Add(a, uint32(mP)+20))
	m.StepsLeft = b - 1
	Fn4723(m, ah4, f)
	a = m.M
	b = m.StepsLeft
	Dk = *(*int32)(unsafe.Add(a, uint32(mP)))
	if Dk != Dj {
		mP = Dk
		goto vE
	}
	goto t0
t2:
	cM = Dp
vF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah6 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	ah7 = *(*int32)(unsafe.Add(a, uint32(ah6)))
	ah8 = *(*int32)(unsafe.Add(a, uint32(ah7&-1048576)+32))
	ah9 = *(*int32)(unsafe.Add(a, uint32(ah8)+12))
	if int32(1)<<(uint(ah9)%32)&12 == 0 {
		goto vG
	}
vH:
	aO = *(*int32)(unsafe.Add(a, uint32(cM)+216))
	aib = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+208)))
	if aO != 0 {
		goto vI
	}
	mR = 0
vJ:
	Dr = mR << 2
	mS = aO + Dr
	f3 = mS + mR<<3
	if aO == 0 {
		goto vK
	}
	aic = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1 < uint32(aic) {
		f4 = aO
		cP = mS
		goto bc
	}
	cN = aO + 4
	cO = aO + Dr + 8
vL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f3) <= uint32(cO) {
		f4 = cN
		cP = cO
		goto bc
	}
	aid = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(aid) < 2 {
		cN = cN + 4
		cO = cO + 8
		goto vL
	}
	f4 = cN
	cP = cO
bc:
	if f3 == cP {
		goto dM
	}
	Ds = f4
	f5 = cP
vM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	ant = int64(*(*uint32)(unsafe.Add(a, uint32(Dt+44))))
	if ant<<32 == -523986010112 {
		goto vN
	}
vO:
	aie = *(*int32)(unsafe.Add(a, uint32(f)))
	aif = *(*int32)(unsafe.Add(a, uint32(aie)+12))
	m.StepsLeft = b - 1
	aig = m.T0[aif].(func(*base.Module, int32, int32, int32) int32)(m, f, f5+4, 8442381)
	a = m.M
	b = m.StepsLeft
vP:
	cQ = f5 + 8
	f6 = Ds + 4
vQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f3) <= uint32(cQ) {
		goto vR
	}
	aih = *(*int32)(unsafe.Add(a, uint32(f6)))
	if uint32(aih) < 2 {
		cQ = cQ + 8
		f6 = f6 + 4
		goto vQ
	}
vR:
	if f3 != cQ {
		Ds = f6
		f5 = cQ
		goto vM
	}
dM:
	Du = *(*int32)(unsafe.Add(a, uint32(cM)))
	if Du != Dq {
		cM = Du
		goto vF
	}
	goto t3
vG:
	aia = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if uint32(aia) < 7 {
		goto dM
	}
	goto vH
vI:
	mR = int32(1) << (uint(32-aib) % 32)
	goto vJ
vK:
	f4 = 0
	cP = mS
	goto bc
vN:
	anu = int64(*(*uint32)(unsafe.Add(a, uint32(Dt+52))))
	if anu<<32 == -523986010112 {
		goto vP
	}
	goto vO
vS:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ajt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	Ef = *(*int32)(unsafe.Add(a, uint32(o)+112))
	Eg = Ef << 2
	cY = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if Ef == 0 {
		cZ = cY
		goto dN
	}
	aju = *(*int32)(unsafe.Add(a, uint32(cY)))
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+12))
	if ajv != 0 {
		cZ = cY
		goto dN
	}
	Eh = cY
	m3 = Eg - 4
vT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if m3 == 0 {
		goto bd
	}
	Ei = 4
	m4 = Eh + Ei
	ajw = *(*int32)(unsafe.Add(a, uint32(m4)))
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+12))
	if ajx == 0 {
		Eh = m4
		m3 = m3 - Ei
		goto vT
	}
	cZ = m4
dN:
	Ej = Eg + cY
	if cZ == Ej {
		goto bd
	}
	ajy = *(*int32)(unsafe.Add(a, uint32(cZ)))
	Ek = cZ
	ga = ajy
vU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajz = m.G0
	u = ajz - 80
	m.G0 = u
	at = *(*int32)(unsafe.Add(a, uint32(ga)+2360))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	ajA = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+2352)))
	if at != 0 {
		goto vV
	}
	gb = 0
vW:
	gc = at + gb<<2
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = gc
	bu = gc + gb<<3
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bu
	if at == 0 {
		goto vX
	}
	ajB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1 < uint32(ajB) {
		m5 = at
		ge = gc
		goto dO
	}
	gd = gb<<2 + at + 8
	c0 = at + 4
vY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bu) <= uint32(gd) {
		goto vZ
	}
	ajC = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(ajC) < 2 {
		gd = gd + 8
		c0 = c0 + 4
		goto vY
	}
vZ:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c0
	m5 = c0
	ge = gd
dO:
	ajD = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(ajD)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ga + 2344
	if ge != bu {
		goto v0
	}
v1:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bu
	ajH = m.G0
	p = ajH - 16
	m.G0 = p
	c3 = u + 4
	ajI = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+20)))
	if ajI != 1 {
		goto q
	}
	Em = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	anT = *(*int64)(unsafe.Add(a, uint32(Em)+8))
	*(*int64)(unsafe.Add(a, uint32(Em)+8)) = anT + 256
	R = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	En = *(*int32)(unsafe.Add(a, uint32(R)+24))
	ajJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ajK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	Eo = 32 - ajK
	Ep = int32(1) << (uint(Eo) % 32)
	ajL = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ajL != 0 {
		goto v2
	}
	m6 = 0
v3:
	if uint32(En+ajJ) < uint32(int32(uint32(m6*3)>>2)) {
		goto q
	}
	Eq = 2
	if uint32(En) < uint32(int32(uint32(m6)>>(uint(Eq)%32))) {
		goto v4
	}
	Er = Ep
v5:
	m.StepsLeft = b - 1
	ajM = Fn3850(m, R, Er, 0)
	a = m.M
	b = m.StepsLeft
	if ajM != 2 {
		goto q
	}
	Es = 0
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = Es
	I8 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = I8 + 256
	m7 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if m7 == Es {
		goto q
	}
	Et = 32 - base.I32_wrap_i64(I8)&255
	Eu = int32(1) << (uint(Et) % 32)
	if 2 <= uint32(Et) {
		goto v6
	}
	EB = Eu
	gh = m7
v7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajR = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = ajR & -2
	EC = EB - 1
	if EC != 0 {
		EB = EC
		gh = gh + 4
		goto v7
	}
v8:
	ED = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ED == 0 {
		goto q
	}
	ajS = m.G1
	EE = ajS + 172
	I9 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	EF = base.I32_wrap_i64(I9) & 255
	EG = 32 - EF
	EH = EF
	EI = int32(1) << (uint(EG) % 32)
	EJ = EG
	bv = ED
	bw = 0
	Ja = I9
v9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EK = 2
	m8 = bv + bw<<(uint(EK)%32)
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	EL = 0
	if base.B2i32(uint32(EK) <= uint32(m9))&base.B2i32(m9&1 == EL) == EL {
		goto wa
	}
	na = int32(uint32(m9) >> (uint(EH) % 32))
	EM = bv + na<<2
	EN = *(*int32)(unsafe.Add(a, uint32(EM)))
	if EN&1 != 0 {
		goto wb
	}
	nd = na
	ET = EN
	ne = EM
wc:
	if nd == bw {
		goto a
	}
	EU = 2
	EV = bv + EI<<(uint(EU)%32)
	EW = 3
	D = EV + bw<<(uint(EW)%32)
	V = EV + nd<<(uint(EW)%32)
	if uint32(EU) <= uint32(ET) {
		goto wd
	}
	gU = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = -523986010112
	if uint64(gU) < 18446743571198377984 {
		goto we
	}
	Ft = base.I32_wrap_i64(gU) & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(Ft)))
	if H == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	akd = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if akd != 1 {
		goto g
	}
	ake = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if D == ake {
		goto wf
	}
	akf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if akf == 0 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	Fu = -2
	no = *(*int32)(unsafe.Add(a, uint32(p+8)))
	Fv = no * -480352335
	if uint32(Fv) <= 1 {
		goto wg
	}
	gl = Fv & Fu
wh:
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	Fx = int32(uint32(gl) >> (uint(Fw) % 32))
	Fy = Fx << 2
	Fz = c5 + Fy
	np = *(*int32)(unsafe.Add(a, uint32(Fz)))
	if np == 0 {
		goto g
	}
	FA = 32 - Fw
	if c5 != 0 {
		goto wi
	}
	FB = 0
wj:
	FC = c5 + FB<<2
	if gl == np&-2 {
		goto wk
	}
wl:
	FD = -1
	FE = int32(int64(FD<<(uint(FA)%32)) ^ int64(FD))
	FF = FE & (Fx + 1)
	FG = c5 + FF<<2
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	if FH == 0 {
		goto g
	}
	nq = 2
	nr = FH
	ns = FF
	FI = FG
wm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gl == nr&-2 {
		goto wn
	}
wo:
	FJ = (nq + ns) & FE
	FK = c5 + FJ<<2
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	if FL != 0 {
		nq = nq + 1
		nr = FL
		ns = FJ
		FI = FK
		goto wm
	}
g:
	*(*int64)(unsafe.Add(a, uint32(V))) = gU
	aa = *(*int32)(unsafe.Add(a, uint32(Ft)))
	if aa == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	FP = p + 8
	akn = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+273)))
	if akn != 1 {
		goto r
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+256))
	FR = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	if FR != 0 {
		goto wp
	}
wq:
	FV = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if FV != 0 {
		goto wr
	}
ws:
	aks = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if aks != 0 {
		goto wt
	}
wu:
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = 0
	aku = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = aku
	akv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	akw = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if uint32(akv) < uint32(akw) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3388(m, aa, 19)
	a = m.M
	b = m.StepsLeft
r:
	Jb = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(Jb) < 18446743571198377984 {
		goto a
	}
	c6 = base.I32_wrap_i64(Jb)
	gp = c6 & -1048576
	FZ = *(*int32)(unsafe.Add(a, uint32(gp)))
	if FZ == 0 {
		goto wv
	}
	I = FZ
ww:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	akG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+273)))
	if akG != 1 {
		goto a
	}
	akH = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if D == akH {
		goto wx
	}
	akI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if akI == 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	F1 = -2
	ny = *(*int32)(unsafe.Add(a, uint32(p+8)))
	F2 = ny * -480352335
	if uint32(F2) <= 1 {
		goto wy
	}
	gq = F2 & F1
wz:
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	F4 = int32(uint32(gq) >> (uint(F3) % 32))
	F5 = F4 << 2
	F6 = c7 + F5
	nz = *(*int32)(unsafe.Add(a, uint32(F6)))
	if nz == 0 {
		goto a
	}
	F7 = 32 - F3
	if c7 != 0 {
		goto wA
	}
	F8 = 0
wB:
	F9 = c7 + F8<<2
	if gq == nz&-2 {
		goto wC
	}
wD:
	Ga = -1
	Gb = int32(int64(Ga<<(uint(F7)%32)) ^ int64(Ga))
	Gc = Gb & (F4 + 1)
	Gd = c7 + Gc<<2
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)))
	if Ge == 0 {
		goto a
	}
	nA = 2
	nB = Ge
	nC = Gc
	Gf = Gd
wE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gq == nB&-2 {
		goto wF
	}
wG:
	Gg = (nA + nC) & Gb
	Gh = c7 + Gg<<2
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	if Gi != 0 {
		nA = nA + 1
		nB = Gi
		nC = Gg
		Gf = Gh
		goto wE
	}
a:
	alX = *(*int32)(unsafe.Add(a, uint32(m8)))
	alY = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = alY
	*(*int32)(unsafe.Add(a, uint32(ne))) = alX | 1
	anU = *(*int64)(unsafe.Add(a, uint32(R)+8))
	alZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	n5 = alZ
	n6 = bw
	oz = anU
wH:
	if n5 == 0 {
		goto q
	}
	Hr = base.I32_wrap_i64(oz) & 255
	Hs = 32 - Hr
	Ht = int32(1) << (uint(Hs) % 32)
	if uint32(n6) < uint32(Ht) {
		EH = Hr
		EI = Ht
		EJ = Hs
		bv = n5
		bw = n6
		Ja = oz
		goto v9
	}
q:
	al0 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+21)))
	if al0 != 1 {
		goto be
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	al1 = *(*int32)(unsafe.Add(a, uint32(gB)+20))
	Hu = al1 << 2
	if 12 <= uint32(Hu) {
		goto wI
	}
	n7 = 4
wJ:
	al3 = *(*int32)(unsafe.Add(a, uint32(gB)+16))
	if al3 == 0 {
		goto be
	}
	al4 = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+8)))
	if int32(uint32(n7)>>(uint(32-al4)%32)) != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	al5 = Fn3850(m, gB, n7, 0)
	a = m.M
	b = m.StepsLeft
be:
	m.G0 = p + 16
	m.G0 = u + 80
	gC = Ek + 4
wK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gC == Ej {
		goto bd
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(gC)))
	Hx = gC + 4
	al6 = *(*int32)(unsafe.Add(a, uint32(Hw)+12))
	if al6 == 0 {
		gC = Hx
		goto wK
	}
	Ek = Hx - 4
	ga = Hw
	goto vU
a5:
	aiz = m.G0
	cS = aiz - 16
	m.G0 = cS
	switch int32(-60) {
	case 0:
		goto wL
	case 1:
		bs = 128
		goto bf
	default:
	}
	DG = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if DG != 0 {
		goto wM
	}
	DH = 127
wN:
	aiC = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cT = aiC
wO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(cT) {
		goto wP
	}
	DI = cT << 4
	aiD = int32(*(*uint8)(unsafe.Add(a, uint32(DI)+uint32(_consts[1]))))
	if aiD == DH {
		bs = cT
		goto bf
	}
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(DI)+uint32(_consts[2]))))
	if DJ != 127 {
		cT = DJ
		goto wO
	}
	m.StepsLeft = b - 1
	aiE = Fn3719(m, 6)
	a = m.M
	b = m.StepsLeft
	DK = 66
	DL = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if DL == 0 {
		mU = DK
		goto dP
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aiF+DL-1))))
	if base.B2i32(cU == 0)|base.B2i32(cU == 127) != 0 {
		mU = DK
		goto dP
	}
	if 127 <= uint32(cU) {
		goto wQ
	}
	aiG = int32(*(*uint8)(unsafe.Add(a, uint32(cU<<4)+uint32(_consts[3]))))
	mU = aiG
dP:
	m.StepsLeft = b - 1
	aiH = Fn3719(m, mU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = aiH
	*(*int32)(unsafe.Add(a, uint32(cS))) = aiE
	m.StepsLeft = b - 1
	aiI = Fn10873(m, 8451942, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aiI
	base.Wasm_trap_unreachable()
	for {
	}
wR:
	aiv = *(*int32)(unsafe.Add(a, uint32(o)+2400))
	aiw = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	aix = 128
	*(*uint8)(unsafe.Add(a, uint32(aiv+aiw))) = uint8(aix)
	aiy = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	*(*int32)(unsafe.Add(a, uint32(o)+2404)) = aiy + 1
	goto a5
wS:
	DF = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if DF != 0 {
		Dv = DF
		goto t4
	}
	goto wR
wT:
	DE = 0
	m.StepsLeft = b - 1
	Fn10874(m, DE, DE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wU:
	DD = 0
	m.StepsLeft = b - 1
	Fn10874(m, DD, DD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t5:
	anv = int64(*(*int32)(unsafe.Add(a, uint32(cR)+8)))
	anw = *(*int64)(unsafe.Add(a, uint32(cR)))
	IR = anv + anw*1000000000
	Dx = j - -64 + aP<<3
	on = *(*int64)(unsafe.Add(a, uint32(Dx)))
	if uint64(IR) < uint64(on) {
		goto wV
	}
	gM = IR
wW:
	if aP != 0 {
		goto wX
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = gM
	Dz = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if Dz == 0 {
		goto wT
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = Dz - 1
	anx = *(*int64)(unsafe.Add(a, uint32(j)+64))
	oo = anx
wY:
	IS = 9223372036854775807
	gN = gM - oo
	if uint64(IS) <= uint64(gN) {
		goto wZ
	}
	IT = gN
w0:
	if 0 < gN {
		goto w1
	}
	IU = gN
w2:
	if uint64(oo) < uint64(gM) {
		goto w3
	}
	op = IU
w4:
	DA = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if DA != 0 {
		goto w5
	}
w6:
	*(*int64)(unsafe.Add(a, uint32(Dx))) = 0
	DC = j + aP<<3
	anA = *(*int64)(unsafe.Add(a, uint32(DC)+1104))
	*(*int64)(unsafe.Add(a, uint32(DC)+1104)) = anA + op
	m.G0 = cR + 16
	goto wS
wV:
	ait = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(ait)
	gM = on
	goto wW
wX:
	Dy = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if Dy == 0 {
		goto wU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = Dy - 1
	oo = on
	goto wY
wZ:
	IT = IS
	goto w0
w1:
	IU = int64(-9223372036854775807 - 1)
	goto w2
w3:
	op = IT
	goto w4
w5:
	aiu = *(*int32)(unsafe.Add(a, uint32(j)+48))
	DB = aiu + DA*2176 + aP<<3 - 2072
	anz = *(*int64)(unsafe.Add(a, uint32(DB)))
	*(*int64)(unsafe.Add(a, uint32(DB))) = anz + op
	goto w6
w7:
	aiJ = m.G0
	as = aiJ - 16
	m.G0 = as
	DM = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if DM == 0 {
		goto w8
	}
	aiM = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	aiN = int32(*(*uint8)(unsafe.Add(a, uint32(aiM+DM-1))))
	m.StepsLeft = b - 1
	aiO = Fn914(m, 25349928, as)
	a = m.M
	b = m.StepsLeft
	anD = int64(*(*int32)(unsafe.Add(a, uint32(as)+8)))
	anE = *(*int64)(unsafe.Add(a, uint32(as)))
	oq = anD + anE*1000000000
	DN = 127
	cV = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aiN == DN {
		goto w9
	}
	if cV == 0 {
		DO = DN
		goto dQ
	}
	aiP = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(aiP+cV-1))))
	if 127 <= uint32(mV) {
		DO = mV
		goto dQ
	}
	IV = *(*int64)(unsafe.Add(a, uint32(j - -64 + mV<<3)))
	if uint64(IV) <= uint64(oq) {
		goto xa
	}
	aiQ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(aiQ)
	f7 = cV
	gO = IV
bg:
	aiR = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aiR+f7))) = uint8(bs)
	aiS = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aiS + 1
	if 127 <= uint32(bs) {
		goto xb
	}
	*(*int64)(unsafe.Add(a, uint32(j+bs<<3)+64)) = gO
	m.G0 = as + 16
	DP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if DP == 0 {
		goto dR
	}
	mW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	DQ = DP << 3
	mX = DQ - 8
	DR = 24
	if mX&DR != DR {
		goto xc
	}
	DW = mW
xd:
	if uint32(mX) < 24 {
		goto dR
	}
	af = DW
xe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aiV = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aiW = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	m.T0[aiW].(func(*base.Module, int32, int32))(m, f, aiV)
	a = m.M
	b = m.StepsLeft
	aiX = *(*int32)(unsafe.Add(a, uint32(af+12)))
	aiY = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	m.T0[aiY].(func(*base.Module, int32, int32))(m, f, aiX)
	a = m.M
	b = m.StepsLeft
	aiZ = *(*int32)(unsafe.Add(a, uint32(af+20)))
	ai0 = *(*int32)(unsafe.Add(a, uint32(af+16)))
	m.StepsLeft = b - 1
	m.T0[ai0].(func(*base.Module, int32, int32))(m, f, aiZ)
	a = m.M
	b = m.StepsLeft
	ai1 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ai2 = *(*int32)(unsafe.Add(a, uint32(af+24)))
	m.StepsLeft = b - 1
	m.T0[ai2].(func(*base.Module, int32, int32))(m, f, ai1)
	a = m.M
	b = m.StepsLeft
	DX = af + 32
	if DX != mW+DQ {
		af = DX
		goto xe
	}
dR:
	if kZ != 0 {
		goto dS
	}
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = mY
	ai3 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ai3)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = mY
	*(*int64)(unsafe.Add(a, uint32(g))) = 9223372036854775807
	DY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if DY == mY {
		goto dS
	}
	ai4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	ai5 = m.T0[DY].(func(*base.Module, int32, int32, int32) int32)(m, f, g, ai4)
	a = m.M
	b = m.StepsLeft
	ai6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if 3 <= uint32(ai6) {
		goto vS
	}
dS:
	DZ = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if DZ != 0 {
		goto xf
	}
	D0 = 127
xg:
	bt = D0 & 255
	ai9 = m.G0
	cW = ai9 - 16
	m.G0 = cW
	m.StepsLeft = b - 1
	aja = Fn914(m, 25349928, cW)
	a = m.M
	b = m.StepsLeft
	if uint32(bt) < 127 {
		goto xh
	}
	m.StepsLeft = b - 1
	Fn10874(m, bt, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wP:
	m.StepsLeft = b - 1
	Fn10874(m, cT, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.G0 = cS + 16
	goto w7
wL:
	bs = 127
	goto bf
wM:
	aiA = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	aiB = int32(*(*uint8)(unsafe.Add(a, uint32(aiA+DG-1))))
	DH = aiB
	goto wN
wQ:
	m.StepsLeft = b - 1
	Fn10874(m, cU, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xb:
	m.StepsLeft = b - 1
	Fn10874(m, bs, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	m.StepsLeft = b - 1
	Fn10874(m, DO, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w8:
	m.StepsLeft = b - 1
	aiK = Fn914(m, 25349928, as)
	a = m.M
	b = m.StepsLeft
	anB = int64(*(*int32)(unsafe.Add(a, uint32(as)+8)))
	anC = *(*int64)(unsafe.Add(a, uint32(as)))
	aiL = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	f7 = aiL
	gO = anB + anC*1000000000
	goto bg
w9:
	f7 = cV
	gO = oq
	goto bg
xa:
	f7 = cV
	gO = oq
	goto bg
xc:
	DS = 3
	f8 = mW
	DT = 0 - (int32(uint32(mX)>>(uint(DS)%32))+1)&DS
xi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aiT = *(*int32)(unsafe.Add(a, uint32(f8+4)))
	aiU = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.StepsLeft = b - 1
	m.T0[aiU].(func(*base.Module, int32, int32))(m, f, aiT)
	a = m.M
	b = m.StepsLeft
	DU = f8 + 8
	DV = DT + 1
	if DV != 0 {
		f8 = DU
		DT = DV
		goto xi
	}
	DW = DU
	goto xd
xf:
	ai7 = *(*int32)(unsafe.Add(a, uint32(o)+2384))
	ai8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai7+DZ-1))))
	D0 = ai8
	goto xg
xj:
	ajd = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if ajd != 0 {
		goto X
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	if D9 == 0 {
		goto X
	}
	aje = *(*int32)(unsafe.Add(a, uint32(o)+2400))
	ajf = int32(*(*uint8)(unsafe.Add(a, uint32(aje+D9-1))))
	if ajf != 128 {
		goto X
	}
	ajg = m.G0
	Y = ajg - 16
	m.G0 = Y
	Ea = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if Ea != 0 {
		goto xk
	}
	Ed = 0
	m.StepsLeft = b - 1
	Fn10874(m, Ed, Ed)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xl:
	D8 = 0
	m.StepsLeft = b - 1
	Fn10874(m, D8, D8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xm:
	D7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, D7, D7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xh:
	anF = int64(*(*int32)(unsafe.Add(a, uint32(cW)+8)))
	anG = *(*int64)(unsafe.Add(a, uint32(cW)))
	IW = anF + anG*1000000000
	D1 = j - -64 + bt<<3
	or = *(*int64)(unsafe.Add(a, uint32(D1)))
	if uint64(IW) < uint64(or) {
		goto xn
	}
	gP = IW
xo:
	if bt != 0 {
		goto xp
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = gP
	D3 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if D3 == 0 {
		goto xl
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = D3 - 1
	anH = *(*int64)(unsafe.Add(a, uint32(j)+64))
	os = anH
xq:
	IX = 9223372036854775807
	gQ = gP - os
	if uint64(IX) <= uint64(gQ) {
		goto xr
	}
	IY = gQ
xs:
	if 0 < gQ {
		goto xt
	}
	IZ = gQ
xu:
	if uint64(os) < uint64(gP) {
		goto xv
	}
	ot = IZ
xw:
	D4 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if D4 != 0 {
		goto xx
	}
xy:
	*(*int64)(unsafe.Add(a, uint32(D1))) = 0
	D6 = j + bt<<3
	anJ = *(*int64)(unsafe.Add(a, uint32(D6)+1104))
	*(*int64)(unsafe.Add(a, uint32(D6)+1104)) = anJ + ot
	m.G0 = cW + 16
	goto xj
xn:
	ajb = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(ajb)
	gP = or
	goto xo
xp:
	D2 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if D2 == 0 {
		goto xm
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = D2 - 1
	os = or
	goto xq
xr:
	IY = IX
	goto xs
xt:
	IZ = int64(-9223372036854775807 - 1)
	goto xu
xv:
	ot = IY
	goto xw
xx:
	ajc = *(*int32)(unsafe.Add(a, uint32(j)+48))
	D5 = ajc + D4*2176 + bt<<3 - 2072
	anI = *(*int64)(unsafe.Add(a, uint32(D5)))
	*(*int64)(unsafe.Add(a, uint32(D5))) = anI + ot
	goto xy
dT:
	m.StepsLeft = b - 1
	Fn10874(m, Ee, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xk:
	mZ = Ea - 1
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = mZ
	if mZ == 0 {
		goto dU
	}
	m0 = mZ
xz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajh = *(*int32)(unsafe.Add(a, uint32(j)+2256))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(ajh+m0-1))))
	if uint32((m1-127)&255) < 2 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = m0 - 1
	if m1 != 0 {
		goto xA
	}
	I0 = *(*int64)(unsafe.Add(a, uint32(j)+1088))
	m.StepsLeft = b - 1
	aji = Fn914(m, 25349928, Y)
	a = m.M
	b = m.StepsLeft
	anK = *(*int64)(unsafe.Add(a, uint32(j)+1096))
	I1 = 9223372036854775807
	anL = int64(*(*int32)(unsafe.Add(a, uint32(Y)+8)))
	anM = *(*int64)(unsafe.Add(a, uint32(Y)))
	I2 = anL + anM*1000000000
	gR = I2 - I0
	if uint64(I1) <= uint64(gR) {
		goto xB
	}
	I3 = gR
xC:
	if 0 < gR {
		goto xD
	}
	I4 = gR
xE:
	if uint64(I0) < uint64(I2) {
		goto xF
	}
	I5 = I4
xG:
	*(*int64)(unsafe.Add(a, uint32(j)+1096)) = anK + I5
	Eb = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if Eb == 0 {
		goto xH
	}
	ajl = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	ajm = int32(*(*uint8)(unsafe.Add(a, uint32(ajl+Eb-1))))
	m.StepsLeft = b - 1
	ajn = Fn914(m, 25349928, Y)
	a = m.M
	b = m.StepsLeft
	anP = int64(*(*int32)(unsafe.Add(a, uint32(Y)+8)))
	anQ = *(*int64)(unsafe.Add(a, uint32(Y)))
	ou = anP + anQ*1000000000
	cX = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if ajm == 127 {
		goto xI
	}
	if cX == 0 {
		goto xJ
	}
	ajo = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(ajo+cX-1))))
	if 127 <= uint32(m2) {
		Ee = m2
		goto dT
	}
	I6 = *(*int64)(unsafe.Add(a, uint32(j - -64 + m2<<3)))
	if uint64(I6) <= uint64(ou) {
		goto xK
	}
	ajp = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(ajp)
	f9 = cX
	gS = I6
bh:
	ajq = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	ajr = 0
	*(*uint8)(unsafe.Add(a, uint32(ajq+f9))) = uint8(ajr)
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = gS
	ajs = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = ajs + 1
xL:
	Ec = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if Ec != 0 {
		m0 = Ec
		goto xz
	}
dU:
	m.G0 = Y + 16
	goto X
xA:
	m.StepsLeft = b - 1
	Fn3730(m, j, m1)
	a = m.M
	b = m.StepsLeft
	goto xL
xB:
	I3 = I1
	goto xC
xD:
	I4 = int64(-9223372036854775807 - 1)
	goto xE
xF:
	I5 = I3
	goto xG
xH:
	m.StepsLeft = b - 1
	ajj = Fn914(m, 25349928, Y)
	a = m.M
	b = m.StepsLeft
	anN = int64(*(*int32)(unsafe.Add(a, uint32(Y)+8)))
	anO = *(*int64)(unsafe.Add(a, uint32(Y)))
	ajk = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	f9 = ajk
	gS = anN + anO*1000000000
	goto bh
xI:
	f9 = cX
	gS = ou
	goto bh
xJ:
	Ee = 127
	goto dT
xK:
	f9 = cX
	gS = ou
	goto bh
bd:
	al7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	m.G0 = g + 80
	m.StepsLeft = b
	return
vV:
	gb = int32(1) << (uint(32-ajA) % 32)
	goto vW
vX:
	m5 = 0
	ge = gc
	goto dO
v0:
	El = m5
	gf = ge
xM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = 8413402
	anR = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = anR
	ajE = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+63)) = uint8(ajE)
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = u + 63
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = u + 72
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = u + 76
	m.StepsLeft = b - 1
	Fn3522(m, u+40, u - -64, u+28)
	a = m.M
	b = m.StepsLeft
	ajF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+48)))
	if ajF == 0 {
		goto dV
	}
	I7 = *(*int64)(unsafe.Add(a, uint32(u)+40))
	anS = *(*int64)(unsafe.Add(a, uint32(u)+64))
	if I7 == anS {
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(gf))) = I7
dV:
	c1 = El + 4
	c2 = gf + 8
xN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c1
	if uint32(bu) <= uint32(c2) {
		goto xO
	}
	ajG = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(ajG) < 2 {
		c1 = c1 + 4
		c2 = c2 + 8
		goto xN
	}
xO:
	if c2 != bu {
		El = c1
		gf = c2
		goto xM
	}
	goto v1
v2:
	m6 = Ep
	goto v3
v4:
	Er = Eq << (uint(Eo) % 32)
	goto v5
v6:
	Ev = Eu & -4
	aQ = m7
xP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gg = -2
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ajN & gg
	Ew = 4
	Ex = aQ + Ew
	ajO = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ex))) = ajO & gg
	Ey = aQ + 8
	ajP = *(*int32)(unsafe.Add(a, uint32(Ey)))
	*(*int32)(unsafe.Add(a, uint32(Ey))) = ajP & gg
	Ez = aQ + 12
	ajQ = *(*int32)(unsafe.Add(a, uint32(Ez)))
	*(*int32)(unsafe.Add(a, uint32(Ez))) = ajQ & gg
	EA = Ev - Ew
	if EA != 0 {
		Ev = EA
		aQ = aQ + 16
		goto xP
	}
	goto v8
wa:
	n5 = bv
	n6 = bw + 1
	oz = Ja
	goto wH
wb:
	EO = -1
	EP = na
	nb = 1
xQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EQ = 1
	nc = (EP + nb) & int32(int64(EO<<(uint(EJ)%32))^int64(EO))
	ER = bv + nc<<2
	ES = *(*int32)(unsafe.Add(a, uint32(ER)))
	if ES&EQ != 0 {
		EP = nc
		nb = nb + EQ
		goto xQ
	}
	nd = nc
	ET = ES
	ne = ER
	goto wc
bi:
	ov = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(V))) = -523986010112
	if uint64(ov) < 18446743571198377984 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ov)&-1048576)))
	if J == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	akQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+273)))
	if akQ != 1 {
		goto e
	}
	akR = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if V == akR {
		goto xR
	}
	akS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if akS == 0 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	Gm = -2
	nF = *(*int32)(unsafe.Add(a, uint32(p+8)))
	Gn = nF * -480352335
	if uint32(Gn) <= 1 {
		goto xS
	}
	gs = Gn & Gm
xT:
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	Gp = int32(uint32(gs) >> (uint(Go) % 32))
	Gq = Gp << 2
	Gr = c8 + Gq
	nG = *(*int32)(unsafe.Add(a, uint32(Gr)))
	if nG == 0 {
		goto e
	}
	Gs = 32 - Go
	if c8 != 0 {
		goto xU
	}
	Gt = 0
xV:
	Gu = c8 + Gt<<2
	if gs == nG&-2 {
		goto xW
	}
xX:
	Gv = -1
	Gw = int32(int64(Gv<<(uint(Gs)%32)) ^ int64(Gv))
	Gx = Gw & (Gp + 1)
	Gy = c8 + Gx<<2
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)))
	if Gz == 0 {
		goto e
	}
	nH = 2
	nI = Gz
	nJ = Gx
	GA = Gy
xY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gs == nI&-2 {
		goto xZ
	}
x0:
	GB = (nH + nJ) & Gw
	GC = c8 + GB<<2
	GD = *(*int32)(unsafe.Add(a, uint32(GC)))
	if GD != 0 {
		nH = nH + 1
		nI = GD
		nJ = GB
		GA = GC
		goto xY
	}
e:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ov
	ak0 = m.G0
	bx = ak0 - 16
	m.G0 = bx
	bB = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(bB) < 18446743571198377984 {
		goto aa
	}
	c9 = base.I32_wrap_i64(bB)
	gu = c9 & -1048576
	ak1 = *(*int32)(unsafe.Add(a, uint32(gu)))
	if ak1 != 0 {
		goto aa
	}
	nM = *(*int32)(unsafe.Add(a, uint32(gu)+32))
	ak2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nM)+8))))
	if ak2 == 0 {
		goto aa
	}
	ak3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gu+int32(uint32(c9)>>6)&16380-192)))))
	if int32(uint32(ak3)>>(uint(int32(uint32(c9)>>3))%32))&1 != 0 {
		goto aa
	}
	ak4 = int32(*(*uint8)(unsafe.Add(a, uint32(nM)+16)))
	if ak4 == 1 {
		goto x1
	}
x2:
	ak9 = *(*int32)(unsafe.Add(a, uint32(nM)+4))
	ala = int32(*(*uint8)(unsafe.Add(a, uint32(c9&-4096)+4)))
	alb = *(*int32)(unsafe.Add(a, uint32(ala<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ak9, c9, alb)
	a = m.M
	b = m.StepsLeft
aa:
	ow = *(*int64)(unsafe.Add(a, uint32(p+8)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ow
	if uint64(ow) < 18446743571198377984 {
		goto dW
	}
	nN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ow)&-1048576)))
	if nN == 0 {
		goto dW
	}
	if 18446743571198377984 <= uint64(bB) {
		goto x3
	}
x4:
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = D
	m.StepsLeft = b - 1
	Fn1422(m, nN, nN, bx+8, 19)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = bx + 16
	ox = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = -523986010112
	if uint64(ox) < 18446743571198377984 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ox)&-1048576)))
	if K == 0 {
		goto f
	}
	alf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+273)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p
	if alf != 1 {
		goto f
	}
	alg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if p == alg {
		goto x5
	}
	alh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if alh == 0 {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)+8))
	GH = -2
	nO = *(*int32)(unsafe.Add(a, uint32(p+8)))
	GI = nO * -480352335
	if uint32(GI) <= 1 {
		goto x6
	}
	gv = GI & GH
x7:
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	GK = int32(uint32(gv) >> (uint(GJ) % 32))
	GL = GK << 2
	GM = db + GL
	nP = *(*int32)(unsafe.Add(a, uint32(GM)))
	if nP == 0 {
		goto f
	}
	GN = 32 - GJ
	if db != 0 {
		goto x8
	}
	GO = 0
x9:
	GP = db + GO<<2
	if gv == nP&-2 {
		goto ya
	}
yb:
	GQ = -1
	GR = int32(int64(GQ<<(uint(GN)%32)) ^ int64(GQ))
	GS = GR & (GK + 1)
	GT = db + GS<<2
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	if GU == 0 {
		goto f
	}
	nQ = 2
	nR = GU
	nS = GS
	GV = GT
yc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gv == nR&-2 {
		goto yd
	}
ye:
	GW = (nQ + nS) & GR
	GX = db + GW<<2
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	if GY != 0 {
		nQ = nQ + 1
		nR = GY
		nS = GW
		GV = GX
		goto yc
	}
f:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ox
	alp = m.G0
	by = alp - 16
	m.G0 = by
	bC = *(*int64)(unsafe.Add(a, uint32(V)))
	if uint64(bC) < 18446743571198377984 {
		goto ab
	}
	dc = base.I32_wrap_i64(bC)
	gx = dc & -1048576
	alq = *(*int32)(unsafe.Add(a, uint32(gx)))
	if alq != 0 {
		goto ab
	}
	nV = *(*int32)(unsafe.Add(a, uint32(gx)+32))
	alr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nV)+8))))
	if alr == 0 {
		goto ab
	}
	als = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gx+int32(uint32(dc)>>6)&16380-192)))))
	if int32(uint32(als)>>(uint(int32(uint32(dc)>>3))%32))&1 != 0 {
		goto ab
	}
	alt = int32(*(*uint8)(unsafe.Add(a, uint32(nV)+16)))
	if alt == 1 {
		goto yf
	}
yg:
	aly = *(*int32)(unsafe.Add(a, uint32(nV)+4))
	alz = int32(*(*uint8)(unsafe.Add(a, uint32(dc&-4096)+4)))
	alA = *(*int32)(unsafe.Add(a, uint32(alz<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aly, dc, alA)
	a = m.M
	b = m.StepsLeft
ab:
	oy = *(*int64)(unsafe.Add(a, uint32(p+8)))
	*(*int64)(unsafe.Add(a, uint32(V))) = oy
	if uint64(oy) < 18446743571198377984 {
		goto dX
	}
	nW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(oy)&-1048576)))
	if nW == 0 {
		goto dX
	}
	if 18446743571198377984 <= uint64(bC) {
		goto yh
	}
yi:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = V
	m.StepsLeft = b - 1
	Fn1422(m, nW, nW, by+8, 19)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = by + 16
	Jd = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(Jd) < 18446743571198377984 {
		goto a
	}
	de = base.I32_wrap_i64(Jd)
	gy = de & -1048576
	G4 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if G4 == 0 {
		goto yj
	}
	L = G4
yk:
	alN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+273)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p
	if alN != 1 {
		goto a
	}
	alO = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if p == alO {
		goto yl
	}
	alP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if alP == 0 {
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(L)+8))
	G6 = -2
	nY = *(*int32)(unsafe.Add(a, uint32(p+8)))
	G7 = nY * -480352335
	if uint32(G7) <= 1 {
		goto ym
	}
	gz = G7 & G6
yn:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	G9 = int32(uint32(gz) >> (uint(G8) % 32))
	Ha = G9 << 2
	Hb = df + Ha
	nZ = *(*int32)(unsafe.Add(a, uint32(Hb)))
	if nZ == 0 {
		goto u
	}
	Hc = 32 - G8
	if df != 0 {
		goto yo
	}
	Hd = 0
yp:
	He = df + Hd<<2
	if gz == nZ&-2 {
		goto yq
	}
yr:
	Hf = -1
	Hg = int32(int64(Hf<<(uint(Hc)%32)) ^ int64(Hf))
	Hh = Hg & (G9 + 1)
	Hi = df + Hh<<2
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)))
	if Hj == 0 {
		goto u
	}
	n0 = 2
	n1 = Hj
	n2 = Hh
	Hk = Hi
ys:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gz == n1&-2 {
		goto yt
	}
yu:
	Hl = (n0 + n2) & Hg
	Hm = df + Hl<<2
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
	if Hn != 0 {
		n0 = n0 + 1
		n1 = Hn
		n2 = Hl
		Hk = Hm
		goto ys
	}
u:
	goto a
we:
	*(*int64)(unsafe.Add(a, uint32(V))) = gU
	goto r
yv:
	*(*int64)(unsafe.Add(a, uint32(p))) = gT
	goto bi
wd:
	gT = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = -523986010112
	if uint64(gT) < 18446743571198377984 {
		goto yv
	}
	EX = base.I32_wrap_i64(gT) & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(EX)))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	ajT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if ajT != 1 {
		goto h
	}
	ajU = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if D == ajU {
		goto yw
	}
	ajV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ajV == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	EY = -2
	nf = *(*int32)(unsafe.Add(a, uint32(p+8)))
	EZ = nf * -480352335
	if uint32(EZ) <= 1 {
		goto yx
	}
	gi = EZ & EY
yy:
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	E1 = int32(uint32(gi) >> (uint(E0) % 32))
	E2 = E1 << 2
	E3 = c4 + E2
	ng = *(*int32)(unsafe.Add(a, uint32(E3)))
	if ng == 0 {
		goto h
	}
	E4 = 32 - E0
	if c4 != 0 {
		goto yz
	}
	E5 = 0
yA:
	E6 = c4 + E5<<2
	if gi == ng&-2 {
		goto yB
	}
yC:
	E7 = -1
	E8 = int32(int64(E7<<(uint(E4)%32)) ^ int64(E7))
	E9 = E8 & (E1 + 1)
	Fa = c4 + E9<<2
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	if Fb == 0 {
		goto h
	}
	nh = 2
	ni = Fb
	nj = E9
	Fc = Fa
yD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gi == ni&-2 {
		goto yE
	}
yF:
	Fd = (nh + nj) & E8
	Fe = c4 + Fd<<2
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	if Ff != 0 {
		nh = nh + 1
		ni = Ff
		nj = Fd
		Fc = Fe
		goto yD
	}
h:
	*(*int64)(unsafe.Add(a, uint32(p))) = gT
	Z = *(*int32)(unsafe.Add(a, uint32(EX)))
	if Z == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p
	Fj = p + 8
	aj3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+273)))
	if aj3 != 1 {
		goto aD
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	gk = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	Fl = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	if Fl != 0 {
		goto yG
	}
yH:
	Fp = *(*int32)(unsafe.Add(a, uint32(gk)+84))
	if Fp != 0 {
		goto yI
	}
yJ:
	aj8 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if aj8 != 0 {
		goto yK
	}
yL:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = 0
	aka = *(*int32)(unsafe.Add(a, uint32(Fj)))
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = aka
	akb = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	akc = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if uint32(akb) < uint32(akc) {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn3388(m, Z, 19)
	a = m.M
	b = m.StepsLeft
aD:
	goto bi
yw:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 0
	goto h
yx:
	gi = EY
	goto yy
yz:
	E5 = int32(1) << (uint(E4) % 32)
	goto yA
dY:
	if uint32(nk) < 2 {
		goto h
	}
	if nk&1 != 0 {
		goto yM
	}
	*(*int32)(unsafe.Add(a, uint32(nl))) = 0
yN:
	ajZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fh = 1
	Fi = ajZ - Fh
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Fi
	aj0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aj1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aj1 != 0 {
		goto yO
	}
	gj = 0
yP:
	if base.B2i32(uint32(gj) < 5)|base.B2i32(uint32(int32(uint32(gj)>>2)) < uint32(Fi)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aj2 = Fn1135(m, G, int32(uint32(gj)>>1))
	a = m.M
	b = m.StepsLeft
	goto h
yB:
	ajW = *(*int32)(unsafe.Add(a, uint32(E2+E6)))
	if ajW == nf {
		nk = ng
		nl = E3
		goto dY
	}
	goto yC
yE:
	ajX = *(*int32)(unsafe.Add(a, uint32(E6+nj<<2)))
	if ajX == nf {
		nk = ni
		nl = Fc
		goto dY
	}
	goto yF
yM:
	Fg = 1
	*(*int32)(unsafe.Add(a, uint32(nl))) = Fg
	ajY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ajY + Fg
	goto yN
yO:
	gj = Fh << (uint(32-aj0) % 32)
	goto yP
yQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yG:
	aj4 = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	nm = aj4
	Fm = Fl << 2
yR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj5 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if uint32(Fk-aj5) <= 1048575 {
		goto aD
	}
	Fn = 4
	Fo = Fm - Fn
	if Fo != 0 {
		nm = nm + Fn
		Fm = Fo
		goto yR
	}
	goto yH
yI:
	aj6 = *(*int32)(unsafe.Add(a, uint32(gk)+80))
	nn = aj6
	Fq = Fp << 2
yS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj7 = *(*int32)(unsafe.Add(a, uint32(nn)))
	if uint32(Fk-aj7) <= 1048575 {
		goto aD
	}
	Fr = 4
	Fs = Fq - Fr
	if Fs != 0 {
		nn = nn + Fr
		Fq = Fs
		goto yS
	}
	goto yJ
yK:
	m.StepsLeft = b - 1
	aj9 = Fn1535(m, Z, Z+28)
	a = m.M
	b = m.StepsLeft
	if aj9 == 0 {
		goto yQ
	}
	goto yL
wf:
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = 0
	goto g
wg:
	gl = Fu
	goto wh
wi:
	FB = int32(1) << (uint(FA) % 32)
	goto wj
dZ:
	if uint32(nt) < 2 {
		goto g
	}
	if nt&1 != 0 {
		goto yT
	}
	*(*int32)(unsafe.Add(a, uint32(nu))) = 0
yU:
	akj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	FN = 1
	FO = akj - FN
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = FO
	akk = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	akl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if akl != 0 {
		goto yV
	}
	gm = 0
yW:
	if base.B2i32(uint32(gm) < 5)|base.B2i32(uint32(int32(uint32(gm)>>2)) < uint32(FO)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	akm = Fn1135(m, H, int32(uint32(gm)>>1))
	a = m.M
	b = m.StepsLeft
	goto g
wk:
	akg = *(*int32)(unsafe.Add(a, uint32(Fy+FC)))
	if akg == no {
		nt = np
		nu = Fz
		goto dZ
	}
	goto wl
wn:
	akh = *(*int32)(unsafe.Add(a, uint32(FC+ns<<2)))
	if akh == no {
		nt = nr
		nu = FI
		goto dZ
	}
	goto wo
yT:
	FM = 1
	*(*int32)(unsafe.Add(a, uint32(nu))) = FM
	aki = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aki + FM
	goto yU
yV:
	gm = FN << (uint(32-akk) % 32)
	goto yW
yX:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wp:
	ako = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	nv = ako
	FS = FR << 2
yY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akp = *(*int32)(unsafe.Add(a, uint32(nv)))
	if uint32(FQ-akp) <= 1048575 {
		goto r
	}
	FT = 4
	FU = FS - FT
	if FU != 0 {
		nv = nv + FT
		FS = FU
		goto yY
	}
	goto wq
wr:
	akq = *(*int32)(unsafe.Add(a, uint32(gn)+80))
	nw = akq
	FW = FV << 2
yZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akr = *(*int32)(unsafe.Add(a, uint32(nw)))
	if uint32(FQ-akr) <= 1048575 {
		goto r
	}
	FX = 4
	FY = FW - FX
	if FY != 0 {
		nw = nw + FX
		FW = FY
		goto yZ
	}
	goto ws
wt:
	m.StepsLeft = b - 1
	akt = Fn1535(m, aa, aa+28)
	a = m.M
	b = m.StepsLeft
	if akt == 0 {
		goto yX
	}
	goto wu
wv:
	nx = *(*int32)(unsafe.Add(a, uint32(gp)+32))
	akx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nx)+8))))
	if akx == 0 {
		goto a
	}
	aky = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gp+int32(uint32(c6)>>6)&16380-192)))))
	if int32(uint32(aky)>>(uint(int32(uint32(c6)>>3))%32))&1 != 0 {
		goto a
	}
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(nx)+16)))
	if akz == 1 {
		goto y0
	}
y1:
	akD = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	akE = int32(*(*uint8)(unsafe.Add(a, uint32(c6&-4096)+4)))
	akF = *(*int32)(unsafe.Add(a, uint32(akE<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, akD, c6, akF)
	a = m.M
	b = m.StepsLeft
	Jc = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(Jc) < 18446743571198377984 {
		goto a
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Jc)&-1048576)))
	if F0 == 0 {
		goto a
	}
	I = F0
	goto ww
y0:
	akA = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	akB = *(*int32)(unsafe.Add(a, uint32(akA)+68))
	akC = *(*int32)(unsafe.Add(a, uint32(EE)))
	if akB != akC {
		goto a
	}
	goto y1
wx:
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = 0
	goto a
wy:
	gq = F1
	goto wz
wA:
	F8 = int32(1) << (uint(F7) % 32)
	goto wB
d0:
	if uint32(nD) < 2 {
		goto a
	}
	if nD&1 != 0 {
		goto y2
	}
	*(*int32)(unsafe.Add(a, uint32(nE))) = 0
y3:
	akM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Gk = 1
	Gl = akM - Gk
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Gl
	akN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	akO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if akO != 0 {
		goto y4
	}
	gr = 0
y5:
	if base.B2i32(uint32(gr) < 5)|base.B2i32(uint32(int32(uint32(gr)>>2)) < uint32(Gl)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	akP = Fn1135(m, I, int32(uint32(gr)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
wC:
	akJ = *(*int32)(unsafe.Add(a, uint32(F5+F9)))
	if akJ == ny {
		nD = nz
		nE = F6
		goto d0
	}
	goto wD
wF:
	akK = *(*int32)(unsafe.Add(a, uint32(F9+nC<<2)))
	if akK == ny {
		nD = nB
		nE = Gf
		goto d0
	}
	goto wG
y2:
	Gj = 1
	*(*int32)(unsafe.Add(a, uint32(nE))) = Gj
	akL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = akL + Gj
	goto y3
y4:
	gr = Gk << (uint(32-akN) % 32)
	goto y5
xR:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = 0
	goto e
xS:
	gs = Gm
	goto xT
xU:
	Gt = int32(1) << (uint(Gs) % 32)
	goto xV
d1:
	if uint32(nK) < 2 {
		goto e
	}
	if nK&1 != 0 {
		goto y6
	}
	*(*int32)(unsafe.Add(a, uint32(nL))) = 0
y7:
	akW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	GF = 1
	GG = akW - GF
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = GG
	akX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	akY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if akY != 0 {
		goto y8
	}
	gt = 0
y9:
	if base.B2i32(uint32(gt) < 5)|base.B2i32(uint32(int32(uint32(gt)>>2)) < uint32(GG)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	akZ = Fn1135(m, J, int32(uint32(gt)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
xW:
	akT = *(*int32)(unsafe.Add(a, uint32(Gq+Gu)))
	if akT == nF {
		nK = nG
		nL = Gr
		goto d1
	}
	goto xX
xZ:
	akU = *(*int32)(unsafe.Add(a, uint32(Gu+nJ<<2)))
	if akU == nF {
		nK = nI
		nL = GA
		goto d1
	}
	goto x0
y6:
	GE = 1
	*(*int32)(unsafe.Add(a, uint32(nL))) = GE
	akV = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = akV + GE
	goto y7
y8:
	gt = GF << (uint(32-akX) % 32)
	goto y9
x1:
	ak5 = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	ak6 = *(*int32)(unsafe.Add(a, uint32(ak5)+68))
	ak7 = m.G1
	ak8 = *(*int32)(unsafe.Add(a, uint32(ak7+172)))
	if ak6 != ak8 {
		goto aa
	}
	goto x2
dW:
	if uint64(bB) < 18446743571198377984 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bB)&-1048576)))
	if da == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = D
	ald = int32(*(*uint8)(unsafe.Add(a, uint32(da)+273)))
	if ald != 1 {
		goto s
	}
	ale = *(*int32)(unsafe.Add(a, uint32(da)+28))
	if D == ale {
		goto za
	}
	m.StepsLeft = b - 1
	Fn1413(m, da, bx+12)
	a = m.M
	b = m.StepsLeft
	goto s
x3:
	alc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bB)&-1048576)))
	if alc != 0 {
		goto s
	}
	goto x4
za:
	*(*int32)(unsafe.Add(a, uint32(da)+28)) = 0
	goto s
x5:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	goto f
x6:
	gv = GH
	goto x7
x8:
	GO = int32(1) << (uint(GN) % 32)
	goto x9
d2:
	if uint32(nT) < 2 {
		goto f
	}
	if nT&1 != 0 {
		goto zb
	}
	*(*int32)(unsafe.Add(a, uint32(nU))) = 0
zc:
	all = *(*int32)(unsafe.Add(a, uint32(K)+12))
	G2 = 1
	G3 = all - G2
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = G3
	alm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aln = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aln != 0 {
		goto zd
	}
	gw = 0
ze:
	if base.B2i32(uint32(gw) < 5)|base.B2i32(uint32(int32(uint32(gw)>>2)) < uint32(G3)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	alo = Fn1135(m, K, int32(uint32(gw)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
ya:
	ali = *(*int32)(unsafe.Add(a, uint32(GL+GP)))
	if ali == nO {
		nT = nP
		nU = GM
		goto d2
	}
	goto yb
yd:
	alj = *(*int32)(unsafe.Add(a, uint32(GP+nS<<2)))
	if alj == nO {
		nT = nR
		nU = GV
		goto d2
	}
	goto ye
zb:
	GZ = 1
	*(*int32)(unsafe.Add(a, uint32(nU))) = GZ
	alk = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = alk + GZ
	goto zc
zd:
	gw = G2 << (uint(32-alm) % 32)
	goto ze
yf:
	alu = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	alv = *(*int32)(unsafe.Add(a, uint32(alu)+68))
	alw = m.G1
	alx = *(*int32)(unsafe.Add(a, uint32(alw+172)))
	if alv != alx {
		goto ab
	}
	goto yg
dX:
	if uint64(bC) < 18446743571198377984 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bC)&-1048576)))
	if dd == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = V
	alC = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+273)))
	if alC != 1 {
		goto t
	}
	alD = *(*int32)(unsafe.Add(a, uint32(dd)+28))
	if V == alD {
		goto zf
	}
	m.StepsLeft = b - 1
	Fn1413(m, dd, by+12)
	a = m.M
	b = m.StepsLeft
	goto t
yh:
	alB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bC)&-1048576)))
	if alB != 0 {
		goto t
	}
	goto yi
zf:
	*(*int32)(unsafe.Add(a, uint32(dd)+28)) = 0
	goto t
yj:
	nX = *(*int32)(unsafe.Add(a, uint32(gy)+32))
	alE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nX)+8))))
	if alE == 0 {
		goto a
	}
	alF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gy+int32(uint32(de)>>6)&16380-192)))))
	if int32(uint32(alF)>>(uint(int32(uint32(de)>>3))%32))&1 != 0 {
		goto a
	}
	alG = int32(*(*uint8)(unsafe.Add(a, uint32(nX)+16)))
	if alG == 1 {
		goto zg
	}
zh:
	alK = *(*int32)(unsafe.Add(a, uint32(nX)+4))
	alL = int32(*(*uint8)(unsafe.Add(a, uint32(de&-4096)+4)))
	alM = *(*int32)(unsafe.Add(a, uint32(alL<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, alK, de, alM)
	a = m.M
	b = m.StepsLeft
	Je = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(Je) < 18446743571198377984 {
		goto a
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Je)&-1048576)))
	if G5 == 0 {
		goto a
	}
	L = G5
	goto yk
zg:
	alH = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	alI = *(*int32)(unsafe.Add(a, uint32(alH)+68))
	alJ = *(*int32)(unsafe.Add(a, uint32(EE)))
	if alI != alJ {
		goto a
	}
	goto zh
yl:
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = 0
	goto a
ym:
	gz = G6
	goto yn
yo:
	Hd = int32(1) << (uint(Hc) % 32)
	goto yp
d3:
	if uint32(n3) < 2 {
		goto u
	}
	if n3&1 != 0 {
		goto zi
	}
	*(*int32)(unsafe.Add(a, uint32(n4))) = 0
zj:
	alT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Hp = 1
	Hq = alT - Hp
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Hq
	alU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	alV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if alV != 0 {
		goto zk
	}
	gA = 0
zl:
	if base.B2i32(uint32(gA) < 5)|base.B2i32(uint32(int32(uint32(gA)>>2)) < uint32(Hq)) != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	alW = Fn1135(m, L, int32(uint32(gA)>>1))
	a = m.M
	b = m.StepsLeft
	goto u
yq:
	alQ = *(*int32)(unsafe.Add(a, uint32(Ha+He)))
	if alQ == nY {
		n3 = nZ
		n4 = Hb
		goto d3
	}
	goto yr
yt:
	alR = *(*int32)(unsafe.Add(a, uint32(He+n2<<2)))
	if alR == nY {
		n3 = n1
		n4 = Hk
		goto d3
	}
	goto yu
zi:
	Ho = 1
	*(*int32)(unsafe.Add(a, uint32(n4))) = Ho
	alS = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = alS + Ho
	goto zj
zk:
	gA = Hp << (uint(32-alU) % 32)
	goto zl
wI:
	Hv = 1
	al2 = base.I32_div_u_s(Hu|2, int32(3))
	n7 = Hv << (uint(0-base.I32_clz(al2-Hv)) % 32)
	goto wJ
}
func Fn5243(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, n, o, E, c, F, aj, G, H, e, I, ak, J, al, f, am int32
	var K, an, b, ao, g, p, L, ap, q, N, r, aq, ar, as, s, at int32
	var au, h, av, aw, O, ax, ay, az, i, aA, P, t, aB, aC, u, Q int32
	var v, aD, aE, aF, w, aG, aH, j, aI, aJ, R, aK, k, aL, aM, S int32
	var aN, T, U, aO, aP, aQ, x, V, aR, W, y, X, aS, Y, aT, aU int32
	var aV, aW, aX, aY, z, Z, aa, ab, aZ, a0, ac, a1, a2, a3, a4, ad int32
	var ae, a5, a6, af, a7, a8, a9, ba, A, B, C, bb, bc, bd, be, bf int32
	var bg, bh, bi, ag int32
	var bj, ah, D, ai, bk int64
	l = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = l0
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = E
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = 8
	*(*int64)(unsafe.Add(a, uint32(l-G))) = 4294967296
	H = 12
	e = l - H
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 48
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	I = l - 16
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	ak = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = e
	J = *(*int32)(unsafe.Add(a, uint32(c)+112))
	al = *(*int32)(unsafe.Add(a, uint32(J)+60))
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = I
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	K = am + 72
	an = m.G0
	b = an - 80
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao + E
	g = o + 24
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	p = n + G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(L)+92))
	if ap == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	i = az
b:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if aA&32 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if P&3 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if t == 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+68)))
	if aB != 1 {
		goto a
	}
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+68)) = uint8(aC)
a:
	u = *(*int32)(unsafe.Add(a, uint32(f)+60))
	Q = u & 3
	if 2 <= uint32(Q) {
		goto h
	}
	w = u & -4
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if aG&1 != 0 {
		goto i
	}
	j = w
j:
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if aI&1 != 0 {
		goto k
	}
	R = j
l:
	aK = *(*int32)(unsafe.Add(a, uint32(R+32)))
	k = aK
c:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	S = *(*int32)(unsafe.Add(a, uint32(k+52)))
	if S != 0 {
		goto m
	}
	T = 0
n:
	U = T + aM
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	m.StepsLeft = d - 1
	Fn4321(m, c, l2, 8590516, b)
	a = m.M
	d = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if x == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+1))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aR) <= uint32(V) {
		goto d
	}
	W = x + 8
	if W != 0 {
		goto o
	}
	y = 4
p:
	if y != 0 {
		goto q
	}
	X = 4
r:
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(V<<2+X))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 24
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	ah = bj & 4294967288
	Y = base.I32_wrap_i64(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 52
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | -489626271744
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	D = *(*int64)(unsafe.Add(a, uint32(g)))
	if D&-4294967296 == -498216206336 {
		goto s
	}
	if D&-17179869184 == -532575944704 {
		goto t
	}
	m.StepsLeft = d - 1
	aY = Fn6871(m, c, g)
	a = m.M
	d = m.StepsLeft
	z = aY
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	Z = c + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	if z == 0 {
		goto v
	}
	ab = b + 12
	m.StepsLeft = d - 1
	Fn4330(m, 8460259, c, f, l2, 3, b+60, b+16, b - -64)
	a = m.M
	d = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	ac = b + 76
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ad = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if ad == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ae == 0 {
		goto e
	}
	m.StepsLeft = d - 1
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, ab, p, ac, K)
	a = m.M
	d = m.StepsLeft
	af = a5
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = af
	B = a9
	C = ba
f:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	m.G0 = b + 80
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(bi)+60)) = al
	ai = -523986010112
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ai
	if A != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = d
	return -506806140916
g:
	q = *(*int32)(unsafe.Add(a, uint32(f)+60))
	N = q & 3
	if 2 <= uint32(N) {
		goto y
	}
	s = q & -4
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if at&1 != 0 {
		goto z
	}
	h = s
A:
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if av&1 != 0 {
		goto B
	}
	O = h
C:
	ax = *(*int32)(unsafe.Add(a, uint32(O+32)))
	i = ax
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if N == 3 {
		goto D
	}
	r = q & -4
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if ar&1 == aq {
		i = r
		goto b
	}
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	i = as & -8
	goto b
z:
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	h = au & -8
	goto A
B:
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	O = aw & -8
	goto C
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if Q == 3 {
		goto E
	}
	v = u & -4
	aD = 0
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aE&1 == aD {
		k = v
		goto c
	}
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	k = aF & -8
	goto c
i:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	j = aH & -8
	goto j
k:
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	R = aJ & -8
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = aN + 33
	goto n
o:
	y = W
	goto p
q:
	X = y
	goto r
s:
	z = base.I32_wrap_i64(D)
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c + 48
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	m.StepsLeft = d - 1
	Fn6735(m, c, g, -1, b+76)
	a = m.M
	d = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 4
	A = 0
	B = c + 12
	C = aX
	goto f
v:
	A = 0
	B = Z
	C = aa
	goto f
e:
	m.StepsLeft = d - 1
	a6 = Fn6978(m, c, ab, p, ac, K)
	a = m.M
	d = m.StepsLeft
	af = a6
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bk = *(*int64)(unsafe.Add(a, uint32(ag)+72))
	*(*int64)(unsafe.Add(a, uint32(ag)+72)) = -523986010112
	m.StepsLeft = d
	return bk
}
func Fn7413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, afT, L, jM, bA, Af, dX, Ag, afU, afV, jN, Ah, Ai, Aj, afW, jO int32
	var Ak, afX, afY, jP, Al, Am, An, afZ, af0, jQ, Ao, Ap, Aq, Ar, As, af1 int32
	var bB, pW, af2, af3, cg, bC, At, pX, Au, Av, Aw, pY, Ax, Ay, Az, pZ int32
	var AA, p0, AB, p1, AC, AD, p2, eR, af4, af5, AE, af6, AF, p3, AG, AH int32
	var AI, jR, jS, hf, jT, p4, AJ, jU, ao, p5, p6, cV, dY, p7, jV, p8 int32
	var p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, az, bD, af7, af8, af9, hg int32
	var AK, AL, AM, aga, AN, AO, qj, AP, AQ, AR, AS, qk, AT, AU, AV, ql int32
	var AW, AX, AY, qm, AZ, A0, qn, eS, agb, agc, agd, hh, A1, A2, A3, jW int32
	var jX, jY, jZ, qo, dZ, A4, A5, A6, age, agf, agg, hi, A7, A8, A9, agh int32
	var h, N, X, T, f, al, Y, aV, C, D, E, U, V, Z, O, P int32
	var Q, R, aa, ab, aA, t, Ba, Bb, agi, agj, Bc, Bd, qp, Be, Bf, Bg int32
	var Bh, qq, Bi, Bj, Bk, qr, Bl, Bm, Bn, qs, Bo, Bp, qt, eT, agk, agl int32
	var agm, hj, Bq, Br, Bs, j0, j1, j2, j3, aL, qu, agn, ago, agp, hk, Bt int32
	var Bu, Bv, Bw, Bx, qv, By, Bz, BA, BB, qw, BC, BD, BE, qx, BF, BG int32
	var BH, qy, BI, BJ, qz, eU, agq, agr, ags, hl, BK, BL, BM, j4, j5, j6 int32
	var j7, qA, hm, agt, agu, agv, hn, BN, BO, BP, BQ, BR, agw, agx, ae, am int32
	var an, agy, agz, agA, ho, BS, BT, BU, agB, j8, agC, qB, z, BV, qC, BW int32
	var BX, BY, BZ, qD, B0, B1, B2, qE, B3, B4, B5, qF, B6, B7, qG, eV int32
	var agD, agE, qH, qI, B8, agF, B9, qJ, Ca, Cb, Cc, j9, agG, Cd, qK, Ce int32
	var Cf, Cg, Ch, qL, Ci, Cj, Ck, qM, Cl, Cm, Cn, qN, Co, Cp, qO, eW int32
	var agH, agI, qP, qQ, Cq, agJ, Cr, qR, Cs, Ct, Cu, agK, hp, agL, bE, Cv int32
	var qS, agM, agN, ka, Cw, Cx, Cy, hq, qT, Cz, qU, agO, agP, kb, CA, CB int32
	var CC, br, CD, kc, CE, agQ, agR, CF, agS, CG, qV, CH, CI, CJ, agT, agU int32
	var CK, agV, CL, qW, CM, CN, CO, agW, agX, agY, agZ, ag0, hr, CP, CQ, CR int32
	var ag1, kd, ag2, ke, kf, kg, kh, CS, dA, ag3, ag4, qX, qY, CT, ag5, CU int32
	var qZ, CV, CW, CX, CY, CZ, cW, q0, q1, q2, C0, C1, C2, C3, C4, q3 int32
	var hs, q4, C5, ki, ht, kj, q5, kk, kl, C6, C7, q6, q7, C8, C9, km int32
	var kn, Da, Db, q8, ko, ag6, ag7, Dc, Dd, kp, ag8, De, ag9, kq, eX, Df int32
	var aha, ahb, hu, ahc, bF, Dg, q9, ahd, ahe, kr, Dh, Di, Dj, hv, ra, Dk int32
	var rb, ahf, ahg, ks, Dl, Dm, Dn, bs, Do, rc, Dp, Dq, Dr, Ds, ahh, Dt int32
	var Du, rd, ahi, re, rf, ahj, ai, Dv, G, ahk, ahl, Dw, Dx, Dy, kt, ku int32
	var Dz, DA, DB, rg, ahm, ahn, DC, DD, DE, DF, rh, ri, aho, DG, DH, DI int32
	var rj, ahp, ahq, DJ, DK, ahr, DL, ahs, DM, aht, ahu, DN, ahv, DO, ahw, DP int32
	var DQ, DR, DS, ahx, l, H, ahy, DT, ahz, dB, ahA, DU, DV, rk, DW, DX int32
	var DY, ahB, kv, kw, rl, DZ, D0, cX, hw, hx, D1, D2, rm, rn, ahC, D3 int32
	var D4, D5, D6, ro, rp, ahD, D7, D8, rq, kx, ahE, D9, rr, Ea, ahF, Eb int32
	var Ec, eY, hy, d0, Ed, Ee, bt, eZ, ahG, Ef, Eg, Eh, ahH, ahI, ch, e0 int32
	var ky, Ei, Ej, hz, hA, Ek, rs, El, Em, ahJ, rt, En, ahK, kz, ahL, Eo int32
	var kA, bu, ahM, ahN, ru, Ep, ahO, ahP, Eq, ahQ, ahR, Er, ahS, ahT, Es, ahU int32
	var ahV, hB, rv, ahW, Et, Eu, e1, ahX, kB, kC, rw, Ev, rx, Ew, Ex, Ey int32
	var ahY, ahZ, ah0, Ez, ah1, ah2, ah3, ah4, ah5, ah6, ah7, ah8, EA, ah9, aia, aib int32
	var EB, aic, kD, aid, aie, kE, aif, aig, kF, aih, EC, aii, kG, aij, ry, aik int32
	var rz, ail, ED, aim, ain, aio, aip, aiq, air, ais, d1, ait, aiu, aiv, aiw, EE int32
	var aix, EF, aiy, aiz, EG, aiA, aiB, EH, aiC, aiD, aiE, EI, aiF, aiG, EJ, aiH int32
	var EK, rA, aiI, kH, EL, EM, d2, EN, e2, EO, EP, rB, aiJ, EQ, rC, aiK int32
	var kI, ER, ES, d3, ET, e3, kJ, EU, aiL, kK, e4, e5, e6, e7, e8, e9 int32
	var dC, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, EV, EW, hC, kL, kM, rD, kN, kO, kP, rE, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, aiM, dD int32
	var hD, hE, hF, dE, hG, hH, hI, rF, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, hX, rG, aiN, aiO, rH, EX, aiP, EY, rI, EZ int32
	var E0, E1, d4, d5, d6, fs, d7, w, d8, d9, ea, S, ft, eb, ec, ed int32
	var ee, cY, cZ, ef, eg, eh, ei, ej, c0, ek, E2, E3, aiQ, aiR, aiS, aiT int32
	var E4, E5, E6, k7, k8, E7, E8, aiU, aiV, E9, Fa, Fb, Fc, rJ, rK, aiW int32
	var Fd, Fe, aiX, aiY, Ff, Fg, aiZ, Fh, ai0, ai1, ai2, Fi, ai3, Fj, ai4, c1 int32
	var c2, c3, dF, c4, aW, dG, dH, dI, c5, dJ, c6, c7, dK, c8, c9, ci int32
	var cj, da, db, dc, dd, de, df, dg, Fk, Fl, Fm, Fn, ai5, k9, ai6, ai7 int32
	var la, ai8, lb, lc, ld, le, Fo, el, ai9, aja, rL, rM, Fp, ajb, Fq, rN int32
	var Fr, Fs, Ft, ck, lf, lg, ajc, ajd, aje, Fu, ajf, Fv, Fw, rO, Fx, ajg int32
	var Fy, rP, hY, Fz, ajh, aji, rQ, rR, FA, cl, bG, FB, rS, FC, FD, FE int32
	var FF, rT, FG, FH, FI, rU, FJ, FK, FL, rV, FM, FN, rW, fu, ajj, ajk int32
	var ajl, hZ, FO, FP, FQ, lh, li, lj, lk, FR, em, ajm, ajn, ajo, h0, FS int32
	var FT, FU, au, ll, lm, ajp, ajq, ajr, FV, ajs, FW, FX, rX, FY, ajt, FZ int32
	var rY, h1, F0, aju, ajv, rZ, r0, ln, bH, W, en, ajw, ajx, F1, F2, F3 int32
	var F4, F5, r1, r2, F6, F7, ajy, ajz, F8, F9, Ga, Gb, Gc, r3, r4, Gd int32
	var Ge, ajA, ajB, Gf, r5, ajC, ajD, Gg, Gh, Gi, Gj, r6, r7, Gk, Gl, Gm int32
	var r8, ajE, ajF, Gn, Go, Gp, Gq, r9, sa, Gr, Gs, ajG, Gt, Gu, Gv, h2 int32
	var Gw, Gx, ajH, ajI, ajJ, ajK, Gy, Gz, GA, GB, sb, sc, GC, GD, ajL, ajM int32
	var GE, GF, GG, GH, sd, se, GI, GJ, ajN, dL, dM, dh, GK, GL, aM, fv int32
	var fw, di, F, sf, lo, fx, eo, lp, fy, ep, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, ajO, ajP, ajQ, ajR, ajS, h3, GM, GN, GO, ajT, ajU int32
	var ajV, fK, h4, h5, h6, ajW, GP, GQ, GR, GS, GT, GU, GV, sg, GW, GX int32
	var GY, GZ, G1, G2, G3, G4, ajX, sh, G5, si, sj, G6, G7, sk, G8, fL int32
	var G9, Ha, Hb, sl, Hc, Hd, sm, sn, He, Hf, so, Hg, fM, Hh, Hi, Hj int32
	var eq, Hk, sp, ajY, Hl, ax, aX, Hm, ajZ, aj0, Hn, aj1, sq, aj2, Ho, lq int32
	var lr, Hp, Hq, aj3, aj4, h7, bI, h8, Hr, fN, ls, sr, lt, Hs, Ht, aj5 int32
	var aj6, Hu, aj7, aj8, aj9, aka, akb, akc, aB, ss, akd, st, Hv, ake, su, Hw int32
	var lu, lv, Hx, Hy, akf, akg, h9, bJ, ia, Hz, fO, lw, sv, lx, HA, HB int32
	var akh, aki, HC, akj, akk, akl, akm, akn, ako, aC, sw, akp, sx, HD, sy, akq int32
	var HE, ly, lz, sz, HF, akr, sA, HG, HH, HI, HJ, aks, sB, HK, ib, bK int32
	var ic, HL, fP, lA, sC, lB, HM, HN, akt, aku, HO, akv, akw, akx, aky, akz int32
	var akA, aD, sD, akB, lC, HP, akC, HQ, HR, HS, id, bL, ie, HT, fQ, lD int32
	var sE, lE, HU, HV, akD, akE, HW, akF, akG, akH, akI, akJ, akK, aE, sF, akL int32
	var akM, akN, akO, ig, HX, HY, HZ, akP, lF, akQ, akR, lG, akS, akT, lH, akU int32
	var H0, H1, H2, H3, H4, H5, H6, H7, sG, H8, H9, Ia, Ib, Ic, Id, Ie int32
	var If, Ig, Ih, Ii, akV, Ij, aY, aZ, a0, a1, aF, a2, a3, a4, aN, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, cm, akW, sH, cn, sI, Ik int32
	var akX, akY, ih, Il, sJ, Im, lI, In, sK, Io, sL, Ip, Iq, Ir, akZ, Is int32
	var It, Iu, Iv, Iw, sM, sN, sO, Ix, ak0, Iy, Iz, IA, sP, sQ, IB, ak1 int32
	var ak2, IC, ID, ak3, ak4, lJ, ak5, IE, ak6, IF, IG, ak7, bM, IH, ak8, ak9 int32
	var ala, II, alb, bg, IJ, alc, IK, IL, IM, IN, IO, IP, IQ, IR, ald, bN int32
	var IS, IT, ale, alf, alg, IU, alh, bh, IV, ali, IW, IX, IY, IZ, I0, I1 int32
	var I2, I3, alj, er, fR, fS, ii, dj, ij, es, ik, lK, lL, lM, lN, lO int32
	var il, lP, lQ, lR, lS, lT, lU, bO, I4, alk, all, alm, I5, aln, bi, I6 int32
	var alo, I7, I8, I9, Ja, Jb, Jc, Jd, Je, alp, Jf, alq, alr, dN, Jg, Jh int32
	var Ji, Jj, fT, sR, als, alt, alu, Jk, alv, fU, sS, alw, alx, aly, Jl, Jm int32
	var Jn, c, j, aj, sT, d, dk, sU, alz, alA, co, bP, Jo, sV, Jp, Jq int32
	var Jr, Js, sW, Jt, Ju, Jv, sX, Jw, sY, Jx, sZ, Jy, Jz, s0, fV, alB int32
	var alC, JA, alD, JB, s1, JC, JD, JE, lV, lW, im, lX, s2, JF, s3, JG int32
	var lY, JH, alE, alF, alG, alH, s4, JI, alI, JJ, s5, JK, lZ, JL, JM, alJ int32
	var av, alK, alL, s6, JN, alM, JO, s7, JP, l3, JQ, bj, alN, alO, s8, JR int32
	var alP, JS, s9, JT, l4, JU, ta, JV, bQ, alQ, alR, tb, JW, tc, td, JX int32
	var JY, JZ, te, tf, J0, J1, tg, th, J2, J3, ti, in, J4, tj, fW, fX int32
	var alS, alT, alU, io, J5, J6, J7, alV, alW, alX, ip, J8, J9, Ka, alY, tk int32
	var alZ, iq, bR, Kb, Kc, Kd, ir, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km int32
	var Kn, Ko, Kp, Kq, l5, l6, l7, Kr, fY, Ks, Kt, l8, Ku, fZ, al0, Kv int32
	var Kw, Kx, dl, Ky, Kz, tl, tm, KA, KB, tn, to, tp, tq, tr, l9, KC int32
	var KD, ts, tt, KE, f0, tu, al1, KF, KG, al2, al3, KH, KI, KJ, al4, KK int32
	var al5, al6, al7, al8, is, KL, KM, KN, KO, tv, ma, KP, it, KQ, KR, al9 int32
	var KS, KT, ama, amb, amc, amd, iu, KU, KV, KW, ame, amf, amg, amh, iv, KX int32
	var KY, KZ, tw, ami, amj, mb, iw, mc, md, me, K0, mf, K1, K2, f1, amk int32
	var aml, amm, amn, ix, K3, K4, K5, K6, K7, tx, dm, K8, K9, ty, tz, La int32
	var Lb, tA, tB, tC, tD, tE, mg, Lc, Ld, tF, tG, Le, iy, mh, amo, Lf int32
	var Lg, amp, amq, Lh, Li, Lj, amr, iz, Lk, ams, amt, amu, iA, Ll, Lm, Ln int32
	var amv, Lo, amw, amx, amy, iB, Lp, Lq, Lr, amz, mi, amA, Ls, dn, iC, Lt int32
	var Lu, Lv, Lw, ag, ah, Lx, iD, f2, Ly, Lz, amB, amC, LA, LB, amD, amE int32
	var amF, LC, amG, f3, tH, amH, amI, amJ, LD, LE, LF, mj, mk, ml, amK, LG int32
	var amL, amM, LH, amN, LI, mm, LJ, LK, LL, LM, amO, LN, amP, tI, dO, amQ int32
	var amR, amS, amT, LO, LP, LQ, et, eu, cp, LR, mn, amU, mo, LS, amV, amW int32
	var tJ, amX, LT, LU, tK, tL, tM, LV, LW, LX, tN, LY, tO, LZ, L0, amY int32
	var mp, tP, iE, amZ, L5, am0, am1, L8, L9, Ma, am2, Mb, am3, tQ, Mc, Md int32
	var Me, Mf, tR, am4, iF, mq, tS, tT, Mg, am5, am6, Mh, am7, am8, am9, Mi int32
	var ana, f4, tU, anb, anc, and, Mj, Mk, Ml, Mm, ane, anf, Mn, Mo, ang, anh int32
	var ani, anj, iG, Mp, Mq, Mr, ank, tV, anl, anm, iH, bS, iI, Ms, f5, mr int32
	var tW, ms, Mt, Mu, ann, ano, Mv, anp, anq, anr, ans, ant, anu, aG, tX, tY int32
	var anv, f6, tZ, anw, anx, anz, Mw, Mx, My, anA, anB, anC, anD, iJ, Mz, MA int32
	var MB, anE, anF, anG, anH, iK, MC, MD, ME, anI, mt, anJ, anK, mu, anL, anM int32
	var mv, anN, anO, mw, anP, iL, mx, MF, t0, cq, anQ, anR, cr, bT, MG, t1 int32
	var MH, MI, MJ, MK, t2, ML, MM, MN, t3, MO, t4, MP, t5, MQ, MR, t6 int32
	var f7, anS, anT, anU, iM, MS, MT, MU, my, mz, iN, mA, MV, MW, mB, mC int32
	var t7, anV, mD, anW, anX, anY, iO, MX, MY, MZ, anZ, M0, an0, M1, iP, an1 int32
	var iQ, f8, cs, bU, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd int32
	var Ne, Nf, Ng, Nh, Ni, mE, mF, mG, mH, Nj, an2, an3, Nk, an4, an5, an6 int32
	var an7, dP, dQ, an8, an9, mI, Nl, Nm, Nn, mJ, aoa, aob, aoc, iR, f9, ct int32
	var bV, No, Np, Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC int32
	var ND, NE, mK, mL, mM, mN, NF, aod, aoe, NG, aof, aog, aoh, aoi, dR, dS int32
	var aoj, aok, mO, NH, NI, NJ, mP, NK, aol, aom, aon, aoo, aop, aoq, NL, NM int32
	var aor, aos, aot, aou, aov, NN, NO, aow, ga, t8, aox, aoy, aoz, NP, NQ, NR int32
	var NS, t9, aoA, aoB, cu, bW, NT, ua, NU, NV, NW, NX, ub, NY, NZ, N0 int32
	var uc, N1, N2, N3, ud, N4, N5, ue, gb, aoC, aoD, aoE, iS, N6, N7, N8 int32
	var mQ, mR, mS, mT, uf, mU, ug, mV, uh, N9, mW, aoF, aoG, aoH, iT, Oa int32
	var Ob, Oc, Od, aoI, aoJ, Oe, mX, Of, Og, Oh, Oi, Oj, ui, aoK, Ok, bv int32
	var aoL, aO, Ol, uj, aoM, aoN, aoO, gc, Om, do, On, Oo, uk, ul, Op, Oq int32
	var um, un, uo, up, uq, mY, Or, Os, ur, us, Ot, iU, aoP, Ou, aoQ, aoR int32
	var aoS, Ov, mZ, aoT, aoU, aoV, aoW, ev, m0, m1, ut, aoX, uu, aoY, Ow, dT int32
	var gd, dU, Ox, m2, ge, aoZ, Oy, Oz, OA, OB, OC, OD, OE, ao0, OF, ao1 int32
	var ao2, ao3, ao4, ao5, gf, uv, ao6, ao7, ao8, OG, OH, OI, dp, ao9, x, apa int32
	var apb, cv, bX, OJ, uw, OK, OL, OM, ux, ON, OO, OP, uy, OQ, OR, OS int32
	var uz, OT, OU, uA, gg, apc, apd, ape, OV, uB, OW, OX, OY, m3, m4, m5 int32
	var m6, OZ, m7, m8, m9, uC, apf, na, apg, aph, uD, O0, api, uE, O1, O2 int32
	var O3, O4, apj, apk, O5, uF, apl, apm, apn, apo, app, apq, uG, apr, aps, apt int32
	var O6, apu, O7, uH, O8, O9, Pa, apv, uI, apw, Pb, Pc, iV, Pd, apx, apy int32
	var apz, apA, apB, Pe, apC, gh, uJ, apD, apE, apF, Pf, Pg, Ph, bw, apG, dV int32
	var uK, nb, apH, apI, apJ, apK, Pi, apL, apM, uL, uM, nc, apN, apO, apP, gi int32
	var uN, apQ, apR, apS, Pj, Pk, Pl, apT, apU, apV, apW, apX, uO, uP, Pm, apY int32
	var uQ, Pn, Po, Pp, Pq, ew, apZ, nd, ap0, dq, gj, aw, ap1, ap2, cw, bY int32
	var Pr, uR, Ps, Pt, Pu, uS, Pv, Pw, Px, uT, Py, Pz, PA, uU, PB, PC int32
	var uV, gk, ap3, ap4, ap5, PD, uW, PE, PF, PG, ne, nf, ng, nh, PH, ni int32
	var nj, nk, uX, ap6, nl, ap7, ap8, PI, PJ, ap9, uY, PK, PL, PM, PN, aqa int32
	var aqb, PO, aqc, af, aqd, aqe, uZ, PP, PQ, aqf, nm, aqg, aqh, aqi, u0, aqj int32
	var cx, PR, aqk, aql, aqm, PS, aqn, bk, PT, aqo, PU, PV, PW, PX, PY, PZ int32
	var P0, P1, aqp, aqq, u1, aqr, nn, u2, aqs, P2, u3, aqt, aqu, P3, u4, aqv int32
	var cy, P4, aqw, aqx, aqy, P5, aqz, u5, P6, P7, aqA, aqB, P8, aqC, P9, u6 int32
	var aqD, cz, Qa, aqE, aqF, aqG, Qb, aqH, u7, Qc, Qd, aqI, Qe, aqJ, aqK, aqL int32
	var aqM, aqN, Qf, aqO, gl, u8, aqP, aqQ, aqR, Qg, Qh, Qi, aqS, Qj, aqT, Qk int32
	var u9, aqU, cA, Ql, aqV, aqW, aqX, Qm, aqY, va, Qn, Qo, aqZ, bZ, aq0, no int32
	var aq1, dr, aq2, n, aq3, aq4, cB, b0, Qp, vb, Qq, Qr, Qs, vc, Qt, Qu int32
	var Qv, vd, Qw, Qx, Qy, ve, Qz, QA, vf, gm, aq5, aq6, aq7, QB, vg, QC int32
	var QD, QE, np, nq, nr, ns, QF, nt, iW, nu, vh, aq8, nv, aq9, ara, vi int32
	var QG, arb, vj, QH, QI, QJ, QK, arc, ard, QL, ex, ds, QM, are, arf, iX int32
	var arg, b1, QN, vk, arh, ari, nw, QO, QP, QQ, iY, vl, QR, vm, arj, ark int32
	var nx, QS, QT, QU, bx, iZ, arl, arm, QV, arn, QW, vn, QX, QY, QZ, aro int32
	var Q0, ny, arp, arq, Q1, arr, Q2, vo, Q3, Q4, Q5, ars, art, Q6, aru, Q7 int32
	var vp, Q8, Q9, Ra, arv, arw, arx, gn, Rb, Rc, Rd, vq, vr, Re, Rf, vs int32
	var vt, vu, vv, vw, nz, Rg, Rh, vx, vy, Ri, i0, ary, Rj, arz, arA, Rk int32
	var Rl, arB, vz, Rm, arC, Rn, by, Ro, Rp, Rq, Rr, Rs, i1, Rt, vA, Ru int32
	var Rv, arD, arE, arF, Rw, Rx, Ry, arG, arH, arI, Rz, RA, arJ, arK, arL, arM int32
	var arN, RB, RC, arO, gp, vB, arP, arQ, arR, RD, RE, RF, vC, aP, cC, arS int32
	var i, arT, arU, cD, b2, RG, vD, RH, RI, RJ, vE, RK, RL, RM, vF, RN int32
	var RO, RP, vG, RQ, RR, vH, gq, arV, arW, arX, RS, vI, RT, RU, RV, nA int32
	var nB, nC, nD, vJ, nE, I, arY, arZ, vK, vL, RW, ar0, vM, RX, RY, RZ int32
	var R0, R1, ar1, ar2, ar3, ar4, vN, R2, ar5, R3, vO, R4, R5, R6, R7, ey int32
	var b3, R8, R9, Sa, Sb, Sc, Sd, Se, Sf, vP, Sg, Sh, Si, ar6, ar7, Sj int32
	var Sk, vQ, Sl, Sm, Sn, So, ar8, Sp, nF, gr, Sq, Sr, ar9, vR, vS, nG int32
	var Ss, St, asa, asb, Su, Sv, Sw, Sx, Sy, vT, Sz, SA, aQ, nH, SB, vU int32
	var SC, vV, SD, vW, vX, asc, SE, SF, vY, vZ, v0, SG, SH, SI, v1, SJ int32
	var v2, SK, SL, SM, SN, v3, SO, v4, v5, SP, asd, gs, v6, v7, v8, v9 int32
	var SQ, wa, wb, ase, SR, SS, wc, wd, we, ST, SU, SV, wf, SW, wg, SX int32
	var wh, SY, asf, nI, nJ, asg, ash, asi, asj, wi, SZ, ask, S0, wj, S1, S2 int32
	var S3, wk, gt, i2, wl, wm, asl, asm, S4, S5, S6, i3, wn, S7, wo, S8 int32
	var S9, Ta, Tb, Tc, Td, wp, wq, wr, ws, Te, asn, aso, Tf, Tg, asp, asq int32
	var wt, Th, Ti, Tj, asr, Tk, Tl, Tm, i4, wu, Tn, wv, To, Tp, Tq, Tr int32
	var Ts, Tt, ww, wx, wy, wz, Tu, gu, gv, ez, gw, gx, ass, q, p, ast int32
	var asu, wA, Tv, asv, Tw, wB, Tx, Ty, Tz, asw, eA, TA, wC, TB, TC, TD int32
	var TE, wD, TF, TG, TH, wE, TI, TJ, TK, wF, TL, TM, wG, gy, asx, asy int32
	var asz, i5, TN, TO, TP, TQ, wH, TR, TS, TT, TU, wI, TV, TW, TX, wJ int32
	var TY, TZ, T0, wK, T1, T2, wL, gz, asA, asB, asC, i6, T3, T4, T5, T6 int32
	var wM, T7, T8, T9, Ua, wN, Ub, Uc, Ud, wO, Ue, Uf, Ug, wP, Uh, Ui int32
	var wQ, gA, asD, asE, asF, i7, Uj, Uk, Ul, Um, wR, Un, Uo, Up, Uq, wS int32
	var Ur, Us, Ut, wT, Uu, Uv, Uw, wU, Ux, Uy, wV, gB, asG, asH, asI, i8 int32
	var Uz, UA, UB, UC, wW, UD, UE, UF, UG, wX, UH, UI, UJ, wY, UK, UL int32
	var UM, wZ, UN, UO, w0, gC, asJ, asK, asL, i9, UP, UQ, UR, asM, asN, asO int32
	var ja, US, UT, UU, nK, nL, nM, nN, UV, nO, asP, asQ, asR, asS, jb, UW int32
	var UX, UY, asT, asU, eB, UZ, asV, asW, asX, U0, w1, asY, asZ, as0, U1, jc int32
	var as1, as2, U2, U3, U4, as3, U5, U6, nP, nQ, nR, nS, U7, nT, as4, as5 int32
	var as6, as7, jd, U8, U9, Va, as8, Vb, as9, ata, eC, Vc, atb, atc, atd, Vd int32
	var w2, ate, atf, atg, Ve, je, ath, ati, Vf, Vg, Vh, atj, Vi, Vj, nU, nV int32
	var nW, nX, Vk, w3, atk, atl, atm, atn, jf, Vl, Vm, Vn, eD, Vo, ato, atp int32
	var atq, Vp, w4, atr, ats, att, Vq, jg, atu, atv, Vr, Vs, Vt, atw, Vu, Vv int32
	var nY, nZ, n0, n1, Vw, n2, atx, aty, atz, atA, jh, Vx, Vy, Vz, atB, VA int32
	var eE, VB, atC, atD, atE, VC, w5, atF, atG, atH, VD, ji, atI, atJ, VE, VF int32
	var VG, atK, VH, VI, n3, n4, n5, n6, VJ, n7, atL, atM, atN, atO, jj, VK int32
	var VL, VM, atP, VN, atQ, eF, VO, atR, atS, atT, VP, w6, atU, atV, atW, VQ int32
	var jk, atX, atY, VR, VS, VT, atZ, VU, VV, ac, at0, w7, n8, VW, at1, at2 int32
	var VX, at3, at4, at5, VY, at6, gD, w8, at7, at8, at9, VZ, V0, V1, cE, cF int32
	var cG, b4, cH, cI, V2, e, o, cJ, n9, ak, oa, dt, aua, ap, aub, auc int32
	var cK, b5, V3, w9, V4, V5, V6, xa, V7, V8, V9, xb, Wa, Wb, Wc, xc int32
	var Wd, We, xd, gE, aud, aue, auf, Wf, xe, Wg, Wh, Wi, ob, oc, od, oe int32
	var of, og, aug, auh, aui, xf, Wj, auj, Wk, xg, Wl, Wm, Wn, auk, Wo, Wp int32
	var xh, Wq, Wr, aul, xi, aum, aun, auo, aup, xj, Ws, auq, Wt, xk, Wu, Wv int32
	var Ww, aur, aus, aut, auu, jl, Wx, Wy, Wz, auv, auw, aux, auy, auz, WA, WB int32
	var auA, gF, xl, auB, auC, auD, WC, WD, WE, aR, auE, oh, auF, cL, auG, g int32
	var auH, auI, cM, b6, WF, xm, WG, WH, WI, xn, WJ, WK, WL, xo, WM, WN int32
	var WO, xp, WP, WQ, xq, gG, auJ, auK, auL, WR, xr, WS, WT, WU, oi, oj int32
	var ok, ol, WV, dW, auM, auN, xs, xt, WW, auO, xu, WX, WY, WZ, auP, ay int32
	var W0, auQ, W1, W2, xv, W3, W4, W5, W6, auR, auS, om, xw, W7, on, W8 int32
	var xx, W9, auT, A, u, Xa, auU, auV, auW, auX, Xb, Xc, auY, auZ, au0, Xd int32
	var au1, au2, au3, au4, Xe, Xf, Xg, au5, Xh, au6, au7, au8, au9, Xi, Xj, ava int32
	var xy, Xk, xz, Xl, Xm, eG, Xn, Xo, avb, Xp, Xq, avc, xA, xB, xC, xD int32
	var Xr, xE, Xs, xF, B, v, Xt, avd, ave, avf, avg, Xu, Xv, avh, avi, avj int32
	var Xw, avk, avl, avm, avn, Xx, Xy, Xz, avo, XA, avp, avq, avr, avs, XB, XC int32
	var avt, XD, XE, XF, XG, eH, XH, XI, avu, XJ, XK, oo, avv, du, avw, XL int32
	var xG, xH, xI, XM, XN, XO, XP, XQ, xJ, jm, xK, XR, op, jn, oq, xL int32
	var xM, xN, XS, XT, xO, xP, XU, XV, xQ, xR, XW, XX, xS, or, os, XY int32
	var eI, dv, dw, XZ, X0, aq, b7, X1, xT, X2, X3, X4, X5, xU, X6, X7 int32
	var X8, xV, X9, Ya, Yb, xW, Yc, Yd, xX, gH, avx, avy, Ye, avz, Yf, xY int32
	var Yg, Yh, Yi, ot, ou, ov, ow, aH, jo, jp, Yj, avA, avB, avC, xZ, Yk int32
	var avD, Yl, x0, Ym, Yn, Yo, Yp, Yq, x1, Yr, Ys, Yt, Yu, x2, Yv, Yw int32
	var Yx, x3, Yy, Yz, YA, x4, YB, YC, x5, gI, avE, avF, avG, jq, YD, YE int32
	var YF, avH, avI, YG, avJ, YH, x6, YI, YJ, YK, ox, oy, oz, oA, jr, js int32
	var avK, avL, avM, x7, YL, avN, YM, x8, YN, YO, YP, avO, avP, avQ, avR, avS int32
	var gJ, YQ, YR, YS, x9, ya, YT, YU, yb, yc, yd, ye, yf, oB, YV, YW int32
	var yg, yh, YX, jt, avT, YY, avU, avV, YZ, avW, yi, avX, avY, Y0, avZ, yj int32
	var Y1, Y2, av0, ju, av1, b8, Y3, yk, av2, av3, oC, Y4, Y5, Y6, jv, yl int32
	var Y7, ym, av4, av5, oD, Y8, Y9, Za, bz, av6, av7, av8, Zb, av9, Zc, yn int32
	var Zd, Ze, Zf, Zg, yo, awa, awb, yp, Zh, awc, Zi, yq, Zj, Zk, Zl, Zm int32
	var awd, Zn, awe, awf, yr, Zo, awg, Zp, ys, Zq, Zr, Zs, yt, awh, yu, Zt int32
	var awi, Zu, awj, awk, awl, awm, awn, oE, awo, cN, b9, Zv, yv, Zw, Zx, Zy int32
	var Zz, yw, ZA, ZB, ZC, yx, ZD, ZE, ZF, yy, ZG, ZH, yz, gK, awp, awq int32
	var yA, ZI, awr, ZJ, yB, ZK, ZL, ZM, oF, oG, oH, oI, jw, dx, aws, awt int32
	var awu, jx, ZN, ZO, ZP, awv, aww, awx, ZQ, cO, ca, ZR, yC, ZS, ZT, ZU int32
	var ZV, yD, ZW, ZX, ZY, yE, ZZ, Z0, Z1, yF, Z2, Z3, yG, gL, awy, awz int32
	var awA, jy, Z4, Z5, Z6, oJ, oK, oL, oM, Z7, gM, awB, awC, awD, awE, jz int32
	var Z8, Z9, aaa, awF, awG, awH, aab, awI, aac, awJ, aad, awK, oN, awL, aae, yH int32
	var awM, aaf, awN, aag, awO, gN, aah, aai, aaj, yI, yJ, aak, aal, yK, yL, yM int32
	var yN, yO, oO, aam, aan, yP, yQ, aao, jA, awP, aap, awQ, awR, awS, awT, aaq int32
	var awU, awV, awW, J, y, aar, awX, awY, awZ, aw0, aas, aat, aw1, aw2, aw3, aau int32
	var aw4, aw5, aw6, aw7, aav, aaw, aax, aw8, aay, aw9, axa, axb, axc, aaz, aaA, axd int32
	var axe, ad, aaB, aaC, axf, aaD, aaE, axg, axh, axi, axj, axk, aaF, axl, gO, yR int32
	var axm, axn, axo, aaG, aaH, aaI, aI, dy, axp, bl, axq, axr, cP, cb, aaJ, aaK int32
	var aaL, aaM, aaN, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, gP int32
	var axs, axt, axu, aa0, yS, aa1, aa2, aa3, oP, oQ, oR, aa4, axv, aa5, axw, axx int32
	var axy, axz, aa6, aa7, axA, gQ, yT, axB, axC, axD, aa8, aa9, aba, eJ, axE, axF int32
	var jB, axG, k, aJ, axH, cQ, cc, abb, abc, abd, abe, abf, abg, abh, abi, abj int32
	var abk, abl, abm, abn, abo, abp, abq, abr, gR, axI, axJ, axK, abs, yU, abt, abu int32
	var abv, oS, oT, oU, yV, gS, abw, ar, cd, abx, yW, aby, abz, abA, abB, yX int32
	var abC, abD, abE, yY, abF, abG, abH, yZ, abI, abJ, y0, gT, axL, axM, y1, abK int32
	var axN, y2, abL, abM, abN, oV, oW, oX, oY, bm, eK, axO, axP, axQ, axR, abO int32
	var axS, abP, y3, abQ, abR, abS, abT, abU, abV, abW, abX, abY, abZ, ab0, ab1, ab2 int32
	var ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, gU, axT, axU, acb, axV, acc, y4, acd int32
	var ace, acf, oZ, o0, o1, o2, axW, aS, acg, ach, aci, y5, y6, K, ce, acj int32
	var y7, ack, acl, acm, acn, y8, aco, acp, acq, y9, acr, acs, act, za, acu, acv int32
	var zb, gV, axX, axY, zc, acw, axZ, acx, zd, acy, acz, acA, o3, o4, o5, o6 int32
	var bn, o7, ax0, ax1, ze, acB, ax2, acC, zf, acD, acE, acF, acG, zg, acH, acI int32
	var acJ, acK, zh, acL, acM, acN, zi, acO, acP, acQ, zj, acR, acS, zk, o8, o9 int32
	var pa, pb, bo, acT, acU, gW, ax3, ax4, zl, acV, ax5, acW, zm, acX, acY, acZ int32
	var ac0, zn, ac1, ac2, ac3, ac4, zo, ac5, ac6, ac7, zp, ac8, ac9, ada, zq, adb int32
	var adc, zr, pc, pd, pe, pf, add, zs, eL, ax6, ax7, zt, ade, ax8, adf, zu int32
	var adg, adh, adi, adj, adk, adl, adm, bp, pg, gX, adn, ado, zv, adp, zw, adq int32
	var adr, zx, ax9, ads, adt, zy, zz, adu, zA, adv, adw, adx, aya, eM, zB, zC int32
	var zD, zE, ady, adz, zF, ayb, adA, ph, zG, gY, ayc, adB, adC, adD, adE, pi int32
	var adF, pj, ayd, aye, adG, adH, zH, zI, adI, zJ, adJ, adK, adL, adM, zK, adN int32
	var adO, zL, adP, zM, zN, adQ, ayf, ayg, ayh, adR, adS, ayi, ayj, adT, adU, zO int32
	var adV, adW, ayk, adX, adY, zP, zQ, adZ, zR, ad0, ad1, ad2, ad3, zS, ad4, ad5 int32
	var zT, ad6, zU, zV, ad7, ayl, dz, gZ, g0, ad8, ad9, aym, g1, ayn, aT, aK int32
	var aea, pk, cR, cS, cT, as, cU, ayo, zW, ayp, aeb, aec, pl, zX, ayq, aed int32
	var aee, ayr, aef, aeg, at, g2, pm, bq, pn, ays, zY, po, ayt, cf, aeh, aei int32
	var ayu, ayv, ayw, zZ, aej, aek, ayx, ael, pp, ayy, ayz, ayA, pq, ayB, ayC, ayD int32
	var z0, aem, z1, aen, pr, ayE, z2, ayF, aeo, z3, ps, aep, ayG, aeq, aer, ayH int32
	var aes, aet, pt, pu, jC, pv, pw, g3, jD, g4, aeu, ayI, aev, ayJ, ayK, ayL int32
	var ayM, ayN, ayO, ayP, jE, aew, aex, aey, ayQ, ayR, aez, ayS, aeA, z4, aeB, aeC int32
	var aeD, r, s, aeE, ayT, px, ayU int32
	var aeF, aeG, py, aeH, aeI, ayV, aeJ, ayW, ayX, ayY, ayZ, ay0, pz, aeK, aeL, ay1 int64
	var aeM, aeN, ay2, ay3, ay4, ay5, aeO, aeP, aeQ, aeR, ay6, aeS, ay7, ay8, ay9, aza int64
	var azb, azc, azd, aze, azf, azg, aeT, aeU, aeV, aeW, pA, pB, aeX, jF, g5, aeY int64
	var aeZ, ae0, ae1, z5, ae2, pC, ae3, ae4, pD, pE, ae5, jG, g6, ae6, ae7, ae8 int64
	var ae9, z6, afa, pF, afb, afc, azh, azi, pG, pH, afd, jH, g7, afe, aff, afg int64
	var afh, z7, afi, pI, afj, afk, pJ, pK, afl, jI, g8, afm, afn, afo, afp, z8 int64
	var afq, pL, afr, afs, azj, azk, azl, azm, azn, azo, azp, azq, azr, azs, azt, azu int64
	var azv, azw, azx, azy, azz, azA, azB, azC, azD, azE, azF, azG, azH, azI, azJ, azK int64
	var pM, aft, jJ, g9, afu, afv, afw, afx, z9, afy, pN, afz, afA, eN, afB, afC int64
	var jK, azL, azM, azN, azO, azP, azQ, azR, azS, azT, azU, azV, azW, ha, azX, azY int64
	var azZ, az0, Aa, az1, az2, az3, az4, az5, az6, az7, pO, afD, afE, az8, afF, eO int64
	var afG, jL, az9, aAa, afH, afI, aAb, aAc, aAd, aAe, afJ, aAf, aAg, aAh, Ab, Ac int64
	var aAi, aAj, pP, pQ, aAk, pR, afK, aAl, aAm, hb, aAn, aAo, aAp, aAq, aAr, aAs int64
	var hc, aAt, aAu, aAv, aAw, aAx, aAy, eP, afL, hd, aAz, aAA, aAB, aAC, aAD, aAE int64
	var afM, pS, afN, afO, aAF, afP, afQ, eQ, afR, aAG, aAH, aAI, he, aAJ, aAK, aAL int64
	var aAM, afS, aAN, aAO, aAP, Ad, Ae, aAQ, aAR, pT, pU, aAS, pV, aAT, aAU, aAV int64
	var aAW int64
	_, _, _, _, _, _, _ = ak5, aob, aoZ, aqe, aqh, aqs, aqt
	aU = 0
	afT = m.G0
	L = afT - 1440
	m.G0 = L
	jM = m.G0
	bA = jM + -64
	m.G0 = bA
	Af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Ag = Af - dX
	if 1073741825 <= uint32(Ag) {
		goto gc
	}
	if 4 <= uint32(Ag) {
		goto gd
	}
	Ak = dX
ge:
	afX = *(*int32)(unsafe.Add(a, uint32(l0)))
	afY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bA)+52)) = 8463797
	*(*int32)(unsafe.Add(a, uint32(bA)+48)) = Ak + afY - afX
	jP = 0
	m.StepsLeft = b - 1
	Al = Fn5132(m, 8452102, jM+-16)
	a = m.M
	b = m.StepsLeft
	if Al == jP {
		bB = jP
		goto A
	}
	Am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Am))) = Al
	if An == 0 {
		bB = jP
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, An)
	a = m.M
	b = m.StepsLeft
	bB = jP
A:
	m.G0 = bA - -64
	if bB == 0 {
		r = L
		s = aU
		goto a
	}
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(L)+1432)) = pW
	*(*uint8)(unsafe.Add(a, uint32(L)+1424)) = uint8(pW)
	m.StepsLeft = b - 1
	af2 = Fn7056(m, l0, 1, l1, L+1424, 8508224)
	a = m.M
	b = m.StepsLeft
	if af2 == pW {
		r = L
		s = aU
		goto a
	}
	af3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1432)))
	if af3 == 0 {
		c = l0
		j = l1
		aj = l2
		sT = aU
		d = L
		dk = aU
		goto by
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cg == bC {
		eR = cg
		goto U
	}
	At = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	pX = bC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pX
	Au = At & 255
	if 0 <= At {
		goto gf
	}
	if pX == cg {
		eR = cg
		goto U
	}
	Av = Au & 127
	Aw = int32(*(*int8)(unsafe.Add(a, uint32(bC)+1)))
	pY = bC + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pY
	Ax = Aw & 255
	if 0 <= Aw {
		goto gg
	}
	if pY == cg {
		eR = cg
		goto U
	}
	Ay = Ax<<7&16256 | Av
	Az = int32(*(*int8)(unsafe.Add(a, uint32(bC)+2)))
	pZ = bC + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pZ
	AA = Az & 255
	if 0 <= Az {
		goto gh
	}
	if pZ == cg {
		eR = cg
		goto U
	}
	p0 = AA<<14&2080768 | Ay
	AB = int32(*(*int8)(unsafe.Add(a, uint32(bC)+3)))
	p1 = bC + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p1
	AC = AB & 255
	if 0 <= AB {
		goto gi
	}
	if p1 == cg {
		eR = cg
		goto U
	}
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+4)))
	p2 = bC + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p2
	if uint32(AD) <= 15 {
		goto gj
	}
	eR = p2
U:
	af4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	af5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+308)) = 8445530
	*(*int32)(unsafe.Add(a, uint32(L)+304)) = af5 + eR - af4
	AE = L + 304
	af6 = m.G0
	AF = 16
	p3 = af6 - AF
	m.G0 = p3
	*(*int32)(unsafe.Add(a, uint32(p3)+12)) = AE
	m.StepsLeft = b - 1
	AG = Fn5133(m, 8452102, AE)
	a = m.M
	b = m.StepsLeft
	m.G0 = p3 + AF
	if AG == 0 {
		r = L
		s = aU
		goto a
	}
	AH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AG
	if AI == 0 {
		r = L
		s = aU
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, AI)
	a = m.M
	b = m.StepsLeft
	r = L
	s = aU
a:
	m.G0 = r + 1440
	m.StepsLeft = b
	return s
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aeE = 0
	ayT = m.G0
	px = ayT - 16
	m.G0 = px
	*(*int32)(unsafe.Add(a, uint32(px)+4)) = aeE
	*(*int32)(unsafe.Add(a, uint32(px))) = aeE
	m.StepsLeft = b - 1
	ayU = Fn10873(m, 8584077, px)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ayU
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619757
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	afU = *(*int32)(unsafe.Add(a, uint32(l0)))
	afV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 8496400
	*(*int32)(unsafe.Add(a, uint32(bA))) = dX + afV - afU
	jN = 0
	m.StepsLeft = b - 1
	Ah = Fn5132(m, 8452102, bA)
	a = m.M
	b = m.StepsLeft
	if Ah == jN {
		bB = jN
		goto A
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = Ah
	if Aj == 0 {
		bB = jN
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, Aj)
	a = m.M
	b = m.StepsLeft
	bB = jN
	goto A
gk:
	if uint32(Af-jO) <= 3 {
		goto gl
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dX + 8
	As = 1
	if Ar == As {
		bB = As
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = Ar
	m.StepsLeft = b - 1
	af1 = Fn7052(m, l0, 8401544, jM+-48)
	a = m.M
	b = m.StepsLeft
	bB = af1
	goto A
gd:
	afW = *(*int32)(unsafe.Add(a, uint32(dX)))
	jO = dX + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jO
	if afW == 1836278016 {
		goto gk
	}
	Ak = jO
	goto ge
gl:
	afZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	af0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bA)+36)) = 8475432
	*(*int32)(unsafe.Add(a, uint32(bA)+32)) = jO + af0 - afZ
	jQ = 0
	m.StepsLeft = b - 1
	Ao = Fn5132(m, 8452102, jM+-32)
	a = m.M
	b = m.StepsLeft
	if Ao == jQ {
		bB = jQ
		goto A
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ap))) = Ao
	if Aq == 0 {
		bB = jQ
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, Aq)
	a = m.M
	b = m.StepsLeft
	bB = jQ
	goto A
gm:
	ayQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ayR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+324)) = 8445436
	*(*int32)(unsafe.Add(a, uint32(L)+320)) = ayR + p4 - ayQ
	aez = L + 320
	ayS = m.G0
	aeA = 16
	z4 = ayS - aeA
	m.G0 = z4
	*(*int32)(unsafe.Add(a, uint32(z4)+12)) = aez
	m.StepsLeft = b - 1
	aeB = Fn5133(m, 8452102, aez)
	a = m.M
	b = m.StepsLeft
	m.G0 = z4 + aeA
	if aeB == 0 {
		goto ca
	}
	aeC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aeD = *(*int32)(unsafe.Add(a, uint32(aeC)))
	*(*int32)(unsafe.Add(a, uint32(aeC))) = aeB
	if aeD == 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	Fn1062(m, aeD)
	a = m.M
	b = m.StepsLeft
ca:
	r = L
	s = aU
	goto a
cb:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = t9
	*(*uint8)(unsafe.Add(a, uint32(d)+1120)) = uint8(t9)
	m.StepsLeft = b - 1
	aoA = Fn7056(m, c, 4, j, d+1120, 8514814)
	a = m.M
	b = m.StepsLeft
	if aoA == t9 {
		goto W
	}
	aoB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1128)))
	if aoB == 0 {
		goto cc
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu == bW {
		gb = cu
		goto X
	}
	NT = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	ua = bW + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ua
	NU = NT & 255
	NV = 0
	if NV <= NT {
		goto gn
	}
	if ua == cu {
		gb = cu
		goto X
	}
	NW = NU & 127
	NX = int32(*(*int8)(unsafe.Add(a, uint32(bW)+1)))
	ub = bW + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ub
	NY = NX & 255
	if 0 <= NX {
		goto gp
	}
	if ub == cu {
		gb = cu
		goto X
	}
	NZ = NY<<7&16256 | NW
	N0 = int32(*(*int8)(unsafe.Add(a, uint32(bW)+2)))
	uc = bW + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uc
	N1 = N0 & 255
	if 0 <= N0 {
		goto gq
	}
	if uc == cu {
		gb = cu
		goto X
	}
	N2 = N1<<14&2080768 | NZ
	N3 = int32(*(*int8)(unsafe.Add(a, uint32(bW)+3)))
	ud = bW + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ud
	N4 = N3 & 255
	if 0 <= N3 {
		goto gr
	}
	if ud == cu {
		gb = cu
		goto X
	}
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	ue = bW + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ue
	if uint32(N5) <= 15 {
		goto gs
	}
	gb = ue
X:
	aoC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aoD = *(*int32)(unsafe.Add(a, uint32(c)))
	aoE = m.G0
	iS = aoE - 16
	m.G0 = iS
	*(*int32)(unsafe.Add(a, uint32(iS)+4)) = 8446253
	*(*int32)(unsafe.Add(a, uint32(iS))) = aoC + gb - aoD
	m.StepsLeft = b - 1
	N6 = Fn5132(m, 8452102, iS)
	a = m.M
	b = m.StepsLeft
	if N6 == 0 {
		goto cd
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)))
	*(*int32)(unsafe.Add(a, uint32(N7))) = N6
	if N8 == 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn1062(m, N8)
	a = m.M
	b = m.StepsLeft
cd:
	m.G0 = iS + 16
	r = d
	s = 0
	goto a
gt:
	anZ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if uint32(anZ) < uint32(mD) {
		goto gu
	}
gv:
	if mB != 0 {
		goto gw
	}
gx:
	aor = int32(*(*uint8)(unsafe.Add(a, uint32(d)+832)))
	if aor != 0 {
		goto gy
	}
	goto t
ce:
	mC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	t7 = mB + mC
	anV = base.B2i32(uint32(t7) < uint32(mC))
	if anV == 0 {
		goto gz
	}
gA:
	anW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	anX = *(*int32)(unsafe.Add(a, uint32(c)))
	anY = m.G0
	iO = anY - 16
	m.G0 = iO
	*(*int32)(unsafe.Add(a, uint32(iO)+4)) = 8440618
	*(*int32)(unsafe.Add(a, uint32(iO))) = anW + MW - anX
	m.StepsLeft = b - 1
	MX = Fn5132(m, 8452102, iO)
	a = m.M
	b = m.StepsLeft
	if MX == 0 {
		goto cf
	}
	MY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)))
	*(*int32)(unsafe.Add(a, uint32(MY))) = MX
	if MZ == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn1062(m, MZ)
	a = m.M
	b = m.StepsLeft
cf:
	m.G0 = iO + 16
	r = d
	s = cq
	goto a
cg:
	dO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	amQ = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+48)))
	if amQ != 0 {
		goto bA
	}
	amR = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+49)))
	if amR&1 != 0 {
		goto bA
	}
	amS = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+50)))
	if amS&1 != 0 {
		goto bA
	}
	amT = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+51)))
	if amT&1 == 0 {
		t0 = tI
		goto bB
	}
bA:
	LO = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if LO == 0 {
		t0 = tI
		goto bB
	}
	LP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	LQ = 0
	et = LP
	eu = LQ
	cp = LQ
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LR = *(*int32)(unsafe.Add(a, uint32(et)))
	if LR != 0 {
		goto gC
	}
	mn = 1
gD:
	amU = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+50)))
	mo = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if base.B2i32(amU != 1)|base.B2i32(mo != 14) != 0 {
		goto ch
	}
	LS = 0
	azG = *(*int64)(unsafe.Add(a, uint32(mn)))
	azH = *(*int64)(unsafe.Add(a, _consts[20]))
	azI = *(*int64)(unsafe.Add(a, uint32(mn+6)))
	azJ = *(*int64)(unsafe.Add(a, _consts[21]))
	if base.B2i32(azG^azH|(azI^azJ) == 0) == LS {
		goto ch
	}
	mp = LS
	tP = 2
	iE = 0
ci:
	amZ = *(*int32)(unsafe.Add(a, uint32(et)+24))
	switch amZ {
	case 0:
		goto gE
	default:
	case 3:
		goto gF
	}
	if iE != 0 {
		iL = eu
		mx = cp
		goto aM
	}
	anA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	anB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	anC = *(*int32)(unsafe.Add(a, uint32(c)))
	anD = m.G0
	iJ = anD - 16
	m.G0 = iJ
	*(*int32)(unsafe.Add(a, uint32(iJ)+4)) = 8408758
	*(*int32)(unsafe.Add(a, uint32(iJ))) = anA + anB - anC
	m.StepsLeft = b - 1
	Mz = Fn5132(m, 8452102, iJ)
	a = m.M
	b = m.StepsLeft
	if Mz == 0 {
		goto cj
	}
	MA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	*(*int32)(unsafe.Add(a, uint32(MA))) = Mz
	if MB == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn1062(m, MB)
	a = m.M
	b = m.StepsLeft
cj:
	m.G0 = iJ + 16
	r = d
	s = 0
	goto a
ck:
	if s3 != 0 {
		goto gG
	}
	LA = s2
	LB = JF
gH:
	amD = *(*int32)(unsafe.Add(a, uint32(d)+1412))
	amE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	amF = *(*int32)(unsafe.Add(a, uint32(c)))
	if amD != amE+LB-amF {
		goto gI
	}
	mj = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(mk) < uint32(mj) {
		goto gJ
	}
	LN = mj
gK:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = LN
	amP = *(*int32)(unsafe.Add(a, uint32(j)+144))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = amP
	tI = LA
	goto cg
by:
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1416)) = sU
	*(*uint8)(unsafe.Add(a, uint32(d)+1408)) = uint8(sU)
	m.StepsLeft = b - 1
	alz = Fn7056(m, c, 2, j, d+1408, 8408791)
	a = m.M
	b = m.StepsLeft
	if alz == sU {
		r = d
		s = dk
		goto a
	}
	alA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1416)))
	if alA == 0 {
		tI = sT
		goto cg
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if co == bP {
		fV = co
		goto Y
	}
	Jo = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	sV = bP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = sV
	Jp = Jo & 255
	Jq = 0
	if Jq <= Jo {
		goto gL
	}
	if co == sV {
		fV = co
		goto Y
	}
	Jr = Jp & 127
	Js = int32(*(*int8)(unsafe.Add(a, uint32(bP)+1)))
	sW = bP + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = sW
	Jt = Js & 255
	if 0 <= Js {
		goto gM
	}
	if co == sW {
		fV = co
		goto Y
	}
	Ju = Jt<<7&16256 | Jr
	Jv = int32(*(*int8)(unsafe.Add(a, uint32(bP)+2)))
	sX = bP + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = sX
	Jw = Jv & 255
	if 0 <= Jv {
		goto gN
	}
	if co == sX {
		fV = co
		goto Y
	}
	sY = Jw<<14&2080768 | Ju
	Jx = int32(*(*int8)(unsafe.Add(a, uint32(bP)+3)))
	sZ = bP + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = sZ
	Jy = Jx & 255
	if 0 <= Jx {
		goto gO
	}
	if co == sZ {
		fV = co
		goto Y
	}
	Jz = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	s0 = bP + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s0
	if uint32(Jz) <= 15 {
		goto gP
	}
	fV = s0
Y:
	alB = *(*int32)(unsafe.Add(a, uint32(c)))
	alC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 8431950
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = alC + fV - alB
	JA = d - -64
	alD = m.G0
	JB = 16
	s1 = alD - JB
	m.G0 = s1
	*(*int32)(unsafe.Add(a, uint32(s1)+12)) = JA
	m.StepsLeft = b - 1
	JC = Fn5133(m, 8452102, JA)
	a = m.M
	b = m.StepsLeft
	m.G0 = s1 + JB
	if JC == 0 {
		r = d
		s = dk
		goto a
	}
	JD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	JE = *(*int32)(unsafe.Add(a, uint32(JD)))
	*(*int32)(unsafe.Add(a, uint32(JD))) = JC
	if JE == 0 {
		r = d
		s = dk
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, JE)
	a = m.M
	b = m.StepsLeft
	r = d
	s = dk
	goto a
cl:
	if 1000000 < uint32(jU) {
		goto gm
	}
	if jU != 0 {
		goto gQ
	}
	dN = l0
	Jg = l1
	Jh = l2
	Ji = p4
	Jj = AJ
	fT = L
	sR = aU
gR:
	als = *(*int32)(unsafe.Add(a, uint32(fT)+1428))
	alt = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	alu = *(*int32)(unsafe.Add(a, uint32(dN)))
	if als == alt+Ji-alu {
		c = dN
		j = Jg
		aj = Jh
		sT = Jj
		d = fT
		dk = sR
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+336)) = 8508224
	Jk = fT + 336
	alv = m.G0
	fU = alv - 16
	m.G0 = fU
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = Jk
	m.StepsLeft = b - 1
	sS = Fn5133(m, 8471808, Jk)
	a = m.M
	b = m.StepsLeft
	if sS != 0 {
		goto gS
	}
gT:
	m.G0 = fU + 16
	r = fT
	s = sR
	goto a
aN:
	p4 = jR
	AJ = hf
	jU = int32(int64(jT<<(uint(jS)%32)) | int64(hf))
	goto cl
gj:
	p4 = p2
	AJ = p0
	jU = AC<<21&266338304 | AD<<28 | p0
	goto cl
gf:
	jR = pX
	jS = 0
	hf = aU
	jT = Au
	goto aN
gg:
	jR = pY
	jS = 7
	hf = Av
	jT = Ax
	goto aN
gh:
	jR = pZ
	jS = 14
	hf = Ay
	jT = AA
	goto aN
gi:
	jR = p1
	jS = 21
	hf = p0
	jT = AC
	goto aN
gQ:
	ao = l0
	p5 = l1
	p6 = l2
	cV = L
	dY = aU
	p7 = aU
	jV = l1 + 32
	p8 = L + 688
	p9 = L + 544
	qa = L + 572
	qb = L + 552
	qc = jU
	qd = L + 1136
	qe = L + 1280
	qf = L + 868
	qg = L + 848
	qh = L + 592
	qi = aU
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if az == bD {
		goto gV
	}
	aga = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aga != 78 {
		goto gW
	}
	AN = az + 1
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = AN
	if AN == bD {
		eS = bD
		goto Z
	}
	AO = int32(*(*int8)(unsafe.Add(a, uint32(az)+1)))
	qj = az + 2
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = qj
	AP = AO & 255
	AQ = 0
	if AQ <= AO {
		goto gX
	}
	if qj == bD {
		eS = bD
		goto Z
	}
	AR = AP & 127
	AS = int32(*(*int8)(unsafe.Add(a, uint32(az)+2)))
	qk = az + 3
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = qk
	AT = AS & 255
	if 0 <= AS {
		goto gY
	}
	if qk == bD {
		eS = bD
		goto Z
	}
	AU = AT<<7&16256 | AR
	AV = int32(*(*int8)(unsafe.Add(a, uint32(az)+3)))
	ql = az + 4
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ql
	AW = AV & 255
	if 0 <= AV {
		goto gZ
	}
	if ql == bD {
		eS = bD
		goto Z
	}
	AX = AW<<14&2080768 | AU
	AY = int32(*(*int8)(unsafe.Add(a, uint32(az)+4)))
	qm = az + 5
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = qm
	AZ = AY & 255
	if 0 <= AY {
		goto g0
	}
	if qm == bD {
		eS = bD
		goto Z
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+5)))
	qn = az + 6
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = qn
	if uint32(A0) <= 15 {
		goto g1
	}
	eS = qn
Z:
	agb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	agc = *(*int32)(unsafe.Add(a, uint32(ao)))
	agd = m.G0
	hh = agd - 16
	m.G0 = hh
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = 8488740
	*(*int32)(unsafe.Add(a, uint32(hh))) = agb + eS - agc
	m.StepsLeft = b - 1
	A1 = Fn5132(m, 8452102, hh)
	a = m.M
	b = m.StepsLeft
	if A1 == 0 {
		goto cm
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A1
	if A3 == 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn1062(m, A3)
	a = m.M
	b = m.StepsLeft
cm:
	m.G0 = hh + 16
	r = cV
	s = dY
	goto a
g2:
	alq = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1432)))
	if alq == 0 {
		goto t
	}
	alr = *(*int32)(unsafe.Add(a, uint32(er)+8))
	dN = er
	Jg = fR
	Jh = fS
	Ji = alr
	Jj = ii
	fT = dj
	sR = es
	goto gR
gV:
	af7 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	af8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	af9 = m.G0
	hg = af9 - 16
	m.G0 = hg
	*(*int32)(unsafe.Add(a, uint32(hg)+4)) = 8477684
	*(*int32)(unsafe.Add(a, uint32(hg))) = af7 + az - af8
	m.StepsLeft = b - 1
	AK = Fn5132(m, 8452102, hg)
	a = m.M
	b = m.StepsLeft
	if AK == 0 {
		goto cn
	}
	AL = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AK
	if AM == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn1062(m, AM)
	a = m.M
	b = m.StepsLeft
cn:
	m.G0 = hg + 16
	r = cV
	s = dY
	goto a
bC:
	A4 = *(*int32)(unsafe.Add(a, uint32(jV)))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+24))
	A6 = A5 + dZ
	if base.B2i32(uint32(A5) <= uint32(A6))&base.B2i32(uint32(A6) < 1000001) == 0 {
		goto g3
	}
	m.StepsLeft = b - 1
	Fn7062(m, cV+1408, A4, dZ)
	a = m.M
	b = m.StepsLeft
	agh = *(*int32)(unsafe.Add(a, uint32(cV)+1408))
	if agh == 0 {
		r = cV
		s = dY
		goto a
	}
	if dZ != 0 {
		goto g4
	}
	H1 = ao
	H2 = p5
	H3 = p6
	H4 = dZ
	H5 = cV
	H6 = dY
	H7 = p7
	sG = jV
	H8 = p8
	H9 = p9
	Ia = qa
	Ib = qb
	Ic = qc
	Id = qd
	Ie = qe
	If = qf
	Ig = qg
	Ih = qh
	Ii = qi
g5:
	akV = *(*int32)(unsafe.Add(a, uint32(sG)))
	m.StepsLeft = b - 1
	Ij = Fn7063(m, akV)
	a = m.M
	b = m.StepsLeft
	er = H1
	fR = H2
	fS = H3
	ii = H4
	dj = H5
	ij = Ij ^ 1
	es = H6
	ik = Ij & H7
	lK = sG
	lL = H8
	lM = H9
	lN = Ia
	lO = Ib
	il = Ic
	lP = Id
	lQ = Ie
	lR = If
	lS = Ig
	lT = Ih
	lU = Ii
bD:
	bO = *(*int32)(unsafe.Add(a, uint32(dj)+1408))
	if bO == 0 {
		goto co
	}
	I4 = 1
	alk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bO))), base.Ui32(I4)))
	if alk != I4 {
		goto co
	}
	all = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	if all == 1 {
		goto g6
	}
g7:
	I5 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if I5 != 0 {
		goto g8
	}
g9:
	aln = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if aln != 0 {
		goto ha
	}
hb:
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
co:
	if ij != 0 {
		goto hc
	}
	Jf = lU + 1
	if Jf != il {
		ao = er
		p5 = fR
		p6 = fS
		cV = dj
		dY = es
		p7 = ik
		jV = lK
		p8 = lL
		p9 = lM
		qa = lN
		qb = lO
		qc = il
		qd = lP
		qe = lQ
		qf = lR
		qg = lS
		qh = lT
		qi = Jf
		goto gU
	}
hd:
	goto g2
gW:
	qo = az
	dZ = 1
	goto bC
aO:
	qo = jW
	dZ = int32(int64(jY<<(uint(jX)%32)) | int64(jZ))
	goto bC
g1:
	qo = qn
	dZ = AZ<<21&266338304 | A0<<28 | AX
	goto bC
gX:
	jW = qj
	jX = 0
	jY = AP
	jZ = AQ
	goto aO
gY:
	jW = qk
	jX = 7
	jY = AT
	jZ = AR
	goto aO
gZ:
	jW = ql
	jX = 14
	jY = AW
	jZ = AU
	goto aO
g0:
	jW = qm
	jX = 21
	jY = AZ
	jZ = AX
	goto aO
g3:
	age = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	agf = *(*int32)(unsafe.Add(a, uint32(ao)))
	agg = m.G0
	hi = agg - 16
	m.G0 = hi
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = 8445436
	*(*int32)(unsafe.Add(a, uint32(hi))) = age + qo - agf
	m.StepsLeft = b - 1
	A7 = Fn5132(m, 8452102, hi)
	a = m.M
	b = m.StepsLeft
	if A7 == 0 {
		goto cp
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = A7
	if A9 == 0 {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn1062(m, A9)
	a = m.M
	b = m.StepsLeft
cp:
	m.G0 = hi + 16
	r = cV
	s = dY
	goto a
u:
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	akW = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	sH = *(*int32)(unsafe.Add(a, uint32(akW)+8))
	if sH != 0 {
		goto he
	}
hf:
	ak6 = *(*int32)(unsafe.Add(a, uint32(cm)+24))
	*(*int32)(unsafe.Add(a, uint32(cm)+24)) = ak6 - sH
	IF = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if IF == 0 {
		goto V
	}
	IG = IF - 1
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = IG
	ak7 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ak7+IG<<2)))
	if bM == 0 {
		goto cq
	}
	IH = 1
	ak8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bM))), base.Ui32(IH)))
	if ak8 != IH {
		goto cq
	}
	ak9 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	if ak9 == 1 {
		goto hg
	}
hh:
	II = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if II != 0 {
		goto hi
	}
hj:
	alb = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if alb != 0 {
		goto hk
	}
hl:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
cq:
	bN = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	IS = 0
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = IS
	if bN == IS {
		er = aY
		fR = aZ
		fS = a0
		ii = a1
		dj = aF
		ij = a2
		es = a3
		ik = a4
		lK = aN
		lL = a5
		lM = a6
		lN = a7
		lO = a8
		il = a9
		lP = ba
		lQ = bb
		lR = bc
		lS = bd
		lT = be
		lU = bf
		goto bD
	}
	IT = 1
	ale = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bN))), base.Ui32(IT)))
	if ale != IT {
		er = aY
		fR = aZ
		fS = a0
		ii = a1
		dj = aF
		ij = a2
		es = a3
		ik = a4
		lK = aN
		lL = a5
		lM = a6
		lN = a7
		lO = a8
		il = a9
		lP = ba
		lQ = bb
		lR = bc
		lS = bd
		lT = be
		lU = bf
		goto bD
	}
	alf = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+4)))
	if alf == 1 {
		goto hm
	}
hn:
	IU = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if IU != 0 {
		goto ho
	}
hp:
	alh = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if alh != 0 {
		goto hq
	}
hr:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	er = aY
	fR = aZ
	fS = a0
	ii = a1
	dj = aF
	ij = a2
	es = a3
	ik = a4
	lK = aN
	lL = a5
	lM = a6
	lN = a7
	lO = a8
	il = a9
	lP = ba
	lQ = bb
	lR = bc
	lS = bd
	lT = be
	lU = bf
	goto bD
g4:
	h = ao
	N = p5
	X = p6
	T = dZ
	f = cV
	al = 0
	Y = dY
	aV = p7
	C = jV
	D = p8
	E = p9
	U = qa
	V = qb
	Z = qc
	O = qd
	P = qe
	Q = qf
	R = qg
	aa = qh
	ab = qi
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aA == t {
		goto ht
	}
	Ba = 1
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32(Ba) < uint32((Bb-79)&255) {
		ae = aA
		am = Ba
		an = 0
		goto aP
	}
	agi = *(*int32)(unsafe.Add(a, uint32(C)))
	agj = *(*int32)(unsafe.Add(a, uint32(agi)+24))
	Bc = aA + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Bc
	if t == Bc {
		eT = t
		goto aa
	}
	Bd = int32(*(*int8)(unsafe.Add(a, uint32(aA)+1)))
	qp = aA + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qp
	Be = Bd & 255
	Bf = 0
	if Bf <= Bd {
		goto hu
	}
	if t == qp {
		eT = t
		goto aa
	}
	Bg = Be & 127
	Bh = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	qq = aA + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qq
	Bi = Bh & 255
	if 0 <= Bh {
		goto hv
	}
	if t == qq {
		eT = t
		goto aa
	}
	Bj = Bi<<7&16256 | Bg
	Bk = int32(*(*int8)(unsafe.Add(a, uint32(aA)+3)))
	qr = aA + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qr
	Bl = Bk & 255
	if 0 <= Bk {
		goto hw
	}
	if t == qr {
		eT = t
		goto aa
	}
	Bm = Bl<<14&2080768 | Bj
	Bn = int32(*(*int8)(unsafe.Add(a, uint32(aA)+4)))
	qs = aA + 5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qs
	Bo = Bn & 255
	if 0 <= Bn {
		goto hx
	}
	if t == qs {
		eT = t
		goto aa
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+5)))
	qt = aA + 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qt
	if uint32(Bp) <= 15 {
		goto hy
	}
	eT = qt
aa:
	agk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	agl = *(*int32)(unsafe.Add(a, uint32(h)))
	agm = m.G0
	hj = agm - 16
	m.G0 = hj
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = 8445499
	*(*int32)(unsafe.Add(a, uint32(hj))) = agk + eT - agl
	m.StepsLeft = b - 1
	Bq = Fn5132(m, 8452102, hj)
	a = m.M
	b = m.StepsLeft
	if Bq == 0 {
		goto cr
	}
	Br = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bq
	if Bs == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	Fn1062(m, Bs)
	a = m.M
	b = m.StepsLeft
cr:
	m.G0 = hj + 16
	aY = h
	aZ = N
	a0 = X
	a1 = T
	aF = f
	a2 = 1
	a3 = Y
	a4 = 0
	aN = C
	a5 = D
	a6 = E
	a7 = U
	a8 = V
	a9 = Z
	ba = O
	bb = P
	bc = Q
	bd = R
	be = aa
	bf = ab
	goto u
hz:
	sp = 0
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajY = *(*int32)(unsafe.Add(a, uint32(F)+1408))
	Hl = ajY + sp*312
	ax = *(*int32)(unsafe.Add(a, uint32(Hl)+24))
	if ax == 0 {
		goto D
	}
	aX = Hl + 16
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+15)))
	ajZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+15)))
	if Hm != ajZ {
		goto e
	}
	aj0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+14)))
	if aj0 != 0 {
		goto e
	}
	switch Hm {
	case 0:
		goto hB
	case 1:
		goto hC
	case 2:
		goto hD
	case 3:
		goto hE
	default:
	}
e:
	akL = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	akM = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	akN = *(*int32)(unsafe.Add(a, uint32(aM)))
	akO = m.G0
	ig = akO - 16
	m.G0 = ig
	*(*int32)(unsafe.Add(a, uint32(ig)+4)) = 8507645
	*(*int32)(unsafe.Add(a, uint32(ig))) = akL + akM - akN
	m.StepsLeft = b - 1
	HX = Fn5132(m, 8452102, ig)
	a = m.M
	b = m.StepsLeft
	if HX == 0 {
		goto cs
	}
	HY = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	*(*int32)(unsafe.Add(a, uint32(HY))) = HX
	if HZ == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	Fn1062(m, HZ)
	a = m.M
	b = m.StepsLeft
cs:
	m.G0 = ig + 16
	aY = aM
	aZ = fv
	a0 = fw
	a1 = di
	aF = F
	a2 = 1
	a3 = fx
	a4 = 0
	aN = fy
	a5 = fz
	a6 = fA
	a7 = fB
	a8 = fC
	a9 = fD
	ba = fE
	bb = fF
	bc = fG
	bd = fH
	be = fI
	bf = fJ
	goto u
bE:
	*(*uint8)(unsafe.Add(a, uint32(eo)+14)) = uint8(lo)
	if ep != 0 {
		goto hF
	}
hG:
	ajV = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+15)))
	if ajV == 1 {
		goto hH
	}
hI:
	Hk = sf + 1
	if Hk != di {
		h = aM
		N = fv
		X = fw
		T = di
		f = F
		al = Hk
		Y = fx
		aV = lp
		C = fy
		D = fz
		E = fA
		U = fB
		V = fC
		Z = fD
		O = fE
		P = fF
		Q = fG
		R = fH
		aa = fI
		ab = fJ
		goto hs
	}
	goto hz
E:
	GK = *(*int32)(unsafe.Add(a, uint32(f)+672))
	if D != GK {
		goto hJ
	}
hK:
	GL = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if E != GL {
		goto hL
	}
hM:
	if dL == 0 {
		aY = h
		aZ = N
		a0 = X
		a1 = T
		aF = f
		a2 = dM
		a3 = Y
		a4 = dh
		aN = C
		a5 = D
		a6 = E
		a7 = U
		a8 = V
		a9 = Z
		ba = O
		bb = P
		bc = Q
		bd = R
		be = aa
		bf = ab
		goto u
	}
	aM = h
	fv = N
	fw = X
	di = T
	F = f
	sf = al
	lo = am
	fx = Y
	eo = z
	lp = dh
	fy = C
	ep = an
	fz = D
	fA = E
	fB = U
	fC = V
	fD = Z
	fE = O
	fF = P
	fG = Q
	fH = R
	fI = aa
	fJ = ab
	goto bE
ct:
	if 1001 <= uint32(el) {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1264)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+1268)) = 68719476736
	ck = f + 1264
	lf = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if uint32(lf) < uint32(el) {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = el
	if el != 0 {
		goto cu
	}
	rR = 1
cv:
	FA = rR
hP:
	if FA == 0 {
		h2 = 0
		goto aQ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cl == bG {
		fu = cl
		goto ab
	}
	FB = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	rS = bG + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = rS
	FC = FB & 255
	FD = 0
	if FD <= FB {
		goto hQ
	}
	if rS == cl {
		fu = cl
		goto ab
	}
	FE = FC & 127
	FF = int32(*(*int8)(unsafe.Add(a, uint32(bG)+1)))
	rT = bG + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = rT
	FG = FF & 255
	if 0 <= FF {
		goto hR
	}
	if rT == cl {
		fu = cl
		goto ab
	}
	FH = FG<<7&16256 | FE
	FI = int32(*(*int8)(unsafe.Add(a, uint32(bG)+2)))
	rU = bG + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = rU
	FJ = FI & 255
	if 0 <= FI {
		goto hS
	}
	if rU == cl {
		fu = cl
		goto ab
	}
	FK = FJ<<14&2080768 | FH
	FL = int32(*(*int8)(unsafe.Add(a, uint32(bG)+3)))
	rV = bG + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = rV
	FM = FL & 255
	if 0 <= FL {
		goto hT
	}
	if rV == cl {
		fu = cl
		goto ab
	}
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	rW = bG + 5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = rW
	if uint32(FN) <= 15 {
		goto hU
	}
	fu = rW
ab:
	ajj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ajk = *(*int32)(unsafe.Add(a, uint32(h)))
	ajl = m.G0
	hZ = ajl - 16
	m.G0 = hZ
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = 8440238
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ajj + fu - ajk
	m.StepsLeft = b - 1
	FO = Fn5132(m, 8452102, hZ)
	a = m.M
	b = m.StepsLeft
	if FO == 0 {
		goto cw
	}
	FP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(FP))) = FO
	if FQ == 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	Fn1062(m, FQ)
	a = m.M
	b = m.StepsLeft
cw:
	m.G0 = hZ + 16
	h2 = 0
aQ:
	Gw = *(*int32)(unsafe.Add(a, uint32(f)+1264))
	if P != Gw {
		goto hV
	}
hW:
	if h2 == 0 {
		goto hX
	}
	ajH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if ajH != 0 {
		goto bz
	}
	ajI = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(ajI)
	ajJ = *(*int32)(unsafe.Add(a, uint32(f)+532))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ajJ
	ajK = *(*int32)(unsafe.Add(a, uint32(f)+536))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ajK
	Gy = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if E == Gy {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Gy
	*(*int32)(unsafe.Add(a, uint32(f)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+532)) = 68719476736
cx:
	ajL = *(*int32)(unsafe.Add(a, uint32(f)+676))
	*(*int32)(unsafe.Add(a, uint32(z)+164)) = ajL
	ajM = *(*int32)(unsafe.Add(a, uint32(f)+680))
	*(*int32)(unsafe.Add(a, uint32(z)+168)) = ajM
	GE = *(*int32)(unsafe.Add(a, uint32(f)+672))
	if D == GE {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = GE
	*(*int32)(unsafe.Add(a, uint32(f)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+676)) = 68719476736
cy:
	ajN = *(*int32)(unsafe.Add(a, uint32(f)+816))
	*(*int32)(unsafe.Add(a, uint32(z)+304)) = ajN
	dL = 1
	dM = 10
	dh = aV
	goto E
aR:
	Fo = lc
	el = int32(int64(ld<<(uint(lb)%32)) | int64(le))
	goto ct
h0:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590391
	base.Wasm_trap_unreachable()
	for {
	}
h1:
	ai7 = m.G0
	la = ai7 - 16
	m.G0 = la
	*(*int32)(unsafe.Add(a, uint32(la)+4)) = Ds
	*(*int32)(unsafe.Add(a, uint32(la))) = eX
	m.StepsLeft = b - 1
	ai8 = Fn10873(m, 8584077, la)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ai8
	base.Wasm_trap_unreachable()
	for {
	}
h2:
	ai5 = m.G0
	k9 = ai5 - 16
	m.G0 = k9
	*(*int32)(unsafe.Add(a, uint32(k9)+4)) = Df
	*(*int32)(unsafe.Add(a, uint32(k9))) = eX
	m.StepsLeft = b - 1
	ai6 = Fn10873(m, 8584077, k9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ai6
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fk = *(*int32)(unsafe.Add(a, uint32(aW)+580))
	if Fk != 4 {
		goto h3
	}
h4:
	Fl = *(*int32)(unsafe.Add(a, uint32(aW)+560))
	if ci != Fl {
		goto h5
	}
h6:
	Fm = *(*int32)(unsafe.Add(a, uint32(aW)+540))
	if cj != Fm {
		goto h7
	}
h8:
	Fn = *(*int32)(unsafe.Add(a, uint32(aW)+528))
	if Fn != 16 {
		goto h9
	}
ia:
	if dF != 0 {
		aM = c1
		fv = c2
		fw = c3
		di = c4
		F = aW
		sf = dG
		lo = dI
		fx = c5
		eo = dJ
		lp = c6
		fy = c7
		ep = dK
		fz = c8
		fA = c9
		fB = ci
		fC = cj
		fD = da
		fE = db
		fF = dc
		fG = dd
		fH = de
		fI = df
		fJ = dg
		goto bE
	}
	aY = c1
	aZ = c2
	a0 = c3
	a1 = c4
	aF = aW
	a2 = dH
	a3 = c5
	a4 = c6
	aN = c7
	a5 = c8
	a6 = c9
	a7 = ci
	a8 = cj
	a9 = da
	ba = db
	bb = dc
	bc = dd
	bd = de
	be = df
	bf = dg
	goto u
cz:
	if 10001 <= uint32(dA) {
		goto ib
	}
	CY = 0
	*(*int32)(unsafe.Add(a, uint32(f)+1272)) = CY
	*(*int64)(unsafe.Add(a, uint32(f)+1264)) = 16
	if dA == CY {
		goto ic
	}
	cW = f + 1264
	q0 = 1
	if dA != q0 {
		goto id
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if q3 == 16 {
		q6 = q0
		goto cA
	}
	hs = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if hs == 0 {
		goto ie
	}
	if 67108863 < uint32(hs) {
		goto ig
	}
	q4 = 1
	C5 = hs << 5
	ki = hs
	ht = q3
	kj = hs<<(uint(q4)%32) | base.B2i32(15 < uint32(q4<<(uint(0-base.I32_clz(C5-q4))%32)-C5))
cB:
	m.StepsLeft = b - 1
	q5 = Fn1061(m, kj<<4)
	a = m.M
	b = m.StepsLeft
	if q5 == 0 {
		goto ih
	}
	if ki != 0 {
		goto ii
	}
ij:
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(cW))) = q5
ik:
	q8 = 1
cC:
	ko = q8
bF:
	if ko == 0 {
		goto il
	}
	ag6 = *(*int32)(unsafe.Add(a, uint32(f)+1264))
	ag7 = *(*int32)(unsafe.Add(a, uint32(f)+1268))
	Dc = 4
	Dd = ag6 + ag7<<(uint(Dc)%32)
	kp = Dd
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(kp))) = 510
	ag8 = 0
	*(*uint8)(unsafe.Add(a, uint32(kp+8))) = uint8(ag8)
	De = kp + 16
	if uint32(De) < uint32(Dd+dA<<(uint(Dc)%32)) {
		kp = De
		goto im
	}
	ag9 = *(*int32)(unsafe.Add(a, uint32(f)+1268))
	*(*int32)(unsafe.Add(a, uint32(f)+1268)) = ag9 + dA
	kq = 8
	eX = 0
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Df = *(*int32)(unsafe.Add(a, uint32(f)+1268))
	if uint32(Df) <= uint32(eX) {
		goto h2
	}
	aha = *(*int32)(unsafe.Add(a, uint32(C)))
	ahb = *(*int32)(unsafe.Add(a, uint32(f)+1264))
	hu = ahb + kq - 8
	ahc = m.G0
	bF = ahc - 32
	m.G0 = bF
	Dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Dg == q9 {
		goto io
	}
	hv = 1
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	Dk = q9 + hv
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Dk
	pz = base.I64_extend_i32_u(ra)
	switch ra - 99 {
	case 0, 1:
		goto ip
	default:
	case 6, 17:
		goto iq
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto ir
	case 12, 13:
		goto is
	case 20, 21, 25, 26, 27, 28:
		goto it
	}
	ahf = *(*int32)(unsafe.Add(a, uint32(h)))
	ahg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = ahg + Dk - ahf
	ks = 0
	m.StepsLeft = b - 1
	Dl = Fn5132(m, 8452102, bF+16)
	a = m.M
	b = m.StepsLeft
	if Dl == ks {
		bs = ks
		goto v
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	*(*int32)(unsafe.Add(a, uint32(Dm))) = Dl
	if Dn == 0 {
		bs = ks
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, Dn)
	a = m.M
	b = m.StepsLeft
	bs = ks
v:
	m.G0 = bF + 32
	if bs == 0 {
		goto iu
	}
	Do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Do == rc {
		dD = h
		hD = N
		hE = X
		hF = T
		dE = f
		hG = al
		hH = am
		hI = Y
		rF = Do
		hJ = z
		hK = aV
		hL = C
		hM = an
		hN = D
		hO = E
		hP = U
		hQ = V
		hR = Z
		hS = O
		hT = P
		hU = Q
		hV = R
		hW = aa
		hX = ab
		rG = 8497097
		goto cD
	}
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(rc))))
	Dq = 1
	Dr = rc + Dq
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Dr
	if uint32(Dq) < uint32(Dp) {
		goto iv
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(f)+1268))
	if uint32(Ds) <= uint32(eX) {
		goto h1
	}
	ahh = *(*int32)(unsafe.Add(a, uint32(f)+1264))
	*(*uint8)(unsafe.Add(a, uint32(ahh+kq))) = uint8(Dp)
	Dt = eX + 1
	if dA != Dt {
		kq = kq + 16
		eX = Dt
		goto in
	}
	Du = *(*int32)(unsafe.Add(a, uint32(f)+1264))
	rd = *(*int32)(unsafe.Add(a, uint32(f)+1268))
	ahi = *(*int32)(unsafe.Add(a, uint32(f)+1272))
	*(*int32)(unsafe.Add(a, uint32(f)+832)) = ahi
	*(*int32)(unsafe.Add(a, uint32(f)+828)) = rd
	if Du == 16 {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1272)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+824)) = Du
	*(*int64)(unsafe.Add(a, uint32(f)+1264)) = 16
	re = rd
cE:
	aeN = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f)+860)) = aeN
	*(*int32)(unsafe.Add(a, uint32(f)+836)) = R
	*(*int64)(unsafe.Add(a, uint32(f)+840)) = aeN
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(f)+884)) = rf
	*(*int32)(unsafe.Add(a, uint32(f)+856)) = Q
	*(*uint8)(unsafe.Add(a, uint32(f)+902)) = uint8(rf)
	ahj = 11520
	*(*uint16)(unsafe.Add(a, uint32(f)+900)) = uint16(ahj)
	*(*int32)(unsafe.Add(a, uint32(f)+896)) = rf
	*(*int64)(unsafe.Add(a, uint32(f)+888)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+876)) = 4
	if 10001 <= uint32(re) {
		goto h0
	}
	ai = f + 528
	Dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if Dv != 16 {
		goto ix
	}
iy:
	G = f + 824
	ahk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ahk
	ahl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ahl
	Dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if Dw == 16 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = Dw
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 16
cF:
	DB = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	rg = f + 552
	if DB != rg {
		goto iA
	}
iB:
	ahm = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = ahm
	ahn = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ahn
	DC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	DD = f + 848
	if DC == DD {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = DC
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = DD
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 8589934592
cG:
	DI = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	rj = f + 572
	if DI != rj {
		goto iD
	}
iE:
	ahp = *(*int32)(unsafe.Add(a, uint32(G)+36))
	*(*int32)(unsafe.Add(a, uint32(ai)+36)) = ahp
	ahq = *(*int32)(unsafe.Add(a, uint32(G)+40))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = ahq
	DJ = *(*int32)(unsafe.Add(a, uint32(G)+32))
	DK = f + 868
	if DJ == DK {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = DJ
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = DK
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = 8589934592
cH:
	DM = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if DM != 4 {
		goto iG
	}
iH:
	aht = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = aht
	ahu = *(*int32)(unsafe.Add(a, uint32(G)+60))
	*(*int32)(unsafe.Add(a, uint32(ai)+60)) = ahu
	DN = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if DN == 4 {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+52)) = DN
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+52)) = 4
cI:
	ay4 = *(*int64)(unsafe.Add(a, uint32(G)+71))
	*(*int64)(unsafe.Add(a, uint32(ai)+71)) = ay4
	ay5 = *(*int64)(unsafe.Add(a, uint32(G)+64))
	*(*int64)(unsafe.Add(a, uint32(ai)+64)) = ay5
	DP = *(*int32)(unsafe.Add(a, uint32(f)+876))
	if DP != 4 {
		goto iJ
	}
iK:
	DQ = *(*int32)(unsafe.Add(a, uint32(f)+856))
	if Q != DQ {
		goto iL
	}
iM:
	DR = *(*int32)(unsafe.Add(a, uint32(f)+836))
	if R != DR {
		goto iN
	}
iO:
	DS = *(*int32)(unsafe.Add(a, uint32(f)+824))
	if DS != 16 {
		goto iP
	}
iQ:
	ahx = m.G0
	l = ahx - 176
	m.G0 = l
	H = f + 528
	ahy = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+78)) = uint8(ahy)
	DT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ahz = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(DT) <= uint32(ahz) {
		goto cJ
	}
	dB = f + 540
	ahA = *(*int32)(unsafe.Add(a, uint32(H)+16))
	DU = DT - ahA
	if DU != 1 {
		goto iR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if kv == f+552 {
		cX = kv
		hw = 4
		goto bG
	}
	kw = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if kw == 0 {
		cX = kv
		hw = 1
		goto bG
	}
	if 268435455 < uint32(kw) {
		kx = 0
		goto bH
	}
	rl = 1
	DZ = 3
	D0 = kw << (uint(DZ) % 32)
	cX = kv
	hw = kw<<(uint(rl)%32) | base.B2i32(uint32(DZ) < uint32(rl<<(uint(0-base.I32_clz(D0-rl))%32)-D0))
bG:
	m.StepsLeft = b - 1
	hx = Fn1061(m, hw<<2)
	a = m.M
	b = m.StepsLeft
	if f+552 == cX {
		goto iS
	}
	D5 = 0
	if hx == D5 {
		kx = D5
		goto bH
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if D6 != 0 {
		goto iT
	}
iU:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
cK:
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(dB))) = hx
	rq = 1
cL:
	kx = rq
bH:
	if kx != 0 {
		goto cJ
	}
	hC = h
	kL = N
	kM = X
	rD = 0
	kN = T
	kO = f
	kP = al
	rE = l
	kQ = am
	kR = Y
	kS = z
	kT = aV
	kU = C
	kV = an
	kW = D
	kX = E
	kY = U
	kZ = V
	k0 = Z
	k1 = O
	k2 = P
	k3 = Q
	k4 = R
	k5 = aa
	k6 = ab
cM:
	m.G0 = rE + 176
	if rD != 0 {
		goto iV
	}
	aiM = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	dD = hC
	hD = kL
	hE = kM
	hF = kN
	dE = kO
	hG = kP
	hH = kQ
	hI = kR
	rF = aiM
	hJ = kS
	hK = kT
	hL = kU
	hM = kV
	hN = kW
	hO = kX
	hP = kY
	hQ = kZ
	hR = k0
	hS = k1
	hT = k2
	hU = k3
	hV = k4
	hW = k5
	hX = k6
	rG = 8425080
cD:
	aiN = *(*int32)(unsafe.Add(a, uint32(dD)))
	aiO = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	*(*int32)(unsafe.Add(a, uint32(dE)+484)) = rG
	*(*int32)(unsafe.Add(a, uint32(dE)+480)) = aiO + rF - aiN
	rH = 0
	EX = dE + 480
	aiP = m.G0
	EY = 16
	rI = aiP - EY
	m.G0 = rI
	*(*int32)(unsafe.Add(a, uint32(rI)+12)) = EX
	m.StepsLeft = b - 1
	EZ = Fn5133(m, 8452102, EX)
	a = m.M
	b = m.StepsLeft
	m.G0 = rI + EY
	if EZ == 0 {
		d4 = dD
		d5 = hD
		d6 = hE
		fs = rH
		d7 = hF
		w = dE
		d8 = hG
		d9 = hH
		ea = hI
		S = hJ
		ft = hK
		eb = hL
		ec = hM
		ed = hN
		ee = hO
		cY = hP
		cZ = hQ
		ef = hR
		eg = hS
		eh = hT
		ei = hU
		ej = hV
		c0 = hW
		ek = hX
		goto ac
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(E0))) = EZ
	if E1 == 0 {
		d4 = dD
		d5 = hD
		d6 = hE
		fs = rH
		d7 = hF
		w = dE
		d8 = hG
		d9 = hH
		ea = hI
		S = hJ
		ft = hK
		eb = hL
		ec = hM
		ed = hN
		ee = hO
		cY = hP
		cZ = hQ
		ef = hR
		eg = hS
		eh = hT
		ei = hU
		ej = hV
		c0 = hW
		ek = hX
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, E1)
	a = m.M
	b = m.StepsLeft
	d4 = dD
	d5 = hD
	d6 = hE
	fs = rH
	d7 = hF
	w = dE
	d8 = hG
	d9 = hH
	ea = hI
	S = hJ
	ft = hK
	eb = hL
	ec = hM
	ed = hN
	ee = hO
	cY = hP
	cZ = hQ
	ef = hR
	eg = hS
	eh = hT
	ei = hU
	ej = hV
	c0 = hW
	ek = hX
ac:
	E2 = *(*int32)(unsafe.Add(a, uint32(w)+1264))
	if E2 != 16 {
		goto iW
	}
iX:
	if fs == 0 {
		goto iY
	}
	aiQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+15)))
	if aiQ != 0 {
		goto bz
	}
	aiR = 2
	*(*uint8)(unsafe.Add(a, uint32(S)+15)) = uint8(aiR)
	aiS = *(*int32)(unsafe.Add(a, uint32(w)+532))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = aiS
	aiT = *(*int32)(unsafe.Add(a, uint32(w)+536))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = aiT
	E4 = *(*int32)(unsafe.Add(a, uint32(w)+528))
	if E4 == 16 {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = E4
	*(*int32)(unsafe.Add(a, uint32(w)+536)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+528)) = 16
cN:
	aiU = *(*int32)(unsafe.Add(a, uint32(w)+544))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = aiU
	aiV = *(*int32)(unsafe.Add(a, uint32(w)+548))
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = aiV
	E9 = *(*int32)(unsafe.Add(a, uint32(w)+540))
	if cZ == E9 {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = E9
	*(*int32)(unsafe.Add(a, uint32(w)+540)) = cZ
	*(*int64)(unsafe.Add(a, uint32(w)+544)) = 8589934592
cO:
	aiX = *(*int32)(unsafe.Add(a, uint32(w)+564))
	*(*int32)(unsafe.Add(a, uint32(S)+52)) = aiX
	aiY = *(*int32)(unsafe.Add(a, uint32(w)+568))
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = aiY
	Ff = *(*int32)(unsafe.Add(a, uint32(w)+560))
	if cY == Ff {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = Ff
	*(*int32)(unsafe.Add(a, uint32(w)+560)) = cY
	*(*int64)(unsafe.Add(a, uint32(w)+564)) = 8589934592
cP:
	ai1 = *(*int32)(unsafe.Add(a, uint32(w)+584))
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = ai1
	ai2 = *(*int32)(unsafe.Add(a, uint32(w)+588))
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = ai2
	Fi = *(*int32)(unsafe.Add(a, uint32(w)+580))
	if Fi == 4 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = Fi
	*(*int32)(unsafe.Add(a, uint32(w)+588)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+580)) = 4
cQ:
	ay9 = *(*int64)(unsafe.Add(a, uint32(c0)+7))
	*(*int64)(unsafe.Add(a, uint32(S)+87)) = ay9
	aza = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(S)+80)) = aza
	c1 = d4
	c2 = d5
	c3 = d6
	dF = 1
	c4 = d7
	aW = w
	dG = d8
	dH = 10
	dI = d9
	c5 = ea
	dJ = S
	c6 = ft
	c7 = eb
	dK = ec
	c8 = ed
	c9 = ee
	ci = cY
	cj = cZ
	da = ef
	db = eg
	dc = eh
	dd = ei
	de = ej
	df = c0
	dg = ek
	goto F
aS:
	CS = kh
	dA = int32(int64(kg<<(uint(ke)%32)) | int64(kf))
	goto cz
H:
	aY = h
	aZ = N
	a0 = X
	a1 = T
	aF = f
	a2 = 1
	a3 = Y
	a4 = 0
	aN = C
	a5 = D
	a6 = E
	a7 = U
	a8 = V
	a9 = Z
	ba = O
	bb = P
	bc = Q
	bd = R
	be = aa
	bf = ab
	goto u
i3:
	ag1 = m.G0
	kd = ag1 - 16
	m.G0 = kd
	*(*int32)(unsafe.Add(a, uint32(kd)+4)) = BR
	*(*int32)(unsafe.Add(a, uint32(kd))) = hm
	m.StepsLeft = b - 1
	ag2 = Fn10873(m, 8584077, kd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ag2
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if t == ae {
		goto i4
	}
	agB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	j8 = ae + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j8
	agC = *(*int32)(unsafe.Add(a, uint32(f)+1408))
	qB = agC + al*312
	z = qB + 16
	switch agB - 94 {
	case 0:
		goto i5
	case 1:
		goto i6
	case 2:
		goto i7
	default:
	}
	agY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	agZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ag0 = m.G0
	hr = ag0 - 16
	m.G0 = hr
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = 8477684
	*(*int32)(unsafe.Add(a, uint32(hr))) = agY + j8 - agZ
	m.StepsLeft = b - 1
	CP = Fn5132(m, 8452102, hr)
	a = m.M
	b = m.StepsLeft
	if CP == 0 {
		goto cR
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CP
	if CR == 0 {
		goto cR
	}
	m.StepsLeft = b - 1
	Fn1062(m, CR)
	a = m.M
	b = m.StepsLeft
cR:
	m.G0 = hr + 16
	aY = h
	aZ = N
	a0 = X
	a1 = T
	aF = f
	a2 = 1
	a3 = Y
	a4 = 0
	aN = C
	a5 = D
	a6 = E
	a7 = U
	a8 = V
	a9 = Z
	ba = O
	bb = P
	bc = Q
	bd = R
	be = aa
	bf = ab
	goto u
ht:
	ae = aA
	am = 1
	an = 0
	goto aP
cS:
	if 2 <= uint32(qu) {
		goto i8
	}
	Bw = base.B2i32(Bb != 80)
	if qu != 1 {
		goto i9
	}
	if t == aL {
		eU = t
		goto ad
	}
	Bx = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	qv = aL + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qv
	By = Bx & 255
	Bz = 0
	if Bz <= Bx {
		goto ja
	}
	if t == qv {
		eU = t
		goto ad
	}
	BA = By & 127
	BB = int32(*(*int8)(unsafe.Add(a, uint32(aL)+1)))
	qw = aL + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qw
	BC = BB & 255
	if 0 <= BB {
		goto jb
	}
	if t == qw {
		eU = t
		goto ad
	}
	BD = BC<<7&16256 | BA
	BE = int32(*(*int8)(unsafe.Add(a, uint32(aL)+2)))
	qx = aL + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qx
	BF = BE & 255
	if 0 <= BE {
		goto jc
	}
	if t == qx {
		eU = t
		goto ad
	}
	BG = BF<<14&2080768 | BD
	BH = int32(*(*int8)(unsafe.Add(a, uint32(aL)+3)))
	qy = aL + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qy
	BI = BH & 255
	if 0 <= BH {
		goto jd
	}
	if t == qy {
		eU = t
		goto ad
	}
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	qz = aL + 5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qz
	if uint32(BJ) <= 15 {
		goto je
	}
	eU = qz
ad:
	agq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	agr = *(*int32)(unsafe.Add(a, uint32(h)))
	ags = m.G0
	hl = ags - 16
	m.G0 = hl
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = 8400568
	*(*int32)(unsafe.Add(a, uint32(hl))) = agq + eU - agr
	m.StepsLeft = b - 1
	BK = Fn5132(m, 8452102, hl)
	a = m.M
	b = m.StepsLeft
	if BK == 0 {
		goto cT
	}
	BL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BL))) = BK
	if BM == 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn1062(m, BM)
	a = m.M
	b = m.StepsLeft
cT:
	m.G0 = hl + 16
	aY = h
	aZ = N
	a0 = X
	a1 = T
	aF = f
	a2 = 1
	a3 = Y
	a4 = 0
	aN = C
	a5 = D
	a6 = E
	a7 = U
	a8 = V
	a9 = Z
	ba = O
	bb = P
	bc = Q
	bd = R
	be = aa
	bf = ab
	goto u
aT:
	aL = j1
	qu = int32(int64(j2<<(uint(j0)%32)) | int64(j3))
	goto cS
hy:
	aL = qt
	qu = Bo<<21&266338304 | Bp<<28 | Bm
	goto cS
hu:
	j0 = 0
	j1 = qp
	j2 = Be
	j3 = Bf
	goto aT
hv:
	j0 = 7
	j1 = qq
	j2 = Bi
	j3 = Bg
	goto aT
hw:
	j0 = 14
	j1 = qr
	j2 = Bl
	j3 = Bj
	goto aT
hx:
	j0 = 21
	j1 = qs
	j2 = Bo
	j3 = Bm
	goto aT
i8:
	agn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ago = *(*int32)(unsafe.Add(a, uint32(h)))
	agp = m.G0
	hk = agp - 16
	m.G0 = hk
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = 8445478
	*(*int32)(unsafe.Add(a, uint32(hk))) = agn + aL - ago
	m.StepsLeft = b - 1
	Bt = Fn5132(m, 8452102, hk)
	a = m.M
	b = m.StepsLeft
	if Bt == 0 {
		goto cU
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	*(*int32)(unsafe.Add(a, uint32(Bu))) = Bt
	if Bv == 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn1062(m, Bv)
	a = m.M
	b = m.StepsLeft
cU:
	m.G0 = hk + 16
	aY = h
	aZ = N
	a0 = X
	a1 = T
	aF = f
	a2 = 1
	a3 = Y
	a4 = 0
	aN = C
	a5 = D
	a6 = E
	a7 = U
	a8 = V
	a9 = Z
	ba = O
	bb = P
	bc = Q
	bd = R
	be = aa
	bf = ab
	goto u
i9:
	ae = aL
	am = Bw
	an = 0
	goto aP
cV:
	if uint32(al-T+agj) <= uint32(hm) {
		goto jf
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(C)))
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+24))
	if uint32(BR) <= uint32(hm) {
		goto i3
	}
	agw = *(*int32)(unsafe.Add(a, uint32(BQ)+20))
	agx = *(*int32)(unsafe.Add(a, uint32(agw+hm<<2)))
	ae = qA
	am = Bw
	an = agx
	goto aP
aU:
	qA = j4
	hm = int32(int64(j6<<(uint(j5)%32)) | int64(j7))
	goto cV
je:
	qA = qz
	hm = BI<<21&266338304 | BJ<<28 | BG
	goto cV
ja:
	j4 = qv
	j5 = 0
	j6 = By
	j7 = Bz
	goto aU
jb:
	j4 = qw
	j5 = 7
	j6 = BC
	j7 = BA
	goto aU
jc:
	j4 = qx
	j5 = 14
	j6 = BF
	j7 = BD
	goto aU
jd:
	j4 = qy
	j5 = 21
	j6 = BI
	j7 = BG
	goto aU
jf:
	agt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	agu = *(*int32)(unsafe.Add(a, uint32(h)))
	agv = m.G0
	hn = agv - 16
	m.G0 = hn
	*(*int32)(unsafe.Add(a, uint32(hn)+4)) = 8400543
	*(*int32)(unsafe.Add(a, uint32(hn))) = agt + qA - agu
	m.StepsLeft = b - 1
	BN = Fn5132(m, 8452102, hn)
	a = m.M
	b = m.StepsLeft
	if BN == 0 {
		goto cW
	}
	BO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BN
	if BP == 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	Fn1062(m, BP)
	a = m.M
	b = m.StepsLeft
cW:
	m.G0 = hn + 16
	aY = h
	aZ = N
	a0 = X
	a1 = T
	aF = f
	a2 = 1
	a3 = Y
	a4 = 0
	aN = C
	a5 = D
	a6 = E
	a7 = U
	a8 = V
	a9 = Z
	ba = O
	bb = P
	bc = Q
	bd = R
	be = aa
	bf = ab
	goto u
i4:
	agy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	agz = *(*int32)(unsafe.Add(a, uint32(h)))
	agA = m.G0
	ho = agA - 16
	m.G0 = ho
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = 8477684
	*(*int32)(unsafe.Add(a, uint32(ho))) = agy + t - agz
	m.StepsLeft = b - 1
	BS = Fn5132(m, 8452102, ho)
	a = m.M
	b = m.StepsLeft
	if BS == 0 {
		goto cX
	}
	BT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BS
	if BU == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn1062(m, BU)
	a = m.M
	b = m.StepsLeft
cX:
	m.G0 = ho + 16
	aY = h
	aZ = N
	a0 = X
	a1 = T
	aF = f
	a2 = 1
	a3 = Y
	a4 = 0
	aN = C
	a5 = D
	a6 = E
	a7 = U
	a8 = V
	a9 = Z
	ba = O
	bb = P
	bc = Q
	bd = R
	be = aa
	bf = ab
	goto u
i5:
	agK = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+824)) = 510
	hp = f + 824
	agL = m.G0
	bE = agL - 32
	m.G0 = bE
	Cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Cv == qS {
		goto jg
	}
	hq = 1
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(qS))))
	Cz = qS + hq
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Cz
	py = base.I64_extend_i32_u(qT)
	switch qT - 99 {
	case 0, 1:
		goto jh
	default:
	case 6, 17:
		goto ji
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto jj
	case 12, 13:
		goto jk
	case 20, 21, 25, 26, 27, 28:
		goto jl
	}
	agO = *(*int32)(unsafe.Add(a, uint32(h)))
	agP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = agP + Cz - agO
	kb = 0
	m.StepsLeft = b - 1
	CA = Fn5132(m, 8452102, bE+16)
	a = m.M
	b = m.StepsLeft
	if CA == kb {
		br = kb
		goto w
	}
	CB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CA
	if CC == 0 {
		br = kb
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, CC)
	a = m.M
	b = m.StepsLeft
	br = kb
w:
	m.G0 = bE + 32
	if br == 0 {
		goto H
	}
	CD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if CD != kc {
		goto jm
	}
	agT = *(*int32)(unsafe.Add(a, uint32(h)))
	agU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+500)) = 8497097
	*(*int32)(unsafe.Add(a, uint32(f)+496)) = CD + agU - agT
	CK = f + 496
	agV = m.G0
	CL = 16
	qW = agV - CL
	m.G0 = qW
	*(*int32)(unsafe.Add(a, uint32(qW)+12)) = CK
	m.StepsLeft = b - 1
	CM = Fn5133(m, 8452102, CK)
	a = m.M
	b = m.StepsLeft
	m.G0 = qW + CL
	if CM == 0 {
		goto H
	}
	CN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(CN))) = CM
	if CO == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, CO)
	a = m.M
	b = m.StepsLeft
	goto H
i6:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+536)) = j9
	*(*int64)(unsafe.Add(a, uint32(f)+528)) = 16
	aeG = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f)+544)) = aeG
	*(*int64)(unsafe.Add(a, uint32(f)+564)) = aeG
	*(*int32)(unsafe.Add(a, uint32(f)+540)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+588)) = j9
	*(*int32)(unsafe.Add(a, uint32(f)+560)) = U
	*(*uint8)(unsafe.Add(a, uint32(f)+606)) = uint8(j9)
	agG = 11520
	*(*uint16)(unsafe.Add(a, uint32(f)+604)) = uint16(agG)
	*(*int32)(unsafe.Add(a, uint32(f)+600)) = j9
	*(*int64)(unsafe.Add(a, uint32(f)+592)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+580)) = 4
	if t == j8 {
		eW = t
		goto ae
	}
	Cd = int32(*(*int8)(unsafe.Add(a, uint32(ae)+1)))
	qK = ae + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qK
	Ce = Cd & 255
	Cf = 0
	if Cf <= Cd {
		goto jn
	}
	if t == qK {
		eW = t
		goto ae
	}
	Cg = Ce & 127
	Ch = int32(*(*int8)(unsafe.Add(a, uint32(ae)+2)))
	qL = ae + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qL
	Ci = Ch & 255
	if 0 <= Ch {
		goto jo
	}
	if t == qL {
		eW = t
		goto ae
	}
	Cj = Ci<<7&16256 | Cg
	Ck = int32(*(*int8)(unsafe.Add(a, uint32(ae)+3)))
	qM = ae + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qM
	Cl = Ck & 255
	if 0 <= Ck {
		goto jp
	}
	if t == qM {
		eW = t
		goto ae
	}
	Cm = Cl<<14&2080768 | Cj
	Cn = int32(*(*int8)(unsafe.Add(a, uint32(ae)+4)))
	qN = ae + 5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qN
	Co = Cn & 255
	if 0 <= Cn {
		goto jq
	}
	if t == qN {
		eW = t
		goto ae
	}
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	qO = ae + 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qO
	if uint32(Cp) <= 15 {
		goto jr
	}
	eW = qO
ae:
	agH = *(*int32)(unsafe.Add(a, uint32(h)))
	agI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+452)) = 8449072
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = eW + agI - agH
	qP = 1
	qQ = 0
	Cq = f + 448
	agJ = m.G0
	Cr = 16
	qR = agJ - Cr
	m.G0 = qR
	*(*int32)(unsafe.Add(a, uint32(qR)+12)) = Cq
	m.StepsLeft = b - 1
	Cs = Fn5133(m, 8452102, Cq)
	a = m.M
	b = m.StepsLeft
	m.G0 = qR + Cr
	if Cs != 0 {
		goto js
	}
	c1 = h
	c2 = N
	c3 = X
	dF = qQ
	c4 = T
	aW = f
	dG = al
	dH = qP
	dI = am
	c5 = Y
	dJ = z
	c6 = 0
	c7 = C
	dK = an
	c8 = D
	c9 = E
	ci = U
	cj = V
	da = Z
	db = O
	dc = P
	dd = Q
	de = R
	df = aa
	dg = ab
	goto F
i7:
	aeF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(f)+676)) = aeF
	*(*int32)(unsafe.Add(a, uint32(f)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+532)) = aeF
	*(*int32)(unsafe.Add(a, uint32(f)+816)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+672)) = D
	if t == j8 {
		eV = t
		goto af
	}
	BV = int32(*(*int8)(unsafe.Add(a, uint32(ae)+1)))
	qC = ae + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qC
	BW = BV & 255
	BX = 0
	if BX <= BV {
		goto jt
	}
	if t == qC {
		eV = t
		goto af
	}
	BY = BW & 127
	BZ = int32(*(*int8)(unsafe.Add(a, uint32(ae)+2)))
	qD = ae + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qD
	B0 = BZ & 255
	if 0 <= BZ {
		goto ju
	}
	if t == qD {
		eV = t
		goto af
	}
	B1 = B0<<7&16256 | BY
	B2 = int32(*(*int8)(unsafe.Add(a, uint32(ae)+3)))
	qE = ae + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qE
	B3 = B2 & 255
	if 0 <= B2 {
		goto jv
	}
	if t == qE {
		eV = t
		goto af
	}
	B4 = B3<<14&2080768 | B1
	B5 = int32(*(*int8)(unsafe.Add(a, uint32(ae)+4)))
	qF = ae + 5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qF
	B6 = B5 & 255
	if 0 <= B5 {
		goto jw
	}
	if t == qF {
		eV = t
		goto af
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	qG = ae + 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = qG
	if uint32(B7) <= 15 {
		goto jx
	}
	eV = qG
af:
	agD = *(*int32)(unsafe.Add(a, uint32(h)))
	agE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+420)) = 8443549
	*(*int32)(unsafe.Add(a, uint32(f)+416)) = eV + agE - agD
	qH = 1
	qI = 0
	B8 = f + 416
	agF = m.G0
	B9 = 16
	qJ = agF - B9
	m.G0 = qJ
	*(*int32)(unsafe.Add(a, uint32(qJ)+12)) = B8
	m.StepsLeft = b - 1
	Ca = Fn5133(m, 8452102, B8)
	a = m.M
	b = m.StepsLeft
	m.G0 = qJ + B9
	if Ca == 0 {
		dL = qI
		dM = qH
		dh = 0
		goto E
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Ca
	if Cc == 0 {
		goto jy
	}
	m.StepsLeft = b - 1
	Fn1062(m, Cc)
	a = m.M
	b = m.StepsLeft
	dL = qI
	dM = qH
	dh = 0
	goto E
jx:
	Fo = qG
	el = B6<<21&266338304 | B7<<28 | B4
	goto ct
jt:
	lb = 0
	lc = qC
	ld = BW
	le = BX
	goto aR
ju:
	lb = 7
	lc = qD
	ld = B0
	le = BY
	goto aR
jv:
	lb = 14
	lc = qE
	ld = B3
	le = B1
	goto aR
jw:
	lb = 21
	lc = qF
	ld = B6
	le = B4
	goto aR
jy:
	dL = qI
	dM = qH
	dh = 0
	goto E
js:
	Ct = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Ct))) = Cs
	if Cu == 0 {
		goto jz
	}
	m.StepsLeft = b - 1
	Fn1062(m, Cu)
	a = m.M
	b = m.StepsLeft
	c1 = h
	c2 = N
	c3 = X
	dF = qQ
	c4 = T
	aW = f
	dG = al
	dH = qP
	dI = am
	c5 = Y
	dJ = z
	c6 = 0
	c7 = C
	dK = an
	c8 = D
	c9 = E
	ci = U
	cj = V
	da = Z
	db = O
	dc = P
	dd = Q
	de = R
	df = aa
	dg = ab
	goto F
jr:
	CS = qO
	dA = Co<<21&266338304 | Cp<<28 | Cm
	goto cz
jn:
	ke = 0
	kf = Cf
	kg = Ce
	kh = qK
	goto aS
jo:
	ke = 7
	kf = Cg
	kg = Ci
	kh = qL
	goto aS
jp:
	ke = 14
	kf = Cj
	kg = Cl
	kh = qM
	goto aS
jq:
	ke = 21
	kf = Cm
	kg = Co
	kh = qN
	goto aS
jz:
	c1 = h
	c2 = N
	c3 = X
	dF = qQ
	c4 = T
	aW = f
	dG = al
	dH = qP
	dI = am
	c5 = Y
	dJ = z
	c6 = 0
	c7 = C
	dK = an
	c8 = D
	c9 = E
	ci = U
	cj = V
	da = Z
	db = O
	dc = P
	dd = Q
	de = R
	df = aa
	dg = ab
	goto F
jg:
	agM = *(*int32)(unsafe.Add(a, uint32(h)))
	agN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(bE))) = agN + Cv - agM
	ka = 0
	m.StepsLeft = b - 1
	Cw = Fn5132(m, 8452102, bE)
	a = m.M
	b = m.StepsLeft
	if Cw == ka {
		br = ka
		goto w
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = Cw
	if Cy == 0 {
		br = ka
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, Cy)
	a = m.M
	b = m.StepsLeft
	br = ka
	goto w
jl:
	*(*int64)(unsafe.Add(a, uint32(hp))) = py << 1
	br = hq
	goto w
jj:
	aeJ = 1
	*(*int64)(unsafe.Add(a, uint32(hp))) = py<<(uint(aeJ)%64) | aeJ
	br = hq
	goto w
jh:
	*(*int64)(unsafe.Add(a, uint32(bE)+24)) = 510
	m.StepsLeft = b - 1
	qU = Fn7080(m, h, agK, base.B2i32(qT == 99), bE+24)
	a = m.M
	b = m.StepsLeft
	if qU == 0 {
		br = qU
		goto w
	}
	ayV = *(*int64)(unsafe.Add(a, uint32(bE)+24))
	*(*int64)(unsafe.Add(a, uint32(hp))) = ayV
	br = qU
	goto w
ji:
	aeI = 1
	*(*int64)(unsafe.Add(a, uint32(hp))) = py<<(uint(aeI)%64) | aeI
	br = hq
	goto w
jk:
	aeH = 1
	*(*int64)(unsafe.Add(a, uint32(hp))) = py<<(uint(aeH)%64) | aeH
	br = hq
	goto w
jA:
	agW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if agW != 0 {
		goto bz
	}
	ayW = *(*int64)(unsafe.Add(a, uint32(f)+824))
	*(*uint8)(unsafe.Add(a, uint32(z)+24)) = uint8(CE)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ayW
	agX = 3
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(agX)
	aM = h
	fv = N
	fw = X
	di = T
	F = f
	sf = al
	lo = am
	fx = Y
	eo = z
	lp = aV
	fy = C
	ep = an
	fz = D
	fA = E
	fB = U
	fC = V
	fD = Z
	fE = O
	fF = P
	fG = Q
	fH = R
	fI = aa
	fJ = ab
	goto bE
jm:
	CE = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = kc + 1
	if uint32(CE) < 2 {
		goto jA
	}
	agQ = *(*int32)(unsafe.Add(a, uint32(h)))
	agR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+516)) = 8434089
	*(*int32)(unsafe.Add(a, uint32(f)+512)) = kc + agR - agQ + 1
	CF = f + 512
	agS = m.G0
	CG = 16
	qV = agS - CG
	m.G0 = qV
	*(*int32)(unsafe.Add(a, uint32(qV)+12)) = CF
	m.StepsLeft = b - 1
	CH = Fn5133(m, 8452102, CF)
	a = m.M
	b = m.StepsLeft
	m.G0 = qV + CG
	if CH == 0 {
		goto H
	}
	CI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = CH
	if CJ == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, CJ)
	a = m.M
	b = m.StepsLeft
	goto H
ib:
	ag3 = *(*int32)(unsafe.Add(a, uint32(h)))
	ag4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+468)) = 8425080
	*(*int32)(unsafe.Add(a, uint32(f)+464)) = ag4 + CS - ag3
	qX = 1
	qY = 0
	CT = f + 464
	ag5 = m.G0
	CU = 16
	qZ = ag5 - CU
	m.G0 = qZ
	*(*int32)(unsafe.Add(a, uint32(qZ)+12)) = CT
	m.StepsLeft = b - 1
	CV = Fn5133(m, 8452102, CT)
	a = m.M
	b = m.StepsLeft
	m.G0 = qZ + CU
	if CV == 0 {
		goto jB
	}
	CW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	CX = *(*int32)(unsafe.Add(a, uint32(CW)))
	*(*int32)(unsafe.Add(a, uint32(CW))) = CV
	if CX == 0 {
		goto jC
	}
	m.StepsLeft = b - 1
	Fn1062(m, CX)
	a = m.M
	b = m.StepsLeft
	c1 = h
	c2 = N
	c3 = X
	dF = qY
	c4 = T
	aW = f
	dG = al
	dH = qX
	dI = am
	c5 = Y
	dJ = z
	c6 = 0
	c7 = C
	dK = an
	c8 = D
	c9 = E
	ci = U
	cj = V
	da = Z
	db = O
	dc = P
	dd = Q
	de = R
	df = aa
	dg = ab
	goto F
jB:
	c1 = h
	c2 = N
	c3 = X
	dF = qY
	c4 = T
	aW = f
	dG = al
	dH = qX
	dI = am
	c5 = Y
	dJ = z
	c6 = 0
	c7 = C
	dK = an
	c8 = D
	c9 = E
	ci = U
	cj = V
	da = Z
	db = O
	dc = P
	dd = Q
	de = R
	df = aa
	dg = ab
	goto F
jC:
	c1 = h
	c2 = N
	c3 = X
	dF = qY
	c4 = T
	aW = f
	dG = al
	dH = qX
	dI = am
	c5 = Y
	dJ = z
	c6 = 0
	c7 = C
	dK = an
	c8 = D
	c9 = E
	ci = U
	cj = V
	da = Z
	db = O
	dc = P
	dd = Q
	de = R
	df = aa
	dg = ab
	goto F
iv:
	dD = h
	hD = N
	hE = X
	hF = T
	dE = f
	hG = al
	hH = am
	hI = Y
	rF = Dr
	hJ = z
	hK = aV
	hL = C
	hM = an
	hN = D
	hO = E
	hP = U
	hQ = V
	hR = Z
	hS = O
	hT = P
	hU = Q
	hV = R
	hW = aa
	hX = ab
	rG = 8434089
	goto cD
ic:
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+832)) = CZ
	*(*int64)(unsafe.Add(a, uint32(f)+824)) = 16
	re = CZ
	goto cE
cA:
	m.StepsLeft = b - 1
	q7 = Fn1061(m, q6<<4)
	a = m.M
	b = m.StepsLeft
	if q7 == 0 {
		goto jD
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if C8 != 0 {
		goto jE
	}
jF:
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = q6
	*(*int32)(unsafe.Add(a, uint32(cW))) = q7
	goto ik
id:
	q1 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	q2 = dA + q1
	if base.B2i32(uint32(q2) < uint32(q1))|base.B2i32(67108863 < uint32(q2)) != 0 {
		q8 = 0
		goto cC
	}
	C0 = 0
	C1 = 4
	C2 = (C0 - base.I32_clz(q2<<(uint(C1)%32)-1)) & 31
	if uint32(C2) < uint32(C1) {
		q8 = C0
		goto cC
	}
	C3 = int32(uint32(int32(1)<<(uint(C2)%32)) >> 4)
	C4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if C4 != 16 {
		ki = q1
		ht = C4
		kj = C3
		goto cB
	}
	q6 = C3
	goto cA
ie:
	ki = 0
	ht = q3
	kj = q0
	goto cB
ig:
	ko = 0
	goto bF
ih:
	ko = 0
	goto bF
ii:
	kk = ht
	kl = q5
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayX = *(*int64)(unsafe.Add(a, uint32(kk)+8))
	*(*int64)(unsafe.Add(a, uint32(kl)+8)) = ayX
	ayY = *(*int64)(unsafe.Add(a, uint32(kk)))
	*(*int64)(unsafe.Add(a, uint32(kl))) = ayY
	C6 = 16
	C7 = kk + C6
	if uint32(C7) < uint32(ht+ki<<4) {
		kk = C7
		kl = kl + C6
		goto jG
	}
	goto ij
jD:
	ko = 0
	goto bF
jE:
	C9 = 16
	km = C9
	kn = q7
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayZ = *(*int64)(unsafe.Add(a, uint32(km)+8))
	*(*int64)(unsafe.Add(a, uint32(kn)+8)) = ayZ
	ay0 = *(*int64)(unsafe.Add(a, uint32(km)))
	*(*int64)(unsafe.Add(a, uint32(kn))) = ay0
	Da = 16
	Db = km + Da
	if uint32(Db) < uint32(C8<<4+C9) {
		km = Db
		kn = kn + Da
		goto jH
	}
	goto jF
il:
	d4 = h
	d5 = N
	d6 = X
	fs = 0
	d7 = T
	w = f
	d8 = al
	d9 = am
	ea = Y
	S = z
	ft = aV
	eb = C
	ec = an
	ed = D
	ee = E
	cY = U
	cZ = V
	ef = Z
	eg = O
	eh = P
	ei = Q
	ej = R
	c0 = aa
	ek = ab
	goto ac
io:
	ahd = *(*int32)(unsafe.Add(a, uint32(h)))
	ahe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(bF))) = ahe + Dg - ahd
	kr = 0
	m.StepsLeft = b - 1
	Dh = Fn5132(m, 8452102, bF)
	a = m.M
	b = m.StepsLeft
	if Dh == kr {
		bs = kr
		goto v
	}
	Di = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	*(*int32)(unsafe.Add(a, uint32(Di))) = Dh
	if Dj == 0 {
		bs = kr
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, Dj)
	a = m.M
	b = m.StepsLeft
	bs = kr
	goto v
it:
	*(*int64)(unsafe.Add(a, uint32(hu))) = pz << 1
	bs = hv
	goto v
ir:
	aeM = 1
	*(*int64)(unsafe.Add(a, uint32(hu))) = pz<<(uint(aeM)%64) | aeM
	bs = hv
	goto v
ip:
	*(*int64)(unsafe.Add(a, uint32(bF)+24)) = 510
	m.StepsLeft = b - 1
	rb = Fn7080(m, h, aha, base.B2i32(ra == 99), bF+24)
	a = m.M
	b = m.StepsLeft
	if rb == 0 {
		bs = rb
		goto v
	}
	ay1 = *(*int64)(unsafe.Add(a, uint32(bF)+24))
	*(*int64)(unsafe.Add(a, uint32(hu))) = ay1
	bs = rb
	goto v
iq:
	aeL = 1
	*(*int64)(unsafe.Add(a, uint32(hu))) = pz<<(uint(aeL)%64) | aeL
	bs = hv
	goto v
is:
	aeK = 1
	*(*int64)(unsafe.Add(a, uint32(hu))) = pz<<(uint(aeK)%64) | aeK
	bs = hv
	goto v
iu:
	d4 = h
	d5 = N
	d6 = X
	fs = 0
	d7 = T
	w = f
	d8 = al
	d9 = am
	ea = Y
	S = z
	ft = aV
	eb = C
	ec = an
	ed = D
	ee = E
	cY = U
	cZ = V
	ef = Z
	eg = O
	eh = P
	ei = Q
	ej = R
	c0 = aa
	ek = ab
	goto ac
iw:
	*(*int32)(unsafe.Add(a, uint32(f)+824)) = 16
	re = rd
	goto cE
ix:
	m.StepsLeft = b - 1
	Fn1062(m, Dv)
	a = m.M
	b = m.StepsLeft
	goto iy
iz:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 16
	Dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Dx == 0 {
		goto cF
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(G)))
	kt = Dy
	ku = 16
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay2 = *(*int64)(unsafe.Add(a, uint32(kt)+8))
	*(*int64)(unsafe.Add(a, uint32(ku)+8)) = ay2
	ay3 = *(*int64)(unsafe.Add(a, uint32(kt)))
	*(*int64)(unsafe.Add(a, uint32(ku))) = ay3
	Dz = 16
	DA = kt + Dz
	if uint32(DA) < uint32(Dy+Dx<<4) {
		kt = DA
		ku = ku + Dz
		goto jI
	}
	goto cF
iA:
	m.StepsLeft = b - 1
	Fn1062(m, DB)
	a = m.M
	b = m.StepsLeft
	goto iB
iC:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = rg
	DE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if DE == 0 {
		goto cG
	}
	DF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	rh = rg
	ri = DF
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aho = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = aho
	DG = 4
	DH = ri + DG
	if uint32(DH) < uint32(DF+DE<<2) {
		rh = rh + DG
		ri = DH
		goto jJ
	}
	goto cG
iD:
	m.StepsLeft = b - 1
	Fn1062(m, DI)
	a = m.M
	b = m.StepsLeft
	goto iE
iF:
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = rj
	ahr = *(*int32)(unsafe.Add(a, uint32(G)+36))
	DL = ahr << 2
	if DL == 0 {
		goto cH
	}
	ahs = *(*int32)(unsafe.Add(a, uint32(G)+32))
	base.MemoryCopy(m, rj, ahs, DL)
	goto cH
iG:
	m.StepsLeft = b - 1
	Fn1062(m, DM)
	a = m.M
	b = m.StepsLeft
	goto iH
iI:
	*(*int32)(unsafe.Add(a, uint32(ai)+52)) = 4
	ahv = *(*int32)(unsafe.Add(a, uint32(G)+56))
	DO = ahv << 2
	if DO == 0 {
		goto cI
	}
	ahw = *(*int32)(unsafe.Add(a, uint32(G)+52))
	base.MemoryCopy(m, int32(4), ahw, DO)
	goto cI
iJ:
	m.StepsLeft = b - 1
	Fn1062(m, DP)
	a = m.M
	b = m.StepsLeft
	goto iK
iL:
	m.StepsLeft = b - 1
	Fn1062(m, DQ)
	a = m.M
	b = m.StepsLeft
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn1062(m, DR)
	a = m.M
	b = m.StepsLeft
	goto iO
iP:
	m.StepsLeft = b - 1
	Fn1062(m, DS)
	a = m.M
	b = m.StepsLeft
	goto iQ
jK:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607960
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	ahE = 16
	*(*uint8)(unsafe.Add(a, uint32(H)+76)) = uint8(ahE)
	D9 = l + 12
	*(*int32)(unsafe.Add(a, uint32(l))) = D9
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 274877906962
	rr = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(rr)
	Ea = l + 96
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = Ea
	*(*int64)(unsafe.Add(a, uint32(l)+164)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = 8589934610
	aeO = 0
	*(*int64)(unsafe.Add(a, uint32(l)+14)) = aeO
	ahF = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(ahF)
	*(*int64)(unsafe.Add(a, uint32(l)+22)) = aeO
	*(*uint8)(unsafe.Add(a, uint32(l)+96)) = uint8(rr)
	*(*int64)(unsafe.Add(a, uint32(l)+88)) = 274877906945
	Eb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if Eb == rr {
		goto cY
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(H)))
	eY = l + 84
	hy = Ec
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 1
	aeP = *(*int64)(unsafe.Add(a, uint32(hy)))
	if uint64(aeP&510) < 238 {
		goto jM
	}
	Ed = int32(uint32(base.I32_wrap_i64(aeP)) >> (uint(d0) % 32))
jN:
	switch Ed&255 - 111 {
	case 0, 14, 16:
		goto jO
	default:
	case 8:
		goto jP
	case 9:
		bt = d0
		eZ = d0
		goto ag
	case 12:
		goto jQ
	case 13, 15:
		goto jR
	}
	Ee = 0
	bt = Ee
	eZ = Ee
ag:
	ahG = *(*int32)(unsafe.Add(a, uint32(l)+168))
	Ef = ahG + 1
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = Ef
	if uint32(Ef) < 10001 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590255
	base.Wasm_trap_unreachable()
	for {
	}
iR:
	DV = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	rk = DU + DV
	if base.B2i32(uint32(rk) < uint32(DV))|base.B2i32(268435455 < uint32(rk)) != 0 {
		rq = 0
		goto cL
	}
	DW = 0
	DX = 2
	DY = (DW - base.I32_clz(rk<<(uint(DX)%32)-1)) & 31
	if uint32(DY) < uint32(DX) {
		rq = DW
		goto cL
	}
	ahB = *(*int32)(unsafe.Add(a, uint32(dB)))
	cX = ahB
	hw = int32(uint32(int32(1)<<(uint(DY)%32)) >> 2)
	goto bG
iS:
	D1 = 0
	if hx == D1 {
		kx = D1
		goto bH
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if D2 == 0 {
		goto cK
	}
	rm = hx
	rn = cX
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahC = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ahC
	D3 = 4
	D4 = rn + D3
	if uint32(D4) < uint32(cX+D2<<2) {
		rm = rm + D3
		rn = D4
		goto jT
	}
	goto cK
iT:
	ro = cX
	rp = hx
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahD = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = ahD
	D7 = 4
	D8 = ro + D7
	if uint32(D8) < uint32(cX+D6<<2) {
		ro = D8
		rp = rp + D7
		goto jU
	}
	goto iU
ah:
	EV = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if Ea != EV {
		goto jV
	}
jW:
	EW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if EW == D9 {
		hC = e4
		kL = e5
		kM = e6
		rD = fr
		kN = e7
		kO = e8
		kP = e9
		rE = dC
		kQ = fa
		kR = fb
		kS = fc
		kT = fd
		kU = fe
		kV = ff
		kW = fg
		kX = fh
		kY = fi
		kZ = fj
		k0 = fk
		k1 = fl
		k2 = fm
		k3 = fn
		k4 = fo
		k5 = fp
		k6 = fq
		goto cM
	}
	m.StepsLeft = b - 1
	Fn1062(m, EW)
	a = m.M
	b = m.StepsLeft
	hC = e4
	kL = e5
	kM = e6
	rD = fr
	kN = e7
	kO = e8
	kP = e9
	rE = dC
	kQ = fa
	kR = fb
	kS = fc
	kT = fd
	kU = fe
	kV = ff
	kW = fg
	kX = fh
	kY = fi
	kZ = fj
	k0 = fk
	k1 = fl
	k2 = fm
	k3 = fn
	k4 = fo
	k5 = fp
	k6 = fq
	goto cM
cZ:
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = EQ
	rC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if rC == 0 {
		goto c0
	}
	aiK = *(*int32)(unsafe.Add(a, uint32(l)))
	kI = rC
	ER = rC<<3 ^ -4
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kI == 0 {
		goto c0
	}
	ES = ER + 8
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(kI+(aiK-1)))))
	if d3 == 0 {
		kI = kI - 1
		ER = ES
		goto jX
	}
	if base.I32_extend8_s(d3) < 0 {
		e3 = 7
		goto ai
	}
	if 63 < uint32(d3) {
		e3 = 6
		goto ai
	}
	if 31 < uint32(d3) {
		e3 = 5
		goto ai
	}
	if 15 < uint32(d3) {
		e3 = 4
		goto ai
	}
	if uint32(d3) <= 7 {
		goto jY
	}
	e3 = 3
ai:
	kJ = (e3 - ES) & -4
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = kJ
	if uint32(kJ) < 17 {
		kK = 2
		goto bI
	}
	EU = kJ + (0-kJ)&4 - 16
	if 135 < uint32(EU) {
		kK = 25
		goto bI
	}
	aiL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(EU)>>3))+uint32(_consts[22]))))
	kK = aiL
bI:
	*(*uint8)(unsafe.Add(a, uint32(H)+77)) = uint8(kK)
	e4 = h
	e5 = N
	e6 = X
	e7 = T
	e8 = f
	e9 = al
	dC = l
	fa = am
	fb = Y
	fc = z
	fd = aV
	fe = C
	ff = an
	fg = D
	fh = E
	fi = U
	fj = V
	fk = Z
	fl = O
	fm = P
	fn = Q
	fo = R
	fp = aa
	fq = ab
	fr = 1
	goto ah
cY:
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = 0
	EQ = -1
	goto cZ
jZ:
	aiH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if aiH != 1 {
		goto cY
	}
	EK = 4
	rA = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if rA == 0 {
		rB = EK
		goto c1
	}
	aiI = *(*int32)(unsafe.Add(a, uint32(l)+84))
	kH = rA
	EL = rA<<3 ^ -4
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kH == 0 {
		rB = EK
		goto c1
	}
	EM = EL + 8
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(kH+(aiI-1)))))
	if d2 == 0 {
		kH = kH - 1
		EL = EM
		goto j0
	}
	if base.I32_extend8_s(d2) < 0 {
		e2 = 7
		goto aj
	}
	if 63 < uint32(d2) {
		e2 = 6
		goto aj
	}
	if 31 < uint32(d2) {
		e2 = 5
		goto aj
	}
	if 15 < uint32(d2) {
		e2 = 4
		goto aj
	}
	if 7 < uint32(d2) {
		e2 = 3
		goto aj
	}
	if 4 <= uint32(d2) {
		goto j1
	}
	EN = 0
j2:
	e2 = EN
aj:
	EO = e2 - EM
	if uint32(EO) <= 4 {
		goto j3
	}
	EP = EO
j4:
	rB = EP & -4
c1:
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = rB
	aiJ = *(*int32)(unsafe.Add(a, uint32(l)+164))
	EQ = aiJ & 511
	goto cZ
jQ:
	bt = 16
	eZ = d0
	goto ag
jR:
	bt = 8
	eZ = d0
	goto ag
jO:
	bt = 4
	eZ = d0
	goto ag
jP:
	bt = 2
	eZ = d0
	goto ag
jM:
	Ed = 111
	goto jN
aV:
	ait = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aiu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(ait+aiu<<2))) = d1
	aiv = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aiv + 1
	aeQ = *(*int64)(unsafe.Add(a, uint32(hy)))
	aeR = aeQ & 510
	if base.B2i32(237 < uint64(aeR))|base.I32_wrap_i64(aeQ&1) != 0 {
		goto j5
	}
	aiw = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+78)) = uint8(aiw)
	ay6 = *(*int64)(unsafe.Add(a, uint32(hy)))
	aeS = ay6 & 510
j6:
	if 237 < uint64(aeS) {
		goto c2
	}
	if uint32(d1) <= 4294966783 {
		goto j7
	}
	EH = *(*int32)(unsafe.Add(a, uint32(H)+36))
	aiC = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if EH == aiC {
		goto j8
	}
	EI = EH
j9:
	aiF = *(*int32)(unsafe.Add(a, uint32(H)+32))
	*(*int32)(unsafe.Add(a, uint32(aiF+EI<<2))) = d1 & 511
	aiG = *(*int32)(unsafe.Add(a, uint32(H)+36))
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = aiG + 1
c2:
	EJ = hy + 16
	if EJ != Ec+Eb<<4 {
		hy = EJ
		goto jL
	}
	goto jZ
bJ:
	*(*int32)(unsafe.Add(a, uint32(l)+164)) = rz
	*(*int32)(unsafe.Add(a, uint32(l)+172)) = -1
	ail = *(*int32)(unsafe.Add(a, uint32(l)+88))
	ED = l + 172
	m.StepsLeft = b - 1
	aim = Fn7361(m, eY, bt, 0, ail, ED)
	a = m.M
	b = m.StepsLeft
	if aim != 1 {
		goto ka
	}
kb:
	aiq = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(aiq)
	air = *(*int32)(unsafe.Add(a, uint32(l)+164))
	ais = *(*int32)(unsafe.Add(a, uint32(l)+172))
	d1 = air | ais<<9
	goto aV
c3:
	aik = int32(int64(rx) | int64(int32(15)<<(uint(ry)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Ev))) = uint8(aik)
	rz = ry + rw
	goto bJ
kc:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
kd:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607960
	base.Wasm_trap_unreachable()
	for {
	}
ke:
	if uint32(e1) < uint32(kB) {
		goto kf
	}
	EC = e1
kg:
	aii = m.G0
	kG = aii - 16
	m.G0 = kG
	*(*int32)(unsafe.Add(a, uint32(kG)+4)) = kB
	*(*int32)(unsafe.Add(a, uint32(kG))) = EC
	m.StepsLeft = b - 1
	aij = Fn10873(m, 8584077, kG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aij
	base.Wasm_trap_unreachable()
	for {
	}
kh:
	aig = m.G0
	kF = aig - 16
	m.G0 = kF
	*(*int32)(unsafe.Add(a, uint32(kF)+4)) = Ep
	*(*int32)(unsafe.Add(a, uint32(kF))) = ru
	m.StepsLeft = b - 1
	aih = Fn10873(m, 8584077, kF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aih
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aie = m.G0
	kE = aie - 16
	m.G0 = kE
	*(*int32)(unsafe.Add(a, uint32(kE)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(kE))) = bu
	m.StepsLeft = b - 1
	aif = Fn10873(m, 8584077, kE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aif
	base.Wasm_trap_unreachable()
	for {
	}
ki:
	if uint32(hz) < uint32(ch) {
		goto kj
	}
	EB = hz
kk:
	aic = m.G0
	kD = aic - 16
	m.G0 = kD
	*(*int32)(unsafe.Add(a, uint32(kD)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(kD))) = EB
	m.StepsLeft = b - 1
	aid = Fn10873(m, 8584077, kD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aid
	base.Wasm_trap_unreachable()
	for {
	}
jS:
	Eg = *(*int32)(unsafe.Add(a, uint32(l)+76))
	Eh = *(*int32)(unsafe.Add(a, uint32(l)+80))
	ahH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if ahH != 0 {
		Ex = Eh
		Ey = Eg
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(l)+172)) = -1
	m.StepsLeft = b - 1
	ahI = Fn7361(m, l, bt, Eh, Eg, l+172)
	a = m.M
	b = m.StepsLeft
	if ahI != 1 {
		goto al
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	ky = *(*int32)(unsafe.Add(a, uint32(l)+76))
	Ei = 24
	Ej = *(*int32)(unsafe.Add(a, uint32(l)+80))
	if uint32(Ei) < uint32(ky-Ej) {
		goto kl
	}
	hz = Ej
km:
	if uint32(hz) < uint32(ky) {
		goto kn
	}
ko:
	if eZ == 0 {
		goto kc
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l)+172))
	bu = int32(uint32(kA) >> 3)
	switch base.I32_ctz(bt) - 1 {
	case 0:
		goto kp
	case 1:
		goto kq
	case 2:
		goto kr
	case 3:
		goto ks
	default:
	}
	if uint32(ch) <= uint32(bu) {
		goto ak
	}
	Eq = bu + e0
	ahQ = int32(*(*uint8)(unsafe.Add(a, uint32(Eq))))
	ahR = ahQ & base.I32_rotl(int32(-2), kA&7)
	*(*uint8)(unsafe.Add(a, uint32(Eq))) = uint8(ahR)
al:
	hB = *(*int32)(unsafe.Add(a, uint32(l)+76))
	rv = *(*int32)(unsafe.Add(a, uint32(l)+80))
	ahW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if ahW != 0 {
		Ex = rv
		Ey = hB
		goto c4
	}
	Et = -1
	Eu = 24
	if uint32(Eu) < uint32(hB-rv) {
		goto kt
	}
	e1 = rv
ku:
	if uint32(hB) <= uint32(e1) {
		rz = Et
		goto bJ
	}
	ahX = *(*int32)(unsafe.Add(a, uint32(l)))
	kB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kC = e1
	rw = e1 << 3
kv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kB) <= uint32(kC) {
		goto ke
	}
	Ev = kC + ahX
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(Ev))))
	if rx&15 == 0 {
		goto kw
	}
	if uint32(rx) < 16 {
		goto kx
	}
	Ew = kC + 1
	if uint32(Ew) < uint32(hB) {
		kC = Ew
		rw = rw + 8
		goto kv
	}
	rz = Et
	goto bJ
ky:
	ah8 = *(*int32)(unsafe.Add(a, uint32(l)))
	EA = ah8 + rt
	ah9 = int32(*(*uint8)(unsafe.Add(a, uint32(EA))))
	aia = ah9 & int32(int64(Em)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(EA))) = uint8(aia)
	aib = *(*int32)(unsafe.Add(a, uint32(l)+172))
	d1 = aib | -512
	goto aV
c4:
	*(*int32)(unsafe.Add(a, uint32(l)+172)) = -1
	m.StepsLeft = b - 1
	ahY = Fn7361(m, l, bt, Ex, Ey, l+172)
	a = m.M
	b = m.StepsLeft
	if ahY == 1 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(l)+172)) = -1
	ah0 = *(*int32)(unsafe.Add(a, uint32(l)+88))
	Ez = l + 172
	m.StepsLeft = b - 1
	ah1 = Fn7361(m, eY, bt, 0, ah0, Ez)
	a = m.M
	b = m.StepsLeft
	if ah1 != 1 {
		goto kA
	}
kB:
	ah5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(ah5)
	ah6 = *(*int32)(unsafe.Add(a, uint32(l)+164))
	ah7 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	d1 = ah6 | ah7<<9
	goto aV
kl:
	hz = ky - Ei
	goto km
kn:
	hA = hz
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ch) <= uint32(hA) {
		goto ki
	}
	Ek = hA + e0
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(Ek))))
	if rs&15 != 0 {
		goto kD
	}
	El = 0
kE:
	Em = int32(15) << (uint(El) % 32)
	ahJ = int32(int64(Em) | int64(rs))
	*(*uint8)(unsafe.Add(a, uint32(Ek))) = uint8(ahJ)
	rt = hA & 536870911
	En = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(rt) < uint32(En) {
		goto ky
	}
	ahK = m.G0
	kz = ahK - 16
	m.G0 = kz
	*(*int32)(unsafe.Add(a, uint32(kz)+4)) = En
	*(*int32)(unsafe.Add(a, uint32(kz))) = rt
	m.StepsLeft = b - 1
	ahL = Fn10873(m, 8584077, kz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ahL
	base.Wasm_trap_unreachable()
	for {
	}
kF:
	goto ko
kG:
	Eo = hA + 1
	if uint32(Eo) < uint32(ky) {
		hA = Eo
		goto kC
	}
	goto kF
kD:
	if 16 <= uint32(rs) {
		goto kG
	}
	El = 4
	goto kE
kp:
	if uint32(ch) <= uint32(bu) {
		goto ak
	}
	Es = bu + e0
	ahU = int32(*(*uint8)(unsafe.Add(a, uint32(Es))))
	ahV = ahU & int32(int64(int32(3)<<(uint(kA&7)%32))^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(Es))) = uint8(ahV)
	goto al
kq:
	if uint32(ch) <= uint32(bu) {
		goto ak
	}
	Er = bu + e0
	ahS = int32(*(*uint8)(unsafe.Add(a, uint32(Er))))
	ahT = ahS & int32(int64(int32(15)<<(uint(kA&7)%32))^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(Er))) = uint8(ahT)
	goto al
ks:
	if uint32(ch) <= uint32(bu) {
		goto ak
	}
	ahN = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+e0))) = uint8(ahN)
	ru = bu + 1
	Ep = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(Ep) <= uint32(ru) {
		goto kh
	}
	ahO = *(*int32)(unsafe.Add(a, uint32(l)))
	ahP = 0
	*(*uint8)(unsafe.Add(a, uint32(ahO+ru))) = uint8(ahP)
	goto al
kr:
	if uint32(ch) <= uint32(bu) {
		goto ak
	}
	ahM = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+e0))) = uint8(ahM)
	goto al
kt:
	e1 = hB - Eu
	goto ku
kw:
	ry = 0
	goto c3
kx:
	ry = 4
	goto c3
kz:
	ahZ = *(*int32)(unsafe.Add(a, uint32(l)+172))
	d1 = ahZ | -512
	goto aV
kH:
	e4 = h
	e5 = N
	e6 = X
	e7 = T
	e8 = f
	e9 = al
	dC = l
	fa = am
	fb = Y
	fc = z
	fd = aV
	fe = C
	ff = an
	fg = D
	fh = E
	fi = U
	fj = V
	fk = Z
	fl = O
	fm = P
	fn = Q
	fo = R
	fp = aa
	fq = ab
	fr = 0
	goto ah
kA:
	m.StepsLeft = b - 1
	ah2 = Fn7360(m, eY)
	a = m.M
	b = m.StepsLeft
	if ah2 == 0 {
		goto kH
	}
	ah3 = *(*int32)(unsafe.Add(a, uint32(l)+88))
	m.StepsLeft = b - 1
	ah4 = Fn7361(m, eY, bt, 0, ah3, Ez)
	a = m.M
	b = m.StepsLeft
	if ah4 != 1 {
		goto kd
	}
	goto kB
kj:
	EB = ch
	goto kk
kf:
	EC = kB
	goto kg
kI:
	e4 = h
	e5 = N
	e6 = X
	e7 = T
	e8 = f
	e9 = al
	dC = l
	fa = am
	fb = Y
	fc = z
	fd = aV
	fe = C
	ff = an
	fg = D
	fh = E
	fi = U
	fj = V
	fk = Z
	fl = O
	fm = P
	fn = Q
	fo = R
	fp = aa
	fq = ab
	fr = 0
	goto ah
ka:
	m.StepsLeft = b - 1
	ain = Fn7360(m, eY)
	a = m.M
	b = m.StepsLeft
	if ain == 0 {
		goto kI
	}
	aio = *(*int32)(unsafe.Add(a, uint32(l)+88))
	m.StepsLeft = b - 1
	aip = Fn7361(m, eY, bt, 0, aio, ED)
	a = m.M
	b = m.StepsLeft
	if aip != 1 {
		goto jK
	}
	goto kb
j5:
	aeS = aeR
	goto j6
j7:
	EE = *(*int32)(unsafe.Add(a, uint32(H)+56))
	aix = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if EE == aix {
		goto kJ
	}
	EG = EE
kK:
	aiA = *(*int32)(unsafe.Add(a, uint32(H)+52))
	*(*int32)(unsafe.Add(a, uint32(aiA+EG<<2))) = int32(uint32(d1) >> 9)
	aiB = *(*int32)(unsafe.Add(a, uint32(H)+56))
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = aiB + 1
	goto c2
kJ:
	EF = 3
	m.StepsLeft = b - 1
	aiy = Fn11080(m, f+580, 1, 4, 2, EF, EF, 268435455)
	a = m.M
	b = m.StepsLeft
	if aiy == 0 {
		e4 = h
		e5 = N
		e6 = X
		e7 = T
		e8 = f
		e9 = al
		dC = l
		fa = am
		fb = Y
		fc = z
		fd = aV
		fe = C
		ff = an
		fg = D
		fh = E
		fi = U
		fj = V
		fk = Z
		fl = O
		fm = P
		fn = Q
		fo = R
		fp = aa
		fq = ab
		fr = 0
		goto ah
	}
	aiz = *(*int32)(unsafe.Add(a, uint32(H)+56))
	EG = aiz
	goto kK
j8:
	m.StepsLeft = b - 1
	aiD = Fn11123(m, f+560, 1, 4)
	a = m.M
	b = m.StepsLeft
	if aiD == 0 {
		e4 = h
		e5 = N
		e6 = X
		e7 = T
		e8 = f
		e9 = al
		dC = l
		fa = am
		fb = Y
		fc = z
		fd = aV
		fe = C
		ff = an
		fg = D
		fh = E
		fi = U
		fj = V
		fk = Z
		fl = O
		fm = P
		fn = Q
		fo = R
		fp = aa
		fq = ab
		fr = 0
		goto ah
	}
	aiE = *(*int32)(unsafe.Add(a, uint32(H)+36))
	EI = aiE
	goto j9
j1:
	EN = 2
	goto j2
j3:
	EP = 4
	goto j4
jY:
	if 4 <= uint32(d3) {
		goto kL
	}
	ET = 0
kM:
	e3 = ET
	goto ai
c0:
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = 0
	kK = 2
	goto bI
kL:
	ET = 2
	goto kM
jV:
	m.StepsLeft = b - 1
	Fn1062(m, EV)
	a = m.M
	b = m.StepsLeft
	goto jW
iV:
	d4 = hC
	d5 = kL
	d6 = kM
	fs = 1
	d7 = kN
	w = kO
	d8 = kP
	d9 = kQ
	ea = kR
	S = kS
	ft = kT
	eb = kU
	ec = kV
	ed = kW
	ee = kX
	cY = kY
	cZ = kZ
	ef = k0
	eg = k1
	eh = k2
	ei = k3
	ej = k4
	c0 = k5
	ek = k6
	goto ac
iW:
	m.StepsLeft = b - 1
	Fn1062(m, E2)
	a = m.M
	b = m.StepsLeft
	goto iX
iY:
	E3 = 0
	c1 = d4
	c2 = d5
	c3 = d6
	dF = E3
	c4 = d7
	aW = w
	dG = d8
	dH = 1
	dI = d9
	c5 = ea
	dJ = S
	c6 = E3
	c7 = eb
	dK = ec
	c8 = ed
	c9 = ee
	ci = cY
	cj = cZ
	da = ef
	db = eg
	dc = eh
	dd = ei
	de = ej
	df = c0
	dg = ek
	goto F
iZ:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 16
	E5 = *(*int32)(unsafe.Add(a, uint32(w)+532))
	if E5 == 0 {
		goto cN
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(w)+528))
	k7 = 16
	k8 = E6
kN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay7 = *(*int64)(unsafe.Add(a, uint32(k8)+8))
	*(*int64)(unsafe.Add(a, uint32(k7)+8)) = ay7
	ay8 = *(*int64)(unsafe.Add(a, uint32(k8)))
	*(*int64)(unsafe.Add(a, uint32(k7))) = ay8
	E7 = 16
	E8 = k8 + E7
	if uint32(E8) < uint32(E6+E5<<4) {
		k7 = k7 + E7
		k8 = E8
		goto kN
	}
	goto cN
i0:
	Fa = S + 40
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = Fa
	Fb = *(*int32)(unsafe.Add(a, uint32(w)+544))
	if Fb == 0 {
		goto cO
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(w)+540))
	rJ = Fc
	rK = Fa
kO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aiW = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = aiW
	Fd = 4
	Fe = rJ + Fd
	if uint32(Fe) < uint32(Fc+Fb<<2) {
		rJ = Fe
		rK = rK + Fd
		goto kO
	}
	goto cO
i1:
	Fg = S + 60
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = Fg
	aiZ = *(*int32)(unsafe.Add(a, uint32(w)+564))
	Fh = aiZ << 2
	if Fh == 0 {
		goto cP
	}
	ai0 = *(*int32)(unsafe.Add(a, uint32(w)+560))
	base.MemoryCopy(m, Fg, ai0, Fh)
	goto cP
i2:
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = 4
	ai3 = *(*int32)(unsafe.Add(a, uint32(w)+584))
	Fj = ai3 << 2
	if Fj == 0 {
		goto cQ
	}
	ai4 = *(*int32)(unsafe.Add(a, uint32(w)+580))
	base.MemoryCopy(m, int32(4), ai4, Fj)
	goto cQ
h3:
	m.StepsLeft = b - 1
	Fn1062(m, Fk)
	a = m.M
	b = m.StepsLeft
	goto h4
h5:
	m.StepsLeft = b - 1
	Fn1062(m, Fl)
	a = m.M
	b = m.StepsLeft
	goto h6
h7:
	m.StepsLeft = b - 1
	Fn1062(m, Fm)
	a = m.M
	b = m.StepsLeft
	goto h8
h9:
	m.StepsLeft = b - 1
	Fn1062(m, Fn)
	a = m.M
	b = m.StepsLeft
	goto ia
hN:
	ai9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aja = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+436)) = 8505711
	*(*int32)(unsafe.Add(a, uint32(f)+432)) = aja + Fo - ai9
	rL = 1
	rM = 0
	Fp = f + 432
	ajb = m.G0
	Fq = 16
	rN = ajb - Fq
	m.G0 = rN
	*(*int32)(unsafe.Add(a, uint32(rN)+12)) = Fp
	m.StepsLeft = b - 1
	Fr = Fn5133(m, 8452102, Fp)
	a = m.M
	b = m.StepsLeft
	m.G0 = rN + Fq
	if Fr == 0 {
		goto kP
	}
	Fs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	*(*int32)(unsafe.Add(a, uint32(Fs))) = Fr
	if Ft == 0 {
		goto kQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ft)
	a = m.M
	b = m.StepsLeft
	dL = rM
	dM = rL
	dh = 0
	goto E
kP:
	dL = rM
	dM = rL
	dh = 0
	goto E
kQ:
	dL = rM
	dM = rL
	dh = 0
	goto E
kR:
	m.StepsLeft = b - 1
	Fn10874(m, hY, Fz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fy = 0
	rP = Fy
	hY = Fy
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if uint32(Fz) <= uint32(hY) {
		goto kR
	}
	ajh = *(*int32)(unsafe.Add(a, uint32(N)+32))
	aji = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.StepsLeft = b - 1
	rQ = Fn7079(m, h, ajh, aji+rP)
	a = m.M
	b = m.StepsLeft
	if rQ == 0 {
		rR = rQ
		goto cv
	}
	if hY != el-1 {
		rP = rP + 8
		hY = hY + 1
		goto kS
	}
	rR = rQ
	goto cv
hO:
	lg = el - lf
	ajc = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if uint32(ajc-lf) < uint32(lg) {
		goto kT
	}
	Fu = lf
kU:
	ajf = *(*int32)(unsafe.Add(a, uint32(ck)))
	Fv = 3
	Fw = ajf + Fu<<(uint(Fv)%32)
	rO = Fw
kV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(rO))) = 510
	Fx = rO + 8
	if uint32(Fx) < uint32(Fw+lg<<(uint(Fv)%32)) {
		rO = Fx
		goto kV
	}
	ajg = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ajg + lg
	goto cu
kT:
	m.StepsLeft = b - 1
	ajd = Fn7060(m, ck, lg)
	a = m.M
	b = m.StepsLeft
	if ajd != 0 {
		aje = *(*int32)(unsafe.Add(a, uint32(ck)+4))
		Fu = aje
		goto kU
	}
	FA = 0
	goto hP
c5:
	if 1001 <= uint32(em) {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1120)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+1124)) = 68719476736
	au = f + 1120
	ll = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(ll) < uint32(em) {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = em
	if em != 0 {
		goto c6
	}
	r0 = 1
c7:
	ln = r0
kY:
	if ln != 0 {
		goto kZ
	}
k0:
	Gv = *(*int32)(unsafe.Add(a, uint32(f)+1120))
	if Gv == O {
		h2 = ln
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, Gv)
	a = m.M
	b = m.StepsLeft
	h2 = ln
	goto aQ
aW:
	FR = li
	em = int32(int64(lj<<(uint(lh)%32)) | int64(lk))
	goto c5
hU:
	FR = rW
	em = FM<<21&266338304 | FN<<28 | FK
	goto c5
hQ:
	lh = 0
	li = rS
	lj = FC
	lk = FD
	goto aW
hR:
	lh = 7
	li = rT
	lj = FG
	lk = FE
	goto aW
hS:
	lh = 14
	li = rU
	lj = FJ
	lk = FH
	goto aW
hT:
	lh = 21
	li = rV
	lj = FM
	lk = FK
	goto aW
kW:
	ajm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ajn = *(*int32)(unsafe.Add(a, uint32(h)))
	ajo = m.G0
	h0 = ajo - 16
	m.G0 = h0
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = 8505743
	*(*int32)(unsafe.Add(a, uint32(h0))) = ajm + FR - ajn
	m.StepsLeft = b - 1
	FS = Fn5132(m, 8452102, h0)
	a = m.M
	b = m.StepsLeft
	if FS == 0 {
		goto c8
	}
	FT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	*(*int32)(unsafe.Add(a, uint32(FT))) = FS
	if FU == 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	Fn1062(m, FU)
	a = m.M
	b = m.StepsLeft
c8:
	m.G0 = h0 + 16
	h2 = 0
	goto aQ
k1:
	m.StepsLeft = b - 1
	Fn10874(m, h1, F0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	FZ = 0
	rY = FZ
	h1 = FZ
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(F0) <= uint32(h1) {
		goto k1
	}
	aju = *(*int32)(unsafe.Add(a, uint32(N)+32))
	ajv = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	rZ = Fn7079(m, h, aju, ajv+rY)
	a = m.M
	b = m.StepsLeft
	if rZ == 0 {
		r0 = rZ
		goto c7
	}
	if h1 != em-1 {
		rY = rY + 8
		h1 = h1 + 1
		goto k2
	}
	r0 = rZ
	goto c7
kX:
	lm = em - ll
	ajp = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(ajp-ll) < uint32(lm) {
		goto k3
	}
	FV = ll
k4:
	ajs = *(*int32)(unsafe.Add(a, uint32(au)))
	FW = 3
	FX = ajs + FV<<(uint(FW)%32)
	rX = FX
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(rX))) = 510
	FY = rX + 8
	if uint32(FY) < uint32(FX+lm<<(uint(FW)%32)) {
		rX = FY
		goto k5
	}
	ajt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ajt + lm
	goto c6
k3:
	m.StepsLeft = b - 1
	ajq = Fn7060(m, au, lm)
	a = m.M
	b = m.StepsLeft
	if ajq != 0 {
		ajr = *(*int32)(unsafe.Add(a, uint32(au)+4))
		FV = ajr
		goto k4
	}
	ln = 0
	goto kY
kZ:
	bH = f + 528
	W = f + 824
	en = f + 1264
	ajw = *(*int32)(unsafe.Add(a, uint32(en)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ajw
	ajx = *(*int32)(unsafe.Add(a, uint32(en)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ajx
	F1 = *(*int32)(unsafe.Add(a, uint32(en)))
	F2 = f + 1280
	if F1 == F2 {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = F1
	*(*int32)(unsafe.Add(a, uint32(en))) = F2
	*(*int64)(unsafe.Add(a, uint32(en)+4)) = 68719476736
c9:
	ajy = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+148)) = ajy
	ajz = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+152)) = ajz
	F8 = *(*int32)(unsafe.Add(a, uint32(au)))
	F9 = f + 1136
	if F8 == F9 {
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(W)+144)) = F8
	*(*int32)(unsafe.Add(a, uint32(au))) = F9
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = 68719476736
da:
	*(*int32)(unsafe.Add(a, uint32(W)+288)) = -1
	ajA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(ajA) < 1001 {
		goto k8
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8588968
	base.Wasm_trap_unreachable()
	for {
	}
k9:
	Gf = *(*int32)(unsafe.Add(a, uint32(bH)))
	r5 = f + 544
	if Gf != r5 {
		goto la
	}
lb:
	ajC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ajC
	ajD = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ajD
	Gg = *(*int32)(unsafe.Add(a, uint32(W)))
	Gh = f + 840
	if Gg == Gh {
		goto lc
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = Gg
	*(*int32)(unsafe.Add(a, uint32(W))) = Gh
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 68719476736
db:
	Gm = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	r8 = f + 688
	if Gm != r8 {
		goto ld
	}
le:
	ajE = *(*int32)(unsafe.Add(a, uint32(W)+148))
	*(*int32)(unsafe.Add(a, uint32(bH)+148)) = ajE
	ajF = *(*int32)(unsafe.Add(a, uint32(W)+152))
	*(*int32)(unsafe.Add(a, uint32(bH)+152)) = ajF
	Gn = *(*int32)(unsafe.Add(a, uint32(W)+144))
	Go = f + 984
	if Gn == Go {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+144)) = Gn
	*(*int32)(unsafe.Add(a, uint32(W)+144)) = Go
	*(*int64)(unsafe.Add(a, uint32(W)+148)) = 68719476736
dc:
	ajG = *(*int32)(unsafe.Add(a, uint32(W)+288))
	*(*int32)(unsafe.Add(a, uint32(bH)+288)) = ajG
	Gt = *(*int32)(unsafe.Add(a, uint32(W)+144))
	if Gt != f+984 {
		goto lg
	}
lh:
	Gu = *(*int32)(unsafe.Add(a, uint32(W)))
	if Gu != f+840 {
		goto li
	}
lj:
	goto k0
k6:
	F3 = f + 840
	*(*int32)(unsafe.Add(a, uint32(W))) = F3
	F4 = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if F4 == 0 {
		goto c9
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(en)))
	r1 = F5
	r2 = F3
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azb = *(*int64)(unsafe.Add(a, uint32(r1)))
	*(*int64)(unsafe.Add(a, uint32(r2))) = azb
	F6 = 8
	F7 = r1 + F6
	if uint32(F7) < uint32(F5+F4<<3) {
		r1 = F7
		r2 = r2 + F6
		goto lk
	}
	goto c9
k7:
	Ga = f + 984
	*(*int32)(unsafe.Add(a, uint32(W)+144)) = Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if Gb == 0 {
		goto da
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(au)))
	r3 = Gc
	r4 = Ga
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azc = *(*int64)(unsafe.Add(a, uint32(r3)))
	*(*int64)(unsafe.Add(a, uint32(r4))) = azc
	Gd = 8
	Ge = r3 + Gd
	if uint32(Ge) < uint32(Gc+Gb<<3) {
		r3 = Ge
		r4 = r4 + Gd
		goto ll
	}
	goto da
lm:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8587529
	base.Wasm_trap_unreachable()
	for {
	}
k8:
	ajB = *(*int32)(unsafe.Add(a, uint32(W)+148))
	if 1001 <= uint32(ajB) {
		goto lm
	}
	goto k9
la:
	m.StepsLeft = b - 1
	Fn1062(m, Gf)
	a = m.M
	b = m.StepsLeft
	goto lb
lc:
	*(*int32)(unsafe.Add(a, uint32(bH))) = r5
	Gi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if Gi == 0 {
		goto db
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(W)))
	r6 = r5
	r7 = Gj
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azd = *(*int64)(unsafe.Add(a, uint32(r7)))
	*(*int64)(unsafe.Add(a, uint32(r6))) = azd
	Gk = 8
	Gl = r7 + Gk
	if uint32(Gl) < uint32(Gj+Gi<<3) {
		r6 = r6 + Gk
		r7 = Gl
		goto ln
	}
	goto db
ld:
	m.StepsLeft = b - 1
	Fn1062(m, Gm)
	a = m.M
	b = m.StepsLeft
	goto le
lf:
	*(*int32)(unsafe.Add(a, uint32(bH)+144)) = r8
	Gp = *(*int32)(unsafe.Add(a, uint32(W)+148))
	if Gp == 0 {
		goto dc
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(W)+144))
	r9 = r8
	sa = Gq
lo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aze = *(*int64)(unsafe.Add(a, uint32(sa)))
	*(*int64)(unsafe.Add(a, uint32(r9))) = aze
	Gr = 8
	Gs = sa + Gr
	if uint32(Gs) < uint32(Gq+Gp<<3) {
		r9 = r9 + Gr
		sa = Gs
		goto lo
	}
	goto dc
lg:
	m.StepsLeft = b - 1
	Fn1062(m, Gt)
	a = m.M
	b = m.StepsLeft
	goto lh
li:
	m.StepsLeft = b - 1
	Fn1062(m, Gu)
	a = m.M
	b = m.StepsLeft
	goto lj
hV:
	m.StepsLeft = b - 1
	Fn1062(m, Gw)
	a = m.M
	b = m.StepsLeft
	goto hW
hX:
	Gx = 0
	dL = Gx
	dM = 1
	dh = Gx
	goto E
hY:
	Gz = qB + 48
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Gz
	GA = *(*int32)(unsafe.Add(a, uint32(f)+532))
	if GA == 0 {
		goto cx
	}
	GB = *(*int32)(unsafe.Add(a, uint32(f)+528))
	sb = GB
	sc = Gz
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azf = *(*int64)(unsafe.Add(a, uint32(sb)))
	*(*int64)(unsafe.Add(a, uint32(sc))) = azf
	GC = 8
	GD = sb + GC
	if uint32(GD) < uint32(GB+GA<<3) {
		sb = GD
		sc = sc + GC
		goto lp
	}
	goto cx
hZ:
	GF = qB + 192
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = GF
	GG = *(*int32)(unsafe.Add(a, uint32(f)+676))
	if GG == 0 {
		goto cy
	}
	GH = *(*int32)(unsafe.Add(a, uint32(f)+672))
	sd = GH
	se = GF
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azg = *(*int64)(unsafe.Add(a, uint32(sd)))
	*(*int64)(unsafe.Add(a, uint32(se))) = azg
	GI = 8
	GJ = sd + GI
	if uint32(GJ) < uint32(GH+GG<<3) {
		sd = GJ
		se = se + GI
		goto lq
	}
	goto cy
hJ:
	m.StepsLeft = b - 1
	Fn1062(m, GK)
	a = m.M
	b = m.StepsLeft
	goto hK
hL:
	m.StepsLeft = b - 1
	Fn1062(m, GL)
	a = m.M
	b = m.StepsLeft
	goto hM
hF:
	ajO = int32(*(*uint16)(unsafe.Add(a, uint32(ep)+12)))
	if !(63 <= uint32(ajO)) {
		*(*int32)(unsafe.Add(a, uint32(eo)+8)) = ep
		ajT = int32(*(*uint16)(unsafe.Add(a, uint32(ep)+12)))
		ajU = ajT + 1
		*(*uint16)(unsafe.Add(a, uint32(eo)+12)) = uint16(ajU)
		goto hG
	}
	ajP = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ajQ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ajR = *(*int32)(unsafe.Add(a, uint32(aM)))
	ajS = m.G0
	h3 = ajS - 16
	m.G0 = h3
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = 8466947
	*(*int32)(unsafe.Add(a, uint32(h3))) = ajP + ajQ - ajR
	m.StepsLeft = b - 1
	GM = Fn5132(m, 8452102, h3)
	a = m.M
	b = m.StepsLeft
	if GM == 0 {
		goto dd
	}
	GN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	GO = *(*int32)(unsafe.Add(a, uint32(GN)))
	*(*int32)(unsafe.Add(a, uint32(GN))) = GM
	if GO == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	Fn1062(m, GO)
	a = m.M
	b = m.StepsLeft
dd:
	m.G0 = h3 + 16
	aY = aM
	aZ = fv
	a0 = fw
	a1 = di
	aF = F
	a2 = 1
	a3 = fx
	a4 = 0
	aN = fy
	a5 = fz
	a6 = fA
	a7 = fB
	a8 = fC
	a9 = fD
	ba = fE
	bb = fF
	bc = fG
	bd = fH
	be = fI
	bf = fJ
	goto u
hH:
	fK = eo + 16
	h4 = -1
	if ep|base.B2i32(lo == 0)|base.B2i32(di != 1) != 0 {
		eq = h4
		goto I
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(fK)+148))
	if 1 < uint32(h5) {
		eq = h4
		goto I
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if 7 < uint32(h6) {
		eq = h4
		goto I
	}
	if h5 == 0 {
		goto de
	}
	ajW = *(*int32)(unsafe.Add(a, uint32(fK)+144))
	aeT = *(*int64)(unsafe.Add(a, uint32(ajW)))
	GP = int32(uint32(base.I32_wrap_i64(aeT)) >> 1)
	GQ = GP & 255
	if uint32(GQ) < 119 {
		goto lr
	}
	GR = GP
ls:
	GS = GR & 255
	if uint32(GS-123) < 5 {
		goto de
	}
	if base.B2i32(aeT&1 == 0)|base.B2i32(GS != 111)|base.B2i32(2 < uint32(GQ-110)) != 0 {
		eq = h4
		goto I
	}
de:
	GT = h6 << 3
	GU = *(*int32)(unsafe.Add(a, uint32(fK)))
	if h6 != 0 {
		goto lt
	}
lu:
	G3 = 1
	G4 = h5<<(uint(G3)%32) | G3
	if h5 == 0 {
		goto lv
	}
	ajX = *(*int32)(unsafe.Add(a, uint32(fK)+144))
	sh = 3
	G5 = h5 << (uint(sh) % 32)
	si = 2
	sj = ajX
	G6 = G4
	G7 = G5
lw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeV = *(*int64)(unsafe.Add(a, uint32(sj)))
	sk = base.I32_wrap_i64(int64(uint64(aeV) >> 1))
	if uint64(aeV&510) < 238 {
		goto lx
	}
	G8 = sk
ly:
	switch G8&255 - 111 {
	case 0:
		goto lz
	default:
	case 12:
		goto lA
	case 13:
		goto lB
	case 14:
		goto lC
	case 15:
		goto lD
	case 16:
		fL = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599913
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(fK)+288)) = eq
	goto hI
lr:
	GR = 111
	goto ls
lt:
	GV = GT
	sg = GU
lE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeU = *(*int64)(unsafe.Add(a, uint32(sg)))
	GW = int32(uint32(base.I32_wrap_i64(aeU)) >> 1)
	GX = GW & 255
	if uint32(GX) < 119 {
		goto lF
	}
	GY = GW
lG:
	GZ = GY & 255
	if base.B2i32(5 <= uint32(GZ-123))&(base.B2i32(aeU&1 == 0)|base.B2i32(GZ != 111)|base.B2i32(2 < uint32(GX-110))) != 0 {
		eq = h4
		goto I
	}
	G1 = 8
	G2 = GV - G1
	if G2 != 0 {
		GV = G2
		sg = sg + G1
		goto lE
	}
	goto lu
lF:
	GY = 111
	goto lG
df:
	Hd = int32(int64(h6<<(uint(sl)%32)) | int64(Hc))
	if h6 == 0 {
		eq = Hd
		goto I
	}
	sm = sl + 3
	sn = GU
	He = GT
	Hf = Hd
lH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeW = *(*int64)(unsafe.Add(a, uint32(sn)))
	so = base.I32_wrap_i64(int64(uint64(aeW) >> 1))
	if uint64(aeW&510) < 238 {
		goto lI
	}
	Hg = so
lJ:
	switch Hg&255 - 111 {
	case 0:
		goto lK
	default:
	case 12:
		goto lL
	case 13:
		goto lM
	case 14:
		goto lN
	case 15:
		goto lO
	case 16:
		fM = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599913
	base.Wasm_trap_unreachable()
	for {
	}
lv:
	sl = 2
	Hc = G4
	goto df
lP:
	sl = int32(uint32(G5-8)>>(uint(sh)%32))*sh + 5
	Hc = Ha
	goto df
L:
	G9 = 8
	Ha = int32(int64(fL<<(uint(si)%32)) | int64(G6))
	Hb = G7 - G9
	if Hb != 0 {
		si = si + 3
		sj = sj + G9
		G6 = Ha
		G7 = Hb
		goto lw
	}
	goto lP
lQ:
	fL = (117 - sk) & 255
	goto L
lz:
	if uint32((sk-110)&255) < 3 {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599936
	base.Wasm_trap_unreachable()
	for {
	}
lA:
	fL = 4
	goto L
lB:
	fL = 3
	goto L
lC:
	fL = 2
	goto L
lD:
	fL = 1
	goto L
lx:
	G8 = 111
	goto ly
lR:
	eq = Hi
	goto I
M:
	Hh = 8
	Hi = int32(int64(fM<<(uint(sm)%32)) | int64(Hf))
	Hj = He - Hh
	if Hj != 0 {
		sm = sm + 3
		sn = sn + Hh
		He = Hj
		Hf = Hi
		goto lH
	}
	goto lR
lS:
	fM = (117 - so) & 255
	goto M
lK:
	if uint32((so-110)&255) < 3 {
		goto lS
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599936
	base.Wasm_trap_unreachable()
	for {
	}
lL:
	fM = 4
	goto M
lM:
	fM = 3
	goto M
lN:
	fM = 2
	goto M
lO:
	fM = 1
	goto M
lI:
	Hg = 111
	goto lJ
lT:
	H1 = aM
	H2 = fv
	H3 = fw
	H4 = di
	H5 = F
	H6 = fx
	H7 = lp
	sG = fy
	H8 = fz
	H9 = fA
	Ia = fB
	Ib = fC
	Ic = fD
	Id = fE
	Ie = fF
	If = fG
	Ig = fH
	Ih = fI
	Ii = fJ
	goto g5
D:
	H0 = sp + 1
	if H0 != di {
		sp = H0
		goto hA
	}
	goto lT
lU:
	akT = m.G0
	lH = akT - 16
	m.G0 = lH
	*(*int32)(unsafe.Add(a, uint32(lH)+4)) = HF
	*(*int32)(unsafe.Add(a, uint32(lH))) = ly
	m.StepsLeft = b - 1
	akU = Fn10873(m, 8584077, lH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = akU
	base.Wasm_trap_unreachable()
	for {
	}
lV:
	akR = m.G0
	lG = akR - 16
	m.G0 = lG
	*(*int32)(unsafe.Add(a, uint32(lG)+4)) = Hy
	*(*int32)(unsafe.Add(a, uint32(lG))) = lu
	m.StepsLeft = b - 1
	akS = Fn10873(m, 8584077, lG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = akS
	base.Wasm_trap_unreachable()
	for {
	}
lW:
	akP = m.G0
	lF = akP - 16
	m.G0 = lF
	*(*int32)(unsafe.Add(a, uint32(lF)+4)) = Hq
	*(*int32)(unsafe.Add(a, uint32(lF))) = lq
	m.StepsLeft = b - 1
	akQ = Fn10873(m, 8584077, lF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = akQ
	base.Wasm_trap_unreachable()
	for {
	}
lX:
	azj = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	azk = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	if azj == azk {
		goto D
	}
	goto e
hB:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
hE:
	akC = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+24)))
	HQ = 1
	HR = akC & HQ
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+24)))
	if HR&base.B2i32(HS == HQ) != 0 {
		goto lX
	}
	if HR|HS != 0 {
		goto e
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	pK = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	if pJ == pK {
		goto D
	}
	afl = 510
	if base.B2i32(237 < uint64(pJ&afl))|base.B2i32(238 <= uint64(pK&afl)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(F)+528)) = pK
	*(*int64)(unsafe.Add(a, uint32(F)+824)) = pJ
	*(*int64)(unsafe.Add(a, uint32(F)+408)) = pJ
	*(*int64)(unsafe.Add(a, uint32(F)+400)) = pK
	id = F + 400
	bL = 1
	jI = *(*int64)(unsafe.Add(a, uint32(F+408)))
	g8 = *(*int64)(unsafe.Add(a, uint32(id)))
	if jI == g8 {
		aE = bL
		goto f
	}
	afm = 1
	afn = 0
	if base.B2i32(base.B2i32(jI&afm == afn) == 0)&base.B2i32(g8&afm == afn) != 0 {
		goto l
	}
	afo = jI & 510
	if afo != 200 {
		goto lY
	}
	pL = g8 & 510
	ie = base.I32_wrap_i64(int64(uint64(jI) >> 9))
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+15)))
	switch HT - 2 {
	case 0:
		goto lZ
	case 1:
		goto l0
	default:
	}
	if base.B2i32(HT == 1)&base.B2i32(pL == 224) != 0 {
		aE = bL
		goto f
	}
	if pL != 200 {
		goto l
	}
dg:
	fQ = base.I32_wrap_i64(int64(uint64(g8) >> 9))
	if ie == fQ {
		aE = bL
		goto f
	}
	lD = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if lD != 0 {
		goto l1
	}
l2:
	lE = ie
l3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HU = base.B2i32(fQ == lE)
	if fQ == lE {
		aE = HU
		goto f
	}
	HV = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	if HV != 0 {
		lE = HV
		goto l3
	}
	aE = HU
f:
	sF = aE
dh:
	if sF == 0 {
		goto e
	}
	goto D
hD:
	sy = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	akq = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if uint32(akq) < uint32(sy) {
		goto e
	}
	if sy == 0 {
		goto D
	}
	HE = 0
	ly = HE
	lz = HE
	sz = sy
l4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HF = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if uint32(HF) <= uint32(ly) {
		goto lU
	}
	akr = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	sA = akr + lz
	HG = 8
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(sA+HG))))
	HI = 1
	HJ = 0
	aks = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	sB = aks + lz
	HK = int32(*(*uint8)(unsafe.Add(a, uint32(sB+HG))))
	if base.B2i32(HH&HI == HJ)|base.B2i32(HK != HI) == HJ {
		goto l5
	}
	if HK|HH&1 != 0 {
		goto e
	}
	pG = *(*int64)(unsafe.Add(a, uint32(sB)))
	pH = *(*int64)(unsafe.Add(a, uint32(sA)))
	if pG == pH {
		lC = sz
		goto di
	}
	afd = 510
	if base.B2i32(237 < uint64(pG&afd))|base.B2i32(238 <= uint64(pH&afd)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(F)+528)) = pH
	*(*int64)(unsafe.Add(a, uint32(F)+824)) = pG
	*(*int64)(unsafe.Add(a, uint32(F)+392)) = pG
	*(*int64)(unsafe.Add(a, uint32(F)+384)) = pH
	ib = F + 384
	bK = 1
	jH = *(*int64)(unsafe.Add(a, uint32(F+392)))
	g7 = *(*int64)(unsafe.Add(a, uint32(ib)))
	if jH == g7 {
		aD = bK
		goto g
	}
	afe = 1
	aff = 0
	if base.B2i32(base.B2i32(jH&afe == aff) == 0)&base.B2i32(g7&afe == aff) != 0 {
		goto m
	}
	afg = jH & 510
	if afg != 200 {
		goto l6
	}
	pI = g7 & 510
	ic = base.I32_wrap_i64(int64(uint64(jH) >> 9))
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+15)))
	switch HL - 2 {
	case 0:
		goto l7
	case 1:
		goto l8
	default:
	}
	if base.B2i32(HL == 1)&base.B2i32(pI == 224) != 0 {
		aD = bK
		goto g
	}
	if pI != 200 {
		goto m
	}
dj:
	fP = base.I32_wrap_i64(int64(uint64(g7) >> 9))
	if ic == fP {
		aD = bK
		goto g
	}
	lA = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	if lA != 0 {
		goto l9
	}
ma:
	lB = ic
mb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HM = base.B2i32(fP == lB)
	if fP == lB {
		aD = HM
		goto g
	}
	HN = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	if HN != 0 {
		lB = HN
		goto mb
	}
	aD = HM
g:
	sD = aD
dk:
	if sD == 0 {
		goto e
	}
	akB = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	lC = akB
di:
	HP = ly + 1
	if uint32(HP) < uint32(lC) {
		ly = HP
		lz = lz + 16
		sz = lC
		goto l4
	}
	goto D
hC:
	Hn = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	aj1 = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if Hn != aj1 {
		goto e
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aX)+164))
	aj2 = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if sq != aj2 {
		goto e
	}
	if sq != 0 {
		goto mc
	}
	su = Hn
md:
	if su == 0 {
		goto D
	}
	Hw = 0
	lu = Hw
	lv = Hw
	Hx = su
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if uint32(Hy) <= uint32(lu) {
		goto lV
	}
	akf = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	pD = *(*int64)(unsafe.Add(a, uint32(akf+lv)))
	akg = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	pE = *(*int64)(unsafe.Add(a, uint32(akg+lv)))
	if pD != pE {
		goto mf
	}
	sx = Hx
mg:
	HD = lu + 1
	if uint32(HD) < uint32(sx) {
		lu = HD
		lv = lv + 8
		Hx = sx
		goto me
	}
	goto D
mc:
	Ho = 0
	lq = Ho
	lr = Ho
	Hp = sq
mh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(aX)+164))
	if uint32(Hq) <= uint32(lq) {
		goto lW
	}
	aj3 = *(*int32)(unsafe.Add(a, uint32(aX)+160))
	pA = *(*int64)(unsafe.Add(a, uint32(aj3+lr)))
	aj4 = *(*int32)(unsafe.Add(a, uint32(ax)+160))
	pB = *(*int64)(unsafe.Add(a, uint32(aj4+lr)))
	if pA != pB {
		goto mi
	}
	st = Hp
mj:
	Hv = lq + 1
	if uint32(Hv) < uint32(st) {
		lq = Hv
		lr = lr + 8
		Hp = st
		goto mh
	}
	ake = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	su = ake
	goto md
mi:
	aeX = 510
	if base.B2i32(237 < uint64(pA&aeX))|base.B2i32(238 <= uint64(pB&aeX)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(F)+528)) = pB
	*(*int64)(unsafe.Add(a, uint32(F)+824)) = pA
	*(*int64)(unsafe.Add(a, uint32(F)+376)) = pA
	*(*int64)(unsafe.Add(a, uint32(F)+368)) = pB
	h7 = F + 368
	bI = 1
	jF = *(*int64)(unsafe.Add(a, uint32(F+376)))
	g5 = *(*int64)(unsafe.Add(a, uint32(h7)))
	if jF == g5 {
		aB = bI
		goto h
	}
	aeY = 1
	aeZ = 0
	if base.B2i32(base.B2i32(jF&aeY == aeZ) == 0)&base.B2i32(g5&aeY == aeZ) != 0 {
		goto n
	}
	ae0 = jF & 510
	if ae0 != 200 {
		goto mk
	}
	pC = g5 & 510
	h8 = base.I32_wrap_i64(int64(uint64(jF) >> 9))
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+15)))
	switch Hr - 2 {
	case 0:
		goto ml
	case 1:
		goto mm
	default:
	}
	if base.B2i32(Hr == 1)&base.B2i32(pC == 224) != 0 {
		aB = bI
		goto h
	}
	if pC != 200 {
		goto n
	}
dl:
	fN = base.I32_wrap_i64(int64(uint64(g5) >> 9))
	if h8 == fN {
		aB = bI
		goto h
	}
	ls = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	if ls != 0 {
		goto mn
	}
mo:
	lt = h8
mp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hs = base.B2i32(fN == lt)
	if fN == lt {
		aB = Hs
		goto h
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	if Ht != 0 {
		lt = Ht
		goto mp
	}
	aB = Hs
h:
	ss = aB
dm:
	if ss == 0 {
		goto e
	}
	akd = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	st = akd
	goto mj
dn:
	ss = base.B2i32(uint64(z5-218) < 4)
	goto dm
do:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = 0
	goto h
mq:
	m.StepsLeft = b - 1
	akc = Fn4354(m, h7)
	a = m.M
	b = m.StepsLeft
	if akc == 2 {
		aB = bI
		goto h
	}
	goto n
mr:
	m.StepsLeft = b - 1
	akb = Fn4354(m, h7)
	a = m.M
	b = m.StepsLeft
	if akb != 3 {
		goto n
	}
	aB = bI
	goto h
ms:
	m.StepsLeft = b - 1
	aka = Fn4354(m, h7)
	a = m.M
	b = m.StepsLeft
	if aka != 1 {
		goto n
	}
	aB = bI
	goto h
mt:
	m.StepsLeft = b - 1
	aj9 = Fn4354(m, h7)
	a = m.M
	b = m.StepsLeft
	if aj9 != 0 {
		goto n
	}
	aB = bI
	goto h
mk:
	ae1 = 510
	z5 = g5 & ae1
	if base.B2i32((jF^g5)&ae1 == 0)&base.B2i32(z5 != 200) != 0 {
		aB = bI
		goto h
	}
	ae2 = int64(uint64(ae0-212) >> 1)
	if 10 < uint64(ae2) {
		goto n
	}
	switch base.I32_wrap_i64(ae2) - 2 {
	case 0:
		goto dn
	case 1:
		goto mu
	case 2, 3, 4:
		goto n
	case 5:
		goto mr
	case 6:
		goto ms
	case 7:
		goto mt
	case 8:
		goto mq
	default:
	}
	goto dn
mu:
	if z5 != 220 {
		goto n
	}
	aB = bI
	goto h
mm:
	ae4 = pC - 200
	if 20 < uint64(ae4) {
		goto n
	}
	switch base.I32_wrap_i64(ae4) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto n
	case 11, 17, 19:
		aB = bI
		goto h
	default:
		goto dl
	}
ml:
	ae3 = pC - 200
	if 20 < uint64(ae3) {
		goto n
	}
	switch base.I32_wrap_i64(ae3) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto n
	case 13, 17, 19:
		aB = bI
		goto h
	default:
		goto dl
	}
mv:
	aj5 = *(*int32)(unsafe.Add(a, uint32(ls)))
	if aj5 != h8 {
		goto do
	}
	aj6 = *(*int32)(unsafe.Add(a, uint32(sr)))
	if aj6 != fN {
		goto do
	}
	Hu = int32(*(*uint16)(unsafe.Add(a, uint32(fN)+12)))
	aj7 = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	if uint32(aj7) <= uint32(Hu) {
		aB = 0
		goto h
	}
	aj8 = *(*int32)(unsafe.Add(a, uint32(ls+Hu<<2)+12))
	ss = base.B2i32(aj8 == sr)
	goto dm
mn:
	sr = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if sr != 0 {
		goto mv
	}
	goto mo
mf:
	ae5 = 510
	if base.B2i32(237 < uint64(pD&ae5))|base.B2i32(238 <= uint64(pE&ae5)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(F)+528)) = pE
	*(*int64)(unsafe.Add(a, uint32(F)+824)) = pD
	*(*int64)(unsafe.Add(a, uint32(F)+360)) = pD
	*(*int64)(unsafe.Add(a, uint32(F)+352)) = pE
	h9 = F + 352
	bJ = 1
	jG = *(*int64)(unsafe.Add(a, uint32(F+360)))
	g6 = *(*int64)(unsafe.Add(a, uint32(h9)))
	if jG == g6 {
		aC = bJ
		goto i
	}
	ae6 = 1
	ae7 = 0
	if base.B2i32(base.B2i32(jG&ae6 == ae7) == 0)&base.B2i32(g6&ae6 == ae7) != 0 {
		goto o
	}
	ae8 = jG & 510
	if ae8 != 200 {
		goto mw
	}
	pF = g6 & 510
	ia = base.I32_wrap_i64(int64(uint64(jG) >> 9))
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+15)))
	switch Hz - 2 {
	case 0:
		goto mx
	case 1:
		goto my
	default:
	}
	if base.B2i32(Hz == 1)&base.B2i32(pF == 224) != 0 {
		aC = bJ
		goto i
	}
	if pF != 200 {
		goto o
	}
dp:
	fO = base.I32_wrap_i64(int64(uint64(g6) >> 9))
	if ia == fO {
		aC = bJ
		goto i
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	if lw != 0 {
		goto mz
	}
mA:
	lx = ia
mB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HA = base.B2i32(fO == lx)
	if fO == lx {
		aC = HA
		goto i
	}
	HB = *(*int32)(unsafe.Add(a, uint32(lx)+8))
	if HB != 0 {
		lx = HB
		goto mB
	}
	aC = HA
i:
	sw = aC
dq:
	if sw == 0 {
		goto e
	}
	akp = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	sx = akp
	goto mg
dr:
	sw = base.B2i32(uint64(z6-218) < 4)
	goto dq
ds:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aC = 0
	goto i
mC:
	m.StepsLeft = b - 1
	ako = Fn4354(m, h9)
	a = m.M
	b = m.StepsLeft
	if ako == 2 {
		aC = bJ
		goto i
	}
	goto o
mD:
	m.StepsLeft = b - 1
	akn = Fn4354(m, h9)
	a = m.M
	b = m.StepsLeft
	if akn != 3 {
		goto o
	}
	aC = bJ
	goto i
mE:
	m.StepsLeft = b - 1
	akm = Fn4354(m, h9)
	a = m.M
	b = m.StepsLeft
	if akm != 1 {
		goto o
	}
	aC = bJ
	goto i
mF:
	m.StepsLeft = b - 1
	akl = Fn4354(m, h9)
	a = m.M
	b = m.StepsLeft
	if akl != 0 {
		goto o
	}
	aC = bJ
	goto i
mw:
	ae9 = 510
	z6 = g6 & ae9
	if base.B2i32((jG^g6)&ae9 == 0)&base.B2i32(z6 != 200) != 0 {
		aC = bJ
		goto i
	}
	afa = int64(uint64(ae8-212) >> 1)
	if 10 < uint64(afa) {
		goto o
	}
	switch base.I32_wrap_i64(afa) - 2 {
	case 0:
		goto dr
	case 1:
		goto mG
	case 2, 3, 4:
		goto o
	case 5:
		goto mD
	case 6:
		goto mE
	case 7:
		goto mF
	case 8:
		goto mC
	default:
	}
	goto dr
mG:
	if z6 != 220 {
		goto o
	}
	aC = bJ
	goto i
my:
	afc = pF - 200
	if 20 < uint64(afc) {
		goto o
	}
	switch base.I32_wrap_i64(afc) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto o
	case 11, 17, 19:
		aC = bJ
		goto i
	default:
		goto dp
	}
mx:
	afb = pF - 200
	if 20 < uint64(afb) {
		goto o
	}
	switch base.I32_wrap_i64(afb) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto o
	case 13, 17, 19:
		aC = bJ
		goto i
	default:
		goto dp
	}
mH:
	akh = *(*int32)(unsafe.Add(a, uint32(lw)))
	if akh != ia {
		goto ds
	}
	aki = *(*int32)(unsafe.Add(a, uint32(sv)))
	if aki != fO {
		goto ds
	}
	HC = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+12)))
	akj = *(*int32)(unsafe.Add(a, uint32(lw)+8))
	if uint32(akj) <= uint32(HC) {
		aC = 0
		goto i
	}
	akk = *(*int32)(unsafe.Add(a, uint32(lw+HC<<2)+12))
	sw = base.B2i32(akk == sv)
	goto dq
mz:
	sv = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if sv != 0 {
		goto mH
	}
	goto mA
l5:
	azh = *(*int64)(unsafe.Add(a, uint32(sB)))
	azi = *(*int64)(unsafe.Add(a, uint32(sA)))
	if azh == azi {
		lC = sz
		goto di
	}
	goto e
dt:
	sD = base.B2i32(uint64(z7-218) < 4)
	goto dk
du:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aD = 0
	goto g
mI:
	m.StepsLeft = b - 1
	akA = Fn4354(m, ib)
	a = m.M
	b = m.StepsLeft
	if akA == 2 {
		aD = bK
		goto g
	}
	goto m
mJ:
	m.StepsLeft = b - 1
	akz = Fn4354(m, ib)
	a = m.M
	b = m.StepsLeft
	if akz != 3 {
		goto m
	}
	aD = bK
	goto g
mK:
	m.StepsLeft = b - 1
	aky = Fn4354(m, ib)
	a = m.M
	b = m.StepsLeft
	if aky != 1 {
		goto m
	}
	aD = bK
	goto g
mL:
	m.StepsLeft = b - 1
	akx = Fn4354(m, ib)
	a = m.M
	b = m.StepsLeft
	if akx != 0 {
		goto m
	}
	aD = bK
	goto g
l6:
	afh = 510
	z7 = g7 & afh
	if base.B2i32((jH^g7)&afh == 0)&base.B2i32(z7 != 200) != 0 {
		aD = bK
		goto g
	}
	afi = int64(uint64(afg-212) >> 1)
	if 10 < uint64(afi) {
		goto m
	}
	switch base.I32_wrap_i64(afi) - 2 {
	case 0:
		goto dt
	case 1:
		goto mM
	case 2, 3, 4:
		goto m
	case 5:
		goto mJ
	case 6:
		goto mK
	case 7:
		goto mL
	case 8:
		goto mI
	default:
	}
	goto dt
mM:
	if z7 != 220 {
		goto m
	}
	aD = bK
	goto g
l8:
	afk = pI - 200
	if 20 < uint64(afk) {
		goto m
	}
	switch base.I32_wrap_i64(afk) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto m
	case 11, 17, 19:
		aD = bK
		goto g
	default:
		goto dj
	}
l7:
	afj = pI - 200
	if 20 < uint64(afj) {
		goto m
	}
	switch base.I32_wrap_i64(afj) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto m
	case 13, 17, 19:
		aD = bK
		goto g
	default:
		goto dj
	}
mN:
	akt = *(*int32)(unsafe.Add(a, uint32(lA)))
	if akt != ic {
		goto du
	}
	aku = *(*int32)(unsafe.Add(a, uint32(sC)))
	if aku != fP {
		goto du
	}
	HO = int32(*(*uint16)(unsafe.Add(a, uint32(fP)+12)))
	akv = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	if uint32(akv) <= uint32(HO) {
		aD = 0
		goto g
	}
	akw = *(*int32)(unsafe.Add(a, uint32(lA+HO<<2)+12))
	sD = base.B2i32(akw == sC)
	goto dk
l9:
	sC = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if sC != 0 {
		goto mN
	}
	goto ma
dv:
	sF = base.B2i32(uint64(z8-218) < 4)
	goto dh
dw:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aE = 0
	goto f
mO:
	m.StepsLeft = b - 1
	akK = Fn4354(m, id)
	a = m.M
	b = m.StepsLeft
	if akK == 2 {
		aE = bL
		goto f
	}
	goto l
mP:
	m.StepsLeft = b - 1
	akJ = Fn4354(m, id)
	a = m.M
	b = m.StepsLeft
	if akJ != 3 {
		goto l
	}
	aE = bL
	goto f
mQ:
	m.StepsLeft = b - 1
	akI = Fn4354(m, id)
	a = m.M
	b = m.StepsLeft
	if akI != 1 {
		goto l
	}
	aE = bL
	goto f
mR:
	m.StepsLeft = b - 1
	akH = Fn4354(m, id)
	a = m.M
	b = m.StepsLeft
	if akH != 0 {
		goto l
	}
	aE = bL
	goto f
lY:
	afp = 510
	z8 = g8 & afp
	if base.B2i32((jI^g8)&afp == 0)&base.B2i32(z8 != 200) != 0 {
		aE = bL
		goto f
	}
	afq = int64(uint64(afo-212) >> 1)
	if 10 < uint64(afq) {
		goto l
	}
	switch base.I32_wrap_i64(afq) - 2 {
	case 0:
		goto dv
	case 1:
		goto mS
	case 2, 3, 4:
		goto l
	case 5:
		goto mP
	case 6:
		goto mQ
	case 7:
		goto mR
	case 8:
		goto mO
	default:
	}
	goto dv
mS:
	if z8 != 220 {
		goto l
	}
	aE = bL
	goto f
l0:
	afs = pL - 200
	if 20 < uint64(afs) {
		goto l
	}
	switch base.I32_wrap_i64(afs) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto l
	case 11, 17, 19:
		aE = bL
		goto f
	default:
		goto dg
	}
lZ:
	afr = pL - 200
	if 20 < uint64(afr) {
		goto l
	}
	switch base.I32_wrap_i64(afr) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto l
	case 13, 17, 19:
		aE = bL
		goto f
	default:
		goto dg
	}
mT:
	akD = *(*int32)(unsafe.Add(a, uint32(lD)))
	if akD != ie {
		goto dw
	}
	akE = *(*int32)(unsafe.Add(a, uint32(sE)))
	if akE != fQ {
		goto dw
	}
	HW = int32(*(*uint16)(unsafe.Add(a, uint32(fQ)+12)))
	akF = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	if uint32(akF) <= uint32(HW) {
		aE = 0
		goto f
	}
	akG = *(*int32)(unsafe.Add(a, uint32(lD+HW<<2)+12))
	sF = base.B2i32(akG == sE)
	goto dh
l1:
	sE = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if sE != 0 {
		goto mT
	}
	goto l2
he:
	cn = cm + 32
	sI = 16
	Ik = sH
mU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akX = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+824)) = akX + sI
	akY = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if akY == 0 {
		goto N
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	Il = -2
	sJ = *(*int32)(unsafe.Add(a, uint32(aF+824)))
	Im = sJ * -480352335
	if uint32(Im) <= 1 {
		goto mV
	}
	lI = Im & Il
mW:
	In = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	sK = int32(uint32(lI) >> (uint(In) % 32))
	Io = ih + sK<<2
	sL = *(*int32)(unsafe.Add(a, uint32(Io)))
	if sL == 0 {
		goto N
	}
	Ip = 32 - In
	if ih != 0 {
		goto mX
	}
	Iq = 0
mY:
	Ir = ih + Iq<<2
	if lI == sL&-2 {
		goto mZ
	}
m0:
	Is = -1
	It = int32(int64(Is<<(uint(Ip)%32)) ^ int64(Is))
	Iu = It & (sK + 1)
	Iv = ih + Iu<<2
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)))
	if Iw == 0 {
		goto N
	}
	sM = 2
	sN = Iw
	sO = Iu
	Ix = Iv
m1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lI == sN&-2 {
		goto m2
	}
m3:
	Iy = (sM + sO) & It
	Iz = ih + Iy<<2
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	if IA != 0 {
		sM = sM + 1
		sN = IA
		sO = Iy
		Ix = Iz
		goto m1
	}
N:
	IE = Ik - 1
	if IE != 0 {
		sI = sI + 312
		Ik = IE
		goto mU
	}
	goto hf
mV:
	lI = Il
	goto mW
mX:
	Iq = int32(1) << (uint(Ip) % 32)
	goto mY
dx:
	if uint32(sP) < 2 {
		goto N
	}
	if sP&1 != 0 {
		goto m4
	}
	*(*int32)(unsafe.Add(a, uint32(sQ))) = 0
m5:
	ak2 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	IC = 1
	ID = ak2 - IC
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = ID
	ak3 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	ak4 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if ak4 != 0 {
		goto m6
	}
	lJ = 0
m7:
	if base.B2i32(uint32(lJ) < 5)|base.B2i32(uint32(int32(uint32(lJ)>>2)) < uint32(ID)) != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	ak5 = Fn2608(m, cn, int32(uint32(lJ)>>1))
	a = m.M
	b = m.StepsLeft
	goto N
mZ:
	akZ = *(*int32)(unsafe.Add(a, uint32(Ir+sK<<3)))
	if akZ == sJ {
		sP = sL
		sQ = Io
		goto dx
	}
	goto m0
m2:
	ak0 = *(*int32)(unsafe.Add(a, uint32(Ir+sO<<3)))
	if ak0 == sJ {
		sP = sN
		sQ = Ix
		goto dx
	}
	goto m3
m4:
	IB = 1
	*(*int32)(unsafe.Add(a, uint32(sQ))) = IB
	ak1 = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = ak1 + IB
	goto m5
m6:
	lJ = IC << (uint(32-ak3) % 32)
	goto m7
hg:
	ala = 0
	*(*uint8)(unsafe.Add(a, uint32(bM)+4)) = uint8(ala)
	m.StepsLeft = b - 1
	Fn3820(m, bM)
	a = m.M
	b = m.StepsLeft
	goto hh
hi:
	m.StepsLeft = b - 1
	Fn1062(m, II)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 0
	goto hj
hk:
	bg = bM + 16
	IJ = 0
m8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alc = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+15)))
	switch alc - 1 {
	case 0:
		goto m9
	case 1:
		goto na
	default:
	}
bK:
	IR = IJ + 1
	ald = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if uint32(IR) < uint32(ald) {
		bg = bg + 312
		IJ = IR
		goto m8
	}
	goto hl
dy:
	m.StepsLeft = b - 1
	Fn1062(m, IQ)
	a = m.M
	b = m.StepsLeft
	goto bK
na:
	IM = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	if IM != 4 {
		goto nb
	}
nc:
	IN = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	if IN != bg+60 {
		goto nd
	}
ne:
	IO = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	if IO != bg+40 {
		goto nf
	}
ng:
	IP = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if IP == 16 {
		goto bK
	}
	IQ = IP
	goto dy
m9:
	IK = *(*int32)(unsafe.Add(a, uint32(bg)+160))
	if IK != bg+176 {
		goto nh
	}
ni:
	IL = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if IL != bg+32 {
		IQ = IL
		goto dy
	}
	goto bK
nh:
	m.StepsLeft = b - 1
	Fn1062(m, IK)
	a = m.M
	b = m.StepsLeft
	goto ni
nb:
	m.StepsLeft = b - 1
	Fn1062(m, IM)
	a = m.M
	b = m.StepsLeft
	goto nc
nd:
	m.StepsLeft = b - 1
	Fn1062(m, IN)
	a = m.M
	b = m.StepsLeft
	goto ne
nf:
	m.StepsLeft = b - 1
	Fn1062(m, IO)
	a = m.M
	b = m.StepsLeft
	goto ng
hm:
	alg = 0
	*(*uint8)(unsafe.Add(a, uint32(bN)+4)) = uint8(alg)
	m.StepsLeft = b - 1
	Fn3820(m, bN)
	a = m.M
	b = m.StepsLeft
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn1062(m, IU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 0
	goto hp
hq:
	bh = bN + 16
	IV = 0
nj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ali = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+15)))
	switch ali - 1 {
	case 0:
		goto nk
	case 1:
		goto nl
	default:
	}
bL:
	I3 = IV + 1
	alj = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if uint32(I3) < uint32(alj) {
		bh = bh + 312
		IV = I3
		goto nj
	}
	goto hr
dz:
	m.StepsLeft = b - 1
	Fn1062(m, I2)
	a = m.M
	b = m.StepsLeft
	goto bL
nl:
	IY = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	if IY != 4 {
		goto nm
	}
nn:
	IZ = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if IZ != bh+60 {
		goto no
	}
np:
	I0 = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	if I0 != bh+40 {
		goto nq
	}
nr:
	I1 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if I1 == 16 {
		goto bL
	}
	I2 = I1
	goto dz
nk:
	IW = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	if IW != bh+176 {
		goto ns
	}
nt:
	IX = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if IX != bh+32 {
		I2 = IX
		goto dz
	}
	goto bL
ns:
	m.StepsLeft = b - 1
	Fn1062(m, IW)
	a = m.M
	b = m.StepsLeft
	goto nt
nm:
	m.StepsLeft = b - 1
	Fn1062(m, IY)
	a = m.M
	b = m.StepsLeft
	goto nn
no:
	m.StepsLeft = b - 1
	Fn1062(m, IZ)
	a = m.M
	b = m.StepsLeft
	goto np
nq:
	m.StepsLeft = b - 1
	Fn1062(m, I0)
	a = m.M
	b = m.StepsLeft
	goto nr
g6:
	alm = 0
	*(*uint8)(unsafe.Add(a, uint32(bO)+4)) = uint8(alm)
	m.StepsLeft = b - 1
	Fn3820(m, bO)
	a = m.M
	b = m.StepsLeft
	goto g7
g8:
	m.StepsLeft = b - 1
	Fn1062(m, I5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = 0
	goto g9
ha:
	bi = bO + 16
	I6 = 0
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alo = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+15)))
	switch alo - 1 {
	case 0:
		goto nv
	case 1:
		goto nw
	default:
	}
bM:
	Je = I6 + 1
	alp = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if uint32(Je) < uint32(alp) {
		bi = bi + 312
		I6 = Je
		goto nu
	}
	goto hb
dA:
	m.StepsLeft = b - 1
	Fn1062(m, Jd)
	a = m.M
	b = m.StepsLeft
	goto bM
nw:
	I9 = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	if I9 != 4 {
		goto nx
	}
ny:
	Ja = *(*int32)(unsafe.Add(a, uint32(bi)+48))
	if Ja != bi+60 {
		goto nz
	}
nA:
	Jb = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	if Jb != bi+40 {
		goto nB
	}
nC:
	Jc = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if Jc == 16 {
		goto bM
	}
	Jd = Jc
	goto dA
nv:
	I7 = *(*int32)(unsafe.Add(a, uint32(bi)+160))
	if I7 != bi+176 {
		goto nD
	}
nE:
	I8 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if I8 != bi+32 {
		Jd = I8
		goto dA
	}
	goto bM
nD:
	m.StepsLeft = b - 1
	Fn1062(m, I7)
	a = m.M
	b = m.StepsLeft
	goto nE
nx:
	m.StepsLeft = b - 1
	Fn1062(m, I9)
	a = m.M
	b = m.StepsLeft
	goto ny
nz:
	m.StepsLeft = b - 1
	Fn1062(m, Ja)
	a = m.M
	b = m.StepsLeft
	goto nA
nB:
	m.StepsLeft = b - 1
	Fn1062(m, Jb)
	a = m.M
	b = m.StepsLeft
	goto nC
hc:
	if ij == 2 {
		goto hd
	}
	if ik&1 != 0 {
		c = er
		j = fR
		aj = fS
		sT = ii
		d = dj
		dk = es
		goto by
	}
	r = dj
	s = es
	goto a
gS:
	alw = *(*int32)(unsafe.Add(a, uint32(dN)))
	alx = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	aly = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = sS
	*(*int32)(unsafe.Add(a, uint32(fU))) = alx + aly - alw
	m.StepsLeft = b - 1
	Jl = Fn5132(m, 8452102, fU)
	a = m.M
	b = m.StepsLeft
	if Jl == 0 {
		goto dB
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	*(*int32)(unsafe.Add(a, uint32(Jm))) = Jl
	if Jn == 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	Fn1062(m, Jn)
	a = m.M
	b = m.StepsLeft
dB:
	m.StepsLeft = b - 1
	Fn1062(m, sS)
	a = m.M
	b = m.StepsLeft
	goto gT
aX:
	s2 = im
	JF = lX
	s3 = int32(int64(lV<<(uint(lW)%32)) | int64(im))
	goto ck
gP:
	s2 = sY
	JF = s0
	s3 = Jy<<21&266338304 | Jz<<28 | sY
	goto ck
gL:
	lV = Jp
	lW = 0
	im = Jq
	lX = sV
	goto aX
gM:
	lV = Jt
	lW = 7
	im = Jr
	lX = sW
	goto aX
gN:
	lV = Jw
	lW = 14
	im = Ju
	lX = sX
	goto aX
gO:
	lV = Jy
	lW = 21
	im = sY
	lX = sZ
	goto aX
gG:
	JG = 0
	lY = s2
nF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1272)) = JH
	*(*int64)(unsafe.Add(a, uint32(d)+1264)) = 1
	m.StepsLeft = b - 1
	alE = Fn7416(m, c, d+1264)
	a = m.M
	b = m.StepsLeft
	if alE == JH {
		goto nG
	}
	JM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = JM
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = 1
	m.StepsLeft = b - 1
	alJ = Fn7416(m, c, d+1120)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if alJ == JM {
		goto nH
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av == bj {
		goto nI
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	JV = 1
	bQ = av + JV
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	alQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	alR = int32(*(*uint8)(unsafe.Add(a, uint32(alQ)+36)))
	if alR != JV {
		goto dC
	}
	tb = *(*int32)(unsafe.Add(a, uint32(d)+1124))
	if tb|base.B2i32(ta != 127) == 0 {
		goto nJ
	}
	if tb|base.B2i32(ta != 126) != 0 {
		goto dC
	}
	if bj == bQ {
		goto nK
	}
	alY = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av + 2
	tk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = tk
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = -1
	m.StepsLeft = b - 1
	alZ = Fn7417(m, c, alY, j, d+824)
	a = m.M
	b = m.StepsLeft
	if alZ == tk {
		ag = tk
		ah = bQ
		goto d
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iq == bR {
		goto nL
	}
	Kb = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	Kc = bR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Kc
	Kd = Kb & 255
	if 0 <= Kb {
		goto nM
	}
	ir = 0
	if iq == Kc {
		fY = ir
		goto am
	}
	Ke = Kd & 127
	Kf = int32(*(*int8)(unsafe.Add(a, uint32(bR)+1)))
	Kg = bR + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Kg
	Kh = Kf & 255
	if 0 <= Kf {
		goto nN
	}
	if iq == Kg {
		fY = ir
		goto am
	}
	Ki = Kh<<7&16256 | Ke
	Kj = int32(*(*int8)(unsafe.Add(a, uint32(bR)+2)))
	Kk = bR + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Kk
	Kl = Kj & 255
	if 0 <= Kj {
		goto nO
	}
	if iq == Kk {
		fY = ir
		goto am
	}
	Km = Kl<<14&2080768 | Ki
	Kn = int32(*(*int8)(unsafe.Add(a, uint32(bR)+3)))
	Ko = bR + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Ko
	Kp = Kn & 255
	if 0 <= Kn {
		goto nP
	}
	if iq == Ko {
		fY = ir
		goto am
	}
	Kq = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR + 5
	if 15 < uint32(Kq) {
		fY = ir
		goto am
	}
	Kr = Kp<<21&266338304 | Kq<<28 | Km
nQ:
	*(*int32)(unsafe.Add(a, uint32(d+1420))) = Kr
	fY = 1
am:
	Ks = fY
nR:
	if Ks == 0 {
		KS = 8431909
		KT = bQ
		goto dD
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(d)+1420))
	Ku = Kt + l8
	if base.B2i32(uint32(Ku) < uint32(Kt))|base.B2i32(1000000 < uint32(Ku)) != 0 {
		KS = 8431892
		KT = l8
		goto dD
	}
	if l8 == 0 {
		goto nS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+1268))
	al0 = *(*int32)(unsafe.Add(a, uint32(d)+1264))
	Kv = 0
	Kw = tb
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = Kx
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = 1
	if fZ == Kx {
		goto nU
	}
	dl = d + 528
	Ky = 1
	if fZ != Ky {
		goto nV
	}
	tn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if tn == 1 {
		ts = Ky
		goto dE
	}
	to = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if to == 0 {
		goto nW
	}
	if 1073741823 < uint32(to) {
		goto nX
	}
	tp = 1
	tq = to << (uint(tp) % 32)
	tr = tn
	l9 = tq | base.B2i32(tq != tp<<(uint(0-base.I32_clz(tq-tp))%32))
dF:
	m.StepsLeft = b - 1
	KC = Fn1064(m, tr, l9)
	a = m.M
	b = m.StepsLeft
	if KC == 0 {
		goto nY
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(dl))) = KC
	KD = 1
nZ:
	f0 = KD
aY:
	tu = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if f0 == 0 {
		goto n0
	}
	al1 = *(*int32)(unsafe.Add(a, uint32(d)+532))
	KF = tu
	KG = al1
n1:
	if fZ != 0 {
		goto n2
	}
n3:
	al2 = *(*int32)(unsafe.Add(a, uint32(d)+536))
	*(*int32)(unsafe.Add(a, uint32(d)+1432)) = al2
	al3 = *(*int32)(unsafe.Add(a, uint32(d)+532))
	*(*int32)(unsafe.Add(a, uint32(d)+1428)) = al3 + fZ
	KH = 1
	KI = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if KI == KH {
		goto n4
	}
	KJ = KI
n5:
	*(*int32)(unsafe.Add(a, uint32(d)+1424)) = KJ
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = 1
	m.StepsLeft = b - 1
	al4 = Fn7416(m, c, d+528)
	a = m.M
	b = m.StepsLeft
	if al4 != 0 {
		goto n6
	}
	KK = 0
	al5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al7 = *(*int32)(unsafe.Add(a, uint32(c)))
	al8 = m.G0
	is = al8 - 16
	m.G0 = is
	*(*int32)(unsafe.Add(a, uint32(is)+4)) = 8511450
	*(*int32)(unsafe.Add(a, uint32(is))) = al5 + al6 - al7
	m.StepsLeft = b - 1
	KL = Fn5132(m, 8452102, is)
	a = m.M
	b = m.StepsLeft
	if KL == KK {
		goto dG
	}
	KM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	*(*int32)(unsafe.Add(a, uint32(KM))) = KL
	if KN == 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	Fn1062(m, KN)
	a = m.M
	b = m.StepsLeft
dG:
	m.G0 = is + 16
	tv = KK
	ma = 0
n7:
	KP = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if KP != 1 {
		goto n8
	}
n9:
	it = *(*int32)(unsafe.Add(a, uint32(d)+1424))
	if it != 1 {
		goto oa
	}
	if tv == 0 {
		goto ob
	}
oc:
	KQ = 1
	KR = Kv + KQ
	al9 = *(*int32)(unsafe.Add(a, uint32(d)+1420))
	if uint32(al9) <= uint32(KR) {
		ag = KQ
		ah = it
		goto d
	}
	Kv = KR
	Kw = ma
	goto nT
od:
	amB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1416)))
	if amB == 0 {
		goto t
	}
	amC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	LA = f2
	LB = amC
	goto gH
an:
	Ly = *(*int32)(unsafe.Add(a, uint32(d)+1264))
	if Ly != 1 {
		goto oe
	}
of:
	if iD == 0 {
		r = d
		s = dk
		goto a
	}
	Lz = JG + 1
	if Lz != s3 {
		JG = Lz
		lY = f2
		goto nF
	}
	goto od
nG:
	alF = *(*int32)(unsafe.Add(a, uint32(c)))
	alG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	alH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = 8511647
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = alG + alH - alF
	s4 = 0
	JI = d + 288
	alI = m.G0
	JJ = 16
	s5 = alI - JJ
	m.G0 = s5
	*(*int32)(unsafe.Add(a, uint32(s5)+12)) = JI
	m.StepsLeft = b - 1
	JK = Fn5133(m, 8452102, JI)
	a = m.M
	b = m.StepsLeft
	m.G0 = s5 + JJ
	if JK == 0 {
		iD = s4
		f2 = lY
		goto an
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	JL = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = JK
	if JL == 0 {
		iD = s4
		f2 = lZ
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, JL)
	a = m.M
	b = m.StepsLeft
	iD = s4
	f2 = lZ
	goto an
d:
	Lx = *(*int32)(unsafe.Add(a, uint32(d)+1120))
	if Lx == 1 {
		iD = ag
		f2 = ah
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, Lx)
	a = m.M
	b = m.StepsLeft
	iD = ag
	f2 = ah
	goto an
nH:
	alK = *(*int32)(unsafe.Add(a, uint32(c)))
	alL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = 8511450
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = av + alL - alK
	s6 = 0
	JN = d + 272
	alM = m.G0
	JO = 16
	s7 = alM - JO
	m.G0 = s7
	*(*int32)(unsafe.Add(a, uint32(s7)+12)) = JN
	m.StepsLeft = b - 1
	JP = Fn5133(m, 8452102, JN)
	a = m.M
	b = m.StepsLeft
	m.G0 = s7 + JO
	if JP == 0 {
		ag = s6
		ah = lY
		goto d
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	JQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = JP
	if JQ == 0 {
		ag = s6
		ah = l3
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, JQ)
	a = m.M
	b = m.StepsLeft
	ag = s6
	ah = l3
	goto d
nI:
	alN = *(*int32)(unsafe.Add(a, uint32(c)))
	alO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 8523087
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = av + alO - alN
	s8 = 0
	JR = d + 96
	alP = m.G0
	JS = 16
	s9 = alP - JS
	m.G0 = s9
	*(*int32)(unsafe.Add(a, uint32(s9)+12)) = JR
	m.StepsLeft = b - 1
	JT = Fn5133(m, 8452102, JR)
	a = m.M
	b = m.StepsLeft
	m.G0 = s9 + JS
	if JT == 0 {
		ag = s8
		ah = lY
		goto d
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	JU = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = JT
	if JU == 0 {
		ag = s8
		ah = l4
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, JU)
	a = m.M
	b = m.StepsLeft
	ag = s8
	ah = l4
	goto d
og:
	K6 = me
	K7 = mf
oh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = tx
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = 1
	if f1 == tx {
		goto oi
	}
	dm = d + 528
	K8 = 1
	if f1 != K8 {
		goto oj
	}
	tA = *(*int32)(unsafe.Add(a, uint32(dm)))
	if tA == 1 {
		tF = K8
		goto dH
	}
	tB = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if tB == 0 {
		goto ok
	}
	if 1073741823 < uint32(tB) {
		goto ol
	}
	tC = 1
	tD = tB << (uint(tC) % 32)
	tE = tA
	mg = tD | base.B2i32(tD != tC<<(uint(0-base.I32_clz(tD-tC))%32))
dI:
	m.StepsLeft = b - 1
	Lc = Fn1064(m, tE, mg)
	a = m.M
	b = m.StepsLeft
	if Lc == 0 {
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = mg
	*(*int32)(unsafe.Add(a, uint32(dm))) = Lc
	Ld = 1
on:
	iy = Ld
aZ:
	mh = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if iy == 0 {
		goto oo
	}
	amo = *(*int32)(unsafe.Add(a, uint32(d)+532))
	Lf = amo
	Lg = mh
op:
	if f1 != 0 {
		goto oq
	}
or:
	amp = *(*int32)(unsafe.Add(a, uint32(d)+536))
	*(*int32)(unsafe.Add(a, uint32(d)+1432)) = amp
	amq = *(*int32)(unsafe.Add(a, uint32(d)+532))
	*(*int32)(unsafe.Add(a, uint32(d)+1428)) = amq + f1
	Lh = 1
	Li = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if Li == Lh {
		goto os
	}
	Lj = Li
ot:
	*(*int32)(unsafe.Add(a, uint32(d)+1424)) = Lj
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = 1
	m.StepsLeft = b - 1
	amr = Fn7416(m, c, d+528)
	a = m.M
	b = m.StepsLeft
	iz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if amr != 0 {
		goto ou
	}
	Lk = 0
	ams = *(*int32)(unsafe.Add(a, uint32(c)+12))
	amt = *(*int32)(unsafe.Add(a, uint32(c)))
	amu = m.G0
	iA = amu - 16
	m.G0 = iA
	*(*int32)(unsafe.Add(a, uint32(iA)+4)) = 8511450
	*(*int32)(unsafe.Add(a, uint32(iA))) = ams + iz - amt
	m.StepsLeft = b - 1
	Ll = Fn5132(m, 8452102, iA)
	a = m.M
	b = m.StepsLeft
	if Ll == Lk {
		goto dJ
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)))
	*(*int32)(unsafe.Add(a, uint32(Lm))) = Ll
	if Ln == 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ln)
	a = m.M
	b = m.StepsLeft
dJ:
	m.G0 = iA + 16
	dn = 0
	iC = Lk
bN:
	Lt = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if Lt != 1 {
		goto ov
	}
ow:
	Lu = *(*int32)(unsafe.Add(a, uint32(d)+1424))
	if Lu != 1 {
		goto ox
	}
	if iC == 0 {
		goto oy
	}
oz:
	Lv = 1
	Lw = K7 - Lv
	if Lw == 0 {
		ag = Lv
		ah = dn
		goto d
	}
	K6 = dn
	K7 = Lw
	goto oh
dK:
	K1 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	K2 = mf + K1
	if base.B2i32(uint32(K2) < uint32(K1))|base.B2i32(1000000 < uint32(K2)) == 0 {
		goto oA
	}
	aml = *(*int32)(unsafe.Add(a, uint32(c)+12))
	amm = *(*int32)(unsafe.Add(a, uint32(c)))
	amn = m.G0
	ix = amn - 16
	m.G0 = ix
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = 8431892
	*(*int32)(unsafe.Add(a, uint32(ix))) = aml + K0 - amm
	m.StepsLeft = b - 1
	K3 = Fn5132(m, 8452102, ix)
	a = m.M
	b = m.StepsLeft
	if K3 == 0 {
		goto dL
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	*(*int32)(unsafe.Add(a, uint32(K4))) = K3
	if K5 == 0 {
		goto dL
	}
	m.StepsLeft = b - 1
	Fn1062(m, K5)
	a = m.M
	b = m.StepsLeft
dL:
	m.G0 = ix + 16
	ag = 0
	ah = me
	goto d
a0:
	me = iw
	K0 = md
	mf = int32(int64(iw<<(uint(mb)%32)) | int64(mc))
	goto dK
dC:
	ame = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if 1000000 <= uint32(ame) {
		goto oB
	}
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = tw
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = -1
	m.StepsLeft = b - 1
	ami = Fn7417(m, c, ta, j, d+824)
	a = m.M
	b = m.StepsLeft
	if ami == tw {
		ag = tw
		ah = bQ
		goto d
	}
	azs = *(*int64)(unsafe.Add(a, uint32(d)+872))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = azs
	azt = *(*int64)(unsafe.Add(a, uint32(d)+864))
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = azt
	azu = *(*int64)(unsafe.Add(a, uint32(d)+856))
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = azu
	azv = *(*int64)(unsafe.Add(a, uint32(d)+848))
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = azv
	azw = *(*int64)(unsafe.Add(a, uint32(d)+840))
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = azw
	azx = *(*int64)(unsafe.Add(a, uint32(d)+832))
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = azx
	azy = *(*int64)(unsafe.Add(a, uint32(d)+824))
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = azy
	m.StepsLeft = b - 1
	amj = Fn7418(m, c, d+1264, d+1120, d+216, j, aj)
	a = m.M
	b = m.StepsLeft
	ag = amj
	ah = bQ
	goto d
nJ:
	if bj == bQ {
		fW = bj
		fX = bQ
		goto ao
	}
	JW = int32(*(*int8)(unsafe.Add(a, uint32(av)+1)))
	tc = av + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = tc
	td = JW & 255
	JX = 0
	if JX <= JW {
		goto oC
	}
	if bj == tc {
		fW = bj
		fX = td
		goto ao
	}
	JY = td & 127
	JZ = int32(*(*int8)(unsafe.Add(a, uint32(av)+2)))
	te = av + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = te
	tf = JZ & 255
	if 0 <= JZ {
		goto oD
	}
	if bj == te {
		fW = bj
		fX = tf
		goto ao
	}
	J0 = tf<<7&16256 | JY
	J1 = int32(*(*int8)(unsafe.Add(a, uint32(av)+3)))
	tg = av + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = tg
	th = J1 & 255
	if 0 <= J1 {
		goto oE
	}
	if bj == tg {
		fW = bj
		fX = th
		goto ao
	}
	J2 = th<<14&2080768 | J0
	J3 = int32(*(*int8)(unsafe.Add(a, uint32(av)+4)))
	ti = av + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ti
	in = J3 & 255
	if 0 <= J3 {
		goto oF
	}
	if bj == ti {
		fW = bj
		fX = in
		goto ao
	}
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	tj = av + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = tj
	if uint32(J4) <= 15 {
		goto oG
	}
	fW = tj
	fX = in
ao:
	alS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	alT = *(*int32)(unsafe.Add(a, uint32(c)))
	alU = m.G0
	io = alU - 16
	m.G0 = io
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = 8431909
	*(*int32)(unsafe.Add(a, uint32(io))) = alS + fW - alT
	m.StepsLeft = b - 1
	J5 = Fn5132(m, 8452102, io)
	a = m.M
	b = m.StepsLeft
	if J5 == 0 {
		goto dM
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)))
	*(*int32)(unsafe.Add(a, uint32(J6))) = J5
	if J7 == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	Fn1062(m, J7)
	a = m.M
	b = m.StepsLeft
dM:
	m.G0 = io + 16
	ag = 0
	ah = fX
	goto d
oG:
	me = in
	K0 = tj
	mf = in<<21&266338304 | J4<<28 | J2
	goto dK
oC:
	mb = 0
	iw = td
	mc = JX
	md = tc
	goto a0
oD:
	mb = 7
	iw = tf
	mc = JY
	md = te
	goto a0
oE:
	mb = 14
	iw = th
	mc = J0
	md = tg
	goto a0
oF:
	mb = 21
	iw = in
	mc = J2
	md = ti
	goto a0
nK:
	alV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	alW = *(*int32)(unsafe.Add(a, uint32(c)))
	alX = m.G0
	ip = alX - 16
	m.G0 = ip
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = 8523087
	*(*int32)(unsafe.Add(a, uint32(ip))) = alV + bj - alW
	m.StepsLeft = b - 1
	J8 = Fn5132(m, 8452102, ip)
	a = m.M
	b = m.StepsLeft
	if J8 == 0 {
		goto dN
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)))
	*(*int32)(unsafe.Add(a, uint32(J9))) = J8
	if Ka == 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ka)
	a = m.M
	b = m.StepsLeft
dN:
	m.G0 = ip + 16
	ag = 0
	ah = bQ
	goto d
dD:
	ama = *(*int32)(unsafe.Add(a, uint32(c)+12))
	amb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	amc = *(*int32)(unsafe.Add(a, uint32(c)))
	amd = m.G0
	iu = amd - 16
	m.G0 = iu
	*(*int32)(unsafe.Add(a, uint32(iu)+4)) = KS
	*(*int32)(unsafe.Add(a, uint32(iu))) = ama + amb - amc
	m.StepsLeft = b - 1
	KU = Fn5132(m, 8452102, iu)
	a = m.M
	b = m.StepsLeft
	if KU == 0 {
		goto dO
	}
	KV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	*(*int32)(unsafe.Add(a, uint32(KV))) = KU
	if KW == 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	Fn1062(m, KW)
	a = m.M
	b = m.StepsLeft
dO:
	m.G0 = iu + 16
	ag = 0
	ah = KT
	goto d
nL:
	Ks = 0
	goto nR
a1:
	Kr = int32(int64(l6<<(uint(l5)%32)) | int64(l7))
	goto nQ
nM:
	l5 = 0
	l6 = Kd
	l7 = 0
	goto a1
nN:
	l5 = 7
	l6 = Kh
	l7 = Ke
	goto a1
nO:
	l5 = 14
	l6 = Kl
	l7 = Ki
	goto a1
nP:
	l5 = 21
	l6 = Kp
	l7 = Km
	goto a1
nS:
	ag = 1
	ah = l8
	goto d
ob:
	ag = ma
	ah = it
	goto d
n6:
	azl = *(*int64)(unsafe.Add(a, uint32(d)+872))
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = azl
	azm = *(*int64)(unsafe.Add(a, uint32(d)+864))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = azm
	azn = *(*int64)(unsafe.Add(a, uint32(d)+856))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = azn
	azo = *(*int64)(unsafe.Add(a, uint32(d)+848))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = azo
	azp = *(*int64)(unsafe.Add(a, uint32(d)+840))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = azp
	azq = *(*int64)(unsafe.Add(a, uint32(d)+832))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = azq
	azr = *(*int64)(unsafe.Add(a, uint32(d)+824))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = azr
	m.StepsLeft = b - 1
	KO = Fn7418(m, c, d+1424, d+528, d+160, j, aj)
	a = m.M
	b = m.StepsLeft
	tv = KO
	ma = KO & Kw
	goto n7
n0:
	if tu != 1 {
		goto oH
	}
oI:
	ag = 0
	ah = f0
	goto d
nU:
	KF = 1
	KG = 0
	goto n1
dE:
	m.StepsLeft = b - 1
	tt = Fn1061(m, ts)
	a = m.M
	b = m.StepsLeft
	if tt == 0 {
		goto oJ
	}
	KE = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if KE != 0 {
		goto oK
	}
oL:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = ts
	*(*int32)(unsafe.Add(a, uint32(dl))) = tt
	f0 = 1
	goto aY
nV:
	Kz = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	tl = Kz + fZ
	if base.B2i32(uint32(tl) < uint32(Kz))|base.B2i32(1073741823 < uint32(tl)) != 0 {
		KD = 0
		goto nZ
	}
	tm = 1
	KA = tm << (uint(0-base.I32_clz(tl-tm)) % 32)
	KB = *(*int32)(unsafe.Add(a, uint32(dl)))
	if KB != tm {
		tr = KB
		l9 = KA
		goto dF
	}
	ts = KA
	goto dE
nW:
	tr = tn
	l9 = 1
	goto dF
nX:
	f0 = 0
	goto aY
nY:
	f0 = 0
	goto aY
oJ:
	f0 = 0
	goto aY
oK:
	base.MemoryCopy(m, tt, int32(1), KE)
	goto oL
n2:
	base.MemoryCopy(m, KF+KG, al0, fZ)
	goto n3
n4:
	KJ = KH
	goto n5
oH:
	m.StepsLeft = b - 1
	Fn1062(m, tu)
	a = m.M
	b = m.StepsLeft
	goto oI
n8:
	m.StepsLeft = b - 1
	Fn1062(m, KP)
	a = m.M
	b = m.StepsLeft
	goto n9
oa:
	m.StepsLeft = b - 1
	Fn1062(m, it)
	a = m.M
	b = m.StepsLeft
	if tv != 0 {
		goto oc
	}
	ag = ma
	ah = it
	goto d
oB:
	amf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	amg = *(*int32)(unsafe.Add(a, uint32(c)))
	amh = m.G0
	iv = amh - 16
	m.G0 = iv
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = 8431892
	*(*int32)(unsafe.Add(a, uint32(iv))) = amf + bQ - amg
	m.StepsLeft = b - 1
	KX = Fn5132(m, 8452102, iv)
	a = m.M
	b = m.StepsLeft
	if KX == 0 {
		goto dP
	}
	KY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)))
	*(*int32)(unsafe.Add(a, uint32(KY))) = KX
	if KZ == 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	Fn1062(m, KZ)
	a = m.M
	b = m.StepsLeft
dP:
	m.G0 = iv + 16
	ag = 0
	ah = bQ
	goto d
oA:
	if mf != 0 {
		f1 = *(*int32)(unsafe.Add(a, uint32(d)+1268))
		amk = *(*int32)(unsafe.Add(a, uint32(d)+1264))
		goto og
	}
	ag = 1
	ah = me
	goto d
oy:
	ag = dn
	ah = dn
	goto d
ou:
	amv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iz == amv {
		goto oM
	}
	amz = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iz + 1
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = mi
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = -1
	m.StepsLeft = b - 1
	amA = Fn7417(m, c, amz, j, d+824)
	a = m.M
	b = m.StepsLeft
	if amA == mi {
		dn = mi
		iC = mi
		goto bN
	}
	azz = *(*int64)(unsafe.Add(a, uint32(d)+872))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = azz
	azA = *(*int64)(unsafe.Add(a, uint32(d)+864))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = azA
	azB = *(*int64)(unsafe.Add(a, uint32(d)+856))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = azB
	azC = *(*int64)(unsafe.Add(a, uint32(d)+848))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = azC
	azD = *(*int64)(unsafe.Add(a, uint32(d)+840))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = azD
	azE = *(*int64)(unsafe.Add(a, uint32(d)+832))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = azE
	azF = *(*int64)(unsafe.Add(a, uint32(d)+824))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = azF
	m.StepsLeft = b - 1
	Ls = Fn7418(m, c, d+1424, d+528, d+104, j, aj)
	a = m.M
	b = m.StepsLeft
	dn = Ls & K6
	iC = Ls
	goto bN
oo:
	if mh != 1 {
		goto oN
	}
oO:
	ag = 0
	ah = mh
	goto d
oi:
	Lf = tx
	Lg = 1
	goto op
dH:
	m.StepsLeft = b - 1
	tG = Fn1061(m, tF)
	a = m.M
	b = m.StepsLeft
	if tG == 0 {
		goto oP
	}
	Le = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if Le != 0 {
		goto oQ
	}
oR:
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = tF
	*(*int32)(unsafe.Add(a, uint32(dm))) = tG
	iy = 1
	goto aZ
oj:
	K9 = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	ty = K9 + f1
	if base.B2i32(uint32(ty) < uint32(K9))|base.B2i32(1073741823 < uint32(ty)) != 0 {
		Ld = 0
		goto on
	}
	tz = 1
	La = tz << (uint(0-base.I32_clz(ty-tz)) % 32)
	Lb = *(*int32)(unsafe.Add(a, uint32(dm)))
	if Lb != tz {
		tE = Lb
		mg = La
		goto dI
	}
	tF = La
	goto dH
ok:
	tE = tA
	mg = 1
	goto dI
ol:
	iy = 0
	goto aZ
om:
	iy = 0
	goto aZ
oP:
	iy = 0
	goto aZ
oQ:
	base.MemoryCopy(m, tG, int32(1), Le)
	goto oR
oq:
	base.MemoryCopy(m, Lf+Lg, amk, f1)
	goto or
os:
	Lj = Lh
	goto ot
oN:
	m.StepsLeft = b - 1
	Fn1062(m, mh)
	a = m.M
	b = m.StepsLeft
	goto oO
oM:
	Lo = 0
	amw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	amx = *(*int32)(unsafe.Add(a, uint32(c)))
	amy = m.G0
	iB = amy - 16
	m.G0 = iB
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = 8523087
	*(*int32)(unsafe.Add(a, uint32(iB))) = amw + iz - amx
	m.StepsLeft = b - 1
	Lp = Fn5132(m, 8452102, iB)
	a = m.M
	b = m.StepsLeft
	if Lp == Lo {
		goto dQ
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	*(*int32)(unsafe.Add(a, uint32(Lq))) = Lp
	if Lr == 0 {
		goto dQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, Lr)
	a = m.M
	b = m.StepsLeft
dQ:
	m.G0 = iB + 16
	dn = 0
	iC = Lo
	goto bN
ov:
	m.StepsLeft = b - 1
	Fn1062(m, Lt)
	a = m.M
	b = m.StepsLeft
	goto ow
ox:
	m.StepsLeft = b - 1
	Fn1062(m, Lu)
	a = m.M
	b = m.StepsLeft
	if iC != 0 {
		goto oz
	}
	ag = dn
	ah = dn
	goto d
oe:
	m.StepsLeft = b - 1
	Fn1062(m, Ly)
	a = m.M
	b = m.StepsLeft
	goto of
gI:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 8408791
	LC = d + 80
	amG = m.G0
	f3 = amG - 16
	m.G0 = f3
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = LC
	m.StepsLeft = b - 1
	tH = Fn5133(m, 8471808, LC)
	a = m.M
	b = m.StepsLeft
	if tH != 0 {
		goto oS
	}
oT:
	m.G0 = f3 + 16
	r = d
	s = dk
	goto a
oS:
	amH = *(*int32)(unsafe.Add(a, uint32(c)))
	amI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	amJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = tH
	*(*int32)(unsafe.Add(a, uint32(f3))) = amI + amJ - amH
	m.StepsLeft = b - 1
	LD = Fn5132(m, 8452102, f3)
	a = m.M
	b = m.StepsLeft
	if LD == 0 {
		goto dR
	}
	LE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	LF = *(*int32)(unsafe.Add(a, uint32(LE)))
	*(*int32)(unsafe.Add(a, uint32(LE))) = LD
	if LF == 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	Fn1062(m, LF)
	a = m.M
	b = m.StepsLeft
dR:
	m.StepsLeft = b - 1
	Fn1062(m, tH)
	a = m.M
	b = m.StepsLeft
	goto oT
gJ:
	ml = mj - mk
	amK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(amK-mk) < uint32(ml) {
		goto oU
	}
	LH = mk
oV:
	amN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	LI = 2
	mm = amN + LH<<(uint(LI)%32)
	LJ = mm + ml<<(uint(LI)%32)
	LK = mm + 4
	if uint32(LK) < uint32(LJ) {
		goto oW
	}
	LL = LK
oX:
	LM = (LL+(mm^-1))&-4 + 4
	if LM != 0 {
		goto oY
	}
oZ:
	amO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	LN = amO + ml
	goto gK
oU:
	LG = 3
	m.StepsLeft = b - 1
	amL = Fn11080(m, j+12, ml, 4, 2, LG, LG, 268435455)
	a = m.M
	b = m.StepsLeft
	if amL == 0 {
		r = d
		s = dk
		goto a
	}
	amM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	LH = amM
	goto oV
oW:
	LL = LJ
	goto oX
oY:
	base.MemoryFill(m, mm, int32(0), LM)
	goto oZ
bB:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = cq
	*(*uint8)(unsafe.Add(a, uint32(d)+824)) = uint8(cq)
	m.StepsLeft = b - 1
	anQ = Fn7056(m, c, 3, j, d+824, 8471142)
	a = m.M
	b = m.StepsLeft
	if anQ == cq {
		r = d
		s = cq
		goto a
	}
	anR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+832)))
	if anR == 0 {
		NS = t0
		goto cb
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cr == bT {
		f7 = cr
		goto ap
	}
	MG = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	t1 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t1
	MH = MG & 255
	MI = 0
	if MI <= MG {
		goto o0
	}
	if cr == t1 {
		f7 = cr
		goto ap
	}
	MJ = MH & 127
	MK = int32(*(*int8)(unsafe.Add(a, uint32(bT)+1)))
	t2 = bT + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t2
	ML = MK & 255
	if 0 <= MK {
		goto o1
	}
	if cr == t2 {
		f7 = cr
		goto ap
	}
	MM = ML<<7&16256 | MJ
	MN = int32(*(*int8)(unsafe.Add(a, uint32(bT)+2)))
	t3 = bT + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t3
	MO = MN & 255
	if 0 <= MN {
		goto o2
	}
	if cr == t3 {
		f7 = cr
		goto ap
	}
	t4 = MO<<14&2080768 | MM
	MP = int32(*(*int8)(unsafe.Add(a, uint32(bT)+3)))
	t5 = bT + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t5
	MQ = MP & 255
	if 0 <= MP {
		goto o3
	}
	if cr == t5 {
		f7 = cr
		goto ap
	}
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	t6 = bT + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t6
	if uint32(MR) <= 15 {
		goto o4
	}
	f7 = t6
ap:
	anS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	anT = *(*int32)(unsafe.Add(a, uint32(c)))
	anU = m.G0
	iM = anU - 16
	m.G0 = iM
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = 8440551
	*(*int32)(unsafe.Add(a, uint32(iM))) = anS + f7 - anT
	m.StepsLeft = b - 1
	MS = Fn5132(m, 8452102, iM)
	a = m.M
	b = m.StepsLeft
	if MS == 0 {
		goto dS
	}
	MT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MU = *(*int32)(unsafe.Add(a, uint32(MT)))
	*(*int32)(unsafe.Add(a, uint32(MT))) = MS
	if MU == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	Fn1062(m, MU)
	a = m.M
	b = m.StepsLeft
dS:
	m.G0 = iM + 16
	r = d
	s = cq
	goto a
o5:
	t0 = iL
	goto bB
gC:
	mn = LR
	goto gD
aM:
	MF = et + 28
	if MF != LP+LO*28 {
		et = MF
		eu = iL
		cp = mx
		goto gB
	}
	goto o5
o6:
	anO = m.G0
	mw = anO - 16
	m.G0 = mw
	*(*int32)(unsafe.Add(a, uint32(mw)+4)) = Mn
	*(*int32)(unsafe.Add(a, uint32(mw))) = eu
	m.StepsLeft = b - 1
	anP = Fn10873(m, 8584077, mw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = anP
	base.Wasm_trap_unreachable()
	for {
	}
o7:
	anM = m.G0
	mv = anM - 16
	m.G0 = mv
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = Mm
	*(*int32)(unsafe.Add(a, uint32(mv))) = cp
	m.StepsLeft = b - 1
	anN = Fn10873(m, 8584077, mv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = anN
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
o8:
	anK = m.G0
	mu = anK - 16
	m.G0 = mu
	*(*int32)(unsafe.Add(a, uint32(mu)+4)) = Md
	*(*int32)(unsafe.Add(a, uint32(mu))) = tQ
	m.StepsLeft = b - 1
	anL = Fn10873(m, 8584077, mu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = anL
	base.Wasm_trap_unreachable()
	for {
	}
o9:
	anI = m.G0
	mt = anI - 16
	m.G0 = mt
	*(*int32)(unsafe.Add(a, uint32(mt)+4)) = L5
	*(*int32)(unsafe.Add(a, uint32(mt))) = cp
	m.StepsLeft = b - 1
	anJ = Fn10873(m, 8584077, mt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = anJ
	base.Wasm_trap_unreachable()
	for {
	}
pa:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8585018
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	amV = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+51)))
	if amV != 1 {
		goto dU
	}
	amW = *(*int32)(unsafe.Add(a, uint32(dO)+52))
	tJ = *(*int32)(unsafe.Add(a, uint32(amW)+4))
	if tJ == 0 {
		goto pb
	}
	m.StepsLeft = b - 1
	amX = Fn1018(m, tJ)
	a = m.M
	b = m.StepsLeft
	LT = tJ
	LU = amX
pc:
	if LU != mo {
		goto dU
	}
	tK = 0
	if mo == tK {
		tO = tK
		goto dV
	}
	tL = mn
	tM = LT
	LV = mo
pd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(tL))))
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(tM))))
	if LW == LX {
		goto pe
	}
	tO = LW - LX
dV:
	if tO == 0 {
		mp = 1
		tP = 3
		iE = 0
		goto ci
	}
dU:
	LZ = 1
	L0 = 0
	amY = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+48)))
	if amY == LZ {
		goto pa
	}
	mp = L0
	tP = L0
	iE = LZ
	goto ci
pb:
	LT = 1
	LU = 0
	goto pc
pe:
	tN = 1
	LY = LV - tN
	if LY != 0 {
		tL = tL + tN
		tM = tM + tN
		LV = LY
		goto pd
	}
	tO = tK
	goto dV
pf:
	anE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	anF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	anG = *(*int32)(unsafe.Add(a, uint32(c)))
	anH = m.G0
	iK = anH - 16
	m.G0 = iK
	*(*int32)(unsafe.Add(a, uint32(iK)+4)) = 8490646
	*(*int32)(unsafe.Add(a, uint32(iK))) = anE + anF - anG
	m.StepsLeft = b - 1
	MC = Fn5132(m, 8452102, iK)
	a = m.M
	b = m.StepsLeft
	if MC == 0 {
		goto dW
	}
	MD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ME = *(*int32)(unsafe.Add(a, uint32(MD)))
	*(*int32)(unsafe.Add(a, uint32(MD))) = MC
	if ME == 0 {
		goto dW
	}
	m.StepsLeft = b - 1
	Fn1062(m, ME)
	a = m.M
	b = m.StepsLeft
dW:
	m.G0 = iK + 16
	r = d
	s = 0
	goto a
gF:
	Mn = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if uint32(Mn) <= uint32(eu) {
		goto o6
	}
	Mo = eu + 1
	if iE == 0 {
		goto pg
	}
ph:
	iL = Mo
	mx = cp
	goto aM
gE:
	L5 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(L5) <= uint32(cp) {
		goto o9
	}
	if iE != 0 {
		goto bO
	}
	if mp != 0 {
		goto pf
	}
	am0 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = 0
	am1 = *(*int32)(unsafe.Add(a, uint32(et)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+1264)) = am1
	L8 = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if L8 != 0 {
		goto pi
	}
	L9 = 1
pj:
	*(*int32)(unsafe.Add(a, uint32(d)+1268)) = L9
	azK = *(*int64)(unsafe.Add(a, uint32(d)+1264))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = azK
	Ma = 0
	m.StepsLeft = b - 1
	am2 = Fn7074(m, d+40, tP, Ma, d+824, d+528)
	a = m.M
	b = m.StepsLeft
	if am2 == Ma {
		goto bO
	}
	Mb = cp << 2
	am3 = *(*int32)(unsafe.Add(a, uint32(am0+Mb)))
	tQ = am3 & 16777215
	Mc = *(*int32)(unsafe.Add(a, uint32(j)+32))
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+24))
	if uint32(Md) <= uint32(tQ) {
		goto o8
	}
	Me = *(*int32)(unsafe.Add(a, uint32(d)+824))
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)))
	tR = Mf + 16
	am4 = *(*int32)(unsafe.Add(a, uint32(Mc)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(am4+tQ<<2)))
	if tR == iF {
		goto bP
	}
	mq = *(*int32)(unsafe.Add(a, uint32(Mf)+20))
	if mq != 0 {
		goto pk
	}
pl:
	tT = tR
pm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tT == iF {
		goto bP
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(tT)+8))
	if Mg != 0 {
		tT = Mg
		goto pm
	}
dX:
	am9 = *(*int32)(unsafe.Add(a, uint32(Me)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am9
	Mi = d + 32
	ana = m.G0
	f4 = ana - 16
	m.G0 = f4
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = Mi
	m.StepsLeft = b - 1
	tU = Fn5133(m, 8451862, Mi)
	a = m.M
	b = m.StepsLeft
	if tU != 0 {
		goto pn
	}
po:
	m.G0 = f4 + 16
	r = d
	s = 0
	goto a
bO:
	iL = eu
	mx = cp + 1
	goto aM
pi:
	L9 = L8
	goto pj
bP:
	Mm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(Mm) <= uint32(cp) {
		goto o7
	}
	ane = *(*int32)(unsafe.Add(a, uint32(j)+12))
	anf = *(*int32)(unsafe.Add(a, uint32(d)+528))
	*(*int32)(unsafe.Add(a, uint32(ane+Mb))) = anf
	goto bO
pp:
	am5 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if am5 != tR {
		goto dT
	}
	am6 = *(*int32)(unsafe.Add(a, uint32(tS)))
	if am6 != iF {
		goto dT
	}
	Mh = int32(*(*uint16)(unsafe.Add(a, uint32(iF)+12)))
	am7 = *(*int32)(unsafe.Add(a, uint32(mq)+8))
	if uint32(am7) <= uint32(Mh) {
		goto dX
	}
	am8 = *(*int32)(unsafe.Add(a, uint32(mq+Mh<<2)+12))
	if am8 == tS {
		goto bP
	}
	goto dX
pk:
	tS = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	if tS != 0 {
		goto pp
	}
	goto pl
pn:
	anb = *(*int32)(unsafe.Add(a, uint32(c)))
	anc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	and = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = tU
	*(*int32)(unsafe.Add(a, uint32(f4))) = anc + and - anb
	m.StepsLeft = b - 1
	Mj = Fn5132(m, 8452102, f4)
	a = m.M
	b = m.StepsLeft
	if Mj == 0 {
		goto dY
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)))
	*(*int32)(unsafe.Add(a, uint32(Mk))) = Mj
	if Ml == 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ml)
	a = m.M
	b = m.StepsLeft
dY:
	m.StepsLeft = b - 1
	Fn1062(m, tU)
	a = m.M
	b = m.StepsLeft
	goto po
bQ:
	tY = 0
	anv = m.G0
	f6 = anv - 16
	m.G0 = f6
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = tY
	m.StepsLeft = b - 1
	tZ = Fn5133(m, 8490646, tY)
	a = m.M
	b = m.StepsLeft
	if tZ != 0 {
		goto pq
	}
pr:
	m.G0 = f6 + 16
	r = d
	s = tY
	goto a
ps:
	if 238 <= uint64(pM&510) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = pM
	aft = 222
	*(*int64)(unsafe.Add(a, uint32(d)+824)) = aft
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aft
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = pM
	iH = d + 48
	bS = 1
	jJ = *(*int64)(unsafe.Add(a, uint32(d+56)))
	g9 = *(*int64)(unsafe.Add(a, uint32(iH)))
	if jJ == g9 {
		aG = bS
		goto j
	}
	afu = 1
	afv = 0
	if base.B2i32(base.B2i32(jJ&afu == afv) == 0)&base.B2i32(g9&afu == afv) != 0 {
		goto p
	}
	afw = jJ & 510
	if afw != 200 {
		goto pt
	}
	pN = g9 & 510
	iI = base.I32_wrap_i64(int64(uint64(jJ) >> 9))
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+15)))
	switch Ms - 2 {
	case 0:
		goto pu
	case 1:
		goto pv
	default:
	}
	if base.B2i32(Ms == 1)&base.B2i32(pN == 224) != 0 {
		aG = bS
		goto j
	}
	if pN != 200 {
		goto p
	}
dZ:
	f5 = base.I32_wrap_i64(int64(uint64(g9) >> 9))
	if iI == f5 {
		aG = bS
		goto j
	}
	mr = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	if mr != 0 {
		goto pw
	}
px:
	ms = iI
py:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mt = base.B2i32(f5 == ms)
	if f5 == ms {
		aG = Mt
		goto j
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(ms)+8))
	if Mu != 0 {
		ms = Mu
		goto py
	}
	aG = Mt
j:
	tX = aG
d0:
	if tX != 0 {
		iL = Mo
		mx = cp
		goto aM
	}
	goto bQ
pg:
	if mp == 0 {
		goto pz
	}
	ank = *(*int32)(unsafe.Add(a, uint32(j)+140))
	tV = ank + eu*72
	anl = *(*int32)(unsafe.Add(a, uint32(tV)))
	if anl != 1 {
		goto pA
	}
pB:
	pM = *(*int64)(unsafe.Add(a, uint32(tV)+48))
	if pM != 222 {
		goto ps
	}
	goto ph
pz:
	ang = *(*int32)(unsafe.Add(a, uint32(c)+12))
	anh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ani = *(*int32)(unsafe.Add(a, uint32(c)))
	anj = m.G0
	iG = anj - 16
	m.G0 = iG
	*(*int32)(unsafe.Add(a, uint32(iG)+4)) = 8524692
	*(*int32)(unsafe.Add(a, uint32(iG))) = ang + anh - ani
	m.StepsLeft = b - 1
	Mp = Fn5132(m, 8452102, iG)
	a = m.M
	b = m.StepsLeft
	if Mp == 0 {
		goto d1
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)))
	*(*int32)(unsafe.Add(a, uint32(Mq))) = Mp
	if Mr == 0 {
		goto d1
	}
	m.StepsLeft = b - 1
	Fn1062(m, Mr)
	a = m.M
	b = m.StepsLeft
d1:
	m.G0 = iG + 16
	r = d
	s = 0
	goto a
pA:
	anm = int32(*(*uint8)(unsafe.Add(a, uint32(tV)+60)))
	if anm&1 != 0 {
		goto bQ
	}
	goto pB
d2:
	tX = base.B2i32(uint64(z9-218) < 4)
	goto d0
d3:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aG = 0
	goto j
pC:
	m.StepsLeft = b - 1
	anu = Fn4354(m, iH)
	a = m.M
	b = m.StepsLeft
	if anu == 2 {
		aG = bS
		goto j
	}
	goto p
pD:
	m.StepsLeft = b - 1
	ant = Fn4354(m, iH)
	a = m.M
	b = m.StepsLeft
	if ant != 3 {
		goto p
	}
	aG = bS
	goto j
pE:
	m.StepsLeft = b - 1
	ans = Fn4354(m, iH)
	a = m.M
	b = m.StepsLeft
	if ans != 1 {
		goto p
	}
	aG = bS
	goto j
pF:
	m.StepsLeft = b - 1
	anr = Fn4354(m, iH)
	a = m.M
	b = m.StepsLeft
	if anr != 0 {
		goto p
	}
	aG = bS
	goto j
pt:
	afx = 510
	z9 = g9 & afx
	if base.B2i32((jJ^g9)&afx == 0)&base.B2i32(z9 != 200) != 0 {
		aG = bS
		goto j
	}
	afy = int64(uint64(afw-212) >> 1)
	if 10 < uint64(afy) {
		goto p
	}
	switch base.I32_wrap_i64(afy) - 2 {
	case 0:
		goto d2
	case 1:
		goto pG
	case 2, 3, 4:
		goto p
	case 5:
		goto pD
	case 6:
		goto pE
	case 7:
		goto pF
	case 8:
		goto pC
	default:
	}
	goto d2
pG:
	if z9 != 220 {
		goto p
	}
	aG = bS
	goto j
pv:
	afA = pN - 200
	if 20 < uint64(afA) {
		goto p
	}
	switch base.I32_wrap_i64(afA) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto p
	case 11, 17, 19:
		aG = bS
		goto j
	default:
		goto dZ
	}
pu:
	afz = pN - 200
	if 20 < uint64(afz) {
		goto p
	}
	switch base.I32_wrap_i64(afz) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto p
	case 13, 17, 19:
		aG = bS
		goto j
	default:
		goto dZ
	}
pH:
	ann = *(*int32)(unsafe.Add(a, uint32(mr)))
	if ann != iI {
		goto d3
	}
	ano = *(*int32)(unsafe.Add(a, uint32(tW)))
	if ano != f5 {
		goto d3
	}
	Mv = int32(*(*uint16)(unsafe.Add(a, uint32(f5)+12)))
	anp = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	if uint32(anp) <= uint32(Mv) {
		aG = 0
		goto j
	}
	anq = *(*int32)(unsafe.Add(a, uint32(mr+Mv<<2)+12))
	tX = base.B2i32(anq == tW)
	goto d0
pw:
	tW = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	if tW != 0 {
		goto pH
	}
	goto px
pq:
	anw = *(*int32)(unsafe.Add(a, uint32(c)))
	anx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	anz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = tZ
	*(*int32)(unsafe.Add(a, uint32(f6))) = anx + anz - anw
	m.StepsLeft = b - 1
	Mw = Fn5132(m, 8452102, f6)
	a = m.M
	b = m.StepsLeft
	if Mw == 0 {
		goto d4
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	*(*int32)(unsafe.Add(a, uint32(Mx))) = Mw
	if My == 0 {
		goto d4
	}
	m.StepsLeft = b - 1
	Fn1062(m, My)
	a = m.M
	b = m.StepsLeft
d4:
	m.StepsLeft = b - 1
	Fn1062(m, tZ)
	a = m.M
	b = m.StepsLeft
	goto pr
a2:
	MV = iN
	MW = mA
	mB = int32(int64(my<<(uint(mz)%32)) | int64(iN))
	goto ce
o4:
	MV = t4
	MW = t6
	mB = MQ<<21&266338304 | MR<<28 | t4
	goto ce
o0:
	my = MH
	mz = 0
	iN = MI
	mA = t1
	goto a2
o1:
	my = ML
	mz = 7
	iN = MJ
	mA = t2
	goto a2
o2:
	my = MO
	mz = 14
	iN = MM
	mA = t3
	goto a2
o3:
	my = MQ
	mz = 21
	iN = t4
	mA = t5
	goto a2
gz:
	if uint32(t7) < uint32(mC) {
		goto pI
	}
	mD = t7
pJ:
	if uint32(mD) < 1000001 {
		goto gt
	}
	goto gA
pI:
	mD = 0
	goto pJ
gu:
	M0 = 3
	m.StepsLeft = b - 1
	an0 = Fn11080(m, j+36, mD-mC, 4, 2, M0, M0, 268435455)
	a = m.M
	b = m.StepsLeft
	if an0 == 0 {
		r = d
		s = cq
		goto a
	}
	goto gv
gw:
	M1 = mB
pK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+1264)) = iP
	if iP == 0 {
		goto pL
	}
	aoa = 0
	aob = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(iP))), base.Ui32(int32(1))))
	aoc = m.G0
	iR = aoc - 16
	m.G0 = iR
	f9 = 8400518
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct == bV {
		dR = ct
		dS = f9
		goto J
	}
	No = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	Np = bV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Np
	Nq = No & 255
	if 0 <= No {
		goto pM
	}
	if ct == Np {
		dR = ct
		dS = f9
		goto J
	}
	Nr = Nq & 127
	Ns = int32(*(*int8)(unsafe.Add(a, uint32(bV)+1)))
	Nt = bV + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Nt
	Nu = Ns & 255
	if 0 <= Ns {
		goto pN
	}
	if ct == Nt {
		dR = ct
		dS = f9
		goto J
	}
	Nv = Nu<<7&16256 | Nr
	Nw = int32(*(*int8)(unsafe.Add(a, uint32(bV)+2)))
	Nx = bV + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Nx
	Ny = Nw & 255
	if 0 <= Nw {
		goto pO
	}
	if ct == Nx {
		dR = ct
		dS = f9
		goto J
	}
	Nz = Ny<<14&2080768 | Nv
	NA = int32(*(*int8)(unsafe.Add(a, uint32(bV)+3)))
	NB = bV + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = NB
	NC = NA & 255
	if 0 <= NA {
		goto pP
	}
	if ct == NB {
		dR = ct
		dS = f9
		goto J
	}
	ND = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	NE = bV + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = NE
	if 15 < uint32(ND) {
		dR = NE
		dS = f9
		goto J
	}
	mN = NC<<21&266338304 | ND<<28 | Nz
pQ:
	*(*int32)(unsafe.Add(a, uint32(d+528))) = mN
	NF = *(*int32)(unsafe.Add(a, uint32(d+1264)))
	aod = *(*int32)(unsafe.Add(a, uint32(NF)+24))
	if uint32(aod) <= uint32(mN) {
		goto pR
	}
	NG = 1
	aof = *(*int32)(unsafe.Add(a, uint32(NF)+20))
	aog = *(*int32)(unsafe.Add(a, uint32(aof+mN<<2)))
	aoh = int32(*(*uint8)(unsafe.Add(a, uint32(aog)+15)))
	if aoh == NG {
		mP = NG
		goto bR
	}
	aoi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = aoi
	dS = 8505670
J:
	aoj = *(*int32)(unsafe.Add(a, uint32(c)))
	aok = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(iR))) = aok + dR - aoj
	mO = 0
	m.StepsLeft = b - 1
	NH = Fn5132(m, 8452102, iR)
	a = m.M
	b = m.StepsLeft
	if NH == mO {
		mP = mO
		goto bR
	}
	NI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)))
	*(*int32)(unsafe.Add(a, uint32(NI))) = NH
	if NJ == 0 {
		mP = mO
		goto bR
	}
	m.StepsLeft = b - 1
	Fn1062(m, NJ)
	a = m.M
	b = m.StepsLeft
	mP = mO
bR:
	m.G0 = iR + 16
	NK = 1
	aol = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(iP))), base.Ui32(NK)))
	if aol == NK {
		goto pS
	}
pT:
	if mP == 0 {
		r = d
		s = cq
		goto a
	}
pU:
	aon = *(*int32)(unsafe.Add(a, uint32(j)+36))
	aoo = *(*int32)(unsafe.Add(a, uint32(j)+40))
	aop = *(*int32)(unsafe.Add(a, uint32(d)+528))
	*(*int32)(unsafe.Add(a, uint32(aon+aoo<<2))) = aop & 16777215
	aoq = *(*int32)(unsafe.Add(a, uint32(j)+40))
	NL = 1
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aoq + NL
	NM = M1 - NL
	if NM != 0 {
		M1 = NM
		goto pK
	}
	goto gx
pL:
	an1 = m.G0
	iQ = an1 - 16
	m.G0 = iQ
	f8 = 8400518
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs == bU {
		dP = cs
		dQ = f8
		goto K
	}
	M2 = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	M3 = bU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = M3
	M4 = M2 & 255
	if 0 <= M2 {
		goto pV
	}
	if cs == M3 {
		dP = cs
		dQ = f8
		goto K
	}
	M5 = M4 & 127
	M6 = int32(*(*int8)(unsafe.Add(a, uint32(bU)+1)))
	M7 = bU + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = M7
	M8 = M6 & 255
	if 0 <= M6 {
		goto pW
	}
	if cs == M7 {
		dP = cs
		dQ = f8
		goto K
	}
	M9 = M8<<7&16256 | M5
	Na = int32(*(*int8)(unsafe.Add(a, uint32(bU)+2)))
	Nb = bU + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Nb
	Nc = Na & 255
	if 0 <= Na {
		goto pX
	}
	if cs == Nb {
		dP = cs
		dQ = f8
		goto K
	}
	Nd = Nc<<14&2080768 | M9
	Ne = int32(*(*int8)(unsafe.Add(a, uint32(bU)+3)))
	Nf = bU + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Nf
	Ng = Ne & 255
	if 0 <= Ne {
		goto pY
	}
	if cs == Nf {
		dP = cs
		dQ = f8
		goto K
	}
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	Ni = bU + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Ni
	if 15 < uint32(Nh) {
		dP = Ni
		dQ = f8
		goto K
	}
	mH = Ng<<21&266338304 | Nh<<28 | Nd
pZ:
	*(*int32)(unsafe.Add(a, uint32(d+528))) = mH
	Nj = *(*int32)(unsafe.Add(a, uint32(d+1264)))
	an2 = *(*int32)(unsafe.Add(a, uint32(Nj)+24))
	if uint32(an2) <= uint32(mH) {
		goto p0
	}
	Nk = 1
	an4 = *(*int32)(unsafe.Add(a, uint32(Nj)+20))
	an5 = *(*int32)(unsafe.Add(a, uint32(an4+mH<<2)))
	an6 = int32(*(*uint8)(unsafe.Add(a, uint32(an5)+15)))
	if an6 == Nk {
		mJ = Nk
		goto bS
	}
	an7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = an7
	dQ = 8505670
K:
	an8 = *(*int32)(unsafe.Add(a, uint32(c)))
	an9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iQ)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(iQ))) = an9 + dP - an8
	mI = 0
	m.StepsLeft = b - 1
	Nl = Fn5132(m, 8452102, iQ)
	a = m.M
	b = m.StepsLeft
	if Nl == mI {
		mJ = mI
		goto bS
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)))
	*(*int32)(unsafe.Add(a, uint32(Nm))) = Nl
	if Nn == 0 {
		mJ = mI
		goto bS
	}
	m.StepsLeft = b - 1
	Fn1062(m, Nn)
	a = m.M
	b = m.StepsLeft
	mJ = mI
bS:
	m.G0 = iQ + 16
	if mJ != 0 {
		goto pU
	}
	r = d
	s = cq
	goto a
a3:
	mH = int32(int64(mF<<(uint(mE)%32)) | int64(mG))
	goto pZ
pV:
	mE = 0
	mF = M4
	mG = 0
	goto a3
pW:
	mE = 7
	mF = M8
	mG = M5
	goto a3
pX:
	mE = 14
	mF = Nc
	mG = M9
	goto a3
pY:
	mE = 21
	mF = Ng
	mG = Nd
	goto a3
p0:
	an3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = an3
	dQ = 8517048
	goto K
a4:
	mN = int32(int64(mL<<(uint(mK)%32)) | int64(mM))
	goto pQ
pM:
	mK = 0
	mL = Nq
	mM = aoa
	goto a4
pN:
	mK = 7
	mL = Nu
	mM = Nr
	goto a4
pO:
	mK = 14
	mL = Ny
	mM = Nv
	goto a4
pP:
	mK = 21
	mL = NC
	mM = Nz
	goto a4
pR:
	aoe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = aoe
	dS = 8517048
	goto J
pS:
	m.StepsLeft = b - 1
	aom = Fn7358(m, iP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aom)
	a = m.M
	b = m.StepsLeft
	goto pT
gy:
	aos = *(*int32)(unsafe.Add(a, uint32(d)+828))
	aot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aou = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aov = *(*int32)(unsafe.Add(a, uint32(c)))
	if aos == aot+aou-aov {
		NS = MV
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8471142
	NN = 16
	NO = d + NN
	aow = m.G0
	ga = aow - NN
	m.G0 = ga
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = NO
	m.StepsLeft = b - 1
	t8 = Fn5133(m, 8471808, NO)
	a = m.M
	b = m.StepsLeft
	if t8 != 0 {
		goto p1
	}
p2:
	m.G0 = ga + 16
	r = d
	s = cq
	goto a
p1:
	aox = *(*int32)(unsafe.Add(a, uint32(c)))
	aoy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aoz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = t8
	*(*int32)(unsafe.Add(a, uint32(ga))) = aoy + aoz - aox
	m.StepsLeft = b - 1
	NP = Fn5132(m, 8452102, ga)
	a = m.M
	b = m.StepsLeft
	if NP == 0 {
		goto d5
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)))
	*(*int32)(unsafe.Add(a, uint32(NQ))) = NP
	if NR == 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	Fn1062(m, NR)
	a = m.M
	b = m.StepsLeft
d5:
	m.StepsLeft = b - 1
	Fn1062(m, t8)
	a = m.M
	b = m.StepsLeft
	goto p2
cc:
	dp = 0
	ao9 = m.G0
	x = ao9 - 112
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+108)) = dp
	*(*uint8)(unsafe.Add(a, uint32(x)+100)) = uint8(dp)
	m.StepsLeft = b - 1
	apa = Fn7056(m, c, 5, j, x+100, 8396298)
	a = m.M
	b = m.StepsLeft
	if apa == dp {
		bw = dp
		goto x
	}
	apb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+108)))
	if apb == 0 {
		goto p3
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv == bX {
		gg = cv
		goto aq
	}
	OJ = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	uw = bX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uw
	OK = OJ & 255
	if 0 <= OJ {
		m3 = uw
		m4 = dp
		m5 = OK
		m6 = dp
		goto a5
	}
	if cv == uw {
		gg = cv
		goto aq
	}
	OL = OK & 127
	OM = int32(*(*int8)(unsafe.Add(a, uint32(bX)+1)))
	ux = bX + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ux
	ON = OM & 255
	if 0 <= OM {
		goto p4
	}
	if cv == ux {
		gg = cv
		goto aq
	}
	OO = ON<<7&16256 | OL
	OP = int32(*(*int8)(unsafe.Add(a, uint32(bX)+2)))
	uy = bX + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uy
	OQ = OP & 255
	if 0 <= OP {
		goto p5
	}
	if cv == uy {
		gg = cv
		goto aq
	}
	OR = OQ<<14&2080768 | OO
	OS = int32(*(*int8)(unsafe.Add(a, uint32(bX)+3)))
	uz = bX + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uz
	OT = OS & 255
	if 0 <= OS {
		goto p6
	}
	if cv == uz {
		gg = cv
		goto aq
	}
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	uA = bX + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uA
	if uint32(OU) <= 15 {
		goto p7
	}
	gg = uA
aq:
	apc = *(*int32)(unsafe.Add(a, uint32(c)))
	apd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 8446757
	*(*int32)(unsafe.Add(a, uint32(x))) = gg + apd - apc
	ape = m.G0
	OV = 16
	uB = ape - OV
	m.G0 = uB
	*(*int32)(unsafe.Add(a, uint32(uB)+12)) = x
	m.StepsLeft = b - 1
	OW = Fn5133(m, 8452102, x)
	a = m.M
	b = m.StepsLeft
	m.G0 = uB + OV
	if OW == 0 {
		bw = dp
		goto x
	}
	OX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	OY = *(*int32)(unsafe.Add(a, uint32(OX)))
	*(*int32)(unsafe.Add(a, uint32(OX))) = OW
	if OY == 0 {
		bw = dp
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, OY)
	a = m.M
	b = m.StepsLeft
	bw = dp
x:
	m.G0 = x + 112
	if bw == 0 {
		goto p8
	}
	apG = m.G0
	dV = apG - 32
	m.G0 = dV
	uK = 1
	nb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	apH = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+48)))
	if apH != 0 {
		goto bT
	}
	apI = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+49)))
	if apI&1 != 0 {
		goto bT
	}
	apJ = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+50)))
	if apJ&1 != 0 {
		goto bT
	}
	apK = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+51)))
	if apK&1 == 0 {
		ew = uK
		goto O
	}
bT:
	Pi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Pi == 0 {
		ew = uK
		goto O
	}
	apL = *(*int32)(unsafe.Add(a, _consts[23]))
	apM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	uL = 0
	uM = apM
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = *(*int32)(unsafe.Add(a, uint32(uM)))
	if nc == 0 {
		goto bU
	}
	if 15 <= uint32(nc) {
		goto qa
	}
	apN = int32(*(*uint8)(unsafe.Add(a, uint32(apL+nc*20)+12)))
	if apN != 1 {
		goto bU
	}
	apO = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if apO == 0 {
		goto qb
	}
	apT = *(*int32)(unsafe.Add(a, uint32(j)+64))
	apU = *(*int32)(unsafe.Add(a, uint32(apT)+32))
	if apU != 1 {
		goto bU
	}
	apV = *(*int32)(unsafe.Add(a, uint32(c)))
	apW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	apX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dV)+20)) = 8446791
	*(*int32)(unsafe.Add(a, uint32(dV)+16)) = apW + apX - apV
	uO = 0
	uP = 16
	Pm = dV + uP
	apY = m.G0
	uQ = apY - uP
	m.G0 = uQ
	*(*int32)(unsafe.Add(a, uint32(uQ)+12)) = Pm
	m.StepsLeft = b - 1
	Pn = Fn5133(m, 8452102, Pm)
	a = m.M
	b = m.StepsLeft
	m.G0 = uQ + uP
	if Pn == 0 {
		ew = uO
		goto O
	}
	Po = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	*(*int32)(unsafe.Add(a, uint32(Po))) = Pn
	if Pp == 0 {
		ew = uO
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, Pp)
	a = m.M
	b = m.StepsLeft
	ew = uO
O:
	m.G0 = dV + 32
	if ew == 0 {
		goto qc
	}
	dq = 0
	gj = m.G0
	aw = gj + -64
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+60)) = dq
	*(*uint8)(unsafe.Add(a, uint32(aw)+52)) = uint8(dq)
	m.StepsLeft = b - 1
	ap1 = Fn7056(m, c, 13, j, gj+-12, 8497014)
	a = m.M
	b = m.StepsLeft
	if ap1 == dq {
		bZ = dq
		goto B
	}
	ap2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+60)))
	if ap2 == 0 {
		goto qd
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cw == bY {
		gk = cw
		goto ar
	}
	Pr = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	uR = bY + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uR
	Ps = Pr & 255
	if 0 <= Pr {
		ne = uR
		nf = dq
		ng = dq
		nh = Ps
		goto a6
	}
	if uR == cw {
		gk = cw
		goto ar
	}
	Pt = Ps & 127
	Pu = int32(*(*int8)(unsafe.Add(a, uint32(bY)+1)))
	uS = bY + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uS
	Pv = Pu & 255
	if 0 <= Pu {
		goto qe
	}
	if uS == cw {
		gk = cw
		goto ar
	}
	Pw = Pv<<7&16256 | Pt
	Px = int32(*(*int8)(unsafe.Add(a, uint32(bY)+2)))
	uT = bY + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uT
	Py = Px & 255
	if 0 <= Px {
		goto qf
	}
	if uT == cw {
		gk = cw
		goto ar
	}
	Pz = Py<<14&2080768 | Pw
	PA = int32(*(*int8)(unsafe.Add(a, uint32(bY)+3)))
	uU = bY + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uU
	PB = PA & 255
	if 0 <= PA {
		goto qg
	}
	if uU == cw {
		gk = cw
		goto ar
	}
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+4)))
	uV = bY + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = uV
	if uint32(PC) <= 15 {
		goto qh
	}
	gk = uV
ar:
	ap3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 8443784
	*(*int32)(unsafe.Add(a, uint32(aw))) = ap4 + gk - ap3
	ap5 = m.G0
	PD = 16
	uW = ap5 - PD
	m.G0 = uW
	*(*int32)(unsafe.Add(a, uint32(uW)+12)) = aw
	m.StepsLeft = b - 1
	PE = Fn5133(m, 8452102, aw)
	a = m.M
	b = m.StepsLeft
	m.G0 = uW + PD
	if PE == 0 {
		bZ = dq
		goto B
	}
	PF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	PG = *(*int32)(unsafe.Add(a, uint32(PF)))
	*(*int32)(unsafe.Add(a, uint32(PF))) = PE
	if PG == 0 {
		bZ = dq
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, PG)
	a = m.M
	b = m.StepsLeft
	bZ = dq
B:
	m.G0 = aw - -64
	if bZ == 0 {
		goto qi
	}
	dr = 0
	aq2 = m.G0
	n = aq2 - 208
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+164)) = dr
	*(*uint8)(unsafe.Add(a, uint32(n)+156)) = uint8(dr)
	m.StepsLeft = b - 1
	aq3 = Fn7056(m, c, 6, j, n+156, 8483554)
	a = m.M
	b = m.StepsLeft
	if aq3 == dr {
		aP = dr
		goto q
	}
	aq4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+164)))
	if aq4 == 0 {
		goto qj
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cB == b0 {
		gm = cB
		goto as
	}
	Qp = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	vb = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vb
	Qq = Qp & 255
	if 0 <= Qp {
		np = vb
		nq = dr
		nr = dr
		ns = Qq
		goto a7
	}
	if vb == cB {
		gm = cB
		goto as
	}
	Qr = Qq & 127
	Qs = int32(*(*int8)(unsafe.Add(a, uint32(b0)+1)))
	vc = b0 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vc
	Qt = Qs & 255
	if 0 <= Qs {
		goto qk
	}
	if vc == cB {
		gm = cB
		goto as
	}
	Qu = Qt<<7&16256 | Qr
	Qv = int32(*(*int8)(unsafe.Add(a, uint32(b0)+2)))
	vd = b0 + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vd
	Qw = Qv & 255
	if 0 <= Qv {
		goto ql
	}
	if vd == cB {
		gm = cB
		goto as
	}
	Qx = Qw<<14&2080768 | Qu
	Qy = int32(*(*int8)(unsafe.Add(a, uint32(b0)+3)))
	ve = b0 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ve
	Qz = Qy & 255
	if 0 <= Qy {
		goto qm
	}
	if ve == cB {
		gm = cB
		goto as
	}
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	vf = b0 + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vf
	if uint32(QA) <= 15 {
		goto qn
	}
	gm = vf
as:
	aq5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8442095
	*(*int32)(unsafe.Add(a, uint32(n))) = aq6 + gm - aq5
	aq7 = m.G0
	QB = 16
	vg = aq7 - QB
	m.G0 = vg
	*(*int32)(unsafe.Add(a, uint32(vg)+12)) = n
	m.StepsLeft = b - 1
	QC = Fn5133(m, 8452102, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = vg + QB
	if QC == 0 {
		aP = dr
		goto q
	}
	QD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QE = *(*int32)(unsafe.Add(a, uint32(QD)))
	*(*int32)(unsafe.Add(a, uint32(QD))) = QC
	if QE == 0 {
		aP = dr
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, QE)
	a = m.M
	b = m.StepsLeft
	aP = dr
q:
	m.G0 = n + 208
	if aP == 0 {
		goto qo
	}
	cC = 0
	arS = m.G0
	i = arS - 160
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = cC
	*(*uint8)(unsafe.Add(a, uint32(i)+120)) = uint8(cC)
	m.StepsLeft = b - 1
	arT = Fn7056(m, c, 7, j, i+120, 8408751)
	a = m.M
	b = m.StepsLeft
	if arT == cC {
		e = c
		o = j
		cJ = aj
		n9 = i
		ak = d
		oa = cC
		goto bV
	}
	arU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+128)))
	if arU == 0 {
		goto qp
	}
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = 27
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cD == b2 {
		gq = cD
		goto at
	}
	RG = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	vD = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vD
	RH = RG & 255
	if 0 <= RG {
		nA = cC
		nB = vD
		nC = cC
		nD = RH
		goto a8
	}
	if cD == vD {
		gq = cD
		goto at
	}
	RI = RH & 127
	RJ = int32(*(*int8)(unsafe.Add(a, uint32(b2)+1)))
	vE = b2 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vE
	RK = RJ & 255
	if 0 <= RJ {
		goto qq
	}
	if cD == vE {
		gq = cD
		goto at
	}
	RL = RK<<7&16256 | RI
	RM = int32(*(*int8)(unsafe.Add(a, uint32(b2)+2)))
	vF = b2 + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vF
	RN = RM & 255
	if 0 <= RM {
		goto qr
	}
	if cD == vF {
		gq = cD
		goto at
	}
	RO = RN<<14&2080768 | RL
	RP = int32(*(*int8)(unsafe.Add(a, uint32(b2)+3)))
	vG = b2 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vG
	RQ = RP & 255
	if 0 <= RP {
		goto qs
	}
	if cD == vG {
		gq = cD
		goto at
	}
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	vH = b2 + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = vH
	if uint32(RR) <= 15 {
		goto qt
	}
	gq = vH
at:
	arV = *(*int32)(unsafe.Add(a, uint32(c)))
	arW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8431832
	*(*int32)(unsafe.Add(a, uint32(i))) = arW + gq - arV
	arX = m.G0
	RS = 16
	vI = arX - RS
	m.G0 = vI
	*(*int32)(unsafe.Add(a, uint32(vI)+12)) = i
	m.StepsLeft = b - 1
	RT = Fn5133(m, 8452102, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = vI + RS
	if RT == 0 {
		cE = c
		cF = j
		cG = aj
		b4 = i
		cH = d
		cI = cC
		goto G
	}
	RU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	RV = *(*int32)(unsafe.Add(a, uint32(RU)))
	*(*int32)(unsafe.Add(a, uint32(RU))) = RT
	if RV == 0 {
		cE = c
		cF = j
		cG = aj
		b4 = i
		cH = d
		cI = cC
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, RV)
	a = m.M
	b = m.StepsLeft
	cE = c
	cF = j
	cG = aj
	b4 = i
	cH = d
	cI = cC
G:
	V2 = *(*int32)(unsafe.Add(a, uint32(b4)+104))
	if V2 == 0 {
		e = cE
		o = cF
		cJ = cG
		n9 = b4
		ak = cH
		oa = cI
		goto bV
	}
	m.StepsLeft = b - 1
	Fn1062(m, V2)
	a = m.M
	b = m.StepsLeft
	e = cE
	o = cF
	cJ = cG
	n9 = b4
	ak = cH
	oa = cI
bV:
	m.G0 = n9 + 160
	if oa == 0 {
		goto qu
	}
	dt = 0
	aua = m.G0
	ap = aua - 80
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = dt
	*(*uint8)(unsafe.Add(a, uint32(ap)+68)) = uint8(dt)
	m.StepsLeft = b - 1
	aub = Fn7056(m, e, 8, o, ap+68, 8409139)
	a = m.M
	b = m.StepsLeft
	if aub == dt {
		aR = dt
		goto r
	}
	auc = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+76)))
	if auc == 0 {
		goto qv
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == b5 {
		gE = cK
		goto au
	}
	V3 = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	w9 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w9
	V4 = V3 & 255
	if 0 <= V3 {
		ob = w9
		oc = dt
		od = dt
		oe = V4
		goto a9
	}
	if w9 == cK {
		gE = cK
		goto au
	}
	V5 = V4 & 127
	V6 = int32(*(*int8)(unsafe.Add(a, uint32(b5)+1)))
	xa = b5 + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xa
	V7 = V6 & 255
	if 0 <= V6 {
		goto qw
	}
	if xa == cK {
		gE = cK
		goto au
	}
	V8 = V7<<7&16256 | V5
	V9 = int32(*(*int8)(unsafe.Add(a, uint32(b5)+2)))
	xb = b5 + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xb
	Wa = V9 & 255
	if 0 <= V9 {
		goto qx
	}
	if xb == cK {
		gE = cK
		goto au
	}
	Wb = Wa<<14&2080768 | V8
	Wc = int32(*(*int8)(unsafe.Add(a, uint32(b5)+3)))
	xc = b5 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xc
	Wd = Wc & 255
	if 0 <= Wc {
		goto qy
	}
	if xc == cK {
		gE = cK
		goto au
	}
	We = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	xd = b5 + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xd
	if uint32(We) <= 15 {
		goto qz
	}
	gE = xd
au:
	aud = *(*int32)(unsafe.Add(a, uint32(e)))
	aue = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 8400893
	*(*int32)(unsafe.Add(a, uint32(ap))) = aue + gE - aud
	auf = m.G0
	Wf = 16
	xe = auf - Wf
	m.G0 = xe
	*(*int32)(unsafe.Add(a, uint32(xe)+12)) = ap
	m.StepsLeft = b - 1
	Wg = Fn5133(m, 8452102, ap)
	a = m.M
	b = m.StepsLeft
	m.G0 = xe + Wf
	if Wg == 0 {
		aR = dt
		goto r
	}
	Wh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)))
	*(*int32)(unsafe.Add(a, uint32(Wh))) = Wg
	if Wi == 0 {
		aR = dt
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, Wi)
	a = m.M
	b = m.StepsLeft
	aR = dt
r:
	m.G0 = ap + 80
	if aR == 0 {
		goto qA
	}
	cL = 0
	auG = m.G0
	g = auG - 448
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = cL
	*(*uint8)(unsafe.Add(a, uint32(g)+188)) = uint8(cL)
	m.StepsLeft = b - 1
	auH = Fn7056(m, e, 9, o, g+188, 8478239)
	a = m.M
	b = m.StepsLeft
	if auH == cL {
		aI = cL
		goto k
	}
	auI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if auI == 0 {
		goto qB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cM == b6 {
		gG = cM
		goto av
	}
	WF = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	xm = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xm
	WG = WF & 255
	if 0 <= WF {
		oi = WG
		oj = xm
		ok = cL
		ol = cL
		goto ba
	}
	if xm == cM {
		gG = cM
		goto av
	}
	WH = WG & 127
	WI = int32(*(*int8)(unsafe.Add(a, uint32(b6)+1)))
	xn = b6 + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xn
	WJ = WI & 255
	if 0 <= WI {
		goto qC
	}
	if xn == cM {
		gG = cM
		goto av
	}
	WK = WJ<<7&16256 | WH
	WL = int32(*(*int8)(unsafe.Add(a, uint32(b6)+2)))
	xo = b6 + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xo
	WM = WL & 255
	if 0 <= WL {
		goto qD
	}
	if xo == cM {
		gG = cM
		goto av
	}
	WN = WM<<14&2080768 | WK
	WO = int32(*(*int8)(unsafe.Add(a, uint32(b6)+3)))
	xp = b6 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xp
	WP = WO & 255
	if 0 <= WO {
		goto qE
	}
	if xp == cM {
		gG = cM
		goto av
	}
	WQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+4)))
	xq = b6 + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xq
	if uint32(WQ) <= 15 {
		goto qF
	}
	gG = xq
av:
	auJ = *(*int32)(unsafe.Add(a, uint32(e)))
	auK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8433101
	*(*int32)(unsafe.Add(a, uint32(g))) = auK + gG - auJ
	auL = m.G0
	WR = 16
	xr = auL - WR
	m.G0 = xr
	*(*int32)(unsafe.Add(a, uint32(xr)+12)) = g
	m.StepsLeft = b - 1
	WS = Fn5133(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = xr + WR
	if WS == 0 {
		aI = cL
		goto k
	}
	WT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	WU = *(*int32)(unsafe.Add(a, uint32(WT)))
	*(*int32)(unsafe.Add(a, uint32(WT))) = WS
	if WU == 0 {
		aI = cL
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, WU)
	a = m.M
	b = m.StepsLeft
	aI = cL
k:
	m.G0 = g + 448
	if aI == 0 {
		goto qG
	}
	dy = 0
	axp = m.G0
	bl = axp - 32
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+28)) = dy
	*(*uint8)(unsafe.Add(a, uint32(bl)+20)) = uint8(dy)
	m.StepsLeft = b - 1
	axq = Fn7056(m, e, 12, o, bl+20, 8410886)
	a = m.M
	b = m.StepsLeft
	if axq == dy {
		eJ = dy
		goto P
	}
	axr = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+28)))
	if axr == 0 {
		goto qH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cP == cb {
		gP = cP
		goto Q
	}
	aaJ = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	aaK = cb + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aaK
	aaL = aaJ & 255
	if 0 <= aaJ {
		oP = dy
		oQ = aaL
		oR = dy
		goto bb
	}
	if cP == aaK {
		gP = cP
		goto Q
	}
	aaM = aaL & 127
	aaN = int32(*(*int8)(unsafe.Add(a, uint32(cb)+1)))
	aaO = cb + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aaO
	aaP = aaN & 255
	if 0 <= aaN {
		goto qI
	}
	if cP == aaO {
		gP = cP
		goto Q
	}
	aaQ = aaP<<7&16256 | aaM
	aaR = int32(*(*int8)(unsafe.Add(a, uint32(cb)+2)))
	aaS = cb + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aaS
	aaT = aaR & 255
	if 0 <= aaR {
		goto qJ
	}
	if cP == aaS {
		gP = cP
		goto Q
	}
	aaU = aaT<<14&2080768 | aaQ
	aaV = int32(*(*int8)(unsafe.Add(a, uint32(cb)+3)))
	aaW = cb + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aaW
	aaX = aaV & 255
	if 0 <= aaV {
		goto qK
	}
	if cP == aaW {
		gP = cP
		goto Q
	}
	aaY = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	aaZ = cb + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aaZ
	if 15 < uint32(aaY) {
		gP = aaZ
		goto Q
	}
	aa4 = aaX<<21&266338304 | aaY<<28 | aaU
qL:
	axv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+176)))
	if axv != 0 {
		goto qM
	}
	aa5 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+176)) = uint8(aa5)
	*(*int32)(unsafe.Add(a, uint32(o)+172)) = aa4
	axw = *(*int32)(unsafe.Add(a, uint32(bl)+24))
	axx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	axy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	axz = *(*int32)(unsafe.Add(a, uint32(e)))
	if axw == axx+axy-axz {
		eJ = aa5
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = 8410886
	aa6 = 16
	aa7 = bl + aa6
	axA = m.G0
	gQ = axA - aa6
	m.G0 = gQ
	*(*int32)(unsafe.Add(a, uint32(gQ)+12)) = aa7
	m.StepsLeft = b - 1
	yT = Fn5133(m, 8471808, aa7)
	a = m.M
	b = m.StepsLeft
	if yT != 0 {
		goto qN
	}
qO:
	m.G0 = gQ + 16
	eJ = 0
P:
	m.G0 = bl + 32
	if eJ == 0 {
		goto qP
	}
	axE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	axF = int32(*(*uint8)(unsafe.Add(a, uint32(axE)+34)))
	if axF != 1 {
		g3 = e
		jD = ak
		g4 = o
		goto d6
	}
	jB = 0
	axG = m.G0
	k = axG - 160
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = jB
	*(*uint8)(unsafe.Add(a, uint32(k)+120)) = uint8(jB)
	m.StepsLeft = b - 1
	aJ = Fn7057(m, e, 25522416, 25, o, k+120)
	a = m.M
	b = m.StepsLeft
	if aJ == jB {
		pt = e
		pu = k
		jC = ak
		pv = o
		pw = aJ
		goto bW
	}
	axH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+128)))
	if axH == 0 {
		pt = e
		pu = k
		jC = ak
		pv = o
		pw = aJ
		goto bW
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cQ == cc {
		gR = cQ
		goto R
	}
	abb = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	abc = cc + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = abc
	abd = abb & 255
	if 0 <= abb {
		goto qQ
	}
	if cQ == abc {
		gR = cQ
		goto R
	}
	abe = abd & 127
	abf = int32(*(*int8)(unsafe.Add(a, uint32(cc)+1)))
	abg = cc + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = abg
	abh = abf & 255
	if 0 <= abf {
		goto qR
	}
	if cQ == abg {
		gR = cQ
		goto R
	}
	abi = abh<<7&16256 | abe
	abj = int32(*(*int8)(unsafe.Add(a, uint32(cc)+2)))
	abk = cc + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = abk
	abl = abj & 255
	if 0 <= abj {
		goto qS
	}
	if cQ == abk {
		gR = cQ
		goto R
	}
	abm = abl<<14&2080768 | abi
	abn = int32(*(*int8)(unsafe.Add(a, uint32(cc)+3)))
	abo = cc + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = abo
	abp = abn & 255
	if 0 <= abn {
		goto qT
	}
	if cQ == abo {
		gR = cQ
		goto R
	}
	abq = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+4)))
	abr = cc + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = abr
	if 15 < uint32(abq) {
		gR = abr
		goto R
	}
	yV = abp<<21&266338304 | abq<<28 | abm
qU:
	if yV == 0 {
		at = e
		g2 = k
		pm = ak
		bq = o
		pn = aJ
		goto d7
	}
	gS = o + 224
	abw = jB
qV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar == cd {
		gT = ar
		goto aw
	}
	abx = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	yW = cd + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yW
	aby = abx & 255
	abz = 0
	if abz <= abx {
		goto qW
	}
	if ar == yW {
		gT = ar
		goto aw
	}
	abA = aby & 127
	abB = int32(*(*int8)(unsafe.Add(a, uint32(cd)+1)))
	yX = cd + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yX
	abC = abB & 255
	if 0 <= abB {
		goto qX
	}
	if ar == yX {
		gT = ar
		goto aw
	}
	abD = abC<<7&16256 | abA
	abE = int32(*(*int8)(unsafe.Add(a, uint32(cd)+2)))
	yY = cd + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yY
	abF = abE & 255
	if 0 <= abE {
		goto qY
	}
	if ar == yY {
		gT = ar
		goto aw
	}
	abG = abF<<14&2080768 | abD
	abH = int32(*(*int8)(unsafe.Add(a, uint32(cd)+3)))
	yZ = cd + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yZ
	abI = abH & 255
	if 0 <= abH {
		goto qZ
	}
	if ar == yZ {
		gT = ar
		goto aw
	}
	abJ = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+4)))
	y0 = cd + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y0
	if uint32(abJ) <= 15 {
		goto q0
	}
	gT = y0
aw:
	axL = *(*int32)(unsafe.Add(a, uint32(e)))
	axM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 8400282
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = gT + axM - axL
	y1 = 16
	abK = k + y1
	axN = m.G0
	y2 = axN - y1
	m.G0 = y2
	*(*int32)(unsafe.Add(a, uint32(y2)+12)) = abK
	m.StepsLeft = b - 1
	abL = Fn5133(m, 8452102, abK)
	a = m.M
	b = m.StepsLeft
	m.G0 = y2 + y1
	if abL == 0 {
		cR = e
		cS = k
		cT = ak
		as = o
		cU = aJ
		goto C
	}
	abM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	abN = *(*int32)(unsafe.Add(a, uint32(abM)))
	*(*int32)(unsafe.Add(a, uint32(abM))) = abL
	if abN != 0 {
		pk = abN
		goto bc
	}
	cR = e
	cS = k
	cT = ak
	as = o
	cU = aJ
C:
	ayo = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+248)) = uint8(ayo)
	zW = *(*int32)(unsafe.Add(a, uint32(as)+232))
	if zW != 0 {
		goto q1
	}
	aef = 0
q2:
	*(*int64)(unsafe.Add(a, uint32(as)+236)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, aef)
	a = m.M
	b = m.StepsLeft
	aeg = 0
	*(*int32)(unsafe.Add(a, uint32(as)+240)) = aeg
	*(*int32)(unsafe.Add(a, uint32(as)+232)) = aeg
	aAV = *(*int64)(unsafe.Add(a, uint32(as)+224))
	*(*int64)(unsafe.Add(a, uint32(as)+224)) = aAV&-256 + 286
	at = cR
	g2 = cS
	pm = cT
	bq = as
	pn = cU
d7:
	ays = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+128)))
	if ays == 0 {
		goto t
	}
	zY = 25522416
	po = g2 + 120
	ayt = m.G0
	cf = ayt - 48
	m.G0 = cf
	aeh = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if aeh == 0 {
		goto d8
	}
	aei = *(*int32)(unsafe.Add(a, uint32(aeh)))
	if aei == 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+36)) = aei
	*(*int32)(unsafe.Add(a, uint32(cf)+32)) = zY
	m.StepsLeft = b - 1
	Fn7053(m, at, 8452175, cf+32)
	a = m.M
	b = m.StepsLeft
	ayu = *(*int32)(unsafe.Add(a, uint32(at)))
	ayv = *(*int32)(unsafe.Add(a, uint32(po)+4))
	ayw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ayu + (ayv - ayw)
	zZ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if zZ == 0 {
		goto bX
	}
	aej = *(*int32)(unsafe.Add(a, uint32(zZ)))
	aek = 0
	*(*int32)(unsafe.Add(a, uint32(zZ))) = aek
	if aej != 0 {
		aen = aej
		goto d9
	}
	pr = aek
bY:
	m.G0 = cf + 48
	if pr != 0 {
		pt = at
		pu = g2
		jC = pm
		pv = bq
		pw = pn
		goto bW
	}
	ayE = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+248)) = uint8(ayE)
	z2 = *(*int32)(unsafe.Add(a, uint32(bq)+232))
	if z2 != 0 {
		goto q3
	}
	aes = 0
q4:
	*(*int64)(unsafe.Add(a, uint32(bq)+236)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, aes)
	a = m.M
	b = m.StepsLeft
	aet = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+240)) = aet
	*(*int32)(unsafe.Add(a, uint32(bq)+232)) = aet
	aAW = *(*int64)(unsafe.Add(a, uint32(bq)+224))
	*(*int64)(unsafe.Add(a, uint32(bq)+224)) = aAW&-256 + 286
	pt = at
	pu = g2
	jC = pm
	pv = bq
	pw = pn
bW:
	m.G0 = pu + 160
	if pw != 0 {
		g3 = pt
		jD = jC
		g4 = pv
		goto d6
	}
	r = jC
	s = 0
	goto a
q5:
	ao1 = *(*int32)(unsafe.Add(a, uint32(d)+1124))
	ao2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao1 == ao2+ao3-ao4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8514814
	ao5 = m.G0
	gf = ao5 - 16
	m.G0 = gf
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = d
	m.StepsLeft = b - 1
	uv = Fn5133(m, 8471808, d)
	a = m.M
	b = m.StepsLeft
	if uv != 0 {
		goto q6
	}
q7:
	m.G0 = gf + 16
	r = d
	s = 0
	goto a
W:
	r = d
	s = 0
	goto a
ea:
	ug = 0
	mV = *(*int32)(unsafe.Add(a, uint32(j)+52))
	uh = mV + mU
	N9 = base.B2i32(uint32(uh) < uint32(mV))
	if N9 == ug {
		goto q8
	}
q9:
	aoF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aoG = *(*int32)(unsafe.Add(a, uint32(c)))
	aoH = m.G0
	iT = aoH - 16
	m.G0 = iT
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = 8446237
	*(*int32)(unsafe.Add(a, uint32(iT))) = aoF + uf - aoG
	m.StepsLeft = b - 1
	Oa = Fn5132(m, 8452102, iT)
	a = m.M
	b = m.StepsLeft
	if Oa == 0 {
		goto eb
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)))
	*(*int32)(unsafe.Add(a, uint32(Ob))) = Oa
	if Oc == 0 {
		goto eb
	}
	m.StepsLeft = b - 1
	Fn1062(m, Oc)
	a = m.M
	b = m.StepsLeft
eb:
	m.G0 = iT + 16
	r = d
	s = ug
	goto a
bd:
	uf = mQ
	mU = int32(int64(mS<<(uint(mR)%32)) | int64(mT))
	goto ea
gs:
	uf = ue
	mU = N4<<21&266338304 | N5<<28 | N2
	goto ea
gn:
	mQ = ua
	mR = 0
	mS = NU
	mT = NV
	goto bd
gp:
	mQ = ub
	mR = 7
	mS = NY
	mT = NW
	goto bd
gq:
	mQ = uc
	mR = 14
	mS = N1
	mT = NZ
	goto bd
gr:
	mQ = ud
	mR = 21
	mS = N4
	mT = N2
	goto bd
ra:
	Od = j + 48
	aoI = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if uint32(aoI) < uint32(mW) {
		goto rb
	}
rc:
	if mU != 0 {
		goto rd
	}
re:
	ao0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1128)))
	if ao0 != 0 {
		goto q5
	}
	goto t
q8:
	if uint32(uh) < uint32(mV) {
		goto rf
	}
	mW = uh
rg:
	if uint32(mW) < 100001 {
		goto ra
	}
	goto q9
rf:
	mW = 0
	goto rg
rb:
	m.StepsLeft = b - 1
	aoJ = Fn7354(m, Od, mW-mV)
	a = m.M
	b = m.StepsLeft
	if aoJ == 0 {
		goto W
	}
	goto rc
rh:
	OF = *(*int32)(unsafe.Add(a, uint32(d)+532))
	if OF == 1 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, OF)
	a = m.M
	b = m.StepsLeft
	goto W
rd:
	Oe = d + 552
	mX = d + 544
	Of = uf
	Og = mU
	Oh = NS
	Oi = N9
	Oj = ug
ri:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(d)+864)) = 510
	*(*int32)(unsafe.Add(a, uint32(d)+860)) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+848)) = 0
	ui = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+840)) = uint8(ui)
	m.StepsLeft = b - 1
	aoK = Fn7420(m, c, j, ui, d+824, d+1408)
	a = m.M
	b = m.StepsLeft
	if aoK == ui {
		goto W
	}
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1408)))
	if Ok != 1 {
		goto rj
	}
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(Oe))) = eN
	*(*int64)(unsafe.Add(a, uint32(Oe)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(d)+536)) = eN
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = 4294967296
	afB = 510
	*(*int64)(unsafe.Add(a, uint32(d)+544)) = afB
	*(*int64)(unsafe.Add(a, uint32(d)+568)) = afB
	afC = *(*int64)(unsafe.Add(a, uint32(d)+864))
	*(*int64)(unsafe.Add(a, uint32(d)+1424)) = afC
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = afC
	bv = d + 528
	aoL = m.G0
	aO = aoL - 48
	m.G0 = aO
	*(*int64)(unsafe.Add(a, uint32(aO)+40)) = eN
	*(*int64)(unsafe.Add(a, uint32(aO)+32)) = eN
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = eN
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = eN
	Ol = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jK = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = jK
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = jK
	uj = 0
	m.StepsLeft = b - 1
	aoM = Fn7150(m, c, j, aO, aO+16)
	a = m.M
	b = m.StepsLeft
	if aoM == uj {
		mZ = uj
		goto bZ
	}
	aoN = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aoO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = aoO - Ol
	Om = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if uint32(aoN) < uint32(gc+Om) {
		goto rk
	}
	Ou = Om
rl:
	if gc != 0 {
		goto rm
	}
rn:
	*(*int64)(unsafe.Add(a, uint32(bv)+40)) = jK
	aoR = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aoR + gc
	aoS = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+40)))
	if aoS != 0 {
		goto ro
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = 2
	mZ = 1
bZ:
	m.G0 = aO + 48
	if mZ == 0 {
		goto rh
	}
	azN = *(*int64)(unsafe.Add(a, uint32(mX)))
	*(*int64)(unsafe.Add(a, uint32(d)+1264)) = azN
	azO = *(*int64)(unsafe.Add(a, uint32(mX)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+1272)) = azO
	azP = *(*int64)(unsafe.Add(a, uint32(mX)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+1280)) = azP
	azQ = *(*int64)(unsafe.Add(a, uint32(mX)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+1288)) = azQ
	aoT = *(*int32)(unsafe.Add(a, uint32(d)+532))
	aoU = *(*int32)(unsafe.Add(a, uint32(d)+540))
	aoV = *(*int32)(unsafe.Add(a, uint32(d)+536))
	aoW = *(*int32)(unsafe.Add(a, uint32(d)+528))
	ev = aoT
	m0 = aoU
	m1 = aoV
	ut = aoW
rp:
	aoX = *(*int32)(unsafe.Add(a, uint32(j)+52))
	uu = aoX + 1
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = uu
	if uu == 0 {
		goto V
	}
	aoY = *(*int32)(unsafe.Add(a, uint32(Od)))
	Ow = 112
	dT = aoY + uu*Ow
	gd = dT - Ow
	azR = *(*int64)(unsafe.Add(a, uint32(d)+864))
	*(*int64)(unsafe.Add(a, uint32(gd)+40)) = azR
	azS = *(*int64)(unsafe.Add(a, uint32(d)+856))
	*(*int64)(unsafe.Add(a, uint32(gd)+32)) = azS
	azT = *(*int64)(unsafe.Add(a, uint32(d)+848))
	*(*int64)(unsafe.Add(a, uint32(gd)+24)) = azT
	azU = *(*int64)(unsafe.Add(a, uint32(d)+840))
	*(*int64)(unsafe.Add(a, uint32(gd)+16)) = azU
	azV = *(*int64)(unsafe.Add(a, uint32(d)+832))
	*(*int64)(unsafe.Add(a, uint32(gd)+8)) = azV
	azW = *(*int64)(unsafe.Add(a, uint32(d)+824))
	*(*int64)(unsafe.Add(a, uint32(gd))) = azW
	dU = dT - 56
	ha = 0
	*(*int64)(unsafe.Add(a, uint32(dU))) = ha
	Ox = 0
	*(*uint16)(unsafe.Add(a, uint32(dT+-64))) = uint16(Ox)
	*(*int64)(unsafe.Add(a, uint32(dU)+8)) = ha
	*(*int64)(unsafe.Add(a, uint32(dU)+16)) = ha
	*(*int64)(unsafe.Add(a, uint32(dU)+24)) = ha
	*(*int64)(unsafe.Add(a, uint32(dU)+32)) = ha
	*(*int64)(unsafe.Add(a, uint32(dU)+40)) = ha
	*(*uint8)(unsafe.Add(a, uint32(dU)+48)) = uint8(Ox)
	if Ok != 0 {
		goto rq
	}
	OB = ev
	OC = m0
	OD = m1
rr:
	OE = Og - 1
	if OE != 0 {
		Of = OB
		Og = OE
		Oh = OC
		Oi = OD
		Oj = ut
		goto ri
	}
	goto re
rj:
	ev = Of
	m0 = Oh
	m1 = Oi
	ut = Oj & -256
	goto rp
rk:
	do = d + 532
	On = 1
	if gc != On {
		goto rs
	}
	um = *(*int32)(unsafe.Add(a, uint32(do)))
	if um == 1 {
		ur = On
		goto ec
	}
	un = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if un == 0 {
		goto rt
	}
	if 1073741823 < uint32(un) {
		goto ru
	}
	uo = 1
	up = un << (uint(uo) % 32)
	uq = um
	mY = up | base.B2i32(up != uo<<(uint(0-base.I32_clz(up-uo))%32))
ed:
	m.StepsLeft = b - 1
	Or = Fn1064(m, uq, mY)
	a = m.M
	b = m.StepsLeft
	if Or == 0 {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = mY
	*(*int32)(unsafe.Add(a, uint32(do))) = Or
	Os = 1
rw:
	iU = Os
be:
	if iU == 0 {
		mZ = uj
		goto bZ
	}
	aoP = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	Ou = aoP
	goto rl
ec:
	m.StepsLeft = b - 1
	us = Fn1061(m, ur)
	a = m.M
	b = m.StepsLeft
	if us == 0 {
		goto rx
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if Ot != 0 {
		goto ry
	}
rz:
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = ur
	*(*int32)(unsafe.Add(a, uint32(do))) = us
	iU = 1
	goto be
rs:
	Oo = *(*int32)(unsafe.Add(a, uint32(do)+4))
	uk = Oo + gc
	if base.B2i32(uint32(uk) < uint32(Oo))|base.B2i32(1073741823 < uint32(uk)) != 0 {
		Os = 0
		goto rw
	}
	ul = 1
	Op = ul << (uint(0-base.I32_clz(uk-ul)) % 32)
	Oq = *(*int32)(unsafe.Add(a, uint32(do)))
	if Oq != ul {
		uq = Oq
		mY = Op
		goto ed
	}
	ur = Op
	goto ec
rt:
	uq = um
	mY = 1
	goto ed
ru:
	iU = 0
	goto be
rv:
	iU = 0
	goto be
rx:
	iU = 0
	goto be
ry:
	base.MemoryCopy(m, us, int32(1), Ot)
	goto rz
rm:
	aoQ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	base.MemoryCopy(m, aoQ+Ou, Ol, gc)
	goto rn
ro:
	Ov = 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Ov
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = jK
	azL = *(*int64)(unsafe.Add(a, uint32(aO)+24))
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = azL
	azM = *(*int64)(unsafe.Add(a, uint32(aO)+32))
	*(*int64)(unsafe.Add(a, uint32(bv)+32)) = azM
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = jK
	mZ = Ov
	goto bZ
rq:
	*(*int32)(unsafe.Add(a, uint32(dU))) = ut
	*(*int32)(unsafe.Add(a, uint32(dT-44))) = m0
	*(*int32)(unsafe.Add(a, uint32(dT-48))) = m1
	m2 = dT - 40
	azX = *(*int64)(unsafe.Add(a, uint32(d)+1264))
	*(*int64)(unsafe.Add(a, uint32(m2))) = azX
	azY = *(*int64)(unsafe.Add(a, uint32(d)+1272))
	*(*int64)(unsafe.Add(a, uint32(m2)+8)) = azY
	azZ = *(*int64)(unsafe.Add(a, uint32(d)+1280))
	*(*int64)(unsafe.Add(a, uint32(m2)+16)) = azZ
	az0 = *(*int64)(unsafe.Add(a, uint32(d)+1288))
	*(*int64)(unsafe.Add(a, uint32(m2)+24)) = az0
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(dT-8))) = uint8(ge)
	aoZ = base.B2i32(ev == ge)
	if ev == ge {
		goto rA
	}
	Oy = ev
rB:
	*(*int32)(unsafe.Add(a, uint32(dT-52))) = Oy
	if ev == ge {
		goto rC
	}
	Oz = 0
rD:
	if ev == ge {
		goto rE
	}
	OA = 0
rF:
	OB = 1
	OC = OA
	OD = Oz
	goto rr
rA:
	Oy = ge
	goto rB
rC:
	Oz = m1
	goto rD
rE:
	OA = m0
	goto rF
q6:
	ao6 = *(*int32)(unsafe.Add(a, uint32(c)))
	ao7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = uv
	*(*int32)(unsafe.Add(a, uint32(gf))) = ao7 + ao8 - ao6
	m.StepsLeft = b - 1
	OG = Fn5132(m, 8452102, gf)
	a = m.M
	b = m.StepsLeft
	if OG == 0 {
		goto ee
	}
	OH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	*(*int32)(unsafe.Add(a, uint32(OH))) = OG
	if OI == 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	Fn1062(m, OI)
	a = m.M
	b = m.StepsLeft
ee:
	m.StepsLeft = b - 1
	Fn1062(m, uv)
	a = m.M
	b = m.StepsLeft
	goto q7
p3:
	bw = 1
	goto x
ef:
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	uC = m9 + m7
	apf = base.B2i32(uint32(uC) < uint32(m9))
	if apf == m8 {
		goto rG
	}
rH:
	apg = *(*int32)(unsafe.Add(a, uint32(c)))
	aph = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 8446739
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = OZ + aph - apg
	uD = 16
	O0 = x + uD
	api = m.G0
	uE = api - uD
	m.G0 = uE
	*(*int32)(unsafe.Add(a, uint32(uE)+12)) = O0
	m.StepsLeft = b - 1
	O1 = Fn5133(m, 8452102, O0)
	a = m.M
	b = m.StepsLeft
	m.G0 = uE + uD
	if O1 == 0 {
		bw = m8
		goto x
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	*(*int32)(unsafe.Add(a, uint32(O2))) = O1
	if O3 == 0 {
		bw = m8
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, O3)
	a = m.M
	b = m.StepsLeft
	bw = m8
	goto x
a5:
	OZ = m3
	m7 = int32(int64(m5<<(uint(m4)%32)) | int64(m6))
	goto ef
p7:
	OZ = uA
	m7 = OT<<21&266338304 | OU<<28 | OR
	goto ef
p4:
	m3 = ux
	m4 = 7
	m5 = ON
	m6 = OL
	goto a5
p5:
	m3 = uy
	m4 = 14
	m5 = OQ
	m6 = OO
	goto a5
p6:
	m3 = uz
	m4 = 21
	m5 = OT
	m6 = OR
	goto a5
rI:
	O4 = j - -64
	apj = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if uint32(na) <= uint32(apj) {
		goto eg
	}
	m.StepsLeft = b - 1
	apk = Fn7067(m, O4, na-m9)
	a = m.M
	b = m.StepsLeft
	if apk != 0 {
		goto eg
	}
	bw = 0
	goto x
rG:
	if uint32(uC) < uint32(m9) {
		goto rJ
	}
	na = uC
rK:
	if uint32(na) < 101 {
		goto rI
	}
	goto rH
rJ:
	na = 0
	goto rK
eg:
	if m7 != 0 {
		goto rL
	}
rM:
	apx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+108)))
	if apx == 0 {
		goto t
	}
	apy = *(*int32)(unsafe.Add(a, uint32(x)+104))
	apz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	apA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	apB = *(*int32)(unsafe.Add(a, uint32(c)))
	if apy == apz+apA-apB {
		goto rN
	}
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 8396298
	Pe = x + 32
	apC = m.G0
	gh = apC - 16
	m.G0 = gh
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = Pe
	m.StepsLeft = b - 1
	uJ = Fn5133(m, 8471808, Pe)
	a = m.M
	b = m.StepsLeft
	if uJ != 0 {
		goto rO
	}
rP:
	m.G0 = gh + 16
	bw = 0
	goto x
rL:
	O5 = m7
rQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x)+92)) = 16
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = 0
	uF = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+72)) = uint8(uF)
	m.StepsLeft = b - 1
	apl = Fn7421(m, c, uF, x+56)
	a = m.M
	b = m.StepsLeft
	if apl == uF {
		goto b0
	}
	apm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+56)))
	if apm != 0 {
		goto rR
	}
	Aa = 65536
rS:
	az1 = *(*int64)(unsafe.Add(a, uint32(x)+64))
	if uint64(Aa) < uint64(az1) {
		uG = 8496351
		goto eh
	}
	apn = int32(*(*uint8)(unsafe.Add(a, uint32(x)+80)))
	if apn == 0 {
		goto ei
	}
	az2 = *(*int64)(unsafe.Add(a, uint32(x)+72))
	if uint64(az2) <= uint64(Aa) {
		goto ei
	}
	uG = 8496323
eh:
	apr = *(*int32)(unsafe.Add(a, uint32(c)))
	aps = *(*int32)(unsafe.Add(a, uint32(c)+8))
	apt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = uG
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = apt + aps - apr
	O6 = x + 48
	apu = m.G0
	O7 = 16
	uH = apu - O7
	m.G0 = uH
	*(*int32)(unsafe.Add(a, uint32(uH)+12)) = O6
	m.StepsLeft = b - 1
	O8 = Fn5133(m, 8452102, O6)
	a = m.M
	b = m.StepsLeft
	m.G0 = uH + O7
	if O8 == 0 {
		goto b0
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)))
	*(*int32)(unsafe.Add(a, uint32(O9))) = O8
	if Pa == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn1062(m, Pa)
	a = m.M
	b = m.StepsLeft
b0:
	bw = 0
	goto x
ej:
	apv = *(*int32)(unsafe.Add(a, uint32(j)+68))
	uI = apv + 1
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = uI
	if uI == 0 {
		goto V
	}
	apw = *(*int32)(unsafe.Add(a, uint32(O4)))
	Pb = 48
	Pc = apw + uI*Pb
	iV = Pc - Pb
	az3 = *(*int64)(unsafe.Add(a, uint32(x)+88))
	*(*int64)(unsafe.Add(a, uint32(iV)+32)) = az3
	az4 = *(*int64)(unsafe.Add(a, uint32(x)+80))
	*(*int64)(unsafe.Add(a, uint32(iV)+24)) = az4
	az5 = *(*int64)(unsafe.Add(a, uint32(x)+72))
	*(*int64)(unsafe.Add(a, uint32(iV)+16)) = az5
	az6 = *(*int64)(unsafe.Add(a, uint32(x)+64))
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = az6
	az7 = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(iV))) = az7
	*(*int64)(unsafe.Add(a, uint32(Pc-8))) = 0
	Pd = O5 - 1
	if Pd != 0 {
		O5 = Pd
		goto rQ
	}
	goto rM
rR:
	Aa = 137438953471
	goto rS
ei:
	apo = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if apo != 1 {
		goto ej
	}
	app = *(*int32)(unsafe.Add(a, uint32(j)+4))
	apq = *(*int32)(unsafe.Add(a, uint32(app)+40))
	if apq != 0 {
		goto ej
	}
	uG = 8530760
	goto eh
rN:
	bw = 1
	goto x
rO:
	apD = *(*int32)(unsafe.Add(a, uint32(c)))
	apE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	apF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = uJ
	*(*int32)(unsafe.Add(a, uint32(gh))) = apE + apF - apD
	m.StepsLeft = b - 1
	Pf = Fn5132(m, 8452102, gh)
	a = m.M
	b = m.StepsLeft
	if Pf == 0 {
		goto ek
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)))
	*(*int32)(unsafe.Add(a, uint32(Pg))) = Pf
	if Ph == 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ph)
	a = m.M
	b = m.StepsLeft
ek:
	m.StepsLeft = b - 1
	Fn1062(m, uJ)
	a = m.M
	b = m.StepsLeft
	goto rP
p8:
	r = d
	s = 0
	goto a
qa:
	apZ = m.G0
	nd = apZ - 16
	m.G0 = nd
	*(*int32)(unsafe.Add(a, uint32(nd)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(nd))) = nc
	m.StepsLeft = b - 1
	ap0 = Fn10873(m, 8584077, nd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ap0
	base.Wasm_trap_unreachable()
	for {
	}
rT:
	ew = uK
	goto O
bU:
	Pq = uL + 1
	if Pi != Pq {
		uL = Pq
		uM = uM + 4
		goto p9
	}
	goto rT
qb:
	*(*int32)(unsafe.Add(a, uint32(dV))) = uL
	apP = m.G0
	gi = apP - 16
	m.G0 = gi
	*(*int32)(unsafe.Add(a, uint32(gi)+12)) = dV
	m.StepsLeft = b - 1
	uN = Fn5133(m, 8396251, dV)
	a = m.M
	b = m.StepsLeft
	if uN != 0 {
		goto rU
	}
rV:
	m.G0 = gi + 16
	ew = 0
	goto O
rU:
	apQ = *(*int32)(unsafe.Add(a, uint32(c)))
	apR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	apS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = uN
	*(*int32)(unsafe.Add(a, uint32(gi))) = apR + apS - apQ
	m.StepsLeft = b - 1
	Pj = Fn5132(m, 8452102, gi)
	a = m.M
	b = m.StepsLeft
	if Pj == 0 {
		goto el
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)))
	*(*int32)(unsafe.Add(a, uint32(Pk))) = Pj
	if Pl == 0 {
		goto el
	}
	m.StepsLeft = b - 1
	Fn1062(m, Pl)
	a = m.M
	b = m.StepsLeft
el:
	m.StepsLeft = b - 1
	Fn1062(m, uN)
	a = m.M
	b = m.StepsLeft
	goto rV
qc:
	r = d
	s = 0
	goto a
rW:
	aq0 = m.G0
	no = aq0 - 16
	m.G0 = no
	*(*int32)(unsafe.Add(a, uint32(no)+4)) = PQ
	*(*int32)(unsafe.Add(a, uint32(no))) = uZ
	m.StepsLeft = b - 1
	aq1 = Fn10873(m, 8584077, no)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aq1
	base.Wasm_trap_unreachable()
	for {
	}
qd:
	bZ = 1
	goto B
em:
	nj = 0
	nk = *(*int32)(unsafe.Add(a, uint32(j)+132))
	uX = nk + ni
	ap6 = base.B2i32(uint32(uX) < uint32(nk))
	if ap6 == nj {
		goto rX
	}
rY:
	ap7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = 8443770
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = PH + ap8 - ap7
	PI = 16
	PJ = gj + -48
	ap9 = m.G0
	uY = ap9 - PI
	m.G0 = uY
	*(*int32)(unsafe.Add(a, uint32(uY)+12)) = PJ
	m.StepsLeft = b - 1
	PK = Fn5133(m, 8452102, PJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = uY + PI
	if PK == 0 {
		bZ = nj
		goto B
	}
	PL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	PM = *(*int32)(unsafe.Add(a, uint32(PL)))
	*(*int32)(unsafe.Add(a, uint32(PL))) = PK
	if PM == 0 {
		bZ = nj
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, PM)
	a = m.M
	b = m.StepsLeft
	bZ = nj
	goto B
a6:
	PH = ne
	ni = int32(int64(nh<<(uint(nf)%32)) | int64(ng))
	goto em
qh:
	PH = uV
	ni = PB<<21&266338304 | PC<<28 | Pz
	goto em
qe:
	ne = uS
	nf = 7
	ng = Pt
	nh = Pv
	goto a6
qf:
	ne = uT
	nf = 14
	ng = Pw
	nh = Py
	goto a6
qg:
	ne = uU
	nf = 21
	ng = Pz
	nh = PB
	goto a6
rZ:
	PN = j + 128
	aqa = *(*int32)(unsafe.Add(a, uint32(j)+136))
	if uint32(aqa) < uint32(nl) {
		goto r0
	}
r1:
	if ni == 0 {
		goto en
	}
	PO = 0
r2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aqc = Fn7422(m, c, j, gj+-16)
	a = m.M
	b = m.StepsLeft
	if aqc == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	af = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	aqd = 0
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = aqd
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = af + 20
	aqe = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(int32(1))))
	uZ = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	PP = *(*int32)(unsafe.Add(a, uint32(j)+32))
	PQ = *(*int32)(unsafe.Add(a, uint32(PP)+24))
	if uint32(PQ) <= uint32(uZ) {
		goto rW
	}
	aqf = *(*int32)(unsafe.Add(a, uint32(PP)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(aqf+uZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(aw)+44)) = nm
	if nm != 0 {
		goto r3
	}
r4:
	m.StepsLeft = b - 1
	aqi = Fn7349(m, af, gj+-20)
	a = m.M
	b = m.StepsLeft
	u0 = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	if u0 == 0 {
		goto eo
	}
	aqj = *(*int32)(unsafe.Add(a, uint32(u0)))
	cx = u0 - aqj
	PR = 1
	aqk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cx))), base.Ui32(PR)))
	if aqk != PR {
		goto eo
	}
	aql = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+4)))
	if aql == 1 {
		goto r5
	}
r6:
	PS = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if PS != 0 {
		goto r7
	}
r8:
	aqn = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if aqn != 0 {
		goto r9
	}
sa:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
eo:
	if aqi == 0 {
		goto sb
	}
	aqq = *(*int32)(unsafe.Add(a, uint32(j)+132))
	u1 = aqq + 1
	*(*int32)(unsafe.Add(a, uint32(j)+132)) = u1
	if u1 != 0 {
		goto sc
	}
	goto V
rX:
	if uint32(uX) < uint32(nk) {
		goto sd
	}
	nl = uX
se:
	if uint32(nl) < 1000001 {
		goto rZ
	}
	goto rY
sd:
	nl = 0
	goto se
bf:
	bZ = 0
	goto B
r0:
	m.StepsLeft = b - 1
	aqb = Fn7355(m, PN, nl-nk)
	a = m.M
	b = m.StepsLeft
	if aqb == 0 {
		goto bf
	}
	goto r1
sb:
	aqS = 0
	Qj = 1
	aqT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(Qj)))
	if aqT == Qj {
		goto sf
	}
sg:
	goto bf
en:
	aqJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+60)))
	if aqJ == 0 {
		goto t
	}
	aqK = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	aqL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aqM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aqN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aqK == aqL+aqM-aqN {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = 8497014
	Qf = gj + -32
	aqO = m.G0
	gl = aqO - 16
	m.G0 = gl
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = Qf
	m.StepsLeft = b - 1
	u8 = Fn5133(m, 8471808, Qf)
	a = m.M
	b = m.StepsLeft
	if u8 != 0 {
		goto si
	}
sj:
	m.G0 = gl + 16
	bZ = 0
	goto B
r3:
	aqg = *(*int32)(unsafe.Add(a, uint32(nm)))
	aqh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nm-aqg))), base.Ui32(int32(1))))
	goto r4
r5:
	aqm = 0
	*(*uint8)(unsafe.Add(a, uint32(cx)+4)) = uint8(aqm)
	m.StepsLeft = b - 1
	Fn3820(m, cx)
	a = m.M
	b = m.StepsLeft
	goto r6
r7:
	m.StepsLeft = b - 1
	Fn1062(m, PS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = 0
	goto r8
r9:
	bk = cx + 16
	PT = 0
sk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqo = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+15)))
	switch aqo - 1 {
	case 0:
		goto sl
	case 1:
		goto sm
	default:
	}
b1:
	P1 = PT + 1
	aqp = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(P1) < uint32(aqp) {
		bk = bk + 312
		PT = P1
		goto sk
	}
	goto sa
ep:
	m.StepsLeft = b - 1
	Fn1062(m, P0)
	a = m.M
	b = m.StepsLeft
	goto b1
sm:
	PW = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	if PW != 4 {
		goto sn
	}
so:
	PX = *(*int32)(unsafe.Add(a, uint32(bk)+48))
	if PX != bk+60 {
		goto sp
	}
sq:
	PY = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	if PY != bk+40 {
		goto sr
	}
ss:
	PZ = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if PZ == 16 {
		goto b1
	}
	P0 = PZ
	goto ep
sl:
	PU = *(*int32)(unsafe.Add(a, uint32(bk)+160))
	if PU != bk+176 {
		goto st
	}
su:
	PV = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if PV != bk+32 {
		P0 = PV
		goto ep
	}
	goto b1
st:
	m.StepsLeft = b - 1
	Fn1062(m, PU)
	a = m.M
	b = m.StepsLeft
	goto su
sn:
	m.StepsLeft = b - 1
	Fn1062(m, PW)
	a = m.M
	b = m.StepsLeft
	goto so
sp:
	m.StepsLeft = b - 1
	Fn1062(m, PX)
	a = m.M
	b = m.StepsLeft
	goto sq
sr:
	m.StepsLeft = b - 1
	Fn1062(m, PY)
	a = m.M
	b = m.StepsLeft
	goto ss
sc:
	aqr = *(*int32)(unsafe.Add(a, uint32(PN)))
	nn = 1
	u2 = 0
	aqs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(nn)))
	P2 = 12
	u3 = aqr + u1*P2
	*(*int32)(unsafe.Add(a, uint32(u3-8))) = af
	*(*int32)(unsafe.Add(a, uint32(u3-P2))) = u2
	aqt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(nn)))
	*(*uint8)(unsafe.Add(a, uint32(u3-4))) = uint8(u2)
	aqu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(nn)))
	if aqu == nn {
		goto sv
	}
sw:
	aqB = 0
	P8 = 1
	aqC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(P8)))
	if aqC == P8 {
		goto sx
	}
sy:
	Qe = PO + 1
	if Qe == ni {
		goto en
	}
	PO = Qe
	goto r2
sv:
	P3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if P3 != af+20 {
		goto sz
	}
sA:
	u4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if u4 == 0 {
		goto eq
	}
	aqv = *(*int32)(unsafe.Add(a, uint32(u4)))
	cy = u4 - aqv
	P4 = 1
	aqw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cy))), base.Ui32(P4)))
	if aqw != P4 {
		goto eq
	}
	aqx = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+4)))
	if aqx == 1 {
		goto sB
	}
sC:
	P5 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if P5 != 0 {
		goto sD
	}
sE:
	aqz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if aqz != 0 {
		goto sF
	}
sG:
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
eq:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto sw
sz:
	m.StepsLeft = b - 1
	Fn1062(m, P3)
	a = m.M
	b = m.StepsLeft
	goto sA
sB:
	aqy = 0
	*(*uint8)(unsafe.Add(a, uint32(cy)+4)) = uint8(aqy)
	m.StepsLeft = b - 1
	Fn3820(m, cy)
	a = m.M
	b = m.StepsLeft
	goto sC
sD:
	m.StepsLeft = b - 1
	Fn1062(m, P5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = 0
	goto sE
sF:
	u5 = cy + 16
	P6 = u2
sH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, u5)
	a = m.M
	b = m.StepsLeft
	P7 = P6 + 1
	aqA = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if uint32(P7) < uint32(aqA) {
		u5 = u5 + 312
		P6 = P7
		goto sH
	}
	goto sG
sx:
	P9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if P9 != af+20 {
		goto sI
	}
sJ:
	u6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if u6 == 0 {
		goto er
	}
	aqD = *(*int32)(unsafe.Add(a, uint32(u6)))
	cz = u6 - aqD
	Qa = 1
	aqE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cz))), base.Ui32(Qa)))
	if aqE != Qa {
		goto er
	}
	aqF = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+4)))
	if aqF == 1 {
		goto sK
	}
sL:
	Qb = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	if Qb != 0 {
		goto sM
	}
sN:
	aqH = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if aqH != 0 {
		goto sO
	}
sP:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
er:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto sy
sI:
	m.StepsLeft = b - 1
	Fn1062(m, P9)
	a = m.M
	b = m.StepsLeft
	goto sJ
sK:
	aqG = 0
	*(*uint8)(unsafe.Add(a, uint32(cz)+4)) = uint8(aqG)
	m.StepsLeft = b - 1
	Fn3820(m, cz)
	a = m.M
	b = m.StepsLeft
	goto sL
sM:
	m.StepsLeft = b - 1
	Fn1062(m, Qb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = 0
	goto sN
sO:
	u7 = cz + 16
	Qc = aqB
sQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, u7)
	a = m.M
	b = m.StepsLeft
	Qd = Qc + 1
	aqI = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if uint32(Qd) < uint32(aqI) {
		u7 = u7 + 312
		Qc = Qd
		goto sQ
	}
	goto sP
sh:
	bZ = 1
	goto B
si:
	aqP = *(*int32)(unsafe.Add(a, uint32(c)))
	aqQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aqR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = u8
	*(*int32)(unsafe.Add(a, uint32(gl))) = aqQ + aqR - aqP
	m.StepsLeft = b - 1
	Qg = Fn5132(m, 8452102, gl)
	a = m.M
	b = m.StepsLeft
	if Qg == 0 {
		goto es
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)))
	*(*int32)(unsafe.Add(a, uint32(Qh))) = Qg
	if Qi == 0 {
		goto es
	}
	m.StepsLeft = b - 1
	Fn1062(m, Qi)
	a = m.M
	b = m.StepsLeft
es:
	m.StepsLeft = b - 1
	Fn1062(m, u8)
	a = m.M
	b = m.StepsLeft
	goto sj
sf:
	Qk = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if Qk != af+20 {
		goto sR
	}
sS:
	u9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if u9 == 0 {
		goto et
	}
	aqU = *(*int32)(unsafe.Add(a, uint32(u9)))
	cA = u9 - aqU
	Ql = 1
	aqV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cA))), base.Ui32(Ql)))
	if aqV != Ql {
		goto et
	}
	aqW = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+4)))
	if aqW == 1 {
		goto sT
	}
sU:
	Qm = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if Qm != 0 {
		goto sV
	}
sW:
	aqY = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if aqY != 0 {
		goto sX
	}
sY:
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
et:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto sg
sR:
	m.StepsLeft = b - 1
	Fn1062(m, Qk)
	a = m.M
	b = m.StepsLeft
	goto sS
sT:
	aqX = 0
	*(*uint8)(unsafe.Add(a, uint32(cA)+4)) = uint8(aqX)
	m.StepsLeft = b - 1
	Fn3820(m, cA)
	a = m.M
	b = m.StepsLeft
	goto sU
sV:
	m.StepsLeft = b - 1
	Fn1062(m, Qm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 0
	goto sW
sX:
	va = cA + 16
	Qn = aqS
sZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, va)
	a = m.M
	b = m.StepsLeft
	Qo = Qn + 1
	aqZ = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if uint32(Qo) < uint32(aqZ) {
		va = va + 312
		Qn = Qo
		goto sZ
	}
	goto sY
qi:
	r = d
	s = 0
	goto a
qj:
	aP = 1
	goto q
eu:
	iW = 0
	nu = *(*int32)(unsafe.Add(a, uint32(j)+144))
	vh = nu + nt
	aq8 = base.B2i32(uint32(vh) < uint32(nu))
	if aq8 == iW {
		goto s0
	}
s1:
	aq9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ara = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 8442078
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = QF + ara - aq9
	vi = 16
	QG = n + vi
	arb = m.G0
	vj = arb - vi
	m.G0 = vj
	*(*int32)(unsafe.Add(a, uint32(vj)+12)) = QG
	m.StepsLeft = b - 1
	QH = Fn5133(m, 8452102, QG)
	a = m.M
	b = m.StepsLeft
	m.G0 = vj + vi
	if QH == 0 {
		aP = iW
		goto q
	}
	QI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)))
	*(*int32)(unsafe.Add(a, uint32(QI))) = QH
	if QJ == 0 {
		aP = iW
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, QJ)
	a = m.M
	b = m.StepsLeft
	aP = iW
	goto q
a7:
	QF = np
	nt = int32(int64(ns<<(uint(nq)%32)) | int64(nr))
	goto eu
qn:
	QF = vf
	nt = Qz<<21&266338304 | QA<<28 | Qx
	goto eu
qk:
	np = vc
	nq = 7
	nr = Qr
	ns = Qt
	goto a7
ql:
	np = vd
	nq = 14
	nr = Qu
	ns = Qw
	goto a7
qm:
	np = ve
	nq = 21
	nr = Qx
	ns = Qz
	goto a7
s2:
	QK = j + 140
	arc = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if uint32(nv) <= uint32(arc) {
		goto ev
	}
	m.StepsLeft = b - 1
	ard = Fn7356(m, QK, nv-nu)
	a = m.M
	b = m.StepsLeft
	if ard != 0 {
		goto ev
	}
	aP = iW
	goto q
s0:
	if uint32(vh) < uint32(nu) {
		goto s3
	}
	nv = vh
s4:
	if uint32(nv) < 1000001 {
		goto s2
	}
	goto s1
s3:
	nv = 0
	goto s4
ev:
	if nt != 0 {
		goto s5
	}
s6:
	arJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+164)))
	if arJ == 0 {
		goto t
	}
	arK = *(*int32)(unsafe.Add(a, uint32(n)+160))
	arL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	arM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	arN = *(*int32)(unsafe.Add(a, uint32(c)))
	if arK != arL+arM-arN {
		goto s7
	}
	aP = 1
	goto q
b2:
	m.StepsLeft = b - 1
	Fn1062(m, vC)
	a = m.M
	b = m.StepsLeft
	aP = 0
	goto q
S:
	aP = 0
	goto q
s7:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 8483554
	RC = n + 32
	arO = m.G0
	gp = arO - 16
	m.G0 = gp
	*(*int32)(unsafe.Add(a, uint32(gp)+12)) = RC
	m.StepsLeft = b - 1
	vB = Fn5133(m, 8471808, RC)
	a = m.M
	b = m.StepsLeft
	if vB != 0 {
		goto s8
	}
s9:
	m.G0 = gp + 16
	aP = 0
	goto q
ew:
	RB = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if RB != 1 {
		goto ta
	}
tb:
	aP = 0
	goto q
s5:
	QL = n + 112
	ex = n + 104
	ds = n + 88 | 4
	QM = nt
tc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	are = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(are)
	*(*int64)(unsafe.Add(a, uint32(n)+136)) = 510
	arf = *(*int32)(unsafe.Add(a, uint32(j+32)))
	iX = n + 136
	arg = m.G0
	b1 = arg - 32
	m.G0 = b1
	QN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if QN == vk {
		goto td
	}
	iY = 1
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(vk))))
	QR = vk + iY
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = QR
	pO = base.I64_extend_i32_u(vl)
	switch vl - 99 {
	case 0, 1:
		goto te
	default:
	case 6, 17:
		goto tf
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto tg
	case 12, 13:
		goto th
	case 25, 26, 27, 28:
		goto ti
	}
	arj = *(*int32)(unsafe.Add(a, uint32(c)))
	ark = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = ark + QR - arj
	nx = 0
	m.StepsLeft = b - 1
	QS = Fn5132(m, 8452102, b1+16)
	a = m.M
	b = m.StepsLeft
	if QS == nx {
		bx = nx
		goto y
	}
	QT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QU = *(*int32)(unsafe.Add(a, uint32(QT)))
	*(*int32)(unsafe.Add(a, uint32(QT))) = QS
	if QU == 0 {
		bx = nx
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, QU)
	a = m.M
	b = m.StepsLeft
	bx = nx
y:
	m.G0 = b1 + 32
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx == 0 {
		goto tj
	}
	aro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iZ != aro {
		goto tk
	}
	ars = *(*int32)(unsafe.Add(a, uint32(c)))
	art = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = 8443968
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = iZ + art - ars
	Q6 = n + 48
	aru = m.G0
	Q7 = 16
	vp = aru - Q7
	m.G0 = vp
	*(*int32)(unsafe.Add(a, uint32(vp)+12)) = Q6
	m.StepsLeft = b - 1
	Q8 = Fn5133(m, 8452102, Q6)
	a = m.M
	b = m.StepsLeft
	m.G0 = vp + Q7
	if Q8 == 0 {
		goto S
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)))
	*(*int32)(unsafe.Add(a, uint32(Q9))) = Q8
	if Ra != 0 {
		vC = Ra
		goto b2
	}
	goto S
td:
	arh = *(*int32)(unsafe.Add(a, uint32(c)))
	ari = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(b1))) = ari + QN - arh
	nw = 0
	m.StepsLeft = b - 1
	QO = Fn5132(m, 8452102, b1)
	a = m.M
	b = m.StepsLeft
	if QO == nw {
		bx = nw
		goto y
	}
	QP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)))
	*(*int32)(unsafe.Add(a, uint32(QP))) = QO
	if QQ == 0 {
		bx = nw
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, QQ)
	a = m.M
	b = m.StepsLeft
	bx = nw
	goto y
ti:
	*(*int64)(unsafe.Add(a, uint32(iX))) = pO << 1
	bx = iY
	goto y
tg:
	afF = 1
	*(*int64)(unsafe.Add(a, uint32(iX))) = pO<<(uint(afF)%64) | afF
	bx = iY
	goto y
te:
	*(*int64)(unsafe.Add(a, uint32(b1)+24)) = 510
	m.StepsLeft = b - 1
	vm = Fn7080(m, c, arf, base.B2i32(vl == 99), b1+24)
	a = m.M
	b = m.StepsLeft
	if vm == 0 {
		bx = vm
		goto y
	}
	az8 = *(*int64)(unsafe.Add(a, uint32(b1)+24))
	*(*int64)(unsafe.Add(a, uint32(iX))) = az8
	bx = vm
	goto y
tf:
	afE = 1
	*(*int64)(unsafe.Add(a, uint32(iX))) = pO<<(uint(afE)%64) | afE
	bx = iY
	goto y
th:
	afD = 1
	*(*int64)(unsafe.Add(a, uint32(iX))) = pO<<(uint(afD)%64) | afD
	bx = iY
	goto y
tj:
	arl = *(*int32)(unsafe.Add(a, uint32(c)))
	arm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = 8507747
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = iZ + arm - arl
	QV = n + 80
	arn = m.G0
	QW = 16
	vn = arn - QW
	m.G0 = vn
	*(*int32)(unsafe.Add(a, uint32(vn)+12)) = QV
	m.StepsLeft = b - 1
	QX = Fn5133(m, 8452102, QV)
	a = m.M
	b = m.StepsLeft
	m.G0 = vn + QW
	if QX == 0 {
		goto S
	}
	QY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)))
	*(*int32)(unsafe.Add(a, uint32(QY))) = QX
	if QZ == 0 {
		goto S
	}
	vC = QZ
	goto b2
tl:
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(Q0)
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(QL))) = eO
	*(*int64)(unsafe.Add(a, uint32(QL)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(n)+96)) = eO
	*(*int64)(unsafe.Add(a, uint32(n)+88)) = 4294967296
	afG = 510
	*(*int64)(unsafe.Add(a, uint32(n)+104)) = afG
	*(*int64)(unsafe.Add(a, uint32(n)+128)) = afG
	jL = *(*int64)(unsafe.Add(a, uint32(n)+136))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = jL
	*(*int64)(unsafe.Add(a, uint32(n)+168)) = jL
	*(*int64)(unsafe.Add(a, uint32(n)+200)) = eO
	*(*int64)(unsafe.Add(a, uint32(n)+192)) = eO
	*(*int64)(unsafe.Add(a, uint32(n)+184)) = eO
	*(*int64)(unsafe.Add(a, uint32(n)+176)) = eO
	m.StepsLeft = b - 1
	arv = Fn7150(m, c, j, n+56, n+176)
	a = m.M
	b = m.StepsLeft
	if arv == 0 {
		goto ew
	}
	arw = *(*int32)(unsafe.Add(a, uint32(n)+100))
	arx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gn = arx - ny
	Rb = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if uint32(arw) < uint32(gn+Rb) {
		goto tm
	}
	Rj = Rb
tn:
	if gn != 0 {
		goto to
	}
tp:
	*(*int64)(unsafe.Add(a, uint32(n)+128)) = jL
	arA = *(*int32)(unsafe.Add(a, uint32(n)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = arA + gn
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+200)))
	if Rk != 0 {
		goto tq
	}
	Rl = 2
tr:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = Rl
	arB = *(*int32)(unsafe.Add(a, uint32(j)+144))
	vz = arB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = vz
	if vz == 0 {
		goto V
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+144)))
	arC = *(*int32)(unsafe.Add(a, uint32(QK)))
	Rn = 72
	by = arC + vz*Rn
	Ro = by - 56
	*(*int64)(unsafe.Add(a, uint32(Ro))) = 0
	Rp = by - Rn
	if Rm != 0 {
		goto ts
	}
	Rq = 1
tt:
	if Rk != 0 {
		goto tu
	}
	Rr = 2
tv:
	*(*int32)(unsafe.Add(a, uint32(Rp))) = Rr
	Rs = by - 40
	afH = 0
	*(*int64)(unsafe.Add(a, uint32(Rs))) = afH
	i1 = by - 48
	afI = 510
	*(*int64)(unsafe.Add(a, uint32(i1))) = afI
	Rt = by + -64
	*(*int64)(unsafe.Add(a, uint32(Rt))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(Rs)+8)) = afH
	vA = 0
	*(*int32)(unsafe.Add(a, uint32(by-8))) = vA
	Ru = by - 12
	*(*uint16)(unsafe.Add(a, uint32(Ru))) = uint16(vA)
	Rv = by - 16
	*(*int32)(unsafe.Add(a, uint32(Rv))) = vA
	*(*int64)(unsafe.Add(a, uint32(by-24))) = afI
	arD = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(Rt))) = arD
	arE = *(*int32)(unsafe.Add(a, uint32(n)+96))
	*(*int32)(unsafe.Add(a, uint32(Ro))) = arE
	arF = *(*int32)(unsafe.Add(a, uint32(n)+100))
	*(*int32)(unsafe.Add(a, uint32(by-52))) = arF
	Rw = by - 60
	Rx = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if Rx == 1 {
		goto tw
	}
	*(*int32)(unsafe.Add(a, uint32(Rw))) = Rx
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+92)) = 1
ex:
	aAb = *(*int64)(unsafe.Add(a, uint32(ex)+24))
	*(*int64)(unsafe.Add(a, uint32(i1)+24)) = aAb
	aAc = *(*int64)(unsafe.Add(a, uint32(ex)+16))
	*(*int64)(unsafe.Add(a, uint32(i1)+16)) = aAc
	aAd = *(*int64)(unsafe.Add(a, uint32(ex)+8))
	*(*int64)(unsafe.Add(a, uint32(i1)+8)) = aAd
	aAe = *(*int64)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(i1))) = aAe
	arH = *(*int32)(unsafe.Add(a, uint32(Rp)))
	if arH == 2 {
		goto tx
	}
ty:
	Rz = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if Rz != 1 {
		goto tz
	}
tA:
	RA = QM - 1
	if RA != 0 {
		QM = RA
		goto tc
	}
	goto s6
tk:
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	ny = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ny
	if uint32(Q0) < 2 {
		goto tl
	}
	arp = *(*int32)(unsafe.Add(a, uint32(c)))
	arq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 8443932
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = arq + ny - arp
	Q1 = n - -64
	arr = m.G0
	Q2 = 16
	vo = arr - Q2
	m.G0 = vo
	*(*int32)(unsafe.Add(a, uint32(vo)+12)) = Q1
	m.StepsLeft = b - 1
	Q3 = Fn5133(m, 8452102, Q1)
	a = m.M
	b = m.StepsLeft
	m.G0 = vo + Q2
	if Q3 == 0 {
		goto S
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)))
	*(*int32)(unsafe.Add(a, uint32(Q4))) = Q3
	if Q5 != 0 {
		vC = Q5
		goto b2
	}
	goto S
tm:
	Rc = 1
	if gn != Rc {
		goto tB
	}
	vs = *(*int32)(unsafe.Add(a, uint32(ds)))
	if vs == 1 {
		vx = Rc
		goto ey
	}
	vt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if vt == 0 {
		goto tC
	}
	if 1073741823 < uint32(vt) {
		goto tD
	}
	vu = 1
	vv = vt << (uint(vu) % 32)
	vw = vs
	nz = vv | base.B2i32(vv != vu<<(uint(0-base.I32_clz(vv-vu))%32))
ez:
	m.StepsLeft = b - 1
	Rg = Fn1064(m, vw, nz)
	a = m.M
	b = m.StepsLeft
	if Rg == 0 {
		goto tE
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = nz
	*(*int32)(unsafe.Add(a, uint32(ds))) = Rg
	Rh = 1
tF:
	i0 = Rh
bg:
	if i0 == 0 {
		goto ew
	}
	ary = *(*int32)(unsafe.Add(a, uint32(n)+96))
	Rj = ary
	goto tn
ey:
	m.StepsLeft = b - 1
	vy = Fn1061(m, vx)
	a = m.M
	b = m.StepsLeft
	if vy == 0 {
		goto tG
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if Ri != 0 {
		goto tH
	}
tI:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = vx
	*(*int32)(unsafe.Add(a, uint32(ds))) = vy
	i0 = 1
	goto bg
tB:
	Rd = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	vq = Rd + gn
	if base.B2i32(uint32(vq) < uint32(Rd))|base.B2i32(1073741823 < uint32(vq)) != 0 {
		Rh = 0
		goto tF
	}
	vr = 1
	Re = vr << (uint(0-base.I32_clz(vq-vr)) % 32)
	Rf = *(*int32)(unsafe.Add(a, uint32(ds)))
	if Rf != vr {
		vw = Rf
		nz = Re
		goto ez
	}
	vx = Re
	goto ey
tC:
	vw = vs
	nz = 1
	goto ez
tD:
	i0 = 0
	goto bg
tE:
	i0 = 0
	goto bg
tG:
	i0 = 0
	goto bg
tH:
	base.MemoryCopy(m, vy, int32(1), Ri)
	goto tI
to:
	arz = *(*int32)(unsafe.Add(a, uint32(n)+92))
	base.MemoryCopy(m, arz+Rj, ny, gn)
	goto tp
tq:
	*(*int64)(unsafe.Add(a, uint32(ex))) = jL
	az9 = *(*int64)(unsafe.Add(a, uint32(n)+184))
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = az9
	aAa = *(*int64)(unsafe.Add(a, uint32(n)+192))
	*(*int64)(unsafe.Add(a, uint32(ex)+16)) = aAa
	*(*int64)(unsafe.Add(a, uint32(n)+176)) = jL
	Rl = 1
	goto tr
ts:
	Rq = 2
	goto tt
tu:
	Rr = Rq
	goto tv
tw:
	*(*int32)(unsafe.Add(a, uint32(Rw))) = 1
	Ry = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if Ry == 0 {
		goto ex
	}
	arG = *(*int32)(unsafe.Add(a, uint32(n)+92))
	base.MemoryCopy(m, int32(1), arG, Ry)
	goto ex
tx:
	arI = 0
	*(*uint8)(unsafe.Add(a, uint32(by-11))) = uint8(arI)
	*(*uint8)(unsafe.Add(a, uint32(Ru))) = uint8(Rm)
	*(*int32)(unsafe.Add(a, uint32(Rv))) = -1
	goto ty
tz:
	m.StepsLeft = b - 1
	Fn1062(m, Rz)
	a = m.M
	b = m.StepsLeft
	goto tA
ta:
	m.StepsLeft = b - 1
	Fn1062(m, RB)
	a = m.M
	b = m.StepsLeft
	goto tb
s8:
	arP = *(*int32)(unsafe.Add(a, uint32(c)))
	arQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	arR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = vB
	*(*int32)(unsafe.Add(a, uint32(gp))) = arQ + arR - arP
	m.StepsLeft = b - 1
	RD = Fn5132(m, 8452102, gp)
	a = m.M
	b = m.StepsLeft
	if RD == 0 {
		goto eA
	}
	RE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	RF = *(*int32)(unsafe.Add(a, uint32(RE)))
	*(*int32)(unsafe.Add(a, uint32(RE))) = RD
	if RF == 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	Fn1062(m, RF)
	a = m.M
	b = m.StepsLeft
eA:
	m.StepsLeft = b - 1
	Fn1062(m, vB)
	a = m.M
	b = m.StepsLeft
	goto s9
qo:
	r = d
	s = 0
	goto a
qp:
	e = c
	o = j
	cJ = aj
	n9 = i
	ak = d
	oa = 1
	goto bV
eB:
	at3 = *(*int32)(unsafe.Add(a, uint32(i)+124))
	at4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if at3 == at4+VX-at5 {
		goto tJ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 8408751
	VY = i + 32
	at6 = m.G0
	gD = at6 - 16
	m.G0 = gD
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = VY
	m.StepsLeft = b - 1
	w8 = Fn5133(m, 8471808, VY)
	a = m.M
	b = m.StepsLeft
	if w8 != 0 {
		goto tK
	}
tL:
	m.G0 = gD + 16
	cE = c
	cF = j
	cG = aj
	b4 = i
	cH = d
	cI = 0
	goto G
tM:
	R0 = cC
tN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R1 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = R1
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = 1
	m.StepsLeft = b - 1
	ar1 = Fn7416(m, c, i+132)
	a = m.M
	b = m.StepsLeft
	if ar1 == R1 {
		goto tO
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if R7 != 0 {
		goto tP
	}
	ey = 1
tQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+136))
	R8 = b3 & -4
	if R8 == 0 {
		goto tR
	}
	Sa = R8 - 1
	Sb = int32(uint32(Sa) >> 2)
	if Sb == 0 {
		goto tS
	}
	Sd = 1
	Se = Sb + Sd
	Sf = 0
	vP = Sf
	Sg = Se & 2147483646
	Sh = Sf
tT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Si = vP + ey
	ar6 = *(*int32)(unsafe.Add(a, uint32(Si+4)))
	ar7 = *(*int32)(unsafe.Add(a, uint32(Si)))
	Sj = 5
	Sk = -1640531527
	vQ = (ar6 ^ base.I32_rotl((ar7^base.I32_rotl(Sh, Sj))*Sk, Sj)) * Sk
	Sl = vP + 8
	Sm = Sg - 2
	if Sm != 0 {
		vP = Sl
		Sg = Sm
		Sh = vQ
		goto tT
	}
	if Se&Sd == 0 {
		Sp = vQ
		goto tU
	}
	Sn = Sl
	So = vQ
tV:
	ar8 = *(*int32)(unsafe.Add(a, uint32(Sn+ey)))
	Sp = (ar8 ^ base.I32_rotl(So, int32(5))) * -1640531527
tU:
	nF = Sp
	gr = Sa&-4 + 4
tW:
	if uint32(b3) <= uint32(gr) {
		vT = nF
		goto eC
	}
	Sq = 1
	Sr = gr + Sq
	if (b3-gr)&Sq != 0 {
		goto tX
	}
	vR = gr
	vS = nF
tY:
	if Sr == b3 {
		vT = vS
		goto eC
	}
	nG = vR + ey
	Ss = b3 - vR
	St = vS
tZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	asa = int32(*(*uint8)(unsafe.Add(a, uint32(nG+1))))
	asb = int32(*(*uint8)(unsafe.Add(a, uint32(nG))))
	Su = 5
	Sv = -1640531527
	Sw = (asa ^ base.I32_rotl((asb^base.I32_rotl(St, Su))*Sv, Su)) * Sv
	Sx = 2
	Sy = Ss - Sx
	if Sy != 0 {
		nG = nG + Sx
		Ss = Sy
		St = Sw
		goto tZ
	}
	vT = Sw
eC:
	Sz = -2
	SA = vT * -1640531527
	if uint32(SA) <= 1 {
		goto t0
	}
	aQ = SA & Sz
t1:
	nH = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if nH != 0 {
		goto t2
	}
	wh = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if aQ == 0 {
		goto t3
	}
	if wh != 0 {
		goto t4
	}
	SY = 1
t5:
	asf = *(*int32)(unsafe.Add(a, uint32(i)+136))
	wl = asf
	wm = SY
t6:
	asl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	m.StepsLeft = b - 1
	asm = Fn2608(m, i+96, int32(1)<<(uint(32-asl)%32))
	a = m.M
	b = m.StepsLeft
	if asm == 2 {
		goto t7
	}
	S4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	S5 = 32 - S4
	S6 = int32(1) << (uint(S5) % 32)
	i3 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	wn = int32(uint32(aQ) >> (uint(S4) % 32))
	S7 = 2
	wo = i3 + wn<<(uint(S7)%32)
	S8 = *(*int32)(unsafe.Add(a, uint32(wo)))
	if uint32(S8) < uint32(S7) {
		goto t8
	}
	Ta = -1
	Tb = wo
	Tc = S8
	Td = wn
	wp = 1
t9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wq = 1
	*(*int32)(unsafe.Add(a, uint32(Tb))) = Tc | wq
	wr = (Td + wp) & int32(int64(Ta<<(uint(S5)%32))^int64(Ta))
	ws = i3 + wr<<2
	Te = *(*int32)(unsafe.Add(a, uint32(ws)))
	if uint32(wq) < uint32(Te) {
		Tb = ws
		Tc = Te
		Td = wr
		wp = wp + wq
		goto t9
	}
	gu = ws
	gv = wl
	ez = i3 + S6<<2 + wr<<3
	gw = aQ
	gx = wm
ax:
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(ez))) = gv
	ass = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = ass + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == p {
		goto ua
	}
	asw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	eA = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eA
	switch asw {
	case 0:
		goto ub
	case 1:
		goto uc
	case 2:
		goto ud
	case 3:
		goto ue
	case 4:
		goto uf
	default:
	}
	asM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	asN = *(*int32)(unsafe.Add(a, uint32(c)))
	asO = m.G0
	ja = asO - 16
	m.G0 = ja
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = 8523013
	*(*int32)(unsafe.Add(a, uint32(ja))) = asM + eA - asN
	m.StepsLeft = b - 1
	US = Fn5132(m, 8452102, ja)
	a = m.M
	b = m.StepsLeft
	if US == 0 {
		goto eD
	}
	UT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	UU = *(*int32)(unsafe.Add(a, uint32(UT)))
	*(*int32)(unsafe.Add(a, uint32(UT))) = US
	if UU == 0 {
		goto eD
	}
	m.StepsLeft = b - 1
	Fn1062(m, UU)
	a = m.M
	b = m.StepsLeft
eD:
	m.G0 = ja + 16
	ac = 0
c:
	at0 = *(*int32)(unsafe.Add(a, uint32(i)+132))
	w7 = ac
	n8 = at0
eE:
	if n8 != 1 {
		goto ug
	}
uh:
	if w7 != 0 {
		goto ui
	}
	cE = c
	cF = j
	cG = aj
	b4 = i
	cH = d
	cI = 0
	goto G
eF:
	if uint32(nE) <= 1000000 {
		goto uj
	}
	arY = *(*int32)(unsafe.Add(a, uint32(c)))
	arZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 8431815
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = arZ + vJ - arY
	vK = 0
	vL = 16
	RW = i + vL
	ar0 = m.G0
	vM = ar0 - vL
	m.G0 = vM
	*(*int32)(unsafe.Add(a, uint32(vM)+12)) = RW
	m.StepsLeft = b - 1
	RX = Fn5133(m, 8452102, RW)
	a = m.M
	b = m.StepsLeft
	m.G0 = vM + vL
	if RX == 0 {
		cE = c
		cF = j
		cG = aj
		b4 = i
		cH = d
		cI = vK
		goto G
	}
	RY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)))
	*(*int32)(unsafe.Add(a, uint32(RY))) = RX
	if RZ == 0 {
		cE = c
		cF = j
		cG = aj
		b4 = i
		cH = d
		cI = vK
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, RZ)
	a = m.M
	b = m.StepsLeft
	cE = c
	cF = j
	cG = aj
	b4 = i
	cH = d
	cI = vK
	goto G
a8:
	vJ = nB
	nE = int32(int64(nD<<(uint(nC)%32)) | int64(nA))
	goto eF
qt:
	vJ = vH
	nE = RQ<<21&266338304 | RR<<28 | RO
	goto eF
qq:
	nA = RI
	nB = vE
	nC = 7
	nD = RK
	goto a8
qr:
	nA = RL
	nB = vF
	nC = 14
	nD = RN
	goto a8
qs:
	nA = RO
	nB = vG
	nC = 21
	nD = RQ
	goto a8
uj:
	if nE == 0 {
		VX = vJ
		goto eB
	}
	I = aj + 24
	goto tM
uk:
	at1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+128)))
	if at1 == 0 {
		goto t
	}
	at2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	VX = at2
	goto eB
tO:
	ar2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ar3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = 8511403
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = ar3 + ar4 - ar2
	vN = 0
	R2 = i + 80
	ar5 = m.G0
	R3 = 16
	vO = ar5 - R3
	m.G0 = vO
	*(*int32)(unsafe.Add(a, uint32(vO)+12)) = R2
	m.StepsLeft = b - 1
	R4 = Fn5133(m, 8452102, R2)
	a = m.M
	b = m.StepsLeft
	m.G0 = vO + R3
	if R4 == 0 {
		ac = vN
		goto c
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)))
	*(*int32)(unsafe.Add(a, uint32(R5))) = R4
	if R6 == 0 {
		ac = vN
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, R6)
	a = m.M
	b = m.StepsLeft
	ac = vN
	goto c
tP:
	ey = R7
	goto tQ
tR:
	R9 = 0
	nF = R9
	gr = R9
	goto tW
tS:
	Sc = 0
	Sn = Sc
	So = Sc
	goto tV
tX:
	ar9 = int32(*(*uint8)(unsafe.Add(a, uint32(gr+ey))))
	vR = Sr
	vS = (ar9 ^ base.I32_rotl(nF, int32(5))) * -1640531527
	goto tY
t0:
	aQ = Sz
	goto t1
ul:
	asn = *(*int32)(unsafe.Add(a, uint32(nI)))
	if asn == 1 {
		goto um
	}
	Tg = *(*int32)(unsafe.Add(a, uint32(i)+112))
	asp = *(*int32)(unsafe.Add(a, uint32(i)+108))
	asq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	wt = 32 - asq
	if uint32(Tg+asp) < uint32(int32(uint32(int32(3)<<(uint(wt)%32))>>2)) {
		gu = nI
		gv = i2
		ez = nJ
		gw = aQ
		gx = gt
		goto ax
	}
	Th = 2
	Ti = int32(1) << (uint(wt) % 32)
	if uint32(Tg) < uint32(int32(uint32(Ti)>>(uint(Th)%32))) {
		goto un
	}
	Tj = Ti
uo:
	m.StepsLeft = b - 1
	asr = Fn2608(m, i+96, Tj)
	a = m.M
	b = m.StepsLeft
	if asr == 2 {
		goto up
	}
	Tk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	Tl = 32 - Tk
	Tm = int32(1) << (uint(Tl) % 32)
	i4 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	wu = int32(uint32(aQ) >> (uint(Tk) % 32))
	Tn = 2
	wv = i4 + wu<<(uint(Tn)%32)
	To = *(*int32)(unsafe.Add(a, uint32(wv)))
	if uint32(To) < uint32(Tn) {
		goto uq
	}
	Tq = -1
	Tr = wv
	Ts = To
	Tt = wu
	ww = 1
ur:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = 1
	*(*int32)(unsafe.Add(a, uint32(Tr))) = Ts | wx
	wy = (Tt + ww) & int32(int64(Tq<<(uint(Tl)%32))^int64(Tq))
	wz = i4 + wy<<2
	Tu = *(*int32)(unsafe.Add(a, uint32(wz)))
	if uint32(wx) < uint32(Tu) {
		Tr = wz
		Ts = Tu
		Tt = wy
		ww = ww + wx
		goto ur
	}
	gu = wz
	gv = i2
	ez = i4 + Tm<<2 + wy<<3
	gw = aQ
	gx = gt
	goto ax
b3:
	nI = base.I32_wrap_i64(int64(uint64(pR) >> 32))
	nJ = base.I32_wrap_i64(pR)
	if nJ == 0 {
		goto eG
	}
	asg = *(*int32)(unsafe.Add(a, uint32(nI)))
	if uint32(asg) < 2 {
		goto eG
	}
	ash = *(*int32)(unsafe.Add(a, uint32(c)))
	asi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	asj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 8408724
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = asi + asj - ash
	wi = 0
	SZ = i - -64
	ask = m.G0
	S0 = 16
	wj = ask - S0
	m.G0 = wj
	*(*int32)(unsafe.Add(a, uint32(wj)+12)) = SZ
	m.StepsLeft = b - 1
	S1 = Fn5133(m, 8452102, SZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = wj + S0
	if S1 == 0 {
		ac = wi
		goto c
	}
	S2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S3 = *(*int32)(unsafe.Add(a, uint32(S2)))
	*(*int32)(unsafe.Add(a, uint32(S2))) = S1
	if S3 == 0 {
		ac = wi
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, S3)
	a = m.M
	b = m.StepsLeft
	ac = wi
	goto c
t2:
	afJ = *(*int64)(unsafe.Add(a, uint32(i)+96))
	SB = base.I32_wrap_i64(afJ) & 255
	vU = int32(uint32(aQ) >> (uint(SB) % 32))
	SC = 2
	vV = nH + vU<<(uint(SC)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = vV
	SD = 32 - SB
	vW = nH + int32(1)<<(uint(SD)%32)<<(uint(SC)%32) + vU<<3
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(vV)))
	if vX == 0 {
		goto us
	}
	if vX&-2 != aQ {
		goto b4
	}
	asc = *(*int32)(unsafe.Add(a, uint32(vW)))
	if asc != b3 {
		goto b4
	}
	SE = *(*int32)(unsafe.Add(a, uint32(vW)+4))
	if SE != 0 {
		goto ut
	}
	SF = 1
uu:
	vY = 0
	if b3 == vY {
		v2 = vY
		goto eH
	}
	vZ = SF
	v0 = ey
	SG = b3
uv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(vZ))))
	SI = int32(*(*uint8)(unsafe.Add(a, uint32(v0))))
	if SH == SI {
		goto uw
	}
	v2 = SH - SI
eH:
	if v2 != 0 {
		goto b4
	}
	aAg = *(*int64)(unsafe.Add(a, uint32(i)+152))
	pR = aAg
	goto b3
us:
	aAf = *(*int64)(unsafe.Add(a, uint32(i)+152))
	pR = aAf
	goto b3
b4:
	SK = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+144)) = uint8(SK)
	SL = -1
	aAh = *(*int64)(unsafe.Add(a, uint32(i)+144))
	SM = vU
	SN = vV
	v3 = vX
	SO = SK
	v4 = 1
	v5 = nH
	Ab = afJ
	Ac = aAh
ux:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SP = i + 144
	if SO != 0 {
		gs = v5
		v6 = SP
		pP = Ab
		pQ = Ac
		v7 = 1
		goto eI
	}
	if v3 == 1 {
		goto uy
	}
	*(*int32)(unsafe.Add(a, uint32(SN))) = v3 | 1
	aAj = *(*int64)(unsafe.Add(a, uint32(i)+96))
	asd = *(*int32)(unsafe.Add(a, uint32(i)+104))
	gs = asd
	v6 = i + 152
	pP = aAj
	pQ = Ac
	v7 = 0
eI:
	v8 = (SM + v4) & int32(int64(SL<<(uint(SD)%32))^int64(SL))
	v9 = gs + v8<<2
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = v9
	if gs != 0 {
		goto uz
	}
	SQ = 0
uA:
	wa = gs + SQ<<2 + v8<<3
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = wa
	wb = *(*int32)(unsafe.Add(a, uint32(v9)))
	if wb != 0 {
		goto uB
	}
	SX = v6
uC:
	*(*int64)(unsafe.Add(a, uint32(i)+144)) = pQ
	aAk = *(*int64)(unsafe.Add(a, uint32(SX)))
	pR = aAk
	goto b3
ut:
	SF = SE
	goto uu
uw:
	v1 = 1
	SJ = SG - v1
	if SJ != 0 {
		vZ = vZ + v1
		v0 = v0 + v1
		SG = SJ
		goto uv
	}
	v2 = vY
	goto eH
uy:
	aAi = *(*int64)(unsafe.Add(a, uint32(i)+152))
	gs = v5
	v6 = SP
	pP = Ab
	pQ = aAi
	v7 = 1
	goto eI
uz:
	SQ = int32(1) << (uint(32-base.I32_wrap_i64(pP)&255) % 32)
	goto uA
b5:
	SM = v8
	SN = v9
	v3 = wb
	SO = v7
	v4 = v4 + 1
	v5 = gs
	Ab = pP
	Ac = pQ
	goto ux
uB:
	if wb&-2 != aQ {
		goto b5
	}
	ase = *(*int32)(unsafe.Add(a, uint32(wa)))
	if ase != b3 {
		goto b5
	}
	SR = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	if SR != 0 {
		goto uD
	}
	SS = 1
uE:
	wc = 0
	if b3 == wc {
		wg = wc
		goto eJ
	}
	wd = SS
	we = ey
	ST = b3
uF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(wd))))
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(we))))
	if SU == SV {
		goto uG
	}
	wg = SU - SV
eJ:
	if wg != 0 {
		goto b5
	}
	SX = i + 152
	goto uC
uD:
	SS = SR
	goto uE
uG:
	wf = 1
	SW = ST - wf
	if SW != 0 {
		wd = wd + wf
		we = we + wf
		ST = SW
		goto uF
	}
	wg = wc
	goto eJ
t3:
	w7 = 0
	n8 = wh
	goto eE
t4:
	SY = wh
	goto t5
eG:
	wk = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if aQ == 0 {
		goto uH
	}
	if wk != 0 {
		goto uI
	}
	gt = 1
uJ:
	i2 = *(*int32)(unsafe.Add(a, uint32(i)+136))
	if nJ != 0 {
		goto ul
	}
	wl = i2
	wm = gt
	goto t6
uH:
	w7 = 0
	n8 = wk
	goto eE
uI:
	gt = wk
	goto uJ
t7:
	ac = 0
	goto c
t8:
	if i3 != 0 {
		goto uK
	}
	S9 = 0
uL:
	gu = wo
	gv = wl
	ez = i3 + S9<<2 + wn<<3
	gw = aQ
	gx = wm
	goto ax
uK:
	S9 = S6
	goto uL
um:
	aso = *(*int32)(unsafe.Add(a, uint32(i)+112))
	Tf = 1
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = aso - Tf
	gu = nI
	gv = i2
	ez = nJ
	gw = aQ | Tf
	gx = gt
	goto ax
un:
	Tj = Th << (uint(wt) % 32)
	goto uo
up:
	ac = 0
	goto c
uq:
	if i4 != 0 {
		goto uM
	}
	Tp = 0
uN:
	gu = wv
	gv = i2
	ez = i4 + Tp<<2 + wu<<3
	gw = aQ
	gx = gt
	goto ax
uM:
	Tp = Tm
	goto uN
ua:
	ast = *(*int32)(unsafe.Add(a, uint32(c)))
	asu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 8523036
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = q + asu - ast
	wA = 0
	Tv = i + 48
	asv = m.G0
	Tw = 16
	wB = asv - Tw
	m.G0 = wB
	*(*int32)(unsafe.Add(a, uint32(wB)+12)) = Tv
	m.StepsLeft = b - 1
	Tx = Fn5133(m, 8452102, Tv)
	a = m.M
	b = m.StepsLeft
	m.G0 = wB + Tw
	if Tx == 0 {
		ac = wA
		goto c
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)))
	*(*int32)(unsafe.Add(a, uint32(Ty))) = Tx
	if Tz == 0 {
		ac = wA
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, Tz)
	a = m.M
	b = m.StepsLeft
	ac = wA
	goto c
eK:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = n7
	atL = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(atL) <= uint32(n7) {
		goto uO
	}
	atP = *(*int32)(unsafe.Add(a, uint32(j)+36))
	VN = atP + n7<<2
	atQ = *(*int32)(unsafe.Add(a, uint32(VN)))
	*(*int32)(unsafe.Add(a, uint32(VN))) = atQ | 117440512
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = 0
	eF = i + 132
	VO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	atR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if VO == atR {
		goto uP
	}
	VP = VO
uQ:
	w6 = VP + 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w6
	if w6 != 0 {
		goto uR
	}
	VU = 0
	m.StepsLeft = b - 1
	Fn10874(m, VU, VU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	VJ = n3
	n7 = int32(int64(n4<<(uint(n6)%32)) | int64(n5))
	goto eK
eL:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = n2
	atx = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if uint32(atx) <= uint32(n2) {
		goto uS
	}
	atB = *(*int32)(unsafe.Add(a, uint32(j)+48))
	VA = 1
	*(*uint8)(unsafe.Add(a, uint32(atB+n2*112)+49)) = uint8(VA)
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = VA
	eE = i + 132
	VB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	atC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if VB == atC {
		goto uT
	}
	VC = VB
uU:
	w5 = VC + 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w5
	if w5 != 0 {
		goto uV
	}
	VH = 0
	m.StepsLeft = b - 1
	Fn10874(m, VH, VH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Vw = nY
	n2 = int32(int64(nZ<<(uint(n1)%32)) | int64(n0))
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = w3
	atk = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if uint32(atk) <= uint32(w3) {
		goto uW
	}
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = 2
	eD = i + 132
	Vo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ato = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if Vo == ato {
		goto uX
	}
	Vp = Vo
uY:
	w4 = Vp + 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w4
	if w4 != 0 {
		goto uZ
	}
	Vu = 0
	m.StepsLeft = b - 1
	Fn10874(m, Vu, Vu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Vk = nU
	w3 = int32(int64(nV<<(uint(nX)%32)) | int64(nW))
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = nT
	as4 = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if uint32(as4) <= uint32(nT) {
		goto u0
	}
	as8 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	Vb = as8 + nT*72
	as9 = *(*int32)(unsafe.Add(a, uint32(Vb)))
	if as9 != 1 {
		goto u1
	}
u2:
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = 3
	eC = i + 132
	Vc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	atb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if Vc == atb {
		goto u3
	}
	Vd = Vc
u4:
	w2 = Vd + 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w2
	if w2 != 0 {
		goto u5
	}
	Vi = 0
	m.StepsLeft = b - 1
	Fn10874(m, Vi, Vi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	U7 = nP
	nT = int32(int64(nQ<<(uint(nS)%32)) | int64(nR))
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = nO
	asP = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if uint32(asP) <= uint32(nO) {
		goto u6
	}
	asT = *(*int32)(unsafe.Add(a, uint32(j)+128))
	asU = 1
	*(*uint8)(unsafe.Add(a, uint32(asT+nO*12)+8)) = uint8(asU)
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = 4
	eB = i + 132
	UZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	asV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if UZ == asV {
		goto u7
	}
	U0 = UZ
u8:
	w1 = U0 + 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w1
	if w1 != 0 {
		goto u9
	}
	U5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, U5, U5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	UV = nK
	nO = int32(int64(nL<<(uint(nN)%32)) | int64(nM))
	goto eO
uf:
	if q == eA {
		gC = q
		goto ay
	}
	UC = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	wW = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wW
	UD = UC & 255
	UE = 0
	if UE <= UC {
		goto va
	}
	if q == wW {
		gC = q
		goto ay
	}
	UF = UD & 127
	UG = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	wX = p + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wX
	UH = UG & 255
	if 0 <= UG {
		goto vb
	}
	if q == wX {
		gC = q
		goto ay
	}
	UI = UH<<7&16256 | UF
	UJ = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	wY = p + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wY
	UK = UJ & 255
	if 0 <= UJ {
		goto vc
	}
	if q == wY {
		gC = q
		goto ay
	}
	UL = UK<<14&2080768 | UI
	UM = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	wZ = p + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wZ
	UN = UM & 255
	if 0 <= UM {
		goto vd
	}
	if q == wZ {
		gC = q
		goto ay
	}
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	w0 = p + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w0
	if uint32(UO) <= 15 {
		goto ve
	}
	gC = w0
ay:
	asJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	asK = *(*int32)(unsafe.Add(a, uint32(c)))
	asL = m.G0
	i9 = asL - 16
	m.G0 = i9
	*(*int32)(unsafe.Add(a, uint32(i9)+4)) = 8400402
	*(*int32)(unsafe.Add(a, uint32(i9))) = asJ + gC - asK
	m.StepsLeft = b - 1
	UP = Fn5132(m, 8452102, i9)
	a = m.M
	b = m.StepsLeft
	if UP == 0 {
		goto eP
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)))
	*(*int32)(unsafe.Add(a, uint32(UQ))) = UP
	if UR == 0 {
		goto eP
	}
	m.StepsLeft = b - 1
	Fn1062(m, UR)
	a = m.M
	b = m.StepsLeft
eP:
	m.G0 = i9 + 16
	ac = 0
	goto c
ue:
	if q == eA {
		gB = q
		goto az
	}
	Um = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	wR = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wR
	Un = Um & 255
	Uo = 0
	if Uo <= Um {
		goto vf
	}
	if q == wR {
		gB = q
		goto az
	}
	Up = Un & 127
	Uq = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	wS = p + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wS
	Ur = Uq & 255
	if 0 <= Uq {
		goto vg
	}
	if q == wS {
		gB = q
		goto az
	}
	Us = Ur<<7&16256 | Up
	Ut = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	wT = p + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wT
	Uu = Ut & 255
	if 0 <= Ut {
		goto vh
	}
	if q == wT {
		gB = q
		goto az
	}
	Uv = Uu<<14&2080768 | Us
	Uw = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	wU = p + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wU
	Ux = Uw & 255
	if 0 <= Uw {
		goto vi
	}
	if q == wU {
		gB = q
		goto az
	}
	Uy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	wV = p + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wV
	if uint32(Uy) <= 15 {
		goto vj
	}
	gB = wV
az:
	asG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	asH = *(*int32)(unsafe.Add(a, uint32(c)))
	asI = m.G0
	i8 = asI - 16
	m.G0 = i8
	*(*int32)(unsafe.Add(a, uint32(i8)+4)) = 8400339
	*(*int32)(unsafe.Add(a, uint32(i8))) = asG + gB - asH
	m.StepsLeft = b - 1
	Uz = Fn5132(m, 8452102, i8)
	a = m.M
	b = m.StepsLeft
	if Uz == 0 {
		goto eQ
	}
	UA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	UB = *(*int32)(unsafe.Add(a, uint32(UA)))
	*(*int32)(unsafe.Add(a, uint32(UA))) = Uz
	if UB == 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, UB)
	a = m.M
	b = m.StepsLeft
eQ:
	m.G0 = i8 + 16
	ac = 0
	goto c
ud:
	if q == eA {
		gA = q
		goto aA
	}
	T6 = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	wM = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wM
	T7 = T6 & 255
	T8 = 0
	if T8 <= T6 {
		goto vk
	}
	if q == wM {
		gA = q
		goto aA
	}
	T9 = T7 & 127
	Ua = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	wN = p + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wN
	Ub = Ua & 255
	if 0 <= Ua {
		goto vl
	}
	if q == wN {
		gA = q
		goto aA
	}
	Uc = Ub<<7&16256 | T9
	Ud = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	wO = p + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wO
	Ue = Ud & 255
	if 0 <= Ud {
		goto vm
	}
	if q == wO {
		gA = q
		goto aA
	}
	Uf = Ue<<14&2080768 | Uc
	Ug = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	wP = p + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wP
	Uh = Ug & 255
	if 0 <= Ug {
		goto vn
	}
	if q == wP {
		gA = q
		goto aA
	}
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	wQ = p + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wQ
	if uint32(Ui) <= 15 {
		goto vo
	}
	gA = wQ
aA:
	asD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	asE = *(*int32)(unsafe.Add(a, uint32(c)))
	asF = m.G0
	i7 = asF - 16
	m.G0 = i7
	*(*int32)(unsafe.Add(a, uint32(i7)+4)) = 8400017
	*(*int32)(unsafe.Add(a, uint32(i7))) = asD + gA - asE
	m.StepsLeft = b - 1
	Uj = Fn5132(m, 8452102, i7)
	a = m.M
	b = m.StepsLeft
	if Uj == 0 {
		goto eR
	}
	Uk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)))
	*(*int32)(unsafe.Add(a, uint32(Uk))) = Uj
	if Ul == 0 {
		goto eR
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ul)
	a = m.M
	b = m.StepsLeft
eR:
	m.G0 = i7 + 16
	ac = 0
	goto c
uc:
	if q == eA {
		gz = q
		goto aB
	}
	TQ = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	wH = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wH
	TR = TQ & 255
	TS = 0
	if TS <= TQ {
		goto vp
	}
	if q == wH {
		gz = q
		goto aB
	}
	TT = TR & 127
	TU = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	wI = p + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wI
	TV = TU & 255
	if 0 <= TU {
		goto vq
	}
	if q == wI {
		gz = q
		goto aB
	}
	TW = TV<<7&16256 | TT
	TX = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	wJ = p + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wJ
	TY = TX & 255
	if 0 <= TX {
		goto vr
	}
	if q == wJ {
		gz = q
		goto aB
	}
	TZ = TY<<14&2080768 | TW
	T0 = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	wK = p + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wK
	T1 = T0 & 255
	if 0 <= T0 {
		goto vs
	}
	if q == wK {
		gz = q
		goto aB
	}
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	wL = p + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wL
	if uint32(T2) <= 15 {
		goto vt
	}
	gz = wL
aB:
	asA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	asB = *(*int32)(unsafe.Add(a, uint32(c)))
	asC = m.G0
	i6 = asC - 16
	m.G0 = i6
	*(*int32)(unsafe.Add(a, uint32(i6)+4)) = 8400763
	*(*int32)(unsafe.Add(a, uint32(i6))) = asA + gz - asB
	m.StepsLeft = b - 1
	T3 = Fn5132(m, 8452102, i6)
	a = m.M
	b = m.StepsLeft
	if T3 == 0 {
		goto eS
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)))
	*(*int32)(unsafe.Add(a, uint32(T4))) = T3
	if T5 == 0 {
		goto eS
	}
	m.StepsLeft = b - 1
	Fn1062(m, T5)
	a = m.M
	b = m.StepsLeft
eS:
	m.G0 = i6 + 16
	ac = 0
	goto c
ub:
	if q == eA {
		gy = q
		goto aC
	}
	TA = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	wC = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wC
	TB = TA & 255
	TC = 0
	if TC <= TA {
		goto vu
	}
	if q == wC {
		gy = q
		goto aC
	}
	TD = TB & 127
	TE = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	wD = p + 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wD
	TF = TE & 255
	if 0 <= TE {
		goto vv
	}
	if q == wD {
		gy = q
		goto aC
	}
	TG = TF<<7&16256 | TD
	TH = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	wE = p + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wE
	TI = TH & 255
	if 0 <= TH {
		goto vw
	}
	if q == wE {
		gy = q
		goto aC
	}
	TJ = TI<<14&2080768 | TG
	TK = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	wF = p + 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wF
	TL = TK & 255
	if 0 <= TK {
		goto vx
	}
	if q == wF {
		gy = q
		goto aC
	}
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	wG = p + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wG
	if uint32(TM) <= 15 {
		goto vy
	}
	gy = wG
aC:
	asx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	asy = *(*int32)(unsafe.Add(a, uint32(c)))
	asz = m.G0
	i5 = asz - 16
	m.G0 = i5
	*(*int32)(unsafe.Add(a, uint32(i5)+4)) = 8400228
	*(*int32)(unsafe.Add(a, uint32(i5))) = asx + gy - asy
	m.StepsLeft = b - 1
	TN = Fn5132(m, 8452102, i5)
	a = m.M
	b = m.StepsLeft
	if TN == 0 {
		goto eT
	}
	TO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	TP = *(*int32)(unsafe.Add(a, uint32(TO)))
	*(*int32)(unsafe.Add(a, uint32(TO))) = TN
	if TP == 0 {
		goto eT
	}
	m.StepsLeft = b - 1
	Fn1062(m, TP)
	a = m.M
	b = m.StepsLeft
eT:
	m.G0 = i5 + 16
	ac = 0
	goto c
vy:
	VJ = wG
	n7 = TL<<21&266338304 | TM<<28 | TJ
	goto eK
vu:
	n3 = wC
	n4 = TB
	n5 = TC
	n6 = 0
	goto bh
vv:
	n3 = wD
	n4 = TF
	n5 = TD
	n6 = 7
	goto bh
vw:
	n3 = wE
	n4 = TI
	n5 = TG
	n6 = 14
	goto bh
vx:
	n3 = wF
	n4 = TL
	n5 = TJ
	n6 = 21
	goto bh
vt:
	Vw = wL
	n2 = T1<<21&266338304 | T2<<28 | TZ
	goto eL
vp:
	nY = wH
	nZ = TR
	n0 = TS
	n1 = 0
	goto bi
vq:
	nY = wI
	nZ = TV
	n0 = TT
	n1 = 7
	goto bi
vr:
	nY = wJ
	nZ = TY
	n0 = TW
	n1 = 14
	goto bi
vs:
	nY = wK
	nZ = T1
	n0 = TZ
	n1 = 21
	goto bi
vo:
	Vk = wQ
	w3 = Uh<<21&266338304 | Ui<<28 | Uf
	goto eM
vk:
	nU = wM
	nV = T7
	nW = T8
	nX = 0
	goto bj
vl:
	nU = wN
	nV = Ub
	nW = T9
	nX = 7
	goto bj
vm:
	nU = wO
	nV = Ue
	nW = Uc
	nX = 14
	goto bj
vn:
	nU = wP
	nV = Uh
	nW = Uf
	nX = 21
	goto bj
vj:
	U7 = wV
	nT = Ux<<21&266338304 | Uy<<28 | Uv
	goto eN
vf:
	nP = wR
	nQ = Un
	nR = Uo
	nS = 0
	goto bk
vg:
	nP = wS
	nQ = Ur
	nR = Up
	nS = 7
	goto bk
vh:
	nP = wT
	nQ = Uu
	nR = Us
	nS = 14
	goto bk
vi:
	nP = wU
	nQ = Ux
	nR = Uv
	nS = 21
	goto bk
ve:
	UV = w0
	nO = UN<<21&266338304 | UO<<28 | UL
	goto eO
va:
	nK = wW
	nL = UD
	nM = UE
	nN = 0
	goto bl
vb:
	nK = wX
	nL = UH
	nM = UF
	nN = 7
	goto bl
vc:
	nK = wY
	nL = UK
	nM = UI
	nN = 14
	goto bl
vd:
	nK = wZ
	nL = UN
	nM = UL
	nN = 21
	goto bl
u6:
	asQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	asR = *(*int32)(unsafe.Add(a, uint32(c)))
	asS = m.G0
	jb = asS - 16
	m.G0 = jb
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = 8448420
	*(*int32)(unsafe.Add(a, uint32(jb))) = asQ + UV - asR
	m.StepsLeft = b - 1
	UW = Fn5132(m, 8452102, jb)
	a = m.M
	b = m.StepsLeft
	if UW == 0 {
		goto eU
	}
	UX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	UY = *(*int32)(unsafe.Add(a, uint32(UX)))
	*(*int32)(unsafe.Add(a, uint32(UX))) = UW
	if UY == 0 {
		goto eU
	}
	m.StepsLeft = b - 1
	Fn1062(m, UY)
	a = m.M
	b = m.StepsLeft
eU:
	m.G0 = jb + 16
	ac = 0
	goto c
eV:
	ac = U6
	goto c
u7:
	m.StepsLeft = b - 1
	asW = Fn7069(m, I)
	a = m.M
	b = m.StepsLeft
	if asW != 0 {
		asX = *(*int32)(unsafe.Add(a, uint32(I)+4))
		U0 = asX
		goto u8
	}
	U6 = 0
	goto eV
u9:
	asY = *(*int32)(unsafe.Add(a, uint32(i+144)))
	asZ = *(*int32)(unsafe.Add(a, uint32(i+152)))
	as0 = *(*int32)(unsafe.Add(a, uint32(I)))
	U1 = 20
	jc = as0 + w1*U1
	as1 = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	*(*int32)(unsafe.Add(a, uint32(jc-16))) = as1
	as2 = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	*(*int32)(unsafe.Add(a, uint32(jc-12))) = as2
	U2 = jc - U1
	U3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if U3 == 1 {
		goto vz
	}
	*(*int32)(unsafe.Add(a, uint32(U2))) = U3
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eB))) = 1
eW:
	*(*int32)(unsafe.Add(a, uint32(jc-4))) = asZ
	*(*int32)(unsafe.Add(a, uint32(jc-8))) = asY
	U6 = 1
	goto eV
vz:
	*(*int32)(unsafe.Add(a, uint32(U2))) = 1
	U4 = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if U4 == 0 {
		goto eW
	}
	as3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	base.MemoryCopy(m, int32(1), as3, U4)
	goto eW
u0:
	as5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as6 = *(*int32)(unsafe.Add(a, uint32(c)))
	as7 = m.G0
	jd = as7 - 16
	m.G0 = jd
	*(*int32)(unsafe.Add(a, uint32(jd)+4)) = 8448384
	*(*int32)(unsafe.Add(a, uint32(jd))) = as5 + U7 - as6
	m.StepsLeft = b - 1
	U8 = Fn5132(m, 8452102, jd)
	a = m.M
	b = m.StepsLeft
	if U8 == 0 {
		goto eX
	}
	U9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Va = *(*int32)(unsafe.Add(a, uint32(U9)))
	*(*int32)(unsafe.Add(a, uint32(U9))) = U8
	if Va == 0 {
		goto eX
	}
	m.StepsLeft = b - 1
	Fn1062(m, Va)
	a = m.M
	b = m.StepsLeft
eX:
	m.G0 = jd + 16
	ac = 0
	goto c
u1:
	ata = 1
	*(*uint8)(unsafe.Add(a, uint32(Vb)+61)) = uint8(ata)
	goto u2
eY:
	ac = Vj
	goto c
u3:
	m.StepsLeft = b - 1
	atc = Fn7069(m, I)
	a = m.M
	b = m.StepsLeft
	if atc != 0 {
		atd = *(*int32)(unsafe.Add(a, uint32(I)+4))
		Vd = atd
		goto u4
	}
	Vj = 0
	goto eY
u5:
	ate = *(*int32)(unsafe.Add(a, uint32(i+144)))
	atf = *(*int32)(unsafe.Add(a, uint32(i+152)))
	atg = *(*int32)(unsafe.Add(a, uint32(I)))
	Ve = 20
	je = atg + w2*Ve
	ath = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	*(*int32)(unsafe.Add(a, uint32(je-16))) = ath
	ati = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	*(*int32)(unsafe.Add(a, uint32(je-12))) = ati
	Vf = je - Ve
	Vg = *(*int32)(unsafe.Add(a, uint32(eC)))
	if Vg == 1 {
		goto vA
	}
	*(*int32)(unsafe.Add(a, uint32(Vf))) = Vg
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eC))) = 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(je-4))) = atf
	*(*int32)(unsafe.Add(a, uint32(je-8))) = ate
	Vj = 1
	goto eY
vA:
	*(*int32)(unsafe.Add(a, uint32(Vf))) = 1
	Vh = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if Vh == 0 {
		goto eZ
	}
	atj = *(*int32)(unsafe.Add(a, uint32(eC)))
	base.MemoryCopy(m, int32(1), atj, Vh)
	goto eZ
uW:
	atl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	atm = *(*int32)(unsafe.Add(a, uint32(c)))
	atn = m.G0
	jf = atn - 16
	m.G0 = jf
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = 8448310
	*(*int32)(unsafe.Add(a, uint32(jf))) = atl + Vk - atm
	m.StepsLeft = b - 1
	Vl = Fn5132(m, 8452102, jf)
	a = m.M
	b = m.StepsLeft
	if Vl == 0 {
		goto e0
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm)))
	*(*int32)(unsafe.Add(a, uint32(Vm))) = Vl
	if Vn == 0 {
		goto e0
	}
	m.StepsLeft = b - 1
	Fn1062(m, Vn)
	a = m.M
	b = m.StepsLeft
e0:
	m.G0 = jf + 16
	ac = 0
	goto c
e1:
	ac = Vv
	goto c
uX:
	m.StepsLeft = b - 1
	atp = Fn7069(m, I)
	a = m.M
	b = m.StepsLeft
	if atp != 0 {
		atq = *(*int32)(unsafe.Add(a, uint32(I)+4))
		Vp = atq
		goto uY
	}
	Vv = 0
	goto e1
uZ:
	atr = *(*int32)(unsafe.Add(a, uint32(i+144)))
	ats = *(*int32)(unsafe.Add(a, uint32(i+152)))
	att = *(*int32)(unsafe.Add(a, uint32(I)))
	Vq = 20
	jg = att + w4*Vq
	atu = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	*(*int32)(unsafe.Add(a, uint32(jg-16))) = atu
	atv = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	*(*int32)(unsafe.Add(a, uint32(jg-12))) = atv
	Vr = jg - Vq
	Vs = *(*int32)(unsafe.Add(a, uint32(eD)))
	if Vs == 1 {
		goto vB
	}
	*(*int32)(unsafe.Add(a, uint32(Vr))) = Vs
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eD))) = 1
e2:
	*(*int32)(unsafe.Add(a, uint32(jg-4))) = ats
	*(*int32)(unsafe.Add(a, uint32(jg-8))) = atr
	Vv = 1
	goto e1
vB:
	*(*int32)(unsafe.Add(a, uint32(Vr))) = 1
	Vt = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if Vt == 0 {
		goto e2
	}
	atw = *(*int32)(unsafe.Add(a, uint32(eD)))
	base.MemoryCopy(m, int32(1), atw, Vt)
	goto e2
uS:
	aty = *(*int32)(unsafe.Add(a, uint32(c)+12))
	atz = *(*int32)(unsafe.Add(a, uint32(c)))
	atA = m.G0
	jh = atA - 16
	m.G0 = jh
	*(*int32)(unsafe.Add(a, uint32(jh)+4)) = 8448453
	*(*int32)(unsafe.Add(a, uint32(jh))) = aty + Vw - atz
	m.StepsLeft = b - 1
	Vx = Fn5132(m, 8452102, jh)
	a = m.M
	b = m.StepsLeft
	if Vx == 0 {
		goto e3
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Vz = *(*int32)(unsafe.Add(a, uint32(Vy)))
	*(*int32)(unsafe.Add(a, uint32(Vy))) = Vx
	if Vz == 0 {
		goto e3
	}
	m.StepsLeft = b - 1
	Fn1062(m, Vz)
	a = m.M
	b = m.StepsLeft
e3:
	m.G0 = jh + 16
	ac = 0
	goto c
e4:
	ac = VI
	goto c
uT:
	m.StepsLeft = b - 1
	atD = Fn7069(m, I)
	a = m.M
	b = m.StepsLeft
	if atD != 0 {
		atE = *(*int32)(unsafe.Add(a, uint32(I)+4))
		VC = atE
		goto uU
	}
	VI = 0
	goto e4
uV:
	atF = *(*int32)(unsafe.Add(a, uint32(i+144)))
	atG = *(*int32)(unsafe.Add(a, uint32(i+152)))
	atH = *(*int32)(unsafe.Add(a, uint32(I)))
	VD = 20
	ji = atH + w5*VD
	atI = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	*(*int32)(unsafe.Add(a, uint32(ji-16))) = atI
	atJ = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	*(*int32)(unsafe.Add(a, uint32(ji-12))) = atJ
	VE = ji - VD
	VF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if VF == 1 {
		goto vC
	}
	*(*int32)(unsafe.Add(a, uint32(VE))) = VF
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eE))) = 1
e5:
	*(*int32)(unsafe.Add(a, uint32(ji-4))) = atG
	*(*int32)(unsafe.Add(a, uint32(ji-8))) = atF
	VI = 1
	goto e4
vC:
	*(*int32)(unsafe.Add(a, uint32(VE))) = 1
	VG = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if VG == 0 {
		goto e5
	}
	atK = *(*int32)(unsafe.Add(a, uint32(eE)))
	base.MemoryCopy(m, int32(1), atK, VG)
	goto e5
uO:
	atM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	atN = *(*int32)(unsafe.Add(a, uint32(c)))
	atO = m.G0
	jj = atO - 16
	m.G0 = jj
	*(*int32)(unsafe.Add(a, uint32(jj)+4)) = 8448346
	*(*int32)(unsafe.Add(a, uint32(jj))) = atM + VJ - atN
	m.StepsLeft = b - 1
	VK = Fn5132(m, 8452102, jj)
	a = m.M
	b = m.StepsLeft
	if VK == 0 {
		goto e6
	}
	VL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	VM = *(*int32)(unsafe.Add(a, uint32(VL)))
	*(*int32)(unsafe.Add(a, uint32(VL))) = VK
	if VM == 0 {
		goto e6
	}
	m.StepsLeft = b - 1
	Fn1062(m, VM)
	a = m.M
	b = m.StepsLeft
e6:
	m.G0 = jj + 16
	ac = 0
	goto c
e7:
	ac = VV
	goto c
uP:
	m.StepsLeft = b - 1
	atS = Fn7069(m, I)
	a = m.M
	b = m.StepsLeft
	if atS != 0 {
		atT = *(*int32)(unsafe.Add(a, uint32(I)+4))
		VP = atT
		goto uQ
	}
	VV = 0
	goto e7
uR:
	atU = *(*int32)(unsafe.Add(a, uint32(i+144)))
	atV = *(*int32)(unsafe.Add(a, uint32(i+152)))
	atW = *(*int32)(unsafe.Add(a, uint32(I)))
	VQ = 20
	jk = atW + w6*VQ
	atX = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	*(*int32)(unsafe.Add(a, uint32(jk-16))) = atX
	atY = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	*(*int32)(unsafe.Add(a, uint32(jk-12))) = atY
	VR = jk - VQ
	VS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if VS == 1 {
		goto vD
	}
	*(*int32)(unsafe.Add(a, uint32(VR))) = VS
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eF))) = 1
e8:
	*(*int32)(unsafe.Add(a, uint32(jk-4))) = atV
	*(*int32)(unsafe.Add(a, uint32(jk-8))) = atU
	VV = 1
	goto e7
vD:
	*(*int32)(unsafe.Add(a, uint32(VR))) = 1
	VT = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if VT == 0 {
		goto e8
	}
	atZ = *(*int32)(unsafe.Add(a, uint32(eF)))
	base.MemoryCopy(m, int32(1), atZ, VT)
	goto e8
ug:
	m.StepsLeft = b - 1
	Fn1062(m, n8)
	a = m.M
	b = m.StepsLeft
	goto uh
ui:
	VW = R0 + 1
	if VW == nE {
		goto uk
	}
	R0 = VW
	goto tN
tJ:
	cE = c
	cF = j
	cG = aj
	b4 = i
	cH = d
	cI = 1
	goto G
tK:
	at7 = *(*int32)(unsafe.Add(a, uint32(c)))
	at8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = w8
	*(*int32)(unsafe.Add(a, uint32(gD))) = at8 + at9 - at7
	m.StepsLeft = b - 1
	VZ = Fn5132(m, 8452102, gD)
	a = m.M
	b = m.StepsLeft
	if VZ == 0 {
		goto e9
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V1 = *(*int32)(unsafe.Add(a, uint32(V0)))
	*(*int32)(unsafe.Add(a, uint32(V0))) = VZ
	if V1 == 0 {
		goto e9
	}
	m.StepsLeft = b - 1
	Fn1062(m, V1)
	a = m.M
	b = m.StepsLeft
e9:
	m.StepsLeft = b - 1
	Fn1062(m, w8)
	a = m.M
	b = m.StepsLeft
	goto tL
qu:
	r = ak
	s = 0
	goto a
vE:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
vF:
	auE = m.G0
	oh = auE - 16
	m.G0 = oh
	*(*int32)(unsafe.Add(a, uint32(oh)+4)) = Wr
	*(*int32)(unsafe.Add(a, uint32(oh))) = xh
	m.StepsLeft = b - 1
	auF = Fn10873(m, 8584077, oh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = auF
	base.Wasm_trap_unreachable()
	for {
	}
qv:
	aR = 1
	goto r
fa:
	aug = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if uint32(aug) <= uint32(og) {
		goto vG
	}
	auk = *(*int32)(unsafe.Add(a, uint32(o)+36))
	Wo = auk + og<<2
	Wp = *(*int32)(unsafe.Add(a, uint32(Wo)))
	xh = Wp & 16777215
	Wq = *(*int32)(unsafe.Add(a, uint32(o)+32))
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+24))
	if uint32(Wr) <= uint32(xh) {
		goto vF
	}
	aul = *(*int32)(unsafe.Add(a, uint32(Wq)+20))
	xi = *(*int32)(unsafe.Add(a, uint32(aul+xh<<2)))
	aum = int32(*(*uint8)(unsafe.Add(a, uint32(xi)+15)))
	if aum != 1 {
		goto vE
	}
	aun = *(*int32)(unsafe.Add(a, uint32(xi)+164))
	if aun != 0 {
		goto vH
	}
	aur = *(*int32)(unsafe.Add(a, uint32(xi)+20))
	if aur != 0 {
		goto vI
	}
	*(*int32)(unsafe.Add(a, uint32(Wo))) = Wp | 50331648
	*(*int64)(unsafe.Add(a, uint32(o)+152)) = base.I64_extend_i32_u(og) | 4294967296
	auv = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+76)))
	if auv == 0 {
		goto t
	}
	auw = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	aux = *(*int32)(unsafe.Add(a, uint32(e)+12))
	auy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	auz = *(*int32)(unsafe.Add(a, uint32(e)))
	if auw == aux+auy-auz {
		goto vJ
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 8409139
	WA = 16
	WB = ap + WA
	auA = m.G0
	gF = auA - WA
	m.G0 = gF
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = WB
	m.StepsLeft = b - 1
	xl = Fn5133(m, 8471808, WB)
	a = m.M
	b = m.StepsLeft
	if xl != 0 {
		goto vK
	}
vL:
	m.G0 = gF + 16
	aR = 0
	goto r
a9:
	of = ob
	og = int32(int64(oe<<(uint(od)%32)) | int64(oc))
	goto fa
qz:
	of = xd
	og = Wd<<21&266338304 | We<<28 | Wb
	goto fa
qw:
	ob = xa
	oc = V5
	od = 7
	oe = V7
	goto a9
qx:
	ob = xb
	oc = V8
	od = 14
	oe = Wa
	goto a9
qy:
	ob = xc
	oc = Wb
	od = 21
	oe = Wd
	goto a9
vG:
	auh = *(*int32)(unsafe.Add(a, uint32(e)))
	aui = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ap)+52)) = 8470883
	*(*int32)(unsafe.Add(a, uint32(ap)+48)) = of + aui - auh
	xf = 0
	Wj = ap + 48
	auj = m.G0
	Wk = 16
	xg = auj - Wk
	m.G0 = xg
	*(*int32)(unsafe.Add(a, uint32(xg)+12)) = Wj
	m.StepsLeft = b - 1
	Wl = Fn5133(m, 8452102, Wj)
	a = m.M
	b = m.StepsLeft
	m.G0 = xg + Wk
	if Wl == 0 {
		aR = xf
		goto r
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)))
	*(*int32)(unsafe.Add(a, uint32(Wm))) = Wl
	if Wn == 0 {
		aR = xf
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, Wn)
	a = m.M
	b = m.StepsLeft
	aR = xf
	goto r
vH:
	auo = *(*int32)(unsafe.Add(a, uint32(e)))
	aup = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ap)+36)) = 8495250
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = of + aup - auo
	xj = 0
	Ws = ap + 32
	auq = m.G0
	Wt = 16
	xk = auq - Wt
	m.G0 = xk
	*(*int32)(unsafe.Add(a, uint32(xk)+12)) = Ws
	m.StepsLeft = b - 1
	Wu = Fn5133(m, 8452102, Ws)
	a = m.M
	b = m.StepsLeft
	m.G0 = xk + Wt
	if Wu == 0 {
		aR = xj
		goto r
	}
	Wv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)))
	*(*int32)(unsafe.Add(a, uint32(Wv))) = Wu
	if Ww == 0 {
		aR = xj
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ww)
	a = m.M
	b = m.StepsLeft
	aR = xj
	goto r
vI:
	aus = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aut = *(*int32)(unsafe.Add(a, uint32(e)))
	auu = m.G0
	jl = auu - 16
	m.G0 = jl
	*(*int32)(unsafe.Add(a, uint32(jl)+4)) = 8396482
	*(*int32)(unsafe.Add(a, uint32(jl))) = aus + of - aut
	m.StepsLeft = b - 1
	Wx = Fn5132(m, 8452102, jl)
	a = m.M
	b = m.StepsLeft
	if Wx == 0 {
		goto fb
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)))
	*(*int32)(unsafe.Add(a, uint32(Wy))) = Wx
	if Wz == 0 {
		goto fb
	}
	m.StepsLeft = b - 1
	Fn1062(m, Wz)
	a = m.M
	b = m.StepsLeft
fb:
	m.G0 = jl + 16
	aR = 0
	goto r
vJ:
	aR = 1
	goto r
vK:
	auB = *(*int32)(unsafe.Add(a, uint32(e)))
	auC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	auD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = xl
	*(*int32)(unsafe.Add(a, uint32(gF))) = auC + auD - auB
	m.StepsLeft = b - 1
	WC = Fn5132(m, 8452102, gF)
	a = m.M
	b = m.StepsLeft
	if WC == 0 {
		goto fc
	}
	WD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	WE = *(*int32)(unsafe.Add(a, uint32(WD)))
	*(*int32)(unsafe.Add(a, uint32(WD))) = WC
	if WE == 0 {
		goto fc
	}
	m.StepsLeft = b - 1
	Fn1062(m, WE)
	a = m.M
	b = m.StepsLeft
fc:
	m.StepsLeft = b - 1
	Fn1062(m, xl)
	a = m.M
	b = m.StepsLeft
	goto vL
qA:
	r = ak
	s = 0
	goto a
qB:
	aI = 1
	goto k
fd:
	if 10000001 <= uint32(dW) {
		goto vM
	}
	auP = *(*int32)(unsafe.Add(a, uint32(cJ)+44))
	if uint32(dW) <= uint32(auP) {
		goto fe
	}
	ay = cJ + 36
	W0 = 1
	auQ = *(*int32)(unsafe.Add(a, uint32(cJ)+40))
	W1 = dW - auQ
	if W1 != W0 {
		goto vN
	}
	auS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if auS == 136 {
		xD = W0
		goto ff
	}
	om = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if om == 0 {
		on = 1
		goto fg
	}
	if 7895160 < uint32(om) {
		oo = 0
		goto b6
	}
	xw = 1
	W7 = om * 272
	on = om<<(uint(xw)%32) | base.B2i32(135 < uint32(xw<<(uint(0-base.I32_clz(W7-xw))%32)-W7))
fg:
	W8 = 0
	afK = base.I64_extend_i32_u(on) * 136
	if base.I32_wrap_i64(int64(uint64(afK)>>32)) != 0 {
		xB = W8
		goto fh
	}
	m.StepsLeft = b - 1
	xx = Fn1061(m, base.I32_wrap_i64(afK))
	a = m.M
	b = m.StepsLeft
	if xx == 0 {
		xB = W8
		goto fh
	}
	W9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	auT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if auT == 0 {
		xA = W9
		goto fi
	}
	A = xx
	u = W9
vO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xa = 0
	aAl = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aAl
	aAm = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(A))) = aAm
	hb = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = hb
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = hb
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = hb
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = hb
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = hb
	*(*int64)(unsafe.Add(a, uint32(A)+56)) = hb
	*(*uint8)(unsafe.Add(a, uint32(A)+64)) = uint8(Xa)
	auU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+64)))
	if auU == Xa {
		goto fj
	}
	auV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = auV
	auW = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = auW
	auX = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = auX
	Xb = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Xb == 1 {
		goto vP
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = Xb
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = 1
fk:
	aAn = *(*int64)(unsafe.Add(a, uint32(u)+56))
	*(*int64)(unsafe.Add(a, uint32(A)+56)) = aAn
	aAo = *(*int64)(unsafe.Add(a, uint32(u)+48))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = aAo
	aAp = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = aAp
	aAq = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = aAq
	auZ = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+64)) = uint8(auZ)
	au0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+64)))
	if au0 == 0 {
		goto fj
	}
	Xd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Xd != 1 {
		goto vQ
	}
vR:
	au1 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+64)) = uint8(au1)
fj:
	au2 = *(*int32)(unsafe.Add(a, uint32(u)+72))
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = au2
	au3 = *(*int32)(unsafe.Add(a, uint32(u)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = au3
	au4 = *(*int32)(unsafe.Add(a, uint32(u)+84))
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = au4
	Xe = *(*int32)(unsafe.Add(a, uint32(u)+76))
	Xf = u + 88
	if Xe == Xf {
		goto vS
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = Xe
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = Xf
	*(*int64)(unsafe.Add(a, uint32(u)+80)) = 34359738368
fl:
	au7 = *(*int32)(unsafe.Add(a, uint32(u)+120))
	*(*int32)(unsafe.Add(a, uint32(A)+120)) = au7
	au8 = *(*int32)(unsafe.Add(a, uint32(u)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+128)) = au8
	au9 = *(*int32)(unsafe.Add(a, uint32(u)+132))
	*(*int32)(unsafe.Add(a, uint32(A)+132)) = au9
	Xi = *(*int32)(unsafe.Add(a, uint32(u)+124))
	if Xi == 1 {
		goto vT
	}
	*(*int32)(unsafe.Add(a, uint32(A)+124)) = Xi
	*(*int32)(unsafe.Add(a, uint32(u)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+124)) = 1
fm:
	xy = 136
	Xk = u + xy
	xz = *(*int32)(unsafe.Add(a, uint32(ay)))
	Xl = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Xm = xz + Xl*xy
	if uint32(Xk) < uint32(Xm) {
		A = A + xy
		u = Xk
		goto vO
	}
	if Xl == 0 {
		xA = xz
		goto fi
	}
	eG = xz
vU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xn = *(*int32)(unsafe.Add(a, uint32(eG+124)))
	if Xn != 1 {
		goto vV
	}
vW:
	Xo = *(*int32)(unsafe.Add(a, uint32(eG+76)))
	if Xo != eG+88 {
		goto vX
	}
vY:
	avb = int32(*(*uint8)(unsafe.Add(a, uint32(eG - -64))))
	if avb == 0 {
		goto fn
	}
	Xp = *(*int32)(unsafe.Add(a, uint32(eG+20)))
	if Xp == 1 {
		goto fn
	}
	m.StepsLeft = b - 1
	Fn1062(m, Xp)
	a = m.M
	b = m.StepsLeft
fn:
	Xq = eG + 136
	if uint32(Xq) < uint32(Xm) {
		eG = Xq
		goto vU
	}
	avc = *(*int32)(unsafe.Add(a, uint32(ay)))
	xA = avc
fi:
	m.StepsLeft = b - 1
	Fn1062(m, xA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = on
	*(*int32)(unsafe.Add(a, uint32(ay))) = xx
	xB = 1
fh:
	xC = xB
fo:
	oo = xC
b6:
	if oo != 0 {
		goto fe
	}
	aI = 0
	goto k
ba:
	WV = oj
	dW = int32(int64(oi<<(uint(ok)%32)) | int64(ol))
	goto fd
qF:
	WV = xq
	dW = WP<<21&266338304 | WQ<<28 | WN
	goto fd
qC:
	oi = WJ
	oj = xn
	ok = 7
	ol = WH
	goto ba
qD:
	oi = WM
	oj = xo
	ok = 14
	ol = WK
	goto ba
qE:
	oi = WP
	oj = xp
	ok = 21
	ol = WN
	goto ba
vM:
	auM = *(*int32)(unsafe.Add(a, uint32(e)))
	auN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 8433078
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = auN + WV - auM
	xs = 0
	xt = 16
	WW = g + xt
	auO = m.G0
	xu = auO - xt
	m.G0 = xu
	*(*int32)(unsafe.Add(a, uint32(xu)+12)) = WW
	m.StepsLeft = b - 1
	WX = Fn5133(m, 8452102, WW)
	a = m.M
	b = m.StepsLeft
	m.G0 = xu + xt
	if WX == 0 {
		aI = xs
		goto k
	}
	WY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)))
	*(*int32)(unsafe.Add(a, uint32(WY))) = WX
	if WZ == 0 {
		aI = xs
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, WZ)
	a = m.M
	b = m.StepsLeft
	aI = xs
	goto k
fe:
	avv = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if uint32(avv) < uint32(dW) {
		goto vZ
	}
	if dW == 0 {
		goto fp
	}
v0:
	os = g + 304
	XY = g + 248
	eI = g + 240
	dv = g + 224 | 4
	dw = g + 396
	XZ = g + 360
	X0 = cL
v1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aq == b7 {
		gH = aq
		goto aD
	}
	X1 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	xT = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xT
	X2 = X1 & 255
	X3 = 0
	if X3 <= X1 {
		goto v2
	}
	if aq == xT {
		gH = aq
		goto aD
	}
	X4 = X2 & 127
	X5 = int32(*(*int8)(unsafe.Add(a, uint32(b7)+1)))
	xU = b7 + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xU
	X6 = X5 & 255
	if 0 <= X5 {
		goto v3
	}
	if aq == xU {
		gH = aq
		goto aD
	}
	X7 = X6<<7&16256 | X4
	X8 = int32(*(*int8)(unsafe.Add(a, uint32(b7)+2)))
	xV = b7 + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xV
	X9 = X8 & 255
	if 0 <= X8 {
		goto v4
	}
	if aq == xV {
		gH = aq
		goto aD
	}
	Ya = X9<<14&2080768 | X7
	Yb = int32(*(*int8)(unsafe.Add(a, uint32(b7)+3)))
	xW = b7 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xW
	Yc = Yb & 255
	if 0 <= Yb {
		goto v5
	}
	if aq == xW {
		gH = aq
		goto aD
	}
	Yd = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+4)))
	xX = b7 + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = xX
	if uint32(Yd) <= 15 {
		goto v6
	}
	gH = xX
aD:
	avx = *(*int32)(unsafe.Add(a, uint32(e)))
	avy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 8524629
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = avy + gH - avx
	Ye = g + 32
	avz = m.G0
	Yf = 16
	xY = avz - Yf
	m.G0 = xY
	*(*int32)(unsafe.Add(a, uint32(xY)+12)) = Ye
	m.StepsLeft = b - 1
	Yg = Fn5133(m, 8452102, Ye)
	a = m.M
	b = m.StepsLeft
	m.G0 = xY + Yf
	if Yg == 0 {
		goto fq
	}
	Yh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Yi = *(*int32)(unsafe.Add(a, uint32(Yh)))
	*(*int32)(unsafe.Add(a, uint32(Yh))) = Yg
	if Yi == 0 {
		goto fq
	}
	m.StepsLeft = b - 1
	Fn1062(m, Yi)
	a = m.M
	b = m.StepsLeft
fq:
	aI = 0
	goto k
ff:
	Xr = 0
	m.StepsLeft = b - 1
	xE = Fn1061(m, xD*136)
	a = m.M
	b = m.StepsLeft
	if xE == Xr {
		oo = Xr
		goto b6
	}
	Xs = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if Xs == 0 {
		goto fr
	}
	xF = 136
	B = xE
	v = xF
v7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xt = 0
	aAr = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aAr
	aAs = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(B))) = aAs
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = hc
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = hc
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = hc
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = hc
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = hc
	*(*int64)(unsafe.Add(a, uint32(B)+56)) = hc
	*(*uint8)(unsafe.Add(a, uint32(B)+64)) = uint8(Xt)
	avd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+64)))
	if avd == Xt {
		goto fs
	}
	ave = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ave
	avf = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = avf
	avg = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = avg
	Xu = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Xu == 1 {
		goto v8
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = Xu
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 1
ft:
	aAt = *(*int64)(unsafe.Add(a, uint32(v)+56))
	*(*int64)(unsafe.Add(a, uint32(B)+56)) = aAt
	aAu = *(*int64)(unsafe.Add(a, uint32(v)+48))
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = aAu
	aAv = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = aAv
	aAw = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = aAw
	avi = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+64)) = uint8(avi)
	avj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+64)))
	if avj == 0 {
		goto fs
	}
	Xw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Xw != 1 {
		goto v9
	}
wa:
	avk = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+64)) = uint8(avk)
fs:
	avl = *(*int32)(unsafe.Add(a, uint32(v)+72))
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = avl
	avm = *(*int32)(unsafe.Add(a, uint32(v)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = avm
	avn = *(*int32)(unsafe.Add(a, uint32(v)+84))
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = avn
	Xx = *(*int32)(unsafe.Add(a, uint32(v)+76))
	Xy = v + 88
	if Xx == Xy {
		goto wb
	}
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = Xx
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = Xy
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = 34359738368
fu:
	avq = *(*int32)(unsafe.Add(a, uint32(v)+120))
	*(*int32)(unsafe.Add(a, uint32(B)+120)) = avq
	avr = *(*int32)(unsafe.Add(a, uint32(v)+128))
	*(*int32)(unsafe.Add(a, uint32(B)+128)) = avr
	avs = *(*int32)(unsafe.Add(a, uint32(v)+132))
	*(*int32)(unsafe.Add(a, uint32(B)+132)) = avs
	XB = *(*int32)(unsafe.Add(a, uint32(v)+124))
	if XB == 1 {
		goto wc
	}
	*(*int32)(unsafe.Add(a, uint32(B)+124)) = XB
	*(*int32)(unsafe.Add(a, uint32(v)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+124)) = 1
fv:
	XD = 136
	XE = v + XD
	if uint32(XE) < uint32(Xs*xF+xF) {
		B = B + XD
		v = XE
		goto v7
	}
	XF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if XF == 0 {
		goto fr
	}
	XG = *(*int32)(unsafe.Add(a, uint32(ay)))
	eH = XG
wd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XH = *(*int32)(unsafe.Add(a, uint32(eH+124)))
	if XH != 1 {
		goto we
	}
wf:
	XI = *(*int32)(unsafe.Add(a, uint32(eH+76)))
	if XI != eH+88 {
		goto wg
	}
wh:
	avu = int32(*(*uint8)(unsafe.Add(a, uint32(eH - -64))))
	if avu == 0 {
		goto fw
	}
	XJ = *(*int32)(unsafe.Add(a, uint32(eH+20)))
	if XJ == 1 {
		goto fw
	}
	m.StepsLeft = b - 1
	Fn1062(m, XJ)
	a = m.M
	b = m.StepsLeft
fw:
	XK = eH + 136
	if uint32(XK) < uint32(XG+XF*136) {
		eH = XK
		goto wd
	}
fr:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = xD
	*(*int32)(unsafe.Add(a, uint32(ay))) = xE
	oo = 1
	goto b6
vN:
	W2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	xv = W2 + W1
	if base.B2i32(uint32(xv) < uint32(W2))|base.B2i32(7895160 < uint32(xv)) != 0 {
		xC = 0
		goto fo
	}
	W3 = 0
	W4 = (W3 - base.I32_clz(xv*136-1)) & 31
	if uint32(W4) < 8 {
		xC = W3
		goto fo
	}
	W5 = 136
	W6 = base.I32_div_u_s(int32(1)<<(uint(W4)%32), W5)
	auR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if auR != W5 {
		on = W6
		goto fg
	}
	xD = W6
	goto ff
vP:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 1
	Xc = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if Xc == 0 {
		goto fk
	}
	auY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	base.MemoryCopy(m, int32(1), auY, Xc)
	goto fk
vQ:
	m.StepsLeft = b - 1
	Fn1062(m, Xd)
	a = m.M
	b = m.StepsLeft
	goto vR
vS:
	Xg = A + 88
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = Xg
	au5 = *(*int32)(unsafe.Add(a, uint32(u)+80))
	Xh = au5 << 2
	if Xh == 0 {
		goto fl
	}
	au6 = *(*int32)(unsafe.Add(a, uint32(u)+76))
	base.MemoryCopy(m, Xg, au6, Xh)
	goto fl
vT:
	*(*int32)(unsafe.Add(a, uint32(A)+124)) = 1
	Xj = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if Xj == 0 {
		goto fm
	}
	ava = *(*int32)(unsafe.Add(a, uint32(u)+124))
	base.MemoryCopy(m, int32(1), ava, Xj)
	goto fm
vV:
	m.StepsLeft = b - 1
	Fn1062(m, Xn)
	a = m.M
	b = m.StepsLeft
	goto vW
vX:
	m.StepsLeft = b - 1
	Fn1062(m, Xo)
	a = m.M
	b = m.StepsLeft
	goto vY
v8:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 1
	Xv = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if Xv == 0 {
		goto ft
	}
	avh = *(*int32)(unsafe.Add(a, uint32(v)+20))
	base.MemoryCopy(m, int32(1), avh, Xv)
	goto ft
v9:
	m.StepsLeft = b - 1
	Fn1062(m, Xw)
	a = m.M
	b = m.StepsLeft
	goto wa
wb:
	Xz = B + 88
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = Xz
	avo = *(*int32)(unsafe.Add(a, uint32(v)+80))
	XA = avo << 2
	if XA == 0 {
		goto fu
	}
	avp = *(*int32)(unsafe.Add(a, uint32(v)+76))
	base.MemoryCopy(m, Xz, avp, XA)
	goto fu
wc:
	*(*int32)(unsafe.Add(a, uint32(B)+124)) = 1
	XC = *(*int32)(unsafe.Add(a, uint32(v)+128))
	if XC == 0 {
		goto fv
	}
	avt = *(*int32)(unsafe.Add(a, uint32(v)+124))
	base.MemoryCopy(m, int32(1), avt, XC)
	goto fv
we:
	m.StepsLeft = b - 1
	Fn1062(m, XH)
	a = m.M
	b = m.StepsLeft
	goto wf
wg:
	m.StepsLeft = b - 1
	Fn1062(m, XI)
	a = m.M
	b = m.StepsLeft
	goto wh
fp:
	axg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if axg == 0 {
		goto t
	}
	axh = *(*int32)(unsafe.Add(a, uint32(g)+192))
	axi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	axj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	axk = *(*int32)(unsafe.Add(a, uint32(e)))
	if axh == axi+axj-axk {
		goto wi
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 8478239
	aaF = g - -64
	axl = m.G0
	gO = axl - 16
	m.G0 = gO
	*(*int32)(unsafe.Add(a, uint32(gO)+12)) = aaF
	m.StepsLeft = b - 1
	yR = Fn5133(m, 8471808, aaF)
	a = m.M
	b = m.StepsLeft
	if yR != 0 {
		goto wj
	}
wk:
	m.G0 = gO + 16
	aI = 0
	goto k
vZ:
	du = o + 160
	avw = *(*int32)(unsafe.Add(a, uint32(o)+164))
	XL = dW - avw
	xG = 1
	if XL != xG {
		goto wl
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if xJ == 8 {
		xO = xG
		goto fx
	}
	jm = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if jm == 0 {
		goto wm
	}
	if 134217727 < uint32(jm) {
		goto wn
	}
	xK = 1
	XR = jm << 4
	op = jm
	jn = xJ
	oq = jm<<(uint(xK)%32) | base.B2i32(7 < uint32(xK<<(uint(0-base.I32_clz(XR-xK))%32)-XR))
fy:
	m.StepsLeft = b - 1
	xL = Fn1061(m, oq<<3)
	a = m.M
	b = m.StepsLeft
	if xL == 0 {
		goto wo
	}
	if op != 0 {
		goto wp
	}
wq:
	m.StepsLeft = b - 1
	Fn1062(m, jn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = oq
	*(*int32)(unsafe.Add(a, uint32(du))) = xL
wr:
	xS = 1
fz:
	or = xS
b7:
	if or != 0 {
		goto v0
	}
	aI = 0
	goto k
fx:
	m.StepsLeft = b - 1
	xP = Fn1061(m, xO<<3)
	a = m.M
	b = m.StepsLeft
	if xP == 0 {
		goto ws
	}
	XU = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if XU != 0 {
		goto wt
	}
wu:
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = xO
	*(*int32)(unsafe.Add(a, uint32(du))) = xP
	goto wr
wl:
	xH = *(*int32)(unsafe.Add(a, uint32(du)+4))
	xI = XL + xH
	if base.B2i32(uint32(xI) < uint32(xH))|base.B2i32(134217727 < uint32(xI)) != 0 {
		xS = 0
		goto fz
	}
	XM = 0
	XN = 3
	XO = (XM - base.I32_clz(xI<<(uint(XN)%32)-1)) & 31
	if uint32(XO) < uint32(XN) {
		xS = XM
		goto fz
	}
	XP = int32(uint32(int32(1)<<(uint(XO)%32)) >> 3)
	XQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if XQ != 8 {
		op = xH
		jn = XQ
		oq = XP
		goto fy
	}
	xO = XP
	goto fx
wm:
	op = 0
	jn = xJ
	oq = xG
	goto fy
wn:
	or = 0
	goto b7
wo:
	or = 0
	goto b7
wp:
	xM = jn
	xN = xL
wv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAx = *(*int64)(unsafe.Add(a, uint32(xM)))
	*(*int64)(unsafe.Add(a, uint32(xN))) = aAx
	XS = 8
	XT = xM + XS
	if uint32(XT) < uint32(jn+op<<3) {
		xM = XT
		xN = xN + XS
		goto wv
	}
	goto wq
ws:
	or = 0
	goto b7
wt:
	XV = 8
	xQ = XV
	xR = xP
ww:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAy = *(*int64)(unsafe.Add(a, uint32(xQ)))
	*(*int64)(unsafe.Add(a, uint32(xR))) = aAy
	XW = 8
	XX = xQ + XW
	if uint32(XX) < uint32(XU<<3+XV) {
		xQ = XX
		xR = xR + XW
		goto ww
	}
	goto wu
b:
	aaB = *(*int32)(unsafe.Add(a, uint32(g)+396))
	if aaB != 1 {
		goto wx
	}
wy:
	aaC = *(*int32)(unsafe.Add(a, uint32(g)+348))
	if XZ != aaC {
		goto wz
	}
wA:
	axf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+336)))
	if axf == 0 {
		goto fA
	}
	aaD = *(*int32)(unsafe.Add(a, uint32(g)+292))
	if aaD == 1 {
		goto fA
	}
	m.StepsLeft = b - 1
	Fn1062(m, aaD)
	a = m.M
	b = m.StepsLeft
fA:
	if ad == 0 {
		goto wB
	}
	aaE = X0 + 1
	if aaE != dW {
		X0 = aaE
		goto v1
	}
	goto fp
b8:
	awh = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if awh != 0 {
		goto fB
	}
	yu = *(*int32)(unsafe.Add(a, uint32(g)+276))
	Zt = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if uint32(yu) < uint32(Zt) {
		goto wC
	}
	awn = m.G0
	oE = awn - 16
	m.G0 = oE
	*(*int32)(unsafe.Add(a, uint32(oE)+4)) = Zt
	*(*int32)(unsafe.Add(a, uint32(oE))) = yu
	m.StepsLeft = b - 1
	awo = Fn10873(m, 8584077, oE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = awo
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	if Y2 != 0 {
		goto wD
	}
	Zg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	yo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Zg == yo {
		goto wE
	}
	Zm = 1
	awd = int32(*(*uint8)(unsafe.Add(a, uint32(yo))))
	Zn = yo + Zm
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Zn
	if awd == 0 {
		goto wF
	}
	awe = *(*int32)(unsafe.Add(a, uint32(e)))
	awf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+132)) = 8523114
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = Zn + awf - awe
	yr = 0
	Zo = g + 128
	awg = m.G0
	Zp = 16
	ys = awg - Zp
	m.G0 = ys
	*(*int32)(unsafe.Add(a, uint32(ys)+12)) = Zo
	m.StepsLeft = b - 1
	Zq = Fn5133(m, 8452102, Zo)
	a = m.M
	b = m.StepsLeft
	m.G0 = ys + Zp
	if Zq == 0 {
		ad = yr
		goto b
	}
	Zr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)))
	*(*int32)(unsafe.Add(a, uint32(Zr))) = Zq
	if Zs == 0 {
		ad = yr
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, Zs)
	a = m.M
	b = m.StepsLeft
	ad = yr
	goto b
fD:
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = -1
	Y2 = jo & 4
	goto fC
b9:
	avK = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if uint32(avK) <= uint32(js) {
		goto wG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = js
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(XY))) = eP
	*(*int64)(unsafe.Add(a, uint32(XY)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = eP
	*(*int64)(unsafe.Add(a, uint32(g)+224)) = 4294967296
	afL = 510
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = afL
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = afL
	avO = *(*int32)(unsafe.Add(a, uint32(o)+48))
	avP = int32(*(*uint8)(unsafe.Add(a, uint32(avO+js*112))))
	*(*int64)(unsafe.Add(a, uint32(g)+440)) = eP
	*(*int64)(unsafe.Add(a, uint32(g)+432)) = eP
	*(*int64)(unsafe.Add(a, uint32(g)+424)) = eP
	*(*int64)(unsafe.Add(a, uint32(g)+416)) = eP
	if avP == 1 {
		goto wH
	}
	hd = 254
wI:
	*(*int64)(unsafe.Add(a, uint32(g)+408)) = hd
	*(*int64)(unsafe.Add(a, uint32(g)+168)) = hd
	m.StepsLeft = b - 1
	avQ = Fn7150(m, e, o, g+168, g+416)
	a = m.M
	b = m.StepsLeft
	if avQ == 0 {
		goto fE
	}
	avR = *(*int32)(unsafe.Add(a, uint32(g)+236))
	avS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gJ = avS - jr
	YQ = *(*int32)(unsafe.Add(a, uint32(g)+232))
	if uint32(avR) < uint32(gJ+YQ) {
		goto wJ
	}
	YY = YQ
wK:
	if gJ != 0 {
		goto wL
	}
wM:
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = hd
	avV = *(*int32)(unsafe.Add(a, uint32(g)+232))
	YZ = avV + gJ
	*(*int32)(unsafe.Add(a, uint32(g)+232)) = YZ
	avW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+440)))
	if avW != 0 {
		goto wN
	}
	yi = 2
wO:
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = yi
	avX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+336)))
	if avX != 0 {
		goto wP
	}
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = YZ
	*(*int32)(unsafe.Add(a, uint32(g)+288)) = yi
	avY = *(*int32)(unsafe.Add(a, uint32(g)+236))
	*(*int32)(unsafe.Add(a, uint32(g)+300)) = avY
	Y0 = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if Y0 != 1 {
		goto wQ
	}
wR:
	aAB = *(*int64)(unsafe.Add(a, uint32(eI)))
	*(*int64)(unsafe.Add(a, uint32(os))) = aAB
	aAC = *(*int64)(unsafe.Add(a, uint32(eI)+8))
	*(*int64)(unsafe.Add(a, uint32(os)+8)) = aAC
	aAD = *(*int64)(unsafe.Add(a, uint32(eI)+16))
	*(*int64)(unsafe.Add(a, uint32(os)+16)) = aAD
	aAE = *(*int64)(unsafe.Add(a, uint32(eI)+24))
	*(*int64)(unsafe.Add(a, uint32(os)+24)) = aAE
	*(*int32)(unsafe.Add(a, uint32(g)+292)) = Y0
	avZ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+336)) = uint8(avZ)
	yj = jo & 4
	if jp != 0 {
		Y2 = yj
		goto fC
	}
	if yj != 0 {
		goto wS
	}
	afM = 224
wT:
	yt = base.B2i32(yj == 0)
	eQ = afM
	goto b8
bm:
	jr = ox
	js = int32(int64(oz<<(uint(oA)%32)) | int64(oy))
	goto b9
fF:
	if uint32(jo) <= 7 {
		goto wU
	}
	avH = *(*int32)(unsafe.Add(a, uint32(e)))
	avI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 8524596
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = avI + aH - avH
	YG = g + 48
	avJ = m.G0
	YH = 16
	x6 = avJ - YH
	m.G0 = x6
	*(*int32)(unsafe.Add(a, uint32(x6)+12)) = YG
	m.StepsLeft = b - 1
	YI = Fn5133(m, 8452102, YG)
	a = m.M
	b = m.StepsLeft
	m.G0 = x6 + YH
	if YI == 0 {
		goto fG
	}
	YJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	YK = *(*int32)(unsafe.Add(a, uint32(YJ)))
	*(*int32)(unsafe.Add(a, uint32(YJ))) = YI
	if YK == 0 {
		goto fG
	}
	m.StepsLeft = b - 1
	Fn1062(m, YK)
	a = m.M
	b = m.StepsLeft
fG:
	aI = 0
	goto k
bn:
	aH = ou
	jo = int32(int64(ow<<(uint(ov)%32)) | int64(ot))
	goto fF
v6:
	aH = xX
	jo = Yc<<21&266338304 | Yd<<28 | Ya
	goto fF
v2:
	ot = X3
	ou = xT
	ov = 0
	ow = X2
	goto bn
v3:
	ot = X4
	ou = xU
	ov = 7
	ow = X6
	goto bn
v4:
	ot = X7
	ou = xV
	ov = 14
	ow = X9
	goto bn
v5:
	ot = Ya
	ou = xW
	ov = 21
	ow = Yc
	goto bn
wU:
	base.MemoryFill(m, g+272, int32(0), int32(120))
	*(*int32)(unsafe.Add(a, uint32(g)+356)) = 8
	*(*int64)(unsafe.Add(a, uint32(g)+280)) = 510
	*(*int64)(unsafe.Add(a, uint32(g)+400)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+348)) = XZ
	*(*int64)(unsafe.Add(a, uint32(g)+392)) = 4294967296
	jp = jo & 3
	switch jp - 1 {
	case 0:
		Yj = jp
		goto fH
	default:
	case 2:
		goto wV
	}
	switch jp {
	case 0, 2:
		goto wW
	default:
		goto fD
	}
fH:
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = Yj
	goto fD
wV:
	Yj = 2
	goto fH
wW:
	avA = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if avA == 0 {
		goto wX
	}
	Yp = 0
	if jp != 2 {
		goto wY
	}
	if aq == aH {
		gI = aq
		goto aE
	}
	Yq = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	x1 = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x1
	Yr = Yq & 255
	Ys = 0
	if Ys <= Yq {
		ox = x1
		oy = Ys
		oz = Yr
		oA = Yp
		goto bm
	}
	if x1 == aq {
		gI = aq
		goto aE
	}
	Yt = Yr & 127
	Yu = int32(*(*int8)(unsafe.Add(a, uint32(aH)+1)))
	x2 = aH + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x2
	Yv = Yu & 255
	if 0 <= Yu {
		goto wZ
	}
	if x2 == aq {
		gI = aq
		goto aE
	}
	Yw = Yv<<7&16256 | Yt
	Yx = int32(*(*int8)(unsafe.Add(a, uint32(aH)+2)))
	x3 = aH + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x3
	Yy = Yx & 255
	if 0 <= Yx {
		goto w0
	}
	if x3 == aq {
		gI = aq
		goto aE
	}
	Yz = Yy<<14&2080768 | Yw
	YA = int32(*(*int8)(unsafe.Add(a, uint32(aH)+3)))
	x4 = aH + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x4
	YB = YA & 255
	if 0 <= YA {
		goto w1
	}
	if x4 == aq {
		gI = aq
		goto aE
	}
	YC = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	x5 = aH + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x5
	if uint32(YC) <= 15 {
		goto w2
	}
	gI = x5
aE:
	avE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	avF = *(*int32)(unsafe.Add(a, uint32(e)))
	avG = m.G0
	jq = avG - 16
	m.G0 = jq
	*(*int32)(unsafe.Add(a, uint32(jq)+4)) = 8400763
	*(*int32)(unsafe.Add(a, uint32(jq))) = avE + gI - avF
	m.StepsLeft = b - 1
	YD = Fn5132(m, 8452102, jq)
	a = m.M
	b = m.StepsLeft
	if YD == 0 {
		goto fI
	}
	YE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	YF = *(*int32)(unsafe.Add(a, uint32(YE)))
	*(*int32)(unsafe.Add(a, uint32(YE))) = YD
	if YF == 0 {
		goto fI
	}
	m.StepsLeft = b - 1
	Fn1062(m, YF)
	a = m.M
	b = m.StepsLeft
fI:
	m.G0 = jq + 16
	ad = 0
	goto b
wX:
	avB = *(*int32)(unsafe.Add(a, uint32(e)))
	avC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = 8514783
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = avC + aH - avB
	xZ = 0
	Yk = g + 160
	avD = m.G0
	Yl = 16
	x0 = avD - Yl
	m.G0 = x0
	*(*int32)(unsafe.Add(a, uint32(x0)+12)) = Yk
	m.StepsLeft = b - 1
	Ym = Fn5133(m, 8452102, Yk)
	a = m.M
	b = m.StepsLeft
	m.G0 = x0 + Yl
	if Ym == 0 {
		ad = xZ
		goto b
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Yo = *(*int32)(unsafe.Add(a, uint32(Yn)))
	*(*int32)(unsafe.Add(a, uint32(Yn))) = Ym
	if Yo == 0 {
		ad = xZ
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, Yo)
	a = m.M
	b = m.StepsLeft
	ad = xZ
	goto b
wY:
	jr = aH
	js = Yp
	goto b9
w2:
	jr = x5
	js = YB<<21&266338304 | YC<<28 | Yz
	goto b9
wZ:
	ox = x2
	oy = Yt
	oz = Yv
	oA = 7
	goto bm
w0:
	ox = x3
	oy = Yw
	oz = Yy
	oA = 14
	goto bm
w1:
	ox = x4
	oy = Yz
	oz = YB
	oA = 21
	goto bm
wG:
	avL = *(*int32)(unsafe.Add(a, uint32(e)))
	avM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = 8413024
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = jr + avM - avL
	x7 = 0
	YL = g + 176
	avN = m.G0
	YM = 16
	x8 = avN - YM
	m.G0 = x8
	*(*int32)(unsafe.Add(a, uint32(x8)+12)) = YL
	m.StepsLeft = b - 1
	YN = Fn5133(m, 8452102, YL)
	a = m.M
	b = m.StepsLeft
	m.G0 = x8 + YM
	if YN == 0 {
		ad = x7
		goto b
	}
	YO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	YP = *(*int32)(unsafe.Add(a, uint32(YO)))
	*(*int32)(unsafe.Add(a, uint32(YO))) = YN
	if YP == 0 {
		ad = x7
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, YP)
	a = m.M
	b = m.StepsLeft
	ad = x7
	goto b
wH:
	hd = 252
	goto wI
wP:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	Y1 = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if Y1 != 1 {
		goto w3
	}
w4:
	ad = 0
	goto b
wJ:
	YR = 1
	if gJ != YR {
		goto w5
	}
	yb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if yb == 1 {
		yg = YR
		goto fJ
	}
	yc = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if yc == 0 {
		goto w6
	}
	if 1073741823 < uint32(yc) {
		goto w7
	}
	yd = 1
	ye = yc << (uint(yd) % 32)
	yf = yb
	oB = ye | base.B2i32(ye != yd<<(uint(0-base.I32_clz(ye-yd))%32))
fK:
	m.StepsLeft = b - 1
	YV = Fn1064(m, yf, oB)
	a = m.M
	b = m.StepsLeft
	if YV == 0 {
		goto w8
	}
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = oB
	*(*int32)(unsafe.Add(a, uint32(dv))) = YV
	YW = 1
w9:
	jt = YW
bo:
	if jt == 0 {
		goto fE
	}
	avT = *(*int32)(unsafe.Add(a, uint32(g)+232))
	YY = avT
	goto wK
fJ:
	m.StepsLeft = b - 1
	yh = Fn1061(m, yg)
	a = m.M
	b = m.StepsLeft
	if yh == 0 {
		goto xa
	}
	YX = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if YX != 0 {
		goto xb
	}
xc:
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = yg
	*(*int32)(unsafe.Add(a, uint32(dv))) = yh
	jt = 1
	goto bo
w5:
	YS = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	x9 = YS + gJ
	if base.B2i32(uint32(x9) < uint32(YS))|base.B2i32(1073741823 < uint32(x9)) != 0 {
		YW = 0
		goto w9
	}
	ya = 1
	YT = ya << (uint(0-base.I32_clz(x9-ya)) % 32)
	YU = *(*int32)(unsafe.Add(a, uint32(dv)))
	if YU != ya {
		yf = YU
		oB = YT
		goto fK
	}
	yg = YT
	goto fJ
w6:
	yf = yb
	oB = 1
	goto fK
w7:
	jt = 0
	goto bo
w8:
	jt = 0
	goto bo
xa:
	jt = 0
	goto bo
xb:
	base.MemoryCopy(m, yh, int32(1), YX)
	goto xc
wL:
	avU = *(*int32)(unsafe.Add(a, uint32(g)+228))
	base.MemoryCopy(m, avU+YY, jr, gJ)
	goto wM
wN:
	*(*int64)(unsafe.Add(a, uint32(eI))) = hd
	aAz = *(*int64)(unsafe.Add(a, uint32(g)+424))
	*(*int64)(unsafe.Add(a, uint32(eI)+8)) = aAz
	aAA = *(*int64)(unsafe.Add(a, uint32(g)+432))
	*(*int64)(unsafe.Add(a, uint32(eI)+16)) = aAA
	*(*int64)(unsafe.Add(a, uint32(g)+416)) = hd
	yi = 1
	goto wO
wQ:
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+228)) = 1
	goto wR
wS:
	afM = 225
	goto wT
w3:
	m.StepsLeft = b - 1
	Fn1062(m, Y1)
	a = m.M
	b = m.StepsLeft
	goto w4
wD:
	av0 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+224)) = 510
	ju = g + 224
	av1 = m.G0
	b8 = av1 - 32
	m.G0 = b8
	Y3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	yk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y3 == yk {
		goto xd
	}
	jv = 1
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(yk))))
	Y7 = yk + jv
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y7
	pS = base.I64_extend_i32_u(yl)
	switch yl - 99 {
	case 0, 1:
		goto xe
	default:
	case 6, 17:
		goto xf
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto xg
	case 12, 13:
		goto xh
	case 25, 26, 27, 28:
		goto xi
	}
	av4 = *(*int32)(unsafe.Add(a, uint32(e)))
	av5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b8)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = av5 + Y7 - av4
	oD = 0
	m.StepsLeft = b - 1
	Y8 = Fn5132(m, 8452102, b8+16)
	a = m.M
	b = m.StepsLeft
	if Y8 == oD {
		bz = oD
		goto z
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Za = *(*int32)(unsafe.Add(a, uint32(Y9)))
	*(*int32)(unsafe.Add(a, uint32(Y9))) = Y8
	if Za == 0 {
		bz = oD
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, Za)
	a = m.M
	b = m.StepsLeft
	bz = oD
z:
	m.G0 = b8 + 32
	if bz == 0 {
		goto xj
	}
	afQ = *(*int64)(unsafe.Add(a, uint32(g)+224))
	if uint64(afQ&510) <= 237 {
		goto xk
	}
	av6 = *(*int32)(unsafe.Add(a, uint32(e)))
	av7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = av7 + av8 - av6
	Zb = g + 144
	av9 = m.G0
	Zc = 16
	yn = av9 - Zc
	m.G0 = yn
	*(*int32)(unsafe.Add(a, uint32(yn)+12)) = Zb
	m.StepsLeft = b - 1
	Zd = Fn5133(m, 8452102, Zb)
	a = m.M
	b = m.StepsLeft
	m.G0 = yn + Zc
	if Zd == 0 {
		goto fL
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)))
	*(*int32)(unsafe.Add(a, uint32(Ze))) = Zd
	if Zf == 0 {
		goto fL
	}
	m.StepsLeft = b - 1
	Fn1062(m, Zf)
	a = m.M
	b = m.StepsLeft
fL:
	ad = 0
	goto b
xd:
	av2 = *(*int32)(unsafe.Add(a, uint32(e)))
	av3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(b8))) = av3 + Y3 - av2
	oC = 0
	m.StepsLeft = b - 1
	Y4 = Fn5132(m, 8452102, b8)
	a = m.M
	b = m.StepsLeft
	if Y4 == oC {
		bz = oC
		goto z
	}
	Y5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y6 = *(*int32)(unsafe.Add(a, uint32(Y5)))
	*(*int32)(unsafe.Add(a, uint32(Y5))) = Y4
	if Y6 == 0 {
		bz = oC
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y6)
	a = m.M
	b = m.StepsLeft
	bz = oC
	goto z
xi:
	*(*int64)(unsafe.Add(a, uint32(ju))) = pS << 1
	bz = jv
	goto z
xg:
	afP = 1
	*(*int64)(unsafe.Add(a, uint32(ju))) = pS<<(uint(afP)%64) | afP
	bz = jv
	goto z
xe:
	*(*int64)(unsafe.Add(a, uint32(b8)+24)) = 510
	m.StepsLeft = b - 1
	ym = Fn7080(m, e, av0, base.B2i32(yl == 99), b8+24)
	a = m.M
	b = m.StepsLeft
	if ym == 0 {
		bz = ym
		goto z
	}
	aAF = *(*int64)(unsafe.Add(a, uint32(b8)+24))
	*(*int64)(unsafe.Add(a, uint32(ju))) = aAF
	bz = ym
	goto z
xf:
	afO = 1
	*(*int64)(unsafe.Add(a, uint32(ju))) = pS<<(uint(afO)%64) | afO
	bz = jv
	goto z
xh:
	afN = 1
	*(*int64)(unsafe.Add(a, uint32(ju))) = pS<<(uint(afN)%64) | afN
	bz = jv
	goto z
xj:
	ad = 0
	goto b
xk:
	yt = 0
	eQ = afQ
	goto b8
wE:
	awa = *(*int32)(unsafe.Add(a, uint32(e)))
	awb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = 8523135
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Zg + awb - awa
	yp = 0
	Zh = g + 80
	awc = m.G0
	Zi = 16
	yq = awc - Zi
	m.G0 = yq
	*(*int32)(unsafe.Add(a, uint32(yq)+12)) = Zh
	m.StepsLeft = b - 1
	Zj = Fn5133(m, 8452102, Zh)
	a = m.M
	b = m.StepsLeft
	m.G0 = yq + Zi
	if Zj == 0 {
		ad = yp
		goto b
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)))
	*(*int32)(unsafe.Add(a, uint32(Zk))) = Zj
	if Zl == 0 {
		ad = yp
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, Zl)
	a = m.M
	b = m.StepsLeft
	ad = yp
	goto b
wF:
	yt = Zm
	eQ = 224
	goto b8
fB:
	*(*int64)(unsafe.Add(a, uint32(g)+280)) = eQ
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cN == b9 {
		gK = cN
		goto aF
	}
	Zv = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	yv = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yv
	Zw = Zv & 255
	Zx = 0
	if Zx <= Zv {
		goto xl
	}
	if yv == cN {
		gK = cN
		goto aF
	}
	Zy = Zw & 127
	Zz = int32(*(*int8)(unsafe.Add(a, uint32(b9)+1)))
	yw = b9 + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yw
	ZA = Zz & 255
	if 0 <= Zz {
		goto xm
	}
	if yw == cN {
		gK = cN
		goto aF
	}
	ZB = ZA<<7&16256 | Zy
	ZC = int32(*(*int8)(unsafe.Add(a, uint32(b9)+2)))
	yx = b9 + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yx
	ZD = ZC & 255
	if 0 <= ZC {
		goto xn
	}
	if yx == cN {
		gK = cN
		goto aF
	}
	ZE = ZD<<14&2080768 | ZB
	ZF = int32(*(*int8)(unsafe.Add(a, uint32(b9)+3)))
	yy = b9 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yy
	ZG = ZF & 255
	if 0 <= ZF {
		goto xo
	}
	if yy == cN {
		gK = cN
		goto aF
	}
	ZH = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+4)))
	yz = b9 + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yz
	if uint32(ZH) <= 15 {
		goto xp
	}
	gK = yz
aF:
	awp = *(*int32)(unsafe.Add(a, uint32(e)))
	awq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = 8498810
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = awq + gK - awp
	yA = 0
	ZI = g + 96
	awr = m.G0
	ZJ = 16
	yB = awr - ZJ
	m.G0 = yB
	*(*int32)(unsafe.Add(a, uint32(yB)+12)) = ZI
	m.StepsLeft = b - 1
	ZK = Fn5133(m, 8452102, ZI)
	a = m.M
	b = m.StepsLeft
	m.G0 = yB + ZJ
	if ZK == 0 {
		ad = yA
		goto b
	}
	ZL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)))
	*(*int32)(unsafe.Add(a, uint32(ZL))) = ZK
	if ZM == 0 {
		ad = yA
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ZM)
	a = m.M
	b = m.StepsLeft
	ad = yA
	goto b
wC:
	*(*int64)(unsafe.Add(a, uint32(g)+216)) = eQ
	awi = *(*int32)(unsafe.Add(a, uint32(o)+48))
	Zu = 112
	afR = *(*int64)(unsafe.Add(a, uint32(awi+yu*Zu)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+208)) = afR
	awj = *(*int32)(unsafe.Add(a, uint32(e)))
	awk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	awl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = eQ
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = afR
	m.StepsLeft = b - 1
	awm = Fn7388(m, e, o, awk+awl-awj, g+120, g+Zu)
	a = m.M
	b = m.StepsLeft
	if awm != 0 {
		goto fB
	}
	ad = 0
	goto b
fM:
	if 10000001 <= uint32(dx) {
		goto xq
	}
	if yt != 0 {
		goto xr
	}
	*(*int32)(unsafe.Add(a, uint32(g)+392)) = dx
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = 2
	if dx != 0 {
		goto xs
	}
	aag = jw
xt:
	awO = *(*int32)(unsafe.Add(a, uint32(g)+404))
	gN = aag - jw
	aah = *(*int32)(unsafe.Add(a, uint32(g)+400))
	if uint32(awO) < uint32(gN+aah) {
		goto xu
	}
	aap = aah
xv:
	if gN != 0 {
		goto xw
	}
xx:
	awR = *(*int32)(unsafe.Add(a, uint32(g)+400))
	*(*int32)(unsafe.Add(a, uint32(g)+400)) = awR + gN
fN:
	awS = *(*int32)(unsafe.Add(a, uint32(o)+160))
	awT = *(*int32)(unsafe.Add(a, uint32(o)+164))
	aAG = *(*int64)(unsafe.Add(a, uint32(g)+280))
	*(*int64)(unsafe.Add(a, uint32(awS+awT<<3))) = aAG
	aaq = 1
	awU = *(*int32)(unsafe.Add(a, uint32(o)+164))
	*(*int32)(unsafe.Add(a, uint32(o)+164)) = awU + aaq
	awV = *(*int32)(unsafe.Add(a, uint32(cJ)+36))
	awW = *(*int32)(unsafe.Add(a, uint32(cJ)+40))
	J = awV + awW*136
	y = g + 272
	aar = 0
	aAH = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aAH
	aAI = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(J))) = aAI
	he = 0
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = he
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = he
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = he
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = he
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = he
	*(*int64)(unsafe.Add(a, uint32(J)+56)) = he
	*(*uint8)(unsafe.Add(a, uint32(J)+64)) = uint8(aar)
	awX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+64)))
	if awX == aar {
		goto fO
	}
	awY = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = awY
	awZ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = awZ
	aw0 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = aw0
	aas = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aas == 1 {
		goto xy
	}
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aas
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = 1
fP:
	aAJ = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(J)+56)) = aAJ
	aAK = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = aAK
	aAL = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = aAL
	aAM = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = aAM
	aw2 = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+64)) = uint8(aw2)
	aw3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+64)))
	if aw3 == 0 {
		goto fO
	}
	aau = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aau != 1 {
		goto xz
	}
xA:
	aw4 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+64)) = uint8(aw4)
fO:
	aw5 = *(*int32)(unsafe.Add(a, uint32(y)+72))
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = aw5
	aw6 = *(*int32)(unsafe.Add(a, uint32(y)+80))
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = aw6
	aw7 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = aw7
	aav = *(*int32)(unsafe.Add(a, uint32(y)+76))
	aaw = g + 360
	if aav == aaw {
		goto xB
	}
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = aav
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = aaw
	*(*int64)(unsafe.Add(a, uint32(y)+80)) = 34359738368
fQ:
	axa = *(*int32)(unsafe.Add(a, uint32(y)+120))
	*(*int32)(unsafe.Add(a, uint32(J)+120)) = axa
	axb = *(*int32)(unsafe.Add(a, uint32(y)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = axb
	axc = *(*int32)(unsafe.Add(a, uint32(y)+132))
	*(*int32)(unsafe.Add(a, uint32(J)+132)) = axc
	aaz = *(*int32)(unsafe.Add(a, uint32(y)+124))
	if aaz == 1 {
		goto xC
	}
	*(*int32)(unsafe.Add(a, uint32(J)+124)) = aaz
	*(*int32)(unsafe.Add(a, uint32(y)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+124)) = 1
fR:
	axe = *(*int32)(unsafe.Add(a, uint32(cJ)+40))
	*(*int32)(unsafe.Add(a, uint32(cJ)+40)) = axe + 1
	ad = aaq
	goto b
bp:
	jw = oF
	dx = int32(int64(oG<<(uint(oH)%32)) | int64(oI))
	goto fM
xp:
	jw = yz
	dx = ZG<<21&266338304 | ZH<<28 | ZE
	goto fM
xl:
	oF = yv
	oG = Zw
	oH = 0
	oI = Zx
	goto bp
xm:
	oF = yw
	oG = ZA
	oH = 7
	oI = Zy
	goto bp
xn:
	oF = yx
	oG = ZD
	oH = 14
	oI = ZB
	goto bp
xo:
	oF = yy
	oG = ZG
	oH = 21
	oI = ZE
	goto bp
xq:
	aws = *(*int32)(unsafe.Add(a, uint32(e)+12))
	awt = *(*int32)(unsafe.Add(a, uint32(e)))
	awu = m.G0
	jx = awu - 16
	m.G0 = jx
	*(*int32)(unsafe.Add(a, uint32(jx)+4)) = 8413069
	*(*int32)(unsafe.Add(a, uint32(jx))) = aws + jw - awt
	m.StepsLeft = b - 1
	ZN = Fn5132(m, 8452102, jx)
	a = m.M
	b = m.StepsLeft
	if ZN == 0 {
		goto fS
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ZP = *(*int32)(unsafe.Add(a, uint32(ZO)))
	*(*int32)(unsafe.Add(a, uint32(ZO))) = ZN
	if ZP == 0 {
		goto fS
	}
	m.StepsLeft = b - 1
	Fn1062(m, ZP)
	a = m.M
	b = m.StepsLeft
fS:
	m.G0 = jx + 16
	ad = 0
	goto b
xr:
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = 1
	awv = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(awv) < uint32(dx) {
		goto xD
	}
	if dx == 0 {
		goto fN
	}
xE:
	ZQ = dx
xF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cO == ca {
		gL = cO
		goto aG
	}
	ZR = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	yC = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yC
	ZS = ZR & 255
	ZT = 0
	if ZT <= ZR {
		goto xG
	}
	if yC == cO {
		gL = cO
		goto aG
	}
	ZU = ZS & 127
	ZV = int32(*(*int8)(unsafe.Add(a, uint32(ca)+1)))
	yD = ca + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yD
	ZW = ZV & 255
	if 0 <= ZV {
		goto xH
	}
	if yD == cO {
		gL = cO
		goto aG
	}
	ZX = ZW<<7&16256 | ZU
	ZY = int32(*(*int8)(unsafe.Add(a, uint32(ca)+2)))
	yE = ca + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yE
	ZZ = ZY & 255
	if 0 <= ZY {
		goto xI
	}
	if yE == cO {
		gL = cO
		goto aG
	}
	Z0 = ZZ<<14&2080768 | ZX
	Z1 = int32(*(*int8)(unsafe.Add(a, uint32(ca)+3)))
	yF = ca + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yF
	Z2 = Z1 & 255
	if 0 <= Z1 {
		goto xJ
	}
	if yF == cO {
		gL = cO
		goto aG
	}
	Z3 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+4)))
	yG = ca + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yG
	if uint32(Z3) <= 15 {
		goto xK
	}
	gL = yG
aG:
	awy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	awz = *(*int32)(unsafe.Add(a, uint32(e)))
	awA = m.G0
	jy = awA - 16
	m.G0 = jy
	*(*int32)(unsafe.Add(a, uint32(jy)+4)) = 8400124
	*(*int32)(unsafe.Add(a, uint32(jy))) = awy + gL - awz
	m.StepsLeft = b - 1
	Z4 = Fn5132(m, 8452102, jy)
	a = m.M
	b = m.StepsLeft
	if Z4 == 0 {
		goto fT
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z6 = *(*int32)(unsafe.Add(a, uint32(Z5)))
	*(*int32)(unsafe.Add(a, uint32(Z5))) = Z4
	if Z6 == 0 {
		goto fT
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z6)
	a = m.M
	b = m.StepsLeft
fT:
	m.G0 = jy + 16
	ad = 0
	goto b
xD:
	aww = *(*int32)(unsafe.Add(a, uint32(g)+352))
	m.StepsLeft = b - 1
	awx = Fn11123(m, g+348, dx-aww, 16)
	a = m.M
	b = m.StepsLeft
	if awx != 0 {
		goto xE
	}
	ad = 0
	goto b
xL:
	awK = m.G0
	oN = awK - 16
	m.G0 = oN
	*(*int32)(unsafe.Add(a, uint32(oN)+4)) = aab
	*(*int32)(unsafe.Add(a, uint32(oN))) = gM
	m.StepsLeft = b - 1
	awL = Fn10873(m, 8584077, oN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = awL
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	awB = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if uint32(awB) <= uint32(gM) {
		goto xM
	}
	awF = *(*int32)(unsafe.Add(a, uint32(g)+348))
	awG = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(awF+awG<<2))) = gM
	awH = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = awH + 1
	aab = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if uint32(gM) < uint32(aab) {
		goto xN
	}
	goto xL
bq:
	Z7 = oK
	gM = int32(int64(oM<<(uint(oL)%32)) | int64(oJ))
	goto fU
xK:
	Z7 = yG
	gM = Z2<<21&266338304 | Z3<<28 | Z0
	goto fU
xG:
	oJ = ZT
	oK = yC
	oL = 0
	oM = ZS
	goto bq
xH:
	oJ = ZU
	oK = yD
	oL = 7
	oM = ZW
	goto bq
xI:
	oJ = ZX
	oK = yE
	oL = 14
	oM = ZZ
	goto bq
xJ:
	oJ = Z0
	oK = yF
	oL = 21
	oM = Z2
	goto bq
xM:
	awC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	awD = *(*int32)(unsafe.Add(a, uint32(e)))
	awE = m.G0
	jz = awE - 16
	m.G0 = jz
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = 8516852
	*(*int32)(unsafe.Add(a, uint32(jz))) = awC + Z7 - awD
	m.StepsLeft = b - 1
	Z8 = Fn5132(m, 8452102, jz)
	a = m.M
	b = m.StepsLeft
	if Z8 == 0 {
		goto fV
	}
	Z9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aaa = *(*int32)(unsafe.Add(a, uint32(Z9)))
	*(*int32)(unsafe.Add(a, uint32(Z9))) = Z8
	if aaa == 0 {
		goto fV
	}
	m.StepsLeft = b - 1
	Fn1062(m, aaa)
	a = m.M
	b = m.StepsLeft
fV:
	m.G0 = jz + 16
	ad = 0
	goto b
xN:
	awI = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aac = awI + gM<<2
	awJ = *(*int32)(unsafe.Add(a, uint32(aac)))
	*(*int32)(unsafe.Add(a, uint32(aac))) = awJ | 83886080
	aad = ZQ - 1
	if aad != 0 {
		ZQ = aad
		goto xF
	}
	goto fN
xs:
	aae = dx
xO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(g)+248)) = 0
	yH = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+224)) = uint8(yH)
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = eQ
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = eQ
	m.StepsLeft = b - 1
	awM = Fn7150(m, e, o, g+104, g+224)
	a = m.M
	b = m.StepsLeft
	if awM == yH {
		ad = yH
		goto b
	}
	aaf = aae - 1
	if aaf != 0 {
		aae = aaf
		goto xO
	}
	awN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aag = awN
	goto xt
xu:
	aai = 1
	if gN != aai {
		goto xP
	}
	yK = *(*int32)(unsafe.Add(a, uint32(dw)))
	if yK == 1 {
		yP = aai
		goto fW
	}
	yL = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if yL == 0 {
		goto xQ
	}
	if 1073741823 < uint32(yL) {
		goto xR
	}
	yM = 1
	yN = yL << (uint(yM) % 32)
	yO = yK
	oO = yN | base.B2i32(yN != yM<<(uint(0-base.I32_clz(yN-yM))%32))
fX:
	m.StepsLeft = b - 1
	aam = Fn1064(m, yO, oO)
	a = m.M
	b = m.StepsLeft
	if aam == 0 {
		goto xS
	}
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = oO
	*(*int32)(unsafe.Add(a, uint32(dw))) = aam
	aan = 1
xT:
	jA = aan
br:
	if jA == 0 {
		goto xU
	}
	awP = *(*int32)(unsafe.Add(a, uint32(g)+400))
	aap = awP
	goto xv
fW:
	m.StepsLeft = b - 1
	yQ = Fn1061(m, yP)
	a = m.M
	b = m.StepsLeft
	if yQ == 0 {
		goto xV
	}
	aao = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if aao != 0 {
		goto xW
	}
xX:
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = yP
	*(*int32)(unsafe.Add(a, uint32(dw))) = yQ
	jA = 1
	goto br
xP:
	aaj = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	yI = aaj + gN
	if base.B2i32(uint32(yI) < uint32(aaj))|base.B2i32(1073741823 < uint32(yI)) != 0 {
		aan = 0
		goto xT
	}
	yJ = 1
	aak = yJ << (uint(0-base.I32_clz(yI-yJ)) % 32)
	aal = *(*int32)(unsafe.Add(a, uint32(dw)))
	if aal != yJ {
		yO = aal
		oO = aak
		goto fX
	}
	yP = aak
	goto fW
xQ:
	yO = yK
	oO = 1
	goto fX
xR:
	jA = 0
	goto br
xS:
	jA = 0
	goto br
xV:
	jA = 0
	goto br
xW:
	base.MemoryCopy(m, yQ, int32(1), aao)
	goto xX
xU:
	ad = 0
	goto b
xw:
	awQ = *(*int32)(unsafe.Add(a, uint32(g)+396))
	base.MemoryCopy(m, awQ+aap, jw, gN)
	goto xx
xy:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 1
	aat = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aat == 0 {
		goto fP
	}
	aw1 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	base.MemoryCopy(m, int32(1), aw1, aat)
	goto fP
xz:
	m.StepsLeft = b - 1
	Fn1062(m, aau)
	a = m.M
	b = m.StepsLeft
	goto xA
xB:
	aax = J + 88
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = aax
	aw8 = *(*int32)(unsafe.Add(a, uint32(y)+80))
	aay = aw8 << 2
	if aay == 0 {
		goto fQ
	}
	aw9 = *(*int32)(unsafe.Add(a, uint32(y)+76))
	base.MemoryCopy(m, aax, aw9, aay)
	goto fQ
xC:
	*(*int32)(unsafe.Add(a, uint32(J)+124)) = 1
	aaA = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if aaA == 0 {
		goto fR
	}
	axd = *(*int32)(unsafe.Add(a, uint32(y)+124))
	base.MemoryCopy(m, int32(1), axd, aaA)
	goto fR
wx:
	m.StepsLeft = b - 1
	Fn1062(m, aaB)
	a = m.M
	b = m.StepsLeft
	goto wy
wz:
	m.StepsLeft = b - 1
	Fn1062(m, aaC)
	a = m.M
	b = m.StepsLeft
	goto wA
wB:
	aI = 0
	goto k
wi:
	aI = 1
	goto k
wj:
	axm = *(*int32)(unsafe.Add(a, uint32(e)))
	axn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	axo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = yR
	*(*int32)(unsafe.Add(a, uint32(gO))) = axn + axo - axm
	m.StepsLeft = b - 1
	aaG = Fn5132(m, 8452102, gO)
	a = m.M
	b = m.StepsLeft
	if aaG == 0 {
		goto fY
	}
	aaH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)))
	*(*int32)(unsafe.Add(a, uint32(aaH))) = aaG
	if aaI == 0 {
		goto fY
	}
	m.StepsLeft = b - 1
	Fn1062(m, aaI)
	a = m.M
	b = m.StepsLeft
fY:
	m.StepsLeft = b - 1
	Fn1062(m, yR)
	a = m.M
	b = m.StepsLeft
	goto wk
qG:
	r = ak
	s = 0
	goto a
qM:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
qH:
	eJ = 1
	goto P
bb:
	aa4 = int32(int64(oQ<<(uint(oP)%32)) | int64(oR))
	goto qL
Q:
	axs = *(*int32)(unsafe.Add(a, uint32(e)))
	axt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 8411004
	*(*int32)(unsafe.Add(a, uint32(bl))) = axt + gP - axs
	axu = m.G0
	aa0 = 16
	yS = axu - aa0
	m.G0 = yS
	*(*int32)(unsafe.Add(a, uint32(yS)+12)) = bl
	m.StepsLeft = b - 1
	aa1 = Fn5133(m, 8452102, bl)
	a = m.M
	b = m.StepsLeft
	m.G0 = yS + aa0
	if aa1 == 0 {
		eJ = dy
		goto P
	}
	aa2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)))
	*(*int32)(unsafe.Add(a, uint32(aa2))) = aa1
	if aa3 == 0 {
		eJ = dy
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa3)
	a = m.M
	b = m.StepsLeft
	eJ = dy
	goto P
qI:
	oP = 7
	oQ = aaP
	oR = aaM
	goto bb
qJ:
	oP = 14
	oQ = aaT
	oR = aaQ
	goto bb
qK:
	oP = 21
	oQ = aaX
	oR = aaU
	goto bb
qN:
	axB = *(*int32)(unsafe.Add(a, uint32(e)))
	axC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	axD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = yT
	*(*int32)(unsafe.Add(a, uint32(gQ))) = axC + axD - axB
	m.StepsLeft = b - 1
	aa8 = Fn5132(m, 8452102, gQ)
	a = m.M
	b = m.StepsLeft
	if aa8 == 0 {
		goto fZ
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aba = *(*int32)(unsafe.Add(a, uint32(aa9)))
	*(*int32)(unsafe.Add(a, uint32(aa9))) = aa8
	if aba == 0 {
		goto fZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, aba)
	a = m.M
	b = m.StepsLeft
fZ:
	m.StepsLeft = b - 1
	Fn1062(m, yT)
	a = m.M
	b = m.StepsLeft
	goto qO
qP:
	r = ak
	s = 0
	goto a
d6:
	aeu = 0
	m.StepsLeft = b - 1
	ayI = Fn7056(m, g3, 10, g4, g4+316, 8519371)
	a = m.M
	b = m.StepsLeft
	if ayI == aeu {
		r = jD
		s = aeu
		goto a
	}
	aev = 1
	ayJ = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+324)))
	if ayJ == 0 {
		r = jD
		s = aev
		goto a
	}
	ayK = *(*int32)(unsafe.Add(a, uint32(g4)+320))
	ayL = *(*int32)(unsafe.Add(a, uint32(g4)+316))
	if uint32(ayK-ayL) < 1073741825 {
		r = jD
		s = aev
		goto a
	}
	ayM = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	ayN = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	ayO = *(*int32)(unsafe.Add(a, uint32(g3)))
	ayP = m.G0
	jE = ayP - 16
	m.G0 = jE
	*(*int32)(unsafe.Add(a, uint32(jE)+4)) = 8496273
	*(*int32)(unsafe.Add(a, uint32(jE))) = ayM + ayN - ayO
	m.StepsLeft = b - 1
	aew = Fn5132(m, 8452102, jE)
	a = m.M
	b = m.StepsLeft
	if aew == 0 {
		goto f0
	}
	aex = *(*int32)(unsafe.Add(a, uint32(g3)+16))
	aey = *(*int32)(unsafe.Add(a, uint32(aex)))
	*(*int32)(unsafe.Add(a, uint32(aex))) = aew
	if aey == 0 {
		goto f0
	}
	m.StepsLeft = b - 1
	Fn1062(m, aey)
	a = m.M
	b = m.StepsLeft
f0:
	m.G0 = jE + 16
	r = jD
	s = 0
	goto a
bc:
	m.StepsLeft = b - 1
	Fn1062(m, pk)
	a = m.M
	b = m.StepsLeft
	cR = e
	cS = k
	cT = ak
	as = o
	cU = aJ
	goto C
bs:
	yV = int32(int64(oT<<(uint(oS)%32)) | int64(oU))
	goto qU
R:
	axI = *(*int32)(unsafe.Add(a, uint32(e)))
	axJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8411032
	*(*int32)(unsafe.Add(a, uint32(k))) = gR + axJ - axI
	axK = m.G0
	abs = 16
	yU = axK - abs
	m.G0 = yU
	*(*int32)(unsafe.Add(a, uint32(yU)+12)) = k
	m.StepsLeft = b - 1
	abt = Fn5133(m, 8452102, k)
	a = m.M
	b = m.StepsLeft
	m.G0 = yU + abs
	if abt == 0 {
		cR = e
		cS = k
		cT = ak
		as = o
		cU = aJ
		goto C
	}
	abu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	abv = *(*int32)(unsafe.Add(a, uint32(abu)))
	*(*int32)(unsafe.Add(a, uint32(abu))) = abt
	if abv != 0 {
		pk = abv
		goto bc
	}
	cR = e
	cS = k
	cT = ak
	as = o
	cU = aJ
	goto C
qQ:
	oS = 0
	oT = abd
	oU = jB
	goto bs
qR:
	oS = 7
	oT = abh
	oU = abe
	goto bs
qS:
	oS = 14
	oT = abl
	oU = abi
	goto bs
qT:
	oS = 21
	oT = abp
	oU = abm
	goto bs
xY:
	at = e
	g2 = k
	pm = ak
	bq = o
	pn = aJ
	goto d7
xZ:
	if ar == bm {
		gU = ar
		goto aH
	}
	abT = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	abU = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = abU
	abV = abT & 255
	abW = 0
	if abW <= abT {
		goto x0
	}
	if ar == abU {
		gU = ar
		goto aH
	}
	abX = abV & 127
	abY = int32(*(*int8)(unsafe.Add(a, uint32(bm)+1)))
	abZ = bm + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = abZ
	ab0 = abY & 255
	if 0 <= abY {
		goto x1
	}
	if ar == abZ {
		gU = ar
		goto aH
	}
	ab1 = ab0<<7&16256 | abX
	ab2 = int32(*(*int8)(unsafe.Add(a, uint32(bm)+2)))
	ab3 = bm + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab3
	ab4 = ab2 & 255
	if 0 <= ab2 {
		goto x2
	}
	if ar == ab3 {
		gU = ar
		goto aH
	}
	ab5 = ab4<<14&2080768 | ab1
	ab6 = int32(*(*int8)(unsafe.Add(a, uint32(bm)+3)))
	ab7 = bm + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab7
	ab8 = ab6 & 255
	if 0 <= ab6 {
		goto x3
	}
	if ar == ab7 {
		gU = ar
		goto aH
	}
	ab9 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	aca = bm + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aca
	if uint32(ab9) <= 15 {
		o2 = ab8<<21&266338304 | ab9<<28 | ab5
		goto f1
	}
	gU = aca
aH:
	axT = *(*int32)(unsafe.Add(a, uint32(e)))
	axU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = 8410978
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = gU + axU - axT
	acb = k + 48
	axV = m.G0
	acc = 16
	y4 = axV - acc
	m.G0 = y4
	*(*int32)(unsafe.Add(a, uint32(y4)+12)) = acb
	m.StepsLeft = b - 1
	acd = Fn5133(m, 8452102, acb)
	a = m.M
	b = m.StepsLeft
	m.G0 = y4 + acc
	if acd == 0 {
		cR = e
		cS = k
		cT = ak
		as = o
		cU = aJ
		goto C
	}
	ace = *(*int32)(unsafe.Add(a, uint32(e)+16))
	acf = *(*int32)(unsafe.Add(a, uint32(ace)))
	*(*int32)(unsafe.Add(a, uint32(ace))) = acd
	if acf == 0 {
		cR = e
		cS = k
		cT = ak
		as = o
		cU = aJ
		goto C
	}
	pk = acf
	goto bc
f2:
	axO = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if uint32(eK) < uint32(axO) {
		goto x4
	}
x5:
	axQ = *(*int32)(unsafe.Add(a, uint32(e)))
	axR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 8411488
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = axR + bm - axQ
	abO = k + 32
	axS = m.G0
	abP = 16
	y3 = axS - abP
	m.G0 = y3
	*(*int32)(unsafe.Add(a, uint32(y3)+12)) = abO
	m.StepsLeft = b - 1
	abQ = Fn5133(m, 8452102, abO)
	a = m.M
	b = m.StepsLeft
	m.G0 = y3 + abP
	if abQ == 0 {
		cR = e
		cS = k
		cT = ak
		as = o
		cU = aJ
		goto C
	}
	abR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	abS = *(*int32)(unsafe.Add(a, uint32(abR)))
	*(*int32)(unsafe.Add(a, uint32(abR))) = abQ
	if abS != 0 {
		pk = abS
		goto bc
	}
	cR = e
	cS = k
	cT = ak
	as = o
	cU = aJ
	goto C
bt:
	bm = oV
	eK = int32(int64(oX<<(uint(oW)%32)) | int64(oY))
	goto f2
q0:
	bm = y0
	eK = abI<<21&266338304 | abJ<<28 | abG
	goto f2
qW:
	oV = yW
	oW = 0
	oX = aby
	oY = abz
	goto bt
qX:
	oV = yX
	oW = 7
	oX = abC
	oY = abA
	goto bt
qY:
	oV = yY
	oW = 14
	oX = abF
	oY = abD
	goto bt
qZ:
	oV = yZ
	oW = 21
	oX = abI
	oY = abG
	goto bt
x4:
	axP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(axP) <= uint32(eK) {
		goto xZ
	}
	goto x5
f1:
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+132)) = 8
	if o2 != 0 {
		goto x6
	}
x7:
	adl = -2
	adm = eK * -1640531527
	if uint32(adm) <= 1 {
		goto x8
	}
	bp = adm & adl
x9:
	pg = 0
	gX = *(*int32)(unsafe.Add(a, uint32(o)+232))
	if gX == pg {
		goto ya
	}
	afS = *(*int64)(unsafe.Add(a, uint32(gS)))
	ado = base.I32_wrap_i64(afS) & 255
	zv = int32(uint32(bp) >> (uint(ado) % 32))
	adp = 2
	zw = gX + zv<<(uint(adp)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = zw
	adq = 32 - ado
	adr = gX + int32(1)<<(uint(adq)%32)<<(uint(adp)%32) + zv<<4
	*(*int32)(unsafe.Add(a, uint32(k)+152)) = adr
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	if zx == 0 {
		goto yb
	}
	if zx&-2 != bp {
		goto f3
	}
	ax9 = *(*int32)(unsafe.Add(a, uint32(adr)))
	if ax9 != eK {
		goto f3
	}
	aAO = *(*int64)(unsafe.Add(a, uint32(k)+152))
	ph = gX
	pV = aAO
f4:
	zG = base.I32_wrap_i64(int64(uint64(pV) >> 32))
	gY = base.I32_wrap_i64(pV)
	if gY == 0 {
		adD = ph
		adE = zG
		goto f5
	}
	ayc = *(*int32)(unsafe.Add(a, uint32(zG)))
	if uint32(ayc) < 2 {
		pi = gY
		adF = ph
		pj = zG
		goto f6
	}
	adB = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	if adB != 8 {
		goto yc
	}
yd:
	aAT = *(*int64)(unsafe.Add(a, uint32(k)+136))
	*(*int64)(unsafe.Add(a, uint32(gY)+8)) = aAT
	adC = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if adC == 8 {
		goto ye
	}
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = adC
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+132)) = 8
	g1 = 1
aI:
	ayn = *(*int32)(unsafe.Add(a, uint32(k)+132))
	aT = g1
	aK = ayn
s:
	if aK != 8 {
		goto yf
	}
yg:
	if aT == 0 {
		cR = e
		cS = k
		cT = ak
		as = o
		cU = aJ
		goto C
	}
	aea = abw + 1
	if yV != aea {
		abw = aea
		goto qV
	}
	goto xY
bu:
	o2 = int32(int64(o0<<(uint(oZ)%32)) | int64(o1))
	goto f1
x0:
	oZ = 0
	o0 = abV
	o1 = abW
	goto bu
x1:
	oZ = 7
	o0 = ab0
	o1 = abX
	goto bu
x2:
	oZ = 14
	o0 = ab4
	o1 = ab1
	goto bu
x3:
	oZ = 21
	o0 = ab8
	o1 = ab5
	goto bu
x6:
	m.StepsLeft = b - 1
	axW = Fn11080(m, k+132, o2, 8, 3, 7, 4, 134217727)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if axW == 0 {
		goto yh
	}
	acg = *(*int32)(unsafe.Add(a, uint32(k)+136))
	ach = 0
	aci = o2
	y5 = acg + 1
	y6 = aS + acg<<3
yi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == ce {
		gV = K
		goto aJ
	}
	acj = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	y7 = ce + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y7
	ack = acj & 255
	acl = 0
	if acl <= acj {
		goto yj
	}
	if K == y7 {
		gV = K
		goto aJ
	}
	acm = ack & 127
	acn = int32(*(*int8)(unsafe.Add(a, uint32(ce)+1)))
	y8 = ce + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y8
	aco = acn & 255
	if 0 <= acn {
		goto yk
	}
	if K == y8 {
		gV = K
		goto aJ
	}
	acp = aco<<7&16256 | acm
	acq = int32(*(*int8)(unsafe.Add(a, uint32(ce)+2)))
	y9 = ce + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y9
	acr = acq & 255
	if 0 <= acq {
		goto yl
	}
	if K == y9 {
		gV = K
		goto aJ
	}
	acs = acr<<14&2080768 | acp
	act = int32(*(*int8)(unsafe.Add(a, uint32(ce)+3)))
	za = ce + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = za
	acu = act & 255
	if 0 <= act {
		goto ym
	}
	if K == za {
		gV = K
		goto aJ
	}
	acv = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+4)))
	zb = ce + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zb
	if uint32(acv) <= 15 {
		goto yn
	}
	gV = zb
aJ:
	axX = *(*int32)(unsafe.Add(a, uint32(e)))
	axY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = 8423612
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = gV + axY - axX
	zc = 0
	acw = k - -64
	axZ = m.G0
	acx = 16
	zd = axZ - acx
	m.G0 = zd
	*(*int32)(unsafe.Add(a, uint32(zd)+12)) = acw
	m.StepsLeft = b - 1
	acy = Fn5133(m, 8452102, acw)
	a = m.M
	b = m.StepsLeft
	m.G0 = zd + acx
	if acy == 0 {
		aT = zc
		aK = aS
		goto s
	}
	acz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	acA = *(*int32)(unsafe.Add(a, uint32(acz)))
	*(*int32)(unsafe.Add(a, uint32(acz))) = acy
	if acA == 0 {
		aT = zc
		aK = aS
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, acA)
	a = m.M
	b = m.StepsLeft
	aT = zc
	aK = aS
	goto s
yh:
	aT = 0
	aK = aS
	goto s
f7:
	if uint32(o7) <= uint32(ach) {
		goto yo
	}
	if K == bn {
		gW = K
		goto aK
	}
	acG = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	zg = bn + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zg
	acH = acG & 255
	acI = 0
	if acI <= acG {
		goto yp
	}
	if K == zg {
		gW = K
		goto aK
	}
	acJ = acH & 127
	acK = int32(*(*int8)(unsafe.Add(a, uint32(bn)+1)))
	zh = bn + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zh
	acL = acK & 255
	if 0 <= acK {
		goto yq
	}
	if K == zh {
		gW = K
		goto aK
	}
	acM = acL<<7&16256 | acJ
	acN = int32(*(*int8)(unsafe.Add(a, uint32(bn)+2)))
	zi = bn + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zi
	acO = acN & 255
	if 0 <= acN {
		goto yr
	}
	if K == zi {
		gW = K
		goto aK
	}
	acP = acO<<14&2080768 | acM
	acQ = int32(*(*int8)(unsafe.Add(a, uint32(bn)+3)))
	zj = bn + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zj
	acR = acQ & 255
	if 0 <= acQ {
		goto ys
	}
	if K == zj {
		gW = K
		goto aK
	}
	acS = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	zk = bn + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zk
	if 15 < uint32(acS) {
		acU = zk
		goto yt
	}
	bo = zk
	acT = acR<<21&266338304 | acS<<28 | acP
yu:
	if acT == 1 {
		goto yv
	}
	acU = bo
yt:
	gW = acU
aK:
	ax3 = *(*int32)(unsafe.Add(a, uint32(e)))
	ax4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = 8411526
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = gW + ax4 - ax3
	zl = 0
	acV = k + 80
	ax5 = m.G0
	acW = 16
	zm = ax5 - acW
	m.G0 = zm
	*(*int32)(unsafe.Add(a, uint32(zm)+12)) = acV
	m.StepsLeft = b - 1
	acX = Fn5133(m, 8452102, acV)
	a = m.M
	b = m.StepsLeft
	m.G0 = zm + acW
	if acX == 0 {
		aT = zl
		aK = aS
		goto s
	}
	acY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)))
	*(*int32)(unsafe.Add(a, uint32(acY))) = acX
	if acZ == 0 {
		aT = zl
		aK = aS
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, acZ)
	a = m.M
	b = m.StepsLeft
	aT = zl
	aK = aS
	goto s
bv:
	bn = o3
	o7 = int32(int64(o5<<(uint(o4)%32)) | int64(o6))
	goto f7
yn:
	bn = zb
	o7 = acu<<21&266338304 | acv<<28 | acs
	goto f7
yj:
	o3 = y7
	o4 = 0
	o5 = ack
	o6 = acl
	goto bv
yk:
	o3 = y8
	o4 = 7
	o5 = aco
	o6 = acm
	goto bv
yl:
	o3 = y9
	o4 = 14
	o5 = acr
	o6 = acp
	goto bv
ym:
	o3 = za
	o4 = 21
	o5 = acu
	o6 = acs
	goto bv
yo:
	ax0 = *(*int32)(unsafe.Add(a, uint32(e)))
	ax1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+116)) = 8411563
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = ax1 + bn - ax0
	ze = 0
	acB = k + 112
	ax2 = m.G0
	acC = 16
	zf = ax2 - acC
	m.G0 = zf
	*(*int32)(unsafe.Add(a, uint32(zf)+12)) = acB
	m.StepsLeft = b - 1
	acD = Fn5133(m, 8452102, acB)
	a = m.M
	b = m.StepsLeft
	m.G0 = zf + acC
	if acD == 0 {
		aT = ze
		aK = aS
		goto s
	}
	acE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	acF = *(*int32)(unsafe.Add(a, uint32(acE)))
	*(*int32)(unsafe.Add(a, uint32(acE))) = acD
	if acF == 0 {
		aT = ze
		aK = aS
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, acF)
	a = m.M
	b = m.StepsLeft
	aT = ze
	aK = aS
	goto s
yv:
	if K == bo {
		eL = K
		goto T
	}
	ac0 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	zn = bo + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zn
	ac1 = ac0 & 255
	ac2 = 0
	if ac2 <= ac0 {
		goto yw
	}
	if K == zn {
		eL = K
		goto T
	}
	ac3 = ac1 & 127
	ac4 = int32(*(*int8)(unsafe.Add(a, uint32(bo)+1)))
	zo = bo + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zo
	ac5 = ac4 & 255
	if 0 <= ac4 {
		goto yx
	}
	if K == zo {
		eL = K
		goto T
	}
	ac6 = ac5<<7&16256 | ac3
	ac7 = int32(*(*int8)(unsafe.Add(a, uint32(bo)+2)))
	zp = bo + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zp
	ac8 = ac7 & 255
	if 0 <= ac7 {
		goto yy
	}
	if K == zp {
		eL = K
		goto T
	}
	ac9 = ac8<<14&2080768 | ac6
	ada = int32(*(*int8)(unsafe.Add(a, uint32(bo)+3)))
	zq = bo + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zq
	adb = ada & 255
	if 0 <= ada {
		goto yz
	}
	if K == zq {
		eL = K
		goto T
	}
	adc = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	zr = bo + 5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = zr
	if 15 < uint32(adc) {
		eL = zr
		goto T
	}
	add = zr
	zs = adb<<21&266338304 | adc<<28 | ac9
yA:
	if uint32(zs) < 2 {
		goto yB
	}
	eL = add
T:
	ax6 = *(*int32)(unsafe.Add(a, uint32(e)))
	ax7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = 8500874
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = eL + ax7 - ax6
	zt = 0
	ade = k + 96
	ax8 = m.G0
	adf = 16
	zu = ax8 - adf
	m.G0 = zu
	*(*int32)(unsafe.Add(a, uint32(zu)+12)) = ade
	m.StepsLeft = b - 1
	adg = Fn5133(m, 8452102, ade)
	a = m.M
	b = m.StepsLeft
	m.G0 = zu + adf
	if adg == 0 {
		aT = zt
		aK = aS
		goto s
	}
	adh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	adi = *(*int32)(unsafe.Add(a, uint32(adh)))
	*(*int32)(unsafe.Add(a, uint32(adh))) = adg
	if adi == 0 {
		aT = zt
		aK = aS
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, adi)
	a = m.M
	b = m.StepsLeft
	aT = zt
	aK = aS
	goto s
bw:
	bo = o9
	acT = int32(int64(pb<<(uint(o8)%32)) | int64(pa))
	goto yu
yp:
	o8 = 0
	o9 = zg
	pa = acI
	pb = acH
	goto bw
yq:
	o8 = 7
	o9 = zh
	pa = acJ
	pb = acL
	goto bw
yr:
	o8 = 14
	o9 = zi
	pa = acM
	pb = acO
	goto bw
ys:
	o8 = 21
	o9 = zj
	pa = acP
	pb = acR
	goto bw
yB:
	*(*int64)(unsafe.Add(a, uint32(y6))) = base.I64_extend_i32_u(o7) | base.I64_extend_i32_u(zs)<<32
	*(*int32)(unsafe.Add(a, uint32(k)+136)) = y5
	adj = 1
	adk = aci - adj
	if adk != 0 {
		ach = o7
		aci = adk
		y5 = y5 + adj
		y6 = y6 + 8
		goto yi
	}
	goto x7
bx:
	add = pc
	zs = int32(int64(pd<<(uint(pe)%32)) | int64(pf))
	goto yA
yw:
	pc = zn
	pd = ac1
	pe = 0
	pf = ac2
	goto bx
yx:
	pc = zo
	pd = ac5
	pe = 7
	pf = ac3
	goto bx
yy:
	pc = zp
	pd = ac8
	pe = 14
	pf = ac6
	goto bx
yz:
	pc = zq
	pd = adb
	pe = 21
	pf = ac9
	goto bx
x8:
	bp = adl
	goto x9
f6:
	if bp == 0 {
		g1 = pg
		goto aI
	}
	if pi == 0 {
		goto yC
	}
	ayg = *(*int32)(unsafe.Add(a, uint32(pj)))
	if ayg == 1 {
		goto yD
	}
	adS = *(*int32)(unsafe.Add(a, uint32(o)+240))
	ayi = *(*int32)(unsafe.Add(a, uint32(o)+236))
	ayj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+224)))
	adT = 32 - ayj
	adU = int32(1) << (uint(adT) % 32)
	if adF != 0 {
		goto yE
	}
	zO = 0
yF:
	if uint32(adS+ayi) < uint32(int32(uint32(zO*3)>>2)) {
		dz = pi
		gZ = pj
		g0 = bp
		goto aL
	}
	adV = 2
	if uint32(adS) < uint32(int32(uint32(zO)>>(uint(adV)%32))) {
		goto yG
	}
	adW = adU
yH:
	m.StepsLeft = b - 1
	ayk = Fn7424(m, gS, adW)
	a = m.M
	b = m.StepsLeft
	if ayk == 2 {
		g1 = pg
		goto aI
	}
	adX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+224)))
	adY = 32 - adX
	zP = *(*int32)(unsafe.Add(a, uint32(o)+232))
	zQ = int32(uint32(bp) >> (uint(adX) % 32))
	adZ = 2
	zR = zP + zQ<<(uint(adZ)%32)
	ad0 = *(*int32)(unsafe.Add(a, uint32(zR)))
	if uint32(ad0) < uint32(adZ) {
		goto yI
	}
	ad2 = -1
	ad3 = zQ
	zS = 1
	ad4 = zR
	ad5 = ad0
yJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zT = 1
	*(*int32)(unsafe.Add(a, uint32(ad4))) = ad5 | zT
	ad6 = *(*int32)(unsafe.Add(a, uint32(o)+232))
	zU = int32(int64(ad2<<(uint(adY)%32))^int64(ad2)) & (ad3 + zS)
	zV = ad6 + zU<<2
	ad7 = *(*int32)(unsafe.Add(a, uint32(zV)))
	if uint32(zT) < uint32(ad7) {
		ad3 = zU
		zS = zS + zT
		ad4 = zV
		ad5 = ad7
		goto yJ
	}
	ayl = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	dz = ad6 + int32(1)<<(uint(32-ayl)%32)<<2 + zU<<4
	gZ = zV
	g0 = bp
aL:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	*(*int32)(unsafe.Add(a, uint32(dz))) = eK
	aAU = *(*int64)(unsafe.Add(a, uint32(k)+136))
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = aAU
	ad8 = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if ad8 == 8 {
		goto yK
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = ad8
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+132)) = 8
yL:
	ad9 = 1
	aym = *(*int32)(unsafe.Add(a, uint32(o)+236))
	*(*int32)(unsafe.Add(a, uint32(o)+236)) = aym + ad9
	g1 = ad9
	goto aI
f5:
	pi = 0
	adF = adD
	pj = adE
	goto f6
ya:
	adn = 0
	adD = adn
	adE = adn
	goto f5
yb:
	aAN = *(*int64)(unsafe.Add(a, uint32(k)+152))
	ph = gX
	pV = aAN
	goto f4
f3:
	ads = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+144)) = uint8(ads)
	adt = -1
	aAP = *(*int64)(unsafe.Add(a, uint32(k)+144))
	zy = 1
	zz = gX
	adu = zv
	zA = zx
	adv = zw
	adw = ads
	Ad = afS
	Ae = aAP
yM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adx = k + 144
	if adw != 0 {
		eM = zz
		zB = adx
		pT = Ad
		pU = Ae
		zC = 1
		goto f8
	}
	if zA == 1 {
		goto yN
	}
	*(*int32)(unsafe.Add(a, uint32(adv))) = zA | 1
	aAR = *(*int64)(unsafe.Add(a, uint32(o)+224))
	aya = *(*int32)(unsafe.Add(a, uint32(o)+232))
	eM = aya
	zB = k + 152
	pT = aAR
	pU = Ae
	zC = 0
f8:
	zD = (zy + adu) & int32(int64(adt<<(uint(adq)%32))^int64(adt))
	zE = eM + zD<<2
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = zE
	if eM != 0 {
		goto yO
	}
	ady = 0
yP:
	adz = eM + ady<<2 + zD<<4
	*(*int32)(unsafe.Add(a, uint32(k)+152)) = adz
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	if zF != 0 {
		goto yQ
	}
	adA = zB
yR:
	*(*int64)(unsafe.Add(a, uint32(k)+144)) = pU
	aAS = *(*int64)(unsafe.Add(a, uint32(adA)))
	ph = eM
	pV = aAS
	goto f4
yN:
	aAQ = *(*int64)(unsafe.Add(a, uint32(k)+152))
	eM = zz
	zB = adx
	pT = Ad
	pU = aAQ
	zC = 1
	goto f8
yO:
	ady = int32(1) << (uint(32-base.I32_wrap_i64(pT)&255) % 32)
	goto yP
f9:
	zy = zy + 1
	zz = eM
	adu = zD
	zA = zF
	adv = zE
	adw = zC
	Ad = pT
	Ae = pU
	goto yM
yQ:
	if zF&-2 != bp {
		goto f9
	}
	ayb = *(*int32)(unsafe.Add(a, uint32(adz)))
	if ayb != eK {
		goto f9
	}
	adA = k + 152
	goto yR
yc:
	m.StepsLeft = b - 1
	Fn1062(m, adB)
	a = m.M
	b = m.StepsLeft
	goto yd
ye:
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = 8
	g1 = 1
	goto aI
yC:
	ayd = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	m.StepsLeft = b - 1
	aye = Fn7424(m, gS, int32(1)<<(uint(32-ayd)%32))
	a = m.M
	b = m.StepsLeft
	if aye == 2 {
		g1 = pg
		goto aI
	}
	adG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+224)))
	adH = 32 - adG
	zH = *(*int32)(unsafe.Add(a, uint32(o)+232))
	zI = int32(uint32(bp) >> (uint(adG) % 32))
	adI = 2
	zJ = zH + zI<<(uint(adI)%32)
	adJ = *(*int32)(unsafe.Add(a, uint32(zJ)))
	if uint32(adJ) < uint32(adI) {
		goto yS
	}
	adL = -1
	adM = zI
	zK = 1
	adN = zJ
	adO = adJ
yT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zL = 1
	*(*int32)(unsafe.Add(a, uint32(adN))) = adO | zL
	adP = *(*int32)(unsafe.Add(a, uint32(o)+232))
	zM = int32(int64(adL<<(uint(adH)%32))^int64(adL)) & (adM + zK)
	zN = adP + zM<<2
	adQ = *(*int32)(unsafe.Add(a, uint32(zN)))
	if uint32(zL) < uint32(adQ) {
		adM = zM
		zK = zK + zL
		adN = zN
		adO = adQ
		goto yT
	}
	ayf = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	dz = adP + int32(1)<<(uint(32-ayf)%32)<<2 + zM<<4
	gZ = zN
	g0 = bp
	goto aL
yS:
	if zH != 0 {
		goto yU
	}
	adK = 0
yV:
	dz = zH + adK<<2 + zI<<4
	gZ = zJ
	g0 = bp
	goto aL
yU:
	adK = int32(1) << (uint(adH) % 32)
	goto yV
yD:
	ayh = *(*int32)(unsafe.Add(a, uint32(o)+240))
	adR = 1
	*(*int32)(unsafe.Add(a, uint32(o)+240)) = ayh - adR
	dz = pi
	gZ = pj
	g0 = bp | adR
	goto aL
yE:
	zO = adU
	goto yF
yG:
	adW = adV << (uint(adT) % 32)
	goto yH
yI:
	if zP != 0 {
		goto yW
	}
	ad1 = 0
yX:
	dz = zP + ad1<<2 + zQ<<4
	gZ = zR
	g0 = bp
	goto aL
yW:
	ad1 = int32(1) << (uint(adY) % 32)
	goto yX
yK:
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = 8
	goto yL
yf:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto yg
q1:
	ayp = int32(*(*uint8)(unsafe.Add(a, uint32(as)+224)))
	aeb = int32(1) << (uint(32-ayp) % 32)
	aec = aeb
	pl = zW
	zX = aeb<<2 + zW + 4
yY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayq = *(*int32)(unsafe.Add(a, uint32(pl)))
	if uint32(ayq) < 2 {
		goto ga
	}
	aed = *(*int32)(unsafe.Add(a, uint32(zX)))
	if aed == 8 {
		goto ga
	}
	m.StepsLeft = b - 1
	Fn1062(m, aed)
	a = m.M
	b = m.StepsLeft
ga:
	*(*int32)(unsafe.Add(a, uint32(pl))) = 0
	aee = aec - 1
	if aee != 0 {
		aec = aee
		pl = pl + 4
		zX = zX + 16
		goto yY
	}
	ayr = *(*int32)(unsafe.Add(a, uint32(as)+232))
	aef = ayr
	goto q2
bX:
	pr = 0
	goto bY
d9:
	m.StepsLeft = b - 1
	Fn1062(m, aen)
	a = m.M
	b = m.StepsLeft
	goto bX
d8:
	ayx = *(*int32)(unsafe.Add(a, uint32(po)+4))
	ael = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = ayx - ael
	ayy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ayz = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ayA = *(*int32)(unsafe.Add(a, uint32(at)))
	pq = ayy + ayz - (ael + ayA)
	if pp == pq {
		goto yZ
	}
	if uint32(pq) < uint32(pp) {
		goto y0
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = zY
	*(*int32)(unsafe.Add(a, uint32(cf)+20)) = pq - pp
	m.StepsLeft = b - 1
	Fn7053(m, at, 8523451, cf+16)
	a = m.M
	b = m.StepsLeft
y1:
	ayB = *(*int32)(unsafe.Add(a, uint32(at)))
	ayC = *(*int32)(unsafe.Add(a, uint32(po)+4))
	ayD = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ayB + (ayC - ayD)
	z0 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if z0 == 0 {
		goto bX
	}
	aem = *(*int32)(unsafe.Add(a, uint32(z0)))
	z1 = 0
	*(*int32)(unsafe.Add(a, uint32(z0))) = z1
	if aem == z1 {
		pr = z1
		goto bY
	}
	aen = aem
	goto d9
yZ:
	pr = 1
	goto bY
y0:
	*(*int32)(unsafe.Add(a, uint32(cf))) = zY
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = pp - pq
	m.StepsLeft = b - 1
	Fn7053(m, at, 8444805, cf)
	a = m.M
	b = m.StepsLeft
	goto y1
q3:
	ayF = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+224)))
	aeo = int32(1) << (uint(32-ayF) % 32)
	z3 = aeo<<2 + z2 + 4
	ps = z2
	aep = aeo
y2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayG = *(*int32)(unsafe.Add(a, uint32(ps)))
	if uint32(ayG) < 2 {
		goto gb
	}
	aeq = *(*int32)(unsafe.Add(a, uint32(z3)))
	if aeq == 8 {
		goto gb
	}
	m.StepsLeft = b - 1
	Fn1062(m, aeq)
	a = m.M
	b = m.StepsLeft
gb:
	*(*int32)(unsafe.Add(a, uint32(ps))) = 0
	aer = aep - 1
	if aer != 0 {
		z3 = z3 + 16
		ps = ps + 4
		aep = aer
		goto y2
	}
	ayH = *(*int32)(unsafe.Add(a, uint32(bq)+232))
	aes = ayH
	goto q4
}
