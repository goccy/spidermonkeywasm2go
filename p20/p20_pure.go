//go:build !arm64 && !amd64

package p20

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p19"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fa, Uw, d, i, ol, Ux, fb, Uy, om, iV, Uz, fc, UA, on, fd, oo int32
	var uN, uO, dh, UB, fe, UC, UD, uP, UE, cH, uQ, op, UF, UG, uR, UH int32
	var iW, UI, UJ, iX, uS, uT, UK, oq, uU, uV, uW, UL, UM, or, uX, uY int32
	var uZ, UN, UO, iY, os, D, u0, aq, B, u1, u2, UP, UQ, UR, US, u3 int32
	var u4, u5, UT, u6, u7, UU, UV, u8, ot, UW, UX, UY, UZ, cI, ff, U0 int32
	var u9, U1, va, vb, fg, vc, vd, fh, U2, ve, ou, vf, vg, vh, vi, U3 int32
	var vj, ov, vk, vl, ow, U4, U5, vm, bF, vn, vo, vp, vq, iZ, i0, ox int32
	var i1, oy, vr, vs, vt, U6, U7, oz, U8, U9, vu, di, dj, ad, oA, vv int32
	var vw, i2, oB, Va, Vb, aa, bw, Vc, Vd, Ve, Vf, fi, Vg, vx, Vh, vy int32
	var vz, fj, vA, vB, fk, Vi, vC, oC, vD, vE, vF, vG, Vj, vH, oD, vI int32
	var vJ, oE, Vk, Vl, vK, bG, vL, Vm, i3, vM, vN, Vn, fl, Vo, oF, dk int32
	var Vp, oG, vO, Vq, Vr, vP, vQ, Vs, oH, vR, oI, vS, Vt, i4, Vu, Vv int32
	var fm, vT, vU, vV, vW, vX, Vw, fn, Vx, oJ, vY, vZ, Vy, v0, Vz, VA int32
	var oK, v1, v2, v3, VB, v4, i5, VC, VD, ar, bx, VE, VF, VG, VH, fo int32
	var VI, v5, VJ, v6, v7, fp, v8, v9, fq, VK, wa, oL, wb, wc, wd, we int32
	var VL, wf, oM, wg, wh, oN, VM, VN, wi, bH, wj, VO, i6, wk, wl, wm int32
	var wn, dl, VP, wo, wp, wq, VQ, wr, ws, bI, VR, fr, VS, as, i7, fs int32
	var i8, wt, wu, ft, wv, i9, ww, oO, dm, wx, wy, wz, wA, wB, wC, wD int32
	var ja, wE, jb, VT, VU, wF, wG, oP, VV, wH, wI, wJ, cJ, fu, VW, wK int32
	var VX, wL, wM, fv, wN, wO, fw, VY, wP, oQ, wQ, wR, wS, wT, VZ, wU int32
	var oR, wV, wW, oS, V0, V1, wX, bJ, wY, V2, V3, wZ, w0, fx, oT, oU int32
	var jc, w1, oV, w2, w3, V4, jd, V5, V6, w4, w5, w6, w7, dn, V7, w8 int32
	var w9, xa, V8, xb, xc, bK, V9, fy, Wa, at, je, fz, jf, xd, xe, fA int32
	var xf, jg, xg, oW, do, xh, xi, xj, xk, xl, xm, xn, jh, xo, ji, Wb int32
	var Wc, xp, xq, oX, oY, Wd, xr, xs, jj, oZ, jk, jl, xt, We, Wf, Wg int32
	var o0, xu, Wh, fB, Wi, o1, dp, Wj, o2, xv, Wk, Wl, xw, xx, Wm, o3 int32
	var xy, o4, xz, Wn, jm, Wo, Wp, fC, xA, xB, xC, xD, xE, Wq, fD, Wr int32
	var o5, xF, xG, Ws, xH, Wt, Wu, o6, xI, xJ, xK, Wv, o7, xL, xM, Ww int32
	var jn, Wx, Wy, o8, xN, xO, xP, xQ, xR, dq, Wz, xS, xT, xU, WA, xV int32
	var xW, bL, WB, fE, WC, au, jo, fF, jp, xX, xY, fG, xZ, jq, x0, o9 int32
	var dr, x1, x2, x3, x4, x5, x6, x7, jr, x8, js, WD, WE, x9, ya, pa int32
	var jt, WF, yb, fH, fI, yc, ju, yd, WG, WH, av, by, WI, WJ, WK, WL int32
	var fJ, WM, ye, WN, yf, yg, fK, yh, yi, fL, WO, yj, pb, yk, yl, ym int32
	var yn, WP, yo, pc, yp, yq, pd, WQ, WR, yr, bM, ys, WS, pe, yt, yu int32
	var ds, WT, yv, yw, yx, WU, yy, yz, bN, WV, fM, WW, aw, jv, fN, jw int32
	var yA, yB, fO, yC, jx, yD, pf, dt, yE, yF, yG, yH, yI, yJ, yK, jy int32
	var yL, jz, WX, WY, yM, yN, pg, yO, WZ, yP, ab, W0, W1, W2, W3, cK int32
	var cL, fP, W4, yQ, W5, yR, yS, fQ, yT, yU, fR, W6, yV, ph, yW, yX int32
	var yY, yZ, W7, y0, pi, y1, y2, pj, W8, W9, y3, bO, y4, Xa, cM, pk int32
	var jA, Xb, Xc, Xd, Xe, Xf, y5, ac, Xg, y6, y7, Xh, Xi, y8, pl, Xj int32
	var Xk, Xl, Xm, cN, fS, Xn, y9, Xo, za, zb, fT, zc, zd, fU, Xp, ze int32
	var pm, zf, zg, zh, zi, Xq, zj, pn, zk, zl, po, Xr, Xs, zm, bP, zn int32
	var zo, zp, cO, fV, Xt, zq, Xu, zr, zs, fW, zt, zu, fX, Xv, zv, pp int32
	var zw, zx, zy, zz, Xw, zA, pq, zB, zC, pr, Xx, Xy, zD, bQ, zE, Xz int32
	var ae, du, dv, XA, jB, XB, zF, XC, zG, XD, zH, XE, XF, zI, zJ, dw int32
	var XG, zK, zL, zM, zN, XH, zO, XI, XJ, ps, zP, zQ, XK, zR, zS, zT int32
	var pt, zU, XL, pu, XM, XN, cP, pv, pw, zV, zW, zX, XO, cQ, XP, zY int32
	var XQ, XR, zZ, z0, ax, XS, z1, z2, z3, dx, XT, z4, z5, z6, z7, XU int32
	var z8, XV, XW, px, z9, Aa, XX, Ab, py, Q, XY, XZ, X0, X1, cR, fY int32
	var X2, Ac, X3, Ad, Ae, fZ, Af, Ag, f0, X4, Ah, pz, Ai, Aj, Ak, Al int32
	var X5, Am, pA, An, Ao, pB, X6, X7, Ap, bR, Aq, X8, pC, jC, X9, Ya int32
	var Yb, Yc, Yd, Ar, bS, pD, Ye, jD, Yf, As, Yg, At, Yh, Au, pE, Av int32
	var Aw, jE, Ax, pF, pG, Yi, jF, Yj, Ay, Yk, bT, Az, Yl, Ym, Yn, cS int32
	var AA, AB, dy, Yo, AC, AD, AE, AF, Yp, AG, Yq, Yr, pH, AH, AI, Ys int32
	var AJ, AK, dz, Yt, AL, AM, AN, AO, Yu, AP, Yv, Yw, jG, AQ, f1, AR int32
	var Yx, cT, AS, Yy, cU, AT, f2, Yz, pI, AU, AV, YA, AW, YB, f3, pJ int32
	var ay, dA, f4, jH, jI, AX, pK, dB, AY, AZ, A0, A1, A2, A3, A4, jJ int32
	var A5, jK, YC, YD, pL, A6, A7, YE, YF, cV, A8, A9, dC, YG, Ba, Bb int32
	var Bc, Bd, YH, Be, YI, YJ, pM, Bf, Bg, YK, YL, cW, Bh, Z, bz, YM int32
	var jL, YN, Bi, YO, Bj, YP, Bk, YQ, Bl, pN, YR, Bm, YS, pO, Bn, Bo int32
	var pP, YT, bU, bV, bW, Bp, Bq, YU, pQ, YV, Br, Bs, Bt, E, f5, Bu int32
	var YW, Bv, YX, jM, YY, f6, YZ, pR, f7, pS, Bw, Bx, dD, Y0, f8, Y1 int32
	var Y2, By, Y3, cX, Bz, pT, Y4, Y5, BA, Y6, jN, Y7, Y8, jO, BB, BC int32
	var Y9, pU, BD, BE, BF, Za, Zb, pV, BG, BH, BI, Zc, Zd, dE, dF, Ze int32
	var az, Zf, aA, aB, aC, BJ, F, pW, BK, BL, Zg, f9, Zh, aD, jP, ga int32
	var jQ, BM, BN, gb, BO, jR, BP, pX, dG, BQ, BR, BS, BT, BU, BV, BW int32
	var jS, BX, jT, Zi, Zj, BY, BZ, B0, bX, Zk, gc, Zl, aE, jU, gd, jV int32
	var B1, B2, ge, B3, jW, B4, pY, dH, B5, B6, B7, B8, B9, Ca, Cb, jX int32
	var Cc, jY, Zm, Zn, Cd, Ce, Cf, bY, Zo, gf, Zp, aF, jZ, gg, j0, Cg int32
	var Ch, gh, Ci, j1, Cj, pZ, dI, Ck, Cl, Cm, Cn, Co, Cp, Cq, j2, Cr int32
	var j3, Zq, Zr, Cs, Ct, Cu, bZ, Zs, gi, Zt, aG, j4, gj, j5, Cv, Cw int32
	var gk, Cx, j6, Cy, p0, dJ, Cz, CA, CB, CC, CD, CE, CF, j7, CG, j8 int32
	var Zu, Zv, CH, CI, CJ, b0, Zw, gl, Zx, aH, j9, gm, ka, CK, CL, gn int32
	var CM, kb, CN, p1, dK, CO, CP, CQ, CR, CS, CT, CU, kc, CV, kd, Zy int32
	var Zz, CW, CX, CY, b1, ZA, gp, ZB, aI, ke, gq, kf, CZ, C0, gr, C1 int32
	var kg, C2, p2, dL, C3, C4, C5, C6, C7, C8, C9, kh, Da, ki, ZC, ZD int32
	var p3, Db, Dc, ZE, Dd, dM, ZF, De, Df, Dg, ZG, Dh, Di, b2, ZH, gs int32
	var ZI, aJ, kj, gt, kk, Dj, Dk, gu, Dl, kl, Dm, p4, dN, Dn, Do, Dp int32
	var Dq, Dr, Ds, Dt, km, Du, kn, ZJ, ZK, Dv, Dw, Dx, b3, ZL, gv, ZM int32
	var aK, ko, gw, kp, Dy, Dz, gx, DA, kq, DB, p5, dO, DC, DD, DE, DF int32
	var DG, DH, DI, kr, DJ, ks, ZN, ZO, p6, DK, DL, ZP, DM, dP, ZQ, DN int32
	var DO, DP, ZR, DQ, DR, b4, ZS, gy, ZT, aL, kt, gz, ku, DS, DT, gA int32
	var DU, kv, DV, p7, dQ, DW, DX, DY, DZ, D0, D1, D2, kw, D3, kx, ZU int32
	var ZV, D4, D5, D6, b5, ZW, gB, ZX, aM, ky, gC, kz, D7, D8, gD, D9 int32
	var kA, Ea, p8, dR, Eb, Ec, Ed, Ee, Ef, Eg, Eh, kB, Ei, kC, ZY, ZZ int32
	var p9, Ej, Ek, Z0, El, dS, Z1, Em, En, Eo, Z2, Ep, Eq, b6, Z3, gE int32
	var Z4, aN, kD, gF, kE, Er, Es, gG, Et, kF, Eu, qa, dT, Ev, Ew, Ex int32
	var Ey, Ez, EA, EB, kG, EC, kH, Z5, Z6, ED, EE, EF, b7, Z7, gH, Z8 int32
	var aO, kI, gI, kJ, EG, EH, gJ, EI, kK, EJ, qb, dU, EK, EL, EM, EN int32
	var EO, EP, EQ, kL, ER, kM, Z9, aaa, qc, ES, ET, aab, EU, dV, aac, EV int32
	var EW, EX, aad, EY, EZ, b8, aae, gK, aaf, aP, kN, gL, kO, E0, E1, gM int32
	var E2, kP, E3, qd, dW, E4, E5, E6, E7, E8, E9, Fa, kQ, Fb, kR, aag int32
	var aah, Fc, Fd, Fe, aQ, aai, aaj, qe, aak, Ff, Fg, qf, aal, kS, aam, qg int32
	var aan, Fh, bA, Fi, kT, qh, b9, aao, aap, aaq, aar, gN, aas, Fj, aat, Fk int32
	var Fl, gO, Fm, Fn, gP, aau, Fo, qi, Fp, Fq, Fr, Fs, aav, Ft, qj, Fu int32
	var Fv, qk, aaw, aax, Fw, ca, Fx, aay, ql, Fy, Fz, FA, aaz, gQ, aaA, af int32
	var FB, cY, aaB, qm, FC, qn, qo, kU, qp, qq, FD, qr, qs, gR, qt, FE int32
	var FF, FG, FH, FI, qu, kV, qv, FJ, qw, qx, FK, FL, FM, FN, g, c int32
	var cZ, G, e, R, S, h, k, o, dX, dY, p, v, u, C, q, dZ int32
	var d0, H, O, I, s, t, w, z, FO, gS, aaC, qy, FP, FQ, aaD, FR int32
	var aaE, gT, qz, aR, d1, gU, kW, kX, FS, qA, d2, FT, FU, FV, FW, FX int32
	var FY, FZ, kY, F0, kZ, aaF, aaG, qB, F1, F2, aaH, gV, F3, gW, qC, k0 int32
	var aaI, F4, aaJ, F5, F6, F7, qD, F8, gX, aaK, qE, F9, Ga, aaL, Gb, aaM int32
	var gY, qF, aS, d3, gZ, k1, k2, Gc, qG, d4, Gd, Ge, Gf, Gg, Gh, Gi int32
	var Gj, k3, Gk, k4, aaN, aaO, qH, Gl, Gm, Gn, aaP, Go, aaQ, Gp, aaR, aaS int32
	var aaT, aaU, c0, c1, aaV, Gq, d5, aaW, Gr, Gs, Gt, Gu, aaX, Gv, aaY, aaZ int32
	var qI, Gw, Gx, aa0, aa1, Gy, Gz, GA, T, qJ, d6, GB, aa2, d7, g0, qK int32
	var aa3, aa4, GC, GD, GE, aa5, aa6, aa7, k5, aa8, qL, aa9, GF, GG, GH, aba int32
	var k6, abb, abc, k7, GI, GJ, abd, k8, abe, qM, abf, GK, qN, abg, qO, GL int32
	var ag, abh, GM, GN, abi, abj, GO, GP, abk, abl, abm, abn, c2, g1, abo, GQ int32
	var abp, GR, GS, g2, GT, GU, g3, abq, GV, qP, GW, GX, GY, GZ, abr, G1 int32
	var qQ, G2, G3, qR, abs, abt, G4, cb, G5, G6, abu, c3, g4, abv, G7, abw int32
	var G8, G9, g5, Ha, Hb, g6, abx, Hc, qS, Hd, He, Hf, Hg, aby, Hh, qT int32
	var Hi, Hj, qU, abz, abA, Hk, cc, Hl, abB, d8, c4, abC, Hm, d9, abD, Hn int32
	var Ho, Hp, Hq, abE, Hr, bB, abF, g7, k9, bC, ea, la, c5, qV, Hs, lb int32
	var Ht, lc, qW, abG, abH, qX, Hu, Hv, abI, Hw, Hx, Hy, qY, qZ, q0, Hz int32
	var abJ, g8, abK, q1, g9, HA, ld, ha, abL, q2, HB, aT, c6, abM, aj, HC int32
	var HD, q3, HE, HF, abN, HG, HH, HI, hb, q4, le, q5, HJ, abO, abP, hc int32
	var abQ, q6, HK, HL, abR, HM, hd, abS, q7, HN, HO, abT, HP, abU, he, q8 int32
	var aU, eb, hf, lf, lg, HQ, q9, ec, HR, HS, HT, HU, HV, HW, HX, lh int32
	var HY, li, abV, abW, HZ, H0, H1, H2, hg, abX, ra, H3, H4, abY, H5, abZ int32
	var hh, rb, aV, ed, hi, lj, lk, H6, rc, ee, H7, H8, H9, Ia, Ib, Ic int32
	var Id, ll, Ie, lm, ab0, ab1, If, Ig, Ih, ab2, hj, rd, aW, ef, hk, ln int32
	var lo, Ii, re, eg, Ij, Ik, Il, Im, In, Io, Ip, lp, Iq, lq, ab3, ab4 int32
	var Ir, Is, It, Iu, Iv, c7, Iw, Ix, ab5, ab6, Iy, lr, Iz, ab7, cd, ab8 int32
	var ab9, ce, IA, ls, IB, IC, ID, lt, hl, IE, rf, IF, aca, acb, hm, acc int32
	var rg, IG, IH, acd, II, ace, hn, rh, aX, eh, ho, lu, lv, IJ, ri, ei int32
	var IK, IL, IM, IN, IO, IP, IQ, lw, IR, lx, acf, acg, rj, IS, IT, ach int32
	var rk, rl, IU, IV, IW, IX, IY, hp, aci, rm, IZ, I0, acj, I1, ack, hq int32
	var rn, aY, ej, hr, ly, lz, I2, ro, ek, I3, I4, I5, I6, I7, I8, I9 int32
	var lA, Ja, lB, acl, acm, Jb, Jc, Jd, hs, lC, lD, Je, acn, rp, lE, aco int32
	var Jf, acp, Jg, Jh, Ji, rq, Jj, el, rr, ht, acq, rs, Jk, Jl, acr, Jm int32
	var acs, hu, rt, aZ, em, hv, lF, lG, Jn, ru, en, Jo, Jp, Jq, Jr, Js int32
	var Jt, Ju, lH, Jv, lI, act, acu, rv, Jw, Jx, Jy, acv, Jz, rw, acw, JA int32
	var JB, acx, hw, acy, rx, JC, JD, acz, JE, acA, hx, ry, a0, eo, hy, lJ int32
	var lK, JF, rz, ep, JG, JH, JI, JJ, JK, JL, JM, lL, JN, lM, acB, acC int32
	var rA, JO, JP, acD, JQ, acE, acF, JR, rB, JS, JT, JU, JV, JW, JX, JY int32
	var JZ, J0, J1, J2, hz, acG, rC, J3, J4, acH, J5, acI, hA, rD, a1, eq int32
	var hB, lN, lO, J6, rE, er, J7, J8, J9, Ka, Kb, Kc, Kd, lP, Ke, lQ int32
	var acJ, acK, rF, Kf, Kg, acL, Kh, Ki, Kj, Kk, rG, Kl, acM, rH, acN, acO int32
	var hC, hD, hE, Km, Kn, es, acP, Ko, Kp, rI, Kq, Kr, hF, c8, Ks, lR int32
	var rJ, a2, lS, lT, lU, lV, lW, lX, et, rK, rL, rM, Kt, lY, Ku, Kv int32
	var Kw, acQ, Kx, Ky, rN, acR, Kz, KA, rO, KB, KC, KD, lZ, acS, KE, KF int32
	var acT, KG, KH, rP, KI, KJ, KK, rQ, acU, KL, KM, KN, acV, KO, KP, KQ int32
	var KR, KS, KT, rR, rS, acW, KU, KV, rT, acX, KW, KX, KY, l1, acY, KZ int32
	var K0, K1, K2, acZ, K3, K4, K5, K6, K7, K8, K9, rU, rV, ac0, La, Lb int32
	var rW, ac1, Lc, Ld, Le, rX, ac2, Lf, Lg, Lh, Li, rY, ac3, ac4, ac5, ac6 int32
	var ac7, ac8, ac9, Lj, Lk, ada, Ll, Lm, eu, adb, Ln, Lo, Lp, Lq, adc, Lr int32
	var a3, add, hG, rZ, a4, c9, Ls, r0, l2, l3, Lt, r1, ev, Lu, Lv, Lw int32
	var Lx, Ly, Lz, LA, l4, LB, l5, ade, adf, r2, LC, LD, adg, LE, r3, l6 int32
	var l7, r4, l8, l9, ma, mb, mc, r5, md, adh, me, adi, r6, mf, LF, LG int32
	var LH, LI, LJ, mg, LK, ew, cf, P, mh, mi, mj, mk, ml, da, r7, ex int32
	var LL, adj, ey, hH, r8, adk, adl, LM, LN, LO, adm, adn, ado, mm, adp, r9 int32
	var adq, LP, LQ, LR, adr, mn, ads, adt, mo, LS, LT, adu, mp, adv, sa, adw int32
	var LU, sb, adx, ady, mq, LV, adz, LW, LX, LY, LZ, adA, L0, Ma, cg, adB int32
	var adC, adD, adE, adF, adG, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, sc, Mj, sd int32
	var Mk, se, ch, db, Ml, sf, Mm, sg, sh, hI, Mn, si, Mo, sj, Mp, sk int32
	var Mq, sl, hJ, sm, sn, J, ez, Mr, adH, eA, hK, so, adI, adJ, Ms, Mt int32
	var Mu, adK, adL, adM, mr, adN, sp, adO, Mv, Mw, Mx, adP, ms, adQ, adR, mt int32
	var My, Mz, adS, mu, adT, sq, adU, MA, sr, adV, mv, ss, MB, MC, adW, MD int32
	var ME, st, su, adX, MF, MG, sv, MH, adY, MI, MJ, sw, adZ, MK, ML, MM int32
	var ad0, MN, MO, MP, MQ, MR, MS, ad1, sx, sy, ad2, sz, sA, MT, ad3, MU int32
	var MV, sB, ad4, MW, MX, MY, sC, ad5, sD, sE, MZ, ad6, M0, M1, sF, ad7 int32
	var M2, M3, M4, ad8, M5, M6, M7, M8, M9, Na, Nb, ad9, sG, sH, aea, sI int32
	var sJ, Nc, aeb, Nd, Ne, sK, aec, Nf, Ng, Nh, Ni, sL, aed, aee, aef, aeg int32
	var aeh, aei, aej, Nj, Nk, aek, Nl, Nm, eB, ael, Nn, No, Np, Nq, aem, Nr int32
	var a5, aen, hL, sM, a6, dc, Ns, sN, mw, mx, Nt, sO, eC, Nu, Nv, Nw int32
	var Nx, Ny, Nz, NA, my, NB, mz, aeo, aep, sP, NC, ND, aeq, NE, eD, eE int32
	var eF, eG, sQ, sR, sS, sT, sU, aer, sV, mA, mB, mC, mD, mE, aes, sW int32
	var NF, NG, NH, NI, NJ, aet, sX, aeu, aev, sY, hM, sZ, NK, mF, aew, NL int32
	var NM, aex, mG, NN, mH, aey, NO, aez, aeA, s0, ak, a7, a8, a9, ba, s1 int32
	var s2, mI, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg int32
	var th, ti, tj, tk, tl, tm, W, tn, eH, hN, to, tp, tq, tr, ts, tt int32
	var tu, tv, tw, tx, ty, tz, hO, aeB, tA, NP, NQ, aeC, NR, aeD, hP, tB int32
	var bb, eI, hQ, mJ, mK, NS, tC, eJ, NT, NU, NV, NW, NX, NY, NZ, mL int32
	var N0, mM, aeE, aeF, tD, N1, N2, aeG, j, f, ci, r, l, U, X, al int32
	var cj, ck, n, x, A, y, am, cl, an, ao, ap, aeH, Y, cm, bD, N3 int32
	var hR, aeI, tE, N4, N5, N6, tF, mN, mO, N7, N8, N9, tG, Oa, Ob, K int32
	var Oc, aeJ, Od, Oe, mP, Of, aeK, hS, aeL, mQ, Og, tH, Oh, aeM, Oi, Oj int32
	var hT, aeN, Ok, Ol, aeO, aeP, Om, tI, aeQ, aeR, aeS, aeT, aeU, aeV, dd, hU int32
	var aeW, On, aeX, Oo, Op, hV, Oq, Or, hW, aeY, Os, tJ, Ot, Ou, Ov, Ow int32
	var aeZ, Ox, tK, Oy, Oz, tL, ae0, ae1, OA, cn, OB, OC, OD, de, hX, ae2 int32
	var OE, ae3, OF, OG, hY, OH, OI, hZ, ae4, OJ, tM, OK, OL, OM, ON, ae5 int32
	var OO, tN, OP, OQ, tO, ae6, ae7, OR, co, OS, ae8, ae9, OT, h0, afa, tP int32
	var OU, OV, afb, OW, afc, h1, tQ, bc, eK, h2, mR, mS, OX, tR, eL, OY int32
	var OZ, O0, O1, O2, O3, O4, mT, O5, mU, afd, afe, tS, O6, O7, aff, afg int32
	var afh, afi, eM, tT, tU, afj, O8, O9, tV, Pa, cp, afk, afl, Pb, afm, mV int32
	var tW, tX, Pc, Pd, afn, Pe, Pf, Pg, afo, mW, Ph, tY, eN, Pi, afp, afq int32
	var mX, Pj, tZ, Pk, afr, afs, aft, cq, Pl, Pm, Pn, afu, Po, cr, afv, afw int32
	var Pp, t0, afx, Pq, afy, mY, afz, afA, mZ, Pr, Ps, t1, Pt, Pu, Pv, afB int32
	var h3, t2, bd, eO, h4, m0, m1, Pw, t3, eP, Px, Py, Pz, PA, PB, PC int32
	var PD, m2, PE, m3, afC, afD, PF, t4, PG, PH, afE, afF, m4, afG, PI, afH int32
	var PJ, afI, PK, afJ, PL, afK, m5, afL, h5, afM, t5, h6, t6, PM, PN, eQ int32
	var afN, h7, afO, afP, PO, afQ, df, PP, t7, afR, afS, PQ, afT, m6, afU, afV int32
	var m7, PR, PS, afW, t8, PT, PU, PV, afX, afY, t9, PW, PX, PY, afZ, af0 int32
	var eR, eS, af1, be, af2, bf, bg, bh, PZ, L, ua, P0, P1, af3, h8, af4 int32
	var bi, m8, h9, m9, P2, P3, ia, P4, na, P5, ub, eT, P6, P7, P8, P9 int32
	var Qa, Qb, Qc, nb, Qd, nc, af5, af6, Qe, Qf, Qg, cs, af7, ib, af8, bj int32
	var nd, ic, ne, Qh, Qi, id, Qj, nf, Qk, uc, eU, Ql, Qm, Qn, Qo, Qp int32
	var Qq, Qr, ng, Qs, nh, af9, aga, Qt, Qu, Qv, ct, agb, ie, agc, bk, ni int32
	var ig, nj, Qw, Qx, ih, Qy, nk, Qz, ud, eV, QA, QB, QC, QD, QE, QF int32
	var QG, nl, QH, nm, agd, age, QI, QJ, QK, cu, agf, ii, agg, bl, nn, ij int32
	var no, QL, QM, ik, QN, np, QO, ue, eW, QP, QQ, QR, QS, QT, QU, QV int32
	var nq, QW, nr, agh, agi, QX, QY, QZ, cv, agj, il, agk, bm, ns, im, nt int32
	var Q0, Q1, in, Q2, nu, Q3, uf, eX, Q4, Q5, Q6, Q7, Q8, Q9, Ra, nv int32
	var Rb, nw, agl, agm, Rc, Rd, Re, cw, agn, io, ago, bn, nx, ip, ny, Rf int32
	var Rg, iq, Rh, nz, Ri, ug, eY, Rj, Rk, Rl, Rm, Rn, Ro, Rp, nA, Rq int32
	var nB, agp, agq, uh, Rr, Rs, agr, Rt, eZ, ags, Ru, Rv, Rw, agt, Rx, Ry int32
	var cx, agu, ir, agv, bo, nC, is, nD, Rz, RA, it, RB, nE, RC, ui, e0 int32
	var RD, RE, RF, RG, RH, RI, RJ, nF, RK, nG, agw, agx, RL, RM, RN, cy int32
	var agy, iu, agz, bp, nH, iv, nI, RO, RP, iw, RQ, nJ, RR, uj, e1, RS int32
	var RT, RU, RV, RW, RX, RY, nK, RZ, nL, agA, agB, uk, R0, R1, agC, R2 int32
	var e2, agD, R3, R4, R5, agE, R6, R7, cz, agF, ix, agG, bq, nM, iy, nN int32
	var R8, R9, iz, Sa, nO, Sb, ul, e3, Sc, Sd, Se, Sf, Sg, Sh, Si, nP int32
	var Sj, nQ, agH, agI, Sk, Sl, Sm, cA, agJ, iA, agK, br, nR, iB, nS, Sn int32
	var So, iC, Sp, nT, Sq, um, e4, Sr, Ss, St, Su, Sv, Sw, Sx, nU, Sy int32
	var nV, agL, agM, un, Sz, SA, agN, SB, e5, agO, SC, SD, SE, agP, SF, SG int32
	var cB, agQ, iD, agR, bs, nW, iE, nX, SH, SI, iF, SJ, nY, SK, uo, e6 int32
	var SL, SM, SN, SO, SP, SQ, SR, nZ, SS, n0, agS, agT, ST, SU, SV, cC int32
	var agU, iG, agV, bt, n1, iH, n2, SW, SX, iI, SY, n3, SZ, up, e7, S0 int32
	var S1, S2, S3, S4, S5, S6, n4, S7, n5, agW, agX, uq, S8, S9, agY, Ta int32
	var e8, agZ, Tb, Tc, Td, ag0, Te, Tf, cD, ag1, iJ, ag2, bu, n6, iK, n7 int32
	var Tg, Th, iL, Ti, n8, Tj, ur, e9, Tk, Tl, Tm, Tn, To, Tp, Tq, n9 int32
	var Tr, oa, ag3, ag4, Ts, Tt, Tu, bv, ag5, ag6, us, ag7, Tv, ah, ag8, ob int32
	var ag9, ut, aha, Tw, bE, Tx, oc, uu, cE, ahb, ahc, ahd, ahe, iM, ahf, Ty int32
	var ahg, Tz, TA, iN, TB, TC, iO, ahh, TD, uv, TE, TF, TG, TH, ahi, TI int32
	var uw, TJ, TK, ux, ahj, ahk, TL, cF, TM, ahl, uy, TN, TO, TP, ahm, iP int32
	var ahn, ai, TQ, dg, aho, uz, TR, uA, uB, od, uC, uD, TS, iQ, uE, uF int32
	var uG, TT, TU, TV, TW, TX, uH, oe, uI, TY, uJ, uK, TZ, T0, T1, ahp int32
	var iR, ahq, uL, ahr, T2, T3, T4, ahs, cG, N, aht, ahu, iS int32
	var T5, T6, T7, T8, T9, Ua, Ub, Uc, iT, Ud, Ue, Uf, of, Ug, og, Uh int64
	var oh, Ui, Uj, Uk, Ul, Um, Un, ahv, ahw, Uo, Up, oi, Uq, oj, ok, Ur int64
	var ahx, ahy, Us, uM, ahz, Ut, Uu, Uv, V, iU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Uy, UA, UK, Vo, Vx, VP, V7, Wi, Wr, Wz, WT, XB, XG, XT, Yf, Yj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Yo, Yt, Yz, YG, YN, YZ, Y9, Ze, ZF, ZQ, Z1, aac, aam, aaA, aaC, aaI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaK, aaW, aa4, aa8, abe, abD, abK, abM, abQ, abS, abX, acc, aci, aco, acq, acy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = acG, acR, acT, acW, ac0, adb, adl, adp, adv, adJ, adN, adT, adX, ad2, ad5, aea
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ael, aeB, aeL, afa, afl, afo, afq, afw, afM, afW, af1, ags, agD, agO, agZ, ag9
	_, _ = ahn, ahq
	fa = 0
	Uw = m.G0
	d = Uw - 208
	m.G0 = d
	i = l0 + 32
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Ux = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Uy = base.B2i32(6 < uint32(fb))
	if 6 < uint32(fb) {
		goto fu
	}
	om = fb
fv:
	if uint32(om) <= uint32(ol) {
		goto fw
	}
	US = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 6 < uint32(fb) {
		goto fx
	}
	u3 = i
fy:
	T5 = *(*int64)(unsafe.Add(a, uint32(ol<<3+u3)))
	u4 = ol + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = u4
	if u4 != om {
		iS = d
		iU = T5
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	if 6 < uint32(fb) {
		goto fz
	}
	u5 = 80
fA:
	*(*int32)(unsafe.Add(a, uint32(l0+u5))) = 0
	iS = d
	iU = T5
E:
	m.G0 = iS + 208
	m.StepsLeft = b
	return iU
g:
	m.StepsLeft = b - 1
	Fn197(m, 25311940, 59, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aht = *(*int32)(unsafe.Add(a, uint32(N)+112))
	if uint32(aht) < 8 {
		iS = N
		iU = V
		goto E
	}
	ahu = *(*int32)(unsafe.Add(a, uint32(N)+116))
	m.StepsLeft = b - 1
	Fn1062(m, ahu)
	a = m.M
	b = m.StepsLeft
	iS = N
	iU = V
	goto E
f:
	Bp = l0 + 120
	Bq = l0 + 196
	YU = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	YV = base.B2i32(10 < uint32(pQ))
	if 10 < uint32(pQ) {
		goto fB
	}
	Br = pQ
fC:
	if Br == 0 {
		goto bm
	}
	Bs = 116
	Bt = l0 + Bs
	E = d + 120
	f5 = d + Bs
	Bu = YV
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YW = *(*int32)(unsafe.Add(a, uint32(Bt)))
	if Bu&1 != 0 {
		goto fE
	}
	Bv = Bt
fF:
	YX = *(*int32)(unsafe.Add(a, uint32(Bv)+4))
	if YX&1073741312 != 55296 {
		goto bm
	}
	jM = d + 144
	YY = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	YZ = base.B2i32(10 < uint32(f6))
	if 10 < uint32(f6) {
		goto fG
	}
	pR = f6
fH:
	if pR == 0 {
		goto fI
	}
	f7 = l0 + 120
	pS = l0 + 196
	if 10 < uint32(f6) {
		goto fJ
	}
	Bw = pS
fK:
	Bx = pR - 1
	*(*int32)(unsafe.Add(a, uint32(Bw))) = Bx
	dD = l0 + 116
	Y0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 10 < uint32(f6) {
		goto fL
	}
	f8 = dD
fM:
	Y1 = *(*int32)(unsafe.Add(a, uint32(f8)))
	Y2 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	By = Bx << 3
	if By != 0 {
		goto fN
	}
fO:
	Y3 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cX = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 10 < uint32(cX) {
		goto fP
	}
	Bz = cX
fQ:
	if Bz != 0 {
		goto c7
	}
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Y4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if pT == Y4 {
		goto c7
	}
	Y5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = pT + 1
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Y6 = *(*int32)(unsafe.Add(a, uint32(BA)+16))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(pT))))
	Y7 = *(*int32)(unsafe.Add(a, uint32(BA)+4))
	Y8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y7+int32(uint32(jN)>>5)&6))))
	jO = *(*int32)(unsafe.Add(a, uint32(Y6+(jN&63+Y8)<<2)))
	if jO&1073741568 == 55552 {
		goto fR
	}
	if jO&1073741312 == 55296 {
		goto fS
	}
	BB = 0
fT:
	BC = BB | jN
fU:
	Y9 = base.B2i32(10 < uint32(cX))
	if 10 < uint32(cX) {
		goto fV
	}
	pU = pS
fW:
	BD = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 10 < uint32(cX) {
		goto fX
	}
	BE = 10
fY:
	if BD != BE {
		goto fZ
	}
	m.StepsLeft = b - 1
	Fn258(m, dD)
	a = m.M
	b = m.StepsLeft
	Za = *(*int32)(unsafe.Add(a, uint32(f7)))
	Zb = *(*int32)(unsafe.Add(a, uint32(dD)))
	pV = f7
	BG = Za
	BH = Zb
f0:
	BI = BH + BG<<3
	*(*int32)(unsafe.Add(a, uint32(BI)+4)) = jO
	*(*int32)(unsafe.Add(a, uint32(BI))) = BC
	Zc = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = Zc + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(jM)+8)) = Y2
	*(*int32)(unsafe.Add(a, uint32(jM)+4)) = Y1
	*(*int32)(unsafe.Add(a, uint32(jM))) = 1
f1:
	Zd = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if Zd != 0 {
		goto f2
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 21663872)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	YM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	YN = base.B2i32(10 < uint32(jL))
	if 10 < uint32(jL) {
		goto f3
	}
	Bi = jL
f4:
	if Bi != 0 {
		goto f5
	}
f6:
	Bk = Z & 255
	if 192 <= uint32(Bk) {
		goto f7
	}
	Uk = base.I64_extend_i32_u(Z)
	Ul = base.I64_extend_i32_u(Z<<8&65280) | (Uk<<32|Uk<<16)&-281470698520576
f8:
	YQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = YQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	N = d
	V = Ul
	goto a
f9:
	py = B - 44032
	if 11172 <= uint32(py) {
		goto ga
	}
	pE = 65535
	*(*int32)(unsafe.Add(a, uint32(l0))) = pE
	Av = py & pE
	Aw = 28
	jE = base.I32_rem_u_s(Av, Aw)
	Ax = 588
	pF = base.I32_div_u_s(Av, Ax)
	pG = base.I32_div_u_s((py-pF*Ax)&pE, Aw)
	Yi = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Yj = base.B2i32(10 < uint32(jF))
	if 10 < uint32(jF) {
		goto gb
	}
	Ay = jF
gc:
	if Ay == 0 {
		goto c8
	}
	Yk = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bT = l0 + 116
	if 10 < uint32(jF) {
		goto gd
	}
	Az = bT
ge:
	Yl = *(*int32)(unsafe.Add(a, uint32(Az)+4))
	if Yl&1073741312 != 55296 {
		goto c8
	}
	if jE != 0 {
		goto gf
	}
	AJ = pG + 4449
gg:
	AK = l0 + 120
	dz = *(*int32)(unsafe.Add(a, uint32(bT)+80))
	Yt = base.B2i32(10 < uint32(dz))
	if 10 < uint32(dz) {
		goto gh
	}
	AL = 80
gi:
	AM = *(*int32)(unsafe.Add(a, uint32(bT+AL)))
	if 10 < uint32(dz) {
		goto gj
	}
	AN = 10
gk:
	if AM != AN {
		goto gl
	}
	m.StepsLeft = b - 1
	Fn258(m, bT)
	a = m.M
	b = m.StepsLeft
	Yv = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Yw = *(*int32)(unsafe.Add(a, uint32(bT)))
	jG = Yv
	AQ = AK
	f1 = Yw
gm:
	if jG == 0 {
		goto c9
	}
	AR = jG << 3
	if AR == 0 {
		goto c9
	}
	base.MemoryCopy(m, f1+8, f1, AR)
c9:
	*(*int32)(unsafe.Add(a, uint32(AQ))) = jG + 1
	*(*int32)(unsafe.Add(a, uint32(f1))) = AJ
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = 0
	Yx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(Yx+pF<<2)))
	AS = cT & 255
	if uint32(AS) < 192 {
		goto gn
	}
	switch AS - 193 {
	case 0, 10:
		goto gp
	default:
	}
	if cT&15 != 2 {
		goto gq
	}
	N = d
	V = base.I64_extend_i32_u(cT & -256)
	goto a
gr:
	ac = aq & 32767
	if uint32(ac) <= 4095 {
		goto gs
	}
	cN = D + 36
	fS = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	Xn = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	y9 = *(*int32)(unsafe.Add(a, uint32(cN)+28))
	if uint32(ac) < uint32(y9) {
		goto gt
	}
	bP = fS - 2
j:
	if uint32(bP) < uint32(fS) {
		goto gu
	}
	zn = cN
gv:
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	if zo != 192 {
		ae = zo
		du = D
		goto bn
	}
	zp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cO = zp + 36
	fV = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	Xt = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	zq = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	if uint32(ac) < uint32(zq) {
		goto gw
	}
	bQ = fV - 2
k:
	if uint32(bQ) < uint32(fV) {
		goto gx
	}
	zE = cO
gy:
	Xz = *(*int32)(unsafe.Add(a, uint32(zE)))
	ae = Xz
	du = zp
bn:
	dv = int32(uint32(aq)>>15) & 32767
	XA = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	XB = base.B2i32(10 < uint32(jB))
	if 10 < uint32(jB) {
		goto gz
	}
	zF = jB
gA:
	if zF != 0 {
		goto gB
	}
gC:
	zH = dv - 768
	XE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(XE) <= uint32(zH) {
		goto h
	}
	XF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T6 = int64(*(*uint16)(unsafe.Add(a, uint32(XF+zH<<1))))
	zI = ae & 255
	if 192 <= uint32(zI) {
		goto gD
	}
	T7 = base.I64_extend_i32_u(ae)
	T8 = base.I64_extend_i32_u(ae<<8&65280) | (T7<<32|T7<<16)&-281470698520576
gE:
	zJ = l0 + 36
	dw = *(*int32)(unsafe.Add(a, uint32(i)+48))
	XG = base.B2i32(6 < uint32(dw))
	if 6 < uint32(dw) {
		goto gF
	}
	zK = 48
gG:
	zL = *(*int32)(unsafe.Add(a, uint32(i+zK)))
	if 6 < uint32(dw) {
		goto gH
	}
	zM = 6
gI:
	if zL != zM {
		goto gJ
	}
	m.StepsLeft = b - 1
	Fn398(m, i)
	a = m.M
	b = m.StepsLeft
	XI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	XJ = *(*int32)(unsafe.Add(a, uint32(i)))
	ps = zJ
	zP = XI
	zQ = XJ
gK:
	*(*int64)(unsafe.Add(a, uint32(zQ+zP<<3))) = T6<<16 | 1280
	XK = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = XK + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65535
	N = d
	V = T8
	goto a
da:
	if pk != 192 {
		bU = pk
		bV = cM
		bW = D
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(cM) <= 4095 {
		goto gL
	}
	m.StepsLeft = b - 1
	Xf = Fn256(m, jA+36, cM)
	a = m.M
	b = m.StepsLeft
	y5 = Xf
gM:
	bU = y5
	bV = cM
	bW = jA
	goto f
db:
	cL = D + 36
	fP = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	W4 = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	yQ = *(*int32)(unsafe.Add(a, uint32(cL)+28))
	if uint32(cK) < uint32(yQ) {
		goto gN
	}
	bO = fP - 2
l:
	if uint32(bO) < uint32(fP) {
		goto gO
	}
	y4 = cL
gP:
	Xa = *(*int32)(unsafe.Add(a, uint32(y4)))
	cM = cK
	pk = Xa
	goto da
b:
	if 4095 < uint32(ab) {
		cK = ab
		goto db
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	W1 = *(*int32)(unsafe.Add(a, uint32(D)+40))
	W2 = int32(*(*uint16)(unsafe.Add(a, uint32(W1+int32(uint32(ab)>>5)&524286))))
	W3 = *(*int32)(unsafe.Add(a, uint32(W0+(W2+ab&63)<<2)))
	cM = ab
	pk = W3
	goto da
gQ:
	if dj == 0 {
		ab = ad
		goto b
	}
	yc = d + 120
	ju = di
	yd = oA
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WG = int32(*(*uint16)(unsafe.Add(a, uint32(ju))))
	WH = int32(*(*uint8)(unsafe.Add(a, uint32(ju+2))))
	av = WG | WH<<16
	if av == 1114112 {
		ab = ad
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(av) <= 65535 {
		goto gS
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(by)+20))
	WM = *(*int32)(unsafe.Add(a, uint32(by)+16))
	ye = *(*int32)(unsafe.Add(a, uint32(by)+28))
	if uint32(av) < uint32(ye) {
		goto gT
	}
	bM = fJ - 2
m:
	if uint32(bM) < uint32(fJ) {
		goto gU
	}
	ys = by
gV:
	WS = *(*int32)(unsafe.Add(a, uint32(ys)))
	pe = WS
gW:
	if pe&1073741312 == 55296 {
		goto gX
	}
	yt = 0
gY:
	yu = d + 112
	ds = *(*int32)(unsafe.Add(a, uint32(d)+112))
	WT = base.B2i32(7 < uint32(ds))
	if 7 < uint32(ds) {
		goto gZ
	}
	yv = 0
g0:
	yw = *(*int32)(unsafe.Add(a, uint32(yu+yv)))
	if 7 < uint32(ds) {
		goto g1
	}
	yx = 7
g2:
	if yw != yx {
		goto g3
	}
	bN = d + 112
	WV = m.G0
	fM = WV - 16
	m.G0 = fM
	WW = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 7 < uint32(aw) {
		goto g4
	}
	jv = aw
g5:
	if jv == -1 {
		goto dc
	}
	if jv != 0 {
		goto g6
	}
	fN = 0
g7:
	if fN == -1 {
		goto dc
	}
	jw = fN + 1
	yA = 8
	if uint32(yA) <= uint32(aw) {
		goto g8
	}
	yB = 0
g9:
	fO = *(*int32)(unsafe.Add(a, uint32(bN+yB)))
	if uint32(jw) < uint32(fO) {
		goto ha
	}
	yC = d + 116
	jx = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	yD = 7
	if uint32(aw) <= uint32(yD) {
		goto hb
	}
	pf = aw
hc:
	if 7 <= uint32(fN) {
		goto hd
	}
	if 8 <= uint32(aw) {
		goto he
	}
bo:
	m.G0 = fM + 16
	WX = *(*int32)(unsafe.Add(a, uint32(d)+120))
	WY = *(*int32)(unsafe.Add(a, uint32(d)+116))
	yM = WY
	yN = WX
	pg = yc
hf:
	yO = 3
	*(*int32)(unsafe.Add(a, uint32(yM+yN<<2))) = av | yt
	WZ = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = WZ + 1
	yP = yd - yO
	if yP != 0 {
		ju = ju + yO
		yd = yP
		goto gR
	}
	ab = ad
	goto b
z:
	m.StepsLeft = b - 1
	Fn442(m, l0, fH, 0)
	a = m.M
	b = m.StepsLeft
	ab = fI
	goto b
hg:
	if uint32(ox) < uint32(iZ+i0+2) {
		cK = 65533
		goto db
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wZ = V3 + i0<<1
	w0 = int32(*(*uint16)(unsafe.Add(a, uint32(wZ))))
	if uint32(w0^-1058816) < 4293855232 {
		goto hh
	}
	fx = w0
hi:
	oT = iZ << 1
	oU = wZ + 2
	jc = d + 120
	w1 = d + 116
	if vq != 0 {
		goto hj
	}
	xs = oT + oU
	jj = oU
	oZ = 0 - oT
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(jj))))
	if uint32(jk^-1058816) < 4293855232 {
		goto hl
	}
	jl = jk
hm:
	xt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	We = *(*int32)(unsafe.Add(a, uint32(xt)+16))
	Wf = *(*int32)(unsafe.Add(a, uint32(xt)+4))
	Wg = int32(*(*uint16)(unsafe.Add(a, uint32(Wf+int32(uint32(jk)>>5)&2046))))
	o0 = *(*int32)(unsafe.Add(a, uint32(We+(Wg+jk&63)<<2)))
	if o0&255 != 0 {
		goto hn
	}
	xu = 0
ho:
	if xu == 0 {
		goto hp
	}
	xR = d + 112
	dq = *(*int32)(unsafe.Add(a, uint32(d)+112))
	Wz = base.B2i32(7 < uint32(dq))
	if 7 < uint32(dq) {
		goto hq
	}
	xS = 0
hr:
	xT = *(*int32)(unsafe.Add(a, uint32(xR+xS)))
	if 7 < uint32(dq) {
		goto hs
	}
	xU = 7
ht:
	if xT != xU {
		goto hu
	}
	bL = d + 112
	WB = m.G0
	fE = WB - 16
	m.G0 = fE
	WC = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	au = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 7 < uint32(au) {
		goto hv
	}
	jo = au
hw:
	if jo == -1 {
		goto dd
	}
	if jo != 0 {
		goto hx
	}
	fF = 0
hy:
	if fF == -1 {
		goto dd
	}
	jp = fF + 1
	xX = 8
	if uint32(xX) <= uint32(au) {
		goto hz
	}
	xY = 0
hA:
	fG = *(*int32)(unsafe.Add(a, uint32(bL+xY)))
	if uint32(jp) < uint32(fG) {
		goto hB
	}
	xZ = d + 116
	jq = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	x0 = 7
	if uint32(au) <= uint32(x0) {
		goto hC
	}
	o9 = au
hD:
	if 7 <= uint32(fF) {
		goto hE
	}
	if 8 <= uint32(au) {
		goto hF
	}
bp:
	m.G0 = fE + 16
	WD = *(*int32)(unsafe.Add(a, uint32(d)+120))
	WE = *(*int32)(unsafe.Add(a, uint32(d)+116))
	x9 = WD
	ya = WE
	pa = jc
hG:
	jt = 2
	*(*int32)(unsafe.Add(a, uint32(ya+x9<<(uint(jt)%32)))) = o0<<24 | jl
	WF = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = WF + 1
	yb = oZ + jt
	if yb != jt {
		jj = jj + jt
		oZ = yb
		goto hk
	}
	ab = fx
	goto b
hH:
	iS = d
	iU = 4311744768
	goto E
hI:
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cJ = wJ + 36
	fu = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	VW = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	wK = *(*int32)(unsafe.Add(a, uint32(cJ)+28))
	if uint32(B) < uint32(wK) {
		goto hJ
	}
	bJ = fu - 2
n:
	if uint32(bJ) < uint32(fu) {
		goto hK
	}
	wY = cJ
hL:
	V2 = *(*int32)(unsafe.Add(a, uint32(wY)))
	Z = V2
	bz = wJ
	goto y
hM:
	if aq&1073676288 == 0 {
		goto f9
	}
	if aq&65504 != 0 {
		goto gr
	}
	vp = 16
	vq = aq & vp
	iZ = aq & 15
	i0 = int32(uint32(u1)>>(uint(vp)%32)) - 1
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(i0) < uint32(ox) {
		goto hg
	}
	i1 = 1
	oy = 65533
	vr = iZ + i1
	vs = i0 - ox
	vt = vr + vs
	if uint32(vt) < uint32(vr) {
		di = i1
		dj = fa
		ad = oy
		goto bq
	}
	U6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(U6) < uint32(vt) {
		di = i1
		dj = fa
		ad = oy
		goto bq
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	oz = U7 + vs*3
	U8 = int32(*(*uint16)(unsafe.Add(a, uint32(oz))))
	U9 = int32(*(*uint8)(unsafe.Add(a, uint32(oz+2))))
	vu = U8 | U9<<16
	if vu == 1114112 {
		di = i1
		dj = fa
		ad = oy
		goto bq
	}
	di = oz + 3
	dj = iZ
	ad = vu
bq:
	oA = dj * 3
	if vq != 0 {
		goto gQ
	}
	if dj == 0 {
		ab = ad
		goto b
	}
	vv = di + oA
	vw = d + 120
	i2 = di
	oB = 3 - oA
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Va = int32(*(*uint16)(unsafe.Add(a, uint32(i2))))
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(i2+2))))
	aa = Va | Vb<<16
	if aa == 1114112 {
		ab = ad
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(aa) <= 65535 {
		goto hO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	Vg = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	vx = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	if uint32(aa) < uint32(vx) {
		goto hP
	}
	bG = fi - 2
o:
	if uint32(bG) < uint32(fi) {
		goto hQ
	}
	vL = bw
hR:
	Vm = *(*int32)(unsafe.Add(a, uint32(vL)))
	i3 = Vm
hS:
	vM = i2 + 3
	if i3&255 != 0 {
		goto hT
	}
	vN = 0
hU:
	if vN == 0 {
		goto hV
	}
	wn = d + 112
	dl = *(*int32)(unsafe.Add(a, uint32(d)+112))
	VP = base.B2i32(7 < uint32(dl))
	if 7 < uint32(dl) {
		goto hW
	}
	wo = 0
hX:
	wp = *(*int32)(unsafe.Add(a, uint32(wn+wo)))
	if 7 < uint32(dl) {
		goto hY
	}
	wq = 7
hZ:
	if wp != wq {
		goto h0
	}
	bI = d + 112
	VR = m.G0
	fr = VR - 16
	m.G0 = fr
	VS = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 7 < uint32(as) {
		goto h1
	}
	i7 = as
h2:
	if i7 == -1 {
		goto de
	}
	if i7 != 0 {
		goto h3
	}
	fs = 0
h4:
	if fs == -1 {
		goto de
	}
	i8 = fs + 1
	wt = 8
	if uint32(wt) <= uint32(as) {
		goto h5
	}
	wu = 0
h6:
	ft = *(*int32)(unsafe.Add(a, uint32(bI+wu)))
	if uint32(i8) < uint32(ft) {
		goto h7
	}
	wv = d + 116
	i9 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ww = 7
	if uint32(as) <= uint32(ww) {
		goto h8
	}
	oO = as
h9:
	if 7 <= uint32(fs) {
		goto ia
	}
	if 8 <= uint32(as) {
		goto ib
	}
br:
	m.G0 = fr + 16
	VT = *(*int32)(unsafe.Add(a, uint32(d)+120))
	VU = *(*int32)(unsafe.Add(a, uint32(d)+116))
	wF = VU
	wG = VT
	oP = vw
ic:
	*(*int32)(unsafe.Add(a, uint32(wF+wG<<2))) = i3<<24 | aa
	VV = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = VV + 1
	wH = 3
	wI = oB + wH
	if wI != wH {
		i2 = vM
		oB = wI
		goto hN
	}
	ab = ad
	goto b
id:
	if uint32(B) <= 4095 {
		goto ie
	}
	cI = D + 36
	ff = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	U0 = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	u9 = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	if uint32(B) < uint32(u9) {
		goto ig
	}
	bF = ff - 2
p:
	if uint32(bF) < uint32(ff) {
		goto ih
	}
	vn = cI
ii:
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	if vo == 192 {
		goto hI
	}
	Z = vo
	bz = D
	goto y
fu:
	om = Ux
	goto fv
fw:
	iV = d + 100
	Uz = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	UA = base.B2i32(10 < uint32(fc))
	if 10 < uint32(fc) {
		goto ij
	}
	on = fc
ik:
	if on == 0 {
		goto il
	}
	fd = l0 + 120
	oo = l0 + 196
	if 10 < uint32(fc) {
		goto im
	}
	uN = oo
in:
	uO = on - 1
	*(*int32)(unsafe.Add(a, uint32(uN))) = uO
	dh = l0 + 116
	UB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 10 < uint32(fc) {
		goto io
	}
	fe = dh
ip:
	UC = *(*int32)(unsafe.Add(a, uint32(fe)))
	UD = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	uP = uO << 3
	if uP != 0 {
		goto iq
	}
ir:
	UE = *(*int32)(unsafe.Add(a, uint32(fd)))
	cH = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 10 < uint32(cH) {
		goto is
	}
	uQ = cH
it:
	if uQ != 0 {
		goto df
	}
	op = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	UF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if op == UF {
		goto df
	}
	UG = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = op + 1
	uR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	UH = *(*int32)(unsafe.Add(a, uint32(uR)+16))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	UI = *(*int32)(unsafe.Add(a, uint32(uR)+4))
	UJ = int32(*(*uint16)(unsafe.Add(a, uint32(UI+int32(uint32(iW)>>5)&6))))
	iX = *(*int32)(unsafe.Add(a, uint32(UH+(iW&63+UJ)<<2)))
	if iX&1073741568 == 55552 {
		goto iu
	}
	if iX&1073741312 == 55296 {
		goto iv
	}
	uS = 0
iw:
	uT = uS | iW
ix:
	UK = base.B2i32(10 < uint32(cH))
	if 10 < uint32(cH) {
		goto iy
	}
	oq = oo
iz:
	uU = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 10 < uint32(cH) {
		goto iA
	}
	uV = 10
iB:
	if uU != uV {
		goto iC
	}
	m.StepsLeft = b - 1
	Fn258(m, dh)
	a = m.M
	b = m.StepsLeft
	UL = *(*int32)(unsafe.Add(a, uint32(fd)))
	UM = *(*int32)(unsafe.Add(a, uint32(dh)))
	or = fd
	uX = UL
	uY = UM
iD:
	uZ = uY + uX<<3
	*(*int32)(unsafe.Add(a, uint32(uZ)+4)) = iX
	*(*int32)(unsafe.Add(a, uint32(uZ))) = uT
	UN = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(or))) = UN + 1
df:
	*(*int32)(unsafe.Add(a, uint32(iV)+8)) = UD
	*(*int32)(unsafe.Add(a, uint32(iV)+4)) = UC
	*(*int32)(unsafe.Add(a, uint32(iV))) = 1
iE:
	UO = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if UO == 0 {
		goto hH
	}
	iY = l0 + 36
	os = l0 + 80
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	B = u0 & 16777215
	u1 = aq & 1073741823
	if u1 != 0 {
		goto hM
	}
	u2 = B - 4352
	if 255 < uint32(u2) {
		goto id
	}
	UP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	UQ = *(*int32)(unsafe.Add(a, uint32(UP+u2<<2)))
	UR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Z = UQ
	bz = UR
	goto y
ij:
	on = Uz
	goto ik
il:
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	goto iE
im:
	uN = fd
	goto in
io:
	fe = UB
	goto ip
iq:
	base.MemoryCopy(m, fe, fe+8, uP)
	goto ir
is:
	uQ = UE
	goto it
iu:
	uT = iW | -16777216
	goto ix
iv:
	uS = iX << 24
	goto iw
iy:
	oq = fd
	goto iz
iA:
	uV = cH
	goto iB
iC:
	if 10 < uint32(cH) {
		goto iF
	}
	uW = dh
iG:
	or = oq
	uX = uU
	uY = uW
	goto iD
iF:
	uW = UG
	goto iG
fx:
	u3 = US
	goto fy
fz:
	u5 = 36
	goto fA
ie:
	UT = *(*int32)(unsafe.Add(a, uint32(D)+52))
	u6 = u0 & 63
	u7 = int32(uint32(B)>>6) << 1
	UU = *(*int32)(unsafe.Add(a, uint32(D)+40))
	UV = int32(*(*uint16)(unsafe.Add(a, uint32(u7+UU))))
	u8 = *(*int32)(unsafe.Add(a, uint32(UT+(u6+UV)<<2)))
	if u8 != 192 {
		Z = u8
		bz = D
		goto y
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	UW = *(*int32)(unsafe.Add(a, uint32(ot)+52))
	UX = *(*int32)(unsafe.Add(a, uint32(ot)+40))
	UY = int32(*(*uint16)(unsafe.Add(a, uint32(UX+u7))))
	UZ = *(*int32)(unsafe.Add(a, uint32(UW+(u6+UY)<<2)))
	Z = UZ
	bz = ot
	goto y
dg:
	bF = vm + B&15
	goto p
iH:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	U1 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+44)))
	if U1 != 0 {
		goto iI
	}
	va = 1020
iJ:
	vb = va + int32(uint32(B)>>14)
	fg = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(fg) <= uint32(vb) {
		bF = ff - 1
		goto p
	}
	vc = 1
	vd = ff - vc
	fh = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	U2 = int32(*(*uint16)(unsafe.Add(a, uint32(fh+vb<<(uint(vc)%32)))))
	ve = U2 + int32(uint32(B)>>9)&31
	if uint32(fg) <= uint32(ve) {
		bF = vd
		goto p
	}
	ou = int32(uint32(B) >> 4)
	vf = ou & 31
	vg = int32(*(*int16)(unsafe.Add(a, uint32(fh+ve<<1))))
	vh = vg & 65535
	if 0 <= vg {
		goto iK
	}
	vj = ff - 1
	ov = vh&32767 + (ou&24 | int32(uint32(vf)>>3))
	if uint32(fg) <= uint32(ov) {
		bF = vj
		goto p
	}
	vk = ou & 7
	vl = vk + ov + 1
	if uint32(fg) <= uint32(vl) {
		bF = vj
		goto p
	}
	ow = 1
	U4 = int32(*(*uint16)(unsafe.Add(a, uint32(fh+vl<<(uint(ow)%32)))))
	U5 = int32(*(*uint16)(unsafe.Add(a, uint32(fh+ov<<(uint(ow)%32)))))
	vm = U4 | U5<<(uint(vk<<(uint(ow)%32)+2)%32)&196608
	goto dg
iI:
	if uint32(u9) < 4097 {
		goto iH
	}
	va = 64
	goto iJ
iK:
	vi = vh + vf
	if uint32(fg) <= uint32(vi) {
		bF = vd
		goto p
	}
	U3 = int32(*(*uint16)(unsafe.Add(a, uint32(fh+vi<<1))))
	vm = U3
	goto dg
ih:
	vn = U0 + bF<<2
	goto ii
hO:
	Vc = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	Vd = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Ve = int32(*(*uint16)(unsafe.Add(a, uint32(Vd+int32(uint32(aa)>>5)&524286))))
	Vf = *(*int32)(unsafe.Add(a, uint32(Vc+(Ve+aa&63)<<2)))
	i3 = Vf
	goto hS
dh:
	bG = vK + aa&15
	goto o
iL:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hP:
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+44)))
	if Vh != 0 {
		goto iM
	}
	vy = 1020
iN:
	vz = vy + int32(uint32(aa)>>14)
	fj = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(fj) <= uint32(vz) {
		bG = fi - 1
		goto o
	}
	vA = 1
	vB = fi - vA
	fk = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Vi = int32(*(*uint16)(unsafe.Add(a, uint32(fk+vz<<(uint(vA)%32)))))
	vC = Vi + int32(uint32(aa)>>9)&31
	if uint32(fj) <= uint32(vC) {
		bG = vB
		goto o
	}
	oC = int32(uint32(aa) >> 4)
	vD = oC & 31
	vE = int32(*(*int16)(unsafe.Add(a, uint32(fk+vC<<1))))
	vF = vE & 65535
	if 0 <= vE {
		goto iO
	}
	vH = fi - 1
	oD = vF&32767 + (oC&24 | int32(uint32(vD)>>3))
	if uint32(fj) <= uint32(oD) {
		bG = vH
		goto o
	}
	vI = oC & 7
	vJ = vI + oD + 1
	if uint32(fj) <= uint32(vJ) {
		bG = vH
		goto o
	}
	oE = 1
	Vk = int32(*(*uint16)(unsafe.Add(a, uint32(fk+vJ<<(uint(oE)%32)))))
	Vl = int32(*(*uint16)(unsafe.Add(a, uint32(fk+oD<<(uint(oE)%32)))))
	vK = Vk | Vl<<(uint(vI<<(uint(oE)%32)+2)%32)&196608
	goto dh
iM:
	if uint32(vx) < 4097 {
		goto iL
	}
	vy = 64
	goto iN
iO:
	vG = vF + vD
	if uint32(fj) <= uint32(vG) {
		bG = vB
		goto o
	}
	Vj = int32(*(*uint16)(unsafe.Add(a, uint32(fk+vG<<1))))
	vK = Vj
	goto dh
hQ:
	vL = Vg + bG<<2
	goto hR
hT:
	vN = base.B2i32(i3&1073741312 == 55296)
	goto hU
hV:
	Vn = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Vo = base.B2i32(10 < uint32(fl))
	if 10 < uint32(fl) {
		goto iP
	}
	oF = fl
iQ:
	if oF == 0 {
		goto A
	}
	dk = l0 + 116
	Vp = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 10 < uint32(fl) {
		goto iR
	}
	oG = dk
iS:
	vO = *(*int32)(unsafe.Add(a, uint32(oG)+4))
	if vO&1073741312 != 55296 {
		goto A
	}
	if oF != 1 {
		goto iT
	}
	Vq = *(*int32)(unsafe.Add(a, uint32(oG)))
	Vr = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(Vr)
	if 10 < uint32(fl) {
		goto iU
	}
	vP = 196
iV:
	*(*int32)(unsafe.Add(a, uint32(l0+vP))) = 0
	m.StepsLeft = b - 1
	Fn419(m, l0, Vq, vO)
	a = m.M
	b = m.StepsLeft
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Vs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if vQ == Vs {
		goto A
	}
	oH = l0 + 120
	vR = l0 + 196
	oI = vQ
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = oI + 1
	vS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Vt = *(*int32)(unsafe.Add(a, uint32(vS)+16))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(oI))))
	Vu = *(*int32)(unsafe.Add(a, uint32(vS)+4))
	Vv = int32(*(*uint16)(unsafe.Add(a, uint32(Vu+int32(uint32(i4)>>5)&6))))
	fm = *(*int32)(unsafe.Add(a, uint32(Vt+(i4&63+Vv)<<2)))
	if fm&1073741568 == 55552 {
		goto iX
	}
	vT = fm & 1073741312
	if vT == 55296 {
		goto iY
	}
	vU = 0
iZ:
	vV = vU | i4
	if vT != 55296 {
		goto i0
	}
	vW = vV
i1:
	m.StepsLeft = b - 1
	Fn419(m, l0, vW, fm)
	a = m.M
	b = m.StepsLeft
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Vw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if vX != Vw {
		oI = vX
		goto iW
	}
A:
	if vM == vv {
		fH = aa
		fI = ad
		goto z
	}
	v4 = oB
	i5 = vv - 3
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VC = int32(*(*uint16)(unsafe.Add(a, uint32(i5))))
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(i5+2))))
	ar = VC | VD<<16
	if ar == 1114112 {
		fH = aa
		fI = ad
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ar) <= 65535 {
		goto i3
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	VI = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	v5 = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	if uint32(ar) < uint32(v5) {
		goto i4
	}
	bH = fo - 2
q:
	if uint32(bH) < uint32(fo) {
		goto i5
	}
	wj = bx
i6:
	VO = *(*int32)(unsafe.Add(a, uint32(wj)))
	i6 = VO
i7:
	if i6&1073741312 == 55296 {
		goto i8
	}
	wk = 0
i9:
	m.StepsLeft = b - 1
	Fn442(m, l0, ar|wk, i6)
	a = m.M
	b = m.StepsLeft
	wl = 3
	wm = v4 + wl
	if wm != 0 {
		v4 = wm
		i5 = i5 - wl
		goto i2
	}
	fH = aa
	fI = ad
	goto z
iT:
	m.StepsLeft = b - 1
	Fn444(m, l0)
	a = m.M
	b = m.StepsLeft
	goto A
iP:
	oF = Vn
	goto iQ
iR:
	oG = Vp
	goto iS
iU:
	vP = 120
	goto iV
i0:
	fn = *(*int32)(unsafe.Add(a, uint32(vR)))
	Vx = base.B2i32(10 < uint32(fn))
	if 10 < uint32(fn) {
		goto ja
	}
	oJ = vR
jb:
	vY = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 10 < uint32(fn) {
		goto jc
	}
	vZ = 10
jd:
	if vY != vZ {
		goto je
	}
	m.StepsLeft = b - 1
	Fn258(m, dk)
	a = m.M
	b = m.StepsLeft
	Vz = *(*int32)(unsafe.Add(a, uint32(oH)))
	VA = *(*int32)(unsafe.Add(a, uint32(dk)))
	oK = oH
	v1 = Vz
	v2 = VA
jf:
	v3 = v2 + v1<<3
	*(*int32)(unsafe.Add(a, uint32(v3)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(v3))) = vV
	VB = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = VB + 1
	goto A
iX:
	vW = i4 | -16777216
	goto i1
iY:
	vU = fm << 24
	goto iZ
ja:
	oJ = oH
	goto jb
jc:
	vZ = fn
	goto jd
je:
	Vy = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 10 < uint32(fn) {
		goto jg
	}
	v0 = dk
jh:
	oK = oJ
	v1 = vY
	v2 = v0
	goto jf
jg:
	v0 = Vy
	goto jh
i3:
	VE = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	VF = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	VG = int32(*(*uint16)(unsafe.Add(a, uint32(VF+int32(uint32(ar)>>5)&524286))))
	VH = *(*int32)(unsafe.Add(a, uint32(VE+(VG+ar&63)<<2)))
	i6 = VH
	goto i7
di:
	bH = wi + ar&15
	goto q
ji:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i4:
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+44)))
	if VJ != 0 {
		goto jj
	}
	v6 = 1020
jk:
	v7 = v6 + int32(uint32(ar)>>14)
	fp = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uint32(fp) <= uint32(v7) {
		bH = fo - 1
		goto q
	}
	v8 = 1
	v9 = fo - v8
	fq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	VK = int32(*(*uint16)(unsafe.Add(a, uint32(fq+v7<<(uint(v8)%32)))))
	wa = VK + int32(uint32(ar)>>9)&31
	if uint32(fp) <= uint32(wa) {
		bH = v9
		goto q
	}
	oL = int32(uint32(ar) >> 4)
	wb = oL & 31
	wc = int32(*(*int16)(unsafe.Add(a, uint32(fq+wa<<1))))
	wd = wc & 65535
	if 0 <= wc {
		goto jl
	}
	wf = fo - 1
	oM = wd&32767 + (oL&24 | int32(uint32(wb)>>3))
	if uint32(fp) <= uint32(oM) {
		bH = wf
		goto q
	}
	wg = oL & 7
	wh = wg + oM + 1
	if uint32(fp) <= uint32(wh) {
		bH = wf
		goto q
	}
	oN = 1
	VM = int32(*(*uint16)(unsafe.Add(a, uint32(fq+wh<<(uint(oN)%32)))))
	VN = int32(*(*uint16)(unsafe.Add(a, uint32(fq+oM<<(uint(oN)%32)))))
	wi = VM | VN<<(uint(wg<<(uint(oN)%32)+2)%32)&196608
	goto di
jj:
	if uint32(v5) < 4097 {
		goto ji
	}
	v6 = 64
	goto jk
jl:
	we = wd + wb
	if uint32(fp) <= uint32(we) {
		bH = v9
		goto q
	}
	VL = int32(*(*uint16)(unsafe.Add(a, uint32(fq+we<<1))))
	wi = VL
	goto di
i5:
	wj = VI + bH<<2
	goto i6
i8:
	wk = i6 << 24
	goto i9
hW:
	wo = 8
	goto hX
hY:
	wq = dl
	goto hZ
h0:
	VQ = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dl) {
		goto jm
	}
	wr = d + 116
jn:
	if 7 < uint32(dl) {
		goto jo
	}
	ws = wn
jp:
	wF = wr
	wG = wp
	oP = ws
	goto ic
jm:
	wr = VQ
	goto jn
jo:
	ws = vw
	goto jp
F:
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = jb
	*(*int32)(unsafe.Add(a, uint32(bI))) = i8
	goto br
dj:
	wE = ft << 2
	if wE == 0 {
		jb = ja
		goto F
	}
	base.MemoryCopy(m, ja, wv, wE)
	jb = ja
	goto F
ib:
	wC = ft << 2
	if wC != 0 {
		goto jq
	}
jr:
	*(*int32)(unsafe.Add(a, uint32(bI))) = ft
	wD = oO << 2
	if base.B2i32(1073741823 < uint32(as))|base.B2i32(2147483645 <= uint32(wD)) == 0 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = wD
	*(*int32)(unsafe.Add(a, uint32(fr)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fr+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h1:
	i7 = VS
	goto h2
h3:
	fs = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(i7)) % 32))
	goto h4
h5:
	wu = wt
	goto h6
h8:
	oO = ww
	goto h9
ia:
	if as == i8 {
		goto br
	}
	if 1073741822 < uint32(fs) {
		goto bs
	}
	dm = i8 << 2
	if 2147483644 < uint32(dm) {
		goto bs
	}
	if uint32(as) < 8 {
		goto jt
	}
	if 1073741823 < uint32(as) {
		goto bs
	}
	if uint32(oO<<2) < 2147483645 {
		goto ju
	}
bs:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn193(m, 4, dm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	m.StepsLeft = b - 1
	wB = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if wB != 0 {
		ja = wB
		goto dj
	}
	goto G
ju:
	if dm == 0 {
		goto jw
	}
	m.StepsLeft = b - 1
	wA = Fn1064(m, i9, dm)
	a = m.M
	b = m.StepsLeft
	if wA == 0 {
		goto G
	}
	jb = wA
	goto F
jt:
	if dm == 0 {
		goto jv
	}
	m.StepsLeft = b - 1
	wx = Fn1061(m, dm)
	a = m.M
	b = m.StepsLeft
	if wx == 0 {
		goto G
	}
	ja = wx
	goto dj
jw:
	wy = 0
	m.StepsLeft = b - 1
	wz = Fn10868(m, 4, wy)
	a = m.M
	b = m.StepsLeft
	if wz == wy {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, i9)
	a = m.M
	b = m.StepsLeft
	jb = wz
	goto F
jq:
	base.MemoryCopy(m, wv, i9, wC)
	goto jr
js:
	m.StepsLeft = b - 1
	Fn1062(m, i9)
	a = m.M
	b = m.StepsLeft
	goto br
dk:
	bJ = wX + B&15
	goto n
jx:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hJ:
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+44)))
	if VX != 0 {
		goto jy
	}
	wL = 1020
jz:
	wM = wL + int32(uint32(B)>>14)
	fv = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(fv) <= uint32(wM) {
		bJ = fu - 1
		goto n
	}
	wN = 1
	wO = fu - wN
	fw = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	VY = int32(*(*uint16)(unsafe.Add(a, uint32(fw+wM<<(uint(wN)%32)))))
	wP = VY + int32(uint32(B)>>9)&31
	if uint32(fv) <= uint32(wP) {
		bJ = wO
		goto n
	}
	oQ = int32(uint32(B) >> 4)
	wQ = oQ & 31
	wR = int32(*(*int16)(unsafe.Add(a, uint32(fw+wP<<1))))
	wS = wR & 65535
	if 0 <= wR {
		goto jA
	}
	wU = fu - 1
	oR = wS&32767 + (oQ&24 | int32(uint32(wQ)>>3))
	if uint32(fv) <= uint32(oR) {
		bJ = wU
		goto n
	}
	wV = oQ & 7
	wW = wV + oR + 1
	if uint32(fv) <= uint32(wW) {
		bJ = wU
		goto n
	}
	oS = 1
	V0 = int32(*(*uint16)(unsafe.Add(a, uint32(fw+wW<<(uint(oS)%32)))))
	V1 = int32(*(*uint16)(unsafe.Add(a, uint32(fw+oR<<(uint(oS)%32)))))
	wX = V0 | V1<<(uint(wV<<(uint(oS)%32)+2)%32)&196608
	goto dk
jy:
	if uint32(wK) < 4097 {
		goto jx
	}
	wL = 64
	goto jz
jA:
	wT = wS + wQ
	if uint32(fv) <= uint32(wT) {
		bJ = wO
		goto n
	}
	VZ = int32(*(*uint16)(unsafe.Add(a, uint32(fw+wT<<1))))
	wX = VZ
	goto dk
hK:
	wY = VW + bJ<<2
	goto hL
hh:
	fx = 65533
	goto hi
hj:
	oV = oU
	w2 = oT + 2
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	V4 = *(*int32)(unsafe.Add(a, uint32(w3)+16))
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(oV))))
	V5 = *(*int32)(unsafe.Add(a, uint32(w3)+4))
	V6 = int32(*(*uint16)(unsafe.Add(a, uint32(V5+int32(uint32(jd)>>5)&2046))))
	w4 = *(*int32)(unsafe.Add(a, uint32(V4+(jd&63+V6)<<2)))
	if w4&1073741312 == 55296 {
		goto jC
	}
	w5 = 0
jD:
	if uint32(jd^-1058816) < 4293855232 {
		goto jE
	}
	w6 = jd
jF:
	w7 = d + 112
	dn = *(*int32)(unsafe.Add(a, uint32(d)+112))
	V7 = base.B2i32(7 < uint32(dn))
	if 7 < uint32(dn) {
		goto jG
	}
	w8 = 0
jH:
	w9 = *(*int32)(unsafe.Add(a, uint32(w7+w8)))
	if 7 < uint32(dn) {
		goto jI
	}
	xa = 7
jJ:
	if w9 != xa {
		goto jK
	}
	bK = d + 112
	V9 = m.G0
	fy = V9 - 16
	m.G0 = fy
	Wa = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	at = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 7 < uint32(at) {
		goto jL
	}
	je = at
jM:
	if je == -1 {
		goto dl
	}
	if je != 0 {
		goto jN
	}
	fz = 0
jO:
	if fz == -1 {
		goto dl
	}
	jf = fz + 1
	xd = 8
	if uint32(xd) <= uint32(at) {
		goto jP
	}
	xe = 0
jQ:
	fA = *(*int32)(unsafe.Add(a, uint32(bK+xe)))
	if uint32(jf) < uint32(fA) {
		goto jR
	}
	xf = d + 116
	jg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	xg = 7
	if uint32(at) <= uint32(xg) {
		goto jS
	}
	oW = at
jT:
	if 7 <= uint32(fz) {
		goto jU
	}
	if 8 <= uint32(at) {
		goto jV
	}
bt:
	m.G0 = fy + 16
	Wb = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Wc = *(*int32)(unsafe.Add(a, uint32(d)+116))
	xp = Wc
	xq = Wb
	oX = jc
jW:
	oY = 2
	*(*int32)(unsafe.Add(a, uint32(xp+xq<<(uint(oY)%32)))) = w5 | w6
	Wd = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = Wd + 1
	xr = w2 - oY
	if xr != 0 {
		oV = oV + oY
		w2 = xr
		goto jB
	}
	ab = fx
	goto b
jC:
	w5 = w4 << 24
	goto jD
jE:
	w6 = 65533
	goto jF
jG:
	w8 = 8
	goto jH
jI:
	xa = dn
	goto jJ
jK:
	V8 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dn) {
		goto jX
	}
	xb = w1
jY:
	if 7 < uint32(dn) {
		goto jZ
	}
	xc = w7
j0:
	xp = xb
	xq = w9
	oX = xc
	goto jW
jX:
	xb = V8
	goto jY
jZ:
	xc = jc
	goto j0
H:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ji
	*(*int32)(unsafe.Add(a, uint32(bK))) = jf
	goto bt
dm:
	xo = fA << 2
	if xo == 0 {
		ji = jh
		goto H
	}
	base.MemoryCopy(m, jh, xf, xo)
	ji = jh
	goto H
jV:
	xm = fA << 2
	if xm != 0 {
		goto j1
	}
j2:
	*(*int32)(unsafe.Add(a, uint32(bK))) = fA
	xn = oW << 2
	if base.B2i32(1073741823 < uint32(at))|base.B2i32(2147483645 <= uint32(xn)) == 0 {
		goto j3
	}
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = xn
	*(*int32)(unsafe.Add(a, uint32(fy)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fy+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jR:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jL:
	je = Wa
	goto jM
jN:
	fz = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(je)) % 32))
	goto jO
jP:
	xe = xd
	goto jQ
jS:
	oW = xg
	goto jT
jU:
	if at == jf {
		goto bt
	}
	if 1073741822 < uint32(fz) {
		goto bu
	}
	do = jf << 2
	if 2147483644 < uint32(do) {
		goto bu
	}
	if uint32(at) < 8 {
		goto j4
	}
	if 1073741823 < uint32(at) {
		goto bu
	}
	if uint32(oW<<2) < 2147483645 {
		goto j5
	}
bu:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn193(m, 4, do)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j6:
	m.StepsLeft = b - 1
	xl = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if xl != 0 {
		jh = xl
		goto dm
	}
	goto I
j5:
	if do == 0 {
		goto j7
	}
	m.StepsLeft = b - 1
	xk = Fn1064(m, jg, do)
	a = m.M
	b = m.StepsLeft
	if xk == 0 {
		goto I
	}
	ji = xk
	goto H
j4:
	if do == 0 {
		goto j6
	}
	m.StepsLeft = b - 1
	xh = Fn1061(m, do)
	a = m.M
	b = m.StepsLeft
	if xh == 0 {
		goto I
	}
	jh = xh
	goto dm
j7:
	xi = 0
	m.StepsLeft = b - 1
	xj = Fn10868(m, 4, xi)
	a = m.M
	b = m.StepsLeft
	if xj == xi {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	ji = xj
	goto H
j1:
	base.MemoryCopy(m, xf, jg, xm)
	goto j2
j3:
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	goto bt
hl:
	jl = 65533
	goto hm
hn:
	xu = base.B2i32(o0&1073741312 == 55296)
	goto ho
hp:
	Wh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Wi = base.B2i32(10 < uint32(fB))
	if 10 < uint32(fB) {
		goto j8
	}
	o1 = fB
j9:
	if o1 == 0 {
		goto B
	}
	dp = l0 + 116
	Wj = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 10 < uint32(fB) {
		goto ka
	}
	o2 = dp
kb:
	xv = *(*int32)(unsafe.Add(a, uint32(o2)+4))
	if xv&1073741312 != 55296 {
		goto B
	}
	if o1 != 1 {
		goto kc
	}
	Wk = *(*int32)(unsafe.Add(a, uint32(o2)))
	Wl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(Wl)
	if 10 < uint32(fB) {
		goto kd
	}
	xw = 196
ke:
	*(*int32)(unsafe.Add(a, uint32(l0+xw))) = 0
	m.StepsLeft = b - 1
	Fn419(m, l0, Wk, xv)
	a = m.M
	b = m.StepsLeft
	xx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Wm = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if xx == Wm {
		goto B
	}
	o3 = l0 + 120
	xy = l0 + 196
	o4 = xx
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = o4 + 1
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Wn = *(*int32)(unsafe.Add(a, uint32(xz)+16))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(o4))))
	Wo = *(*int32)(unsafe.Add(a, uint32(xz)+4))
	Wp = int32(*(*uint16)(unsafe.Add(a, uint32(Wo+int32(uint32(jm)>>5)&6))))
	fC = *(*int32)(unsafe.Add(a, uint32(Wn+(jm&63+Wp)<<2)))
	if fC&1073741568 == 55552 {
		goto kg
	}
	xA = fC & 1073741312
	if xA == 55296 {
		goto kh
	}
	xB = 0
ki:
	xC = xB | jm
	if xA != 55296 {
		goto kj
	}
	xD = xC
kk:
	m.StepsLeft = b - 1
	Fn419(m, l0, xD, fC)
	a = m.M
	b = m.StepsLeft
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Wq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if xE != Wq {
		o4 = xE
		goto kf
	}
B:
	if jj == xs {
		fH = jl
		fI = fx
		goto z
	}
	o7 = xs
	xL = oZ
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Ww = *(*int32)(unsafe.Add(a, uint32(xM)+16))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(o7))))
	Wx = *(*int32)(unsafe.Add(a, uint32(xM)+4))
	Wy = int32(*(*uint16)(unsafe.Add(a, uint32(Wx+int32(uint32(jn)>>5)&2046))))
	o8 = *(*int32)(unsafe.Add(a, uint32(Ww+(jn&63+Wy)<<2)))
	if o8&1073741312 == 55296 {
		goto km
	}
	xN = 0
kn:
	if uint32(jn^-1058816) < 4293855232 {
		goto ko
	}
	xO = jn
kp:
	m.StepsLeft = b - 1
	Fn442(m, l0, xN|xO, o8)
	a = m.M
	b = m.StepsLeft
	xP = 2
	xQ = xL + xP
	if xQ != 0 {
		o7 = o7 - xP
		xL = xQ
		goto kl
	}
	fH = jl
	fI = fx
	goto z
kc:
	m.StepsLeft = b - 1
	Fn444(m, l0)
	a = m.M
	b = m.StepsLeft
	goto B
j8:
	o1 = Wh
	goto j9
ka:
	o2 = Wj
	goto kb
kd:
	xw = 120
	goto ke
kj:
	fD = *(*int32)(unsafe.Add(a, uint32(xy)))
	Wr = base.B2i32(10 < uint32(fD))
	if 10 < uint32(fD) {
		goto kq
	}
	o5 = xy
kr:
	xF = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 10 < uint32(fD) {
		goto ks
	}
	xG = 10
kt:
	if xF != xG {
		goto ku
	}
	m.StepsLeft = b - 1
	Fn258(m, dp)
	a = m.M
	b = m.StepsLeft
	Wt = *(*int32)(unsafe.Add(a, uint32(o3)))
	Wu = *(*int32)(unsafe.Add(a, uint32(dp)))
	o6 = o3
	xI = Wt
	xJ = Wu
kv:
	xK = xJ + xI<<3
	*(*int32)(unsafe.Add(a, uint32(xK)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(xK))) = xC
	Wv = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = Wv + 1
	goto B
kg:
	xD = jm | -16777216
	goto kk
kh:
	xB = fC << 24
	goto ki
kq:
	o5 = o3
	goto kr
ks:
	xG = fD
	goto kt
ku:
	Ws = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 10 < uint32(fD) {
		goto kw
	}
	xH = dp
kx:
	o6 = o5
	xI = xF
	xJ = xH
	goto kv
kw:
	xH = Ws
	goto kx
km:
	xN = o8 << 24
	goto kn
ko:
	xO = 65533
	goto kp
hq:
	xS = 8
	goto hr
hs:
	xU = dq
	goto ht
hu:
	WA = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dq) {
		goto ky
	}
	xV = w1
kz:
	if 7 < uint32(dq) {
		goto kA
	}
	xW = xR
kB:
	x9 = xT
	ya = xV
	pa = xW
	goto hG
ky:
	xV = WA
	goto kz
kA:
	xW = jc
	goto kB
J:
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = js
	*(*int32)(unsafe.Add(a, uint32(bL))) = jp
	goto bp
dn:
	x8 = fG << 2
	if x8 == 0 {
		js = jr
		goto J
	}
	base.MemoryCopy(m, jr, xZ, x8)
	js = jr
	goto J
hF:
	x6 = fG << 2
	if x6 != 0 {
		goto kC
	}
kD:
	*(*int32)(unsafe.Add(a, uint32(bL))) = fG
	x7 = o9 << 2
	if base.B2i32(1073741823 < uint32(au))|base.B2i32(2147483645 <= uint32(x7)) == 0 {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = x7
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fE+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	jo = WC
	goto hw
hx:
	fF = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jo)) % 32))
	goto hy
hz:
	xY = xX
	goto hA
hC:
	o9 = x0
	goto hD
hE:
	if au == jp {
		goto bp
	}
	if 1073741822 < uint32(fF) {
		goto bv
	}
	dr = jp << 2
	if 2147483644 < uint32(dr) {
		goto bv
	}
	if uint32(au) < 8 {
		goto kF
	}
	if 1073741823 < uint32(au) {
		goto bv
	}
	if uint32(o9<<2) < 2147483645 {
		goto kG
	}
bv:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn193(m, 4, dr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kH:
	m.StepsLeft = b - 1
	x5 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if x5 != 0 {
		jr = x5
		goto dn
	}
	goto K
kG:
	if dr == 0 {
		goto kI
	}
	m.StepsLeft = b - 1
	x4 = Fn1064(m, jq, dr)
	a = m.M
	b = m.StepsLeft
	if x4 == 0 {
		goto K
	}
	js = x4
	goto J
kF:
	if dr == 0 {
		goto kH
	}
	m.StepsLeft = b - 1
	x1 = Fn1061(m, dr)
	a = m.M
	b = m.StepsLeft
	if x1 == 0 {
		goto K
	}
	jr = x1
	goto dn
kI:
	x2 = 0
	m.StepsLeft = b - 1
	x3 = Fn10868(m, 4, x2)
	a = m.M
	b = m.StepsLeft
	if x3 == x2 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, jq)
	a = m.M
	b = m.StepsLeft
	js = x3
	goto J
kC:
	base.MemoryCopy(m, xZ, jq, x6)
	goto kD
kE:
	m.StepsLeft = b - 1
	Fn1062(m, jq)
	a = m.M
	b = m.StepsLeft
	goto bp
gS:
	WI = *(*int32)(unsafe.Add(a, uint32(by)+16))
	WJ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	WK = int32(*(*uint16)(unsafe.Add(a, uint32(WJ+int32(uint32(av)>>5)&524286))))
	WL = *(*int32)(unsafe.Add(a, uint32(WI+(WK+av&63)<<2)))
	pe = WL
	goto gW
do:
	bM = yr + av&15
	goto m
kJ:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	WN = int32(*(*uint8)(unsafe.Add(a, uint32(by)+44)))
	if WN != 0 {
		goto kK
	}
	yf = 1020
kL:
	yg = yf + int32(uint32(av)>>14)
	fK = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if uint32(fK) <= uint32(yg) {
		bM = fJ - 1
		goto m
	}
	yh = 1
	yi = fJ - yh
	fL = *(*int32)(unsafe.Add(a, uint32(by)+4))
	WO = int32(*(*uint16)(unsafe.Add(a, uint32(fL+yg<<(uint(yh)%32)))))
	yj = WO + int32(uint32(av)>>9)&31
	if uint32(fK) <= uint32(yj) {
		bM = yi
		goto m
	}
	pb = int32(uint32(av) >> 4)
	yk = pb & 31
	yl = int32(*(*int16)(unsafe.Add(a, uint32(fL+yj<<1))))
	ym = yl & 65535
	if 0 <= yl {
		goto kM
	}
	yo = fJ - 1
	pc = ym&32767 + (pb&24 | int32(uint32(yk)>>3))
	if uint32(fK) <= uint32(pc) {
		bM = yo
		goto m
	}
	yp = pb & 7
	yq = yp + pc + 1
	if uint32(fK) <= uint32(yq) {
		bM = yo
		goto m
	}
	pd = 1
	WQ = int32(*(*uint16)(unsafe.Add(a, uint32(fL+yq<<(uint(pd)%32)))))
	WR = int32(*(*uint16)(unsafe.Add(a, uint32(fL+pc<<(uint(pd)%32)))))
	yr = WQ | WR<<(uint(yp<<(uint(pd)%32)+2)%32)&196608
	goto do
kK:
	if uint32(ye) < 4097 {
		goto kJ
	}
	yf = 64
	goto kL
kM:
	yn = ym + yk
	if uint32(fK) <= uint32(yn) {
		bM = yi
		goto m
	}
	WP = int32(*(*uint16)(unsafe.Add(a, uint32(fL+yn<<1))))
	yr = WP
	goto do
gU:
	ys = WM + bM<<2
	goto gV
gX:
	yt = pe << 24
	goto gY
gZ:
	yv = 8
	goto g0
g1:
	yx = ds
	goto g2
g3:
	WU = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(ds) {
		goto kN
	}
	yy = d + 116
kO:
	if 7 < uint32(ds) {
		goto kP
	}
	yz = yu
kQ:
	yM = yy
	yN = yw
	pg = yz
	goto hf
kN:
	yy = WU
	goto kO
kP:
	yz = yc
	goto kQ
L:
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(bN))) = jw
	goto bo
dp:
	yL = fO << 2
	if yL == 0 {
		jz = jy
		goto L
	}
	base.MemoryCopy(m, jy, yC, yL)
	jz = jy
	goto L
he:
	yJ = fO << 2
	if yJ != 0 {
		goto kR
	}
kS:
	*(*int32)(unsafe.Add(a, uint32(bN))) = fO
	yK = pf << 2
	if base.B2i32(1073741823 < uint32(aw))|base.B2i32(2147483645 <= uint32(yK)) == 0 {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = yK
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, fM+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	jv = WW
	goto g5
g6:
	fN = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jv)) % 32))
	goto g7
g8:
	yB = yA
	goto g9
hb:
	pf = yD
	goto hc
hd:
	if aw == jw {
		goto bo
	}
	if 1073741822 < uint32(fN) {
		goto bw
	}
	dt = jw << 2
	if 2147483644 < uint32(dt) {
		goto bw
	}
	if uint32(aw) < 8 {
		goto kU
	}
	if 1073741823 < uint32(aw) {
		goto bw
	}
	if uint32(pf<<2) < 2147483645 {
		goto kV
	}
bw:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn193(m, 4, dt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kW:
	m.StepsLeft = b - 1
	yI = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if yI != 0 {
		jy = yI
		goto dp
	}
	goto M
kV:
	if dt == 0 {
		goto kX
	}
	m.StepsLeft = b - 1
	yH = Fn1064(m, jx, dt)
	a = m.M
	b = m.StepsLeft
	if yH == 0 {
		goto M
	}
	jz = yH
	goto L
kU:
	if dt == 0 {
		goto kW
	}
	m.StepsLeft = b - 1
	yE = Fn1061(m, dt)
	a = m.M
	b = m.StepsLeft
	if yE == 0 {
		goto M
	}
	jy = yE
	goto dp
kX:
	yF = 0
	m.StepsLeft = b - 1
	yG = Fn10868(m, 4, yF)
	a = m.M
	b = m.StepsLeft
	if yG == yF {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, jx)
	a = m.M
	b = m.StepsLeft
	jz = yG
	goto L
kR:
	base.MemoryCopy(m, yC, jx, yJ)
	goto kS
kT:
	m.StepsLeft = b - 1
	Fn1062(m, jx)
	a = m.M
	b = m.StepsLeft
	goto bo
dq:
	bO = y3 + cK&15
	goto l
kY:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	W5 = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+44)))
	if W5 != 0 {
		goto kZ
	}
	yR = 1020
k0:
	yS = yR + int32(uint32(cK)>>14)
	fQ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if uint32(fQ) <= uint32(yS) {
		bO = fP - 1
		goto l
	}
	yT = 1
	yU = fP - yT
	fR = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	W6 = int32(*(*uint16)(unsafe.Add(a, uint32(fR+yS<<(uint(yT)%32)))))
	yV = W6 + int32(uint32(cK)>>9)&31
	if uint32(fQ) <= uint32(yV) {
		bO = yU
		goto l
	}
	ph = int32(uint32(cK) >> 4)
	yW = ph & 31
	yX = int32(*(*int16)(unsafe.Add(a, uint32(fR+yV<<1))))
	yY = yX & 65535
	if 0 <= yX {
		goto k1
	}
	y0 = fP - 1
	pi = yY&32767 + (ph&24 | int32(uint32(yW)>>3))
	if uint32(fQ) <= uint32(pi) {
		bO = y0
		goto l
	}
	y1 = ph & 7
	y2 = y1 + pi + 1
	if uint32(fQ) <= uint32(y2) {
		bO = y0
		goto l
	}
	pj = 1
	W8 = int32(*(*uint16)(unsafe.Add(a, uint32(fR+y2<<(uint(pj)%32)))))
	W9 = int32(*(*uint16)(unsafe.Add(a, uint32(fR+pi<<(uint(pj)%32)))))
	y3 = W8 | W9<<(uint(y1<<(uint(pj)%32)+2)%32)&196608
	goto dq
kZ:
	if uint32(yQ) < 4097 {
		goto kY
	}
	yR = 64
	goto k0
k1:
	yZ = yY + yW
	if uint32(fQ) <= uint32(yZ) {
		bO = yU
		goto l
	}
	W7 = int32(*(*uint16)(unsafe.Add(a, uint32(fR+yZ<<1))))
	y3 = W7
	goto dq
gO:
	y4 = W4 + bO<<2
	goto gP
gL:
	Xb = *(*int32)(unsafe.Add(a, uint32(jA)+52))
	Xc = *(*int32)(unsafe.Add(a, uint32(jA)+40))
	Xd = int32(*(*uint16)(unsafe.Add(a, uint32(Xc+int32(uint32(cM)>>5)&134217726))))
	Xe = *(*int32)(unsafe.Add(a, uint32(Xb+(Xd+cM&63)<<2)))
	y5 = Xe
	goto gM
gs:
	Xg = *(*int32)(unsafe.Add(a, uint32(D)+52))
	y6 = aq & 63
	y7 = int32(uint32(ac)>>6) << 1
	Xh = *(*int32)(unsafe.Add(a, uint32(D)+40))
	Xi = int32(*(*uint16)(unsafe.Add(a, uint32(y7+Xh))))
	y8 = *(*int32)(unsafe.Add(a, uint32(Xg+(y6+Xi)<<2)))
	if y8 != 192 {
		ae = y8
		du = D
		goto bn
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Xj = *(*int32)(unsafe.Add(a, uint32(pl)+52))
	Xk = *(*int32)(unsafe.Add(a, uint32(pl)+40))
	Xl = int32(*(*uint16)(unsafe.Add(a, uint32(Xk+y7))))
	Xm = *(*int32)(unsafe.Add(a, uint32(Xj+(y6+Xl)<<2)))
	ae = Xm
	du = pl
	goto bn
dr:
	bP = zm + ac&15
	goto j
k2:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	Xo = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+44)))
	if Xo != 0 {
		goto k3
	}
	za = 1020
k4:
	zb = za + int32(uint32(ac)>>14)
	fT = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if uint32(fT) <= uint32(zb) {
		bP = fS - 1
		goto j
	}
	zc = 1
	zd = fS - zc
	fU = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	Xp = int32(*(*uint16)(unsafe.Add(a, uint32(fU+zb<<(uint(zc)%32)))))
	ze = Xp + int32(uint32(ac)>>9)&31
	if uint32(fT) <= uint32(ze) {
		bP = zd
		goto j
	}
	pm = int32(uint32(ac) >> 4)
	zf = pm & 31
	zg = int32(*(*int16)(unsafe.Add(a, uint32(fU+ze<<1))))
	zh = zg & 65535
	if 0 <= zg {
		goto k5
	}
	zj = fS - 1
	pn = zh&32767 + (pm&24 | int32(uint32(zf)>>3))
	if uint32(fT) <= uint32(pn) {
		bP = zj
		goto j
	}
	zk = pm & 7
	zl = zk + pn + 1
	if uint32(fT) <= uint32(zl) {
		bP = zj
		goto j
	}
	po = 1
	Xr = int32(*(*uint16)(unsafe.Add(a, uint32(fU+zl<<(uint(po)%32)))))
	Xs = int32(*(*uint16)(unsafe.Add(a, uint32(fU+pn<<(uint(po)%32)))))
	zm = Xr | Xs<<(uint(zk<<(uint(po)%32)+2)%32)&196608
	goto dr
k3:
	if uint32(y9) < 4097 {
		goto k2
	}
	za = 64
	goto k4
k5:
	zi = zh + zf
	if uint32(fT) <= uint32(zi) {
		bP = zd
		goto j
	}
	Xq = int32(*(*uint16)(unsafe.Add(a, uint32(fU+zi<<1))))
	zm = Xq
	goto dr
gu:
	zn = Xn + bP<<2
	goto gv
ds:
	bQ = zD + ac&15
	goto k
k6:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	Xu = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+44)))
	if Xu != 0 {
		goto k7
	}
	zr = 1020
k8:
	zs = zr + int32(uint32(ac)>>14)
	fW = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if uint32(fW) <= uint32(zs) {
		bQ = fV - 1
		goto k
	}
	zt = 1
	zu = fV - zt
	fX = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	Xv = int32(*(*uint16)(unsafe.Add(a, uint32(fX+zs<<(uint(zt)%32)))))
	zv = Xv + int32(uint32(ac)>>9)&31
	if uint32(fW) <= uint32(zv) {
		bQ = zu
		goto k
	}
	pp = int32(uint32(ac) >> 4)
	zw = pp & 31
	zx = int32(*(*int16)(unsafe.Add(a, uint32(fX+zv<<1))))
	zy = zx & 65535
	if 0 <= zx {
		goto k9
	}
	zA = fV - 1
	pq = zy&32767 + (pp&24 | int32(uint32(zw)>>3))
	if uint32(fW) <= uint32(pq) {
		bQ = zA
		goto k
	}
	zB = pp & 7
	zC = zB + pq + 1
	if uint32(fW) <= uint32(zC) {
		bQ = zA
		goto k
	}
	pr = 1
	Xx = int32(*(*uint16)(unsafe.Add(a, uint32(fX+zC<<(uint(pr)%32)))))
	Xy = int32(*(*uint16)(unsafe.Add(a, uint32(fX+pq<<(uint(pr)%32)))))
	zD = Xx | Xy<<(uint(zB<<(uint(pr)%32)+2)%32)&196608
	goto ds
k7:
	if uint32(zq) < 4097 {
		goto k6
	}
	zr = 64
	goto k8
k9:
	zz = zy + zw
	if uint32(fW) <= uint32(zz) {
		bQ = zu
		goto k
	}
	Xw = int32(*(*uint16)(unsafe.Add(a, uint32(fX+zz<<1))))
	zD = Xw
	goto ds
gx:
	zE = Xt + bQ<<2
	goto gy
h:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dv | -16777216
	bU = ae
	bV = ac
	bW = du
	goto f
gz:
	zF = XA
	goto gA
gB:
	XC = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(jB) {
		goto la
	}
	zG = l0 + 116
lb:
	XD = *(*int32)(unsafe.Add(a, uint32(zG)+4))
	if XD&1073741312 == 55296 {
		goto h
	}
	goto gC
la:
	zG = XC
	goto lb
lc:
	if ae&527 != 521 {
		goto h
	}
	zR = 1
	zS = -195323
	zT = *(*int32)(unsafe.Add(a, uint32(du)+28))
	pt = int32(uint32(ae) >> 13)
	if uint32(zT) < uint32(pt) {
		cP = zS
		pv = zR
		pw = 0
		goto dt
	}
	zU = zT - pt
	if uint32(zU) < 2 {
		cP = zS
		pv = zR
		pw = 0
		goto dt
	}
	XL = *(*int32)(unsafe.Add(a, uint32(du)+24))
	pu = XL + pt<<1
	XM = int32(*(*uint16)(unsafe.Add(a, uint32(pu))))
	XN = int32(*(*uint16)(unsafe.Add(a, uint32(pu)+2)))
	cP = XM<<16 | XN
	pv = pu + 4
	pw = zU - 2
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = pw
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = pv
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = zV
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = 1
	zW = d + 88
	zX = d + 144
	XO = m.G0
	cQ = XO - 16
	m.G0 = cQ
	if 65536 <= uint32(dv) {
		goto ld
	}
	zY = dv
le:
	m.StepsLeft = b - 1
	Fn412(m, cQ, zX, zY)
	a = m.M
	b = m.StepsLeft
	XQ = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	XR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	zZ = XR
	z0 = XQ
lf:
	*(*int32)(unsafe.Add(a, uint32(zW)+4)) = z0
	*(*int32)(unsafe.Add(a, uint32(zW))) = zZ
	m.G0 = cQ + 16
	ax = *(*int32)(unsafe.Add(a, uint32(d)+92))
	XS = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch XS - 2 {
	case 0:
		goto lg
	case 1:
		goto lh
	default:
	}
	z1 = cP & 255
	if uint32(z1) < 192 {
		goto li
	}
	switch z1 - 193 {
	case 0, 10:
		goto lj
	default:
		goto h
	}
lk:
	T8 = (base.I64_extend_i32_u(ae)-base.I64_extend_i32_u(ae&255))<<32 | 83887360
	goto gE
gD:
	switch zI - 193 {
	case 0, 10:
		goto lk
	default:
		goto lc
	}
gF:
	zK = 4
	goto gG
gH:
	zM = dw
	goto gI
gJ:
	if 6 < uint32(dw) {
		goto ll
	}
	zN = l0 + 80
lm:
	XH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 6 < uint32(dw) {
		goto ln
	}
	zO = i
lo:
	ps = zN
	zP = zL
	zQ = zO
	goto gK
ll:
	zN = zJ
	goto lm
ln:
	zO = XH
	goto lo
ld:
	m.StepsLeft = b - 1
	Fn412(m, cQ+8, zX, int32(uint32(dv)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	XP = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	switch XP - 1 {
	case 0, 2:
	default:
		zZ = 0
		z0 = zV
		goto lf
	}
	zY = dv&1023 | -9216
	goto le
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65535
	N = d
	V = iT
	goto a
lh:
	if ae&2048 != 0 {
		goto h
	}
	Ab = ax & 255
	if 192 <= uint32(Ab) {
		goto lp
	}
	Uc = base.I64_extend_i32_u(ax)
	iT = base.I64_extend_i32_u(ax<<8&65280) | (Uc<<32|Uc<<16)&-281470698520576
	goto C
du:
	z3 = l0 + 36
	dx = *(*int32)(unsafe.Add(a, uint32(i)+48))
	XT = base.B2i32(6 < uint32(dx))
	if 6 < uint32(dx) {
		goto lq
	}
	z4 = 48
lr:
	z5 = *(*int32)(unsafe.Add(a, uint32(i+z4)))
	if 6 < uint32(dx) {
		goto ls
	}
	z6 = 6
lt:
	if z5 != z6 {
		goto lu
	}
	m.StepsLeft = b - 1
	Fn398(m, i)
	a = m.M
	b = m.StepsLeft
	XV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	XW = *(*int32)(unsafe.Add(a, uint32(i)))
	px = z3
	z9 = XV
	Aa = XW
lv:
	*(*int64)(unsafe.Add(a, uint32(Aa+z9<<3))) = T6<<16 | 1280
	XX = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(px))) = XX + 1
	iT = Ub
	goto C
li:
	Ua = base.I64_extend_i32_u(cP)
	Ub = base.I64_extend_i32_u(cP<<8&65280) | (Ua<<32|Ua<<16)&-281470698520576
	goto du
lg:
	z2 = ax & 255
	if 192 <= uint32(z2) {
		goto lw
	}
	T9 = base.I64_extend_i32_u(ax)
	iT = base.I64_extend_i32_u(ax<<8&65280) | (T9<<32|T9<<16)&-281470698520576
	goto C
lj:
	Ub = (base.I64_extend_i32_u(cP)-base.I64_extend_i32_u(cP&255))<<32 | 83887360
	goto du
lx:
	iT = (base.I64_extend_i32_u(ax)-base.I64_extend_i32_u(ax&255))<<32 | 83887360
	goto C
lw:
	switch z2 - 193 {
	case 0, 10:
		goto lx
	default:
		goto h
	}
lq:
	z4 = 4
	goto lr
ls:
	z6 = dx
	goto lt
lu:
	if 6 < uint32(dx) {
		goto ly
	}
	z7 = l0 + 80
lz:
	XU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 6 < uint32(dx) {
		goto lA
	}
	z8 = i
lB:
	px = z7
	z9 = z5
	Aa = z8
	goto lv
ly:
	z7 = z3
	goto lz
lA:
	z8 = XU
	goto lB
lC:
	iT = (base.I64_extend_i32_u(ax)-base.I64_extend_i32_u(ax&255))<<32 | 83887360
	goto C
lp:
	switch Ab - 193 {
	case 0, 10:
		goto lC
	default:
		goto h
	}
gn:
	Uj = base.I64_extend_i32_u(cT)
	N = d
	V = base.I64_extend_i32_u(cT<<8&65280) | (Uj<<32|Uj<<16)&-281470698520576
	goto a
c8:
	Yy = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cU = *(*int32)(unsafe.Add(a, uint32(Yy+pG<<2)+388))
	AT = cU & 255
	if 192 <= uint32(AT) {
		goto lD
	}
	Ug = base.I64_extend_i32_u(cU)
	og = base.I64_extend_i32_u(cU<<8&65280) | (Ug<<32|Ug<<16)&-281470698520576
bx:
	f2 = *(*int32)(unsafe.Add(a, uint32(os)))
	Yz = base.B2i32(6 < uint32(f2))
	if 6 < uint32(f2) {
		goto lE
	}
	pI = os
lF:
	AU = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 6 < uint32(f2) {
		goto lG
	}
	AV = 6
lH:
	if AU != AV {
		goto lI
	}
	YB = m.G0
	f3 = YB - 16
	m.G0 = f3
	pJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if 6 < uint32(ay) {
		goto lJ
	}
	dA = ay
lK:
	if dA == -1 {
		goto dv
	}
	if dA != 0 {
		goto lL
	}
	f4 = 0
lM:
	if f4 == -1 {
		goto dv
	}
	jH = f4 + 1
	if uint32(jH) < uint32(dA) {
		goto lN
	}
	jI = *(*int32)(unsafe.Add(a, uint32(i)))
	AX = 6
	if uint32(ay) <= uint32(AX) {
		goto lO
	}
	pK = ay
lP:
	if 6 <= uint32(f4) {
		goto lQ
	}
	if 7 <= uint32(ay) {
		goto lR
	}
by:
	m.G0 = f3 + 16
	YC = *(*int32)(unsafe.Add(a, uint32(iY)))
	YD = *(*int32)(unsafe.Add(a, uint32(i)))
	pL = iY
	A6 = YC
	A7 = YD
lS:
	*(*int64)(unsafe.Add(a, uint32(A7+A6<<3))) = og
	YE = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = YE + 1
	if jE != 0 {
		goto lT
	}
lU:
	YL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(YL+pF<<2)))
	Bh = cW & 255
	if 192 <= uint32(Bh) {
		goto lV
	}
	Ui = base.I64_extend_i32_u(cW)
	N = d
	V = base.I64_extend_i32_u(cW<<8&65280) | (Ui<<32|Ui<<16)&-281470698520576
	goto a
gf:
	Yn = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(Yn+pG<<2)+388))
	AA = cS & 255
	if 192 <= uint32(AA) {
		goto lW
	}
	Uf = base.I64_extend_i32_u(cS)
	of = base.I64_extend_i32_u(cS<<8&65280) | (Uf<<32|Uf<<16)&-281470698520576
bz:
	AB = l0 + 36
	dy = *(*int32)(unsafe.Add(a, uint32(i)+48))
	Yo = base.B2i32(6 < uint32(dy))
	if 6 < uint32(dy) {
		goto lX
	}
	AC = 48
lY:
	AD = *(*int32)(unsafe.Add(a, uint32(i+AC)))
	if 6 < uint32(dy) {
		goto lZ
	}
	AE = 6
l0:
	if AD != AE {
		goto l1
	}
	m.StepsLeft = b - 1
	Fn398(m, i)
	a = m.M
	b = m.StepsLeft
	Yq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Yr = *(*int32)(unsafe.Add(a, uint32(i)))
	pH = AB
	AH = Yq
	AI = Yr
l2:
	*(*int64)(unsafe.Add(a, uint32(AI+AH<<3))) = of
	Ys = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = Ys + 1
	AJ = jE + 4519
	goto gg
dw:
	Ym = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Ym
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	N = d
	V = Ue
	goto a
l3:
	Ue = (base.I64_extend_i32_u(bS)-base.I64_extend_i32_u(bS&255))<<32 | 83887360
	goto dw
l4:
	Ud = base.I64_extend_i32_u(bS)
	Ue = base.I64_extend_i32_u(bS<<8&65280) | (Ud<<32|Ud<<16)&-281470698520576
	goto dw
ga:
	if uint32(aq&63488^-1058816) < 4293855232 {
		goto l5
	}
	Q = aq & 65535
l6:
	if uint32(Q) <= 4095 {
		goto l7
	}
	cR = D + 36
	fY = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	X2 = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	Ac = *(*int32)(unsafe.Add(a, uint32(cR)+28))
	if uint32(Q) < uint32(Ac) {
		goto l8
	}
	bR = fY - 2
r:
	if uint32(bR) < uint32(fY) {
		goto l9
	}
	Aq = cR
ma:
	X8 = *(*int32)(unsafe.Add(a, uint32(Aq)))
	pC = X8
mb:
	if pC == 192 {
		goto mc
	}
	bS = pC
	pD = D
md:
	Ye = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Yf = base.B2i32(10 < uint32(jD))
	if 10 < uint32(jD) {
		goto me
	}
	As = jD
mf:
	if As != 0 {
		goto mg
	}
mh:
	Au = bS & 255
	if uint32(Au) < 192 {
		goto l4
	}
	switch Au - 193 {
	case 0, 10:
		goto l3
	default:
		bU = bS
		bV = Q
		bW = pD
		goto f
	}
l5:
	Q = 65533
	goto l6
l7:
	XY = *(*int32)(unsafe.Add(a, uint32(D)+52))
	XZ = *(*int32)(unsafe.Add(a, uint32(D)+40))
	X0 = int32(*(*uint16)(unsafe.Add(a, uint32(XZ+int32(uint32(Q)>>5)&2046))))
	X1 = *(*int32)(unsafe.Add(a, uint32(XY+(X0+Q&63)<<2)))
	pC = X1
	goto mb
dx:
	bR = Ap + Q&15
	goto r
mi:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l8:
	X3 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+44)))
	if X3 != 0 {
		goto mj
	}
	Ad = 1020
mk:
	Ae = Ad + int32(uint32(Q)>>14)
	fZ = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if uint32(fZ) <= uint32(Ae) {
		bR = fY - 1
		goto r
	}
	Af = 1
	Ag = fY - Af
	f0 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	X4 = int32(*(*uint16)(unsafe.Add(a, uint32(f0+Ae<<(uint(Af)%32)))))
	Ah = X4 + int32(uint32(Q)>>9)&31
	if uint32(fZ) <= uint32(Ah) {
		bR = Ag
		goto r
	}
	pz = int32(uint32(Q) >> 4)
	Ai = pz & 31
	Aj = int32(*(*int16)(unsafe.Add(a, uint32(f0+Ah<<1))))
	Ak = Aj & 65535
	if 0 <= Aj {
		goto ml
	}
	Am = fY - 1
	pA = Ak&32767 + (pz&24 | int32(uint32(Ai)>>3))
	if uint32(fZ) <= uint32(pA) {
		bR = Am
		goto r
	}
	An = pz & 7
	Ao = An + pA + 1
	if uint32(fZ) <= uint32(Ao) {
		bR = Am
		goto r
	}
	pB = 1
	X6 = int32(*(*uint16)(unsafe.Add(a, uint32(f0+Ao<<(uint(pB)%32)))))
	X7 = int32(*(*uint16)(unsafe.Add(a, uint32(f0+pA<<(uint(pB)%32)))))
	Ap = X6 | X7<<(uint(An<<(uint(pB)%32)+2)%32)&196608
	goto dx
mj:
	if uint32(Ac) < 4097 {
		goto mi
	}
	Ad = 64
	goto mk
ml:
	Al = Ak + Ai
	if uint32(fZ) <= uint32(Al) {
		bR = Ag
		goto r
	}
	X5 = int32(*(*uint16)(unsafe.Add(a, uint32(f0+Al<<1))))
	Ap = X5
	goto dx
l9:
	Aq = X2 + bR<<2
	goto ma
mc:
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(Q) <= 4095 {
		goto mm
	}
	m.StepsLeft = b - 1
	Yd = Fn256(m, jC+36, Q)
	a = m.M
	b = m.StepsLeft
	Ar = Yd
mn:
	bS = Ar
	pD = jC
	goto md
mm:
	X9 = *(*int32)(unsafe.Add(a, uint32(jC)+52))
	Ya = *(*int32)(unsafe.Add(a, uint32(jC)+40))
	Yb = int32(*(*uint16)(unsafe.Add(a, uint32(Ya+int32(uint32(Q)>>5)&134217726))))
	Yc = *(*int32)(unsafe.Add(a, uint32(X9+(Yb+Q&63)<<2)))
	Ar = Yc
	goto mn
me:
	As = Ye
	goto mf
mg:
	Yg = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(jD) {
		goto mo
	}
	At = l0 + 116
mp:
	Yh = *(*int32)(unsafe.Add(a, uint32(At)+4))
	if Yh&1073741312 == 55296 {
		bU = bS
		bV = Q
		bW = pD
		goto f
	}
	goto mh
mo:
	At = Yg
	goto mp
gb:
	Ay = Yi
	goto gc
gd:
	Az = Yk
	goto ge
mq:
	if cS&15 != 2 {
		of = -844424846244608
		goto bz
	}
	of = base.I64_extend_i32_u(cS & -256)
	goto bz
mr:
	of = (base.I64_extend_i32_u(cS)-base.I64_extend_i32_u(cS&255))<<32 | 83887360
	goto bz
lW:
	switch AA - 193 {
	case 0, 10:
		goto mr
	default:
		goto mq
	}
lX:
	AC = 4
	goto lY
lZ:
	AE = dy
	goto l0
l1:
	if 6 < uint32(dy) {
		goto ms
	}
	AF = l0 + 80
mt:
	Yp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 6 < uint32(dy) {
		goto mu
	}
	AG = i
mv:
	pH = AF
	AH = AD
	AI = AG
	goto l2
ms:
	AF = AB
	goto mt
mu:
	AG = Yp
	goto mv
gh:
	AL = 4
	goto gi
gj:
	AN = dz
	goto gk
gl:
	if 10 < uint32(dz) {
		goto mw
	}
	AO = l0 + 196
mx:
	Yu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 10 < uint32(dz) {
		goto my
	}
	AP = bT
mz:
	jG = AM
	AQ = AO
	f1 = AP
	goto gm
mw:
	AO = AK
	goto mx
my:
	AP = Yu
	goto mz
gp:
	N = d
	V = (base.I64_extend_i32_u(cT)-base.I64_extend_i32_u(cT&255))<<32 | 83887360
	goto a
gq:
	N = d
	V = -844424846244608
	goto a
mA:
	if cU&15 != 2 {
		og = -844424846244608
		goto bx
	}
	og = base.I64_extend_i32_u(cU & -256)
	goto bx
mB:
	og = (base.I64_extend_i32_u(cU)-base.I64_extend_i32_u(cU&255))<<32 | 83887360
	goto bx
lD:
	switch AT - 193 {
	case 0, 10:
		goto mB
	default:
		goto mA
	}
lE:
	pI = iY
	goto lF
lG:
	AV = f2
	goto lH
lI:
	YA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 6 < uint32(f2) {
		goto mC
	}
	AW = i
mD:
	pL = pI
	A6 = AU
	A7 = AW
	goto lS
mC:
	AW = YA
	goto mD
N:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = jH
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(i))) = jK
	goto by
dy:
	A5 = ay << 3
	if A5 == 0 {
		jK = jJ
		goto N
	}
	base.MemoryCopy(m, jJ, i, A5)
	jK = jJ
	goto N
lR:
	A3 = pJ << 3
	if A3 != 0 {
		goto mE
	}
mF:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = pJ
	A4 = pK << 3
	if base.B2i32(536870911 < uint32(ay))|base.B2i32(2147483641 <= uint32(A4)) == 0 {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = A4
	*(*int32)(unsafe.Add(a, uint32(f3)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f3+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lN:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lJ:
	dA = pJ
	goto lK
lL:
	f4 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dA)) % 32))
	goto lM
lO:
	pK = AX
	goto lP
lQ:
	if ay == jH {
		goto by
	}
	if 536870910 < uint32(f4) {
		goto bA
	}
	dB = jH << 3
	if 2147483640 < uint32(dB) {
		goto bA
	}
	if uint32(ay) < 7 {
		goto mH
	}
	if 536870911 < uint32(ay) {
		goto bA
	}
	if uint32(pK<<3) < 2147483641 {
		goto mI
	}
bA:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn193(m, 8, dB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mJ:
	m.StepsLeft = b - 1
	A2 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if A2 != 0 {
		jJ = A2
		goto dy
	}
	goto O
mI:
	if dB == 0 {
		goto mK
	}
	m.StepsLeft = b - 1
	A1 = Fn1064(m, jI, dB)
	a = m.M
	b = m.StepsLeft
	if A1 == 0 {
		goto O
	}
	jK = A1
	goto N
mH:
	if dB == 0 {
		goto mJ
	}
	m.StepsLeft = b - 1
	AY = Fn1061(m, dB)
	a = m.M
	b = m.StepsLeft
	if AY == 0 {
		goto O
	}
	jJ = AY
	goto dy
mK:
	AZ = 0
	m.StepsLeft = b - 1
	A0 = Fn10868(m, 8, AZ)
	a = m.M
	b = m.StepsLeft
	if A0 == AZ {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, jI)
	a = m.M
	b = m.StepsLeft
	jK = A0
	goto N
mE:
	base.MemoryCopy(m, i, jI, A3)
	goto mF
mG:
	m.StepsLeft = b - 1
	Fn1062(m, jI)
	a = m.M
	b = m.StepsLeft
	goto by
lT:
	YF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cV = *(*int32)(unsafe.Add(a, uint32(YF+jE<<2)+668))
	A8 = cV & 255
	if 192 <= uint32(A8) {
		goto mL
	}
	Uh = base.I64_extend_i32_u(cV)
	oh = base.I64_extend_i32_u(cV<<8&65280) | (Uh<<32|Uh<<16)&-281470698520576
bB:
	A9 = l0 + 36
	dC = *(*int32)(unsafe.Add(a, uint32(i)+48))
	YG = base.B2i32(6 < uint32(dC))
	if 6 < uint32(dC) {
		goto mM
	}
	Ba = 48
mN:
	Bb = *(*int32)(unsafe.Add(a, uint32(i+Ba)))
	if 6 < uint32(dC) {
		goto mO
	}
	Bc = 6
mP:
	if Bb != Bc {
		goto mQ
	}
	m.StepsLeft = b - 1
	Fn398(m, i)
	a = m.M
	b = m.StepsLeft
	YI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	YJ = *(*int32)(unsafe.Add(a, uint32(i)))
	pM = A9
	Bf = YI
	Bg = YJ
mR:
	*(*int64)(unsafe.Add(a, uint32(Bg+Bf<<3))) = oh
	YK = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = YK + 1
	goto lU
mS:
	if cV&15 != 2 {
		oh = -844424846244608
		goto bB
	}
	oh = base.I64_extend_i32_u(cV & -256)
	goto bB
mT:
	oh = (base.I64_extend_i32_u(cV)-base.I64_extend_i32_u(cV&255))<<32 | 83887360
	goto bB
mL:
	switch A8 - 193 {
	case 0, 10:
		goto mT
	default:
		goto mS
	}
mM:
	Ba = 4
	goto mN
mO:
	Bc = dC
	goto mP
mQ:
	if 6 < uint32(dC) {
		goto mU
	}
	Bd = l0 + 80
mV:
	YH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 6 < uint32(dC) {
		goto mW
	}
	Be = i
mX:
	pM = Bd
	Bf = Bb
	Bg = Be
	goto mR
mU:
	Bd = A9
	goto mV
mW:
	Be = YH
	goto mX
mY:
	if cW&15 != 2 {
		goto mZ
	}
	N = d
	V = base.I64_extend_i32_u(cW & -256)
	goto a
m0:
	N = d
	V = (base.I64_extend_i32_u(cW)-base.I64_extend_i32_u(cW&255))<<32 | 83887360
	goto a
lV:
	switch Bh - 193 {
	case 0, 10:
		goto m0
	default:
		goto mY
	}
mZ:
	N = d
	V = -844424846244608
	goto a
f3:
	Bi = YM
	goto f4
f5:
	YO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(jL) {
		goto m1
	}
	Bj = l0 + 116
m2:
	YP = *(*int32)(unsafe.Add(a, uint32(Bj)+4))
	if YP&1073741312 == 55296 {
		bU = Z
		bV = B
		bW = bz
		goto f
	}
	goto f6
m1:
	Bj = YO
	goto m2
m3:
	if Z&527 != 521 {
		bU = Z
		bV = B
		bW = bz
		goto f
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	pN = int32(uint32(Z) >> 13)
	if base.B2i32(uint32(Bl) < uint32(pN))|base.B2i32(uint32(Bl-pN) < 2) != 0 {
		pP = -195323
		goto dz
	}
	YR = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	Bm = YR + pN<<1
	YS = int32(*(*uint16)(unsafe.Add(a, uint32(Bm))))
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(Bm)+2)))
	Bn = YS<<16 | pO
	Bo = pO & 255
	if uint32(Bo) < 192 {
		pP = Bn
		goto dz
	}
	switch Bo - 193 {
	case 0, 10:
		goto m4
	default:
		bU = Z
		bV = B
		bW = bz
		goto f
	}
m5:
	Ul = (base.I64_extend_i32_u(Z)-base.I64_extend_i32_u(Z&255))<<32 | 83887360
	goto f8
f7:
	switch Bk - 193 {
	case 0, 10:
		goto m5
	default:
		goto m3
	}
dA:
	YT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = YT
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	N = d
	V = Un
	goto a
m4:
	Un = (base.I64_extend_i32_u(Bn)-base.I64_extend_i32_u(pO&255))<<32 | 83887360
	goto dA
dz:
	Um = base.I64_extend_i32_u(pP)
	Un = base.I64_extend_i32_u(pP<<8&65280) | (Um<<32|Um<<16)&-281470698520576
	goto dA
bm:
	Fg = d + 120
	qf = d + 116
	aal = *(*int32)(unsafe.Add(a, uint32(d)+120))
	kS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aam = base.B2i32(7 < uint32(kS))
	if 7 < uint32(kS) {
		goto m6
	}
	qg = kS
m7:
	if uint32(qg) <= 1 {
		goto bC
	}
	aan = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(kS) {
		goto m8
	}
	Fh = qf
m9:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fi = qg << 2
	kT = Fh
na:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qh = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 4278190080 <= uint32(qh) {
		goto nb
	}
nc:
	Fz = 4
	FA = Fi - Fz
	if FA != 0 {
		Fi = FA
		kT = kT + Fz
		goto na
	}
	aaz = *(*int32)(unsafe.Add(a, uint32(d)+120))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aaA = base.B2i32(7 < uint32(gQ))
	if 7 < uint32(gQ) {
		goto nd
	}
	af = gQ
ne:
	if uint32(af) < 2 {
		goto bC
	}
	FB = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(gQ) {
		goto nf
	}
	cY = qf
ng:
	if 21 <= uint32(af) {
		goto nh
	}
	if 7 < uint32(gQ) {
		goto ni
	}
	FD = Fg
nj:
	qs = cY
	qt = FD
	qr = qs
	gR = qt
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FE = *(*int32)(unsafe.Add(a, uint32(gR)))
	FF = 24
	FG = int32(uint32(FE) >> (uint(FF) % 32))
	FH = *(*int32)(unsafe.Add(a, uint32(qr)))
	if uint32(FG) < uint32(int32(uint32(FH)>>(uint(FF)%32))) {
		goto nl
	}
nm:
	FM = gR + 4
	if FM != cY+af<<2 {
		qs = gR
		qt = FM
		qr = qs
		gR = qt
		goto nk
	}
bC:
	FN = 0
	g = l0
	c = d
	cZ = bU
	G = bV
	e = i
	R = Fg
	S = bW
	h = iY
	k = os
	o = d + 168 | 4
	dX = FN
	dY = FN
	p = l0 + 116
	v = qf
	u = Bq
	C = Bp
	q = d + 176
	dZ = fa
	d0 = fa
	H = d + 200
	O = d + 204
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cZ&255) < 192 {
		s1 = g
		s2 = c
		mI = cZ
		s3 = G
		s4 = e
		s5 = R
		s6 = h
		s7 = k
		s8 = o
		s9 = dX
		ta = dY
		tb = p
		tc = v
		td = u
		te = C
		tf = q
		tg = dZ
		th = d0
		ti = H
		tj = O
		goto bD
	}
	I = cZ
	s = dX
	t = dY
	w = dZ
	z = d0
nn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch I&255 - 193 {
	case 0, 10:
		goto no
	default:
	}
	FO = I & 15
	if FO != 2 {
		goto np
	}
	tk = g
	tl = c
	tm = G
	W = e
	tn = R
	eH = h
	hN = k
	to = o
	tp = s
	tq = t
	tr = p
	ts = v
	tt = u
	tu = C
	tv = q
	tw = w
	tx = z
	ty = H
	tz = O
	uM = base.I64_extend_i32_u(I & -256)
dB:
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	aeB = base.B2i32(6 < uint32(hO))
	if 6 < uint32(hO) {
		goto nq
	}
	tA = hN
nr:
	NP = *(*int32)(unsafe.Add(a, uint32(tA)))
	if 6 < uint32(hO) {
		goto ns
	}
	NQ = 6
nt:
	if NP != NQ {
		goto nu
	}
	aeD = m.G0
	hP = aeD - 16
	m.G0 = hP
	tB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if 6 < uint32(bb) {
		goto nv
	}
	eI = bb
nw:
	if eI == -1 {
		goto dC
	}
	if eI != 0 {
		goto nx
	}
	hQ = 0
ny:
	if hQ == -1 {
		goto dC
	}
	mJ = hQ + 1
	if uint32(mJ) < uint32(eI) {
		goto nz
	}
	mK = *(*int32)(unsafe.Add(a, uint32(W)))
	NS = 6
	if uint32(bb) <= uint32(NS) {
		goto nA
	}
	tC = bb
nB:
	if 6 <= uint32(hQ) {
		goto nC
	}
	if 7 <= uint32(bb) {
		goto nD
	}
bE:
	m.G0 = hP + 16
	aeE = *(*int32)(unsafe.Add(a, uint32(eH)))
	aeF = *(*int32)(unsafe.Add(a, uint32(W)))
	tD = eH
	N1 = aeE
	N2 = aeF
nE:
	*(*int64)(unsafe.Add(a, uint32(N2+N1<<3))) = uM
	aeG = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = aeG + 1
	j = tk
	f = tl
	ci = tm
	r = W
	l = tn
	U = eH
	X = hN
	al = to
	cj = tp
	ck = tq
	n = tr
	x = ts
	A = tt
	y = tu
	am = tv
	cl = tw
	an = tx
	ao = ty
	ap = tz
i:
	aeH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aeH
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	Y = cj
	cm = ck
	bD = cl
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	hR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	aeI = base.B2i32(7 < uint32(hR))
	if 7 < uint32(hR) {
		goto nF
	}
	tE = hR
nG:
	if tE != 0 {
		goto nH
	}
nI:
	Pa = *(*int32)(unsafe.Add(a, uint32(y)))
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if Y != 0 {
		goto nJ
	}
nK:
	afo = base.B2i32(10 < uint32(cp))
	if 10 < uint32(cp) {
		goto nL
	}
	mW = cp
nM:
	if uint32(Y) <= uint32(mW) {
		goto nN
	}
	m.StepsLeft = b - 1
	Fn197(m, 25311896, 57, 25311924)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	Br = YU
	goto fC
fE:
	Bv = YW
	goto fF
fG:
	pR = YY
	goto fH
fI:
	*(*int32)(unsafe.Add(a, uint32(jM))) = 0
	goto f1
fJ:
	Bw = f7
	goto fK
fL:
	f8 = Y0
	goto fM
fN:
	base.MemoryCopy(m, f8, f8+8, By)
	goto fO
fP:
	Bz = Y3
	goto fQ
fR:
	BC = jN | -16777216
	goto fU
fS:
	BB = jO << 24
	goto fT
fV:
	pU = f7
	goto fW
fX:
	BE = cX
	goto fY
fZ:
	if 10 < uint32(cX) {
		goto nO
	}
	BF = dD
nP:
	pV = pU
	BG = BD
	BH = BF
	goto f0
nO:
	BF = Y5
	goto nP
c:
	aai = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aai + 1
	aaj = *(*int32)(unsafe.Add(a, uint32(Bp)))
	qe = *(*int32)(unsafe.Add(a, uint32(Bq)))
	aak = base.B2i32(10 < uint32(qe))
	if 10 < uint32(qe) {
		goto nQ
	}
	Ff = qe
nR:
	if Ff != 0 {
		Bu = aak
		goto fD
	}
	goto bm
f2:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	dF = 7
	Ze = base.B2i32(uint32(dF) < uint32(dE))
	if uint32(dF) < uint32(dE) {
		goto nS
	}
	az = dF
nT:
	Zf = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if uint32(dF) < uint32(dE) {
		goto nU
	}
	aA = f5
nV:
	aB = d + 112
	if uint32(dF) < uint32(dE) {
		goto nW
	}
	aC = aB
nX:
	if uint32(dF) < uint32(dE) {
		goto nY
	}
	BJ = 0
nZ:
	F = *(*int32)(unsafe.Add(a, uint32(BJ+aB)))
	pW = *(*int32)(unsafe.Add(a, uint32(d)+148))
	BK = pW & 16777215
	BL = BK - 832
	if 3138 <= uint32(BL) {
		goto n0
	}
	switch BL {
	case 0:
		goto n1
	case 1:
		goto n2
	case 2:
		goto n3
	case 3:
		goto n4
	case 4:
		goto n5
	default:
	}
	switch BK - 3955 {
	case 0:
		goto n6
	default:
	case 2:
		goto n7
	case 14:
		goto n8
	}
n3:
	if F == az {
		goto n9
	}
	Cd = aC
	Ce = F
	Cf = aA
oa:
	*(*int32)(unsafe.Add(a, uint32(Cf+Ce<<2))) = pW
	aQ = Cd
	goto c
nS:
	az = dE
	goto nT
nU:
	aA = Zf
	goto nV
nW:
	aC = E
	goto nX
nY:
	BJ = 8
	goto nZ
n0:
	if F == az {
		goto ob
	}
	BY = aC
	BZ = F
	B0 = aA
oc:
	*(*int32)(unsafe.Add(a, uint32(B0+BZ<<2))) = pW
	aQ = BY
	goto c
ob:
	Zg = m.G0
	f9 = Zg - 16
	m.G0 = f9
	Zh = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 7 < uint32(aD) {
		goto od
	}
	jP = aD
oe:
	if jP == -1 {
		goto dD
	}
	if jP != 0 {
		goto of
	}
	ga = 0
og:
	if ga == -1 {
		goto dD
	}
	jQ = ga + 1
	BM = 8
	if uint32(BM) <= uint32(aD) {
		goto oh
	}
	BN = 0
oi:
	gb = *(*int32)(unsafe.Add(a, uint32(aB+BN)))
	if uint32(jQ) < uint32(gb) {
		goto oj
	}
	BO = d + 116
	jR = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	BP = 7
	if uint32(aD) <= uint32(BP) {
		goto ok
	}
	pX = aD
ol:
	if 7 <= uint32(ga) {
		goto om
	}
	if 8 <= uint32(aD) {
		goto on
	}
bF:
	m.G0 = f9 + 16
	Zi = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zj = *(*int32)(unsafe.Add(a, uint32(d)+116))
	BY = E
	BZ = Zi
	B0 = Zj
	goto oc
R:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = jT
	*(*int32)(unsafe.Add(a, uint32(aB))) = jQ
	goto bF
dE:
	BX = gb << 2
	if BX == 0 {
		jT = jS
		goto R
	}
	base.MemoryCopy(m, jS, BO, BX)
	jT = jS
	goto R
on:
	BV = gb << 2
	if BV != 0 {
		goto oo
	}
op:
	*(*int32)(unsafe.Add(a, uint32(aB))) = gb
	BW = pX << 2
	if base.B2i32(1073741823 < uint32(aD))|base.B2i32(2147483645 <= uint32(BW)) == 0 {
		goto oq
	}
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = BW
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, f9+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oj:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
od:
	jP = Zh
	goto oe
of:
	ga = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jP)) % 32))
	goto og
oh:
	BN = BM
	goto oi
ok:
	pX = BP
	goto ol
om:
	if aD == jQ {
		goto bF
	}
	if 1073741822 < uint32(ga) {
		goto bG
	}
	dG = jQ << 2
	if 2147483644 < uint32(dG) {
		goto bG
	}
	if uint32(aD) < 8 {
		goto or
	}
	if 1073741823 < uint32(aD) {
		goto bG
	}
	if uint32(pX<<2) < 2147483645 {
		goto os
	}
bG:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn193(m, 4, dG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ot:
	m.StepsLeft = b - 1
	BU = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if BU != 0 {
		jS = BU
		goto dE
	}
	goto S
os:
	if dG == 0 {
		goto ou
	}
	m.StepsLeft = b - 1
	BT = Fn1064(m, jR, dG)
	a = m.M
	b = m.StepsLeft
	if BT == 0 {
		goto S
	}
	jT = BT
	goto R
or:
	if dG == 0 {
		goto ot
	}
	m.StepsLeft = b - 1
	BQ = Fn1061(m, dG)
	a = m.M
	b = m.StepsLeft
	if BQ == 0 {
		goto S
	}
	jS = BQ
	goto dE
ou:
	BR = 0
	m.StepsLeft = b - 1
	BS = Fn10868(m, 4, BR)
	a = m.M
	b = m.StepsLeft
	if BS == BR {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, jR)
	a = m.M
	b = m.StepsLeft
	jT = BS
	goto R
oo:
	base.MemoryCopy(m, BO, jR, BV)
	goto op
oq:
	m.StepsLeft = b - 1
	Fn1062(m, jR)
	a = m.M
	b = m.StepsLeft
	goto bF
n8:
	if F == az {
		goto ov
	}
	qc = aC
	ES = F
	ET = aA
ow:
	*(*int32)(unsafe.Add(a, uint32(ET+ES<<2))) = -2130702479
	aab = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = aab + 1
	EU = d + 112
	dV = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aac = base.B2i32(7 < uint32(dV))
	if 7 < uint32(dV) {
		goto ox
	}
	EV = 0
oy:
	EW = *(*int32)(unsafe.Add(a, uint32(EU+EV)))
	if 7 < uint32(dV) {
		goto oz
	}
	EX = 7
oA:
	if EW != EX {
		goto oB
	}
	b8 = d + 112
	aae = m.G0
	gK = aae - 16
	m.G0 = gK
	aaf = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 7 < uint32(aP) {
		goto oC
	}
	kN = aP
oD:
	if kN == -1 {
		goto dF
	}
	if kN != 0 {
		goto oE
	}
	gL = 0
oF:
	if gL == -1 {
		goto dF
	}
	kO = gL + 1
	E0 = 8
	if uint32(E0) <= uint32(aP) {
		goto oG
	}
	E1 = 0
oH:
	gM = *(*int32)(unsafe.Add(a, uint32(b8+E1)))
	if uint32(kO) < uint32(gM) {
		goto oI
	}
	E2 = d + 116
	kP = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	E3 = 7
	if uint32(aP) <= uint32(E3) {
		goto oJ
	}
	qd = aP
oK:
	if 7 <= uint32(gL) {
		goto oL
	}
	if 8 <= uint32(aP) {
		goto oM
	}
bH:
	m.G0 = gK + 16
	aag = *(*int32)(unsafe.Add(a, uint32(d)+120))
	aah = *(*int32)(unsafe.Add(a, uint32(d)+116))
	Fc = aag
	Fd = aah
	Fe = E
oN:
	*(*int32)(unsafe.Add(a, uint32(Fd+Fc<<2))) = -2113925248
	aQ = Fe
	goto c
n7:
	if F == az {
		goto oO
	}
	p9 = aC
	Ej = F
	Ek = aA
oP:
	*(*int32)(unsafe.Add(a, uint32(Ek+Ej<<2))) = -2130702479
	Z0 = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = Z0 + 1
	El = d + 112
	dS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	Z1 = base.B2i32(7 < uint32(dS))
	if 7 < uint32(dS) {
		goto oQ
	}
	Em = 0
oR:
	En = *(*int32)(unsafe.Add(a, uint32(El+Em)))
	if 7 < uint32(dS) {
		goto oS
	}
	Eo = 7
oT:
	if En != Eo {
		goto oU
	}
	b6 = d + 112
	Z3 = m.G0
	gE = Z3 - 16
	m.G0 = gE
	Z4 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 7 < uint32(aN) {
		goto oV
	}
	kD = aN
oW:
	if kD == -1 {
		goto dG
	}
	if kD != 0 {
		goto oX
	}
	gF = 0
oY:
	if gF == -1 {
		goto dG
	}
	kE = gF + 1
	Er = 8
	if uint32(Er) <= uint32(aN) {
		goto oZ
	}
	Es = 0
o0:
	gG = *(*int32)(unsafe.Add(a, uint32(b6+Es)))
	if uint32(kE) < uint32(gG) {
		goto o1
	}
	Et = d + 116
	kF = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Eu = 7
	if uint32(aN) <= uint32(Eu) {
		goto o2
	}
	qa = aN
o3:
	if 7 <= uint32(gF) {
		goto o4
	}
	if 8 <= uint32(aN) {
		goto o5
	}
bI:
	m.G0 = gE + 16
	Z5 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Z6 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	ED = Z5
	EE = Z6
	EF = E
o6:
	*(*int32)(unsafe.Add(a, uint32(EE+ED<<2))) = -2080370828
	aQ = EF
	goto c
n6:
	if F == az {
		goto o7
	}
	p6 = aC
	DK = F
	DL = aA
o8:
	*(*int32)(unsafe.Add(a, uint32(DL+DK<<2))) = -2130702479
	ZP = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = ZP + 1
	DM = d + 112
	dP = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ZQ = base.B2i32(7 < uint32(dP))
	if 7 < uint32(dP) {
		goto o9
	}
	DN = 0
pa:
	DO = *(*int32)(unsafe.Add(a, uint32(DM+DN)))
	if 7 < uint32(dP) {
		goto pb
	}
	DP = 7
pc:
	if DO != DP {
		goto pd
	}
	b4 = d + 112
	ZS = m.G0
	gy = ZS - 16
	m.G0 = gy
	ZT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 7 < uint32(aL) {
		goto pe
	}
	kt = aL
pf:
	if kt == -1 {
		goto dH
	}
	if kt != 0 {
		goto pg
	}
	gz = 0
ph:
	if gz == -1 {
		goto dH
	}
	ku = gz + 1
	DS = 8
	if uint32(DS) <= uint32(aL) {
		goto pi
	}
	DT = 0
pj:
	gA = *(*int32)(unsafe.Add(a, uint32(b4+DT)))
	if uint32(ku) < uint32(gA) {
		goto pk
	}
	DU = d + 116
	kv = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	DV = 7
	if uint32(aL) <= uint32(DV) {
		goto pl
	}
	p7 = aL
pm:
	if 7 <= uint32(gz) {
		goto pn
	}
	if 8 <= uint32(aL) {
		goto po
	}
bJ:
	m.G0 = gy + 16
	ZU = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZV = *(*int32)(unsafe.Add(a, uint32(d)+116))
	D4 = ZU
	D5 = ZV
	D6 = E
pp:
	*(*int32)(unsafe.Add(a, uint32(D5+D4<<2))) = -2113925262
	aQ = D6
	goto c
n5:
	if F == az {
		goto pq
	}
	p3 = aC
	Db = F
	Dc = aA
pr:
	*(*int32)(unsafe.Add(a, uint32(Dc+Db<<2))) = -436206840
	ZE = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = ZE + 1
	Dd = d + 112
	dM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ZF = base.B2i32(7 < uint32(dM))
	if 7 < uint32(dM) {
		goto ps
	}
	De = 0
pt:
	Df = *(*int32)(unsafe.Add(a, uint32(Dd+De)))
	if 7 < uint32(dM) {
		goto pu
	}
	Dg = 7
pv:
	if Df != Dg {
		goto pw
	}
	b2 = d + 112
	ZH = m.G0
	gs = ZH - 16
	m.G0 = gs
	ZI = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 7 < uint32(aJ) {
		goto px
	}
	kj = aJ
py:
	if kj == -1 {
		goto dI
	}
	if kj != 0 {
		goto pz
	}
	gt = 0
pA:
	if gt == -1 {
		goto dI
	}
	kk = gt + 1
	Dj = 8
	if uint32(Dj) <= uint32(aJ) {
		goto pB
	}
	Dk = 0
pC:
	gu = *(*int32)(unsafe.Add(a, uint32(b2+Dk)))
	if uint32(kk) < uint32(gu) {
		goto pD
	}
	Dl = d + 116
	kl = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	Dm = 7
	if uint32(aJ) <= uint32(Dm) {
		goto pE
	}
	p4 = aJ
pF:
	if 7 <= uint32(gt) {
		goto pG
	}
	if 8 <= uint32(aJ) {
		goto pH
	}
bK:
	m.G0 = gs + 16
	ZJ = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZK = *(*int32)(unsafe.Add(a, uint32(d)+116))
	Dv = ZJ
	Dw = ZK
	Dx = E
pI:
	*(*int32)(unsafe.Add(a, uint32(Dw+Dv<<2))) = -436206847
	aQ = Dx
	goto c
n4:
	if F == az {
		goto pJ
	}
	CW = aC
	CX = F
	CY = aA
pK:
	*(*int32)(unsafe.Add(a, uint32(CY+CX<<2))) = -436206829
	aQ = CW
	goto c
n2:
	if F == az {
		goto pL
	}
	CH = aC
	CI = F
	CJ = aA
pM:
	*(*int32)(unsafe.Add(a, uint32(CJ+CI<<2))) = -436206847
	aQ = CH
	goto c
n1:
	if F == az {
		goto pN
	}
	Cs = aC
	Ct = F
	Cu = aA
pO:
	*(*int32)(unsafe.Add(a, uint32(Cu+Ct<<2))) = -436206848
	aQ = Cs
	goto c
n9:
	bX = d + 112
	Zk = m.G0
	gc = Zk - 16
	m.G0 = gc
	Zl = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 7 < uint32(aE) {
		goto pP
	}
	jU = aE
pQ:
	if jU == -1 {
		goto dJ
	}
	if jU != 0 {
		goto pR
	}
	gd = 0
pS:
	if gd == -1 {
		goto dJ
	}
	jV = gd + 1
	B1 = 8
	if uint32(B1) <= uint32(aE) {
		goto pT
	}
	B2 = 0
pU:
	ge = *(*int32)(unsafe.Add(a, uint32(bX+B2)))
	if uint32(jV) < uint32(ge) {
		goto pV
	}
	B3 = d + 116
	jW = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	B4 = 7
	if uint32(aE) <= uint32(B4) {
		goto pW
	}
	pY = aE
pX:
	if 7 <= uint32(gd) {
		goto pY
	}
	if 8 <= uint32(aE) {
		goto pZ
	}
bL:
	m.G0 = gc + 16
	Zm = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zn = *(*int32)(unsafe.Add(a, uint32(d)+116))
	Cd = E
	Ce = Zm
	Cf = Zn
	goto oa
T:
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = jY
	*(*int32)(unsafe.Add(a, uint32(bX))) = jV
	goto bL
dK:
	Cc = ge << 2
	if Cc == 0 {
		jY = jX
		goto T
	}
	base.MemoryCopy(m, jX, B3, Cc)
	jY = jX
	goto T
pZ:
	Ca = ge << 2
	if Ca != 0 {
		goto p0
	}
p1:
	*(*int32)(unsafe.Add(a, uint32(bX))) = ge
	Cb = pY << 2
	if base.B2i32(1073741823 < uint32(aE))|base.B2i32(2147483645 <= uint32(Cb)) == 0 {
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = Cb
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gc+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pV:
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
pP:
	jU = Zl
	goto pQ
pR:
	gd = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jU)) % 32))
	goto pS
pT:
	B2 = B1
	goto pU
pW:
	pY = B4
	goto pX
pY:
	if aE == jV {
		goto bL
	}
	if 1073741822 < uint32(gd) {
		goto bM
	}
	dH = jV << 2
	if 2147483644 < uint32(dH) {
		goto bM
	}
	if uint32(aE) < 8 {
		goto p3
	}
	if 1073741823 < uint32(aE) {
		goto bM
	}
	if uint32(pY<<2) < 2147483645 {
		goto p4
	}
bM:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn193(m, 4, dH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p5:
	m.StepsLeft = b - 1
	B9 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if B9 != 0 {
		jX = B9
		goto dK
	}
	goto U
p4:
	if dH == 0 {
		goto p6
	}
	m.StepsLeft = b - 1
	B8 = Fn1064(m, jW, dH)
	a = m.M
	b = m.StepsLeft
	if B8 == 0 {
		goto U
	}
	jY = B8
	goto T
p3:
	if dH == 0 {
		goto p5
	}
	m.StepsLeft = b - 1
	B5 = Fn1061(m, dH)
	a = m.M
	b = m.StepsLeft
	if B5 == 0 {
		goto U
	}
	jX = B5
	goto dK
p6:
	B6 = 0
	m.StepsLeft = b - 1
	B7 = Fn10868(m, 4, B6)
	a = m.M
	b = m.StepsLeft
	if B7 == B6 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, jW)
	a = m.M
	b = m.StepsLeft
	jY = B7
	goto T
p0:
	base.MemoryCopy(m, B3, jW, Ca)
	goto p1
p2:
	m.StepsLeft = b - 1
	Fn1062(m, jW)
	a = m.M
	b = m.StepsLeft
	goto bL
pN:
	bY = d + 112
	Zo = m.G0
	gf = Zo - 16
	m.G0 = gf
	Zp = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 7 < uint32(aF) {
		goto p7
	}
	jZ = aF
p8:
	if jZ == -1 {
		goto dL
	}
	if jZ != 0 {
		goto p9
	}
	gg = 0
qa:
	if gg == -1 {
		goto dL
	}
	j0 = gg + 1
	Cg = 8
	if uint32(Cg) <= uint32(aF) {
		goto qb
	}
	Ch = 0
qc:
	gh = *(*int32)(unsafe.Add(a, uint32(bY+Ch)))
	if uint32(j0) < uint32(gh) {
		goto qd
	}
	Ci = d + 116
	j1 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	Cj = 7
	if uint32(aF) <= uint32(Cj) {
		goto qe
	}
	pZ = aF
qf:
	if 7 <= uint32(gg) {
		goto qg
	}
	if 8 <= uint32(aF) {
		goto qh
	}
bN:
	m.G0 = gf + 16
	Zq = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zr = *(*int32)(unsafe.Add(a, uint32(d)+116))
	Cs = E
	Ct = Zq
	Cu = Zr
	goto pO
V:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = j3
	*(*int32)(unsafe.Add(a, uint32(bY))) = j0
	goto bN
dM:
	Cr = gh << 2
	if Cr == 0 {
		j3 = j2
		goto V
	}
	base.MemoryCopy(m, j2, Ci, Cr)
	j3 = j2
	goto V
qh:
	Cp = gh << 2
	if Cp != 0 {
		goto qi
	}
qj:
	*(*int32)(unsafe.Add(a, uint32(bY))) = gh
	Cq = pZ << 2
	if base.B2i32(1073741823 < uint32(aF))|base.B2i32(2147483645 <= uint32(Cq)) == 0 {
		goto qk
	}
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = Cq
	*(*int32)(unsafe.Add(a, uint32(gf)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gf+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qd:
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
p7:
	jZ = Zp
	goto p8
p9:
	gg = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(jZ)) % 32))
	goto qa
qb:
	Ch = Cg
	goto qc
qe:
	pZ = Cj
	goto qf
qg:
	if aF == j0 {
		goto bN
	}
	if 1073741822 < uint32(gg) {
		goto bO
	}
	dI = j0 << 2
	if 2147483644 < uint32(dI) {
		goto bO
	}
	if uint32(aF) < 8 {
		goto ql
	}
	if 1073741823 < uint32(aF) {
		goto bO
	}
	if uint32(pZ<<2) < 2147483645 {
		goto qm
	}
bO:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn193(m, 4, dI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qn:
	m.StepsLeft = b - 1
	Co = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Co != 0 {
		j2 = Co
		goto dM
	}
	goto W
qm:
	if dI == 0 {
		goto qo
	}
	m.StepsLeft = b - 1
	Cn = Fn1064(m, j1, dI)
	a = m.M
	b = m.StepsLeft
	if Cn == 0 {
		goto W
	}
	j3 = Cn
	goto V
ql:
	if dI == 0 {
		goto qn
	}
	m.StepsLeft = b - 1
	Ck = Fn1061(m, dI)
	a = m.M
	b = m.StepsLeft
	if Ck == 0 {
		goto W
	}
	j2 = Ck
	goto dM
qo:
	Cl = 0
	m.StepsLeft = b - 1
	Cm = Fn10868(m, 4, Cl)
	a = m.M
	b = m.StepsLeft
	if Cm == Cl {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, j1)
	a = m.M
	b = m.StepsLeft
	j3 = Cm
	goto V
qi:
	base.MemoryCopy(m, Ci, j1, Cp)
	goto qj
qk:
	m.StepsLeft = b - 1
	Fn1062(m, j1)
	a = m.M
	b = m.StepsLeft
	goto bN
pL:
	bZ = d + 112
	Zs = m.G0
	gi = Zs - 16
	m.G0 = gi
	Zt = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 7 < uint32(aG) {
		goto qp
	}
	j4 = aG
qq:
	if j4 == -1 {
		goto dN
	}
	if j4 != 0 {
		goto qr
	}
	gj = 0
qs:
	if gj == -1 {
		goto dN
	}
	j5 = gj + 1
	Cv = 8
	if uint32(Cv) <= uint32(aG) {
		goto qt
	}
	Cw = 0
qu:
	gk = *(*int32)(unsafe.Add(a, uint32(bZ+Cw)))
	if uint32(j5) < uint32(gk) {
		goto qv
	}
	Cx = d + 116
	j6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	Cy = 7
	if uint32(aG) <= uint32(Cy) {
		goto qw
	}
	p0 = aG
qx:
	if 7 <= uint32(gj) {
		goto qy
	}
	if 8 <= uint32(aG) {
		goto qz
	}
bP:
	m.G0 = gi + 16
	Zu = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zv = *(*int32)(unsafe.Add(a, uint32(d)+116))
	CH = E
	CI = Zu
	CJ = Zv
	goto pM
X:
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = j8
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j5
	goto bP
dO:
	CG = gk << 2
	if CG == 0 {
		j8 = j7
		goto X
	}
	base.MemoryCopy(m, j7, Cx, CG)
	j8 = j7
	goto X
qz:
	CE = gk << 2
	if CE != 0 {
		goto qA
	}
qB:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gk
	CF = p0 << 2
	if base.B2i32(1073741823 < uint32(aG))|base.B2i32(2147483645 <= uint32(CF)) == 0 {
		goto qC
	}
	*(*int32)(unsafe.Add(a, uint32(gi)+12)) = CF
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gi+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qv:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qp:
	j4 = Zt
	goto qq
qr:
	gj = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(j4)) % 32))
	goto qs
qt:
	Cw = Cv
	goto qu
qw:
	p0 = Cy
	goto qx
qy:
	if aG == j5 {
		goto bP
	}
	if 1073741822 < uint32(gj) {
		goto bQ
	}
	dJ = j5 << 2
	if 2147483644 < uint32(dJ) {
		goto bQ
	}
	if uint32(aG) < 8 {
		goto qD
	}
	if 1073741823 < uint32(aG) {
		goto bQ
	}
	if uint32(p0<<2) < 2147483645 {
		goto qE
	}
bQ:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn193(m, 4, dJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qF:
	m.StepsLeft = b - 1
	CD = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if CD != 0 {
		j7 = CD
		goto dO
	}
	goto Y
qE:
	if dJ == 0 {
		goto qG
	}
	m.StepsLeft = b - 1
	CC = Fn1064(m, j6, dJ)
	a = m.M
	b = m.StepsLeft
	if CC == 0 {
		goto Y
	}
	j8 = CC
	goto X
qD:
	if dJ == 0 {
		goto qF
	}
	m.StepsLeft = b - 1
	Cz = Fn1061(m, dJ)
	a = m.M
	b = m.StepsLeft
	if Cz == 0 {
		goto Y
	}
	j7 = Cz
	goto dO
qG:
	CA = 0
	m.StepsLeft = b - 1
	CB = Fn10868(m, 4, CA)
	a = m.M
	b = m.StepsLeft
	if CB == CA {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, j6)
	a = m.M
	b = m.StepsLeft
	j8 = CB
	goto X
qA:
	base.MemoryCopy(m, Cx, j6, CE)
	goto qB
qC:
	m.StepsLeft = b - 1
	Fn1062(m, j6)
	a = m.M
	b = m.StepsLeft
	goto bP
pJ:
	b0 = d + 112
	Zw = m.G0
	gl = Zw - 16
	m.G0 = gl
	Zx = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 7 < uint32(aH) {
		goto qH
	}
	j9 = aH
qI:
	if j9 == -1 {
		goto dP
	}
	if j9 != 0 {
		goto qJ
	}
	gm = 0
qK:
	if gm == -1 {
		goto dP
	}
	ka = gm + 1
	CK = 8
	if uint32(CK) <= uint32(aH) {
		goto qL
	}
	CL = 0
qM:
	gn = *(*int32)(unsafe.Add(a, uint32(b0+CL)))
	if uint32(ka) < uint32(gn) {
		goto qN
	}
	CM = d + 116
	kb = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	CN = 7
	if uint32(aH) <= uint32(CN) {
		goto qO
	}
	p1 = aH
qP:
	if 7 <= uint32(gm) {
		goto qQ
	}
	if 8 <= uint32(aH) {
		goto qR
	}
bR:
	m.G0 = gl + 16
	Zy = *(*int32)(unsafe.Add(a, uint32(d)+120))
	Zz = *(*int32)(unsafe.Add(a, uint32(d)+116))
	CW = E
	CX = Zy
	CY = Zz
	goto pK
Z:
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = kd
	*(*int32)(unsafe.Add(a, uint32(b0))) = ka
	goto bR
dQ:
	CV = gn << 2
	if CV == 0 {
		kd = kc
		goto Z
	}
	base.MemoryCopy(m, kc, CM, CV)
	kd = kc
	goto Z
qR:
	CT = gn << 2
	if CT != 0 {
		goto qS
	}
qT:
	*(*int32)(unsafe.Add(a, uint32(b0))) = gn
	CU = p1 << 2
	if base.B2i32(1073741823 < uint32(aH))|base.B2i32(2147483645 <= uint32(CU)) == 0 {
		goto qU
	}
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = CU
	*(*int32)(unsafe.Add(a, uint32(gl)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gl+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qN:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qH:
	j9 = Zx
	goto qI
qJ:
	gm = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(j9)) % 32))
	goto qK
qL:
	CL = CK
	goto qM
qO:
	p1 = CN
	goto qP
qQ:
	if aH == ka {
		goto bR
	}
	if 1073741822 < uint32(gm) {
		goto bS
	}
	dK = ka << 2
	if 2147483644 < uint32(dK) {
		goto bS
	}
	if uint32(aH) < 8 {
		goto qV
	}
	if 1073741823 < uint32(aH) {
		goto bS
	}
	if uint32(p1<<2) < 2147483645 {
		goto qW
	}
bS:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn193(m, 4, dK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qX:
	m.StepsLeft = b - 1
	CS = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if CS != 0 {
		kc = CS
		goto dQ
	}
	goto aa
qW:
	if dK == 0 {
		goto qY
	}
	m.StepsLeft = b - 1
	CR = Fn1064(m, kb, dK)
	a = m.M
	b = m.StepsLeft
	if CR == 0 {
		goto aa
	}
	kd = CR
	goto Z
qV:
	if dK == 0 {
		goto qX
	}
	m.StepsLeft = b - 1
	CO = Fn1061(m, dK)
	a = m.M
	b = m.StepsLeft
	if CO == 0 {
		goto aa
	}
	kc = CO
	goto dQ
qY:
	CP = 0
	m.StepsLeft = b - 1
	CQ = Fn10868(m, 4, CP)
	a = m.M
	b = m.StepsLeft
	if CQ == CP {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, kb)
	a = m.M
	b = m.StepsLeft
	kd = CQ
	goto Z
qS:
	base.MemoryCopy(m, CM, kb, CT)
	goto qT
qU:
	m.StepsLeft = b - 1
	Fn1062(m, kb)
	a = m.M
	b = m.StepsLeft
	goto bR
pq:
	b1 = d + 112
	ZA = m.G0
	gp = ZA - 16
	m.G0 = gp
	ZB = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 7 < uint32(aI) {
		goto qZ
	}
	ke = aI
q0:
	if ke == -1 {
		goto dR
	}
	if ke != 0 {
		goto q1
	}
	gq = 0
q2:
	if gq == -1 {
		goto dR
	}
	kf = gq + 1
	CZ = 8
	if uint32(CZ) <= uint32(aI) {
		goto q3
	}
	C0 = 0
q4:
	gr = *(*int32)(unsafe.Add(a, uint32(b1+C0)))
	if uint32(kf) < uint32(gr) {
		goto q5
	}
	C1 = d + 116
	kg = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	C2 = 7
	if uint32(aI) <= uint32(C2) {
		goto q6
	}
	p2 = aI
q7:
	if 7 <= uint32(gq) {
		goto q8
	}
	if 8 <= uint32(aI) {
		goto q9
	}
bT:
	m.G0 = gp + 16
	ZC = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZD = *(*int32)(unsafe.Add(a, uint32(d)+116))
	p3 = E
	Db = ZC
	Dc = ZD
	goto pr
ab:
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ki
	*(*int32)(unsafe.Add(a, uint32(b1))) = kf
	goto bT
dS:
	Da = gr << 2
	if Da == 0 {
		ki = kh
		goto ab
	}
	base.MemoryCopy(m, kh, C1, Da)
	ki = kh
	goto ab
q9:
	C8 = gr << 2
	if C8 != 0 {
		goto ra
	}
rb:
	*(*int32)(unsafe.Add(a, uint32(b1))) = gr
	C9 = p2 << 2
	if base.B2i32(1073741823 < uint32(aI))|base.B2i32(2147483645 <= uint32(C9)) == 0 {
		goto rc
	}
	*(*int32)(unsafe.Add(a, uint32(gp)+12)) = C9
	*(*int32)(unsafe.Add(a, uint32(gp)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gp+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q5:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qZ:
	ke = ZB
	goto q0
q1:
	gq = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ke)) % 32))
	goto q2
q3:
	C0 = CZ
	goto q4
q6:
	p2 = C2
	goto q7
q8:
	if aI == kf {
		goto bT
	}
	if 1073741822 < uint32(gq) {
		goto bU
	}
	dL = kf << 2
	if 2147483644 < uint32(dL) {
		goto bU
	}
	if uint32(aI) < 8 {
		goto rd
	}
	if 1073741823 < uint32(aI) {
		goto bU
	}
	if uint32(p2<<2) < 2147483645 {
		goto re
	}
bU:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn193(m, 4, dL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rf:
	m.StepsLeft = b - 1
	C7 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if C7 != 0 {
		kh = C7
		goto dS
	}
	goto ac
re:
	if dL == 0 {
		goto rg
	}
	m.StepsLeft = b - 1
	C6 = Fn1064(m, kg, dL)
	a = m.M
	b = m.StepsLeft
	if C6 == 0 {
		goto ac
	}
	ki = C6
	goto ab
rd:
	if dL == 0 {
		goto rf
	}
	m.StepsLeft = b - 1
	C3 = Fn1061(m, dL)
	a = m.M
	b = m.StepsLeft
	if C3 == 0 {
		goto ac
	}
	kh = C3
	goto dS
rg:
	C4 = 0
	m.StepsLeft = b - 1
	C5 = Fn10868(m, 4, C4)
	a = m.M
	b = m.StepsLeft
	if C5 == C4 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, kg)
	a = m.M
	b = m.StepsLeft
	ki = C5
	goto ab
ra:
	base.MemoryCopy(m, C1, kg, C8)
	goto rb
rc:
	m.StepsLeft = b - 1
	Fn1062(m, kg)
	a = m.M
	b = m.StepsLeft
	goto bT
ps:
	De = 8
	goto pt
pu:
	Dg = dM
	goto pv
pw:
	ZG = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dM) {
		goto rh
	}
	Dh = f5
ri:
	if 7 < uint32(dM) {
		goto rj
	}
	Di = Dd
rk:
	Dv = Df
	Dw = Dh
	Dx = Di
	goto pI
rh:
	Dh = ZG
	goto ri
rj:
	Di = E
	goto rk
ad:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = kn
	*(*int32)(unsafe.Add(a, uint32(b2))) = kk
	goto bK
dT:
	Du = gu << 2
	if Du == 0 {
		kn = km
		goto ad
	}
	base.MemoryCopy(m, km, Dl, Du)
	kn = km
	goto ad
pH:
	Ds = gu << 2
	if Ds != 0 {
		goto rl
	}
rm:
	*(*int32)(unsafe.Add(a, uint32(b2))) = gu
	Dt = p4 << 2
	if base.B2i32(1073741823 < uint32(aJ))|base.B2i32(2147483645 <= uint32(Dt)) == 0 {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = Dt
	*(*int32)(unsafe.Add(a, uint32(gs)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gs+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pD:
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
px:
	kj = ZI
	goto py
pz:
	gt = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kj)) % 32))
	goto pA
pB:
	Dk = Dj
	goto pC
pE:
	p4 = Dm
	goto pF
pG:
	if aJ == kk {
		goto bK
	}
	if 1073741822 < uint32(gt) {
		goto bV
	}
	dN = kk << 2
	if 2147483644 < uint32(dN) {
		goto bV
	}
	if uint32(aJ) < 8 {
		goto ro
	}
	if 1073741823 < uint32(aJ) {
		goto bV
	}
	if uint32(p4<<2) < 2147483645 {
		goto rp
	}
bV:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn193(m, 4, dN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rq:
	m.StepsLeft = b - 1
	Dr = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Dr != 0 {
		km = Dr
		goto dT
	}
	goto ae
rp:
	if dN == 0 {
		goto rr
	}
	m.StepsLeft = b - 1
	Dq = Fn1064(m, kl, dN)
	a = m.M
	b = m.StepsLeft
	if Dq == 0 {
		goto ae
	}
	kn = Dq
	goto ad
ro:
	if dN == 0 {
		goto rq
	}
	m.StepsLeft = b - 1
	Dn = Fn1061(m, dN)
	a = m.M
	b = m.StepsLeft
	if Dn == 0 {
		goto ae
	}
	km = Dn
	goto dT
rr:
	Do = 0
	m.StepsLeft = b - 1
	Dp = Fn10868(m, 4, Do)
	a = m.M
	b = m.StepsLeft
	if Dp == Do {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, kl)
	a = m.M
	b = m.StepsLeft
	kn = Dp
	goto ad
rl:
	base.MemoryCopy(m, Dl, kl, Ds)
	goto rm
rn:
	m.StepsLeft = b - 1
	Fn1062(m, kl)
	a = m.M
	b = m.StepsLeft
	goto bK
o7:
	b3 = d + 112
	ZL = m.G0
	gv = ZL - 16
	m.G0 = gv
	ZM = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 7 < uint32(aK) {
		goto rs
	}
	ko = aK
rt:
	if ko == -1 {
		goto dU
	}
	if ko != 0 {
		goto ru
	}
	gw = 0
rv:
	if gw == -1 {
		goto dU
	}
	kp = gw + 1
	Dy = 8
	if uint32(Dy) <= uint32(aK) {
		goto rw
	}
	Dz = 0
rx:
	gx = *(*int32)(unsafe.Add(a, uint32(b3+Dz)))
	if uint32(kp) < uint32(gx) {
		goto ry
	}
	DA = d + 116
	kq = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	DB = 7
	if uint32(aK) <= uint32(DB) {
		goto rz
	}
	p5 = aK
rA:
	if 7 <= uint32(gw) {
		goto rB
	}
	if 8 <= uint32(aK) {
		goto rC
	}
bW:
	m.G0 = gv + 16
	ZN = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZO = *(*int32)(unsafe.Add(a, uint32(d)+116))
	p6 = E
	DK = ZN
	DL = ZO
	goto o8
af:
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(b3))) = kp
	goto bW
dV:
	DJ = gx << 2
	if DJ == 0 {
		ks = kr
		goto af
	}
	base.MemoryCopy(m, kr, DA, DJ)
	ks = kr
	goto af
rC:
	DH = gx << 2
	if DH != 0 {
		goto rD
	}
rE:
	*(*int32)(unsafe.Add(a, uint32(b3))) = gx
	DI = p5 << 2
	if base.B2i32(1073741823 < uint32(aK))|base.B2i32(2147483645 <= uint32(DI)) == 0 {
		goto rF
	}
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = DI
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gv+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ry:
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
rs:
	ko = ZM
	goto rt
ru:
	gw = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ko)) % 32))
	goto rv
rw:
	Dz = Dy
	goto rx
rz:
	p5 = DB
	goto rA
rB:
	if aK == kp {
		goto bW
	}
	if 1073741822 < uint32(gw) {
		goto bX
	}
	dO = kp << 2
	if 2147483644 < uint32(dO) {
		goto bX
	}
	if uint32(aK) < 8 {
		goto rG
	}
	if 1073741823 < uint32(aK) {
		goto bX
	}
	if uint32(p5<<2) < 2147483645 {
		goto rH
	}
bX:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn193(m, 4, dO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rI:
	m.StepsLeft = b - 1
	DG = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if DG != 0 {
		kr = DG
		goto dV
	}
	goto ag
rH:
	if dO == 0 {
		goto rJ
	}
	m.StepsLeft = b - 1
	DF = Fn1064(m, kq, dO)
	a = m.M
	b = m.StepsLeft
	if DF == 0 {
		goto ag
	}
	ks = DF
	goto af
rG:
	if dO == 0 {
		goto rI
	}
	m.StepsLeft = b - 1
	DC = Fn1061(m, dO)
	a = m.M
	b = m.StepsLeft
	if DC == 0 {
		goto ag
	}
	kr = DC
	goto dV
rJ:
	DD = 0
	m.StepsLeft = b - 1
	DE = Fn10868(m, 4, DD)
	a = m.M
	b = m.StepsLeft
	if DE == DD {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, kq)
	a = m.M
	b = m.StepsLeft
	ks = DE
	goto af
rD:
	base.MemoryCopy(m, DA, kq, DH)
	goto rE
rF:
	m.StepsLeft = b - 1
	Fn1062(m, kq)
	a = m.M
	b = m.StepsLeft
	goto bW
o9:
	DN = 8
	goto pa
pb:
	DP = dP
	goto pc
pd:
	ZR = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dP) {
		goto rK
	}
	DQ = f5
rL:
	if 7 < uint32(dP) {
		goto rM
	}
	DR = DM
rN:
	D4 = DO
	D5 = DQ
	D6 = DR
	goto pp
rK:
	DQ = ZR
	goto rL
rM:
	DR = E
	goto rN
ah:
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(b4))) = ku
	goto bJ
dW:
	D3 = gA << 2
	if D3 == 0 {
		kx = kw
		goto ah
	}
	base.MemoryCopy(m, kw, DU, D3)
	kx = kw
	goto ah
po:
	D1 = gA << 2
	if D1 != 0 {
		goto rO
	}
rP:
	*(*int32)(unsafe.Add(a, uint32(b4))) = gA
	D2 = p7 << 2
	if base.B2i32(1073741823 < uint32(aL))|base.B2i32(2147483645 <= uint32(D2)) == 0 {
		goto rQ
	}
	*(*int32)(unsafe.Add(a, uint32(gy)+12)) = D2
	*(*int32)(unsafe.Add(a, uint32(gy)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gy+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pk:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pe:
	kt = ZT
	goto pf
pg:
	gz = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kt)) % 32))
	goto ph
pi:
	DT = DS
	goto pj
pl:
	p7 = DV
	goto pm
pn:
	if aL == ku {
		goto bJ
	}
	if 1073741822 < uint32(gz) {
		goto bY
	}
	dQ = ku << 2
	if 2147483644 < uint32(dQ) {
		goto bY
	}
	if uint32(aL) < 8 {
		goto rR
	}
	if 1073741823 < uint32(aL) {
		goto bY
	}
	if uint32(p7<<2) < 2147483645 {
		goto rS
	}
bY:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn193(m, 4, dQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rT:
	m.StepsLeft = b - 1
	D0 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if D0 != 0 {
		kw = D0
		goto dW
	}
	goto ai
rS:
	if dQ == 0 {
		goto rU
	}
	m.StepsLeft = b - 1
	DZ = Fn1064(m, kv, dQ)
	a = m.M
	b = m.StepsLeft
	if DZ == 0 {
		goto ai
	}
	kx = DZ
	goto ah
rR:
	if dQ == 0 {
		goto rT
	}
	m.StepsLeft = b - 1
	DW = Fn1061(m, dQ)
	a = m.M
	b = m.StepsLeft
	if DW == 0 {
		goto ai
	}
	kw = DW
	goto dW
rU:
	DX = 0
	m.StepsLeft = b - 1
	DY = Fn10868(m, 4, DX)
	a = m.M
	b = m.StepsLeft
	if DY == DX {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, kv)
	a = m.M
	b = m.StepsLeft
	kx = DY
	goto ah
rO:
	base.MemoryCopy(m, DU, kv, D1)
	goto rP
rQ:
	m.StepsLeft = b - 1
	Fn1062(m, kv)
	a = m.M
	b = m.StepsLeft
	goto bJ
oO:
	b5 = d + 112
	ZW = m.G0
	gB = ZW - 16
	m.G0 = gB
	ZX = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 7 < uint32(aM) {
		goto rV
	}
	ky = aM
rW:
	if ky == -1 {
		goto dX
	}
	if ky != 0 {
		goto rX
	}
	gC = 0
rY:
	if gC == -1 {
		goto dX
	}
	kz = gC + 1
	D7 = 8
	if uint32(D7) <= uint32(aM) {
		goto rZ
	}
	D8 = 0
r0:
	gD = *(*int32)(unsafe.Add(a, uint32(b5+D8)))
	if uint32(kz) < uint32(gD) {
		goto r1
	}
	D9 = d + 116
	kA = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Ea = 7
	if uint32(aM) <= uint32(Ea) {
		goto r2
	}
	p8 = aM
r3:
	if 7 <= uint32(gC) {
		goto r4
	}
	if 8 <= uint32(aM) {
		goto r5
	}
bZ:
	m.G0 = gB + 16
	ZY = *(*int32)(unsafe.Add(a, uint32(d)+120))
	ZZ = *(*int32)(unsafe.Add(a, uint32(d)+116))
	p9 = E
	Ej = ZY
	Ek = ZZ
	goto oP
aj:
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = kC
	*(*int32)(unsafe.Add(a, uint32(b5))) = kz
	goto bZ
dY:
	Ei = gD << 2
	if Ei == 0 {
		kC = kB
		goto aj
	}
	base.MemoryCopy(m, kB, D9, Ei)
	kC = kB
	goto aj
r5:
	Eg = gD << 2
	if Eg != 0 {
		goto r6
	}
r7:
	*(*int32)(unsafe.Add(a, uint32(b5))) = gD
	Eh = p8 << 2
	if base.B2i32(1073741823 < uint32(aM))|base.B2i32(2147483645 <= uint32(Eh)) == 0 {
		goto r8
	}
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = Eh
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gB+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r1:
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
rV:
	ky = ZX
	goto rW
rX:
	gC = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ky)) % 32))
	goto rY
rZ:
	D8 = D7
	goto r0
r2:
	p8 = Ea
	goto r3
r4:
	if aM == kz {
		goto bZ
	}
	if 1073741822 < uint32(gC) {
		goto b0
	}
	dR = kz << 2
	if 2147483644 < uint32(dR) {
		goto b0
	}
	if uint32(aM) < 8 {
		goto r9
	}
	if 1073741823 < uint32(aM) {
		goto b0
	}
	if uint32(p8<<2) < 2147483645 {
		goto sa
	}
b0:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn193(m, 4, dR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sb:
	m.StepsLeft = b - 1
	Ef = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Ef != 0 {
		kB = Ef
		goto dY
	}
	goto ak
sa:
	if dR == 0 {
		goto sc
	}
	m.StepsLeft = b - 1
	Ee = Fn1064(m, kA, dR)
	a = m.M
	b = m.StepsLeft
	if Ee == 0 {
		goto ak
	}
	kC = Ee
	goto aj
r9:
	if dR == 0 {
		goto sb
	}
	m.StepsLeft = b - 1
	Eb = Fn1061(m, dR)
	a = m.M
	b = m.StepsLeft
	if Eb == 0 {
		goto ak
	}
	kB = Eb
	goto dY
sc:
	Ec = 0
	m.StepsLeft = b - 1
	Ed = Fn10868(m, 4, Ec)
	a = m.M
	b = m.StepsLeft
	if Ed == Ec {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, kA)
	a = m.M
	b = m.StepsLeft
	kC = Ed
	goto aj
r6:
	base.MemoryCopy(m, D9, kA, Eg)
	goto r7
r8:
	m.StepsLeft = b - 1
	Fn1062(m, kA)
	a = m.M
	b = m.StepsLeft
	goto bZ
oQ:
	Em = 8
	goto oR
oS:
	Eo = dS
	goto oT
oU:
	Z2 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dS) {
		goto sd
	}
	Ep = f5
se:
	if 7 < uint32(dS) {
		goto sf
	}
	Eq = El
sg:
	ED = En
	EE = Ep
	EF = Eq
	goto o6
sd:
	Ep = Z2
	goto se
sf:
	Eq = E
	goto sg
al:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = kH
	*(*int32)(unsafe.Add(a, uint32(b6))) = kE
	goto bI
dZ:
	EC = gG << 2
	if EC == 0 {
		kH = kG
		goto al
	}
	base.MemoryCopy(m, kG, Et, EC)
	kH = kG
	goto al
o5:
	EA = gG << 2
	if EA != 0 {
		goto sh
	}
si:
	*(*int32)(unsafe.Add(a, uint32(b6))) = gG
	EB = qa << 2
	if base.B2i32(1073741823 < uint32(aN))|base.B2i32(2147483645 <= uint32(EB)) == 0 {
		goto sj
	}
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = EB
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gE+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o1:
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
oV:
	kD = Z4
	goto oW
oX:
	gF = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kD)) % 32))
	goto oY
oZ:
	Es = Er
	goto o0
o2:
	qa = Eu
	goto o3
o4:
	if aN == kE {
		goto bI
	}
	if 1073741822 < uint32(gF) {
		goto b1
	}
	dT = kE << 2
	if 2147483644 < uint32(dT) {
		goto b1
	}
	if uint32(aN) < 8 {
		goto sk
	}
	if 1073741823 < uint32(aN) {
		goto b1
	}
	if uint32(qa<<2) < 2147483645 {
		goto sl
	}
b1:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn193(m, 4, dT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sm:
	m.StepsLeft = b - 1
	Ez = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Ez != 0 {
		kG = Ez
		goto dZ
	}
	goto am
sl:
	if dT == 0 {
		goto sn
	}
	m.StepsLeft = b - 1
	Ey = Fn1064(m, kF, dT)
	a = m.M
	b = m.StepsLeft
	if Ey == 0 {
		goto am
	}
	kH = Ey
	goto al
sk:
	if dT == 0 {
		goto sm
	}
	m.StepsLeft = b - 1
	Ev = Fn1061(m, dT)
	a = m.M
	b = m.StepsLeft
	if Ev == 0 {
		goto am
	}
	kG = Ev
	goto dZ
sn:
	Ew = 0
	m.StepsLeft = b - 1
	Ex = Fn10868(m, 4, Ew)
	a = m.M
	b = m.StepsLeft
	if Ex == Ew {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, kF)
	a = m.M
	b = m.StepsLeft
	kH = Ex
	goto al
sh:
	base.MemoryCopy(m, Et, kF, EA)
	goto si
sj:
	m.StepsLeft = b - 1
	Fn1062(m, kF)
	a = m.M
	b = m.StepsLeft
	goto bI
ov:
	b7 = d + 112
	Z7 = m.G0
	gH = Z7 - 16
	m.G0 = gH
	Z8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 7 < uint32(aO) {
		goto so
	}
	kI = aO
sp:
	if kI == -1 {
		goto d0
	}
	if kI != 0 {
		goto sq
	}
	gI = 0
sr:
	if gI == -1 {
		goto d0
	}
	kJ = gI + 1
	EG = 8
	if uint32(EG) <= uint32(aO) {
		goto ss
	}
	EH = 0
st:
	gJ = *(*int32)(unsafe.Add(a, uint32(b7+EH)))
	if uint32(kJ) < uint32(gJ) {
		goto su
	}
	EI = d + 116
	kK = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	EJ = 7
	if uint32(aO) <= uint32(EJ) {
		goto sv
	}
	qb = aO
sw:
	if 7 <= uint32(gI) {
		goto sx
	}
	if 8 <= uint32(aO) {
		goto sy
	}
b2:
	m.G0 = gH + 16
	Z9 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	aaa = *(*int32)(unsafe.Add(a, uint32(d)+116))
	qc = E
	ES = Z9
	ET = aaa
	goto ow
an:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = kM
	*(*int32)(unsafe.Add(a, uint32(b7))) = kJ
	goto b2
d1:
	ER = gJ << 2
	if ER == 0 {
		kM = kL
		goto an
	}
	base.MemoryCopy(m, kL, EI, ER)
	kM = kL
	goto an
sy:
	EP = gJ << 2
	if EP != 0 {
		goto sz
	}
sA:
	*(*int32)(unsafe.Add(a, uint32(b7))) = gJ
	EQ = qb << 2
	if base.B2i32(1073741823 < uint32(aO))|base.B2i32(2147483645 <= uint32(EQ)) == 0 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = EQ
	*(*int32)(unsafe.Add(a, uint32(gH)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gH+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
su:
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
so:
	kI = Z8
	goto sp
sq:
	gI = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kI)) % 32))
	goto sr
ss:
	EH = EG
	goto st
sv:
	qb = EJ
	goto sw
sx:
	if aO == kJ {
		goto b2
	}
	if 1073741822 < uint32(gI) {
		goto b3
	}
	dU = kJ << 2
	if 2147483644 < uint32(dU) {
		goto b3
	}
	if uint32(aO) < 8 {
		goto sC
	}
	if 1073741823 < uint32(aO) {
		goto b3
	}
	if uint32(qb<<2) < 2147483645 {
		goto sD
	}
b3:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn193(m, 4, dU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sE:
	m.StepsLeft = b - 1
	EO = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if EO != 0 {
		kL = EO
		goto d1
	}
	goto ao
sD:
	if dU == 0 {
		goto sF
	}
	m.StepsLeft = b - 1
	EN = Fn1064(m, kK, dU)
	a = m.M
	b = m.StepsLeft
	if EN == 0 {
		goto ao
	}
	kM = EN
	goto an
sC:
	if dU == 0 {
		goto sE
	}
	m.StepsLeft = b - 1
	EK = Fn1061(m, dU)
	a = m.M
	b = m.StepsLeft
	if EK == 0 {
		goto ao
	}
	kL = EK
	goto d1
sF:
	EL = 0
	m.StepsLeft = b - 1
	EM = Fn10868(m, 4, EL)
	a = m.M
	b = m.StepsLeft
	if EM == EL {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, kK)
	a = m.M
	b = m.StepsLeft
	kM = EM
	goto an
sz:
	base.MemoryCopy(m, EI, kK, EP)
	goto sA
sB:
	m.StepsLeft = b - 1
	Fn1062(m, kK)
	a = m.M
	b = m.StepsLeft
	goto b2
ox:
	EV = 8
	goto oy
oz:
	EX = dV
	goto oA
oB:
	aad = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if 7 < uint32(dV) {
		goto sG
	}
	EY = f5
sH:
	if 7 < uint32(dV) {
		goto sI
	}
	EZ = EU
sJ:
	Fc = EW
	Fd = EY
	Fe = EZ
	goto oN
sG:
	EY = aad
	goto sH
sI:
	EZ = E
	goto sJ
ap:
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = kR
	*(*int32)(unsafe.Add(a, uint32(b8))) = kO
	goto bH
d2:
	Fb = gM << 2
	if Fb == 0 {
		kR = kQ
		goto ap
	}
	base.MemoryCopy(m, kQ, E2, Fb)
	kR = kQ
	goto ap
oM:
	E9 = gM << 2
	if E9 != 0 {
		goto sK
	}
sL:
	*(*int32)(unsafe.Add(a, uint32(b8))) = gM
	Fa = qd << 2
	if base.B2i32(1073741823 < uint32(aP))|base.B2i32(2147483645 <= uint32(Fa)) == 0 {
		goto sM
	}
	*(*int32)(unsafe.Add(a, uint32(gK)+12)) = Fa
	*(*int32)(unsafe.Add(a, uint32(gK)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gK+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
oI:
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
oC:
	kN = aaf
	goto oD
oE:
	gL = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(kN)) % 32))
	goto oF
oG:
	E1 = E0
	goto oH
oJ:
	qd = E3
	goto oK
oL:
	if aP == kO {
		goto bH
	}
	if 1073741822 < uint32(gL) {
		goto b4
	}
	dW = kO << 2
	if 2147483644 < uint32(dW) {
		goto b4
	}
	if uint32(aP) < 8 {
		goto sN
	}
	if 1073741823 < uint32(aP) {
		goto b4
	}
	if uint32(qd<<2) < 2147483645 {
		goto sO
	}
b4:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn193(m, 4, dW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sP:
	m.StepsLeft = b - 1
	E8 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if E8 != 0 {
		kQ = E8
		goto d2
	}
	goto aq
sO:
	if dW == 0 {
		goto sQ
	}
	m.StepsLeft = b - 1
	E7 = Fn1064(m, kP, dW)
	a = m.M
	b = m.StepsLeft
	if E7 == 0 {
		goto aq
	}
	kR = E7
	goto ap
sN:
	if dW == 0 {
		goto sP
	}
	m.StepsLeft = b - 1
	E4 = Fn1061(m, dW)
	a = m.M
	b = m.StepsLeft
	if E4 == 0 {
		goto aq
	}
	kQ = E4
	goto d2
sQ:
	E5 = 0
	m.StepsLeft = b - 1
	E6 = Fn10868(m, 4, E5)
	a = m.M
	b = m.StepsLeft
	if E6 == E5 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, kP)
	a = m.M
	b = m.StepsLeft
	kR = E6
	goto ap
sK:
	base.MemoryCopy(m, E2, kP, E9)
	goto sL
sM:
	m.StepsLeft = b - 1
	Fn1062(m, kP)
	a = m.M
	b = m.StepsLeft
	goto bH
nQ:
	Ff = aaj
	goto nR
m6:
	qg = aal
	goto m7
m8:
	Fh = aan
	goto m9
nb:
	b9 = qh & 16777215
	if uint32(b9) <= 65535 {
		goto sR
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	aas = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	Fj = *(*int32)(unsafe.Add(a, uint32(bA)+28))
	if uint32(b9) < uint32(Fj) {
		goto sS
	}
	ca = gN - 2
s:
	if uint32(ca) < uint32(gN) {
		goto sT
	}
	Fx = bA
sU:
	aay = *(*int32)(unsafe.Add(a, uint32(Fx)))
	ql = aay
sV:
	if ql&1073741312 == 55296 {
		goto sW
	}
	Fy = 0
sX:
	*(*int32)(unsafe.Add(a, uint32(kT))) = Fy | b9
	goto nc
sR:
	aao = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	aap = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aaq = int32(*(*uint16)(unsafe.Add(a, uint32(aap+int32(uint32(b9)>>5)&524286))))
	aar = *(*int32)(unsafe.Add(a, uint32(aao+(aaq+qh&63)<<2)))
	ql = aar
	goto sV
d3:
	ca = Fw + b9&15
	goto s
sY:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sS:
	aat = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+44)))
	if aat != 0 {
		goto sZ
	}
	Fk = 1020
s0:
	Fl = Fk + int32(uint32(b9)>>14)
	gO = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(gO) <= uint32(Fl) {
		ca = gN - 1
		goto s
	}
	Fm = 1
	Fn = gN - Fm
	gP = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aau = int32(*(*uint16)(unsafe.Add(a, uint32(gP+Fl<<(uint(Fm)%32)))))
	Fo = aau + int32(uint32(b9)>>9)&31
	if uint32(gO) <= uint32(Fo) {
		ca = Fn
		goto s
	}
	qi = int32(uint32(b9) >> 4)
	Fp = qi & 31
	Fq = int32(*(*int16)(unsafe.Add(a, uint32(gP+Fo<<1))))
	Fr = Fq & 65535
	if 0 <= Fq {
		goto s1
	}
	Ft = gN - 1
	qj = Fr&32767 + (qi&24 | int32(uint32(Fp)>>3))
	if uint32(gO) <= uint32(qj) {
		ca = Ft
		goto s
	}
	Fu = qi & 7
	Fv = Fu + qj + 1
	if uint32(gO) <= uint32(Fv) {
		ca = Ft
		goto s
	}
	qk = 1
	aaw = int32(*(*uint16)(unsafe.Add(a, uint32(gP+Fv<<(uint(qk)%32)))))
	aax = int32(*(*uint16)(unsafe.Add(a, uint32(gP+qj<<(uint(qk)%32)))))
	Fw = aaw | aax<<(uint(Fu<<(uint(qk)%32)+2)%32)&196608
	goto d3
sZ:
	if uint32(Fj) < 4097 {
		goto sY
	}
	Fk = 64
	goto s0
s1:
	Fs = Fr + Fp
	if uint32(gO) <= uint32(Fs) {
		ca = Fn
		goto s
	}
	aav = int32(*(*uint16)(unsafe.Add(a, uint32(gP+Fs<<1))))
	Fw = aav
	goto d3
sT:
	Fx = aas + ca<<2
	goto sU
sW:
	Fy = ql << 24
	goto sX
nd:
	af = aaz
	goto ne
nf:
	cY = FB
	goto ng
nh:
	aaB = m.G0
	qm = aaB - 4096
	m.G0 = qm
	FC = 2000000
	if uint32(FC) <= uint32(af) {
		goto s2
	}
	qn = af
s3:
	qo = af - int32(uint32(af)>>1)
	if uint32(qo) < uint32(qn) {
		goto s4
	}
	kU = qo
s5:
	if 1025 <= uint32(kU) {
		goto s6
	}
	m.StepsLeft = b - 1
	Fn448(m, cY, af, qm, 1024, base.B2i32(uint32(af) < 65))
	a = m.M
	b = m.StepsLeft
s7:
	m.G0 = qm + 4096
	goto bC
s8:
	m.StepsLeft = b - 1
	Fn191(m, 4, qp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s2:
	qn = FC
	goto s3
s4:
	kU = qn
	goto s5
s6:
	if 1073741823 < uint32(qo) {
		goto d4
	}
	qp = kU << 2
	if 2147483645 <= uint32(qp) {
		goto d4
	}
	m.StepsLeft = b - 1
	qq = Fn1061(m, qp)
	a = m.M
	b = m.StepsLeft
	if qq == 0 {
		goto s8
	}
	m.StepsLeft = b - 1
	Fn448(m, cY, af, qq, kU, base.B2i32(uint32(af) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, qq)
	a = m.M
	b = m.StepsLeft
	goto s7
ni:
	FD = FB + 4
	goto nj
nl:
	qu = FH
	qv = qr
	qw = gR
	FI = qu
	kV = qv
	FJ = qw
s9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(FJ))) = FI
	if kV == cY {
		FL = cY
		goto ta
	}
	qx = kV - 4
	FK = *(*int32)(unsafe.Add(a, uint32(qx)))
	if uint32(FG) < uint32(int32(uint32(FK)>>24)) {
		qu = FK
		qv = qx
		qw = kV
		FI = qu
		kV = qv
		FJ = qw
		goto s9
	}
	FL = qx + 4
ta:
	*(*int32)(unsafe.Add(a, uint32(FL))) = FE
	goto nm
tb:
	ahp = *(*int32)(unsafe.Add(a, uint32(U)))
	iR = *(*int32)(unsafe.Add(a, uint32(X)))
	ahq = base.B2i32(6 < uint32(iR))
	if 6 < uint32(iR) {
		goto tc
	}
	uL = iR
td:
	if uL != 0 {
		goto te
	}
	T4 = 0
	ahs = m.G0
	cG = ahs - 32
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = T4
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = T4
	Uv = 154618822656
	*(*int64)(unsafe.Add(a, uint32(cG)+24)) = base.I64_extend_i32_u(cG+8) | Uv
	*(*int64)(unsafe.Add(a, uint32(cG)+16)) = base.I64_extend_i32_u(cG+12) | Uv
	m.StepsLeft = b - 1
	Fn197(m, 8389145, cG+16, 21664020)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
no:
	tk = g
	tl = c
	tm = G
	W = e
	tn = R
	eH = h
	hN = k
	to = o
	tp = s
	tq = t
	tr = p
	ts = v
	tt = u
	tu = C
	tv = q
	tw = w
	tx = z
	ty = H
	tz = O
	uM = (base.I64_extend_i32_u(I)-base.I64_extend_i32_u(I&255))<<32 | 83887360
	goto dB
bD:
	Us = base.I64_extend_i32_u(mI)
	tk = s1
	tl = s2
	tm = s3
	W = s4
	tn = s5
	eH = s6
	hN = s7
	to = s8
	tp = s9
	tq = ta
	tr = tb
	ts = tc
	tt = td
	tu = te
	tv = tf
	tw = tg
	tx = th
	ty = ti
	tz = tj
	uM = base.I64_extend_i32_u(mI<<8&65280) | (Us<<32|Us<<16)&-281470698520576
	goto dB
tf:
	s1 = g
	s2 = c
	mI = ak
	s3 = G
	s4 = e
	s5 = R
	s6 = h
	s7 = k
	s8 = o
	s9 = a7
	ta = a8
	tb = p
	tc = v
	td = u
	te = C
	tf = q
	tg = a9
	th = ba
	ti = H
	tj = O
	goto bD
d:
	if 192 <= uint32(ak&255) {
		I = ak
		s = a7
		t = a8
		w = a9
		z = ba
		goto nn
	}
	goto tf
tg:
	sW = int32(uint32(I) >> 13)
	NF = 0
	NG = 1
	NH = -195323
	NI = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if uint32(NI) < uint32(sW) {
		sY = NF
		hM = NH
		sZ = NG
		goto d5
	}
	NJ = NI - sW
	if uint32(NJ) < 2 {
		sY = NF
		hM = NH
		sZ = NG
		goto d5
	}
	aet = *(*int32)(unsafe.Add(a, uint32(S)+24))
	sX = aet + sW<<1
	aeu = int32(*(*uint16)(unsafe.Add(a, uint32(sX))))
	aev = int32(*(*uint16)(unsafe.Add(a, uint32(sX)+2)))
	sY = NJ - 2
	hM = aeu<<16 | aev
	sZ = sX + 4
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sY
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = sZ
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 1
	NK = c + 144
	mF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 65536 <= uint32(mF) {
		goto th
	}
	NL = mF
ti:
	m.StepsLeft = b - 1
	Fn412(m, c+24, NK, NL)
	a = m.M
	b = m.StepsLeft
	NM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aex = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch aex - 1 {
	case 0:
		mG = hM
		goto d6
	case 1:
		s0 = NM
		goto b5
	case 2:
		goto tj
	default:
		ak = hM
		a7 = s
		a8 = t
		a9 = w
		ba = z
		goto d
	}
tk:
	Kh = 0
	Ki = 1
	Kj = -195323
	Kk = *(*int32)(unsafe.Add(a, uint32(S)+28))
	rG = int32(uint32(I) >> 13)
	if uint32(Kk) < uint32(rG) {
		hC = Kj
		hD = Kh
		hE = Ki
		goto d7
	}
	Kl = Kk - rG
	if uint32(Kl) < 2 {
		hC = Kj
		hD = Kh
		hE = Ki
		goto d7
	}
	acM = *(*int32)(unsafe.Add(a, uint32(S)+24))
	rH = acM + rG<<1
	acN = int32(*(*uint16)(unsafe.Add(a, uint32(rH))))
	acO = int32(*(*uint16)(unsafe.Add(a, uint32(rH)+2)))
	hC = acN<<16 | acO
	hD = Kl - 2
	hE = rH + 4
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hD
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hE
	Km = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Km
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 1
	Kn = *(*int32)(unsafe.Add(a, uint32(c)+120))
	es = *(*int32)(unsafe.Add(a, uint32(c)+112))
	acP = base.B2i32(7 < uint32(es))
	if 7 < uint32(es) {
		goto tl
	}
	Ko = es
tm:
	if Ko != 0 {
		goto tn
	}
	Kp = I & 512
to:
	if Kp == 0 {
		goto tp
	}
	ak = hC
	a7 = s
	a8 = t
	a9 = w
	ba = z
	goto d
tq:
	JQ = int32(uint32(I) >> 13)
	acE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(JQ) < uint32(acE) {
		goto tr
	}
	Ur = -844424846244608
ts:
	hz = *(*int32)(unsafe.Add(a, uint32(k)))
	acG = base.B2i32(6 < uint32(hz))
	if 6 < uint32(hz) {
		goto tt
	}
	rC = k
tu:
	J3 = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 6 < uint32(hz) {
		goto tv
	}
	J4 = 6
tw:
	if J3 != J4 {
		goto tx
	}
	acI = m.G0
	hA = acI - 16
	m.G0 = hA
	rD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(a1) {
		goto ty
	}
	eq = a1
tz:
	if eq == -1 {
		goto d8
	}
	if eq != 0 {
		goto tA
	}
	hB = 0
tB:
	if hB == -1 {
		goto d8
	}
	lN = hB + 1
	if uint32(lN) < uint32(eq) {
		goto tC
	}
	lO = *(*int32)(unsafe.Add(a, uint32(e)))
	J6 = 6
	if uint32(a1) <= uint32(J6) {
		goto tD
	}
	rE = a1
tE:
	if 6 <= uint32(hB) {
		goto tF
	}
	if 7 <= uint32(a1) {
		goto tG
	}
b6:
	m.G0 = hA + 16
	acJ = *(*int32)(unsafe.Add(a, uint32(h)))
	acK = *(*int32)(unsafe.Add(a, uint32(e)))
	rF = h
	Kf = acJ
	Kg = acK
tH:
	*(*int64)(unsafe.Add(a, uint32(Kg+Kf<<3))) = Ur
	acL = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = acL + 1
	j = g
	f = c
	ci = G
	r = e
	l = R
	U = h
	X = k
	al = o
	cj = s
	ck = t
	n = p
	x = v
	A = u
	y = C
	am = q
	cl = w
	an = z
	ao = H
	ap = O
	goto i
tI:
	rw = G + 1
	acw = base.I32_div_u_s(rw, int32(4572))
	JA = 18
	JB = base.I32_div_u_s(rw, JA)
	acx = base.I32_rem_u_s(JB&65535, int32(254))
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	acy = base.B2i32(6 < uint32(hw))
	if 6 < uint32(hw) {
		goto tJ
	}
	rx = k
tK:
	JC = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 6 < uint32(hw) {
		goto tL
	}
	JD = 6
tM:
	if JC != JD {
		goto tN
	}
	acA = m.G0
	hx = acA - 16
	m.G0 = hx
	ry = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(a0) {
		goto tO
	}
	eo = a0
tP:
	if eo == -1 {
		goto d9
	}
	if eo != 0 {
		goto tQ
	}
	hy = 0
tR:
	if hy == -1 {
		goto d9
	}
	lJ = hy + 1
	if uint32(lJ) < uint32(eo) {
		goto tS
	}
	lK = *(*int32)(unsafe.Add(a, uint32(e)))
	JF = 6
	if uint32(a0) <= uint32(JF) {
		goto tT
	}
	rz = a0
tU:
	if 6 <= uint32(hy) {
		goto tV
	}
	if 7 <= uint32(a0) {
		goto tW
	}
b7:
	m.G0 = hx + 16
	acB = *(*int32)(unsafe.Add(a, uint32(h)))
	acC = *(*int32)(unsafe.Add(a, uint32(e)))
	rA = h
	JO = acB
	JP = acC
tX:
	*(*int64)(unsafe.Add(a, uint32(JP+JO<<3))) = base.I64_extend_i32_u(acw<<16+(rw-JB*JA)*14+262146|(acx<<8+512)|-33554432)<<32 | 83887360
	acD = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = acD + 1
	j = g
	f = c
	ci = G
	r = e
	l = R
	U = h
	X = k
	al = o
	cj = s
	ck = t
	n = p
	x = v
	A = u
	y = C
	am = q
	cl = w
	an = z
	ao = H
	ap = O
	goto i
ea:
	rq = Ji
	Jj = Jh
tY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(rq)))
	rr = el & 255
	if 192 <= uint32(rr) {
		goto tZ
	}
	Uq = base.I64_extend_i32_u(el)
	oj = base.I64_extend_i32_u(el<<8&65280) | (Uq<<32|Uq<<16)&-281470698520576
b8:
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	acq = base.B2i32(6 < uint32(ht))
	if 6 < uint32(ht) {
		goto t0
	}
	rs = k
t1:
	Jk = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 6 < uint32(ht) {
		goto t2
	}
	Jl = 6
t3:
	if Jk != Jl {
		goto t4
	}
	acs = m.G0
	hu = acs - 16
	m.G0 = hu
	rt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aZ) {
		goto t5
	}
	em = aZ
t6:
	if em == -1 {
		goto eb
	}
	if em != 0 {
		goto t7
	}
	hv = 0
t8:
	if hv == -1 {
		goto eb
	}
	lF = hv + 1
	if uint32(lF) < uint32(em) {
		goto t9
	}
	lG = *(*int32)(unsafe.Add(a, uint32(e)))
	Jn = 6
	if uint32(aZ) <= uint32(Jn) {
		goto ua
	}
	ru = aZ
ub:
	if 6 <= uint32(hv) {
		goto uc
	}
	if 7 <= uint32(aZ) {
		goto ud
	}
b9:
	m.G0 = hu + 16
	act = *(*int32)(unsafe.Add(a, uint32(h)))
	acu = *(*int32)(unsafe.Add(a, uint32(e)))
	rv = h
	Jw = act
	Jx = acu
ue:
	Jy = 4
	*(*int64)(unsafe.Add(a, uint32(Jx+Jw<<3))) = oj
	acv = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = acv + 1
	Jz = Jj - Jy
	if Jz != 0 {
		rq = rq + Jy
		Jj = Jz
		goto tY
	}
	j = g
	f = c
	ci = G
	r = e
	l = R
	U = h
	X = k
	al = o
	cj = s
	ck = t
	n = p
	x = v
	A = u
	y = C
	am = q
	cl = w
	an = z
	ao = H
	ap = O
	goto i
uf:
	rp = *(*int32)(unsafe.Add(a, uint32(S)+16))
	lE = int32(uint32(I) >> 13)
	aco = base.B2i32(uint32(rp) < uint32(gV+lE))
	if uint32(rp) < uint32(gV+lE) {
		goto ug
	}
	Jf = gV << 2
uh:
	acp = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(rp) < uint32(gV+lE) {
		goto ui
	}
	Jg = acp + lE<<2
uj:
	Jh = Jf
	Ji = Jg
	goto ea
uk:
	aaQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+200)))
	if aaQ == 0 {
		goto ul
	}
	aaU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+201)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	c0 = c + 196
	c1 = 8
	aaV = int32(uint32(I)>>(uint(c1)%32)) & 15
	Gq = c + 200
	d5 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	aaW = base.B2i32(uint32(c1) < uint32(d5))
	if uint32(c1) < uint32(d5) {
		goto um
	}
	Gr = c1
un:
	Gs = *(*int32)(unsafe.Add(a, uint32(c0+Gr)))
	if uint32(c1) < uint32(d5) {
		goto uo
	}
	Gt = 8
up:
	if Gs != Gt {
		goto uq
	}
	m.StepsLeft = b - 1
	Fn403(m, c0)
	a = m.M
	b = m.StepsLeft
	aaY = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	aaZ = *(*int32)(unsafe.Add(a, uint32(c0)))
	qI = Gq
	Gw = aaY
	Gx = aaZ
ur:
	*(*uint8)(unsafe.Add(a, uint32(Gx+Gw))) = uint8(aaV)
	aa0 = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = aa0 + 1
	aa1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Gy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 7 < uint32(Gy) {
		goto us
	}
	Gz = Gy
ut:
	if Gz == 0 {
		goto uu
	}
	qY = s
	qZ = t
	q0 = w
uv:
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+196))
	abJ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	abK = base.B2i32(8 < uint32(g8))
	if 8 < uint32(g8) {
		goto uw
	}
	q1 = g8
ux:
	if q1 != 0 {
		goto uy
	}
uz:
	if uint32(g8) < 9 {
		j = g
		f = c
		ci = G
		r = e
		l = R
		U = h
		X = k
		al = o
		cj = qY
		ck = qZ
		n = p
		x = v
		A = u
		y = C
		am = q
		cl = q0
		an = z
		ao = H
		ap = O
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, Hz)
	a = m.M
	b = m.StepsLeft
	j = g
	f = c
	ci = G
	r = e
	l = R
	U = h
	X = k
	al = o
	cj = qY
	ck = qZ
	n = p
	x = v
	A = u
	y = C
	am = q
	cl = q0
	an = z
	ao = H
	ap = O
	goto i
uA:
	F3 = 8
	gW = int32(uint32(I)>>(uint(F3)%32)) & 31
	if gW != 0 {
		goto uB
	}
	F6 = F3
	F7 = 22688712
uC:
	qD = F7
	F8 = F6
uD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahv = *(*int64)(unsafe.Add(a, uint32(qD)))
	gX = *(*int32)(unsafe.Add(a, uint32(k)))
	aaK = base.B2i32(6 < uint32(gX))
	if 6 < uint32(gX) {
		goto uE
	}
	qE = k
uF:
	F9 = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 6 < uint32(gX) {
		goto uG
	}
	Ga = 6
uH:
	if F9 != Ga {
		goto uI
	}
	aaM = m.G0
	gY = aaM - 16
	m.G0 = gY
	qF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aS) {
		goto uJ
	}
	d3 = aS
uK:
	if d3 == -1 {
		goto ec
	}
	if d3 != 0 {
		goto uL
	}
	gZ = 0
uM:
	if gZ == -1 {
		goto ec
	}
	k1 = gZ + 1
	if uint32(k1) < uint32(d3) {
		goto uN
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(e)))
	Gc = 6
	if uint32(aS) <= uint32(Gc) {
		goto uO
	}
	qG = aS
uP:
	if 6 <= uint32(gZ) {
		goto uQ
	}
	if 7 <= uint32(aS) {
		goto uR
	}
ca:
	m.G0 = gY + 16
	aaN = *(*int32)(unsafe.Add(a, uint32(h)))
	aaO = *(*int32)(unsafe.Add(a, uint32(e)))
	qH = h
	Gl = aaN
	Gm = aaO
uS:
	Gn = 8
	*(*int64)(unsafe.Add(a, uint32(Gm+Gl<<3))) = ahv
	aaP = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = aaP + 1
	Go = F8 - Gn
	if Go != 0 {
		qD = qD + Gn
		F8 = Go
		goto uD
	}
	j = g
	f = c
	ci = G
	r = e
	l = R
	U = h
	X = k
	al = o
	cj = s
	ck = t
	n = p
	x = v
	A = u
	y = C
	am = q
	cl = w
	an = z
	ao = H
	ap = O
	goto i
uT:
	gV = int32(uint32(I)>>8) & 31
	if gV != 0 {
		goto uf
	}
	Jh = 4
	Ji = 22688720
	goto ea
uU:
	gS = *(*int32)(unsafe.Add(a, uint32(k)))
	aaC = base.B2i32(6 < uint32(gS))
	if 6 < uint32(gS) {
		goto uV
	}
	qy = k
uW:
	FP = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 6 < uint32(gS) {
		goto uX
	}
	FQ = 6
uY:
	if FP != FQ {
		goto uZ
	}
	aaE = m.G0
	gT = aaE - 16
	m.G0 = gT
	qz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aR) {
		goto u0
	}
	d1 = aR
u1:
	if d1 == -1 {
		goto ed
	}
	if d1 != 0 {
		goto u2
	}
	gU = 0
u3:
	if gU == -1 {
		goto ed
	}
	kW = gU + 1
	if uint32(kW) < uint32(d1) {
		goto u4
	}
	kX = *(*int32)(unsafe.Add(a, uint32(e)))
	FS = 6
	if uint32(aR) <= uint32(FS) {
		goto u5
	}
	qA = aR
u6:
	if 6 <= uint32(gU) {
		goto u7
	}
	if 7 <= uint32(aR) {
		goto u8
	}
cb:
	m.G0 = gT + 16
	aaF = *(*int32)(unsafe.Add(a, uint32(h)))
	aaG = *(*int32)(unsafe.Add(a, uint32(e)))
	qB = h
	F1 = aaF
	F2 = aaG
u9:
	*(*int64)(unsafe.Add(a, uint32(F2+F1<<3))) = -844424846244608
	aaH = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = aaH + 1
	j = g
	f = c
	ci = G
	r = e
	l = R
	U = h
	X = k
	al = o
	cj = s
	ck = t
	n = p
	x = v
	A = u
	y = C
	am = q
	cl = w
	an = z
	ao = H
	ap = O
	goto i
np:
	switch FO - 5 {
	case 0:
		goto uT
	case 1, 8:
		goto uA
	default:
		goto uU
	case 3:
		goto tg
	case 4:
		goto tk
	case 5:
		goto uk
	case 9:
		goto tq
	case 10:
		goto tI
	}
uV:
	qy = h
	goto uW
uX:
	FQ = gS
	goto uY
uZ:
	aaD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(gS) {
		goto va
	}
	FR = e
vb:
	qB = qy
	F1 = FP
	F2 = FR
	goto u9
va:
	FR = aaD
	goto vb
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kW
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(e))) = kZ
	goto cb
ee:
	F0 = aR << 3
	if F0 == 0 {
		kZ = kY
		goto ar
	}
	base.MemoryCopy(m, kY, e, F0)
	kZ = kY
	goto ar
u8:
	FY = qz << 3
	if FY != 0 {
		goto vc
	}
vd:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qz
	FZ = qA << 3
	if base.B2i32(536870911 < uint32(aR))|base.B2i32(2147483641 <= uint32(FZ)) == 0 {
		goto ve
	}
	*(*int32)(unsafe.Add(a, uint32(gT)+12)) = FZ
	*(*int32)(unsafe.Add(a, uint32(gT)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gT+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u4:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u0:
	d1 = qz
	goto u1
u2:
	gU = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(d1)) % 32))
	goto u3
u5:
	qA = FS
	goto u6
u7:
	if aR == kW {
		goto cb
	}
	if 536870910 < uint32(gU) {
		goto cc
	}
	d2 = kW << 3
	if 2147483640 < uint32(d2) {
		goto cc
	}
	if uint32(aR) < 7 {
		goto vf
	}
	if 536870911 < uint32(aR) {
		goto cc
	}
	if uint32(qA<<3) < 2147483641 {
		goto vg
	}
cc:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn193(m, 8, d2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vh:
	m.StepsLeft = b - 1
	FX = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if FX != 0 {
		kY = FX
		goto ee
	}
	goto as
vg:
	if d2 == 0 {
		goto vi
	}
	m.StepsLeft = b - 1
	FW = Fn1064(m, kX, d2)
	a = m.M
	b = m.StepsLeft
	if FW == 0 {
		goto as
	}
	kZ = FW
	goto ar
vf:
	if d2 == 0 {
		goto vh
	}
	m.StepsLeft = b - 1
	FT = Fn1061(m, d2)
	a = m.M
	b = m.StepsLeft
	if FT == 0 {
		goto as
	}
	kY = FT
	goto ee
vi:
	FU = 0
	m.StepsLeft = b - 1
	FV = Fn10868(m, 8, FU)
	a = m.M
	b = m.StepsLeft
	if FV == FU {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, kX)
	a = m.M
	b = m.StepsLeft
	kZ = FV
	goto ar
vc:
	base.MemoryCopy(m, e, kX, FY)
	goto vd
ve:
	m.StepsLeft = b - 1
	Fn1062(m, kX)
	a = m.M
	b = m.StepsLeft
	goto cb
uB:
	qC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k0 = int32(uint32(I) >> 13)
	aaI = base.B2i32(uint32(qC) < uint32(gW+k0))
	if uint32(qC) < uint32(gW+k0) {
		goto vj
	}
	F4 = gW << 3
vk:
	aaJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(qC) < uint32(gW+k0) {
		goto vl
	}
	F5 = aaJ + k0<<3
vm:
	F6 = F4
	F7 = F5
	goto uC
vj:
	F4 = 8
	goto vk
vl:
	F5 = 22688712
	goto vm
uE:
	qE = h
	goto uF
uG:
	Ga = gX
	goto uH
uI:
	aaL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(gX) {
		goto vn
	}
	Gb = e
vo:
	qH = qE
	Gl = F9
	Gm = Gb
	goto uS
vn:
	Gb = aaL
	goto vo
at:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(e))) = k4
	goto ca
ef:
	Gk = aS << 3
	if Gk == 0 {
		k4 = k3
		goto at
	}
	base.MemoryCopy(m, k3, e, Gk)
	k4 = k3
	goto at
uR:
	Gi = qF << 3
	if Gi != 0 {
		goto vp
	}
vq:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qF
	Gj = qG << 3
	if base.B2i32(536870911 < uint32(aS))|base.B2i32(2147483641 <= uint32(Gj)) == 0 {
		goto vr
	}
	*(*int32)(unsafe.Add(a, uint32(gY)+12)) = Gj
	*(*int32)(unsafe.Add(a, uint32(gY)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, gY+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
uN:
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
uJ:
	d3 = qF
	goto uK
uL:
	gZ = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(d3)) % 32))
	goto uM
uO:
	qG = Gc
	goto uP
uQ:
	if aS == k1 {
		goto ca
	}
	if 536870910 < uint32(gZ) {
		goto cd
	}
	d4 = k1 << 3
	if 2147483640 < uint32(d4) {
		goto cd
	}
	if uint32(aS) < 7 {
		goto vs
	}
	if 536870911 < uint32(aS) {
		goto cd
	}
	if uint32(qG<<3) < 2147483641 {
		goto vt
	}
cd:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn193(m, 8, d4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vu:
	m.StepsLeft = b - 1
	Gh = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Gh != 0 {
		k3 = Gh
		goto ef
	}
	goto au
vt:
	if d4 == 0 {
		goto vv
	}
	m.StepsLeft = b - 1
	Gg = Fn1064(m, k2, d4)
	a = m.M
	b = m.StepsLeft
	if Gg == 0 {
		goto au
	}
	k4 = Gg
	goto at
vs:
	if d4 == 0 {
		goto vu
	}
	m.StepsLeft = b - 1
	Gd = Fn1061(m, d4)
	a = m.M
	b = m.StepsLeft
	if Gd == 0 {
		goto au
	}
	k3 = Gd
	goto ef
vv:
	Ge = 0
	m.StepsLeft = b - 1
	Gf = Fn10868(m, 8, Ge)
	a = m.M
	b = m.StepsLeft
	if Gf == Ge {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, k2)
	a = m.M
	b = m.StepsLeft
	k4 = Gf
	goto at
vp:
	base.MemoryCopy(m, e, k2, Gi)
	goto vq
vr:
	m.StepsLeft = b - 1
	Fn1062(m, k2)
	a = m.M
	b = m.StepsLeft
	goto ca
ul:
	Gp = int32(uint32(I) >> 13)
	aaR = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if !(uint32(aaR) <= uint32(Gp)) {
		aaS = *(*int32)(unsafe.Add(a, uint32(S)+12))
		aaT = *(*int32)(unsafe.Add(a, uint32(aaS+Gp<<2)))
		ak = aaT
		a7 = s
		a8 = t
		a9 = w
		ba = z
		goto d
	}
	s1 = g
	s2 = c
	mI = -195323
	s3 = G
	s4 = e
	s5 = R
	s6 = h
	s7 = k
	s8 = o
	s9 = s
	ta = t
	tb = p
	tc = v
	td = u
	te = C
	tf = q
	tg = w
	th = z
	ti = H
	tj = O
	goto bD
um:
	Gr = 4
	goto un
uo:
	Gt = d5
	goto up
uq:
	if uint32(c1) < uint32(d5) {
		goto vw
	}
	Gu = c + 204
vx:
	aaX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(c1) < uint32(d5) {
		goto vy
	}
	Gv = c0
vz:
	qI = Gu
	Gw = Gs
	Gx = Gv
	goto ur
vw:
	Gu = Gq
	goto vx
vy:
	Gv = aaX
	goto vz
us:
	Gz = aa1
	goto ut
uu:
	m.StepsLeft = b - 1
	Fn444(m, g)
	a = m.M
	b = m.StepsLeft
	GA = s
	T = t
vA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qJ = c + 144
	d6 = g + 116
	GB = *(*int32)(unsafe.Add(a, uint32(g)+116))
	aa2 = *(*int32)(unsafe.Add(a, uint32(g)+120))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	if 10 < uint32(d7) {
		goto vB
	}
	g0 = d7
vC:
	if g0 != T+1 {
		goto vD
	}
	if T == -1 {
		goto vE
	}
	aa4 = base.B2i32(10 < uint32(d7))
	if 10 < uint32(d7) {
		goto vF
	}
	GC = 196
vG:
	*(*int32)(unsafe.Add(a, uint32(g+GC))) = T
	if 10 < uint32(d7) {
		goto vH
	}
	GD = d6
vI:
	GE = T<<3 + GD
	aa5 = *(*int32)(unsafe.Add(a, uint32(GE)))
	aa6 = *(*int32)(unsafe.Add(a, uint32(GE)+4))
	m.StepsLeft = b - 1
	Fn449(m, g, aa5, aa6)
	a = m.M
	b = m.StepsLeft
	aa7 = *(*int32)(unsafe.Add(a, uint32(g)+120))
	k5 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aa8 = base.B2i32(10 < uint32(k5))
	if 10 < uint32(k5) {
		goto vJ
	}
	qL = k5
vK:
	if uint32(qL) <= uint32(T) {
		goto vL
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 10 < uint32(k5) {
		goto vM
	}
	GF = d6
vN:
	qN = GF
eg:
	ahw = *(*int64)(unsafe.Add(a, uint32(qN+T<<3)))
	*(*int64)(unsafe.Add(a, uint32(qJ)+4)) = ahw
	*(*int32)(unsafe.Add(a, uint32(qJ))) = 1
vO:
	abg = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if abg != 1 {
		Hy = T
		goto vP
	}
	qO = *(*int32)(unsafe.Add(a, uint32(g)+104))
	GL = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ag = GL & 16777215
	if uint32(ag) <= 4095 {
		goto vQ
	}
	c2 = qO + 36
	g1 = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	abo = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	GQ = *(*int32)(unsafe.Add(a, uint32(c2)+28))
	if uint32(ag) < uint32(GQ) {
		goto vR
	}
	cb = g1 - 2
t:
	if uint32(cb) < uint32(g1) {
		goto vS
	}
	G5 = c2
vT:
	G6 = *(*int32)(unsafe.Add(a, uint32(G5)))
	if G6 != 192 {
		d8 = G6
		goto ce
	}
	abu = *(*int32)(unsafe.Add(a, uint32(g)+100))
	c3 = abu + 36
	g4 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	abv = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	G7 = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	if uint32(ag) < uint32(G7) {
		goto vU
	}
	cc = g4 - 2
u:
	if uint32(cc) < uint32(g4) {
		goto vV
	}
	Hl = c3
vW:
	abB = *(*int32)(unsafe.Add(a, uint32(Hl)))
	d8 = abB
ce:
	if base.B2i32(d8&15 != 10)|base.B2i32(uint32(d8&255) < 192) == 0 {
		goto vX
	}
	Hy = T + 1
vP:
	qY = GA
	qZ = Hy
	q0 = 1
	goto uv
vY:
	m.StepsLeft = b - 1
	Fn237(m, T, qM, 21663840)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vZ:
	m.StepsLeft = b - 1
	Fn237(m, T, g0, 21663824)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vL:
	m.StepsLeft = b - 1
	Fn237(m, T, qL, 21663856)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vE:
	m.StepsLeft = b - 1
	Fn301(m, 25311940, 29, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v0:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = qK + 1
	GH = *(*int32)(unsafe.Add(a, uint32(g)+96))
	aba = *(*int32)(unsafe.Add(a, uint32(GH)+16))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(qK))))
	abb = *(*int32)(unsafe.Add(a, uint32(GH)+4))
	abc = int32(*(*uint16)(unsafe.Add(a, uint32(abb+int32(uint32(k6)>>5)&6))))
	k7 = *(*int32)(unsafe.Add(a, uint32(aba+(k6&63+abc)<<2)))
	if k7&1073741568 == 55552 {
		goto v1
	}
	if k7&1073741312 == 55296 {
		goto v2
	}
	GI = 0
v3:
	GJ = GI | k6
v4:
	m.StepsLeft = b - 1
	Fn449(m, g, GJ, k7)
	a = m.M
	b = m.StepsLeft
	abd = *(*int32)(unsafe.Add(a, uint32(g)+120))
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	abe = base.B2i32(10 < uint32(k8))
	if 10 < uint32(k8) {
		goto v5
	}
	qM = k8
v6:
	if uint32(qM) <= uint32(T) {
		goto vY
	}
	abf = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 10 < uint32(k8) {
		goto v7
	}
	GK = d6
v8:
	qN = GK
	goto eg
v9:
	if uint32(g0) <= uint32(T) {
		goto vZ
	}
	if 10 < uint32(d7) {
		goto wa
	}
	GG = d6
wb:
	qN = GG
	goto eg
vB:
	g0 = aa2
	goto vC
vD:
	if T != g0 {
		goto v9
	}
	qK = *(*int32)(unsafe.Add(a, uint32(g)+88))
	aa3 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if qK != aa3 {
		goto v0
	}
	*(*int32)(unsafe.Add(a, uint32(qJ))) = 0
	goto vO
vF:
	GC = 120
	goto vG
vH:
	GD = GB
	goto vI
vJ:
	qL = aa7
	goto vK
vM:
	GF = aa9
	goto vN
wa:
	GG = GB
	goto wb
v1:
	GJ = k6 | -16777216
	goto v4
v2:
	GI = k7 << 24
	goto v3
v5:
	qM = abd
	goto v6
v7:
	GK = abf
	goto v8
vQ:
	abh = *(*int32)(unsafe.Add(a, uint32(qO)+52))
	GM = GL & 63
	GN = int32(uint32(ag)>>6) << 1
	abi = *(*int32)(unsafe.Add(a, uint32(qO)+40))
	abj = int32(*(*uint16)(unsafe.Add(a, uint32(GN+abi))))
	GO = *(*int32)(unsafe.Add(a, uint32(abh+(GM+abj)<<2)))
	if GO != 192 {
		d8 = GO
		goto ce
	}
	GP = *(*int32)(unsafe.Add(a, uint32(g)+100))
	abk = *(*int32)(unsafe.Add(a, uint32(GP)+52))
	abl = *(*int32)(unsafe.Add(a, uint32(GP)+40))
	abm = int32(*(*uint16)(unsafe.Add(a, uint32(abl+GN))))
	abn = *(*int32)(unsafe.Add(a, uint32(abk+(GM+abm)<<2)))
	d8 = abn
	goto ce
eh:
	cb = G4 + ag&15
	goto t
wc:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vR:
	abp = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+44)))
	if abp != 0 {
		goto wd
	}
	GR = 1020
we:
	GS = GR + int32(uint32(ag)>>14)
	g2 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if uint32(g2) <= uint32(GS) {
		cb = g1 - 1
		goto t
	}
	GT = 1
	GU = g1 - GT
	g3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	abq = int32(*(*uint16)(unsafe.Add(a, uint32(g3+GS<<(uint(GT)%32)))))
	GV = abq + int32(uint32(ag)>>9)&31
	if uint32(g2) <= uint32(GV) {
		cb = GU
		goto t
	}
	qP = int32(uint32(ag) >> 4)
	GW = qP & 31
	GX = int32(*(*int16)(unsafe.Add(a, uint32(g3+GV<<1))))
	GY = GX & 65535
	if 0 <= GX {
		goto wf
	}
	G1 = g1 - 1
	qQ = GY&32767 + (qP&24 | int32(uint32(GW)>>3))
	if uint32(g2) <= uint32(qQ) {
		cb = G1
		goto t
	}
	G2 = qP & 7
	G3 = G2 + qQ + 1
	if uint32(g2) <= uint32(G3) {
		cb = G1
		goto t
	}
	qR = 1
	abs = int32(*(*uint16)(unsafe.Add(a, uint32(g3+G3<<(uint(qR)%32)))))
	abt = int32(*(*uint16)(unsafe.Add(a, uint32(g3+qQ<<(uint(qR)%32)))))
	G4 = abs | abt<<(uint(G2<<(uint(qR)%32)+2)%32)&196608
	goto eh
wd:
	if uint32(GQ) < 4097 {
		goto wc
	}
	GR = 64
	goto we
wf:
	GZ = GY + GW
	if uint32(g2) <= uint32(GZ) {
		cb = GU
		goto t
	}
	abr = int32(*(*uint16)(unsafe.Add(a, uint32(g3+GZ<<1))))
	G4 = abr
	goto eh
vS:
	G5 = abo + cb<<2
	goto vT
ei:
	cc = Hk + ag&15
	goto u
wg:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vU:
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+44)))
	if abw != 0 {
		goto wh
	}
	G8 = 1020
wi:
	G9 = G8 + int32(uint32(ag)>>14)
	g5 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if uint32(g5) <= uint32(G9) {
		cc = g4 - 1
		goto u
	}
	Ha = 1
	Hb = g4 - Ha
	g6 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	abx = int32(*(*uint16)(unsafe.Add(a, uint32(g6+G9<<(uint(Ha)%32)))))
	Hc = abx + int32(uint32(ag)>>9)&31
	if uint32(g5) <= uint32(Hc) {
		cc = Hb
		goto u
	}
	qS = int32(uint32(ag) >> 4)
	Hd = qS & 31
	He = int32(*(*int16)(unsafe.Add(a, uint32(g6+Hc<<1))))
	Hf = He & 65535
	if 0 <= He {
		goto wj
	}
	Hh = g4 - 1
	qT = Hf&32767 + (qS&24 | int32(uint32(Hd)>>3))
	if uint32(g5) <= uint32(qT) {
		cc = Hh
		goto u
	}
	Hi = qS & 7
	Hj = Hi + qT + 1
	if uint32(g5) <= uint32(Hj) {
		cc = Hh
		goto u
	}
	qU = 1
	abz = int32(*(*uint16)(unsafe.Add(a, uint32(g6+Hj<<(uint(qU)%32)))))
	abA = int32(*(*uint16)(unsafe.Add(a, uint32(g6+qT<<(uint(qU)%32)))))
	Hk = abz | abA<<(uint(Hi<<(uint(qU)%32)+2)%32)&196608
	goto ei
wh:
	if uint32(G7) < 4097 {
		goto wg
	}
	G8 = 64
	goto wi
wj:
	Hg = Hf + Hd
	if uint32(g5) <= uint32(Hg) {
		cc = Hb
		goto u
	}
	aby = int32(*(*uint16)(unsafe.Add(a, uint32(g6+Hg<<1))))
	Hk = aby
	goto ei
vV:
	Hl = abv + cc<<2
	goto vW
vX:
	c4 = 8
	abC = int32(uint32(d8)>>(uint(c4)%32)) & 15
	Hm = c + 196
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	abD = base.B2i32(uint32(c4) < uint32(d9))
	if uint32(c4) < uint32(d9) {
		goto wk
	}
	Hn = c4
wl:
	Ho = *(*int32)(unsafe.Add(a, uint32(Hm+Hn)))
	if uint32(c4) < uint32(d9) {
		goto wm
	}
	Hp = 8
wn:
	if Ho != Hp {
		goto wo
	}
	bB = c + 196
	abF = m.G0
	g7 = abF - 16
	m.G0 = g7
	k9 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if 8 < uint32(bC) {
		goto wp
	}
	ea = bC
wq:
	if ea == -1 {
		goto ej
	}
	if ea != 0 {
		goto wr
	}
	la = 0
ws:
	if la == -1 {
		goto ej
	}
	c5 = la + 1
	if uint32(c5) < uint32(ea) {
		goto wt
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bB)))
	Hs = 8
	if uint32(bC) <= uint32(Hs) {
		goto wu
	}
	lb = bC
wv:
	if 8 <= uint32(la) {
		goto ww
	}
	if 9 <= uint32(bC) {
		goto wx
	}
cf:
	m.G0 = g7 + 16
	abG = *(*int32)(unsafe.Add(a, uint32(c)+200))
	abH = *(*int32)(unsafe.Add(a, uint32(c)+196))
	qX = H
	Hu = abG
	Hv = abH
wy:
	*(*uint8)(unsafe.Add(a, uint32(Hv+Hu))) = uint8(abC)
	abI = *(*int32)(unsafe.Add(a, uint32(qX)))
	Hw = 1
	*(*int32)(unsafe.Add(a, uint32(qX))) = abI + Hw
	Hx = T + Hw
	GA = Hx
	T = Hx
	goto vA
wk:
	Hn = 4
	goto wl
wm:
	Hp = d9
	goto wn
wo:
	if uint32(c4) < uint32(d9) {
		goto wz
	}
	Hq = O
wA:
	abE = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(c4) < uint32(d9) {
		goto wB
	}
	Hr = Hm
wC:
	qX = Hq
	Hu = Ho
	Hv = Hr
	goto wy
wz:
	Hq = H
	goto wA
wB:
	Hr = abE
	goto wC
cg:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(bB))) = qW
	goto cf
wD:
	if bC == 0 {
		qW = lc
		goto cg
	}
	base.MemoryCopy(m, lc, bB, bC)
	qW = lc
	goto cg
wx:
	if k9 != 0 {
		goto wE
	}
wF:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = k9
	if 0 <= lb {
		goto wG
	}
	*(*int32)(unsafe.Add(a, uint32(g7)+12)) = lb
	*(*int32)(unsafe.Add(a, uint32(g7)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, g7+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wt:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wp:
	ea = k9
	goto wq
wr:
	la = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ea)) % 32))
	goto ws
wu:
	lb = Hs
	goto wv
ww:
	if bC == c5 {
		goto cf
	}
	if c5 < 0 {
		goto ek
	}
	if 9 <= uint32(bC) {
		goto wH
	}
	m.StepsLeft = b - 1
	lc = Fn1061(m, c5)
	a = m.M
	b = m.StepsLeft
	if lc != 0 {
		goto wD
	}
wI:
	m.StepsLeft = b - 1
	Fn193(m, 1, c5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wH:
	if lb < 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	Ht = Fn1064(m, qV, c5)
	a = m.M
	b = m.StepsLeft
	if Ht == 0 {
		goto wI
	}
	qW = Ht
	goto cg
wE:
	base.MemoryCopy(m, bB, qV, k9)
	goto wF
wG:
	m.StepsLeft = b - 1
	Fn1062(m, qV)
	a = m.M
	b = m.StepsLeft
	goto cf
uw:
	q1 = abJ
	goto ux
uy:
	g9 = aaU << 24
	if 8 < uint32(g8) {
		goto wJ
	}
	HA = c + 196
wK:
	ld = q1
	ha = HA
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abL = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if abL != 0 {
		goto wL
	}
	q2 = 1
	HB = ld - q2
	if HB != 0 {
		ld = HB
		ha = ha + q2
		goto el
	}
	aT = 8637602
	c6 = q2
wM:
	abM = base.B2i32(253 < uint32(c6))
	if 253 < uint32(c6) {
		goto wN
	}
	aj = c6
wO:
	if 8 <= uint32(aj) {
		goto em
	}
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if aj != 1 {
		goto wP
	}
	hb = HC
wQ:
	if 74 <= uint32(hb) {
		goto wR
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	abS = base.B2i32(6 < uint32(hd))
	if 6 < uint32(hd) {
		goto wS
	}
	q7 = k
wT:
	HN = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 6 < uint32(hd) {
		goto wU
	}
	HO = 6
wV:
	if HN != HO {
		goto wW
	}
	abU = m.G0
	he = abU - 16
	m.G0 = he
	q8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aU) {
		goto wX
	}
	eb = aU
wY:
	if eb == -1 {
		goto en
	}
	if eb != 0 {
		goto wZ
	}
	hf = 0
w0:
	if hf == -1 {
		goto en
	}
	lf = hf + 1
	if uint32(lf) < uint32(eb) {
		goto w1
	}
	lg = *(*int32)(unsafe.Add(a, uint32(e)))
	HQ = 6
	if uint32(aU) <= uint32(HQ) {
		goto w2
	}
	q9 = aU
w3:
	if 6 <= uint32(hf) {
		goto w4
	}
	if 7 <= uint32(aU) {
		goto w5
	}
ch:
	m.G0 = he + 16
	abV = *(*int32)(unsafe.Add(a, uint32(h)))
	abW = *(*int32)(unsafe.Add(a, uint32(e)))
	HZ = h
	H0 = abV
	H1 = abW
w6:
	hs = HZ
	lC = H0
	oi = base.I64_extend_i32_u(hb<<16+(g9|131072))<<32 | 83887360
	lD = H1
ci:
	*(*int64)(unsafe.Add(a, uint32(lD+lC<<3))) = oi
	if 253 < uint32(c6) {
		goto w7
	}
	Je = 1
w8:
	acn = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = acn + 1
	if 255 <= uint32(c6) {
		ld = c6 - 254
		ha = Je
		goto el
	}
	goto uz
wJ:
	HA = Hz
	goto wK
wL:
	aT = ha
	c6 = ld
	goto wM
em:
	Iu = 1
	Iv = (aj&Iu+int32(uint32(aj)>>(uint(Iu)%32)))<<16 + 8388608 | g9
	c7 = aj - 2
w9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iw = c7 + 1
	if uint32(aj) <= uint32(Iw) {
		goto xa
	}
	Ix = c7 + aT
	ab5 = int32(*(*uint8)(unsafe.Add(a, uint32(Ix+1))))
	if ab5 == 0 {
		goto xb
	}
xc:
	Iy = c7 + 2
	lr = aT + Iy
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if Iy&1 == 0 {
		goto xd
	}
	IA = Iz
	ls = aT + 1
xe:
	IB = 1
	IC = IA << (uint(IB) % 32)
	ID = 8
	if base.B2i32(ls == lr)|base.B2i32(ls+IB == lr) == 0 {
		goto xf
	}
	IW = ID
	IX = IC
	IY = Iv
xg:
	hp = *(*int32)(unsafe.Add(a, uint32(k)))
	aci = base.B2i32(6 < uint32(hp))
	if 6 < uint32(hp) {
		goto xh
	}
	rm = k
xi:
	IZ = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 6 < uint32(hp) {
		goto xj
	}
	I0 = 6
xk:
	if IZ != I0 {
		goto xl
	}
	ack = m.G0
	hq = ack - 16
	m.G0 = hq
	rn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aY) {
		goto xm
	}
	ej = aY
xn:
	if ej == -1 {
		goto eo
	}
	if ej != 0 {
		goto xo
	}
	hr = 0
xp:
	if hr == -1 {
		goto eo
	}
	ly = hr + 1
	if uint32(ly) < uint32(ej) {
		goto xq
	}
	lz = *(*int32)(unsafe.Add(a, uint32(e)))
	I2 = 6
	if uint32(aY) <= uint32(I2) {
		goto xr
	}
	ro = aY
xs:
	if 6 <= uint32(hr) {
		goto xt
	}
	if 7 <= uint32(aY) {
		goto xu
	}
cj:
	m.G0 = hq + 16
	acl = *(*int32)(unsafe.Add(a, uint32(h)))
	acm = *(*int32)(unsafe.Add(a, uint32(e)))
	Jb = h
	Jc = acl
	Jd = acm
xv:
	hs = Jb
	lC = Jc
	oi = base.I64_extend_i32_u(int32(int64((IX+10)<<(uint(IW)%32))|int64(IY)))<<32 | 83887360
	lD = Jd
	goto ci
wN:
	aj = 254
	goto wO
wP:
	HD = 1
	q3 = aT + HD
	HE = HC
	HF = (aj - HD) & 7
xw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abN = int32(*(*uint8)(unsafe.Add(a, uint32(q3))))
	HG = abN + HE*10
	HH = 1
	HI = HF - HH
	if HI != 0 {
		q3 = q3 + HH
		HE = HG
		HF = HI
		goto xw
	}
	hb = HG
	goto wQ
ep:
	hs = Ir
	lC = Is
	oi = base.I64_extend_i32_u(le-HJ*q5+abO<<16+7602178|(abP<<8+512)|g9)<<32 | 83887360
	lD = It
	goto ci
xx:
	ab2 = m.G0
	hj = ab2 - 16
	m.G0 = hj
	rd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aW) {
		goto xy
	}
	ef = aW
xz:
	if ef == -1 {
		goto eq
	}
	if ef != 0 {
		goto xA
	}
	hk = 0
xB:
	if hk == -1 {
		goto eq
	}
	ln = hk + 1
	if uint32(ln) < uint32(ef) {
		goto xC
	}
	lo = *(*int32)(unsafe.Add(a, uint32(e)))
	Ii = 6
	if uint32(aW) <= uint32(Ii) {
		goto xD
	}
	re = aW
xE:
	if 6 <= uint32(hk) {
		goto xF
	}
	if 7 <= uint32(aW) {
		goto xG
	}
ck:
	m.G0 = hj + 16
	ab3 = *(*int32)(unsafe.Add(a, uint32(h)))
	ab4 = *(*int32)(unsafe.Add(a, uint32(e)))
	Ir = h
	Is = ab3
	It = ab4
	goto ep
xH:
	H2 = base.I32_div_u_s(q4&65535, int32(254))
	hg = *(*int32)(unsafe.Add(a, uint32(k)))
	abX = base.B2i32(6 < uint32(hg))
	if 6 < uint32(hg) {
		goto xI
	}
	ra = k
xJ:
	H3 = *(*int32)(unsafe.Add(a, uint32(ra)))
	if 6 < uint32(hg) {
		goto xK
	}
	H4 = 6
xL:
	if H3 != H4 {
		goto xM
	}
	abZ = m.G0
	hh = abZ - 16
	m.G0 = hh
	rb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aV) {
		goto xN
	}
	ed = aV
xO:
	if ed == -1 {
		goto er
	}
	if ed != 0 {
		goto xP
	}
	hi = 0
xQ:
	if hi == -1 {
		goto er
	}
	lj = hi + 1
	if uint32(lj) < uint32(ed) {
		goto xR
	}
	lk = *(*int32)(unsafe.Add(a, uint32(e)))
	H6 = 6
	if uint32(aV) <= uint32(H6) {
		goto xS
	}
	rc = aV
xT:
	if 6 <= uint32(hi) {
		goto xU
	}
	if 7 <= uint32(aV) {
		goto xV
	}
cl:
	m.G0 = hh + 16
	ab0 = *(*int32)(unsafe.Add(a, uint32(h)))
	ab1 = *(*int32)(unsafe.Add(a, uint32(e)))
	If = h
	Ig = ab0
	Ih = ab1
xW:
	hs = If
	lC = Ig
	oi = base.I64_extend_i32_u((q4+H2<<1)<<8&65280+512|(H2<<16+4980736)|g9)<<32 | 83887360
	lD = Ih
	goto ci
wR:
	q4 = hb - 74
	if uint32(q4) < 10160 {
		goto xH
	}
	le = hb - 10234
	if 1032256 <= uint32(le) {
		goto em
	}
	q5 = 254
	HJ = base.I32_div_u_s(le, q5)
	abO = base.I32_div_u_s(le, int32(64516))
	abP = base.I32_rem_u_s(HJ&65535, q5)
	hc = *(*int32)(unsafe.Add(a, uint32(k)))
	abQ = base.B2i32(6 < uint32(hc))
	if 6 < uint32(hc) {
		goto xX
	}
	q6 = k
xY:
	HK = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 6 < uint32(hc) {
		goto xZ
	}
	HL = 6
x0:
	if HK == HL {
		goto xx
	}
	abR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hc) {
		goto x1
	}
	HM = e
x2:
	Ir = q6
	Is = HK
	It = HM
	goto ep
xX:
	q6 = h
	goto xY
xZ:
	HL = hc
	goto x0
x1:
	HM = abR
	goto x2
wS:
	q7 = h
	goto wT
wU:
	HO = hd
	goto wV
wW:
	abT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hd) {
		goto x3
	}
	HP = e
x4:
	HZ = q7
	H0 = HN
	H1 = HP
	goto w6
x3:
	HP = abT
	goto x4
av:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lf
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(e))) = li
	goto ch
es:
	HY = aU << 3
	if HY == 0 {
		li = lh
		goto av
	}
	base.MemoryCopy(m, lh, e, HY)
	li = lh
	goto av
w5:
	HW = q8 << 3
	if HW != 0 {
		goto x5
	}
x6:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q8
	HX = q9 << 3
	if base.B2i32(536870911 < uint32(aU))|base.B2i32(2147483641 <= uint32(HX)) == 0 {
		goto x7
	}
	*(*int32)(unsafe.Add(a, uint32(he)+12)) = HX
	*(*int32)(unsafe.Add(a, uint32(he)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, he+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w1:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
en:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wX:
	eb = q8
	goto wY
wZ:
	hf = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eb)) % 32))
	goto w0
w2:
	q9 = HQ
	goto w3
w4:
	if aU == lf {
		goto ch
	}
	if 536870910 < uint32(hf) {
		goto cm
	}
	ec = lf << 3
	if 2147483640 < uint32(ec) {
		goto cm
	}
	if uint32(aU) < 7 {
		goto x8
	}
	if 536870911 < uint32(aU) {
		goto cm
	}
	if uint32(q9<<3) < 2147483641 {
		goto x9
	}
cm:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn193(m, 8, ec)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ya:
	m.StepsLeft = b - 1
	HV = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if HV != 0 {
		lh = HV
		goto es
	}
	goto aw
x9:
	if ec == 0 {
		goto yb
	}
	m.StepsLeft = b - 1
	HU = Fn1064(m, lg, ec)
	a = m.M
	b = m.StepsLeft
	if HU == 0 {
		goto aw
	}
	li = HU
	goto av
x8:
	if ec == 0 {
		goto ya
	}
	m.StepsLeft = b - 1
	HR = Fn1061(m, ec)
	a = m.M
	b = m.StepsLeft
	if HR == 0 {
		goto aw
	}
	lh = HR
	goto es
yb:
	HS = 0
	m.StepsLeft = b - 1
	HT = Fn10868(m, 8, HS)
	a = m.M
	b = m.StepsLeft
	if HT == HS {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, lg)
	a = m.M
	b = m.StepsLeft
	li = HT
	goto av
x5:
	base.MemoryCopy(m, e, lg, HW)
	goto x6
x7:
	m.StepsLeft = b - 1
	Fn1062(m, lg)
	a = m.M
	b = m.StepsLeft
	goto ch
xI:
	ra = h
	goto xJ
xK:
	H4 = hg
	goto xL
xM:
	abY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hg) {
		goto yc
	}
	H5 = e
yd:
	If = ra
	Ig = H3
	Ih = H5
	goto xW
yc:
	H5 = abY
	goto yd
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(e))) = lm
	goto cl
et:
	Ie = aV << 3
	if Ie == 0 {
		lm = ll
		goto ax
	}
	base.MemoryCopy(m, ll, e, Ie)
	lm = ll
	goto ax
xV:
	Ic = rb << 3
	if Ic != 0 {
		goto ye
	}
yf:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rb
	Id = rc << 3
	if base.B2i32(536870911 < uint32(aV))|base.B2i32(2147483641 <= uint32(Id)) == 0 {
		goto yg
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = Id
	*(*int32)(unsafe.Add(a, uint32(hh)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hh+8, 22688760, 25336000)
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
er:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xN:
	ed = rb
	goto xO
xP:
	hi = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ed)) % 32))
	goto xQ
xS:
	rc = H6
	goto xT
xU:
	if aV == lj {
		goto cl
	}
	if 536870910 < uint32(hi) {
		goto cn
	}
	ee = lj << 3
	if 2147483640 < uint32(ee) {
		goto cn
	}
	if uint32(aV) < 7 {
		goto yh
	}
	if 536870911 < uint32(aV) {
		goto cn
	}
	if uint32(rc<<3) < 2147483641 {
		goto yi
	}
cn:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn193(m, 8, ee)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yj:
	m.StepsLeft = b - 1
	Ib = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Ib != 0 {
		ll = Ib
		goto et
	}
	goto ay
yi:
	if ee == 0 {
		goto yk
	}
	m.StepsLeft = b - 1
	Ia = Fn1064(m, lk, ee)
	a = m.M
	b = m.StepsLeft
	if Ia == 0 {
		goto ay
	}
	lm = Ia
	goto ax
yh:
	if ee == 0 {
		goto yj
	}
	m.StepsLeft = b - 1
	H7 = Fn1061(m, ee)
	a = m.M
	b = m.StepsLeft
	if H7 == 0 {
		goto ay
	}
	ll = H7
	goto et
yk:
	H8 = 0
	m.StepsLeft = b - 1
	H9 = Fn10868(m, 8, H8)
	a = m.M
	b = m.StepsLeft
	if H9 == H8 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, lk)
	a = m.M
	b = m.StepsLeft
	lm = H9
	goto ax
ye:
	base.MemoryCopy(m, e, lk, Ic)
	goto yf
yg:
	m.StepsLeft = b - 1
	Fn1062(m, lk)
	a = m.M
	b = m.StepsLeft
	goto cl
az:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ln
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(e))) = lq
	goto ck
eu:
	Iq = aW << 3
	if Iq == 0 {
		lq = lp
		goto az
	}
	base.MemoryCopy(m, lp, e, Iq)
	lq = lp
	goto az
xG:
	Io = rd << 3
	if Io != 0 {
		goto yl
	}
ym:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rd
	Ip = re << 3
	if base.B2i32(536870911 < uint32(aW))|base.B2i32(2147483641 <= uint32(Ip)) == 0 {
		goto yn
	}
	*(*int32)(unsafe.Add(a, uint32(hj)+12)) = Ip
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hj+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xC:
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
xy:
	ef = rd
	goto xz
xA:
	hk = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ef)) % 32))
	goto xB
xD:
	re = Ii
	goto xE
xF:
	if aW == ln {
		goto ck
	}
	if 536870910 < uint32(hk) {
		goto co
	}
	eg = ln << 3
	if 2147483640 < uint32(eg) {
		goto co
	}
	if uint32(aW) < 7 {
		goto yo
	}
	if 536870911 < uint32(aW) {
		goto co
	}
	if uint32(re<<3) < 2147483641 {
		goto yp
	}
co:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn193(m, 8, eg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yq:
	m.StepsLeft = b - 1
	In = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if In != 0 {
		lp = In
		goto eu
	}
	goto aA
yp:
	if eg == 0 {
		goto yr
	}
	m.StepsLeft = b - 1
	Im = Fn1064(m, lo, eg)
	a = m.M
	b = m.StepsLeft
	if Im == 0 {
		goto aA
	}
	lq = Im
	goto az
yo:
	if eg == 0 {
		goto yq
	}
	m.StepsLeft = b - 1
	Ij = Fn1061(m, eg)
	a = m.M
	b = m.StepsLeft
	if Ij == 0 {
		goto aA
	}
	lp = Ij
	goto eu
yr:
	Ik = 0
	m.StepsLeft = b - 1
	Il = Fn10868(m, 8, Ik)
	a = m.M
	b = m.StepsLeft
	if Il == Ik {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, lo)
	a = m.M
	b = m.StepsLeft
	lq = Il
	goto az
yl:
	base.MemoryCopy(m, e, lo, Io)
	goto ym
yn:
	m.StepsLeft = b - 1
	Fn1062(m, lo)
	a = m.M
	b = m.StepsLeft
	goto ck
xa:
	ab9 = m.G0
	ce = ab9 - 32
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = Iw
	Up = 154618822656
	*(*int64)(unsafe.Add(a, uint32(ce)+24)) = base.I64_extend_i32_u(ce+8) | Up
	*(*int64)(unsafe.Add(a, uint32(ce)+16)) = base.I64_extend_i32_u(ce+12) | Up
	m.StepsLeft = b - 1
	Fn197(m, 8389145, ce+16, 21663988)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xd:
	ab8 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	IA = ab8 + Iz*10
	ls = aT + 2
	goto xe
ys:
	ab7 = m.G0
	cd = ab7 - 32
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = c7
	Uo = 154618822656
	*(*int64)(unsafe.Add(a, uint32(cd)+24)) = base.I64_extend_i32_u(cd+8) | Uo
	*(*int64)(unsafe.Add(a, uint32(cd)+16)) = base.I64_extend_i32_u(cd+12) | Uo
	m.StepsLeft = b - 1
	Fn197(m, 8389145, cd+16, 21664004)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xb:
	if uint32(aj) <= uint32(c7) {
		goto ys
	}
	ab6 = int32(*(*uint8)(unsafe.Add(a, uint32(Ix))))
	if ab6 == 0 {
		c7 = c7 - 2
		goto w9
	}
	goto xc
xf:
	lt = ID
	hl = ls
	IE = IC
	rf = Iv
yt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IF = IE + 11
	aca = int32(*(*uint8)(unsafe.Add(a, uint32(hl+1))))
	acb = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	if lt == 0 {
		goto yu
	}
	rk = int32(int64(IF<<(uint(lt)%32)) | int64(rf))
	rl = lt - 8
yv:
	IU = (acb*10 + aca) << 1
	IV = hl + 2
	if lr != IV {
		goto yw
	}
yx:
	IW = rl & 31
	IX = IU
	IY = rk
	goto xg
yu:
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	acc = base.B2i32(6 < uint32(hm))
	if 6 < uint32(hm) {
		goto yy
	}
	rg = k
yz:
	IG = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 6 < uint32(hm) {
		goto yA
	}
	IH = 6
yB:
	if IG != IH {
		goto yC
	}
	ace = m.G0
	hn = ace - 16
	m.G0 = hn
	rh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 6 < uint32(aX) {
		goto yD
	}
	eh = aX
yE:
	if eh == -1 {
		goto ev
	}
	if eh != 0 {
		goto yF
	}
	ho = 0
yG:
	if ho == -1 {
		goto ev
	}
	lu = ho + 1
	if uint32(lu) < uint32(eh) {
		goto yH
	}
	lv = *(*int32)(unsafe.Add(a, uint32(e)))
	IJ = 6
	if uint32(aX) <= uint32(IJ) {
		goto yI
	}
	ri = aX
yJ:
	if 6 <= uint32(ho) {
		goto yK
	}
	if 7 <= uint32(aX) {
		goto yL
	}
cp:
	m.G0 = hn + 16
	acf = *(*int32)(unsafe.Add(a, uint32(h)))
	acg = *(*int32)(unsafe.Add(a, uint32(e)))
	rj = h
	IS = acf
	IT = acg
yM:
	*(*int64)(unsafe.Add(a, uint32(IT+IS<<3))) = base.I64_extend_i32_u(IF|rf)<<32 | 83887360
	ach = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = ach + 1
	rk = g9
	rl = 16
	goto yv
yy:
	rg = h
	goto yz
yA:
	IH = hm
	goto yB
yC:
	acd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hm) {
		goto yN
	}
	II = e
yO:
	rj = rg
	IS = IG
	IT = II
	goto yM
yN:
	II = acd
	goto yO
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lu
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(e))) = lx
	goto cp
ew:
	IR = aX << 3
	if IR == 0 {
		lx = lw
		goto aB
	}
	base.MemoryCopy(m, lw, e, IR)
	lx = lw
	goto aB
yL:
	IP = rh << 3
	if IP != 0 {
		goto yP
	}
yQ:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rh
	IQ = ri << 3
	if base.B2i32(536870911 < uint32(aX))|base.B2i32(2147483641 <= uint32(IQ)) == 0 {
		goto yR
	}
	*(*int32)(unsafe.Add(a, uint32(hn)+12)) = IQ
	*(*int32)(unsafe.Add(a, uint32(hn)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hn+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yH:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yD:
	eh = rh
	goto yE
yF:
	ho = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eh)) % 32))
	goto yG
yI:
	ri = IJ
	goto yJ
yK:
	if aX == lu {
		goto cp
	}
	if 536870910 < uint32(ho) {
		goto cq
	}
	ei = lu << 3
	if 2147483640 < uint32(ei) {
		goto cq
	}
	if uint32(aX) < 7 {
		goto yS
	}
	if 536870911 < uint32(aX) {
		goto cq
	}
	if uint32(ri<<3) < 2147483641 {
		goto yT
	}
cq:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn193(m, 8, ei)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yU:
	m.StepsLeft = b - 1
	IO = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if IO != 0 {
		lw = IO
		goto ew
	}
	goto aC
yT:
	if ei == 0 {
		goto yV
	}
	m.StepsLeft = b - 1
	IN = Fn1064(m, lv, ei)
	a = m.M
	b = m.StepsLeft
	if IN == 0 {
		goto aC
	}
	lx = IN
	goto aB
yS:
	if ei == 0 {
		goto yU
	}
	m.StepsLeft = b - 1
	IK = Fn1061(m, ei)
	a = m.M
	b = m.StepsLeft
	if IK == 0 {
		goto aC
	}
	lw = IK
	goto ew
yV:
	IL = 0
	m.StepsLeft = b - 1
	IM = Fn10868(m, 8, IL)
	a = m.M
	b = m.StepsLeft
	if IM == IL {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, lv)
	a = m.M
	b = m.StepsLeft
	lx = IM
	goto aB
yP:
	base.MemoryCopy(m, e, lv, IP)
	goto yQ
yR:
	m.StepsLeft = b - 1
	Fn1062(m, lv)
	a = m.M
	b = m.StepsLeft
	goto cp
yw:
	if lr != hl+3 {
		lt = rl
		hl = IV
		IE = IU
		rf = rk
		goto yt
	}
	goto yx
xh:
	rm = h
	goto xi
xj:
	I0 = hp
	goto xk
xl:
	acj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hp) {
		goto yW
	}
	I1 = e
yX:
	Jb = rm
	Jc = IZ
	Jd = I1
	goto xv
yW:
	I1 = acj
	goto yX
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ly
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(e))) = lB
	goto cj
ex:
	Ja = aY << 3
	if Ja == 0 {
		lB = lA
		goto aD
	}
	base.MemoryCopy(m, lA, e, Ja)
	lB = lA
	goto aD
xu:
	I8 = rn << 3
	if I8 != 0 {
		goto yY
	}
yZ:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rn
	I9 = ro << 3
	if base.B2i32(536870911 < uint32(aY))|base.B2i32(2147483641 <= uint32(I9)) == 0 {
		goto y0
	}
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = I9
	*(*int32)(unsafe.Add(a, uint32(hq)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hq+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xq:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xm:
	ej = rn
	goto xn
xo:
	hr = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ej)) % 32))
	goto xp
xr:
	ro = I2
	goto xs
xt:
	if aY == ly {
		goto cj
	}
	if 536870910 < uint32(hr) {
		goto cr
	}
	ek = ly << 3
	if 2147483640 < uint32(ek) {
		goto cr
	}
	if uint32(aY) < 7 {
		goto y1
	}
	if 536870911 < uint32(aY) {
		goto cr
	}
	if uint32(ro<<3) < 2147483641 {
		goto y2
	}
cr:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn193(m, 8, ek)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y3:
	m.StepsLeft = b - 1
	I7 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if I7 != 0 {
		lA = I7
		goto ex
	}
	goto aE
y2:
	if ek == 0 {
		goto y4
	}
	m.StepsLeft = b - 1
	I6 = Fn1064(m, lz, ek)
	a = m.M
	b = m.StepsLeft
	if I6 == 0 {
		goto aE
	}
	lB = I6
	goto aD
y1:
	if ek == 0 {
		goto y3
	}
	m.StepsLeft = b - 1
	I3 = Fn1061(m, ek)
	a = m.M
	b = m.StepsLeft
	if I3 == 0 {
		goto aE
	}
	lA = I3
	goto ex
y4:
	I4 = 0
	m.StepsLeft = b - 1
	I5 = Fn10868(m, 8, I4)
	a = m.M
	b = m.StepsLeft
	if I5 == I4 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, lz)
	a = m.M
	b = m.StepsLeft
	lB = I5
	goto aD
yY:
	base.MemoryCopy(m, e, lz, I8)
	goto yZ
y0:
	m.StepsLeft = b - 1
	Fn1062(m, lz)
	a = m.M
	b = m.StepsLeft
	goto cj
w7:
	Je = aT + 254
	goto w8
ug:
	Jf = 4
	goto uh
ui:
	Jg = 22688720
	goto uj
y5:
	if el&15 != 2 {
		oj = -844424846244608
		goto b8
	}
	oj = base.I64_extend_i32_u(el & -256)
	goto b8
y6:
	oj = (base.I64_extend_i32_u(el)-base.I64_extend_i32_u(rr))<<32 | 83887360
	goto b8
tZ:
	switch rr - 193 {
	case 0, 10:
		goto y6
	default:
		goto y5
	}
t0:
	rs = h
	goto t1
t2:
	Jl = ht
	goto t3
t4:
	acr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(ht) {
		goto y7
	}
	Jm = e
y8:
	rv = rs
	Jw = Jk
	Jx = Jm
	goto ue
y7:
	Jm = acr
	goto y8
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lF
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(e))) = lI
	goto b9
ey:
	Jv = aZ << 3
	if Jv == 0 {
		lI = lH
		goto aF
	}
	base.MemoryCopy(m, lH, e, Jv)
	lI = lH
	goto aF
ud:
	Jt = rt << 3
	if Jt != 0 {
		goto y9
	}
za:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rt
	Ju = ru << 3
	if base.B2i32(536870911 < uint32(aZ))|base.B2i32(2147483641 <= uint32(Ju)) == 0 {
		goto zb
	}
	*(*int32)(unsafe.Add(a, uint32(hu)+12)) = Ju
	*(*int32)(unsafe.Add(a, uint32(hu)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hu+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t9:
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
t5:
	em = rt
	goto t6
t7:
	hv = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(em)) % 32))
	goto t8
ua:
	ru = Jn
	goto ub
uc:
	if aZ == lF {
		goto b9
	}
	if 536870910 < uint32(hv) {
		goto cs
	}
	en = lF << 3
	if 2147483640 < uint32(en) {
		goto cs
	}
	if uint32(aZ) < 7 {
		goto zc
	}
	if 536870911 < uint32(aZ) {
		goto cs
	}
	if uint32(ru<<3) < 2147483641 {
		goto zd
	}
cs:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn193(m, 8, en)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ze:
	m.StepsLeft = b - 1
	Js = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Js != 0 {
		lH = Js
		goto ey
	}
	goto aG
zd:
	if en == 0 {
		goto zf
	}
	m.StepsLeft = b - 1
	Jr = Fn1064(m, lG, en)
	a = m.M
	b = m.StepsLeft
	if Jr == 0 {
		goto aG
	}
	lI = Jr
	goto aF
zc:
	if en == 0 {
		goto ze
	}
	m.StepsLeft = b - 1
	Jo = Fn1061(m, en)
	a = m.M
	b = m.StepsLeft
	if Jo == 0 {
		goto aG
	}
	lH = Jo
	goto ey
zf:
	Jp = 0
	m.StepsLeft = b - 1
	Jq = Fn10868(m, 8, Jp)
	a = m.M
	b = m.StepsLeft
	if Jq == Jp {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, lG)
	a = m.M
	b = m.StepsLeft
	lI = Jq
	goto aF
y9:
	base.MemoryCopy(m, e, lG, Jt)
	goto za
zb:
	m.StepsLeft = b - 1
	Fn1062(m, lG)
	a = m.M
	b = m.StepsLeft
	goto b9
tJ:
	rx = h
	goto tK
tL:
	JD = hw
	goto tM
tN:
	acz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hw) {
		goto zg
	}
	JE = e
zh:
	rA = rx
	JO = JC
	JP = JE
	goto tX
zg:
	JE = acz
	goto zh
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lJ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(e))) = lM
	goto b7
ez:
	JN = a0 << 3
	if JN == 0 {
		lM = lL
		goto aH
	}
	base.MemoryCopy(m, lL, e, JN)
	lM = lL
	goto aH
tW:
	JL = ry << 3
	if JL != 0 {
		goto zi
	}
zj:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ry
	JM = rz << 3
	if base.B2i32(536870911 < uint32(a0))|base.B2i32(2147483641 <= uint32(JM)) == 0 {
		goto zk
	}
	*(*int32)(unsafe.Add(a, uint32(hx)+12)) = JM
	*(*int32)(unsafe.Add(a, uint32(hx)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hx+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tS:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tO:
	eo = ry
	goto tP
tQ:
	hy = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eo)) % 32))
	goto tR
tT:
	rz = JF
	goto tU
tV:
	if a0 == lJ {
		goto b7
	}
	if 536870910 < uint32(hy) {
		goto ct
	}
	ep = lJ << 3
	if 2147483640 < uint32(ep) {
		goto ct
	}
	if uint32(a0) < 7 {
		goto zl
	}
	if 536870911 < uint32(a0) {
		goto ct
	}
	if uint32(rz<<3) < 2147483641 {
		goto zm
	}
ct:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn193(m, 8, ep)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zn:
	m.StepsLeft = b - 1
	JK = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if JK != 0 {
		lL = JK
		goto ez
	}
	goto aI
zm:
	if ep == 0 {
		goto zo
	}
	m.StepsLeft = b - 1
	JJ = Fn1064(m, lK, ep)
	a = m.M
	b = m.StepsLeft
	if JJ == 0 {
		goto aI
	}
	lM = JJ
	goto aH
zl:
	if ep == 0 {
		goto zn
	}
	m.StepsLeft = b - 1
	JG = Fn1061(m, ep)
	a = m.M
	b = m.StepsLeft
	if JG == 0 {
		goto aI
	}
	lL = JG
	goto ez
zo:
	JH = 0
	m.StepsLeft = b - 1
	JI = Fn10868(m, 8, JH)
	a = m.M
	b = m.StepsLeft
	if JI == JH {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, lK)
	a = m.M
	b = m.StepsLeft
	lM = JI
	goto aH
zi:
	base.MemoryCopy(m, e, lK, JL)
	goto zj
zk:
	m.StepsLeft = b - 1
	Fn1062(m, lK)
	a = m.M
	b = m.StepsLeft
	goto b7
tr:
	acF = *(*int32)(unsafe.Add(a, uint32(S)))
	ok = *(*int64)(unsafe.Add(a, uint32(acF+JQ<<3)))
	JR = 255
	rB = base.I32_wrap_i64(ok)
	JS = base.I32_wrap_i64(int64(uint64(ok)>>40))&JR + (G-rB>>8)*(rB&127) - 2
	JT = base.I32_div_s(JS, int32(254))
	JU = JT + base.I32_wrap_i64(int64(uint64(ok)>>48))&JR
	if rB&128 == 0 {
		goto zp
	}
	JY = JU - 4
	JZ = 251
	J0 = base.I32_div_s(JY, JZ)
	J1 = J0
	J2 = (JY-J0*JZ)<<16 + 262144
zq:
	Ur = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ok)>>32))&-16777216+J1<<24|(J2|((JS-JT*254)<<8+512)))<<32 | 83887360
	goto ts
zp:
	JV = JU - 2
	JW = 254
	JX = base.I32_div_s(JV, JW)
	J1 = JX
	J2 = (JV-JX*JW)<<16 + 131072
	goto zq
tt:
	rC = h
	goto tu
tv:
	J4 = hz
	goto tw
tx:
	acH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 6 < uint32(hz) {
		goto zr
	}
	J5 = e
zs:
	rF = rC
	Kf = J3
	Kg = J5
	goto tH
zr:
	J5 = acH
	goto zs
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lN
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(e))) = lQ
	goto b6
eA:
	Ke = a1 << 3
	if Ke == 0 {
		lQ = lP
		goto aJ
	}
	base.MemoryCopy(m, lP, e, Ke)
	lQ = lP
	goto aJ
tG:
	Kc = rD << 3
	if Kc != 0 {
		goto zt
	}
zu:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rD
	Kd = rE << 3
	if base.B2i32(536870911 < uint32(a1))|base.B2i32(2147483641 <= uint32(Kd)) == 0 {
		goto zv
	}
	*(*int32)(unsafe.Add(a, uint32(hA)+12)) = Kd
	*(*int32)(unsafe.Add(a, uint32(hA)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hA+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tC:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ty:
	eq = rD
	goto tz
tA:
	hB = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eq)) % 32))
	goto tB
tD:
	rE = J6
	goto tE
tF:
	if a1 == lN {
		goto b6
	}
	if 536870910 < uint32(hB) {
		goto cu
	}
	er = lN << 3
	if 2147483640 < uint32(er) {
		goto cu
	}
	if uint32(a1) < 7 {
		goto zw
	}
	if 536870911 < uint32(a1) {
		goto cu
	}
	if uint32(rE<<3) < 2147483641 {
		goto zx
	}
cu:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn193(m, 8, er)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zy:
	m.StepsLeft = b - 1
	Kb = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if Kb != 0 {
		lP = Kb
		goto eA
	}
	goto aK
zx:
	if er == 0 {
		goto zz
	}
	m.StepsLeft = b - 1
	Ka = Fn1064(m, lO, er)
	a = m.M
	b = m.StepsLeft
	if Ka == 0 {
		goto aK
	}
	lQ = Ka
	goto aJ
zw:
	if er == 0 {
		goto zy
	}
	m.StepsLeft = b - 1
	J7 = Fn1061(m, er)
	a = m.M
	b = m.StepsLeft
	if J7 == 0 {
		goto aK
	}
	lP = J7
	goto eA
zz:
	J8 = 0
	m.StepsLeft = b - 1
	J9 = Fn10868(m, 8, J8)
	a = m.M
	b = m.StepsLeft
	if J9 == J8 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, lO)
	a = m.M
	b = m.StepsLeft
	lQ = J9
	goto aJ
zt:
	base.MemoryCopy(m, e, lO, Kc)
	goto zu
zv:
	m.StepsLeft = b - 1
	Fn1062(m, lO)
	a = m.M
	b = m.StepsLeft
	goto b6
cv:
	if uint32(sV) < 2 {
		ak = mA
		a7 = mB
		a8 = mC
		a9 = mD
		ba = mE
		goto d
	}
	aes = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn1062(m, aes)
	a = m.M
	b = m.StepsLeft
	ak = mA
	a7 = mB
	a8 = mC
	a9 = mD
	ba = mE
	goto d
eB:
	if I&2048 == 0 {
		goto zA
	}
	if LK == 0 {
		goto zB
	}
	m.StepsLeft = b - 1
	Fn444(m, g)
	a = m.M
	b = m.StepsLeft
	ew = mf
	cf = s
	P = t
	mh = LF
	mi = LG
	mj = LH
	mk = LI
	ml = LJ
	da = mg
zC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = c + 184
	ex = g + 116
	LL = *(*int32)(unsafe.Add(a, uint32(g)+116))
	adj = *(*int32)(unsafe.Add(a, uint32(g)+120))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+196))
	if 10 < uint32(ey) {
		goto zD
	}
	hH = ey
zE:
	if hH != P+1 {
		goto zF
	}
	if P == -1 {
		goto zG
	}
	adl = base.B2i32(10 < uint32(ey))
	if 10 < uint32(ey) {
		goto zH
	}
	LM = 196
zI:
	*(*int32)(unsafe.Add(a, uint32(g+LM))) = P
	if 10 < uint32(ey) {
		goto zJ
	}
	LN = ex
zK:
	LO = P<<3 + LN
	adm = *(*int32)(unsafe.Add(a, uint32(LO)))
	adn = *(*int32)(unsafe.Add(a, uint32(LO)+4))
	m.StepsLeft = b - 1
	Fn449(m, g, adm, adn)
	a = m.M
	b = m.StepsLeft
	ado = *(*int32)(unsafe.Add(a, uint32(g)+120))
	mm = *(*int32)(unsafe.Add(a, uint32(g)+196))
	adp = base.B2i32(10 < uint32(mm))
	if 10 < uint32(mm) {
		goto zL
	}
	r9 = mm
zM:
	if uint32(r9) <= uint32(P) {
		goto zN
	}
	adq = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 10 < uint32(mm) {
		goto zO
	}
	LP = ex
zP:
	sb = LP
eC:
	ahx = *(*int64)(unsafe.Add(a, uint32(sb+P<<3)))
	*(*int64)(unsafe.Add(a, uint32(r7)+4)) = ahx
	*(*int32)(unsafe.Add(a, uint32(r7))) = 1
zQ:
	adx = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if adx != 1 {
		goto zR
	}
	ady = *(*int32)(unsafe.Add(a, uint32(c)+192))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+188))
	LV = mq & 16777215
	if 65536 <= uint32(LV) {
		goto zS
	}
	LW = mq
zT:
	LX = 1
	LY = P + LX
	m.StepsLeft = b - 1
	Fn412(m, c+56, c+144, LW)
	a = m.M
	b = m.StepsLeft
	LZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	adA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch adA - LX {
	case 0:
		Mb = ew
		Mc = cf
		Md = mh
		Me = mi
		Mf = mj
		Mg = mk
		Mh = ml
		Mi = da
		goto eD
	case 1:
		goto zU
	case 2:
		goto zV
	default:
	}
zW:
	cg = P + 1
	if I&1024 == 0 {
		goto zX
	}
	if ady&1073741312 == 55296 {
		goto zY
	}
	eD = ew
	eE = cf
	eF = cg
	eG = da
D:
	sQ = eD
	sR = eE
	sS = eF
	sT = 1
	sU = eG
eE:
	aer = *(*int32)(unsafe.Add(a, uint32(c)+176))
	sV = aer
	mA = sQ
	mB = sR
	mC = sS
	mD = sT
	mE = sU
	goto cv
zZ:
	hF = 0
	c8 = es
	Ks = acP
	lR = hF
	rJ = hC
	a2 = hF
	lS = hD
	lT = hF
	lU = hF
	lV = hE
	lW = 1
	lX = rI
	et = z
	rK = hF
z0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rL = a2 << 2
	rM = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Ks&1 != 0 {
		goto z1
	}
	Kt = v
z2:
	lY = *(*int32)(unsafe.Add(a, uint32(rL+Kt)))
	Ku = int32(uint32(lY) >> 24)
	Kv = c + 144
	Kw = lY & 16777215
	if 65536 <= uint32(Kw) {
		goto z3
	}
	Kx = lY
z4:
	m.StepsLeft = b - 1
	Fn412(m, c+72, Kv, Kx)
	a = m.M
	b = m.StepsLeft
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(Ku) <= uint32(lT&255) {
		goto z5
	}
	rN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch Ky - 1 {
	case 0:
		goto eF
	case 1:
		goto z6
	case 2:
		goto z7
	default:
	}
eG:
	ac9 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if 1 < uint32(ac9) {
		goto z8
	}
	Lj = 8
z9:
	Lk = c + 168 + Lj
	ada = *(*int32)(unsafe.Add(a, uint32(Lk)))
	if ada != 0 {
		goto Aa
	}
Ab:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = lS
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = lV
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = lX
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = lU
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = lW
	Ll = rK + 1
	r3 = lR
	l6 = rJ
	l7 = lS
	r4 = Ku
	l8 = lU
	l9 = lV
	ma = lW
	mb = lX
	mc = et
	r5 = Ll
	md = Ll + lR
eH:
	adh = *(*int32)(unsafe.Add(a, uint32(c)+120))
	me = *(*int32)(unsafe.Add(a, uint32(c)+112))
	adi = base.B2i32(7 < uint32(me))
	if 7 < uint32(me) {
		goto Ac
	}
	r6 = me
Ad:
	if uint32(md) < uint32(r6) {
		c8 = me
		Ks = adi
		lR = r3
		rJ = l6
		a2 = md
		lS = l7
		lT = r4
		lU = l8
		lV = l9
		lW = ma
		lX = mb
		et = mc
		rK = r5
		goto z0
	}
	mf = l6
	LF = l7
	LG = l8
	LH = l9
	LI = ma
	LJ = mb
	mg = mc
	LK = base.B2i32(r6 == 0)
	goto eB
tl:
	Ko = Kn
	goto tm
tn:
	Kp = Km
	goto to
tp:
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	rI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = rI
	if 7 < uint32(es) {
		goto Ae
	}
	Kq = es
Af:
	if Kq != 0 {
		goto zZ
	}
	Kr = 1
	mf = hC
	LF = hD
	LG = 0
	LH = hE
	LI = Kr
	LJ = rI
	mg = z
	LK = Kr
	goto eB
Ae:
	Kq = Kn
	goto Af
z1:
	Kt = rM
	goto z2
eF:
	Lm = c + 168
	eu = *(*int32)(unsafe.Add(a, uint32(c)+176))
	adb = base.B2i32(1 < uint32(eu))
	if 1 < uint32(eu) {
		goto Ag
	}
	Ln = 8
Ah:
	Lo = *(*int32)(unsafe.Add(a, uint32(Lm+Ln)))
	if 1 < uint32(eu) {
		goto Ai
	}
	Lp = 1
Aj:
	if Lo != Lp {
		goto Ak
	}
	a3 = c + 168
	add = m.G0
	hG = add - 16
	m.G0 = hG
	rZ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 < uint32(a4) {
		goto Al
	}
	c9 = a4
Am:
	if c9 == -1 {
		goto eI
	}
	Ls = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(c9)) % 32))
	if c9 != 0 {
		goto An
	}
	r0 = 0
Ao:
	if r0 == -1 {
		goto eI
	}
	l2 = r0 + 1
	if uint32(l2) < uint32(c9) {
		goto Ap
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Lt = 1
	if uint32(a4) <= uint32(Lt) {
		goto Aq
	}
	r1 = a4
Ar:
	if c9 != 0 {
		goto As
	}
	if 2 <= uint32(a4) {
		goto At
	}
cw:
	m.G0 = hG + 16
	ade = *(*int32)(unsafe.Add(a, uint32(c)+172))
	adf = *(*int32)(unsafe.Add(a, uint32(c)+168))
	r2 = o
	LC = ade
	LD = adf
Au:
	*(*int32)(unsafe.Add(a, uint32(LD+LC<<2))) = a2
	adg = *(*int32)(unsafe.Add(a, uint32(r2)))
	LE = 1
	*(*int32)(unsafe.Add(a, uint32(r2))) = adg + LE
	r3 = lR
	l6 = rJ
	l7 = lS
	r4 = lT
	l8 = lU
	l9 = lV
	ma = lW
	mb = lX
	mc = et
	r5 = rK
	md = a2 + LE
	goto eH
z3:
	m.StepsLeft = b - 1
	Fn412(m, c+80, Kv, int32(uint32(Kw)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	acQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	switch acQ - 1 {
	case 0, 2:
	default:
		goto eG
	}
	Kx = lY&1023 | -9216
	goto z4
z5:
	if Ky != 1 {
		goto eG
	}
	goto eF
eJ:
	ac3 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ac4 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ac5 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ac6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ac7 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ac8 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	r3 = rY
	l6 = rN
	l7 = ac7
	r4 = lT
	l8 = ac5
	l9 = ac8
	ma = ac6
	mb = ac4
	mc = ac3
	r5 = 0
	md = rY
	goto eH
Av:
	if 1 < uint32(rQ) {
		goto Aw
	}
	K2 = q
Ax:
	acZ = *(*int32)(unsafe.Add(a, uint32(c)+168))
	K3 = KM
	K4 = acU
	K5 = a2
	K6 = K2
Ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K7 = 1
	K8 = K3 - K7
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8
	if K4&K7 != 0 {
		goto Az
	}
	K9 = c + 168
AA:
	rU = *(*int32)(unsafe.Add(a, uint32(K8<<2+K9)))
	rV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ac0 = base.B2i32(7 < uint32(rV))
	if 7 < uint32(rV) {
		goto AB
	}
	La = 0
AC:
	Lb = c + 112 + La
	rW = *(*int32)(unsafe.Add(a, uint32(Lb)))
	if uint32(rW) <= uint32(rU) {
		goto g
	}
	ac1 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(Lb))) = rW - 1
	Lc = (rW + (rU ^ -1)) << 2
	if Lc != 0 {
		goto AD
	}
AE:
	rX = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ac2 = base.B2i32(1 < uint32(rX))
	if 1 < uint32(rX) {
		goto AF
	}
	Lf = q
AG:
	Lg = K5 - 1
	if 1 < uint32(rX) {
		goto AH
	}
	Lh = 8
AI:
	Li = *(*int32)(unsafe.Add(a, uint32(c+168+Lh)))
	if Li != 0 {
		K3 = Li
		K4 = ac2
		K5 = Lg
		K6 = Lf
		goto Ay
	}
	rY = Lg
	goto eJ
AJ:
	if 1 < uint32(lZ) {
		goto AK
	}
	KN = q
AL:
	acV = *(*int32)(unsafe.Add(a, uint32(c)+168))
	KO = acS
	KP = KF
	KQ = KN
AM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KR = 1
	KS = KP - KR
	*(*int32)(unsafe.Add(a, uint32(KQ))) = KS
	if KO&KR != 0 {
		goto AN
	}
	KT = c + 168
AO:
	rR = *(*int32)(unsafe.Add(a, uint32(KS<<2+KT)))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	acW = base.B2i32(7 < uint32(rS))
	if 7 < uint32(rS) {
		goto AP
	}
	KU = 0
AQ:
	KV = c + 112 + KU
	rT = *(*int32)(unsafe.Add(a, uint32(KV)))
	if uint32(rT) <= uint32(rR) {
		goto g
	}
	acX = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(KV))) = rT - 1
	KW = (rT + (rR ^ -1)) << 2
	if KW != 0 {
		goto AR
	}
AS:
	l1 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acY = base.B2i32(1 < uint32(l1))
	if 1 < uint32(l1) {
		goto AT
	}
	KZ = q
AU:
	if 1 < uint32(l1) {
		goto AV
	}
	K0 = 8
AW:
	K1 = *(*int32)(unsafe.Add(a, uint32(c+168+K0)))
	if K1 != 0 {
		KO = acY
		KP = K1
		KQ = KZ
		goto AM
	}
	sV = l1
	mA = rN
	mB = s
	mC = t
	mD = w
	mE = et
	goto cv
z7:
	acT = base.B2i32(7 < uint32(c8))
	if 7 < uint32(c8) {
		goto AX
	}
	KG = 0
AY:
	KH = c + 112 + KG
	rP = *(*int32)(unsafe.Add(a, uint32(KH)))
	if uint32(rP) <= uint32(a2) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(KH))) = rP - 1
	KI = (rP + (a2 ^ -1)) << 2
	if KI != 0 {
		goto AZ
	}
A0:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acU = base.B2i32(1 < uint32(rQ))
	if 1 < uint32(rQ) {
		goto A1
	}
	KL = 8
A2:
	KM = *(*int32)(unsafe.Add(a, uint32(c+168+KL)))
	if KM != 0 {
		goto Av
	}
	rY = a2
	goto eJ
z6:
	acR = base.B2i32(7 < uint32(c8))
	if 7 < uint32(c8) {
		goto A3
	}
	Kz = 0
A4:
	KA = c + 112 + Kz
	rO = *(*int32)(unsafe.Add(a, uint32(KA)))
	if uint32(rO) <= uint32(a2) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(KA))) = rO - 1
	KB = (rO + (a2 ^ -1)) << 2
	if KB != 0 {
		goto A5
	}
A6:
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+176))
	acS = base.B2i32(1 < uint32(lZ))
	if 1 < uint32(lZ) {
		goto A7
	}
	KE = 8
A8:
	KF = *(*int32)(unsafe.Add(a, uint32(c+168+KE)))
	if KF != 0 {
		goto AJ
	}
	sV = lZ
	mA = rN
	mB = s
	mC = t
	mD = w
	mE = et
	goto cv
A3:
	Kz = 8
	goto A4
A5:
	if 7 < uint32(c8) {
		goto A9
	}
	KC = v
Ba:
	KD = KC + rL
	base.MemoryCopy(m, KD, KD+4, KB)
	goto A6
A9:
	KC = rM
	goto Ba
A7:
	KE = 4
	goto A8
AX:
	KG = 8
	goto AY
AZ:
	if 7 < uint32(c8) {
		goto Bb
	}
	KJ = v
Bc:
	KK = KJ + rL
	base.MemoryCopy(m, KK, KK+4, KI)
	goto A0
Bb:
	KJ = rM
	goto Bc
A1:
	KL = 4
	goto A2
AK:
	KN = o
	goto AL
AN:
	KT = acV
	goto AO
AP:
	KU = 8
	goto AQ
AR:
	if 7 < uint32(rS) {
		goto Bd
	}
	KX = v
Be:
	KY = rR<<2 + KX
	base.MemoryCopy(m, KY, KY+4, KW)
	goto AS
Bd:
	KX = acX
	goto Be
AT:
	KZ = o
	goto AU
AV:
	K0 = 4
	goto AW
Aw:
	K2 = o
	goto Ax
Az:
	K9 = acZ
	goto AA
AB:
	La = 8
	goto AC
AD:
	if 7 < uint32(rV) {
		goto Bf
	}
	Ld = v
Bg:
	Le = rU<<2 + Ld
	base.MemoryCopy(m, Le, Le+4, Lc)
	goto AE
Bf:
	Ld = ac1
	goto Bg
AF:
	Lf = o
	goto AG
AH:
	Lh = 4
	goto AI
z8:
	Lj = 4
	goto z9
Aa:
	*(*int32)(unsafe.Add(a, uint32(Lk))) = 0
	goto Ab
Ag:
	Ln = 4
	goto Ah
Ai:
	Lp = eu
	goto Aj
Ak:
	if 1 < uint32(eu) {
		goto Bh
	}
	Lq = q
Bi:
	adc = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if 1 < uint32(eu) {
		goto Bj
	}
	Lr = Lm
Bk:
	r2 = Lq
	LC = Lo
	LD = Lr
	goto Au
Bh:
	Lq = o
	goto Bi
Bj:
	Lr = adc
	goto Bk
aL:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(a3))) = l5
	goto cw
eK:
	LB = a4 << 2
	if LB == 0 {
		l5 = l4
		goto aL
	}
	base.MemoryCopy(m, l4, a3, LB)
	l5 = l4
	goto aL
At:
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	Lz = rZ << 2
	if Lz != 0 {
		goto Bl
	}
Bm:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = rZ
	LA = r1 << 2
	if base.B2i32(1073741823 < uint32(a4))|base.B2i32(2147483645 <= uint32(LA)) == 0 {
		goto Bn
	}
	*(*int32)(unsafe.Add(a, uint32(hG)+12)) = LA
	*(*int32)(unsafe.Add(a, uint32(hG)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hG+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ap:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Al:
	c9 = rZ
	goto Am
An:
	r0 = Ls
	goto Ao
Aq:
	r1 = Lt
	goto Ar
As:
	if a4 == l2 {
		goto cw
	}
	if 1073741822 < uint32(Ls) {
		goto cx
	}
	ev = l2 << 2
	if 2147483644 < uint32(ev) {
		goto cx
	}
	if uint32(a4) < 2 {
		goto Bo
	}
	if 1073741823 < uint32(a4) {
		goto cx
	}
	if uint32(r1<<2) < 2147483645 {
		goto Bp
	}
cx:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn193(m, 4, ev)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Bq:
	m.StepsLeft = b - 1
	Ly = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Ly != 0 {
		l4 = Ly
		goto eK
	}
	goto aM
Bp:
	if ev == 0 {
		goto Br
	}
	m.StepsLeft = b - 1
	Lx = Fn1064(m, l3, ev)
	a = m.M
	b = m.StepsLeft
	if Lx == 0 {
		goto aM
	}
	l5 = Lx
	goto aL
Bo:
	if ev == 0 {
		goto Bq
	}
	m.StepsLeft = b - 1
	Lu = Fn1061(m, ev)
	a = m.M
	b = m.StepsLeft
	if Lu == 0 {
		goto aM
	}
	l4 = Lu
	goto eK
Br:
	Lv = 0
	m.StepsLeft = b - 1
	Lw = Fn10868(m, 4, Lv)
	a = m.M
	b = m.StepsLeft
	if Lw == Lv {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, l3)
	a = m.M
	b = m.StepsLeft
	l5 = Lw
	goto aL
Bl:
	base.MemoryCopy(m, a3, l3, Lz)
	goto Bm
Bn:
	m.StepsLeft = b - 1
	Fn1062(m, l3)
	a = m.M
	b = m.StepsLeft
	goto cw
Ac:
	r6 = adh
	goto Ad
zA:
	sQ = mf
	sR = s
	sS = t
	sT = w
	sU = mg
	goto eE
zB:
	sQ = mf
	sR = s
	sS = t
	sT = w
	sU = mg
	goto eE
zY:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = mh
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = mj
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ml
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = mi
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = mk
	m.StepsLeft = b - 1
	Fn444(m, g)
	a = m.M
	b = m.StepsLeft
	sc = 0
	sd = sc
	se = ew
	db = sc
	sf = int32(uint32(mq) >> 24)
	sg = mh
	hI = sc
	si = mi
	sj = mj
	sk = mk
	sl = ml
	sm = da
	Mj = sd
	Mk = se
	ch = db
	Ml = sf
	Mm = sg
	sh = hI
	Mn = si
	Mo = sj
	Mp = sk
	Mq = sl
	hJ = sm
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sn = c + 196
	J = ch + cg
	ez = g + 116
	Mr = *(*int32)(unsafe.Add(a, uint32(g)+116))
	adH = *(*int32)(unsafe.Add(a, uint32(g)+120))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+196))
	if 10 < uint32(eA) {
		goto Bs
	}
	hK = eA
Bt:
	if hK != J+1 {
		goto Bu
	}
	if J == -1 {
		goto Bv
	}
	adJ = base.B2i32(10 < uint32(eA))
	if 10 < uint32(eA) {
		goto Bw
	}
	Ms = 196
Bx:
	*(*int32)(unsafe.Add(a, uint32(g+Ms))) = J
	if 10 < uint32(eA) {
		goto By
	}
	Mt = ez
Bz:
	Mu = J<<3 + Mt
	adK = *(*int32)(unsafe.Add(a, uint32(Mu)))
	adL = *(*int32)(unsafe.Add(a, uint32(Mu)+4))
	m.StepsLeft = b - 1
	Fn449(m, g, adK, adL)
	a = m.M
	b = m.StepsLeft
	adM = *(*int32)(unsafe.Add(a, uint32(g)+120))
	mr = *(*int32)(unsafe.Add(a, uint32(g)+196))
	adN = base.B2i32(10 < uint32(mr))
	if 10 < uint32(mr) {
		goto BA
	}
	sp = mr
BB:
	if uint32(sp) <= uint32(J) {
		goto BC
	}
	adO = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 10 < uint32(mr) {
		goto BD
	}
	Mv = ez
BE:
	sr = Mv
eL:
	ahy = *(*int64)(unsafe.Add(a, uint32(sr+J<<3)))
	*(*int64)(unsafe.Add(a, uint32(sn)+4)) = ahy
	*(*int32)(unsafe.Add(a, uint32(sn))) = 1
BF:
	adV = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if adV == 1 {
		goto BG
	}
BH:
	eD = Mk
	eE = cf
	eF = cg
	eG = hJ
	goto D
BI:
	m.StepsLeft = b - 1
	Fn237(m, P, sa, 21663840)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BJ:
	m.StepsLeft = b - 1
	Fn237(m, P, hH, 21663824)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zN:
	m.StepsLeft = b - 1
	Fn237(m, P, r9, 21663856)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zG:
	m.StepsLeft = b - 1
	Fn301(m, 25311940, 29, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BK:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = r8 + 1
	LR = *(*int32)(unsafe.Add(a, uint32(g)+96))
	adr = *(*int32)(unsafe.Add(a, uint32(LR)+16))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(r8))))
	ads = *(*int32)(unsafe.Add(a, uint32(LR)+4))
	adt = int32(*(*uint16)(unsafe.Add(a, uint32(ads+int32(uint32(mn)>>5)&6))))
	mo = *(*int32)(unsafe.Add(a, uint32(adr+(mn&63+adt)<<2)))
	if mo&1073741568 == 55552 {
		goto BL
	}
	if mo&1073741312 == 55296 {
		goto BM
	}
	LS = 0
BN:
	LT = LS | mn
BO:
	m.StepsLeft = b - 1
	Fn449(m, g, LT, mo)
	a = m.M
	b = m.StepsLeft
	adu = *(*int32)(unsafe.Add(a, uint32(g)+120))
	mp = *(*int32)(unsafe.Add(a, uint32(g)+196))
	adv = base.B2i32(10 < uint32(mp))
	if 10 < uint32(mp) {
		goto BP
	}
	sa = mp
BQ:
	if uint32(sa) <= uint32(P) {
		goto BI
	}
	adw = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 10 < uint32(mp) {
		goto BR
	}
	LU = ex
BS:
	sb = LU
	goto eC
BT:
	if uint32(hH) <= uint32(P) {
		goto BJ
	}
	if 10 < uint32(ey) {
		goto BU
	}
	LQ = ex
BV:
	sb = LQ
	goto eC
zD:
	hH = adj
	goto zE
zF:
	if P != hH {
		goto BT
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	adk = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if r8 != adk {
		goto BK
	}
	*(*int32)(unsafe.Add(a, uint32(r7))) = 0
	goto zQ
zH:
	LM = 120
	goto zI
zJ:
	LN = LL
	goto zK
zL:
	r9 = ado
	goto zM
zO:
	LP = adq
	goto zP
BU:
	LQ = LL
	goto BV
BL:
	LT = mn | -16777216
	goto BO
BM:
	LS = mo << 24
	goto BN
BP:
	sa = adu
	goto BQ
BR:
	LU = adw
	goto BS
eD:
	ew = Mb
	cf = Mc
	P = LY
	mh = Md
	mi = Me
	mj = Mf
	mk = Mg
	ml = Mh
	da = Mi
	goto zC
zV:
	adB = *(*int32)(unsafe.Add(a, uint32(c)+156))
	adC = *(*int32)(unsafe.Add(a, uint32(c)+152))
	adD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	adE = *(*int32)(unsafe.Add(a, uint32(c)+144))
	adF = *(*int32)(unsafe.Add(a, uint32(c)+164))
	adG = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Mb = LZ
	Mc = LY
	Md = adF
	Me = adD
	Mf = adG
	Mg = adE
	Mh = adC
	Mi = adB
	goto eD
eM:
	eD = L0
	eE = Ma
	eF = P + 1
	eG = da
	goto D
zR:
	L0 = ew
	Ma = cf
	goto eM
BW:
	LW = mq&1023 | -9216
	goto zT
zS:
	m.StepsLeft = b - 1
	Fn412(m, c - -64, c+144, int32(uint32(LV)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	adz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	switch adz - 1 {
	case 0, 2:
		goto BW
	default:
		goto zW
	}
zU:
	L0 = LZ
	Ma = P + 1
	goto eM
zX:
	eD = ew
	eE = cf
	eF = cg
	eG = da
	goto D
BX:
	m.StepsLeft = b - 1
	Fn237(m, J, sq, 21663840)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BY:
	m.StepsLeft = b - 1
	Fn237(m, J, hK, 21663824)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BC:
	m.StepsLeft = b - 1
	Fn237(m, J, sp, 21663856)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Bv:
	m.StepsLeft = b - 1
	Fn301(m, 25311940, 29, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BZ:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = so + 1
	Mx = *(*int32)(unsafe.Add(a, uint32(g)+96))
	adP = *(*int32)(unsafe.Add(a, uint32(Mx)+16))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(so))))
	adQ = *(*int32)(unsafe.Add(a, uint32(Mx)+4))
	adR = int32(*(*uint16)(unsafe.Add(a, uint32(adQ+int32(uint32(ms)>>5)&6))))
	mt = *(*int32)(unsafe.Add(a, uint32(adP+(ms&63+adR)<<2)))
	if mt&1073741568 == 55552 {
		goto B0
	}
	if mt&1073741312 == 55296 {
		goto B1
	}
	My = 0
B2:
	Mz = My | ms
B3:
	m.StepsLeft = b - 1
	Fn449(m, g, Mz, mt)
	a = m.M
	b = m.StepsLeft
	adS = *(*int32)(unsafe.Add(a, uint32(g)+120))
	mu = *(*int32)(unsafe.Add(a, uint32(g)+196))
	adT = base.B2i32(10 < uint32(mu))
	if 10 < uint32(mu) {
		goto B4
	}
	sq = mu
B5:
	if uint32(sq) <= uint32(J) {
		goto BX
	}
	adU = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 10 < uint32(mu) {
		goto B6
	}
	MA = ez
B7:
	sr = MA
	goto eL
B8:
	if uint32(hK) <= uint32(J) {
		goto BY
	}
	if 10 < uint32(eA) {
		goto B9
	}
	Mw = ez
Ca:
	sr = Mw
	goto eL
Bs:
	hK = adH
	goto Bt
Bu:
	if J != hK {
		goto B8
	}
	so = *(*int32)(unsafe.Add(a, uint32(g)+88))
	adI = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if so != adI {
		goto BZ
	}
	*(*int32)(unsafe.Add(a, uint32(sn))) = 0
	goto BF
Bw:
	Ms = 120
	goto Bx
By:
	Mt = Mr
	goto Bz
BA:
	sp = adM
	goto BB
BD:
	Mv = adO
	goto BE
B9:
	Mw = Mr
	goto Ca
B0:
	Mz = ms | -16777216
	goto B3
B1:
	My = mt << 24
	goto B2
B4:
	sq = adS
	goto B5
B6:
	MA = adU
	goto B7
Cb:
	MB = c + 144
	MC = mv & 16777215
	if 65536 <= uint32(MC) {
		goto Cc
	}
	MD = mv
Cd:
	m.StepsLeft = b - 1
	Fn412(m, c+40, MB, MD)
	a = m.M
	b = m.StepsLeft
	ME = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(ss) <= uint32(Ml&255) {
		goto Ce
	}
	st = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch ME - 1 {
	case 0:
		goto eN
	case 1:
		goto Cf
	case 2:
		goto Cg
	default:
	}
eO:
	aej = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if 1 < uint32(aej) {
		goto Ch
	}
	Nj = 8
Ci:
	Nk = c + 168 + Nj
	aek = *(*int32)(unsafe.Add(a, uint32(Nk)))
	if aek != 0 {
		goto Cj
	}
Ck:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Mm
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Mo
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = hJ
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Mq
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = Mn
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Mp
	Nl = sh + 1
	db = Nl + Mj
	sf = ss
	hI = Nl
	ch = db
	Ml = sf
	sh = hI
	goto cy
BG:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ss = int32(uint32(mv) >> 24)
	if ss != 0 {
		goto Cb
	}
	goto BH
eN:
	Nm = c + 168
	eB = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ael = base.B2i32(1 < uint32(eB))
	if 1 < uint32(eB) {
		goto Cl
	}
	Nn = 8
Cm:
	No = *(*int32)(unsafe.Add(a, uint32(Nm+Nn)))
	if 1 < uint32(eB) {
		goto Cn
	}
	Np = 1
Co:
	if No != Np {
		goto Cp
	}
	a5 = c + 168
	aen = m.G0
	hL = aen - 16
	m.G0 = hL
	sM = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if 1 < uint32(a6) {
		goto Cq
	}
	dc = a6
Cr:
	if dc == -1 {
		goto eP
	}
	Ns = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(dc)) % 32))
	if dc != 0 {
		goto Cs
	}
	sN = 0
Ct:
	if sN == -1 {
		goto eP
	}
	mw = sN + 1
	if uint32(mw) < uint32(dc) {
		goto Cu
	}
	mx = *(*int32)(unsafe.Add(a, uint32(a5)))
	Nt = 1
	if uint32(a6) <= uint32(Nt) {
		goto Cv
	}
	sO = a6
Cw:
	if dc != 0 {
		goto Cx
	}
	if 2 <= uint32(a6) {
		goto Cy
	}
cz:
	m.G0 = hL + 16
	aeo = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aep = *(*int32)(unsafe.Add(a, uint32(c)+168))
	sP = o
	NC = aeo
	ND = aep
Cz:
	*(*int32)(unsafe.Add(a, uint32(ND+NC<<2))) = ch
	aeq = *(*int32)(unsafe.Add(a, uint32(sP)))
	NE = 1
	*(*int32)(unsafe.Add(a, uint32(sP))) = aeq + NE
	db = ch + NE
	ch = db
	goto cy
Cc:
	m.StepsLeft = b - 1
	Fn412(m, c+48, MB, int32(uint32(MC)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	adW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	switch adW - 1 {
	case 0, 2:
	default:
		goto eO
	}
	MD = mv&1023 | -9216
	goto Cd
Ce:
	if ME != 1 {
		goto eO
	}
	goto eN
Cg:
	sC = *(*int32)(unsafe.Add(a, uint32(u)))
	ad5 = base.B2i32(10 < uint32(sC))
	if 10 < uint32(sC) {
		goto CA
	}
	sD = u
CB:
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	if uint32(sE) <= uint32(J) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(sD))) = sE - 1
	MZ = (sE + (J ^ -1)) << 3
	if MZ != 0 {
		goto CC
	}
CD:
	sF = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ad7 = base.B2i32(1 < uint32(sF))
	if 1 < uint32(sF) {
		goto CE
	}
	M2 = 8
CF:
	M3 = *(*int32)(unsafe.Add(a, uint32(c+168+M2)))
	if M3 == 0 {
		goto CG
	}
	if 1 < uint32(sF) {
		goto CH
	}
	M4 = q
CI:
	ad8 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	M5 = M3
	M6 = ad7
	M7 = ch
	M8 = M4
CJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M9 = 1
	Na = M5 - M9
	*(*int32)(unsafe.Add(a, uint32(M8))) = Na
	if M6&M9 != 0 {
		goto CK
	}
	Nb = c + 168
CL:
	ad9 = *(*int32)(unsafe.Add(a, uint32(Na<<2+Nb)))
	sG = ad9 + cg
	sH = *(*int32)(unsafe.Add(a, uint32(u)))
	aea = base.B2i32(10 < uint32(sH))
	if 10 < uint32(sH) {
		goto CM
	}
	sI = u
CN:
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	if uint32(sJ) <= uint32(sG) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(sI))) = sJ - 1
	Nc = (sJ + (sG ^ -1)) << 3
	if Nc != 0 {
		goto CO
	}
CP:
	sK = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aec = base.B2i32(1 < uint32(sK))
	if 1 < uint32(sK) {
		goto CQ
	}
	Nf = q
CR:
	Ng = M7 - 1
	if 1 < uint32(sK) {
		goto CS
	}
	Nh = 8
CT:
	Ni = *(*int32)(unsafe.Add(a, uint32(c+168+Nh)))
	if Ni != 0 {
		M5 = Ni
		M6 = aec
		M7 = Ng
		M8 = Nf
		goto CJ
	}
	sL = Ng
CU:
	aed = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aee = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aef = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aeg = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aeh = *(*int32)(unsafe.Add(a, uint32(c)+164))
	aei = *(*int32)(unsafe.Add(a, uint32(c)+160))
	sd = sL
	se = st
	db = sL
	sg = aeh
	hI = 0
	si = aef
	sj = aei
	sk = aeg
	sl = aee
	sm = aed
	Mj = sd
	Mk = se
	ch = db
	Mm = sg
	sh = hI
	Mn = si
	Mo = sj
	Mp = sk
	Mq = sl
	hJ = sm
	goto cy
Cf:
	su = *(*int32)(unsafe.Add(a, uint32(p)+80))
	adX = base.B2i32(10 < uint32(su))
	if 10 < uint32(su) {
		goto CV
	}
	MF = 80
CW:
	MG = p + MF
	sv = *(*int32)(unsafe.Add(a, uint32(MG)))
	if uint32(J) < uint32(sv) {
		goto CX
	}
	m.StepsLeft = b - 1
	Fn301(m, 25311940, 29, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CY:
	sw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	adZ = base.B2i32(1 < uint32(sw))
	if 1 < uint32(sw) {
		goto CZ
	}
	MK = 8
C0:
	ML = *(*int32)(unsafe.Add(a, uint32(c+168+MK)))
	if ML == 0 {
		eD = st
		eE = cf
		eF = cg
		eG = hJ
		goto D
	}
	if 1 < uint32(sw) {
		goto C1
	}
	MM = q
C2:
	ad0 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	MN = ML
	MO = adZ
	MP = MM
C3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MQ = 1
	MR = MN - MQ
	*(*int32)(unsafe.Add(a, uint32(MP))) = MR
	if MO&MQ != 0 {
		goto C4
	}
	MS = c + 168
C5:
	ad1 = *(*int32)(unsafe.Add(a, uint32(MR<<2+MS)))
	sx = ad1 + cg
	sy = *(*int32)(unsafe.Add(a, uint32(u)))
	ad2 = base.B2i32(10 < uint32(sy))
	if 10 < uint32(sy) {
		goto C6
	}
	sz = u
C7:
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	if uint32(sA) <= uint32(sx) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(sz))) = sA - 1
	MT = (sA + (sx ^ -1)) << 3
	if MT != 0 {
		goto C8
	}
C9:
	sB = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ad4 = base.B2i32(1 < uint32(sB))
	if 1 < uint32(sB) {
		goto Da
	}
	MW = q
Db:
	if 1 < uint32(sB) {
		goto Dc
	}
	MX = 8
Dd:
	MY = *(*int32)(unsafe.Add(a, uint32(c+168+MX)))
	if MY != 0 {
		MN = MY
		MO = ad4
		MP = MW
		goto C3
	}
	eD = st
	eE = cf
	eF = cg
	eG = hJ
	goto D
CV:
	MF = 4
	goto CW
CX:
	*(*int32)(unsafe.Add(a, uint32(MG))) = sv - 1
	MH = (sv + (J ^ -1)) << 3
	if MH != 0 {
		goto De
	}
Df:
	goto CY
De:
	adY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(su) {
		goto Dg
	}
	MI = p
Dh:
	MJ = J<<3 + MI
	base.MemoryCopy(m, MJ, MJ+8, MH)
	goto Df
Dg:
	MI = adY
	goto Dh
CZ:
	MK = 4
	goto C0
C1:
	MM = o
	goto C2
C4:
	MS = ad0
	goto C5
C6:
	sz = C
	goto C7
C8:
	ad3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(sy) {
		goto Di
	}
	MU = p
Dj:
	MV = sx<<3 + MU
	base.MemoryCopy(m, MV, MV+8, MT)
	goto C9
Di:
	MU = ad3
	goto Dj
Da:
	MW = o
	goto Db
Dc:
	MX = 4
	goto Dd
CA:
	sD = C
	goto CB
CC:
	ad6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(sC) {
		goto Dk
	}
	M0 = p
Dl:
	M1 = J<<3 + M0
	base.MemoryCopy(m, M1, M1+8, MZ)
	goto CD
Dk:
	M0 = ad6
	goto Dl
CE:
	M2 = 4
	goto CF
CG:
	sL = ch
	goto CU
CH:
	M4 = o
	goto CI
CK:
	Nb = ad8
	goto CL
CM:
	sI = C
	goto CN
CO:
	aeb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 10 < uint32(sH) {
		goto Dm
	}
	Nd = p
Dn:
	Ne = sG<<3 + Nd
	base.MemoryCopy(m, Ne, Ne+8, Nc)
	goto CP
Dm:
	Nd = aeb
	goto Dn
CQ:
	Nf = o
	goto CR
CS:
	Nh = 4
	goto CT
Ch:
	Nj = 4
	goto Ci
Cj:
	*(*int32)(unsafe.Add(a, uint32(Nk))) = 0
	goto Ck
Cl:
	Nn = 4
	goto Cm
Cn:
	Np = eB
	goto Co
Cp:
	if 1 < uint32(eB) {
		goto Do
	}
	Nq = q
Dp:
	aem = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if 1 < uint32(eB) {
		goto Dq
	}
	Nr = Nm
Dr:
	sP = Nq
	NC = No
	ND = Nr
	goto Cz
Do:
	Nq = o
	goto Dp
Dq:
	Nr = aem
	goto Dr
aN:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = mw
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(a5))) = mz
	goto cz
eQ:
	NB = a6 << 2
	if NB == 0 {
		mz = my
		goto aN
	}
	base.MemoryCopy(m, my, a5, NB)
	mz = my
	goto aN
Cy:
	*(*int64)(unsafe.Add(a, uint32(a5))) = 0
	Nz = sM << 2
	if Nz != 0 {
		goto Ds
	}
Dt:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = sM
	NA = sO << 2
	if base.B2i32(1073741823 < uint32(a6))|base.B2i32(2147483645 <= uint32(NA)) == 0 {
		goto Du
	}
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = NA
	*(*int32)(unsafe.Add(a, uint32(hL)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hL+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Cu:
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
Cq:
	dc = sM
	goto Cr
Cs:
	sN = Ns
	goto Ct
Cv:
	sO = Nt
	goto Cw
Cx:
	if a6 == mw {
		goto cz
	}
	if 1073741822 < uint32(Ns) {
		goto cA
	}
	eC = mw << 2
	if 2147483644 < uint32(eC) {
		goto cA
	}
	if uint32(a6) < 2 {
		goto Dv
	}
	if 1073741823 < uint32(a6) {
		goto cA
	}
	if uint32(sO<<2) < 2147483645 {
		goto Dw
	}
cA:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn193(m, 4, eC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Dx:
	m.StepsLeft = b - 1
	Ny = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Ny != 0 {
		my = Ny
		goto eQ
	}
	goto aO
Dw:
	if eC == 0 {
		goto Dy
	}
	m.StepsLeft = b - 1
	Nx = Fn1064(m, mx, eC)
	a = m.M
	b = m.StepsLeft
	if Nx == 0 {
		goto aO
	}
	mz = Nx
	goto aN
Dv:
	if eC == 0 {
		goto Dx
	}
	m.StepsLeft = b - 1
	Nu = Fn1061(m, eC)
	a = m.M
	b = m.StepsLeft
	if Nu == 0 {
		goto aO
	}
	my = Nu
	goto eQ
Dy:
	Nv = 0
	m.StepsLeft = b - 1
	Nw = Fn10868(m, 4, Nv)
	a = m.M
	b = m.StepsLeft
	if Nw == Nv {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1062(m, mx)
	a = m.M
	b = m.StepsLeft
	mz = Nw
	goto aN
Ds:
	base.MemoryCopy(m, a5, mx, Nz)
	goto Dt
Du:
	m.StepsLeft = b - 1
	Fn1062(m, mx)
	a = m.M
	b = m.StepsLeft
	goto cz
th:
	m.StepsLeft = b - 1
	Fn412(m, c+32, NK, int32(uint32(mF)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	aew = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch aew - 1 {
	case 0, 2:
	default:
		ak = hM
		a7 = s
		a8 = t
		a9 = w
		ba = z
		goto d
	}
	NL = mF&1023 | -9216
	goto ti
b5:
	ak = s0
	a7 = s
	a8 = t
	a9 = w
	ba = z
	goto d
d6:
	NN = c + 144
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 65536 <= uint32(mH) {
		goto Dz
	}
	NO = mH
DA:
	m.StepsLeft = b - 1
	Fn412(m, c+8, NN, NO)
	a = m.M
	b = m.StepsLeft
	aez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aeA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch aeA - 1 {
	case 0:
		goto DB
	case 1, 2:
		s0 = aez
		goto b5
	default:
		ak = mG
		a7 = s
		a8 = t
		a9 = w
		ba = z
		goto d
	}
tj:
	mG = NM
	goto d6
Dz:
	m.StepsLeft = b - 1
	Fn412(m, c+16, NN, int32(uint32(mH)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	aey = *(*int32)(unsafe.Add(a, uint32(c)+16))
	switch aey - 1 {
	case 0, 2:
	default:
		ak = mG
		a7 = s
		a8 = t
		a9 = w
		ba = z
		goto d
	}
	NO = mH&1023 | -9216
	goto DA
DB:
	s0 = mG
	goto b5
nq:
	tA = eH
	goto nr
ns:
	NQ = hO
	goto nt
nu:
	aeC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 6 < uint32(hO) {
		goto DC
	}
	NR = W
DD:
	tD = tA
	N1 = NP
	N2 = NR
	goto nE
DC:
	NR = aeC
	goto DD
aP:
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = mJ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(W))) = mM
	goto bE
eR:
	N0 = bb << 3
	if N0 == 0 {
		mM = mL
		goto aP
	}
	base.MemoryCopy(m, mL, W, N0)
	mM = mL
	goto aP
nD:
	NY = tB << 3
	if NY != 0 {
		goto DE
	}
DF:
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = tB
	NZ = tC << 3
	if base.B2i32(536870911 < uint32(bb))|base.B2i32(2147483641 <= uint32(NZ)) == 0 {
		goto DG
	}
	*(*int32)(unsafe.Add(a, uint32(hP)+12)) = NZ
	*(*int32)(unsafe.Add(a, uint32(hP)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, hP+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nz:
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
nv:
	eI = tB
	goto nw
nx:
	hQ = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eI)) % 32))
	goto ny
nA:
	tC = NS
	goto nB
nC:
	if bb == mJ {
		goto bE
	}
	if 536870910 < uint32(hQ) {
		goto cB
	}
	eJ = mJ << 3
	if 2147483640 < uint32(eJ) {
		goto cB
	}
	if uint32(bb) < 7 {
		goto DH
	}
	if 536870911 < uint32(bb) {
		goto cB
	}
	if uint32(tC<<3) < 2147483641 {
		goto DI
	}
cB:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn193(m, 8, eJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
DJ:
	m.StepsLeft = b - 1
	NX = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if NX != 0 {
		mL = NX
		goto eR
	}
	goto aQ
DI:
	if eJ == 0 {
		goto DK
	}
	m.StepsLeft = b - 1
	NW = Fn1064(m, mK, eJ)
	a = m.M
	b = m.StepsLeft
	if NW == 0 {
		goto aQ
	}
	mM = NW
	goto aP
DH:
	if eJ == 0 {
		goto DJ
	}
	m.StepsLeft = b - 1
	NT = Fn1061(m, eJ)
	a = m.M
	b = m.StepsLeft
	if NT == 0 {
		goto aQ
	}
	mL = NT
	goto eR
DK:
	NU = 0
	m.StepsLeft = b - 1
	NV = Fn10868(m, 8, NU)
	a = m.M
	b = m.StepsLeft
	if NV == NU {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, mK)
	a = m.M
	b = m.StepsLeft
	mM = NV
	goto aP
DE:
	base.MemoryCopy(m, W, mK, NY)
	goto DF
DG:
	m.StepsLeft = b - 1
	Fn1062(m, mK)
	a = m.M
	b = m.StepsLeft
	goto bE
nF:
	tE = N3
	goto nG
nH:
	N4 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(hR) {
		goto DL
	}
	N5 = x
DM:
	N6 = hR
	tF = 4
	mN = tE
	mO = 0
	N7 = N3
	N8 = aeI
	N9 = N5
	tG = N4
DN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oa = tF + N9
	Ob = *(*int32)(unsafe.Add(a, uint32(Oa-4)))
	K = Ob & 16777215
	Oc = K - 768
	aeJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aeJ) <= uint32(Oc) {
		goto DO
	}
	aeU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ahz = int64(*(*uint16)(unsafe.Add(a, uint32(aeU+Oc<<1))))
	if K != 775 {
		goto aR
	}
	aeV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+202)))
	if aeV&1 != 0 {
		goto DP
	}
aR:
	h0 = *(*int32)(unsafe.Add(a, uint32(X)))
	afa = base.B2i32(6 < uint32(h0))
	if 6 < uint32(h0) {
		goto DQ
	}
	tP = X
DR:
	OU = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 6 < uint32(h0) {
		goto DS
	}
	OV = 6
DT:
	if OU != OV {
		goto DU
	}
	afc = m.G0
	h1 = afc - 16
	m.G0 = h1
	tQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if 6 < uint32(bc) {
		goto DV
	}
	eK = bc
DW:
	if eK == -1 {
		goto eS
	}
	if eK != 0 {
		goto DX
	}
	h2 = 0
DY:
	if h2 == -1 {
		goto eS
	}
	mR = h2 + 1
	if uint32(mR) < uint32(eK) {
		goto DZ
	}
	mS = *(*int32)(unsafe.Add(a, uint32(r)))
	OX = 6
	if uint32(bc) <= uint32(OX) {
		goto D0
	}
	tR = bc
D1:
	if 6 <= uint32(h2) {
		goto D2
	}
	if 7 <= uint32(bc) {
		goto D3
	}
cC:
	m.G0 = h1 + 16
	afd = *(*int32)(unsafe.Add(a, uint32(U)))
	afe = *(*int32)(unsafe.Add(a, uint32(r)))
	tS = U
	O6 = afd
	O7 = afe
D4:
	*(*int64)(unsafe.Add(a, uint32(O7+O6<<3))) = ahz<<16 | 1280
	*(*int32)(unsafe.Add(a, uint32(j))) = 65535
	aff = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = aff + 1
	afg = *(*int32)(unsafe.Add(a, uint32(f)+120))
	afh = *(*int32)(unsafe.Add(a, uint32(f)+116))
	afi = *(*int32)(unsafe.Add(a, uint32(f)+112))
	eM = afi
	tT = afg
	tU = afh
D5:
	afj = base.B2i32(7 < uint32(eM))
	if 7 < uint32(eM) {
		goto D6
	}
	O8 = x
D7:
	O9 = mO + 1
	if 7 < uint32(eM) {
		goto D8
	}
	tV = eM
D9:
	if uint32(O9) < uint32(tV) {
		N6 = eM
		tF = tF + 4
		mN = tV
		mO = O9
		N7 = tT
		N8 = afj
		N9 = O8
		tG = tU
		goto DN
	}
	goto nI
DL:
	N5 = N4
	goto DM
DP:
	if uint32(mN) <= uint32(mO+1) {
		goto aR
	}
	ae9 = *(*int32)(unsafe.Add(a, uint32(Oa)))
	OT = ae9&16777215 - 768
	if 3 < uint32(OT) {
		goto aR
	}
	if OT != 2 {
		eM = N6
		tT = N7
		tU = tG
		goto D5
	}
	goto aR
Ea:
	dd = hT + 36
	hU = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	aeW = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	On = *(*int32)(unsafe.Add(a, uint32(dd)+28))
	if uint32(K) < uint32(On) {
		goto Eb
	}
	cn = hU - 2
v:
	if uint32(cn) < uint32(hU) {
		goto Ec
	}
	OB = dd
Ed:
	OC = *(*int32)(unsafe.Add(a, uint32(OB)))
	if OC != 192 {
		g = j
		c = f
		cZ = OC
		G = K
		e = r
		R = l
		S = hT
		h = U
		k = X
		o = al
		dX = Y
		dY = cm
		p = n
		v = x
		u = A
		C = y
		q = am
		dZ = bD
		d0 = an
		H = ao
		O = ap
		goto P
	}
	OD = *(*int32)(unsafe.Add(a, uint32(j)+100))
	de = OD + 36
	hX = *(*int32)(unsafe.Add(a, uint32(de)+20))
	ae2 = *(*int32)(unsafe.Add(a, uint32(de)+16))
	OE = *(*int32)(unsafe.Add(a, uint32(de)+28))
	if uint32(K) < uint32(OE) {
		goto Ee
	}
	co = hX - 2
w:
	if uint32(co) < uint32(hX) {
		goto Ef
	}
	OS = de
Eg:
	ae8 = *(*int32)(unsafe.Add(a, uint32(OS)))
	g = j
	c = f
	cZ = ae8
	G = K
	e = r
	R = l
	S = OD
	h = U
	k = X
	o = al
	dX = Y
	dY = cm
	p = n
	v = x
	u = A
	C = y
	q = am
	dZ = bD
	d0 = an
	H = ao
	O = ap
	goto P
DO:
	Od = f + 112
	if N8&1 != 0 {
		goto Eh
	}
	Oe = 0
Ei:
	*(*int32)(unsafe.Add(a, uint32(Od+Oe))) = 0
	mP = mO + 1
	if mP != mN {
		goto Ej
	}
Ek:
	hT = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if 4095 < uint32(K) {
		goto Ea
	}
	aeN = *(*int32)(unsafe.Add(a, uint32(hT)+52))
	Ok = Ob & 63
	Ol = int32(uint32(K)>>6) << 1
	aeO = *(*int32)(unsafe.Add(a, uint32(hT)+40))
	aeP = int32(*(*uint16)(unsafe.Add(a, uint32(Ol+aeO))))
	Om = *(*int32)(unsafe.Add(a, uint32(aeN+(Ok+aeP)<<2)))
	if Om != 192 {
		g = j
		c = f
		cZ = Om
		G = K
		e = r
		R = l
		S = hT
		h = U
		k = X
		o = al
		dX = Y
		dY = cm
		p = n
		v = x
		u = A
		C = y
		q = am
		dZ = bD
		d0 = an
		H = ao
		O = ap
		goto P
	}
	tI = *(*int32)(unsafe.Add(a, uint32(j)+100))
	aeQ = *(*int32)(unsafe.Add(a, uint32(tI)+52))
	aeR = *(*int32)(unsafe.Add(a, uint32(tI)+40))
	aeS = int32(*(*uint16)(unsafe.Add(a, uint32(aeR+Ol))))
	aeT = *(*int32)(unsafe.Add(a, uint32(aeQ+(Ok+aeS)<<2)))
	g = j
	c = f
	cZ = aeT
	G = K
	e = r
	R = l
	S = tI
	h = U
	k = X
	o = al
	dX = Y
	dY = cm
	p = n
	v = x
	u = A
	C = y
	q = am
	dZ = bD
	d0 = an
	H = ao
	O = ap
	goto P
Eh:
	Oe = 8
	goto Ei
Ej:
	Of = mN - mP
	aeK = *(*int32)(unsafe.Add(a, uint32(f)+120))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+112))
	aeL = base.B2i32(7 < uint32(hS))
	if 7 < uint32(hS) {
		goto El
	}
	mQ = hS
Em:
	if mQ != mP {
		goto En
	}
	Oi = hS
Eo:
	if 8 <= uint32(Oi) {
		goto Ep
	}
	Oj = 0
Eq:
	*(*int32)(unsafe.Add(a, uint32(Od+Oj))) = Of + mQ
	goto Ek
El:
	mQ = aeK
	goto Em
En:
	Og = Of << 2
	if Og != 0 {
		goto Er
	}
Es:
	aeM = *(*int32)(unsafe.Add(a, uint32(f)+112))
	Oi = aeM
	goto Eo
Er:
	if 7 < uint32(hS) {
		goto Et
	}
	tH = x
Eu:
	Oh = 2
	base.MemoryCopy(m, tH+mQ<<(uint(Oh)%32), tH+mP<<(uint(Oh)%32), Og)
	goto Es
Et:
	tH = tG
	goto Eu
Ep:
	Oj = 8
	goto Eq
eT:
	cn = OA + K&15
	goto v
Ev:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Eb:
	aeX = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+44)))
	if aeX != 0 {
		goto Ew
	}
	Oo = 1020
Ex:
	Op = Oo + int32(uint32(K)>>14)
	hV = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	if uint32(hV) <= uint32(Op) {
		cn = hU - 1
		goto v
	}
	Oq = 1
	Or = hU - Oq
	hW = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	aeY = int32(*(*uint16)(unsafe.Add(a, uint32(hW+Op<<(uint(Oq)%32)))))
	Os = aeY + int32(uint32(K)>>9)&31
	if uint32(hV) <= uint32(Os) {
		cn = Or
		goto v
	}
	tJ = int32(uint32(K) >> 4)
	Ot = tJ & 31
	Ou = int32(*(*int16)(unsafe.Add(a, uint32(hW+Os<<1))))
	Ov = Ou & 65535
	if 0 <= Ou {
		goto Ey
	}
	Ox = hU - 1
	tK = Ov&32767 + (tJ&24 | int32(uint32(Ot)>>3))
	if uint32(hV) <= uint32(tK) {
		cn = Ox
		goto v
	}
	Oy = tJ & 7
	Oz = Oy + tK + 1
	if uint32(hV) <= uint32(Oz) {
		cn = Ox
		goto v
	}
	tL = 1
	ae0 = int32(*(*uint16)(unsafe.Add(a, uint32(hW+Oz<<(uint(tL)%32)))))
	ae1 = int32(*(*uint16)(unsafe.Add(a, uint32(hW+tK<<(uint(tL)%32)))))
	OA = ae0 | ae1<<(uint(Oy<<(uint(tL)%32)+2)%32)&196608
	goto eT
Ew:
	if uint32(On) < 4097 {
		goto Ev
	}
	Oo = 64
	goto Ex
Ey:
	Ow = Ov + Ot
	if uint32(hV) <= uint32(Ow) {
		cn = Or
		goto v
	}
	aeZ = int32(*(*uint16)(unsafe.Add(a, uint32(hW+Ow<<1))))
	OA = aeZ
	goto eT
Ec:
	OB = aeW + cn<<2
	goto Ed
eU:
	co = OR + K&15
	goto w
Ez:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ee:
	ae3 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+44)))
	if ae3 != 0 {
		goto EA
	}
	OF = 1020
EB:
	OG = OF + int32(uint32(K)>>14)
	hY = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if uint32(hY) <= uint32(OG) {
		co = hX - 1
		goto w
	}
	OH = 1
	OI = hX - OH
	hZ = *(*int32)(unsafe.Add(a, uint32(de)+4))
	ae4 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ+OG<<(uint(OH)%32)))))
	OJ = ae4 + int32(uint32(K)>>9)&31
	if uint32(hY) <= uint32(OJ) {
		co = OI
		goto w
	}
	tM = int32(uint32(K) >> 4)
	OK = tM & 31
	OL = int32(*(*int16)(unsafe.Add(a, uint32(hZ+OJ<<1))))
	OM = OL & 65535
	if 0 <= OL {
		goto EC
	}
	OO = hX - 1
	tN = OM&32767 + (tM&24 | int32(uint32(OK)>>3))
	if uint32(hY) <= uint32(tN) {
		co = OO
		goto w
	}
	OP = tM & 7
	OQ = OP + tN + 1
	if uint32(hY) <= uint32(OQ) {
		co = OO
		goto w
	}
	tO = 1
	ae6 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ+OQ<<(uint(tO)%32)))))
	ae7 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ+tN<<(uint(tO)%32)))))
	OR = ae6 | ae7<<(uint(OP<<(uint(tO)%32)+2)%32)&196608
	goto eU
EA:
	if uint32(OE) < 4097 {
		goto Ez
	}
	OF = 64
	goto EB
EC:
	ON = OM + OK
	if uint32(hY) <= uint32(ON) {
		co = OI
		goto w
	}
	ae5 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ+ON<<1))))
	OR = ae5
	goto eU
Ef:
	OS = ae2 + co<<2
	goto Eg
DQ:
	tP = U
	goto DR
DS:
	OV = h0
	goto DT
DU:
	afb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 6 < uint32(h0) {
		goto ED
	}
	OW = r
EE:
	tS = tP
	O6 = OU
	O7 = OW
	goto D4
ED:
	OW = afb
	goto EE
aS:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = mR
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(r))) = mU
	goto cC
eV:
	O5 = bc << 3
	if O5 == 0 {
		mU = mT
		goto aS
	}
	base.MemoryCopy(m, mT, r, O5)
	mU = mT
	goto aS
D3:
	O3 = tQ << 3
	if O3 != 0 {
		goto EF
	}
EG:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = tQ
	O4 = tR << 3
	if base.B2i32(536870911 < uint32(bc))|base.B2i32(2147483641 <= uint32(O4)) == 0 {
		goto EH
	}
	*(*int32)(unsafe.Add(a, uint32(h1)+12)) = O4
	*(*int32)(unsafe.Add(a, uint32(h1)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, h1+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
DZ:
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
DV:
	eK = tQ
	goto DW
DX:
	h2 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eK)) % 32))
	goto DY
D0:
	tR = OX
	goto D1
D2:
	if bc == mR {
		goto cC
	}
	if 536870910 < uint32(h2) {
		goto cD
	}
	eL = mR << 3
	if 2147483640 < uint32(eL) {
		goto cD
	}
	if uint32(bc) < 7 {
		goto EI
	}
	if 536870911 < uint32(bc) {
		goto cD
	}
	if uint32(tR<<3) < 2147483641 {
		goto EJ
	}
cD:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn193(m, 8, eL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EK:
	m.StepsLeft = b - 1
	O2 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if O2 != 0 {
		mT = O2
		goto eV
	}
	goto aT
EJ:
	if eL == 0 {
		goto EL
	}
	m.StepsLeft = b - 1
	O1 = Fn1064(m, mS, eL)
	a = m.M
	b = m.StepsLeft
	if O1 == 0 {
		goto aT
	}
	mU = O1
	goto aS
EI:
	if eL == 0 {
		goto EK
	}
	m.StepsLeft = b - 1
	OY = Fn1061(m, eL)
	a = m.M
	b = m.StepsLeft
	if OY == 0 {
		goto aT
	}
	mT = OY
	goto eV
EL:
	OZ = 0
	m.StepsLeft = b - 1
	O0 = Fn10868(m, 8, OZ)
	a = m.M
	b = m.StepsLeft
	if O0 == OZ {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1062(m, mS)
	a = m.M
	b = m.StepsLeft
	mU = O0
	goto aS
EF:
	base.MemoryCopy(m, r, mS, O3)
	goto EG
EH:
	m.StepsLeft = b - 1
	Fn1062(m, mS)
	a = m.M
	b = m.StepsLeft
	goto cC
D6:
	O8 = tU
	goto D7
D8:
	tV = tT
	goto D9
eW:
	afv = *(*int32)(unsafe.Add(a, uint32(y)))
	afw = base.B2i32(10 < uint32(cr))
	if 10 < uint32(cr) {
		goto EM
	}
	Pp = cr
EN:
	if Pp != 0 {
		goto eX
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	afx = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if t0 == afx {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = t0 + 1
	Pq = *(*int32)(unsafe.Add(a, uint32(j)+96))
	afy = *(*int32)(unsafe.Add(a, uint32(Pq)+16))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(t0))))
	afz = *(*int32)(unsafe.Add(a, uint32(Pq)+4))
	afA = int32(*(*uint16)(unsafe.Add(a, uint32(afz+int32(uint32(mY)>>5)&6))))
	mZ = *(*int32)(unsafe.Add(a, uint32(afy+(mY&63+afA)<<2)))
	if mZ&1073741568 == 55552 {
		goto EO
	}
	if mZ&1073741312 == 55296 {
		goto EP
	}
	Pr = 0
EQ:
	Ps = Pr | mY
ER:
	if 10 < uint32(cr) {
		goto ES
	}
	t1 = A
ET:
	Pt = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 10 < uint32(cr) {
		goto EU
	}
	Pu = 10
EV:
	if Pt != Pu {
		goto EW
	}
	afB = m.G0
	h3 = afB - 16
	m.G0 = h3
	t2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if 10 < uint32(bd) {
		goto EX
	}
	eO = bd
EY:
	if eO == -1 {
		goto eY
	}
	if eO != 0 {
		goto EZ
	}
	h4 = 0
E0:
	if h4 == -1 {
		goto eY
	}
	m0 = h4 + 1
	if uint32(m0) < uint32(eO) {
		goto E1
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(n)))
	Pw = 10
	if uint32(bd) <= uint32(Pw) {
		goto E2
	}
	t3 = bd
E3:
	if 10 <= uint32(h4) {
		goto E4
	}
	if 11 <= uint32(bd) {
		goto E5
	}
cE:
	m.G0 = h3 + 16
	afC = *(*int32)(unsafe.Add(a, uint32(y)))
	afD = *(*int32)(unsafe.Add(a, uint32(n)))
	PF = afC
	t4 = y
	PG = afD
E6:
	PH = PG + PF<<3
	*(*int32)(unsafe.Add(a, uint32(PH)+4)) = mZ
	*(*int32)(unsafe.Add(a, uint32(PH))) = Ps
	afE = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = afE + 1
eX:
	if bD == 0 {
		goto cF
	}
	afF = *(*int32)(unsafe.Add(a, uint32(y)))
	m4 = *(*int32)(unsafe.Add(a, uint32(A)))
	afG = base.B2i32(10 < uint32(m4))
	if 10 < uint32(m4) {
		goto E7
	}
	PI = m4
E8:
	if PI == 0 {
		goto cF
	}
	afH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 10 < uint32(m4) {
		goto E9
	}
	PJ = n
Fa:
	afI = *(*int32)(unsafe.Add(a, uint32(PJ)+4))
	if afI&1073741312 != 55296 {
		goto cF
	}
	PK = afG
Fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if PK&1 != 0 {
		goto Fc
	}
	PL = n
Fd:
	afK = *(*int32)(unsafe.Add(a, uint32(PL)+4))
	if afK&1073741312 == 55296 {
		goto Fe
	}
Ff:
	ah = 0
	ag8 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	ob = *(*int32)(unsafe.Add(a, uint32(f)+112))
	ag9 = base.B2i32(7 < uint32(ob))
	if 7 < uint32(ob) {
		goto Fg
	}
	ut = ob
Fh:
	if uint32(ut) <= 1 {
		Y = ah
		cm = ah
		bD = ah
		goto Q
	}
	aha = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(ob) {
		goto Fi
	}
	Tw = x
Fj:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+96))
	Tx = ut << 2
	oc = Tw
Fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uu = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 4278190080 <= uint32(uu) {
		goto Fl
	}
Fm:
	TO = 4
	TP = Tx - TO
	if TP != 0 {
		Tx = TP
		oc = oc + TO
		goto Fk
	}
	ahm = *(*int32)(unsafe.Add(a, uint32(f)+120))
	iP = *(*int32)(unsafe.Add(a, uint32(f)+112))
	ahn = base.B2i32(7 < uint32(iP))
	if 7 < uint32(iP) {
		goto Fn
	}
	ai = iP
Fo:
	if uint32(ai) < 2 {
		Y = ah
		cm = ah
		bD = ah
		goto Q
	}
	TQ = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(iP) {
		goto Fp
	}
	dg = x
Fq:
	if 21 <= uint32(ai) {
		goto Fr
	}
	if 7 < uint32(iP) {
		goto Fs
	}
	TS = l
Ft:
	uE = TS
	uG = dg
	iQ = uE
	uF = uG
Fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TT = *(*int32)(unsafe.Add(a, uint32(iQ)))
	TU = 24
	TV = int32(uint32(TT) >> (uint(TU) % 32))
	TW = *(*int32)(unsafe.Add(a, uint32(uF)))
	if uint32(TV) < uint32(int32(uint32(TW)>>(uint(TU)%32))) {
		goto Fv
	}
Fw:
	T1 = iQ + 4
	if dg+ai<<2 != T1 {
		uE = T1
		uG = iQ
		iQ = uE
		uF = uG
		goto Fu
	}
	Y = ah
	cm = ah
	bD = ah
	goto Q
eZ:
	if 10 < uint32(Pl) {
		goto Fx
	}
	Pn = A
Fy:
	*(*int32)(unsafe.Add(a, uint32(Pn))) = Pi + mX
	afu = *(*int32)(unsafe.Add(a, uint32(A)))
	Po = Pm
	cr = afu
	goto eW
Fz:
	aft = m.G0
	cq = aft - 32
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = mV
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = mV
	Ut = 154618822656
	*(*int64)(unsafe.Add(a, uint32(cq)+24)) = base.I64_extend_i32_u(cq+8) | Ut
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = base.I64_extend_i32_u(cq+12) | Ut
	m.StepsLeft = b - 1
	Fn197(m, 8389145, cq+16, 21664036)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nJ:
	afk = *(*int32)(unsafe.Add(a, uint32(j)+116))
	afl = base.B2i32(10 < uint32(cp))
	if 10 < uint32(cp) {
		goto FA
	}
	Pb = n
FB:
	afm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 10 < uint32(cp) {
		goto FC
	}
	mV = cp
FD:
	tW = Pb
	tX = mV
	Pc = afm
	Pd = Y
FE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tX == 0 {
		goto Fz
	}
	afn = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Pc
	Pe = afn & 16777215
	*(*int32)(unsafe.Add(a, uint32(j))) = Pe
	Pf = 1
	Pg = Pd - Pf
	if Pg != 0 {
		tW = tW + 8
		tX = tX - Pf
		Pc = Pe
		Pd = Pg
		goto FE
	}
	goto nK
FA:
	Pb = afk
	goto FB
FC:
	mV = Pa
	goto FD
nL:
	mW = Pa
	goto nM
nN:
	if 10 < uint32(cp) {
		goto FF
	}
	Ph = A
FG:
	*(*int32)(unsafe.Add(a, uint32(Ph))) = 0
	tY = *(*int32)(unsafe.Add(a, uint32(n)))
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if mW == Y {
		Po = tY
		cr = eN
		goto eW
	}
	Pi = mW - Y
	afp = *(*int32)(unsafe.Add(a, uint32(y)))
	afq = base.B2i32(10 < uint32(eN))
	if 10 < uint32(eN) {
		goto FH
	}
	mX = eN
FI:
	if Y == mX {
		Pl = eN
		Pm = tY
		goto eZ
	}
	Pj = Pi << 3
	if Pj != 0 {
		goto FJ
	}
FK:
	afr = *(*int32)(unsafe.Add(a, uint32(n)))
	afs = *(*int32)(unsafe.Add(a, uint32(A)))
	Pl = afs
	Pm = afr
	goto eZ
FF:
	Ph = y
	goto FG
FH:
	mX = afp
	goto FI
FJ:
	if 10 < uint32(eN) {
		goto FL
	}
	tZ = n
FM:
	Pk = 3
	base.MemoryCopy(m, tZ+mX<<(uint(Pk)%32), tZ+Y<<(uint(Pk)%32), Pj)
	goto FK
FL:
	tZ = tY
	goto FM
Fx:
	Pn = y
	goto Fy
EM:
	Pp = afv
	goto EN
EO:
	Ps = mY | -16777216
	goto ER
EP:
	Pr = mZ << 24
	goto EQ
ES:
	t1 = y
	goto ET
EU:
	Pu = cr
	goto EV
EW:
	if 10 < uint32(cr) {
		goto FN
	}
	Pv = n
FO:
	PF = Pt
	t4 = t1
	PG = Pv
	goto E6
FN:
	Pv = Po
	goto FO
aU:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = m0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(n))) = m3
	goto cE
e0:
	PE = bd << 3
	if PE == 0 {
		m3 = m2
		goto aU
	}
	base.MemoryCopy(m, m2, n, PE)
	m3 = m2
	goto aU
E5:
	PC = t2 << 3
	if PC != 0 {
		goto FP
	}
FQ:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = t2
	PD = t3 << 3
	if base.B2i32(536870911 < uint32(bd))|base.B2i32(2147483645 <= uint32(PD)) == 0 {
		goto FR
	}
	*(*int32)(unsafe.Add(a, uint32(h3)+12)) = PD
	*(*int32)(unsafe.Add(a, uint32(h3)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, h3+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E1:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EX:
	eO = t2
	goto EY
EZ:
	h4 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(eO)) % 32))
	goto E0
E2:
	t3 = Pw
	goto E3
E4:
	if bd == m0 {
		goto cE
	}
	if 536870910 < uint32(h4) {
		goto cG
	}
	eP = m0 << 3
	if 2147483644 < uint32(eP) {
		goto cG
	}
	if uint32(bd) < 11 {
		goto FS
	}
	if 536870911 < uint32(bd) {
		goto cG
	}
	if uint32(t3<<3) < 2147483645 {
		goto FT
	}
cG:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	Fn193(m, 4, eP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FU:
	m.StepsLeft = b - 1
	PB = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if PB != 0 {
		m2 = PB
		goto e0
	}
	goto aV
FT:
	if eP == 0 {
		goto FV
	}
	m.StepsLeft = b - 1
	PA = Fn1064(m, m1, eP)
	a = m.M
	b = m.StepsLeft
	if PA == 0 {
		goto aV
	}
	m3 = PA
	goto aU
FS:
	if eP == 0 {
		goto FU
	}
	m.StepsLeft = b - 1
	Px = Fn1061(m, eP)
	a = m.M
	b = m.StepsLeft
	if Px == 0 {
		goto aV
	}
	m2 = Px
	goto e0
FV:
	Py = 0
	m.StepsLeft = b - 1
	Pz = Fn10868(m, 4, Py)
	a = m.M
	b = m.StepsLeft
	if Pz == Py {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn1062(m, m1)
	a = m.M
	b = m.StepsLeft
	m3 = Pz
	goto aU
FP:
	base.MemoryCopy(m, n, m1, PC)
	goto FQ
FR:
	m.StepsLeft = b - 1
	Fn1062(m, m1)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	goto tb
E7:
	PI = afF
	goto E8
E9:
	PJ = afH
	goto Fa
Fc:
	PL = afJ
	goto Fd
Fe:
	m5 = f + 144
	afL = *(*int32)(unsafe.Add(a, uint32(j)+120))
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	afM = base.B2i32(10 < uint32(h5))
	if 10 < uint32(h5) {
		goto FW
	}
	t5 = h5
FX:
	if t5 == 0 {
		goto FY
	}
	h6 = j + 120
	t6 = j + 196
	if 10 < uint32(h5) {
		goto FZ
	}
	PM = t6
F0:
	PN = t5 - 1
	*(*int32)(unsafe.Add(a, uint32(PM))) = PN
	eQ = j + 116
	afN = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 10 < uint32(h5) {
		goto F1
	}
	h7 = eQ
F2:
	afO = *(*int32)(unsafe.Add(a, uint32(h7)))
	afP = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	PO = PN << 3
	if PO != 0 {
		goto F3
	}
F4:
	afQ = *(*int32)(unsafe.Add(a, uint32(h6)))
	df = *(*int32)(unsafe.Add(a, uint32(t6)))
	if 10 < uint32(df) {
		goto F5
	}
	PP = df
F6:
	if PP != 0 {
		goto e1
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	afR = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if t7 == afR {
		goto e1
	}
	afS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = t7 + 1
	PQ = *(*int32)(unsafe.Add(a, uint32(j)+96))
	afT = *(*int32)(unsafe.Add(a, uint32(PQ)+16))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(t7))))
	afU = *(*int32)(unsafe.Add(a, uint32(PQ)+4))
	afV = int32(*(*uint16)(unsafe.Add(a, uint32(afU+int32(uint32(m6)>>5)&6))))
	m7 = *(*int32)(unsafe.Add(a, uint32(afT+(m6&63+afV)<<2)))
	if m7&1073741568 == 55552 {
		goto F7
	}
	if m7&1073741312 == 55296 {
		goto F8
	}
	PR = 0
F9:
	PS = PR | m6
Ga:
	afW = base.B2i32(10 < uint32(df))
	if 10 < uint32(df) {
		goto Gb
	}
	t8 = t6
Gc:
	PT = *(*int32)(unsafe.Add(a, uint32(t8)))
	if 10 < uint32(df) {
		goto Gd
	}
	PU = 10
Ge:
	if PT != PU {
		goto Gf
	}
	m.StepsLeft = b - 1
	Fn258(m, eQ)
	a = m.M
	b = m.StepsLeft
	afX = *(*int32)(unsafe.Add(a, uint32(h6)))
	afY = *(*int32)(unsafe.Add(a, uint32(eQ)))
	t9 = h6
	PW = afX
	PX = afY
Gg:
	PY = PX + PW<<3
	*(*int32)(unsafe.Add(a, uint32(PY)+4)) = m7
	*(*int32)(unsafe.Add(a, uint32(PY))) = PS
	afZ = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = afZ + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(m5)+8)) = afP
	*(*int32)(unsafe.Add(a, uint32(m5)+4)) = afO
	*(*int32)(unsafe.Add(a, uint32(m5))) = 1
Gh:
	af0 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if af0 != 0 {
		goto Gi
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 21663872)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FW:
	t5 = afL
	goto FX
FY:
	*(*int32)(unsafe.Add(a, uint32(m5))) = 0
	goto Gh
FZ:
	PM = h6
	goto F0
F1:
	h7 = afN
	goto F2
F3:
	base.MemoryCopy(m, h7, h7+8, PO)
	goto F4
F5:
	PP = afQ
	goto F6
F7:
	PS = m6 | -16777216
	goto Ga
F8:
	PR = m7 << 24
	goto F9
Gb:
	t8 = h6
	goto Gc
Gd:
	PU = df
	goto Ge
Gf:
	if 10 < uint32(df) {
		goto Gj
	}
	PV = eQ
Gk:
	t9 = t8
	PW = PT
	PX = PV
	goto Gg
Gj:
	PV = afS
	goto Gk
e:
	ag5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ag5 + 1
	ag6 = *(*int32)(unsafe.Add(a, uint32(y)))
	us = *(*int32)(unsafe.Add(a, uint32(A)))
	ag7 = base.B2i32(10 < uint32(us))
	if 10 < uint32(us) {
		goto Gl
	}
	Tv = us
Gm:
	if Tv != 0 {
		PK = ag7
		goto Fb
	}
	goto Ff
Gi:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	eS = 7
	af1 = base.B2i32(uint32(eS) < uint32(eR))
	if uint32(eS) < uint32(eR) {
		goto Gn
	}
	be = eS
Go:
	af2 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if uint32(eS) < uint32(eR) {
		goto Gp
	}
	bf = x
Gq:
	bg = f + 112
	if uint32(eS) < uint32(eR) {
		goto Gr
	}
	bh = bg
Gs:
	if uint32(eS) < uint32(eR) {
		goto Gt
	}
	PZ = 0
Gu:
	L = *(*int32)(unsafe.Add(a, uint32(PZ+bg)))
	ua = *(*int32)(unsafe.Add(a, uint32(f)+148))
	P0 = ua & 16777215
	P1 = P0 - 832
	if 3138 <= uint32(P1) {
		goto Gv
	}
	switch P1 {
	case 0:
		goto Gw
	case 1:
		goto Gx
	case 2:
		goto Gy
	case 3:
		goto Gz
	case 4:
		goto GA
	default:
	}
	switch P0 - 3955 {
	case 0:
		goto GB
	default:
	case 2:
		goto GC
	case 14:
		goto GD
	}
Gy:
	if L == be {
		goto GE
	}
	Qt = bh
	Qu = L
	Qv = bf
GF:
	*(*int32)(unsafe.Add(a, uint32(Qv+Qu<<2))) = ua
	bv = Qt
	goto e
Gn:
	be = eR
	goto Go
Gp:
	bf = af2
	goto Gq
Gr:
	bh = l
	goto Gs
Gt:
	PZ = 8
	goto Gu
Gv:
	if L == be {
		goto GG
	}
	Qe = bh
	Qf = L
	Qg = bf
GH:
	*(*int32)(unsafe.Add(a, uint32(Qg+Qf<<2))) = ua
	bv = Qe
	goto e
GG:
	af3 = m.G0
	h8 = af3 - 16
	m.G0 = h8
	af4 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 7 < uint32(bi) {
		goto GI
	}
	m8 = bi
GJ:
	if m8 == -1 {
		goto e2
	}
	if m8 != 0 {
		goto GK
	}
	h9 = 0
GL:
	if h9 == -1 {
		goto e2
	}
	m9 = h9 + 1
	P2 = 8
	if uint32(P2) <= uint32(bi) {
		goto GM
	}
	P3 = 0
GN:
	ia = *(*int32)(unsafe.Add(a, uint32(bg+P3)))
	if uint32(m9) < uint32(ia) {
		goto GO
	}
	P4 = f + 116
	na = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	P5 = 7
	if uint32(bi) <= uint32(P5) {
		goto GP
	}
	ub = bi
GQ:
	if 7 <= uint32(h9) {
		goto GR
	}
	if 8 <= uint32(bi) {
		goto GS
	}
cH:
	m.G0 = h8 + 16
	af5 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	af6 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Qe = l
	Qf = af5
	Qg = af6
	goto GH
aW:
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = nc
	*(*int32)(unsafe.Add(a, uint32(bg))) = m9
	goto cH
e3:
	Qd = ia << 2
	if Qd == 0 {
		nc = nb
		goto aW
	}
	base.MemoryCopy(m, nb, P4, Qd)
	nc = nb
	goto aW
GS:
	Qb = ia << 2
	if Qb != 0 {
		goto GT
	}
GU:
	*(*int32)(unsafe.Add(a, uint32(bg))) = ia
	Qc = ub << 2
	if base.B2i32(1073741823 < uint32(bi))|base.B2i32(2147483645 <= uint32(Qc)) == 0 {
		goto GV
	}
	*(*int32)(unsafe.Add(a, uint32(h8)+12)) = Qc
	*(*int32)(unsafe.Add(a, uint32(h8)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, h8+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GO:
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
GI:
	m8 = af4
	goto GJ
GK:
	h9 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(m8)) % 32))
	goto GL
GM:
	P3 = P2
	goto GN
GP:
	ub = P5
	goto GQ
GR:
	if bi == m9 {
		goto cH
	}
	if 1073741822 < uint32(h9) {
		goto cI
	}
	eT = m9 << 2
	if 2147483644 < uint32(eT) {
		goto cI
	}
	if uint32(bi) < 8 {
		goto GW
	}
	if 1073741823 < uint32(bi) {
		goto cI
	}
	if uint32(ub<<2) < 2147483645 {
		goto GX
	}
cI:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn193(m, 4, eT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GY:
	m.StepsLeft = b - 1
	Qa = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Qa != 0 {
		nb = Qa
		goto e3
	}
	goto aX
GX:
	if eT == 0 {
		goto GZ
	}
	m.StepsLeft = b - 1
	P9 = Fn1064(m, na, eT)
	a = m.M
	b = m.StepsLeft
	if P9 == 0 {
		goto aX
	}
	nc = P9
	goto aW
GW:
	if eT == 0 {
		goto GY
	}
	m.StepsLeft = b - 1
	P6 = Fn1061(m, eT)
	a = m.M
	b = m.StepsLeft
	if P6 == 0 {
		goto aX
	}
	nb = P6
	goto e3
GZ:
	P7 = 0
	m.StepsLeft = b - 1
	P8 = Fn10868(m, 4, P7)
	a = m.M
	b = m.StepsLeft
	if P8 == P7 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1062(m, na)
	a = m.M
	b = m.StepsLeft
	nc = P8
	goto aW
GT:
	base.MemoryCopy(m, P4, na, Qb)
	goto GU
GV:
	m.StepsLeft = b - 1
	Fn1062(m, na)
	a = m.M
	b = m.StepsLeft
	goto cH
GD:
	if L == be {
		goto G0
	}
	uq = bh
	S8 = L
	S9 = bf
G1:
	*(*int32)(unsafe.Add(a, uint32(S9+S8<<2))) = -2130702479
	agY = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = agY + 1
	Ta = f + 112
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	agZ = base.B2i32(7 < uint32(e8))
	if 7 < uint32(e8) {
		goto G2
	}
	Tb = 0
G3:
	Tc = *(*int32)(unsafe.Add(a, uint32(Ta+Tb)))
	if 7 < uint32(e8) {
		goto G4
	}
	Td = 7
G5:
	if Tc != Td {
		goto G6
	}
	cD = f + 112
	ag1 = m.G0
	iJ = ag1 - 16
	m.G0 = iJ
	ag2 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 7 < uint32(bu) {
		goto G7
	}
	n6 = bu
G8:
	if n6 == -1 {
		goto e4
	}
	if n6 != 0 {
		goto G9
	}
	iK = 0
Ha:
	if iK == -1 {
		goto e4
	}
	n7 = iK + 1
	Tg = 8
	if uint32(Tg) <= uint32(bu) {
		goto Hb
	}
	Th = 0
Hc:
	iL = *(*int32)(unsafe.Add(a, uint32(cD+Th)))
	if uint32(n7) < uint32(iL) {
		goto Hd
	}
	Ti = f + 116
	n8 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	Tj = 7
	if uint32(bu) <= uint32(Tj) {
		goto He
	}
	ur = bu
Hf:
	if 7 <= uint32(iK) {
		goto Hg
	}
	if 8 <= uint32(bu) {
		goto Hh
	}
cJ:
	m.G0 = iJ + 16
	ag3 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	ag4 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Ts = ag3
	Tt = ag4
	Tu = l
Hi:
	*(*int32)(unsafe.Add(a, uint32(Tt+Ts<<2))) = -2113925248
	bv = Tu
	goto e
GC:
	if L == be {
		goto Hj
	}
	un = bh
	Sz = L
	SA = bf
Hk:
	*(*int32)(unsafe.Add(a, uint32(SA+Sz<<2))) = -2130702479
	agN = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(un))) = agN + 1
	SB = f + 112
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	agO = base.B2i32(7 < uint32(e5))
	if 7 < uint32(e5) {
		goto Hl
	}
	SC = 0
Hm:
	SD = *(*int32)(unsafe.Add(a, uint32(SB+SC)))
	if 7 < uint32(e5) {
		goto Hn
	}
	SE = 7
Ho:
	if SD != SE {
		goto Hp
	}
	cB = f + 112
	agQ = m.G0
	iD = agQ - 16
	m.G0 = iD
	agR = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 7 < uint32(bs) {
		goto Hq
	}
	nW = bs
Hr:
	if nW == -1 {
		goto e5
	}
	if nW != 0 {
		goto Hs
	}
	iE = 0
Ht:
	if iE == -1 {
		goto e5
	}
	nX = iE + 1
	SH = 8
	if uint32(SH) <= uint32(bs) {
		goto Hu
	}
	SI = 0
Hv:
	iF = *(*int32)(unsafe.Add(a, uint32(cB+SI)))
	if uint32(nX) < uint32(iF) {
		goto Hw
	}
	SJ = f + 116
	nY = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	SK = 7
	if uint32(bs) <= uint32(SK) {
		goto Hx
	}
	uo = bs
Hy:
	if 7 <= uint32(iE) {
		goto Hz
	}
	if 8 <= uint32(bs) {
		goto HA
	}
cK:
	m.G0 = iD + 16
	agS = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agT = *(*int32)(unsafe.Add(a, uint32(f)+116))
	ST = agS
	SU = agT
	SV = l
HB:
	*(*int32)(unsafe.Add(a, uint32(SU+ST<<2))) = -2080370828
	bv = SV
	goto e
GB:
	if L == be {
		goto HC
	}
	uk = bh
	R0 = L
	R1 = bf
HD:
	*(*int32)(unsafe.Add(a, uint32(R1+R0<<2))) = -2130702479
	agC = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = agC + 1
	R2 = f + 112
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	agD = base.B2i32(7 < uint32(e2))
	if 7 < uint32(e2) {
		goto HE
	}
	R3 = 0
HF:
	R4 = *(*int32)(unsafe.Add(a, uint32(R2+R3)))
	if 7 < uint32(e2) {
		goto HG
	}
	R5 = 7
HH:
	if R4 != R5 {
		goto HI
	}
	cz = f + 112
	agF = m.G0
	ix = agF - 16
	m.G0 = ix
	agG = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 7 < uint32(bq) {
		goto HJ
	}
	nM = bq
HK:
	if nM == -1 {
		goto e6
	}
	if nM != 0 {
		goto HL
	}
	iy = 0
HM:
	if iy == -1 {
		goto e6
	}
	nN = iy + 1
	R8 = 8
	if uint32(R8) <= uint32(bq) {
		goto HN
	}
	R9 = 0
HO:
	iz = *(*int32)(unsafe.Add(a, uint32(cz+R9)))
	if uint32(nN) < uint32(iz) {
		goto HP
	}
	Sa = f + 116
	nO = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	Sb = 7
	if uint32(bq) <= uint32(Sb) {
		goto HQ
	}
	ul = bq
HR:
	if 7 <= uint32(iy) {
		goto HS
	}
	if 8 <= uint32(bq) {
		goto HT
	}
cL:
	m.G0 = ix + 16
	agH = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agI = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Sk = agH
	Sl = agI
	Sm = l
HU:
	*(*int32)(unsafe.Add(a, uint32(Sl+Sk<<2))) = -2113925262
	bv = Sm
	goto e
GA:
	if L == be {
		goto HV
	}
	uh = bh
	Rr = L
	Rs = bf
HW:
	*(*int32)(unsafe.Add(a, uint32(Rs+Rr<<2))) = -436206840
	agr = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = agr + 1
	Rt = f + 112
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+112))
	ags = base.B2i32(7 < uint32(eZ))
	if 7 < uint32(eZ) {
		goto HX
	}
	Ru = 0
HY:
	Rv = *(*int32)(unsafe.Add(a, uint32(Rt+Ru)))
	if 7 < uint32(eZ) {
		goto HZ
	}
	Rw = 7
H0:
	if Rv != Rw {
		goto H1
	}
	cx = f + 112
	agu = m.G0
	ir = agu - 16
	m.G0 = ir
	agv = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 7 < uint32(bo) {
		goto H2
	}
	nC = bo
H3:
	if nC == -1 {
		goto e7
	}
	if nC != 0 {
		goto H4
	}
	is = 0
H5:
	if is == -1 {
		goto e7
	}
	nD = is + 1
	Rz = 8
	if uint32(Rz) <= uint32(bo) {
		goto H6
	}
	RA = 0
H7:
	it = *(*int32)(unsafe.Add(a, uint32(cx+RA)))
	if uint32(nD) < uint32(it) {
		goto H8
	}
	RB = f + 116
	nE = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	RC = 7
	if uint32(bo) <= uint32(RC) {
		goto H9
	}
	ui = bo
Ia:
	if 7 <= uint32(is) {
		goto Ib
	}
	if 8 <= uint32(bo) {
		goto Ic
	}
cM:
	m.G0 = ir + 16
	agw = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agx = *(*int32)(unsafe.Add(a, uint32(f)+116))
	RL = agw
	RM = agx
	RN = l
Id:
	*(*int32)(unsafe.Add(a, uint32(RM+RL<<2))) = -436206847
	bv = RN
	goto e
Gz:
	if L == be {
		goto Ie
	}
	Rc = bh
	Rd = L
	Re = bf
If:
	*(*int32)(unsafe.Add(a, uint32(Re+Rd<<2))) = -436206829
	bv = Rc
	goto e
Gx:
	if L == be {
		goto Ig
	}
	QX = bh
	QY = L
	QZ = bf
Ih:
	*(*int32)(unsafe.Add(a, uint32(QZ+QY<<2))) = -436206847
	bv = QX
	goto e
Gw:
	if L == be {
		goto Ii
	}
	QI = bh
	QJ = L
	QK = bf
Ij:
	*(*int32)(unsafe.Add(a, uint32(QK+QJ<<2))) = -436206848
	bv = QI
	goto e
GE:
	cs = f + 112
	af7 = m.G0
	ib = af7 - 16
	m.G0 = ib
	af8 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 7 < uint32(bj) {
		goto Ik
	}
	nd = bj
Il:
	if nd == -1 {
		goto e8
	}
	if nd != 0 {
		goto Im
	}
	ic = 0
In:
	if ic == -1 {
		goto e8
	}
	ne = ic + 1
	Qh = 8
	if uint32(Qh) <= uint32(bj) {
		goto Io
	}
	Qi = 0
Ip:
	id = *(*int32)(unsafe.Add(a, uint32(cs+Qi)))
	if uint32(ne) < uint32(id) {
		goto Iq
	}
	Qj = f + 116
	nf = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	Qk = 7
	if uint32(bj) <= uint32(Qk) {
		goto Ir
	}
	uc = bj
Is:
	if 7 <= uint32(ic) {
		goto It
	}
	if 8 <= uint32(bj) {
		goto Iu
	}
cN:
	m.G0 = ib + 16
	af9 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	aga = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Qt = l
	Qu = af9
	Qv = aga
	goto GF
aY:
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = nh
	*(*int32)(unsafe.Add(a, uint32(cs))) = ne
	goto cN
e9:
	Qs = id << 2
	if Qs == 0 {
		nh = ng
		goto aY
	}
	base.MemoryCopy(m, ng, Qj, Qs)
	nh = ng
	goto aY
Iu:
	Qq = id << 2
	if Qq != 0 {
		goto Iv
	}
Iw:
	*(*int32)(unsafe.Add(a, uint32(cs))) = id
	Qr = uc << 2
	if base.B2i32(1073741823 < uint32(bj))|base.B2i32(2147483645 <= uint32(Qr)) == 0 {
		goto Ix
	}
	*(*int32)(unsafe.Add(a, uint32(ib)+12)) = Qr
	*(*int32)(unsafe.Add(a, uint32(ib)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ib+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Iq:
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
Ik:
	nd = af8
	goto Il
Im:
	ic = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nd)) % 32))
	goto In
Io:
	Qi = Qh
	goto Ip
Ir:
	uc = Qk
	goto Is
It:
	if bj == ne {
		goto cN
	}
	if 1073741822 < uint32(ic) {
		goto cO
	}
	eU = ne << 2
	if 2147483644 < uint32(eU) {
		goto cO
	}
	if uint32(bj) < 8 {
		goto Iy
	}
	if 1073741823 < uint32(bj) {
		goto cO
	}
	if uint32(uc<<2) < 2147483645 {
		goto Iz
	}
cO:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn193(m, 4, eU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IA:
	m.StepsLeft = b - 1
	Qp = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Qp != 0 {
		ng = Qp
		goto e9
	}
	goto aZ
Iz:
	if eU == 0 {
		goto IB
	}
	m.StepsLeft = b - 1
	Qo = Fn1064(m, nf, eU)
	a = m.M
	b = m.StepsLeft
	if Qo == 0 {
		goto aZ
	}
	nh = Qo
	goto aY
Iy:
	if eU == 0 {
		goto IA
	}
	m.StepsLeft = b - 1
	Ql = Fn1061(m, eU)
	a = m.M
	b = m.StepsLeft
	if Ql == 0 {
		goto aZ
	}
	ng = Ql
	goto e9
IB:
	Qm = 0
	m.StepsLeft = b - 1
	Qn = Fn10868(m, 4, Qm)
	a = m.M
	b = m.StepsLeft
	if Qn == Qm {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, nf)
	a = m.M
	b = m.StepsLeft
	nh = Qn
	goto aY
Iv:
	base.MemoryCopy(m, Qj, nf, Qq)
	goto Iw
Ix:
	m.StepsLeft = b - 1
	Fn1062(m, nf)
	a = m.M
	b = m.StepsLeft
	goto cN
Ii:
	ct = f + 112
	agb = m.G0
	ie = agb - 16
	m.G0 = ie
	agc = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 7 < uint32(bk) {
		goto IC
	}
	ni = bk
ID:
	if ni == -1 {
		goto fa
	}
	if ni != 0 {
		goto IE
	}
	ig = 0
IF:
	if ig == -1 {
		goto fa
	}
	nj = ig + 1
	Qw = 8
	if uint32(Qw) <= uint32(bk) {
		goto IG
	}
	Qx = 0
IH:
	ih = *(*int32)(unsafe.Add(a, uint32(ct+Qx)))
	if uint32(nj) < uint32(ih) {
		goto II
	}
	Qy = f + 116
	nk = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Qz = 7
	if uint32(bk) <= uint32(Qz) {
		goto IJ
	}
	ud = bk
IK:
	if 7 <= uint32(ig) {
		goto IL
	}
	if 8 <= uint32(bk) {
		goto IM
	}
cP:
	m.G0 = ie + 16
	agd = *(*int32)(unsafe.Add(a, uint32(f)+120))
	age = *(*int32)(unsafe.Add(a, uint32(f)+116))
	QI = l
	QJ = agd
	QK = age
	goto Ij
a0:
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = ih
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = nm
	*(*int32)(unsafe.Add(a, uint32(ct))) = nj
	goto cP
fb:
	QH = ih << 2
	if QH == 0 {
		nm = nl
		goto a0
	}
	base.MemoryCopy(m, nl, Qy, QH)
	nm = nl
	goto a0
IM:
	QF = ih << 2
	if QF != 0 {
		goto IN
	}
IO:
	*(*int32)(unsafe.Add(a, uint32(ct))) = ih
	QG = ud << 2
	if base.B2i32(1073741823 < uint32(bk))|base.B2i32(2147483645 <= uint32(QG)) == 0 {
		goto IP
	}
	*(*int32)(unsafe.Add(a, uint32(ie)+12)) = QG
	*(*int32)(unsafe.Add(a, uint32(ie)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ie+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
II:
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
IC:
	ni = agc
	goto ID
IE:
	ig = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ni)) % 32))
	goto IF
IG:
	Qx = Qw
	goto IH
IJ:
	ud = Qz
	goto IK
IL:
	if bk == nj {
		goto cP
	}
	if 1073741822 < uint32(ig) {
		goto cQ
	}
	eV = nj << 2
	if 2147483644 < uint32(eV) {
		goto cQ
	}
	if uint32(bk) < 8 {
		goto IQ
	}
	if 1073741823 < uint32(bk) {
		goto cQ
	}
	if uint32(ud<<2) < 2147483645 {
		goto IR
	}
cQ:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn193(m, 4, eV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IS:
	m.StepsLeft = b - 1
	QE = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if QE != 0 {
		nl = QE
		goto fb
	}
	goto a1
IR:
	if eV == 0 {
		goto IT
	}
	m.StepsLeft = b - 1
	QD = Fn1064(m, nk, eV)
	a = m.M
	b = m.StepsLeft
	if QD == 0 {
		goto a1
	}
	nm = QD
	goto a0
IQ:
	if eV == 0 {
		goto IS
	}
	m.StepsLeft = b - 1
	QA = Fn1061(m, eV)
	a = m.M
	b = m.StepsLeft
	if QA == 0 {
		goto a1
	}
	nl = QA
	goto fb
IT:
	QB = 0
	m.StepsLeft = b - 1
	QC = Fn10868(m, 4, QB)
	a = m.M
	b = m.StepsLeft
	if QC == QB {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, nk)
	a = m.M
	b = m.StepsLeft
	nm = QC
	goto a0
IN:
	base.MemoryCopy(m, Qy, nk, QF)
	goto IO
IP:
	m.StepsLeft = b - 1
	Fn1062(m, nk)
	a = m.M
	b = m.StepsLeft
	goto cP
Ig:
	cu = f + 112
	agf = m.G0
	ii = agf - 16
	m.G0 = ii
	agg = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 7 < uint32(bl) {
		goto IU
	}
	nn = bl
IV:
	if nn == -1 {
		goto fc
	}
	if nn != 0 {
		goto IW
	}
	ij = 0
IX:
	if ij == -1 {
		goto fc
	}
	no = ij + 1
	QL = 8
	if uint32(QL) <= uint32(bl) {
		goto IY
	}
	QM = 0
IZ:
	ik = *(*int32)(unsafe.Add(a, uint32(cu+QM)))
	if uint32(no) < uint32(ik) {
		goto I0
	}
	QN = f + 116
	np = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	QO = 7
	if uint32(bl) <= uint32(QO) {
		goto I1
	}
	ue = bl
I2:
	if 7 <= uint32(ij) {
		goto I3
	}
	if 8 <= uint32(bl) {
		goto I4
	}
cR:
	m.G0 = ii + 16
	agh = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agi = *(*int32)(unsafe.Add(a, uint32(f)+116))
	QX = l
	QY = agh
	QZ = agi
	goto Ih
a2:
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = ik
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = nr
	*(*int32)(unsafe.Add(a, uint32(cu))) = no
	goto cR
fd:
	QW = ik << 2
	if QW == 0 {
		nr = nq
		goto a2
	}
	base.MemoryCopy(m, nq, QN, QW)
	nr = nq
	goto a2
I4:
	QU = ik << 2
	if QU != 0 {
		goto I5
	}
I6:
	*(*int32)(unsafe.Add(a, uint32(cu))) = ik
	QV = ue << 2
	if base.B2i32(1073741823 < uint32(bl))|base.B2i32(2147483645 <= uint32(QV)) == 0 {
		goto I7
	}
	*(*int32)(unsafe.Add(a, uint32(ii)+12)) = QV
	*(*int32)(unsafe.Add(a, uint32(ii)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ii+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I0:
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
IU:
	nn = agg
	goto IV
IW:
	ij = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nn)) % 32))
	goto IX
IY:
	QM = QL
	goto IZ
I1:
	ue = QO
	goto I2
I3:
	if bl == no {
		goto cR
	}
	if 1073741822 < uint32(ij) {
		goto cS
	}
	eW = no << 2
	if 2147483644 < uint32(eW) {
		goto cS
	}
	if uint32(bl) < 8 {
		goto I8
	}
	if 1073741823 < uint32(bl) {
		goto cS
	}
	if uint32(ue<<2) < 2147483645 {
		goto I9
	}
cS:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	Fn193(m, 4, eW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ja:
	m.StepsLeft = b - 1
	QT = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if QT != 0 {
		nq = QT
		goto fd
	}
	goto a3
I9:
	if eW == 0 {
		goto Jb
	}
	m.StepsLeft = b - 1
	QS = Fn1064(m, np, eW)
	a = m.M
	b = m.StepsLeft
	if QS == 0 {
		goto a3
	}
	nr = QS
	goto a2
I8:
	if eW == 0 {
		goto Ja
	}
	m.StepsLeft = b - 1
	QP = Fn1061(m, eW)
	a = m.M
	b = m.StepsLeft
	if QP == 0 {
		goto a3
	}
	nq = QP
	goto fd
Jb:
	QQ = 0
	m.StepsLeft = b - 1
	QR = Fn10868(m, 4, QQ)
	a = m.M
	b = m.StepsLeft
	if QR == QQ {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, np)
	a = m.M
	b = m.StepsLeft
	nr = QR
	goto a2
I5:
	base.MemoryCopy(m, QN, np, QU)
	goto I6
I7:
	m.StepsLeft = b - 1
	Fn1062(m, np)
	a = m.M
	b = m.StepsLeft
	goto cR
Ie:
	cv = f + 112
	agj = m.G0
	il = agj - 16
	m.G0 = il
	agk = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 7 < uint32(bm) {
		goto Jc
	}
	ns = bm
Jd:
	if ns == -1 {
		goto fe
	}
	if ns != 0 {
		goto Je
	}
	im = 0
Jf:
	if im == -1 {
		goto fe
	}
	nt = im + 1
	Q0 = 8
	if uint32(Q0) <= uint32(bm) {
		goto Jg
	}
	Q1 = 0
Jh:
	in = *(*int32)(unsafe.Add(a, uint32(cv+Q1)))
	if uint32(nt) < uint32(in) {
		goto Ji
	}
	Q2 = f + 116
	nu = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	Q3 = 7
	if uint32(bm) <= uint32(Q3) {
		goto Jj
	}
	uf = bm
Jk:
	if 7 <= uint32(im) {
		goto Jl
	}
	if 8 <= uint32(bm) {
		goto Jm
	}
cT:
	m.G0 = il + 16
	agl = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agm = *(*int32)(unsafe.Add(a, uint32(f)+116))
	Rc = l
	Rd = agl
	Re = agm
	goto If
a4:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = in
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = nw
	*(*int32)(unsafe.Add(a, uint32(cv))) = nt
	goto cT
ff:
	Rb = in << 2
	if Rb == 0 {
		nw = nv
		goto a4
	}
	base.MemoryCopy(m, nv, Q2, Rb)
	nw = nv
	goto a4
Jm:
	Q9 = in << 2
	if Q9 != 0 {
		goto Jn
	}
Jo:
	*(*int32)(unsafe.Add(a, uint32(cv))) = in
	Ra = uf << 2
	if base.B2i32(1073741823 < uint32(bm))|base.B2i32(2147483645 <= uint32(Ra)) == 0 {
		goto Jp
	}
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = Ra
	*(*int32)(unsafe.Add(a, uint32(il)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, il+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ji:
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
Jc:
	ns = agk
	goto Jd
Je:
	im = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ns)) % 32))
	goto Jf
Jg:
	Q1 = Q0
	goto Jh
Jj:
	uf = Q3
	goto Jk
Jl:
	if bm == nt {
		goto cT
	}
	if 1073741822 < uint32(im) {
		goto cU
	}
	eX = nt << 2
	if 2147483644 < uint32(eX) {
		goto cU
	}
	if uint32(bm) < 8 {
		goto Jq
	}
	if 1073741823 < uint32(bm) {
		goto cU
	}
	if uint32(uf<<2) < 2147483645 {
		goto Jr
	}
cU:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn193(m, 4, eX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Js:
	m.StepsLeft = b - 1
	Q8 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Q8 != 0 {
		nv = Q8
		goto ff
	}
	goto a5
Jr:
	if eX == 0 {
		goto Jt
	}
	m.StepsLeft = b - 1
	Q7 = Fn1064(m, nu, eX)
	a = m.M
	b = m.StepsLeft
	if Q7 == 0 {
		goto a5
	}
	nw = Q7
	goto a4
Jq:
	if eX == 0 {
		goto Js
	}
	m.StepsLeft = b - 1
	Q4 = Fn1061(m, eX)
	a = m.M
	b = m.StepsLeft
	if Q4 == 0 {
		goto a5
	}
	nv = Q4
	goto ff
Jt:
	Q5 = 0
	m.StepsLeft = b - 1
	Q6 = Fn10868(m, 4, Q5)
	a = m.M
	b = m.StepsLeft
	if Q6 == Q5 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn1062(m, nu)
	a = m.M
	b = m.StepsLeft
	nw = Q6
	goto a4
Jn:
	base.MemoryCopy(m, Q2, nu, Q9)
	goto Jo
Jp:
	m.StepsLeft = b - 1
	Fn1062(m, nu)
	a = m.M
	b = m.StepsLeft
	goto cT
HV:
	cw = f + 112
	agn = m.G0
	io = agn - 16
	m.G0 = io
	ago = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 7 < uint32(bn) {
		goto Ju
	}
	nx = bn
Jv:
	if nx == -1 {
		goto fg
	}
	if nx != 0 {
		goto Jw
	}
	ip = 0
Jx:
	if ip == -1 {
		goto fg
	}
	ny = ip + 1
	Rf = 8
	if uint32(Rf) <= uint32(bn) {
		goto Jy
	}
	Rg = 0
Jz:
	iq = *(*int32)(unsafe.Add(a, uint32(cw+Rg)))
	if uint32(ny) < uint32(iq) {
		goto JA
	}
	Rh = f + 116
	nz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	Ri = 7
	if uint32(bn) <= uint32(Ri) {
		goto JB
	}
	ug = bn
JC:
	if 7 <= uint32(ip) {
		goto JD
	}
	if 8 <= uint32(bn) {
		goto JE
	}
cV:
	m.G0 = io + 16
	agp = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agq = *(*int32)(unsafe.Add(a, uint32(f)+116))
	uh = l
	Rr = agp
	Rs = agq
	goto HW
a6:
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = nB
	*(*int32)(unsafe.Add(a, uint32(cw))) = ny
	goto cV
fh:
	Rq = iq << 2
	if Rq == 0 {
		nB = nA
		goto a6
	}
	base.MemoryCopy(m, nA, Rh, Rq)
	nB = nA
	goto a6
JE:
	Ro = iq << 2
	if Ro != 0 {
		goto JF
	}
JG:
	*(*int32)(unsafe.Add(a, uint32(cw))) = iq
	Rp = ug << 2
	if base.B2i32(1073741823 < uint32(bn))|base.B2i32(2147483645 <= uint32(Rp)) == 0 {
		goto JH
	}
	*(*int32)(unsafe.Add(a, uint32(io)+12)) = Rp
	*(*int32)(unsafe.Add(a, uint32(io)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, io+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JA:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ju:
	nx = ago
	goto Jv
Jw:
	ip = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nx)) % 32))
	goto Jx
Jy:
	Rg = Rf
	goto Jz
JB:
	ug = Ri
	goto JC
JD:
	if bn == ny {
		goto cV
	}
	if 1073741822 < uint32(ip) {
		goto cW
	}
	eY = ny << 2
	if 2147483644 < uint32(eY) {
		goto cW
	}
	if uint32(bn) < 8 {
		goto JI
	}
	if 1073741823 < uint32(bn) {
		goto cW
	}
	if uint32(ug<<2) < 2147483645 {
		goto JJ
	}
cW:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	Fn193(m, 4, eY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JK:
	m.StepsLeft = b - 1
	Rn = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Rn != 0 {
		nA = Rn
		goto fh
	}
	goto a7
JJ:
	if eY == 0 {
		goto JL
	}
	m.StepsLeft = b - 1
	Rm = Fn1064(m, nz, eY)
	a = m.M
	b = m.StepsLeft
	if Rm == 0 {
		goto a7
	}
	nB = Rm
	goto a6
JI:
	if eY == 0 {
		goto JK
	}
	m.StepsLeft = b - 1
	Rj = Fn1061(m, eY)
	a = m.M
	b = m.StepsLeft
	if Rj == 0 {
		goto a7
	}
	nA = Rj
	goto fh
JL:
	Rk = 0
	m.StepsLeft = b - 1
	Rl = Fn10868(m, 4, Rk)
	a = m.M
	b = m.StepsLeft
	if Rl == Rk {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn1062(m, nz)
	a = m.M
	b = m.StepsLeft
	nB = Rl
	goto a6
JF:
	base.MemoryCopy(m, Rh, nz, Ro)
	goto JG
JH:
	m.StepsLeft = b - 1
	Fn1062(m, nz)
	a = m.M
	b = m.StepsLeft
	goto cV
HX:
	Ru = 8
	goto HY
HZ:
	Rw = eZ
	goto H0
H1:
	agt = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(eZ) {
		goto JM
	}
	Rx = x
JN:
	if 7 < uint32(eZ) {
		goto JO
	}
	Ry = Rt
JP:
	RL = Rv
	RM = Rx
	RN = Ry
	goto Id
JM:
	Rx = agt
	goto JN
JO:
	Ry = l
	goto JP
a8:
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = it
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = nG
	*(*int32)(unsafe.Add(a, uint32(cx))) = nD
	goto cM
fi:
	RK = it << 2
	if RK == 0 {
		nG = nF
		goto a8
	}
	base.MemoryCopy(m, nF, RB, RK)
	nG = nF
	goto a8
Ic:
	RI = it << 2
	if RI != 0 {
		goto JQ
	}
JR:
	*(*int32)(unsafe.Add(a, uint32(cx))) = it
	RJ = ui << 2
	if base.B2i32(1073741823 < uint32(bo))|base.B2i32(2147483645 <= uint32(RJ)) == 0 {
		goto JS
	}
	*(*int32)(unsafe.Add(a, uint32(ir)+12)) = RJ
	*(*int32)(unsafe.Add(a, uint32(ir)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ir+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H8:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H2:
	nC = agv
	goto H3
H4:
	is = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nC)) % 32))
	goto H5
H6:
	RA = Rz
	goto H7
H9:
	ui = RC
	goto Ia
Ib:
	if bo == nD {
		goto cM
	}
	if 1073741822 < uint32(is) {
		goto cX
	}
	e0 = nD << 2
	if 2147483644 < uint32(e0) {
		goto cX
	}
	if uint32(bo) < 8 {
		goto JT
	}
	if 1073741823 < uint32(bo) {
		goto cX
	}
	if uint32(ui<<2) < 2147483645 {
		goto JU
	}
cX:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	Fn193(m, 4, e0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JV:
	m.StepsLeft = b - 1
	RH = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if RH != 0 {
		nF = RH
		goto fi
	}
	goto a9
JU:
	if e0 == 0 {
		goto JW
	}
	m.StepsLeft = b - 1
	RG = Fn1064(m, nE, e0)
	a = m.M
	b = m.StepsLeft
	if RG == 0 {
		goto a9
	}
	nG = RG
	goto a8
JT:
	if e0 == 0 {
		goto JV
	}
	m.StepsLeft = b - 1
	RD = Fn1061(m, e0)
	a = m.M
	b = m.StepsLeft
	if RD == 0 {
		goto a9
	}
	nF = RD
	goto fi
JW:
	RE = 0
	m.StepsLeft = b - 1
	RF = Fn10868(m, 4, RE)
	a = m.M
	b = m.StepsLeft
	if RF == RE {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1062(m, nE)
	a = m.M
	b = m.StepsLeft
	nG = RF
	goto a8
JQ:
	base.MemoryCopy(m, RB, nE, RI)
	goto JR
JS:
	m.StepsLeft = b - 1
	Fn1062(m, nE)
	a = m.M
	b = m.StepsLeft
	goto cM
HC:
	cy = f + 112
	agy = m.G0
	iu = agy - 16
	m.G0 = iu
	agz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 7 < uint32(bp) {
		goto JX
	}
	nH = bp
JY:
	if nH == -1 {
		goto fj
	}
	if nH != 0 {
		goto JZ
	}
	iv = 0
J0:
	if iv == -1 {
		goto fj
	}
	nI = iv + 1
	RO = 8
	if uint32(RO) <= uint32(bp) {
		goto J1
	}
	RP = 0
J2:
	iw = *(*int32)(unsafe.Add(a, uint32(cy+RP)))
	if uint32(nI) < uint32(iw) {
		goto J3
	}
	RQ = f + 116
	nJ = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	RR = 7
	if uint32(bp) <= uint32(RR) {
		goto J4
	}
	uj = bp
J5:
	if 7 <= uint32(iv) {
		goto J6
	}
	if 8 <= uint32(bp) {
		goto J7
	}
cY:
	m.G0 = iu + 16
	agA = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agB = *(*int32)(unsafe.Add(a, uint32(f)+116))
	uk = l
	R0 = agA
	R1 = agB
	goto HD
ba:
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = nL
	*(*int32)(unsafe.Add(a, uint32(cy))) = nI
	goto cY
fk:
	RZ = iw << 2
	if RZ == 0 {
		nL = nK
		goto ba
	}
	base.MemoryCopy(m, nK, RQ, RZ)
	nL = nK
	goto ba
J7:
	RX = iw << 2
	if RX != 0 {
		goto J8
	}
J9:
	*(*int32)(unsafe.Add(a, uint32(cy))) = iw
	RY = uj << 2
	if base.B2i32(1073741823 < uint32(bp))|base.B2i32(2147483645 <= uint32(RY)) == 0 {
		goto Ka
	}
	*(*int32)(unsafe.Add(a, uint32(iu)+12)) = RY
	*(*int32)(unsafe.Add(a, uint32(iu)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iu+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J3:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JX:
	nH = agz
	goto JY
JZ:
	iv = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nH)) % 32))
	goto J0
J1:
	RP = RO
	goto J2
J4:
	uj = RR
	goto J5
J6:
	if bp == nI {
		goto cY
	}
	if 1073741822 < uint32(iv) {
		goto cZ
	}
	e1 = nI << 2
	if 2147483644 < uint32(e1) {
		goto cZ
	}
	if uint32(bp) < 8 {
		goto Kb
	}
	if 1073741823 < uint32(bp) {
		goto cZ
	}
	if uint32(uj<<2) < 2147483645 {
		goto Kc
	}
cZ:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn193(m, 4, e1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Kd:
	m.StepsLeft = b - 1
	RW = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if RW != 0 {
		nK = RW
		goto fk
	}
	goto bb
Kc:
	if e1 == 0 {
		goto Ke
	}
	m.StepsLeft = b - 1
	RV = Fn1064(m, nJ, e1)
	a = m.M
	b = m.StepsLeft
	if RV == 0 {
		goto bb
	}
	nL = RV
	goto ba
Kb:
	if e1 == 0 {
		goto Kd
	}
	m.StepsLeft = b - 1
	RS = Fn1061(m, e1)
	a = m.M
	b = m.StepsLeft
	if RS == 0 {
		goto bb
	}
	nK = RS
	goto fk
Ke:
	RT = 0
	m.StepsLeft = b - 1
	RU = Fn10868(m, 4, RT)
	a = m.M
	b = m.StepsLeft
	if RU == RT {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1062(m, nJ)
	a = m.M
	b = m.StepsLeft
	nL = RU
	goto ba
J8:
	base.MemoryCopy(m, RQ, nJ, RX)
	goto J9
Ka:
	m.StepsLeft = b - 1
	Fn1062(m, nJ)
	a = m.M
	b = m.StepsLeft
	goto cY
HE:
	R3 = 8
	goto HF
HG:
	R5 = e2
	goto HH
HI:
	agE = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(e2) {
		goto Kf
	}
	R6 = x
Kg:
	if 7 < uint32(e2) {
		goto Kh
	}
	R7 = R2
Ki:
	Sk = R4
	Sl = R6
	Sm = R7
	goto HU
Kf:
	R6 = agE
	goto Kg
Kh:
	R7 = l
	goto Ki
bc:
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = iz
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = nQ
	*(*int32)(unsafe.Add(a, uint32(cz))) = nN
	goto cL
fl:
	Sj = iz << 2
	if Sj == 0 {
		nQ = nP
		goto bc
	}
	base.MemoryCopy(m, nP, Sa, Sj)
	nQ = nP
	goto bc
HT:
	Sh = iz << 2
	if Sh != 0 {
		goto Kj
	}
Kk:
	*(*int32)(unsafe.Add(a, uint32(cz))) = iz
	Si = ul << 2
	if base.B2i32(1073741823 < uint32(bq))|base.B2i32(2147483645 <= uint32(Si)) == 0 {
		goto Kl
	}
	*(*int32)(unsafe.Add(a, uint32(ix)+12)) = Si
	*(*int32)(unsafe.Add(a, uint32(ix)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ix+8, 22688760, 25336000)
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
e6:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HJ:
	nM = agG
	goto HK
HL:
	iy = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nM)) % 32))
	goto HM
HN:
	R9 = R8
	goto HO
HQ:
	ul = Sb
	goto HR
HS:
	if bq == nN {
		goto cL
	}
	if 1073741822 < uint32(iy) {
		goto c0
	}
	e3 = nN << 2
	if 2147483644 < uint32(e3) {
		goto c0
	}
	if uint32(bq) < 8 {
		goto Km
	}
	if 1073741823 < uint32(bq) {
		goto c0
	}
	if uint32(ul<<2) < 2147483645 {
		goto Kn
	}
c0:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	Fn193(m, 4, e3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ko:
	m.StepsLeft = b - 1
	Sg = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Sg != 0 {
		nP = Sg
		goto fl
	}
	goto bd
Kn:
	if e3 == 0 {
		goto Kp
	}
	m.StepsLeft = b - 1
	Sf = Fn1064(m, nO, e3)
	a = m.M
	b = m.StepsLeft
	if Sf == 0 {
		goto bd
	}
	nQ = Sf
	goto bc
Km:
	if e3 == 0 {
		goto Ko
	}
	m.StepsLeft = b - 1
	Sc = Fn1061(m, e3)
	a = m.M
	b = m.StepsLeft
	if Sc == 0 {
		goto bd
	}
	nP = Sc
	goto fl
Kp:
	Sd = 0
	m.StepsLeft = b - 1
	Se = Fn10868(m, 4, Sd)
	a = m.M
	b = m.StepsLeft
	if Se == Sd {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1062(m, nO)
	a = m.M
	b = m.StepsLeft
	nQ = Se
	goto bc
Kj:
	base.MemoryCopy(m, Sa, nO, Sh)
	goto Kk
Kl:
	m.StepsLeft = b - 1
	Fn1062(m, nO)
	a = m.M
	b = m.StepsLeft
	goto cL
Hj:
	cA = f + 112
	agJ = m.G0
	iA = agJ - 16
	m.G0 = iA
	agK = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	br = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 7 < uint32(br) {
		goto Kq
	}
	nR = br
Kr:
	if nR == -1 {
		goto fm
	}
	if nR != 0 {
		goto Ks
	}
	iB = 0
Kt:
	if iB == -1 {
		goto fm
	}
	nS = iB + 1
	Sn = 8
	if uint32(Sn) <= uint32(br) {
		goto Ku
	}
	So = 0
Kv:
	iC = *(*int32)(unsafe.Add(a, uint32(cA+So)))
	if uint32(nS) < uint32(iC) {
		goto Kw
	}
	Sp = f + 116
	nT = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	Sq = 7
	if uint32(br) <= uint32(Sq) {
		goto Kx
	}
	um = br
Ky:
	if 7 <= uint32(iB) {
		goto Kz
	}
	if 8 <= uint32(br) {
		goto KA
	}
c1:
	m.G0 = iA + 16
	agL = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agM = *(*int32)(unsafe.Add(a, uint32(f)+116))
	un = l
	Sz = agL
	SA = agM
	goto Hk
be:
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = nV
	*(*int32)(unsafe.Add(a, uint32(cA))) = nS
	goto c1
fn:
	Sy = iC << 2
	if Sy == 0 {
		nV = nU
		goto be
	}
	base.MemoryCopy(m, nU, Sp, Sy)
	nV = nU
	goto be
KA:
	Sw = iC << 2
	if Sw != 0 {
		goto KB
	}
KC:
	*(*int32)(unsafe.Add(a, uint32(cA))) = iC
	Sx = um << 2
	if base.B2i32(1073741823 < uint32(br))|base.B2i32(2147483645 <= uint32(Sx)) == 0 {
		goto KD
	}
	*(*int32)(unsafe.Add(a, uint32(iA)+12)) = Sx
	*(*int32)(unsafe.Add(a, uint32(iA)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iA+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Kw:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Kq:
	nR = agK
	goto Kr
Ks:
	iB = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nR)) % 32))
	goto Kt
Ku:
	So = Sn
	goto Kv
Kx:
	um = Sq
	goto Ky
Kz:
	if br == nS {
		goto c1
	}
	if 1073741822 < uint32(iB) {
		goto c2
	}
	e4 = nS << 2
	if 2147483644 < uint32(e4) {
		goto c2
	}
	if uint32(br) < 8 {
		goto KE
	}
	if 1073741823 < uint32(br) {
		goto c2
	}
	if uint32(um<<2) < 2147483645 {
		goto KF
	}
c2:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn193(m, 4, e4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KG:
	m.StepsLeft = b - 1
	Sv = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if Sv != 0 {
		nU = Sv
		goto fn
	}
	goto bf
KF:
	if e4 == 0 {
		goto KH
	}
	m.StepsLeft = b - 1
	Su = Fn1064(m, nT, e4)
	a = m.M
	b = m.StepsLeft
	if Su == 0 {
		goto bf
	}
	nV = Su
	goto be
KE:
	if e4 == 0 {
		goto KG
	}
	m.StepsLeft = b - 1
	Sr = Fn1061(m, e4)
	a = m.M
	b = m.StepsLeft
	if Sr == 0 {
		goto bf
	}
	nU = Sr
	goto fn
KH:
	Ss = 0
	m.StepsLeft = b - 1
	St = Fn10868(m, 4, Ss)
	a = m.M
	b = m.StepsLeft
	if St == Ss {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn1062(m, nT)
	a = m.M
	b = m.StepsLeft
	nV = St
	goto be
KB:
	base.MemoryCopy(m, Sp, nT, Sw)
	goto KC
KD:
	m.StepsLeft = b - 1
	Fn1062(m, nT)
	a = m.M
	b = m.StepsLeft
	goto c1
Hl:
	SC = 8
	goto Hm
Hn:
	SE = e5
	goto Ho
Hp:
	agP = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(e5) {
		goto KI
	}
	SF = x
KJ:
	if 7 < uint32(e5) {
		goto KK
	}
	SG = SB
KL:
	ST = SD
	SU = SF
	SV = SG
	goto HB
KI:
	SF = agP
	goto KJ
KK:
	SG = l
	goto KL
bg:
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = n0
	*(*int32)(unsafe.Add(a, uint32(cB))) = nX
	goto cK
fo:
	SS = iF << 2
	if SS == 0 {
		n0 = nZ
		goto bg
	}
	base.MemoryCopy(m, nZ, SJ, SS)
	n0 = nZ
	goto bg
HA:
	SQ = iF << 2
	if SQ != 0 {
		goto KM
	}
KN:
	*(*int32)(unsafe.Add(a, uint32(cB))) = iF
	SR = uo << 2
	if base.B2i32(1073741823 < uint32(bs))|base.B2i32(2147483645 <= uint32(SR)) == 0 {
		goto KO
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+12)) = SR
	*(*int32)(unsafe.Add(a, uint32(iD)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iD+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hw:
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
Hq:
	nW = agR
	goto Hr
Hs:
	iE = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(nW)) % 32))
	goto Ht
Hu:
	SI = SH
	goto Hv
Hx:
	uo = SK
	goto Hy
Hz:
	if bs == nX {
		goto cK
	}
	if 1073741822 < uint32(iE) {
		goto c3
	}
	e6 = nX << 2
	if 2147483644 < uint32(e6) {
		goto c3
	}
	if uint32(bs) < 8 {
		goto KP
	}
	if 1073741823 < uint32(bs) {
		goto c3
	}
	if uint32(uo<<2) < 2147483645 {
		goto KQ
	}
c3:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn193(m, 4, e6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KR:
	m.StepsLeft = b - 1
	SP = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if SP != 0 {
		nZ = SP
		goto fo
	}
	goto bh
KQ:
	if e6 == 0 {
		goto KS
	}
	m.StepsLeft = b - 1
	SO = Fn1064(m, nY, e6)
	a = m.M
	b = m.StepsLeft
	if SO == 0 {
		goto bh
	}
	n0 = SO
	goto bg
KP:
	if e6 == 0 {
		goto KR
	}
	m.StepsLeft = b - 1
	SL = Fn1061(m, e6)
	a = m.M
	b = m.StepsLeft
	if SL == 0 {
		goto bh
	}
	nZ = SL
	goto fo
KS:
	SM = 0
	m.StepsLeft = b - 1
	SN = Fn10868(m, 4, SM)
	a = m.M
	b = m.StepsLeft
	if SN == SM {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1062(m, nY)
	a = m.M
	b = m.StepsLeft
	n0 = SN
	goto bg
KM:
	base.MemoryCopy(m, SJ, nY, SQ)
	goto KN
KO:
	m.StepsLeft = b - 1
	Fn1062(m, nY)
	a = m.M
	b = m.StepsLeft
	goto cK
G0:
	cC = f + 112
	agU = m.G0
	iG = agU - 16
	m.G0 = iG
	agV = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 7 < uint32(bt) {
		goto KT
	}
	n1 = bt
KU:
	if n1 == -1 {
		goto fp
	}
	if n1 != 0 {
		goto KV
	}
	iH = 0
KW:
	if iH == -1 {
		goto fp
	}
	n2 = iH + 1
	SW = 8
	if uint32(SW) <= uint32(bt) {
		goto KX
	}
	SX = 0
KY:
	iI = *(*int32)(unsafe.Add(a, uint32(cC+SX)))
	if uint32(n2) < uint32(iI) {
		goto KZ
	}
	SY = f + 116
	n3 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	SZ = 7
	if uint32(bt) <= uint32(SZ) {
		goto K0
	}
	up = bt
K1:
	if 7 <= uint32(iH) {
		goto K2
	}
	if 8 <= uint32(bt) {
		goto K3
	}
c4:
	m.G0 = iG + 16
	agW = *(*int32)(unsafe.Add(a, uint32(f)+120))
	agX = *(*int32)(unsafe.Add(a, uint32(f)+116))
	uq = l
	S8 = agW
	S9 = agX
	goto G1
bi:
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = n5
	*(*int32)(unsafe.Add(a, uint32(cC))) = n2
	goto c4
fq:
	S7 = iI << 2
	if S7 == 0 {
		n5 = n4
		goto bi
	}
	base.MemoryCopy(m, n4, SY, S7)
	n5 = n4
	goto bi
K3:
	S5 = iI << 2
	if S5 != 0 {
		goto K4
	}
K5:
	*(*int32)(unsafe.Add(a, uint32(cC))) = iI
	S6 = up << 2
	if base.B2i32(1073741823 < uint32(bt))|base.B2i32(2147483645 <= uint32(S6)) == 0 {
		goto K6
	}
	*(*int32)(unsafe.Add(a, uint32(iG)+12)) = S6
	*(*int32)(unsafe.Add(a, uint32(iG)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iG+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KZ:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KT:
	n1 = agV
	goto KU
KV:
	iH = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(n1)) % 32))
	goto KW
KX:
	SX = SW
	goto KY
K0:
	up = SZ
	goto K1
K2:
	if bt == n2 {
		goto c4
	}
	if 1073741822 < uint32(iH) {
		goto c5
	}
	e7 = n2 << 2
	if 2147483644 < uint32(e7) {
		goto c5
	}
	if uint32(bt) < 8 {
		goto K7
	}
	if 1073741823 < uint32(bt) {
		goto c5
	}
	if uint32(up<<2) < 2147483645 {
		goto K8
	}
c5:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn193(m, 4, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K9:
	m.StepsLeft = b - 1
	S4 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if S4 != 0 {
		n4 = S4
		goto fq
	}
	goto bj
K8:
	if e7 == 0 {
		goto La
	}
	m.StepsLeft = b - 1
	S3 = Fn1064(m, n3, e7)
	a = m.M
	b = m.StepsLeft
	if S3 == 0 {
		goto bj
	}
	n5 = S3
	goto bi
K7:
	if e7 == 0 {
		goto K9
	}
	m.StepsLeft = b - 1
	S0 = Fn1061(m, e7)
	a = m.M
	b = m.StepsLeft
	if S0 == 0 {
		goto bj
	}
	n4 = S0
	goto fq
La:
	S1 = 0
	m.StepsLeft = b - 1
	S2 = Fn10868(m, 4, S1)
	a = m.M
	b = m.StepsLeft
	if S2 == S1 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn1062(m, n3)
	a = m.M
	b = m.StepsLeft
	n5 = S2
	goto bi
K4:
	base.MemoryCopy(m, SY, n3, S5)
	goto K5
K6:
	m.StepsLeft = b - 1
	Fn1062(m, n3)
	a = m.M
	b = m.StepsLeft
	goto c4
G2:
	Tb = 8
	goto G3
G4:
	Td = e8
	goto G5
G6:
	ag0 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if 7 < uint32(e8) {
		goto Lb
	}
	Te = x
Lc:
	if 7 < uint32(e8) {
		goto Ld
	}
	Tf = Ta
Le:
	Ts = Tc
	Tt = Te
	Tu = Tf
	goto Hi
Lb:
	Te = ag0
	goto Lc
Ld:
	Tf = l
	goto Le
bk:
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = iL
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = oa
	*(*int32)(unsafe.Add(a, uint32(cD))) = n7
	goto cJ
fr:
	Tr = iL << 2
	if Tr == 0 {
		oa = n9
		goto bk
	}
	base.MemoryCopy(m, n9, Ti, Tr)
	oa = n9
	goto bk
Hh:
	Tp = iL << 2
	if Tp != 0 {
		goto Lf
	}
Lg:
	*(*int32)(unsafe.Add(a, uint32(cD))) = iL
	Tq = ur << 2
	if base.B2i32(1073741823 < uint32(bu))|base.B2i32(2147483645 <= uint32(Tq)) == 0 {
		goto Lh
	}
	*(*int32)(unsafe.Add(a, uint32(iJ)+12)) = Tq
	*(*int32)(unsafe.Add(a, uint32(iJ)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, iJ+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hd:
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
G7:
	n6 = ag2
	goto G8
G9:
	iK = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(n6)) % 32))
	goto Ha
Hb:
	Th = Tg
	goto Hc
He:
	ur = Tj
	goto Hf
Hg:
	if bu == n7 {
		goto cJ
	}
	if 1073741822 < uint32(iK) {
		goto c6
	}
	e9 = n7 << 2
	if 2147483644 < uint32(e9) {
		goto c6
	}
	if uint32(bu) < 8 {
		goto Li
	}
	if 1073741823 < uint32(bu) {
		goto c6
	}
	if uint32(ur<<2) < 2147483645 {
		goto Lj
	}
c6:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn193(m, 4, e9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Lk:
	m.StepsLeft = b - 1
	To = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if To != 0 {
		n9 = To
		goto fr
	}
	goto bl
Lj:
	if e9 == 0 {
		goto Ll
	}
	m.StepsLeft = b - 1
	Tn = Fn1064(m, n8, e9)
	a = m.M
	b = m.StepsLeft
	if Tn == 0 {
		goto bl
	}
	oa = Tn
	goto bk
Li:
	if e9 == 0 {
		goto Lk
	}
	m.StepsLeft = b - 1
	Tk = Fn1061(m, e9)
	a = m.M
	b = m.StepsLeft
	if Tk == 0 {
		goto bl
	}
	n9 = Tk
	goto fr
Ll:
	Tl = 0
	m.StepsLeft = b - 1
	Tm = Fn10868(m, 4, Tl)
	a = m.M
	b = m.StepsLeft
	if Tm == Tl {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn1062(m, n8)
	a = m.M
	b = m.StepsLeft
	oa = Tm
	goto bk
Lf:
	base.MemoryCopy(m, Ti, n8, Tp)
	goto Lg
Lh:
	m.StepsLeft = b - 1
	Fn1062(m, n8)
	a = m.M
	b = m.StepsLeft
	goto cJ
Gl:
	Tv = ag6
	goto Gm
Fg:
	ut = ag8
	goto Fh
Fi:
	Tw = aha
	goto Fj
Fl:
	cE = uu & 16777215
	if uint32(cE) <= 65535 {
		goto Lm
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	ahf = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	Ty = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	if uint32(cE) < uint32(Ty) {
		goto Ln
	}
	cF = iM - 2
x:
	if uint32(cF) < uint32(iM) {
		goto Lo
	}
	TM = bE
Lp:
	ahl = *(*int32)(unsafe.Add(a, uint32(TM)))
	uy = ahl
Lq:
	if uy&1073741312 == 55296 {
		goto Lr
	}
	TN = 0
Ls:
	*(*int32)(unsafe.Add(a, uint32(oc))) = TN | cE
	goto Fm
Lm:
	ahb = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	ahc = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ahd = int32(*(*uint16)(unsafe.Add(a, uint32(ahc+int32(uint32(cE)>>5)&524286))))
	ahe = *(*int32)(unsafe.Add(a, uint32(ahb+(ahd+uu&63)<<2)))
	uy = ahe
	goto Lq
fs:
	cF = TL + cE&15
	goto x
Lt:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ln:
	ahg = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+44)))
	if ahg != 0 {
		goto Lu
	}
	Tz = 1020
Lv:
	TA = Tz + int32(uint32(cE)>>14)
	iN = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if uint32(iN) <= uint32(TA) {
		cF = iM - 1
		goto x
	}
	TB = 1
	TC = iM - TB
	iO = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ahh = int32(*(*uint16)(unsafe.Add(a, uint32(iO+TA<<(uint(TB)%32)))))
	TD = ahh + int32(uint32(cE)>>9)&31
	if uint32(iN) <= uint32(TD) {
		cF = TC
		goto x
	}
	uv = int32(uint32(cE) >> 4)
	TE = uv & 31
	TF = int32(*(*int16)(unsafe.Add(a, uint32(iO+TD<<1))))
	TG = TF & 65535
	if 0 <= TF {
		goto Lw
	}
	TI = iM - 1
	uw = TG&32767 + (uv&24 | int32(uint32(TE)>>3))
	if uint32(iN) <= uint32(uw) {
		cF = TI
		goto x
	}
	TJ = uv & 7
	TK = TJ + uw + 1
	if uint32(iN) <= uint32(TK) {
		cF = TI
		goto x
	}
	ux = 1
	ahj = int32(*(*uint16)(unsafe.Add(a, uint32(iO+TK<<(uint(ux)%32)))))
	ahk = int32(*(*uint16)(unsafe.Add(a, uint32(iO+uw<<(uint(ux)%32)))))
	TL = ahj | ahk<<(uint(TJ<<(uint(ux)%32)+2)%32)&196608
	goto fs
Lu:
	if uint32(Ty) < 4097 {
		goto Lt
	}
	Tz = 64
	goto Lv
Lw:
	TH = TG + TE
	if uint32(iN) <= uint32(TH) {
		cF = TC
		goto x
	}
	ahi = int32(*(*uint16)(unsafe.Add(a, uint32(iO+TH<<1))))
	TL = ahi
	goto fs
Lo:
	TM = ahf + cF<<2
	goto Lp
Lr:
	TN = uy << 24
	goto Ls
Fn:
	ai = ahm
	goto Fo
Fp:
	dg = TQ
	goto Fq
Fr:
	aho = m.G0
	uz = aho - 4096
	m.G0 = uz
	TR = 2000000
	if uint32(TR) <= uint32(ai) {
		goto Lx
	}
	uA = ai
Ly:
	uB = ai - int32(uint32(ai)>>1)
	if uint32(uB) < uint32(uA) {
		goto Lz
	}
	od = uB
LA:
	if 1025 <= uint32(od) {
		goto LB
	}
	m.StepsLeft = b - 1
	Fn448(m, dg, ai, uz, 1024, base.B2i32(uint32(ai) < 65))
	a = m.M
	b = m.StepsLeft
LC:
	m.G0 = uz + 4096
	Y = ah
	cm = ah
	bD = ah
	goto Q
LD:
	m.StepsLeft = b - 1
	Fn191(m, 4, uC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Lx:
	uA = TR
	goto Ly
Lz:
	od = uA
	goto LA
LB:
	if 1073741823 < uint32(uB) {
		goto ft
	}
	uC = od << 2
	if 2147483645 <= uint32(uC) {
		goto ft
	}
	m.StepsLeft = b - 1
	uD = Fn1061(m, uC)
	a = m.M
	b = m.StepsLeft
	if uD == 0 {
		goto LD
	}
	m.StepsLeft = b - 1
	Fn448(m, dg, ai, uD, od, base.B2i32(uint32(ai) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, uD)
	a = m.M
	b = m.StepsLeft
	goto LC
Fs:
	TS = TQ + 4
	goto Ft
Fv:
	uH = TW
	uI = uF
	uJ = iQ
	TX = uH
	oe = uI
	TY = uJ
LE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(TY))) = TX
	if oe == dg {
		T0 = dg
		goto LF
	}
	uK = oe - 4
	TZ = *(*int32)(unsafe.Add(a, uint32(uK)))
	if uint32(TV) < uint32(int32(uint32(TZ)>>24)) {
		uH = TZ
		uI = uK
		uJ = oe
		TX = uH
		oe = uI
		TY = uJ
		goto LE
	}
	T0 = uK + 4
LF:
	*(*int32)(unsafe.Add(a, uint32(T0))) = TT
	goto Fw
tc:
	uL = ahp
	goto td
te:
	ahr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 6 < uint32(iR) {
		goto LG
	}
	T2 = r
LH:
	Uu = *(*int64)(unsafe.Add(a, uint32(T2)))
	if uL == 1 {
		goto LI
	}
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = 1
	N = f
	V = Uu
	goto a
LG:
	T2 = ahr
	goto LH
LI:
	if 6 < uint32(iR) {
		goto LJ
	}
	T3 = X
LK:
	*(*int32)(unsafe.Add(a, uint32(T3))) = 0
	N = f
	V = Uu
	goto a
LJ:
	T3 = U
	goto LK
}
func Fn628(m *base.Module, l0 int32) {
	var u uint32
	b := m.StepsLeft
	a := m.M
	var e, c, l, v, n, o, d, w, p, q, r, s, f, g, h, i int32
	var j, x, k, t, y int32
	_ = y
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = c & 128
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = c & 15
	if n == e {
		g = e
		h = e
		goto a
	}
	o = m.G1
	d = o + 52
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != p&1073741823 {
		goto b
	}
	if c&3 != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q - 1
d:
	m.StepsLeft = b
	return
b:
	goto d
a:
	i = l0 + 4
e:
	u++
	if u&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	x = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(j), base.Ui32(g)))
	if j != x {
		goto e
	}
	k = 0
	if base.B2i32(n == k)|base.B2i32(l == k) == k {
		goto f
	}
g:
	t = 0
	if base.B2i32(v == t)&base.B2i32(t <= j) != 0 {
		goto b
	}
	y = base.AtomicNotify(m, i, int32(0), int32(1))
	goto b
c:
	if l != 0 {
		goto h
	}
i:
	r = p << 1 & (c << 29) >> 31 & 2147483647
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	if f == o+124 {
		g = r
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-4))) = s
	g = r
	h = d
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0 + 16
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 0
	goto g
}
func Fn2754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e7, sC, c, bx, e8, sD, sE, b9, j8, e9, sF, sG, ca, a4, j9 int32
	var sH, cb, sI, a5, cc, sJ, sK, cd, fa, fb, fc, sL, sM, fd, sN, sO int32
	var aP, sP, sQ, sR, by, sS, sT, ka, kb, sU, kc, kd, sV, sW, ke, sX int32
	var kf, a6, kg, kh, ki, kj, sY, kk, kl, km, sZ, kn, ko, kp, s0, s1 int32
	var kq, fe, s2, kr, s3, s4, s5, ks, s6, ce, s7, s8, cf, ff, fg, fh int32
	var s9, ta, fi, tb, tc, a7, td, te, tf, kt, tg, ah, th, cg, ti, tj int32
	var ch, fj, fk, fl, tk, tl, fm, tm, tn, ai, to, fn, tp, tq, tr, ci int32
	var ku, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, fo, tD, bz, cj int32
	var tE, tF, ck, fp, fq, fr, tG, tH, fs, tI, tJ, kv, kw, tK, kx, ky int32
	var tL, tM, kz, tN, tO, ft, aj, kA, kB, tP, kC, kD, kE, tQ, kF, tR int32
	var tS, kG, tT, kH, kI, kJ, tU, kK, kL, tV, tW, cl, tX, tY, cm, fu int32
	var fv, fw, tZ, t0, fx, t1, t2, T, t3, t4, t5, fy, kM, fz, cn, t6 int32
	var t7, co, fA, fB, fC, t8, t9, fD, ua, ub, U, uc, kN, ud, ue, fE int32
	var kO, kP, uf, ak, ug, cp, uh, ui, cq, fF, fG, fH, uj, uk, fI, ul int32
	var um, al, un, fJ, uo, up, uq, cr, kQ, ur, us, ut, uu, uv, uw, ux int32
	var uy, uz, uA, uB, fK, uC, cs, uD, ct, uE, uF, cu, fL, fM, fN, uG int32
	var uH, fO, uI, uJ, aQ, uK, uL, uM, cv, uN, t, cw, uO, uP, cx, fP int32
	var fQ, fR, uQ, uR, fS, uS, uT, V, uU, uV, uW, F, kR, kS, uX, kT int32
	var kU, kV, uY, uZ, fT, kW, kX, u0, kY, kZ, k0, u1, u2, k1, u3, u4 int32
	var u5, u6, k2, cy, cz, u7, u8, cA, fU, fV, fW, u9, va, fX, vb, vc int32
	var W, vd, ve, vf, cB, cC, vg, vh, cD, fY, fZ, f0, vi, vj, f1, vk int32
	var vl, G, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, f2, vx, vy int32
	var k3, f3, k4, k5, vz, k6, k7, k8, vA, vB, cE, cF, k9, cG, f4, la int32
	var lb, lc, vC, vD, ld, le, vE, lf, vF, f5, lg, lh, li, lj, lk, ll int32
	var lm, vG, ln, f6, lo, vH, lp, lq, vI, f7, vJ, lr, vK, vL, ls, vM int32
	var vN, lt, cH, f8, lu, a8, vO, vP, lv, vQ, vR, vS, f9, vT, lw, lx int32
	var vU, vV, ga, am, ly, lz, vW, lA, lB, vX, lC, vY, vZ, lD, v0, v1 int32
	var cI, cJ, v2, v3, cK, gb, gc, gd, v4, v5, ge, v6, v7, an, v8, v9 int32
	var wa, wb, cL, cM, wc, wd, cN, gf, gg, gh, we, wf, gi, wg, wh, ao int32
	var wi, wj, wk, bA, lE, lF, wl, lG, lH, wm, wn, lI, cO, cP, wo, wp int32
	var cQ, gj, gk, gl, wq, wr, gm, ws, wt, A, wu, wv, ww, cR, cS, wx int32
	var wy, cT, gn, gp, gq, wz, wA, gr, wB, wC, B, wD, wE, wF, lJ, wG int32
	var lK, gs, wH, cU, lL, gt, wI, wJ, gu, gv, lM, wK, wL, wM, wN, wO int32
	var u, i, bB, wP, cV, wQ, wR, cW, gw, gx, gy, wS, wT, gz, wU, wV int32
	var g, wW, wX, wY, aR, lN, lO, wZ, lP, lQ, lR, w0, w1, lS, w2, w3 int32
	var lT, w4, lU, bC, lV, lW, lX, lY, w5, w6, lZ, l7, w7, l8, w8, a9 int32
	var bD, l9, ma, mb, mc, w9, md, xa, xb, me, xc, xd, cX, xe, xf, cY int32
	var gA, gB, gC, xg, xh, gD, xi, xj, aS, xk, xl, xm, xn, xo, xp, mf int32
	var mg, mh, mi, xq, mj, gE, mk, xr, ml, mm, xs, gF, xt, xu, xv, xw int32
	var mn, xx, mo, mp, bE, p, aT, gG, xy, xz, mq, xA, xB, xC, xD, xE int32
	var xF, xG, mr, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, cZ, xS int32
	var xT, ms, xU, xV, mt, mu, mv, xW, xX, mw, xY, bF, mx, c0, xZ, x0 int32
	var c1, gH, gI, gJ, x1, x2, gK, x3, x4, ap, x5, x6, x7, x8, x9, ya int32
	var yb, yc, my, yd, mz, mA, bG, v, ye, yf, yg, yh, yi, yj, yk, yl int32
	var ym, yn, w, yo, yp, mB, yq, yr, ys, yt, yu, yv, yw, mC, yx, yy int32
	var yz, yA, yB, yC, yD, yE, yF, yG, yH, c2, yI, yJ, mD, yK, yL, mE int32
	var mF, mG, yM, yN, mH, yO, bH, yP, mI, mJ, yQ, yR, yS, yT, yU, mK int32
	var mL, yV, mM, mN, yW, mO, yX, yY, mP, mQ, yZ, mR, gL, mS, mT, mU int32
	var mV, y0, y1, y2, mW, mX, y3, y4, mY, y5, c3, y6, f, aU, y7, c4 int32
	var y8, y9, c5, gM, gN, gO, za, zb, gP, zc, zd, d, ze, zf, zg, mZ int32
	var m0, aV, m1, ba, q, H, m2, m3, m4, m5, zh, zi, m6, m7, zj, m8 int32
	var zk, m9, c6, gQ, na, nb, nc, nd, ne, zl, nf, ng, gR, zm, nh, ni int32
	var zn, gS, zo, zp, zq, zr, nj, zs, nk, nl, bI, r, aW, gT, zt, zu int32
	var nm, zv, zw, zx, zy, zz, zA, zB, nn, zC, zD, zE, zF, zG, zH, zI int32
	var zJ, zK, zL, zM, c7, zN, zO, no, zP, zQ, np, nq, nr, zR, zS, ns int32
	var zT, c8, zU, nt, c9, zV, zW, da, gU, gV, gW, zX, zY, gX, zZ, z0 int32
	var aq, z1, z2, z3, z4, z5, z6, nu, ar, bn, aX, z7, z8, z9, Aa, nv int32
	var Ab, nw, nx, bJ, n, Ac, Ad, Ae, Af, Ag, Ah, ny, Ai, Aj, Ak, Al int32
	var gY, x, Am, An, nz, Ao, Ap, Aq, Ar, As, At, Au, nA, Av, Aw, Ax int32
	var Ay, Az, AA, AB, AC, AD, AE, AF, db, AG, AH, nB, AI, AJ, nC, nD int32
	var nE, AK, AL, nF, AM, bK, AN, nG, AO, AP, nH, dc, AQ, AR, dd, gZ int32
	var g0, g1, AS, AT, g2, AU, AV, nI, nJ, AW, AX, AY, AZ, A0, de, A1 int32
	var A2, df, g3, g4, g5, A3, A4, g6, A5, A6, s, g7, A7, nK, A8, A9 int32
	var g8, Ba, nL, nM, Bb, Bc, Bd, as, Be, Bf, Bg, dg, dh, di, dj, Bh int32
	var Bi, nN, nO, dk, dl, Bj, Bk, dm, g9, nP, nQ, Bl, Bm, Bn, ha, Bo int32
	var bL, nR, nS, Bp, nT, nU, Bq, nV, nW, nX, bo, Br, Bs, nY, Bt, at int32
	var Bu, nZ, Bv, dn, Bw, Bx, do, hb, hc, hd, By, Bz, he, BA, BB, au int32
	var BC, hf, BD, BE, BF, dp, n0, BG, BH, BI, BJ, BK, BL, BM, BN, BO int32
	var BP, BQ, hg, BR, aY, BS, BT, BU, n1, BV, BW, BX, n2, BY, BZ, B0 int32
	var n3, B1, B2, n4, B3, n5, dq, B4, B5, dr, hh, hi, hj, B6, B7, hk int32
	var B8, B9, n6, n7, ds, dt, Ca, Cb, du, hl, n8, n9, Cc, Cd, Ce, hm int32
	var Cf, bM, oa, ob, Cg, oc, od, Ch, oe, of, og, bp, Ci, Cj, oh, Ck int32
	var av, Cl, oi, Cm, dv, Cn, Co, dw, hn, ho, hp, Cp, Cq, hq, Cr, Cs int32
	var aw, Ct, hr, Cu, Cv, Cw, dx, oj, Cx, Cy, Cz, CA, CB, CC, CD, CE int32
	var CF, CG, CH, hs, CI, X, ok, ol, CJ, om, on, oo, CK, op, CL, CM int32
	var oq, CN, CO, CP, or, os, ot, ou, CQ, CR, aZ, CS, CT, CU, ov, CV int32
	var ow, CW, CX, dy, a0, CY, CZ, ox, oy, C0, C1, C2, C3, C4, dz, C5 int32
	var C6, dA, ht, hu, hv, C7, C8, hw, C9, Da, C, Db, Dc, Dd, dB, De int32
	var Df, dC, hx, hy, hz, Dg, Dh, hA, Di, Dj, D, hB, Dk, oz, Dl, Dm int32
	var Dn, oA, oB, Do, Dp, Dq, hC, Dr, oC, Ds, oD, Dt, Du, hD, bN, Dv int32
	var j, Dw, hE, Dx, Dy, Dz, DA, oE, dD, oF, DB, oG, oH, oI, DC, DD int32
	var DE, oJ, DF, bq, DG, oK, oL, oM, dE, oN, DH, dF, DI, DJ, dG, hF int32
	var hG, hH, DK, DL, hI, DM, DN, ax, DO, oO, hJ, DP, DQ, oP, DR, ay int32
	var oQ, DS, oR, DT, oS, oT, DU, DV, DW, DX, DY, dH, DZ, D0, dI, hK int32
	var hL, hM, D1, D2, hN, D3, D4, I, oU, D5, oV, D6, D7, D8, D9, Ea int32
	var Y, Eb, Ec, Ed, Ee, Ef, Z, aa, oW, oX, Eg, oY, oZ, Eh, o0, Ei int32
	var Ej, o1, o2, Ek, o3, hO, o4, o5, o6, o7, El, Em, En, Eo, Ep, o8 int32
	var Eq, Er, dJ, Es, Et, dK, Eu, y, bO, Ev, Ew, o9, pa, Ex, Ey, pb int32
	var Ez, EA, pc, pd, EB, hP, az, pe, pf, EC, pg, ph, ED, pi, EE, EF int32
	var pj, EG, dL, pk, bb, EH, EI, pl, EJ, EK, EL, hQ, EM, pm, pn, EN int32
	var EO, EP, po, dM, dN, EQ, ER, dO, hR, hS, hT, ES, ET, hU, EU, EV int32
	var aA, EW, EX, EY, bP, dP, pp, EZ, bQ, pq, pr, E0, ps, pt, E1, E2 int32
	var pu, pv, hV, E3, E4, pw, E5, dQ, px, py, E6, pz, E7, pA, pB, E8 int32
	var dR, E9, Fa, dS, hW, hX, hY, Fb, Fc, hZ, Fd, Fe, z, Ff, pC, Fg int32
	var Fh, dT, Fi, Fj, dU, h0, h1, h2, Fk, Fl, h3, Fm, Fn, k, Fo, Fp int32
	var Fq, pD, Fr, ab, Fs, bR, dV, Ft, Fu, Fv, pE, pF, pG, Fw, pH, pI int32
	var Fx, Fy, pJ, Fz, dW, FA, FB, pK, FC, dX, FD, FE, dY, h4, h5, h6 int32
	var FF, FG, h7, FH, FI, ac, FJ, pL, FK, FL, FM, FN, FO, bc, pM, pN int32
	var FP, FQ, pO, FR, pP, dZ, d0, FS, FT, d1, h8, h9, ia, FU, FV, ib int32
	var FW, FX, J, FY, pQ, FZ, F0, F1, pR, F2, pS, d2, d3, F3, F4, d4 int32
	var ic, id, ie, F5, F6, ig, F7, F8, K, F9, pT, Ga, Gb, Gc, pU, ih int32
	var Gd, pV, bS, Ge, pW, ii, pX, Gf, pY, Gg, d5, pZ, ij, p0, Gh, Gi int32
	var p1, p2, p3, Gj, p4, Gk, Gl, Gm, p5, p6, bT, p7, ik, Gn, p8, Go int32
	var Gp, p9, Gq, qa, qb, E, bd, be, L, bU, Gr, bV, Gs, bW, Gt, d6 int32
	var Gu, d7, qc, d8, il, qd, qe, d9, im, Gv, in, ea, io, ip, qf, qg int32
	var bf, bg, N, bX, Gw, bY, Gx, bZ, Gy, eb, Gz, ec, qh, ed, iq, qi int32
	var qj, ee, ir, GA, is, ef, it, iu, qk, GB, ql, GC, GD, GE, iv, aB int32
	var qm, qn, GF, qo, qp, GG, qq, GH, GI, qr, GJ, GK, qs, qt, qu, eg int32
	var eh, GL, GM, ei, iw, qv, qw, GN, GO, GP, ix, GQ, b0, qx, qy, GR int32
	var GS, qz, qA, iy, GT, GU, b1, GV, aC, GW, qB, GX, ej, GY, GZ, ek int32
	var iz, iA, iB, G1, G2, iC, G3, G4, aD, G5, iD, G6, G7, G8, el, qC int32
	var G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, iE, Hk, iF, Hl, o int32
	var Hm, qD, qE, Hn, qF, br, aE, bh, O, b2, Ho, b3, Hp, b4, Hq, em int32
	var Hr, en, qG, eo, iG, qH, qI, ep, iH, Hs, iI, eq, iJ, iK, bi, qJ int32
	var Ht, Hu, qK, iL, qL, qM, qN, qO, qP, Hv, Hw, qQ, qR, iM, Hx, bs int32
	var iN, Hy, Hz, HA, HB, qS, HC, HD, HE, HF, er, iO, iP, qT, HG, qU int32
	var HH, HI, bt, es, HJ, HK, a1, HL, qV, et, b5, iQ, qW, iR, iS, iT int32
	var iU, iV, qX, qY, iW, qZ, q0, iX, iY, q1, q2, eu, HM, q3, iZ, q4 int32
	var HN, ev, HO, HP, HQ, HR, q5, HS, ew, HT, HU, ex, i0, i1, i2, HV int32
	var HW, i3, HX, HY, a2, HZ, H0, H1, bu, H2, ey, H3, H4, ez, H5, H6 int32
	var i4, H7, q6, eA, eB, H8, H9, eC, i5, i6, i7, Ia, Ib, i8, Ic, Id int32
	var P, Ie, If, Ig, Ih, Ii, q7, eD, eE, Ij, Ik, eF, i9, ja, jb, Il int32
	var Im, jc, In, Io, aF, Ip, Iq, Ir, Is, q8, eG, eH, It, Iu, eI, jd int32
	var je, jf, Iv, Iw, jg, Ix, Iy, aG, Iz, IA, IB, jh, IC, ID, IE, q9 int32
	var IF, aH, IG, eJ, IH, II, eK, ji, jj, jk, IJ, IK, jl, IL, IM, aI int32
	var IN, jm, IO, IP, IQ, eL, ra, IR, IS, IT, IU, IV, IW, IX, IY, IZ int32
	var I0, I1, jn, I2, eM, rb, I3, rc, eN, eO, I4, I5, eP, jo, jp, jq int32
	var I6, I7, jr, I8, I9, ad, Ja, Jb, Jc, Jd, rd, eQ, eR, Je, Jf, eS int32
	var js, jt, ju, Jg, Jh, jv, Ji, Jj, aJ, Jk, Jl, Jm, Jn, aK, re, a3 int32
	var rf, b6, rg, jw, Jo, rh, Jp, Jq, ri, bj, Jr, rj, rk, Js, Jt, rl int32
	var rm, b7, rn, jx, Ju, ro, Jv, Jw, rp, jy, Jx, rq, rr, bk, Jy, Jz int32
	var rs, JA, JB, JC, jz, JD, rt, ru, rv, JE, jA, aL, rw, rx, JF, ry int32
	var rz, JG, rA, JH, JI, rB, JJ, rC, JK, rD, JL, rE, JM, rF, rG, eT int32
	var eU, JN, JO, eV, jB, jC, jD, JP, JQ, jE, JR, JS, aM, JT, JU, JV int32
	var e, jF, JW, ae, JX, JY, JZ, bv, rH, rI, l, rJ, rK, J0, rL, rM int32
	var jG, J1, J2, jH, jI, rN, rO, J3, rP, rQ, jJ, J4, J5, bw, rR, rS int32
	var rT, jK, rU, rV, rW, rX, rY, af, J6, bl, rZ, r0, r1, J7, r2, r3 int32
	var J8, J9, r4, Ka, r5, Kb, Kc, Kd, Ke, eW, Kf, Kg, eX, jL, jM, jN int32
	var Kh, Ki, jO, Kj, Kk, Q, Kl, Km, Kn, bm, r6, r7, Ko, Kp, Kq, Kr int32
	var r8, r9, jP, jQ, Ks, eY, Kt, Ku, eZ, jR, jS, jT, Kv, Kw, jU, R int32
	var Kx, Ky, Kz, sa, KA, e0, sb, KB, KC, KD, KE, KF, KG, KH, KI, KJ int32
	var KK, KL, sc, KM, sd, KN, aN, KO, e1, KP, KQ, e2, jV, jW, jX, KR int32
	var KS, jY, KT, KU, aO, KV, jZ, KW, KX, KY, e3, se, KZ, K0, K1, K2 int32
	var K3, K4, K5, K6, K7, K8, K9, j0, La, b8, e4, Lb, Lc, e5, j1, j2 int32
	var j3, Ld, Le, j4, Lf, Lg, S, Lh, sf, Li, Lj, Lk, e6, sg, Ll, Lm int32
	var Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, sh, Lw, si, sj, Lx, sk, Ly int32
	var Lz, LA, sl, LB, LC, sm, h, j5, LD int32
	var sn, LE, LF, LG, LH, LI, so, LJ, LK, LL, LM, LN, sp, LO, LP, sq int64
	var sr, LQ, LR, LS, LT, j6, ss, st, LU, LV, su, sv, LW, LX, LY, LZ int64
	var j7, sw, L0, sx, sy, sz, L6, L7, L8, L9, Ma, Mb, Mc, Md, Me, Mf int64
	var Mg, Mh, Mi, Mj, Mk, Ml, Mm, Mn, sA, sB, Mo, Mp, Mq, Mr, Ms, Mt int64
	var Mu, Mv, Mw, Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG, MH, MI, MJ int64
	var MK, ML, MM, MN, MO, MP, MQ, MR int64
	var MS float64
	_, _, _ = Gv, GA, Hs
	ag = l3
	e7 = 0
	sC = m.G0
	c = sC - 192
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(ag)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(bx)+100))
	if e8 == e7 {
		goto cU
	}
	sE = *(*int32)(unsafe.Add(a, uint32(e8)+104))
	*(*int32)(unsafe.Add(a, uint32(e8)+104)) = sE + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(b9)+92))
	e9 = *(*int32)(unsafe.Add(a, uint32(bx)+100))
	if e9 == 0 {
		ca = j8
		a4 = b9
		goto S
	}
	sF = *(*int32)(unsafe.Add(a, uint32(e9)+104))
	sG = *(*int32)(unsafe.Add(a, uint32(e9)+108))
	if uint32(sG) <= uint32(sF) {
		j9 = b9
		goto cV
	}
	ca = j8
	a4 = b9
S:
	if uint32(ca) < uint32(c) {
		goto cW
	}
	j9 = a4
cV:
	sH = 1
	*(*uint8)(unsafe.Add(a, uint32(j9)+72)) = uint8(sH)
	h = 0
b:
	j5 = *(*int32)(unsafe.Add(a, uint32(bx)+100))
	if j5 != 0 {
		goto cX
	}
cY:
	m.G0 = c + 192
	m.StepsLeft = b
	return h
cW:
	switch ag - 44 {
	case 0:
		goto cZ
	default:
	case 8:
		goto c0
	case 11:
		goto c1
	}
	gs = *(*int32)(unsafe.Add(a, uint32(a4)+100))
	if gs == 0 {
		gu = ca
		gv = a4
		goto T
	}
	wH = *(*int32)(unsafe.Add(a, uint32(gs)+104))
	*(*int32)(unsafe.Add(a, uint32(gs)+104)) = wH + 1
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(cU)+92))
	gt = *(*int32)(unsafe.Add(a, uint32(a4)+100))
	if gt == 0 {
		gu = lL
		gv = cU
		goto T
	}
	wI = *(*int32)(unsafe.Add(a, uint32(gt)+104))
	wJ = *(*int32)(unsafe.Add(a, uint32(gt)+108))
	if uint32(wJ) <= uint32(wI) {
		lM = cU
		goto c2
	}
	gu = lL
	gv = cU
T:
	if uint32(gu) < uint32(c) {
		goto c3
	}
	lM = gv
c2:
	wK = 1
	*(*uint8)(unsafe.Add(a, uint32(lM)+72)) = uint8(wK)
	e = 0
a:
	jF = *(*int32)(unsafe.Add(a, uint32(a4)+100))
	if jF != 0 {
		goto c4
	}
c5:
	if e != 0 {
		bv = e
		goto j
	}
	h = 0
	goto b
cU:
	sD = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	ca = sD
	a4 = bx
	goto S
j:
	rH = l0 + 624
	rI = l0 + 948
	l = bv
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if rJ != 0 {
		goto c6
	}
	jG = 0
	m.StepsLeft = b - 1
	J1 = Fn3324(m, rI, c+174, jG)
	a = m.M
	b = m.StepsLeft
	if J1 == jG {
		h = jG
		goto b
	}
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	jH = J2
c7:
	jI = jH & 255
	switch jI {
	case 0:
		goto c8
	default:
	case 8:
		goto c9
	case 11:
		goto da
	}
	r6 = base.B2i32(jI == 15)
	r7 = 0
	if base.B2i32(l4&r6 == r7)&base.B2i32(jH&254 != 22) == r7 {
		goto db
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	sk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Lx + sk
	Ly = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Ly - sk) & 3
	Lz = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if Lz == 1109 {
		goto U
	}
	h = l
	goto b
V:
	MG = int64(*(*uint32)(unsafe.Add(a, uint32(aP)+4)))
	MH = int64(*(*uint32)(unsafe.Add(a, uint32(bz)+8)))
	JX = 1107
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(JX)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 0
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	JZ = JY & 248
	*(*uint8)(unsafe.Add(a, uint32(ae)+2)) = uint8(JZ)
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = MG | MH<<32
	bv = ae
	goto j
c0:
	cv = l0 + 628
	uN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LN = *(*int64)(unsafe.Add(a, uint32(cv+uN<<5)))
	t = l0 + 920
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	uO = *(*int32)(unsafe.Add(a, uint32(cw)+32))
	if uint32(uO) <= 15 {
		goto dc
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx == 0 {
		goto W
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	fQ = (0-fP)&7 + fP
	fR = fQ + 16
	uQ = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if base.B2i32(uint32(uQ) < uint32(fR))|base.B2i32(uint32(fR) < uint32(fP)) != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = fR
	if fQ != 0 {
		V = fQ
		goto X
	}
W:
	m.StepsLeft = b - 1
	uR = Fn2611(m, cw, 16)
	a = m.M
	b = m.StepsLeft
	fS = uR
dd:
	if fS != 0 {
		V = fS
		goto X
	}
	uS = *(*int32)(unsafe.Add(a, uint32(t)))
	uT = 1
	*(*uint8)(unsafe.Add(a, uint32(uS)+73)) = uint8(uT)
	h = 0
	goto b
c1:
	kO = 0
	kP = 536871021
	uf = m.G0
	ak = uf - 32
	m.G0 = ak
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LK = *(*int64)(unsafe.Add(a, uint32(l0+ug<<5+628)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	uh = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	if uint32(uh) <= 23 {
		goto de
	}
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if cq == 0 {
		goto Y
	}
	fF = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	fG = (0-fF)&7 + fF
	fH = fG + 24
	uj = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if base.B2i32(uint32(uj) < uint32(fH))|base.B2i32(uint32(fH) < uint32(fF)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = fH
	if fG != 0 {
		al = fG
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	uk = Fn2611(m, cp, 24)
	a = m.M
	b = m.StepsLeft
	fI = uk
df:
	if fI != 0 {
		al = fI
		goto Z
	}
	ul = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	um = 1
	*(*uint8)(unsafe.Add(a, uint32(ul)+73)) = uint8(um)
	cs = 0
aa:
	m.G0 = ak + 32
	if cs == 0 {
		h = kO
		goto b
	}
	uD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LM = *(*int64)(unsafe.Add(a, uint32(l0+uD<<5+628)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	uE = *(*int32)(unsafe.Add(a, uint32(ct)+32))
	if uint32(uE) <= 19 {
		goto dg
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		goto ab
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	fM = (0-fL)&7 + fL
	fN = fM + 20
	uG = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if base.B2i32(uint32(uG) < uint32(fN))|base.B2i32(uint32(fN) < uint32(fL)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = fN
	if fM != 0 {
		aQ = fM
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	uH = Fn2611(m, ct, 20)
	a = m.M
	b = m.StepsLeft
	fO = uH
dh:
	if fO != 0 {
		aQ = fO
		goto ac
	}
	uI = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	uJ = 1
	*(*uint8)(unsafe.Add(a, uint32(uI)+73)) = uint8(uJ)
	h = kO
	goto b
cZ:
	cb = l0 + 628
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sn = *(*int64)(unsafe.Add(a, uint32(cb+sI<<5)))
	a5 = l0 + 920
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	sJ = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	if uint32(sJ) <= 15 {
		goto di
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cd == 0 {
		goto ad
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fb = (0-fa)&7 + fa
	fc = fb + 16
	sL = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if base.B2i32(uint32(sL) < uint32(fc))|base.B2i32(uint32(fc) < uint32(fa)) != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = fc
	if fb != 0 {
		aP = fb
		goto ae
	}
ad:
	m.StepsLeft = b - 1
	sM = Fn2611(m, cc, 16)
	a = m.M
	b = m.StepsLeft
	fd = sM
dj:
	if fd != 0 {
		aP = fd
		goto ae
	}
	sN = *(*int32)(unsafe.Add(a, uint32(a5)))
	sO = 1
	*(*uint8)(unsafe.Add(a, uint32(sN)+73)) = uint8(sO)
	h = 0
	goto b
ae:
	sP = 1108
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(sP)
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = sn
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	sR = sQ & 248
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(sR)
	by = l0 + 948
	sS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sT = *(*int32)(unsafe.Add(a, uint32(cb+sS<<5)))
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ka != 0 {
		goto dk
	}
	m.StepsLeft = b - 1
	sV = Fn3324(m, by, c+176, 1)
	a = m.M
	b = m.StepsLeft
	if sV == 0 {
		goto t
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	ke = sW
dl:
	if ke&255 != 8 {
		goto dm
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kl != 0 {
		goto dn
	}
	kp = 0
	m.StepsLeft = b - 1
	s0 = Fn3324(m, by, c+176, kp)
	a = m.M
	b = m.StepsLeft
	if s0 == kp {
		goto t
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	kq = s1
do:
	fe = kq & 255
	if fe != 69 {
		goto dp
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+8))
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(s4)+33)))
	if s5&1 == 0 {
		goto dq
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LE = *(*int64)(unsafe.Add(a, uint32(cb+s6<<5)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	s7 = *(*int32)(unsafe.Add(a, uint32(ce)+32))
	if uint32(s7) <= 15 {
		goto dr
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if cf == 0 {
		goto af
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fg = (0-ff)&7 + ff
	fh = fg + 16
	s9 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if base.B2i32(uint32(s9) < uint32(fh))|base.B2i32(uint32(fh) < uint32(ff)) != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = fh
	if fg != 0 {
		a7 = fg
		goto ag
	}
af:
	m.StepsLeft = b - 1
	ta = Fn2611(m, ce, 16)
	a = m.M
	b = m.StepsLeft
	fi = ta
ds:
	if fi != 0 {
		a7 = fi
		goto ag
	}
	tb = *(*int32)(unsafe.Add(a, uint32(a5)))
	tc = 1
	*(*uint8)(unsafe.Add(a, uint32(tb)+73)) = uint8(tc)
	h = 0
	goto b
di:
	m.StepsLeft = b - 1
	sK = Fn2612(m, cc, 16)
	a = m.M
	b = m.StepsLeft
	fd = sK
	goto dj
ah:
	ky = base.I32_wrap_i64(sn)
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if tL == 10 {
		goto dt
	}
	tM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = tM + kz
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (tN - kz) & 3
	tO = m.G0
	ft = tO - 16
	m.G0 = ft
	aj = by - 948
	kA = *(*int32)(unsafe.Add(a, uint32(aj)+756))
	if kA != 0 {
		goto du
	}
	kD = ft + 15
	kE = 0
	m.StepsLeft = b - 1
	tQ = Fn3324(m, by, kD, kE)
	a = m.M
	b = m.StepsLeft
	if tQ == kE {
		kI = 0
		goto dv
	}
	kF = kD
dw:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	if tR != 15 {
		goto dx
	}
	kH = 1
dy:
	*(*uint8)(unsafe.Add(a, uint32(c+175))) = uint8(kH)
	kI = 1
dv:
	m.G0 = ft + 16
	if kI == 0 {
		h = a6
		goto b
	}
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+173)) = uint8(kJ)
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	if tU == 1 {
		goto dz
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LH = *(*int64)(unsafe.Add(a, uint32(cb+tW<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = LH
	cl = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(cl)+32))
	if uint32(tX) <= 31 {
		goto dA
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if cm == 0 {
		goto ai
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fv = (0-fu)&7 + fu
	fw = fv + 32
	tZ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if base.B2i32(uint32(tZ) < uint32(fw))|base.B2i32(uint32(fw) < uint32(fu)) != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = fw
	if fv != 0 {
		T = fv
		goto aj
	}
ai:
	m.StepsLeft = b - 1
	t0 = Fn2611(m, cl, 32)
	a = m.M
	b = m.StepsLeft
	fx = t0
dB:
	if fx != 0 {
		T = fx
		goto aj
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t2 = 1
	*(*uint8)(unsafe.Add(a, uint32(t1)+73)) = uint8(t2)
	fy = 0
dC:
	if fy == 0 {
		goto ak
	}
	kM = kJ
	fz = fy
dD:
	LJ = int64(*(*uint32)(unsafe.Add(a, uint32(fz)+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(cn)+32))
	if uint32(t6) <= 27 {
		goto dE
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if co == 0 {
		goto al
	}
	fA = *(*int32)(unsafe.Add(a, uint32(co)+4))
	fB = (0-fA)&7 + fA
	fC = fB + 28
	t8 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if base.B2i32(uint32(t8) < uint32(fC))|base.B2i32(uint32(fC) < uint32(fA)) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = fC
	if fB != 0 {
		U = fB
		goto am
	}
al:
	m.StepsLeft = b - 1
	t9 = Fn2611(m, cn, 28)
	a = m.M
	b = m.StepsLeft
	fD = t9
dF:
	if fD != 0 {
		U = fD
		goto am
	}
	ua = *(*int32)(unsafe.Add(a, uint32(a5)))
	ub = 1
	*(*uint8)(unsafe.Add(a, uint32(ua)+73)) = uint8(ub)
	fE = 0
dG:
	if fE != 0 {
		bv = fE
		goto j
	}
ak:
	h = 0
	goto b
dH:
	kv = c + 176
	kw = 0
	m.StepsLeft = b - 1
	tK = Fn3324(m, by, kv, kw)
	a = m.M
	b = m.StepsLeft
	if tK == kw {
		h = a6
		goto b
	}
	kx = kv
	goto ah
t:
	h = 0
	goto b
dk:
	kb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ka - kb
	sU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kc = (sU + kb) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kc
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kc<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(kd)
	ke = kd
	goto dl
dm:
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+sX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(kf)
	a6 = 0
	kg = 1
	m.StepsLeft = b - 1
	kh = Fn2754(m, l0, l1, kg, kf, a6, a6, kg)
	a = m.M
	b = m.StepsLeft
	if kh == a6 {
		h = a6
		goto b
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ki == 0 {
		goto dH
	}
	kj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ki - kj
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kk = (sY + kj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kk
	kx = l0 + kk<<5 + 624
	goto ah
dn:
	km = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kl - km
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kn = (sZ + km) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kn
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kn<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(ko)
	kq = ko
	goto do
dp:
	if uint32(fe) <= 125 {
		goto dI
	}
	kr = 8573029
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = kr
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8424571
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+128, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
dI:
	s2 = *(*int32)(unsafe.Add(a, uint32(fe<<2)+uint32(_consts[0])))
	kr = s2
	goto dJ
dq:
	ks = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, sT, 314, ks)
	a = m.M
	b = m.StepsLeft
	h = ks
	goto b
ag:
	td = 1108
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(td)
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7)+4)) = LE
	te = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+2)))
	tf = te & 248
	*(*uint8)(unsafe.Add(a, uint32(a7)+2)) = uint8(tf)
	kt = 536871017
	tg = m.G0
	ah = tg - 32
	m.G0 = ah
	th = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LF = *(*int64)(unsafe.Add(a, uint32(l0+th<<5+628)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ti = *(*int32)(unsafe.Add(a, uint32(cg)+32))
	if uint32(ti) <= 23 {
		goto dK
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		goto an
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fk = (0-fj)&7 + fj
	fl = fk + 24
	tk = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if base.B2i32(uint32(tk) < uint32(fl))|base.B2i32(uint32(fl) < uint32(fj)) != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = fl
	if fk != 0 {
		ai = fk
		goto ao
	}
an:
	m.StepsLeft = b - 1
	tl = Fn2611(m, cg, 24)
	a = m.M
	b = m.StepsLeft
	fm = tl
dL:
	if fm != 0 {
		ai = fm
		goto ao
	}
	tm = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	tn = 1
	*(*uint8)(unsafe.Add(a, uint32(tm)+73)) = uint8(tn)
	bz = 0
ap:
	m.G0 = ah + 32
	if bz == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	tE = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	if uint32(tE) <= 27 {
		goto dM
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto aq
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	fq = (0-fp)&7 + fp
	fr = fq + 28
	tG = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if base.B2i32(uint32(tG) < uint32(fr))|base.B2i32(uint32(fr) < uint32(fp)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = fr
	if fq != 0 {
		ae = fq
		goto V
	}
aq:
	m.StepsLeft = b - 1
	tH = Fn2611(m, cj, 28)
	a = m.M
	b = m.StepsLeft
	fs = tH
dN:
	if fs != 0 {
		ae = fs
		goto V
	}
	tI = *(*int32)(unsafe.Add(a, uint32(a5)))
	tJ = 1
	*(*uint8)(unsafe.Add(a, uint32(tI)+73)) = uint8(tJ)
	goto t
dr:
	m.StepsLeft = b - 1
	s8 = Fn2612(m, ce, 16)
	a = m.M
	b = m.StepsLeft
	fi = s8
	goto ds
ao:
	to = 1030
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(to)
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+20)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = kt
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = fn
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = LF
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	tq = tp & 248
	*(*uint8)(unsafe.Add(a, uint32(ai)+2)) = uint8(tq)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = fn
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = 0
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if tr != 0 {
		goto ar
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	ts = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(ts)+4)))
	if tt&7 != 0 {
		goto as
	}
	tu = *(*int32)(unsafe.Add(a, uint32(ci)+96))
	if ku != tu {
		goto as
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+460))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+32))
	if tx == 0 {
		goto ar
	}
as:
	ty = *(*int32)(unsafe.Add(a, uint32(ku)+24))
	tz = *(*int32)(unsafe.Add(a, uint32(ci)+160))
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tC = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = tC
	LG = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(ah))) = LG
	fo = 0
	m.StepsLeft = b - 1
	tD = Fn3150(m, tB, tA, kt, fo, tz, ty, ah)
	a = m.M
	b = m.StepsLeft
	if tD == fo {
		bz = fo
		goto ap
	}
ar:
	bz = ai
	goto ap
dK:
	m.StepsLeft = b - 1
	tj = Fn2612(m, cg, 24)
	a = m.M
	b = m.StepsLeft
	fm = tj
	goto dL
dM:
	m.StepsLeft = b - 1
	tF = Fn2612(m, cj, 28)
	a = m.M
	b = m.StepsLeft
	fs = tF
	goto dN
dt:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ky, 315, 0)
	a = m.M
	b = m.StepsLeft
	h = a6
	goto b
du:
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+756)) = kA - kB
	tP = *(*int32)(unsafe.Add(a, uint32(aj)+752))
	kC = (tP + kB) & 3
	*(*int32)(unsafe.Add(a, uint32(aj)+752)) = kC
	kF = aj + kC<<5 + 624
	goto dw
dx:
	tS = *(*int32)(unsafe.Add(a, uint32(aj)+756))
	kG = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+756)) = tS + kG
	tT = *(*int32)(unsafe.Add(a, uint32(aj)+752))
	*(*int32)(unsafe.Add(a, uint32(aj)+752)) = (tT - kG) & 3
	kH = 0
	goto dy
dz:
	kK = 0
	m.StepsLeft = b - 1
	kL = Fn2759(m, l0, l1, c+173, kK)
	a = m.M
	b = m.StepsLeft
	if kL == kK {
		goto ak
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+173)))
	kM = tV
	fz = kL
	goto dD
aj:
	t3 = 1029
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(t3)
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	t5 = t4 & 248
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(t5)
	LI = *(*int64)(unsafe.Add(a, uint32(c+176)))
	so = 0
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = so
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = T + 16
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = so
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = LI
	fy = T
	goto dC
dA:
	m.StepsLeft = b - 1
	tY = Fn2612(m, cl, 32)
	a = m.M
	b = m.StepsLeft
	fx = tY
	goto dB
am:
	uc = 1063
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(uc)
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = fz
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = kh
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	if kM&1 != 0 {
		goto dO
	}
	kN = -125
dP:
	*(*uint8)(unsafe.Add(a, uint32(U)+24)) = uint8(kN)
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	ue = ud & 248
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(ue)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = base.I64_extend_i32_u(ky) | LJ<<32
	fE = U
	goto dG
dE:
	m.StepsLeft = b - 1
	t7 = Fn2612(m, cn, 28)
	a = m.M
	b = m.StepsLeft
	fD = t7
	goto dF
dO:
	kN = -122
	goto dP
Z:
	un = 1030
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(un)
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+20)) = uint8(fJ)
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = kP
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fJ
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = LK
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	up = uo & 248
	*(*uint8)(unsafe.Add(a, uint32(al)+2)) = uint8(up)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = fJ
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = 0
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if uq != 0 {
		goto at
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kQ = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	ur = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	us = int32(*(*uint8)(unsafe.Add(a, uint32(ur)+4)))
	if us&7 != 0 {
		goto au
	}
	ut = *(*int32)(unsafe.Add(a, uint32(cr)+96))
	if kQ != ut {
		goto au
	}
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+460))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+32))
	if uw == 0 {
		goto at
	}
au:
	ux = *(*int32)(unsafe.Add(a, uint32(kQ)+24))
	uy = *(*int32)(unsafe.Add(a, uint32(cr)+160))
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	uB = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = uB
	LL = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(ak))) = LL
	fK = 0
	m.StepsLeft = b - 1
	uC = Fn3150(m, uA, uz, kP, fK, uy, ux, ak)
	a = m.M
	b = m.StepsLeft
	if uC == fK {
		cs = fK
		goto aa
	}
at:
	cs = al
	goto aa
de:
	m.StepsLeft = b - 1
	ui = Fn2612(m, cp, 24)
	a = m.M
	b = m.StepsLeft
	fI = ui
	goto df
ac:
	uK = 1109
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(uK)
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = LM
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	uM = uL & 248
	*(*uint8)(unsafe.Add(a, uint32(aQ)+2)) = uint8(uM)
	bv = aQ
	goto j
dg:
	m.StepsLeft = b - 1
	uF = Fn2612(m, ct, 20)
	a = m.M
	b = m.StepsLeft
	fO = uF
	goto dh
X:
	uU = 1108
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(uU)
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = LN
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	uW = uV & 248
	*(*uint8)(unsafe.Add(a, uint32(V)+2)) = uint8(uW)
	F = l0 + 948
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kR != 0 {
		goto dQ
	}
	kV = 0
	m.StepsLeft = b - 1
	uY = Fn3324(m, F, c+175, kV)
	a = m.M
	b = m.StepsLeft
	if uY == kV {
		goto d
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	fT = uZ
dR:
	if fT&255 != 8 {
		cE = fT
		cF = 1
		goto G
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kW != 0 {
		goto dS
	}
	k0 = 0
	m.StepsLeft = b - 1
	u1 = Fn3324(m, F, c+175, k0)
	a = m.M
	b = m.StepsLeft
	if u1 == k0 {
		goto d
	}
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	k1 = u2
dT:
	if k1&255 == 64 {
		goto dU
	}
	vp = *(*int32)(unsafe.Add(a, uint32(l0)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+4))
	m.StepsLeft = b - 1
	vr = m.T0[vq].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(vr)+29)))
	if vs&2 != 0 {
		goto dV
	}
dW:
	vu = *(*int32)(unsafe.Add(a, uint32(l0)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+4))
	m.StepsLeft = b - 1
	vw = m.T0[vv].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(vw)+29)))
	if vx&4 != 0 {
		goto dX
	}
dY:
	if uint32(f2) <= 125 {
		goto dZ
	}
	k3 = 8573029
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = k3
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+160, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
dc:
	m.StepsLeft = b - 1
	uP = Fn2612(m, cw, 16)
	a = m.M
	b = m.StepsLeft
	fS = uP
	goto dd
d:
	h = 0
	goto b
dQ:
	kS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kR - kS
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kT = (uX + kS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kT
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kT<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(kU)
	fT = kU
	goto dR
G:
	k9 = 0
	if base.B2i32(l4 == k9)|base.B2i32(cE&255 != 15) == k9 {
		goto d1
	}
	lJ = cE & 255
	if uint32(lJ) <= 125 {
		goto d2
	}
	lK = 8573029
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = lK
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+144, 1)
	a = m.M
	b = m.StepsLeft
	goto d
dS:
	kX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kW - kX
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kY = (u0 + kX) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kY<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(kZ)
	k1 = kZ
	goto dT
dU:
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sp = *(*int64)(unsafe.Add(a, uint32(cv+u3<<5)))
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+8))
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(u5)+5)))
	if u6&2 == 0 {
		goto d4
	}
	cy = 16
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(cz)+32))
	if uint32(u7) < uint32(cy) {
		goto d5
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if cA == 0 {
		goto av
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	fV = (0-fU)&7 + fU
	fW = fV + cy
	u9 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if base.B2i32(uint32(u9) < uint32(fW))|base.B2i32(uint32(fW) < uint32(fU)) != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = fW
	if fV != 0 {
		W = fV
		goto aw
	}
av:
	m.StepsLeft = b - 1
	va = Fn2611(m, cz, cy)
	a = m.M
	b = m.StepsLeft
	fX = va
d6:
	if fX != 0 {
		W = fX
		goto aw
	}
	vb = *(*int32)(unsafe.Add(a, uint32(t)))
	vc = 1
	*(*uint8)(unsafe.Add(a, uint32(vb)+73)) = uint8(vc)
	W = 0
aw:
	if W == 0 {
		goto d
	}
	vd = 1108
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(vd)
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = sp
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	vf = ve & 248
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(vf)
	cB = 24
	cC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	vg = *(*int32)(unsafe.Add(a, uint32(cC)+32))
	if uint32(vg) < uint32(cB) {
		goto d7
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cD == 0 {
		goto ax
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fZ = (0-fY)&7 + fY
	f0 = fZ + cB
	vi = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if base.B2i32(uint32(vi) < uint32(f0))|base.B2i32(uint32(f0) < uint32(fY)) != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = f0
	if fZ != 0 {
		G = fZ
		goto ay
	}
ax:
	m.StepsLeft = b - 1
	vj = Fn2611(m, cC, cB)
	a = m.M
	b = m.StepsLeft
	f1 = vj
d8:
	if f1 != 0 {
		G = f1
		goto ay
	}
	vk = *(*int32)(unsafe.Add(a, uint32(t)))
	vl = 1
	*(*uint8)(unsafe.Add(a, uint32(vk)+73)) = uint8(vl)
	G = 0
ay:
	if G == 0 {
		goto d
	}
	LO = int64(*(*uint32)(unsafe.Add(a, uint32(V)+4)))
	LP = int64(*(*uint32)(unsafe.Add(a, uint32(W)+8)))
	vm = 1112
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(vm)
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	vo = vn & 248
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(vo)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = LO | LP<<32
	bv = G
	goto j
d4:
	k2 = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(sp), 231, k2)
	a = m.M
	b = m.StepsLeft
	h = k2
	goto b
d5:
	m.StepsLeft = b - 1
	u8 = Fn2612(m, cz, cy)
	a = m.M
	b = m.StepsLeft
	fX = u8
	goto d6
d7:
	m.StepsLeft = b - 1
	vh = Fn2612(m, cC, cB)
	a = m.M
	b = m.StepsLeft
	f1 = vh
	goto d8
az:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if k4 != 0 {
		goto d9
	}
	k8 = 0
	m.StepsLeft = b - 1
	vA = Fn3324(m, F, c+175, k8)
	a = m.M
	b = m.StepsLeft
	if vA == k8 {
		goto d
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	cE = vB
	cF = f3
	goto G
dV:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	if vt == 68 {
		f3 = 0
		goto az
	}
	goto dW
dX:
	if f2 == 60 {
		f3 = 2
		goto az
	}
	goto dY
dZ:
	vy = *(*int32)(unsafe.Add(a, uint32(f2<<2)+uint32(_consts[0])))
	k3 = vy
	goto d0
d9:
	k5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k4 - k5
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	k6 = (vz + k5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = k6
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k6<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(k7)
	cE = k7
	cF = f3
	goto G
d1:
	cG = 0
	m.StepsLeft = b - 1
	f4 = Fn2650(m, l0, cG, l1, 1, cG, cG)
	a = m.M
	b = m.StepsLeft
	if f4 == cG {
		goto d
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if la != 0 {
		goto ea
	}
	m.StepsLeft = b - 1
	vC = Fn3324(m, F, c+175, 1)
	a = m.M
	b = m.StepsLeft
	if vC == 0 {
		goto d
	}
	vD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ld = 1
	le = vD + ld
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = le
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lf = (vE - ld) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lf
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	f5 = le
	lg = vF
	lh = lf
eb:
	li = 0
	if base.B2i32(cF == li)|base.B2i32(lg&255 != 3) == li {
		goto ec
	}
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sr = *(*int64)(unsafe.Add(a, uint32(cv+wb<<5)))
	cL = 16
	cM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(cM)+32))
	if uint32(wc) < uint32(cL) {
		goto ed
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if cN == 0 {
		goto aA
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	gg = (0-gf)&7 + gf
	gh = gg + cL
	we = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if base.B2i32(uint32(we) < uint32(gh))|base.B2i32(uint32(gh) < uint32(gf)) != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = gh
	if gg != 0 {
		ao = gg
		goto aB
	}
aA:
	m.StepsLeft = b - 1
	wf = Fn2611(m, cM, cL)
	a = m.M
	b = m.StepsLeft
	gi = wf
ee:
	if gi != 0 {
		ao = gi
		goto aB
	}
	wg = *(*int32)(unsafe.Add(a, uint32(t)))
	wh = 1
	*(*uint8)(unsafe.Add(a, uint32(wg)+73)) = uint8(wh)
	ao = 0
aB:
	if ao == 0 {
		goto d
	}
	wi = 1108
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(wi)
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 0
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	wk = wj & 248
	*(*uint8)(unsafe.Add(a, uint32(ao)+2)) = uint8(wk)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = sr&-4294967296 | int64(uint64(sr)>>32)
	bA = ao
H:
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lE != 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	wm = Fn3324(m, F, c+176, 2)
	a = m.M
	b = m.StepsLeft
	if wm == 0 {
		goto d
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	lI = wn
eg:
	if lI&255 != 16 {
		goto eh
	}
	cO = 24
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	wo = *(*int32)(unsafe.Add(a, uint32(cP)+32))
	if uint32(wo) < uint32(cO) {
		goto ei
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if cQ == 0 {
		goto aC
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gk = (0-gj)&7 + gj
	gl = gk + cO
	wq = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if base.B2i32(uint32(wq) < uint32(gl))|base.B2i32(uint32(gl) < uint32(gj)) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = gl
	if gk != 0 {
		A = gk
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	wr = Fn2611(m, cP, cO)
	a = m.M
	b = m.StepsLeft
	gm = wr
ej:
	if gm != 0 {
		A = gm
		goto aD
	}
	ws = *(*int32)(unsafe.Add(a, uint32(t)))
	wt = 1
	*(*uint8)(unsafe.Add(a, uint32(ws)+73)) = uint8(wt)
	A = 0
aD:
	if A == 0 {
		goto d
	}
	LQ = int64(*(*uint32)(unsafe.Add(a, uint32(f4)+4)))
	LR = int64(*(*uint32)(unsafe.Add(a, uint32(bA)+8)))
	wu = 1114
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(wu)
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ww = wv & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(ww)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = LQ | LR<<32
	cR = 28
	cS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(cS)+32))
	if uint32(wx) < uint32(cR) {
		goto ek
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT == 0 {
		goto aE
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gp = (0-gn)&7 + gn
	gq = gp + cR
	wz = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if base.B2i32(uint32(wz) < uint32(gq))|base.B2i32(uint32(gq) < uint32(gn)) != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = gq
	if gp != 0 {
		B = gp
		goto aF
	}
aE:
	m.StepsLeft = b - 1
	wA = Fn2611(m, cS, cR)
	a = m.M
	b = m.StepsLeft
	gr = wA
el:
	if gr != 0 {
		B = gr
		goto aF
	}
	wB = *(*int32)(unsafe.Add(a, uint32(t)))
	wC = 1
	*(*uint8)(unsafe.Add(a, uint32(wB)+73)) = uint8(wC)
	B = 0
aF:
	if B == 0 {
		goto d
	}
	LS = int64(*(*uint32)(unsafe.Add(a, uint32(V)+4)))
	LT = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	wD = 1113
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(wD)
	*(*uint8)(unsafe.Add(a, uint32(B)+24)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	wF = wE & 248
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(wF)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = LS | LT<<32
	bv = B
	goto j
ea:
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(lb+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lc)
	f5 = la
	lg = lc
	lh = lb
	goto eb
ec:
	if f5 != 0 {
		goto em
	}
	lm = c + 176
	m.StepsLeft = b - 1
	vG = Fn3324(m, F, lm, 1)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if vG == 0 {
		f7 = ln
		goto aG
	}
	f6 = ln
	lo = lm
en:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	if vH == 3 {
		f7 = f6
		goto aG
	}
	lp = 1
	lq = f6 + lp
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lq
	vI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (vI - lp) & 3
	f7 = lq
aG:
	if f7 != 0 {
		goto eo
	}
	m.StepsLeft = b - 1
	vK = Fn3324(m, F, c+175, 1)
	a = m.M
	b = m.StepsLeft
	if vK == 0 {
		goto d
	}
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ls = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = vL + ls
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (vM - ls) & 3
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	lt = vN
ep:
	if lt&255 != 16 {
		goto eq
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sq = *(*int64)(unsafe.Add(a, uint32(cv+v1<<5)))
	cI = 16
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v2 = *(*int32)(unsafe.Add(a, uint32(cJ)+32))
	if uint32(v2) < uint32(cI) {
		goto er
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK == 0 {
		goto aH
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	gc = (0-gb)&7 + gb
	gd = gc + cI
	v4 = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if base.B2i32(uint32(v4) < uint32(gd))|base.B2i32(uint32(gd) < uint32(gb)) != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = gd
	if gc != 0 {
		an = gc
		goto aI
	}
aH:
	m.StepsLeft = b - 1
	v5 = Fn2611(m, cJ, cI)
	a = m.M
	b = m.StepsLeft
	ge = v5
es:
	if ge != 0 {
		an = ge
		goto aI
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(t)))
	v7 = 1
	*(*uint8)(unsafe.Add(a, uint32(v6)+73)) = uint8(v7)
	an = 0
aI:
	if an == 0 {
		goto d
	}
	v8 = 1108
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(v8)
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 0
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	wa = v9 & 248
	*(*uint8)(unsafe.Add(a, uint32(an)+2)) = uint8(wa)
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = sq&-4294967296 | int64(uint64(sq)>>32)
	bA = an
	goto H
em:
	lj = 1
	lk = f5 - lj
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lk
	ll = (lh + lj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ll
	f6 = lk
	lo = l0 + ll<<5 + 624
	goto en
eo:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(vJ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lr)
	lt = lr
	goto ep
eq:
	cH = 0
	m.StepsLeft = b - 1
	f8 = Fn2650(m, l0, cH, l1, 1, cH, cH)
	a = m.M
	b = m.StepsLeft
	if f8 == cH {
		goto d
	}
	lu = c + 175
	a8 = F - 948
	vO = *(*int32)(unsafe.Add(a, uint32(a8)+756))
	if vO != 0 {
		goto et
	}
	m.StepsLeft = b - 1
	vR = Fn3324(m, F, lu, 1)
	a = m.M
	b = m.StepsLeft
	if vR != 0 {
		goto eu
	}
	lw = 0
ev:
	lx = lw
ew:
	if lx == 0 {
		goto d
	}
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	if vU != 3 {
		bA = f8
		goto H
	}
	vV = m.G0
	ga = vV - 16
	m.G0 = ga
	am = F - 948
	ly = *(*int32)(unsafe.Add(a, uint32(am)+756))
	if ly != 0 {
		goto ex
	}
	lB = ga + 15
	m.StepsLeft = b - 1
	vX = Fn3324(m, F, lB, 1)
	a = m.M
	b = m.StepsLeft
	if vX == 0 {
		goto aJ
	}
	lC = lB
ey:
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	if vY == 3 {
		goto aJ
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(am)+756))
	lD = 1
	*(*int32)(unsafe.Add(a, uint32(am)+756)) = vZ + lD
	v0 = *(*int32)(unsafe.Add(a, uint32(am)+752))
	*(*int32)(unsafe.Add(a, uint32(am)+752)) = (v0 - lD) & 3
aJ:
	m.G0 = ga + 16
	bA = f8
	goto H
et:
	vP = *(*int32)(unsafe.Add(a, uint32(a8)+752))
	lv = 1
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(a8+(vP+lv)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(lu))) = uint8(vQ)
	lx = lv
	goto ew
eu:
	vS = *(*int32)(unsafe.Add(a, uint32(a8)+756))
	f9 = 1
	*(*int32)(unsafe.Add(a, uint32(a8)+756)) = vS + f9
	vT = *(*int32)(unsafe.Add(a, uint32(a8)+752))
	*(*int32)(unsafe.Add(a, uint32(a8)+752)) = (vT - f9) & 3
	lw = f9
	goto ev
ex:
	lz = 1
	*(*int32)(unsafe.Add(a, uint32(am)+756)) = ly - lz
	vW = *(*int32)(unsafe.Add(a, uint32(am)+752))
	lA = (vW + lz) & 3
	*(*int32)(unsafe.Add(a, uint32(am)+752)) = lA
	lC = am + lA<<5 + 624
	goto ey
er:
	m.StepsLeft = b - 1
	v3 = Fn2612(m, cJ, cI)
	a = m.M
	b = m.StepsLeft
	ge = v3
	goto es
ed:
	m.StepsLeft = b - 1
	wd = Fn2612(m, cM, cL)
	a = m.M
	b = m.StepsLeft
	gi = wd
	goto ee
ef:
	lF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lE - lF
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lG = (wl + lF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lG
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+lG<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(lH)
	lI = lH
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
ei:
	m.StepsLeft = b - 1
	wp = Fn2612(m, cP, cO)
	a = m.M
	b = m.StepsLeft
	gm = wp
	goto ej
ek:
	m.StepsLeft = b - 1
	wy = Fn2612(m, cS, cR)
	a = m.M
	b = m.StepsLeft
	gr = wy
	goto el
d2:
	wG = *(*int32)(unsafe.Add(a, uint32(lJ<<2)+uint32(_consts[0])))
	lK = wG
	goto d3
c3:
	switch ag - 9 {
	case 0:
		goto ez
	default:
	case 2:
		goto eA
	case 4:
		goto eB
	case 6:
		goto eC
	case 10:
		goto eD
	case 11:
		goto eE
	case 12:
		goto eF
	case 13:
		goto eG
	case 14:
		goto eH
	case 15:
		goto eI
	case 16:
		goto eJ
	case 17:
		goto eK
	case 18:
		goto eL
	case 19:
		goto eM
	case 20:
		goto eN
	case 44:
		goto eO
	}
	if base.B2i32(ag == 17)|base.B2i32(uint32((ag-56)&255) < 16) == 0 {
		goto eP
	}
	if ag != 57 {
		goto u
	}
	ih = l0 + 624
	Gd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pV = ih + Gd<<5
	bS = l0 + 948
	Ge = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Ge == 0 {
		goto aK
	}
	pW = c + 176
	ii = l0 + 88
	pX = *(*int32)(unsafe.Add(a, uint32(pV)+8))
	Gf = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	pY = 0
	Gg = *(*int32)(unsafe.Add(a, uint32(ii)+528))
	d5 = Gf - Gg
	pZ = d5 + 1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	if uint32(pZ) < uint32(ij) {
		goto eQ
	}
	p2 = pY
	p3 = pY
eR:
	*(*uint8)(unsafe.Add(a, uint32(pW)+1)) = uint8(p3)
	*(*uint8)(unsafe.Add(a, uint32(pW))) = uint8(p2)
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+177)))
	if Gj == 0 {
		goto eS
	}
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if Gk == 0 {
		goto aK
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(ih+(Gl+1)&3<<5))))
	ql = Gm
eT:
	if ql&255 != 29 {
		goto u
	}
	GC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	GD = *(*int32)(unsafe.Add(a, uint32(l0+GC<<5+628)))
	GE = m.G0
	iv = GE - 16
	m.G0 = iv
	aB = bS - 948
	qm = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	if qm != 0 {
		goto eU
	}
	qp = iv + 15
	m.StepsLeft = b - 1
	GG = Fn3324(m, bS, qp, 0)
	a = m.M
	b = m.StepsLeft
	if GG == 0 {
		goto aL
	}
	qq = qp
eV:
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(qq))))
	if GH == 29 {
		goto aL
	}
	GI = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	qr = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = GI + qr
	GJ = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = (GJ - qr) & 3
aL:
	m.G0 = iv + 16
	m.StepsLeft = b - 1
	GK = Fn2735(m, l0, GD, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = GK
	goto a
ez:
	if l2 != 0 {
		goto eW
	}
	aK = 0
	re = 948
	a3 = l0 + re
	rf = c + 176
	b6 = a3 - re
	rg = *(*int32)(unsafe.Add(a, uint32(b6)+756))
	if rg != 0 {
		goto eX
	}
	m.StepsLeft = b - 1
	Jq = Fn3324(m, a3, rf, aK)
	a = m.M
	b = m.StepsLeft
	ri = Jq
eY:
	if ri == 0 {
		e = aK
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	switch bj - 11 {
	case 0, 2:
		goto eZ
	default:
	}
	if base.B2i32(uint32((bj-56)&255) < 16)|base.B2i32(uint32(bj-73) < 6)|base.B2i32(bj == 17) != 0 {
		goto aM
	}
	if uint32(bj) <= 125 {
		goto e0
	}
	rj = 8573029
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = rj
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8511477
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+96, 1)
	a = m.M
	b = m.StepsLeft
	e = aK
	goto a
eL:
	Jd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ME = *(*int64)(unsafe.Add(a, uint32(l0+Jd<<5+628)))
	rd = l0 + 920
	eQ = 16
	eR = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	Je = *(*int32)(unsafe.Add(a, uint32(eR)+32))
	if uint32(Je) < uint32(eQ) {
		goto e2
	}
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if eS == 0 {
		goto aN
	}
	js = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	jt = (0-js)&7 + js
	ju = jt + eQ
	Jg = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if base.B2i32(uint32(Jg) < uint32(ju))|base.B2i32(uint32(ju) < uint32(js)) != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = ju
	if jt != 0 {
		aJ = jt
		goto aO
	}
aN:
	m.StepsLeft = b - 1
	Jh = Fn2611(m, eR, eQ)
	a = m.M
	b = m.StepsLeft
	jv = Jh
e3:
	if jv != 0 {
		aJ = jv
		goto aO
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(rd)))
	Jj = 1
	*(*uint8)(unsafe.Add(a, uint32(Ji)+73)) = uint8(Jj)
	aJ = 0
aO:
	if aJ == 0 {
		goto e4
	}
	Jk = 1044
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(Jk)
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = ME
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	Jm = Jl & 248
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(Jm)
	e = aJ
	goto a
eM:
	jh = 0
	IC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+8))
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(ID)+32)))
	if IE&254 == 2 {
		goto e5
	}
	rb = jh
e6:
	I3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	MD = *(*int64)(unsafe.Add(a, uint32(l0+I3<<5+628)))
	rc = l0 + 920
	eN = 20
	eO = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	I4 = *(*int32)(unsafe.Add(a, uint32(eO)+32))
	if uint32(I4) < uint32(eN) {
		goto e7
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if eP == 0 {
		goto aP
	}
	jo = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	jp = (0-jo)&7 + jo
	jq = jp + eN
	I6 = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if base.B2i32(uint32(I6) < uint32(jq))|base.B2i32(uint32(jq) < uint32(jo)) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = jq
	if jp != 0 {
		ad = jp
		goto aQ
	}
aP:
	m.StepsLeft = b - 1
	I7 = Fn2611(m, eO, eN)
	a = m.M
	b = m.StepsLeft
	jr = I7
e8:
	if jr != 0 {
		ad = jr
		goto aQ
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(rc)))
	I9 = 1
	*(*uint8)(unsafe.Add(a, uint32(I8)+73)) = uint8(I9)
	ad = 0
aQ:
	if ad == 0 {
		e = jh
		goto a
	}
	Ja = 1046
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(Ja)
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = rb
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = MD
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	Jc = Jb & 248
	*(*uint8)(unsafe.Add(a, uint32(ad)+2)) = uint8(Jc)
	e = ad
	goto a
eK:
	Is = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	MA = *(*int64)(unsafe.Add(a, uint32(l0+Is<<5+628)))
	q8 = l0 + 920
	eG = 16
	eH = *(*int32)(unsafe.Add(a, uint32(q8)+4))
	It = *(*int32)(unsafe.Add(a, uint32(eH)+32))
	if uint32(It) < uint32(eG) {
		goto e9
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto aR
	}
	jd = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	je = (0-jd)&7 + jd
	jf = je + eG
	Iv = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if base.B2i32(uint32(Iv) < uint32(jf))|base.B2i32(uint32(jf) < uint32(jd)) != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = jf
	if je != 0 {
		aG = je
		goto aS
	}
aR:
	m.StepsLeft = b - 1
	Iw = Fn2611(m, eH, eG)
	a = m.M
	b = m.StepsLeft
	jg = Iw
fa:
	if jg != 0 {
		aG = jg
		goto aS
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(q8)))
	Iy = 1
	*(*uint8)(unsafe.Add(a, uint32(Ix)+73)) = uint8(Iy)
	aG = 0
aS:
	if aG == 0 {
		goto fb
	}
	Iz = 1043
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(Iz)
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = MA
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	IB = IA & 248
	*(*uint8)(unsafe.Add(a, uint32(aG)+2)) = uint8(IB)
	e = aG
	goto a
eJ:
	Ii = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Mz = *(*int64)(unsafe.Add(a, uint32(l0+Ii<<5+628)))
	q7 = l0 + 920
	eD = 16
	eE = *(*int32)(unsafe.Add(a, uint32(q7)+4))
	Ij = *(*int32)(unsafe.Add(a, uint32(eE)+32))
	if uint32(Ij) < uint32(eD) {
		goto fc
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if eF == 0 {
		goto aT
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	ja = (0-i9)&7 + i9
	jb = ja + eD
	Il = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if base.B2i32(uint32(Il) < uint32(jb))|base.B2i32(uint32(jb) < uint32(i9)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = jb
	if ja != 0 {
		aF = ja
		goto aU
	}
aT:
	m.StepsLeft = b - 1
	Im = Fn2611(m, eE, eD)
	a = m.M
	b = m.StepsLeft
	jc = Im
fd:
	if jc != 0 {
		aF = jc
		goto aU
	}
	In = *(*int32)(unsafe.Add(a, uint32(q7)))
	Io = 1
	*(*uint8)(unsafe.Add(a, uint32(In)+73)) = uint8(Io)
	aF = 0
aU:
	if aF == 0 {
		goto fe
	}
	Ip = 1042
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(Ip)
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = Mz
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	Ir = Iq & 248
	*(*uint8)(unsafe.Add(a, uint32(aF)+2)) = uint8(Ir)
	e = aF
	goto a
eF:
	m.StepsLeft = b - 1
	Ih = Fn2762(m, l0)
	a = m.M
	b = m.StepsLeft
	e = Ih
	goto a
eD:
	H6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i4 = l0 + H6<<5
	H7 = *(*int32)(unsafe.Add(a, uint32(i4)+648))
	MS = *(*float64)(unsafe.Add(a, uint32(i4)+640))
	q6 = l0 + 920
	eA = 32
	eB = *(*int32)(unsafe.Add(a, uint32(q6)+4))
	H8 = *(*int32)(unsafe.Add(a, uint32(eB)+32))
	if uint32(H8) < uint32(eA) {
		goto ff
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto aV
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	i6 = (0-i5)&7 + i5
	i7 = i6 + eA
	Ia = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	if base.B2i32(uint32(Ia) < uint32(i7))|base.B2i32(uint32(i7) < uint32(i5)) != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = i7
	if i6 != 0 {
		P = i6
		goto aW
	}
aV:
	m.StepsLeft = b - 1
	Ib = Fn2611(m, eB, eA)
	a = m.M
	b = m.StepsLeft
	i8 = Ib
fg:
	if i8 != 0 {
		P = i8
		goto aW
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(q6)))
	Id = 1
	*(*uint8)(unsafe.Add(a, uint32(Ic)+73)) = uint8(Id)
	P = 0
aW:
	if P == 0 {
		goto fh
	}
	Ie = 1034
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(Ie)
	If = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	Ig = If & 248
	*(*uint8)(unsafe.Add(a, uint32(P)+2)) = uint8(Ig)
	My = *(*int64)(unsafe.Add(a, uint32(i4+624)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = H7
	*(*float64)(unsafe.Add(a, uint32(P)+16)) = MS
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = My
	e = P
	goto a
eI:
	Hl = m.G0
	o = Hl - 48
	m.G0 = o
	Hm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qD = l0 + Hm<<5
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+640)))
	Hn = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	br = l0 + 88
	aE = *(*int32)(unsafe.Add(a, uint32(qD)+628))
	bh = *(*int32)(unsafe.Add(a, uint32(br)+532))
	O = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(bh) < uint32(O) {
		goto fi
	}
	m.StepsLeft = b - 1
	Fn10874(m, bh, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	F1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pR = l0 + F1<<5
	Mq = *(*int64)(unsafe.Add(a, uint32(pR+628)))
	F2 = *(*int32)(unsafe.Add(a, uint32(pR+640)))
	pS = l0 + 920
	d2 = 24
	d3 = *(*int32)(unsafe.Add(a, uint32(pS)+4))
	F3 = *(*int32)(unsafe.Add(a, uint32(d3)+32))
	if uint32(F3) < uint32(d2) {
		goto fj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto aX
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	id = (0-ic)&7 + ic
	ie = id + d2
	F5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if base.B2i32(uint32(F5) < uint32(ie))|base.B2i32(uint32(ie) < uint32(ic)) != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = ie
	if id != 0 {
		K = id
		goto aY
	}
aX:
	m.StepsLeft = b - 1
	F6 = Fn2611(m, d3, d2)
	a = m.M
	b = m.StepsLeft
	ig = F6
fk:
	if ig != 0 {
		K = ig
		goto aY
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(pS)))
	F8 = 1
	*(*uint8)(unsafe.Add(a, uint32(F7)+73)) = uint8(F8)
	K = 0
aY:
	if K == 0 {
		goto fl
	}
	F9 = 1036
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(F9)
	pT = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+20)) = uint8(pT)
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = F2
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pT
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = Mq
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	Gb = Ga & 248
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(Gb)
	e = K
	goto a
eH:
	pM = 0
	pN = 948
	m.StepsLeft = b - 1
	FP = Fn11115(m, l0+pN, pN)
	a = m.M
	b = m.StepsLeft
	if FP == 0 {
		e = pM
		goto a
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pO = l0 + FQ<<5
	Mp = *(*int64)(unsafe.Add(a, uint32(pO+628)))
	FR = *(*int32)(unsafe.Add(a, uint32(pO+640)))
	pP = l0 + 920
	dZ = 24
	d0 = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	FS = *(*int32)(unsafe.Add(a, uint32(d0)+32))
	if uint32(FS) < uint32(dZ) {
		goto fm
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if d1 == 0 {
		goto aZ
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	h9 = (0-h8)&7 + h8
	ia = h9 + dZ
	FU = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if base.B2i32(uint32(FU) < uint32(ia))|base.B2i32(uint32(ia) < uint32(h8)) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = ia
	if h9 != 0 {
		J = h9
		goto a0
	}
aZ:
	m.StepsLeft = b - 1
	FV = Fn2611(m, d0, dZ)
	a = m.M
	b = m.StepsLeft
	ib = FV
fn:
	if ib != 0 {
		J = ib
		goto a0
	}
	FW = *(*int32)(unsafe.Add(a, uint32(pP)))
	FX = 1
	*(*uint8)(unsafe.Add(a, uint32(FW)+73)) = uint8(FX)
	J = 0
a0:
	if J == 0 {
		e = pM
		goto a
	}
	FY = 1038
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(FY)
	pQ = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+20)) = uint8(pQ)
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = FR
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = pQ
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = Mp
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	F0 = FZ & 248
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(F0)
	e = J
	goto a
eG:
	pw = 0
	E5 = m.G0
	dQ = E5 - 16
	m.G0 = dQ
	px = 948
	py = l0 + px
	m.StepsLeft = b - 1
	E6 = Fn11115(m, py, px)
	a = m.M
	b = m.StepsLeft
	if E6 == 0 {
		bc = pw
		goto k
	}
	pz = l0 + 628
	E7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pA = E7 << 5
	Mn = *(*int64)(unsafe.Add(a, uint32(pz+pA)))
	pB = l0 + 640
	E8 = *(*int32)(unsafe.Add(a, uint32(pB+pA)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E9 = *(*int32)(unsafe.Add(a, uint32(dR)+32))
	if uint32(E9) <= 23 {
		goto fo
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if dS == 0 {
		goto a1
	}
	hW = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	hX = (0-hW)&7 + hW
	hY = hX + 24
	Fb = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if base.B2i32(uint32(Fb) < uint32(hY))|base.B2i32(uint32(hY) < uint32(hW)) != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = hY
	if hX != 0 {
		z = hX
		goto a2
	}
a1:
	m.StepsLeft = b - 1
	Fc = Fn2611(m, dR, 24)
	a = m.M
	b = m.StepsLeft
	hZ = Fc
fp:
	if hZ != 0 {
		z = hZ
		goto a2
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Fe = 1
	*(*uint8)(unsafe.Add(a, uint32(Fd)+73)) = uint8(Fe)
	bc = pw
k:
	m.G0 = dQ + 16
	e = bc
	goto a
eC:
	bO = l0 + 948
	Ev = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Ev != 0 {
		goto fq
	}
	pa = 0
	m.StepsLeft = b - 1
	Ex = Fn3324(m, bO, c+176, 1)
	a = m.M
	b = m.StepsLeft
	if Ex == pa {
		e = pa
		goto a
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	pb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Ey + pb
	Ez = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Ez - pb) & 3
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	pc = EA
fr:
	if pc&255 == 16 {
		goto fs
	}
	bP = 0
	m.StepsLeft = b - 1
	dP = Fn2649(m, l0, bP, l1, bP, l5, 1)
	a = m.M
	b = m.StepsLeft
	if dP == bP {
		e = bP
		goto a
	}
	pp = 16
	EZ = m.G0
	bQ = EZ - pp
	m.G0 = bQ
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if pq != 0 {
		goto ft
	}
	m.StepsLeft = b - 1
	E1 = Fn3324(m, l0+948, bQ+15, 2)
	a = m.M
	b = m.StepsLeft
	if E1 == 0 {
		goto fu
	}
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+15)))
	pu = E2
fv:
	if pp == pu {
		goto fw
	}
	pv = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 272, pv)
	a = m.M
	b = m.StepsLeft
	hV = pv
a3:
	m.G0 = bQ + 16
	if hV == 0 {
		e = bP
		goto a
	}
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+2)))
	E4 = E3 | 1
	*(*uint8)(unsafe.Add(a, uint32(dP)+2)) = uint8(E4)
	e = dP
	goto a
eB:
	y6 = m.G0
	f = y6 - 96
	m.G0 = f
	aU = l0 + 628
	y7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j7 = int64(*(*uint32)(unsafe.Add(a, uint32(aU+y7<<5))))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	y8 = *(*int32)(unsafe.Add(a, uint32(c4)+32))
	if uint32(y8) <= 31 {
		goto fx
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c5 == 0 {
		goto a4
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	gN = (0-gM)&7 + gM
	gO = gN + 32
	za = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if base.B2i32(uint32(za) < uint32(gO))|base.B2i32(uint32(gO) < uint32(gM)) != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = gO
	if gN != 0 {
		d = gN
		goto a5
	}
a4:
	m.StepsLeft = b - 1
	zb = Fn2611(m, c4, 32)
	a = m.M
	b = m.StepsLeft
	gP = zb
fy:
	if gP != 0 {
		d = gP
		goto a5
	}
	zc = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	zd = 1
	*(*uint8)(unsafe.Add(a, uint32(zc)+73)) = uint8(zd)
	y = 0
f:
	m.G0 = f + 96
	e = y
	goto a
eA:
	u = m.G0
	i = u + -64
	m.G0 = i
	bB = l0 + 628
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j6 = int64(*(*uint32)(unsafe.Add(a, uint32(bB+wP<<5))))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	wQ = *(*int32)(unsafe.Add(a, uint32(cV)+32))
	if uint32(wQ) <= 31 {
		goto fz
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW == 0 {
		goto a6
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	gx = (0-gw)&7 + gw
	gy = gx + 32
	wS = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if base.B2i32(uint32(wS) < uint32(gy))|base.B2i32(uint32(gy) < uint32(gw)) != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = gy
	if gx != 0 {
		g = gx
		goto a7
	}
a6:
	m.StepsLeft = b - 1
	wT = Fn2611(m, cV, 32)
	a = m.M
	b = m.StepsLeft
	gz = wT
fA:
	if gz != 0 {
		g = gz
		goto a7
	}
	wU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	wV = 1
	*(*uint8)(unsafe.Add(a, uint32(wU)+73)) = uint8(wV)
e:
	c3 = 0
I:
	m.G0 = i - -64
	e = c3
	goto a
eO:
	m.StepsLeft = b - 1
	wO = Fn2673(m, l0, l1, 1, 0)
	a = m.M
	b = m.StepsLeft
	e = wO
	goto a
eN:
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	wM = *(*int32)(unsafe.Add(a, uint32(l0+wL<<5+628)))
	m.StepsLeft = b - 1
	wN = Fn2735(m, l0, wM, l6, 0)
	a = m.M
	b = m.StepsLeft
	e = wN
	goto a
a8:
	y5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LZ = int64(*(*uint32)(unsafe.Add(a, uint32(bB+y5<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(LZ)
	c3 = g
	goto I
a7:
	wW = 1023
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(wW)
	ss = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ss
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ss
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 16
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	wY = wX & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(wY)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = j6<<32 | j6 + 4294967296
	aR = l0 + 948
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lN != 0 {
		goto fB
	}
	lR = 0
	m.StepsLeft = b - 1
	w0 = Fn3324(m, aR, u+-9, 1)
	a = m.M
	b = m.StepsLeft
	if w0 == lR {
		c3 = lR
		goto I
	}
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+55)))
	lS = w1
fC:
	if lS&255 == 12 {
		goto fD
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	lT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = w3 + lT
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (w4 - lT) & 3
	lU = l0 + 628
	bC = l0 + 624
	lV = 268435453
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lW != 0 {
		goto fF
	}
	m.StepsLeft = b - 1
	w5 = Fn3324(m, aR, u+-10, 1)
	a = m.M
	b = m.StepsLeft
	if w5 == 0 {
		goto e
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	lZ = 1
	l7 = w6 + lZ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = l7
	w7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	l8 = (w7 - lZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = l8
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	a9 = l7
	bD = l8
	l9 = w8
fG:
	switch l9&255 - 3 {
	case 0:
		goto fH
	default:
	case 6:
		goto fI
	case 9:
		gL = a9
		mS = bD
		goto fJ
	}
	if a9 == 0 {
		goto fK
	}
	mA = bD
fL:
	sv = *(*int64)(unsafe.Add(a, uint32(lU+(mA<<5+32)&96)))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bG
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l0
	m.StepsLeft = b - 1
	v = Fn2650(m, l0, bG, l1, 1, u+-40, bG)
	a = m.M
	b = m.StepsLeft
	if v == bG {
		goto e
	}
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if ye != 1148 {
		goto a9
	}
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if yf&1 != 0 {
		goto a9
	}
	if l5 == 0 {
		goto fM
	}
	yk = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if yk != 1 {
		goto ba
	}
	yl = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if yl == 1 {
		goto ba
	}
	LW = *(*int64)(unsafe.Add(a, uint32(i)+44))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = LW
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
ba:
	ym = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if ym != 1 {
		goto v
	}
	yn = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if yn == 1 {
		goto v
	}
	LX = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = LX
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
v:
	yP = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	mI = yP - 1023
	if 22 < uint32(mI) {
		goto bb
	}
	mJ = int32(1) << (uint(mI) % 32)
	if mJ&7907328 != 0 {
		goto bc
	}
	if mJ&17 == 0 {
		goto bb
	}
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if yQ&2 == 0 {
		goto bc
	}
bb:
	yR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = yR | 2
bc:
	yS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = yS
	yT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(yT))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v + 12
	yU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = yU + 1
fN:
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if mK != 0 {
		goto fO
	}
	mN = u + -40
	m.StepsLeft = b - 1
	yW = Fn3324(m, aR, mN, 1)
	a = m.M
	b = m.StepsLeft
	if yW == 0 {
		goto e
	}
	mO = mN
fP:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	if yX == 3 {
		goto fQ
	}
	yY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mP = 1
	mQ = yY + mP
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mQ
	yZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mR = (yZ - mP) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mR
	gL = mQ
	mS = mR
fJ:
	if gL == 0 {
		goto fR
	}
	mT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gL - mT
	mU = (mS + mT) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mU
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(bC+mU<<5))))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(mV)
	mY = mV
fS:
	if mY&255 == 12 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 180, 182, base.I32_wrap_i64(j6), 1040)
	a = m.M
	b = m.StepsLeft
	goto e
fz:
	m.StepsLeft = b - 1
	wR = Fn2612(m, cV, 32)
	a = m.M
	b = m.StepsLeft
	gz = wR
	goto fA
fB:
	lO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lN - lO
	wZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lP = (wZ + lO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lP
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+lP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(i)+55)) = uint8(lQ)
	lS = lQ
	goto fC
fD:
	w2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w2 | 2
	goto a8
fR:
	m.StepsLeft = b - 1
	y3 = Fn3324(m, aR, u+-40, 2)
	a = m.M
	b = m.StepsLeft
	if y3 == 0 {
		goto e
	}
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	mY = y4
	goto fS
fT:
	mX = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, mX, 1)
	a = m.M
	b = m.StepsLeft
	c3 = mX
	goto I
fF:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(bC+(lX+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(i)+54)) = uint8(lY)
	a9 = lW
	bD = lX
	l9 = lY
	goto fG
m:
	mW = lV - 1
	if mW != 0 {
		lV = mW
		goto fE
	}
	goto fT
fQ:
	if l5 == 0 {
		goto m
	}
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	if y0 != 9 {
		goto m
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if y1 == 1 {
		goto m
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LY = *(*int64)(unsafe.Add(a, uint32(bB+y2<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(LY)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	goto m
fI:
	if a9 != 0 {
		goto fU
	}
	mi = u + -40
	m.StepsLeft = b - 1
	xq = Fn3324(m, aR, mi, 1)
	a = m.M
	b = m.StepsLeft
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if xq == 0 {
		gF = mj
		goto bd
	}
	gE = mj
	mk = mi
fV:
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	if xr == 9 {
		gF = gE
		goto bd
	}
	ml = 1
	mm = gE + ml
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mm
	xs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (xs - ml) & 3
	gF = mm
bd:
	xt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	LV = int64(*(*uint32)(unsafe.Add(a, uint32(bB+xt<<5))))
	if gF != 0 {
		goto fW
	}
	m.StepsLeft = b - 1
	xv = Fn3324(m, aR, u+-40, 1)
	a = m.M
	b = m.StepsLeft
	if xv == 0 {
		goto e
	}
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = xw + mn
	xx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mo = (xx - mn) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mo
	mp = mo
fX:
	su = *(*int64)(unsafe.Add(a, uint32(lU+(mp<<5+32)&96)))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l0
	p = u + -40
	m.StepsLeft = b - 1
	aT = Fn2650(m, l0, bE, l1, 1, p, bE)
	a = m.M
	b = m.StepsLeft
	if aT == bE {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = su
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = su
	gG = u + -56
	xy = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if xy == 1015 {
		goto fY
	}
fZ:
	if l5 != 0 {
		goto f0
	}
f1:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	xD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if xD != 1 {
		goto n
	}
	xE = *(*int32)(unsafe.Add(a, uint32(p)))
	xF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	xG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	mr = 0
	m.StepsLeft = b - 1
	Fn2623(m, xE, xF, xG, mr)
	a = m.M
	b = m.StepsLeft
	bF = mr
w:
	if bF == 0 {
		goto e
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	xZ = *(*int32)(unsafe.Add(a, uint32(c0)+32))
	if uint32(xZ) <= 19 {
		goto f2
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 == 0 {
		goto be
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	gI = (0-gH)&7 + gH
	gJ = gI + 20
	x1 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if base.B2i32(uint32(x1) < uint32(gJ))|base.B2i32(uint32(gJ) < uint32(gH)) != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = gJ
	if gI != 0 {
		ap = gI
		goto bf
	}
be:
	m.StepsLeft = b - 1
	x2 = Fn2611(m, c0, 20)
	a = m.M
	b = m.StepsLeft
	gK = x2
f3:
	if gK != 0 {
		ap = gK
		goto bf
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	x4 = 1
	*(*uint8)(unsafe.Add(a, uint32(x3)+73)) = uint8(x4)
	goto e
fH:
	if a9 != 0 {
		goto f4
	}
	mc = u + -40
	m.StepsLeft = b - 1
	w9 = Fn3324(m, aR, mc, 1)
	a = m.M
	b = m.StepsLeft
	if w9 == 0 {
		goto bg
	}
	md = mc
f5:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	if xa == 3 {
		goto bg
	}
	xb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	me = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = xb + me
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (xc - me) & 3
bg:
	xd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	st = *(*int64)(unsafe.Add(a, uint32(bB+xd<<5)))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	xe = *(*int32)(unsafe.Add(a, uint32(cX)+32))
	if uint32(xe) <= 15 {
		goto f6
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if cY == 0 {
		goto bh
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	gB = (0-gA)&7 + gA
	gC = gB + 16
	xg = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if base.B2i32(uint32(xg) < uint32(gC))|base.B2i32(uint32(gC) < uint32(gA)) != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = gC
	if gB != 0 {
		aS = gB
		goto bi
	}
bh:
	m.StepsLeft = b - 1
	xh = Fn2611(m, cX, 16)
	a = m.M
	b = m.StepsLeft
	gD = xh
f7:
	if gD != 0 {
		aS = gD
		goto bi
	}
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	xj = 1
	*(*uint8)(unsafe.Add(a, uint32(xi)+73)) = uint8(xj)
	goto e
f4:
	ma = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a9 - ma
	mb = (bD + ma) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mb
	md = bC + mb<<5
	goto f5
bi:
	xk = 1024
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(xk)
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aS)+4)) = st
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	xm = xl & 248
	*(*uint8)(unsafe.Add(a, uint32(aS)+2)) = uint8(xm)
	LU = int64(uint64(st) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(LU)
	xn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(xn))) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aS + 12
	xo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = xo + 1
	xp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = xp | 2
	goto m
f6:
	m.StepsLeft = b - 1
	xf = Fn2612(m, cX, 16)
	a = m.M
	b = m.StepsLeft
	gD = xf
	goto f7
fU:
	mf = 1
	mg = a9 - mf
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mg
	mh = (bD + mf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mh
	gE = mg
	mk = bC + mh<<5
	goto fV
fW:
	xu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mp = xu
	goto fX
fY:
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(xz)+8))
	xA = int32(*(*uint16)(unsafe.Add(a, uint32(mq)+33)))
	xB = xA & 65023
	*(*uint16)(unsafe.Add(a, uint32(mq)+33)) = uint16(xB)
	goto fZ
f8:
	mw = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = mw
	xY = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = xY
	bF = mw
	goto w
n:
	bF = 1
	goto w
f9:
	xH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if xH != 1 {
		goto bj
	}
	xI = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if xI == 1 {
		goto bj
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = xJ
	xK = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = xL
bj:
	xM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if xM != 1 {
		goto bk
	}
	xN = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if xN == 1 {
		goto bk
	}
	xO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = xO
	xP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = xP
	xQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = xQ
bk:
	xR = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if xR == 1 {
		goto n
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if cZ == 1030 {
		goto ga
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if xW&1 == 0 {
		goto gb
	}
	if 0|base.B2i32(base.B2i32(cZ == 1027)|base.B2i32(cZ == 1023) == 0) != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto f8
f0:
	xC = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if 3 < uint32((xC-1014)&65535) {
		goto f9
	}
	goto f1
ga:
	xS = *(*int32)(unsafe.Add(a, uint32(gG)))
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(xT)+8))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(ms)+5)))
	if xU&1 == 0 {
		goto gc
	}
gd:
	mt = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if mt == 536870925 {
		goto ge
	}
	if mt != 536871040 {
		goto n
	}
	mu = 173
gf:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = mu
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = xS
	mv = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = mv
	bF = mv
	goto w
gc:
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(ms)+33)))
	if xV&64 == 0 {
		goto n
	}
	goto gd
ge:
	mu = 172
	goto gf
bl:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	xX = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = xX
	goto n
gb:
	switch cZ - 1023 {
	case 0, 4:
	default:
		goto bl
	}
	bF = 1
	goto w
bf:
	x5 = 1097
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(x5)
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	x7 = x6 & 248
	*(*uint8)(unsafe.Add(a, uint32(ap)+2)) = uint8(x7)
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = base.I64_extend_i32_u(mx)<<32 | LV
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = mx
	x8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap + 12
	x9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x9 + 1
	ya = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ya | 2
	goto fN
f2:
	m.StepsLeft = b - 1
	x0 = Fn2612(m, c0, 20)
	a = m.M
	b = m.StepsLeft
	gK = x0
	goto f3
fK:
	m.StepsLeft = b - 1
	yb = Fn3324(m, aR, u+-40, 1)
	a = m.M
	b = m.StepsLeft
	if yb == 0 {
		goto e
	}
	yc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	my = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = yc + my
	yd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mz = (yd - my) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mz
	mA = mz
	goto fL
a9:
	*(*int64)(unsafe.Add(a, uint32(i))) = sv
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = sv
	w = u + -40
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if yo == 1015 {
		goto gg
	}
gh:
	if l5 != 0 {
		goto gi
	}
gj:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	yt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if yt != 1 {
		goto o
	}
	yu = *(*int32)(unsafe.Add(a, uint32(w)))
	yv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	yw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mC = 0
	m.StepsLeft = b - 1
	Fn2623(m, yu, yv, yw, mC)
	a = m.M
	b = m.StepsLeft
	bH = mC
x:
	if bH == 0 {
		goto e
	}
	goto v
fM:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	yg = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if yg != 1 {
		goto v
	}
	yh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	yi = *(*int32)(unsafe.Add(a, uint32(i)+32))
	yj = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	Fn2623(m, yh, yi, yj, 0)
	a = m.M
	b = m.StepsLeft
	goto e
gg:
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mB = *(*int32)(unsafe.Add(a, uint32(yp)+8))
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(mB)+33)))
	yr = yq & 65023
	*(*uint16)(unsafe.Add(a, uint32(mB)+33)) = uint16(yr)
	goto gh
gk:
	mH = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = mH
	yO = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yO
	bH = mH
	goto x
o:
	bH = 1
	goto x
gl:
	yx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if yx != 1 {
		goto bm
	}
	yy = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if yy == 1 {
		goto bm
	}
	yz = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = yA
	yB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = yB
bm:
	yC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if yC != 1 {
		goto bn
	}
	yD = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if yD == 1 {
		goto bn
	}
	yE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = yF
	yG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = yG
bn:
	yH = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if yH == 1 {
		goto o
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if c2 == 1030 {
		goto gm
	}
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if yM&1 == 0 {
		goto gn
	}
	if 0|base.B2i32(base.B2i32(c2 == 1027)|base.B2i32(c2 == 1023) == 0) != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto gk
gi:
	ys = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 3 < uint32((ys-1014)&65535) {
		goto gl
	}
	goto gj
gm:
	yI = *(*int32)(unsafe.Add(a, uint32(i)))
	yJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mD = *(*int32)(unsafe.Add(a, uint32(yJ)+8))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(mD)+5)))
	if yK&1 == 0 {
		goto gp
	}
gq:
	mE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if mE == 536870925 {
		goto gr
	}
	if mE != 536871040 {
		goto o
	}
	mF = 173
gs:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = mF
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yI
	mG = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = mG
	bH = mG
	goto x
gp:
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(mD)+33)))
	if yL&64 == 0 {
		goto o
	}
	goto gq
gr:
	mF = 172
	goto gs
bo:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	yN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yN
	goto o
gn:
	switch c2 - 1023 {
	case 0, 4:
	default:
		goto bo
	}
	bH = 1
	goto x
fO:
	mL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mK - mL
	yV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mM = (yV + mL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mM
	mO = bC + mM<<5
	goto fP
a5:
	ze = 1027
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ze)
	sw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sw
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = sw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	zg = zf & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(zg)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = j7<<32 | j7 + 4294967296
	mZ = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+86)) = uint16(mZ)
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = mZ
	m0 = l0 + 640
	aV = l0 + 624
	m1 = l0 + 628
	ba = l0 + 948
	q = e7
	H = e7
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if m2 != 0 {
		goto gt
	}
	m5 = 0
	m.StepsLeft = b - 1
	zh = Fn3324(m, ba, f+79, m5)
	a = m.M
	b = m.StepsLeft
	if zh == m5 {
		goto c
	}
	zi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	m6 = 1
	m7 = zi + m6
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = m7
	zj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	m8 = (zj - m6) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = m8
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+79)))
	m9 = zk
	c6 = m7
	gQ = m8
gu:
	switch m9&255 - 9 {
	case 0:
		goto gv
	default:
	case 5:
		hO = c6
		o4 = gQ
		goto bp
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sy = *(*int64)(unsafe.Add(a, uint32(aU+(z6<<5+32)&96)))
	nu = 0
	m.StepsLeft = b - 1
	ar = Fn2701(m, l0, l1, nu, f+86, d, f+36, f+80)
	a = m.M
	b = m.StepsLeft
	if ar == nu {
		goto c
	}
	bn = base.I32_wrap_i64(sy)
	aX = *(*int32)(unsafe.Add(a, uint32(f)+36))
	switch aX {
	case 0:
		goto gw
	case 1:
		goto gx
	case 2:
		goto gy
	default:
	}
	oD = 0
	Dt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(aV+Dt<<5))))
	if Du == 12 {
		dE = oD
		goto J
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if hD == 0 {
		dE = oD
		goto J
	}
	if 1 < uint32(aX-3) {
		goto gz
	}
	bN = 0
	Dv = m.G0
	j = Dv - 128
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bN
	*(*uint8)(unsafe.Add(a, uint32(j)+124)) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(j)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 25954156
	Dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Dw
	hE = j + 36
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hE
	if aX == 4 {
		goto gA
	}
	m.StepsLeft = b - 1
	Dy = Fn1158(m, j+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if Dy == 0 {
		bq = bN
		goto z
	}
gB:
	Dz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	DA = Fn3185(m, Dz+240, j+12, hD)
	a = m.M
	b = m.StepsLeft
	if DA == 0 {
		bq = bN
		goto z
	}
	oE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	if oE == dD {
		bq = 536871024
		goto z
	}
	oF = oE - dD
	DB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	oG = DB + 240
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	DC = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if DC == 1 {
		goto gC
	}
	m.StepsLeft = b - 1
	DE = Fn3179(m, oG, oH, oI+dD<<1, oF)
	a = m.M
	b = m.StepsLeft
	oJ = DE
gD:
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = DF
	bq = oJ
z:
	DG = *(*int32)(unsafe.Add(a, uint32(j)+116))
	switch DG - 1 {
	case 0:
		goto gE
	case 1:
		goto gF
	default:
	}
K:
	m.G0 = j + 128
	if bq == 0 {
		goto c
	}
	dE = bq
J:
	oN = aX - 3
	if uint32(oN) < 8 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	m.StepsLeft = b - 1
	y9 = Fn2612(m, c4, 32)
	a = m.M
	b = m.StepsLeft
	gP = y9
	goto fy
c:
	y = 0
	goto f
gH:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	Et = m.G0
	dK = Et - 16
	m.G0 = dK
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = n9
	*(*int32)(unsafe.Add(a, uint32(dK))) = hl
	m.StepsLeft = b - 1
	Eu = Fn10873(m, 8584077, dK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Eu
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	Er = m.G0
	dJ = Er - 16
	m.G0 = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = nQ
	*(*int32)(unsafe.Add(a, uint32(dJ))) = g9
	m.StepsLeft = b - 1
	Es = Fn10873(m, 8584077, dJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Es
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	Eq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Ml = int64(*(*uint32)(unsafe.Add(a, uint32(aU+Eq<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(Ml)
	y = d
	goto f
bq:
	y = 0
	goto f
br:
	if o8&255 == 14 {
		goto gK
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 195, 192, base.I32_wrap_i64(j7), 1040)
	a = m.M
	b = m.StepsLeft
	goto bq
gL:
	m.StepsLeft = b - 1
	Eo = Fn3324(m, ba, f+48, 2)
	a = m.M
	b = m.StepsLeft
	if Eo == 0 {
		goto bq
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	o8 = Ep
	goto br
gt:
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+(m3+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(m4)
	m9 = m4
	c6 = m2
	gQ = m3
	goto gu
gM:
	if l5 == 0 {
		q = Z
		H = aa
		goto y
	}
	El = int32(*(*uint8)(unsafe.Add(a, uint32(f)+79)))
	if El != 9 {
		q = Z
		H = aa
		goto y
	}
	Em = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if Em == 1 {
		q = Z
		H = aa
		goto y
	}
	En = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Mk = *(*int64)(unsafe.Add(a, uint32(aU+En<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(Mk)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	q = Z
	H = aa
	goto y
bp:
	if hO == 0 {
		goto gL
	}
	o5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hO - o5
	o6 = (o4 + o5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = o6
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+o6<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(o7)
	o8 = o7
	goto br
h:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if oW != 0 {
		goto gN
	}
	oZ = f + 48
	m.StepsLeft = b - 1
	Eh = Fn3324(m, ba, oZ, 2)
	a = m.M
	b = m.StepsLeft
	if Eh == 0 {
		goto c
	}
	o0 = oZ
gO:
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(o0))))
	if Ei == 3 {
		goto gM
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	o1 = 1
	o2 = Ej + o1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o2
	Ek = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	o3 = (Ek - o1) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = o3
	hO = o2
	o4 = o3
	goto bp
gv:
	if c6 != 0 {
		goto gP
	}
	nd = f + 48
	ne = 0
	m.StepsLeft = b - 1
	zl = Fn3324(m, ba, nd, ne)
	a = m.M
	b = m.StepsLeft
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if zl == ne {
		gS = nf
		goto bs
	}
	ng = nd
	gR = nf
gQ:
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(ng))))
	if zm == 9 {
		gS = gR
		goto bs
	}
	nh = 1
	ni = gR + nh
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ni
	zn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (zn - nh) & 3
	gS = ni
bs:
	zo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L0 = int64(*(*uint32)(unsafe.Add(a, uint32(aU+zo<<5))))
	if gS != 0 {
		goto gR
	}
	m.StepsLeft = b - 1
	zq = Fn3324(m, ba, f+48, 1)
	a = m.M
	b = m.StepsLeft
	if zq == 0 {
		goto c
	}
	zr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	nj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = zr + nj
	zs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nk = (zs - nj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nk
	nl = nk
gS:
	sx = *(*int64)(unsafe.Add(a, uint32(m1+(nl<<5+32)&96)))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l0
	r = f + 48
	m.StepsLeft = b - 1
	aW = Fn2650(m, l0, bI, l1, 1, r, bI)
	a = m.M
	b = m.StepsLeft
	if aW == bI {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = sx
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = sx
	gT = f + 24
	zt = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if zt == 1015 {
		goto gT
	}
gU:
	if l5 != 0 {
		goto gV
	}
gW:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	zy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if zy != 1 {
		goto p
	}
	zz = *(*int32)(unsafe.Add(a, uint32(r)))
	zA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	zB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	nn = 0
	m.StepsLeft = b - 1
	Fn2623(m, zz, zA, zB, nn)
	a = m.M
	b = m.StepsLeft
	c8 = nn
L:
	if c8 == 0 {
		goto c
	}
	zU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = zU | 2
	nt = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	zV = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	if uint32(zV) <= 19 {
		goto gX
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto bt
	}
	gU = *(*int32)(unsafe.Add(a, uint32(da)+4))
	gV = (0-gU)&7 + gU
	gW = gV + 20
	zX = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if base.B2i32(uint32(zX) < uint32(gW))|base.B2i32(uint32(gW) < uint32(gU)) != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = gW
	if gV != 0 {
		aq = gV
		goto bu
	}
bt:
	m.StepsLeft = b - 1
	zY = Fn2611(m, c9, 20)
	a = m.M
	b = m.StepsLeft
	gX = zY
gY:
	if gX != 0 {
		aq = gX
		goto bu
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	z0 = 1
	*(*uint8)(unsafe.Add(a, uint32(zZ)+73)) = uint8(z0)
	goto c
gP:
	na = 1
	nb = c6 - na
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nb
	nc = (gQ + na) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nc
	ng = aV + nc<<5
	gR = nb
	goto gQ
gR:
	zp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nl = zp
	goto gS
gT:
	zu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nm = *(*int32)(unsafe.Add(a, uint32(zu)+8))
	zv = int32(*(*uint16)(unsafe.Add(a, uint32(nm)+33)))
	zw = zv & 65023
	*(*uint16)(unsafe.Add(a, uint32(nm)+33)) = uint16(zw)
	goto gU
bv:
	ns = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = ns
	zT = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zT
	c8 = ns
	goto L
p:
	c8 = 1
	goto L
gZ:
	zC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if zC != 1 {
		goto bw
	}
	zD = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if zD == 1 {
		goto bw
	}
	zE = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zE
	zF = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = zF
	zG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = zG
bw:
	zH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if zH != 1 {
		goto bx
	}
	zI = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if zI == 1 {
		goto bx
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = zJ
	zK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = zK
	zL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = zL
bx:
	zM = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if zM == 1 {
		goto p
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if c7 == 1030 {
		goto g0
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	if zR&1 == 0 {
		goto g1
	}
	if 1|base.B2i32(base.B2i32(c7 == 1027)|base.B2i32(c7 == 1023) == 0) != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto bv
gV:
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if 3 < uint32((zx-1014)&65535) {
		goto gZ
	}
	goto gW
g0:
	zN = *(*int32)(unsafe.Add(a, uint32(gT)))
	zO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	no = *(*int32)(unsafe.Add(a, uint32(zO)+8))
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(no)+5)))
	if zP&1 == 0 {
		goto g2
	}
g3:
	np = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if np == 536870925 {
		goto g4
	}
	if np != 536871040 {
		goto p
	}
	nq = 173
g5:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = nq
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zN
	nr = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = nr
	c8 = nr
	goto L
g2:
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(no)+33)))
	if zQ&64 == 0 {
		goto p
	}
	goto g3
g4:
	nq = 172
	goto g5
by:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	zS = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zS
	goto p
g1:
	switch c7 - 1023 {
	case 0, 4:
	default:
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	goto bv
bu:
	z1 = 1097
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(z1)
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	z3 = z2 & 248
	*(*uint8)(unsafe.Add(a, uint32(aq)+2)) = uint8(z3)
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = base.I64_extend_i32_u(nt)<<32 | L0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nt
	z4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(z4))) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq + 12
	z5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z5 + 1
	Z = q
	aa = H
	goto h
gX:
	m.StepsLeft = b - 1
	zW = Fn2612(m, c9, 20)
	a = m.M
	b = m.StepsLeft
	gX = zW
	goto gY
bz:
	Eb = 1006
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Eb)
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	Ed = Ec & 248
	*(*uint8)(unsafe.Add(a, uint32(Y)+2)) = uint8(Ed)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = base.I64_extend_i32_u(n5)<<32 | Mb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n5
	Ee = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(Ee))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y + 12
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Ef + 1
	Z = q
	aa = H
	goto h
gy:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n7 = n6 << 5
	ds = aV + n7
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if uint32((dt-17)&255) <= 1 {
		goto g6
	}
	oc = 255
	od = (dt&oc - 25) & oc
	if uint32(od) <= 81 {
		goto g7
	}
	oe = 0
g8:
	of = dt
	og = n7
	bp = oe
g9:
	Ci = *(*int32)(unsafe.Add(a, uint32(og+aU)))
	m.StepsLeft = b - 1
	Cj = Fn2679(m, l0, bp, Ci, l1, of&255)
	a = m.M
	b = m.StepsLeft
	oh = 0
	if base.B2i32(Cj == oh)|base.B2i32(bp == oh) != 0 {
		goto c
	}
	Ck = m.G0
	av = Ck - 32
	m.G0 = av
	Cl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Mc = *(*int64)(unsafe.Add(a, uint32(l0+Cl<<5+628)))
	if bp == 536870925 {
		goto ha
	}
hb:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Cn = *(*int32)(unsafe.Add(a, uint32(dv)+32))
	if uint32(Cn) <= 23 {
		goto hc
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if dw == 0 {
		goto bA
	}
	hn = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	ho = (0-hn)&7 + hn
	hp = ho + 24
	Cp = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if base.B2i32(uint32(Cp) < uint32(hp))|base.B2i32(uint32(hp) < uint32(hn)) != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = hp
	if ho != 0 {
		aw = ho
		goto bB
	}
bA:
	m.StepsLeft = b - 1
	Cq = Fn2611(m, dv, 24)
	a = m.M
	b = m.StepsLeft
	hq = Cq
hd:
	if hq != 0 {
		aw = hq
		goto bB
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Cs = 1
	*(*uint8)(unsafe.Add(a, uint32(Cr)+73)) = uint8(Cs)
	X = 0
bC:
	m.G0 = av + 32
	if X == 0 {
		goto c
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ok != 0 {
		goto he
	}
	on = f + 48
	oo = 0
	m.StepsLeft = b - 1
	CK = Fn3324(m, ba, on, oo)
	a = m.M
	b = m.StepsLeft
	if CK == oo {
		goto bD
	}
	op = on
hf:
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	if CL == 110 {
		goto bD
	}
	CM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	oq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = CM + oq
	CN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (CN - oq) & 3
bD:
	if H != 0 {
		goto bE
	}
	if l5 == 0 {
		goto hg
	}
	CO = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if CO == 1 {
		goto bE
	}
	CP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Me = *(*int64)(unsafe.Add(a, uint32(aU+CP<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 188
	*(*uint32)(unsafe.Add(a, uint32(l5)+8)) = uint32(Me)
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
bE:
	or = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if or == 1030 {
		goto hh
	}
	ov = or
hi:
	if ov&65535 != 1015 {
		goto bF
	}
	CV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ow = *(*int32)(unsafe.Add(a, uint32(CV)+8))
	CW = int32(*(*uint16)(unsafe.Add(a, uint32(ow)+33)))
	CX = CW & 65023
	*(*uint16)(unsafe.Add(a, uint32(ow)+33)) = uint16(CX)
bF:
	dy = 0
	m.StepsLeft = b - 1
	a0 = Fn2650(m, l0, dy, l1, 1, dy, dy)
	a = m.M
	b = m.StepsLeft
	if a0 == dy {
		goto c
	}
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if CY != 1030 {
		goto q
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if CZ&1 != 0 {
		goto q
	}
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if ox != 1099 {
		goto hj
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if C2 != 0 {
		goto q
	}
bG:
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+2)))
	C4 = C3 | 2
	*(*uint8)(unsafe.Add(a, uint32(a0)+2)) = uint8(C4)
q:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	C5 = *(*int32)(unsafe.Add(a, uint32(dz)+32))
	if uint32(C5) <= 23 {
		goto hk
	}
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if dA == 0 {
		goto bH
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	hu = (0-ht)&7 + ht
	hv = hu + 24
	C7 = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if base.B2i32(uint32(C7) < uint32(hv))|base.B2i32(uint32(hv) < uint32(ht)) != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = hv
	if hu != 0 {
		C = hu
		goto bI
	}
bH:
	m.StepsLeft = b - 1
	C8 = Fn2611(m, dz, 24)
	a = m.M
	b = m.StepsLeft
	hw = C8
hl:
	if hw != 0 {
		C = hw
		goto bI
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Da = 1
	*(*uint8)(unsafe.Add(a, uint32(C9)+73)) = uint8(Da)
	y = 0
	goto f
gx:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nO = nN << 5
	dk = aV + nO
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if uint32((dl-17)&255) <= 1 {
		goto hm
	}
	nT = 255
	nU = (dl&nT - 25) & nT
	if uint32(nU) <= 81 {
		goto hn
	}
	nV = 0
ho:
	nW = dl
	nX = nO
	bo = nV
hp:
	Br = *(*int32)(unsafe.Add(a, uint32(nX+aU)))
	m.StepsLeft = b - 1
	Bs = Fn2679(m, l0, bo, Br, l1, nW&255)
	a = m.M
	b = m.StepsLeft
	nY = 0
	if base.B2i32(Bs == nY)|base.B2i32(bo == nY) != 0 {
		goto c
	}
	Bt = m.G0
	at = Bt - 32
	m.G0 = at
	Bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L9 = *(*int64)(unsafe.Add(a, uint32(l0+Bu<<5+628)))
	if bo == 536870925 {
		goto hq
	}
hr:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Bw = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if uint32(Bw) <= 23 {
		goto hs
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if do == 0 {
		goto bJ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(do)+4))
	hc = (0-hb)&7 + hb
	hd = hc + 24
	By = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if base.B2i32(uint32(By) < uint32(hd))|base.B2i32(uint32(hd) < uint32(hb)) != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = hd
	if hc != 0 {
		au = hc
		goto bK
	}
bJ:
	m.StepsLeft = b - 1
	Bz = Fn2611(m, dn, 24)
	a = m.M
	b = m.StepsLeft
	he = Bz
ht:
	if he != 0 {
		au = he
		goto bK
	}
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	BB = 1
	*(*uint8)(unsafe.Add(a, uint32(BA)+73)) = uint8(BB)
	aY = 0
bL:
	m.G0 = at + 32
	if aY == 0 {
		goto c
	}
	if l5 == 0 {
		goto i
	}
	BS = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if BS == 1 {
		goto i
	}
	BT = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if BT == 1015 {
		goto hu
	}
hv:
	BX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n2 = *(*int32)(unsafe.Add(a, uint32(BX)+8))
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(n2)+5)))
	if BY&1 == 0 {
		goto hw
	}
hx:
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if B0 != 1030 {
		goto i
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if n3 != 536871040 {
		goto hy
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if B2 == 1 {
		goto i
	}
	n4 = 173
hz:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = n4
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
i:
	B3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B3 | 2
	n5 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Mb = int64(*(*uint32)(unsafe.Add(a, uint32(ar)+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	B4 = *(*int32)(unsafe.Add(a, uint32(dq)+32))
	if uint32(B4) <= 23 {
		goto hA
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr == 0 {
		goto bM
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	hi = (0-hh)&7 + hh
	hj = hi + 24
	B6 = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if base.B2i32(uint32(B6) < uint32(hj))|base.B2i32(uint32(hj) < uint32(hh)) != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = hj
	if hi != 0 {
		Y = hi
		goto bz
	}
bM:
	m.StepsLeft = b - 1
	B7 = Fn2611(m, dq, 24)
	a = m.M
	b = m.StepsLeft
	hk = B7
hB:
	if hk != 0 {
		Y = hk
		goto bz
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	B9 = 1
	*(*uint8)(unsafe.Add(a, uint32(B8)+73)) = uint8(B9)
	y = 0
	goto f
gw:
	z7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if z7 != 0 {
		goto hC
	}
	m.StepsLeft = b - 1
	z9 = Fn3324(m, ba, f+48, 1)
	a = m.M
	b = m.StepsLeft
	if z9 == 0 {
		goto c
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	nv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Aa + nv
	Ab = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nw = (Ab - nv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nw
	nx = nw
hD:
	sz = *(*int64)(unsafe.Add(a, uint32(m1+(nx<<5+32)&96)))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l0
	m.StepsLeft = b - 1
	n = Fn2650(m, l0, bJ, l1, 1, f+48, bJ)
	a = m.M
	b = m.StepsLeft
	if n == bJ {
		goto c
	}
	Ac = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if Ac != 1148 {
		goto bN
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if Ad&1 != 0 {
		goto bN
	}
	if l5 == 0 {
		goto hE
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if Ai != 1 {
		goto bO
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if Aj == 1 {
		goto bO
	}
	L6 = *(*int64)(unsafe.Add(a, uint32(f)+68))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = L6
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
bO:
	Ak = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if Ak != 1 {
		goto A
	}
	Al = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if Al == 1 {
		goto A
	}
	L7 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = L7
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
A:
	AN = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if AN == 536871281 {
		goto hF
	}
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if nI != 1099 {
		goto hG
	}
	AY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if AY != 0 {
		goto M
	}
bP:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	A0 = AZ | 2
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(A0)
M:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	A1 = *(*int32)(unsafe.Add(a, uint32(de)+32))
	if uint32(A1) <= 27 {
		goto hH
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df == 0 {
		goto bQ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	g4 = (0-g3)&7 + g3
	g5 = g4 + 28
	A3 = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if base.B2i32(uint32(A3) < uint32(g5))|base.B2i32(uint32(g5) < uint32(g3)) != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = g5
	if g4 != 0 {
		s = g4
		goto bR
	}
bQ:
	m.StepsLeft = b - 1
	A4 = Fn2611(m, de, 28)
	a = m.M
	b = m.StepsLeft
	g6 = A4
hI:
	if g6 != 0 {
		s = g6
		goto bR
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	A6 = 1
	*(*uint8)(unsafe.Add(a, uint32(A5)+73)) = uint8(A6)
	y = 0
	goto f
hC:
	z8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nx = z8
	goto hD
bN:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = sz
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = sz
	gY = f + 8
	x = f + 48
	Am = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if Am == 1015 {
		goto hJ
	}
hK:
	if l5 != 0 {
		goto hL
	}
hM:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	Ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Ar != 1 {
		goto r
	}
	As = *(*int32)(unsafe.Add(a, uint32(x)))
	At = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	nA = 0
	m.StepsLeft = b - 1
	Fn2623(m, As, At, Au, nA)
	a = m.M
	b = m.StepsLeft
	bK = nA
B:
	if bK == 0 {
		goto c
	}
	goto A
hE:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0
	Ae = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if Ae != 1 {
		goto A
	}
	Af = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Ag = *(*int32)(unsafe.Add(a, uint32(f)+56))
	Ah = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ny = 0
	m.StepsLeft = b - 1
	Fn2623(m, Af, Ag, Ah, ny)
	a = m.M
	b = m.StepsLeft
	y = ny
	goto f
hJ:
	An = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nz = *(*int32)(unsafe.Add(a, uint32(An)+8))
	Ao = int32(*(*uint16)(unsafe.Add(a, uint32(nz)+33)))
	Ap = Ao & 65023
	*(*uint16)(unsafe.Add(a, uint32(nz)+33)) = uint16(Ap)
	goto hK
hN:
	nF = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = nF
	AM = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = AM
	bK = nF
	goto B
r:
	bK = 1
	goto B
hO:
	Av = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if Av != 1 {
		goto bS
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if Aw == 1 {
		goto bS
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = Ax
	Ay = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = Az
bS:
	AA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if AA != 1 {
		goto bT
	}
	AB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if AB == 1 {
		goto bT
	}
	AC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = AC
	AD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = AD
	AE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = AE
bT:
	AF = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if AF == 1 {
		goto r
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if db == 1030 {
		goto hP
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if AK&1 == 0 {
		goto hQ
	}
	if 0|base.B2i32(base.B2i32(db == 1027)|base.B2i32(db == 1023) == 0) != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto hN
hL:
	Aq = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 3 < uint32((Aq-1014)&65535) {
		goto hO
	}
	goto hM
hP:
	AG = *(*int32)(unsafe.Add(a, uint32(gY)))
	AH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nB = *(*int32)(unsafe.Add(a, uint32(AH)+8))
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+5)))
	if AI&1 == 0 {
		goto hR
	}
hS:
	nC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if nC == 536870925 {
		goto hT
	}
	if nC != 536871040 {
		goto r
	}
	nD = 173
hU:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = nD
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = AG
	nE = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = nE
	bK = nE
	goto B
hR:
	AJ = int32(*(*uint16)(unsafe.Add(a, uint32(nB)+33)))
	if AJ&64 == 0 {
		goto r
	}
	goto hS
hT:
	nD = 172
	goto hU
bU:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	AL = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = AL
	goto r
hQ:
	switch db - 1023 {
	case 0, 4:
	default:
		goto bU
	}
	bK = 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dh
	Bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = di
	Bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Bi + 1
	Z = dj
	aa = H
	goto h
bV:
	Be = 1098
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(Be)
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 0
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	Bg = Bf & 248
	*(*uint8)(unsafe.Add(a, uint32(as)+2)) = uint8(Bg)
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = sy&4294967295 | base.I64_extend_i32_u(nH)<<32
	dg = as
	dh = nH
	di = as + 12
	dj = 1
	goto C
hF:
	if q == 0 {
		goto bW
	}
	if l5 == 0 {
		goto hV
	}
	AO = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if AO == 1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 216
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
bW:
	AP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = AP | 2
	nH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	AQ = *(*int32)(unsafe.Add(a, uint32(dc)+32))
	if uint32(AQ) <= 19 {
		goto hW
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if dd == 0 {
		goto bX
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	g0 = (0-gZ)&7 + gZ
	g1 = g0 + 20
	AS = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	if base.B2i32(uint32(AS) < uint32(g1))|base.B2i32(uint32(g1) < uint32(gZ)) != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = g1
	if g0 != 0 {
		as = g0
		goto bV
	}
bX:
	m.StepsLeft = b - 1
	AT = Fn2611(m, dc, 20)
	a = m.M
	b = m.StepsLeft
	g2 = AT
hX:
	if g2 != 0 {
		as = g2
		goto bV
	}
	AU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	AV = 1
	*(*uint8)(unsafe.Add(a, uint32(AU)+73)) = uint8(AV)
	y = 0
	goto f
hV:
	nG = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, bn, 216, nG)
	a = m.M
	b = m.StepsLeft
	y = nG
	goto f
hW:
	m.StepsLeft = b - 1
	AR = Fn2612(m, dc, 20)
	a = m.M
	b = m.StepsLeft
	g2 = AR
	goto hX
hG:
	if nI != 1047 {
		goto M
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+69)))
	if AW&24 != 0 {
		goto bP
	}
	AX = *(*int32)(unsafe.Add(a, uint32(nJ)+60))
	if AX == 0 {
		goto bP
	}
	goto M
bR:
	L8 = int64(*(*uint32)(unsafe.Add(a, uint32(ar)+4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A7 = 1005
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(A7)
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = nK
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = nK
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	A9 = A8 & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(A9)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = L8 | base.I64_extend_i32_u(g7)<<32
	g8 = s + 12
	Ba = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	nL = Ba - 1023
	if 22 < uint32(nL) {
		goto bY
	}
	nM = int32(1) << (uint(nL) % 32)
	if nM&7907328 != 0 {
		dg = s
		dh = g7
		di = g8
		dj = q
		goto C
	}
	if nM&17 == 0 {
		goto bY
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if Bb&2 == 0 {
		dg = s
		dh = g7
		di = g8
		dj = q
		goto C
	}
bY:
	Bc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Bc | 2
	Bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dg = s
	dh = Bd
	di = g8
	dj = q
	goto C
hH:
	m.StepsLeft = b - 1
	A2 = Fn2612(m, de, 28)
	a = m.M
	b = m.StepsLeft
	g6 = A2
	goto hI
hm:
	Bj = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	Bk = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if dm&-268435456 == 268435456 {
		goto hY
	}
	ha = dm & -268238848
	if ha != 537001984 {
		goto hZ
	}
	bL = 2
D:
	if bL != Bk-Bj {
		goto h0
	}
	nR = dl
h1:
	nS = nN << 5
	Bp = *(*int32)(unsafe.Add(a, uint32(m0+nS)))
	nW = nR
	nX = nS
	bo = Bp
	goto hp
hY:
	g9 = dm & 268435455
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+276))
	if uint32(nQ) <= uint32(g9) {
		goto gJ
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(nP)+272))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl+g9<<2)))
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+4))
	bL = Bn
	goto D
h2:
	bL = 3
	goto D
hZ:
	if ha == 536936448 {
		bL = 1
		goto D
	}
	if ha != 536870912 {
		goto h2
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(dm&65535*12)+uint32(_consts[2])))
	bL = Bo
	goto D
h0:
	nR = 126
	goto h1
hn:
	Bq = *(*int32)(unsafe.Add(a, uint32(nU<<2)+uint32(_consts[3])))
	nV = Bq
	goto ho
hq:
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bv = *(*int32)(unsafe.Add(a, uint32(nZ)+168))
	*(*int32)(unsafe.Add(a, uint32(nZ)+168)) = Bv + 1
	goto hr
bK:
	BC = 1030
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(BC)
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(au)+20)) = uint8(hf)
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = hf
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = L9
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	BE = BD & 248
	*(*uint8)(unsafe.Add(a, uint32(au)+2)) = uint8(BE)
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = hf
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = 0
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if BF != 0 {
		goto bZ
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n0 = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	BG = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(BG)+4)))
	if BH&7 != 0 {
		goto b0
	}
	BI = *(*int32)(unsafe.Add(a, uint32(dp)+96))
	if n0 != BI {
		goto b0
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+460))
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+32))
	if BL == 0 {
		goto bZ
	}
b0:
	BM = *(*int32)(unsafe.Add(a, uint32(n0)+24))
	BN = *(*int32)(unsafe.Add(a, uint32(dp)+160))
	BO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	BQ = *(*int32)(unsafe.Add(a, uint32(at)+24))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = BQ
	Ma = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(at))) = Ma
	hg = 0
	m.StepsLeft = b - 1
	BR = Fn3150(m, BP, BO, bo, hg, BN, BM, at)
	a = m.M
	b = m.StepsLeft
	if BR == hg {
		aY = hg
		goto bL
	}
bZ:
	aY = au
	goto bL
hs:
	m.StepsLeft = b - 1
	Bx = Fn2612(m, dn, 24)
	a = m.M
	b = m.StepsLeft
	he = Bx
	goto ht
hu:
	BU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n1 = *(*int32)(unsafe.Add(a, uint32(BU)+8))
	BV = int32(*(*uint16)(unsafe.Add(a, uint32(n1)+33)))
	BW = BV & 65023
	*(*uint16)(unsafe.Add(a, uint32(n1)+33)) = uint16(BW)
	goto hv
hw:
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(n2)+33)))
	if BZ&64 == 0 {
		goto i
	}
	goto hx
hy:
	if n3 != 536870925 {
		goto i
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if B1 == 1 {
		goto i
	}
	n4 = 172
	goto hz
hA:
	m.StepsLeft = b - 1
	B5 = Fn2612(m, dq, 24)
	a = m.M
	b = m.StepsLeft
	hk = B5
	goto hB
g6:
	Ca = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	Cb = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	if du&-268435456 == 268435456 {
		goto h3
	}
	hm = du & -268238848
	if hm != 537001984 {
		goto h4
	}
	bM = 2
E:
	if bM != Cb-Ca {
		goto h5
	}
	oa = dt
h6:
	ob = n6 << 5
	Cg = *(*int32)(unsafe.Add(a, uint32(m0+ob)))
	of = oa
	og = ob
	bp = Cg
	goto g9
h3:
	hl = du & 268435455
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+276))
	if uint32(n9) <= uint32(hl) {
		goto gI
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(n8)+272))
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc+hl<<2)))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+4))
	bM = Ce
	goto E
h7:
	bM = 3
	goto E
h4:
	if hm == 536936448 {
		bM = 1
		goto E
	}
	if hm != 536870912 {
		goto h7
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(du&65535*12)+uint32(_consts[2])))
	bM = Cf
	goto E
h5:
	oa = 126
	goto h6
g7:
	Ch = *(*int32)(unsafe.Add(a, uint32(od<<2)+uint32(_consts[3])))
	oe = Ch
	goto g8
ha:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Cm = *(*int32)(unsafe.Add(a, uint32(oi)+168))
	*(*int32)(unsafe.Add(a, uint32(oi)+168)) = Cm + 1
	goto hb
bB:
	Ct = 1030
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(Ct)
	hr = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+20)) = uint8(hr)
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = hr
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = Mc
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	Cv = Cu & 248
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(Cv)
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = hr
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = 0
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Cw != 0 {
		goto b1
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oj = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	Cx = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(Cx)+4)))
	if Cy&7 != 0 {
		goto b2
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(dx)+96))
	if oj != Cz {
		goto b2
	}
	CA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+460))
	CC = *(*int32)(unsafe.Add(a, uint32(CB)+32))
	if CC == 0 {
		goto b1
	}
b2:
	CD = *(*int32)(unsafe.Add(a, uint32(oj)+24))
	CE = *(*int32)(unsafe.Add(a, uint32(dx)+160))
	CF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	CG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	CH = *(*int32)(unsafe.Add(a, uint32(av)+24))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = CH
	Md = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(av))) = Md
	hs = 0
	m.StepsLeft = b - 1
	CI = Fn3150(m, CG, CF, bp, hs, CE, CD, av)
	a = m.M
	b = m.StepsLeft
	if CI == hs {
		X = hs
		goto bC
	}
b1:
	X = aw
	goto bC
hc:
	m.StepsLeft = b - 1
	Co = Fn2612(m, dv, 24)
	a = m.M
	b = m.StepsLeft
	hq = Co
	goto hd
he:
	ol = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ok - ol
	CJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	om = (CJ + ol) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = om
	op = aV + om<<5
	goto hf
hg:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, 0, 1)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto f
hh:
	os = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if os == 536871040 {
		goto h8
	}
	if os != 536870925 {
		goto bF
	}
	ot = 8432773
h9:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ot
	ou = 16
	CQ = 0
	CR = m.G0
	aZ = CR - ou
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = f + ou
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bn
	*(*uint8)(unsafe.Add(a, uint32(aZ)+8)) = uint8(CQ)
	m.StepsLeft = b - 1
	CS = Fn2739(m, l0, aZ+4, 171, aZ+12)
	a = m.M
	b = m.StepsLeft
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if 3 <= uint32(CT) {
		goto ia
	}
	m.G0 = aZ + 16
	if CS == 0 {
		goto c
	}
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	ov = CU
	goto hi
h8:
	ot = 8482065
	goto h9
ia:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	if ox != 1047 {
		goto q
	}
	oy = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(oy)+69)))
	if C0&24 != 0 {
		goto bG
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(oy)+60))
	if C1 == 0 {
		goto bG
	}
	goto q
bI:
	Mf = int64(*(*uint32)(unsafe.Add(a, uint32(X)+4)))
	Mg = int64(*(*uint32)(unsafe.Add(a, uint32(a0)+8)))
	Db = 1148
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(Db)
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	Dd = Dc & 248
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(Dd)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = Mf | Mg<<32
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	De = *(*int32)(unsafe.Add(a, uint32(dB)+32))
	if uint32(De) <= 27 {
		goto ib
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == 0 {
		goto b3
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	hy = (0-hx)&7 + hx
	hz = hy + 28
	Dg = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if base.B2i32(uint32(Dg) < uint32(hz))|base.B2i32(uint32(hz) < uint32(hx)) != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = hz
	if hy != 0 {
		D = hy
		goto b4
	}
b3:
	m.StepsLeft = b - 1
	Dh = Fn2611(m, dB, 28)
	a = m.M
	b = m.StepsLeft
	hA = Dh
ic:
	if hA != 0 {
		D = hA
		goto b4
	}
	Di = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Dj = 1
	*(*uint8)(unsafe.Add(a, uint32(Di)+73)) = uint8(Dj)
	y = 0
	goto f
hk:
	m.StepsLeft = b - 1
	C6 = Fn2612(m, dz, 24)
	a = m.M
	b = m.StepsLeft
	hw = C6
	goto hl
b4:
	Mh = int64(*(*uint32)(unsafe.Add(a, uint32(ar)+4)))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	Dk = 1005
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(Dk)
	oz = 0
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = oz
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = oz
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	Dm = Dl & 248
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(Dm)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = Mh | base.I64_extend_i32_u(hB)<<32
	Dn = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	oA = Dn - 1023
	if 22 < uint32(oA) {
		goto b5
	}
	oB = int32(1) << (uint(oA) % 32)
	if oB&7907328 != 0 {
		hC = hB
		goto b6
	}
	if oB&17 == 0 {
		goto b5
	}
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(C)+28)))
	if Do&2 == 0 {
		hC = hB
		goto b6
	}
b5:
	Dp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Dp | 2
	Dq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hC = Dq
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hC
	Dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D + 12
	oC = 1
	Ds = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Ds + oC
	Z = q
	aa = oC
	goto h
ib:
	m.StepsLeft = b - 1
	Df = Fn2612(m, dB, 28)
	a = m.M
	b = m.StepsLeft
	hA = Df
	goto ic
gz:
	dE = hD
	goto J
gA:
	m.StepsLeft = b - 1
	Dx = Fn1158(m, j+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if Dx != 0 {
		goto gB
	}
	bq = bN
	goto z
gC:
	m.StepsLeft = b - 1
	DD = Fn3173(m, oG, oH, dD+oI, oF)
	a = m.M
	b = m.StepsLeft
	oJ = DD
	goto gD
b7:
	m.StepsLeft = b - 1
	Fn1062(m, oM)
	a = m.M
	b = m.StepsLeft
	goto K
gF:
	oL = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if oL == hE {
		goto K
	}
	oM = oL
	goto b7
gE:
	oK = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if oK != hE {
		oM = oK
		goto b7
	}
	goto K
b8:
	if ay == 0 {
		goto c
	}
	oQ = aX - 3
	if 8 <= uint32(oQ) {
		goto gH
	}
	DS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	oR = 2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = DS | oR
	DT = *(*int32)(unsafe.Add(a, uint32(oQ<<(uint(oR)%32))+uint32(_consts[4])))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if oS != 1099 {
		goto id
	}
	DW = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if DW != 0 {
		goto N
	}
b9:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	DY = DX | 2
	*(*uint8)(unsafe.Add(a, uint32(ay)+2)) = uint8(DY)
N:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	DZ = *(*int32)(unsafe.Add(a, uint32(dH)+32))
	if uint32(DZ) <= 27 {
		goto ie
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if dI == 0 {
		goto ca
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	hL = (0-hK)&7 + hK
	hM = hL + 28
	D1 = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if base.B2i32(uint32(D1) < uint32(hM))|base.B2i32(uint32(hM) < uint32(hK)) != 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = hM
	if hL != 0 {
		I = hL
		goto cb
	}
ca:
	m.StepsLeft = b - 1
	D2 = Fn2611(m, dH, 28)
	a = m.M
	b = m.StepsLeft
	hN = D2
ig:
	if hN != 0 {
		I = hN
		goto cb
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	D4 = 1
	*(*uint8)(unsafe.Add(a, uint32(D3)+73)) = uint8(D4)
	y = 0
	goto f
gG:
	DH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Mi = *(*int64)(unsafe.Add(a, uint32(l0+DH<<5+628)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	DI = *(*int32)(unsafe.Add(a, uint32(dF)+32))
	if uint32(DI) <= 27 {
		goto ih
	}
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if dG == 0 {
		goto cc
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	hG = (0-hF)&7 + hF
	hH = hG + 28
	DK = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if base.B2i32(uint32(DK) < uint32(hH))|base.B2i32(uint32(hH) < uint32(hF)) != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = hH
	if hG != 0 {
		ax = hG
		goto cd
	}
cc:
	m.StepsLeft = b - 1
	DL = Fn2611(m, dF, 28)
	a = m.M
	b = m.StepsLeft
	hI = DL
ii:
	if hI != 0 {
		ax = hI
		goto cd
	}
	DM = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	DN = 1
	*(*uint8)(unsafe.Add(a, uint32(DM)+73)) = uint8(DN)
	ay = 0
	goto b8
cd:
	DO = 1047
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(DO)
	oO = base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272)) >> (uint(base.I64_extend_i32_u(oN<<3)) % 64)))
	*(*uint8)(unsafe.Add(a, uint32(ax)+24)) = uint8(oO)
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = hJ
	*(*int64)(unsafe.Add(a, uint32(ax)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+4)) = Mi
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	DQ = DP & 248
	*(*uint8)(unsafe.Add(a, uint32(ax)+2)) = uint8(DQ)
	oP = base.B2i32(aX == 6) | base.B2i32(aX == 8)
	m.StepsLeft = b - 1
	DR = Fn2683(m, l0, ax, bn, hJ, oP, dE, oO&255, oP, base.B2i32(uint32(aX-7) < 2), hJ)
	a = m.M
	b = m.StepsLeft
	ay = DR
	goto b8
ih:
	m.StepsLeft = b - 1
	DJ = Fn2612(m, dF, 28)
	a = m.M
	b = m.StepsLeft
	hI = DJ
	goto ii
id:
	if oS != 1047 {
		goto N
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(oT)+69)))
	if DU&24 != 0 {
		goto b9
	}
	DV = *(*int32)(unsafe.Add(a, uint32(oT)+60))
	if DV == 0 {
		goto b9
	}
	goto N
cb:
	Mj = int64(*(*uint32)(unsafe.Add(a, uint32(ar)+4)))
	oU = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	D5 = 1005
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(D5)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = DT
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ar
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = oV
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	D7 = D6 & 248
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(D7)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = Mj | base.I64_extend_i32_u(oU)<<32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oU
	D8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(D8))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I + 12
	D9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D9 + 1
	if l5 == oV {
		Z = q
		aa = H
		goto h
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if Ea == 1 {
		Z = q
		aa = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	Z = q
	aa = H
	goto h
ie:
	m.StepsLeft = b - 1
	D0 = Fn2612(m, dH, 28)
	a = m.M
	b = m.StepsLeft
	hN = D0
	goto ig
gN:
	oX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oW - oX
	Eg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oY = (Eg + oX) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = oY
	o0 = aV + oY<<5
	goto gO
fq:
	Ew = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(Ew+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(o9)
	pc = o9
	goto fr
fs:
	pd = 16
	EB = m.G0
	hP = EB - pd
	m.G0 = hP
	az = bO - 948
	pe = *(*int32)(unsafe.Add(a, uint32(az)+756))
	if pe != 0 {
		goto ij
	}
	ph = hP + 15
	m.StepsLeft = b - 1
	ED = Fn3324(m, bO, ph, 1)
	a = m.M
	b = m.StepsLeft
	if ED == 0 {
		goto ce
	}
	pi = ph
ik:
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(pi))))
	if EE == pd {
		goto ce
	}
	EF = *(*int32)(unsafe.Add(a, uint32(az)+756))
	pj = 1
	*(*int32)(unsafe.Add(a, uint32(az)+756)) = EF + pj
	EG = *(*int32)(unsafe.Add(a, uint32(az)+752))
	*(*int32)(unsafe.Add(a, uint32(az)+752)) = (EG - pj) & 3
ce:
	m.G0 = hP + 16
	dL = 0
	pk = c + 176
	bb = bO - 948
	EH = *(*int32)(unsafe.Add(a, uint32(bb)+756))
	if EH != 0 {
		goto il
	}
	m.StepsLeft = b - 1
	EK = Fn3324(m, bO, pk, dL)
	a = m.M
	b = m.StepsLeft
	if EK != 0 {
		goto im
	}
	pm = 0
in:
	pn = pm
io:
	if pn == 0 {
		e = dL
		goto a
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if EN != 109 {
		goto ip
	}
	EP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Mm = *(*int64)(unsafe.Add(a, uint32(l0+EP<<5+628)))
	po = l0 + 920
	dM = 16
	dN = *(*int32)(unsafe.Add(a, uint32(po)+4))
	EQ = *(*int32)(unsafe.Add(a, uint32(dN)+32))
	if uint32(EQ) < uint32(dM) {
		goto iq
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if dO == 0 {
		goto cf
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	hS = (0-hR)&7 + hR
	hT = hS + dM
	ES = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if base.B2i32(uint32(ES) < uint32(hT))|base.B2i32(uint32(hT) < uint32(hR)) != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = hT
	if hS != 0 {
		aA = hS
		goto cg
	}
cf:
	m.StepsLeft = b - 1
	ET = Fn2611(m, dN, dM)
	a = m.M
	b = m.StepsLeft
	hU = ET
ir:
	if hU != 0 {
		aA = hU
		goto cg
	}
	EU = *(*int32)(unsafe.Add(a, uint32(po)))
	EV = 1
	*(*uint8)(unsafe.Add(a, uint32(EU)+73)) = uint8(EV)
	aA = 0
cg:
	if aA == 0 {
		e = dL
		goto a
	}
	EW = 1044
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(EW)
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = Mm
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	EY = EX & 248
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(EY)
	e = aA
	goto a
ij:
	pf = 1
	*(*int32)(unsafe.Add(a, uint32(az)+756)) = pe - pf
	EC = *(*int32)(unsafe.Add(a, uint32(az)+752))
	pg = (EC + pf) & 3
	*(*int32)(unsafe.Add(a, uint32(az)+752)) = pg
	pi = az + pg<<5 + 624
	goto ik
il:
	EI = *(*int32)(unsafe.Add(a, uint32(bb)+752))
	pl = 1
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb+(EI+pl)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(pk))) = uint8(EJ)
	pn = pl
	goto io
im:
	EL = *(*int32)(unsafe.Add(a, uint32(bb)+756))
	hQ = 1
	*(*int32)(unsafe.Add(a, uint32(bb)+756)) = EL + hQ
	EM = *(*int32)(unsafe.Add(a, uint32(bb)+752))
	*(*int32)(unsafe.Add(a, uint32(bb)+752)) = (EM - hQ) & 3
	pm = hQ
	goto in
ip:
	EO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = EO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+48, 1)
	a = m.M
	b = m.StepsLeft
	e = dL
	goto a
iq:
	m.StepsLeft = b - 1
	ER = Fn2612(m, dN, dM)
	a = m.M
	b = m.StepsLeft
	hU = ER
	goto ir
ft:
	pr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pq - pr
	E0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ps = (E0 + pr) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ps
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ps<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+15)) = uint8(pt)
	pu = pt
	goto fv
fu:
	hV = 0
	goto a3
fw:
	hV = 1
	goto a3
a2:
	Ff = 1038
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(Ff)
	pC = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(pC)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = E8
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = pC
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = Mn
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	Fh = Fg & 248
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(Fh)
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Fi = *(*int32)(unsafe.Add(a, uint32(dT)+32))
	if uint32(Fi) <= 31 {
		goto is
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU == 0 {
		goto ch
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	h1 = (0-h0)&7 + h0
	h2 = h1 + 32
	Fk = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if base.B2i32(uint32(Fk) < uint32(h2))|base.B2i32(uint32(h2) < uint32(h0)) != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = h2
	if h1 != 0 {
		k = h1
		goto ci
	}
ch:
	m.StepsLeft = b - 1
	Fl = Fn2611(m, dT, 32)
	a = m.M
	b = m.StepsLeft
	h3 = Fl
it:
	if h3 != 0 {
		k = h3
		goto ci
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Fn = 1
	*(*uint8)(unsafe.Add(a, uint32(Fm)+73)) = uint8(Fn)
	bc = 0
	goto k
fo:
	m.StepsLeft = b - 1
	Fa = Fn2612(m, dR, 24)
	a = m.M
	b = m.StepsLeft
	hZ = Fa
	goto fp
ci:
	Fo = 1037
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Fo)
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	Fq = Fp & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(Fq)
	sA = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = sA
	pD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(pD) < uint32(base.I32_wrap_i64(sA)) {
		goto iu
	}
iv:
	Fr = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Fr
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 0
	Fs = m.G0
	bR = Fs - 16
	m.G0 = bR
	m.StepsLeft = b - 1
	dV = Fn2649(m, l0, ab, l1, 1, ab, ab)
	a = m.M
	b = m.StepsLeft
	if dV == ab {
		dW = ab
		goto O
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Ft
	Fu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(Fu))) = dV
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dV + 12
	Fv = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Fv + 1
	pE = l0 + 948
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if pF != 0 {
		goto ix
	}
	m.StepsLeft = b - 1
	Fx = Fn3324(m, pE, bR+15, 1)
	a = m.M
	b = m.StepsLeft
	if Fx == 0 {
		dW = ab
		goto O
	}
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+15)))
	pJ = Fy
iy:
	if pJ&255 != 14 {
		goto iz
	}
	m.StepsLeft = b - 1
	Fz = Fn3326(m, pE, 96, dQ+15)
	a = m.M
	b = m.StepsLeft
	dW = Fz
O:
	m.G0 = bR + 16
	if dW == 0 {
		bc = ab
		goto k
	}
	m.StepsLeft = b - 1
	FA = Fn11115(m, py, 948)
	a = m.M
	b = m.StepsLeft
	if FA == 0 {
		bc = ab
		goto k
	}
	FB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pK = FB << 5
	sB = *(*int64)(unsafe.Add(a, uint32(pz+pK)))
	FC = *(*int32)(unsafe.Add(a, uint32(pK+pB)))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	FD = *(*int32)(unsafe.Add(a, uint32(dX)+32))
	if uint32(FD) <= 23 {
		goto iA
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	if dY == 0 {
		goto cj
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	h5 = (0-h4)&7 + h4
	h6 = h5 + 24
	FF = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	if base.B2i32(uint32(FF) < uint32(h6))|base.B2i32(uint32(h6) < uint32(h4)) != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = h6
	if h5 != 0 {
		ac = h5
		goto ck
	}
cj:
	m.StepsLeft = b - 1
	FG = Fn2611(m, dX, 24)
	a = m.M
	b = m.StepsLeft
	h7 = FG
iB:
	if h7 != 0 {
		ac = h7
		goto ck
	}
	FH = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	FI = 1
	*(*uint8)(unsafe.Add(a, uint32(FH)+73)) = uint8(FI)
	bc = ab
	goto k
is:
	m.StepsLeft = b - 1
	Fj = Fn2612(m, dT, 32)
	a = m.M
	b = m.StepsLeft
	h3 = Fj
	goto it
iu:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = pD
	goto iv
iC:
	bc = k
	goto k
ix:
	pG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pF - pG
	Fw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pH = (Fw + pG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = pH
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+pH<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+15)) = uint8(pI)
	pJ = pI
	goto iy
iz:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 288, 0)
	a = m.M
	b = m.StepsLeft
	dW = ab
	goto O
ck:
	FJ = 1038
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(FJ)
	pL = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+20)) = uint8(pL)
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = FC
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = pL
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = sB
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	FL = FK & 248
	*(*uint8)(unsafe.Add(a, uint32(ac)+2)) = uint8(FL)
	Mo = int64(uint64(sB) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(Mo)
	FM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(FM))) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ac + 12
	FN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = FN + 1
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+15)))
	if FO == 22 {
		goto iw
	}
	goto iC
iA:
	m.StepsLeft = b - 1
	FE = Fn2612(m, dX, 24)
	a = m.M
	b = m.StepsLeft
	h7 = FE
	goto iB
fm:
	m.StepsLeft = b - 1
	FT = Fn2612(m, d0, dZ)
	a = m.M
	b = m.StepsLeft
	ib = FT
	goto fn
fj:
	m.StepsLeft = b - 1
	F4 = Fn2612(m, d3, d2)
	a = m.M
	b = m.StepsLeft
	ig = F4
	goto fk
fl:
	e = 0
	goto a
u:
	qs = l0 + 624
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qu = qt << 5
	eg = qs + qu
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if uint32((eh-17)&255) <= 1 {
		goto iD
	}
	m.StepsLeft = b - 1
	GS = Fn3364(m, eh&255)
	a = m.M
	b = m.StepsLeft
	qz = eh
	qA = qu
	iy = GS
iE:
	GT = *(*int32)(unsafe.Add(a, uint32(l0+qA+628)))
	m.StepsLeft = b - 1
	GU = Fn2679(m, l0, iy, GT, l1, qz&255)
	a = m.M
	b = m.StepsLeft
	if GU != 0 {
		goto iF
	}
	b1 = 0
iG:
	if b1 == 0 {
		goto iH
	}
	GV = m.G0
	aC = GV - 32
	m.G0 = aC
	GW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Mr = *(*int64)(unsafe.Add(a, uint32(l0+GW<<5+628)))
	if b1 == 536870925 {
		goto iI
	}
iJ:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	GY = *(*int32)(unsafe.Add(a, uint32(ej)+32))
	if uint32(GY) <= 23 {
		goto iK
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if ek == 0 {
		goto cl
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	iA = (0-iz)&7 + iz
	iB = iA + 24
	G1 = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	if base.B2i32(uint32(G1) < uint32(iB))|base.B2i32(uint32(iB) < uint32(iz)) != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = iB
	if iA != 0 {
		aD = iA
		goto cm
	}
cl:
	m.StepsLeft = b - 1
	G2 = Fn2611(m, ej, 24)
	a = m.M
	b = m.StepsLeft
	iC = G2
iL:
	if iC != 0 {
		aD = iC
		goto cm
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	G4 = 1
	*(*uint8)(unsafe.Add(a, uint32(G3)+73)) = uint8(G4)
	iF = 0
cn:
	m.G0 = aC + 32
	e = iF
	goto a
eP:
	if uint32((ag-73)&255) < 6 {
		goto u
	}
	if uint32(ag) <= 125 {
		goto iM
	}
	pU = 8573029
iN:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = pU
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+32, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
iM:
	Gc = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[0])))
	pU = Gc
	goto iN
aK:
	p5 = 0
	p6 = c + 176
	bT = bS - 948
	p7 = *(*int32)(unsafe.Add(a, uint32(bT)+756))
	if p7 != 0 {
		goto iO
	}
	m.StepsLeft = b - 1
	Gp = Fn3324(m, bS, p6, p5)
	a = m.M
	b = m.StepsLeft
	p9 = Gp
iP:
	if p9 == 0 {
		e = p5
		goto a
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	qa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Gq + qa
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (qb - qa) & 3
	E = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(pV)+8))
	be = *(*int32)(unsafe.Add(a, uint32(E)+532))
	L = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(be) < uint32(L) {
		goto iQ
	}
	m.StepsLeft = b - 1
	Fn10874(m, be, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iR:
	m.StepsLeft = b - 1
	Fn10874(m, d5, ij)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	if uint32(ij) <= uint32(d5) {
		goto iR
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	Gh = *(*int32)(unsafe.Add(a, uint32(p0+d5<<2)))
	if uint32(Gh) <= uint32(pX) {
		goto iS
	}
	p1 = 0
iT:
	p2 = p1
	p3 = 1
	goto eR
iS:
	Gi = *(*int32)(unsafe.Add(a, uint32(p0+pZ<<2)))
	p1 = base.B2i32(uint32(pX) < uint32(Gi))
	goto iT
eS:
	p4 = 0
	m.StepsLeft = b - 1
	Fn11114(m, bS, 134, p4, 1)
	a = m.M
	b = m.StepsLeft
	e = p4
	goto a
iO:
	ik = 1
	*(*int32)(unsafe.Add(a, uint32(bT)+756)) = p7 - ik
	Gn = *(*int32)(unsafe.Add(a, uint32(bT)+752))
	p8 = (Gn + ik) & 3
	*(*int32)(unsafe.Add(a, uint32(bT)+752)) = p8
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(bT+p8<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(p6))) = uint8(Go)
	p9 = ik
	goto iP
co:
	qg = ih + qb<<5
	bf = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+532))
	N = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bg) < uint32(N) {
		goto iU
	}
	m.StepsLeft = b - 1
	Fn10874(m, bg, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iV:
	m.StepsLeft = b - 1
	Fn10874(m, d9, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iW:
	m.StepsLeft = b - 1
	Fn10874(m, d6, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	m.StepsLeft = b - 1
	Fn10874(m, bW, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iY:
	m.StepsLeft = b - 1
	Fn10874(m, bV, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	bU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Gr = *(*int32)(unsafe.Add(a, uint32(bU+be<<2)))
	if uint32(Gr) <= uint32(bd) {
		goto iZ
	}
	d7 = 0
i0:
	qc = L - 2
	if uint32(qc) <= uint32(d7) {
		goto i1
	}
	d8 = d7
	il = qc
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qd = 1
	qe = int32(uint32(il-d8)>>(uint(qd)%32)) + d8
	d9 = qe + qd
	if uint32(L) <= uint32(d9) {
		goto iV
	}
	im = *(*int32)(unsafe.Add(a, uint32(bU+d9<<2)))
	Gv = base.B2i32(uint32(bd) < uint32(im))
	if uint32(bd) < uint32(im) {
		goto i3
	}
	in = il
i4:
	if uint32(bd) < uint32(im) {
		goto i5
	}
	ea = d9
i6:
	if uint32(ea) < uint32(in) {
		d8 = ea
		il = in
		goto i2
	}
	io = ea
i7:
	*(*int32)(unsafe.Add(a, uint32(E)+532)) = io
	ip = io
cp:
	qf = ip
	goto co
iZ:
	bV = be + 1
	if uint32(L) <= uint32(bV) {
		goto iY
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(bU+bV<<2)))
	if uint32(bd) < uint32(Gs) {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(E)+532)) = bV
	bW = be + 2
	if uint32(L) <= uint32(bW) {
		goto iX
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(bU+bW<<2)))
	if uint32(bd) < uint32(Gt) {
		ip = bV
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(E)+532)) = bW
	d6 = be + 3
	if uint32(L) <= uint32(d6) {
		goto iW
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(bU+d6<<2)))
	if uint32(bd) < uint32(Gu) {
		ip = bW
		goto cp
	}
	d7 = d6
	goto i0
i8:
	qf = be
	goto co
i1:
	io = d7
	goto i7
i3:
	in = qe
	goto i4
i5:
	ea = d8
	goto i6
cq:
	if qf != qk {
		goto u
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	ql = GB
	goto eT
i9:
	m.StepsLeft = b - 1
	Fn10874(m, ee, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	m.StepsLeft = b - 1
	Fn10874(m, eb, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jb:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	m.StepsLeft = b - 1
	Fn10874(m, bY, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Gw = *(*int32)(unsafe.Add(a, uint32(bX+bg<<2)))
	if uint32(Gw) <= uint32(bf) {
		goto jd
	}
	ec = 0
je:
	qh = N - 2
	if uint32(qh) <= uint32(ec) {
		goto jf
	}
	ed = ec
	iq = qh
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = 1
	qj = int32(uint32(iq-ed)>>(uint(qi)%32)) + ed
	ee = qj + qi
	if uint32(N) <= uint32(ee) {
		goto i9
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bX+ee<<2)))
	GA = base.B2i32(uint32(bf) < uint32(ir))
	if uint32(bf) < uint32(ir) {
		goto jh
	}
	is = iq
ji:
	if uint32(bf) < uint32(ir) {
		goto jj
	}
	ef = ee
jk:
	if uint32(ef) < uint32(is) {
		ed = ef
		iq = is
		goto jg
	}
	it = ef
jl:
	*(*int32)(unsafe.Add(a, uint32(E)+532)) = it
	iu = it
cr:
	qk = iu
	goto cq
jd:
	bY = bg + 1
	if uint32(N) <= uint32(bY) {
		goto jc
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(bX+bY<<2)))
	if uint32(bf) < uint32(Gx) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(E)+532)) = bY
	bZ = bg + 2
	if uint32(N) <= uint32(bZ) {
		goto jb
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(bX+bZ<<2)))
	if uint32(bf) < uint32(Gy) {
		iu = bY
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(E)+532)) = bZ
	eb = bg + 3
	if uint32(N) <= uint32(eb) {
		goto ja
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(bX+eb<<2)))
	if uint32(bf) < uint32(Gz) {
		iu = bZ
		goto cr
	}
	ec = eb
	goto je
jm:
	qk = bg
	goto cq
jf:
	it = ec
	goto jl
jh:
	is = qj
	goto ji
jj:
	ef = ed
	goto jk
eU:
	qn = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = qm - qn
	GF = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	qo = (GF + qn) & 3
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = qo
	qq = aB + qo<<5 + 624
	goto eV
jn:
	m.StepsLeft = b - 1
	Fn10874(m, iw, qw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iD:
	GL = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	GM = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	if ei&-268435456 == 268435456 {
		goto jo
	}
	ix = ei & -268238848
	if ix != 537001984 {
		goto jp
	}
	b0 = 2
F:
	if b0 != GM-GL {
		goto jq
	}
	qx = eh
jr:
	qy = qt << 5
	GR = *(*int32)(unsafe.Add(a, uint32(qs+qy)+16))
	qz = qx
	qA = qy
	iy = GR
	goto iE
jo:
	iw = ei & 268435455
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+276))
	if uint32(qw) <= uint32(iw) {
		goto jn
	}
	GN = *(*int32)(unsafe.Add(a, uint32(qv)+272))
	GO = *(*int32)(unsafe.Add(a, uint32(GN+iw<<2)))
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+4))
	b0 = GP
	goto F
js:
	b0 = 3
	goto F
jp:
	if ix == 536936448 {
		b0 = 1
		goto F
	}
	if ix != 536870912 {
		goto js
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(ei&65535*12)+uint32(_consts[2])))
	b0 = GQ
	goto F
jq:
	qx = 126
	goto jr
iF:
	b1 = iy
	goto iG
iH:
	e = 0
	goto a
iI:
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	GX = *(*int32)(unsafe.Add(a, uint32(qB)+168))
	*(*int32)(unsafe.Add(a, uint32(qB)+168)) = GX + 1
	goto iJ
cm:
	G5 = 1030
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(G5)
	iD = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+20)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = iD
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = Mr
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	G7 = G6 & 248
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(G7)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = iD
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = 0
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if G8 != 0 {
		goto cs
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qC = *(*int32)(unsafe.Add(a, uint32(el)+20))
	G9 = *(*int32)(unsafe.Add(a, uint32(el)+8))
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(G9)+4)))
	if Ha&7 != 0 {
		goto ct
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(el)+96))
	if qC != Hb {
		goto ct
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+460))
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+32))
	if He == 0 {
		goto cs
	}
ct:
	Hf = *(*int32)(unsafe.Add(a, uint32(qC)+24))
	Hg = *(*int32)(unsafe.Add(a, uint32(el)+160))
	Hh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Hi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Hj = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = Hj
	Ms = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(aC))) = Ms
	iE = 0
	m.StepsLeft = b - 1
	Hk = Fn3150(m, Hi, Hh, b1, iE, Hg, Hf, aC)
	a = m.M
	b = m.StepsLeft
	if Hk == iE {
		iF = iE
		goto cn
	}
cs:
	iF = aD
	goto cn
iK:
	m.StepsLeft = b - 1
	GZ = Fn2612(m, ej, 24)
	a = m.M
	b = m.StepsLeft
	iC = GZ
	goto iL
jt:
	e = bu
	goto a
ju:
	H4 = m.G0
	ez = H4 - 16
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = qT
	*(*int32)(unsafe.Add(a, uint32(ez))) = iP
	m.StepsLeft = b - 1
	H5 = Fn10873(m, 8584077, ez)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = H5
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bi) < uint32(qJ) {
		goto jv
	}
	H2 = m.G0
	ey = H2 - 16
	m.G0 = ey
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = qJ
	*(*int32)(unsafe.Add(a, uint32(ey))) = bi
	m.StepsLeft = b - 1
	H3 = Fn10873(m, 8584077, ey)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = H3
	base.Wasm_trap_unreachable()
	for {
	}
jw:
	m.StepsLeft = b - 1
	Fn10874(m, ep, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	m.StepsLeft = b - 1
	Fn10874(m, em, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jy:
	m.StepsLeft = b - 1
	Fn10874(m, b4, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	m.StepsLeft = b - 1
	Fn10874(m, b3, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	b2 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Ho = *(*int32)(unsafe.Add(a, uint32(b2+bh<<2)))
	if uint32(Ho) <= uint32(aE) {
		goto jA
	}
	en = 0
jB:
	qG = O - 2
	if uint32(qG) <= uint32(en) {
		goto jC
	}
	eo = en
	iG = qG
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qH = 1
	qI = int32(uint32(iG-eo)>>(uint(qH)%32)) + eo
	ep = qI + qH
	if uint32(O) <= uint32(ep) {
		goto jw
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b2+ep<<2)))
	Hs = base.B2i32(uint32(aE) < uint32(iH))
	if uint32(aE) < uint32(iH) {
		goto jE
	}
	iI = iG
jF:
	if uint32(aE) < uint32(iH) {
		goto jG
	}
	eq = ep
jH:
	if uint32(eq) < uint32(iI) {
		eo = eq
		iG = iI
		goto jD
	}
	iJ = eq
jI:
	*(*int32)(unsafe.Add(a, uint32(br)+532)) = iJ
	iK = iJ
cv:
	bi = iK
	goto cu
jA:
	b3 = bh + 1
	if uint32(O) <= uint32(b3) {
		goto jz
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(b2+b3<<2)))
	if uint32(aE) < uint32(Hp) {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(br)+532)) = b3
	b4 = bh + 2
	if uint32(O) <= uint32(b4) {
		goto jy
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(b2+b4<<2)))
	if uint32(aE) < uint32(Hq) {
		iK = b3
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(br)+532)) = b4
	em = bh + 3
	if uint32(O) <= uint32(em) {
		goto jx
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(b2+em<<2)))
	if uint32(aE) < uint32(Hr) {
		iK = b4
		goto cv
	}
	en = em
	goto jB
jJ:
	bi = bh
	goto cu
jC:
	iJ = en
	goto jI
jE:
	iI = qI
	goto jF
jG:
	eq = eo
	goto jH
jv:
	Ht = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	Hu = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	qK = *(*int32)(unsafe.Add(a, uint32(Hu+bi<<2)))
	m.StepsLeft = b - 1
	iL = Fn3281(m, l0+24, bi, aE, qK, aE-qK, l0+1040)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto jK
	}
	qO = 1073741823
	if uint32(iL-qO) < 3221225472 {
		iM = qO
		goto cw
	}
	qP = 1073741823
	Hv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+52))
	qQ = Hw + iL
	if uint32(qP) <= uint32(qQ) {
		goto jL
	}
	qR = qQ
jM:
	iM = qR
cw:
	Hx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Hx == 0 {
		goto jN
	}
jO:
	qS = 0
	HC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	HD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	HE = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	HF = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	m.StepsLeft = b - 1
	er = Fn3179(m, HC+240, HD, HE, HF)
	a = m.M
	b = m.StepsLeft
	if er == qS {
		bu = qS
		goto l
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if er&-268435456 == 268435456 {
		goto jP
	}
	bt = iO
jQ:
	es = *(*int32)(unsafe.Add(a, uint32(bt)+204))
	if 268435456 <= uint32(es) {
		goto jR
	}
	a1 = bt + 200
	HL = *(*int32)(unsafe.Add(a, uint32(bt)+208))
	if HL == es {
		goto jS
	}
	q3 = es
jT:
	iZ = q3 + 1
	*(*int32)(unsafe.Add(a, uint32(bt)+204)) = iZ
	if iZ != 0 {
		goto jU
	}
	q4 = 0
	HN = m.G0
	ev = HN - 16
	m.G0 = ev
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = q4
	*(*int32)(unsafe.Add(a, uint32(ev))) = q4
	m.StepsLeft = b - 1
	HO = Fn10873(m, 8584077, ev)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = HO
	base.Wasm_trap_unreachable()
	for {
	}
jK:
	qL = 1073741823
	qM = iL + 1
	if uint32(qL) <= uint32(qM) {
		goto jV
	}
	qN = qM
jW:
	iM = qN
	goto cw
jV:
	qN = qL
	goto jW
jL:
	qR = qP
	goto jM
l:
	m.G0 = o + 48
	goto jt
jN:
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+37)) = uint16(bs)
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bi + Ht
	*(*uint8)(unsafe.Add(a, uint32(o)+39)) = uint8(bs)
	*(*uint16)(unsafe.Add(a, uint32(o)+29)) = uint16(bs)
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = iM
	*(*uint8)(unsafe.Add(a, uint32(o)+31)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = qF
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = qF + Hn<<(uint(iN)%32)
	Hy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Hz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+92))
	Mt = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Mu
	m.StepsLeft = b - 1
	HB = Fn3873(m, Hy, HA, l0+24, o+40, qE, o+16, o+8)
	a = m.M
	b = m.StepsLeft
	if HB == bs {
		bu = bs
		goto l
	}
	goto jO
jP:
	iP = er & 268435455
	qT = *(*int32)(unsafe.Add(a, uint32(iO)+276))
	if uint32(qT) <= uint32(iP) {
		goto ju
	}
	HG = *(*int32)(unsafe.Add(a, uint32(iO)+272))
	qU = *(*int32)(unsafe.Add(a, uint32(HG+iP<<2)))
	HH = *(*int32)(unsafe.Add(a, uint32(qU)+8))
	*(*int32)(unsafe.Add(a, uint32(qU)+8)) = HH | 6
	HI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = HI
	goto jQ
jR:
	HJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	HK = 1
	*(*uint8)(unsafe.Add(a, uint32(HJ)+74)) = uint8(HK)
	bu = 0
	goto l
jU:
	HR = *(*int32)(unsafe.Add(a, uint32(a1)))
	q5 = HR + iZ<<3
	*(*int32)(unsafe.Add(a, uint32(q5-4))) = qE
	*(*int32)(unsafe.Add(a, uint32(q5-8))) = er
	HS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Mx = *(*int64)(unsafe.Add(a, uint32(l0+HS<<5+628)))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	HT = *(*int32)(unsafe.Add(a, uint32(ew)+32))
	if uint32(HT) <= 19 {
		goto jX
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if ex == 0 {
		goto cx
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	i1 = (0-i0)&7 + i0
	i2 = i1 + 20
	HV = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if base.B2i32(uint32(HV) < uint32(i2))|base.B2i32(uint32(i2) < uint32(i0)) != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = i2
	if i1 != 0 {
		a2 = i1
		goto cy
	}
cx:
	m.StepsLeft = b - 1
	HW = Fn2611(m, ew, 20)
	a = m.M
	b = m.StepsLeft
	i3 = HW
jY:
	if i3 != 0 {
		a2 = i3
		goto cy
	}
	HX = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	HY = 1
	*(*uint8)(unsafe.Add(a, uint32(HX)+73)) = uint8(HY)
	bu = 0
	goto l
jZ:
	HP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	HQ = 1
	*(*uint8)(unsafe.Add(a, uint32(HP)+73)) = uint8(HQ)
	bu = 0
	goto l
jS:
	qV = 1
	et = *(*int32)(unsafe.Add(a, uint32(a1)))
	if et == 8 {
		goto j0
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if b5 == 0 {
		goto j1
	}
	if 134217727 < uint32(b5) {
		goto j2
	}
	iQ = 1
	qW = b5 << 4
	iR = b5
	iS = b5<<(uint(iQ)%32) | base.B2i32(7 < uint32(iQ<<(uint(0-base.I32_clz(qW-iQ))%32)-qW))
j3:
	m.StepsLeft = b - 1
	iT = Fn1061(m, iS<<3)
	a = m.M
	b = m.StepsLeft
	if iT == 0 {
		goto j4
	}
	if iR != 0 {
		goto j5
	}
j6:
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = iS
	*(*int32)(unsafe.Add(a, uint32(a1))) = iT
j7:
	eu = 1
P:
	if eu == 0 {
		goto jZ
	}
	HM = *(*int32)(unsafe.Add(a, uint32(bt)+204))
	q3 = HM
	goto jT
j0:
	m.StepsLeft = b - 1
	iW = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto j8
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if qZ != 0 {
		goto j9
	}
ka:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = qV
	*(*int32)(unsafe.Add(a, uint32(a1))) = iW
	goto j7
j1:
	iR = 0
	iS = qV
	goto j3
j2:
	eu = 0
	goto P
j4:
	eu = 0
	goto P
j5:
	iU = et
	iV = iT
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mv = *(*int64)(unsafe.Add(a, uint32(iU)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = Mv
	qX = 8
	qY = iU + qX
	if uint32(qY) < uint32(et+iR<<3) {
		iU = qY
		iV = iV + qX
		goto kb
	}
	goto j6
j8:
	eu = 0
	goto P
j9:
	q0 = 8
	iX = q0
	iY = iW
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mw = *(*int64)(unsafe.Add(a, uint32(iX)))
	*(*int64)(unsafe.Add(a, uint32(iY))) = Mw
	q1 = 8
	q2 = iX + q1
	if uint32(q2) < uint32(qZ<<3+q0) {
		iX = q2
		iY = iY + q1
		goto kc
	}
	goto ka
cy:
	HZ = 1041
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(HZ)
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = es
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = Mx
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+2)))
	H1 = H0 & 248
	*(*uint8)(unsafe.Add(a, uint32(a2)+2)) = uint8(H1)
	bu = a2
	goto l
jX:
	m.StepsLeft = b - 1
	HU = Fn2612(m, ew, 20)
	a = m.M
	b = m.StepsLeft
	i3 = HU
	goto jY
ff:
	m.StepsLeft = b - 1
	H9 = Fn2612(m, eB, eA)
	a = m.M
	b = m.StepsLeft
	i8 = H9
	goto fg
fh:
	e = 0
	goto a
fc:
	m.StepsLeft = b - 1
	Ik = Fn2612(m, eE, eD)
	a = m.M
	b = m.StepsLeft
	jc = Ik
	goto fd
fe:
	e = 0
	goto a
e9:
	m.StepsLeft = b - 1
	Iu = Fn2612(m, eH, eG)
	a = m.M
	b = m.StepsLeft
	jg = Iu
	goto fa
fb:
	e = 0
	goto a
e5:
	q9 = 536871021
	IF = m.G0
	aH = IF - 32
	m.G0 = aH
	IG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	MB = *(*int64)(unsafe.Add(a, uint32(l0+IG<<5+628)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	IH = *(*int32)(unsafe.Add(a, uint32(eJ)+32))
	if uint32(IH) <= 23 {
		goto kd
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto cz
	}
	ji = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	jj = (0-ji)&7 + ji
	jk = jj + 24
	IJ = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if base.B2i32(uint32(IJ) < uint32(jk))|base.B2i32(uint32(jk) < uint32(ji)) != 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = jk
	if jj != 0 {
		aI = jj
		goto cA
	}
cz:
	m.StepsLeft = b - 1
	IK = Fn2611(m, eJ, 24)
	a = m.M
	b = m.StepsLeft
	jl = IK
ke:
	if jl != 0 {
		aI = jl
		goto cA
	}
	IL = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	IM = 1
	*(*uint8)(unsafe.Add(a, uint32(IL)+73)) = uint8(IM)
	eM = 0
cB:
	m.G0 = aH + 32
	if eM == 0 {
		e = jh
		goto a
	}
	rb = eM
	goto e6
cA:
	IN = 1030
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(IN)
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+20)) = uint8(jm)
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = q9
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = jm
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = MB
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	IP = IO & 248
	*(*uint8)(unsafe.Add(a, uint32(aI)+2)) = uint8(IP)
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = jm
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = 0
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if IQ != 0 {
		goto cC
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ra = *(*int32)(unsafe.Add(a, uint32(eL)+20))
	IR = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(IR)+4)))
	if IS&7 != 0 {
		goto cD
	}
	IT = *(*int32)(unsafe.Add(a, uint32(eL)+96))
	if ra != IT {
		goto cD
	}
	IU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+460))
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+32))
	if IW == 0 {
		goto cC
	}
cD:
	IX = *(*int32)(unsafe.Add(a, uint32(ra)+24))
	IY = *(*int32)(unsafe.Add(a, uint32(eL)+160))
	IZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I1 = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = I1
	MC = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(aH))) = MC
	jn = 0
	m.StepsLeft = b - 1
	I2 = Fn3150(m, I0, IZ, q9, jn, IY, IX, aH)
	a = m.M
	b = m.StepsLeft
	if I2 == jn {
		eM = jn
		goto cB
	}
cC:
	eM = aI
	goto cB
kd:
	m.StepsLeft = b - 1
	II = Fn2612(m, eJ, 24)
	a = m.M
	b = m.StepsLeft
	jl = II
	goto ke
e7:
	m.StepsLeft = b - 1
	I5 = Fn2612(m, eO, eN)
	a = m.M
	b = m.StepsLeft
	jr = I5
	goto e8
e2:
	m.StepsLeft = b - 1
	Jf = Fn2612(m, eR, eQ)
	a = m.M
	b = m.StepsLeft
	jv = Jf
	goto e3
e4:
	e = 0
	goto a
eW:
	Jn = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Jn
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+112, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
eX:
	jw = 1
	*(*int32)(unsafe.Add(a, uint32(b6)+756)) = rg - jw
	Jo = *(*int32)(unsafe.Add(a, uint32(b6)+752))
	rh = (Jo + jw) & 3
	*(*int32)(unsafe.Add(a, uint32(b6)+752)) = rh
	Jp = int32(*(*uint8)(unsafe.Add(a, uint32(b6+rh<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(rf))) = uint8(Jp)
	ri = jw
	goto eY
aM:
	rm = c + 176
	b7 = a3 - 948
	rn = *(*int32)(unsafe.Add(a, uint32(b7)+756))
	if rn != 0 {
		goto kf
	}
	m.StepsLeft = b - 1
	Jw = Fn3324(m, a3, rm, 0)
	a = m.M
	b = m.StepsLeft
	rp = Jw
kg:
	if rp == 0 {
		e = aK
		goto a
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if jy != 16 {
		goto kh
	}
	rr = c + 176
	bk = a3 - 948
	Jy = *(*int32)(unsafe.Add(a, uint32(bk)+756))
	if Jy != 0 {
		goto ki
	}
	m.StepsLeft = b - 1
	JB = Fn3324(m, a3, rr, 0)
	a = m.M
	b = m.StepsLeft
	if JB != 0 {
		goto kj
	}
	rt = 0
kk:
	ru = rt
kl:
	if ru == 0 {
		e = aK
		goto a
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if rv != 109 {
		goto km
	}
	JL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	rE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = JL + rE
	JM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rF = (JM - rE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rF
	MF = *(*int64)(unsafe.Add(a, uint32(l0+rF<<5+628)))
	rG = l0 + 920
	eT = 16
	eU = *(*int32)(unsafe.Add(a, uint32(rG)+4))
	JN = *(*int32)(unsafe.Add(a, uint32(eU)+32))
	if uint32(JN) < uint32(eT) {
		goto kn
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if eV == 0 {
		goto cE
	}
	jB = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	jC = (0-jB)&7 + jB
	jD = jC + eT
	JP = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if base.B2i32(uint32(JP) < uint32(jD))|base.B2i32(uint32(jD) < uint32(jB)) != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = jD
	if jC != 0 {
		aM = jC
		goto cF
	}
cE:
	m.StepsLeft = b - 1
	JQ = Fn2611(m, eU, eT)
	a = m.M
	b = m.StepsLeft
	jE = JQ
ko:
	if jE != 0 {
		aM = jE
		goto cF
	}
	JR = *(*int32)(unsafe.Add(a, uint32(rG)))
	JS = 1
	*(*uint8)(unsafe.Add(a, uint32(JR)+73)) = uint8(JS)
	aM = 0
cF:
	if aM == 0 {
		e = aK
		goto a
	}
	JT = 1044
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(JT)
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+4)) = MF
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	JV = JU & 248
	*(*uint8)(unsafe.Add(a, uint32(aM)+2)) = uint8(JV)
	e = aM
	goto a
eZ:
	rk = 2
	if bj == 11 {
		goto kp
	}
	m.StepsLeft = b - 1
	Jt = Fn2719(m, l0, rk, l1)
	a = m.M
	b = m.StepsLeft
	rl = Jt
kq:
	if rl == 0 {
		e = aK
		goto a
	}
	goto aM
e0:
	Jr = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[0])))
	rj = Jr
	goto e1
kp:
	m.StepsLeft = b - 1
	Js = Fn2718(m, l0, rk, l1)
	a = m.M
	b = m.StepsLeft
	rl = Js
	goto kq
kf:
	jx = 1
	*(*int32)(unsafe.Add(a, uint32(b7)+756)) = rn - jx
	Ju = *(*int32)(unsafe.Add(a, uint32(b7)+752))
	ro = (Ju + jx) & 3
	*(*int32)(unsafe.Add(a, uint32(b7)+752)) = ro
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(b7+ro<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(rm))) = uint8(Jv)
	rp = jx
	goto kg
kh:
	if uint32(jy) <= 125 {
		goto kr
	}
	rq = 8573029
ks:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = rq
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8442937
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+80, 1)
	a = m.M
	b = m.StepsLeft
	e = aK
	goto a
kr:
	Jx = *(*int32)(unsafe.Add(a, uint32(jy<<2)+uint32(_consts[0])))
	rq = Jx
	goto ks
ki:
	Jz = *(*int32)(unsafe.Add(a, uint32(bk)+752))
	rs = 1
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(bk+(Jz+rs)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(rr))) = uint8(JA)
	ru = rs
	goto kl
kj:
	JC = *(*int32)(unsafe.Add(a, uint32(bk)+756))
	jz = 1
	*(*int32)(unsafe.Add(a, uint32(bk)+756)) = JC + jz
	JD = *(*int32)(unsafe.Add(a, uint32(bk)+752))
	*(*int32)(unsafe.Add(a, uint32(bk)+752)) = (JD - jz) & 3
	rt = jz
	goto kk
km:
	JE = m.G0
	jA = JE - 16
	m.G0 = jA
	aL = a3 - 948
	rw = *(*int32)(unsafe.Add(a, uint32(aL)+756))
	if rw != 0 {
		goto kt
	}
	rz = jA + 15
	m.StepsLeft = b - 1
	JG = Fn3324(m, a3, rz, 0)
	a = m.M
	b = m.StepsLeft
	if JG == 0 {
		goto cG
	}
	rA = rz
ku:
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(rA))))
	if JH == rv {
		goto cG
	}
	JI = *(*int32)(unsafe.Add(a, uint32(aL)+756))
	rB = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+756)) = JI + rB
	JJ = *(*int32)(unsafe.Add(a, uint32(aL)+752))
	*(*int32)(unsafe.Add(a, uint32(aL)+752)) = (JJ - rB) & 3
cG:
	m.G0 = jA + 16
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if uint32(rC) <= 125 {
		goto kv
	}
	rD = 8573029
kw:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = rD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8407902
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	e = aK
	goto a
kt:
	rx = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+756)) = rw - rx
	JF = *(*int32)(unsafe.Add(a, uint32(aL)+752))
	ry = (JF + rx) & 3
	*(*int32)(unsafe.Add(a, uint32(aL)+752)) = ry
	rA = aL + ry<<5 + 624
	goto ku
kv:
	JK = *(*int32)(unsafe.Add(a, uint32(rC<<2)+uint32(_consts[0])))
	rD = JK
	goto kw
kn:
	m.StepsLeft = b - 1
	JO = Fn2612(m, eU, eT)
	a = m.M
	b = m.StepsLeft
	jE = JO
	goto ko
c4:
	JW = *(*int32)(unsafe.Add(a, uint32(jF)+104))
	*(*int32)(unsafe.Add(a, uint32(jF)+104)) = JW - 1
	goto c5
U:
	sm = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, sm, 1)
	a = m.M
	b = m.StepsLeft
	h = sm
	goto b
c8:
	LA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	sl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = LA + sl
	LB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (LB - sl) & 3
	LC = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if LC != 1109 {
		h = l
		goto b
	}
	goto U
c6:
	rK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = rJ - rK
	J0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rL = (J0 + rK) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rL
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(rH+rL<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(rM)
	jH = rM
	goto c7
da:
	af = 0
	J6 = m.G0
	bl = J6 - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	rZ = Fn2649(m, l0, af, l1, 1, af, af)
	a = m.M
	b = m.StepsLeft
	if rZ == af {
		bm = af
		goto s
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if r0 != 0 {
		goto kx
	}
	m.StepsLeft = b - 1
	J8 = Fn3324(m, l0+948, bl+15, 2)
	a = m.M
	b = m.StepsLeft
	if J8 == 0 {
		bm = af
		goto s
	}
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+15)))
	r4 = J9
ky:
	if r4&255 != 12 {
		goto kz
	}
	Ka = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if Ka == 1109 {
		goto kA
	}
kB:
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	MI = *(*int64)(unsafe.Add(a, uint32(l0+Ke<<5+628)))
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Kf = *(*int32)(unsafe.Add(a, uint32(eW)+32))
	if uint32(Kf) <= 23 {
		goto kC
	}
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if eX == 0 {
		goto cH
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	jM = (0-jL)&7 + jL
	jN = jM + 24
	Kh = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if base.B2i32(uint32(Kh) < uint32(jN))|base.B2i32(uint32(jN) < uint32(jL)) != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = jN
	if jM != 0 {
		Q = jM
		goto cI
	}
cH:
	m.StepsLeft = b - 1
	Ki = Fn2611(m, eW, 24)
	a = m.M
	b = m.StepsLeft
	jO = Ki
kD:
	if jO != 0 {
		Q = jO
		goto cI
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Kk = 1
	*(*uint8)(unsafe.Add(a, uint32(Kj)+73)) = uint8(Kk)
	Q = 0
cI:
	if Q == 0 {
		bm = af
		goto s
	}
	MJ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	Kl = 1016
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(Kl)
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = rZ
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 0
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	Kn = Km & 248
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(Kn)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = MJ | MI&-4294967296
	bm = Q
s:
	m.G0 = bl + 16
	if bm != 0 {
		l = bm
		goto g
	}
	h = af
	goto b
c9:
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if rN != 0 {
		goto kE
	}
	jJ = 0
	m.StepsLeft = b - 1
	J4 = Fn3324(m, rI, c+174, jJ)
	a = m.M
	b = m.StepsLeft
	if J4 == jJ {
		h = jJ
		goto b
	}
	J5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	bw = J5
kF:
	rR = 28
	rS = 255
	if base.B2i32(uint32((bw-rR)&rS) < uint32(rR))|base.B2i32(uint32((bw-73)&rS) < 6) != 0 {
		goto Q
	}
	rT = 255
	jK = bw & rT
	if base.B2i32(jK == 17)|base.B2i32(uint32((bw-56)&rT) < 16) != 0 {
		goto Q
	}
	switch jK - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto Q
	default:
	}
	if 2 < uint32((bw-25)&255) {
		goto kG
	}
Q:
	rU = 0
	m.StepsLeft = b - 1
	rV = Fn2755(m, l0, l, rU)
	a = m.M
	b = m.StepsLeft
	if rV != 0 {
		l = rV
		goto g
	}
	h = rU
	goto b
kE:
	rO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = rN - rO
	J3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rP = (J3 + rO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = rP
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(rH+rP<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(rQ)
	bw = rQ
	goto kF
kG:
	if jK != 18 {
		rY = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 253, rY, 1)
		a = m.M
		b = m.StepsLeft
		h = rY
		goto b
	}
	rW = 0
	m.StepsLeft = b - 1
	rX = Fn2756(m, l0, l, rW)
	a = m.M
	b = m.StepsLeft
	if rX != 0 {
		l = rX
		goto g
	}
	h = rW
	goto b
kx:
	r1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = r0 - r1
	J7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r2 = (J7 + r1) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = r2
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r2<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+15)) = uint8(r3)
	r4 = r3
	goto ky
kz:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	bm = af
	goto s
kH:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, bl)
	a = m.M
	b = m.StepsLeft
	bm = af
	goto s
kA:
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Kb = *(*int32)(unsafe.Add(a, uint32(r5)+8))
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(Kb)+33)))
	if Kc&2 == 0 {
		goto kH
	}
	Kd = 1
	*(*uint8)(unsafe.Add(a, uint32(r5)+164)) = uint8(Kd)
	goto kB
kC:
	m.StepsLeft = b - 1
	Kg = Fn2612(m, eW, 24)
	a = m.M
	b = m.StepsLeft
	jO = Kg
	goto kD
db:
	Ko = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if Ko == 1109 {
		goto kI
	}
	si = 0
	m.StepsLeft = b - 1
	sj = Fn2758(m, l0, jI, l, l1, l5, si)
	a = m.M
	b = m.StepsLeft
	if sj != 0 {
		l = sj
		goto g
	}
	h = si
	goto b
kI:
	Kp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)+8))
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(Kq)+33)))
	if Kr&4 == 0 {
		goto kJ
	}
	if r6 == 0 {
		goto kK
	}
	jP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(jP)
	m.StepsLeft = b - 1
	jQ = Fn2759(m, l0, l1, c+175, jP)
	a = m.M
	b = m.StepsLeft
	if jQ == jP {
		goto R
	}
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Kt = *(*int32)(unsafe.Add(a, uint32(eY)+32))
	if uint32(Kt) <= 27 {
		goto kL
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eZ == 0 {
		goto cJ
	}
	jR = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	jS = (0-jR)&7 + jR
	jT = jS + 28
	Kv = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	if base.B2i32(uint32(Kv) < uint32(jT))|base.B2i32(uint32(jT) < uint32(jR)) != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = jT
	if jS != 0 {
		R = jS
		goto kM
	}
cJ:
	m.StepsLeft = b - 1
	Kw = Fn2611(m, eY, 28)
	a = m.M
	b = m.StepsLeft
	jU = Kw
kN:
	if jU == 0 {
		goto kO
	}
	R = jU
kM:
	MK = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	ML = int64(*(*uint32)(unsafe.Add(a, uint32(jQ)+8)))
	Kx = 1110
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(Kx)
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = jQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 0
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	Kz = Ky & 248
	*(*uint8)(unsafe.Add(a, uint32(R)+2)) = uint8(Kz)
	if Ks&1 != 0 {
		goto kP
	}
	sa = -123
kQ:
	*(*uint8)(unsafe.Add(a, uint32(R)+24)) = uint8(sa)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = MK | ML<<32
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if KA != 0 {
		goto cK
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sb = *(*int32)(unsafe.Add(a, uint32(e0)+20))
	KB = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(KB)+4)))
	if KC&7 != 0 {
		goto cL
	}
	KD = *(*int32)(unsafe.Add(a, uint32(e0)+96))
	if sb != KD {
		goto cL
	}
	KE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+460))
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+32))
	if KG == 0 {
		goto cK
	}
cL:
	KH = *(*int32)(unsafe.Add(a, uint32(sb)+24))
	KI = *(*int32)(unsafe.Add(a, uint32(e0)+160))
	KJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	KK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	KL = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = KL
	MM = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = MM
	sc = 0
	m.StepsLeft = b - 1
	KM = Fn3150(m, KK, KJ, 536871017, sc, KI, KH, c+16)
	a = m.M
	b = m.StepsLeft
	if KM == sc {
		goto R
	}
cK:
	sd = 536871021
	KN = m.G0
	aN = KN - 32
	m.G0 = aN
	KO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	MN = *(*int64)(unsafe.Add(a, uint32(l0+KO<<5+628)))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	KP = *(*int32)(unsafe.Add(a, uint32(e1)+32))
	if uint32(KP) <= 23 {
		goto kR
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	if e2 == 0 {
		goto cM
	}
	jV = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	jW = (0-jV)&7 + jV
	jX = jW + 24
	KR = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	if base.B2i32(uint32(KR) < uint32(jX))|base.B2i32(uint32(jX) < uint32(jV)) != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = jX
	if jW != 0 {
		aO = jW
		goto cN
	}
cM:
	m.StepsLeft = b - 1
	KS = Fn2611(m, e1, 24)
	a = m.M
	b = m.StepsLeft
	jY = KS
kS:
	if jY != 0 {
		aO = jY
		goto cN
	}
	KT = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	KU = 1
	*(*uint8)(unsafe.Add(a, uint32(KT)+73)) = uint8(KU)
	b8 = 0
cO:
	m.G0 = aN + 32
	if b8 == 0 {
		goto R
	}
	MP = int64(*(*uint32)(unsafe.Add(a, uint32(R)+8)))
	MQ = int64(*(*uint32)(unsafe.Add(a, uint32(b8)+4)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Lb = *(*int32)(unsafe.Add(a, uint32(e4)+32))
	if uint32(Lb) <= 23 {
		goto kT
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if e5 == 0 {
		goto cP
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	j2 = (0-j1)&7 + j1
	j3 = j2 + 24
	Ld = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if base.B2i32(uint32(Ld) < uint32(j3))|base.B2i32(uint32(j3) < uint32(j1)) != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = j3
	if j2 != 0 {
		S = j2
		goto cQ
	}
cP:
	m.StepsLeft = b - 1
	Le = Fn2611(m, e4, 24)
	a = m.M
	b = m.StepsLeft
	j4 = Le
kU:
	if j4 != 0 {
		S = j4
		goto cQ
	}
kO:
	Lf = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Lg = 1
	*(*uint8)(unsafe.Add(a, uint32(Lf)+73)) = uint8(Lg)
R:
	h = 0
	goto b
kJ:
	r8 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 178, r8, 1)
	a = m.M
	b = m.StepsLeft
	h = r8
	goto b
kK:
	r9 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, r9, 1)
	a = m.M
	b = m.StepsLeft
	h = r9
	goto b
cQ:
	Lh = 1111
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(Lh)
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = b8
	sf = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = sf
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	Lj = Li & 248
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(Lj)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = MP<<32 | MQ
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = sf
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Lk != 0 {
		l = S
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sg = *(*int32)(unsafe.Add(a, uint32(e6)+20))
	Ll = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(Ll)+4)))
	if Lm&7 != 0 {
		goto cR
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(e6)+96))
	if sg != Ln {
		goto cR
	}
	Lo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)+460))
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)+32))
	if Lq == 0 {
		l = S
		goto g
	}
cR:
	Lr = *(*int32)(unsafe.Add(a, uint32(sg)+24))
	Ls = *(*int32)(unsafe.Add(a, uint32(e6)+160))
	Lt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Lu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Lv = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Lv
	MR = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c))) = MR
	sh = 0
	m.StepsLeft = b - 1
	Lw = Fn3150(m, Lu, Lt, 536871016, sh, Ls, Lr, c)
	a = m.M
	b = m.StepsLeft
	if Lw != 0 {
		l = S
		goto g
	}
	h = sh
	goto b
kL:
	m.StepsLeft = b - 1
	Ku = Fn2612(m, eY, 28)
	a = m.M
	b = m.StepsLeft
	jU = Ku
	goto kN
kP:
	sa = -121
	goto kQ
cN:
	KV = 1030
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(KV)
	jZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+20)) = uint8(jZ)
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = sd
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = jZ
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = MN
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	KX = KW & 248
	*(*uint8)(unsafe.Add(a, uint32(aO)+2)) = uint8(KX)
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = jZ
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = 0
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if KY != 0 {
		goto cS
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	se = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	KZ = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(KZ)+4)))
	if K0&7 != 0 {
		goto cT
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(e3)+96))
	if se != K1 {
		goto cT
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+460))
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)+32))
	if K4 == 0 {
		goto cS
	}
cT:
	K5 = *(*int32)(unsafe.Add(a, uint32(se)+24))
	K6 = *(*int32)(unsafe.Add(a, uint32(e3)+160))
	K7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K9 = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = K9
	MO = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(aN))) = MO
	j0 = 0
	m.StepsLeft = b - 1
	La = Fn3150(m, K8, K7, sd, j0, K6, K5, aN)
	a = m.M
	b = m.StepsLeft
	if La == j0 {
		b8 = j0
		goto cO
	}
cS:
	b8 = aO
	goto cO
kR:
	m.StepsLeft = b - 1
	KQ = Fn2612(m, e1, 24)
	a = m.M
	b = m.StepsLeft
	jY = KQ
	goto kS
kT:
	m.StepsLeft = b - 1
	Lc = Fn2612(m, e4, 24)
	a = m.M
	b = m.StepsLeft
	j4 = Lc
	goto kU
cX:
	LD = *(*int32)(unsafe.Add(a, uint32(j5)+104))
	*(*int32)(unsafe.Add(a, uint32(j5)+104)) = LD - 1
	goto cY
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, fl, tr, c, bB, fm, ts, tt, ch, ks, fn, tu, tv, ci, a6, kt int32
	var tw, cj, tx, a7, ck, ty, tz, cl, fo, fp, fq, tA, tB, fr, tC, tD int32
	var aQ, tE, tF, tG, bC, tH, tI, ku, kv, tJ, kw, kx, tK, tL, ky, tM int32
	var kz, a8, kA, kB, kC, kD, tN, kE, kF, kG, tO, kH, kI, kJ, tP, tQ int32
	var kK, fs, tR, kL, tS, tT, tU, kM, tV, cm, tW, tX, cn, ft, fu, fv int32
	var tY, tZ, fw, t0, t1, a9, t2, t3, t4, kN, t5, aj, t6, co, t7, t8 int32
	var cp, fx, fy, fz, t9, ua, fA, ub, uc, ak, ud, fB, ue, uf, ug, cq int32
	var kO, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, fC, us, bD, cr int32
	var ut, uu, cs, fD, fE, fF, uv, uw, fG, ux, uy, kP, kQ, uz, kR, kS int32
	var uA, uB, kT, uC, uD, fH, al, kU, kV, uE, kW, kX, kY, uF, kZ, uG int32
	var uH, k0, uI, k1, k2, k3, uJ, k4, k5, uK, uL, ct, uM, uN, cu, fI int32
	var fJ, fK, uO, uP, fL, uQ, uR, V, uS, uT, uU, fM, k6, fN, cv, uV int32
	var uW, cw, fO, fP, fQ, uX, uY, fR, uZ, u0, W, u1, k7, u2, u3, fS int32
	var k8, k9, u4, am, u5, cx, u6, u7, cy, fT, fU, fV, u8, u9, fW, va int32
	var vb, an, vc, fX, vd, ve, vf, cz, la, vg, vh, vi, vj, vk, vl, vm int32
	var vn, vo, vp, vq, fY, vr, cA, vs, cB, vt, vu, cC, fZ, f0, f1, vv int32
	var vw, f2, vx, vy, aR, vz, vA, vB, cD, vC, t, cE, vD, vE, cF, f3 int32
	var f4, f5, vF, vG, f6, vH, vI, X, vJ, vK, vL, H, lb, lc, vM, ld int32
	var le, lf, vN, vO, f7, lg, lh, vP, li, lj, lk, vQ, vR, ll, vS, vT int32
	var vU, vV, lm, cG, cH, vW, vX, cI, f8, f9, ga, vY, vZ, gb, v0, v1 int32
	var Y, v2, v3, v4, cJ, cK, v5, v6, cL, gc, gd, ge, v7, v8, gf, v9 int32
	var wa, I, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, gg, wm, wn int32
	var ln, gh, lo, lp, wo, lq, lr, ls, wp, wq, cM, cN, lt, cO, gi, lu int32
	var lv, lw, wr, ws, lx, ly, wt, lz, wu, gj, lA, lB, lC, lD, lE, lF int32
	var lG, wv, lH, gk, lI, ww, lJ, lK, wx, gl, wy, lL, wz, wA, lM, wB int32
	var wC, lN, cP, gm, lO, ba, wD, wE, lP, wF, wG, wH, gn, wI, lQ, lR int32
	var wJ, wK, gp, ao, lS, lT, wL, lU, lV, wM, lW, wN, wO, lX, wP, wQ int32
	var cQ, cR, wR, wS, cS, gq, gr, gs, wT, wU, gt, wV, wW, ap, wX, wY int32
	var wZ, w0, cT, cU, w1, w2, cV, gu, gv, gw, w3, w4, gx, w5, w6, aq int32
	var w7, w8, w9, bE, lY, lZ, xa, l7, l8, xb, xc, l9, cW, cX, xd, xe int32
	var cY, gy, gz, gA, xf, xg, gB, xh, xi, A, xj, xk, xl, cZ, c0, xm int32
	var xn, c1, gC, gD, gE, xo, xp, gF, xq, xr, B, xs, xt, xu, ma, xv int32
	var mb, gG, xw, c2, mc, gH, xx, xy, gI, gJ, md, xz, xA, xB, xC, xD int32
	var u, i, bF, xE, c3, xF, xG, c4, gK, gL, gM, xH, xI, gN, xJ, xK int32
	var g, xL, xM, xN, aS, me, mf, xO, mg, mh, mi, xP, xQ, mj, xR, xS int32
	var mk, xT, ml, bG, mm, mn, mo, mp, xU, xV, mq, mr, xW, ms, xX, bb int32
	var bH, mt, mu, mv, mw, xY, mx, xZ, x0, my, x1, x2, c5, x3, x4, c6 int32
	var gO, gP, gQ, x5, x6, gR, x7, x8, aT, x9, ya, yb, yc, yd, ye, mz int32
	var mA, mB, mC, yf, mD, gS, mE, yg, mF, mG, yh, gT, yi, yj, yk, yl int32
	var mH, ym, mI, mJ, bI, p, aU, gU, yn, yo, mK, yp, yq, yr, ys, yt int32
	var yu, yv, mL, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, c7, yH int32
	var yI, mM, yJ, yK, mN, mO, mP, yL, yM, mQ, yN, bJ, mR, c8, yO, yP int32
	var c9, gV, gW, gX, yQ, yR, gY, yS, yT, ar, yU, yV, yW, yX, yY, yZ int32
	var y0, y1, mS, y2, mT, mU, bK, v, y3, y4, y5, y6, y7, y8, y9, za int32
	var zb, zc, w, zd, ze, mV, zf, zg, zh, zi, zj, zk, zl, mW, zm, zn int32
	var zo, zp, zq, zr, zs, zt, zu, zv, zw, da, zx, zy, mX, zz, zA, mY int32
	var mZ, m0, zB, zC, m1, zD, bL, zE, m2, m3, zF, zG, zH, zI, zJ, m4 int32
	var m5, zK, m6, m7, zL, m8, zM, zN, m9, na, zO, nb, gZ, nc, nd, ne int32
	var nf, zP, zQ, zR, ng, nh, zS, zT, ni, nj, bM, bc, C, zU, zV, nk int32
	var bN, nl, zW, nm, zX, zY, g0, nn, no, np, nq, nr, zZ, z0, ns, nt int32
	var db, nu, nv, nw, z1, z2, z3, g1, nx, dc, dd, z4, z5, ny, z6, g2 int32
	var z7, de, z8, f, aV, z9, df, Aa, Ab, dg, g3, g4, g5, Ac, Ad, g6 int32
	var Ae, Af, d, Ag, Ah, Ai, nz, nA, aW, nB, bd, q, J, nC, nD, nE int32
	var nF, Aj, Ak, nG, nH, Al, nI, Am, nJ, dh, g7, nK, nL, nM, nN, nO int32
	var An, nP, nQ, g8, Ao, nR, nS, Ap, g9, Aq, Ar, As, At, nT, Au, nU int32
	var nV, bO, r, aX, ha, Av, Aw, nW, Ax, Ay, Az, AA, AB, AC, AD, nX int32
	var AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, di, AP, AQ, nY, AR int32
	var AS, nZ, n0, n1, AT, AU, n2, AV, dj, AW, n3, dk, AX, AY, dl, hb int32
	var hc, hd, AZ, A0, he, A1, A2, as, A3, A4, A5, A6, A7, A8, n4, at int32
	var bq, aY, A9, Ba, Bb, Bc, n5, Bd, n6, n7, bP, n, Be, Bf, Bg, Bh int32
	var Bi, Bj, n8, Bk, Bl, Bm, Bn, hf, x, Bo, Bp, n9, Bq, Br, Bs, Bt int32
	var Bu, Bv, Bw, oa, Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG, BH, dm int32
	var BI, BJ, ob, BK, BL, oc, od, oe, BM, BN, of, BO, bQ, BP, og, BQ int32
	var BR, oh, dn, BS, BT, do, hg, hh, hi, BU, BV, hj, BW, BX, oi, oj int32
	var BY, BZ, B0, B1, B2, dp, B3, B4, dq, hk, hl, hm, B5, B6, hn, B7 int32
	var B8, s, ho, B9, ok, Ca, Cb, hp, Cc, ol, om, Cd, Ce, Cf, au, Cg int32
	var Ch, Ci, dr, ds, dt, du, Cj, Ck, on, oo, dv, dw, Cl, Cm, dx, hq int32
	var op, oq, Cn, Co, Cp, hr, Cq, bR, or, os, Cr, ot, ou, Cs, ov, ow int32
	var ox, br, Ct, Cu, oy, Cv, av, Cw, oz, Cx, dy, Cy, Cz, dz, hs, ht int32
	var hu, CA, CB, hv, CC, CD, aw, CE, hw, CF, CG, CH, dA, oA, CI, CJ int32
	var CK, CL, CM, CN, CO, CP, CQ, CR, CS, hx, CT, aZ, CU, CV, CW, oB int32
	var CX, CY, CZ, oC, C0, C1, C2, oD, C3, C4, oE, C5, oF, dB, C6, C7 int32
	var dC, hy, hz, hA, C8, C9, hB, Da, Db, oG, oH, dD, dE, Dc, Dd, dF int32
	var hC, oI, oJ, De, Df, Dg, hD, Dh, bS, oK, oL, Di, oM, oN, Dj, oO int32
	var oP, oQ, bs, Dk, Dl, oR, Dm, ax, Dn, oS, Do, dG, Dp, Dq, dH, hE int32
	var hF, hG, Dr, Ds, hH, Dt, Du, ay, Dv, hI, Dw, Dx, Dy, dI, oT, Dz int32
	var DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, hJ, DK, Z, oU, oV, DL int32
	var oW, oX, oY, DM, oZ, DN, DO, o0, DP, DQ, DR, o1, o2, o3, o4, DS int32
	var DT, a0, DU, DV, DW, o5, DX, o6, DY, DZ, dJ, a1, D0, D1, o7, o8 int32
	var D2, D3, D4, D5, D6, dK, D7, D8, dL, hK, hL, hM, D9, Ea, hN, Eb int32
	var Ec, D, Ed, Ee, Ef, dM, Eg, Eh, dN, hO, hP, hQ, Ei, Ej, hR, Ek int32
	var El, E, hS, Em, o9, En, Eo, Ep, pa, pb, Eq, Er, Es, hT, Et, pc int32
	var Eu, pd, Ev, Ew, hU, bT, Ex, j, Ey, hV, Ez, EA, EB, EC, pe, dO int32
	var pf, ED, pg, ph, pi, EE, EF, EG, pj, EH, bt, EI, pk, pl, pm, dP int32
	var pn, EJ, dQ, EK, EL, dR, hW, hX, hY, EM, EN, hZ, EO, EP, az, EQ int32
	var po, h0, ER, ES, pp, ET, aA, pq, EU, pr, EV, ps, pt, EW, EX, EY int32
	var EZ, E0, dS, E1, E2, dT, h1, h2, h3, E3, E4, h4, E5, E6, K, pu int32
	var E7, pv, E8, E9, Fa, Fb, Fc, aa, Fd, Fe, Ff, Fg, Fh, ab, ac, pw int32
	var px, Fi, py, pz, Fj, pA, Fk, Fl, pB, pC, Fm, pD, h5, pE, pF, pG int32
	var pH, Fn, Fo, Fp, Fq, Fr, pI, pJ, bU, be, F, Fs, Ft, pK, bV, pL int32
	var Fu, pM, Fv, Fw, h6, pN, pO, pP, pQ, pR, Fx, Fy, pS, pT, dU, pU int32
	var pV, pW, Fz, FA, FB, h7, pX, dV, dW, FC, FD, pY, FE, h8, FF, FG int32
	var dX, FH, FI, dY, FJ, y, bW, FK, FL, pZ, p0, FM, FN, p1, FO, FP int32
	var p2, p3, FQ, h9, aB, p4, p5, FR, p6, p7, FS, p8, FT, FU, p9, FV int32
	var dZ, qa, bf, FW, FX, qb, FY, FZ, F0, ia, F1, qc, qd, F2, F3, F4 int32
	var qe, d0, d1, F5, F6, d2, ib, ic, id, F7, F8, ie, F9, Ga, aC, Gb int32
	var Gc, Gd, bX, d3, qf, Ge, bY, qg, qh, Gf, qi, qj, Gg, Gh, qk, ql int32
	var ig, Gi, Gj, qm, Gk, d4, qn, qo, Gl, qp, Gm, qq, qr, Gn, d5, Go int32
	var Gp, d6, ih, ii, ij, Gq, Gr, ik, Gs, Gt, z, Gu, qs, Gv, Gw, d7 int32
	var Gx, Gy, d8, il, im, in, Gz, GA, io, GB, GC, k, GD, GE, GF, qt int32
	var GG, ad, GH, bZ, d9, GI, GJ, GK, qu, qv, qw, GL, qx, qy, GM, GN int32
	var qz, GO, ea, GP, GQ, qA, GR, eb, GS, GT, ec, ip, iq, ir, GU, GV int32
	var is, GW, GX, ae, GY, qB, GZ, G1, G2, G3, G4, bg, qC, qD, G5, G6 int32
	var qE, G7, qF, ed, ee, G8, G9, ef, it, iu, iv, Ha, Hb, iw, Hc, Hd int32
	var L, He, qG, Hf, Hg, Hh, qH, Hi, qI, eg, eh, Hj, Hk, ei, ix, iy int32
	var iz, Hl, Hm, iA, Hn, Ho, N, Hp, qJ, Hq, Hr, Hs, qK, iB, Ht, qL int32
	var b0, Hu, qM, iC, qN, Hv, qO, Hw, ej, qP, iD, qQ, Hx, Hy, qR, qS int32
	var qT, Hz, qU, HA, HB, HC, qV, qW, b1, qX, iE, HD, qY, HE, HF, qZ int32
	var HG, q0, q1, G, bh, bi, O, b2, HH, b3, HI, b4, HJ, ek, HK, el int32
	var q2, em, iF, q3, q4, en, iG, HL, iH, eo, iI, iJ, q5, q6, bj, bk int32
	var P, b5, HM, b6, HN, b7, HO, ep, HP, eq, q7, er, iK, q8, q9, es int32
	var iL, HQ, iM, et, iN, iO, ra, HR, rb, HS, HT, HU, iP, aD, rc, rd int32
	var HV, re, rf, HW, rg, HX, HY, rh, HZ, H0, ri, rj, rk, eu, ev, H1 int32
	var H2, ew, iQ, rl, rm, H3, H4, H5, iR, H6, b8, rn, ro, H7, H8, rp int32
	var rq, iS, H9, Ia, b9, Ib, aE, Ic, rr, Id, ex, Ie, If, ey, iT, iU int32
	var iV, Ig, Ih, iW, Ii, Ij, aF, Ik, iX, Il, Im, In, ez, rs, Io, Ip int32
	var Iq, Ir, Is, It, Iu, Iv, Iw, Ix, Iy, iY, Iz, iZ, IA, o, IB, rt int32
	var ru, IC, rv, bu, a2, bl, Q, ca, ID, cb, IE, cc, IF, eA, IG, eB int32
	var rw, eC, i0, rx, ry, eD, i1, IH, i2, eE, i3, i4, bv, rz, II, IJ int32
	var i5, rA, rB, rC, rD, rE, IK, IL, rF, rG, i6, IM, IN, bw, i7, IO int32
	var IP, IQ, IR, rH, IS, IT, IU, IV, eF, i8, i9, rI, IW, rJ, IX, IY int32
	var bx, eG, IZ, I0, a3, I1, rK, eH, cd, ja, rL, jb, jc, jd, je, jf int32
	var rM, rN, jg, rO, rP, jh, ji, rQ, rR, eI, I2, rS, jj, rT, I3, eJ int32
	var I4, I5, I6, I7, rU, I8, eK, I9, Ja, eL, jk, jl, jm, Jb, Jc, jn int32
	var Jd, Je, a4, Jf, Jg, Jh, by, Ji, eM, Jj, Jk, eN, Jl, Jm, jo, Jn int32
	var rV, eO, eP, Jo, Jp, eQ, jp, jq, jr, Jq, Jr, js, Js, Jt, R, Ju int32
	var Jv, Jw, Jx, Jy, rW, eR, eS, Jz, JA, eT, jt, ju, jv, JB, JC, jw int32
	var JD, JE, aG, JF, JG, JH, JI, rX, eU, eV, JJ, JK, eW, jx, jy, jz int32
	var JL, JM, jA, JN, JO, aH, JP, JQ, JR, jB, JS, JT, JU, rY, JV, aI int32
	var JW, eX, JX, JY, eY, jC, jD, jE, JZ, J0, jF, J1, J2, aJ, J3, jG int32
	var J4, J5, J6, eZ, rZ, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh int32
	var jH, Ki, e0, r0, Kj, r1, e1, e2, Kk, Kl, e3, jI, jJ, jK, Km, Kn int32
	var jL, Ko, Kp, af, Kq, Kr, Ks, Kt, r2, e4, e5, Ku, Kv, e6, jM, jN int32
	var jO, Kw, Kx, jP, Ky, Kz, aK, KA, KB, KC, KD, aL, r3, a5, r4, ce int32
	var r5, jQ, KE, r6, KF, KG, r7, bm, KH, r8, r9, KI, KJ, sa, sb, cf int32
	var sc, jR, KK, sd, KL, KM, se, jS, KN, sf, sg, bn, KO, KP, sh, KQ int32
	var KR, KS, jT, KT, si, sj, sk, KU, jU, aM, sl, sm, KV, sn, so, KW int32
	var sp, KX, KY, sq, KZ, sr, K0, ss, K1, st, K2, su, sv, e7, e8, K3 int32
	var K4, e9, jV, jW, jX, K5, K6, jY, K7, K8, aN, K9, La, Lb, e, jZ int32
	var Lc, ag, Ld, Le, Lf, bz, sw, sx, l, sy, sz, Lg, sA, sB, j0, Lh int32
	var Li, j1, j2, sC, sD, Lj, sE, sF, j3, Lk, Ll, bA, sG, sH, sI, j4 int32
	var sJ, sK, sL, sM, sN, ah, Lm, bo, sO, sP, sQ, Ln, sR, sS, Lo, Lp int32
	var sT, Lq, sU, Lr, Ls, Lt, Lu, fa, Lv, Lw, fb, j5, j6, j7, Lx, Ly int32
	var j8, Lz, LA, S, LB, LC, LD, bp, sV, sW, LE, LF, LG, LH, sX, sY int32
	var j9, ka, LI, fc, LJ, LK, fd, kb, kc, kd, LL, LM, ke, T, LN, LO int32
	var LP, sZ, LQ, fe, s0, LR, LS, LT, LU, LV, LW, LX, LY, LZ, L0, L6 int32
	var s1, L7, s2, L8, aO, L9, ff, Ma, Mb, fg, kf, kg, kh, Mc, Md, ki int32
	var Me, Mf, aP, Mg, kj, Mh, Mi, Mj, fh, s3, Mk, Ml, Mm, Mn, Mo, Mp int32
	var Mq, Mr, Ms, Mt, Mu, kk, Mv, cg, fi, Mw, Mx, fj, kl, km, kn, My int32
	var Mz, ko, MA, MB, U, MC, s4, MD, ME, MF, fk, s5, MG, MH, MI, MJ int32
	var MK, ML, MM, MN, MO, MP, MQ, s6, MR, s7, s8, MS, s9, MT, MU, MV int32
	var ta, MW, MX, tb, h, kp, MY int32
	var tc, MZ, M0, M1, M2, M3, td, M4, M5, M6, M7, M8, te, M9, Na, tf int64
	var tg, Nb, Nc, Nd, Ne, kq, th, ti, Nf, Ng, tj, tk, Nh, Ni, Nj, Nk int64
	var kr, tl, Nl, tm, tn, to, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv int64
	var Nw, Nx, Ny, Nz, NA, NB, NC, ND, tp, tq, NE, NF, NG, NH, NI, NJ int64
	var NK, NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ int64
	var N0, N1, N2, N3, N4, N5, N6, N7 int64
	var N8 float64
	_, _, _ = HL, HQ, IH
	ai = l3
	fl = 0
	tr = m.G0
	c = tr - 192
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(ai)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bB)+100))
	if fm == fl {
		goto cY
	}
	tt = *(*int32)(unsafe.Add(a, uint32(fm)+104))
	*(*int32)(unsafe.Add(a, uint32(fm)+104)) = tt + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(ch)+92))
	fn = *(*int32)(unsafe.Add(a, uint32(bB)+100))
	if fn == 0 {
		ci = ks
		a6 = ch
		goto S
	}
	tu = *(*int32)(unsafe.Add(a, uint32(fn)+104))
	tv = *(*int32)(unsafe.Add(a, uint32(fn)+108))
	if uint32(tv) <= uint32(tu) {
		kt = ch
		goto cZ
	}
	ci = ks
	a6 = ch
S:
	if uint32(ci) < uint32(c) {
		goto c0
	}
	kt = a6
cZ:
	tw = 1
	*(*uint8)(unsafe.Add(a, uint32(kt)+72)) = uint8(tw)
	h = 0
b:
	kp = *(*int32)(unsafe.Add(a, uint32(bB)+100))
	if kp != 0 {
		goto c1
	}
c2:
	m.G0 = c + 192
	m.StepsLeft = b
	return h
c0:
	switch ai - 44 {
	case 0:
		goto c3
	default:
	case 8:
		goto c4
	case 11:
		goto c5
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a6)+100))
	if gG == 0 {
		gI = ci
		gJ = a6
		goto T
	}
	xw = *(*int32)(unsafe.Add(a, uint32(gG)+104))
	*(*int32)(unsafe.Add(a, uint32(gG)+104)) = xw + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(c2)+92))
	gH = *(*int32)(unsafe.Add(a, uint32(a6)+100))
	if gH == 0 {
		gI = mc
		gJ = c2
		goto T
	}
	xx = *(*int32)(unsafe.Add(a, uint32(gH)+104))
	xy = *(*int32)(unsafe.Add(a, uint32(gH)+108))
	if uint32(xy) <= uint32(xx) {
		md = c2
		goto c6
	}
	gI = mc
	gJ = c2
T:
	if uint32(gI) < uint32(c) {
		goto c7
	}
	md = gJ
c6:
	xz = 1
	*(*uint8)(unsafe.Add(a, uint32(md)+72)) = uint8(xz)
	e = 0
a:
	jZ = *(*int32)(unsafe.Add(a, uint32(a6)+100))
	if jZ != 0 {
		goto c8
	}
c9:
	if e != 0 {
		bz = e
		goto j
	}
	h = 0
	goto b
cY:
	ts = *(*int32)(unsafe.Add(a, uint32(bB)+92))
	ci = ts
	a6 = bB
	goto S
j:
	sw = l0 + 624
	sx = l0 + 948
	l = bz
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if sy != 0 {
		goto da
	}
	j0 = 0
	m.StepsLeft = b - 1
	Lh = Fn3351(m, sx, c+174, j0)
	a = m.M
	b = m.StepsLeft
	if Lh == j0 {
		h = j0
		goto b
	}
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	j1 = Li
db:
	j2 = j1 & 255
	switch j2 {
	case 0:
		goto dc
	default:
	case 8:
		goto dd
	case 11:
		goto de
	}
	sV = base.B2i32(j2 == 15)
	sW = 0
	if base.B2i32(l4&sV == sW)&base.B2i32(j1&254 != 22) == sW {
		goto df
	}
	MS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	s9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = MS + s9
	MT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (MT - s9) & 3
	MU = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if MU == 1109 {
		goto U
	}
	h = l
	goto b
V:
	NW = int64(*(*uint32)(unsafe.Add(a, uint32(aQ)+4)))
	NX = int64(*(*uint32)(unsafe.Add(a, uint32(bD)+8)))
	Ld = 1107
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(Ld)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	Lf = Le & 248
	*(*uint8)(unsafe.Add(a, uint32(ag)+2)) = uint8(Lf)
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = NW | NX<<32
	bz = ag
	goto j
c4:
	cD = l0 + 628
	vC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	M8 = *(*int64)(unsafe.Add(a, uint32(cD+vC<<5)))
	t = l0 + 920
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	vD = *(*int32)(unsafe.Add(a, uint32(cE)+32))
	if uint32(vD) <= 15 {
		goto dg
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if cF == 0 {
		goto W
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	f4 = (0-f3)&7 + f3
	f5 = f4 + 16
	vF = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if base.B2i32(uint32(vF) < uint32(f5))|base.B2i32(uint32(f5) < uint32(f3)) != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = f5
	if f4 != 0 {
		X = f4
		goto X
	}
W:
	m.StepsLeft = b - 1
	vG = Fn2611(m, cE, 16)
	a = m.M
	b = m.StepsLeft
	f6 = vG
dh:
	if f6 != 0 {
		X = f6
		goto X
	}
	vH = *(*int32)(unsafe.Add(a, uint32(t)))
	vI = 1
	*(*uint8)(unsafe.Add(a, uint32(vH)+73)) = uint8(vI)
	h = 0
	goto b
c5:
	k8 = 0
	k9 = 536871021
	u4 = m.G0
	am = u4 - 32
	m.G0 = am
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	M5 = *(*int64)(unsafe.Add(a, uint32(l0+u5<<5+628)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	u6 = *(*int32)(unsafe.Add(a, uint32(cx)+32))
	if uint32(u6) <= 23 {
		goto di
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy == 0 {
		goto Y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fU = (0-fT)&7 + fT
	fV = fU + 24
	u8 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if base.B2i32(uint32(u8) < uint32(fV))|base.B2i32(uint32(fV) < uint32(fT)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = fV
	if fU != 0 {
		an = fU
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	u9 = Fn2611(m, cx, 24)
	a = m.M
	b = m.StepsLeft
	fW = u9
dj:
	if fW != 0 {
		an = fW
		goto Z
	}
	va = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	vb = 1
	*(*uint8)(unsafe.Add(a, uint32(va)+73)) = uint8(vb)
	cA = 0
aa:
	m.G0 = am + 32
	if cA == 0 {
		h = k8
		goto b
	}
	vs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	M7 = *(*int64)(unsafe.Add(a, uint32(l0+vs<<5+628)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	vt = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	if uint32(vt) <= 19 {
		goto dk
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if cC == 0 {
		goto ab
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	f0 = (0-fZ)&7 + fZ
	f1 = f0 + 20
	vv = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if base.B2i32(uint32(vv) < uint32(f1))|base.B2i32(uint32(f1) < uint32(fZ)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = f1
	if f0 != 0 {
		aR = f0
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	vw = Fn2611(m, cB, 20)
	a = m.M
	b = m.StepsLeft
	f2 = vw
dl:
	if f2 != 0 {
		aR = f2
		goto ac
	}
	vx = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	vy = 1
	*(*uint8)(unsafe.Add(a, uint32(vx)+73)) = uint8(vy)
	h = k8
	goto b
c3:
	cj = l0 + 628
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	tc = *(*int64)(unsafe.Add(a, uint32(cj+tx<<5)))
	a7 = l0 + 920
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ty = *(*int32)(unsafe.Add(a, uint32(ck)+32))
	if uint32(ty) <= 15 {
		goto dm
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if cl == 0 {
		goto ad
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	fp = (0-fo)&7 + fo
	fq = fp + 16
	tA = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if base.B2i32(uint32(tA) < uint32(fq))|base.B2i32(uint32(fq) < uint32(fo)) != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = fq
	if fp != 0 {
		aQ = fp
		goto ae
	}
ad:
	m.StepsLeft = b - 1
	tB = Fn2611(m, ck, 16)
	a = m.M
	b = m.StepsLeft
	fr = tB
dn:
	if fr != 0 {
		aQ = fr
		goto ae
	}
	tC = *(*int32)(unsafe.Add(a, uint32(a7)))
	tD = 1
	*(*uint8)(unsafe.Add(a, uint32(tC)+73)) = uint8(tD)
	h = 0
	goto b
ae:
	tE = 1108
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(tE)
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = tc
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	tG = tF & 248
	*(*uint8)(unsafe.Add(a, uint32(aQ)+2)) = uint8(tG)
	bC = l0 + 948
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	tI = *(*int32)(unsafe.Add(a, uint32(cj+tH<<5)))
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ku != 0 {
		goto do
	}
	m.StepsLeft = b - 1
	tK = Fn3351(m, bC, c+176, 1)
	a = m.M
	b = m.StepsLeft
	if tK == 0 {
		goto t
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	ky = tL
dp:
	if ky&255 != 8 {
		goto dq
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kF != 0 {
		goto dr
	}
	kJ = 0
	m.StepsLeft = b - 1
	tP = Fn3351(m, bC, c+176, kJ)
	a = m.M
	b = m.StepsLeft
	if tP == kJ {
		goto t
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	kK = tQ
ds:
	fs = kK & 255
	if fs != 69 {
		goto dt
	}
	tS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+8))
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(tT)+33)))
	if tU&1 == 0 {
		goto du
	}
	tV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	MZ = *(*int64)(unsafe.Add(a, uint32(cj+tV<<5)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	tW = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	if uint32(tW) <= 15 {
		goto dv
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto af
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fu = (0-ft)&7 + ft
	fv = fu + 16
	tY = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if base.B2i32(uint32(tY) < uint32(fv))|base.B2i32(uint32(fv) < uint32(ft)) != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = fv
	if fu != 0 {
		a9 = fu
		goto ag
	}
af:
	m.StepsLeft = b - 1
	tZ = Fn2611(m, cm, 16)
	a = m.M
	b = m.StepsLeft
	fw = tZ
dw:
	if fw != 0 {
		a9 = fw
		goto ag
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	t1 = 1
	*(*uint8)(unsafe.Add(a, uint32(t0)+73)) = uint8(t1)
	h = 0
	goto b
dm:
	m.StepsLeft = b - 1
	tz = Fn2612(m, ck, 16)
	a = m.M
	b = m.StepsLeft
	fr = tz
	goto dn
ah:
	kS = base.I32_wrap_i64(tc)
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	if uA == 10 {
		goto dx
	}
	uB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = uB + kT
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (uC - kT) & 3
	uD = m.G0
	fH = uD - 16
	m.G0 = fH
	al = bC - 948
	kU = *(*int32)(unsafe.Add(a, uint32(al)+756))
	if kU != 0 {
		goto dy
	}
	kX = fH + 15
	kY = 0
	m.StepsLeft = b - 1
	uF = Fn3351(m, bC, kX, kY)
	a = m.M
	b = m.StepsLeft
	if uF == kY {
		k2 = 0
		goto dz
	}
	kZ = kX
dA:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	if uG != 15 {
		goto dB
	}
	k1 = 1
dC:
	*(*uint8)(unsafe.Add(a, uint32(c+175))) = uint8(k1)
	k2 = 1
dz:
	m.G0 = fH + 16
	if k2 == 0 {
		h = a8
		goto b
	}
	k3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+173)) = uint8(k3)
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	if uJ == 1 {
		goto dD
	}
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	M2 = *(*int64)(unsafe.Add(a, uint32(cj+uL<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = M2
	ct = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	uM = *(*int32)(unsafe.Add(a, uint32(ct)+32))
	if uint32(uM) <= 31 {
		goto dE
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		goto ai
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	fJ = (0-fI)&7 + fI
	fK = fJ + 32
	uO = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if base.B2i32(uint32(uO) < uint32(fK))|base.B2i32(uint32(fK) < uint32(fI)) != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = fK
	if fJ != 0 {
		V = fJ
		goto aj
	}
ai:
	m.StepsLeft = b - 1
	uP = Fn2611(m, ct, 32)
	a = m.M
	b = m.StepsLeft
	fL = uP
dF:
	if fL != 0 {
		V = fL
		goto aj
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	uR = 1
	*(*uint8)(unsafe.Add(a, uint32(uQ)+73)) = uint8(uR)
	fM = 0
dG:
	if fM == 0 {
		goto ak
	}
	k6 = k3
	fN = fM
dH:
	M4 = int64(*(*uint32)(unsafe.Add(a, uint32(fN)+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(cv)+32))
	if uint32(uV) <= 27 {
		goto dI
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto al
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	fP = (0-fO)&7 + fO
	fQ = fP + 28
	uX = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if base.B2i32(uint32(uX) < uint32(fQ))|base.B2i32(uint32(fQ) < uint32(fO)) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = fQ
	if fP != 0 {
		W = fP
		goto am
	}
al:
	m.StepsLeft = b - 1
	uY = Fn2611(m, cv, 28)
	a = m.M
	b = m.StepsLeft
	fR = uY
dJ:
	if fR != 0 {
		W = fR
		goto am
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	u0 = 1
	*(*uint8)(unsafe.Add(a, uint32(uZ)+73)) = uint8(u0)
	fS = 0
dK:
	if fS != 0 {
		bz = fS
		goto j
	}
ak:
	h = 0
	goto b
dL:
	kP = c + 176
	kQ = 0
	m.StepsLeft = b - 1
	uz = Fn3351(m, bC, kP, kQ)
	a = m.M
	b = m.StepsLeft
	if uz == kQ {
		h = a8
		goto b
	}
	kR = kP
	goto ah
t:
	h = 0
	goto b
do:
	kv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ku - kv
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kw = (tJ + kv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kw
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kw<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(kx)
	ky = kx
	goto dp
dq:
	tM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+tM<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(kz)
	a8 = 0
	kA = 1
	m.StepsLeft = b - 1
	kB = Fn2895(m, l0, l1, kA, kz, a8, a8, kA)
	a = m.M
	b = m.StepsLeft
	if kB == a8 {
		h = a8
		goto b
	}
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kC == 0 {
		goto dL
	}
	kD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kC - kD
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kE = (tN + kD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kE
	kR = l0 + kE<<5 + 624
	goto ah
dr:
	kG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kF - kG
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kH = (tO + kG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = kH
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+kH<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(kI)
	kK = kI
	goto ds
dt:
	if uint32(fs) <= 125 {
		goto dM
	}
	kL = 8573029
dN:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = kL
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8424571
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+128, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
dM:
	tR = *(*int32)(unsafe.Add(a, uint32(fs<<2)+uint32(_consts[0])))
	kL = tR
	goto dN
du:
	kM = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, tI, 314, kM)
	a = m.M
	b = m.StepsLeft
	h = kM
	goto b
ag:
	t2 = 1108
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(t2)
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = MZ
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+2)))
	t4 = t3 & 248
	*(*uint8)(unsafe.Add(a, uint32(a9)+2)) = uint8(t4)
	kN = 536871017
	t5 = m.G0
	aj = t5 - 32
	m.G0 = aj
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	M0 = *(*int64)(unsafe.Add(a, uint32(l0+t6<<5+628)))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	t7 = *(*int32)(unsafe.Add(a, uint32(co)+32))
	if uint32(t7) <= 23 {
		goto dO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto an
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	fy = (0-fx)&7 + fx
	fz = fy + 24
	t9 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if base.B2i32(uint32(t9) < uint32(fz))|base.B2i32(uint32(fz) < uint32(fx)) != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = fz
	if fy != 0 {
		ak = fy
		goto ao
	}
an:
	m.StepsLeft = b - 1
	ua = Fn2611(m, co, 24)
	a = m.M
	b = m.StepsLeft
	fA = ua
dP:
	if fA != 0 {
		ak = fA
		goto ao
	}
	ub = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	uc = 1
	*(*uint8)(unsafe.Add(a, uint32(ub)+73)) = uint8(uc)
	bD = 0
ap:
	m.G0 = aj + 32
	if bD == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ut = *(*int32)(unsafe.Add(a, uint32(cr)+32))
	if uint32(ut) <= 27 {
		goto dQ
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto aq
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fE = (0-fD)&7 + fD
	fF = fE + 28
	uv = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if base.B2i32(uint32(uv) < uint32(fF))|base.B2i32(uint32(fF) < uint32(fD)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = fF
	if fE != 0 {
		ag = fE
		goto V
	}
aq:
	m.StepsLeft = b - 1
	uw = Fn2611(m, cr, 28)
	a = m.M
	b = m.StepsLeft
	fG = uw
dR:
	if fG != 0 {
		ag = fG
		goto V
	}
	ux = *(*int32)(unsafe.Add(a, uint32(a7)))
	uy = 1
	*(*uint8)(unsafe.Add(a, uint32(ux)+73)) = uint8(uy)
	goto t
dv:
	m.StepsLeft = b - 1
	tX = Fn2612(m, cm, 16)
	a = m.M
	b = m.StepsLeft
	fw = tX
	goto dw
ao:
	ud = 1030
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(ud)
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+20)) = uint8(fB)
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = kN
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = fB
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = M0
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	uf = ue & 248
	*(*uint8)(unsafe.Add(a, uint32(ak)+2)) = uint8(uf)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = fB
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = 0
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if ug != 0 {
		goto ar
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	uh = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(uh)+4)))
	if ui&7 != 0 {
		goto as
	}
	uj = *(*int32)(unsafe.Add(a, uint32(cq)+96))
	if kO != uj {
		goto as
	}
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+460))
	um = *(*int32)(unsafe.Add(a, uint32(ul)+32))
	if um == 0 {
		goto ar
	}
as:
	un = *(*int32)(unsafe.Add(a, uint32(kO)+24))
	uo = *(*int32)(unsafe.Add(a, uint32(cq)+160))
	up = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ur = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ur
	M1 = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(aj))) = M1
	fC = 0
	m.StepsLeft = b - 1
	us = Fn3150(m, uq, up, kN, fC, uo, un, aj)
	a = m.M
	b = m.StepsLeft
	if us == fC {
		bD = fC
		goto ap
	}
ar:
	bD = ak
	goto ap
dO:
	m.StepsLeft = b - 1
	t8 = Fn2612(m, co, 24)
	a = m.M
	b = m.StepsLeft
	fA = t8
	goto dP
dQ:
	m.StepsLeft = b - 1
	uu = Fn2612(m, cr, 28)
	a = m.M
	b = m.StepsLeft
	fG = uu
	goto dR
dx:
	m.StepsLeft = b - 1
	Fn2623(m, l0, kS, 315, 0)
	a = m.M
	b = m.StepsLeft
	h = a8
	goto b
dy:
	kV = 1
	*(*int32)(unsafe.Add(a, uint32(al)+756)) = kU - kV
	uE = *(*int32)(unsafe.Add(a, uint32(al)+752))
	kW = (uE + kV) & 3
	*(*int32)(unsafe.Add(a, uint32(al)+752)) = kW
	kZ = al + kW<<5 + 624
	goto dA
dB:
	uH = *(*int32)(unsafe.Add(a, uint32(al)+756))
	k0 = 1
	*(*int32)(unsafe.Add(a, uint32(al)+756)) = uH + k0
	uI = *(*int32)(unsafe.Add(a, uint32(al)+752))
	*(*int32)(unsafe.Add(a, uint32(al)+752)) = (uI - k0) & 3
	k1 = 0
	goto dC
dD:
	k4 = 0
	m.StepsLeft = b - 1
	k5 = Fn2898(m, l0, l1, c+173, k4)
	a = m.M
	b = m.StepsLeft
	if k5 == k4 {
		goto ak
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+173)))
	k6 = uK
	fN = k5
	goto dH
aj:
	uS = 1029
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(uS)
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	uU = uT & 248
	*(*uint8)(unsafe.Add(a, uint32(V)+2)) = uint8(uU)
	M3 = *(*int64)(unsafe.Add(a, uint32(c+176)))
	td = 0
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = td
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = V + 16
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = td
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = M3
	fM = V
	goto dG
dE:
	m.StepsLeft = b - 1
	uN = Fn2612(m, ct, 32)
	a = m.M
	b = m.StepsLeft
	fL = uN
	goto dF
am:
	u1 = 1063
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(u1)
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = fN
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = kB
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	if k6&1 != 0 {
		goto dS
	}
	k7 = -125
dT:
	*(*uint8)(unsafe.Add(a, uint32(W)+24)) = uint8(k7)
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	u3 = u2 & 248
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(u3)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = base.I64_extend_i32_u(kS) | M4<<32
	fS = W
	goto dK
dI:
	m.StepsLeft = b - 1
	uW = Fn2612(m, cv, 28)
	a = m.M
	b = m.StepsLeft
	fR = uW
	goto dJ
dS:
	k7 = -122
	goto dT
Z:
	vc = 1030
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(vc)
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+20)) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = k9
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = fX
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = M5
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	ve = vd & 248
	*(*uint8)(unsafe.Add(a, uint32(an)+2)) = uint8(ve)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = fX
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = 0
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if vf != 0 {
		goto at
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	la = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	vg = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(vg)+4)))
	if vh&7 != 0 {
		goto au
	}
	vi = *(*int32)(unsafe.Add(a, uint32(cz)+96))
	if la != vi {
		goto au
	}
	vj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+460))
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+32))
	if vl == 0 {
		goto at
	}
au:
	vm = *(*int32)(unsafe.Add(a, uint32(la)+24))
	vn = *(*int32)(unsafe.Add(a, uint32(cz)+160))
	vo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vq = *(*int32)(unsafe.Add(a, uint32(am)+24))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = vq
	M6 = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(am))) = M6
	fY = 0
	m.StepsLeft = b - 1
	vr = Fn3150(m, vp, vo, k9, fY, vn, vm, am)
	a = m.M
	b = m.StepsLeft
	if vr == fY {
		cA = fY
		goto aa
	}
at:
	cA = an
	goto aa
di:
	m.StepsLeft = b - 1
	u7 = Fn2612(m, cx, 24)
	a = m.M
	b = m.StepsLeft
	fW = u7
	goto dj
ac:
	vz = 1109
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(vz)
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR)+4)) = M7
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	vB = vA & 248
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(vB)
	bz = aR
	goto j
dk:
	m.StepsLeft = b - 1
	vu = Fn2612(m, cB, 20)
	a = m.M
	b = m.StepsLeft
	f2 = vu
	goto dl
X:
	vJ = 1108
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(vJ)
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = M8
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	vL = vK & 248
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(vL)
	H = l0 + 948
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lb != 0 {
		goto dU
	}
	lf = 0
	m.StepsLeft = b - 1
	vN = Fn3351(m, H, c+175, lf)
	a = m.M
	b = m.StepsLeft
	if vN == lf {
		goto d
	}
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	f7 = vO
dV:
	if f7&255 != 8 {
		cM = f7
		cN = 1
		goto G
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lg != 0 {
		goto dW
	}
	lk = 0
	m.StepsLeft = b - 1
	vQ = Fn3351(m, H, c+175, lk)
	a = m.M
	b = m.StepsLeft
	if vQ == lk {
		goto d
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	ll = vR
dX:
	if ll&255 == 64 {
		goto dY
	}
	we = *(*int32)(unsafe.Add(a, uint32(l0)))
	wf = *(*int32)(unsafe.Add(a, uint32(we)+4))
	m.StepsLeft = b - 1
	wg = m.T0[wf].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(wg)+29)))
	if wh&2 != 0 {
		goto dZ
	}
d0:
	wj = *(*int32)(unsafe.Add(a, uint32(l0)))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+4))
	m.StepsLeft = b - 1
	wl = m.T0[wk].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(wl)+29)))
	if wm&4 != 0 {
		goto d1
	}
d2:
	if uint32(gg) <= 125 {
		goto d3
	}
	ln = 8573029
d4:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ln
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+160, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
dg:
	m.StepsLeft = b - 1
	vE = Fn2612(m, cE, 16)
	a = m.M
	b = m.StepsLeft
	f6 = vE
	goto dh
d:
	h = 0
	goto b
dU:
	lc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lb - lc
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ld = (vM + lc) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ld
	le = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ld<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(le)
	f7 = le
	goto dV
G:
	lt = 0
	if base.B2i32(l4 == lt)|base.B2i32(cM&255 != 15) == lt {
		goto d5
	}
	ma = cM & 255
	if uint32(ma) <= 125 {
		goto d6
	}
	mb = 8573029
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = mb
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c+144, 1)
	a = m.M
	b = m.StepsLeft
	goto d
dW:
	lh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lg - lh
	vP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	li = (vP + lh) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = li
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+li<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lj)
	ll = lj
	goto dX
dY:
	vS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	te = *(*int64)(unsafe.Add(a, uint32(cD+vS<<5)))
	vT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+8))
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(vU)+5)))
	if vV&2 == 0 {
		goto d8
	}
	cG = 16
	cH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(cH)+32))
	if uint32(vW) < uint32(cG) {
		goto d9
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if cI == 0 {
		goto av
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	f9 = (0-f8)&7 + f8
	ga = f9 + cG
	vY = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if base.B2i32(uint32(vY) < uint32(ga))|base.B2i32(uint32(ga) < uint32(f8)) != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = ga
	if f9 != 0 {
		Y = f9
		goto aw
	}
av:
	m.StepsLeft = b - 1
	vZ = Fn2611(m, cH, cG)
	a = m.M
	b = m.StepsLeft
	gb = vZ
ea:
	if gb != 0 {
		Y = gb
		goto aw
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(t)))
	v1 = 1
	*(*uint8)(unsafe.Add(a, uint32(v0)+73)) = uint8(v1)
	Y = 0
aw:
	if Y == 0 {
		goto d
	}
	v2 = 1108
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(v2)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = te
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	v4 = v3 & 248
	*(*uint8)(unsafe.Add(a, uint32(Y)+2)) = uint8(v4)
	cJ = 24
	cK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v5 = *(*int32)(unsafe.Add(a, uint32(cK)+32))
	if uint32(v5) < uint32(cJ) {
		goto eb
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto ax
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	gd = (0-gc)&7 + gc
	ge = gd + cJ
	v7 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if base.B2i32(uint32(v7) < uint32(ge))|base.B2i32(uint32(ge) < uint32(gc)) != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = ge
	if gd != 0 {
		I = gd
		goto ay
	}
ax:
	m.StepsLeft = b - 1
	v8 = Fn2611(m, cK, cJ)
	a = m.M
	b = m.StepsLeft
	gf = v8
ec:
	if gf != 0 {
		I = gf
		goto ay
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(t)))
	wa = 1
	*(*uint8)(unsafe.Add(a, uint32(v9)+73)) = uint8(wa)
	I = 0
ay:
	if I == 0 {
		goto d
	}
	M9 = int64(*(*uint32)(unsafe.Add(a, uint32(X)+4)))
	Na = int64(*(*uint32)(unsafe.Add(a, uint32(Y)+8)))
	wb = 1112
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(wb)
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	wd = wc & 248
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(wd)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = M9 | Na<<32
	bz = I
	goto j
d8:
	lm = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(te), 231, lm)
	a = m.M
	b = m.StepsLeft
	h = lm
	goto b
d9:
	m.StepsLeft = b - 1
	vX = Fn2612(m, cH, cG)
	a = m.M
	b = m.StepsLeft
	gb = vX
	goto ea
eb:
	m.StepsLeft = b - 1
	v6 = Fn2612(m, cK, cJ)
	a = m.M
	b = m.StepsLeft
	gf = v6
	goto ec
az:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lo != 0 {
		goto ed
	}
	ls = 0
	m.StepsLeft = b - 1
	wp = Fn3351(m, H, c+175, ls)
	a = m.M
	b = m.StepsLeft
	if wp == ls {
		goto d
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	cM = wq
	cN = gh
	goto G
dZ:
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	if wi == 68 {
		gh = 0
		goto az
	}
	goto d0
d1:
	if gg == 60 {
		gh = 2
		goto az
	}
	goto d2
d3:
	wn = *(*int32)(unsafe.Add(a, uint32(gg<<2)+uint32(_consts[0])))
	ln = wn
	goto d4
ed:
	lp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lo - lp
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lq = (wo + lp) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lq
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+lq<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lr)
	cM = lr
	cN = gh
	goto G
d5:
	cO = 0
	m.StepsLeft = b - 1
	gi = Fn2839(m, l0, cO, l1, 1, cO, cO)
	a = m.M
	b = m.StepsLeft
	if gi == cO {
		goto d
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lu != 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	wr = Fn3351(m, H, c+175, 1)
	a = m.M
	b = m.StepsLeft
	if wr == 0 {
		goto d
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	lx = 1
	ly = ws + lx
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ly
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lz = (wt - lx) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lz
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	gj = ly
	lA = wu
	lB = lz
ef:
	lC = 0
	if base.B2i32(cN == lC)|base.B2i32(lA&255 != 3) == lC {
		goto eg
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	tg = *(*int64)(unsafe.Add(a, uint32(cD+w0<<5)))
	cT = 16
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	w1 = *(*int32)(unsafe.Add(a, uint32(cU)+32))
	if uint32(w1) < uint32(cT) {
		goto eh
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if cV == 0 {
		goto aA
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	gv = (0-gu)&7 + gu
	gw = gv + cT
	w3 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if base.B2i32(uint32(w3) < uint32(gw))|base.B2i32(uint32(gw) < uint32(gu)) != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = gw
	if gv != 0 {
		aq = gv
		goto aB
	}
aA:
	m.StepsLeft = b - 1
	w4 = Fn2611(m, cU, cT)
	a = m.M
	b = m.StepsLeft
	gx = w4
ei:
	if gx != 0 {
		aq = gx
		goto aB
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(t)))
	w6 = 1
	*(*uint8)(unsafe.Add(a, uint32(w5)+73)) = uint8(w6)
	aq = 0
aB:
	if aq == 0 {
		goto d
	}
	w7 = 1108
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(w7)
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	w9 = w8 & 248
	*(*uint8)(unsafe.Add(a, uint32(aq)+2)) = uint8(w9)
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = tg&-4294967296 | int64(uint64(tg)>>32)
	bE = aq
H:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lY != 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	xb = Fn3351(m, H, c+176, 2)
	a = m.M
	b = m.StepsLeft
	if xb == 0 {
		goto d
	}
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	l9 = xc
ek:
	if l9&255 != 16 {
		goto el
	}
	cW = 24
	cX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	xd = *(*int32)(unsafe.Add(a, uint32(cX)+32))
	if uint32(xd) < uint32(cW) {
		goto em
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if cY == 0 {
		goto aC
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	gz = (0-gy)&7 + gy
	gA = gz + cW
	xf = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if base.B2i32(uint32(xf) < uint32(gA))|base.B2i32(uint32(gA) < uint32(gy)) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = gA
	if gz != 0 {
		A = gz
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	xg = Fn2611(m, cX, cW)
	a = m.M
	b = m.StepsLeft
	gB = xg
en:
	if gB != 0 {
		A = gB
		goto aD
	}
	xh = *(*int32)(unsafe.Add(a, uint32(t)))
	xi = 1
	*(*uint8)(unsafe.Add(a, uint32(xh)+73)) = uint8(xi)
	A = 0
aD:
	if A == 0 {
		goto d
	}
	Nb = int64(*(*uint32)(unsafe.Add(a, uint32(gi)+4)))
	Nc = int64(*(*uint32)(unsafe.Add(a, uint32(bE)+8)))
	xj = 1114
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(xj)
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gi
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	xl = xk & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(xl)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = Nb | Nc<<32
	cZ = 28
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(c0)+32))
	if uint32(xm) < uint32(cZ) {
		goto eo
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 == 0 {
		goto aE
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	gD = (0-gC)&7 + gC
	gE = gD + cZ
	xo = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if base.B2i32(uint32(xo) < uint32(gE))|base.B2i32(uint32(gE) < uint32(gC)) != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = gE
	if gD != 0 {
		B = gD
		goto aF
	}
aE:
	m.StepsLeft = b - 1
	xp = Fn2611(m, c0, cZ)
	a = m.M
	b = m.StepsLeft
	gF = xp
ep:
	if gF != 0 {
		B = gF
		goto aF
	}
	xq = *(*int32)(unsafe.Add(a, uint32(t)))
	xr = 1
	*(*uint8)(unsafe.Add(a, uint32(xq)+73)) = uint8(xr)
	B = 0
aF:
	if B == 0 {
		goto d
	}
	Nd = int64(*(*uint32)(unsafe.Add(a, uint32(X)+4)))
	Ne = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	xs = 1113
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(xs)
	*(*uint8)(unsafe.Add(a, uint32(B)+24)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	xu = xt & 248
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(xu)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = Nd | Ne<<32
	bz = B
	goto j
ee:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(lv+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lw)
	gj = lu
	lA = lw
	lB = lv
	goto ef
eg:
	if gj != 0 {
		goto eq
	}
	lG = c + 176
	m.StepsLeft = b - 1
	wv = Fn3351(m, H, lG, 1)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if wv == 0 {
		gl = lH
		goto aG
	}
	gk = lH
	lI = lG
er:
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if ww == 3 {
		gl = gk
		goto aG
	}
	lJ = 1
	lK = gk + lJ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lK
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (wx - lJ) & 3
	gl = lK
aG:
	if gl != 0 {
		goto es
	}
	m.StepsLeft = b - 1
	wz = Fn3351(m, H, c+175, 1)
	a = m.M
	b = m.StepsLeft
	if wz == 0 {
		goto d
	}
	wA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	lM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = wA + lM
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (wB - lM) & 3
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	lN = wC
et:
	if lN&255 != 16 {
		goto eu
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	tf = *(*int64)(unsafe.Add(a, uint32(cD+wQ<<5)))
	cQ = 16
	cR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	if uint32(wR) < uint32(cQ) {
		goto ev
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cS == 0 {
		goto aH
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	gr = (0-gq)&7 + gq
	gs = gr + cQ
	wT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if base.B2i32(uint32(wT) < uint32(gs))|base.B2i32(uint32(gs) < uint32(gq)) != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = gs
	if gr != 0 {
		ap = gr
		goto aI
	}
aH:
	m.StepsLeft = b - 1
	wU = Fn2611(m, cR, cQ)
	a = m.M
	b = m.StepsLeft
	gt = wU
ew:
	if gt != 0 {
		ap = gt
		goto aI
	}
	wV = *(*int32)(unsafe.Add(a, uint32(t)))
	wW = 1
	*(*uint8)(unsafe.Add(a, uint32(wV)+73)) = uint8(wW)
	ap = 0
aI:
	if ap == 0 {
		goto d
	}
	wX = 1108
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(wX)
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	wZ = wY & 248
	*(*uint8)(unsafe.Add(a, uint32(ap)+2)) = uint8(wZ)
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = tf&-4294967296 | int64(uint64(tf)>>32)
	bE = ap
	goto H
eq:
	lD = 1
	lE = gj - lD
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lE
	lF = (lB + lD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = lF
	gk = lE
	lI = l0 + lF<<5 + 624
	goto er
es:
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(wy+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lL)
	lN = lL
	goto et
eu:
	cP = 0
	m.StepsLeft = b - 1
	gm = Fn2839(m, l0, cP, l1, 1, cP, cP)
	a = m.M
	b = m.StepsLeft
	if gm == cP {
		goto d
	}
	lO = c + 175
	ba = H - 948
	wD = *(*int32)(unsafe.Add(a, uint32(ba)+756))
	if wD != 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	wG = Fn3351(m, H, lO, 1)
	a = m.M
	b = m.StepsLeft
	if wG != 0 {
		goto ey
	}
	lQ = 0
ez:
	lR = lQ
eA:
	if lR == 0 {
		goto d
	}
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	if wJ != 3 {
		bE = gm
		goto H
	}
	wK = m.G0
	gp = wK - 16
	m.G0 = gp
	ao = H - 948
	lS = *(*int32)(unsafe.Add(a, uint32(ao)+756))
	if lS != 0 {
		goto eB
	}
	lV = gp + 15
	m.StepsLeft = b - 1
	wM = Fn3351(m, H, lV, 1)
	a = m.M
	b = m.StepsLeft
	if wM == 0 {
		goto aJ
	}
	lW = lV
eC:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	if wN == 3 {
		goto aJ
	}
	wO = *(*int32)(unsafe.Add(a, uint32(ao)+756))
	lX = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+756)) = wO + lX
	wP = *(*int32)(unsafe.Add(a, uint32(ao)+752))
	*(*int32)(unsafe.Add(a, uint32(ao)+752)) = (wP - lX) & 3
aJ:
	m.G0 = gp + 16
	bE = gm
	goto H
ex:
	wE = *(*int32)(unsafe.Add(a, uint32(ba)+752))
	lP = 1
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(ba+(wE+lP)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(lO))) = uint8(wF)
	lR = lP
	goto eA
ey:
	wH = *(*int32)(unsafe.Add(a, uint32(ba)+756))
	gn = 1
	*(*int32)(unsafe.Add(a, uint32(ba)+756)) = wH + gn
	wI = *(*int32)(unsafe.Add(a, uint32(ba)+752))
	*(*int32)(unsafe.Add(a, uint32(ba)+752)) = (wI - gn) & 3
	lQ = gn
	goto ez
eB:
	lT = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+756)) = lS - lT
	wL = *(*int32)(unsafe.Add(a, uint32(ao)+752))
	lU = (wL + lT) & 3
	*(*int32)(unsafe.Add(a, uint32(ao)+752)) = lU
	lW = ao + lU<<5 + 624
	goto eC
ev:
	m.StepsLeft = b - 1
	wS = Fn2612(m, cR, cQ)
	a = m.M
	b = m.StepsLeft
	gt = wS
	goto ew
eh:
	m.StepsLeft = b - 1
	w2 = Fn2612(m, cU, cT)
	a = m.M
	b = m.StepsLeft
	gx = w2
	goto ei
ej:
	lZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lY - lZ
	xa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	l7 = (xa + lZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = l7
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l7<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(l8)
	l9 = l8
	goto ek
el:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
em:
	m.StepsLeft = b - 1
	xe = Fn2612(m, cX, cW)
	a = m.M
	b = m.StepsLeft
	gB = xe
	goto en
eo:
	m.StepsLeft = b - 1
	xn = Fn2612(m, c0, cZ)
	a = m.M
	b = m.StepsLeft
	gF = xn
	goto ep
d6:
	xv = *(*int32)(unsafe.Add(a, uint32(ma<<2)+uint32(_consts[0])))
	mb = xv
	goto d7
c7:
	switch ai - 9 {
	case 0:
		goto eD
	default:
	case 2:
		goto eE
	case 4:
		goto eF
	case 6:
		goto eG
	case 10:
		goto eH
	case 11:
		goto eI
	case 12:
		goto eJ
	case 13:
		goto eK
	case 14:
		goto eL
	case 15:
		goto eM
	case 16:
		goto eN
	case 17:
		goto eO
	case 18:
		goto eP
	case 19:
		goto eQ
	case 20:
		goto eR
	case 44:
		goto eS
	}
	if base.B2i32(ai == 17)|base.B2i32(uint32((ai-56)&255) < 16) == 0 {
		goto eT
	}
	if ai != 57 {
		goto u
	}
	iB = l0 + 624
	Ht = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qL = iB + Ht<<5
	b0 = l0 + 948
	Hu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Hu == 0 {
		goto aK
	}
	qM = c + 176
	iC = l0 + 88
	qN = *(*int32)(unsafe.Add(a, uint32(qL)+8))
	Hv = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	qO = 0
	Hw = *(*int32)(unsafe.Add(a, uint32(iC)+528))
	ej = Hv - Hw
	qP = ej + 1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	if uint32(qP) < uint32(iD) {
		goto eU
	}
	qS = qO
	qT = qO
eV:
	*(*uint8)(unsafe.Add(a, uint32(qM)+1)) = uint8(qT)
	*(*uint8)(unsafe.Add(a, uint32(qM))) = uint8(qS)
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+177)))
	if Hz == 0 {
		goto eW
	}
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if HA == 0 {
		goto aK
	}
	HB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(iB+(HB+1)&3<<5))))
	rb = HC
eX:
	if rb&255 != 29 {
		goto u
	}
	HS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	HT = *(*int32)(unsafe.Add(a, uint32(l0+HS<<5+628)))
	HU = m.G0
	iP = HU - 16
	m.G0 = iP
	aD = b0 - 948
	rc = *(*int32)(unsafe.Add(a, uint32(aD)+756))
	if rc != 0 {
		goto eY
	}
	rf = iP + 15
	m.StepsLeft = b - 1
	HW = Fn3351(m, b0, rf, 0)
	a = m.M
	b = m.StepsLeft
	if HW == 0 {
		goto aL
	}
	rg = rf
eZ:
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(rg))))
	if HX == 29 {
		goto aL
	}
	HY = *(*int32)(unsafe.Add(a, uint32(aD)+756))
	rh = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+756)) = HY + rh
	HZ = *(*int32)(unsafe.Add(a, uint32(aD)+752))
	*(*int32)(unsafe.Add(a, uint32(aD)+752)) = (HZ - rh) & 3
aL:
	m.G0 = iP + 16
	m.StepsLeft = b - 1
	H0 = Fn2889(m, l0, HT, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = H0
	goto a
eD:
	if l2 != 0 {
		goto e0
	}
	aL = 0
	r3 = 948
	a5 = l0 + r3
	r4 = c + 176
	ce = a5 - r3
	r5 = *(*int32)(unsafe.Add(a, uint32(ce)+756))
	if r5 != 0 {
		goto e1
	}
	m.StepsLeft = b - 1
	KG = Fn3351(m, a5, r4, aL)
	a = m.M
	b = m.StepsLeft
	r7 = KG
e2:
	if r7 == 0 {
		e = aL
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	switch bm - 11 {
	case 0, 2:
		goto e3
	default:
	}
	if base.B2i32(uint32((bm-56)&255) < 16)|base.B2i32(uint32(bm-73) < 6)|base.B2i32(bm == 17) != 0 {
		goto aM
	}
	if uint32(bm) <= 125 {
		goto e4
	}
	r8 = 8573029
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = r8
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8511477
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+96, 1)
	a = m.M
	b = m.StepsLeft
	e = aL
	goto a
eP:
	Kt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NU = *(*int64)(unsafe.Add(a, uint32(l0+Kt<<5+628)))
	r2 = l0 + 920
	e4 = 16
	e5 = *(*int32)(unsafe.Add(a, uint32(r2)+4))
	Ku = *(*int32)(unsafe.Add(a, uint32(e5)+32))
	if uint32(Ku) < uint32(e4) {
		goto e6
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e6 == 0 {
		goto aN
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	jN = (0-jM)&7 + jM
	jO = jN + e4
	Kw = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if base.B2i32(uint32(Kw) < uint32(jO))|base.B2i32(uint32(jO) < uint32(jM)) != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = jO
	if jN != 0 {
		aK = jN
		goto aO
	}
aN:
	m.StepsLeft = b - 1
	Kx = Fn2611(m, e5, e4)
	a = m.M
	b = m.StepsLeft
	jP = Kx
e7:
	if jP != 0 {
		aK = jP
		goto aO
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(r2)))
	Kz = 1
	*(*uint8)(unsafe.Add(a, uint32(Ky)+73)) = uint8(Kz)
	aK = 0
aO:
	if aK == 0 {
		goto e8
	}
	KA = 1044
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(KA)
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+4)) = NU
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	KC = KB & 248
	*(*uint8)(unsafe.Add(a, uint32(aK)+2)) = uint8(KC)
	e = aK
	goto a
eQ:
	jB = 0
	JS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JT = *(*int32)(unsafe.Add(a, uint32(JS)+8))
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(JT)+32)))
	if JU&254 == 2 {
		goto e9
	}
	r0 = jB
fa:
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NT = *(*int64)(unsafe.Add(a, uint32(l0+Kj<<5+628)))
	r1 = l0 + 920
	e1 = 20
	e2 = *(*int32)(unsafe.Add(a, uint32(r1)+4))
	Kk = *(*int32)(unsafe.Add(a, uint32(e2)+32))
	if uint32(Kk) < uint32(e1) {
		goto fb
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	if e3 == 0 {
		goto aP
	}
	jI = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	jJ = (0-jI)&7 + jI
	jK = jJ + e1
	Km = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if base.B2i32(uint32(Km) < uint32(jK))|base.B2i32(uint32(jK) < uint32(jI)) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = jK
	if jJ != 0 {
		af = jJ
		goto aQ
	}
aP:
	m.StepsLeft = b - 1
	Kn = Fn2611(m, e2, e1)
	a = m.M
	b = m.StepsLeft
	jL = Kn
fc:
	if jL != 0 {
		af = jL
		goto aQ
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(r1)))
	Kp = 1
	*(*uint8)(unsafe.Add(a, uint32(Ko)+73)) = uint8(Kp)
	af = 0
aQ:
	if af == 0 {
		e = jB
		goto a
	}
	Kq = 1046
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(Kq)
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = r0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = NT
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	Ks = Kr & 248
	*(*uint8)(unsafe.Add(a, uint32(af)+2)) = uint8(Ks)
	e = af
	goto a
eO:
	JI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NQ = *(*int64)(unsafe.Add(a, uint32(l0+JI<<5+628)))
	rX = l0 + 920
	eU = 16
	eV = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	JJ = *(*int32)(unsafe.Add(a, uint32(eV)+32))
	if uint32(JJ) < uint32(eU) {
		goto fd
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	if eW == 0 {
		goto aR
	}
	jx = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	jy = (0-jx)&7 + jx
	jz = jy + eU
	JL = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	if base.B2i32(uint32(JL) < uint32(jz))|base.B2i32(uint32(jz) < uint32(jx)) != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = jz
	if jy != 0 {
		aH = jy
		goto aS
	}
aR:
	m.StepsLeft = b - 1
	JM = Fn2611(m, eV, eU)
	a = m.M
	b = m.StepsLeft
	jA = JM
fe:
	if jA != 0 {
		aH = jA
		goto aS
	}
	JN = *(*int32)(unsafe.Add(a, uint32(rX)))
	JO = 1
	*(*uint8)(unsafe.Add(a, uint32(JN)+73)) = uint8(JO)
	aH = 0
aS:
	if aH == 0 {
		goto ff
	}
	JP = 1043
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(JP)
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+4)) = NQ
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	JR = JQ & 248
	*(*uint8)(unsafe.Add(a, uint32(aH)+2)) = uint8(JR)
	e = aH
	goto a
eN:
	Jy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NP = *(*int64)(unsafe.Add(a, uint32(l0+Jy<<5+628)))
	rW = l0 + 920
	eR = 16
	eS = *(*int32)(unsafe.Add(a, uint32(rW)+4))
	Jz = *(*int32)(unsafe.Add(a, uint32(eS)+32))
	if uint32(Jz) < uint32(eR) {
		goto fg
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eT == 0 {
		goto aT
	}
	jt = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	ju = (0-jt)&7 + jt
	jv = ju + eR
	JB = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	if base.B2i32(uint32(JB) < uint32(jv))|base.B2i32(uint32(jv) < uint32(jt)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = jv
	if ju != 0 {
		aG = ju
		goto aU
	}
aT:
	m.StepsLeft = b - 1
	JC = Fn2611(m, eS, eR)
	a = m.M
	b = m.StepsLeft
	jw = JC
fh:
	if jw != 0 {
		aG = jw
		goto aU
	}
	JD = *(*int32)(unsafe.Add(a, uint32(rW)))
	JE = 1
	*(*uint8)(unsafe.Add(a, uint32(JD)+73)) = uint8(JE)
	aG = 0
aU:
	if aG == 0 {
		goto fi
	}
	JF = 1042
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(JF)
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = NP
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	JH = JG & 248
	*(*uint8)(unsafe.Add(a, uint32(aG)+2)) = uint8(JH)
	e = aG
	goto a
eJ:
	m.StepsLeft = b - 1
	Jx = Fn2762(m, l0)
	a = m.M
	b = m.StepsLeft
	e = Jx
	goto a
eH:
	Jm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jo = l0 + Jm<<5
	Jn = *(*int32)(unsafe.Add(a, uint32(jo)+648))
	N8 = *(*float64)(unsafe.Add(a, uint32(jo)+640))
	rV = l0 + 920
	eO = 32
	eP = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	Jo = *(*int32)(unsafe.Add(a, uint32(eP)+32))
	if uint32(Jo) < uint32(eO) {
		goto fj
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if eQ == 0 {
		goto aV
	}
	jp = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	jq = (0-jp)&7 + jp
	jr = jq + eO
	Jq = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if base.B2i32(uint32(Jq) < uint32(jr))|base.B2i32(uint32(jr) < uint32(jp)) != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = jr
	if jq != 0 {
		R = jq
		goto aW
	}
aV:
	m.StepsLeft = b - 1
	Jr = Fn2611(m, eP, eO)
	a = m.M
	b = m.StepsLeft
	js = Jr
fk:
	if js != 0 {
		R = js
		goto aW
	}
	Js = *(*int32)(unsafe.Add(a, uint32(rV)))
	Jt = 1
	*(*uint8)(unsafe.Add(a, uint32(Js)+73)) = uint8(Jt)
	R = 0
aW:
	if R == 0 {
		goto fl
	}
	Ju = 1034
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(Ju)
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	Jw = Jv & 248
	*(*uint8)(unsafe.Add(a, uint32(R)+2)) = uint8(Jw)
	NO = *(*int64)(unsafe.Add(a, uint32(jo+624)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = Jn
	*(*float64)(unsafe.Add(a, uint32(R)+16)) = N8
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = NO
	e = R
	goto a
eM:
	IA = m.G0
	o = IA - 48
	m.G0 = o
	IB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rt = l0 + IB<<5
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+640)))
	IC = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	bu = l0 + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(rt)+628))
	bl = *(*int32)(unsafe.Add(a, uint32(bu)+532))
	Q = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if uint32(bl) < uint32(Q) {
		goto fm
	}
	m.StepsLeft = b - 1
	Fn10874(m, bl, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	Hh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qH = l0 + Hh<<5
	NG = *(*int64)(unsafe.Add(a, uint32(qH+628)))
	Hi = *(*int32)(unsafe.Add(a, uint32(qH+640)))
	qI = l0 + 920
	eg = 24
	eh = *(*int32)(unsafe.Add(a, uint32(qI)+4))
	Hj = *(*int32)(unsafe.Add(a, uint32(eh)+32))
	if uint32(Hj) < uint32(eg) {
		goto fn
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if ei == 0 {
		goto aX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	iy = (0-ix)&7 + ix
	iz = iy + eg
	Hl = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if base.B2i32(uint32(Hl) < uint32(iz))|base.B2i32(uint32(iz) < uint32(ix)) != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = iz
	if iy != 0 {
		N = iy
		goto aY
	}
aX:
	m.StepsLeft = b - 1
	Hm = Fn2611(m, eh, eg)
	a = m.M
	b = m.StepsLeft
	iA = Hm
fo:
	if iA != 0 {
		N = iA
		goto aY
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(qI)))
	Ho = 1
	*(*uint8)(unsafe.Add(a, uint32(Hn)+73)) = uint8(Ho)
	N = 0
aY:
	if N == 0 {
		goto fp
	}
	Hp = 1036
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(Hp)
	qJ = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+20)) = uint8(qJ)
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = Hi
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = qJ
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = NG
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	Hr = Hq & 248
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(Hr)
	e = N
	goto a
eL:
	qC = 0
	qD = 948
	m.StepsLeft = b - 1
	G5 = Fn11115(m, l0+qD, qD)
	a = m.M
	b = m.StepsLeft
	if G5 == 0 {
		e = qC
		goto a
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qE = l0 + G6<<5
	NF = *(*int64)(unsafe.Add(a, uint32(qE+628)))
	G7 = *(*int32)(unsafe.Add(a, uint32(qE+640)))
	qF = l0 + 920
	ed = 24
	ee = *(*int32)(unsafe.Add(a, uint32(qF)+4))
	G8 = *(*int32)(unsafe.Add(a, uint32(ee)+32))
	if uint32(G8) < uint32(ed) {
		goto fq
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if ef == 0 {
		goto aZ
	}
	it = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	iu = (0-it)&7 + it
	iv = iu + ed
	Ha = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	if base.B2i32(uint32(Ha) < uint32(iv))|base.B2i32(uint32(iv) < uint32(it)) != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = iv
	if iu != 0 {
		L = iu
		goto a0
	}
aZ:
	m.StepsLeft = b - 1
	Hb = Fn2611(m, ee, ed)
	a = m.M
	b = m.StepsLeft
	iw = Hb
fr:
	if iw != 0 {
		L = iw
		goto a0
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(qF)))
	Hd = 1
	*(*uint8)(unsafe.Add(a, uint32(Hc)+73)) = uint8(Hd)
	L = 0
a0:
	if L == 0 {
		e = qC
		goto a
	}
	He = 1038
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(He)
	qG = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+20)) = uint8(qG)
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = G7
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = qG
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = NF
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	Hg = Hf & 248
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(Hg)
	e = L
	goto a
eK:
	qm = 0
	Gk = m.G0
	d4 = Gk - 16
	m.G0 = d4
	qn = 948
	qo = l0 + qn
	m.StepsLeft = b - 1
	Gl = Fn11115(m, qo, qn)
	a = m.M
	b = m.StepsLeft
	if Gl == 0 {
		bg = qm
		goto k
	}
	qp = l0 + 628
	Gm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qq = Gm << 5
	ND = *(*int64)(unsafe.Add(a, uint32(qp+qq)))
	qr = l0 + 640
	Gn = *(*int32)(unsafe.Add(a, uint32(qr+qq)))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Go = *(*int32)(unsafe.Add(a, uint32(d5)+32))
	if uint32(Go) <= 23 {
		goto fs
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if d6 == 0 {
		goto a1
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	ii = (0-ih)&7 + ih
	ij = ii + 24
	Gq = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	if base.B2i32(uint32(Gq) < uint32(ij))|base.B2i32(uint32(ij) < uint32(ih)) != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = ij
	if ii != 0 {
		z = ii
		goto a2
	}
a1:
	m.StepsLeft = b - 1
	Gr = Fn2611(m, d5, 24)
	a = m.M
	b = m.StepsLeft
	ik = Gr
ft:
	if ik != 0 {
		z = ik
		goto a2
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Gt = 1
	*(*uint8)(unsafe.Add(a, uint32(Gs)+73)) = uint8(Gt)
	bg = qm
k:
	m.G0 = d4 + 16
	e = bg
	goto a
eG:
	bW = l0 + 948
	FK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if FK != 0 {
		goto fu
	}
	p0 = 0
	m.StepsLeft = b - 1
	FM = Fn3351(m, bW, c+176, 1)
	a = m.M
	b = m.StepsLeft
	if FM == p0 {
		e = p0
		goto a
	}
	FN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	p1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = FN + p1
	FO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (FO - p1) & 3
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	p2 = FP
fv:
	if p2&255 == 16 {
		goto fw
	}
	bX = 0
	m.StepsLeft = b - 1
	d3 = Fn2838(m, l0, bX, l1, bX, l5, 1)
	a = m.M
	b = m.StepsLeft
	if d3 == bX {
		e = bX
		goto a
	}
	qf = 16
	Ge = m.G0
	bY = Ge - qf
	m.G0 = bY
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if qg != 0 {
		goto fx
	}
	m.StepsLeft = b - 1
	Gg = Fn3351(m, l0+948, bY+15, 2)
	a = m.M
	b = m.StepsLeft
	if Gg == 0 {
		goto fy
	}
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+15)))
	qk = Gh
fz:
	if qf == qk {
		goto fA
	}
	ql = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 272, ql)
	a = m.M
	b = m.StepsLeft
	ig = ql
a3:
	m.G0 = bY + 16
	if ig == 0 {
		e = bX
		goto a
	}
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+2)))
	Gj = Gi | 1
	*(*uint8)(unsafe.Add(a, uint32(d3)+2)) = uint8(Gj)
	e = d3
	goto a
eF:
	z8 = m.G0
	f = z8 - 96
	m.G0 = f
	aV = l0 + 628
	z9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kr = int64(*(*uint32)(unsafe.Add(a, uint32(aV+z9<<5))))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Aa = *(*int32)(unsafe.Add(a, uint32(df)+32))
	if uint32(Aa) <= 31 {
		goto fB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if dg == 0 {
		goto a4
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	g4 = (0-g3)&7 + g3
	g5 = g4 + 32
	Ac = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if base.B2i32(uint32(Ac) < uint32(g5))|base.B2i32(uint32(g5) < uint32(g3)) != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = g5
	if g4 != 0 {
		d = g4
		goto a5
	}
a4:
	m.StepsLeft = b - 1
	Ad = Fn2611(m, df, 32)
	a = m.M
	b = m.StepsLeft
	g6 = Ad
fC:
	if g6 != 0 {
		d = g6
		goto a5
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Af = 1
	*(*uint8)(unsafe.Add(a, uint32(Ae)+73)) = uint8(Af)
	y = 0
f:
	m.G0 = f + 96
	e = y
	goto a
eE:
	u = m.G0
	i = u + -64
	m.G0 = i
	bF = l0 + 628
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kq = int64(*(*uint32)(unsafe.Add(a, uint32(bF+xE<<5))))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	xF = *(*int32)(unsafe.Add(a, uint32(c3)+32))
	if uint32(xF) <= 31 {
		goto fD
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4 == 0 {
		goto a6
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	gL = (0-gK)&7 + gK
	gM = gL + 32
	xH = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if base.B2i32(uint32(xH) < uint32(gM))|base.B2i32(uint32(gM) < uint32(gK)) != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = gM
	if gL != 0 {
		g = gL
		goto a7
	}
a6:
	m.StepsLeft = b - 1
	xI = Fn2611(m, c3, 32)
	a = m.M
	b = m.StepsLeft
	gN = xI
fE:
	if gN != 0 {
		g = gN
		goto a7
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	xK = 1
	*(*uint8)(unsafe.Add(a, uint32(xJ)+73)) = uint8(xK)
e:
	de = 0
I:
	m.G0 = i - -64
	e = de
	goto a
eS:
	m.StepsLeft = b - 1
	xD = Fn2861(m, l0, l1, 1, 0)
	a = m.M
	b = m.StepsLeft
	e = xD
	goto a
eR:
	xA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	xB = *(*int32)(unsafe.Add(a, uint32(l0+xA<<5+628)))
	m.StepsLeft = b - 1
	xC = Fn2889(m, l0, xB, l6, 0)
	a = m.M
	b = m.StepsLeft
	e = xC
	goto a
a8:
	z7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Nk = int64(*(*uint32)(unsafe.Add(a, uint32(bF+z7<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(Nk)
	de = g
	goto I
a7:
	xL = 1023
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(xL)
	th = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = th
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = th
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 16
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	xN = xM & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(xN)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = kq<<32 | kq + 4294967296
	aS = l0 + 948
	me = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if me != 0 {
		goto fF
	}
	mi = 0
	m.StepsLeft = b - 1
	xP = Fn3351(m, aS, u+-9, 1)
	a = m.M
	b = m.StepsLeft
	if xP == mi {
		de = mi
		goto I
	}
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+55)))
	mj = xQ
fG:
	if mj&255 == 12 {
		goto fH
	}
	xS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = xS + mk
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (xT - mk) & 3
	ml = l0 + 628
	bG = l0 + 624
	mm = 268435453
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if mn != 0 {
		goto fJ
	}
	m.StepsLeft = b - 1
	xU = Fn3351(m, aS, u+-10, 1)
	a = m.M
	b = m.StepsLeft
	if xU == 0 {
		goto e
	}
	xV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mq = 1
	mr = xV + mq
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mr
	xW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ms = (xW - mq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ms
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	bb = mr
	bH = ms
	mt = xX
fK:
	switch mt&255 - 3 {
	case 0:
		goto fL
	default:
	case 6:
		goto fM
	case 9:
		gZ = bb
		nc = bH
		goto fN
	}
	if bb == 0 {
		goto fO
	}
	mU = bH
fP:
	tk = *(*int64)(unsafe.Add(a, uint32(ml+(mU<<5+32)&96)))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bK
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bK
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l0
	m.StepsLeft = b - 1
	v = Fn2839(m, l0, bK, l1, 1, u+-40, bK)
	a = m.M
	b = m.StepsLeft
	if v == bK {
		goto e
	}
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if y3 != 1148 {
		goto a9
	}
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if y4&1 != 0 {
		goto a9
	}
	if l5 == 0 {
		goto fQ
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if y9 != 1 {
		goto ba
	}
	za = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if za == 1 {
		goto ba
	}
	Nh = *(*int64)(unsafe.Add(a, uint32(i)+44))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = Nh
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
ba:
	zb = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if zb != 1 {
		goto v
	}
	zc = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if zc == 1 {
		goto v
	}
	Ni = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Ni
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
v:
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	m2 = zE - 1023
	if 22 < uint32(m2) {
		goto bb
	}
	m3 = int32(1) << (uint(m2) % 32)
	if m3&7907328 != 0 {
		goto bc
	}
	if m3&17 == 0 {
		goto bb
	}
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if zF&2 == 0 {
		goto bc
	}
bb:
	zG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = zG | 2
bc:
	zH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = zH
	zI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(zI))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v + 12
	zJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = zJ + 1
fR:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if m4 != 0 {
		goto fS
	}
	m7 = u + -40
	m.StepsLeft = b - 1
	zL = Fn3351(m, aS, m7, 1)
	a = m.M
	b = m.StepsLeft
	if zL == 0 {
		goto e
	}
	m8 = m7
fT:
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(m8))))
	if zM == 3 {
		goto fU
	}
	zN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	m9 = 1
	na = zN + m9
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = na
	zO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nb = (zO - m9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nb
	gZ = na
	nc = nb
fN:
	if gZ == 0 {
		goto fV
	}
	nd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gZ - nd
	ne = (nc + nd) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ne
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(bG+ne<<5))))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(nf)
	ni = nf
fW:
	if ni&255 == 12 {
		goto a8
	}
	nj = base.I32_wrap_i64(kq)
	bM = m.G0
	bc = bM + -64
	m.G0 = bc
	m.StepsLeft = b - 1
	C = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto fX
	}
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1
	nk = C + 12
	*(*int32)(unsafe.Add(a, uint32(C))) = nk
	m.StepsLeft = b - 1
	bN = Fn3273(m, l0+88, nj)
	a = m.M
	b = m.StepsLeft
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(nl) <= uint32(bN) {
		goto fY
	}
	zW = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	nm = zW + bN
	zX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	zY = *(*int32)(unsafe.Add(a, uint32(zX+bN<<2)))
	g0 = nj - zY
	if bN != 0 {
		goto fZ
	}
	nq = 1073741823
	if uint32(g0-nq) < 3221225472 {
		db = nq
		goto bd
	}
	nr = 1073741823
	zZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+52))
	ns = z0 + g0
	if uint32(nr) <= uint32(ns) {
		goto f0
	}
	nt = ns
f1:
	db = nt
bd:
	*(*int32)(unsafe.Add(a, uint32(bc)+32)) = db
	nu = bM + -11
	nv = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, nu, nv, bM+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = nm
	nw = bM + -22
	m.StepsLeft = b - 1
	Fn2728(m, nw, nv, bM+-48)
	a = m.M
	b = m.StepsLeft
	z1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = nu
	*(*int32)(unsafe.Add(a, uint32(bc))) = nw
	m.StepsLeft = b - 1
	z3 = Fn1116(m, C, z2, z1, nm, db, 182, bc)
	a = m.M
	b = m.StepsLeft
	if z3 != 0 {
		goto f2
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(C)))
	nx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if nx != 0 {
		goto f3
	}
	g2 = g1
f4:
	if g2 != nk {
		goto f5
	}
f6:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
be:
	m.G0 = bc - -64
	goto e
fD:
	m.StepsLeft = b - 1
	xG = Fn2612(m, c3, 32)
	a = m.M
	b = m.StepsLeft
	gN = xG
	goto fE
fF:
	mf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = me - mf
	xO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mg = (xO + mf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mg
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+mg<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(i)+55)) = uint8(mh)
	mj = mh
	goto fG
fH:
	xR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = xR | 2
	goto a8
fV:
	m.StepsLeft = b - 1
	zS = Fn3351(m, aS, u+-40, 2)
	a = m.M
	b = m.StepsLeft
	if zS == 0 {
		goto e
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	ni = zT
	goto fW
f7:
	nh = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, nh, 1)
	a = m.M
	b = m.StepsLeft
	de = nh
	goto I
fJ:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bG+(mo+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(i)+54)) = uint8(mp)
	bb = mn
	bH = mo
	mt = mp
	goto fK
m:
	ng = mm - 1
	if ng != 0 {
		mm = ng
		goto fI
	}
	goto f7
fU:
	if l5 == 0 {
		goto m
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	if zP != 9 {
		goto m
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if zQ == 1 {
		goto m
	}
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Nj = *(*int64)(unsafe.Add(a, uint32(bF+zR<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(Nj)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	goto m
fM:
	if bb != 0 {
		goto f8
	}
	mC = u + -40
	m.StepsLeft = b - 1
	yf = Fn3351(m, aS, mC, 1)
	a = m.M
	b = m.StepsLeft
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if yf == 0 {
		gT = mD
		goto bf
	}
	gS = mD
	mE = mC
f9:
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(mE))))
	if yg == 9 {
		gT = gS
		goto bf
	}
	mF = 1
	mG = gS + mF
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mG
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (yh - mF) & 3
	gT = mG
bf:
	yi = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Ng = int64(*(*uint32)(unsafe.Add(a, uint32(bF+yi<<5))))
	if gT != 0 {
		goto ga
	}
	m.StepsLeft = b - 1
	yk = Fn3351(m, aS, u+-40, 1)
	a = m.M
	b = m.StepsLeft
	if yk == 0 {
		goto e
	}
	yl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = yl + mH
	ym = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mI = (ym - mH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mI
	mJ = mI
gb:
	tj = *(*int64)(unsafe.Add(a, uint32(ml+(mJ<<5+32)&96)))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l0
	p = u + -40
	m.StepsLeft = b - 1
	aU = Fn2839(m, l0, bI, l1, 1, p, bI)
	a = m.M
	b = m.StepsLeft
	if aU == bI {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = tj
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = tj
	gU = u + -56
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if yn == 1015 {
		goto gc
	}
gd:
	if l5 != 0 {
		goto ge
	}
gf:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	ys = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ys != 1 {
		goto n
	}
	yt = *(*int32)(unsafe.Add(a, uint32(p)))
	yu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	yv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	mL = 0
	m.StepsLeft = b - 1
	Fn2623(m, yt, yu, yv, mL)
	a = m.M
	b = m.StepsLeft
	bJ = mL
w:
	if bJ == 0 {
		goto e
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	yO = *(*int32)(unsafe.Add(a, uint32(c8)+32))
	if uint32(yO) <= 19 {
		goto gg
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == 0 {
		goto bg
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	gW = (0-gV)&7 + gV
	gX = gW + 20
	yQ = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if base.B2i32(uint32(yQ) < uint32(gX))|base.B2i32(uint32(gX) < uint32(gV)) != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = gX
	if gW != 0 {
		ar = gW
		goto bh
	}
bg:
	m.StepsLeft = b - 1
	yR = Fn2611(m, c8, 20)
	a = m.M
	b = m.StepsLeft
	gY = yR
gh:
	if gY != 0 {
		ar = gY
		goto bh
	}
	yS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	yT = 1
	*(*uint8)(unsafe.Add(a, uint32(yS)+73)) = uint8(yT)
	goto e
fL:
	if bb != 0 {
		goto gi
	}
	mw = u + -40
	m.StepsLeft = b - 1
	xY = Fn3351(m, aS, mw, 1)
	a = m.M
	b = m.StepsLeft
	if xY == 0 {
		goto bi
	}
	mx = mw
gj:
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	if xZ == 3 {
		goto bi
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	my = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = x0 + my
	x1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (x1 - my) & 3
bi:
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ti = *(*int64)(unsafe.Add(a, uint32(bF+x2<<5)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	x3 = *(*int32)(unsafe.Add(a, uint32(c5)+32))
	if uint32(x3) <= 15 {
		goto gk
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 == 0 {
		goto bj
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	gP = (0-gO)&7 + gO
	gQ = gP + 16
	x5 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if base.B2i32(uint32(x5) < uint32(gQ))|base.B2i32(uint32(gQ) < uint32(gO)) != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = gQ
	if gP != 0 {
		aT = gP
		goto bk
	}
bj:
	m.StepsLeft = b - 1
	x6 = Fn2611(m, c5, 16)
	a = m.M
	b = m.StepsLeft
	gR = x6
gl:
	if gR != 0 {
		aT = gR
		goto bk
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	x8 = 1
	*(*uint8)(unsafe.Add(a, uint32(x7)+73)) = uint8(x8)
	goto e
gi:
	mu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bb - mu
	mv = (bH + mu) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mv
	mx = bG + mv<<5
	goto gj
bk:
	x9 = 1024
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(x9)
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aT)+4)) = ti
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	yb = ya & 248
	*(*uint8)(unsafe.Add(a, uint32(aT)+2)) = uint8(yb)
	Nf = int64(uint64(ti) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(Nf)
	yc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(yc))) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aT + 12
	yd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = yd + 1
	ye = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ye | 2
	goto m
gk:
	m.StepsLeft = b - 1
	x4 = Fn2612(m, c5, 16)
	a = m.M
	b = m.StepsLeft
	gR = x4
	goto gl
f8:
	mz = 1
	mA = bb - mz
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mA
	mB = (bH + mz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mB
	gS = mA
	mE = bG + mB<<5
	goto f9
ga:
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mJ = yj
	goto gb
gc:
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mK = *(*int32)(unsafe.Add(a, uint32(yo)+8))
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(mK)+33)))
	yq = yp & 65023
	*(*uint16)(unsafe.Add(a, uint32(mK)+33)) = uint16(yq)
	goto gd
gm:
	mQ = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = mQ
	yN = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yN
	bJ = mQ
	goto w
n:
	bJ = 1
	goto w
gn:
	yw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if yw != 1 {
		goto bl
	}
	yx = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if yx == 1 {
		goto bl
	}
	yy = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yy
	yz = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = yA
bl:
	yB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if yB != 1 {
		goto bm
	}
	yC = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if yC == 1 {
		goto bm
	}
	yD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = yD
	yE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = yF
bm:
	yG = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if yG == 1 {
		goto n
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if c7 == 1030 {
		goto gp
	}
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	if yL&1 == 0 {
		goto gq
	}
	if 0|base.B2i32(base.B2i32(c7 == 1027)|base.B2i32(c7 == 1023) == 0) != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto gm
ge:
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if 3 < uint32((yr-1014)&65535) {
		goto gn
	}
	goto gf
gp:
	yH = *(*int32)(unsafe.Add(a, uint32(gU)))
	yI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(yI)+8))
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+5)))
	if yJ&1 == 0 {
		goto gr
	}
gs:
	mN = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if mN == 536870925 {
		goto gt
	}
	if mN != 536871040 {
		goto n
	}
	mO = 173
gu:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = mO
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yH
	mP = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = mP
	bJ = mP
	goto w
gr:
	yK = int32(*(*uint16)(unsafe.Add(a, uint32(mM)+33)))
	if yK&64 == 0 {
		goto n
	}
	goto gs
gt:
	mO = 172
	goto gu
bn:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	yM = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = yM
	goto n
gq:
	switch c7 - 1023 {
	case 0, 4:
	default:
		goto bn
	}
	bJ = 1
	goto w
bh:
	yU = 1097
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(yU)
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	yW = yV & 248
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(yW)
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = base.I64_extend_i32_u(mR)<<32 | Ng
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = mR
	yX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(yX))) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar + 12
	yY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = yY + 1
	yZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = yZ | 2
	goto fR
gg:
	m.StepsLeft = b - 1
	yP = Fn2612(m, c8, 20)
	a = m.M
	b = m.StepsLeft
	gY = yP
	goto gh
fO:
	m.StepsLeft = b - 1
	y0 = Fn3351(m, aS, u+-40, 1)
	a = m.M
	b = m.StepsLeft
	if y0 == 0 {
		goto e
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	mS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = y1 + mS
	y2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mT = (y2 - mS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = mT
	mU = mT
	goto fP
a9:
	*(*int64)(unsafe.Add(a, uint32(i))) = tk
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = tk
	w = u + -40
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if zd == 1015 {
		goto gv
	}
gw:
	if l5 != 0 {
		goto gx
	}
gy:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	zi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if zi != 1 {
		goto o
	}
	zj = *(*int32)(unsafe.Add(a, uint32(w)))
	zk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	zl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mW = 0
	m.StepsLeft = b - 1
	Fn2623(m, zj, zk, zl, mW)
	a = m.M
	b = m.StepsLeft
	bL = mW
x:
	if bL == 0 {
		goto e
	}
	goto v
fQ:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	y5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if y5 != 1 {
		goto v
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	y7 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	y8 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	Fn2623(m, y6, y7, y8, 0)
	a = m.M
	b = m.StepsLeft
	goto e
gv:
	ze = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(ze)+8))
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(mV)+33)))
	zg = zf & 65023
	*(*uint16)(unsafe.Add(a, uint32(mV)+33)) = uint16(zg)
	goto gw
gz:
	m1 = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = m1
	zD = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zD
	bL = m1
	goto x
o:
	bL = 1
	goto x
gA:
	zm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if zm != 1 {
		goto bo
	}
	zn = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if zn == 1 {
		goto bo
	}
	zo = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zo
	zp = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = zp
	zq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = zq
bo:
	zr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if zr != 1 {
		goto bp
	}
	zs = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if zs == 1 {
		goto bp
	}
	zt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = zu
	zv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = zv
bp:
	zw = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if zw == 1 {
		goto o
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if da == 1030 {
		goto gB
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if zB&1 == 0 {
		goto gC
	}
	if 0|base.B2i32(base.B2i32(da == 1027)|base.B2i32(da == 1023) == 0) != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto gz
gx:
	zh = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 3 < uint32((zh-1014)&65535) {
		goto gA
	}
	goto gy
gB:
	zx = *(*int32)(unsafe.Add(a, uint32(i)))
	zy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(zy)+8))
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+5)))
	if zz&1 == 0 {
		goto gD
	}
gE:
	mY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if mY == 536870925 {
		goto gF
	}
	if mY != 536871040 {
		goto o
	}
	mZ = 173
gG:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = mZ
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zx
	m0 = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = m0
	bL = m0
	goto x
gD:
	zA = int32(*(*uint16)(unsafe.Add(a, uint32(mX)+33)))
	if zA&64 == 0 {
		goto o
	}
	goto gE
gF:
	mZ = 172
	goto gG
bq:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	zC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = zC
	goto o
gC:
	switch da - 1023 {
	case 0, 4:
	default:
		goto bq
	}
	bL = 1
	goto x
fS:
	m5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = m4 - m5
	zK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	m6 = (zK + m5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = m6
	m8 = bG + m6<<5
	goto fT
fY:
	m.StepsLeft = b - 1
	Fn10874(m, bN, nl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	zU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zV = 1
	*(*uint8)(unsafe.Add(a, uint32(zU)+73)) = uint8(zV)
	goto be
fZ:
	nn = 1073741823
	no = g0 + 1
	if uint32(nn) <= uint32(no) {
		goto gH
	}
	np = no
gI:
	db = np
	goto bd
gH:
	np = nn
	goto gI
f0:
	nt = nr
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn2729(m, l0, C, 180)
	a = m.M
	b = m.StepsLeft
	goto be
f3:
	dc = g1
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	if dd != 0 {
		goto gK
	}
gL:
	ny = dc + 4
	if uint32(ny) < uint32(g1+nx<<2) {
		dc = ny
		goto gJ
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(C)))
	g2 = z6
	goto f4
gK:
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+28)))
	if z4&1 != 0 {
		goto gM
	}
gN:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto gL
gM:
	z5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.StepsLeft = b - 1
	Fn1062(m, z5)
	a = m.M
	b = m.StepsLeft
	goto gN
f5:
	m.StepsLeft = b - 1
	Fn1062(m, g2)
	a = m.M
	b = m.StepsLeft
	goto f6
a5:
	Ag = 1027
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Ag)
	tl = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = tl
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = tl
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Ai = Ah & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(Ai)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = kr<<32 | kr + 4294967296
	nz = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+86)) = uint16(nz)
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = nz
	nA = l0 + 640
	aW = l0 + 624
	nB = l0 + 628
	bd = l0 + 948
	q = fl
	J = fl
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if nC != 0 {
		goto gO
	}
	nF = 0
	m.StepsLeft = b - 1
	Aj = Fn3351(m, bd, f+79, nF)
	a = m.M
	b = m.StepsLeft
	if Aj == nF {
		goto c
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	nG = 1
	nH = Ak + nG
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nH
	Al = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nI = (Al - nG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nI
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+79)))
	nJ = Am
	dh = nH
	g7 = nI
gP:
	switch nJ&255 - 9 {
	case 0:
		goto gQ
	default:
	case 5:
		h5 = dh
		pE = g7
		goto br
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	tn = *(*int64)(unsafe.Add(a, uint32(aV+(A8<<5+32)&96)))
	n4 = 0
	m.StepsLeft = b - 1
	at = Fn2874(m, l0, l1, n4, f+86, d, f+36, f+80)
	a = m.M
	b = m.StepsLeft
	if at == n4 {
		goto c
	}
	bq = base.I32_wrap_i64(tn)
	aY = *(*int32)(unsafe.Add(a, uint32(f)+36))
	switch aY {
	case 0:
		goto gR
	case 1:
		goto gS
	case 2:
		goto gT
	default:
	}
	pd = 0
	Ev = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(aW+Ev<<5))))
	if Ew == 12 {
		dP = pd
		goto J
	}
	hU = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if hU == 0 {
		dP = pd
		goto J
	}
	if 1 < uint32(aY-3) {
		goto gU
	}
	bT = 0
	Ex = m.G0
	j = Ex - 128
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bT
	*(*uint8)(unsafe.Add(a, uint32(j)+124)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(j)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 25954156
	Ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Ey
	hV = j + 36
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hV
	if aY == 4 {
		goto gV
	}
	m.StepsLeft = b - 1
	EA = Fn1158(m, j+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if EA == 0 {
		bt = bT
		goto z
	}
gW:
	EB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	EC = Fn3185(m, EB+240, j+12, hU)
	a = m.M
	b = m.StepsLeft
	if EC == 0 {
		bt = bT
		goto z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	if pe == dO {
		bt = 536871024
		goto z
	}
	pf = pe - dO
	ED = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pg = ED + 240
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(j)+24))
	EE = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if EE == 1 {
		goto gX
	}
	m.StepsLeft = b - 1
	EG = Fn3179(m, pg, ph, pi+dO<<1, pf)
	a = m.M
	b = m.StepsLeft
	pj = EG
gY:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = EH
	bt = pj
z:
	EI = *(*int32)(unsafe.Add(a, uint32(j)+116))
	switch EI - 1 {
	case 0:
		goto gZ
	case 1:
		goto g0
	default:
	}
K:
	m.G0 = j + 128
	if bt == 0 {
		goto c
	}
	dP = bt
J:
	pn = aY - 3
	if uint32(pn) < 8 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	m.StepsLeft = b - 1
	Ab = Fn2612(m, df, 32)
	a = m.M
	b = m.StepsLeft
	g6 = Ab
	goto fC
c:
	y = 0
	goto f
g2:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	FI = m.G0
	dY = FI - 16
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = oJ
	*(*int32)(unsafe.Add(a, uint32(dY))) = hC
	m.StepsLeft = b - 1
	FJ = Fn10873(m, 8584077, dY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = FJ
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	FG = m.G0
	dX = FG - 16
	m.G0 = dX
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = oq
	*(*int32)(unsafe.Add(a, uint32(dX))) = hq
	m.StepsLeft = b - 1
	FH = Fn10873(m, 8584077, dX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = FH
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	FF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NB = int64(*(*uint32)(unsafe.Add(a, uint32(aV+FF<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(NB)
	y = d
	goto f
bs:
	y = 0
	goto f
bt:
	if pI&255 == 14 {
		goto g5
	}
	pJ = base.I32_wrap_i64(kr)
	bU = m.G0
	be = bU + -64
	m.G0 = be
	m.StepsLeft = b - 1
	F = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto g6
	}
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	pK = F + 12
	*(*int32)(unsafe.Add(a, uint32(F))) = pK
	m.StepsLeft = b - 1
	bV = Fn3273(m, l0+88, pJ)
	a = m.M
	b = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(pL) <= uint32(bV) {
		goto g7
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	pM = Fu + bV
	Fv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv+bV<<2)))
	h6 = pJ - Fw
	if bV != 0 {
		goto g8
	}
	pQ = 1073741823
	if uint32(h6-pQ) < 3221225472 {
		dU = pQ
		goto bu
	}
	pR = 1073741823
	Fx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+52))
	pS = Fy + h6
	if uint32(pR) <= uint32(pS) {
		goto g9
	}
	pT = pS
ha:
	dU = pT
bu:
	*(*int32)(unsafe.Add(a, uint32(be)+32)) = dU
	pU = bU + -11
	pV = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, pU, pV, bU+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = pM
	pW = bU + -22
	m.StepsLeft = b - 1
	Fn2728(m, pW, pV, bU+-48)
	a = m.M
	b = m.StepsLeft
	Fz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	FA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = pU
	*(*int32)(unsafe.Add(a, uint32(be))) = pW
	m.StepsLeft = b - 1
	FB = Fn1116(m, F, FA, Fz, pM, dU, 192, be)
	a = m.M
	b = m.StepsLeft
	if FB != 0 {
		goto hb
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(F)))
	pX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if pX != 0 {
		goto hc
	}
	h8 = h7
hd:
	if h8 != pK {
		goto he
	}
hf:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
bv:
	m.G0 = be - -64
	goto bs
hg:
	m.StepsLeft = b - 1
	Fq = Fn3351(m, bd, f+48, 2)
	a = m.M
	b = m.StepsLeft
	if Fq == 0 {
		goto bs
	}
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	pI = Fr
	goto bt
gO:
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(aW+(nD+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(nE)
	nJ = nE
	dh = nC
	g7 = nD
	goto gP
hh:
	if l5 == 0 {
		q = ab
		J = ac
		goto y
	}
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+79)))
	if Fn != 9 {
		q = ab
		J = ac
		goto y
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if Fo == 1 {
		q = ab
		J = ac
		goto y
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NA = *(*int64)(unsafe.Add(a, uint32(aV+Fp<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 277
	*(*uint32)(unsafe.Add(a, uint32(l5)+20)) = uint32(NA)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	q = ab
	J = ac
	goto y
br:
	if h5 == 0 {
		goto hg
	}
	pF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = h5 - pF
	pG = (pE + pF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = pG
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(aW+pG<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(pH)
	pI = pH
	goto bt
h:
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if pw != 0 {
		goto hi
	}
	pz = f + 48
	m.StepsLeft = b - 1
	Fj = Fn3351(m, bd, pz, 2)
	a = m.M
	b = m.StepsLeft
	if Fj == 0 {
		goto c
	}
	pA = pz
hj:
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(pA))))
	if Fk == 3 {
		goto hh
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	pB = 1
	pC = Fl + pB
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pC
	Fm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pD = (Fm - pB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = pD
	h5 = pC
	pE = pD
	goto br
gQ:
	if dh != 0 {
		goto hk
	}
	nN = f + 48
	nO = 0
	m.StepsLeft = b - 1
	An = Fn3351(m, bd, nN, nO)
	a = m.M
	b = m.StepsLeft
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if An == nO {
		g9 = nP
		goto bw
	}
	nQ = nN
	g8 = nP
hl:
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(nQ))))
	if Ao == 9 {
		g9 = g8
		goto bw
	}
	nR = 1
	nS = g8 + nR
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nS
	Ap = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Ap - nR) & 3
	g9 = nS
bw:
	Aq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Nl = int64(*(*uint32)(unsafe.Add(a, uint32(aV+Aq<<5))))
	if g9 != 0 {
		goto hm
	}
	m.StepsLeft = b - 1
	As = Fn3351(m, bd, f+48, 1)
	a = m.M
	b = m.StepsLeft
	if As == 0 {
		goto c
	}
	At = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	nT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = At + nT
	Au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nU = (Au - nT) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nU
	nV = nU
hn:
	tm = *(*int64)(unsafe.Add(a, uint32(nB+(nV<<5+32)&96)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l0
	r = f + 48
	m.StepsLeft = b - 1
	aX = Fn2839(m, l0, bO, l1, 1, r, bO)
	a = m.M
	b = m.StepsLeft
	if aX == bO {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = tm
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = tm
	ha = f + 24
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if Av == 1015 {
		goto ho
	}
hp:
	if l5 != 0 {
		goto hq
	}
hr:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	AA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if AA != 1 {
		goto p
	}
	AB = *(*int32)(unsafe.Add(a, uint32(r)))
	AC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	AD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	nX = 0
	m.StepsLeft = b - 1
	Fn2623(m, AB, AC, AD, nX)
	a = m.M
	b = m.StepsLeft
	dj = nX
L:
	if dj == 0 {
		goto c
	}
	AW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = AW | 2
	n3 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	AX = *(*int32)(unsafe.Add(a, uint32(dk)+32))
	if uint32(AX) <= 19 {
		goto hs
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if dl == 0 {
		goto bx
	}
	hb = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	hc = (0-hb)&7 + hb
	hd = hc + 20
	AZ = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if base.B2i32(uint32(AZ) < uint32(hd))|base.B2i32(uint32(hd) < uint32(hb)) != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = hd
	if hc != 0 {
		as = hc
		goto by
	}
bx:
	m.StepsLeft = b - 1
	A0 = Fn2611(m, dk, 20)
	a = m.M
	b = m.StepsLeft
	he = A0
ht:
	if he != 0 {
		as = he
		goto by
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	A2 = 1
	*(*uint8)(unsafe.Add(a, uint32(A1)+73)) = uint8(A2)
	goto c
hk:
	nK = 1
	nL = dh - nK
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nL
	nM = (g7 + nK) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = nM
	nQ = aW + nM<<5
	g8 = nL
	goto hl
hm:
	Ar = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nV = Ar
	goto hn
ho:
	Aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(Aw)+8))
	Ax = int32(*(*uint16)(unsafe.Add(a, uint32(nW)+33)))
	Ay = Ax & 65023
	*(*uint16)(unsafe.Add(a, uint32(nW)+33)) = uint16(Ay)
	goto hp
bz:
	n2 = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = n2
	AV = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = AV
	dj = n2
	goto L
p:
	dj = 1
	goto L
hu:
	AE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if AE != 1 {
		goto bA
	}
	AF = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if AF == 1 {
		goto bA
	}
	AG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = AG
	AH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = AH
	AI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = AI
bA:
	AJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if AJ != 1 {
		goto bB
	}
	AK = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if AK == 1 {
		goto bB
	}
	AL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = AL
	AM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = AN
bB:
	AO = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if AO == 1 {
		goto p
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if di == 1030 {
		goto hv
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	if AT&1 == 0 {
		goto hw
	}
	if 1|base.B2i32(base.B2i32(di == 1027)|base.B2i32(di == 1023) == 0) != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto bz
hq:
	Az = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if 3 < uint32((Az-1014)&65535) {
		goto hu
	}
	goto hr
hv:
	AP = *(*int32)(unsafe.Add(a, uint32(ha)))
	AQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(AQ)+8))
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+5)))
	if AR&1 == 0 {
		goto hx
	}
hy:
	nZ = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if nZ == 536870925 {
		goto hz
	}
	if nZ != 536871040 {
		goto p
	}
	n0 = 173
hA:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = n0
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = AP
	n1 = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = n1
	dj = n1
	goto L
hx:
	AS = int32(*(*uint16)(unsafe.Add(a, uint32(nY)+33)))
	if AS&64 == 0 {
		goto p
	}
	goto hy
hz:
	n0 = 172
	goto hA
bC:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	AU = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = AU
	goto p
hw:
	switch di - 1023 {
	case 0, 4:
	default:
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	goto bz
by:
	A3 = 1097
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(A3)
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 0
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	A5 = A4 & 248
	*(*uint8)(unsafe.Add(a, uint32(as)+2)) = uint8(A5)
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = base.I64_extend_i32_u(n3)<<32 | Nl
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n3
	A6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(A6))) = as
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as + 12
	A7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A7 + 1
	ab = q
	ac = J
	goto h
hs:
	m.StepsLeft = b - 1
	AY = Fn2612(m, dk, 20)
	a = m.M
	b = m.StepsLeft
	he = AY
	goto ht
bD:
	Fd = 1006
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(Fd)
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 0
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	Ff = Fe & 248
	*(*uint8)(unsafe.Add(a, uint32(aa)+2)) = uint8(Ff)
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = base.I64_extend_i32_u(oF)<<32 | Nr
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oF
	Fg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(Fg))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa + 12
	Fh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Fh + 1
	ab = q
	ac = J
	goto h
gT:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oH = oG << 5
	dD = aW + oH
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if uint32((dE-17)&255) <= 1 {
		goto hB
	}
	oM = 255
	oN = (dE&oM - 25) & oM
	if uint32(oN) <= 81 {
		goto hC
	}
	oO = 0
hD:
	oP = dE
	oQ = oH
	bs = oO
hE:
	Dk = *(*int32)(unsafe.Add(a, uint32(oQ+aV)))
	m.StepsLeft = b - 1
	Dl = Fn2679(m, l0, bs, Dk, l1, oP&255)
	a = m.M
	b = m.StepsLeft
	oR = 0
	if base.B2i32(Dl == oR)|base.B2i32(bs == oR) != 0 {
		goto c
	}
	Dm = m.G0
	ax = Dm - 32
	m.G0 = ax
	Dn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Ns = *(*int64)(unsafe.Add(a, uint32(l0+Dn<<5+628)))
	if bs == 536870925 {
		goto hF
	}
hG:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Dp = *(*int32)(unsafe.Add(a, uint32(dG)+32))
	if uint32(Dp) <= 23 {
		goto hH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dH == 0 {
		goto bE
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	hF = (0-hE)&7 + hE
	hG = hF + 24
	Dr = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if base.B2i32(uint32(Dr) < uint32(hG))|base.B2i32(uint32(hG) < uint32(hE)) != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = hG
	if hF != 0 {
		ay = hF
		goto bF
	}
bE:
	m.StepsLeft = b - 1
	Ds = Fn2611(m, dG, 24)
	a = m.M
	b = m.StepsLeft
	hH = Ds
hI:
	if hH != 0 {
		ay = hH
		goto bF
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Du = 1
	*(*uint8)(unsafe.Add(a, uint32(Dt)+73)) = uint8(Du)
	Z = 0
bG:
	m.G0 = ax + 32
	if Z == 0 {
		goto c
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if oU != 0 {
		goto hJ
	}
	oX = f + 48
	oY = 0
	m.StepsLeft = b - 1
	DM = Fn3351(m, bd, oX, oY)
	a = m.M
	b = m.StepsLeft
	if DM == oY {
		goto bH
	}
	oZ = oX
hK:
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	if DN == 110 {
		goto bH
	}
	DO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	o0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = DO + o0
	DP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (DP - o0) & 3
bH:
	if J != 0 {
		goto bI
	}
	if l5 == 0 {
		goto hL
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if DQ == 1 {
		goto bI
	}
	DR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Nu = *(*int64)(unsafe.Add(a, uint32(aV+DR<<5)))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 188
	*(*uint32)(unsafe.Add(a, uint32(l5)+8)) = uint32(Nu)
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
bI:
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if o1 == 1030 {
		goto hM
	}
	o5 = o1
hN:
	if o5&65535 != 1015 {
		goto bJ
	}
	DX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o6 = *(*int32)(unsafe.Add(a, uint32(DX)+8))
	DY = int32(*(*uint16)(unsafe.Add(a, uint32(o6)+33)))
	DZ = DY & 65023
	*(*uint16)(unsafe.Add(a, uint32(o6)+33)) = uint16(DZ)
bJ:
	dJ = 0
	m.StepsLeft = b - 1
	a1 = Fn2839(m, l0, dJ, l1, 1, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	if a1 == dJ {
		goto c
	}
	D0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if D0 != 1030 {
		goto q
	}
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if D1&1 != 0 {
		goto q
	}
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if o7 != 1099 {
		goto hO
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if D4 != 0 {
		goto q
	}
bK:
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	D6 = D5 | 2
	*(*uint8)(unsafe.Add(a, uint32(a1)+2)) = uint8(D6)
q:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	D7 = *(*int32)(unsafe.Add(a, uint32(dK)+32))
	if uint32(D7) <= 23 {
		goto hP
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if dL == 0 {
		goto bL
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	hL = (0-hK)&7 + hK
	hM = hL + 24
	D9 = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if base.B2i32(uint32(D9) < uint32(hM))|base.B2i32(uint32(hM) < uint32(hK)) != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = hM
	if hL != 0 {
		D = hL
		goto bM
	}
bL:
	m.StepsLeft = b - 1
	Ea = Fn2611(m, dK, 24)
	a = m.M
	b = m.StepsLeft
	hN = Ea
hQ:
	if hN != 0 {
		D = hN
		goto bM
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Ec = 1
	*(*uint8)(unsafe.Add(a, uint32(Eb)+73)) = uint8(Ec)
	y = 0
	goto f
gS:
	on = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oo = on << 5
	dv = aW + oo
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32((dw-17)&255) <= 1 {
		goto hR
	}
	ot = 255
	ou = (dw&ot - 25) & ot
	if uint32(ou) <= 81 {
		goto hS
	}
	ov = 0
hT:
	ow = dw
	ox = oo
	br = ov
hU:
	Ct = *(*int32)(unsafe.Add(a, uint32(ox+aV)))
	m.StepsLeft = b - 1
	Cu = Fn2679(m, l0, br, Ct, l1, ow&255)
	a = m.M
	b = m.StepsLeft
	oy = 0
	if base.B2i32(Cu == oy)|base.B2i32(br == oy) != 0 {
		goto c
	}
	Cv = m.G0
	av = Cv - 32
	m.G0 = av
	Cw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Np = *(*int64)(unsafe.Add(a, uint32(l0+Cw<<5+628)))
	if br == 536870925 {
		goto hV
	}
hW:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Cy = *(*int32)(unsafe.Add(a, uint32(dy)+32))
	if uint32(Cy) <= 23 {
		goto hX
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz == 0 {
		goto bN
	}
	hs = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	ht = (0-hs)&7 + hs
	hu = ht + 24
	CA = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if base.B2i32(uint32(CA) < uint32(hu))|base.B2i32(uint32(hu) < uint32(hs)) != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = hu
	if ht != 0 {
		aw = ht
		goto bO
	}
bN:
	m.StepsLeft = b - 1
	CB = Fn2611(m, dy, 24)
	a = m.M
	b = m.StepsLeft
	hv = CB
hY:
	if hv != 0 {
		aw = hv
		goto bO
	}
	CC = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	CD = 1
	*(*uint8)(unsafe.Add(a, uint32(CC)+73)) = uint8(CD)
	aZ = 0
bP:
	m.G0 = av + 32
	if aZ == 0 {
		goto c
	}
	if l5 == 0 {
		goto i
	}
	CU = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if CU == 1 {
		goto i
	}
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if CV == 1015 {
		goto hZ
	}
h0:
	CZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oC = *(*int32)(unsafe.Add(a, uint32(CZ)+8))
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(oC)+5)))
	if C0&1 == 0 {
		goto h1
	}
h2:
	C2 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if C2 != 1030 {
		goto i
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if oD != 536871040 {
		goto h3
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if C4 == 1 {
		goto i
	}
	oE = 173
h4:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = oE
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
i:
	C5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C5 | 2
	oF = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	Nr = int64(*(*uint32)(unsafe.Add(a, uint32(at)+4)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	C6 = *(*int32)(unsafe.Add(a, uint32(dB)+32))
	if uint32(C6) <= 23 {
		goto h5
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == 0 {
		goto bQ
	}
	hy = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	hz = (0-hy)&7 + hy
	hA = hz + 24
	C8 = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if base.B2i32(uint32(C8) < uint32(hA))|base.B2i32(uint32(hA) < uint32(hy)) != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = hA
	if hz != 0 {
		aa = hz
		goto bD
	}
bQ:
	m.StepsLeft = b - 1
	C9 = Fn2611(m, dB, 24)
	a = m.M
	b = m.StepsLeft
	hB = C9
h6:
	if hB != 0 {
		aa = hB
		goto bD
	}
	Da = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Db = 1
	*(*uint8)(unsafe.Add(a, uint32(Da)+73)) = uint8(Db)
	y = 0
	goto f
gR:
	A9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if A9 != 0 {
		goto h7
	}
	m.StepsLeft = b - 1
	Bb = Fn3351(m, bd, f+48, 1)
	a = m.M
	b = m.StepsLeft
	if Bb == 0 {
		goto c
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	n5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Bc + n5
	Bd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n6 = (Bd - n5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = n6
	n7 = n6
h8:
	to = *(*int64)(unsafe.Add(a, uint32(nB+(n7<<5+32)&96)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l0
	m.StepsLeft = b - 1
	n = Fn2839(m, l0, bP, l1, 1, f+48, bP)
	a = m.M
	b = m.StepsLeft
	if n == bP {
		goto c
	}
	Be = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if Be != 1148 {
		goto bR
	}
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if Bf&1 != 0 {
		goto bR
	}
	if l5 == 0 {
		goto h9
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if Bk != 1 {
		goto bS
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if Bl == 1 {
		goto bS
	}
	Nm = *(*int64)(unsafe.Add(a, uint32(f)+68))
	*(*int64)(unsafe.Add(a, uint32(l5)+20)) = Nm
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
bS:
	Bm = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if Bm != 1 {
		goto A
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if Bn == 1 {
		goto A
	}
	Nn = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Nn
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
A:
	BP = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if BP == 536871281 {
		goto ia
	}
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if oi != 1099 {
		goto ib
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if B0 != 0 {
		goto M
	}
bT:
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	B2 = B1 | 2
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(B2)
M:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	B3 = *(*int32)(unsafe.Add(a, uint32(dp)+32))
	if uint32(B3) <= 27 {
		goto ic
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq == 0 {
		goto bU
	}
	hk = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	hl = (0-hk)&7 + hk
	hm = hl + 28
	B5 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if base.B2i32(uint32(B5) < uint32(hm))|base.B2i32(uint32(hm) < uint32(hk)) != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = hm
	if hl != 0 {
		s = hl
		goto bV
	}
bU:
	m.StepsLeft = b - 1
	B6 = Fn2611(m, dp, 28)
	a = m.M
	b = m.StepsLeft
	hn = B6
id:
	if hn != 0 {
		s = hn
		goto bV
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	B8 = 1
	*(*uint8)(unsafe.Add(a, uint32(B7)+73)) = uint8(B8)
	y = 0
	goto f
h7:
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n7 = Ba
	goto h8
bR:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = to
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = to
	hf = f + 8
	x = f + 48
	Bo = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if Bo == 1015 {
		goto ie
	}
ig:
	if l5 != 0 {
		goto ih
	}
ii:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	Bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Bt != 1 {
		goto r
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(x)))
	Bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Bw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	oa = 0
	m.StepsLeft = b - 1
	Fn2623(m, Bu, Bv, Bw, oa)
	a = m.M
	b = m.StepsLeft
	bQ = oa
B:
	if bQ == 0 {
		goto c
	}
	goto A
h9:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0
	Bg = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if Bg != 1 {
		goto A
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Bi = *(*int32)(unsafe.Add(a, uint32(f)+56))
	Bj = *(*int32)(unsafe.Add(a, uint32(f)+60))
	n8 = 0
	m.StepsLeft = b - 1
	Fn2623(m, Bh, Bi, Bj, n8)
	a = m.M
	b = m.StepsLeft
	y = n8
	goto f
ie:
	Bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n9 = *(*int32)(unsafe.Add(a, uint32(Bp)+8))
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(n9)+33)))
	Br = Bq & 65023
	*(*uint16)(unsafe.Add(a, uint32(n9)+33)) = uint16(Br)
	goto ig
ij:
	of = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = of
	BO = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = BO
	bQ = of
	goto B
r:
	bQ = 1
	goto B
ik:
	Bx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if Bx != 1 {
		goto bW
	}
	By = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if By == 1 {
		goto bW
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = Bz
	BA = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = BA
	BB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = BB
bW:
	BC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if BC != 1 {
		goto bX
	}
	BD = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if BD == 1 {
		goto bX
	}
	BE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = BE
	BF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = BF
	BG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = BG
bX:
	BH = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if BH == 1 {
		goto r
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if dm == 1030 {
		goto il
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if BM&1 == 0 {
		goto im
	}
	if 0|base.B2i32(base.B2i32(dm == 1027)|base.B2i32(dm == 1023) == 0) != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 159
	goto ij
ih:
	Bs = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 3 < uint32((Bs-1014)&65535) {
		goto ik
	}
	goto ii
il:
	BI = *(*int32)(unsafe.Add(a, uint32(hf)))
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ob = *(*int32)(unsafe.Add(a, uint32(BJ)+8))
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(ob)+5)))
	if BK&1 == 0 {
		goto in
	}
io:
	oc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if oc == 536870925 {
		goto ip
	}
	if oc != 536871040 {
		goto r
	}
	od = 173
iq:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = od
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = BI
	oe = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = oe
	bQ = oe
	goto B
in:
	BL = int32(*(*uint16)(unsafe.Add(a, uint32(ob)+33)))
	if BL&64 == 0 {
		goto r
	}
	goto io
ip:
	od = 172
	goto iq
bY:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	BN = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = BN
	goto r
im:
	switch dm - 1023 {
	case 0, 4:
	default:
		goto bY
	}
	bQ = 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ds
	Cj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = dr
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dt
	Ck = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Ck + 1
	ab = du
	ac = J
	goto h
bZ:
	Cg = 1098
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(Cg)
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	Ci = Ch & 248
	*(*uint8)(unsafe.Add(a, uint32(au)+2)) = uint8(Ci)
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = tn&4294967295 | base.I64_extend_i32_u(oh)<<32
	dr = au
	ds = oh
	dt = au + 12
	du = 1
	goto C
ia:
	if q == 0 {
		goto b0
	}
	if l5 == 0 {
		goto ir
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if BQ == 1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 216
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1
b0:
	BR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = BR | 2
	oh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	BS = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if uint32(BS) <= 19 {
		goto is
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if do == 0 {
		goto b1
	}
	hg = *(*int32)(unsafe.Add(a, uint32(do)+4))
	hh = (0-hg)&7 + hg
	hi = hh + 20
	BU = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if base.B2i32(uint32(BU) < uint32(hi))|base.B2i32(uint32(hi) < uint32(hg)) != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = hi
	if hh != 0 {
		au = hh
		goto bZ
	}
b1:
	m.StepsLeft = b - 1
	BV = Fn2611(m, dn, 20)
	a = m.M
	b = m.StepsLeft
	hj = BV
it:
	if hj != 0 {
		au = hj
		goto bZ
	}
	BW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	BX = 1
	*(*uint8)(unsafe.Add(a, uint32(BW)+73)) = uint8(BX)
	y = 0
	goto f
ir:
	og = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, bq, 216, og)
	a = m.M
	b = m.StepsLeft
	y = og
	goto f
is:
	m.StepsLeft = b - 1
	BT = Fn2612(m, dn, 20)
	a = m.M
	b = m.StepsLeft
	hj = BT
	goto it
ib:
	if oi != 1047 {
		goto M
	}
	oj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+69)))
	if BY&24 != 0 {
		goto bT
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(oj)+60))
	if BZ == 0 {
		goto bT
	}
	goto M
bV:
	No = int64(*(*uint32)(unsafe.Add(a, uint32(at)+4)))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B9 = 1005
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(B9)
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ok
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ok
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	Cb = Ca & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(Cb)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = No | base.I64_extend_i32_u(ho)<<32
	hp = s + 12
	Cc = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	ol = Cc - 1023
	if 22 < uint32(ol) {
		goto b2
	}
	om = int32(1) << (uint(ol) % 32)
	if om&7907328 != 0 {
		dr = s
		ds = ho
		dt = hp
		du = q
		goto C
	}
	if om&17 == 0 {
		goto b2
	}
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if Cd&2 == 0 {
		dr = s
		ds = ho
		dt = hp
		du = q
		goto C
	}
b2:
	Ce = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Ce | 2
	Cf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dr = s
	ds = Cf
	dt = hp
	du = q
	goto C
ic:
	m.StepsLeft = b - 1
	B4 = Fn2612(m, dp, 28)
	a = m.M
	b = m.StepsLeft
	hn = B4
	goto id
hR:
	Cl = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	Cm = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	if dx&-268435456 == 268435456 {
		goto iu
	}
	hr = dx & -268238848
	if hr != 537001984 {
		goto iv
	}
	bR = 2
D:
	if bR != Cm-Cl {
		goto iw
	}
	or = dw
ix:
	os = on << 5
	Cr = *(*int32)(unsafe.Add(a, uint32(nA+os)))
	ow = or
	ox = os
	br = Cr
	goto hU
iu:
	hq = dx & 268435455
	op = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+276))
	if uint32(oq) <= uint32(hq) {
		goto g4
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(op)+272))
	Co = *(*int32)(unsafe.Add(a, uint32(Cn+hq<<2)))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+4))
	bR = Cp
	goto D
iy:
	bR = 3
	goto D
iv:
	if hr == 536936448 {
		bR = 1
		goto D
	}
	if hr != 536870912 {
		goto iy
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(dx&65535*12)+uint32(_consts[2])))
	bR = Cq
	goto D
iw:
	or = 126
	goto ix
hS:
	Cs = *(*int32)(unsafe.Add(a, uint32(ou<<2)+uint32(_consts[3])))
	ov = Cs
	goto hT
hV:
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Cx = *(*int32)(unsafe.Add(a, uint32(oz)+168))
	*(*int32)(unsafe.Add(a, uint32(oz)+168)) = Cx + 1
	goto hW
bO:
	CE = 1030
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(CE)
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+20)) = uint8(hw)
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = hw
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = Np
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	CG = CF & 248
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(CG)
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = hw
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = 0
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if CH != 0 {
		goto b3
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oA = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	CI = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(CI)+4)))
	if CJ&7 != 0 {
		goto b4
	}
	CK = *(*int32)(unsafe.Add(a, uint32(dA)+96))
	if oA != CK {
		goto b4
	}
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+460))
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+32))
	if CN == 0 {
		goto b3
	}
b4:
	CO = *(*int32)(unsafe.Add(a, uint32(oA)+24))
	CP = *(*int32)(unsafe.Add(a, uint32(dA)+160))
	CQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	CR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	CS = *(*int32)(unsafe.Add(a, uint32(av)+24))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = CS
	Nq = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(av))) = Nq
	hx = 0
	m.StepsLeft = b - 1
	CT = Fn3150(m, CR, CQ, br, hx, CP, CO, av)
	a = m.M
	b = m.StepsLeft
	if CT == hx {
		aZ = hx
		goto bP
	}
b3:
	aZ = aw
	goto bP
hX:
	m.StepsLeft = b - 1
	Cz = Fn2612(m, dy, 24)
	a = m.M
	b = m.StepsLeft
	hv = Cz
	goto hY
hZ:
	CW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(CW)+8))
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(oB)+33)))
	CY = CX & 65023
	*(*uint16)(unsafe.Add(a, uint32(oB)+33)) = uint16(CY)
	goto h0
h1:
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(oC)+33)))
	if C1&64 == 0 {
		goto i
	}
	goto h2
h3:
	if oD != 536870925 {
		goto i
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if C3 == 1 {
		goto i
	}
	oE = 172
	goto h4
h5:
	m.StepsLeft = b - 1
	C7 = Fn2612(m, dB, 24)
	a = m.M
	b = m.StepsLeft
	hB = C7
	goto h6
hB:
	Dc = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	Dd = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	if dF&-268435456 == 268435456 {
		goto iz
	}
	hD = dF & -268238848
	if hD != 537001984 {
		goto iA
	}
	bS = 2
E:
	if bS != Dd-Dc {
		goto iB
	}
	oK = dE
iC:
	oL = oG << 5
	Di = *(*int32)(unsafe.Add(a, uint32(nA+oL)))
	oP = oK
	oQ = oL
	bs = Di
	goto hE
iz:
	hC = dF & 268435455
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+276))
	if uint32(oJ) <= uint32(hC) {
		goto g3
	}
	De = *(*int32)(unsafe.Add(a, uint32(oI)+272))
	Df = *(*int32)(unsafe.Add(a, uint32(De+hC<<2)))
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)+4))
	bS = Dg
	goto E
iD:
	bS = 3
	goto E
iA:
	if hD == 536936448 {
		bS = 1
		goto E
	}
	if hD != 536870912 {
		goto iD
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(dF&65535*12)+uint32(_consts[2])))
	bS = Dh
	goto E
iB:
	oK = 126
	goto iC
hC:
	Dj = *(*int32)(unsafe.Add(a, uint32(oN<<2)+uint32(_consts[3])))
	oO = Dj
	goto hD
hF:
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Do = *(*int32)(unsafe.Add(a, uint32(oS)+168))
	*(*int32)(unsafe.Add(a, uint32(oS)+168)) = Do + 1
	goto hG
bF:
	Dv = 1030
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(Dv)
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+20)) = uint8(hI)
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = hI
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = Ns
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	Dx = Dw & 248
	*(*uint8)(unsafe.Add(a, uint32(ay)+2)) = uint8(Dx)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = hI
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = 0
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Dy != 0 {
		goto b5
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	Dz = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(Dz)+4)))
	if DA&7 != 0 {
		goto b6
	}
	DB = *(*int32)(unsafe.Add(a, uint32(dI)+96))
	if oT != DB {
		goto b6
	}
	DC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+460))
	DE = *(*int32)(unsafe.Add(a, uint32(DD)+32))
	if DE == 0 {
		goto b5
	}
b6:
	DF = *(*int32)(unsafe.Add(a, uint32(oT)+24))
	DG = *(*int32)(unsafe.Add(a, uint32(dI)+160))
	DH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	DJ = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = DJ
	Nt = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(ax))) = Nt
	hJ = 0
	m.StepsLeft = b - 1
	DK = Fn3150(m, DI, DH, bs, hJ, DG, DF, ax)
	a = m.M
	b = m.StepsLeft
	if DK == hJ {
		Z = hJ
		goto bG
	}
b5:
	Z = ay
	goto bG
hH:
	m.StepsLeft = b - 1
	Dq = Fn2612(m, dG, 24)
	a = m.M
	b = m.StepsLeft
	hH = Dq
	goto hI
hJ:
	oV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oU - oV
	DL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oW = (DL + oV) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = oW
	oZ = aW + oW<<5
	goto hK
hL:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, 0, 1)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto f
hM:
	o2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if o2 == 536871040 {
		goto iE
	}
	if o2 != 536870925 {
		goto bJ
	}
	o3 = 8432773
iF:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o3
	o4 = 16
	DS = 0
	DT = m.G0
	a0 = DT - o4
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = f + o4
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bq
	*(*uint8)(unsafe.Add(a, uint32(a0)+8)) = uint8(DS)
	m.StepsLeft = b - 1
	DU = Fn2739(m, l0, a0+4, 171, a0+12)
	a = m.M
	b = m.StepsLeft
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if 3 <= uint32(DV) {
		goto iG
	}
	m.G0 = a0 + 16
	if DU == 0 {
		goto c
	}
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	o5 = DW
	goto hN
iE:
	o3 = 8482065
	goto iF
iG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	if o7 != 1047 {
		goto q
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(o8)+69)))
	if D2&24 != 0 {
		goto bK
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(o8)+60))
	if D3 == 0 {
		goto bK
	}
	goto q
bM:
	Nv = int64(*(*uint32)(unsafe.Add(a, uint32(Z)+4)))
	Nw = int64(*(*uint32)(unsafe.Add(a, uint32(a1)+8)))
	Ed = 1148
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(Ed)
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	Ef = Ee & 248
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(Ef)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = Nv | Nw<<32
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Eg = *(*int32)(unsafe.Add(a, uint32(dM)+32))
	if uint32(Eg) <= 27 {
		goto iH
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if dN == 0 {
		goto b7
	}
	hO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	hP = (0-hO)&7 + hO
	hQ = hP + 28
	Ei = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	if base.B2i32(uint32(Ei) < uint32(hQ))|base.B2i32(uint32(hQ) < uint32(hO)) != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = hQ
	if hP != 0 {
		E = hP
		goto b8
	}
b7:
	m.StepsLeft = b - 1
	Ej = Fn2611(m, dM, 28)
	a = m.M
	b = m.StepsLeft
	hR = Ej
iI:
	if hR != 0 {
		E = hR
		goto b8
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	El = 1
	*(*uint8)(unsafe.Add(a, uint32(Ek)+73)) = uint8(El)
	y = 0
	goto f
hP:
	m.StepsLeft = b - 1
	D8 = Fn2612(m, dK, 24)
	a = m.M
	b = m.StepsLeft
	hN = D8
	goto hQ
b8:
	Nx = int64(*(*uint32)(unsafe.Add(a, uint32(at)+4)))
	hS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Em = 1005
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(Em)
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o9
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o9
	En = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	Eo = En & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(Eo)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = Nx | base.I64_extend_i32_u(hS)<<32
	Ep = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	pa = Ep - 1023
	if 22 < uint32(pa) {
		goto b9
	}
	pb = int32(1) << (uint(pa) % 32)
	if pb&7907328 != 0 {
		hT = hS
		goto ca
	}
	if pb&17 == 0 {
		goto b9
	}
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+28)))
	if Eq&2 == 0 {
		hT = hS
		goto ca
	}
b9:
	Er = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Er | 2
	Es = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hT = Es
ca:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hT
	Et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(Et))) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E + 12
	pc = 1
	Eu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Eu + pc
	ab = q
	ac = pc
	goto h
iH:
	m.StepsLeft = b - 1
	Eh = Fn2612(m, dM, 28)
	a = m.M
	b = m.StepsLeft
	hR = Eh
	goto iI
gU:
	dP = hU
	goto J
gV:
	m.StepsLeft = b - 1
	Ez = Fn1158(m, j+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if Ez != 0 {
		goto gW
	}
	bt = bT
	goto z
gX:
	m.StepsLeft = b - 1
	EF = Fn3173(m, pg, ph, dO+pi, pf)
	a = m.M
	b = m.StepsLeft
	pj = EF
	goto gY
cb:
	m.StepsLeft = b - 1
	Fn1062(m, pm)
	a = m.M
	b = m.StepsLeft
	goto K
g0:
	pl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if pl == hV {
		goto K
	}
	pm = pl
	goto cb
gZ:
	pk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if pk != hV {
		pm = pk
		goto cb
	}
	goto K
cc:
	if aA == 0 {
		goto c
	}
	pq = aY - 3
	if 8 <= uint32(pq) {
		goto g2
	}
	EU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pr = 2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = EU | pr
	EV = *(*int32)(unsafe.Add(a, uint32(pq<<(uint(pr)%32))+uint32(_consts[4])))
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if ps != 1099 {
		goto iJ
	}
	EY = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if EY != 0 {
		goto N
	}
cd:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	E0 = EZ | 2
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(E0)
N:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E1 = *(*int32)(unsafe.Add(a, uint32(dS)+32))
	if uint32(E1) <= 27 {
		goto iK
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto ce
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	h2 = (0-h1)&7 + h1
	h3 = h2 + 28
	E3 = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if base.B2i32(uint32(E3) < uint32(h3))|base.B2i32(uint32(h3) < uint32(h1)) != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = h3
	if h2 != 0 {
		K = h2
		goto cf
	}
ce:
	m.StepsLeft = b - 1
	E4 = Fn2611(m, dS, 28)
	a = m.M
	b = m.StepsLeft
	h4 = E4
iL:
	if h4 != 0 {
		K = h4
		goto cf
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	E6 = 1
	*(*uint8)(unsafe.Add(a, uint32(E5)+73)) = uint8(E6)
	y = 0
	goto f
g1:
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Ny = *(*int64)(unsafe.Add(a, uint32(l0+EJ<<5+628)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	EK = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	if uint32(EK) <= 27 {
		goto iM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if dR == 0 {
		goto cg
	}
	hW = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	hX = (0-hW)&7 + hW
	hY = hX + 28
	EM = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if base.B2i32(uint32(EM) < uint32(hY))|base.B2i32(uint32(hY) < uint32(hW)) != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = hY
	if hX != 0 {
		az = hX
		goto ch
	}
cg:
	m.StepsLeft = b - 1
	EN = Fn2611(m, dQ, 28)
	a = m.M
	b = m.StepsLeft
	hZ = EN
iN:
	if hZ != 0 {
		az = hZ
		goto ch
	}
	EO = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	EP = 1
	*(*uint8)(unsafe.Add(a, uint32(EO)+73)) = uint8(EP)
	aA = 0
	goto cc
ch:
	EQ = 1047
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(EQ)
	po = base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272)) >> (uint(base.I64_extend_i32_u(pn<<3)) % 64)))
	*(*uint8)(unsafe.Add(a, uint32(az)+24)) = uint8(po)
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = h0
	*(*int64)(unsafe.Add(a, uint32(az)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = Ny
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	ES = ER & 248
	*(*uint8)(unsafe.Add(a, uint32(az)+2)) = uint8(ES)
	pp = base.B2i32(aY == 6) | base.B2i32(aY == 8)
	m.StepsLeft = b - 1
	ET = Fn2868(m, l0, az, bq, h0, pp, dP, po&255, pp, base.B2i32(uint32(aY-7) < 2), h0)
	a = m.M
	b = m.StepsLeft
	aA = ET
	goto cc
iM:
	m.StepsLeft = b - 1
	EL = Fn2612(m, dQ, 28)
	a = m.M
	b = m.StepsLeft
	hZ = EL
	goto iN
iJ:
	if ps != 1047 {
		goto N
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(pt)+69)))
	if EW&24 != 0 {
		goto cd
	}
	EX = *(*int32)(unsafe.Add(a, uint32(pt)+60))
	if EX == 0 {
		goto cd
	}
	goto N
cf:
	Nz = int64(*(*uint32)(unsafe.Add(a, uint32(at)+4)))
	pu = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E7 = 1005
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(E7)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = EV
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = at
	pv = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pv
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	E9 = E8 & 248
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(E9)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = Nz | base.I64_extend_i32_u(pu)<<32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pu
	Fa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(Fa))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K + 12
	Fb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Fb + 1
	if l5 == pv {
		ab = q
		ac = J
		goto h
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if Fc == 1 {
		ab = q
		ac = J
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1
	ab = q
	ac = J
	goto h
iK:
	m.StepsLeft = b - 1
	E2 = Fn2612(m, dS, 28)
	a = m.M
	b = m.StepsLeft
	h4 = E2
	goto iL
hi:
	px = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pw - px
	Fi = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	py = (Fi + px) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = py
	pA = aW + py<<5
	goto hj
g7:
	m.StepsLeft = b - 1
	Fn10874(m, bV, pL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g6:
	Fs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ft = 1
	*(*uint8)(unsafe.Add(a, uint32(Fs)+73)) = uint8(Ft)
	goto bv
g8:
	pN = 1073741823
	pO = h6 + 1
	if uint32(pN) <= uint32(pO) {
		goto iO
	}
	pP = pO
iP:
	dU = pP
	goto bu
iO:
	pP = pN
	goto iP
g9:
	pT = pR
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn2729(m, l0, F, 195)
	a = m.M
	b = m.StepsLeft
	goto bv
hc:
	dV = h7
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	if dW != 0 {
		goto iR
	}
iS:
	pY = dV + 4
	if uint32(pY) < uint32(h7+pX<<2) {
		dV = pY
		goto iQ
	}
	FE = *(*int32)(unsafe.Add(a, uint32(F)))
	h8 = FE
	goto hd
iR:
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+28)))
	if FC&1 != 0 {
		goto iT
	}
iU:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto iS
iT:
	FD = *(*int32)(unsafe.Add(a, uint32(dW)))
	m.StepsLeft = b - 1
	Fn1062(m, FD)
	a = m.M
	b = m.StepsLeft
	goto iU
he:
	m.StepsLeft = b - 1
	Fn1062(m, h8)
	a = m.M
	b = m.StepsLeft
	goto hf
fu:
	FL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(FL+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(pZ)
	p2 = pZ
	goto fv
fw:
	p3 = 16
	FQ = m.G0
	h9 = FQ - p3
	m.G0 = h9
	aB = bW - 948
	p4 = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	if p4 != 0 {
		goto iV
	}
	p7 = h9 + 15
	m.StepsLeft = b - 1
	FS = Fn3351(m, bW, p7, 1)
	a = m.M
	b = m.StepsLeft
	if FS == 0 {
		goto ci
	}
	p8 = p7
iW:
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(p8))))
	if FT == p3 {
		goto ci
	}
	FU = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	p9 = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = FU + p9
	FV = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = (FV - p9) & 3
ci:
	m.G0 = h9 + 16
	dZ = 0
	qa = c + 176
	bf = bW - 948
	FW = *(*int32)(unsafe.Add(a, uint32(bf)+756))
	if FW != 0 {
		goto iX
	}
	m.StepsLeft = b - 1
	FZ = Fn3351(m, bW, qa, dZ)
	a = m.M
	b = m.StepsLeft
	if FZ != 0 {
		goto iY
	}
	qc = 0
iZ:
	qd = qc
i0:
	if qd == 0 {
		e = dZ
		goto a
	}
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if F2 != 109 {
		goto i1
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NC = *(*int64)(unsafe.Add(a, uint32(l0+F4<<5+628)))
	qe = l0 + 920
	d0 = 16
	d1 = *(*int32)(unsafe.Add(a, uint32(qe)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(d1)+32))
	if uint32(F5) < uint32(d0) {
		goto i2
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if d2 == 0 {
		goto cj
	}
	ib = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ic = (0-ib)&7 + ib
	id = ic + d0
	F7 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	if base.B2i32(uint32(F7) < uint32(id))|base.B2i32(uint32(id) < uint32(ib)) != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = id
	if ic != 0 {
		aC = ic
		goto ck
	}
cj:
	m.StepsLeft = b - 1
	F8 = Fn2611(m, d1, d0)
	a = m.M
	b = m.StepsLeft
	ie = F8
i3:
	if ie != 0 {
		aC = ie
		goto ck
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(qe)))
	Ga = 1
	*(*uint8)(unsafe.Add(a, uint32(F9)+73)) = uint8(Ga)
	aC = 0
ck:
	if aC == 0 {
		e = dZ
		goto a
	}
	Gb = 1044
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(Gb)
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = NC
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+2)))
	Gd = Gc & 248
	*(*uint8)(unsafe.Add(a, uint32(aC)+2)) = uint8(Gd)
	e = aC
	goto a
iV:
	p5 = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = p4 - p5
	FR = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	p6 = (FR + p5) & 3
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = p6
	p8 = aB + p6<<5 + 624
	goto iW
iX:
	FX = *(*int32)(unsafe.Add(a, uint32(bf)+752))
	qb = 1
	FY = int32(*(*uint8)(unsafe.Add(a, uint32(bf+(FX+qb)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(qa))) = uint8(FY)
	qd = qb
	goto i0
iY:
	F0 = *(*int32)(unsafe.Add(a, uint32(bf)+756))
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(bf)+756)) = F0 + ia
	F1 = *(*int32)(unsafe.Add(a, uint32(bf)+752))
	*(*int32)(unsafe.Add(a, uint32(bf)+752)) = (F1 - ia) & 3
	qc = ia
	goto iZ
i1:
	F3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+48, 1)
	a = m.M
	b = m.StepsLeft
	e = dZ
	goto a
i2:
	m.StepsLeft = b - 1
	F6 = Fn2612(m, d1, d0)
	a = m.M
	b = m.StepsLeft
	ie = F6
	goto i3
fx:
	qh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qg - qh
	Gf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qi = (Gf + qh) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = qi
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+qi<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(bY)+15)) = uint8(qj)
	qk = qj
	goto fz
fy:
	ig = 0
	goto a3
fA:
	ig = 1
	goto a3
a2:
	Gu = 1038
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(Gu)
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(qs)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Gn
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = qs
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = ND
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	Gw = Gv & 248
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(Gw)
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Gx = *(*int32)(unsafe.Add(a, uint32(d7)+32))
	if uint32(Gx) <= 31 {
		goto i4
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	if d8 == 0 {
		goto cl
	}
	il = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	im = (0-il)&7 + il
	in = im + 32
	Gz = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if base.B2i32(uint32(Gz) < uint32(in))|base.B2i32(uint32(in) < uint32(il)) != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = in
	if im != 0 {
		k = im
		goto cm
	}
cl:
	m.StepsLeft = b - 1
	GA = Fn2611(m, d7, 32)
	a = m.M
	b = m.StepsLeft
	io = GA
i5:
	if io != 0 {
		k = io
		goto cm
	}
	GB = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	GC = 1
	*(*uint8)(unsafe.Add(a, uint32(GB)+73)) = uint8(GC)
	bg = 0
	goto k
fs:
	m.StepsLeft = b - 1
	Gp = Fn2612(m, d5, 24)
	a = m.M
	b = m.StepsLeft
	ik = Gp
	goto ft
cm:
	GD = 1037
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(GD)
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	GF = GE & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(GF)
	tp = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = tp
	qt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(qt) < uint32(base.I32_wrap_i64(tp)) {
		goto i6
	}
i7:
	GG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = GG
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	GH = m.G0
	bZ = GH - 16
	m.G0 = bZ
	m.StepsLeft = b - 1
	d9 = Fn2838(m, l0, ad, l1, 1, ad, ad)
	a = m.M
	b = m.StepsLeft
	if d9 == ad {
		ea = ad
		goto O
	}
	GI = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = GI
	GJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(GJ))) = d9
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d9 + 12
	GK = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = GK + 1
	qu = l0 + 948
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if qv != 0 {
		goto i9
	}
	m.StepsLeft = b - 1
	GM = Fn3351(m, qu, bZ+15, 1)
	a = m.M
	b = m.StepsLeft
	if GM == 0 {
		ea = ad
		goto O
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+15)))
	qz = GN
ja:
	if qz&255 != 14 {
		goto jb
	}
	m.StepsLeft = b - 1
	GO = Fn3353(m, qu, 96, d4+15)
	a = m.M
	b = m.StepsLeft
	ea = GO
O:
	m.G0 = bZ + 16
	if ea == 0 {
		bg = ad
		goto k
	}
	m.StepsLeft = b - 1
	GP = Fn11115(m, qo, 948)
	a = m.M
	b = m.StepsLeft
	if GP == 0 {
		bg = ad
		goto k
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qA = GQ << 5
	tq = *(*int64)(unsafe.Add(a, uint32(qp+qA)))
	GR = *(*int32)(unsafe.Add(a, uint32(qA+qr)))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	GS = *(*int32)(unsafe.Add(a, uint32(eb)+32))
	if uint32(GS) <= 23 {
		goto jc
	}
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if ec == 0 {
		goto cn
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	iq = (0-ip)&7 + ip
	ir = iq + 24
	GU = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	if base.B2i32(uint32(GU) < uint32(ir))|base.B2i32(uint32(ir) < uint32(ip)) != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ir
	if iq != 0 {
		ae = iq
		goto co
	}
cn:
	m.StepsLeft = b - 1
	GV = Fn2611(m, eb, 24)
	a = m.M
	b = m.StepsLeft
	is = GV
jd:
	if is != 0 {
		ae = is
		goto co
	}
	GW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	GX = 1
	*(*uint8)(unsafe.Add(a, uint32(GW)+73)) = uint8(GX)
	bg = ad
	goto k
i4:
	m.StepsLeft = b - 1
	Gy = Fn2612(m, d7, 32)
	a = m.M
	b = m.StepsLeft
	io = Gy
	goto i5
i6:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = qt
	goto i7
je:
	bg = k
	goto k
i9:
	qw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qv - qw
	GL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	qx = (GL + qw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = qx
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(l0+qx<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(bZ)+15)) = uint8(qy)
	qz = qy
	goto ja
jb:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 288, 0)
	a = m.M
	b = m.StepsLeft
	ea = ad
	goto O
co:
	GY = 1038
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(GY)
	qB = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+20)) = uint8(qB)
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = GR
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = qB
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = tq
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	G1 = GZ & 248
	*(*uint8)(unsafe.Add(a, uint32(ae)+2)) = uint8(G1)
	NE = int64(uint64(tq) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(NE)
	G2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(G2))) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ae + 12
	G3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = G3 + 1
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+15)))
	if G4 == 22 {
		goto i8
	}
	goto je
jc:
	m.StepsLeft = b - 1
	GT = Fn2612(m, eb, 24)
	a = m.M
	b = m.StepsLeft
	is = GT
	goto jd
fq:
	m.StepsLeft = b - 1
	G9 = Fn2612(m, ee, ed)
	a = m.M
	b = m.StepsLeft
	iw = G9
	goto fr
fn:
	m.StepsLeft = b - 1
	Hk = Fn2612(m, eh, eg)
	a = m.M
	b = m.StepsLeft
	iA = Hk
	goto fo
fp:
	e = 0
	goto a
u:
	ri = l0 + 624
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rk = rj << 5
	eu = ri + rk
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if uint32((ev-17)&255) <= 1 {
		goto jf
	}
	m.StepsLeft = b - 1
	H8 = Fn3364(m, ev&255)
	a = m.M
	b = m.StepsLeft
	rp = ev
	rq = rk
	iS = H8
jg:
	H9 = *(*int32)(unsafe.Add(a, uint32(l0+rq+628)))
	m.StepsLeft = b - 1
	Ia = Fn2679(m, l0, iS, H9, l1, rp&255)
	a = m.M
	b = m.StepsLeft
	if Ia != 0 {
		goto jh
	}
	b9 = 0
ji:
	if b9 == 0 {
		goto jj
	}
	Ib = m.G0
	aE = Ib - 32
	m.G0 = aE
	Ic = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NH = *(*int64)(unsafe.Add(a, uint32(l0+Ic<<5+628)))
	if b9 == 536870925 {
		goto jk
	}
jl:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Ie = *(*int32)(unsafe.Add(a, uint32(ex)+32))
	if uint32(Ie) <= 23 {
		goto jm
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if ey == 0 {
		goto cp
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	iU = (0-iT)&7 + iT
	iV = iU + 24
	Ig = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if base.B2i32(uint32(Ig) < uint32(iV))|base.B2i32(uint32(iV) < uint32(iT)) != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = iV
	if iU != 0 {
		aF = iU
		goto cq
	}
cp:
	m.StepsLeft = b - 1
	Ih = Fn2611(m, ex, 24)
	a = m.M
	b = m.StepsLeft
	iW = Ih
jn:
	if iW != 0 {
		aF = iW
		goto cq
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Ij = 1
	*(*uint8)(unsafe.Add(a, uint32(Ii)+73)) = uint8(Ij)
	iZ = 0
cr:
	m.G0 = aE + 32
	e = iZ
	goto a
eT:
	if uint32((ai-73)&255) < 6 {
		goto u
	}
	if uint32(ai) <= 125 {
		goto jo
	}
	qK = 8573029
jp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = qK
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+32, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
jo:
	Hs = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[0])))
	qK = Hs
	goto jp
aK:
	qV = 0
	qW = c + 176
	b1 = b0 - 948
	qX = *(*int32)(unsafe.Add(a, uint32(b1)+756))
	if qX != 0 {
		goto jq
	}
	m.StepsLeft = b - 1
	HF = Fn3351(m, b0, qW, qV)
	a = m.M
	b = m.StepsLeft
	qZ = HF
jr:
	if qZ == 0 {
		e = qV
		goto a
	}
	HG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	q0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = HG + q0
	q1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (q1 - q0) & 3
	G = l0 + 88
	bh = *(*int32)(unsafe.Add(a, uint32(qL)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+532))
	O = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bi) < uint32(O) {
		goto js
	}
	m.StepsLeft = b - 1
	Fn10874(m, bi, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jt:
	m.StepsLeft = b - 1
	Fn10874(m, ej, iD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	if uint32(iD) <= uint32(ej) {
		goto jt
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	Hx = *(*int32)(unsafe.Add(a, uint32(qQ+ej<<2)))
	if uint32(Hx) <= uint32(qN) {
		goto ju
	}
	qR = 0
jv:
	qS = qR
	qT = 1
	goto eV
ju:
	Hy = *(*int32)(unsafe.Add(a, uint32(qQ+qP<<2)))
	qR = base.B2i32(uint32(qN) < uint32(Hy))
	goto jv
eW:
	qU = 0
	m.StepsLeft = b - 1
	Fn11114(m, b0, 134, qU, 1)
	a = m.M
	b = m.StepsLeft
	e = qU
	goto a
jq:
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(b1)+756)) = qX - iE
	HD = *(*int32)(unsafe.Add(a, uint32(b1)+752))
	qY = (HD + iE) & 3
	*(*int32)(unsafe.Add(a, uint32(b1)+752)) = qY
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(b1+qY<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(qW))) = uint8(HE)
	qZ = iE
	goto jr
cs:
	q6 = iB + q1<<5
	bj = *(*int32)(unsafe.Add(a, uint32(q6)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+532))
	P = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bk) < uint32(P) {
		goto jw
	}
	m.StepsLeft = b - 1
	Fn10874(m, bk, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	m.StepsLeft = b - 1
	Fn10874(m, en, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jy:
	m.StepsLeft = b - 1
	Fn10874(m, ek, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	m.StepsLeft = b - 1
	Fn10874(m, b4, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jA:
	m.StepsLeft = b - 1
	Fn10874(m, b3, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
js:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	HH = *(*int32)(unsafe.Add(a, uint32(b2+bi<<2)))
	if uint32(HH) <= uint32(bh) {
		goto jB
	}
	el = 0
jC:
	q2 = O - 2
	if uint32(q2) <= uint32(el) {
		goto jD
	}
	em = el
	iF = q2
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = 1
	q4 = int32(uint32(iF-em)>>(uint(q3)%32)) + em
	en = q4 + q3
	if uint32(O) <= uint32(en) {
		goto jx
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b2+en<<2)))
	HL = base.B2i32(uint32(bh) < uint32(iG))
	if uint32(bh) < uint32(iG) {
		goto jF
	}
	iH = iF
jG:
	if uint32(bh) < uint32(iG) {
		goto jH
	}
	eo = en
jI:
	if uint32(eo) < uint32(iH) {
		em = eo
		iF = iH
		goto jE
	}
	iI = eo
jJ:
	*(*int32)(unsafe.Add(a, uint32(G)+532)) = iI
	iJ = iI
ct:
	q5 = iJ
	goto cs
jB:
	b3 = bi + 1
	if uint32(O) <= uint32(b3) {
		goto jA
	}
	HI = *(*int32)(unsafe.Add(a, uint32(b2+b3<<2)))
	if uint32(bh) < uint32(HI) {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(G)+532)) = b3
	b4 = bi + 2
	if uint32(O) <= uint32(b4) {
		goto jz
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(b2+b4<<2)))
	if uint32(bh) < uint32(HJ) {
		iJ = b3
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(G)+532)) = b4
	ek = bi + 3
	if uint32(O) <= uint32(ek) {
		goto jy
	}
	HK = *(*int32)(unsafe.Add(a, uint32(b2+ek<<2)))
	if uint32(bh) < uint32(HK) {
		iJ = b4
		goto ct
	}
	el = ek
	goto jC
jK:
	q5 = bi
	goto cs
jD:
	iI = el
	goto jJ
jF:
	iH = q4
	goto jG
jH:
	eo = em
	goto jI
cu:
	if q5 != ra {
		goto u
	}
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(q6))))
	rb = HR
	goto eX
jL:
	m.StepsLeft = b - 1
	Fn10874(m, es, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jM:
	m.StepsLeft = b - 1
	Fn10874(m, ep, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jN:
	m.StepsLeft = b - 1
	Fn10874(m, b7, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jO:
	m.StepsLeft = b - 1
	Fn10874(m, b6, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jw:
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	HM = *(*int32)(unsafe.Add(a, uint32(b5+bk<<2)))
	if uint32(HM) <= uint32(bj) {
		goto jP
	}
	eq = 0
jQ:
	q7 = P - 2
	if uint32(q7) <= uint32(eq) {
		goto jR
	}
	er = eq
	iK = q7
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = 1
	q9 = int32(uint32(iK-er)>>(uint(q8)%32)) + er
	es = q9 + q8
	if uint32(P) <= uint32(es) {
		goto jL
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b5+es<<2)))
	HQ = base.B2i32(uint32(bj) < uint32(iL))
	if uint32(bj) < uint32(iL) {
		goto jT
	}
	iM = iK
jU:
	if uint32(bj) < uint32(iL) {
		goto jV
	}
	et = es
jW:
	if uint32(et) < uint32(iM) {
		er = et
		iK = iM
		goto jS
	}
	iN = et
jX:
	*(*int32)(unsafe.Add(a, uint32(G)+532)) = iN
	iO = iN
cv:
	ra = iO
	goto cu
jP:
	b6 = bk + 1
	if uint32(P) <= uint32(b6) {
		goto jO
	}
	HN = *(*int32)(unsafe.Add(a, uint32(b5+b6<<2)))
	if uint32(bj) < uint32(HN) {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(G)+532)) = b6
	b7 = bk + 2
	if uint32(P) <= uint32(b7) {
		goto jN
	}
	HO = *(*int32)(unsafe.Add(a, uint32(b5+b7<<2)))
	if uint32(bj) < uint32(HO) {
		iO = b6
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(G)+532)) = b7
	ep = bk + 3
	if uint32(P) <= uint32(ep) {
		goto jM
	}
	HP = *(*int32)(unsafe.Add(a, uint32(b5+ep<<2)))
	if uint32(bj) < uint32(HP) {
		iO = b7
		goto cv
	}
	eq = ep
	goto jQ
jY:
	ra = bk
	goto cu
jR:
	iN = eq
	goto jX
jT:
	iM = q9
	goto jU
jV:
	et = er
	goto jW
eY:
	rd = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+756)) = rc - rd
	HV = *(*int32)(unsafe.Add(a, uint32(aD)+752))
	re = (HV + rd) & 3
	*(*int32)(unsafe.Add(a, uint32(aD)+752)) = re
	rg = aD + re<<5 + 624
	goto eZ
jZ:
	m.StepsLeft = b - 1
	Fn10874(m, iQ, rm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jf:
	H1 = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	H2 = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+16))
	if ew&-268435456 == 268435456 {
		goto j0
	}
	iR = ew & -268238848
	if iR != 537001984 {
		goto j1
	}
	b8 = 2
F:
	if b8 != H2-H1 {
		goto j2
	}
	rn = ev
j3:
	ro = rj << 5
	H7 = *(*int32)(unsafe.Add(a, uint32(ri+ro)+16))
	rp = rn
	rq = ro
	iS = H7
	goto jg
j0:
	iQ = ew & 268435455
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+276))
	if uint32(rm) <= uint32(iQ) {
		goto jZ
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(rl)+272))
	H4 = *(*int32)(unsafe.Add(a, uint32(H3+iQ<<2)))
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+4))
	b8 = H5
	goto F
j4:
	b8 = 3
	goto F
j1:
	if iR == 536936448 {
		b8 = 1
		goto F
	}
	if iR != 536870912 {
		goto j4
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(ew&65535*12)+uint32(_consts[2])))
	b8 = H6
	goto F
j2:
	rn = 126
	goto j3
jh:
	b9 = iS
	goto ji
jj:
	e = 0
	goto a
jk:
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Id = *(*int32)(unsafe.Add(a, uint32(rr)+168))
	*(*int32)(unsafe.Add(a, uint32(rr)+168)) = Id + 1
	goto jl
cq:
	Ik = 1030
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(Ik)
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+20)) = uint8(iX)
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = iX
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = NH
	Il = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	Im = Il & 248
	*(*uint8)(unsafe.Add(a, uint32(aF)+2)) = uint8(Im)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = iX
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = 0
	In = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if In != 0 {
		goto cw
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rs = *(*int32)(unsafe.Add(a, uint32(ez)+20))
	Io = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(Io)+4)))
	if Ip&7 != 0 {
		goto cx
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(ez)+96))
	if rs != Iq {
		goto cx
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+460))
	It = *(*int32)(unsafe.Add(a, uint32(Is)+32))
	if It == 0 {
		goto cw
	}
cx:
	Iu = *(*int32)(unsafe.Add(a, uint32(rs)+24))
	Iv = *(*int32)(unsafe.Add(a, uint32(ez)+160))
	Iw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ix = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Iy = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Iy
	NI = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	*(*int64)(unsafe.Add(a, uint32(aE))) = NI
	iY = 0
	m.StepsLeft = b - 1
	Iz = Fn3150(m, Ix, Iw, b9, iY, Iv, Iu, aE)
	a = m.M
	b = m.StepsLeft
	if Iz == iY {
		iZ = iY
		goto cr
	}
cw:
	iZ = aF
	goto cr
jm:
	m.StepsLeft = b - 1
	If = Fn2612(m, ex, 24)
	a = m.M
	b = m.StepsLeft
	iW = If
	goto jn
j5:
	e = by
	goto a
j6:
	Jk = m.G0
	eN = Jk - 16
	m.G0 = eN
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = rI
	*(*int32)(unsafe.Add(a, uint32(eN))) = i9
	m.StepsLeft = b - 1
	Jl = Fn10873(m, 8584077, eN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Jl
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bv) < uint32(rz) {
		goto j7
	}
	Ji = m.G0
	eM = Ji - 16
	m.G0 = eM
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = rz
	*(*int32)(unsafe.Add(a, uint32(eM))) = bv
	m.StepsLeft = b - 1
	Jj = Fn10873(m, 8584077, eM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Jj
	base.Wasm_trap_unreachable()
	for {
	}
j8:
	m.StepsLeft = b - 1
	Fn10874(m, eD, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j9:
	m.StepsLeft = b - 1
	Fn10874(m, eA, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ka:
	m.StepsLeft = b - 1
	Fn10874(m, cc, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kb:
	m.StepsLeft = b - 1
	Fn10874(m, cb, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	ca = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ID = *(*int32)(unsafe.Add(a, uint32(ca+bl<<2)))
	if uint32(ID) <= uint32(a2) {
		goto kc
	}
	eB = 0
kd:
	rw = Q - 2
	if uint32(rw) <= uint32(eB) {
		goto ke
	}
	eC = eB
	i0 = rw
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = 1
	ry = int32(uint32(i0-eC)>>(uint(rx)%32)) + eC
	eD = ry + rx
	if uint32(Q) <= uint32(eD) {
		goto j8
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ca+eD<<2)))
	IH = base.B2i32(uint32(a2) < uint32(i1))
	if uint32(a2) < uint32(i1) {
		goto kg
	}
	i2 = i0
kh:
	if uint32(a2) < uint32(i1) {
		goto ki
	}
	eE = eD
kj:
	if uint32(eE) < uint32(i2) {
		eC = eE
		i0 = i2
		goto kf
	}
	i3 = eE
kk:
	*(*int32)(unsafe.Add(a, uint32(bu)+532)) = i3
	i4 = i3
cz:
	bv = i4
	goto cy
kc:
	cb = bl + 1
	if uint32(Q) <= uint32(cb) {
		goto kb
	}
	IE = *(*int32)(unsafe.Add(a, uint32(ca+cb<<2)))
	if uint32(a2) < uint32(IE) {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+532)) = cb
	cc = bl + 2
	if uint32(Q) <= uint32(cc) {
		goto ka
	}
	IF = *(*int32)(unsafe.Add(a, uint32(ca+cc<<2)))
	if uint32(a2) < uint32(IF) {
		i4 = cb
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+532)) = cc
	eA = bl + 3
	if uint32(Q) <= uint32(eA) {
		goto j9
	}
	IG = *(*int32)(unsafe.Add(a, uint32(ca+eA<<2)))
	if uint32(a2) < uint32(IG) {
		i4 = cc
		goto cz
	}
	eB = eA
	goto kd
kl:
	bv = bl
	goto cy
ke:
	i3 = eB
	goto kk
kg:
	i2 = ry
	goto kh
ki:
	eE = eC
	goto kj
j7:
	II = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	IJ = *(*int32)(unsafe.Add(a, uint32(II+bv<<2)))
	i5 = a2 - IJ
	if bv != 0 {
		goto km
	}
	rD = 1073741823
	if uint32(i5-rD) < 3221225472 {
		i6 = rD
		goto cA
	}
	rE = 1073741823
	IK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+52))
	rF = IL + i5
	if uint32(rE) <= uint32(rF) {
		goto kn
	}
	rG = rF
ko:
	i6 = rG
cA:
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if IM == 0 {
		goto kp
	}
kq:
	rH = 0
	IS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	IT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	IU = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	IV = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	m.StepsLeft = b - 1
	eF = Fn3179(m, IS+240, IT, IU, IV)
	a = m.M
	b = m.StepsLeft
	if eF == rH {
		by = rH
		goto l
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eF&-268435456 == 268435456 {
		goto kr
	}
	bx = i8
ks:
	eG = *(*int32)(unsafe.Add(a, uint32(bx)+204))
	if 268435456 <= uint32(eG) {
		goto kt
	}
	a3 = bx + 200
	I1 = *(*int32)(unsafe.Add(a, uint32(bx)+208))
	if I1 == eG {
		goto ku
	}
	rS = eG
kv:
	jj = rS + 1
	*(*int32)(unsafe.Add(a, uint32(bx)+204)) = jj
	if jj != 0 {
		goto kw
	}
	rT = 0
	I3 = m.G0
	eJ = I3 - 16
	m.G0 = eJ
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = rT
	*(*int32)(unsafe.Add(a, uint32(eJ))) = rT
	m.StepsLeft = b - 1
	I4 = Fn10873(m, 8584077, eJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = I4
	base.Wasm_trap_unreachable()
	for {
	}
km:
	rA = 1073741823
	rB = i5 + 1
	if uint32(rA) <= uint32(rB) {
		goto kx
	}
	rC = rB
ky:
	i6 = rC
	goto cA
kx:
	rC = rA
	goto ky
kn:
	rG = rE
	goto ko
l:
	m.G0 = o + 48
	goto j5
kp:
	IN = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+37)) = uint16(bw)
	i7 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bv + IN
	*(*uint8)(unsafe.Add(a, uint32(o)+39)) = uint8(bw)
	*(*uint16)(unsafe.Add(a, uint32(o)+29)) = uint16(bw)
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = i6
	*(*uint8)(unsafe.Add(a, uint32(o)+31)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = rv
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = rv + IC<<(uint(i7)%32)
	IO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	IP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+92))
	NJ = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = NK
	m.StepsLeft = b - 1
	IR = Fn3873(m, IO, IQ, l0+24, o+40, ru, o+16, o+8)
	a = m.M
	b = m.StepsLeft
	if IR == bw {
		by = bw
		goto l
	}
	goto kq
kr:
	i9 = eF & 268435455
	rI = *(*int32)(unsafe.Add(a, uint32(i8)+276))
	if uint32(rI) <= uint32(i9) {
		goto j6
	}
	IW = *(*int32)(unsafe.Add(a, uint32(i8)+272))
	rJ = *(*int32)(unsafe.Add(a, uint32(IW+i9<<2)))
	IX = *(*int32)(unsafe.Add(a, uint32(rJ)+8))
	*(*int32)(unsafe.Add(a, uint32(rJ)+8)) = IX | 6
	IY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = IY
	goto ks
kt:
	IZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I0 = 1
	*(*uint8)(unsafe.Add(a, uint32(IZ)+74)) = uint8(I0)
	by = 0
	goto l
kw:
	I7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	rU = I7 + jj<<3
	*(*int32)(unsafe.Add(a, uint32(rU-4))) = ru
	*(*int32)(unsafe.Add(a, uint32(rU-8))) = eF
	I8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NN = *(*int64)(unsafe.Add(a, uint32(l0+I8<<5+628)))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	I9 = *(*int32)(unsafe.Add(a, uint32(eK)+32))
	if uint32(I9) <= 19 {
		goto kz
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eL == 0 {
		goto cB
	}
	jk = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	jl = (0-jk)&7 + jk
	jm = jl + 20
	Jb = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if base.B2i32(uint32(Jb) < uint32(jm))|base.B2i32(uint32(jm) < uint32(jk)) != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = jm
	if jl != 0 {
		a4 = jl
		goto cC
	}
cB:
	m.StepsLeft = b - 1
	Jc = Fn2611(m, eK, 20)
	a = m.M
	b = m.StepsLeft
	jn = Jc
kA:
	if jn != 0 {
		a4 = jn
		goto cC
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Je = 1
	*(*uint8)(unsafe.Add(a, uint32(Jd)+73)) = uint8(Je)
	by = 0
	goto l
kB:
	I5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I6 = 1
	*(*uint8)(unsafe.Add(a, uint32(I5)+73)) = uint8(I6)
	by = 0
	goto l
ku:
	rK = 1
	eH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eH == 8 {
		goto kC
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if cd == 0 {
		goto kD
	}
	if 134217727 < uint32(cd) {
		goto kE
	}
	ja = 1
	rL = cd << 4
	jb = cd
	jc = cd<<(uint(ja)%32) | base.B2i32(7 < uint32(ja<<(uint(0-base.I32_clz(rL-ja))%32)-rL))
kF:
	m.StepsLeft = b - 1
	jd = Fn1061(m, jc<<3)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		goto kG
	}
	if jb != 0 {
		goto kH
	}
kI:
	m.StepsLeft = b - 1
	Fn1062(m, eH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = jc
	*(*int32)(unsafe.Add(a, uint32(a3))) = jd
kJ:
	eI = 1
P:
	if eI == 0 {
		goto kB
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(bx)+204))
	rS = I2
	goto kv
kC:
	m.StepsLeft = b - 1
	jg = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if jg == 0 {
		goto kK
	}
	rO = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if rO != 0 {
		goto kL
	}
kM:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = rK
	*(*int32)(unsafe.Add(a, uint32(a3))) = jg
	goto kJ
kD:
	jb = 0
	jc = rK
	goto kF
kE:
	eI = 0
	goto P
kG:
	eI = 0
	goto P
kH:
	je = eH
	jf = jd
kN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NL = *(*int64)(unsafe.Add(a, uint32(je)))
	*(*int64)(unsafe.Add(a, uint32(jf))) = NL
	rM = 8
	rN = je + rM
	if uint32(rN) < uint32(eH+jb<<3) {
		je = rN
		jf = jf + rM
		goto kN
	}
	goto kI
kK:
	eI = 0
	goto P
kL:
	rP = 8
	jh = rP
	ji = jg
kO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NM = *(*int64)(unsafe.Add(a, uint32(jh)))
	*(*int64)(unsafe.Add(a, uint32(ji))) = NM
	rQ = 8
	rR = jh + rQ
	if uint32(rR) < uint32(rO<<3+rP) {
		jh = rR
		ji = ji + rQ
		goto kO
	}
	goto kM
cC:
	Jf = 1041
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(Jf)
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = eG
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+4)) = NN
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	Jh = Jg & 248
	*(*uint8)(unsafe.Add(a, uint32(a4)+2)) = uint8(Jh)
	by = a4
	goto l
kz:
	m.StepsLeft = b - 1
	Ja = Fn2612(m, eK, 20)
	a = m.M
	b = m.StepsLeft
	jn = Ja
	goto kA
fj:
	m.StepsLeft = b - 1
	Jp = Fn2612(m, eP, eO)
	a = m.M
	b = m.StepsLeft
	js = Jp
	goto fk
fl:
	e = 0
	goto a
fg:
	m.StepsLeft = b - 1
	JA = Fn2612(m, eS, eR)
	a = m.M
	b = m.StepsLeft
	jw = JA
	goto fh
fi:
	e = 0
	goto a
fd:
	m.StepsLeft = b - 1
	JK = Fn2612(m, eV, eU)
	a = m.M
	b = m.StepsLeft
	jA = JK
	goto fe
ff:
	e = 0
	goto a
e9:
	rY = 536871021
	JV = m.G0
	aI = JV - 32
	m.G0 = aI
	JW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NR = *(*int64)(unsafe.Add(a, uint32(l0+JW<<5+628)))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	JX = *(*int32)(unsafe.Add(a, uint32(eX)+32))
	if uint32(JX) <= 23 {
		goto kP
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY == 0 {
		goto cD
	}
	jC = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	jD = (0-jC)&7 + jC
	jE = jD + 24
	JZ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	if base.B2i32(uint32(JZ) < uint32(jE))|base.B2i32(uint32(jE) < uint32(jC)) != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = jE
	if jD != 0 {
		aJ = jD
		goto cE
	}
cD:
	m.StepsLeft = b - 1
	J0 = Fn2611(m, eX, 24)
	a = m.M
	b = m.StepsLeft
	jF = J0
kQ:
	if jF != 0 {
		aJ = jF
		goto cE
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	J2 = 1
	*(*uint8)(unsafe.Add(a, uint32(J1)+73)) = uint8(J2)
	e0 = 0
cF:
	m.G0 = aI + 32
	if e0 == 0 {
		e = jB
		goto a
	}
	r0 = e0
	goto fa
cE:
	J3 = 1030
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(J3)
	jG = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+20)) = uint8(jG)
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = rY
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = jG
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = NR
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	J5 = J4 & 248
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(J5)
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = jG
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = 0
	J6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if J6 != 0 {
		goto cG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rZ = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	J7 = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	J8 = int32(*(*uint8)(unsafe.Add(a, uint32(J7)+4)))
	if J8&7 != 0 {
		goto cH
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(eZ)+96))
	if rZ != J9 {
		goto cH
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+460))
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)+32))
	if Kc == 0 {
		goto cG
	}
cH:
	Kd = *(*int32)(unsafe.Add(a, uint32(rZ)+24))
	Ke = *(*int32)(unsafe.Add(a, uint32(eZ)+160))
	Kf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Kg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Kh = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = Kh
	NS = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(aI))) = NS
	jH = 0
	m.StepsLeft = b - 1
	Ki = Fn3150(m, Kg, Kf, rY, jH, Ke, Kd, aI)
	a = m.M
	b = m.StepsLeft
	if Ki == jH {
		e0 = jH
		goto cF
	}
cG:
	e0 = aJ
	goto cF
kP:
	m.StepsLeft = b - 1
	JY = Fn2612(m, eX, 24)
	a = m.M
	b = m.StepsLeft
	jF = JY
	goto kQ
fb:
	m.StepsLeft = b - 1
	Kl = Fn2612(m, e2, e1)
	a = m.M
	b = m.StepsLeft
	jL = Kl
	goto fc
e6:
	m.StepsLeft = b - 1
	Kv = Fn2612(m, e5, e4)
	a = m.M
	b = m.StepsLeft
	jP = Kv
	goto e7
e8:
	e = 0
	goto a
e0:
	KD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = KD
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+112, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
e1:
	jQ = 1
	*(*int32)(unsafe.Add(a, uint32(ce)+756)) = r5 - jQ
	KE = *(*int32)(unsafe.Add(a, uint32(ce)+752))
	r6 = (KE + jQ) & 3
	*(*int32)(unsafe.Add(a, uint32(ce)+752)) = r6
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(ce+r6<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(r4))) = uint8(KF)
	r7 = jQ
	goto e2
aM:
	sb = c + 176
	cf = a5 - 948
	sc = *(*int32)(unsafe.Add(a, uint32(cf)+756))
	if sc != 0 {
		goto kR
	}
	m.StepsLeft = b - 1
	KM = Fn3351(m, a5, sb, 0)
	a = m.M
	b = m.StepsLeft
	se = KM
kS:
	if se == 0 {
		e = aL
		goto a
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if jS != 16 {
		goto kT
	}
	sg = c + 176
	bn = a5 - 948
	KO = *(*int32)(unsafe.Add(a, uint32(bn)+756))
	if KO != 0 {
		goto kU
	}
	m.StepsLeft = b - 1
	KR = Fn3351(m, a5, sg, 0)
	a = m.M
	b = m.StepsLeft
	if KR != 0 {
		goto kV
	}
	si = 0
kW:
	sj = si
kX:
	if sj == 0 {
		e = aL
		goto a
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if sk != 109 {
		goto kY
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	st = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K1 + st
	K2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	su = (K2 - st) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = su
	NV = *(*int64)(unsafe.Add(a, uint32(l0+su<<5+628)))
	sv = l0 + 920
	e7 = 16
	e8 = *(*int32)(unsafe.Add(a, uint32(sv)+4))
	K3 = *(*int32)(unsafe.Add(a, uint32(e8)+32))
	if uint32(K3) < uint32(e7) {
		goto kZ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto cI
	}
	jV = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	jW = (0-jV)&7 + jV
	jX = jW + e7
	K5 = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if base.B2i32(uint32(K5) < uint32(jX))|base.B2i32(uint32(jX) < uint32(jV)) != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = jX
	if jW != 0 {
		aN = jW
		goto cJ
	}
cI:
	m.StepsLeft = b - 1
	K6 = Fn2611(m, e8, e7)
	a = m.M
	b = m.StepsLeft
	jY = K6
k0:
	if jY != 0 {
		aN = jY
		goto cJ
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(sv)))
	K8 = 1
	*(*uint8)(unsafe.Add(a, uint32(K7)+73)) = uint8(K8)
	aN = 0
cJ:
	if aN == 0 {
		e = aL
		goto a
	}
	K9 = 1044
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(K9)
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = NV
	La = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	Lb = La & 248
	*(*uint8)(unsafe.Add(a, uint32(aN)+2)) = uint8(Lb)
	e = aN
	goto a
e3:
	r9 = 2
	if bm == 11 {
		goto k1
	}
	m.StepsLeft = b - 1
	KJ = Fn2884(m, l0, r9, l1)
	a = m.M
	b = m.StepsLeft
	sa = KJ
k2:
	if sa == 0 {
		e = aL
		goto a
	}
	goto aM
e4:
	KH = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[0])))
	r8 = KH
	goto e5
k1:
	m.StepsLeft = b - 1
	KI = Fn2883(m, l0, r9, l1)
	a = m.M
	b = m.StepsLeft
	sa = KI
	goto k2
kR:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(cf)+756)) = sc - jR
	KK = *(*int32)(unsafe.Add(a, uint32(cf)+752))
	sd = (KK + jR) & 3
	*(*int32)(unsafe.Add(a, uint32(cf)+752)) = sd
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(cf+sd<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(sb))) = uint8(KL)
	se = jR
	goto kS
kT:
	if uint32(jS) <= 125 {
		goto k3
	}
	sf = 8573029
k4:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = sf
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8442937
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c+80, 1)
	a = m.M
	b = m.StepsLeft
	e = aL
	goto a
k3:
	KN = *(*int32)(unsafe.Add(a, uint32(jS<<2)+uint32(_consts[0])))
	sf = KN
	goto k4
kU:
	KP = *(*int32)(unsafe.Add(a, uint32(bn)+752))
	sh = 1
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(bn+(KP+sh)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(sg))) = uint8(KQ)
	sj = sh
	goto kX
kV:
	KS = *(*int32)(unsafe.Add(a, uint32(bn)+756))
	jT = 1
	*(*int32)(unsafe.Add(a, uint32(bn)+756)) = KS + jT
	KT = *(*int32)(unsafe.Add(a, uint32(bn)+752))
	*(*int32)(unsafe.Add(a, uint32(bn)+752)) = (KT - jT) & 3
	si = jT
	goto kW
kY:
	KU = m.G0
	jU = KU - 16
	m.G0 = jU
	aM = a5 - 948
	sl = *(*int32)(unsafe.Add(a, uint32(aM)+756))
	if sl != 0 {
		goto k5
	}
	so = jU + 15
	m.StepsLeft = b - 1
	KW = Fn3351(m, a5, so, 0)
	a = m.M
	b = m.StepsLeft
	if KW == 0 {
		goto cK
	}
	sp = so
k6:
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(sp))))
	if KX == sk {
		goto cK
	}
	KY = *(*int32)(unsafe.Add(a, uint32(aM)+756))
	sq = 1
	*(*int32)(unsafe.Add(a, uint32(aM)+756)) = KY + sq
	KZ = *(*int32)(unsafe.Add(a, uint32(aM)+752))
	*(*int32)(unsafe.Add(a, uint32(aM)+752)) = (KZ - sq) & 3
cK:
	m.G0 = jU + 16
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if uint32(sr) <= 125 {
		goto k7
	}
	ss = 8573029
k8:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ss
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8407902
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	e = aL
	goto a
k5:
	sm = 1
	*(*int32)(unsafe.Add(a, uint32(aM)+756)) = sl - sm
	KV = *(*int32)(unsafe.Add(a, uint32(aM)+752))
	sn = (KV + sm) & 3
	*(*int32)(unsafe.Add(a, uint32(aM)+752)) = sn
	sp = aM + sn<<5 + 624
	goto k6
k7:
	K0 = *(*int32)(unsafe.Add(a, uint32(sr<<2)+uint32(_consts[0])))
	ss = K0
	goto k8
kZ:
	m.StepsLeft = b - 1
	K4 = Fn2612(m, e8, e7)
	a = m.M
	b = m.StepsLeft
	jY = K4
	goto k0
c8:
	Lc = *(*int32)(unsafe.Add(a, uint32(jZ)+104))
	*(*int32)(unsafe.Add(a, uint32(jZ)+104)) = Lc - 1
	goto c9
U:
	tb = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, tb, 1)
	a = m.M
	b = m.StepsLeft
	h = tb
	goto b
dc:
	MV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ta = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = MV + ta
	MW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (MW - ta) & 3
	MX = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if MX != 1109 {
		h = l
		goto b
	}
	goto U
da:
	sz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = sy - sz
	Lg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sA = (Lg + sz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = sA
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(sw+sA<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(sB)
	j1 = sB
	goto db
de:
	ah = 0
	Lm = m.G0
	bo = Lm - 16
	m.G0 = bo
	m.StepsLeft = b - 1
	sO = Fn2838(m, l0, ah, l1, 1, ah, ah)
	a = m.M
	b = m.StepsLeft
	if sO == ah {
		bp = ah
		goto s
	}
	sP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if sP != 0 {
		goto k9
	}
	m.StepsLeft = b - 1
	Lo = Fn3351(m, l0+948, bo+15, 2)
	a = m.M
	b = m.StepsLeft
	if Lo == 0 {
		bp = ah
		goto s
	}
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+15)))
	sT = Lp
la:
	if sT&255 != 12 {
		goto lb
	}
	Lq = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if Lq == 1109 {
		goto lc
	}
ld:
	Lu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	NY = *(*int64)(unsafe.Add(a, uint32(l0+Lu<<5+628)))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Lv = *(*int32)(unsafe.Add(a, uint32(fa)+32))
	if uint32(Lv) <= 23 {
		goto le
	}
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if fb == 0 {
		goto cL
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	j6 = (0-j5)&7 + j5
	j7 = j6 + 24
	Lx = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if base.B2i32(uint32(Lx) < uint32(j7))|base.B2i32(uint32(j7) < uint32(j5)) != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = j7
	if j6 != 0 {
		S = j6
		goto cM
	}
cL:
	m.StepsLeft = b - 1
	Ly = Fn2611(m, fa, 24)
	a = m.M
	b = m.StepsLeft
	j8 = Ly
lf:
	if j8 != 0 {
		S = j8
		goto cM
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	LA = 1
	*(*uint8)(unsafe.Add(a, uint32(Lz)+73)) = uint8(LA)
	S = 0
cM:
	if S == 0 {
		bp = ah
		goto s
	}
	NZ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	LB = 1016
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(LB)
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = sO
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 0
	LC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	LD = LC & 248
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(LD)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = NZ | NY&-4294967296
	bp = S
s:
	m.G0 = bo + 16
	if bp != 0 {
		l = bp
		goto g
	}
	h = ah
	goto b
dd:
	sC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if sC != 0 {
		goto lg
	}
	j3 = 0
	m.StepsLeft = b - 1
	Lk = Fn3351(m, sx, c+174, j3)
	a = m.M
	b = m.StepsLeft
	if Lk == j3 {
		h = j3
		goto b
	}
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	bA = Ll
lh:
	sG = 28
	sH = 255
	if base.B2i32(uint32((bA-sG)&sH) < uint32(sG))|base.B2i32(uint32((bA-73)&sH) < 6) != 0 {
		goto Q
	}
	sI = 255
	j4 = bA & sI
	if base.B2i32(j4 == 17)|base.B2i32(uint32((bA-56)&sI) < 16) != 0 {
		goto Q
	}
	switch j4 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto Q
	default:
	}
	if 2 < uint32((bA-25)&255) {
		goto li
	}
Q:
	sJ = 0
	m.StepsLeft = b - 1
	sK = Fn2755(m, l0, l, sJ)
	a = m.M
	b = m.StepsLeft
	if sK != 0 {
		l = sK
		goto g
	}
	h = sJ
	goto b
lg:
	sD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = sC - sD
	Lj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sE = (Lj + sD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = sE
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(sw+sE<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(sF)
	bA = sF
	goto lh
li:
	if j4 != 18 {
		sN = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 253, sN, 1)
		a = m.M
		b = m.StepsLeft
		h = sN
		goto b
	}
	sL = 0
	m.StepsLeft = b - 1
	sM = Fn2756(m, l0, l, sL)
	a = m.M
	b = m.StepsLeft
	if sM != 0 {
		l = sM
		goto g
	}
	h = sL
	goto b
k9:
	sQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = sP - sQ
	Ln = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	sR = (Ln + sQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = sR
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+sR<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(bo)+15)) = uint8(sS)
	sT = sS
	goto la
lb:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	bp = ah
	goto s
lj:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, bo)
	a = m.M
	b = m.StepsLeft
	bp = ah
	goto s
lc:
	sU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Lr = *(*int32)(unsafe.Add(a, uint32(sU)+8))
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(Lr)+33)))
	if Ls&2 == 0 {
		goto lj
	}
	Lt = 1
	*(*uint8)(unsafe.Add(a, uint32(sU)+164)) = uint8(Lt)
	goto ld
le:
	m.StepsLeft = b - 1
	Lw = Fn2612(m, fa, 24)
	a = m.M
	b = m.StepsLeft
	j8 = Lw
	goto lf
df:
	LE = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if LE == 1109 {
		goto lk
	}
	s7 = 0
	m.StepsLeft = b - 1
	s8 = Fn2897(m, l0, j2, l, l1, l5, s7)
	a = m.M
	b = m.StepsLeft
	if s8 != 0 {
		l = s8
		goto g
	}
	h = s7
	goto b
lk:
	LF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+8))
	LH = int32(*(*uint8)(unsafe.Add(a, uint32(LG)+33)))
	if LH&4 == 0 {
		goto ll
	}
	if sV == 0 {
		goto lm
	}
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(j9)
	m.StepsLeft = b - 1
	ka = Fn2898(m, l0, l1, c+175, j9)
	a = m.M
	b = m.StepsLeft
	if ka == j9 {
		goto R
	}
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+175)))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	LJ = *(*int32)(unsafe.Add(a, uint32(fc)+32))
	if uint32(LJ) <= 27 {
		goto ln
	}
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	if fd == 0 {
		goto cN
	}
	kb = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	kc = (0-kb)&7 + kb
	kd = kc + 28
	LL = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if base.B2i32(uint32(LL) < uint32(kd))|base.B2i32(uint32(kd) < uint32(kb)) != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = kd
	if kc != 0 {
		T = kc
		goto lo
	}
cN:
	m.StepsLeft = b - 1
	LM = Fn2611(m, fc, 28)
	a = m.M
	b = m.StepsLeft
	ke = LM
lp:
	if ke == 0 {
		goto lq
	}
	T = ke
lo:
	N0 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	N1 = int64(*(*uint32)(unsafe.Add(a, uint32(ka)+8)))
	LN = 1110
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(LN)
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = ka
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 0
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	LP = LO & 248
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(LP)
	if LI&1 != 0 {
		goto lr
	}
	sZ = -123
ls:
	*(*uint8)(unsafe.Add(a, uint32(T)+24)) = uint8(sZ)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = N0 | N1<<32
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if LQ != 0 {
		goto cO
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s0 = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	LR = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(LR)+4)))
	if LS&7 != 0 {
		goto cP
	}
	LT = *(*int32)(unsafe.Add(a, uint32(fe)+96))
	if s0 != LT {
		goto cP
	}
	LU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	LV = *(*int32)(unsafe.Add(a, uint32(LU)+460))
	LW = *(*int32)(unsafe.Add(a, uint32(LV)+32))
	if LW == 0 {
		goto cO
	}
cP:
	LX = *(*int32)(unsafe.Add(a, uint32(s0)+24))
	LY = *(*int32)(unsafe.Add(a, uint32(fe)+160))
	LZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L6
	N2 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N2
	s1 = 0
	m.StepsLeft = b - 1
	L7 = Fn3150(m, L0, LZ, 536871017, s1, LY, LX, c+16)
	a = m.M
	b = m.StepsLeft
	if L7 == s1 {
		goto R
	}
cO:
	s2 = 536871021
	L8 = m.G0
	aO = L8 - 32
	m.G0 = aO
	L9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	N3 = *(*int64)(unsafe.Add(a, uint32(l0+L9<<5+628)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Ma = *(*int32)(unsafe.Add(a, uint32(ff)+32))
	if uint32(Ma) <= 23 {
		goto lt
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	if fg == 0 {
		goto cQ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	kg = (0-kf)&7 + kf
	kh = kg + 24
	Mc = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	if base.B2i32(uint32(Mc) < uint32(kh))|base.B2i32(uint32(kh) < uint32(kf)) != 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = kh
	if kg != 0 {
		aP = kg
		goto cR
	}
cQ:
	m.StepsLeft = b - 1
	Md = Fn2611(m, ff, 24)
	a = m.M
	b = m.StepsLeft
	ki = Md
lu:
	if ki != 0 {
		aP = ki
		goto cR
	}
	Me = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Mf = 1
	*(*uint8)(unsafe.Add(a, uint32(Me)+73)) = uint8(Mf)
	cg = 0
cS:
	m.G0 = aO + 32
	if cg == 0 {
		goto R
	}
	N5 = int64(*(*uint32)(unsafe.Add(a, uint32(T)+8)))
	N6 = int64(*(*uint32)(unsafe.Add(a, uint32(cg)+4)))
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	Mw = *(*int32)(unsafe.Add(a, uint32(fi)+32))
	if uint32(Mw) <= 23 {
		goto lv
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if fj == 0 {
		goto cT
	}
	kl = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	km = (0-kl)&7 + kl
	kn = km + 24
	My = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if base.B2i32(uint32(My) < uint32(kn))|base.B2i32(uint32(kn) < uint32(kl)) != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = kn
	if km != 0 {
		U = km
		goto cU
	}
cT:
	m.StepsLeft = b - 1
	Mz = Fn2611(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	ko = Mz
lw:
	if ko != 0 {
		U = ko
		goto cU
	}
lq:
	MA = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	MB = 1
	*(*uint8)(unsafe.Add(a, uint32(MA)+73)) = uint8(MB)
R:
	h = 0
	goto b
ll:
	sX = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 178, sX, 1)
	a = m.M
	b = m.StepsLeft
	h = sX
	goto b
lm:
	sY = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 175, sY, 1)
	a = m.M
	b = m.StepsLeft
	h = sY
	goto b
cU:
	MC = 1111
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(MC)
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cg
	s4 = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = s4
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	ME = MD & 248
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(ME)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = N5<<32 | N6
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = s4
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if MF != 0 {
		l = U
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s5 = *(*int32)(unsafe.Add(a, uint32(fk)+20))
	MG = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(MG)+4)))
	if MH&7 != 0 {
		goto cV
	}
	MI = *(*int32)(unsafe.Add(a, uint32(fk)+96))
	if s5 != MI {
		goto cV
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)+460))
	ML = *(*int32)(unsafe.Add(a, uint32(MK)+32))
	if ML == 0 {
		l = U
		goto g
	}
cV:
	MM = *(*int32)(unsafe.Add(a, uint32(s5)+24))
	MN = *(*int32)(unsafe.Add(a, uint32(fk)+160))
	MO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	MP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	MQ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = MQ
	N7 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c))) = N7
	s6 = 0
	m.StepsLeft = b - 1
	MR = Fn3150(m, MP, MO, 536871016, s6, MN, MM, c)
	a = m.M
	b = m.StepsLeft
	if MR != 0 {
		l = U
		goto g
	}
	h = s6
	goto b
ln:
	m.StepsLeft = b - 1
	LK = Fn2612(m, fc, 28)
	a = m.M
	b = m.StepsLeft
	ke = LK
	goto lp
lr:
	sZ = -121
	goto ls
cR:
	Mg = 1030
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(Mg)
	kj = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+20)) = uint8(kj)
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = s2
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = kj
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = N3
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	Mi = Mh & 248
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(Mi)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = kj
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = 0
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if Mj != 0 {
		goto cW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s3 = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	Mk = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(Mk)+4)))
	if Ml&7 != 0 {
		goto cX
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(fh)+96))
	if s3 != Mm {
		goto cX
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)+460))
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+32))
	if Mp == 0 {
		goto cW
	}
cX:
	Mq = *(*int32)(unsafe.Add(a, uint32(s3)+24))
	Mr = *(*int32)(unsafe.Add(a, uint32(fh)+160))
	Ms = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Mt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Mu = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = Mu
	N4 = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	*(*int64)(unsafe.Add(a, uint32(aO))) = N4
	kk = 0
	m.StepsLeft = b - 1
	Mv = Fn3150(m, Mt, Ms, s2, kk, Mr, Mq, aO)
	a = m.M
	b = m.StepsLeft
	if Mv == kk {
		cg = kk
		goto cS
	}
cW:
	cg = aP
	goto cS
lt:
	m.StepsLeft = b - 1
	Mb = Fn2612(m, ff, 24)
	a = m.M
	b = m.StepsLeft
	ki = Mb
	goto lu
lv:
	m.StepsLeft = b - 1
	Mx = Fn2612(m, fi, 24)
	a = m.M
	b = m.StepsLeft
	ko = Mx
	goto lw
c1:
	MY = *(*int32)(unsafe.Add(a, uint32(kp)+104))
	*(*int32)(unsafe.Add(a, uint32(kp)+104)) = MY - 1
	goto c2
}
func Fn4235(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i7, i8, U, yK, yL, yM, b, f, e, g, p, n5, yN, yO, n6, yP int32
	var yQ, yR, yS, yT, n7, yU, yV, yW, c1, eL, yX, yY, yZ, i9, y0, y1 int32
	var n8, ja, eM, n9, eN, oa, jb, jc, y2, ob, bY, jd, y3, oc, je, od int32
	var oe, eO, y4, y5, eP, jf, jg, jh, y6, y7, ji, bp, y8, jj, jk, y9 int32
	var of, c2, og, bZ, oh, b0, za, eQ, zb, zc, eR, jl, jm, jn, zd, ze int32
	var jo, aU, jp, oi, zf, zg, oj, ok, jq, jr, ol, zh, zi, js, eS, om int32
	var on, zj, jt, au, oo, eT, zk, zl, eU, ju, jv, jw, zm, zn, jx, aV int32
	var op, oq, or, zo, jy, b1, os, ot, eV, zp, ou, zq, ov, jz, jA, jB int32
	var jC, ow, ox, oy, oz, oA, jD, c3, oB, oC, zr, oD, zs, oE, jE, jF int32
	var oF, jG, jH, oG, oH, oI, oJ, oK, oL, oM, oN, zt, jI, jJ, jK, jL int32
	var oO, oP, oQ, J, oR, jM, jN, zu, oS, jO, zv, oT, jP, jQ, jR, oU int32
	var oV, oW, jS, oX, jT, oY, oZ, eW, zw, zx, eX, jU, jV, jW, zy, zz int32
	var jX, b2, zA, jY, jZ, zB, o0, o1, o2, zC, zD, zE, o3, zF, zG, o4 int32
	var o5, o6, o7, zH, j0, c4, ad, zI, o8, zJ, j1, c5, zK, eY, o9, pa int32
	var j2, j3, pb, pc, pd, pe, pf, pg, j4, j5, ph, pi, pj, pk, pl, pm int32
	var eZ, j6, zL, e0, zM, zN, e1, j7, j8, j9, zO, zP, ka, aW, zQ, pn int32
	var zR, c6, e2, zS, e3, w, zT, ap, e4, kb, zU, zV, aX, kc, zW, c7 int32
	var zX, zY, po, av, zZ, z0, b3, kd, e5, z1, z2, pp, pq, aw, ke, z3 int32
	var c8, z4, z5, pr, ax, z6, z7, b4, kf, e6, z8, z9, kg, aq, kh, ps int32
	var Aa, Ab, pt, pu, ki, kj, pv, Ac, Ad, kk, Ae, aY, kl, Af, Ag, aZ int32
	var km, Ah, Ai, a0, kn, Aj, pw, e7, b5, px, ko, py, pz, B, n, kp int32
	var c9, Ak, pA, pB, kq, b6, b7, Al, Am, pC, pD, b8, b9, e8, pE, pF int32
	var kr, An, Ao, Ap, Aq, pG, pH, pI, pJ, Ar, As, pK, ks, e9, pL, fa int32
	var pM, kt, ku, pN, At, Au, ay, D, ae, fb, a1, pO, kv, kw, Av, pP int32
	var bq, kx, pQ, pR, da, db, pS, dc, dd, fc, ky, pT, pU, pV, fd, kz int32
	var pW, pX, de, df, pY, dg, dh, fe, kA, pZ, p0, p1, p2, ff, P, fg int32
	var Aw, kB, p3, fh, fi, p4, kC, kD, fj, p5, br, p6, ca, fk, Ax, kE int32
	var kF, fl, kG, p7, p8, p9, kH, cb, qa, Ay, di, qb, dj, dk, qc, cc int32
	var cd, qd, dl, dm, qe, bs, ce, qf, qg, qh, fm, fn, cf, qi, qj, fo int32
	var fp, qk, kI, kJ, Az, AA, fq, fr, ql, kK, kL, AB, cg, fs, qm, qn int32
	var qo, qp, qq, qr, AC, kM, AD, kN, AE, qs, qt, qu, qv, qw, ft, fu int32
	var qx, kO, kP, qy, AF, AG, AH, qz, AI, AJ, qA, qB, qC, AK, AL, AM int32
	var AN, AO, qD, AP, AQ, qE, qF, qG, AR, dn, fv, AS, AT, qH, qI, qJ int32
	var qK, qL, AU, AV, qM, kQ, fw, qN, fx, qO, fy, kR, qP, AW, h, k int32
	var AX, qQ, qR, do, AY, AZ, qS, qT, qU, a2, A0, A1, A2, A3, kS, A4 int32
	var A5, qV, qW, qX, fz, fA, qY, kT, kU, A6, A7, A8, qZ, q0, dp, ch int32
	var A9, Ba, q1, q2, dq, a3, az, ci, Bb, Bc, kV, bt, q3, fB, Bd, Be int32
	var q4, kW, fC, q5, fD, a4, kX, q6, q7, q8, q9, ra, kY, kZ, fE, rb int32
	var rc, rd, re, rf, dr, fF, rg, ds, dt, rh, du, dv, ri, rj, k0, Bf int32
	var Bg, rk, rl, rm, dw, dx, Bh, Bi, rn, ro, fG, fH, Bj, Bk, Bl, k1 int32
	var Bm, Bn, rp, rq, rr, dy, dz, Bo, Bp, rs, rt, fI, fJ, Bq, Br, Bs int32
	var ru, rv, dA, Bt, Bu, rw, rx, ry, dB, Bv, Bw, Bx, By, Bz, rz, fK int32
	var k2, BA, rA, BB, rB, rC, rD, rE, BC, BD, BE, BF, BG, BH, BI, BJ int32
	var BK, rF, rG, dC, BL, BM, rH, rI, rJ, dD, BN, BO, BP, BQ, BR, rK int32
	var fL, k3, BS, rL, BT, rM, rN, rO, rP, BU, BV, BW, BX, BY, BZ, B0 int32
	var B1, B2, k4, B3, cj, rQ, rR, fM, rS, rT, bu, rU, rV, r, bv, B4 int32
	var ck, B5, V, dE, dF, bw, fN, G, B6, rW, k5, rX, rY, fO, fP, rZ int32
	var fQ, fR, B7, r0, W, x, K, r1, bx, fS, r2, fT, fU, by, B8, k6 int32
	var r3, r4, fV, fW, r5, dG, dH, B9, r6, r7, r8, r9, sa, sb, bz, af int32
	var a5, bA, dI, bB, sc, sd, se, sf, sg, fX, fY, sh, dJ, dK, cl, dL int32
	var cm, cn, dM, dN, k7, si, bC, co, fZ, Ca, k8, k9, f0, f1, sj, a6 int32
	var cp, Cb, sk, sl, sm, Cc, sn, so, sp, sq, sr, ss, st, f2, f3, su int32
	var f4, f5, f6, f7, f8, aA, a7, a8, aB, Cd, Q, aC, Ce, Cf, Cg, Ch int32
	var Ci, la, Cj, Ck, sv, lb, f9, sw, ga, sx, lc, ld, Cl, Cm, le, Cn int32
	var Co, Cp, sy, sz, dO, gb, a9, Cq, sA, bD, Cr, sB, gc, dP, gd, sC int32
	var ge, sD, lf, lg, sE, Cs, sF, sG, sH, sI, sJ, gf, sK, Ct, lh, sL int32
	var sM, sN, sO, Cu, sP, sQ, Cv, Cw, gg, li, lj, Cx, sR, lk, Cy, sS int32
	var ll, lm, ln, sT, sU, sV, lo, sW, lp, sX, sY, sZ, gh, Cz, CA, gi int32
	var lq, lr, ls, CB, CC, lt, ag, CD, gj, CE, CF, gk, lu, lv, lw, CG int32
	var CH, lx, s0, CI, CJ, CK, s1, s2, s3, gl, CL, CM, gm, ly, lz, lA int32
	var CN, CO, lB, bE, CP, lC, lD, CQ, s4, ah, lE, s5, CR, CS, s6, s7 int32
	var lF, lG, s8, CT, CU, lH, CV, CW, CX, CY, CZ, C0, lI, lJ, C1, ba int32
	var s9, C2, C3, cq, ta, tb, gn, tc, td, bF, te, tf, s, bG, C4, cr int32
	var C5, X, dQ, dR, bH, gp, H, C6, tg, lK, th, ti, gq, gr, tj, gs int32
	var gt, C7, tk, Y, y, L, tl, bI, gu, tm, gv, gw, bJ, C8, lL, tn int32
	var to, gx, gy, tp, dS, dT, C9, tq, tr, ts, tt, tu, tv, bK, ai, bb int32
	var bL, dU, bM, tw, tx, ty, tz, tA, gz, gA, tB, dV, dW, cs, dX, ct int32
	var cu, dY, dZ, lM, tC, bN, cv, gB, Da, lN, lO, gC, gD, tD, bc, cw int32
	var Db, tE, tF, tG, Dc, tH, tI, tJ, tK, tL, tM, tN, gE, gF, tO, gG int32
	var gH, gI, gJ, gK, aD, bd, be, aE, Dd, R, aF, De, Df, Dg, Dh, Di int32
	var lP, Dj, Dk, tP, lQ, gL, tQ, gM, tR, lR, lS, Dl, Dm, d0, Dn, Do int32
	var lT, Dp, tS, Dq, tT, tU, tV, tW, tX, d1, Dr, Ds, tY, tZ, gN, gO int32
	var lU, t0, gP, t1, lV, lW, t2, t3, t4, lX, bO, bf, Dt, gQ, Du, t5 int32
	var t6, Dv, Dw, Dx, Dy, Dz, DA, t7, DB, DC, t8, t9, ua, gR, lY, DD int32
	var DE, DF, lZ, gS, gT, DG, DH, ub, DI, uc, ud, ue, uf, DJ, ug, d2 int32
	var d3, DK, DL, uh, ui, gU, gV, DM, Z, aG, DN, DO, uj, DP, uk, ul int32
	var um, un, DQ, DR, uo, l1, gW, up, gX, uq, l2, l3, DS, l4, cx, DT int32
	var DU, ur, DV, us, gY, ut, uu, uv, DW, DX, DY, uw, ux, uy, uz, DZ int32
	var gZ, cy, aa, D0, l5, D1, D2, uA, uB, uC, uD, D3, D4, uE, l6, g0 int32
	var uF, g1, uG, g2, g3, g4, bP, D5, D6, l7, D7, D8, uH, l8, g5, uI int32
	var g6, uJ, g7, g8, uK, cz, D9, Ea, l9, Eb, Ec, uL, ma, g9, uM, ha int32
	var uN, mb, mc, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, uO, Em, En, Eo int32
	var hb, aj, bg, l, Ep, Eq, md, Er, Es, uP, S, me, I, q, cA, hc int32
	var Et, mf, mg, mh, Eu, ak, hd, bh, aH, uQ, uR, d4, al, d5, uS, uT int32
	var d6, N, uU, bi, aI, uV, uW, d7, mi, d8, uX, he, hf, uY, uZ, mj int32
	var u0, hg, d9, ea, u1, ar, u2, am, an, bQ, u3, bj, aJ, u4, u5, eb int32
	var u6, u7, cB, u8, cC, O, u9, bk, aK, va, vb, ec, ed, vc, hh, hi int32
	var vd, ve, mk, vf, cD, cE, cF, vg, hj, ee, bR, bS, hk, hl, aL, hm int32
	var aM, vh, ef, ab, ml, mm, aN, mn, vi, hn, vj, ho, vk, hp, vl, hq int32
	var hr, vm, vn, vo, vp, vq, mo, hs, vr, ht, vs, hu, hv, vt, vu, vv int32
	var vw, Ev, hw, vx, hx, hy, vy, Ew, vz, hz, vA, cG, eg, hA, hB, hC int32
	var hD, hE, vB, hF, vC, hG, mp, Ex, vD, mq, hH, vE, cH, eh, hI, hJ int32
	var hK, hL, hM, vF, hN, vG, hO, mr, Ey, vH, ms, hP, vI, mt, vJ, cI int32
	var ei, hQ, hR, hS, hT, vK, hU, vL, hV, hW, vM, vN, vO, vP, vQ, vR int32
	var ac, aO, as, at, aP, aQ, aR, vS, vT, vU, Ez, EA, mu, mv, vV, vW int32
	var vX, mw, ej, hX, cJ, vY, vZ, bl, aS, ek, v0, mx, EB, EC, v1, my int32
	var ED, EE, EF, hY, EG, EH, hZ, mz, mA, mB, EI, EJ, mC, cK, mD, v2 int32
	var v3, v4, EK, mE, cL, v5, v6, h0, EL, v7, EM, v8, mF, mG, mH, mI int32
	var v9, wa, wb, wc, wd, mJ, h1, we, wf, EN, wg, EO, wh, mK, mL, wi int32
	var mM, mN, wj, wk, wl, wm, EP, EQ, ER, bm, mO, ES, wn, wo, ET, mP int32
	var EU, EV, EW, EX, wp, wq, wr, ws, wt, mQ, mR, mS, h2, h3, wu, EY int32
	var bn, bT, bU, EZ, E0, wv, ww, wx, wy, mT, mU, mV, wz, h4, E1, E2 int32
	var h5, mW, mX, mY, E3, E4, mZ, z, E5, E6, wA, E7, wB, wC, el, E8 int32
	var E9, Fa, m0, wD, wE, wF, m1, m2, wG, wH, Fb, wI, Fc, Fd, em, h6 int32
	var Fe, Ff, wJ, m3, Fg, Fh, Fi, wK, m4, h7, wL, h8, wM, m5, m6, Fj int32
	var Fk, Fl, Fm, Fn, en, h9, Fo, Fp, wN, m7, Fq, Fr, wO, m8, ia, wP int32
	var ib, wQ, m9, na, Fs, Ft, Fu, eo, ic, Fv, Fw, Fx, nb, Fy, Fz, wR int32
	var nc, id, wS, ie, wT, nd, ne, FA, FB, FC, FD, wU, FE, FF, FG, ep int32
	var ig, FH, FI, FJ, nf, FK, FL, wV, ng, ih, wW, ii, wX, nh, ni, FM int32
	var eq, nj, ij, ik, FN, wY, FO, wZ, il, im, w0, w1, in, io, FP, FQ int32
	var FR, w2, FS, FT, FU, nk, FV, FW, FX, FY, FZ, w3, F0, F1, w4, w5 int32
	var w6, F2, F3, cM, F4, w7, F5, F6, nl, w8, w9, nm, xa, F7, F8, d int32
	var A, t, i, u, v, er, ip, F9, Ga, Gb, xb, nn, Gc, Gd, xc, no int32
	var iq, xd, ir, xe, is, np, Ge, xf, es, it, Gf, Gg, Gh, xg, nq, Gi int32
	var Gj, xh, nr, iu, xi, iv, xj, iw, ns, Gk, xk, cN, et, Gl, Gm, Gn int32
	var xl, nt, Go, Gp, xm, nu, ix, xn, iy, xo, iz, nv, Gq, xp, iA, cO int32
	var xq, nw, xr, xs, C, o, nx, eu, Gr, xt, xu, ny, cP, cQ, Gs, Gt int32
	var xv, xw, cR, cS, iB, xx, xy, nz, Gu, Gv, Gw, Gx, xz, xA, xB, xC int32
	var Gy, Gz, xD, nA, iC, xE, iD, xF, nB, nC, xG, GA, GB, aT, E, ao int32
	var iE, bo, xH, nD, nE, GC, xI, bV, nF, xJ, xK, ev, ew, xL, ex, ey int32
	var iF, nG, xM, xN, xO, iG, nH, xP, xQ, ez, eA, xR, eB, eC, iH, nI int32
	var xS, xT, xU, xV, iI, T, iJ, GD, nJ, xW, iK, iL, xX, nK, nL, iM int32
	var xY, bW, xZ, cT, iN, GE, nM, nN, iO, nO, x0, x1, x2, nP, cU, x3 int32
	var GF, eD, x4, eE, eF, x5, cV, cW, x6, eG, eH, x7, bX, cX, x8, x9 int32
	var ya, iP, iQ, cY, yb, yc, iR, iS, yd, nQ, nR, GG, GH, iT, iU, ye int32
	var nS, nT, GI, cZ, iV, yf, yg, yh, yi, yj, yk, GJ, nU, GK, nV, GL int32
	var yl, ym, yn, yo, yp, iW, iX, yq, nW, nX, yr, GM, GN, GO, eI, GP int32
	var GQ, c0, eJ, GR, GS, GT, GU, GV, GW, GX, GY, GZ, G1, G2, ys, nY int32
	var G3, G4, yt, nZ, iY, yu, iZ, yv, i0, n0, G5, yw, i1, G6, eK, i2 int32
	var G7, G8, G9, yx, n1, Ha, Hb, yy, n2, i3, yz, i4, yA, i5, n3, Hc int32
	var yB, F, Hd, He, Hf, Hg, Hh, i6, Hi, Hj, Hk, yC, yD, yE, Hl, Hm int32
	var j int32
	var yF, yG, yH, n4, Hn, yI, yJ int64
	_, _, _, _, _, _, _, _, _ = zK, Ax, Ca, Ct, CK, CV, Da, Et, GE
	i7 = 0
	yF = 0
	i8 = m.G0
	U = i8 + -64
	m.G0 = U
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = yF
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i7
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(U))) = i7
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = yF
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint8)(unsafe.Add(a, uint32(U)+12)) = uint8(yK)
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = yM
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = i8 + -16
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = 4294967296
	b = l0
	f = i8 + -60
	e = U
	g = U
	p = l0 + 48
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch n5 - 36 {
	case 0:
		goto cO
	case 1, 2, 3, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto R
	case 4:
		goto cP
	case 5:
		goto cQ
	case 6, 7, 27:
		goto cR
	case 10:
		goto cS
	case 55:
		goto cT
	case 56:
		goto cU
	case 57, 89:
		goto aF
	case 58:
		goto cV
	case 87:
		goto cW
	case 88:
		goto cX
	default:
	}
	if n5 != 2097152 {
		goto R
	}
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if yN != 0 {
		j = e
		goto a
	}
	yO = *(*int32)(unsafe.Add(a, uint32(g)))
	if yO == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(n6)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	yP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(yP)
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = yQ - n6
	j = e
a:
	m.G0 = j - -64
	m.StepsLeft = c
	return
c:
	switch A - 42 {
	case 0:
		goto cZ
	case 1:
		goto c0
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		b = d
		f = t
		e = i
		g = u
		p = v
		goto b
	case 21:
		goto c1
	default:
	}
	if A != 123 {
		b = d
		f = t
		e = i
		g = u
		p = v
		goto b
	}
	iA = m.G0
	cO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	xq = -1
	nw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 65535 < uint32(nw) {
		goto c2
	}
	xr = xq
c3:
	if nw == 2097152 {
		goto c4
	}
	xs = xr
c5:
	C = cO + xs
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cO < o {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	nz = 2097152
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C
	Gu = base.B2i32(C < o)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Gu)
	if C < o {
		goto c9
	}
S:
	GK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(GK)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o + 1
m:
	yr = 0
da:
	if yr == 0 {
		goto db
	}
	GM = *(*int32)(unsafe.Add(a, uint32(i)+56))
	GN = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if GM < GN {
		goto dc
	}
	GO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eI = GO
T:
	if eI != 63 {
		i1 = eI
		goto aG
	}
	GP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	GQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c0 = GP
	eJ = GQ
dd:
	if eJ <= c0 {
		goto de
	}
	GR = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(GR) <= uint32(i) {
		goto df
	}
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if GS == 0 {
		goto dg
	}
	F = 63
d:
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Hd != 1 {
		goto aH
	}
	He = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if He&144 == 0 {
		goto dh
	}
di:
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if Hg != 0 {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	Hh = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Hh)
	i6 = F
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Hi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Hi)
	Hj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Hk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Hk
	yC = -1
	if 65535 < uint32(i6) {
		goto dj
	}
	yD = yC
dk:
	if i6 == 2097152 {
		goto dl
	}
	yE = yD
dm:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Hj + yE
	j = i
	goto a
aJ:
	F7 = 0
	*(*uint8)(unsafe.Add(a, uint32(nm)+4)) = uint8(F7)
	F8 = *(*int32)(unsafe.Add(a, uint32(nl)+36))
	d = nl
	A = F8
	t = w8
	i = w9
	u = nm
	v = xa
	goto c
aK:
	F3 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+12))))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(F4)
	w7 = cM + 4
	if ob&-2 != 2 {
		nl = b
		w8 = w7
		w9 = e
		nm = cM
		xa = p
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = F3
	F5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+4)) = uint8(F5)
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = F6
	t = w7
	i = e
	u = cM
	v = p
	goto c
n:
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if F2 != 0 {
		j = e
		goto a
	}
	goto aK
U:
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if FX != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23
	FY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(FY)
	FZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(FZ)
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F1
	w4 = -1
	if 65535 < uint32(w3) {
		goto dn
	}
	w5 = w4
do:
	if w3 == 2097152 {
		goto dp
	}
	w6 = w5
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F0 + w6
	goto n
dr:
	FW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = FW + 1
	goto aK
aL:
	nk = *(*int32)(unsafe.Add(a, uint32(g)))
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(nk+12))))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(FV)
	nl = b
	w8 = nk + 4
	w9 = e
	nm = nk
	xa = p
	goto aJ
cX:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ep < ig {
		goto ds
	}
	FM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(FM)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ig + 1
V:
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	nj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if eq != nj {
		goto dt
	}
aM:
	FU = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(FU)
	goto b
cR:
	FD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if FD != 0 {
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 11
	wU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(wU)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	FE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(FE)
	FF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = FF - wU
	j = e
	goto a
cV:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if eo < ic {
		goto du
	}
	FA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(FA)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ic + 1
W:
	FB = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(FB)
	FC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(FC)
	goto b
cO:
	en = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if en < h9 {
		goto dv
	}
	Ft = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ft)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h9 + 1
dw:
	Fu = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Fu)
	goto b
cS:
	em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if em < h6 {
		goto dx
	}
	Fl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Fl)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h6 + 1
dy:
	Fm = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Fm)
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = Fn
	t = f
	i = e
	u = g
	v = p
	goto c
X:
	wz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(wz)))
	E1 = *(*int32)(unsafe.Add(a, uint32(h4)+32))
	if uint32(E1) <= 55 {
		goto dz
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	if h5 == 0 {
		goto aN
	}
	mW = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	mX = (0-mW)&7 + mW
	mY = mX + 56
	E3 = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	if base.B2i32(uint32(E3) < uint32(mY))|base.B2i32(uint32(mY) < uint32(mW)) != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h5)+4)) = mY
	if mX != 0 {
		z = mX
		goto dA
	}
aN:
	m.StepsLeft = c - 1
	E4 = Fn2611(m, h4, 56)
	a = m.M
	c = m.StepsLeft
	mZ = E4
dB:
	if mZ == 0 {
		goto dC
	}
	z = mZ
dA:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+60))))
	E6 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = mV
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = E6
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = mU
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = mT
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(E5)
	wA = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = wA
	*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(wA)
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	E7 = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = E7
	wB = z + 48
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = wB
	if g != 0 {
		goto dD
	}
dE:
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Fc != 0 {
		j = e
		goto a
	}
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(z+12))))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(Fd)
	f = z + 4
	g = z
	goto b
dF:
	wy = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = wu + wy
	mT = wy
	mU = hb
	mV = 0
	goto X
h:
	EZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(EZ)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	E0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(E0)
	wv = -1
	if 65535 < uint32(bn) {
		goto dG
	}
	ww = wv
dH:
	if bn == 2097152 {
		goto dI
	}
	wx = ww
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = wx + bT
	j = e
	goto a
w:
	wu = *(*int32)(unsafe.Add(a, uint32(p)))
	if wu < 32767 {
		goto dF
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if EY != 0 {
		j = e
		goto a
	}
	bn = h2
	bT = h3
	bU = 21
	goto h
Y:
	bn = mR
	bT = mQ
	bU = mS
	goto h
aO:
	mQ = ws
	mR = wt
	mS = 16
	goto Y
aP:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mx == 0 {
		j = e
		goto a
	}
	EB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if EB == 0 {
		mP = v0
		goto aQ
	}
	EC = *(*int32)(unsafe.Add(a, uint32(mx)+8))
	if EC <= 0 {
		j = e
		goto a
	}
	v1 = mx
	my = 0
dK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ED = *(*int32)(unsafe.Add(a, uint32(v1)))
	EE = *(*int32)(unsafe.Add(a, uint32(ED+my<<2)))
	EF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(EF)))
	EG = *(*int32)(unsafe.Add(a, uint32(hY)+32))
	if uint32(EG) <= 27 {
		goto dL
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	if hZ == 0 {
		goto aR
	}
	mz = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	mA = (0-mz)&7 + mz
	mB = mA + 28
	EI = *(*int32)(unsafe.Add(a, uint32(hZ)+8))
	if base.B2i32(uint32(EI) < uint32(mB))|base.B2i32(uint32(mB) < uint32(mz)) != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = mB
	if mA != 0 {
		cK = mA
		goto dM
	}
aR:
	m.StepsLeft = c - 1
	EJ = Fn2611(m, hY, 28)
	a = m.M
	c = m.StepsLeft
	mC = EJ
dN:
	if mC == 0 {
		goto dO
	}
	cK = mC
dM:
	n4 = 0
	*(*int64)(unsafe.Add(a, uint32(cK)+4)) = n4
	*(*int32)(unsafe.Add(a, uint32(cK))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(cK)+12)) = n4
	*(*int64)(unsafe.Add(a, uint32(cK)+17)) = n4
	mD = *(*int32)(unsafe.Add(a, uint32(EE)+16))
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = mD
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+4))
	if v3 == 0 {
		goto x
	}
	v4 = 4
	EK = *(*int32)(unsafe.Add(a, uint32(mD+v4)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	cL = (EK - mE) >> 1
	v5 = v2 + v4
	v6 = v5
	h0 = v3
dP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	EL = *(*int32)(unsafe.Add(a, uint32(h0)+16))
	v7 = *(*int32)(unsafe.Add(a, uint32(EL+20)))
	EM = *(*int32)(unsafe.Add(a, uint32(v7+4)))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	mF = (EM - v8) >> 1
	if cL < mF {
		goto dQ
	}
	mG = mF
dR:
	if 0 < mG {
		goto dS
	}
dT:
	mJ = base.B2i32(mF < cL)
dU:
	if mJ != 0 {
		goto dV
	}
	h1 = h0
dW:
	if mJ != 0 {
		goto dX
	}
	we = 0
dY:
	wf = *(*int32)(unsafe.Add(a, uint32(h0+we)))
	if wf != 0 {
		v6 = h1
		h0 = wf
		goto dP
	}
	if h1 == v5 {
		goto x
	}
	EN = *(*int32)(unsafe.Add(a, uint32(h1)+16))
	wg = *(*int32)(unsafe.Add(a, uint32(EN+20)))
	EO = *(*int32)(unsafe.Add(a, uint32(wg+4)))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	mK = (EO - wh) >> 1
	if mK < cL {
		goto dZ
	}
	mL = cL
d0:
	if 0 < mL {
		goto d1
	}
d2:
	if cL < mK {
		goto x
	}
d3:
	wn = my + 1
	wo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ET = *(*int32)(unsafe.Add(a, uint32(wo)+8))
	if wn < ET {
		v1 = wo
		my = wn
		goto dK
	}
	j = e
	goto a
cP:
	hb = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aj)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bg < l {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	mh = l + 1
d5:
	Eu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Eu)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mh
	h2 = 2097152
	h3 = mh
	goto w
cT:
	m.StepsLeft = c - 1
	Fn4265(m, e+60, b)
	a = m.M
	c = m.StepsLeft
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Em != 0 {
		j = e
		goto a
	}
	En = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(En)
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = Eo
	t = f
	i = e
	u = g
	v = p
	goto c
aS:
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Ek != 0 {
		j = e
		goto a
	}
	El = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(El)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	uO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(uO)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h - uO
	j = e
	goto a
y:
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = Ej
	t = f
	i = e
	u = g
	v = p
	goto c
cU:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	AX = base.B2i32(k <= h)
	if k <= h {
		a2 = 2097152
		goto z
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qR = 1
	do = int32(*(*uint16)(unsafe.Add(a, uint32(qQ+h<<(uint(qR)%32)))))
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	qS = 0
	if (AY|base.B2i32(AZ&144 != qS))&qR == qS {
		a2 = do
		goto z
	}
	qT = h + 1
	if base.B2i32(do&64512 != 55296)|base.B2i32(k <= qT) != 0 {
		a2 = do
		goto z
	}
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(qQ+qT<<1))))
	if qU&64512 != 56320 {
		a2 = do
		goto z
	}
	a2 = do<<10 + qU - 56613888
z:
	A0 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if A0 != 1 {
		goto aT
	}
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if A1&144 == 0 {
		goto d6
	}
d7:
	switch a2 - 48 {
	case 0:
		Z = k
		aG = h
		goto A
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aU
	case 10, 11, 12, 13, 14, 15, 16, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 36, 37, 38, 40, 41, 43, 44, 45, 46, 47, 48, 49, 51, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 65, 66, 68, 69, 70, 72, 73:
		goto B
	case 17:
		goto d8
	case 18:
		goto aV
	case 20, 35, 39, 52, 67, 71:
		goto aW
	case 32, 64:
		goto aX
	case 42, 74:
		goto aY
	case 50:
		goto aZ
	case 59:
		goto a0
	default:
	}
	if a2 == 2097152 {
		goto aS
	}
B:
	m.StepsLeft = c - 1
	CV = Fn4263(m, b, 1)
	a = m.M
	c = m.StepsLeft
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if CW != 0 {
		j = e
		goto a
	}
	CX = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(CX)
	CY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = CY
	t = f
	i = e
	u = g
	v = p
	goto c
R:
	AR = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(AR)
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dn < fv {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	qP = fv + 1
ea:
	AW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AW)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qP
	goto b
aF:
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if AK&144 == 0 {
		goto eb
	}
ec:
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if AM != 0 {
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	AN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(AN)
	AO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AO)
	qD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	AP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AQ
	qE = -1
	if 65535 < uint32(qD) {
		goto ed
	}
	qF = qE
ee:
	if qD == 2097152 {
		goto ef
	}
	qG = qF
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = AP + qG
	j = e
	goto a
cW:
	pw = e + 60
	e7 = m.G0
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	px = -1
	ko = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 65535 < uint32(ko) {
		goto eh
	}
	py = px
ei:
	if ko == 2097152 {
		goto ej
	}
	pz = py
ek:
	B = b5 + pz
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b5 < n {
		goto el
	}
em:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	kr = 2097152
en:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	An = base.B2i32(B < n)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(An)
	if B < n {
		goto eo
	}
Z:
	AD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AD)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 1
o:
	qy = 0
ep:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if AF != 0 {
		j = e
		goto a
	}
	if qy == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 11
	AG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(AG)
	AH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AH)
	qz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	AI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AJ
	qA = -1
	if 65535 < uint32(qz) {
		goto eq
	}
	qB = qA
er:
	if qz == 2097152 {
		goto es
	}
	qC = qB
et:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = AI + qC
	j = e
	goto a
cQ:
	yS = *(*int32)(unsafe.Add(a, uint32(g)))
	if yS == 0 {
		goto eu
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c1 < eL {
		goto ev
	}
	y2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(y2)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL + 1
aa:
	ob = *(*int32)(unsafe.Add(a, uint32(g+16)))
	switch ob - 1 {
	case 0:
		goto ew
	default:
		goto dr
	case 3:
		goto aL
	}
cY:
	v0 = 2097152
	goto aP
eu:
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if yT != 0 {
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(n7)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	yU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(yU)
	yV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = yV - n7
	j = e
	goto a
ev:
	yX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(yX) {
		goto ex
	}
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	n8 = 0
	ja = 1
	eM = c1 + ja
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(n9+c1<<(uint(ja)%32)))))
	if base.B2i32((y0|base.B2i32(y1&144 != n8))&ja == n8)|base.B2i32(eL <= eM)|base.B2i32(eN&64512 != 55296) != 0 {
		jb = eN
		jc = eM
		goto a1
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(n9+eM<<1))))
	if oa&64512 != 56320 {
		jb = eN
		jc = eM
		goto a1
	}
	jb = eN<<10 + oa - 56613888
	jc = c1 + 2
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jb
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jc
	goto aa
ex:
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if yY != 0 {
		goto aa
	}
	yZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(yZ)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	i9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i9
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(i9)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c1 - i9
	goto aa
ew:
	bY = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if bY == 0 {
		goto aL
	}
	jd = *(*int32)(unsafe.Add(a, uint32(g+24)))
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if y3 != 0 {
		goto ey
	}
	oc = 48
ez:
	je = *(*int32)(unsafe.Add(a, uint32(b+oc)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = je
	od = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if od == 0 {
		goto eA
	}
	c2 = od
eB:
	og = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if og < je {
		goto eC
	}
	on = c2
eD:
	zj = *(*int32)(unsafe.Add(a, uint32(on)))
	jt = *(*int32)(unsafe.Add(a, uint32(zj+jd<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(jt)+20)) = bY
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		goto eE
	}
	oq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if oq == 0 {
		J = au
		goto p
	}
	or = 4
	zo = *(*int32)(unsafe.Add(a, uint32(bY+or)))
	jy = *(*int32)(unsafe.Add(a, uint32(bY)))
	b1 = (zo - jy) >> 1
	os = au + or
	ot = os
	eV = oq
eF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zp = *(*int32)(unsafe.Add(a, uint32(eV)+16))
	ou = *(*int32)(unsafe.Add(a, uint32(zp+20)))
	zq = *(*int32)(unsafe.Add(a, uint32(ou+4)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	jz = (zq - ov) >> 1
	if b1 < jz {
		goto eG
	}
	jA = jz
eH:
	if 0 < jA {
		goto eI
	}
eJ:
	jD = base.B2i32(jz < b1)
eK:
	if jD != 0 {
		goto eL
	}
	c3 = eV
eM:
	if jD != 0 {
		goto eN
	}
	oB = 0
eO:
	oC = *(*int32)(unsafe.Add(a, uint32(eV+oB)))
	if oC != 0 {
		ot = c3
		eV = oC
		goto eF
	}
	if os == c3 {
		J = au
		goto p
	}
	zr = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	oD = *(*int32)(unsafe.Add(a, uint32(zr+20)))
	zs = *(*int32)(unsafe.Add(a, uint32(oD+4)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	jE = (zs - oE) >> 1
	if jE < b1 {
		goto eP
	}
	jF = b1
eQ:
	if 0 < jF {
		goto eR
	}
eS:
	if jE <= b1 {
		goto a2
	}
	J = au
p:
	oR = *(*int32)(unsafe.Add(a, uint32(g)))
	if oR != 0 {
		goto eT
	}
eU:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = oZ
	eW = *(*int32)(unsafe.Add(a, uint32(oZ)))
	zw = *(*int32)(unsafe.Add(a, uint32(eW)+32))
	if uint32(zw) <= 11 {
		goto eV
	}
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if eX == 0 {
		goto a3
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	jV = (0-jU)&7 + jU
	jW = jV + 12
	zy = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if base.B2i32(uint32(zy) < uint32(jW))|base.B2i32(uint32(jW) < uint32(jU)) != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = jW
	if jV != 0 {
		b2 = jV
		goto eW
	}
a3:
	m.StepsLeft = c - 1
	zz = Fn2611(m, eW, 12)
	a = m.M
	c = m.StepsLeft
	jX = zz
eX:
	if jX == 0 {
		goto eY
	}
	b2 = jX
eW:
	zA = *(*int32)(unsafe.Add(a, uint32(e+56)))
	jY = *(*int32)(unsafe.Add(a, uint32(e+60)))
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = jZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = jY
	*(*int32)(unsafe.Add(a, uint32(b2))) = jZ
	if jZ < jY {
		goto eZ
	}
	o0 = 0
e0:
	*(*int32)(unsafe.Add(a, uint32(b2))) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if o1 != 0 {
		goto e1
	}
	o2 = J + 4
	eZ = o2
	j6 = o2
a4:
	zL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(zL)))
	zM = *(*int32)(unsafe.Add(a, uint32(e0)+32))
	if uint32(zM) <= 23 {
		goto e2
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	if e1 == 0 {
		goto a5
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	j8 = (0-j7)&7 + j7
	j9 = j8 + 24
	zO = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	if base.B2i32(uint32(zO) < uint32(j9))|base.B2i32(uint32(j9) < uint32(j7)) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = j9
	if j8 != 0 {
		aW = j8
		goto e3
	}
a5:
	m.StepsLeft = c - 1
	zP = Fn2611(m, e0, 24)
	a = m.M
	c = m.StepsLeft
	ka = zP
e4:
	if ka == 0 {
		goto e5
	}
	aW = ka
e3:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = b2
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = jt
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = j6
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	*(*int32)(unsafe.Add(a, uint32(eZ))) = aW
	zQ = *(*int32)(unsafe.Add(a, uint32(J)))
	pn = *(*int32)(unsafe.Add(a, uint32(zQ)))
	if pn != 0 {
		goto e6
	}
	c6 = aW
e7:
	e2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	zS = base.B2i32(e2 == c6)
	*(*uint8)(unsafe.Add(a, uint32(c6)+12)) = uint8(zS)
	if e2 == c6 {
		goto C
	}
	e3 = c6
e8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if zT != 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e4 == w {
		goto e9
	}
	if e4 == 0 {
		goto a6
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+12)))
	if z2 != 0 {
		goto a6
	}
	pp = e4
fa:
	pq = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(pq)
	*(*uint8)(unsafe.Add(a, uint32(ap)+12)) = uint8(base.B2i32(e2 == ap))
	*(*uint8)(unsafe.Add(a, uint32(pp)+12)) = uint8(pq)
	if ap != e2 {
		e3 = ap
		goto e8
	}
C:
	z9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = z9 + 1
	kg = aW
a7:
	aq = *(*int32)(unsafe.Add(a, uint32(kg)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if kh < ps {
		goto fb
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pt = 1
	pu = ps<<(uint(pt)%32) | pt
	m.StepsLeft = c - 1
	ki = Fn11164(m, Ab, pu, 2, 1073741823)
	a = m.M
	c = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 0 < kj {
		goto fc
	}
	kk = kj
fd:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = pu
	*(*int32)(unsafe.Add(a, uint32(aq))) = ki
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = kk + 1
	*(*int32)(unsafe.Add(a, uint32(ki+kk<<2))) = jd
	goto n
ey:
	oc = 52
	goto ez
eA:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = oe
	eO = *(*int32)(unsafe.Add(a, uint32(oe)))
	y4 = *(*int32)(unsafe.Add(a, uint32(eO)+32))
	if uint32(y4) <= 11 {
		goto fe
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if eP == 0 {
		goto a8
	}
	jf = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	jg = (0-jf)&7 + jf
	jh = jg + 12
	y6 = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if base.B2i32(uint32(y6) < uint32(jh))|base.B2i32(uint32(jh) < uint32(jf)) != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = jh
	if jg != 0 {
		bp = jg
		goto ff
	}
a8:
	m.StepsLeft = c - 1
	y7 = Fn2611(m, eO, 12)
	a = m.M
	c = m.StepsLeft
	ji = y7
fg:
	if ji == 0 {
		goto fh
	}
	bp = ji
ff:
	y8 = *(*int32)(unsafe.Add(a, uint32(e+56)))
	jj = *(*int32)(unsafe.Add(a, uint32(e+60)))
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = jk
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = jj
	*(*int32)(unsafe.Add(a, uint32(bp))) = jk
	if jk < jj {
		goto fi
	}
	of = 0
fj:
	*(*int32)(unsafe.Add(a, uint32(bp))) = of
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	c2 = bp
	goto eB
fh:
	m.StepsLeft = c - 1
	Fn6691(m, 8402548)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	m.StepsLeft = c - 1
	y5 = Fn2612(m, eO, 12)
	a = m.M
	c = m.StepsLeft
	ji = y5
	goto fg
fi:
	m.StepsLeft = c - 1
	y9 = Fn3989(m, y8, jj)
	a = m.M
	c = m.StepsLeft
	of = y9
	goto fj
fk:
	Ai = m.G0
	a0 = Ai - 1056
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 8402548
	kn = a0 + 32
	m.StepsLeft = c - 1
	Fn3720(m, kn, 8452071, a0+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(a0))) = kn
	Aj = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	Fn973(m, Aj, 8631474, a0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = kn
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	bZ = c2
	oh = og
	b0 = c2 + 8
fl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	za = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(za)))
	zb = *(*int32)(unsafe.Add(a, uint32(eQ)+32))
	if uint32(zb) <= 27 {
		goto fm
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if eR == 0 {
		goto a9
	}
	jl = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	jm = (0-jl)&7 + jl
	jn = jm + 28
	zd = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	if base.B2i32(uint32(zd) < uint32(jn))|base.B2i32(uint32(jn) < uint32(jl)) != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = jn
	if jm != 0 {
		aU = jm
		goto fn
	}
a9:
	m.StepsLeft = c - 1
	ze = Fn2611(m, eQ, 28)
	a = m.M
	c = m.StepsLeft
	jo = ze
fo:
	if jo == 0 {
		goto fk
	}
	aU = jo
fn:
	yG = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+12)) = yG
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = oh + 1
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(aU)+17)) = yG
	jp = *(*int32)(unsafe.Add(a, uint32(b0)))
	oi = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if jp < oi {
		goto fp
	}
	zg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oj = 1
	ok = oi<<(uint(oj)%32) | oj
	m.StepsLeft = c - 1
	jq = Fn11164(m, zg, ok, 2, 1073741823)
	a = m.M
	c = m.StepsLeft
	jr = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 0 < jr {
		goto fq
	}
	js = jr
fr:
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ok
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jq
	*(*int32)(unsafe.Add(a, uint32(b0))) = js + 1
	*(*int32)(unsafe.Add(a, uint32(jq+js<<2))) = aU
fs:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	om = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if om < je {
		bZ = eS
		oh = om
		b0 = eS + 8
		goto fl
	}
	on = eS
	goto eD
fm:
	m.StepsLeft = c - 1
	zc = Fn2612(m, eQ, 28)
	a = m.M
	c = m.StepsLeft
	jo = zc
	goto fo
fp:
	*(*int32)(unsafe.Add(a, uint32(b0))) = jp + 1
	zf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(zf+jp<<2))) = aU
	goto fs
fq:
	ol = jr << 2
	if ol != 0 {
		goto ft
	}
fu:
	zi = *(*int32)(unsafe.Add(a, uint32(b0)))
	js = zi
	goto fr
ft:
	zh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	base.MemoryCopy(m, jq, zh, ol)
	goto fu
fv:
	Ag = m.G0
	aZ = Ag - 1056
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 8402548
	km = aZ + 32
	m.StepsLeft = c - 1
	Fn3720(m, km, 8452071, aZ+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aZ))) = km
	Ah = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	Fn973(m, Ah, 8631474, aZ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = km
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(oo)))
	zk = *(*int32)(unsafe.Add(a, uint32(eT)+32))
	if uint32(zk) <= 15 {
		goto fw
	}
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if eU == 0 {
		goto ba
	}
	ju = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	jv = (0-ju)&7 + ju
	jw = jv + 16
	zm = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if base.B2i32(uint32(zm) < uint32(jw))|base.B2i32(uint32(jw) < uint32(ju)) != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = jw
	if jv != 0 {
		aV = jv
		goto fx
	}
ba:
	m.StepsLeft = c - 1
	zn = Fn2611(m, eT, 16)
	a = m.M
	c = m.StepsLeft
	jx = zn
fy:
	if jx == 0 {
		goto fv
	}
	aV = jx
fx:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = op
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = oo
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = op
	*(*int32)(unsafe.Add(a, uint32(aV))) = aV + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	J = aV
	goto p
fw:
	m.StepsLeft = c - 1
	zl = Fn2612(m, eT, 16)
	a = m.M
	c = m.StepsLeft
	jx = zl
	goto fy
fz:
	jD = base.B2i32(uint32(ox) < uint32(oy))
	goto eK
eG:
	jA = b1
	goto eH
eI:
	jB = jy
	jC = ov
	ow = jA
fA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(jC))))
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(jB))))
	if ox != oy {
		goto fz
	}
	oz = 2
	oA = ow - 1
	if oA != 0 {
		jB = jB + oz
		jC = jC + oz
		ow = oA
		goto fA
	}
	goto eJ
eL:
	c3 = ot
	goto eM
eN:
	oB = 4
	goto eO
a2:
	oK = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+8))
	if oL == 0 {
		J = au
		goto p
	}
	oM = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if oM == 0 {
		goto U
	}
	oN = *(*int32)(unsafe.Add(a, uint32(oK)))
	zt = *(*int32)(unsafe.Add(a, uint32(g)+36))
	jI = oN
fB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = oM<<3 - 8
	jL = zt
fC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yH = *(*int64)(unsafe.Add(a, uint32(jL)))
	oO = base.I32_wrap_i64(yH)
	if base.B2i32(oO <= jJ)&base.B2i32(jJ <= base.I32_wrap_i64(int64(uint64(yH)>>32))) == 0 {
		goto fD
	}
	oQ = jI + 4
	if oQ != oN+oL<<2 {
		jI = oQ
		goto fB
	}
	J = au
	goto p
fE:
	if uint32(oG) < uint32(oH) {
		J = au
		goto p
	}
	goto a2
eP:
	jF = jE
	goto eQ
eR:
	oF = jF
	jG = oE
	jH = jy
fF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(jH))))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(jG))))
	if oG != oH {
		goto fE
	}
	oI = 2
	oJ = oF - 1
	if oJ != 0 {
		oF = oJ
		jG = jG + oI
		jH = jH + oI
		goto fF
	}
	goto eS
fD:
	if jJ <= oO {
		goto U
	}
	oP = 8
	if jK != 0 {
		jK = jK - oP
		jL = jL + oP
		goto fC
	}
	goto U
e5:
	Ae = m.G0
	aY = Ae - 1056
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 8398187
	kl = aY + 32
	m.StepsLeft = c - 1
	Fn3720(m, kl, 8452071, aY+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aY))) = kl
	Af = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	Fn973(m, Af, 8631474, aY)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = kl
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	o7 = *(*int32)(unsafe.Add(a, uint32(jt)+20))
	zH = *(*int32)(unsafe.Add(a, uint32(o7+4)))
	j0 = *(*int32)(unsafe.Add(a, uint32(o7)))
	c4 = (zH - j0) >> 1
	ad = o1
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zI = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	o8 = *(*int32)(unsafe.Add(a, uint32(zI+20)))
	zJ = *(*int32)(unsafe.Add(a, uint32(o8+4)))
	j1 = *(*int32)(unsafe.Add(a, uint32(o8)))
	c5 = (zJ - j1) >> 1
	zK = base.B2i32(c5 < c4)
	if c5 < c4 {
		goto fG
	}
	eY = c4
fH:
	o9 = 0
	pa = base.B2i32(eY <= o9)
	if pa == o9 {
		goto fI
	}
fJ:
	if c4 < c5 {
		goto bc
	}
fK:
	if pa == 0 {
		goto fL
	}
fM:
	if c5 < c4 {
		goto bd
	}
	kg = ad
	goto a7
fN:
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if zC != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23
	zD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(zD)
	zE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(zE)
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	zF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zG
	o4 = -1
	if 65535 < uint32(o3) {
		goto fO
	}
	o5 = o4
fP:
	if o3 == 2097152 {
		goto fQ
	}
	o6 = o5
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = zF + o6
	goto n
eT:
	jM = oR
fS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM+28)))
	if jN == 0 {
		goto be
	}
	zu = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = zu - oS
	zv = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	oT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if jO != zv-oT {
		goto be
	}
	jP = 0
	if jO == jP {
		jT = jP
		goto bf
	}
	jQ = oS
	jR = oT
	oU = jO
fT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	if oV == oW {
		goto fU
	}
	jT = oV - oW
bf:
	if jT == 0 {
		goto fN
	}
be:
	oY = *(*int32)(unsafe.Add(a, uint32(jM)))
	if oY != 0 {
		jM = oY
		goto fS
	}
	goto eU
fU:
	jS = 1
	oX = oU - jS
	if oX != 0 {
		jQ = jQ + jS
		jR = jR + jS
		oU = oX
		goto fT
	}
	jT = jP
	goto bf
eY:
	m.StepsLeft = c - 1
	Fn6691(m, 8402548)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	m.StepsLeft = c - 1
	zx = Fn2612(m, eW, 12)
	a = m.M
	c = m.StepsLeft
	jX = zx
	goto eX
eZ:
	m.StepsLeft = c - 1
	zB = Fn3989(m, zA, jY)
	a = m.M
	c = m.StepsLeft
	o0 = zB
	goto e0
fO:
	o5 = -2
	goto fP
fQ:
	o6 = o4
	goto fR
fV:
	eZ = ad + 4
	j6 = ad
	goto a4
bc:
	pg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if pg != 0 {
		ad = pg
		goto bb
	}
	eZ = ad
	j6 = ad
	goto a4
fW:
	if uint32(pd) <= uint32(pc) {
		goto fK
	}
	goto bc
fG:
	eY = c5
	goto fH
fI:
	j2 = j1
	j3 = j0
	pb = eY
fX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(j3))))
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(j2))))
	if pc != pd {
		goto fW
	}
	pe = 2
	pf = pb - 1
	if pf != 0 {
		j2 = j2 + pe
		j3 = j3 + pe
		pb = pf
		goto fX
	}
	goto fJ
bd:
	pm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if pm != 0 {
		ad = pm
		goto bb
	}
	goto fV
fY:
	if uint32(pi) < uint32(pj) {
		goto bd
	}
	kg = ad
	goto a7
fL:
	j4 = j0
	j5 = j1
	ph = eY
fZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(j5))))
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(j4))))
	if pi != pj {
		goto fY
	}
	pk = 2
	pl = ph - 1
	if pl != 0 {
		j4 = j4 + pk
		j5 = j5 + pk
		ph = pl
		goto fZ
	}
	goto fM
e2:
	m.StepsLeft = c - 1
	zN = Fn2612(m, e0, 24)
	a = m.M
	c = m.StepsLeft
	ka = zN
	goto e4
e6:
	*(*int32)(unsafe.Add(a, uint32(J))) = pn
	zR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	c6 = zR
	goto e7
f0:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if aw != e3 {
		goto f1
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = ke
	if ke != 0 {
		goto f2
	}
	c8 = ap
f3:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = c8
	z4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if z4 == w {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = aw
f5:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aw
	z5 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	pr = aw
	ax = z5
f6:
	z6 = 1
	*(*uint8)(unsafe.Add(a, uint32(pr)+12)) = uint8(z6)
	z7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(z7)
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = kf
	if kf != 0 {
		goto f7
	}
f8:
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = e6
	z8 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if z8 == ax {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = b4
ga:
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = b4
	goto C
a6:
	goto f0
e9:
	kb = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if kb == 0 {
		goto gb
	}
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+12)))
	if zU == 0 {
		pp = kb
		goto fa
	}
gb:
	zV = *(*int32)(unsafe.Add(a, uint32(w)))
	if zV == e3 {
		goto gc
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = kc
	if kc != 0 {
		goto gd
	}
	c7 = ap
ge:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c7
	zX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if zX == w {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = aX
gg:
	*(*int32)(unsafe.Add(a, uint32(aX))) = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aX
	zY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	po = aX
	av = zY
gh:
	zZ = 1
	*(*uint8)(unsafe.Add(a, uint32(po)+12)) = uint8(zZ)
	z0 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(z0)
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	kd = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	*(*int32)(unsafe.Add(a, uint32(av))) = kd
	if kd != 0 {
		goto gi
	}
gj:
	e5 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = e5
	z1 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if z1 == av {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = b3
gl:
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = b3
	goto C
gc:
	po = w
	av = ap
	goto gh
gd:
	*(*int32)(unsafe.Add(a, uint32(kc)+8)) = w
	zW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c7 = zW
	goto ge
gf:
	*(*int32)(unsafe.Add(a, uint32(c7))) = aX
	goto gg
gi:
	*(*int32)(unsafe.Add(a, uint32(kd)+8)) = av
	goto gj
gk:
	*(*int32)(unsafe.Add(a, uint32(e5))) = b3
	goto gl
f1:
	pr = w
	ax = ap
	goto f6
f2:
	*(*int32)(unsafe.Add(a, uint32(ke)+8)) = w
	z3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c8 = z3
	goto f3
f4:
	*(*int32)(unsafe.Add(a, uint32(c8))) = aw
	goto f5
f7:
	*(*int32)(unsafe.Add(a, uint32(kf)+8)) = ax
	goto f8
f9:
	*(*int32)(unsafe.Add(a, uint32(e6))) = b4
	goto ga
fb:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = kh + 1
	Aa = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(Aa+kh<<2))) = jd
	goto n
fc:
	pv = kj << 2
	if pv != 0 {
		goto gm
	}
gn:
	Ad = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kk = Ad
	goto fd
gm:
	Ac = *(*int32)(unsafe.Add(a, uint32(aq)))
	base.MemoryCopy(m, ki, Ac, pv)
	goto gn
eh:
	py = -2
	goto ei
ej:
	pz = px
	goto ek
bg:
	qw = 1
	ft = B + qw
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(D+B<<(uint(qw)%32)))))
	if base.B2i32(ay&base.B2i32(ft < n) == 0)|base.B2i32(fu&64512 != 55296) != 0 {
		kO = fu
		kP = ft
		goto bh
	}
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(D+ft<<1))))
	if qx&64512 != 56320 {
		kO = fu
		kP = ft
		goto bh
	}
	kO = fu<<10 + qx - 56613888
	kP = B + 2
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kP
	goto o
bi:
	AE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AE)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	qs = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qs
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(qs)
	qt = -1
	if 65535 < uint32(kN) {
		goto gp
	}
	qu = qt
gq:
	if kN == 2097152 {
		goto gr
	}
	qv = qu
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qv + B
	goto o
gt:
	pN = 0
	At = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	ay = At | base.B2i32(Au&144 != pN)
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	fb = e8
	a1 = pE
	pO = pF
	kv = pN
	kw = ae
gu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Av = base.I32_div_u_s(-2147483601-fb, int32(10))
	if Av < kv {
		goto gv
	}
	if n <= a1 {
		kz = ae
		goto bj
	}
	if uint32(kp) <= uint32(e7) {
		goto gw
	}
	pU = 1
	if kw&pU != 0 {
		fe = fb
		kA = a1
		pZ = pU
		goto bk
	}
	pV = a1
gx:
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fd
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pV - fd
	kz = fd
bj:
	pW = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pW
	qq = pW
	qr = kz
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	AC = base.B2i32(B < n)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AC)
	if B < n {
		goto gz
	}
	goto Z
bl:
	pF = e8 - 48
	if uint32(pF) <= 9 {
		goto gt
	}
	kr = e8
	goto en
gA:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kq = 1
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(pB+b5<<(uint(kq)%32)))))
	b7 = b5 + kq
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	pC = 0
	if (Al|base.B2i32(Am&144 != pC))&kq == pC {
		b8 = b6
		b9 = b7
		goto D
	}
	if n <= b7 {
		b8 = b6
		b9 = b7
		goto D
	}
	if b6&64512 != 55296 {
		b8 = b6
		b9 = b7
		goto D
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(pB+b7<<1))))
	if pD&64512 != 56320 {
		b8 = b6
		b9 = b7
		goto D
	}
	b8 = b6<<10 + pD - 56613888
	b9 = b5 + 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b9
	e8 = b8
	pE = b9
	goto bl
el:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c9 = base.B2i32(uint32(kp) <= uint32(e7))
	if uint32(kp) <= uint32(e7) {
		goto gA
	}
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Ak != 0 {
		e8 = ko
		pE = b5
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	pA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pA
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(pA)
	goto em
eo:
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e7) < uint32(Ao) {
		goto gB
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	As = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	pK = 0
	ks = 1
	e9 = B + ks
	pL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(pL+B<<(uint(ks)%32)))))
	if base.B2i32((Ar|base.B2i32(As&144 != pK))&ks == pK)|base.B2i32(n <= e9)|base.B2i32(fa&64512 != 55296) != 0 {
		kt = e9
		ku = fa
		goto bm
	}
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL+e9<<1))))
	if pM&64512 != 56320 {
		kt = e9
		ku = fa
		goto bm
	}
	kt = B + 2
	ku = fa<<10 + pM - 56613888
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ku
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kt
	goto o
gB:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Ap != 0 {
		goto o
	}
	Aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Aq)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	pG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pG
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(pG)
	pH = -1
	if 65535 < uint32(kr) {
		goto gC
	}
	pI = pH
gD:
	if kr == 2097152 {
		goto gE
	}
	pJ = pI
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pJ + B
	goto o
gC:
	pI = -2
	goto gD
gE:
	pJ = pH
	goto gF
ab:
	qy = kM
	goto ep
gG:
	if ff != 44 {
		goto gH
	}
	if n <= P {
		fs = ae
		goto E
	}
	if c9 == 0 {
		goto gI
	}
	p5 = 1
	br = P + p5
	p6 = 0
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(D+P<<(uint(p5)%32)))))
	if base.B2i32(ay&base.B2i32(br < n) == p6)|base.B2i32(ca&64512 != 55296) == p6 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	if ca == 125 {
		goto gK
	}
	fl = ca
	kG = br
gL:
	p7 = 0
	p8 = fl - 48
	if 9 < uint32(p8) {
		fm = fl
		fn = p7
		cf = kG
		goto bn
	}
	p9 = fl
	kH = p7
	cb = kG
	qa = p8
gM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ay = base.I32_div_u_s(-2147483601-p9, int32(10))
	if Ay < kH {
		goto gN
	}
	if n <= cb {
		fs = ae
		goto E
	}
	qd = 1
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(D+cb<<(uint(qd)%32)))))
	dm = cb + qd
	if base.B2i32(dm < n)&ay == 0 {
		goto gO
	}
	if dl&64512 != 55296 {
		bs = dl
		ce = dm
		goto ac
	}
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(D+dm<<1))))
	if qe&64512 != 56320 {
		bs = dl
		ce = dm
		goto ac
	}
	bs = dl<<10 + qe - 56613888
	ce = cb + 2
ac:
	qf = 10
	qg = kH*qf + qa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	qh = bs - 48
	if uint32(qh) < uint32(qf) {
		p9 = bs
		kH = qg
		cb = ce
		qa = qh
		goto gM
	}
	fm = bs
	fn = qg
	cf = ce
bn:
	if fm == 125 {
		goto gP
	}
	qn = fm
	qo = ae
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	qp = base.B2i32(B < n)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(qp)
	if qp == 0 {
		goto Z
	}
	if c9 == 0 {
		goto gR
	}
	goto bg
bo:
	goto gG
bk:
	p0 = 10
	p1 = kv*p0 + pO
	p2 = fe - 48
	if uint32(p2) < uint32(p0) {
		fb = fe
		a1 = kA
		pO = p2
		kv = p1
		kw = pZ
		goto gu
	}
	ff = fe
	P = kA
	fg = p1
	goto bo
gw:
	pX = 1
	de = int32(*(*uint16)(unsafe.Add(a, uint32(D+a1<<(uint(pX)%32)))))
	df = a1 + pX
	if base.B2i32(df < n)&ay == 0 {
		goto gS
	}
	if de&64512 != 55296 {
		dg = de
		dh = df
		goto ad
	}
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(D+df<<1))))
	if pY&64512 != 56320 {
		dg = de
		dh = df
		goto ad
	}
	dg = de<<10 + pY - 56613888
	dh = a1 + 2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dh
	fe = dg
	kA = dh
	pZ = kw
	goto bk
gv:
	pP = fb
	bq = a1
	kx = ae
gT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n <= bq {
		kz = ae
		goto bj
	}
	if c9 == 0 {
		goto gU
	}
	pR = 1
	da = int32(*(*uint16)(unsafe.Add(a, uint32(D+bq<<(uint(pR)%32)))))
	db = bq + pR
	if base.B2i32(db < n)&ay == 0 {
		goto gV
	}
	if da&64512 != 55296 {
		dc = da
		dd = db
		goto ae
	}
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(D+db<<1))))
	if pS&64512 != 56320 {
		dc = da
		dd = db
		goto ae
	}
	dc = da<<10 + pS - 56613888
	dd = bq + 2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	fc = dc
	ky = dd
	pT = kx
gW:
	if uint32(fc-48) < 10 {
		pP = fc
		bq = ky
		kx = pT
		goto gT
	}
	ff = fc
	P = ky
	fg = 2147483647
	goto bo
gU:
	pQ = 1
	if kx&pQ != 0 {
		fc = pP
		ky = bq
		pT = pQ
		goto gW
	}
	pV = bq
	goto gx
gV:
	dc = da
	dd = db
	goto ae
gS:
	dg = de
	dh = df
	goto ad
E:
	qm = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qm
	qn = qm
	qo = fs
	goto gQ
q:
	*(*int32)(unsafe.Add(a, uint32(pw))) = fg
	*(*int32)(unsafe.Add(a, uint32(pw))) = cg
	kM = 1
	goto ab
gK:
	if br < n {
		goto gX
	}
	AB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AB)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 1
	cg = 2147483647
	goto q
af:
	cg = fg
	goto q
gY:
	AA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(AA)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 1
	goto af
gH:
	if ff != 125 {
		qq = ff
		qr = ae
		goto gy
	}
	if n <= P {
		goto gY
	}
	if c9 == 0 {
		goto gZ
	}
	p3 = 1
	fh = P + p3
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(D+P<<(uint(p3)%32)))))
	if base.B2i32(ay&base.B2i32(fh < n) == 0)|base.B2i32(fi&64512 != 55296) != 0 {
		kC = fi
		kD = fh
		goto bp
	}
	p4 = int32(*(*uint16)(unsafe.Add(a, uint32(D+fh<<1))))
	if p4&64512 != 56320 {
		kC = fi
		kD = fh
		goto bp
	}
	kC = fi<<10 + p4 - 56613888
	kD = P + 2
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kD
	goto af
gZ:
	if ae&1 != 0 {
		cg = fg
		goto q
	}
	Aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Aw)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kB
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(kB)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P - kB
	goto af
gP:
	if cf < n {
		goto g0
	}
	Az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Az)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 1
	cg = fn
	goto q
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	qi = base.B2i32(B < n)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(qi)
	if qi == 0 {
		goto Z
	}
	goto o
gI:
	if ae&1 != 0 {
		goto g1
	}
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P - fj
	fs = fj
	goto E
gJ:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(D+br<<1))))
	Ax = base.B2i32(fk&64512 == 56320)
	if fk&64512 == 56320 {
		goto g2
	}
	kE = ca
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kE
	if fk&64512 == 56320 {
		goto g4
	}
	kF = br
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kF
	fl = kE
	kG = kF
	goto gL
g2:
	kE = fk + ca<<10 - 56613888
	goto g3
g4:
	kF = P + 2
	goto g5
gN:
	di = cb
g6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n <= di {
		fs = ae
		goto E
	}
	qb = 1
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(D+di<<(uint(qb)%32)))))
	dk = di + qb
	if base.B2i32(dk < n)&ay == 0 {
		goto g7
	}
	if dj&64512 != 55296 {
		cc = dj
		cd = dk
		goto ag
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(D+dk<<1))))
	if qc&64512 != 56320 {
		cc = dj
		cd = dk
		goto ag
	}
	cc = dj<<10 + qc - 56613888
	cd = di + 2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	if uint32(cc-48) < 10 {
		di = cd
		goto g6
	}
	fm = cc
	fn = 2147483647
	cf = cd
	goto bn
g7:
	cc = dj
	cd = dk
	goto ag
gO:
	bs = dl
	ce = dm
	goto ac
g0:
	qj = 1
	fo = cf + qj
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(D+cf<<(uint(qj)%32)))))
	if base.B2i32(ay&base.B2i32(fo < n) == 0)|base.B2i32(fp&64512 != 55296) != 0 {
		kI = fp
		kJ = fo
		goto bq
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(D+fo<<1))))
	if qk&64512 != 56320 {
		kI = fp
		kJ = fo
		goto bq
	}
	kI = fp<<10 + qk - 56613888
	kJ = cf + 2
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kJ
	cg = fn
	goto q
gX:
	fq = P + 2
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(D+br<<1))))
	if base.B2i32(ay&base.B2i32(fq < n) == 0)|base.B2i32(fr&64512 != 55296) != 0 {
		kK = fr
		kL = fq
		goto br
	}
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(D+fq<<1))))
	if ql&64512 != 56320 {
		kK = fr
		kL = fq
		goto br
	}
	kK = fr<<10 + ql - 56613888
	kL = P + 3
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kL
	cg = 2147483647
	goto q
gR:
	if qo&1 != 0 {
		kM = 0
		goto ab
	}
	kN = qn
	goto bi
gz:
	if c9 != 0 {
		goto bg
	}
	if qr&1 != 0 {
		kM = 0
		goto ab
	}
	kN = qq
	goto bi
gp:
	qu = -2
	goto gq
gr:
	qv = qt
	goto gs
eq:
	qB = -2
	goto er
es:
	qC = qA
	goto et
eb:
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if AL&1 == 0 {
		goto R
	}
	goto ec
ed:
	qF = -2
	goto ee
ef:
	qG = qE
	goto eg
d9:
	AS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(AS) {
		goto g8
	}
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	qM = 0
	kQ = 1
	fw = dn + kQ
	qN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(qN+dn<<(uint(kQ)%32)))))
	if base.B2i32((AU|base.B2i32(AV&144 != qM))&kQ == qM)|base.B2i32(fv <= fw)|base.B2i32(fx&64512 != 55296) != 0 {
		fy = fx
		kR = fw
		goto bs
	}
	qO = int32(*(*uint16)(unsafe.Add(a, uint32(qN+fw<<1))))
	if qO&64512 != 56320 {
		fy = fx
		kR = fw
		goto bs
	}
	fy = fx<<10 + qO - 56613888
	kR = dn + 2
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kR
	d = b
	A = fy
	t = f
	i = e
	u = g
	v = p
	goto c
g8:
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if AT != 0 {
		goto y
	}
	qH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qH
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(qH)
	qI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	qJ = -1
	if 65535 < uint32(qI) {
		goto g9
	}
	qK = qJ
ha:
	if qI == 2097152 {
		goto hb
	}
	qL = qK
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qL + dn
	qP = fv
	goto ea
g9:
	qK = -2
	goto ha
hb:
	qL = qJ
	goto hc
hd:
	Ei = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ei)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gT + 1
	goto y
A:
	if aG < Z {
		goto he
	}
	DS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(DS)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	l4 = Z + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	cx = l4
bt:
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	ur = 0
	if base.B2i32((DT|base.B2i32(DU&144 != ur))&1 == ur)|base.B2i32(Z <= cx) != 0 {
		goto bu
	}
	DV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	us = 1
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(DV+cx<<(uint(us)%32)))))
	ut = 55296
	uu = cx + us
	uv = 0
	if base.B2i32(base.B2i32(gY&64512 == ut)&base.B2i32(uu < Z) == uv)&base.B2i32(uint32(gY) < 48)|(base.B2i32(base.B2i32(gY&-1024 != ut)|base.B2i32(Z <= uu) == uv)|base.B2i32(57 < uint32(gY))) != 0 {
		goto bu
	}
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if DW != 0 {
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9
	DX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(DX)
	DY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(DY)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	uw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	ux = -1
	if 65535 < uint32(uw) {
		goto hg
	}
	uy = ux
hh:
	if uw == 2097152 {
		goto hi
	}
	uz = uy
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = uz + cx
	j = e
	goto a
i:
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Dt != 0 {
		j = e
		goto a
	}
	if bO != 0 {
		goto hk
	}
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if Dx&144 == 0 {
		goto hl
	}
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	Dz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(Dz)
	DA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(DA)
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	DB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	DC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DC
	t8 = -1
	if 65535 < uint32(t7) {
		goto hn
	}
	t9 = t8
ho:
	if t7 == 2097152 {
		goto hp
	}
	ua = t9
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = DB + ua
	j = e
	goto a
hr:
	lX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(lX)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	bO = lX
	bf = lX
	goto i
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t3
	t4 = 0
	bO = t4
	bf = t4
	goto i
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(base.B2i32(az < k))
	if k <= az {
		goto hr
	}
	t0 = 1
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(bt+az<<(uint(t0)%32)))))
	if (AX|(kW^-1))&t0|base.B2i32(gP&64512 != 55296) != 0 {
		lV = gP
		lW = h
		goto bx
	}
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+h<<1))))
	if t1&64512 != 56320 {
		lV = gP
		lW = h
		goto bx
	}
	lV = gP<<10 + t1 - 56613888
	lW = h + 1
bx:
	t2 = lV
	t3 = lW
	goto bv
v:
	s9 = 1
	C2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba <= C2 {
		bO = s9
		bf = ba
		goto i
	}
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if C3 == 0 {
		goto hs
	}
ht:
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba <= Dm {
		bO = s9
		bf = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Dn = base.B2i32(az < d0)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Dn)
	if az < d0 {
		goto hu
	}
	lU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(lU)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0 + 1
	bO = lU
	bf = lU
	goto i
ah:
	C1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(C1)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lI
	ba = lJ
	goto v
r:
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if C0 == 0 {
		goto y
	}
	j = e
	goto a
hv:
	CZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(CZ)
	goto r
by:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620123
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620123
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	lI = k + 1
	lJ = ci
	goto ah
a0:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if k4 != 0 {
		le = k4
		goto bA
	}
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if B3&1 != 0 {
		le = k4
		goto bA
	}
	cj = m.G0
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rR = -1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 65535 < uint32(fM) {
		goto hx
	}
	rS = rR
hy:
	if fM == 2097152 {
		goto hz
	}
	rT = rS
hA:
	bu = rQ + rT
	rU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if fM == 2097152 {
		goto hB
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bv = r + 1
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	ck = B4 | base.B2i32(rV&144 != 0)
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dF = fM
	bw = rQ
	fN = B5
	G = rU
hC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bw < r {
		goto hD
	}
	B7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(B7)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	r0 = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r0
	W = r0
	x = bv
	K = fN
ai:
	switch dF - 91 {
	case 0:
		goto hE
	case 1:
		goto hF
	default:
	}
	if dF == 40 {
		goto hG
	}
	f6 = W
	f7 = x
	f8 = K
aj:
	aA = f6
	a7 = f7
	a8 = f8
	aB = G
j:
	if aA != 2097152 {
		dF = aA
		bw = a7
		fN = a8
		G = aB
		goto hC
	}
	Q = r
	aC = aB
f:
	Ce = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(Ce)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	Cf = base.B2i32(bu < Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Cf)
	if bu < Q {
		goto hH
	}
	Cl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Cl)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 1
ak:
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	le = Cm
bA:
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Cn != 0 {
		j = e
		goto a
	}
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	sy = 0
	sz = Co | base.B2i32(Cp&144 != sy)
	if (le|sz)&1 == sy {
		goto B
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gb = dO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gb
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if gb < a9 {
		goto hI
	}
	sO = a9 + 1
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24
	Cu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(Cu)
	sP = -1
	sQ = sO
hK:
	Cv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Cv)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sP + sQ
	goto r
aX:
	if k <= h {
		dD = 2097152
		goto F
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rG = 1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(rF+h<<(uint(rG)%32)))))
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	rH = 0
	if (BL|base.B2i32(BM&144 != rH))&rG == rH {
		dD = dC
		goto F
	}
	rI = h + 1
	if base.B2i32(dC&64512 != 55296)|base.B2i32(k <= rI) != 0 {
		dD = dC
		goto F
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(rF+rI<<1))))
	if rJ&64512 != 56320 {
		dD = dC
		goto F
	}
	dD = dC<<10 + rJ - 56613888
F:
	BN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn4260(m, e+60, b, dD, 1, BN)
	a = m.M
	c = m.StepsLeft
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if BO != 0 {
		j = e
		goto a
	}
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	if BP == 0 {
		goto hL
	}
hM:
	B1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(B1)
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = B2
	t = f
	i = e
	u = g
	v = p
	goto c
aW:
	if k <= h {
		dB = 2097152
		goto G
	}
	ru = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rv = 1
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(ru+h<<(uint(rv)%32)))))
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	rw = 0
	if (Bt|base.B2i32(Bu&144 != rw))&rv == rw {
		dB = dA
		goto G
	}
	rx = h + 1
	if base.B2i32(dA&64512 != 55296)|base.B2i32(k <= rx) != 0 {
		dB = dA
		goto G
	}
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(ru+rx<<1))))
	if ry&64512 != 56320 {
		dB = dA
		goto G
	}
	dB = dA<<10 + ry - 56613888
G:
	Bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn4260(m, e+60, b, dB, 1, Bv)
	a = m.M
	c = m.StepsLeft
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Bw != 0 {
		j = e
		goto a
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	if Bx == 0 {
		goto hN
	}
hO:
	BJ = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(BJ)
	BK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = BK
	t = f
	i = e
	u = g
	v = p
	goto c
aV:
	k1 = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k1
	if k1 < k {
		goto hP
	}
	Br = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Br)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 1
hQ:
	Bs = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Bs)
	goto b
aZ:
	k0 = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k0
	if k0 < k {
		goto hR
	}
	Bk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Bk)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 1
hS:
	Bl = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Bl)
	goto b
aU:
	if k <= h {
		goto hT
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q0 = 1
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(qZ+h<<(uint(q0)%32)))))
	ch = h + q0
	if k <= ch {
		dq = dp
		a3 = ch
		goto H
	}
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	q1 = 0
	if base.B2i32((A9|base.B2i32(Ba&144 != q1))&1 == q1)|base.B2i32(dp&64512 != 55296) != 0 {
		dq = dp
		a3 = ch
		goto H
	}
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(qZ+ch<<1))))
	if q2&64512 != 56320 {
		dq = dp
		a3 = ch
		goto H
	}
	dq = dp<<10 + q2 - 56613888
	a3 = ch
H:
	az = h - 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	ci = dq - 48
	if k <= a3 {
		goto hw
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Bb) {
		goto hU
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q3 = 1
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(bt+a3<<(uint(q3)%32)))))
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	q4 = 0
	kW = Bd | base.B2i32(Be&144 != q4)
	fC = h + 2
	if base.B2i32(kW&q3 == q4)|base.B2i32(k <= fC)|base.B2i32(fB&64512 != 55296) != 0 {
		fD = fB
		a4 = fC
		goto bB
	}
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+fC<<1))))
	if q5&64512 != 56320 {
		fD = fB
		a4 = fC
		goto bB
	}
	fD = fB<<10 + q5 - 56613888
	a4 = h + 3
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	kX = fD - 48
	if 9 < uint32(kX) {
		ba = ci
		goto v
	}
	q6 = 1
	q7 = k + q6
	if kW&q6 == 0 {
		goto hV
	}
	re = kX
	rf = ci
	dr = a4
hW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fF = rf*10 + re
	if 32768 <= fF {
		goto bw
	}
	if k <= dr {
		rj = fF
		goto bC
	}
	rg = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bt+dr<<(uint(rg)%32)))))
	dt = dr + rg
	if k <= dt {
		goto hX
	}
	if ds&64512 != 55296 {
		du = ds
		dv = dt
		goto al
	}
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(bt+dt<<1))))
	if rh&64512 != 56320 {
		du = ds
		dv = dt
		goto al
	}
	du = ds<<10 + rh - 56613888
	dv = dr + 2
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	ri = du - 48
	if uint32(ri) < 10 {
		re = ri
		rf = fF
		dr = dv
		goto hW
	}
	ba = fF
	goto v
aT:
	switch a2 - 48 {
	case 0:
		Z = k
		aG = h
		goto A
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aU
	case 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 51, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 65, 66, 68, 69, 70:
		goto B
	case 18:
		goto aV
	case 20, 35, 39, 52, 67, 71:
		goto aW
	case 32, 64:
		goto aX
	case 50:
		goto aZ
	case 59:
		goto a0
	default:
	}
	if a2 != 2097152 {
		goto B
	}
	goto aS
d6:
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if A2&1 == 0 {
		goto aT
	}
	goto d7
aY:
	kS = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kS
	if kS < k {
		goto hY
	}
	A7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(A7)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 1
hZ:
	A8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A8)
	goto b
d8:
	A3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(A3)
	goto aY
hY:
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(A4) {
		goto h0
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(qX+kS<<1))))
	fA = h + 2
	if base.B2i32(fz&64512 != 55296)|base.B2i32(k <= fA) != 0 {
		kT = fz
		kU = fA
		goto bD
	}
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(qX+fA<<1))))
	if qY&64512 != 56320 {
		kT = fz
		kU = fA
		goto bD
	}
	kT = fz<<10 + qY - 56613888
	kU = h + 3
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kU
	A6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A6)
	goto b
h0:
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if A5 != 0 {
		goto hZ
	}
	qV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(qV)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	qW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qW
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(qW)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(qV)
	goto b
hT:
	dq = 2097152
	a3 = h + 1
	goto H
hU:
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Bc != 0 {
		ba = ci
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	kV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kV
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(kV)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 - kV
	lI = k
	lJ = ci
	goto ah
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	lI = q7
	lJ = rj
	goto ah
hV:
	if k < a4 {
		goto h1
	}
	q8 = k
h2:
	q9 = kX
	ra = ci
	kY = bt + a4<<1
	kZ = a4
h3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fE = ra*10 + q9
	if 32767 < fE {
		goto bw
	}
	if kZ == q8 {
		rj = fE
		goto bC
	}
	rb = int32(*(*uint16)(unsafe.Add(a, uint32(kY))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rb
	rc = kZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rc
	rd = rb - 48
	if uint32(rd) < 10 {
		q9 = rd
		ra = fE
		kY = kY + 2
		kZ = rc
		goto h3
	}
	ba = fE
	goto v
h1:
	q8 = a4
	goto h2
hX:
	du = ds
	dv = dt
	goto al
hR:
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Bf) {
		goto h4
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(rm+k0<<1))))
	dx = h + 2
	if k <= dx {
		fG = dw
		fH = dx
		goto am
	}
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	rn = 0
	if base.B2i32((Bh|base.B2i32(Bi&144 != rn))&1 == rn)|base.B2i32(dw&64512 != 55296) != 0 {
		fG = dw
		fH = dx
		goto am
	}
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(rm+dx<<1))))
	if ro&64512 != 56320 {
		fG = dw
		fH = dx
		goto am
	}
	fG = dw<<10 + ro - 56613888
	fH = h + 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fH
	Bj = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Bj)
	goto b
h4:
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Bg != 0 {
		goto hS
	}
	rk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(rk)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	rl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rl
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(rl)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(rk)
	goto b
hP:
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Bm) {
		goto h5
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(rr+k1<<1))))
	dz = h + 2
	if k <= dz {
		fI = dy
		fJ = dz
		goto an
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	rs = 0
	if base.B2i32((Bo|base.B2i32(Bp&144 != rs))&1 == rs)|base.B2i32(dy&64512 != 55296) != 0 {
		fI = dy
		fJ = dz
		goto an
	}
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(rr+dz<<1))))
	if rt&64512 != 56320 {
		fI = dy
		fJ = dz
		goto an
	}
	fI = dy<<10 + rt - 56613888
	fJ = h + 3
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fJ
	Bq = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Bq)
	goto b
h5:
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Bn != 0 {
		goto hQ
	}
	rp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(rp)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	rq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rq
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(rq)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(rp)
	goto b
hN:
	By = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if By&144 != 0 {
		goto bz
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if Bz&1 != 0 {
		goto bz
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fK = rz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fK
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if !(fK < k2) {
		BI = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(BI)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = k2 + 1
		goto hO
	}
	BA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if !(uint32(e) < uint32(BA)) {
		BE = *(*int32)(unsafe.Add(a, uint32(b)+28))
		BF = int32(*(*uint16)(unsafe.Add(a, uint32(BE+fK<<1))))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = rz + 2
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = BF
		BG = 0
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(BG)
		BH = *(*int32)(unsafe.Add(a, uint32(b)+36))
		d = b
		A = BH
		t = f
		i = e
		u = g
		v = p
		goto c
	}
	rA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rA
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(rA)
	BB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(BB)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k2
	rB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	rC = -1
	if 65535 < uint32(rB) {
		goto h6
	}
	rD = rC
h7:
	if rB == 2097152 {
		goto h8
	}
	rE = rD
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rE + fK
	BC = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(BC)
	BD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = BD
	t = f
	i = e
	u = g
	v = p
	goto c
h6:
	rD = -2
	goto h7
h8:
	rE = rC
	goto h9
hL:
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if BQ&144 != 0 {
		goto by
	}
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if BR&1 != 0 {
		goto by
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fL = rK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fL
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if !(fL < k3) {
		B0 = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(B0)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = k3 + 1
		goto hM
	}
	BS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if !(uint32(e) < uint32(BS)) {
		BW = *(*int32)(unsafe.Add(a, uint32(b)+28))
		BX = int32(*(*uint16)(unsafe.Add(a, uint32(BW+fL<<1))))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = rK + 2
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = BX
		BY = 0
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(BY)
		BZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
		d = b
		A = BZ
		t = f
		i = e
		u = g
		v = p
		goto c
	}
	rL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rL
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(rL)
	BT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(BT)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k3
	rM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	rN = -1
	if 65535 < uint32(rM) {
		goto ia
	}
	rO = rN
ib:
	if rM == 2097152 {
		goto ic
	}
	rP = rO
id:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rP + fL
	BU = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(BU)
	BV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = BV
	t = f
	i = e
	u = g
	v = p
	goto c
ia:
	rO = -2
	goto ib
ic:
	rP = rN
	goto id
hx:
	rS = -2
	goto hy
hz:
	rT = rR
	goto hA
hB:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = Cd
	aC = rU
	goto f
hD:
	if uint32(cj) < uint32(dE) {
		goto ie
	}
	rY = 1
	fO = bw + rY
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(V+bw<<(uint(rY)%32)))))
	if base.B2i32(ck&base.B2i32(fO < r) == 0)|base.B2i32(fP&64512 != 55296) != 0 {
		fQ = fP
		fR = fO
		goto bE
	}
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(V+fO<<1))))
	if rZ&64512 != 56320 {
		fQ = fP
		fR = fO
		goto bE
	}
	fQ = fP<<10 + rZ - 56613888
	fR = bw + 2
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fR
	W = fQ
	x = fR
	K = fN
	goto ai
ie:
	if fN&1 != 0 {
		goto ig
	}
	B6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(B6)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	rW = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rW
	k5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k5
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(k5)
	if 65535 < uint32(dF) {
		goto ih
	}
	rX = -1
ii:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rX + bw
	W = rW
	x = r
	K = k5
	goto ai
ig:
	W = dF
	x = bw
	K = 1
	goto ai
ih:
	rX = -2
	goto ii
hF:
	if x < r {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	Q = r
	aC = G
	goto f
hG:
	if W != 63 {
		goto ik
	}
	if x < r {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	Q = r
	aC = G
	goto f
hE:
	if W == 2097152 {
		Q = r
		aC = G
		goto f
	}
	r1 = W
	bx = x
	fS = W
	r2 = x
	fT = K
	fU = K
	by = 0
im:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bx < r {
		goto in
	}
	B9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(B9)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	r6 = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r6
	r7 = bv
	r8 = bv
	r9 = fT
	sa = fU
	sb = r6
io:
	bz = sb
	af = r7
	a5 = 2097152
	bA = r8
	dI = r9
	bB = sa
bF:
	switch fS - 91 {
	case 0:
		goto ip
	case 1:
		goto iq
	case 2:
		goto ir
	default:
		cl = bz
		dL = af
		cm = a5
		cn = bA
		dM = bB
		dN = by
	}
I:
	if cm != 2097152 {
		r1 = cl
		bx = dL
		fS = cm
		r2 = cn
		fT = dI
		fU = dM
		by = dN
		goto im
	}
	f6 = cl
	f7 = cn
	f8 = dI
	goto aj
in:
	if uint32(cj) < uint32(dE) {
		goto is
	}
	r4 = 1
	fV = bx + r4
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(V+bx<<(uint(r4)%32)))))
	if base.B2i32(ck&base.B2i32(fV < r) == 0)|base.B2i32(fW&64512 != 55296) != 0 {
		dG = fW
		dH = fV
		goto bG
	}
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(V+fV<<1))))
	if r5&64512 != 56320 {
		dG = fW
		dH = fV
		goto bG
	}
	dG = fW<<10 + r5 - 56613888
	dH = bx + 2
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	bz = dG
	af = dH
	a5 = dG
	bA = dH
	dI = fT
	bB = fU
	goto bF
is:
	if fU&1 != 0 {
		goto it
	}
	B8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(B8)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	k6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k6
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(k6)
	if 65535 < uint32(fS) {
		goto iu
	}
	r3 = -1
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r3 + bx
	r7 = r
	r8 = r
	r9 = k6
	sa = 1
	sb = 2097152
	goto io
it:
	bz = r1
	af = bx
	a5 = fS
	bA = r2
	dI = fT
	bB = 1
	goto bF
iu:
	r3 = -2
	goto iv
ir:
	if by == 0 {
		f6 = bz
		f7 = bA
		f8 = dI
		goto aj
	}
	cl = bz
	dL = af
	cm = a5
	cn = bA
	dM = bB
	dN = by - 1
	goto I
ip:
	cl = bz
	dL = af
	cm = a5
	cn = bA
	dM = bB
	dN = by + int32(uint32(rV)>>7)
	goto I
iq:
	if !(af < r) {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		Q = r
		aC = G
		goto f
	}
	if uint32(cj) < uint32(dE) {
		goto iw
	}
	sg = 1
	fX = af + sg
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(V+af<<(uint(sg)%32)))))
	if base.B2i32(ck&base.B2i32(fX < r) == 0)|base.B2i32(fY&64512 != 55296) != 0 {
		dJ = fY
		dK = fX
		goto bH
	}
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(V+fX<<1))))
	if sh&64512 != 56320 {
		dJ = fY
		dK = fX
		goto bH
	}
	dJ = fY<<10 + sh - 56613888
	dK = af + 2
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	cl = dJ
	dL = dK
	cm = dJ
	cn = dK
	dM = bB
	dN = by
	goto I
iw:
	if bB&1 != 0 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	sc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sc
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(sc)
	sd = -1
	if 65535 < uint32(a5) {
		goto iy
	}
	se = sd
iz:
	if a5 == 2097152 {
		goto iA
	}
	sf = se
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sf + af
	Q = r
	aC = G
	goto f
ix:
	cl = bz
	dL = af
	cm = a5
	cn = bA
	dM = 1
	dN = by
	goto I
iy:
	se = -2
	goto iz
iA:
	sf = sd
	goto iB
bI:
	aA = sn
	a7 = so
	a8 = K
	aB = G + 1
	goto j
ik:
	sn = W
	so = x
	goto bI
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	if co != 60 {
		aA = co
		a7 = bC
		a8 = K
		aB = G
		goto j
	}
	if bC < r {
		goto iD
	}
	Cb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Cb)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	sk = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sk
	sl = sk
	sm = bv
iE:
	Cc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(Cc)
	sn = sl
	so = sm
	goto bI
il:
	if uint32(cj) < uint32(dE) {
		goto iF
	}
	si = 1
	bC = x + si
	co = int32(*(*uint16)(unsafe.Add(a, uint32(V+x<<(uint(si)%32)))))
	if base.B2i32(ck&base.B2i32(bC < r) == 0)|base.B2i32(co&64512 != 55296) != 0 {
		goto iC
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(V+bC<<1))))
	Ca = base.B2i32(fZ&64512 == 56320)
	if fZ&64512 == 56320 {
		goto iG
	}
	k8 = co
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k8
	if fZ&64512 == 56320 {
		goto iI
	}
	k9 = bC
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k9
	aA = k8
	a7 = k9
	a8 = K
	aB = G
	goto j
iF:
	if K&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		k7 = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k7
		*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(k7)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = x - k7
		Q = r
		aC = G
		goto f
	}
	aA = 63
	a7 = x
	a8 = 1
	aB = G
	goto j
iG:
	k8 = fZ + co<<10 - 56613888
	goto iH
iI:
	k9 = x + 2
	goto iJ
iD:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(V+bC<<1))))
	f1 = x + 2
	if base.B2i32(ck&base.B2i32(f1 < r) == 0)|base.B2i32(f0&64512 != 55296) != 0 {
		a6 = f0
		cp = f1
		goto bJ
	}
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(V+f1<<1))))
	if sj&64512 != 56320 {
		a6 = f0
		cp = f1
		goto bJ
	}
	a6 = f0<<10 + sj - 56613888
	cp = x + 3
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp
	if a6 == 33 {
		aA = a6
		a7 = cp
		a8 = K
		aB = G
		goto j
	}
	if a6 != 61 {
		sl = a6
		sm = cp
		goto iE
	}
	aA = a6
	a7 = cp
	a8 = K
	aB = G
	goto j
ij:
	if uint32(cj) < uint32(dE) {
		goto iK
	}
	st = 1
	f2 = x + st
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(V+x<<(uint(st)%32)))))
	if base.B2i32(ck&base.B2i32(f2 < r) == 0)|base.B2i32(f3&64512 != 55296) != 0 {
		f4 = f3
		f5 = f2
		goto bK
	}
	su = int32(*(*uint16)(unsafe.Add(a, uint32(V+f2<<1))))
	if su&64512 != 56320 {
		f4 = f3
		f5 = f2
		goto bK
	}
	f4 = f3<<10 + su - 56613888
	f5 = x + 2
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f5
	aA = f4
	a7 = f5
	a8 = K
	aB = G
	goto j
iK:
	if K&1 != 0 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	sp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sp
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(sp)
	sq = -1
	if 65535 < uint32(W) {
		goto iM
	}
	sr = sq
iN:
	if W == 2097152 {
		goto iO
	}
	ss = sr
iP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ss + x
	Q = r
	aC = G
	goto f
iL:
	f6 = W
	f7 = x
	f8 = 1
	goto aj
iM:
	sr = -2
	goto iN
iO:
	ss = sq
	goto iP
hH:
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(cj) < uint32(Cg) {
		goto iQ
	}
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	sv = 0
	lb = 1
	f9 = bu + lb
	sw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(sw+bu<<(uint(lb)%32)))))
	if base.B2i32((Cj|base.B2i32(Ck&144 != sv))&lb == sv)|base.B2i32(Q <= f9)|base.B2i32(ga&64512 != 55296) != 0 {
		lc = f9
		ld = ga
		goto bL
	}
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(sw+f9<<1))))
	if sx&64512 != 56320 {
		lc = f9
		ld = ga
		goto bL
	}
	lc = bu + 2
	ld = ga<<10 + sx - 56613888
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ld
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lc
	goto ak
iQ:
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Ch != 0 {
		goto ak
	}
	Ci = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ci)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	la = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = la
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(la)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu - la
	goto ak
bM:
	m.StepsLeft = c - 1
	gg = Fn4262(m, b)
	a = m.M
	c = m.StepsLeft
	if gg == 0 {
		goto r
	}
	li = g
iR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lj = *(*int32)(unsafe.Add(a, uint32(li+28)))
	if lj == 0 {
		goto bN
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = Cx - sR
	Cy = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(gg)))
	if lk != Cy-sS {
		goto bN
	}
	ll = 0
	if lk == ll {
		lp = ll
		goto bO
	}
	lm = sR
	ln = sS
	sT = lk
iS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	if sU == sV {
		goto iT
	}
	lp = sU - sV
bO:
	if lp == 0 {
		goto hv
	}
bN:
	sX = *(*int32)(unsafe.Add(a, uint32(li)))
	if sX != 0 {
		li = sX
		goto iR
	}
	sY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = sY
	sZ = e + 60
	gh = *(*int32)(unsafe.Add(a, uint32(sY)))
	Cz = *(*int32)(unsafe.Add(a, uint32(gh)+32))
	if uint32(Cz) <= 19 {
		goto iU
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi == 0 {
		goto bP
	}
	lq = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	lr = (0-lq)&7 + lq
	ls = lr + 20
	CB = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	if base.B2i32(uint32(CB) < uint32(ls))|base.B2i32(uint32(ls) < uint32(lq)) != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = ls
	if lr != 0 {
		ag = lr
		goto iV
	}
bP:
	m.StepsLeft = c - 1
	CC = Fn2611(m, gh, 20)
	a = m.M
	c = m.StepsLeft
	lt = CC
iW:
	if lt == 0 {
		goto iX
	}
	ag = lt
iV:
	CD = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(ag))) = 25410332
	gj = *(*int32)(unsafe.Add(a, uint32(CD)))
	CE = *(*int32)(unsafe.Add(a, uint32(gj)+32))
	if uint32(CE) <= 3 {
		goto iY
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk == 0 {
		goto bQ
	}
	lu = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	lv = (0-lu)&7 + lu
	lw = lv + 4
	CG = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if base.B2i32(uint32(CG) < uint32(lw))|base.B2i32(uint32(lw) < uint32(lu)) != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = lw
	if lv != 0 {
		s0 = lv
		goto iZ
	}
bQ:
	m.StepsLeft = c - 1
	CH = Fn2611(m, gj, 4)
	a = m.M
	c = m.StepsLeft
	lx = CH
i0:
	if lx == 0 {
		goto i1
	}
	s0 = lx
iZ:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = s0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = gg
	CI = *(*int32)(unsafe.Add(a, uint32(ag)))
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+144))
	m.StepsLeft = c - 1
	CK = m.T0[CJ].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	c = m.StepsLeft
	s1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s1)
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s2 == s1 {
		goto i2
	}
	ah = s2
i3:
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	s5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if lE < s5 {
		goto i4
	}
	CS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s6 = 1
	s7 = s5<<(uint(s6)%32) | s6
	m.StepsLeft = c - 1
	lF = Fn11164(m, CS, s7, 2, 1073741823)
	a = m.M
	c = m.StepsLeft
	lG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if 0 < lG {
		goto i5
	}
	lH = lG
i6:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = s7
	*(*int32)(unsafe.Add(a, uint32(ah))) = lF
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = lH + 1
	*(*int32)(unsafe.Add(a, uint32(lF+lH<<2))) = ag
	goto r
i7:
	Cw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Cw)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 1
	goto bM
hI:
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(Cq) <= uint32(e) {
		goto i8
	}
	sE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sE
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(sE)
	Cs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Cs)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	sF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	sG = -1
	if 65535 < uint32(sF) {
		goto i9
	}
	sH = sG
ja:
	if sF == 2097152 {
		goto jb
	}
	sI = sH
jc:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sI + gb
	goto r
jd:
	sJ = 1
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(gc+bD<<(uint(sJ)%32)))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(sJ)
	sK = -1
	Ct = base.B2i32(gf&64512 == 56320)
	if gf&64512 == 56320 {
		goto je
	}
	lh = dP
jf:
	if 65535 < uint32(lh) {
		goto jg
	}
	sL = sK
jh:
	if lh == 2097152 {
		goto ji
	}
	sM = sL
jj:
	if gf&64512 == 56320 {
		goto jk
	}
	sN = bD
jl:
	sP = sM
	sQ = sN
	goto hK
i8:
	sA = sz ^ -1
	bD = dO + 2
	Cr = base.B2i32(a9 <= bD)
	sB = 1
	gc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(gc+gb<<(uint(sB)%32)))))
	if base.B2i32((sA|Cr)&sB == 0)&base.B2i32(dP&64512 == 55296) != 0 {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	if dP != 60 {
		sO = bD
		goto hJ
	}
	if a9 <= bD {
		goto i7
	}
	gd = dO + 3
	sC = 1
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(gc+bD<<(uint(sC)%32)))))
	if (sA|base.B2i32(a9 <= gd))&sC|base.B2i32(ge&64512 != 55296) != 0 {
		lf = gd
		lg = ge
		goto bR
	}
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(gc+gd<<1))))
	if sD&64512 != 56320 {
		lf = gd
		lg = ge
		goto bR
	}
	lf = dO + 4
	lg = ge<<10 + sD - 56613888
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lf
	goto bM
i9:
	sH = -2
	goto ja
jb:
	sI = sG
	goto jc
je:
	lh = gf + dP<<10 - 56613888
	goto jf
jg:
	sL = -2
	goto jh
ji:
	sM = sK
	goto jj
jk:
	sN = dO + 3
	goto jl
iT:
	lo = 1
	sW = sT - lo
	if sW != 0 {
		lm = lm + lo
		ln = ln + lo
		sT = sW
		goto iS
	}
	lp = ll
	goto bO
i1:
	m.StepsLeft = c - 1
	Fn6691(m, 8398187)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	m.StepsLeft = c - 1
	Fn6691(m, 8402548)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	m.StepsLeft = c - 1
	CA = Fn2612(m, gh, 20)
	a = m.M
	c = m.StepsLeft
	lt = CA
	goto iW
iY:
	m.StepsLeft = c - 1
	CF = Fn2612(m, gj, 4)
	a = m.M
	c = m.StepsLeft
	lx = CF
	goto i0
i2:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = s3
	gl = *(*int32)(unsafe.Add(a, uint32(s3)))
	CL = *(*int32)(unsafe.Add(a, uint32(gl)+32))
	if uint32(CL) <= 11 {
		goto jm
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	if gm == 0 {
		goto bS
	}
	ly = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	lz = (0-ly)&7 + ly
	lA = lz + 12
	CN = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if base.B2i32(uint32(CN) < uint32(lA))|base.B2i32(uint32(lA) < uint32(ly)) != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = lA
	if lz != 0 {
		bE = lz
		goto jn
	}
bS:
	m.StepsLeft = c - 1
	CO = Fn2611(m, gl, 12)
	a = m.M
	c = m.StepsLeft
	lB = CO
jo:
	if lB == 0 {
		goto jp
	}
	bE = lB
jn:
	CP = *(*int32)(unsafe.Add(a, uint32(e+56)))
	lC = *(*int32)(unsafe.Add(a, uint32(sZ)))
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = lD
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = lC
	*(*int32)(unsafe.Add(a, uint32(bE))) = lD
	if lD < lC {
		goto jq
	}
	s4 = 0
jr:
	*(*int32)(unsafe.Add(a, uint32(bE))) = s4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	ah = bE
	goto i3
jp:
	m.StepsLeft = c - 1
	Fn6691(m, 8402548)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jm:
	m.StepsLeft = c - 1
	CM = Fn2612(m, gl, 12)
	a = m.M
	c = m.StepsLeft
	lB = CM
	goto jo
jq:
	m.StepsLeft = c - 1
	CQ = Fn3989(m, CP, lC)
	a = m.M
	c = m.StepsLeft
	s4 = CQ
	goto jr
i4:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = lE + 1
	CR = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(CR+lE<<2))) = ag
	goto r
i5:
	s8 = lG << 2
	if s8 != 0 {
		goto js
	}
jt:
	CU = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	lH = CU
	goto i6
js:
	CT = *(*int32)(unsafe.Add(a, uint32(ah)))
	base.MemoryCopy(m, lF, CT, s8)
	goto jt
hs:
	cq = m.G0
	ta = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tb = -1
	gn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 65535 < uint32(gn) {
		goto ju
	}
	tc = tb
jv:
	if gn == 2097152 {
		goto jw
	}
	td = tc
jx:
	bF = ta + td
	te = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gn == 2097152 {
		goto jy
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bG = s + 1
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	cr = C4 | base.B2i32(tf&144 != 0)
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dR = gn
	bH = ta
	gp = C5
	H = te
jz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bH < s {
		goto jA
	}
	C7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(C7)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	tk = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = tk
	Y = tk
	y = bG
	L = gp
ao:
	switch dR - 91 {
	case 0:
		goto jB
	case 1:
		goto jC
	default:
	}
	if dR == 40 {
		goto jD
	}
	gI = Y
	gJ = y
	gK = L
ap:
	aD = gI
	bd = gJ
	be = gK
	aE = H
k:
	if aD != 2097152 {
		dR = aD
		bH = bd
		gp = be
		H = aE
		goto jz
	}
	R = s
	aF = aE
g:
	De = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(De)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	Df = base.B2i32(bF < R)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Df)
	if bF < R {
		goto jE
	}
	Dl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Dl)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 1
aq:
	goto ht
ju:
	tc = -2
	goto jv
jw:
	td = tb
	goto jx
jy:
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = Dd
	aF = te
	goto g
jA:
	if uint32(cq) < uint32(dQ) {
		goto jF
	}
	ti = 1
	gq = bH + ti
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(X+bH<<(uint(ti)%32)))))
	if base.B2i32(cr&base.B2i32(gq < s) == 0)|base.B2i32(gr&64512 != 55296) != 0 {
		gs = gr
		gt = gq
		goto bT
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(X+gq<<1))))
	if tj&64512 != 56320 {
		gs = gr
		gt = gq
		goto bT
	}
	gs = gr<<10 + tj - 56613888
	gt = bH + 2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gt
	Y = gs
	y = gt
	L = gp
	goto ao
jF:
	if gp&1 != 0 {
		goto jG
	}
	C6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(C6)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	tg = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = tg
	lK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lK
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(lK)
	if 65535 < uint32(dR) {
		goto jH
	}
	th = -1
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = th + bH
	Y = tg
	y = s
	L = lK
	goto ao
jG:
	Y = dR
	y = bH
	L = 1
	goto ao
jH:
	th = -2
	goto jI
jC:
	if y < s {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	R = s
	aF = H
	goto g
jD:
	if Y != 63 {
		goto jK
	}
	if y < s {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	R = s
	aF = H
	goto g
jB:
	if Y == 2097152 {
		R = s
		aF = H
		goto g
	}
	tl = Y
	bI = y
	gu = Y
	tm = y
	gv = L
	gw = L
	bJ = 0
jM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bI < s {
		goto jN
	}
	C9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(C9)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	tq = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = tq
	tr = bG
	ts = bG
	tt = gv
	tu = gw
	tv = tq
jO:
	bK = tv
	ai = tr
	bb = 2097152
	bL = ts
	dU = tt
	bM = tu
bU:
	switch gu - 91 {
	case 0:
		goto jP
	case 1:
		goto jQ
	case 2:
		goto jR
	default:
		cs = bK
		dX = ai
		ct = bb
		cu = bL
		dY = bM
		dZ = bJ
	}
J:
	if ct != 2097152 {
		tl = cs
		bI = dX
		gu = ct
		tm = cu
		gv = dU
		gw = dY
		bJ = dZ
		goto jM
	}
	gI = cs
	gJ = cu
	gK = dU
	goto ap
jN:
	if uint32(cq) < uint32(dQ) {
		goto jS
	}
	to = 1
	gx = bI + to
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(X+bI<<(uint(to)%32)))))
	if base.B2i32(cr&base.B2i32(gx < s) == 0)|base.B2i32(gy&64512 != 55296) != 0 {
		dS = gy
		dT = gx
		goto bV
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(X+gx<<1))))
	if tp&64512 != 56320 {
		dS = gy
		dT = gx
		goto bV
	}
	dS = gy<<10 + tp - 56613888
	dT = bI + 2
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	bK = dS
	ai = dT
	bb = dS
	bL = dT
	dU = gv
	bM = gw
	goto bU
jS:
	if gw&1 != 0 {
		goto jT
	}
	C8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(C8)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	lL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lL
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(lL)
	if 65535 < uint32(gu) {
		goto jU
	}
	tn = -1
jV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = tn + bI
	tr = s
	ts = s
	tt = lL
	tu = 1
	tv = 2097152
	goto jO
jT:
	bK = tl
	ai = bI
	bb = gu
	bL = tm
	dU = gv
	bM = 1
	goto bU
jU:
	tn = -2
	goto jV
jR:
	if bJ == 0 {
		gI = bK
		gJ = bL
		gK = dU
		goto ap
	}
	cs = bK
	dX = ai
	ct = bb
	cu = bL
	dY = bM
	dZ = bJ - 1
	goto J
jP:
	cs = bK
	dX = ai
	ct = bb
	cu = bL
	dY = bM
	dZ = bJ + int32(uint32(tf)>>7)
	goto J
jQ:
	if !(ai < s) {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		R = s
		aF = H
		goto g
	}
	if uint32(cq) < uint32(dQ) {
		goto jW
	}
	tA = 1
	gz = ai + tA
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(X+ai<<(uint(tA)%32)))))
	if base.B2i32(cr&base.B2i32(gz < s) == 0)|base.B2i32(gA&64512 != 55296) != 0 {
		dV = gA
		dW = gz
		goto bW
	}
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(X+gz<<1))))
	if tB&64512 != 56320 {
		dV = gA
		dW = gz
		goto bW
	}
	dV = gA<<10 + tB - 56613888
	dW = ai + 2
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dW
	cs = dV
	dX = dW
	ct = dV
	cu = dW
	dY = bM
	dZ = bJ
	goto J
jW:
	if bM&1 != 0 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	tw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tw
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(tw)
	tx = -1
	if 65535 < uint32(bb) {
		goto jY
	}
	ty = tx
jZ:
	if bb == 2097152 {
		goto j0
	}
	tz = ty
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = tz + ai
	R = s
	aF = H
	goto g
jX:
	cs = bK
	dX = ai
	ct = bb
	cu = bL
	dY = 1
	dZ = bJ
	goto J
jY:
	ty = -2
	goto jZ
j0:
	tz = tx
	goto j1
bX:
	aD = tH
	bd = tI
	be = L
	aE = H + 1
	goto k
jK:
	tH = Y
	tI = y
	goto bX
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	if cv != 60 {
		aD = cv
		bd = bN
		be = L
		aE = H
		goto k
	}
	if bN < s {
		goto j3
	}
	Db = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Db)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	tE = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = tE
	tF = tE
	tG = bG
j4:
	Dc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(Dc)
	tH = tF
	tI = tG
	goto bX
jL:
	if uint32(cq) < uint32(dQ) {
		goto j5
	}
	tC = 1
	bN = y + tC
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(X+y<<(uint(tC)%32)))))
	if base.B2i32(cr&base.B2i32(bN < s) == 0)|base.B2i32(cv&64512 != 55296) != 0 {
		goto j2
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(X+bN<<1))))
	Da = base.B2i32(gB&64512 == 56320)
	if gB&64512 == 56320 {
		goto j6
	}
	lN = cv
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lN
	if gB&64512 == 56320 {
		goto j8
	}
	lO = bN
j9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lO
	aD = lN
	bd = lO
	be = L
	aE = H
	goto k
j5:
	if L&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		lM = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = lM
		*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(lM)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = y - lM
		R = s
		aF = H
		goto g
	}
	aD = 63
	bd = y
	be = 1
	aE = H
	goto k
j6:
	lN = gB + cv<<10 - 56613888
	goto j7
j8:
	lO = y + 2
	goto j9
j3:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(X+bN<<1))))
	gD = y + 2
	if base.B2i32(cr&base.B2i32(gD < s) == 0)|base.B2i32(gC&64512 != 55296) != 0 {
		bc = gC
		cw = gD
		goto bY
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(X+gD<<1))))
	if tD&64512 != 56320 {
		bc = gC
		cw = gD
		goto bY
	}
	bc = gC<<10 + tD - 56613888
	cw = y + 3
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	if bc == 33 {
		aD = bc
		bd = cw
		be = L
		aE = H
		goto k
	}
	if bc != 61 {
		tF = bc
		tG = cw
		goto j4
	}
	aD = bc
	bd = cw
	be = L
	aE = H
	goto k
jJ:
	if uint32(cq) < uint32(dQ) {
		goto ka
	}
	tN = 1
	gE = y + tN
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(X+y<<(uint(tN)%32)))))
	if base.B2i32(cr&base.B2i32(gE < s) == 0)|base.B2i32(gF&64512 != 55296) != 0 {
		gG = gF
		gH = gE
		goto bZ
	}
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(X+gE<<1))))
	if tO&64512 != 56320 {
		gG = gF
		gH = gE
		goto bZ
	}
	gG = gF<<10 + tO - 56613888
	gH = y + 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gH
	aD = gG
	bd = gH
	be = L
	aE = H
	goto k
ka:
	if L&1 != 0 {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	tJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tJ
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(tJ)
	tK = -1
	if 65535 < uint32(Y) {
		goto kc
	}
	tL = tK
kd:
	if Y == 2097152 {
		goto ke
	}
	tM = tL
kf:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = tM + y
	R = s
	aF = H
	goto g
kb:
	gI = Y
	gJ = y
	gK = 1
	goto ap
kc:
	tL = -2
	goto kd
ke:
	tM = tK
	goto kf
jE:
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(cq) < uint32(Dg) {
		goto kg
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	tP = 0
	lQ = 1
	gL = bF + lQ
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(tQ+bF<<(uint(lQ)%32)))))
	if base.B2i32((Dj|base.B2i32(Dk&144 != tP))&lQ == tP)|base.B2i32(R <= gL)|base.B2i32(gM&64512 != 55296) != 0 {
		lR = gL
		lS = gM
		goto b0
	}
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(tQ+gL<<1))))
	if tR&64512 != 56320 {
		lR = gL
		lS = gM
		goto b0
	}
	lR = bF + 2
	lS = gM<<10 + tR - 56613888
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lR
	goto aq
kg:
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Dh != 0 {
		goto aq
	}
	Di = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Di)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	lP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lP
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(lP)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF - lP
	goto aq
hu:
	Do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Do) {
		goto kh
	}
	tX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(tX+az<<1))))
	if d0 <= h {
		gN = d1
		gO = h
		goto ar
	}
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	tY = 0
	if base.B2i32((Dr|base.B2i32(Ds&144 != tY))&1 == tY)|base.B2i32(d1&64512 != 55296) != 0 {
		gN = d1
		gO = h
		goto ar
	}
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(tX+h<<1))))
	if tZ&64512 != 56320 {
		gN = d1
		gO = h
		goto ar
	}
	gN = d1<<10 + tZ - 56613888
	gO = h + 1
ar:
	t2 = gN
	t3 = gO
	goto bv
kh:
	lT = 0
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Dp != 0 {
		bO = lT
		bf = lT
		goto i
	}
	tS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tS
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(tS)
	Dq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Dq)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	tT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	tU = -1
	if 65535 < uint32(tT) {
		goto ki
	}
	tV = tU
kj:
	if tT == 2097152 {
		goto kk
	}
	tW = tV
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = tW + az
	bO = 0
	bf = lT
	goto i
ki:
	tV = -2
	goto kj
kk:
	tW = tU
	goto kl
hk:
	gQ = g
km:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Du = *(*int32)(unsafe.Add(a, uint32(gQ+16)))
	if Du == 1 {
		goto kn
	}
ko:
	t6 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if t6 != 0 {
		gQ = t6
		goto km
	}
kp:
	Dv = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Dv)
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = Dw
	t = f
	i = e
	u = g
	v = p
	goto c
kn:
	t5 = *(*int32)(unsafe.Add(a, uint32(gQ+24)))
	if base.B2i32(bf == t5)|base.B2i32(t5 < bf) != 0 {
		goto kp
	}
	goto ko
kq:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if lY <= gR {
		Z = lY
		aG = gR
		goto A
	}
	DD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(DD+gR<<1))))
	if DE&65534 != 56 {
		Z = lY
		aG = gR
		goto A
	}
	DF = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(DF)
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gS = lZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if gT <= gS {
		goto hd
	}
	DG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(DG) {
		goto kr
	}
	ug = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(ug+gS<<1))))
	d3 = lZ + 2
	if gT <= d3 {
		gU = d2
		gV = d3
		goto as
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	uh = 0
	if base.B2i32((DK|base.B2i32(DL&144 != uh))&1 == uh)|base.B2i32(d2&64512 != 55296) != 0 {
		gU = d2
		gV = d3
		goto as
	}
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(ug+d3<<1))))
	if ui&64512 != 56320 {
		gU = d2
		gV = d3
		goto as
	}
	gU = d2<<10 + ui - 56613888
	gV = lZ + 3
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gV
	DM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = DM
	t = f
	i = e
	u = g
	v = p
	goto c
hl:
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if Dy&1 == 0 {
		goto kq
	}
	goto hm
hn:
	t9 = -2
	goto ho
hp:
	ua = t8
	goto hq
kr:
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if DH != 0 {
		goto y
	}
	ub = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ub
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ub)
	DI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(DI)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gT
	uc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	ud = -1
	if 65535 < uint32(uc) {
		goto ks
	}
	ue = ud
kt:
	if uc == 2097152 {
		goto ku
	}
	uf = ue
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = uf + gS
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = DJ
	t = f
	i = e
	u = g
	v = p
	goto c
ks:
	ue = -2
	goto kt
ku:
	uf = ud
	goto kv
he:
	DN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(DN) {
		goto kw
	}
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	uo = 0
	l1 = 1
	gW = aG + l1
	up = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(up+aG<<(uint(l1)%32)))))
	if base.B2i32((DQ|base.B2i32(DR&144 != uo))&l1 == uo)|base.B2i32(Z <= gW)|base.B2i32(gX&64512 != 55296) != 0 {
		l2 = gW
		l3 = gX
		goto b1
	}
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(up+gW<<1))))
	if uq&64512 != 56320 {
		l2 = gW
		l3 = gX
		goto b1
	}
	l2 = aG + 2
	l3 = gX<<10 + uq - 56613888
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	l4 = l2
	goto hf
kw:
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if DO != 0 {
		goto kx
	}
	uj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = uj
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(uj)
	DP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(DP)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	uk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	ul = -1
	if 65535 < uint32(uk) {
		goto ky
	}
	um = ul
kz:
	if uk == 2097152 {
		goto kA
	}
	un = um
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = un + aG
	cx = Z
	goto bt
kx:
	cx = aG
	goto bt
ky:
	um = -2
	goto kz
kA:
	un = ul
	goto kB
bu:
	DZ = m.G0
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cy < aa {
		goto kC
	}
	Ee = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ee)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 1
s:
	Eg = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Eg)
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = Eh
	t = f
	i = e
	u = g
	v = p
	goto c
hg:
	uy = -2
	goto hh
hi:
	uz = ux
	goto hj
kD:
	Ef = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ef)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 1
	goto s
kC:
	D0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l5 = base.B2i32(uint32(D0) <= uint32(DZ))
	if l5 == 0 {
		goto kE
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	uE = 0
	l6 = 1
	g0 = cy + l6
	uF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(uF+cy<<(uint(l6)%32)))))
	if base.B2i32((D3|base.B2i32(D4&144 != uE))&l6 == uE)|base.B2i32(aa <= g0)|base.B2i32(g1&64512 != 55296) != 0 {
		g2 = g1
		g3 = g0
		goto b2
	}
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(uF+g0<<1))))
	if uG&64512 != 56320 {
		g2 = g1
		g3 = g0
		goto b2
	}
	g2 = g1<<10 + uG - 56613888
	g3 = cy + 2
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = g2
	bP = g3
kF:
	if g4&-8 != 48 {
		goto at
	}
	if aa <= bP {
		goto kD
	}
	if l5 == 0 {
		goto kG
	}
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	uH = 0
	l8 = 1
	g5 = bP + l8
	uI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(uI+bP<<(uint(l8)%32)))))
	if base.B2i32((D7|base.B2i32(D8&144 != uH))&l8 == uH)|base.B2i32(aa <= g5)|base.B2i32(g6&64512 != 55296) != 0 {
		g7 = g6
		g8 = g5
		goto b3
	}
	uJ = int32(*(*uint16)(unsafe.Add(a, uint32(uI+g5<<1))))
	if uJ&64512 != 56320 {
		g7 = g6
		g8 = g5
		goto b3
	}
	g7 = g6<<10 + uJ - 56613888
	g8 = bP + 2
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8
	uK = g7
	cz = g8
kH:
	if base.B2i32(uK&-8 != 48)|base.B2i32(31 < uint32((gZ-48)<<3+g4-48)) != 0 {
		goto at
	}
	if cz < aa {
		goto kI
	}
	Ed = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ed)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 1
at:
	goto s
kE:
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if D1 != 0 {
		goto kJ
	}
	D2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(D2)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	uA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = uA
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(uA)
	uB = -1
	if 65535 < uint32(gZ) {
		goto kK
	}
	uC = uB
kL:
	if gZ == 2097152 {
		goto kM
	}
	uD = uC
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = uD + cy
	goto s
kJ:
	g4 = gZ
	bP = cy
	goto kF
kK:
	uC = -2
	goto kL
kM:
	uD = uB
	goto kN
kG:
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if D5 == 0 {
		D6 = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(D6)
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		l7 = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l7
		*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(l7)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP - l7
		goto s
	}
	uK = g4
	cz = bP
	goto kH
kI:
	if l5 == 0 {
		goto kO
	}
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	uL = 0
	ma = 1
	g9 = cz + ma
	uM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(uM+cz<<(uint(ma)%32)))))
	if base.B2i32((Eb|base.B2i32(Ec&144 != uL))&ma == uL)|base.B2i32(aa <= g9)|base.B2i32(ha&64512 != 55296) != 0 {
		mb = g9
		mc = ha
		goto b4
	}
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(uM+g9<<1))))
	if uN&64512 != 56320 {
		mb = g9
		mc = ha
		goto b4
	}
	mb = cz + 2
	mc = ha<<10 + uN - 56613888
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mb
	goto s
kO:
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if D9 != 0 {
		goto at
	}
	Ea = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ea)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	l9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l9
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(l9)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz - l9
	goto s
kP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	if cA != 63 {
		h2 = cA
		h3 = I
		goto w
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	hd = 63
	if l <= I {
		bl = I
		aS = hd
		goto l
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(q+I<<1))))
	aH = bg + 2
	uQ = base.B2i32(aH < l) & S & base.B2i32(bh&64512 == 55296)
	if uQ == 0 {
		d4 = bh
		goto b5
	}
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(q+aH<<1))))
	if uR&64512 != 56320 {
		d4 = bh
		goto b5
	}
	d4 = bh<<10 + uR - 56613888
b5:
	al = 0
	d5 = 1
	switch d4 - 33 {
	case 0:
		cG = aH
		eg = I
		hA = aj
		hB = al
		hC = al
		hD = d5
		goto K
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		bl = I
		aS = hd
		goto l
	case 12:
		goto kQ
	case 25:
		cI = aH
		ei = I
		hQ = aj
		hR = al
		hS = d5
		goto L
	case 27:
		bR = bh
		bS = aH
		hk = I
		hl = aj
		aL = al
		hm = al
		aM = d5
		goto M
	case 28:
		cH = aH
		eh = I
		hI = aj
		hJ = al
		hK = al
		hL = d5
		goto N
	default:
	}
	uS = d4 - 105
	if 10 < uint32(uS) {
		bl = I
		aS = hd
		goto l
	}
	if int32(1)<<(uint(uS)%32)&1041 != 0 {
		he = bh
		hf = aH
		uY = I
		uZ = d4
		mj = d5
		goto b6
	}
	bl = I
	aS = hd
l:
	if ak&1 == 0 {
		ws = bl
		wt = aS
		goto aO
	}
	ek = aS
O:
	if ak&1 != 0 {
		j = e
		goto a
	}
	v0 = ek
	goto aP
d4:
	Ep = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Ep) {
		goto kR
	}
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	uP = 0
	S = Er | base.B2i32(Es&144 != uP)
	me = 1
	I = bg + me
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(q+bg<<(uint(me)%32)))))
	if base.B2i32(S&me == uP)|base.B2i32(l <= I)|base.B2i32(cA&64512 != 55296) != 0 {
		goto kP
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(q+I<<1))))
	Et = base.B2i32(hc&64512 == 56320)
	if hc&64512 == 56320 {
		goto kS
	}
	mf = cA
kT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mf
	if hc&64512 == 56320 {
		goto kU
	}
	mg = I
kV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mg
	h2 = mf
	h3 = mg
	goto w
kR:
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Eq == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
		md = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = md
		*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(md)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg - md
		mh = l
		goto d5
	}
	h2 = 40
	h3 = bg
	goto w
kS:
	mf = hc + cA<<10 - 56613888
	goto kT
kU:
	mg = bg + 2
	goto kV
b7:
	bn = vY
	bT = vZ
	bU = 17
	goto h
t:
	ek = cJ
	goto O
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hX
	if ak&1 == 0 {
		vY = ej
		vZ = hX
		goto b7
	}
	cJ = ej
	goto t
b8:
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(q+mv<<1))))
	if vW&64512 != 56320 {
		ej = mu
		hX = mv
		goto au
	}
	vX = vV + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vX
	mw = mu<<10 + vW - 56613888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mw
	if ak&1 != 0 {
		cJ = mw
		goto t
	}
	vY = mw
	vZ = vX
	goto b7
b9:
	m.StepsLeft = c - 1
	Fn624(m, 8518415, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if aQ|aP&255 == 0 {
		goto kW
	}
	vS = 0
	if aO == vS {
		mT = aR
		mU = as
		mV = vS
		goto X
	}
	vT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 32766 < vT {
		goto kX
	}
	vU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vT + vU
	m.StepsLeft = c - 1
	Ez = Fn4262(m, b)
	a = m.M
	c = m.StepsLeft
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if EA != 0 {
		j = e
		goto a
	}
	mT = vU
	mU = as
	mV = Ez
	goto X
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(hQ)
	if cI < l {
		goto kY
	}
	vM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(vM)
	vN = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = vN
	vO = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vO
	vP = vN
	vQ = vO
	vR = vM
kZ:
	ac = vP
	aO = vR
	as = hb
	at = vQ
	aP = hR
	aQ = hS
	aR = 4
	goto e
ca:
	if ak&1 != 0 {
		cJ = mt
		goto t
	}
	bn = mt
	bT = vJ
	bU = 16
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(hI)
	if cH < l {
		goto k0
	}
	Ey = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ey)
	vH = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = vH
	ms = vH
	hP = l + 1
k1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hP
	if hK == 0 {
		goto k2
	}
	mt = ms
	vJ = hP
	goto ca
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(hA)
	if cG < l {
		goto k3
	}
	Ex = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ex)
	vD = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = vD
	mq = vD
	hH = l + 1
k4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hH
	if hC == 0 {
		goto k5
	}
	mt = mq
	vJ = hH
	goto ca
M:
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(hl)
	if base.B2i32(S&base.B2i32(bS < l) == 0)|base.B2i32(bR&64512 != 55296) != 0 {
		ef = bR
		ab = bS
		goto cb
	}
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(q+bS<<1))))
	if vh&64512 != 56320 {
		ef = bR
		ab = bS
		goto cb
	}
	ef = bR<<10 + vh - 56613888
	ab = hk + 2
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	if hm != 0 {
		goto k6
	}
	if ab < l {
		goto k7
	}
	Ew = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Ew)
	vz = 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = vz
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(hz)
	vA = l + hz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vA
	ac = vz
	aO = hz
	as = hb
	at = vA
	aP = aL
	aQ = aM
	aR = hz
	goto e
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d9
	switch uZ - 105 {
	case 0:
		ea = 1
		goto av
	default:
		goto b9
	case 4:
		goto k8
	case 10:
		goto k9
	}
cd:
	hg = he
	d9 = hf
	goto cc
la:
	if uV == 0 {
		ej = bi
		hX = aI
		goto au
	}
	mu = bi
	mv = aI
	vV = N
	goto b8
b6:
	if base.B2i32(S&base.B2i32(hf < l) == 0)|base.B2i32(he&64512 != 55296) != 0 {
		goto cd
	}
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(q+hf<<1))))
	if u0&64512 != 56320 {
		goto cd
	}
	hg = he<<10 + u0 - 56613888
	d9 = uY + 2
	goto cc
kQ:
	if uQ == 0 {
		goto ce
	}
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(q+aH<<1))))
	if uT&64512 != 56320 {
		goto ce
	}
	d6 = bh<<10 + uT - 56613888
	N = bg + 3
lb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	if l <= N {
		bl = N
		aS = d6
		goto l
	}
	uU = 1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(q+N<<(uint(uU)%32)))))
	aI = N + uU
	uV = S & base.B2i32(aI < l) & base.B2i32(bi&64512 == 55296)
	if uV == 0 {
		d7 = bi
		goto cf
	}
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(q+aI<<1))))
	if uW&64512 != 56320 {
		d7 = bi
		goto cf
	}
	d7 = bi<<10 + uW - 56613888
cf:
	mi = 1
	d8 = 0
	switch d7 - 33 {
	case 0:
		cG = aI
		eg = N
		hA = aj
		hB = al
		hC = mi
		hD = d8
		goto K
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		bl = N
		aS = d6
		goto l
	case 12:
		goto la
	case 25:
		cI = aI
		ei = N
		hQ = aj
		hR = al
		hS = d8
		goto L
	case 27:
		bR = bi
		bS = aI
		hk = N
		hl = aj
		aL = al
		hm = mi
		aM = d8
		goto M
	case 28:
		cH = aI
		eh = N
		hI = aj
		hJ = al
		hK = mi
		hL = d8
		goto N
	default:
	}
	uX = d7 - 105
	if base.B2i32(10 < uint32(uX))|base.B2i32(int32(1)<<(uint(uX)%32)&1041 == 0) != 0 {
		bl = N
		aS = d6
		goto l
	}
	he = bi
	hf = aI
	uY = N
	uZ = d7
	mj = d8
	goto b6
ce:
	d6 = bh
	N = aH
	goto lb
av:
	if l <= d9 {
		bl = d9
		aS = hg
		goto l
	}
	if mj != 0 {
		goto lc
	}
	u1 = aj & (ea ^ -1)
ld:
	ar = d9
	u2 = hg
	am = u1
	an = ea
	bQ = mj
le:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u3 = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(q+ar<<(uint(u3)%32)))))
	aJ = ar + u3
	u4 = S & base.B2i32(aJ < l) & base.B2i32(bj&64512 == 55296)
	if u4 == 0 {
		eb = bj
		goto cg
	}
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(q+aJ<<1))))
	if u5&64512 != 56320 {
		eb = bj
		goto cg
	}
	eb = bj<<10 + u5 - 56613888
cg:
	u6 = eb - 105
	if int32(1)<<(uint(u6)%32)&1041 != 0 {
		goto lf
	}
	u7 = 0
lg:
	if u7 != 0 {
		hh = bj
		hi = aJ
		vd = ar
		ve = eb
		mk = bQ
		goto ch
	}
	cB = 1
	switch eb - 33 {
	case 0:
		cG = aJ
		eg = ar
		hA = am
		hB = an
		hC = cB
		hD = bQ
		goto K
	default:
		hj = ar
		ee = u2
	case 12:
		goto lh
	case 25:
		cI = aJ
		ei = ar
		hQ = am
		hR = an
		hS = bQ
		goto L
	case 27:
		bR = bj
		bS = aJ
		hk = ar
		hl = am
		aL = an
		hm = cB
		aM = bQ
		goto M
	case 28:
		cH = aJ
		eh = ar
		hI = am
		hJ = an
		hK = cB
		hL = bQ
		goto N
	}
aw:
	if ak&1 != 0 {
		ek = ee
		goto O
	}
	ws = hj
	wt = ee
	goto aO
k9:
	ea = 32
	goto av
k8:
	ea = 4
	goto av
lc:
	u1 = aj | ea
	goto ld
ch:
	if base.B2i32(S&base.B2i32(hi < l) == 0)|base.B2i32(hh&64512 != 55296) != 0 {
		goto ci
	}
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(q+hi<<1))))
	if vf&64512 != 56320 {
		goto ci
	}
	cD = hh<<10 + vf - 56613888
	cE = vd + 2
li:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	switch ve - 105 {
	case 0:
		cF = 1
		goto ax
	default:
		goto b9
	case 4:
		goto lj
	case 10:
		goto lk
	}
lf:
	u7 = base.B2i32(uint32(u6) <= 10)
	goto lg
lh:
	if u4 == 0 {
		goto cj
	}
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(q+aJ<<1))))
	if u8&64512 != 56320 {
		goto cj
	}
	cC = bj<<10 + u8 - 56613888
	O = ar + 2
ll:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	if bQ != 0 {
		goto lm
	}
	if ak&1 != 0 {
		ek = cC
		goto O
	}
	mQ = O
	mR = cC
	mS = 17
	goto Y
cj:
	cC = bj
	O = aJ
	goto ll
ck:
	switch ec - 33 {
	case 0:
		cG = aK
		eg = O
		hA = am
		hB = an
		hC = cB
		hD = ed
		goto K
	default:
		hj = O
		ee = cC
		goto aw
	case 12:
		goto ln
	case 25:
		cI = aK
		ei = O
		hQ = am
		hR = an
		hS = ed
		goto L
	case 27:
		bR = bk
		bS = aK
		hk = O
		hl = am
		aL = an
		hm = cB
		aM = ed
		goto M
	case 28:
		cH = aK
		eh = O
		hI = am
		hJ = an
		hK = cB
		hL = ed
		goto N
	}
lm:
	if l <= O {
		hj = O
		ee = cC
		goto aw
	}
	u9 = 1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(q+O<<(uint(u9)%32)))))
	aK = O + u9
	va = S & base.B2i32(aK < l) & base.B2i32(bk&64512 == 55296)
	if va == 0 {
		ec = bk
		goto cl
	}
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(q+aK<<1))))
	if vb&64512 != 56320 {
		ec = bk
		goto cl
	}
	ec = bk<<10 + vb - 56613888
cl:
	ed = 0
	vc = ec - 105
	if 10 < uint32(vc) {
		goto ck
	}
	if int32(1)<<(uint(vc)%32)&1041 != 0 {
		hh = bk
		hi = aK
		vd = O
		ve = ec
		mk = ed
		goto ch
	}
	goto ck
ln:
	if va != 0 {
		mu = bk
		mv = aK
		vV = O
		goto b8
	}
	ej = bk
	hX = aK
	goto au
ci:
	cD = hh
	cE = hi
	goto li
ax:
	if cF&an != 0 {
		goto lo
	}
	if mk != 0 {
		goto lp
	}
	vg = am & (cF ^ -1)
lq:
	if cE < l {
		ar = cE
		u2 = cD
		am = vg
		an = cF | an
		bQ = mk
		goto le
	}
	hj = cE
	ee = cD
	goto aw
lj:
	cF = 4
	goto ax
lk:
	cF = 32
	goto ax
lo:
	if ak&1 != 0 {
		ek = cD
		goto O
	}
	mQ = cE
	mR = cD
	mS = 19
	goto Y
lp:
	vg = cF | am
	goto lq
k6:
	if ak&1 != 0 {
		cJ = ef
		goto t
	}
	bn = ef
	bT = ab
	bU = 16
	goto h
k7:
	ml = S ^ -1
	mm = 1
	aN = ab + mm
	mn = base.B2i32(l <= aN)
	vi = q + ab<<(uint(mm)%32)
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(vi))))
	vj = 0
	if base.B2i32((ml|mn|base.B2i32(hn&64512 != 55296))&mm == vj)|base.B2i32(hn != 61) == vj {
		goto lr
	}
	vq = S & base.B2i32(aN < l)
	mo = 0
	if base.B2i32(base.B2i32(vq == mo)|base.B2i32(hn&-1024 != 55296) == mo)|base.B2i32(hn != 33) == mo {
		goto ls
	}
	Ev = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(Ev)
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(vi))))
	if vq&base.B2i32(hw&64512 == 55296) == 0 {
		hx = hw
		hy = aN
		goto cm
	}
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(q+aN<<1))))
	if vx&64512 != 56320 {
		hx = hw
		hy = aN
		goto cm
	}
	hx = hw<<10 + vx - 56613888
	hy = ab + 2
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hy
	vy = 1
	ac = hx
	aO = vy
	as = hb
	at = hy
	aP = aL
	aQ = aM
	aR = vy
	goto e
lr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	if mn != 0 {
		vm = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(vm)
		vn = 2097152
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = vn
		vo = 1
		vp = l + vo
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = vp
		ac = vn
		aO = vm
		as = vo
		at = vp
		aP = aL
		aQ = aM
		aR = 2
		goto e
	}
	ho = ab + 2
	vk = 1
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(q+aN<<(uint(vk)%32)))))
	if (ml|base.B2i32(l <= ho))&vk|base.B2i32(hp&64512 != 55296) != 0 {
		hq = hp
		hr = ho
		goto cn
	}
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(q+ho<<1))))
	if vl&64512 != 56320 {
		hq = hp
		hr = ho
		goto cn
	}
	hq = hp<<10 + vl - 56613888
	hr = ab + 3
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hr
	ac = hq
	aO = 0
	as = 1
	at = hr
	aP = aL
	aQ = aM
	aR = 2
	goto e
ls:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	if mn != 0 {
		vt = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(vt)
		vu = 2097152
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = vu
		vv = 1
		vw = l + vv
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = vw
		ac = vu
		aO = vt
		as = vv
		at = vw
		aP = aL
		aQ = aM
		aR = 3
		goto e
	}
	hs = ab + 2
	vr = 1
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(q+aN<<(uint(vr)%32)))))
	if (ml|base.B2i32(l <= hs))&vr|base.B2i32(ht&64512 != 55296) != 0 {
		hu = ht
		hv = hs
		goto co
	}
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(q+hs<<1))))
	if vs&64512 != 56320 {
		hu = ht
		hv = hs
		goto co
	}
	hu = ht<<10 + vs - 56613888
	hv = ab + 3
co:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hv
	ac = hu
	aO = 0
	as = 1
	at = hv
	aP = aL
	aQ = aM
	aR = 3
	goto e
k3:
	hE = eg + 2
	vB = 1
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(q+cG<<(uint(vB)%32)))))
	if (S^-1|base.B2i32(l <= hE))&vB|base.B2i32(hF&64512 != 55296) != 0 {
		hG = hF
		mp = hE
		goto cp
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(q+hE<<1))))
	if vC&64512 != 56320 {
		hG = hF
		mp = hE
		goto cp
	}
	hG = hF<<10 + vC - 56613888
	mp = eg + 3
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hG
	mq = hG
	hH = mp
	goto k4
k5:
	vE = 0
	ac = mq
	aO = vE
	as = vE
	at = hH
	aP = hB
	aQ = hD
	aR = 3
	goto e
k0:
	hM = eh + 2
	vF = 1
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(q+cH<<(uint(vF)%32)))))
	if (S^-1|base.B2i32(l <= hM))&vF|base.B2i32(hN&64512 != 55296) != 0 {
		hO = hN
		mr = hM
		goto cq
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(q+hM<<1))))
	if vG&64512 != 56320 {
		hO = hN
		mr = hM
		goto cq
	}
	hO = hN<<10 + vG - 56613888
	mr = eh + 3
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	ms = hO
	hP = mr
	goto k1
k2:
	vI = 0
	ac = ms
	aO = vI
	as = vI
	at = hP
	aP = hJ
	aQ = hL
	aR = 2
	goto e
kY:
	hT = ei + 2
	vK = 1
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(q+cI<<(uint(vK)%32)))))
	if (S^-1|base.B2i32(l <= hT))&vK|base.B2i32(hU&64512 != 55296) != 0 {
		hV = hU
		hW = hT
		goto cr
	}
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(q+hT<<1))))
	if vL&64512 != 56320 {
		hV = hU
		hW = hT
		goto cr
	}
	hV = hU<<10 + vL - 56613888
	hW = ei + 3
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hW
	vP = hV
	vQ = hW
	vR = 0
	goto kZ
kW:
	if ak&1 != 0 {
		cJ = ac
		goto t
	}
	bn = ac
	bT = at
	bU = 20
	goto h
kX:
	if ak&1 != 0 {
		cJ = ac
		goto t
	}
	bn = ac
	bT = at
	bU = 21
	goto h
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25
	EU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(EU)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	EV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(EV)
	EW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	EX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EX
	wp = -1
	if 65535 < uint32(mP) {
		goto lt
	}
	wq = wp
lu:
	if mP == 2097152 {
		goto lv
	}
	wr = wq
lw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = EW + wr
	j = e
	goto a
dO:
	ER = m.G0
	bm = ER - 1056
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 8402548
	mO = bm + 32
	m.StepsLeft = c - 1
	Fn3720(m, mO, 8452071, bm+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(bm))) = mO
	ES = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	Fn973(m, ES, 8631474, bm)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = mO
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = c - 1
	EH = Fn2612(m, hY, 28)
	a = m.M
	c = m.StepsLeft
	mC = EH
	goto dN
x:
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if EP != 0 {
		j = e
		goto a
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mP = EQ
	goto aQ
lx:
	mJ = base.B2i32(uint32(wa) < uint32(wb))
	goto dU
dQ:
	mG = cL
	goto dR
dS:
	mH = mE
	mI = v8
	v9 = mG
ly:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wa = int32(*(*uint16)(unsafe.Add(a, uint32(mI))))
	wb = int32(*(*uint16)(unsafe.Add(a, uint32(mH))))
	if wa != wb {
		goto lx
	}
	wc = 2
	wd = v9 - 1
	if wd != 0 {
		mH = mH + wc
		mI = mI + wc
		v9 = wd
		goto ly
	}
	goto dT
dV:
	h1 = v6
	goto dW
dX:
	we = 4
	goto dY
lz:
	if uint32(wk) <= uint32(wj) {
		goto d3
	}
	goto x
dZ:
	mL = mK
	goto d0
d1:
	wi = mL
	mM = wh
	mN = mE
lA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(mN))))
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(mM))))
	if wj != wk {
		goto lz
	}
	wl = 2
	wm = wi - 1
	if wm != 0 {
		wi = wm
		mM = mM + wl
		mN = mN + wl
		goto lA
	}
	goto d2
lt:
	wq = -2
	goto lu
lv:
	wr = wp
	goto lw
dG:
	ww = -2
	goto dH
dI:
	wx = wv
	goto dJ
lB:
	m.StepsLeft = c - 1
	Fn6691(m, 8409047)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	m.StepsLeft = c - 1
	Fn6691(m, 8402548)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	m.StepsLeft = c - 1
	E2 = Fn2612(m, h4, 56)
	a = m.M
	c = m.StepsLeft
	mZ = E2
	goto dB
dD:
	wC = *(*int32)(unsafe.Add(a, uint32(g)+36))
	el = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 2 <= uint32(el) {
		goto lC
	}
	m0 = 0
	if el == m0 {
		wI = m0
		goto lD
	}
	wD = m0
	wE = wB
lE:
	wF = 3
	m1 = wC
	m2 = wE + wD<<(uint(wF)%32)
lF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Hn = *(*int64)(unsafe.Add(a, uint32(m1)))
	*(*int64)(unsafe.Add(a, uint32(m2))) = Hn
	wG = 8
	wH = m1 + wG
	if uint32(wH) < uint32(wC+el<<(uint(wF)%32)) {
		m1 = wH
		m2 = m2 + wG
		goto lF
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(z)+40))
	wI = Fb
lD:
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = wI + el
	goto dE
lC:
	m.StepsLeft = c - 1
	E8 = Fn4247(m, z+32, el)
	a = m.M
	c = m.StepsLeft
	if E8 == 0 {
		goto lB
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	Fa = *(*int32)(unsafe.Add(a, uint32(z)+36))
	wD = E9
	wE = Fa
	goto lE
dx:
	Fe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Fe) {
		goto lG
	}
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	wK = 0
	m4 = 1
	h7 = em + m4
	wL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(wL+em<<(uint(m4)%32)))))
	if base.B2i32((Fh|base.B2i32(Fi&144 != wK))&m4 == wK)|base.B2i32(h6 <= h7)|base.B2i32(h8&64512 != 55296) != 0 {
		m5 = h7
		m6 = h8
		goto cs
	}
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(wL+h7<<1))))
	if wM&64512 != 56320 {
		m5 = h7
		m6 = h8
		goto cs
	}
	m5 = em + 2
	m6 = h8<<10 + wM - 56613888
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m5
	Fj = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Fj)
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = Fk
	t = f
	i = e
	u = g
	v = p
	goto c
lG:
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Ff != 0 {
		goto dy
	}
	wJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(wJ)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	m3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = m3
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(m3)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = em - m3
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(wJ)
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = b
	A = Fg
	t = f
	i = e
	u = g
	v = p
	goto c
dv:
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Fo) {
		goto lH
	}
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	wO = 0
	m8 = 1
	ia = en + m8
	wP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(wP+en<<(uint(m8)%32)))))
	if base.B2i32((Fq|base.B2i32(Fr&144 != wO))&m8 == wO)|base.B2i32(h9 <= ia)|base.B2i32(ib&64512 != 55296) != 0 {
		m9 = ia
		na = ib
		goto ct
	}
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(wP+ia<<1))))
	if wQ&64512 != 56320 {
		m9 = ia
		na = ib
		goto ct
	}
	m9 = en + 2
	na = ib<<10 + wQ - 56613888
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = na
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m9
	Fs = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Fs)
	goto b
lH:
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Fp != 0 {
		goto dw
	}
	wN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(wN)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	m7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = m7
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(m7)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = en - m7
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(wN)
	goto b
du:
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(Fv) {
		goto lI
	}
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	wR = 0
	nc = 1
	id = eo + nc
	wS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(wS+eo<<(uint(nc)%32)))))
	if base.B2i32((Fy|base.B2i32(Fz&144 != wR))&nc == wR)|base.B2i32(ic <= id)|base.B2i32(ie&64512 != 55296) != 0 {
		nd = id
		ne = ie
		goto cu
	}
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(wS+id<<1))))
	if wT&64512 != 56320 {
		nd = id
		ne = ie
		goto cu
	}
	nd = eo + 2
	ne = ie<<10 + wT - 56613888
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ne
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nd
	goto W
lI:
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if Fw != 0 {
		goto W
	}
	Fx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(Fx)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	nb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = nb
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(nb)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo - nb
	goto W
ds:
	FH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(e) < uint32(FH) {
		goto lJ
	}
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	wV = 0
	ng = 1
	ih = ep + ng
	wW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(wW+ep<<(uint(ng)%32)))))
	if base.B2i32((FK|base.B2i32(FL&144 != wV))&ng == wV)|base.B2i32(ig <= ih)|base.B2i32(ii&64512 != 55296) != 0 {
		nh = ih
		ni = ii
		goto cv
	}
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(wW+ih<<1))))
	if wX&64512 != 56320 {
		nh = ih
		ni = ii
		goto cv
	}
	nh = ep + 2
	ni = ii<<10 + wX - 56613888
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ni
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nh
	goto V
lJ:
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if FI != 0 {
		goto V
	}
	FJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(FJ)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2097152
	nf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = nf
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(nf)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ep - nf
	goto V
lK:
	m.StepsLeft = c - 1
	Fn6691(m, 8487027)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	ij = nj + 1
	ik = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if ik == 0 {
		goto cw
	}
	FN = *(*int32)(unsafe.Add(a, uint32(g)+36))
	wY = FN + ik<<3
	FO = *(*int32)(unsafe.Add(a, uint32(wY-4)))
	if FO+1 != eq {
		goto cw
	}
	wZ = -2
	il = wY - 8
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im == wZ {
		goto lL
	}
	switch nj + 3 {
	case 0:
		in = wZ
		io = eq
		goto ay
	case 1:
		goto lM
	default:
	}
	if ij < im {
		goto lN
	}
	w0 = im
lO:
	if im == -1 {
		goto lP
	}
	w1 = w0
lQ:
	in = w1
	io = eq
ay:
	*(*int64)(unsafe.Add(a, uint32(il))) = base.I64_extend_i32_u(in) | base.I64_extend_i32_u(io)<<32
	goto aM
cw:
	FP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if FP == ik {
		goto lR
	}
	w2 = ik
lS:
	FS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(FS+w2<<3))) = base.I64_extend_i32_u(ij) | base.I64_extend_i32_u(eq)<<32
	FT = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = FT + 1
	goto aM
lL:
	yI = *(*int64)(unsafe.Add(a, uint32(il)))
	in = base.I32_wrap_i64(yI)
	io = base.I32_wrap_i64(int64(uint64(yI) >> 32))
	goto ay
lM:
	yJ = *(*int64)(unsafe.Add(a, uint32(il)))
	in = base.I32_wrap_i64(yJ)
	io = base.I32_wrap_i64(int64(uint64(yJ) >> 32))
	goto ay
lN:
	w0 = ij
	goto lO
lP:
	w1 = ij
	goto lQ
lR:
	m.StepsLeft = c - 1
	FQ = Fn4247(m, g+32, 1)
	a = m.M
	c = m.StepsLeft
	if FQ == 0 {
		goto lK
	}
	FR = *(*int32)(unsafe.Add(a, uint32(g)+40))
	w2 = FR
	goto lS
dn:
	w5 = -2
	goto do
dp:
	w6 = w4
	goto dq
aH:
	Hl = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(Hl)
	Hm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Hm + 1
	b = d
	f = t
	e = i
	g = u
	p = v
	goto b
aG:
	if i1 != 43 {
		F = i1
		goto d
	}
	G6 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if G6&1 == 0 {
		F = i1
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if eK < i2 {
		goto lT
	}
	Hc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Hc)
	yB = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = yB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i2 + 1
	F = yB
	goto d
de:
	G5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(G5)
	yw = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = yw
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eJ + 1
	F = yw
	goto d
df:
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	yt = 0
	nZ = 1
	iY = c0 + nZ
	yu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(yu+c0<<(uint(nZ)%32)))))
	if base.B2i32((G3|base.B2i32(G4&144 != yt))&nZ == yt)|base.B2i32(eJ <= iY)|base.B2i32(iZ&64512 != 55296) != 0 {
		i0 = iZ
		n0 = iY
		goto cx
	}
	yv = int32(*(*uint16)(unsafe.Add(a, uint32(yu+iY<<1))))
	if yv&64512 != 56320 {
		i0 = iZ
		n0 = iY
		goto cx
	}
	i0 = iZ<<10 + yv - 56613888
	n0 = c0 + 2
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n0
	F = i0
	goto d
dg:
	G2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(G2)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eJ
	ys = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ys
	nY = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nY
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(nY)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c0 - nY
	F = ys
	goto d
db:
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if GW&144 == 0 {
		goto lU
	}
lV:
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if GY != 0 {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14
	GZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(GZ)
	G1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i6 = G1
	goto aI
dc:
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if GT != 0 {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	GU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(GU)
	GV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i6 = GV
	goto aI
c1:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	et = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cN < et {
		goto lW
	}
	Gq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Gq)
	xp = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = xp
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = et + 1
	F = xp
	goto d
c0:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 1
	es = *(*int32)(unsafe.Add(a, uint32(d)+44))
	it = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if es < it {
		goto lX
	}
	Gk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Gk)
	xk = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = xk
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = it + 1
	F = xk
	goto d
cZ:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ip = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if !(er < ip) {
		Ge = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Ge)
		xf = 2097152
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = xf
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = ip + 1
		F = xf
		goto d
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(i) < uint32(F9) {
		goto lY
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	xc = 0
	no = 1
	iq = er + no
	xd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(xd+er<<(uint(no)%32)))))
	if base.B2i32((Gc|base.B2i32(Gd&144 != xc))&no == xc)|base.B2i32(ip <= iq)|base.B2i32(ir&64512 != 55296) != 0 {
		is = ir
		np = iq
		goto cy
	}
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(xd+iq<<1))))
	if xe&64512 != 56320 {
		is = ir
		np = iq
		goto cy
	}
	is = ir<<10 + xe - 56613888
	np = er + 2
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = is
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = np
	eI = is
	goto T
lY:
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if Ga == 0 {
		Gb = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Gb)
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = ip
		xb = 2097152
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = xb
		nn = 1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = nn
		*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(nn)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = er - nn
		F = xb
		goto d
	}
	F = 42
	goto d
lX:
	Gf = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(i) < uint32(Gf) {
		goto lZ
	}
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	xh = 0
	nr = 1
	iu = es + nr
	xi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(xi+es<<(uint(nr)%32)))))
	if base.B2i32((Gi|base.B2i32(Gj&144 != xh))&nr == xh)|base.B2i32(it <= iu)|base.B2i32(iv&64512 != 55296) != 0 {
		iw = iv
		ns = iu
		goto cz
	}
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(xi+iu<<1))))
	if xj&64512 != 56320 {
		iw = iv
		ns = iu
		goto cz
	}
	iw = iv<<10 + xj - 56613888
	ns = es + 2
cz:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = iw
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ns
	eI = iw
	goto T
lZ:
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if Gg != 0 {
		i1 = 43
		goto aG
	}
	Gh = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Gh)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = it
	xg = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = xg
	nq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nq
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(nq)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = es - nq
	F = xg
	goto d
lW:
	Gl = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(i) < uint32(Gl) {
		goto l0
	}
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	xm = 0
	nu = 1
	ix = cN + nu
	xn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(xn+cN<<(uint(nu)%32)))))
	if base.B2i32((Go|base.B2i32(Gp&144 != xm))&nu == xm)|base.B2i32(et <= ix)|base.B2i32(iy&64512 != 55296) != 0 {
		iz = iy
		nv = ix
		goto cA
	}
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(xn+ix<<1))))
	if xo&64512 != 56320 {
		iz = iy
		nv = ix
		goto cA
	}
	iz = iy<<10 + xo - 56613888
	nv = cN + 2
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = iz
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nv
	eI = iz
	goto T
l0:
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if Gm != 0 {
		c0 = cN
		eJ = et
		goto dd
	}
	Gn = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Gn)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = et
	xl = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = xl
	nt = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nt
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(nt)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN - nt
	F = xl
	goto d
c2:
	xr = -2
	goto c3
c4:
	xs = xq
	goto c5
cB:
	yp = 1
	iW = C + yp
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(E+C<<(uint(yp)%32)))))
	if base.B2i32(aT&base.B2i32(iW < o) == 0)|base.B2i32(iX&64512 != 55296) != 0 {
		nW = iX
		nX = iW
		goto cC
	}
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(E+iW<<1))))
	if yq&64512 != 56320 {
		nW = iX
		nX = iW
		goto cC
	}
	nW = iX<<10 + yq - 56613888
	nX = C + 2
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = nW
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nX
	goto m
cD:
	GL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(GL)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	yl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = yl
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(yl)
	ym = -1
	if 65535 < uint32(nV) {
		goto l1
	}
	yn = ym
l2:
	if nV == 2097152 {
		goto l3
	}
	yo = yn
l4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = yo + C
	goto m
l5:
	xG = 0
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	aT = GA | base.B2i32(GB&144 != xG)
	E = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	iE = iB
	bo = xx
	xH = xy
	nD = xG
	nE = ao
l6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	GC = base.I32_div_u_s(-2147483601-iE, int32(10))
	if GC < nD {
		goto l7
	}
	if o <= bo {
		nH = ao
		goto cE
	}
	if uint32(nx) <= uint32(iA) {
		goto l8
	}
	xN = 1
	if nE&xN != 0 {
		iH = iE
		nI = bo
		xS = xN
		goto cF
	}
	xO = bo
l9:
	iG = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iG
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(iG)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = xO - iG
	nH = iG
cE:
	xP = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = xP
	yj = xP
	yk = nH
ma:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C
	GJ = base.B2i32(C < o)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(GJ)
	if C < o {
		goto mb
	}
	goto S
cG:
	xy = iB - 48
	if uint32(xy) <= 9 {
		goto l5
	}
	nz = iB
	goto c8
mc:
	xu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ny = 1
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(xu+cO<<(uint(ny)%32)))))
	cQ = cO + ny
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	xv = 0
	if (Gs|base.B2i32(Gt&144 != xv))&ny == xv {
		cR = cP
		cS = cQ
		goto P
	}
	if o <= cQ {
		cR = cP
		cS = cQ
		goto P
	}
	if cP&64512 != 55296 {
		cR = cP
		cS = cQ
		goto P
	}
	xw = int32(*(*uint16)(unsafe.Add(a, uint32(xu+cQ<<1))))
	if xw&64512 != 56320 {
		cR = cP
		cS = cQ
		goto P
	}
	cR = cP<<10 + xw - 56613888
	cS = cO + 2
P:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cR
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cS
	iB = cR
	xx = cS
	goto cG
c6:
	nx = *(*int32)(unsafe.Add(a, uint32(d)+72))
	eu = base.B2i32(uint32(nx) <= uint32(iA))
	if uint32(nx) <= uint32(iA) {
		goto mc
	}
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if Gr != 0 {
		iB = nw
		xx = cO
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	xt = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = xt
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(xt)
	goto c7
c9:
	Gv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(iA) < uint32(Gv) {
		goto md
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	xD = 0
	nA = 1
	iC = C + nA
	xE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(xE+C<<(uint(nA)%32)))))
	if base.B2i32((Gy|base.B2i32(Gz&144 != xD))&nA == xD)|base.B2i32(o <= iC)|base.B2i32(iD&64512 != 55296) != 0 {
		nB = iC
		nC = iD
		goto cH
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(xE+iC<<1))))
	if xF&64512 != 56320 {
		nB = iC
		nC = iD
		goto cH
	}
	nB = C + 2
	nC = iD<<10 + xF - 56613888
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = nC
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nB
	goto m
md:
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if Gw != 0 {
		goto m
	}
	Gx = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Gx)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	xz = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = xz
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(xz)
	xA = -1
	if 65535 < uint32(nz) {
		goto me
	}
	xB = xA
mf:
	if nz == 2097152 {
		goto mg
	}
	xC = xB
mh:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = xC + C
	goto m
me:
	xB = -2
	goto mf
mg:
	xC = xA
	goto mh
az:
	yr = nU
	goto da
mi:
	if iI != 44 {
		goto mj
	}
	if o <= T {
		iV = ao
		goto Q
	}
	if eu == 0 {
		goto mk
	}
	xY = 1
	bW = T + xY
	xZ = 0
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(E+T<<(uint(xY)%32)))))
	if base.B2i32(aT&base.B2i32(bW < o) == xZ)|base.B2i32(cT&64512 != 55296) == xZ {
		goto ml
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bW
	if cT == 125 {
		goto mm
	}
	iO = cT
	nO = bW
mn:
	x0 = 0
	x1 = iO - 48
	if 9 < uint32(x1) {
		iP = iO
		iQ = x0
		cY = nO
		goto cI
	}
	x2 = iO
	nP = x0
	cU = nO
	x3 = x1
mo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	GF = base.I32_div_u_s(-2147483601-x2, int32(10))
	if GF < nP {
		goto mp
	}
	if o <= cU {
		iV = ao
		goto Q
	}
	x6 = 1
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(E+cU<<(uint(x6)%32)))))
	eH = cU + x6
	if base.B2i32(eH < o)&aT == 0 {
		goto mq
	}
	if eG&64512 != 55296 {
		bX = eG
		cX = eH
		goto aA
	}
	x7 = int32(*(*uint16)(unsafe.Add(a, uint32(E+eH<<1))))
	if x7&64512 != 56320 {
		bX = eG
		cX = eH
		goto aA
	}
	bX = eG<<10 + x7 - 56613888
	cX = cU + 2
aA:
	x8 = 10
	x9 = nP*x8 + x3
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cX
	ya = bX - 48
	if uint32(ya) < uint32(x8) {
		x2 = bX
		nP = x9
		cU = cX
		x3 = ya
		goto mo
	}
	iP = bX
	iQ = x9
	cY = cX
cI:
	if iP == 125 {
		goto mr
	}
	yg = iP
	yh = ao
ms:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C
	yi = base.B2i32(C < o)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(yi)
	if yi == 0 {
		goto S
	}
	if eu == 0 {
		goto mt
	}
	goto cB
cJ:
	goto mi
cF:
	xT = 10
	xU = nD*xT + xH
	xV = iH - 48
	if uint32(xV) < uint32(xT) {
		iE = iH
		bo = nI
		xH = xV
		nD = xU
		nE = xS
		goto l6
	}
	iI = iH
	T = nI
	iJ = xU
	goto cJ
l8:
	xQ = 1
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(E+bo<<(uint(xQ)%32)))))
	eA = bo + xQ
	if base.B2i32(eA < o)&aT == 0 {
		goto mu
	}
	if ez&64512 != 55296 {
		eB = ez
		eC = eA
		goto aB
	}
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(E+eA<<1))))
	if xR&64512 != 56320 {
		eB = ez
		eC = eA
		goto aB
	}
	eB = ez<<10 + xR - 56613888
	eC = bo + 2
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eC
	iH = eB
	nI = eC
	xS = nE
	goto cF
l7:
	xI = iE
	bV = bo
	nF = ao
mv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if o <= bV {
		nH = ao
		goto cE
	}
	if eu == 0 {
		goto mw
	}
	xK = 1
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(E+bV<<(uint(xK)%32)))))
	ew = bV + xK
	if base.B2i32(ew < o)&aT == 0 {
		goto mx
	}
	if ev&64512 != 55296 {
		ex = ev
		ey = ew
		goto aC
	}
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(E+ew<<1))))
	if xL&64512 != 56320 {
		ex = ev
		ey = ew
		goto aC
	}
	ex = ev<<10 + xL - 56613888
	ey = bV + 2
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ex
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ey
	iF = ex
	nG = ey
	xM = nF
my:
	if uint32(iF-48) < 10 {
		xI = iF
		bV = nG
		nF = xM
		goto mv
	}
	iI = iF
	T = nG
	iJ = 2147483647
	goto cJ
mw:
	xJ = 1
	if nF&xJ != 0 {
		iF = xI
		nG = bV
		xM = xJ
		goto my
	}
	xO = bV
	goto l9
mx:
	ex = ev
	ey = ew
	goto aC
mu:
	eB = ez
	eC = eA
	goto aB
Q:
	yf = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = yf
	yg = yf
	yh = iV
	goto ms
u:
	*(*int32)(unsafe.Add(a, uint32(i+60))) = iJ
	*(*int32)(unsafe.Add(a, uint32(i+56))) = cZ
	nU = 1
	goto az
mm:
	if bW < o {
		goto mz
	}
	GI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(GI)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o + 1
	cZ = 2147483647
	goto u
aD:
	cZ = iJ
	goto u
mA:
	GH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(GH)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o + 1
	goto aD
mj:
	if iI != 125 {
		yj = iI
		yk = ao
		goto ma
	}
	if o <= T {
		goto mA
	}
	if eu == 0 {
		goto mB
	}
	xW = 1
	iK = T + xW
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(E+T<<(uint(xW)%32)))))
	if base.B2i32(aT&base.B2i32(iK < o) == 0)|base.B2i32(iL&64512 != 55296) != 0 {
		nK = iL
		nL = iK
		goto cK
	}
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(E+iK<<1))))
	if xX&64512 != 56320 {
		nK = iL
		nL = iK
		goto cK
	}
	nK = iL<<10 + xX - 56613888
	nL = T + 2
cK:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = nK
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nL
	goto aD
mB:
	if ao&1 != 0 {
		cZ = iJ
		goto u
	}
	GD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(GD)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	nJ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = nJ
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(nJ)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T - nJ
	goto aD
mr:
	if cY < o {
		goto mC
	}
	GG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(GG)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o + 1
	cZ = iQ
	goto u
mD:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C
	yb = base.B2i32(C < o)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(yb)
	if yb == 0 {
		goto S
	}
	goto m
mk:
	if ao&1 != 0 {
		goto mD
	}
	iM = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iM
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T - iM
	iV = iM
	goto Q
ml:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(E+bW<<1))))
	GE = base.B2i32(iN&64512 == 56320)
	if iN&64512 == 56320 {
		goto mE
	}
	nM = cT
mF:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = nM
	if iN&64512 == 56320 {
		goto mG
	}
	nN = bW
mH:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nN
	iO = nM
	nO = nN
	goto mn
mE:
	nM = iN + cT<<10 - 56613888
	goto mF
mG:
	nN = T + 2
	goto mH
mp:
	eD = cU
mI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if o <= eD {
		iV = ao
		goto Q
	}
	x4 = 1
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(E+eD<<(uint(x4)%32)))))
	eF = eD + x4
	if base.B2i32(eF < o)&aT == 0 {
		goto mJ
	}
	if eE&64512 != 55296 {
		cV = eE
		cW = eF
		goto aE
	}
	x5 = int32(*(*uint16)(unsafe.Add(a, uint32(E+eF<<1))))
	if x5&64512 != 56320 {
		cV = eE
		cW = eF
		goto aE
	}
	cV = eE<<10 + x5 - 56613888
	cW = eD + 2
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cW
	if uint32(cV-48) < 10 {
		eD = cW
		goto mI
	}
	iP = cV
	iQ = 2147483647
	cY = cW
	goto cI
mJ:
	cV = eE
	cW = eF
	goto aE
mq:
	bX = eG
	cX = eH
	goto aA
mC:
	yc = 1
	iR = cY + yc
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(E+cY<<(uint(yc)%32)))))
	if base.B2i32(aT&base.B2i32(iR < o) == 0)|base.B2i32(iS&64512 != 55296) != 0 {
		nQ = iS
		nR = iR
		goto cL
	}
	yd = int32(*(*uint16)(unsafe.Add(a, uint32(E+iR<<1))))
	if yd&64512 != 56320 {
		nQ = iS
		nR = iR
		goto cL
	}
	nQ = iS<<10 + yd - 56613888
	nR = cY + 2
cL:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = nQ
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nR
	cZ = iQ
	goto u
mz:
	iT = T + 2
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(E+bW<<1))))
	if base.B2i32(aT&base.B2i32(iT < o) == 0)|base.B2i32(iU&64512 != 55296) != 0 {
		nS = iU
		nT = iT
		goto cM
	}
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(E+iT<<1))))
	if ye&64512 != 56320 {
		nS = iU
		nT = iT
		goto cM
	}
	nS = iU<<10 + ye - 56613888
	nT = T + 3
cM:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = nS
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nT
	cZ = 2147483647
	goto u
mt:
	if yh&1 != 0 {
		nU = 0
		goto az
	}
	nV = yg
	goto cD
mb:
	if eu != 0 {
		goto cB
	}
	if yk&1 != 0 {
		nU = 0
		goto az
	}
	nV = yj
	goto cD
l1:
	yn = -2
	goto l2
l3:
	yo = ym
	goto l4
lU:
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if GX&1 == 0 {
		b = d
		f = t
		e = i
		g = u
		p = v
		goto b
	}
	goto lV
lT:
	G7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(i) < uint32(G7) {
		goto mK
	}
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	Hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	yy = 0
	n2 = 1
	i3 = eK + n2
	yz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(yz+eK<<(uint(n2)%32)))))
	if base.B2i32((Ha|base.B2i32(Hb&144 != yy))&n2 == yy)|base.B2i32(i2 <= i3)|base.B2i32(i4&64512 != 55296) != 0 {
		i5 = i4
		n3 = i3
		goto cN
	}
	yA = int32(*(*uint16)(unsafe.Add(a, uint32(yz+i3<<1))))
	if yA&64512 != 56320 {
		i5 = i4
		n3 = i3
		goto cN
	}
	i5 = i4<<10 + yA - 56613888
	n3 = eK + 2
cN:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i5
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n3
	F = i5
	goto d
mK:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if G8 == 0 {
		G9 = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(G9)
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = i2
		yx = 2097152
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = yx
		n1 = 1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = n1
		*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(n1)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = eK - n1
		F = yx
		goto d
	}
	F = 43
	goto d
dh:
	Hf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Hf != 1 {
		goto aH
	}
	goto di
dj:
	yD = -2
	goto dk
dl:
	yE = yC
	goto dm
}
func Fn7431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, cg, t, V, aR, aS, aT, ch, y, W, aU, aV, aW, aX, X, aY int32
	var aZ, Y, a0, z, Z, ci, aa, cj, ck, ab, a1, cl, a2, a3, cm, j int32
	var ac, ad, ae, cn, co, a4, a5, cp, cq, a6, a7, af, ag, ah, a8, cr int32
	var d, cs, a9, ct, cu, cv, ba, cw, e, cx, bb, cy, cz, cA, cB, k int32
	var ai, aj, cC, cD, bc, ak, al, cE, l, am, an, cF, cG, bd, ao, ap int32
	var cH, n, aq, ar, cI, cJ, be, as, at, cK, o, au, av, cL, cM, bf int32
	var aw, ax, H, cN, bg, f, cO, cP, u, bh, bi, bj, bk, bl, bm, cQ int32
	var ay, v, bn, A, bo, cR, cS, az, bp, bq, I, cT, cU, B, cV, br int32
	var g, cW, cX, w, bs, bt, bu, bv, bw, bx, cY, aA, x, by, J, bz int32
	var bA, K, cZ, c0, c1, p, aB, aC, bB, c2, c3, bC, bD, c4, c5, bE int32
	var bF, aD, aE, aF, c6, q, aG, aH, bG, c7, c8, c9, bH, da, db, bI int32
	var bJ, aI, aJ, aK, dc, h, dd, i, bK, C, de, df, D, dg, L, N int32
	var aL, aM, bL, dh, di, bM, dj, dk, dl, O, P, aN, aO, bN, dm, dn int32
	var bO, do, dp, bP, Q, dq, dr, ds, bQ, c int32
	var R, S, dt, E, bR, bS, du, aP, bT, bU, T, U, dv, bV, bW, dw int64
	var dx, bX, dy, bY, dz, bZ, dA, b0, r, b1, b2, b3, s, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, dB int64
	var cd, dC, ce, cf, F, G float64
	aQ = 0
	cg = m.G0
	t = cg - 32
	m.G0 = t
	V = 1
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = base.I32_wrap_i64(int64(uint64(R) >> 1))
	if uint64(R&510) < 238 {
		goto H
	}
	aS = aR
I:
	switch aS&255 - 111 {
	case 0:
		goto J
	default:
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	case 16:
		goto N
	}
O:
	bQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 402, bQ, 3)
	a = m.M
	b = m.StepsLeft
	c = bQ
a:
	m.G0 = t + 32
	m.StepsLeft = b
	return c
J:
	if base.I32_wrap_i64(R)&1 != 0 {
		goto l
	}
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if dv<<32 != -532575944704 {
		goto l
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 390, a2, 3)
	a = m.M
	b = m.StepsLeft
	c = a2
	goto a
K:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(U) <= 18446743536838639615 {
		goto P
	}
	m.StepsLeft = b - 1
	cl = Fn1672(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	c = cl
	goto a
L:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(T) <= 18446743536838639615 {
		goto Q
	}
	m.StepsLeft = b - 1
	ck = Fn1672(m, l0, l1, t+24)
	a = m.M
	b = m.StepsLeft
	dC = *(*float64)(unsafe.Add(a, uint32(t)+24))
	ab = ck
	ce = dC
R:
	*(*float32)(unsafe.Add(a, uint32(l3))) = base.F32_demote_f64(ce)
	a1 = 0
	if base.B2i32(l4 == a1)|base.B2i32(ab == a1) != 0 {
		c = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	c = 1
	goto a
M:
	m.StepsLeft = b - 1
	z = Fn5385(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Z != 0 {
		goto T
	}
	bU = 0
U:
	*(*int64)(unsafe.Add(a, uint32(l3))) = bU
	c = V
	goto a
N:
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	if S&-4294967296 == -541165879296 {
		goto V
	}
	if 18446743528248705024 <= uint64(S) {
		goto W
	}
	E = S
X:
	y = base.I32_wrap_i64(int64(uint64(E)>>52)) & 2047
	if base.B2i32(uint32(y) < 1023)|base.B2i32(1106 < uint32(y)) != 0 {
		goto Y
	}
	W = (y - 1023) & 65535
	aU = 52
	if 1076 <= uint32(y) {
		goto Z
	}
	bR = int64(uint64(E) >> (uint(base.I64_extend_i32_u(aU-W)) % 64))
aa:
	aV = base.I32_wrap_i64(bR)
	aW = 1
	aX = aW << (uint(W) % 32)
	if uint32(y) < 1055 {
		goto ab
	}
	X = aV
ac:
	if E < 0 {
		goto ad
	}
	aY = X
ae:
	aZ = aY
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aZ
ag:
	Y = 1
ah:
	a0 = 0
	if base.B2i32(l4 == a0)|base.B2i32(Y == a0) != 0 {
		c = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	c = 1
	goto a
H:
	aS = 111
	goto I
V:
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(S)
	goto ag
W:
	aT = 0
	m.StepsLeft = b - 1
	ch = Fn1672(m, l0, l1, t+24)
	a = m.M
	b = m.StepsLeft
	if ch == aT {
		Y = aT
		goto ah
	}
	dt = *(*int64)(unsafe.Add(a, uint32(t)+24))
	E = dt
	goto X
Y:
	aZ = 0
	goto af
Z:
	bR = E << (uint(base.I64_extend_i32_u(W-aU)) % 64)
	goto aa
ab:
	X = int32(int64(aV&(aX-aW)) + int64(aX))
	goto ac
ad:
	aY = 0 - X
	goto ae
S:
	c = 0
	goto a
T:
	ci = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(Z) < 3 {
		goto ai
	}
	aa = ci
aj:
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	if Z != 1 {
		goto ak
	}
	aP = bS
al:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cj&8 != 0 {
		goto am
	}
	bT = aP
an:
	bU = bT
	goto U
ai:
	aa = z + 8
	goto aj
ak:
	du = int64(*(*uint32)(unsafe.Add(a, uint32(aa)+4)))
	aP = du<<32 | bS
	goto al
am:
	bT = 0 - aP
	goto an
Q:
	if uint64(T) < 18446743528248705024 {
		goto ao
	}
	cd = base.F64_convert_i32_s(base.I32_wrap_i64(T))
ap:
	ab = V
	ce = cd
	goto R
ao:
	cd = base.F64_reinterpret_i64(T)
	goto ap
P:
	if uint64(U) < 18446743528248705024 {
		goto aq
	}
	cf = base.F64_convert_i32_s(base.I32_wrap_i64(U))
ar:
	*(*float64)(unsafe.Add(a, uint32(l3))) = cf
	c = V
	goto a
aq:
	cf = base.F64_reinterpret_i64(U)
	goto ar
l:
	switch aR&255 - 100 {
	case 0:
	default:
		goto O
	case 6:
		goto as
	case 7:
		goto at
	case 8:
		goto au
	case 9:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 12:
		goto ay
	case 13:
		goto az
	case 14:
		goto aA
	case 15:
		goto aB
	case 16:
		goto aC
	}
	dc = m.G0
	h = dc - 16
	m.G0 = h
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25517672
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dd
	i = base.I32_wrap_i64(int64(uint64(R) >> 9))
	bK = h + 12
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	cc = cb & -4294967296
	if cc != -498216206336 {
		goto aD
	}
	C = base.I32_wrap_i64(cb)
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	D = *(*int32)(unsafe.Add(a, uint32(df)))
	if base.B2i32(base.B2i32(D == 25520512)|base.B2i32(D == 25520464) == 0)&base.B2i32(D != 25520488) != 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	L = *(*int32)(unsafe.Add(a, uint32(dg)))
	if L == i {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N != 0 {
		goto aE
	}
aF:
	aM = L
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aM {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bL != 0 {
		aM = bL
		goto aG
	}
h:
	if base.B2i32(D != 25515568)&base.B2i32(D != 25515592) != 0 {
		goto c
	}
	dB = *(*int64)(unsafe.Add(a, uint32(C+16)))
	if dB&7 != 6 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C - -64)))
	O = *(*int32)(unsafe.Add(a, uint32(dl)))
	if O == i {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P != 0 {
		goto aH
	}
m:
	aO = O
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aO {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if bN != 0 {
		aO = bN
		goto aI
	}
c:
	bP = 0
	m.StepsLeft = b - 1
	Fn1071(m, l0, 401, bP)
	a = m.M
	b = m.StepsLeft
	Q = bP
n:
	if Q == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dq
	if l4 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
o:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	m.G0 = h + 16
	c = Q
	goto a
as:
	c6 = m.G0
	q = c6 - 16
	m.G0 = q
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + 4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 25517672
	aH = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aG
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ca = b9 & -4294967296
	if ca == -532575944704 {
		bI = aQ
		goto p
	}
	if ca == -498216206336 {
		goto aJ
	}
aK:
	bH = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 400, bH, 3)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = bH
	aJ = db
	aK = da
q:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	m.G0 = q + 16
	c = aI
	goto a
at:
	c1 = m.G0
	p = c1 - 16
	m.G0 = p
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 25517672
	aC = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aB
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b8 = b7 & -4294967296
	if b8 == -532575944704 {
		bE = aQ
		goto r
	}
	if b8 == -498216206336 {
		goto aL
	}
aM:
	bD = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 399, bD, 3)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = bD
	aE = c5
	aF = c4
s:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	m.G0 = p + 16
	c = aD
	goto a
au:
	B = 0
	cV = m.G0
	br = 16
	g = cV - br
	m.G0 = g
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = 25517672
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cW
	cX = m.G0
	w = cX - br
	m.G0 = w
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	b4 = base.I64_rotl(s&-4294967296+541165879296, int64(31))
	if 6 < uint64(b4) {
		goto t
	}
	switch base.I32_wrap_i64(b4) - 1 {
	case 0:
		x = B
		goto d
	case 1, 2, 3:
		goto t
	case 4:
		goto aN
	case 5:
		goto aO
	default:
	}
	bs = base.I32_wrap_i64(s)
	if 0 <= bs-1073741824 {
		goto f
	}
	bt = 1
	x = bs<<(uint(bt)%32) | bt
d:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = x
	by = 1
aP:
	m.G0 = w + 16
	if by == 0 {
		K = B
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J == 0 {
		goto u
	}
	bz = 1
	switch J&(J<<(uint(bz)%32)^-1)&3 - bz {
	case 0:
		goto u
	default:
	case 2:
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 398, 0, 3)
	a = m.M
	b = m.StepsLeft
	K = B
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	m.G0 = g + 16
	c = K
	goto a
av:
	H = 0
	cN = m.G0
	bg = 16
	f = cN - bg
	m.G0 = f
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = 25517672
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cO
	cP = m.G0
	u = cP - bg
	m.G0 = u
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	b1 = base.I64_rotl(r&-4294967296+541165879296, int64(31))
	if 6 < uint64(b1) {
		goto v
	}
	switch base.I32_wrap_i64(b1) - 1 {
	case 0:
		v = H
		goto e
	case 1, 2, 3:
		goto v
	case 4:
		goto aR
	case 5:
		goto aS
	default:
	}
	bh = base.I32_wrap_i64(r)
	if 0 <= bh-1073741824 {
		goto g
	}
	bi = 1
	v = bh<<(uint(bi)%32) | bi
e:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = v
	bn = 1
aT:
	m.G0 = u + 16
	if bn == 0 {
		I = H
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A == 0 {
		goto k
	}
	bo = 1
	switch A&(A<<(uint(bo)%32)^-1)&3 - bo {
	case 0:
		goto k
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	az = *(*int32)(unsafe.Add(a, uint32(cS)))
	if base.B2i32(az == 25520512)|base.B2i32(az == 25520464)|base.B2i32(az == 25520488) != 0 {
		goto k
	}
aU:
	bp = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 397, bp, 3)
	a = m.M
	b = m.StepsLeft
	I = bp
j:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	m.G0 = f + 16
	c = I
	goto a
az:
	cK = m.G0
	o = cK - 16
	m.G0 = o
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = 25517672
	av = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = au
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	b0 = dA << 32
	if b0 != -532575944704 {
		goto aW
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = bf
	if l4 == bf {
		aw = au
		ax = av
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	aw = au
	ax = av
w:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	m.G0 = o + 16
	c = base.B2i32(b0 == -532575944704)
	goto a
aA:
	cH = m.G0
	n = cH - 16
	m.G0 = n
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 25517672
	ar = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aq
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bZ = dz << 32
	if bZ != -532575944704 {
		goto aX
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = be
	if l4 == be {
		as = aq
		at = ar
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	as = aq
	at = ar
x:
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	m.G0 = n + 16
	c = base.B2i32(bZ == -532575944704)
	goto a
aC:
	cE = m.G0
	l = cE - 16
	m.G0 = l
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 25517672
	an = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bY = dy << 32
	if bY != -532575944704 {
		goto aY
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = bd
	if l4 == bd {
		ao = am
		ap = an
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	ao = am
	ap = an
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	m.G0 = l + 16
	c = base.B2i32(bY == -532575944704)
	goto a
aB:
	cB = m.G0
	k = cB - 16
	m.G0 = k
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 25517672
	aj = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bX = dx << 32
	if bX != -532575944704 {
		goto aZ
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = bc
	if l4 == bc {
		ak = ai
		al = aj
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	ak = ai
	al = aj
z:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	m.G0 = k + 16
	c = base.B2i32(bX == -532575944704)
	goto a
aw:
	ba = 0
	cw = m.G0
	e = cw - 16
	m.G0 = e
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(e))) = 25517672
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cx
	m.StepsLeft = b - 1
	bb = Fn7049(m, l0, l1, e+12)
	a = m.M
	b = m.StepsLeft
	if bb == ba {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cy
	if l4 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
A:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	m.G0 = e + 16
	c = bb
	goto a
ax:
	a8 = 0
	cr = m.G0
	d = cr - 16
	m.G0 = d
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(d))) = 25517672
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cs
	m.StepsLeft = b - 1
	a9 = Fn7049(m, l0, l1, d+12)
	a = m.M
	b = m.StepsLeft
	if a9 == a8 {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ct
	if l4 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
B:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	m.G0 = d + 16
	c = a9
	goto a
ay:
	a3 = 0
	cm = m.G0
	j = cm - 16
	m.G0 = j
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(j))) = 25517672
	ad = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	bW = bV & -4294967296
	if bW == -532575944704 {
		a6 = a3
		goto C
	}
	if bW != -498216206336 {
		goto D
	}
	ae = base.I32_wrap_i64(bV)
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a4 = *(*int32)(unsafe.Add(a, uint32(co)))
	if base.B2i32(a4 != 25515568)&base.B2i32(a4 != 25515592) != 0 {
		goto D
	}
	dw = *(*int64)(unsafe.Add(a, uint32(ae+16)))
	if dw&7 == 6 {
		a6 = ae
		goto C
	}
D:
	a5 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 391, a5, 3)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = a5
	ag = cq
	ah = cp
E:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	m.G0 = j + 16
	c = af
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l3))) = a6
	a7 = 1
	if l4 == 0 {
		af = a7
		ag = ac
		ah = ad
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	af = a7
	ag = ac
	ah = ad
	goto E
aZ:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 395, 0, 3)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = cD
	al = cC
	goto z
aY:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 392, 0, 3)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = cG
	ap = cF
	goto y
aX:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 394, 0, 3)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = cJ
	at = cI
	goto x
aW:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 396, 0, 3)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = cM
	ax = cL
	goto w
g:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bm
	cQ = 45
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	m.StepsLeft = b - 1
	ay = Fn6850(m, l0, 25517152, 8637760, u)
	a = m.M
	b = m.StepsLeft
	if ay == bm {
		bn = H
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1206(m, ay, 0, l1)
	a = m.M
	b = m.StepsLeft
	v = ay
	goto e
v:
	if 18446743528248705023 < uint64(r) {
		goto g
	}
	F = base.F64_reinterpret_i64(r)
	bj = 0
	b2 = r & 9223372036854775807
	b3 = 9218868437227405312
	if base.B2i32(base.F64_ge(F, float64(-2.147483648e+09)) == bj)|(base.B2i32(r == int64(-9223372036854775807-1))|base.B2i32(b2 == b3)|base.B2i32(uint64(b3) < uint64(b2)))|(base.B2i32(base.F64_le(F, float64(2.147483647e+09)) == bj)|base.F64_ne(F, base.F64_trunc(F))) != 0 {
		goto g
	}
	bk = base.I32_trunc_sat_f64_s(F)
	if 0 <= bk-1073741824 {
		goto g
	}
	bl = 1
	v = bk<<(uint(bl)%32) | bl
	goto e
aR:
	v = base.I32_wrap_i64(r)
	goto e
aS:
	v = base.I32_wrap_i64(r) | 2
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	bq = 1
	if l4 == 0 {
		I = bq
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	I = bq
	goto j
aV:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bx
	cY = 45
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	m.StepsLeft = b - 1
	aA = Fn6850(m, l0, 25517152, 8637760, w)
	a = m.M
	b = m.StepsLeft
	if aA == bx {
		by = B
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1206(m, aA, 0, l1)
	a = m.M
	b = m.StepsLeft
	x = aA
	goto d
t:
	if 18446743528248705023 < uint64(s) {
		goto f
	}
	G = base.F64_reinterpret_i64(s)
	bu = 0
	b5 = s & 9223372036854775807
	b6 = 9218868437227405312
	if base.B2i32(base.F64_ge(G, float64(-2.147483648e+09)) == bu)|(base.B2i32(s == int64(-9223372036854775807-1))|base.B2i32(b5 == b6)|base.B2i32(uint64(b6) < uint64(b5)))|(base.B2i32(base.F64_le(G, float64(2.147483647e+09)) == bu)|base.F64_ne(G, base.F64_trunc(G))) != 0 {
		goto f
	}
	bv = base.I32_trunc_sat_f64_s(G)
	if 0 <= bv-1073741824 {
		goto f
	}
	bw = 1
	x = bv<<(uint(bw)%32) | bw
	goto d
aN:
	x = base.I32_wrap_i64(s)
	goto d
aO:
	x = base.I32_wrap_i64(s) | 2
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	bA = 1
	if l4 == 0 {
		K = bA
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	K = bA
	goto i
aQ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bE
	bF = 1
	if l4 == 0 {
		aD = bF
		aE = aB
		aF = aC
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	aD = bF
	aE = aB
	aF = aC
	goto s
aL:
	bB = base.I32_wrap_i64(b7)
	c2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)))
	if base.B2i32(bC == 25520488)|base.B2i32(bC == 25520512) != 0 {
		bE = bB
		goto r
	}
	goto aM
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bI
	bJ = 1
	if l4 == 0 {
		aI = bJ
		aJ = aG
		aK = aH
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	aI = bJ
	aJ = aG
	aK = aH
	goto q
aJ:
	bG = base.I32_wrap_i64(b9)
	c7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9 == 25520464 {
		bI = bG
		goto p
	}
	goto aK
b:
	*(*int32)(unsafe.Add(a, uint32(bK))) = C
	Q = 1
	goto n
F:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if cc != -532575944704 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	Q = 1
	goto n
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	if dh != L {
		goto G
	}
	di = *(*int32)(unsafe.Add(a, uint32(aL)))
	if di != i {
		goto G
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	dj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dj) <= uint32(bM) {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N+bM<<2)+12))
	if dk != aL {
		goto h
	}
	goto b
aE:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aL != 0 {
		goto a0
	}
	goto aF
G:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if dm != O {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if dn != i {
		goto F
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	do = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(do) <= uint32(bO) {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(P+bO<<2)+12))
	if dp == aN {
		goto b
	}
	goto c
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aN != 0 {
		goto a1
	}
	goto m
	goto m
}
