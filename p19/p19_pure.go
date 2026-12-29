//go:build !arm64 && !amd64

package p19

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p18"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn268(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e3, TS, d, h, od, TT, e4, TU, oe, of, TV, e5, TW, e6, TX, og int32
	var e7, i3, ut, uu, dd, TY, e8, TZ, T0, uv, T1, uw, ux, oh, T2, e9 int32
	var uy, T3, T4, T5, T6, T7, T8, i4, fa, uz, uA, fb, T9, oi, uB, uC int32
	var Ua, uD, Ub, Uc, oj, uE, uF, uG, Ud, uH, Ue, i5, ok, D, uI, ap int32
	var B, uJ, uK, Uf, Ug, Uh, Ui, uL, uM, uN, Uj, uO, uP, Uk, Ul, uQ int32
	var ol, Um, Un, Uo, Up, cF, fc, Uq, uR, Ur, uS, uT, fd, uU, uV, fe int32
	var Us, uW, om, uX, uY, uZ, u0, Ut, u1, on, u2, u3, oo, Uu, Uv, u4 int32
	var bE, u5, u6, u7, u8, i6, i7, op, i8, oq, u9, va, vb, Uw, Ux, or int32
	var Uy, Uz, vc, de, df, ac, os, vd, ve, i9, ot, UA, UB, Z, bv, UC int32
	var UD, UE, UF, ff, UG, vf, UH, vg, vh, fg, vi, vj, fh, UI, vk, ou int32
	var vl, vm, vn, vo, UJ, vp, ov, vq, vr, ow, UK, UL, vs, bF, vt, UM int32
	var ja, vu, vv, UN, fi, UO, fj, UP, ox, dg, UQ, oy, vw, UR, US, vx int32
	var vy, UT, oz, vz, oA, fk, vA, UU, UV, UW, UX, UY, UZ, jb, dh, vB int32
	var vC, vD, vE, vF, U0, fl, U1, oB, vG, vH, U2, vI, U3, U4, oC, vJ int32
	var vK, vL, U5, vM, jc, U6, U7, aq, bw, U8, U9, Va, Vb, fm, Vc, vN int32
	var Vd, vO, vP, fn, vQ, vR, fo, Ve, vS, oD, vT, vU, vV, vW, Vf, vX int32
	var oE, vY, vZ, oF, Vg, Vh, v0, bG, v1, Vi, jd, v2, v3, v4, v5, di int32
	var Vj, v6, v7, v8, Vk, v9, wa, bH, Vl, fp, Vm, ar, je, fq, jf, wb int32
	var wc, fr, wd, jg, we, oG, dj, wf, wg, wh, wi, wj, wk, wl, jh, wm int32
	var ji, Vn, Vo, wn, wo, oH, Vp, wp, wq, wr, cG, fs, Vq, ws, Vr, wt int32
	var wu, ft, wv, ww, fu, Vs, wx, oI, wy, wz, wA, wB, Vt, wC, oJ, wD int32
	var wE, oK, Vu, Vv, wF, bI, wG, Vw, Vx, wH, wI, fv, oL, oM, jj, wJ int32
	var oN, wK, wL, Vy, jk, Vz, VA, wM, wN, wO, wP, dk, VB, wQ, wR, wS int32
	var VC, wT, wU, bJ, VD, fw, VE, as, jl, fx, jm, wV, wW, fy, wX, jn int32
	var wY, oO, dl, wZ, w0, w1, w2, w3, w4, w5, jo, w6, jp, VF, VG, w7 int32
	var w8, oP, oQ, VH, w9, xa, jq, oR, jr, js, xb, VI, VJ, VK, oS, xc int32
	var VL, fz, VM, fA, VN, oT, dm, VO, oU, xd, VP, VQ, xe, xf, VR, oV int32
	var xg, oW, fB, xh, VS, VT, VU, VV, VW, VX, jt, dn, xi, xj, xk, xl int32
	var xm, VY, fC, VZ, oX, xn, xo, V0, xp, V1, V2, oY, xq, xr, xs, V3 int32
	var oZ, xt, xu, V4, ju, V5, V6, o0, xv, xw, xx, xy, xz, do, V7, xA int32
	var xB, xC, V8, xD, xE, bK, V9, fD, Wa, at, jv, fE, jw, xF, xG, fF int32
	var xH, jx, xI, o1, dp, xJ, xK, xL, xM, xN, xO, xP, jy, xQ, jz, Wb int32
	var Wc, xR, xS, o2, jA, Wd, xT, fG, fH, xU, jB, xV, We, Wf, au, bx int32
	var Wg, Wh, Wi, Wj, fI, Wk, xW, Wl, xX, xY, fJ, xZ, x0, fK, Wm, x1 int32
	var o3, x2, x3, x4, x5, Wn, x6, o4, x7, x8, o5, Wo, Wp, x9, bL, ya int32
	var Wq, o6, yb, yc, dq, Wr, yd, ye, yf, Ws, yg, yh, bM, Wt, fL, Wu int32
	var av, jC, fM, jD, yi, yj, fN, yk, jE, yl, o7, dr, ym, yn, yo, yp int32
	var yq, yr, ys, jF, yt, jG, Wv, Ww, yu, yv, o8, yw, Wx, yx, aa, Wy int32
	var Wz, WA, WB, cH, cI, fO, WC, yy, WD, yz, yA, fP, yB, yC, fQ, WE int32
	var yD, o9, yE, yF, yG, yH, WF, yI, pa, yJ, yK, pb, WG, WH, yL, bN int32
	var yM, WI, cJ, pc, jH, WJ, WK, WL, WM, WN, yN, ab, WO, yO, yP, WP int32
	var WQ, yQ, pd, WR, WS, WT, WU, cK, fR, WV, yR, WW, yS, yT, fS, yU int32
	var yV, fT, WX, yW, pe, yX, yY, yZ, y0, WY, y1, pf, y2, y3, pg, WZ int32
	var W0, y4, bO, y5, y6, y7, cL, fU, W1, y8, W2, y9, za, fV, zb, zc int32
	var fW, W3, zd, ph, ze, zf, zg, zh, W4, zi, pi, zj, zk, pj, W5, W6 int32
	var zl, bP, zm, W7, ad, ds, dt, W8, jI, W9, zn, Xa, zo, Xb, zp, Xc int32
	var Xd, zq, zr, du, Xe, zs, zt, zu, zv, Xf, zw, Xg, Xh, pk, zx, zy int32
	var Xi, zz, zA, zB, pl, zC, Xj, pm, Xk, Xl, cM, pn, po, zD, zE, zF int32
	var Xm, cN, Xn, zG, Xo, Xp, zH, zI, aw, Xq, zJ, zK, zL, dv, Xr, zM int32
	var zN, zO, zP, Xs, zQ, Xt, Xu, pp, zR, zS, Xv, zT, pq, O, Xw, Xx int32
	var Xy, Xz, cO, fX, XA, zU, XB, zV, zW, fY, zX, zY, fZ, XC, zZ, pr int32
	var z0, z1, z2, z3, XD, z4, ps, z5, z6, pt, XE, XF, z7, bQ, z8, XG int32
	var pu, jJ, XH, XI, XJ, XK, XL, z9, bR, pv, XM, jK, XN, Aa, XO, Ab int32
	var XP, Ac, pw, Ad, Ae, jL, Af, px, py, XQ, jM, XR, Ag, XS, bS, Ah int32
	var XT, XU, XV, cP, Ai, Aj, dw, XW, Ak, Al, Am, An, XX, Ao, XY, XZ int32
	var pz, Ap, Aq, X0, Ar, As, dx, X1, At, Au, Av, Aw, X2, Ax, X3, X4 int32
	var jN, Ay, f0, Az, X5, cQ, AA, X6, cR, AB, f1, X7, pA, AC, AD, X8 int32
	var AE, X9, f2, pB, ax, dy, f3, jO, jP, AF, pC, dz, AG, AH, AI, AJ int32
	var AK, AL, AM, jQ, AN, jR, Ya, Yb, pD, AO, AP, Yc, Yd, cS, AQ, AR int32
	var dA, Ye, AS, AT, AU, AV, Yf, AW, Yg, Yh, pE, AX, AY, Yi, Yj, cT int32
	var AZ, Y, by, Yk, jS, Yl, A0, Ym, A1, Yn, A2, Yo, A3, pF, Yp, A4 int32
	var Yq, pG, A5, A6, pH, Yr, bT, bU, bV, A7, A8, Ys, pI, Yt, A9, Ba int32
	var Bb, E, f4, Bc, Yu, Bd, Yv, pJ, Yw, f5, Yx, f6, Yy, pK, f7, jT int32
	var Be, Bf, dB, Yz, f8, YA, YB, Bg, YC, Bh, Bi, pL, YD, f9, Bj, YE int32
	var YF, YG, YH, YI, YJ, jU, ga, Bk, Bl, gb, YK, pM, Bm, Bn, YL, Bo int32
	var YM, YN, pN, Bp, Bq, Br, YO, Bs, YP, dC, dD, YQ, ay, YR, az, aA int32
	var aB, Bt, F, pO, Bu, Bv, YS, gc, YT, aC, jV, gd, jW, Bw, Bx, ge int32
	var By, jX, Bz, pP, dE, BA, BB, BC, BD, BE, BF, BG, jY, BH, jZ, YU int32
	var YV, BI, BJ, BK, bW, YW, gf, YX, aD, j0, gg, j1, BL, BM, gh, BN int32
	var j2, BO, pQ, dF, BP, BQ, BR, BS, BT, BU, BV, j3, BW, j4, YY, YZ int32
	var BX, BY, BZ, bX, Y0, gi, Y1, aE, j5, gj, j6, B0, B1, gk, B2, j7 int32
	var B3, pR, dG, B4, B5, B6, B7, B8, B9, Ca, j8, Cb, j9, Y2, Y3, Cc int32
	var Cd, Ce, bY, Y4, gl, Y5, aF, ka, gm, kb, Cf, Cg, gn, Ch, kc, Ci int32
	var pS, dH, Cj, Ck, Cl, Cm, Cn, Co, Cp, kd, Cq, ke, Y6, Y7, Cr, Cs int32
	var Ct, bZ, Y8, gp, Y9, aG, kf, gq, kg, Cu, Cv, gr, Cw, kh, Cx, pT int32
	var dI, Cy, Cz, CA, CB, CC, CD, CE, ki, CF, kj, Za, Zb, CG, CH, CI int32
	var b0, Zc, gs, Zd, aH, kk, gt, kl, CJ, CK, gu, CL, km, CM, pU, dJ int32
	var CN, CO, CP, CQ, CR, CS, CT, kn, CU, ko, Ze, Zf, pV, CV, CW, Zg int32
	var CX, dK, Zh, CY, CZ, C0, Zi, C1, C2, b1, Zj, gv, Zk, aI, kp, gw int32
	var kq, C3, C4, gx, C5, kr, C6, pW, dL, C7, C8, C9, Da, Db, Dc, Dd int32
	var ks, De, kt, Zl, Zm, Df, Dg, Dh, b2, Zn, gy, Zo, aJ, ku, gz, kv int32
	var Di, Dj, gA, Dk, kw, Dl, pX, dM, Dm, Dn, Do, Dp, Dq, Dr, Ds, kx int32
	var Dt, ky, Zp, Zq, pY, Du, Dv, Zr, Dw, dN, Zs, Dx, Dy, Dz, Zt, DA int32
	var DB, b3, Zu, gB, Zv, aK, kz, gC, kA, DC, DD, gD, DE, kB, DF, pZ int32
	var dO, DG, DH, DI, DJ, DK, DL, DM, kC, DN, kD, Zw, Zx, DO, DP, DQ int32
	var b4, Zy, gE, Zz, aL, kE, gF, kF, DR, DS, gG, DT, kG, DU, p0, dP int32
	var DV, DW, DX, DY, DZ, D0, D1, kH, D2, kI, ZA, ZB, p1, D3, D4, ZC int32
	var D5, dQ, ZD, D6, D7, D8, ZE, D9, Ea, b5, ZF, gH, ZG, aM, kJ, gI int32
	var kK, Eb, Ec, gJ, Ed, kL, Ee, p2, dR, Ef, Eg, Eh, Ei, Ej, Ek, El int32
	var kM, Em, kN, ZH, ZI, En, Eo, Ep, b6, ZJ, gK, ZK, aN, kO, gL, kP int32
	var Eq, Er, gM, Es, kQ, Et, p3, dS, Eu, Ev, Ew, Ex, Ey, Ez, EA, kR int32
	var EB, kS, ZL, ZM, p4, EC, ED, ZN, EE, dT, ZO, EF, EG, EH, ZP, EI int32
	var EJ, b7, ZQ, gN, ZR, aO, kT, gO, kU, EK, EL, gP, EM, kV, EN, p5 int32
	var dU, EO, EP, EQ, ER, ES, ET, EU, kW, EV, kX, ZS, ZT, EW, EX, EY int32
	var aP, ZU, ZV, p6, ZW, EZ, E0, p7, ZX, kY, ZY, p8, ZZ, E1, bz, E2 int32
	var kZ, p9, b8, Z0, Z1, Z2, Z3, gQ, Z4, E3, Z5, E4, E5, gR, E6, E7 int32
	var gS, Z6, E8, qa, E9, Fa, Fb, Fc, Z7, Fd, qb, Fe, Ff, qc, Z8, Z9 int32
	var Fg, b9, Fh, aaa, qd, Fi, Fj, Fk, aab, gT, aac, ae, Fl, cU, aad, qe int32
	var Fm, qf, qg, k0, qh, qi, Fn, qj, qk, gU, ql, Fo, Fp, Fq, Fr, Fs int32
	var qm, k1, qn, Ft, qo, qp, Fu, Fv, Fw, Fx, n, c, cV, G, e, P int32
	var Q, g, j, o, dV, dW, p, u, v, C, q, dX, dY, H, N, R int32
	var I, s, t, w, A, Fy, gV, aae, qq, Fz, FA, aaf, FB, aag, gW, qr int32
	var aQ, dZ, gX, k2, k3, FC, qs, d0, FD, FE, FF, FG, FH, FI, FJ, k4 int32
	var FK, k5, aah, aai, qt, FL, FM, aaj, gY, FN, gZ, qu, k6, aak, FO, aal int32
	var FP, FQ, FR, qv, FS, g0, aam, qw, FT, FU, aan, FV, aao, g1, qx, aR int32
	var d1, g2, k7, k8, FW, qy, d2, FX, FY, FZ, F0, F1, F2, F3, k9, F4 int32
	var la, aap, aaq, qz, F5, F6, F7, aar, F8, aas, F9, aat, aau, aav, aaw, cW int32
	var cX, aax, Ga, d3, aay, Gb, Gc, Gd, Ge, aaz, Gf, aaA, aaB, qA, Gg, Gh int32
	var aaC, aaD, Gi, Gj, Gk, g3, aaE, qB, Gl, af, aaF, Gm, Gn, aaG, aaH, Go int32
	var Gp, aaI, aaJ, aaK, aaL, cY, g4, aaM, Gq, aaN, Gr, Gs, g5, Gt, Gu, g6 int32
	var aaO, Gv, qC, Gw, Gx, Gy, Gz, aaP, GA, qD, GB, GC, qE, aaQ, aaR, GD int32
	var ca, GE, GF, aaS, cZ, g7, aaT, GG, aaU, GH, GI, g8, GJ, GK, g9, aaV int32
	var GL, qF, GM, GN, GO, GP, aaW, GQ, qG, GR, GS, qH, aaX, aaY, GT, cb int32
	var GU, aaZ, d4, c0, aa0, GV, d5, aa1, GW, GX, GY, GZ, aa2, G1, bA, aa3 int32
	var ha, lb, bB, d6, lc, c1, qI, G2, ld, G3, le, qJ, aa4, aa5, qK, G4 int32
	var G5, aa6, G6, G7, G8, qL, qM, qN, G9, aa7, hb, aa8, qO, hc, Ha, lf int32
	var hd, aa9, qP, Hb, aS, c2, aba, ai, Hc, Hd, qQ, He, Hf, abb, Hg, Hh int32
	var Hi, he, qR, lg, qS, Hj, abc, abd, hf, abe, qT, Hk, Hl, abf, Hm, hg int32
	var abg, qU, Hn, Ho, abh, Hp, abi, hh, qV, aT, d7, hi, lh, li, Hq, qW int32
	var d8, Hr, Hs, Ht, Hu, Hv, Hw, Hx, lj, Hy, lk, abj, abk, Hz, HA, HB int32
	var HC, hj, abl, qX, HD, HE, abm, HF, abn, hk, qY, aU, d9, hl, ll, lm int32
	var HG, qZ, ea, HH, HI, HJ, HK, HL, HM, HN, ln, HO, lo, abo, abp, HP int32
	var HQ, HR, abq, hm, q0, aV, eb, hn, lp, lq, HS, q1, ec, HT, HU, HV int32
	var HW, HX, HY, HZ, lr, H0, ls, abr, abs, H1, H2, H3, H4, H5, c3, H6 int32
	var H7, abt, abu, H8, lt, H9, abv, cc, abw, abx, cd, Ia, lu, Ib, Ic, Id int32
	var lv, ho, Ie, q2, If, aby, abz, hp, abA, q3, Ig, Ih, abB, Ii, abC, hq int32
	var q4, aW, ed, hr, lw, lx, Ij, q5, ee, Ik, Il, Im, In, Io, Ip, Iq int32
	var ly, Ir, lz, abD, abE, q6, Is, It, abF, q7, q8, Iu, Iv, Iw, Ix, Iy int32
	var hs, abG, q9, Iz, IA, abH, IB, abI, ht, ra, aX, ef, hu, lA, lB, IC int32
	var rb, eg, ID, IE, IF, IG, IH, II, IJ, lC, IK, lD, abJ, abK, IL, IM int32
	var IN, hv, lE, lF, IO, abL, rc, lG, abM, IP, abN, IQ, IR, IS, rd, IT int32
	var eh, re, hw, abO, rf, IU, IV, abP, IW, abQ, hx, rg, aY, ei, hy, lH int32
	var lI, IX, rh, ej, IY, IZ, I0, I1, I2, I3, I4, lJ, I5, lK, abR, abS int32
	var ri, I6, I7, I8, abT, I9, rj, abU, Ja, Jb, abV, hz, abW, rk, Jc, Jd int32
	var abX, Je, abY, hA, rl, aZ, ek, hB, lL, lM, Jf, rm, el, Jg, Jh, Ji int32
	var Jj, Jk, Jl, Jm, lN, Jn, lO, abZ, ab0, rn, Jo, Jp, ab1, Jq, ab2, ab3 int32
	var Jr, ro, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB, JC, hC, ab4, rp int32
	var JD, JE, ab5, JF, ab6, hD, rq, a0, em, hE, lP, lQ, JG, rr, en, JH int32
	var JI, JJ, JK, JL, JM, JN, lR, JO, lS, ab7, ab8, rs, JP, JQ, ab9, JR int32
	var JS, JT, JU, rt, JV, aca, ru, acb, acc, hF, hG, hH, JW, JX, eo, acd int32
	var JY, JZ, rv, J0, J1, hI, c4, J2, lT, rw, a1, lU, lV, lW, lX, lY int32
	var lZ, ep, rx, ry, rz, J3, l1, J4, J5, J6, ace, J7, J8, rA, acf, J9 int32
	var Ka, rB, Kb, Kc, Kd, l2, acg, Ke, Kf, ach, Kg, Kh, rC, Ki, Kj, Kk int32
	var rD, aci, Kl, Km, Kn, acj, Ko, Kp, Kq, Kr, Ks, Kt, rE, rF, ack, Ku int32
	var Kv, rG, acl, Kw, Kx, Ky, l3, acm, Kz, KA, KB, KC, acn, KD, KE, KF int32
	var KG, KH, KI, KJ, rH, rI, aco, KK, KL, rJ, acp, KM, KN, KO, rK, acq int32
	var KP, KQ, KR, KS, rL, acr, acs, act, acu, acv, acw, acx, KT, KU, acy, KV int32
	var KW, eq, acz, KX, KY, KZ, K0, acA, K1, a2, acB, hJ, rM, a3, c5, K2 int32
	var rN, l4, l5, K3, rO, er, K4, K5, K6, K7, K8, K9, La, l6, Lb, l7 int32
	var acC, acD, rP, Lc, Ld, acE, Le, rQ, l8, l9, rR, ma, mb, mc, md, me int32
	var rS, mf, acF, mg, acG, rT, mh, Lf, Lg, Lh, Li, Lj, mi, Lk, es, ce int32
	var et, mj, mk, ml, mm, mn, c6, acH, acI, mo, Ll, acJ, Lm, Ln, Lo, Lp int32
	var acK, Lq, Lr, cf, acL, acM, acN, acO, acP, acQ, Ls, Lt, Lu, Lv, Lw, Lx int32
	var Ly, Lz, rU, LA, rV, LB, rW, cg, c7, LC, rX, LD, rY, rZ, hK, LE int32
	var r0, LF, r1, LG, r2, LH, r3, hL, r4, c8, acR, mp, r5, LI, LJ, acS int32
	var LK, LL, r6, r7, acT, LM, LN, r8, LO, acU, LP, LQ, r9, acV, LR, LS int32
	var LT, acW, LU, LV, LW, LX, LY, LZ, acX, sa, sb, acY, sc, sd, L0, acZ int32
	var Ma, Mb, se, ac0, Mc, Md, Me, sf, ac1, sg, sh, Mf, ac2, Mg, Mh, si int32
	var ac3, Mi, Mj, Mk, ac4, Ml, Mm, Mn, Mo, Mp, Mq, Mr, ac5, sj, sk, ac6 int32
	var sl, sm, Ms, ac7, Mt, Mu, sn, ac8, Mv, Mw, Mx, My, so, ac9, ada, adb int32
	var adc, add, ade, adf, Mz, MA, adg, MB, MC, eu, adh, MD, ME, MF, MG, adi int32
	var MH, a4, adj, hM, sp, a5, c9, MI, sq, mq, mr, MJ, sr, ev, MK, ML int32
	var MM, MN, MO, MP, MQ, ms, MR, mt, adk, adl, ss, MS, MT, adm, MU, ew int32
	var ex, ey, ez, st, su, sv, sw, sx, adn, sy, mu, mv, mw, mx, my, ado int32
	var sz, MV, MW, MX, MY, MZ, adp, sA, adq, adr, sB, hN, sC, M0, mz, ads int32
	var M1, M2, adt, mA, M3, mB, adu, M4, adv, adw, sD, aj, a6, a7, a8, a9 int32
	var sE, sF, mC, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, sY, sZ, s0, V, s1, eA, hO, s2, s3, s4, s5 int32
	var s6, s7, s8, s9, ta, tb, tc, td, te, hP, adx, tf, M5, M6, ady, M7 int32
	var adz, hQ, tg, ba, eB, hR, mD, mE, M8, th, eC, M9, Na, Nb, Nc, Nd int32
	var Ne, Nf, mF, Ng, mG, adA, adB, ti, Nh, Ni, adC, i, f, ch, r, k int32
	var S, W, ak, ci, cj, l, x, y, z, al, ck, am, an, ao, T, adD int32
	var X, cl, bC, Nj, hS, adE, tj, Nk, Nl, Nm, tk, mH, mI, Nn, No, Np int32
	var tl, Nq, Nr, J, Ns, adF, Nt, Nu, mJ, Nv, adG, hT, adH, mK, Nw, tm int32
	var Nx, adI, Ny, Nz, hU, adJ, NA, NB, adK, adL, NC, tn, adM, adN, adO, adP int32
	var adQ, adR, da, hV, adS, ND, adT, NE, NF, hW, NG, NH, hX, adU, NI, to int32
	var NJ, NK, NL, NM, adV, NN, tp, NO, NP, tq, adW, adX, NQ, cm, NR, NS int32
	var NT, db, hY, adY, NU, adZ, NV, NW, hZ, NX, NY, h0, ad0, NZ, tr, N0 int32
	var N1, N2, N3, ad1, N4, ts, N5, N6, tt, ad2, ad3, N7, cn, N8, ad4, ad5 int32
	var N9, h1, ad6, tu, Oa, Ob, ad7, Oc, ad8, h2, tv, bb, eD, h3, mL, mM int32
	var Od, tw, eE, Oe, Of, Og, Oh, Oi, Oj, Ok, mN, Ol, mO, ad9, aea, tx int32
	var Om, On, aeb, aec, aed, aee, eF, ty, tz, aef, Oo, Op, tA, Oq, co, aeg int32
	var aeh, Or, aei, mP, tB, tC, Os, Ot, aej, Ou, Ov, Ow, aek, mQ, Ox, eG int32
	var Oy, ael, aem, mR, Oz, aen, tD, OA, aeo, aep, cp, OB, OC, aeq, tE, aer int32
	var OD, tF, aes, h4, OE, aet, aeu, aev, aew, OF, tG, aex, OG, aey, OH, aez int32
	var OI, aeA, aeB, aeC, aeD, OJ, OK, aeE, aeF, mS, h5, OL, OM, h6, aeG, tH int32
	var ON, OO, aeH, OP, aeI, h7, tI, bc, eH, h8, mT, mU, OQ, tJ, eI, OR int32
	var OS, OT, OU, OV, OW, OX, mV, OY, mW, aeJ, aeK, tK, OZ, O0, O1, aeL int32
	var aeM, mX, aeN, O2, aeO, O3, aeP, O4, aeQ, O5, aeR, tL, aeS, h9, aeT, ia int32
	var aeU, tM, ib, mY, O6, O7, eJ, aeV, ic, aeW, aeX, O8, aeY, O9, Pa, tN int32
	var aeZ, id, Pb, ae0, ae1, ae2, ae3, ae4, ae5, mZ, ie, Pc, Pd, ig, ae6, tO int32
	var Pe, Pf, ae7, Pg, ae8, ae9, tP, Ph, Pi, Pj, afa, Pk, afb, eK, eL, afc int32
	var bd, afd, be, bf, bg, Pl, K, tQ, Pm, Pn, afe, ih, aff, bh, m0, ii int32
	var m1, Po, Pp, ij, Pq, m2, Pr, tR, eM, Ps, Pt, Pu, Pv, Pw, Px, Py int32
	var m3, Pz, m4, afg, afh, PA, PB, PC, cq, afi, ik, afj, bi, m5, il, m6 int32
	var PD, PE, im, PF, m7, PG, tS, eN, PH, PI, PJ, PK, PL, PM, PN, m8 int32
	var PO, m9, afk, afl, PP, PQ, PR, cr, afm, in, afn, bj, na, io, nb, PS int32
	var PT, ip, PU, nc, PV, tT, eO, PW, PX, PY, PZ, P0, P1, P2, nd, P3 int32
	var ne, afo, afp, P4, P5, P6, cs, afq, iq, afr, bk, nf, ir, ng, P7, P8 int32
	var is, P9, nh, Qa, tU, eP, Qb, Qc, Qd, Qe, Qf, Qg, Qh, ni, Qi, nj int32
	var afs, aft, Qj, Qk, Ql, ct, afu, it, afv, bl, nk, iu, nl, Qm, Qn, iv int32
	var Qo, nm, Qp, tV, eQ, Qq, Qr, Qs, Qt, Qu, Qv, Qw, nn, Qx, no, afw int32
	var afx, Qy, Qz, QA, cu, afy, iw, afz, bm, np, ix, nq, QB, QC, iy, QD int32
	var nr, QE, tW, eR, QF, QG, QH, QI, QJ, QK, QL, ns, QM, nt, afA, afB int32
	var tX, QN, QO, afC, QP, eS, afD, QQ, QR, QS, afE, QT, QU, cv, afF, iz int32
	var afG, bn, nu, iA, nv, QV, QW, iB, QX, nw, QY, tY, eT, QZ, Q0, Q1 int32
	var Q2, Q3, Q4, Q5, nx, Q6, ny, afH, afI, Q7, Q8, Q9, cw, afJ, iC, afK int32
	var bo, nz, iD, nA, Ra, Rb, iE, Rc, nB, Rd, tZ, eU, Re, Rf, Rg, Rh int32
	var Ri, Rj, Rk, nC, Rl, nD, afL, afM, t0, Rm, Rn, afN, Ro, eV, afO, Rp int32
	var Rq, Rr, afP, Rs, Rt, cx, afQ, iF, afR, bp, nE, iG, nF, Ru, Rv, iH int32
	var Rw, nG, Rx, t1, eW, Ry, Rz, RA, RB, RC, RD, RE, nH, RF, nI, afS int32
	var afT, RG, RH, RI, cy, afU, iI, afV, bq, nJ, iJ, nK, RJ, RK, iK, RL int32
	var nL, RM, t2, eX, RN, RO, RP, RQ, RR, RS, RT, nM, RU, nN, afW, afX int32
	var t3, RV, RW, afY, RX, eY, afZ, RY, RZ, R0, af0, R1, R2, cz, af1, iL int32
	var af2, br, nO, iM, nP, R3, R4, iN, R5, nQ, R6, t4, eZ, R7, R8, R9 int32
	var Sa, Sb, Sc, Sd, nR, Se, nS, af3, af4, Sf, Sg, Sh, cA, af5, iO, af6 int32
	var bs, nT, iP, nU, Si, Sj, iQ, Sk, nV, Sl, t5, e0, Sm, Sn, So, Sp int32
	var Sq, Sr, Ss, nW, St, nX, af7, af8, t6, Su, Sv, af9, Sw, e1, aga, Sx int32
	var Sy, Sz, agb, SA, SB, cB, agc, iR, agd, bt, nY, iS, nZ, SC, SD, iT int32
	var SE, n0, SF, t7, e2, SG, SH, SI, SJ, SK, SL, SM, n1, SN, n2, age int32
	var agf, SO, SP, SQ, bu, agg, agh, t8, agi, SR, ag, agj, n3, agk, t9, agl int32
	var SS, bD, ST, n4, ua, cC, agm, agn, ago, agp, iU, agq, SU, agr, SV, SW int32
	var iV, SX, SY, iW, ags, SZ, ub, S0, S1, S2, S3, agt, S4, uc, S5, S6 int32
	var ud, agu, agv, S7, cD, S8, agw, ue, S9, Ta, Tb, agx, iX, agy, ah, Tc int32
	var dc, agz, uf, Td, ug, uh, n5, ui, uj, Te, iY, uk, ul, um, Tf, Tg int32
	var Th, Ti, Tj, un, n6, uo, Tk, up, uq, Tl, Tm, Tn, agA, iZ, agB, ur int32
	var agC, To, Tp, Tq, agD, cE, L, agE, agF, i0 int32
	var Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, i1, Tz, TA, TB, n7, TC, n8, TD int64
	var n9, TE, TF, TG, TH, TI, TJ, agG, TK, TL, oa, TM, ob, oc, TN, TO int64
	var us, agH, TP, TQ, TR, U, i2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = TU, TX, T9, UP, U1, Vj, VB, VN, VZ, V7, Wr, W9, Xe, Xr, XN, XR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = XW, X1, X7, Ye, Yl, Yy, YK, YQ, Zh, Zs, ZD, ZO, ZY, aac, aae, aak
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aam, aay, aa1, aa8, aba, abe, abg, abl, abA, abG, abM, abO, abW, ab4, acf, ach
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ack, aco, acz, acT, acY, ac1, ac6, adh, adx, adH, ad6, aeh, aek, aem, aeG, aeU
	_, _, _, _, _, _, _, _, _ = ae6, afc, afD, afO, afZ, aga, agk, agy, agB
	e3 = 0
	TS = m.G0
	d = TS - 208
	m.G0 = d
	h = l0 + 32
	od = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	TT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	TU = base.B2i32(6 < uint32(e4))
	if 6 < uint32(e4) {
		goto fs
	}
	oe = e4
ft:
	if uint32(oe) <= uint32(od) {
		goto fu
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 6 < uint32(e4) {
		goto fv
	}
	uL = h
fw:
	Tr = *(*int64)(unsafe.Add(a, uint32(od<<3+uL)))
	uM = od + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = uM
	if uM != oe {
		i0 = d
		i2 = Tr
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	if 6 < uint32(e4) {
		goto fx
	}
	uN = 80
fy:
	*(*int32)(unsafe.Add(a, uint32(l0+uN))) = 0
	i0 = d
	i2 = Tr
E:
	m.G0 = i0 + 208
	m.StepsLeft = b
	return i2
g:
	m.StepsLeft = b - 1
	Fn197(m, 25311940, 59, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	agE = *(*int32)(unsafe.Add(a, uint32(L)+112))
	if uint32(agE) < 8 {
		i0 = L
		i2 = U
		goto E
	}
	agF = *(*int32)(unsafe.Add(a, uint32(L)+116))
	m.StepsLeft = b - 1
	Fn1062(m, agF)
	a = m.M
	b = m.StepsLeft
	i0 = L
	i2 = U
	goto E
f:
	A7 = l0 + 120
	A8 = l0 + 196
	Ys = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Yt = base.B2i32(10 < uint32(pI))
	if 10 < uint32(pI) {
		goto fz
	}
	A9 = pI
fA:
	if A9 == 0 {
		goto bm
	}
	Ba = 116
	Bb = l0 + Ba
	E = d + 120
	f4 = d + Ba
	Bc = Yt
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yu = *(*int32)(unsafe.Add(a, uint32(Bb)))
	if Bc&1 != 0 {
		goto fC
	}
	Bd = Bb
fD:
	Yv = *(*int32)(unsafe.Add(a, uint32(Bd)+4))
	if Yv&1073741312 != 55296 {
		goto bm
	}
	pJ = d + 144
	Yw = m.G0
	f5 = Yw - 16
	m.G0 = f5
	Yx = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Yy = base.B2i32(10 < uint32(f6))
	if 10 < uint32(f6) {
		goto fE
	}
	pK = f6
fF:
	if pK != 0 {
		goto fG
	}
	Bs = 0
fH:
	*(*int32)(unsafe.Add(a, uint32(pJ))) = Bs
	m.G0 = f5 + 16
	YP = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if YP != 0 {
		goto fI
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 21663872)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Yk = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Yl = base.B2i32(10 < uint32(jS))
	if 10 < uint32(jS) {
		goto fJ
	}
	A0 = jS
fK:
	if A0 != 0 {
		goto fL
	}
fM:
	A2 = Y & 255
	if 192 <= uint32(A2) {
		goto fN
	}
	TG = base.I64_extend_i32_u(Y)
	TH = base.I64_extend_i32_u(Y<<8&65280) | (TG<<32|TG<<16)&-281470698520576
fO:
	Yo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Yo
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	L = d
	U = TH
	goto a
fP:
	pq = B - 44032
	if 11172 <= uint32(pq) {
		goto fQ
	}
	pw = 65535
	*(*int32)(unsafe.Add(a, uint32(l0))) = pw
	Ad = pq & pw
	Ae = 28
	jL = base.I32_rem_u_s(Ad, Ae)
	Af = 588
	px = base.I32_div_u_s(Ad, Af)
	py = base.I32_div_u_s((pq-px*Af)&pw, Ae)
	XQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	XR = base.B2i32(10 < uint32(jM))
	if 10 < uint32(jM) {
		goto fR
	}
	Ag = jM
fS:
	if Ag == 0 {
		goto dc
	}
	XS = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bS = l0 + 116
	if 10 < uint32(jM) {
		goto fT
	}
	Ah = bS
fU:
	XT = *(*int32)(unsafe.Add(a, uint32(Ah)+4))
	if XT&1073741312 != 55296 {
		goto dc
	}
	if jL != 0 {
		goto fV
	}
	Ar = py + 4449
fW:
	As = l0 + 120
	dx = *(*int32)(unsafe.Add(a, uint32(bS)+80))
	X1 = base.B2i32(10 < uint32(dx))
	if 10 < uint32(dx) {
		goto fX
	}
	At = 80
fY:
	Au = *(*int32)(unsafe.Add(a, uint32(bS+At)))
	if 10 < uint32(dx) {
		goto fZ
	}
	Av = 10
f0:
	if Au != Av {
		goto f1
	}
	m.StepsLeft = b - 1
	Fn258(m, bS)
	a = m.M
	b = m.StepsLeft
	X3 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	X4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	jN = X3
	Ay = As
	f0 = X4
f2:
	if jN == 0 {
		goto dd
	}
	Az = jN << 3
	if Az == 0 {
		goto dd
	}
	base.MemoryCopy(m, f0+8, f0, Az)
dd:
	*(*int32)(unsafe.Add(a, uint32(Ay))) = jN + 1
	*(*int32)(unsafe.Add(a, uint32(f0))) = Ar
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = 0
	X5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cQ = *(*int32)(unsafe.Add(a, uint32(X5+px<<2)))
	AA = cQ & 255
	if uint32(AA) < 192 {
		goto f3
	}
	switch AA - 193 {
	case 0, 10:
		goto f4
	default:
	}
	if cQ&15 != 2 {
		goto f5
	}
	L = d
	U = base.I64_extend_i32_u(cQ & -256)
	goto a
f6:
	ab = ap & 32767
	if uint32(ab) <= 4095 {
		goto f7
	}
	cK = D + 36
	fR = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	WV = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	yR = *(*int32)(unsafe.Add(a, uint32(cK)+28))
	if uint32(ab) < uint32(yR) {
		goto f8
	}
	bO = fR - 2
j:
	if uint32(bO) < uint32(fR) {
		goto f9
	}
	y5 = cK
ga:
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	if y6 != 192 {
		ad = y6
		ds = D
		goto bn
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cL = y7 + 36
	fU = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	W1 = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	y8 = *(*int32)(unsafe.Add(a, uint32(cL)+28))
	if uint32(ab) < uint32(y8) {
		goto gb
	}
	bP = fU - 2
k:
	if uint32(bP) < uint32(fU) {
		goto gc
	}
	zm = cL
gd:
	W7 = *(*int32)(unsafe.Add(a, uint32(zm)))
	ad = W7
	ds = y7
bn:
	dt = int32(uint32(ap)>>15) & 32767
	W8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	W9 = base.B2i32(10 < uint32(jI))
	if 10 < uint32(jI) {
		goto ge
	}
	zn = jI
gf:
	if zn != 0 {
		goto gg
	}
gh:
	zp = dt - 768
	Xc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Xc) <= uint32(zp) {
		goto h
	}
	Xd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Ts = int64(*(*uint16)(unsafe.Add(a, uint32(Xd+zp<<1))))
	zq = ad & 255
	if 192 <= uint32(zq) {
		goto gi
	}
	Tt = base.I64_extend_i32_u(ad)
	Tu = base.I64_extend_i32_u(ad<<8&65280) | (Tt<<32|Tt<<16)&-281470698520576
gj:
	zr = l0 + 36
	du = *(*int32)(unsafe.Add(a, uint32(h)+48))
	Xe = base.B2i32(6 < uint32(du))
	if 6 < uint32(du) {
		goto gk
	}
	zs = 48
gl:
	zt = *(*int32)(unsafe.Add(a, uint32(h+zs)))
	if 6 < uint32(du) {
		goto gm
	}
	zu = 6
gn:
	if zt != zu {
		goto gp
	}
	m.StepsLeft = b - 1
	Fn398(m, h)
	a = m.M
	b = m.StepsLeft
	Xg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Xh = *(*int32)(unsafe.Add(a, uint32(h)))
	pk = zr
	zx = Xg
	zy = Xh
gq:
	*(*int64)(unsafe.Add(a, uint32(zy+zx<<3))) = Ts<<16 | 1280
	Xi = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = Xi + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65535
	L = d
	U = Tu
	goto a
de:
	if pc != 192 {
		bT = pc
		bU = cJ
		bV = D
		goto f
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(cJ) <= 4095 {
		goto gr
	}
	m.StepsLeft = b - 1
	WN = Fn256(m, jH+36, cJ)
	a = m.M
	b = m.StepsLeft
	yN = WN
gs:
	bT = yN
	bU = cJ
	bV = jH
	goto f
df:
	cI = D + 36
	fO = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	WC = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	yy = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	if uint32(cH) < uint32(yy) {
		goto gt
	}
	bN = fO - 2
l:
	if uint32(bN) < uint32(fO) {
		goto gu
	}
	yM = cI
gv:
	WI = *(*int32)(unsafe.Add(a, uint32(yM)))
	cJ = cH
	pc = WI
	goto de
b:
	if 4095 < uint32(aa) {
		cH = aa
		goto df
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(D)+52))
	Wz = *(*int32)(unsafe.Add(a, uint32(D)+40))
	WA = int32(*(*uint16)(unsafe.Add(a, uint32(Wz+int32(uint32(aa)>>5)&524286))))
	WB = *(*int32)(unsafe.Add(a, uint32(Wy+(WA+aa&63)<<2)))
	cJ = aa
	pc = WB
	goto de
gw:
	if df == 0 {
		aa = ac
		goto b
	}
	xU = d + 120
	jB = de
	xV = os
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	We = int32(*(*uint16)(unsafe.Add(a, uint32(jB))))
	Wf = int32(*(*uint8)(unsafe.Add(a, uint32(jB+2))))
	au = We | Wf<<16
	if au == 1114112 {
		aa = ac
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(au) <= 65535 {
		goto gy
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	Wk = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	xW = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	if uint32(au) < uint32(xW) {
		goto gz
	}
	bL = fI - 2
m:
	if uint32(bL) < uint32(fI) {
		goto gA
	}
	ya = bx
gB:
	Wq = *(*int32)(unsafe.Add(a, uint32(ya)))
	o6 = Wq
gC:
	if o6&1073741312 == 55296 {
		goto gD
	}
	yb = 0
gE:
	yc = d + 112
	dq = *(*int32)(unsafe.Add(a, uint32(d)+112))
	Wr = base.B2i32(7 < uint32(dq))
	if 7 < uint32(dq) {
		goto gF
	}
	yd = 0
gG:
	ye = *(*int32)(unsafe.Add(a, uint32(yc+yd)))
	if 7 < uint32(dq) {
		goto gH
	}
	yf = 7
gI:
	if ye != yf {
		goto gJ
	}
	bM = d + 112
	Wt = m.G0
	fL = Wt - 16
	m.G0 = fL
	Wu = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	av = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 7 < uint32(av) {
		goto gK
	}
	jC = av
gL:
	if jC == -1 {
		goto dg
	}
	if jC != 0 {
		goto gM
	}
	fM = 0
gN:
	if fM == -1 {
		goto dg
	}
	jD = fM + 1
	yi = 8
	if uint32(yi) <= uint32(av) {
		goto gO
	}
	yj = 0
gP:
	fN = *(*int32)(unsafe.Add(a, uint32(bM+yj)))
	if uint32(jD) < uint32(fN) {
		goto gQ
	}
	yk = d + 116
	jE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	yl = 7
	if uint32(av) <= uint32(yl) {
		goto gR
	}
	o7 = av
gS:
	if 7 <= uint32(fM) {
		goto gT
	}
	if 8 <= uint32(av) {
		goto gU
	}
bo:
	m.G0 = fL + 16
	Wv = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Ww = *(*int32)(unsafe.Add(a, uint32(d)+116))
	yu = Ww
	yv = Wv
	o8 = xU
gV:
	yw = 3
	*(*int32)(unsafe.Add(a, uint32(yu+yv<<2))) = au | yb
	Wx = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = Wx + 1
	yx = xV - yw
	if yx != 0 {
		jB = jB + yw
		xV = yx
		goto gx
	}
	aa = ac
	goto b
B:
	m.StepsLeft = b - 1
	Fn407(m, l0, fG, 0)
	a = m.M
	b = m.StepsLeft
	aa = fH
	goto b
gW:
	if uint32(op) < uint32(i6+i7+2) {
		cH = 65533
		goto df
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wH = Vx + i7<<1
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(wH))))
	if uint32(wI^-1058816) < 4293855232 {
		goto gX
	}
	fv = wI
gY:
	oL = i6 << 1
	oM = wH + 2
	jj = d + 120
	wJ = d + 116
	if u8 != 0 {
		goto gZ
	}
	xa = oL + oM
	jq = oM
	oR = 0 - oL
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jq))))
	if uint32(jr^-1058816) < 4293855232 {
		goto g1
	}
	js = jr
g2:
	xb = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	VI = *(*int32)(unsafe.Add(a, uint32(xb)+16))
	VJ = *(*int32)(unsafe.Add(a, uint32(xb)+4))
	VK = int32(*(*uint16)(unsafe.Add(a, uint32(VJ+int32(uint32(jr)>>5)&2046))))
	oS = *(*int32)(unsafe.Add(a, uint32(VI+(VK+jr&63)<<2)))
	if oS&255 != 0 {
		goto g3
	}
	xc = 0
g4:
	if xc == 0 {
		goto g5
	}
	xz = d + 112
	do = *(*int32)(unsafe.Add(a, uint32(d)+112))
	V7 = base.B2i32(7 < uint32(do))
	if 7 < uint32(do) {
		goto g6
	}
	xA = 0
g7:
	xB = *(*int32)(unsafe.Add(a, uint32(xz+xA)))
	if 7 < uint32(do) {
		goto g8
	}
	xC = 7
g9:
	if xB != xC {
		goto ha
	}
	bK = d + 112
	V9 = m.G0
	fD = V9 - 16
	m.G0 = fD
	Wa = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	at = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 7 < uint32(at) {
		goto hb
	}
	jv = at
hc:
	if jv == -1 {
		goto dh
	}
	if jv != 0 {
		goto hd
	}
	fE = 0
he:
	if fE == -1 {
		goto dh
	}
	jw = fE + 1
	xF = 8
	if uint32(xF) <= uint32(at) {
		goto hf
	}
	xG = 0
hg:
	fF = *(*int32)(unsafe.Add(a, uint32(bK+xG)))
	if uint32(jw) < uint32(fF) {
		goto hh
	}
	xH = d + 116
	jx = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	xI = 7
	if uint32(at) <= uint32(xI) {
		goto hi
	}
	o1 = at
hj:
	if 7 <= uint32(fE) {
		goto hk
	}
	if 8 <= uint32(at) {
		goto hl
	}
bp:
	m.G0 = fD + 16
	Wb = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Wc = *(*int32)(unsafe.Add(a, uint32(d)+116))
	xR = Wb
	xS = Wc
	o2 = jj
hm:
	jA = 2
	*(*int32)(unsafe.Add(a, uint32(xS+xR<<(uint(jA)%32)))) = oS<<24 | js
	Wd = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = Wd + 1
	xT = oR + jA
	if xT != jA {
		jq = jq + jA
		oR = xT
		goto g0
	}
	aa = fv
	goto b
hn:
	i0 = d
	i2 = 4311744768
	goto E
ho:
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cG = wr + 36
	fs = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	Vq = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	ws = *(*int32)(unsafe.Add(a, uint32(cG)+28))
	if uint32(B) < uint32(ws) {
		goto hp
	}
	bI = fs - 2
n:
	if uint32(bI) < uint32(fs) {
		goto hq
	}
	wG = cG
hr:
	Vw = *(*int32)(unsafe.Add(a, uint32(wG)))
	Y = Vw
	by = wr
	goto A
hs:
	if ap&1073676288 == 0 {
		goto fP
	}
	if ap&65504 != 0 {
		goto f6
	}
	u7 = 16
	u8 = ap & u7
	i6 = ap & 15
	i7 = int32(uint32(uJ)>>(uint(u7)%32)) - 1
	op = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(i7) < uint32(op) {
		goto gW
	}
	i8 = 1
	oq = 65533
	u9 = i6 + i8
	va = i7 - op
	vb = u9 + va
	if uint32(vb) < uint32(u9) {
		de = i8
		df = e3
		ac = oq
		goto bq
	}
	Uw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Uw) < uint32(vb) {
		de = i8
		df = e3
		ac = oq
		goto bq
	}
	Ux = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	or = Ux + va*3
	Uy = int32(*(*uint16)(unsafe.Add(a, uint32(or))))
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(or+2))))
	vc = Uy | Uz<<16
	if vc == 1114112 {
		de = i8
		df = e3
		ac = oq
		goto bq
	}
	de = or + 3
	df = i6
	ac = vc
bq:
	os = df * 3
	if u8 != 0 {
		goto gw
	}
	if df == 0 {
		aa = ac
		goto b
	}
	vd = de + os
	ve = d + 120
	i9 = de
	ot = 3 - os
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UA = int32(*(*uint16)(unsafe.Add(a, uint32(i9))))
	UB = int32(*(*uint8)(unsafe.Add(a, uint32(i9+2))))
	Z = UA | UB<<16
	if Z == 1114112 {
		aa = ac
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(Z) <= 65535 {
		goto hu
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	UG = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	vf = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	if uint32(Z) < uint32(vf) {
		goto hv
	}
	bF = ff - 2
o:
	if uint32(bF) < uint32(ff) {
		goto hw
	}
	vt = bv
hx:
	UM = *(*int32)(unsafe.Add(a, uint32(vt)))
	ja = UM
hy:
	vu = i9 + 3
	if ja&255 != 0 {
		goto hz
	}
	vv = 0
hA:
	if vv == 0 {
		goto hB
	}
	v5 = d + 112
	di = *(*int32)(unsafe.Add(a, uint32(d)+112))
	Vj = base.B2i32(7 < uint32(di))
	if 7 < uint32(di) {
		goto hC
	}
	v6 = 0
hD:
	v7 = *(*int32)(unsafe.Add(a, uint32(v5+v6)))
	if 7 < uint32(di) {
		goto hE
	}
	v8 = 7
hF:
	if v7 != v8 {
		goto hG
	}
	bH = d + 112
	Vl = m.G0
	fp = Vl - 16
	m.G0 = fp
	Vm = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 7 < uint32(ar) {
		goto hH
	}
	je = ar
hI:
	if je == -1 {
		goto di
	}
	if je != 0 {
		goto hJ
	}
	fq = 0
hK:
	if fq == -1 {
		goto di
	}
	jf = fq + 1
	wb = 8
	if uint32(wb) <= uint32(ar) {
		goto hL
	}
	wc = 0
hM:
	fr = *(*int32)(unsafe.Add(a, uint32(bH+wc)))
	if uint32(jf) < uint32(fr) {
		goto hN
	}
	wd = d + 116
	jg = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	we = 7
	if uint32(ar) <= uint32(we) {
		goto hO
	}
	oG = ar
hP:
	if 7 <= uint32(fq) {
		goto hQ
	}
	if 8 <= uint32(ar) {
		goto hR
	}
br:
	m.G0 = fp + 16
	Vn = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Vo = *(*int32)(unsafe.Add(a, uint32(d)+116))
	wn = Vo
	wo = Vn
	oH = ve
hS:
	*(*int32)(unsafe.Add(a, uint32(wn+wo<<2))) = ja<<24 | Z
	Vp = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = Vp + 1
	wp = 3
	wq = ot + wp
	if wq != wp {
		i9 = vu
		ot = wq
		goto ht
	}
	aa = ac
	goto b
hT:
	if uint32(B) <= 4095 {
		goto hU
	}
	cF = D + 36
	fc = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	Uq = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	uR = *(*int32)(unsafe.Add(a, uint32(cF)+28))
	if uint32(B) < uint32(uR) {
		goto hV
	}
	bE = fc - 2
p:
	if uint32(bE) < uint32(fc) {
		goto hW
	}
	u5 = cF
hX:
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	if u6 == 192 {
		goto ho
	}
	Y = u6
	by = D
	goto A
fs:
	oe = TT
	goto ft
fu:
	of = d + 100
	TV = m.G0
	e5 = TV - 16
	m.G0 = e5
	TW = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	TX = base.B2i32(10 < uint32(e6))
	if 10 < uint32(e6) {
		goto hY
	}
	og = e6
hZ:
	if og != 0 {
		goto h0
	}
	uH = 0
h1:
	*(*int32)(unsafe.Add(a, uint32(of))) = uH
	m.G0 = e5 + 16
	Ue = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if Ue == 0 {
		goto hn
	}
	i5 = l0 + 36
	ok = l0 + 80
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	uI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	B = uI & 16777215
	uJ = ap & 1073741823
	if uJ != 0 {
		goto hs
	}
	uK = B - 4352
	if 255 < uint32(uK) {
		goto hT
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf+uK<<2)))
	Uh = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Y = Ug
	by = Uh
	goto A
hY:
	og = TW
	goto hZ
h0:
	e7 = l0 + 120
	i3 = l0 + 196
	if 10 < uint32(e6) {
		goto h2
	}
	ut = i3
h3:
	uu = og - 1
	*(*int32)(unsafe.Add(a, uint32(ut))) = uu
	dd = l0 + 116
	TY = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 10 < uint32(e6) {
		goto h4
	}
	e8 = dd
h5:
	TZ = *(*int32)(unsafe.Add(a, uint32(e8)))
	T0 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	uv = uu << 3
	if uv != 0 {
		goto h6
	}
h7:
	T1 = *(*int32)(unsafe.Add(a, uint32(e7)))
	uw = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 10 < uint32(uw) {
		goto h8
	}
	ux = uw
h9:
	if ux != 0 {
		goto bs
	}
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if oh == T2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = oh + 2
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(oh))))
	if uint32((e9 - -8192)&65535) <= 63487 {
		goto ia
	}
	m.StepsLeft = b - 1
	Fn265(m, e5+8, l0+88, e9)
	a = m.M
	b = m.StepsLeft
	T7 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	T8 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	i4 = T7
	fa = T8
ib:
	if i4 == 1114112 {
		goto bs
	}
	if fa&1073741312 == 55296 {
		goto ic
	}
	uz = 0
id:
	if fa&1073741568 == 55552 {
		goto ie
	}
	uA = uz | i4
ig:
	fb = *(*int32)(unsafe.Add(a, uint32(i3)))
	T9 = base.B2i32(10 < uint32(fb))
	if 10 < uint32(fb) {
		goto ih
	}
	oi = i3
ii:
	uB = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 10 < uint32(fb) {
		goto ij
	}
	uC = 10
ik:
	if uB != uC {
		goto il
	}
	m.StepsLeft = b - 1
	Fn258(m, dd)
	a = m.M
	b = m.StepsLeft
	Ub = *(*int32)(unsafe.Add(a, uint32(e7)))
	Uc = *(*int32)(unsafe.Add(a, uint32(dd)))
	oj = e7
	uE = Ub
	uF = Uc
im:
	uG = uF + uE<<3
	*(*int32)(unsafe.Add(a, uint32(uG)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(uG))) = uA
	Ud = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = Ud + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(of)+8)) = T0
	*(*int32)(unsafe.Add(a, uint32(of)+4)) = TZ
	uH = 1
	goto h1
h2:
	ut = e7
	goto h3
h4:
	e8 = TY
	goto h5
h6:
	base.MemoryCopy(m, e8, e8+8, uv)
	goto h7
h8:
	ux = T1
	goto h9
ia:
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	T3 = *(*int32)(unsafe.Add(a, uint32(uy)+16))
	T4 = *(*int32)(unsafe.Add(a, uint32(uy)+4))
	T5 = int32(*(*uint16)(unsafe.Add(a, uint32(T4+int32(uint32(e9)>>5)&2046))))
	T6 = *(*int32)(unsafe.Add(a, uint32(T3+(T5+e9&63)<<2)))
	i4 = e9
	fa = T6
	goto ib
ic:
	uz = fa << 24
	goto id
ie:
	uA = i4 | -16777216
	goto ig
ih:
	oi = e7
	goto ii
ij:
	uC = fb
	goto ik
il:
	Ua = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 10 < uint32(fb) {
		goto in
	}
	uD = dd
io:
	oj = oi
	uE = uB
	uF = uD
	goto im
in:
	uD = Ua
	goto io
fv:
	uL = Ui
	goto fw
fx:
	uN = 36
	goto fy
hU:
	Uj = *(*int32)(unsafe.Add(a, uint32(D)+52))
	uO = uI & 63
	uP = int32(uint32(B)>>6) << 1
	Uk = *(*int32)(unsafe.Add(a, uint32(D)+40))
	Ul = int32(*(*uint16)(unsafe.Add(a, uint32(uP+Uk))))
	uQ = *(*int32)(unsafe.Add(a, uint32(Uj+(uO+Ul)<<2)))
	if uQ != 192 {
		Y = uQ
		by = D
		goto A
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Um = *(*int32)(unsafe.Add(a, uint32(ol)+52))
	Un = *(*int32)(unsafe.Add(a, uint32(ol)+40))
	Uo = int32(*(*uint16)(unsafe.Add(a, uint32(Un+uP))))
	Up = *(*int32)(unsafe.Add(a, uint32(Um+(uO+Uo)<<2)))
	Y = Up
	by = ol
	goto A
dj:
	bE = u4 + B&15
	goto p
ip:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+44)))
	if Ur != 0 {
		goto iq
	}
	uS = 1020
ir:
	uT = uS + int32(uint32(B)>>14)
	fd = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if uint32(fd) <= uint32(uT) {
		bE = fc - 1
		goto p
	}
	uU = 1
	uV = fc - uU
	fe = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	Us = int32(*(*uint16)(unsafe.Add(a, uint32(fe+uT<<(uint(uU)%32)))))
	uW = Us + int32(uint32(B)>>9)&31
	if uint32(fd) <= uint32(uW) {
		bE = uV
		goto p
	}
	om = int32(uint32(B) >> 4)
	uX = om & 31
	uY = int32(*(*int16)(unsafe.Add(a, uint32(fe+uW<<1))))
	uZ = uY & 65535
	if 0 <= uY {
		goto is
	}
	u1 = fc - 1
	on = uZ&32767 + (om&24 | int32(uint32(uX)>>3))
	if uint32(fd) <= uint32(on) {
		bE = u1
		goto p
	}
	u2 = om & 7
	u3 = u2 + on + 1
	if uint32(fd) <= uint32(u3) {
		bE = u1
		goto p
	}
	oo = 1
	Uu = int32(*(*uint16)(unsafe.Add(a, uint32(fe+u3<<(uint(oo)%32)))))
	Uv = int32(*(*uint16)(unsafe.Add(a, uint32(fe+on<<(uint(oo)%32)))))
	u4 = Uu | Uv<<(uint(u2<<(uint(oo)%32)+2)%32)&196608
	goto dj
iq:
	if uint32(uR) < 4097 {
		goto ip
	}
	uS = 64
	goto ir
is:
	u0 = uZ + uX
	if uint32(fd) <= uint32(u0) {
		bE = uV
		goto p
	}
	Ut = int32(*(*uint16)(unsafe.Add(a, uint32(fe+u0<<1))))
	u4 = Ut
	goto dj
hW:
	u5 = Uq + bE<<2
	goto hX
hu:
	UC = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	UD = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	UE = int32(*(*uint16)(unsafe.Add(a, uint32(UD+int32(uint32(Z)>>5)&524286))))
	UF = *(*int32)(unsafe.Add(a, uint32(UC+(UE+Z&63)<<2)))
	ja = UF
	goto hy
dk:
	bF = vs + Z&15
	goto o
it:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	UH = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+44)))
	if UH != 0 {
		goto iu
	}
	vg = 1020
iv:
	vh = vg + int32(uint32(Z)>>14)
	fg = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if uint32(fg) <= uint32(vh) {
		bF = ff - 1
		goto o
	}
	vi = 1
	vj = ff - vi
	fh = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	UI = int32(*(*uint16)(unsafe.Add(a, uint32(fh+vh<<(uint(vi)%32)))))
	vk = UI + int32(uint32(Z)>>9)&31
	if uint32(fg) <= uint32(vk) {
		bF = vj
		goto o
	}
	ou = int32(uint32(Z) >> 4)
	vl = ou & 31
	vm = int32(*(*int16)(unsafe.Add(a, uint32(fh+vk<<1))))
	vn = vm & 65535
	if 0 <= vm {
		goto iw
	}
	vp = ff - 1
	ov = vn&32767 + (ou&24 | int32(uint32(vl)>>3))
	if uint32(fg) <= uint32(ov) {
		bF = vp
		goto o
	}
	vq = ou & 7
	vr = vq + ov + 1
	if uint32(fg) <= uint32(vr) {
		bF = vp
		goto o
	}
	ow = 1
	UK = int32(*(*uint16)(unsafe.Add(a, uint32(fh+vr<<(uint(ow)%32)))))
	UL = int32(*(*uint16)(unsafe.Add(a, uint32(fh+ov<<(uint(ow)%32)))))
	vs = UK | UL<<(uint(vq<<(uint(ow)%32)+2)%32)&196608
	goto dk
iu:
	if uint32(vf) < 4097 {
		goto it
	}
	vg = 64
	goto iv
iw:
	vo = vn + vl
	if uint32(fg) <= uint32(vo) {
		bF = vj
		goto o
	}
	UJ = int32(*(*uint16)(unsafe.Add(a, uint32(fh+vo<<1))))
	vs = UJ
	goto dk
hw:
	vt = UG + bF<<2
	goto hx
hz:
	vv = base.B2i32(ja&1073741312 == 55296)
	goto hA
hB:
	UN = m.G0
	fi = UN - 16
	m.G0 = fi
	UO = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	UP = base.B2i32(10 < uint32(fj))
	if 10 < uint32(fj) {
		goto ix
	}
	ox = fj
iy:
	if ox == 0 {
		goto q
	}
	dg = l0 + 116
	UQ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 10 < uint32(fj) {
		goto iz
	}
	oy = dg
iA:
	vw = *(*int32)(unsafe.Add(a, uint32(oy)+4))
	if vw&1073741312 != 55296 {
		goto q
	}
	if ox == 1 {
		goto iB
	}
	m.StepsLeft = b - 1
	Fn410(m, l0)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = fi + 16
	if vu == vd {
		fG = Z
		fH = ac
		goto B
	}
	vM = ot
	jc = vd - 3
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U6 = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(jc+2))))
	aq = U6 | U7<<16
	if aq == 1114112 {
		fG = Z
		fH = ac
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(aq) <= 65535 {
		goto iD
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	Vc = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	vN = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	if uint32(aq) < uint32(vN) {
		goto iE
	}
	bG = fm - 2
r:
	if uint32(bG) < uint32(fm) {
		goto iF
	}
	v1 = bw
iG:
	Vi = *(*int32)(unsafe.Add(a, uint32(v1)))
	jd = Vi
iH:
	if jd&1073741312 == 55296 {
		goto iI
	}
	v2 = 0
iJ:
	m.StepsLeft = b - 1
	Fn407(m, l0, aq|v2, jd)
	a = m.M
	b = m.StepsLeft
	v3 = 3
	v4 = vM + v3
	if v4 != 0 {
		vM = v4
		jc = jc - v3
		goto iC
	}
	fG = Z
	fH = ac
	goto B
ix:
	ox = UO
	goto iy
iz:
	oy = UQ
	goto iA
iB:
	UR = *(*int32)(unsafe.Add(a, uint32(oy)))
	US = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(US)
	if 10 < uint32(fj) {
		goto iK
	}
	vx = 196
iL:
	*(*int32)(unsafe.Add(a, uint32(l0+vx))) = 0
	m.StepsLeft = b - 1
	Fn419(m, l0, UR, vw)
	a = m.M
	b = m.StepsLeft
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	UT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if vy == UT {
		goto q
	}
	oz = l0 + 120
	vz = l0 + 196
	oA = vy
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = oA + 2
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(oA))))
	if uint32((fk - -8192)&65535) <= 63487 {
		goto iN
	}
	m.StepsLeft = b - 1
	Fn265(m, fi+8, l0+88, fk)
	a = m.M
	b = m.StepsLeft
	UY = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	UZ = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	jb = UY
	dh = UZ
iO:
	if jb == 1114112 {
		goto q
	}
	if dh&1073741568 == 55552 {
		goto iP
	}
	vB = dh & 1073741312
	if vB == 55296 {
		goto iQ
	}
	vC = 0
iR:
	vD = vC | jb
	if vB != 55296 {
		goto iS
	}
	vE = vD
iT:
	m.StepsLeft = b - 1
	Fn419(m, l0, vE, dh)
	a = m.M
	b = m.StepsLeft
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if vF != U0 {
		oA = vF
		goto iM
	}
	goto q
iK:
	vx = 120
	goto iL
iS:
	fl = *(*int32)(unsafe.Add(a, uint32(vz)))
	U1 = base.B2i32(10 < uint32(fl))
	if 10 < uint32(fl) {
		goto iU
	}
	oB = vz
iV:
	vG = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 10 < uint32(fl) {
		goto iW
	}
	vH = 10
iX:
	if vG != vH {
		goto iY
	}
	m.StepsLeft = b - 1
	Fn258(m, dg)
	a = m.M
	b = m.StepsLeft
	U3 = *(*int32)(unsafe.Add(a, uint32(oz)))
	U4 = *(*int32)(unsafe.Add(a, uint32(dg)))
	oC = oz
	vJ = U3
	vK = U4
iZ:
	vL = vK + vJ<<3
	*(*int32)(unsafe.Add(a, uint32(vL)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(vL))) = vD
	U5 = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = U5 + 1
	goto q
iN:
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	UU = *(*int32)(unsafe.Add(a, uint32(vA)+16))
	UV = *(*int32)(unsafe.Add(a, uint32(vA)+4))
	UW = int32(*(*uint16)(unsafe.Add(a, uint32(UV+int32(uint32(fk)>>5)&2046))))
	UX = *(*int32)(unsafe.Add(a, uint32(UU+(UW+fk&63)<<2)))
	jb = fk
	dh = UX
	goto iO
iP:
	vE = jb | -16777216
	goto iT
iQ:
	vC = dh << 24
	goto iR
iU:
	oB = oz
	goto iV
iW:
	vH = fl
	goto iX
iY:
	U2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 10 < uint32(fl) {
		goto i0
	}
	vI = dg
i1:
	oC = oB
	vJ = vG
	vK = vI
	goto iZ
i0:
	vI = U2
	goto i1
iD:
	U8 = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	U9 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Va = int32(*(*uint16)(unsafe.Add(a, uint32(U9+int32(uint32(aq)>>5)&524286))))
	Vb = *(*int32)(unsafe.Add(a, uint32(U8+(Va+aq&63)<<2)))
	jd = Vb
	goto iH
dl:
	bG = v0 + aq&15
	goto r
i2:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iE:
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+44)))
	if Vd != 0 {
		goto i3
	}
	vO = 1020
i4:
	vP = vO + int32(uint32(aq)>>14)
	fn = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(fn) <= uint32(vP) {
		bG = fm - 1
		goto r
	}
	vQ = 1
	vR = fm - vQ
	fo = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Ve = int32(*(*uint16)(unsafe.Add(a, uint32(fo+vP<<(uint(vQ)%32)))))
	vS = Ve + int32(uint32(aq)>>9)&31
	if uint32(fn) <= uint32(vS) {
		bG = vR
		goto r
	}
	oD = int32(uint32(aq) >> 4)
	vT = oD & 31
	vU = int32(*(*int16)(unsafe.Add(a, uint32(fo+vS<<1))))
	vV = vU & 65535
	if 0 <= vU {
		goto i5
	}
	vX = fm - 1
	oE = vV&32767 + (oD&24 | int32(uint32(vT)>>3))
	if uint32(fn) <= uint32(oE) {
		bG = vX
		goto r
	}
	vY = oD & 7
	vZ = vY + oE + 1
	if uint32(fn) <= uint32(vZ) {
		bG = vX
		goto r
	}
	oF = 1
	Vg = int32(*(*uint16)(unsafe.Add(a, uint32(fo+vZ<<(uint(oF)%32)))))
	Vh = int32(*(*uint16)(unsafe.Add(a, uint32(fo+oE<<(uint(oF)%32)))))
	v0 = Vg | Vh<<(uint(vY<<(uint(oF)%32)+2)%32)&196608
	goto dl
i3:
	if uint32(vN) < 4097 {
		goto i2
	}
	vO = 64
	goto i4
i5:
	vW = vV + vT
	if uint32(fn) <= uint32(vW) {
		bG = vR
		goto r
	}
	Vf = int32(*(*uint16)(unsafe.Add(a, uint32(fo+vW<<1))))
	v0 = Vf
	goto dl
iF:
	v1 = Vc + bG<<2
	goto iG
iI:
	v2 = jd << 24
	goto iJ
hC:
	v6 = 8
	goto hD
hE:
	v8 = di
	goto hF
hG:
	Vk = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(di) {
		goto i6
	}
	v9 = d + 116
i7:
	if 7 < uint32(di) {
		goto i8
	}
	wa = v5
i9:
	wn = v9
	wo = v7
	oH = wa
	goto hS
i6:
	v9 = Vk
	goto i7
i8:
	wa = ve
	goto i9
F:
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ji
	*(*int32)(unsafe.Add(a, uint32(bH))) = jf
	goto br
dm:
	wm = fr << 2
	if wm == 0 {
		ji = jh
		goto F
	}
	base.MemoryCopy(m, jh, wd, wm)
	ji = jh
	goto F
hR:
	wk = fr << 2
	if wk != 0 {
		goto ja
	}
jb:
	*(*int32)(unsafe.Add(a, uint32(bH))) = fr
	wl = oG << 2
	if base.B2i32(1073741823 < uint32(ar))|base.B2i32(2147483645 <= uint32(wl)) == 0 {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = wl
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fp+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
di:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	je = Vm
	goto hI
hJ:
	fq = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(je)) % 32))
	goto hK
hL:
	wc = wb
	goto hM
hO:
	oG = we
	goto hP
hQ:
	if ar == jf {
		goto br
	}
	if 1073741822 < uint32(fq) {
		goto bt
	}
	dj = jf << 2
	if 2147483644 < uint32(dj) {
		goto bt
	}
	if uint32(ar) < 8 {
		goto jd
	}
	if 1073741823 < uint32(ar) {
		goto bt
	}
	if uint32(oG<<2) < 2147483645 {
		goto je
	}
bt:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn193(m, 4, dj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jf:
	m.StepsLeft = b - 1
	wj = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if wj != 0 {
		jh = wj
		goto dm
	}
	goto G
je:
	if dj == 0 {
		goto jg
	}
	m.StepsLeft = b - 1
	wi = Fn1064(m, jg, dj)
	a = m.M
	b = m.StepsLeft
	if wi == 0 {
		goto G
	}
	ji = wi
	goto F
jd:
	if dj == 0 {
		goto jf
	}
	m.StepsLeft = b - 1
	wf = Fn1061(m, dj)
	a = m.M
	b = m.StepsLeft
	if wf == 0 {
		goto G
	}
	jh = wf
	goto dm
jg:
	wg = 0
	m.StepsLeft = b - 1
	wh = Fn10868(m, 4, wg)
	a = m.M
	b = m.StepsLeft
	if wh == wg {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	ji = wh
	goto F
ja:
	base.MemoryCopy(m, wd, jg, wk)
	goto jb
jc:
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	goto br
dn:
	bI = wF + B&15
	goto n
jh:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+44)))
	if Vr != 0 {
		goto ji
	}
	wt = 1020
jj:
	wu = wt + int32(uint32(B)>>14)
	ft = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if uint32(ft) <= uint32(wu) {
		bI = fs - 1
		goto n
	}
	wv = 1
	ww = fs - wv
	fu = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	Vs = int32(*(*uint16)(unsafe.Add(a, uint32(fu+wu<<(uint(wv)%32)))))
	wx = Vs + int32(uint32(B)>>9)&31
	if uint32(ft) <= uint32(wx) {
		bI = ww
		goto n
	}
	oI = int32(uint32(B) >> 4)
	wy = oI & 31
	wz = int32(*(*int16)(unsafe.Add(a, uint32(fu+wx<<1))))
	wA = wz & 65535
	if 0 <= wz {
		goto jk
	}
	wC = fs - 1
	oJ = wA&32767 + (oI&24 | int32(uint32(wy)>>3))
	if uint32(ft) <= uint32(oJ) {
		bI = wC
		goto n
	}
	wD = oI & 7
	wE = wD + oJ + 1
	if uint32(ft) <= uint32(wE) {
		bI = wC
		goto n
	}
	oK = 1
	Vu = int32(*(*uint16)(unsafe.Add(a, uint32(fu+wE<<(uint(oK)%32)))))
	Vv = int32(*(*uint16)(unsafe.Add(a, uint32(fu+oJ<<(uint(oK)%32)))))
	wF = Vu | Vv<<(uint(wD<<(uint(oK)%32)+2)%32)&196608
	goto dn
ji:
	if uint32(ws) < 4097 {
		goto jh
	}
	wt = 64
	goto jj
jk:
	wB = wA + wy
	if uint32(ft) <= uint32(wB) {
		bI = ww
		goto n
	}
	Vt = int32(*(*uint16)(unsafe.Add(a, uint32(fu+wB<<1))))
	wF = Vt
	goto dn
hq:
	wG = Vq + bI<<2
	goto hr
gX:
	fv = 65533
	goto gY
gZ:
	oN = oM
	wK = oL + 2
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Vy = *(*int32)(unsafe.Add(a, uint32(wL)+16))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(oN))))
	Vz = *(*int32)(unsafe.Add(a, uint32(wL)+4))
	VA = int32(*(*uint16)(unsafe.Add(a, uint32(Vz+int32(uint32(jk)>>5)&2046))))
	wM = *(*int32)(unsafe.Add(a, uint32(Vy+(jk&63+VA)<<2)))
	if wM&1073741312 == 55296 {
		goto jm
	}
	wN = 0
jn:
	if uint32(jk^-1058816) < 4293855232 {
		goto jo
	}
	wO = jk
jp:
	wP = d + 112
	dk = *(*int32)(unsafe.Add(a, uint32(d)+112))
	VB = base.B2i32(7 < uint32(dk))
	if 7 < uint32(dk) {
		goto jq
	}
	wQ = 0
jr:
	wR = *(*int32)(unsafe.Add(a, uint32(wP+wQ)))
	if 7 < uint32(dk) {
		goto js
	}
	wS = 7
jt:
	if wR != wS {
		goto ju
	}
	bJ = d + 112
	VD = m.G0
	fw = VD - 16
	m.G0 = fw
	VE = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 7 < uint32(as) {
		goto jv
	}
	jl = as
jw:
	if jl == -1 {
		goto do
	}
	if jl != 0 {
		goto jx
	}
	fx = 0
jy:
	if fx == -1 {
		goto do
	}
	jm = fx + 1
	wV = 8
	if uint32(wV) <= uint32(as) {
		goto jz
	}
	wW = 0
jA:
	fy = *(*int32)(unsafe.Add(a, uint32(bJ+wW)))
	if uint32(jm) < uint32(fy) {
		goto jB
	}
	wX = d + 116
	jn = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	wY = 7
	if uint32(as) <= uint32(wY) {
		goto jC
	}
	oO = as
jD:
	if 7 <= uint32(fx) {
		goto jE
	}
	if 8 <= uint32(as) {
		goto jF
	}
bu:
	m.G0 = fw + 16
	VF = *(*int32)(unsafe.Add(a, uint32(d)+120))
	VG = *(*int32)(unsafe.Add(a, uint32(d)+116))
	w7 = VG
	w8 = VF
	oP = jj
jG:
	oQ = 2
	*(*int32)(unsafe.Add(a, uint32(w7+w8<<(uint(oQ)%32)))) = wN | wO
	VH = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = VH + 1
	w9 = wK - oQ
	if w9 != 0 {
		oN = oN + oQ
		wK = w9
		goto jl
	}
	aa = fv
	goto b
jm:
	wN = wM << 24
	goto jn
jo:
	wO = 65533
	goto jp
jq:
	wQ = 8
	goto jr
js:
	wS = dk
	goto jt
ju:
	VC = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dk) {
		goto jH
	}
	wT = wJ
jI:
	if 7 < uint32(dk) {
		goto jJ
	}
	wU = wP
jK:
	w7 = wT
	w8 = wR
	oP = wU
	goto jG
jH:
	wT = VC
	goto jI
jJ:
	wU = jj
	goto jK
H:
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = jp
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jm
	goto bu
dp:
	w6 = fy << 2
	if w6 == 0 {
		jp = jo
		goto H
	}
	base.MemoryCopy(m, jo, wX, w6)
	jp = jo
	goto H
jF:
	w4 = fy << 2
	if w4 != 0 {
		goto jL
	}
jM:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fy
	w5 = oO << 2
	if base.B2i32(1073741823 < uint32(as))|base.B2i32(2147483645 <= uint32(w5)) == 0 {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = w5
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fw+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jB:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
do:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	jl = VE
	goto jw
jx:
	fx = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jl)) % 32))
	goto jy
jz:
	wW = wV
	goto jA
jC:
	oO = wY
	goto jD
jE:
	if as == jm {
		goto bu
	}
	if 1073741822 < uint32(fx) {
		goto bv
	}
	dl = jm << 2
	if 2147483644 < uint32(dl) {
		goto bv
	}
	if uint32(as) < 8 {
		goto jO
	}
	if 1073741823 < uint32(as) {
		goto bv
	}
	if uint32(oO<<2) < 2147483645 {
		goto jP
	}
bv:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn193(m, 4, dl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jQ:
	m.StepsLeft = b - 1
	w3 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if w3 != 0 {
		jo = w3
		goto dp
	}
	goto I
jP:
	if dl == 0 {
		goto jR
	}
	m.StepsLeft = b - 1
	w2 = Fn1064(m, jn, dl)
	a = m.M
	b = m.StepsLeft
	if w2 == 0 {
		goto I
	}
	jp = w2
	goto H
jO:
	if dl == 0 {
		goto jQ
	}
	m.StepsLeft = b - 1
	wZ = Fn1061(m, dl)
	a = m.M
	b = m.StepsLeft
	if wZ == 0 {
		goto I
	}
	jo = wZ
	goto dp
jR:
	w0 = 0
	m.StepsLeft = b - 1
	w1 = Fn10868(m, 4, w0)
	a = m.M
	b = m.StepsLeft
	if w1 == w0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, jn)
	a = m.M
	b = m.StepsLeft
	jp = w1
	goto H
jL:
	base.MemoryCopy(m, wX, jn, w4)
	goto jM
jN:
	m.StepsLeft = b - 1
	Fn1062(m, jn)
	a = m.M
	b = m.StepsLeft
	goto bu
g1:
	js = 65533
	goto g2
g3:
	xc = base.B2i32(oS&1073741312 == 55296)
	goto g4
g5:
	VL = m.G0
	fz = VL - 16
	m.G0 = fz
	VM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	VN = base.B2i32(10 < uint32(fA))
	if 10 < uint32(fA) {
		goto jS
	}
	oT = fA
jT:
	if oT == 0 {
		goto s
	}
	dm = l0 + 116
	VO = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 10 < uint32(fA) {
		goto jU
	}
	oU = dm
jV:
	xd = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if xd&1073741312 != 55296 {
		goto s
	}
	if oT == 1 {
		goto jW
	}
	m.StepsLeft = b - 1
	Fn410(m, l0)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = fz + 16
	if jq == xa {
		fG = js
		fH = fv
		goto B
	}
	oZ = xa
	xt = oR
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	V4 = *(*int32)(unsafe.Add(a, uint32(xu)+16))
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(oZ))))
	V5 = *(*int32)(unsafe.Add(a, uint32(xu)+4))
	V6 = int32(*(*uint16)(unsafe.Add(a, uint32(V5+int32(uint32(ju)>>5)&2046))))
	o0 = *(*int32)(unsafe.Add(a, uint32(V4+(ju&63+V6)<<2)))
	if o0&1073741312 == 55296 {
		goto jY
	}
	xv = 0
jZ:
	if uint32(ju^-1058816) < 4293855232 {
		goto j0
	}
	xw = ju
j1:
	m.StepsLeft = b - 1
	Fn407(m, l0, xv|xw, o0)
	a = m.M
	b = m.StepsLeft
	xx = 2
	xy = xt + xx
	if xy != 0 {
		oZ = oZ - xx
		xt = xy
		goto jX
	}
	fG = js
	fH = fv
	goto B
jS:
	oT = VM
	goto jT
jU:
	oU = VO
	goto jV
jW:
	VP = *(*int32)(unsafe.Add(a, uint32(oU)))
	VQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(VQ)
	if 10 < uint32(fA) {
		goto j2
	}
	xe = 196
j3:
	*(*int32)(unsafe.Add(a, uint32(l0+xe))) = 0
	m.StepsLeft = b - 1
	Fn419(m, l0, VP, xd)
	a = m.M
	b = m.StepsLeft
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	VR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if xf == VR {
		goto s
	}
	oV = l0 + 120
	xg = l0 + 196
	oW = xf
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = oW + 2
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(oW))))
	if uint32((fB - -8192)&65535) <= 63487 {
		goto j5
	}
	m.StepsLeft = b - 1
	Fn265(m, fz+8, l0+88, fB)
	a = m.M
	b = m.StepsLeft
	VW = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	VX = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	jt = VW
	dn = VX
j6:
	if jt == 1114112 {
		goto s
	}
	if dn&1073741568 == 55552 {
		goto j7
	}
	xi = dn & 1073741312
	if xi == 55296 {
		goto j8
	}
	xj = 0
j9:
	xk = xj | jt
	if xi != 55296 {
		goto ka
	}
	xl = xk
kb:
	m.StepsLeft = b - 1
	Fn419(m, l0, xl, dn)
	a = m.M
	b = m.StepsLeft
	xm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	VY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if xm != VY {
		oW = xm
		goto j4
	}
	goto s
j2:
	xe = 120
	goto j3
ka:
	fC = *(*int32)(unsafe.Add(a, uint32(xg)))
	VZ = base.B2i32(10 < uint32(fC))
	if 10 < uint32(fC) {
		goto kc
	}
	oX = xg
kd:
	xn = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 10 < uint32(fC) {
		goto ke
	}
	xo = 10
kf:
	if xn != xo {
		goto kg
	}
	m.StepsLeft = b - 1
	Fn258(m, dm)
	a = m.M
	b = m.StepsLeft
	V1 = *(*int32)(unsafe.Add(a, uint32(oV)))
	V2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	oY = oV
	xq = V1
	xr = V2
kh:
	xs = xr + xq<<3
	*(*int32)(unsafe.Add(a, uint32(xs)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(xs))) = xk
	V3 = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = V3 + 1
	goto s
j5:
	xh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	VS = *(*int32)(unsafe.Add(a, uint32(xh)+16))
	VT = *(*int32)(unsafe.Add(a, uint32(xh)+4))
	VU = int32(*(*uint16)(unsafe.Add(a, uint32(VT+int32(uint32(fB)>>5)&2046))))
	VV = *(*int32)(unsafe.Add(a, uint32(VS+(VU+fB&63)<<2)))
	jt = fB
	dn = VV
	goto j6
j7:
	xl = jt | -16777216
	goto kb
j8:
	xj = dn << 24
	goto j9
kc:
	oX = oV
	goto kd
ke:
	xo = fC
	goto kf
kg:
	V0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 10 < uint32(fC) {
		goto ki
	}
	xp = dm
kj:
	oY = oX
	xq = xn
	xr = xp
	goto kh
ki:
	xp = V0
	goto kj
jY:
	xv = o0 << 24
	goto jZ
j0:
	xw = 65533
	goto j1
g6:
	xA = 8
	goto g7
g8:
	xC = do
	goto g9
ha:
	V8 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(do) {
		goto kk
	}
	xD = wJ
kl:
	if 7 < uint32(do) {
		goto km
	}
	xE = xz
kn:
	xR = xB
	xS = xD
	o2 = xE
	goto hm
kk:
	xD = V8
	goto kl
km:
	xE = jj
	goto kn
J:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(bK))) = jw
	goto bp
dq:
	xQ = fF << 2
	if xQ == 0 {
		jz = jy
		goto J
	}
	base.MemoryCopy(m, jy, xH, xQ)
	jz = jy
	goto J
hl:
	xO = fF << 2
	if xO != 0 {
		goto ko
	}
kp:
	*(*int32)(unsafe.Add(a, uint32(bK))) = fF
	xP = o1 << 2
	if base.B2i32(1073741823 < uint32(at))|base.B2i32(2147483645 <= uint32(xP)) == 0 {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = xP
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fD+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hh:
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
hb:
	jv = Wa
	goto hc
hd:
	fE = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jv)) % 32))
	goto he
hf:
	xG = xF
	goto hg
hi:
	o1 = xI
	goto hj
hk:
	if at == jw {
		goto bp
	}
	if 1073741822 < uint32(fE) {
		goto bw
	}
	dp = jw << 2
	if 2147483644 < uint32(dp) {
		goto bw
	}
	if uint32(at) < 8 {
		goto kr
	}
	if 1073741823 < uint32(at) {
		goto bw
	}
	if uint32(o1<<2) < 2147483645 {
		goto ks
	}
bw:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn193(m, 4, dp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	m.StepsLeft = b - 1
	xN = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if xN != 0 {
		jy = xN
		goto dq
	}
	goto K
ks:
	if dp == 0 {
		goto ku
	}
	m.StepsLeft = b - 1
	xM = Fn1064(m, jx, dp)
	a = m.M
	b = m.StepsLeft
	if xM == 0 {
		goto K
	}
	jz = xM
	goto J
kr:
	if dp == 0 {
		goto kt
	}
	m.StepsLeft = b - 1
	xJ = Fn1061(m, dp)
	a = m.M
	b = m.StepsLeft
	if xJ == 0 {
		goto K
	}
	jy = xJ
	goto dq
ku:
	xK = 0
	m.StepsLeft = b - 1
	xL = Fn10868(m, 4, xK)
	a = m.M
	b = m.StepsLeft
	if xL == xK {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, jx)
	a = m.M
	b = m.StepsLeft
	jz = xL
	goto J
ko:
	base.MemoryCopy(m, xH, jx, xO)
	goto kp
kq:
	m.StepsLeft = b - 1
	Fn1062(m, jx)
	a = m.M
	b = m.StepsLeft
	goto bp
gy:
	Wg = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	Wh = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Wi = int32(*(*uint16)(unsafe.Add(a, uint32(Wh+int32(uint32(au)>>5)&524286))))
	Wj = *(*int32)(unsafe.Add(a, uint32(Wg+(Wi+au&63)<<2)))
	o6 = Wj
	goto gC
dr:
	bL = x9 + au&15
	goto m
kv:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	Wl = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+44)))
	if Wl != 0 {
		goto kw
	}
	xX = 1020
kx:
	xY = xX + int32(uint32(au)>>14)
	fJ = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uint32(fJ) <= uint32(xY) {
		bL = fI - 1
		goto m
	}
	xZ = 1
	x0 = fI - xZ
	fK = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Wm = int32(*(*uint16)(unsafe.Add(a, uint32(fK+xY<<(uint(xZ)%32)))))
	x1 = Wm + int32(uint32(au)>>9)&31
	if uint32(fJ) <= uint32(x1) {
		bL = x0
		goto m
	}
	o3 = int32(uint32(au) >> 4)
	x2 = o3 & 31
	x3 = int32(*(*int16)(unsafe.Add(a, uint32(fK+x1<<1))))
	x4 = x3 & 65535
	if 0 <= x3 {
		goto ky
	}
	x6 = fI - 1
	o4 = x4&32767 + (o3&24 | int32(uint32(x2)>>3))
	if uint32(fJ) <= uint32(o4) {
		bL = x6
		goto m
	}
	x7 = o3 & 7
	x8 = x7 + o4 + 1
	if uint32(fJ) <= uint32(x8) {
		bL = x6
		goto m
	}
	o5 = 1
	Wo = int32(*(*uint16)(unsafe.Add(a, uint32(fK+x8<<(uint(o5)%32)))))
	Wp = int32(*(*uint16)(unsafe.Add(a, uint32(fK+o4<<(uint(o5)%32)))))
	x9 = Wo | Wp<<(uint(x7<<(uint(o5)%32)+2)%32)&196608
	goto dr
kw:
	if uint32(xW) < 4097 {
		goto kv
	}
	xX = 64
	goto kx
ky:
	x5 = x4 + x2
	if uint32(fJ) <= uint32(x5) {
		bL = x0
		goto m
	}
	Wn = int32(*(*uint16)(unsafe.Add(a, uint32(fK+x5<<1))))
	x9 = Wn
	goto dr
gA:
	ya = Wk + bL<<2
	goto gB
gD:
	yb = o6 << 24
	goto gE
gF:
	yd = 8
	goto gG
gH:
	yf = dq
	goto gI
gJ:
	Ws = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dq) {
		goto kz
	}
	yg = d + 116
kA:
	if 7 < uint32(dq) {
		goto kB
	}
	yh = yc
kC:
	yu = yg
	yv = ye
	o8 = yh
	goto gV
kz:
	yg = Ws
	goto kA
kB:
	yh = xU
	goto kC
L:
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = jG
	*(*int32)(unsafe.Add(a, uint32(bM))) = jD
	goto bo
ds:
	yt = fN << 2
	if yt == 0 {
		jG = jF
		goto L
	}
	base.MemoryCopy(m, jF, yk, yt)
	jG = jF
	goto L
gU:
	yr = fN << 2
	if yr != 0 {
		goto kD
	}
kE:
	*(*int32)(unsafe.Add(a, uint32(bM))) = fN
	ys = o7 << 2
	if base.B2i32(1073741823 < uint32(av))|base.B2i32(2147483645 <= uint32(ys)) == 0 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = ys
	*(*int32)(unsafe.Add(a, uint32(fL)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fL+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	jC = Wu
	goto gL
gM:
	fM = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jC)) % 32))
	goto gN
gO:
	yj = yi
	goto gP
gR:
	o7 = yl
	goto gS
gT:
	if av == jD {
		goto bo
	}
	if 1073741822 < uint32(fM) {
		goto bx
	}
	dr = jD << 2
	if 2147483644 < uint32(dr) {
		goto bx
	}
	if uint32(av) < 8 {
		goto kG
	}
	if 1073741823 < uint32(av) {
		goto bx
	}
	if uint32(o7<<2) < 2147483645 {
		goto kH
	}
bx:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn193(m, 4, dr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kI:
	m.StepsLeft = b - 1
	yq = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if yq != 0 {
		jF = yq
		goto ds
	}
	goto M
kH:
	if dr == 0 {
		goto kJ
	}
	m.StepsLeft = b - 1
	yp = Fn1064(m, jE, dr)
	a = m.M
	b = m.StepsLeft
	if yp == 0 {
		goto M
	}
	jG = yp
	goto L
kG:
	if dr == 0 {
		goto kI
	}
	m.StepsLeft = b - 1
	ym = Fn1061(m, dr)
	a = m.M
	b = m.StepsLeft
	if ym == 0 {
		goto M
	}
	jF = ym
	goto ds
kJ:
	yn = 0
	m.StepsLeft = b - 1
	yo = Fn10868(m, 4, yn)
	a = m.M
	b = m.StepsLeft
	if yo == yn {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, jE)
	a = m.M
	b = m.StepsLeft
	jG = yo
	goto L
kD:
	base.MemoryCopy(m, yk, jE, yr)
	goto kE
kF:
	m.StepsLeft = b - 1
	Fn1062(m, jE)
	a = m.M
	b = m.StepsLeft
	goto bo
dt:
	bN = yL + cH&15
	goto l
kK:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	WD = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+44)))
	if WD != 0 {
		goto kL
	}
	yz = 1020
kM:
	yA = yz + int32(uint32(cH)>>14)
	fP = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(fP) <= uint32(yA) {
		bN = fO - 1
		goto l
	}
	yB = 1
	yC = fO - yB
	fQ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	WE = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+yA<<(uint(yB)%32)))))
	yD = WE + int32(uint32(cH)>>9)&31
	if uint32(fP) <= uint32(yD) {
		bN = yC
		goto l
	}
	o9 = int32(uint32(cH) >> 4)
	yE = o9 & 31
	yF = int32(*(*int16)(unsafe.Add(a, uint32(fQ+yD<<1))))
	yG = yF & 65535
	if 0 <= yF {
		goto kN
	}
	yI = fO - 1
	pa = yG&32767 + (o9&24 | int32(uint32(yE)>>3))
	if uint32(fP) <= uint32(pa) {
		bN = yI
		goto l
	}
	yJ = o9 & 7
	yK = yJ + pa + 1
	if uint32(fP) <= uint32(yK) {
		bN = yI
		goto l
	}
	pb = 1
	WG = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+yK<<(uint(pb)%32)))))
	WH = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+pa<<(uint(pb)%32)))))
	yL = WG | WH<<(uint(yJ<<(uint(pb)%32)+2)%32)&196608
	goto dt
kL:
	if uint32(yy) < 4097 {
		goto kK
	}
	yz = 64
	goto kM
kN:
	yH = yG + yE
	if uint32(fP) <= uint32(yH) {
		bN = yC
		goto l
	}
	WF = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+yH<<1))))
	yL = WF
	goto dt
gu:
	yM = WC + bN<<2
	goto gv
gr:
	WJ = *(*int32)(unsafe.Add(a, uint32(jH)+52))
	WK = *(*int32)(unsafe.Add(a, uint32(jH)+40))
	WL = int32(*(*uint16)(unsafe.Add(a, uint32(WK+int32(uint32(cJ)>>5)&134217726))))
	WM = *(*int32)(unsafe.Add(a, uint32(WJ+(WL+cJ&63)<<2)))
	yN = WM
	goto gs
f7:
	WO = *(*int32)(unsafe.Add(a, uint32(D)+52))
	yO = ap & 63
	yP = int32(uint32(ab)>>6) << 1
	WP = *(*int32)(unsafe.Add(a, uint32(D)+40))
	WQ = int32(*(*uint16)(unsafe.Add(a, uint32(yP+WP))))
	yQ = *(*int32)(unsafe.Add(a, uint32(WO+(yO+WQ)<<2)))
	if yQ != 192 {
		ad = yQ
		ds = D
		goto bn
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	WR = *(*int32)(unsafe.Add(a, uint32(pd)+52))
	WS = *(*int32)(unsafe.Add(a, uint32(pd)+40))
	WT = int32(*(*uint16)(unsafe.Add(a, uint32(WS+yP))))
	WU = *(*int32)(unsafe.Add(a, uint32(WR+(yO+WT)<<2)))
	ad = WU
	ds = pd
	goto bn
du:
	bO = y4 + ab&15
	goto j
kO:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	WW = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+44)))
	if WW != 0 {
		goto kP
	}
	yS = 1020
kQ:
	yT = yS + int32(uint32(ab)>>14)
	fS = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if uint32(fS) <= uint32(yT) {
		bO = fR - 1
		goto j
	}
	yU = 1
	yV = fR - yU
	fT = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	WX = int32(*(*uint16)(unsafe.Add(a, uint32(fT+yT<<(uint(yU)%32)))))
	yW = WX + int32(uint32(ab)>>9)&31
	if uint32(fS) <= uint32(yW) {
		bO = yV
		goto j
	}
	pe = int32(uint32(ab) >> 4)
	yX = pe & 31
	yY = int32(*(*int16)(unsafe.Add(a, uint32(fT+yW<<1))))
	yZ = yY & 65535
	if 0 <= yY {
		goto kR
	}
	y1 = fR - 1
	pf = yZ&32767 + (pe&24 | int32(uint32(yX)>>3))
	if uint32(fS) <= uint32(pf) {
		bO = y1
		goto j
	}
	y2 = pe & 7
	y3 = y2 + pf + 1
	if uint32(fS) <= uint32(y3) {
		bO = y1
		goto j
	}
	pg = 1
	WZ = int32(*(*uint16)(unsafe.Add(a, uint32(fT+y3<<(uint(pg)%32)))))
	W0 = int32(*(*uint16)(unsafe.Add(a, uint32(fT+pf<<(uint(pg)%32)))))
	y4 = WZ | W0<<(uint(y2<<(uint(pg)%32)+2)%32)&196608
	goto du
kP:
	if uint32(yR) < 4097 {
		goto kO
	}
	yS = 64
	goto kQ
kR:
	y0 = yZ + yX
	if uint32(fS) <= uint32(y0) {
		bO = yV
		goto j
	}
	WY = int32(*(*uint16)(unsafe.Add(a, uint32(fT+y0<<1))))
	y4 = WY
	goto du
f9:
	y5 = WV + bO<<2
	goto ga
dv:
	bP = zl + ab&15
	goto k
kS:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	W2 = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+44)))
	if W2 != 0 {
		goto kT
	}
	y9 = 1020
kU:
	za = y9 + int32(uint32(ab)>>14)
	fV = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if uint32(fV) <= uint32(za) {
		bP = fU - 1
		goto k
	}
	zb = 1
	zc = fU - zb
	fW = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	W3 = int32(*(*uint16)(unsafe.Add(a, uint32(fW+za<<(uint(zb)%32)))))
	zd = W3 + int32(uint32(ab)>>9)&31
	if uint32(fV) <= uint32(zd) {
		bP = zc
		goto k
	}
	ph = int32(uint32(ab) >> 4)
	ze = ph & 31
	zf = int32(*(*int16)(unsafe.Add(a, uint32(fW+zd<<1))))
	zg = zf & 65535
	if 0 <= zf {
		goto kV
	}
	zi = fU - 1
	pi = zg&32767 + (ph&24 | int32(uint32(ze)>>3))
	if uint32(fV) <= uint32(pi) {
		bP = zi
		goto k
	}
	zj = ph & 7
	zk = zj + pi + 1
	if uint32(fV) <= uint32(zk) {
		bP = zi
		goto k
	}
	pj = 1
	W5 = int32(*(*uint16)(unsafe.Add(a, uint32(fW+zk<<(uint(pj)%32)))))
	W6 = int32(*(*uint16)(unsafe.Add(a, uint32(fW+pi<<(uint(pj)%32)))))
	zl = W5 | W6<<(uint(zj<<(uint(pj)%32)+2)%32)&196608
	goto dv
kT:
	if uint32(y8) < 4097 {
		goto kS
	}
	y9 = 64
	goto kU
kV:
	zh = zg + ze
	if uint32(fV) <= uint32(zh) {
		bP = zc
		goto k
	}
	W4 = int32(*(*uint16)(unsafe.Add(a, uint32(fW+zh<<1))))
	zl = W4
	goto dv
gc:
	zm = W1 + bP<<2
	goto gd
h:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dt | -16777216
	bT = ad
	bU = ab
	bV = ds
	goto f
ge:
	zn = W8
	goto gf
gg:
	Xa = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(jI) {
		goto kW
	}
	zo = l0 + 116
kX:
	Xb = *(*int32)(unsafe.Add(a, uint32(zo)+4))
	if Xb&1073741312 == 55296 {
		goto h
	}
	goto gh
kW:
	zo = Xa
	goto kX
kY:
	if ad&527 != 521 {
		goto h
	}
	zz = 1
	zA = -195323
	zB = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	pl = int32(uint32(ad) >> 13)
	if uint32(zB) < uint32(pl) {
		cM = zA
		pn = zz
		po = 0
		goto dw
	}
	zC = zB - pl
	if uint32(zC) < 2 {
		cM = zA
		pn = zz
		po = 0
		goto dw
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(ds)+24))
	pm = Xj + pl<<1
	Xk = int32(*(*uint16)(unsafe.Add(a, uint32(pm))))
	Xl = int32(*(*uint16)(unsafe.Add(a, uint32(pm)+2)))
	cM = Xk<<16 | Xl
	pn = pm + 4
	po = zC - 2
dw:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = po
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = pn
	zD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = zD
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = 1
	zE = d + 88
	zF = d + 144
	Xm = m.G0
	cN = Xm - 16
	m.G0 = cN
	if 65536 <= uint32(dt) {
		goto kZ
	}
	zG = dt
k0:
	m.StepsLeft = b - 1
	Fn412(m, cN, zF, zG)
	a = m.M
	b = m.StepsLeft
	Xo = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	Xp = *(*int32)(unsafe.Add(a, uint32(cN)))
	zH = Xp
	zI = Xo
k1:
	*(*int32)(unsafe.Add(a, uint32(zE)+4)) = zI
	*(*int32)(unsafe.Add(a, uint32(zE))) = zH
	m.G0 = cN + 16
	aw = *(*int32)(unsafe.Add(a, uint32(d)+92))
	Xq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch Xq - 2 {
	case 0:
		goto k2
	case 1:
		goto k3
	default:
	}
	zJ = cM & 255
	if uint32(zJ) < 192 {
		goto k4
	}
	switch zJ - 193 {
	case 0, 10:
		goto k5
	default:
		goto h
	}
k6:
	Tu = (base.I64_extend_i32_u(ad)-base.I64_extend_i32_u(ad&255))<<32 | 83887360
	goto gj
gi:
	switch zq - 193 {
	case 0, 10:
		goto k6
	default:
		goto kY
	}
gk:
	zs = 4
	goto gl
gm:
	zu = du
	goto gn
gp:
	if 6 < uint32(du) {
		goto k7
	}
	zv = l0 + 80
k8:
	Xf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 6 < uint32(du) {
		goto k9
	}
	zw = h
la:
	pk = zv
	zx = zt
	zy = zw
	goto gq
k7:
	zv = zr
	goto k8
k9:
	zw = Xf
	goto la
kZ:
	m.StepsLeft = b - 1
	Fn412(m, cN+8, zF, int32(uint32(dt)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	Xn = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	switch Xn - 1 {
	case 0, 2:
	default:
		zH = 0
		zI = zD
		goto k1
	}
	zG = dt&1023 | -9216
	goto k0
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65535
	L = d
	U = i1
	goto a
k3:
	if ad&2048 != 0 {
		goto h
	}
	zT = aw & 255
	if 192 <= uint32(zT) {
		goto lb
	}
	Ty = base.I64_extend_i32_u(aw)
	i1 = base.I64_extend_i32_u(aw<<8&65280) | (Ty<<32|Ty<<16)&-281470698520576
	goto C
dx:
	zL = l0 + 36
	dv = *(*int32)(unsafe.Add(a, uint32(h)+48))
	Xr = base.B2i32(6 < uint32(dv))
	if 6 < uint32(dv) {
		goto lc
	}
	zM = 48
ld:
	zN = *(*int32)(unsafe.Add(a, uint32(h+zM)))
	if 6 < uint32(dv) {
		goto le
	}
	zO = 6
lf:
	if zN != zO {
		goto lg
	}
	m.StepsLeft = b - 1
	Fn398(m, h)
	a = m.M
	b = m.StepsLeft
	Xt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Xu = *(*int32)(unsafe.Add(a, uint32(h)))
	pp = zL
	zR = Xt
	zS = Xu
lh:
	*(*int64)(unsafe.Add(a, uint32(zS+zR<<3))) = Ts<<16 | 1280
	Xv = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = Xv + 1
	i1 = Tx
	goto C
k4:
	Tw = base.I64_extend_i32_u(cM)
	Tx = base.I64_extend_i32_u(cM<<8&65280) | (Tw<<32|Tw<<16)&-281470698520576
	goto dx
k2:
	zK = aw & 255
	if 192 <= uint32(zK) {
		goto li
	}
	Tv = base.I64_extend_i32_u(aw)
	i1 = base.I64_extend_i32_u(aw<<8&65280) | (Tv<<32|Tv<<16)&-281470698520576
	goto C
k5:
	Tx = (base.I64_extend_i32_u(cM)-base.I64_extend_i32_u(cM&255))<<32 | 83887360
	goto dx
lj:
	i1 = (base.I64_extend_i32_u(aw)-base.I64_extend_i32_u(aw&255))<<32 | 83887360
	goto C
li:
	switch zK - 193 {
	case 0, 10:
		goto lj
	default:
		goto h
	}
lc:
	zM = 4
	goto ld
le:
	zO = dv
	goto lf
lg:
	if 6 < uint32(dv) {
		goto lk
	}
	zP = l0 + 80
ll:
	Xs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 6 < uint32(dv) {
		goto lm
	}
	zQ = h
ln:
	pp = zP
	zR = zN
	zS = zQ
	goto lh
lk:
	zP = zL
	goto ll
lm:
	zQ = Xs
	goto ln
lo:
	i1 = (base.I64_extend_i32_u(aw)-base.I64_extend_i32_u(aw&255))<<32 | 83887360
	goto C
lb:
	switch zT - 193 {
	case 0, 10:
		goto lo
	default:
		goto h
	}
f3:
	TF = base.I64_extend_i32_u(cQ)
	L = d
	U = base.I64_extend_i32_u(cQ<<8&65280) | (TF<<32|TF<<16)&-281470698520576
	goto a
dc:
	X6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cR = *(*int32)(unsafe.Add(a, uint32(X6+py<<2)+388))
	AB = cR & 255
	if 192 <= uint32(AB) {
		goto lp
	}
	TC = base.I64_extend_i32_u(cR)
	n8 = base.I64_extend_i32_u(cR<<8&65280) | (TC<<32|TC<<16)&-281470698520576
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(ok)))
	X7 = base.B2i32(6 < uint32(f1))
	if 6 < uint32(f1) {
		goto lq
	}
	pA = ok
lr:
	AC = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 6 < uint32(f1) {
		goto ls
	}
	AD = 6
lt:
	if AC != AD {
		goto lu
	}
	X9 = m.G0
	f2 = X9 - 16
	m.G0 = f2
	pB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if 6 < uint32(ax) {
		goto lv
	}
	dy = ax
lw:
	if dy == -1 {
		goto dy
	}
	if dy != 0 {
		goto lx
	}
	f3 = 0
ly:
	if f3 == -1 {
		goto dy
	}
	jO = f3 + 1
	if uint32(jO) < uint32(dy) {
		goto lz
	}
	jP = *(*int32)(unsafe.Add(a, uint32(h)))
	AF = 6
	if uint32(ax) <= uint32(AF) {
		goto lA
	}
	pC = ax
lB:
	if 6 <= uint32(f3) {
		goto lC
	}
	if 7 <= uint32(ax) {
		goto lD
	}
bz:
	m.G0 = f2 + 16
	Ya = *(*int32)(unsafe.Add(a, uint32(i5)))
	Yb = *(*int32)(unsafe.Add(a, uint32(h)))
	pD = i5
	AO = Ya
	AP = Yb
lE:
	*(*int64)(unsafe.Add(a, uint32(AP+AO<<3))) = n8
	Yc = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = Yc + 1
	if jL != 0 {
		goto lF
	}
lG:
	Yj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(Yj+px<<2)))
	AZ = cT & 255
	if 192 <= uint32(AZ) {
		goto lH
	}
	TE = base.I64_extend_i32_u(cT)
	L = d
	U = base.I64_extend_i32_u(cT<<8&65280) | (TE<<32|TE<<16)&-281470698520576
	goto a
fV:
	XV = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(XV+py<<2)+388))
	Ai = cP & 255
	if 192 <= uint32(Ai) {
		goto lI
	}
	TB = base.I64_extend_i32_u(cP)
	n7 = base.I64_extend_i32_u(cP<<8&65280) | (TB<<32|TB<<16)&-281470698520576
bA:
	Aj = l0 + 36
	dw = *(*int32)(unsafe.Add(a, uint32(h)+48))
	XW = base.B2i32(6 < uint32(dw))
	if 6 < uint32(dw) {
		goto lJ
	}
	Ak = 48
lK:
	Al = *(*int32)(unsafe.Add(a, uint32(h+Ak)))
	if 6 < uint32(dw) {
		goto lL
	}
	Am = 6
lM:
	if Al != Am {
		goto lN
	}
	m.StepsLeft = b - 1
	Fn398(m, h)
	a = m.M
	b = m.StepsLeft
	XY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	XZ = *(*int32)(unsafe.Add(a, uint32(h)))
	pz = Aj
	Ap = XY
	Aq = XZ
lO:
	*(*int64)(unsafe.Add(a, uint32(Aq+Ap<<3))) = n7
	X0 = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = X0 + 1
	Ar = jL + 4519
	goto fW
dz:
	XU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = XU
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	L = d
	U = TA
	goto a
lP:
	TA = (base.I64_extend_i32_u(bR)-base.I64_extend_i32_u(bR&255))<<32 | 83887360
	goto dz
lQ:
	Tz = base.I64_extend_i32_u(bR)
	TA = base.I64_extend_i32_u(bR<<8&65280) | (Tz<<32|Tz<<16)&-281470698520576
	goto dz
fQ:
	if uint32(ap&63488^-1058816) < 4293855232 {
		goto lR
	}
	O = ap & 65535
lS:
	if uint32(O) <= 4095 {
		goto lT
	}
	cO = D + 36
	fX = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	XA = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	zU = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	if uint32(O) < uint32(zU) {
		goto lU
	}
	bQ = fX - 2
t:
	if uint32(bQ) < uint32(fX) {
		goto lV
	}
	z8 = cO
lW:
	XG = *(*int32)(unsafe.Add(a, uint32(z8)))
	pu = XG
lX:
	if pu == 192 {
		goto lY
	}
	bR = pu
	pv = D
lZ:
	XM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	XN = base.B2i32(10 < uint32(jK))
	if 10 < uint32(jK) {
		goto l0
	}
	Aa = jK
l1:
	if Aa != 0 {
		goto l2
	}
l3:
	Ac = bR & 255
	if uint32(Ac) < 192 {
		goto lQ
	}
	switch Ac - 193 {
	case 0, 10:
		goto lP
	default:
		bT = bR
		bU = O
		bV = pv
		goto f
	}
lR:
	O = 65533
	goto lS
lT:
	Xw = *(*int32)(unsafe.Add(a, uint32(D)+52))
	Xx = *(*int32)(unsafe.Add(a, uint32(D)+40))
	Xy = int32(*(*uint16)(unsafe.Add(a, uint32(Xx+int32(uint32(O)>>5)&2046))))
	Xz = *(*int32)(unsafe.Add(a, uint32(Xw+(Xy+O&63)<<2)))
	pu = Xz
	goto lX
dA:
	bQ = z7 + O&15
	goto t
l4:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lU:
	XB = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+44)))
	if XB != 0 {
		goto l5
	}
	zV = 1020
l6:
	zW = zV + int32(uint32(O)>>14)
	fY = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if uint32(fY) <= uint32(zW) {
		bQ = fX - 1
		goto t
	}
	zX = 1
	zY = fX - zX
	fZ = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	XC = int32(*(*uint16)(unsafe.Add(a, uint32(fZ+zW<<(uint(zX)%32)))))
	zZ = XC + int32(uint32(O)>>9)&31
	if uint32(fY) <= uint32(zZ) {
		bQ = zY
		goto t
	}
	pr = int32(uint32(O) >> 4)
	z0 = pr & 31
	z1 = int32(*(*int16)(unsafe.Add(a, uint32(fZ+zZ<<1))))
	z2 = z1 & 65535
	if 0 <= z1 {
		goto l7
	}
	z4 = fX - 1
	ps = z2&32767 + (pr&24 | int32(uint32(z0)>>3))
	if uint32(fY) <= uint32(ps) {
		bQ = z4
		goto t
	}
	z5 = pr & 7
	z6 = z5 + ps + 1
	if uint32(fY) <= uint32(z6) {
		bQ = z4
		goto t
	}
	pt = 1
	XE = int32(*(*uint16)(unsafe.Add(a, uint32(fZ+z6<<(uint(pt)%32)))))
	XF = int32(*(*uint16)(unsafe.Add(a, uint32(fZ+ps<<(uint(pt)%32)))))
	z7 = XE | XF<<(uint(z5<<(uint(pt)%32)+2)%32)&196608
	goto dA
l5:
	if uint32(zU) < 4097 {
		goto l4
	}
	zV = 64
	goto l6
l7:
	z3 = z2 + z0
	if uint32(fY) <= uint32(z3) {
		bQ = zY
		goto t
	}
	XD = int32(*(*uint16)(unsafe.Add(a, uint32(fZ+z3<<1))))
	z7 = XD
	goto dA
lV:
	z8 = XA + bQ<<2
	goto lW
lY:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(O) <= 4095 {
		goto l8
	}
	m.StepsLeft = b - 1
	XL = Fn256(m, jJ+36, O)
	a = m.M
	b = m.StepsLeft
	z9 = XL
l9:
	bR = z9
	pv = jJ
	goto lZ
l8:
	XH = *(*int32)(unsafe.Add(a, uint32(jJ)+52))
	XI = *(*int32)(unsafe.Add(a, uint32(jJ)+40))
	XJ = int32(*(*uint16)(unsafe.Add(a, uint32(XI+int32(uint32(O)>>5)&134217726))))
	XK = *(*int32)(unsafe.Add(a, uint32(XH+(XJ+O&63)<<2)))
	z9 = XK
	goto l9
l0:
	Aa = XM
	goto l1
l2:
	XO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(jK) {
		goto ma
	}
	Ab = l0 + 116
mb:
	XP = *(*int32)(unsafe.Add(a, uint32(Ab)+4))
	if XP&1073741312 == 55296 {
		bT = bR
		bU = O
		bV = pv
		goto f
	}
	goto l3
ma:
	Ab = XO
	goto mb
fR:
	Ag = XQ
	goto fS
fT:
	Ah = XS
	goto fU
mc:
	if cP&15 != 2 {
		n7 = -844424846244608
		goto bA
	}
	n7 = base.I64_extend_i32_u(cP & -256)
	goto bA
md:
	n7 = (base.I64_extend_i32_u(cP)-base.I64_extend_i32_u(cP&255))<<32 | 83887360
	goto bA
lI:
	switch Ai - 193 {
	case 0, 10:
		goto md
	default:
		goto mc
	}
lJ:
	Ak = 4
	goto lK
lL:
	Am = dw
	goto lM
lN:
	if 6 < uint32(dw) {
		goto me
	}
	An = l0 + 80
mf:
	XX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 6 < uint32(dw) {
		goto mg
	}
	Ao = h
mh:
	pz = An
	Ap = Al
	Aq = Ao
	goto lO
me:
	An = Aj
	goto mf
mg:
	Ao = XX
	goto mh
fX:
	At = 4
	goto fY
fZ:
	Av = dx
	goto f0
f1:
	if 10 < uint32(dx) {
		goto mi
	}
	Aw = l0 + 196
mj:
	X2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 10 < uint32(dx) {
		goto mk
	}
	Ax = bS
ml:
	jN = Au
	Ay = Aw
	f0 = Ax
	goto f2
mi:
	Aw = As
	goto mj
mk:
	Ax = X2
	goto ml
f4:
	L = d
	U = (base.I64_extend_i32_u(cQ)-base.I64_extend_i32_u(cQ&255))<<32 | 83887360
	goto a
f5:
	L = d
	U = -844424846244608
	goto a
mm:
	if cR&15 != 2 {
		n8 = -844424846244608
		goto by
	}
	n8 = base.I64_extend_i32_u(cR & -256)
	goto by
mn:
	n8 = (base.I64_extend_i32_u(cR)-base.I64_extend_i32_u(cR&255))<<32 | 83887360
	goto by
lp:
	switch AB - 193 {
	case 0, 10:
		goto mn
	default:
		goto mm
	}
lq:
	pA = i5
	goto lr
ls:
	AD = f1
	goto lt
lu:
	X8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 6 < uint32(f1) {
		goto mo
	}
	AE = h
mp:
	pD = pA
	AO = AC
	AP = AE
	goto lE
mo:
	AE = X8
	goto mp
N:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = jO
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(h))) = jR
	goto bz
dB:
	AN = ax << 3
	if AN == 0 {
		jR = jQ
		goto N
	}
	base.MemoryCopy(m, jQ, h, AN)
	jR = jQ
	goto N
lD:
	AL = pB << 3
	if AL != 0 {
		goto mq
	}
mr:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = pB
	AM = pC << 3
	if base.B2i32(536870911 < uint32(ax))|base.B2i32(2147483641 <= uint32(AM)) == 0 {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = AM
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f2+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lz:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lv:
	dy = pB
	goto lw
lx:
	f3 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dy)) % 32))
	goto ly
lA:
	pC = AF
	goto lB
lC:
	if ax == jO {
		goto bz
	}
	if 536870910 < uint32(f3) {
		goto bB
	}
	dz = jO << 3
	if 2147483640 < uint32(dz) {
		goto bB
	}
	if uint32(ax) < 7 {
		goto mt
	}
	if 536870911 < uint32(ax) {
		goto bB
	}
	if uint32(pC<<3) < 2147483641 {
		goto mu
	}
bB:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn193(m, 8, dz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mv:
	m.StepsLeft = b - 1
	AK = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if AK != 0 {
		jQ = AK
		goto dB
	}
	goto O
mu:
	if dz == 0 {
		goto mw
	}
	m.StepsLeft = b - 1
	AJ = Fn1064(m, jP, dz)
	a = m.M
	b = m.StepsLeft
	if AJ == 0 {
		goto O
	}
	jR = AJ
	goto N
mt:
	if dz == 0 {
		goto mv
	}
	m.StepsLeft = b - 1
	AG = Fn1061(m, dz)
	a = m.M
	b = m.StepsLeft
	if AG == 0 {
		goto O
	}
	jQ = AG
	goto dB
mw:
	AH = 0
	m.StepsLeft = b - 1
	AI = Fn10868(m, 8, AH)
	a = m.M
	b = m.StepsLeft
	if AI == AH {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
	jR = AI
	goto N
mq:
	base.MemoryCopy(m, h, jP, AL)
	goto mr
ms:
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
	goto bz
lF:
	Yd = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(Yd+jL<<2)+668))
	AQ = cS & 255
	if 192 <= uint32(AQ) {
		goto mx
	}
	TD = base.I64_extend_i32_u(cS)
	n9 = base.I64_extend_i32_u(cS<<8&65280) | (TD<<32|TD<<16)&-281470698520576
bC:
	AR = l0 + 36
	dA = *(*int32)(unsafe.Add(a, uint32(h)+48))
	Ye = base.B2i32(6 < uint32(dA))
	if 6 < uint32(dA) {
		goto my
	}
	AS = 48
mz:
	AT = *(*int32)(unsafe.Add(a, uint32(h+AS)))
	if 6 < uint32(dA) {
		goto mA
	}
	AU = 6
mB:
	if AT != AU {
		goto mC
	}
	m.StepsLeft = b - 1
	Fn398(m, h)
	a = m.M
	b = m.StepsLeft
	Yg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Yh = *(*int32)(unsafe.Add(a, uint32(h)))
	pE = AR
	AX = Yg
	AY = Yh
mD:
	*(*int64)(unsafe.Add(a, uint32(AY+AX<<3))) = n9
	Yi = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = Yi + 1
	goto lG
mE:
	if cS&15 != 2 {
		n9 = -844424846244608
		goto bC
	}
	n9 = base.I64_extend_i32_u(cS & -256)
	goto bC
mF:
	n9 = (base.I64_extend_i32_u(cS)-base.I64_extend_i32_u(cS&255))<<32 | 83887360
	goto bC
mx:
	switch AQ - 193 {
	case 0, 10:
		goto mF
	default:
		goto mE
	}
my:
	AS = 4
	goto mz
mA:
	AU = dA
	goto mB
mC:
	if 6 < uint32(dA) {
		goto mG
	}
	AV = l0 + 80
mH:
	Yf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 6 < uint32(dA) {
		goto mI
	}
	AW = h
mJ:
	pE = AV
	AX = AT
	AY = AW
	goto mD
mG:
	AV = AR
	goto mH
mI:
	AW = Yf
	goto mJ
mK:
	if cT&15 != 2 {
		goto mL
	}
	L = d
	U = base.I64_extend_i32_u(cT & -256)
	goto a
mM:
	L = d
	U = (base.I64_extend_i32_u(cT)-base.I64_extend_i32_u(cT&255))<<32 | 83887360
	goto a
lH:
	switch AZ - 193 {
	case 0, 10:
		goto mM
	default:
		goto mK
	}
mL:
	L = d
	U = -844424846244608
	goto a
fJ:
	A0 = Yk
	goto fK
fL:
	Ym = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(jS) {
		goto mN
	}
	A1 = l0 + 116
mO:
	Yn = *(*int32)(unsafe.Add(a, uint32(A1)+4))
	if Yn&1073741312 == 55296 {
		bT = Y
		bU = B
		bV = by
		goto f
	}
	goto fM
mN:
	A1 = Ym
	goto mO
mP:
	if Y&527 != 521 {
		bT = Y
		bU = B
		bV = by
		goto f
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(by)+28))
	pF = int32(uint32(Y) >> 13)
	if base.B2i32(uint32(A3) < uint32(pF))|base.B2i32(uint32(A3-pF) < 2) != 0 {
		pH = -195323
		goto dC
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(by)+24))
	A4 = Yp + pF<<1
	Yq = int32(*(*uint16)(unsafe.Add(a, uint32(A4))))
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(A4)+2)))
	A5 = Yq<<16 | pG
	A6 = pG & 255
	if uint32(A6) < 192 {
		pH = A5
		goto dC
	}
	switch A6 - 193 {
	case 0, 10:
		goto mQ
	default:
		bT = Y
		bU = B
		bV = by
		goto f
	}
mR:
	TH = (base.I64_extend_i32_u(Y)-base.I64_extend_i32_u(Y&255))<<32 | 83887360
	goto fO
fN:
	switch A2 - 193 {
	case 0, 10:
		goto mR
	default:
		goto mP
	}
dD:
	Yr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Yr
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	L = d
	U = TJ
	goto a
mQ:
	TJ = (base.I64_extend_i32_u(A5)-base.I64_extend_i32_u(pG&255))<<32 | 83887360
	goto dD
dC:
	TI = base.I64_extend_i32_u(pH)
	TJ = base.I64_extend_i32_u(pH<<8&65280) | (TI<<32|TI<<16)&-281470698520576
	goto dD
bm:
	E0 = d + 120
	p7 = d + 116
	ZX = *(*int32)(unsafe.Add(a, uint32(d)+120))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ZY = base.B2i32(7 < uint32(kY))
	if 7 < uint32(kY) {
		goto mS
	}
	p8 = kY
mT:
	if uint32(p8) <= 1 {
		goto bD
	}
	ZZ = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(kY) {
		goto mU
	}
	E1 = p7
mV:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	E2 = p8 << 2
	kZ = E1
mW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 4278190080 <= uint32(p9) {
		goto mX
	}
mY:
	Fj = 4
	Fk = E2 - Fj
	if Fk != 0 {
		E2 = Fk
		kZ = kZ + Fj
		goto mW
	}
	aab = *(*int32)(unsafe.Add(a, uint32(d)+120))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aac = base.B2i32(7 < uint32(gT))
	if 7 < uint32(gT) {
		goto mZ
	}
	ae = gT
m0:
	if uint32(ae) < 2 {
		goto bD
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(gT) {
		goto m1
	}
	cU = p7
m2:
	if 21 <= uint32(ae) {
		goto m3
	}
	if 7 < uint32(gT) {
		goto m4
	}
	Fn = E0
m5:
	qk = cU
	ql = Fn
	qj = qk
	gU = ql
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(gU)))
	Fp = 24
	Fq = int32(uint32(Fo) >> (uint(Fp) % 32))
	Fr = *(*int32)(unsafe.Add(a, uint32(qj)))
	if uint32(Fq) < uint32(int32(uint32(Fr)>>(uint(Fp)%32))) {
		goto m7
	}
m8:
	Fw = gU + 4
	if Fw != cU+ae<<2 {
		qk = gU
		ql = Fw
		qj = qk
		gU = ql
		goto m6
	}
bD:
	Fx = 0
	n = l0
	c = d
	cV = bT
	G = bU
	e = h
	P = E0
	Q = bV
	g = i5
	j = ok
	o = d + 168 | 4
	dV = Fx
	dW = Fx
	p = l0 + 116
	u = A8
	v = p7
	C = A7
	q = d + 176
	dX = e3
	dY = e3
	H = d + 200
	N = d + 204
	R = l0 + 88
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cV&255) < 192 {
		sE = n
		sF = c
		mC = cV
		sG = G
		sH = e
		sI = P
		sJ = g
		sK = j
		sL = o
		sM = dV
		sN = dW
		sO = p
		sP = u
		sQ = v
		sR = C
		sS = q
		sT = dX
		sU = dY
		sV = H
		sW = N
		sX = R
		goto bE
	}
	I = cV
	s = dV
	t = dW
	w = dX
	A = dY
m9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch I&255 - 193 {
	case 0, 10:
		goto na
	default:
	}
	Fy = I & 15
	if Fy != 2 {
		goto nb
	}
	sY = n
	sZ = c
	s0 = G
	V = e
	s1 = P
	eA = g
	hO = j
	s2 = o
	s3 = s
	s4 = t
	s5 = p
	s6 = u
	s7 = v
	s8 = C
	s9 = q
	ta = w
	tb = A
	tc = H
	td = N
	te = R
	us = base.I64_extend_i32_u(I & -256)
dE:
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	adx = base.B2i32(6 < uint32(hP))
	if 6 < uint32(hP) {
		goto nc
	}
	tf = hO
nd:
	M5 = *(*int32)(unsafe.Add(a, uint32(tf)))
	if 6 < uint32(hP) {
		goto ne
	}
	M6 = 6
nf:
	if M5 != M6 {
		goto ng
	}
	adz = m.G0
	hQ = adz - 16
	m.G0 = hQ
	tg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if 6 < uint32(ba) {
		goto nh
	}
	eB = ba
ni:
	if eB == -1 {
		goto dF
	}
	if eB != 0 {
		goto nj
	}
	hR = 0
nk:
	if hR == -1 {
		goto dF
	}
	mD = hR + 1
	if uint32(mD) < uint32(eB) {
		goto nl
	}
	mE = *(*int32)(unsafe.Add(a, uint32(V)))
	M8 = 6
	if uint32(ba) <= uint32(M8) {
		goto nm
	}
	th = ba
nn:
	if 6 <= uint32(hR) {
		goto no
	}
	if 7 <= uint32(ba) {
		goto np
	}
bF:
	m.G0 = hQ + 16
	adA = *(*int32)(unsafe.Add(a, uint32(eA)))
	adB = *(*int32)(unsafe.Add(a, uint32(V)))
	ti = eA
	Nh = adA
	Ni = adB
nq:
	*(*int64)(unsafe.Add(a, uint32(Ni+Nh<<3))) = us
	adC = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = adC + 1
	i = sY
	f = sZ
	ch = s0
	r = V
	k = s1
	S = eA
	W = hO
	ak = s2
	ci = s3
	cj = s4
	l = s5
	x = s6
	y = s7
	z = s8
	al = s9
	ck = ta
	am = tb
	an = tc
	ao = td
	T = te
i:
	adD = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = adD
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	X = ci
	cl = cj
	bC = ck
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(f)+120))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+112))
	adE = base.B2i32(7 < uint32(hS))
	if 7 < uint32(hS) {
		goto nr
	}
	tj = hS
ns:
	if tj != 0 {
		goto nt
	}
nu:
	Oq = *(*int32)(unsafe.Add(a, uint32(z)))
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if X != 0 {
		goto nv
	}
nw:
	aek = base.B2i32(10 < uint32(co))
	if 10 < uint32(co) {
		goto nx
	}
	mQ = co
ny:
	if uint32(X) <= uint32(mQ) {
		goto nz
	}
	m.StepsLeft = b - 1
	Fn197(m, 25311896, 57, 25311924)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	A9 = Ys
	goto fA
fC:
	Bd = Yu
	goto fD
fE:
	pK = Yx
	goto fF
fG:
	f7 = l0 + 120
	jT = l0 + 196
	if 10 < uint32(f6) {
		goto nA
	}
	Be = jT
nB:
	Bf = pK - 1
	*(*int32)(unsafe.Add(a, uint32(Be))) = Bf
	dB = l0 + 116
	Yz = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 10 < uint32(f6) {
		goto nC
	}
	f8 = dB
nD:
	YA = *(*int32)(unsafe.Add(a, uint32(f8)))
	YB = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	Bg = Bf << 3
	if Bg != 0 {
		goto nE
	}
nF:
	YC = *(*int32)(unsafe.Add(a, uint32(f7)))
	Bh = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 10 < uint32(Bh) {
		goto nG
	}
	Bi = Bh
nH:
	if Bi != 0 {
		goto bG
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	YD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if pL == YD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = pL + 2
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(pL))))
	if uint32((f9 - -8192)&65535) <= 63487 {
		goto nI
	}
	m.StepsLeft = b - 1
	Fn265(m, f5+8, l0+88, f9)
	a = m.M
	b = m.StepsLeft
	YI = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	YJ = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	jU = YI
	ga = YJ
nJ:
	if jU == 1114112 {
		goto bG
	}
	if ga&1073741312 == 55296 {
		goto nK
	}
	Bk = 0
nL:
	if ga&1073741568 == 55552 {
		goto nM
	}
	Bl = Bk | jU
nN:
	gb = *(*int32)(unsafe.Add(a, uint32(jT)))
	YK = base.B2i32(10 < uint32(gb))
	if 10 < uint32(gb) {
		goto nO
	}
	pM = jT
nP:
	Bm = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 10 < uint32(gb) {
		goto nQ
	}
	Bn = 10
nR:
	if Bm != Bn {
		goto nS
	}
	m.StepsLeft = b - 1
	Fn258(m, dB)
	a = m.M
	b = m.StepsLeft
	YM = *(*int32)(unsafe.Add(a, uint32(f7)))
	YN = *(*int32)(unsafe.Add(a, uint32(dB)))
	pN = f7
	Bp = YM
	Bq = YN
nT:
	Br = Bq + Bp<<3
	*(*int32)(unsafe.Add(a, uint32(Br)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bl
	YO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = YO + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(pJ)+8)) = YB
	*(*int32)(unsafe.Add(a, uint32(pJ)+4)) = YA
	Bs = 1
	goto fH
nA:
	Be = f7
	goto nB
nC:
	f8 = Yz
	goto nD
nE:
	base.MemoryCopy(m, f8, f8+8, Bg)
	goto nF
nG:
	Bi = YC
	goto nH
nI:
	Bj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	YE = *(*int32)(unsafe.Add(a, uint32(Bj)+16))
	YF = *(*int32)(unsafe.Add(a, uint32(Bj)+4))
	YG = int32(*(*uint16)(unsafe.Add(a, uint32(YF+int32(uint32(f9)>>5)&2046))))
	YH = *(*int32)(unsafe.Add(a, uint32(YE+(YG+f9&63)<<2)))
	jU = f9
	ga = YH
	goto nJ
nK:
	Bk = ga << 24
	goto nL
nM:
	Bl = jU | -16777216
	goto nN
nO:
	pM = f7
	goto nP
nQ:
	Bn = gb
	goto nR
nS:
	YL = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 10 < uint32(gb) {
		goto nU
	}
	Bo = dB
nV:
	pN = pM
	Bp = Bm
	Bq = Bo
	goto nT
nU:
	Bo = YL
	goto nV
c:
	ZU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ZU + 1
	ZV = *(*int32)(unsafe.Add(a, uint32(A7)))
	p6 = *(*int32)(unsafe.Add(a, uint32(A8)))
	ZW = base.B2i32(10 < uint32(p6))
	if 10 < uint32(p6) {
		goto nW
	}
	EZ = p6
nX:
	if EZ != 0 {
		Bc = ZW
		goto fB
	}
	goto bm
fI:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	dD = 7
	YQ = base.B2i32(uint32(dD) < uint32(dC))
	if uint32(dD) < uint32(dC) {
		goto nY
	}
	ay = dD
nZ:
	YR = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if uint32(dD) < uint32(dC) {
		goto n0
	}
	az = f4
n1:
	aA = d + 112
	if uint32(dD) < uint32(dC) {
		goto n2
	}
	aB = aA
n3:
	if uint32(dD) < uint32(dC) {
		goto n4
	}
	Bt = 0
n5:
	F = *(*int32)(unsafe.Add(a, uint32(Bt+aA)))
	pO = *(*int32)(unsafe.Add(a, uint32(d)+148))
	Bu = pO & 16777215
	Bv = Bu - 832
	if 3138 <= uint32(Bv) {
		goto n6
	}
	switch Bv {
	case 0:
		goto n7
	case 1:
		goto n8
	case 2:
		goto n9
	case 3:
		goto oa
	case 4:
		goto ob
	default:
	}
	switch Bu - 3955 {
	case 0:
		goto oc
	default:
	case 2:
		goto od
	case 14:
		goto oe
	}
n9:
	if F == ay {
		goto of
	}
	BX = aB
	BY = F
	BZ = az
og:
	*(*int32)(unsafe.Add(a, uint32(BZ+BY<<2))) = pO
	aP = BX
	goto c
nY:
	ay = dC
	goto nZ
n0:
	az = YR
	goto n1
n2:
	aB = E
	goto n3
n4:
	Bt = 8
	goto n5
n6:
	if F == ay {
		goto oh
	}
	BI = aB
	BJ = F
	BK = az
oi:
	*(*int32)(unsafe.Add(a, uint32(BK+BJ<<2))) = pO
	aP = BI
	goto c
oh:
	YS = m.G0
	gc = YS - 16
	m.G0 = gc
	YT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 7 < uint32(aC) {
		goto oj
	}
	jV = aC
ok:
	if jV == -1 {
		goto dG
	}
	if jV != 0 {
		goto ol
	}
	gd = 0
om:
	if gd == -1 {
		goto dG
	}
	jW = gd + 1
	Bw = 8
	if uint32(Bw) <= uint32(aC) {
		goto on
	}
	Bx = 0
oo:
	ge = *(*int32)(unsafe.Add(a, uint32(aA+Bx)))
	if uint32(jW) < uint32(ge) {
		goto op
	}
	By = d + 116
	jX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Bz = 7
	if uint32(aC) <= uint32(Bz) {
		goto oq
	}
	pP = aC
or:
	if 7 <= uint32(gd) {
		goto os
	}
	if 8 <= uint32(aC) {
		goto ot
	}
bH:
	m.G0 = gc + 16
	YU = *(*int32)(unsafe.Add(a, uint32(d)+120))
	YV = *(*int32)(unsafe.Add(a, uint32(d)+116))
	BI = E
	BJ = YU
	BK = YV
	goto oi
R:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = jZ
	*(*int32)(unsafe.Add(a, uint32(aA))) = jW
	goto bH
dH:
	BH = ge << 2
	if BH == 0 {
		jZ = jY
		goto R
	}
	base.MemoryCopy(m, jY, By, BH)
	jZ = jY
	goto R
ot:
	BF = ge << 2
	if BF != 0 {
		goto ou
	}
ov:
	*(*int32)(unsafe.Add(a, uint32(aA))) = ge
	BG = pP << 2
	if base.B2i32(1073741823 < uint32(aC))|base.B2i32(2147483645 <= uint32(BG)) == 0 {
		goto ow
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = BG
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gc+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
op:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oj:
	jV = YT
	goto ok
ol:
	gd = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jV)) % 32))
	goto om
on:
	Bx = Bw
	goto oo
oq:
	pP = Bz
	goto or
os:
	if aC == jW {
		goto bH
	}
	if 1073741822 < uint32(gd) {
		goto bI
	}
	dE = jW << 2
	if 2147483644 < uint32(dE) {
		goto bI
	}
	if uint32(aC) < 8 {
		goto ox
	}
	if 1073741823 < uint32(aC) {
		goto bI
	}
	if uint32(pP<<2) < 2147483645 {
		goto oy
	}
bI:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn193(m, 4, dE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oz:
	m.StepsLeft = b - 1
	BE = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if BE != 0 {
		jY = BE
		goto dH
	}
	goto S
oy:
	if dE == 0 {
		goto oA
	}
	m.StepsLeft = b - 1
	BD = Fn1064(m, jX, dE)
	a = m.M
	b = m.StepsLeft
	if BD == 0 {
		goto S
	}
	jZ = BD
	goto R
ox:
	if dE == 0 {
		goto oz
	}
	m.StepsLeft = b - 1
	BA = Fn1061(m, dE)
	a = m.M
	b = m.StepsLeft
	if BA == 0 {
		goto S
	}
	jY = BA
	goto dH
oA:
	BB = 0
	m.StepsLeft = b - 1
	BC = Fn10868(m, 4, BB)
	a = m.M
	b = m.StepsLeft
	if BC == BB {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
	jZ = BC
	goto R
ou:
	base.MemoryCopy(m, By, jX, BF)
	goto ov
ow:
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
	goto bH
oe:
	if F == ay {
		goto oB
	}
	p4 = aB
	EC = F
	ED = az
oC:
	*(*int32)(unsafe.Add(a, uint32(ED+EC<<2))) = -2130702479
	ZN = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = ZN + 1
	EE = d + 112
	dT = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ZO = base.B2i32(7 < uint32(dT))
	if 7 < uint32(dT) {
		goto oD
	}
	EF = 0
oE:
	EG = *(*int32)(unsafe.Add(a, uint32(EE+EF)))
	if 7 < uint32(dT) {
		goto oF
	}
	EH = 7
oG:
	if EG != EH {
		goto oH
	}
	b7 = d + 112
	ZQ = m.G0
	gN = ZQ - 16
	m.G0 = gN
	ZR = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 7 < uint32(aO) {
		goto oI
	}
	kT = aO
oJ:
	if kT == -1 {
		goto dI
	}
	if kT != 0 {
		goto oK
	}
	gO = 0
oL:
	if gO == -1 {
		goto dI
	}
	kU = gO + 1
	EK = 8
	if uint32(EK) <= uint32(aO) {
		goto oM
	}
	EL = 0
oN:
	gP = *(*int32)(unsafe.Add(a, uint32(b7+EL)))
	if uint32(kU) < uint32(gP) {
		goto oO
	}
	EM = d + 116
	kV = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	EN = 7
	if uint32(aO) <= uint32(EN) {
		goto oP
	}
	p5 = aO
oQ:
	if 7 <= uint32(gO) {
		goto oR
	}
	if 8 <= uint32(aO) {
		goto oS
	}
bJ:
	m.G0 = gN + 16
	ZS = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZT = *(*int32)(unsafe.Add(a, uint32(d)+116))
	EW = ZS
	EX = ZT
	EY = E
oT:
	*(*int32)(unsafe.Add(a, uint32(EX+EW<<2))) = -2113925248
	aP = EY
	goto c
od:
	if F == ay {
		goto oU
	}
	p1 = aB
	D3 = F
	D4 = az
oV:
	*(*int32)(unsafe.Add(a, uint32(D4+D3<<2))) = -2130702479
	ZC = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = ZC + 1
	D5 = d + 112
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ZD = base.B2i32(7 < uint32(dQ))
	if 7 < uint32(dQ) {
		goto oW
	}
	D6 = 0
oX:
	D7 = *(*int32)(unsafe.Add(a, uint32(D5+D6)))
	if 7 < uint32(dQ) {
		goto oY
	}
	D8 = 7
oZ:
	if D7 != D8 {
		goto o0
	}
	b5 = d + 112
	ZF = m.G0
	gH = ZF - 16
	m.G0 = gH
	ZG = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 7 < uint32(aM) {
		goto o1
	}
	kJ = aM
o2:
	if kJ == -1 {
		goto dJ
	}
	if kJ != 0 {
		goto o3
	}
	gI = 0
o4:
	if gI == -1 {
		goto dJ
	}
	kK = gI + 1
	Eb = 8
	if uint32(Eb) <= uint32(aM) {
		goto o5
	}
	Ec = 0
o6:
	gJ = *(*int32)(unsafe.Add(a, uint32(b5+Ec)))
	if uint32(kK) < uint32(gJ) {
		goto o7
	}
	Ed = d + 116
	kL = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Ee = 7
	if uint32(aM) <= uint32(Ee) {
		goto o8
	}
	p2 = aM
o9:
	if 7 <= uint32(gI) {
		goto pa
	}
	if 8 <= uint32(aM) {
		goto pb
	}
bK:
	m.G0 = gH + 16
	ZH = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZI = *(*int32)(unsafe.Add(a, uint32(d)+116))
	En = ZH
	Eo = ZI
	Ep = E
pc:
	*(*int32)(unsafe.Add(a, uint32(Eo+En<<2))) = -2080370828
	aP = Ep
	goto c
oc:
	if F == ay {
		goto pd
	}
	pY = aB
	Du = F
	Dv = az
pe:
	*(*int32)(unsafe.Add(a, uint32(Dv+Du<<2))) = -2130702479
	Zr = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = Zr + 1
	Dw = d + 112
	dN = *(*int32)(unsafe.Add(a, uint32(d)+112))
	Zs = base.B2i32(7 < uint32(dN))
	if 7 < uint32(dN) {
		goto pf
	}
	Dx = 0
pg:
	Dy = *(*int32)(unsafe.Add(a, uint32(Dw+Dx)))
	if 7 < uint32(dN) {
		goto ph
	}
	Dz = 7
pi:
	if Dy != Dz {
		goto pj
	}
	b3 = d + 112
	Zu = m.G0
	gB = Zu - 16
	m.G0 = gB
	Zv = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 7 < uint32(aK) {
		goto pk
	}
	kz = aK
pl:
	if kz == -1 {
		goto dK
	}
	if kz != 0 {
		goto pm
	}
	gC = 0
pn:
	if gC == -1 {
		goto dK
	}
	kA = gC + 1
	DC = 8
	if uint32(DC) <= uint32(aK) {
		goto po
	}
	DD = 0
pp:
	gD = *(*int32)(unsafe.Add(a, uint32(b3+DD)))
	if uint32(kA) < uint32(gD) {
		goto pq
	}
	DE = d + 116
	kB = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	DF = 7
	if uint32(aK) <= uint32(DF) {
		goto pr
	}
	pZ = aK
ps:
	if 7 <= uint32(gC) {
		goto pt
	}
	if 8 <= uint32(aK) {
		goto pu
	}
bL:
	m.G0 = gB + 16
	Zw = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zx = *(*int32)(unsafe.Add(a, uint32(d)+116))
	DO = Zw
	DP = Zx
	DQ = E
pv:
	*(*int32)(unsafe.Add(a, uint32(DP+DO<<2))) = -2113925262
	aP = DQ
	goto c
ob:
	if F == ay {
		goto pw
	}
	pV = aB
	CV = F
	CW = az
px:
	*(*int32)(unsafe.Add(a, uint32(CW+CV<<2))) = -436206840
	Zg = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = Zg + 1
	CX = d + 112
	dK = *(*int32)(unsafe.Add(a, uint32(d)+112))
	Zh = base.B2i32(7 < uint32(dK))
	if 7 < uint32(dK) {
		goto py
	}
	CY = 0
pz:
	CZ = *(*int32)(unsafe.Add(a, uint32(CX+CY)))
	if 7 < uint32(dK) {
		goto pA
	}
	C0 = 7
pB:
	if CZ != C0 {
		goto pC
	}
	b1 = d + 112
	Zj = m.G0
	gv = Zj - 16
	m.G0 = gv
	Zk = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 7 < uint32(aI) {
		goto pD
	}
	kp = aI
pE:
	if kp == -1 {
		goto dL
	}
	if kp != 0 {
		goto pF
	}
	gw = 0
pG:
	if gw == -1 {
		goto dL
	}
	kq = gw + 1
	C3 = 8
	if uint32(C3) <= uint32(aI) {
		goto pH
	}
	C4 = 0
pI:
	gx = *(*int32)(unsafe.Add(a, uint32(b1+C4)))
	if uint32(kq) < uint32(gx) {
		goto pJ
	}
	C5 = d + 116
	kr = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	C6 = 7
	if uint32(aI) <= uint32(C6) {
		goto pK
	}
	pW = aI
pL:
	if 7 <= uint32(gw) {
		goto pM
	}
	if 8 <= uint32(aI) {
		goto pN
	}
bM:
	m.G0 = gv + 16
	Zl = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zm = *(*int32)(unsafe.Add(a, uint32(d)+116))
	Df = Zl
	Dg = Zm
	Dh = E
pO:
	*(*int32)(unsafe.Add(a, uint32(Dg+Df<<2))) = -436206847
	aP = Dh
	goto c
oa:
	if F == ay {
		goto pP
	}
	CG = aB
	CH = F
	CI = az
pQ:
	*(*int32)(unsafe.Add(a, uint32(CI+CH<<2))) = -436206829
	aP = CG
	goto c
n8:
	if F == ay {
		goto pR
	}
	Cr = aB
	Cs = F
	Ct = az
pS:
	*(*int32)(unsafe.Add(a, uint32(Ct+Cs<<2))) = -436206847
	aP = Cr
	goto c
n7:
	if F == ay {
		goto pT
	}
	Cc = aB
	Cd = F
	Ce = az
pU:
	*(*int32)(unsafe.Add(a, uint32(Ce+Cd<<2))) = -436206848
	aP = Cc
	goto c
of:
	bW = d + 112
	YW = m.G0
	gf = YW - 16
	m.G0 = gf
	YX = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 7 < uint32(aD) {
		goto pV
	}
	j0 = aD
pW:
	if j0 == -1 {
		goto dM
	}
	if j0 != 0 {
		goto pX
	}
	gg = 0
pY:
	if gg == -1 {
		goto dM
	}
	j1 = gg + 1
	BL = 8
	if uint32(BL) <= uint32(aD) {
		goto pZ
	}
	BM = 0
p0:
	gh = *(*int32)(unsafe.Add(a, uint32(bW+BM)))
	if uint32(j1) < uint32(gh) {
		goto p1
	}
	BN = d + 116
	j2 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	BO = 7
	if uint32(aD) <= uint32(BO) {
		goto p2
	}
	pQ = aD
p3:
	if 7 <= uint32(gg) {
		goto p4
	}
	if 8 <= uint32(aD) {
		goto p5
	}
bN:
	m.G0 = gf + 16
	YY = *(*int32)(unsafe.Add(a, uint32(d)+120))
	YZ = *(*int32)(unsafe.Add(a, uint32(d)+116))
	BX = E
	BY = YY
	BZ = YZ
	goto og
T:
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = j4
	*(*int32)(unsafe.Add(a, uint32(bW))) = j1
	goto bN
dN:
	BW = gh << 2
	if BW == 0 {
		j4 = j3
		goto T
	}
	base.MemoryCopy(m, j3, BN, BW)
	j4 = j3
	goto T
p5:
	BU = gh << 2
	if BU != 0 {
		goto p6
	}
p7:
	*(*int32)(unsafe.Add(a, uint32(bW))) = gh
	BV = pQ << 2
	if base.B2i32(1073741823 < uint32(aD))|base.B2i32(2147483645 <= uint32(BV)) == 0 {
		goto p8
	}
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = BV
	*(*int32)(unsafe.Add(a, uint32(gf)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gf+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p1:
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
pV:
	j0 = YX
	goto pW
pX:
	gg = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(j0)) % 32))
	goto pY
pZ:
	BM = BL
	goto p0
p2:
	pQ = BO
	goto p3
p4:
	if aD == j1 {
		goto bN
	}
	if 1073741822 < uint32(gg) {
		goto bO
	}
	dF = j1 << 2
	if 2147483644 < uint32(dF) {
		goto bO
	}
	if uint32(aD) < 8 {
		goto p9
	}
	if 1073741823 < uint32(aD) {
		goto bO
	}
	if uint32(pQ<<2) < 2147483645 {
		goto qa
	}
bO:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn193(m, 4, dF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qb:
	m.StepsLeft = b - 1
	BT = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if BT != 0 {
		j3 = BT
		goto dN
	}
	goto U
qa:
	if dF == 0 {
		goto qc
	}
	m.StepsLeft = b - 1
	BS = Fn1064(m, j2, dF)
	a = m.M
	b = m.StepsLeft
	if BS == 0 {
		goto U
	}
	j4 = BS
	goto T
p9:
	if dF == 0 {
		goto qb
	}
	m.StepsLeft = b - 1
	BP = Fn1061(m, dF)
	a = m.M
	b = m.StepsLeft
	if BP == 0 {
		goto U
	}
	j3 = BP
	goto dN
qc:
	BQ = 0
	m.StepsLeft = b - 1
	BR = Fn10868(m, 4, BQ)
	a = m.M
	b = m.StepsLeft
	if BR == BQ {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, j2)
	a = m.M
	b = m.StepsLeft
	j4 = BR
	goto T
p6:
	base.MemoryCopy(m, BN, j2, BU)
	goto p7
p8:
	m.StepsLeft = b - 1
	Fn1062(m, j2)
	a = m.M
	b = m.StepsLeft
	goto bN
pT:
	bX = d + 112
	Y0 = m.G0
	gi = Y0 - 16
	m.G0 = gi
	Y1 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 7 < uint32(aE) {
		goto qd
	}
	j5 = aE
qe:
	if j5 == -1 {
		goto dO
	}
	if j5 != 0 {
		goto qf
	}
	gj = 0
qg:
	if gj == -1 {
		goto dO
	}
	j6 = gj + 1
	B0 = 8
	if uint32(B0) <= uint32(aE) {
		goto qh
	}
	B1 = 0
qi:
	gk = *(*int32)(unsafe.Add(a, uint32(bX+B1)))
	if uint32(j6) < uint32(gk) {
		goto qj
	}
	B2 = d + 116
	j7 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	B3 = 7
	if uint32(aE) <= uint32(B3) {
		goto qk
	}
	pR = aE
ql:
	if 7 <= uint32(gj) {
		goto qm
	}
	if 8 <= uint32(aE) {
		goto qn
	}
bP:
	m.G0 = gi + 16
	Y2 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Y3 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	Cc = E
	Cd = Y2
	Ce = Y3
	goto pU
V:
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = j9
	*(*int32)(unsafe.Add(a, uint32(bX))) = j6
	goto bP
dP:
	Cb = gk << 2
	if Cb == 0 {
		j9 = j8
		goto V
	}
	base.MemoryCopy(m, j8, B2, Cb)
	j9 = j8
	goto V
qn:
	B9 = gk << 2
	if B9 != 0 {
		goto qo
	}
qp:
	*(*int32)(unsafe.Add(a, uint32(bX))) = gk
	Ca = pR << 2
	if base.B2i32(1073741823 < uint32(aE))|base.B2i32(2147483645 <= uint32(Ca)) == 0 {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(gi)+12)) = Ca
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gi+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qj:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qd:
	j5 = Y1
	goto qe
qf:
	gj = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(j5)) % 32))
	goto qg
qh:
	B1 = B0
	goto qi
qk:
	pR = B3
	goto ql
qm:
	if aE == j6 {
		goto bP
	}
	if 1073741822 < uint32(gj) {
		goto bQ
	}
	dG = j6 << 2
	if 2147483644 < uint32(dG) {
		goto bQ
	}
	if uint32(aE) < 8 {
		goto qr
	}
	if 1073741823 < uint32(aE) {
		goto bQ
	}
	if uint32(pR<<2) < 2147483645 {
		goto qs
	}
bQ:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn193(m, 4, dG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qt:
	m.StepsLeft = b - 1
	B8 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if B8 != 0 {
		j8 = B8
		goto dP
	}
	goto W
qs:
	if dG == 0 {
		goto qu
	}
	m.StepsLeft = b - 1
	B7 = Fn1064(m, j7, dG)
	a = m.M
	b = m.StepsLeft
	if B7 == 0 {
		goto W
	}
	j9 = B7
	goto V
qr:
	if dG == 0 {
		goto qt
	}
	m.StepsLeft = b - 1
	B4 = Fn1061(m, dG)
	a = m.M
	b = m.StepsLeft
	if B4 == 0 {
		goto W
	}
	j8 = B4
	goto dP
qu:
	B5 = 0
	m.StepsLeft = b - 1
	B6 = Fn10868(m, 4, B5)
	a = m.M
	b = m.StepsLeft
	if B6 == B5 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, j7)
	a = m.M
	b = m.StepsLeft
	j9 = B6
	goto V
qo:
	base.MemoryCopy(m, B2, j7, B9)
	goto qp
qq:
	m.StepsLeft = b - 1
	Fn1062(m, j7)
	a = m.M
	b = m.StepsLeft
	goto bP
pR:
	bY = d + 112
	Y4 = m.G0
	gl = Y4 - 16
	m.G0 = gl
	Y5 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 7 < uint32(aF) {
		goto qv
	}
	ka = aF
qw:
	if ka == -1 {
		goto dQ
	}
	if ka != 0 {
		goto qx
	}
	gm = 0
qy:
	if gm == -1 {
		goto dQ
	}
	kb = gm + 1
	Cf = 8
	if uint32(Cf) <= uint32(aF) {
		goto qz
	}
	Cg = 0
qA:
	gn = *(*int32)(unsafe.Add(a, uint32(bY+Cg)))
	if uint32(kb) < uint32(gn) {
		goto qB
	}
	Ch = d + 116
	kc = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	Ci = 7
	if uint32(aF) <= uint32(Ci) {
		goto qC
	}
	pS = aF
qD:
	if 7 <= uint32(gm) {
		goto qE
	}
	if 8 <= uint32(aF) {
		goto qF
	}
bR:
	m.G0 = gl + 16
	Y6 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Y7 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	Cr = E
	Cs = Y6
	Ct = Y7
	goto pS
X:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = ke
	*(*int32)(unsafe.Add(a, uint32(bY))) = kb
	goto bR
dR:
	Cq = gn << 2
	if Cq == 0 {
		ke = kd
		goto X
	}
	base.MemoryCopy(m, kd, Ch, Cq)
	ke = kd
	goto X
qF:
	Co = gn << 2
	if Co != 0 {
		goto qG
	}
qH:
	*(*int32)(unsafe.Add(a, uint32(bY))) = gn
	Cp = pS << 2
	if base.B2i32(1073741823 < uint32(aF))|base.B2i32(2147483645 <= uint32(Cp)) == 0 {
		goto qI
	}
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = Cp
	*(*int32)(unsafe.Add(a, uint32(gl)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gl+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qB:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qv:
	ka = Y5
	goto qw
qx:
	gm = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ka)) % 32))
	goto qy
qz:
	Cg = Cf
	goto qA
qC:
	pS = Ci
	goto qD
qE:
	if aF == kb {
		goto bR
	}
	if 1073741822 < uint32(gm) {
		goto bS
	}
	dH = kb << 2
	if 2147483644 < uint32(dH) {
		goto bS
	}
	if uint32(aF) < 8 {
		goto qJ
	}
	if 1073741823 < uint32(aF) {
		goto bS
	}
	if uint32(pS<<2) < 2147483645 {
		goto qK
	}
bS:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn193(m, 4, dH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qL:
	m.StepsLeft = b - 1
	Cn = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Cn != 0 {
		kd = Cn
		goto dR
	}
	goto Y
qK:
	if dH == 0 {
		goto qM
	}
	m.StepsLeft = b - 1
	Cm = Fn1064(m, kc, dH)
	a = m.M
	b = m.StepsLeft
	if Cm == 0 {
		goto Y
	}
	ke = Cm
	goto X
qJ:
	if dH == 0 {
		goto qL
	}
	m.StepsLeft = b - 1
	Cj = Fn1061(m, dH)
	a = m.M
	b = m.StepsLeft
	if Cj == 0 {
		goto Y
	}
	kd = Cj
	goto dR
qM:
	Ck = 0
	m.StepsLeft = b - 1
	Cl = Fn10868(m, 4, Ck)
	a = m.M
	b = m.StepsLeft
	if Cl == Ck {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, kc)
	a = m.M
	b = m.StepsLeft
	ke = Cl
	goto X
qG:
	base.MemoryCopy(m, Ch, kc, Co)
	goto qH
qI:
	m.StepsLeft = b - 1
	Fn1062(m, kc)
	a = m.M
	b = m.StepsLeft
	goto bR
pP:
	bZ = d + 112
	Y8 = m.G0
	gp = Y8 - 16
	m.G0 = gp
	Y9 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 7 < uint32(aG) {
		goto qN
	}
	kf = aG
qO:
	if kf == -1 {
		goto dS
	}
	if kf != 0 {
		goto qP
	}
	gq = 0
qQ:
	if gq == -1 {
		goto dS
	}
	kg = gq + 1
	Cu = 8
	if uint32(Cu) <= uint32(aG) {
		goto qR
	}
	Cv = 0
qS:
	gr = *(*int32)(unsafe.Add(a, uint32(bZ+Cv)))
	if uint32(kg) < uint32(gr) {
		goto qT
	}
	Cw = d + 116
	kh = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	Cx = 7
	if uint32(aG) <= uint32(Cx) {
		goto qU
	}
	pT = aG
qV:
	if 7 <= uint32(gq) {
		goto qW
	}
	if 8 <= uint32(aG) {
		goto qX
	}
bT:
	m.G0 = gp + 16
	Za = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zb = *(*int32)(unsafe.Add(a, uint32(d)+116))
	CG = E
	CH = Za
	CI = Zb
	goto pQ
Z:
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = kj
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kg
	goto bT
dT:
	CF = gr << 2
	if CF == 0 {
		kj = ki
		goto Z
	}
	base.MemoryCopy(m, ki, Cw, CF)
	kj = ki
	goto Z
qX:
	CD = gr << 2
	if CD != 0 {
		goto qY
	}
qZ:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gr
	CE = pT << 2
	if base.B2i32(1073741823 < uint32(aG))|base.B2i32(2147483645 <= uint32(CE)) == 0 {
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(gp)+12)) = CE
	*(*int32)(unsafe.Add(a, uint32(gp)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gp+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qT:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qN:
	kf = Y9
	goto qO
qP:
	gq = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kf)) % 32))
	goto qQ
qR:
	Cv = Cu
	goto qS
qU:
	pT = Cx
	goto qV
qW:
	if aG == kg {
		goto bT
	}
	if 1073741822 < uint32(gq) {
		goto bU
	}
	dI = kg << 2
	if 2147483644 < uint32(dI) {
		goto bU
	}
	if uint32(aG) < 8 {
		goto q1
	}
	if 1073741823 < uint32(aG) {
		goto bU
	}
	if uint32(pT<<2) < 2147483645 {
		goto q2
	}
bU:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn193(m, 4, dI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q3:
	m.StepsLeft = b - 1
	CC = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if CC != 0 {
		ki = CC
		goto dT
	}
	goto aa
q2:
	if dI == 0 {
		goto q4
	}
	m.StepsLeft = b - 1
	CB = Fn1064(m, kh, dI)
	a = m.M
	b = m.StepsLeft
	if CB == 0 {
		goto aa
	}
	kj = CB
	goto Z
q1:
	if dI == 0 {
		goto q3
	}
	m.StepsLeft = b - 1
	Cy = Fn1061(m, dI)
	a = m.M
	b = m.StepsLeft
	if Cy == 0 {
		goto aa
	}
	ki = Cy
	goto dT
q4:
	Cz = 0
	m.StepsLeft = b - 1
	CA = Fn10868(m, 4, Cz)
	a = m.M
	b = m.StepsLeft
	if CA == Cz {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, kh)
	a = m.M
	b = m.StepsLeft
	kj = CA
	goto Z
qY:
	base.MemoryCopy(m, Cw, kh, CD)
	goto qZ
q0:
	m.StepsLeft = b - 1
	Fn1062(m, kh)
	a = m.M
	b = m.StepsLeft
	goto bT
pw:
	b0 = d + 112
	Zc = m.G0
	gs = Zc - 16
	m.G0 = gs
	Zd = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 7 < uint32(aH) {
		goto q5
	}
	kk = aH
q6:
	if kk == -1 {
		goto dU
	}
	if kk != 0 {
		goto q7
	}
	gt = 0
q8:
	if gt == -1 {
		goto dU
	}
	kl = gt + 1
	CJ = 8
	if uint32(CJ) <= uint32(aH) {
		goto q9
	}
	CK = 0
ra:
	gu = *(*int32)(unsafe.Add(a, uint32(b0+CK)))
	if uint32(kl) < uint32(gu) {
		goto rb
	}
	CL = d + 116
	km = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	CM = 7
	if uint32(aH) <= uint32(CM) {
		goto rc
	}
	pU = aH
rd:
	if 7 <= uint32(gt) {
		goto re
	}
	if 8 <= uint32(aH) {
		goto rf
	}
bV:
	m.G0 = gs + 16
	Ze = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zf = *(*int32)(unsafe.Add(a, uint32(d)+116))
	pV = E
	CV = Ze
	CW = Zf
	goto px
ab:
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(b0))) = kl
	goto bV
dV:
	CU = gu << 2
	if CU == 0 {
		ko = kn
		goto ab
	}
	base.MemoryCopy(m, kn, CL, CU)
	ko = kn
	goto ab
rf:
	CS = gu << 2
	if CS != 0 {
		goto rg
	}
rh:
	*(*int32)(unsafe.Add(a, uint32(b0))) = gu
	CT = pU << 2
	if base.B2i32(1073741823 < uint32(aH))|base.B2i32(2147483645 <= uint32(CT)) == 0 {
		goto ri
	}
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = CT
	*(*int32)(unsafe.Add(a, uint32(gs)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gs+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rb:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q5:
	kk = Zd
	goto q6
q7:
	gt = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kk)) % 32))
	goto q8
q9:
	CK = CJ
	goto ra
rc:
	pU = CM
	goto rd
re:
	if aH == kl {
		goto bV
	}
	if 1073741822 < uint32(gt) {
		goto bW
	}
	dJ = kl << 2
	if 2147483644 < uint32(dJ) {
		goto bW
	}
	if uint32(aH) < 8 {
		goto rj
	}
	if 1073741823 < uint32(aH) {
		goto bW
	}
	if uint32(pU<<2) < 2147483645 {
		goto rk
	}
bW:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn193(m, 4, dJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rl:
	m.StepsLeft = b - 1
	CR = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if CR != 0 {
		kn = CR
		goto dV
	}
	goto ac
rk:
	if dJ == 0 {
		goto rm
	}
	m.StepsLeft = b - 1
	CQ = Fn1064(m, km, dJ)
	a = m.M
	b = m.StepsLeft
	if CQ == 0 {
		goto ac
	}
	ko = CQ
	goto ab
rj:
	if dJ == 0 {
		goto rl
	}
	m.StepsLeft = b - 1
	CN = Fn1061(m, dJ)
	a = m.M
	b = m.StepsLeft
	if CN == 0 {
		goto ac
	}
	kn = CN
	goto dV
rm:
	CO = 0
	m.StepsLeft = b - 1
	CP = Fn10868(m, 4, CO)
	a = m.M
	b = m.StepsLeft
	if CP == CO {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, km)
	a = m.M
	b = m.StepsLeft
	ko = CP
	goto ab
rg:
	base.MemoryCopy(m, CL, km, CS)
	goto rh
ri:
	m.StepsLeft = b - 1
	Fn1062(m, km)
	a = m.M
	b = m.StepsLeft
	goto bV
py:
	CY = 8
	goto pz
pA:
	C0 = dK
	goto pB
pC:
	Zi = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dK) {
		goto rn
	}
	C1 = f4
ro:
	if 7 < uint32(dK) {
		goto rp
	}
	C2 = CX
rq:
	Df = CZ
	Dg = C1
	Dh = C2
	goto pO
rn:
	C1 = Zi
	goto ro
rp:
	C2 = E
	goto rq
ad:
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(b1))) = kq
	goto bM
dW:
	De = gx << 2
	if De == 0 {
		kt = ks
		goto ad
	}
	base.MemoryCopy(m, ks, C5, De)
	kt = ks
	goto ad
pN:
	Dc = gx << 2
	if Dc != 0 {
		goto rr
	}
rs:
	*(*int32)(unsafe.Add(a, uint32(b1))) = gx
	Dd = pW << 2
	if base.B2i32(1073741823 < uint32(aI))|base.B2i32(2147483645 <= uint32(Dd)) == 0 {
		goto rt
	}
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = Dd
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gv+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pJ:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pD:
	kp = Zk
	goto pE
pF:
	gw = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kp)) % 32))
	goto pG
pH:
	C4 = C3
	goto pI
pK:
	pW = C6
	goto pL
pM:
	if aI == kq {
		goto bM
	}
	if 1073741822 < uint32(gw) {
		goto bX
	}
	dL = kq << 2
	if 2147483644 < uint32(dL) {
		goto bX
	}
	if uint32(aI) < 8 {
		goto ru
	}
	if 1073741823 < uint32(aI) {
		goto bX
	}
	if uint32(pW<<2) < 2147483645 {
		goto rv
	}
bX:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn193(m, 4, dL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rw:
	m.StepsLeft = b - 1
	Db = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Db != 0 {
		ks = Db
		goto dW
	}
	goto ae
rv:
	if dL == 0 {
		goto rx
	}
	m.StepsLeft = b - 1
	Da = Fn1064(m, kr, dL)
	a = m.M
	b = m.StepsLeft
	if Da == 0 {
		goto ae
	}
	kt = Da
	goto ad
ru:
	if dL == 0 {
		goto rw
	}
	m.StepsLeft = b - 1
	C7 = Fn1061(m, dL)
	a = m.M
	b = m.StepsLeft
	if C7 == 0 {
		goto ae
	}
	ks = C7
	goto dW
rx:
	C8 = 0
	m.StepsLeft = b - 1
	C9 = Fn10868(m, 4, C8)
	a = m.M
	b = m.StepsLeft
	if C9 == C8 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, kr)
	a = m.M
	b = m.StepsLeft
	kt = C9
	goto ad
rr:
	base.MemoryCopy(m, C5, kr, Dc)
	goto rs
rt:
	m.StepsLeft = b - 1
	Fn1062(m, kr)
	a = m.M
	b = m.StepsLeft
	goto bM
pd:
	b2 = d + 112
	Zn = m.G0
	gy = Zn - 16
	m.G0 = gy
	Zo = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 7 < uint32(aJ) {
		goto ry
	}
	ku = aJ
rz:
	if ku == -1 {
		goto dX
	}
	if ku != 0 {
		goto rA
	}
	gz = 0
rB:
	if gz == -1 {
		goto dX
	}
	kv = gz + 1
	Di = 8
	if uint32(Di) <= uint32(aJ) {
		goto rC
	}
	Dj = 0
rD:
	gA = *(*int32)(unsafe.Add(a, uint32(b2+Dj)))
	if uint32(kv) < uint32(gA) {
		goto rE
	}
	Dk = d + 116
	kw = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	Dl = 7
	if uint32(aJ) <= uint32(Dl) {
		goto rF
	}
	pX = aJ
rG:
	if 7 <= uint32(gz) {
		goto rH
	}
	if 8 <= uint32(aJ) {
		goto rI
	}
bY:
	m.G0 = gy + 16
	Zp = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zq = *(*int32)(unsafe.Add(a, uint32(d)+116))
	pY = E
	Du = Zp
	Dv = Zq
	goto pe
af:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(b2))) = kv
	goto bY
dY:
	Dt = gA << 2
	if Dt == 0 {
		ky = kx
		goto af
	}
	base.MemoryCopy(m, kx, Dk, Dt)
	ky = kx
	goto af
rI:
	Dr = gA << 2
	if Dr != 0 {
		goto rJ
	}
rK:
	*(*int32)(unsafe.Add(a, uint32(b2))) = gA
	Ds = pX << 2
	if base.B2i32(1073741823 < uint32(aJ))|base.B2i32(2147483645 <= uint32(Ds)) == 0 {
		goto rL
	}
	*(*int32)(unsafe.Add(a, uint32(gy)+12)) = Ds
	*(*int32)(unsafe.Add(a, uint32(gy)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gy+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rE:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ry:
	ku = Zo
	goto rz
rA:
	gz = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ku)) % 32))
	goto rB
rC:
	Dj = Di
	goto rD
rF:
	pX = Dl
	goto rG
rH:
	if aJ == kv {
		goto bY
	}
	if 1073741822 < uint32(gz) {
		goto bZ
	}
	dM = kv << 2
	if 2147483644 < uint32(dM) {
		goto bZ
	}
	if uint32(aJ) < 8 {
		goto rM
	}
	if 1073741823 < uint32(aJ) {
		goto bZ
	}
	if uint32(pX<<2) < 2147483645 {
		goto rN
	}
bZ:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn193(m, 4, dM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rO:
	m.StepsLeft = b - 1
	Dq = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Dq != 0 {
		kx = Dq
		goto dY
	}
	goto ag
rN:
	if dM == 0 {
		goto rP
	}
	m.StepsLeft = b - 1
	Dp = Fn1064(m, kw, dM)
	a = m.M
	b = m.StepsLeft
	if Dp == 0 {
		goto ag
	}
	ky = Dp
	goto af
rM:
	if dM == 0 {
		goto rO
	}
	m.StepsLeft = b - 1
	Dm = Fn1061(m, dM)
	a = m.M
	b = m.StepsLeft
	if Dm == 0 {
		goto ag
	}
	kx = Dm
	goto dY
rP:
	Dn = 0
	m.StepsLeft = b - 1
	Do = Fn10868(m, 4, Dn)
	a = m.M
	b = m.StepsLeft
	if Do == Dn {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, kw)
	a = m.M
	b = m.StepsLeft
	ky = Do
	goto af
rJ:
	base.MemoryCopy(m, Dk, kw, Dr)
	goto rK
rL:
	m.StepsLeft = b - 1
	Fn1062(m, kw)
	a = m.M
	b = m.StepsLeft
	goto bY
pf:
	Dx = 8
	goto pg
ph:
	Dz = dN
	goto pi
pj:
	Zt = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dN) {
		goto rQ
	}
	DA = f4
rR:
	if 7 < uint32(dN) {
		goto rS
	}
	DB = Dw
rT:
	DO = Dy
	DP = DA
	DQ = DB
	goto pv
rQ:
	DA = Zt
	goto rR
rS:
	DB = E
	goto rT
ah:
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(b3))) = kA
	goto bL
dZ:
	DN = gD << 2
	if DN == 0 {
		kD = kC
		goto ah
	}
	base.MemoryCopy(m, kC, DE, DN)
	kD = kC
	goto ah
pu:
	DL = gD << 2
	if DL != 0 {
		goto rU
	}
rV:
	*(*int32)(unsafe.Add(a, uint32(b3))) = gD
	DM = pZ << 2
	if base.B2i32(1073741823 < uint32(aK))|base.B2i32(2147483645 <= uint32(DM)) == 0 {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = DM
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gB+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pq:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pk:
	kz = Zv
	goto pl
pm:
	gC = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kz)) % 32))
	goto pn
po:
	DD = DC
	goto pp
pr:
	pZ = DF
	goto ps
pt:
	if aK == kA {
		goto bL
	}
	if 1073741822 < uint32(gC) {
		goto b0
	}
	dO = kA << 2
	if 2147483644 < uint32(dO) {
		goto b0
	}
	if uint32(aK) < 8 {
		goto rX
	}
	if 1073741823 < uint32(aK) {
		goto b0
	}
	if uint32(pZ<<2) < 2147483645 {
		goto rY
	}
b0:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn193(m, 4, dO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rZ:
	m.StepsLeft = b - 1
	DK = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if DK != 0 {
		kC = DK
		goto dZ
	}
	goto ai
rY:
	if dO == 0 {
		goto r0
	}
	m.StepsLeft = b - 1
	DJ = Fn1064(m, kB, dO)
	a = m.M
	b = m.StepsLeft
	if DJ == 0 {
		goto ai
	}
	kD = DJ
	goto ah
rX:
	if dO == 0 {
		goto rZ
	}
	m.StepsLeft = b - 1
	DG = Fn1061(m, dO)
	a = m.M
	b = m.StepsLeft
	if DG == 0 {
		goto ai
	}
	kC = DG
	goto dZ
r0:
	DH = 0
	m.StepsLeft = b - 1
	DI = Fn10868(m, 4, DH)
	a = m.M
	b = m.StepsLeft
	if DI == DH {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, kB)
	a = m.M
	b = m.StepsLeft
	kD = DI
	goto ah
rU:
	base.MemoryCopy(m, DE, kB, DL)
	goto rV
rW:
	m.StepsLeft = b - 1
	Fn1062(m, kB)
	a = m.M
	b = m.StepsLeft
	goto bL
oU:
	b4 = d + 112
	Zy = m.G0
	gE = Zy - 16
	m.G0 = gE
	Zz = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 7 < uint32(aL) {
		goto r1
	}
	kE = aL
r2:
	if kE == -1 {
		goto d0
	}
	if kE != 0 {
		goto r3
	}
	gF = 0
r4:
	if gF == -1 {
		goto d0
	}
	kF = gF + 1
	DR = 8
	if uint32(DR) <= uint32(aL) {
		goto r5
	}
	DS = 0
r6:
	gG = *(*int32)(unsafe.Add(a, uint32(b4+DS)))
	if uint32(kF) < uint32(gG) {
		goto r7
	}
	DT = d + 116
	kG = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	DU = 7
	if uint32(aL) <= uint32(DU) {
		goto r8
	}
	p0 = aL
r9:
	if 7 <= uint32(gF) {
		goto sa
	}
	if 8 <= uint32(aL) {
		goto sb
	}
b1:
	m.G0 = gE + 16
	ZA = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZB = *(*int32)(unsafe.Add(a, uint32(d)+116))
	p1 = E
	D3 = ZA
	D4 = ZB
	goto oV
aj:
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = kI
	*(*int32)(unsafe.Add(a, uint32(b4))) = kF
	goto b1
d1:
	D2 = gG << 2
	if D2 == 0 {
		kI = kH
		goto aj
	}
	base.MemoryCopy(m, kH, DT, D2)
	kI = kH
	goto aj
sb:
	D0 = gG << 2
	if D0 != 0 {
		goto sc
	}
sd:
	*(*int32)(unsafe.Add(a, uint32(b4))) = gG
	D1 = p0 << 2
	if base.B2i32(1073741823 < uint32(aL))|base.B2i32(2147483645 <= uint32(D1)) == 0 {
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = D1
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gE+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r7:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r1:
	kE = Zz
	goto r2
r3:
	gF = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kE)) % 32))
	goto r4
r5:
	DS = DR
	goto r6
r8:
	p0 = DU
	goto r9
sa:
	if aL == kF {
		goto b1
	}
	if 1073741822 < uint32(gF) {
		goto b2
	}
	dP = kF << 2
	if 2147483644 < uint32(dP) {
		goto b2
	}
	if uint32(aL) < 8 {
		goto sf
	}
	if 1073741823 < uint32(aL) {
		goto b2
	}
	if uint32(p0<<2) < 2147483645 {
		goto sg
	}
b2:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn193(m, 4, dP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sh:
	m.StepsLeft = b - 1
	DZ = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if DZ != 0 {
		kH = DZ
		goto d1
	}
	goto ak
sg:
	if dP == 0 {
		goto si
	}
	m.StepsLeft = b - 1
	DY = Fn1064(m, kG, dP)
	a = m.M
	b = m.StepsLeft
	if DY == 0 {
		goto ak
	}
	kI = DY
	goto aj
sf:
	if dP == 0 {
		goto sh
	}
	m.StepsLeft = b - 1
	DV = Fn1061(m, dP)
	a = m.M
	b = m.StepsLeft
	if DV == 0 {
		goto ak
	}
	kH = DV
	goto d1
si:
	DW = 0
	m.StepsLeft = b - 1
	DX = Fn10868(m, 4, DW)
	a = m.M
	b = m.StepsLeft
	if DX == DW {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, kG)
	a = m.M
	b = m.StepsLeft
	kI = DX
	goto aj
sc:
	base.MemoryCopy(m, DT, kG, D0)
	goto sd
se:
	m.StepsLeft = b - 1
	Fn1062(m, kG)
	a = m.M
	b = m.StepsLeft
	goto b1
oW:
	D6 = 8
	goto oX
oY:
	D8 = dQ
	goto oZ
o0:
	ZE = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dQ) {
		goto sj
	}
	D9 = f4
sk:
	if 7 < uint32(dQ) {
		goto sl
	}
	Ea = D5
sm:
	En = D7
	Eo = D9
	Ep = Ea
	goto pc
sj:
	D9 = ZE
	goto sk
sl:
	Ea = E
	goto sm
al:
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = kN
	*(*int32)(unsafe.Add(a, uint32(b5))) = kK
	goto bK
d2:
	Em = gJ << 2
	if Em == 0 {
		kN = kM
		goto al
	}
	base.MemoryCopy(m, kM, Ed, Em)
	kN = kM
	goto al
pb:
	Ek = gJ << 2
	if Ek != 0 {
		goto sn
	}
so:
	*(*int32)(unsafe.Add(a, uint32(b5))) = gJ
	El = p2 << 2
	if base.B2i32(1073741823 < uint32(aM))|base.B2i32(2147483645 <= uint32(El)) == 0 {
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = El
	*(*int32)(unsafe.Add(a, uint32(gH)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gH+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o7:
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
o1:
	kJ = ZG
	goto o2
o3:
	gI = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kJ)) % 32))
	goto o4
o5:
	Ec = Eb
	goto o6
o8:
	p2 = Ee
	goto o9
pa:
	if aM == kK {
		goto bK
	}
	if 1073741822 < uint32(gI) {
		goto b3
	}
	dR = kK << 2
	if 2147483644 < uint32(dR) {
		goto b3
	}
	if uint32(aM) < 8 {
		goto sq
	}
	if 1073741823 < uint32(aM) {
		goto b3
	}
	if uint32(p2<<2) < 2147483645 {
		goto sr
	}
b3:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn193(m, 4, dR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ss:
	m.StepsLeft = b - 1
	Ej = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Ej != 0 {
		kM = Ej
		goto d2
	}
	goto am
sr:
	if dR == 0 {
		goto st
	}
	m.StepsLeft = b - 1
	Ei = Fn1064(m, kL, dR)
	a = m.M
	b = m.StepsLeft
	if Ei == 0 {
		goto am
	}
	kN = Ei
	goto al
sq:
	if dR == 0 {
		goto ss
	}
	m.StepsLeft = b - 1
	Ef = Fn1061(m, dR)
	a = m.M
	b = m.StepsLeft
	if Ef == 0 {
		goto am
	}
	kM = Ef
	goto d2
st:
	Eg = 0
	m.StepsLeft = b - 1
	Eh = Fn10868(m, 4, Eg)
	a = m.M
	b = m.StepsLeft
	if Eh == Eg {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, kL)
	a = m.M
	b = m.StepsLeft
	kN = Eh
	goto al
sn:
	base.MemoryCopy(m, Ed, kL, Ek)
	goto so
sp:
	m.StepsLeft = b - 1
	Fn1062(m, kL)
	a = m.M
	b = m.StepsLeft
	goto bK
oB:
	b6 = d + 112
	ZJ = m.G0
	gK = ZJ - 16
	m.G0 = gK
	ZK = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 7 < uint32(aN) {
		goto su
	}
	kO = aN
sv:
	if kO == -1 {
		goto d3
	}
	if kO != 0 {
		goto sw
	}
	gL = 0
sx:
	if gL == -1 {
		goto d3
	}
	kP = gL + 1
	Eq = 8
	if uint32(Eq) <= uint32(aN) {
		goto sy
	}
	Er = 0
sz:
	gM = *(*int32)(unsafe.Add(a, uint32(b6+Er)))
	if uint32(kP) < uint32(gM) {
		goto sA
	}
	Es = d + 116
	kQ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Et = 7
	if uint32(aN) <= uint32(Et) {
		goto sB
	}
	p3 = aN
sC:
	if 7 <= uint32(gL) {
		goto sD
	}
	if 8 <= uint32(aN) {
		goto sE
	}
b4:
	m.G0 = gK + 16
	ZL = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZM = *(*int32)(unsafe.Add(a, uint32(d)+116))
	p4 = E
	EC = ZL
	ED = ZM
	goto oC
an:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(b6))) = kP
	goto b4
d4:
	EB = gM << 2
	if EB == 0 {
		kS = kR
		goto an
	}
	base.MemoryCopy(m, kR, Es, EB)
	kS = kR
	goto an
sE:
	Ez = gM << 2
	if Ez != 0 {
		goto sF
	}
sG:
	*(*int32)(unsafe.Add(a, uint32(b6))) = gM
	EA = p3 << 2
	if base.B2i32(1073741823 < uint32(aN))|base.B2i32(2147483645 <= uint32(EA)) == 0 {
		goto sH
	}
	*(*int32)(unsafe.Add(a, uint32(gK)+12)) = EA
	*(*int32)(unsafe.Add(a, uint32(gK)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gK+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sA:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
su:
	kO = ZK
	goto sv
sw:
	gL = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kO)) % 32))
	goto sx
sy:
	Er = Eq
	goto sz
sB:
	p3 = Et
	goto sC
sD:
	if aN == kP {
		goto b4
	}
	if 1073741822 < uint32(gL) {
		goto b5
	}
	dS = kP << 2
	if 2147483644 < uint32(dS) {
		goto b5
	}
	if uint32(aN) < 8 {
		goto sI
	}
	if 1073741823 < uint32(aN) {
		goto b5
	}
	if uint32(p3<<2) < 2147483645 {
		goto sJ
	}
b5:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn193(m, 4, dS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sK:
	m.StepsLeft = b - 1
	Ey = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Ey != 0 {
		kR = Ey
		goto d4
	}
	goto ao
sJ:
	if dS == 0 {
		goto sL
	}
	m.StepsLeft = b - 1
	Ex = Fn1064(m, kQ, dS)
	a = m.M
	b = m.StepsLeft
	if Ex == 0 {
		goto ao
	}
	kS = Ex
	goto an
sI:
	if dS == 0 {
		goto sK
	}
	m.StepsLeft = b - 1
	Eu = Fn1061(m, dS)
	a = m.M
	b = m.StepsLeft
	if Eu == 0 {
		goto ao
	}
	kR = Eu
	goto d4
sL:
	Ev = 0
	m.StepsLeft = b - 1
	Ew = Fn10868(m, 4, Ev)
	a = m.M
	b = m.StepsLeft
	if Ew == Ev {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, kQ)
	a = m.M
	b = m.StepsLeft
	kS = Ew
	goto an
sF:
	base.MemoryCopy(m, Es, kQ, Ez)
	goto sG
sH:
	m.StepsLeft = b - 1
	Fn1062(m, kQ)
	a = m.M
	b = m.StepsLeft
	goto b4
oD:
	EF = 8
	goto oE
oF:
	EH = dT
	goto oG
oH:
	ZP = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dT) {
		goto sM
	}
	EI = f4
sN:
	if 7 < uint32(dT) {
		goto sO
	}
	EJ = EE
sP:
	EW = EG
	EX = EI
	EY = EJ
	goto oT
sM:
	EI = ZP
	goto sN
sO:
	EJ = E
	goto sP
ap:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = kX
	*(*int32)(unsafe.Add(a, uint32(b7))) = kU
	goto bJ
d5:
	EV = gP << 2
	if EV == 0 {
		kX = kW
		goto ap
	}
	base.MemoryCopy(m, kW, EM, EV)
	kX = kW
	goto ap
oS:
	ET = gP << 2
	if ET != 0 {
		goto sQ
	}
sR:
	*(*int32)(unsafe.Add(a, uint32(b7))) = gP
	EU = p5 << 2
	if base.B2i32(1073741823 < uint32(aO))|base.B2i32(2147483645 <= uint32(EU)) == 0 {
		goto sS
	}
	*(*int32)(unsafe.Add(a, uint32(gN)+12)) = EU
	*(*int32)(unsafe.Add(a, uint32(gN)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gN+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oO:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oI:
	kT = ZR
	goto oJ
oK:
	gO = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kT)) % 32))
	goto oL
oM:
	EL = EK
	goto oN
oP:
	p5 = EN
	goto oQ
oR:
	if aO == kU {
		goto bJ
	}
	if 1073741822 < uint32(gO) {
		goto b6
	}
	dU = kU << 2
	if 2147483644 < uint32(dU) {
		goto b6
	}
	if uint32(aO) < 8 {
		goto sT
	}
	if 1073741823 < uint32(aO) {
		goto b6
	}
	if uint32(p5<<2) < 2147483645 {
		goto sU
	}
b6:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn193(m, 4, dU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sV:
	m.StepsLeft = b - 1
	ES = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ES != 0 {
		kW = ES
		goto d5
	}
	goto aq
sU:
	if dU == 0 {
		goto sW
	}
	m.StepsLeft = b - 1
	ER = Fn1064(m, kV, dU)
	a = m.M
	b = m.StepsLeft
	if ER == 0 {
		goto aq
	}
	kX = ER
	goto ap
sT:
	if dU == 0 {
		goto sV
	}
	m.StepsLeft = b - 1
	EO = Fn1061(m, dU)
	a = m.M
	b = m.StepsLeft
	if EO == 0 {
		goto aq
	}
	kW = EO
	goto d5
sW:
	EP = 0
	m.StepsLeft = b - 1
	EQ = Fn10868(m, 4, EP)
	a = m.M
	b = m.StepsLeft
	if EQ == EP {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, kV)
	a = m.M
	b = m.StepsLeft
	kX = EQ
	goto ap
sQ:
	base.MemoryCopy(m, EM, kV, ET)
	goto sR
sS:
	m.StepsLeft = b - 1
	Fn1062(m, kV)
	a = m.M
	b = m.StepsLeft
	goto bJ
nW:
	EZ = ZV
	goto nX
mS:
	p8 = ZX
	goto mT
mU:
	E1 = ZZ
	goto mV
mX:
	b8 = p9 & 16777215
	if uint32(b8) <= 65535 {
		goto sX
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	Z4 = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	E3 = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	if uint32(b8) < uint32(E3) {
		goto sY
	}
	b9 = gQ - 2
u:
	if uint32(b9) < uint32(gQ) {
		goto sZ
	}
	Fh = bz
s0:
	aaa = *(*int32)(unsafe.Add(a, uint32(Fh)))
	qd = aaa
s1:
	if qd&1073741312 == 55296 {
		goto s2
	}
	Fi = 0
s3:
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Fi | b8
	goto mY
sX:
	Z0 = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	Z1 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Z2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z1+int32(uint32(b8)>>5)&524286))))
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z0+(Z2+p9&63)<<2)))
	qd = Z3
	goto s1
d6:
	b9 = Fg + b8&15
	goto u
s4:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sY:
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+44)))
	if Z5 != 0 {
		goto s5
	}
	E4 = 1020
s6:
	E5 = E4 + int32(uint32(b8)>>14)
	gR = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if uint32(gR) <= uint32(E5) {
		b9 = gQ - 1
		goto u
	}
	E6 = 1
	E7 = gQ - E6
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Z6 = int32(*(*uint16)(unsafe.Add(a, uint32(gS+E5<<(uint(E6)%32)))))
	E8 = Z6 + int32(uint32(b8)>>9)&31
	if uint32(gR) <= uint32(E8) {
		b9 = E7
		goto u
	}
	qa = int32(uint32(b8) >> 4)
	E9 = qa & 31
	Fa = int32(*(*int16)(unsafe.Add(a, uint32(gS+E8<<1))))
	Fb = Fa & 65535
	if 0 <= Fa {
		goto s7
	}
	Fd = gQ - 1
	qb = Fb&32767 + (qa&24 | int32(uint32(E9)>>3))
	if uint32(gR) <= uint32(qb) {
		b9 = Fd
		goto u
	}
	Fe = qa & 7
	Ff = Fe + qb + 1
	if uint32(gR) <= uint32(Ff) {
		b9 = Fd
		goto u
	}
	qc = 1
	Z8 = int32(*(*uint16)(unsafe.Add(a, uint32(gS+Ff<<(uint(qc)%32)))))
	Z9 = int32(*(*uint16)(unsafe.Add(a, uint32(gS+qb<<(uint(qc)%32)))))
	Fg = Z8 | Z9<<(uint(Fe<<(uint(qc)%32)+2)%32)&196608
	goto d6
s5:
	if uint32(E3) < 4097 {
		goto s4
	}
	E4 = 64
	goto s6
s7:
	Fc = Fb + E9
	if uint32(gR) <= uint32(Fc) {
		b9 = E7
		goto u
	}
	Z7 = int32(*(*uint16)(unsafe.Add(a, uint32(gS+Fc<<1))))
	Fg = Z7
	goto d6
sZ:
	Fh = Z4 + b9<<2
	goto s0
s2:
	Fi = qd << 24
	goto s3
mZ:
	ae = aab
	goto m0
m1:
	cU = Fl
	goto m2
m3:
	aad = m.G0
	qe = aad - 4096
	m.G0 = qe
	Fm = 2000000
	if uint32(Fm) <= uint32(ae) {
		goto s8
	}
	qf = ae
s9:
	qg = ae - int32(uint32(ae)>>1)
	if uint32(qg) < uint32(qf) {
		goto ta
	}
	k0 = qg
tb:
	if 1025 <= uint32(k0) {
		goto tc
	}
	m.StepsLeft = b - 1
	Fn418(m, cU, ae, qe, 1024, base.B2i32(uint32(ae) < 65))
	a = m.M
	b = m.StepsLeft
td:
	m.G0 = qe + 4096
	goto bD
te:
	m.StepsLeft = b - 1
	Fn191(m, 4, qh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s8:
	qf = Fm
	goto s9
ta:
	k0 = qf
	goto tb
tc:
	if 1073741823 < uint32(qg) {
		goto d7
	}
	qh = k0 << 2
	if 2147483645 <= uint32(qh) {
		goto d7
	}
	m.StepsLeft = b - 1
	qi = Fn1061(m, qh)
	a = m.M
	b = m.StepsLeft
	if qi == 0 {
		goto te
	}
	m.StepsLeft = b - 1
	Fn418(m, cU, ae, qi, k0, base.B2i32(uint32(ae) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, qi)
	a = m.M
	b = m.StepsLeft
	goto td
m4:
	Fn = Fl + 4
	goto m5
m7:
	qm = Fr
	qn = qj
	qo = gU
	Fs = qm
	k1 = qn
	Ft = qo
tf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Ft))) = Fs
	if k1 == cU {
		Fv = cU
		goto tg
	}
	qp = k1 - 4
	Fu = *(*int32)(unsafe.Add(a, uint32(qp)))
	if uint32(Fq) < uint32(int32(uint32(Fu)>>24)) {
		qm = Fu
		qn = qp
		qo = k1
		Fs = qm
		k1 = qn
		Ft = qo
		goto tf
	}
	Fv = qp + 4
tg:
	*(*int32)(unsafe.Add(a, uint32(Fv))) = Fo
	goto m8
th:
	agA = *(*int32)(unsafe.Add(a, uint32(S)))
	iZ = *(*int32)(unsafe.Add(a, uint32(W)))
	agB = base.B2i32(6 < uint32(iZ))
	if 6 < uint32(iZ) {
		goto ti
	}
	ur = iZ
tj:
	if ur != 0 {
		goto tk
	}
	Tq = 0
	agD = m.G0
	cE = agD - 32
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = Tq
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = Tq
	TR = 154618822656
	*(*int64)(unsafe.Add(a, uint32(cE)+24)) = base.I64_extend_i32_u(cE+8) | TR
	*(*int64)(unsafe.Add(a, uint32(cE)+16)) = base.I64_extend_i32_u(cE+12) | TR
	m.StepsLeft = b - 1
	Fn197(m, 8389145, cE+16, 21664020)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
na:
	sY = n
	sZ = c
	s0 = G
	V = e
	s1 = P
	eA = g
	hO = j
	s2 = o
	s3 = s
	s4 = t
	s5 = p
	s6 = u
	s7 = v
	s8 = C
	s9 = q
	ta = w
	tb = A
	tc = H
	td = N
	te = R
	us = (base.I64_extend_i32_u(I)-base.I64_extend_i32_u(I&255))<<32 | 83887360
	goto dE
bE:
	TO = base.I64_extend_i32_u(mC)
	sY = sE
	sZ = sF
	s0 = sG
	V = sH
	s1 = sI
	eA = sJ
	hO = sK
	s2 = sL
	s3 = sM
	s4 = sN
	s5 = sO
	s6 = sP
	s7 = sQ
	s8 = sR
	s9 = sS
	ta = sT
	tb = sU
	tc = sV
	td = sW
	te = sX
	us = base.I64_extend_i32_u(mC<<8&65280) | (TO<<32|TO<<16)&-281470698520576
	goto dE
tl:
	sE = n
	sF = c
	mC = aj
	sG = G
	sH = e
	sI = P
	sJ = g
	sK = j
	sL = o
	sM = a6
	sN = a7
	sO = p
	sP = u
	sQ = v
	sR = C
	sS = q
	sT = a8
	sU = a9
	sV = H
	sW = N
	sX = R
	goto bE
d:
	if 192 <= uint32(aj&255) {
		I = aj
		s = a6
		t = a7
		w = a8
		A = a9
		goto m9
	}
	goto tl
tm:
	sz = int32(uint32(I) >> 13)
	MV = 0
	MW = 1
	MX = -195323
	MY = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if uint32(MY) < uint32(sz) {
		sB = MV
		hN = MX
		sC = MW
		goto d8
	}
	MZ = MY - sz
	if uint32(MZ) < 2 {
		sB = MV
		hN = MX
		sC = MW
		goto d8
	}
	adp = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	sA = adp + sz<<1
	adq = int32(*(*uint16)(unsafe.Add(a, uint32(sA))))
	adr = int32(*(*uint16)(unsafe.Add(a, uint32(sA)+2)))
	sB = MZ - 2
	hN = adq<<16 | adr
	sC = sA + 4
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sB
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = sC
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 1
	M0 = c + 144
	mz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 65536 <= uint32(mz) {
		goto tn
	}
	M1 = mz
to:
	m.StepsLeft = b - 1
	Fn412(m, c+24, M0, M1)
	a = m.M
	b = m.StepsLeft
	M2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	adt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch adt - 1 {
	case 0:
		mA = hN
		goto d9
	case 1:
		sD = M2
		goto b7
	case 2:
		goto tp
	default:
		aj = hN
		a6 = s
		a7 = t
		a8 = w
		a9 = A
		goto d
	}
tq:
	JR = 0
	JS = 1
	JT = -195323
	JU = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	rt = int32(uint32(I) >> 13)
	if uint32(JU) < uint32(rt) {
		hF = JT
		hG = JR
		hH = JS
		goto ea
	}
	JV = JU - rt
	if uint32(JV) < 2 {
		hF = JT
		hG = JR
		hH = JS
		goto ea
	}
	aca = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	ru = aca + rt<<1
	acb = int32(*(*uint16)(unsafe.Add(a, uint32(ru))))
	acc = int32(*(*uint16)(unsafe.Add(a, uint32(ru)+2)))
	hF = acb<<16 | acc
	hG = JV - 2
	hH = ru + 4
ea:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hG
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hH
	JW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = JW
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 1
	JX = *(*int32)(unsafe.Add(a, uint32(c)+120))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	acd = base.B2i32(7 < uint32(eo))
	if 7 < uint32(eo) {
		goto tr
	}
	JY = eo
ts:
	if JY != 0 {
		goto tt
	}
	JZ = I & 512
tu:
	if JZ == 0 {
		goto tv
	}
	aj = hF
	a6 = s
	a7 = t
	a8 = w
	a9 = A
	goto d
tw:
	Jq = int32(uint32(I) >> 13)
	ab2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(Jq) < uint32(ab2) {
		goto tx
	}
	TN = -844424846244608
ty:
	hC = *(*int32)(unsafe.Add(a, uint32(j)))
	ab4 = base.B2i32(6 < uint32(hC))
	if 6 < uint32(hC) {
		goto tz
	}
	rp = j
tA:
	JD = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 6 < uint32(hC) {
		goto tB
	}
	JE = 6
tC:
	if JD != JE {
		goto tD
	}
	ab6 = m.G0
	hD = ab6 - 16
	m.G0 = hD
	rq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(a0) {
		goto tE
	}
	em = a0
tF:
	if em == -1 {
		goto eb
	}
	if em != 0 {
		goto tG
	}
	hE = 0
tH:
	if hE == -1 {
		goto eb
	}
	lP = hE + 1
	if uint32(lP) < uint32(em) {
		goto tI
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(e)))
	JG = 6
	if uint32(a0) <= uint32(JG) {
		goto tJ
	}
	rr = a0
tK:
	if 6 <= uint32(hE) {
		goto tL
	}
	if 7 <= uint32(a0) {
		goto tM
	}
b8:
	m.G0 = hD + 16
	ab7 = *(*int32)(unsafe.Add(a, uint32(g)))
	ab8 = *(*int32)(unsafe.Add(a, uint32(e)))
	rs = g
	JP = ab7
	JQ = ab8
tN:
	*(*int64)(unsafe.Add(a, uint32(JQ+JP<<3))) = TN
	ab9 = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ab9 + 1
	i = n
	f = c
	ch = G
	r = e
	k = P
	S = g
	W = j
	ak = o
	ci = s
	cj = t
	l = p
	x = u
	y = v
	z = C
	al = q
	ck = w
	am = A
	an = H
	ao = N
	T = R
	goto i
tO:
	rj = G + 1
	abU = base.I32_div_u_s(rj, int32(4572))
	Ja = 18
	Jb = base.I32_div_u_s(rj, Ja)
	abV = base.I32_rem_u_s(Jb&65535, int32(254))
	hz = *(*int32)(unsafe.Add(a, uint32(j)))
	abW = base.B2i32(6 < uint32(hz))
	if 6 < uint32(hz) {
		goto tP
	}
	rk = j
tQ:
	Jc = *(*int32)(unsafe.Add(a, uint32(rk)))
	if 6 < uint32(hz) {
		goto tR
	}
	Jd = 6
tS:
	if Jc != Jd {
		goto tT
	}
	abY = m.G0
	hA = abY - 16
	m.G0 = hA
	rl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aZ) {
		goto tU
	}
	ek = aZ
tV:
	if ek == -1 {
		goto ec
	}
	if ek != 0 {
		goto tW
	}
	hB = 0
tX:
	if hB == -1 {
		goto ec
	}
	lL = hB + 1
	if uint32(lL) < uint32(ek) {
		goto tY
	}
	lM = *(*int32)(unsafe.Add(a, uint32(e)))
	Jf = 6
	if uint32(aZ) <= uint32(Jf) {
		goto tZ
	}
	rm = aZ
t0:
	if 6 <= uint32(hB) {
		goto t1
	}
	if 7 <= uint32(aZ) {
		goto t2
	}
b9:
	m.G0 = hA + 16
	abZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ab0 = *(*int32)(unsafe.Add(a, uint32(e)))
	rn = g
	Jo = abZ
	Jp = ab0
t3:
	*(*int64)(unsafe.Add(a, uint32(Jp+Jo<<3))) = base.I64_extend_i32_u(abU<<16+(rj-Jb*Ja)*14+262146|(abV<<8+512)|-33554432)<<32 | 83887360
	ab1 = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = ab1 + 1
	i = n
	f = c
	ch = G
	r = e
	k = P
	S = g
	W = j
	ak = o
	ci = s
	cj = t
	l = p
	x = u
	y = v
	z = C
	al = q
	ck = w
	am = A
	an = H
	ao = N
	T = R
	goto i
ed:
	rd = IS
	IT = IR
t4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(rd)))
	re = eh & 255
	if 192 <= uint32(re) {
		goto t5
	}
	TM = base.I64_extend_i32_u(eh)
	ob = base.I64_extend_i32_u(eh<<8&65280) | (TM<<32|TM<<16)&-281470698520576
ca:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	abO = base.B2i32(6 < uint32(hw))
	if 6 < uint32(hw) {
		goto t6
	}
	rf = j
t7:
	IU = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 6 < uint32(hw) {
		goto t8
	}
	IV = 6
t9:
	if IU != IV {
		goto ua
	}
	abQ = m.G0
	hx = abQ - 16
	m.G0 = hx
	rg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aY) {
		goto ub
	}
	ei = aY
uc:
	if ei == -1 {
		goto ee
	}
	if ei != 0 {
		goto ud
	}
	hy = 0
ue:
	if hy == -1 {
		goto ee
	}
	lH = hy + 1
	if uint32(lH) < uint32(ei) {
		goto uf
	}
	lI = *(*int32)(unsafe.Add(a, uint32(e)))
	IX = 6
	if uint32(aY) <= uint32(IX) {
		goto ug
	}
	rh = aY
uh:
	if 6 <= uint32(hy) {
		goto ui
	}
	if 7 <= uint32(aY) {
		goto uj
	}
cb:
	m.G0 = hx + 16
	abR = *(*int32)(unsafe.Add(a, uint32(g)))
	abS = *(*int32)(unsafe.Add(a, uint32(e)))
	ri = g
	I6 = abR
	I7 = abS
uk:
	I8 = 4
	*(*int64)(unsafe.Add(a, uint32(I7+I6<<3))) = ob
	abT = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = abT + 1
	I9 = IT - I8
	if I9 != 0 {
		rd = rd + I8
		IT = I9
		goto t4
	}
	i = n
	f = c
	ch = G
	r = e
	k = P
	S = g
	W = j
	ak = o
	ci = s
	cj = t
	l = p
	x = u
	y = v
	z = C
	al = q
	ck = w
	am = A
	an = H
	ao = N
	T = R
	goto i
ul:
	rc = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	lG = int32(uint32(I) >> 13)
	abM = base.B2i32(uint32(rc) < uint32(gY+lG))
	if uint32(rc) < uint32(gY+lG) {
		goto um
	}
	IP = gY << 2
un:
	abN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(rc) < uint32(gY+lG) {
		goto uo
	}
	IQ = abN + lG<<2
up:
	IR = IP
	IS = IQ
	goto ed
uq:
	aas = int32(*(*uint8)(unsafe.Add(a, uint32(n)+200)))
	if aas == 0 {
		goto ur
	}
	aaw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+201)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	cW = c + 196
	cX = 8
	aax = int32(uint32(I)>>(uint(cX)%32)) & 15
	Ga = c + 200
	d3 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	aay = base.B2i32(uint32(cX) < uint32(d3))
	if uint32(cX) < uint32(d3) {
		goto us
	}
	Gb = cX
ut:
	Gc = *(*int32)(unsafe.Add(a, uint32(cW+Gb)))
	if uint32(cX) < uint32(d3) {
		goto uu
	}
	Gd = 8
uv:
	if Gc != Gd {
		goto uw
	}
	m.StepsLeft = b - 1
	Fn403(m, cW)
	a = m.M
	b = m.StepsLeft
	aaA = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aaB = *(*int32)(unsafe.Add(a, uint32(cW)))
	qA = Ga
	Gg = aaA
	Gh = aaB
ux:
	*(*uint8)(unsafe.Add(a, uint32(Gh+Gg))) = uint8(aax)
	aaC = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = aaC + 1
	aaD = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 7 < uint32(Gi) {
		goto uy
	}
	Gj = Gi
uz:
	if Gj == 0 {
		goto uA
	}
	qL = s
	qM = t
	qN = w
uB:
	G9 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aa7 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aa8 = base.B2i32(8 < uint32(hb))
	if 8 < uint32(hb) {
		goto uC
	}
	qO = hb
uD:
	if qO != 0 {
		goto uE
	}
uF:
	if uint32(hb) < 9 {
		i = n
		f = c
		ch = G
		r = e
		k = P
		S = g
		W = j
		ak = o
		ci = qL
		cj = qM
		l = p
		x = u
		y = v
		z = C
		al = q
		ck = qN
		am = A
		an = H
		ao = N
		T = R
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, G9)
	a = m.M
	b = m.StepsLeft
	i = n
	f = c
	ch = G
	r = e
	k = P
	S = g
	W = j
	ak = o
	ci = qL
	cj = qM
	l = p
	x = u
	y = v
	z = C
	al = q
	ck = qN
	am = A
	an = H
	ao = N
	T = R
	goto i
uG:
	FN = 8
	gZ = int32(uint32(I)>>(uint(FN)%32)) & 31
	if gZ != 0 {
		goto uH
	}
	FQ = FN
	FR = 22688712
uI:
	qv = FR
	FS = FQ
uJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agG = *(*int64)(unsafe.Add(a, uint32(qv)))
	g0 = *(*int32)(unsafe.Add(a, uint32(j)))
	aam = base.B2i32(6 < uint32(g0))
	if 6 < uint32(g0) {
		goto uK
	}
	qw = j
uL:
	FT = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 6 < uint32(g0) {
		goto uM
	}
	FU = 6
uN:
	if FT != FU {
		goto uO
	}
	aao = m.G0
	g1 = aao - 16
	m.G0 = g1
	qx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aR) {
		goto uP
	}
	d1 = aR
uQ:
	if d1 == -1 {
		goto ef
	}
	if d1 != 0 {
		goto uR
	}
	g2 = 0
uS:
	if g2 == -1 {
		goto ef
	}
	k7 = g2 + 1
	if uint32(k7) < uint32(d1) {
		goto uT
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(e)))
	FW = 6
	if uint32(aR) <= uint32(FW) {
		goto uU
	}
	qy = aR
uV:
	if 6 <= uint32(g2) {
		goto uW
	}
	if 7 <= uint32(aR) {
		goto uX
	}
cc:
	m.G0 = g1 + 16
	aap = *(*int32)(unsafe.Add(a, uint32(g)))
	aaq = *(*int32)(unsafe.Add(a, uint32(e)))
	qz = g
	F5 = aap
	F6 = aaq
uY:
	F7 = 8
	*(*int64)(unsafe.Add(a, uint32(F6+F5<<3))) = agG
	aar = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = aar + 1
	F8 = FS - F7
	if F8 != 0 {
		qv = qv + F7
		FS = F8
		goto uJ
	}
	i = n
	f = c
	ch = G
	r = e
	k = P
	S = g
	W = j
	ak = o
	ci = s
	cj = t
	l = p
	x = u
	y = v
	z = C
	al = q
	ck = w
	am = A
	an = H
	ao = N
	T = R
	goto i
uZ:
	gY = int32(uint32(I)>>8) & 31
	if gY != 0 {
		goto ul
	}
	IR = 4
	IS = 22688720
	goto ed
u0:
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	aae = base.B2i32(6 < uint32(gV))
	if 6 < uint32(gV) {
		goto u1
	}
	qq = j
u2:
	Fz = *(*int32)(unsafe.Add(a, uint32(qq)))
	if 6 < uint32(gV) {
		goto u3
	}
	FA = 6
u4:
	if Fz != FA {
		goto u5
	}
	aag = m.G0
	gW = aag - 16
	m.G0 = gW
	qr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aQ) {
		goto u6
	}
	dZ = aQ
u7:
	if dZ == -1 {
		goto eg
	}
	if dZ != 0 {
		goto u8
	}
	gX = 0
u9:
	if gX == -1 {
		goto eg
	}
	k2 = gX + 1
	if uint32(k2) < uint32(dZ) {
		goto va
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(e)))
	FC = 6
	if uint32(aQ) <= uint32(FC) {
		goto vb
	}
	qs = aQ
vc:
	if 6 <= uint32(gX) {
		goto vd
	}
	if 7 <= uint32(aQ) {
		goto ve
	}
cd:
	m.G0 = gW + 16
	aah = *(*int32)(unsafe.Add(a, uint32(g)))
	aai = *(*int32)(unsafe.Add(a, uint32(e)))
	qt = g
	FL = aah
	FM = aai
vf:
	*(*int64)(unsafe.Add(a, uint32(FM+FL<<3))) = -844424846244608
	aaj = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = aaj + 1
	i = n
	f = c
	ch = G
	r = e
	k = P
	S = g
	W = j
	ak = o
	ci = s
	cj = t
	l = p
	x = u
	y = v
	z = C
	al = q
	ck = w
	am = A
	an = H
	ao = N
	T = R
	goto i
nb:
	switch Fy - 5 {
	case 0:
		goto uZ
	case 1, 8:
		goto uG
	default:
		goto u0
	case 3:
		goto tm
	case 4:
		goto tq
	case 5:
		goto uq
	case 9:
		goto tw
	case 10:
		goto tO
	}
u1:
	qq = g
	goto u2
u3:
	FA = gV
	goto u4
u5:
	aaf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(gV) {
		goto vg
	}
	FB = e
vh:
	qt = qq
	FL = Fz
	FM = FB
	goto vf
vg:
	FB = aaf
	goto vh
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(e))) = k5
	goto cd
eh:
	FK = aQ << 3
	if FK == 0 {
		k5 = k4
		goto ar
	}
	base.MemoryCopy(m, k4, e, FK)
	k5 = k4
	goto ar
ve:
	FI = qr << 3
	if FI != 0 {
		goto vi
	}
vj:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qr
	FJ = qs << 3
	if base.B2i32(536870911 < uint32(aQ))|base.B2i32(2147483641 <= uint32(FJ)) == 0 {
		goto vk
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = FJ
	*(*int32)(unsafe.Add(a, uint32(gW)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gW+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
va:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u6:
	dZ = qr
	goto u7
u8:
	gX = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dZ)) % 32))
	goto u9
vb:
	qs = FC
	goto vc
vd:
	if aQ == k2 {
		goto cd
	}
	if 536870910 < uint32(gX) {
		goto ce
	}
	d0 = k2 << 3
	if 2147483640 < uint32(d0) {
		goto ce
	}
	if uint32(aQ) < 7 {
		goto vl
	}
	if 536870911 < uint32(aQ) {
		goto ce
	}
	if uint32(qs<<3) < 2147483641 {
		goto vm
	}
ce:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn193(m, 8, d0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vn:
	m.StepsLeft = b - 1
	FH = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if FH != 0 {
		k4 = FH
		goto eh
	}
	goto as
vm:
	if d0 == 0 {
		goto vo
	}
	m.StepsLeft = b - 1
	FG = Fn1064(m, k3, d0)
	a = m.M
	b = m.StepsLeft
	if FG == 0 {
		goto as
	}
	k5 = FG
	goto ar
vl:
	if d0 == 0 {
		goto vn
	}
	m.StepsLeft = b - 1
	FD = Fn1061(m, d0)
	a = m.M
	b = m.StepsLeft
	if FD == 0 {
		goto as
	}
	k4 = FD
	goto eh
vo:
	FE = 0
	m.StepsLeft = b - 1
	FF = Fn10868(m, 8, FE)
	a = m.M
	b = m.StepsLeft
	if FF == FE {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, k3)
	a = m.M
	b = m.StepsLeft
	k5 = FF
	goto ar
vi:
	base.MemoryCopy(m, e, k3, FI)
	goto vj
vk:
	m.StepsLeft = b - 1
	Fn1062(m, k3)
	a = m.M
	b = m.StepsLeft
	goto cd
uH:
	qu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k6 = int32(uint32(I) >> 13)
	aak = base.B2i32(uint32(qu) < uint32(gZ+k6))
	if uint32(qu) < uint32(gZ+k6) {
		goto vp
	}
	FO = gZ << 3
vq:
	aal = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(qu) < uint32(gZ+k6) {
		goto vr
	}
	FP = aal + k6<<3
vs:
	FQ = FO
	FR = FP
	goto uI
vp:
	FO = 8
	goto vq
vr:
	FP = 22688712
	goto vs
uK:
	qw = g
	goto uL
uM:
	FU = g0
	goto uN
uO:
	aan = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(g0) {
		goto vt
	}
	FV = e
vu:
	qz = qw
	F5 = FT
	F6 = FV
	goto uY
vt:
	FV = aan
	goto vu
at:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k7
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(e))) = la
	goto cc
ei:
	F4 = aR << 3
	if F4 == 0 {
		la = k9
		goto at
	}
	base.MemoryCopy(m, k9, e, F4)
	la = k9
	goto at
uX:
	F2 = qx << 3
	if F2 != 0 {
		goto vv
	}
vw:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qx
	F3 = qy << 3
	if base.B2i32(536870911 < uint32(aR))|base.B2i32(2147483641 <= uint32(F3)) == 0 {
		goto vx
	}
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = F3
	*(*int32)(unsafe.Add(a, uint32(g1)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, g1+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uT:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uP:
	d1 = qx
	goto uQ
uR:
	g2 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(d1)) % 32))
	goto uS
uU:
	qy = FW
	goto uV
uW:
	if aR == k7 {
		goto cc
	}
	if 536870910 < uint32(g2) {
		goto cf
	}
	d2 = k7 << 3
	if 2147483640 < uint32(d2) {
		goto cf
	}
	if uint32(aR) < 7 {
		goto vy
	}
	if 536870911 < uint32(aR) {
		goto cf
	}
	if uint32(qy<<3) < 2147483641 {
		goto vz
	}
cf:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn193(m, 8, d2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vA:
	m.StepsLeft = b - 1
	F1 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if F1 != 0 {
		k9 = F1
		goto ei
	}
	goto au
vz:
	if d2 == 0 {
		goto vB
	}
	m.StepsLeft = b - 1
	F0 = Fn1064(m, k8, d2)
	a = m.M
	b = m.StepsLeft
	if F0 == 0 {
		goto au
	}
	la = F0
	goto at
vy:
	if d2 == 0 {
		goto vA
	}
	m.StepsLeft = b - 1
	FX = Fn1061(m, d2)
	a = m.M
	b = m.StepsLeft
	if FX == 0 {
		goto au
	}
	k9 = FX
	goto ei
vB:
	FY = 0
	m.StepsLeft = b - 1
	FZ = Fn10868(m, 8, FY)
	a = m.M
	b = m.StepsLeft
	if FZ == FY {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, k8)
	a = m.M
	b = m.StepsLeft
	la = FZ
	goto at
vv:
	base.MemoryCopy(m, e, k8, F2)
	goto vw
vx:
	m.StepsLeft = b - 1
	Fn1062(m, k8)
	a = m.M
	b = m.StepsLeft
	goto cc
ur:
	F9 = int32(uint32(I) >> 13)
	aat = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if !(uint32(aat) <= uint32(F9)) {
		aau = *(*int32)(unsafe.Add(a, uint32(Q)+12))
		aav = *(*int32)(unsafe.Add(a, uint32(aau+F9<<2)))
		aj = aav
		a6 = s
		a7 = t
		a8 = w
		a9 = A
		goto d
	}
	sE = n
	sF = c
	mC = -195323
	sG = G
	sH = e
	sI = P
	sJ = g
	sK = j
	sL = o
	sM = s
	sN = t
	sO = p
	sP = u
	sQ = v
	sR = C
	sS = q
	sT = w
	sU = A
	sV = H
	sW = N
	sX = R
	goto bE
us:
	Gb = 4
	goto ut
uu:
	Gd = d3
	goto uv
uw:
	if uint32(cX) < uint32(d3) {
		goto vC
	}
	Ge = c + 204
vD:
	aaz = *(*int32)(unsafe.Add(a, uint32(cW)))
	if uint32(cX) < uint32(d3) {
		goto vE
	}
	Gf = cW
vF:
	qA = Ge
	Gg = Gc
	Gh = Gf
	goto ux
vC:
	Ge = Ga
	goto vD
vE:
	Gf = aaz
	goto vF
uy:
	Gj = aaD
	goto uz
uA:
	m.StepsLeft = b - 1
	Fn410(m, n)
	a = m.M
	b = m.StepsLeft
	Gk = s
	g3 = t
vG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn411(m, c+144, n, g3)
	a = m.M
	b = m.StepsLeft
	aaE = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aaE != 1 {
		G8 = g3
		goto vH
	}
	qB = *(*int32)(unsafe.Add(a, uint32(n)+104))
	Gl = *(*int32)(unsafe.Add(a, uint32(c)+148))
	af = Gl & 16777215
	if uint32(af) <= 4095 {
		goto vI
	}
	cY = qB + 36
	g4 = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	aaM = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	Gq = *(*int32)(unsafe.Add(a, uint32(cY)+28))
	if uint32(af) < uint32(Gq) {
		goto vJ
	}
	ca = g4 - 2
v:
	if uint32(ca) < uint32(g4) {
		goto vK
	}
	GE = cY
vL:
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	if GF != 192 {
		d4 = GF
		goto cg
	}
	aaS = *(*int32)(unsafe.Add(a, uint32(n)+100))
	cZ = aaS + 36
	g7 = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	aaT = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	GG = *(*int32)(unsafe.Add(a, uint32(cZ)+28))
	if uint32(af) < uint32(GG) {
		goto vM
	}
	cb = g7 - 2
w:
	if uint32(cb) < uint32(g7) {
		goto vN
	}
	GU = cZ
vO:
	aaZ = *(*int32)(unsafe.Add(a, uint32(GU)))
	d4 = aaZ
cg:
	if base.B2i32(d4&15 != 10)|base.B2i32(uint32(d4&255) < 192) == 0 {
		goto vP
	}
	G8 = g3 + 1
vH:
	qL = Gk
	qM = G8
	qN = 1
	goto uB
vI:
	aaF = *(*int32)(unsafe.Add(a, uint32(qB)+52))
	Gm = Gl & 63
	Gn = int32(uint32(af)>>6) << 1
	aaG = *(*int32)(unsafe.Add(a, uint32(qB)+40))
	aaH = int32(*(*uint16)(unsafe.Add(a, uint32(Gn+aaG))))
	Go = *(*int32)(unsafe.Add(a, uint32(aaF+(Gm+aaH)<<2)))
	if Go != 192 {
		d4 = Go
		goto cg
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(n)+100))
	aaI = *(*int32)(unsafe.Add(a, uint32(Gp)+52))
	aaJ = *(*int32)(unsafe.Add(a, uint32(Gp)+40))
	aaK = int32(*(*uint16)(unsafe.Add(a, uint32(aaJ+Gn))))
	aaL = *(*int32)(unsafe.Add(a, uint32(aaI+(Gm+aaK)<<2)))
	d4 = aaL
	goto cg
ej:
	ca = GD + af&15
	goto v
vQ:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vJ:
	aaN = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+44)))
	if aaN != 0 {
		goto vR
	}
	Gr = 1020
vS:
	Gs = Gr + int32(uint32(af)>>14)
	g5 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if uint32(g5) <= uint32(Gs) {
		ca = g4 - 1
		goto v
	}
	Gt = 1
	Gu = g4 - Gt
	g6 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aaO = int32(*(*uint16)(unsafe.Add(a, uint32(g6+Gs<<(uint(Gt)%32)))))
	Gv = aaO + int32(uint32(af)>>9)&31
	if uint32(g5) <= uint32(Gv) {
		ca = Gu
		goto v
	}
	qC = int32(uint32(af) >> 4)
	Gw = qC & 31
	Gx = int32(*(*int16)(unsafe.Add(a, uint32(g6+Gv<<1))))
	Gy = Gx & 65535
	if 0 <= Gx {
		goto vT
	}
	GA = g4 - 1
	qD = Gy&32767 + (qC&24 | int32(uint32(Gw)>>3))
	if uint32(g5) <= uint32(qD) {
		ca = GA
		goto v
	}
	GB = qC & 7
	GC = GB + qD + 1
	if uint32(g5) <= uint32(GC) {
		ca = GA
		goto v
	}
	qE = 1
	aaQ = int32(*(*uint16)(unsafe.Add(a, uint32(g6+GC<<(uint(qE)%32)))))
	aaR = int32(*(*uint16)(unsafe.Add(a, uint32(g6+qD<<(uint(qE)%32)))))
	GD = aaQ | aaR<<(uint(GB<<(uint(qE)%32)+2)%32)&196608
	goto ej
vR:
	if uint32(Gq) < 4097 {
		goto vQ
	}
	Gr = 64
	goto vS
vT:
	Gz = Gy + Gw
	if uint32(g5) <= uint32(Gz) {
		ca = Gu
		goto v
	}
	aaP = int32(*(*uint16)(unsafe.Add(a, uint32(g6+Gz<<1))))
	GD = aaP
	goto ej
vK:
	GE = aaM + ca<<2
	goto vL
ek:
	cb = GT + af&15
	goto w
vU:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vM:
	aaU = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+44)))
	if aaU != 0 {
		goto vV
	}
	GH = 1020
vW:
	GI = GH + int32(uint32(af)>>14)
	g8 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if uint32(g8) <= uint32(GI) {
		cb = g7 - 1
		goto w
	}
	GJ = 1
	GK = g7 - GJ
	g9 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aaV = int32(*(*uint16)(unsafe.Add(a, uint32(g9+GI<<(uint(GJ)%32)))))
	GL = aaV + int32(uint32(af)>>9)&31
	if uint32(g8) <= uint32(GL) {
		cb = GK
		goto w
	}
	qF = int32(uint32(af) >> 4)
	GM = qF & 31
	GN = int32(*(*int16)(unsafe.Add(a, uint32(g9+GL<<1))))
	GO = GN & 65535
	if 0 <= GN {
		goto vX
	}
	GQ = g7 - 1
	qG = GO&32767 + (qF&24 | int32(uint32(GM)>>3))
	if uint32(g8) <= uint32(qG) {
		cb = GQ
		goto w
	}
	GR = qF & 7
	GS = GR + qG + 1
	if uint32(g8) <= uint32(GS) {
		cb = GQ
		goto w
	}
	qH = 1
	aaX = int32(*(*uint16)(unsafe.Add(a, uint32(g9+GS<<(uint(qH)%32)))))
	aaY = int32(*(*uint16)(unsafe.Add(a, uint32(g9+qG<<(uint(qH)%32)))))
	GT = aaX | aaY<<(uint(GR<<(uint(qH)%32)+2)%32)&196608
	goto ek
vV:
	if uint32(GG) < 4097 {
		goto vU
	}
	GH = 64
	goto vW
vX:
	GP = GO + GM
	if uint32(g8) <= uint32(GP) {
		cb = GK
		goto w
	}
	aaW = int32(*(*uint16)(unsafe.Add(a, uint32(g9+GP<<1))))
	GT = aaW
	goto ek
vN:
	GU = aaT + cb<<2
	goto vO
vP:
	c0 = 8
	aa0 = int32(uint32(d4)>>(uint(c0)%32)) & 15
	GV = c + 196
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aa1 = base.B2i32(uint32(c0) < uint32(d5))
	if uint32(c0) < uint32(d5) {
		goto vY
	}
	GW = c0
vZ:
	GX = *(*int32)(unsafe.Add(a, uint32(GV+GW)))
	if uint32(c0) < uint32(d5) {
		goto v0
	}
	GY = 8
v1:
	if GX != GY {
		goto v2
	}
	bA = c + 196
	aa3 = m.G0
	ha = aa3 - 16
	m.G0 = ha
	lb = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if 8 < uint32(bB) {
		goto v3
	}
	d6 = bB
v4:
	if d6 == -1 {
		goto el
	}
	if d6 != 0 {
		goto v5
	}
	lc = 0
v6:
	if lc == -1 {
		goto el
	}
	c1 = lc + 1
	if uint32(c1) < uint32(d6) {
		goto v7
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bA)))
	G2 = 8
	if uint32(bB) <= uint32(G2) {
		goto v8
	}
	ld = bB
v9:
	if 8 <= uint32(lc) {
		goto wa
	}
	if 9 <= uint32(bB) {
		goto wb
	}
ch:
	m.G0 = ha + 16
	aa4 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aa5 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	qK = H
	G4 = aa4
	G5 = aa5
wc:
	*(*uint8)(unsafe.Add(a, uint32(G5+G4))) = uint8(aa0)
	aa6 = *(*int32)(unsafe.Add(a, uint32(qK)))
	G6 = 1
	*(*int32)(unsafe.Add(a, uint32(qK))) = aa6 + G6
	G7 = g3 + G6
	Gk = G7
	g3 = G7
	goto vG
vY:
	GW = 4
	goto vZ
v0:
	GY = d5
	goto v1
v2:
	if uint32(c0) < uint32(d5) {
		goto wd
	}
	GZ = N
we:
	aa2 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(c0) < uint32(d5) {
		goto wf
	}
	G1 = GV
wg:
	qK = GZ
	G4 = GX
	G5 = G1
	goto wc
wd:
	GZ = H
	goto we
wf:
	G1 = aa2
	goto wg
ci:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(bA))) = qJ
	goto ch
wh:
	if bB == 0 {
		qJ = le
		goto ci
	}
	base.MemoryCopy(m, le, bA, bB)
	qJ = le
	goto ci
wb:
	if lb != 0 {
		goto wi
	}
wj:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = lb
	if 0 <= ld {
		goto wk
	}
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = ld
	*(*int32)(unsafe.Add(a, uint32(ha)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ha+8, 22688760, 25336000)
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
el:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v3:
	d6 = lb
	goto v4
v5:
	lc = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(d6)) % 32))
	goto v6
v8:
	ld = G2
	goto v9
wa:
	if bB == c1 {
		goto ch
	}
	if c1 < 0 {
		goto em
	}
	if 9 <= uint32(bB) {
		goto wl
	}
	m.StepsLeft = b - 1
	le = Fn1061(m, c1)
	a = m.M
	b = m.StepsLeft
	if le != 0 {
		goto wh
	}
wm:
	m.StepsLeft = b - 1
	Fn193(m, 1, c1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
em:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wl:
	if ld < 0 {
		goto em
	}
	m.StepsLeft = b - 1
	G3 = Fn1064(m, qI, c1)
	a = m.M
	b = m.StepsLeft
	if G3 == 0 {
		goto wm
	}
	qJ = G3
	goto ci
wi:
	base.MemoryCopy(m, bA, qI, lb)
	goto wj
wk:
	m.StepsLeft = b - 1
	Fn1062(m, qI)
	a = m.M
	b = m.StepsLeft
	goto ch
uC:
	qO = aa7
	goto uD
uE:
	hc = aaw << 24
	if 8 < uint32(hb) {
		goto wn
	}
	Ha = c + 196
wo:
	lf = qO
	hd = Ha
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa9 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if aa9 != 0 {
		goto wp
	}
	qP = 1
	Hb = lf - qP
	if Hb != 0 {
		lf = Hb
		hd = hd + qP
		goto en
	}
	aS = 8637602
	c2 = qP
wq:
	aba = base.B2i32(253 < uint32(c2))
	if 253 < uint32(c2) {
		goto wr
	}
	ai = c2
ws:
	if 8 <= uint32(ai) {
		goto eo
	}
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ai != 1 {
		goto wt
	}
	he = Hc
wu:
	if 74 <= uint32(he) {
		goto wv
	}
	hg = *(*int32)(unsafe.Add(a, uint32(j)))
	abg = base.B2i32(6 < uint32(hg))
	if 6 < uint32(hg) {
		goto ww
	}
	qU = j
wx:
	Hn = *(*int32)(unsafe.Add(a, uint32(qU)))
	if 6 < uint32(hg) {
		goto wy
	}
	Ho = 6
wz:
	if Hn != Ho {
		goto wA
	}
	abi = m.G0
	hh = abi - 16
	m.G0 = hh
	qV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aT) {
		goto wB
	}
	d7 = aT
wC:
	if d7 == -1 {
		goto ep
	}
	if d7 != 0 {
		goto wD
	}
	hi = 0
wE:
	if hi == -1 {
		goto ep
	}
	lh = hi + 1
	if uint32(lh) < uint32(d7) {
		goto wF
	}
	li = *(*int32)(unsafe.Add(a, uint32(e)))
	Hq = 6
	if uint32(aT) <= uint32(Hq) {
		goto wG
	}
	qW = aT
wH:
	if 6 <= uint32(hi) {
		goto wI
	}
	if 7 <= uint32(aT) {
		goto wJ
	}
cj:
	m.G0 = hh + 16
	abj = *(*int32)(unsafe.Add(a, uint32(g)))
	abk = *(*int32)(unsafe.Add(a, uint32(e)))
	Hz = g
	HA = abj
	HB = abk
wK:
	hv = Hz
	lE = HA
	oa = base.I64_extend_i32_u(he<<16+(hc|131072))<<32 | 83887360
	lF = HB
ck:
	*(*int64)(unsafe.Add(a, uint32(lF+lE<<3))) = oa
	if 253 < uint32(c2) {
		goto wL
	}
	IO = 1
wM:
	abL = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = abL + 1
	if 255 <= uint32(c2) {
		lf = c2 - 254
		hd = IO
		goto en
	}
	goto uF
wn:
	Ha = G9
	goto wo
wp:
	aS = hd
	c2 = lf
	goto wq
eo:
	H4 = 1
	H5 = (ai&H4+int32(uint32(ai)>>(uint(H4)%32)))<<16 + 8388608 | hc
	c3 = ai - 2
wN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H6 = c3 + 1
	if uint32(ai) <= uint32(H6) {
		goto wO
	}
	H7 = c3 + aS
	abt = int32(*(*uint8)(unsafe.Add(a, uint32(H7+1))))
	if abt == 0 {
		goto wP
	}
wQ:
	H8 = c3 + 2
	lt = aS + H8
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if H8&1 == 0 {
		goto wR
	}
	Ia = H9
	lu = aS + 1
wS:
	Ib = 1
	Ic = Ia << (uint(Ib) % 32)
	Id = 8
	if base.B2i32(lu == lt)|base.B2i32(lu+Ib == lt) == 0 {
		goto wT
	}
	Iw = Id
	Ix = Ic
	Iy = H5
wU:
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	abG = base.B2i32(6 < uint32(hs))
	if 6 < uint32(hs) {
		goto wV
	}
	q9 = j
wW:
	Iz = *(*int32)(unsafe.Add(a, uint32(q9)))
	if 6 < uint32(hs) {
		goto wX
	}
	IA = 6
wY:
	if Iz != IA {
		goto wZ
	}
	abI = m.G0
	ht = abI - 16
	m.G0 = ht
	ra = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aX) {
		goto w0
	}
	ef = aX
w1:
	if ef == -1 {
		goto eq
	}
	if ef != 0 {
		goto w2
	}
	hu = 0
w3:
	if hu == -1 {
		goto eq
	}
	lA = hu + 1
	if uint32(lA) < uint32(ef) {
		goto w4
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e)))
	IC = 6
	if uint32(aX) <= uint32(IC) {
		goto w5
	}
	rb = aX
w6:
	if 6 <= uint32(hu) {
		goto w7
	}
	if 7 <= uint32(aX) {
		goto w8
	}
cl:
	m.G0 = ht + 16
	abJ = *(*int32)(unsafe.Add(a, uint32(g)))
	abK = *(*int32)(unsafe.Add(a, uint32(e)))
	IL = g
	IM = abJ
	IN = abK
w9:
	hv = IL
	lE = IM
	oa = base.I64_extend_i32_u(int32(int64((Ix+10)<<(uint(Iw)%32))|int64(Iy)))<<32 | 83887360
	lF = IN
	goto ck
wr:
	ai = 254
	goto ws
wt:
	Hd = 1
	qQ = aS + Hd
	He = Hc
	Hf = (ai - Hd) & 7
xa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abb = int32(*(*uint8)(unsafe.Add(a, uint32(qQ))))
	Hg = abb + He*10
	Hh = 1
	Hi = Hf - Hh
	if Hi != 0 {
		qQ = qQ + Hh
		He = Hg
		Hf = Hi
		goto xa
	}
	he = Hg
	goto wu
er:
	hv = H1
	lE = H2
	oa = base.I64_extend_i32_u(lg-Hj*qS+abc<<16+7602178|(abd<<8+512)|hc)<<32 | 83887360
	lF = H3
	goto ck
xb:
	abq = m.G0
	hm = abq - 16
	m.G0 = hm
	q0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aV) {
		goto xc
	}
	eb = aV
xd:
	if eb == -1 {
		goto es
	}
	if eb != 0 {
		goto xe
	}
	hn = 0
xf:
	if hn == -1 {
		goto es
	}
	lp = hn + 1
	if uint32(lp) < uint32(eb) {
		goto xg
	}
	lq = *(*int32)(unsafe.Add(a, uint32(e)))
	HS = 6
	if uint32(aV) <= uint32(HS) {
		goto xh
	}
	q1 = aV
xi:
	if 6 <= uint32(hn) {
		goto xj
	}
	if 7 <= uint32(aV) {
		goto xk
	}
cm:
	m.G0 = hm + 16
	abr = *(*int32)(unsafe.Add(a, uint32(g)))
	abs = *(*int32)(unsafe.Add(a, uint32(e)))
	H1 = g
	H2 = abr
	H3 = abs
	goto er
xl:
	HC = base.I32_div_u_s(qR&65535, int32(254))
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	abl = base.B2i32(6 < uint32(hj))
	if 6 < uint32(hj) {
		goto xm
	}
	qX = j
xn:
	HD = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 6 < uint32(hj) {
		goto xo
	}
	HE = 6
xp:
	if HD != HE {
		goto xq
	}
	abn = m.G0
	hk = abn - 16
	m.G0 = hk
	qY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aU) {
		goto xr
	}
	d9 = aU
xs:
	if d9 == -1 {
		goto et
	}
	if d9 != 0 {
		goto xt
	}
	hl = 0
xu:
	if hl == -1 {
		goto et
	}
	ll = hl + 1
	if uint32(ll) < uint32(d9) {
		goto xv
	}
	lm = *(*int32)(unsafe.Add(a, uint32(e)))
	HG = 6
	if uint32(aU) <= uint32(HG) {
		goto xw
	}
	qZ = aU
xx:
	if 6 <= uint32(hl) {
		goto xy
	}
	if 7 <= uint32(aU) {
		goto xz
	}
cn:
	m.G0 = hk + 16
	abo = *(*int32)(unsafe.Add(a, uint32(g)))
	abp = *(*int32)(unsafe.Add(a, uint32(e)))
	HP = g
	HQ = abo
	HR = abp
xA:
	hv = HP
	lE = HQ
	oa = base.I64_extend_i32_u((qR+HC<<1)<<8&65280+512|(HC<<16+4980736)|hc)<<32 | 83887360
	lF = HR
	goto ck
wv:
	qR = he - 74
	if uint32(qR) < 10160 {
		goto xl
	}
	lg = he - 10234
	if 1032256 <= uint32(lg) {
		goto eo
	}
	qS = 254
	Hj = base.I32_div_u_s(lg, qS)
	abc = base.I32_div_u_s(lg, int32(64516))
	abd = base.I32_rem_u_s(Hj&65535, qS)
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	abe = base.B2i32(6 < uint32(hf))
	if 6 < uint32(hf) {
		goto xB
	}
	qT = j
xC:
	Hk = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 6 < uint32(hf) {
		goto xD
	}
	Hl = 6
xE:
	if Hk == Hl {
		goto xb
	}
	abf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hf) {
		goto xF
	}
	Hm = e
xG:
	H1 = qT
	H2 = Hk
	H3 = Hm
	goto er
xB:
	qT = g
	goto xC
xD:
	Hl = hf
	goto xE
xF:
	Hm = abf
	goto xG
ww:
	qU = g
	goto wx
wy:
	Ho = hg
	goto wz
wA:
	abh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hg) {
		goto xH
	}
	Hp = e
xI:
	Hz = qU
	HA = Hn
	HB = Hp
	goto wK
xH:
	Hp = abh
	goto xI
av:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lh
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(e))) = lk
	goto cj
eu:
	Hy = aT << 3
	if Hy == 0 {
		lk = lj
		goto av
	}
	base.MemoryCopy(m, lj, e, Hy)
	lk = lj
	goto av
wJ:
	Hw = qV << 3
	if Hw != 0 {
		goto xJ
	}
xK:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qV
	Hx = qW << 3
	if base.B2i32(536870911 < uint32(aT))|base.B2i32(2147483641 <= uint32(Hx)) == 0 {
		goto xL
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = Hx
	*(*int32)(unsafe.Add(a, uint32(hh)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hh+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wF:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wB:
	d7 = qV
	goto wC
wD:
	hi = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(d7)) % 32))
	goto wE
wG:
	qW = Hq
	goto wH
wI:
	if aT == lh {
		goto cj
	}
	if 536870910 < uint32(hi) {
		goto co
	}
	d8 = lh << 3
	if 2147483640 < uint32(d8) {
		goto co
	}
	if uint32(aT) < 7 {
		goto xM
	}
	if 536870911 < uint32(aT) {
		goto co
	}
	if uint32(qW<<3) < 2147483641 {
		goto xN
	}
co:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn193(m, 8, d8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xO:
	m.StepsLeft = b - 1
	Hv = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Hv != 0 {
		lj = Hv
		goto eu
	}
	goto aw
xN:
	if d8 == 0 {
		goto xP
	}
	m.StepsLeft = b - 1
	Hu = Fn1064(m, li, d8)
	a = m.M
	b = m.StepsLeft
	if Hu == 0 {
		goto aw
	}
	lk = Hu
	goto av
xM:
	if d8 == 0 {
		goto xO
	}
	m.StepsLeft = b - 1
	Hr = Fn1061(m, d8)
	a = m.M
	b = m.StepsLeft
	if Hr == 0 {
		goto aw
	}
	lj = Hr
	goto eu
xP:
	Hs = 0
	m.StepsLeft = b - 1
	Ht = Fn10868(m, 8, Hs)
	a = m.M
	b = m.StepsLeft
	if Ht == Hs {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, li)
	a = m.M
	b = m.StepsLeft
	lk = Ht
	goto av
xJ:
	base.MemoryCopy(m, e, li, Hw)
	goto xK
xL:
	m.StepsLeft = b - 1
	Fn1062(m, li)
	a = m.M
	b = m.StepsLeft
	goto cj
xm:
	qX = g
	goto xn
xo:
	HE = hj
	goto xp
xq:
	abm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hj) {
		goto xQ
	}
	HF = e
xR:
	HP = qX
	HQ = HD
	HR = HF
	goto xA
xQ:
	HF = abm
	goto xR
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ll
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(e))) = lo
	goto cn
ev:
	HO = aU << 3
	if HO == 0 {
		lo = ln
		goto ax
	}
	base.MemoryCopy(m, ln, e, HO)
	lo = ln
	goto ax
xz:
	HM = qY << 3
	if HM != 0 {
		goto xS
	}
xT:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qY
	HN = qZ << 3
	if base.B2i32(536870911 < uint32(aU))|base.B2i32(2147483641 <= uint32(HN)) == 0 {
		goto xU
	}
	*(*int32)(unsafe.Add(a, uint32(hk)+12)) = HN
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hk+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xv:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xr:
	d9 = qY
	goto xs
xt:
	hl = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(d9)) % 32))
	goto xu
xw:
	qZ = HG
	goto xx
xy:
	if aU == ll {
		goto cn
	}
	if 536870910 < uint32(hl) {
		goto cp
	}
	ea = ll << 3
	if 2147483640 < uint32(ea) {
		goto cp
	}
	if uint32(aU) < 7 {
		goto xV
	}
	if 536870911 < uint32(aU) {
		goto cp
	}
	if uint32(qZ<<3) < 2147483641 {
		goto xW
	}
cp:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn193(m, 8, ea)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xX:
	m.StepsLeft = b - 1
	HL = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if HL != 0 {
		ln = HL
		goto ev
	}
	goto ay
xW:
	if ea == 0 {
		goto xY
	}
	m.StepsLeft = b - 1
	HK = Fn1064(m, lm, ea)
	a = m.M
	b = m.StepsLeft
	if HK == 0 {
		goto ay
	}
	lo = HK
	goto ax
xV:
	if ea == 0 {
		goto xX
	}
	m.StepsLeft = b - 1
	HH = Fn1061(m, ea)
	a = m.M
	b = m.StepsLeft
	if HH == 0 {
		goto ay
	}
	ln = HH
	goto ev
xY:
	HI = 0
	m.StepsLeft = b - 1
	HJ = Fn10868(m, 8, HI)
	a = m.M
	b = m.StepsLeft
	if HJ == HI {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, lm)
	a = m.M
	b = m.StepsLeft
	lo = HJ
	goto ax
xS:
	base.MemoryCopy(m, e, lm, HM)
	goto xT
xU:
	m.StepsLeft = b - 1
	Fn1062(m, lm)
	a = m.M
	b = m.StepsLeft
	goto cn
az:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lp
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(e))) = ls
	goto cm
ew:
	H0 = aV << 3
	if H0 == 0 {
		ls = lr
		goto az
	}
	base.MemoryCopy(m, lr, e, H0)
	ls = lr
	goto az
xk:
	HY = q0 << 3
	if HY != 0 {
		goto xZ
	}
x0:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q0
	HZ = q1 << 3
	if base.B2i32(536870911 < uint32(aV))|base.B2i32(2147483641 <= uint32(HZ)) == 0 {
		goto x1
	}
	*(*int32)(unsafe.Add(a, uint32(hm)+12)) = HZ
	*(*int32)(unsafe.Add(a, uint32(hm)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hm+8, 22688760, 25336000)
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
es:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xc:
	eb = q0
	goto xd
xe:
	hn = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eb)) % 32))
	goto xf
xh:
	q1 = HS
	goto xi
xj:
	if aV == lp {
		goto cm
	}
	if 536870910 < uint32(hn) {
		goto cq
	}
	ec = lp << 3
	if 2147483640 < uint32(ec) {
		goto cq
	}
	if uint32(aV) < 7 {
		goto x2
	}
	if 536870911 < uint32(aV) {
		goto cq
	}
	if uint32(q1<<3) < 2147483641 {
		goto x3
	}
cq:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn193(m, 8, ec)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x4:
	m.StepsLeft = b - 1
	HX = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if HX != 0 {
		lr = HX
		goto ew
	}
	goto aA
x3:
	if ec == 0 {
		goto x5
	}
	m.StepsLeft = b - 1
	HW = Fn1064(m, lq, ec)
	a = m.M
	b = m.StepsLeft
	if HW == 0 {
		goto aA
	}
	ls = HW
	goto az
x2:
	if ec == 0 {
		goto x4
	}
	m.StepsLeft = b - 1
	HT = Fn1061(m, ec)
	a = m.M
	b = m.StepsLeft
	if HT == 0 {
		goto aA
	}
	lr = HT
	goto ew
x5:
	HU = 0
	m.StepsLeft = b - 1
	HV = Fn10868(m, 8, HU)
	a = m.M
	b = m.StepsLeft
	if HV == HU {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, lq)
	a = m.M
	b = m.StepsLeft
	ls = HV
	goto az
xZ:
	base.MemoryCopy(m, e, lq, HY)
	goto x0
x1:
	m.StepsLeft = b - 1
	Fn1062(m, lq)
	a = m.M
	b = m.StepsLeft
	goto cm
wO:
	abx = m.G0
	cd = abx - 32
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = H6
	TL = 154618822656
	*(*int64)(unsafe.Add(a, uint32(cd)+24)) = base.I64_extend_i32_u(cd+8) | TL
	*(*int64)(unsafe.Add(a, uint32(cd)+16)) = base.I64_extend_i32_u(cd+12) | TL
	m.StepsLeft = b - 1
	Fn197(m, 8389145, cd+16, 21663988)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wR:
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	Ia = abw + H9*10
	lu = aS + 2
	goto wS
x6:
	abv = m.G0
	cc = abv - 32
	m.G0 = cc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = c3
	TK = 154618822656
	*(*int64)(unsafe.Add(a, uint32(cc)+24)) = base.I64_extend_i32_u(cc+8) | TK
	*(*int64)(unsafe.Add(a, uint32(cc)+16)) = base.I64_extend_i32_u(cc+12) | TK
	m.StepsLeft = b - 1
	Fn197(m, 8389145, cc+16, 21664004)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wP:
	if uint32(ai) <= uint32(c3) {
		goto x6
	}
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(H7))))
	if abu == 0 {
		c3 = c3 - 2
		goto wN
	}
	goto wQ
wT:
	lv = Id
	ho = lu
	Ie = Ic
	q2 = H5
x7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	If = Ie + 11
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(ho+1))))
	abz = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	if lv == 0 {
		goto x8
	}
	q7 = int32(int64(If<<(uint(lv)%32)) | int64(q2))
	q8 = lv - 8
x9:
	Iu = (abz*10 + aby) << 1
	Iv = ho + 2
	if lt != Iv {
		goto ya
	}
yb:
	Iw = q8 & 31
	Ix = Iu
	Iy = q7
	goto wU
x8:
	hp = *(*int32)(unsafe.Add(a, uint32(j)))
	abA = base.B2i32(6 < uint32(hp))
	if 6 < uint32(hp) {
		goto yc
	}
	q3 = j
yd:
	Ig = *(*int32)(unsafe.Add(a, uint32(q3)))
	if 6 < uint32(hp) {
		goto ye
	}
	Ih = 6
yf:
	if Ig != Ih {
		goto yg
	}
	abC = m.G0
	hq = abC - 16
	m.G0 = hq
	q4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aW) {
		goto yh
	}
	ed = aW
yi:
	if ed == -1 {
		goto ex
	}
	if ed != 0 {
		goto yj
	}
	hr = 0
yk:
	if hr == -1 {
		goto ex
	}
	lw = hr + 1
	if uint32(lw) < uint32(ed) {
		goto yl
	}
	lx = *(*int32)(unsafe.Add(a, uint32(e)))
	Ij = 6
	if uint32(aW) <= uint32(Ij) {
		goto ym
	}
	q5 = aW
yn:
	if 6 <= uint32(hr) {
		goto yo
	}
	if 7 <= uint32(aW) {
		goto yp
	}
cr:
	m.G0 = hq + 16
	abD = *(*int32)(unsafe.Add(a, uint32(g)))
	abE = *(*int32)(unsafe.Add(a, uint32(e)))
	q6 = g
	Is = abD
	It = abE
yq:
	*(*int64)(unsafe.Add(a, uint32(It+Is<<3))) = base.I64_extend_i32_u(If|q2)<<32 | 83887360
	abF = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = abF + 1
	q7 = hc
	q8 = 16
	goto x9
yc:
	q3 = g
	goto yd
ye:
	Ih = hp
	goto yf
yg:
	abB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hp) {
		goto yr
	}
	Ii = e
ys:
	q6 = q3
	Is = Ig
	It = Ii
	goto yq
yr:
	Ii = abB
	goto ys
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(e))) = lz
	goto cr
ey:
	Ir = aW << 3
	if Ir == 0 {
		lz = ly
		goto aB
	}
	base.MemoryCopy(m, ly, e, Ir)
	lz = ly
	goto aB
yp:
	Ip = q4 << 3
	if Ip != 0 {
		goto yt
	}
yu:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q4
	Iq = q5 << 3
	if base.B2i32(536870911 < uint32(aW))|base.B2i32(2147483641 <= uint32(Iq)) == 0 {
		goto yv
	}
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = Iq
	*(*int32)(unsafe.Add(a, uint32(hq)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hq+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yl:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yh:
	ed = q4
	goto yi
yj:
	hr = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ed)) % 32))
	goto yk
ym:
	q5 = Ij
	goto yn
yo:
	if aW == lw {
		goto cr
	}
	if 536870910 < uint32(hr) {
		goto cs
	}
	ee = lw << 3
	if 2147483640 < uint32(ee) {
		goto cs
	}
	if uint32(aW) < 7 {
		goto yw
	}
	if 536870911 < uint32(aW) {
		goto cs
	}
	if uint32(q5<<3) < 2147483641 {
		goto yx
	}
cs:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn193(m, 8, ee)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yy:
	m.StepsLeft = b - 1
	Io = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Io != 0 {
		ly = Io
		goto ey
	}
	goto aC
yx:
	if ee == 0 {
		goto yz
	}
	m.StepsLeft = b - 1
	In = Fn1064(m, lx, ee)
	a = m.M
	b = m.StepsLeft
	if In == 0 {
		goto aC
	}
	lz = In
	goto aB
yw:
	if ee == 0 {
		goto yy
	}
	m.StepsLeft = b - 1
	Ik = Fn1061(m, ee)
	a = m.M
	b = m.StepsLeft
	if Ik == 0 {
		goto aC
	}
	ly = Ik
	goto ey
yz:
	Il = 0
	m.StepsLeft = b - 1
	Im = Fn10868(m, 8, Il)
	a = m.M
	b = m.StepsLeft
	if Im == Il {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, lx)
	a = m.M
	b = m.StepsLeft
	lz = Im
	goto aB
yt:
	base.MemoryCopy(m, e, lx, Ip)
	goto yu
yv:
	m.StepsLeft = b - 1
	Fn1062(m, lx)
	a = m.M
	b = m.StepsLeft
	goto cr
ya:
	if lt != ho+3 {
		lv = q8
		ho = Iv
		Ie = Iu
		q2 = q7
		goto x7
	}
	goto yb
wV:
	q9 = g
	goto wW
wX:
	IA = hs
	goto wY
wZ:
	abH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hs) {
		goto yA
	}
	IB = e
yB:
	IL = q9
	IM = Iz
	IN = IB
	goto w9
yA:
	IB = abH
	goto yB
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lA
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(e))) = lD
	goto cl
ez:
	IK = aX << 3
	if IK == 0 {
		lD = lC
		goto aD
	}
	base.MemoryCopy(m, lC, e, IK)
	lD = lC
	goto aD
w8:
	II = ra << 3
	if II != 0 {
		goto yC
	}
yD:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ra
	IJ = rb << 3
	if base.B2i32(536870911 < uint32(aX))|base.B2i32(2147483641 <= uint32(IJ)) == 0 {
		goto yE
	}
	*(*int32)(unsafe.Add(a, uint32(ht)+12)) = IJ
	*(*int32)(unsafe.Add(a, uint32(ht)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ht+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w4:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w0:
	ef = ra
	goto w1
w2:
	hu = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ef)) % 32))
	goto w3
w5:
	rb = IC
	goto w6
w7:
	if aX == lA {
		goto cl
	}
	if 536870910 < uint32(hu) {
		goto ct
	}
	eg = lA << 3
	if 2147483640 < uint32(eg) {
		goto ct
	}
	if uint32(aX) < 7 {
		goto yF
	}
	if 536870911 < uint32(aX) {
		goto ct
	}
	if uint32(rb<<3) < 2147483641 {
		goto yG
	}
ct:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn193(m, 8, eg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yH:
	m.StepsLeft = b - 1
	IH = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if IH != 0 {
		lC = IH
		goto ez
	}
	goto aE
yG:
	if eg == 0 {
		goto yI
	}
	m.StepsLeft = b - 1
	IG = Fn1064(m, lB, eg)
	a = m.M
	b = m.StepsLeft
	if IG == 0 {
		goto aE
	}
	lD = IG
	goto aD
yF:
	if eg == 0 {
		goto yH
	}
	m.StepsLeft = b - 1
	ID = Fn1061(m, eg)
	a = m.M
	b = m.StepsLeft
	if ID == 0 {
		goto aE
	}
	lC = ID
	goto ez
yI:
	IE = 0
	m.StepsLeft = b - 1
	IF = Fn10868(m, 8, IE)
	a = m.M
	b = m.StepsLeft
	if IF == IE {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, lB)
	a = m.M
	b = m.StepsLeft
	lD = IF
	goto aD
yC:
	base.MemoryCopy(m, e, lB, II)
	goto yD
yE:
	m.StepsLeft = b - 1
	Fn1062(m, lB)
	a = m.M
	b = m.StepsLeft
	goto cl
wL:
	IO = aS + 254
	goto wM
um:
	IP = 4
	goto un
uo:
	IQ = 22688720
	goto up
yJ:
	if eh&15 != 2 {
		ob = -844424846244608
		goto ca
	}
	ob = base.I64_extend_i32_u(eh & -256)
	goto ca
yK:
	ob = (base.I64_extend_i32_u(eh)-base.I64_extend_i32_u(re))<<32 | 83887360
	goto ca
t5:
	switch re - 193 {
	case 0, 10:
		goto yK
	default:
		goto yJ
	}
t6:
	rf = g
	goto t7
t8:
	IV = hw
	goto t9
ua:
	abP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hw) {
		goto yL
	}
	IW = e
yM:
	ri = rf
	I6 = IU
	I7 = IW
	goto uk
yL:
	IW = abP
	goto yM
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lH
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(e))) = lK
	goto cb
eA:
	I5 = aY << 3
	if I5 == 0 {
		lK = lJ
		goto aF
	}
	base.MemoryCopy(m, lJ, e, I5)
	lK = lJ
	goto aF
uj:
	I3 = rg << 3
	if I3 != 0 {
		goto yN
	}
yO:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rg
	I4 = rh << 3
	if base.B2i32(536870911 < uint32(aY))|base.B2i32(2147483641 <= uint32(I4)) == 0 {
		goto yP
	}
	*(*int32)(unsafe.Add(a, uint32(hx)+12)) = I4
	*(*int32)(unsafe.Add(a, uint32(hx)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hx+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uf:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ub:
	ei = rg
	goto uc
ud:
	hy = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ei)) % 32))
	goto ue
ug:
	rh = IX
	goto uh
ui:
	if aY == lH {
		goto cb
	}
	if 536870910 < uint32(hy) {
		goto cu
	}
	ej = lH << 3
	if 2147483640 < uint32(ej) {
		goto cu
	}
	if uint32(aY) < 7 {
		goto yQ
	}
	if 536870911 < uint32(aY) {
		goto cu
	}
	if uint32(rh<<3) < 2147483641 {
		goto yR
	}
cu:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn193(m, 8, ej)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yS:
	m.StepsLeft = b - 1
	I2 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if I2 != 0 {
		lJ = I2
		goto eA
	}
	goto aG
yR:
	if ej == 0 {
		goto yT
	}
	m.StepsLeft = b - 1
	I1 = Fn1064(m, lI, ej)
	a = m.M
	b = m.StepsLeft
	if I1 == 0 {
		goto aG
	}
	lK = I1
	goto aF
yQ:
	if ej == 0 {
		goto yS
	}
	m.StepsLeft = b - 1
	IY = Fn1061(m, ej)
	a = m.M
	b = m.StepsLeft
	if IY == 0 {
		goto aG
	}
	lJ = IY
	goto eA
yT:
	IZ = 0
	m.StepsLeft = b - 1
	I0 = Fn10868(m, 8, IZ)
	a = m.M
	b = m.StepsLeft
	if I0 == IZ {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, lI)
	a = m.M
	b = m.StepsLeft
	lK = I0
	goto aF
yN:
	base.MemoryCopy(m, e, lI, I3)
	goto yO
yP:
	m.StepsLeft = b - 1
	Fn1062(m, lI)
	a = m.M
	b = m.StepsLeft
	goto cb
tP:
	rk = g
	goto tQ
tR:
	Jd = hz
	goto tS
tT:
	abX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hz) {
		goto yU
	}
	Je = e
yV:
	rn = rk
	Jo = Jc
	Jp = Je
	goto t3
yU:
	Je = abX
	goto yV
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lL
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(e))) = lO
	goto b9
eB:
	Jn = aZ << 3
	if Jn == 0 {
		lO = lN
		goto aH
	}
	base.MemoryCopy(m, lN, e, Jn)
	lO = lN
	goto aH
t2:
	Jl = rl << 3
	if Jl != 0 {
		goto yW
	}
yX:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rl
	Jm = rm << 3
	if base.B2i32(536870911 < uint32(aZ))|base.B2i32(2147483641 <= uint32(Jm)) == 0 {
		goto yY
	}
	*(*int32)(unsafe.Add(a, uint32(hA)+12)) = Jm
	*(*int32)(unsafe.Add(a, uint32(hA)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hA+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tY:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tU:
	ek = rl
	goto tV
tW:
	hB = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ek)) % 32))
	goto tX
tZ:
	rm = Jf
	goto t0
t1:
	if aZ == lL {
		goto b9
	}
	if 536870910 < uint32(hB) {
		goto cv
	}
	el = lL << 3
	if 2147483640 < uint32(el) {
		goto cv
	}
	if uint32(aZ) < 7 {
		goto yZ
	}
	if 536870911 < uint32(aZ) {
		goto cv
	}
	if uint32(rm<<3) < 2147483641 {
		goto y0
	}
cv:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn193(m, 8, el)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y1:
	m.StepsLeft = b - 1
	Jk = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Jk != 0 {
		lN = Jk
		goto eB
	}
	goto aI
y0:
	if el == 0 {
		goto y2
	}
	m.StepsLeft = b - 1
	Jj = Fn1064(m, lM, el)
	a = m.M
	b = m.StepsLeft
	if Jj == 0 {
		goto aI
	}
	lO = Jj
	goto aH
yZ:
	if el == 0 {
		goto y1
	}
	m.StepsLeft = b - 1
	Jg = Fn1061(m, el)
	a = m.M
	b = m.StepsLeft
	if Jg == 0 {
		goto aI
	}
	lN = Jg
	goto eB
y2:
	Jh = 0
	m.StepsLeft = b - 1
	Ji = Fn10868(m, 8, Jh)
	a = m.M
	b = m.StepsLeft
	if Ji == Jh {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, lM)
	a = m.M
	b = m.StepsLeft
	lO = Ji
	goto aH
yW:
	base.MemoryCopy(m, e, lM, Jl)
	goto yX
yY:
	m.StepsLeft = b - 1
	Fn1062(m, lM)
	a = m.M
	b = m.StepsLeft
	goto b9
tx:
	ab3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	oc = *(*int64)(unsafe.Add(a, uint32(ab3+Jq<<3)))
	Jr = 255
	ro = base.I32_wrap_i64(oc)
	Js = base.I32_wrap_i64(int64(uint64(oc)>>40))&Jr + (G-ro>>8)*(ro&127) - 2
	Jt = base.I32_div_s(Js, int32(254))
	Ju = Jt + base.I32_wrap_i64(int64(uint64(oc)>>48))&Jr
	if ro&128 == 0 {
		goto y3
	}
	Jy = Ju - 4
	Jz = 251
	JA = base.I32_div_s(Jy, Jz)
	JB = JA
	JC = (Jy-JA*Jz)<<16 + 262144
y4:
	TN = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(oc)>>32))&-16777216+JB<<24|(JC|((Js-Jt*254)<<8+512)))<<32 | 83887360
	goto ty
y3:
	Jv = Ju - 2
	Jw = 254
	Jx = base.I32_div_s(Jv, Jw)
	JB = Jx
	JC = (Jv-Jx*Jw)<<16 + 131072
	goto y4
tz:
	rp = g
	goto tA
tB:
	JE = hC
	goto tC
tD:
	ab5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hC) {
		goto y5
	}
	JF = e
y6:
	rs = rp
	JP = JD
	JQ = JF
	goto tN
y5:
	JF = ab5
	goto y6
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lP
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(e))) = lS
	goto b8
eC:
	JO = a0 << 3
	if JO == 0 {
		lS = lR
		goto aJ
	}
	base.MemoryCopy(m, lR, e, JO)
	lS = lR
	goto aJ
tM:
	JM = rq << 3
	if JM != 0 {
		goto y7
	}
y8:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rq
	JN = rr << 3
	if base.B2i32(536870911 < uint32(a0))|base.B2i32(2147483641 <= uint32(JN)) == 0 {
		goto y9
	}
	*(*int32)(unsafe.Add(a, uint32(hD)+12)) = JN
	*(*int32)(unsafe.Add(a, uint32(hD)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hD+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tI:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tE:
	em = rq
	goto tF
tG:
	hE = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(em)) % 32))
	goto tH
tJ:
	rr = JG
	goto tK
tL:
	if a0 == lP {
		goto b8
	}
	if 536870910 < uint32(hE) {
		goto cw
	}
	en = lP << 3
	if 2147483640 < uint32(en) {
		goto cw
	}
	if uint32(a0) < 7 {
		goto za
	}
	if 536870911 < uint32(a0) {
		goto cw
	}
	if uint32(rr<<3) < 2147483641 {
		goto zb
	}
cw:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn193(m, 8, en)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zc:
	m.StepsLeft = b - 1
	JL = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if JL != 0 {
		lR = JL
		goto eC
	}
	goto aK
zb:
	if en == 0 {
		goto zd
	}
	m.StepsLeft = b - 1
	JK = Fn1064(m, lQ, en)
	a = m.M
	b = m.StepsLeft
	if JK == 0 {
		goto aK
	}
	lS = JK
	goto aJ
za:
	if en == 0 {
		goto zc
	}
	m.StepsLeft = b - 1
	JH = Fn1061(m, en)
	a = m.M
	b = m.StepsLeft
	if JH == 0 {
		goto aK
	}
	lR = JH
	goto eC
zd:
	JI = 0
	m.StepsLeft = b - 1
	JJ = Fn10868(m, 8, JI)
	a = m.M
	b = m.StepsLeft
	if JJ == JI {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, lQ)
	a = m.M
	b = m.StepsLeft
	lS = JJ
	goto aJ
y7:
	base.MemoryCopy(m, e, lQ, JM)
	goto y8
y9:
	m.StepsLeft = b - 1
	Fn1062(m, lQ)
	a = m.M
	b = m.StepsLeft
	goto b8
cx:
	if uint32(sy) < 2 {
		aj = mu
		a6 = mv
		a7 = mw
		a8 = mx
		a9 = my
		goto d
	}
	ado = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn1062(m, ado)
	a = m.M
	b = m.StepsLeft
	aj = mu
	a6 = mv
	a7 = mw
	a8 = mx
	a9 = my
	goto d
eD:
	if I&2048 == 0 {
		goto ze
	}
	if Lk == 0 {
		goto zf
	}
	m.StepsLeft = b - 1
	Fn410(m, n)
	a = m.M
	b = m.StepsLeft
	es = mh
	ce = s
	et = t
	mj = Lf
	mk = Lg
	ml = Lh
	mm = Li
	mn = Lj
	c6 = mi
zg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn411(m, c+184, n, et)
	a = m.M
	b = m.StepsLeft
	acH = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if acH != 1 {
		goto zh
	}
	acI = *(*int32)(unsafe.Add(a, uint32(c)+192))
	mo = *(*int32)(unsafe.Add(a, uint32(c)+188))
	Ll = mo & 16777215
	if 65536 <= uint32(Ll) {
		goto zi
	}
	Lm = mo
zj:
	Ln = 1
	Lo = et + Ln
	m.StepsLeft = b - 1
	Fn412(m, c+56, c+144, Lm)
	a = m.M
	b = m.StepsLeft
	Lp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	acK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch acK - Ln {
	case 0:
		Ls = es
		Lt = ce
		Lu = mj
		Lv = mk
		Lw = ml
		Lx = mm
		Ly = mn
		Lz = c6
		goto eE
	case 1:
		goto zk
	case 2:
		goto zl
	default:
	}
zm:
	cf = et + 1
	if I&1024 == 0 {
		goto zn
	}
	if acI&1073741312 == 55296 {
		goto zo
	}
	ew = es
	ex = ce
	ey = cf
	ez = c6
D:
	st = ew
	su = ex
	sv = ey
	sw = 1
	sx = ez
eF:
	adn = *(*int32)(unsafe.Add(a, uint32(c)+176))
	sy = adn
	mu = st
	mv = su
	mw = sv
	mx = sw
	my = sx
	goto cx
zp:
	hI = 0
	c4 = eo
	J2 = acd
	lT = hI
	rw = hF
	a1 = hI
	lU = hG
	lV = hI
	lW = hI
	lX = hH
	lY = 1
	lZ = rv
	ep = A
	rx = hI
zq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = a1 << 2
	rz = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if J2&1 != 0 {
		goto zr
	}
	J3 = v
zs:
	l1 = *(*int32)(unsafe.Add(a, uint32(ry+J3)))
	J4 = int32(uint32(l1) >> 24)
	J5 = c + 144
	J6 = l1 & 16777215
	if 65536 <= uint32(J6) {
		goto zt
	}
	J7 = l1
zu:
	m.StepsLeft = b - 1
	Fn412(m, c+72, J5, J7)
	a = m.M
	b = m.StepsLeft
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(J4) <= uint32(lV&255) {
		goto zv
	}
	rA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch J8 - 1 {
	case 0:
		goto eG
	case 1:
		goto zw
	case 2:
		goto zx
	default:
	}
eH:
	acx = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if 1 < uint32(acx) {
		goto zy
	}
	KT = 8
zz:
	KU = c + 168 + KT
	acy = *(*int32)(unsafe.Add(a, uint32(KU)))
	if acy != 0 {
		goto zA
	}
zB:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = lU
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = lX
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = lZ
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = lW
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = lY
	KV = rx + 1
	rQ = lT
	l8 = rw
	l9 = lU
	rR = J4
	ma = lW
	mb = lX
	mc = lY
	md = lZ
	me = ep
	rS = KV
	mf = KV + lT
eI:
	acF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	acG = base.B2i32(7 < uint32(mg))
	if 7 < uint32(mg) {
		goto zC
	}
	rT = mg
zD:
	if uint32(mf) < uint32(rT) {
		c4 = mg
		J2 = acG
		lT = rQ
		rw = l8
		a1 = mf
		lU = l9
		lV = rR
		lW = ma
		lX = mb
		lY = mc
		lZ = md
		ep = me
		rx = rS
		goto zq
	}
	mh = l8
	Lf = l9
	Lg = ma
	Lh = mb
	Li = mc
	Lj = md
	mi = me
	Lk = base.B2i32(rT == 0)
	goto eD
tr:
	JY = JX
	goto ts
tt:
	JZ = JW
	goto tu
tv:
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = rv
	if 7 < uint32(eo) {
		goto zE
	}
	J0 = eo
zF:
	if J0 != 0 {
		goto zp
	}
	J1 = 1
	mh = hF
	Lf = hG
	Lg = 0
	Lh = hH
	Li = J1
	Lj = rv
	mi = A
	Lk = J1
	goto eD
zE:
	J0 = JX
	goto zF
zr:
	J3 = rz
	goto zs
eG:
	KW = c + 168
	eq = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acz = base.B2i32(1 < uint32(eq))
	if 1 < uint32(eq) {
		goto zG
	}
	KX = 8
zH:
	KY = *(*int32)(unsafe.Add(a, uint32(KW+KX)))
	if 1 < uint32(eq) {
		goto zI
	}
	KZ = 1
zJ:
	if KY != KZ {
		goto zK
	}
	a2 = c + 168
	acB = m.G0
	hJ = acB - 16
	m.G0 = hJ
	rM = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if 1 < uint32(a3) {
		goto zL
	}
	c5 = a3
zM:
	if c5 == -1 {
		goto eJ
	}
	K2 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(c5)) % 32))
	if c5 != 0 {
		goto zN
	}
	rN = 0
zO:
	if rN == -1 {
		goto eJ
	}
	l4 = rN + 1
	if uint32(l4) < uint32(c5) {
		goto zP
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	K3 = 1
	if uint32(a3) <= uint32(K3) {
		goto zQ
	}
	rO = a3
zR:
	if c5 != 0 {
		goto zS
	}
	if 2 <= uint32(a3) {
		goto zT
	}
cy:
	m.G0 = hJ + 16
	acC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	acD = *(*int32)(unsafe.Add(a, uint32(c)+168))
	rP = o
	Lc = acC
	Ld = acD
zU:
	*(*int32)(unsafe.Add(a, uint32(Ld+Lc<<2))) = a1
	acE = *(*int32)(unsafe.Add(a, uint32(rP)))
	Le = 1
	*(*int32)(unsafe.Add(a, uint32(rP))) = acE + Le
	rQ = lT
	l8 = rw
	l9 = lU
	rR = lV
	ma = lW
	mb = lX
	mc = lY
	md = lZ
	me = ep
	rS = rx
	mf = a1 + Le
	goto eI
zt:
	m.StepsLeft = b - 1
	Fn412(m, c+80, J5, int32(uint32(J6)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	ace = *(*int32)(unsafe.Add(a, uint32(c)+80))
	switch ace - 1 {
	case 0, 2:
	default:
		goto eH
	}
	J7 = l1&1023 | -9216
	goto zu
zv:
	if J8 != 1 {
		goto eH
	}
	goto eG
eK:
	acr = *(*int32)(unsafe.Add(a, uint32(c)+156))
	acs = *(*int32)(unsafe.Add(a, uint32(c)+152))
	act = *(*int32)(unsafe.Add(a, uint32(c)+148))
	acu = *(*int32)(unsafe.Add(a, uint32(c)+144))
	acv = *(*int32)(unsafe.Add(a, uint32(c)+164))
	acw = *(*int32)(unsafe.Add(a, uint32(c)+160))
	rQ = rL
	l8 = rA
	l9 = acv
	rR = lV
	ma = act
	mb = acw
	mc = acu
	md = acs
	me = acr
	rS = 0
	mf = rL
	goto eI
zV:
	if 1 < uint32(rD) {
		goto zW
	}
	KC = q
zX:
	acn = *(*int32)(unsafe.Add(a, uint32(c)+168))
	KD = Km
	KE = aci
	KF = a1
	KG = KC
zY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KH = 1
	KI = KD - KH
	*(*int32)(unsafe.Add(a, uint32(KG))) = KI
	if KE&KH != 0 {
		goto zZ
	}
	KJ = c + 168
z0:
	rH = *(*int32)(unsafe.Add(a, uint32(KI<<2+KJ)))
	rI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aco = base.B2i32(7 < uint32(rI))
	if 7 < uint32(rI) {
		goto z1
	}
	KK = 0
z2:
	KL = c + 112 + KK
	rJ = *(*int32)(unsafe.Add(a, uint32(KL)))
	if uint32(rJ) <= uint32(rH) {
		goto g
	}
	acp = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(KL))) = rJ - 1
	KM = (rJ + (rH ^ -1)) << 2
	if KM != 0 {
		goto z3
	}
z4:
	rK = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acq = base.B2i32(1 < uint32(rK))
	if 1 < uint32(rK) {
		goto z5
	}
	KP = q
z6:
	KQ = KF - 1
	if 1 < uint32(rK) {
		goto z7
	}
	KR = 8
z8:
	KS = *(*int32)(unsafe.Add(a, uint32(c+168+KR)))
	if KS != 0 {
		KD = KS
		KE = acq
		KF = KQ
		KG = KP
		goto zY
	}
	rL = KQ
	goto eK
z9:
	if 1 < uint32(l2) {
		goto Aa
	}
	Kn = q
Ab:
	acj = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Ko = acg
	Kp = Kf
	Kq = Kn
Ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kr = 1
	Ks = Kp - Kr
	*(*int32)(unsafe.Add(a, uint32(Kq))) = Ks
	if Ko&Kr != 0 {
		goto Ad
	}
	Kt = c + 168
Ae:
	rE = *(*int32)(unsafe.Add(a, uint32(Ks<<2+Kt)))
	rF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ack = base.B2i32(7 < uint32(rF))
	if 7 < uint32(rF) {
		goto Af
	}
	Ku = 0
Ag:
	Kv = c + 112 + Ku
	rG = *(*int32)(unsafe.Add(a, uint32(Kv)))
	if uint32(rG) <= uint32(rE) {
		goto g
	}
	acl = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(Kv))) = rG - 1
	Kw = (rG + (rE ^ -1)) << 2
	if Kw != 0 {
		goto Ah
	}
Ai:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acm = base.B2i32(1 < uint32(l3))
	if 1 < uint32(l3) {
		goto Aj
	}
	Kz = q
Ak:
	if 1 < uint32(l3) {
		goto Al
	}
	KA = 8
Am:
	KB = *(*int32)(unsafe.Add(a, uint32(c+168+KA)))
	if KB != 0 {
		Ko = acm
		Kp = KB
		Kq = Kz
		goto Ac
	}
	sy = l3
	mu = rA
	mv = s
	mw = t
	mx = w
	my = ep
	goto cx
zx:
	ach = base.B2i32(7 < uint32(c4))
	if 7 < uint32(c4) {
		goto An
	}
	Kg = 0
Ao:
	Kh = c + 112 + Kg
	rC = *(*int32)(unsafe.Add(a, uint32(Kh)))
	if uint32(rC) <= uint32(a1) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Kh))) = rC - 1
	Ki = (rC + (a1 ^ -1)) << 2
	if Ki != 0 {
		goto Ap
	}
Aq:
	rD = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aci = base.B2i32(1 < uint32(rD))
	if 1 < uint32(rD) {
		goto Ar
	}
	Kl = 8
As:
	Km = *(*int32)(unsafe.Add(a, uint32(c+168+Kl)))
	if Km != 0 {
		goto zV
	}
	rL = a1
	goto eK
zw:
	acf = base.B2i32(7 < uint32(c4))
	if 7 < uint32(c4) {
		goto At
	}
	J9 = 0
Au:
	Ka = c + 112 + J9
	rB = *(*int32)(unsafe.Add(a, uint32(Ka)))
	if uint32(rB) <= uint32(a1) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Ka))) = rB - 1
	Kb = (rB + (a1 ^ -1)) << 2
	if Kb != 0 {
		goto Av
	}
Aw:
	l2 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acg = base.B2i32(1 < uint32(l2))
	if 1 < uint32(l2) {
		goto Ax
	}
	Ke = 8
Ay:
	Kf = *(*int32)(unsafe.Add(a, uint32(c+168+Ke)))
	if Kf != 0 {
		goto z9
	}
	sy = l2
	mu = rA
	mv = s
	mw = t
	mx = w
	my = ep
	goto cx
At:
	J9 = 8
	goto Au
Av:
	if 7 < uint32(c4) {
		goto Az
	}
	Kc = v
AA:
	Kd = Kc + ry
	base.MemoryCopy(m, Kd, Kd+4, Kb)
	goto Aw
Az:
	Kc = rz
	goto AA
Ax:
	Ke = 4
	goto Ay
An:
	Kg = 8
	goto Ao
Ap:
	if 7 < uint32(c4) {
		goto AB
	}
	Kj = v
AC:
	Kk = Kj + ry
	base.MemoryCopy(m, Kk, Kk+4, Ki)
	goto Aq
AB:
	Kj = rz
	goto AC
Ar:
	Kl = 4
	goto As
Aa:
	Kn = o
	goto Ab
Ad:
	Kt = acj
	goto Ae
Af:
	Ku = 8
	goto Ag
Ah:
	if 7 < uint32(rF) {
		goto AD
	}
	Kx = v
AE:
	Ky = rE<<2 + Kx
	base.MemoryCopy(m, Ky, Ky+4, Kw)
	goto Ai
AD:
	Kx = acl
	goto AE
Aj:
	Kz = o
	goto Ak
Al:
	KA = 4
	goto Am
zW:
	KC = o
	goto zX
zZ:
	KJ = acn
	goto z0
z1:
	KK = 8
	goto z2
z3:
	if 7 < uint32(rI) {
		goto AF
	}
	KN = v
AG:
	KO = rH<<2 + KN
	base.MemoryCopy(m, KO, KO+4, KM)
	goto z4
AF:
	KN = acp
	goto AG
z5:
	KP = o
	goto z6
z7:
	KR = 4
	goto z8
zy:
	KT = 4
	goto zz
zA:
	*(*int32)(unsafe.Add(a, uint32(KU))) = 0
	goto zB
zG:
	KX = 4
	goto zH
zI:
	KZ = eq
	goto zJ
zK:
	if 1 < uint32(eq) {
		goto AH
	}
	K0 = q
AI:
	acA = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if 1 < uint32(eq) {
		goto AJ
	}
	K1 = KW
AK:
	rP = K0
	Lc = KY
	Ld = K1
	goto zU
AH:
	K0 = o
	goto AI
AJ:
	K1 = acA
	goto AK
aL:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(a2))) = l7
	goto cy
eL:
	Lb = a3 << 2
	if Lb == 0 {
		l7 = l6
		goto aL
	}
	base.MemoryCopy(m, l6, a2, Lb)
	l7 = l6
	goto aL
zT:
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	K9 = rM << 2
	if K9 != 0 {
		goto AL
	}
AM:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = rM
	La = rO << 2
	if base.B2i32(1073741823 < uint32(a3))|base.B2i32(2147483645 <= uint32(La)) == 0 {
		goto AN
	}
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = La
	*(*int32)(unsafe.Add(a, uint32(hJ)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hJ+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zP:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zL:
	c5 = rM
	goto zM
zN:
	rN = K2
	goto zO
zQ:
	rO = K3
	goto zR
zS:
	if a3 == l4 {
		goto cy
	}
	if 1073741822 < uint32(K2) {
		goto cz
	}
	er = l4 << 2
	if 2147483644 < uint32(er) {
		goto cz
	}
	if uint32(a3) < 2 {
		goto AO
	}
	if 1073741823 < uint32(a3) {
		goto cz
	}
	if uint32(rO<<2) < 2147483645 {
		goto AP
	}
cz:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn193(m, 4, er)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
AQ:
	m.StepsLeft = b - 1
	K8 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if K8 != 0 {
		l6 = K8
		goto eL
	}
	goto aM
AP:
	if er == 0 {
		goto AR
	}
	m.StepsLeft = b - 1
	K7 = Fn1064(m, l5, er)
	a = m.M
	b = m.StepsLeft
	if K7 == 0 {
		goto aM
	}
	l7 = K7
	goto aL
AO:
	if er == 0 {
		goto AQ
	}
	m.StepsLeft = b - 1
	K4 = Fn1061(m, er)
	a = m.M
	b = m.StepsLeft
	if K4 == 0 {
		goto aM
	}
	l6 = K4
	goto eL
AR:
	K5 = 0
	m.StepsLeft = b - 1
	K6 = Fn10868(m, 4, K5)
	a = m.M
	b = m.StepsLeft
	if K6 == K5 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, l5)
	a = m.M
	b = m.StepsLeft
	l7 = K6
	goto aL
AL:
	base.MemoryCopy(m, a2, l5, K9)
	goto AM
AN:
	m.StepsLeft = b - 1
	Fn1062(m, l5)
	a = m.M
	b = m.StepsLeft
	goto cy
zC:
	rT = acF
	goto zD
ze:
	st = mh
	su = s
	sv = t
	sw = w
	sx = mi
	goto eF
zf:
	st = mh
	su = s
	sv = t
	sw = w
	sx = mi
	goto eF
zo:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = mj
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ml
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = mn
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = mk
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = mm
	m.StepsLeft = b - 1
	Fn410(m, n)
	a = m.M
	b = m.StepsLeft
	rU = 0
	rV = rU
	rW = es
	c7 = rU
	rX = int32(uint32(mo) >> 24)
	rY = mj
	hK = rU
	r0 = mk
	r1 = ml
	r2 = mm
	r3 = mn
	r4 = c6
	LA = rV
	LB = rW
	cg = c7
	LC = rX
	LD = rY
	rZ = hK
	LE = r0
	LF = r1
	LG = r2
	LH = r3
	hL = r4
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = cg + cf
	m.StepsLeft = b - 1
	Fn411(m, c+196, n, c8)
	a = m.M
	b = m.StepsLeft
	acR = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if acR == 1 {
		goto AS
	}
AT:
	ew = LB
	ex = ce
	ey = cf
	ez = hL
	goto D
eE:
	es = Ls
	ce = Lt
	et = Lo
	mj = Lu
	mk = Lv
	ml = Lw
	mm = Lx
	mn = Ly
	c6 = Lz
	goto zg
zl:
	acL = *(*int32)(unsafe.Add(a, uint32(c)+156))
	acM = *(*int32)(unsafe.Add(a, uint32(c)+152))
	acN = *(*int32)(unsafe.Add(a, uint32(c)+148))
	acO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	acP = *(*int32)(unsafe.Add(a, uint32(c)+164))
	acQ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Ls = Lp
	Lt = Lo
	Lu = acP
	Lv = acN
	Lw = acQ
	Lx = acO
	Ly = acM
	Lz = acL
	goto eE
eM:
	ew = Lq
	ex = Lr
	ey = et + 1
	ez = c6
	goto D
zh:
	Lq = es
	Lr = ce
	goto eM
AU:
	Lm = mo&1023 | -9216
	goto zj
zi:
	m.StepsLeft = b - 1
	Fn412(m, c - -64, c+144, int32(uint32(Ll)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	acJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	switch acJ - 1 {
	case 0, 2:
		goto AU
	default:
		goto zm
	}
zk:
	Lq = Lp
	Lr = et + 1
	goto eM
zn:
	ew = es
	ex = ce
	ey = cf
	ez = c6
	goto D
AV:
	LI = c + 144
	LJ = mp & 16777215
	if 65536 <= uint32(LJ) {
		goto AW
	}
	LK = mp
AX:
	m.StepsLeft = b - 1
	Fn412(m, c+40, LI, LK)
	a = m.M
	b = m.StepsLeft
	LL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(r5) <= uint32(LC&255) {
		goto AY
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch LL - 1 {
	case 0:
		goto eN
	case 1:
		goto AZ
	case 2:
		goto A0
	default:
	}
eO:
	adf = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if 1 < uint32(adf) {
		goto A1
	}
	Mz = 8
A2:
	MA = c + 168 + Mz
	adg = *(*int32)(unsafe.Add(a, uint32(MA)))
	if adg != 0 {
		goto A3
	}
A4:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = LD
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = LF
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = hL
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = LH
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = LE
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = LG
	MB = rZ + 1
	c7 = MB + LA
	rX = r5
	hK = MB
	cg = c7
	LC = rX
	rZ = hK
	goto cA
AS:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+200))
	r5 = int32(uint32(mp) >> 24)
	if r5 != 0 {
		goto AV
	}
	goto AT
eN:
	MC = c + 168
	eu = *(*int32)(unsafe.Add(a, uint32(c)+176))
	adh = base.B2i32(1 < uint32(eu))
	if 1 < uint32(eu) {
		goto A5
	}
	MD = 8
A6:
	ME = *(*int32)(unsafe.Add(a, uint32(MC+MD)))
	if 1 < uint32(eu) {
		goto A7
	}
	MF = 1
A8:
	if ME != MF {
		goto A9
	}
	a4 = c + 168
	adj = m.G0
	hM = adj - 16
	m.G0 = hM
	sp = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if 1 < uint32(a5) {
		goto Ba
	}
	c9 = a5
Bb:
	if c9 == -1 {
		goto eP
	}
	MI = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(c9)) % 32))
	if c9 != 0 {
		goto Bc
	}
	sq = 0
Bd:
	if sq == -1 {
		goto eP
	}
	mq = sq + 1
	if uint32(mq) < uint32(c9) {
		goto Be
	}
	mr = *(*int32)(unsafe.Add(a, uint32(a4)))
	MJ = 1
	if uint32(a5) <= uint32(MJ) {
		goto Bf
	}
	sr = a5
Bg:
	if c9 != 0 {
		goto Bh
	}
	if 2 <= uint32(a5) {
		goto Bi
	}
cB:
	m.G0 = hM + 16
	adk = *(*int32)(unsafe.Add(a, uint32(c)+172))
	adl = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ss = o
	MS = adk
	MT = adl
Bj:
	*(*int32)(unsafe.Add(a, uint32(MT+MS<<2))) = cg
	adm = *(*int32)(unsafe.Add(a, uint32(ss)))
	MU = 1
	*(*int32)(unsafe.Add(a, uint32(ss))) = adm + MU
	c7 = cg + MU
	cg = c7
	goto cA
AW:
	m.StepsLeft = b - 1
	Fn412(m, c+48, LI, int32(uint32(LJ)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	acS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	switch acS - 1 {
	case 0, 2:
	default:
		goto eO
	}
	LK = mp&1023 | -9216
	goto AX
AY:
	if LL != 1 {
		goto eO
	}
	goto eN
A0:
	sf = *(*int32)(unsafe.Add(a, uint32(u)))
	ac1 = base.B2i32(10 < uint32(sf))
	if 10 < uint32(sf) {
		goto Bk
	}
	sg = u
Bl:
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	if uint32(sh) <= uint32(c8) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(sg))) = sh - 1
	Mf = (sh + (c8 ^ -1)) << 3
	if Mf != 0 {
		goto Bm
	}
Bn:
	si = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ac3 = base.B2i32(1 < uint32(si))
	if 1 < uint32(si) {
		goto Bo
	}
	Mi = 8
Bp:
	Mj = *(*int32)(unsafe.Add(a, uint32(c+168+Mi)))
	if Mj == 0 {
		goto Bq
	}
	if 1 < uint32(si) {
		goto Br
	}
	Mk = q
Bs:
	ac4 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Ml = Mj
	Mm = ac3
	Mn = cg
	Mo = Mk
Bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mp = 1
	Mq = Ml - Mp
	*(*int32)(unsafe.Add(a, uint32(Mo))) = Mq
	if Mm&Mp != 0 {
		goto Bu
	}
	Mr = c + 168
Bv:
	ac5 = *(*int32)(unsafe.Add(a, uint32(Mq<<2+Mr)))
	sj = ac5 + cf
	sk = *(*int32)(unsafe.Add(a, uint32(u)))
	ac6 = base.B2i32(10 < uint32(sk))
	if 10 < uint32(sk) {
		goto Bw
	}
	sl = u
Bx:
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	if uint32(sm) <= uint32(sj) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(sl))) = sm - 1
	Ms = (sm + (sj ^ -1)) << 3
	if Ms != 0 {
		goto By
	}
Bz:
	sn = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ac8 = base.B2i32(1 < uint32(sn))
	if 1 < uint32(sn) {
		goto BA
	}
	Mv = q
BB:
	Mw = Mn - 1
	if 1 < uint32(sn) {
		goto BC
	}
	Mx = 8
BD:
	My = *(*int32)(unsafe.Add(a, uint32(c+168+Mx)))
	if My != 0 {
		Ml = My
		Mm = ac8
		Mn = Mw
		Mo = Mv
		goto Bt
	}
	so = Mw
BE:
	ac9 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ada = *(*int32)(unsafe.Add(a, uint32(c)+152))
	adb = *(*int32)(unsafe.Add(a, uint32(c)+148))
	adc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	add = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ade = *(*int32)(unsafe.Add(a, uint32(c)+160))
	rV = so
	rW = r6
	c7 = so
	rY = add
	hK = 0
	r0 = adb
	r1 = ade
	r2 = adc
	r3 = ada
	r4 = ac9
	LA = rV
	LB = rW
	cg = c7
	LD = rY
	rZ = hK
	LE = r0
	LF = r1
	LG = r2
	LH = r3
	hL = r4
	goto cA
AZ:
	r7 = *(*int32)(unsafe.Add(a, uint32(p)+80))
	acT = base.B2i32(10 < uint32(r7))
	if 10 < uint32(r7) {
		goto BF
	}
	LM = 80
BG:
	LN = p + LM
	r8 = *(*int32)(unsafe.Add(a, uint32(LN)))
	if uint32(c8) < uint32(r8) {
		goto BH
	}
	m.StepsLeft = b - 1
	Fn301(m, 25311940, 29, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BI:
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acV = base.B2i32(1 < uint32(r9))
	if 1 < uint32(r9) {
		goto BJ
	}
	LR = 8
BK:
	LS = *(*int32)(unsafe.Add(a, uint32(c+168+LR)))
	if LS == 0 {
		ew = r6
		ex = ce
		ey = cf
		ez = hL
		goto D
	}
	if 1 < uint32(r9) {
		goto BL
	}
	LT = q
BM:
	acW = *(*int32)(unsafe.Add(a, uint32(c)+168))
	LU = LS
	LV = acV
	LW = LT
BN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LX = 1
	LY = LU - LX
	*(*int32)(unsafe.Add(a, uint32(LW))) = LY
	if LV&LX != 0 {
		goto BO
	}
	LZ = c + 168
BP:
	acX = *(*int32)(unsafe.Add(a, uint32(LY<<2+LZ)))
	sa = acX + cf
	sb = *(*int32)(unsafe.Add(a, uint32(u)))
	acY = base.B2i32(10 < uint32(sb))
	if 10 < uint32(sb) {
		goto BQ
	}
	sc = u
BR:
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	if uint32(sd) <= uint32(sa) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(sc))) = sd - 1
	L0 = (sd + (sa ^ -1)) << 3
	if L0 != 0 {
		goto BS
	}
BT:
	se = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ac0 = base.B2i32(1 < uint32(se))
	if 1 < uint32(se) {
		goto BU
	}
	Mc = q
BV:
	if 1 < uint32(se) {
		goto BW
	}
	Md = 8
BX:
	Me = *(*int32)(unsafe.Add(a, uint32(c+168+Md)))
	if Me != 0 {
		LU = Me
		LV = ac0
		LW = Mc
		goto BN
	}
	ew = r6
	ex = ce
	ey = cf
	ez = hL
	goto D
BF:
	LM = 4
	goto BG
BH:
	*(*int32)(unsafe.Add(a, uint32(LN))) = r8 - 1
	LO = (r8 + (c8 ^ -1)) << 3
	if LO != 0 {
		goto BY
	}
BZ:
	goto BI
BY:
	acU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(r7) {
		goto B0
	}
	LP = p
B1:
	LQ = c8<<3 + LP
	base.MemoryCopy(m, LQ, LQ+8, LO)
	goto BZ
B0:
	LP = acU
	goto B1
BJ:
	LR = 4
	goto BK
BL:
	LT = o
	goto BM
BO:
	LZ = acW
	goto BP
BQ:
	sc = C
	goto BR
BS:
	acZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(sb) {
		goto B2
	}
	Ma = p
B3:
	Mb = sa<<3 + Ma
	base.MemoryCopy(m, Mb, Mb+8, L0)
	goto BT
B2:
	Ma = acZ
	goto B3
BU:
	Mc = o
	goto BV
BW:
	Md = 4
	goto BX
Bk:
	sg = C
	goto Bl
Bm:
	ac2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(sf) {
		goto B4
	}
	Mg = p
B5:
	Mh = c8<<3 + Mg
	base.MemoryCopy(m, Mh, Mh+8, Mf)
	goto Bn
B4:
	Mg = ac2
	goto B5
Bo:
	Mi = 4
	goto Bp
Bq:
	so = cg
	goto BE
Br:
	Mk = o
	goto Bs
Bu:
	Mr = ac4
	goto Bv
Bw:
	sl = C
	goto Bx
By:
	ac7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(sk) {
		goto B6
	}
	Mt = p
B7:
	Mu = sj<<3 + Mt
	base.MemoryCopy(m, Mu, Mu+8, Ms)
	goto Bz
B6:
	Mt = ac7
	goto B7
BA:
	Mv = o
	goto BB
BC:
	Mx = 4
	goto BD
A1:
	Mz = 4
	goto A2
A3:
	*(*int32)(unsafe.Add(a, uint32(MA))) = 0
	goto A4
A5:
	MD = 4
	goto A6
A7:
	MF = eu
	goto A8
A9:
	if 1 < uint32(eu) {
		goto B8
	}
	MG = q
B9:
	adi = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if 1 < uint32(eu) {
		goto Ca
	}
	MH = MC
Cb:
	ss = MG
	MS = ME
	MT = MH
	goto Bj
B8:
	MG = o
	goto B9
Ca:
	MH = adi
	goto Cb
aN:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = mq
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(a4))) = mt
	goto cB
eQ:
	MR = a5 << 2
	if MR == 0 {
		mt = ms
		goto aN
	}
	base.MemoryCopy(m, ms, a4, MR)
	mt = ms
	goto aN
Bi:
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
	MP = sp << 2
	if MP != 0 {
		goto Cc
	}
Cd:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = sp
	MQ = sr << 2
	if base.B2i32(1073741823 < uint32(a5))|base.B2i32(2147483645 <= uint32(MQ)) == 0 {
		goto Ce
	}
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = MQ
	*(*int32)(unsafe.Add(a, uint32(hM)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hM+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Be:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ba:
	c9 = sp
	goto Bb
Bc:
	sq = MI
	goto Bd
Bf:
	sr = MJ
	goto Bg
Bh:
	if a5 == mq {
		goto cB
	}
	if 1073741822 < uint32(MI) {
		goto cC
	}
	ev = mq << 2
	if 2147483644 < uint32(ev) {
		goto cC
	}
	if uint32(a5) < 2 {
		goto Cf
	}
	if 1073741823 < uint32(a5) {
		goto cC
	}
	if uint32(sr<<2) < 2147483645 {
		goto Cg
	}
cC:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn193(m, 4, ev)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ch:
	m.StepsLeft = b - 1
	MO = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if MO != 0 {
		ms = MO
		goto eQ
	}
	goto aO
Cg:
	if ev == 0 {
		goto Ci
	}
	m.StepsLeft = b - 1
	MN = Fn1064(m, mr, ev)
	a = m.M
	b = m.StepsLeft
	if MN == 0 {
		goto aO
	}
	mt = MN
	goto aN
Cf:
	if ev == 0 {
		goto Ch
	}
	m.StepsLeft = b - 1
	MK = Fn1061(m, ev)
	a = m.M
	b = m.StepsLeft
	if MK == 0 {
		goto aO
	}
	ms = MK
	goto eQ
Ci:
	ML = 0
	m.StepsLeft = b - 1
	MM = Fn10868(m, 4, ML)
	a = m.M
	b = m.StepsLeft
	if MM == ML {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1062(m, mr)
	a = m.M
	b = m.StepsLeft
	mt = MM
	goto aN
Cc:
	base.MemoryCopy(m, a4, mr, MP)
	goto Cd
Ce:
	m.StepsLeft = b - 1
	Fn1062(m, mr)
	a = m.M
	b = m.StepsLeft
	goto cB
tn:
	m.StepsLeft = b - 1
	Fn412(m, c+32, M0, int32(uint32(mz)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	ads = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch ads - 1 {
	case 0, 2:
	default:
		aj = hN
		a6 = s
		a7 = t
		a8 = w
		a9 = A
		goto d
	}
	M1 = mz&1023 | -9216
	goto to
b7:
	aj = sD
	a6 = s
	a7 = t
	a8 = w
	a9 = A
	goto d
d9:
	M3 = c + 144
	mB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 65536 <= uint32(mB) {
		goto Cj
	}
	M4 = mB
Ck:
	m.StepsLeft = b - 1
	Fn412(m, c+8, M3, M4)
	a = m.M
	b = m.StepsLeft
	adv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	adw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch adw - 1 {
	case 0:
		goto Cl
	case 1, 2:
		sD = adv
		goto b7
	default:
		aj = mA
		a6 = s
		a7 = t
		a8 = w
		a9 = A
		goto d
	}
tp:
	mA = M2
	goto d9
Cj:
	m.StepsLeft = b - 1
	Fn412(m, c+16, M3, int32(uint32(mB)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	adu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	switch adu - 1 {
	case 0, 2:
	default:
		aj = mA
		a6 = s
		a7 = t
		a8 = w
		a9 = A
		goto d
	}
	M4 = mB&1023 | -9216
	goto Ck
Cl:
	sD = mA
	goto b7
nc:
	tf = eA
	goto nd
ne:
	M6 = hP
	goto nf
ng:
	ady = *(*int32)(unsafe.Add(a, uint32(V)))
	if 6 < uint32(hP) {
		goto Cm
	}
	M7 = V
Cn:
	ti = tf
	Nh = M5
	Ni = M7
	goto nq
Cm:
	M7 = ady
	goto Cn
aP:
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = mD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(V))) = mG
	goto bF
eR:
	Ng = ba << 3
	if Ng == 0 {
		mG = mF
		goto aP
	}
	base.MemoryCopy(m, mF, V, Ng)
	mG = mF
	goto aP
np:
	Ne = tg << 3
	if Ne != 0 {
		goto Co
	}
Cp:
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = tg
	Nf = th << 3
	if base.B2i32(536870911 < uint32(ba))|base.B2i32(2147483641 <= uint32(Nf)) == 0 {
		goto Cq
	}
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = Nf
	*(*int32)(unsafe.Add(a, uint32(hQ)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hQ+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nl:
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
nh:
	eB = tg
	goto ni
nj:
	hR = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eB)) % 32))
	goto nk
nm:
	th = M8
	goto nn
no:
	if ba == mD {
		goto bF
	}
	if 536870910 < uint32(hR) {
		goto cD
	}
	eC = mD << 3
	if 2147483640 < uint32(eC) {
		goto cD
	}
	if uint32(ba) < 7 {
		goto Cr
	}
	if 536870911 < uint32(ba) {
		goto cD
	}
	if uint32(th<<3) < 2147483641 {
		goto Cs
	}
cD:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn193(m, 8, eC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ct:
	m.StepsLeft = b - 1
	Nd = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Nd != 0 {
		mF = Nd
		goto eR
	}
	goto aQ
Cs:
	if eC == 0 {
		goto Cu
	}
	m.StepsLeft = b - 1
	Nc = Fn1064(m, mE, eC)
	a = m.M
	b = m.StepsLeft
	if Nc == 0 {
		goto aQ
	}
	mG = Nc
	goto aP
Cr:
	if eC == 0 {
		goto Ct
	}
	m.StepsLeft = b - 1
	M9 = Fn1061(m, eC)
	a = m.M
	b = m.StepsLeft
	if M9 == 0 {
		goto aQ
	}
	mF = M9
	goto eR
Cu:
	Na = 0
	m.StepsLeft = b - 1
	Nb = Fn10868(m, 8, Na)
	a = m.M
	b = m.StepsLeft
	if Nb == Na {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, mE)
	a = m.M
	b = m.StepsLeft
	mG = Nb
	goto aP
Co:
	base.MemoryCopy(m, V, mE, Ne)
	goto Cp
Cq:
	m.StepsLeft = b - 1
	Fn1062(m, mE)
	a = m.M
	b = m.StepsLeft
	goto bF
nr:
	tj = Nj
	goto ns
nt:
	Nk = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(hS) {
		goto Cv
	}
	Nl = y
Cw:
	Nm = hS
	tk = 4
	mH = tj
	mI = 0
	Nn = Nj
	No = adE
	Np = Nl
	tl = Nk
Cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = tk + Np
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq-4)))
	J = Nr & 16777215
	Ns = J - 768
	adF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(adF) <= uint32(Ns) {
		goto Cy
	}
	adQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	agH = int64(*(*uint16)(unsafe.Add(a, uint32(adQ+Ns<<1))))
	if J != 775 {
		goto aR
	}
	adR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+202)))
	if adR&1 != 0 {
		goto Cz
	}
aR:
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	ad6 = base.B2i32(6 < uint32(h1))
	if 6 < uint32(h1) {
		goto CA
	}
	tu = W
CB:
	Oa = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 6 < uint32(h1) {
		goto CC
	}
	Ob = 6
CD:
	if Oa != Ob {
		goto CE
	}
	ad8 = m.G0
	h2 = ad8 - 16
	m.G0 = h2
	tv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if 6 < uint32(bb) {
		goto CF
	}
	eD = bb
CG:
	if eD == -1 {
		goto eS
	}
	if eD != 0 {
		goto CH
	}
	h3 = 0
CI:
	if h3 == -1 {
		goto eS
	}
	mL = h3 + 1
	if uint32(mL) < uint32(eD) {
		goto CJ
	}
	mM = *(*int32)(unsafe.Add(a, uint32(r)))
	Od = 6
	if uint32(bb) <= uint32(Od) {
		goto CK
	}
	tw = bb
CL:
	if 6 <= uint32(h3) {
		goto CM
	}
	if 7 <= uint32(bb) {
		goto CN
	}
cE:
	m.G0 = h2 + 16
	ad9 = *(*int32)(unsafe.Add(a, uint32(S)))
	aea = *(*int32)(unsafe.Add(a, uint32(r)))
	tx = S
	Om = ad9
	On = aea
CO:
	*(*int64)(unsafe.Add(a, uint32(On+Om<<3))) = agH<<16 | 1280
	*(*int32)(unsafe.Add(a, uint32(i))) = 65535
	aeb = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = aeb + 1
	aec = *(*int32)(unsafe.Add(a, uint32(f)+120))
	aed = *(*int32)(unsafe.Add(a, uint32(f)+116))
	aee = *(*int32)(unsafe.Add(a, uint32(f)+112))
	eF = aee
	ty = aec
	tz = aed
CP:
	aef = base.B2i32(7 < uint32(eF))
	if 7 < uint32(eF) {
		goto CQ
	}
	Oo = y
CR:
	Op = mI + 1
	if 7 < uint32(eF) {
		goto CS
	}
	tA = eF
CT:
	if uint32(Op) < uint32(tA) {
		Nm = eF
		tk = tk + 4
		mH = tA
		mI = Op
		Nn = ty
		No = aef
		Np = Oo
		tl = tz
		goto Cx
	}
	goto nu
Cv:
	Nl = Nk
	goto Cw
Cz:
	if uint32(mH) <= uint32(mI+1) {
		goto aR
	}
	ad5 = *(*int32)(unsafe.Add(a, uint32(Nq)))
	N9 = ad5&16777215 - 768
	if 3 < uint32(N9) {
		goto aR
	}
	if N9 != 2 {
		eF = Nm
		ty = Nn
		tz = tl
		goto CP
	}
	goto aR
CU:
	da = hU + 36
	hV = *(*int32)(unsafe.Add(a, uint32(da)+20))
	adS = *(*int32)(unsafe.Add(a, uint32(da)+16))
	ND = *(*int32)(unsafe.Add(a, uint32(da)+28))
	if uint32(J) < uint32(ND) {
		goto CV
	}
	cm = hV - 2
x:
	if uint32(cm) < uint32(hV) {
		goto CW
	}
	NR = da
CX:
	NS = *(*int32)(unsafe.Add(a, uint32(NR)))
	if NS != 192 {
		n = i
		c = f
		cV = NS
		G = J
		e = r
		P = k
		Q = hU
		g = S
		j = W
		o = ak
		dV = X
		dW = cl
		p = l
		u = x
		v = y
		C = z
		q = al
		dX = bC
		dY = am
		H = an
		N = ao
		R = T
		goto P
	}
	NT = *(*int32)(unsafe.Add(a, uint32(i)+100))
	db = NT + 36
	hY = *(*int32)(unsafe.Add(a, uint32(db)+20))
	adY = *(*int32)(unsafe.Add(a, uint32(db)+16))
	NU = *(*int32)(unsafe.Add(a, uint32(db)+28))
	if uint32(J) < uint32(NU) {
		goto CY
	}
	cn = hY - 2
y:
	if uint32(cn) < uint32(hY) {
		goto CZ
	}
	N8 = db
C0:
	ad4 = *(*int32)(unsafe.Add(a, uint32(N8)))
	n = i
	c = f
	cV = ad4
	G = J
	e = r
	P = k
	Q = NT
	g = S
	j = W
	o = ak
	dV = X
	dW = cl
	p = l
	u = x
	v = y
	C = z
	q = al
	dX = bC
	dY = am
	H = an
	N = ao
	R = T
	goto P
Cy:
	Nt = f + 112
	if No&1 != 0 {
		goto C1
	}
	Nu = 0
C2:
	*(*int32)(unsafe.Add(a, uint32(Nt+Nu))) = 0
	mJ = mI + 1
	if mJ != mH {
		goto C3
	}
C4:
	hU = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if 4095 < uint32(J) {
		goto CU
	}
	adJ = *(*int32)(unsafe.Add(a, uint32(hU)+52))
	NA = Nr & 63
	NB = int32(uint32(J)>>6) << 1
	adK = *(*int32)(unsafe.Add(a, uint32(hU)+40))
	adL = int32(*(*uint16)(unsafe.Add(a, uint32(NB+adK))))
	NC = *(*int32)(unsafe.Add(a, uint32(adJ+(NA+adL)<<2)))
	if NC != 192 {
		n = i
		c = f
		cV = NC
		G = J
		e = r
		P = k
		Q = hU
		g = S
		j = W
		o = ak
		dV = X
		dW = cl
		p = l
		u = x
		v = y
		C = z
		q = al
		dX = bC
		dY = am
		H = an
		N = ao
		R = T
		goto P
	}
	tn = *(*int32)(unsafe.Add(a, uint32(i)+100))
	adM = *(*int32)(unsafe.Add(a, uint32(tn)+52))
	adN = *(*int32)(unsafe.Add(a, uint32(tn)+40))
	adO = int32(*(*uint16)(unsafe.Add(a, uint32(adN+NB))))
	adP = *(*int32)(unsafe.Add(a, uint32(adM+(NA+adO)<<2)))
	n = i
	c = f
	cV = adP
	G = J
	e = r
	P = k
	Q = tn
	g = S
	j = W
	o = ak
	dV = X
	dW = cl
	p = l
	u = x
	v = y
	C = z
	q = al
	dX = bC
	dY = am
	H = an
	N = ao
	R = T
	goto P
C1:
	Nu = 8
	goto C2
C3:
	Nv = mH - mJ
	adG = *(*int32)(unsafe.Add(a, uint32(f)+120))
	hT = *(*int32)(unsafe.Add(a, uint32(f)+112))
	adH = base.B2i32(7 < uint32(hT))
	if 7 < uint32(hT) {
		goto C5
	}
	mK = hT
C6:
	if mK != mJ {
		goto C7
	}
	Ny = hT
C8:
	if 8 <= uint32(Ny) {
		goto C9
	}
	Nz = 0
Da:
	*(*int32)(unsafe.Add(a, uint32(Nt+Nz))) = Nv + mK
	goto C4
C5:
	mK = adG
	goto C6
C7:
	Nw = Nv << 2
	if Nw != 0 {
		goto Db
	}
Dc:
	adI = *(*int32)(unsafe.Add(a, uint32(f)+112))
	Ny = adI
	goto C8
Db:
	if 7 < uint32(hT) {
		goto Dd
	}
	tm = y
De:
	Nx = 2
	base.MemoryCopy(m, tm+mK<<(uint(Nx)%32), tm+mJ<<(uint(Nx)%32), Nw)
	goto Dc
Dd:
	tm = tl
	goto De
C9:
	Nz = 8
	goto Da
eT:
	cm = NQ + J&15
	goto x
Df:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CV:
	adT = int32(*(*uint8)(unsafe.Add(a, uint32(da)+44)))
	if adT != 0 {
		goto Dg
	}
	NE = 1020
Dh:
	NF = NE + int32(uint32(J)>>14)
	hW = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if uint32(hW) <= uint32(NF) {
		cm = hV - 1
		goto x
	}
	NG = 1
	NH = hV - NG
	hX = *(*int32)(unsafe.Add(a, uint32(da)+4))
	adU = int32(*(*uint16)(unsafe.Add(a, uint32(hX+NF<<(uint(NG)%32)))))
	NI = adU + int32(uint32(J)>>9)&31
	if uint32(hW) <= uint32(NI) {
		cm = NH
		goto x
	}
	to = int32(uint32(J) >> 4)
	NJ = to & 31
	NK = int32(*(*int16)(unsafe.Add(a, uint32(hX+NI<<1))))
	NL = NK & 65535
	if 0 <= NK {
		goto Di
	}
	NN = hV - 1
	tp = NL&32767 + (to&24 | int32(uint32(NJ)>>3))
	if uint32(hW) <= uint32(tp) {
		cm = NN
		goto x
	}
	NO = to & 7
	NP = NO + tp + 1
	if uint32(hW) <= uint32(NP) {
		cm = NN
		goto x
	}
	tq = 1
	adW = int32(*(*uint16)(unsafe.Add(a, uint32(hX+NP<<(uint(tq)%32)))))
	adX = int32(*(*uint16)(unsafe.Add(a, uint32(hX+tp<<(uint(tq)%32)))))
	NQ = adW | adX<<(uint(NO<<(uint(tq)%32)+2)%32)&196608
	goto eT
Dg:
	if uint32(ND) < 4097 {
		goto Df
	}
	NE = 64
	goto Dh
Di:
	NM = NL + NJ
	if uint32(hW) <= uint32(NM) {
		cm = NH
		goto x
	}
	adV = int32(*(*uint16)(unsafe.Add(a, uint32(hX+NM<<1))))
	NQ = adV
	goto eT
CW:
	NR = adS + cm<<2
	goto CX
eU:
	cn = N7 + J&15
	goto y
Dj:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CY:
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(db)+44)))
	if adZ != 0 {
		goto Dk
	}
	NV = 1020
Dl:
	NW = NV + int32(uint32(J)>>14)
	hZ = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if uint32(hZ) <= uint32(NW) {
		cn = hY - 1
		goto y
	}
	NX = 1
	NY = hY - NX
	h0 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	ad0 = int32(*(*uint16)(unsafe.Add(a, uint32(h0+NW<<(uint(NX)%32)))))
	NZ = ad0 + int32(uint32(J)>>9)&31
	if uint32(hZ) <= uint32(NZ) {
		cn = NY
		goto y
	}
	tr = int32(uint32(J) >> 4)
	N0 = tr & 31
	N1 = int32(*(*int16)(unsafe.Add(a, uint32(h0+NZ<<1))))
	N2 = N1 & 65535
	if 0 <= N1 {
		goto Dm
	}
	N4 = hY - 1
	ts = N2&32767 + (tr&24 | int32(uint32(N0)>>3))
	if uint32(hZ) <= uint32(ts) {
		cn = N4
		goto y
	}
	N5 = tr & 7
	N6 = N5 + ts + 1
	if uint32(hZ) <= uint32(N6) {
		cn = N4
		goto y
	}
	tt = 1
	ad2 = int32(*(*uint16)(unsafe.Add(a, uint32(h0+N6<<(uint(tt)%32)))))
	ad3 = int32(*(*uint16)(unsafe.Add(a, uint32(h0+ts<<(uint(tt)%32)))))
	N7 = ad2 | ad3<<(uint(N5<<(uint(tt)%32)+2)%32)&196608
	goto eU
Dk:
	if uint32(NU) < 4097 {
		goto Dj
	}
	NV = 64
	goto Dl
Dm:
	N3 = N2 + N0
	if uint32(hZ) <= uint32(N3) {
		cn = NY
		goto y
	}
	ad1 = int32(*(*uint16)(unsafe.Add(a, uint32(h0+N3<<1))))
	N7 = ad1
	goto eU
CZ:
	N8 = adY + cn<<2
	goto C0
CA:
	tu = S
	goto CB
CC:
	Ob = h1
	goto CD
CE:
	ad7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 6 < uint32(h1) {
		goto Dn
	}
	Oc = r
Do:
	tx = tu
	Om = Oa
	On = Oc
	goto CO
Dn:
	Oc = ad7
	goto Do
aS:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = mL
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(r))) = mO
	goto cE
eV:
	Ol = bb << 3
	if Ol == 0 {
		mO = mN
		goto aS
	}
	base.MemoryCopy(m, mN, r, Ol)
	mO = mN
	goto aS
CN:
	Oj = tv << 3
	if Oj != 0 {
		goto Dp
	}
Dq:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = tv
	Ok = tw << 3
	if base.B2i32(536870911 < uint32(bb))|base.B2i32(2147483641 <= uint32(Ok)) == 0 {
		goto Dr
	}
	*(*int32)(unsafe.Add(a, uint32(h2)+12)) = Ok
	*(*int32)(unsafe.Add(a, uint32(h2)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, h2+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CJ:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CF:
	eD = tv
	goto CG
CH:
	h3 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eD)) % 32))
	goto CI
CK:
	tw = Od
	goto CL
CM:
	if bb == mL {
		goto cE
	}
	if 536870910 < uint32(h3) {
		goto cF
	}
	eE = mL << 3
	if 2147483640 < uint32(eE) {
		goto cF
	}
	if uint32(bb) < 7 {
		goto Ds
	}
	if 536870911 < uint32(bb) {
		goto cF
	}
	if uint32(tw<<3) < 2147483641 {
		goto Dt
	}
cF:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn193(m, 8, eE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Du:
	m.StepsLeft = b - 1
	Oi = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Oi != 0 {
		mN = Oi
		goto eV
	}
	goto aT
Dt:
	if eE == 0 {
		goto Dv
	}
	m.StepsLeft = b - 1
	Oh = Fn1064(m, mM, eE)
	a = m.M
	b = m.StepsLeft
	if Oh == 0 {
		goto aT
	}
	mO = Oh
	goto aS
Ds:
	if eE == 0 {
		goto Du
	}
	m.StepsLeft = b - 1
	Oe = Fn1061(m, eE)
	a = m.M
	b = m.StepsLeft
	if Oe == 0 {
		goto aT
	}
	mN = Oe
	goto eV
Dv:
	Of = 0
	m.StepsLeft = b - 1
	Og = Fn10868(m, 8, Of)
	a = m.M
	b = m.StepsLeft
	if Og == Of {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1062(m, mM)
	a = m.M
	b = m.StepsLeft
	mO = Og
	goto aS
Dp:
	base.MemoryCopy(m, r, mM, Oj)
	goto Dq
Dr:
	m.StepsLeft = b - 1
	Fn1062(m, mM)
	a = m.M
	b = m.StepsLeft
	goto cE
CQ:
	Oo = tz
	goto CR
CS:
	tA = ty
	goto CT
eW:
	aer = *(*int32)(unsafe.Add(a, uint32(z)))
	if 10 < uint32(tE) {
		goto Dw
	}
	OD = tE
Dx:
	if OD != 0 {
		goto cG
	}
	tF = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aes = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if tF == aes {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = tF + 2
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(tF))))
	if uint32((h4 - -8192)&65535) <= 63487 {
		goto Dy
	}
	OF = h4 & 65535
	if 56319 < uint32(OF) {
		goto cH
	}
	tG = *(*int32)(unsafe.Add(a, uint32(T)))
	aex = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if tG == aex {
		goto cH
	}
	OG = int32(*(*uint16)(unsafe.Add(a, uint32(tG))))
	if OG&64512 != 56320 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = tG + 2
	aey = *(*int32)(unsafe.Add(a, uint32(T)+8))
	OH = OF<<10 + OG - 56613888
	m.StepsLeft = b - 1
	aez = Fn256(m, aey, OH)
	a = m.M
	b = m.StepsLeft
	OJ = OH
	OK = aez
Dz:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = OK
	*(*int32)(unsafe.Add(a, uint32(f))) = OJ
	aeE = *(*int32)(unsafe.Add(a, uint32(f)))
	aeF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mS = aeE
	h5 = aeF
DA:
	if mS == 1114112 {
		goto cG
	}
	if h5&1073741312 == 55296 {
		goto DB
	}
	OL = 0
DC:
	if h5&1073741568 == 55552 {
		goto DD
	}
	OM = OL | mS
DE:
	h6 = *(*int32)(unsafe.Add(a, uint32(x)))
	aeG = base.B2i32(10 < uint32(h6))
	if 10 < uint32(h6) {
		goto DF
	}
	tH = x
DG:
	ON = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 10 < uint32(h6) {
		goto DH
	}
	OO = 10
DI:
	if ON != OO {
		goto DJ
	}
	aeI = m.G0
	h7 = aeI - 16
	m.G0 = h7
	tI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+80))
	if 10 < uint32(bc) {
		goto DK
	}
	eH = bc
DL:
	if eH == -1 {
		goto eX
	}
	if eH != 0 {
		goto DM
	}
	h8 = 0
DN:
	if h8 == -1 {
		goto eX
	}
	mT = h8 + 1
	if uint32(mT) < uint32(eH) {
		goto DO
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l)))
	OQ = 10
	if uint32(bc) <= uint32(OQ) {
		goto DP
	}
	tJ = bc
DQ:
	if 10 <= uint32(h8) {
		goto DR
	}
	if 11 <= uint32(bc) {
		goto DS
	}
cI:
	m.G0 = h7 + 16
	aeJ = *(*int32)(unsafe.Add(a, uint32(z)))
	aeK = *(*int32)(unsafe.Add(a, uint32(l)))
	tK = z
	OZ = aeJ
	O0 = aeK
DT:
	O1 = O0 + OZ<<3
	*(*int32)(unsafe.Add(a, uint32(O1)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(O1))) = OM
	aeL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = aeL + 1
cG:
	if bC == 0 {
		goto cJ
	}
	aeM = *(*int32)(unsafe.Add(a, uint32(z)))
	mX = *(*int32)(unsafe.Add(a, uint32(x)))
	aeN = base.B2i32(10 < uint32(mX))
	if 10 < uint32(mX) {
		goto DU
	}
	O2 = mX
DV:
	if O2 == 0 {
		goto cJ
	}
	aeO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 10 < uint32(mX) {
		goto DW
	}
	O3 = l
DX:
	aeP = *(*int32)(unsafe.Add(a, uint32(O3)+4))
	if aeP&1073741312 != 55296 {
		goto cJ
	}
	O4 = aeN
DY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if O4&1 != 0 {
		goto DZ
	}
	O5 = l
D0:
	aeR = *(*int32)(unsafe.Add(a, uint32(O5)+4))
	if aeR&1073741312 == 55296 {
		goto D1
	}
D2:
	ag = 0
	agj = *(*int32)(unsafe.Add(a, uint32(f)+120))
	n3 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	agk = base.B2i32(7 < uint32(n3))
	if 7 < uint32(n3) {
		goto D3
	}
	t9 = n3
D4:
	if uint32(t9) <= 1 {
		X = ag
		cl = ag
		bC = ag
		goto Q
	}
	agl = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(n3) {
		goto D5
	}
	SS = y
D6:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+96))
	ST = t9 << 2
	n4 = SS
D7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ua = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 4278190080 <= uint32(ua) {
		goto D8
	}
D9:
	Ta = 4
	Tb = ST - Ta
	if Tb != 0 {
		ST = Tb
		n4 = n4 + Ta
		goto D7
	}
	agx = *(*int32)(unsafe.Add(a, uint32(f)+120))
	iX = *(*int32)(unsafe.Add(a, uint32(f)+112))
	agy = base.B2i32(7 < uint32(iX))
	if 7 < uint32(iX) {
		goto Ea
	}
	ah = iX
Eb:
	if uint32(ah) < 2 {
		X = ag
		cl = ag
		bC = ag
		goto Q
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(iX) {
		goto Ec
	}
	dc = y
Ed:
	if 21 <= uint32(ah) {
		goto Ee
	}
	if 7 < uint32(iX) {
		goto Ef
	}
	Te = k
Eg:
	uk = Te
	um = dc
	iY = uk
	ul = um
Eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(iY)))
	Tg = 24
	Th = int32(uint32(Tf) >> (uint(Tg) % 32))
	Ti = *(*int32)(unsafe.Add(a, uint32(ul)))
	if uint32(Th) < uint32(int32(uint32(Ti)>>(uint(Tg)%32))) {
		goto Ei
	}
Ej:
	Tn = iY + 4
	if dc+ah<<2 != Tn {
		uk = Tn
		um = iY
		iY = uk
		ul = um
		goto Eh
	}
	X = ag
	cl = ag
	bC = ag
	goto Q
eY:
	if 10 < uint32(OB) {
		goto Ek
	}
	OC = x
El:
	*(*int32)(unsafe.Add(a, uint32(OC))) = Oy + mR
	aeq = *(*int32)(unsafe.Add(a, uint32(x)))
	tE = aeq
	goto eW
Em:
	aep = m.G0
	cp = aep - 32
	m.G0 = cp
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = mP
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = mP
	TP = 154618822656
	*(*int64)(unsafe.Add(a, uint32(cp)+24)) = base.I64_extend_i32_u(cp+8) | TP
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = base.I64_extend_i32_u(cp+12) | TP
	m.StepsLeft = b - 1
	Fn197(m, 8389145, cp+16, 21664036)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nv:
	aeg = *(*int32)(unsafe.Add(a, uint32(i)+116))
	aeh = base.B2i32(10 < uint32(co))
	if 10 < uint32(co) {
		goto En
	}
	Or = l
Eo:
	aei = *(*int32)(unsafe.Add(a, uint32(i)))
	if 10 < uint32(co) {
		goto Ep
	}
	mP = co
Eq:
	tB = Or
	tC = mP
	Os = aei
	Ot = X
Er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tC == 0 {
		goto Em
	}
	aej = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Os
	Ou = aej & 16777215
	*(*int32)(unsafe.Add(a, uint32(i))) = Ou
	Ov = 1
	Ow = Ot - Ov
	if Ow != 0 {
		tB = tB + 8
		tC = tC - Ov
		Os = Ou
		Ot = Ow
		goto Er
	}
	goto nw
En:
	Or = aeg
	goto Eo
Ep:
	mP = Oq
	goto Eq
nx:
	mQ = Oq
	goto ny
nz:
	if 10 < uint32(co) {
		goto Es
	}
	Ox = x
Et:
	*(*int32)(unsafe.Add(a, uint32(Ox))) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(x)))
	if mQ == X {
		tE = eG
		goto eW
	}
	Oy = mQ - X
	ael = *(*int32)(unsafe.Add(a, uint32(z)))
	aem = base.B2i32(10 < uint32(eG))
	if 10 < uint32(eG) {
		goto Eu
	}
	mR = eG
Ev:
	if X == mR {
		OB = eG
		goto eY
	}
	Oz = Oy << 3
	if Oz != 0 {
		goto Ew
	}
Ex:
	aeo = *(*int32)(unsafe.Add(a, uint32(x)))
	OB = aeo
	goto eY
Es:
	Ox = z
	goto Et
Eu:
	mR = ael
	goto Ev
Ew:
	aen = *(*int32)(unsafe.Add(a, uint32(l)))
	if 10 < uint32(eG) {
		goto Ey
	}
	tD = l
Ez:
	OA = 3
	base.MemoryCopy(m, tD+mR<<(uint(OA)%32), tD+X<<(uint(OA)%32), Oz)
	goto Ex
Ey:
	tD = aen
	goto Ez
Ek:
	OC = z
	goto El
Dw:
	OD = aer
	goto Dx
Dy:
	OE = *(*int32)(unsafe.Add(a, uint32(i)+96))
	aet = *(*int32)(unsafe.Add(a, uint32(OE)+16))
	aeu = *(*int32)(unsafe.Add(a, uint32(OE)+4))
	aev = int32(*(*uint16)(unsafe.Add(a, uint32(aeu+int32(uint32(h4)>>5)&2046))))
	aew = *(*int32)(unsafe.Add(a, uint32(aet+(aev+h4&63)<<2)))
	mS = h4
	h5 = aew
	goto DA
cH:
	OI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aeA = *(*int32)(unsafe.Add(a, uint32(OI)+4))
	aeB = int32(*(*uint16)(unsafe.Add(a, uint32(aeA)+2046)))
	aeC = *(*int32)(unsafe.Add(a, uint32(OI)+16))
	aeD = *(*int32)(unsafe.Add(a, uint32(aeB<<2+aeC+244)))
	OJ = 65533
	OK = aeD
	goto Dz
DB:
	OL = h5 << 24
	goto DC
DD:
	OM = mS | -16777216
	goto DE
DF:
	tH = z
	goto DG
DH:
	OO = h6
	goto DI
DJ:
	aeH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 10 < uint32(h6) {
		goto EA
	}
	OP = l
EB:
	tK = tH
	OZ = ON
	O0 = OP
	goto DT
EA:
	OP = aeH
	goto EB
aU:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = mT
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(l))) = mW
	goto cI
eZ:
	OY = bc << 3
	if OY == 0 {
		mW = mV
		goto aU
	}
	base.MemoryCopy(m, mV, l, OY)
	mW = mV
	goto aU
DS:
	OW = tI << 3
	if OW != 0 {
		goto EC
	}
ED:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = tI
	OX = tJ << 3
	if base.B2i32(536870911 < uint32(bc))|base.B2i32(2147483645 <= uint32(OX)) == 0 {
		goto EE
	}
	*(*int32)(unsafe.Add(a, uint32(h7)+12)) = OX
	*(*int32)(unsafe.Add(a, uint32(h7)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, h7+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
DO:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
DK:
	eH = tI
	goto DL
DM:
	h8 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eH)) % 32))
	goto DN
DP:
	tJ = OQ
	goto DQ
DR:
	if bc == mT {
		goto cI
	}
	if 536870910 < uint32(h8) {
		goto cK
	}
	eI = mT << 3
	if 2147483644 < uint32(eI) {
		goto cK
	}
	if uint32(bc) < 11 {
		goto EF
	}
	if 536870911 < uint32(bc) {
		goto cK
	}
	if uint32(tJ<<3) < 2147483645 {
		goto EG
	}
cK:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	Fn193(m, 4, eI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EH:
	m.StepsLeft = b - 1
	OV = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if OV != 0 {
		mV = OV
		goto eZ
	}
	goto aV
EG:
	if eI == 0 {
		goto EI
	}
	m.StepsLeft = b - 1
	OU = Fn1064(m, mU, eI)
	a = m.M
	b = m.StepsLeft
	if OU == 0 {
		goto aV
	}
	mW = OU
	goto aU
EF:
	if eI == 0 {
		goto EH
	}
	m.StepsLeft = b - 1
	OR = Fn1061(m, eI)
	a = m.M
	b = m.StepsLeft
	if OR == 0 {
		goto aV
	}
	mV = OR
	goto eZ
EI:
	OS = 0
	m.StepsLeft = b - 1
	OT = Fn10868(m, 4, OS)
	a = m.M
	b = m.StepsLeft
	if OT == OS {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn1062(m, mU)
	a = m.M
	b = m.StepsLeft
	mW = OT
	goto aU
EC:
	base.MemoryCopy(m, l, mU, OW)
	goto ED
EE:
	m.StepsLeft = b - 1
	Fn1062(m, mU)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	goto th
DU:
	O2 = aeM
	goto DV
DW:
	O3 = aeO
	goto DX
DZ:
	O5 = aeQ
	goto D0
D1:
	tL = f + 144
	aeS = m.G0
	h9 = aeS - 16
	m.G0 = h9
	aeT = *(*int32)(unsafe.Add(a, uint32(i)+120))
	ia = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aeU = base.B2i32(10 < uint32(ia))
	if 10 < uint32(ia) {
		goto EJ
	}
	tM = ia
EK:
	if tM != 0 {
		goto EL
	}
	Pk = 0
EM:
	*(*int32)(unsafe.Add(a, uint32(tL))) = Pk
	m.G0 = h9 + 16
	afb = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if afb != 0 {
		goto EN
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 21663872)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EJ:
	tM = aeT
	goto EK
EL:
	ib = i + 120
	mY = i + 196
	if 10 < uint32(ia) {
		goto EO
	}
	O6 = mY
EP:
	O7 = tM - 1
	*(*int32)(unsafe.Add(a, uint32(O6))) = O7
	eJ = i + 116
	aeV = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 10 < uint32(ia) {
		goto EQ
	}
	ic = eJ
ER:
	aeW = *(*int32)(unsafe.Add(a, uint32(ic)))
	aeX = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	O8 = O7 << 3
	if O8 != 0 {
		goto ES
	}
ET:
	aeY = *(*int32)(unsafe.Add(a, uint32(ib)))
	O9 = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 10 < uint32(O9) {
		goto EU
	}
	Pa = O9
EV:
	if Pa != 0 {
		goto cL
	}
	tN = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aeZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if tN == aeZ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = tN + 2
	id = int32(*(*uint16)(unsafe.Add(a, uint32(tN))))
	if uint32((id - -8192)&65535) <= 63487 {
		goto EW
	}
	m.StepsLeft = b - 1
	Fn265(m, h9+8, i+88, id)
	a = m.M
	b = m.StepsLeft
	ae4 = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	ae5 = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	mZ = ae4
	ie = ae5
EX:
	if mZ == 1114112 {
		goto cL
	}
	if ie&1073741312 == 55296 {
		goto EY
	}
	Pc = 0
EZ:
	if ie&1073741568 == 55552 {
		goto E0
	}
	Pd = Pc | mZ
E1:
	ig = *(*int32)(unsafe.Add(a, uint32(mY)))
	ae6 = base.B2i32(10 < uint32(ig))
	if 10 < uint32(ig) {
		goto E2
	}
	tO = mY
E3:
	Pe = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 10 < uint32(ig) {
		goto E4
	}
	Pf = 10
E5:
	if Pe != Pf {
		goto E6
	}
	m.StepsLeft = b - 1
	Fn258(m, eJ)
	a = m.M
	b = m.StepsLeft
	ae8 = *(*int32)(unsafe.Add(a, uint32(ib)))
	ae9 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	tP = ib
	Ph = ae8
	Pi = ae9
E7:
	Pj = Pi + Ph<<3
	*(*int32)(unsafe.Add(a, uint32(Pj)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(Pj))) = Pd
	afa = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = afa + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(tL)+8)) = aeX
	*(*int32)(unsafe.Add(a, uint32(tL)+4)) = aeW
	Pk = 1
	goto EM
EO:
	O6 = ib
	goto EP
EQ:
	ic = aeV
	goto ER
ES:
	base.MemoryCopy(m, ic, ic+8, O8)
	goto ET
EU:
	Pa = aeY
	goto EV
EW:
	Pb = *(*int32)(unsafe.Add(a, uint32(i)+96))
	ae0 = *(*int32)(unsafe.Add(a, uint32(Pb)+16))
	ae1 = *(*int32)(unsafe.Add(a, uint32(Pb)+4))
	ae2 = int32(*(*uint16)(unsafe.Add(a, uint32(ae1+int32(uint32(id)>>5)&2046))))
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae0+(ae2+id&63)<<2)))
	mZ = id
	ie = ae3
	goto EX
EY:
	Pc = ie << 24
	goto EZ
E0:
	Pd = mZ | -16777216
	goto E1
E2:
	tO = ib
	goto E3
E4:
	Pf = ig
	goto E5
E6:
	ae7 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 10 < uint32(ig) {
		goto E8
	}
	Pg = eJ
E9:
	tP = tO
	Ph = Pe
	Pi = Pg
	goto E7
E8:
	Pg = ae7
	goto E9
e:
	agg = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = agg + 1
	agh = *(*int32)(unsafe.Add(a, uint32(z)))
	t8 = *(*int32)(unsafe.Add(a, uint32(x)))
	agi = base.B2i32(10 < uint32(t8))
	if 10 < uint32(t8) {
		goto Fa
	}
	SR = t8
Fb:
	if SR != 0 {
		O4 = agi
		goto DY
	}
	goto D2
EN:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+112))
	eL = 7
	afc = base.B2i32(uint32(eL) < uint32(eK))
	if uint32(eL) < uint32(eK) {
		goto Fc
	}
	bd = eL
Fd:
	afd = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if uint32(eL) < uint32(eK) {
		goto Fe
	}
	be = y
Ff:
	bf = f + 112
	if uint32(eL) < uint32(eK) {
		goto Fg
	}
	bg = bf
Fh:
	if uint32(eL) < uint32(eK) {
		goto Fi
	}
	Pl = 0
Fj:
	K = *(*int32)(unsafe.Add(a, uint32(Pl+bf)))
	tQ = *(*int32)(unsafe.Add(a, uint32(f)+148))
	Pm = tQ & 16777215
	Pn = Pm - 832
	if 3138 <= uint32(Pn) {
		goto Fk
	}
	switch Pn {
	case 0:
		goto Fl
	case 1:
		goto Fm
	case 2:
		goto Fn
	case 3:
		goto Fo
	case 4:
		goto Fp
	default:
	}
	switch Pm - 3955 {
	case 0:
		goto Fq
	default:
	case 2:
		goto Fr
	case 14:
		goto Fs
	}
Fn:
	if K == bd {
		goto Ft
	}
	PP = bg
	PQ = K
	PR = be
Fu:
	*(*int32)(unsafe.Add(a, uint32(PR+PQ<<2))) = tQ
	bu = PP
	goto e
Fc:
	bd = eK
	goto Fd
Fe:
	be = afd
	goto Ff
Fg:
	bg = k
	goto Fh
Fi:
	Pl = 8
	goto Fj
Fk:
	if K == bd {
		goto Fv
	}
	PA = bg
	PB = K
	PC = be
Fw:
	*(*int32)(unsafe.Add(a, uint32(PC+PB<<2))) = tQ
	bu = PA
	goto e
Fv:
	afe = m.G0
	ih = afe - 16
	m.G0 = ih
	aff = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 7 < uint32(bh) {
		goto Fx
	}
	m0 = bh
Fy:
	if m0 == -1 {
		goto e0
	}
	if m0 != 0 {
		goto Fz
	}
	ii = 0
FA:
	if ii == -1 {
		goto e0
	}
	m1 = ii + 1
	Po = 8
	if uint32(Po) <= uint32(bh) {
		goto FB
	}
	Pp = 0
FC:
	ij = *(*int32)(unsafe.Add(a, uint32(bf+Pp)))
	if uint32(m1) < uint32(ij) {
		goto FD
	}
	Pq = f + 116
	m2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Pr = 7
	if uint32(bh) <= uint32(Pr) {
		goto FE
	}
	tR = bh
FF:
	if 7 <= uint32(ii) {
		goto FG
	}
	if 8 <= uint32(bh) {
		goto FH
	}
cM:
	m.G0 = ih + 16
	afg = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afh = *(*int32)(unsafe.Add(a, uint32(f)+116))
	PA = k
	PB = afg
	PC = afh
	goto Fw
aW:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = ij
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = m4
	*(*int32)(unsafe.Add(a, uint32(bf))) = m1
	goto cM
e1:
	Pz = ij << 2
	if Pz == 0 {
		m4 = m3
		goto aW
	}
	base.MemoryCopy(m, m3, Pq, Pz)
	m4 = m3
	goto aW
FH:
	Px = ij << 2
	if Px != 0 {
		goto FI
	}
FJ:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ij
	Py = tR << 2
	if base.B2i32(1073741823 < uint32(bh))|base.B2i32(2147483645 <= uint32(Py)) == 0 {
		goto FK
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = Py
	*(*int32)(unsafe.Add(a, uint32(ih)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ih+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FD:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fx:
	m0 = aff
	goto Fy
Fz:
	ii = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(m0)) % 32))
	goto FA
FB:
	Pp = Po
	goto FC
FE:
	tR = Pr
	goto FF
FG:
	if bh == m1 {
		goto cM
	}
	if 1073741822 < uint32(ii) {
		goto cN
	}
	eM = m1 << 2
	if 2147483644 < uint32(eM) {
		goto cN
	}
	if uint32(bh) < 8 {
		goto FL
	}
	if 1073741823 < uint32(bh) {
		goto cN
	}
	if uint32(tR<<2) < 2147483645 {
		goto FM
	}
cN:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn193(m, 4, eM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FN:
	m.StepsLeft = b - 1
	Pw = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Pw != 0 {
		m3 = Pw
		goto e1
	}
	goto aX
FM:
	if eM == 0 {
		goto FO
	}
	m.StepsLeft = b - 1
	Pv = Fn1064(m, m2, eM)
	a = m.M
	b = m.StepsLeft
	if Pv == 0 {
		goto aX
	}
	m4 = Pv
	goto aW
FL:
	if eM == 0 {
		goto FN
	}
	m.StepsLeft = b - 1
	Ps = Fn1061(m, eM)
	a = m.M
	b = m.StepsLeft
	if Ps == 0 {
		goto aX
	}
	m3 = Ps
	goto e1
FO:
	Pt = 0
	m.StepsLeft = b - 1
	Pu = Fn10868(m, 4, Pt)
	a = m.M
	b = m.StepsLeft
	if Pu == Pt {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1062(m, m2)
	a = m.M
	b = m.StepsLeft
	m4 = Pu
	goto aW
FI:
	base.MemoryCopy(m, Pq, m2, Px)
	goto FJ
FK:
	m.StepsLeft = b - 1
	Fn1062(m, m2)
	a = m.M
	b = m.StepsLeft
	goto cM
Fs:
	if K == bd {
		goto FP
	}
	t6 = bg
	Su = K
	Sv = be
FQ:
	*(*int32)(unsafe.Add(a, uint32(Sv+Su<<2))) = -2130702479
	af9 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = af9 + 1
	Sw = f + 112
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	aga = base.B2i32(7 < uint32(e1))
	if 7 < uint32(e1) {
		goto FR
	}
	Sx = 0
FS:
	Sy = *(*int32)(unsafe.Add(a, uint32(Sw+Sx)))
	if 7 < uint32(e1) {
		goto FT
	}
	Sz = 7
FU:
	if Sy != Sz {
		goto FV
	}
	cB = f + 112
	agc = m.G0
	iR = agc - 16
	m.G0 = iR
	agd = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 7 < uint32(bt) {
		goto FW
	}
	nY = bt
FX:
	if nY == -1 {
		goto e2
	}
	if nY != 0 {
		goto FY
	}
	iS = 0
FZ:
	if iS == -1 {
		goto e2
	}
	nZ = iS + 1
	SC = 8
	if uint32(SC) <= uint32(bt) {
		goto F0
	}
	SD = 0
F1:
	iT = *(*int32)(unsafe.Add(a, uint32(cB+SD)))
	if uint32(nZ) < uint32(iT) {
		goto F2
	}
	SE = f + 116
	n0 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	SF = 7
	if uint32(bt) <= uint32(SF) {
		goto F3
	}
	t7 = bt
F4:
	if 7 <= uint32(iS) {
		goto F5
	}
	if 8 <= uint32(bt) {
		goto F6
	}
cO:
	m.G0 = iR + 16
	age = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agf = *(*int32)(unsafe.Add(a, uint32(f)+116))
	SO = age
	SP = agf
	SQ = k
F7:
	*(*int32)(unsafe.Add(a, uint32(SP+SO<<2))) = -2113925248
	bu = SQ
	goto e
Fr:
	if K == bd {
		goto F8
	}
	t3 = bg
	RV = K
	RW = be
F9:
	*(*int32)(unsafe.Add(a, uint32(RW+RV<<2))) = -2130702479
	afY = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = afY + 1
	RX = f + 112
	eY = *(*int32)(unsafe.Add(a, uint32(f)+112))
	afZ = base.B2i32(7 < uint32(eY))
	if 7 < uint32(eY) {
		goto Ga
	}
	RY = 0
Gb:
	RZ = *(*int32)(unsafe.Add(a, uint32(RX+RY)))
	if 7 < uint32(eY) {
		goto Gc
	}
	R0 = 7
Gd:
	if RZ != R0 {
		goto Ge
	}
	cz = f + 112
	af1 = m.G0
	iL = af1 - 16
	m.G0 = iL
	af2 = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	br = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 7 < uint32(br) {
		goto Gf
	}
	nO = br
Gg:
	if nO == -1 {
		goto e3
	}
	if nO != 0 {
		goto Gh
	}
	iM = 0
Gi:
	if iM == -1 {
		goto e3
	}
	nP = iM + 1
	R3 = 8
	if uint32(R3) <= uint32(br) {
		goto Gj
	}
	R4 = 0
Gk:
	iN = *(*int32)(unsafe.Add(a, uint32(cz+R4)))
	if uint32(nP) < uint32(iN) {
		goto Gl
	}
	R5 = f + 116
	nQ = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	R6 = 7
	if uint32(br) <= uint32(R6) {
		goto Gm
	}
	t4 = br
Gn:
	if 7 <= uint32(iM) {
		goto Go
	}
	if 8 <= uint32(br) {
		goto Gp
	}
cP:
	m.G0 = iL + 16
	af3 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	af4 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Sf = af3
	Sg = af4
	Sh = k
Gq:
	*(*int32)(unsafe.Add(a, uint32(Sg+Sf<<2))) = -2080370828
	bu = Sh
	goto e
Fq:
	if K == bd {
		goto Gr
	}
	t0 = bg
	Rm = K
	Rn = be
Gs:
	*(*int32)(unsafe.Add(a, uint32(Rn+Rm<<2))) = -2130702479
	afN = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = afN + 1
	Ro = f + 112
	eV = *(*int32)(unsafe.Add(a, uint32(f)+112))
	afO = base.B2i32(7 < uint32(eV))
	if 7 < uint32(eV) {
		goto Gt
	}
	Rp = 0
Gu:
	Rq = *(*int32)(unsafe.Add(a, uint32(Ro+Rp)))
	if 7 < uint32(eV) {
		goto Gv
	}
	Rr = 7
Gw:
	if Rq != Rr {
		goto Gx
	}
	cx = f + 112
	afQ = m.G0
	iF = afQ - 16
	m.G0 = iF
	afR = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 7 < uint32(bp) {
		goto Gy
	}
	nE = bp
Gz:
	if nE == -1 {
		goto e4
	}
	if nE != 0 {
		goto GA
	}
	iG = 0
GB:
	if iG == -1 {
		goto e4
	}
	nF = iG + 1
	Ru = 8
	if uint32(Ru) <= uint32(bp) {
		goto GC
	}
	Rv = 0
GD:
	iH = *(*int32)(unsafe.Add(a, uint32(cx+Rv)))
	if uint32(nF) < uint32(iH) {
		goto GE
	}
	Rw = f + 116
	nG = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	Rx = 7
	if uint32(bp) <= uint32(Rx) {
		goto GF
	}
	t1 = bp
GG:
	if 7 <= uint32(iG) {
		goto GH
	}
	if 8 <= uint32(bp) {
		goto GI
	}
cQ:
	m.G0 = iF + 16
	afS = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afT = *(*int32)(unsafe.Add(a, uint32(f)+116))
	RG = afS
	RH = afT
	RI = k
GJ:
	*(*int32)(unsafe.Add(a, uint32(RH+RG<<2))) = -2113925262
	bu = RI
	goto e
Fp:
	if K == bd {
		goto GK
	}
	tX = bg
	QN = K
	QO = be
GL:
	*(*int32)(unsafe.Add(a, uint32(QO+QN<<2))) = -436206840
	afC = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = afC + 1
	QP = f + 112
	eS = *(*int32)(unsafe.Add(a, uint32(f)+112))
	afD = base.B2i32(7 < uint32(eS))
	if 7 < uint32(eS) {
		goto GM
	}
	QQ = 0
GN:
	QR = *(*int32)(unsafe.Add(a, uint32(QP+QQ)))
	if 7 < uint32(eS) {
		goto GO
	}
	QS = 7
GP:
	if QR != QS {
		goto GQ
	}
	cv = f + 112
	afF = m.G0
	iz = afF - 16
	m.G0 = iz
	afG = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 7 < uint32(bn) {
		goto GR
	}
	nu = bn
GS:
	if nu == -1 {
		goto e5
	}
	if nu != 0 {
		goto GT
	}
	iA = 0
GU:
	if iA == -1 {
		goto e5
	}
	nv = iA + 1
	QV = 8
	if uint32(QV) <= uint32(bn) {
		goto GV
	}
	QW = 0
GW:
	iB = *(*int32)(unsafe.Add(a, uint32(cv+QW)))
	if uint32(nv) < uint32(iB) {
		goto GX
	}
	QX = f + 116
	nw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	QY = 7
	if uint32(bn) <= uint32(QY) {
		goto GY
	}
	tY = bn
GZ:
	if 7 <= uint32(iA) {
		goto G0
	}
	if 8 <= uint32(bn) {
		goto G1
	}
cR:
	m.G0 = iz + 16
	afH = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afI = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Q7 = afH
	Q8 = afI
	Q9 = k
G2:
	*(*int32)(unsafe.Add(a, uint32(Q8+Q7<<2))) = -436206847
	bu = Q9
	goto e
Fo:
	if K == bd {
		goto G3
	}
	Qy = bg
	Qz = K
	QA = be
G4:
	*(*int32)(unsafe.Add(a, uint32(QA+Qz<<2))) = -436206829
	bu = Qy
	goto e
Fm:
	if K == bd {
		goto G5
	}
	Qj = bg
	Qk = K
	Ql = be
G6:
	*(*int32)(unsafe.Add(a, uint32(Ql+Qk<<2))) = -436206847
	bu = Qj
	goto e
Fl:
	if K == bd {
		goto G7
	}
	P4 = bg
	P5 = K
	P6 = be
G8:
	*(*int32)(unsafe.Add(a, uint32(P6+P5<<2))) = -436206848
	bu = P4
	goto e
Ft:
	cq = f + 112
	afi = m.G0
	ik = afi - 16
	m.G0 = ik
	afj = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 7 < uint32(bi) {
		goto G9
	}
	m5 = bi
Ha:
	if m5 == -1 {
		goto e6
	}
	if m5 != 0 {
		goto Hb
	}
	il = 0
Hc:
	if il == -1 {
		goto e6
	}
	m6 = il + 1
	PD = 8
	if uint32(PD) <= uint32(bi) {
		goto Hd
	}
	PE = 0
He:
	im = *(*int32)(unsafe.Add(a, uint32(cq+PE)))
	if uint32(m6) < uint32(im) {
		goto Hf
	}
	PF = f + 116
	m7 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	PG = 7
	if uint32(bi) <= uint32(PG) {
		goto Hg
	}
	tS = bi
Hh:
	if 7 <= uint32(il) {
		goto Hi
	}
	if 8 <= uint32(bi) {
		goto Hj
	}
cS:
	m.G0 = ik + 16
	afk = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afl = *(*int32)(unsafe.Add(a, uint32(f)+116))
	PP = k
	PQ = afk
	PR = afl
	goto Fu
aY:
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = im
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = m9
	*(*int32)(unsafe.Add(a, uint32(cq))) = m6
	goto cS
e7:
	PO = im << 2
	if PO == 0 {
		m9 = m8
		goto aY
	}
	base.MemoryCopy(m, m8, PF, PO)
	m9 = m8
	goto aY
Hj:
	PM = im << 2
	if PM != 0 {
		goto Hk
	}
Hl:
	*(*int32)(unsafe.Add(a, uint32(cq))) = im
	PN = tS << 2
	if base.B2i32(1073741823 < uint32(bi))|base.B2i32(2147483645 <= uint32(PN)) == 0 {
		goto Hm
	}
	*(*int32)(unsafe.Add(a, uint32(ik)+12)) = PN
	*(*int32)(unsafe.Add(a, uint32(ik)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ik+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hf:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G9:
	m5 = afj
	goto Ha
Hb:
	il = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(m5)) % 32))
	goto Hc
Hd:
	PE = PD
	goto He
Hg:
	tS = PG
	goto Hh
Hi:
	if bi == m6 {
		goto cS
	}
	if 1073741822 < uint32(il) {
		goto cT
	}
	eN = m6 << 2
	if 2147483644 < uint32(eN) {
		goto cT
	}
	if uint32(bi) < 8 {
		goto Hn
	}
	if 1073741823 < uint32(bi) {
		goto cT
	}
	if uint32(tS<<2) < 2147483645 {
		goto Ho
	}
cT:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn193(m, 4, eN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hp:
	m.StepsLeft = b - 1
	PL = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if PL != 0 {
		m8 = PL
		goto e7
	}
	goto aZ
Ho:
	if eN == 0 {
		goto Hq
	}
	m.StepsLeft = b - 1
	PK = Fn1064(m, m7, eN)
	a = m.M
	b = m.StepsLeft
	if PK == 0 {
		goto aZ
	}
	m9 = PK
	goto aY
Hn:
	if eN == 0 {
		goto Hp
	}
	m.StepsLeft = b - 1
	PH = Fn1061(m, eN)
	a = m.M
	b = m.StepsLeft
	if PH == 0 {
		goto aZ
	}
	m8 = PH
	goto e7
Hq:
	PI = 0
	m.StepsLeft = b - 1
	PJ = Fn10868(m, 4, PI)
	a = m.M
	b = m.StepsLeft
	if PJ == PI {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, m7)
	a = m.M
	b = m.StepsLeft
	m9 = PJ
	goto aY
Hk:
	base.MemoryCopy(m, PF, m7, PM)
	goto Hl
Hm:
	m.StepsLeft = b - 1
	Fn1062(m, m7)
	a = m.M
	b = m.StepsLeft
	goto cS
G7:
	cr = f + 112
	afm = m.G0
	in = afm - 16
	m.G0 = in
	afn = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 7 < uint32(bj) {
		goto Hr
	}
	na = bj
Hs:
	if na == -1 {
		goto e8
	}
	if na != 0 {
		goto Ht
	}
	io = 0
Hu:
	if io == -1 {
		goto e8
	}
	nb = io + 1
	PS = 8
	if uint32(PS) <= uint32(bj) {
		goto Hv
	}
	PT = 0
Hw:
	ip = *(*int32)(unsafe.Add(a, uint32(cr+PT)))
	if uint32(nb) < uint32(ip) {
		goto Hx
	}
	PU = f + 116
	nc = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	PV = 7
	if uint32(bj) <= uint32(PV) {
		goto Hy
	}
	tT = bj
Hz:
	if 7 <= uint32(io) {
		goto HA
	}
	if 8 <= uint32(bj) {
		goto HB
	}
cU:
	m.G0 = in + 16
	afo = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afp = *(*int32)(unsafe.Add(a, uint32(f)+116))
	P4 = k
	P5 = afo
	P6 = afp
	goto G8
a0:
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = ip
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = ne
	*(*int32)(unsafe.Add(a, uint32(cr))) = nb
	goto cU
e9:
	P3 = ip << 2
	if P3 == 0 {
		ne = nd
		goto a0
	}
	base.MemoryCopy(m, nd, PU, P3)
	ne = nd
	goto a0
HB:
	P1 = ip << 2
	if P1 != 0 {
		goto HC
	}
HD:
	*(*int32)(unsafe.Add(a, uint32(cr))) = ip
	P2 = tT << 2
	if base.B2i32(1073741823 < uint32(bj))|base.B2i32(2147483645 <= uint32(P2)) == 0 {
		goto HE
	}
	*(*int32)(unsafe.Add(a, uint32(in)+12)) = P2
	*(*int32)(unsafe.Add(a, uint32(in)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, in+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hx:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hr:
	na = afn
	goto Hs
Ht:
	io = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(na)) % 32))
	goto Hu
Hv:
	PT = PS
	goto Hw
Hy:
	tT = PV
	goto Hz
HA:
	if bj == nb {
		goto cU
	}
	if 1073741822 < uint32(io) {
		goto cV
	}
	eO = nb << 2
	if 2147483644 < uint32(eO) {
		goto cV
	}
	if uint32(bj) < 8 {
		goto HF
	}
	if 1073741823 < uint32(bj) {
		goto cV
	}
	if uint32(tT<<2) < 2147483645 {
		goto HG
	}
cV:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn193(m, 4, eO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HH:
	m.StepsLeft = b - 1
	P0 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if P0 != 0 {
		nd = P0
		goto e9
	}
	goto a1
HG:
	if eO == 0 {
		goto HI
	}
	m.StepsLeft = b - 1
	PZ = Fn1064(m, nc, eO)
	a = m.M
	b = m.StepsLeft
	if PZ == 0 {
		goto a1
	}
	ne = PZ
	goto a0
HF:
	if eO == 0 {
		goto HH
	}
	m.StepsLeft = b - 1
	PW = Fn1061(m, eO)
	a = m.M
	b = m.StepsLeft
	if PW == 0 {
		goto a1
	}
	nd = PW
	goto e9
HI:
	PX = 0
	m.StepsLeft = b - 1
	PY = Fn10868(m, 4, PX)
	a = m.M
	b = m.StepsLeft
	if PY == PX {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, nc)
	a = m.M
	b = m.StepsLeft
	ne = PY
	goto a0
HC:
	base.MemoryCopy(m, PU, nc, P1)
	goto HD
HE:
	m.StepsLeft = b - 1
	Fn1062(m, nc)
	a = m.M
	b = m.StepsLeft
	goto cU
G5:
	cs = f + 112
	afq = m.G0
	iq = afq - 16
	m.G0 = iq
	afr = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 7 < uint32(bk) {
		goto HJ
	}
	nf = bk
HK:
	if nf == -1 {
		goto fa
	}
	if nf != 0 {
		goto HL
	}
	ir = 0
HM:
	if ir == -1 {
		goto fa
	}
	ng = ir + 1
	P7 = 8
	if uint32(P7) <= uint32(bk) {
		goto HN
	}
	P8 = 0
HO:
	is = *(*int32)(unsafe.Add(a, uint32(cs+P8)))
	if uint32(ng) < uint32(is) {
		goto HP
	}
	P9 = f + 116
	nh = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	Qa = 7
	if uint32(bk) <= uint32(Qa) {
		goto HQ
	}
	tU = bk
HR:
	if 7 <= uint32(ir) {
		goto HS
	}
	if 8 <= uint32(bk) {
		goto HT
	}
cW:
	m.G0 = iq + 16
	afs = *(*int32)(unsafe.Add(a, uint32(f)+120))
	aft = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Qj = k
	Qk = afs
	Ql = aft
	goto G6
a2:
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = is
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = nj
	*(*int32)(unsafe.Add(a, uint32(cs))) = ng
	goto cW
fb:
	Qi = is << 2
	if Qi == 0 {
		nj = ni
		goto a2
	}
	base.MemoryCopy(m, ni, P9, Qi)
	nj = ni
	goto a2
HT:
	Qg = is << 2
	if Qg != 0 {
		goto HU
	}
HV:
	*(*int32)(unsafe.Add(a, uint32(cs))) = is
	Qh = tU << 2
	if base.B2i32(1073741823 < uint32(bk))|base.B2i32(2147483645 <= uint32(Qh)) == 0 {
		goto HW
	}
	*(*int32)(unsafe.Add(a, uint32(iq)+12)) = Qh
	*(*int32)(unsafe.Add(a, uint32(iq)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iq+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HP:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HJ:
	nf = afr
	goto HK
HL:
	ir = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nf)) % 32))
	goto HM
HN:
	P8 = P7
	goto HO
HQ:
	tU = Qa
	goto HR
HS:
	if bk == ng {
		goto cW
	}
	if 1073741822 < uint32(ir) {
		goto cX
	}
	eP = ng << 2
	if 2147483644 < uint32(eP) {
		goto cX
	}
	if uint32(bk) < 8 {
		goto HX
	}
	if 1073741823 < uint32(bk) {
		goto cX
	}
	if uint32(tU<<2) < 2147483645 {
		goto HY
	}
cX:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	Fn193(m, 4, eP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HZ:
	m.StepsLeft = b - 1
	Qf = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Qf != 0 {
		ni = Qf
		goto fb
	}
	goto a3
HY:
	if eP == 0 {
		goto H0
	}
	m.StepsLeft = b - 1
	Qe = Fn1064(m, nh, eP)
	a = m.M
	b = m.StepsLeft
	if Qe == 0 {
		goto a3
	}
	nj = Qe
	goto a2
HX:
	if eP == 0 {
		goto HZ
	}
	m.StepsLeft = b - 1
	Qb = Fn1061(m, eP)
	a = m.M
	b = m.StepsLeft
	if Qb == 0 {
		goto a3
	}
	ni = Qb
	goto fb
H0:
	Qc = 0
	m.StepsLeft = b - 1
	Qd = Fn10868(m, 4, Qc)
	a = m.M
	b = m.StepsLeft
	if Qd == Qc {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, nh)
	a = m.M
	b = m.StepsLeft
	nj = Qd
	goto a2
HU:
	base.MemoryCopy(m, P9, nh, Qg)
	goto HV
HW:
	m.StepsLeft = b - 1
	Fn1062(m, nh)
	a = m.M
	b = m.StepsLeft
	goto cW
G3:
	ct = f + 112
	afu = m.G0
	it = afu - 16
	m.G0 = it
	afv = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 7 < uint32(bl) {
		goto H1
	}
	nk = bl
H2:
	if nk == -1 {
		goto fc
	}
	if nk != 0 {
		goto H3
	}
	iu = 0
H4:
	if iu == -1 {
		goto fc
	}
	nl = iu + 1
	Qm = 8
	if uint32(Qm) <= uint32(bl) {
		goto H5
	}
	Qn = 0
H6:
	iv = *(*int32)(unsafe.Add(a, uint32(ct+Qn)))
	if uint32(nl) < uint32(iv) {
		goto H7
	}
	Qo = f + 116
	nm = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Qp = 7
	if uint32(bl) <= uint32(Qp) {
		goto H8
	}
	tV = bl
H9:
	if 7 <= uint32(iu) {
		goto Ia
	}
	if 8 <= uint32(bl) {
		goto Ib
	}
cY:
	m.G0 = it + 16
	afw = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afx = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Qy = k
	Qz = afw
	QA = afx
	goto G4
a4:
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = iv
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = no
	*(*int32)(unsafe.Add(a, uint32(ct))) = nl
	goto cY
fd:
	Qx = iv << 2
	if Qx == 0 {
		no = nn
		goto a4
	}
	base.MemoryCopy(m, nn, Qo, Qx)
	no = nn
	goto a4
Ib:
	Qv = iv << 2
	if Qv != 0 {
		goto Ic
	}
Id:
	*(*int32)(unsafe.Add(a, uint32(ct))) = iv
	Qw = tV << 2
	if base.B2i32(1073741823 < uint32(bl))|base.B2i32(2147483645 <= uint32(Qw)) == 0 {
		goto Ie
	}
	*(*int32)(unsafe.Add(a, uint32(it)+12)) = Qw
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, it+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H7:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H1:
	nk = afv
	goto H2
H3:
	iu = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nk)) % 32))
	goto H4
H5:
	Qn = Qm
	goto H6
H8:
	tV = Qp
	goto H9
Ia:
	if bl == nl {
		goto cY
	}
	if 1073741822 < uint32(iu) {
		goto cZ
	}
	eQ = nl << 2
	if 2147483644 < uint32(eQ) {
		goto cZ
	}
	if uint32(bl) < 8 {
		goto If
	}
	if 1073741823 < uint32(bl) {
		goto cZ
	}
	if uint32(tV<<2) < 2147483645 {
		goto Ig
	}
cZ:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn193(m, 4, eQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ih:
	m.StepsLeft = b - 1
	Qu = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Qu != 0 {
		nn = Qu
		goto fd
	}
	goto a5
Ig:
	if eQ == 0 {
		goto Ii
	}
	m.StepsLeft = b - 1
	Qt = Fn1064(m, nm, eQ)
	a = m.M
	b = m.StepsLeft
	if Qt == 0 {
		goto a5
	}
	no = Qt
	goto a4
If:
	if eQ == 0 {
		goto Ih
	}
	m.StepsLeft = b - 1
	Qq = Fn1061(m, eQ)
	a = m.M
	b = m.StepsLeft
	if Qq == 0 {
		goto a5
	}
	nn = Qq
	goto fd
Ii:
	Qr = 0
	m.StepsLeft = b - 1
	Qs = Fn10868(m, 4, Qr)
	a = m.M
	b = m.StepsLeft
	if Qs == Qr {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn1062(m, nm)
	a = m.M
	b = m.StepsLeft
	no = Qs
	goto a4
Ic:
	base.MemoryCopy(m, Qo, nm, Qv)
	goto Id
Ie:
	m.StepsLeft = b - 1
	Fn1062(m, nm)
	a = m.M
	b = m.StepsLeft
	goto cY
GK:
	cu = f + 112
	afy = m.G0
	iw = afy - 16
	m.G0 = iw
	afz = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 7 < uint32(bm) {
		goto Ij
	}
	np = bm
Ik:
	if np == -1 {
		goto fe
	}
	if np != 0 {
		goto Il
	}
	ix = 0
Im:
	if ix == -1 {
		goto fe
	}
	nq = ix + 1
	QB = 8
	if uint32(QB) <= uint32(bm) {
		goto In
	}
	QC = 0
Io:
	iy = *(*int32)(unsafe.Add(a, uint32(cu+QC)))
	if uint32(nq) < uint32(iy) {
		goto Ip
	}
	QD = f + 116
	nr = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	QE = 7
	if uint32(bm) <= uint32(QE) {
		goto Iq
	}
	tW = bm
Ir:
	if 7 <= uint32(ix) {
		goto Is
	}
	if 8 <= uint32(bm) {
		goto It
	}
c0:
	m.G0 = iw + 16
	afA = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afB = *(*int32)(unsafe.Add(a, uint32(f)+116))
	tX = k
	QN = afA
	QO = afB
	goto GL
a6:
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = iy
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = nt
	*(*int32)(unsafe.Add(a, uint32(cu))) = nq
	goto c0
ff:
	QM = iy << 2
	if QM == 0 {
		nt = ns
		goto a6
	}
	base.MemoryCopy(m, ns, QD, QM)
	nt = ns
	goto a6
It:
	QK = iy << 2
	if QK != 0 {
		goto Iu
	}
Iv:
	*(*int32)(unsafe.Add(a, uint32(cu))) = iy
	QL = tW << 2
	if base.B2i32(1073741823 < uint32(bm))|base.B2i32(2147483645 <= uint32(QL)) == 0 {
		goto Iw
	}
	*(*int32)(unsafe.Add(a, uint32(iw)+12)) = QL
	*(*int32)(unsafe.Add(a, uint32(iw)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iw+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ip:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ij:
	np = afz
	goto Ik
Il:
	ix = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(np)) % 32))
	goto Im
In:
	QC = QB
	goto Io
Iq:
	tW = QE
	goto Ir
Is:
	if bm == nq {
		goto c0
	}
	if 1073741822 < uint32(ix) {
		goto c1
	}
	eR = nq << 2
	if 2147483644 < uint32(eR) {
		goto c1
	}
	if uint32(bm) < 8 {
		goto Ix
	}
	if 1073741823 < uint32(bm) {
		goto c1
	}
	if uint32(tW<<2) < 2147483645 {
		goto Iy
	}
c1:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	Fn193(m, 4, eR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Iz:
	m.StepsLeft = b - 1
	QJ = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if QJ != 0 {
		ns = QJ
		goto ff
	}
	goto a7
Iy:
	if eR == 0 {
		goto IA
	}
	m.StepsLeft = b - 1
	QI = Fn1064(m, nr, eR)
	a = m.M
	b = m.StepsLeft
	if QI == 0 {
		goto a7
	}
	nt = QI
	goto a6
Ix:
	if eR == 0 {
		goto Iz
	}
	m.StepsLeft = b - 1
	QF = Fn1061(m, eR)
	a = m.M
	b = m.StepsLeft
	if QF == 0 {
		goto a7
	}
	ns = QF
	goto ff
IA:
	QG = 0
	m.StepsLeft = b - 1
	QH = Fn10868(m, 4, QG)
	a = m.M
	b = m.StepsLeft
	if QH == QG {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn1062(m, nr)
	a = m.M
	b = m.StepsLeft
	nt = QH
	goto a6
Iu:
	base.MemoryCopy(m, QD, nr, QK)
	goto Iv
Iw:
	m.StepsLeft = b - 1
	Fn1062(m, nr)
	a = m.M
	b = m.StepsLeft
	goto c0
GM:
	QQ = 8
	goto GN
GO:
	QS = eS
	goto GP
GQ:
	afE = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(eS) {
		goto IB
	}
	QT = y
IC:
	if 7 < uint32(eS) {
		goto ID
	}
	QU = QP
IE:
	Q7 = QR
	Q8 = QT
	Q9 = QU
	goto G2
IB:
	QT = afE
	goto IC
ID:
	QU = k
	goto IE
a8:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = iB
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = ny
	*(*int32)(unsafe.Add(a, uint32(cv))) = nv
	goto cR
fg:
	Q6 = iB << 2
	if Q6 == 0 {
		ny = nx
		goto a8
	}
	base.MemoryCopy(m, nx, QX, Q6)
	ny = nx
	goto a8
G1:
	Q4 = iB << 2
	if Q4 != 0 {
		goto IF
	}
IG:
	*(*int32)(unsafe.Add(a, uint32(cv))) = iB
	Q5 = tY << 2
	if base.B2i32(1073741823 < uint32(bn))|base.B2i32(2147483645 <= uint32(Q5)) == 0 {
		goto IH
	}
	*(*int32)(unsafe.Add(a, uint32(iz)+12)) = Q5
	*(*int32)(unsafe.Add(a, uint32(iz)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iz+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GX:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GR:
	nu = afG
	goto GS
GT:
	iA = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nu)) % 32))
	goto GU
GV:
	QW = QV
	goto GW
GY:
	tY = QY
	goto GZ
G0:
	if bn == nv {
		goto cR
	}
	if 1073741822 < uint32(iA) {
		goto c2
	}
	eT = nv << 2
	if 2147483644 < uint32(eT) {
		goto c2
	}
	if uint32(bn) < 8 {
		goto II
	}
	if 1073741823 < uint32(bn) {
		goto c2
	}
	if uint32(tY<<2) < 2147483645 {
		goto IJ
	}
c2:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	Fn193(m, 4, eT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IK:
	m.StepsLeft = b - 1
	Q3 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Q3 != 0 {
		nx = Q3
		goto fg
	}
	goto a9
IJ:
	if eT == 0 {
		goto IL
	}
	m.StepsLeft = b - 1
	Q2 = Fn1064(m, nw, eT)
	a = m.M
	b = m.StepsLeft
	if Q2 == 0 {
		goto a9
	}
	ny = Q2
	goto a8
II:
	if eT == 0 {
		goto IK
	}
	m.StepsLeft = b - 1
	QZ = Fn1061(m, eT)
	a = m.M
	b = m.StepsLeft
	if QZ == 0 {
		goto a9
	}
	nx = QZ
	goto fg
IL:
	Q0 = 0
	m.StepsLeft = b - 1
	Q1 = Fn10868(m, 4, Q0)
	a = m.M
	b = m.StepsLeft
	if Q1 == Q0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1062(m, nw)
	a = m.M
	b = m.StepsLeft
	ny = Q1
	goto a8
IF:
	base.MemoryCopy(m, QX, nw, Q4)
	goto IG
IH:
	m.StepsLeft = b - 1
	Fn1062(m, nw)
	a = m.M
	b = m.StepsLeft
	goto cR
Gr:
	cw = f + 112
	afJ = m.G0
	iC = afJ - 16
	m.G0 = iC
	afK = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 7 < uint32(bo) {
		goto IM
	}
	nz = bo
IN:
	if nz == -1 {
		goto fh
	}
	if nz != 0 {
		goto IO
	}
	iD = 0
IP:
	if iD == -1 {
		goto fh
	}
	nA = iD + 1
	Ra = 8
	if uint32(Ra) <= uint32(bo) {
		goto IQ
	}
	Rb = 0
IR:
	iE = *(*int32)(unsafe.Add(a, uint32(cw+Rb)))
	if uint32(nA) < uint32(iE) {
		goto IS
	}
	Rc = f + 116
	nB = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	Rd = 7
	if uint32(bo) <= uint32(Rd) {
		goto IT
	}
	tZ = bo
IU:
	if 7 <= uint32(iD) {
		goto IV
	}
	if 8 <= uint32(bo) {
		goto IW
	}
c3:
	m.G0 = iC + 16
	afL = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afM = *(*int32)(unsafe.Add(a, uint32(f)+116))
	t0 = k
	Rm = afL
	Rn = afM
	goto Gs
ba:
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = nD
	*(*int32)(unsafe.Add(a, uint32(cw))) = nA
	goto c3
fi:
	Rl = iE << 2
	if Rl == 0 {
		nD = nC
		goto ba
	}
	base.MemoryCopy(m, nC, Rc, Rl)
	nD = nC
	goto ba
IW:
	Rj = iE << 2
	if Rj != 0 {
		goto IX
	}
IY:
	*(*int32)(unsafe.Add(a, uint32(cw))) = iE
	Rk = tZ << 2
	if base.B2i32(1073741823 < uint32(bo))|base.B2i32(2147483645 <= uint32(Rk)) == 0 {
		goto IZ
	}
	*(*int32)(unsafe.Add(a, uint32(iC)+12)) = Rk
	*(*int32)(unsafe.Add(a, uint32(iC)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iC+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IS:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IM:
	nz = afK
	goto IN
IO:
	iD = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nz)) % 32))
	goto IP
IQ:
	Rb = Ra
	goto IR
IT:
	tZ = Rd
	goto IU
IV:
	if bo == nA {
		goto c3
	}
	if 1073741822 < uint32(iD) {
		goto c4
	}
	eU = nA << 2
	if 2147483644 < uint32(eU) {
		goto c4
	}
	if uint32(bo) < 8 {
		goto I0
	}
	if 1073741823 < uint32(bo) {
		goto c4
	}
	if uint32(tZ<<2) < 2147483645 {
		goto I1
	}
c4:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn193(m, 4, eU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I2:
	m.StepsLeft = b - 1
	Ri = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Ri != 0 {
		nC = Ri
		goto fi
	}
	goto bb
I1:
	if eU == 0 {
		goto I3
	}
	m.StepsLeft = b - 1
	Rh = Fn1064(m, nB, eU)
	a = m.M
	b = m.StepsLeft
	if Rh == 0 {
		goto bb
	}
	nD = Rh
	goto ba
I0:
	if eU == 0 {
		goto I2
	}
	m.StepsLeft = b - 1
	Re = Fn1061(m, eU)
	a = m.M
	b = m.StepsLeft
	if Re == 0 {
		goto bb
	}
	nC = Re
	goto fi
I3:
	Rf = 0
	m.StepsLeft = b - 1
	Rg = Fn10868(m, 4, Rf)
	a = m.M
	b = m.StepsLeft
	if Rg == Rf {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1062(m, nB)
	a = m.M
	b = m.StepsLeft
	nD = Rg
	goto ba
IX:
	base.MemoryCopy(m, Rc, nB, Rj)
	goto IY
IZ:
	m.StepsLeft = b - 1
	Fn1062(m, nB)
	a = m.M
	b = m.StepsLeft
	goto c3
Gt:
	Rp = 8
	goto Gu
Gv:
	Rr = eV
	goto Gw
Gx:
	afP = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(eV) {
		goto I4
	}
	Rs = y
I5:
	if 7 < uint32(eV) {
		goto I6
	}
	Rt = Ro
I7:
	RG = Rq
	RH = Rs
	RI = Rt
	goto GJ
I4:
	Rs = afP
	goto I5
I6:
	Rt = k
	goto I7
bc:
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = iH
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = nI
	*(*int32)(unsafe.Add(a, uint32(cx))) = nF
	goto cQ
fj:
	RF = iH << 2
	if RF == 0 {
		nI = nH
		goto bc
	}
	base.MemoryCopy(m, nH, Rw, RF)
	nI = nH
	goto bc
GI:
	RD = iH << 2
	if RD != 0 {
		goto I8
	}
I9:
	*(*int32)(unsafe.Add(a, uint32(cx))) = iH
	RE = t1 << 2
	if base.B2i32(1073741823 < uint32(bp))|base.B2i32(2147483645 <= uint32(RE)) == 0 {
		goto Ja
	}
	*(*int32)(unsafe.Add(a, uint32(iF)+12)) = RE
	*(*int32)(unsafe.Add(a, uint32(iF)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iF+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GE:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gy:
	nE = afR
	goto Gz
GA:
	iG = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nE)) % 32))
	goto GB
GC:
	Rv = Ru
	goto GD
GF:
	t1 = Rx
	goto GG
GH:
	if bp == nF {
		goto cQ
	}
	if 1073741822 < uint32(iG) {
		goto c5
	}
	eW = nF << 2
	if 2147483644 < uint32(eW) {
		goto c5
	}
	if uint32(bp) < 8 {
		goto Jb
	}
	if 1073741823 < uint32(bp) {
		goto c5
	}
	if uint32(t1<<2) < 2147483645 {
		goto Jc
	}
c5:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	Fn193(m, 4, eW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jd:
	m.StepsLeft = b - 1
	RC = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if RC != 0 {
		nH = RC
		goto fj
	}
	goto bd
Jc:
	if eW == 0 {
		goto Je
	}
	m.StepsLeft = b - 1
	RB = Fn1064(m, nG, eW)
	a = m.M
	b = m.StepsLeft
	if RB == 0 {
		goto bd
	}
	nI = RB
	goto bc
Jb:
	if eW == 0 {
		goto Jd
	}
	m.StepsLeft = b - 1
	Ry = Fn1061(m, eW)
	a = m.M
	b = m.StepsLeft
	if Ry == 0 {
		goto bd
	}
	nH = Ry
	goto fj
Je:
	Rz = 0
	m.StepsLeft = b - 1
	RA = Fn10868(m, 4, Rz)
	a = m.M
	b = m.StepsLeft
	if RA == Rz {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1062(m, nG)
	a = m.M
	b = m.StepsLeft
	nI = RA
	goto bc
I8:
	base.MemoryCopy(m, Rw, nG, RD)
	goto I9
Ja:
	m.StepsLeft = b - 1
	Fn1062(m, nG)
	a = m.M
	b = m.StepsLeft
	goto cQ
F8:
	cy = f + 112
	afU = m.G0
	iI = afU - 16
	m.G0 = iI
	afV = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 7 < uint32(bq) {
		goto Jf
	}
	nJ = bq
Jg:
	if nJ == -1 {
		goto fk
	}
	if nJ != 0 {
		goto Jh
	}
	iJ = 0
Ji:
	if iJ == -1 {
		goto fk
	}
	nK = iJ + 1
	RJ = 8
	if uint32(RJ) <= uint32(bq) {
		goto Jj
	}
	RK = 0
Jk:
	iK = *(*int32)(unsafe.Add(a, uint32(cy+RK)))
	if uint32(nK) < uint32(iK) {
		goto Jl
	}
	RL = f + 116
	nL = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	RM = 7
	if uint32(bq) <= uint32(RM) {
		goto Jm
	}
	t2 = bq
Jn:
	if 7 <= uint32(iJ) {
		goto Jo
	}
	if 8 <= uint32(bq) {
		goto Jp
	}
c6:
	m.G0 = iI + 16
	afW = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afX = *(*int32)(unsafe.Add(a, uint32(f)+116))
	t3 = k
	RV = afW
	RW = afX
	goto F9
be:
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = iK
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = nN
	*(*int32)(unsafe.Add(a, uint32(cy))) = nK
	goto c6
fl:
	RU = iK << 2
	if RU == 0 {
		nN = nM
		goto be
	}
	base.MemoryCopy(m, nM, RL, RU)
	nN = nM
	goto be
Jp:
	RS = iK << 2
	if RS != 0 {
		goto Jq
	}
Jr:
	*(*int32)(unsafe.Add(a, uint32(cy))) = iK
	RT = t2 << 2
	if base.B2i32(1073741823 < uint32(bq))|base.B2i32(2147483645 <= uint32(RT)) == 0 {
		goto Js
	}
	*(*int32)(unsafe.Add(a, uint32(iI)+12)) = RT
	*(*int32)(unsafe.Add(a, uint32(iI)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iI+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jl:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jf:
	nJ = afV
	goto Jg
Jh:
	iJ = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nJ)) % 32))
	goto Ji
Jj:
	RK = RJ
	goto Jk
Jm:
	t2 = RM
	goto Jn
Jo:
	if bq == nK {
		goto c6
	}
	if 1073741822 < uint32(iJ) {
		goto c7
	}
	eX = nK << 2
	if 2147483644 < uint32(eX) {
		goto c7
	}
	if uint32(bq) < 8 {
		goto Jt
	}
	if 1073741823 < uint32(bq) {
		goto c7
	}
	if uint32(t2<<2) < 2147483645 {
		goto Ju
	}
c7:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn193(m, 4, eX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jv:
	m.StepsLeft = b - 1
	RR = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if RR != 0 {
		nM = RR
		goto fl
	}
	goto bf
Ju:
	if eX == 0 {
		goto Jw
	}
	m.StepsLeft = b - 1
	RQ = Fn1064(m, nL, eX)
	a = m.M
	b = m.StepsLeft
	if RQ == 0 {
		goto bf
	}
	nN = RQ
	goto be
Jt:
	if eX == 0 {
		goto Jv
	}
	m.StepsLeft = b - 1
	RN = Fn1061(m, eX)
	a = m.M
	b = m.StepsLeft
	if RN == 0 {
		goto bf
	}
	nM = RN
	goto fl
Jw:
	RO = 0
	m.StepsLeft = b - 1
	RP = Fn10868(m, 4, RO)
	a = m.M
	b = m.StepsLeft
	if RP == RO {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn1062(m, nL)
	a = m.M
	b = m.StepsLeft
	nN = RP
	goto be
Jq:
	base.MemoryCopy(m, RL, nL, RS)
	goto Jr
Js:
	m.StepsLeft = b - 1
	Fn1062(m, nL)
	a = m.M
	b = m.StepsLeft
	goto c6
Ga:
	RY = 8
	goto Gb
Gc:
	R0 = eY
	goto Gd
Ge:
	af0 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(eY) {
		goto Jx
	}
	R1 = y
Jy:
	if 7 < uint32(eY) {
		goto Jz
	}
	R2 = RX
JA:
	Sf = RZ
	Sg = R1
	Sh = R2
	goto Gq
Jx:
	R1 = af0
	goto Jy
Jz:
	R2 = k
	goto JA
bg:
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = iN
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = nS
	*(*int32)(unsafe.Add(a, uint32(cz))) = nP
	goto cP
fm:
	Se = iN << 2
	if Se == 0 {
		nS = nR
		goto bg
	}
	base.MemoryCopy(m, nR, R5, Se)
	nS = nR
	goto bg
Gp:
	Sc = iN << 2
	if Sc != 0 {
		goto JB
	}
JC:
	*(*int32)(unsafe.Add(a, uint32(cz))) = iN
	Sd = t4 << 2
	if base.B2i32(1073741823 < uint32(br))|base.B2i32(2147483645 <= uint32(Sd)) == 0 {
		goto JD
	}
	*(*int32)(unsafe.Add(a, uint32(iL)+12)) = Sd
	*(*int32)(unsafe.Add(a, uint32(iL)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iL+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gl:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gf:
	nO = af2
	goto Gg
Gh:
	iM = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nO)) % 32))
	goto Gi
Gj:
	R4 = R3
	goto Gk
Gm:
	t4 = R6
	goto Gn
Go:
	if br == nP {
		goto cP
	}
	if 1073741822 < uint32(iM) {
		goto c8
	}
	eZ = nP << 2
	if 2147483644 < uint32(eZ) {
		goto c8
	}
	if uint32(br) < 8 {
		goto JE
	}
	if 1073741823 < uint32(br) {
		goto c8
	}
	if uint32(t4<<2) < 2147483645 {
		goto JF
	}
c8:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn193(m, 4, eZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JG:
	m.StepsLeft = b - 1
	Sb = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Sb != 0 {
		nR = Sb
		goto fm
	}
	goto bh
JF:
	if eZ == 0 {
		goto JH
	}
	m.StepsLeft = b - 1
	Sa = Fn1064(m, nQ, eZ)
	a = m.M
	b = m.StepsLeft
	if Sa == 0 {
		goto bh
	}
	nS = Sa
	goto bg
JE:
	if eZ == 0 {
		goto JG
	}
	m.StepsLeft = b - 1
	R7 = Fn1061(m, eZ)
	a = m.M
	b = m.StepsLeft
	if R7 == 0 {
		goto bh
	}
	nR = R7
	goto fm
JH:
	R8 = 0
	m.StepsLeft = b - 1
	R9 = Fn10868(m, 4, R8)
	a = m.M
	b = m.StepsLeft
	if R9 == R8 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1062(m, nQ)
	a = m.M
	b = m.StepsLeft
	nS = R9
	goto bg
JB:
	base.MemoryCopy(m, R5, nQ, Sc)
	goto JC
JD:
	m.StepsLeft = b - 1
	Fn1062(m, nQ)
	a = m.M
	b = m.StepsLeft
	goto cP
FP:
	cA = f + 112
	af5 = m.G0
	iO = af5 - 16
	m.G0 = iO
	af6 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 7 < uint32(bs) {
		goto JI
	}
	nT = bs
JJ:
	if nT == -1 {
		goto fn
	}
	if nT != 0 {
		goto JK
	}
	iP = 0
JL:
	if iP == -1 {
		goto fn
	}
	nU = iP + 1
	Si = 8
	if uint32(Si) <= uint32(bs) {
		goto JM
	}
	Sj = 0
JN:
	iQ = *(*int32)(unsafe.Add(a, uint32(cA+Sj)))
	if uint32(nU) < uint32(iQ) {
		goto JO
	}
	Sk = f + 116
	nV = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	Sl = 7
	if uint32(bs) <= uint32(Sl) {
		goto JP
	}
	t5 = bs
JQ:
	if 7 <= uint32(iP) {
		goto JR
	}
	if 8 <= uint32(bs) {
		goto JS
	}
c9:
	m.G0 = iO + 16
	af7 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	af8 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	t6 = k
	Su = af7
	Sv = af8
	goto FQ
bi:
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = nX
	*(*int32)(unsafe.Add(a, uint32(cA))) = nU
	goto c9
fo:
	St = iQ << 2
	if St == 0 {
		nX = nW
		goto bi
	}
	base.MemoryCopy(m, nW, Sk, St)
	nX = nW
	goto bi
JS:
	Sr = iQ << 2
	if Sr != 0 {
		goto JT
	}
JU:
	*(*int32)(unsafe.Add(a, uint32(cA))) = iQ
	Ss = t5 << 2
	if base.B2i32(1073741823 < uint32(bs))|base.B2i32(2147483645 <= uint32(Ss)) == 0 {
		goto JV
	}
	*(*int32)(unsafe.Add(a, uint32(iO)+12)) = Ss
	*(*int32)(unsafe.Add(a, uint32(iO)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iO+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JO:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JI:
	nT = af6
	goto JJ
JK:
	iP = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nT)) % 32))
	goto JL
JM:
	Sj = Si
	goto JN
JP:
	t5 = Sl
	goto JQ
JR:
	if bs == nU {
		goto c9
	}
	if 1073741822 < uint32(iP) {
		goto da
	}
	e0 = nU << 2
	if 2147483644 < uint32(e0) {
		goto da
	}
	if uint32(bs) < 8 {
		goto JW
	}
	if 1073741823 < uint32(bs) {
		goto da
	}
	if uint32(t5<<2) < 2147483645 {
		goto JX
	}
da:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn193(m, 4, e0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JY:
	m.StepsLeft = b - 1
	Sq = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Sq != 0 {
		nW = Sq
		goto fo
	}
	goto bj
JX:
	if e0 == 0 {
		goto JZ
	}
	m.StepsLeft = b - 1
	Sp = Fn1064(m, nV, e0)
	a = m.M
	b = m.StepsLeft
	if Sp == 0 {
		goto bj
	}
	nX = Sp
	goto bi
JW:
	if e0 == 0 {
		goto JY
	}
	m.StepsLeft = b - 1
	Sm = Fn1061(m, e0)
	a = m.M
	b = m.StepsLeft
	if Sm == 0 {
		goto bj
	}
	nW = Sm
	goto fo
JZ:
	Sn = 0
	m.StepsLeft = b - 1
	So = Fn10868(m, 4, Sn)
	a = m.M
	b = m.StepsLeft
	if So == Sn {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn1062(m, nV)
	a = m.M
	b = m.StepsLeft
	nX = So
	goto bi
JT:
	base.MemoryCopy(m, Sk, nV, Sr)
	goto JU
JV:
	m.StepsLeft = b - 1
	Fn1062(m, nV)
	a = m.M
	b = m.StepsLeft
	goto c9
FR:
	Sx = 8
	goto FS
FT:
	Sz = e1
	goto FU
FV:
	agb = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(e1) {
		goto J0
	}
	SA = y
J1:
	if 7 < uint32(e1) {
		goto J2
	}
	SB = Sw
J3:
	SO = Sy
	SP = SA
	SQ = SB
	goto F7
J0:
	SA = agb
	goto J1
J2:
	SB = k
	goto J3
bk:
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = n2
	*(*int32)(unsafe.Add(a, uint32(cB))) = nZ
	goto cO
fp:
	SN = iT << 2
	if SN == 0 {
		n2 = n1
		goto bk
	}
	base.MemoryCopy(m, n1, SE, SN)
	n2 = n1
	goto bk
F6:
	SL = iT << 2
	if SL != 0 {
		goto J4
	}
J5:
	*(*int32)(unsafe.Add(a, uint32(cB))) = iT
	SM = t7 << 2
	if base.B2i32(1073741823 < uint32(bt))|base.B2i32(2147483645 <= uint32(SM)) == 0 {
		goto J6
	}
	*(*int32)(unsafe.Add(a, uint32(iR)+12)) = SM
	*(*int32)(unsafe.Add(a, uint32(iR)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iR+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F2:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FW:
	nY = agd
	goto FX
FY:
	iS = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nY)) % 32))
	goto FZ
F0:
	SD = SC
	goto F1
F3:
	t7 = SF
	goto F4
F5:
	if bt == nZ {
		goto cO
	}
	if 1073741822 < uint32(iS) {
		goto db
	}
	e2 = nZ << 2
	if 2147483644 < uint32(e2) {
		goto db
	}
	if uint32(bt) < 8 {
		goto J7
	}
	if 1073741823 < uint32(bt) {
		goto db
	}
	if uint32(t7<<2) < 2147483645 {
		goto J8
	}
db:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn193(m, 4, e2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J9:
	m.StepsLeft = b - 1
	SK = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if SK != 0 {
		n1 = SK
		goto fp
	}
	goto bl
J8:
	if e2 == 0 {
		goto Ka
	}
	m.StepsLeft = b - 1
	SJ = Fn1064(m, n0, e2)
	a = m.M
	b = m.StepsLeft
	if SJ == 0 {
		goto bl
	}
	n2 = SJ
	goto bk
J7:
	if e2 == 0 {
		goto J9
	}
	m.StepsLeft = b - 1
	SG = Fn1061(m, e2)
	a = m.M
	b = m.StepsLeft
	if SG == 0 {
		goto bl
	}
	n1 = SG
	goto fp
Ka:
	SH = 0
	m.StepsLeft = b - 1
	SI = Fn10868(m, 4, SH)
	a = m.M
	b = m.StepsLeft
	if SI == SH {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn1062(m, n0)
	a = m.M
	b = m.StepsLeft
	n2 = SI
	goto bk
J4:
	base.MemoryCopy(m, SE, n0, SL)
	goto J5
J6:
	m.StepsLeft = b - 1
	Fn1062(m, n0)
	a = m.M
	b = m.StepsLeft
	goto cO
Fa:
	SR = agh
	goto Fb
D3:
	t9 = agj
	goto D4
D5:
	SS = agl
	goto D6
D8:
	cC = ua & 16777215
	if uint32(cC) <= 65535 {
		goto Kb
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	agq = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	SU = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	if uint32(cC) < uint32(SU) {
		goto Kc
	}
	cD = iU - 2
z:
	if uint32(cD) < uint32(iU) {
		goto Kd
	}
	S8 = bD
Ke:
	agw = *(*int32)(unsafe.Add(a, uint32(S8)))
	ue = agw
Kf:
	if ue&1073741312 == 55296 {
		goto Kg
	}
	S9 = 0
Kh:
	*(*int32)(unsafe.Add(a, uint32(n4))) = S9 | cC
	goto D9
Kb:
	agm = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	agn = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ago = int32(*(*uint16)(unsafe.Add(a, uint32(agn+int32(uint32(cC)>>5)&524286))))
	agp = *(*int32)(unsafe.Add(a, uint32(agm+(ago+ua&63)<<2)))
	ue = agp
	goto Kf
fq:
	cD = S7 + cC&15
	goto z
Ki:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Kc:
	agr = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+44)))
	if agr != 0 {
		goto Kj
	}
	SV = 1020
Kk:
	SW = SV + int32(uint32(cC)>>14)
	iV = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if uint32(iV) <= uint32(SW) {
		cD = iU - 1
		goto z
	}
	SX = 1
	SY = iU - SX
	iW = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ags = int32(*(*uint16)(unsafe.Add(a, uint32(iW+SW<<(uint(SX)%32)))))
	SZ = ags + int32(uint32(cC)>>9)&31
	if uint32(iV) <= uint32(SZ) {
		cD = SY
		goto z
	}
	ub = int32(uint32(cC) >> 4)
	S0 = ub & 31
	S1 = int32(*(*int16)(unsafe.Add(a, uint32(iW+SZ<<1))))
	S2 = S1 & 65535
	if 0 <= S1 {
		goto Kl
	}
	S4 = iU - 1
	uc = S2&32767 + (ub&24 | int32(uint32(S0)>>3))
	if uint32(iV) <= uint32(uc) {
		cD = S4
		goto z
	}
	S5 = ub & 7
	S6 = S5 + uc + 1
	if uint32(iV) <= uint32(S6) {
		cD = S4
		goto z
	}
	ud = 1
	agu = int32(*(*uint16)(unsafe.Add(a, uint32(iW+S6<<(uint(ud)%32)))))
	agv = int32(*(*uint16)(unsafe.Add(a, uint32(iW+uc<<(uint(ud)%32)))))
	S7 = agu | agv<<(uint(S5<<(uint(ud)%32)+2)%32)&196608
	goto fq
Kj:
	if uint32(SU) < 4097 {
		goto Ki
	}
	SV = 64
	goto Kk
Kl:
	S3 = S2 + S0
	if uint32(iV) <= uint32(S3) {
		cD = SY
		goto z
	}
	agt = int32(*(*uint16)(unsafe.Add(a, uint32(iW+S3<<1))))
	S7 = agt
	goto fq
Kd:
	S8 = agq + cD<<2
	goto Ke
Kg:
	S9 = ue << 24
	goto Kh
Ea:
	ah = agx
	goto Eb
Ec:
	dc = Tc
	goto Ed
Ee:
	agz = m.G0
	uf = agz - 4096
	m.G0 = uf
	Td = 2000000
	if uint32(Td) <= uint32(ah) {
		goto Km
	}
	ug = ah
Kn:
	uh = ah - int32(uint32(ah)>>1)
	if uint32(uh) < uint32(ug) {
		goto Ko
	}
	n5 = uh
Kp:
	if 1025 <= uint32(n5) {
		goto Kq
	}
	m.StepsLeft = b - 1
	Fn418(m, dc, ah, uf, 1024, base.B2i32(uint32(ah) < 65))
	a = m.M
	b = m.StepsLeft
Kr:
	m.G0 = uf + 4096
	X = ag
	cl = ag
	bC = ag
	goto Q
Ks:
	m.StepsLeft = b - 1
	Fn191(m, 4, ui)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Km:
	ug = Td
	goto Kn
Ko:
	n5 = ug
	goto Kp
Kq:
	if 1073741823 < uint32(uh) {
		goto fr
	}
	ui = n5 << 2
	if 2147483645 <= uint32(ui) {
		goto fr
	}
	m.StepsLeft = b - 1
	uj = Fn1061(m, ui)
	a = m.M
	b = m.StepsLeft
	if uj == 0 {
		goto Ks
	}
	m.StepsLeft = b - 1
	Fn418(m, dc, ah, uj, n5, base.B2i32(uint32(ah) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, uj)
	a = m.M
	b = m.StepsLeft
	goto Kr
Ef:
	Te = Tc + 4
	goto Eg
Ei:
	un = Ti
	uo = ul
	up = iY
	Tj = un
	n6 = uo
	Tk = up
Kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Tk))) = Tj
	if n6 == dc {
		Tm = dc
		goto Ku
	}
	uq = n6 - 4
	Tl = *(*int32)(unsafe.Add(a, uint32(uq)))
	if uint32(Th) < uint32(int32(uint32(Tl)>>24)) {
		un = Tl
		uo = uq
		up = n6
		Tj = un
		n6 = uo
		Tk = up
		goto Kt
	}
	Tm = uq + 4
Ku:
	*(*int32)(unsafe.Add(a, uint32(Tm))) = Tf
	goto Ej
ti:
	ur = agA
	goto tj
tk:
	agC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 6 < uint32(iZ) {
		goto Kv
	}
	To = r
Kw:
	TQ = *(*int64)(unsafe.Add(a, uint32(To)))
	if ur == 1 {
		goto Kx
	}
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = 1
	L = f
	U = TQ
	goto a
Kv:
	To = agC
	goto Kw
Kx:
	if 6 < uint32(iZ) {
		goto Ky
	}
	Tp = W
Kz:
	*(*int32)(unsafe.Add(a, uint32(Tp))) = 0
	L = f
	U = TQ
	goto a
Ky:
	Tp = S
	goto Kz
}
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ha, xU, c, aB, xV, xW, nl, nm, xX, xY, xZ, x0, x1, nn, O, no int32
	var np, x2, nq, nr, hb, x3, x4, hc, ns, x5, bB, nt, nu, nv, db, dc int32
	var x6, x7, dd, hd, nw, nx, x8, x9, ya, he, yb, b6, ny, nz, yc, yd int32
	var nA, nB, b7, hf, ye, nC, yf, yg, yh, yi, yj, b8, yk, yl, nD, ym int32
	var nE, nF, yn, nG, yo, nH, hg, P, hh, nI, b9, yp, yq, nJ, hi, nK int32
	var nL, nM, de, df, bf, yr, hj, ys, nN, hk, yt, yu, A, nO, nP, nQ int32
	var nR, yv, yw, yx, hl, yy, hm, yz, yA, yB, yC, yD, dg, yE, yF, yG int32
	var yH, yI, dh, yJ, nS, di, nT, nU, yK, nV, nW, nX, yL, nY, nZ, yM int32
	var n0, n1, yN, n2, n3, yO, n4, n5, n6, yP, yQ, n7, n8, hn, n9, yR int32
	var ho, dj, dk, oa, yS, ob, oc, yT, yU, od, bg, hp, oe, hq, yV, hr int32
	var yW, yX, B, of, og, oh, oi, yY, yZ, y0, hs, y1, ht, y2, y3, y4 int32
	var y5, y6, dl, y7, y8, y9, za, zb, dm, zc, oj, dn, aC, zd, ok, do int32
	var ze, zf, dp, hu, hv, hw, zg, zh, hx, zi, zj, ah, zk, zl, zm, u int32
	var dq, hy, dr, ol, om, on, zn, oo, op, zo, zp, oq, or, ds, zq, zr int32
	var zs, zt, hz, zu, zv, os, a0, zw, k, ot, ou, hA, zx, zy, C, ov int32
	var ow, ox, ai, oy, zz, zA, zB, hB, zC, hC, zD, zE, zF, zG, zH, dt int32
	var zI, zJ, zK, zL, zM, du, zN, oz, dv, oA, zO, oB, zP, zQ, zR, zS int32
	var zT, dw, zU, zV, dx, hD, hE, hF, zW, zX, hG, zY, zZ, I, z0, ca int32
	var z1, z2, z3, oC, z4, z5, oD, z6, oE, hH, i, a1, dy, z7, a2, z8 int32
	var oF, z9, Aa, oG, Ab, oH, Ac, oI, Ad, oJ, Ae, oK, oL, hI, Af, Ag int32
	var oM, Ah, oN, oO, oP, oQ, oR, dz, Ai, oS, Aj, Ak, oT, Al, oU, Am int32
	var An, bC, Ao, hJ, oV, hK, Ap, oW, hL, dA, Aq, Ar, hM, oX, hN, As int32
	var oY, hO, At, Au, Av, Aw, oZ, Ax, aD, J, e, bD, bE, Ay, Az, AA int32
	var AB, o0, hP, AC, AD, AE, AF, hQ, AG, AH, hR, AI, o1, o2, AJ, hS int32
	var AK, AL, hT, AM, o3, o4, dB, bF, AN, AO, dC, hU, AP, AQ, AR, AS int32
	var AT, AU, AV, o5, AW, o6, o7, o8, o9, AX, AY, pa, AZ, pb, A0, A1 int32
	var pc, pd, A2, A3, A4, A5, A6, A7, A8, pe, hV, A9, pf, Ba, pg, a3 int32
	var Bb, cb, Bc, ph, Bd, Be, Bf, Bg, dD, Bh, Bi, pi, Bj, Bk, Bl, pj int32
	var Bm, Bn, dE, Bo, pk, pl, Bp, Bq, pm, Br, cc, pn, po, dF, Bs, Bt int32
	var Bu, pp, dG, Bv, Bw, Bx, By, pq, dH, Bz, BA, BB, pr, dI, BC, BD int32
	var BE, BF, BG, BH, ps, dJ, BI, BJ, BK, pt, dK, BL, BM, BN, BO, BP int32
	var BQ, BR, a4, BS, dL, BT, BU, dM, hW, hX, hY, BV, BW, hZ, BX, BY int32
	var aE, BZ, B0, B1, B2, pu, pv, B3, B4, B5, B6, B7, dN, B8, B9, dO int32
	var h0, h1, h2, Ca, Cb, h3, Cc, Cd, Q, Ce, bG, Cf, Cg, pw, Ch, Ci int32
	var cd, Cj, Ck, Cl, dP, Cm, Cn, dQ, h4, h5, h6, Co, Cp, h7, Cq, Cr int32
	var aj, Cs, Ct, Cu, bh, ce, Cv, Cw, px, Cx, Y, py, dR, Cy, Cz, CA int32
	var pz, dS, CB, CC, CD, CE, CF, pA, CG, p, pB, CH, h8, pC, pD, CI int32
	var h9, pE, CJ, pF, CK, pG, pH, CL, CM, ia, dT, dU, CN, CO, dV, ib int32
	var ic, id, CP, CQ, bH, pI, pJ, CR, pK, pL, ie, pM, pN, cf, CS, CT int32
	var ig, pO, pP, CU, CV, ih, pQ, pR, CW, pS, pT, CX, pU, CY, CZ, ii int32
	var pV, pW, C0, C1, C2, bi, C3, dW, C4, C5, dX, C6, C7, dY, C8, C9 int32
	var dZ, Da, pX, pY, Db, pZ, p0, Dc, Dd, p1, p2, De, Df, p3, ij, p4 int32
	var p5, p6, Dg, d, Dh, Di, Dj, Dk, p7, p8, Dl, ik, Dm, Dn, bj, Do int32
	var d0, Dp, Dq, d1, il, im, in, Dr, Ds, io, Dt, Du, F, Dv, Dw, ip int32
	var Dx, Dy, p9, Dz, DA, iq, j, ir, DB, a5, DC, qa, DD, DE, qb, DF int32
	var qc, DG, qd, DH, qe, DI, DJ, qf, qg, qh, qi, is, DK, DL, DM, qj int32
	var DN, DO, it, DP, iu, qk, iv, DQ, ql, iw, d2, DR, DS, ix, qm, iy int32
	var DT, qn, iz, DU, bI, DV, ak, bk, Z, cg, DW, ch, DX, ci, DY, d3 int32
	var DZ, d4, qo, d5, iA, qp, qq, d6, iB, D0, iC, d7, iD, iE, bl, qr int32
	var D1, iF, al, D2, qs, iG, qt, qu, qv, qw, qx, D3, D4, qy, qz, iH int32
	var aF, aa, bJ, bK, D5, D6, D7, D8, qA, iI, D9, Ea, Eb, Ec, iJ, Ed int32
	var Ee, iK, Ef, qB, qC, Eg, iL, Eh, Ei, iM, Ej, qD, qE, d8, bL, Ek int32
	var El, d9, iN, Em, En, Eo, Ep, Eq, Er, Es, qF, Et, qG, qH, qI, qJ int32
	var Eu, Ev, qK, Ew, qL, Ex, Ey, qM, qN, Ez, EA, EB, EC, ED, EE, EF int32
	var qO, iO, EG, qP, EH, qQ, a6, iP, EI, EJ, qR, qS, EK, qT, qU, qV int32
	var EL, qW, EM, EN, qX, EO, EP, qY, a7, cj, EQ, qZ, q0, ER, q1, q2 int32
	var ES, q3, ET, EU, q4, EV, EW, EX, EY, EZ, q5, ea, E0, E1, eb, iQ int32
	var iR, iS, E2, E3, iT, E4, E5, am, E6, E7, E8, E9, Fa, Fb, Fc, Fd int32
	var Fe, Ff, q6, Fg, ck, Fh, Fi, Fj, q7, Fk, cl, Fl, q8, Fm, Fn, Fo int32
	var Fp, ec, Fq, Fr, q9, Fs, Ft, Fu, ra, Fv, Fw, ed, Fx, rb, rc, Fy int32
	var Fz, rd, FA, bm, re, rf, ee, FB, FC, FD, rg, ef, FE, FF, FG, FH int32
	var rh, eg, FI, FJ, FK, ri, eh, FL, FM, FN, FO, FP, FQ, rj, ei, FR int32
	var FS, FT, rk, ej, FU, FV, FW, FX, FY, FZ, F0, cm, rl, F1, F2, iU int32
	var F3, F4, F5, ek, F6, el, F7, F8, em, iV, iW, iX, F9, Ga, iY, Gb int32
	var Gc, a8, Gd, Ge, Gf, cn, Gg, Gh, Gi, Gj, rm, rn, Gk, R, iZ, Gl int32
	var Gm, Gn, ro, Go, rp, rq, i0, K, i1, co, D, rr, Gp, Gq, en, rs int32
	var bn, Gr, r, Gs, i2, eo, rt, ru, rv, rw, rx, ry, rz, cp, ep, eq int32
	var er, es, Gt, Gu, Gv, Gw, Gx, rA, Gy, bM, rB, Gz, rC, GA, GB, rD int32
	var GC, GD, GE, rE, GF, i3, et, GG, GH, GI, y, GJ, v, rF, rG, rH int32
	var GK, rI, rJ, rK, GL, rL, rM, GM, rN, GN, GO, GP, GQ, GR, eu, GS int32
	var GT, ev, i4, i5, i6, GU, GV, i7, GW, GX, L, GY, GZ, G1, G2, i8 int32
	var rO, ab, i9, l, ja, G3, a9, G4, rP, G5, G6, rQ, G7, rR, G8, rS int32
	var G9, rT, Ha, Hb, rU, rV, rW, rX, rY, Hc, rZ, Hd, jb, He, jc, r0 int32
	var jd, Hf, r1, je, ew, Hg, Hh, jf, r2, jg, Hi, r3, jh, Hj, bN, bo int32
	var ac, cq, Hk, cr, Hl, cs, Hm, ex, Hn, ey, r4, ez, ji, r5, r6, eA int32
	var jj, Ho, jk, eB, jl, jm, bp, r7, Hp, bq, Hq, r8, jn, r9, sa, sb int32
	var sc, sd, Hr, Hs, se, sf, jo, aG, S, f, bO, bP, Ht, Hu, Hv, Hw int32
	var sg, jp, Hx, Hy, Hz, HA, jq, HB, HC, jr, HD, sh, si, HE, js, HF int32
	var HG, jt, HH, sj, sk, eC, bQ, HI, HJ, eD, ju, HK, HL, HM, HN, HO int32
	var HP, HQ, sl, HR, sm, sn, so, sp, HS, HT, sq, HU, sr, HV, HW, ss int32
	var st, HX, HY, HZ, H0, H1, H2, H3, su, jv, H4, sv, H5, sw, ba, jw int32
	var H6, sx, sy, H7, jx, H8, H9, eE, sz, an, sA, Ia, Ib, jy, Ic, Id int32
	var eF, sB, Ie, If, Ig, Ih, Ii, eG, Ij, Ik, eH, jz, jA, jB, Il, Im int32
	var jC, In, Io, br, sC, Ip, Iq, bR, ad, Ir, sD, sE, Is, It, Iu, Iv int32
	var jD, ct, jE, jF, sF, Iw, Ix, sG, Iy, sH, sI, eI, eJ, eK, jG, Iz int32
	var bs, sJ, bt, cu, jH, sK, eL, eM, sL, sM, sN, jI, sO, sP, sQ, jJ int32
	var eN, sR, sS, sT, sU, sV, sW, eO, IA, sX, IB, eP, IC, ID, IE, sY int32
	var sZ, s0, jK, IF, IG, IH, II, s1, eQ, IJ, IK, eR, jL, jM, jN, IL int32
	var IM, jO, IN, IO, ao, IP, IQ, IR, cv, s2, IS, aH, IT, eS, IU, IV int32
	var eT, jP, jQ, jR, IW, IX, jS, IY, IZ, aI, I0, jT, I1, I2, I3, eU int32
	var s3, I4, I5, I6, I7, I8, I9, Ja, Jb, Jc, Jd, Je, jU, Jf, eV, eW int32
	var Jg, Jh, eX, jV, jW, jX, Ji, Jj, jY, Jk, Jl, T, Jm, s4, Jn, Jo int32
	var s5, Jp, aJ, Jq, eY, Jr, Js, eZ, jZ, j0, j1, Jt, Ju, j2, Jv, Jw int32
	var aK, Jx, j3, Jy, Jz, JA, e0, s6, JB, JC, JD, JE, JF, JG, JH, JI int32
	var JJ, JK, JL, j4, JM, e1, s7, JN, aL, JO, e2, JP, JQ, e3, j5, j6 int32
	var j7, JR, JS, j8, JT, JU, aM, JV, j9, JW, JX, JY, e4, s8, JZ, J0 int32
	var J1, J2, J3, J4, J5, J6, J7, J8, J9, ka, Ka, e5, s9, ta, tb, kb int32
	var e6, Kb, Kc, e7, kc, kd, ke, Kd, Ke, kf, Kf, Kg, aN, Kh, tc, Ki int32
	var Kj, e8, Kk, Kl, e9, kg, kh, ki, Km, Kn, kj, Ko, Kp, aO, Kq, Kr int32
	var Ks, fa, Kt, Ku, fb, kk, kl, km, Kv, Kw, kn, Kx, Ky, bS, td, Kz int32
	var KA, KB, KC, KD, fc, KE, KF, fd, ko, kp, kq, KG, KH, kr, KI, KJ int32
	var aP, KK, bT, KL, KM, KN, te, KO, KP, KQ, tf, KR, KS, KT, KU, KV int32
	var fe, KW, KX, ff, ks, kt, ku, KY, KZ, kv, K0, K1, K2, K3, fg, K4 int32
	var K5, fh, kw, kx, ky, K6, K7, kz, K8, K9, E, La, Lb, Lc, tg, Ld int32
	var Le, fi, Lf, Lg, fj, kA, kB, kC, Lh, Li, kD, Lj, Lk, bU, th, Ll int32
	var Lm, Ln, kE, Lo, Lp, cw, ti, kF, Lq, Lr, bV, kG, kH, fk, Ls, Lt int32
	var fl, kI, kJ, kK, Lu, Lv, kL, Lw, Lx, aQ, Ly, Lz, LA, fm, LB, LC int32
	var fn, kM, kN, kO, LD, LE, kP, LF, LG, U, LH, LI, LJ, fo, LK, LL int32
	var fp, kQ, kR, kS, LM, LN, kT, LO, LP, z, LQ, LR, LS, LT, tj, tk int32
	var tl, tm, tn, fq, cx, kU, to, LU, kV, cy, LV, LW, cz, tp, kW, tq int32
	var tr, ts, tt, tu, LX, tv, tw, tx, ty, kX, kY, tz, tA, LY, tB, tC int32
	var kZ, tD, LZ, L0, L4, L5, L6, L9, tE, tF, tG, tH, k0, Ma, fr, cA int32
	var k1, Mb, k2, fs, Mc, Md, cB, tI, k3, tJ, tK, tL, tM, tN, Me, tO int32
	var tP, tQ, tR, k4, k5, tS, tT, Mf, tU, tV, k6, tW, Mg, Mh, Mi, Mj int32
	var Mk, tX, tY, tZ, t0, k7, Ml, ft, Mm, t1, Mn, k8, Mo, cC, Mp, Mq int32
	var Mr, fu, Ms, Mt, fv, k9, la, lb, Mu, Mv, lc, Mw, Mx, ap, My, Mz int32
	var MA, bu, cD, MB, MC, MD, t2, ME, MF, MG, MH, MI, t3, MJ, cE, MK int32
	var t4, ML, MM, MN, MO, fw, MP, MQ, t5, MR, MS, MT, t6, MU, MV, fx int32
	var MW, t7, t8, MX, MY, t9, MZ, ua, ub, q, uc, ud, fy, M0, M1, M2 int32
	var ue, fz, M3, M4, M5, M6, uf, fA, M7, M8, M9, ug, fB, Na, Nb, Nc int32
	var Nd, Ne, Nf, uh, fC, Ng, Nh, Ni, ui, fD, Nj, Nk, Nl, Nm, Nn, No int32
	var Np, Nq, fE, Nr, bW, Ns, fF, Nt, Nu, fG, ld, le, lf, Nv, Nw, lg int32
	var Nx, Ny, aq, Nz, NA, NB, cF, NC, ND, NE, ae, NF, ar, uj, fH, uk int32
	var NG, NH, cG, NI, t, NJ, lh, NK, NL, NM, NN, ul, fI, um, NO, un int32
	var uo, up, NP, NQ, NR, uq, NS, bX, NT, ur, us, ut, NU, NV, uu, fJ int32
	var li, NW, NX, NY, NZ, G, N0, fK, lj, N1, N2, N3, lk, N4, N5, uv int32
	var uw, ux, N6, uy, N7, fL, N8, N9, Oa, Ob, Oc, uz, uA, Od, ll, Oe int32
	var lm, uB, Of, fM, Og, Oh, fN, ln, lo, lp, Oi, Oj, lq, Ok, Ol, aR int32
	var Om, uC, lr, On, Oo, uD, Op, aS, uE, ls, fO, Oq, uF, Or, uG, fP int32
	var uH, bv, Os, s, Ot, lt, fQ, uI, uJ, uK, uL, uM, uN, uO, cH, fR int32
	var fS, fT, fU, Ou, Ov, Ow, Ox, Oy, uP, Oz, bY, uQ, OA, uR, OB, OC int32
	var uS, OD, OE, OF, uT, OG, lu, fV, OH, OI, w, OJ, h, lv, OK, OL int32
	var V, OM, as, uU, bZ, ON, OO, OP, OQ, uV, OR, uW, OS, OT, OU, OV int32
	var OW, OX, uX, uY, uZ, u0, bw, OY, OZ, O0, O1, O2, O3, O4, fW, u1 int32
	var fX, u2, O5, u3, u4, u5, O6, O7, O8, lw, O9, lx, u6, Pa, u7, Pb int32
	var Pc, Pd, Pe, Pf, fY, Pg, Ph, fZ, ly, lz, lA, Pi, Pj, lB, Pk, Pl int32
	var W, Pm, Pn, u8, Po, Pp, u9, lC, lD, n, lE, Pq, bb, Pr, va, Ps int32
	var Pt, vb, Pu, vc, Pv, vd, Pw, ve, Px, Py, vf, vg, vh, vi, vj, Pz int32
	var vk, PA, lF, PB, lG, vl, lH, PC, vm, lI, f0, PD, PE, lJ, vn, lK int32
	var PF, vo, lL, PG, aT, g, b0, bx, lM, b1, at, PH, PI, PJ, PK, vp int32
	var lN, PL, PM, PN, PO, lO, PP, PQ, lP, PR, vq, vr, PS, lQ, PT, PU int32
	var lR, PV, vs, vt, f1, b2, PW, PX, f2, lS, PY, PZ, P0, P1, P2, P3 int32
	var P4, vu, P5, vv, vw, vx, vy, P6, P7, vz, P8, vA, P9, Qa, vB, vC int32
	var Qb, Qc, Qd, Qe, Qf, Qg, Qh, vD, lT, Qi, vE, Qj, vF, bc, lU, Qk int32
	var f3, Ql, Qm, f4, lV, lW, lX, Qn, Qo, lY, Qp, Qq, au, Qr, Qs, Qt int32
	var b3, Qu, av, by, af, cI, Qv, cJ, Qw, cK, Qx, f5, Qy, f6, vG, f7 int32
	var lZ, vH, vI, f8, l4, Qz, l5, f9, l6, l7, bz, vJ, QA, vK, QB, vL int32
	var l8, vM, vN, vO, vP, vQ, QC, QD, vR, vS, l9, vT, QE, ga, vU, QF int32
	var QG, QH, QI, QJ, QK, QL, QM, QN, QO, QP, vV, QQ, QR, ag, vW, QS int32
	var gb, QT, QU, gc, ma, mb, mc, QV, QW, md, QX, QY, aU, QZ, cL, Q0 int32
	var Q1, Q2, vX, Q3, Q4, Q5, vY, Q6, Q7, Q8, Q9, Ra, me, gd, Rb, Rc int32
	var ge, mf, mg, mh, Rd, Re, mi, Rf, Rg, N, Rh, Ri, Rj, cM, mj, vZ int32
	var Rk, mk, cN, Rl, Rm, cO, v0, ml, v1, v2, v3, v4, v5, Rn, v6, v7 int32
	var v8, v9, mm, mn, wa, wb, Ro, wc, wd, mo, we, Rp, Rq, Rr, Rs, Rt int32
	var Ru, wf, wg, wh, wi, mp, Rv, gf, cP, mq, Rw, mr, gg, Rx, Ry, cQ int32
	var wj, ms, wk, wl, wm, wn, wo, Rz, wp, wq, wr, ws, mt, mu, wt, wu int32
	var RA, wv, ww, mv, wx, RB, RC, RD, RE, RF, wy, wz, wA, wB, mw, RG int32
	var gh, RH, wC, RI, mx, RJ, cR, RK, RL, RM, gi, RN, RO, gj, my, mz int32
	var mA, RP, RQ, mB, RR, RS, aw, RT, RU, RV, bd, RW, wD, cS, RX, RY int32
	var wE, wF, RZ, R0, R1, R2, R3, wG, wH, R4, cT, R5, wI, R6, R7, R8 int32
	var R9, gk, Sa, Sb, wJ, Sc, Sd, Se, wK, Sf, Sg, gl, Sh, wL, wM, Si int32
	var Sj, wN, Sk, wO, wP, ax, wQ, wR, gm, Sl, Sm, Sn, wS, gn, So, Sp int32
	var Sq, Sr, wT, gp, Ss, St, Su, wU, gq, Sv, Sw, Sx, Sy, Sz, SA, wV int32
	var gr, SB, SC, SD, wW, gs, SE, SF, SG, SH, SI, SJ, SK, be, SL, wX int32
	var wY, wZ, SM, gt, SN, SO, w0, w1, w2, w3, SP, SQ, SR, SS, ST, SU int32
	var w4, gu, SV, SW, gv, mC, mD, mE, SX, SY, mF, gw, SZ, S0, gx, mG int32
	var mH, mI, S1, S2, mJ, H, gy, S3, S4, S5, S6, S7, cU, S8, X, S9 int32
	var mK, Ta, cV, Tb, Tc, Td, gz, Te, Tf, gA, mL, mM, mN, Tg, Th, mO int32
	var Ti, Tj, ay, Tk, Tl, Tm, cW, Tn, w5, gB, To, Tp, Tq, w6, gC, Tr int32
	var Ts, Tt, Tu, Tv, Tw, gD, Tx, Ty, w7, Tz, aV, TA, w8, gE, TB, TC int32
	var TD, w9, gF, TE, TF, TG, TH, TI, b4, xa, cX, cY, mP, gG, xb, gH int32
	var TJ, TK, TL, xc, gI, TM, TN, TO, TP, TQ, TR, TS, xd, TT, mQ, TU int32
	var TV, mR, TW, gJ, TX, xe, TY, gK, TZ, T1, gL, mS, mT, mU, T2, T3 int32
	var mV, T4, T5, aW, T6, T7, T8, xf, gM, xg, xh, T9, mW, Ua, cZ, Ub int32
	var Uc, Ud, gN, Ue, Uf, gO, mX, mY, mZ, Ug, Uh, m0, Ui, Uj, az, Uk int32
	var Ul, Um, c0, m1, c1, c2, c3, xi, xj, gP, gQ, o, c4, gR, xk, gS int32
	var Un, Uo, Up, xl, gT, Uq, Ur, Us, Ut, Uu, Uv, Uw, gU, xm, xn, Ux int32
	var xo, Uy, gV, Uz, UA, gW, m2, m3, m4, UB, UC, m5, UD, UE, aX, UF int32
	var UG, UH, xp, m6, xq, gX, UI, UJ, gY, m7, m8, m9, UK, UL, na, UM int32
	var UN, aY, UO, UP, UQ, xr, UR, xs, US, UT, xt, UU, UV, xu, gZ, xv int32
	var g0, xw, UW, UX, xx, xy, g1, UY, nb, UZ, U0, g2, U1, U2, g3, nc int32
	var nd, ne, U3, U4, nf, U5, U6, aA, U7, U8, U9, aZ, Va, Vb, c5, c6 int32
	var bA, xz, x, ng, xA, Vc, nh, xB, ni, Vd, Ve, Vf, Vg, Vh, Vi, Vj int64
	var nj, Vk, Vl, xC, Vm, xD, Vn, Vo, Vp, xE, xF, xG, Vq, Vr, xH, g4 int64
	var Vs, Vt, Vu, Vv, xI, Vw, xJ, c7, c8, Vx, Vy, Vz, VA, VB, VC, VD int64
	var VE, VF, VG, VH, VI, xK, xL, VJ, VK, xM, VL, nk, xN, VM, VN, xO int64
	var xP, g5, xQ, VO, VP, VQ, VR, xR, VS, c9, VT, VU, VV, da, g6, VW int64
	var VX, g7, VY int64
	var b5, xS, xT, g8, g9 float64
	_, _, _ = D0, Ho, Qz
	ha = 0
	bA = 0
	xU = m.G0
	c = xU - 608
	m.G0 = c
	aB = l0 + 628
	xV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xz = *(*int64)(unsafe.Add(a, uint32(aB+xV<<5)))
	xW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nl = *(*int32)(unsafe.Add(a, uint32(xW)+8))
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(nl)+33)))
	xX = nm | 64
	*(*uint16)(unsafe.Add(a, uint32(nl)+33)) = uint16(xX)
	xY = *(*int32)(unsafe.Add(a, uint32(l0)))
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+4))
	m.StepsLeft = b - 1
	x0 = m.T0[xZ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(x0)+20)))
	if x1 == 1 {
		goto dj
	}
	O = l0 + 948
	no = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if no != 0 {
		goto dk
	}
	hb = 0
	m.StepsLeft = b - 1
	x3 = Fn3324(m, O, c+503, hb)
	a = m.M
	b = m.StepsLeft
	if x3 == hb {
		c5 = hb
		c6 = c
		goto v
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+503)))
	hc = x4
dl:
	if uint32((hc-56)&255) < 16 {
		goto aF
	}
	ns = hc & 255
	if uint32(ns-73) < 6 {
		goto aF
	}
	if ns != 17 {
		goto dm
	}
aF:
	x5 = m.G0
	bB = x5 - 32
	m.G0 = bB
	nt = l0 + 624
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nv = nu << 5
	db = nt + nv
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if uint32((dc-17)&255) <= 1 {
		goto dn
	}
	m.StepsLeft = b - 1
	yd = Fn3364(m, dc&255)
	a = m.M
	b = m.StepsLeft
	nA = dc
	nB = nv
	b7 = yd
do:
	hf = *(*int32)(unsafe.Add(a, uint32(l0+nB+628)))
	ye = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nC = *(*int32)(unsafe.Add(a, uint32(ye)+8))
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+5)))
	if yf&1 == 0 {
		goto dp
	}
dq:
	if b7 == 536871040 {
		goto dr
	}
	if b7 != 536870925 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = 8432773
	m.StepsLeft = b - 1
	yh = Fn2688(m, l0, hf, 171, bB)
	a = m.M
	b = m.StepsLeft
	if yh == 0 {
		goto N
	}
	b8 = 536870925
O:
	m.G0 = bB + 32
	if b8 == 0 {
		goto ds
	}
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hg = yk
	P = b8
aH:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nI = hh + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(hh)+16))
	yp = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(yp)+33)))
	if yq&32 != 0 {
		goto dt
	}
	if b9 == 0 {
		goto du
	}
	hi = b9
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+8)))
	nL = base.B2i32(nK == 14)
	if nK == 14 {
		de = nL
		df = b9
		goto P
	}
	nM = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	if nM != 0 {
		hi = nM
		goto dv
	}
	de = nL
	df = b9
P:
	x = *(*int64)(unsafe.Add(a, uint32(aB+hg<<5)))
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = nI
	*(*int32)(unsafe.Add(a, uint32(nI))) = c + 484
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = bf
	yr = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+492)) = uint8(yr)
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = hj + 16
	ys = *(*int32)(unsafe.Add(a, uint32(hj)+16))
	*(*int32)(unsafe.Add(a, uint32(hj)+16)) = c + 472
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = ys
	nN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(nN)
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yt = *(*int32)(unsafe.Add(a, uint32(hk)+20))
	*(*int32)(unsafe.Add(a, uint32(hk)+20)) = c + 440
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(yu)+80))
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+36))
	nQ = nP + nN
	*(*int32)(unsafe.Add(a, uint32(nO)+36)) = nQ
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = hk + 20
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = yt
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = A
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if nQ == bf {
		goto dw
	}
	yw = *(*int32)(unsafe.Add(a, uint32(nR)+8))
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	hl = *(*int32)(unsafe.Add(a, uint32(A)+144))
	if hl == 0 {
		goto dx
	}
	yI = *(*int32)(unsafe.Add(a, uint32(A)+140))
	dh = *(*int32)(unsafe.Add(a, uint32(yI+hl<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = hl - 1
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+392)))
	if yJ == 0 {
		goto aI
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if nS == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, nS)
	a = m.M
	b = m.StepsLeft
aI:
	base.MemoryFill(m, dh, int32(0), int32(393))
	di = dh
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = di
	if di == 0 {
		goto o
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if nT != 0 {
		goto dy
	}
	nW = c + 264
	nX = 0
	m.StepsLeft = b - 1
	yL = Fn3324(m, O, nW, nX)
	a = m.M
	b = m.StepsLeft
	if yL == nX {
		goto o
	}
	nY = nW
dz:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY))))
	if nZ != 54 {
		goto dA
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if n2 != 0 {
		goto dB
	}
	n6 = 0
	m.StepsLeft = b - 1
	yP = Fn3324(m, O, c+503, n6)
	a = m.M
	b = m.StepsLeft
	if yP == n6 {
		goto o
	}
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+503)))
	n7 = yQ
dC:
	n8 = 1
	hn = 0
	m.StepsLeft = b - 1
	n9 = Fn2697(m, l0, l1, n8, n7&255, hn, hn)
	a = m.M
	b = m.StepsLeft
	if n9 == hn {
		goto o
	}
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ho = yR
	dj = n8
	dk = n9
dD:
	if ho != 0 {
		goto dE
	}
	m.StepsLeft = b - 1
	yT = Fn3324(m, O, c+264, 2)
	a = m.M
	b = m.StepsLeft
	if yT == 0 {
		goto dF
	}
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+264)))
	od = yU
dG:
	if od&255 == 13 {
		goto dH
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 199, 0, 1)
	a = m.M
	b = m.StepsLeft
dF:
	gP = 0
	gQ = bf
	o = c
	c4 = O
	gR = dk
	g7 = bA
Q:
	xk = *(*int32)(unsafe.Add(a, uint32(o)+460))
	if xk != 0 {
		goto dI
	}
dJ:
	xl = *(*int32)(unsafe.Add(a, uint32(o)+452))
	if xl != 0 {
		goto dK
	}
dL:
	Ut = *(*int32)(unsafe.Add(a, uint32(o)+440))
	Uu = *(*int32)(unsafe.Add(a, uint32(o)+444))
	*(*int32)(unsafe.Add(a, uint32(Ut))) = Uu
	Uv = *(*int32)(unsafe.Add(a, uint32(o)+472))
	Uw = *(*int32)(unsafe.Add(a, uint32(o)+476))
	*(*int32)(unsafe.Add(a, uint32(Uv))) = Uw
	gU = 0
	if gP == gU {
		aZ = gU
		goto f
	}
	if P == 0 {
		goto dM
	}
	xm = 0
	if l2 == xm {
		goto dN
	}
	xq = xm
dO:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	UI = *(*int32)(unsafe.Add(a, uint32(gX)+32))
	if uint32(UI) <= 23 {
		goto dP
	}
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if gY == 0 {
		goto aK
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	m8 = (0-m7)&7 + m7
	m9 = m8 + 24
	UK = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	if base.B2i32(uint32(UK) < uint32(m9))|base.B2i32(uint32(m9) < uint32(m7)) != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = m9
	if m8 != 0 {
		aY = m8
		goto aL
	}
aK:
	m.StepsLeft = b - 1
	UL = Fn2611(m, gX, 24)
	a = m.M
	b = m.StepsLeft
	na = UL
dQ:
	if na != 0 {
		aY = na
		goto aL
	}
	UM = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	UN = 1
	*(*uint8)(unsafe.Add(a, uint32(UM)+73)) = uint8(UN)
	aZ = 0
f:
	Va = *(*int32)(unsafe.Add(a, uint32(o)+484))
	Vb = *(*int32)(unsafe.Add(a, uint32(o)+488))
	*(*int32)(unsafe.Add(a, uint32(Va))) = Vb
	c5 = aZ
	c6 = o
v:
	m.G0 = c6 + 608
	m.StepsLeft = b
	return c5
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	nn = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 281, nn, 1)
	a = m.M
	b = m.StepsLeft
	c5 = nn
	c6 = c
	goto v
dk:
	np = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = no - np
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nq = (x2 + np) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nq
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+nq<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+503)) = uint8(nr)
	hc = nr
	goto dl
dm:
	if l2 == 0 {
		goto dR
	}
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	nG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = yn + nG
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nH = (yo - nG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nH
	hg = nH
	P = ha
	goto aH
dS:
	m.StepsLeft = b - 1
	Fn10874(m, hd, nx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	x6 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(db)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if dd&-268435456 == 268435456 {
		goto dT
	}
	he = dd & -268238848
	if he != 537001984 {
		goto dU
	}
	b6 = 2
x:
	if b6 != x7-x6 {
		goto dV
	}
	ny = dc
dW:
	nz = nu << 5
	yc = *(*int32)(unsafe.Add(a, uint32(nt+nz)+16))
	nA = ny
	nB = nz
	b7 = yc
	goto do
dT:
	hd = dd & 268435455
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+276))
	if uint32(nx) <= uint32(hd) {
		goto dS
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(nw)+272))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8+hd<<2)))
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+4))
	b6 = ya
	goto x
dX:
	b6 = 3
	goto x
dU:
	if he == 536936448 {
		b6 = 1
		goto x
	}
	if he != 536870912 {
		goto dX
	}
	yb = *(*int32)(unsafe.Add(a, uint32(dd&65535*12)+uint32(_consts[1])))
	b6 = yb
	goto x
dV:
	ny = 126
	goto dW
N:
	b8 = 0
	goto O
dr:
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 8482065
	m.StepsLeft = b - 1
	yj = Fn2688(m, l0, hf, 171, bB+16)
	a = m.M
	b = m.StepsLeft
	if yj != 0 {
		b8 = 536871040
		goto O
	}
	goto N
aG:
	m.StepsLeft = b - 1
	yi = Fn2679(m, l0, b7, hf, l1, nA&255)
	a = m.M
	b = m.StepsLeft
	if yi == 0 {
		goto N
	}
	b8 = b7
	goto O
dp:
	yg = int32(*(*uint16)(unsafe.Add(a, uint32(nC)+33)))
	if yg&64 == 0 {
		goto aG
	}
	goto dq
ds:
	c5 = 0
	c6 = c
	goto v
dR:
	if l3 == 0 {
		nF = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 299, nF, 1)
		a = m.M
		b = m.StepsLeft
		c5 = nF
		c6 = c
		goto v
	}
	yl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	nD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = yl + nD
	ym = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nE = (ym - nD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nE
	hg = nE
	P = 536870991
	goto aH
dt:
	de = 1
	df = b9
	goto P
du:
	nJ = 0
	de = nJ
	df = nJ
	goto P
o:
	xj = 0
	gP = xj
	gQ = bf
	o = c
	c4 = O
	gR = xj
	g7 = bA
	goto Q
dw:
	yv = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, yv, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	goto o
dx:
	yy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hm = yy + 1
	yz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(yz) < uint32(hm) {
		goto dY
	}
dZ:
	yB = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if uint32(yB) < uint32(hm) {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	dg = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		base.MemoryFill(m, dg, int32(0), int32(400))
		yE = *(*int32)(unsafe.Add(a, uint32(A)))
		yF = *(*int32)(unsafe.Add(a, uint32(A)+4))
		*(*int32)(unsafe.Add(a, uint32(yE+yF<<2))) = dg
		yG = *(*int32)(unsafe.Add(a, uint32(A)+4))
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = yG + 1
		di = dg
		goto aJ
	}
aM:
	yH = 1
	*(*uint8)(unsafe.Add(a, uint32(yx)+73)) = uint8(yH)
	di = 0
	goto aJ
dY:
	m.StepsLeft = b - 1
	yA = Fn2953(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if yA == 0 {
		goto aM
	}
	goto dZ
d0:
	yC = *(*int32)(unsafe.Add(a, uint32(A)+144))
	m.StepsLeft = b - 1
	yD = Fn2953(m, A+140, hm-yC)
	a = m.M
	b = m.StepsLeft
	if yD == 0 {
		goto aM
	}
	goto d1
dy:
	nU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nT - nU
	yK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nV = (yK + nU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nV
	nY = l0 + nV<<5 + 624
	goto dz
dA:
	yM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	n0 = 1
	n1 = yM + n0
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = n1
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (yN - n0) & 3
	ho = n1
	dj = ha
	dk = ha
	goto dD
dB:
	n3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = n2 - n3
	yO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n4 = (yO + n3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = n4
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n4<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+503)) = uint8(n5)
	n7 = n5
	goto dC
dH:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = bg
	ng = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = ng
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = ng
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ng
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = 34359738368
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(hp)
	oe = c + 312
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = oe
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hq + 16
	yV = *(*int32)(unsafe.Add(a, uint32(hq)+16))
	*(*int32)(unsafe.Add(a, uint32(hq)+16)) = c + 252
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = yV
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yW = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	*(*int32)(unsafe.Add(a, uint32(hr)+20)) = c + 220
	yX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(yX)+80))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	og = *(*int32)(unsafe.Add(a, uint32(of)+36))
	oh = og + hp
	*(*int32)(unsafe.Add(a, uint32(of)+36)) = oh
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = hr + 20
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = yW
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = og
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = B
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oh == bg {
		goto d2
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(oi)+8))
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	hs = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if hs == 0 {
		goto d3
	}
	zb = *(*int32)(unsafe.Add(a, uint32(B)+140))
	dm = *(*int32)(unsafe.Add(a, uint32(zb+hs<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = hs - 1
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+392)))
	if zc == 0 {
		goto aN
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if oj == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, oj)
	a = m.M
	b = m.StepsLeft
aN:
	base.MemoryFill(m, dm, int32(0), int32(393))
	dn = dm
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = dn
	if dn == 0 {
		goto d4
	}
	aC = l0 + 920
	zd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ok = *(*int32)(unsafe.Add(a, uint32(aB+zd<<5)))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ze = *(*int32)(unsafe.Add(a, uint32(do)+32))
	if uint32(ze) <= 31 {
		goto d5
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if dp == 0 {
		goto aP
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	hv = (0-hu)&7 + hu
	hw = hv + 32
	zg = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if base.B2i32(uint32(zg) < uint32(hw))|base.B2i32(uint32(hw) < uint32(hu)) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = hw
	if hv != 0 {
		ah = hv
		goto aQ
	}
aP:
	m.StepsLeft = b - 1
	zh = Fn2611(m, do, 32)
	a = m.M
	b = m.StepsLeft
	hx = zh
d6:
	if hx != 0 {
		ah = hx
		goto aQ
	}
	zi = *(*int32)(unsafe.Add(a, uint32(aC)))
	zj = 1
	*(*uint8)(unsafe.Add(a, uint32(zi)+73)) = uint8(zj)
	u = 0
d7:
	if u == 0 {
		goto b
	}
	dq = base.I32_wrap_i64(xz)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = u
	if nZ == 54 {
		goto d8
	}
	hy = 9
d9:
	dr = l0 + 624
	ol = l0 + 756
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if om != 0 {
		goto ea
	}
	m.StepsLeft = b - 1
	zo = Fn3324(m, O, c+607, 2)
	a = m.M
	b = m.StepsLeft
	if zo == 0 {
		goto b
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	oq = zp
eb:
	or = oq & 255
	switch or - 2 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto R
	case 12:
		goto ec
	default:
	}
	if or == 67 {
		goto ed
	}
R:
	Gj = *(*int32)(unsafe.Add(a, uint32(ol)))
	rm = 1
	rn = Gj + rm
	*(*int32)(unsafe.Add(a, uint32(ol))) = rn
	Gk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Gk - rm) & 3
	R = 0
	iZ = rn
aR:
	if iZ != 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	Gm = Fn3324(m, O, c+540, 2)
	a = m.M
	b = m.StepsLeft
	if Gm == 0 {
		goto b
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ro = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Gn + ro
	Go = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rp = (Go - ro) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rp
	rq = rp
ef:
	xE = *(*int64)(unsafe.Add(a, uint32(l0+628+(rq<<5+32)&96)))
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = i0
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(i0)
	m.StepsLeft = b - 1
	K = Fn2701(m, l0, l1, 2, c+540, u, c+596, c+600)
	a = m.M
	b = m.StepsLeft
	if K == i0 {
		goto b
	}
	xF = xE & 4294967295
	i1 = base.I32_wrap_i64(xE)
	co = *(*int32)(unsafe.Add(a, uint32(c)+596))
	if uint32(co-11) <= 1 {
		goto eg
	}
	if uint32(co-9) < 4294967290 {
		goto eh
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if R == 0 {
		goto ei
	}
	if ae == 536871282 {
		goto aS
	}
ej:
	ar = co
	uj = 0
	fH = ae
ek:
	switch ar - 3 {
	case 0, 1:
		goto el
	default:
	case 6, 7:
		fJ = P
		goto S
	}
	NU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(dr+NU<<5))))
	if NV != 12 {
		goto em
	}
	uu = 0
en:
	fJ = uu
S:
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+572)) = uint8(li)
	*(*uint8)(unsafe.Add(a, uint32(c)+540)) = uint8(li)
	if uj == li {
		lm = i1
		goto aT
	}
	NW = *(*int32)(unsafe.Add(a, uint32(l0)))
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+4))
	m.StepsLeft = b - 1
	NY = m.T0[NX].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	NZ = int32(*(*uint8)(unsafe.Add(a, uint32(NY)+20)))
	if NZ != 0 {
		lm = dq
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = l0
	G = c + 540
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+32)))
	if N0 != 0 {
		goto eo
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c+536)))
	lj = *(*int32)(unsafe.Add(a, uint32(fK)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = lj + 20
	N1 = *(*int32)(unsafe.Add(a, uint32(lj)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = N1
	*(*int32)(unsafe.Add(a, uint32(lj)+20)) = G
	N2 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)+80))
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = lk
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = N3
	N4 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+80))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = lk
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = N5
	uv = *(*int32)(unsafe.Add(a, uint32(fK)+20))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+36))
	ux = 1
	*(*int32)(unsafe.Add(a, uint32(uv)+36)) = uw + ux
	*(*uint8)(unsafe.Add(a, uint32(G)+32)) = uint8(ux)
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = lk
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = uw
	N6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if N6 == 0 {
		goto w
	}
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N7 = m.G0
	fL = N7 - 16
	m.G0 = fL
	N8 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if N8 == -1 {
		goto ep
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Ob = *(*int32)(unsafe.Add(a, uint32(uy)+8))
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)))
	m.StepsLeft = b - 1
	uz = Fn2640(m, Oa, Oc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = uz
	uA = base.B2i32(uz != 0)
eq:
	m.G0 = fL + 16
	if uA == 0 {
		goto er
	}
	Od = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xM = *(*int64)(unsafe.Add(a, uint32(aB+Od<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = xM
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = xM
	ll = 0
	m.StepsLeft = b - 1
	Oe = Fn2682(m, l0, 536871016, 4, c+128, ll)
	a = m.M
	b = m.StepsLeft
	if Oe == ll {
		aV = ll
		goto d
	}
	lm = dq
aT:
	uB = ar - 3
	if uint32(uB) < 8 {
		goto es
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	oa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ho - oa
	yS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ob = (yS + oa) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ob
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ob<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+264)) = uint8(oc)
	od = oc
	goto dG
T:
	xb = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if xb != 0 {
		goto et
	}
eu:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if xc != 0 {
		goto ev
	}
ew:
	TP = *(*int32)(unsafe.Add(a, uint32(c)+220))
	TQ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(TP))) = TQ
	TR = *(*int32)(unsafe.Add(a, uint32(c)+252))
	TS = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(TR))) = TS
	if mP == 0 {
		goto ex
	}
	TT = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if TT != 0 {
		goto ey
	}
ez:
	TV = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if TV != 0 {
		goto eA
	}
eB:
	if P == 0 {
		xg = O
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = x
	gJ = 0
	m.StepsLeft = b - 1
	TX = Fn2682(m, l0, P, 5, c+56, gJ)
	a = m.M
	b = m.StepsLeft
	if TX == gJ {
		m1 = gJ
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = x
	if P == 536870925 {
		goto eC
	}
eD:
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	TZ = *(*int32)(unsafe.Add(a, uint32(gK)+32))
	if uint32(TZ) <= 23 {
		goto eE
	}
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if gL == 0 {
		goto aV
	}
	mS = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	mT = (0-mS)&7 + mS
	mU = mT + 24
	T2 = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	if base.B2i32(uint32(T2) < uint32(mU))|base.B2i32(uint32(mU) < uint32(mS)) != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = mU
	if mT != 0 {
		aW = mT
		goto aW
	}
aV:
	m.StepsLeft = b - 1
	T3 = Fn2611(m, gK, 24)
	a = m.M
	b = m.StepsLeft
	mV = T3
eF:
	if mV != 0 {
		aW = mV
		goto aW
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	T5 = 1
	*(*uint8)(unsafe.Add(a, uint32(T4)+73)) = uint8(T5)
	gM = 0
eG:
	if gM != 0 {
		xg = gM
		goto aU
	}
	c1 = gJ
	c2 = gM
	c3 = 0
V:
	xi = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if xi == oe {
		gP = c3
		gQ = c1
		o = c
		c4 = c2
		gR = dk
		g7 = g6
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, xi)
	a = m.M
	b = m.StepsLeft
	gP = c3
	gQ = c1
	o = c
	c4 = c2
	gR = dk
	g7 = g6
	goto Q
d2:
	yY = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, yY, 133, c+80, 2)
	a = m.M
	b = m.StepsLeft
	mP = 0
	gG = bg
	g6 = bA
	goto T
d3:
	y1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ht = y1 + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(y2) < uint32(ht) {
		goto eH
	}
eI:
	y4 = *(*int32)(unsafe.Add(a, uint32(B)+148))
	if uint32(y4) < uint32(ht) {
		goto eJ
	}
eK:
	m.StepsLeft = b - 1
	dl = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		base.MemoryFill(m, dl, int32(0), int32(400))
		y7 = *(*int32)(unsafe.Add(a, uint32(B)))
		y8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
		*(*int32)(unsafe.Add(a, uint32(y7+y8<<2))) = dl
		y9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = y9 + 1
		dn = dl
		goto aO
	}
aX:
	za = 1
	*(*uint8)(unsafe.Add(a, uint32(y0)+73)) = uint8(za)
	dn = 0
	goto aO
eH:
	m.StepsLeft = b - 1
	y3 = Fn2953(m, B, 1)
	a = m.M
	b = m.StepsLeft
	if y3 == 0 {
		goto aX
	}
	goto eI
eJ:
	y5 = *(*int32)(unsafe.Add(a, uint32(B)+144))
	m.StepsLeft = b - 1
	y6 = Fn2953(m, B+140, ht-y5)
	a = m.M
	b = m.StepsLeft
	if y6 == 0 {
		goto aX
	}
	goto eK
d4:
	mP = 0
	gG = bg
	g6 = bA
	goto T
p:
	mP = cX
	gG = cY
	g6 = da << 32
	goto T
b:
	xa = 0
	cX = xa
	cY = xa
	da = bA
	goto p
aQ:
	zk = 1105
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(zk)
	xA = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = xA
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = xA
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ah + 16
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	zm = zl & 248
	*(*uint8)(unsafe.Add(a, uint32(ah)+2)) = uint8(zm)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = base.I64_extend_i32_u(ok) | base.I64_extend_i32_u(ok+1)<<32
	u = ah
	goto d7
d5:
	m.StepsLeft = b - 1
	zf = Fn2612(m, do, 32)
	a = m.M
	b = m.StepsLeft
	hx = zf
	goto d6
d8:
	hy = 10
	goto d9
l:
	m.StepsLeft = b - 1
	Fn2623(m, l0, i1, b4, 0)
	a = m.M
	b = m.StepsLeft
	goto b
aS:
	b4 = 186
	goto l
ea:
	on = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = om - on
	zn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oo = (zn + on) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = oo
	op = int32(*(*uint8)(unsafe.Add(a, uint32(dr+oo<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+607)) = uint8(op)
	oq = op
	goto eb
ed:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if pY != 0 {
		goto eL
	}
	p0 = 0
	m.StepsLeft = b - 1
	Dc = Fn3324(m, O, c+607, p0)
	a = m.M
	b = m.StepsLeft
	if Dc == p0 {
		goto b
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	p1 = 1
	p2 = Dd + p1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = p2
	De = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (De - p1) & 3
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+607)))
	p3 = Df
	ij = p2
eM:
	p4 = 1
	p5 = p3 & 255
	switch p5 - 2 {
	case 0, 12, 13:
		goto R
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		R = p4
		iZ = ij
		goto aR
	case 11:
		goto eN
	default:
	}
	if p5 == 110 {
		goto R
	}
	R = p4
	iZ = ij
	goto aR
ec:
	ds = 0
	zq = *(*int32)(unsafe.Add(a, uint32(c)+284))
	zr = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if zq == ds-zr {
		goto eO
	}
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = x
	m.StepsLeft = b - 1
	zs = Fn2682(m, l0, 536871018, 18, c+144, 1)
	a = m.M
	b = m.StepsLeft
	if zs == 0 {
		cX = 0
		cY = ds
		da = bA
		goto p
	}
eO:
	zt = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if zt != 0 {
		goto eP
	}
eQ:
	zv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vc = *(*int64)(unsafe.Add(a, uint32(aB+zv<<5)))
	nh = int64(uint64(Vc) >> 32)
	os = base.I32_wrap_i64(nh)
	a0 = c + 264
	zw = m.G0
	k = zw - 256
	m.G0 = k
	ot = c + 484
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+12))
	if ou == 0 {
		goto eR
	}
	p = ou
eS:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = os
	pB = 1
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+34)))
	if CH&pB != 0 {
		goto eT
	}
eU:
	pE = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	CJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	pF = pE + CJ
	CK = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	pG = CK | pE
	if pF|pG == 0 {
		bi = pB
		goto m
	}
	pH = base.B2i32(pG != 0)
	if dj|pH != 0 {
		goto z
	}
	CL = int32(*(*uint16)(unsafe.Add(a, uint32(p)+88)))
	if CL&1 == 0 {
		goto z
	}
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+28)))
	if CM&1 == 0 {
		goto z
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	if ia == 0 {
		goto z
	}
	if 268435455 < uint32(ia) {
		goto aY
	}
	dT = ia << 4
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	CN = *(*int32)(unsafe.Add(a, uint32(dU)+32))
	if uint32(CN) < uint32(dT) {
		goto eV
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if dV == 0 {
		goto aZ
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	ic = (0-ib)&7 + ib
	id = ic + dT
	CP = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if base.B2i32(uint32(CP) < uint32(id))|base.B2i32(uint32(id) < uint32(ib)) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = id
	if ic != 0 {
		bH = ic
		goto a0
	}
aZ:
	m.StepsLeft = b - 1
	CQ = Fn2611(m, dU, dT)
	a = m.M
	b = m.StepsLeft
	bH = CQ
a0:
	if bH == 0 {
		goto aY
	}
	pI = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	if pI != 0 {
		goto eW
	}
	ie = 0
	nj = base.I64_extend_i32_u(bH) << 32
a1:
	*(*int64)(unsafe.Add(a, uint32(p)+80)) = nj
	pM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pN = pM | 2097152
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = pN
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = ie | pF<<2
	cf = 1
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+34)))
	if CS&cf == 0 {
		goto eX
	}
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+89)))
	if CT&2 == 0 {
		goto a2
	}
	ig = *(*int32)(unsafe.Add(a, uint32(p)+64))
	pO = *(*int32)(unsafe.Add(a, uint32(p)+36))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+100))
	if uint32(pP) <= uint32(ig) {
		goto eY
	}
	CU = *(*int32)(unsafe.Add(a, uint32(pO)+96))
	*(*int32)(unsafe.Add(a, uint32(CU+ig*36))) = pN
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+89)))
	if CV&2 == 0 {
		goto a2
	}
	ih = *(*int32)(unsafe.Add(a, uint32(p)+64))
	pQ = *(*int32)(unsafe.Add(a, uint32(p)+36))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+100))
	if uint32(pR) <= uint32(ih) {
		goto eZ
	}
	CW = *(*int32)(unsafe.Add(a, uint32(pQ)+96))
	pS = *(*int32)(unsafe.Add(a, uint32(p)+76))
	pT = base.I32_rotr(pS&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(CW+ih*36)+28)) = pT<<5&1073741824 | pT<<7 | int32(uint32(pS)>>2)
a2:
	CX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pU = CX | 131072
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = pU
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	if CY&256 == 0 {
		bi = cf
		goto m
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+89)))
	if CZ&2 == 0 {
		bi = cf
		goto m
	}
	ii = *(*int32)(unsafe.Add(a, uint32(p)+64))
	pV = *(*int32)(unsafe.Add(a, uint32(p)+36))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+100))
	if uint32(pW) <= uint32(ii) {
		goto e0
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(pV)+96))
	*(*int32)(unsafe.Add(a, uint32(C0+ii*36))) = pU
	bi = cf
m:
	m.G0 = k + 256
	if bi == 0 {
		goto e1
	}
	m.StepsLeft = b - 1
	pX = Fn2699(m, l0, c+220, u)
	a = m.M
	b = m.StepsLeft
	cX = base.B2i32(pX != 0)
	cY = pX
	da = nh
	goto p
eP:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = x
	hz = 0
	m.StepsLeft = b - 1
	zu = Fn2682(m, l0, 536871014, 18, c+136, hz)
	a = m.M
	b = m.StepsLeft
	if zu == hz {
		cX = hz
		cY = ds
		da = bA
		goto p
	}
	goto eQ
e0:
	C9 = m.G0
	dZ = C9 - 16
	m.G0 = dZ
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = pW
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ii
	m.StepsLeft = b - 1
	Da = Fn10873(m, 8584077, dZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Da
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	C7 = m.G0
	dY = C7 - 16
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = pR
	*(*int32)(unsafe.Add(a, uint32(dY))) = ih
	m.StepsLeft = b - 1
	C8 = Fn10873(m, 8584077, dY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = C8
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	C5 = m.G0
	dX = C5 - 16
	m.G0 = dX
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = pP
	*(*int32)(unsafe.Add(a, uint32(dX))) = ig
	m.StepsLeft = b - 1
	C6 = Fn10873(m, 8584077, dX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = C6
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	C3 = m.G0
	dW = C3 - 16
	m.G0 = dW
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = pD
	*(*int32)(unsafe.Add(a, uint32(dW))) = h8
	m.StepsLeft = b - 1
	C4 = Fn10873(m, 8584077, dW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = C4
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zx = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	*(*int32)(unsafe.Add(a, uint32(hA)+20)) = k + 40
	zy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(zy)+80))
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+36))
	ox = ow + 1
	*(*int32)(unsafe.Add(a, uint32(ov)+36)) = ox
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = hA + 20
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = zx
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = ow
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = C
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ox == ai {
		goto e3
	}
	zA = *(*int32)(unsafe.Add(a, uint32(oy)+8))
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if hB == 0 {
		goto e4
	}
	zM = *(*int32)(unsafe.Add(a, uint32(C)+140))
	du = *(*int32)(unsafe.Add(a, uint32(zM+hB<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = hB - 1
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(du)+392)))
	if zN == 0 {
		goto a3
	}
	oz = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if oz == 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, oz)
	a = m.M
	b = m.StepsLeft
a3:
	base.MemoryFill(m, du, int32(0), int32(393))
	dv = du
a4:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = dv
	if dv == 0 {
		Y = ai
		goto c
	}
	oA = l0 + 628
	zO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xB = *(*int64)(unsafe.Add(a, uint32(oA+zO<<5)))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = xB
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = xB
	oB = 0
	m.StepsLeft = b - 1
	zP = Fn2682(m, l0, 536871016, 4, k+24, oB)
	a = m.M
	b = m.StepsLeft
	if zP == oB {
		Y = ai
		goto c
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+4))
	m.StepsLeft = b - 1
	zS = m.T0[zR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(zS)+20)))
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	zU = *(*int32)(unsafe.Add(a, uint32(dw)+32))
	if uint32(zU) <= 27 {
		goto e5
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto a5
	}
	hD = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	hE = (0-hD)&7 + hD
	hF = hE + 28
	zW = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if base.B2i32(uint32(zW) < uint32(hF))|base.B2i32(uint32(hF) < uint32(hD)) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = hF
	if hE != 0 {
		I = hE
		goto a6
	}
a5:
	m.StepsLeft = b - 1
	zX = Fn2611(m, dw, 28)
	a = m.M
	b = m.StepsLeft
	hG = zX
e6:
	if hG != 0 {
		I = hG
		goto a6
	}
	zY = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	zZ = 1
	*(*uint8)(unsafe.Add(a, uint32(zY)+73)) = uint8(zZ)
	Y = ai
c:
	py = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if py != 0 {
		goto e7
	}
e8:
	pz = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if pz != 0 {
		goto e9
	}
fa:
	CE = *(*int32)(unsafe.Add(a, uint32(k)+40))
	CF = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(CE))) = CF
	pA = 0
	if Y == pA {
		bi = pA
		goto m
	}
	CG = *(*int32)(unsafe.Add(a, uint32(ot)+12))
	p = CG
	goto eS
e3:
	zz = *(*int32)(unsafe.Add(a, uint32(oy)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, zz, 133, k, 2)
	a = m.M
	b = m.StepsLeft
	Y = ai
	goto c
e4:
	zC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hC = zC + 1
	zD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(zD) < uint32(hC) {
		goto fb
	}
fc:
	zF = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if uint32(zF) < uint32(hC) {
		goto fd
	}
fe:
	m.StepsLeft = b - 1
	dt = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if dt != 0 {
		base.MemoryFill(m, dt, int32(0), int32(400))
		zI = *(*int32)(unsafe.Add(a, uint32(C)))
		zJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
		*(*int32)(unsafe.Add(a, uint32(zI+zJ<<2))) = dt
		zK = *(*int32)(unsafe.Add(a, uint32(C)+4))
		*(*int32)(unsafe.Add(a, uint32(C)+4)) = zK + 1
		dv = dt
		goto a4
	}
a7:
	zL = 1
	*(*uint8)(unsafe.Add(a, uint32(zB)+73)) = uint8(zL)
	dv = 0
	goto a4
fb:
	m.StepsLeft = b - 1
	zE = Fn2953(m, C, 1)
	a = m.M
	b = m.StepsLeft
	if zE == 0 {
		goto a7
	}
	goto fc
fd:
	zG = *(*int32)(unsafe.Add(a, uint32(C)+144))
	m.StepsLeft = b - 1
	zH = Fn2953(m, C+140, hC-zG)
	a = m.M
	b = m.StepsLeft
	if zH == 0 {
		goto a7
	}
	goto fe
a6:
	z0 = 1047
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(z0)
	if dj != 0 {
		goto ff
	}
	ca = 6
fg:
	*(*uint8)(unsafe.Add(a, uint32(I)+24)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	ni = base.I64_extend_i32_u(dq) | base.I64_extend_i32_u(os)<<32
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = ni
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	z2 = z1 & 248
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(z2)
	z3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oC = *(*int32)(unsafe.Add(a, uint32(z3)+8))
	z4 = *(*int32)(unsafe.Add(a, uint32(oC)+4))
	*(*int32)(unsafe.Add(a, uint32(oC)+4)) = z4 | 1024
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if z5 == 1 {
		goto fh
	}
	if zT != 0 {
		goto fi
	}
	oE = 291
fj:
	hH = 0
	m.StepsLeft = b - 1
	i = Fn2631(m, l0, I, P, oE, dq, 1, hH, hH)
	a = m.M
	b = m.StepsLeft
	if i == hH {
		Y = ai
		goto c
	}
	a1 = l0 + 16
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	z8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z7&-513 | z8&512
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+68)))
	if oF&7 == 1 {
		goto fk
	}
	oK = ca & 254
	if oK == 6 {
		goto fl
	}
	oM = oF
fm:
	Ah = int32(*(*uint16)(unsafe.Add(a, uint32(i)+33)))
	oN = 2
	oO = oM & 6
	if oO == 4 {
		goto fn
	}
	oP = 0
fo:
	if oO == 2 {
		goto fp
	}
	oQ = oP
fq:
	oR = Ah&-4 | oQ
	dz = oR | 1
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(dz)
	if ca == 7 {
		goto fr
	}
	Ak = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(Ak)
	if oK != 4 {
		goto fs
	}
	oT = dz & 65527
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(oT)
	Al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Al | 1048576
	if ca != 5 {
		bC = oT
		goto A
	}
	oU = dz & 65523
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(oU)
	Am = int32(*(*uint16)(unsafe.Add(a, uint32(i)+88)))
	An = Am & 65407
	*(*uint16)(unsafe.Add(a, uint32(i)+88)) = uint16(An)
	bC = oU
A:
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+33)))
	if Ao&16 != 0 {
		goto ft
	}
	hJ = 0
	oV = *(*int32)(unsafe.Add(a, uint32(dy+16)))
	if oV == hJ {
		hL = hJ
		goto a8
	}
	hK = oV
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(hK+8))))
	if Ap == 4 {
		goto fv
	}
	oW = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	if oW != 0 {
		hK = oW
		goto fu
	}
	hL = hJ
a8:
	dA = hL | bC&-17
fw:
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(dA)
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+33)))
	if Aq&32 != 0 {
		goto fx
	}
	hM = 0
	oX = *(*int32)(unsafe.Add(a, uint32(dy+16)))
	if oX == hM {
		hO = hM
		goto a9
	}
	hN = oX
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	As = int32(*(*uint8)(unsafe.Add(a, uint32(hN+8))))
	if As == 14 {
		goto fz
	}
	oY = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	if oY != 0 {
		hN = oY
		goto fy
	}
	hO = hM
a9:
	At = hO | dA&65503
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(At)
fA:
	Au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+4))
	if Av == 0 {
		goto fB
	}
fC:
	Ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Ax | 1048576
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 0
	e = k + 84
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	Ay = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Ay
	*(*int32)(unsafe.Add(a, uint32(a1))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = J
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 948
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(J)
	Az = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = Az
	AA = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = AA
	AB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = AB
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = k + 216
	o0 = *(*int32)(unsafe.Add(a, uint32(bE)+440))
	*(*int32)(unsafe.Add(a, uint32(bE)+440)) = o0 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = J
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = o0
	hP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+4)))
	if AC&4 != 0 {
		goto fD
	}
fE:
	dB = m.G0
	bF = dB + -64
	m.G0 = bF
	AN = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if AN == -1 {
		goto fF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(dC)))
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+4)))
	if AP&4 != 0 {
		goto fG
	}
fH:
	Ba = *(*int32)(unsafe.Add(a, uint32(e)+108))
	m.StepsLeft = b - 1
	pg = Fn3154(m, Ba+280, hU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = pg
	a3 = base.B2i32(pg != 0)
g:
	m.G0 = bF - -64
	if a3 == 0 {
		cc = J
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ni
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = ni
	m.StepsLeft = b - 1
	Bb = Fn2765(m, l0, k+16, dj, I, i)
	a = m.M
	b = m.StepsLeft
	if Bb == 0 {
		cc = J
		goto W
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+164)))
	if Bc != 1 {
		dD = cb
		goto X
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(ph)+4)))
	if Bd&4 == 0 {
		dD = cb
		goto X
	}
	Be = int32(*(*uint16)(unsafe.Add(a, uint32(ph)+68)))
	if Be&7 != 1 {
		dD = cb
		goto X
	}
	Bf = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+164)) = uint8(Bf)
	Bg = *(*int32)(unsafe.Add(a, uint32(a1)))
	dD = Bg
X:
	Bh = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+64))
	pi = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	Bj = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if pi == Bj {
		goto fI
	}
	pj = pi
fJ:
	Bm = *(*int32)(unsafe.Add(a, uint32(aD)+120))
	*(*int32)(unsafe.Add(a, uint32(Bm+pj<<2))) = Bi
	Bn = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	*(*int32)(unsafe.Add(a, uint32(aD)+124)) = Bn + 1
	dE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	Bo = *(*int32)(unsafe.Add(a, uint32(a1)))
	pk = *(*int32)(unsafe.Add(a, uint32(Bo)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+4))
	if pl&4096 != 0 {
		goto fK
	}
	pm = pl
fL:
	if pm&2048 != 0 {
		goto fM
	}
fN:
	cc = I
W:
	pn = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if pn != k+216 {
		goto fO
	}
fP:
	po = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if po != 0 {
		goto fQ
	}
fR:
	pp = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if pp != 0 {
		goto fS
	}
fT:
	By = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if By != 0 {
		goto fU
	}
fV:
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if BH != 0 {
		goto fW
	}
fX:
	BQ = *(*int32)(unsafe.Add(a, uint32(e)))
	BR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = BR
	if cc != 0 {
		a4 = cc
		goto ba
	}
	Y = 0
	goto c
e5:
	m.StepsLeft = b - 1
	zV = Fn2612(m, dw, 28)
	a = m.M
	b = m.StepsLeft
	hG = zV
	goto e6
ff:
	ca = 7
	goto fg
ba:
	BS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vd = *(*int64)(unsafe.Add(a, uint32(oA+BS<<5)))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	BT = *(*int32)(unsafe.Add(a, uint32(dL)+32))
	if uint32(BT) <= 23 {
		goto fY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM == 0 {
		goto bb
	}
	hW = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	hX = (0-hW)&7 + hW
	hY = hX + 24
	BV = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if base.B2i32(uint32(BV) < uint32(hY))|base.B2i32(uint32(hY) < uint32(hW)) != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = hY
	if hX != 0 {
		aE = hX
		goto bc
	}
bb:
	m.StepsLeft = b - 1
	BW = Fn2611(m, dL, 24)
	a = m.M
	b = m.StepsLeft
	hZ = BW
fZ:
	if hZ != 0 {
		aE = hZ
		goto bc
	}
	BX = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	BY = 1
	*(*uint8)(unsafe.Add(a, uint32(BX)+73)) = uint8(BY)
	Y = 0
	goto c
fh:
	oD = 0
	m.StepsLeft = b - 1
	z6 = Fn2651(m, l0, I, oD)
	a = m.M
	b = m.StepsLeft
	if z6 == oD {
		Y = ai
		goto c
	}
	a4 = I
	goto ba
fi:
	oE = 51
	goto fj
fk:
	z9 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+33)))
	Aa = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+33)))
	oG = z9&-2 | Aa&1
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(oG)
	Ab = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+33)))
	oH = oG&-3 | Ab&2
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(oH)
	Ac = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+33)))
	oI = oH&-5 | Ac&4
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(oI)
	Ad = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+33)))
	oJ = oI&-9 | Ad&8
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(oJ)
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+32)))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(Ae)
	bC = oJ
	goto A
fl:
	oL = dy + 16
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(oL)))
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+8)))
	if Af != 14 {
		oL = hI + 4
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(hI)+12)) = i
	Ag = int32(*(*uint16)(unsafe.Add(a, uint32(i)+68)))
	oM = Ag
	goto fm
fn:
	oP = oN
	goto fo
fp:
	oQ = oN
	goto fq
fr:
	Ai = 3
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(Ai)
	oS = oR | 5
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(oS)
	Aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Aj | 524288
	bC = oS
	goto A
fs:
	bC = dz
	goto A
ft:
	dA = bC | 16
	goto fw
fv:
	hL = 16
	goto a8
fx:
	Ar = dA | 32
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(Ar)
	goto fA
fz:
	hO = 32
	goto a9
fB:
	Aw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oZ = *(*int32)(unsafe.Add(a, uint32(l0+Aw<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = oZ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = oZ
	goto fC
f1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(hP)+68)))
	if AD&6656 != 512 {
		goto bd
	}
	AE = *(*int32)(unsafe.Add(a, uint32(hP)+60))
	if AE == 0 {
		goto bd
	}
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if AF != 0 {
		goto f2
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = hQ + 20
	AG = *(*int32)(unsafe.Add(a, uint32(hQ)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = AG
	*(*int32)(unsafe.Add(a, uint32(hQ)+20)) = k + 108
	AH = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = hR
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = AH
	AI = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = hR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = AI
	o1 = *(*int32)(unsafe.Add(a, uint32(bE)+444))
	o2 = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+444)) = o1 + o2
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(o2)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hR
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = o1
bd:
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if AJ != 0 {
		goto f1
	}
	hS = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = hS + 20
	AK = *(*int32)(unsafe.Add(a, uint32(hS)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = AK
	*(*int32)(unsafe.Add(a, uint32(hS)+20)) = k + 144
	AL = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = hT
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = AL
	AM = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = hT
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = AM
	o3 = *(*int32)(unsafe.Add(a, uint32(bE)+444))
	o4 = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+444)) = o3 + o4
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(o4)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = hT
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = o3
	goto fE
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	AO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, AO, 133, bF)
	a = m.M
	b = m.StepsLeft
	a3 = 0
	goto g
fG:
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(dC)+68)))
	if AQ&6656 != 512 {
		goto be
	}
	AR = *(*int32)(unsafe.Add(a, uint32(dC)+60))
	if AR == 0 {
		goto be
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if AS == 0 {
		goto B
	}
	AT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if AT == -1 {
		goto f3
	}
	AV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	o5 = Fn2640(m, AV, hU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = o5
	if o5 == 0 {
		goto f4
	}
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if AW == 0 {
		goto B
	}
	o6 = 0
	o7 = dB + -28
	o8 = k + 108
	o9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	AX = *(*int32)(unsafe.Add(a, uint32(o9)+60))
	AY = int32(*(*uint16)(unsafe.Add(a, uint32(o9)+68)))
	if AY&6144 != 0 {
		goto f5
	}
	pa = AX
f6:
	m.StepsLeft = b - 1
	Fn2725(m, o7, o8, pa)
	a = m.M
	b = m.StepsLeft
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if AZ == 0 {
		goto B
	}
	pb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A0 = *(*int32)(unsafe.Add(a, uint32(pb)+60))
	A1 = int32(*(*uint16)(unsafe.Add(a, uint32(pb)+68)))
	if A1&6144 != 0 {
		goto f7
	}
	pc = A0
f8:
	pd = 0
	m.StepsLeft = b - 1
	A2 = Fn2726(m, o8, e, o7, pc, 5, -1, pd)
	a = m.M
	b = m.StepsLeft
	if A2 == pd {
		a3 = o6
		goto g
	}
be:
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if A3 == 0 {
		goto B
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if A4 == -1 {
		goto f9
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	A7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	m.StepsLeft = b - 1
	pe = Fn2640(m, A6, A8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = pe
	hV = 0
	if pe == hV {
		a3 = hV
		goto g
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	m.StepsLeft = b - 1
	pf = Fn3154(m, A9+280, hU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = pf
	if pf == 0 {
		a3 = hV
		goto g
	}
	goto fH
f3:
	AU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, AU, 133, dB+-48)
	a = m.M
	b = m.StepsLeft
	a3 = 0
	goto g
f4:
	a3 = 0
	goto g
f5:
	pa = o6
	goto f6
f7:
	pc = 0
	goto f8
f9:
	A5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, A5, 133, dB+-32)
	a = m.M
	b = m.StepsLeft
	a3 = 0
	goto g
fI:
	m.StepsLeft = b - 1
	Bk = Fn11120(m, aD+116, 8)
	a = m.M
	b = m.StepsLeft
	if Bk == 0 {
		cc = J
		goto W
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	pj = Bl
	goto fJ
fK:
	Bp = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = Bp | 4096
	Bq = *(*int32)(unsafe.Add(a, uint32(pk)+4))
	pm = Bq
	goto fL
fM:
	Br = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = Br | 2048
	goto fN
fO:
	m.StepsLeft = b - 1
	Fn1062(m, pn)
	a = m.M
	b = m.StepsLeft
	goto fP
fQ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Bs = *(*int32)(unsafe.Add(a, uint32(dF)+420))
	Bt = *(*int32)(unsafe.Add(a, uint32(dF)+424))
	*(*int32)(unsafe.Add(a, uint32(Bs+Bt<<2))) = po
	Bu = *(*int32)(unsafe.Add(a, uint32(dF)+424))
	*(*int32)(unsafe.Add(a, uint32(dF)+424)) = Bu + 1
	goto fR
fS:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+100))
	Bv = *(*int32)(unsafe.Add(a, uint32(dG)+420))
	Bw = *(*int32)(unsafe.Add(a, uint32(dG)+424))
	*(*int32)(unsafe.Add(a, uint32(Bv+Bw<<2))) = pp
	Bx = *(*int32)(unsafe.Add(a, uint32(dG)+424))
	*(*int32)(unsafe.Add(a, uint32(dG)+424)) = Bx + 1
	goto fT
fU:
	pq = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if pq != 0 {
		goto ga
	}
gb:
	pr = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if pr != 0 {
		goto gc
	}
gd:
	BF = *(*int32)(unsafe.Add(a, uint32(e)+60))
	BG = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BG
	goto fV
ga:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+76))
	Bz = *(*int32)(unsafe.Add(a, uint32(dH)+700))
	BA = *(*int32)(unsafe.Add(a, uint32(dH)+704))
	*(*int32)(unsafe.Add(a, uint32(Bz+BA<<2))) = pq
	BB = *(*int32)(unsafe.Add(a, uint32(dH)+704))
	*(*int32)(unsafe.Add(a, uint32(dH)+704)) = BB + 1
	goto gb
gc:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+68))
	BC = *(*int32)(unsafe.Add(a, uint32(dI)+140))
	BD = *(*int32)(unsafe.Add(a, uint32(dI)+144))
	*(*int32)(unsafe.Add(a, uint32(BC+BD<<2))) = pr
	BE = *(*int32)(unsafe.Add(a, uint32(dI)+144))
	*(*int32)(unsafe.Add(a, uint32(dI)+144)) = BE + 1
	goto gd
fW:
	ps = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ps != 0 {
		goto ge
	}
gf:
	pt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if pt != 0 {
		goto gg
	}
gh:
	BO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	BP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BP
	goto fX
ge:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	BI = *(*int32)(unsafe.Add(a, uint32(dJ)+700))
	BJ = *(*int32)(unsafe.Add(a, uint32(dJ)+704))
	*(*int32)(unsafe.Add(a, uint32(BI+BJ<<2))) = ps
	BK = *(*int32)(unsafe.Add(a, uint32(dJ)+704))
	*(*int32)(unsafe.Add(a, uint32(dJ)+704)) = BK + 1
	goto gf
gg:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	BL = *(*int32)(unsafe.Add(a, uint32(dK)+140))
	BM = *(*int32)(unsafe.Add(a, uint32(dK)+144))
	*(*int32)(unsafe.Add(a, uint32(BL+BM<<2))) = pt
	BN = *(*int32)(unsafe.Add(a, uint32(dK)+144))
	*(*int32)(unsafe.Add(a, uint32(dK)+144)) = BN + 1
	goto gh
bc:
	BZ = 1031
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(BZ)
	B0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+20)) = uint8(B0)
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = 2305843262616764416
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = Vd
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	B2 = B1 & 248
	*(*uint8)(unsafe.Add(a, uint32(aE)+2)) = uint8(B2)
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if pu != 1099 {
		goto gi
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if B5 != 0 {
		goto Y
	}
bf:
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	B7 = B6 | 2
	*(*uint8)(unsafe.Add(a, uint32(a4)+2)) = uint8(B7)
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	B8 = *(*int32)(unsafe.Add(a, uint32(dN)+32))
	if uint32(B8) <= 35 {
		goto gj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if dO == 0 {
		goto bg
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	h1 = (0-h0)&7 + h0
	h2 = h1 + 36
	Ca = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if base.B2i32(uint32(Ca) < uint32(h2))|base.B2i32(uint32(h2) < uint32(h0)) != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = h2
	if h1 != 0 {
		Q = h1
		goto bh
	}
bg:
	m.StepsLeft = b - 1
	Cb = Fn2611(m, dN, 36)
	a = m.M
	b = m.StepsLeft
	h3 = Cb
gk:
	if h3 != 0 {
		Q = h3
		goto bh
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Cd = 1
	*(*uint8)(unsafe.Add(a, uint32(Cc)+73)) = uint8(Cd)
	Y = 0
	goto c
fY:
	m.StepsLeft = b - 1
	BU = Fn2612(m, dL, 24)
	a = m.M
	b = m.StepsLeft
	hZ = BU
	goto fZ
gi:
	if pu != 1047 {
		goto Y
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(pv)+69)))
	if B3&24 != 0 {
		goto bf
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(pv)+60))
	if B4 == 0 {
		goto bf
	}
	goto Y
bh:
	Ve = int64(*(*uint32)(unsafe.Add(a, uint32(aE)+4)))
	Vf = int64(*(*uint32)(unsafe.Add(a, uint32(a4)+8)))
	Ce = 1100
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(Ce)
	*(*int64)(unsafe.Add(a, uint32(Q)+28)) = 0
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+24)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bG
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	Cg = Cf & 248
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(Cg)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = Ve | Vf<<32
	pw = k + 40
	Ch = 2
	Ci = m.G0
	cd = Ci - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	Cj = Fn2617(m, l0, pw)
	a = m.M
	b = m.StepsLeft
	if Cj == bG {
		bh = bG
		goto Z
	}
	m.StepsLeft = b - 1
	Fn2678(m, cd+8, l0, pw)
	a = m.M
	b = m.StepsLeft
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+12)))
	if Ck == 0 {
		bh = bG
		goto Z
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Cm = *(*int32)(unsafe.Add(a, uint32(dP)+32))
	if uint32(Cm) <= 27 {
		goto gl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if dQ == 0 {
		goto bi
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	h5 = (0-h4)&7 + h4
	h6 = h5 + 28
	Co = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	if base.B2i32(uint32(Co) < uint32(h6))|base.B2i32(uint32(h6) < uint32(h4)) != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = h6
	if h5 != 0 {
		aj = h5
		goto bj
	}
bi:
	m.StepsLeft = b - 1
	Cp = Fn2611(m, dP, 28)
	a = m.M
	b = m.StepsLeft
	h7 = Cp
gm:
	if h7 != 0 {
		aj = h7
		goto bj
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Cr = 1
	*(*uint8)(unsafe.Add(a, uint32(Cq)+73)) = uint8(Cr)
	bh = 0
Z:
	m.G0 = cd + 16
	if bh == 0 {
		Y = bG
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+216)))
	Cv = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = Cv
	Cw = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = bh
	*(*int32)(unsafe.Add(a, uint32(ce)+20)) = bh + 12
	px = 1
	Cx = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	*(*int32)(unsafe.Add(a, uint32(ce)+24)) = Cx + px
	Y = px
	goto c
gj:
	m.StepsLeft = b - 1
	B9 = Fn2612(m, dN, 36)
	a = m.M
	b = m.StepsLeft
	h3 = B9
	goto gk
bj:
	Cs = 1077
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(Cs)
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	Cu = Ct & 248
	*(*uint8)(unsafe.Add(a, uint32(aj)+2)) = uint8(Cu)
	Vg = *(*int64)(unsafe.Add(a, uint32(Q)+4))
	*(*uint8)(unsafe.Add(a, uint32(aj)+24)) = uint8(Ch)
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = Cl
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = Vg
	bh = aj
	goto Z
gl:
	m.StepsLeft = b - 1
	Cn = Fn2612(m, dP, 28)
	a = m.M
	b = m.StepsLeft
	h7 = Cn
	goto gm
e7:
	dR = *(*int32)(unsafe.Add(a, uint32(k)+56))
	Cy = *(*int32)(unsafe.Add(a, uint32(dR)+700))
	Cz = *(*int32)(unsafe.Add(a, uint32(dR)+704))
	*(*int32)(unsafe.Add(a, uint32(Cy+Cz<<2))) = py
	CA = *(*int32)(unsafe.Add(a, uint32(dR)+704))
	*(*int32)(unsafe.Add(a, uint32(dR)+704)) = CA + 1
	goto e8
e9:
	dS = *(*int32)(unsafe.Add(a, uint32(k)+48))
	CB = *(*int32)(unsafe.Add(a, uint32(dS)+140))
	CC = *(*int32)(unsafe.Add(a, uint32(dS)+144))
	*(*int32)(unsafe.Add(a, uint32(CB+CC<<2))) = pz
	CD = *(*int32)(unsafe.Add(a, uint32(dS)+144))
	*(*int32)(unsafe.Add(a, uint32(dS)+144)) = CD + 1
	goto fa
eT:
	h8 = *(*int32)(unsafe.Add(a, uint32(p)+64))
	pC = *(*int32)(unsafe.Add(a, uint32(p)+36))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+100))
	if uint32(pD) <= uint32(h8) {
		goto e2
	}
	CI = *(*int32)(unsafe.Add(a, uint32(pC)+96))
	h9 = CI + h8*36
	Vh = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(h9)+20)) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(h9)+12)) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(h9)+4)) = Vj
	goto eU
aY:
	C1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C2 = 1
	*(*uint8)(unsafe.Add(a, uint32(C1)+73)) = uint8(C2)
	bi = 0
	goto m
eW:
	pJ = pI << 4
	if pJ != 0 {
		goto gn
	}
gp:
	pK = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	if pK != 0 {
		goto gq
	}
	pL = 0
gr:
	ie = pL
	nj = base.I64_extend_i32_u(pK) | base.I64_extend_i32_u(bH)<<32
	goto a1
z:
	ie = pH
	nj = 34359738368
	goto a1
eV:
	m.StepsLeft = b - 1
	CO = Fn2612(m, dU, dT)
	a = m.M
	b = m.StepsLeft
	bH = CO
	goto a0
gn:
	CR = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	base.MemoryCopy(m, bH, CR, pJ)
	goto gp
gq:
	pL = 2
	goto gr
eX:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = pM | 2228224
	bi = cf
	goto m
e1:
	cX = 0
	cY = ds
	da = nh
	goto p
eL:
	Db = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(dr+(Db+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+607)) = uint8(pZ)
	p3 = pZ
	ij = pY
	goto eM
eN:
	p6 = c + 264
	Dg = m.G0
	d = Dg - 176
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	Dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+4))
	m.StepsLeft = b - 1
	Dj = m.T0[Di].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(Dj)+20)))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	p8 = int32(uint32(p7)>>1) & 3
	if p8 == 2 {
		goto bk
	}
	Dl = p7 | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(Dl)
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if ik == 0 {
		goto bk
	}
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+916)))
	Dn = Dm | 6
	*(*uint8)(unsafe.Add(a, uint32(ik)+916)) = uint8(Dn)
bk:
	bj = l0 + 628
	Do = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vk = *(*int64)(unsafe.Add(a, uint32(bj+Do<<5)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Dp = *(*int32)(unsafe.Add(a, uint32(d0)+32))
	if uint32(Dp) <= 27 {
		goto gs
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if d1 == 0 {
		goto bl
	}
	il = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	im = (0-il)&7 + il
	in = im + 28
	Dr = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if base.B2i32(uint32(Dr) < uint32(in))|base.B2i32(uint32(in) < uint32(il)) != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = in
	if im != 0 {
		F = im
		goto bm
	}
bl:
	m.StepsLeft = b - 1
	Ds = Fn2611(m, d0, 28)
	a = m.M
	b = m.StepsLeft
	io = Ds
gt:
	if io != 0 {
		F = io
		goto bm
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Du = 1
	*(*uint8)(unsafe.Add(a, uint32(Dt)+73)) = uint8(Du)
	cm = 0
bn:
	rl = p8 << 1
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	F2 = rl | F1&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(F2)
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if iU != 0 {
		goto gu
	}
gv:
	m.G0 = d + 176
	if cm == 0 {
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	F7 = *(*int32)(unsafe.Add(a, uint32(el)+32))
	if uint32(F7) <= 19 {
		goto gw
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if em == 0 {
		goto bo
	}
	iV = *(*int32)(unsafe.Add(a, uint32(em)+4))
	iW = (0-iV)&7 + iV
	iX = iW + 20
	F9 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if base.B2i32(uint32(F9) < uint32(iX))|base.B2i32(uint32(iX) < uint32(iV)) != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = iX
	if iW != 0 {
		a8 = iW
		goto bp
	}
bo:
	m.StepsLeft = b - 1
	Ga = Fn2611(m, el, 20)
	a = m.M
	b = m.StepsLeft
	iY = Ga
gx:
	if iY != 0 {
		a8 = iY
		goto bp
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	Gc = 1
	*(*uint8)(unsafe.Add(a, uint32(Gb)+73)) = uint8(Gc)
	cn = 0
gy:
	if cn == 0 {
		goto b
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Gg
	Gh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(Gh))) = cn
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cn + 12
	Gi = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = Gi + 1
	goto y
gz:
	F5 = m.G0
	ek = F5 - 16
	m.G0 = ek
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = qr
	*(*int32)(unsafe.Add(a, uint32(ek))) = bl
	m.StepsLeft = b - 1
	F6 = Fn10873(m, 8584077, ek)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = F6
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Dv = 1047
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(Dv)
	Dw = 5
	*(*uint8)(unsafe.Add(a, uint32(F)+24)) = uint8(Dw)
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ip
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = Vk
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	Dy = Dx & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(Dy)
	if Dk != 0 {
		goto gA
	}
	p9 = 34
gB:
	Dz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	DA = *(*int32)(unsafe.Add(a, uint32(bj+Dz<<5)))
	iq = 0
	m.StepsLeft = b - 1
	j = Fn2631(m, l0, F, ip, p9, DA, 1, iq, iq)
	a = m.M
	b = m.StepsLeft
	if j == iq {
		cm = ip
		goto bn
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	DB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	DC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = DB&-513 | DC&512
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(j)+68)))
	if qa&7 == 1 {
		goto gC
	}
	DJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+33)))
	qf = 2
	qg = qa & 6
	if qg == 4 {
		goto gD
	}
	qh = 0
gE:
	if qg == 2 {
		goto gF
	}
	qi = qh
gG:
	is = DJ&-4 | qi | 1
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(is)
	DK = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(DK)
	DL = is & 65527
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(DL)
	DM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = DM | 1048576
	qj = is & 65523
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qj)
	DN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+88)))
	DO = DN & 65407
	*(*uint16)(unsafe.Add(a, uint32(j)+88)) = uint16(DO)
	it = qj
gH:
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+33)))
	if DP&16 != 0 {
		goto gI
	}
	iu = 0
	qk = *(*int32)(unsafe.Add(a, uint32(ir+16)))
	if qk == iu {
		iw = iu
		goto bq
	}
	iv = qk
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(iv+8))))
	if DQ == 4 {
		goto gK
	}
	ql = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if ql != 0 {
		iv = ql
		goto gJ
	}
	iw = iu
bq:
	d2 = iw | it&-17
gL:
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(d2)
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+33)))
	if DR&32 != 0 {
		goto gM
	}
	ix = 0
	qm = *(*int32)(unsafe.Add(a, uint32(ir+16)))
	if qm == ix {
		iz = ix
		goto br
	}
	iy = qm
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(iy+8))))
	if DT == 14 {
		goto gO
	}
	qn = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if qn != 0 {
		iy = qn
		goto gN
	}
	iz = ix
br:
	DU = iz | d2&65503
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(DU)
gP:
	bI = l0 + 88
	DV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ak = *(*int32)(unsafe.Add(a, uint32(bj+DV<<5)))
	bk = *(*int32)(unsafe.Add(a, uint32(bI)+532))
	Z = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if uint32(bk) < uint32(Z) {
		goto gQ
	}
	m.StepsLeft = b - 1
	Fn10874(m, bk, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	m.StepsLeft = b - 1
	Dq = Fn2612(m, d0, 28)
	a = m.M
	b = m.StepsLeft
	io = Dq
	goto gt
gA:
	p9 = 50
	goto gB
gC:
	DD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+33)))
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+33)))
	qb = DD&-2 | DE&1
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qb)
	DF = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+33)))
	qc = qb&-3 | DF&2
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qc)
	DG = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+33)))
	qd = qc&-5 | DG&4
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qd)
	DH = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+33)))
	qe = qd&-9 | DH&8
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(qe)
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+32)))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(DI)
	it = qe
	goto gH
gD:
	qh = qf
	goto gE
gF:
	qi = qf
	goto gG
gI:
	d2 = it | 16
	goto gL
gK:
	iw = 16
	goto bq
gM:
	DS = d2 | 32
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(DS)
	goto gP
gO:
	iz = 32
	goto br
bs:
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(qr) <= uint32(bl) {
		goto gz
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	iF = l0 + 948
	al = l0 + 16
	D2 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	qs = *(*int32)(unsafe.Add(a, uint32(D2+bl<<2)))
	m.StepsLeft = b - 1
	iG = Fn3281(m, l0+24, bl, ak, qs, ak-qs, l0+1040)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto gR
	}
	qw = 1073741823
	if uint32(iG-qw) < 3221225472 {
		iH = qw
		goto bt
	}
	qx = 1073741823
	D3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+52))
	qy = D4 + iG
	if uint32(qx) <= uint32(qy) {
		goto gS
	}
	qz = qy
gT:
	iH = qz
bt:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = iH
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = D1 + bl
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	D5 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D5
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aa
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iF
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aa)
	D6 = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = D6
	D7 = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = D7
	D8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = D8
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = d + 132
	qA = *(*int32)(unsafe.Add(a, uint32(bK)+440))
	*(*int32)(unsafe.Add(a, uint32(bK)+440)) = qA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aa
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = qA
	iI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+4)))
	if D9&4 != 0 {
		goto gU
	}
gV:
	d8 = m.G0
	bL = d8 + -64
	m.G0 = bL
	Ek = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if Ek == -1 {
		goto gW
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(d9)))
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+4)))
	if Em&4 != 0 {
		goto gX
	}
gY:
	EH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	qQ = Fn3154(m, EH+280, iN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = qQ
	a6 = base.B2i32(qQ != 0)
h:
	m.G0 = bL - -64
	if a6 == 0 {
		bm = aa
		goto n
	}
	iP = *(*int32)(unsafe.Add(a, uint32(al)))
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+92)))
	if EI == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(iP)+96)) = iP + 60
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vl = int64(*(*uint32)(unsafe.Add(a, uint32(bj+EJ<<5))))
	qR = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if qR != 0 {
		goto gZ
	}
	qU = d + 175
	qV = 0
	m.StepsLeft = b - 1
	EL = Fn3324(m, iF, qU, qV)
	a = m.M
	b = m.StepsLeft
	if EL == qV {
		goto bu
	}
	qW = qU
g0:
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(qW))))
	if EM == 13 {
		goto bu
	}
	EN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	qX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = EN + qX
	EO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (EO - qX) & 3
bu:
	EP = *(*int32)(unsafe.Add(a, uint32(p6)+8))
	qY = 1
	*(*int32)(unsafe.Add(a, uint32(p6)+8)) = EP + qY
	a7 = 0
	m.StepsLeft = b - 1
	cj = Fn2720(m, l0, a7, qY, 5, a7)
	a = m.M
	b = m.StepsLeft
	if cj == a7 {
		bm = a7
		goto n
	}
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if EQ&1 != 0 {
		goto g1
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if qZ != 0 {
		goto g2
	}
	q2 = d + 175
	m.StepsLeft = b - 1
	ES = Fn3324(m, iF, q2, 1)
	a = m.M
	b = m.StepsLeft
	if ES == 0 {
		goto bv
	}
	q3 = q2
g3:
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(q3))))
	if ET == 14 {
		goto bv
	}
	EU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	q4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = EU + q4
	EV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (EV - q4) & 3
bv:
	EW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xC = *(*int64)(unsafe.Add(a, uint32(bj+EW<<5)))
	Vm = int64(uint64(xC) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(Vm)
	EX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+4))
	if EY == 0 {
		goto g4
	}
g5:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E0 = *(*int32)(unsafe.Add(a, uint32(ea)+32))
	if uint32(E0) <= 31 {
		goto g6
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if eb == 0 {
		goto bw
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	iR = (0-iQ)&7 + iQ
	iS = iR + 32
	E2 = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if base.B2i32(uint32(E2) < uint32(iS))|base.B2i32(uint32(iS) < uint32(iQ)) != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = iS
	if iR != 0 {
		am = iR
		goto bx
	}
bw:
	m.StepsLeft = b - 1
	E3 = Fn2611(m, ea, 32)
	a = m.M
	b = m.StepsLeft
	iT = E3
g7:
	if iT != 0 {
		am = iT
		goto bx
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	E5 = 1
	*(*uint8)(unsafe.Add(a, uint32(E4)+73)) = uint8(E5)
	bm = a7
n:
	re = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if re != d+132 {
		goto g8
	}
g9:
	rf = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if rf != 0 {
		goto ha
	}
hb:
	rg = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if rg != 0 {
		goto hc
	}
hd:
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if FH != 0 {
		goto he
	}
hf:
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if FQ != 0 {
		goto hg
	}
hh:
	FZ = *(*int32)(unsafe.Add(a, uint32(d)))
	F0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F0
	cm = bm
	goto bn
hi:
	m.StepsLeft = b - 1
	Fn10874(m, d6, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	m.StepsLeft = b - 1
	Fn10874(m, d3, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	m.StepsLeft = b - 1
	Fn10874(m, ci, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	m.StepsLeft = b - 1
	Fn10874(m, ch, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	cg = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	DW = *(*int32)(unsafe.Add(a, uint32(cg+bk<<2)))
	if uint32(DW) <= uint32(ak) {
		goto hm
	}
	d4 = 0
hn:
	qo = Z - 2
	if uint32(qo) <= uint32(d4) {
		goto ho
	}
	d5 = d4
	iA = qo
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qp = 1
	qq = int32(uint32(iA-d5)>>(uint(qp)%32)) + d5
	d6 = qq + qp
	if uint32(Z) <= uint32(d6) {
		goto hi
	}
	iB = *(*int32)(unsafe.Add(a, uint32(cg+d6<<2)))
	D0 = base.B2i32(uint32(ak) < uint32(iB))
	if uint32(ak) < uint32(iB) {
		goto hq
	}
	iC = iA
hr:
	if uint32(ak) < uint32(iB) {
		goto hs
	}
	d7 = d6
ht:
	if uint32(d7) < uint32(iC) {
		d5 = d7
		iA = iC
		goto hp
	}
	iD = d7
hu:
	*(*int32)(unsafe.Add(a, uint32(bI)+532)) = iD
	iE = iD
by:
	bl = iE
	goto bs
hm:
	ch = bk + 1
	if uint32(Z) <= uint32(ch) {
		goto hl
	}
	DX = *(*int32)(unsafe.Add(a, uint32(cg+ch<<2)))
	if uint32(ak) < uint32(DX) {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+532)) = ch
	ci = bk + 2
	if uint32(Z) <= uint32(ci) {
		goto hk
	}
	DY = *(*int32)(unsafe.Add(a, uint32(cg+ci<<2)))
	if uint32(ak) < uint32(DY) {
		iE = ch
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+532)) = ci
	d3 = bk + 3
	if uint32(Z) <= uint32(d3) {
		goto hj
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(cg+d3<<2)))
	if uint32(ak) < uint32(DZ) {
		iE = ci
		goto by
	}
	d4 = d3
	goto hn
hv:
	bl = bk
	goto bs
ho:
	iD = d4
	goto hu
hq:
	iC = qq
	goto hr
hs:
	d7 = d5
	goto ht
gR:
	qt = 1073741823
	qu = iG + 1
	if uint32(qt) <= uint32(qu) {
		goto hw
	}
	qv = qu
hx:
	iH = qv
	goto bt
hw:
	qv = qt
	goto hx
gS:
	qz = qx
	goto gT
hy:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
hz:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	Ea = int32(*(*uint16)(unsafe.Add(a, uint32(iI)+68)))
	if Ea&6656 != 512 {
		goto bz
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(iI)+60))
	if Eb == 0 {
		goto bz
	}
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if Ec != 0 {
		goto hz
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = iJ + 20
	Ed = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Ed
	*(*int32)(unsafe.Add(a, uint32(iJ)+20)) = d + 24
	Ee = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = iK
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iK
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Ef
	qB = *(*int32)(unsafe.Add(a, uint32(bK)+444))
	qC = 1
	*(*int32)(unsafe.Add(a, uint32(bK)+444)) = qB + qC
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(qC)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iK
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = qB
bz:
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if Eg != 0 {
		goto hy
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = iL + 20
	Eh = *(*int32)(unsafe.Add(a, uint32(iL)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = Eh
	*(*int32)(unsafe.Add(a, uint32(iL)+20)) = d + 60
	Ei = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = iM
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = iM
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Ej
	qD = *(*int32)(unsafe.Add(a, uint32(bK)+444))
	qE = 1
	*(*int32)(unsafe.Add(a, uint32(bK)+444)) = qD + qE
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(qE)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = iM
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = qD
	goto gV
C:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	El = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, El, 133, bL)
	a = m.M
	b = m.StepsLeft
	a6 = 0
	goto h
gX:
	En = int32(*(*uint16)(unsafe.Add(a, uint32(d9)+68)))
	if En&6656 != 512 {
		goto bA
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(d9)+60))
	if Eo == 0 {
		goto bA
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if Ep == 0 {
		goto C
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if Eq == -1 {
		goto hA
	}
	Es = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	qF = Fn2640(m, Es, iN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = qF
	if qF == 0 {
		goto hB
	}
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if Et == 0 {
		goto C
	}
	qG = 0
	qH = d8 + -28
	qI = d + 24
	qJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Eu = *(*int32)(unsafe.Add(a, uint32(qJ)+60))
	Ev = int32(*(*uint16)(unsafe.Add(a, uint32(qJ)+68)))
	if Ev&6144 != 0 {
		goto hC
	}
	qK = Eu
hD:
	m.StepsLeft = b - 1
	Fn2725(m, qH, qI, qK)
	a = m.M
	b = m.StepsLeft
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if Ew == 0 {
		goto C
	}
	qL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ex = *(*int32)(unsafe.Add(a, uint32(qL)+60))
	Ey = int32(*(*uint16)(unsafe.Add(a, uint32(qL)+68)))
	if Ey&6144 != 0 {
		goto hE
	}
	qM = Ex
hF:
	qN = 0
	m.StepsLeft = b - 1
	Ez = Fn2726(m, qI, d, qH, qM, 5, -1, qN)
	a = m.M
	b = m.StepsLeft
	if Ez == qN {
		a6 = qG
		goto h
	}
bA:
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if EA == 0 {
		goto C
	}
	EB = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if EB == -1 {
		goto hG
	}
	ED = *(*int32)(unsafe.Add(a, uint32(d)+68))
	EE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	m.StepsLeft = b - 1
	qO = Fn2640(m, ED, EF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = qO
	iO = 0
	if qO == iO {
		a6 = iO
		goto h
	}
	EG = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	qP = Fn3154(m, EG+280, iN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = qP
	if qP == 0 {
		a6 = iO
		goto h
	}
	goto gY
hA:
	Er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Er, 133, d8+-48)
	a = m.M
	b = m.StepsLeft
	a6 = 0
	goto h
hB:
	a6 = 0
	goto h
hC:
	qK = qG
	goto hD
hE:
	qM = 0
	goto hF
hG:
	EC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bL)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, EC, 133, d8+-32)
	a = m.M
	b = m.StepsLeft
	a6 = 0
	goto h
gZ:
	qS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qR - qS
	EK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qT = (EK + qS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = qT
	qW = l0 + qT<<5 + 624
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 304, 0, 1)
	a = m.M
	b = m.StepsLeft
	bm = a7
	goto n
g2:
	q0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qZ - q0
	ER = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q1 = (ER + q0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = q1
	q3 = l0 + q1<<5 + 624
	goto g3
g4:
	EZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q5 = *(*int32)(unsafe.Add(a, uint32(l0+EZ<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q5
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q5
	goto g5
bx:
	E6 = 1096
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(E6)
	xD = 0
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = xD
	*(*int64)(unsafe.Add(a, uint32(am)+12)) = xD
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = am + 16
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	E8 = E7 & 248
	*(*uint8)(unsafe.Add(a, uint32(am)+2)) = uint8(E8)
	*(*int64)(unsafe.Add(a, uint32(am)+4)) = xC&-4294967296 | Vl
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = am
	E9 = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+72)) = uint16(E9)
	Fa = *(*int32)(unsafe.Add(a, uint32(al)))
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(Fa)+164)))
	if Fb == 1 {
		goto hH
	}
hI:
	Ff = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q6 = 5
	Vn = *(*int64)(unsafe.Add(a, uint32(bj+Ff<<(uint(q6)%32))))
	*(*uint32)(unsafe.Add(a, uint32(cj)+8)) = uint32(Vn)
	Fg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vo = int64(*(*uint32)(unsafe.Add(a, uint32(bj+Fg<<(uint(q6)%32))+4)))
	*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(Vo)
	ck = *(*int32)(unsafe.Add(a, uint32(F)+20))
	Fh = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = Fh
	Fi = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	*(*int32)(unsafe.Add(a, uint32(Fi))) = cj
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = cj + 12
	Fj = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	*(*int32)(unsafe.Add(a, uint32(ck)+24)) = Fj + 1
	q7 = 0
	m.StepsLeft = b - 1
	Fk = Fn2722(m, l0, q7)
	a = m.M
	b = m.StepsLeft
	if Fk == q7 {
		bm = a7
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+164)))
	if Fl != 1 {
		ec = cl
		goto aa
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(q8)+4)))
	if Fm&4 == 0 {
		ec = cl
		goto aa
	}
	Fn = int32(*(*uint16)(unsafe.Add(a, uint32(q8)+68)))
	if Fn&7 != 1 {
		ec = cl
		goto aa
	}
	Fo = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+164)) = uint8(Fo)
	Fp = *(*int32)(unsafe.Add(a, uint32(al)))
	ec = Fp
aa:
	Fq = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)+64))
	q9 = *(*int32)(unsafe.Add(a, uint32(aF)+124))
	Fs = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if q9 == Fs {
		goto hJ
	}
	ra = q9
hK:
	Fv = *(*int32)(unsafe.Add(a, uint32(aF)+120))
	*(*int32)(unsafe.Add(a, uint32(Fv+ra<<2))) = Fr
	Fw = *(*int32)(unsafe.Add(a, uint32(aF)+124))
	*(*int32)(unsafe.Add(a, uint32(aF)+124)) = Fw + 1
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	Fx = *(*int32)(unsafe.Add(a, uint32(al)))
	rb = *(*int32)(unsafe.Add(a, uint32(Fx)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	if rc&4096 != 0 {
		goto hL
	}
	rd = rc
hM:
	if rd&2048 != 0 {
		goto hN
	}
hO:
	bm = F
	goto n
g6:
	m.StepsLeft = b - 1
	E1 = Fn2612(m, ea, 32)
	a = m.M
	b = m.StepsLeft
	iT = E1
	goto g7
hH:
	Fc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Fc | 262144
	Fd = int32(*(*uint16)(unsafe.Add(a, uint32(j)+68)))
	Fe = Fd | 8
	*(*uint16)(unsafe.Add(a, uint32(j)+68)) = uint16(Fe)
	goto hI
hJ:
	m.StepsLeft = b - 1
	Ft = Fn11120(m, aF+116, 8)
	a = m.M
	b = m.StepsLeft
	if Ft == 0 {
		bm = a7
		goto n
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(aF)+124))
	ra = Fu
	goto hK
hL:
	Fy = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = Fy | 4096
	Fz = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	rd = Fz
	goto hM
hN:
	FA = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = FA | 2048
	goto hO
g8:
	m.StepsLeft = b - 1
	Fn1062(m, re)
	a = m.M
	b = m.StepsLeft
	goto g9
ha:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+108))
	FB = *(*int32)(unsafe.Add(a, uint32(ee)+420))
	FC = *(*int32)(unsafe.Add(a, uint32(ee)+424))
	*(*int32)(unsafe.Add(a, uint32(FB+FC<<2))) = rf
	FD = *(*int32)(unsafe.Add(a, uint32(ee)+424))
	*(*int32)(unsafe.Add(a, uint32(ee)+424)) = FD + 1
	goto hb
hc:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+100))
	FE = *(*int32)(unsafe.Add(a, uint32(ef)+420))
	FF = *(*int32)(unsafe.Add(a, uint32(ef)+424))
	*(*int32)(unsafe.Add(a, uint32(FE+FF<<2))) = rg
	FG = *(*int32)(unsafe.Add(a, uint32(ef)+424))
	*(*int32)(unsafe.Add(a, uint32(ef)+424)) = FG + 1
	goto hd
he:
	rh = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if rh != 0 {
		goto hP
	}
hQ:
	ri = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ri != 0 {
		goto hR
	}
hS:
	FO = *(*int32)(unsafe.Add(a, uint32(d)+60))
	FP = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(FO))) = FP
	goto hf
hP:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+76))
	FI = *(*int32)(unsafe.Add(a, uint32(eg)+700))
	FJ = *(*int32)(unsafe.Add(a, uint32(eg)+704))
	*(*int32)(unsafe.Add(a, uint32(FI+FJ<<2))) = rh
	FK = *(*int32)(unsafe.Add(a, uint32(eg)+704))
	*(*int32)(unsafe.Add(a, uint32(eg)+704)) = FK + 1
	goto hQ
hR:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+68))
	FL = *(*int32)(unsafe.Add(a, uint32(eh)+140))
	FM = *(*int32)(unsafe.Add(a, uint32(eh)+144))
	*(*int32)(unsafe.Add(a, uint32(FL+FM<<2))) = ri
	FN = *(*int32)(unsafe.Add(a, uint32(eh)+144))
	*(*int32)(unsafe.Add(a, uint32(eh)+144)) = FN + 1
	goto hS
hg:
	rj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if rj != 0 {
		goto hT
	}
hU:
	rk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if rk != 0 {
		goto hV
	}
hW:
	FX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	FY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(FX))) = FY
	goto hh
hT:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+40))
	FR = *(*int32)(unsafe.Add(a, uint32(ei)+700))
	FS = *(*int32)(unsafe.Add(a, uint32(ei)+704))
	*(*int32)(unsafe.Add(a, uint32(FR+FS<<2))) = rj
	FT = *(*int32)(unsafe.Add(a, uint32(ei)+704))
	*(*int32)(unsafe.Add(a, uint32(ei)+704)) = FT + 1
	goto hU
hV:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+32))
	FU = *(*int32)(unsafe.Add(a, uint32(ej)+140))
	FV = *(*int32)(unsafe.Add(a, uint32(ej)+144))
	*(*int32)(unsafe.Add(a, uint32(FU+FV<<2))) = rk
	FW = *(*int32)(unsafe.Add(a, uint32(ej)+144))
	*(*int32)(unsafe.Add(a, uint32(ej)+144)) = FW + 1
	goto hW
gu:
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+916)))
	F4 = F3&249 | rl
	*(*uint8)(unsafe.Add(a, uint32(iU)+916)) = uint8(F4)
	goto gv
bp:
	Gd = 1103
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(Gd)
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+2)))
	Gf = Ge & 248
	*(*uint8)(unsafe.Add(a, uint32(a8)+2)) = uint8(Gf)
	Vp = *(*int64)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+4)) = Vp
	cn = a8
	goto gy
gw:
	m.StepsLeft = b - 1
	F8 = Fn2612(m, el, 20)
	a = m.M
	b = m.StepsLeft
	iY = F8
	goto gx
ee:
	Gl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rq = Gl
	goto ef
eg:
	D = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if R&base.B2i32(D == 536871282) != 0 {
		goto aS
	}
	rr = 155
	if D == 536870971 {
		b4 = rr
		goto l
	}
	Gp = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if Gp == 1032 {
		goto hX
	}
hY:
	if R != 0 {
		goto hZ
	}
	GH = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = GH + 1
h0:
	GI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vr = int64(*(*uint32)(unsafe.Add(a, uint32(aB+GI<<5)+4)))
	xH = Vr<<32 | xF
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = xH
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = xH
	y = c + 264
	b5 = float64(0)
	GJ = m.G0
	v = GJ - 208
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	rF = l0 + 948
	rG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if rG != 0 {
		goto h1
	}
	rJ = v + 20
	rK = 0
	m.StepsLeft = b - 1
	GL = Fn3324(m, rF, rJ, rK)
	a = m.M
	b = m.StepsLeft
	if GL == rK {
		goto h2
	}
	rL = rJ
h3:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(rL))))
	if rM != 110 {
		goto h4
	}
h5:
	GO = *(*int32)(unsafe.Add(a, uint32(l0)))
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+4))
	m.StepsLeft = b - 1
	GQ = m.T0[GP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(GQ)+20)))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	GS = *(*int32)(unsafe.Add(a, uint32(eu)+32))
	if uint32(GS) <= 27 {
		goto h6
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ev == 0 {
		goto bB
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	i5 = (0-i4)&7 + i4
	i6 = i5 + 28
	GU = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if base.B2i32(uint32(GU) < uint32(i6))|base.B2i32(uint32(i6) < uint32(i4)) != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = i6
	if i5 != 0 {
		L = i5
		goto bC
	}
bB:
	m.StepsLeft = b - 1
	GV = Fn2611(m, eu, 28)
	a = m.M
	b = m.StepsLeft
	i7 = GV
h7:
	if i7 != 0 {
		L = i7
		goto bC
	}
	GW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	GX = 1
	*(*uint8)(unsafe.Add(a, uint32(GW)+73)) = uint8(GX)
	bW = 0
ab:
	m.G0 = v + 208
	if bW == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Ns = Fn2654(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	if Ns == 0 {
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Nt = *(*int32)(unsafe.Add(a, uint32(fF)+32))
	if uint32(Nt) <= 27 {
		goto h8
	}
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if fG == 0 {
		goto bD
	}
	ld = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	le = (0-ld)&7 + ld
	lf = le + 28
	Nv = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	if base.B2i32(uint32(Nv) < uint32(lf))|base.B2i32(uint32(lf) < uint32(ld)) != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = lf
	if le != 0 {
		aq = le
		goto bE
	}
bD:
	m.StepsLeft = b - 1
	Nw = Fn2611(m, fF, 28)
	a = m.M
	b = m.StepsLeft
	lg = Nw
h9:
	if lg != 0 {
		aq = lg
		goto bE
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(aC)))
	Ny = 1
	*(*uint8)(unsafe.Add(a, uint32(Nx)+73)) = uint8(Ny)
	cF = 0
ia:
	if cF == 0 {
		goto b
	}
	NC = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = NC
	ND = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(ND))) = cF
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cF + 12
	NE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = NE + 1
	goto y
hX:
	if D == 536871105 {
		b4 = rr
		goto l
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xG = *(*int64)(unsafe.Add(a, uint32(aB+Gq<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = xG
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = xG
	if R != 0 {
		goto ib
	}
	en = 1
ic:
	rs = c + 96
	bn = 0
	Gr = m.G0
	r = Gr - 80
	m.G0 = r
	Gs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i2 = *(*int32)(unsafe.Add(a, uint32(Gs)+20))
	m.StepsLeft = b - 1
	Fn2725(m, r+32, i2, D)
	a = m.M
	b = m.StepsLeft
	eo = 17
	switch co - 3 {
	case 0:
		goto id
	case 1:
		goto ie
	case 2, 3, 4, 5:
		goto ig
	default:
	case 8:
		cp = 1
		ep = bn
		eq = bn
		er = eo
		es = bn
		goto D
	case 9:
		goto ih
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
ib:
	en = 2
	goto ic
ii:
	if et == 0 {
		goto b
	}
	goto hY
D:
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+56)))
	if Gt == 1 {
		goto ij
	}
	Gv = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if Gv == 0 {
		goto ac
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(r)+44))
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	if uint32(Gx) < 2 {
		goto ac
	}
ik:
	rA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	Gy = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if rA != 0 {
		goto il
	}
	bM = Gy
im:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+14)))
	if ep&base.B2i32(rB == 3)|es&base.B2i32(rB == 4) == 0 {
		goto bF
	}
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+15)))
	if en != Gz {
		goto bF
	}
	rC = 5
	*(*uint8)(unsafe.Add(a, uint32(bM)+14)) = uint8(rC)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(rC)
	et = 1
ad:
	m.G0 = r + 80
	goto ii
bG:
	cp = rz
	ep = bn
	eq = rx
	er = ry
	es = bn
	goto D
ih:
	rx = 1
	ry = eo
	rz = 5
	goto bG
ie:
	rw = 1
	cp = 4
	ep = rw
	eq = rw
	er = eo
	es = bn
	goto D
id:
	rv = 1
	cp = 3
	ep = bn
	eq = rv
	er = eo
	es = rv
	goto D
ig:
	rt = 1
	if en == rt {
		goto in
	}
	ru = 17
io:
	rx = rt
	ry = ru
	rz = 2
	goto bG
in:
	ru = 19
	goto io
ac:
	rD = 0
	GC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	GD = *(*int32)(unsafe.Add(a, uint32(rs)))
	m.StepsLeft = b - 1
	GE = Fn2726(m, i2, GC, r+32, D, er, GD, eq)
	a = m.M
	b = m.StepsLeft
	if GE == rD {
		et = rD
		goto ad
	}
	m.StepsLeft = b - 1
	Fn2618(m, r+8, i2, D)
	a = m.M
	b = m.StepsLeft
	rE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	GF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if rE != 0 {
		goto ip
	}
	i3 = GF
iq:
	*(*uint8)(unsafe.Add(a, uint32(i3)+15)) = uint8(en)
	*(*uint8)(unsafe.Add(a, uint32(i3)+14)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(cp)
	et = 1
	goto ad
ij:
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+57)))
	if Gu != 0 {
		goto ik
	}
	goto ac
bF:
	GA = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+12)))
	Vq = *(*int64)(unsafe.Add(a, uint32(rs)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Vq
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = D
	*(*uint8)(unsafe.Add(a, uint32(r)+75)) = uint8(GB)
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = GA
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = 35
	m.StepsLeft = b - 1
	Fn2731(m, l0, r+76, r+75, r+8, r+68, r - -64, r+60)
	a = m.M
	b = m.StepsLeft
	et = 0
	goto ad
il:
	bM = rA
	goto im
ip:
	i3 = rE
	goto iq
hZ:
	GG = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = GG + 1
	goto h0
ir:
	Nq = m.G0
	fE = Nq - 16
	m.G0 = fE
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = r7
	*(*int32)(unsafe.Add(a, uint32(fE))) = bp
	m.StepsLeft = b - 1
	Nr = Fn10873(m, 8584077, fE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Nr
	base.Wasm_trap_unreachable()
	for {
	}
h2:
	bW = 0
	goto ab
h1:
	rH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = rG - rH
	GK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rI = (GK + rH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rI
	rL = l0 + rI<<5 + 624
	goto h3
h4:
	GM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	rN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = GM + rN
	GN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (GN - rN) & 3
	goto h5
bC:
	GY = 1047
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(GY)
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	G1 = GZ & 248
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(G1)
	g4 = *(*int64)(unsafe.Add(a, uint32(c+88)))
	G2 = 4
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(G2)
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = i8
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = g4
	if GR&1 != 0 {
		goto is
	}
	rO = 34
it:
	ab = base.I32_wrap_i64(g4)
	i9 = 0
	m.StepsLeft = b - 1
	l = Fn2631(m, l0, L, i8, rO, ab, 1, i9, i9)
	a = m.M
	b = m.StepsLeft
	if l == i9 {
		bW = i8
		goto ab
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	G4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G3&-513 | G4&512
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(l)+68)))
	if rP&7 == 1 {
		goto iu
	}
	Hb = int32(*(*uint16)(unsafe.Add(a, uint32(l)+33)))
	rU = 2
	rV = rP & 6
	if rV == 4 {
		goto iv
	}
	rW = 0
iw:
	if rV == 2 {
		goto ix
	}
	rX = rW
iy:
	rY = Hb&-4 | rX | 1
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(rY)
	Hc = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(Hc)
	rZ = rY & 65527
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(rZ)
	Hd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Hd | 1048576
	jb = rZ
iz:
	He = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+33)))
	if He&16 != 0 {
		goto iA
	}
	jc = 0
	r0 = *(*int32)(unsafe.Add(a, uint32(ja+16)))
	if r0 == jc {
		je = jc
		goto bH
	}
	jd = r0
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(jd+8))))
	if Hf == 4 {
		goto iC
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if r1 != 0 {
		jd = r1
		goto iB
	}
	je = jc
bH:
	ew = je | jb&-17
iD:
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(ew)
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+33)))
	if Hg&32 != 0 {
		goto iE
	}
	jf = 0
	r2 = *(*int32)(unsafe.Add(a, uint32(ja+16)))
	if r2 == jf {
		jh = jf
		goto bI
	}
	jg = r2
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(jg+8))))
	if Hi == 14 {
		goto iG
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	if r3 != 0 {
		jg = r3
		goto iF
	}
	jh = jf
bI:
	Hj = jh | ew&65503
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(Hj)
iH:
	bN = l0 + 88
	bo = *(*int32)(unsafe.Add(a, uint32(bN)+532))
	ac = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if uint32(bo) < uint32(ac) {
		goto iI
	}
	m.StepsLeft = b - 1
	Fn10874(m, bo, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h6:
	m.StepsLeft = b - 1
	GT = Fn2612(m, eu, 28)
	a = m.M
	b = m.StepsLeft
	i7 = GT
	goto h7
is:
	rO = 50
	goto it
iu:
	G5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+33)))
	G6 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+33)))
	rQ = G5&-2 | G6&1
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(rQ)
	G7 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+33)))
	rR = rQ&-3 | G7&2
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(rR)
	G8 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+33)))
	rS = rR&-5 | G8&4
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(rS)
	G9 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+33)))
	rT = rS&-9 | G9&8
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(rT)
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(Ha)
	jb = rT
	goto iz
iv:
	rW = rU
	goto iw
ix:
	rX = rU
	goto iy
iA:
	ew = jb | 16
	goto iD
iC:
	je = 16
	goto bH
iE:
	Hh = ew | 32
	*(*uint16)(unsafe.Add(a, uint32(l)+33)) = uint16(Hh)
	goto iH
iG:
	jh = 32
	goto bI
bJ:
	r7 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(r7) <= uint32(bp) {
		goto ir
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	bq = l0 + 16
	Hq = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	r8 = *(*int32)(unsafe.Add(a, uint32(Hq+bp<<2)))
	m.StepsLeft = b - 1
	jn = Fn3281(m, l0+24, bp, ab, r8, ab-r8, l0+1040)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		goto iJ
	}
	sc = 1073741823
	if uint32(jn-sc) < 3221225472 {
		jo = sc
		goto bK
	}
	sd = 1073741823
	Hr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+52))
	se = Hs + jn
	if uint32(sd) <= uint32(se) {
		goto iK
	}
	sf = se
iL:
	jo = sf
bK:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = jo
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = Hp + bp
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = 0
	f = v + 20
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	Ht = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Ht
	*(*int32)(unsafe.Add(a, uint32(bq))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = rF
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(S)
	Hu = *(*int32)(unsafe.Add(a, uint32(bO)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(bO)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = Hw
	*(*int64)(unsafe.Add(a, uint32(f)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = v + 152
	sg = *(*int32)(unsafe.Add(a, uint32(bP)+440))
	*(*int32)(unsafe.Add(a, uint32(bP)+440)) = sg + 1
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = sg
	jp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Hx = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+4)))
	if Hx&4 != 0 {
		goto iM
	}
iN:
	eC = m.G0
	bQ = eC + -64
	m.G0 = bQ
	HI = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if HI == -1 {
		goto iO
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(eD)))
	HK = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+4)))
	if HK&4 != 0 {
		goto iP
	}
iQ:
	H5 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	m.StepsLeft = b - 1
	sw = Fn3154(m, H5+280, ju)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = sw
	ba = base.B2i32(sw != 0)
i:
	m.G0 = bQ - -64
	if ba == 0 {
		q = S
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+92)))
	if H6 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(jw)+96)) = jw + 60
	if rM == 110 {
		goto iR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Ij = *(*int32)(unsafe.Add(a, uint32(eG)+32))
	if uint32(Ij) <= 15 {
		goto iS
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if eH == 0 {
		goto bL
	}
	jz = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	jA = (0-jz)&7 + jz
	jB = jA + 16
	Il = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if base.B2i32(uint32(Il) < uint32(jB))|base.B2i32(uint32(jB) < uint32(jz)) != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = jB
	if jA != 0 {
		br = jA
		goto bM
	}
bL:
	m.StepsLeft = b - 1
	Im = Fn2611(m, eG, 16)
	a = m.M
	b = m.StepsLeft
	jC = Im
iT:
	if jC != 0 {
		br = jC
		goto bM
	}
	In = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Io = 1
	*(*uint8)(unsafe.Add(a, uint32(In)+73)) = uint8(Io)
	q = 0
a:
	uc = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if uc != v+152 {
		goto iU
	}
iV:
	ud = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if ud != 0 {
		goto iW
	}
iX:
	ue = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if ue != 0 {
		goto iY
	}
iZ:
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if M6 != 0 {
		goto i0
	}
i1:
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if Nf != 0 {
		goto i2
	}
i3:
	No = *(*int32)(unsafe.Add(a, uint32(f)))
	Np = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(No))) = Np
	bW = q
	goto ab
i4:
	m.StepsLeft = b - 1
	Fn10874(m, eA, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i5:
	m.StepsLeft = b - 1
	Fn10874(m, ex, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	m.StepsLeft = b - 1
	Fn10874(m, cs, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i7:
	m.StepsLeft = b - 1
	Fn10874(m, cr, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iI:
	cq = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	Hk = *(*int32)(unsafe.Add(a, uint32(cq+bo<<2)))
	if uint32(Hk) <= uint32(ab) {
		goto i8
	}
	ey = 0
i9:
	r4 = ac - 2
	if uint32(r4) <= uint32(ey) {
		goto ja
	}
	ez = ey
	ji = r4
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = 1
	r6 = int32(uint32(ji-ez)>>(uint(r5)%32)) + ez
	eA = r6 + r5
	if uint32(ac) <= uint32(eA) {
		goto i4
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cq+eA<<2)))
	Ho = base.B2i32(uint32(ab) < uint32(jj))
	if uint32(ab) < uint32(jj) {
		goto jc
	}
	jk = ji
jd:
	if uint32(ab) < uint32(jj) {
		goto je
	}
	eB = eA
jf:
	if uint32(eB) < uint32(jk) {
		ez = eB
		ji = jk
		goto jb
	}
	jl = eB
jg:
	*(*int32)(unsafe.Add(a, uint32(bN)+532)) = jl
	jm = jl
bN:
	bp = jm
	goto bJ
i8:
	cr = bo + 1
	if uint32(ac) <= uint32(cr) {
		goto i7
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(cq+cr<<2)))
	if uint32(ab) < uint32(Hl) {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+532)) = cr
	cs = bo + 2
	if uint32(ac) <= uint32(cs) {
		goto i6
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(cq+cs<<2)))
	if uint32(ab) < uint32(Hm) {
		jm = cr
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+532)) = cs
	ex = bo + 3
	if uint32(ac) <= uint32(ex) {
		goto i5
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(cq+ex<<2)))
	if uint32(ab) < uint32(Hn) {
		jm = cs
		goto bN
	}
	ey = ex
	goto i9
jh:
	bp = bo
	goto bJ
ja:
	jl = ey
	goto jg
jc:
	jk = r6
	goto jd
je:
	eB = ez
	goto jf
iJ:
	r9 = 1073741823
	sa = jn + 1
	if uint32(r9) <= uint32(sa) {
		goto ji
	}
	sb = sa
jj:
	jo = sb
	goto bK
ji:
	sb = r9
	goto jj
iK:
	sf = sd
	goto iL
jk:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
jl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	Hy = int32(*(*uint16)(unsafe.Add(a, uint32(jp)+68)))
	if Hy&6656 != 512 {
		goto bO
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(jp)+60))
	if Hz == 0 {
		goto bO
	}
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if HA != 0 {
		goto jl
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = jq + 20
	HB = *(*int32)(unsafe.Add(a, uint32(jq)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = HB
	*(*int32)(unsafe.Add(a, uint32(jq)+20)) = v + 44
	HC = *(*int32)(unsafe.Add(a, uint32(bO)+80))
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jr
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(bO)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = jr
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = HD
	sh = *(*int32)(unsafe.Add(a, uint32(bP)+444))
	si = 1
	*(*int32)(unsafe.Add(a, uint32(bP)+444)) = sh + si
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(si)
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = jr
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = sh
bO:
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if HE != 0 {
		goto jk
	}
	js = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = js + 20
	HF = *(*int32)(unsafe.Add(a, uint32(js)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = HF
	*(*int32)(unsafe.Add(a, uint32(js)+20)) = v + 80
	HG = *(*int32)(unsafe.Add(a, uint32(bO)+80))
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = jt
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = HG
	HH = *(*int32)(unsafe.Add(a, uint32(bO)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = jt
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = HH
	sj = *(*int32)(unsafe.Add(a, uint32(bP)+444))
	sk = 1
	*(*int32)(unsafe.Add(a, uint32(bP)+444)) = sj + sk
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(sk)
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = jt
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = sj
	goto iN
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
iO:
	HJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, HJ, 133, bQ)
	a = m.M
	b = m.StepsLeft
	ba = 0
	goto i
iP:
	HL = int32(*(*uint16)(unsafe.Add(a, uint32(eD)+68)))
	if HL&6656 != 512 {
		goto bP
	}
	HM = *(*int32)(unsafe.Add(a, uint32(eD)+60))
	if HM == 0 {
		goto bP
	}
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if HN == 0 {
		goto E
	}
	HO = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if HO == -1 {
		goto jm
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	sl = Fn2640(m, HQ, ju)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = sl
	if sl == 0 {
		goto jn
	}
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if HR == 0 {
		goto E
	}
	sm = 0
	sn = eC + -28
	so = v + 44
	sp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	HS = *(*int32)(unsafe.Add(a, uint32(sp)+60))
	HT = int32(*(*uint16)(unsafe.Add(a, uint32(sp)+68)))
	if HT&6144 != 0 {
		goto jo
	}
	sq = HS
jp:
	m.StepsLeft = b - 1
	Fn2725(m, sn, so, sq)
	a = m.M
	b = m.StepsLeft
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if HU == 0 {
		goto E
	}
	sr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	HV = *(*int32)(unsafe.Add(a, uint32(sr)+60))
	HW = int32(*(*uint16)(unsafe.Add(a, uint32(sr)+68)))
	if HW&6144 != 0 {
		goto jq
	}
	ss = HV
jr:
	st = 0
	m.StepsLeft = b - 1
	HX = Fn2726(m, so, f, sn, ss, 5, -1, st)
	a = m.M
	b = m.StepsLeft
	if HX == st {
		ba = sm
		goto i
	}
bP:
	HY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if HY == 0 {
		goto E
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if HZ == -1 {
		goto js
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	H2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)))
	m.StepsLeft = b - 1
	su = Fn2640(m, H1, H3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = su
	jv = 0
	if su == jv {
		ba = jv
		goto i
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	m.StepsLeft = b - 1
	sv = Fn3154(m, H4+280, ju)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = sv
	if sv == 0 {
		ba = jv
		goto i
	}
	goto iQ
jm:
	HP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, HP, 133, eC+-48)
	a = m.M
	b = m.StepsLeft
	ba = 0
	goto i
jn:
	ba = 0
	goto i
jo:
	sq = sm
	goto jp
jq:
	ss = 0
	goto jr
js:
	H0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, H0, 133, eC+-32)
	a = m.M
	b = m.StepsLeft
	ba = 0
	goto i
q:
	if R != 0 {
		goto F
	}
	Ir = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if Ir != 1 {
		goto F
	}
	sD = 0
	if D == sD {
		goto jt
	}
	sE = 1
	Is = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if Is == 1032 {
		jD = sE
		ct = bR
		jE = sE
		goto bQ
	}
	It = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Iu = Fn3181(m, It+240, D, v+192)
	a = m.M
	b = m.StepsLeft
	Iv = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	jD = 0
	ct = Iv
	jE = Iu ^ 1
bQ:
	jF = 1
	sF = ct & 65535
	switch sF - 1023 {
	case 0:
		goto ju
	default:
	case 4:
		goto jv
	case 19:
		eJ = jF
		eK = jF
		g9 = b5
		goto ae
	case 20:
		goto jw
	case 21:
		goto jx
	case 22:
		goto jy
	}
	if sF == 1008 {
		goto jz
	}
	sH = ad
	sI = ct
jA:
	if sI&65535 != 1034 {
		goto af
	}
	xS = *(*float64)(unsafe.Add(a, uint32(sH)+16))
	if ct&65535 == 1008 {
		goto jB
	}
	xT = xS
jC:
	g8 = xT
	eI = 0
ag:
	eJ = eI
	eK = jF
	g9 = g8
ae:
	if eK&jE != 1 {
		goto af
	}
	jG = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if 7 < uint32(jG) {
		goto af
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if Iz == jG {
		goto jD
	}
	sX = jG
jE:
	IB = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eP = IB + sX<<4
	*(*float64)(unsafe.Add(a, uint32(eP)+8)) = g9
	*(*uint8)(unsafe.Add(a, uint32(eP)+5)) = uint8(eJ)
	*(*uint8)(unsafe.Add(a, uint32(eP)+4)) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint32(eP))) = D
	IC = *(*int32)(unsafe.Add(a, uint32(y)+36))
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = IC + 1
F:
	jK = l0 + 628
	IF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xI = *(*int64)(unsafe.Add(a, uint32(jK+IF<<5)))
	Vw = int64(uint64(xI) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(L)+8)) = uint32(Vw)
	IG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+4))
	if IH == 0 {
		goto jF
	}
jG:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	IJ = *(*int32)(unsafe.Add(a, uint32(eQ)+32))
	if uint32(IJ) <= 31 {
		goto jH
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if eR == 0 {
		goto bR
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	jM = (0-jL)&7 + jL
	jN = jM + 32
	IL = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	if base.B2i32(uint32(IL) < uint32(jN))|base.B2i32(uint32(jN) < uint32(jL)) != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = jN
	if jM != 0 {
		ao = jM
		goto bS
	}
bR:
	m.StepsLeft = b - 1
	IM = Fn2611(m, eQ, 32)
	a = m.M
	b = m.StepsLeft
	jO = IM
jI:
	if jO != 0 {
		ao = jO
		goto bS
	}
	IN = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	IO = 1
	*(*uint8)(unsafe.Add(a, uint32(IN)+73)) = uint8(IO)
	q = 0
	goto a
iR:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	sy = int32(uint32(sx)>>1) & 3
	if sy == 2 {
		goto bT
	}
	H7 = sx & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(H7)
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if jx == 0 {
		goto bT
	}
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+916)))
	H9 = H8 & 249
	*(*uint8)(unsafe.Add(a, uint32(jx)+916)) = uint8(H9)
bT:
	eE = 0
	sz = 1
	m.StepsLeft = b - 1
	an = Fn2650(m, l0, eE, eE, sz, eE, eE)
	a = m.M
	b = m.StepsLeft
	sA = sy << (uint(sz) % 32)
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	Ib = sA | Ia&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(Ib)
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if jy != 0 {
		goto jJ
	}
jK:
	if an == 0 {
		q = S
		goto a
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if eF != 1099 {
		goto jL
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if Ig == 0 {
		goto ah
	}
	bR = 1099
	ad = an
	goto q
jJ:
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+916)))
	Id = Ic&249 | sA
	*(*uint8)(unsafe.Add(a, uint32(jy)+916)) = uint8(Id)
	goto jK
ah:
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	Ii = Ih | 2
	*(*uint8)(unsafe.Add(a, uint32(an)+2)) = uint8(Ii)
	bR = eF
	ad = an
	goto q
jL:
	if eF != 1047 {
		bR = eF
		ad = an
		goto q
	}
	sB = *(*int32)(unsafe.Add(a, uint32(an)+16))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(sB)+69)))
	if Ie&24 != 0 {
		goto ah
	}
	If = *(*int32)(unsafe.Add(a, uint32(sB)+60))
	if If == 0 {
		goto ah
	}
	bR = 1047
	ad = an
	goto q
bM:
	sC = 1045
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(sC)
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(br)+4)) = g4
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	Iq = Ip & 248
	*(*uint8)(unsafe.Add(a, uint32(br)+2)) = uint8(Iq)
	bR = sC
	ad = br
	goto q
iS:
	m.StepsLeft = b - 1
	Ik = Fn2612(m, eG, 16)
	a = m.M
	b = m.StepsLeft
	jC = Ik
	goto iT
jt:
	jD = sD
	ct = bR
	jE = 0
	goto bQ
af:
	sY = 0
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = sY
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(sY)
	sZ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	s0 = c + 312
	if sZ == s0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, sZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = 8
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = s0
	goto F
jv:
	Ix = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	eJ = 6
	eK = base.B2i32(Ix == 0)
	g9 = b5
	goto ae
ju:
	Iw = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	eJ = 5
	eK = base.B2i32(Iw == 0)
	g9 = b5
	goto ae
jy:
	g8 = b5
	eI = 4
	goto ag
jx:
	g8 = b5
	eI = 3
	goto ag
jw:
	g8 = b5
	eI = 2
	goto ag
jz:
	sG = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	Iy = int32(*(*uint16)(unsafe.Add(a, uint32(sG))))
	sH = sG
	sI = Iy
	goto jA
jB:
	xT = base.F64_neg(xS)
	goto jC
jM:
	ID = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	IE = 1
	*(*uint8)(unsafe.Add(a, uint32(ID)+73)) = uint8(IE)
	q = 0
	goto a
jD:
	bs = c + 296
	sJ = 0
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != c+312 {
		goto jN
	}
	m.StepsLeft = b - 1
	jH = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if jH == 0 {
		goto jO
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if sK != 0 {
		goto jP
	}
jQ:
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(bs))) = jH
jR:
	sW = 1
jS:
	eO = sW
ai:
	if eO == 0 {
		goto jM
	}
	IA = *(*int32)(unsafe.Add(a, uint32(y)+36))
	sX = IA
	goto jE
bU:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = sV
	*(*int32)(unsafe.Add(a, uint32(bs))) = sU
	goto jR
jT:
	jI = 1
	sO = 0
	sP = cu << 5
	sQ = cu<<(uint(jI)%32) | base.B2i32(15 < uint32(jI<<(uint(sO-base.I32_clz(sP-jI))%32)-sP))
	m.StepsLeft = b - 1
	jJ = Fn1061(m, sQ<<4)
	a = m.M
	b = m.StepsLeft
	if jJ == sO {
		sW = sJ
		goto jS
	}
	eN = sJ
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sR = eN + jJ
	sS = eN + bt
	Vu = *(*int64)(unsafe.Add(a, uint32(sS)+8))
	*(*int64)(unsafe.Add(a, uint32(sR)+8)) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(sS)))
	*(*int64)(unsafe.Add(a, uint32(sR))) = Vv
	sT = eN + 16
	if uint32(bt+sT) < uint32(bt+cu<<4) {
		eN = sT
		goto jU
	}
	sU = jJ
	sV = sQ
	goto bU
jV:
	m.StepsLeft = b - 1
	sN = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if sN != 0 {
		sU = sN
		sV = 1
		goto bU
	}
	eO = 0
	goto ai
jN:
	cu = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cu == 0 {
		goto jV
	}
	if uint32(cu) < 67108864 {
		goto jT
	}
	eO = 0
	goto ai
jO:
	eO = 0
	goto ai
jP:
	eL = jH
	eM = bt
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vs = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(eL))) = Vt
	sL = 16
	sM = eM + sL
	if uint32(sM) < uint32(bt+sK<<4) {
		eL = eL + sL
		eM = sM
		goto jW
	}
	goto jQ
jF:
	II = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	s1 = *(*int32)(unsafe.Add(a, uint32(l0+II<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s1
	goto jG
bS:
	IP = 1096
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(IP)
	xJ = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = xJ
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = xJ
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ao + 16
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	IR = IQ & 248
	*(*uint8)(unsafe.Add(a, uint32(ao)+2)) = uint8(IR)
	c7 = xI & -4294967296
	c8 = c7 | g4&4294967295
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ao
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+72)) = uint16(cv)
	s2 = 536871021
	IS = m.G0
	aH = IS - 32
	m.G0 = aH
	IT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vx = *(*int64)(unsafe.Add(a, uint32(l0+IT<<5+628)))
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	IU = *(*int32)(unsafe.Add(a, uint32(eS)+32))
	if uint32(IU) <= 23 {
		goto jX
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eT == 0 {
		goto bV
	}
	jP = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	jQ = (0-jP)&7 + jP
	jR = jQ + 24
	IW = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	if base.B2i32(uint32(IW) < uint32(jR))|base.B2i32(uint32(jR) < uint32(jP)) != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = jR
	if jQ != 0 {
		aI = jQ
		goto bW
	}
bV:
	m.StepsLeft = b - 1
	IX = Fn2611(m, eS, 24)
	a = m.M
	b = m.StepsLeft
	jS = IX
jY:
	if jS != 0 {
		aI = jS
		goto bW
	}
	IY = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	IZ = 1
	*(*uint8)(unsafe.Add(a, uint32(IY)+73)) = uint8(IZ)
	eV = 0
bX:
	m.G0 = aH + 32
	if eV == 0 {
		q = cv
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Jg = *(*int32)(unsafe.Add(a, uint32(eW)+32))
	if uint32(Jg) <= 19 {
		goto jZ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if eX == 0 {
		goto bY
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	jW = (0-jV)&7 + jV
	jX = jW + 20
	Ji = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if base.B2i32(uint32(Ji) < uint32(jX))|base.B2i32(uint32(jX) < uint32(jV)) != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = jX
	if jW != 0 {
		T = jW
		goto bZ
	}
bY:
	m.StepsLeft = b - 1
	Jj = Fn2611(m, eW, 20)
	a = m.M
	b = m.StepsLeft
	jY = Jj
j0:
	if jY != 0 {
		T = jY
		goto bZ
	}
	Jk = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Jl = 1
	*(*uint8)(unsafe.Add(a, uint32(Jk)+73)) = uint8(Jl)
	q = cv
	goto a
jH:
	m.StepsLeft = b - 1
	IK = Fn2612(m, eQ, 32)
	a = m.M
	b = m.StepsLeft
	jO = IK
	goto jI
bW:
	I0 = 1030
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(I0)
	jT = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+20)) = uint8(jT)
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = s2
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = jT
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = Vx
	I1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	I2 = I1 & 248
	*(*uint8)(unsafe.Add(a, uint32(aI)+2)) = uint8(I2)
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = jT
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = 0
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if I3 != 0 {
		goto b0
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s3 = *(*int32)(unsafe.Add(a, uint32(eU)+20))
	I4 = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	I5 = int32(*(*uint8)(unsafe.Add(a, uint32(I4)+4)))
	if I5&7 != 0 {
		goto b1
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(eU)+96))
	if s3 != I6 {
		goto b1
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+460))
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+32))
	if I9 == 0 {
		goto b0
	}
b1:
	Ja = *(*int32)(unsafe.Add(a, uint32(s3)+24))
	Jb = *(*int32)(unsafe.Add(a, uint32(eU)+160))
	Jc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Jd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Je = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = Je
	Vy = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(aH))) = Vy
	jU = 0
	m.StepsLeft = b - 1
	Jf = Fn3150(m, Jd, Jc, s2, jU, Jb, Ja, aH)
	a = m.M
	b = m.StepsLeft
	if Jf == jU {
		eV = jU
		goto bX
	}
b0:
	eV = aI
	goto bX
jX:
	m.StepsLeft = b - 1
	IV = Fn2612(m, eS, 24)
	a = m.M
	b = m.StepsLeft
	jS = IV
	goto jY
bZ:
	Jm = 1046
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(Jm)
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = eV
	s4 = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = s4
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = c8
	Jn = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	Jo = Jn & 248
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(Jo)
	if D == s4 {
		goto j1
	}
	KC = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if KC == 1032 {
		goto j2
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	K3 = Fn3181(m, K2+240, D, v+192)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	K4 = *(*int32)(unsafe.Add(a, uint32(fg)+32))
	if uint32(K4) <= 23 {
		goto j3
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if fh == 0 {
		goto b2
	}
	kw = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	kx = (0-kw)&7 + kw
	ky = kx + 24
	K6 = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	if base.B2i32(uint32(K6) < uint32(ky))|base.B2i32(uint32(ky) < uint32(kw)) != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = ky
	if kx != 0 {
		E = kx
		goto b3
	}
b2:
	m.StepsLeft = b - 1
	K7 = Fn2611(m, fg, 24)
	a = m.M
	b = m.StepsLeft
	kz = K7
j4:
	if kz != 0 {
		E = kz
		goto b3
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	K9 = 1
	*(*uint8)(unsafe.Add(a, uint32(K8)+73)) = uint8(K9)
	E = 0
b3:
	if K3 != 0 {
		goto j5
	}
	if E == 0 {
		goto j6
	}
	Lc = 1013
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(Lc)
	tg = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+20)) = uint8(tg)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = tg
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = c8
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	Le = Ld & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(Le)
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Lf = *(*int32)(unsafe.Add(a, uint32(fi)+32))
	if uint32(Lf) <= 23 {
		goto j7
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if fj == 0 {
		goto b4
	}
	kA = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	kB = (0-kA)&7 + kA
	kC = kB + 24
	Lh = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if base.B2i32(uint32(Lh) < uint32(kC))|base.B2i32(uint32(kC) < uint32(kA)) != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = kC
	if kB != 0 {
		bU = kB
		goto b5
	}
b4:
	m.StepsLeft = b - 1
	Li = Fn2611(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	kD = Li
j8:
	if kD != 0 {
		bU = kD
		goto b5
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Lk = 1
	*(*uint8)(unsafe.Add(a, uint32(Lj)+73)) = uint8(Lk)
	q = 0
	goto a
jZ:
	m.StepsLeft = b - 1
	Jh = Fn2612(m, eW, 20)
	a = m.M
	b = m.StepsLeft
	jY = Jh
	goto j0
aj:
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = kG
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 0
	VI = int64(*(*uint32)(unsafe.Add(a, uint32(ad)+8)))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Ls = *(*int32)(unsafe.Add(a, uint32(fk)+32))
	if uint32(Ls) <= 23 {
		goto j9
	}
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if fl == 0 {
		goto b6
	}
	kI = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	kJ = (0-kI)&7 + kI
	kK = kJ + 24
	Lu = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if base.B2i32(uint32(Lu) < uint32(kK))|base.B2i32(uint32(kK) < uint32(kI)) != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = kK
	if kJ != 0 {
		aQ = kJ
		goto b7
	}
b6:
	m.StepsLeft = b - 1
	Lv = Fn2611(m, fk, 24)
	a = m.M
	b = m.StepsLeft
	kL = Lv
ka:
	if kL != 0 {
		aQ = kL
		goto b7
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Lx = 1
	*(*uint8)(unsafe.Add(a, uint32(Lw)+73)) = uint8(Lx)
	q = 0
	goto a
j1:
	if R != 0 {
		goto kb
	}
	s7 = 536871014
	JN = m.G0
	aL = JN - 32
	m.G0 = aL
	JO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VB = *(*int64)(unsafe.Add(a, uint32(l0+JO<<5+628)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	JP = *(*int32)(unsafe.Add(a, uint32(e2)+32))
	if uint32(JP) <= 23 {
		goto kc
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	if e3 == 0 {
		goto b8
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	j6 = (0-j5)&7 + j5
	j7 = j6 + 24
	JR = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if base.B2i32(uint32(JR) < uint32(j7))|base.B2i32(uint32(j7) < uint32(j5)) != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = j7
	if j6 != 0 {
		aM = j6
		goto b9
	}
b8:
	m.StepsLeft = b - 1
	JS = Fn2611(m, e2, 24)
	a = m.M
	b = m.StepsLeft
	j8 = JS
kd:
	if j8 != 0 {
		aM = j8
		goto b9
	}
	JT = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	JU = 1
	*(*uint8)(unsafe.Add(a, uint32(JT)+73)) = uint8(JU)
	e5 = 0
ca:
	m.G0 = aL + 32
	if e5 != 0 {
		goto ke
	}
	q = cv
	goto a
cb:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Kb = *(*int32)(unsafe.Add(a, uint32(e6)+32))
	if uint32(Kb) <= 31 {
		goto kf
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if e7 == 0 {
		goto cc
	}
	kc = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	kd = (0-kc)&7 + kc
	ke = kd + 32
	Kd = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if base.B2i32(uint32(Kd) < uint32(ke))|base.B2i32(uint32(ke) < uint32(kc)) != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = ke
	if kd != 0 {
		aN = kd
		goto cd
	}
cc:
	m.StepsLeft = b - 1
	Ke = Fn2611(m, e6, 32)
	a = m.M
	b = m.StepsLeft
	kf = Ke
kg:
	if kf != 0 {
		aN = kf
		goto cd
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Kg = 1
	*(*uint8)(unsafe.Add(a, uint32(Kf)+73)) = uint8(Kg)
	q = 0
	goto a
ke:
	ta = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ta + 1
	tb = ta
	kb = e5
	goto cb
kh:
	s9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s9 + 1
	tb = s9
	kb = e1
	goto cb
kb:
	s5 = 536871019
	Jp = m.G0
	aJ = Jp - 32
	m.G0 = aJ
	Jq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Vz = *(*int64)(unsafe.Add(a, uint32(l0+Jq<<5+628)))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Jr = *(*int32)(unsafe.Add(a, uint32(eY)+32))
	if uint32(Jr) <= 23 {
		goto ki
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eZ == 0 {
		goto ce
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	j0 = (0-jZ)&7 + jZ
	j1 = j0 + 24
	Jt = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	if base.B2i32(uint32(Jt) < uint32(j1))|base.B2i32(uint32(j1) < uint32(jZ)) != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = j1
	if j0 != 0 {
		aK = j0
		goto cf
	}
ce:
	m.StepsLeft = b - 1
	Ju = Fn2611(m, eY, 24)
	a = m.M
	b = m.StepsLeft
	j2 = Ju
kj:
	if j2 != 0 {
		aK = j2
		goto cf
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Jw = 1
	*(*uint8)(unsafe.Add(a, uint32(Jv)+73)) = uint8(Jw)
	e1 = 0
cg:
	m.G0 = aJ + 32
	if e1 != 0 {
		goto kh
	}
	q = cv
	goto a
cf:
	Jx = 1030
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(Jx)
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aK)+20)) = uint8(j3)
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = s5
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = j3
	*(*int64)(unsafe.Add(a, uint32(aK)+4)) = Vz
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	Jz = Jy & 248
	*(*uint8)(unsafe.Add(a, uint32(aK)+2)) = uint8(Jz)
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = j3
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = 0
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if JA != 0 {
		goto ch
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(e0)+20))
	JB = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(JB)+4)))
	if JC&7 != 0 {
		goto ci
	}
	JD = *(*int32)(unsafe.Add(a, uint32(e0)+96))
	if s6 != JD {
		goto ci
	}
	JE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+460))
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+32))
	if JG == 0 {
		goto ch
	}
ci:
	JH = *(*int32)(unsafe.Add(a, uint32(s6)+24))
	JI = *(*int32)(unsafe.Add(a, uint32(e0)+160))
	JJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	JK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	JL = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = JL
	VA = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = VA
	j4 = 0
	m.StepsLeft = b - 1
	JM = Fn3150(m, JK, JJ, s5, j4, JI, JH, aJ)
	a = m.M
	b = m.StepsLeft
	if JM == j4 {
		e1 = j4
		goto cg
	}
ch:
	e1 = aK
	goto cg
ki:
	m.StepsLeft = b - 1
	Js = Fn2612(m, eY, 24)
	a = m.M
	b = m.StepsLeft
	j2 = Js
	goto kj
b9:
	JV = 1030
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(JV)
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+20)) = uint8(j9)
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = s7
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = j9
	*(*int64)(unsafe.Add(a, uint32(aM)+4)) = VB
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	JX = JW & 248
	*(*uint8)(unsafe.Add(a, uint32(aM)+2)) = uint8(JX)
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = j9
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = 0
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if JY != 0 {
		goto cj
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	JZ = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	J0 = int32(*(*uint8)(unsafe.Add(a, uint32(JZ)+4)))
	if J0&7 != 0 {
		goto ck
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(e4)+96))
	if s8 != J1 {
		goto ck
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+460))
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)+32))
	if J4 == 0 {
		goto cj
	}
ck:
	J5 = *(*int32)(unsafe.Add(a, uint32(s8)+24))
	J6 = *(*int32)(unsafe.Add(a, uint32(e4)+160))
	J7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J9 = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = J9
	VC = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(aL))) = VC
	ka = 0
	m.StepsLeft = b - 1
	Ka = Fn3150(m, J8, J7, s7, ka, J6, J5, aL)
	a = m.M
	b = m.StepsLeft
	if Ka == ka {
		e5 = ka
		goto ca
	}
cj:
	e5 = aM
	goto ca
kc:
	m.StepsLeft = b - 1
	JQ = Fn2612(m, e2, 24)
	a = m.M
	b = m.StepsLeft
	j8 = JQ
	goto kd
cd:
	Kh = 1034
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(Kh)
	tc = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = tc
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = tc
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = c8
	*(*float64)(unsafe.Add(a, uint32(aN)+16)) = base.F64_convert_i32_u(tb)
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	Kj = Ki & 248
	*(*uint8)(unsafe.Add(a, uint32(aN)+2)) = uint8(Kj)
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Kk = *(*int32)(unsafe.Add(a, uint32(e8)+32))
	if uint32(Kk) <= 23 {
		goto kk
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto cl
	}
	kg = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	kh = (0-kg)&7 + kg
	ki = kh + 24
	Km = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if base.B2i32(uint32(Km) < uint32(ki))|base.B2i32(uint32(ki) < uint32(kg)) != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = ki
	if kh != 0 {
		aO = kh
		goto cm
	}
cl:
	m.StepsLeft = b - 1
	Kn = Fn2611(m, e8, 24)
	a = m.M
	b = m.StepsLeft
	kj = Kn
kl:
	if kj != 0 {
		aO = kj
		goto cm
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Kp = 1
	*(*uint8)(unsafe.Add(a, uint32(Ko)+73)) = uint8(Kp)
	q = 0
	goto a
kf:
	m.StepsLeft = b - 1
	Kc = Fn2612(m, e6, 32)
	a = m.M
	b = m.StepsLeft
	kf = Kc
	goto kg
cm:
	VD = int64(*(*uint32)(unsafe.Add(a, uint32(kb)+4)))
	Kq = 1016
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(Kq)
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = kb
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 0
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	Ks = Kr & 248
	*(*uint8)(unsafe.Add(a, uint32(aO)+2)) = uint8(Ks)
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = VD | c7
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Kt = *(*int32)(unsafe.Add(a, uint32(fa)+32))
	if uint32(Kt) <= 23 {
		goto km
	}
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if fb == 0 {
		goto cn
	}
	kk = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	kl = (0-kk)&7 + kk
	km = kl + 24
	Kv = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if base.B2i32(uint32(Kv) < uint32(km))|base.B2i32(uint32(km) < uint32(kk)) != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = km
	if kl != 0 {
		bS = kl
		goto co
	}
cn:
	m.StepsLeft = b - 1
	Kw = Fn2611(m, fa, 24)
	a = m.M
	b = m.StepsLeft
	kn = Kw
kn:
	if kn != 0 {
		bS = kn
		goto co
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Ky = 1
	*(*uint8)(unsafe.Add(a, uint32(Kx)+73)) = uint8(Ky)
	q = 0
	goto a
kk:
	m.StepsLeft = b - 1
	Kl = Fn2612(m, e8, 24)
	a = m.M
	b = m.StepsLeft
	kj = Kl
	goto kl
co:
	td = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Kz = 1016
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(Kz)
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	KB = KA & 248
	*(*uint8)(unsafe.Add(a, uint32(bS)+2)) = uint8(KB)
	*(*int64)(unsafe.Add(a, uint32(bS)+4)) = c7 | base.I64_extend_i32_u(td)
	bV = bS
	kG = aO
	kH = td
	goto aj
km:
	m.StepsLeft = b - 1
	Ku = Fn2612(m, fa, 24)
	a = m.M
	b = m.StepsLeft
	kn = Ku
	goto kn
cp:
	*(*int64)(unsafe.Add(a, uint32(cw)+4)) = c7 | base.I64_extend_i32_u(kF)
	Lq = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+2)))
	Lr = Lq & 248
	*(*uint8)(unsafe.Add(a, uint32(cw)+2)) = uint8(Lr)
	bV = cw
	kG = ti
	kH = kF
	goto aj
cq:
	Lo = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Lp = 1017
	*(*uint16)(unsafe.Add(a, uint32(kE))) = uint16(Lp)
	cw = kE
	ti = aP
	kF = Lo
	goto cp
j2:
	KD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VE = *(*int64)(unsafe.Add(a, uint32(jK+KD<<5)))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	KE = *(*int32)(unsafe.Add(a, uint32(fc)+32))
	if uint32(KE) <= 23 {
		goto ko
	}
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	if fd == 0 {
		goto cr
	}
	ko = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	kp = (0-ko)&7 + ko
	kq = kp + 24
	KG = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if base.B2i32(uint32(KG) < uint32(kq))|base.B2i32(uint32(kq) < uint32(ko)) != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = kq
	if kp != 0 {
		aP = kp
		goto cs
	}
cr:
	m.StepsLeft = b - 1
	KH = Fn2611(m, fc, 24)
	a = m.M
	b = m.StepsLeft
	kr = KH
kp:
	if kr != 0 {
		aP = kr
		goto cs
	}
	KI = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	KJ = 1
	*(*uint8)(unsafe.Add(a, uint32(KI)+73)) = uint8(KJ)
	q = 0
	goto a
cs:
	KK = 1032
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(KK)
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+20)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = VE
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	KM = KL & 248
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(KM)
	KN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VF = *(*int64)(unsafe.Add(a, uint32(jK+KN<<5)))
	*(*uint8)(unsafe.Add(a, uint32(v)+203)) = uint8(bT)
	*(*uint16)(unsafe.Add(a, uint32(v)+201)) = uint16(bT)
	*(*int64)(unsafe.Add(a, uint32(v)+192)) = VF
	te = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+200)) = uint8(te)
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if KO != te {
		goto kq
	}
kr:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	KW = *(*int32)(unsafe.Add(a, uint32(fe)+32))
	if uint32(KW) <= 23 {
		goto ks
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if ff == 0 {
		goto ct
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	kt = (0-ks)&7 + ks
	ku = kt + 24
	KY = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	if base.B2i32(uint32(KY) < uint32(ku))|base.B2i32(uint32(ku) < uint32(ks)) != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = ku
	if kt != 0 {
		kE = kt
		goto cq
	}
ct:
	m.StepsLeft = b - 1
	KZ = Fn2611(m, fe, 24)
	a = m.M
	b = m.StepsLeft
	kv = KZ
kt:
	if kv != 0 {
		kE = kv
		goto cq
	}
	K0 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	K1 = 1
	*(*uint8)(unsafe.Add(a, uint32(K0)+73)) = uint8(K1)
	q = bT
	goto a
ko:
	m.StepsLeft = b - 1
	KF = Fn2612(m, fc, 24)
	a = m.M
	b = m.StepsLeft
	kr = KF
	goto kp
kq:
	KP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	KQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	KR = *(*int32)(unsafe.Add(a, uint32(tf)+160))
	KS = *(*int32)(unsafe.Add(a, uint32(tf)+20))
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+24))
	KU = *(*int32)(unsafe.Add(a, uint32(v)+200))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = KU
	VG = *(*int64)(unsafe.Add(a, uint32(v)+192))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = VG
	m.StepsLeft = b - 1
	KV = Fn3150(m, KQ, KP, D, 1, KR, KT, v+8)
	a = m.M
	b = m.StepsLeft
	if KV == 0 {
		q = bT
		goto a
	}
	goto kr
ks:
	m.StepsLeft = b - 1
	KX = Fn2612(m, fe, 24)
	a = m.M
	b = m.StepsLeft
	kv = KX
	goto kt
j3:
	m.StepsLeft = b - 1
	K5 = Fn2612(m, fg, 24)
	a = m.M
	b = m.StepsLeft
	kz = K5
	goto j4
j5:
	if E != 0 {
		La = *(*int32)(unsafe.Add(a, uint32(T)+4))
		Lb = 1016
		*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(Lb)
		cw = E
		ti = K
		kF = La
		goto cp
	}
	q = 0
	goto a
j6:
	q = 0
	goto a
b5:
	th = *(*int32)(unsafe.Add(a, uint32(T)+4))
	VH = int64(*(*uint32)(unsafe.Add(a, uint32(E)+8)))
	Ll = 1014
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(Ll)
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	Ln = Lm & 248
	*(*uint8)(unsafe.Add(a, uint32(bU)+2)) = uint8(Ln)
	*(*int64)(unsafe.Add(a, uint32(bU)+4)) = base.I64_extend_i32_u(th) | VH<<32
	bV = bU
	kG = E
	kH = th
	goto aj
j7:
	m.StepsLeft = b - 1
	Lg = Fn2612(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	kD = Lg
	goto j8
b7:
	Ly = 1115
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(Ly)
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 0
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	LA = Lz & 248
	*(*uint8)(unsafe.Add(a, uint32(aQ)+2)) = uint8(LA)
	xK = base.I64_extend_i32_u(kH)
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = xK | VI<<32
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	LB = *(*int32)(unsafe.Add(a, uint32(fm)+32))
	if uint32(LB) <= 19 {
		goto ku
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if fn == 0 {
		goto cu
	}
	kM = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	kN = (0-kM)&7 + kM
	kO = kN + 20
	LD = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if base.B2i32(uint32(LD) < uint32(kO))|base.B2i32(uint32(kO) < uint32(kM)) != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = kO
	if kN != 0 {
		U = kN
		goto cv
	}
cu:
	m.StepsLeft = b - 1
	LE = Fn2611(m, fm, 20)
	a = m.M
	b = m.StepsLeft
	kP = LE
kv:
	if kP != 0 {
		U = kP
		goto cv
	}
	LF = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	LG = 1
	*(*uint8)(unsafe.Add(a, uint32(LF)+73)) = uint8(LG)
	q = 0
	goto a
j9:
	m.StepsLeft = b - 1
	Lt = Fn2612(m, fk, 24)
	a = m.M
	b = m.StepsLeft
	kL = Lt
	goto ka
cv:
	LH = 1002
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(LH)
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = xK | c7
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	LJ = LI & 248
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(LJ)
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	LK = *(*int32)(unsafe.Add(a, uint32(fo)+32))
	if uint32(LK) <= 31 {
		goto kw
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto cw
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	kR = (0-kQ)&7 + kQ
	kS = kR + 32
	LM = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if base.B2i32(uint32(LM) < uint32(kS))|base.B2i32(uint32(kS) < uint32(kQ)) != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = kS
	if kR != 0 {
		z = kR
		goto cx
	}
cw:
	m.StepsLeft = b - 1
	LN = Fn2611(m, fo, 32)
	a = m.M
	b = m.StepsLeft
	kT = LN
kx:
	if kT != 0 {
		z = kT
		goto cx
	}
	LO = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	LP = 1
	*(*uint8)(unsafe.Add(a, uint32(LO)+73)) = uint8(LP)
	q = 0
	goto a
ku:
	m.StepsLeft = b - 1
	LC = Fn2612(m, fm, 20)
	a = m.M
	b = m.StepsLeft
	kP = LC
	goto kv
cx:
	LQ = 1025
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(LQ)
	xL = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = xL
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = xL
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = z + 16
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	LS = LR & 248
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(LS)
	LT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = U + 12
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = LT
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if tj == 1026 {
		goto ky
	}
	tn = tj
kz:
	if tn == 1047 {
		goto kA
	}
kB:
	fq = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	LU = m.G0
	kV = LU - 32
	m.G0 = kV
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if to != 0 {
		goto kC
	}
	LW = *(*int32)(unsafe.Add(a, uint32(kU)+20))
	if LW == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(kU)+16))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+8)))
	kW = int32(base.Ui32(int32(2107560900)) >> (uint(tp) % 32))
	tq = *(*int32)(unsafe.Add(a, uint32(cz+kW<<2)))
	if tq == 0 {
		goto r
	}
	tr = 32 - tp
	if cz != 0 {
		goto kD
	}
	ts = 0
kE:
	tt = cz + ts<<2
	if tq&-2 == 2107560900 {
		goto kF
	}
kG:
	tv = -1
	tw = int32(int64(tv<<(uint(tr)%32)) ^ int64(tv))
	tx = tw & (kW + 1)
	ty = *(*int32)(unsafe.Add(a, uint32(cz+tx<<2)))
	if ty == 0 {
		goto r
	}
	kX = 2
	kY = tx
	tz = ty
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tz&-2 == 2107560900 {
		goto kI
	}
kJ:
	tB = (kX + kY) & tw
	tC = *(*int32)(unsafe.Add(a, uint32(cz+tB<<2)))
	if tC != 0 {
		kX = kX + 1
		kY = tB
		tz = tC
		goto kH
	}
r:
	L5 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+5)))
	if L5&16 != 0 {
		goto G
	}
	L6 = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+68)))
	if L6&7 == 3 {
		goto G
	}
	fr = 1
ak:
	m.G0 = kV + 32
	if fr == 0 {
		q = fq
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Mb = m.G0
	k2 = Mb - 32
	m.G0 = k2
	fs = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if to != 0 {
		goto kK
	}
	Md = *(*int32)(unsafe.Add(a, uint32(k1)+20))
	if Md == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k1)+16))
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+8)))
	k3 = int32(base.Ui32(int32(79752416)) >> (uint(tI) % 32))
	tJ = *(*int32)(unsafe.Add(a, uint32(cB+k3<<2)))
	if tJ == 0 {
		goto s
	}
	tK = 32 - tI
	if cB != 0 {
		goto kL
	}
	tL = 0
kM:
	tM = cB + tL<<2
	if tJ&-2 == 79752416 {
		goto kN
	}
kO:
	tO = -1
	tP = int32(int64(tO<<(uint(tK)%32)) ^ int64(tO))
	tQ = tP & (k3 + 1)
	tR = *(*int32)(unsafe.Add(a, uint32(cB+tQ<<2)))
	if tR == 0 {
		goto s
	}
	k4 = 2
	k5 = tQ
	tS = tR
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tS&-2 == 79752416 {
		goto kQ
	}
kR:
	tU = (k4 + k5) & tP
	tV = *(*int32)(unsafe.Add(a, uint32(cB+tU<<2)))
	if tV != 0 {
		k4 = k4 + 1
		k5 = tU
		tS = tV
		goto kP
	}
s:
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+5)))
	if Mj&16 != 0 {
		goto al
	}
	ft = 1
am:
	m.G0 = k2 + 32
	if ft == 0 {
		q = fq
		goto a
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t1 = *(*int32)(unsafe.Add(a, uint32(Mm)+96))
	Mn = 7
	k8 = 0
	Mo = m.G0
	cC = Mo - 16
	m.G0 = cC
	m.StepsLeft = b - 1
	Mp = Fn2617(m, l0, t1)
	a = m.M
	b = m.StepsLeft
	if Mp == k8 {
		bu = k8
		goto an
	}
	m.StepsLeft = b - 1
	Fn2678(m, cC+8, l0, t1)
	a = m.M
	b = m.StepsLeft
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+12)))
	if Mq == 0 {
		bu = k8
		goto an
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Ms = *(*int32)(unsafe.Add(a, uint32(fu)+32))
	if uint32(Ms) <= 27 {
		goto kS
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv == 0 {
		goto cy
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	la = (0-k9)&7 + k9
	lb = la + 28
	Mu = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if base.B2i32(uint32(Mu) < uint32(lb))|base.B2i32(uint32(lb) < uint32(k9)) != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = lb
	if la != 0 {
		ap = la
		goto cz
	}
cy:
	m.StepsLeft = b - 1
	Mv = Fn2611(m, fu, 28)
	a = m.M
	b = m.StepsLeft
	lc = Mv
kT:
	if lc != 0 {
		ap = lc
		goto cz
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Mx = 1
	*(*uint8)(unsafe.Add(a, uint32(Mw)+73)) = uint8(Mx)
	bu = 0
an:
	m.G0 = cC + 16
	if bu == 0 {
		q = fq
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(L)+20))
	MB = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = MB
	MC = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	*(*int32)(unsafe.Add(a, uint32(MC))) = bu
	*(*int32)(unsafe.Add(a, uint32(cD)+20)) = bu + 12
	MD = *(*int32)(unsafe.Add(a, uint32(cD)+24))
	t2 = 1
	*(*int32)(unsafe.Add(a, uint32(cD)+24)) = MD + t2
	ME = *(*int32)(unsafe.Add(a, uint32(bq)))
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(ME)+164)))
	if MF == t2 {
		goto kU
	}
kV:
	t3 = 0
	m.StepsLeft = b - 1
	MJ = Fn2722(m, l0, t3)
	a = m.M
	b = m.StepsLeft
	if MJ == t3 {
		q = fq
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+164)))
	if MK != 1 {
		fw = cE
		goto ao
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(t4)+4)))
	if ML&4 == 0 {
		fw = cE
		goto ao
	}
	MM = int32(*(*uint16)(unsafe.Add(a, uint32(t4)+68)))
	if MM&7 != 1 {
		fw = cE
		goto ao
	}
	MN = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+164)) = uint8(MN)
	MO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fw = MO
ao:
	MP = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+64))
	t5 = *(*int32)(unsafe.Add(a, uint32(aG)+124))
	MR = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if t5 == MR {
		goto kW
	}
	t6 = t5
kX:
	MU = *(*int32)(unsafe.Add(a, uint32(aG)+120))
	*(*int32)(unsafe.Add(a, uint32(MU+t6<<2))) = MQ
	MV = *(*int32)(unsafe.Add(a, uint32(aG)+124))
	*(*int32)(unsafe.Add(a, uint32(aG)+124)) = MV + 1
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	MW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t7 = *(*int32)(unsafe.Add(a, uint32(MW)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+4))
	if t8&4096 != 0 {
		goto kY
	}
	t9 = t8
kZ:
	if t9&2048 != 0 {
		goto k0
	}
k1:
	ua = 1
k2:
	if ua != 0 {
		goto k3
	}
	ub = 0
k4:
	q = ub
	goto a
kw:
	m.StepsLeft = b - 1
	LL = Fn2612(m, fo, 32)
	a = m.M
	b = m.StepsLeft
	kT = LL
	goto kx
ky:
	tk = U
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+24))
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(tl))))
	if tm == 1026 {
		tk = tl
		goto k5
	}
	tn = tm
	goto kz
kA:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 1
	goto kB
k6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
G:
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+92)))
	if L9 == 0 {
		goto k6
	}
	tE = kV + 4
	tF = cx + 60
	tG = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, tE, tF, tG)
	a = m.M
	b = m.StepsLeft
	tH = 0
	m.StepsLeft = b - 1
	k0 = Fn2726(m, tF, cx, tE, tG, 3, -1, tH)
	a = m.M
	b = m.StepsLeft
	if k0 == tH {
		fr = k0
		goto ak
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = Ma | 131072
	fr = k0
	goto ak
kC:
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+6)))
	if LV&2 != 0 {
		goto G
	}
	fr = 1
	goto ak
kD:
	ts = int32(1) << (uint(tr) % 32)
	goto kE
cA:
	tD = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	if tD == 0 {
		goto r
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	L0 = *(*int32)(unsafe.Add(a, uint32(LZ+tD<<3-8)))
	L4 = *(*int32)(unsafe.Add(a, uint32(cx)+160))
	if uint32(L4) <= uint32(L0) {
		goto G
	}
	goto r
kF:
	tu = tt + kW*84
	LX = *(*int32)(unsafe.Add(a, uint32(tu)))
	if LX == 536871021 {
		kZ = tu
		goto cA
	}
	goto kG
kI:
	tA = tt + kY*84
	LY = *(*int32)(unsafe.Add(a, uint32(tA)))
	if LY == 536871021 {
		kZ = tA
		goto cA
	}
	goto kJ
k7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+92)))
	if Mk == 0 {
		goto k7
	}
	tX = k2 + 4
	tY = cA + 60
	tZ = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, tX, tY, tZ)
	a = m.M
	b = m.StepsLeft
	t0 = 0
	m.StepsLeft = b - 1
	k7 = Fn2726(m, tY, cA, tX, tZ, 3, -1, t0)
	a = m.M
	b = m.StepsLeft
	if k7 == t0 {
		ft = k7
		goto am
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = Ml | 536870912
	ft = k7
	goto am
kK:
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+7)))
	if Mc&32 != 0 {
		goto al
	}
	ft = 1
	goto am
kL:
	tL = int32(1) << (uint(tK) % 32)
	goto kM
cB:
	tW = *(*int32)(unsafe.Add(a, uint32(k6)+12))
	if tW == 0 {
		goto s
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg+tW<<3-8)))
	Mi = *(*int32)(unsafe.Add(a, uint32(cA)+160))
	if uint32(Mi) <= uint32(Mh) {
		goto al
	}
	goto s
kN:
	tN = tM + k3*84
	Me = *(*int32)(unsafe.Add(a, uint32(tN)))
	if Me == 536871017 {
		k6 = tN
		goto cB
	}
	goto kO
kQ:
	tT = tM + k5*84
	Mf = *(*int32)(unsafe.Add(a, uint32(tT)))
	if Mf == 536871017 {
		k6 = tT
		goto cB
	}
	goto kR
cz:
	My = 1077
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(My)
	Mz = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	MA = Mz & 248
	*(*uint8)(unsafe.Add(a, uint32(ap)+2)) = uint8(MA)
	VJ = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*uint8)(unsafe.Add(a, uint32(ap)+24)) = uint8(Mn)
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = Mr
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = VJ
	bu = ap
	goto an
kS:
	m.StepsLeft = b - 1
	Mt = Fn2612(m, fu, 28)
	a = m.M
	b = m.StepsLeft
	lc = Mt
	goto kT
kU:
	MG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = MG | 262144
	MH = int32(*(*uint16)(unsafe.Add(a, uint32(l)+68)))
	MI = MH | 8
	*(*uint16)(unsafe.Add(a, uint32(l)+68)) = uint16(MI)
	goto kV
kW:
	m.StepsLeft = b - 1
	MS = Fn2724(m, aG+116)
	a = m.M
	b = m.StepsLeft
	if MS != 0 {
		MT = *(*int32)(unsafe.Add(a, uint32(aG)+124))
		t6 = MT
		goto kX
	}
	ua = 0
	goto k2
kY:
	MX = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = MX | 4096
	MY = *(*int32)(unsafe.Add(a, uint32(t7)+4))
	t9 = MY
	goto kZ
k0:
	MZ = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = MZ | 2048
	goto k1
k3:
	ub = L
	goto k4
iU:
	m.StepsLeft = b - 1
	Fn1062(m, uc)
	a = m.M
	b = m.StepsLeft
	goto iV
iW:
	fy = *(*int32)(unsafe.Add(a, uint32(f)+108))
	M0 = *(*int32)(unsafe.Add(a, uint32(fy)+420))
	M1 = *(*int32)(unsafe.Add(a, uint32(fy)+424))
	*(*int32)(unsafe.Add(a, uint32(M0+M1<<2))) = ud
	M2 = *(*int32)(unsafe.Add(a, uint32(fy)+424))
	*(*int32)(unsafe.Add(a, uint32(fy)+424)) = M2 + 1
	goto iX
iY:
	fz = *(*int32)(unsafe.Add(a, uint32(f)+100))
	M3 = *(*int32)(unsafe.Add(a, uint32(fz)+420))
	M4 = *(*int32)(unsafe.Add(a, uint32(fz)+424))
	*(*int32)(unsafe.Add(a, uint32(M3+M4<<2))) = ue
	M5 = *(*int32)(unsafe.Add(a, uint32(fz)+424))
	*(*int32)(unsafe.Add(a, uint32(fz)+424)) = M5 + 1
	goto iZ
i0:
	uf = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if uf != 0 {
		goto k8
	}
k9:
	ug = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if ug != 0 {
		goto la
	}
lb:
	Nd = *(*int32)(unsafe.Add(a, uint32(f)+60))
	Ne = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(Nd))) = Ne
	goto i1
k8:
	fA = *(*int32)(unsafe.Add(a, uint32(f)+76))
	M7 = *(*int32)(unsafe.Add(a, uint32(fA)+700))
	M8 = *(*int32)(unsafe.Add(a, uint32(fA)+704))
	*(*int32)(unsafe.Add(a, uint32(M7+M8<<2))) = uf
	M9 = *(*int32)(unsafe.Add(a, uint32(fA)+704))
	*(*int32)(unsafe.Add(a, uint32(fA)+704)) = M9 + 1
	goto k9
la:
	fB = *(*int32)(unsafe.Add(a, uint32(f)+68))
	Na = *(*int32)(unsafe.Add(a, uint32(fB)+140))
	Nb = *(*int32)(unsafe.Add(a, uint32(fB)+144))
	*(*int32)(unsafe.Add(a, uint32(Na+Nb<<2))) = ug
	Nc = *(*int32)(unsafe.Add(a, uint32(fB)+144))
	*(*int32)(unsafe.Add(a, uint32(fB)+144)) = Nc + 1
	goto lb
i2:
	uh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if uh != 0 {
		goto lc
	}
ld:
	ui = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ui != 0 {
		goto le
	}
lf:
	Nm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Nn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(Nm))) = Nn
	goto i3
lc:
	fC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	Ng = *(*int32)(unsafe.Add(a, uint32(fC)+700))
	Nh = *(*int32)(unsafe.Add(a, uint32(fC)+704))
	*(*int32)(unsafe.Add(a, uint32(Ng+Nh<<2))) = uh
	Ni = *(*int32)(unsafe.Add(a, uint32(fC)+704))
	*(*int32)(unsafe.Add(a, uint32(fC)+704)) = Ni + 1
	goto ld
le:
	fD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Nj = *(*int32)(unsafe.Add(a, uint32(fD)+140))
	Nk = *(*int32)(unsafe.Add(a, uint32(fD)+144))
	*(*int32)(unsafe.Add(a, uint32(Nj+Nk<<2))) = ui
	Nl = *(*int32)(unsafe.Add(a, uint32(fD)+144))
	*(*int32)(unsafe.Add(a, uint32(fD)+144)) = Nl + 1
	goto lf
bE:
	Nz = 1104
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(Nz)
	NA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	NB = NA & 248
	*(*uint8)(unsafe.Add(a, uint32(aq)+2)) = uint8(NB)
	VK = *(*int64)(unsafe.Add(a, uint32(bW)+4))
	*(*uint8)(unsafe.Add(a, uint32(aq)+24)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = VK
	cF = aq
	goto ia
h8:
	m.StepsLeft = b - 1
	Nu = Fn2612(m, fF, 28)
	a = m.M
	b = m.StepsLeft
	lg = Nu
	goto h9
eh:
	b4 = 150
	goto l
lg:
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = hy
	ar = hy
	uj = 1
	fH = 536870971
	goto ek
ei:
	if ae != 536870971 {
		goto ej
	}
	if co != 5 {
		goto lh
	}
	NF = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if NF == 0 {
		goto lg
	}
	b4 = 212
	goto l
lh:
	b4 = 155
	goto l
el:
	uk = 0
	NG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(dr+NG<<5))))
	if base.B2i32(fH == uk)|base.B2i32(NH == 12) != 0 {
		fJ = uk
		goto S
	}
	cG = 0
	NI = m.G0
	t = NI - 128
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cG
	*(*uint8)(unsafe.Add(a, uint32(t)+124)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(t)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 25954156
	NJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = NJ
	lh = t + 36
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = lh
	if ar == 4 {
		goto li
	}
	m.StepsLeft = b - 1
	NL = Fn1158(m, t+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if NL == 0 {
		bX = cG
		goto H
	}
lj:
	NM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	NN = Fn3185(m, NM+240, t+12, fH)
	a = m.M
	b = m.StepsLeft
	if NN == 0 {
		bX = cG
		goto H
	}
	ul = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+124)))
	if ul == fI {
		bX = 536871024
		goto H
	}
	um = ul - fI
	NO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	un = NO + 240
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	up = *(*int32)(unsafe.Add(a, uint32(t)+24))
	NP = *(*int32)(unsafe.Add(a, uint32(t)+116))
	if NP == 1 {
		goto lk
	}
	m.StepsLeft = b - 1
	NR = Fn3179(m, un, uo, up+fI<<1, um)
	a = m.M
	b = m.StepsLeft
	uq = NR
ll:
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+124)))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = NS
	bX = uq
H:
	NT = *(*int32)(unsafe.Add(a, uint32(t)+116))
	switch NT - 1 {
	case 0:
		goto lm
	case 1:
		goto ln
	default:
	}
ap:
	m.G0 = t + 128
	if bX == 0 {
		goto b
	}
	fJ = bX
	goto S
li:
	m.StepsLeft = b - 1
	NK = Fn1158(m, t+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if NK != 0 {
		goto lj
	}
	bX = cG
	goto H
lk:
	m.StepsLeft = b - 1
	NQ = Fn3173(m, un, uo, fI+up, um)
	a = m.M
	b = m.StepsLeft
	uq = NQ
	goto ll
cC:
	m.StepsLeft = b - 1
	Fn1062(m, ut)
	a = m.M
	b = m.StepsLeft
	goto ap
ln:
	us = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if us == lh {
		goto ap
	}
	ut = us
	goto cC
lm:
	ur = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ur != lh {
		ut = ur
		goto cC
	}
	goto ap
em:
	uu = fH
	goto en
d:
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if TA != 0 {
		goto lo
	}
lp:
	if aV == 0 {
		goto b
	}
	goto y
eo:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	N9 = *(*int32)(unsafe.Add(a, uint32(uy)+12))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, N9, 133, fL)
	a = m.M
	b = m.StepsLeft
	uA = 0
	goto eq
er:
	aV = 0
	goto d
cD:
	if aS == 0 {
		goto lq
	}
	if uint32(ar-5) < 6 {
		goto cE
	}
	uE = 0
	switch ar {
	case 0:
		goto cE
	default:
	case 3:
		ls = uE
		fO = 1
		goto aq
	case 4:
		goto lr
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Of = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VL = *(*int64)(unsafe.Add(a, uint32(l0+Of<<5+628)))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Og = *(*int32)(unsafe.Add(a, uint32(fM)+32))
	if uint32(Og) <= 27 {
		goto ls
	}
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	if fN == 0 {
		goto cF
	}
	ln = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	lo = (0-ln)&7 + ln
	lp = lo + 28
	Oi = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	if base.B2i32(uint32(Oi) < uint32(lp))|base.B2i32(uint32(lp) < uint32(ln)) != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = lp
	if lo != 0 {
		aR = lo
		goto cG
	}
cF:
	m.StepsLeft = b - 1
	Oj = Fn2611(m, fM, 28)
	a = m.M
	b = m.StepsLeft
	lq = Oj
lt:
	if lq != 0 {
		aR = lq
		goto cG
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Ol = 1
	*(*uint8)(unsafe.Add(a, uint32(Ok)+73)) = uint8(Ol)
	aS = 0
	goto cD
cG:
	Om = 1047
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(Om)
	uC = base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272)) >> (uint(base.I64_extend_i32_u(uB<<3)) % 64)))
	*(*uint8)(unsafe.Add(a, uint32(aR)+24)) = uint8(uC)
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = lr
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR)+4)) = VL
	On = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	Oo = On & 248
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(Oo)
	uD = base.B2i32(ar == 6) | base.B2i32(ar == 8)
	m.StepsLeft = b - 1
	Op = Fn2683(m, l0, aR, lm, lr, uD, fJ, uC&255, uD, base.B2i32(uint32(ar-7) < 2), lr)
	a = m.M
	b = m.StepsLeft
	aS = Op
	goto cD
ls:
	m.StepsLeft = b - 1
	Oh = Fn2612(m, fM, 28)
	a = m.M
	b = m.StepsLeft
	lq = Oh
	goto lt
lq:
	aV = 0
	goto d
aq:
	nk = 0
	Oq = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if Oq != 1032 {
		c9 = nk
		goto I
	}
	if ae == 536871105 {
		goto lu
	}
	Or = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xN = *(*int64)(unsafe.Add(a, uint32(aB+Or<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = xN
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = xN
	uG = 0
	if R != 0 {
		goto lv
	}
	fP = 1
lw:
	uH = c + 120
	bv = 0
	Os = m.G0
	s = Os - 80
	m.G0 = s
	Ot = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(Ot)+20))
	m.StepsLeft = b - 1
	Fn2725(m, s+32, lt, ae)
	a = m.M
	b = m.StepsLeft
	fQ = 17
	switch ar - 3 {
	case 0:
		goto lx
	case 1:
		goto ly
	case 2, 3, 4, 5:
		goto lz
	default:
	case 8:
		cH = 1
		fR = bv
		fS = bv
		fT = fQ
		fU = bv
		goto J
	case 9:
		goto lA
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
lr:
	ls = uE
	fO = 2
	goto aq
cE:
	ls = 1
	fO = 0
	goto aq
I:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = c9
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = c9
	w0 = 0
	w1 = c + 104
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if w2 != 1099 {
		goto lB
	}
	SR = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if SR != 0 {
		goto ar
	}
cH:
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	ST = SS | 2
	*(*uint8)(unsafe.Add(a, uint32(aS)+2)) = uint8(ST)
ar:
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(w1)+4)))
	if SU != 0 {
		goto lC
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	SZ = *(*int32)(unsafe.Add(a, uint32(gw)+32))
	if uint32(SZ) <= 35 {
		goto lD
	}
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	if gx == 0 {
		goto as
	}
	mG = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	mH = (0-mG)&7 + mG
	mI = mH + 36
	S1 = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	if base.B2i32(uint32(S1) < uint32(mI))|base.B2i32(uint32(mI) < uint32(mG)) != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = mI
	if mH == 0 {
		goto as
	}
	H = mH
	gy = 0
at:
	VT = int64(*(*uint32)(unsafe.Add(a, uint32(K)+4)))
	VU = int64(*(*uint32)(unsafe.Add(a, uint32(aS)+8)))
	S3 = 1102
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(S3)
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = gy
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = fO
	*(*uint8)(unsafe.Add(a, uint32(H)+24)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	S4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	S5 = S4 & 248
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(S5)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = VT | VU<<32
	cU = H
lE:
	if cU == 0 {
		aV = w0
		goto d
	}
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if S8 != 0 {
		goto lF
	}
	gD = cU
lG:
	Tx = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Tx
	Ty = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(Ty))) = gD
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = gD + 12
	w7 = 1
	Tz = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = Tz + w7
	aV = w7
	goto d
lu:
	uF = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, i1, 155, uF)
	a = m.M
	b = m.StepsLeft
	aV = uF
	goto d
lv:
	fP = 2
	goto lw
lH:
	if fV == 0 {
		aV = uG
		goto d
	}
	if R != 0 {
		c9 = nk
		goto I
	}
	if ls == 0 {
		goto lI
	}
	SO = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = SO + 1
	c9 = nk
	goto I
J:
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(s)+56)))
	if Ou == 1 {
		goto lJ
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if Ow == 0 {
		goto au
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(s)+44))
	Oy = *(*int32)(unsafe.Add(a, uint32(Ox)))
	if uint32(Oy) < 2 {
		goto au
	}
lK:
	uP = *(*int32)(unsafe.Add(a, uint32(s)+32))
	Oz = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if uP != 0 {
		goto lL
	}
	bY = Oz
lM:
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+14)))
	if fR&base.B2i32(uQ == 3)|fU&base.B2i32(uQ == 4) == 0 {
		goto cI
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+15)))
	if fP != OA {
		goto cI
	}
	uR = 5
	*(*uint8)(unsafe.Add(a, uint32(bY)+14)) = uint8(uR)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(uR)
	fV = 1
av:
	m.G0 = s + 80
	goto lH
cJ:
	cH = uO
	fR = bv
	fS = uM
	fT = uN
	fU = bv
	goto J
lA:
	uM = 1
	uN = fQ
	uO = 5
	goto cJ
ly:
	uL = 1
	cH = 4
	fR = uL
	fS = uL
	fT = fQ
	fU = bv
	goto J
lx:
	uK = 1
	cH = 3
	fR = bv
	fS = uK
	fT = fQ
	fU = uK
	goto J
lz:
	uI = 1
	if fP == uI {
		goto lN
	}
	uJ = 17
lO:
	uM = uI
	uN = uJ
	uO = 2
	goto cJ
lN:
	uJ = 19
	goto lO
au:
	uS = 0
	OD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	OE = *(*int32)(unsafe.Add(a, uint32(uH)))
	m.StepsLeft = b - 1
	OF = Fn2726(m, lt, OD, s+32, ae, fT, OE, fS)
	a = m.M
	b = m.StepsLeft
	if OF == uS {
		fV = uS
		goto av
	}
	m.StepsLeft = b - 1
	Fn2618(m, s+8, lt, ae)
	a = m.M
	b = m.StepsLeft
	uT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	OG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uT != 0 {
		goto lP
	}
	lu = OG
lQ:
	*(*uint8)(unsafe.Add(a, uint32(lu)+15)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint32(lu)+14)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(cH)
	fV = 1
	goto av
lJ:
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(s)+57)))
	if Ov != 0 {
		goto lK
	}
	goto au
cI:
	OB = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	OC = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+12)))
	VM = *(*int64)(unsafe.Add(a, uint32(uH)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = VM
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = ae
	*(*uint8)(unsafe.Add(a, uint32(s)+75)) = uint8(OC)
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = OB
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = 35
	m.StepsLeft = b - 1
	Fn2731(m, l0, s+76, s+75, s+8, s+68, s - -64, s+60)
	a = m.M
	b = m.StepsLeft
	fV = 0
	goto av
lL:
	bY = uP
	goto lM
lP:
	lu = uT
	goto lQ
lI:
	OH = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = OH + 1
	OI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VN = int64(*(*uint32)(unsafe.Add(a, uint32(aB+OI<<5)+4)))
	xO = VN<<32 | xF
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = xO
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = xO
	w = 0
	OJ = m.G0
	h = OJ - 336
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 25954156
	lv = h + 56
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = lv
	OK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = h + 32
	m.StepsLeft = b - 1
	OM = Fn3185(m, OL+240, V, ae)
	a = m.M
	b = m.StepsLeft
	if OM == w {
		be = w
		goto j
	}
	if fO == 1 {
		goto lR
	}
	as = 8457218
lS:
	uU = h + 36
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ON = *(*int32)(unsafe.Add(a, uint32(V)+104))
	if ON == 1 {
		goto lT
	}
	OV = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(OV-bZ) <= 6 {
		goto lU
	}
	uX = bZ
lV:
	uY = uX + 7
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = uY
	if uint32(bZ) <= uint32(uY) {
		goto lW
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
lX:
	if be == 0 {
		aV = uG
		goto d
	}
	c9 = base.I64_extend_i32_u(be) | 4294967296
	goto I
lY:
	SM = m.G0
	gt = SM - 16
	m.G0 = gt
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = vJ
	*(*int32)(unsafe.Add(a, uint32(gt))) = bz
	m.StepsLeft = b - 1
	SN = Fn10873(m, 8584077, gt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = SN
	base.Wasm_trap_unreachable()
	for {
	}
j:
	SL = *(*int32)(unsafe.Add(a, uint32(h)+136))
	switch SL - 1 {
	case 0:
		goto lZ
	case 1:
		goto l0
	default:
	}
aw:
	m.G0 = h + 336
	goto lX
lR:
	as = 8457673
	goto lS
K:
	if fW == 0 {
		be = w
		goto j
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+144)))
	if u1 != fX {
		goto l1
	}
	lx = 536871024
l2:
	u6 = l0 + 628
	Pa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xP = *(*int64)(unsafe.Add(a, uint32(u6+Pa<<5)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = xP
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = xP
	u7 = 0
	m.StepsLeft = b - 1
	Pb = Fn2682(m, l0, lx, 18, h+16, u7)
	a = m.M
	b = m.StepsLeft
	if Pb == u7 {
		be = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	g5 = *(*int64)(unsafe.Add(a, uint32(c+112)))
	Pc = *(*int32)(unsafe.Add(a, uint32(l0)))
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)+4))
	m.StepsLeft = b - 1
	Pe = m.T0[Pd].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(Pe)+20)))
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Pg = *(*int32)(unsafe.Add(a, uint32(fY)+32))
	if uint32(Pg) <= 27 {
		goto l3
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if fZ == 0 {
		goto cK
	}
	ly = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	lz = (0-ly)&7 + ly
	lA = lz + 28
	Pi = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	if base.B2i32(uint32(Pi) < uint32(lA))|base.B2i32(uint32(lA) < uint32(ly)) != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = lA
	if lz != 0 {
		W = lz
		goto cL
	}
cK:
	m.StepsLeft = b - 1
	Pj = Fn2611(m, fY, 28)
	a = m.M
	b = m.StepsLeft
	lB = Pj
l4:
	if lB != 0 {
		W = lB
		goto cL
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Pl = 1
	*(*uint8)(unsafe.Add(a, uint32(Pk)+73)) = uint8(Pl)
	be = w
	goto j
lT:
	OO = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(OO) < uint32(bZ+7) {
		goto l5
	}
	uV = bZ
l6:
	OR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	uW = uV + OR
	OS = *(*int32)(unsafe.Add(a, uint32(as)+3))
	*(*int32)(unsafe.Add(a, uint32(uW)+3)) = OS
	OT = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = OT
	OU = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = OU + 7
	fW = 1
	goto K
l5:
	m.StepsLeft = b - 1
	OP = Fn1105(m, uU, 7)
	a = m.M
	b = m.StepsLeft
	if OP != 0 {
		OQ = *(*int32)(unsafe.Add(a, uint32(V)+16))
		uV = OQ
		goto l6
	}
	fW = 0
	goto K
lU:
	m.StepsLeft = b - 1
	OW = Fn1106(m, uU, 7)
	a = m.M
	b = m.StepsLeft
	if OW != 0 {
		OX = *(*int32)(unsafe.Add(a, uint32(V)+16))
		uX = OX
		goto lV
	}
	fW = 0
	goto K
lW:
	uZ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if uZ != 0 {
		goto l7
	}
	u0 = 2
l8:
	bw = bZ<<1 + u0
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(OY)
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+2)) = uint16(OZ)
	O0 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+4)) = uint16(O0)
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+6)) = uint16(O1)
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+8)) = uint16(O2)
	O3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+5)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+10)) = uint16(O3)
	O4 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+6)))
	*(*uint16)(unsafe.Add(a, uint32(bw)+12)) = uint16(O4)
	fW = 1
	goto K
l7:
	u0 = uZ
	goto l8
l1:
	u2 = u1 - fX
	O5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u3 = O5 + 240
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	O6 = *(*int32)(unsafe.Add(a, uint32(h)+136))
	if O6 == 1 {
		goto l9
	}
	m.StepsLeft = b - 1
	O8 = Fn3179(m, u3, u4, u5+fX<<1, u2)
	a = m.M
	b = m.StepsLeft
	lw = O8
ma:
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+144)))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = O9
	if lw == 0 {
		be = w
		goto j
	}
	lx = lw
	goto l2
l9:
	m.StepsLeft = b - 1
	O7 = Fn3173(m, u3, u4, u5+fX, u2)
	a = m.M
	b = m.StepsLeft
	lw = O7
	goto ma
cL:
	Pm = 1047
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(Pm)
	Pn = 4
	*(*uint8)(unsafe.Add(a, uint32(W)+24)) = uint8(Pn)
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = u8
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = g5
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	Pp = Po & 248
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(Pp)
	if Pf&1 != 0 {
		goto mb
	}
	u9 = 34
mc:
	lC = base.I32_wrap_i64(g5)
	lD = 0
	m.StepsLeft = b - 1
	n = Fn2631(m, l0, W, u8, u9, lC, 1, lD, lD)
	a = m.M
	b = m.StepsLeft
	if n == lD {
		be = w
		goto j
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Pq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	Pr = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Pq&-513 | Pr&512
	va = int32(*(*uint16)(unsafe.Add(a, uint32(n)+68)))
	if va&7 == 1 {
		goto md
	}
	Py = int32(*(*uint16)(unsafe.Add(a, uint32(n)+33)))
	vf = 2
	vg = va & 6
	if vg == 4 {
		goto me
	}
	vh = 0
mf:
	if vg == 2 {
		goto mg
	}
	vi = vh
mh:
	vj = Py&-4 | vi | 1
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vj)
	Pz = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(Pz)
	vk = vj & 65527
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vk)
	PA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = PA | 1048576
	lF = vk
mi:
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+33)))
	if PB&16 != 0 {
		goto mj
	}
	lG = 0
	vl = *(*int32)(unsafe.Add(a, uint32(lE+16)))
	if vl == lG {
		lI = lG
		goto cM
	}
	lH = vl
mk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(lH+8))))
	if PC == 4 {
		goto ml
	}
	vm = *(*int32)(unsafe.Add(a, uint32(lH)+4))
	if vm != 0 {
		lH = vm
		goto mk
	}
	lI = lG
cM:
	f0 = lI | lF&-17
mm:
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(f0)
	PD = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+33)))
	if PD&32 != 0 {
		goto mn
	}
	lJ = 0
	vn = *(*int32)(unsafe.Add(a, uint32(lE+16)))
	if vn == lJ {
		lL = lJ
		goto cN
	}
	lK = vn
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(lK+8))))
	if PF == 14 {
		goto mp
	}
	vo = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	if vo != 0 {
		lK = vo
		goto mo
	}
	lL = lJ
cN:
	PG = lL | f0&65503
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(PG)
mq:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = h + 148
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = l0 + 16
	lM = l0 + 948
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	PH = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = PH
	*(*int32)(unsafe.Add(a, uint32(bx))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = at
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = lM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(at)
	PI = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = PI
	PJ = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = PJ
	PK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = PK
	*(*int64)(unsafe.Add(a, uint32(g)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = h + 280
	vp = *(*int32)(unsafe.Add(a, uint32(b1)+440))
	*(*int32)(unsafe.Add(a, uint32(b1)+440)) = vp + 1
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = at
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = vp
	lN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+4)))
	if PL&4 != 0 {
		goto mr
	}
ms:
	f1 = m.G0
	b2 = f1 + -64
	m.G0 = b2
	PW = *(*int32)(unsafe.Add(a, uint32(g)+160))
	if PW == -1 {
		goto mt
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lS = *(*int32)(unsafe.Add(a, uint32(f2)))
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+4)))
	if PY&4 != 0 {
		goto mu
	}
mv:
	Qj = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	vF = Fn3154(m, Qj+280, lS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = vF
	bc = base.B2i32(vF != 0)
k:
	m.G0 = b2 - -64
	if bc == 0 {
		ax = w
		goto e
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bx)))
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+92)))
	if Qk == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(lU)+96)) = lU + 60
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Ql = *(*int32)(unsafe.Add(a, uint32(f3)+32))
	if uint32(Ql) <= 31 {
		goto mw
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	if f4 == 0 {
		goto cO
	}
	lV = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	lW = (0-lV)&7 + lV
	lX = lW + 32
	Qn = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	if base.B2i32(uint32(Qn) < uint32(lX))|base.B2i32(uint32(lX) < uint32(lV)) != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = lX
	if lW != 0 {
		au = lW
		goto cP
	}
cO:
	m.StepsLeft = b - 1
	Qo = Fn2611(m, f3, 32)
	a = m.M
	b = m.StepsLeft
	lY = Qo
mx:
	if lY != 0 {
		au = lY
		goto cP
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Qq = 1
	*(*uint8)(unsafe.Add(a, uint32(Qp)+73)) = uint8(Qq)
	ax = w
e:
	wQ = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if wQ != h+280 {
		goto my
	}
mz:
	wR = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if wR != 0 {
		goto mA
	}
mB:
	wS = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if wS != 0 {
		goto mC
	}
mD:
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if Sr != 0 {
		goto mE
	}
mF:
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if SA != 0 {
		goto mG
	}
mH:
	SJ = *(*int32)(unsafe.Add(a, uint32(g)))
	SK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(SJ))) = SK
	be = ax
	goto j
l3:
	m.StepsLeft = b - 1
	Ph = Fn2612(m, fY, 28)
	a = m.M
	b = m.StepsLeft
	lB = Ph
	goto l4
mb:
	u9 = 50
	goto mc
md:
	Ps = int32(*(*uint16)(unsafe.Add(a, uint32(n)+33)))
	Pt = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	vb = Ps&-2 | Pt&1
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vb)
	Pu = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	vc = vb&-3 | Pu&2
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vc)
	Pv = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	vd = vc&-5 | Pv&4
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(vd)
	Pw = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+33)))
	ve = vd&-9 | Pw&8
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(ve)
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+32)))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(Px)
	lF = ve
	goto mi
me:
	vh = vf
	goto mf
mg:
	vi = vf
	goto mh
mj:
	f0 = lF | 16
	goto mm
ml:
	lI = 16
	goto cM
mn:
	PE = f0 | 32
	*(*uint16)(unsafe.Add(a, uint32(n)+33)) = uint16(PE)
	goto mq
mp:
	lL = 32
	goto cN
mI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
mJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
mr:
	PM = int32(*(*uint16)(unsafe.Add(a, uint32(lN)+68)))
	if PM&6656 != 512 {
		goto cQ
	}
	PN = *(*int32)(unsafe.Add(a, uint32(lN)+60))
	if PN == 0 {
		goto cQ
	}
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if PO != 0 {
		goto mJ
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = lO + 20
	PP = *(*int32)(unsafe.Add(a, uint32(lO)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = PP
	*(*int32)(unsafe.Add(a, uint32(lO)+20)) = h + 172
	PQ = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = lP
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = PQ
	PR = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = lP
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = PR
	vq = *(*int32)(unsafe.Add(a, uint32(b1)+444))
	vr = 1
	*(*int32)(unsafe.Add(a, uint32(b1)+444)) = vq + vr
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(vr)
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lP
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = vq
cQ:
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if PS != 0 {
		goto mI
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = lQ + 20
	PT = *(*int32)(unsafe.Add(a, uint32(lQ)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = PT
	*(*int32)(unsafe.Add(a, uint32(lQ)+20)) = h + 208
	PU = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lR
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = PU
	PV = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = lR
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = PV
	vs = *(*int32)(unsafe.Add(a, uint32(b1)+444))
	vt = 1
	*(*int32)(unsafe.Add(a, uint32(b1)+444)) = vs + vt
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(vt)
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = lR
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = vs
	goto ms
L:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
mt:
	PX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, PX, 133, b2)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto k
mu:
	PZ = int32(*(*uint16)(unsafe.Add(a, uint32(f2)+68)))
	if PZ&6656 != 512 {
		goto cR
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(f2)+60))
	if P0 == 0 {
		goto cR
	}
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if P1 == 0 {
		goto L
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if P2 == -1 {
		goto mK
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	vu = Fn2640(m, P4, lS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = vu
	if vu == 0 {
		goto mL
	}
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if P5 == 0 {
		goto L
	}
	vv = 0
	vw = f1 + -28
	vx = h + 172
	vy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P6 = *(*int32)(unsafe.Add(a, uint32(vy)+60))
	P7 = int32(*(*uint16)(unsafe.Add(a, uint32(vy)+68)))
	if P7&6144 != 0 {
		goto mM
	}
	vz = P6
mN:
	m.StepsLeft = b - 1
	Fn2725(m, vw, vx, vz)
	a = m.M
	b = m.StepsLeft
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if P8 == 0 {
		goto L
	}
	vA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P9 = *(*int32)(unsafe.Add(a, uint32(vA)+60))
	Qa = int32(*(*uint16)(unsafe.Add(a, uint32(vA)+68)))
	if Qa&6144 != 0 {
		goto mO
	}
	vB = P9
mP:
	vC = 0
	m.StepsLeft = b - 1
	Qb = Fn2726(m, vx, g, vw, vB, 5, -1, vC)
	a = m.M
	b = m.StepsLeft
	if Qb == vC {
		bc = vv
		goto k
	}
cR:
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if Qc == 0 {
		goto L
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if Qd == -1 {
		goto mQ
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(g)+68))
	Qg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)))
	m.StepsLeft = b - 1
	vD = Fn2640(m, Qf, Qh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = vD
	lT = 0
	if vD == lT {
		bc = lT
		goto k
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(g)+100))
	m.StepsLeft = b - 1
	vE = Fn3154(m, Qi+280, lS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = vE
	if vE == 0 {
		bc = lT
		goto k
	}
	goto mv
mK:
	P3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, P3, 133, f1+-48)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto k
mL:
	bc = 0
	goto k
mM:
	vz = vv
	goto mN
mO:
	vB = 0
	goto mP
mQ:
	Qe = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b2)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, Qe, 133, f1+-32)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto k
cP:
	Qr = 1096
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(Qr)
	xQ = 0
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = xQ
	*(*int64)(unsafe.Add(a, uint32(au)+12)) = xQ
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = au + 16
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	Qt = Qs & 248
	*(*uint8)(unsafe.Add(a, uint32(au)+2)) = uint8(Qt)
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = au
	b3 = lM - 860
	Qu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	av = *(*int32)(unsafe.Add(a, uint32(u6+Qu<<5)))
	by = *(*int32)(unsafe.Add(a, uint32(b3)+532))
	af = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if uint32(by) < uint32(af) {
		goto mR
	}
	m.StepsLeft = b - 1
	Fn10874(m, by, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mw:
	m.StepsLeft = b - 1
	Qm = Fn2612(m, f3, 32)
	a = m.M
	b = m.StepsLeft
	lY = Qm
	goto mx
cS:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(vJ) <= uint32(bz) {
		goto lY
	}
	QA = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	vK = lM - 948
	QB = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	vL = *(*int32)(unsafe.Add(a, uint32(QB+bz<<2)))
	m.StepsLeft = b - 1
	l8 = Fn3281(m, vK+24, bz, av, vL, av-vL, l0+1040)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto mS
	}
	vP = 1073741823
	if uint32(l8-vP) < 3221225472 {
		l9 = vP
		goto cT
	}
	vQ = 1073741823
	QC = *(*int32)(unsafe.Add(a, uint32(vK)+28))
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+52))
	vR = QD + l8
	if uint32(vQ) <= uint32(vR) {
		goto mT
	}
	vS = vR
mU:
	l9 = vS
cT:
	vT = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+72)) = uint16(vT)
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l9
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = QA + bz
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = vT
	*(*int64)(unsafe.Add(a, uint32(h)+320)) = 0
	QE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if QE != 0 {
		goto cU
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bx)))
	vU = *(*int32)(unsafe.Add(a, uint32(ga)+20))
	QF = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(QF)+4)))
	if QG&7 != 0 {
		goto cV
	}
	QH = *(*int32)(unsafe.Add(a, uint32(ga)+96))
	if vU != QH {
		goto cV
	}
	QI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)+460))
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+32))
	if QK == 0 {
		goto cU
	}
cV:
	QL = *(*int32)(unsafe.Add(a, uint32(vU)+24))
	QM = *(*int32)(unsafe.Add(a, uint32(ga)+160))
	QN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	QO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	QP = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = QP
	VO = *(*int64)(unsafe.Add(a, uint32(h)+320))
	*(*int64)(unsafe.Add(a, uint32(h))) = VO
	vV = 0
	m.StepsLeft = b - 1
	QQ = Fn3150(m, QO, QN, lx, vV, QM, QL, h)
	a = m.M
	b = m.StepsLeft
	if QQ == vV {
		ax = w
		goto e
	}
cU:
	QR = m.G0
	ag = QR - 32
	m.G0 = ag
	vW = l0 + 628
	QS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VP = *(*int64)(unsafe.Add(a, uint32(vW+QS<<5)))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	QT = *(*int32)(unsafe.Add(a, uint32(gb)+32))
	if uint32(QT) <= 23 {
		goto mV
	}
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if gc == 0 {
		goto cW
	}
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	mb = (0-ma)&7 + ma
	mc = mb + 24
	QV = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if base.B2i32(uint32(QV) < uint32(mc))|base.B2i32(uint32(mc) < uint32(ma)) != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = mc
	if mb != 0 {
		aU = mb
		goto cX
	}
cW:
	m.StepsLeft = b - 1
	QW = Fn2611(m, gb, 24)
	a = m.M
	b = m.StepsLeft
	md = QW
mW:
	if md != 0 {
		aU = md
		goto cX
	}
	QX = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	QY = 1
	*(*uint8)(unsafe.Add(a, uint32(QX)+73)) = uint8(QY)
	me = 0
cY:
	m.G0 = ag + 32
	if me == 0 {
		ax = w
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Rb = *(*int32)(unsafe.Add(a, uint32(gd)+32))
	if uint32(Rb) <= 31 {
		goto mX
	}
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	if ge == 0 {
		goto cZ
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	mg = (0-mf)&7 + mf
	mh = mg + 32
	Rd = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	if base.B2i32(uint32(Rd) < uint32(mh))|base.B2i32(uint32(mh) < uint32(mf)) != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = mh
	if mg != 0 {
		N = mg
		goto c0
	}
cZ:
	m.StepsLeft = b - 1
	Re = Fn2611(m, gd, 32)
	a = m.M
	b = m.StepsLeft
	mi = Re
mY:
	if mi != 0 {
		N = mi
		goto c0
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Rg = 1
	*(*uint8)(unsafe.Add(a, uint32(Rf)+73)) = uint8(Rg)
	ax = w
	goto e
mZ:
	m.StepsLeft = b - 1
	Fn10874(m, f8, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m0:
	m.StepsLeft = b - 1
	Fn10874(m, f5, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m1:
	m.StepsLeft = b - 1
	Fn10874(m, cK, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m2:
	m.StepsLeft = b - 1
	Fn10874(m, cJ, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mR:
	cI = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	Qv = *(*int32)(unsafe.Add(a, uint32(cI+by<<2)))
	if uint32(Qv) <= uint32(av) {
		goto m3
	}
	f6 = 0
m4:
	vG = af - 2
	if uint32(vG) <= uint32(f6) {
		goto m5
	}
	f7 = f6
	lZ = vG
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vH = 1
	vI = int32(uint32(lZ-f7)>>(uint(vH)%32)) + f7
	f8 = vI + vH
	if uint32(af) <= uint32(f8) {
		goto mZ
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cI+f8<<2)))
	Qz = base.B2i32(uint32(av) < uint32(l4))
	if uint32(av) < uint32(l4) {
		goto m7
	}
	l5 = lZ
m8:
	if uint32(av) < uint32(l4) {
		goto m9
	}
	f9 = f8
na:
	if uint32(f9) < uint32(l5) {
		f7 = f9
		lZ = l5
		goto m6
	}
	l6 = f9
nb:
	*(*int32)(unsafe.Add(a, uint32(b3)+532)) = l6
	l7 = l6
c1:
	bz = l7
	goto cS
m3:
	cJ = by + 1
	if uint32(af) <= uint32(cJ) {
		goto m2
	}
	Qw = *(*int32)(unsafe.Add(a, uint32(cI+cJ<<2)))
	if uint32(av) < uint32(Qw) {
		goto nc
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+532)) = cJ
	cK = by + 2
	if uint32(af) <= uint32(cK) {
		goto m1
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(cI+cK<<2)))
	if uint32(av) < uint32(Qx) {
		l7 = cJ
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+532)) = cK
	f5 = by + 3
	if uint32(af) <= uint32(f5) {
		goto m0
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(cI+f5<<2)))
	if uint32(av) < uint32(Qy) {
		l7 = cK
		goto c1
	}
	f6 = f5
	goto m4
nc:
	bz = by
	goto cS
m5:
	l6 = f6
	goto nb
m7:
	l5 = vI
	goto m8
m9:
	f9 = f7
	goto na
mS:
	vM = 1073741823
	vN = l8 + 1
	if uint32(vM) <= uint32(vN) {
		goto nd
	}
	vO = vN
ne:
	l9 = vO
	goto cT
nd:
	vO = vM
	goto ne
mT:
	vS = vQ
	goto mU
cX:
	QZ = 1032
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(QZ)
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+20)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cL
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = VP
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	Q1 = Q0 & 248
	*(*uint8)(unsafe.Add(a, uint32(aU)+2)) = uint8(Q1)
	Q2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	VQ = *(*int64)(unsafe.Add(a, uint32(vW+Q2<<5)))
	*(*uint8)(unsafe.Add(a, uint32(ag)+27)) = uint8(cL)
	*(*uint16)(unsafe.Add(a, uint32(ag)+25)) = uint16(cL)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = VQ
	vX = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+24)) = uint8(vX)
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Q3 != vX {
		goto nf
	}
ng:
	me = aU
	goto cY
mV:
	m.StepsLeft = b - 1
	QU = Fn2612(m, gb, 24)
	a = m.M
	b = m.StepsLeft
	md = QU
	goto mW
nf:
	Q4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q6 = *(*int32)(unsafe.Add(a, uint32(vY)+160))
	Q7 = *(*int32)(unsafe.Add(a, uint32(vY)+20))
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+24))
	Q9 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = Q9
	VR = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(ag))) = VR
	m.StepsLeft = b - 1
	Ra = Fn3150(m, Q5, Q4, ae, 1, Q6, Q8, ag)
	a = m.M
	b = m.StepsLeft
	if Ra == 0 {
		me = cL
		goto cY
	}
	goto ng
c0:
	Rh = 1025
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(Rh)
	xR = 0
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = xR
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = xR
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = N + 16
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	Rj = Ri & 248
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(Rj)
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	Rk = m.G0
	mk = Rk - 32
	m.G0 = mk
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if vZ != 0 {
		goto nh
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(mj)+20))
	if Rm == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(mj)+16))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+8)))
	ml = int32(base.Ui32(int32(2107560900)) >> (uint(v0) % 32))
	v1 = *(*int32)(unsafe.Add(a, uint32(cO+ml<<2)))
	if v1 == 0 {
		goto t
	}
	v2 = 32 - v0
	if cO != 0 {
		goto ni
	}
	v3 = 0
nj:
	v4 = cO + v3<<2
	if v1&-2 == 2107560900 {
		goto nk
	}
nl:
	v6 = -1
	v7 = int32(int64(v6<<(uint(v2)%32)) ^ int64(v6))
	v8 = v7 & (ml + 1)
	v9 = *(*int32)(unsafe.Add(a, uint32(cO+v8<<2)))
	if v9 == 0 {
		goto t
	}
	mm = 2
	mn = v8
	wa = v9
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wa&-2 == 2107560900 {
		goto nn
	}
no:
	wc = (mm + mn) & v7
	wd = *(*int32)(unsafe.Add(a, uint32(cO+wc<<2)))
	if wd != 0 {
		mm = mm + 1
		mn = wc
		wa = wd
		goto nm
	}
t:
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+5)))
	if Rs&16 != 0 {
		goto M
	}
	Rt = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+68)))
	if Rt&7 == 3 {
		goto M
	}
	gf = 1
ax:
	m.G0 = mk + 32
	if gf == 0 {
		ax = w
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Rw = m.G0
	mr = Rw - 32
	m.G0 = mr
	gg = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if vZ != 0 {
		goto np
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(mq)+20))
	if Ry == 0 {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(mq)+16))
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+8)))
	ms = int32(base.Ui32(int32(79752416)) >> (uint(wj) % 32))
	wk = *(*int32)(unsafe.Add(a, uint32(cQ+ms<<2)))
	if wk == 0 {
		goto u
	}
	wl = 32 - wj
	if cQ != 0 {
		goto nq
	}
	wm = 0
nr:
	wn = cQ + wm<<2
	if wk&-2 == 79752416 {
		goto ns
	}
nt:
	wp = -1
	wq = int32(int64(wp<<(uint(wl)%32)) ^ int64(wp))
	wr = wq & (ms + 1)
	ws = *(*int32)(unsafe.Add(a, uint32(cQ+wr<<2)))
	if ws == 0 {
		goto u
	}
	mt = 2
	mu = wr
	wt = ws
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wt&-2 == 79752416 {
		goto nv
	}
nw:
	wv = (mt + mu) & wq
	ww = *(*int32)(unsafe.Add(a, uint32(cQ+wv<<2)))
	if ww != 0 {
		mt = mt + 1
		mu = wv
		wt = ww
		goto nu
	}
u:
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+5)))
	if RE&16 != 0 {
		goto ay
	}
	gh = 1
az:
	m.G0 = mr + 32
	if gh == 0 {
		ax = w
		goto e
	}
	RH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wC = *(*int32)(unsafe.Add(a, uint32(RH)+96))
	RI = 7
	mx = 0
	RJ = m.G0
	cR = RJ - 16
	m.G0 = cR
	m.StepsLeft = b - 1
	RK = Fn2617(m, l0, wC)
	a = m.M
	b = m.StepsLeft
	if RK == mx {
		bd = mx
		goto aA
	}
	m.StepsLeft = b - 1
	Fn2678(m, cR+8, l0, wC)
	a = m.M
	b = m.StepsLeft
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+12)))
	if RL == 0 {
		bd = mx
		goto aA
	}
	RM = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	RN = *(*int32)(unsafe.Add(a, uint32(gi)+32))
	if uint32(RN) <= 27 {
		goto nx
	}
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	if gj == 0 {
		goto c2
	}
	my = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	mz = (0-my)&7 + my
	mA = mz + 28
	RP = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	if base.B2i32(uint32(RP) < uint32(mA))|base.B2i32(uint32(mA) < uint32(my)) != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = mA
	if mz != 0 {
		aw = mz
		goto c3
	}
c2:
	m.StepsLeft = b - 1
	RQ = Fn2611(m, gi, 28)
	a = m.M
	b = m.StepsLeft
	mB = RQ
ny:
	if mB != 0 {
		aw = mB
		goto c3
	}
	RR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	RS = 1
	*(*uint8)(unsafe.Add(a, uint32(RR)+73)) = uint8(RS)
	bd = 0
aA:
	m.G0 = cR + 16
	if bd == 0 {
		ax = w
		goto e
	}
	RW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = RW
	wD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = wD
	cS = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = wD
	RX = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	*(*int32)(unsafe.Add(a, uint32(RX))) = bd
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = bd + 12
	RY = *(*int32)(unsafe.Add(a, uint32(cS)+24))
	wE = 1
	*(*int32)(unsafe.Add(a, uint32(cS)+24)) = RY + wE
	*(*int32)(unsafe.Add(a, uint32(h)+332)) = wE
	wF = 952
	m.StepsLeft = b - 1
	Fn11130(m, l0+wF, lC, h+320, h+332, wF, 864)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = lC
	RZ = *(*int32)(unsafe.Add(a, uint32(h)+332))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = RZ
	R0 = *(*int32)(unsafe.Add(a, uint32(h)+320))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R0
	R1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+4))
	if R2 == 0 {
		goto nz
	}
nA:
	wH = 0
	m.StepsLeft = b - 1
	R4 = Fn2722(m, l0, wH)
	a = m.M
	b = m.StepsLeft
	if R4 == wH {
		ax = w
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+164)))
	if R5 != 1 {
		gk = cT
		goto aB
	}
	wI = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(wI)+4)))
	if R6&4 == 0 {
		gk = cT
		goto aB
	}
	R7 = int32(*(*uint16)(unsafe.Add(a, uint32(wI)+68)))
	if R7&7 != 1 {
		gk = cT
		goto aB
	}
	R8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+164)) = uint8(R8)
	R9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gk = R9
aB:
	Sa = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)+64))
	wJ = *(*int32)(unsafe.Add(a, uint32(aT)+124))
	Sc = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if wJ == Sc {
		goto nB
	}
	wK = wJ
nC:
	Sf = *(*int32)(unsafe.Add(a, uint32(aT)+120))
	*(*int32)(unsafe.Add(a, uint32(Sf+wK<<2))) = Sb
	Sg = *(*int32)(unsafe.Add(a, uint32(aT)+124))
	*(*int32)(unsafe.Add(a, uint32(aT)+124)) = Sg + 1
	gl = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	Sh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wL = *(*int32)(unsafe.Add(a, uint32(Sh)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+4))
	if wM&4096 != 0 {
		goto nD
	}
	wN = wM
nE:
	if wN&2048 != 0 {
		goto nF
	}
nG:
	wO = 1
nH:
	if wO != 0 {
		goto nI
	}
	wP = 0
nJ:
	ax = wP
	goto e
mX:
	m.StepsLeft = b - 1
	Rc = Fn2612(m, gd, 32)
	a = m.M
	b = m.StepsLeft
	mi = Rc
	goto mY
nK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+92)))
	if Ru == 0 {
		goto nK
	}
	wf = mk + 4
	wg = cM + 60
	wh = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, wf, wg, wh)
	a = m.M
	b = m.StepsLeft
	wi = 0
	m.StepsLeft = b - 1
	mp = Fn2726(m, wg, cM, wf, wh, 3, -1, wi)
	a = m.M
	b = m.StepsLeft
	if mp == wi {
		gf = mp
		goto ax
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = Rv | 131072
	gf = mp
	goto ax
nh:
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+6)))
	if Rl&2 != 0 {
		goto M
	}
	gf = 1
	goto ax
ni:
	v3 = int32(1) << (uint(v2) % 32)
	goto nj
c4:
	we = *(*int32)(unsafe.Add(a, uint32(mo)+12))
	if we == 0 {
		goto t
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(mo)+8))
	Rq = *(*int32)(unsafe.Add(a, uint32(Rp+we<<3-8)))
	Rr = *(*int32)(unsafe.Add(a, uint32(cM)+160))
	if uint32(Rr) <= uint32(Rq) {
		goto M
	}
	goto t
nk:
	v5 = v4 + ml*84
	Rn = *(*int32)(unsafe.Add(a, uint32(v5)))
	if Rn == 536871021 {
		mo = v5
		goto c4
	}
	goto nl
nn:
	wb = v4 + mn*84
	Ro = *(*int32)(unsafe.Add(a, uint32(wb)))
	if Ro == 536871021 {
		mo = wb
		goto c4
	}
	goto no
nL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+92)))
	if RF == 0 {
		goto nL
	}
	wy = mr + 4
	wz = cP + 60
	wA = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, wy, wz, wA)
	a = m.M
	b = m.StepsLeft
	wB = 0
	m.StepsLeft = b - 1
	mw = Fn2726(m, wz, cP, wy, wA, 3, -1, wB)
	a = m.M
	b = m.StepsLeft
	if mw == wB {
		gh = mw
		goto az
	}
	RG = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = RG | 536870912
	gh = mw
	goto az
np:
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+7)))
	if Rx&32 != 0 {
		goto ay
	}
	gh = 1
	goto az
nq:
	wm = int32(1) << (uint(wl) % 32)
	goto nr
c5:
	wx = *(*int32)(unsafe.Add(a, uint32(mv)+12))
	if wx == 0 {
		goto u
	}
	RB = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	RC = *(*int32)(unsafe.Add(a, uint32(RB+wx<<3-8)))
	RD = *(*int32)(unsafe.Add(a, uint32(cP)+160))
	if uint32(RD) <= uint32(RC) {
		goto ay
	}
	goto u
ns:
	wo = wn + ms*84
	Rz = *(*int32)(unsafe.Add(a, uint32(wo)))
	if Rz == 536871017 {
		mv = wo
		goto c5
	}
	goto nt
nv:
	wu = wn + mu*84
	RA = *(*int32)(unsafe.Add(a, uint32(wu)))
	if RA == 536871017 {
		mv = wu
		goto c5
	}
	goto nw
c3:
	RT = 1077
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(RT)
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	RV = RU & 248
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(RV)
	VS = *(*int64)(unsafe.Add(a, uint32(N)+4))
	*(*uint8)(unsafe.Add(a, uint32(aw)+24)) = uint8(RI)
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = RM
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = VS
	bd = aw
	goto aA
nx:
	m.StepsLeft = b - 1
	RO = Fn2612(m, gi, 28)
	a = m.M
	b = m.StepsLeft
	mB = RO
	goto ny
nz:
	R3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	wG = *(*int32)(unsafe.Add(a, uint32(l0+R3<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = wG
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = wG
	goto nA
nB:
	m.StepsLeft = b - 1
	Sd = Fn2724(m, aT+116)
	a = m.M
	b = m.StepsLeft
	if Sd != 0 {
		Se = *(*int32)(unsafe.Add(a, uint32(aT)+124))
		wK = Se
		goto nC
	}
	wO = 0
	goto nH
nD:
	Si = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = Si | 4096
	Sj = *(*int32)(unsafe.Add(a, uint32(wL)+4))
	wN = Sj
	goto nE
nF:
	Sk = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = Sk | 2048
	goto nG
nI:
	wP = W
	goto nJ
my:
	m.StepsLeft = b - 1
	Fn1062(m, wQ)
	a = m.M
	b = m.StepsLeft
	goto mz
mA:
	gm = *(*int32)(unsafe.Add(a, uint32(g)+108))
	Sl = *(*int32)(unsafe.Add(a, uint32(gm)+420))
	Sm = *(*int32)(unsafe.Add(a, uint32(gm)+424))
	*(*int32)(unsafe.Add(a, uint32(Sl+Sm<<2))) = wR
	Sn = *(*int32)(unsafe.Add(a, uint32(gm)+424))
	*(*int32)(unsafe.Add(a, uint32(gm)+424)) = Sn + 1
	goto mB
mC:
	gn = *(*int32)(unsafe.Add(a, uint32(g)+100))
	So = *(*int32)(unsafe.Add(a, uint32(gn)+420))
	Sp = *(*int32)(unsafe.Add(a, uint32(gn)+424))
	*(*int32)(unsafe.Add(a, uint32(So+Sp<<2))) = wS
	Sq = *(*int32)(unsafe.Add(a, uint32(gn)+424))
	*(*int32)(unsafe.Add(a, uint32(gn)+424)) = Sq + 1
	goto mD
mE:
	wT = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if wT != 0 {
		goto nM
	}
nN:
	wU = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if wU != 0 {
		goto nO
	}
nP:
	Sy = *(*int32)(unsafe.Add(a, uint32(g)+60))
	Sz = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(Sy))) = Sz
	goto mF
nM:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+76))
	Ss = *(*int32)(unsafe.Add(a, uint32(gp)+700))
	St = *(*int32)(unsafe.Add(a, uint32(gp)+704))
	*(*int32)(unsafe.Add(a, uint32(Ss+St<<2))) = wT
	Su = *(*int32)(unsafe.Add(a, uint32(gp)+704))
	*(*int32)(unsafe.Add(a, uint32(gp)+704)) = Su + 1
	goto nN
nO:
	gq = *(*int32)(unsafe.Add(a, uint32(g)+68))
	Sv = *(*int32)(unsafe.Add(a, uint32(gq)+140))
	Sw = *(*int32)(unsafe.Add(a, uint32(gq)+144))
	*(*int32)(unsafe.Add(a, uint32(Sv+Sw<<2))) = wU
	Sx = *(*int32)(unsafe.Add(a, uint32(gq)+144))
	*(*int32)(unsafe.Add(a, uint32(gq)+144)) = Sx + 1
	goto nP
mG:
	wV = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if wV != 0 {
		goto nQ
	}
nR:
	wW = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if wW != 0 {
		goto nS
	}
nT:
	SH = *(*int32)(unsafe.Add(a, uint32(g)+24))
	SI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(SH))) = SI
	goto mH
nQ:
	gr = *(*int32)(unsafe.Add(a, uint32(g)+40))
	SB = *(*int32)(unsafe.Add(a, uint32(gr)+700))
	SC = *(*int32)(unsafe.Add(a, uint32(gr)+704))
	*(*int32)(unsafe.Add(a, uint32(SB+SC<<2))) = wV
	SD = *(*int32)(unsafe.Add(a, uint32(gr)+704))
	*(*int32)(unsafe.Add(a, uint32(gr)+704)) = SD + 1
	goto nR
nS:
	gs = *(*int32)(unsafe.Add(a, uint32(g)+32))
	SE = *(*int32)(unsafe.Add(a, uint32(gs)+140))
	SF = *(*int32)(unsafe.Add(a, uint32(gs)+144))
	*(*int32)(unsafe.Add(a, uint32(SE+SF<<2))) = wW
	SG = *(*int32)(unsafe.Add(a, uint32(gs)+144))
	*(*int32)(unsafe.Add(a, uint32(gs)+144)) = SG + 1
	goto nT
c6:
	m.StepsLeft = b - 1
	Fn1062(m, wZ)
	a = m.M
	b = m.StepsLeft
	goto aw
l0:
	wY = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if wY == lv {
		goto aw
	}
	wZ = wY
	goto c6
lZ:
	wX = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if wX != lv {
		wZ = wX
		goto c6
	}
	goto aw
lB:
	if w2 != 1047 {
		goto ar
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(w3)+69)))
	if SP&24 != 0 {
		goto cH
	}
	SQ = *(*int32)(unsafe.Add(a, uint32(w3)+60))
	if SQ == 0 {
		goto cH
	}
	goto ar
c7:
	S6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	S7 = 1
	*(*uint8)(unsafe.Add(a, uint32(S6)+73)) = uint8(S7)
	cU = 0
	goto lE
lC:
	w4 = *(*int32)(unsafe.Add(a, uint32(w1)))
	gu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	SV = *(*int32)(unsafe.Add(a, uint32(gu)+32))
	if uint32(SV) <= 35 {
		goto nU
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	if gv == 0 {
		goto c8
	}
	mC = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	mD = (0-mC)&7 + mC
	mE = mD + 36
	SX = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	if base.B2i32(uint32(SX) < uint32(mE))|base.B2i32(uint32(mE) < uint32(mC)) != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = mE
	if mD != 0 {
		H = mD
		gy = w4
		goto at
	}
c8:
	m.StepsLeft = b - 1
	SY = Fn2611(m, gu, 36)
	a = m.M
	b = m.StepsLeft
	mF = SY
nV:
	if mF != 0 {
		H = mF
		gy = w4
		goto at
	}
	goto c7
nU:
	m.StepsLeft = b - 1
	SW = Fn2612(m, gu, 36)
	a = m.M
	b = m.StepsLeft
	mF = SW
	goto nV
c9:
	if mJ != 0 {
		H = mJ
		gy = 0
		goto at
	}
	goto c7
lD:
	m.StepsLeft = b - 1
	S0 = Fn2612(m, gw, 36)
	a = m.M
	b = m.StepsLeft
	mJ = S0
	goto c9
as:
	m.StepsLeft = b - 1
	S2 = Fn2611(m, gw, 36)
	a = m.M
	b = m.StepsLeft
	mJ = S2
	goto c9
lF:
	X = c + 540
	S9 = 2
	mK = 0
	Ta = m.G0
	cV = Ta - 16
	m.G0 = cV
	m.StepsLeft = b - 1
	Tb = Fn2617(m, l0, X)
	a = m.M
	b = m.StepsLeft
	if Tb == mK {
		cW = mK
		goto aC
	}
	m.StepsLeft = b - 1
	Fn2678(m, cV+8, l0, X)
	a = m.M
	b = m.StepsLeft
	Tc = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+12)))
	if Tc == 0 {
		cW = mK
		goto aC
	}
	Td = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Te = *(*int32)(unsafe.Add(a, uint32(gz)+32))
	if uint32(Te) <= 27 {
		goto nW
	}
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	if gA == 0 {
		goto da
	}
	mL = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	mM = (0-mL)&7 + mL
	mN = mM + 28
	Tg = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	if base.B2i32(uint32(Tg) < uint32(mN))|base.B2i32(uint32(mN) < uint32(mL)) != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = mN
	if mM != 0 {
		ay = mM
		goto db
	}
da:
	m.StepsLeft = b - 1
	Th = Fn2611(m, gz, 28)
	a = m.M
	b = m.StepsLeft
	mO = Th
nX:
	if mO != 0 {
		ay = mO
		goto db
	}
	Ti = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Tj = 1
	*(*uint8)(unsafe.Add(a, uint32(Ti)+73)) = uint8(Tj)
	cW = 0
aC:
	m.G0 = cV + 16
	if cW == 0 {
		aV = w0
		goto d
	}
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(X)+32)))
	if Tn != 0 {
		goto nY
	}
nZ:
	gD = cW
	goto lG
db:
	Tk = 1077
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(Tk)
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	Tm = Tl & 248
	*(*uint8)(unsafe.Add(a, uint32(ay)+2)) = uint8(Tm)
	VV = *(*int64)(unsafe.Add(a, uint32(cU)+4))
	*(*uint8)(unsafe.Add(a, uint32(ay)+24)) = uint8(S9)
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = Td
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = VV
	cW = ay
	goto aC
nW:
	m.StepsLeft = b - 1
	Tf = Fn2612(m, gz, 28)
	a = m.M
	b = m.StepsLeft
	mO = Tf
	goto nX
nY:
	w5 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if w5 != 0 {
		goto n0
	}
n1:
	w6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if w6 != 0 {
		goto n2
	}
n3:
	Tu = *(*int32)(unsafe.Add(a, uint32(X)))
	Tv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(Tu))) = Tv
	Tw = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+32)) = uint8(Tw)
	goto nZ
n0:
	gB = *(*int32)(unsafe.Add(a, uint32(X)+16))
	To = *(*int32)(unsafe.Add(a, uint32(gB)+700))
	Tp = *(*int32)(unsafe.Add(a, uint32(gB)+704))
	*(*int32)(unsafe.Add(a, uint32(To+Tp<<2))) = w5
	Tq = *(*int32)(unsafe.Add(a, uint32(gB)+704))
	*(*int32)(unsafe.Add(a, uint32(gB)+704)) = Tq + 1
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 0
	goto n1
n2:
	gC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Tr = *(*int32)(unsafe.Add(a, uint32(gC)+140))
	Ts = *(*int32)(unsafe.Add(a, uint32(gC)+144))
	*(*int32)(unsafe.Add(a, uint32(Tr+Ts<<2))) = w6
	Tt = *(*int32)(unsafe.Add(a, uint32(gC)+144))
	*(*int32)(unsafe.Add(a, uint32(gC)+144)) = Tt + 1
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	goto n3
lo:
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if w8 != 0 {
		goto n4
	}
n5:
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if w9 != 0 {
		goto n6
	}
n7:
	TH = *(*int32)(unsafe.Add(a, uint32(c)+540))
	TI = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(TH))) = TI
	goto lp
n4:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+556))
	TB = *(*int32)(unsafe.Add(a, uint32(gE)+700))
	TC = *(*int32)(unsafe.Add(a, uint32(gE)+704))
	*(*int32)(unsafe.Add(a, uint32(TB+TC<<2))) = w8
	TD = *(*int32)(unsafe.Add(a, uint32(gE)+704))
	*(*int32)(unsafe.Add(a, uint32(gE)+704)) = TD + 1
	goto n5
n6:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+548))
	TE = *(*int32)(unsafe.Add(a, uint32(gF)+140))
	TF = *(*int32)(unsafe.Add(a, uint32(gF)+144))
	*(*int32)(unsafe.Add(a, uint32(TE+TF<<2))) = w9
	TG = *(*int32)(unsafe.Add(a, uint32(gF)+144))
	*(*int32)(unsafe.Add(a, uint32(gF)+144)) = TG + 1
	goto n7
et:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+236))
	TJ = *(*int32)(unsafe.Add(a, uint32(gH)+700))
	TK = *(*int32)(unsafe.Add(a, uint32(gH)+704))
	*(*int32)(unsafe.Add(a, uint32(TJ+TK<<2))) = xb
	TL = *(*int32)(unsafe.Add(a, uint32(gH)+704))
	*(*int32)(unsafe.Add(a, uint32(gH)+704)) = TL + 1
	goto eu
ev:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+228))
	TM = *(*int32)(unsafe.Add(a, uint32(gI)+140))
	TN = *(*int32)(unsafe.Add(a, uint32(gI)+144))
	*(*int32)(unsafe.Add(a, uint32(TM+TN<<2))) = xc
	TO = *(*int32)(unsafe.Add(a, uint32(gI)+144))
	*(*int32)(unsafe.Add(a, uint32(gI)+144)) = TO + 1
	goto ew
ex:
	xd = 0
	c1 = xd
	c2 = O
	c3 = xd
	goto V
U:
	c1 = m1
	c2 = O
	c3 = 0
	goto V
ey:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = x
	mQ = 0
	m.StepsLeft = b - 1
	TU = Fn2682(m, l0, 536871020, 4, c+72, mQ)
	a = m.M
	b = m.StepsLeft
	if TU == mQ {
		m1 = mQ
		goto U
	}
	goto ez
eA:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = x
	mR = 0
	m.StepsLeft = b - 1
	TW = Fn2682(m, l0, 536871019, 4, c - -64, mR)
	a = m.M
	b = m.StepsLeft
	if TW == mR {
		m1 = mR
		goto U
	}
	goto eB
aU:
	xh = c + 440
	T9 = 2
	mW = 0
	Ua = m.G0
	cZ = Ua - 16
	m.G0 = cZ
	m.StepsLeft = b - 1
	Ub = Fn2617(m, l0, xh)
	a = m.M
	b = m.StepsLeft
	if Ub == mW {
		c0 = mW
		goto aD
	}
	m.StepsLeft = b - 1
	Fn2678(m, cZ+8, l0, xh)
	a = m.M
	b = m.StepsLeft
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+12)))
	if Uc == 0 {
		c0 = mW
		goto aD
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Ue = *(*int32)(unsafe.Add(a, uint32(gN)+32))
	if uint32(Ue) <= 27 {
		goto n8
	}
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	if gO == 0 {
		goto dc
	}
	mX = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	mY = (0-mX)&7 + mX
	mZ = mY + 28
	Ug = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	if base.B2i32(uint32(Ug) < uint32(mZ))|base.B2i32(uint32(mZ) < uint32(mX)) != 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = mZ
	if mY != 0 {
		az = mY
		goto dd
	}
dc:
	m.StepsLeft = b - 1
	Uh = Fn2611(m, gN, 28)
	a = m.M
	b = m.StepsLeft
	m0 = Uh
n9:
	if m0 != 0 {
		az = m0
		goto dd
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Uj = 1
	*(*uint8)(unsafe.Add(a, uint32(Ui)+73)) = uint8(Uj)
	c0 = 0
aD:
	m.G0 = cZ + 16
	c1 = c0
	c2 = xg
	c3 = base.B2i32(c0 != 0)
	goto V
eC:
	xe = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	TY = *(*int32)(unsafe.Add(a, uint32(xe)+168))
	*(*int32)(unsafe.Add(a, uint32(xe)+168)) = TY + 1
	goto eD
aW:
	T6 = 1030
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(T6)
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	T8 = T7 & 248
	*(*uint8)(unsafe.Add(a, uint32(aW)+2)) = uint8(T8)
	VW = *(*int64)(unsafe.Add(a, uint32(c+48)))
	xf = 0
	*(*uint8)(unsafe.Add(a, uint32(aW)+20)) = uint8(xf)
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = xf
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = VW
	gM = aW
	goto eG
eE:
	m.StepsLeft = b - 1
	T1 = Fn2612(m, gK, 24)
	a = m.M
	b = m.StepsLeft
	mV = T1
	goto eF
dd:
	Uk = 1077
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(Uk)
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	Um = Ul & 248
	*(*uint8)(unsafe.Add(a, uint32(az)+2)) = uint8(Um)
	VX = *(*int64)(unsafe.Add(a, uint32(gG)+4))
	*(*uint8)(unsafe.Add(a, uint32(az)+24)) = uint8(T9)
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = gG
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = Ud
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = VX
	c0 = az
	goto aD
n8:
	m.StepsLeft = b - 1
	Uf = Fn2612(m, gN, 28)
	a = m.M
	b = m.StepsLeft
	m0 = Uf
	goto n9
dI:
	gS = *(*int32)(unsafe.Add(a, uint32(o)+456))
	Un = *(*int32)(unsafe.Add(a, uint32(gS)+700))
	Uo = *(*int32)(unsafe.Add(a, uint32(gS)+704))
	*(*int32)(unsafe.Add(a, uint32(Un+Uo<<2))) = xk
	Up = *(*int32)(unsafe.Add(a, uint32(gS)+704))
	*(*int32)(unsafe.Add(a, uint32(gS)+704)) = Up + 1
	goto dJ
dK:
	gT = *(*int32)(unsafe.Add(a, uint32(o)+448))
	Uq = *(*int32)(unsafe.Add(a, uint32(gT)+140))
	Ur = *(*int32)(unsafe.Add(a, uint32(gT)+144))
	*(*int32)(unsafe.Add(a, uint32(Uq+Ur<<2))) = xl
	Us = *(*int32)(unsafe.Add(a, uint32(gT)+144))
	*(*int32)(unsafe.Add(a, uint32(gT)+144)) = Us + 1
	goto dL
de:
	UR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xs = *(*int32)(unsafe.Add(a, uint32(UR)+8))
	US = int32(*(*uint16)(unsafe.Add(a, uint32(xs)+33)))
	UT = US&65471 | nm&64
	*(*uint16)(unsafe.Add(a, uint32(xs)+33)) = uint16(UT)
	if de != 0 {
		goto aE
	}
	xt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(xt)+40)))
	if UU != 1 {
		goto aE
	}
	UV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+272)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(o)+264)) = UV
	xu = o + 280
	*(*int32)(unsafe.Add(a, uint32(o)+268)) = xu
	gZ = 0
	m.StepsLeft = b - 1
	xv = Fn3152(m, xt, o+264)
	a = m.M
	b = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+268))
	xw = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if base.B2i32(xv == gZ)|base.B2i32(xw == gZ) == gZ {
		goto oa
	}
	xx = gZ
	xy = c4
ob:
	if xu != g0 {
		goto oc
	}
od:
	g1 = 0
	if xv == g1 {
		aZ = g1
		goto f
	}
	if xw == 0 {
		goto aE
	}
	UY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	nb = Fn3183(m, UY+240, xx)
	a = m.M
	b = m.StepsLeft
	if nb == 0 {
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = nb
	m.StepsLeft = b - 1
	Fn2623(m, l0, xy, 229, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, nb)
	a = m.M
	b = m.StepsLeft
	aZ = g1
	goto f
dM:
	xr = 0
	goto de
dN:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(o)+160)) = x
	xn = 0
	m.StepsLeft = b - 1
	Ux = Fn2682(m, l0, P, 8, o+24, xn)
	a = m.M
	b = m.StepsLeft
	if Ux == xn {
		aZ = gU
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(o)+152)) = x
	if P == 536870925 {
		goto of
	}
og:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Uz = *(*int32)(unsafe.Add(a, uint32(gV)+32))
	if uint32(Uz) <= 23 {
		goto oh
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	if gW == 0 {
		goto df
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	m3 = (0-m2)&7 + m2
	m4 = m3 + 24
	UB = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	if base.B2i32(uint32(UB) < uint32(m4))|base.B2i32(uint32(m4) < uint32(m2)) != 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = m4
	if m3 != 0 {
		aX = m3
		goto dg
	}
df:
	m.StepsLeft = b - 1
	UC = Fn2611(m, gV, 24)
	a = m.M
	b = m.StepsLeft
	m5 = UC
oi:
	if m5 != 0 {
		aX = m5
		goto dg
	}
	UD = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	UE = 1
	*(*uint8)(unsafe.Add(a, uint32(UD)+73)) = uint8(UE)
	m6 = 0
oj:
	if m6 == 0 {
		aZ = gU
		goto f
	}
	xq = m6
	goto dO
of:
	xo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Uy = *(*int32)(unsafe.Add(a, uint32(xo)+168))
	*(*int32)(unsafe.Add(a, uint32(xo)+168)) = Uy + 1
	goto og
dg:
	UF = 1030
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(UF)
	UG = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	UH = UG & 248
	*(*uint8)(unsafe.Add(a, uint32(aX)+2)) = uint8(UH)
	VY = *(*int64)(unsafe.Add(a, uint32(o+16)))
	xp = 0
	*(*uint8)(unsafe.Add(a, uint32(aX)+20)) = uint8(xp)
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = xp
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = VY
	m6 = aX
	goto oj
oh:
	m.StepsLeft = b - 1
	UA = Fn2612(m, gV, 24)
	a = m.M
	b = m.StepsLeft
	m5 = UA
	goto oi
aL:
	UO = 1106
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(UO)
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = xq
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = x
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	UQ = UP & 248
	*(*uint8)(unsafe.Add(a, uint32(aY)+2)) = uint8(UQ)
	xr = aY
	goto de
dP:
	m.StepsLeft = b - 1
	UJ = Fn2612(m, gX, 24)
	a = m.M
	b = m.StepsLeft
	na = UJ
	goto dQ
aE:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	U1 = *(*int32)(unsafe.Add(a, uint32(g2)+32))
	if uint32(U1) <= 27 {
		goto ok
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 == 0 {
		goto dh
	}
	nc = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	nd = (0-nc)&7 + nc
	ne = nd + 28
	U3 = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	if base.B2i32(uint32(U3) < uint32(ne))|base.B2i32(uint32(ne) < uint32(nc)) != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = ne
	if nd != 0 {
		aA = nd
		goto di
	}
dh:
	m.StepsLeft = b - 1
	U4 = Fn2611(m, g2, 28)
	a = m.M
	b = m.StepsLeft
	nf = U4
ol:
	if nf != 0 {
		aA = nf
		goto di
	}
	U5 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	U6 = 1
	*(*uint8)(unsafe.Add(a, uint32(U5)+73)) = uint8(U6)
	aZ = 0
	goto f
oa:
	UW = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	UX = *(*int32)(unsafe.Add(a, uint32(g0)))
	xx = UX
	xy = UW
	goto ob
oc:
	m.StepsLeft = b - 1
	Fn1062(m, g0)
	a = m.M
	b = m.StepsLeft
	goto od
oe:
	UZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U0 = 1
	*(*uint8)(unsafe.Add(a, uint32(UZ)+73)) = uint8(U0)
	aZ = g1
	goto f
di:
	U7 = 1099
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(U7)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = gQ
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = gR
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = xr
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = g7 | xz&4294967295
	U8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	U9 = U8 & 248
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(U9)
	aZ = aA
	goto f
ok:
	m.StepsLeft = b - 1
	U2 = Fn2612(m, g2, 28)
	a = m.M
	b = m.StepsLeft
	nf = U2
	goto ol
}
func Fn2957(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aE, V, aF, h, l, aG, c, aH, aI, p, q, r, aJ, W, s int32
	var X, t, Y, aK, Z, aL, aa, u, ab, aM, v, w, x, aN, ac, y int32
	var ad, z, ae, aO, af, aP, ag, A, ah, aQ, ai, aR, e, B, aj, aS int32
	var aT, aU, ak, aV, aW, aX, C, aY, f, D, al, aZ, a0, a1, am, a2 int32
	var a3, a4, E, a5, i, n, a6, d, a7, a8, F, G, H, a9, an, I int32
	var ao, J, ap, ba, aq, bb, ar, K, as, bc, L, N, O, bd, at, P int32
	var au, Q, av, be, aw, bf, ax, R, ay, bg, az, bh, g, S, aA, bi int32
	var bj, bk, aB, bl, bm, bn, T, bo, bp, bq, aC, br, o, aD, bs, bt int32
	var bu, j, U, bv, bw int32
	var bx, by int64
	k = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aE != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+74)) = uint8(bw)
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = l0 + 4
	m.StepsLeft = b - 1
	aF = Fn3368(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		j = k
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+420))
	aG = m.G0
	c = aG - 32
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI&16390 == 16386 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+56))
	w = *(*int32)(unsafe.Add(a, uint32(h)+320))
	if uint32(v) < uint32(w) {
		goto h
	}
	ah = v
i:
	m.StepsLeft = b - 1
	Fn10874(m, ah, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return j
j:
	if aR == 0 {
		j = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = B + 1
	if aj < 0 {
		U = e
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if B == aS {
		goto k
	}
	ak = aj
l:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = 145
	*(*uint8)(unsafe.Add(a, uint32(aV+B))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(e)+184))
	C = aX - 2
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = C
	aY = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(aY) < uint32(C) {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = D + 1
	if al < 0 {
		U = f
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if D == aZ {
		goto o
	}
	am = al
p:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = 164
	*(*uint8)(unsafe.Add(a, uint32(a2+D))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	E = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(a5) < uint32(E) {
		goto q
	}
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(i)+420))
	a6 = m.G0
	d = a6 - 32
	m.G0 = d
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8&16390 == 16386 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+56))
	N = *(*int32)(unsafe.Add(a, uint32(i)+320))
	if uint32(L) < uint32(N) {
		goto t
	}
	ay = L
u:
	m.StepsLeft = b - 1
	Fn10874(m, ay, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, z, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, t, Y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bx
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 536871015
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	aR = Fn3141(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	goto j
g:
	p = *(*int32)(unsafe.Add(a, uint32(l)+56))
	q = *(*int32)(unsafe.Add(a, uint32(h)+320))
	if uint32(p) < uint32(q) {
		goto z
	}
	ab = p
A:
	m.StepsLeft = b - 1
	Fn10874(m, ab, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn3104(m, c, l, 536871015, s)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aM == 0 {
		goto x
	}
	goto c
z:
	r = *(*int32)(unsafe.Add(a, uint32(h)+308))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+316))
	W = p
	s = l
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(aJ+W<<2)))
	if -1879048192 <= X {
		goto D
	}
	Z = r + 396
E:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aL == 14 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if uint32(u) < uint32(q) {
		W = u
		s = aa
		goto C
	}
	ab = u
	goto A
D:
	t = X & 268435455
	Y = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if uint32(Y) <= uint32(t) {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+152))
	Z = aK + t*20 + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn3104(m, c, l, 536871015, y)
	a = m.M
	b = m.StepsLeft
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ == 0 {
		goto v
	}
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(h)+308))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+316))
	ac = v
	y = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aN+ac<<2)))
	if -1879048192 <= ad {
		goto H
	}
	af = x + 396
I:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aP == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if uint32(A) < uint32(w) {
		ac = A
		y = ag
		goto G
	}
	ah = A
	goto i
H:
	z = ad & 268435455
	ae = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if uint32(ae) <= uint32(z) {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+152))
	af = aO + z*20 + 16
	goto I
k:
	m.StepsLeft = b - 1
	aT = Fn11124(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		j = k
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = aU + 1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = C
	goto n
o:
	m.StepsLeft = b - 1
	a0 = Fn11124(m, f+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		j = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	am = a1 + 1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = E
	goto r
J:
	if bh == 0 {
		j = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = S + 1
	if aA < 0 {
		U = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if S == bi {
		goto K
	}
	aB = aA
L:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aB
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bm = 141
	*(*uint8)(unsafe.Add(a, uint32(bl+S))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(g)+184))
	T = bn - 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = T
	bo = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(bo) < uint32(T) {
		goto M
	}
N:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bp == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bq = Fn3370(m, V)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		j = k
		goto a
	}
	aC = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if br == 0 {
		j = aC
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if o != 0 {
		goto O
	}
P:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bu)
	j = aC
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn10874(m, Q, av)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn10874(m, J, ap)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = by
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 536871015
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	m.StepsLeft = b - 1
	bh = Fn3141(m, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 32
	goto J
s:
	F = *(*int32)(unsafe.Add(a, uint32(n)+56))
	G = *(*int32)(unsafe.Add(a, uint32(i)+320))
	if uint32(F) < uint32(G) {
		goto U
	}
	as = F
V:
	m.StepsLeft = b - 1
	Fn10874(m, as, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn3104(m, d, n, 536871015, I)
	a = m.M
	b = m.StepsLeft
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bc == 0 {
		goto S
	}
	goto d
U:
	H = *(*int32)(unsafe.Add(a, uint32(i)+308))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+316))
	an = F
	I = n
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(a9+an<<2)))
	if -1879048192 <= ao {
		goto Y
	}
	aq = H + 396
Z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bb == 14 {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if uint32(K) < uint32(G) {
		an = K
		I = ar
		goto X
	}
	as = K
	goto V
Y:
	J = ao & 268435455
	ap = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if uint32(ap) <= uint32(J) {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aq = ba + J*20 + 16
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3104(m, d, n, 536871015, P)
	a = m.M
	b = m.StepsLeft
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bg == 0 {
		goto Q
	}
	goto d
t:
	O = *(*int32)(unsafe.Add(a, uint32(i)+308))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+316))
	at = L
	P = n
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(bd+at<<2)))
	if -1879048192 <= au {
		goto ac
	}
	aw = O + 396
ad:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bf == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if uint32(R) < uint32(N) {
		at = R
		P = ax
		goto ab
	}
	ay = R
	goto u
ac:
	Q = au & 268435455
	av = *(*int32)(unsafe.Add(a, uint32(O)+156))
	if uint32(av) <= uint32(Q) {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)+152))
	aw = be + Q*20 + 16
	goto ad
K:
	m.StepsLeft = b - 1
	bj = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		j = k
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = bk + 1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = T
	goto N
O:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aD != o+44 {
		goto ae
	}
af:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto P
ae:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto af
}
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, q6, am, q7, E, q8, q9, ra, it, rb, iu, rc, rd, re, av, L int32
	var de, rf, df, iv, rg, dg, dh, rh, by, di, ri, dj, iw, rj, dk, dl int32
	var rk, bz, aw, rl, ix, V, dm, dn, do, iy, iz, rm, bA, ax, rn, iA int32
	var W, dp, dq, dr, iB, iC, ro, p, rp, rq, rr, rs, iD, iE, rt, D int32
	var ay, ru, iF, rv, an, rw, iG, iH, ds, dt, F, du, ao, bB, az, rx int32
	var iI, aU, iJ, ry, iK, iL, iM, rz, e, bC, iN, rA, rB, rC, rD, iO int32
	var iP, bD, dv, iQ, iR, iS, rE, rF, X, dw, rG, iT, iU, q, l, rH int32
	var rI, r, c, g, k, i, iV, rJ, rK, iW, rL, rM, rN, iX, dx, iY int32
	var rO, rP, rQ, rR, rS, rT, rU, iZ, rV, rW, rX, i0, dy, rY, rZ, r0 int32
	var r1, i1, dz, r2, i2, r3, r4, r5, i3, r6, r7, r8, i4, dA, r9, sa int32
	var sb, sc, i5, dB, sd, se, i6, sf, sg, i7, sh, i8, i9, ja, jb, dC int32
	var jc, dD, si, jd, je, dE, sj, sk, jf, jg, sl, sm, sn, jh, dF, so int32
	var sp, ji, sq, sr, jj, dG, ss, jk, st, su, sv, jl, dH, sw, sx, jm int32
	var sy, sz, jn, dI, sA, jo, sB, sC, dJ, bE, bF, sD, sE, sF, jp, sG int32
	var jq, bG, jr, js, jt, ju, sH, jv, dK, sI, jw, jx, sJ, sK, sL, jy int32
	var sM, N, dL, jz, sN, jA, sO, jB, jC, sP, jD, sQ, dM, sR, jE, ap int32
	var dN, sS, dO, jF, sT, dP, dQ, sU, aV, dR, sV, jG, dS, sW, dT, dU int32
	var sX, aW, aA, sY, jH, Y, dV, dW, dX, aB, sZ, jI, Z, dY, dZ, d0 int32
	var s0, s1, s2, bH, d1, s3, d2, jJ, s4, d3, d4, s5, bI, aX, aa, s6 int32
	var d5, s7, jK, s8, jL, bJ, d6, s9, d7, jM, ta, d8, d9, tb, bK, aY int32
	var y, tc, bL, ea, td, jN, te, jO, jP, bM, jQ, jR, tf, eb, jS, tg int32
	var ec, th, ti, jT, jU, jV, jW, jX, tj, jY, jZ, j0, bN, ed, tk, ee int32
	var j1, tl, ef, eg, tm, bO, aZ, ab, tn, eh, to, j2, tp, j3, bP, ei int32
	var tq, ej, j4, tr, ek, el, ts, bQ, a0, z, tt, bR, em, tu, j5, tv int32
	var j6, j7, bS, j8, j9, tw, en, ka, tx, eo, ty, tz, kb, kc, kd, ke int32
	var kf, tA, kg, kh, ki, ep, tB, kj, tC, kk, tD, tE, eq, tF, er, tG int32
	var tH, tI, es, kl, tJ, tK, km, tL, tM, tN, kn, tO, tP, ko, tQ, tR int32
	var kp, tS, tT, et, tU, tV, tW, kq, tX, tY, tZ, t0, t1, t2, t3, t4 int32
	var kr, eu, t5, t6, ks, t7, t8, t9, ua, ub, uc, ud, ue, kt, ev, uf int32
	var ug, ku, uh, ui, uj, uk, ul, um, un, uo, kv, ew, up, uq, kw, ur int32
	var us, ut, uu, uv, uw, ex, ux, uy, uz, uA, ey, uB, uC, uD, uE, ez int32
	var uF, uG, uH, uI, eA, uJ, uK, uL, uM, uN, eB, uO, uP, uQ, uR, uS int32
	var eC, uT, uU, uV, uW, uX, eD, uY, uZ, u0, u1, u2, eE, u3, u4, u5 int32
	var u6, u7, u8, eF, u9, va, vb, vc, vd, eG, ve, vf, vg, vh, vi, eH int32
	var vj, vk, vl, vm, eI, vn, vo, vp, vq, eJ, vr, vs, vt, vu, eK, vv int32
	var vw, kx, eL, vx, vy, vz, vA, eM, vB, vC, ky, eN, vD, vE, vF, vG int32
	var eO, vH, vI, kz, eP, vJ, vK, vL, eQ, vM, vN, bT, bU, eR, kA, eS int32
	var vO, bV, vP, kB, eT, eU, eV, kC, kD, kE, eW, kF, eX, kG, vQ, vR int32
	var kH, vS, vT, bW, bX, eY, kI, eZ, vU, bY, vV, e0, e1, e2, e3, kJ int32
	var kK, kL, e4, kM, e5, kN, vW, vX, kO, vY, vZ, bZ, b0, e6, kP, e7 int32
	var v0, e8, v1, kQ, e9, kR, fa, kS, kT, kU, b1, fb, kV, fc, v2, v3 int32
	var b2, b3, fd, kW, fe, v4, ff, v5, kX, fg, kY, fh, kZ, k0, k1, b4 int32
	var fi, k2, fj, v6, v7, b5, b6, fk, k3, fl, k4, fm, v8, k5, k6, b7 int32
	var k7, k8, k9, b8, la, lb, fn, v9, wa, b9, ca, fo, lc, fp, ld, fq int32
	var wb, le, lf, cb, lg, lh, li, cc, lj, lk, fr, wc, wd, we, wf, fs int32
	var wg, wh, wi, wj, ft, wk, wl, ll, wm, lm, ln, lo, lp, wn, wo, lq int32
	var lr, wp, fu, wq, wr, ws, wt, ls, wu, wv, fv, ww, wx, wy, lt, wz int32
	var wA, wB, wC, cd, fw, lu, wD, wE, fx, lv, lw, lx, wF, wG, wH, ly int32
	var wI, wJ, wK, wL, wM, ce, fy, lz, wN, wO, fz, lA, lB, lC, wP, wQ int32
	var wR, lD, wS, wT, wU, cf, cg, wV, lE, wW, wX, fA, lF, lG, lH, wY int32
	var wZ, w0, lI, lJ, w1, w2, w3, a1, aC, lK, w4, w5, w6, lL, w7, w8 int32
	var fB, lM, lN, lO, w9, xa, xb, lP, lQ, xc, xd, xe, xf, a2, a3, lR int32
	var xg, xh, lS, xi, xj, fC, lT, lU, lV, xk, xl, xm, lW, xn, xo, xp int32
	var xq, xr, xs, xt, xu, xv, xw, a4, aD, lX, xx, xy, lY, xz, xA, fD int32
	var lZ, l5, l6, xB, xC, xD, xE, xF, xG, l7, xH, xI, xJ, xK, xL, xM int32
	var xN, xO, xP, xQ, xR, xS, xT, xU, ch, l8, l9, ma, fE, ci, xV, fF int32
	var mb, G, fG, mc, xW, xX, md, aq, me, xY, xZ, mf, x0, x1, mg, x2 int32
	var x3, mh, mi, x4, x5, mj, x6, x7, mk, x8, x9, ml, ya, yb, yc, ac int32
	var fH, yd, ye, cj, yf, mm, yg, yh, yi, ar, mn, mo, mp, yj, ck, yk int32
	var aE, aF, yl, cl, ym, aG, aH, yn, cm, yo, H, I, yp, cn, yq, yr int32
	var mq, mr, ms, ys, f, co, mt, yt, yu, yv, yw, mu, mv, cp, fI, mw int32
	var mx, my, yx, yy, ad, fJ, yz, mz, mA, u, mB, o, yA, yB, v, n int32
	var d, h, j, mC, yC, yD, mD, yE, yF, yG, mE, fK, mF, yH, yI, yJ int32
	var yK, yL, yM, yN, mG, yO, yP, yQ, mH, fL, yR, yS, yT, yU, mI, fM int32
	var yV, mJ, yW, yX, yY, mK, yZ, y0, y1, mL, fN, y2, y3, y4, y5, mM int32
	var fO, y6, y7, mN, y8, y9, mO, za, mP, mQ, mR, mS, fP, mT, fQ, zb int32
	var mU, mV, fR, zc, zd, mW, mX, ze, zf, zg, mY, fS, zh, zi, mZ, zj int32
	var zk, m0, fT, zl, m1, zm, zn, zo, m2, fU, zp, zq, m3, zr, zs, m4 int32
	var fV, zt, m5, zu, zv, fW, cq, cr, zw, zx, zy, m6, zz, m7, cs, m8 int32
	var m9, na, nb, zA, nc, fX, zB, nd, ne, zC, zD, zE, nf, zF, O, fY int32
	var ng, zG, nh, zH, ni, nj, zI, nk, zJ, fZ, zK, nl, as, f0, zL, f1 int32
	var nm, zM, f2, f3, zN, a5, f4, zO, nn, f5, zP, f6, f7, zQ, a6, aI int32
	var zR, no, ae, f8, f9, ga, aJ, zS, np, af, gb, gc, gd, zT, zU, zV int32
	var ct, ge, zW, gf, nq, zX, gg, gh, zY, cu, a7, ag, zZ, gi, z0, nr int32
	var z1, ns, cv, gj, z2, gk, nt, z3, gl, gm, z4, cw, a8, A, z5, cx int32
	var gn, z6, nu, z7, nv, nw, cy, nx, ny, z8, gp, nz, z9, gq, Aa, Ab int32
	var nA, nB, nC, nD, nE, Ac, nF, nG, nH, cz, gr, Ad, gs, nI, Ae, gt int32
	var gu, Af, cA, a9, ah, Ag, gv, Ah, nJ, Ai, nK, cB, gw, Aj, gx, nL int32
	var Ak, gy, gz, Al, cC, ba, B, Am, cD, gA, An, nM, Ao, nN, nO, cE int32
	var nP, nQ, Ap, gB, nR, Aq, gC, Ar, As, nS, nT, nU, nV, nW, At, nX int32
	var nY, nZ, gD, Au, n0, Av, n1, Aw, Ax, gE, Ay, gF, Az, AA, AB, gG int32
	var n2, AC, AD, n3, AE, AF, AG, n4, AH, AI, n5, AJ, AK, n6, AL, AM int32
	var gH, AN, AO, AP, n7, AQ, AR, AS, AT, AU, AV, n8, AW, AX, n9, gI int32
	var AY, AZ, oa, ob, A0, A1, A2, A3, A4, A5, oc, A6, A7, od, gJ, A8 int32
	var A9, oe, of, Ba, Bb, Bc, Bd, Be, Bf, og, Bg, Bh, Bi, Bj, gK, Bk int32
	var Bl, Bm, Bn, gL, Bo, Bp, Bq, Br, gM, Bs, Bt, Bu, Bv, gN, Bw, Bx int32
	var By, Bz, BA, gO, BB, BC, BD, BE, BF, gP, BG, BH, BI, BJ, BK, gQ int32
	var BL, BM, BN, BO, BP, gR, BQ, BR, BS, BT, BU, BV, gS, BW, BX, BY int32
	var BZ, B0, gT, B1, B2, B3, B4, B5, gU, B6, B7, B8, B9, gV, Ca, Cb int32
	var Cc, Cd, gW, Ce, Cf, Cg, Ch, gX, Ci, Cj, oh, gY, Ck, Cl, Cm, Cn int32
	var gZ, Co, Cp, oi, g0, Cq, Cr, Cs, Ct, g1, Cu, Cv, oj, g2, Cw, Cx int32
	var Cy, g3, Cz, CA, cF, cG, g4, ok, g5, CB, g6, CC, ol, g7, om, g8 int32
	var g9, ha, on, oo, op, hb, oq, hc, or, CD, CE, os, CF, CG, cH, cI int32
	var hd, ot, he, CH, hf, CI, hg, hh, ou, hi, hj, hk, ov, ow, ox, hl int32
	var oy, hm, oz, CJ, CK, oA, CL, CM, cJ, cK, hn, oB, ho, CN, bb, CO int32
	var oC, oD, oE, oF, aK, oG, P, bc, oH, s, aL, cL, oI, hp, w, CP int32
	var oJ, CQ, CR, CS, bd, be, oK, oL, Q, cM, oM, oN, oO, CT, oP, CU int32
	var CV, hq, oQ, oR, oS, CW, oT, CX, CY, bf, bg, CZ, oU, C0, C1, C2 int32
	var bh, bi, oV, oW, R, cN, oX, oY, oZ, C3, o0, C4, C5, hr, o1, o2 int32
	var o3, C6, o4, C7, C8, bj, bk, hs, C9, Da, cO, cP, ht, o5, hu, Db int32
	var hv, Dc, o6, hw, Dd, o7, De, Df, o8, Dg, Dh, cQ, cR, hx, o9, hy int32
	var Di, bl, Dj, pa, hz, pb, pc, pd, aM, pe, S, bm, pf, t, aN, cS int32
	var pg, hA, x, Dk, ph, Dl, Dm, Dn, bn, bo, pi, pj, T, cT, pk, pl int32
	var pm, Do, pn, Dp, Dq, hB, po, pp, pq, Dr, pr, Ds, Dt, bp, bq, Du int32
	var ps, Dv, Dw, Dx, br, bs, pt, pu, U, cU, pv, pw, px, Dy, py, Dz int32
	var DA, hC, pz, pA, pB, DB, pC, DC, DD, bt, bu, hD, DE, DF, cV, cW int32
	var hE, pD, hF, DG, hG, DH, hH, hI, DI, pE, DJ, DK, pF, DL, DM, DN int32
	var DO, hJ, DP, DQ, DR, DS, hK, DT, DU, pG, DV, pH, pI, pJ, pK, DW int32
	var DX, pL, pM, DY, hL, DZ, D0, D1, D2, pN, D3, D4, hM, D5, D6, D7 int32
	var pO, D8, pP, hN, D9, pQ, hO, hP, pR, pS, Ea, Eb, hQ, pT, pU, pV int32
	var Ec, Ed, Ee, pW, Ef, Eg, hR, Eh, pX, Ei, hS, hT, hU, pY, Ej, Ek int32
	var hV, pZ, p0, p1, El, Em, En, p2, Eo, hW, Ep, p3, hX, hY, cX, Eq int32
	var p4, Er, Es, hZ, p5, p6, p7, Et, Eu, Ev, p8, p9, Ew, h0, Ex, qa int32
	var cY, h1, aO, qb, Ey, Ez, EA, qc, EB, EC, h2, qd, qe, qf, ED, EE int32
	var EF, qg, qh, qi, qj, h3, EG, qk, cZ, h4, h5, ql, EH, EI, qm, EJ int32
	var EK, h6, qn, qo, qp, EL, EM, EN, EO, qq, EP, EQ, qr, qs, ER, h7 int32
	var qt, qu, c0, ES, h8, qv, h9, c1, ET, EU, qw, EV, EW, qx, EX, EY int32
	var EZ, E0, c2, E1, E2, ai, ia, E3, qy, E4, E5, qz, E6, E7, at, qA int32
	var qB, qC, E8, c3, E9, J, K, Fa, c4, Fb, aP, aQ, Fc, c5, Fd, aR int32
	var aS, Fe, c6, Ff, c7, aT, Fg, qD, qE, Fh, ib, Fi, Fj, ic, qF, qG int32
	var bv, c8, id, Fk, ie, qH, Fl, ig, ih, Fm, c9, bw, aj, Fn, ii, Fo int32
	var qI, Fp, qJ, da, ij, Fq, ik, qK, Fr, il, im, Fs, db, bx, C, Ft int32
	var dc, in, Fu, qL, Fv, qM, qN, dd, qO, qP, Fw, io, qQ, Fx, ip, Fy int32
	var Fz, qR, qS, qT, qU, qV, FA, qW, qX, qY, FB, ak, iq, FC, FD, al int32
	var ir, FE, qZ, q0, q1, is, FF, FG, FH int32
	var FI, FJ, FK, q2, FL, FM, FN, FO, FP, FQ, FR, q3, q4, q5 int64
	au = 0
	q6 = m.G0
	am = q6 - 16
	m.G0 = am
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	E = *(*int32)(unsafe.Add(a, uint32(q7)+28))
	q8 = *(*int32)(unsafe.Add(a, uint32(E)+1036))
	q9 = *(*int32)(unsafe.Add(a, uint32(E)+1028))
	ra = *(*int32)(unsafe.Add(a, uint32(l1)))
	it = *(*int32)(unsafe.Add(a, uint32(l2)))
	rb = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(ra+int32(uint32(rb^-1)>>7)&8)+4))
	if iu != 0 {
		goto bf
	}
	re = m.G0
	av = re - 16
	m.G0 = av
	L = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if de == 0 {
		by = au
		goto R
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(de)+8)))
	if rf&1 != 0 {
		by = au
		goto R
	}
	df = de
	iv = au
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = rg + iv
	dh = *(*int32)(unsafe.Add(a, uint32(df)))
	if dh == 0 {
		by = dg
		goto R
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+8)))
	if rh&1 == 0 {
		df = dh
		iv = dg
		goto bg
	}
	by = dg
R:
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if di == 0 {
		bz = au
		goto S
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(di)+8)))
	if ri&1 != 0 {
		bz = au
		goto S
	}
	dj = di
	iw = au
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	dk = rj + iw
	dl = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dl == 0 {
		bz = dk
		goto S
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+8)))
	if rk&1 == 0 {
		dj = dl
		iw = dk
		goto bh
	}
	bz = dk
S:
	FI = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aw == 0 {
		goto T
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if rl&1 != 0 {
		goto T
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ix == 30 {
		goto T
	}
	dn = aw
	do = ix
bi:
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = do + 1
	iy = 3
	*(*int64)(unsafe.Add(a, uint32(dn+do<<(uint(iy)%32))+16)) = FI | -502511173632
	iz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	*(*int32)(unsafe.Add(a, uint32(av+12))) = iz + rm<<(uint(iy)%32) + 8
	FJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if ax == 0 {
		goto U
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if rn&1 != 0 {
		goto U
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if iA == 30 {
		goto U
	}
	dq = ax
	dr = iA
bj:
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = dr + 1
	iB = 3
	*(*int64)(unsafe.Add(a, uint32(dq+dr<<(uint(iB)%32))+16)) = FJ | -489626271744
	iC = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(iC)+12))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = iC + ro<<(uint(iB)%32) + 8
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	rp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	FK = int64(*(*uint32)(unsafe.Add(a, uint32(rp))))
	rq = *(*int32)(unsafe.Add(a, uint32(av)+8))
	q2 = *(*int64)(unsafe.Add(a, uint32(rq)))
	rr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(l4)))
	iD = 1
	iE = 0
	rt = m.G0
	D = rt - 48
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = q2
	ay = base.I32_wrap_i64(FK | -502511173632)
	ru = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if ru != iD {
		goto av
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if iF == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = iF - 1
av:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+28)))
	an = base.I32_wrap_i64(q2)
	rw = *(*int32)(unsafe.Add(a, uint32(an)))
	if rw&1024 != 0 {
		goto bk
	}
	iG = 12
bl:
	FL = int64(*(*uint32)(unsafe.Add(a, uint32(ay+iG)+4)))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = FL
	iH = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	ds = iH << 1
	dt = base.I32_div_s(rs<<(uint(iD)%32), ds)
	if dt <= 0 {
		bv = iE
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	du = an + 8
	ao = l3
	bB = iE
	az = rr
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = *(*int32)(unsafe.Add(a, uint32(an)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(an)))
	if iI&64 != 0 {
		goto bn
	}
	aU = rx
bo:
	iJ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if iI&1024 != 0 {
		goto bp
	}
	if ao != 0 {
		goto bq
	}
	mq = 10
br:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = iJ
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = aU
	FP = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = FP
	mr = D + 8
	ms = 0
	ys = m.G0
	f = ys - 560
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+284)) = 274877906944
	co = f + 292
	*(*int32)(unsafe.Add(a, uint32(f)+280)) = co
	mt = D + 24
	yt = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 65 <= uint32(F) {
		goto bs
	}
	if F == 0 {
		goto bt
	}
	cp = co
	fI = co + F<<2
bu:
	mw = cp + 4
	if uint32(mw) < uint32(fI) {
		goto bv
	}
	mx = mw
bw:
	my = (cp^-1+mx)&-4 + 4
	if my != 0 {
		goto bx
	}
by:
	yx = *(*int32)(unsafe.Add(a, uint32(f)+284))
	mz = yx
bz:
	*(*int32)(unsafe.Add(a, uint32(f)+556)) = ds
	*(*int32)(unsafe.Add(a, uint32(f)+548)) = az
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(f)+552)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+284)) = mz + F
	mA = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = mA
	u = *(*int32)(unsafe.Add(a, uint32(mr)))
	mB = 2
	o = yt + 4
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	yB = *(*int32)(unsafe.Add(a, uint32(yA&63<<(uint(mB)%32))+uint32(_consts[3])))
	v = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	n = mq
	d = o
	h = ao
	j = yB
	mC = ms
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch j - 2 {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2:
		goto bC
	case 3:
		goto bD
	case 4:
		goto bE
	case 5:
		goto bF
	case 6:
		goto bG
	case 7:
		goto bH
	case 8:
		goto bI
	case 9:
		goto bJ
	case 10:
		goto bK
	case 11:
		goto bL
	case 12:
		goto bM
	case 13:
		goto bN
	case 14:
		goto bO
	case 15:
		goto bP
	case 16:
		goto bQ
	case 17:
		goto bR
	case 18:
		goto bS
	case 19:
		goto bT
	case 20:
		goto bU
	case 21:
		goto bV
	case 22:
		goto bW
	default:
	case 24:
		goto bX
	case 25:
		goto bY
	case 26:
		goto bZ
	case 27:
		goto b0
	case 28:
		goto b1
	case 29:
		goto b2
	case 30:
		goto b3
	case 31:
		goto b4
	case 32:
		goto b5
	case 33:
		goto b6
	case 34:
		goto b7
	case 35:
		goto b8
	case 36:
		goto b9
	case 37:
		goto ca
	case 38:
		goto cb
	case 39:
		goto cc
	case 40:
		goto cd
	case 41:
		goto ce
	case 42:
		goto cf
	case 43:
		goto cg
	case 44:
		goto ch
	case 45:
		goto ci
	case 46:
		goto cj
	case 47:
		goto ck
	case 48:
		goto cl
	case 49:
		goto cm
	case 50:
		goto cn
	case 51:
		goto co
	case 52:
		goto cp
	case 53:
		goto cq
	case 54:
		goto cr
	case 55:
		goto cs
	case 56:
		goto ct
	case 57:
		goto cu
	case 58:
		goto cv
	case 59:
		at = ms
		goto h
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	q0 = *(*int32)(unsafe.Add(a, uint32(E)+1036))
	q1 = *(*int32)(unsafe.Add(a, uint32(E)+1028))
	if q0-q1 == q8-q9 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615066
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(am))) = it
	rc = *(*int32)(unsafe.Add(a, uint32(iu)))
	m.StepsLeft = b - 1
	rd = m.T0[rc].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	b = m.StepsLeft
	qZ = rd
	goto aw
cx:
	qZ = bv
	goto aw
cy:
	m.StepsLeft = b - 1
	Fn6691(m, 8474120)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	V = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto cy
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dm
	*(*uint8)(unsafe.Add(a, uint32(V)+8)) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(V))) = L
	*(*int32)(unsafe.Add(a, uint32(aw))) = V
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = V
	dn = V
	do = dm
	goto bi
cz:
	m.StepsLeft = b - 1
	Fn6691(m, 8474120)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	W = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto cz
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dp
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W))) = bA
	*(*int32)(unsafe.Add(a, uint32(ax))) = W
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = W
	dq = W
	dr = dp
	goto bj
bk:
	iG = 4
	goto bl
y:
	FD = m.G0
	al = FD - 1056
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 8474120
	ir = al + 32
	m.StepsLeft = b - 1
	Fn3720(m, ir, 8452071, al+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(al))) = ir
	FE = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn973(m, FE, 8631474, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ir
	base.Wasm_trap_unreachable()
	for {
	}
m:
	FB = m.G0
	ak = FB - 1056
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 8487058
	iq = ak + 32
	m.StepsLeft = b - 1
	Fn3720(m, iq, 8452071, ak+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ak))) = iq
	FC = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn973(m, FC, 8631474, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = iq
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = D + 48
	c8 = 0
	id = *(*int32)(unsafe.Add(a, uint32(L)))
	if id == c8 {
		c9 = c8
		goto V
	}
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(id)+8)))
	if Fk&1 != 0 {
		c9 = c8
		goto V
	}
	ie = id
	qH = c8
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	ig = Fl + qH
	ih = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ih == 0 {
		c9 = ig
		goto V
	}
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+8)))
	if Fm&1 == 0 {
		ie = ih
		qH = ig
		goto cA
	}
	c9 = ig
V:
	bw = c9 - by
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aj == 0 {
		goto z
	}
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if Fn&1 != 0 {
		goto z
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if uint32(ii) <= uint32(bw) {
		goto cC
	}
	if bw == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ii - bw
z:
	da = 0
	ij = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ij == da {
		db = da
		goto W
	}
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+8)))
	if Fq&1 != 0 {
		db = da
		goto W
	}
	ik = ij
	qK = da
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	il = Fr + qK
	im = *(*int32)(unsafe.Add(a, uint32(ik)))
	if im == 0 {
		db = il
		goto W
	}
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(im)+8)))
	if Fs&1 == 0 {
		ik = im
		qK = il
		goto cD
	}
	db = il
W:
	bx = db - bz
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if C == 0 {
		goto A
	}
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if Ft&1 != 0 {
		goto A
	}
	dc = C + 12
	in = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(in) <= uint32(bx) {
		goto cF
	}
	if bx == 0 {
		goto A
	}
	qS = bx
	qT = in
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qU = dc + qT<<2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = 0
	if qV != 0 {
		goto cH
	}
cI:
	FA = *(*int32)(unsafe.Add(a, uint32(dc)))
	qW = 1
	qX = FA - qW
	*(*int32)(unsafe.Add(a, uint32(dc))) = qX
	qY = qS - qW
	if qY != 0 {
		qS = qY
		qT = qX
		goto cG
	}
A:
	m.G0 = av + 16
	goto cx
cJ:
	bv = bB + 1
	goto s
cK:
	bv = dt
	goto s
bn:
	aU = du
	goto bo
ax:
	if c7 != 1 {
		goto cL
	}
	aT = *(*int32)(unsafe.Add(a, uint32(az+4)))
	Fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if aT == Fg {
		goto cM
	}
	qF = aT
cN:
	qG = bB + 1
	if dt != qG {
		ao = qF
		bB = qG
		az = az + iH<<3
		goto bm
	}
	goto cK
bp:
	if ao != 0 {
		goto cO
	}
	iK = 10
cP:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = iJ
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = aU
	FM = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = FM
	iL = D + 16
	iM = 0
	rz = m.G0
	e = rz - 560
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+284)) = 274877906944
	bC = e + 292
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = bC
	iN = D + 24
	rA = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 65 <= uint32(F) {
		goto cQ
	}
	if F == 0 {
		goto cR
	}
	bD = bC
	dv = bC + F<<2
cS:
	iQ = bD + 4
	if uint32(iQ) < uint32(dv) {
		goto cT
	}
	iR = iQ
cU:
	iS = (bD^-1+iR)&-4 + 4
	if iS != 0 {
		goto cV
	}
cW:
	rE = *(*int32)(unsafe.Add(a, uint32(e)+284))
	iT = rE
cX:
	*(*int32)(unsafe.Add(a, uint32(e)+556)) = ds
	*(*int32)(unsafe.Add(a, uint32(e)+548)) = az
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(e)+552)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = iT + F
	iU = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = iU
	q = *(*int32)(unsafe.Add(a, uint32(iL)))
	l = rA + 4
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	rI = *(*int32)(unsafe.Add(a, uint32(rH&63<<2)+uint32(_consts[5])))
	r = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	c = l
	g = ao
	k = iK
	i = rI
	iV = iM
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch i - 2 {
	case 0:
		goto cY
	case 1:
		goto cZ
	case 2:
		goto c0
	case 3:
		goto c1
	case 4:
		goto c2
	case 5:
		goto c3
	case 6:
		goto c4
	case 7:
		goto c5
	case 8:
		goto c6
	case 9:
		goto c7
	case 10:
		goto c8
	case 11:
		goto c9
	case 12:
		goto da
	case 13:
		goto db
	case 14:
		goto dc
	case 15:
		goto dd
	case 16:
		goto de
	case 17:
		goto df
	case 18:
		goto dg
	case 19:
		goto dh
	case 20:
		goto di
	case 21:
		goto dj
	case 22:
		goto dk
	case 23:
		goto dl
	case 24:
		goto dm
	case 25:
		goto dn
	case 26:
		goto do
	case 27:
		goto dp
	case 28:
		goto dq
	case 29:
		goto dr
	case 30:
		goto ds
	case 31:
		goto dt
	case 32:
		goto du
	case 33:
		goto dv
	case 34:
		goto dw
	case 35:
		goto dx
	case 36:
		goto dy
	case 37:
		goto dz
	case 38:
		goto dA
	case 39:
		goto dB
	case 40:
		goto dC
	case 41:
		goto dD
	case 42:
		goto dE
	case 43:
		goto dF
	case 44:
		goto dG
	case 45:
		goto dH
	case 46:
		goto dI
	case 47:
		goto dJ
	case 48:
		goto dK
	case 49:
		goto dL
	case 50:
		goto dM
	case 51:
		goto dN
	case 52:
		goto dO
	case 53:
		goto dP
	case 54:
		goto dQ
	case 55:
		goto dR
	case 56:
		goto dS
	case 57:
		goto dT
	case 58:
		goto dU
	case 59:
		ar = iM
		goto i
	default:
	}
dV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ao-1))))
	iK = ry
	goto cP
dW:
	c7 = ar
	goto ax
cR:
	iT = 0
	goto cX
dX:
	rF = m.G0
	X = rF - 1056
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 8453548
	dw = X + 32
	m.StepsLeft = b - 1
	Fn3720(m, dw, 8452071, X+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(X))) = dw
	rG = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn973(m, rG, 8631474, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dw
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	rB = Fn11123(m, e+280, F, 128)
	a = m.M
	b = m.StepsLeft
	if rB == 0 {
		goto dX
	}
	rC = *(*int32)(unsafe.Add(a, uint32(e)+280))
	rD = *(*int32)(unsafe.Add(a, uint32(e)+284))
	iO = 2
	iP = rC + rD<<(uint(iO)%32)
	bD = iP
	dv = iP + F<<(uint(iO)%32)
	goto cS
cT:
	iR = dv
	goto cU
cV:
	base.MemoryFill(m, bD, int32(255), iS)
	goto cW
d:
	yp = m.G0
	cn = yp - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(cn))) = I
	m.StepsLeft = b - 1
	yq = Fn10873(m, 8584077, cn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = yq
	base.Wasm_trap_unreachable()
	for {
	}
n:
	yn = m.G0
	cm = yn - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(cm))) = aG
	m.StepsLeft = b - 1
	yo = Fn10873(m, 8584077, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = yo
	base.Wasm_trap_unreachable()
	for {
	}
o:
	yl = m.G0
	cl = yl - 16
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(cl))) = aE
	m.StepsLeft = b - 1
	ym = Fn10873(m, 8584077, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ym
	base.Wasm_trap_unreachable()
	for {
	}
j:
	mp = 0
	yj = m.G0
	ck = yj - 16
	m.G0 = ck
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = mp
	*(*int32)(unsafe.Add(a, uint32(ck))) = mp
	m.StepsLeft = b - 1
	yk = Fn10873(m, 8584077, ck)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = yk
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	mn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if iU != mn {
		goto dZ
	}
d0:
	mo = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if bC != mo {
		goto d1
	}
d2:
	m.G0 = e + 560
	goto dW
i:
	goto dY
dc:
	mm = 2
	yg = int32(*(*int16)(unsafe.Add(a, uint32(c+mm))))
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	yi = *(*int32)(unsafe.Add(a, uint32(yh&63<<(uint(mm)%32))+uint32(_consts[5])))
	c = c + 4
	g = g + yg
	i = yi
	goto a
d3:
	ye = m.G0
	cj = ye - 16
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = jc
	*(*int32)(unsafe.Add(a, uint32(cj))) = dD
	m.StepsLeft = b - 1
	yf = Fn10873(m, 8584077, cj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = yf
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	yc = m.G0
	ac = yc - 1056
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 8498611
	fH = ac + 32
	m.StepsLeft = b - 1
	Fn3720(m, fH, 8452071, ac+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ac))) = fH
	yd = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn973(m, yd, 8631474, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fH
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ml = l + v1
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	yb = *(*int32)(unsafe.Add(a, uint32(ya&63<<2)+uint32(_consts[5])))
	c = ml
	i = yb
	goto a
Y:
	mk = l + v5
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8&63<<2)+uint32(_consts[5])))
	c = mk
	i = x9
	goto a
Z:
	mj = l + v8
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(mj))))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6&63<<2)+uint32(_consts[5])))
	c = mj
	i = x7
	goto a
aa:
	mi = l + wb
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4&63<<2)+uint32(_consts[5])))
	c = mi
	i = x5
	goto a
dU:
	xD = int32(*(*int16)(unsafe.Add(a, uint32(c)+52)))
	xE = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	xF = int32(*(*int16)(unsafe.Add(a, uint32(c)+44)))
	xG = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	l7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	xH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	xI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	xJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	xK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	xL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	xM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	xN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	xO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	xP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	xR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	xS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	xT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	xU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ch = g
	l8 = k
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = l7 + ch
	if uint32(r) <= uint32(l9) {
		G = ch
		fG = l8
		goto ay
	}
	ma = l9
	fE = ch
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ma+q))))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+int32(uint32(ci)>>3)&15))))
	if int32(uint32(xV)>>(uint(ci&7)%32))&1 != 0 {
		G = fE
		fG = ci
		goto ay
	}
	fF = fE + xG
	mb = fF + l7
	if uint32(mb) < uint32(r) {
		ma = mb
		fE = fF
		goto d6
	}
	G = fF
	fG = ci
ay:
	if uint32(r) <= uint32(G+xU) {
		goto d7
	}
	md = *(*int32)(unsafe.Add(a, uint32(G+(q+xE))))
	if base.B2i32(xS != md&xR)|base.B2i32(uint32(r) <= uint32(G+xQ)) != 0 {
		mh = md
		goto az
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G+(q+xD))))
	if aq&xO == xP {
		goto d8
	}
	if aq&xL == xM {
		goto d9
	}
	if xJ != aq&xI {
		mh = aq
		goto az
	}
	mg = l + xH
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(mg))))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2&63<<2)+uint32(_consts[5])))
	c = mg
	g = G
	k = aq
	i = x3
	goto a
dT:
	xm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(lW+g) < uint32(r) {
		goto ea
	}
	lZ = g
	l5 = k
eb:
	l6 = xm + l
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	xC = *(*int32)(unsafe.Add(a, uint32(xB&63<<2)+uint32(_consts[5])))
	c = l6
	g = lZ
	k = l5
	i = xC
	goto a
dS:
	xb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(lP+g) < uint32(r) {
		goto ec
	}
	lT = g
	lU = k
ed:
	lV = l + xb
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	xl = *(*int32)(unsafe.Add(a, uint32(xk&63<<2)+uint32(_consts[5])))
	c = lV
	g = lT
	k = lU
	i = xl
	goto a
dR:
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(lI+g) < uint32(r) {
		goto ee
	}
	lM = g
	lN = k
ef:
	lO = l + w0
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	xa = *(*int32)(unsafe.Add(a, uint32(w9&63<<2)+uint32(_consts[5])))
	c = lO
	g = lM
	k = lN
	i = xa
	goto a
dQ:
	wR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(lD+g) < uint32(r) {
		goto eg
	}
	lF = g
	lG = k
eh:
	lH = wR + l
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	wZ = *(*int32)(unsafe.Add(a, uint32(wY&63<<2)+uint32(_consts[5])))
	c = lH
	g = lF
	k = lG
	i = wZ
	goto a
dP:
	wH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ly+g) < uint32(r) {
		goto ei
	}
	lA = g
	lB = k
ej:
	lC = wH + l
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	wQ = *(*int32)(unsafe.Add(a, uint32(wP&63<<2)+uint32(_consts[5])))
	c = lC
	g = lA
	k = lB
	i = wQ
	goto a
dO:
	wy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(lt+g) < uint32(r) {
		goto ek
	}
	lv = g
	lw = k
el:
	lx = wy + l
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	wG = *(*int32)(unsafe.Add(a, uint32(wF&63<<2)+uint32(_consts[5])))
	c = lx
	g = lv
	k = lw
	i = wG
	goto a
dN:
	ws = *(*int32)(unsafe.Add(a, uint32(c+4)))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch wt - 42 {
	case 0:
		goto f
	default:
		goto dV
	case 4:
		goto em
	case 26:
		goto en
	case 45:
		goto eo
	case 58:
		goto ep
	case 68:
		goto eq
	case 73:
		goto er
	case 77:
		goto es
	}
dM:
	wo = int32(*(*int16)(unsafe.Add(a, uint32(c+2))))
	lq = g + wo
	lr = 0
	if base.B2i32(lq < r)&base.B2i32(lr <= lq) == lr {
		goto et
	}
	fu = c + 8
eu:
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	wr = *(*int32)(unsafe.Add(a, uint32(wq&63<<2)+uint32(_consts[5])))
	c = fu
	i = wr
	goto a
dL:
	ll = 2
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	lm = *(*int32)(unsafe.Add(a, uint32(wm&63<<(uint(ll)%32))+uint32(_consts[5])))
	ln = c + 4
	lo = int32(*(*int16)(unsafe.Add(a, uint32(c+ll))))
	if r-g <= lo {
		c = ln
		i = lm
		goto a
	}
	lp = r - lo
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(q-1+lp))))
	c = ln
	g = lp
	k = wn
	i = lm
	goto a
dK:
	wi = int32(*(*int16)(unsafe.Add(a, uint32(c+2))))
	if 0-wi == g {
		goto ev
	}
	wj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ft = l + wj
ew:
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	wl = *(*int32)(unsafe.Add(a, uint32(wk&63<<2)+uint32(_consts[5])))
	c = ft
	i = wl
	goto a
dJ:
	we = int32(*(*int16)(unsafe.Add(a, uint32(c+2))))
	if 0-we == g {
		goto ex
	}
	fs = c + 8
ey:
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	wh = *(*int32)(unsafe.Add(a, uint32(wg&63<<2)+uint32(_consts[5])))
	c = fs
	i = wh
	goto a
dI:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(b9) <= uint32(ca) {
		aG = ca
		aH = b9
		goto n
	}
	fo = ca + 1
	if uint32(b9) <= uint32(fo) {
		aE = fo
		aF = b9
		goto o
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)+280))
	fp = *(*int32)(unsafe.Add(a, uint32(lc+ca<<2)))
	if fp < 0 {
		fr = g
		goto aA
	}
	ld = *(*int32)(unsafe.Add(a, uint32(lc+fo<<2)))
	fq = ld - fp
	if fq <= 0 {
		fr = g
		goto aA
	}
	wb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	le = g - fq
	if le < 0 {
		goto aa
	}
	lf = fq
	cb = fp + q
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(cb+(g-ld)))))
	if lg == lh {
		goto aB
	}
	li = 32
	cc = lg | li
	if cc != lh|li {
		goto aa
	}
	if uint32((cc-97)&255) < 26 {
		goto aB
	}
	if base.B2i32(cc == 247)|base.B2i32(30 < uint32((cc+32)&255)) != 0 {
		goto aa
	}
aB:
	lj = 1
	lk = lf - lj
	if lk != 0 {
		lf = lk
		cb = cb + lj
		goto ez
	}
	fr = le
aA:
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	wd = *(*int32)(unsafe.Add(a, uint32(wc&63<<2)+uint32(_consts[5])))
	c = c + 8
	g = fr
	i = wd
	goto a
dH:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(b5) <= uint32(b6) {
		aG = b6
		aH = b5
		goto n
	}
	fk = b6 + 1
	if uint32(b5) <= uint32(fk) {
		aE = fk
		aF = b5
		goto o
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	fl = *(*int32)(unsafe.Add(a, uint32(k3+b6<<2)))
	if fl < 0 {
		fn = g
		goto aC
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k3+fk<<2)))
	fm = k4 - fl
	if fm <= 0 {
		fn = g
		goto aC
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	k5 = g - fm
	if k5 < 0 {
		goto Z
	}
	k6 = fm
	b7 = fl + q
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+(g-k4)))))
	if k7 == k8 {
		goto aD
	}
	k9 = 32
	b8 = k7 | k9
	if b8 != k8|k9 {
		goto Z
	}
	if uint32((b8-97)&255) < 26 {
		goto aD
	}
	if base.B2i32(b8 == 247)|base.B2i32(30 < uint32((b8+32)&255)) != 0 {
		goto Z
	}
aD:
	la = 1
	lb = k6 - la
	if lb != 0 {
		k6 = lb
		b7 = b7 + la
		goto eA
	}
	fn = k5
aC:
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	wa = *(*int32)(unsafe.Add(a, uint32(v9&63<<2)+uint32(_consts[5])))
	c = c + 8
	g = fn
	i = wa
	goto a
dG:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(b2) <= uint32(b3) {
		aG = b3
		aH = b2
		goto n
	}
	fd = b3 + 1
	if uint32(b2) <= uint32(fd) {
		aE = fd
		aF = b2
		goto o
	}
	kW = *(*int32)(unsafe.Add(a, uint32(e)+280))
	fe = *(*int32)(unsafe.Add(a, uint32(kW+b3<<2)))
	if fe < 0 {
		fj = g
		goto aE
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(kW+fd<<2)))
	ff = v4 - fe
	if ff <= 0 {
		fj = g
		goto aE
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	kX = g + ff
	if r < kX {
		goto Y
	}
	fg = fe + q
	kY = ff
	fh = g + q
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if kZ == k0 {
		goto aF
	}
	k1 = 32
	b4 = kZ | k1
	if b4 != k0|k1 {
		goto Y
	}
	if uint32((b4-97)&255) < 26 {
		goto aF
	}
	if base.B2i32(b4 == 247)|base.B2i32(30 < uint32((b4+32)&255)) != 0 {
		goto Y
	}
aF:
	fi = 1
	k2 = kY - fi
	if k2 != 0 {
		fg = fg + fi
		kY = k2
		fh = fh + fi
		goto eB
	}
	fj = kX
aE:
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v7 = *(*int32)(unsafe.Add(a, uint32(v6&63<<2)+uint32(_consts[5])))
	c = c + 8
	g = fj
	i = v7
	goto a
dF:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+284))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(bZ) <= uint32(b0) {
		aG = b0
		aH = bZ
		goto n
	}
	e6 = b0 + 1
	if uint32(bZ) <= uint32(e6) {
		aE = e6
		aF = bZ
		goto o
	}
	kP = *(*int32)(unsafe.Add(a, uint32(e)+280))
	e7 = *(*int32)(unsafe.Add(a, uint32(kP+b0<<2)))
	if e7 < 0 {
		fc = g
		goto aG
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(kP+e6<<2)))
	e8 = v0 - e7
	if e8 <= 0 {
		fc = g
		goto aG
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	kQ = g + e8
	if r < kQ {
		goto X
	}
	e9 = e7 + q
	kR = e8
	fa = g + q
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if kS == kT {
		goto aH
	}
	kU = 32
	b1 = kS | kU
	if b1 != kT|kU {
		goto X
	}
	if uint32((b1-97)&255) < 26 {
		goto aH
	}
	if base.B2i32(b1 == 247)|base.B2i32(30 < uint32((b1+32)&255)) != 0 {
		goto X
	}
aH:
	fb = 1
	kV = kR - fb
	if kV != 0 {
		e9 = e9 + fb
		kR = kV
		fa = fa + fb
		goto eC
	}
	fc = kQ
aG:
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2&63<<2)+uint32(_consts[5])))
	c = c + 8
	g = fc
	i = v3
	goto a
dE:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+284))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(bW) <= uint32(bX) {
		aG = bX
		aH = bW
		goto n
	}
	eY = bX + 1
	if uint32(bW) <= uint32(eY) {
		aE = eY
		aF = bW
		goto o
	}
	kI = *(*int32)(unsafe.Add(a, uint32(e)+280))
	eZ = *(*int32)(unsafe.Add(a, uint32(kI+bX<<2)))
	if 0 <= eZ {
		goto eD
	}
eE:
	kN = g
eF:
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW&63<<2)+uint32(_consts[5])))
	c = c + 8
	g = kN
	i = vX
	goto a
dD:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+284))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(bT) <= uint32(bU) {
		aG = bU
		aH = bT
		goto n
	}
	eR = bU + 1
	if uint32(bT) <= uint32(eR) {
		aE = eR
		aF = bT
		goto o
	}
	kA = *(*int32)(unsafe.Add(a, uint32(e)+280))
	eS = *(*int32)(unsafe.Add(a, uint32(kA+bU<<2)))
	if 0 <= eS {
		goto eG
	}
eH:
	kG = g
eI:
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	vR = *(*int32)(unsafe.Add(a, uint32(vQ&63<<2)+uint32(_consts[5])))
	c = c + 8
	g = kG
	i = vR
	goto a
dC:
	kz = *(*int32)(unsafe.Add(a, uint32(e)+284))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(kz) <= uint32(eP) {
		H = kz
		I = eP
		goto d
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	vK = *(*int32)(unsafe.Add(a, uint32(e)+280))
	vL = *(*int32)(unsafe.Add(a, uint32(vK+eP<<2)))
	if vL == g {
		goto eJ
	}
	eQ = c + 8
eK:
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	vN = *(*int32)(unsafe.Add(a, uint32(vM&63<<2)+uint32(_consts[5])))
	c = eQ
	i = vN
	goto a
dB:
	ky = *(*int32)(unsafe.Add(a, uint32(e)+284))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(ky) <= uint32(eN) {
		H = ky
		I = eN
		goto d
	}
	vD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vE = *(*int32)(unsafe.Add(a, uint32(e)+280))
	vF = *(*int32)(unsafe.Add(a, uint32(vE+eN<<2)))
	vG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if vF < vG {
		goto eL
	}
	eO = l + vD
eM:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	vI = *(*int32)(unsafe.Add(a, uint32(vH&63<<2)+uint32(_consts[5])))
	c = eO
	i = vI
	goto a
dA:
	kx = *(*int32)(unsafe.Add(a, uint32(e)+284))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(kx) <= uint32(eL) {
		H = kx
		I = eL
		goto d
	}
	vx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(e)+280))
	vz = *(*int32)(unsafe.Add(a, uint32(vy+eL<<2)))
	vA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if vz < vA {
		goto eN
	}
	eM = c + 12
eO:
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	vC = *(*int32)(unsafe.Add(a, uint32(vB&63<<2)+uint32(_consts[5])))
	c = eM
	i = vC
	goto a
dz:
	vt = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(vt) < uint32(k) {
		goto eP
	}
	eK = c + 8
eQ:
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	vw = *(*int32)(unsafe.Add(a, uint32(vv&63<<2)+uint32(_consts[5])))
	c = eK
	i = vw
	goto a
dy:
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(k) < uint32(vp) {
		goto eR
	}
	eJ = c + 8
eS:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	vs = *(*int32)(unsafe.Add(a, uint32(vr&63<<2)+uint32(_consts[5])))
	c = eJ
	i = vs
	goto a
dx:
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(k)>>3)&15)+8)))
	if int32(uint32(vl)>>(uint(k&7)%32))&1 != 0 {
		goto eT
	}
	eI = c + 24
eU:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	vo = *(*int32)(unsafe.Add(a, uint32(vn&63<<2)+uint32(_consts[5])))
	c = eI
	i = vo
	goto a
dw:
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(vg) <= uint32(k) {
		goto eV
	}
eW:
	vi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eH = l + vi
eX:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	vk = *(*int32)(unsafe.Add(a, uint32(vj&63<<2)+uint32(_consts[5])))
	c = eH
	i = vk
	goto a
dv:
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(k) < uint32(vb) {
		goto aI
	}
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(vc) < uint32(k) {
		goto aI
	}
	vd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eG = l + vd
eY:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	vf = *(*int32)(unsafe.Add(a, uint32(ve&63<<2)+uint32(_consts[5])))
	c = eG
	i = vf
	goto a
du:
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if u5 != u6&(k-u7) {
		goto eZ
	}
	eF = c + 12
e0:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	va = *(*int32)(unsafe.Add(a, uint32(u9&63<<2)+uint32(_consts[5])))
	c = eF
	i = va
	goto a
dt:
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u0 != u1&k {
		goto e1
	}
	eE = c + 12
e2:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3&63<<2)+uint32(_consts[5])))
	c = eE
	i = u4
	goto a
ds:
	uV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uV != uW&k {
		goto e3
	}
	eD = c + 16
e4:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY&63<<2)+uint32(_consts[5])))
	c = eD
	i = uZ
	goto a
dr:
	uQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	uR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uQ == uR&k {
		goto e5
	}
	eC = c + 12
e6:
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	uU = *(*int32)(unsafe.Add(a, uint32(uT&63<<2)+uint32(_consts[5])))
	c = eC
	i = uU
	goto a
dq:
	uL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uL == uM&k {
		goto e7
	}
	eB = c + 16
e8:
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	uP = *(*int32)(unsafe.Add(a, uint32(uO&63<<2)+uint32(_consts[5])))
	c = eB
	i = uP
	goto a
dp:
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uH != k {
		goto e9
	}
	eA = c + 8
fa:
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ&63<<2)+uint32(_consts[5])))
	c = eA
	i = uK
	goto a
do:
	uD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if k != uD {
		goto fb
	}
	ez = c + 12
fc:
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	uG = *(*int32)(unsafe.Add(a, uint32(uF&63<<2)+uint32(_consts[5])))
	c = ez
	i = uG
	goto a
dn:
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uz == k {
		goto fd
	}
	ey = c + 8
fe:
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	uC = *(*int32)(unsafe.Add(a, uint32(uB&63<<2)+uint32(_consts[5])))
	c = ey
	i = uC
	goto a
dm:
	uv = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if k == uv {
		goto ff
	}
	ex = c + 12
fg:
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	uy = *(*int32)(unsafe.Add(a, uint32(ux&63<<2)+uint32(_consts[5])))
	c = ex
	i = uy
	goto a
dl:
	kw = 2
	ur = int32(*(*int16)(unsafe.Add(a, uint32(c+kw))))
	us = *(*int32)(unsafe.Add(a, uint32(ur+(g+q))))
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut&63<<(uint(kw)%32))+uint32(_consts[5])))
	c = c + 4
	k = us
	i = uu
	goto a
dk:
	ul = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) <= uint32(ul+g) {
		goto fh
	}
	un = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	uo = *(*int32)(unsafe.Add(a, uint32(un+(g+q))))
	kv = uo
	ew = c + 12
fi:
	up = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	uq = *(*int32)(unsafe.Add(a, uint32(up&63<<2)+uint32(_consts[5])))
	c = ew
	k = kv
	i = uq
	goto a
dj:
	ku = 2
	uh = int32(*(*int16)(unsafe.Add(a, uint32(c+ku))))
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(uh+(g+q)))))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	uk = *(*int32)(unsafe.Add(a, uint32(uj&63<<(uint(ku)%32))+uint32(_consts[5])))
	c = c + 4
	k = ui
	i = uk
	goto a
di:
	ub = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) <= uint32(ub+g) {
		goto fj
	}
	ud = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	ue = int32(*(*uint16)(unsafe.Add(a, uint32(ud+(g+q)))))
	kt = ue
	ev = c + 12
fk:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	ug = *(*int32)(unsafe.Add(a, uint32(uf&63<<2)+uint32(_consts[5])))
	c = ev
	k = kt
	i = ug
	goto a
dh:
	ks = 2
	t7 = int32(*(*int16)(unsafe.Add(a, uint32(c+ks))))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(t7+(g+q)))))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9&63<<(uint(ks)%32))+uint32(_consts[5])))
	c = c + 4
	k = t8
	i = ua
	goto a
dg:
	t1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) <= uint32(t1+g) {
		goto fl
	}
	t3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(t3+(g+q)))))
	kr = t4
	eu = c + 12
fm:
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5&63<<2)+uint32(_consts[5])))
	c = eu
	k = kr
	i = t6
	goto a
df:
	et = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if et == 0 {
		goto j
	}
	tU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	tV = *(*int32)(unsafe.Add(a, uint32(tU+et<<2-4)))
	if tV == g {
		goto fn
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ&63<<2)+uint32(_consts[5])))
	c = c + 8
	i = t0
	goto a
de:
	ko = 2
	tQ = int32(*(*int16)(unsafe.Add(a, uint32(c+ko))))
	tR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	kp = l + tR
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(kp))))
	tT = *(*int32)(unsafe.Add(a, uint32(tS&63<<(uint(ko)%32))+uint32(_consts[5])))
	c = kp
	g = g + tQ
	i = tT
	goto a
dd:
	tN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	kn = l + tN
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	tP = *(*int32)(unsafe.Add(a, uint32(tO&63<<2)+uint32(_consts[5])))
	c = kn
	i = tP
	goto a
db:
	tK = *(*int32)(unsafe.Add(a, uint32(e)+556))
	km = tK << 2
	if km != 0 {
		goto fo
	}
fp:
	ar = 1
	goto i
da:
	eq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eq == 0 {
		goto j
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	er = 2
	tG = *(*int32)(unsafe.Add(a, uint32(tF&63<<(uint(er)%32))+uint32(_consts[5])))
	tH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	tI = *(*int32)(unsafe.Add(a, uint32(tH+eq<<(uint(er)%32)-4)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(c+er))))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eq - 1
	kl = *(*int32)(unsafe.Add(a, uint32(e)+284))
	if uint32(kl) <= uint32(es) {
		H = kl
		I = es
		goto d
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(tJ+es<<2))) = tI
	c = c + 4
	i = tG
	goto a
c9:
	jy = iV + 1
	if jy == 0 {
		goto fq
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(N)+104))
	jz = dL + 1
	*(*int32)(unsafe.Add(a, uint32(N)+104)) = jz
	sN = *(*int32)(unsafe.Add(a, uint32(N)+108))
	jA = base.B2i32(uint32(sN) <= uint32(jz))
	if jA == 0 {
		goto fr
	}
fs:
	jB = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if jB != 0 {
		goto ft
	}
fu:
	dM = 1
aJ:
	sR = *(*int32)(unsafe.Add(a, uint32(N+92+dM<<2)))
	*(*int32)(unsafe.Add(a, uint32(N)+104)) = dL
	jE = jA | base.B2i32(uint32(e) <= uint32(sR))
fv:
	ap = 0
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if dN == ap {
		aV = ap
		goto ab
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+8)))
	if sS&1 != 0 {
		aV = ap
		goto ab
	}
	dO = dN
	jF = ap
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sT = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = sT + jF
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dQ == 0 {
		aV = dP
		goto ab
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+8)))
	if sU&1 == 0 {
		dO = dQ
		jF = dP
		goto fw
	}
	aV = dP
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dR == 0 {
		aW = ap
		goto ac
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+8)))
	if sV&1 != 0 {
		aW = ap
		goto ac
	}
	jG = ap
	dS = dR
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sW = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = sW + jG
	dU = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dU == 0 {
		aW = dT
		goto ac
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+8)))
	if sX&1 == 0 {
		jG = dT
		dS = dU
		goto fx
	}
	aW = dT
ac:
	FN = *(*int64)(unsafe.Add(a, uint32(iN)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aA == 0 {
		goto ad
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if sY&1 != 0 {
		goto ad
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if jH == 30 {
		goto ad
	}
	dW = aA
	dX = jH
fy:
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = dX + 1
	*(*int64)(unsafe.Add(a, uint32(dW+dX<<3)+16)) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(D+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aB == 0 {
		goto ae
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	if sZ&1 != 0 {
		goto ae
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if jI == 30 {
		goto ae
	}
	dZ = aB
	d0 = jI
fz:
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = d0 + 1
	*(*int64)(unsafe.Add(a, uint32(dZ+d0<<3)+16)) = FO
	if jE != 0 {
		goto fA
	}
	s2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+1260))))
	if s2&8 == 0 {
		goto fB
	}
fC:
	bH = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d1 == bH {
		bI = bH
		goto af
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+8)))
	if s3&1 != 0 {
		bI = bH
		goto af
	}
	d2 = d1
	jJ = bH
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = s4 + jJ
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d4 == 0 {
		bI = d3
		goto af
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+8)))
	if s5&1 == 0 {
		d2 = d4
		jJ = d3
		goto fD
	}
	bI = d3
af:
	aX = bI - aV
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aa == 0 {
		goto B
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if s6&1 != 0 {
		goto B
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if uint32(d5) <= uint32(aX) {
		goto fF
	}
	if aX == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = d5 - aX
B:
	bJ = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d6 == bJ {
		bK = bJ
		goto ag
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+8)))
	if s9&1 != 0 {
		bK = bJ
		goto ag
	}
	d7 = d6
	jM = bJ
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ta = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = ta + jM
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d9 == 0 {
		bK = d8
		goto ag
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+8)))
	if tb&1 == 0 {
		d7 = d9
		jM = d8
		goto fG
	}
	bK = d8
ag:
	aY = bK - aW
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if y == 0 {
		goto C
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if tc&1 != 0 {
		goto C
	}
	bL = y + 12
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(ea) <= uint32(aY) {
		goto fI
	}
	if aY == 0 {
		goto C
	}
	jU = aY
	jV = ea
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = bL + jV<<2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	if jX != 0 {
		goto fK
	}
fL:
	tj = *(*int32)(unsafe.Add(a, uint32(bL)))
	jY = 1
	jZ = tj - jY
	*(*int32)(unsafe.Add(a, uint32(bL))) = jZ
	j0 = jU - jY
	if j0 != 0 {
		jU = j0
		jV = jZ
		goto fJ
	}
C:
	ar = -1
	goto i
c8:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dK == 0 {
		goto j
	}
	sI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jw = 2
	jx = 4
	sJ = *(*int32)(unsafe.Add(a, uint32(sI+dK<<(uint(jw)%32)-jx)))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dK - 1
	sL = *(*int32)(unsafe.Add(a, uint32(sK&63<<(uint(jw)%32))+uint32(_consts[5])))
	c = c + jx
	g = sJ
	i = sL
	goto a
c7:
	jn = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(jn) <= uint32(dI) {
		H = jn
		I = dI
		goto d
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jo = 2
	sB = *(*int32)(unsafe.Add(a, uint32(sA&63<<(uint(jo)%32))+uint32(_consts[5])))
	sC = *(*int32)(unsafe.Add(a, uint32(e)+280))
	dJ = *(*int32)(unsafe.Add(a, uint32(sC+dI<<(uint(jo)%32))))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(bE) < uint32(dJ) {
		goto fM
	}
	jv = dJ
fN:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = jv
	c = c + 4
	i = sB
	goto a
c6:
	jl = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(jl) <= uint32(dH) {
		H = jl
		I = dH
		goto d
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	sx = *(*int32)(unsafe.Add(a, uint32(e)+280))
	jm = 2
	sy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(sx+dH<<(uint(jm)%32)))) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(sw&63<<(uint(jm)%32))+uint32(_consts[5])))
	c = c + 4
	i = sz
	goto a
c5:
	jj = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(jj) <= uint32(dG) {
		H = jj
		I = dG
		goto d
	}
	ss = *(*int32)(unsafe.Add(a, uint32(e)+280))
	jk = 2
	st = *(*int32)(unsafe.Add(a, uint32(ss+dG<<(uint(jk)%32))))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	sv = *(*int32)(unsafe.Add(a, uint32(su&63<<(uint(jk)%32))+uint32(_consts[5])))
	c = c + 4
	g = st
	i = sv
	goto a
c4:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(jh) <= uint32(dF) {
		H = jh
		I = dF
		goto d
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	sp = *(*int32)(unsafe.Add(a, uint32(e)+280))
	ji = 2
	sq = int32(*(*int16)(unsafe.Add(a, uint32(c+4))))
	*(*int32)(unsafe.Add(a, uint32(sp+dF<<(uint(ji)%32)))) = g + sq
	sr = *(*int32)(unsafe.Add(a, uint32(so&63<<(uint(ji)%32))+uint32(_consts[5])))
	c = c + 8
	i = sr
	goto a
c3:
	je = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(je) <= uint32(dE) {
		H = je
		I = dE
		goto d
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	sk = *(*int32)(unsafe.Add(a, uint32(e)+280))
	jf = 2
	jg = sk + dE<<(uint(jf)%32)
	sl = *(*int32)(unsafe.Add(a, uint32(jg)))
	sm = int32(*(*int16)(unsafe.Add(a, uint32(c+4))))
	*(*int32)(unsafe.Add(a, uint32(jg))) = sl + sm
	sn = *(*int32)(unsafe.Add(a, uint32(sj&63<<(uint(jf)%32))+uint32(_consts[5])))
	c = c + 8
	i = sn
	goto a
c2:
	i7 = 2
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	i8 = *(*int32)(unsafe.Add(a, uint32(sh&63<<(uint(i7)%32))+uint32(_consts[5])))
	i9 = c + 8
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(c+i7))))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if uint32(jb) < uint32(ja) {
		c = i9
		i = i8
		goto a
	}
	dC = ja
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dD = dC & 65535
	if uint32(jc) <= uint32(dD) {
		goto d3
	}
	si = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(si+dD<<2))) = -1
	jd = dC + 1
	if uint32(jd&65535) <= uint32(jb) {
		dC = jd
		goto fO
	}
	c = i9
	i = i8
	goto a
c1:
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(i5) <= uint32(dB) {
		H = i5
		I = dB
		goto d
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	se = *(*int32)(unsafe.Add(a, uint32(e)+280))
	i6 = 2
	sf = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(se+dB<<(uint(i6)%32)))) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(sd&63<<(uint(i6)%32))+uint32(_consts[5])))
	c = c + 8
	i = sg
	goto a
c0:
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(i1) <= uint32(dz) {
		H = i1
		I = dz
		goto d
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	i2 = 2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2&63<<(uint(i2)%32))+uint32(_consts[5])))
	r4 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4+dz<<(uint(i2)%32))))
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i3 == r6 {
		goto fP
	}
	i4 = i3
fQ:
	dA = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dA
	if dA == 0 {
		goto j
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(r9+dA<<2-4))) = r5
	sa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if sa < 16777217 {
		c = c + 8
		i = r3
		goto a
	}
	sb = *(*int32)(unsafe.Add(a, uint32(p)+24))
	sc = 1
	*(*uint8)(unsafe.Add(a, uint32(sb)+1144)) = uint8(sc)
	ar = -1
	goto i
cZ:
	rS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT&63<<2)+uint32(_consts[5])))
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	rV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if iZ == rV {
		goto fR
	}
	i0 = iZ
fS:
	dy = i0 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dy
	if dy == 0 {
		goto j
	}
	rY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(rY+dy<<2-4))) = rS
	rZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if rZ < 16777217 {
		c = c + 8
		i = rU
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(r0)+1144)) = uint8(r1)
	ar = -1
	goto i
cY:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ&63<<2)+uint32(_consts[5])))
	iW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	rL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if iW == rL {
		goto fT
	}
	iX = iW
fU:
	dx = iX + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dx
	if dx == 0 {
		goto j
	}
	iY = 4
	rO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(rO+dx<<2-iY))) = g
	rP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if rP < 16777217 {
		c = c + iY
		i = rK
		goto a
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	rR = 1
	*(*uint8)(unsafe.Add(a, uint32(rQ)+1144)) = uint8(rR)
	ar = -1
	goto i
fT:
	m.StepsLeft = b - 1
	rM = Fn11123(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if rM == 0 {
		goto m
	}
	rN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iX = rN
	goto fU
fR:
	m.StepsLeft = b - 1
	rW = Fn11123(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if rW == 0 {
		goto m
	}
	rX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i0 = rX
	goto fS
fP:
	m.StepsLeft = b - 1
	r7 = Fn11123(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		goto m
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i4 = r8
	goto fQ
fM:
	bF = dJ - bE
	sD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(sD-bE) < uint32(bF) {
		goto fV
	}
	jp = bE
fW:
	sG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jq = 2
	bG = sG + jp<<(uint(jq)%32)
	jr = bG + bF<<(uint(jq)%32)
	js = bG + 4
	if uint32(js) < uint32(jr) {
		goto fX
	}
	jt = js
fY:
	ju = (jt+(bG^-1))&-4 + 4
	if ju != 0 {
		goto fZ
	}
f0:
	sH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jv = sH + bF
	goto fN
fV:
	m.StepsLeft = b - 1
	sE = Fn11123(m, e+12, bF, 128)
	a = m.M
	b = m.StepsLeft
	if sE == 0 {
		goto d4
	}
	sF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jp = sF
	goto fW
fX:
	jt = jr
	goto fY
fZ:
	base.MemoryFill(m, bG, int32(0), ju)
	goto f0
fq:
	sM = int32(*(*int16)(unsafe.Add(a, uint32(c+2))))
	ar = sM
	goto i
f1:
	*(*int32)(unsafe.Add(a, uint32(N)+104)) = dL
	jE = 0
	goto fv
fr:
	sO = *(*int32)(unsafe.Add(a, uint32(N)+100))
	if uint32(sO) < uint32(e) {
		goto f1
	}
	goto fs
ft:
	jC = 2
	sP = *(*int32)(unsafe.Add(a, uint32(N)+112))
	jD = *(*int32)(unsafe.Add(a, uint32(sP)+568))
	if jD == 0 {
		dM = jC
		goto aJ
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(jB)+296))
	if sQ != jD {
		dM = jC
		goto aJ
	}
	goto fu
ad:
	m.StepsLeft = b - 1
	Y = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto y
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dV
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(dV)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Y))) = p
	*(*int32)(unsafe.Add(a, uint32(aA))) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	dW = Y
	dX = dV
	goto fy
ae:
	m.StepsLeft = b - 1
	Z = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto y
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = dY
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	*(*int32)(unsafe.Add(a, uint32(aB))) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	dZ = Z
	d0 = dY
	goto fz
fB:
	bN = 0
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if ed == bN {
		bO = bN
		goto ah
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+8)))
	if tk&1 != 0 {
		bO = bN
		goto ah
	}
	ee = ed
	j1 = bN
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ef = tl + j1
	eg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if eg == 0 {
		bO = ef
		goto ah
	}
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+8)))
	if tm&1 == 0 {
		ee = eg
		j1 = ef
		goto f2
	}
	bO = ef
ah:
	aZ = bO - aV
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ab == 0 {
		goto D
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if tn&1 != 0 {
		goto D
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if uint32(eh) <= uint32(aZ) {
		goto f4
	}
	if aZ == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = eh - aZ
D:
	bP = 0
	ei = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ei == bP {
		bQ = bP
		goto ai
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+8)))
	if tq&1 != 0 {
		bQ = bP
		goto ai
	}
	ej = ei
	j4 = bP
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tr = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = tr + j4
	el = *(*int32)(unsafe.Add(a, uint32(ej)))
	if el == 0 {
		bQ = ek
		goto ai
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(el)+8)))
	if ts&1 == 0 {
		ej = el
		j4 = ek
		goto f5
	}
	bQ = ek
ai:
	a0 = bQ - aW
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z == 0 {
		goto E
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if tt&1 != 0 {
		goto E
	}
	bR = z + 12
	em = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(em) <= uint32(a0) {
		goto f7
	}
	if a0 == 0 {
		goto E
	}
	kc = a0
	kd = em
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = bR + kd<<2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = 0
	if kf != 0 {
		goto f9
	}
ga:
	tA = *(*int32)(unsafe.Add(a, uint32(bR)))
	kg = 1
	kh = tA - kg
	*(*int32)(unsafe.Add(a, uint32(bR))) = kh
	ki = kc - kg
	if ki != 0 {
		kc = ki
		kd = kh
		goto f8
	}
E:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ep == 0 {
		goto j
	}
	tB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kj = 2
	tC = *(*int32)(unsafe.Add(a, uint32(tB+ep<<(uint(kj)%32)-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ep - 1
	kk = tC + l
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	tE = *(*int32)(unsafe.Add(a, uint32(tD&63<<(uint(kj)%32))+uint32(_consts[5])))
	c = kk
	i = tE
	iV = jy
	goto a
fA:
	s0 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	s1 = 1
	*(*uint8)(unsafe.Add(a, uint32(s0)+1144)) = uint8(s1)
	goto fC
fF:
	s7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = jK
	s8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(jK)+4)) = s8
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	jL = aX - d5
	if jL != 0 {
		aX = jL
		goto fE
	}
	goto B
fI:
	td = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(td))) = jN
	te = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(jN)+4)) = te
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = y
	jO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if jO != 0 {
		goto gb
	}
gc:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if tg != 0 {
		goto aK
	}
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	if ec == y {
		goto aK
	}
	th = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(th))) = ec
	ti = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ti
aK:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	jT = aY - ea
	if jT != 0 {
		aY = jT
		goto fH
	}
	goto C
gb:
	jP = 0
	bM = y + 16
	jQ = jO
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	if jR != 0 {
		goto ge
	}
	eb = jQ
gf:
	jS = jP + 1
	if uint32(jS) < uint32(eb) {
		jP = jS
		bM = bM + 4
		jQ = eb
		goto gd
	}
	goto gc
ge:
	m.StepsLeft = b - 1
	Fn1062(m, jR)
	a = m.M
	b = m.StepsLeft
	tf = *(*int32)(unsafe.Add(a, uint32(bL)))
	eb = tf
	goto gf
fK:
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
	goto fL
f4:
	to = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(to))) = j2
	tp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = tp
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	j3 = aZ - eh
	if j3 != 0 {
		aZ = j3
		goto f3
	}
	goto D
f7:
	tu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = j5
	tv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(j5)+4)) = tv
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	j6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if j6 != 0 {
		goto gg
	}
gh:
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if tx != 0 {
		goto aL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if eo == z {
		goto aL
	}
	ty = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(ty))) = eo
	tz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = tz
aL:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	kb = a0 - em
	if kb != 0 {
		a0 = kb
		goto f6
	}
	goto E
gg:
	j7 = 0
	bS = z + 16
	j8 = j6
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	if j9 != 0 {
		goto gj
	}
	en = j8
gk:
	ka = j7 + 1
	if uint32(ka) < uint32(en) {
		j7 = ka
		bS = bS + 4
		j8 = en
		goto gi
	}
	goto gh
gj:
	m.StepsLeft = b - 1
	Fn1062(m, j9)
	a = m.M
	b = m.StepsLeft
	tw = *(*int32)(unsafe.Add(a, uint32(bR)))
	en = tw
	goto gk
f9:
	m.StepsLeft = b - 1
	Fn1062(m, kf)
	a = m.M
	b = m.StepsLeft
	goto ga
fo:
	tL = *(*int32)(unsafe.Add(a, uint32(e)+548))
	tM = *(*int32)(unsafe.Add(a, uint32(e)+280))
	base.MemoryCopy(m, tL, tM, km)
	goto fp
fn:
	tW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	kq = l + tW
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = et - 1
	tY = *(*int32)(unsafe.Add(a, uint32(tX&63<<2)+uint32(_consts[5])))
	c = kq
	i = tY
	goto a
fl:
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kr = k
	eu = l + t2
	goto fm
fj:
	uc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kt = k
	ev = l + uc
	goto fk
fh:
	um = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kv = k
	ew = l + um
	goto fi
ff:
	uw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ex = l + uw
	goto fg
fd:
	uA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ey = l + uA
	goto fe
fb:
	uE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ez = l + uE
	goto fc
e9:
	uI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eA = l + uI
	goto fa
e7:
	uN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eB = l + uN
	goto e8
e5:
	uS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eC = l + uS
	goto e6
e3:
	uX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eD = l + uX
	goto e4
e1:
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eE = l + u2
	goto e2
eZ:
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eF = l + u8
	goto e0
aI:
	eG = c + 12
	goto eY
gl:
	eH = c + 12
	goto eX
eV:
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(k) <= uint32(vh) {
		goto gl
	}
	goto eW
eT:
	vm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = l + vm
	goto eU
eR:
	vq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eJ = l + vq
	goto eS
eP:
	vu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eK = l + vu
	goto eQ
eN:
	eM = l + vx
	goto eO
eL:
	eO = c + 12
	goto eM
eJ:
	eQ = l + vJ
	goto eK
aM:
	kH = l + vP
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	vT = *(*int32)(unsafe.Add(a, uint32(vS&63<<2)+uint32(_consts[5])))
	c = kH
	i = vT
	goto a
gm:
	vP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	kB = g + bV
	if r < kB {
		goto aM
	}
	eT = 0
	if bV == eT {
		eX = eT
		goto aN
	}
	eU = eS + q
	eV = g + q
	kC = bV
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if kD == kE {
		goto gp
	}
	eX = kD - kE
aN:
	if eX != 0 {
		goto aM
	}
	kG = kB
	goto eI
eG:
	vO = *(*int32)(unsafe.Add(a, uint32(kA+eR<<2)))
	bV = vO - eS
	if 0 < bV {
		goto gm
	}
	goto eH
gp:
	eW = 1
	kF = kC - eW
	if kF != 0 {
		eU = eU + eW
		eV = eV + eW
		kC = kF
		goto gn
	}
	eX = eT
	goto aN
aO:
	kO = l + vV
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	vZ = *(*int32)(unsafe.Add(a, uint32(vY&63<<2)+uint32(_consts[5])))
	c = kO
	i = vZ
	goto a
gq:
	vV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e0 = g - bY
	if e0 < 0 {
		goto aO
	}
	e1 = 0
	if bY == e1 {
		e5 = e1
		goto aP
	}
	e2 = eZ + q
	e3 = e0 + q
	kJ = bY
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if kK == kL {
		goto gs
	}
	e5 = kK - kL
aP:
	if e5 != 0 {
		goto aO
	}
	kN = e0
	goto eF
eD:
	vU = *(*int32)(unsafe.Add(a, uint32(kI+eY<<2)))
	bY = vU - eZ
	if 0 < bY {
		goto gq
	}
	goto eE
gs:
	e4 = 1
	kM = kJ - e4
	if kM != 0 {
		e2 = e2 + e4
		e3 = e3 + e4
		kJ = kM
		goto gr
	}
	e5 = e1
	goto aP
ex:
	wf = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fs = l + wf
	goto ey
ev:
	ft = c + 8
	goto ew
et:
	wp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fu = l + wp
	goto eu
aQ:
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	wx = *(*int32)(unsafe.Add(a, uint32(ww&63<<2)+uint32(_consts[5])))
	c = fv
	i = wx
	goto a
k:
	fv = ws + l
	goto aQ
f:
	fv = c + 8
	goto aQ
es:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))))
	if wv == 0 {
		goto k
	}
	goto f
aR:
	if k == 160 {
		goto f
	}
	goto k
gt:
	if int32(1)<<(uint(ls)%32)&8388639 != 0 {
		goto f
	}
	goto aR
eq:
	switch k - 10 {
	case 0, 3:
		goto f
	default:
		goto k
	}
em:
	switch k - 10 {
	case 0, 3:
		goto k
	default:
		goto f
	}
en:
	if uint32(k-58) < 4294967286 {
		goto f
	}
	goto k
ep:
	if uint32(k-48) < 10 {
		goto f
	}
	goto k
eo:
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))))
	if wu == 0 {
		goto f
	}
	goto k
er:
	ls = k - 9
	if uint32(ls) <= 23 {
		goto gt
	}
	goto aR
ek:
	wz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	wB = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	wC = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	cd = g
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cd+(q+wB)))))
	if fw == wA {
		goto gv
	}
	fx = wC + cd
	if uint32(lt+fx) < uint32(r) {
		cd = fx
		goto gu
	}
	lv = fx
	lw = fw
	goto el
gv:
	lu = l + wz
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	wE = *(*int32)(unsafe.Add(a, uint32(wD&63<<2)+uint32(_consts[5])))
	c = lu
	g = cd
	k = fw
	i = wE
	goto a
ei:
	wI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wK = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	wL = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	ce = g
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ce+(q+wK)))))
	if wM == wJ&fy {
		goto gx
	}
	fz = ce + wL
	if uint32(ly+fz) < uint32(r) {
		ce = fz
		goto gw
	}
	lA = fz
	lB = fy
	goto ej
gx:
	lz = l + wI
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	wO = *(*int32)(unsafe.Add(a, uint32(wN&63<<2)+uint32(_consts[5])))
	c = lz
	g = ce
	k = fy
	i = wO
	goto a
eg:
	wS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wT = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	wU = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	cf = g
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+(q+wT)))))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+int32(uint32(cg)>>3)&15))))
	if int32(uint32(wV)>>(uint(cg&7)%32))&1 != 0 {
		goto gz
	}
	fA = wU + cf
	if uint32(lD+fA) < uint32(r) {
		cf = fA
		goto gy
	}
	lF = fA
	lG = cg
	goto eh
gz:
	lE = l + wS
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	wX = *(*int32)(unsafe.Add(a, uint32(wW&63<<2)+uint32(_consts[5])))
	c = lE
	g = cf
	k = cg
	i = wX
	goto a
ee:
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	w2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	w3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	a1 = g
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(a1+(q+w2)))))
	if uint32(w1) < uint32(aC) {
		goto gB
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+int32(uint32(aC)>>3)&15))))
	if int32(uint32(w6)>>(uint(aC&7)%32))&1 == 0 {
		goto gC
	}
	fB = w3 + a1
	if uint32(lI+fB) < uint32(r) {
		a1 = fB
		goto gA
	}
	lM = fB
	lN = aC
	goto ef
gB:
	lK = lJ + l
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4&63<<2)+uint32(_consts[5])))
	c = lK
	g = a1
	k = aC
	i = w5
	goto a
gC:
	lL = lJ + l
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(lL))))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7&63<<2)+uint32(_consts[5])))
	c = lL
	g = a1
	k = aC
	i = w8
	goto a
ec:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	xc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	xe = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	xf = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	a2 = g
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+(q+xe)))))
	if a3 == xd {
		goto gE
	}
	if a3 == xc {
		goto gF
	}
	fC = xf + a2
	if uint32(lP+fC) < uint32(r) {
		a2 = fC
		goto gD
	}
	lT = fC
	lU = a3
	goto ed
gE:
	lR = lQ + l
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	xh = *(*int32)(unsafe.Add(a, uint32(xg&63<<2)+uint32(_consts[5])))
	c = lR
	g = a2
	k = a3
	i = xh
	goto a
gF:
	lS = lQ + l
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	xj = *(*int32)(unsafe.Add(a, uint32(xi&63<<2)+uint32(_consts[5])))
	c = lS
	g = a2
	k = a3
	i = xj
	goto a
ea:
	xn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	xp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	xq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	xr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	xs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	xt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xv = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	xw = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	a4 = g
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(a4+(q+xv))))
	if xu != aD&xt {
		goto aS
	}
	if aD&xr == xs {
		goto gH
	}
	if xq != aD&xp {
		goto aS
	}
	lY = l + xn
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	xA = *(*int32)(unsafe.Add(a, uint32(xz&63<<2)+uint32(_consts[5])))
	c = lY
	g = a4
	k = aD
	i = xA
	goto a
gI:
	lZ = fD
	l5 = aD
	goto eb
aS:
	fD = xw + a4
	if uint32(lW+fD) < uint32(r) {
		a4 = fD
		goto gG
	}
	goto gI
gH:
	lX = l + xo
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	xy = *(*int32)(unsafe.Add(a, uint32(xx&63<<2)+uint32(_consts[5])))
	c = lX
	g = a4
	k = aD
	i = xy
	goto a
d7:
	mc = l + xT
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	xX = *(*int32)(unsafe.Add(a, uint32(xW&63<<2)+uint32(_consts[5])))
	c = mc
	g = G
	k = fG
	i = xX
	goto a
az:
	ch = G + xF
	l8 = mh
	goto d5
d8:
	me = l + xN
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	xZ = *(*int32)(unsafe.Add(a, uint32(xY&63<<2)+uint32(_consts[5])))
	c = me
	g = G
	k = aq
	i = xZ
	goto a
d9:
	mf = l + xK
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0&63<<2)+uint32(_consts[5])))
	c = mf
	g = G
	k = aq
	i = x1
	goto a
dZ:
	m.StepsLeft = b - 1
	Fn1062(m, mn)
	a = m.M
	b = m.StepsLeft
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn1062(m, mo)
	a = m.M
	b = m.StepsLeft
	goto d2
bq:
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(aU+ao<<1-2))))
	mq = yr
	goto br
gJ:
	c7 = at
	goto ax
bt:
	mz = 0
	goto bz
gK:
	yy = m.G0
	ad = yy - 1056
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 8453548
	fJ = ad + 32
	m.StepsLeft = b - 1
	Fn3720(m, fJ, 8452071, ad+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ad))) = fJ
	yz = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn973(m, yz, 8631474, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fJ
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	yu = Fn11123(m, f+280, F, 128)
	a = m.M
	b = m.StepsLeft
	if yu == 0 {
		goto gK
	}
	yv = *(*int32)(unsafe.Add(a, uint32(f)+280))
	yw = *(*int32)(unsafe.Add(a, uint32(f)+284))
	mu = 2
	mv = yv + yw<<(uint(mu)%32)
	cp = mv
	fI = mv + F<<(uint(mu)%32)
	goto bu
bv:
	mx = fI
	goto bw
bx:
	base.MemoryFill(m, cp, int32(255), my)
	goto by
p:
	Fe = m.G0
	c6 = Fe - 16
	m.G0 = c6
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(c6))) = aR
	m.StepsLeft = b - 1
	Ff = Fn10873(m, 8584077, c6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Ff
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fc = m.G0
	c5 = Fc - 16
	m.G0 = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c5))) = aP
	m.StepsLeft = b - 1
	Fd = Fn10873(m, 8584077, c5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Fd
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fa = m.G0
	c4 = Fa - 16
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c4))) = K
	m.StepsLeft = b - 1
	Fb = Fn10873(m, 8584077, c4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Fb
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qC = 0
	E8 = m.G0
	c3 = E8 - 16
	m.G0 = c3
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = qC
	*(*int32)(unsafe.Add(a, uint32(c3))) = qC
	m.StepsLeft = b - 1
	E9 = Fn10873(m, 8584077, c3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = E9
	base.Wasm_trap_unreachable()
	for {
	}
h:
	qA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if mA != qA {
		goto gL
	}
gM:
	qB = *(*int32)(unsafe.Add(a, uint32(f)+280))
	if co != qB {
		goto gN
	}
gO:
	m.G0 = f + 560
	goto gJ
gP:
	aP = cW
	aQ = cV
	goto q
aj:
	qz = o + Dj
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(qz))))
	E7 = *(*int32)(unsafe.Add(a, uint32(E6&63<<2)+uint32(_consts[3])))
	d = qz
	j = E7
	goto b
ak:
	qy = o + CO
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(qy))))
	E5 = *(*int32)(unsafe.Add(a, uint32(E4&63<<2)+uint32(_consts[3])))
	d = qy
	j = E5
	goto b
gQ:
	E2 = m.G0
	ai = E2 - 1056
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 8498611
	ia = ai + 32
	m.StepsLeft = b - 1
	Fn3720(m, ia, 8452071, ai+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ai))) = ia
	E3 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn973(m, E3, 8631474, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ia
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	E0 = m.G0
	c2 = E0 - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = mT
	*(*int32)(unsafe.Add(a, uint32(c2))) = fQ
	m.StepsLeft = b - 1
	E1 = Fn10873(m, 8584077, c2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = E1
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	qx = 2
	EX = int32(*(*int16)(unsafe.Add(a, uint32(d+qx))))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	EZ = *(*int32)(unsafe.Add(a, uint32(EY&63<<(uint(qx)%32))+uint32(_consts[3])))
	d = d + 4
	h = h + EX
	j = EZ
	goto b
cv:
	qr = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	qs = h + qr
	if uint32(v) <= uint32(qs) {
		h9 = n
		c1 = h
		goto aT
	}
	ER = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	h7 = h
	qt = qs
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = 1
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(u+qt<<(uint(qu)%32)))))
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+int32(uint32(c0)>>3)&15))))
	if int32(uint32(ES)>>(uint(c0&7)%32))&qu != 0 {
		h9 = c0
		c1 = h7
		goto aT
	}
	h8 = h7 + ER
	qv = h8 + qr
	if uint32(qv) < uint32(v) {
		h7 = h8
		qt = qv
		goto gS
	}
	h9 = c0
	c1 = h8
aT:
	ET = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(v) <= uint32(c1+ET) {
		goto gT
	}
	goto x
cu:
	EN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(EN+h) < uint32(v) {
		goto x
	}
	EO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	qq = o + EO
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(qq))))
	EQ = *(*int32)(unsafe.Add(a, uint32(EP&63<<2)+uint32(_consts[3])))
	d = qq
	j = EQ
	goto b
ct:
	EF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(qg+h) < uint32(v) {
		goto gU
	}
	qn = n
	qo = h
gV:
	qp = EF + o
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(qp))))
	EM = *(*int32)(unsafe.Add(a, uint32(EL&63<<2)+uint32(_consts[3])))
	n = qn
	d = qp
	h = qo
	j = EM
	goto b
cs:
	Ev = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(p8+h) < uint32(v) {
		goto gW
	}
	qd = n
	qe = h
gX:
	qf = o + Ev
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(qf))))
	EE = *(*int32)(unsafe.Add(a, uint32(ED&63<<2)+uint32(_consts[3])))
	n = qd
	d = qf
	h = qe
	j = EE
	goto b
cr:
	En = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(p2+h) < uint32(v) {
		goto gY
	}
	p5 = n
	p6 = h
gZ:
	p7 = En + o
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(p7))))
	Eu = *(*int32)(unsafe.Add(a, uint32(Et&63<<2)+uint32(_consts[3])))
	n = p5
	d = p7
	h = p6
	j = Eu
	goto b
cq:
	Ee = *(*int32)(unsafe.Add(a, uint32(d)+20))
	pW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(pW+h) < uint32(v) {
		goto g0
	}
	pZ = n
	p0 = h
g1:
	p1 = Ee + o
	El = int32(*(*uint8)(unsafe.Add(a, uint32(p1))))
	Em = *(*int32)(unsafe.Add(a, uint32(El&63<<2)+uint32(_consts[3])))
	n = pZ
	d = p1
	h = p0
	j = Em
	goto b
cp:
	D7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(pO+h) < uint32(v) {
		goto g2
	}
	pT = n
	pU = h
g3:
	pV = o + D7
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(pV))))
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec&63<<2)+uint32(_consts[3])))
	n = pT
	d = pV
	h = pU
	j = Ed
	goto b
co:
	D1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch D2 - 42 {
	case 0:
		goto c
	default:
		goto x
	case 4:
		goto g4
	case 26:
		goto g5
	case 45:
		goto g6
	case 58:
		goto g7
	case 68:
		goto g8
	case 73:
		goto g9
	case 77:
		goto ha
	}
cn:
	DX = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	pL = h + DX
	pM = 0
	if base.B2i32(pL < v)&base.B2i32(pM <= pL) == pM {
		goto hb
	}
	hL = d + 8
hc:
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ&63<<2)+uint32(_consts[3])))
	d = hL
	j = D0
	goto b
cm:
	pG = 2
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	pH = *(*int32)(unsafe.Add(a, uint32(DV&63<<(uint(pG)%32))+uint32(_consts[3])))
	pI = d + 4
	pJ = int32(*(*int16)(unsafe.Add(a, uint32(d+pG))))
	if v-h <= pJ {
		d = pI
		j = pH
		goto b
	}
	pK = v - pJ
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(u-mB+pK<<1))))
	n = DW
	d = pI
	h = pK
	j = pH
	goto b
cl:
	DR = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	if 0-DR == h {
		goto hd
	}
	DS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hK = o + DS
he:
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	DU = *(*int32)(unsafe.Add(a, uint32(DT&63<<2)+uint32(_consts[3])))
	d = hK
	j = DU
	goto b
ck:
	DN = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	if 0-DN == h {
		goto hf
	}
	hJ = d + 8
hg:
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP&63<<2)+uint32(_consts[3])))
	d = hJ
	j = DQ
	goto b
cj:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(cV) <= uint32(cW) {
		goto gP
	}
	hE = cW + 1
	if uint32(cV) <= uint32(hE) {
		aR = hE
		aS = cV
		goto p
	}
	pD = *(*int32)(unsafe.Add(a, uint32(f)+280))
	hF = *(*int32)(unsafe.Add(a, uint32(pD+cW<<2)))
	if 0 <= hF {
		goto hh
	}
hi:
	pE = h
hj:
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	DK = *(*int32)(unsafe.Add(a, uint32(DJ&63<<2)+uint32(_consts[3])))
	d = d + 8
	h = pE
	j = DK
	goto b
ci:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(cQ) <= uint32(cR) {
		aP = cR
		aQ = cQ
		goto q
	}
	hx = cR + 1
	if uint32(cQ) <= uint32(hx) {
		aR = hx
		aS = cQ
		goto p
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(f)+280))
	hy = *(*int32)(unsafe.Add(a, uint32(o9+cR<<2)))
	if hy < 0 {
		hD = h
		goto aU
	}
	Di = *(*int32)(unsafe.Add(a, uint32(o9+hx<<2)))
	bl = Di - hy
	if bl <= 0 {
		hD = h
		goto aU
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	pa = 0
	hz = h - bl
	if hz < pa {
		goto aj
	}
	pb = 1
	pc = u + hz<<(uint(pb)%32)
	pd = u + hy<<(uint(pb)%32)
	aM = pa
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = 1
	S = aM + pe
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(pd+aM<<(uint(pe)%32)))))
	if bm&64512 != 55296 {
		t = bm
		aN = S
		goto al
	}
	if S == bl {
		t = bm
		aN = S
		goto al
	}
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(pd+S<<1))))
	if pf&64512 != 56320 {
		t = bm
		aN = S
		goto al
	}
	t = bm<<10 + pf - 56613888
	aN = aM + 2
al:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(pc+aM<<1))))
	if base.B2i32(S == bl)|base.B2i32(cS&64512 != 55296) != 0 {
		hA = S
		x = cS
		goto aV
	}
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(pc+S<<1))))
	if pg&64512 != 56320 {
		hA = S
		x = cS
		goto aV
	}
	hA = aM + 2
	x = cS<<10 + pg - 56613888
aV:
	if hA != aN {
		goto aj
	}
	if x != t {
		goto hl
	}
hm:
	if aN < bl {
		aM = aN
		goto hk
	}
	hD = hz
aU:
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	DF = *(*int32)(unsafe.Add(a, uint32(DE&63<<2)+uint32(_consts[3])))
	d = d + 8
	h = hD
	j = DF
	goto b
ch:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(cO) <= uint32(cP) {
		aP = cP
		aQ = cO
		goto q
	}
	ht = cP + 1
	if uint32(cO) <= uint32(ht) {
		aR = ht
		aS = cO
		goto p
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(f)+280))
	hu = *(*int32)(unsafe.Add(a, uint32(o5+cP<<2)))
	if 0 <= hu {
		goto hn
	}
ho:
	o7 = h
hp:
	De = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	Df = *(*int32)(unsafe.Add(a, uint32(De&63<<2)+uint32(_consts[3])))
	d = d + 8
	h = o7
	j = Df
	goto b
cg:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(cJ) <= uint32(cK) {
		aP = cK
		aQ = cJ
		goto q
	}
	hn = cK + 1
	if uint32(cJ) <= uint32(hn) {
		aR = hn
		aS = cJ
		goto p
	}
	oB = *(*int32)(unsafe.Add(a, uint32(f)+280))
	ho = *(*int32)(unsafe.Add(a, uint32(oB+cK<<2)))
	if ho < 0 {
		hs = h
		goto aW
	}
	CN = *(*int32)(unsafe.Add(a, uint32(oB+hn<<2)))
	bb = CN - ho
	if bb <= 0 {
		hs = h
		goto aW
	}
	CO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	oC = h + bb
	if v < oC {
		goto ak
	}
	oD = 1
	oE = u + h<<(uint(oD)%32)
	oF = u + ho<<(uint(oD)%32)
	aK = 0
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = 1
	P = aK + oG
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(oF+aK<<(uint(oG)%32)))))
	if bc&64512 != 55296 {
		s = bc
		aL = P
		goto am
	}
	if P == bb {
		s = bc
		aL = P
		goto am
	}
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(oF+P<<1))))
	if oH&64512 != 56320 {
		s = bc
		aL = P
		goto am
	}
	s = bc<<10 + oH - 56613888
	aL = aK + 2
am:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(oE+aK<<1))))
	if base.B2i32(P == bb)|base.B2i32(cL&64512 != 55296) != 0 {
		hp = P
		w = cL
		goto aX
	}
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(oE+P<<1))))
	if oI&64512 != 56320 {
		hp = P
		w = cL
		goto aX
	}
	hp = aK + 2
	w = cL<<10 + oI - 56613888
aX:
	if hp != aL {
		goto ak
	}
	if w != s {
		goto hr
	}
hs:
	if aL < bb {
		aK = aL
		goto hq
	}
	hs = oC
aW:
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	Da = *(*int32)(unsafe.Add(a, uint32(C9&63<<2)+uint32(_consts[3])))
	d = d + 8
	h = hs
	j = Da
	goto b
cf:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(cH) <= uint32(cI) {
		aP = cI
		aQ = cH
		goto q
	}
	hd = cI + 1
	if uint32(cH) <= uint32(hd) {
		aR = hd
		aS = cH
		goto p
	}
	ot = *(*int32)(unsafe.Add(a, uint32(f)+280))
	he = *(*int32)(unsafe.Add(a, uint32(ot+cI<<2)))
	if 0 <= he {
		goto ht
	}
hu:
	oz = h
hv:
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	CK = *(*int32)(unsafe.Add(a, uint32(CJ&63<<2)+uint32(_consts[3])))
	d = d + 8
	h = oz
	j = CK
	goto b
ce:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(cF) <= uint32(cG) {
		aP = cG
		aQ = cF
		goto q
	}
	g4 = cG + 1
	if uint32(cF) <= uint32(g4) {
		aR = g4
		aS = cF
		goto p
	}
	ok = *(*int32)(unsafe.Add(a, uint32(f)+280))
	g5 = *(*int32)(unsafe.Add(a, uint32(ok+cG<<2)))
	if 0 <= g5 {
		goto hw
	}
hx:
	or = h
hy:
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	CE = *(*int32)(unsafe.Add(a, uint32(CD&63<<2)+uint32(_consts[3])))
	d = d + 8
	h = or
	j = CE
	goto b
cd:
	oj = *(*int32)(unsafe.Add(a, uint32(f)+284))
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(oj) <= uint32(g2) {
		J = oj
		K = g2
		goto e
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Cx = *(*int32)(unsafe.Add(a, uint32(f)+280))
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx+g2<<2)))
	if Cy == h {
		goto hz
	}
	g3 = d + 8
hA:
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	CA = *(*int32)(unsafe.Add(a, uint32(Cz&63<<2)+uint32(_consts[3])))
	d = g3
	j = CA
	goto b
cc:
	oi = *(*int32)(unsafe.Add(a, uint32(f)+284))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(oi) <= uint32(g0) {
		J = oi
		K = g0
		goto e
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Cr = *(*int32)(unsafe.Add(a, uint32(f)+280))
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr+g0<<2)))
	Ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Cs < Ct {
		goto hB
	}
	g1 = o + Cq
hC:
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu&63<<2)+uint32(_consts[3])))
	d = g1
	j = Cv
	goto b
cb:
	oh = *(*int32)(unsafe.Add(a, uint32(f)+284))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(oh) <= uint32(gY) {
		J = oh
		K = gY
		goto e
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(f)+280))
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl+gY<<2)))
	Cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Cm < Cn {
		goto hD
	}
	gZ = d + 12
hE:
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co&63<<2)+uint32(_consts[3])))
	d = gZ
	j = Cp
	goto b
ca:
	Cg = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(Cg) < uint32(n) {
		goto hF
	}
	gX = d + 8
hG:
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci&63<<2)+uint32(_consts[3])))
	d = gX
	j = Cj
	goto b
b9:
	Cc = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(n) < uint32(Cc) {
		goto hH
	}
	gW = d + 8
hI:
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce&63<<2)+uint32(_consts[3])))
	d = gW
	j = Cf
	goto b
b8:
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(n)>>3)&15)+8)))
	if int32(uint32(B8)>>(uint(n&7)%32))&1 != 0 {
		goto hJ
	}
	gV = d + 24
hK:
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca&63<<2)+uint32(_consts[3])))
	d = gV
	j = Cb
	goto b
b7:
	B3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(B3) <= uint32(n) {
		goto hL
	}
hM:
	B5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gU = o + B5
hN:
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	B7 = *(*int32)(unsafe.Add(a, uint32(B6&63<<2)+uint32(_consts[3])))
	d = gU
	j = B7
	goto b
b6:
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(n) < uint32(BY) {
		goto aY
	}
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(BZ) < uint32(n) {
		goto aY
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gT = o + B0
hO:
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	B2 = *(*int32)(unsafe.Add(a, uint32(B1&63<<2)+uint32(_consts[3])))
	d = gT
	j = B2
	goto b
b5:
	BS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	BT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	BU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if BS != BT&(n-BU) {
		goto hP
	}
	gS = d + 12
hQ:
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	BX = *(*int32)(unsafe.Add(a, uint32(BW&63<<2)+uint32(_consts[3])))
	d = gS
	j = BX
	goto b
b4:
	BN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	BO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if BN != BO&n {
		goto hR
	}
	gR = d + 12
hS:
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	BR = *(*int32)(unsafe.Add(a, uint32(BQ&63<<2)+uint32(_consts[3])))
	d = gR
	j = BR
	goto b
b3:
	BI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if BI != BJ&n {
		goto hT
	}
	gQ = d + 16
hU:
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	BM = *(*int32)(unsafe.Add(a, uint32(BL&63<<2)+uint32(_consts[3])))
	d = gQ
	j = BM
	goto b
b2:
	BD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	BE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if BD == BE&n {
		goto hV
	}
	gP = d + 12
hW:
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	BH = *(*int32)(unsafe.Add(a, uint32(BG&63<<2)+uint32(_consts[3])))
	d = gP
	j = BH
	goto b
b1:
	By = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if By == Bz&n {
		goto hX
	}
	gO = d + 16
hY:
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	BC = *(*int32)(unsafe.Add(a, uint32(BB&63<<2)+uint32(_consts[3])))
	d = gO
	j = BC
	goto b
b0:
	Bu = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Bu != n {
		goto hZ
	}
	gN = d + 8
h0:
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw&63<<2)+uint32(_consts[3])))
	d = gN
	j = Bx
	goto b
bZ:
	Bq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n != Bq {
		goto h1
	}
	gM = d + 12
h2:
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs&63<<2)+uint32(_consts[3])))
	d = gM
	j = Bt
	goto b
bY:
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Bm == n {
		goto h3
	}
	gL = d + 8
h4:
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo&63<<2)+uint32(_consts[3])))
	d = gL
	j = Bp
	goto b
bX:
	Bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n == Bi {
		goto h5
	}
	gK = d + 12
h6:
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk&63<<2)+uint32(_consts[3])))
	d = gK
	j = Bl
	goto b
bW:
	Be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(v) <= uint32(Be+h) {
		goto h7
	}
	goto x
bV:
	oe = 1
	of = 2
	Ba = int32(*(*int16)(unsafe.Add(a, uint32(d+of))))
	Bb = *(*int32)(unsafe.Add(a, uint32(u+h<<(uint(oe)%32)+Ba<<(uint(oe)%32))))
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc&63<<(uint(of)%32))+uint32(_consts[3])))
	n = Bb
	d = d + 4
	j = Bd
	goto b
bU:
	A4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(v) <= uint32(A4+h) {
		goto h8
	}
	oc = 1
	A6 = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	A7 = *(*int32)(unsafe.Add(a, uint32(u+h<<(uint(oc)%32)+A6<<(uint(oc)%32))))
	od = A7
	gJ = d + 12
h9:
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8&63<<2)+uint32(_consts[3])))
	n = od
	d = gJ
	j = A9
	goto b
bT:
	oa = 1
	ob = 2
	A0 = int32(*(*int16)(unsafe.Add(a, uint32(d+ob))))
	A1 = int32(*(*uint16)(unsafe.Add(a, uint32(u+h<<(uint(oa)%32)+A0<<(uint(oa)%32)))))
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A3 = *(*int32)(unsafe.Add(a, uint32(A2&63<<(uint(ob)%32))+uint32(_consts[3])))
	n = A1
	d = d + 4
	j = A3
	goto b
bS:
	AU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(v) <= uint32(AU+h) {
		goto ia
	}
	n8 = 1
	AW = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	AX = int32(*(*uint16)(unsafe.Add(a, uint32(u+h<<(uint(n8)%32)+AW<<(uint(n8)%32)))))
	n9 = AX
	gI = d + 12
ib:
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	AZ = *(*int32)(unsafe.Add(a, uint32(AY&63<<2)+uint32(_consts[3])))
	n = n9
	d = gI
	j = AZ
	goto b
bR:
	gH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if gH == 0 {
		goto l
	}
	AN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	AO = *(*int32)(unsafe.Add(a, uint32(AN+gH<<2-4)))
	if AO == h {
		goto ic
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	AT = *(*int32)(unsafe.Add(a, uint32(AS&63<<2)+uint32(_consts[3])))
	d = d + 8
	j = AT
	goto b
bQ:
	n5 = 2
	AJ = int32(*(*int16)(unsafe.Add(a, uint32(d+n5))))
	AK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n6 = o + AK
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	AM = *(*int32)(unsafe.Add(a, uint32(AL&63<<(uint(n5)%32))+uint32(_consts[3])))
	d = n6
	h = h + AJ
	j = AM
	goto b
bP:
	AG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n4 = o + AG
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(n4))))
	AI = *(*int32)(unsafe.Add(a, uint32(AH&63<<2)+uint32(_consts[3])))
	d = n4
	j = AI
	goto b
bN:
	AD = *(*int32)(unsafe.Add(a, uint32(f)+556))
	n3 = AD << 2
	if n3 != 0 {
		goto id
	}
ie:
	at = 1
	goto h
bM:
	gE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if gE == 0 {
		goto l
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	gF = 2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay&63<<(uint(gF)%32))+uint32(_consts[3])))
	AA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	AB = *(*int32)(unsafe.Add(a, uint32(AA+gE<<(uint(gF)%32)-4)))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(d+gF))))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gE - 1
	n2 = *(*int32)(unsafe.Add(a, uint32(f)+284))
	if uint32(n2) <= uint32(gG) {
		J = n2
		K = gG
		goto e
	}
	AC = *(*int32)(unsafe.Add(a, uint32(f)+280))
	*(*int32)(unsafe.Add(a, uint32(AC+gG<<2))) = AB
	d = d + 4
	j = Az
	goto b
bL:
	nf = mC + 1
	if nf == 0 {
		goto ig
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(O)+104))
	ng = fY + 1
	*(*int32)(unsafe.Add(a, uint32(O)+104)) = ng
	zG = *(*int32)(unsafe.Add(a, uint32(O)+108))
	nh = base.B2i32(uint32(zG) <= uint32(ng))
	if nh == 0 {
		goto ih
	}
ii:
	ni = *(*int32)(unsafe.Add(a, uint32(O)+88))
	if ni != 0 {
		goto ij
	}
ik:
	fZ = 1
aZ:
	zK = *(*int32)(unsafe.Add(a, uint32(O+92+fZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(O)+104)) = fY
	nl = nh | base.B2i32(uint32(f) <= uint32(zK))
il:
	as = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if f0 == as {
		a5 = as
		goto an
	}
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+8)))
	if zL&1 != 0 {
		a5 = as
		goto an
	}
	f1 = f0
	nm = as
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zM = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	f2 = zM + nm
	f3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f3 == 0 {
		a5 = f2
		goto an
	}
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+8)))
	if zN&1 == 0 {
		f1 = f3
		nm = f2
		goto im
	}
	a5 = f2
an:
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if f4 == 0 {
		a6 = as
		goto ao
	}
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+8)))
	if zO&1 != 0 {
		a6 = as
		goto ao
	}
	nn = as
	f5 = f4
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zP = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f6 = zP + nn
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if f7 == 0 {
		a6 = f6
		goto ao
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+8)))
	if zQ&1 == 0 {
		nn = f6
		f5 = f7
		goto in
	}
	a6 = f6
ao:
	FQ = *(*int64)(unsafe.Add(a, uint32(mt)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aI == 0 {
		goto ap
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if zR&1 != 0 {
		goto ap
	}
	no = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if no == 30 {
		goto ap
	}
	f9 = aI
	ga = no
io:
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = ga + 1
	*(*int64)(unsafe.Add(a, uint32(f9+ga<<3)+16)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(D+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aJ == 0 {
		goto aq
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+8))))
	if zS&1 != 0 {
		goto aq
	}
	np = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if np == 30 {
		goto aq
	}
	gc = aJ
	gd = np
ip:
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = gd + 1
	*(*int64)(unsafe.Add(a, uint32(gc+gd<<3)+16)) = FR
	if nl != 0 {
		goto iq
	}
	zV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+1260))))
	if zV&8 == 0 {
		goto ir
	}
is:
	ct = 0
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if ge == ct {
		cu = ct
		goto ar
	}
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+8)))
	if zW&1 != 0 {
		cu = ct
		goto ar
	}
	gf = ge
	nq = ct
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zX = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	gg = zX + nq
	gh = *(*int32)(unsafe.Add(a, uint32(gf)))
	if gh == 0 {
		cu = gg
		goto ar
	}
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+8)))
	if zY&1 == 0 {
		gf = gh
		nq = gg
		goto it
	}
	cu = gg
ar:
	a7 = cu - a5
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ag == 0 {
		goto F
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if zZ&1 != 0 {
		goto F
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if uint32(gi) <= uint32(a7) {
		goto iv
	}
	if a7 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = gi - a7
F:
	cv = 0
	gj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gj == cv {
		cw = cv
		goto as
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+8)))
	if z2&1 != 0 {
		cw = cv
		goto as
	}
	gk = gj
	nt = cv
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	gl = z3 + nt
	gm = *(*int32)(unsafe.Add(a, uint32(gk)))
	if gm == 0 {
		cw = gl
		goto as
	}
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+8)))
	if z4&1 == 0 {
		gk = gm
		nt = gl
		goto iw
	}
	cw = gl
as:
	a8 = cw - a6
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if A == 0 {
		goto G
	}
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if z5&1 != 0 {
		goto G
	}
	cx = A + 12
	gn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(gn) <= uint32(a8) {
		goto iy
	}
	if a8 == 0 {
		goto G
	}
	nB = a8
	nC = gn
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = cx + nC<<2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = 0
	if nE != 0 {
		goto iA
	}
iB:
	Ac = *(*int32)(unsafe.Add(a, uint32(cx)))
	nF = 1
	nG = Ac - nF
	*(*int32)(unsafe.Add(a, uint32(cx))) = nG
	nH = nB - nF
	if nH != 0 {
		nB = nH
		nC = nG
		goto iz
	}
G:
	at = -1
	goto h
bK:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if fX == 0 {
		goto l
	}
	zB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	nd = 2
	ne = 4
	zC = *(*int32)(unsafe.Add(a, uint32(zB+fX<<(uint(nd)%32)-ne)))
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fX - 1
	zE = *(*int32)(unsafe.Add(a, uint32(zD&63<<(uint(nd)%32))+uint32(_consts[3])))
	d = d + ne
	h = zC
	j = zE
	goto b
bJ:
	m4 = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(m4) <= uint32(fV) {
		J = m4
		K = fV
		goto e
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	m5 = 2
	zu = *(*int32)(unsafe.Add(a, uint32(zt&63<<(uint(m5)%32))+uint32(_consts[3])))
	zv = *(*int32)(unsafe.Add(a, uint32(f)+280))
	fW = *(*int32)(unsafe.Add(a, uint32(zv+fV<<(uint(m5)%32))))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(cq) < uint32(fW) {
		goto iC
	}
	nc = fW
iD:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = nc
	d = d + 4
	j = zu
	goto b
bI:
	m2 = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(m2) <= uint32(fU) {
		J = m2
		K = fU
		goto e
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	zq = *(*int32)(unsafe.Add(a, uint32(f)+280))
	m3 = 2
	zr = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(zq+fU<<(uint(m3)%32)))) = zr
	zs = *(*int32)(unsafe.Add(a, uint32(zp&63<<(uint(m3)%32))+uint32(_consts[3])))
	d = d + 4
	j = zs
	goto b
bH:
	m0 = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(m0) <= uint32(fT) {
		J = m0
		K = fT
		goto e
	}
	zl = *(*int32)(unsafe.Add(a, uint32(f)+280))
	m1 = 2
	zm = *(*int32)(unsafe.Add(a, uint32(zl+fT<<(uint(m1)%32))))
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	zo = *(*int32)(unsafe.Add(a, uint32(zn&63<<(uint(m1)%32))+uint32(_consts[3])))
	d = d + 4
	h = zm
	j = zo
	goto b
bG:
	mY = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(mY) <= uint32(fS) {
		J = mY
		K = fS
		goto e
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	zi = *(*int32)(unsafe.Add(a, uint32(f)+280))
	mZ = 2
	zj = int32(*(*int16)(unsafe.Add(a, uint32(d+4))))
	*(*int32)(unsafe.Add(a, uint32(zi+fS<<(uint(mZ)%32)))) = h + zj
	zk = *(*int32)(unsafe.Add(a, uint32(zh&63<<(uint(mZ)%32))+uint32(_consts[3])))
	d = d + 8
	j = zk
	goto b
bF:
	mV = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(mV) <= uint32(fR) {
		J = mV
		K = fR
		goto e
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	zd = *(*int32)(unsafe.Add(a, uint32(f)+280))
	mW = 2
	mX = zd + fR<<(uint(mW)%32)
	ze = *(*int32)(unsafe.Add(a, uint32(mX)))
	zf = int32(*(*int16)(unsafe.Add(a, uint32(d+4))))
	*(*int32)(unsafe.Add(a, uint32(mX))) = ze + zf
	zg = *(*int32)(unsafe.Add(a, uint32(zc&63<<(uint(mW)%32))+uint32(_consts[3])))
	d = d + 8
	j = zg
	goto b
bE:
	mO = 2
	za = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	mP = *(*int32)(unsafe.Add(a, uint32(za&63<<(uint(mO)%32))+uint32(_consts[3])))
	mQ = d + 8
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(d+mO))))
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if uint32(mS) < uint32(mR) {
		d = mQ
		j = mP
		goto b
	}
	fP = mR
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fQ = fP & 65535
	if uint32(mT) <= uint32(fQ) {
		goto gR
	}
	zb = *(*int32)(unsafe.Add(a, uint32(f)+280))
	*(*int32)(unsafe.Add(a, uint32(zb+fQ<<2))) = -1
	mU = fP + 1
	if uint32(mU&65535) <= uint32(mS) {
		fP = mU
		goto iE
	}
	d = mQ
	j = mP
	goto b
bD:
	mM = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(mM) <= uint32(fO) {
		J = mM
		K = fO
		goto e
	}
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	y7 = *(*int32)(unsafe.Add(a, uint32(f)+280))
	mN = 2
	y8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(y7+fO<<(uint(mN)%32)))) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(y6&63<<(uint(mN)%32))+uint32(_consts[3])))
	d = d + 8
	j = y9
	goto b
bC:
	mI = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(mI) <= uint32(fM) {
		J = mI
		K = fM
		goto e
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	mJ = 2
	yW = *(*int32)(unsafe.Add(a, uint32(yV&63<<(uint(mJ)%32))+uint32(_consts[3])))
	yX = *(*int32)(unsafe.Add(a, uint32(f)+280))
	yY = *(*int32)(unsafe.Add(a, uint32(yX+fM<<(uint(mJ)%32))))
	mK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	yZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if mK == yZ {
		goto iF
	}
	mL = mK
iG:
	fN = mL + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fN
	if fN == 0 {
		goto l
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(y2+fN<<2-4))) = yY
	y3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if y3 < 16777217 {
		d = d + 8
		j = yW
		goto b
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	y5 = 1
	*(*uint8)(unsafe.Add(a, uint32(y4)+1144)) = uint8(y5)
	at = -1
	goto h
bB:
	yL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	yN = *(*int32)(unsafe.Add(a, uint32(yM&63<<2)+uint32(_consts[3])))
	mG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	yO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if mG == yO {
		goto iH
	}
	mH = mG
iI:
	fL = mH + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fL
	if fL == 0 {
		goto l
	}
	yR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(yR+fL<<2-4))) = yL
	yS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if yS < 16777217 {
		d = d + 8
		j = yN
		goto b
	}
	yT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	yU = 1
	*(*uint8)(unsafe.Add(a, uint32(yT)+1144)) = uint8(yU)
	at = -1
	goto h
bA:
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC&63<<2)+uint32(_consts[3])))
	mD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	yE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if mD == yE {
		goto iJ
	}
	mE = mD
iK:
	fK = mE + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fK
	if fK == 0 {
		goto l
	}
	mF = 4
	yH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(yH+fK<<2-mF))) = h
	yI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if yI < 16777217 {
		d = d + mF
		j = yD
		goto b
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	yK = 1
	*(*uint8)(unsafe.Add(a, uint32(yJ)+1144)) = uint8(yK)
	at = -1
	goto h
iJ:
	m.StepsLeft = b - 1
	yF = Fn11123(m, f+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yF == 0 {
		goto m
	}
	yG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	mE = yG
	goto iK
iH:
	m.StepsLeft = b - 1
	yP = Fn11123(m, f+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yP == 0 {
		goto m
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	mH = yQ
	goto iI
iF:
	m.StepsLeft = b - 1
	y0 = Fn11123(m, f+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if y0 == 0 {
		goto m
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	mL = y1
	goto iG
iC:
	cr = fW - cq
	zw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(zw-cq) < uint32(cr) {
		goto iL
	}
	m6 = cq
iM:
	zz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m7 = 2
	cs = zz + m6<<(uint(m7)%32)
	m8 = cs + cr<<(uint(m7)%32)
	m9 = cs + 4
	if uint32(m9) < uint32(m8) {
		goto iN
	}
	na = m9
iO:
	nb = (na+(cs^-1))&-4 + 4
	if nb != 0 {
		goto iP
	}
iQ:
	zA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	nc = zA + cr
	goto iD
iL:
	m.StepsLeft = b - 1
	zx = Fn11123(m, f+12, cr, 128)
	a = m.M
	b = m.StepsLeft
	if zx == 0 {
		goto gQ
	}
	zy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m6 = zy
	goto iM
iN:
	na = m8
	goto iO
iP:
	base.MemoryFill(m, cs, int32(0), nb)
	goto iQ
ig:
	zF = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	at = zF
	goto h
iR:
	*(*int32)(unsafe.Add(a, uint32(O)+104)) = fY
	nl = 0
	goto il
ih:
	zH = *(*int32)(unsafe.Add(a, uint32(O)+100))
	if uint32(zH) < uint32(f) {
		goto iR
	}
	goto ii
ij:
	nj = 2
	zI = *(*int32)(unsafe.Add(a, uint32(O)+112))
	nk = *(*int32)(unsafe.Add(a, uint32(zI)+568))
	if nk == 0 {
		fZ = nj
		goto aZ
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(ni)+296))
	if zJ != nk {
		fZ = nj
		goto aZ
	}
	goto ik
ap:
	m.StepsLeft = b - 1
	ae = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto y
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = f8
	*(*uint8)(unsafe.Add(a, uint32(ae)+8)) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ae))) = p
	*(*int32)(unsafe.Add(a, uint32(aI))) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae
	f9 = ae
	ga = f8
	goto io
aq:
	m.StepsLeft = b - 1
	af = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto y
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = gb
	*(*uint8)(unsafe.Add(a, uint32(af)+8)) = uint8(gb)
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af))) = p
	*(*int32)(unsafe.Add(a, uint32(aJ))) = af
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	gc = af
	gd = gb
	goto ip
ir:
	cz = 0
	gr = *(*int32)(unsafe.Add(a, uint32(p)))
	if gr == cz {
		cA = cz
		goto at
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+8)))
	if Ad&1 != 0 {
		cA = cz
		goto at
	}
	gs = gr
	nI = cz
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	gt = Ae + nI
	gu = *(*int32)(unsafe.Add(a, uint32(gs)))
	if gu == 0 {
		cA = gt
		goto at
	}
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+8)))
	if Af&1 == 0 {
		gs = gu
		nI = gt
		goto iS
	}
	cA = gt
at:
	a9 = cA - a5
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah == 0 {
		goto H
	}
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if Ag&1 != 0 {
		goto H
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if uint32(gv) <= uint32(a9) {
		goto iU
	}
	if a9 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = gv - a9
H:
	cB = 0
	gw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gw == cB {
		cC = cB
		goto au
	}
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+8)))
	if Aj&1 != 0 {
		cC = cB
		goto au
	}
	gx = gw
	nL = cB
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	gy = Ak + nL
	gz = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gz == 0 {
		cC = gy
		goto au
	}
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+8)))
	if Al&1 == 0 {
		gx = gz
		nL = gy
		goto iV
	}
	cC = gy
au:
	ba = cC - a6
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if B == 0 {
		goto I
	}
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if Am&1 != 0 {
		goto I
	}
	cD = B + 12
	gA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if uint32(gA) <= uint32(ba) {
		goto iX
	}
	if ba == 0 {
		goto I
	}
	nT = ba
	nU = gA
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = cD + nU<<2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = 0
	if nW != 0 {
		goto iZ
	}
i0:
	At = *(*int32)(unsafe.Add(a, uint32(cD)))
	nX = 1
	nY = At - nX
	*(*int32)(unsafe.Add(a, uint32(cD))) = nY
	nZ = nT - nX
	if nZ != 0 {
		nT = nZ
		nU = nY
		goto iY
	}
I:
	gD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if gD == 0 {
		goto l
	}
	Au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n0 = 2
	Av = *(*int32)(unsafe.Add(a, uint32(Au+gD<<(uint(n0)%32)-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gD - 1
	n1 = Av + o
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(n1))))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw&63<<(uint(n0)%32))+uint32(_consts[3])))
	d = n1
	j = Ax
	mC = nf
	goto b
iq:
	zT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	zU = 1
	*(*uint8)(unsafe.Add(a, uint32(zT)+1144)) = uint8(zU)
	goto is
iv:
	z0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = nr
	z1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(nr)+4)) = z1
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	ns = a7 - gi
	if ns != 0 {
		a7 = ns
		goto iu
	}
	goto F
iy:
	z6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z6))) = nu
	z7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(nu)+4)) = z7
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(A))) = A
	nv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if nv != 0 {
		goto i1
	}
i2:
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if z9 != 0 {
		goto a0
	}
	gq = *(*int32)(unsafe.Add(a, uint32(A)))
	if gq == A {
		goto a0
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = gq
	Ab = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(gq)+4)) = Ab
a0:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	nA = a8 - gn
	if nA != 0 {
		a8 = nA
		goto ix
	}
	goto G
i1:
	nw = 0
	cy = A + 16
	nx = nv
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	if ny != 0 {
		goto i4
	}
	gp = nx
i5:
	nz = nw + 1
	if uint32(nz) < uint32(gp) {
		nw = nz
		cy = cy + 4
		nx = gp
		goto i3
	}
	goto i2
i4:
	m.StepsLeft = b - 1
	Fn1062(m, ny)
	a = m.M
	b = m.StepsLeft
	z8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	gp = z8
	goto i5
iA:
	m.StepsLeft = b - 1
	Fn1062(m, nE)
	a = m.M
	b = m.StepsLeft
	goto iB
iU:
	Ah = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = nJ
	Ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(nJ)+4)) = Ai
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	nK = a9 - gv
	if nK != 0 {
		a9 = nK
		goto iT
	}
	goto H
iX:
	An = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(An))) = nM
	Ao = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(nM)+4)) = Ao
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(B))) = B
	nN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if nN != 0 {
		goto i6
	}
i7:
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if Aq != 0 {
		goto a1
	}
	gC = *(*int32)(unsafe.Add(a, uint32(B)))
	if gC == B {
		goto a1
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = gC
	As = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = As
a1:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	nS = ba - gA
	if nS != 0 {
		ba = nS
		goto iW
	}
	goto I
i6:
	nO = 0
	cE = B + 16
	nP = nN
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	if nQ != 0 {
		goto i9
	}
	gB = nP
ja:
	nR = nO + 1
	if uint32(nR) < uint32(gB) {
		nO = nR
		cE = cE + 4
		nP = gB
		goto i8
	}
	goto i7
i9:
	m.StepsLeft = b - 1
	Fn1062(m, nQ)
	a = m.M
	b = m.StepsLeft
	Ap = *(*int32)(unsafe.Add(a, uint32(cD)))
	gB = Ap
	goto ja
iZ:
	m.StepsLeft = b - 1
	Fn1062(m, nW)
	a = m.M
	b = m.StepsLeft
	goto i0
id:
	AE = *(*int32)(unsafe.Add(a, uint32(f)+548))
	AF = *(*int32)(unsafe.Add(a, uint32(f)+280))
	base.MemoryCopy(m, AE, AF, n3)
	goto ie
ic:
	AP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n7 = o + AP
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gH - 1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ&63<<2)+uint32(_consts[3])))
	d = n7
	j = AR
	goto b
ia:
	AV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n9 = n
	gI = o + AV
	goto ib
h8:
	A5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	od = n
	gJ = o + A5
	goto h9
h7:
	Bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	og = o + Bf
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(og))))
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg&63<<2)+uint32(_consts[3])))
	d = og
	j = Bh
	goto b
h5:
	Bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gK = o + Bj
	goto h6
h3:
	Bn = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gL = o + Bn
	goto h4
h1:
	Br = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gM = o + Br
	goto h2
hZ:
	Bv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gN = o + Bv
	goto h0
hX:
	BA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gO = o + BA
	goto hY
hV:
	BF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gP = o + BF
	goto hW
hT:
	BK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gQ = o + BK
	goto hU
hR:
	BP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gR = o + BP
	goto hS
hP:
	BV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gS = o + BV
	goto hQ
aY:
	gT = d + 12
	goto hO
jb:
	gU = d + 12
	goto hN
hL:
	B4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(n) <= uint32(B4) {
		goto jb
	}
	goto hM
hJ:
	B9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = o + B9
	goto hK
hH:
	Cd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gW = o + Cd
	goto hI
hF:
	Ch = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gX = o + Ch
	goto hG
hD:
	gZ = o + Ck
	goto hE
hB:
	g1 = d + 12
	goto hC
hz:
	g3 = o + Cw
	goto hA
a2:
	os = CC + o
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(os))))
	CG = *(*int32)(unsafe.Add(a, uint32(CF&63<<2)+uint32(_consts[3])))
	d = os
	j = CG
	goto b
jc:
	CC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ol = h + g6
	if v < ol {
		goto a2
	}
	g7 = 1
	om = g6 << (uint(g7) % 32)
	g8 = 0
	if om == g8 {
		hc = g8
		goto a3
	}
	g9 = u + g5<<(uint(g7)%32)
	ha = u + h<<(uint(g7)%32)
	on = om
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if oo == op {
		goto je
	}
	hc = oo - op
a3:
	if hc != 0 {
		goto a2
	}
	or = ol
	goto hy
hw:
	CB = *(*int32)(unsafe.Add(a, uint32(ok+g4<<2)))
	g6 = CB - g5
	if 0 < g6 {
		goto jc
	}
	goto hx
je:
	hb = 1
	oq = on - hb
	if oq != 0 {
		g9 = g9 + hb
		ha = ha + hb
		on = oq
		goto jd
	}
	hc = g8
	goto a3
a4:
	oA = CI + o
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(oA))))
	CM = *(*int32)(unsafe.Add(a, uint32(CL&63<<2)+uint32(_consts[3])))
	d = oA
	j = CM
	goto b
jf:
	CI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hg = h - hf
	if hg < 0 {
		goto a4
	}
	hh = 1
	ou = hf << (uint(hh) % 32)
	hi = 0
	if ou == hi {
		hm = hi
		goto a5
	}
	hj = u + he<<(uint(hh)%32)
	hk = u + hg<<(uint(hh)%32)
	ov = ou
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	if ow == ox {
		goto jh
	}
	hm = ow - ox
a5:
	if hm != 0 {
		goto a4
	}
	oz = hg
	goto hv
ht:
	CH = *(*int32)(unsafe.Add(a, uint32(ot+hd<<2)))
	hf = CH - he
	if 0 < hf {
		goto jf
	}
	goto hu
jh:
	hl = 1
	oy = ov - hl
	if oy != 0 {
		hj = hj + hl
		hk = hk + hl
		ov = oy
		goto jg
	}
	hm = hi
	goto a5
hr:
	if uint32(s) <= 55295 {
		goto ji
	}
	if uint32(s) <= 65535 {
		goto jj
	}
	if 1114111 < uint32(s) {
		bd = 3596
		goto J
	}
	if 919551 < uint32(s) {
		bd = 13540
		goto J
	}
	CR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>10)&4194302)+uint32(_consts[7]))))
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&126+CR<<1)+uint32(_consts[8]))))
	bd = s&31 + CS<<2
J:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[8]))))
	if be&8 == 0 {
		goto jk
	}
	oK = int32(uint32(be)>>3) & 8190
	oL = int32(*(*int16)(unsafe.Add(a, uint32(oK)+uint32(_consts[9]))))
	if 0 <= oL {
		goto jl
	}
	if s == 73 {
		goto jm
	}
	if s == 304 {
		bf = s
		goto t
	}
jl:
	Q = oL & 65535
	if Q&512 != 0 {
		bf = s
		goto t
	}
	cM = oK + 25593970
	if Q&16 != 0 {
		goto jn
	}
	oM = 0
jo:
	if oM == 0 {
		goto jp
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(Q&15)+uint32(_consts[10]))))
	oO = 0
	if Q&256 == oO {
		goto jq
	}
	oP = cM + oN<<2
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(oP))))
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(oP)+2)))
	hq = CU<<16 | CV
jr:
	if Q&1024 != 0 {
		goto js
	}
	oQ = hq
jt:
	bg = s + oQ
K:
	if uint32(w) <= 55295 {
		goto ju
	}
	if uint32(w) <= 65535 {
		goto jv
	}
	if 1114111 < uint32(w) {
		bh = 3596
		goto L
	}
	if 919551 < uint32(w) {
		bh = 13540
		goto L
	}
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(w)>>10)&4194302)+uint32(_consts[7]))))
	C2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(w)>>4)&126+C1<<1)+uint32(_consts[8]))))
	bh = w&31 + C2<<2
L:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[8]))))
	if bi&8 == 0 {
		goto jw
	}
	oV = int32(uint32(bi)>>3) & 8190
	oW = int32(*(*int16)(unsafe.Add(a, uint32(oV)+uint32(_consts[9]))))
	if 0 <= oW {
		goto jx
	}
	if w == 73 {
		goto jy
	}
	if w == 304 {
		bj = w
		goto u
	}
jx:
	R = oW & 65535
	if R&512 != 0 {
		bj = w
		goto u
	}
	cN = oV + 25593970
	if R&16 != 0 {
		goto jz
	}
	oX = 0
jA:
	if oX == 0 {
		goto jB
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(R&15)+uint32(_consts[10]))))
	oZ = 0
	if R&256 == oZ {
		goto jC
	}
	o0 = cN + oY<<2
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(o0))))
	C5 = int32(*(*uint16)(unsafe.Add(a, uint32(o0)+2)))
	hr = C4<<16 | C5
jD:
	if R&1024 != 0 {
		goto jE
	}
	o1 = hr
jF:
	bk = w + o1
M:
	if bg != bk {
		goto ak
	}
	goto hs
t:
	bg = bf
	goto K
ji:
	CP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&268435454)+uint32(_consts[8]))))
	bd = s&31 + CP<<2
	goto J
jj:
	if uint32(s) < 56320 {
		goto jG
	}
	oJ = 0
jH:
	CQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&268435454+oJ)+uint32(_consts[8]))))
	bd = s&31 + CQ<<2
	goto J
jG:
	oJ = 640
	goto jH
jk:
	if be&2 == 0 {
		bf = s
		goto t
	}
	bg = s + base.I32_extend16_s(be)>>7
	goto K
jm:
	bg = 105
	goto K
a6:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(oR)%32))^int64(int32(-1)))&Q)+uint32(_consts[10]))))
	if Q&256 == 0 {
		goto jI
	}
	oT = cM + oS<<2
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(oT))))
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(oT)+2)))
	bf = CX<<16 | CY
	goto t
jJ:
	if Q&1 == 0 {
		bf = s
		goto t
	}
	oR = 0
	goto a6
jn:
	oM = be & 2
	goto jo
jp:
	if Q&2 == 0 {
		goto jJ
	}
	oR = 1
	goto a6
jq:
	CT = int32(*(*uint16)(unsafe.Add(a, uint32(cM+oN<<1))))
	hq = CT
	goto jr
js:
	oQ = oO - hq
	goto jt
jI:
	CW = int32(*(*uint16)(unsafe.Add(a, uint32(cM+oS<<1))))
	bg = CW
	goto K
u:
	bk = bj
	goto M
ju:
	CZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(w)>>4)&268435454)+uint32(_consts[8]))))
	bh = w&31 + CZ<<2
	goto L
jv:
	if uint32(w) < 56320 {
		goto jK
	}
	oU = 0
jL:
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(w)>>4)&268435454+oU)+uint32(_consts[8]))))
	bh = w&31 + C0<<2
	goto L
jK:
	oU = 640
	goto jL
jw:
	if bi&2 == 0 {
		bj = w
		goto u
	}
	bk = w + base.I32_extend16_s(bi)>>7
	goto M
jy:
	bk = 105
	goto M
a7:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(o2)%32))^int64(int32(-1)))&R)+uint32(_consts[10]))))
	if R&256 == 0 {
		goto jM
	}
	o4 = cN + o3<<2
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(o4))))
	C8 = int32(*(*uint16)(unsafe.Add(a, uint32(o4)+2)))
	bj = C7<<16 | C8
	goto u
jN:
	if R&1 == 0 {
		bj = w
		goto u
	}
	o2 = 0
	goto a7
jz:
	oX = bi & 2
	goto jA
jB:
	if R&2 == 0 {
		goto jN
	}
	o2 = 1
	goto a7
jC:
	C3 = int32(*(*uint16)(unsafe.Add(a, uint32(cN+oY<<1))))
	hr = C3
	goto jD
jE:
	o1 = oZ - hr
	goto jF
jM:
	C6 = int32(*(*uint16)(unsafe.Add(a, uint32(cN+o3<<1))))
	bk = C6
	goto M
a8:
	o8 = Dc + o
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(o8))))
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg&63<<2)+uint32(_consts[3])))
	d = o8
	j = Dh
	goto b
jO:
	Dc = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o6 = h + hv
	if v < o6 {
		goto a8
	}
	hw = 1
	m.StepsLeft = b - 1
	Dd = Fn4166(m, u+hu<<(uint(hw)%32), u+h<<(uint(hw)%32), hv<<(uint(hw)%32))
	a = m.M
	b = m.StepsLeft
	if Dd == 0 {
		goto a8
	}
	o7 = o6
	goto hp
hn:
	Db = *(*int32)(unsafe.Add(a, uint32(o5+ht<<2)))
	hv = Db - hu
	if 0 < hv {
		goto jO
	}
	goto ho
hl:
	if uint32(t) <= 55295 {
		goto jP
	}
	if uint32(t) <= 65535 {
		goto jQ
	}
	if 1114111 < uint32(t) {
		bn = 3596
		goto N
	}
	if 919551 < uint32(t) {
		bn = 13540
		goto N
	}
	Dm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>10)&4194302)+uint32(_consts[7]))))
	Dn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>4)&126+Dm<<1)+uint32(_consts[8]))))
	bn = t&31 + Dn<<2
N:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[8]))))
	if bo&8 == 0 {
		goto jR
	}
	pi = int32(uint32(bo)>>3) & 8190
	pj = int32(*(*int16)(unsafe.Add(a, uint32(pi)+uint32(_consts[9]))))
	if 0 <= pj {
		goto jS
	}
	if t == 73 {
		goto jT
	}
	if t == 304 {
		bp = t
		goto v
	}
jS:
	T = pj & 65535
	if T&512 != 0 {
		bp = t
		goto v
	}
	cT = pi + 25593970
	if T&16 != 0 {
		goto jU
	}
	pk = 0
jV:
	if pk == 0 {
		goto jW
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(T&15)+uint32(_consts[10]))))
	pm = 0
	if T&256 == pm {
		goto jX
	}
	pn = cT + pl<<2
	Dp = int32(*(*uint16)(unsafe.Add(a, uint32(pn))))
	Dq = int32(*(*uint16)(unsafe.Add(a, uint32(pn)+2)))
	hB = Dp<<16 | Dq
jY:
	if T&1024 != 0 {
		goto jZ
	}
	po = hB
j0:
	bq = t + po
O:
	if uint32(x) <= 55295 {
		goto j1
	}
	if uint32(x) <= 65535 {
		goto j2
	}
	if 1114111 < uint32(x) {
		br = 3596
		goto P
	}
	if 919551 < uint32(x) {
		br = 13540
		goto P
	}
	Dw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>10)&4194302)+uint32(_consts[7]))))
	Dx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>4)&126+Dw<<1)+uint32(_consts[8]))))
	br = x&31 + Dx<<2
P:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[8]))))
	if bs&8 == 0 {
		goto j3
	}
	pt = int32(uint32(bs)>>3) & 8190
	pu = int32(*(*int16)(unsafe.Add(a, uint32(pt)+uint32(_consts[9]))))
	if 0 <= pu {
		goto j4
	}
	if x == 73 {
		goto j5
	}
	if x == 304 {
		bt = x
		goto w
	}
j4:
	U = pu & 65535
	if U&512 != 0 {
		bt = x
		goto w
	}
	cU = pt + 25593970
	if U&16 != 0 {
		goto j6
	}
	pv = 0
j7:
	if pv == 0 {
		goto j8
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(U&15)+uint32(_consts[10]))))
	px = 0
	if U&256 == px {
		goto j9
	}
	py = cU + pw<<2
	Dz = int32(*(*uint16)(unsafe.Add(a, uint32(py))))
	DA = int32(*(*uint16)(unsafe.Add(a, uint32(py)+2)))
	hC = Dz<<16 | DA
ka:
	if U&1024 != 0 {
		goto kb
	}
	pz = hC
kc:
	bu = x + pz
Q:
	if bq != bu {
		goto aj
	}
	goto hm
v:
	bq = bp
	goto O
jP:
	Dk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>4)&268435454)+uint32(_consts[8]))))
	bn = t&31 + Dk<<2
	goto N
jQ:
	if uint32(t) < 56320 {
		goto kd
	}
	ph = 0
ke:
	Dl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>4)&268435454+ph)+uint32(_consts[8]))))
	bn = t&31 + Dl<<2
	goto N
kd:
	ph = 640
	goto ke
jR:
	if bo&2 == 0 {
		bp = t
		goto v
	}
	bq = t + base.I32_extend16_s(bo)>>7
	goto O
jT:
	bq = 105
	goto O
a9:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(pp)%32))^int64(int32(-1)))&T)+uint32(_consts[10]))))
	if T&256 == 0 {
		goto kf
	}
	pr = cT + pq<<2
	Ds = int32(*(*uint16)(unsafe.Add(a, uint32(pr))))
	Dt = int32(*(*uint16)(unsafe.Add(a, uint32(pr)+2)))
	bp = Ds<<16 | Dt
	goto v
kg:
	if T&1 == 0 {
		bp = t
		goto v
	}
	pp = 0
	goto a9
jU:
	pk = bo & 2
	goto jV
jW:
	if T&2 == 0 {
		goto kg
	}
	pp = 1
	goto a9
jX:
	Do = int32(*(*uint16)(unsafe.Add(a, uint32(cT+pl<<1))))
	hB = Do
	goto jY
jZ:
	po = pm - hB
	goto j0
kf:
	Dr = int32(*(*uint16)(unsafe.Add(a, uint32(cT+pq<<1))))
	bq = Dr
	goto O
w:
	bu = bt
	goto Q
j1:
	Du = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>4)&268435454)+uint32(_consts[8]))))
	br = x&31 + Du<<2
	goto P
j2:
	if uint32(x) < 56320 {
		goto kh
	}
	ps = 0
ki:
	Dv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>4)&268435454+ps)+uint32(_consts[8]))))
	br = x&31 + Dv<<2
	goto P
kh:
	ps = 640
	goto ki
j3:
	if bs&2 == 0 {
		bt = x
		goto w
	}
	bu = x + base.I32_extend16_s(bs)>>7
	goto Q
j5:
	bu = 105
	goto Q
ba:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(pA)%32))^int64(int32(-1)))&U)+uint32(_consts[10]))))
	if U&256 == 0 {
		goto kj
	}
	pC = cU + pB<<2
	DC = int32(*(*uint16)(unsafe.Add(a, uint32(pC))))
	DD = int32(*(*uint16)(unsafe.Add(a, uint32(pC)+2)))
	bt = DC<<16 | DD
	goto w
kk:
	if U&1 == 0 {
		bt = x
		goto w
	}
	pA = 0
	goto ba
j6:
	pv = bs & 2
	goto j7
j8:
	if U&2 == 0 {
		goto kk
	}
	pA = 1
	goto ba
j9:
	Dy = int32(*(*uint16)(unsafe.Add(a, uint32(cU+pw<<1))))
	hC = Dy
	goto ka
kb:
	pz = px - hC
	goto kc
kj:
	DB = int32(*(*uint16)(unsafe.Add(a, uint32(cU+pB<<1))))
	bu = DB
	goto Q
bb:
	pF = DH + o
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(pF))))
	DM = *(*int32)(unsafe.Add(a, uint32(DL&63<<2)+uint32(_consts[3])))
	d = pF
	j = DM
	goto b
kl:
	DH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hH = h - hG
	if hH < 0 {
		goto bb
	}
	hI = 1
	m.StepsLeft = b - 1
	DI = Fn4166(m, u+hF<<(uint(hI)%32), u+hH<<(uint(hI)%32), hG<<(uint(hI)%32))
	a = m.M
	b = m.StepsLeft
	if DI == 0 {
		goto bb
	}
	pE = hH
	goto hj
hh:
	DG = *(*int32)(unsafe.Add(a, uint32(pD+hE<<2)))
	hG = DG - hF
	if 0 < hG {
		goto kl
	}
	goto hi
hf:
	DO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hJ = o + DO
	goto hg
hd:
	hK = d + 8
	goto he
hb:
	DY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hL = o + DY
	goto hc
bc:
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	D6 = *(*int32)(unsafe.Add(a, uint32(D5&63<<2)+uint32(_consts[3])))
	d = hM
	j = D6
	goto b
g:
	hM = D1 + o
	goto bc
c:
	hM = d + 8
	goto bc
g7:
	if 10 <= uint32(n-48) {
		goto g
	}
	goto c
bd:
	if n == 160 {
		goto c
	}
	goto g
km:
	if int32(1)<<(uint(pN)%32)&8388639 != 0 {
		goto c
	}
	goto bd
g4:
	switch n - 10 {
	case 0, 3:
		goto g
	case 1, 2:
		goto c
	default:
	}
	if 2 <= uint32(n-8232) {
		goto c
	}
	goto g
g8:
	switch n - 10 {
	case 0, 3:
		goto c
	default:
	}
	if n&-2 == 8232 {
		goto c
	}
	goto g
g5:
	if uint32(n-58) < 4294967286 {
		goto c
	}
	goto g
g6:
	if 122 < uint32(n) {
		goto c
	}
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))))
	if D4 == 0 {
		goto c
	}
	goto g
ha:
	if 122 < uint32(n) {
		goto g
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))))
	if D3 != 0 {
		goto c
	}
	goto g
g9:
	pN = n - 9
	if uint32(pN) <= 23 {
		goto km
	}
	goto bd
g2:
	D8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	hN = 1
	D9 = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	pQ = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	hO = h
	hP = u + (h<<(uint(hN)%32) + D9<<(uint(hN)%32))
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(hP))))
	if pR == pP {
		goto ko
	}
	hQ = pQ + hO
	if uint32(pO+hQ) < uint32(v) {
		hO = hQ
		hP = hP + pQ<<(uint(hN)%32)
		goto kn
	}
	pT = pR
	pU = hQ
	goto g3
ko:
	pS = o + D8
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(pS))))
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea&63<<2)+uint32(_consts[3])))
	n = pP
	d = pS
	h = hO
	j = Eb
	goto b
g0:
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Eg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hR = 1
	Eh = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	pX = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	Ei = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	hS = h
	hT = u + (h<<(uint(hR)%32) + Eh<<(uint(hR)%32))
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(hT))))
	if Ei == Eg&hU {
		goto kq
	}
	hV = hS + pX
	if uint32(pW+hV) < uint32(v) {
		hS = hV
		hT = hT + pX<<(uint(hR)%32)
		goto kp
	}
	pZ = hU
	p0 = hV
	goto g1
kq:
	pY = Ef + o
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(pY))))
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej&63<<2)+uint32(_consts[3])))
	n = hU
	d = pY
	h = hS
	j = Ek
	goto b
gY:
	Eo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hW = 1
	Ep = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	p3 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	hX = h
	hY = u + (h<<(uint(hW)%32) + Ep<<(uint(hW)%32))
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+int32(uint32(cX)>>3)&15))))
	if int32(uint32(Eq)>>(uint(cX&7)%32))&1 != 0 {
		goto ks
	}
	hZ = p3 + hX
	if uint32(p2+hZ) < uint32(v) {
		hX = hZ
		hY = hY + p3<<(uint(hW)%32)
		goto kr
	}
	p5 = cX
	p6 = hZ
	goto gZ
ks:
	p4 = o + Eo
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	Es = *(*int32)(unsafe.Add(a, uint32(Er&63<<2)+uint32(_consts[3])))
	n = cX
	d = p4
	h = hX
	j = Es
	goto b
gW:
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Ew = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	h0 = 1
	Ex = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	qa = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	cY = h
	h1 = u + (h<<(uint(h0)%32) + Ex<<(uint(h0)%32))
kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
	if uint32(Ew) < uint32(aO) {
		goto ku
	}
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+int32(uint32(aO)>>3)&15))))
	if int32(uint32(EA)>>(uint(aO&7)%32))&1 == 0 {
		goto kv
	}
	h2 = qa + cY
	if uint32(p8+h2) < uint32(v) {
		cY = h2
		h1 = h1 + qa<<(uint(h0)%32)
		goto kt
	}
	qd = aO
	qe = h2
	goto gX
ku:
	qb = p9 + o
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(qb))))
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey&63<<2)+uint32(_consts[3])))
	n = aO
	d = qb
	h = cY
	j = Ez
	goto b
kv:
	qc = p9 + o
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(qc))))
	EC = *(*int32)(unsafe.Add(a, uint32(EB&63<<2)+uint32(_consts[3])))
	n = aO
	d = qc
	h = cY
	j = EC
	goto b
gU:
	qh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	h3 = 1
	EG = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	qk = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	cZ = h
	h4 = u + (h<<(uint(h3)%32) + EG<<(uint(h3)%32))
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(h4))))
	if h5 == qj {
		goto kx
	}
	if qi == h5 {
		goto ky
	}
	h6 = cZ + qk
	if uint32(qg+h6) < uint32(v) {
		cZ = h6
		h4 = h4 + qk<<(uint(h3)%32)
		goto kw
	}
	qn = h5
	qo = h6
	goto gV
kx:
	ql = o + qh
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(ql))))
	EI = *(*int32)(unsafe.Add(a, uint32(EH&63<<2)+uint32(_consts[3])))
	n = qj
	d = ql
	h = cZ
	j = EI
	goto b
ky:
	qm = o + qh
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(qm))))
	EK = *(*int32)(unsafe.Add(a, uint32(EJ&63<<2)+uint32(_consts[3])))
	n = qi
	d = qm
	h = cZ
	j = EK
	goto b
gT:
	EU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	qw = o + EU
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(qw))))
	EW = *(*int32)(unsafe.Add(a, uint32(EV&63<<2)+uint32(_consts[3])))
	n = h9
	d = qw
	h = c1
	j = EW
	goto b
gL:
	m.StepsLeft = b - 1
	Fn1062(m, qA)
	a = m.M
	b = m.StepsLeft
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn1062(m, qB)
	a = m.M
	b = m.StepsLeft
	goto gO
cL:
	if c7 == 0 {
		bv = bB
		goto s
	}
	bv = c7
	goto s
cM:
	qD = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if rv&-112 == 0 {
		goto r
	}
	q3 = base.I64_extend_i32_s(aT)
	q4 = base.I64_extend_i32_u(qD)
	if uint64(q4) <= uint64(q3) {
		goto r
	}
	qE = *(*int32)(unsafe.Add(a, uint32(an)))
	if qE&1024 != 0 {
		goto r
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(du)))
	if qE&64 != 0 {
		goto kz
	}
	ib = Fh
kA:
	Fi = int32(*(*uint16)(unsafe.Add(a, uint32(ib+aT<<1))))
	if Fi&64512 != 55296 {
		goto r
	}
	q5 = q3 + 1
	if uint64(q4) <= uint64(q5) {
		goto r
	}
	Fj = int32(*(*uint16)(unsafe.Add(a, uint32(ib+base.I32_wrap_i64(q5)<<1))))
	if Fj&64512 != 56320 {
		goto r
	}
	ic = aT + 2
kB:
	if qD < ic {
		goto cJ
	}
	qF = ic
	goto cN
r:
	ic = aT + 1
	goto kB
kz:
	ib = du
	goto kA
cC:
	Fo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = qI
	Fp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(qI)+4)) = Fp
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	qJ = bw - ii
	if qJ != 0 {
		bw = qJ
		goto cB
	}
	goto z
cF:
	Fu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qL = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(Fu))) = qL
	Fv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(qL)+4)) = Fv
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = C
	qM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if qM != 0 {
		goto kC
	}
kD:
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if Fx != 0 {
		goto be
	}
	ip = *(*int32)(unsafe.Add(a, uint32(C)))
	if ip == C {
		goto be
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(Fy))) = ip
	Fz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = Fz
be:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	qR = bx - in
	if qR != 0 {
		bx = qR
		goto cE
	}
	goto A
kC:
	qN = 0
	dd = C + 16
	qO = qM
kE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	if qP != 0 {
		goto kF
	}
	io = qO
kG:
	qQ = qN + 1
	if uint32(qQ) < uint32(io) {
		qN = qQ
		dd = dd + 4
		qO = io
		goto kE
	}
	goto kD
kF:
	m.StepsLeft = b - 1
	Fn1062(m, qP)
	a = m.M
	b = m.StepsLeft
	Fw = *(*int32)(unsafe.Add(a, uint32(dc)))
	io = Fw
	goto kG
cH:
	m.StepsLeft = b - 1
	Fn1062(m, qV)
	a = m.M
	b = m.StepsLeft
	goto cI
cw:
	if q0 == q1 {
		goto kH
	}
kI:
	m.G0 = am + 16
	m.StepsLeft = b
	return qZ
kH:
	is = E + 1024
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1044)))
	if FF == 1 {
		goto kJ
	}
kK:
	FH = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+1044)) = uint8(FH)
	*(*int32)(unsafe.Add(a, uint32(E)+1036)) = is
	*(*int32)(unsafe.Add(a, uint32(E)+1032)) = 1024
	*(*int32)(unsafe.Add(a, uint32(E)+1028)) = is
	*(*int32)(unsafe.Add(a, uint32(E)+1040)) = E + 128
	*(*int32)(unsafe.Add(a, uint32(E)+1024)) = E
	goto kI
kJ:
	FG = *(*int32)(unsafe.Add(a, uint32(is)))
	m.StepsLeft = b - 1
	Fn1062(m, FG)
	a = m.M
	b = m.StepsLeft
	goto kK
}
func Fn5240(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, bM, bN, bO, ep, e, eq, nc, er, es, aR, et, nd, eu, ne, af int32
	var bP, bQ, nf, r, ng, d, nh, ev, ni, bR, ew, bS, nj, nk, nl, bT int32
	var nm, nn, aS, no, np, ex, nq, nr, ns, aT, nt, ey, bU, nu, nv, bV int32
	var ez, bW, nw, nx, ny, bX, nz, nA, aU, nB, nC, eA, nD, bY, nE, nF int32
	var nG, bZ, s, eB, eC, nH, eD, nI, eE, g, i, nJ, nK, nL, nM, nN int32
	var nO, o, nP, nQ, b0, nR, nS, b1, eF, eG, nT, eH, b2, nU, nV, nW int32
	var nX, aa, nY, v, nZ, n0, eI, eJ, n1, eK, b3, n2, n3, n4, n5, aw int32
	var n6, w, n7, n8, eL, eM, n9, eN, b4, oa, ob, oc, od, ax, oe, x int32
	var of, og, eO, eP, oh, eQ, b5, oi, oj, ok, ol, ay, om, on, oo, y int32
	var eR, eS, op, eT, eU, eV, eW, eX, oq, or, os, aV, ot, ou, ov, ow int32
	var eY, ox, oy, eZ, oz, z, e0, e1, oA, e2, e3, e4, e5, e6, oB, oC int32
	var oD, aW, oE, oF, oG, oH, e7, oI, e8, oJ, oK, b6, e9, b7, oL, oM int32
	var oN, b8, oO, oP, aX, oQ, oR, fa, oS, aY, oT, oU, fb, oV, fc, oW int32
	var fd, oX, oY, b, oZ, fe, F, G, ff, fg, o0, fh, fi, o1, Q, fj int32
	var o2, o3, o4, b9, ag, fk, az, aZ, fl, ca, o5, fm, o6, a0, fn, fo int32
	var o7, o8, o9, fp, pa, pb, pc, fq, pd, pe, cb, pf, pg, ph, fr, pi int32
	var pj, pk, pl, pm, fs, ft, pn, po, pp, fu, pq, pr, ps, fv, pt, pu int32
	var cc, pv, pw, px, fw, py, pz, pA, pB, pC, pD, pE, W, a1, pF, fx int32
	var fy, pG, pH, pI, fz, pJ, pK, pL, fA, pM, pN, cd, pO, pP, pQ, fB int32
	var pR, pS, pT, pU, pV, fC, fD, pW, pX, pY, fE, pZ, p0, p1, fF, p2 int32
	var p3, ce, p4, p5, p6, fG, p7, p8, p9, qa, qb, qc, qd, X, qe, fH int32
	var fI, qf, qg, qh, fJ, qi, qj, qk, fK, ql, qm, cf, qn, qo, qp, fL int32
	var qq, fM, qr, qs, qt, ah, Y, a2, qu, fN, fO, qv, qw, fP, qx, ai int32
	var qy, aj, qz, fQ, fR, qA, qB, qC, fS, qD, qE, qF, fT, qG, qH, cg int32
	var qI, qJ, qK, fU, qL, fV, qM, qN, qO, fW, fX, qP, qQ, qR, fY, qS int32
	var qT, qU, fZ, qV, qW, ch, qX, qY, qZ, f0, q0, f1, q1, q2, q3, f2 int32
	var f3, q4, q5, q6, f4, q7, q8, q9, f5, ra, rb, ci, rc, rd, re, f6 int32
	var rf, f7, rg, rh, ri, f8, f9, rj, rk, rl, ga, rm, rn, ro, gb, rp int32
	var rq, cj, rr, rs, rt, gc, ru, gd, rv, rw, rx, ry, ck, ge, rz, rA int32
	var rB, gf, rC, rD, rE, gg, rF, rG, cl, rH, rI, rJ, gh, rK, gi, rL int32
	var rM, rN, gj, rO, rP, rQ, gk, rR, rS, rT, gl, gm, rU, rV, rW, gn int32
	var rX, rY, rZ, gp, r0, r1, cm, r2, r3, r4, gq, r5, gr, r6, r7, r8 int32
	var ak, a3, a4, r9, gs, gt, sa, sb, gu, sc, al, sd, am, se, gv, gw int32
	var sf, sg, sh, gx, si, sj, sk, gy, sl, sm, cn, sn, so, sp, gz, sq int32
	var gA, sr, ss, st, an, a5, a6, su, sv, sw, sx, a7, sy, gB, H, aA int32
	var sz, sA, gC, sB, sC, sD, sE, sF, sG, sH, gD, sI, gE, gF, gG, sJ int32
	var sK, gH, sL, gI, gJ, co, cp, sM, R, sN, gK, cq, gL, gM, gN, cr int32
	var sO, sP, gO, sQ, sR, gP, sS, sT, sU, sV, gQ, cs, sW, sX, sY, gR int32
	var ct, sZ, f, aB, ao, s0, cu, s1, cv, s2, s3, s4, I, gS, ab, gT int32
	var A, s5, cw, s6, cx, gU, cy, s7, cz, gV, gW, s8, gX, s9, ta, tb int32
	var gY, tc, td, gZ, g0, te, tf, tg, g1, th, ti, tj, g2, tk, tl, cA int32
	var tm, tn, to, g3, tp, g4, tq, tr, ts, aC, g5, a8, tt, g6, tu, tv int32
	var tw, g7, tx, S, g8, a9, ty, tz, g9, tA, tB, tC, ha, tD, tE, cB int32
	var tF, tG, tH, hb, tI, tJ, tK, tL, tM, hc, tN, tO, tP, hd, tQ, tR int32
	var tS, he, tT, tU, hf, tV, tW, hg, tX, tY, tZ, hh, t0, t1, cC, t2 int32
	var t3, t4, hi, t5, t6, t7, t8, t9, hj, ua, ub, uc, hk, ud, ue, uf int32
	var hl, ug, uh, hm, cD, ui, uj, uk, hn, ul, um, un, uo, up, ho, hp int32
	var uq, ur, us, hq, ut, uu, uv, hr, uw, ux, cE, uy, uz, uA, hs, uB int32
	var ht, uC, uD, cF, uE, aD, k, uF, cG, uG, uH, hu, hv, cH, hw, ba int32
	var uI, t, cI, hx, bb, uJ, p, hy, bc, cJ, cK, bd, hz, cL, hA, hB int32
	var hC, cM, be, hD, hE, hF, uK, hG, uL, ap, hH, uM, uN, uO, hI, uP int32
	var uQ, uR, hJ, uS, uT, cN, uU, uV, uW, hK, uX, uY, uZ, u0, u1, hL int32
	var u2, u3, u4, hM, u5, u6, u7, hN, u8, u9, cO, va, vb, vc, hO, vd int32
	var ve, vf, vg, vh, cP, J, hP, K, vi, hQ, hR, vj, vk, vl, hS, vm int32
	var vn, vo, hT, vp, vq, cQ, vr, vs, vt, hU, vu, hV, vv, vw, vx, hW int32
	var cR, hX, hY, vy, vz, vA, hZ, vB, vC, vD, h0, vE, vF, cS, vG, vH int32
	var vI, h1, vJ, h2, vK, vL, vM, h3, cT, h4, h5, vN, vO, vP, h6, vQ int32
	var vR, vS, h7, vT, vU, cU, vV, vW, vX, h8, vY, h9, vZ, v0, v1, ia int32
	var cV, ib, ic, v2, v3, v4, id, v5, v6, v7, ie, v8, v9, cW, wa, wb int32
	var wc, ig, wd, ih, we, wf, wg, ii, cX, ij, ik, wh, wi, wj, il, wk int32
	var wl, wm, im, wn, wo, cY, wp, wq, wr, in, ws, io, wt, wu, wv, ip int32
	var cZ, iq, ir, ww, wx, wy, is, wz, wA, wB, it, wC, wD, c0, wE, wF int32
	var wG, iu, wH, iv, wI, wJ, wK, iw, c1, ix, iy, wL, wM, wN, iz, wO int32
	var wP, wQ, iA, wR, wS, c2, wT, wU, wV, iB, wW, iC, wX, wY, wZ, iD int32
	var c3, iE, iF, w0, w1, w2, iG, w3, w4, w5, iH, w6, w7, c4, w8, w9 int32
	var xa, iI, xb, iJ, xc, xd, xe, iK, c5, iL, iM, xf, xg, xh, iN, xi int32
	var xj, xk, iO, xl, xm, c6, xn, xo, xp, iP, xq, iQ, xr, xs, xt, iR int32
	var c7, iS, iT, xu, xv, xw, iU, xx, xy, xz, iV, xA, xB, c8, xC, xD int32
	var xE, iW, xF, iX, xG, xH, xI, iY, c9, iZ, i0, xJ, xK, xL, i1, xM int32
	var xN, xO, i2, xP, xQ, da, xR, xS, xT, i3, xU, i4, xV, xW, xX, i5 int32
	var db, L, N, i6, xY, xZ, x0, i7, x1, x2, x3, i8, x4, x5, dc, x6 int32
	var x7, x8, i9, x9, ja, ya, yb, jb, yc, l, dd, yd, ye, yf, jc, yg int32
	var jd, yh, j, je, yi, yj, yk, jf, yl, ym, yn, jg, yo, yp, de, yq int32
	var yr, ys, jh, yt, yu, yv, yw, yx, ji, yy, yz, yA, jj, yB, yC, yD int32
	var jk, yE, yF, df, yG, yH, yI, jl, yJ, yK, yL, yM, yN, jm, yO, jn int32
	var yP, yQ, yR, jo, yS, yT, yU, jp, yV, yW, dg, yX, yY, yZ, jq, y0 int32
	var jr, y1, js, y2, y3, y4, jt, y5, y6, y7, ju, y8, y9, dh, za, zb int32
	var zc, jv, zd, jw, ze, zf, jx, zg, zh, zi, jy, zj, zk, zl, jz, zm int32
	var zn, di, zo, zp, zq, jA, zr, jB, zs, zt, jC, zu, zv, zw, jD, zx int32
	var zy, zz, jE, zA, zB, dj, zC, zD, zE, jF, zF, jG, zG, zH, jH, zI int32
	var zJ, zK, jI, zL, zM, zN, jJ, zO, zP, dk, zQ, zR, zS, jK, zT, jL int32
	var zU, zV, jM, zW, zX, zY, jN, zZ, z0, z1, jO, z2, z3, dl, z4, z5 int32
	var z6, jP, z7, jQ, z8, z9, jR, Aa, Ab, Ac, jS, Ad, Ae, Af, jT, Ag int32
	var Ah, dm, Ai, Aj, Ak, jU, Al, jV, Am, An, jW, Ao, Ap, Aq, jX, Ar int32
	var As, At, jY, Au, Av, dn, Aw, Ax, Ay, jZ, Az, j0, AA, AB, j1, AC int32
	var AD, AE, j2, AF, AG, AH, j3, AI, AJ, do, AK, AL, AM, j4, AN, j5 int32
	var AO, AP, j6, AQ, AR, AS, j7, AT, AU, AV, j8, AW, AX, dp, AY, AZ int32
	var A0, j9, A1, ka, A2, A3, kb, A4, A5, A6, kc, A7, A8, A9, kd, Ba int32
	var Bb, dq, Bc, Bd, Be, ke, Bf, kf, Bg, Bh, Bi, n, dr, Bj, bf, ac int32
	var Bk, bg, Bl, Bm, Bn, Bo, Bp, kg, u, ds, kh, dt, Bq, bh, aE, Br int32
	var du, ki, Bs, dv, Bt, dw, kj, dx, Bu, dy, kk, kl, km, Bv, kn, Bw int32
	var bi, Bx, bj, ko, bk, By, Bz, kp, BA, BB, BC, kq, BD, BE, dz, BF int32
	var BG, BH, kr, BI, BJ, BK, BL, BM, BN, BO, ks, BP, BQ, BR, kt, BS int32
	var BT, dA, BU, BV, BW, ku, BX, BY, BZ, B0, B1, B2, aF, bl, B3, bm int32
	var kv, bn, B4, B5, kw, B6, B7, B8, kx, B9, Ca, dB, Cb, Cc, Cd, ky int32
	var Ce, Cf, Cg, Ch, Ci, Cj, Ck, kz, Cl, Cm, Cn, kA, Co, Cp, dC, Cq int32
	var Cr, Cs, kB, Ct, Cu, Cv, Cw, Cx, Cy, aG, Cz, bo, Z, dD, kC, CA int32
	var CB, kD, CC, kE, CD, bp, bq, kF, br, CE, CF, kG, CG, CH, CI, kH int32
	var CJ, CK, dE, CL, CM, CN, kI, CO, CP, CQ, CR, CS, CT, CU, kJ, CV int32
	var CW, CX, kK, CY, CZ, dF, C0, C1, C2, kL, C3, C4, C5, C6, C7, C8 int32
	var aq, bs, C9, bt, kM, bu, Da, Db, kN, Dc, Dd, De, kO, Df, Dg, dG int32
	var Dh, Di, Dj, kP, Dk, Dl, Dm, Dn, Do, Dp, Dq, kQ, Dr, Ds, Dt, kR int32
	var Du, Dv, dH, Dw, Dx, Dy, kS, Dz, DA, DB, DC, DD, DE, ar, DF, aH int32
	var bv, D, B, h, DG, DH, DI, kT, DJ, DK, DL, bw, DM, DN, DO, bx int32
	var dI, by, DP, DQ, DR, kU, dJ, dK, bz, DS, DT, DU, DV, kV, dL, bA int32
	var DW, DX, kW, DY, kX, dM, DZ, D0, kY, D1, D2, kZ, D3, aI, as, D4 int32
	var D5, D6, D7, k0, k1, D8, D9, Ea, Eb, k2, dN, bB, Ec, Ed, k3, Ee int32
	var k4, dO, Ef, Eg, k5, Eh, Ei, k6, Ej, aJ, Ek, El, Em, En, Eo, bC int32
	var k7, Ep, Eq, Er, k8, dP, dQ, bD, Es, Et, Eu, Ev, k9, dR, bE, Ew int32
	var Ex, la, Ey, lb, dS, Ez, EA, lc, EB, EC, ld, ED, aK, at, EE, EF int32
	var EG, EH, le, lf, dT, EI, EJ, EK, EL, lg, dU, bF, EM, EN, lh, EO int32
	var li, dV, EP, EQ, lj, ER, ES, lk, ET, aL, EU, EV, EW, EX, EY, ll int32
	var EZ, E0, E1, lm, ln, E2, E3, E4, lo, E5, E6, E7, lp, E8, E9, dW int32
	var Fa, Fb, Fc, lq, Fd, Fe, Ff, Fg, Fh, lr, ls, Fi, Fj, lt, lu, Fk int32
	var Fl, Fm, lv, Fn, Fo, Fp, lw, Fq, Fr, dX, Fs, Ft, Fu, lx, Fv, Fw int32
	var Fx, Fy, dY, Fz, ly, C, O, FA, FB, FC, FD, FE, FF, lz, lA, lB int32
	var FG, FH, FI, FJ, q, FK, FL, FM, FN, FO, FP, lC int32
	var lD, lE, dZ, d0, lF, lG, lH, lI, lJ, lK, bG, lL, d1, lM, lN, lO int64
	var d2, ad, lP, lQ, aM, d3, lR, lS, lT, FQ, FR, FS, lU, lV, lW, d4 int64
	var FT, FU, FV, lX, lY, lZ, d5, FW, FX, FY, l4, l5, l6, d6, FZ, F0 int64
	var l7, l8, l9, ma, F1, F2, mb, mc, md, me, F3, mf, mg, d7, aN, d8 int64
	var aO, F4, T, au, mh, mi, mj, mk, ml, aP, mm, mn, mo, d9, mp, F5 int64
	var mq, ea, eb, mr, bH, ec, ed, ee, ms, mt, F6, mu, mv, mw, mx, F7 int64
	var my, F8, mz, ef, mA, eg, mB, F9, Ga, Gb, mC, mD, Gc, Gd, eh, ei int64
	var ej, mE, Ge, mF, bI, bJ, ek, Gf, mG, Gg, Gh, Gi, mH, mI, mJ, mK int64
	var mL, mM, Gj, Gk, mN, el, mO, mP, mQ, Gl, mR, mS, mT, mU, Gm, Gn int64
	var mV, Go, Gp, Gq, Gr, bK, mW, em, bL, mX, mY, mZ, Gs, en, m0, m1 int64
	var m2, m3, m4, Gt int64
	var U, m5, V, m6, m7, m8, av, m9, P, na, Gu, nb, E, Gv, Gw, eo float64
	var aQ float64
	_ = sW
	ae = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = l0
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(bO)+24)) = l1
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ep
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	nc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	er = 8
	*(*int64)(unsafe.Add(a, uint32(bM-er))) = 4294967296
	es = 12
	aR = bM - es
	*(*int32)(unsafe.Add(a, uint32(aR))) = nc + 48
	*(*int32)(unsafe.Add(a, uint32(eq))) = aR
	et = bM - 16
	*(*int32)(unsafe.Add(a, uint32(et))) = es
	nd = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(nd)+36)) = aR
	eu = *(*int32)(unsafe.Add(a, uint32(e)+112))
	ne = *(*int32)(unsafe.Add(a, uint32(eu)+60))
	*(*int32)(unsafe.Add(a, uint32(eu)+60)) = et
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	bP = bN + er
	bQ = bO + 24
	nf = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = nf + 72
	ng = m.G0
	d = ng - 416
	m.G0 = d
	nh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = nh + ep
	ev = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(ev)+92))
	if ni == ae {
		goto ak
	}
	nr = *(*int32)(unsafe.Add(a, uint32(ev)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	aT = ns
H:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if nt&32 == 0 {
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if ey&3 != 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ey)+28))
	if bU == 0 {
		goto r
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+68)))
	if nu != 1 {
		goto r
	}
	nv = 2
	*(*uint8)(unsafe.Add(a, uint32(bU)+68)) = uint8(nv)
r:
	bV = *(*int32)(unsafe.Add(a, uint32(af)+60))
	ez = bV & 3
	if 2 <= uint32(ez) {
		goto al
	}
	bX = bV & -4
	nz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)))))
	if nz&1 != 0 {
		goto am
	}
	aU = bX
an:
	nB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	if nB&1 != 0 {
		goto ao
	}
	eA = aU
ap:
	nD = *(*int32)(unsafe.Add(a, uint32(eA+32)))
	bY = nD
N:
	nE = *(*int32)(unsafe.Add(a, uint32(bY+52)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(nF+nG+33))))
	s = 0
	lD = *(*int64)(unsafe.Add(a, uint32(bP)))
	lE = *(*int64)(unsafe.Add(a, uint32(bQ)))
	if 18446743528248705024 <= uint64(lE) {
		goto aq
	}
	eB = s
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eB
	if 18446743528248705024 <= uint64(lD) {
		goto as
	}
	eC = 0
at:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eC
	nH = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = nH
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8606586, d+16)
	a = m.M
	c = m.StepsLeft
	eD = e + 52
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eD
	dZ = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dZ
	nI = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eE = d + 56
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eE
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = nI
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = eD
	d0 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = d0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eE
	g = d + 48
	i = d - -64
	switch bZ - 22 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	default:
	case 15:
		goto ax
	case 16:
		goto ay
	case 17:
		goto az
	case 18:
		goto aA
	case 19:
		goto aB
	case 22:
		goto aC
	case 23:
		goto aD
	case 24:
		goto aE
	case 25:
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591892
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	FO = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = FO
	FP = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(FP)+60)) = ne
	m4 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(bO)+24)) = m4
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = m4
	if q != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
I:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(af)+60))
	ew = bR & 3
	if 2 <= uint32(ew) {
		goto aI
	}
	bT = bR & -4
	nm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	if nm&1 != 0 {
		goto aJ
	}
	aS = bT
aK:
	no = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)))))
	if no&1 != 0 {
		goto aL
	}
	ex = aS
aM:
	nq = *(*int32)(unsafe.Add(a, uint32(ex+32)))
	aT = nq
	goto H
aI:
	if ew == 3 {
		goto I
	}
	bS = bR & -4
	nj = 0
	nk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS)))))
	if nk&1 == nj {
		aT = bS
		goto H
	}
	nl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS)))))
	aT = nl & -8
	goto H
aJ:
	nn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	aS = nn & -8
	goto aK
aL:
	np = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)))))
	ex = np & -8
	goto aM
al:
	if ez == 3 {
		goto I
	}
	bW = bV & -4
	nw = 0
	nx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)))))
	if nx&1 == nw {
		bY = bW
		goto N
	}
	ny = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)))))
	bY = ny & -8
	goto N
am:
	nA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)))))
	aU = nA & -8
	goto an
ao:
	nC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	eA = nC & -8
	goto ap
aq:
	eB = base.I32_wrap_i64(int64(uint64(lE)>>32)) & 15
	goto ar
as:
	eC = base.I32_wrap_i64(int64(uint64(lD)>>32)) & 15
	goto at
c:
	FK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	FL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(FK))) = FL
	FM = *(*int32)(unsafe.Add(a, uint32(d)+56))
	FN = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FN
	m.G0 = d + 416
	goto aG
d:
	m.StepsLeft = c - 1
	Fn4323(m, e, af, l2)
	a = m.M
	c = m.StepsLeft
	e8 = 1
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if oJ&3 == 2 {
		q = e8
		goto c
	}
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if oK&1 != 0 {
		q = e8
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+60))
	e9 = b6 & 3
	if 2 <= uint32(e9) {
		goto aN
	}
	b8 = b6 & -4
	oO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)))))
	if oO&1 != 0 {
		goto aO
	}
	aX = b8
aP:
	oQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	if oQ&1 != 0 {
		goto aQ
	}
	fa = aX
aR:
	oS = *(*int32)(unsafe.Add(a, uint32(fa+32)))
	aY = oS
O:
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = e + 16
	oT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + 400
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = oT
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = aY
	oU = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	fb = *(*int32)(unsafe.Add(a, uint32(aY+52)))
	if fb != 0 {
		goto aS
	}
	fc = 0
aT:
	oW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	oY = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = d + 72
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	oZ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(oZ)
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25412100
	mf = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = mf
	fe = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(fe)
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = F
	mg = 0
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = mg
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+132)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = mf
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = oY
	ff = d + 100
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ff
	fg = d + 168
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = fg
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = bP
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = F
	o0 = 25
	*(*uint8)(unsafe.Add(a, uint32(d)+376)) = uint8(o0)
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = oU + fc
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = d + 408
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+348)) = mg
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = -64512
	fh = d + 312
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = fh
	fi = oX & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+377)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(d)+379)) = uint8(fd)
	*(*uint8)(unsafe.Add(a, uint32(d)+378)) = uint8(base.B2i32(fd|fi == F))
	o1 = m.G0
	Q = o1 - fe
	m.G0 = Q
	fj = *(*int32)(unsafe.Add(a, uint32(b)+316))
	d7 = *(*int64)(unsafe.Add(a, uint32(fj)))
	aN = d7 & -4294967296
	if base.B2i32(base.B2i32(aN == -541165879296)|base.B2i32(aN == -515396075520) == F)&base.B2i32(aN != -532575944704) != 0 {
		Y = F
		goto i
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d8 = *(*int64)(unsafe.Add(a, uint32(o2)))
	aO = d8 & -4294967296
	if base.B2i32(base.B2i32(aO == -541165879296)|base.B2i32(aO == -515396075520) == 0)&base.B2i32(aO != -532575944704) != 0 {
		Y = F
		goto i
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	F4 = int64(*(*uint32)(unsafe.Add(a, uint32(o3)+4)))
	if F4<<32 != -541165879296 {
		Y = F
		goto i
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	b9 = o4 - 40
	if 7 < uint32(b9) {
		Y = F
		goto i
	}
	if int32(1)<<(uint(b9)%32)&115 != 0 {
		goto P
	}
	if b9 != 7 {
		Y = F
		goto i
	}
	if aN != -515396075520 {
		goto aU
	}
	ag = base.B2i32(base.I32_wrap_i64(d7) != 0)
Q:
	m9 = float64(1)
	if aO != -541165879296 {
		goto aV
	}
	fk = base.I32_wrap_i64(d8)
	if fk < 0 {
		goto aW
	}
	az = fk
aX:
	P = base.F64_convert_i32_s(ag)
	switch az {
	case 0:
		E = m9
		goto j
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	default:
	}
	if ag == 0 {
		goto a2
	}
	T = base.I64_extend_i32_s(ag)
	au = 1
	aZ = az
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aZ&1 != 0 {
		goto a4
	}
	ea = au
a5:
	if uint32(aZ) <= 1 {
		goto a6
	}
	eb = T & 4294967295
	mr = eb * eb
	bH = 32
	ec = int64(uint64(T) >> (uint(bH) % 64))
	ed = eb * ec
	ee = ed + ed
	ms = mr + ee<<(uint(bH)%64)
	*(*int64)(unsafe.Add(a, uint32(Q))) = ms
	mt = T * (T >> 63)
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(ms) < uint64(mr))) + (ec*ec + (base.I64_extend_i32_u(base.B2i32(uint64(ee) < uint64(ed)))<<(uint(bH)%64) | int64(uint64(ee)>>(uint(bH)%64)))) + (mt + mt)
	F6 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	mu = *(*int64)(unsafe.Add(a, uint32(Q)))
	if F6 == mu>>63 {
		T = mu
		au = ea
		aZ = int32(uint32(aZ) >> 1)
		goto a3
	}
a7:
	m.StepsLeft = c - 1
	Gu = Fn1579(m, P, base.F64_convert_i32_u(az))
	a = m.M
	c = m.StepsLeft
	E = Gu
j:
	ca = 0
	mv = base.I64_reinterpret_f64(E)
	mw = mv & 9223372036854775807
	mx = 9218868437227405312
	if base.B2i32(base.F64_ge(E, float64(-2.147483648e+09)) == ca)|(base.B2i32(mv == int64(-9223372036854775807-1))|base.B2i32(mw == mx)|base.B2i32(uint64(mx) < uint64(mw)))|(base.B2i32(base.F64_le(E, float64(2.147483647e+09)) == ca)|base.F64_ne(E, base.F64_trunc(E))) != 0 {
		Y = ca
		goto i
	}
P:
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fm = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o5 + fm
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o6 + fm
	a0 = 0
	F7 = *(*int64)(unsafe.Add(a, uint32(fj)))
	my = F7 & -4294967296
	if my != -532575944704 {
		goto a8
	}
	fs = d + 88
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ft == pn {
		goto a9
	}
	fu = ft
ba:
	pq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pr = 2
	*(*uint8)(unsafe.Add(a, uint32(fu+pq))) = uint8(pr)
	ps = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fv = ps + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	cc = fv
bb:
	pv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pv == cc {
		goto bc
	}
	fw = cc
bd:
	py = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pz = 0
	*(*uint8)(unsafe.Add(a, uint32(fw+py))) = uint8(pz)
	pA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pA + 1
be:
	pC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pC + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, a0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	pD = Fn4818(m, b)
	a = m.M
	c = m.StepsLeft
	W = pD
R:
	a1 = 1
	pF = *(*int32)(unsafe.Add(a, uint32(b)+320))
	F8 = *(*int64)(unsafe.Add(a, uint32(pF)))
	mz = F8 & -4294967296
	if mz != -532575944704 {
		goto bf
	}
	fC = d + 88
	fD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fD == pW {
		goto bg
	}
	fE = fD
bh:
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p0 = 2
	*(*uint8)(unsafe.Add(a, uint32(fE+pZ))) = uint8(p0)
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fF = p1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF
	ce = fF
bi:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p4 == ce {
		goto bj
	}
	fG = ce
bk:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p8 = 0
	*(*uint8)(unsafe.Add(a, uint32(fG+p7))) = uint8(p8)
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p9 + 1
bl:
	qb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qb + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, a1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	qc = Fn4818(m, b)
	a = m.M
	c = m.StepsLeft
	X = qc
S:
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch qe - 40 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	case 4:
		goto bo
	case 5:
		goto bp
	case 6:
		goto bq
	case 7:
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608953
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = c - 1
	oI = Fn5201(m, e, i, g, r)
	a = m.M
	c = m.StepsLeft
	if oI == 0 {
		q = s
		goto c
	}
	goto d
T:
	oz = m.G0
	z = oz - 32
	m.G0 = z
	me = *(*int64)(unsafe.Add(a, uint32(i)))
	if me&-4294967296 == -493921239040 {
		goto bs
	}
bt:
	e0 = 0
	m.StepsLeft = c - 1
	Fn1069(m, e, 693, e0)
	a = m.M
	c = m.StepsLeft
	e7 = e0
bu:
	m.G0 = z + 32
	if e7 != 0 {
		goto d
	}
	q = s
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(eZ) | -541165879296
	goto d
ay:
	if dZ&-4294967296 != -541165879296 {
		goto bv
	}
	mb = d0
bw:
	if mb&-4294967296 != -541165879296 {
		goto bx
	}
by:
	mc = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if mc&-4294967296 == -493921239040 {
		goto T
	}
	md = *(*int64)(unsafe.Add(a, uint32(d)+48))
	if md&-4294967296 == -493921239040 {
		goto T
	}
	eZ = base.I32_wrap_i64(mc) >> (uint(base.I32_wrap_i64(md)) % 32)
	goto U
ax:
	if dZ&-4294967296 != -541165879296 {
		goto bz
	}
	l7 = d0
bA:
	if l7&-4294967296 != -541165879296 {
		goto bB
	}
bC:
	l8 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if l8&-4294967296 == -493921239040 {
		goto V
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	if l9&-4294967296 == -493921239040 {
		goto V
	}
	eZ = base.I32_wrap_i64(l8) << (uint(base.I32_wrap_i64(l9)) % 32)
	goto U
aw:
	oe = m.G0
	x = oe - 32
	m.G0 = x
	FX = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	if FX<<32 == -541165879296 {
		goto W
	}
	m.StepsLeft = c - 1
	of = Fn1810(m, e, i)
	a = m.M
	c = m.StepsLeft
	if of != 0 {
		goto W
	}
	ay = 0
s:
	m.G0 = x + 32
	if ay != 0 {
		goto d
	}
	q = s
	goto c
av:
	n6 = m.G0
	w = n6 - 32
	m.G0 = w
	FU = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	if FU<<32 == -541165879296 {
		goto X
	}
	m.StepsLeft = c - 1
	n7 = Fn1810(m, e, i)
	a = m.M
	c = m.StepsLeft
	if n7 != 0 {
		goto X
	}
	ax = 0
t:
	m.G0 = w + 32
	if ax != 0 {
		goto d
	}
	q = s
	goto c
au:
	nY = m.G0
	v = nY - 32
	m.G0 = v
	FR = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	if FR<<32 == -541165879296 {
		goto Y
	}
	m.StepsLeft = c - 1
	nZ = Fn1810(m, e, i)
	a = m.M
	c = m.StepsLeft
	if nZ != 0 {
		goto Y
	}
	aw = 0
u:
	m.G0 = v + 32
	if aw != 0 {
		goto d
	}
	q = s
	goto c
aF:
	nO = m.G0
	o = nO - 32
	m.G0 = o
	lF = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(lF) < 18446743536838639616 {
		goto v
	}
	lG = lF & -4294967296
	if lG == -493921239040 {
		goto v
	}
	if lG == -498216206336 {
		goto bD
	}
bE:
	m.StepsLeft = c - 1
	nQ = Fn1672(m, e, i, o+16)
	a = m.M
	c = m.StepsLeft
	if nQ == 0 {
		aa = ae
		goto l
	}
	U = *(*float64)(unsafe.Add(a, uint32(o)+16))
	lI = base.I64_reinterpret_f64(U)
	lJ = lI & 9223372036854775807
	lK = 9218868437227405312
	b0 = 0
	if base.B2i32(lI == int64(-9223372036854775807-1))|base.B2i32(lJ == lK)|base.B2i32(uint64(lK) < uint64(lJ))|base.B2i32(base.F64_ge(U, float64(-2.147483648e+09)) == b0)|(base.B2i32(base.F64_le(U, float64(2.147483647e+09)) == b0)|base.F64_ne(U, base.F64_trunc(U))) == b0 {
		goto bF
	}
	if base.F64_ne(U, U) != 0 {
		goto bG
	}
	m5 = U
bH:
	*(*float64)(unsafe.Add(a, uint32(i))) = m5
v:
	bG = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bG) < 18446743536838639616 {
		ad = bG
		goto J
	}
	lL = bG & -4294967296
	if lL == -493921239040 {
		ad = bG
		goto J
	}
	if lL == -498216206336 {
		goto bI
	}
bJ:
	m.StepsLeft = c - 1
	nS = Fn1672(m, e, g, o+16)
	a = m.M
	c = m.StepsLeft
	if nS == 0 {
		aa = ae
		goto l
	}
	V = *(*float64)(unsafe.Add(a, uint32(o)+16))
	lM = base.I64_reinterpret_f64(V)
	lN = lM & 9223372036854775807
	lO = 9218868437227405312
	b1 = 0
	if base.B2i32(lM == int64(-9223372036854775807-1))|base.B2i32(lN == lO)|base.B2i32(uint64(lO) < uint64(lN))|base.B2i32(base.F64_ge(V, float64(-2.147483648e+09)) == b1)|(base.B2i32(base.F64_le(V, float64(2.147483647e+09)) == b1)|base.F64_ne(V, base.F64_trunc(V))) == b1 {
		goto bK
	}
	if base.F64_ne(V, V) != 0 {
		goto bL
	}
	m6 = V
bM:
	d2 = base.I64_reinterpret_f64(m6)
bN:
	*(*int64)(unsafe.Add(a, uint32(g))) = d2
	ad = d2
J:
	lP = -4294967296
	lQ = ad & lP
	aM = *(*int64)(unsafe.Add(a, uint32(i)))
	if aM&lP != -493921239040 {
		goto bO
	}
	if lQ == -493921239040 {
		goto bP
	}
bQ:
	m.StepsLeft = c - 1
	Fn11038(m, e, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
	aa = ae
l:
	m.G0 = o + 32
	if aa != 0 {
		goto d
	}
	q = s
	goto c
aE:
	m.StepsLeft = c - 1
	nN = Fn5196(m, e, i, g, r)
	a = m.M
	c = m.StepsLeft
	if nN != 0 {
		goto d
	}
	q = s
	goto c
aD:
	m.StepsLeft = c - 1
	nM = Fn5195(m, e, i, g, r)
	a = m.M
	c = m.StepsLeft
	if nM != 0 {
		goto d
	}
	q = s
	goto c
aC:
	m.StepsLeft = c - 1
	nL = Fn5194(m, e, i, g, r)
	a = m.M
	c = m.StepsLeft
	if nL != 0 {
		goto d
	}
	q = s
	goto c
aB:
	m.StepsLeft = c - 1
	nK = Fn5193(m, e, i, g, r)
	a = m.M
	c = m.StepsLeft
	if nK != 0 {
		goto d
	}
	q = s
	goto c
aA:
	m.StepsLeft = c - 1
	nJ = Fn5192(m, e, i, g, r)
	a = m.M
	c = m.StepsLeft
	if nJ != 0 {
		goto d
	}
	q = s
	goto c
bD:
	m.StepsLeft = c - 1
	nP = Fn6869(m, e, 4, i)
	a = m.M
	c = m.StepsLeft
	if nP == 0 {
		aa = ae
		goto l
	}
	lH = *(*int64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(uint64(lH) < 18446743536838639616)|base.B2i32(lH&-4294967296 == -493921239040) != 0 {
		goto v
	}
	goto bE
bF:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(U)) | -541165879296
	goto v
bG:
	m5 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bH
bI:
	m.StepsLeft = c - 1
	nR = Fn6869(m, e, 4, g)
	a = m.M
	c = m.StepsLeft
	if nR == 0 {
		aa = ae
		goto l
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(uint64(d1) < 18446743536838639616)|base.B2i32(d1&-4294967296 == -493921239040) != 0 {
		ad = d1
		goto J
	}
	goto bJ
bK:
	d2 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(V)) | -541165879296
	goto bN
bL:
	m6 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bM
bP:
	*(*uint32)(unsafe.Add(a, uint32(o)+24)) = uint32(aM)
	eG = e + 32
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eG
	nT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eH = o + 16
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eH
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = nT
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eG
	FQ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*uint32)(unsafe.Add(a, uint32(o)+12)) = uint32(FQ)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eH
	m.StepsLeft = c - 1
	b2 = Fn5373(m, e, o+24, o+12)
	a = m.M
	c = m.StepsLeft
	if b2 != 0 {
		goto bR
	}
bS:
	nU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nX
	aa = base.B2i32(b2 != 0)
	goto l
bO:
	if lQ == -493921239040 {
		goto bQ
	}
	if uint64(aM) < 18446743528248705024 {
		goto bT
	}
	m7 = base.F64_convert_i32_s(base.I32_wrap_i64(aM))
bU:
	if uint64(ad) < 18446743528248705024 {
		goto bV
	}
	m8 = base.F64_convert_i32_s(base.I32_wrap_i64(ad))
bW:
	m.StepsLeft = c - 1
	av = Fn1677(m, m7, m8)
	a = m.M
	c = m.StepsLeft
	d3 = base.I64_reinterpret_f64(av)
	lR = d3 & 9223372036854775807
	lS = 9218868437227405312
	eF = 0
	if base.B2i32(d3 == int64(-9223372036854775807-1))|base.B2i32(lR == lS)|base.B2i32(uint64(lS) < uint64(lR))|base.B2i32(base.F64_ge(av, float64(-2.147483648e+09)) == eF)|(base.B2i32(base.F64_le(av, float64(2.147483647e+09)) == eF)|base.F64_ne(av, base.F64_trunc(av))) != 0 {
		goto bX
	}
	lT = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(av)) | -541165879296
bY:
	*(*int64)(unsafe.Add(a, uint32(r))) = lT
	aa = 1
	goto l
bT:
	m7 = base.F64_reinterpret_i64(aM)
	goto bU
bV:
	m8 = base.F64_reinterpret_i64(ad)
	goto bW
bX:
	lT = d3
	goto bY
bR:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(b2) | -493921239040
	goto bS
Y:
	FS = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	if FS<<32 == -541165879296 {
		goto bZ
	}
	m.StepsLeft = c - 1
	n0 = Fn1810(m, e, g)
	a = m.M
	c = m.StepsLeft
	if n0 == 0 {
		aw = 0
		goto u
	}
bZ:
	lU = *(*int64)(unsafe.Add(a, uint32(g)))
	lV = -4294967296
	lW = lU & lV
	d4 = *(*int64)(unsafe.Add(a, uint32(i)))
	if d4&lV != -493921239040 {
		goto b0
	}
	if lW == -493921239040 {
		goto b1
	}
b2:
	eI = 0
	m.StepsLeft = c - 1
	Fn1069(m, e, 693, eI)
	a = m.M
	c = m.StepsLeft
	aw = eI
	goto u
b1:
	*(*uint32)(unsafe.Add(a, uint32(v)+28)) = uint32(d4)
	eJ = e + 32
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = eJ
	n1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eK = v + 20
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eK
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = eJ
	FT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*uint32)(unsafe.Add(a, uint32(v)+16)) = uint32(FT)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v + 8
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eK
	m.StepsLeft = c - 1
	b3 = Fn5378(m, e, v+28, v+16)
	a = m.M
	c = m.StepsLeft
	if b3 != 0 {
		goto b3
	}
b4:
	n2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	n3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	n5 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n5
	aw = base.B2i32(b3 != 0)
	goto u
b0:
	if lW == -493921239040 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = (d4|lU)&4294967295 | -541165879296
	aw = 1
	goto u
b3:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(b3) | -493921239040
	goto b4
X:
	FV = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	if FV<<32 == -541165879296 {
		goto b5
	}
	m.StepsLeft = c - 1
	n8 = Fn1810(m, e, g)
	a = m.M
	c = m.StepsLeft
	if n8 == 0 {
		ax = 0
		goto t
	}
b5:
	lX = *(*int64)(unsafe.Add(a, uint32(g)))
	lY = -4294967296
	lZ = lX & lY
	d5 = *(*int64)(unsafe.Add(a, uint32(i)))
	if d5&lY != -493921239040 {
		goto b6
	}
	if lZ == -493921239040 {
		goto b7
	}
b8:
	eL = 0
	m.StepsLeft = c - 1
	Fn1069(m, e, 693, eL)
	a = m.M
	c = m.StepsLeft
	ax = eL
	goto t
b7:
	*(*uint32)(unsafe.Add(a, uint32(w)+28)) = uint32(d5)
	eM = e + 32
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = eM
	n9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eN = w + 20
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eN
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n9
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = eM
	FW = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*uint32)(unsafe.Add(a, uint32(w)+16)) = uint32(FW)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eN
	m.StepsLeft = c - 1
	b4 = Fn5377(m, e, w+28, w+16)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		goto b9
	}
ca:
	oa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ob = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(oa))) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	od = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(oc))) = od
	ax = base.B2i32(b4 != 0)
	goto t
b6:
	if lZ == -493921239040 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = (d5^lX)&4294967295 | -541165879296
	ax = 1
	goto t
b9:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(b4) | -493921239040
	goto ca
W:
	FY = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	if FY<<32 == -541165879296 {
		goto cb
	}
	m.StepsLeft = c - 1
	og = Fn1810(m, e, g)
	a = m.M
	c = m.StepsLeft
	if og == 0 {
		ay = 0
		goto s
	}
cb:
	l4 = *(*int64)(unsafe.Add(a, uint32(g)))
	l5 = -4294967296
	l6 = l4 & l5
	d6 = *(*int64)(unsafe.Add(a, uint32(i)))
	if d6&l5 != -493921239040 {
		goto cc
	}
	if l6 == -493921239040 {
		goto cd
	}
ce:
	eO = 0
	m.StepsLeft = c - 1
	Fn1069(m, e, 693, eO)
	a = m.M
	c = m.StepsLeft
	ay = eO
	goto s
cd:
	*(*uint32)(unsafe.Add(a, uint32(x)+28)) = uint32(d6)
	eP = e + 32
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = eP
	oh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eQ = x + 20
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eQ
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = oh
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = eP
	FZ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*uint32)(unsafe.Add(a, uint32(x)+16)) = uint32(FZ)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x + 8
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = eQ
	m.StepsLeft = c - 1
	b5 = Fn5376(m, e, x+28, x+16)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto cf
	}
cg:
	oi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(oi))) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ol = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(ok))) = ol
	ay = base.B2i32(b5 != 0)
	goto s
cc:
	if l6 == -493921239040 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = d6&l4&4294967295 | -541165879296
	ay = 1
	goto s
cf:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(b5) | -493921239040
	goto cg
bz:
	m.StepsLeft = c - 1
	om = Fn1810(m, e, i)
	a = m.M
	c = m.StepsLeft
	if om == 0 {
		q = s
		goto c
	}
	F0 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	l7 = F0
	goto bA
bB:
	m.StepsLeft = c - 1
	on = Fn1810(m, e, g)
	a = m.M
	c = m.StepsLeft
	if on == 0 {
		q = s
		goto c
	}
	goto bC
V:
	oo = m.G0
	y = oo - 32
	m.G0 = y
	ma = *(*int64)(unsafe.Add(a, uint32(i)))
	if ma&-4294967296 == -493921239040 {
		goto ch
	}
ci:
	eR = 0
	m.StepsLeft = c - 1
	Fn1069(m, e, 693, eR)
	a = m.M
	c = m.StepsLeft
	eY = eR
cj:
	m.G0 = y + 32
	if eY != 0 {
		goto d
	}
	q = s
	goto c
ck:
	*(*uint32)(unsafe.Add(a, uint32(y)+28)) = uint32(ma)
	eS = e + 32
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = eS
	op = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eT = y + 20
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eT
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = op
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = eS
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eU
	eV = 8
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y + eV
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = eT
	eW = y + 16
	eX = y + 28
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if oq&eV != 0 {
		goto cl
	}
	m.StepsLeft = c - 1
	os = Fn5374(m, e, eX, eW)
	a = m.M
	c = m.StepsLeft
	aV = os
cm:
	if aV != 0 {
		goto cn
	}
co:
	ot = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ow = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ow
	eY = base.B2i32(aV != 0)
	goto cj
ch:
	F1 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	if F1<<32 == -493921239040 {
		goto ck
	}
	goto ci
cl:
	m.StepsLeft = c - 1
	or = Fn5375(m, e, eX, eW)
	a = m.M
	c = m.StepsLeft
	aV = or
	goto cm
cn:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aV) | -493921239040
	goto co
bv:
	m.StepsLeft = c - 1
	ox = Fn1810(m, e, i)
	a = m.M
	c = m.StepsLeft
	if ox == 0 {
		q = s
		goto c
	}
	F2 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	mb = F2
	goto bw
bx:
	m.StepsLeft = c - 1
	oy = Fn1810(m, e, g)
	a = m.M
	c = m.StepsLeft
	if oy == 0 {
		q = s
		goto c
	}
	goto by
cp:
	*(*uint32)(unsafe.Add(a, uint32(z)+28)) = uint32(me)
	e1 = e + 32
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = e1
	oA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e2 = z + 20
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e2
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = oA
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e1
	e3 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = e3
	e4 = 8
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z + e4
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e2
	e5 = z + 16
	e6 = z + 28
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if oB&e4 != 0 {
		goto cq
	}
	m.StepsLeft = c - 1
	oD = Fn5375(m, e, e6, e5)
	a = m.M
	c = m.StepsLeft
	aW = oD
cr:
	if aW != 0 {
		goto cs
	}
ct:
	oE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(z)+20))
	oH = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oH
	e7 = base.B2i32(aW != 0)
	goto bu
bs:
	F3 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	if F3<<32 == -493921239040 {
		goto cp
	}
	goto bt
cq:
	m.StepsLeft = c - 1
	oC = Fn5374(m, e, e6, e5)
	a = m.M
	c = m.StepsLeft
	aW = oC
	goto cr
cs:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aW) | -493921239040
	goto ct
aN:
	if e9 == 3 {
		goto I
	}
	b7 = b6 & -4
	oL = 0
	oM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)))))
	if oM&1 == oL {
		aY = b7
		goto O
	}
	oN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)))))
	aY = oN & -8
	goto O
aO:
	oP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)))))
	aX = oP & -8
	goto aP
aQ:
	oR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	fa = oR & -8
	goto aR
aS:
	oV = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	fc = oV + 33
	goto aT
i:
	m.G0 = Q + 32
	if Y != 0 {
		O = G
		goto f
	}
	a2 = 0
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	fN = qu - 22
	if base.B2i32(17 < uint32(fN))|base.B2i32(int32(1)<<(uint(fN)%32)&229383 == a2) != 0 {
		a3 = a2
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ef = *(*int64)(unsafe.Add(a, uint32(fO)))
	if base.B2i32(uint64(ef) < 18446743536838639616)|base.B2i32(ef&-17179869184 == -532575944704) != 0 {
		goto Z
	}
	mA = ef & -4294967296
	if mA == -489626271744 {
		goto Z
	}
	if mA != -515396075520 {
		a3 = a2
		goto w
	}
Z:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eg = *(*int64)(unsafe.Add(a, uint32(qv)))
	if base.B2i32(uint64(eg) < 18446743536838639616)|base.B2i32(eg&-17179869184 == -532575944704) != 0 {
		goto aa
	}
	mB = eg & -4294967296
	if mB == -489626271744 {
		goto aa
	}
	if mB != -515396075520 {
		a3 = a2
		goto w
	}
aa:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fP = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qw + fP
	qx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qx + fP
	F9 = *(*int64)(unsafe.Add(a, uint32(fO)))
	m.StepsLeft = c - 1
	ai = Fn4889(m, b, 0, F9)
	a = m.M
	c = m.StepsLeft
	qy = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Ga = *(*int64)(unsafe.Add(a, uint32(qy)))
	m.StepsLeft = c - 1
	aj = Fn4889(m, b, 1, Ga)
	a = m.M
	c = m.StepsLeft
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch qz - 22 {
	case 0:
		goto cu
	case 1:
		goto cv
	case 2:
		goto cw
	default:
	case 15:
		goto cx
	case 16:
		goto cy
	case 17:
		goto cz
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598583
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	if aN != -541165879296 {
		ag = 0
		goto Q
	}
	ag = base.I32_wrap_i64(d7)
	goto Q
a2:
	if az&1 != 0 {
		goto cA
	}
	nb = float64(0)
cB:
	E = nb
	goto j
aW:
	if ag != 1 {
		Y = F
		goto i
	}
	goto P
aV:
	if aO != -515396075520 {
		E = m9
		goto j
	}
	az = base.B2i32(base.I32_wrap_i64(d8) != 0)
	goto aX
a1:
	na = base.F64_mul(P, P)
	E = base.F64_mul(na, na)
	goto j
a0:
	E = base.F64_mul(base.F64_mul(P, P), P)
	goto j
aZ:
	E = base.F64_mul(P, P)
	goto j
aY:
	E = P
	goto j
a4:
	fl = Q + 16
	mh = 63
	mi = 4294967295
	mj = T & mi
	mk = au & mi
	ml = mj * mk
	aP = 32
	mm = int64(uint64(T) >> (uint(aP) % 64))
	mn = mk * mm
	mo = int64(uint64(au) >> (uint(aP) % 64))
	d9 = mn + mj*mo
	mp = ml + d9<<(uint(aP)%64)
	*(*int64)(unsafe.Add(a, uint32(fl))) = mp
	*(*int64)(unsafe.Add(a, uint32(fl)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(mp) < uint64(ml))) + (mm*mo + (base.I64_extend_i32_u(base.B2i32(uint64(d9) < uint64(mn)))<<(uint(aP)%64) | int64(uint64(d9)>>(uint(aP)%64)))) + (au*(T>>(uint(mh)%64)) + au>>(uint(mh)%64)*T)
	F5 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	mq = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if F5 != mq>>63 {
		goto a7
	}
	ea = mq
	goto a5
a6:
	E = base.F64_convert_i64_s(ea)
	goto j
cA:
	nb = P
	goto cB
cC:
	m.StepsLeft = c - 1
	pE = Fn4812(m, b, a0)
	a = m.M
	c = m.StepsLeft
	W = pE
	goto R
a8:
	if my != -541165879296 {
		goto cC
	}
	fn = d + 88
	fo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fo == o7 {
		goto cD
	}
	fp = fo
cE:
	pa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pb = 11
	*(*uint8)(unsafe.Add(a, uint32(fp+pa))) = uint8(pb)
	pc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fq = pc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fq
	cb = fq
cF:
	pf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pf == cb {
		goto cG
	}
	fr = cb
cH:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pj = 0
	*(*uint8)(unsafe.Add(a, uint32(fr+pi))) = uint8(pj)
	pk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pk + 1
cI:
	pm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pm + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, a0)
	a = m.M
	c = m.StepsLeft
	W = a0
	goto R
cJ:
	pd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pd)
	pe = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = pe
	goto cF
cD:
	m.StepsLeft = c - 1
	o8 = Fn1773(m, fn, 1)
	a = m.M
	c = m.StepsLeft
	if o8 == 0 {
		goto cJ
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fp = o9
	goto cE
cK:
	pl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pl)
	goto cI
cG:
	m.StepsLeft = c - 1
	pg = Fn1773(m, fn, 1)
	a = m.M
	c = m.StepsLeft
	if pg == 0 {
		goto cK
	}
	ph = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fr = ph
	goto cH
cL:
	pt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pt)
	pu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cc = pu
	goto bb
a9:
	m.StepsLeft = c - 1
	po = Fn1773(m, fs, 1)
	a = m.M
	c = m.StepsLeft
	if po == 0 {
		goto cL
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fu = pp
	goto ba
cM:
	pB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pB)
	goto be
bc:
	m.StepsLeft = c - 1
	pw = Fn1773(m, fs, 1)
	a = m.M
	c = m.StepsLeft
	if pw == 0 {
		goto cM
	}
	px = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fw = px
	goto bd
cN:
	m.StepsLeft = c - 1
	qd = Fn4812(m, b, a1)
	a = m.M
	c = m.StepsLeft
	X = qd
	goto S
bf:
	if mz != -541165879296 {
		goto cN
	}
	fx = d + 88
	fy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fy == pG {
		goto cO
	}
	fz = fy
cP:
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pK = 11
	*(*uint8)(unsafe.Add(a, uint32(fz+pJ))) = uint8(pK)
	pL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fA = pL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fA
	cd = fA
cQ:
	pO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pO == cd {
		goto cR
	}
	fB = cd
cS:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pS = 0
	*(*uint8)(unsafe.Add(a, uint32(fB+pR))) = uint8(pS)
	pT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pT + 1
cT:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pV + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, a1)
	a = m.M
	c = m.StepsLeft
	X = a1
	goto S
cU:
	pM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pM)
	pN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cd = pN
	goto cQ
cO:
	m.StepsLeft = c - 1
	pH = Fn1773(m, fx, 1)
	a = m.M
	c = m.StepsLeft
	if pH == 0 {
		goto cU
	}
	pI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fz = pI
	goto cP
cV:
	pU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(pU)
	goto cT
cR:
	m.StepsLeft = c - 1
	pP = Fn1773(m, fx, 1)
	a = m.M
	c = m.StepsLeft
	if pP == 0 {
		goto cV
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fB = pQ
	goto cS
cW:
	p2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(p2)
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ce = p3
	goto bi
bg:
	m.StepsLeft = c - 1
	pX = Fn1773(m, fC, 1)
	a = m.M
	c = m.StepsLeft
	if pX == 0 {
		goto cW
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fE = pY
	goto bh
cX:
	qa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qa)
	goto bl
bj:
	m.StepsLeft = c - 1
	p5 = Fn1773(m, fC, 1)
	a = m.M
	c = m.StepsLeft
	if p5 == 0 {
		goto cX
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fG = p6
	goto bk
m:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ah
	Y = 1
	goto i
bn:
	m.StepsLeft = c - 1
	Fn11180(m, b, W, X, 1, 81)
	a = m.M
	c = m.StepsLeft
	ah = 8535462
	goto m
br:
	m.StepsLeft = c - 1
	Fn11180(m, b, W, X, 1, 85)
	a = m.M
	c = m.StepsLeft
	ah = 8402283
	goto m
bq:
	m.StepsLeft = c - 1
	Fn11180(m, b, W, X, 1, 84)
	a = m.M
	c = m.StepsLeft
	ah = 8522238
	goto m
bp:
	m.StepsLeft = c - 1
	Fn11180(m, b, W, X, 1, 83)
	a = m.M
	c = m.StepsLeft
	ah = 8403269
	goto m
bo:
	m.StepsLeft = c - 1
	Fn11180(m, b, W, X, 1, 82)
	a = m.M
	c = m.StepsLeft
	ah = 8478920
	goto m
bm:
	fH = d + 88
	fI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fI == qf {
		goto cY
	}
	fJ = fI
cZ:
	qi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qj = 80
	*(*uint8)(unsafe.Add(a, uint32(fJ+qi))) = uint8(qj)
	qk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fK = qk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fK
	cf = fK
c0:
	qn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qn == cf {
		goto c1
	}
	fL = cf
c2:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(fL+qq))) = uint8(fM)
	qr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qr + fM
c3:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qt + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, W)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, X)
	a = m.M
	c = m.StepsLeft
	ah = 8531999
	goto m
c4:
	ql = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ql)
	qm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cf = qm
	goto c0
cY:
	m.StepsLeft = c - 1
	qg = Fn11088(m, fH, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qg == 0 {
		goto c4
	}
	qh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fJ = qh
	goto cZ
c5:
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qs)
	goto c3
c1:
	m.StepsLeft = c - 1
	qo = Fn11088(m, fH, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qo == 0 {
		goto c5
	}
	qp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fL = qp
	goto c2
f:
	if O == 0 {
		goto ab
	}
	FA = *(*int32)(unsafe.Add(a, uint32(d)+408))
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+376)))
	FC = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+414)) = uint16(FC)
	m.StepsLeft = c - 1
	FD = Fn4344(m, e, b, FB, FA, oW, l2, 1, d+414)
	a = m.M
	c = m.StepsLeft
	if FD != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8488471
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25412100
	lz = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if fh != lz {
		goto c7
	}
c8:
	lA = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if fg != lA {
		goto c9
	}
da:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ff != lB {
		goto db
	}
dc:
	FG = *(*int32)(unsafe.Add(a, uint32(d)+80))
	FH = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(FG))) = FH
	FI = *(*int32)(unsafe.Add(a, uint32(d)+400))
	FJ = *(*int32)(unsafe.Add(a, uint32(d)+404))
	*(*int32)(unsafe.Add(a, uint32(FI))) = FJ
	q = 1
	goto c
w:
	if a3 != 0 {
		O = G
		goto f
	}
	a4 = 0
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	gs = r9 - 40
	if base.B2i32(7 < uint32(gs))|base.B2i32(int32(1)<<(uint(gs)%32)&243 == a4) != 0 {
		a5 = a4
		goto x
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mC = *(*int64)(unsafe.Add(a, uint32(gt)))
	if base.B2i32(18446743536838639616 <= uint64(mC))&base.B2i32(21474836479 < uint64(mC+532575944704)) != 0 {
		a5 = a4
		goto x
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mD = *(*int64)(unsafe.Add(a, uint32(sa)))
	if base.B2i32(18446743536838639616 <= uint64(mD))&base.B2i32(21474836479 < uint64(mD+532575944704)) != 0 {
		a5 = a4
		goto x
	}
	sb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gu = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sb + gu
	sc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sc + gu
	Gc = *(*int64)(unsafe.Add(a, uint32(gt)))
	m.StepsLeft = c - 1
	al = Fn4882(m, b, 0, Gc)
	a = m.M
	c = m.StepsLeft
	sd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gd = *(*int64)(unsafe.Add(a, uint32(sd)))
	m.StepsLeft = c - 1
	am = Fn4882(m, b, 1, Gd)
	a = m.M
	c = m.StepsLeft
	se = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch se - 40 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	case 4:
		goto df
	case 5:
		goto dg
	case 6:
		goto dh
	case 7:
		goto di
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8592344
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ak
	a3 = 1
	goto w
cu:
	gl = d + 88
	gm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gm == rU {
		goto dj
	}
	gn = gm
dk:
	rX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rY = 100
	*(*uint8)(unsafe.Add(a, uint32(gn+rX))) = uint8(rY)
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gp = rZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gp
	cm = gp
dl:
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r2 == cm {
		goto dm
	}
	gq = cm
dn:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(gq+r5))) = uint8(gr)
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r6 + gr
do:
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r8 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, aj)
	a = m.M
	c = m.StepsLeft
	ak = 8465252
	goto n
cz:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Gb = *(*int64)(unsafe.Add(a, uint32(ry)))
	ck = d + 88
	ge = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ge == rz {
		goto dp
	}
	gf = ge
dq:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rD = 105
	*(*uint8)(unsafe.Add(a, uint32(gf+rC))) = uint8(rD)
	rE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gg = rE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg
	cl = gg
dr:
	rH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rH == cl {
		goto ds
	}
	gh = cl
dt:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(gh+rK))) = uint8(gi)
	rL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rL + gi
du:
	rN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rN + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, aj)
	a = m.M
	c = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gj == rO {
		goto dv
	}
	gk = gj
dw:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(gk+rR))) = uint8(base.B2i32(uint64(Gb) < 18446743528248705024))
	rS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rS + 1
dx:
	ak = 8423263
	goto n
cy:
	f8 = d + 88
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f9 == rj {
		goto dy
	}
	ga = f9
dz:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rn = 104
	*(*uint8)(unsafe.Add(a, uint32(ga+rm))) = uint8(rn)
	ro = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gb = ro + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	cj = gb
dA:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rr == cj {
		goto dB
	}
	gc = cj
dC:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(gc+ru))) = uint8(gd)
	rv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rv + gd
dD:
	rx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rx + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, aj)
	a = m.M
	c = m.StepsLeft
	ak = 8423233
	goto n
cx:
	f2 = d + 88
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f3 == q4 {
		goto dE
	}
	f4 = f3
dF:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q8 = 103
	*(*uint8)(unsafe.Add(a, uint32(f4+q7))) = uint8(q8)
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f5 = q9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f5
	ci = f5
dG:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rc == ci {
		goto dH
	}
	f6 = ci
dI:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(f6+rf))) = uint8(f7)
	rg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rg + f7
dJ:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ri + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, aj)
	a = m.M
	c = m.StepsLeft
	ak = 8423381
	goto n
cw:
	fW = d + 88
	fX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fX == qP {
		goto dK
	}
	fY = fX
dL:
	qS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qT = 102
	*(*uint8)(unsafe.Add(a, uint32(fY+qS))) = uint8(qT)
	qU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fZ = qU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	ch = fZ
dM:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qX == ch {
		goto dN
	}
	f0 = ch
dO:
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f0+q0))) = uint8(f1)
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q1 + f1
dP:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q3 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, aj)
	a = m.M
	c = m.StepsLeft
	ak = 8523771
	goto n
cv:
	fQ = d + 88
	fR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fR == qA {
		goto dQ
	}
	fS = fR
dR:
	qD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qE = 101
	*(*uint8)(unsafe.Add(a, uint32(fS+qD))) = uint8(qE)
	qF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fT = qF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fT
	cg = fT
dS:
	qI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if qI == cg {
		goto dT
	}
	fU = cg
dU:
	qL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(fU+qL))) = uint8(fV)
	qM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qM + fV
dV:
	qO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qO + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, aj)
	a = m.M
	c = m.StepsLeft
	ak = 8456391
	goto n
dW:
	qG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cg = qH
	goto dS
dQ:
	m.StepsLeft = c - 1
	qB = Fn11088(m, fQ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qB == 0 {
		goto dW
	}
	qC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fS = qC
	goto dR
dX:
	qN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qN)
	goto dV
dT:
	m.StepsLeft = c - 1
	qJ = Fn11088(m, fQ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qJ == 0 {
		goto dX
	}
	qK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fU = qK
	goto dU
dY:
	qV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(qV)
	qW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ch = qW
	goto dM
dK:
	m.StepsLeft = c - 1
	qQ = Fn11088(m, fW, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qQ == 0 {
		goto dY
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fY = qR
	goto dL
dZ:
	q2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(q2)
	goto dP
dN:
	m.StepsLeft = c - 1
	qY = Fn11088(m, fW, 1, 64)
	a = m.M
	c = m.StepsLeft
	if qY == 0 {
		goto dZ
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f0 = qZ
	goto dO
d0:
	ra = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ra)
	rb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ci = rb
	goto dG
dE:
	m.StepsLeft = c - 1
	q5 = Fn11088(m, f2, 1, 64)
	a = m.M
	c = m.StepsLeft
	if q5 == 0 {
		goto d0
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f4 = q6
	goto dF
d1:
	rh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rh)
	goto dJ
dH:
	m.StepsLeft = c - 1
	rd = Fn11088(m, f2, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rd == 0 {
		goto d1
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f6 = re
	goto dI
d2:
	rp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rp)
	rq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cj = rq
	goto dA
dy:
	m.StepsLeft = c - 1
	rk = Fn11088(m, f8, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rk == 0 {
		goto d2
	}
	rl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ga = rl
	goto dz
d3:
	rw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rw)
	goto dD
dB:
	m.StepsLeft = c - 1
	rs = Fn11088(m, f8, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rs == 0 {
		goto d3
	}
	rt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gc = rt
	goto dC
d4:
	rF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rF)
	rG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cl = rG
	goto dr
dp:
	m.StepsLeft = c - 1
	rA = Fn11088(m, ck, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rA == 0 {
		goto d4
	}
	rB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gf = rB
	goto dq
d5:
	rM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rM)
	goto du
ds:
	m.StepsLeft = c - 1
	rI = Fn11088(m, ck, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rI == 0 {
		goto d5
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gh = rJ
	goto dt
d6:
	rT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(rT)
	goto dx
dv:
	m.StepsLeft = c - 1
	rP = Fn11088(m, ck, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rP == 0 {
		goto d6
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gk = rQ
	goto dw
d7:
	r0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(r0)
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = r1
	goto dl
dj:
	m.StepsLeft = c - 1
	rV = Fn11088(m, gl, 1, 64)
	a = m.M
	c = m.StepsLeft
	if rV == 0 {
		goto d7
	}
	rW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gn = rW
	goto dk
d8:
	r7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(r7)
	goto do
dm:
	m.StepsLeft = c - 1
	r3 = Fn11088(m, gl, 1, 64)
	a = m.M
	c = m.StepsLeft
	if r3 == 0 {
		goto d8
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gq = r4
	goto dn
x:
	if a5 != 0 {
		O = G
		goto f
	}
	a6 = 0
	su = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if su != 40 {
		aC = a6
		goto p
	}
	sv = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eh = *(*int64)(unsafe.Add(a, uint32(sv)))
	ei = eh & -4294967296
	if ei == -489626271744 {
		goto d9
	}
	if base.B2i32(ei == -515396075520)|base.B2i32(uint64(eh) < 18446743536838639616)|base.B2i32(ei == -489626271744) != 0 {
		goto ac
	}
	if eh&-17179869184 != -532575944704 {
		aC = a6
		goto p
	}
ac:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Ge = int64(*(*uint32)(unsafe.Add(a, uint32(sx)+4)))
	if Ge<<32 != -489626271744 {
		aC = a6
		goto p
	}
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	sy = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	gB = *(*int32)(unsafe.Add(a, uint32(sy)+2308))
	H = *(*int32)(unsafe.Add(a, uint32(gB)+124))
	if H != 0 {
		goto ea
	}
eb:
	sZ = m.G0
	f = sZ - 1888
	m.G0 = f
	m.StepsLeft = c - 1
	Fn4977(m, 14, 8534886, 0)
	a = m.M
	c = m.StepsLeft
	aB = a7 + 1044
	*(*int32)(unsafe.Add(a, uint32(f)+1864)) = aB
	ao = f + 1868
	mF = 0
	*(*int64)(unsafe.Add(a, uint32(ao))) = mF
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = mF
	s0 = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = s0 + 1
	cu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cu != 0 {
		goto ec
	}
ed:
	cv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if cv != 0 {
		goto ee
	}
ef:
	s3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(s3+164))) = f + 1856
	*(*int32)(unsafe.Add(a, uint32(f)+1856)) = a7
	s4 = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1860)) = s4
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = 28
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gS)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = I
	bI = 4
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 4
	m.StepsLeft = c - 1
	Fn4371(m, f+96)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+776)) = I
	ek = 8
	*(*int64)(unsafe.Add(a, uint32(f)+768)) = ek
	*(*int32)(unsafe.Add(a, uint32(f)+788)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+800)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(f)+812)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+792)) = ek
	*(*int32)(unsafe.Add(a, uint32(f)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+804)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+836)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+816)) = bI
	*(*uint16)(unsafe.Add(a, uint32(f)+840)) = uint16(gS)
	*(*int64)(unsafe.Add(a, uint32(f)+828)) = ek
	ab = f + 844
	*(*int64)(unsafe.Add(a, uint32(ab)+460)) = bJ
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(ab)+468)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ab))) = f + 856
	gT = f + 1324
	*(*int32)(unsafe.Add(a, uint32(ab)+484)) = gT
	*(*int32)(unsafe.Add(a, uint32(ab)+480)) = gT
	*(*int32)(unsafe.Add(a, uint32(ab)+476)) = f + 1316
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = an
	a5 = 1
	goto x
dd:
	gv = d + 88
	gw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gw == sf {
		goto eg
	}
	gx = gw
eh:
	si = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sj = 74
	*(*uint8)(unsafe.Add(a, uint32(gx+si))) = uint8(sj)
	sk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gy = sk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gy
	cn = gy
ei:
	sn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if sn == cn {
		goto ej
	}
	gz = cn
ek:
	sq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(gz+sq))) = uint8(gA)
	sr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sr + gA
el:
	st = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = st + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, al)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, am)
	a = m.M
	c = m.StepsLeft
	an = 8531977
	goto o
di:
	m.StepsLeft = c - 1
	Fn11180(m, b, al, am, 1, 79)
	a = m.M
	c = m.StepsLeft
	an = 8402261
	goto o
dh:
	m.StepsLeft = c - 1
	Fn11180(m, b, al, am, 1, 78)
	a = m.M
	c = m.StepsLeft
	an = 8522189
	goto o
dg:
	m.StepsLeft = c - 1
	Fn11180(m, b, al, am, 1, 77)
	a = m.M
	c = m.StepsLeft
	an = 8403220
	goto o
df:
	m.StepsLeft = c - 1
	Fn11180(m, b, al, am, 1, 76)
	a = m.M
	c = m.StepsLeft
	an = 8478871
	goto o
de:
	m.StepsLeft = c - 1
	Fn11180(m, b, al, am, 1, 75)
	a = m.M
	c = m.StepsLeft
	an = 8535413
	goto o
em:
	sl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(sl)
	sm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = sm
	goto ei
eg:
	m.StepsLeft = c - 1
	sg = Fn11088(m, gv, 1, 64)
	a = m.M
	c = m.StepsLeft
	if sg == 0 {
		goto em
	}
	sh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gx = sh
	goto eh
en:
	ss = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ss)
	goto el
ej:
	m.StepsLeft = c - 1
	so = Fn11088(m, gv, 1, 64)
	a = m.M
	c = m.StepsLeft
	if so == 0 {
		goto en
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gz = sp
	goto ek
ad:
	if g5 != 0 {
		O = G
		goto f
	}
	a8 = 0
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if tt != 40 {
		aD = a8
		goto y
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Gf = int64(*(*uint32)(unsafe.Add(a, uint32(g6)+4)))
	mG = Gf << 32
	if mG != -489626271744 {
		goto eo
	}
	tv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gh = int64(*(*uint32)(unsafe.Add(a, uint32(tv)+4)))
	if Gh<<32 != -498216206336 {
		aD = a8
		goto y
	}
ep:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g7 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tw + g7
	tx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tx + g7
	S = d + 88
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Gi = int64(*(*uint32)(unsafe.Add(a, uint32(g6)+4)))
	if Gi<<32 == -489626271744 {
		goto eq
	}
	if a9 == g8 {
		goto er
	}
	hg = a9
es:
	tX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tY = 0
	*(*uint8)(unsafe.Add(a, uint32(hg+tX))) = uint8(tY)
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hh = tZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hh
	cC = hh
et:
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t2 == cC {
		goto eu
	}
	hi = cC
ev:
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t6 = 0
	*(*uint8)(unsafe.Add(a, uint32(hi+t5))) = uint8(t6)
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t7 + 1
ew:
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t9 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	hj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ua = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hj == ua {
		goto ex
	}
	hk = hj
ey:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ue = 7
	*(*uint8)(unsafe.Add(a, uint32(hk+ud))) = uint8(ue)
	uf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hl = uf + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hl
	hm = hl
ez:
	cD = hm
eA:
	ui = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ui == cD {
		goto eB
	}
	hn = cD
eC:
	ul = *(*int32)(unsafe.Add(a, uint32(b)+16))
	um = 0
	*(*uint8)(unsafe.Add(a, uint32(hn+ul))) = uint8(um)
	un = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = un + 1
eD:
	up = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ho = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = up + ho
	m.StepsLeft = c - 1
	Fn4706(m, b, ho)
	a = m.M
	c = m.StepsLeft
	hp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	uq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hp == uq {
		goto eE
	}
	hq = hp
eF:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uu = 145
	*(*uint8)(unsafe.Add(a, uint32(hq+ut))) = uint8(uu)
	uv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hr = uv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hr
	cE = hr
eG:
	uy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uy == cE {
		goto eH
	}
	hs = cE
eI:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ht = 1
	*(*uint8)(unsafe.Add(a, uint32(hs+uB))) = uint8(ht)
	uC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uC + ht
eJ:
	cF = 1
	uE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uE + cF
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, cF)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8430572
	aD = cF
y:
	if aD != 0 {
		O = G
		goto f
	}
	k = 0
	uF = m.G0
	cG = uF - 16
	m.G0 = cG
	uG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mH = *(*int64)(unsafe.Add(a, uint32(uG)))
	if mH&-4294967296 != -493921239040 {
		l = k
		goto a
	}
	uH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mI = *(*int64)(unsafe.Add(a, uint32(uH)))
	if mI&-4294967296 != -493921239040 {
		l = k
		goto a
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	hv = hu - 22
	if base.B2i32(25 < uint32(hv))|base.B2i32(int32(1)<<(uint(hv)%32)&63799303 == 0) != 0 {
		l = k
		goto a
	}
	cH = base.I32_wrap_i64(mH)
	hw = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if 1 < uint32(hw) {
		l = k
		goto a
	}
	if hw == 0 {
		t = k
		goto ae
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if uI&8 != 0 {
		goto eK
	}
	if ba < 0 {
		l = k
		goto a
	}
	t = ba
ae:
	cI = base.I32_wrap_i64(mI)
	hx = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if 1 < uint32(hx) {
		l = k
		goto a
	}
	if hx == 0 {
		goto eL
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if uJ&8 != 0 {
		goto eM
	}
	if bb < 0 {
		l = k
		goto a
	}
	p = bb
af:
	switch hu - 22 {
	case 0, 1, 2:
		goto g
	default:
	case 15:
		goto eN
	case 16:
		goto eO
	case 18:
		goto eP
	case 19:
		goto eQ
	case 22:
		goto eR
	case 23:
		goto eS
	case 24:
		goto eT
	case 25:
		goto eU
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607901
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g5 = aC
	goto ad
d9:
	sw = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ej = *(*int64)(unsafe.Add(a, uint32(sw)))
	if uint64(ej) < 18446743536838639616 {
		goto K
	}
	mE = ej & -4294967296
	if base.B2i32(mE == -515396075520)|base.B2i32(mE == -489626271744) != 0 {
		goto K
	}
	if ej&-17179869184 != -532575944704 {
		goto ac
	}
	goto K
eV:
	if ct == 0 {
		goto eW
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gX = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s8 + gX
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s9 + gX
	ta = *(*int32)(unsafe.Add(a, uint32(b)+316))
	m.StepsLeft = c - 1
	tb = Fn4847(m, b, 0, ta)
	a = m.M
	c = m.StepsLeft
	gY = 1
	tc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	m.StepsLeft = c - 1
	td = Fn4847(m, b, gY, tc)
	a = m.M
	c = m.StepsLeft
	gZ = d + 88
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	te = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g0 == te {
		goto eX
	}
	g1 = g0
eY:
	th = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ti = 144
	*(*uint8)(unsafe.Add(a, uint32(g1+th))) = uint8(ti)
	tj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g2 = tj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g2
	cA = g2
eZ:
	tm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if tm == cA {
		goto e0
	}
	g3 = cA
e1:
	tp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g3+tp))) = uint8(g4)
	tq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tq + g4
e2:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ts + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, tb)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, td)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(ct), 10)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8430618
	aC = gY
	goto p
ea:
	aA = H & -1048576
	sz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if sz == 0 {
		goto e3
	}
	sA = *(*int32)(unsafe.Add(a, uint32(H-8)))
	gC = sA & -4
e4:
	sB = *(*int32)(unsafe.Add(a, uint32(gC)))
	sC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sB)+8))))
	if sC != 0 {
		goto e5
	}
	gD = aA - -64
	sI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gD+int32(uint32(H)>>6)&16380-256)))))
	gE = int32(uint32(H) >> 3)
	if int32(uint32(sI)>>(uint(gE)%32))&1 != 0 {
		goto z
	}
	gF = 1
	gG = gE&131071 + gF
	sJ = 0
	sK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gD+int32(uint32(gG)>>3)&32764-256)))))
	if int32(uint32(sK)>>(uint(gG)%32))&gF == sJ {
		goto z
	}
	gH = 7
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	gI = *(*int32)(unsafe.Add(a, uint32(sL<<2)+uint32(_consts[13])))
	if uint32(gH) <= uint32(gI) {
		goto e6
	}
	gJ = gI
e7:
	co = H | gJ
	cp = 0
	sM = m.G0
	R = sM - 16
	m.G0 = R
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(cp)
	sN = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(sN+172)))
	if gK != 0 {
		goto e8
	}
	gN = cp
e9:
	cr = co & -1048576
	sO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if sO == 0 {
		goto fa
	}
	sP = *(*int32)(unsafe.Add(a, uint32(co&-8-8)))
	gO = sP & -4
fb:
	sQ = *(*int32)(unsafe.Add(a, uint32(gO)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+12))
	if sR != 1 {
		goto fc
	}
	gQ = gN
fd:
	if gQ == 0 {
		goto ag
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if cs == 0 {
		goto ag
	}
	sW = 8
	sX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs)+8))))
	sY = sX - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cs)+8)), uint32(sY))
ag:
	m.G0 = R + 16
z:
	ct = *(*int32)(unsafe.Add(a, uint32(gB+124)))
	if ct != 0 {
		goto eV
	}
	goto eb
e3:
	gC = aA + 32
	goto e4
e5:
	sD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA+int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(sD)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto z
	}
	sE = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+4))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG<<2)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	Fn3508(m, sF, H, sH)
	a = m.M
	c = m.StepsLeft
	goto z
e6:
	gJ = gH
	goto e7
e8:
	cq = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cq
	if cq != 0 {
		goto fe
	}
ff:
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(gM)
	gN = gM
	goto e9
fe:
	gL = 0
	m.StepsLeft = c - 1
	Fn1154(m, cq, 8495374, gL, R+8, 31, gL)
	a = m.M
	c = m.StepsLeft
	goto ff
fg:
	gR = 0
	m.StepsLeft = c - 1
	Fn10874(m, gR, gR)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	gO = cr + 32
	goto fb
fc:
	gP = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(gP)+3444))
	if sS == 0 {
		goto fg
	}
	sT = *(*int32)(unsafe.Add(a, uint32(gP)+3440))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	m.StepsLeft = c - 1
	Fn3524(m, sU, co)
	a = m.M
	c = m.StepsLeft
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	gQ = sV
	goto fd
ec:
	*(*int32)(unsafe.Add(a, uint32(ao))) = cu
	s1 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = s1
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cv
	s2 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = s2
	goto ef
eW:
	A = *(*int32)(unsafe.Add(a, uint32(b)+288))
	s5 = *(*int32)(unsafe.Add(a, uint32(A)+1100))
	if s5 < 2 {
		aC = a6
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A)+1100)) = 0
	cw = A + 1104
	s6 = *(*int32)(unsafe.Add(a, uint32(A)+1104))
	if cw == s6 {
		goto fh
	}
fi:
	*(*int64)(unsafe.Add(a, uint32(A)+1120)) = -523986010112
	cy = A + 1128
	s7 = *(*int32)(unsafe.Add(a, uint32(A)+1128))
	if cy == s7 {
		goto fj
	}
fk:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(A)+1140)) = gW
	g5 = gW
	goto ad
fh:
	*(*int64)(unsafe.Add(a, uint32(A)+1120)) = -523986010112
	cx = *(*int32)(unsafe.Add(a, uint32(A)+112))
	*(*int32)(unsafe.Add(a, uint32(A)+1104)) = cx + 3936
	gU = *(*int32)(unsafe.Add(a, uint32(cx)+3940))
	*(*int32)(unsafe.Add(a, uint32(A)+1108)) = gU
	*(*int32)(unsafe.Add(a, uint32(gU))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx)+3940)) = cw
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(A)+1140)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(A)+112))
	*(*int32)(unsafe.Add(a, uint32(A)+1128)) = cz + 3816
	gV = *(*int32)(unsafe.Add(a, uint32(cz)+3820))
	*(*int32)(unsafe.Add(a, uint32(A)+1132)) = gV
	*(*int32)(unsafe.Add(a, uint32(gV))) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+3820)) = cy
	goto fk
fl:
	tk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tk)
	tl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cA = tl
	goto eZ
eX:
	m.StepsLeft = c - 1
	tf = Fn11088(m, gZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tf == 0 {
		goto fl
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g1 = tg
	goto eY
fm:
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tr)
	goto e2
e0:
	m.StepsLeft = c - 1
	tn = Fn11088(m, gZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tn == 0 {
		goto fm
	}
	to = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g3 = to
	goto e1
eo:
	if mG != -498216206336 {
		aD = a8
		goto y
	}
	tu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gg = int64(*(*uint32)(unsafe.Add(a, uint32(tu)+4)))
	if Gg<<32 == -489626271744 {
		goto ep
	}
	aD = a8
	goto y
eq:
	if a9 == g8 {
		goto fn
	}
	g9 = a9
fo:
	tA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tB = 7
	*(*uint8)(unsafe.Add(a, uint32(g9+tA))) = uint8(tB)
	tC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ha = tC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ha
	cB = ha
fp:
	tF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if tF == cB {
		goto fq
	}
	hb = cB
fr:
	tI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tJ = 0
	*(*uint8)(unsafe.Add(a, uint32(hb+tI))) = uint8(tJ)
	tK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tK + 1
fs:
	tM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tM + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	hc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hc == tN {
		goto ft
	}
	hd = hc
fu:
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tR = 0
	*(*uint8)(unsafe.Add(a, uint32(hd+tQ))) = uint8(tR)
	tS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	he = tS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = he
	hf = he
fv:
	cD = hf
	goto eA
fw:
	tD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tD)
	tE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cB = tE
	goto fp
fn:
	m.StepsLeft = c - 1
	ty = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ty == 0 {
		goto fw
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g9 = tz
	goto fo
fx:
	tL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tL)
	goto fs
fq:
	m.StepsLeft = c - 1
	tG = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tG == 0 {
		goto fx
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hb = tH
	goto fr
fy:
	tT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(tT)
	tU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hf = tU
	goto fv
ft:
	m.StepsLeft = c - 1
	tO = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tO == 0 {
		goto fy
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hd = tP
	goto fu
fz:
	t0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(t0)
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cC = t1
	goto et
er:
	m.StepsLeft = c - 1
	tV = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if tV == 0 {
		goto fz
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hg = tW
	goto es
fA:
	t8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(t8)
	goto ew
eu:
	m.StepsLeft = c - 1
	t3 = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if t3 == 0 {
		goto fA
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hi = t4
	goto ev
fB:
	ug = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hm = uh
	goto ez
ex:
	m.StepsLeft = c - 1
	ub = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ub == 0 {
		goto fB
	}
	uc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hk = uc
	goto ey
fC:
	uo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uo)
	goto eD
eB:
	m.StepsLeft = c - 1
	uj = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if uj == 0 {
		goto fC
	}
	uk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hn = uk
	goto eC
fD:
	uw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uw)
	ux = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cE = ux
	goto eG
eE:
	m.StepsLeft = c - 1
	ur = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ur == 0 {
		goto fD
	}
	us = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hq = us
	goto eF
fE:
	uD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uD)
	goto eJ
eH:
	m.StepsLeft = c - 1
	uz = Fn11088(m, S, 1, 64)
	a = m.M
	c = m.StepsLeft
	if uz == 0 {
		goto fE
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hs = uA
	goto eI
a:
	m.G0 = cG + 16
	if l != 0 {
		O = G
		goto f
	}
	dd = 0
	yd = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Gj = int64(*(*uint32)(unsafe.Add(a, uint32(yd)+4)))
	if Gj<<32 != -493921239040 {
		bf = dd
		goto A
	}
	ye = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gk = int64(*(*uint32)(unsafe.Add(a, uint32(ye)+4)))
	if Gk<<32 != -493921239040 {
		bf = dd
		goto A
	}
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	jc = yf - 22
	if base.B2i32(25 < uint32(jc))|base.B2i32(int32(1)<<(uint(jc)%32)&63799303 == 0) != 0 {
		bf = dd
		goto A
	}
	yg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jd = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yg + jd
	yh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yh + jd
	j = d + 88
	je = *(*int32)(unsafe.Add(a, uint32(b)+20))
	yi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if je == yi {
		goto fF
	}
	jf = je
fG:
	yl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ym = 9
	*(*uint8)(unsafe.Add(a, uint32(jf+yl))) = uint8(ym)
	yn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jg = yn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jg
	de = jg
fH:
	yq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if yq == de {
		goto fI
	}
	jh = de
fJ:
	yt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yu = 0
	*(*uint8)(unsafe.Add(a, uint32(jh+yt))) = uint8(yu)
	yv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yv + 1
fK:
	yx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yx + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ji = *(*int32)(unsafe.Add(a, uint32(b)+20))
	yy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ji == yy {
		goto fL
	}
	jj = ji
fM:
	yB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yC = 9
	*(*uint8)(unsafe.Add(a, uint32(jj+yB))) = uint8(yC)
	yD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jk = yD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk
	df = jk
fN:
	yG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if yG == df {
		goto fO
	}
	jl = df
fP:
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yK = 0
	*(*uint8)(unsafe.Add(a, uint32(jl+yJ))) = uint8(yK)
	yL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yL + 1
fQ:
	yN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yN + jm
	m.StepsLeft = c - 1
	Fn4706(m, b, jm)
	a = m.M
	c = m.StepsLeft
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch yO - 22 {
	case 0:
		goto fR
	case 1:
		goto fS
	case 2:
		goto fT
	default:
	case 15:
		goto fU
	case 16:
		goto fV
	case 18:
		goto fW
	case 19:
		goto fX
	case 22:
		goto fY
	case 23:
		goto fZ
	case 24:
		goto f0
	case 25:
		goto f1
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585793
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	if 2147483648 < uint32(ba) {
		l = k
		goto a
	}
	t = 0 - ba
	goto ae
eL:
	p = 0
	goto af
eM:
	if 2147483648 < uint32(bb) {
		l = k
		goto a
	}
	p = 0 - bb
	goto af
g:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hG = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uK + hG
	uL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uL + hG
	ap = d + 88
	hH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hH == uM {
		goto f2
	}
	hI = hH
f3:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uQ = 9
	*(*uint8)(unsafe.Add(a, uint32(hI+uP))) = uint8(uQ)
	uR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hJ = uR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hJ
	cN = hJ
f4:
	uU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uU == cN {
		goto f5
	}
	hK = cN
f6:
	uX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uY = 0
	*(*uint8)(unsafe.Add(a, uint32(hK+uX))) = uint8(uY)
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uZ + 1
f7:
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u1 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	hL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hL == u2 {
		goto f8
	}
	hM = hL
f9:
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u6 = 9
	*(*uint8)(unsafe.Add(a, uint32(hM+u5))) = uint8(u6)
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hN = u7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hN
	cO = hN
ga:
	va = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if va == cO {
		goto gb
	}
	hO = cO
gc:
	vd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ve = 0
	*(*uint8)(unsafe.Add(a, uint32(hO+vd))) = uint8(ve)
	vf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vf + 1
gd:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vh + cP
	m.StepsLeft = c - 1
	Fn4706(m, b, cP)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	J = Fn11177(m, b, 0, cP, 92)
	a = m.M
	c = m.StepsLeft
	hP = 1
	m.StepsLeft = c - 1
	K = Fn11177(m, b, hP, hP, 92)
	a = m.M
	c = m.StepsLeft
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch vi - 22 {
	case 0:
		goto ge
	case 1:
		goto gf
	case 2:
		goto gg
	default:
	case 15:
		goto gh
	case 16:
		goto gi
	case 18:
		goto gj
	case 19:
		goto gk
	case 22:
		goto gl
	case 23:
		goto gm
	case 24:
		goto gn
	case 25:
		goto gp
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607901
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	if base.B2i32(p < 0)^base.B2i32(t+p < t) != 0 {
		l = k
		goto a
	}
	goto g
eO:
	hE = 0
	if base.B2i32(t == hE)|base.B2i32(hE <= p) != 0 {
		goto g
	}
	if uint32(p) < 4294967265 {
		l = k
		goto a
	}
	hF = 0 - p
	if t == t<<(uint(hF)%32)>>(uint(hF)%32) {
		goto g
	}
	l = k
	goto a
eN:
	hD = 0
	if base.B2i32(t == hD)|base.B2i32(p <= hD) != 0 {
		goto g
	}
	if 31 < uint32(p) {
		l = k
		goto a
	}
	if t<<(uint(p)%32)>>(uint(p)%32) == t {
		goto g
	}
	l = k
	goto a
eU:
	bc = 0
	if p < bc {
		be = bc
		goto L
	}
	switch t + 1 {
	case 0:
		goto gq
	default:
	case 2:
		cM = t
		goto M
	}
	cJ = 1
	cK = t
	bd = p
gr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bd&1 != 0 {
		goto gs
	}
	cL = cJ
gt:
	if uint32(bd) < 2 {
		goto gu
	}
	mL = base.I64_extend_i32_s(cK)
	mM = mL * mL
	hA = base.I32_wrap_i64(mM)
	if base.I32_wrap_i64(int64(uint64(mM)>>32)) == hA>>31 {
		cJ = cL
		cK = hA
		bd = int32(uint32(bd) >> 1)
		goto gr
	}
	be = bc
L:
	if be != 0 {
		goto g
	}
	l = k
	goto a
eT:
	if p != 0 {
		goto g
	}
	l = k
	goto a
eS:
	if p == 0 {
		l = k
		goto a
	}
	if base.B2i32(t != -2147483648)|base.B2i32(p != -1) != 0 {
		goto g
	}
	l = k
	goto a
eR:
	mJ = base.I64_extend_i32_s(t) * base.I64_extend_i32_s(p)
	if base.I32_wrap_i64(int64(uint64(mJ)>>32)) == base.I32_wrap_i64(mJ)>>31 {
		goto g
	}
	l = k
	goto a
eQ:
	hy = 0
	if base.B2i32(t-p < t)^base.B2i32(hy < p) == hy {
		goto g
	}
	l = k
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(cG+12))) = cM
	be = 1
	goto L
gq:
	hB = 1
	if p&hB != 0 {
		goto gv
	}
	hC = hB
gw:
	cM = hC
	goto M
gs:
	mK = base.I64_extend_i32_s(cJ) * base.I64_extend_i32_s(cK)
	hz = base.I32_wrap_i64(mK)
	if base.I32_wrap_i64(int64(uint64(mK)>>32)) != hz>>31 {
		be = bc
		goto L
	}
	cL = hz
	goto gt
gu:
	cM = cL
	goto M
gv:
	hC = -1
	goto gw
gx:
	uS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(uS)
	uT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cN = uT
	goto f4
f2:
	m.StepsLeft = c - 1
	uN = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if uN == 0 {
		goto gx
	}
	uO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hI = uO
	goto f3
gy:
	u0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(u0)
	goto f7
f5:
	m.StepsLeft = c - 1
	uV = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if uV == 0 {
		goto gy
	}
	uW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hK = uW
	goto f6
gz:
	u8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(u8)
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cO = u9
	goto ga
f8:
	m.StepsLeft = c - 1
	u3 = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if u3 == 0 {
		goto gz
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hM = u4
	goto f9
gA:
	vg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vg)
	goto gd
gb:
	m.StepsLeft = c - 1
	vb = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if vb == 0 {
		goto gA
	}
	vc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hO = vc
	goto gc
h:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = L
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	xY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i6 == xY {
		goto gB
	}
	i7 = i6
gC:
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x2 = 93
	*(*uint8)(unsafe.Add(a, uint32(i7+x1))) = uint8(x2)
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i8 = x3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8
	dc = i8
gD:
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x6 == dc {
		goto gE
	}
	i9 = dc
gF:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ja = 1
	*(*uint8)(unsafe.Add(a, uint32(i9+x9))) = uint8(ja)
	ya = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ya + ja
gG:
	jb = 1
	yc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yc + jb
	m.StepsLeft = c - 1
	Fn4706(m, b, N)
	a = m.M
	c = m.StepsLeft
	l = jb
	goto a
gj:
	iZ = d + 88
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i0 == xJ {
		goto gH
	}
	i1 = i0
gI:
	xM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xN = 94
	*(*uint8)(unsafe.Add(a, uint32(i1+xM))) = uint8(xN)
	xO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i2 = xO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2
	da = i2
gJ:
	xR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if xR == da {
		goto gK
	}
	i3 = da
gL:
	xU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(i3+xU))) = uint8(i4)
	xV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xV + i4
gM:
	xX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xX + i5
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db + i5
	m.StepsLeft = c - 1
	Fn4706(m, b, db)
	a = m.M
	c = m.StepsLeft
	L = 8532020
	N = db
	goto h
gi:
	iS = d + 88
	iT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	xu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iT == xu {
		goto gN
	}
	iU = iT
gO:
	xx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xy = 117
	*(*uint8)(unsafe.Add(a, uint32(iU+xx))) = uint8(xy)
	xz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iV = xz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV
	c8 = iV
gP:
	xC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if xC == c8 {
		goto gQ
	}
	iW = c8
gR:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(iW+xF))) = uint8(iX)
	xG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xG + iX
gS:
	xI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xI + iY
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c9 + iY
	m.StepsLeft = c - 1
	Fn4706(m, b, c9)
	a = m.M
	c = m.StepsLeft
	L = 8423301
	N = c9
	goto h
gh:
	iL = d + 88
	iM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	xf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iM == xf {
		goto gT
	}
	iN = iM
gU:
	xi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xj = 116
	*(*uint8)(unsafe.Add(a, uint32(iN+xi))) = uint8(xj)
	xk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iO = xk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iO
	c6 = iO
gV:
	xn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if xn == c6 {
		goto gW
	}
	iP = c6
gX:
	xq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iQ = 1
	*(*uint8)(unsafe.Add(a, uint32(iP+xq))) = uint8(iQ)
	xr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xr + iQ
gY:
	xt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xt + iR
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7 + iR
	m.StepsLeft = c - 1
	Fn4706(m, b, c7)
	a = m.M
	c = m.StepsLeft
	L = 8423410
	N = c7
	goto h
gg:
	iE = d + 88
	iF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iF == w0 {
		goto gZ
	}
	iG = iF
g0:
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w4 = 115
	*(*uint8)(unsafe.Add(a, uint32(iG+w3))) = uint8(w4)
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iH = w5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iH
	c4 = iH
g1:
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w8 == c4 {
		goto g2
	}
	iI = c4
g3:
	xb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iJ = 1
	*(*uint8)(unsafe.Add(a, uint32(iI+xb))) = uint8(iJ)
	xc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xc + iJ
g4:
	xe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xe + iK
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5 + iK
	m.StepsLeft = c - 1
	Fn4706(m, b, c5)
	a = m.M
	c = m.StepsLeft
	L = 8523797
	N = c5
	goto h
gf:
	ix = d + 88
	iy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	wL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iy == wL {
		goto g5
	}
	iz = iy
g6:
	wO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wP = 114
	*(*uint8)(unsafe.Add(a, uint32(iz+wO))) = uint8(wP)
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iA = wQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA
	c2 = iA
g7:
	wT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if wT == c2 {
		goto g8
	}
	iB = c2
g9:
	wW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iC = 1
	*(*uint8)(unsafe.Add(a, uint32(iB+wW))) = uint8(iC)
	wX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wX + iC
ha:
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wZ + iD
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3 + iD
	m.StepsLeft = c - 1
	Fn4706(m, b, c3)
	a = m.M
	c = m.StepsLeft
	L = 8456417
	N = c3
	goto h
ge:
	iq = d + 88
	ir = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ww = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ir == ww {
		goto hb
	}
	is = ir
hc:
	wz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wA = 113
	*(*uint8)(unsafe.Add(a, uint32(is+wz))) = uint8(wA)
	wB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	it = wB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = it
	c0 = it
hd:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if wE == c0 {
		goto he
	}
	iu = c0
hf:
	wH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iv = 1
	*(*uint8)(unsafe.Add(a, uint32(iu+wH))) = uint8(iv)
	wI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wI + iv
hg:
	wK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wK + iw
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c1 + iw
	m.StepsLeft = c - 1
	Fn4706(m, b, c1)
	a = m.M
	c = m.StepsLeft
	L = 8465277
	N = c1
	goto h
gp:
	ij = d + 88
	ik = *(*int32)(unsafe.Add(a, uint32(b)+20))
	wh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ik == wh {
		goto hh
	}
	il = ik
hi:
	wk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wl = 99
	*(*uint8)(unsafe.Add(a, uint32(il+wk))) = uint8(wl)
	wm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	im = wm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im
	cY = im
hj:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if wp == cY {
		goto hk
	}
	in = cY
hl:
	ws = *(*int32)(unsafe.Add(a, uint32(b)+16))
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(in+ws))) = uint8(io)
	wt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wt + io
hm:
	wv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ip = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wv + ip
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ + ip
	m.StepsLeft = c - 1
	Fn4706(m, b, cZ)
	a = m.M
	c = m.StepsLeft
	L = 8402304
	N = cZ
	goto h
gn:
	ib = d + 88
	ic = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ic == v2 {
		goto hn
	}
	id = ic
ho:
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v6 = 98
	*(*uint8)(unsafe.Add(a, uint32(id+v5))) = uint8(v6)
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ie = v7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ie
	cW = ie
hp:
	wa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if wa == cW {
		goto hq
	}
	ig = cW
hr:
	wd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ih = 1
	*(*uint8)(unsafe.Add(a, uint32(ig+wd))) = uint8(ih)
	we = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = we + ih
hs:
	wg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wg + ii
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX + ii
	m.StepsLeft = c - 1
	Fn4706(m, b, cX)
	a = m.M
	c = m.StepsLeft
	L = 8522259
	N = cX
	goto h
gm:
	h4 = d + 88
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h5 == vN {
		goto ht
	}
	h6 = h5
hu:
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vR = 97
	*(*uint8)(unsafe.Add(a, uint32(h6+vQ))) = uint8(vR)
	vS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h7 = vS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h7
	cU = h7
hv:
	vV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if vV == cU {
		goto hw
	}
	h8 = cU
hx:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(h8+vY))) = uint8(h9)
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vZ + h9
hy:
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v1 + ia
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV + ia
	m.StepsLeft = c - 1
	Fn4706(m, b, cV)
	a = m.M
	c = m.StepsLeft
	L = 8403290
	N = cV
	goto h
gl:
	hX = d + 88
	hY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hY == vy {
		goto hz
	}
	hZ = hY
hA:
	vB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vC = 96
	*(*uint8)(unsafe.Add(a, uint32(hZ+vB))) = uint8(vC)
	vD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h0 = vD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h0
	cS = h0
hB:
	vG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if vG == cS {
		goto hC
	}
	h1 = cS
hD:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(h1+vJ))) = uint8(h2)
	vK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vK + h2
hE:
	vM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vM + h3
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT + h3
	m.StepsLeft = c - 1
	Fn4706(m, b, cT)
	a = m.M
	c = m.StepsLeft
	L = 8478941
	N = cT
	goto h
gk:
	hQ = d + 88
	hR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hR == vj {
		goto hF
	}
	hS = hR
hG:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vn = 95
	*(*uint8)(unsafe.Add(a, uint32(hS+vm))) = uint8(vn)
	vo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hT = vo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hT
	cQ = hT
hH:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if vr == cQ {
		goto hI
	}
	hU = cQ
hJ:
	vu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(hU+vu))) = uint8(hV)
	vv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vv + hV
hK:
	vx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vx + hW
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, K)
	a = m.M
	c = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR + hW
	m.StepsLeft = c - 1
	Fn4706(m, b, cR)
	a = m.M
	c = m.StepsLeft
	L = 8535483
	N = cR
	goto h
hL:
	vp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vp)
	vq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = vq
	goto hH
hF:
	m.StepsLeft = c - 1
	vk = Fn11088(m, hQ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if vk == 0 {
		goto hL
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hS = vl
	goto hG
hM:
	vw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vw)
	goto hK
hI:
	m.StepsLeft = c - 1
	vs = Fn11088(m, hQ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if vs == 0 {
		goto hM
	}
	vt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hU = vt
	goto hJ
hN:
	vE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vE)
	vF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cS = vF
	goto hB
hz:
	m.StepsLeft = c - 1
	vz = Fn11088(m, hX, 1, 64)
	a = m.M
	c = m.StepsLeft
	if vz == 0 {
		goto hN
	}
	vA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hZ = vA
	goto hA
hO:
	vL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vL)
	goto hE
hC:
	m.StepsLeft = c - 1
	vH = Fn11088(m, hX, 1, 64)
	a = m.M
	c = m.StepsLeft
	if vH == 0 {
		goto hO
	}
	vI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h1 = vI
	goto hD
hP:
	vT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(vT)
	vU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cU = vU
	goto hv
ht:
	m.StepsLeft = c - 1
	vO = Fn11088(m, h4, 1, 64)
	a = m.M
	c = m.StepsLeft
	if vO == 0 {
		goto hP
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h6 = vP
	goto hu
hQ:
	v0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(v0)
	goto hy
hw:
	m.StepsLeft = c - 1
	vW = Fn11088(m, h4, 1, 64)
	a = m.M
	c = m.StepsLeft
	if vW == 0 {
		goto hQ
	}
	vX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h8 = vX
	goto hx
hR:
	v8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(v8)
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cW = v9
	goto hp
hn:
	m.StepsLeft = c - 1
	v3 = Fn11088(m, ib, 1, 64)
	a = m.M
	c = m.StepsLeft
	if v3 == 0 {
		goto hR
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	id = v4
	goto ho
hS:
	wf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(wf)
	goto hs
hq:
	m.StepsLeft = c - 1
	wb = Fn11088(m, ib, 1, 64)
	a = m.M
	c = m.StepsLeft
	if wb == 0 {
		goto hS
	}
	wc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ig = wc
	goto hr
hT:
	wn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(wn)
	wo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = wo
	goto hj
hh:
	m.StepsLeft = c - 1
	wi = Fn11088(m, ij, 1, 64)
	a = m.M
	c = m.StepsLeft
	if wi == 0 {
		goto hT
	}
	wj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	il = wj
	goto hi
hU:
	wu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(wu)
	goto hm
hk:
	m.StepsLeft = c - 1
	wq = Fn11088(m, ij, 1, 64)
	a = m.M
	c = m.StepsLeft
	if wq == 0 {
		goto hU
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	in = wr
	goto hl
hV:
	wC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(wC)
	wD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c0 = wD
	goto hd
hb:
	m.StepsLeft = c - 1
	wx = Fn11088(m, iq, 1, 64)
	a = m.M
	c = m.StepsLeft
	if wx == 0 {
		goto hV
	}
	wy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	is = wy
	goto hc
hW:
	wJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(wJ)
	goto hg
he:
	m.StepsLeft = c - 1
	wF = Fn11088(m, iq, 1, 64)
	a = m.M
	c = m.StepsLeft
	if wF == 0 {
		goto hW
	}
	wG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iu = wG
	goto hf
hX:
	wR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(wR)
	wS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c2 = wS
	goto g7
g5:
	m.StepsLeft = c - 1
	wM = Fn11088(m, ix, 1, 64)
	a = m.M
	c = m.StepsLeft
	if wM == 0 {
		goto hX
	}
	wN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iz = wN
	goto g6
hY:
	wY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(wY)
	goto ha
g8:
	m.StepsLeft = c - 1
	wU = Fn11088(m, ix, 1, 64)
	a = m.M
	c = m.StepsLeft
	if wU == 0 {
		goto hY
	}
	wV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iB = wV
	goto g9
hZ:
	w6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(w6)
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c4 = w7
	goto g1
gZ:
	m.StepsLeft = c - 1
	w1 = Fn11088(m, iE, 1, 64)
	a = m.M
	c = m.StepsLeft
	if w1 == 0 {
		goto hZ
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iG = w2
	goto g0
h0:
	xd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(xd)
	goto g4
g2:
	m.StepsLeft = c - 1
	w9 = Fn11088(m, iE, 1, 64)
	a = m.M
	c = m.StepsLeft
	if w9 == 0 {
		goto h0
	}
	xa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iI = xa
	goto g3
h1:
	xl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(xl)
	xm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = xm
	goto gV
gT:
	m.StepsLeft = c - 1
	xg = Fn11088(m, iL, 1, 64)
	a = m.M
	c = m.StepsLeft
	if xg == 0 {
		goto h1
	}
	xh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iN = xh
	goto gU
h2:
	xs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(xs)
	goto gY
gW:
	m.StepsLeft = c - 1
	xo = Fn11088(m, iL, 1, 64)
	a = m.M
	c = m.StepsLeft
	if xo == 0 {
		goto h2
	}
	xp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iP = xp
	goto gX
h3:
	xA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(xA)
	xB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c8 = xB
	goto gP
gN:
	m.StepsLeft = c - 1
	xv = Fn11088(m, iS, 1, 64)
	a = m.M
	c = m.StepsLeft
	if xv == 0 {
		goto h3
	}
	xw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iU = xw
	goto gO
h4:
	xH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(xH)
	goto gS
gQ:
	m.StepsLeft = c - 1
	xD = Fn11088(m, iS, 1, 64)
	a = m.M
	c = m.StepsLeft
	if xD == 0 {
		goto h4
	}
	xE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iW = xE
	goto gR
h5:
	xP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(xP)
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	da = xQ
	goto gJ
gH:
	m.StepsLeft = c - 1
	xK = Fn11088(m, iZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if xK == 0 {
		goto h5
	}
	xL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i1 = xL
	goto gI
h6:
	xW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(xW)
	goto gM
gK:
	m.StepsLeft = c - 1
	xS = Fn11088(m, iZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if xS == 0 {
		goto h6
	}
	xT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i3 = xT
	goto gL
h7:
	x4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(x4)
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dc = x5
	goto gD
gB:
	m.StepsLeft = c - 1
	xZ = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if xZ == 0 {
		goto h7
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i7 = x0
	goto gC
h8:
	yb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(yb)
	goto gG
gE:
	m.StepsLeft = c - 1
	x7 = Fn11088(m, ap, 1, 64)
	a = m.M
	c = m.StepsLeft
	if x7 == 0 {
		goto h8
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i9 = x8
	goto gF
A:
	if bf != 0 {
		O = G
		goto f
	}
	ac = 0
	Bk = m.G0
	bg = Bk - 16
	m.G0 = bg
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mN = *(*int64)(unsafe.Add(a, uint32(Bl)))
	el = mN & -4294967296
	if el != -489626271744 {
		goto h9
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mP = *(*int64)(unsafe.Add(a, uint32(Bn)))
	if mP&-4294967296 != -541165879296 {
		Z = ac
		goto k
	}
	mQ = mP
ia:
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Gl = int64(*(*uint32)(unsafe.Add(a, uint32(Bo)+4)))
	if Gl<<32 != -541165879296 {
		Z = ac
		goto k
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	kg = Bp - 41
	if base.B2i32(5 < uint32(kg))|base.B2i32(int32(1)<<(uint(kg)%32)&57 == 0) != 0 {
		Z = ac
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if el == -489626271744 {
		goto ib
	}
	mR = mQ
ic:
	ds = base.I32_wrap_i64(mR)
	kh = *(*int32)(unsafe.Add(a, uint32(ds)))
	if kh&16 == 0 {
		goto id
	}
	bh = ds
	aE = kh
ie:
	if aE&2048 != 0 {
		eo = base.F64_convert_i32_u(int32(uint32(aE) >> 16))
		goto ah
	}
	Br = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if aE&64 != 0 {
		goto ig
	}
	du = Br
ih:
	ki = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if aE&1024 != 0 {
		goto ii
	}
	m.StepsLeft = c - 1
	Gw = Fn1803(m, du, ki)
	a = m.M
	c = m.StepsLeft
	eo = Gw
ah:
	*(*float64)(unsafe.Add(a, uint32(bg+8))) = eo
	kl = 1
ij:
	if kl == 0 {
		Z = ac
		goto k
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(bg)+8))
	mS = base.I64_reinterpret_f64(aQ)
	mT = mS & 9223372036854775807
	mU = 9218868437227405312
	km = 0
	if base.B2i32(mS == int64(-9223372036854775807-1))|base.B2i32(mT == mU)|base.B2i32(uint64(mU) < uint64(mT))|base.B2i32(base.F64_ge(aQ, float64(-2.147483648e+09)) == km)|(base.B2i32(base.F64_le(aQ, float64(2.147483647e+09)) == km)|base.F64_ne(aQ, base.F64_trunc(aQ))) != 0 {
		Z = ac
		goto k
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kn = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Bv + kn
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bw + kn
	bi = 0
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Gm = *(*int64)(unsafe.Add(a, uint32(Bx)))
	bj = d + 88
	ko = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Gm&-4294967296 == -541165879296 {
		goto ik
	}
	if bk == ko {
		goto il
	}
	ks = bk
im:
	BP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BQ = 7
	*(*uint8)(unsafe.Add(a, uint32(ks+BP))) = uint8(BQ)
	BR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kt = BR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kt
	dA = kt
in:
	BU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if BU == dA {
		goto io
	}
	ku = dA
ip:
	BX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BY = 0
	*(*uint8)(unsafe.Add(a, uint32(ku+BX))) = uint8(BY)
	BZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = BZ + 1
iq:
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B1 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bi)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	B2 = Fn4852(m, b, bi)
	a = m.M
	c = m.StepsLeft
	aF = B2
ir:
	bl = 1
	B3 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gn = *(*int64)(unsafe.Add(a, uint32(B3)))
	bm = d + 88
	kv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Gn&-4294967296 == -541165879296 {
		goto is
	}
	if bn == kv {
		goto it
	}
	kz = bn
iu:
	Cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Cm = 7
	*(*uint8)(unsafe.Add(a, uint32(kz+Cl))) = uint8(Cm)
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kA = Cn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kA
	dC = kA
iv:
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Cq == dC {
		goto iw
	}
	kB = dC
ix:
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Cu = 0
	*(*uint8)(unsafe.Add(a, uint32(kB+Ct))) = uint8(Cu)
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Cv + 1
iy:
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cx + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bl)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Cy = Fn4852(m, b, bl)
	a = m.M
	c = m.StepsLeft
	aG = Cy
iz:
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch Cz - 41 {
	case 0:
		goto iA
	default:
	case 3:
		goto iB
	case 4:
		goto iC
	case 5:
		goto iD
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8595227
	base.Wasm_trap_unreachable()
	for {
	}
iE:
	yo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(yo)
	yp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = yp
	goto fH
fF:
	m.StepsLeft = c - 1
	yj = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if yj == 0 {
		goto iE
	}
	yk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jf = yk
	goto fG
iF:
	yw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(yw)
	goto fK
fI:
	m.StepsLeft = c - 1
	yr = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if yr == 0 {
		goto iF
	}
	ys = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jh = ys
	goto fJ
iG:
	yE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(yE)
	yF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	df = yF
	goto fN
fL:
	m.StepsLeft = c - 1
	yz = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if yz == 0 {
		goto iG
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jj = yA
	goto fM
iH:
	yM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(yM)
	goto fQ
fO:
	m.StepsLeft = c - 1
	yH = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if yH == 0 {
		goto iH
	}
	yI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jl = yI
	goto fP
b:
	dr = 1
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bj + dr
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, dr)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = n
	bf = dr
	goto A
ai:
	n = 8531882
	goto b
iI:
	Bi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Bi)
	goto ai
fV:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kb == A4 {
		goto iJ
	}
	kc = kb
iK:
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A8 = 111
	*(*uint8)(unsafe.Add(a, uint32(kc+A7))) = uint8(A8)
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kd = A9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kd
	dq = kd
iL:
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Bc == dq {
		goto iM
	}
	ke = dq
iN:
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kf = 1
	*(*uint8)(unsafe.Add(a, uint32(ke+Bf))) = uint8(kf)
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Bg + kf
	n = 8423184
	goto b
fU:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j6 == AQ {
		goto iO
	}
	j7 = j6
iP:
	AT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	AU = 110
	*(*uint8)(unsafe.Add(a, uint32(j7+AT))) = uint8(AU)
	AV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j8 = AV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j8
	dp = j8
iQ:
	AY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if AY == dp {
		goto iR
	}
	j9 = dp
iS:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ka = 1
	*(*uint8)(unsafe.Add(a, uint32(j9+A1))) = uint8(ka)
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A2 + ka
	n = 8423334
	goto b
fT:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	AC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j1 == AC {
		goto iT
	}
	j2 = j1
iU:
	AF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	AG = 109
	*(*uint8)(unsafe.Add(a, uint32(j2+AF))) = uint8(AG)
	AH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j3 = AH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j3
	do = j3
iV:
	AK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if AK == do {
		goto iW
	}
	j4 = do
iX:
	AN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(j4+AN))) = uint8(j5)
	AO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = AO + j5
	n = 8523730
	goto b
fS:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jW == Ao {
		goto iY
	}
	jX = jW
iZ:
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	As = 108
	*(*uint8)(unsafe.Add(a, uint32(jX+Ar))) = uint8(As)
	At = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jY = At + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jY
	dn = jY
i0:
	Aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Aw == dn {
		goto i1
	}
	jZ = dn
i2:
	Az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(jZ+Az))) = uint8(j0)
	AA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = AA + j0
	n = 8456350
	goto b
fR:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jR == Aa {
		goto i3
	}
	jS = jR
i4:
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ae = 107
	*(*uint8)(unsafe.Add(a, uint32(jS+Ad))) = uint8(Ae)
	Af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jT = Af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jT
	dm = jT
i5:
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Ai == dm {
		goto i6
	}
	jU = dm
i7:
	Al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(jU+Al))) = uint8(jV)
	Am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Am + jV
	n = 8465213
	goto b
f1:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	zW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jM == zW {
		goto i8
	}
	jN = jM
i9:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z0 = 91
	*(*uint8)(unsafe.Add(a, uint32(jN+zZ))) = uint8(z0)
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jO = z1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jO
	dl = jO
ja:
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z4 == dl {
		goto jb
	}
	jP = dl
jc:
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(jP+z7))) = uint8(jQ)
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z8 + jQ
	n = 8402190
	goto b
f0:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	zI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jH == zI {
		goto jd
	}
	jI = jH
je:
	zL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zM = 90
	*(*uint8)(unsafe.Add(a, uint32(jI+zL))) = uint8(zM)
	zN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jJ = zN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jJ
	dk = jJ
jf:
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if zQ == dk {
		goto jg
	}
	jK = dk
jh:
	zT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(jK+zT))) = uint8(jL)
	zU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = zU + jL
	n = 8522126
	goto b
fZ:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	zu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jC == zu {
		goto ji
	}
	jD = jC
jj:
	zx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zy = 89
	*(*uint8)(unsafe.Add(a, uint32(jD+zx))) = uint8(zy)
	zz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jE = zz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jE
	dj = jE
jk:
	zC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if zC == dj {
		goto jl
	}
	jF = dj
jm:
	zF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jG = 1
	*(*uint8)(unsafe.Add(a, uint32(jF+zF))) = uint8(jG)
	zG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = zG + jG
	n = 8403157
	goto b
fY:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	zg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jx == zg {
		goto jn
	}
	jy = jx
jo:
	zj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zk = 88
	*(*uint8)(unsafe.Add(a, uint32(jy+zj))) = uint8(zk)
	zl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jz = zl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jz
	di = jz
jp:
	zo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if zo == di {
		goto jq
	}
	jA = di
jr:
	zr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jB = 1
	*(*uint8)(unsafe.Add(a, uint32(jA+zr))) = uint8(jB)
	zs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = zs + jB
	n = 8478808
	goto b
fX:
	js = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if js == y2 {
		goto js
	}
	jt = js
jt:
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y6 = 87
	*(*uint8)(unsafe.Add(a, uint32(jt+y5))) = uint8(y6)
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ju = y7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ju
	dh = ju
ju:
	za = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if za == dh {
		goto jv
	}
	jv = dh
jw:
	zd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(jv+zd))) = uint8(jw)
	ze = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ze + jw
	n = 8535319
	goto b
fW:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	yP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jn == yP {
		goto jx
	}
	jo = jn
jy:
	yS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yT = 86
	*(*uint8)(unsafe.Add(a, uint32(jo+yS))) = uint8(yT)
	yU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jp = yU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jp
	dg = jp
jz:
	yX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if yX == dg {
		goto jA
	}
	jq = dg
jB:
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jr = 1
	*(*uint8)(unsafe.Add(a, uint32(jq+y0))) = uint8(jr)
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y1 + jr
	goto ai
jC:
	yV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(yV)
	yW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = yW
	goto jz
jx:
	m.StepsLeft = c - 1
	yQ = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if yQ == 0 {
		goto jC
	}
	yR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jo = yR
	goto jy
jA:
	m.StepsLeft = c - 1
	yY = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if yY == 0 {
		goto iI
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jq = yZ
	goto jB
jD:
	y8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(y8)
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dh = y9
	goto ju
js:
	m.StepsLeft = c - 1
	y3 = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if y3 == 0 {
		goto jD
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jt = y4
	goto jt
jE:
	zf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(zf)
	n = 8535319
	goto b
jv:
	m.StepsLeft = c - 1
	zb = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zb == 0 {
		goto jE
	}
	zc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jv = zc
	goto jw
jF:
	zm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(zm)
	zn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	di = zn
	goto jp
jn:
	m.StepsLeft = c - 1
	zh = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zh == 0 {
		goto jF
	}
	zi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jy = zi
	goto jo
jG:
	zt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(zt)
	n = 8478808
	goto b
jq:
	m.StepsLeft = c - 1
	zp = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zp == 0 {
		goto jG
	}
	zq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jA = zq
	goto jr
jH:
	zA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(zA)
	zB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dj = zB
	goto jk
ji:
	m.StepsLeft = c - 1
	zv = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zv == 0 {
		goto jH
	}
	zw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jD = zw
	goto jj
jI:
	zH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(zH)
	n = 8403157
	goto b
jl:
	m.StepsLeft = c - 1
	zD = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zD == 0 {
		goto jI
	}
	zE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jF = zE
	goto jm
jJ:
	zO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(zO)
	zP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dk = zP
	goto jf
jd:
	m.StepsLeft = c - 1
	zJ = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zJ == 0 {
		goto jJ
	}
	zK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jI = zK
	goto je
jK:
	zV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(zV)
	n = 8522126
	goto b
jg:
	m.StepsLeft = c - 1
	zR = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zR == 0 {
		goto jK
	}
	zS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jK = zS
	goto jh
jL:
	z2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(z2)
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dl = z3
	goto ja
i8:
	m.StepsLeft = c - 1
	zX = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if zX == 0 {
		goto jL
	}
	zY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jN = zY
	goto i9
jM:
	z9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(z9)
	n = 8402190
	goto b
jb:
	m.StepsLeft = c - 1
	z5 = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if z5 == 0 {
		goto jM
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jP = z6
	goto jc
jN:
	Ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Ag)
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dm = Ah
	goto i5
i3:
	m.StepsLeft = c - 1
	Ab = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Ab == 0 {
		goto jN
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jS = Ac
	goto i4
jO:
	An = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(An)
	n = 8465213
	goto b
i6:
	m.StepsLeft = c - 1
	Aj = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Aj == 0 {
		goto jO
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jU = Ak
	goto i7
jP:
	Au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Au)
	Av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dn = Av
	goto i0
iY:
	m.StepsLeft = c - 1
	Ap = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Ap == 0 {
		goto jP
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jX = Aq
	goto iZ
jQ:
	AB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(AB)
	n = 8456350
	goto b
i1:
	m.StepsLeft = c - 1
	Ax = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Ax == 0 {
		goto jQ
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jZ = Ay
	goto i2
jR:
	AI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(AI)
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	do = AJ
	goto iV
iT:
	m.StepsLeft = c - 1
	AD = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if AD == 0 {
		goto jR
	}
	AE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j2 = AE
	goto iU
jS:
	AP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(AP)
	n = 8523730
	goto b
iW:
	m.StepsLeft = c - 1
	AL = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if AL == 0 {
		goto jS
	}
	AM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j4 = AM
	goto iX
jT:
	AW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(AW)
	AX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dp = AX
	goto iQ
iO:
	m.StepsLeft = c - 1
	AR = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if AR == 0 {
		goto jT
	}
	AS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j7 = AS
	goto iP
jU:
	A3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(A3)
	n = 8423334
	goto b
iR:
	m.StepsLeft = c - 1
	AZ = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if AZ == 0 {
		goto jU
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j9 = A0
	goto iS
jV:
	Ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Ba)
	Bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = Bb
	goto iL
iJ:
	m.StepsLeft = c - 1
	A5 = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if A5 == 0 {
		goto jV
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kc = A6
	goto iK
jW:
	Bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Bh)
	n = 8423184
	goto b
iM:
	m.StepsLeft = c - 1
	Bd = Fn11088(m, j, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Bd == 0 {
		goto jW
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ke = Be
	goto iN
k:
	m.G0 = bg + 16
	if Z != 0 {
		O = G
		goto f
	}
	dD = 0
	kC = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mV = *(*int64)(unsafe.Add(a, uint32(kC)))
	if uint64(mV) <= 18446743536838639615 {
		goto jX
	}
jY:
	if mV&-4294967296 != -489626271744 {
		bv = dD
		goto B
	}
	CB = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gp = *(*int64)(unsafe.Add(a, uint32(CB)))
	if 18446743536838639615 < uint64(Gp) {
		bv = dD
		goto B
	}
jZ:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if base.B2i32(4 <= uint32(kD-44))&base.B2i32(kD != 41) != 0 {
		bv = dD
		goto B
	}
	CC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kE = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = CC + kE
	CD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CD + kE
	bp = 0
	Gq = *(*int64)(unsafe.Add(a, uint32(kC)))
	bq = d + 88
	kF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint64(Gq) <= 18446743536838639615 {
		goto j0
	}
	if br == kF {
		goto j1
	}
	kJ = br
j2:
	CV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	CW = 7
	*(*uint8)(unsafe.Add(a, uint32(kJ+CV))) = uint8(CW)
	CX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kK = CX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kK
	dF = kK
j3:
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C0 == dF {
		goto j4
	}
	kL = dF
j5:
	C3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C4 = 0
	*(*uint8)(unsafe.Add(a, uint32(kL+C3))) = uint8(C4)
	C5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C5 + 1
j6:
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C7 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bp)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	C8 = Fn4813(m, b, bp)
	a = m.M
	c = m.StepsLeft
	aq = C8
j7:
	bs = 1
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gr = *(*int64)(unsafe.Add(a, uint32(C9)))
	bt = d + 88
	kM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint64(Gr) <= 18446743536838639615 {
		goto j8
	}
	if bu == kM {
		goto j9
	}
	kQ = bu
ka:
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ds = 7
	*(*uint8)(unsafe.Add(a, uint32(kQ+Dr))) = uint8(Ds)
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kR = Dt + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kR
	dH = kR
kb:
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Dw == dH {
		goto kc
	}
	kS = dH
kd:
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	DA = 0
	*(*uint8)(unsafe.Add(a, uint32(kS+Dz))) = uint8(DA)
	DB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = DB + 1
ke:
	DD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = DD + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bs)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	DE = Fn4813(m, b, bs)
	a = m.M
	c = m.StepsLeft
	ar = DE
kf:
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	switch DF - 41 {
	case 0:
		goto kg
	default:
	case 3:
		goto kh
	case 4:
		goto ki
	case 5:
		goto kj
	case 6:
		goto kk
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8595173
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	if el != -541165879296 {
		Z = ac
		goto k
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mO = *(*int64)(unsafe.Add(a, uint32(Bm)))
	if mO&-4294967296 == -489626271744 {
		mQ = mO
		goto ia
	}
	Z = ac
	goto k
ib:
	mR = mN
	goto ic
kl:
	Bs = *(*int32)(unsafe.Add(a, uint32(u)+1100))
	if 2 <= Bs {
		goto km
	}
kn:
	kl = 0
	goto ij
id:
	m.StepsLeft = c - 1
	dt = Fn5955(m, ds, u)
	a = m.M
	c = m.StepsLeft
	if dt == 0 {
		goto kl
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(dt)))
	bh = dt
	aE = Bq
	goto ie
ig:
	du = bh + 8
	goto ih
ii:
	m.StepsLeft = c - 1
	Gv = Fn1801(m, du, ki)
	a = m.M
	c = m.StepsLeft
	eo = Gv
	goto ah
km:
	*(*int32)(unsafe.Add(a, uint32(u)+1100)) = 0
	dv = u + 1104
	Bt = *(*int32)(unsafe.Add(a, uint32(u)+1104))
	if dv == Bt {
		goto ko
	}
kp:
	*(*int64)(unsafe.Add(a, uint32(u)+1120)) = -523986010112
	dx = u + 1128
	Bu = *(*int32)(unsafe.Add(a, uint32(u)+1128))
	if dx == Bu {
		goto kq
	}
kr:
	*(*int32)(unsafe.Add(a, uint32(u)+1140)) = 0
	goto kn
ko:
	*(*int64)(unsafe.Add(a, uint32(u)+1120)) = -523986010112
	dw = *(*int32)(unsafe.Add(a, uint32(u)+112))
	*(*int32)(unsafe.Add(a, uint32(u)+1104)) = dw + 3936
	kj = *(*int32)(unsafe.Add(a, uint32(dw)+3940))
	*(*int32)(unsafe.Add(a, uint32(u)+1108)) = kj
	*(*int32)(unsafe.Add(a, uint32(kj))) = dv
	*(*int32)(unsafe.Add(a, uint32(dw)+3940)) = dv
	goto kp
kq:
	*(*int32)(unsafe.Add(a, uint32(u)+1140)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(u)+112))
	*(*int32)(unsafe.Add(a, uint32(u)+1128)) = dy + 3816
	kk = *(*int32)(unsafe.Add(a, uint32(dy)+3820))
	*(*int32)(unsafe.Add(a, uint32(u)+1132)) = kk
	*(*int32)(unsafe.Add(a, uint32(kk))) = dx
	*(*int32)(unsafe.Add(a, uint32(dy)+3820)) = dx
	goto kr
ik:
	if bk == ko {
		goto ks
	}
	kp = bk
kt:
	BA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BB = 11
	*(*uint8)(unsafe.Add(a, uint32(kp+BA))) = uint8(BB)
	BC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kq = BC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kq
	dz = kq
ku:
	BF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if BF == dz {
		goto kv
	}
	kr = dz
kw:
	BI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BJ = 0
	*(*uint8)(unsafe.Add(a, uint32(kr+BI))) = uint8(BJ)
	BK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = BK + 1
kx:
	BM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BM + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bi)
	a = m.M
	c = m.StepsLeft
	aF = bi
	goto ir
ky:
	BD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(BD)
	BE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dz = BE
	goto ku
ks:
	m.StepsLeft = c - 1
	By = Fn1773(m, bj, 1)
	a = m.M
	c = m.StepsLeft
	if By == 0 {
		goto ky
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kp = Bz
	goto kt
kz:
	BL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(BL)
	goto kx
kv:
	m.StepsLeft = c - 1
	BG = Fn1773(m, bj, 1)
	a = m.M
	c = m.StepsLeft
	if BG == 0 {
		goto kz
	}
	BH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kr = BH
	goto kw
kA:
	BS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(BS)
	BT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dA = BT
	goto in
il:
	m.StepsLeft = c - 1
	BN = Fn1773(m, bj, 1)
	a = m.M
	c = m.StepsLeft
	if BN == 0 {
		goto kA
	}
	BO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ks = BO
	goto im
kB:
	B0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(B0)
	goto iq
io:
	m.StepsLeft = c - 1
	BV = Fn1773(m, bj, 1)
	a = m.M
	c = m.StepsLeft
	if BV == 0 {
		goto kB
	}
	BW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ku = BW
	goto ip
is:
	if bn == kv {
		goto kC
	}
	kw = bn
kD:
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B7 = 11
	*(*uint8)(unsafe.Add(a, uint32(kw+B6))) = uint8(B7)
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kx = B8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kx
	dB = kx
kE:
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Cb == dB {
		goto kF
	}
	ky = dB
kG:
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Cf = 0
	*(*uint8)(unsafe.Add(a, uint32(ky+Ce))) = uint8(Cf)
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Cg + 1
kH:
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ci + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bl)
	a = m.M
	c = m.StepsLeft
	aG = bl
	goto iz
kI:
	B9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(B9)
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dB = Ca
	goto kE
kC:
	m.StepsLeft = c - 1
	B4 = Fn1773(m, bm, 1)
	a = m.M
	c = m.StepsLeft
	if B4 == 0 {
		goto kI
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kw = B5
	goto kD
kJ:
	Ch = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Ch)
	goto kH
kF:
	m.StepsLeft = c - 1
	Cc = Fn1773(m, bm, 1)
	a = m.M
	c = m.StepsLeft
	if Cc == 0 {
		goto kJ
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ky = Cd
	goto kG
kK:
	Co = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Co)
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dC = Cp
	goto iv
it:
	m.StepsLeft = c - 1
	Cj = Fn1773(m, bm, 1)
	a = m.M
	c = m.StepsLeft
	if Cj == 0 {
		goto kK
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kz = Ck
	goto iu
kL:
	Cw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Cw)
	goto iy
iw:
	m.StepsLeft = c - 1
	Cr = Fn1773(m, bm, 1)
	a = m.M
	c = m.StepsLeft
	if Cr == 0 {
		goto kL
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kB = Cs
	goto ix
C:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bo
	Z = 1
	goto k
iA:
	m.StepsLeft = c - 1
	Fn11180(m, b, aF, aG, 1, 81)
	a = m.M
	c = m.StepsLeft
	bo = 8535435
	goto C
iD:
	m.StepsLeft = c - 1
	Fn11180(m, b, aF, aG, 1, 84)
	a = m.M
	c = m.StepsLeft
	bo = 8522211
	goto C
iC:
	m.StepsLeft = c - 1
	Fn11180(m, b, aF, aG, 1, 83)
	a = m.M
	c = m.StepsLeft
	bo = 8403242
	goto C
iB:
	m.StepsLeft = c - 1
	Fn11180(m, b, aF, aG, 1, 82)
	a = m.M
	c = m.StepsLeft
	bo = 8478893
	goto C
B:
	if bv != 0 {
		O = G
		goto f
	}
	D = 0
	B = m.G0
	h = B + -64
	m.G0 = h
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if DG != 41 {
		C = D
		goto e
	}
	DH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	bK = *(*int64)(unsafe.Add(a, uint32(DH)))
	mW = -4294967296
	em = bK & mW
	DI = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bL = *(*int64)(unsafe.Add(a, uint32(DI)))
	mX = bL & mW
	if mX != -498216206336 {
		goto kM
	}
	if base.B2i32(em != -498216206336)&base.B2i32(18446743536838639616 <= uint64(bK)) != 0 {
		C = D
		goto e
	}
	kT = base.I32_wrap_i64(bL)
	DJ = *(*int32)(unsafe.Add(a, uint32(kT)))
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	if DL != 25361976 {
		C = D
		goto e
	}
	if em == -498216206336 {
		goto aj
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = bw
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bw
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(bw)
	dI = kT
	by = B + -16
kN:
	DP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+112))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[14])))
	kU = *(*int32)(unsafe.Add(a, uint32(DR)+1980))
	dJ = B + -32
	dK = B + -24
	bz = 0
	DS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	DT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.StepsLeft = c - 1
	DU = Fn4736(m, DS, dI, kU, dJ, dK, DT)
	a = m.M
	c = m.StepsLeft
	if DU != 2 {
		aI = bz
		goto D
	}
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+4)))
	if DV == 0 {
		goto kO
	}
	kV = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = int32(uint32(kV) >> 8)
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	DW = *(*int32)(unsafe.Add(a, uint32(bA)))
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+4))
	kW = int32(uint32(DX)>>6) & 31
	if uint32(dL) < uint32(kW) {
		goto kP
	}
	DY = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kX = DY + (dL-kW)<<3
kQ:
	mY = *(*int64)(unsafe.Add(a, uint32(kX)))
	if mY&-4294967296 != -498216206336 {
		aI = bz
		goto D
	}
	dM = base.I32_wrap_i64(mY)
	DZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)))
	kY = *(*int32)(unsafe.Add(a, uint32(D0)))
	if base.B2i32(kY != 25515568)&base.B2i32(kY != 25515592) != 0 {
		aI = bz
		goto D
	}
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(dM+16))))
	if D1&96 != 0 {
		goto kR
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(dM+24)))
	kZ = D2
kS:
	if kZ != 741 {
		aI = bz
		goto D
	}
	m.StepsLeft = c - 1
	D3 = Fn4767(m, b, bA, kU, kV, dJ|4)
	a = m.M
	c = m.StepsLeft
	aI = D3
D:
	if aI == 0 {
		C = D
		goto e
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = as
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+112))
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[15])))
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+32))
	k0 = D7 | 4
	k1 = B + -56
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.StepsLeft = c - 1
	Ea = Fn4736(m, D8, dI, k0, k1, by, D9)
	a = m.M
	c = m.StepsLeft
	if Ea != 2 {
		aJ = as
		goto E
	}
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(by)+4)))
	if Eb == 0 {
		goto kT
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(by)))
	dN = int32(uint32(k2) >> 8)
	bB = *(*int32)(unsafe.Add(a, uint32(k1)))
	Ec = *(*int32)(unsafe.Add(a, uint32(bB)))
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+4))
	k3 = int32(uint32(Ed)>>6) & 31
	if uint32(dN) < uint32(k3) {
		goto kU
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	k4 = Ee + (dN-k3)<<3
kV:
	mZ = *(*int64)(unsafe.Add(a, uint32(k4)))
	if mZ&-4294967296 != -498216206336 {
		aJ = as
		goto E
	}
	dO = base.I32_wrap_i64(mZ)
	Ef = *(*int32)(unsafe.Add(a, uint32(dO)))
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	k5 = *(*int32)(unsafe.Add(a, uint32(Eg)))
	if base.B2i32(k5 != 25515568)&base.B2i32(k5 != 25515592) != 0 {
		aJ = as
		goto E
	}
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(dO+16))))
	if Eh&96 != 0 {
		goto kW
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(dO+24)))
	k6 = Ei
kX:
	if k6 != 742 {
		aJ = as
		goto E
	}
	m.StepsLeft = c - 1
	Ej = Fn4767(m, b, bB, k0, k2, B+-4)
	a = m.M
	c = m.StepsLeft
	aJ = Ej
E:
	if aJ == 0 {
		C = D
		goto e
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(h)+32))
	El = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Ek != El {
		C = D
		goto e
	}
	Em = *(*int32)(unsafe.Add(a, uint32(h)+36))
	En = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if Em != En {
		C = D
		goto e
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Gs = *(*int64)(unsafe.Add(a, uint32(Eo)))
	en = Gs
kY:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bC
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bC
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bC)
	if en&-4294967296 == -498216206336 {
		goto kZ
	}
k0:
	EY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ll = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = EY + ll
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = EZ + ll
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	m2 = *(*int64)(unsafe.Add(a, uint32(E0)))
	if m2&-4294967296 == -498216206336 {
		goto k1
	}
	lm = d + 88
	ln = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ln == E2 {
		goto k2
	}
	lo = ln
k3:
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E6 = 10
	*(*uint8)(unsafe.Add(a, uint32(lo+E5))) = uint8(E6)
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lp = E7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lp
	dW = lp
k4:
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Fa == dW {
		goto k5
	}
	lq = dW
k6:
	Fd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fe = 0
	*(*uint8)(unsafe.Add(a, uint32(lq+Fd))) = uint8(Fe)
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Ff + 1
k7:
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Fh + 1
	lr = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, lr)
	a = m.M
	c = m.StepsLeft
	ls = lr
k8:
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+320))
	m3 = *(*int64)(unsafe.Add(a, uint32(Fi)))
	if m3&-4294967296 == -498216206336 {
		goto k9
	}
	lt = d + 88
	lu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lu == Fk {
		goto la
	}
	lv = lu
lb:
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fo = 10
	*(*uint8)(unsafe.Add(a, uint32(lv+Fn))) = uint8(Fo)
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lw = Fp + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lw
	dX = lw
lc:
	Fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Fs == dX {
		goto ld
	}
	lx = dX
le:
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fw = 0
	*(*uint8)(unsafe.Add(a, uint32(lx+Fv))) = uint8(Fw)
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Fx + 1
lf:
	dY = 1
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Fz + dY
	m.StepsLeft = c - 1
	Fn4706(m, b, dY)
	a = m.M
	c = m.StepsLeft
	ly = dY
lg:
	m.StepsLeft = c - 1
	Fn11180(m, b, ls, ly, 1, 75)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8535393
	C = 1
e:
	m.G0 = h - -64
	if C != 0 {
		O = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8531279
	O = 0
	goto f
jX:
	CA = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Go = int64(*(*uint32)(unsafe.Add(a, uint32(CA)+4)))
	if Go<<32 == -489626271744 {
		goto jZ
	}
	goto jY
j0:
	if br == kF {
		goto lh
	}
	kG = br
li:
	CG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	CH = 10
	*(*uint8)(unsafe.Add(a, uint32(kG+CG))) = uint8(CH)
	CI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kH = CI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kH
	dE = kH
lj:
	CL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if CL == dE {
		goto lk
	}
	kI = dE
ll:
	CO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	CP = 0
	*(*uint8)(unsafe.Add(a, uint32(kI+CO))) = uint8(CP)
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = CQ + 1
lm:
	CS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CS + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bp)
	a = m.M
	c = m.StepsLeft
	aq = bp
	goto j7
ln:
	CJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(CJ)
	CK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dE = CK
	goto lj
lh:
	m.StepsLeft = c - 1
	CE = Fn1773(m, bq, 1)
	a = m.M
	c = m.StepsLeft
	if CE == 0 {
		goto ln
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kG = CF
	goto li
lo:
	CR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(CR)
	goto lm
lk:
	m.StepsLeft = c - 1
	CM = Fn1773(m, bq, 1)
	a = m.M
	c = m.StepsLeft
	if CM == 0 {
		goto lo
	}
	CN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kI = CN
	goto ll
lp:
	CY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(CY)
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dF = CZ
	goto j3
j1:
	m.StepsLeft = c - 1
	CT = Fn1773(m, bq, 1)
	a = m.M
	c = m.StepsLeft
	if CT == 0 {
		goto lp
	}
	CU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kJ = CU
	goto j2
lq:
	C6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(C6)
	goto j6
j4:
	m.StepsLeft = c - 1
	C1 = Fn1773(m, bq, 1)
	a = m.M
	c = m.StepsLeft
	if C1 == 0 {
		goto lq
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kL = C2
	goto j5
j8:
	if bu == kM {
		goto lr
	}
	kN = bu
ls:
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Dd = 10
	*(*uint8)(unsafe.Add(a, uint32(kN+Dc))) = uint8(Dd)
	De = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kO = De + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kO
	dG = kO
lt:
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Dh == dG {
		goto lu
	}
	kP = dG
lv:
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Dl = 0
	*(*uint8)(unsafe.Add(a, uint32(kP+Dk))) = uint8(Dl)
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Dm + 1
lw:
	Do = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Do + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bs)
	a = m.M
	c = m.StepsLeft
	ar = bs
	goto kf
lx:
	Df = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Df)
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dG = Dg
	goto lt
lr:
	m.StepsLeft = c - 1
	Da = Fn1773(m, bt, 1)
	a = m.M
	c = m.StepsLeft
	if Da == 0 {
		goto lx
	}
	Db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kN = Db
	goto ls
ly:
	Dn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Dn)
	goto lw
lu:
	m.StepsLeft = c - 1
	Di = Fn1773(m, bt, 1)
	a = m.M
	c = m.StepsLeft
	if Di == 0 {
		goto ly
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kP = Dj
	goto lv
lz:
	Du = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Du)
	Dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = Dv
	goto kb
j9:
	m.StepsLeft = c - 1
	Dp = Fn1773(m, bt, 1)
	a = m.M
	c = m.StepsLeft
	if Dp == 0 {
		goto lz
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kQ = Dq
	goto ka
lA:
	DC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(DC)
	goto ke
kc:
	m.StepsLeft = c - 1
	Dx = Fn1773(m, bt, 1)
	a = m.M
	c = m.StepsLeft
	if Dx == 0 {
		goto lA
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kS = Dy
	goto kd
q:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aH
	bv = 1
	goto B
kg:
	m.StepsLeft = c - 1
	Fn11180(m, b, aq, ar, 1, 75)
	a = m.M
	c = m.StepsLeft
	aH = 8535365
	goto q
kk:
	m.StepsLeft = c - 1
	Fn11180(m, b, aq, ar, 1, 79)
	a = m.M
	c = m.StepsLeft
	aH = 8402225
	goto q
kj:
	m.StepsLeft = c - 1
	Fn11180(m, b, aq, ar, 1, 78)
	a = m.M
	c = m.StepsLeft
	aH = 8522161
	goto q
ki:
	m.StepsLeft = c - 1
	Fn11180(m, b, aq, ar, 1, 77)
	a = m.M
	c = m.StepsLeft
	aH = 8403192
	goto q
kh:
	m.StepsLeft = c - 1
	Fn11180(m, b, aq, ar, 1, 76)
	a = m.M
	c = m.StepsLeft
	aH = 8478843
	goto q
aj:
	DM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK))))
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	if DO != 25361976 {
		C = D
		goto e
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = bx
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bx
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(bx)
	if mX != -498216206336 {
		en = bK
		goto kY
	}
	dI = base.I32_wrap_i64(bL)
	by = B + -16
	goto kN
kM:
	if base.B2i32(em != -498216206336)|base.B2i32(18446743536838639615 < uint64(bL)) != 0 {
		C = D
		goto e
	}
	goto aj
kO:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
kP:
	kX = bA + dL<<3 + 16
	goto kQ
kR:
	kZ = 0
	goto kS
kT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
kU:
	k4 = bB + dN<<3 + 16
	goto kV
kW:
	k6 = 0
	goto kX
kZ:
	k7 = base.I32_wrap_i64(en)
	Ep = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)+112))
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[14])))
	k8 = *(*int32)(unsafe.Add(a, uint32(Er)+1980))
	dP = B + -56
	dQ = B + -48
	bD = 0
	Es = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Et = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.StepsLeft = c - 1
	Eu = Fn4736(m, Es, k7, k8, dP, dQ, Et)
	a = m.M
	c = m.StepsLeft
	if Eu != 2 {
		aK = bD
		goto F
	}
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+4)))
	if Ev == 0 {
		goto lB
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = int32(uint32(k9) >> 8)
	bE = *(*int32)(unsafe.Add(a, uint32(dP)))
	Ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+4))
	la = int32(uint32(Ex)>>6) & 31
	if uint32(dR) < uint32(la) {
		goto lC
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	lb = Ey + (dR-la)<<3
lD:
	m0 = *(*int64)(unsafe.Add(a, uint32(lb)))
	if m0&-4294967296 != -498216206336 {
		aK = bD
		goto F
	}
	dS = base.I32_wrap_i64(m0)
	Ez = *(*int32)(unsafe.Add(a, uint32(dS)))
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)))
	lc = *(*int32)(unsafe.Add(a, uint32(EA)))
	if base.B2i32(lc != 25515568)&base.B2i32(lc != 25515592) != 0 {
		aK = bD
		goto F
	}
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(dS+16))))
	if EB&96 != 0 {
		goto lE
	}
	EC = *(*int32)(unsafe.Add(a, uint32(dS+24)))
	ld = EC
lF:
	if ld != 741 {
		aK = bD
		goto F
	}
	m.StepsLeft = c - 1
	ED = Fn4767(m, b, bE, k8, k9, dP|4)
	a = m.M
	c = m.StepsLeft
	aK = ED
F:
	if aK == 0 {
		C = D
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = at
	EE = *(*int32)(unsafe.Add(a, uint32(b)+288))
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+112))
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[15])))
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+32))
	le = EH | 4
	lf = B + -4
	dT = B + -40
	EI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	EJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.StepsLeft = c - 1
	EK = Fn4736(m, EI, k7, le, lf, dT, EJ)
	a = m.M
	c = m.StepsLeft
	if EK != 2 {
		aL = at
		goto G
	}
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+4)))
	if EL == 0 {
		goto lG
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = int32(uint32(lg) >> 8)
	bF = *(*int32)(unsafe.Add(a, uint32(lf)))
	EM = *(*int32)(unsafe.Add(a, uint32(bF)))
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+4))
	lh = int32(uint32(EN)>>6) & 31
	if uint32(dU) < uint32(lh) {
		goto lH
	}
	EO = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	li = EO + (dU-lh)<<3
lI:
	m1 = *(*int64)(unsafe.Add(a, uint32(li)))
	if m1&-4294967296 != -498216206336 {
		aL = at
		goto G
	}
	dV = base.I32_wrap_i64(m1)
	EP = *(*int32)(unsafe.Add(a, uint32(dV)))
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	lj = *(*int32)(unsafe.Add(a, uint32(EQ)))
	if base.B2i32(lj != 25515568)&base.B2i32(lj != 25515592) != 0 {
		aL = at
		goto G
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(dV+16))))
	if ER&96 != 0 {
		goto lJ
	}
	ES = *(*int32)(unsafe.Add(a, uint32(dV+24)))
	lk = ES
lK:
	if lk != 742 {
		aL = at
		goto G
	}
	m.StepsLeft = c - 1
	ET = Fn4767(m, b, bF, le, lg, B+-8)
	a = m.M
	c = m.StepsLeft
	aL = ET
G:
	if aL == 0 {
		C = D
		goto e
	}
	EU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EV = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if EU != EV {
		C = D
		goto e
	}
	EW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	EX = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if EW != EX {
		C = D
		goto e
	}
	goto k0
lB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
lC:
	lb = bE + dR<<3 + 16
	goto lD
lE:
	ld = 0
	goto lF
lG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
lH:
	li = bF + dU<<3 + 16
	goto lI
lJ:
	lk = 0
	goto lK
k1:
	m.StepsLeft = c - 1
	E1 = Fn4892(m, b, base.I32_wrap_i64(m2), 0, B+-32)
	a = m.M
	c = m.StepsLeft
	ls = E1
	goto k8
lL:
	E8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(E8)
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dW = E9
	goto k4
k2:
	m.StepsLeft = c - 1
	E3 = Fn11088(m, lm, 1, 64)
	a = m.M
	c = m.StepsLeft
	if E3 == 0 {
		goto lL
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lo = E4
	goto k3
lM:
	Fg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Fg)
	goto k7
k5:
	m.StepsLeft = c - 1
	Fb = Fn11088(m, lm, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Fb == 0 {
		goto lM
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lq = Fc
	goto k6
k9:
	m.StepsLeft = c - 1
	Fj = Fn4892(m, b, base.I32_wrap_i64(m3), 1, B+-56)
	a = m.M
	c = m.StepsLeft
	ly = Fj
	goto lg
lN:
	Fq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Fq)
	Fr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dX = Fr
	goto lc
la:
	m.StepsLeft = c - 1
	Fl = Fn11088(m, lt, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Fl == 0 {
		goto lN
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lv = Fm
	goto lb
lO:
	Fy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Fy)
	goto lf
ld:
	m.StepsLeft = c - 1
	Ft = Fn11088(m, lt, 1, 64)
	a = m.M
	c = m.StepsLeft
	if Ft == 0 {
		goto lO
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lx = Fu
	goto le
ab:
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	FF = FE + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(FF)
	goto c6
c7:
	m.StepsLeft = c - 1
	Fn1062(m, lz)
	a = m.M
	c = m.StepsLeft
	goto c8
c9:
	m.StepsLeft = c - 1
	Fn1062(m, lA)
	a = m.M
	c = m.StepsLeft
	goto da
db:
	m.StepsLeft = c - 1
	Fn1062(m, lB)
	a = m.M
	c = m.StepsLeft
	goto dc
aH:
	lC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Gt = *(*int64)(unsafe.Add(a, uint32(lC)+72))
	*(*int64)(unsafe.Add(a, uint32(lC)+72)) = -523986010112
	m.StepsLeft = c
	return Gt
}
